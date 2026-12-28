package p90

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p80"
	"math"
	"unsafe"
)

func Fn225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, cJ, cK, cL, cM, cN, B, cO, cP, cQ, cR, cS, cT, cU, cV, c int32
	var ab, g, bE, bF, aV, bG, aW, cW, cX, cY, cZ, c0, c1, c2, h, c3 int32
	var c4, bH, bI, av, ac, e, c5, bJ, c6, Q, aX, c7, aY, aZ, c8, a0 int32
	var ad, E, C, z, i, c9, da, bK, bL, db, dc, dd, de, df, a1, dg int32
	var dh, f, bM, di, dj, dk, dl, dm, dn, do, R, dp, a2, dq, dr, bN int32
	var bO, a3, ds, bP, dt, du, bQ, dv, dw, S, dx, dy, bR, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, bS, dI, dJ, bT, dK, ae, af, dL, dM, dN int32
	var dO, dP, dQ, a4, dR, dS, dT, dU, dV, bU, bV, bW, bX, a5, a6, dW int32
	var ag, dX, dY, dZ, d0, d1, ah, d2, d3, d4, d5, d6, ai, T, bY, bZ int32
	var a7, d7, d8, d9, ea, eb, ec, ed, aw, ee, ef, b0, eg, eh, a8, F int32
	var ei, ax, ej, b1, ek, el, ay, em, en, az, eo, ep, b2, eq, a9, er int32
	var es, et, ba, bb, bc, eu, b3, ev, ew, ex, bd, be, bf, bg, bh, ey int32
	var ez, eA, eB, eC, eD, aj, eE, eF, eG, b4, eH, eI, aA, eJ, eK, aB int32
	var eL, eM, eN, aC, eO, eP, aD, eQ, eR, eS, I, eT, b5, t, bi, eU int32
	var eV, bj, b6, G, b7, b8, b9, ca, cb, eW, aE, ak, U, eX, cc, eY int32
	var eZ, aF, e0, cd, V, W, X, e1, bk, ce, al, H, d, am, Y, A int32
	var e2, an, aG, e3, e4, e5, e6, e7, J, u, e8, bl, e9, fa, fb, fc int32
	var fd, ao, fe, ff, fg, fh, fi, bm, bn, aH, cf, cg, fj, fk, fl, fm int32
	var fn, fo, fp, ch, fq, fr, bo, ci, fs, ft, fu, bp, bq, fv, cj, fw int32
	var fx, ck, fy, fz, fA, fB, fC, fD, fE, ap, fF, fG, fH, cl, fI, v int32
	var fJ, cm, fK, fL, br, fM, fN, fO, K, L, Z, N, fP, fQ, fR, fS int32
	var bs, fT, fU, cn, co, cp, cq, cr, cs, ct, fV, aI, fW, cu, fX, fY int32
	var aJ, fZ, cv, aq, f0, f1, f2, cw, aK, ar, f3, as, aL, aM, aN, aO int32
	var aP, aQ, f4, f5, f6, cx, cy, bt, bu, bv, bw, bx, f7, f8, aR, aS int32
	var f9, ga, gb, cz, cA, cB, cC, cD, cE, cF, gc, gd, by, ge, gf, gg int32
	var j, k, l, n, o, p, q, r, gh, gi, gj, gk, gl, gm, D, gn int32
	var gp, gq int32
	var gr, aT, at, gs, O, gt, gu, bz, bA, gv, bB, bC, cG, gw, au, aa float64
	var x, cH, w, gx, y, aU, bD, cI, s float64
	_ = ev
	P = 0
	cJ = m.G1
	if cJ == 2 {
		goto s
	}
	c = l0
	ab = l1
	g = l2
	bE = P
	bF = P
	aV = P
	bG = P
	aW = P
	aT = float64(0)
t:
	cW = m.G1
	if cW == 2 {
		goto u
	}
	h = P
v:
	c3 = m.G1
	if c3 == 0 {
		goto w
	}
	av = bE
	ac = bF
	e = bG
x:
	c5 = m.G1
	if c5 == 0 {
		goto y
	}
	ad = ab
	E = av
	C = ac
	z = aV
	i = aW
	at = aT
z:
	c9 = m.G1
	if c9 == 0 {
		goto A
	}
B:
	da = m.G1
	bK = 0
	if base.B2i32(da == bK)|base.B2i32(h == bK) != 0 {
		goto C
	}
	x = at
D:
	dV = m.G1
	if dV == 0 {
		goto E
	}
	a6 = ad
F:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
H:
	eI = m.G1
	if eI != 0 {
		goto I
	}
	cH = float64(2.299161e+06)
J:
	aA = a6
	w = cH
g:
	eJ = m.G1
	if eJ == 0 {
		goto K
	}
	aB = aA
L:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	aC = aB
N:
	eO = m.G1
	if eO == 0 {
		goto O
	}
	aD = aC
P:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	I = aD
R:
	eT = m.G1
	if eT == 0 {
		goto S
	}
	t = E
	bi = C
T:
	eU = m.G1
	if eU == 0 {
		goto U
	}
	aE = bi
	ak = z
	U = i
V:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(h == 4) != 0 {
		goto W
	}
	aF = aE
X:
	e0 = m.G1
	if e0 == 0 {
		goto Y
	}
	V = aF
	W = ak
	X = U
d:
	e1 = m.G1
	if e1 == 0 {
		goto Z
	}
	ce = c
aa:
	al = ce
	H = I
	d = t
	am = V
	Y = W
	A = X
	y = w
e:
	e2 = m.G1
	if e2 == 0 {
		goto ab
	}
	an = al
	aG = am
ac:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(h == 5) != 0 {
		goto ad
	}
ae:
	e5 = m.G1
	if e5 == 0 {
		goto af
	}
	J = aG
	u = Y
ag:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
	v = H
ai:
	fJ = m.G1
	if fJ == 0 {
		goto aj
	}
	L = an
	Z = g
	N = u
ak:
	fP = m.G1
	if fP == 0 {
		goto al
	}
am:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(h == 7) != 0 {
		goto an
	}
h:
	fS = m.G1
	if fS == 0 {
		goto ao
	}
	bs = L
ap:
	fT = m.G1
	if fT == 0 {
		goto aq
	}
	aI = bs
ar:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(h == 8) != 0 {
		goto as
	}
	aJ = aI
at:
	fZ = m.G1
	if aJ != 0 {
		goto au
	}
	cv = 1
av:
	if cv == 0 {
		aK = aJ
		ar = v
		goto i
	}
	aq = aJ
j:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 9) != 0 {
		goto aw
	}
	cw = v
ax:
	aK = aq
	ar = cw
i:
	f3 = m.G1
	if f3 == 0 {
		goto ay
	}
	as = aK
	aL = ar
	aM = Z
	aN = d
	aO = J
	aP = N
	aQ = A
	aU = y
l:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(h == 10) != 0 {
		goto az
	}
aA:
	f6 = m.G1
	if f6 == 0 {
		goto aB
	}
	cx = as
	cy = aL
	bt = aM
	bu = aN
	bv = aO
	bw = aP
	bx = aQ
	bD = aU
aC:
	f7 = m.G1
	if f7 == 0 {
		goto aD
	}
	aR = cx
	aS = cy
aE:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(h == 11) != 0 {
		goto aF
	}
aG:
	gb = m.G1
	if gb == 0 {
		goto aH
	}
	cz = aR
	cA = aS
	cB = bt
	cC = bu
	cD = bv
	cE = bw
	cF = bx
	cI = bD
aI:
	gc = m.G1
	if gc == 0 {
		goto aJ
	}
	by = cz
aK:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(h == 12) != 0 {
		goto aL
	}
aM:
	gg = m.G1
	if gg == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 40
	cN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	cP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(B)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(B)+24))
	gr = *(*float64)(unsafe.Add(a, uint32(B)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(B)+36))
	cV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = cO
	ab = cV
	g = cP
	bE = cQ
	bF = cR
	aV = cS
	bG = cT
	aW = cU
	aT = gr
	goto t
a:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = r
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(D)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = q
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 40
	m.StepsLeft = b
	return 0
u:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	h = c2
	goto v
w:
	c4 = m.G0
	bH = c4 - 48
	m.G0 = bH
	bI = 0
	av = bI
	ac = base.B2i32(c < bI)
	e = bH
	goto x
y:
	if ac != 0 {
		as = c
		aL = ab
		aM = g
		aN = av
		aO = ac
		aP = aV
		aQ = aW
		aU = aT
		goto l
	}
	bJ = 2
	if c != 0 {
		goto aO
	}
	Q = av
	aX = bJ
aP:
	if uint32(c) <= uint32(Q) {
		aY = bJ
		aZ = Q
		goto aQ
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(Q<<2+ab)))
	aY = c7
	aZ = Q + 1
aQ:
	c8 = base.B2i32(aZ != c)
	if aZ != c {
		as = c
		aL = c8
		aM = g
		aN = Q
		aO = ac
		aP = aX
		aQ = aY
		aU = aT
		goto l
	}
	a0 = 1
	ad = a0
	E = a0
	C = c - a0
	z = aX
	i = aY
	at = float64(2.299161e+06)
	goto z
aO:
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	Q = 1
	aX = c6
	goto aP
A:
	switch C {
	case 0:
		aA = ad
		w = at
		goto g
	case 1:
	default:
		al = c
		H = ad
		d = E
		am = C
		Y = z
		A = i
		y = at
		goto e
	}
	goto B
C:
	bL = 0
	db = m.G1
	if db == 2 {
		goto aR
	}
	f = i
	bM = bL
	O = float64(0)
aS:
	di = m.G1
	if di == 2 {
		goto aT
	}
	R = bL
aU:
	dp = m.G1
	if dp != 0 {
		goto aV
	}
	a2 = base.B2i32(f == 0)
aW:
	dq = m.G1
	if dq == 0 {
		goto aX
	}
	a3 = a2
aY:
	ds = m.G1
	bP = 0
	if base.B2i32(ds == bP)|base.B2i32(R == bP) != 0 {
		goto aZ
	}
a0:
	du = m.G1
	if du == 0 {
		goto a1
	}
	bQ = a3
a2:
	dv = m.G1
	if dv == 0 {
		goto a3
	}
	S = bQ
a4:
	dx = m.G1
	if dx == 0 {
		goto a5
	}
a6:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(R == 1) != 0 {
		goto a7
	}
	bz = O
a8:
	dA = m.G1
	if dA == 0 {
		goto a9
	}
	bA = bz
ba:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(R == 2) != 0 {
		goto bb
	}
	bB = bA
bc:
	dD = m.G1
	if dD == 0 {
		goto bd
	}
	bC = bB
be:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(R == 3) != 0 {
		goto bf
	}
bg:
	dG = m.G1
	if dG == 0 {
		goto bh
	}
	cG = bC
bi:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(R == 4) != 0 {
		goto bj
	}
	bT = f
bk:
	dK = m.G1
	if dK == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dU = m.G1
	if dU == 1 {
		j = c
		k = ad
		l = g
		n = E
		o = C
		p = z
		q = i
		s = at
		r = 0
		goto a
	}
	x = aa
	goto D
aR:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 16
	df = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(a1)))
	dh = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gs = *(*float64)(unsafe.Add(a, uint32(a1)+8))
	f = dg
	bM = dh
	O = gs
	goto aS
c:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = af
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = f
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ae
	*(*float64)(unsafe.Add(a, uint32(a4)+8)) = au
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	aa = float64(0)
	goto b
aT:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	R = do
	goto aU
aV:
	a2 = bM
	goto aW
aX:
	if a2 == 0 {
		goto bm
	}
bn:
	bN = 0
	bO = base.B2i32(f&1 == bN)
	if bO == bN {
		goto bo
	}
	a3 = bO
	goto aY
bm:
	dr = base.B2i32(f&3 == 0)
	if f&3 == 0 {
		bQ = dr
		goto a2
	}
	goto bn
bo:
	aa = base.F64_convert_i32_s(f >> 1)
	goto b
aZ:
	m.StepsLeft = b - 1
	Fn4005(m, f, 16798824)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		ae = a3
		au = O
		af = 0
		goto c
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	S = dw&31 - 4
	goto a4
a5:
	switch S {
	case 0:
		goto bp
	case 1:
		bC = O
		goto be
	default:
		cG = O
		goto bi
	case 6:
	case 11:
		bA = O
		goto ba
	}
	goto a6
bp:
	gt = *(*float64)(unsafe.Add(a, uint32(f+12)))
	aa = gt
	goto b
a7:
	m.StepsLeft = b - 1
	gu = Fn3269(m, f)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dz = m.G1
	if dz == bR {
		ae = S
		au = O
		af = bR
		goto c
	}
	bz = gu
	goto a8
a9:
	aa = bz
	goto b
bb:
	m.StepsLeft = b - 1
	gv = Fn6084(m, f)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		ae = S
		au = bA
		af = 2
		goto c
	}
	bB = gv
	goto bc
bd:
	aa = bB
	goto b
bf:
	m.StepsLeft = b - 1
	Fn4005(m, f, 16798824)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		ae = S
		au = bC
		af = 3
		goto c
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	bS = 4
	m.StepsLeft = b - 1
	dI = Fn6063(m, f, bS, 16798824, 3505)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		ae = S
		au = cG
		af = bS
		goto c
	}
	bT = dI
	goto bk
bl:
	gw = *(*float64)(unsafe.Add(a, uint32(bT+12)))
	aa = gw
	goto b
E:
	bU = base.F64_ne(x, x)
	if bU != 0 {
		a5 = bU
		goto m
	}
	bV = base.F64_eq(base.F64_abs(x), math.Float64frombits(uint64(0x7ff0000000000000)))
	if bV != 0 {
		aA = bV
		w = x
		goto g
	}
	bW = base.F64_lt(x, float64(2.298874e+06))
	if bW != 0 {
		a5 = bW
		goto m
	}
	bX = base.B2i32(base.F64_gt(x, float64(2.426355e+06)) == 0)
	if base.F64_gt(x, float64(2.426355e+06)) == 0 {
		aA = bX
		w = x
		goto g
	}
	a5 = bX
m:
	a6 = a5
	goto F
G:
	ag = 0
	dX = m.G1
	if dX == 2 {
		goto bq
	}
	ai = 16898402
	T = ag
	bY = ag
	bZ = ag
	a7 = ag
br:
	d7 = m.G1
	if d7 == 2 {
		goto bs
	}
	aw = ag
bt:
	ee = m.G1
	if ee == 0 {
		goto bu
	}
	a8 = bY
	F = bZ
bv:
	ei = m.G1
	if ei == 0 {
		goto bw
	}
	ax = a8
bx:
	ej = m.G1
	b1 = 0
	if base.B2i32(ej == b1)|base.B2i32(aw == b1) != 0 {
		goto by
	}
	ay = ax
bz:
	em = m.G1
	if em == 0 {
		goto bA
	}
	az = a7
bB:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(aw == 1) != 0 {
		goto bC
	}
	a9 = T
bD:
	er = m.G1
	if er == 0 {
		goto bE
	}
	ba = ai
	bb = a9
	bc = ay
bF:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(aw == 2) != 0 {
		goto bG
	}
n:
	ex = m.G1
	if ex == 0 {
		goto bH
	}
o:
	b4 = 1
	eH = m.G1
	if eH == b4 {
		j = c
		k = a6
		l = g
		n = E
		o = C
		p = z
		q = i
		s = x
		r = b4
		goto a
	}
	goto H
bq:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 20
	d1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = d2
	T = d6
	bY = d3
	bZ = d4
	a7 = d5
	goto br
k:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bh
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bd
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = bg
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 20
	goto o
bs:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	aw = ed
	goto bt
bu:
	ef = m.G0
	b0 = ef - 16
	m.G0 = b0
	m.StepsLeft = b - 1
	eg = Fn8697(m)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	a8 = base.B2i32(eh&-3 == 0)
	F = b0
	goto bv
bw:
	if a8 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = T
	ax = F + 8
	goto bx
by:
	m.StepsLeft = b - 1
	ek = Fn8798(m, ax)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		bd = ai
		be = T
		bf = ax
		bg = a7
		bh = 0
		goto k
	}
	ay = ek
	goto bz
bA:
	en = *(*int32)(unsafe.Add(a, uint32(F)+8))
	az = en
	goto bB
bC:
	m.StepsLeft = b - 1
	ep = Fn3969(m, 0, ay, az, ai, T)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	eq = m.G1
	if eq == b2 {
		bd = ai
		be = T
		bf = ay
		bg = az
		bh = b2
		goto k
	}
	a9 = ep
	goto bD
bE:
	es = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a9
	et = *(*int32)(unsafe.Add(a, _consts[2]))
	ba = es
	bb = et
	bc = F + 12
	goto bF
bG:
	b3 = 1
	m.StepsLeft = b - 1
	ev = Fn8681(m, ba, bb, b3, bc)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == b3 {
		bd = ba
		be = bb
		bf = bc
		bg = az
		bh = 2
		goto k
	}
	goto n
bH:
	m.G0 = F + 16
	goto o
I:
	cH = x
	goto J
K:
	eK = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = eK
	goto L
M:
	m.StepsLeft = b - 1
	eM = Fn6044(m, z, aB)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		j = c
		k = aB
		l = g
		n = E
		o = C
		p = z
		q = i
		s = w
		r = 2
		goto a
	}
	aC = eM
	goto N
O:
	eP = base.B2i32(aC&-3 == 0)
	if aC&-3 == 0 {
		cx = c
		cy = eP
		bt = g
		bu = E
		bv = C
		bw = z
		bx = i
		bD = w
		goto aC
	}
	aD = e + 44
	goto P
Q:
	m.StepsLeft = b - 1
	eR = Fn347(m, z, aD)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		j = c
		k = aD
		l = g
		n = E
		o = C
		p = z
		q = i
		s = w
		r = 3
		goto a
	}
	I = eR
	goto R
S:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	t = b5
	bi = base.B2i32(b5 == 0)
	goto T
U:
	if bi != 0 {
		goto p
	}
	if t&3 != 0 {
		goto p
	}
	eV = *(*int32)(unsafe.Add(a, uint32(t)))
	G = eV & 31
bI:
	b7 = G - 10
	switch b7 {
	case 0:
		V = b7
		W = G
		X = i
		goto d
	default:
		cb = G
	case 5:
		goto bJ
	case 11:
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	eW = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = e + 32
	ak = cb
	U = eW
	goto V
bJ:
	b9 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	ca = base.B2i32(b9 != 1)
	if b9 != 1 {
		V = ca
		W = G
		X = i
		goto d
	}
	al = c
	H = I
	d = 1
	am = ca
	Y = G
	A = i
	y = w
	goto e
bK:
	b8 = base.B2i32(2 <= uint32(t))
	if 2 <= uint32(t) {
		V = b8
		W = G
		X = i
		goto d
	}
	al = c
	H = I
	d = 1
	am = b8
	Y = G
	A = i
	y = w
	goto e
p:
	bj = base.I32_rotl(t, int32(31))
	if int32(1)<<(uint(bj)%32)&43 != 0 {
		goto bM
	}
	b6 = 0
bN:
	if b6 != 0 {
		cb = bj
		goto bL
	}
	G = t&1 | 20
	goto bI
bM:
	b6 = base.B2i32(uint32(bj) <= 5)
	goto bN
W:
	cc = 1
	m.StepsLeft = b - 1
	eY = Fn8594(m, t, U, cc, aE)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == cc {
		j = c
		k = I
		l = g
		n = t
		o = aE
		p = ak
		q = U
		s = w
		r = 4
		goto a
	}
	aF = eY
	goto X
Y:
	cd = base.B2i32(aF == 0)
	if aF == 0 {
		V = cd
		W = ak
		X = U
		goto d
	}
	al = c
	H = I
	d = 1
	am = cd
	Y = ak
	A = U
	y = w
	goto e
Z:
	gx = *(*float64)(unsafe.Add(a, _consts[5]))
	bk = base.F64_lt(gx, base.F64_convert_i32_u(c))
	if bk != 0 {
		cz = bk
		cA = I
		cB = g
		cC = t
		cD = V
		cE = W
		cF = X
		cI = w
		goto aI
	}
	ce = bk
	goto aa
ab:
	an = e + 36
	aG = e + 40
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn348(m, H, aG, an)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		j = an
		k = H
		l = g
		n = d
		o = aG
		p = Y
		q = A
		s = y
		r = 5
		goto a
	}
	goto ae
af:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	J = e7
	u = e6
	goto ag
ah:
	bl = 0
	e9 = m.G1
	if e9 == 2 {
		goto bO
	}
	bm = g
	bn = 36
	aH = 17199156
	cf = bl
	cg = bl
bP:
	fj = m.G1
	if fj == 2 {
		goto bQ
	}
	ch = bl
bR:
	fq = m.G1
	if fq == 0 {
		goto bS
	}
	bp = cf
	bq = cg
bT:
	fv = m.G1
	cj = 0
	if base.B2i32(fv == cj)|base.B2i32(ch == cj) != 0 {
		goto bU
	}
	ck = aH
bV:
	fy = m.G1
	if fy == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fI = m.G1
	if fI == 1 {
		j = an
		k = H
		l = g
		n = d
		o = J
		p = u
		q = A
		s = y
		r = 6
		goto a
	}
	v = cl
	goto ai
bO:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 20
	fd = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(ao)))
	ff = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bm = fe
	bn = ff
	aH = fg
	cf = fi
	cg = fh
	goto bP
bX:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bm
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bp
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 20
	cl = 0
	goto q
bQ:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	ch = fp
	goto bR
bS:
	fr = m.G0
	bo = fr - 16
	m.G0 = bo
	ci = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ci
	fs = *(*int32)(unsafe.Add(a, uint32(ci+28)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs+12)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft+328)))
	bp = fu
	bq = bo
	goto bT
bU:
	m.StepsLeft = b - 1
	fw = Fn4443(m, bp, bm, bn, aH)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bX
	}
	ck = fw
	goto bV
bW:
	m.G0 = bq + 16
	cl = ck
	goto q
aj:
	cm = v + 20
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if fK&1 == 0 {
		goto bY
	}
	br = cm
bZ:
	if u == 0 {
		K = u
		goto f
	}
	if u&3 != 0 {
		K = u
		goto f
	}
	fM = *(*int32)(unsafe.Add(a, uint32(u)))
	if fM&31 != 15 {
		K = u
		goto f
	}
	fN = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if fN != 3 {
		K = u
		goto f
	}
	fO = *(*int32)(unsafe.Add(a, uint32(u+12)))
	K = fO
f:
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = K
	L = br
	Z = base.B2i32(K == 0)
	N = K
	goto ak
bY:
	fL = *(*int32)(unsafe.Add(a, uint32(cm)))
	br = fL
	goto bZ
al:
	if Z != 0 {
		goto h
	}
	if N&3 != 0 {
		goto h
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn4436(m, v, N)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		j = L
		k = v
		l = Z
		n = d
		o = J
		p = N
		q = A
		s = y
		r = 7
		goto a
	}
	goto h
ao:
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	*(*float32)(unsafe.Add(a, uint32(L)+12)) = base.F32_demote_f64(y)
	bs = base.B2i32(d == 0)
	goto ap
aq:
	if bs != 0 {
		goto r
	}
	if d&3 != 0 {
		goto r
	}
	fU = *(*int32)(unsafe.Add(a, uint32(d)))
	cp = fU & 31
b0:
	cq = cp - 10
	switch cq {
	case 0:
		aq = cq
		goto j
	default:
	case 5:
		goto b1
	case 11:
		goto b2
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	fV = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = fV
	goto ar
b1:
	cs = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ct = base.B2i32(cs != 1)
	if cs != 1 {
		aq = ct
		goto j
	}
	aK = ct
	ar = v
	goto i
b2:
	cr = base.B2i32(2 <= uint32(d))
	if 2 <= uint32(d) {
		aq = cr
		goto j
	}
	aK = cr
	ar = v
	goto i
r:
	cn = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(cn)%32)&43 != 0 {
		goto b4
	}
	co = 0
b5:
	if co != 0 {
		goto b3
	}
	cp = d&1 | 20
	goto b0
b4:
	co = base.B2i32(uint32(cn) <= 5)
	goto b5
as:
	cu = 1
	m.StepsLeft = b - 1
	fX = Fn8594(m, d, aI, cu, e)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == cu {
		j = aI
		k = v
		l = Z
		n = d
		o = J
		p = N
		q = A
		s = y
		r = 8
		goto a
	}
	aJ = fX
	goto at
au:
	cv = fZ
	goto av
aw:
	m.StepsLeft = b - 1
	f1 = Fn279(m, v, d)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		j = aq
		k = v
		l = Z
		n = d
		o = J
		p = N
		q = A
		s = y
		r = 9
		goto a
	}
	cw = f1
	goto ax
ay:
	m.G0 = e + 48
	m.StepsLeft = b
	return ar
az:
	m.StepsLeft = b - 1
	Fn8570(m, as, 0, 2)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		j = as
		k = aL
		l = aM
		n = aN
		o = aO
		p = aP
		q = aQ
		s = aU
		r = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 16894071
	f8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = e + 16
	aS = f8
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3962(m, aS, 16968688, aR)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		j = aR
		k = aS
		l = bt
		n = bu
		o = bv
		p = bw
		q = bx
		s = bD
		r = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	gd = *(*int32)(unsafe.Add(a, _consts[7]))
	by = gd
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3962(m, by, 16840648, 0)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		j = by
		k = cA
		l = cB
		n = cC
		o = cD
		p = cE
		q = cF
		s = cI
		r = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, ct, cu, cv, cw, cx, q, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var b, u, K, s, L, bh, g, bi, bj, cH, cI, cJ, cK, cL, cM, cN int32
	var i, cO, cP, bk, bl, bm, aD, t, d, aE, aF, cQ, bn, cR, bo, cS int32
	var cT, N, cU, bp, aG, cV, cW, cX, cY, cZ, aH, c0, c1, c2, O, aI int32
	var bq, c3, c4, c5, c6, c7, c8, c9, br, da, db, v, dc, bs, dd, de int32
	var aJ, df, dg, dh, di, dj, dk, dl, aK, dm, dn, do, bt, dp, P, dq int32
	var dr, Q, ds, dt, bu, du, h, dv, dw, dx, bv, dy, dz, dA, bw, R int32
	var A, B, dB, bx, dC, dD, dE, dF, dG, S, dH, dI, dJ, dK, T, aL int32
	var aM, by, dL, dM, dN, dO, dP, dQ, dR, bz, dS, dT, aN, dU, bA, dV int32
	var dW, bB, dX, dY, dZ, d0, d1, d2, d3, U, d4, d5, d6, bC, d7, V int32
	var d8, bD, aO, W, d9, bE, ea, bF, eb, ec, X, ed, aP, ee, ef, eg int32
	var eh, ei, aQ, ej, ek, el, Y, aR, bG, em, en, eo, ep, eq, er, es int32
	var bH, et, eu, w, ev, bI, ew, ex, aS, ey, ez, eA, eB, eC, eD, eE int32
	var aT, eF, eG, eH, bJ, eI, Z, eJ, eK, aa, eL, eM, eN, j, eO, eP int32
	var eQ, bK, eR, eS, eT, bL, ab, C, D, eU, bM, eV, eW, eX, eY, eZ int32
	var ac, e0, e1, e2, e3, ad, aU, aV, bN, e4, e5, e6, e7, e8, e9, fa int32
	var bO, fb, fc, aW, fd, bP, fe, ff, bQ, fg, fh, fi, fj, fk, fl, fm int32
	var ae, fn, fo, fp, bR, fq, af, fr, bS, aX, E, fs, bT, ft, bU, fu int32
	var fv, ag, fw, aY, fx, fy, fz, fA, fB, aZ, fC, fD, fE, ah, a0, bV int32
	var fF, fG, fH, fI, fJ, fK, fL, bW, fM, fN, x, fO, bX, fP, fQ, a1 int32
	var fR, fS, fT, fU, fV, fW, fX, a2, fY, fZ, f0, bY, f1, ai, f2, f3 int32
	var aj, f4, f5, f6, f, f7, f8, f9, bZ, ga, gb, gc, b0, ak, F, G int32
	var gd, b1, ge, gf, gg, gh, gi, al, gj, gk, gl, gm, am, a3, a4, b2 int32
	var gn, gp, gq, gr, gs, gt, gu, b3, gv, gw, a5, gx, b4, gy, gz, b5 int32
	var gA, gB, gC, gD, gE, gF, gG, an, gH, gI, gJ, b6, gK, ao, gL, H int32
	var b7, I, gM, b8, gN, b9, gO, gP, ap, gQ, a6, gR, gS, gT, gU, gV int32
	var a7, gW, gX, gY, aq, a8, ca, gZ, g0, g1, g2, g3, g4, g5, cb, g6 int32
	var g7, y, g8, cc, g9, ha, a9, hb, hc, hd, he, hf, hg, hh, ba, hi int32
	var hj, hk, cd, hl, J, hm, hn, ar, ho, hp, hq, e, hr, ce, hs, ht int32
	var cf, hu, hv, hw, cg, as, at, au, hx, ch, hy, hz, hA, hB, hC, av int32
	var hD, hE, hF, hG, aw, bb, bc, ci, hH, hI, hJ, hK, hL, hM, hN, cj int32
	var hO, hP, bd, hQ, ck, hR, hS, cl, hT, hU, hV, hW, hX, hY, hZ, ax int32
	var h0, h1, h2, cm, h3, be, h4, ay, az, aA, aB, h5, h6, bf, aC, h7 int32
	var h8, bg, h9, ia, ib, cn, co, ic, k, l, n, o, p, id, ie, ig int32
	var ih, ii, ij, r, ik, il, im int32
	var cp, in, io, cq, ip, iq, cr, ir, is, cs, it, iu int64
	z = 0
	ct = m.G1
	if ct == 2 {
		goto o
	}
	b = l0
	u = l1
	K = l2
	s = l3
	L = l4
	bh = z
	g = z
	bi = z
	bj = z
p:
	cH = m.G1
	if cH == 2 {
		goto q
	}
	i = z
r:
	cO = m.G1
	if cO == 0 {
		goto s
	}
	t = K
	d = bh
	aE = bi
	aF = bj
t:
	cQ = m.G1
	if cQ == 0 {
		goto u
	}
	N = u
v:
	cU = m.G1
	bp = 0
	if base.B2i32(cU == bp)|base.B2i32(i == bp) != 0 {
		goto w
	}
	P = N
x:
	dq = m.G1
	if dq == 0 {
		goto y
	}
	Q = t
z:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
	h = Q
B:
	dv = m.G1
	if dv == 0 {
		goto C
	}
	R = P
	A = h
	B = s
D:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	V = R
F:
	d8 = m.G1
	if d8 == 0 {
		goto G
	}
	bD = V
	aO = A
	W = B
H:
	d9 = m.G1
	if d9 == 0 {
		goto I
	}
	X = bD
J:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
	Z = X
L:
	eJ = m.G1
	if eJ == 0 {
		goto M
	}
	aa = aO
N:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(i == 4) != 0 {
		goto O
	}
	j = aa
P:
	eO = m.G1
	if eO == 0 {
		goto Q
	}
	ab = Z
	C = j
	D = W
R:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
	af = ab
T:
	fr = m.G1
	if fr == 0 {
		goto U
	}
	bS = af
	aX = C
	E = D
V:
	fs = m.G1
	if fs == 0 {
		goto W
	}
	ag = bS
X:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
	ai = ag
Z:
	f2 = m.G1
	if f2 == 0 {
		goto aa
	}
	aj = aX
ab:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(i == 7) != 0 {
		goto ac
	}
	f = aj
ad:
	f7 = m.G1
	if f7 == 0 {
		goto ae
	}
	ak = ai
	F = f
	G = E
af:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(i == 8) != 0 {
		goto ag
	}
	ao = ak
ah:
	gL = m.G1
	if gL == 0 {
		goto ai
	}
	H = ao
	b7 = F
	I = G
aj:
	gM = m.G1
	if gM == 0 {
		goto ak
	}
	ap = b7
al:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(i == 9) != 0 {
		goto am
	}
	J = g
an:
	hm = m.G1
	if hm == 0 {
		goto ao
	}
	ar = ap
ap:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(i == 10) != 0 {
		goto aq
	}
	e = ar
ar:
	hr = m.G1
	if hr == 0 {
		goto as
	}
	as = H
	at = e
	au = I
at:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(i == 11) != 0 {
		goto au
	}
	be = as
av:
	h4 = m.G1
	if h4 == 0 {
		goto aw
	}
ax:
	ay = be
	az = at
	aA = au
	aB = J
b:
	h5 = m.G1
	if h5 == 0 {
		goto ay
	}
	bf = ay
	aC = az
az:
	h7 = m.G1
	if h7 == 0 {
		goto aA
	}
	bg = bf
aB:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(i == 12) != 0 {
		goto aC
	}
	cn = aC
aD:
	co = cn
aE:
	ic = m.G1
	if ic == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 36
	cx = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(q)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(q)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b = cy
	u = cG
	K = cz
	s = cA
	L = cB
	bh = cC
	g = cF
	bi = cD
	bj = cE
	goto p
a:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = p
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = aF
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = o
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 36
	m.StepsLeft = c
	return 0
q:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	i = cN
	goto r
s:
	cP = m.G0
	bk = cP - 16
	m.G0 = bk
	bl = K & 1
	if bl != 0 {
		goto aG
	}
	bm = u
aH:
	if 2 <= uint32(K) {
		goto aI
	}
	aD = bm
aJ:
	t = aD - 314
	d = bk
	aE = bl
	aF = aD
	goto t
aG:
	bm = 316
	goto aH
aI:
	aD = 317
	goto aJ
u:
	switch t - 1 {
	case 0:
		bD = u
		aO = t
		W = s
		goto H
	case 1:
		bS = u
		aX = t
		E = s
		goto V
	case 2:
		H = u
		b7 = t
		I = s
		goto aj
	default:
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bn
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	cR = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bo = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = cR - bo
	cS = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = cS - bo
	cT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	N = cT
	goto v
w:
	aG = 0
	cV = m.G1
	if cV == 2 {
		goto aK
	}
	O = N
	aI = aG
	bq = aG
aL:
	c3 = m.G1
	if c3 == 2 {
		goto aM
	}
	br = aG
aN:
	da = m.G1
	if da == 0 {
		goto aO
	}
	v = bq
aP:
	dc = m.G1
	bs = 0
	if base.B2i32(dc == bs)|base.B2i32(br == bs) != 0 {
		goto aQ
	}
	aJ = aI
aR:
	df = m.G1
	if df == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dp = m.G1
	if dp == 1 {
		k = N
		l = t
		n = s
		o = g
		p = 0
		goto a
	}
	P = bt
	goto x
aK:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	O = c0
	aI = c2
	bq = c1
	goto aL
aT:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = O
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aI
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	bt = 0
	goto c
aM:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	br = c9
	goto aN
aO:
	m.StepsLeft = c - 1
	db = Fn9825(m, O)
	a = m.M
	c = m.StepsLeft
	v = db + 1
	goto aP
aQ:
	m.StepsLeft = c - 1
	dd = Fn4561(m, v)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aT
	}
	aJ = dd
	goto aR
aS:
	if v == 0 {
		goto d
	}
	if v == 0 {
		goto d
	}
	base.MemoryCopy(m, aJ, O, v)
d:
	bt = aJ
	goto c
y:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Q = dr
	goto z
A:
	m.StepsLeft = c - 1
	dt = Fn5837(m, Q, 59, 36)
	a = m.M
	c = m.StepsLeft
	bu = 1
	du = m.G1
	if du == bu {
		k = P
		l = Q
		n = s
		o = g
		p = bu
		goto a
	}
	h = dt
	goto B
C:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(h+4))) = cp
	*(*int64)(unsafe.Add(a, uint32(h+12))) = cp
	*(*int32)(unsafe.Add(a, uint32(h+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = 15104
	in = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = in
	io = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = io
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = P
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dw&32767 | dx<<15
	bv = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bv + 1
	dy = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = h
	dz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	R = dA - bw
	A = bw
	B = dz
	goto D
E:
	bx = 0
	dC = m.G1
	if dC == 2 {
		goto aU
	}
	T = A
	aL = R
	aM = B
	by = bx
aV:
	dL = m.G1
	if dL == 2 {
		goto aW
	}
	bz = bx
aX:
	dS = m.G1
	if dS == 0 {
		goto aY
	}
	aN = by
aZ:
	dU = m.G1
	bA = 0
	if base.B2i32(dU == bA)|base.B2i32(bz == bA) != 0 {
		goto a0
	}
	bB = T
a1:
	dX = m.G1
	if dX == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d7 = m.G1
	if d7 == 1 {
		k = R
		l = A
		n = B
		o = g
		p = 2
		goto a
	}
	V = bC
	goto F
aU:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	dI = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = dH
	aL = dI
	aM = dJ
	by = dK
	goto aV
a3:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aN
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 16
	bC = 0
	goto e
aW:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bz = dR
	goto aX
aY:
	dT = *(*int32)(unsafe.Add(a, _consts[8]))
	aN = dT
	goto aZ
a0:
	m.StepsLeft = c - 1
	dV = Fn7496(m, aN, T, aL, aM)
	a = m.M
	c = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a3
	}
	bB = dV
	goto a1
a2:
	bC = bB
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = V
	ay = V
	az = A
	aA = B
	aB = g
	goto b
I:
	bE = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bE
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	ea = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bF = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ea - bF
	eb = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = eb - bF
	ec = *(*int32)(unsafe.Add(a, uint32(b)+124))
	X = ec
	goto J
K:
	aP = 0
	ee = m.G1
	if ee == 2 {
		goto a4
	}
	Y = X
	aR = aP
	bG = aP
a5:
	em = m.G1
	if em == 2 {
		goto a6
	}
	bH = aP
a7:
	et = m.G1
	if et == 0 {
		goto a8
	}
	w = bG
a9:
	ev = m.G1
	bI = 0
	if base.B2i32(ev == bI)|base.B2i32(bH == bI) != 0 {
		goto ba
	}
	aS = aR
bb:
	ey = m.G1
	if ey == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eI = m.G1
	if eI == 1 {
		k = X
		l = aO
		n = W
		o = g
		p = 3
		goto a
	}
	Z = bJ
	goto L
a4:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 12
	ei = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ek = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	el = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	Y = ej
	aR = el
	bG = ek
	goto a5
bd:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = Y
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aR
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	bJ = 0
	goto f
a6:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bH = es
	goto a7
a8:
	m.StepsLeft = c - 1
	eu = Fn9825(m, Y)
	a = m.M
	c = m.StepsLeft
	w = eu + 1
	goto a9
ba:
	m.StepsLeft = c - 1
	ew = Fn4561(m, w)
	a = m.M
	c = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto bd
	}
	aS = ew
	goto bb
bc:
	if w == 0 {
		goto g
	}
	if w == 0 {
		goto g
	}
	base.MemoryCopy(m, aS, Y, w)
g:
	bJ = aS
	goto f
M:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aa = eK
	goto N
O:
	m.StepsLeft = c - 1
	eM = Fn5837(m, aa, 60, 32)
	a = m.M
	c = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		k = Z
		l = aa
		n = W
		o = g
		p = 4
		goto a
	}
	j = eM
	goto P
Q:
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = cq
	*(*int64)(unsafe.Add(a, uint32(j+12))) = cq
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 15360
	ip = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = iq
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = Z
	eP = *(*int32)(unsafe.Add(a, uint32(j)))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(j))) = eP&32767 | eQ<<15
	bK = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bK + 1
	eR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = j
	eS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ab = eT - bL
	C = bL
	D = eS
	goto R
S:
	bM = 0
	eV = m.G1
	if eV == 2 {
		goto be
	}
	ad = C
	aU = ab
	aV = D
	bN = bM
bf:
	e4 = m.G1
	if e4 == 2 {
		goto bg
	}
	bO = bM
bh:
	fb = m.G1
	if fb == 0 {
		goto bi
	}
	aW = bN
bj:
	fd = m.G1
	bP = 0
	if base.B2i32(fd == bP)|base.B2i32(bO == bP) != 0 {
		goto bk
	}
	bQ = ad
bl:
	fg = m.G1
	if fg == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fq = m.G1
	if fq == 1 {
		k = ab
		l = C
		n = D
		o = g
		p = 5
		goto a
	}
	af = bR
	goto T
be:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 16
	eZ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	e1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = e0
	aU = e1
	aV = e2
	bN = e3
	goto bf
bn:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aW
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 16
	bR = 0
	goto h
bg:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	bO = fa
	goto bh
bi:
	fc = *(*int32)(unsafe.Add(a, _consts[8]))
	aW = fc
	goto bj
bk:
	m.StepsLeft = c - 1
	fe = Fn7496(m, aW, ad, aU, aV)
	a = m.M
	c = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		goto bn
	}
	bQ = fe
	goto bl
bm:
	bR = bQ
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = af
	ay = af
	az = C
	aA = D
	aB = g
	goto b
W:
	bT = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bT
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	ft = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bU = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ft - bU
	fu = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = fu - bU
	fv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ag = fv
	goto X
Y:
	aY = 0
	fx = m.G1
	if fx == 2 {
		goto bo
	}
	ah = ag
	a0 = aY
	bV = aY
bp:
	fF = m.G1
	if fF == 2 {
		goto bq
	}
	bW = aY
br:
	fM = m.G1
	if fM == 0 {
		goto bs
	}
	x = bV
bt:
	fO = m.G1
	bX = 0
	if base.B2i32(fO == bX)|base.B2i32(bW == bX) != 0 {
		goto bu
	}
	a1 = a0
bv:
	fR = m.G1
	if fR == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f1 = m.G1
	if f1 == 1 {
		k = ag
		l = aX
		n = E
		o = g
		p = 6
		goto a
	}
	ai = bY
	goto Z
bo:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 12
	fB = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fD = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ah = fC
	a0 = fE
	bV = fD
	goto bp
bx:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ah
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 12
	bY = 0
	goto i
bq:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	bW = fL
	goto br
bs:
	m.StepsLeft = c - 1
	fN = Fn9825(m, ah)
	a = m.M
	c = m.StepsLeft
	x = fN + 1
	goto bt
bu:
	m.StepsLeft = c - 1
	fP = Fn4561(m, x)
	a = m.M
	c = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bx
	}
	a1 = fP
	goto bv
bw:
	if x == 0 {
		goto j
	}
	if x == 0 {
		goto j
	}
	base.MemoryCopy(m, a1, ah, x)
j:
	bY = a1
	goto i
aa:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aj = f3
	goto ab
ac:
	m.StepsLeft = c - 1
	f5 = Fn5837(m, aj, 61, 40)
	a = m.M
	c = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		k = ai
		l = aj
		n = E
		o = g
		p = 7
		goto a
	}
	f = f5
	goto ad
ae:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = cr
	*(*int64)(unsafe.Add(a, uint32(f+12))) = cr
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 15616
	ir = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = is
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ai
	f8 = *(*int32)(unsafe.Add(a, uint32(f)))
	f9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = f8&32767 | f9<<15
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bZ + 1
	ga = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = f
	gb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ak = gc - b0
	F = b0
	G = gb
	goto af
ag:
	b1 = 0
	ge = m.G1
	if ge == 2 {
		goto by
	}
	am = F
	a3 = ak
	a4 = G
	b2 = b1
bz:
	gn = m.G1
	if gn == 2 {
		goto bA
	}
	b3 = b1
bB:
	gv = m.G1
	if gv == 0 {
		goto bC
	}
	a5 = b2
bD:
	gx = m.G1
	b4 = 0
	if base.B2i32(gx == b4)|base.B2i32(b3 == b4) != 0 {
		goto bE
	}
	b5 = am
bF:
	gA = m.G1
	if gA == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gK = m.G1
	if gK == 1 {
		k = ak
		l = F
		n = G
		o = g
		p = 8
		goto a
	}
	ao = b6
	goto ah
by:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 16
	gi = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(al)))
	gk = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = gj
	a3 = gk
	a4 = gl
	b2 = gm
	goto bz
bH:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = 0
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a5
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 16
	b6 = 0
	goto k
bA:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	b3 = gu
	goto bB
bC:
	gw = *(*int32)(unsafe.Add(a, _consts[8]))
	a5 = gw
	goto bD
bE:
	m.StepsLeft = c - 1
	gy = Fn7496(m, a5, am, a3, a4)
	a = m.M
	c = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		goto bH
	}
	b5 = gy
	goto bF
bG:
	b6 = b5
	goto k
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ao
	ay = ao
	az = F
	aA = G
	aB = g
	goto b
ak:
	b8 = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b8
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	gN = *(*int32)(unsafe.Add(a, uint32(b+40)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = gN - b9
	gO = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = gO - b9
	gP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ap = gP
	goto al
am:
	a6 = 0
	gR = m.G1
	if gR == 2 {
		goto bI
	}
	aq = ap
	a8 = a6
	ca = a6
bJ:
	gZ = m.G1
	if gZ == 2 {
		goto bK
	}
	cb = a6
bL:
	g6 = m.G1
	if g6 == 0 {
		goto bM
	}
	y = ca
bN:
	g8 = m.G1
	cc = 0
	if base.B2i32(g8 == cc)|base.B2i32(cb == cc) != 0 {
		goto bO
	}
	a9 = a8
bP:
	hb = m.G1
	if hb == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hl = m.G1
	if hl == 1 {
		k = H
		l = ap
		n = I
		o = g
		p = 9
		goto a
	}
	J = cd
	goto an
bI:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(a7)))
	gX = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	aq = gW
	a8 = gY
	ca = gX
	goto bJ
bR:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = aq
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a8
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 12
	cd = 0
	goto l
bK:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	cb = g5
	goto bL
bM:
	m.StepsLeft = c - 1
	g7 = Fn9825(m, aq)
	a = m.M
	c = m.StepsLeft
	y = g7 + 1
	goto bN
bO:
	m.StepsLeft = c - 1
	g9 = Fn4561(m, y)
	a = m.M
	c = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		goto bR
	}
	a9 = g9
	goto bP
bQ:
	if y == 0 {
		goto m
	}
	if y == 0 {
		goto m
	}
	base.MemoryCopy(m, a9, aq, y)
m:
	cd = a9
	goto l
ao:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ar = hn
	goto ap
aq:
	m.StepsLeft = c - 1
	hp = Fn5837(m, ar, 62, 44)
	a = m.M
	c = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		k = H
		l = ar
		n = I
		o = J
		p = 10
		goto a
	}
	e = hp
	goto ar
as:
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = cs
	*(*int64)(unsafe.Add(a, uint32(e+12))) = cs
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 15872
	it = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = iu
	if aE != 0 {
		goto bS
	}
	ce = base.B2i32(H == 315)
bT:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ce
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	hs = *(*int32)(unsafe.Add(a, uint32(e)))
	ht = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = hs&32767 | ht<<15
	cf = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cf + 1
	hu = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = e
	hv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	as = hw - cg
	at = cg
	au = hv
	goto at
bS:
	ce = 2
	goto bT
au:
	ch = 0
	hy = m.G1
	if hy == 2 {
		goto bU
	}
	aw = at
	bb = as
	bc = au
	ci = ch
bV:
	hH = m.G1
	if hH == 2 {
		goto bW
	}
	cj = ch
bX:
	hO = m.G1
	if hO == 0 {
		goto bY
	}
	bd = ci
bZ:
	hQ = m.G1
	ck = 0
	if base.B2i32(hQ == ck)|base.B2i32(cj == ck) != 0 {
		goto b0
	}
	cl = aw
b1:
	hT = m.G1
	if hT == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h3 = m.G1
	if h3 == 1 {
		k = as
		l = at
		n = au
		o = J
		p = 11
		goto a
	}
	be = cm
	goto av
bU:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 16
	hC = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = *(*int32)(unsafe.Add(a, uint32(av)))
	hE = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(av)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = hD
	bb = hE
	bc = hF
	ci = hG
	goto bV
b3:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = 0
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bd
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 16
	cm = 0
	goto n
bW:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	cj = hN
	goto bX
bY:
	hP = *(*int32)(unsafe.Add(a, _consts[8]))
	bd = hP
	goto bZ
b0:
	m.StepsLeft = c - 1
	hR = Fn7496(m, bd, aw, bb, bc)
	a = m.M
	c = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto b3
	}
	cl = hR
	goto b1
b2:
	cm = cl
	goto n
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = be
	goto ax
ay:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	bf = base.B2i32(h6&1 == 0)
	aC = 2
	goto az
aA:
	if bf != 0 {
		co = aC
		goto aE
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bg = h8
	goto aB
aC:
	m.StepsLeft = c - 1
	ia = Fn6178(m, b, bg, 2, 9347)
	a = m.M
	c = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		k = bg
		l = aC
		n = aA
		o = aB
		p = 12
		goto a
	}
	cn = ia
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	m.G0 = d + 16
	m.StepsLeft = c
	return aF
}
func Fn978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, bO, bP, bQ, bR, bS, e, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b, z, k, C, q, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, b6, b7, b8, b9, ca, cb, cc, D, cd, aS, aT, d, aU, r, l int32
	var aV, ab, ac, j, ad, ce, cf, A, cg, aW, ch, aX, aY, ci, cj, E int32
	var ck, ae, af, ag, ah, F, cl, s, n, cm, G, cn, co, aZ, a0, ai int32
	var a1, aj, a2, H, cp, cq, I, ak, al, a3, am, a4, B, t, an, ao int32
	var J, K, L, cr, ap, cs, ct, N, cu, a5, cv, a6, a7, O, a8, a9 int32
	var cw, ba, aq, P, bb, Q, ar, cx, cy, cz, bc, bd, R, S, be, cA int32
	var bf, bg, cB, bh, bi, bj, bk, u, bl, o, as, at, cC, bm, T, U int32
	var cD, V, cE, cF, cG, cH, W, cI, X, h, cJ, bn, cK, bo, cL, cM int32
	var bp, cN, cO, cP, cQ, au, cR, av, bq, aw, cS, cT, v, cU, br, ax int32
	var cV, cW, cX, bs, bt, g, Y, bu, Z, cY, cZ, p, c0, bv, bw, c1 int32
	var bx, by, c2, bz, bA, ay, c3, c4, bB, c5, c6, az, aA, c7, c8, c9 int32
	var bC, bD, da, db, aB, aC, aD, bE, bF, dc, dd, bG, w, x, y, bH int32
	var de, bI, bJ, bK, aa, bL, bM, bN, aE, aF, aG, aH, aI, aJ, df, dg int32
	var dh, di, dj, dk, f, dl, dm, dn int32
	var do, dp, dq, dr int64
	i = 0
	bO = m.G1
	if bO == 2 {
		goto k
	}
	b = l0
	z = l1
	k = l2
	C = l3
	q = l4
	aK = i
	aL = i
	aM = i
	aN = i
	aO = i
	aP = i
	aQ = i
	aR = i
l:
	b6 = m.G1
	if b6 == 2 {
		goto m
	}
	D = i
n:
	cd = m.G1
	if cd == 0 {
		goto o
	}
	aT = aK
	d = aN
	aU = aO
	r = aQ
	l = aR
p:
	aV = aT
	ab = aL
	ac = aM
	j = aU
	ad = aP
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ce = m.G1
	if ce == 0 {
		goto r
	}
	A = aV
s:
	cg = m.G1
	if A != 0 {
		goto t
	}
	aW = 1
u:
	if aW == 0 {
		ae = A
		goto f
	}
	ch = m.G1
	aX = 0
	if base.B2i32(ch == aX)|base.B2i32(D == aX) != 0 {
		goto v
	}
	E = A
w:
	ck = m.G1
	if ck == 0 {
		goto x
	}
	ae = E
f:
	af = ae
	ag = ab
	ah = ac
	F = ad
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cl = m.G1
	if cl == 0 {
		goto y
	}
	ao = af
	J = ag
	K = ah
	L = F
z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(D == 1) != 0 {
		goto A
	}
	N = ao
B:
	cu = m.G1
	if N != 0 {
		goto C
	}
	a5 = 1
D:
	if a5 == 0 {
		af = N
		ag = J
		ah = K
		F = L
		goto g
	}
	cv = m.G1
	if cv == 0 {
		goto E
	}
	a6 = N
	a7 = J
	O = K
	a8 = L
F:
	if j < O {
		goto G
	}
	a9 = j
H:
	cw = m.G1
	if cw != 0 {
		goto I
	}
	ba = a9
J:
	aq = a6
	P = a7
	bb = O
	Q = a8
	ar = ba
K:
	cx = m.G1
	if cx == 0 {
		goto L
	}
	bc = aq
	bd = P
	R = bb
	S = ar
	be = Q
M:
	cA = m.G1
	if cA != 0 {
		goto N
	}
	if S < R {
		goto O
	}
	bf = S
P:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	bh = bg
	bi = bf
	bj = cB
	bk = 0
Q:
	u = bh
	bl = bd
	o = bi
	as = bj
	at = bk
R:
	cC = m.G1
	if cC == 0 {
		goto S
	}
	T = bl
	U = as
T:
	cD = m.G1
	if cD == 0 {
		goto U
	}
	X = u
	h = U
V:
	cJ = m.G1
	if X != 0 {
		goto W
	}
	bn = 1
X:
	if bn == 0 {
		goto h
	}
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(D == 2) != 0 {
		goto Y
	}
	bp = X
Z:
	cN = m.G1
	if cN == 0 {
		goto aa
	}
h:
	cO = m.G1
	if cO == 0 {
		goto ab
	}
a:
	de = m.G1
	if de == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 52
	bS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = bT
	z = b5
	k = bU
	C = bV
	q = bW
	aK = bX
	aL = bY
	aM = bZ
	aN = b0
	aO = b1
	aP = b2
	aQ = b3
	aR = b4
	goto l
c:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aJ
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 52
	m.StepsLeft = c
	return 0
m:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	D = cc
	goto n
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aS
	do = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(q))) = do
	aT = aS
	d = k + 8
	aU = 0
	r = b + 112
	l = k + 4
	goto p
r:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	A = cf
	goto s
t:
	aW = cg
	goto u
v:
	aY = 1
	m.StepsLeft = c - 1
	ci = Fn759(m, b, aY)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == aY {
		aE = A
		aF = ab
		aG = ac
		aH = j
		aI = ad
		aJ = 0
		goto c
	}
	E = ci
	goto w
x:
	if E != 0 {
		ae = E
		goto f
	}
	m.StepsLeft = c
	return 0
y:
	s = *(*int32)(unsafe.Add(a, uint32(z)))
	if s != 0 {
		goto ad
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if a1 != 32 {
		a6 = ai
		a7 = s
		O = a0
		a8 = a1
		goto F
	}
	aj = ai
	a2 = a0
ae:
	H = 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2 + H
	cp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp + H
	cq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = cq - H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	ak = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if 0 <= ak {
		B = ak
		t = H
		goto d
	}
	al = ak & 255
	a3 = base.B2i32(al&224 != 192)
	if a3 == 0 {
		B = a3
		t = 2
		goto d
	}
	am = base.B2i32(al&240 != 224)
	if am == 0 {
		B = am
		t = 3
		goto d
	}
	if al&248 == 240 {
		goto af
	}
	a4 = 0
ag:
	B = am
	t = a4
d:
	an = t + aj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	if I != 0 {
		af = an
		ag = t
		ah = I
		F = B
		goto g
	}
	ao = an
	J = t
	K = I
	L = B
	goto z
ad:
	n = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cm = base.B2i32(s <= n)
	if s <= n {
		bc = cm
		bd = s
		R = n
		S = j
		be = F
		goto M
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cn == 32 {
		aj = G
		a2 = n
		goto ae
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if j < n {
		goto ah
	}
	aZ = j
ai:
	aq = G
	P = s
	bb = n
	Q = co
	ar = aZ
	goto K
ah:
	aZ = n
	goto ai
af:
	a4 = 4
	goto ag
A:
	ap = 1
	m.StepsLeft = c - 1
	cs = Fn759(m, b, ap)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == ap {
		aE = ao
		aF = J
		aG = K
		aH = j
		aI = L
		aJ = ap
		goto c
	}
	N = cs
	goto B
C:
	a5 = cu
	goto D
E:
	m.StepsLeft = c
	return 0
G:
	a9 = O
	goto H
I:
	ba = j
	goto J
L:
	if Q&255 != 9 {
		u = aq
		bl = P
		o = ar
		as = Q
		at = base.B2i32(P == 0)
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16831534
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16897249
	dp = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	cy = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cy
	dq = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	cz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cz
	m.StepsLeft = c
	return 0
N:
	bh = bc
	bi = S
	bj = be
	bk = R
	goto Q
O:
	bf = R
	goto P
S:
	bm = as & 255
	T = bm
	U = bm - 10
	goto T
U:
	switch U {
	case 0, 3:
		W = U
		goto e
	case 1, 2:
		goto a
	default:
	}
	V = base.B2i32(T == 226)
	if V == 0 {
		goto aj
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if cF != 128 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if cG == 168 {
		W = V
		goto e
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if cH != 169 {
		goto a
	}
	W = V
e:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = base.B2i32(1 < uint32(cI))
	h = W
	goto V
aj:
	if T != 194 {
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if cE == 133 {
		W = V
		goto e
	}
	goto a
W:
	bn = cJ
	goto X
Y:
	bo = 2
	m.StepsLeft = c - 1
	cL = Fn759(m, b, bo)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		aE = X
		aF = T
		aG = at
		aH = o
		aI = h
		aJ = bo
		goto c
	}
	bp = cL
	goto Z
aa:
	if bp != 0 {
		goto h
	}
	m.StepsLeft = c
	return 0
ab:
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(cQ+5) < uint32(cP) {
		goto ak
	}
	au = 1
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	bq = (cR - av) << (uint(au) % 32)
	if uint32(bq) <= uint32(au) {
		goto al
	}
	aw = bq
am:
	if av != 0 {
		goto an
	}
	m.StepsLeft = c - 1
	cT = Fn9833(m, aw)
	a = m.M
	c = m.StepsLeft
	v = cT
ao:
	if v == 0 {
		goto ap
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = cU - br
	if ax != 0 {
		goto aq
	}
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + (cV - br)
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = v + (cW-cX)<<(uint(bs)%32)
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	bt = bs
as:
	if bt == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		m.StepsLeft = c
		return 0
	}
ak:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bu = Y - 10
	switch bu {
	case 0:
		goto at
	case 1, 2:
		w = g
		x = bu
		y = h
		goto b
	case 3:
		goto au
	default:
	}
	Z = base.B2i32(Y == 194)
	if Y == 194 {
		goto av
	}
	if Y != 226 {
		w = g
		x = Z
		y = h
		goto b
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cY != 128 {
		w = g
		x = Z
		y = h
		goto b
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if cZ&254 != 168 {
		w = g
		x = Z
		y = h
		goto b
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g + p
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bv + p
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(c0)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw + p
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + p
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(c1)
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by + p
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = bz + p
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(c2)
	aB = bA
	aC = p
i:
	aD = aC
	bE = aB
	bF = -1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD + dc
	dd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dd + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG + bF
	w = bG
	x = aD
	y = bE
b:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bH
	dr = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dr
	aV = bH
	ab = w
	ac = x
	j = o
	ad = y
	goto q
al:
	aw = au
	goto am
an:
	m.StepsLeft = c - 1
	cS = Fn9836(m, av, aw)
	a = m.M
	c = m.StepsLeft
	v = cS
	goto ao
ap:
	bt = 0
	goto as
aq:
	base.MemoryFill(m, v+ax, int32(0), ax)
	goto ar
av:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if c9 != 133 {
		w = g
		x = Z
		y = h
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + bD
	da = 10
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(da)
	db = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = db + 2
	aB = h
	aC = bD
	goto i
j:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = az + aA
	c7 = 10
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c8 + aA
	aB = h
	aC = aA
	goto i
at:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	az = c6
	goto j
au:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if c3 != 10 {
		az = ay
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
	c4 = 10
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(c4)
	bB = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c5 + bB
	aD = bB
	bE = h
	bF = -2
	goto aw
ac:
	if at == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	bI = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bK = bJ + bI
	if bK < o {
		goto ay
	}
	aa = bK
az:
	if base.B2i32(bJ < o)&base.B2i32(0 < aa) != 0 {
		goto aA
	}
	bL = 1
	if aa <= bL {
		goto aB
	}
	bM = aa
aC:
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	bN = 1
aD:
	m.StepsLeft = c
	return bN
ax:
	m.StepsLeft = c
	return 1
ay:
	aa = o
	goto az
aA:
	bN = bI
	goto aD
aB:
	bM = bL
	goto aC
}
func Fn1231(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bG, K, bH, C, bI, aa, bJ, bK, bL, bM, bN, bO, ab, ac, D, bP int32
	var ad, L, bQ, ae, N, bR, af, ag, ah, E, ai, aj, l, ak, bS, bT int32
	var bU, bV, F, n, al, s, t, G, am, bW, bX, bY, bZ, b0, b1, y int32
	var o, an, ao, b2, p, b3, ap, aq, b4, b5, ar, as, b6, b7, at, au int32
	var b8, b9, av, aw, ca, cb, ax, ay, cc, cd, az, aA, ce, cf, aB, aC int32
	var cg, ch, q, aD, z, ci, cj, r, u, v, aE, aF, H, O, ck, P int32
	var aG, A, cl, cm, cn, Q, aH, co, cp, aI, cq, aJ, cr, aK, cs, ct int32
	var R, aL, cu, aM, cv, cw, cx, B, aN, aO, aP, cy, aQ, cz, cA, cB int32
	var cC, cD, cE, cF, cG, w, S, aR, I, cH, T, aS, cI, U, aT, cJ int32
	var cK, aU, aV, x, cL, aW, aX, cM, aY, cN, aZ, cO, cP, cQ, cR, a0 int32
	var cS, cT, cU, V, cV, a1, a2, cW, cX, cY, W, a3, X, cZ, a4, c0 int32
	var i, c, a5, a6, a7, c1, c2, a8, c3, c4, a9, ba, c5, c6, c7, c8 int32
	var bb, bc, bd, f, c9, da, db, dc, dd, de, be, df, dg, dh, bf, J int32
	var bg, bh, Y, di, bi, dj, j, d, bj, bk, bl, dk, dl, bm, dm, dn int32
	var bn, bo, do, dp, dq, dr, bp, bq, br, g, ds, dt, du, dv, dw, dx int32
	var bs, dy, dz, dA, bt, dB, bu, Z, dC, bv, dD, k, e, bw, bx, by int32
	var dE, dF, bz, dG, dH, bA, bB, dI, dJ, dK, dL, bC, bD, bE, h, dM int32
	var dN, dO, dP, dQ, dR, bF, dS, dT, dU int32
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(bG) <= 261 {
		goto l
	}
m:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aa = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL+C+2))))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ab = bK & int32(int64(bM)^int64(bN<<(uint(bO)%32)))
	ac = bJ + ab<<(uint(aa)%32)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	*(*uint16)(unsafe.Add(a, uint32(bH+C&bI<<(uint(aa)%32)))) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ab
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(C)
	if D == 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(bP-262) < uint32(C-D) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(L) < uint32(bQ) {
		goto n
	}
	ae = int32(uint32(ad) >> 2)
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	af = N - bR + 262
	if uint32(af) <= uint32(N) {
		goto p
	}
	ag = 0
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(ah) < uint32(E) {
		goto r
	}
	ai = E
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = aj + N
	ak = L + l
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ak-1))))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = D
	n = L
	al = ae
	s = bS
	t = bT
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F + aj
	am = G + n
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bW != s {
		r = n
		u = s
		v = t
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(am-1))))
	if bX != t {
		r = n
		u = s
		v = t
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bY != bZ {
		r = n
		u = s
		v = t
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if b0 != b1 {
		r = n
		u = s
		v = t
		goto b
	}
	y = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = l + y
	an = 3
	ao = o + an
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	p = y + G
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(p+an))))
	if b2 != b3 {
		q = ao
		goto a
	}
	ap = 4
	aq = o + ap
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+ap))))
	if b4 != b5 {
		q = aq
		goto a
	}
	ar = 5
	as = o + ar
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+ar))))
	if b6 != b7 {
		q = as
		goto a
	}
	at = 6
	au = o + at
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(p+at))))
	if b8 != b9 {
		q = au
		goto a
	}
	av = 7
	aw = o + av
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p+av))))
	if ca != cb {
		q = aw
		goto a
	}
	ax = 8
	ay = o + ax
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(p+ax))))
	if cc != cd {
		q = ay
		goto a
	}
	az = 9
	aA = o + az
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(p+az))))
	if ce != cf {
		q = aA
		goto a
	}
	aB = y + 8
	aC = 10
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(o+aC))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(p+aC))))
	if cg == ch {
		goto v
	}
w:
	q = aB + l + 2
a:
	aD = q - (l + 258)
	z = aD + 258
	if z <= n {
		r = n
		u = s
		v = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = F
	if ai <= z {
		goto x
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(z+l))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aD+l+257))))
	r = z
	u = ci
	v = cj
b:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(bV+F&bU<<1))))
	if uint32(aE) <= uint32(ag) {
		H = r
		goto e
	}
	aF = al - 1
	if aF != 0 {
		F = aE
		n = r
		al = aF
		s = u
		t = v
		goto t
	}
	H = r
e:
	if uint32(H) < uint32(E) {
		goto y
	}
	O = E
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = O
	P = O
A:
	if 3 <= uint32(P) {
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+cK))))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = aV + x
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+cL))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = aX + x
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	*(*uint8)(unsafe.Add(a, uint32(aX+cM))) = uint8(aW)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = aY + x
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	*(*uint8)(unsafe.Add(a, uint32(aY+cN))) = uint8(aU)
	aZ = l0 + 148 + aU<<2
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	cP = cO + x
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cQ - x
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a0 = cR + x
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a0
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	if cS != cT {
		goto c
	}
	W = a0
f:
	a3 = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if a3 <= X {
		goto C
	}
	a4 = a3
D:
	m.StepsLeft = b - 1
	Fn1246(m, l0, a4, W-X, 0)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	if a5 == 16 {
		goto E
	}
	if a5 < 8 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ba + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(ba+c5))) = uint8(c6)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = uint16(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	bb = c8 - 8
G:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = bb
F:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(bc) < uint32(bd) {
		goto H
	}
	f = bd
I:
	if f == 0 {
		goto g
	}
	if f != 0 {
		goto J
	}
K:
	db = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = db + f
	dc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dc + f
	dd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = dd + f
	de = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = de - f
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be - f
	if be != f {
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = df
g:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+16))
	if dh != 0 {
		goto c
	}
	m.StepsLeft = b
	return 0
L:
	bf = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(bf) <= uint32(J) {
		goto M
	}
	bg = J
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = bg
	if l1 == 4 {
		goto O
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if dB == 0 {
		goto h
	}
	bu = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bu <= Z {
		goto P
	}
	bv = bu
Q:
	m.StepsLeft = b - 1
	Fn1246(m, l0, bv, J-Z, 0)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dD
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if bw == 16 {
		goto R
	}
	if bw < 8 {
		goto S
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bB + 1
	dI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(bB+dI))) = uint8(dJ)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))) = uint16(dK)
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	bC = dL - 8
T:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = bC
S:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(bD) < uint32(bE) {
		goto U
	}
	h = bE
V:
	if h == 0 {
		goto i
	}
	if h != 0 {
		goto W
	}
X:
	dO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dO + h
	dP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dP + h
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dQ + h
	dR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dR - h
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bF - h
	if bF != h {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dS
i:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	if dU != 0 {
		goto h
	}
	m.StepsLeft = b
	return 0
d:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	P = ck
	goto A
l:
	m.StepsLeft = b - 1
	Fn1227(m, l0)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1 != 0 {
		goto Y
	}
	if !(262 <= uint32(K)) {
		m.StepsLeft = b
		return 0
	}
Y:
	if K == 0 {
		goto L
	}
	if uint32(K) < 3 {
		goto d
	}
	goto m
n:
	ae = ad
	goto o
p:
	ag = af
	goto q
r:
	ai = ah
	goto s
v:
	if uint32(y+2) < 250 {
		y = aB
		goto u
	}
	goto w
x:
	H = z
	goto e
y:
	O = H
	goto z
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	V = cU + B
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = V
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = cV + V
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a2
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a1+1))))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cW & int32(int64(cX)^int64(a2<<(uint(cY)%32)))
	if aO != aP {
		goto c
	}
	W = V
	goto f
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = aG + A
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = cm - cn
	*(*uint8)(unsafe.Add(a, uint32(aG+cl))) = uint8(Q)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = aH + A
	co = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	cp = int32(uint32(Q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aH+co))) = uint8(cp)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = aI + A
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	aJ = P - 3
	*(*uint8)(unsafe.Add(a, uint32(aI+cq))) = uint8(aJ)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aJ&255)+uint32(_consts[16]))))
	aK = l0 + 1176 + cr<<2
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	ct = cs + A
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(ct)
	R = (Q - A) & 65535
	if uint32(R) < 256 {
		goto Z
	}
	aL = int32(uint32(R)>>7) + 17920064
aa:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = l0 + 2440 + cu<<2
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	cw = cv + 1
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aN = cx - B
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(cy) < uint32(B) {
		goto j
	}
	if uint32(aN) < 3 {
		goto j
	}
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = B - aQ
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = cz + aQ
	S = B - 2
	aR = cA
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = w
	I = 1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(w+cF+2))))
	T = int32(int64(cH)^int64(aR<<(uint(cG)%32))) & cE
	aS = cD + T<<(uint(I)%32)
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	*(*uint16)(unsafe.Add(a, uint32(cC+w&cB<<(uint(I)%32)))) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = T
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(w)
	U = w + I
	aT = S - I
	if aT != -1 {
		w = U
		S = aT
		aR = T
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = U
	if aO != aP {
		goto c
	}
	W = U
	goto f
Z:
	aL = R + 17919808
	goto aa
C:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a4 = cZ + X
	goto D
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6 + a7
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(a6+c1))) = uint8(c2)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8 + a7
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(a8+c3))) = uint8(c4)
	a9 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = uint16(a9)
	bb = a9
	goto G
H:
	f = bc
	goto I
J:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	da = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, c9, da, f)
	goto K
M:
	bg = bf
	goto N
O:
	bh = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bh <= Y {
		goto ac
	}
	bi = bh
ad:
	m.StepsLeft = b - 1
	Fn1246(m, l0, bi, J-Y, 1)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dj
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if bj == 16 {
		goto ae
	}
	if bj < 8 {
		goto af
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bo + 1
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(bo+do))) = uint8(dp)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = uint16(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	bp = dr - 8
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))) = bp
af:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(bq) < uint32(br) {
		goto ah
	}
	g = br
ai:
	if g == 0 {
		goto k
	}
	if g != 0 {
		goto aj
	}
ak:
	du = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = du + g
	dv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dv + g
	dw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = dw + g
	dx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dx - g
	bs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bs - g
	if bs != g {
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dy
k:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	if dA != 0 {
		goto al
	}
	bt = 2
am:
	m.StepsLeft = b
	return bt
ac:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = di + Y
	goto ad
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bk + bl
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(bk+dk))) = uint8(dl)
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bm + bl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(bm+dm))) = uint8(dn)
	bn = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = uint16(bn)
	bp = bn
	goto ag
ah:
	g = bq
	goto ai
aj:
	ds = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, ds, dt, g)
	goto ak
al:
	bt = 3
	goto am
h:
	m.StepsLeft = b
	return 1
P:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = dC + Z
	goto Q
R:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	by = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bx + by
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(bx+dE))) = uint8(dF)
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bz + by
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(bz+dG))) = uint8(dH)
	bA = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))) = uint16(bA)
	bC = bA
	goto T
U:
	h = bD
	goto V
W:
	dM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, dM, dN, h)
	goto X
}
func Fn1437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, ea, eb, ec, ed, ee, B, ef, eg, eh, ei, ej, ek, el, em, en int32
	var aO, C, t, ci, cj, ck, cl, cm, K, eo, ep, eq, er, es, et, eu int32
	var e, ev, cn, co, u, Z, aP, aQ, L, ew, ex, cp, ey, cq, cr, cs int32
	var ez, aR, g, c, d, eA, ct, eB, eC, eD, eE, eF, cu, eG, eH, aS int32
	var bl, eI, eJ, eK, eL, eM, eN, eO, eP, cv, eQ, eR, cw, eS, eT, eU int32
	var eV, eW, eX, eY, cx, eZ, e0, e1, cy, e2, bm, e3, aa, e4, cz, cA int32
	var ab, bn, f, h, e5, aT, bo, bp, e6, cB, e7, e8, bq, e9, cC, br int32
	var cD, cE, E, ac, aU, fa, cF, fb, cG, fc, fd, fe, ff, fg, fh, fi int32
	var F, fj, fk, fl, fm, fn, fo, fp, cH, fq, cI, fr, fs, ft, cJ, fu int32
	var fv, cK, cL, fw, fx, fy, fz, fA, fB, cM, fC, fD, fE, fF, fG, cN int32
	var fH, ad, fI, cO, cP, cQ, ae, fJ, fK, z, cR, fL, fM, fN, bs, fO int32
	var O, fP, P, fQ, cS, fR, Q, fS, fT, fU, fV, fW, af, fX, fY, fZ int32
	var f0, f1, aV, cT, cU, cV, cW, f2, f3, f4, f5, f6, f7, f8, aW, f9 int32
	var ga, cX, cY, cZ, bt, gb, gc, ag, ah, ai, aX, gd, c0, aY, ge, c1 int32
	var gf, gg, aj, gh, c2, R, c3, gi, c4, aZ, gj, gk, c5, gl, S, gm int32
	var bu, gn, c6, gp, gq, bv, gr, gs, c7, gt, bw, bx, by, bz, gu, gv int32
	var gw, gx, gy, gz, ak, gA, gB, gC, c8, gD, bA, gE, al, gF, gG, gH int32
	var bB, gI, v, N, gJ, x, gK, c9, gL, bC, gM, gN, da, db, dc, dd int32
	var a0, gO, gP, de, bD, df, am, gQ, gR, gS, an, gT, bE, gU, gV, gW int32
	var gX, gY, bF, gZ, g0, g1, w, dg, dh, g2, g3, g4, g5, g6, g7, g8 int32
	var di, g9, ha, dj, bG, a1, hb, hc, hd, dk, he, hf, a2, bH, hg, hh int32
	var hi, hj, hk, hl, hm, hn, ho, bI, hp, hq, hr, hs, ht, dl, dm, a3 int32
	var a4, hu, dn, a5, bJ, hv, T, hw, hx, hy, hz, hA, ao, hB, hC, hD int32
	var hE, hF, a6, do, dp, dq, dr, hG, hH, hI, hJ, hK, hL, hM, a7, hN int32
	var hO, ds, dt, du, bK, hP, hQ, ap, aq, ar, a8, hR, dv, a9, hS, dw int32
	var hT, hU, as, hV, dx, U, dy, hW, dz, ba, hX, hY, dA, hZ, V, h0 int32
	var bL, h1, dB, h2, h3, bM, h4, h5, dC, h6, bN, bO, bP, bQ, h7, h8 int32
	var h9, ia, ib, ic, at, id, ie, ig, dD, ih, bR, ii, bS, bb, ij, ik int32
	var il, dE, dF, y, im, in, bc, io, dG, ip, dH, bd, au, av, iq, ir int32
	var is, bT, it, G, dI, H, iu, A, iv, iw, ix, dJ, dK, I, aw, dL int32
	var dM, iy, iz, iA, bU, iB, W, iC, be, bf, iD, dN, iE, iF, iG, iH int32
	var iI, dO, iJ, iK, s, dP, iL, iM, iN, iO, iP, iQ, iR, dQ, iS, iT int32
	var dR, bV, iU, dS, iV, iW, bg, bW, bX, dT, iX, iY, iZ, i0, i1, i2 int32
	var i3, i4, dU, i5, i6, i7, bY, i8, bZ, i9, bh, b0, b1, ja, jb, jc int32
	var dV, ax, ay, az, aA, aB, jd, dW, dX, dY, dZ, aC, aD, X, aE, aF int32
	var aG, je, b2, b3, b4, b5, b6, b7, b8, b9, jf, jg, bi, jh, ji, jj int32
	var aH, aI, Y, aJ, aK, aL, aM, aN, jk, jl, bj, jm, jn, jo, d0, ca int32
	var cb, cc, cd, ce, cf, cg, jp, jq, bk, jr, js, jt, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, ju, jv, ch, jw, jx, jy, i, j, k, l, n, o int32
	var p, q, r, jz, jA, jB, jC, jD, jE, D, jF, jG, jH int32
	var d9 int64
	J = 0
	ea = m.G1
	if ea == 2 {
		goto p
	}
	aO = l0
	C = l1
	t = l2
	ci = J
	cj = J
	ck = J
	cl = J
	cm = J
	K = J
q:
	eo = m.G1
	if eo == 2 {
		goto r
	}
	e = J
s:
	ev = m.G1
	if ev == 0 {
		goto t
	}
	u = ci
	Z = cj
	aP = ck
	aQ = cl
	L = cm
u:
	ew = m.G1
	if ew == 0 {
		goto v
	}
	aR = aO
	g = Z
	c = aP
	d = aQ
w:
	eA = m.G1
	ct = 0
	if base.B2i32(eA == ct)|base.B2i32(e == ct) != 0 {
		goto x
	}
	bm = aR
y:
	e3 = m.G1
	if e3 == 0 {
		goto z
	}
	ab = bm
	bn = C
	f = L
	h = K
A:
	e5 = m.G1
	if e5 == 0 {
		goto B
	}
	bp = bn
C:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
E:
	e8 = m.G1
	if e8 == 0 {
		goto F
	}
	bq = bp
G:
	e9 = m.G1
	if e9 == 0 {
		goto H
	}
	E = ab
	ac = bq
	aU = t
I:
	fa = m.G1
	if ac != 0 {
		goto J
	}
	cF = 1
K:
	if cF != 0 {
		goto L
	}
	cQ = ac
	ae = aU
M:
	fJ = m.G1
	fK = m.G1
	if fK != 0 {
		goto N
	}
	z = base.B2i32(d == 0)
O:
	if z != 0 {
		goto P
	}
	cR = 1
Q:
	if cR != 0 {
		goto R
	}
	O = ae
S:
	fP = m.G1
	if fP == 0 {
		goto T
	}
	P = E
U:
	fQ = m.G1
	if P != 0 {
		goto V
	}
	cS = 1
W:
	if cS != 0 {
		goto X
	}
	al = O
Y:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
	bB = P
aa:
	gI = m.G1
	if gI == 0 {
		aC = bB
		aD = z
		X = al
		aE = g
		aF = d
		aG = f
		goto b
	}
	v = bB
	N = al
ab:
	gJ = m.G1
	if gJ != 0 {
		goto ac
	}
	x = base.B2i32(N != 2)
ad:
	gK = m.G1
	if gK == 0 {
		goto ae
	}
	am = z
af:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	an = N
ah:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 7) != 0 {
		goto ai
	}
aj:
	ht = m.G1
	if ht == 0 {
		goto ak
	}
	a3 = am
	a4 = an
h:
	hu = m.G1
	if x != 0 {
		goto al
	}
	dn = 1
am:
	if dn == 0 {
		bS = a3
		bb = a4
		goto an
	}
	a5 = a3
	bJ = a4
ao:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
	bR = bJ
aq:
	ii = m.G1
	if ii == 0 {
		dF = a5
		y = bR
		goto ar
	}
	bS = a5
	bb = bR
an:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(e == 9) != 0 {
		goto as
	}
	dE = bS
at:
	dF = dE
	y = bb
ar:
	im = m.G1
	if im == 0 {
		goto au
	}
	bc = dF
av:
	io = m.G1
	if io == 0 {
		goto aw
	}
	bd = v
	au = bc
	av = f
ax:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(e == 10) != 0 {
		goto ay
	}
	bT = bd
az:
	it = m.G1
	if it == 0 {
		ax = bT
		ay = au
		az = x
		aA = d
		aB = av
		goto c
	}
	G = bT
	dI = au
	H = av
aA:
	iu = m.G1
	if iu != 0 {
		goto aB
	}
	A = base.B2i32(y != 2)
aC:
	iv = m.G1
	iw = m.G1
	if iw != 0 {
		goto aD
	}
	if A != 0 {
		bh = G
		b0 = x
		b1 = d
		goto aE
	}
	ix = *(*int32)(unsafe.Add(a, uint32(G)+32))
	dJ = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(G)))
	I = dJ
	aw = dK
	dL = base.B2i32(uint32(c) <= uint32(dJ-dK))
aF:
	if dL != 0 {
		goto aG
	}
	dM = 1
aH:
	if dM != 0 {
		goto aI
	}
	W = G
aJ:
	iC = m.G1
	if iC == 0 {
		goto aK
	}
	bf = aw
aL:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(e == 12) != 0 {
		goto aM
	}
	bZ = W
aN:
	i9 = m.G1
	if i9 == 0 {
		ax = bZ
		ay = A
		az = I
		aA = bf
		aB = H
		goto c
	}
	bh = bZ
	b0 = I
	b1 = bf
aE:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(e == 13) != 0 {
		goto aO
	}
	dV = bh
aP:
	ax = dV
	ay = A
	az = b0
	aA = b1
	aB = H
c:
	jd = m.G1
	if jd == 0 {
		goto aQ
	}
	dY = ax
	dZ = y
aR:
	aC = dY
	aD = ay
	X = dZ
	aE = az
	aF = aA
	aG = aB
b:
	je = m.G1
	if je == 0 {
		goto aS
	}
	b2 = aC
	b3 = aD
	b4 = X
	b5 = aE
	b6 = c
	b7 = aF
	b8 = aG
	b9 = h
aT:
	jf = m.G1
	if jf == 0 {
		goto aU
	}
	bi = b2
aV:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(e == 14) != 0 {
		goto aW
	}
aX:
	jj = m.G1
	if jj == 0 {
		goto aY
	}
	aH = bi
	aI = b3
	Y = b4
	aJ = b5
	aK = b6
	aL = b7
	aM = b8
	aN = b9
d:
	jk = m.G1
	if jk == 0 {
		goto aZ
	}
	bj = aH
a0:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(e == 15) != 0 {
		goto a1
	}
a2:
	jo = m.G1
	if jo == 0 {
		goto a3
	}
	d0 = bj
	ca = aI
	cb = Y
	cc = aJ
	cd = aK
	ce = aL
	cf = aM
	cg = aN
a4:
	jp = m.G1
	if jp == 0 {
		goto a5
	}
	bk = d0
a6:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(e == 16) != 0 {
		goto a7
	}
a8:
	jt = m.G1
	if jt == 0 {
		goto a9
	}
	d1 = bk
	d2 = ca
	d3 = cb
	d4 = cc
	d5 = cd
	d6 = ce
	d7 = cf
	d8 = cg
ba:
	ju = m.G1
	if ju == 0 {
		goto bb
	}
	ch = d1
bc:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(e == 17) != 0 {
		goto bd
	}
be:
	jy = m.G1
	if jy == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 36
	ee = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	eg = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(B)+24))
	el = *(*int32)(unsafe.Add(a, uint32(B)+28))
	em = *(*int32)(unsafe.Add(a, uint32(B)+32))
	en = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aO = ef
	C = en
	t = eg
	ci = eh
	cj = ei
	ck = ej
	cl = ek
	cm = el
	K = em
	goto q
a:
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = r
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 4
	jE = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = q
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 36
	m.StepsLeft = b
	return 0
r:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	e = eu
	goto s
t:
	cn = m.G0
	co = cn + -64
	m.G0 = co
	u = co
	Z = 2
	aP = -1
	aQ = 1
	L = cn
	goto u
v:
	switch aO {
	case 0:
		cq = Z
		cr = aP
		cs = aQ
	case 1:
		cp = Z
		goto i
	case 2:
		goto bg
	default:
		b2 = aO
		b3 = C
		b4 = t
		b5 = Z
		b6 = aP
		b7 = aQ
		b8 = L
		b9 = K
		goto aT
	}
bh:
	ez = *(*int32)(unsafe.Add(a, _consts[17]))
	aR = ez
	g = cq
	c = cr
	d = cs
	goto w
i:
	ey = *(*int32)(unsafe.Add(a, uint32(C)))
	cq = cp
	cr = ey >> 1
	cs = 0
	goto bh
bg:
	ex = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cp = ex
	goto i
x:
	eB = m.G1
	if eB == 2 {
		goto bi
	}
	aS = t
	bl = aR
bj:
	eI = m.G1
	eJ = m.G1
	if eJ == 2 {
		goto bk
	}
	cv = 0
bl:
	if base.B2i32(eI == 0)|base.B2i32(cv == 0) != 0 {
		goto bm
	}
	cw = aS
bn:
	eS = m.G1
	if eS == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e2 = m.G1
	if e2 == 1 {
		i = aR
		j = C
		k = t
		l = g
		n = c
		o = d
		p = L
		q = K
		r = 0
		goto a
	}
	bm = cy
	goto y
bi:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 8
	eF = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(cu)))
	eH = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	aS = eG
	bl = eH
	goto bj
bp:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aS
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = bl
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 8
	cy = 0
	goto j
bk:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	cv = eP
	goto bl
bm:
	m.StepsLeft = b - 1
	eQ = Fn8454(m, aS, bl, 2)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		goto bp
	}
	cw = eQ
	goto bn
bo:
	cy = cw
	goto j
z:
	if bm&-3 != 0 {
		goto bq
	}
	aa = 17922868
br:
	if t == 0 {
		aH = aa
		aI = C
		Y = t
		aJ = g
		aK = c
		aL = d
		aM = L
		aN = K
		goto d
	}
	if t&3 != 0 {
		aH = aa
		aI = C
		Y = t
		aJ = g
		aK = c
		aL = d
		aM = L
		aN = K
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if e4&31 != 12 {
		aH = aa
		aI = C
		Y = t
		aJ = g
		aK = c
		aL = d
		aM = L
		aN = K
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cA = cz & -2
	ab = aa
	bn = cA
	f = cA
	h = cz
	goto A
bq:
	aa = 17922804
	goto br
B:
	aT = bn
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == aT {
		bq = aT
		goto G
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	if bo != 0 {
		aT = bo
		goto bs
	}
	bp = bo
	goto C
D:
	m.StepsLeft = b - 1
	Fn3988(m, f, ab)
	a = m.M
	b = m.StepsLeft
	cB = 1
	e7 = m.G1
	if e7 == cB {
		i = ab
		j = bp
		k = t
		l = g
		n = c
		o = d
		p = f
		q = h
		r = cB
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cC = t + 20
	if h&1 == 0 {
		goto bt
	}
	cD = cC
bu:
	cE = 2
	E = cD
	ac = base.B2i32(g == cE)
	aU = cE
	goto I
bt:
	br = *(*int32)(unsafe.Add(a, uint32(cC)))
	if br == 0 {
		d0 = br
		ca = bq
		cb = t
		cc = g
		cd = c
		ce = d
		cf = f
		cg = h
		goto a4
	}
	cD = br
	goto bu
J:
	cF = fa
	goto K
L:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 2) != 0 {
		goto bv
	}
	ad = aU
bw:
	fI = m.G1
	if fI == 0 {
		goto bx
	}
	cP = ac
by:
	cQ = cP
	ae = ad
	goto M
bv:
	cG = 0
	fc = m.G1
	if fc == 2 {
		goto bz
	}
	F = g
bA:
	fj = m.G1
	if fj == 2 {
		goto bB
	}
	cH = cG
bC:
	fq = m.G1
	if fq != 0 {
		goto bD
	}
	cI = base.B2i32(F == 0)
bE:
	fr = m.G1
	if fr == 0 {
		goto bF
	}
bG:
	ft = m.G1
	cJ = 0
	if base.B2i32(ft == cJ)|base.B2i32(cH == cJ) != 0 {
		goto bH
	}
	cK = F
bI:
	cL = cK
bJ:
	fw = m.G1
	if fw == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fH = m.G1
	if fH == 1 {
		i = E
		j = ac
		k = aU
		l = g
		n = c
		o = d
		p = f
		q = h
		r = 2
		goto a
	}
	ad = cN
	goto bw
bz:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	F = fi
	goto bA
bL:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cM = 4
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + cM
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = F
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + cM
	cN = 0
	goto k
bB:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	cH = fp
	goto bC
bD:
	cI = cG
	goto bE
bF:
	if cI != 0 {
		goto l
	}
	if F&3 != 0 {
		goto l
	}
	fs = *(*int32)(unsafe.Add(a, uint32(F)))
	if fs&31 == 5 {
		cL = F
		goto bJ
	}
l:
	goto bG
bH:
	m.StepsLeft = b - 1
	fu = Fn6065(m, F, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bL
	}
	cK = fu
	goto bI
bK:
	cN = cL
	goto k
bx:
	cO = base.B2i32(ad == 2)
	if ad == 2 {
		d1 = E
		d2 = cO
		d3 = ad
		d4 = g
		d5 = c
		d6 = d
		d7 = f
		d8 = h
		goto ba
	}
	cP = cO
	goto by
N:
	z = cQ
	goto O
P:
	cR = fJ
	goto Q
R:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(e == 3) != 0 {
		goto bM
	}
	bs = ae
bN:
	fO = m.G1
	if fO == 0 {
		aC = E
		aD = z
		X = bs
		aE = g
		aF = d
		aG = f
		goto b
	}
	O = bs
	goto S
bM:
	m.StepsLeft = b - 1
	fM = Fn1446(m, E, ae)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		i = E
		j = z
		k = ae
		l = g
		n = c
		o = d
		p = f
		q = h
		r = 3
		goto a
	}
	bs = fM
	goto bN
T:
	if c != 0 {
		v = E
		N = O
		goto ab
	}
	P = base.B2i32(O != 2)
	goto U
V:
	cS = fQ
	goto W
X:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(e == 4) != 0 {
		goto bO
	}
	bA = O
bP:
	gE = m.G1
	if gE == 0 {
		aC = P
		aD = z
		X = bA
		aE = g
		aF = d
		aG = f
		goto b
	}
	al = bA
	goto Y
bO:
	Q = 0
	fS = m.G1
	if fS == 2 {
		goto bQ
	}
	aV = Q
	cT = Q
	cU = Q
	cV = Q
	cW = Q
bR:
	f2 = m.G1
	if f2 == 2 {
		goto bS
	}
	aW = Q
bT:
	f9 = m.G1
	if f9 == 0 {
		goto bU
	}
	ag = cT
	ah = cU
	ai = cV
	aX = cW
bV:
	gd = m.G1
	if gd == 0 {
		goto bW
	}
	aY = aV
bX:
	ge = m.G1
	c1 = 0
	if base.B2i32(ge == c1)|base.B2i32(aW == c1) != 0 {
		goto bY
	}
	aj = ag
bZ:
	gh = m.G1
	if gh == 0 {
		goto b0
	}
	R = aY
	c3 = aj
b1:
	gi = m.G1
	if gi == 0 {
		goto b2
	}
	aZ = c3
b3:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(aW == 1) != 0 {
		goto b4
	}
	S = aZ
b5:
	gm = m.G1
	if gm == 0 {
		goto b6
	}
	bu = ah
b7:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(aW == 2) != 0 {
		goto b8
	}
	bv = R
b9:
	gr = m.G1
	if gr == 0 {
		goto ca
	}
cb:
	c7 = S
cc:
	gt = m.G1
	if gt == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gD = m.G1
	if gD == 1 {
		i = P
		j = z
		k = O
		l = g
		n = c
		o = d
		p = f
		q = h
		r = 4
		goto a
	}
	bA = c8
	goto bP
bQ:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 20
	fW = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(af)))
	fY = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	f1 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aV = fX
	cT = f1
	cU = fY
	cV = fZ
	cW = f0
	goto bR
e:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = bz
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bw
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = aX
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 20
	c8 = 0
	goto m
bS:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	aW = f8
	goto bT
bU:
	ga = m.G0
	cX = ga - 16
	m.G0 = cX
	cY = aV + 17
	cZ = 24
	if uint32(cZ) < uint32(cY) {
		goto ce
	}
	bt = cZ
cf:
	m.StepsLeft = b - 1
	gb = Fn4548(m, bt)
	a = m.M
	b = m.StepsLeft
	gc = *(*int32)(unsafe.Add(a, _consts[8]))
	ag = base.B2i32(gb == 0)
	ah = bt
	ai = cX
	aX = gc
	goto bV
ce:
	bt = cY
	goto cf
bW:
	if ag != 0 {
		R = aV
		c3 = ag
		goto b1
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = c0
	aY = c0
	goto bX
bY:
	m.StepsLeft = b - 1
	gf = Fn4431(m, aY, aX, 5, ah)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		bw = aY
		bx = ag
		by = ah
		bz = 0
		goto e
	}
	aj = gf
	goto bZ
b0:
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+16))) = uint8(c2)
	*(*int32)(unsafe.Add(a, uint32(aj+12))) = c2
	c7 = aj
	goto cc
b2:
	c4 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = c4
	aZ = c4
	goto b3
b4:
	m.StepsLeft = b - 1
	gk = Fn4431(m, aZ, aX, 8197, 24)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	gl = m.G1
	if gl == c5 {
		bw = R
		bx = aZ
		by = ah
		bz = c5
		goto e
	}
	S = gk
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(S+20))) = R
	*(*int64)(unsafe.Add(a, uint32(S+12))) = 0
	bu = S + 16
	goto b7
b8:
	c6 = 1
	m.StepsLeft = b - 1
	gp = Fn4586(m, R, c6)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == c6 {
		bw = R
		bx = S
		by = bu
		bz = 2
		goto e
	}
	bv = gp
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	gs = 0
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(gs)
	goto cb
cd:
	m.G0 = ai + 16
	c8 = c7
	goto m
Z:
	m.StepsLeft = b - 1
	gG = Fn7497(m, al, 0)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		i = P
		j = z
		k = al
		l = g
		n = c
		o = d
		p = f
		q = h
		r = 5
		goto a
	}
	bB = gG
	goto aa
ac:
	x = g
	goto ad
ae:
	if x != 0 {
		a3 = z
		a4 = N
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+52))
	gL = base.B2i32(c9 != 2)
	if c9 != 2 {
		a3 = gL
		a4 = N
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)+32))
	gM = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(v)))
	da = gM - gN
	db = v + 8
	if db != bC {
		goto cg
	}
	bD = da
ch:
	df = base.B2i32(uint32(c) < uint32(bD))
	if uint32(c) < uint32(bD) {
		a5 = df
		bJ = N
		goto ao
	}
	am = df
	goto af
cg:
	dc = bC
	dd = da
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(a0)))
	de = gO - gP + dd
	if db != a0 {
		dc = a0
		dd = de
		goto ci
	}
	bD = de
	goto ch
ag:
	m.StepsLeft = b - 1
	gR = Fn1422(m, v)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		i = v
		j = am
		k = N
		l = x
		n = c
		o = d
		p = f
		q = h
		r = 6
		goto a
	}
	an = gR
	goto ah
ai:
	bE = 0
	gU = m.G1
	if gU == 2 {
		goto cj
	}
	w = v
	dg = bE
	dh = bE
ck:
	g2 = m.G1
	if g2 == 2 {
		goto cl
	}
	di = bE
cm:
	g9 = m.G1
	if g9 == 0 {
		goto cn
	}
	dj = dg
	bG = dh
co:
	a1 = dj
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = m.G1
	if hb == 0 {
		goto cq
	}
cr:
	hd = m.G1
	dk = 0
	if base.B2i32(hd == dk)|base.B2i32(di == dk) != 0 {
		goto cs
	}
ct:
	hf = m.G1
	if hf == 0 {
		goto cu
	}
cv:
	hi = m.G1
	if hi == 0 {
		goto cw
	}
n:
	hs = m.G1
	if hs == 1 {
		i = v
		j = am
		k = an
		l = x
		n = c
		o = d
		p = f
		q = h
		r = 7
		goto a
	}
	goto aj
cj:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 12
	gY = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	g0 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	w = gZ
	dg = g0
	dh = g1
	goto ck
cx:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = 0
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = w
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bG
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 12
	goto n
cl:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	di = g8
	goto cm
cn:
	ha = *(*int32)(unsafe.Add(a, uint32(w)+32))
	dj = ha
	bG = w + 8
	goto co
cq:
	hc = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if hc == a1+8 {
		goto cy
	}
cz:
	goto cr
cy:
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = 0
	goto cz
cs:
	m.StepsLeft = b - 1
	Fn1409(m, a1)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		goto cx
	}
	goto ct
cu:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if a2 == bG {
		goto cv
	}
	bH = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(w)+36))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = hg
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = a2
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = bH
	hh = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(w))) = hh
	a1 = bH
	goto cp
cw:
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = d9
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = d9
	goto n
ak:
	dl = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if dl != 0 {
		goto cA
	}
	dm = 2
cB:
	aC = dl
	aD = am
	X = dm
	aE = x
	aF = d
	aG = f
	goto b
cA:
	dm = an
	goto cB
al:
	dn = hu
	goto am
ap:
	T = 0
	hw = m.G1
	if hw == 2 {
		goto cC
	}
	a6 = T
	do = T
	dp = T
	dq = T
	dr = T
cD:
	hG = m.G1
	if hG == 2 {
		goto cE
	}
	a7 = T
cF:
	hN = m.G1
	if hN == 0 {
		goto cG
	}
	ap = do
	aq = dp
	ar = dq
	a8 = dr
cH:
	hR = m.G1
	if hR == 0 {
		goto cI
	}
	a9 = a6
cJ:
	hS = m.G1
	dw = 0
	if base.B2i32(hS == dw)|base.B2i32(a7 == dw) != 0 {
		goto cK
	}
	as = ap
cL:
	hV = m.G1
	if hV == 0 {
		goto cM
	}
	U = a9
	dy = as
cN:
	hW = m.G1
	if hW == 0 {
		goto cO
	}
	ba = dy
cP:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(a7 == 1) != 0 {
		goto cQ
	}
	V = ba
cR:
	h0 = m.G1
	if h0 == 0 {
		goto cS
	}
	bL = aq
cT:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(a7 == 2) != 0 {
		goto cU
	}
	bM = U
cV:
	h4 = m.G1
	if h4 == 0 {
		goto cW
	}
cX:
	dC = V
cY:
	h6 = m.G1
	if h6 == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ih = m.G1
	if ih == 1 {
		i = v
		j = a5
		k = bJ
		l = x
		n = c
		o = d
		p = f
		q = h
		r = 8
		goto a
	}
	bR = dD
	goto aq
cC:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 20
	hA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(ao)))
	hC = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	hF = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a6 = hB
	do = hF
	dp = hC
	dq = hD
	dr = hE
	goto cD
f:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = bQ
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bN
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = a8
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 20
	dD = 0
	goto o
cE:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	a7 = hM
	goto cF
cG:
	hO = m.G0
	ds = hO - 16
	m.G0 = ds
	dt = a6 + 17
	du = 24
	if uint32(du) < uint32(dt) {
		goto c0
	}
	bK = du
c1:
	m.StepsLeft = b - 1
	hP = Fn4548(m, bK)
	a = m.M
	b = m.StepsLeft
	hQ = *(*int32)(unsafe.Add(a, _consts[8]))
	ap = base.B2i32(hP == 0)
	aq = bK
	ar = ds
	a8 = hQ
	goto cH
c0:
	bK = dt
	goto c1
cI:
	if ap != 0 {
		U = a6
		dy = ap
		goto cN
	}
	dv = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = dv
	a9 = dv
	goto cJ
cK:
	m.StepsLeft = b - 1
	hT = Fn4431(m, a9, a8, 5, aq)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		bN = a9
		bO = ap
		bP = aq
		bQ = 0
		goto f
	}
	as = hT
	goto cL
cM:
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(as+16))) = uint8(dx)
	*(*int32)(unsafe.Add(a, uint32(as+12))) = dx
	dC = as
	goto cY
cO:
	dz = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = dz
	ba = dz
	goto cP
cQ:
	m.StepsLeft = b - 1
	hY = Fn4431(m, ba, a8, 8197, 24)
	a = m.M
	b = m.StepsLeft
	dA = 1
	hZ = m.G1
	if hZ == dA {
		bN = U
		bO = ba
		bP = aq
		bQ = dA
		goto f
	}
	V = hY
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(V+20))) = U
	*(*int64)(unsafe.Add(a, uint32(V+12))) = 0
	bL = V + 16
	goto cT
cU:
	dB = 1
	m.StepsLeft = b - 1
	h2 = Fn4586(m, U, dB)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == dB {
		bN = U
		bO = V
		bP = bL
		bQ = 2
		goto f
	}
	bM = h2
	goto cV
cW:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	h5 = 0
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(h5)
	goto cX
cZ:
	m.G0 = ar + 16
	dD = dC
	goto o
as:
	m.StepsLeft = b - 1
	ik = Fn7497(m, bb, 0)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		i = v
		j = bS
		k = bb
		l = x
		n = c
		o = d
		p = f
		q = h
		r = 9
		goto a
	}
	dE = ik
	goto at
au:
	in = *(*int32)(unsafe.Add(a, uint32(v)+52))
	bc = base.B2i32(in == 2)
	goto av
aw:
	if bc != 0 {
		G = v
		dI = bc
		H = f
		goto aA
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = dG
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = dG
	ip = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ip
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = u + 60
	dH = u + 32
	bd = dH
	au = dH
	av = u + 16
	goto ax
ay:
	m.StepsLeft = b - 1
	ir = Fn4115(m, 968, bd, 969, au, av)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		i = bd
		j = au
		k = y
		l = x
		n = c
		o = d
		p = av
		q = h
		r = 10
		goto a
	}
	bT = ir
	goto az
aB:
	A = dI
	goto aC
aD:
	I = x
	aw = d
	dL = A
	goto aF
aG:
	dM = iv
	goto aH
aI:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(e == 11) != 0 {
		goto c2
	}
	bU = G
c3:
	iB = m.G1
	if iB == 0 {
		ax = bU
		ay = A
		az = I
		aA = aw
		aB = H
		goto c
	}
	W = bU
	goto aJ
c2:
	m.StepsLeft = b - 1
	iz = Fn1415(m, G, 0, c)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		i = G
		j = A
		k = y
		l = I
		n = c
		o = aw
		p = H
		q = h
		r = 11
		goto a
	}
	bU = iz
	goto c3
aK:
	be = c + aw
	*(*int32)(unsafe.Add(a, uint32(W))) = be
	if uint32(be) < uint32(I) {
		ax = W
		ay = A
		az = I
		aA = be
		aB = H
		goto c
	}
	bf = be
	goto aL
aM:
	dN = 0
	iE = m.G1
	if iE == 2 {
		goto c4
	}
	s = W
	dP = dN
c5:
	iL = m.G1
	if iL == 2 {
		goto c6
	}
	dQ = dN
c7:
	iS = m.G1
	if iS == 0 {
		goto c8
	}
	bV = dP
c9:
	iU = m.G1
	dS = 0
	if base.B2i32(iU == dS)|base.B2i32(dQ == dS) != 0 {
		goto da
	}
db:
	iW = m.G1
	if iW == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i8 = m.G1
	if i8 == 1 {
		i = W
		j = A
		k = y
		l = I
		n = c
		o = bf
		p = H
		q = h
		r = 12
		goto a
	}
	bZ = bY
	goto aN
c4:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 8
	iI = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(a, uint32(dO)))
	iK = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	s = iJ
	dP = iK
	goto c5
dd:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = 0
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 4
	i4 = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = s
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = bV
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 8
	bY = 0
	goto g
c6:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 4
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	dQ = iR
	goto c7
c8:
	iT = *(*int32)(unsafe.Add(a, uint32(s)+48))
	dR = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if iT == dR+8 {
		goto de
	}
df:
	bV = dR
	goto c9
de:
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = 0
	goto df
da:
	m.StepsLeft = b - 1
	Fn1409(m, bV)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		goto dd
	}
	goto db
dc:
	bg = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bW = base.B2i32(bg != s+8)
	if bW != 0 {
		dT = *(*int32)(unsafe.Add(a, uint32(bg)+12))
		iX = *(*int32)(unsafe.Add(a, uint32(s)+36))
		*(*int32)(unsafe.Add(a, uint32(bg)+12)) = iX
		*(*int32)(unsafe.Add(a, uint32(s)+36)) = bg
		*(*int32)(unsafe.Add(a, uint32(s)+32)) = dT
		iY = *(*int32)(unsafe.Add(a, uint32(dT)))
		*(*int32)(unsafe.Add(a, uint32(s))) = iY
		bY = bW
		goto g
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = bX
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	bY = bW
	goto g
aO:
	m.StepsLeft = b - 1
	jb = Fn1414(m, bh, y, c)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		i = bh
		j = A
		k = y
		l = b0
		n = c
		o = b1
		p = H
		q = h
		r = 13
		goto a
	}
	dV = jb
	goto aP
aQ:
	dW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if dW != 0 {
		goto dg
	}
	dX = 2
dh:
	dY = dW
	dZ = dX
	goto aR
dg:
	dX = y
	goto dh
aS:
	m.G0 = u - -64
	m.StepsLeft = b
	return X
aU:
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	jg = *(*int32)(unsafe.Add(a, _consts[19]))
	bi = jg
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn3962(m, bi, 16970119, u)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		i = bi
		j = b3
		k = b4
		l = b5
		n = b6
		o = b7
		p = b8
		q = b9
		r = 14
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	jl = *(*int32)(unsafe.Add(a, uint32(aH)))
	bj = jl
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn3989(m, Y, bj)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		i = bj
		j = aI
		k = Y
		l = aJ
		n = aK
		o = aL
		p = aM
		q = aN
		r = 15
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	jq = *(*int32)(unsafe.Add(a, _consts[19]))
	bk = jq
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn3962(m, bk, 16797804, 0)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		i = bk
		j = ca
		k = cb
		l = cc
		n = cd
		o = ce
		p = cf
		q = cg
		r = 16
		goto a
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	jv = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = jv
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn3962(m, ch, 16902125, 0)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		i = ch
		j = d2
		k = d3
		l = d4
		n = d5
		o = d6
		p = d7
		q = d8
		r = 17
		goto a
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1535(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, eb, ec, ed, ee, ef, H, eg, eh, ei, ej, ek, g, bM, I, bN int32
	var J, el, em, en, eo, ep, eq, er, o, es, et, bO, s, K, eu, ev int32
	var bP, bQ, L, aY, i, ew, an, aZ, a0, ex, bR, ey, ez, ao, eA, bS int32
	var a1, bT, N, p, eB, eC, eD, eE, eF, eG, t, eH, eI, eJ, eK, eL int32
	var eM, bU, bV, c, a2, bW, O, eN, eO, eP, eQ, eR, eS, eT, q, eU int32
	var eV, bX, bY, a3, ap, r, eW, bZ, eX, b0, aq, ar, as, eY, b1, b2 int32
	var a4, eZ, b3, e0, e1, b4, e2, b5, e3, e4, b6, b7, b8, b9, at, P int32
	var e5, e6, ca, Q, R, e7, cb, e8, cc, e9, fa, fb, fc, fd, cd, fe int32
	var ff, d, ce, fg, fh, fi, fj, fk, fl, fm, cf, fn, fo, cg, a5, fp int32
	var ch, fq, fr, au, a6, a7, ci, fs, ft, fu, fv, fw, fx, fy, fz, cj int32
	var fA, fB, fC, a8, ck, fD, cl, a9, fE, S, cm, cn, fF, fG, co, T int32
	var cp, ba, fH, bb, fI, cq, av, aw, fJ, fK, cr, cs, U, u, ax, fL int32
	var ct, bc, cu, bd, ay, fM, cv, fN, fO, fP, fQ, fR, cw, fS, fT, e int32
	var cx, fU, fV, fW, fX, fY, fZ, f0, cy, f1, f2, cz, be, f3, cA, f4 int32
	var f5, az, bf, bg, cB, f6, f7, f8, f9, ga, gb, gc, gd, cC, ge, gf int32
	var gg, bh, gh, bi, gi, cD, bj, gj, aA, gk, cE, aB, gl, gm, gn, gp int32
	var gq, V, gr, gs, gt, gu, gv, j, bk, k, cF, cG, gw, gx, gy, gz int32
	var gA, gB, gC, bl, gD, cH, gE, gF, cI, W, X, cJ, gG, cK, cL, cM int32
	var aC, gH, gI, cN, Y, gJ, cO, gK, cP, cQ, bm, aD, gL, cR, gM, gN int32
	var bn, gO, aE, cS, cT, cU, aF, bo, gP, gQ, cV, gR, gS, cW, cX, gT int32
	var cY, cZ, c0, gU, gV, gW, gX, gY, gZ, Z, g0, g1, g2, c1, g3, aG int32
	var g4, c2, g5, c3, c4, bp, aH, g6, c5, c6, c7, c8, c9, da, db, g7 int32
	var g8, dc, dd, aa, ab, aI, g9, de, bq, df, br, aJ, ha, dg, hb, hc int32
	var hd, he, hf, dh, hg, hh, f, di, hi, hj, hk, hl, hm, hn, ho, dj int32
	var hp, hq, dk, bs, hr, dl, hs, ht, aK, bt, bu, dm, hu, hv, hw, hx int32
	var hy, hz, hA, hB, dn, hC, hD, hE, bv, hF, bw, hG, do, bx, hH, aL int32
	var hI, aM, hJ, hK, hL, hM, hN, ac, hO, hP, hQ, hR, hS, l, by, n int32
	var dp, dq, hT, hU, hV, hW, hX, hY, hZ, bz, h0, dr, h1, h2, ds, ad int32
	var ae, dt, h3, du, dv, dw, aN, h4, h5, dx, af, h6, dy, h7, dz, dA int32
	var bA, aO, h8, dB, h9, ia, bB, ib, aP, dC, dD, dE, aQ, bC, ic, id int32
	var dF, ie, ig, dG, dH, ih, dI, dJ, dK, ii, ij, ik, il, im, in, ag int32
	var io, ip, iq, dL, ir, aR, is, dM, it, dN, dO, bD, aS, iu, dP, dQ int32
	var dR, bE, iv, aT, iw, dS, aU, ix, v, w, x, y, iy, iz, iA, iB int32
	var iC, iD, z, iE, iF, iG, dT, dU, iH, ah, iI, dV, ai, dW, iJ, dX int32
	var iK, dY, iL, iM, iN, iO, iP, dZ, iQ, iR, aV, d0, iS, iT, iU, iV int32
	var iW, iX, iY, d1, iZ, i0, aW, i1, d2, bF, i2, i3, A, i4, d3, i5 int32
	var d4, i6, i7, i8, i9, ja, jb, d5, jc, jd, je, d6, jf, d7, bG, jg int32
	var B, aj, ak, al, jh, ji, jj, d8, bH, bI, bJ, jk, jl, aX, jm, jn int32
	var jo, bK, d9, bL, ea, jp, jq, jr, C, D, E, F, G, js, jt, ju int32
	var jv, jw, jx, am, jy, jz, jA int32
	_, _ = gQ, id
	h = 0
	eb = m.G1
	if eb == 2 {
		goto t
	}
	g = l0
	bM = h
	I = h
	bN = h
	J = h
u:
	el = m.G1
	if el == 2 {
		goto v
	}
	o = h
w:
	es = m.G1
	if es == 0 {
		goto x
	}
	s = bM
	K = bN
y:
	eu = m.G1
	if eu == 0 {
		goto z
	}
	L = s
	aY = I
	i = J
A:
	ew = m.G1
	if ew == 0 {
		goto B
	}
	a0 = aY
C:
	ex = m.G1
	bR = 0
	if base.B2i32(ex == bR)|base.B2i32(o == bR) != 0 {
		goto D
	}
E:
	ez = m.G1
	if ez == 0 {
		goto F
	}
	ao = a0
G:
	eA = m.G1
	if eA == 0 {
		goto H
	}
	N = g
	p = L
I:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(o == 1) != 0 {
		goto J
	}
	ah = ao
K:
	iI = m.G1
	if iI != 0 {
		goto L
	}
	if ah < 0 {
		bK = N
		d9 = p
		bL = ah
		ea = i
		goto M
	}
	dV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ai = dV
	dW = base.B2i32(1073741823 < uint32(dV))
N:
	iJ = m.G1
	if dW|iJ == 0 {
		goto O
	}
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(o == 2) != 0 {
		goto P
	}
	d7 = ai
Q:
	bG = d7
R:
	jg = m.G1
	if jg == 0 {
		goto S
	}
	B = bG
	aj = p
	ak = ah
	al = i
c:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(o == 3) != 0 {
		goto T
	}
U:
	jj = m.G1
	if jj == 0 {
		goto V
	}
	d8 = B
	bH = aj
	bI = ak
	bJ = al
W:
	jk = m.G1
	if jk == 0 {
		goto X
	}
	aX = d8
Y:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(o == 4) != 0 {
		goto Z
	}
aa:
	jo = m.G1
	if jo == 0 {
		goto ab
	}
	bK = aX
	d9 = bH
	bL = bI
	ea = bJ
M:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(o == 5) != 0 {
		goto ac
	}
ad:
	jr = m.G1
	if jr == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 20
	ef = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(H)))
	eh = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g = eg
	bM = ek
	I = ej
	bN = eh
	J = ei
	goto u
a:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = G
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(am))) = C
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = F
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 20
	m.StepsLeft = b
	return 0
v:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	o = er
	goto w
x:
	et = m.G0
	bO = et - 16
	m.G0 = bO
	s = base.B2i32(g == 0)
	K = bO
	goto y
z:
	if s != 0 {
		B = g
		aj = s
		ak = I
		al = J
		goto c
	}
	if g&3 != 0 {
		B = g
		aj = s
		ak = I
		al = J
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if ev&31 != 12 {
		B = g
		aj = s
		ak = I
		al = J
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bQ = bP & -2
	L = bQ
	aY = bQ
	i = bP
	goto A
B:
	an = aY
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 17923060 {
		ao = an
		goto G
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(an)+52))
	if aZ != 0 {
		an = aZ
		goto af
	}
	a0 = aZ
	goto C
D:
	m.StepsLeft = b - 1
	Fn3988(m, L, 17923060)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		C = g
		D = L
		E = a0
		F = i
		G = 0
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bS = g + 20
	if i&1 == 0 {
		goto ag
	}
	bT = bS
ah:
	N = bT
	p = K + 12
	goto I
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if a1 == 0 {
		d8 = a1
		bH = L
		bI = ao
		bJ = i
		goto W
	}
	bT = a1
	goto ah
J:
	eC = m.G1
	if eC == 2 {
		goto ai
	}
	bU = h
	bV = h
	c = N
	a2 = h
	bW = h
	O = p
aj:
	eN = m.G1
	if eN == 2 {
		goto ak
	}
	q = h
al:
	eU = m.G1
	if eU == 0 {
		goto am
	}
	a3 = bU
	ap = bV
	r = bW
an:
	eW = m.G1
	if eW == 0 {
		goto ao
	}
	aq = a3
	ar = ap
	as = a2
ap:
	eY = m.G1
	if eY == 0 {
		goto aq
	}
	a4 = aq
ar:
	eZ = m.G1
	b3 = 0
	if base.B2i32(eZ == b3)|base.B2i32(q == b3) != 0 {
		goto as
	}
	b4 = a4
at:
	e2 = m.G1
	if e2 == 0 {
		goto au
	}
	b6 = b4
	b7 = ar
	b8 = as
av:
	b9 = b6
	at = b7
	P = b8
aw:
	e5 = m.G1
	if e5 == 0 {
		goto ax
	}
	Q = b9
	R = at
ay:
	e7 = m.G1
	if R != 0 {
		goto az
	}
	cb = 1
aA:
	if cb != 0 {
		goto aB
	}
	a9 = R
aC:
	fE = m.G1
	if fE == 0 {
		goto aD
	}
	S = Q
	cm = a9
	cn = P
aE:
	fF = m.G1
	if fF == 0 {
		goto aF
	}
	co = cm
aG:
	T = S
	cp = co
	ba = cn
aH:
	fH = m.G1
	if fH != 0 {
		goto aI
	}
	bb = base.B2i32(T&2147483632 != 144)
aJ:
	fI = m.G1
	if fI == 0 {
		goto aK
	}
	av = T
	aw = bb
aL:
	fJ = m.G1
	if fJ == 0 {
		goto aM
	}
	U = av
	u = aw
	ax = ba
aN:
	fL = m.G1
	if fL == 0 {
		goto aO
	}
	bd = U
	ay = ax
aP:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(q == 2) != 0 {
		goto aQ
	}
	bi = bd
aR:
	gi = m.G1
	if gi == 0 {
		bp = bi
		aH = ay
		goto i
	}
	cD = bi
	bj = ay
aS:
	gj = m.G1
	if gj != 0 {
		goto aT
	}
	aA = r + 8
aU:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(q == 3) != 0 {
		goto aV
	}
	aG = aA
aW:
	g4 = m.G1
	if g4 == 0 {
		goto aX
	}
	c3 = aG
	c4 = bj
aY:
	bp = c3
	aH = c4
i:
	g6 = m.G1
	if g6 == 0 {
		goto aZ
	}
	c9 = bp
	da = u
	db = aH
a0:
	g7 = m.G1
	if g7 == 0 {
		goto a1
	}
	aa = c9
	ab = da
	aI = db
a2:
	g9 = m.G1
	if g9 == 0 {
		goto a3
	}
	br = aa
	aJ = aI
a4:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(q == 4) != 0 {
		goto a5
	}
	bw = br
a6:
	hG = m.G1
	if hG == 0 {
		bD = bw
		aS = aJ
		goto j
	}
	do = bw
	bx = aJ
a7:
	hH = m.G1
	if hH != 0 {
		goto a8
	}
	aL = r + 8
a9:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(q == 5) != 0 {
		goto ba
	}
	aR = aL
bb:
	is = m.G1
	if is == 0 {
		goto bc
	}
	dN = aR
	dO = bx
bd:
	bD = dN
	aS = dO
j:
	iu = m.G1
	if iu == 0 {
		goto be
	}
	dR = bD
bf:
	bE = dR
k:
	iv = m.G1
	if iv == 0 {
		goto bg
	}
	aT = bE
d:
	iw = m.G1
	if iw != 0 {
		goto bh
	}
	dS = -1
bi:
	aU = dS
e:
	ix = m.G1
	if ix == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dU = 1
	iH = m.G1
	if iH == dU {
		C = N
		D = p
		E = ao
		F = i
		G = dU
		goto a
	}
	ah = dT
	goto K
ai:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 24
	eG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(t)))
	eI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bU = eM
	bV = eI
	c = eH
	a2 = eJ
	bW = eK
	O = eL
	goto aj
b:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = y
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = r
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 24
	dT = 0
	goto l
ak:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	q = eT
	goto al
am:
	eV = m.G0
	bX = eV - 16
	m.G0 = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+380))
	a3 = bY
	ap = base.B2i32(bY != 256)
	r = bX
	goto an
ao:
	if ap != 0 {
		S = a3
		cm = ap
		cn = a2
		goto aE
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	aq = base.B2i32(bZ != b0)
	ar = bZ
	as = b0
	goto ap
aq:
	if aq != 0 {
		b9 = aq
		at = ar
		P = as
		goto aw
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b2 = base.B2i32(b1 == 2)
	if b1 == 2 {
		aT = b2
		goto d
	}
	a4 = b2
	goto ar
as:
	m.StepsLeft = b - 1
	e0 = Fn1418(m, c)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		v = a4
		w = ar
		x = as
		y = 0
		goto b
	}
	b4 = e0
	goto at
au:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e3 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	b6 = b5
	b7 = e4
	b8 = e3
	goto av
ax:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	ca = at + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	Q = e6
	R = base.B2i32(uint32(ca) < uint32(P))
	goto ay
az:
	cb = e7
	goto aA
aB:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(q == 1) != 0 {
		goto bk
	}
	cl = R
bl:
	a9 = cl
	goto aC
bk:
	cc = 0
	e9 = m.G1
	if e9 == 2 {
		goto bm
	}
	d = c
	ce = cc
bn:
	fg = m.G1
	if fg == 2 {
		goto bo
	}
	cf = cc
bp:
	fn = m.G1
	if fn == 0 {
		goto bq
	}
	a5 = ce
br:
	fp = m.G1
	ch = 0
	if base.B2i32(fp == ch)|base.B2i32(cf == ch) != 0 {
		goto bs
	}
bt:
	fr = m.G1
	if fr == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ck = 1
	fD = m.G1
	if fD == ck {
		v = Q
		w = R
		x = P
		y = ck
		goto b
	}
	cl = a8
	goto bl
bm:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 8
	fd = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(cd)))
	ff = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	d = fe
	ce = ff
	goto bn
bv:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = d
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = a5
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	a8 = 0
	goto f
bo:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cf = fm
	goto bp
bq:
	fo = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if fo == cg+8 {
		goto bw
	}
bx:
	a5 = cg
	goto br
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	goto bx
bs:
	m.StepsLeft = b - 1
	Fn1409(m, a5)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		goto bv
	}
	goto bt
bu:
	au = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a6 = base.B2i32(au != d+8)
	if a6 != 0 {
		ci = *(*int32)(unsafe.Add(a, uint32(au)+12))
		fs = *(*int32)(unsafe.Add(a, uint32(d)+36))
		*(*int32)(unsafe.Add(a, uint32(au)+12)) = fs
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = au
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = ci
		ft = *(*int32)(unsafe.Add(a, uint32(ci)))
		*(*int32)(unsafe.Add(a, uint32(d))) = ft
		a8 = a6
		goto f
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a7
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	a8 = a6
	goto f
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = Q
	T = Q
	cp = a9
	ba = P
	goto aH
aF:
	fG = base.B2i32(S < 0)
	if S < 0 {
		aU = S
		goto e
	}
	co = fG
	goto aG
aI:
	bb = cp
	goto aJ
aK:
	if bb != 0 {
		av = -4
		aw = T - 220
		goto aL
	}
	cq = T & 15
	*(*int32)(unsafe.Add(a, uint32(O))) = cq
	bE = cq
	goto k
aM:
	switch aw {
	case 0:
	case 1:
		c9 = av
		da = aw
		db = ba
		goto a0
	default:
		aU = av
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	U = cs
	u = cr
	ax = base.B2i32(uint32(cr-cs) < 2)
	goto aN
aO:
	if ax != 0 {
		cD = U
		bj = ax
		goto aS
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	bc = U + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	cu = base.B2i32(uint32(bc) < uint32(u))
	if uint32(bc) < uint32(u) {
		bp = cu
		aH = ct
		goto i
	}
	bd = cu
	ay = ct
	goto aP
aQ:
	cv = 0
	fN = m.G1
	if fN == 2 {
		goto by
	}
	e = c
	cx = cv
bz:
	fU = m.G1
	if fU == 2 {
		goto bA
	}
	cy = cv
bB:
	f1 = m.G1
	if f1 == 0 {
		goto bC
	}
	be = cx
bD:
	f3 = m.G1
	cA = 0
	if base.B2i32(f3 == cA)|base.B2i32(cy == cA) != 0 {
		goto bE
	}
bF:
	f5 = m.G1
	if f5 == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gh = m.G1
	if gh == 1 {
		v = bd
		w = u
		x = ay
		y = 2
		goto b
	}
	bi = bh
	goto aR
by:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(cw)))
	fT = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	e = fS
	cx = fT
	goto bz
bH:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = 0
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = e
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = be
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 8
	bh = 0
	goto g
bA:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cy = f0
	goto bB
bC:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if f2 == cz+8 {
		goto bI
	}
bJ:
	be = cz
	goto bD
bI:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	goto bJ
bE:
	m.StepsLeft = b - 1
	Fn1409(m, be)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bH
	}
	goto bF
bG:
	az = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bf = base.B2i32(az != e+8)
	if bf != 0 {
		cB = *(*int32)(unsafe.Add(a, uint32(az)+12))
		f6 = *(*int32)(unsafe.Add(a, uint32(e)+36))
		*(*int32)(unsafe.Add(a, uint32(az)+12)) = f6
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = az
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = cB
		f7 = *(*int32)(unsafe.Add(a, uint32(cB)))
		*(*int32)(unsafe.Add(a, uint32(e))) = f7
		bh = bf
		goto g
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bg
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	bh = bf
	goto g
aT:
	aA = cD
	goto aU
aV:
	cE = 2
	aB = 0
	gl = m.G1
	if gl == cE {
		goto bK
	}
	j = c
	bk = aA
	k = cE
	cF = aB
	cG = aB
bL:
	gw = m.G1
	if gw == 2 {
		goto bM
	}
	bl = aB
bN:
	gD = m.G1
	if gD == 0 {
		goto bO
	}
	W = cF
	X = cG
	cJ = aB
bP:
	gG = m.G1
	if gG == 0 {
		goto bQ
	}
	cP = W
	cQ = X
bR:
	bm = cP
	aD = cQ
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = m.G1
	cR = 0
	if base.B2i32(gL == cR)|base.B2i32(bl == cR) != 0 {
		goto bT
	}
	bn = bm
bU:
	gO = m.G1
	if gO == 0 {
		goto bV
	}
	cT = bn
	cU = aD
bW:
	aF = cT
	bo = cU
m:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(bl == 1) != 0 {
		goto bX
	}
bY:
	gS = m.G1
	if gS != 0 {
		goto bZ
	}
	cW = 1
b0:
	cX = cW
b1:
	gT = m.G1
	if gT == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g3 = m.G1
	if g3 == 1 {
		v = aA
		w = u
		x = bj
		y = 3
		goto b
	}
	aG = c1
	goto aW
bK:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 20
	gq = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(V)))
	gs = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(V)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(V)+16))
	j = gr
	bk = gs
	k = gt
	cF = gu
	cG = gv
	goto bL
o:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = c0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = cZ
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 20
	c1 = 0
	goto n
bM:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	bl = gC
	goto bN
bO:
	cH = *(*int32)(unsafe.Add(a, uint32(j)+32))
	gE = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(j)))
	cI = gE - gF
	W = cH
	X = cI
	cJ = base.B2i32(uint32(k) <= uint32(cI))
	goto bP
bQ:
	if cJ != 0 {
		aF = W
		bo = X
		goto m
	}
	cK = j + 8
	if W != cK {
		goto b3
	}
	Y = X
b4:
	gJ = base.B2i32(uint32(k) <= uint32(Y))
	if uint32(k) <= uint32(Y) {
		aF = gJ
		bo = Y
		goto m
	}
	cO = 0
	gK = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if gK == 2 {
		cX = cO
		goto b1
	}
	cP = cO
	cQ = Y
	goto bR
b3:
	cL = W
	cM = X
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(aC)))
	cN = gH - gI + cM
	if aC != cK {
		cL = aC
		cM = cN
		goto b5
	}
	Y = cN
	goto b4
bT:
	m.StepsLeft = b - 1
	gM = Fn1418(m, j)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		cY = bm
		cZ = aD
		c0 = 0
		goto o
	}
	bn = gM
	goto bU
bV:
	aE = bn + aD
	cS = base.B2i32(uint32(aE) < uint32(k))
	if uint32(aE) < uint32(k) {
		bm = cS
		aD = aE
		goto bS
	}
	cT = cS
	cU = aE
	goto bW
bX:
	m.StepsLeft = b - 1
	gQ = Fn1415(m, j, bk, k)
	a = m.M
	b = m.StepsLeft
	cV = 1
	gR = m.G1
	if gR == cV {
		cY = aF
		cZ = bo
		c0 = cV
		goto o
	}
	goto bY
bZ:
	cW = aF
	goto b0
b2:
	c1 = cX
	goto n
aX:
	c2 = base.B2i32(aG == 0)
	if aG == 0 {
		aT = c2
		goto d
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	c3 = c2
	c4 = g5
	goto aY
aZ:
	c5 = 65535
	c6 = aH & c5
	c7 = 8
	c8 = (c6<<(uint(c7)%32) | int32(uint32(c6)>>(uint(c7)%32))) & c5
	*(*int32)(unsafe.Add(a, uint32(O))) = c8
	bE = c8
	goto k
a1:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dc = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = dd
	ab = dc
	aI = base.B2i32(uint32(dc-dd) < 4)
	goto a2
a3:
	if aI != 0 {
		do = aa
		bx = aI
		goto a7
	}
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	bq = aa + 4
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	df = base.B2i32(uint32(bq) < uint32(ab))
	if uint32(bq) < uint32(ab) {
		bD = df
		aS = de
		goto j
	}
	br = df
	aJ = de
	goto a4
a5:
	dg = 0
	hb = m.G1
	if hb == 2 {
		goto b6
	}
	f = c
	di = dg
b7:
	hi = m.G1
	if hi == 2 {
		goto b8
	}
	dj = dg
b9:
	hp = m.G1
	if hp == 0 {
		goto ca
	}
	bs = di
cb:
	hr = m.G1
	dl = 0
	if base.B2i32(hr == dl)|base.B2i32(dj == dl) != 0 {
		goto cc
	}
cd:
	ht = m.G1
	if ht == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hF = m.G1
	if hF == 1 {
		v = br
		w = ab
		x = aJ
		y = 4
		goto b
	}
	bw = bv
	goto a6
b6:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 8
	hf = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(dh)))
	hh = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	f = hg
	di = hh
	goto b7
cf:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = f
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = bs
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 8
	bv = 0
	goto h
b8:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	dj = ho
	goto b9
ca:
	hq = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dk = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if hq == dk+8 {
		goto cg
	}
ch:
	bs = dk
	goto cb
cg:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	goto ch
cc:
	m.StepsLeft = b - 1
	Fn1409(m, bs)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		goto cf
	}
	goto cd
ce:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bt = base.B2i32(aK != f+8)
	if bt != 0 {
		dm = *(*int32)(unsafe.Add(a, uint32(aK)+12))
		hu = *(*int32)(unsafe.Add(a, uint32(f)+36))
		*(*int32)(unsafe.Add(a, uint32(aK)+12)) = hu
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = aK
		*(*int32)(unsafe.Add(a, uint32(f)+32)) = dm
		hv = *(*int32)(unsafe.Add(a, uint32(dm)))
		*(*int32)(unsafe.Add(a, uint32(f))) = hv
		bv = bt
		goto h
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bu
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	bv = bt
	goto h
a8:
	aL = do
	goto a9
ba:
	aM = 0
	hJ = m.G1
	if hJ == 2 {
		goto ci
	}
	l = c
	by = aL
	n = 4
	dp = aM
	dq = aM
cj:
	hT = m.G1
	if hT == 2 {
		goto ck
	}
	bz = aM
cl:
	h0 = m.G1
	if h0 == 0 {
		goto cm
	}
	ad = dp
	ae = dq
	dt = aM
cn:
	h3 = m.G1
	if h3 == 0 {
		goto co
	}
	dz = ad
	dA = ae
cp:
	bA = dz
	aO = dA
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = m.G1
	dB = 0
	if base.B2i32(h8 == dB)|base.B2i32(bz == dB) != 0 {
		goto cr
	}
	bB = bA
cs:
	ib = m.G1
	if ib == 0 {
		goto ct
	}
	dD = bB
	dE = aO
cu:
	aQ = dD
	bC = dE
p:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(bz == 1) != 0 {
		goto cv
	}
cw:
	ig = m.G1
	if ig != 0 {
		goto cx
	}
	dG = 1
cy:
	dH = dG
cz:
	ih = m.G1
	if ih == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ir = m.G1
	if ir == 1 {
		v = aL
		w = ab
		x = bx
		y = 5
		goto b
	}
	aR = dL
	goto bb
ci:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 20
	hN = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(ac)))
	hP = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	l = hO
	by = hP
	n = hQ
	dp = hR
	dq = hS
	goto cj
r:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = dK
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = l
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = dJ
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 20
	dL = 0
	goto q
ck:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	bz = hZ
	goto cl
cm:
	dr = *(*int32)(unsafe.Add(a, uint32(l)+32))
	h1 = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(l)))
	ds = h1 - h2
	ad = dr
	ae = ds
	dt = base.B2i32(uint32(n) <= uint32(ds))
	goto cn
co:
	if dt != 0 {
		aQ = ad
		bC = ae
		goto p
	}
	du = l + 8
	if ad != du {
		goto cB
	}
	af = ae
cC:
	h6 = base.B2i32(uint32(n) <= uint32(af))
	if uint32(n) <= uint32(af) {
		aQ = h6
		bC = af
		goto p
	}
	dy = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if h7 == 2 {
		dH = dy
		goto cz
	}
	dz = dy
	dA = af
	goto cp
cB:
	dv = ad
	dw = ae
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	dx = h4 - h5 + dw
	if aN != du {
		dv = aN
		dw = dx
		goto cD
	}
	af = dx
	goto cC
cr:
	m.StepsLeft = b - 1
	h9 = Fn1418(m, l)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		dI = bA
		dJ = aO
		dK = 0
		goto r
	}
	bB = h9
	goto cs
ct:
	aP = bB + aO
	dC = base.B2i32(uint32(aP) < uint32(n))
	if uint32(aP) < uint32(n) {
		bA = dC
		aO = aP
		goto cq
	}
	dD = dC
	dE = aP
	goto cu
cv:
	m.StepsLeft = b - 1
	id = Fn1415(m, l, by, n)
	a = m.M
	b = m.StepsLeft
	dF = 1
	ie = m.G1
	if ie == dF {
		dI = aQ
		dJ = bC
		dK = dF
		goto r
	}
	goto cw
cx:
	dG = aQ
	goto cy
cA:
	dL = dH
	goto q
bc:
	dM = base.B2i32(aR == 0)
	if aR == 0 {
		aT = dM
		goto d
	}
	it = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dN = dM
	dO = it
	goto bd
be:
	dP = 16711935
	dQ = base.I32_rotr(aS, int32(24))&dP | base.I32_rotr(aS&dP, int32(8))
	*(*int32)(unsafe.Add(a, uint32(O))) = dQ
	dR = dQ
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	aU = 0
	goto e
bh:
	dS = aT
	goto bi
bj:
	m.G0 = r + 16
	dT = aU
	goto l
L:
	ai = N
	dW = p
	goto N
O:
	dX = 1
	bG = ai<<(uint(dX)%32) | dX
	goto R
P:
	dY = 0
	iL = m.G1
	if iL == 2 {
		goto cE
	}
	aV = ai
	d0 = dY
cF:
	iS = m.G1
	if iS == 2 {
		goto cG
	}
	d1 = dY
cH:
	iZ = m.G1
	if iZ == 0 {
		goto cI
	}
	aW = d0
cJ:
	i1 = m.G1
	d2 = 0
	if base.B2i32(i1 == d2)|base.B2i32(d1 == d2) != 0 {
		goto cK
	}
	A = aW
cL:
	i4 = m.G1
	if i4 == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jf = m.G1
	if jf == 1 {
		C = ai
		D = p
		E = ah
		F = i
		G = 2
		goto a
	}
	d7 = d6
	goto Q
cE:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 8
	iP = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	iR = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	aV = iQ
	d0 = iR
	goto cF
cN:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = 0
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = aV
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = aW
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 8
	d6 = 0
	goto s
cG:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	d1 = iY
	goto cH
cI:
	i0 = *(*int32)(unsafe.Add(a, _consts[20]))
	aW = i0
	goto cJ
cK:
	bF = 1
	m.StepsLeft = b - 1
	i2 = Fn3221(m, aW, bF, bF)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == bF {
		goto cN
	}
	A = i2
	goto cL
cM:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if d3&16384 != 0 {
		goto cO
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = aV
	d4 = 1
cP:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = d4
	d6 = A
	goto s
cO:
	*(*int32)(unsafe.Add(a, uint32(A))) = d3&-16744449 | 32768
	d4 = aV
	goto cP
S:
	m.G0 = K + 16
	m.StepsLeft = b
	return bG
T:
	m.StepsLeft = b - 1
	Fn3989(m, B, 16828499)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		C = B
		D = aj
		E = ak
		F = al
		G = 3
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	jl = *(*int32)(unsafe.Add(a, _consts[19]))
	aX = jl
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3962(m, aX, 16797746, 0)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		C = aX
		D = bH
		E = bI
		F = bJ
		G = 4
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn1544(m, bK, bL)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		C = bK
		D = d9
		E = bL
		F = ea
		G = 5
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1536(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, eb, ec, ed, ee, ef, H, eg, eh, ei, ej, ek, g, bM, I, bN int32
	var J, el, em, en, eo, ep, eq, er, o, es, et, bO, s, K, eu, ev int32
	var bP, bQ, L, aY, i, ew, an, aZ, a0, ex, bR, ey, ez, ao, eA, bS int32
	var a1, bT, N, p, eB, eC, eD, eE, eF, eG, t, eH, eI, eJ, eK, eL int32
	var eM, bU, bV, c, a2, bW, O, eN, eO, eP, eQ, eR, eS, eT, q, eU int32
	var eV, bX, bY, a3, ap, r, eW, bZ, eX, b0, aq, ar, as, eY, b1, b2 int32
	var a4, eZ, b3, e0, e1, b4, e2, b5, e3, e4, b6, b7, b8, b9, at, P int32
	var e5, e6, ca, Q, R, e7, cb, e8, cc, e9, fa, fb, fc, fd, cd, fe int32
	var ff, d, ce, fg, fh, fi, fj, fk, fl, fm, cf, fn, fo, cg, a5, fp int32
	var ch, fq, fr, au, a6, a7, ci, fs, ft, fu, fv, fw, fx, fy, fz, cj int32
	var fA, fB, fC, a8, ck, fD, cl, a9, fE, S, cm, cn, fF, fG, co, T int32
	var cp, ba, fH, bb, fI, cq, av, aw, fJ, fK, cr, cs, U, u, ax, fL int32
	var ct, bc, cu, bd, ay, fM, cv, fN, fO, fP, fQ, fR, cw, fS, fT, e int32
	var cx, fU, fV, fW, fX, fY, fZ, f0, cy, f1, f2, cz, be, f3, cA, f4 int32
	var f5, az, bf, bg, cB, f6, f7, f8, f9, ga, gb, gc, gd, cC, ge, gf int32
	var gg, bh, gh, bi, gi, cD, bj, gj, aA, gk, cE, aB, gl, gm, gn, gp int32
	var gq, V, gr, gs, gt, gu, gv, j, bk, k, cF, cG, gw, gx, gy, gz int32
	var gA, gB, gC, bl, gD, cH, gE, gF, cI, W, X, cJ, gG, cK, cL, cM int32
	var aC, gH, gI, cN, Y, gJ, cO, gK, cP, cQ, bm, aD, gL, cR, gM, gN int32
	var bn, gO, aE, cS, cT, cU, aF, bo, gP, gQ, cV, gR, gS, cW, cX, gT int32
	var cY, cZ, c0, gU, gV, gW, gX, gY, gZ, Z, g0, g1, g2, c1, g3, aG int32
	var g4, c2, g5, c3, c4, bp, aH, g6, c5, c6, c7, c8, c9, da, db, g7 int32
	var g8, dc, dd, aa, ab, aI, g9, de, bq, df, br, aJ, ha, dg, hb, hc int32
	var hd, he, hf, dh, hg, hh, f, di, hi, hj, hk, hl, hm, hn, ho, dj int32
	var hp, hq, dk, bs, hr, dl, hs, ht, aK, bt, bu, dm, hu, hv, hw, hx int32
	var hy, hz, hA, hB, dn, hC, hD, hE, bv, hF, bw, hG, do, bx, hH, aL int32
	var hI, aM, hJ, hK, hL, hM, hN, ac, hO, hP, hQ, hR, hS, l, by, n int32
	var dp, dq, hT, hU, hV, hW, hX, hY, hZ, bz, h0, dr, h1, h2, ds, ad int32
	var ae, dt, h3, du, dv, dw, aN, h4, h5, dx, af, h6, dy, h7, dz, dA int32
	var bA, aO, h8, dB, h9, ia, bB, ib, aP, dC, dD, dE, aQ, bC, ic, id int32
	var dF, ie, ig, dG, dH, ih, dI, dJ, dK, ii, ij, ik, il, im, in, ag int32
	var io, ip, iq, dL, ir, aR, is, dM, it, dN, dO, bD, aS, iu, dP, dQ int32
	var dR, bE, iv, aT, iw, dS, aU, ix, v, w, x, y, iy, iz, iA, iB int32
	var iC, iD, z, iE, iF, iG, dT, dU, iH, ah, iI, dV, ai, dW, iJ, dX int32
	var iK, dY, iL, iM, iN, iO, iP, dZ, iQ, iR, aV, d0, iS, iT, iU, iV int32
	var iW, iX, iY, d1, iZ, i0, aW, i1, d2, bF, i2, i3, A, i4, d3, i5 int32
	var d4, i6, i7, i8, i9, ja, jb, d5, jc, jd, je, d6, jf, d7, bG, jg int32
	var B, aj, ak, al, jh, ji, jj, d8, bH, bI, bJ, jk, jl, aX, jm, jn int32
	var jo, bK, d9, bL, ea, jp, jq, jr, C, D, E, F, G, js, jt, ju int32
	var jv, jw, jx, am, jy, jz, jA int32
	_, _ = gQ, id
	h = 0
	eb = m.G1
	if eb == 2 {
		goto t
	}
	g = l0
	bM = h
	I = h
	bN = h
	J = h
u:
	el = m.G1
	if el == 2 {
		goto v
	}
	o = h
w:
	es = m.G1
	if es == 0 {
		goto x
	}
	s = bM
	K = bN
y:
	eu = m.G1
	if eu == 0 {
		goto z
	}
	L = s
	aY = I
	i = J
A:
	ew = m.G1
	if ew == 0 {
		goto B
	}
	a0 = aY
C:
	ex = m.G1
	bR = 0
	if base.B2i32(ex == bR)|base.B2i32(o == bR) != 0 {
		goto D
	}
E:
	ez = m.G1
	if ez == 0 {
		goto F
	}
	ao = a0
G:
	eA = m.G1
	if eA == 0 {
		goto H
	}
	N = g
	p = L
I:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(o == 1) != 0 {
		goto J
	}
	ah = ao
K:
	iI = m.G1
	if iI != 0 {
		goto L
	}
	if ah < 0 {
		bK = N
		d9 = p
		bL = ah
		ea = i
		goto M
	}
	dV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ai = dV
	dW = base.B2i32(1073741823 < uint32(dV))
N:
	iJ = m.G1
	if dW|iJ == 0 {
		goto O
	}
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(o == 2) != 0 {
		goto P
	}
	d7 = ai
Q:
	bG = d7
R:
	jg = m.G1
	if jg == 0 {
		goto S
	}
	B = bG
	aj = p
	ak = ah
	al = i
c:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(o == 3) != 0 {
		goto T
	}
U:
	jj = m.G1
	if jj == 0 {
		goto V
	}
	d8 = B
	bH = aj
	bI = ak
	bJ = al
W:
	jk = m.G1
	if jk == 0 {
		goto X
	}
	aX = d8
Y:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(o == 4) != 0 {
		goto Z
	}
aa:
	jo = m.G1
	if jo == 0 {
		goto ab
	}
	bK = aX
	d9 = bH
	bL = bI
	ea = bJ
M:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(o == 5) != 0 {
		goto ac
	}
ad:
	jr = m.G1
	if jr == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 20
	ef = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(H)))
	eh = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g = eg
	bM = ek
	I = ej
	bN = eh
	J = ei
	goto u
a:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = G
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(am))) = C
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = F
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 20
	m.StepsLeft = b
	return 0
v:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	o = er
	goto w
x:
	et = m.G0
	bO = et - 16
	m.G0 = bO
	s = base.B2i32(g == 0)
	K = bO
	goto y
z:
	if s != 0 {
		B = g
		aj = s
		ak = I
		al = J
		goto c
	}
	if g&3 != 0 {
		B = g
		aj = s
		ak = I
		al = J
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if ev&31 != 12 {
		B = g
		aj = s
		ak = I
		al = J
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bQ = bP & -2
	L = bQ
	aY = bQ
	i = bP
	goto A
B:
	an = aY
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 17923060 {
		ao = an
		goto G
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(an)+52))
	if aZ != 0 {
		an = aZ
		goto af
	}
	a0 = aZ
	goto C
D:
	m.StepsLeft = b - 1
	Fn3988(m, L, 17923060)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		C = g
		D = L
		E = a0
		F = i
		G = 0
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bS = g + 20
	if i&1 == 0 {
		goto ag
	}
	bT = bS
ah:
	N = bT
	p = K + 12
	goto I
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if a1 == 0 {
		d8 = a1
		bH = L
		bI = ao
		bJ = i
		goto W
	}
	bT = a1
	goto ah
J:
	eC = m.G1
	if eC == 2 {
		goto ai
	}
	bU = h
	bV = h
	c = N
	a2 = h
	bW = h
	O = p
aj:
	eN = m.G1
	if eN == 2 {
		goto ak
	}
	q = h
al:
	eU = m.G1
	if eU == 0 {
		goto am
	}
	a3 = bU
	ap = bV
	r = bW
an:
	eW = m.G1
	if eW == 0 {
		goto ao
	}
	aq = a3
	ar = ap
	as = a2
ap:
	eY = m.G1
	if eY == 0 {
		goto aq
	}
	a4 = aq
ar:
	eZ = m.G1
	b3 = 0
	if base.B2i32(eZ == b3)|base.B2i32(q == b3) != 0 {
		goto as
	}
	b4 = a4
at:
	e2 = m.G1
	if e2 == 0 {
		goto au
	}
	b6 = b4
	b7 = ar
	b8 = as
av:
	b9 = b6
	at = b7
	P = b8
aw:
	e5 = m.G1
	if e5 == 0 {
		goto ax
	}
	Q = b9
	R = at
ay:
	e7 = m.G1
	if R != 0 {
		goto az
	}
	cb = 1
aA:
	if cb != 0 {
		goto aB
	}
	a9 = R
aC:
	fE = m.G1
	if fE == 0 {
		goto aD
	}
	S = Q
	cm = a9
	cn = P
aE:
	fF = m.G1
	if fF == 0 {
		goto aF
	}
	co = cm
aG:
	T = S
	cp = co
	ba = cn
aH:
	fH = m.G1
	if fH != 0 {
		goto aI
	}
	bb = base.B2i32(T&2147483632 != 128)
aJ:
	fI = m.G1
	if fI == 0 {
		goto aK
	}
	av = T
	aw = bb
aL:
	fJ = m.G1
	if fJ == 0 {
		goto aM
	}
	U = av
	u = aw
	ax = ba
aN:
	fL = m.G1
	if fL == 0 {
		goto aO
	}
	bd = U
	ay = ax
aP:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(q == 2) != 0 {
		goto aQ
	}
	bi = bd
aR:
	gi = m.G1
	if gi == 0 {
		bp = bi
		aH = ay
		goto i
	}
	cD = bi
	bj = ay
aS:
	gj = m.G1
	if gj != 0 {
		goto aT
	}
	aA = r + 8
aU:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(q == 3) != 0 {
		goto aV
	}
	aG = aA
aW:
	g4 = m.G1
	if g4 == 0 {
		goto aX
	}
	c3 = aG
	c4 = bj
aY:
	bp = c3
	aH = c4
i:
	g6 = m.G1
	if g6 == 0 {
		goto aZ
	}
	c9 = bp
	da = u
	db = aH
a0:
	g7 = m.G1
	if g7 == 0 {
		goto a1
	}
	aa = c9
	ab = da
	aI = db
a2:
	g9 = m.G1
	if g9 == 0 {
		goto a3
	}
	br = aa
	aJ = aI
a4:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(q == 4) != 0 {
		goto a5
	}
	bw = br
a6:
	hG = m.G1
	if hG == 0 {
		bD = bw
		aS = aJ
		goto j
	}
	do = bw
	bx = aJ
a7:
	hH = m.G1
	if hH != 0 {
		goto a8
	}
	aL = r + 8
a9:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(q == 5) != 0 {
		goto ba
	}
	aR = aL
bb:
	is = m.G1
	if is == 0 {
		goto bc
	}
	dN = aR
	dO = bx
bd:
	bD = dN
	aS = dO
j:
	iu = m.G1
	if iu == 0 {
		goto be
	}
	dR = bD
bf:
	bE = dR
k:
	iv = m.G1
	if iv == 0 {
		goto bg
	}
	aT = bE
d:
	iw = m.G1
	if iw != 0 {
		goto bh
	}
	dS = -1
bi:
	aU = dS
e:
	ix = m.G1
	if ix == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dU = 1
	iH = m.G1
	if iH == dU {
		C = N
		D = p
		E = ao
		F = i
		G = dU
		goto a
	}
	ah = dT
	goto K
ai:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 24
	eG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(t)))
	eI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bU = eM
	bV = eI
	c = eH
	a2 = eJ
	bW = eK
	O = eL
	goto aj
b:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = y
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = r
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 24
	dT = 0
	goto l
ak:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	q = eT
	goto al
am:
	eV = m.G0
	bX = eV - 16
	m.G0 = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+380))
	a3 = bY
	ap = base.B2i32(bY != 256)
	r = bX
	goto an
ao:
	if ap != 0 {
		S = a3
		cm = ap
		cn = a2
		goto aE
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	aq = base.B2i32(bZ != b0)
	ar = bZ
	as = b0
	goto ap
aq:
	if aq != 0 {
		b9 = aq
		at = ar
		P = as
		goto aw
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b2 = base.B2i32(b1 == 2)
	if b1 == 2 {
		aT = b2
		goto d
	}
	a4 = b2
	goto ar
as:
	m.StepsLeft = b - 1
	e0 = Fn1418(m, c)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		v = a4
		w = ar
		x = as
		y = 0
		goto b
	}
	b4 = e0
	goto at
au:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e3 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	b6 = b5
	b7 = e4
	b8 = e3
	goto av
ax:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	ca = at + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	Q = e6
	R = base.B2i32(uint32(ca) < uint32(P))
	goto ay
az:
	cb = e7
	goto aA
aB:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(q == 1) != 0 {
		goto bk
	}
	cl = R
bl:
	a9 = cl
	goto aC
bk:
	cc = 0
	e9 = m.G1
	if e9 == 2 {
		goto bm
	}
	d = c
	ce = cc
bn:
	fg = m.G1
	if fg == 2 {
		goto bo
	}
	cf = cc
bp:
	fn = m.G1
	if fn == 0 {
		goto bq
	}
	a5 = ce
br:
	fp = m.G1
	ch = 0
	if base.B2i32(fp == ch)|base.B2i32(cf == ch) != 0 {
		goto bs
	}
bt:
	fr = m.G1
	if fr == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ck = 1
	fD = m.G1
	if fD == ck {
		v = Q
		w = R
		x = P
		y = ck
		goto b
	}
	cl = a8
	goto bl
bm:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 8
	fd = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(cd)))
	ff = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	d = fe
	ce = ff
	goto bn
bv:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = d
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = a5
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	a8 = 0
	goto f
bo:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cf = fm
	goto bp
bq:
	fo = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if fo == cg+8 {
		goto bw
	}
bx:
	a5 = cg
	goto br
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	goto bx
bs:
	m.StepsLeft = b - 1
	Fn1409(m, a5)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		goto bv
	}
	goto bt
bu:
	au = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a6 = base.B2i32(au != d+8)
	if a6 != 0 {
		ci = *(*int32)(unsafe.Add(a, uint32(au)+12))
		fs = *(*int32)(unsafe.Add(a, uint32(d)+36))
		*(*int32)(unsafe.Add(a, uint32(au)+12)) = fs
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = au
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = ci
		ft = *(*int32)(unsafe.Add(a, uint32(ci)))
		*(*int32)(unsafe.Add(a, uint32(d))) = ft
		a8 = a6
		goto f
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a7
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	a8 = a6
	goto f
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = Q
	T = Q
	cp = a9
	ba = P
	goto aH
aF:
	fG = base.B2i32(S < 0)
	if S < 0 {
		aU = S
		goto e
	}
	co = fG
	goto aG
aI:
	bb = cp
	goto aJ
aK:
	if bb != 0 {
		av = -4
		aw = T - 222
		goto aL
	}
	cq = T & 15
	*(*int32)(unsafe.Add(a, uint32(O))) = cq
	bE = cq
	goto k
aM:
	switch aw {
	case 0:
	case 1:
		c9 = av
		da = aw
		db = ba
		goto a0
	default:
		aU = av
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	U = cs
	u = cr
	ax = base.B2i32(uint32(cr-cs) < 2)
	goto aN
aO:
	if ax != 0 {
		cD = U
		bj = ax
		goto aS
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	bc = U + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	cu = base.B2i32(uint32(bc) < uint32(u))
	if uint32(bc) < uint32(u) {
		bp = cu
		aH = ct
		goto i
	}
	bd = cu
	ay = ct
	goto aP
aQ:
	cv = 0
	fN = m.G1
	if fN == 2 {
		goto by
	}
	e = c
	cx = cv
bz:
	fU = m.G1
	if fU == 2 {
		goto bA
	}
	cy = cv
bB:
	f1 = m.G1
	if f1 == 0 {
		goto bC
	}
	be = cx
bD:
	f3 = m.G1
	cA = 0
	if base.B2i32(f3 == cA)|base.B2i32(cy == cA) != 0 {
		goto bE
	}
bF:
	f5 = m.G1
	if f5 == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gh = m.G1
	if gh == 1 {
		v = bd
		w = u
		x = ay
		y = 2
		goto b
	}
	bi = bh
	goto aR
by:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(cw)))
	fT = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	e = fS
	cx = fT
	goto bz
bH:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = 0
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = e
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = be
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 8
	bh = 0
	goto g
bA:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cy = f0
	goto bB
bC:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if f2 == cz+8 {
		goto bI
	}
bJ:
	be = cz
	goto bD
bI:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	goto bJ
bE:
	m.StepsLeft = b - 1
	Fn1409(m, be)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bH
	}
	goto bF
bG:
	az = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bf = base.B2i32(az != e+8)
	if bf != 0 {
		cB = *(*int32)(unsafe.Add(a, uint32(az)+12))
		f6 = *(*int32)(unsafe.Add(a, uint32(e)+36))
		*(*int32)(unsafe.Add(a, uint32(az)+12)) = f6
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = az
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = cB
		f7 = *(*int32)(unsafe.Add(a, uint32(cB)))
		*(*int32)(unsafe.Add(a, uint32(e))) = f7
		bh = bf
		goto g
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bg
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	bh = bf
	goto g
aT:
	aA = cD
	goto aU
aV:
	cE = 2
	aB = 0
	gl = m.G1
	if gl == cE {
		goto bK
	}
	j = c
	bk = aA
	k = cE
	cF = aB
	cG = aB
bL:
	gw = m.G1
	if gw == 2 {
		goto bM
	}
	bl = aB
bN:
	gD = m.G1
	if gD == 0 {
		goto bO
	}
	W = cF
	X = cG
	cJ = aB
bP:
	gG = m.G1
	if gG == 0 {
		goto bQ
	}
	cP = W
	cQ = X
bR:
	bm = cP
	aD = cQ
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = m.G1
	cR = 0
	if base.B2i32(gL == cR)|base.B2i32(bl == cR) != 0 {
		goto bT
	}
	bn = bm
bU:
	gO = m.G1
	if gO == 0 {
		goto bV
	}
	cT = bn
	cU = aD
bW:
	aF = cT
	bo = cU
m:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(bl == 1) != 0 {
		goto bX
	}
bY:
	gS = m.G1
	if gS != 0 {
		goto bZ
	}
	cW = 1
b0:
	cX = cW
b1:
	gT = m.G1
	if gT == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g3 = m.G1
	if g3 == 1 {
		v = aA
		w = u
		x = bj
		y = 3
		goto b
	}
	aG = c1
	goto aW
bK:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 20
	gq = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(V)))
	gs = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(V)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(V)+16))
	j = gr
	bk = gs
	k = gt
	cF = gu
	cG = gv
	goto bL
o:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = c0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = cZ
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 20
	c1 = 0
	goto n
bM:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	bl = gC
	goto bN
bO:
	cH = *(*int32)(unsafe.Add(a, uint32(j)+32))
	gE = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(j)))
	cI = gE - gF
	W = cH
	X = cI
	cJ = base.B2i32(uint32(k) <= uint32(cI))
	goto bP
bQ:
	if cJ != 0 {
		aF = W
		bo = X
		goto m
	}
	cK = j + 8
	if W != cK {
		goto b3
	}
	Y = X
b4:
	gJ = base.B2i32(uint32(k) <= uint32(Y))
	if uint32(k) <= uint32(Y) {
		aF = gJ
		bo = Y
		goto m
	}
	cO = 0
	gK = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if gK == 2 {
		cX = cO
		goto b1
	}
	cP = cO
	cQ = Y
	goto bR
b3:
	cL = W
	cM = X
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(aC)))
	cN = gH - gI + cM
	if aC != cK {
		cL = aC
		cM = cN
		goto b5
	}
	Y = cN
	goto b4
bT:
	m.StepsLeft = b - 1
	gM = Fn1418(m, j)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		cY = bm
		cZ = aD
		c0 = 0
		goto o
	}
	bn = gM
	goto bU
bV:
	aE = bn + aD
	cS = base.B2i32(uint32(aE) < uint32(k))
	if uint32(aE) < uint32(k) {
		bm = cS
		aD = aE
		goto bS
	}
	cT = cS
	cU = aE
	goto bW
bX:
	m.StepsLeft = b - 1
	gQ = Fn1415(m, j, bk, k)
	a = m.M
	b = m.StepsLeft
	cV = 1
	gR = m.G1
	if gR == cV {
		cY = aF
		cZ = bo
		c0 = cV
		goto o
	}
	goto bY
bZ:
	cW = aF
	goto b0
b2:
	c1 = cX
	goto n
aX:
	c2 = base.B2i32(aG == 0)
	if aG == 0 {
		aT = c2
		goto d
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	c3 = c2
	c4 = g5
	goto aY
aZ:
	c5 = 65535
	c6 = aH & c5
	c7 = 8
	c8 = (c6<<(uint(c7)%32) | int32(uint32(c6)>>(uint(c7)%32))) & c5
	*(*int32)(unsafe.Add(a, uint32(O))) = c8
	bE = c8
	goto k
a1:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dc = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = dd
	ab = dc
	aI = base.B2i32(uint32(dc-dd) < 4)
	goto a2
a3:
	if aI != 0 {
		do = aa
		bx = aI
		goto a7
	}
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	bq = aa + 4
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	df = base.B2i32(uint32(bq) < uint32(ab))
	if uint32(bq) < uint32(ab) {
		bD = df
		aS = de
		goto j
	}
	br = df
	aJ = de
	goto a4
a5:
	dg = 0
	hb = m.G1
	if hb == 2 {
		goto b6
	}
	f = c
	di = dg
b7:
	hi = m.G1
	if hi == 2 {
		goto b8
	}
	dj = dg
b9:
	hp = m.G1
	if hp == 0 {
		goto ca
	}
	bs = di
cb:
	hr = m.G1
	dl = 0
	if base.B2i32(hr == dl)|base.B2i32(dj == dl) != 0 {
		goto cc
	}
cd:
	ht = m.G1
	if ht == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hF = m.G1
	if hF == 1 {
		v = br
		w = ab
		x = aJ
		y = 4
		goto b
	}
	bw = bv
	goto a6
b6:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 8
	hf = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(dh)))
	hh = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	f = hg
	di = hh
	goto b7
cf:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = f
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = bs
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 8
	bv = 0
	goto h
b8:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	dj = ho
	goto b9
ca:
	hq = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dk = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if hq == dk+8 {
		goto cg
	}
ch:
	bs = dk
	goto cb
cg:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	goto ch
cc:
	m.StepsLeft = b - 1
	Fn1409(m, bs)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		goto cf
	}
	goto cd
ce:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bt = base.B2i32(aK != f+8)
	if bt != 0 {
		dm = *(*int32)(unsafe.Add(a, uint32(aK)+12))
		hu = *(*int32)(unsafe.Add(a, uint32(f)+36))
		*(*int32)(unsafe.Add(a, uint32(aK)+12)) = hu
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = aK
		*(*int32)(unsafe.Add(a, uint32(f)+32)) = dm
		hv = *(*int32)(unsafe.Add(a, uint32(dm)))
		*(*int32)(unsafe.Add(a, uint32(f))) = hv
		bv = bt
		goto h
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bu
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	bv = bt
	goto h
a8:
	aL = do
	goto a9
ba:
	aM = 0
	hJ = m.G1
	if hJ == 2 {
		goto ci
	}
	l = c
	by = aL
	n = 4
	dp = aM
	dq = aM
cj:
	hT = m.G1
	if hT == 2 {
		goto ck
	}
	bz = aM
cl:
	h0 = m.G1
	if h0 == 0 {
		goto cm
	}
	ad = dp
	ae = dq
	dt = aM
cn:
	h3 = m.G1
	if h3 == 0 {
		goto co
	}
	dz = ad
	dA = ae
cp:
	bA = dz
	aO = dA
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = m.G1
	dB = 0
	if base.B2i32(h8 == dB)|base.B2i32(bz == dB) != 0 {
		goto cr
	}
	bB = bA
cs:
	ib = m.G1
	if ib == 0 {
		goto ct
	}
	dD = bB
	dE = aO
cu:
	aQ = dD
	bC = dE
p:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(bz == 1) != 0 {
		goto cv
	}
cw:
	ig = m.G1
	if ig != 0 {
		goto cx
	}
	dG = 1
cy:
	dH = dG
cz:
	ih = m.G1
	if ih == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ir = m.G1
	if ir == 1 {
		v = aL
		w = ab
		x = bx
		y = 5
		goto b
	}
	aR = dL
	goto bb
ci:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 20
	hN = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(ac)))
	hP = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	l = hO
	by = hP
	n = hQ
	dp = hR
	dq = hS
	goto cj
r:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = dK
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = l
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = dJ
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 20
	dL = 0
	goto q
ck:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	bz = hZ
	goto cl
cm:
	dr = *(*int32)(unsafe.Add(a, uint32(l)+32))
	h1 = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(l)))
	ds = h1 - h2
	ad = dr
	ae = ds
	dt = base.B2i32(uint32(n) <= uint32(ds))
	goto cn
co:
	if dt != 0 {
		aQ = ad
		bC = ae
		goto p
	}
	du = l + 8
	if ad != du {
		goto cB
	}
	af = ae
cC:
	h6 = base.B2i32(uint32(n) <= uint32(af))
	if uint32(n) <= uint32(af) {
		aQ = h6
		bC = af
		goto p
	}
	dy = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if h7 == 2 {
		dH = dy
		goto cz
	}
	dz = dy
	dA = af
	goto cp
cB:
	dv = ad
	dw = ae
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	dx = h4 - h5 + dw
	if aN != du {
		dv = aN
		dw = dx
		goto cD
	}
	af = dx
	goto cC
cr:
	m.StepsLeft = b - 1
	h9 = Fn1418(m, l)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		dI = bA
		dJ = aO
		dK = 0
		goto r
	}
	bB = h9
	goto cs
ct:
	aP = bB + aO
	dC = base.B2i32(uint32(aP) < uint32(n))
	if uint32(aP) < uint32(n) {
		bA = dC
		aO = aP
		goto cq
	}
	dD = dC
	dE = aP
	goto cu
cv:
	m.StepsLeft = b - 1
	id = Fn1415(m, l, by, n)
	a = m.M
	b = m.StepsLeft
	dF = 1
	ie = m.G1
	if ie == dF {
		dI = aQ
		dJ = bC
		dK = dF
		goto r
	}
	goto cw
cx:
	dG = aQ
	goto cy
cA:
	dL = dH
	goto q
bc:
	dM = base.B2i32(aR == 0)
	if aR == 0 {
		aT = dM
		goto d
	}
	it = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dN = dM
	dO = it
	goto bd
be:
	dP = 16711935
	dQ = base.I32_rotr(aS, int32(24))&dP | base.I32_rotr(aS&dP, int32(8))
	*(*int32)(unsafe.Add(a, uint32(O))) = dQ
	dR = dQ
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	aU = 0
	goto e
bh:
	dS = aT
	goto bi
bj:
	m.G0 = r + 16
	dT = aU
	goto l
L:
	ai = N
	dW = p
	goto N
O:
	dX = 1
	bG = ai<<(uint(dX)%32) | dX
	goto R
P:
	dY = 0
	iL = m.G1
	if iL == 2 {
		goto cE
	}
	aV = ai
	d0 = dY
cF:
	iS = m.G1
	if iS == 2 {
		goto cG
	}
	d1 = dY
cH:
	iZ = m.G1
	if iZ == 0 {
		goto cI
	}
	aW = d0
cJ:
	i1 = m.G1
	d2 = 0
	if base.B2i32(i1 == d2)|base.B2i32(d1 == d2) != 0 {
		goto cK
	}
	A = aW
cL:
	i4 = m.G1
	if i4 == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jf = m.G1
	if jf == 1 {
		C = ai
		D = p
		E = ah
		F = i
		G = 2
		goto a
	}
	d7 = d6
	goto Q
cE:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 8
	iP = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	iR = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	aV = iQ
	d0 = iR
	goto cF
cN:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = 0
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = aV
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = aW
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 8
	d6 = 0
	goto s
cG:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	d1 = iY
	goto cH
cI:
	i0 = *(*int32)(unsafe.Add(a, _consts[20]))
	aW = i0
	goto cJ
cK:
	bF = 1
	m.StepsLeft = b - 1
	i2 = Fn3221(m, aW, bF, bF)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == bF {
		goto cN
	}
	A = i2
	goto cL
cM:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if d3&16384 != 0 {
		goto cO
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = aV
	d4 = 1
cP:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = d4
	d6 = A
	goto s
cO:
	*(*int32)(unsafe.Add(a, uint32(A))) = d3&-16744449 | 32768
	d4 = aV
	goto cP
S:
	m.G0 = K + 16
	m.StepsLeft = b
	return bG
T:
	m.StepsLeft = b - 1
	Fn3989(m, B, 16828499)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		C = B
		D = aj
		E = ak
		F = al
		G = 3
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	jl = *(*int32)(unsafe.Add(a, _consts[19]))
	aX = jl
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3962(m, aX, 16797746, 0)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		C = aX
		D = bH
		E = bI
		F = bJ
		G = 4
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn1544(m, bK, bL)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		C = bK
		D = d9
		E = bL
		F = ea
		G = 5
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1746(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bV, bW, bX, bY, bZ, f, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, i, aY, aZ, ap, aq, a0, a1, a2, a3, a4, ca, cb, cc, cd, ce int32
	var cf, cg, u, ch, ci, a5, a6, a7, ar, d, e, v, cj, as, a8, at int32
	var n, au, av, aw, ax, a9, ck, ba, cl, r, o, w, bb, bc, bd, be int32
	var cm, ay, cn, x, az, bf, bg, aA, bh, H, bi, aB, aC, bj, y, z int32
	var aD, aE, bk, bl, aF, aG, I, j, bm, k, bn, bo, aH, aI, bp, aJ int32
	var A, B, J, K, s, co, bq, cp, c, C, cq, cr, cs, t, aK, ct int32
	var cu, br, aL, aM, bs, aN, cv, L, N, aO, cw, bt, aP, cx, cy, O int32
	var cz, bu, aQ, P, aR, aS, cA, cB, bv, bw, bx, cC, cD, Q, R, D int32
	var S, cE, cF, by, cG, E, cH, cI, bz, cJ, cK, T, U, V, cL, cM int32
	var cN, W, cO, cP, cQ, bA, bB, bC, bD, bE, bF, bG, aT, X, cR, cS int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, Y, aU, F, bP, Z, cT, cU, bQ int32
	var cV, aV, aa, cW, cX, ab, cY, cZ, c0, bR, c1, c2, bS, bT, aW, ac int32
	var c3, aX, c4, p, c5, ad, ae, af, ag, ah, ai, aj, ak, al, c6, c7 int32
	var c8, c9, da, db, g, dc, dd, de int32
	var df, am, q, l, dg, dh, G, an, bU, ao int64
	h = 0
	bV = m.G1
	if bV == 2 {
		goto g
	}
	i = l0
	aY = h
	aZ = h
	ap = h
	aq = h
	a0 = h
	a1 = h
	a2 = h
	a3 = h
	a4 = h
	am = 0
h:
	ca = m.G1
	if ca == 2 {
		goto i
	}
	u = h
j:
	ch = m.G1
	if ch == 0 {
		goto k
	}
	ar = aZ
	d = a1
	e = a2
	v = a4
l:
	cj = m.G1
	if cj == 0 {
		goto m
	}
	aJ = aY
	A = ar
	B = ap
	J = aq
	K = a0
	s = a3
n:
	co = m.G1
	if co == 0 {
		goto o
	}
	c = aJ
	C = K
p:
	cq = m.G1
	if cq == 0 {
		goto q
	}
	L = A
	N = J
	aO = C
r:
	cw = m.G1
	bt = 0
	if base.B2i32(cw == bt)|base.B2i32(u == bt) != 0 {
		goto s
	}
	O = B
t:
	cz = m.G1
	if O != 0 {
		goto u
	}
	bu = 1
v:
	if bu == 0 {
		p = O
		goto a
	}
	aQ = L
	P = O
	aR = N
	aS = aO
e:
	cA = m.G1
	if cA == 0 {
		goto w
	}
	Q = c
	R = aQ
	D = aR
	S = aS
	G = am
x:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(u == 1) != 0 {
		goto y
	}
	E = P
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	T = Q
	U = R
	V = S
	an = G
B:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(u == 2) != 0 {
		goto C
	}
	W = E
D:
	cO = m.G1
	if cO == 0 {
		goto E
	}
	bA = e
	bB = s
F:
	bC = T
	bD = U
	bE = W
	bF = D
	bG = V
	aT = bA
	X = bB
	bU = an
G:
	cR = m.G1
	if cR == 0 {
		goto H
	}
	bK = i
	bL = bC
	bM = bD
	bN = bE
I:
	bO = bK
	Y = bL
	aU = bM
	F = bN
	bP = bF
	Z = aT
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto K
	}
	aV = bO
	aa = bP
L:
	cW = m.G1
	if cW == 0 {
		goto M
	}
	ab = aV
N:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(u == 3) != 0 {
		goto O
	}
	bR = ab
P:
	c1 = m.G1
	if c1 == 0 {
		goto Q
	}
	bS = F
	bT = Z
R:
	aW = bS
	ac = bT
S:
	c3 = m.G1
	if c3 == 0 {
		goto T
	}
U:
	p = aW
a:
	c5 = m.G1
	if c5 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 48
	bZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	df = *(*int64)(unsafe.Add(a, uint32(f)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = b0
	aY = b1
	aZ = b2
	ap = b9
	aq = b3
	a0 = b5
	a1 = b4
	a2 = b6
	a3 = b7
	a4 = b8
	am = df
	goto h
b:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = al
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aj
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 48
	m.StepsLeft = b
	return 0
i:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	u = cg
	goto j
k:
	ci = m.G0
	a5 = ci - 16
	m.G0 = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+104))
	ar = base.B2i32(0 < a7)
	d = a6
	e = a7
	v = a5
	goto l
m:
	if ar == 0 {
		goto W
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a8 = as - 1
	at = *(*int32)(unsafe.Add(a, uint32(d)+100))
	n = 0
	au = ap
	av = aq
	aw = at + 76
	ax = e + 7
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = at + n*48
	ck = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if uint32(ck) < uint32(as) {
		aB = au
		aC = av
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(cl) <= uint32(a8) {
		y = au
		z = av
		goto c
	}
	r = ba
	o = a8
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if w == 0 {
		goto Z
	}
	bb = base.I32_div_u_s(o, w)
	bc = w * bb
	bd = bb << 2
	be = *(*int32)(unsafe.Add(a, uint32(bd+r)+12))
	if be != 0 {
		r = be
		o = o - bc
		goto Y
	}
	y = bd
	z = bc
c:
	aD = n + 1
	if e <= aD {
		aH = aD
		aI = z
		goto f
	}
	aE = e - n - 2
	if (e+(n^-1))&7 != 0 {
		goto aa
	}
	I = aD
ab:
	if uint32(aE) < 7 {
		aH = I
		aI = aE
		goto f
	}
	j = at + I*48
	bm = e - I
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(j+364))) = k
	*(*int32)(unsafe.Add(a, uint32(j+316))) = k
	*(*int32)(unsafe.Add(a, uint32(j+268))) = k
	*(*int32)(unsafe.Add(a, uint32(j+220))) = k
	*(*int32)(unsafe.Add(a, uint32(j+172))) = k
	*(*int32)(unsafe.Add(a, uint32(j+124))) = k
	*(*int32)(unsafe.Add(a, uint32(j+76))) = k
	*(*int32)(unsafe.Add(a, uint32(j+28))) = k
	bn = j + 384
	bo = bm - 8
	if bo != 0 {
		j = bn
		bm = bo
		goto ac
	}
	aH = bn
	aI = aE
f:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	aJ = aH
	A = bp
	B = y
	J = aI
	K = base.B2i32(bp == 2)
	s = as
	goto n
W:
	p = 0
	goto a
ad:
	p = 0
	goto a
d:
	bj = n + 1
	if bj != e {
		n = bj
		au = aB
		av = aC
		aw = aw + 48
		ax = ax + 7
		goto X
	}
	goto ad
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(cm) <= 4000 {
		goto ae
	}
	x = r + 12
	az = base.I32_rem_u_s(o, int32(125))
	bf = *(*int32)(unsafe.Add(a, uint32(x+az<<2)))
	if bf == 0 {
		y = x
		z = az
		goto c
	}
	bg = bf
	aA = az
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg == o+1 {
		aB = x
		aC = aA
		goto d
	}
	bh = aA + 1
	if bh == 125 {
		goto ag
	}
	H = bh
ah:
	bi = *(*int32)(unsafe.Add(a, uint32(x+H<<2)))
	if bi != 0 {
		bg = bi
		aA = H
		goto af
	}
	y = x
	z = H
	goto c
ae:
	ay = int32(uint32(o) >> 3)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ay+r)+12)))
	if int32(uint32(cn)>>(uint(o&7)%32))&1 == 0 {
		y = ay
		z = w
		goto c
	}
	aB = ay
	aC = w
	goto d
ag:
	H = 0
	goto ah
aa:
	bk = 0
	bl = bk
	aF = aw
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = bl - 1
	if aG != bk-ax&7 {
		bl = aG
		aF = aF + 48
		goto ai
	}
	I = n - aG + 1
	goto ab
o:
	if K != 0 {
		bC = aJ
		bD = A
		bE = B
		bF = J
		bG = K
		aT = e
		X = s
		bU = am
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cp = *(*int32)(unsafe.Add(a, uint32(bq)))
	c = bq
	C = cp
	goto p
q:
	if C != 0 {
		aQ = A
		P = B
		aR = J
		aS = C
		goto e
	}
	if A != 4 {
		goto aj
	}
ak:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	aL = -1
	aM = cs
	bs = C
	aN = 1020
al:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8222
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(c))) = 17927000
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aM
	aQ = aL
	P = aN
	aR = aM
	aS = bs
	goto e
am:
	cv = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	L = cv
	N = aK
	aO = ct
	goto r
an:
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	ct = base.B2i32(t == 0)
	if t == 0 {
		goto am
	}
	cu = base.B2i32(0 < t)
	if 0 < t {
		goto ao
	}
	br = 1020
ap:
	aL = t
	aM = aK
	bs = cu
	aN = br
	goto al
aj:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if cr == 0 {
		goto an
	}
	goto ak
ao:
	br = t
	goto ap
s:
	aP = 0
	m.StepsLeft = b - 1
	cx = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, N, aP, c, 8222, aP)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		ad = i
		ae = c
		af = L
		ag = B
		ah = N
		ai = aO
		aj = e
		ak = s
		ao = am
		al = aP
		goto b
	}
	O = cx
	goto t
u:
	bu = cz
	goto v
w:
	cB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+72))
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	dh = *(*int64)(unsafe.Add(a, uint32(d)+168))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bx = 16711935
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = base.I32_rotr(bw&bx, int32(8)) | base.I32_rotr(bw, int32(24))&bx
	cC = *(*int32)(unsafe.Add(a, uint32(bv)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	Q = bv
	R = v + 12
	D = cB
	S = cD
	G = (dh + 4) * dg
	goto x
y:
	m.StepsLeft = b - 1
	cF = m.T0[S].(func(*base.Module, int32, int32, int32, int64) int32)(m, Q, R, 4, G)
	a = m.M
	b = m.StepsLeft
	by = 1
	cG = m.G1
	if cG == by {
		ad = i
		ae = Q
		af = R
		ag = P
		ah = D
		ai = S
		aj = e
		ak = s
		ao = G
		al = by
		goto b
	}
	E = cF
	goto z
A:
	if E != 0 {
		p = E
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+168))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	T = bz
	U = cI
	V = cK
	an = G + 4
	goto B
C:
	m.StepsLeft = b - 1
	cM = m.T0[V].(func(*base.Module, int32, int32, int32, int64) int32)(m, T, D, U, an)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		ad = i
		ae = T
		af = U
		ag = E
		ah = D
		ai = V
		aj = e
		ak = s
		ao = an
		al = 2
		goto b
	}
	W = cM
	goto D
E:
	if W != 0 {
		p = W
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bA = cP
	bB = cQ
	goto F
H:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cS + 1
	bH = 0
	bI = base.B2i32(bH < aT)
	if bI != bH {
		bJ = 0
		bK = bI
		bL = 16
		bM = bJ
		bN = bJ
		goto I
	}
	p = 0
	goto a
K:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+100))
	bQ = Y + cU
	cV = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	aV = base.B2i32(uint32(cV) < uint32(X))
	aa = bQ
	goto L
M:
	if aV != 0 {
		aW = F
		ac = Z
		goto S
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = cX
	goto N
O:
	m.StepsLeft = b - 1
	cZ = Fn1911(m, ab, X)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		ad = ab
		ae = Y
		af = aU
		ag = F
		ah = aa
		ai = bG
		aj = Z
		ak = X
		ao = bU
		al = 3
		goto b
	}
	bR = cZ
	goto P
Q:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bS = bR | F
	bT = c2
	goto R
T:
	aX = aU + 1
	c4 = base.B2i32(aX < ac)
	if aX < ac {
		bO = c4
		Y = Y + 48
		aU = aX
		F = aW
		bP = aa
		Z = ac
		goto J
	}
	goto U
V:
	m.G0 = v + 16
	m.StepsLeft = b
	return p
}
func Fn1897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bO, bP, bQ, bR, bS, e, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, c, h, k, aj, ak, al, aR, K, aS, L, aT, aU int32
	var am, b6, b7, b8, b9, ca, cb, cc, j, cd, ce, aV, aW, aX, cf, an int32
	var N, ao, l, n, cg, O, ch, aY, ci, cj, ap, ck, aq, cl, aZ, a0 int32
	var ar, a1, a2, a3, as, a4, cm, cn, a5, a6, at, a7, au, av, a8, B int32
	var co, cp, aw, ax, ay, a9, cq, cr, ba, az, P, aA, F, G, cs, bb int32
	var ct, Q, R, S, o, cu, bc, cv, cw, aB, T, U, i, aC, cx, V int32
	var cy, bd, cz, cA, be, cB, aD, aE, cC, aF, bf, H, cD, bg, bh, aG int32
	var bi, bj, bk, aH, bl, cE, cF, bm, bn, aI, bo, bp, bq, br, C, cG int32
	var cH, aJ, aK, aL, bs, cI, cJ, bt, bu, aM, aN, bv, cK, d, W, aO int32
	var I, cL, bw, X, Y, cM, cN, Z, cO, cP, cQ, cR, bx, by, bz, cS int32
	var bA, bB, D, cT, bC, cU, aa, aP, cV, bD, ab, ac, cW, cX, ad, cY int32
	var cZ, c0, c1, bE, bF, bG, c2, bH, ae, E, c3, bI, c4, bJ, af, ag int32
	var c5, c6, ah, c7, c8, bK, c9, p, q, r, s, t, da, bL, db, dc int32
	var u, dd, de, aQ, df, dg, ai, bM, bN, dh, di, dj, dk, J, dl, v int32
	var w, x, y, z, A, dm, dn, do, dp, dq, dr, f, ds, dt, du int32
	g = 0
	bO = m.G1
	if bO == 2 {
		goto h
	}
	c = l0
	h = l1
	k = l2
	aj = l3
	ak = l4
	al = g
	aR = g
	K = g
	aS = g
	L = g
	aT = g
	aU = g
	am = g
i:
	b6 = m.G1
	if b6 == 2 {
		goto j
	}
	j = g
k:
	cd = m.G1
	if cd == 0 {
		goto l
	}
	N = aR
	ao = aS
	l = aT
	n = aU
m:
	cg = m.G1
	if cg == 0 {
		goto n
	}
	O = al
o:
	ch = m.G1
	aY = 0
	if base.B2i32(ch == aY)|base.B2i32(j == aY) != 0 {
		goto p
	}
q:
	cj = m.G1
	if cj == 0 {
		J = O
		goto c
	}
	ap = O
r:
	ck = m.G1
	if ck != 0 {
		goto s
	}
	aq = base.B2i32(h == 0)
t:
	cl = m.G1
	if cl == 0 {
		goto u
	}
	aB = ap
	T = aq
	U = K
	i = ao
	aC = L
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	V = aB
x:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
z:
	cA = m.G1
	if cA == 0 {
		J = V
		goto c
	}
	be = V
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	d = be
	W = T
	aO = U
	I = aC
C:
	cL = m.G1
	if cL == 0 {
		goto D
	}
	X = W
	Y = aO
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
	Z = Y
G:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
I:
	cQ = m.G1
	if cQ == 0 {
		goto J
	}
	bx = I
K:
	by = Z
	bz = bx
L:
	cS = m.G1
	if cS == 0 {
		goto M
	}
N:
	bA = X
	bB = by
	D = bz
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	aa = bA
	aP = bB
Q:
	cV = m.G1
	if cV == 0 {
		goto R
	}
	ab = aa
	ac = aP
S:
	cW = m.G1
	if cW == 0 {
		goto T
	}
	ad = ac
U:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(j == 3) != 0 {
		goto V
	}
W:
	c0 = m.G1
	if c0 == 0 {
		goto X
	}
	bE = D
Y:
	bF = ad
	bG = bE
Z:
	c2 = m.G1
	if c2 == 0 {
		goto aa
	}
ab:
	bH = ab
	ae = bF
	E = bG
ac:
	c3 = m.G1
	if c3 == 0 {
		goto ad
	}
	af = bH
	ag = i
ae:
	c5 = m.G1
	if c5 == 0 {
		goto af
	}
	ah = ag
ag:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(j == 4) != 0 {
		goto ah
	}
ai:
	bK = ah
aj:
	c9 = m.G1
	if c9 == 0 {
		goto ak
	}
al:
	p = d
	q = af
	r = ae
	s = bK
	t = E
b:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(j == 5) != 0 {
		goto am
	}
	u = q
an:
	dd = m.G1
	de = m.G1
	if de != 0 {
		goto ao
	}
	if u == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ak
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aQ
	df = n | k&8
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(df)
	dg = *(*int32)(unsafe.Add(a, uint32(c)+312))
	ai = aQ
	bM = base.B2i32(dg == aQ)
aq:
	if bM != 0 {
		goto ar
	}
	bN = 1
as:
	if bN != 0 {
		goto at
	}
au:
	dk = m.G1
	if dk == 0 {
		goto av
	}
aw:
	J = ai
c:
	dl = m.G1
	if dl == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 52
	bS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bT
	h = b5
	k = bU
	aj = bV
	ak = bW
	al = bY
	aR = bZ
	K = b0
	aS = b1
	L = b2
	aT = b3
	aU = b4
	am = bX
	goto i
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = A
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = n
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 52
	m.StepsLeft = b
	return 0
j:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	j = cc
	goto k
l:
	ce = m.G0
	aV = ce - 16
	m.G0 = aV
	aW = 2
	if k == 8 {
		goto ay
	}
	aX = k
az:
	cf = base.B2i32(k == 4)
	if k == 4 {
		goto aA
	}
	an = aX
aB:
	N = base.B2i32(4294967292 < uint32(an-4))
	ao = cf
	l = aV
	n = an
	goto m
ay:
	aX = aW
	goto az
aA:
	an = aW
	goto aB
n:
	if N != 0 {
		ap = al
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 195544
	*(*int32)(unsafe.Add(a, uint32(l))) = 16871012
	O = 21
	goto o
p:
	m.StepsLeft = b - 1
	Fn1651(m, 21, 16912267, l)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		v = O
		w = N
		x = K
		y = ao
		z = L
		A = 0
		goto a
	}
	goto q
s:
	aq = N
	goto t
u:
	if aq == 0 {
		goto aC
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = ap
	R = K
	S = L
	o = ct
aD:
	cu = base.B2i32(o == 0)
	if o == 0 {
		p = Q
		q = cu
		r = R
		s = o
		t = S
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cv = base.B2i32(bc == 0)
	if bc == 0 {
		p = Q
		q = cv
		r = R
		s = o
		t = S
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+208))
	aB = Q
	T = base.B2i32(cw == 0)
	U = R
	i = o
	aC = S
	goto v
aC:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aZ != 0 {
		goto aE
	}
	as = g
aF:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if a4 != 0 {
		goto aG
	}
	a6 = c + 460
	at = c + 464
aH:
	a7 = 18706036
	au = *(*int32)(unsafe.Add(a, uint32(a6)))
	if au == 0 {
		P = au
		aA = at
		F = a7
		goto d
	}
	av = au
	a8 = at
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(a8)))
	co = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if as != co {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aw = cp
	ax = h
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ay == a9 {
		goto aK
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[22]))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[22]))))
	if cq != cr {
		goto f
	}
aL:
	ba = 1
	aw = aw + ba
	ax = ax + ba
	goto aJ
aE:
	a0 = aZ
	ar = h + 1
	a1 = g
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = (a1 + a0&223) * -1640531535
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if a3 != 0 {
		a0 = a3
		ar = ar + 1
		a1 = a2
		goto aM
	}
	as = a2
	goto aF
aG:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+456))
	cn = base.I32_rem_u_s(as, cm)
	a5 = a4 + cn<<3
	a6 = a5
	at = a5 + 4
	goto aH
d:
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cs = base.B2i32(G == 0)
	if G == 0 {
		p = G
		q = cs
		r = P
		s = aA
		t = F
		goto b
	}
	bb = 20
	Q = G
	R = P
	S = F
	o = G + n*bb - bb
	goto aD
aN:
	P = az
	aA = B
	F = a7
	goto d
f:
	az = av - 1
	if az != 0 {
		av = az
		a8 = B
		goto aI
	}
	goto aN
aK:
	if ay != 0 {
		goto aL
	}
	P = av
	aA = B
	F = B
	goto d
w:
	if T != 0 {
		be = aB
		goto A
	}
	V = 5
	goto x
y:
	m.StepsLeft = b - 1
	Fn1730(m, c, 5, 16800949, 0)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cz = m.G1
	if cz == bd {
		v = V
		w = T
		x = U
		y = i
		z = aC
		A = bd
		goto a
	}
	goto z
B:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD != 0 {
		goto aO
	}
	bf = aD
aP:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	cD = base.B2i32(n != H&247)
	if n != H&247 {
		p = bf
		q = cD
		r = U
		s = i
		t = H
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bg == 0 {
		goto aQ
	}
	bh = bg
	aG = h + 1
	bi = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = (bi + bh&223) * -1640531535
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bk != 0 {
		bh = bk
		aG = aG + 1
		bi = bj
		goto aR
	}
	aH = bj
aS:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if bl != 0 {
		goto aT
	}
	bn = c + 460
	aI = c + 464
aU:
	bo = 18706036
	bp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bp == 0 {
		aM = bo
		aN = aI
		goto e
	}
	bq = aI
	br = bp
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(bq)))
	cG = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aH != cG {
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aJ = cH
	aK = h
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if aL == bs {
		goto aX
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[22]))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[22]))))
	if cI != cJ {
		goto g
	}
aY:
	bt = 1
	aJ = aJ + bt
	aK = aK + bt
	goto aW
aO:
	aE = aD
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+152)) = uint8(cC)
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if aF != 0 {
		aE = aF
		goto aZ
	}
	bf = aF
	goto aP
aQ:
	aH = 0
	goto aS
aT:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+456))
	cF = base.I32_rem_u_s(aH, cE)
	bm = bl + cF<<3
	bn = bm
	aI = bm + 4
	goto aU
e:
	bv = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	d = bv
	W = base.B2i32(H != cK)
	aO = aN
	I = H
	goto C
a0:
	aM = bo
	aN = C
	goto e
g:
	bu = br - 1
	if bu != 0 {
		bq = C
		br = bu
		goto aV
	}
	goto a0
aX:
	if aL != 0 {
		goto aY
	}
	aM = C
	aN = C
	goto e
D:
	if W != 0 {
		bA = W
		bB = aO
		D = I
		goto O
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = bw
	Y = base.B2i32(bw == 0)
	goto E
F:
	if Y != 0 {
		by = Y
		bz = I
		goto L
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = cN
	goto G
H:
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		v = d
		w = X
		x = Z
		y = i
		z = I
		A = 2
		goto a
	}
	goto I
J:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	bx = cR
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto N
P:
	bC = D & 255
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	aa = base.B2i32(bC != cU)
	aP = bC
	goto Q
R:
	if aa != 0 {
		bH = aa
		ae = aP
		E = D
		goto ac
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ab = bD
	ac = base.B2i32(bD == 0)
	goto S
T:
	if ac != 0 {
		bF = ac
		bG = D
		goto Z
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ad = cX
	goto U
V:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		v = d
		w = ab
		x = ad
		y = i
		z = D
		A = 3
		goto a
	}
	goto W
X:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	bE = c1
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto ab
ad:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	c4 = base.B2i32(bI != E&255)
	if bI != E&255 {
		p = d
		q = c4
		r = ae
		s = i
		t = E
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	af = bJ
	ag = base.B2i32(bJ == 0)
	goto ae
af:
	if ag != 0 {
		bK = ag
		goto aj
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ah = c6
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		v = d
		w = af
		x = ae
		y = ah
		z = E
		A = 4
		goto a
	}
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	goto al
am:
	bL = 1
	m.StepsLeft = b - 1
	db = Fn1903(m, c, n, h, bL)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == bL {
		v = p
		w = q
		x = r
		y = s
		z = t
		A = 5
		goto a
	}
	u = db
	goto an
ao:
	ai = p
	bM = h
	goto aq
ap:
	J = 7
	goto c
ar:
	bN = dd
	goto as
at:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(j == 6) != 0 {
		goto a1
	}
a2:
	dj = m.G1
	if dj == 0 {
		J = ai
		goto c
	}
	goto au
a1:
	m.StepsLeft = b - 1
	Fn1725(m, c, 0)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		v = ai
		w = u
		x = r
		y = s
		z = t
		A = 6
		goto a
	}
	goto a2
av:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -1
	goto aw
ax:
	m.G0 = l + 16
	m.StepsLeft = b
	return J
}
func Fn1929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cv, cw, cx, cy, cz, e, cA, cB, cC, cD, cE, cF, cG, cH, c int32
	var aB, h, a7, G, a8, j, k, cI, cJ, cK, cL, cM, cN, cO, l, cP int32
	var cQ, a9, i, f, n, cR, cS, cT, ai, aj, ak, cU, ba, cV, cW, bb int32
	var cX, bc, aC, bd, cY, cZ, be, aD, bf, c0, c1, bg, aE, bh, c2, c3 int32
	var bi, aF, bj, c4, c5, c6, c7, al, am, U, an, c8, c9, bk, da, aG int32
	var db, dc, bl, bm, bn, bo, bp, dd, de, df, bq, O, aH, V, W, dg int32
	var dh, di, dj, dk, ao, dl, br, dm, dn, o, do, ap, bs, bt, bu, bv int32
	var X, Y, dp, bw, dq, bx, dr, by, bz, bA, ds, dt, bB, bC, aI, bD int32
	var bE, du, bF, bG, bH, bI, dv, bJ, aq, bK, bL, dw, bM, dx, bN, dy int32
	var dz, bO, ar, bP, bQ, dA, bR, dB, bS, dC, dD, aJ, as, aK, aL, dE int32
	var dF, bT, aM, dG, dH, dI, aN, dJ, P, bU, Q, bV, at, dK, dL, dM int32
	var Z, H, dN, bW, dO, dP, dQ, aO, dR, bX, aP, dS, dT, dU, J, dV int32
	var dW, dX, dY, au, aQ, dZ, d0, d1, bY, d2, aa, bZ, av, b0, b1, d3 int32
	var aR, d4, aS, aw, aT, d5, d6, d7, ax, ay, aU, aV, d8, d9, ea, b2 int32
	var eb, ec, b3, aW, ed, b4, b5, ee, b6, b7, d, ef, p, q, r, s int32
	var t, u, v, w, eg, eh, ei, ej, ek, el, g, em, en, eo int32
	var ab, ep, eq, er, es, et, I, x, y, z, A, eu, az, b8, b9, ev int64
	var ca, aX, aA, ew, aY, cb, aZ, cc, ac, K, R, ad, cd, ce, S, a0 int64
	var ex, L, a1, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, a2, a3, a4 int64
	var a5, a6, cp, ae, af, ag, ah, ey, T, cq, cr, cs, ct, cu, ez, eA int64
	var B, C, D, E, F int64
	N = 0
	ab = 0
	cv = m.G1
	if cv == 2 {
		goto d
	}
	c = l0
	aB = l1
	h = l2
	a7 = N
	G = N
	a8 = N
	j = N
	k = N
	I = ab
	x = ab
	y = ab
	z = ab
	A = ab
e:
	cI = m.G1
	if cI == 2 {
		goto f
	}
	l = N
g:
	cP = m.G1
	if cP == 0 {
		goto h
	}
	i = aB
	f = a7
	n = a8
i:
	cR = m.G1
	if cR == 0 {
		goto j
	}
	ai = i
	aj = h
	ak = f
k:
	cU = m.G1
	ba = 0
	if base.B2i32(cU == ba)|base.B2i32(l == ba) != 0 {
		goto l
	}
	bb = ai
m:
	cX = m.G1
	if cX == 0 {
		goto n
	}
	bc = bb
	aC = aj
	bd = ak
o:
	cY = m.G1
	if cY == 0 {
		goto p
	}
	be = bc
	aD = aC
	bf = bd
q:
	c0 = m.G1
	if c0 == 0 {
		goto r
	}
	bg = be
	aE = aD
	bh = bf
s:
	c2 = m.G1
	if c2 == 0 {
		goto t
	}
	bi = bg
	aF = aE
	bj = bh
u:
	c4 = m.G1
	if c4 == 0 {
		goto v
	}
	al = bi
	am = aF
	U = bj
	an = G
	az = I
w:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	aG = al
y:
	db = m.G1
	if db == 0 {
		goto z
	}
	bl = aG
	cc = az
	ac = x
	K = y
	R = A
A:
	bm = bl
	bn = am
	bo = U
	bp = an
	ad = cc
	cd = z
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = m.G1
	if dd == 0 {
		goto C
	}
	bq = bm
	O = bo
	S = ad
D:
	aH = bq
	V = bn
	W = bp
	a0 = cd
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	L = a0
G:
	di = m.G1
	if di == 0 {
		goto H
	}
	ao = aH
I:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(l == 3) != 0 {
		goto J
	}
	o = ao
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	X = V
	Y = W
M:
	dp = m.G1
	if dp == 0 {
		goto N
	}
	by = o
	bz = X
	bA = Y
O:
	ds = m.G1
	if ds == 0 {
		goto P
	}
	bB = bz
Q:
	bC = by
	aI = bB
	bD = O
	bE = bA
R:
	du = m.G1
	if du == 0 {
		goto S
	}
T:
	bF = bC
	bG = aI
	bH = bD
	bI = bE
U:
	dv = m.G1
	if dv == 0 {
		goto V
	}
	bJ = bF
	aq = bG
	bK = bH
	bL = bI
	cf = S
	cg = ac
	ch = K
	ci = L
	cj = R
W:
	dw = m.G1
	if dw == 0 {
		goto X
	}
	bO = bJ
	ar = aq
	bP = bK
	bQ = bL
	ck = cf
	cl = cg
	cm = ch
	cn = ci
	co = cj
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	aJ = bO
	as = ar
	aK = bP
	aL = bQ
	a2 = ck
	a3 = cl
	a4 = cm
	a5 = cn
	a6 = co
aa:
	dE = m.G1
	if dE == 0 {
		goto ab
	}
	aM = c
ac:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(l == 4) != 0 {
		goto ad
	}
	aN = aM
ae:
	dJ = m.G1
	if dJ == 0 {
		goto af
	}
	P = aN
	bU = aJ
	Q = as
	bV = aK
	at = aL
	cp = a2
	ae = a3
	af = a4
	ag = a5
	ah = a6
ag:
	dK = m.G1
	if dK == 0 {
		goto ah
	}
	Z = bU
	H = bV
	T = cp
ai:
	dN = m.G1
	if Z != 0 {
		goto aj
	}
	bW = 1
ak:
	if bW != 0 {
		goto al
	}
	aP = Z
am:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(l == 6) != 0 {
		goto an
	}
	J = aP
ao:
	dV = m.G1
	if dV == 0 {
		goto ap
	}
	au = P
	aQ = at
aq:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(l == 7) != 0 {
		goto ar
	}
	bY = au
as:
	d2 = m.G1
	if d2 == 0 {
		goto at
	}
	aa = bY
	bZ = J
	av = Q
	b0 = H
	b1 = aQ
	cq = T
	cr = ae
	cs = af
	ct = ag
	cu = ah
au:
	d3 = m.G1
	if d3 == 0 {
		goto av
	}
	aS = bZ
	aw = b0
	aT = b1
aw:
	d5 = m.G1
	if d5 == 0 {
		goto ax
	}
	ax = aS
	ay = aT
	aU = j
	aV = k
ay:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 8) != 0 {
		goto az
	}
	b2 = ay
aA:
	eb = m.G1
	if eb == 0 {
		goto aB
	}
	b3 = ax
aC:
	aW = b3
c:
	ed = m.G1
	if ed == 0 {
		goto aD
	}
	b4 = av
	b5 = aw
aE:
	ee = m.G1
	if ee == 0 {
		goto aF
	}
	b7 = b5
aG:
	d = b7
a:
	ef = m.G1
	if ef == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 72
	cz = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ep = *(*int64)(unsafe.Add(a, uint32(e)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eq = *(*int64)(unsafe.Add(a, uint32(e)+32))
	er = *(*int64)(unsafe.Add(a, uint32(e)+40))
	es = *(*int64)(unsafe.Add(a, uint32(e)+48))
	et = *(*int64)(unsafe.Add(a, uint32(e)+56))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+68))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = cA
	aB = cH
	h = cB
	a7 = cC
	G = cD
	a8 = cE
	j = cF
	k = cG
	I = ep
	x = eq
	y = er
	z = et
	A = es
	goto e
b:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = w
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = v
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 72
	m.StepsLeft = b
	return 0
f:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	l = cO
	goto g
h:
	cQ = m.G0
	a9 = cQ - 160
	m.G0 = a9
	i = aB - 1
	f = 12
	n = a9
	goto i
j:
	switch i {
	case 0:
		bc = i
		aC = h
		bd = f
		goto o
	default:
		d = f
		goto a
	case 3:
		be = i
		aD = h
		bf = f
		goto q
	case 4:
		bi = i
		aF = h
		bj = f
		goto u
	case 5:
		bg = i
		aE = h
		bh = f
		goto s
	case 9:
		bJ = i
		aq = h
		bK = f
		bL = G
		cf = I
		cg = x
		ch = y
		ci = z
		cj = A
		goto W
	case 11:
		aJ = i
		as = h
		aK = f
		aL = G
		a2 = I
		a3 = x
		a4 = y
		a5 = z
		a6 = A
		goto aa
	case 12:
		bO = i
		ar = h
		bP = f
		bQ = G
		ck = I
		cl = x
		cm = y
		cn = z
		co = A
		goto Y
	case 15:
		P = c
		bU = i
		Q = h
		bV = f
		at = G
		cp = I
		ae = x
		af = y
		ag = z
		ah = A
		goto ag
	case 19:
		aa = c
		bZ = i
		av = h
		b0 = f
		b1 = G
		cq = I
		cr = x
		cs = y
		ct = z
		cu = A
		goto au
	case 39:
		b4 = h
		b5 = f
		goto aE
	case 42:
	}
	cS = *(*int32)(unsafe.Add(a, _consts[23]))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = cT
	aj = cS
	ak = 0
	goto k
l:
	m.StepsLeft = b - 1
	cV = m.T0[aj].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		p = c
		q = ai
		r = aj
		s = ak
		t = G
		u = j
		v = k
		B = I
		C = x
		D = y
		E = z
		F = A
		w = 0
		goto b
	}
	bb = cV
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	d = ak
	goto a
p:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cZ
	d = 0
	goto a
r:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aD))) = c1
	d = 0
	goto a
t:
	c3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c3
	d = 0
	goto a
v:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if !(c5 <= 0) {
		eu = *(*int64)(unsafe.Add(a, uint32(aF)))
		c6 = *(*int32)(unsafe.Add(a, _consts[24]))
		c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
		al = c7
		am = n + 16
		U = 0
		an = c6
		az = eu
		goto w
	}
	d = 0
	goto a
x:
	m.StepsLeft = b - 1
	c9 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, al, am)
	a = m.M
	b = m.StepsLeft
	bk = 1
	da = m.G1
	if da == bk {
		p = c
		q = al
		r = am
		s = U
		t = an
		u = j
		v = k
		B = az
		C = x
		D = y
		E = z
		F = A
		w = bk
		goto b
	}
	aG = c9
	goto y
z:
	if aG != 0 {
		goto aI
	}
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	b9 = b8 + az - 1
	ev = base.I64_rem_s(b9, b8)
	ca = b9 - ev
	aX = *(*int64)(unsafe.Add(a, uint32(n)+64))
	if ca <= aX {
		d = U
		goto a
	}
	aA = int64(*(*int32)(unsafe.Add(a, uint32(n)+72)))
	ew = base.I64_rem_s(aX, aA)
	aY = ew ^ -1 + aX + aA
	cb = ca - 1
	aZ = cb + aA
	dc = base.B2i32(aZ <= aY)
	if aZ <= aY {
		d = U
		goto a
	}
	bl = dc
	cc = aY
	ac = aA
	K = cb
	R = aZ
	goto A
aI:
	d = 1802
	goto a
C:
	de = base.B2i32(ad < K)
	if ad < K {
		goto aJ
	}
	ce = K
aK:
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bq = de
	O = df
	S = ce
	goto D
aJ:
	ce = ad
	goto aK
F:
	m.StepsLeft = b - 1
	ex = Fn9669(m, O, S, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		p = c
		q = aH
		r = V
		s = O
		t = W
		u = j
		v = k
		B = S
		C = ac
		D = K
		E = a0
		F = R
		w = 2
		goto b
	}
	L = ex
	goto G
H:
	dj = base.B2i32(L < 0)
	if L < 0 {
		by = dj
		bz = V
		bA = W
		goto O
	}
	dk = *(*int32)(unsafe.Add(a, _consts[25]))
	ao = dk
	goto I
J:
	br = 1
	m.StepsLeft = b - 1
	dm = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, O, 17012021, br)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == br {
		p = c
		q = ao
		r = V
		s = O
		t = W
		u = j
		v = k
		B = S
		C = ac
		D = K
		E = L
		F = R
		w = 3
		goto b
	}
	o = dm
	goto K
L:
	ap = *(*int32)(unsafe.Add(a, _consts[26]))
	bs = 0
	bt = base.B2i32(bs <= o)
	if bt == bs {
		goto aL
	}
	bv = bt
aM:
	X = ap
	Y = bv
	goto M
aL:
	bu = base.B2i32(ap == 27)
	if ap == 27 {
		aH = o
		V = ap
		W = bu
		a0 = L
		goto E
	}
	bv = bu
	goto aM
N:
	bw = base.B2i32(o < 0)
	if o < 0 {
		bC = o
		aI = X
		bD = bw
		bE = Y
		goto R
	}
	dq = base.B2i32(o != 1)
	if o != 1 {
		bF = dq
		bG = X
		bH = bw
		bI = Y
		goto U
	}
	bx = 0
	a1 = S + ac
	dr = base.B2i32(R <= a1)
	if R <= a1 {
		d = bx
		goto a
	}
	bm = dr
	bn = X
	bo = bx
	bp = Y
	ad = a1
	cd = L
	goto B
P:
	dt = *(*int32)(unsafe.Add(a, _consts[26]))
	bB = dt
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aI
	goto T
V:
	d = 778
	goto a
X:
	bM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bM < 0 {
		goto aN
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	if bM == 0 {
		goto aO
	}
	dz = bN | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(dz)
	d = 0
	goto a
aN:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = int32(uint32(dx)>>2) & 1
	d = 0
	goto a
aO:
	dy = bN & 65531
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(dy)
	d = 0
	goto a
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bR < 0 {
		goto aP
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	if bR == 0 {
		goto aQ
	}
	dD = bS | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(dD)
	d = 0
	goto a
aP:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = int32(uint32(dB)>>4) & 1
	d = 0
	goto a
aQ:
	dC = bS & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(dC)
	d = 0
	goto a
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dF)+16))
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	aM = bT
	goto ac
ad:
	m.StepsLeft = b - 1
	dH = Fn1682(m, 16819443, n)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		p = aM
		q = aJ
		r = as
		s = aK
		t = aL
		u = j
		v = k
		B = a2
		C = a3
		D = a4
		E = a5
		F = a6
		w = 4
		goto b
	}
	aN = dH
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(as))) = aN
	d = 0
	goto a
ah:
	dL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ey = int64(*(*int32)(unsafe.Add(a, uint32(dL)+8)))
	dM = *(*int32)(unsafe.Add(a, _consts[27]))
	Z = dM
	H = 0
	T = ey
	goto ai
aj:
	bW = dN
	goto ak
al:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(l == 5) != 0 {
		goto aR
	}
	aO = Z
aS:
	dR = m.G1
	if aO != 0 {
		goto aT
	}
	bX = 1
aU:
	if bX == 0 {
		d = H
		goto a
	}
	aP = aO
	goto am
aR:
	m.StepsLeft = b - 1
	dP = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		p = P
		q = Z
		r = Q
		s = H
		t = at
		u = j
		v = k
		B = T
		C = ae
		D = af
		E = ag
		F = ah
		w = 5
		goto b
	}
	aO = dP
	goto aS
aT:
	bX = dR
	goto aU
an:
	m.StepsLeft = b - 1
	dT = Fn1662(m, T)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		p = P
		q = aP
		r = Q
		s = H
		t = at
		u = j
		v = k
		B = T
		C = ae
		D = af
		E = ag
		F = ah
		w = 6
		goto b
	}
	J = dT
	goto ao
ap:
	dW = base.B2i32(J == 0)
	if J == 0 {
		d = H
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	au = dY
	aQ = dW
	goto aq
ar:
	m.StepsLeft = b - 1
	d0 = Fn1688(m, au, J)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		p = au
		q = J
		r = Q
		s = H
		t = aQ
		u = j
		v = k
		B = T
		C = ae
		D = af
		E = ag
		F = ah
		w = 7
		goto b
	}
	bY = d0
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(Q))) = J
	d = H
	goto a
av:
	aR = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aS = aR
	aw = aR
	aT = base.B2i32(d4 == aR)
	goto aw
ax:
	if aT != 0 {
		aW = aS
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	d7 = *(*int32)(unsafe.Add(a, _consts[28]))
	ax = 1
	ay = d6
	aU = n + 16
	aV = d7
	goto ay
az:
	m.StepsLeft = b - 1
	d9 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ay, aU)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		p = aa
		q = ax
		r = av
		s = aw
		t = ay
		u = aU
		v = aV
		B = cq
		C = cr
		D = cs
		E = ct
		F = cu
		w = 8
		goto b
	}
	b2 = d9
	goto aA
aB:
	if b2 != 0 {
		aW = ax
		goto c
	}
	ez = *(*int64)(unsafe.Add(a, uint32(n)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eA = *(*int64)(unsafe.Add(a, uint32(ec)+8))
	b3 = base.B2i32(ez != eA)
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(av))) = aW
	d = aw
	goto a
aF:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6
	b7 = b6
	goto aG
aH:
	m.G0 = n + 160
	m.StepsLeft = b
	return d
}
func Fn2097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b8, b9, ca, cb, cc, j, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, b, e, J, d, K, h, bk, bl, aF, ad, L, G int32
	var aG, cq, cr, cs, ct, cu, cv, cw, q, cx, cy, bm, cz, ae, f, cA int32
	var aH, cB, bn, Q, bo, af, bp, cC, bq, aI, cD, cE, ag, p, r, g int32
	var cF, R, br, cG, bs, bt, aJ, ah, cH, bu, cI, cJ, aK, cK, aL, N int32
	var cL, bv, cM, bw, S, T, cN, bx, cO, cP, by, cQ, aM, cR, aN, cS int32
	var cT, cU, bz, U, aO, aP, cV, bA, bB, bC, bD, cW, cX, V, H, cY int32
	var cZ, I, c0, c1, W, bE, ai, c2, bF, bG, c3, bH, bI, bJ, bK, c4 int32
	var aQ, l, n, o, i, O, c5, bL, c6, c7, c8, aj, c9, da, db, X int32
	var dc, Y, dd, aR, bM, ak, aS, de, df, dg, bN, bO, dh, aT, bP, al int32
	var P, Z, di, am, dj, dk, aU, aV, dl, bQ, an, aW, dm, dn, do, ao int32
	var dp, dq, dr, bR, bS, bT, bU, bV, aX, ds, aY, bW, dt, bX, aa, bY int32
	var ap, du, dv, aq, bZ, b0, b1, dw, ab, aZ, ar, as, b2, dx, dy, b3 int32
	var dz, dA, b4, dB, at, dC, a0, dD, b5, b6, a1, dE, dF, au, a2, a3 int32
	var a4, a5, dG, dH, dI, a6, b7, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, dJ, av, aw, ax, ac, ay, az, aA, aB, aC, aD, aE, dK, bi int32
	var bj, dL, dM, t, dN, u, v, w, x, y, z, A, B, C, D, E int32
	var F, dO, dP, dQ, dR, dS, dT, k, dU, dV, dW int32
	s = 0
	b8 = m.G1
	if b8 == 2 {
		goto j
	}
	b = l0
	e = l1
	J = l2
	d = l3
	K = l4
	h = l5
	bk = s
	bl = s
	aF = s
	ad = s
	L = s
	G = s
	aG = s
k:
	cq = m.G1
	if cq == 2 {
		goto l
	}
	q = s
m:
	cx = m.G1
	if cx == 0 {
		goto n
	}
	ae = bk
	f = bl
o:
	cA = m.G1
	if cA == 0 {
		goto p
	}
	ag = K
	p = ae
	r = aF
	g = aG
q:
	cF = m.G1
	if cF == 0 {
		goto r
	}
	aJ = ag
	ah = ad
s:
	cH = m.G1
	bu = 0
	if base.B2i32(cH == bu)|base.B2i32(q == bu) != 0 {
		goto t
	}
	aK = aJ
u:
	cK = m.G1
	if cK == 0 {
		U = aK
		aO = p
		aP = ah
		goto e
	}
	aL = aK
	N = ah
f:
	cL = m.G1
	if cL == 0 {
		goto v
	}
	S = aL
	T = p
w:
	cN = m.G1
	if S != 0 {
		goto x
	}
	bx = 1
y:
	if bx != 0 {
		goto z
	}
	aN = S
A:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(q == 2) != 0 {
		goto B
	}
	bz = aN
C:
	U = bz
	aO = T
	aP = N
e:
	cV = m.G1
	if U != 0 {
		goto D
	}
	bA = 1
E:
	if bA == 0 {
		t = U
		goto b
	}
	bB = U
	bC = aO
	bD = aP
F:
	cW = m.G1
	if cW == 0 {
		goto G
	}
	aQ = bB
	l = bC
	n = r
	o = bD
	i = L
	O = G
H:
	c5 = m.G1
	if c5 == 0 {
		goto I
	}
	aj = aQ
J:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(q == 3) != 0 {
		goto K
	}
	X = aj
L:
	dc = m.G1
	if dc != 0 {
		goto M
	}
	Y = base.B2i32(X == 0)
N:
	dd = m.G1
	if dd == 0 {
		goto O
	}
	ak = X
	aS = l
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(q == 4) != 0 {
		goto Q
	}
R:
	dg = m.G1
	if dg == 0 {
		t = ak
		goto b
	}
	bN = ak
	bO = aS
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	bP = bN
U:
	al = bP
	P = bO
	Z = Y
c:
	di = m.G1
	if di != 0 {
		goto V
	}
	am = base.B2i32(i+g <= P)
W:
	dj = m.G1
	if dj == 0 {
		goto X
	}
	an = am
	aW = P
Y:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(q == 5) != 0 {
		goto Z
	}
	ao = an
aa:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
	bT = ao
	bU = aW
ac:
	bV = bT
	aX = bU
ad:
	ds = m.G1
	if ds == 0 {
		goto ae
	}
	bX = bV
af:
	aa = bX
	bY = aX
	ap = Z
ag:
	du = m.G1
	if du == 0 {
		goto ah
	}
	au = e
	a2 = d
	a3 = aa
	a4 = h
	a5 = bY
ai:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(q == 6) != 0 {
		goto aj
	}
ak:
	dI = m.G1
	if dI == 0 {
		goto al
	}
	b7 = a3
am:
	a7 = b
	a8 = au
	a9 = a2
	ba = b7
	bb = a4
	bc = a5
	bd = n
	be = o
	bf = i
	bg = ap
	bh = g
g:
	dJ = m.G1
	if dJ == 0 {
		goto an
	}
	av = a7
	aw = a8
	ax = a9
	ac = ba
	ay = bb
	az = bc
	aA = bd
	aB = be
	aC = bf
	aD = bg
	aE = bh
d:
	dK = m.G1
	if dK == 0 {
		goto ao
	}
	bi = av
	bj = ac
ap:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(q == 7) != 0 {
		goto aq
	}
ar:
	t = bj
b:
	dN = m.G1
	if dN == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 52
	cc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(j)+40))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+44))
	co = *(*int32)(unsafe.Add(a, uint32(j)+48))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = cd
	e = cp
	J = ce
	d = cf
	K = cg
	h = ch
	bk = ci
	bl = cj
	aF = ck
	ad = cl
	L = cm
	G = cn
	aG = co
	goto k
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = F
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = E
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 52
	m.StepsLeft = c
	return 0
l:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	q = cw
	goto m
n:
	cy = m.G0
	bm = cy - 32
	m.G0 = bm
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ae = cz
	f = bm
	goto o
p:
	if ae == 0 {
		goto at
	}
	bn = aG
au:
	if K == 0 {
		goto av
	}
	if d == 0 {
		Q = K
		goto h
	}
	base.MemoryCopy(m, K, J, d)
	Q = K
h:
	bo = 16711935
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.I32_rotr(h, int32(24))&bo | base.I32_rotr(h&bo, int32(8))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	bp = 1
	cC = af + bp
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(af<<2+b)+36)) = Q
	bq = af<<(uint(bp)%32) + b
	*(*uint16)(unsafe.Add(a, uint32(bq)+28)) = uint16(e)
	a7 = bq
	a8 = e
	a9 = d
	ba = Q
	bb = af
	bc = ae
	bd = aF
	be = ad
	bf = L
	bg = G
	bh = bn
	goto g
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+28)))
	ag = base.B2i32(cE&4 == 0)
	p = cD
	r = aI
	g = aH
	goto q
at:
	aH = d + 2
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aH <= cB {
		goto aw
	}
	bn = aH
	goto au
av:
	Q = J
	goto h
r:
	if ag != 0 {
		aL = ag
		N = ad
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)+24))
	br = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cG = base.B2i32(uint32(br) < uint32(R))
	if uint32(br) < uint32(R) {
		aL = cG
		N = R
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)+104))
	bt = base.B2i32(bs == 0)
	if bs == 0 {
		bB = bt
		bC = p
		bD = R
		goto F
	}
	aJ = bt
	ah = R
	goto s
t:
	m.StepsLeft = c - 1
	cI = Fn1746(m, r)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		u = b
		v = e
		w = d
		x = aJ
		y = h
		z = p
		A = r
		B = ah
		C = L
		D = G
		E = g
		F = 0
		goto a
	}
	aK = cI
	goto u
v:
	bv = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if bv != 0 {
		t = bv
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(p)+156))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+168))
	S = base.B2i32(uint32(cM) <= uint32(bw))
	T = bw
	goto w
x:
	bx = cN
	goto y
z:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(q == 1) != 0 {
		goto ax
	}
	aM = S
ay:
	cR = m.G1
	if cR == 0 {
		U = aM
		aO = T
		aP = N
		goto e
	}
	aN = aM
	goto A
ax:
	m.StepsLeft = c - 1
	cP = Fn1747(m, r)
	a = m.M
	c = m.StepsLeft
	by = 1
	cQ = m.G1
	if cQ == by {
		u = b
		v = e
		w = d
		x = S
		y = h
		z = T
		A = r
		B = N
		C = L
		D = G
		E = g
		F = by
		goto a
	}
	aM = cP
	goto ay
B:
	m.StepsLeft = c - 1
	cT = Fn1748(m, r)
	a = m.M
	c = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		u = b
		v = e
		w = d
		x = aN
		y = h
		z = T
		A = r
		B = N
		C = L
		D = G
		E = g
		F = 2
		goto a
	}
	bz = cT
	goto C
D:
	bA = cV
	goto E
G:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	H = cX + V
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+6)))
	I = cY<<8 | cZ
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	W = c0 + c1<<1
	if uint32(I) < uint32(W) {
		goto az
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(c3)+40))
	bI = base.B2i32(bH < I)
	if bH < I {
		av = b
		aw = e
		ax = d
		ac = 76009
		ay = h
		az = I
		aA = H
		aB = V
		aC = W
		aD = bI
		aE = g
		goto d
	}
	bJ = I
	bK = bI
aA:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	aQ = c4
	l = bJ
	n = H
	o = V
	i = W
	O = bK
	goto H
az:
	bE = 76006
	if I != 0 {
		av = b
		aw = e
		ax = d
		ac = bE
		ay = h
		az = I
		aA = H
		aB = V
		aC = W
		aD = G
		aE = g
		goto d
	}
	ai = 65536
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bF = *(*int32)(unsafe.Add(a, uint32(c2)+40))
	bG = base.B2i32(bF == ai)
	if bF == ai {
		bJ = ai
		bK = bG
		goto aA
	}
	av = b
	aw = e
	ax = d
	ac = bE
	ay = h
	az = ai
	aA = H
	aB = V
	aC = W
	aD = bG
	aE = g
	goto d
I:
	if aQ == 0 {
		goto aB
	}
	c8 = base.B2i32(uint32(l) < uint32(i+2))
	if uint32(l) < uint32(i+2) {
		al = c8
		P = l
		Z = O
		goto c
	}
aC:
	aj = f + 28
	goto J
aB:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	c6 = base.B2i32(bL == 0)
	if bL == 0 {
		al = c6
		P = l
		Z = O
		goto c
	}
	c7 = base.B2i32(uint32(i+2) <= uint32(l))
	if uint32(i+2) <= uint32(l) {
		goto aC
	}
	al = c7
	P = l
	Z = O
	goto c
K:
	m.StepsLeft = c - 1
	da = Fn2094(m, b, d, aj)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		u = b
		v = e
		w = d
		x = aj
		y = h
		z = l
		A = n
		B = o
		C = i
		D = O
		E = g
		F = 3
		goto a
	}
	X = da
	goto L
M:
	Y = O
	goto N
O:
	if Y != 0 {
		bN = X
		bO = l
		goto S
	}
	aR = X - o
	bM = base.B2i32(i < aR)
	if i < aR {
		aa = aR
		bY = bM
		ap = Y
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 76026
	*(*int32)(unsafe.Add(a, uint32(f))) = 16837834
	ak = 11
	aS = bM
	goto P
Q:
	m.StepsLeft = c - 1
	Fn1651(m, 11, 16912267, f)
	a = m.M
	c = m.StepsLeft
	df = m.G1
	if df == 1 {
		u = b
		v = e
		w = d
		x = ak
		y = h
		z = aS
		A = n
		B = o
		C = i
		D = Y
		E = g
		F = 4
		goto a
	}
	goto R
T:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aT != 0 {
		t = aT
		goto b
	}
	bP = aT
	goto U
V:
	am = al
	goto W
X:
	if am != 0 {
		bV = am
		aX = P
		goto ad
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = dk - g
	aV = 4
	dl = base.B2i32(aU < aV)
	if aU < aV {
		goto aD
	}
	bQ = aV
aE:
	an = bQ
	aW = dl
	goto Y
aD:
	bQ = aU
	goto aE
Z:
	m.StepsLeft = c - 1
	dn = Fn2095(m, b, an)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		u = b
		v = e
		w = d
		x = an
		y = h
		z = aW
		A = n
		B = o
		C = i
		D = Z
		E = g
		F = 5
		goto a
	}
	ao = dn
	goto aa
ab:
	if ao != 0 {
		t = ao
		goto b
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	bR = 1
	bS = (dq | dr<<8 - bR) & 65535
	bT = bS
	bU = bS + bR
	goto ac
ae:
	aY = aX - d
	bW = 8
	dt = aY<<(uint(bW)%32) | int32(uint32(aY&65280)>>(uint(bW)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+5)) = uint16(dt)
	bX = aY
	goto af
ah:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dv - g&65535
	aq = aa + o
	bZ = d - 4
	if bZ != 0 {
		goto aF
	}
aG:
	b1 = 16711935
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.I32_rotr(h, int32(24))&b1 | base.I32_rotr(h&b1, int32(8))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ab = dw + e<<1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if aZ <= e {
		as = aZ
		goto i
	}
	ar = (aZ - e) << 1
	if ar == 0 {
		as = ar
		goto i
	}
	base.MemoryCopy(m, ab+2, ab, ar)
	as = ar
i:
	b2 = 8
	dx = aa<<(uint(b2)%32) | int32(uint32(aa&65280)>>(uint(b2)%32))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(dx)
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	b3 = 1
	dz = dy + b3
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	b4 = o + dA
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+4)))
	at = dB + b3
	*(*uint8)(unsafe.Add(a, uint32(b4)+4)) = uint8(at)
	if at&255 != at {
		goto aH
	}
	b6 = e
	a1 = at
aI:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+17)))
	if dF == 0 {
		a7 = b
		a8 = b6
		a9 = as
		ba = a1
		bb = ab
		bc = aq
		bd = n
		be = o
		bf = i
		bg = ap
		bh = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	au = f + 28
	a2 = as
	a3 = a1
	a4 = ab
	a5 = aq
	goto ai
aF:
	b0 = 4
	base.MemoryCopy(m, aq+b0, J+b0, bZ)
	goto aG
aH:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	a0 = o + dC
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+3)))
	b5 = dD + 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+3)) = uint8(b5)
	b6 = b5
	a1 = a0
	goto aI
aj:
	m.StepsLeft = c - 1
	Fn2011(m, b, b, J, au)
	a = m.M
	c = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		u = b
		v = au
		w = a2
		x = a3
		y = a4
		z = a5
		A = n
		B = o
		C = i
		D = ap
		E = g
		F = 6
		goto a
	}
	goto ak
al:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if a6 != 0 {
		t = a6
		goto b
	}
	b7 = a6
	goto am
an:
	t = 0
	goto b
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16837834
	bi = f + 16
	bj = 11
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn1651(m, 11, 16912267, bi)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		u = bi
		v = aw
		w = ax
		x = bj
		y = ay
		z = az
		A = aA
		B = aB
		C = aC
		D = aD
		E = aE
		F = 7
		goto a
	}
	goto ar
as:
	m.G0 = f + 32
	m.StepsLeft = c
	return t
}
func Fn2183(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, eM, eN, eO, eP, eQ, k, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var E, ci, a5, aE, a6, a7, cj, a8, a9, e0, e1, e2, e3, e4, e5, e6 int32
	var r, e7, e8, ck, e9, aF, d, fa, fb, cl, fc, cm, aG, ba, bb, fd int32
	var cn, bc, fe, ff, fg, fh, fi, N, fj, fk, fl, fm, fn, fo, F, l int32
	var bd, aH, co, cp, fp, fq, fr, fs, ft, fu, fv, be, fw, fx, cq, ah int32
	var h, fy, cr, fz, cs, fA, fB, bf, fC, ct, cu, fD, bg, fE, fF, cv int32
	var cw, bh, bi, fG, cx, fH, fI, fJ, fK, fL, fM, fN, fO, cy, cz, cA int32
	var fP, fQ, fR, fS, fT, fU, O, fV, fW, fX, fY, fZ, b, cB, cC, f0 int32
	var cD, cE, e, bj, i, G, f1, cF, f2, aI, cG, t, ai, f3, bk, f4 int32
	var aJ, aK, f5, cH, cI, bl, bm, bn, bo, P, aj, cJ, cK, f6, cL, cM int32
	var bp, f7, f8, f9, cN, cO, cP, H, ga, cQ, gb, cR, gc, cS, gd, ge int32
	var gf, gg, bq, br, ak, gh, bs, gi, bt, bu, cT, Q, gj, cU, cV, R int32
	var bv, S, cW, T, gk, gl, bw, gm, cX, cY, bx, aL, aM, aN, aO, aP int32
	var al, am, aQ, aR, g, f, n, gn, cZ, gp, c0, c1, gq, gr, gs, gt int32
	var gu, aS, gv, gw, gx, gy, I, by, U, bz, gz, gA, gB, gC, gD, gE int32
	var gF, gG, c2, gH, gI, c3, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, aT int32
	var gS, gT, gU, c4, gV, gW, gX, c5, gY, c6, gZ, c7, c8, c9, bA, g0 int32
	var aU, g1, da, db, dc, V, J, dd, de, g2, df, an, K, g3, bB, ao int32
	var ap, g4, dg, g5, dh, g6, g7, g8, g9, ha, bC, hb, hc, hd, W, bD int32
	var bE, he, hf, hg, hh, hi, hj, hk, hl, di, dj, hm, hn, dk, ho, hp int32
	var hq, hr, hs, ht, hu, hv, bF, hw, hx, hy, hz, hA, hB, dl, hC, dm int32
	var hD, dn, do, dp, dq, hE, dr, hF, aq, bG, s, hG, hH, ds, dt, ar int32
	var bH, as, hI, at, hJ, du, hK, dv, hL, hM, hN, hO, hP, bI, hQ, hR int32
	var hS, X, bJ, bK, hT, hU, hV, hW, hX, hY, hZ, h0, dw, dx, h1, h2 int32
	var dy, h3, h4, h5, h6, h7, h8, h9, ia, bL, ib, ic, id, ie, ig, ih int32
	var ii, dz, ij, dA, aV, bM, bN, ik, dB, dC, aW, Y, il, aX, im, au int32
	var in, dD, io, ip, iq, ir, is, bO, it, iu, iv, Z, bP, bQ, iw, ix int32
	var iy, iz, iA, iB, iC, iD, dE, dF, iE, iF, dG, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, bR, iO, iP, iQ, iR, iS, dH, iT, iU, dI, dJ, dK, iV int32
	var aY, dL, dM, dN, dO, aZ, a0, a1, iW, av, iX, dP, iY, dQ, iZ, i0 int32
	var i1, i2, i3, bS, i4, i5, i6, aa, bT, bU, i7, i8, i9, ja, jb, jc int32
	var jd, je, dR, dS, jf, jg, dT, jh, ji, jj, jk, jl, jm, jn, jo, bV int32
	var jp, jq, jr, js, jt, ju, dU, jv, dV, jw, dW, dX, dY, a2, jx, aw int32
	var jy, dZ, jz, bW, jA, jB, jC, jD, jE, bX, jF, jG, jH, ab, bY, bZ int32
	var jI, jJ, jK, jL, jM, jN, jO, jP, d0, d1, jQ, jR, d2, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, b0, j0, j1, j2, j3, j4, j5, d3, j6, d4, j7 int32
	var d5, d6, d7, d8, j8, j9, d9, ea, eb, ec, a3, ed, b1, ka, b2, b3 int32
	var b4, kb, b5, kc, kd, ke, kf, kg, ac, kh, ki, kj, kk, kl, km, L int32
	var o, b6, a4, ee, ef, kn, ko, kp, kq, kr, ks, kt, b7, ku, kv, eg int32
	var ax, j, kw, eh, kx, ei, ky, kz, b8, kA, ej, ek, kB, b9, kC, kD int32
	var el, em, ca, cb, kE, en, kF, kG, kH, kI, kJ, kK, kL, kM, eo, ep int32
	var eq, kN, kO, kP, kQ, kR, kS, ad, kT, kU, kV, kW, kX, u, v, w int32
	var x, y, z, A, B, C, kY, kZ, k0, k1, k2, k3, p, k4, k5, k6 int32
	var k7, cc, er, cd, k8, k9, la, es, ce, ay, et, eu, lb, ev, az, lc int64
	var ld, ew, ex, cf, aA, ey, le, ae, ez, aB, cg, eA, lf, af, eB, ch int64
	var eC, eD, lg, ag, eE, eF, eG, lh, aC, eH, eI, li, aD, eJ, lj, eK int64
	var lk, ll, lm, eL, D int64
	q = 0
	eM = m.G1
	if eM == 2 {
		goto B
	}
	E = l0
	ci = q
	a5 = q
	aE = q
	a6 = q
	a7 = q
	cj = q
	a8 = q
	a9 = q
	cc = 0
C:
	e0 = m.G1
	if e0 == 2 {
		goto D
	}
	r = q
E:
	e7 = m.G1
	if e7 == 0 {
		goto F
	}
	aF = ci
	d = cj
G:
	fa = m.G1
	if fa == 0 {
		goto H
	}
	aG = E
	ba = aF
	bb = a5
	cd = cc
I:
	fd = m.G1
	cn = 0
	if base.B2i32(fd == cn)|base.B2i32(r == cn) != 0 {
		goto J
	}
K:
	fZ = m.G1
	if fZ == 0 {
		goto c
	}
	b = aG
	cB = ba
	cC = bb
	ce = cd
L:
	f0 = m.G1
	if f0 == 0 {
		goto M
	}
	e = cB
	bj = cC
	i = a6
	G = a9
N:
	f1 = m.G1
	if f1 == 0 {
		goto O
	}
	al = e
	am = bj
	aQ = aE
	aR = i
	g = a7
	f = a8
	n = G
	az = ce
P:
	gn = m.G1
	if al != 0 {
		goto Q
	}
	cZ = 1
R:
	if cZ != 0 {
		goto S
	}
T:
	gX = m.G1
	if gX == 0 {
		goto U
	}
	c7 = al
	c8 = aR
	ex = az
V:
	c9 = c7
	bA = c8
	cf = ex
W:
	g0 = m.G1
	if g0 != 0 {
		goto X
	}
	aU = base.B2i32(g == 0)
Y:
	g1 = m.G1
	if g1 == 0 {
		goto Z
	}
	db = aU
	dc = am
	V = aQ
aa:
	J = db
	dd = dc
	de = bA
	aA = cf
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g2 = m.G1
	if g2 == 0 {
		goto ac
	}
	an = dd
	K = de
ad:
	g3 = m.G1
	if g3 == 0 {
		goto ae
	}
	ao = J
	ap = an
	ae = aA
af:
	g4 = m.G1
	if ao != 0 {
		goto ag
	}
	dg = 1
ah:
	if dg != 0 {
		goto ai
	}
aj:
	hB = m.G1
	if hB == 0 {
		goto ak
	}
	dn = ao
	do = K
al:
	dp = dn
	dq = do
am:
	hE = m.G1
	if hE == 0 {
		goto an
	}
	aq = dp
	bG = ap
	s = dq
	aB = ae
f:
	hG = m.G1
	if hG == 0 {
		goto ao
	}
	dt = bG
ap:
	ar = aq
	bH = dt
	as = s
	cg = aB
g:
	hI = m.G1
	if hI == 0 {
		goto aq
	}
	at = bH
	af = cg
ar:
	hJ = m.G1
	if at != 0 {
		goto as
	}
	du = 1
at:
	if du != 0 {
		goto au
	}
av:
	ih = m.G1
	if ih == 0 {
		goto aw
	}
	dA = at
ax:
	aV = ar
	bM = dA
	bN = as
	ch = af
h:
	ik = m.G1
	if ik != 0 {
		goto ay
	}
	dB = aV
az:
	dC = aV
	aW = dB
	Y = bN
	eC = ch
aA:
	il = m.G1
	if il == 0 {
		goto aB
	}
	aX = dC
	ag = eC
aC:
	im = m.G1
	if im == 0 {
		goto aD
	}
	au = aX
aE:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(r == 4) != 0 {
		goto aF
	}
aG:
	iS = m.G1
	if iS == 0 {
		dK = au
		goto aH
	}
	dH = au
aI:
	iT = m.G1
	if iT == 0 {
		goto aJ
	}
	dJ = dH
aK:
	dK = dJ
aH:
	iV = m.G1
	if iV == 0 {
		goto aL
	}
	dM = dK
	dN = aW
aM:
	dO = dM
	aZ = dN
	a0 = V
	a1 = Y
	eF = ag
aN:
	iW = m.G1
	if iW == 0 {
		goto aO
	}
	av = dO
	aC = eF
aP:
	iX = m.G1
	if av != 0 {
		goto aQ
	}
	dP = 1
aR:
	if dP != 0 {
		goto aS
	}
aT:
	ju = m.G1
	if ju == 0 {
		goto aU
	}
	dW = av
	dX = aZ
aV:
	dY = dW
	a2 = dX
aW:
	jx = m.G1
	if jx == 0 {
		goto aX
	}
	aw = dY
	aD = aC
aY:
	jy = m.G1
	if aw != 0 {
		goto aZ
	}
	dZ = 1
a0:
	if dZ != 0 {
		goto a1
	}
a2:
	j5 = m.G1
	if j5 == 0 {
		goto a3
	}
	d5 = aw
	d6 = a2
a4:
	d7 = d5
	d8 = d6
a5:
	j8 = m.G1
	if j8 == 0 {
		goto a6
	}
	d9 = d7
	ea = d8
	eb = a0
	ec = a1
	a3 = g
	ed = f
	b1 = n
	eK = aD
a7:
	ka = m.G1
	if ka == 0 {
		goto a8
	}
	b2 = b
	b3 = d9
	b4 = ea
a9:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(r == 7) != 0 {
		goto ba
	}
c:
	kX = m.G1
	if kX == 0 {
		goto bb
	}
bc:
	m.StepsLeft = c
	return
B:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 44
	eQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(k)))
	eS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	k7 = *(*int64)(unsafe.Add(a, uint32(k)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(k)+24))
	eW = *(*int32)(unsafe.Add(a, uint32(k)+28))
	eX = *(*int32)(unsafe.Add(a, uint32(k)+32))
	eY = *(*int32)(unsafe.Add(a, uint32(k)+36))
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+40))
	E = eR
	ci = eS
	a5 = eT
	aE = eZ
	a6 = eU
	a7 = eV
	cj = eW
	a8 = eX
	a9 = eY
	cc = k7
	goto C
a:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = C
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = x
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 44
	m.StepsLeft = c
	return
D:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	r = e6
	goto E
F:
	e8 = m.G0
	ck = e8 - 32
	m.G0 = ck
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+24)))
	aF = base.B2i32(e9 != 11)
	d = ck
	goto G
H:
	if aF != 0 {
		b = E
		cB = aF
		cC = a5
		ce = cc
		goto L
	}
	fb = *(*int32)(unsafe.Add(a, uint32(E)+28))
	cl = fb * 24
	fc = *(*int32)(unsafe.Add(a, uint32(E)+36))
	cm = cl + fc - 8
	er = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(d))) = er
	aG = E + 48
	ba = cm
	bb = cl
	cd = er
	goto I
J:
	bc = 0
	fe = m.G1
	if fe == 2 {
		goto bd
	}
	F = 30
	l = aG
	bd = 16912394
	aH = d
	co = bc
	cp = bc
be:
	fp = m.G1
	if fp == 2 {
		goto bf
	}
	be = bc
bg:
	fw = m.G1
	if fw == 0 {
		goto bh
	}
	ah = co
	h = cp
bi:
	fy = m.G1
	if ah != 0 {
		goto bj
	}
	cr = 1
bk:
	if cr != 0 {
		goto bl
	}
	cu = ah
bm:
	fD = m.G1
	if fD == 0 {
		goto bn
	}
	bg = cu
bo:
	fE = m.G1
	if fE == 0 {
		goto bp
	}
	bh = F
	bi = bg
bq:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(be == 1) != 0 {
		goto br
	}
bs:
	fI = m.G1
	if fI == 0 {
		goto bt
	}
i:
	fL = m.G1
	if fL == 0 {
		goto bu
	}
j:
	fO = m.G1
	if fO == 0 {
		goto bv
	}
k:
	fY = m.G1
	if fY == 1 {
		u = aG
		v = ba
		w = bb
		x = aE
		y = a6
		z = a7
		A = a8
		B = a9
		D = cd
		C = 0
		goto a
	}
	goto K
bd:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 24
	fi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(N)))
	fk = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(N)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(N)+4))
	F = fj
	l = fo
	bd = fk
	aH = fl
	co = fm
	cp = fn
	goto be
l:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cA
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = h
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 24
	goto k
bf:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	be = fv
	goto bg
bh:
	fx = m.G0
	cq = fx - 32
	m.G0 = cq
	k8 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	k9 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	ah = base.B2i32(uint64(k9+base.I64_extend_i32_s(F)) < uint64(k8))
	h = cq
	goto bi
bj:
	cr = fy
	goto bk
bl:
	fz = m.G1
	cs = 0
	if base.B2i32(fz == cs)|base.B2i32(be == cs) != 0 {
		goto bw
	}
	bf = ah
bx:
	fC = m.G1
	if bf != 0 {
		goto by
	}
	ct = 1
bz:
	if ct == 0 {
		goto j
	}
	cu = bf
	goto bm
bw:
	m.StepsLeft = c - 1
	fA = Fn2203(m, l, F)
	a = m.M
	c = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		cy = F
		cz = ah
		cA = 0
		goto l
	}
	bf = fA
	goto bx
by:
	ct = fC
	goto bz
bn:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aH
	bg = base.B2i32(F <= 0)
	goto bo
bp:
	if bg != 0 {
		goto i
	}
	la = *(*int64)(unsafe.Add(a, uint32(l)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cv
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(cv)
	cw = fF + base.I32_wrap_i64(la)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cw
	bh = cw
	bi = h + 8
	goto bq
br:
	m.StepsLeft = c - 1
	Fn1666(m, bi, bd, aH)
	a = m.M
	c = m.StepsLeft
	cx = 1
	fH = m.G1
	if fH == cx {
		cy = bh
		cz = bi
		cA = cx
		goto l
	}
	goto bs
bt:
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(fJ+bh))) = uint8(fK)
	goto i
bu:
	fM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	es = *(*int64)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = c - 1
	fN = Fn9825(m, fM+base.I32_wrap_i64(es))
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = es + base.I64_extend_i32_s(fN)
	goto j
bv:
	m.G0 = h + 32
	goto k
M:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	e = cD
	bj = base.B2i32(uint32(cD) < uint32(cE))
	i = b + 176
	G = cE
	goto N
O:
	if bj == 0 {
		goto bA
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	cG = aI + e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	ai = int32(uint32(t) >> 4)
	if 192 <= uint32(t) {
		goto bB
	}
	aJ = 1
	aK = ai
bC:
	ay = base.I64_extend_i32_u(aJ) + (base.I64_extend_i32_u(e) + base.I64_extend_i32_u(aK)&255)
	f5 = base.B2i32(uint64(ay) <= uint64(base.I64_extend_i32_u(G)))
	if uint64(ay) <= uint64(base.I64_extend_i32_u(G)) {
		cU = f5
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cI = base.B2i32(uint64(ay) <= uint64(base.I64_extend_i32_u(G-cH)))
	if uint64(ay) <= uint64(base.I64_extend_i32_u(G-cH)) {
		cU = cI
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	bl = t
	bm = aJ
	bn = cI
	bo = aI
n:
	aL = bl
	aM = bm
	aN = bn
	aO = 0
	aP = e + bo
d:
	lb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+64))
	al = base.B2i32(uint64(ev+2) < uint64(lb))
	am = aL
	aQ = aM
	aR = aN
	g = aO
	f = b + 48
	n = aP
	az = ev
	goto P
o:
	T = R + cG
	if S == 0 {
		goto bD
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+uint32(_consts[29]))))
	if gl&2 == 0 {
		aL = t
		aM = R
		aN = bv
		aO = S
		aP = T
		goto d
	}
	bw = 0
bE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bw+T))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+uint32(_consts[29]))))
	cY = base.B2i32(cX&6 == 0)
	if cX&6 == 0 {
		aL = t
		aM = R
		aN = cY
		aO = S
		aP = T
		goto d
	}
	bx = bw + 1
	if bx != S {
		bw = bx
		goto bE
	}
	d9 = bx
	ea = t
	eb = R
	ec = cY
	a3 = S
	ed = cW
	b1 = T
	eK = eu
	goto a7
m:
	cV = aK & 255
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cV
	R = aJ
	bv = cU
	S = cV
	cW = aK
	eu = ay
	goto o
bF:
	P = d + 28
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch ai - 13 {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	}
	cN = e + 8
	if uint32(aj) <= uint32(cN) {
		goto bI
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	H = cP + e
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	if ga != 0 {
		goto bJ
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	if gb != 0 {
		goto bK
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(H+3))))
	if gc != 0 {
		goto bL
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(H+4))))
	if gd != 0 {
		bt = 0
		bu = 0
		goto p
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(H+6))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(H+5))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(H+7))))
	bq = ge<<16 | gf<<24 | gg<<8
	br = cN + cP
	ak = 9
q:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = bq | gh
	et = base.I64_extend_i32_u(ak) + (base.I64_extend_i32_u(bs) + base.I64_extend_i32_u(e))
	if uint64(et) <= uint64(base.I64_extend_i32_u(aj)) {
		bt = ak
		bu = bs
		goto p
	}
	gi = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if uint64(base.I64_extend_i32_u(aj-gi)) < uint64(et) {
		goto e
	}
	bt = ak
	bu = bs
p:
	*(*int32)(unsafe.Add(a, uint32(P))) = bu
	Q = bt
b:
	gj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	R = Q
	bv = i
	S = gj
	cW = ai
	eu = ce
	goto o
bA:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(cF+e))))
	bl = f2
	bm = aE
	bn = i
	bo = cF
	goto n
bB:
	f3 = base.B2i32(ai != 12)
	if ai != 12 {
		goto bF
	}
	bk = e + 1
	if !(uint32(G) <= uint32(bk)) {
		f4 = int32(*(*uint8)(unsafe.Add(a, uint32(bk+aI))))
		aJ = 2
		aK = f4
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	bl = t
	bm = f3
	bn = bk
	bo = aI
	goto n
e:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cT
	Q = cT
	goto b
bH:
	cL = e + 4
	if uint32(aj) <= uint32(cL) {
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	bp = cM + e
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+2))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+1))))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+3))))
	bq = f7<<16 | f8<<24 | f9<<8
	br = cL + cM
	ak = 5
	goto q
bG:
	cJ = e + 2
	if uint32(aj) <= uint32(cJ) {
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+cK+1))))
	bq = f6 << 8
	br = cK + cJ
	ak = 3
	goto q
bI:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cO
	Q = cO
	goto b
bJ:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cQ
	Q = cQ
	goto b
bK:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cR
	Q = cR
	goto b
bL:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	Q = cS
	goto b
bD:
	aL = t
	aM = R
	aN = bv
	aO = 0
	aP = T
	goto d
Q:
	cZ = gn
	goto R
S:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(r == 1) != 0 {
		goto bM
	}
bN:
	gW = m.G1
	if gW == 0 {
		c9 = al
		bA = aR
		cf = az
		goto W
	}
	goto T
bM:
	c0 = 2
	c1 = 0
	gq = m.G1
	if gq == c0 {
		goto bO
	}
	I = f
	by = 16981837
	U = c0
	bz = c1
bP:
	gz = m.G1
	gA = m.G1
	if gA == 2 {
		goto bQ
	}
	c2 = c1
bR:
	if base.B2i32(gz == 0)|base.B2i32(c2 == 0) != 0 {
		goto bS
	}
	c3 = bz
bT:
	gJ = m.G1
	if c3|gJ == 0 {
		goto bU
	}
r:
	c4 = 1
	gV = m.G1
	if gV == c4 {
		u = b
		v = al
		w = am
		x = aQ
		y = aR
		z = g
		A = f
		B = n
		D = az
		C = c4
		goto a
	}
	goto bN
bO:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 16
	gu = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(aS)))
	gw = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	I = gv
	by = gw
	U = gx
	bz = gy
	goto bP
bV:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = I
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bz
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 16
	goto r
bQ:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	c2 = gG
	goto bR
bS:
	m.StepsLeft = c - 1
	gH = Fn2203(m, I, U)
	a = m.M
	c = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		goto bV
	}
	c3 = gH
	goto bT
bU:
	if U != 0 {
		goto bW
	}
bX:
	lc = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = lc + base.I64_extend_i32_u(U)
	goto r
bW:
	gK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(I)+16))
	base.MemoryCopy(m, gK+gL, by, U)
	goto bX
U:
	c5 = base.I32_wrap_i64(az)
	gY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c6 = c5 + gY
	gZ = 8750
	*(*uint16)(unsafe.Add(a, uint32(c6))) = uint16(gZ)
	ld = *(*int64)(unsafe.Add(a, uint32(b)+64))
	ew = ld + 2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ew
	c7 = c6
	c8 = c5
	ex = ew
	goto V
X:
	aU = c9
	goto Y
Z:
	if aU != 0 {
		dO = aU
		aZ = am
		a0 = aQ
		a1 = bA
		eF = cf
		goto aN
	}
	da = am & 15
	db = 0
	dc = da
	V = base.B2i32(da == 10)
	goto aa
ac:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(J+n))))
	an = base.B2i32(df != 92)
	K = df
	goto ad
ae:
	if an != 0 {
		aq = J
		bG = an
		s = K
		aB = aA
		goto f
	}
	if V != 0 {
		aq = J
		bG = an
		s = K
		aB = aA
		goto f
	}
	bB = J + 1
	if uint32(g) <= uint32(bB) {
		ar = J
		bH = bB
		as = K
		cg = aA
		goto g
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+64))
	le = *(*int64)(unsafe.Add(a, uint32(b)+56))
	ao = base.B2i32(uint64(ey) < uint64(le))
	ap = bB
	ae = ey
	goto af
ag:
	dg = g4
	goto ah
ai:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(r == 2) != 0 {
		goto bY
	}
bZ:
	hA = m.G1
	if hA == 0 {
		dp = ao
		dq = K
		goto am
	}
	goto aj
bY:
	dh = 0
	g6 = m.G1
	if g6 == 2 {
		goto b0
	}
	W = f
	bD = 92
	bE = dh
b1:
	he = m.G1
	hf = m.G1
	if hf == 2 {
		goto b2
	}
	di = dh
b3:
	if base.B2i32(he == 0)|base.B2i32(di == 0) != 0 {
		goto b4
	}
	dk = bE
b5:
	ho = m.G1
	if dk|ho == 0 {
		goto b6
	}
s:
	hz = m.G1
	if hz == 1 {
		u = b
		v = ao
		w = ap
		x = V
		y = K
		z = g
		A = f
		B = n
		D = ae
		C = 2
		goto a
	}
	goto bZ
b0:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 12
	ha = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(bC)))
	hc = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	W = hb
	bD = hc
	bE = hd
	goto b1
b7:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = 0
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = W
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bE
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 12
	goto s
b2:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	di = hl
	goto b3
b4:
	dj = 1
	m.StepsLeft = c - 1
	hm = Fn2203(m, W, dj)
	a = m.M
	c = m.StepsLeft
	hn = m.G1
	if hn == dj {
		goto b7
	}
	dk = hm
	goto b5
b6:
	ez = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = ez + 1
	hp = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*uint8)(unsafe.Add(a, uint32(hp+base.I32_wrap_i64(ez)))) = uint8(bD)
	goto s
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae + 1
	dl = base.I32_wrap_i64(ae)
	hC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dm = dl + hC
	hD = 92
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(hD)
	dn = dm
	do = dl
	goto al
an:
	dr = ap + n
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	dC = dr
	aW = ap
	Y = hF
	eC = ae
	goto aA
ao:
	hH = base.B2i32(s == 92)
	if s == 92 {
		ar = aq
		bH = hH
		as = s
		cg = aB
		goto g
	}
	ds = base.B2i32(s != 34)
	if s != 34 {
		aV = aq
		bM = ds
		bN = s
		ch = aB
		goto h
	}
	dt = ds
	goto ap
aq:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	lf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	at = base.B2i32(uint64(eA) < uint64(lf))
	af = eA
	goto ar
as:
	du = hJ
	goto at
au:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(r == 3) != 0 {
		goto b8
	}
b9:
	ig = m.G1
	if ig == 0 {
		aV = ar
		bM = at
		bN = as
		ch = af
		goto h
	}
	goto av
b8:
	dv = 0
	hL = m.G1
	if hL == 2 {
		goto ca
	}
	X = f
	bJ = 92
	bK = dv
cb:
	hT = m.G1
	hU = m.G1
	if hU == 2 {
		goto cc
	}
	dw = dv
cd:
	if base.B2i32(hT == 0)|base.B2i32(dw == 0) != 0 {
		goto ce
	}
	dy = bK
cf:
	h3 = m.G1
	if dy|h3 == 0 {
		goto cg
	}
t:
	ie = m.G1
	if ie == 1 {
		u = b
		v = ar
		w = at
		x = V
		y = as
		z = g
		A = f
		B = n
		D = af
		C = 3
		goto a
	}
	goto b9
ca:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 12
	hP = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	hR = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	X = hQ
	bJ = hR
	bK = hS
	goto cb
ch:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = X
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bK
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	goto t
cc:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dw = h0
	goto cd
ce:
	dx = 1
	m.StepsLeft = c - 1
	h1 = Fn2203(m, X, dx)
	a = m.M
	c = m.StepsLeft
	h2 = m.G1
	if h2 == dx {
		goto ch
	}
	dy = h1
	goto cf
cg:
	eB = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = eB + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*uint8)(unsafe.Add(a, uint32(h4+base.I32_wrap_i64(eB)))) = uint8(bJ)
	goto t
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af + 1
	ii = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dz = ii + base.I32_wrap_i64(af)
	ij = 92
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(ij)
	dA = dz
	goto ax
ay:
	dB = bM
	goto az
aB:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+64))
	lg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aX = base.B2i32(uint64(eD) < uint64(lg))
	ag = eD
	goto aC
aD:
	if aX != 0 {
		dH = aX
		goto aI
	}
	au = base.I32_extend8_s(Y)
	goto aE
aF:
	dD = 0
	io = m.G1
	if io == 2 {
		goto ci
	}
	Z = f
	bP = au
	bQ = dD
cj:
	iw = m.G1
	ix = m.G1
	if ix == 2 {
		goto ck
	}
	dE = dD
cl:
	if base.B2i32(iw == 0)|base.B2i32(dE == 0) != 0 {
		goto cm
	}
	dG = bQ
cn:
	iG = m.G1
	if dG|iG == 0 {
		goto co
	}
u:
	iR = m.G1
	if iR == 1 {
		u = b
		v = au
		w = aW
		x = V
		y = Y
		z = g
		A = f
		B = n
		D = ag
		C = 4
		goto a
	}
	goto aG
ci:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 12
	is = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(bO)))
	iu = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	Z = it
	bP = iu
	bQ = iv
	goto cj
cp:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = Z
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = bQ
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 12
	goto u
ck:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	dE = iD
	goto cl
cm:
	dF = 1
	m.StepsLeft = c - 1
	iE = Fn2203(m, Z, dF)
	a = m.M
	c = m.StepsLeft
	iF = m.G1
	if iF == dF {
		goto cp
	}
	dG = iE
	goto cn
co:
	eE = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = eE + 1
	iH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*uint8)(unsafe.Add(a, uint32(iH+base.I32_wrap_i64(eE)))) = uint8(bP)
	goto u
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag + 1
	iU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dI = iU + base.I32_wrap_i64(ag)
	*(*uint8)(unsafe.Add(a, uint32(dI))) = uint8(Y)
	dJ = dI
	goto aK
aL:
	aY = aW + 1
	dL = base.B2i32(uint32(aY) < uint32(g))
	if uint32(aY) < uint32(g) {
		J = aY
		dd = dL
		de = Y
		aA = ag
		goto ab
	}
	dM = aY
	dN = dL
	goto aM
aO:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	lh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	av = base.B2i32(uint64(eG) < uint64(lh))
	aC = eG
	goto aP
aQ:
	dP = iX
	goto aR
aS:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(r == 5) != 0 {
		goto cq
	}
cr:
	jt = m.G1
	if jt == 0 {
		dY = av
		a2 = aZ
		goto aW
	}
	goto aT
cq:
	dQ = 0
	iZ = m.G1
	if iZ == 2 {
		goto cs
	}
	aa = f
	bT = 34
	bU = dQ
ct:
	i7 = m.G1
	i8 = m.G1
	if i8 == 2 {
		goto cu
	}
	dR = dQ
cv:
	if base.B2i32(i7 == 0)|base.B2i32(dR == 0) != 0 {
		goto cw
	}
	dT = bU
cx:
	jh = m.G1
	if dT|jh == 0 {
		goto cy
	}
v:
	js = m.G1
	if js == 1 {
		u = b
		v = av
		w = aZ
		x = a0
		y = a1
		z = g
		A = f
		B = n
		D = aC
		C = 5
		goto a
	}
	goto cr
cs:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 12
	i3 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(bS)))
	i5 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	aa = i4
	bT = i5
	bU = i6
	goto ct
cz:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = 0
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 4
	jo = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aa
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = bU
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 12
	goto v
cu:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	dR = je
	goto cv
cw:
	dS = 1
	m.StepsLeft = c - 1
	jf = Fn2203(m, aa, dS)
	a = m.M
	c = m.StepsLeft
	jg = m.G1
	if jg == dS {
		goto cz
	}
	dT = jf
	goto cx
cy:
	eH = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = eH + 1
	ji = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*uint8)(unsafe.Add(a, uint32(ji+base.I32_wrap_i64(eH)))) = uint8(bT)
	goto v
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC + 1
	dU = base.I32_wrap_i64(aC)
	jv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dV = dU + jv
	jw = 34
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(jw)
	dW = dV
	dX = dU
	goto aV
aX:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	li = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aw = base.B2i32(uint64(eI) < uint64(li))
	aD = eI
	goto aY
aZ:
	dZ = jy
	goto a0
a1:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(r == 6) != 0 {
		goto cA
	}
cB:
	j4 = m.G1
	if j4 == 0 {
		d7 = aw
		d8 = a2
		goto a5
	}
	goto a2
cA:
	bW = 0
	jA = m.G1
	if jA == 2 {
		goto cC
	}
	ab = f
	bY = bW
	bZ = bW
cD:
	jI = m.G1
	jJ = m.G1
	if jJ == 2 {
		goto cE
	}
	d0 = bW
cF:
	if base.B2i32(jI == 0)|base.B2i32(d0 == 0) != 0 {
		goto cG
	}
	d2 = bZ
cH:
	jS = m.G1
	if d2|jS == 0 {
		goto cI
	}
w:
	j3 = m.G1
	if j3 == 1 {
		u = b
		v = aw
		w = a2
		x = a0
		y = a1
		z = g
		A = f
		B = n
		D = aD
		C = 6
		goto a
	}
	goto cB
cC:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 12
	jE = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(jE)))
	jF = *(*int32)(unsafe.Add(a, uint32(bX)))
	jG = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	ab = jF
	bY = jG
	bZ = jH
	goto cD
cJ:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = 0
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ab
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bZ
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 12
	goto w
cE:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	d0 = jP
	goto cF
cG:
	d1 = 1
	m.StepsLeft = c - 1
	jQ = Fn2203(m, ab, d1)
	a = m.M
	c = m.StepsLeft
	jR = m.G1
	if jR == d1 {
		goto cJ
	}
	d2 = jQ
	goto cH
cI:
	eJ = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = eJ + 1
	jT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*uint8)(unsafe.Add(a, uint32(jT+base.I32_wrap_i64(eJ)))) = uint8(bY)
	goto w
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD + 1
	d3 = base.I32_wrap_i64(aD)
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d4 = d3 + j6
	j7 = 0
	*(*uint8)(unsafe.Add(a, uint32(d4))) = uint8(j7)
	d5 = d4
	d6 = d3
	goto a4
a6:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if j9 != 0 {
		goto c
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lj - 1
	goto c
a8:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a3
	b2 = b + 48
	b3 = a3 + 2
	b4 = d + 16
	goto a9
ba:
	b5 = 0
	kc = m.G1
	if kc == 2 {
		goto cK
	}
	L = b3
	o = b2
	b6 = 16811101
	a4 = b4
	ee = b5
	ef = b5
cL:
	kn = m.G1
	if kn == 2 {
		goto cM
	}
	b7 = b5
cN:
	ku = m.G1
	if ku == 0 {
		goto cO
	}
	ax = ee
	j = ef
cP:
	kw = m.G1
	if ax != 0 {
		goto cQ
	}
	eh = 1
cR:
	if eh != 0 {
		goto cS
	}
	ek = ax
cT:
	kB = m.G1
	if kB == 0 {
		goto cU
	}
	b9 = ek
cV:
	kC = m.G1
	if kC == 0 {
		goto cW
	}
	ca = L
	cb = b9
cX:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(b7 == 1) != 0 {
		goto cY
	}
cZ:
	kG = m.G1
	if kG == 0 {
		goto c0
	}
x:
	kJ = m.G1
	if kJ == 0 {
		goto c1
	}
y:
	kM = m.G1
	if kM == 0 {
		goto c2
	}
z:
	kW = m.G1
	if kW == 1 {
		u = b2
		v = b3
		w = b4
		x = eb
		y = ec
		z = a3
		A = ed
		B = b1
		D = eK
		C = 7
		goto a
	}
	goto c
cK:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 24
	kg = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(ac)))
	ki = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	kk = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	kl = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	km = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	L = kh
	o = km
	b6 = ki
	a4 = kj
	ee = kk
	ef = kl
	goto cL
A:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = eq
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = eo
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ep
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = j
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 24
	goto z
cM:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	b7 = kt
	goto cN
cO:
	kv = m.G0
	eg = kv - 32
	m.G0 = eg
	lk = *(*int64)(unsafe.Add(a, uint32(o)+8))
	ll = *(*int64)(unsafe.Add(a, uint32(o)+16))
	ax = base.B2i32(uint64(ll+base.I64_extend_i32_s(L)) < uint64(lk))
	j = eg
	goto cP
cQ:
	eh = kw
	goto cR
cS:
	kx = m.G1
	ei = 0
	if base.B2i32(kx == ei)|base.B2i32(b7 == ei) != 0 {
		goto c3
	}
	b8 = ax
c4:
	kA = m.G1
	if b8 != 0 {
		goto c5
	}
	ej = 1
c6:
	if ej == 0 {
		goto y
	}
	ek = b8
	goto cT
c3:
	m.StepsLeft = c - 1
	ky = Fn2203(m, o, L)
	a = m.M
	c = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		eo = L
		ep = ax
		eq = 0
		goto A
	}
	b8 = ky
	goto c4
c5:
	ej = kA
	goto c6
cU:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a4
	b9 = base.B2i32(L <= 0)
	goto cV
cW:
	if b9 != 0 {
		goto x
	}
	lm = *(*int64)(unsafe.Add(a, uint32(o)+16))
	kD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	el = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = el
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(el)
	em = kD + base.I32_wrap_i64(lm)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = em
	ca = em
	cb = j + 8
	goto cX
cY:
	m.StepsLeft = c - 1
	Fn1666(m, cb, b6, a4)
	a = m.M
	c = m.StepsLeft
	en = 1
	kF = m.G1
	if kF == en {
		eo = ca
		ep = cb
		eq = en
		goto A
	}
	goto cZ
c0:
	kH = *(*int32)(unsafe.Add(a, uint32(j)+24))
	kI = 0
	*(*uint8)(unsafe.Add(a, uint32(kH+ca))) = uint8(kI)
	goto x
c1:
	kK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eL = *(*int64)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = c - 1
	kL = Fn9825(m, kK+base.I32_wrap_i64(eL))
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = eL + base.I64_extend_i32_s(kL)
	goto y
c2:
	m.G0 = j + 32
	goto z
bb:
	m.G0 = d + 32
	goto bc
}
func Fn2266(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bS, bT, bU, bV, bW, L, bX, bY, bZ, b0, b1, d, c, e, aY int32
	var av, b2, b3, b4, b5, b6, b7, b8, aZ, b9, a0, aw, p, ca, cb, cc int32
	var a1, ax, a2, f, cd, ce, ay, cf, cg, ch, a3, a4, ci, a5, a6, cj int32
	var ck, cl, cm, cn, x, co, cp, cq, cr, cs, ct, cu, az, a7, N, a8 int32
	var C, D, O, cv, cw, cx, cy, cz, cA, cB, aA, cC, cD, ac, aB, cE int32
	var aC, P, cF, a9, ad, ae, af, cG, ba, bb, r, k, bc, bd, cH, be int32
	var Q, s, cI, bf, cJ, bg, cK, cL, ag, cM, bh, bi, cN, bj, bk, aD int32
	var cO, E, R, S, T, cP, bl, cQ, bm, aE, aF, aG, ah, aH, cR, cS int32
	var bn, cT, cU, ai, aI, aJ, cV, cW, bo, cX, t, cY, cZ, c0, aK, c1 int32
	var aj, c2, bp, bq, c3, br, bs, c4, bt, bu, bv, bw, bx, by, c5, c6 int32
	var c7, c8, c9, da, y, db, dc, dd, bz, de, aL, df, ak, dg, dh, al int32
	var u, bA, am, an, di, U, bB, ao, aM, bC, dj, dk, ap, aN, bD, dl int32
	var dm, V, W, aq, aO, ar, dn, do, dp, X, l, z, aP, A, dq, dr int32
	var aQ, n, bE, ds, bF, bG, aR, dt, aS, bH, bI, as, aT, bJ, du, dv int32
	var at, aU, bK, dw, dx, bL, dy, dz, aV, dA, dB, dC, q, B, v, F int32
	var w, dD, dE, bM, bN, bO, bP, bQ, G, Y, Z, aa, dF, dG, H, I int32
	var J, K, dH, bR, g, h, i, j, dI, aW, au, aX, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, ab, dR, dS, dT int32
	o = 0
	bS = m.G1
	if bS == 2 {
		goto s
	}
	d = l0
	c = l1
	e = o
	aY = o
	av = o
t:
	b2 = m.G1
	if b2 == 2 {
		goto u
	}
	aZ = o
v:
	b9 = m.G1
	if b9 == 0 {
		goto w
	}
	aw = o
	p = aY
x:
	ca = m.G1
	if ca == 0 {
		goto y
	}
	ax = aw
	a2 = o
	f = av
z:
	cd = m.G1
	ce = m.G1
	if ce != 0 {
		goto A
	}
	switch a2 {
	case 0, 34, 37:
		G = d
		Y = c
		Z = e
		aa = f
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 29, 31, 32, 33, 35, 36:
		g = d
		h = c
		i = e
		j = f
		goto a
	case 15:
		V = d
		W = c
		aq = e
		aO = p
		ar = f
		goto h
	case 26, 27, 28:
		q = d
		B = c
		v = e
		F = p
		w = f
		goto d
	case 30:
		goto B
	default:
	}
	switch ax - 45 {
	case 0, 1:
		X = d
		l = c
		z = e
		aP = p
		A = f
		goto i
	default:
		g = d
		h = c
		i = e
		j = f
	case 15:
		al = d
		u = c
		bA = e
		am = p
		an = f
		goto j
	case 27:
		G = d
		Y = c
		Z = e
		aa = f
		goto c
	}
a:
	dI = m.G1
	if dI == 0 {
		goto C
	}
	aW = g
	au = h
	aX = i
k:
	dJ = m.G1
	if dJ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 20
	bW = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	bY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	d = bX
	c = bY
	e = b1
	aY = bZ
	av = b0
	goto t
E:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = d
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = e
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 20
	m.StepsLeft = b
	return 0
u:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aZ = b8
	goto v
w:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	aw = base.B2i32(a0 != 2)
	p = a0
	goto x
b:
	dH = m.G1
	if dH != 0 {
		goto F
	}
	bR = 2
G:
	g = H
	h = I
	i = J
	j = bR
	goto a
y:
	if aw != 0 {
		goto H
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cb&1 != 0 {
		cc = 0
		*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(cc)
		H = d
		I = c
		J = e
		K = av
		goto b
	}
H:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ax = a1
	a2 = a1 - 142
	f = 0
	goto z
c:
	dF = m.G1
	if dF == 0 {
		goto I
	}
J:
	H = G
	I = Y
	J = Z
	K = aa
	goto b
d:
	dD = m.G1
	if dD == 0 {
		goto K
	}
	bQ = B
L:
	G = q
	Y = bQ
	Z = v
	aa = w
	goto c
i:
	dq = m.G1
	if dq == 0 {
		goto M
	}
	q = X
	B = l
	v = z
	F = aP
	w = A
	goto d
h:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	X = V
	l = W
	z = aq
	aP = aO
	A = ar
	goto i
j:
	di = m.G1
	if di == 0 {
		goto O
	}
	V = al
	W = u
	aq = bA
	aO = am
	ar = an
	goto h
A:
	a3 = ax
P:
	if a3 != 0 {
		goto Q
	}
	a4 = 1
R:
	if a4 != 0 {
		goto S
	}
	ak = d
T:
	dg = m.G1
	if dg == 0 {
		goto U
	}
	al = ak
	u = c
	bA = e
	am = p
	an = f
	goto j
B:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ay&16777216 != 0 {
		goto V
	}
	if p&65534 == 4 {
		goto W
	}
	if ay&1048576 != 0 {
		g = d
		h = c
		i = e
		j = f
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = base.B2i32(ch == 0)
	goto P
V:
	cf = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(cf)
	H = d
	I = c
	J = e
	K = f
	goto b
W:
	cg = base.B2i32(p != 5)
	if p != 5 {
		g = cg
		h = c
		i = e
		j = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay | 1073741824
	m.StepsLeft = b
	return 0
Q:
	a4 = cd
	goto R
S:
	ci = m.G1
	a5 = 0
	if base.B2i32(ci == a5)|base.B2i32(aZ == a5) != 0 {
		goto X
	}
	aL = d
Y:
	df = m.G1
	if df == 0 {
		goto Z
	}
	ak = aL
	goto T
X:
	a6 = 0
	cj = m.G1
	if cj == 2 {
		goto aa
	}
	az = a6
	a7 = a6
	N = o
	a8 = o
	C = d
	D = c
	O = o
ab:
	cv = m.G1
	if cv == 2 {
		goto ac
	}
	aA = o
ad:
	cC = m.G1
	if cC == 0 {
		goto ae
	}
	ac = a7
	aB = a8
af:
	cE = m.G1
	if cE == 0 {
		goto ag
	}
	ad = az
	ae = ac
	af = aB
ah:
	cG = m.G1
	if cG == 0 {
		goto ai
	}
	ba = ad
	bb = ae
aj:
	r = ba
	k = bb
	bc = N
	bd = O
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto al
	}
	Q = bc
	s = bd
am:
	cI = m.G1
	bf = 0
	if s&base.B2i32(cI == bf) == bf {
		goto an
	}
	bi = Q
ao:
	cN = m.G1
	if cN == 0 {
		goto ap
	}
	bk = bi
aq:
	aD = bk
ar:
	cO = m.G1
	if cO == 0 {
		goto as
	}
	E = r
	R = k
	S = aD
	T = s
e:
	cP = m.G1
	if cP == 0 {
		goto at
	}
	bm = R
au:
	aE = E
	aF = bm
	aG = S
	ah = af
	aH = T
l:
	cR = m.G1
	if cR == 0 {
		goto av
	}
	ai = aE
	aI = aF
	aJ = aG
aw:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(aA == 1) != 0 {
		goto ax
	}
	t = ai
ay:
	cY = m.G1
	if cY == 0 {
		goto az
	}
	bp = t
aA:
	bq = bp
aB:
	c3 = m.G1
	if c3 != 0 {
		goto aC
	}
	br = 2
aD:
	bs = br
aE:
	c4 = m.G1
	if c4 == 0 {
		bz = bs
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	de = m.G1
	if de == 1 {
		goto E
	}
	aL = bz
	goto Y
aa:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 28
	cn = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	cp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	az = cu
	a7 = cp
	N = cq
	a8 = cr
	C = co
	D = ct
	O = cs
	goto ab
n:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = by
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(y))) = C
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bx
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 28
	bz = 0
	goto m
ac:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aA = cB
	goto ad
ae:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+6)))
	ac = cD & 1
	aB = 0
	goto af
ag:
	if ac != 0 {
		aE = az
		aF = ac
		aG = N
		ah = aB
		aH = O
		goto l
	}
	aC = 0
	P = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cF = base.B2i32(P == aC)
	if P == aC {
		aE = P
		aF = cF
		aG = N
		ah = aC
		aH = O
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	ad = P
	ae = base.B2i32(a9 <= 0)
	af = a9
	goto ah
ai:
	if ae != 0 {
		E = ad
		R = ae
		S = N
		T = O
		goto e
	}
	ba = ad + 8
	bb = af
	goto aj
al:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = be
	s = base.B2i32(be == 0)
	goto am
an:
	cJ = m.G1
	bg = 0
	if base.B2i32(cJ == bg)|base.B2i32(aA == bg) != 0 {
		goto aF
	}
	ag = Q
aG:
	cM = m.G1
	if cM == 0 {
		goto aH
	}
	bi = ag
	goto ao
aF:
	m.StepsLeft = b - 1
	cK = Fn1837(m, C, Q)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		bt = r
		bu = k
		bv = Q
		bw = af
		bx = s
		by = 0
		goto n
	}
	ag = cK
	goto aG
aH:
	if ag != 0 {
		E = r
		R = k
		S = ag
		T = s
		goto e
	}
	bh = base.B2i32(1 < k)
	if 1 < k {
		aD = bh
		goto ar
	}
	E = r
	R = k
	S = bh
	T = s
	goto e
ap:
	bj = base.B2i32(k < 2)
	if k < 2 {
		E = r
		R = k
		S = bj
		T = s
		goto e
	}
	bk = bj
	goto aq
as:
	r = r + 16
	k = k - 1
	bc = aD
	bd = s
	goto ak
at:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(C)+20)))
	cQ = base.B2i32(bl == 0)
	if bl == 0 {
		bq = E
		goto aB
	}
	bm = cQ
	goto au
av:
	cS = *(*int32)(unsafe.Add(a, uint32(C)))
	bn = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+80)))
	cU = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ai = bn
	aI = cU
	aJ = cT
	goto aw
ax:
	m.StepsLeft = b - 1
	cW = Fn1889(m, ai, aI, ah, aJ, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cX = m.G1
	if cX == bo {
		bt = ai
		bu = aI
		bv = aJ
		bw = ah
		bx = aH
		by = bo
		goto n
	}
	t = cW
	goto ay
az:
	if t == 0 {
		aj = t
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if cZ != 0 {
		aj = t
		goto f
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if c0&40 == 0 {
		aj = t
		goto f
	}
	aK = 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+7)))
	if c1&aK == 0 {
		bs = aK
		goto aE
	}
	aj = aK
f:
	c2 = 0
	*(*uint16)(unsafe.Add(a, uint32(C)+20)) = uint16(c2)
	bp = aj
	goto aA
aC:
	br = bq
	goto aD
Z:
	m.StepsLeft = b
	return aL
U:
	dh = 0
	*(*uint16)(unsafe.Add(a, uint32(ak)+20)) = uint16(dh)
	H = ak
	I = c
	J = e
	K = f
	goto b
O:
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if U&67110912 != 0 {
		q = al
		B = u
		v = U
		F = am
		w = an
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ao = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ao+bB))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[30]))))
	if aM == bC {
		goto aJ
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[22]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[22]))))
	if dj == dk {
		goto o
	}
	ap = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bB))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[31]))))
	if aN == bD {
		goto aL
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[22]))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[22]))))
	if dl != dm {
		q = al
		B = u
		v = U
		F = am
		w = an
		goto d
	}
aM:
	ap = ap + 1
	goto aK
o:
	ao = ao + 1
	goto aI
aJ:
	if aM != 0 {
		goto o
	}
	aW = 268435456
	au = u
	aX = U
	goto k
aL:
	if aN != 0 {
		goto aM
	}
	aW = 536870912
	au = u
	aX = U
	goto k
N:
	switch aO - 4 {
	case 0:
	case 1:
		goto aN
	default:
		g = V
		h = W
		i = aq
		j = ar
		goto a
	}
	dp = 0
	*(*uint16)(unsafe.Add(a, uint32(V)+20)) = uint16(dp)
	H = V
	I = W
	J = aq
	K = ar
	goto b
aN:
	do = 122
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(do)
	m.StepsLeft = b
	return 0
M:
	switch aP - 4 {
	case 0, 1:
	case 2:
		goto aO
	default:
		g = X
		h = l
		i = z
		j = A
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aQ == 0 {
		g = aQ
		h = l
		i = z
		j = A
		goto a
	}
	n = aQ
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bE&532480 == 0 {
		goto aQ
	}
	if bE&524288 != 0 {
		goto aR
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bF != 114 {
		aS = bF
		goto p
	}
	bG = n + 12
aS:
	aR = *(*int32)(unsafe.Add(a, uint32(bG)))
	if aR != 0 {
		n = aR
		goto aP
	}
	g = aR
	h = l
	i = z
	j = A
	goto a
aO:
	dr = 0
	*(*uint16)(unsafe.Add(a, uint32(X)+20)) = uint16(dr)
	H = X
	I = l
	J = z
	K = A
	goto b
p:
	if aS&255 == 60 {
		goto aT
	}
	aV = aS
aU:
	dA = base.B2i32(aV&255 != 171)
	if aV&255 != 171 {
		g = dA
		h = l
		i = z
		j = A
		goto a
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(dB)
	dC = 175
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(dC)
	m.StepsLeft = b
	return 0
aQ:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aS = dt
	goto p
aR:
	ds = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bG = ds + 8
	goto aS
aT:
	bH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bH&67110912 != 0 {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	as = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(as+bI))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[30]))))
	if aT == bJ {
		goto aW
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[22]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[22]))))
	if du == dv {
		goto q
	}
	at = 0
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(at+bI))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[31]))))
	if aU == bK {
		goto aY
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[22]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[22]))))
	if dw != dx {
		goto g
	}
aZ:
	at = at + 1
	goto aX
a0:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aV = dz
	goto aU
g:
	goto a0
a1:
	dy = 171
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dy)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bL | bH
	goto g
r:
	goto a1
q:
	as = as + 1
	goto aV
aW:
	if aT != 0 {
		goto q
	}
	bL = 268435456
	goto r
aY:
	if aU != 0 {
		goto aZ
	}
	bL = 536870912
	goto r
K:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dE&32 != 0 {
		goto a2
	}
	if F != 3 {
		G = q
		Y = B
		Z = v
		aa = w
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bP = base.B2i32(bN == bO)
	if bN == bO {
		g = q
		h = bP
		i = v
		j = w
		goto a
	}
	bQ = bP
	goto L
a2:
	bM = base.B2i32(F == 2)
	if F == 2 {
		G = q
		Y = bM
		Z = v
		aa = w
		goto c
	}
	g = q
	h = bM
	i = v
	j = w
	goto a
I:
	dG = 0
	*(*uint16)(unsafe.Add(a, uint32(G)+20)) = uint16(dG)
	goto J
F:
	bR = K
	goto G
C:
	m.StepsLeft = b
	return j
D:
	dK = 171
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(dK)
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aW | aX
	m.StepsLeft = b
	return 1
}
func Fn2392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bD, bE, bF, bG, bH, d, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, p, X, e, E, f, Y, aO, Z, F, aP, aa, bT, bU, bV int32
	var bW, bX, bY, bZ, q, b0, b1, aQ, ab, N, b2, aR, aS, aT, aU, b3 int32
	var ac, O, aA, b4, aV, b5, aW, aX, b6, b7, aY, b8, ad, b9, ca, P int32
	var aZ, r, ae, t, a0, cb, cc, af, cd, a1, ce, Q, ag, cf, a2, cg int32
	var ch, a3, ci, a4, cj, ah, ck, cl, R, ai, S, a5, cm, a6, a7, a8 int32
	var j, k, s, l, cn, co, n, aj, cp, a9, aB, cq, cr, cs, ak, ct int32
	var cu, cv, ba, aC, al, cw, cx, cy, cz, cA, c, h, T, o, cB, cC int32
	var bb, aD, bc, am, cD, bd, U, be, bf, cE, aE, an, cF, aF, G, bg int32
	var aG, bh, H, bi, bj, cG, ao, ap, aq, cH, cI, cJ, aH, aI, bk, bl int32
	var bm, aJ, bn, cK, bo, bp, bq, I, cL, cM, ar, V, as, at, au, br int32
	var cN, J, av, aw, K, bs, bt, cO, cP, cQ, aK, cR, aL, cS, cT, L int32
	var bu, ax, aM, cU, cV, cW, bv, cX, W, bw, bx, cY, cZ, c0, c1, c2 int32
	var by, c3, ay, bz, bA, c4, bB, c5, c6, bC, c7, aN, c8, c9, az, da int32
	var u, v, w, x, y, z, A, B, C, D, db, dc, dd, de, df, dg int32
	var g, dh, di, dj int32
	i = 0
	bD = m.G1
	if bD == 2 {
		goto g
	}
	p = l0
	X = l1
	e = l2
	E = l3
	f = l4
	Y = i
	aO = i
	Z = i
	F = i
	aP = i
	aa = i
h:
	bT = m.G1
	if bT == 2 {
		goto i
	}
	q = i
j:
	b0 = m.G1
	if b0 == 0 {
		goto k
	}
	ab = aO
	N = aP
l:
	b2 = m.G1
	if b2 == 0 {
		goto m
	}
	ac = X
	O = E
	aA = ab
n:
	b4 = m.G1
	if ac != 0 {
		goto o
	}
	aV = 1
p:
	if aV != 0 {
		goto q
	}
	ad = p
r:
	b9 = m.G1
	if b9 == 0 {
		goto s
	}
	r = ad
	ae = ac
	t = O
	a0 = aA
t:
	cb = m.G1
	if cb == 0 {
		goto u
	}
	af = a0
v:
	cd = m.G1
	if cd == 0 {
		goto w
	}
	Q = ae
	ag = af
x:
	cf = m.G1
	if ag != 0 {
		goto y
	}
	a2 = 1
z:
	if a2 != 0 {
		goto A
	}
	ah = r
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	ai = ah
	S = Q
	a5 = ag
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	j = Y
	k = a5
	s = Z
	l = aa
F:
	cn = m.G1
	if cn == 0 {
		goto G
	}
	n = ai
	aj = t
H:
	cp = m.G1
	if cp == 0 {
		goto I
	}
	aB = S
J:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(q == 2) != 0 {
		goto K
	}
L:
	cs = m.G1
	if cs == 0 {
		goto a
	}
	ak = aB
M:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	aC = e
	al = aj
O:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(q == 3) != 0 {
		goto P
	}
Q:
	cy = m.G1
	if cy == 0 {
		goto R
	}
	c = n
	h = ak
	T = aC
	o = al
S:
	cB = m.G1
	cC = m.G1
	if cC != 0 {
		goto T
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bb&128 != 0 {
		goto U
	}
	G = base.I32_extend16_s(o)
	if G < 0 {
		ar = k
		V = G
		goto c
	}
	if bb&32 == 0 {
		ar = k
		V = G
		goto c
	}
	if o&65535 == 0 {
		goto V
	}
	bg = 3
	aG = o & bg
	bh = 0
	if uint32(bg) <= uint32(G-1) {
		goto W
	}
	bk = bh
	bl = i
X:
	bm = aG
	aJ = l + bl*12 + 10
	bn = bk
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	bo = 1
	bp = int32(uint32(cK^-1)>>5)&bo + bn
	bq = bm - bo
	if bq != 0 {
		bm = bq
		aJ = aJ + 12
		bn = bp
		goto Y
	}
	I = bp
e:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l+G*12)+10)))
	if cL&32 == 0 {
		goto Z
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(h)+36)))
	ar = I
	V = cM + (o - I)
c:
	as = ar
	at = V
	au = base.I32_extend16_s(V)
d:
	br = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+112))
	J = br
	av = as
	aw = at
	K = au
	bs = base.B2i32(br < cN)
aa:
	if bs != 0 {
		goto ab
	}
	bt = 1
ac:
	if bt != 0 {
		goto ad
	}
	aL = T
ae:
	cS = m.G1
	if cS == 0 {
		goto af
	}
	bu = J
ag:
	ax = aL
	aM = bu
ah:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto ai
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = cW + o*12
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+8)))
	W = bv
	bw = base.B2i32(cX == 0)
aj:
	if bw != 0 {
		goto ak
	}
	bx = 1
al:
	if bx != 0 {
		goto am
	}
an:
	c0 = m.G1
	c1 = m.G1
	if c1 != 0 {
		goto ao
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+5)))
	if c2 != 69 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+108))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ay = by
	bz = base.B2i32(by < c3)
ap:
	if bz != 0 {
		goto aq
	}
	bA = 1
ar:
	if bA != 0 {
		goto as
	}
	aN = c
at:
	c8 = m.G1
	if c8 == 0 {
		goto au
	}
a:
	da = m.G1
	if da == 0 {
		goto av
	}
aw:
	m.StepsLeft = b
	return
g:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 44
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
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = bI
	X = bS
	e = bJ
	E = bK
	f = bL
	Y = bM
	aO = bN
	Z = bO
	F = bP
	aP = bQ
	aa = bR
	goto h
b:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = D
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = C
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 44
	m.StepsLeft = b
	return
i:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	q = bZ
	goto j
k:
	b1 = m.G0
	aQ = b1 - 16
	m.G0 = aQ
	ab = base.B2i32(E < 0)
	N = aQ
	goto l
m:
	if ab == 0 {
		goto ax
	}
	aT = ab
ay:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+108))
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+112))
	ac = base.B2i32(aU < b3)
	O = aU
	aA = aT
	goto n
ax:
	aR = int32(*(*int16)(unsafe.Add(a, uint32(X)+32)))
	aS = base.B2i32(aR != E)
	if aR != E {
		r = p
		ae = X
		t = E
		a0 = aS
		goto t
	}
	aT = aS
	goto ay
o:
	aV = b4
	goto p
q:
	b5 = m.G1
	aW = 0
	if base.B2i32(b5 == aW)|base.B2i32(q == aW) != 0 {
		goto az
	}
	aY = p
aA:
	b8 = m.G1
	if b8 == 0 {
		goto a
	}
	ad = aY
	goto r
az:
	aX = 0
	m.StepsLeft = b - 1
	b6 = Fn1851(m, p, 136, e, f, aX)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		u = p
		v = ac
		w = e
		x = O
		y = Y
		z = aA
		A = Z
		B = F
		C = aa
		D = aX
		goto b
	}
	aY = b6
	goto aA
s:
	*(*int32)(unsafe.Add(a, uint32(ad)+108)) = O + 1
	ca = *(*int32)(unsafe.Add(a, uint32(ad)+104))
	P = ca + O*20
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(P))) = 136
	goto a
u:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+43)))
	af = base.B2i32(cc != 1)
	goto v
w:
	if af != 0 {
		ai = r
		S = ae
		a5 = af
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+108))
	ce = *(*int32)(unsafe.Add(a, uint32(r)+112))
	Q = a1
	ag = base.B2i32(a1 < ce)
	goto x
y:
	a2 = cf
	goto z
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(q == 1) != 0 {
		goto aB
	}
	a4 = r
aC:
	cj = m.G1
	if cj == 0 {
		goto a
	}
	ah = a4
	goto B
aB:
	m.StepsLeft = b - 1
	ch = Fn1851(m, r, 180, e, t, f)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	ci = m.G1
	if ci == a3 {
		u = r
		v = Q
		w = e
		x = t
		y = Y
		z = ag
		A = Z
		B = F
		C = aa
		D = a3
		goto b
	}
	a4 = ch
	goto aC
C:
	*(*int32)(unsafe.Add(a, uint32(ah)+108)) = Q + 1
	cl = *(*int32)(unsafe.Add(a, uint32(ah)+104))
	R = cl + Q*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(R))) = 180
	goto a
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a7 = a6 + t*12
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+10)))
	j = a7
	k = a8
	s = base.B2i32(a8&32 == 0)
	l = a6
	goto F
G:
	if s != 0 {
		c = ai
		h = S
		T = e
		o = t
		goto S
	}
	co = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	n = co
	aj = base.B2i32(k&256 == 0)
	goto H
I:
	if aj != 0 {
		ak = S
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a9
	aB = a9
	goto J
K:
	m.StepsLeft = b - 1
	Fn1718(m, n, 16979842, N)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		u = n
		v = aB
		w = e
		x = aj
		y = j
		z = k
		A = s
		B = F
		C = l
		D = 2
		goto b
	}
	goto L
N:
	cu = k | 256
	*(*uint16)(unsafe.Add(a, uint32(j)+10)) = uint16(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(n)+56))
	ba = e + 1
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = ba
	aC = ba
	al = cv
	goto O
P:
	m.StepsLeft = b - 1
	Fn2452(m, n, ak, j, f)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		u = n
		v = ak
		w = aC
		x = al
		y = j
		z = k
		A = s
		B = F
		C = l
		D = 3
		goto b
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = al
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(j)+10)))
	cA = cz & 65279
	*(*uint16)(unsafe.Add(a, uint32(j)+10)) = uint16(cA)
	goto a
T:
	J = j
	av = k
	aw = s
	K = F
	bs = k
	goto aa
U:
	aD = 0
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bc == aD {
		U = aD
		goto f
	}
	am = bc
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(am)+55)))
	if cD&3 == 2 {
		goto aE
	}
	bd = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bd != 0 {
		am = bd
		goto aD
	}
	U = aD
f:
	be = -1
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(U)+52)))
	if bf == 0 {
		as = U
		at = s
		au = be
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aE = cE
	an = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*int16)(unsafe.Add(a, uint32(aE))))
	if cF == base.I32_extend16_s(o) {
		goto aG
	}
	aF = an + 1
	if bf != aF {
		aE = aE + 2
		an = aF
		goto aF
	}
	as = aF
	at = s
	au = be
	goto d
aE:
	U = am
	goto f
aG:
	as = an
	at = s
	au = an
	goto d
V:
	I = 0
	goto e
W:
	H = l + 46
	bi = bh
	bj = i
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(H-36))))
	ao = -1
	ap = 5
	aq = 1
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(H-24))))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(H-12))))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aH = int32(uint32(cG^ao)>>(uint(ap)%32))&aq + bi + int32(uint32(cH^ao)>>(uint(ap)%32))&aq + int32(uint32(cI^ao)>>(uint(ap)%32))&aq + int32(uint32(cJ^ao)>>(uint(ap)%32))&aq
	aI = bj + 4
	if aI != G-aG {
		H = H + 48
		bi = aH
		bj = aI
		goto aH
	}
	if aG == 0 {
		I = aH
		goto e
	}
	bk = aH
	bl = aI
	goto X
Z:
	ar = I
	V = I
	goto c
ab:
	bt = cB
	goto ac
ad:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(q == 4) != 0 {
		goto aI
	}
	aK = T
aJ:
	cR = m.G1
	if cR == 0 {
		ax = aK
		aM = J
		goto ah
	}
	aL = aK
	goto ae
aI:
	m.StepsLeft = b - 1
	cP = Fn1851(m, c, 95, T, K, f)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		u = c
		v = h
		w = T
		x = o
		y = J
		z = av
		A = aw
		B = K
		C = l
		D = 4
		goto b
	}
	aK = cP
	goto aJ
af:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = J + 1
	cT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	L = cT + J*20
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(L))) = 95
	bu = L
	goto ag
ai:
	W = o
	bw = ax
	goto aj
ak:
	bx = cU
	goto al
am:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(q == 5) != 0 {
		goto aK
	}
aL:
	goto an
aK:
	m.StepsLeft = b - 1
	Fn2473(m, c, h, W)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		u = c
		v = h
		w = ax
		x = W
		y = aM
		z = av
		A = aw
		B = K
		C = l
		D = 5
		goto b
	}
	goto aL
ao:
	ay = W
	bz = h
	goto ap
aq:
	bA = c0
	goto ar
as:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(q == 6) != 0 {
		goto aM
	}
	bC = c
aN:
	c7 = m.G1
	if c7 == 0 {
		goto a
	}
	aN = bC
	goto at
aM:
	bB = 0
	m.StepsLeft = b - 1
	c5 = Fn1851(m, c, 88, f, bB, bB)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		u = c
		v = h
		w = ax
		x = ay
		y = aM
		z = av
		A = aw
		B = K
		C = l
		D = 6
		goto b
	}
	bC = c5
	goto aN
au:
	*(*int32)(unsafe.Add(a, uint32(aN)+108)) = ay + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(aN)+104))
	az = c9 + ay*20
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(az))) = 88
	goto a
av:
	m.G0 = N + 16
	goto aw
}
func Fn2609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, dg, dh, di, dj, dk, d, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, i, e, G, bL, bM, au, bN, U, H, a6, l, n, dx int32
	var dy, dz, dA, dB, dC, dD, o, dE, bO, a7, bP, av, a8, V, dF, bQ int32
	var dG, dH, bR, a9, dI, bS, bT, dJ, dK, bU, bV, f, dL, bW, bX, q int32
	var ba, p, dM, dN, dO, bY, dP, bZ, b0, bb, bc, bd, dQ, dR, dS, dT int32
	var dU, dV, b1, dW, dX, aw, ax, dY, dZ, d0, d1, d2, d3, d4, d5, b2 int32
	var d6, d7, b3, d8, d9, ea, eb, ec, ed, ee, ef, b4, eg, eh, ei, be int32
	var b5, ej, b6, ak, c, ek, ay, el, bf, b7, b8, J, az, bg, em, b9 int32
	var en, eo, ca, bh, ep, cb, eq, er, cc, cd, h, es, bi, bj, ce, cf int32
	var cg, et, ch, bk, ci, cj, aA, bl, ck, eu, K, W, X, L, ev, ew int32
	var cl, ex, ey, cm, ez, Y, eA, eB, eC, N, eD, cn, eE, co, eF, eG int32
	var eH, eI, eJ, cp, eK, eL, Z, bm, eM, eN, eO, eP, eQ, eR, eS, bn int32
	var eT, eU, cq, eV, al, cr, cs, eW, ct, eX, eY, eZ, e0, e1, bo, e2 int32
	var cu, e3, j, bp, e4, e5, e6, e7, cv, e8, cw, bq, e9, cx, fa, fb int32
	var cy, cz, am, fc, cA, cB, cC, cD, fd, fe, ff, fg, fh, fi, cE, fj int32
	var fk, fl, fm, fn, fo, fp, cF, aa, br, bs, fq, cG, bt, fr, an, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, ab, cQ, aB, cR, aC, aD, r, O int32
	var P, fs, ft, cS, aE, aF, bu, aG, bv, Q, fu, bw, bx, cT, fv, fw int32
	var cU, by, cV, cW, cX, cY, bz, cZ, bA, bB, c0, aH, I, aI, aJ, R int32
	var bC, ao, aK, aL, c1, bD, ac, ap, fx, bE, bF, c2, fy, fz, c3, bG int32
	var c4, c5, bH, c6, c7, c8, bI, ad, ae, af, ag, ah, ai, aj, fA, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, fB, fC, aU, fD, fE, fF, bJ, fG, fH int32
	var fI, fJ, fK, c9, da, db, bK, fL, fM, aV, fN, fO, aq, aW, aX, aY int32
	var aZ, ar, a0, a1, a2, as, a3, a4, fP, dc, fQ, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, fR, fS, fT, fU, fV, fW, g, fX int32
	var fY, fZ int32
	var f0, dd, de, S, df, f1, T, at, a5, F int64
	_, _ = fH, fJ
	k = 0
	dg = m.G1
	if dg == 2 {
		goto j
	}
	i = l0
	e = l1
	G = l2
	bL = k
	bM = k
	au = k
	bN = k
	U = k
	H = k
	a6 = k
	l = k
	n = k
	dd = 0
k:
	dx = m.G1
	if dx == 2 {
		goto l
	}
	o = k
m:
	dE = m.G1
	if dE == 0 {
		goto n
	}
	av = bL
	a8 = bM
	V = bN
	S = dd
o:
	dF = m.G1
	if dF == 0 {
		goto p
	}
	a9 = a8
q:
	dI = m.G1
	bS = 0
	if base.B2i32(dI == bS)|base.B2i32(o == bS) != 0 {
		goto r
	}
	bU = a6
s:
	bV = a9
	f = bU
t:
	dL = m.G1
	if dL == 0 {
		goto u
	}
	q = av
	ba = bV
	p = V
v:
	dM = m.G1
	if dM == 0 {
		goto w
	}
	bc = ba
	bd = au
x:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
	b6 = bc
z:
	ak = bd
	c = b6
d:
	ek = m.G1
	if ek != 0 {
		goto A
	}
	ay = base.B2i32(e != 1)
B:
	el = m.G1
	if el == 0 {
		goto C
	}
	J = G
	az = q
	bg = ay
D:
	em = m.G1
	if em == 0 {
		goto E
	}
	bh = bg
F:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
	cc = U
H:
	cd = bh
	h = cc
I:
	es = m.G1
	if es == 0 {
		goto J
	}
	K = J
	W = az
	X = cd
	L = p
	T = S
K:
	ev = m.G1
	if ev == 0 {
		goto L
	}
M:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(o == 3) != 0 {
		goto N
	}
	cm = i
O:
	ez = m.G1
	if ez == 0 {
		goto P
	}
	Y = cm
Q:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(o == 4) != 0 {
		goto R
	}
	N = H
S:
	eD = m.G1
	if N != 0 {
		goto T
	}
	cn = 1
U:
	if cn != 0 {
		goto V
	}
W:
	fo = m.G1
	if fo == 0 {
		goto X
	}
	cK = K
	cL = W
	cM = X
	cN = h
	cO = l
	cP = n
Y:
	ab = Y
	cQ = cK
	aB = cL
	cR = cM
	aC = L
	aD = cN
	r = N
	O = cO
	P = cP
	at = T
Z:
	fs = m.G1
	if fs == 0 {
		goto aa
	}
	aM = e
	aN = cQ
	aO = aB
	aP = c
	aQ = cR
	aR = aC
	aS = aD
	aT = f
ab:
	fB = m.G1
	if fB == 0 {
		goto ac
	}
	aU = aM
ad:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(o == 6) != 0 {
		goto ae
	}
	bJ = aN
af:
	fG = m.G1
	if fG == 0 {
		goto ag
	}
	da = aU
ah:
	db = da
	bK = bJ
ai:
	fL = m.G1
	if fL == 0 {
		goto aj
	}
	aV = db
ak:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(o == 7) != 0 {
		goto al
	}
am:
	aq = ab
	aW = aV
	aX = bK
	aY = aO
	aZ = aP
	ar = aQ
	a0 = aR
	a1 = aS
	a2 = r
	as = aT
	a3 = O
	a4 = P
	a5 = at
f:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(o == 8) != 0 {
		goto an
	}
b:
	m.StepsLeft = b
	return
j:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 56
	dk = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+36))
	du = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+44))
	f0 = *(*int64)(unsafe.Add(a, uint32(d)+48))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = dl
	e = dw
	G = dm
	bL = dn
	bM = do
	au = dp
	bN = dq
	U = dr
	H = ds
	a6 = dt
	l = du
	n = dv
	dd = f0
	goto k
a:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = E
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = D
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = F
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 56
	m.StepsLeft = b
	return
l:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	o = dD
	goto m
n:
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(bO)+16)))
	de = int64(1) << (uint(base.I64_extend_i32_u(a7)) % 64) & -6148914691236517206
	if de != 0 {
		goto b
	}
	bP = 514
	av = a7
	a8 = base.B2i32(a7&bP != bP)
	V = bO
	S = de
	goto o
p:
	if a8 != 0 {
		goto ao
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+18)))
	dG = base.B2i32(bQ != 1)
	if bQ == 1 {
		dH = *(*int32)(unsafe.Add(a, uint32(V)+8))
		bV = dG
		f = dH
		goto t
	}
ao:
	bR = av & 1
	if bR != 0 {
		goto b
	}
	a9 = bR
	goto q
r:
	bT = 1
	m.StepsLeft = b - 1
	dJ = Fn1670(m, V, bT)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bT {
		s = i
		t = e
		u = G
		v = av
		w = a9
		x = au
		y = V
		z = U
		A = H
		B = a6
		C = l
		D = n
		F = S
		E = 0
		goto a
	}
	bU = dJ
	goto s
u:
	if f == 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW)+16)))
	q = bW
	ba = base.B2i32(bX&2 == 0)
	p = bX
	goto v
w:
	if ba != 0 {
		goto ap
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	if dN == 1 {
		dO = *(*int32)(unsafe.Add(a, uint32(q)+12))
		ak = au
		c = dO
		goto d
	}
ap:
	if p&16 != 0 {
		goto aq
	}
	b0 = 0
	bb = p & 1
	if bb != 0 {
		ak = bb
		c = b0
		goto d
	}
	bc = b0
	bd = bb
	goto x
aq:
	bY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dP = base.B2i32(p&1024 == 0)
	if p&1024 == 0 {
		ak = dP
		c = bY
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = bZ
	c = bY + bZ
	goto d
y:
	dR = m.G1
	if dR == 2 {
		goto ar
	}
	aw = q
	ax = 1
as:
	dY = m.G1
	dZ = m.G1
	if dZ == 2 {
		goto at
	}
	b2 = 0
au:
	if base.B2i32(dY == 0)|base.B2i32(b2 == 0) != 0 {
		goto av
	}
	b3 = ax
aw:
	d8 = m.G1
	if d8 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b5 = 1
	ej = m.G1
	if ej == b5 {
		s = i
		t = e
		u = G
		v = q
		w = bc
		x = bd
		y = p
		z = U
		A = H
		B = f
		C = l
		D = n
		F = S
		E = b5
		goto a
	}
	b6 = be
	goto z
ar:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(b1)))
	dX = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	aw = dW
	ax = dX
	goto as
ay:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aw
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = ax
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	be = 0
	goto g
at:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	b2 = d5
	goto au
av:
	m.StepsLeft = b - 1
	d6 = Fn1670(m, aw, ax)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto ay
	}
	b3 = d6
	goto aw
ax:
	if b3 != 0 {
		d9 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
		be = d9
		goto g
	}
	be = 0
	goto g
A:
	ay = ak
	goto B
C:
	if ay == 0 {
		goto az
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bf == 0 {
		goto b
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+16)))
	b8 = 514
	J = bf
	az = b7
	bg = base.B2i32(b7&b8 != b8)
	goto D
az:
	ab = i
	cQ = G
	aB = q
	cR = ay
	aC = p
	aD = U
	r = 17947652
	O = 1
	P = 17947648
	at = S
	goto Z
E:
	if bg != 0 {
		goto aA
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+18)))
	en = base.B2i32(b9 != 1)
	if b9 == 1 {
		eo = *(*int32)(unsafe.Add(a, uint32(J)+8))
		cd = en
		h = eo
		goto I
	}
aA:
	ca = az & 1
	if ca != 0 {
		goto b
	}
	bh = ca
	goto F
G:
	cb = 1
	m.StepsLeft = b - 1
	eq = Fn1670(m, J, cb)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == cb {
		s = i
		t = e
		u = J
		v = az
		w = c
		x = bh
		y = p
		z = U
		A = H
		B = f
		C = l
		D = n
		F = S
		E = 2
		goto a
	}
	cc = eq
	goto H
J:
	if h == 0 {
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bi == 0 {
		goto aB
	}
	bj = h
	ce = bi
	cf = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ce&255) < 192 {
		goto aD
	}
	ch = bj
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = ch + 1
	ci = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	if ci < -64 {
		ch = bk
		goto aE
	}
	cj = bk
	aA = ci
aF:
	bl = cf + 1
	if aA&255 != 0 {
		bj = cj
		ce = aA
		cf = bl
		goto aC
	}
	df = base.I64_extend_i32_u(bl) << 3
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	eu = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	f1 = int64(*(*int32)(unsafe.Add(a, uint32(eu)+128)))
	K = ck
	W = aA
	X = base.B2i32(df <= f1)
	L = bl
	T = df
	goto K
aB:
	aq = i
	aW = e
	aX = J
	aY = bi
	aZ = c
	ar = c
	a0 = p
	a1 = h
	a2 = H
	as = f
	a3 = l
	a4 = n
	a5 = S
	goto f
aD:
	cg = bj + 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	cj = cg
	aA = et
	goto aF
L:
	if X != 0 {
		Y = i
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 18
	goto M
N:
	cl = 1
	m.StepsLeft = b - 1
	ex = Fn1722(m, K, 16862260, -1, cl, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == cl {
		s = i
		t = e
		u = K
		v = W
		w = c
		x = X
		y = L
		z = h
		A = H
		B = f
		C = l
		D = n
		F = T
		E = 3
		goto a
	}
	cm = ex
	goto O
P:
	m.StepsLeft = b
	return
R:
	m.StepsLeft = b - 1
	eB = Fn1662(m, T)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		s = Y
		t = e
		u = K
		v = W
		w = c
		x = X
		y = L
		z = h
		A = H
		B = f
		C = l
		D = n
		F = T
		E = 4
		goto a
	}
	N = eB
	goto S
T:
	cn = eD
	goto U
V:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(o == 5) != 0 {
		goto aG
	}
aH:
	fn = m.G1
	if fn == 0 {
		goto aI
	}
	goto W
aG:
	co = 0
	eF = m.G1
	if eF == 2 {
		goto aJ
	}
	Z = Y
	bm = co
aK:
	eM = m.G1
	if eM == 2 {
		goto aL
	}
	bn = co
aM:
	eT = m.G1
	eU = m.G1
	if eU != 0 {
		goto aN
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+17)))
	al = cq
	cr = base.B2i32(eV&144 == 0)
aO:
	if cr != 0 {
		goto aP
	}
	cs = 1
aQ:
	if cs != 0 {
		goto aR
	}
aS:
	e0 = m.G1
	if e0 == 0 {
		goto aT
	}
aU:
	bo = al
aV:
	e2 = m.G1
	if e2 == 0 {
		goto aW
	}
	j = Z
	bp = bo
aX:
	e4 = m.G1
	if e4 == 0 {
		goto aY
	}
	bq = bp
aZ:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(bn == 1) != 0 {
		goto a0
	}
a1:
	fb = m.G1
	if fb == 0 {
		goto a2
	}
c:
	fm = m.G1
	if fm == 1 {
		s = Y
		t = e
		u = K
		v = W
		w = c
		x = X
		y = L
		z = h
		A = N
		B = f
		C = l
		D = n
		F = T
		E = 5
		goto a
	}
	goto aH
aJ:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 8
	eJ = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(cp)))
	eL = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	Z = eK
	bm = eL
	goto aK
h:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = cD
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cB
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cC
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 8
	goto c
aL:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bn = eS
	goto aM
aN:
	al = bm
	cr = bm
	goto aO
aP:
	cs = eT
	goto aQ
aR:
	eW = m.G1
	ct = 0
	if base.B2i32(eW == ct)|base.B2i32(bn == ct) != 0 {
		goto a3
	}
a4:
	eY = m.G1
	if eY == 0 {
		goto a5
	}
	goto aS
a3:
	m.StepsLeft = b - 1
	Fn1723(m, al)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		cB = Z
		cC = al
		cD = 0
		goto h
	}
	goto a4
a5:
	eZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	bo = eZ
	goto aV
aT:
	e1 = 1
	*(*uint16)(unsafe.Add(a, uint32(al)+16)) = uint16(e1)
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = 7
	cu = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+83)))
	j = cu
	bp = e3
	goto aX
aY:
	if bp != 0 {
		goto c
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+84)))
	if e5 != 0 {
		goto c
	}
	e6 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+83)) = uint8(e6)
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+220))
	if 0 < e7 {
		goto a6
	}
a7:
	cv = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+332)) = uint16(cv)
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+328))
	*(*int32)(unsafe.Add(a, uint32(j)+328)) = e8 + 1
	cw = *(*int32)(unsafe.Add(a, uint32(j)+288))
	if cw == cv {
		goto c
	}
	bq = cw
	goto aZ
a6:
	*(*int32)(unsafe.Add(a, uint32(j)+320)) = 1
	goto a7
a0:
	m.StepsLeft = b - 1
	Fn1718(m, bq, 16779097, 0)
	a = m.M
	b = m.StepsLeft
	cx = 1
	fa = m.G1
	if fa == cx {
		cB = j
		cC = bq
		cD = cx
		goto h
	}
	goto a1
a2:
	cy = *(*int32)(unsafe.Add(a, uint32(j)+288))
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = 7
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+164))
	if cz == 0 {
		goto c
	}
	am = cz
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 7
	fc = *(*int32)(unsafe.Add(a, uint32(am)+40))
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = fc + 1
	cA = *(*int32)(unsafe.Add(a, uint32(am)+164))
	if cA != 0 {
		am = cA
		goto a8
	}
	goto c
aI:
	m.StepsLeft = b
	return
X:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fp == 0 {
		goto a9
	}
	cF = N + L<<2
	aa = h
	br = 0
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = br << 2
	*(*int32)(unsafe.Add(a, uint32(N+bs))) = aa
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if uint32(fq) < 192 {
		goto bb
	}
	cG = aa
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = cG + 1
	fr = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	if fr < -64 {
		cG = bt
		goto bc
	}
	an = bt
bd:
	cH = bs + cF
	*(*int32)(unsafe.Add(a, uint32(cH))) = an - aa
	cI = br + 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cJ != 0 {
		aa = an
		br = cI
		goto ba
	}
	cK = cJ
	cL = bs
	cM = cH
	cN = an
	cO = cI
	cP = cF
	goto Y
a9:
	aq = Y
	aW = e
	aX = K
	aY = W
	aZ = c
	ar = c
	a0 = L
	a1 = h
	a2 = N
	as = f
	a3 = l
	a4 = n
	a5 = T
	goto f
bb:
	an = aa + 1
	goto bd
aa:
	ft = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if cS&1 == 0 {
		aH = aB
		I = c
		aI = aC
		aJ = aD
		R = f
		goto i
	}
	if c == 0 {
		aH = aB
		I = c
		aI = aC
		aJ = aD
		R = f
		goto i
	}
	aE = c
	aF = f
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = P
	aG = r
	bv = O
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(Q) <= uint32(aE) {
		goto bg
	}
bh:
	cX = 4
	cY = aG + cX
	bz = bv - 1
	if bz != 0 {
		bu = bu + cX
		aG = cY
		bv = bz
		goto bf
	}
	aH = cY
	I = aE
	aI = bz
	aJ = Q
	R = aF
i:
	bC = cS & 2
	if bC == 0 {
		goto bi
	}
	if I == 0 {
		goto bj
	}
	ao = I
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = P
	aL = r
	c1 = ao
	bD = O
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(ac) <= uint32(ao) {
		goto bm
	}
	bH = c1
bn:
	c6 = 4
	c7 = aK + c6
	c8 = aL + c6
	bI = bD - 1
	if bI != 0 {
		aK = c7
		aL = c8
		c1 = bH
		bD = bI
		goto bl
	}
	ad = c7
	ae = c8
	af = bH
	ag = ao
	ah = bI
	ai = ac
	aj = R
e:
	if e == 1 {
		aq = ab
		aW = e
		aX = ad
		aY = ae
		aZ = af
		ar = ag
		a0 = ah
		a1 = ai
		a2 = r
		as = aj
		a3 = O
		a4 = P
		a5 = at
		goto f
	}
	fA = *(*int32)(unsafe.Add(a, _consts[32]))
	aM = base.B2i32(fA == 0)
	aN = ad
	aO = ae
	aP = af
	aQ = ag
	aR = ah
	aS = ai
	aT = aj
	goto ab
bo:
	ad = c0
	ae = aG
	af = bB
	ag = bA
	ah = bv
	ai = Q
	aj = cZ
	goto e
bp:
	cZ = Q + aF
	bA = 0
	bB = aE - Q
	c0 = base.B2i32(bB == bA)
	if c0 == bA {
		aE = bB
		aF = cZ
		goto be
	}
	goto bo
bg:
	fu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if Q != 0 {
		goto bq
	}
br:
	cW = 0
bs:
	if cW == 0 {
		goto bp
	}
	goto bh
bq:
	bw = aF
	bx = fu
	cT = Q
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	cU = fv - fw
	if cU != 0 {
		cW = cU
		goto bs
	}
	by = 1
	cV = cT - by
	if cV != 0 {
		bw = bw + by
		bx = bx + by
		cT = cV
		goto bt
	}
	goto br
bi:
	ad = bC
	ae = aH
	af = I
	ag = I
	ah = aI
	ai = aJ
	aj = R
	goto e
bj:
	ad = bC
	ae = aH
	af = I
	ag = I
	ah = aI
	ai = aJ
	aj = R
	goto e
bu:
	ad = aK
	ae = aL
	af = ap
	ag = 0
	ah = bD
	ai = ac
	aj = R
	goto e
bv:
	if ap != 0 {
		ao = ap
		goto bk
	}
	goto bu
bm:
	ap = ao - ac
	fx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ac != 0 {
		goto bw
	}
bx:
	c5 = 0
by:
	if c5 == 0 {
		goto bv
	}
	bH = ap
	goto bn
bw:
	bE = R + ap
	bF = fx
	c2 = ac
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	c3 = fy - fz
	if c3 != 0 {
		c5 = c3
		goto by
	}
	bG = 1
	c4 = c2 - bG
	if c4 != 0 {
		bE = bE + bG
		bF = bF + bG
		c2 = c4
		goto bz
	}
	goto bx
ac:
	if aM != 0 {
		db = aM
		bK = aN
		goto ai
	}
	fC = *(*int32)(unsafe.Add(a, _consts[33]))
	aU = fC
	goto ad
ae:
	m.StepsLeft = b - 1
	fE = m.T0[aU].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		s = ab
		t = aU
		u = aN
		v = aO
		w = aP
		x = aQ
		y = aR
		z = aS
		A = r
		B = aT
		C = O
		D = P
		F = at
		E = 6
		goto a
	}
	bJ = fE
	goto af
ag:
	fH = 18705640
	fI = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = fI - bJ
	fJ = 18705676
	fK = *(*int32)(unsafe.Add(a, _consts[35]))
	c9 = fK - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = c9
	da = c9
	goto ah
aj:
	fM = *(*int32)(unsafe.Add(a, _consts[36]))
	aV = fM
	goto ak
al:
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		s = ab
		t = aV
		u = bK
		v = aO
		w = aP
		x = aQ
		y = aR
		z = aS
		A = r
		B = aT
		C = O
		D = P
		F = at
		E = 7
		goto a
	}
	goto am
an:
	dc = 1
	m.StepsLeft = b - 1
	Fn1793(m, aq, as, ar, dc, -1)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == dc {
		s = aq
		t = aW
		u = aX
		v = aY
		w = aZ
		x = ar
		y = a0
		z = a1
		A = a2
		B = as
		C = a3
		D = a4
		F = a5
		E = 8
		goto a
	}
	goto b
	goto b
}
func Fn2664(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c8, c9, da, db, dc, y, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, d, ai, bt, bu, a3, a4, a5, a6, a7, a8, dn, do, dp, dq, dr int32
	var ds, dt, e, du, bv, av, aw, dv, bw, a9, dw, bx, dx, dy, by, dz int32
	var bz, ba, bA, dA, bB, bC, bb, aj, S, c, T, f, g, h, dB, dC int32
	var ax, dD, dE, bD, dF, bE, dG, bF, ak, ay, dH, bG, dI, dJ, dK, bH int32
	var bI, dL, bJ, az, U, dM, aA, bK, bL, bM, bN, i, D, bO, bP, dN int32
	var bQ, al, E, dO, bR, dP, dQ, dR, aB, dS, bS, bT, dT, bU, bV, bc int32
	var dU, V, N, O, W, dV, bW, aC, bd, dW, bX, bY, bZ, be, j, aD int32
	var dX, b0, aE, X, dY, aF, b1, b2, b3, b4, k, F, b5, b6, dZ, b7 int32
	var am, G, d0, b8, d1, d2, d3, aG, d4, b9, ca, d5, cb, cc, bf, d6 int32
	var Y, Z, P, H, d7, cd, aH, aa, d8, aI, ce, cf, cg, ch, l, I int32
	var ci, cj, d9, ck, an, J, ea, cl, eb, ec, ed, aJ, ee, cm, cn, ef int32
	var co, cp, bg, eg, ab, ac, B, C, eh, cq, ao, aK, ei, cr, ej, ek int32
	var el, cs, ct, em, cu, ap, aq, en, cv, eo, ep, eq, cw, bh, er, bi int32
	var cx, cy, aL, aM, aN, cz, es, cA, aO, K, et, cB, cC, cD, cE, ad int32
	var cF, cG, aP, cH, Q, ar, eu, cI, cJ, aQ, aR, n, ev, ew, ex, aS int32
	var ey, ez, eA, cK, eB, eC, cL, cM, ae, eD, aT, eE, R, eF, aU, cN int32
	var cO, cP, cQ, cR, L, as, cS, cT, eG, cU, at, au, eH, cV, eI, eJ int32
	var eK, aV, eL, cW, cX, eM, cY, cZ, bj, eN, aW, eO, eP, c0, aX, af int32
	var ag, ah, eQ, aY, eR, aZ, c1, a0, bk, eS, eT, eU, c2, bl, a1, eV int32
	var a2, c3, c4, c5, c6, bm, bn, bo, bp, bq, br, bs, eW, c7, o, p int32
	var q, r, s, t, u, v, w, x, eX, eY, eZ, e0, e1, e2, z, e3 int32
	var e4, e5 int32
	A = 0
	c8 = m.G1
	if c8 == 2 {
		goto j
	}
	d = l0
	ai = l1
	bt = A
	bu = A
	a3 = A
	a4 = A
	a5 = A
	a6 = A
	a7 = A
	a8 = A
k:
	dn = m.G1
	if dn == 2 {
		goto l
	}
	e = A
m:
	du = m.G1
	if du == 0 {
		goto n
	}
	av = bt
	aw = bu
o:
	dv = m.G1
	if aw != 0 {
		goto p
	}
	bw = 1
q:
	a9 = 0
	dw = m.G1
	if base.B2i32(dw == a9)|base.B2i32(e == a9) != 0 {
		goto r
	}
	bx = a9
s:
	if bx != 0 {
		goto t
	}
	by = av
u:
	dz = m.G1
	if dz == 0 {
		goto v
	}
	ba = ai
	bA = a4
w:
	dA = m.G1
	if ba != 0 {
		goto x
	}
	bB = 1
y:
	if bB != 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
j:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 40
	dc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	de = *(*int32)(unsafe.Add(a, uint32(y)+8))
	df = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(y)+20))
	di = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(y)+36))
	dm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = dd
	ai = dm
	bt = de
	bu = df
	a3 = dg
	a4 = dh
	a5 = di
	a6 = dj
	a7 = dk
	a8 = dl
	goto k
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = x
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = w
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 40
	m.StepsLeft = b
	return
l:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	e = dt
	goto m
n:
	bv = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	av = bv
	aw = base.B2i32(bv == 0)
	goto o
p:
	bw = dv
	goto q
r:
	bx = bw
	goto s
t:
	m.StepsLeft = b - 1
	dx = Fn1837(m, d, av)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		o = ai
		p = av
		q = aw
		r = a3
		s = a4
		t = a5
		u = a6
		v = a7
		w = a8
		x = 0
		goto a
	}
	by = dx
	goto u
v:
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	ba = base.B2i32(bz == 0)
	bA = bz
	goto w
x:
	bB = dA
	goto y
z:
	bC = ba
	bb = by
	aj = aw
	S = a3
	c = bA
	T = a5
	f = a6
	g = a7
	h = a8
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = m.G1
	if dB == 0 {
		goto C
	}
	ax = bC
D:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
	bE = ax
F:
	dG = m.G1
	if dG == 0 {
		goto G
	}
	ak = bE
	ay = bb
H:
	dH = m.G1
	if ay != 0 {
		goto I
	}
	bG = 1
J:
	if bG != 0 {
		goto K
	}
	bI = ak
L:
	dL = m.G1
	if dL == 0 {
		goto M
	}
	az = bI
	U = ay
N:
	dM = m.G1
	if dM == 0 {
		goto O
	}
	bL = az
	bM = U
	bN = aj
P:
	i = bL
	D = bM
	bO = bN
	bP = S
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto R
	}
	al = bO
	E = bP
S:
	dO = m.G1
	if E != 0 {
		goto T
	}
	bR = 1
U:
	if bR != 0 {
		goto V
	}
	bT = al
W:
	dT = m.G1
	if dT == 0 {
		goto X
	}
	bV = bT
Y:
	bc = bV
Z:
	dU = m.G1
	if dU == 0 {
		goto aa
	}
	V = i
	N = D
	O = bc
	W = E
b:
	dV = m.G1
	if dV == 0 {
		goto ab
	}
	aC = V
	bd = W
ac:
	dW = m.G1
	if aC != 0 {
		goto ad
	}
	bX = 1
ae:
	if bX != 0 {
		goto af
	}
	cy = aC
	aL = N
	aM = O
	aN = bd
	cz = T
ag:
	es = m.G1
	if es == 0 {
		goto ah
	}
	aO = cy
	K = cz
ai:
	et = m.G1
	if et == 0 {
		goto aj
	}
	cD = aO
	cE = f
	ad = h
ak:
	cF = cD
	cG = aL
	aP = aM
	cH = aN
	Q = cE
	ar = g
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = m.G1
	if eu == 0 {
		goto am
	}
	aQ = cF
	aR = cG
	n = cH
an:
	ev = m.G1
	if ev == 0 {
		goto ao
	}
	aS = aQ
ap:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
	cK = aS
ar:
	eB = m.G1
	if eB == 0 {
		goto as
	}
	cL = aR
at:
	cM = cK
	ae = cL
au:
	eD = m.G1
	if eD != 0 {
		goto av
	}
	aT = base.B2i32(ae&8 == 0)
aw:
	eE = m.G1
	if eE == 0 {
		goto ax
	}
	cO = aT
	cP = ae
	cQ = aP
	cR = ar
ay:
	L = cO
	as = cP
	cS = cQ
	cT = cR
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if eG == 0 {
		goto aA
	}
	at = cS
	au = cT
aB:
	eH = m.G1
	cV = 0
	if au&base.B2i32(eH == cV) == cV {
		goto aC
	}
	cX = at
aD:
	eM = m.G1
	if eM == 0 {
		goto aE
	}
	cZ = cX
aF:
	bj = cZ
aG:
	eN = m.G1
	if eN == 0 {
		goto aH
	}
	aW = bj
e:
	eO = m.G1
	if eO == 0 {
		goto aI
	}
	c0 = as
aJ:
	aX = L
	af = c0
	ag = aW
	ah = au
f:
	eQ = m.G1
	if eQ != 0 {
		goto aK
	}
	aY = af & 2048
aL:
	eR = m.G1
	if eR == 0 {
		goto aM
	}
	a0 = aY
	bk = af
aN:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 10) != 0 {
		goto aO
	}
	c2 = a0
aP:
	bl = c2
	a1 = bk
g:
	eV = m.G1
	if eV == 0 {
		goto aQ
	}
	c5 = bl
	c6 = Q
aR:
	bm = c5
	bn = a1
	bo = ag
	bp = n
	bq = c6
	br = ah
	bs = ad
h:
	eW = m.G1
	if eW == 0 {
		goto aS
	}
i:
	goto A
C:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = dC
	goto D
E:
	m.StepsLeft = b - 1
	dE = Fn2153(m, d, ax)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dF = m.G1
	if dF == bD {
		o = ax
		p = bb
		q = aj
		r = S
		s = c
		t = T
		u = f
		v = g
		w = h
		x = bD
		goto a
	}
	bE = dE
	goto F
G:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = bF
	ay = base.B2i32(bF == 0)
	goto H
I:
	bG = dH
	goto J
K:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 2) != 0 {
		goto aT
	}
	bH = ak
aU:
	bI = bH
	goto L
aT:
	m.StepsLeft = b - 1
	dJ = Fn1837(m, d, ak)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		o = ak
		p = ay
		q = aj
		r = S
		s = c
		t = T
		u = f
		v = g
		w = h
		x = 2
		goto a
	}
	bH = dJ
	goto aU
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = base.B2i32(bJ == 0)
	U = bJ
	goto N
O:
	if az != 0 {
		V = az
		N = U
		O = aj
		W = S
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	bK = base.B2i32(aA <= 0)
	if aA <= 0 {
		V = aA
		N = U
		O = bK
		W = S
		goto b
	}
	bL = aA
	bM = U + 8
	bN = bK
	goto P
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	al = bQ
	E = base.B2i32(bQ == 0)
	goto S
T:
	bR = dO
	goto U
V:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(e == 3) != 0 {
		goto aV
	}
	aB = al
aW:
	dS = m.G1
	if dS == 0 {
		goto aX
	}
	bT = aB
	goto W
aV:
	m.StepsLeft = b - 1
	dQ = Fn1837(m, d, al)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		o = i
		p = D
		q = al
		r = E
		s = c
		t = T
		u = f
		v = g
		w = h
		x = 3
		goto a
	}
	aB = dQ
	goto aW
aX:
	if aB != 0 {
		V = i
		N = D
		O = aB
		W = E
		goto b
	}
	bS = base.B2i32(1 < i)
	if 1 < i {
		bc = bS
		goto Z
	}
	V = i
	N = D
	O = bS
	W = E
	goto b
X:
	bU = base.B2i32(i < 2)
	if i < 2 {
		V = i
		N = D
		O = bU
		W = E
		goto b
	}
	bV = bU
	goto Y
aa:
	i = i - 1
	D = D + 16
	bO = bc
	bP = E
	goto Q
ab:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = base.B2i32(bW == 0)
	bd = bW
	goto ac
ad:
	bX = dW
	goto ae
af:
	bY = aC
	bZ = N
	be = O
	j = bd
	aD = T
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = m.G1
	if dX == 0 {
		goto aZ
	}
	aE = bY
	X = bZ
a0:
	dY = m.G1
	if dY == 0 {
		goto a1
	}
	b2 = aE
	b3 = X
	b4 = be
a2:
	k = b2
	F = b3
	b5 = b4
	b6 = aD
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = m.G1
	if dZ == 0 {
		goto a4
	}
	am = b5
	G = b6
a5:
	d0 = m.G1
	if G != 0 {
		goto a6
	}
	b8 = 1
a7:
	if b8 != 0 {
		goto a8
	}
	ca = am
a9:
	d5 = m.G1
	if d5 == 0 {
		goto ba
	}
	cc = ca
bb:
	bf = cc
bc:
	d6 = m.G1
	if d6 == 0 {
		goto bd
	}
	Y = k
	Z = F
	P = bf
	H = G
c:
	d7 = m.G1
	if d7 == 0 {
		goto be
	}
	aH = Y
	aa = Z
bf:
	d8 = m.G1
	if d8 == 0 {
		goto bg
	}
	cf = aH
	cg = aa
	ch = P
bh:
	l = cf
	I = cg
	ci = ch
	cj = H
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = m.G1
	if d9 == 0 {
		goto bj
	}
	an = ci
	J = cj
bk:
	ea = m.G1
	if J != 0 {
		goto bl
	}
	cl = 1
bm:
	if cl != 0 {
		goto bn
	}
	cn = an
bo:
	ef = m.G1
	if ef == 0 {
		goto bp
	}
	cp = cn
bq:
	bg = cp
br:
	eg = m.G1
	if eg == 0 {
		goto bs
	}
	ab = l
	ac = I
	B = bg
	C = J
d:
	eh = m.G1
	if eh == 0 {
		goto bt
	}
	ao = ab
	aK = ac
bu:
	ei = m.G1
	if aK != 0 {
		goto bv
	}
	cr = 1
bw:
	if cr != 0 {
		goto bx
	}
	ct = ao
by:
	em = m.G1
	if em == 0 {
		goto bz
	}
	ap = ct
	aq = aK
bA:
	en = m.G1
	if aq != 0 {
		goto bB
	}
	cv = 1
bC:
	if cv != 0 {
		goto bD
	}
	bh = ap
bE:
	er = m.G1
	if er == 0 {
		goto bF
	}
	cx = j
bG:
	cy = bh
	aL = aq
	aM = B
	aN = cx
	cz = C
	goto ag
aZ:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = base.B2i32(b0 == 0)
	X = b0
	goto a0
a1:
	if aE != 0 {
		Y = aE
		Z = X
		P = be
		H = aD
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	b1 = base.B2i32(aF <= 0)
	if aF <= 0 {
		Y = aF
		Z = X
		P = b1
		H = aD
		goto c
	}
	b2 = aF
	b3 = X + 8
	b4 = b1
	goto a2
a4:
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	am = b7
	G = base.B2i32(b7 == 0)
	goto a5
a6:
	b8 = d0
	goto a7
a8:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(e == 4) != 0 {
		goto bH
	}
	aG = am
bI:
	d4 = m.G1
	if d4 == 0 {
		goto bJ
	}
	ca = aG
	goto a9
bH:
	m.StepsLeft = b - 1
	d2 = Fn1837(m, d, am)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		o = k
		p = F
		q = am
		r = j
		s = c
		t = G
		u = f
		v = g
		w = h
		x = 4
		goto a
	}
	aG = d2
	goto bI
bJ:
	if aG != 0 {
		Y = k
		Z = F
		P = aG
		H = G
		goto c
	}
	b9 = base.B2i32(1 < k)
	if 1 < k {
		bf = b9
		goto bc
	}
	Y = k
	Z = F
	P = b9
	H = G
	goto c
ba:
	cb = base.B2i32(k < 2)
	if k < 2 {
		Y = k
		Z = F
		P = cb
		H = G
		goto c
	}
	cc = cb
	goto bb
bd:
	k = k - 1
	F = F + 16
	b5 = bf
	b6 = G
	goto a3
be:
	cd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aH = base.B2i32(cd == 0)
	aa = cd
	goto bf
bg:
	if aH != 0 {
		ab = aH
		ac = aa
		B = P
		C = H
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	ce = base.B2i32(aI <= 0)
	if aI <= 0 {
		ab = aI
		ac = aa
		B = ce
		C = H
		goto d
	}
	cf = aI
	cg = aa + 8
	ch = ce
	goto bh
bj:
	ck = *(*int32)(unsafe.Add(a, uint32(I)))
	an = ck
	J = base.B2i32(ck == 0)
	goto bk
bl:
	cl = ea
	goto bm
bn:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 5) != 0 {
		goto bK
	}
	aJ = an
bL:
	ee = m.G1
	if ee == 0 {
		goto bM
	}
	cn = aJ
	goto bo
bK:
	m.StepsLeft = b - 1
	ec = Fn1837(m, d, an)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		o = l
		p = I
		q = an
		r = j
		s = c
		t = J
		u = f
		v = g
		w = h
		x = 5
		goto a
	}
	aJ = ec
	goto bL
bM:
	if aJ != 0 {
		ab = l
		ac = I
		B = aJ
		C = J
		goto d
	}
	cm = base.B2i32(1 < l)
	if 1 < l {
		bg = cm
		goto br
	}
	ab = l
	ac = I
	B = cm
	C = J
	goto d
bp:
	co = base.B2i32(l < 2)
	if l < 2 {
		ab = l
		ac = I
		B = co
		C = J
		goto d
	}
	cp = co
	goto bq
bs:
	l = l - 1
	I = I + 16
	ci = bg
	cj = J
	goto bi
bt:
	cq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = cq
	aK = base.B2i32(cq == 0)
	goto bu
bv:
	cr = ei
	goto bw
bx:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 6) != 0 {
		goto bN
	}
	cs = ao
bO:
	ct = cs
	goto by
bN:
	m.StepsLeft = b - 1
	ek = Fn1837(m, d, ao)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		o = ao
		p = aK
		q = B
		r = j
		s = c
		t = C
		u = f
		v = g
		w = h
		x = 6
		goto a
	}
	cs = ek
	goto bO
bz:
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = cu
	aq = base.B2i32(cu == 0)
	goto bA
bB:
	cv = en
	goto bC
bD:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 7) != 0 {
		goto bP
	}
	cw = ap
bQ:
	bh = cw
	goto bE
bP:
	m.StepsLeft = b - 1
	ep = Fn1837(m, d, ap)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		o = ap
		p = aq
		q = B
		r = j
		s = c
		t = C
		u = f
		v = g
		w = h
		x = 7
		goto a
	}
	cw = ep
	goto bQ
bF:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bi != 0 {
		bY = bh
		bZ = aq
		be = B
		j = bi
		aD = C
		goto aY
	}
	cx = bi
	goto bG
ah:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = base.B2i32(cA == 0)
	K = cA
	goto ai
aj:
	if aO != 0 {
		bm = aO
		bn = aL
		bo = aM
		bp = aN
		bq = f
		br = g
		bs = h
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(K)))
	cC = base.B2i32(cB <= 0)
	if cB <= 0 {
		bm = cC
		bn = aL
		bo = aM
		bp = aN
		bq = f
		br = g
		bs = h
		goto h
	}
	cD = cC
	cE = 0
	ad = K + 8
	goto ak
am:
	cI = ad + Q*48
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI)+13)))
	aQ = base.B2i32(cJ&4 == 0)
	aR = cJ
	n = cI
	goto an
ao:
	if aQ != 0 {
		cM = aQ
		ae = aR
		goto au
	}
	ew = *(*int32)(unsafe.Add(a, uint32(n)+44))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aS = ex
	goto ap
aq:
	m.StepsLeft = b - 1
	ez = Fn2153(m, d, aS)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		o = aS
		p = aR
		q = aP
		r = n
		s = c
		t = K
		u = Q
		v = ar
		w = ad
		x = 8
		goto a
	}
	cK = ez
	goto ar
as:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(n)+13)))
	cL = eC
	goto at
av:
	aT = cM
	goto aw
ax:
	if aT != 0 {
		aX = aT
		af = ae
		ag = aP
		ah = ar
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+32))
	eF = base.B2i32(R == 0)
	if R == 0 {
		aX = eF
		af = ae
		ag = R
		ah = ar
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	cN = base.B2i32(aU <= 0)
	if aU <= 0 {
		aX = aU
		af = ae
		ag = R
		ah = cN
		goto f
	}
	cO = aU
	cP = R + 8
	cQ = R
	cR = cN
	goto ay
aA:
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	at = cU
	au = base.B2i32(cU == 0)
	goto aB
aC:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 9) != 0 {
		goto bR
	}
	aV = at
bS:
	eL = m.G1
	if eL == 0 {
		goto bT
	}
	cX = aV
	goto aD
bR:
	m.StepsLeft = b - 1
	eJ = Fn1837(m, d, at)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		o = L
		p = as
		q = at
		r = n
		s = c
		t = K
		u = Q
		v = au
		w = ad
		x = 9
		goto a
	}
	aV = eJ
	goto bS
bT:
	if aV != 0 {
		aW = aV
		goto e
	}
	cW = base.B2i32(1 < L)
	if 1 < L {
		bj = cW
		goto aG
	}
	aW = cW
	goto e
aE:
	cY = base.B2i32(L < 2)
	if L < 2 {
		aW = cY
		goto e
	}
	cZ = cY
	goto aF
aH:
	L = L - 1
	as = as + 16
	cS = bj
	cT = au
	goto az
aI:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(n)+13)))
	c0 = eP
	goto aJ
aK:
	aY = aX
	goto aL
aM:
	if aY != 0 {
		bl = aY
		a1 = af
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+40))
	c1 = base.B2i32(aZ == 0)
	if aZ == 0 {
		bl = aZ
		a1 = c1
		goto g
	}
	a0 = aZ
	bk = c1
	goto aN
aO:
	m.StepsLeft = b - 1
	eT = Fn1837(m, d, a0)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		o = a0
		p = bk
		q = ag
		r = n
		s = c
		t = K
		u = Q
		v = ah
		w = ad
		x = 10
		goto a
	}
	c2 = eT
	goto aP
aQ:
	a2 = Q + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	c4 = base.B2i32(a2 < c3)
	if a2 < c3 {
		cF = c4
		cG = a1
		aP = ag
		cH = n
		Q = a2
		ar = ah
		goto al
	}
	c5 = c4
	c6 = a2
	goto aR
aS:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if c7 != 0 {
		bC = bm
		bb = bn
		aj = bo
		S = bp
		c = c7
		T = K
		f = bq
		g = br
		h = bs
		goto B
	}
	goto i
	goto i
}
func Fn2776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cF, cG, cH, cI, cJ, w, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, a2, e, H, a3, I, bO, a4, a5, a6, a7, cU, cV, cW, cX, cY int32
	var cZ, c0, f, c1, c2, bP, aq, c, c3, c4, ar, c5, bQ, bR, c6, c7 int32
	var bS, c8, g, c9, d, u, da, db, X, O, P, dc, dd, J, Y, de int32
	var df, Q, dg, z, a8, bT, a9, D, R, i, as, dh, Z, bU, di, dj int32
	var bV, ba, bb, dk, bc, dl, dm, bW, aa, h, dn, bX, at, K, do, au int32
	var av, dp, bY, bZ, dq, bd, be, bf, bg, dr, b0, ds, dt, b1, aw, ax int32
	var v, du, dv, ay, az, E, dw, dx, dy, F, dz, dA, aA, b2, dB, b3 int32
	var dC, dD, dE, dF, ab, dG, b4, dH, aB, dI, dJ, dK, b5, bh, aC, dL int32
	var dM, ac, aD, ad, dN, dO, dP, aE, dQ, dR, dS, dT, dU, dV, aF, aG int32
	var aH, aI, aJ, aK, dW, dX, dY, b6, bi, ae, G, A, B, C, dZ, d0 int32
	var af, d1, t, d2, d3, aL, d4, aM, d5, b7, aN, d6, bj, S, b8, b9 int32
	var ca, cb, bk, cc, cd, ce, bl, cf, cg, d7, ag, ch, d8, aO, bm, d9 int32
	var ea, eb, aP, ec, ci, cj, ah, ai, L, ed, aQ, ee, bn, x, ef, ck int32
	var eg, aR, eh, aS, ei, cl, aT, ej, bo, T, cm, cn, co, cp, bp, cq int32
	var cr, cs, bq, ct, cu, ek, aj, cv, br, cw, ak, al, am, bs, el, em int32
	var en, an, eo, aU, aV, aW, ao, ep, eq, cx, bt, bu, bv, aX, er, cy int32
	var cz, es, et, cA, aY, U, bw, V, eu, bx, ev, aZ, W, ew, ex, a0 int32
	var ey, ez, eA, by, eB, eC, eD, eE, eF, cB, cC, cD, bz, eG, eH, a1 int32
	var eI, eJ, bA, bB, bC, ap, bD, bE, bF, eK, eL, eM, eN, j, k, l int32
	var n, o, p, q, r, s, eO, eP, eQ, eR, eS, eT, y, eU, eV, eW int32
	var eX, eY, bG, eZ, e0, bH, e1, e2, bI, e3, cE, e4, bJ int64
	var bK, bL, bM, bN float64
	_, _ = eC, eE
	N = 0
	cF = m.G1
	if cF == 2 {
		goto w
	}
	a2 = l0
	e = l1
	H = l2
	a3 = l3
	I = l4
	bO = N
	a4 = N
	a5 = N
	a6 = N
	a7 = N
x:
	cU = m.G1
	if cU == 2 {
		goto y
	}
	f = N
z:
	c1 = m.G1
	if c1 == 0 {
		goto A
	}
	aq = a3
	c = bO
B:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	ar = a2
D:
	c5 = m.G1
	bQ = 0
	if base.B2i32(c5 == bQ)|base.B2i32(f == bQ) != 0 {
		goto E
	}
	bS = ar
F:
	c8 = m.G1
	if c8 == 0 {
		goto d
	}
	g = bS
G:
	c9 = m.G1
	if c9 == 0 {
		goto H
	}
	a9 = aq
	D = a4
	R = a5
	i = a6
	as = a7
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	ba = a9
	bb = as
K:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
	bW = ba
M:
	aa = bW
	h = bb
i:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	at = aa
	K = I
O:
	do = m.G1
	if do == 0 {
		goto P
	}
	bf = at
	bg = D
Q:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 2) != 0 {
		goto R
	}
	b1 = R
S:
	aw = bf
	ax = bg
	v = b1
j:
	du = m.G1
	if du == 0 {
		goto T
	}
	ay = aw
	az = K
	E = ax
U:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	F = az
W:
	dz = m.G1
	dA = m.G1
	if dA != 0 {
		goto X
	}
	aA = base.B2i32(F != 25)
Y:
	if aA != 0 {
		goto Z
	}
	b2 = 1
aa:
	if b2 != 0 {
		goto ab
	}
ac:
	dE = m.G1
	if dE == 0 {
		goto ad
	}
	ab = aA
ae:
	dG = m.G1
	if dG == 0 {
		goto af
	}
ag:
	dH = m.G1
	if dH == 0 {
		goto ah
	}
	aB = ab
ai:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 5) != 0 {
		goto aj
	}
	b5 = F
ak:
	bh = aB
	aC = b5
al:
	dL = m.G1
	if dL == 0 {
		goto am
	}
	ac = bh
	aD = aC
	ad = E
an:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 6) != 0 {
		goto ao
	}
	aE = aD
ap:
	dQ = m.G1
	if dQ == 0 {
		goto aq
	}
	aF = g
	aG = ac
	aH = aE
	aI = ad
	aJ = v
	aK = i
ar:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 7) != 0 {
		goto as
	}
	b6 = aH
at:
	bi = aF
	ae = aG
	G = b6
	A = aI
	B = aJ
	C = aK
n:
	dZ = m.G1
	if dZ == 0 {
		goto au
	}
	af = bi
av:
	d1 = m.G1
	if d1 == 0 {
		goto aw
	}
	aO = af
	bm = ae
ax:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 8) != 0 {
		goto ay
	}
	aP = G
az:
	ec = m.G1
	if ec == 0 {
		goto aA
	}
	cj = aP
aB:
	ah = aO
	ai = bm
	L = cj
k:
	ed = m.G1
	if ed == 0 {
		goto aC
	}
	ak = ah
	al = e
	am = ai
	bs = L
aD:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 9) != 0 {
		goto aE
	}
	an = bs
aF:
	eo = m.G1
	if eo == 0 {
		goto aG
	}
	aU = ak
	aV = al
	aW = am
	ao = an
o:
	ep = m.G1
	if ep == 0 {
		goto aH
	}
	cx = ao
aI:
	bt = aU
	bu = aV
	bv = aW
	aX = cx
aJ:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 10) != 0 {
		goto aK
	}
aL:
	et = m.G1
	if et != 0 {
		goto aM
	}
	cA = 0
aN:
	aY = bt
	U = bu
	bw = bv
	V = cA
p:
	eu = m.G1
	if eu == 0 {
		goto aO
	}
	aZ = aY
	W = bw
aP:
	ew = m.G1
	if ew == 0 {
		goto aQ
	}
	a0 = aZ
aR:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 11) != 0 {
		goto aS
	}
	by = U
aT:
	eB = m.G1
	if eB == 0 {
		goto aU
	}
	cC = a0
aV:
	cD = cC
	bz = by
aW:
	eG = m.G1
	if eG == 0 {
		goto aX
	}
	a1 = cD
aY:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 12) != 0 {
		goto aZ
	}
a0:
	bA = a1
	bB = bz
	bC = W
	ap = V
	bD = A
	bE = B
	bF = C
q:
	eK = m.G1
	if eK|ap == 0 {
		goto d
	}
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 13) != 0 {
		goto a1
	}
d:
	eN = m.G1
	if eN == 0 {
		goto a2
	}
a3:
	m.StepsLeft = b
	return
w:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 40
	cJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(w)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a2 = cK
	e = cT
	H = cL
	a3 = cM
	I = cN
	bO = cO
	a4 = cP
	a5 = cQ
	a6 = cR
	a7 = cS
	goto x
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = s
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = r
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 40
	m.StepsLeft = b
	return
y:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	f = c0
	goto z
A:
	c2 = m.G0
	bP = c2 - 112
	m.G0 = bP
	aq = base.B2i32(a3 == 3)
	c = bP
	goto B
C:
	if aq != 0 {
		g = a2
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 1
	c4 = *(*int32)(unsafe.Add(a, uint32(H)))
	ar = c4
	goto D
E:
	bR = 1
	m.StepsLeft = b - 1
	c6 = Fn1722(m, ar, 16972473, -1, bR, -1)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == bR {
		j = ar
		k = e
		l = aq
		n = I
		o = a4
		p = a5
		q = a6
		r = a7
		s = 0
		goto a
	}
	bS = c6
	goto F
H:
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if u&36 != 0 {
		goto a4
	}
	if u&8 != 0 {
		goto a5
	}
	if u&18 == 0 {
		goto a6
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if da == 0 {
		O = u
		P = u
		goto l
	}
	m.StepsLeft = b - 1
	eY = Fn1668(m, d)
	a = m.M
	b = m.StepsLeft
	db = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	bG = eY
	X = db
r:
	if bG < 0 {
		J = X
		goto c
	}
	O = X & 65535
	P = X
l:
	if O&36 != 0 {
		goto a7
	}
	if O&8 != 0 {
		goto a8
	}
	if O&18 == 0 {
		J = P
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc == 0 {
		J = P
		goto c
	}
	m.StepsLeft = b - 1
	e0 = Fn1668(m, d)
	a = m.M
	b = m.StepsLeft
	bH = e0
s:
	if 2147483646 < bH {
		goto a9
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	J = dd
c:
	if J&36 != 0 {
		goto ba
	}
	Y = J & 65535
	if Y&8 != 0 {
		goto bb
	}
	if Y&18 == 0 {
		Q = Y
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if de == 0 {
		Q = Y
		goto m
	}
	m.StepsLeft = b - 1
	e2 = Fn1668(m, d)
	a = m.M
	b = m.StepsLeft
	bI = e2
t:
	if bI < 0 {
		goto bc
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	Q = df
m:
	if Q&36 != 0 {
		goto bd
	}
	if Q&8 != 0 {
		goto be
	}
	cE = 0
	if Q&18 == 0 {
		bJ = cE
		goto u
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dg == 0 {
		bJ = cE
		goto u
	}
	m.StepsLeft = b - 1
	e4 = Fn1668(m, d)
	a = m.M
	b = m.StepsLeft
	bJ = e4
u:
	z = base.I32_wrap_i64(bJ)
b:
	a8 = 0
	base.MemoryFill(m, c+44, a8, int32(68))
	bT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a9 = a8
	D = bT
	R = 0
	i = z
	as = base.B2i32(bT == a8)
	goto I
a4:
	eX = *(*int64)(unsafe.Add(a, uint32(d)))
	bG = eX
	X = u
	goto r
a5:
	bK = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bK, float64(-9.223372036854775e+18)) != 0 {
		goto bf
	}
	if base.F64_gt(bK, float64(9.223372036854775e+18)) != 0 {
		goto bg
	}
	bG = base.I64_trunc_sat_f64_s(bK)
	X = u
	goto r
bf:
	J = u
	goto c
bg:
	O = u
	P = u
	goto l
a6:
	O = u
	P = u
	goto l
a7:
	eZ = *(*int64)(unsafe.Add(a, uint32(d)))
	bH = eZ
	goto s
a8:
	bL = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bL, float64(-9.223372036854775e+18)) != 0 {
		J = P
		goto c
	}
	if base.F64_gt(bL, float64(9.223372036854775e+18)) == 0 {
		bH = base.I64_trunc_sat_f64_s(bL)
		goto s
	}
	z = 2147483647
	goto b
a9:
	z = 2147483647
	goto b
ba:
	e1 = *(*int64)(unsafe.Add(a, uint32(d)))
	bI = e1
	goto t
bb:
	bM = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bM, float64(-9.223372036854775e+18)) != 0 {
		goto bh
	}
	if base.F64_gt(bM, float64(9.223372036854775e+18)) != 0 {
		Q = Y
		goto m
	}
	bI = base.I64_trunc_sat_f64_s(bM)
	goto t
bh:
	z = -1
	goto b
bc:
	z = -1
	goto b
bd:
	e3 = *(*int64)(unsafe.Add(a, uint32(d)))
	z = base.I32_wrap_i64(e3)
	goto b
be:
	bN = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bN, float64(-9.223372036854775e+18)) != 0 {
		goto bi
	}
	if base.F64_gt(bN, float64(9.223372036854775e+18)) != 0 {
		goto bj
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bN))
	goto b
bi:
	z = 0
	goto b
bj:
	z = -1
	goto b
J:
	if as != 0 {
		aa = a9
		h = as
		goto i
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	bU = 514
	if Z&bU != bU {
		goto bk
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(D)+18)))
	if di == 1 {
		dj = *(*int32)(unsafe.Add(a, uint32(D)+8))
		aa = dj
		h = Z
		goto i
	}
bk:
	bV = 0
	if Z&1 != 0 {
		aa = bV
		h = Z
		goto i
	}
	ba = bV
	bb = Z
	goto K
L:
	bc = 1
	m.StepsLeft = b - 1
	dl = Fn1670(m, D, bc)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == bc {
		j = g
		k = e
		l = ba
		n = I
		o = D
		p = R
		q = i
		r = bb
		s = bc
		goto a
	}
	bW = dl
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aa
	bX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	at = base.B2i32(bX == 0)
	K = bX
	goto O
P:
	if at != 0 {
		aw = at
		ax = D
		v = R
		goto j
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(K)+16)))
	av = 514
	dp = base.B2i32(au&av != av)
	if au&av != av {
		bd = dp
		goto v
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+18)))
	bZ = base.B2i32(bY != 1)
	if bY != 1 {
		bd = bZ
		goto v
	}
	dq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aw = au
	ax = bZ
	v = dq
	goto j
v:
	be = au & 1
	if be != 0 {
		aw = be
		ax = bd
		v = R
		goto j
	}
	bf = be
	bg = bd
	goto Q
R:
	b0 = 1
	m.StepsLeft = b - 1
	ds = Fn1670(m, K, b0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == b0 {
		j = g
		k = e
		l = bf
		n = K
		o = bg
		p = R
		q = i
		r = h
		s = 2
		goto a
	}
	b1 = ds
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	dv = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ay = c + 60
	az = c - -64
	E = dv
	goto U
V:
	m.StepsLeft = b - 1
	dx = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, i, ay, az)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		j = g
		k = e
		l = ay
		n = az
		o = E
		p = v
		q = i
		r = h
		s = 3
		goto a
	}
	F = dx
	goto W
X:
	aA = ay
	goto Y
Z:
	b2 = dz
	goto aa
ab:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 4) != 0 {
		goto bl
	}
bm:
	dD = m.G1
	if dD == 0 {
		goto d
	}
	goto ac
bl:
	b3 = 1
	m.StepsLeft = b - 1
	Fn1793(m, H, 17012021, -1, b3, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == b3 {
		j = g
		k = e
		l = aA
		n = F
		o = E
		p = v
		q = i
		r = h
		s = 4
		goto a
	}
	goto bm
ad:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ab = base.B2i32(dF == 0)
	goto ae
af:
	if ab != 0 {
		bA = g
		bB = e
		bC = ab
		ap = F
		bD = E
		bE = v
		bF = i
		goto q
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b4
	goto ag
ah:
	if F != 0 {
		bh = ab
		aC = F
		goto al
	}
	aB = c + 68
	goto ai
aj:
	m.StepsLeft = b - 1
	dJ = Fn2993(m, g, e, i, aB)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		j = g
		k = e
		l = aB
		n = F
		o = E
		p = v
		q = i
		r = h
		s = 5
		goto a
	}
	b5 = dJ
	goto ak
am:
	if aC != 0 {
		bi = g
		ae = bh
		G = aC
		A = E
		B = v
		C = i
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+88))
	ac = c + 40
	aD = c + 36
	ad = dM
	goto an
ao:
	m.StepsLeft = b - 1
	dO = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, i, ac, aD)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = g
		k = e
		l = ac
		n = aD
		o = ad
		p = v
		q = i
		r = h
		s = 6
		goto a
	}
	aE = dO
	goto ap
aq:
	if aE != 0 {
		bi = g
		ae = ac
		G = aE
		A = ad
		B = v
		C = i
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+92))
	aF = dV
	aG = dR
	aH = dS
	aI = dT
	aJ = dU
	aK = c + 44
	goto ar
as:
	m.StepsLeft = b - 1
	dX = m.T0[aF].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, aG, aH, aI, aJ, aK, 1265)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		j = aF
		k = e
		l = aG
		n = aH
		o = aI
		p = aJ
		q = aK
		r = h
		s = 7
		goto a
	}
	b6 = dX
	goto at
au:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	af = base.B2i32(d0 == 0)
	goto av
aw:
	if af != 0 {
		ah = af
		ai = ae
		L = G
		goto k
	}
	if G != 0 {
		ah = af
		ai = ae
		L = G
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d2 = base.B2i32(t == 0)
	if t == 0 {
		ah = d2
		ai = t
		L = G
		goto k
	}
	if t&3 == 0 {
		S = t
		goto e
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if d3 == 0 {
		goto bn
	}
	aL = t + 1
	if aL&3 == 0 {
		S = aL
		goto e
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if d4 == 0 {
		ag = aL
		goto f
	}
	aM = t + 2
	if aM&3 == 0 {
		S = aM
		goto e
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if d5 == 0 {
		ag = aM
		goto f
	}
	b7 = 3
	aN = t + b7
	if aN&b7 == 0 {
		S = aN
		goto e
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if d6 == 0 {
		ag = aN
		goto f
	}
	bj = t + 4
	if bj&3 != 0 {
		ag = bj
		goto f
	}
	S = bj
e:
	b8 = S - 5
	b9 = S - 4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = 4
	cb = b8 + ca
	bk = b9 + ca
	cc = *(*int32)(unsafe.Add(a, uint32(bk)))
	cd = -2139062144
	if (16843008-cc|cc)&cd == cd {
		b8 = cb
		b9 = bk
		goto bo
	}
	ce = cb
	bl = bk
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = 1
	cg = ce + cf
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if d7 != 0 {
		ce = cg
		bl = bl + cf
		goto bp
	}
	ag = cg
f:
	ch = ag - t
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d8
	aO = c + 16
	bm = t
	goto ax
bn:
	ch = 0
	goto bq
ay:
	m.StepsLeft = b - 1
	ea = Fn1682(m, 16811070, aO)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		j = aO
		k = e
		l = bm
		n = G
		o = A
		p = B
		q = C
		r = h
		s = 8
		goto a
	}
	aP = ea
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aP
	if aP != 0 {
		goto br
	}
	ci = 7
bs:
	cj = ci
	goto aB
br:
	ci = 0
	goto bs
aC:
	if L != 0 {
		aU = ah
		aV = e
		aW = ai
		ao = L
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ee = base.B2i32(aQ == 0)
	if aQ == 0 {
		aU = ee
		aV = e
		aW = aQ
		ao = L
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+100))
	x = aQ + bn
	ef = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ck = ef - bn
	if ck < 0 {
		goto bt
	}
	br = ck
bu:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	ak = cw
	al = bn
	am = br
	bs = x
	goto aD
bt:
	if x&3 == 0 {
		T = x
		goto g
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if eg == 0 {
		goto bv
	}
	aR = x + 1
	if aR&3 == 0 {
		T = aR
		goto g
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if eh == 0 {
		aj = aR
		goto h
	}
	aS = x + 2
	if aS&3 == 0 {
		T = aS
		goto g
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if ei == 0 {
		aj = aS
		goto h
	}
	cl = 3
	aT = x + cl
	if aT&cl == 0 {
		T = aT
		goto g
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if ej == 0 {
		aj = aT
		goto h
	}
	bo = x + 4
	if bo&3 != 0 {
		aj = bo
		goto h
	}
	T = bo
g:
	cm = T - 5
	cn = T - 4
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = 4
	cp = cm + co
	bp = cn + co
	cq = *(*int32)(unsafe.Add(a, uint32(bp)))
	cr = -2139062144
	if (16843008-cq|cq)&cr == cr {
		cm = cp
		cn = bp
		goto bw
	}
	cs = cp
	bq = bp
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 1
	cu = cs + ct
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if ek != 0 {
		cs = cu
		bq = bq + ct
		goto bx
	}
	aj = cu
h:
	cv = aj - x
by:
	br = cv
	goto bu
bv:
	cv = 0
	goto by
aE:
	m.StepsLeft = b - 1
	em = Fn1682(m, 16811070, c)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		j = ak
		k = al
		l = am
		n = bs
		o = A
		p = B
		q = C
		r = h
		s = 9
		goto a
	}
	an = em
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = an
	if an != 0 {
		bt = ak
		bu = al
		bv = am
		aX = an
		goto aJ
	}
	aY = ak
	U = al
	bw = am
	V = 7
	goto p
aH:
	if ao != 0 {
		aY = aU
		U = aV
		bw = aW
		V = ao
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cx = eq
	goto aI
aK:
	cy = -1
	cz = 1
	m.StepsLeft = b - 1
	Fn1793(m, H, aX, cy, cz, cy)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == cz {
		j = bt
		k = bu
		l = bv
		n = aX
		o = A
		p = B
		q = C
		r = h
		s = 10
		goto a
	}
	goto aL
aM:
	cA = aX
	goto aN
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bx == 0 {
		bA = aY
		bB = U
		bC = bx
		ap = V
		bD = A
		bE = B
		bF = C
		goto q
	}
	ev = *(*int32)(unsafe.Add(a, _consts[32]))
	aZ = base.B2i32(ev == 0)
	W = bx
	goto aP
aQ:
	if aZ != 0 {
		cD = aZ
		bz = U
		goto aW
	}
	ex = *(*int32)(unsafe.Add(a, _consts[33]))
	a0 = ex
	goto aR
aS:
	m.StepsLeft = b - 1
	ez = m.T0[a0].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		j = a0
		k = U
		l = W
		n = V
		o = A
		p = B
		q = C
		r = h
		s = 11
		goto a
	}
	by = ez
	goto aT
aU:
	eC = 18705640
	eD = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = eD - by
	eE = 18705676
	eF = *(*int32)(unsafe.Add(a, _consts[35]))
	cB = eF - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = cB
	cC = cB
	goto aV
aX:
	eH = *(*int32)(unsafe.Add(a, _consts[36]))
	a1 = eH
	goto aY
aZ:
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		j = a1
		k = bz
		l = W
		n = V
		o = A
		p = B
		q = C
		r = h
		s = 12
		goto a
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn2995(m, H, ap)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		j = bA
		k = bB
		l = bC
		n = ap
		o = bD
		p = bE
		q = bF
		r = h
		s = 13
		goto a
	}
	goto d
a2:
	m.G0 = c + 112
	goto a3
}
func Fn2912(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, el, em, en, eo, ep, k, eq, er, es, et, eu, ev, ew, ex, ey int32
	var e, b, f, b4, b5, b6, Q, R, b7, ez, eA, eB, eC, eD, eE, eF int32
	var y, eG, eH, b8, eI, eJ, ao, S, V, n, eK, eL, eM, aZ, a0, eN int32
	var b9, eO, eP, eQ, a1, ca, cb, cc, a2, cd, ce, ap, eR, a3, cf, aq int32
	var cg, a4, ar, as, eS, ch, eT, eU, eV, a5, a6, ci, cj, W, h, z int32
	var D, eW, eX, eY, eZ, o, p, a7, ck, cl, cm, a8, cn, X, co, at int32
	var cp, a9, cq, cr, ba, au, cs, ct, cu, cv, cw, cx, e0, cy, q, e1 int32
	var av, e2, r, e3, e4, e5, cz, cA, cB, bb, cC, e6, cD, bc, e7, e8 int32
	var e9, aw, cE, bd, cF, cG, cH, fa, fb, be, bf, bg, cI, cJ, fc, Y int32
	var fd, Z, fe, cK, ff, cL, bh, fg, g, cM, bi, cN, cO, cP, cQ, s int32
	var bj, cR, cS, cT, bk, cU, aa, cV, ax, cW, bl, cX, cY, bm, ay, cZ int32
	var c0, c1, c2, c3, fh, c4, fi, az, aA, c5, c6, i, bn, bo, fj, c7 int32
	var aB, c8, c9, t, bp, da, db, dc, bq, dd, ab, de, aC, df, br, dg int32
	var dh, bs, aD, di, dj, dk, dl, dm, dn, fk, do, u, fl, ac, aE, aF int32
	var dp, bt, dq, dr, ds, bu, bv, aG, bw, bx, fm, fn, fo, dt, du, by int32
	var bz, bA, fp, aH, fq, d, ad, ae, E, fr, fs, dv, dw, ft, fu, fv int32
	var af, A, dx, bB, dy, fw, fx, dz, fy, dA, fz, fA, dB, ag, dC, dD int32
	var bC, dE, dF, bD, fB, bE, dG, bF, aI, B, F, ah, fC, fD, dH, fE int32
	var fF, ai, aj, fG, dI, fH, fI, fJ, bG, fK, dJ, bH, fL, fM, fN, aJ int32
	var fO, fP, dK, bI, bJ, fQ, fR, aK, bK, aL, ak, aM, fS, dL, aN, al int32
	var fT, fU, aO, fV, fW, aP, fX, fY, fZ, bL, f0, f1, dM, f2, f3, dN int32
	var dO, dP, dQ, bM, f4, f5, aQ, f6, f7, dR, dS, f8, aR, bN, bO, f9 int32
	var bP, bQ, j, ga, v, bR, dT, dU, dV, bS, dW, am, dX, aS, dY, bT int32
	var dZ, d0, bU, aT, d1, d2, d3, d4, d5, d6, gb, d7, w, bV, bW, gc int32
	var gd, aU, ge, x, gf, gg, gh, d8, d9, ea, bX, eb, gi, ec, bY, gj int32
	var gk, gl, aV, ed, bZ, ee, ef, eg, gm, gn, b0, b1, b2, eh, ei, gp int32
	var an, gq, G, H, I, J, K, L, N, O, gr, gs, gt, gu, gv, gw int32
	var l, gx, gy, gz int32
	var gA, T, gB, gC, ej, b3, aW, aX, U, ek, aY, P int64
	_, _, _ = fx, f1, f2
	C = 0
	el = m.G1
	if el == 2 {
		goto t
	}
	e = l0
	b = l1
	f = l2
	b4 = C
	b5 = C
	b6 = C
	Q = C
	R = C
	b7 = C
	T = 0
u:
	ez = m.G1
	if ez == 2 {
		goto v
	}
	y = C
w:
	eG = m.G1
	if eG == 0 {
		goto x
	}
	ao = b4
	S = b5
	V = b6
	n = b7
y:
	eK = m.G1
	if eK == 0 {
		goto z
	}
	a0 = ao
A:
	eN = m.G1
	b9 = 0
	if base.B2i32(eN == b9)|base.B2i32(y == b9) != 0 {
		goto B
	}
C:
	eP = m.G1
	if eP == 0 {
		goto D
	}
	cb = a0
	cc = S
E:
	a2 = cb
	cd = cc
	ce = V
	ap = Q
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eR = m.G1
	if eR == 0 {
		goto G
	}
	a4 = a2
	ar = cd
	as = ce
H:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(y == 1) != 0 {
		goto I
	}
J:
	eU = m.G1
	if eU == 0 {
		goto K
	}
	ci = a4
	cj = ap
L:
	W = ci
	h = ar
	z = as
	D = cj
g:
	eW = m.G1
	if eW == 0 {
		goto M
	}
	Z = W
N:
	fe = m.G1
	if Z != 0 {
		goto O
	}
	cK = 1
P:
	if cK == 0 {
		aK = Z
		bK = h
		aL = z
		ak = D
		aM = R
		aY = T
		goto m
	}
	ff = m.G1
	if ff == 0 {
		goto Q
	}
	bu = Z
	bv = h
	aG = z
	bw = D
	bx = R
	b3 = T
R:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(y == 2) != 0 {
		goto S
	}
T:
	fo = m.G1
	if fo == 0 {
		bV = e
		bW = f
		goto U
	}
	dt = bu
	du = bv
	by = aG
	bz = bw
	bA = bx
	aW = b3
V:
	fp = m.G1
	if fp == 0 {
		goto W
	}
	bF = dt
	aI = du
	B = by
	F = bz
	ah = bA
X:
	fC = m.G1
	if fC == 0 {
		goto Y
	}
	ai = bF
	aj = aI
	U = aW
Z:
	fG = m.G1
	if ai != 0 {
		goto aa
	}
	dI = 1
ab:
	if dI != 0 {
		goto ac
	}
	bH = ai
ad:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(y == 4) != 0 {
		goto ae
	}
	aJ = aj
af:
	fO = m.G1
	if fO != 0 {
		goto ag
	}
	if aJ == 0 {
		aR = e
		bN = f
		bO = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(U)
	fP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dK = fP
ah:
	bI = aJ
	ek = U
	bJ = dK
ai:
	fQ = m.G1
	if fQ == 0 {
		goto aj
	}
	aK = bJ
	bK = bI
	aL = B
	ak = F
	aM = ah
	aY = ek
m:
	fS = m.G1
	if fS == 0 {
		goto ak
	}
	aN = e
	al = bK
al:
	fT = m.G1
	if fT == 0 {
		goto am
	}
	aO = aN
an:
	fV = m.G1
	if fV == 0 {
		goto ao
	}
	aP = aO
ap:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(y == 5) != 0 {
		goto aq
	}
	bL = aP
ar:
	f0 = m.G1
	if f0 == 0 {
		goto as
	}
	dO = bL
	dP = f
at:
	dQ = dO
	bM = dP
au:
	f4 = m.G1
	if f4 == 0 {
		goto av
	}
	aQ = dQ
aw:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(y == 6) != 0 {
		goto ax
	}
ay:
	dR = aQ
	dS = bM
az:
	f8 = m.G1
	if f8 == 0 {
		goto aA
	}
	aR = dR
	bN = dS
	bO = ak
n:
	f9 = m.G1
	if f9 == 0 {
		goto aB
	}
aC:
	bP = aR
	bQ = bN
	j = bO
o:
	ga = m.G1
	if ga == 0 {
		goto aD
	}
aE:
	bV = bP
	bW = bQ
U:
	gc = m.G1
	if gc == 0 {
		goto aF
	}
e:
	gq = m.G1
	if gq == 0 {
		goto aG
	}
aH:
	m.StepsLeft = c
	return
t:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 44
	ep = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(k)))
	er = *(*int32)(unsafe.Add(a, uint32(k)+8))
	es = *(*int32)(unsafe.Add(a, uint32(k)+12))
	et = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ew = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ex = *(*int32)(unsafe.Add(a, uint32(k)+32))
	gA = *(*int64)(unsafe.Add(a, uint32(k)+36))
	ey = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = eq
	b = ey
	f = er
	b4 = es
	b5 = et
	b6 = eu
	Q = ev
	R = ew
	b7 = ex
	T = gA
	goto u
f:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = O
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = P
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 44
	m.StepsLeft = c
	return
v:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	y = eF
	goto w
x:
	eH = m.G0
	b8 = eH - 16
	m.G0 = b8
	eI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = base.B2i32(eJ == 0)
	S = eI
	V = 1
	n = b8
	goto y
z:
	if ao != 0 {
		W = ao
		h = S
		z = V
		D = Q
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	aZ = base.B2i32(eM <= S)
	if aZ != 0 {
		a0 = aZ
		goto A
	}
	W = aZ
	h = S
	z = 0
	D = Q
	goto g
B:
	m.StepsLeft = c - 1
	Fn2894(m, e, b)
	a = m.M
	c = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		G = e
		H = f
		I = a0
		J = S
		K = V
		L = Q
		N = R
		P = T
		O = 0
		goto f
	}
	goto C
D:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if eQ != 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a1 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	if ca != 0 {
		cb = a1
		cc = ca
		goto E
	}
	W = a1
	h = 4
	z = V
	D = Q
	goto g
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	cf = base.B2i32(a3 < 5)
	aq = 4
	cg = base.B2i32(aq < a3)
	if aq < a3 {
		W = cg
		h = aq
		z = cf
		D = ap
		goto g
	}
	a4 = cg
	ar = aq
	as = cf
	goto H
I:
	m.StepsLeft = c - 1
	Fn2894(m, e, b)
	a = m.M
	c = m.StepsLeft
	ch = 1
	eT = m.G1
	if eT == ch {
		G = e
		H = f
		I = a4
		J = ar
		K = as
		L = ap
		N = R
		P = T
		O = ch
		goto f
	}
	goto J
K:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if eV != 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a5 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a6 != 0 {
		a2 = a5
		cd = ar
		ce = as
		ap = a6
		goto F
	}
	ci = a5
	cj = a6
	goto L
M:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if !(h < eX) {
		fd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		Z = fd & 1
		goto N
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	o = h + eZ
	p = n + 8
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= a7 {
		goto aI
	}
	ck = 255
	cl = a7 & ck
	cm = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	a8 = cm & ck
	if 0 <= cm {
		goto aJ
	}
	cn = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	X = (cn&127 | cl<<14) & 2080895
	if 0 <= cn {
		goto aK
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	at = (a8<<14 | co&127) & 2080895
	if 0 <= co {
		goto aL
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	a9 = cp | X<<14
	cq = base.I32_extend8_s(cp)
	if 0 <= cq {
		goto aM
	}
	cr = int32(*(*int8)(unsafe.Add(a, uint32(o)+5)))
	ba = cr&255 | at<<14
	au = at | X<<7
	if 0 <= cr {
		goto aN
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(o)+6)))
	ct = cs&255 | a9<<14
	if 0 <= cs {
		goto aO
	}
	cv = int32(*(*int8)(unsafe.Add(a, uint32(o)+7)))
	cw = cv&255 | ba<<14
	cx = ct & 2080895
	if 0 <= cv {
		goto aP
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	cy = 15
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cw<<8&532709120|(e0|cx<<(uint(cy)%32))) | base.I64_extend_i32_u(int32(uint32(cq)>>3)&cy|au<<4)<<32
	q = 9
a:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(q + h)
	gB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	gC = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gB + gC
	e1 = m.G0
	av = e1 - 16
	m.G0 = av
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if e2 == 0 {
		goto aQ
	}
aR:
	m.G0 = av + 16
	goto e
aI:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(a7) & 255
	q = 1
	goto a
aJ:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cl<<7&16256 | a8)
	q = 2
	goto a
aK:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(X | a8<<7&16256)
	q = 3
	goto a
aL:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(at | X<<7)
	q = 4
	goto a
aM:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(a9|at<<7) | base.I64_extend_i32_u(int32(uint32(X)>>18))<<32
	q = 5
	goto a
aN:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(ba|a9<<7&266354560) | base.I64_extend_i32_u(int32(uint32(au)>>18))<<32
	q = 6
	goto a
aO:
	cu = 7
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(ct&-266354561|ba<<(uint(cu)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(au)>>11))<<32
	q = cu
	goto a
aP:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cw&-266354561|cx<<7) | base.I64_extend_i32_u(int32(uint32(au)>>4))<<32
	q = 8
	goto a
aQ:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+68))
	if e4 == 1 {
		goto aS
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	aw = e9 + r
	cE = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	bd = cE & 255
	if 0 <= cE {
		goto aT
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(aw)+1)))
	cG = cF & 255
	if 0 <= cF {
		goto aU
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(aw)+2)))
	if 0 <= cH {
		goto aV
	}
	m.StepsLeft = c - 1
	fa = Fn2895(m, aw, av+8)
	a = m.M
	c = m.StepsLeft
	fb = *(*int32)(unsafe.Add(a, uint32(av)+8))
	be = fa
	bf = fb & 2147483647
p:
	bg = bf
	cI = be + r
aW:
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = int32(uint32(bg) >> (uint(cJ) % 32))
	fc = bg & cJ
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(fc)
	Y = cI
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(Y)
	goto aR
aS:
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(e5)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if cz < cB {
		goto aX
	}
	bb = cB
aY:
	if bb <= r {
		goto aZ
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cA)))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(cC+r))))
	if e6 != 0 {
		goto a0
	}
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(cD)
	bc = r + cD
	if bb <= bc {
		goto q
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bc+cC))))
	if e7 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	Y = r + 2
	goto h
aX:
	bb = cz
	goto aY
aZ:
	Y = r
	goto h
a0:
	Y = r
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Y = bc
	goto h
aT:
	bg = bd
	cI = r + 1
	goto aW
aU:
	be = 2
	bf = bd<<7&16256 | cG
	goto p
aV:
	be = 3
	bf = cG<<7&16256 | bd<<14&2080768 | cH
	goto p
O:
	cK = fe
	goto P
Q:
	if z != 0 {
		dt = Z
		du = h
		by = z
		bz = D
		bA = R
		aW = T
		goto V
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(cL)))
	fg = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	g = bh + fg
	cM = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	bi = cM & 255
	if 0 <= cM {
		az = bi
		aA = g
		goto k
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	cO = cN & 255
	if 0 <= cN {
		goto a1
	}
	cP = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if 0 <= cP {
		goto a2
	}
	s = n + 8
	bj = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= bj {
		goto a3
	}
	cR = 255
	cS = bj & cR
	cT = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	bk = cT & cR
	if 0 <= cT {
		goto a4
	}
	cU = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	aa = (cU&127 | cS<<14) & 2080895
	if 0 <= cU {
		goto a5
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	ax = (bk<<14 | cV&127) & 2080895
	if 0 <= cV {
		goto a6
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bl = cW | aa<<14
	cX = base.I32_extend8_s(cW)
	if 0 <= cX {
		goto a7
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	bm = cY&255 | ax<<14
	ay = ax | aa<<7
	if 0 <= cY {
		goto a8
	}
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	c0 = cZ&255 | bl<<14
	if 0 <= cZ {
		goto a9
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	c2 = c1&255 | bm<<14
	c3 = c0 & 2080895
	if 0 <= c1 {
		goto ba
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	c4 = 15
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(c2<<8&532709120|(fh|c3<<(uint(c4)%32))) | base.I64_extend_i32_u(int32(uint32(cX)>>3)&c4|ay<<4)<<32
b:
	fi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = fi & 2147483647
	aA = g
k:
	c5 = 0
	c6 = base.B2i32(az == h)
	if c6 == c5 {
		goto bb
	}
	dp = c6
	bt = h
	dq = c5
	dr = aA
	ds = bh
bc:
	ej = base.I64_extend_i32_s(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
	bu = dp
	bv = bt
	aG = dq
	bw = dr
	bx = ds
	b3 = ej
	goto R
a1:
	az = cO | bi<<7&16256
	aA = g
	goto k
a2:
	cQ = cO << 7 & 16256
	az = cP | (cQ | bi<<14&2080768)
	aA = cQ
	goto k
a3:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bj) & 255
	goto b
a4:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(cS<<7&16256 | bk)
	goto b
a5:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(aa | bk<<7&16256)
	goto b
a6:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(ax | aa<<7)
	goto b
a7:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bl|ax<<7) | base.I64_extend_i32_u(int32(uint32(aa)>>18))<<32
	goto b
a8:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bm|bl<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ay)>>18))<<32
	goto b
a9:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(c0&-266354561|bm<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ay)>>11))<<32
	goto b
ba:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(c2&-266354561|c3<<7) | base.I64_extend_i32_u(int32(uint32(ay)>>4))<<32
	goto b
bb:
	i = h + bh
	bn = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	bo = bn & 255
	fj = base.B2i32(0 <= bn)
	if 0 <= bn {
		ac = 1
		aE = bo
		aF = fj
		goto l
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	aB = c7 & 255
	if 0 <= c7 {
		goto bd
	}
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	if 0 <= c8 {
		goto be
	}
	t = n + 8
	bp = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= bp {
		goto bf
	}
	da = 255
	db = bp & da
	dc = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	bq = dc & da
	if 0 <= dc {
		goto bg
	}
	dd = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	ab = (dd&127 | db<<14) & 2080895
	if 0 <= dd {
		goto bh
	}
	de = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	aC = (bq<<14 | de&127) & 2080895
	if 0 <= de {
		goto bi
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	br = df | ab<<14
	dg = base.I32_extend8_s(df)
	if 0 <= dg {
		goto bj
	}
	dh = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	bs = dh&255 | aC<<14
	aD = aC | ab<<7
	if 0 <= dh {
		goto bk
	}
	di = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	dj = di&255 | br<<14
	if 0 <= di {
		goto bl
	}
	dl = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	dm = dl&255 | bs<<14
	dn = dj & 2080895
	if 0 <= dl {
		goto bm
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	do = 15
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(dm<<8&532709120|(fk|dn<<(uint(do)%32))) | base.I64_extend_i32_u(int32(uint32(dg)>>3)&do|aD<<4)<<32
	u = 9
c:
	fl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = u
	aE = fl & 2147483647
	aF = aB
l:
	dp = ac
	bt = ac + h
	dq = aE
	dr = aF
	ds = i
	goto bc
bd:
	ac = 2
	aE = aB | bo<<7&16256
	aF = aB
	goto l
be:
	c9 = aB << 7 & 16256
	ac = 3
	aE = c9 | bo<<14&2080768 | c8
	aF = c9
	goto l
bf:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bp) & 255
	u = 1
	goto c
bg:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(db<<7&16256 | bq)
	u = 2
	goto c
bh:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(ab | bq<<7&16256)
	u = 3
	goto c
bi:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(aC | ab<<7)
	u = 4
	goto c
bj:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(br|aC<<7) | base.I64_extend_i32_u(int32(uint32(ab)>>18))<<32
	u = 5
	goto c
bk:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bs|br<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aD)>>18))<<32
	u = 6
	goto c
bl:
	dk = 7
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(dj&-266354561|bs<<(uint(dk)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aD)>>11))<<32
	u = dk
	goto c
bm:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(dm&-266354561|dn<<7) | base.I64_extend_i32_u(int32(uint32(aD)>>4))<<32
	u = 8
	goto c
S:
	m.StepsLeft = c - 1
	Fn2914(m, e, b, aG)
	a = m.M
	c = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		G = e
		H = f
		I = bu
		J = bv
		K = aG
		L = bw
		N = bx
		P = b3
		O = 2
		goto f
	}
	goto T
W:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	d = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = d
	if d == 0 {
		aK = aH
		bK = d
		aL = by
		ak = bz
		aM = bA
		aY = aW
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae == 0 {
		goto bn
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if fr == 1 {
		goto bo
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	af = E + (ae ^ -1)
	A = fv + af<<1
	if A <= 127 {
		goto bp
	}
	if 16384 <= uint32(A) {
		goto bq
	}
	if af != 0 {
		goto br
	}
bs:
	fy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dA = d + fy
	fz = A & 127
	*(*uint8)(unsafe.Add(a, uint32(dA)+1)) = uint8(fz)
	fA = int32(uint32(A)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(fA)
	dB = 2
bt:
	ag = E + dB - 1
i:
	dC = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(dC)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
bn:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dD
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dE = 40
	dF = d + dE
	bD = dF + ad
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	fB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bE = fB - ad - dE
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	if ad == dD {
		bP = e
		bQ = f
		j = bD
		goto o
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bF = base.B2i32(uint32(dG) < uint32(ad))
	aI = dG
	B = ad
	F = bD
	ah = dF
	goto X
bo:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if fs == 0 {
		ag = E
		goto i
	}
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(E+d))) = uint8(dv)
	dw = E + 1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if ft != dv {
		fu = 0
		*(*uint8)(unsafe.Add(a, uint32(dw+d))) = uint8(fu)
		ag = E + 2
		goto i
	}
	ag = dw
	goto i
bp:
	*(*uint8)(unsafe.Add(a, uint32(ae+d))) = uint8(A)
	ag = E
	goto i
bq:
	if uint32(A) < 268435456 {
		goto bu
	}
	dx = 5
bv:
	if uint32(A) < 2097152 {
		goto bw
	}
	bB = dx
bx:
	if af != 0 {
		goto by
	}
bz:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	fx = Fn2073(m, d+fw, base.I64_extend_i32_u(A))
	a = m.M
	c = m.StepsLeft
	dB = bB
	goto bt
bu:
	dx = 4
	goto bv
bw:
	bB = 3
	goto bx
by:
	dy = ae + d
	base.MemoryCopy(m, dy+bB, dy+1, af)
	goto bz
br:
	dz = ae + d
	base.MemoryCopy(m, dz+2, dz+1, af)
	goto bs
Y:
	if bF == 0 {
		goto bA
	}
	if aI != 0 {
		goto bB
	}
	dH = 64
bC:
	aX = base.I64_extend_i32_s(dH)
bD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aX) < uint64(base.I64_extend_i32_u(B)) {
		aX = aX << 1
		goto bD
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fF = *(*int32)(unsafe.Add(a, _consts[27]))
	ai = fF
	aj = fE
	U = aX
	goto Z
bA:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bI = fD
	ek = aW
	bJ = 0
	goto ai
bB:
	dH = aI
	goto bC
aa:
	dI = fG
	goto ab
ac:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(y == 3) != 0 {
		goto bE
	}
	bG = ai
bF:
	fK = m.G1
	if bG != 0 {
		goto bG
	}
	dJ = 1
bH:
	if dJ == 0 {
		aR = e
		bN = f
		bO = F
		goto n
	}
	bH = bG
	goto ad
bE:
	m.StepsLeft = c - 1
	fI = Fn1661(m)
	a = m.M
	c = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		G = e
		H = f
		I = ai
		J = aj
		K = B
		L = F
		N = ah
		P = U
		O = 3
		goto f
	}
	bG = fI
	goto bF
bG:
	dJ = fK
	goto bH
ae:
	m.StepsLeft = c - 1
	fM = Fn1665(m, aj, U)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		G = e
		H = f
		I = bH
		J = aj
		K = B
		L = F
		N = ah
		P = U
		O = 4
		goto f
	}
	aJ = fM
	goto af
ag:
	dK = bH
	goto ah
aj:
	if B != 0 {
		goto bI
	}
bJ:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B + fR
	bP = e
	bQ = f
	j = F
	goto o
bI:
	base.MemoryCopy(m, bJ+bI, ah, B)
	goto bJ
ak:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = base.B2i32(dL == 0)
	al = dL
	goto al
am:
	if aN != 0 {
		dR = aN
		dS = f
		goto az
	}
	fU = *(*int32)(unsafe.Add(a, _consts[32]))
	aO = base.B2i32(fU == 0)
	goto an
ao:
	if aO != 0 {
		dQ = aO
		bM = f
		goto au
	}
	fW = *(*int32)(unsafe.Add(a, _consts[33]))
	aP = fW
	goto ap
aq:
	m.StepsLeft = c - 1
	fY = m.T0[aP].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	c = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		G = aP
		H = f
		I = aK
		J = al
		K = aL
		L = ak
		N = aM
		P = aY
		O = 5
		goto f
	}
	bL = fY
	goto ar
as:
	f1 = 18705640
	dM = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = dM - bL
	f2 = 18705676
	f3 = *(*int32)(unsafe.Add(a, _consts[35]))
	dN = f3 - 1
	*(*int32)(unsafe.Add(a, _consts[35])) = dN
	dO = dN
	dP = dM
	goto at
av:
	f5 = *(*int32)(unsafe.Add(a, _consts[36]))
	aQ = f5
	goto aw
ax:
	m.StepsLeft = c - 1
	m.T0[aQ].(func(*base.Module, int32))(m, al)
	a = m.M
	c = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		G = aQ
		H = bM
		I = aK
		J = al
		K = aL
		L = ak
		N = aM
		P = aY
		O = 6
		goto f
	}
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto e
aB:
	*(*int32)(unsafe.Add(a, uint32(aR)+44)) = 7
	goto aC
aD:
	v = b + 88
	bR = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= bR {
		goto bK
	}
	dT = 255
	dU = bR & dT
	dV = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	bS = dV & dT
	if 0 <= dV {
		goto bL
	}
	dW = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	am = (dW&127 | dU<<14) & 2080895
	if 0 <= dW {
		goto bM
	}
	dX = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	aS = (bS<<14 | dX&127) & 2080895
	if 0 <= dX {
		goto bN
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bT = dY | am<<14
	dZ = base.I32_extend8_s(dY)
	if 0 <= dZ {
		goto bO
	}
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(j)+5)))
	bU = d0&255 | aS<<14
	aT = aS | am<<7
	if 0 <= d0 {
		goto bP
	}
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	d2 = d1&255 | bT<<14
	if 0 <= d1 {
		goto bQ
	}
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(j)+7)))
	d5 = d4&255 | bU<<14
	d6 = d2 & 2080895
	if 0 <= d4 {
		goto bR
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	d7 = 15
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(d5<<8&532709120|(gb|d6<<(uint(d7)%32))) | base.I64_extend_i32_u(int32(uint32(dZ)>>3)&d7|aT<<4)<<32
	w = 9
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(w)
	goto aE
bK:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bR) & 255
	w = 1
	goto d
bL:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(dU<<7&16256 | bS)
	w = 2
	goto d
bM:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(am | bS<<7&16256)
	w = 3
	goto d
bN:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(aS | am<<7)
	w = 4
	goto d
bO:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bT|aS<<7) | base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
	w = 5
	goto d
bP:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bU|bT<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aT)>>18))<<32
	w = 6
	goto d
bQ:
	d3 = 7
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(d2&-266354561|bU<<(uint(d3)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aT)>>11))<<32
	w = d3
	goto d
bR:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(d5&-266354561|d6<<7) | base.I64_extend_i32_u(int32(uint32(aT)>>4))<<32
	w = 8
	goto d
aF:
	if bW != 0 {
		goto bS
	}
bT:
	gd = m.G0
	aU = gd - 16
	m.G0 = aU
	ge = *(*int32)(unsafe.Add(a, uint32(bV)+44))
	if ge == 0 {
		goto bU
	}
bV:
	m.G0 = aU + 16
	goto e
bS:
	*(*int32)(unsafe.Add(a, uint32(bW))) = 1
	goto bT
bU:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gf = *(*int32)(unsafe.Add(a, uint32(bV)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+68))
	if gg == 1 {
		goto bW
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	aV = gl + x
	ed = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	bZ = ed & 255
	if 0 <= ed {
		goto bX
	}
	ee = int32(*(*int8)(unsafe.Add(a, uint32(aV)+1)))
	ef = ee & 255
	if 0 <= ee {
		goto bY
	}
	eg = int32(*(*int8)(unsafe.Add(a, uint32(aV)+2)))
	if 0 <= eg {
		goto bZ
	}
	m.StepsLeft = c - 1
	gm = Fn2895(m, aV, aU+8)
	a = m.M
	c = m.StepsLeft
	gn = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	b0 = gm
	b1 = gn & 2147483647
r:
	b2 = b1
	eh = b0 + x
b0:
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = int32(uint32(b2) >> (uint(ei) % 32))
	gp = b2 & ei
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(gp)
	an = eh
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(an)
	goto bV
bW:
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(gh)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	if d8 < ea {
		goto b1
	}
	bX = ea
b2:
	if bX <= x {
		goto b3
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d9)))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(eb+x))))
	if gi != 0 {
		goto b4
	}
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(ec)
	bY = x + ec
	if bX <= bY {
		goto s
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bY+eb))))
	if gj != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	an = x + 2
	goto j
b1:
	bX = d8
	goto b2
b3:
	an = x
	goto j
b4:
	an = x
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	an = bY
	goto j
bX:
	b2 = bZ
	eh = x + 1
	goto b0
bY:
	b0 = 2
	b1 = bZ<<7&16256 | ef
	goto r
bZ:
	b0 = 3
	b1 = ef<<7&16256 | bZ<<14&2080768 | eg
	goto r
aG:
	m.G0 = n + 16
	goto aH
}
func Fn3226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, b1, b2, b3, b4, b5, h, b6, b7, b8, b9, ca, cb, cc, s, av int32
	var aw, ax, ay, az, aA, cd, ce, cf, cg, ch, ci, cj, aB, ck, N, O int32
	var P, w, Q, aC, cl, x, R, S, cm, aD, aE, aF, aG, l, y, t int32
	var z, T, A, aH, cn, U, V, B, co, aI, aJ, aK, n, o, p, aL int32
	var W, X, aM, aN, Y, aO, aP, aQ, C, i, d, c, e, aR, Z, D int32
	var cp, aS, aT, k, aU, aV, aW, aX, q, r, aY, aa, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, ab, ac, a7, a8, a9, ba, bb, bc, bd, be, cq, ad int32
	var bf, bg, bh, ae, bi, E, u, bj, bk, bl, bm, af, ag, cr, bn, bo int32
	var cs, ct, cu, cv, cw, bp, cx, cy, ah, bq, cz, cA, cB, cC, cD, cE int32
	var cF, br, cG, cH, F, cI, ai, aj, cJ, bs, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, bt, cS, cT, cU, cV, cW, bu, ak, bv, cX, bw, bx, cY, al int32
	var am, by, an, cZ, G, H, ao, bz, f, c0, c1, c2, c3, c4, c5, c6 int32
	var j, c7, c8, c9 int32
	var I, da, db, ap, aq, v, bA, dc, bB, dd, de, bC, J, df, dg, bD int64
	var dh, di, bE, dj, ar, bF, bG, dk, bH, dl, bI, bJ, K, bK, bL, bM int64
	var dm, bN, dn, bO, bP, do, bQ, dp, bR, as, at, bS, au, bT, dq, bU int64
	var bV, dr, bW, bX, L, bY, ds, bZ, b0 int64
	g = 0
	I = 0
	b1 = m.G1
	if b1 == 2 {
		goto h
	}
	s = l4
	av = g
	aw = g
	ax = g
	ay = g
	az = g
	aA = g
	ap = I
	aq = I
i:
	cd = m.G1
	if cd == 2 {
		goto j
	}
	aB = g
k:
	ck = m.G1
	if ck == 0 {
		goto l
	}
	C = av
	i = aw
	d = ax
	c = ay
	e = az
	aR = g
	Z = aA
	D = g
m:
	cp = m.G1
	if cp == 0 {
		goto n
	}
	ag = C
o:
	cr = m.G1
	bn = 0
	if base.B2i32(cr == bn)|base.B2i32(aB == bn) != 0 {
		goto p
	}
q:
	cW = m.G1
	if cW == 0 {
		goto r
	}
	bu = s
	ak = ag
	bv = Z
	at = ap
	bS = aq
s:
	cX = m.G1
	if cX|bu == 0 {
		an = ak
		L = at
		goto c
	}
	bw = ak
	bx = bv
	au = at
	bT = bS
t:
	cY = m.G1
	if cY == 0 {
		goto u
	}
	by = bw
	bX = au
v:
	an = by
	L = bX
c:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	bz = an
x:
	f = bz
a:
	c0 = m.G1
	if c0 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 44
	b5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	da = *(*int64)(unsafe.Add(a, uint32(h)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+32))
	db = *(*int64)(unsafe.Add(a, uint32(h)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = b6
	av = cc
	aw = b7
	ax = b8
	ay = b9
	az = ca
	aA = cb
	ap = da
	aq = db
	goto i
z:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = aq
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 44
	m.StepsLeft = b
	return 0
j:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aB = cj
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l5)))
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if P != 0 {
		goto A
	}
B:
	aG = 0
	l = aG
	y = O
	t = aG
d:
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if N == 0 {
		n = l
		o = g
		p = z
		goto b
	}
	T = z + N<<2
	A = 0 - N
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = T - 4
	cn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cn != 0 {
		goto D
	}
	aK = A + 1
	if aK != 0 {
		T = aH
		A = aK
		goto C
	}
	n = l
	o = 0
	p = z
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto E
	}
	aM = W
	aN = aL
F:
	if uint32(t) <= uint32(o) {
		goto G
	}
	Y = o
	aO = y
	aP = t
	aQ = p
H:
	C = Y
	i = aO
	d = aM
	c = aP
	e = aN
	aR = base.B2i32(1 < uint32(Y))
	Z = p
	D = aQ
	goto m
A:
	w = P
	Q = O + P<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = Q - 4
	cl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if cl != 0 {
		goto J
	}
	aF = w - 1
	if aF != 0 {
		w = aF
		Q = aC
		goto I
	}
	goto B
J:
	x = O
	R = w
	S = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if cm != 0 {
		goto L
	}
	aD = 1
	aE = R - aD
	if aE != 0 {
		x = x + 4
		R = aE
		S = S + aD
		goto K
	}
	l = w
	y = Q
	t = 0
	goto d
L:
	l = S
	y = x
	t = R
	goto d
D:
	U = l
	V = 0 - A
	B = z
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if co != 0 {
		n = U
		o = V
		p = B
		goto b
	}
	aI = 1
	aJ = V - aI
	if aJ != 0 {
		U = U + aI
		V = aJ
		B = B + 4
		goto M
	}
	n = l - A
	o = 0
	p = T
	goto b
E:
	X = n << 2
	if X != 0 {
		goto N
	}
O:
	aM = W + X
	aN = aL - n
	goto F
N:
	base.MemoryFill(m, W, int32(0), X)
	goto O
G:
	Y = t
	aO = p
	aP = o
	aQ = y
	goto H
n:
	if aR == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	f = 0
	goto a
Q:
	ag = k
	goto o
P:
	if C == 0 {
		goto R
	}
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	if k == 1 {
		goto S
	}
	if k&(k-1) == 0 {
		goto T
	}
	if c != 1 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	ad = 1
	if e == ad {
		f = ad
		goto a
	}
	bf = e<<2 - 4
	if bf == 0 {
		f = ad
		goto a
	}
	base.MemoryFill(m, d+4, int32(0), bf)
	m.StepsLeft = b
	return 1
R:
	aS = 1
	if e == 0 {
		f = aS
		goto a
	}
	aT = e << 2
	if aT == 0 {
		f = aS
		goto a
	}
	base.MemoryFill(m, d, int32(0), aT)
	m.StepsLeft = b
	return 1
S:
	if 1073741824 <= uint32(c) {
		goto Q
	}
	if c == 0 {
		goto f
	}
	aU = c << 2
	if aU == 0 {
		goto f
	}
	base.MemoryCopy(m, d, i, aU)
f:
	aV = 1
	if c == e {
		f = aV
		goto a
	}
	aW = (e - c) << 2
	if aW == 0 {
		f = aV
		goto a
	}
	base.MemoryFill(m, d+c<<2, int32(0), aW)
	m.StepsLeft = b
	return 1
T:
	if c != 0 {
		goto U
	}
	ba = 0
V:
	bb = d + c<<2
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	bc = 1
	bd = e + (c ^ -1)
	if bd == 0 {
		f = bc
		goto a
	}
	be = bd << 2
	if be == 0 {
		f = bc
		goto a
	}
	base.MemoryFill(m, bb+4, int32(0), be)
	m.StepsLeft = b
	return 1
U:
	aX = c & 3
	v = base.I64_extend_i32_u(31 - base.I32_clz(k))
	if uint32(c) < 4 {
		goto W
	}
	q = d
	r = i
	aY = c & -4
	bA = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	bB = dc << (uint(v) % 64)
	dd = bB | bA
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(dd)
	aa = 4
	de = int64(*(*uint32)(unsafe.Add(a, uint32(r+aa))))
	bC = de << (uint(v) % 64)
	J = 32
	df = bC | int64(uint64(bB)>>(uint(J)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+aa))) = uint32(df)
	aZ = 8
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(r+aZ))))
	bD = dg << (uint(v) % 64)
	dh = bD | int64(uint64(bC)>>(uint(J)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+aZ))) = uint32(dh)
	a0 = 12
	di = int64(*(*uint32)(unsafe.Add(a, uint32(r+a0))))
	bE = di << (uint(v) % 64)
	dj = bE | int64(uint64(bD)>>(uint(J)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+a0))) = uint32(dj)
	a1 = 16
	a2 = q + a1
	a3 = r + a1
	ar = int64(uint64(bE) >> (uint(J) % 64))
	a4 = aY - aa
	if a4 != 0 {
		q = a2
		r = a3
		aY = a4
		bA = ar
		goto X
	}
	if aX == 0 {
		bJ = ar
		goto Y
	}
	a5 = a2
	a6 = a3
	bF = ar
Z:
	ab = a5
	ac = a6
	a7 = aX
	bG = bF
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(ac))))
	bH = dk << (uint(v) % 64)
	dl = bH | bG
	*(*uint32)(unsafe.Add(a, uint32(ab))) = uint32(dl)
	a8 = 4
	bI = int64(uint64(bH) >> 32)
	a9 = a7 - 1
	if a9 != 0 {
		ab = ab + a8
		ac = ac + a8
		a7 = a9
		bG = bI
		goto aa
	}
	bJ = bI
Y:
	ba = base.I32_wrap_i64(bJ)
	goto V
W:
	a5 = d
	a6 = i
	bF = I
	goto Z
e:
	if e == 0 {
		ae = k
		goto g
	}
	bg = e << 2
	if bg != 0 {
		goto ab
	}
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if bh != 0 {
		ae = bh
		goto g
	}
	m.StepsLeft = b
	return 1
g:
	if c == 0 {
		goto ad
	}
	K = base.I64_extend_i32_u(ae)
	bK = 0
	bi = 0
	if c == 1 {
		bw = ae
		bx = bi
		au = bK
		bT = K
		goto t
	}
	E = i
	u = d
	bj = bi
	bL = bK
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = 0
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	bN = bL + K*dm
	if bN != bM {
		goto af
	}
	bP = bM
ag:
	do = int64(*(*uint32)(unsafe.Add(a, uint32(E+4))))
	bQ = bP + K*do
	if bQ == 0 {
		goto ah
	}
	bk = u + 4
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(bk))))
	bR = bQ + dp
	*(*uint32)(unsafe.Add(a, uint32(bk))) = uint32(bR)
	as = int64(uint64(bR) >> 32)
ai:
	bl = 8
	bm = E + bl
	af = bj + 2
	if c&-2 != af {
		E = bm
		u = u + bl
		bj = af
		bL = as
		goto ae
	}
	bu = c & 1
	ak = bm
	bv = af
	at = as
	bS = K
	goto s
ab:
	base.MemoryFill(m, d, int32(0), bg)
	goto ac
ad:
	m.StepsLeft = b
	return 1
af:
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	bO = bN + dn
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(bO)
	bP = int64(uint64(bO) >> 32)
	goto ag
ah:
	as = 0
	goto ai
p:
	bo = 0
	cs = m.G1
	if cs == 2 {
		goto aj
	}
	ah = 4
	bq = bo
ak:
	cz = m.G1
	if cz == 2 {
		goto al
	}
	br = bo
am:
	cG = m.G1
	if cG == 0 {
		goto an
	}
	ai = ah
	aj = bq
ao:
	cJ = m.G1
	bs = 0
	if base.B2i32(cJ == bs)|base.B2i32(br == bs) != 0 {
		goto ap
	}
aq:
	cL = m.G1
	if cL == 0 {
		goto ar
	}
as:
	cV = m.G1
	if cV == 1 {
		goto z
	}
	goto q
aj:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(bp)))
	cy = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ah = cx
	bq = cy
	goto ak
at:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ai
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aj
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	goto as
al:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	br = cF
	goto am
an:
	cH = m.G0
	F = cH - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F))) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	cI = *(*int32)(unsafe.Add(a, _consts[19]))
	ai = cI
	aj = F
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3962(m, ai, 16957968, aj)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	al = bx << 2
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(i+al))))
	bU = au + bT*dq
	bV = 0
	if bU == bV {
		an = al
		L = bV
		goto c
	}
	am = al + d
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	bW = bU + dr
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(bW)
	by = am
	bX = int64(uint64(bW) >> 32)
	goto v
w:
	G = 1
	if uint32(e) <= uint32(c) {
		f = G
		goto a
	}
	if L == 0 {
		f = G
		goto a
	}
	H = d + c<<2
	ao = c + 1
	bY = L
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	bZ = bY + ds
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(bZ)
	if uint32(e) <= uint32(ao) {
		f = G
		goto a
	}
	b0 = int64(uint64(bZ) >> 32)
	if b0 != 0 {
		H = H + 4
		ao = ao + 1
		bY = b0
		goto au
	}
	bz = G
	goto x
y:
	m.StepsLeft = b
	return f
}
func Fn3367(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d5, d6, d7, d8, d9, f, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, G, o, bH, a3, H, a4, bI, p, l, bJ, a5, a6, em int32
	var en, eo, ep, eq, er, es, q, et, eu, bK, ev, an, I, J, ew, ao int32
	var ex, bL, K, ey, ez, eA, eB, eC, ap, eD, eE, eF, eG, aq, bM, bN int32
	var bO, eH, eI, eJ, eK, eL, eM, eN, bP, eO, eP, a7, bQ, bR, bS, bT int32
	var bU, eQ, ar, eR, bV, as, bW, at, eS, bX, eT, bY, bZ, b0, b1, b2 int32
	var eU, a8, a9, eV, b3, eW, eX, eY, eZ, e0, e1, e2, e3, au, e4, e5 int32
	var e6, e7, b4, e8, ba, av, e9, b5, b6, aw, d, r, s, fa, b7, b8 int32
	var fb, b9, fc, fd, ax, ay, ca, az, bb, t, cb, cc, fe, aA, cd, ff int32
	var fg, fh, bc, aB, ce, cf, cg, bd, ch, ci, fi, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, be, ct, cu, cv, cw, cx, cy, aC, bf, L, N int32
	var O, bg, fj, fk, fl, fm, fn, fo, aD, fp, fq, fr, fs, cz, cA, u int32
	var cB, ft, fu, fv, fw, fx, fy, fz, v, fA, cC, cD, P, Q, n, fB int32
	var cE, fC, cF, R, fD, fE, fF, fG, fH, w, fI, fJ, fK, fL, fM, fN int32
	var x, aE, aF, cG, cH, cI, fO, fP, fQ, fR, fS, fT, fU, bh, fV, fW int32
	var aG, cJ, cK, fX, fY, fZ, aH, S, bi, f0, cL, cM, f1, f2, i, f3 int32
	var f4, cN, y, bj, aI, bk, f5, cO, cP, cQ, cR, f6, cS, cT, cU, cV int32
	var cW, f7, cX, f8, f9, cY, cZ, c0, c1, c2, ga, gb, gc, gd, ge, gf int32
	var z, gg, gh, gi, c3, gj, j, gk, c4, bl, c5, c6, c7, bm, bn, gl int32
	var c8, gm, gn, bo, bp, A, gp, T, gq, gr, gs, gt, gu, B, gv, gw int32
	var gx, gy, gz, gA, C, aJ, aK, c9, da, db, gB, gC, gD, gE, gF, gG int32
	var gH, bq, gI, gJ, aL, dc, dd, gK, gL, gM, aM, U, br, gN, de, df int32
	var gO, gP, k, gQ, gR, dg, D, bs, aN, bt, gS, dh, di, dj, dk, gT int32
	var dl, dm, dn, do, dp, gU, dq, gV, gW, dr, ds, dt, du, dv, gX, gY int32
	var gZ, g0, g1, g2, E, g3, g4, g5, dw, g6, h, g7, dx, g8, dy, aO int32
	var aP, g9, ha, hb, dz, hc, hd, dA, he, V, W, X, Y, Z, hf, hg int32
	var hh, hi, hj, hk, aQ, hl, hm, hn, bu, dB, ho, e, hp, dC, hq, hr int32
	var dD, aR, aa, hs, bv, dE, dF, dG, dH, aS, dI, aT, ab, dJ, ht, dK int32
	var F, aU, hu, dL, dM, bw, bx, hv, hw, aV, hx, dN, aW, dO, dP, dQ int32
	var dR, dS, by, aX, aY, aZ, a0, hy, a1, hz, bz, bA, hA, hB, bB, hC int32
	var dT, dU, ac, dV, bC, dW, dX, dY, hD, dZ, hE, hF, bD, d0, bE, bF int32
	var d1, d2, hG, d3, hH, hI, hJ, hK, a2, hL, hM, bG, hN, d4, hO, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, hP, hQ, hR, hS, hT, hU, g int32
	var hV, hW, hX int32
	c = 0
	d5 = m.G1
	if d5 == 2 {
		goto q
	}
	G = l0
	o = l1
	bH = c
	a3 = c
	H = c
	a4 = c
	bI = c
	p = c
	l = c
	bJ = c
	a5 = c
	a6 = c
r:
	em = m.G1
	if em == 2 {
		goto s
	}
	q = c
t:
	et = m.G1
	if et == 0 {
		goto u
	}
	an = bH
	I = bI
	J = bJ
v:
	ew = m.G1
	if ew == 0 {
		goto w
	}
	ao = an
x:
	ex = m.G1
	bL = 0
	if base.B2i32(ex == bL)|base.B2i32(q == bL) != 0 {
		goto y
	}
z:
	b4 = ao
A:
	e8 = m.G1
	if e8 == 0 {
		goto B
	}
	b6 = b4
	aw = a3
	d = a4
	r = a5
	s = a6
C:
	fa = m.G1
	if fa == 0 {
		goto D
	}
	aC = b6
	bf = aw
	L = H
	N = I
	O = p
	bg = l
E:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(q == 1) != 0 {
		goto F
	}
	e = bf
G:
	hp = m.G1
	if hp == 0 {
		goto H
	}
	aR = aC
	aa = bg
I:
	hs = m.G1
	if hs == 0 {
		goto J
	}
	dG = aR
	dH = L
	aS = d
K:
	dI = dG
	aT = dH
	ab = N
	dJ = O
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = m.G1
	if ht == 0 {
		goto M
	}
	F = dI
	aU = dJ
N:
	hu = m.G1
	if hu == 0 {
		goto O
	}
	bx = aU
P:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(q == 2) != 0 {
		goto Q
	}
R:
	aV = bx
f:
	hx = m.G1
	if hx == 0 {
		goto S
	}
	dQ = F
	dR = aT
	dS = ab
T:
	by = dQ
	aX = dR
	aY = aS
	aZ = dS
	a0 = aV
g:
	hy = m.G1
	if hy == 0 {
		goto U
	}
	a1 = by
V:
	hz = m.G1
	if hz == 0 {
		goto W
	}
	bA = a1
X:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(q == 3) != 0 {
		goto Y
	}
Z:
	bB = bA
h:
	hC = m.G1
	if hC != 0 {
		goto aa
	}
	dT = e
ab:
	dU = bB
	ac = e
	dV = aX
	bC = dT
	dW = aZ
	dX = a0
	dY = aa
ac:
	hD = m.G1
	if hD == 0 {
		goto ad
	}
	bF = dU
	d1 = dV
	d2 = dW
ae:
	hG = m.G1
	if bF != 0 {
		goto af
	}
	d3 = 1
ag:
	if d3 != 0 {
		goto ah
	}
ai:
	hJ = m.G1
	if hJ == 0 {
		goto aj
	}
ak:
	m.StepsLeft = b
	return
q:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 48
	d9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	eb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(f)+24))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ej = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ek = *(*int32)(unsafe.Add(a, uint32(f)+44))
	el = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = ea
	o = el
	bH = eb
	a3 = ec
	H = ed
	a4 = ee
	bI = ef
	p = eg
	l = eh
	bJ = ei
	a5 = ej
	a6 = ek
	goto r
a:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = am
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = al
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 48
	m.StepsLeft = b
	return
s:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	q = es
	goto t
u:
	eu = m.G0
	bK = eu - 16
	m.G0 = bK
	ev = *(*int32)(unsafe.Add(a, _consts[37]))
	an = ev
	I = 0
	J = bK
	goto v
w:
	if an != 0 {
		b4 = an
		goto A
	}
	ao = J + 12
	goto x
y:
	K = 0
	ey = m.G1
	if ey == 2 {
		goto al
	}
	aq = ao
	bM = K
	bN = K
	bO = K
am:
	eH = m.G1
	if eH == 2 {
		goto an
	}
	bP = K
ao:
	eO = m.G1
	if eO == 0 {
		goto ap
	}
	bV = K
	as = bM
	bW = bN
	at = bO
aq:
	eS = m.G1
	if eS == 0 {
		goto ar
	}
	a9 = bW
as:
	eV = m.G1
	b3 = 0
	if base.B2i32(eV == b3)|base.B2i32(bP == b3) != 0 {
		goto at
	}
i:
	eX = m.G1
	if eX == 0 {
		goto au
	}
j:
	e7 = m.G1
	if e7 == 1 {
		ad = ao
		ae = a3
		af = H
		ag = a4
		ah = I
		ai = p
		aj = l
		ak = a5
		al = a6
		am = 0
		goto a
	}
	goto z
al:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 16
	eC = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(ap)))
	eE = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = eD
	bM = eG
	bN = eE
	bO = eF
	goto am
av:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = 0
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = as
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 16
	goto j
an:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bP = eN
	goto ao
ap:
	eP = m.G0
	a7 = eP - 16
	m.G0 = a7
	bQ = *(*int32)(unsafe.Add(a, _consts[38]))
	bR = *(*int32)(unsafe.Add(a, _consts[37]))
	if bR != 0 {
		ar = bR
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = bS
	bT = 0
	bU = *(*int32)(unsafe.Add(a, uint32(bS+28)))
	if bU == bT {
		ar = bT
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	ar = eQ
k:
	eR = *(*int32)(unsafe.Add(a, uint32(bQ+44)))
	bV = base.B2i32(ar != eR)
	as = a7
	bW = ar
	at = bQ
	goto aq
ar:
	if bV == 0 {
		goto aw
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[37]))
	if bZ != 0 {
		a8 = bZ
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = b0
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	if b2 == b1 {
		a8 = b1
		goto l
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	a8 = eU
l:
	a9 = a8
	goto as
aw:
	bX = at + 48
	eT = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = eT + 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	*(*int32)(unsafe.Add(a, uint32(aq))) = bY
	goto i
at:
	m.StepsLeft = b - 1
	Fn9054(m, a9, at, aq)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto av
	}
	goto i
au:
	m.G0 = as + 16
	goto j
B:
	ba = 0
	av = *(*int32)(unsafe.Add(a, uint32(G+56)))
	e9 = base.B2i32(av == 6)
	if av == 6 {
		goto ax
	}
	b5 = av
ay:
	b6 = e9
	aw = av
	d = b5
	r = base.B2i32(o&3 != ba)
	s = base.B2i32(o == ba)
	goto C
ax:
	b5 = ba
	goto ay
D:
	if d != 0 {
		goto az
	}
	ct = aw
	cu = H
	cv = I
	cw = p
	cx = l
	cy = 2
aA:
	aC = cy
	bf = ct
	L = cu
	N = cv
	O = cw
	bg = cx
	goto E
az:
	b7 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	fb = base.B2i32(b7 != b8)
	if b7 != b8 {
		dU = fb
		ac = aw
		dV = H
		bC = d
		dW = I
		dX = p
		dY = l
		goto ac
	}
	b9 = d + 12
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if fc&4 != 0 {
		goto aB
	}
	ax = b9
aC:
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ay != 0 {
		goto aD
	}
	cp = p
	cq = l
	cr = 0
aE:
	cs = d + 8
	be = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = cs
	cu = be
	cv = ax
	cw = cp
	cx = cq
	cy = be << (uint(base.B2i32(uint32(be) <= uint32(cr))) % 32)
	goto aA
aB:
	fd = *(*int32)(unsafe.Add(a, uint32(b9)))
	ax = fd
	goto aC
aD:
	ca = ay & 3
	az = 0
	if 4 <= uint32(ay) {
		goto aF
	}
	ce = az
	cf = az
	cg = l
aG:
	bd = ax + cf<<2
	ch = ca
	ci = ce
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bd)))
	cj = base.B2i32(fi != 0)
	ck = cj + ci
	cl = ch - 1
	if cl != 0 {
		bd = bd + 4
		ch = cl
		ci = ck
		goto aH
	}
	cm = ck
	cn = cj
	co = cg
aI:
	cp = cn
	cq = co
	cr = cm << 1
	goto aE
aF:
	bb = ay & -4
	t = ax
	cb = az
	cc = az
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = 0
	cd = 4
	ff = *(*int32)(unsafe.Add(a, uint32(t+cd)))
	fg = *(*int32)(unsafe.Add(a, uint32(t+8)))
	fh = *(*int32)(unsafe.Add(a, uint32(t+12)))
	bc = base.B2i32(fe != aA) + cb + base.B2i32(ff != aA) + base.B2i32(fg != aA) + base.B2i32(fh != aA)
	aB = cc + cd
	if bb != aB {
		t = t + 16
		cb = bc
		cc = aB
		goto aJ
	}
	if ca == 0 {
		cm = bc
		cn = aB
		co = bb
		goto aI
	}
	ce = bc
	cf = aB
	cg = bb
	goto aG
F:
	fk = m.G1
	if fk == 2 {
		goto aK
	}
	cz = c
	cA = c
	u = aC
	cB = c
aL:
	ft = m.G1
	if ft == 2 {
		goto aM
	}
	v = c
aN:
	fA = m.G1
	if fA == 0 {
		goto aO
	}
	P = cz
	Q = cA
	n = cB
aP:
	fB = m.G1
	if Q != 0 {
		goto aQ
	}
	cE = 1
aR:
	if cE != 0 {
		goto aS
	}
	bo = P
	bp = Q
	A = u
aT:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(v == 2) != 0 {
		goto aU
	}
	h = bo
aV:
	g7 = m.G1
	if g7 == 0 {
		goto aW
	}
	aO = bp
	aP = n
aX:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(v == 3) != 0 {
		goto aY
	}
aZ:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(v == 4) != 0 {
		goto a0
	}
	dA = aO
a1:
	he = m.G1
	if he == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dB = 1
	ho = m.G1
	if ho == dB {
		ad = aC
		ae = bf
		af = L
		ag = d
		ah = N
		ai = O
		aj = bg
		ak = r
		al = s
		am = dB
		goto a
	}
	e = bu
	goto G
aK:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 16
	fo = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(aD)))
	fq = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cz = fs
	cA = fq
	u = fp
	cB = fr
	goto aL
b:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = Z
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = X
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = Y
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 16
	bu = 0
	goto c
aM:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	v = fz
	goto aN
aO:
	cC = u << 2
	cD = cC + 12
	P = cD
	Q = base.B2i32(base.B2i32(uint32(cD) < 513) == 0)
	n = cC
	goto aP
aQ:
	cE = fB
	goto aR
aS:
	fC = m.G1
	cF = 0
	if base.B2i32(fC == cF)|base.B2i32(v == cF) != 0 {
		goto a3
	}
	j = P
a4:
	gk = m.G1
	if gk == 0 {
		goto a5
	}
	bm = Q
	bn = u
a6:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(v == 1) != 0 {
		goto a7
	}
a8:
	gn = m.G1
	if gn == 0 {
		bu = j
		goto c
	}
	bo = j
	bp = bm
	A = bn
	goto aT
a3:
	R = 0
	fD = m.G1
	if fD == 2 {
		goto a9
	}
	x = R
	aE = 57626
	aF = P
	cG = R
	cH = R
	cI = R
ba:
	fO = m.G1
	if fO == 2 {
		goto bb
	}
	bh = R
bc:
	fV = m.G1
	if fV == 0 {
		goto bd
	}
	aH = cG
	S = cH
	bi = cI
be:
	f0 = m.G1
	cL = 0
	if base.B2i32(f0 == cL)|base.B2i32(bh == cL) != 0 {
		goto bf
	}
	i = aF
bg:
	f3 = m.G1
	f4 = m.G1
	if f4 != 0 {
		goto bh
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if i&3 != 0 {
		bj = x
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y&31 != 26 {
		bj = y
		goto d
	}
	if y&127002 == 53274 {
		bj = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y & -131078
	cP = y
	cQ = cN
	cR = S
bi:
	f6 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	cS = cP
	cT = cQ
	cU = cR
	cV = base.B2i32(f6&64 == 0)
bj:
	if cV != 0 {
		goto bk
	}
	cW = 1
bl:
	if cW != 0 {
		goto bm
	}
bn:
	f9 = m.G1
	if f9 == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gj = m.G1
	if gj == 1 {
		V = P
		W = Q
		X = u
		Y = n
		Z = 0
		goto b
	}
	j = c3
	goto a4
a9:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 24
	fH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(w)))
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(w)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(w)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = fI
	aE = fN
	aF = fJ
	cG = fK
	cH = fL
	cI = fM
	goto ba
n:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = c2
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cY
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bi
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 24
	c3 = 0
	goto m
bb:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	bh = fU
	goto bc
bd:
	fW = m.G0
	aG = fW - 16
	m.G0 = aG
	cJ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cJ
	cK = 12
	fX = *(*int32)(unsafe.Add(a, uint32(cJ+28)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX+cK)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY+328)))
	aH = aG
	S = fZ
	bi = aG + cK
	goto be
bf:
	cM = 1
	m.StepsLeft = b - 1
	f1 = Fn4429(m, S, x, aE, cM, aF, bi)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == cM {
		cY = x
		cZ = aE
		c0 = aF
		c1 = S
		c2 = 0
		goto n
	}
	i = f1
	goto bg
bh:
	cS = x
	cT = aE
	cU = S
	cV = x
	goto bj
d:
	aI = int32(uint32(cN-12) >> 2)
	bk = 127
	f5 = base.B2i32(uint32(aI) < uint32(bk))
	if uint32(aI) < uint32(bk) {
		goto bp
	}
	cO = bk
bq:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = cO<<19 | 1610612736
	cP = bj
	cQ = aI
	cR = f5
	goto bi
bp:
	cO = aI
	goto bq
bk:
	cW = f3
	goto bl
bm:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(bh == 1) != 0 {
		goto br
	}
bs:
	goto bn
br:
	m.StepsLeft = b - 1
	Fn4430(m, i)
	a = m.M
	b = m.StepsLeft
	cX = 1
	f8 = m.G1
	if f8 == cX {
		cY = cS
		cZ = cT
		c0 = i
		c1 = cU
		c2 = cX
		goto n
	}
	goto bs
bo:
	m.G0 = aH + 16
	c3 = i
	goto m
a5:
	c4 = j + 8
	*(*int32)(unsafe.Add(a, uint32(c4))) = u
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(j+4))) = bl
	c5 = base.B2i32(n == bl)
	if c5 == bl {
		goto bt
	}
	c7 = c5
bu:
	bm = c4
	bn = c7
	goto a6
bt:
	c6 = j + 12
	base.MemoryFill(m, c6, int32(0), n)
	c7 = c6
	goto bu
a7:
	m.StepsLeft = b - 1
	Fn4446(m, j)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	gm = m.G1
	if gm == c8 {
		V = j
		W = bm
		X = bn
		Y = n
		Z = c8
		goto b
	}
	goto a8
aU:
	T = 0
	gq = m.G1
	if gq == 2 {
		goto bv
	}
	C = T
	aJ = 57626
	aK = 16
	c9 = T
	da = T
	db = T
bw:
	gB = m.G1
	if gB == 2 {
		goto bx
	}
	bq = T
by:
	gI = m.G1
	if gI == 0 {
		goto bz
	}
	aM = c9
	U = da
	br = db
bA:
	gN = m.G1
	de = 0
	if base.B2i32(gN == de)|base.B2i32(bq == de) != 0 {
		goto bB
	}
	k = aK
bC:
	gQ = m.G1
	gR = m.G1
	if gR != 0 {
		goto bD
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if k&3 != 0 {
		bs = C
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if D&31 != 26 {
		bs = D
		goto e
	}
	if D&127002 == 53274 {
		bs = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D & -131078
	di = D
	dj = dg
	dk = U
bE:
	gT = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	dl = di
	dm = dj
	dn = dk
	do = base.B2i32(gT&64 == 0)
bF:
	if do != 0 {
		goto bG
	}
	dp = 1
bH:
	if dp != 0 {
		goto bI
	}
bJ:
	gW = m.G1
	if gW == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g6 = m.G1
	if g6 == 1 {
		V = bo
		W = bp
		X = A
		Y = n
		Z = 2
		goto b
	}
	h = dw
	goto aV
bv:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 24
	gu = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(B)))
	gw = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gz = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = gv
	aJ = gA
	aK = gw
	c9 = gx
	da = gy
	db = gz
	goto bw
p:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = dv
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(E))) = dr
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = du
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = br
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 24
	dw = 0
	goto o
bx:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	bq = gH
	goto by
bz:
	gJ = m.G0
	aL = gJ - 16
	m.G0 = aL
	dc = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = dc
	dd = 12
	gK = *(*int32)(unsafe.Add(a, uint32(dc+28)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK+dd)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL+328)))
	aM = aL
	U = gM
	br = aL + dd
	goto bA
bB:
	df = 1
	m.StepsLeft = b - 1
	gO = Fn4429(m, U, C, aJ, df, aK, br)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == df {
		dr = C
		ds = aJ
		dt = aK
		du = U
		dv = 0
		goto p
	}
	k = gO
	goto bC
bD:
	dl = C
	dm = aJ
	dn = U
	do = C
	goto bF
e:
	aN = int32(uint32(dg-12) >> 2)
	bt = 127
	gS = base.B2i32(uint32(aN) < uint32(bt))
	if uint32(aN) < uint32(bt) {
		goto bL
	}
	dh = bt
bM:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = dh<<19 | 1610612736
	di = bs
	dj = aN
	dk = gS
	goto bE
bL:
	dh = aN
	goto bM
bG:
	dp = gQ
	goto bH
bI:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(bq == 1) != 0 {
		goto bN
	}
bO:
	goto bJ
bN:
	m.StepsLeft = b - 1
	Fn4430(m, k)
	a = m.M
	b = m.StepsLeft
	dq = 1
	gV = m.G1
	if gV == dq {
		dr = dl
		ds = dm
		dt = k
		du = dn
		dv = dq
		goto p
	}
	goto bO
bK:
	m.G0 = aM + 16
	dw = k
	goto o
aW:
	*(*int64)(unsafe.Add(a, uint32(h+4))) = 0
	dx = h + 12
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(h)))
	dy = g8 | 262144
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	aO = dy
	aP = dx
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn4446(m, h)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		V = h
		W = aO
		X = A
		Y = aP
		Z = 3
		goto b
	}
	goto aZ
a0:
	dz = 4
	m.StepsLeft = b - 1
	hc = Fn4444(m, A, dz)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		V = h
		W = aO
		X = A
		Y = aP
		Z = dz
		goto b
	}
	dA = hc
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = A
	*(*int32)(unsafe.Add(a, uint32(aP))) = dA
	bu = h
	goto c
H:
	dC = e + 12
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if hq&4 != 0 {
		goto bP
	}
	dD = dC
bQ:
	aR = base.B2i32(d == 0)
	aa = dD
	goto I
bP:
	hr = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = hr
	goto bQ
J:
	if aR != 0 {
		by = aR
		aX = L
		aY = d
		aZ = N
		a0 = O
		goto g
	}
	bv = d + 4
	dE = *(*int32)(unsafe.Add(a, uint32(bv)))
	dF = base.B2i32(dE == 0)
	if dE == 0 {
		by = dF
		aX = L
		aY = bv
		aZ = N
		a0 = O
		goto g
	}
	dG = dF
	dH = 0
	aS = bv
	goto K
M:
	dK = *(*int32)(unsafe.Add(a, uint32(ab)))
	F = dK
	aU = base.B2i32(dK == 0)
	goto N
O:
	if aU != 0 {
		aV = aU
		goto f
	}
	dL = e + 4
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM + 1
	*(*int32)(unsafe.Add(a, uint32(aa+dM<<2))) = F
	bw = F & 3
	if bw != 0 {
		aV = bw
		goto f
	}
	bx = bw
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4436(m, e, F)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		ad = F
		ae = e
		af = aT
		ag = aS
		ah = ab
		ai = bx
		aj = aa
		ak = r
		al = s
		am = 2
		goto a
	}
	goto R
S:
	dN = ab + 4
	aW = aT + 1
	dO = *(*int32)(unsafe.Add(a, uint32(aS)))
	dP = base.B2i32(uint32(aW) < uint32(dO))
	if uint32(aW) < uint32(dO) {
		dI = dP
		aT = aW
		ab = dN
		dJ = aV
		goto L
	}
	dQ = dP
	dR = aW
	dS = dN
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(G+56))) = e
	a1 = base.B2i32(e == 0)
	goto V
W:
	if a1 != 0 {
		bB = a1
		goto h
	}
	bz = e & 3
	if bz != 0 {
		bB = bz
		goto h
	}
	bA = bz
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4436(m, G, e)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		ad = bA
		ae = e
		af = aX
		ag = aY
		ah = aZ
		ai = a0
		aj = aa
		ak = r
		al = s
		am = 3
		goto a
	}
	goto Z
aa:
	dT = aY
	goto ab
ad:
	dZ = ac + 12
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	if hE&4 != 0 {
		goto bR
	}
	bD = dZ
bS:
	d0 = bC + 4
	bE = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bE + 1
	*(*int32)(unsafe.Add(a, uint32(bD+bE<<2))) = o
	bF = r | s
	d1 = bE
	d2 = bD
	goto ae
bR:
	hF = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bD = hF
	goto bS
af:
	d3 = hG
	goto ag
ah:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(q == 4) != 0 {
		goto bT
	}
bU:
	goto ai
bT:
	m.StepsLeft = b - 1
	Fn4436(m, ac, o)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		ad = bF
		ae = ac
		af = d1
		ag = bC
		ah = d2
		ai = dX
		aj = dY
		ak = r
		al = s
		am = 4
		goto a
	}
	goto bU
aj:
	hK = *(*int32)(unsafe.Add(a, _consts[37]))
	if hK == 0 {
		goto bV
	}
bW:
	m.G0 = J + 16
	goto ak
bV:
	a2 = *(*int32)(unsafe.Add(a, _consts[38]))
	hL = *(*int32)(unsafe.Add(a, uint32(a2+184)))
	hM = *(*int32)(unsafe.Add(a, uint32(a2+44)))
	if hL == hM {
	}
	bG = a2 + 48
	hN = *(*int32)(unsafe.Add(a, uint32(bG)))
	d4 = hN - 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = d4
	*(*int32)(unsafe.Add(a, uint32(J+12))) = d4
	hO = *(*int32)(unsafe.Add(a, uint32(bG)))
	if hO == 0 {
		goto bX
	}
bY:
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(a2+44))) = 0
	goto bY
}
func Fn4370(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, f4, f5, f6, f7, f8, A, f9, ga, gb, gc, gd, ge, gf, t, ds int32
	var aa, ab, o, ac, dt, gg, gh, gi, gj, gk, gl, gm, d, gn, gp, du int32
	var Q, w, gq, gr, dv, dw, aP, bT, q, gs, ad, dx, bU, bV, bW, gt int32
	var dy, gu, gv, r, dz, gw, dA, gx, bX, gy, G, ae, gz, dB, gA, aQ int32
	var gB, gC, gD, gE, gF, aR, gG, gH, gI, gJ, H, dC, dD, dE, gK, gL int32
	var gM, gN, gO, gP, gQ, dF, gR, gS, bY, dG, af, gT, gU, bZ, aS, b0 int32
	var b1, gV, dH, gW, gX, aT, gY, dI, gZ, g0, b2, g1, g2, g3, g4, g5 int32
	var g6, aU, g7, g8, g9, dJ, dK, ha, b3, hb, ag, hc, aV, hd, he, hf int32
	var hg, hh, ah, hi, hj, hk, hl, hm, b4, aW, dL, b5, dM, hn, ho, hp int32
	var hq, hr, hs, ht, b6, hu, dN, b7, b8, b9, hv, dO, hw, hx, R, hy int32
	var dP, hz, hA, dQ, ca, hB, dR, hC, hD, dS, dT, dU, hE, hF, hG, hH int32
	var hI, hJ, ai, hK, hL, hM, dV, hN, cb, hO, e, aX, hP, dW, aj, hQ int32
	var hR, hS, hT, hU, ak, hV, hW, hX, hY, hZ, aY, dX, dY, dZ, d0, h0 int32
	var h1, h2, h3, h4, h5, h6, aZ, h7, h8, d1, d2, d3, cc, h9, ia, al int32
	var am, an, a0, ib, d4, a1, ic, d5, id, ie, ao, ig, d6, S, d7, ih int32
	var d8, a2, ii, ij, d9, ik, T, il, cd, im, ea, in, io, ce, ip, iq int32
	var eb, ir, cf, cg, ch, ci, is, it, iu, iv, iw, ix, ap, iy, iz, iA int32
	var ec, iB, aq, iC, iD, iE, c, iF, a3, iG, iH, iI, iJ, iK, a4, iL int32
	var iM, iN, iO, I, ed, ee, ef, iP, iQ, iR, iS, iT, iU, iV, eg, iW int32
	var iX, cj, eh, ar, iY, iZ, ck, a5, cl, cm, i0, ei, i1, i2, a6, i3 int32
	var ej, i4, i5, cn, i6, i7, i8, i9, ja, jb, a7, jc, jd, je, ek, jf int32
	var a8, jg, el, jh, ji, jj, jk, jl, co, jm, jn, jo, cp, as, cq, jp int32
	var jq, jr, js, jt, ju, jv, cr, jw, jx, a9, jy, em, en, jz, jA, ba int32
	var jB, jC, cs, jD, jE, eo, jF, ep, jG, eq, er, es, jH, jI, jJ, jK int32
	var jL, jM, ct, jN, jO, jP, et, jQ, cu, jR, eu, jS, jT, cv, jU, ev int32
	var jV, jW, jX, jY, jZ, cw, j0, j1, j2, cx, at, cy, j3, j4, j5, j6 int32
	var j7, j8, j9, cz, ka, kb, bb, kc, ew, ex, kd, ke, bc, kf, kg, cA int32
	var kh, ki, ey, kj, ez, kk, eA, eB, eC, kl, km, kn, ko, kp, kq, cB int32
	var kr, ks, kt, eD, ku, cC, kv, eE, kw, kx, cD, ky, bd, kz, kA, kB int32
	var kC, kD, be, kE, kF, kG, x, au, eF, kH, kI, kJ, kK, kL, kM, kN int32
	var av, kO, U, kP, kQ, eG, eH, eI, V, W, kR, cE, eJ, kS, eK, kT int32
	var kU, kV, eL, kW, bf, kX, eM, eN, cF, kY, kZ, eO, k0, cG, k1, X int32
	var aw, ax, k2, k3, k4, eP, eQ, eR, k5, k6, cH, k7, k8, k9, bg, bh int32
	var bi, bj, la, lb, lc, ld, le, lf, bk, lg, lh, li, cI, lj, J, lk int32
	var bl, ll, eS, lm, ln, eT, lo, bm, lp, eU, lq, lr, ls, lt, lu, bn int32
	var lv, lw, lx, ly, cJ, cK, ay, eV, lz, lA, lB, lC, lD, lE, lF, eW int32
	var lG, lH, cL, cM, lI, eX, lJ, lK, eY, lL, lM, lN, lO, lP, lQ, lR int32
	var bo, lS, lT, lU, eZ, lV, e0, lW, e1, e2, u, cN, Y, s, lX, lY int32
	var lZ, e3, l1, l2, bp, l3, e4, l4, l5, l6, l7, l8, cO, l9, ma, mb int32
	var cP, az, cQ, mc, md, me, mf, mg, mh, mi, cR, mj, mk, bq, ml, e5 int32
	var e6, mm, mn, br, mo, mp, cS, mq, mr, e7, ms, e8, mt, e9, fa, fb int32
	var mu, mv, mw, mx, my, mz, cT, mA, mB, mC, fc, mD, cU, mE, fd, mF int32
	var mG, fe, mH, mI, bs, mJ, mK, mL, B, mM, aA, mN, aB, mO, mP, mQ int32
	var mR, mS, mT, mU, mV, mW, bt, mX, mY, mZ, m0, m1, m2, m3, m4, ff int32
	var fg, m5, m6, fh, m7, m8, m9, na, nb, nc, fi, nd, ne, nf, ng, nh int32
	var fj, ni, fk, aC, nj, nk, fl, nl, nm, nn, no, np, bu, nq, nr, ns int32
	var nt, cV, cW, aD, fm, nu, nv, nw, nx, ny, nz, nA, fn, nB, nC, cX int32
	var cY, nD, fo, nE, nF, fp, nG, nH, nI, nJ, nK, nL, nM, bv, nN, nO int32
	var nP, fq, nQ, cZ, nR, fr, C, nS, bw, nT, fs, nU, nV, ft, nW, bx int32
	var nX, fu, nY, nZ, n0, n1, n2, by, n3, n4, n5, n6, c0, c1, aE, fv int32
	var n7, n8, n9, oa, ob, oc, od, fw, oe, of, c2, c3, og, fx, oh, oi int32
	var fy, oj, ok, ol, om, on, oo, op, bz, oq, or, os, fz, ot, c4, ou int32
	var c5, aF, ov, c6, ow, ox, oy, oz, oA, c7, oB, oC, oD, bA, bB, aG int32
	var oE, oF, oG, oH, oI, oJ, oK, D, oL, fA, c8, oM, oN, bC, oO, oP int32
	var fB, oQ, v, oR, oS, aH, oT, fC, oU, oV, oW, fD, Z, oX, oY, c9 int32
	var oZ, fE, fF, bD, o0, o1, o2, bE, o3, aI, da, o4, o5, o6, aJ, o7 int32
	var o8, db, o9, pa, pb, dc, pc, fG, fH, fI, pd, pe, pf, fJ, bF, pg int32
	var K, L, N, O, ph, pi, pj, pk, pl, pm, dd, pn, po, pp, fK, pq int32
	var bG, pr, de, ps, pt, pu, pv, pw, df, px, py, pz, dg, z, fL, pA int32
	var pB, pC, pD, pE, pF, pG, dh, pH, pI, di, fM, bH, pJ, pK, pL, fN int32
	var pM, pN, dj, pO, dk, pP, pQ, fO, pR, pS, fP, fQ, pT, pU, pV, pW int32
	var pX, pY, dl, pZ, p0, p1, p2, dm, aK, p3, fR, bI, fS, dn, do, dp int32
	var p4, fT, p5, p6, fU, fV, fW, fX, dq, fY, fZ, p7, aL, bJ, bK, bL int32
	var bM, bN, p8, p9, qa, f, g, h, i, j, k, l, qb, qc, qd, qe int32
	var qf, qg, E, qh, qi, qj int32
	var qk, p, ql, P, dr, bO, aM, f0, bP, qm, f1, bQ, y, qn, f2, aN int64
	var bR, aO, f3, bS, n int64
	_ = pQ
	F = 0
	f4 = m.G1
	if f4 == 2 {
		goto I
	}
	t = l0
	ds = F
	aa = F
	ab = F
	o = F
	ac = F
	dt = F
	p = 0
J:
	gg = m.G1
	if gg == 2 {
		goto K
	}
	d = F
L:
	gn = m.G1
	if gn == 0 {
		goto M
	}
	Q = ds
	w = dt
N:
	gq = m.G1
	if gq == 0 {
		goto O
	}
	aP = Q
	bT = ab
	q = ac
P:
	gs = m.G1
	if gs == 0 {
		goto Q
	}
	bV = aa
	bW = bT
R:
	gt = m.G1
	dy = 0
	if base.B2i32(gt == dy)|base.B2i32(d == dy) != 0 {
		goto S
	}
T:
	gv = m.G1
	if gv == 0 {
		goto U
	}
	r = bV
	dz = bW
V:
	gw = m.G1
	if gw == 0 {
		goto W
	}
	G = aP
	ae = dz
X:
	gz = m.G1
	if G != 0 {
		goto Y
	}
	dB = 1
Z:
	if dB != 0 {
		goto aa
	}
	e = t
	aX = ae
ab:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(d == 3) != 0 {
		goto ac
	}
	aq = G
ad:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(d == 4) != 0 {
		goto ae
	}
	c = aX
af:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(d == 5) != 0 {
		goto ag
	}
	a8 = aq
ah:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(d == 6) != 0 {
		goto ai
	}
	cu = a8
aj:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(d == 7) != 0 {
		goto ak
	}
	cv = cu
al:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
	cC = cv
an:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(d == 9) != 0 {
		goto ao
	}
	cD = cC
ap:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(d == 10) != 0 {
		goto aq
	}
	J = q
ar:
	lk = m.G1
	if lk != 0 {
		goto as
	}
	bl = base.B2i32(J&1 == 0)
at:
	ll = m.G1
	if bl|ll == 0 {
		goto au
	}
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(d == 11) != 0 {
		goto av
	}
	f1 = p
aw:
	eT = bl
	bQ = f1
ax:
	lo = m.G1
	if lo == 0 {
		goto ay
	}
	bm = eT
az:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(d == 12) != 0 {
		goto aA
	}
	e0 = bm
aB:
	lW = m.G1
	if lW == 0 {
		goto aC
	}
	e1 = e0
	e2 = J
aD:
	u = e1
	cN = r
	Y = o
	s = e2
	y = bQ
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(d == 13) != 0 {
		goto aF
	}
	e3 = cN
aG:
	l1 = m.G1
	if l1 == 0 {
		goto aH
	}
	bp = e3
aI:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(d == 14) != 0 {
		goto aJ
	}
	cU = bp
aK:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(d == 15) != 0 {
		goto aL
	}
	fe = cU
aM:
	mH = m.G1
	if mH == 0 {
		goto aN
	}
	bs = fe
aO:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(d == 16) != 0 {
		goto aP
	}
	B = Y
aQ:
	mM = m.G1
	if mM != 0 {
		goto aR
	}
	aA = u - 2
aS:
	mN = m.G1
	if mN == 0 {
		goto aT
	}
	aB = aA
aU:
	mO = m.G1
	if mO|aB != 0 {
		goto aV
	}
	aC = B >> 1
aW:
	nj = m.G1
	if nj == 0 {
		goto aX
	}
aY:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(d == 18) != 0 {
		goto aZ
	}
	cZ = aB
a0:
	nR = m.G1
	if nR == 0 {
		dm = cZ
		aK = aC
		aO = y
		goto k
	}
	fr = cZ
	C = aC
a1:
	nS = m.G1
	if nS != 0 {
		goto a2
	}
	bw = base.B2i32(C&1 == 0)
a3:
	nT = m.G1
	if bw|nT == 0 {
		goto a4
	}
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(d == 19) != 0 {
		goto a5
	}
	f2 = y
a6:
	ft = bw
	aN = f2
a7:
	nW = m.G1
	if nW == 0 {
		goto a8
	}
	bx = ft
a9:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(d == 20) != 0 {
		goto ba
	}
	c4 = bx
bb:
	ou = m.G1
	if ou == 0 {
		dm = c4
		aK = C
		aO = aN
		goto k
	}
	c5 = c4
	aF = C
	bR = aN
bc:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(d == 21) != 0 {
		goto bd
	}
	bG = c5
be:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(d == 22) != 0 {
		goto bf
	}
bg:
	dm = bG
	aK = aF
	aO = bR
k:
	p3 = m.G1
	if p3 == 0 {
		goto bh
	}
	dn = u
	do = dm
	dp = s
bi:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(d == 23) != 0 {
		goto bj
	}
	fU = e
bk:
	fV = fU
	fW = dn
	fX = do
	dq = c
	fY = aK
	fZ = dp
	f3 = aO
bl:
	p7 = m.G1
	if p7 == 0 {
		goto bm
	}
	aL = fV
	bJ = fW
	bK = fX
	bL = dq
	bM = fY
	bN = fZ
	bS = f3
f:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(d == 24) != 0 {
		goto bn
	}
bo:
	qa = m.G1
	if qa == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 36
	f8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ga = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ge = *(*int32)(unsafe.Add(a, uint32(A)+24))
	qk = *(*int64)(unsafe.Add(a, uint32(A)+28))
	gf = *(*int32)(unsafe.Add(a, uint32(A)+4))
	t = f9
	ds = gf
	aa = ga
	ab = gb
	o = gd
	ac = gc
	dt = ge
	p = qk
	goto J
a:
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = l
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf + 4
	qg = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(E)+28)) = n
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 36
	m.StepsLeft = b
	return 0
K:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	d = gm
	goto L
M:
	gp = m.G0
	du = gp + -64
	m.G0 = du
	Q = base.B2i32(t == 0)
	w = du
	goto N
O:
	if Q != 0 {
		aL = t
		bJ = Q
		bK = aa
		bL = ab
		bM = o
		bN = ac
		bS = p
		goto f
	}
	if t&3 != 0 {
		aL = t
		bJ = Q
		bK = aa
		bL = ab
		bM = o
		bN = ac
		bS = p
		goto f
	}
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if gr&31 != 12 {
		aL = t
		bJ = Q
		bK = aa
		bL = ab
		bM = o
		bN = ac
		bS = p
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(t+16)))
	dw = dv & -2
	aP = dw
	bT = dw
	q = dv
	goto P
Q:
	ad = bT
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = base.B2i32(ad == 17961384)
	if ad == 17961384 {
		r = dx
		dz = ad
		goto V
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if bU != 0 {
		ad = bU
		goto bq
	}
	bV = dx
	bW = bU
	goto R
S:
	m.StepsLeft = b - 1
	Fn3988(m, aP, 17961384)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		f = t
		g = aP
		h = bV
		i = bW
		j = o
		k = q
		n = p
		l = 0
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dA = t + 20
	if q&1 == 0 {
		goto br
	}
	bX = dA
bs:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(bX+144))))
	G = gy
	ae = bX
	goto X
br:
	gx = *(*int32)(unsafe.Add(a, uint32(dA)))
	bX = gx
	goto bs
Y:
	dB = gz
	goto Z
aa:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(d == 1) != 0 {
		goto bt
	}
	b3 = t
bu:
	hb = m.G1
	if hb == 0 {
		goto bv
	}
	ag = b3
bw:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(d == 2) != 0 {
		goto bx
	}
	cb = ae
by:
	hO = m.G1
	if hO == 0 {
		fV = ag
		fW = G
		fX = r
		dq = cb
		fY = o
		fZ = q
		f3 = p
		goto bl
	}
	e = ag
	aX = cb
	goto ab
bt:
	aQ = 0
	gB = m.G1
	if gB == 2 {
		goto bz
	}
	H = t
	dC = aQ
	dD = aQ
	dE = aQ
bA:
	gK = m.G1
	if gK == 2 {
		goto bB
	}
	dF = aQ
bC:
	gR = m.G1
	if gR == 0 {
		goto bD
	}
	bZ = H
	aS = dC
	b0 = dD
	b1 = dE
bE:
	gV = m.G1
	dH = 0
	if base.B2i32(gV == dH)|base.B2i32(dF == dH) != 0 {
		goto bF
	}
	aT = aS
bG:
	gY = m.G1
	if gY == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dK = 1
	ha = m.G1
	if ha == dK {
		f = t
		g = G
		h = r
		i = ae
		j = o
		k = q
		n = p
		l = dK
		goto a
	}
	b3 = dJ
	goto bu
bz:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(aR)))
	gH = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	H = gG
	dC = gH
	dD = gJ
	dE = gI
	goto bA
bI:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = b0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 16
	dJ = 0
	goto l
bB:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	dF = gQ
	goto bC
bD:
	gS = m.G0
	bY = gS - 16
	m.G0 = bY
	if H == 0 {
		goto m
	}
	if H&3 != 0 {
		goto m
	}
	af = H + 4
c:
	gT = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	gU = Fn6025(m, gT)
	a = m.M
	b = m.StepsLeft
	bZ = 0
	aS = gU
	b0 = bY + 15
	b1 = bY
	goto bE
m:
	switch H {
	case 0:
		af = 18731348
		goto c
	default:
	case 2:
		goto bJ
	case 6:
		goto bK
	}
	if H&1 != 0 {
		goto bL
	}
	dG = 18732892
bM:
	af = dG
	goto c
bK:
	af = 18731344
	goto c
bJ:
	af = 18731340
	goto c
bL:
	dG = 18731276
	goto bM
bF:
	m.StepsLeft = b - 1
	gW = Fn8399(m, aS, b0, 4621)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		goto bI
	}
	aT = gW
	goto bG
bH:
	if aT == 2 {
		b2 = bZ
		goto n
	}
	dI = aT + 16
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if gZ&32 == 0 {
		b2 = dI
		goto n
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(dI)))
	b2 = g0
n:
	m.G0 = b1 + 16
	dJ = b2
	goto l
bv:
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = b3
	ag = w + 48
	goto bw
bx:
	aV = 0
	hd = m.G1
	if hd == 2 {
		goto bN
	}
	b4 = 16939562
	aW = ag
	dL = aV
	b5 = aV
	dM = aV
bO:
	hn = m.G1
	if hn == 2 {
		goto bP
	}
	b6 = aV
bQ:
	hu = m.G1
	if hu == 0 {
		goto bR
	}
	b8 = dL
	b9 = dM
bS:
	hv = m.G1
	dO = 0
	if base.B2i32(hv == dO)|base.B2i32(b6 == dO) != 0 {
		goto bT
	}
	R = b8
bU:
	hy = m.G1
	if hy == 0 {
		goto bV
	}
	ca = b5
bW:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(b6 == 1) != 0 {
		goto bX
	}
bY:
	hD = m.G1
	if hD == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hN = m.G1
	if hN == 1 {
		f = ag
		g = G
		h = r
		i = ae
		j = o
		k = q
		n = p
		l = 2
		goto a
	}
	cb = dV
	goto by
bN:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 20
	hh = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(ah)))
	hj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	hm = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	b4 = hi
	aW = hm
	dL = hj
	b5 = hk
	dM = hl
	goto bO
p:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = dU
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = b4
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = dT
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = b9
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 20
	dV = 0
	goto o
bP:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	b6 = ht
	goto bQ
bR:
	dN = m.G0
	b7 = dN - 16
	m.G0 = b7
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = aW
	b8 = dN
	b9 = b7
	goto bS
bT:
	m.StepsLeft = b - 1
	hw = Fn7527(m, 120)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		dS = b8
		dT = b5
		dU = 0
		goto p
	}
	R = hw
	goto bU
bV:
	dP = R + 16
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if hz&32 != 0 {
		goto b0
	}
	dQ = dP
b1:
	ca = dQ
	goto bW
b0:
	hA = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = hA
	goto b1
bX:
	m.StepsLeft = b - 1
	Fn7414(m, R, ca, b4, aW)
	a = m.M
	b = m.StepsLeft
	dR = 1
	hC = m.G1
	if hC == dR {
		dS = R
		dT = ca
		dU = dR
		goto p
	}
	goto bY
bZ:
	m.G0 = b9 + 16
	dV = R
	goto o
ac:
	dW = 2
	aj = 0
	hQ = m.G1
	if hQ == dW {
		goto b2
	}
	aY = dW
	dX = aj
	dY = aj
	dZ = aj
	d0 = aj
b3:
	h0 = m.G1
	if h0 == 2 {
		goto b4
	}
	aZ = aj
b5:
	h7 = m.G1
	if h7 == 0 {
		goto b6
	}
	al = dX
	am = dY
	an = dZ
	a0 = d0
b7:
	ib = m.G1
	if ib == 0 {
		goto b8
	}
	a1 = aY
b9:
	ic = m.G1
	d5 = 0
	if base.B2i32(ic == d5)|base.B2i32(aZ == d5) != 0 {
		goto ca
	}
	ao = al
cb:
	ig = m.G1
	if ig == 0 {
		goto cc
	}
	S = a1
	d7 = ao
cd:
	ih = m.G1
	if ih == 0 {
		goto ce
	}
	a2 = d7
cf:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(aZ == 1) != 0 {
		goto cg
	}
	T = a2
ch:
	il = m.G1
	if il == 0 {
		goto ci
	}
	cd = am
cj:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(aZ == 2) != 0 {
		goto ck
	}
	ce = S
cl:
	ip = m.G1
	if ip == 0 {
		goto cm
	}
cn:
	eb = T
co:
	ir = m.G1
	if ir == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iB = m.G1
	if iB == 1 {
		f = e
		g = G
		h = r
		i = aX
		j = o
		k = q
		n = p
		l = 3
		goto a
	}
	aq = ec
	goto ad
b2:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 20
	hU = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(ak)))
	hW = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	hZ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aY = hV
	dX = hZ
	dY = hW
	dZ = hX
	d0 = hY
	goto b3
g:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = ci
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cf
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = a0
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 20
	ec = 0
	goto q
b4:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	aZ = h6
	goto b5
b6:
	h8 = m.G0
	d1 = h8 - 16
	m.G0 = d1
	d2 = aY + 17
	d3 = 24
	if uint32(d3) < uint32(d2) {
		goto cq
	}
	cc = d3
cr:
	m.StepsLeft = b - 1
	h9 = Fn4548(m, cc)
	a = m.M
	b = m.StepsLeft
	ia = *(*int32)(unsafe.Add(a, _consts[8]))
	al = base.B2i32(h9 == 0)
	am = cc
	an = d1
	a0 = ia
	goto b7
cq:
	cc = d2
	goto cr
b8:
	if al != 0 {
		S = aY
		d7 = al
		goto cd
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = d4
	a1 = d4
	goto b9
ca:
	m.StepsLeft = b - 1
	id = Fn4431(m, a1, a0, 5, am)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		cf = a1
		cg = al
		ch = am
		ci = 0
		goto g
	}
	ao = id
	goto cb
cc:
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+16))) = uint8(d6)
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = d6
	eb = ao
	goto co
ce:
	d8 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = d8
	a2 = d8
	goto cf
cg:
	m.StepsLeft = b - 1
	ij = Fn4431(m, a2, a0, 8197, 24)
	a = m.M
	b = m.StepsLeft
	d9 = 1
	ik = m.G1
	if ik == d9 {
		cf = S
		cg = a2
		ch = am
		ci = d9
		goto g
	}
	T = ij
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(T+20))) = S
	*(*int64)(unsafe.Add(a, uint32(T+12))) = 0
	cd = T + 16
	goto cj
ck:
	ea = 1
	m.StepsLeft = b - 1
	in = Fn4586(m, S, ea)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == ea {
		cf = S
		cg = T
		ch = cd
		ci = 2
		goto g
	}
	ce = in
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(iq)
	goto cn
cp:
	m.G0 = an + 16
	ec = eb
	goto q
ae:
	m.StepsLeft = b - 1
	iD = Fn7534(m, aq, 16941175, 2)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		f = e
		g = aq
		h = r
		i = aX
		j = o
		k = q
		n = p
		l = 4
		goto a
	}
	c = iD
	goto af
ag:
	a3 = 0
	iG = m.G1
	if iG == 2 {
		goto cs
	}
	I = e
	ed = a3
	ee = a3
	ef = a3
ct:
	iP = m.G1
	if iP == 2 {
		goto cu
	}
	eg = a3
cv:
	iW = m.G1
	if iW == 0 {
		goto cw
	}
	ck = I
	a5 = ed
	cl = ee
	cm = ef
cx:
	i0 = m.G1
	ei = 0
	if base.B2i32(i0 == ei)|base.B2i32(eg == ei) != 0 {
		goto cy
	}
	a6 = a5
cz:
	i3 = m.G1
	if i3 == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jf = m.G1
	if jf == 1 {
		f = e
		g = aq
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 5
		goto a
	}
	a8 = ek
	goto ah
cs:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 16
	iK = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(a4)))
	iM = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	I = iL
	ed = iM
	ee = iO
	ef = iN
	goto ct
cB:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = 0
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ck
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cl
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 16
	ek = 0
	goto r
cu:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	eg = iV
	goto cv
cw:
	iX = m.G0
	cj = iX - 16
	m.G0 = cj
	if I == 0 {
		goto s
	}
	if I&3 != 0 {
		goto s
	}
	ar = I + 4
d:
	iY = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.StepsLeft = b - 1
	iZ = Fn6025(m, iY)
	a = m.M
	b = m.StepsLeft
	ck = 0
	a5 = iZ
	cl = cj + 15
	cm = cj
	goto cx
s:
	switch I {
	case 0:
		ar = 18731348
		goto d
	default:
	case 2:
		goto cC
	case 6:
		goto cD
	}
	if I&1 != 0 {
		goto cE
	}
	eh = 18732892
cF:
	ar = eh
	goto d
cD:
	ar = 18731344
	goto d
cC:
	ar = 18731340
	goto d
cE:
	eh = 18731276
	goto cF
cy:
	m.StepsLeft = b - 1
	i1 = Fn8399(m, a5, cl, 4621)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		goto cB
	}
	a6 = i1
	goto cz
cA:
	if a6 == 2 {
		cn = ck
		goto t
	}
	ej = a6 + 16
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	if i4&32 == 0 {
		cn = ej
		goto t
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ej)))
	cn = i5
t:
	m.G0 = cm + 16
	ek = cn
	goto r
ai:
	el = 0
	jh = m.G1
	if jh == 2 {
		goto cG
	}
	cp = c
	as = a8
	cq = el
cH:
	jp = m.G1
	if jp == 2 {
		goto cI
	}
	cr = el
cJ:
	jw = m.G1
	if jw == 0 {
		goto cK
	}
	a9 = cp
cL:
	jy = m.G1
	em = 0
	if base.B2i32(jy == em)|base.B2i32(cr == em) != 0 {
		goto cM
	}
cN:
	jA = m.G1
	if jA == 0 {
		goto cO
	}
	ba = a9
cP:
	jB = m.G1
	if jB == 0 {
		goto cQ
	}
	cs = cq
cR:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(cr == 1) != 0 {
		goto cS
	}
	ep = ba
cT:
	jG = m.G1
	if jG == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jQ = m.G1
	if jQ == 1 {
		f = e
		g = a8
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 6
		goto a
	}
	cu = et
	goto aj
cG:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 12
	jl = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(jl)))
	jm = *(*int32)(unsafe.Add(a, uint32(co)))
	jn = *(*int32)(unsafe.Add(a, uint32(co)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(co)+8))
	cp = jm
	as = jn
	cq = jo
	goto cH
v:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = es
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = eq
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = er
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 12
	et = 0
	goto u
cI:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	cr = jv
	goto cJ
cK:
	if as != 0 {
		ba = cp
		goto cP
	}
	jx = *(*int32)(unsafe.Add(a, _consts[19]))
	a9 = jx
	goto cL
cM:
	en = 0
	m.StepsLeft = b - 1
	Fn3962(m, a9, 16845058, en)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		eq = a9
		er = cq
		es = en
		goto v
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	m.StepsLeft = b - 1
	jC = Fn9825(m, as)
	a = m.M
	b = m.StepsLeft
	cs = jC
	goto cR
cS:
	m.StepsLeft = b - 1
	jE = Fn7534(m, ba, as, cs)
	a = m.M
	b = m.StepsLeft
	eo = 1
	jF = m.G1
	if jF == eo {
		eq = ba
		er = cs
		es = eo
		goto v
	}
	ep = jE
	goto cT
cU:
	et = ep
	goto u
ak:
	eu = 1
	m.StepsLeft = b - 1
	jS = Fn7534(m, c, 16992375, eu)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == eu {
		f = e
		g = cu
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 7
		goto a
	}
	cv = jS
	goto al
am:
	ev = 0
	jV = m.G1
	if jV == 2 {
		goto cV
	}
	cx = c
	at = 16783929
	cy = ev
cW:
	j3 = m.G1
	if j3 == 2 {
		goto cX
	}
	cz = ev
cY:
	ka = m.G1
	if ka == 0 {
		goto cZ
	}
	bb = cx
c0:
	kc = m.G1
	ew = 0
	if base.B2i32(kc == ew)|base.B2i32(cz == ew) != 0 {
		goto c1
	}
c2:
	ke = m.G1
	if ke == 0 {
		goto c3
	}
	bc = bb
c4:
	kf = m.G1
	if kf == 0 {
		goto c5
	}
	cA = cy
c6:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(cz == 1) != 0 {
		goto c7
	}
	ez = bc
c8:
	kk = m.G1
	if kk == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ku = m.G1
	if ku == 1 {
		f = e
		g = cv
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 8
		goto a
	}
	cC = eD
	goto an
cV:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 12
	jZ = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	j1 = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	cx = j0
	at = j1
	cy = j2
	goto cW
x:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = eC
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = eA
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = eB
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 12
	eD = 0
	goto w
cX:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	cz = j9
	goto cY
cZ:
	if at != 0 {
		bc = cx
		goto c4
	}
	kb = *(*int32)(unsafe.Add(a, _consts[19]))
	bb = kb
	goto c0
c1:
	ex = 0
	m.StepsLeft = b - 1
	Fn3962(m, bb, 16845058, ex)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		eA = bb
		eB = cy
		eC = ex
		goto x
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	m.StepsLeft = b - 1
	kg = Fn9825(m, at)
	a = m.M
	b = m.StepsLeft
	cA = kg
	goto c6
c7:
	m.StepsLeft = b - 1
	ki = Fn7534(m, bc, at, cA)
	a = m.M
	b = m.StepsLeft
	ey = 1
	kj = m.G1
	if kj == ey {
		eA = bc
		eB = cA
		eC = ey
		goto x
	}
	ez = ki
	goto c8
c9:
	eD = ez
	goto w
ao:
	eE = 1
	m.StepsLeft = b - 1
	kw = Fn7534(m, c, 16941167, eE)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == eE {
		f = e
		g = cC
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 9
		goto a
	}
	cD = kw
	goto ap
aq:
	bd = 0
	kz = m.G1
	if kz == 2 {
		goto da
	}
	x = e
	au = bd
	eF = bd
	P = 0
db:
	kH = m.G1
	if kH == 2 {
		goto dc
	}
	av = bd
dd:
	kO = m.G1
	if kO != 0 {
		goto de
	}
	U = base.B2i32(x == 0)
df:
	kP = m.G1
	if kP == 0 {
		goto dg
	}
	eI = bd
	V = au
	W = U
dh:
	kR = m.G1
	if kR == 0 {
		goto di
	}
dj:
	kS = m.G1
	eK = 0
	if base.B2i32(kS == eK)|base.B2i32(av == eK) != 0 {
		goto dk
	}
dl:
	kU = m.G1
	if kU == 0 {
		goto dm
	}
dn:
	kV = m.G1
	if kV == 0 {
		goto do
	}
	cF = x
	bO = P
dp:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(av == 1) != 0 {
		goto dq
	}
	cG = cF
dr:
	k1 = m.G1
	if k1 == 0 {
		goto ds
	}
	X = cG
	aw = V
	ax = W
	aM = bO
h:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(av == 2) != 0 {
		goto dt
	}
du:
	k4 = m.G1
	if k4 == 0 {
		goto dv
	}
	eP = X
	eQ = aw
	eR = ax
	f0 = aM
dw:
	k5 = m.G1
	if k5 == 0 {
		goto dx
	}
	cH = eP
dy:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(av == 3) != 0 {
		goto dz
	}
dA:
	k9 = m.G1
	if k9 == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	lj = m.G1
	if lj == 1 {
		f = e
		g = cD
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 10
		goto a
	}
	J = cI
	goto ar
da:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 20
	kD = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(be)))
	kF = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ql = *(*int64)(unsafe.Add(a, uint32(be)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(be)+16))
	x = kE
	au = kG
	eF = kF
	P = ql
	goto db
e:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = bj
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bg
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = bh
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 20
	cI = 0
	goto i
dc:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 4
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	av = kN
	goto dd
de:
	U = eF
	goto df
dg:
	if U != 0 {
		X = x
		aw = au
		ax = U
		aM = P
		goto h
	}
	if x&3 != 0 {
		X = x
		aw = au
		ax = U
		aM = P
		goto h
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if kQ&31 != 12 {
		X = x
		aw = au
		ax = U
		aM = P
		goto h
	}
	eG = *(*int32)(unsafe.Add(a, uint32(x+16)))
	eH = eG & -2
	eI = eH
	V = eG
	W = eH
	goto dh
di:
	cE = eI
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cE == 17961384 {
		goto dn
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(cE+52)))
	if eJ != 0 {
		cE = eJ
		goto dC
	}
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn3988(m, W, 17961384)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		bg = x
		bh = V
		bi = W
		bP = P
		bj = 0
		goto e
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
do:
	eL = x + 20
	if V&1 == 0 {
		goto dD
	}
	bf = eL
dE:
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(bf+144))))
	if kX == 0 {
		eP = bf
		eQ = V
		eR = W
		f0 = P
		goto dw
	}
	dr = *(*int64)(unsafe.Add(a, uint32(bf)))
	eM = base.B2i32(1073741823 < uint64(dr))
	if eM == 0 {
		goto dF
	}
	cF = eM
	bO = dr
	goto dp
dD:
	kW = *(*int32)(unsafe.Add(a, uint32(eL)))
	bf = kW
	goto dE
dF:
	eN = 1
	cI = base.I32_wrap_i64(dr)<<(uint(eN)%32) | eN
	goto i
dq:
	m.StepsLeft = b - 1
	kZ = Fn3257(m, bO)
	a = m.M
	b = m.StepsLeft
	eO = 1
	k0 = m.G1
	if k0 == eO {
		bg = cF
		bh = V
		bi = W
		bP = bO
		bj = eO
		goto e
	}
	cG = kZ
	goto dr
ds:
	cI = cG
	goto i
dt:
	m.StepsLeft = b - 1
	Fn3989(m, X, 16798681)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		bg = X
		bh = aw
		bi = ax
		bP = aM
		bj = 2
		goto e
	}
	goto du
dv:
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	k6 = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = k6
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn3962(m, cH, 16798686, 0)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		bg = cH
		bh = eQ
		bi = eR
		bP = f0
		bj = 3
		goto e
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	bl = cD
	goto at
au:
	eS = J >> 1
	eT = eS
	bQ = base.I64_extend_i32_s(eS)
	goto ax
av:
	m.StepsLeft = b - 1
	qm = Fn5898(m, J)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		f = e
		g = bl
		h = r
		i = c
		j = o
		k = J
		n = p
		l = 11
		goto a
	}
	f1 = qm
	goto aw
ay:
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = bQ
	bm = w + 32
	goto az
aA:
	eU = 0
	lq = m.G1
	if lq == 2 {
		goto dG
	}
	cJ = c
	cK = 16781730
	ay = bm
	eV = eU
dH:
	lz = m.G1
	if lz == 2 {
		goto dI
	}
	eW = eU
dJ:
	lG = m.G1
	if lG == 0 {
		goto dK
	}
	cM = eV
dL:
	lI = m.G1
	eX = 0
	if base.B2i32(lI == eX)|base.B2i32(eW == eX) != 0 {
		goto dM
	}
	eY = ay
dN:
	lL = m.G1
	if lL == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lV = m.G1
	if lV == 1 {
		f = e
		g = bm
		h = r
		i = c
		j = o
		k = J
		n = bQ
		l = 12
		goto a
	}
	e0 = eZ
	goto aB
dG:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 16
	lu = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = *(*int32)(unsafe.Add(a, uint32(bn)))
	lw = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	cJ = lv
	cK = lw
	ay = lx
	eV = ly
	goto dH
dP:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = 0
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cJ
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = cM
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 16
	eZ = 0
	goto y
dI:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	eW = lF
	goto dJ
dK:
	lH = m.G0
	cL = lH - 16
	m.G0 = cL
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = ay
	cM = cL
	goto dL
dM:
	m.StepsLeft = b - 1
	lJ = Fn7409(m, cJ, cK, ay)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		goto dP
	}
	eY = lJ
	goto dN
dO:
	m.G0 = cM + 16
	eZ = eY
	goto y
aC:
	e1 = 1
	e2 = 17961468
	goto aD
aF:
	m.StepsLeft = b - 1
	lY = Fn7534(m, c, 16992332, 2)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		f = e
		g = u
		h = cN
		i = c
		j = Y
		k = s
		n = y
		l = 13
		goto a
	}
	e3 = lY
	goto aG
aH:
	l2 = *(*int32)(unsafe.Add(a, uint32(s-4)))
	bp = l2
	goto aI
aJ:
	e4 = 0
	l4 = m.G1
	if l4 == 2 {
		goto dQ
	}
	cP = c
	az = bp
	cQ = e4
dR:
	mc = m.G1
	if mc == 2 {
		goto dS
	}
	cR = e4
dT:
	mj = m.G1
	if mj == 0 {
		goto dU
	}
	bq = cP
dV:
	ml = m.G1
	e5 = 0
	if base.B2i32(ml == e5)|base.B2i32(cR == e5) != 0 {
		goto dW
	}
dX:
	mn = m.G1
	if mn == 0 {
		goto dY
	}
	br = bq
dZ:
	mo = m.G1
	if mo == 0 {
		goto d0
	}
	cS = cQ
d1:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(cR == 1) != 0 {
		goto d2
	}
	e8 = br
d3:
	mt = m.G1
	if mt == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	mD = m.G1
	if mD == 1 {
		f = e
		g = u
		h = bp
		i = c
		j = Y
		k = s
		n = y
		l = 14
		goto a
	}
	cU = fc
	goto aK
dQ:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 12
	l8 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(l8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(cO)))
	ma = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	cP = l9
	az = ma
	cQ = mb
	goto dR
A:
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = fb
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 4
	mz = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = e9
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = fa
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 12
	fc = 0
	goto z
dS:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 4
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	cR = mi
	goto dT
dU:
	if az != 0 {
		br = cP
		goto dZ
	}
	mk = *(*int32)(unsafe.Add(a, _consts[19]))
	bq = mk
	goto dV
dW:
	e6 = 0
	m.StepsLeft = b - 1
	Fn3962(m, bq, 16845058, e6)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		e9 = bq
		fa = cQ
		fb = e6
		goto A
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	m.StepsLeft = b - 1
	mp = Fn9825(m, az)
	a = m.M
	b = m.StepsLeft
	cS = mp
	goto d1
d2:
	m.StepsLeft = b - 1
	mr = Fn7534(m, br, az, cS)
	a = m.M
	b = m.StepsLeft
	e7 = 1
	ms = m.G1
	if ms == e7 {
		e9 = br
		fa = cS
		fb = e7
		goto A
	}
	e8 = mr
	goto d3
d4:
	fc = e8
	goto z
aL:
	fd = 1
	m.StepsLeft = b - 1
	mF = Fn7534(m, c, 16941167, fd)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == fd {
		f = e
		g = u
		h = cU
		i = c
		j = Y
		k = s
		n = y
		l = 15
		goto a
	}
	fe = mF
	goto aM
aN:
	mI = *(*int32)(unsafe.Add(a, uint32(s)))
	bs = mI
	goto aO
aP:
	m.StepsLeft = b - 1
	mK = m.T0[bs].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		f = e
		g = u
		h = bs
		i = c
		j = Y
		k = s
		n = y
		l = 16
		goto a
	}
	B = mK
	goto aQ
aR:
	aA = bs
	goto aS
aT:
	switch aA {
	case 0:
	default:
		c5 = aA
		aF = B
		bR = y
		goto bc
	case 4:
		fr = aA
		C = B
		goto a1
	}
	aB = base.B2i32(B&1 == 0)
	goto aU
aV:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(d == 17) != 0 {
		goto d5
	}
	fk = B
d6:
	aC = fk
	goto aW
d5:
	mQ = m.G1
	if mQ == 2 {
		goto d7
	}
	bt = B
d8:
	mX = m.G1
	mY = m.G1
	if mY == 2 {
		goto d9
	}
	ff = 0
ea:
	if base.B2i32(mX == 0)|base.B2i32(ff == 0) != 0 {
		goto eb
	}
	fh = bt
ec:
	m7 = m.G1
	if m7 == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ni = m.G1
	if ni == 1 {
		f = e
		g = u
		h = aB
		i = c
		j = B
		k = s
		n = y
		l = 17
		goto a
	}
	fk = fj
	goto d6
d7:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 4
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	bt = mW
	goto d8
ee:
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = fg
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	fi = 4
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + fi
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = bt
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + fi
	fj = 0
	goto B
d9:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 4
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	ff = m4
	goto ea
eb:
	fg = 0
	m.StepsLeft = b - 1
	m5 = Fn5895(m, bt, fg)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		goto ee
	}
	fh = m5
	goto ec
ed:
	fj = fh
	goto B
aX:
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	goto aY
aZ:
	fl = 0
	nl = m.G1
	if nl == 2 {
		goto ef
	}
	cV = c
	cW = 16836461
	aD = w
	fm = fl
eg:
	nu = m.G1
	if nu == 2 {
		goto eh
	}
	fn = fl
ei:
	nB = m.G1
	if nB == 0 {
		goto ej
	}
	cY = fm
ek:
	nD = m.G1
	fo = 0
	if base.B2i32(nD == fo)|base.B2i32(fn == fo) != 0 {
		goto el
	}
	fp = aD
em:
	nG = m.G1
	if nG == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	nQ = m.G1
	if nQ == 1 {
		f = e
		g = u
		h = aB
		i = c
		j = aC
		k = s
		n = y
		l = 18
		goto a
	}
	cZ = fq
	goto a0
ef:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 16
	np = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(np)))
	nq = *(*int32)(unsafe.Add(a, uint32(bu)))
	nr = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	nt = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	cV = nq
	cW = nr
	aD = ns
	fm = nt
	goto eg
eo:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = 0
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 4
	nM = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cV
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = cY
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 16
	fq = 0
	goto C
eh:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 4
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	fn = nA
	goto ei
ej:
	nC = m.G0
	cX = nC - 16
	m.G0 = cX
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = aD
	cY = cX
	goto ek
el:
	m.StepsLeft = b - 1
	nE = Fn7409(m, cV, cW, aD)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		goto eo
	}
	fp = nE
	goto em
en:
	m.G0 = cY + 16
	fq = fp
	goto C
a2:
	bw = fr
	goto a3
a4:
	fs = C >> 1
	ft = fs
	aN = base.I64_extend_i32_s(fs)
	goto a7
a5:
	m.StepsLeft = b - 1
	qn = Fn5898(m, C)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		f = e
		g = u
		h = bw
		i = c
		j = C
		k = s
		n = y
		l = 19
		goto a
	}
	f2 = qn
	goto a6
a8:
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aN
	bx = w + 16
	goto a9
ba:
	fu = 0
	nY = m.G1
	if nY == 2 {
		goto ep
	}
	c0 = c
	c1 = 16781730
	aE = bx
	fv = fu
eq:
	n7 = m.G1
	if n7 == 2 {
		goto er
	}
	fw = fu
es:
	oe = m.G1
	if oe == 0 {
		goto et
	}
	c3 = fv
eu:
	og = m.G1
	fx = 0
	if base.B2i32(og == fx)|base.B2i32(fw == fx) != 0 {
		goto ev
	}
	fy = aE
ew:
	oj = m.G1
	if oj == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ot = m.G1
	if ot == 1 {
		f = e
		g = u
		h = bx
		i = c
		j = C
		k = s
		n = aN
		l = 20
		goto a
	}
	c4 = fz
	goto bb
ep:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 16
	n2 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(n2)))
	n3 = *(*int32)(unsafe.Add(a, uint32(by)))
	n4 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	n6 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	c0 = n3
	c1 = n4
	aE = n5
	fv = n6
	goto eq
ey:
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = 0
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 4
	op = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = c0
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = c3
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os + 16
	fz = 0
	goto D
er:
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa - 4
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	fw = od
	goto es
et:
	of = m.G0
	c2 = of - 16
	m.G0 = c2
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = aE
	c3 = c2
	goto eu
ev:
	m.StepsLeft = b - 1
	oh = Fn7409(m, c0, c1, aE)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		goto ey
	}
	fy = oh
	goto ew
ex:
	m.G0 = c3 + 16
	fz = fy
	goto D
bd:
	c6 = 0
	ow = m.G1
	if ow == 2 {
		goto ez
	}
	bA = aF
	bB = c6
	aG = c6
eA:
	oE = m.G1
	if oE == 2 {
		goto eB
	}
	D = c6
eC:
	oL = m.G1
	fA = 0
	if base.B2i32(oL == fA)|base.B2i32(D == fA) != 0 {
		goto eD
	}
	bC = bA
eE:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(D == 1) != 0 {
		goto eF
	}
	v = bC
eG:
	oR = m.G1
	if oR == 0 {
		goto eH
	}
	aH = bB
eI:
	oT = m.G1
	if aH != 0 {
		goto eJ
	}
	fC = 1
eK:
	if fC != 0 {
		goto eL
	}
	Z = aH
eM:
	oX = m.G1
	if oX == 0 {
		goto eN
	}
	c9 = aG
eO:
	oZ = m.G1
	if oZ|c9 == 0 {
		goto eP
	}
	bD = c9
eQ:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(D == 3) != 0 {
		goto eR
	}
	bE = Z
eS:
	o3 = m.G1
	if o3 == 0 {
		goto eT
	}
	aI = bE
	da = bD
eU:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(D == 4) != 0 {
		goto eV
	}
	aJ = da
eW:
	o7 = m.G1
	if o7 == 0 {
		goto eX
	}
	db = aI
eY:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(D == 5) != 0 {
		goto eZ
	}
	dc = db
e0:
	pc = m.G1
	if dc != 0 {
		goto e1
	}
	fG = 1
e2:
	if fG == 0 {
		bF = v
		goto j
	}
	fH = dc
	fI = aJ
e3:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(D == 6) != 0 {
		goto e4
	}
	fJ = v
e5:
	bF = fJ
j:
	pg = m.G1
	if pg == 0 {
		goto e6
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	pq = m.G1
	if pq == 1 {
		f = e
		g = u
		h = c5
		i = c
		j = aF
		k = s
		n = bR
		l = 21
		goto a
	}
	bG = fK
	goto be
ez:
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz - 12
	oA = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(oA)))
	oB = *(*int32)(unsafe.Add(a, uint32(c7)))
	oC = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	oD = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	bA = oB
	bB = oD
	aG = oC
	goto eA
b:
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = O
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 4
	pm = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = K
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = N
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 12
	fK = 0
	goto E
eB:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 4
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	D = oK
	goto eC
eD:
	c8 = 0
	m.StepsLeft = b - 1
	oM = Fn8681(m, bA, 2865, c8, c8)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		K = bA
		L = bB
		N = aG
		O = c8
		goto b
	}
	bC = oM
	goto eE
eF:
	m.StepsLeft = b - 1
	oP = Fn7555(m, bC)
	a = m.M
	b = m.StepsLeft
	fB = 1
	oQ = m.G1
	if oQ == fB {
		K = bC
		L = bB
		N = aG
		O = fB
		goto b
	}
	v = oP
	goto eG
eH:
	m.StepsLeft = b - 1
	oS = Fn3590(m)
	a = m.M
	b = m.StepsLeft
	aH = oS
	goto eI
eJ:
	fC = oT
	goto eK
eL:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(D == 2) != 0 {
		goto e7
	}
	fD = aH
e8:
	Z = fD
	goto eM
e7:
	m.StepsLeft = b - 1
	oV = Fn3586(m)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		K = v
		L = aH
		N = aG
		O = 2
		goto b
	}
	fD = oV
	goto e8
eN:
	oY = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	c9 = base.B2i32(oY != 1)
	goto eO
eP:
	m.StepsLeft = b - 1
	fE = Fn3534(m, Z)
	a = m.M
	b = m.StepsLeft
	fF = base.B2i32(fE == 0)
	if fE == 0 {
		aI = Z
		da = fF
		goto eU
	}
	bD = fF
	goto eQ
eR:
	m.StepsLeft = b - 1
	o1 = Fn7511(m, v)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		K = v
		L = Z
		N = bD
		O = 3
		goto b
	}
	bE = o1
	goto eS
eT:
	if bE == 0 {
		fH = bE
		fI = bD
		goto e3
	}
	bF = v
	goto j
eV:
	m.StepsLeft = b - 1
	o5 = Fn3539(m, v)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == 1 {
		K = v
		L = aI
		N = da
		O = 4
		goto b
	}
	aJ = o5
	goto eW
eX:
	o8 = base.B2i32(aI == aJ)
	if aI == aJ {
		bF = v
		goto j
	}
	db = o8
	goto eY
eZ:
	m.StepsLeft = b - 1
	pa = Fn7511(m, v)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		K = v
		L = db
		N = aJ
		O = 5
		goto b
	}
	dc = pa
	goto e0
e1:
	fG = pc
	goto e2
e4:
	m.StepsLeft = b - 1
	pe = Fn7628(m, v)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		K = v
		L = fH
		N = fI
		O = 6
		goto b
	}
	fJ = pe
	goto e5
e6:
	fK = bF
	goto E
bf:
	de = 0
	ps = m.G1
	if ps == 2 {
		goto e9
	}
	dg = c
	z = bG
	fL = de
fa:
	pA = m.G1
	if pA == 2 {
		goto fb
	}
	dh = de
fc:
	pH = m.G1
	if pH == 0 {
		goto fd
	}
	fM = de
	bH = fL
fe:
	pJ = m.G1
	if pJ == 0 {
		goto ff
	}
fg:
	pL = m.G1
	fN = 0
	if base.B2i32(pL == fN)|base.B2i32(dh == fN) != 0 {
		goto fh
	}
	dj = z
fi:
	pO = m.G1
	if pO == 0 {
		goto fj
	}
fk:
	dk = dj
fl:
	pP = m.G1
	if base.B2i32(pP == 0)|base.B2i32(dh == 1) != 0 {
		goto fm
	}
fn:
	pS = m.G1
	if pS == 0 {
		goto fo
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	p2 = m.G1
	if p2 == 1 {
		f = e
		g = u
		h = bG
		i = c
		j = aF
		k = s
		n = bR
		l = 22
		goto a
	}
	goto bg
e9:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 12
	pw = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(pw)))
	px = *(*int32)(unsafe.Add(a, uint32(df)))
	py = *(*int32)(unsafe.Add(a, uint32(df)+4))
	pz = *(*int32)(unsafe.Add(a, uint32(df)+8))
	dg = px
	z = py
	fL = pz
	goto fa
G:
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = fQ
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 4
	pY = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dg
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = fP
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = bH
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 + 12
	goto F
fb:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 4
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	dh = pG
	goto fc
fd:
	pI = m.G0
	di = pI - 16
	m.G0 = di
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = z
	fM = base.B2i32(z == 0)
	bH = di
	goto fe
ff:
	if fM != 0 {
		goto H
	}
	if z&3 != 0 {
		goto H
	}
	pK = *(*int32)(unsafe.Add(a, uint32(z)))
	if pK&31 == 5 {
		dk = z
		goto fl
	}
H:
	goto fg
fh:
	m.StepsLeft = b - 1
	pM = Fn6063(m, z, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == 1 {
		fP = z
		fQ = 0
		goto G
	}
	dj = pM
	goto fi
fj:
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = dj
	goto fk
fm:
	m.StepsLeft = b - 1
	pQ = Fn7602(m, dg, dk)
	a = m.M
	b = m.StepsLeft
	fO = 1
	pR = m.G1
	if pR == fO {
		fP = dk
		fQ = fO
		goto G
	}
	goto fn
fo:
	m.G0 = bH + 16
	goto F
bh:
	fR = s + 8
	bI = u + 1
	fS = base.B2i32(bI != 13)
	if bI != 13 {
		u = bI
		cN = fS
		Y = aK
		s = fR
		y = aO
		goto aE
	}
	dn = bI
	do = fS
	dp = fR
	goto bi
bj:
	fT = 1
	m.StepsLeft = b - 1
	p5 = Fn7534(m, c, 16940310, fT)
	a = m.M
	b = m.StepsLeft
	p6 = m.G1
	if p6 == fT {
		f = e
		g = dn
		h = do
		i = c
		j = aK
		k = dp
		n = aO
		l = 23
		goto a
	}
	fU = p5
	goto bk
bm:
	m.G0 = w - -64
	m.StepsLeft = b
	return dq
bn:
	m.StepsLeft = b - 1
	Fn3989(m, aL, 16798681)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		f = aL
		g = bJ
		h = bK
		i = bL
		j = bM
		k = bN
		n = bS
		l = 24
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cL, cM, cN, cO, cP, g, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var z, c, af, Q, C, bo, bp, aH, aI, cZ, c0, c1, c2, c3, c4, c5 int32
	var j, c6, c7, bq, ag, h, c8, br, bs, c9, da, aJ, db, aK, dc, bt int32
	var bu, R, ah, ai, dd, aL, de, df, o, dg, dh, aM, di, aN, aO, F int32
	var A, dj, dk, dl, dm, dn, do, aP, dp, dq, dr, S, T, aj, ds, dt int32
	var du, dv, dw, dx, dy, aQ, dz, dA, bv, dB, dC, bw, bx, dD, dE, aR int32
	var dF, ak, dG, dH, by, dI, bz, dJ, bA, bB, dK, dL, dM, dN, dO, dP int32
	var aS, dQ, dR, dS, aT, dT, k, dU, dV, aU, dW, dX, dY, aV, dZ, al int32
	var d0, d1, d2, aW, d3, bC, aX, d4, d5, d6, bD, d7, D, bE, d8, d9 int32
	var ea, am, eb, an, ec, bF, ao, ed, aY, G, bG, bH, bI, bJ, aZ, bK int32
	var bL, bM, a0, bN, bO, ee, U, a1, V, ap, W, X, a2, ef, aq, eg int32
	var eh, ei, ej, ek, ar, el, em, en, eo, as, bP, bQ, bR, ep, eq, er int32
	var es, et, eu, ev, bS, ew, bT, bU, a3, e, a4, ex, a5, at, a6, ey int32
	var bV, ez, eA, au, eB, eC, bW, bX, eD, eE, eF, eG, eH, eI, eJ, av int32
	var eK, eL, eM, aw, eN, Y, eO, eP, eQ, bY, bZ, H, Z, aa, I, eR int32
	var eS, eT, b0, eU, b1, b2, l, b3, eV, a7, a8, a9, ba, d, eW, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ax, ay, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, J, e5, e6, e7, e8, e9, fa, fb, ce, fc, fd, fe, ff int32
	var az, fg, cf, fh, fi, cg, fj, fk, fl, fm, fn, fo, ch, fp, fq, fr int32
	var fs, ft, ci, fu, bb, fv, cj, fw, aA, fx, fy, fz, fA, fB, fC, bc int32
	var fD, fE, fF, ck, cl, K, fG, fH, fI, fJ, fK, fL, fM, bd, fN, cm int32
	var aB, aC, fO, cn, be, fP, co, fQ, fR, fS, fT, fU, fV, fW, L, fX int32
	var fY, fZ, f0, f1, f2, f3, cp, f4, f5, f6, f7, aD, f8, cq, f9, ga int32
	var cr, gb, gc, gd, ge, gf, gg, cs, gh, gi, gj, gk, gl, ct, gm, cu int32
	var gn, gp, cv, bf, cw, cx, gq, gr, gs, gt, gu, gv, gw, gx, N, gy int32
	var gz, gA, gB, gC, gD, gE, cy, gF, gG, gH, gI, bg, gJ, cz, gK, gL int32
	var gM, gN, gO, gP, gQ, gR, cA, gS, gT, gU, gV, gW, cB, gX, gY, cC int32
	var bh, gZ, cD, cE, g0, g1, g2, g3, g4, g5, bi, g6, g7, g8, g9, ha int32
	var f, hb, n, hc, p, q, r, s, t, u, v, hd, he, hf, hg, hh int32
	var hi, i, hj, hk, hl int32
	var cF, hm, hn, O, P, bj, bk, bl, bm, ab, ac, cG, cH, cI, w, aE int64
	var cJ, bn, E, cK, ho, ad, ae, aF, aG, x, y int64
	_ = gK
	B = 0
	cF = 0
	cL = m.G1
	if cL == 2 {
		goto q
	}
	z = l0
	c = l1
	af = l2
	Q = l3
	C = l4
	bo = B
	bp = B
	aH = B
	aI = B
	O = cF
	P = cF
r:
	cZ = m.G1
	if cZ == 2 {
		goto s
	}
	j = B
t:
	c6 = m.G1
	if c6 == 0 {
		goto u
	}
	ag = bo
	h = bp
v:
	c8 = m.G1
	br = 0
	if base.B2i32(c8 == br)|base.B2i32(j == br) != 0 {
		goto w
	}
	aJ = aH
x:
	db = m.G1
	if db != 0 {
		goto y
	}
	aK = base.B2i32(aJ == 0)
z:
	dc = m.G1
	if dc == 0 {
		goto A
	}
	R = ag
	ah = aK
	ai = aI
B:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	o = ai
D:
	dg = m.G1
	if dg == 0 {
		goto E
	}
	aO = C
	F = R
	A = ah
	ab = O
	ac = P
F:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	k = z
H:
	dU = m.G1
	if dU == 0 {
		goto I
	}
	aU = aO
J:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(j == 3) != 0 {
		goto K
	}
	aV = aU
L:
	dZ = m.G1
	if dZ != 0 {
		goto M
	}
	al = base.B2i32(0 <= aV)
N:
	d0 = m.G1
	if d0 == 0 {
		goto O
	}
	aW = al
	cI = ab
	w = ac
P:
	d3 = m.G1
	if d3|aW == 0 {
		goto Q
	}
	aX = aW
	bn = cI
R:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(j == 4) != 0 {
		goto S
	}
	bD = k
T:
	d7 = m.G1
	if d7 == 0 {
		goto U
	}
	D = bD
	bE = aX
	E = bn
V:
	d8 = m.G1
	if d8 == 0 {
		goto W
	}
	W = c
	X = bE
	a2 = F
X:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(j == 5) != 0 {
		goto Y
	}
	Y = a2
Z:
	eO = m.G1
	if eO == 0 {
		goto aa
	}
	bY = W
	bZ = Y
ab:
	H = D
	Z = bY
	aa = X
	I = bZ
	ad = E
	ae = w
g:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(j == 6) != 0 {
		goto ac
	}
	b0 = H
ad:
	eU = m.G1
	if eU == 0 {
		goto ae
	}
	b1 = b0
	b2 = Z
	l = aa
	b3 = I
	aF = ad
	aG = ae
af:
	eV = m.G1
	if eV == 0 {
		goto ag
	}
	a9 = b1
	ba = b2
	d = b3
ah:
	eW = m.G1
	if eW == 0 {
		goto ai
	}
	ax = a9
	ay = ba
aj:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(j == 7) != 0 {
		goto ak
	}
	bb = ax
al:
	fv = m.G1
	if fv == 0 {
		goto am
	}
	aA = d
an:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(j == 8) != 0 {
		goto ao
	}
ap:
	ha = m.G1
	if ha == 0 {
		goto aq
	}
	f = aA
a:
	hb = m.G1
	if hb == 0 {
		goto ar
	}
as:
	n = f
b:
	hc = m.G1
	if hc == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 52
	cP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	hm = *(*int64)(unsafe.Add(a, uint32(g)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+40))
	hn = *(*int64)(unsafe.Add(a, uint32(g)+44))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = cQ
	c = cY
	af = cR
	Q = cS
	C = cT
	bo = cU
	bp = cV
	aH = cW
	aI = cX
	O = hm
	P = hn
	goto r
c:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = v
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = y
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 52
	m.StepsLeft = b
	return 0
s:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	j = c5
	goto t
u:
	c7 = m.G0
	bq = c7 - 288
	m.G0 = bq
	ag = 0
	h = bq
	goto v
w:
	bs = 0
	m.StepsLeft = b - 1
	c9 = Fn9674(m, z, c, bs)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		p = z
		q = c
		r = C
		s = ag
		t = aH
		u = aI
		x = O
		y = P
		v = bs
		goto c
	}
	aJ = c9
	goto x
y:
	aK = aJ
	goto z
A:
	if aK != 0 {
		n = ag
		goto b
	}
	bt = -1
	bu = *(*int32)(unsafe.Add(a, _consts[26]))
	if bu&-33 != 31 {
		n = bt
		goto b
	}
	R = bt
	ah = bu
	ai = h + 144
	goto B
C:
	aL = 1
	m.StepsLeft = b - 1
	de = Fn9695(m, z, c, ai, aL)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == aL {
		p = z
		q = c
		r = C
		s = R
		t = ah
		u = ai
		x = O
		y = P
		v = aL
		goto c
	}
	o = de
	goto D
E:
	if o < 0 {
		n = R
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if dh&61440 != 16384 {
		goto au
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aM == 0 {
		aN = C
		bl = O
		bm = P
		goto i
	}
	if C != 0 {
		aN = C
		bl = O
		bm = P
		goto i
	}
	bj = *(*int64)(unsafe.Add(a, uint32(h)+144))
	bk = *(*int64)(unsafe.Add(a, uint32(aM+16)))
	di = base.B2i32(bj != bk)
	if bj != bk {
		n = 0
		goto b
	}
	aN = di
	bl = bj
	bm = bk
i:
	aO = aN
	F = -1
	A = aM
	ab = bl
	ac = bm
	goto F
au:
	*(*int32)(unsafe.Add(a, _consts[26])) = ah
	n = R
	goto b
G:
	dk = m.G1
	if dk == 2 {
		goto av
	}
	S = z
	T = c
	aj = 83894272
aw:
	ds = m.G1
	if ds == 2 {
		goto ax
	}
	aQ = 0
ay:
	dz = m.G1
	dA = m.G1
	if dA != 0 {
		goto az
	}
	bv = base.B2i32(S == -2)
aA:
	if dz|bv == 0 {
		goto aB
	}
aC:
	dC = m.G1
	bw = 0
	if base.B2i32(dC == bw)|base.B2i32(aQ == bw) != 0 {
		goto aD
	}
	aR = S
aE:
	dF = m.G1
	if dF == 0 {
		goto aF
	}
	ak = aR
aG:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(aQ == 1) != 0 {
		goto aH
	}
	bz = ak
aI:
	dJ = m.G1
	if dJ == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dT = m.G1
	if dT == 1 {
		p = z
		q = c
		r = aO
		s = F
		t = A
		u = o
		x = ab
		y = ac
		v = 2
		goto c
	}
	k = aT
	goto H
av:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(aP)))
	dq = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	S = dp
	T = dq
	aj = dr
	goto aw
j:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bB
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bA
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aj
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 12
	aT = 0
	goto h
ax:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aQ = dy
	goto ay
az:
	bv = 0
	goto aA
aB:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if dB != 47 {
		ak = S
		goto aG
	}
	goto aC
aD:
	bx = 0
	m.StepsLeft = b - 1
	dD = Fn9702(m, T, aj, bx)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bA = S
		bB = bx
		goto j
	}
	aR = dD
	goto aE
aF:
	aT = aR
	goto h
aH:
	m.StepsLeft = b - 1
	dH = Fn9687(m, ak, T, aj)
	a = m.M
	b = m.StepsLeft
	by = 1
	dI = m.G1
	if dI == by {
		bA = ak
		bB = by
		goto j
	}
	bz = dH
	goto aI
aJ:
	aT = bz
	goto h
I:
	dV = base.B2i32(k < 0)
	if k < 0 {
		n = F
		goto b
	}
	aU = dV
	goto J
K:
	m.StepsLeft = b - 1
	dX = Fn9660(m, k, h)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		p = k
		q = c
		r = aU
		s = F
		t = A
		u = o
		x = ab
		y = ac
		v = 3
		goto c
	}
	aV = dX
	goto L
M:
	al = aV
	goto N
O:
	if al != 0 {
		cG = *(*int64)(unsafe.Add(a, uint32(h)))
		cH = *(*int64)(unsafe.Add(a, uint32(h)+144))
		aW = base.B2i32(cG != cH)
		cI = cG
		w = cH
		goto P
	}
	d1 = 18896756
	d2 = *(*int32)(unsafe.Add(a, _consts[26]))
	H = k
	Z = d1
	aa = al
	I = d2
	ad = ab
	ae = ac
	goto g
Q:
	aE = *(*int64)(unsafe.Add(a, uint32(h)+152))
	cJ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bC = base.B2i32(aE == cJ)
	if aE == cJ {
		D = k
		bE = bC
		E = aE
		goto V
	}
	aX = bC
	bn = aE
	goto R
S:
	m.StepsLeft = b - 1
	d5 = Fn9677(m, k)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		p = k
		q = c
		r = aX
		s = F
		t = A
		u = o
		x = bn
		y = w
		v = 4
		goto c
	}
	bD = d5
	goto T
U:
	n = -2
	goto b
W:
	cK = *(*int64)(unsafe.Add(a, uint32(af)))
	d9 = base.B2i32(cK != w)
	if cK != w {
		goto aK
	}
	ho = *(*int64)(unsafe.Add(a, uint32(af+8)))
	if ho == E {
		H = D
		Z = c
		aa = d9
		I = 10
		ad = E
		ae = w
		goto g
	}
aK:
	if c&3 == 0 {
		G = c
		goto d
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ea == 0 {
		goto aL
	}
	am = c + 1
	if am&3 == 0 {
		G = am
		goto d
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if eb == 0 {
		U = am
		goto e
	}
	an = c + 2
	if an&3 == 0 {
		G = an
		goto d
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ec == 0 {
		U = an
		goto e
	}
	bF = 3
	ao = c + bF
	if ao&bF == 0 {
		G = ao
		goto d
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ed == 0 {
		U = ao
		goto e
	}
	aY = c + 4
	if aY&3 != 0 {
		U = aY
		goto e
	}
	G = aY
d:
	bG = G - 5
	bH = G - 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 4
	bJ = bG + bI
	aZ = bH + bI
	bK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bL = -2139062144
	if (16843008-bK|bK)&bL == bL {
		bG = bJ
		bH = aZ
		goto aM
	}
	bM = bJ
	a0 = aZ
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = 1
	bO = bM + bN
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if ee != 0 {
		bM = bO
		a0 = a0 + bN
		goto aN
	}
	U = bO
e:
	a1 = U - c
aO:
	m.StepsLeft = b - 1
	V = Fn9833(m, a1+41)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto aP
	}
	ap = a1 + 1
	if ap == 0 {
		goto k
	}
	if ap == 0 {
		goto k
	}
	base.MemoryCopy(m, V+33, c, ap)
k:
	W = V + 8
	X = V
	a2 = ap
	goto X
aL:
	a1 = 0
	goto aO
aP:
	H = D
	Z = c
	aa = V
	I = 48
	ad = E
	ae = w
	goto g
Y:
	aq = 0
	eg = m.G1
	if eg == 2 {
		goto aQ
	}
	as = D
	bP = aq
	bQ = aq
	bR = aq
aR:
	ep = m.G1
	if ep == 2 {
		goto aS
	}
	bS = aq
aT:
	ew = m.G1
	if ew == 0 {
		goto aU
	}
	a3 = bP
	e = bQ
	a4 = bR
aV:
	ex = m.G1
	if ex == 0 {
		goto aW
	}
	at = a3
	a6 = a4
aX:
	ey = m.G1
	bV = 0
	if base.B2i32(ey == bV)|base.B2i32(bS == bV) != 0 {
		goto aY
	}
	au = at
aZ:
	eB = m.G1
	if eB == 0 {
		goto a0
	}
	bW = au
a1:
	bX = bW
a2:
	eD = m.G1
	if eD == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eN = m.G1
	if eN == 1 {
		p = D
		q = W
		r = X
		s = a2
		t = A
		u = o
		x = E
		y = w
		v = 5
		goto c
	}
	Y = aw
	goto Z
aQ:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 16
	ek = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(ar)))
	em = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = el
	bP = en
	bQ = em
	bR = eo
	goto aR
a4:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(av))) = as
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a6
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	aw = 0
	goto f
aS:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bS = ev
	goto aT
aU:
	m.StepsLeft = b - 1
	bT = Fn9833(m, 40)
	a = m.M
	b = m.StepsLeft
	bU = 0
	a3 = bU
	e = bT
	a4 = base.B2i32(bT == bU)
	goto aV
aW:
	if a4 != 0 {
		bX = a3
		goto a2
	}
	m.StepsLeft = b - 1
	a5 = Fn9833(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a5
	if a5 != 0 {
		at = a5
		a6 = e + 28
		goto aX
	}
	m.StepsLeft = b - 1
	Fn9834(m, e)
	a = m.M
	b = m.StepsLeft
	aw = 0
	goto f
aY:
	m.StepsLeft = b - 1
	ez = Fn9682(m, as, at, 4096, 0, a6)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto a4
	}
	au = ez
	goto aZ
a0:
	if au == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(e)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e))) = as
		bW = e
		goto a1
	}
	eC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn9834(m, eC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[26])) = au
	aw = 0
	goto f
a3:
	aw = bX
	goto f
aa:
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	if Y != 0 {
		b1 = D
		b2 = W
		l = X
		b3 = Y
		aF = E
		aG = w
		goto af
	}
	eP = 18896756
	eQ = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn9834(m, X)
	a = m.M
	b = m.StepsLeft
	bY = eP
	bZ = eQ
	goto ab
ac:
	m.StepsLeft = b - 1
	eS = Fn9677(m, H)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		p = H
		q = Z
		r = aa
		s = I
		t = A
		u = o
		x = ad
		y = ae
		v = 6
		goto c
	}
	b0 = eS
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[26])) = I
	n = -1
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l+32))) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(l+24))) = aF
	*(*int64)(unsafe.Add(a, uint32(l+16))) = aG
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = a8
	a9 = base.B2i32(a8 == a7)
	ba = a8
	d = a7
	goto ah
ai:
	if a9 != 0 {
		f = d
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	if b4 == 0 {
		f = d
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	if b5 == 0 {
		f = d
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	if b6 == 0 {
		f = d
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	if b7 == 0 {
		f = d
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	if b8 == 0 {
		f = d
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	if b9 == 0 {
		f = d
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	if ca == 0 {
		f = d
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	if cb == 0 {
		f = d
		goto a
	}
	cc = cb + 8
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd == 0 {
		f = d
		goto a
	}
	ax = cd
	ay = cc
	goto aj
ak:
	eY = m.G1
	if eY == 2 {
		goto a5
	}
	J = ax
a6:
	e5 = m.G1
	if e5 == 2 {
		goto a7
	}
	ce = 0
a8:
	fc = m.G1
	if fc == 0 {
		goto a9
	}
	az = J
ba:
	fg = m.G1
	cf = 0
	if base.B2i32(fg == cf)|base.B2i32(ce == cf) != 0 {
		goto bb
	}
	cg = az
bc:
	fj = m.G1
	if fj == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fu = m.G1
	if fu == 1 {
		p = ax
		q = ay
		r = l
		s = d
		t = A
		u = o
		x = aF
		y = aG
		v = 7
		goto c
	}
	bb = ci
	goto al
a5:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	J = e4
	goto a6
be:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	ch = 4
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + ch
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = az
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + ch
	ci = 0
	goto l
a7:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	ce = fb
	goto a8
a9:
	fd = *(*int32)(unsafe.Add(a, uint32(J)))
	fe = *(*int32)(unsafe.Add(a, uint32(J)+16))
	m.StepsLeft = b - 1
	Fn9834(m, fe)
	a = m.M
	b = m.StepsLeft
	ff = *(*int32)(unsafe.Add(a, uint32(J)+32))
	m.StepsLeft = b - 1
	Fn9834(m, ff)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, J)
	a = m.M
	b = m.StepsLeft
	az = fd
	goto ba
bb:
	m.StepsLeft = b - 1
	fh = Fn9677(m, az)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto be
	}
	cg = fh
	goto bc
bd:
	ci = cg
	goto l
am:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = cj
	if cj <= bb {
		f = d
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, _consts[26]))
	aA = fw
	goto an
ao:
	fy = m.G1
	if fy == 2 {
		goto bf
	}
	ck = 0
	cl = B
	K = l
bg:
	fG = m.G1
	if fG == 2 {
		goto bh
	}
	bd = B
bi:
	fN = m.G1
	if fN == 0 {
		goto bj
	}
	aB = ck
	aC = cl
bk:
	fO = m.G1
	if aC != 0 {
		goto bl
	}
	cn = 1
bm:
	be = 0
	fP = m.G1
	if base.B2i32(fP == be)|base.B2i32(bd == be) != 0 {
		goto bn
	}
	co = be
bo:
	if co != 0 {
		goto bp
	}
	cu = aB
bq:
	gn = m.G1
	gp = m.G1
	if gp != 0 {
		goto br
	}
	cv = *(*int32)(unsafe.Add(a, uint32(K)))
	bf = cv
	cw = base.B2i32(cv == 0)
bs:
	if cw != 0 {
		goto bt
	}
	cx = 1
bu:
	if cx != 0 {
		goto bv
	}
bw:
	gY = m.G1
	if gY == 0 {
		goto bx
	}
m:
	g9 = m.G1
	if g9 == 1 {
		p = bb
		q = ay
		r = l
		s = aA
		t = A
		u = o
		x = aF
		y = aG
		v = 8
		goto c
	}
	goto ap
bf:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 12
	fC = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(bc)))
	fE = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ck = fF
	cl = fE
	K = fD
	goto bg
n:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = cE
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = K
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = aC
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 12
	goto m
bh:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	bd = fM
	goto bi
bj:
	cm = *(*int32)(unsafe.Add(a, uint32(K+8)))
	aB = cm
	aC = base.B2i32(cm == 0)
	goto bk
bl:
	cn = fO
	goto bm
bn:
	co = cn
	goto bo
bp:
	fQ = m.G1
	if fQ == 2 {
		goto by
	}
	L = aB
bz:
	fX = m.G1
	if fX == 2 {
		goto bA
	}
	cp = 0
bB:
	f4 = m.G1
	if f4 == 0 {
		goto bC
	}
	aD = L
bD:
	f8 = m.G1
	cq = 0
	if base.B2i32(f8 == cq)|base.B2i32(cp == cq) != 0 {
		goto bE
	}
	cr = aD
bF:
	gb = m.G1
	if gb == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gm = m.G1
	if gm == 1 {
		cD = aB
		cE = 0
		goto n
	}
	cu = ct
	goto bq
by:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	L = fW
	goto bz
bH:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = 0
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cs = 4
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + cs
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = aD
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + cs
	ct = 0
	goto o
bA:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	cp = f3
	goto bB
bC:
	f5 = *(*int32)(unsafe.Add(a, uint32(L)))
	f6 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	m.StepsLeft = b - 1
	Fn9834(m, f6)
	a = m.M
	b = m.StepsLeft
	f7 = *(*int32)(unsafe.Add(a, uint32(L)+32))
	m.StepsLeft = b - 1
	Fn9834(m, f7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, L)
	a = m.M
	b = m.StepsLeft
	aD = f5
	goto bD
bE:
	m.StepsLeft = b - 1
	f9 = Fn9677(m, aD)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto bH
	}
	cr = f9
	goto bF
bG:
	ct = cr
	goto o
br:
	bf = cu
	cw = aC
	goto bs
bt:
	cx = gn
	goto bu
bv:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bd == 1) != 0 {
		goto bI
	}
bJ:
	goto bw
bI:
	gr = m.G1
	if gr == 2 {
		goto bK
	}
	N = bf
bL:
	gy = m.G1
	if gy == 2 {
		goto bM
	}
	cy = 0
bN:
	gF = m.G1
	if gF == 0 {
		goto bO
	}
	bg = N
bP:
	gJ = m.G1
	cz = 0
	if base.B2i32(gJ == cz)|base.B2i32(cy == cz) != 0 {
		goto bQ
	}
bR:
	gM = m.G1
	if gM == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cB = 1
	gX = m.G1
	if gX == cB {
		cD = bf
		cE = cB
		goto n
	}
	goto bJ
bK:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	N = gx
	goto bL
bS:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = 0
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	cA = 4
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + cA
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = bg
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + cA
	goto p
bM:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cy = gE
	goto bN
bO:
	gG = *(*int32)(unsafe.Add(a, uint32(N)))
	gH = *(*int32)(unsafe.Add(a, uint32(N)+16))
	m.StepsLeft = b - 1
	Fn9834(m, gH)
	a = m.M
	b = m.StepsLeft
	gI = *(*int32)(unsafe.Add(a, uint32(N)+32))
	m.StepsLeft = b - 1
	Fn9834(m, gI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, N)
	a = m.M
	b = m.StepsLeft
	bg = gG
	goto bP
bQ:
	m.StepsLeft = b - 1
	gK = Fn9677(m, bg)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		goto bS
	}
	goto bR
bx:
	cC = K + 4
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(cC)))
	if bh == 0 {
		m.StepsLeft = b - 1
		Fn9834(m, K)
		a = m.M
		b = m.StepsLeft
		goto m
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = gZ
	m.StepsLeft = b - 1
	Fn9834(m, bh)
	a = m.M
	b = m.StepsLeft
	goto bT
aq:
	*(*int32)(unsafe.Add(a, _consts[26])) = aA
	n = -1
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	goto as
at:
	m.G0 = h + 288
	m.StepsLeft = b
	return n
}
func Fn4423(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, b4, b5, b6, b7, b8, o, b9, ca, cb, cc, cd, b, aS, aT, aU int32
	var I, ce, cf, cg, ch, ci, cj, ck, j, cl, cm, aV, cn, co, h, p int32
	var d, ak, J, aW, al, aX, K, aY, L, aZ, N, a0, a1, a2, O, P int32
	var Q, am, R, k, cp, cq, i, q, e, an, S, a3, ao, a4, T, a5 int32
	var U, a6, V, a7, a8, a9, W, X, D, cr, ap, cs, aq, ct, ba, ar int32
	var cu, as, at, Y, cv, bb, bc, cw, bd, r, s, be, au, bf, Z, bg int32
	var bh, bi, bj, av, bk, aa, cx, aw, bl, cy, ab, ax, bm, cz, E, ay int32
	var cA, cB, bn, cC, cD, cE, cF, bo, cG, bp, cH, bq, br, cI, cJ, az int32
	var aA, cK, bs, cL, cM, aB, bt, bu, cN, bv, cO, bw, bx, by, bz, aC int32
	var cP, bA, bB, bC, aD, aE, ac, cQ, bD, cR, cS, aF, cT, bE, bF, l int32
	var ad, t, cU, bG, bH, u, bI, n, bJ, ae, bK, af, aG, cV, cW, cX int32
	var cY, cZ, c0, bL, c1, f, c2, c3, c4, c5, c6, c7, c8, bM, c9, bN int32
	var da, db, bO, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, bP, dn int32
	var do, dp, ag, dq, aH, dr, ds, bQ, aI, dt, du, dv, bR, ah, aJ, dw int32
	var aK, dx, dy, dz, dA, dB, bS, dC, dD, aL, aM, dE, dF, dG, dH, dI int32
	var dJ, dK, aN, dL, bT, dM, dN, aO, dO, dP, bU, dQ, v, dR, bV, bW int32
	var dS, dT, dU, dV, dW, dX, bX, dY, dZ, d0, bY, d1, aP, d2, F, G int32
	var d3, d4, d5, w, x, y, z, d6, d7, d8, d9, ea, eb, A, ec, ed int32
	var ee int32
	var ef, g, bZ, eg, aQ, eh, aR, b0, b1, b2, ai, ei, ej, aj, ek, el int64
	var em, en, eo, H, B int64
	var b3 float64
	C = 0
	b4 = m.G1
	if b4 == 2 {
		goto r
	}
	b = l0
	aS = C
	aT = C
	aU = C
	I = C
	g = 0
s:
	ce = m.G1
	if ce == 2 {
		goto t
	}
	j = C
u:
	cl = m.G1
	if cl == 0 {
		goto v
	}
	am = aS
	R = aT
	k = aU
w:
	cp = m.G1
	if cp|R == 0 {
		goto x
	}
	cH = m.G1
	bq = 0
	if base.B2i32(cH == bq)|base.B2i32(j == bq) != 0 {
		goto y
	}
z:
	cJ = m.G1
	if cJ == 0 {
		goto A
	}
	az = am
	aA = R
B:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
D:
	cM = m.G1
	if cM == 0 {
		goto E
	}
	aB = az
	bt = aA
	bu = I
F:
	cN = m.G1
	if cN != 0 {
		goto G
	}
	bv = aB + 328
	cO = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = bv
	bx = cO
H:
	by = bw
	bz = bu
	aC = bx
I:
	cP = m.G1
	if cP != 0 {
		goto J
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aC+16))))
	bB = bA
	bC = bA & 16384
K:
	aD = bB
	aE = bz
	ac = bC
f:
	cQ = m.G1
	if cQ == 0 {
		goto L
	}
	l = ac
	ad = aD
	t = aE
M:
	cU = m.G1
	if cU == 0 {
		goto N
	}
	af = l
	aG = ad
O:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(j == 2) != 0 {
		goto P
	}
	aH = aG
Q:
	dr = m.G1
	if dr == 0 {
		goto R
	}
	aI = aH
S:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(j == 3) != 0 {
		goto T
	}
	aj = g
U:
	dv = m.G1
	if dv == 0 {
		goto V
	}
	ah = af
	aJ = aI
W:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(j == 4) != 0 {
		goto X
	}
	aP = aJ
Y:
	d2 = m.G1
	if d2 == 0 {
		goto Z
	}
	F = ah
	G = aP
	H = aj
b:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(j == 5) != 0 {
		goto aa
	}
ab:
	d5 = m.G1
	if d5 == 0 {
		goto ac
	}
	m.StepsLeft = c
	return
r:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 28
	b8 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ef = *(*int64)(unsafe.Add(a, uint32(o)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b = b9
	aS = ca
	aT = cd
	aU = cb
	I = cc
	g = ef
	goto s
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = z
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(A))) = b
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(A)+20)) = B
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 28
	m.StepsLeft = c
	return
t:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	j = ck
	goto u
v:
	cm = m.G0
	aV = cm - 32
	m.G0 = aV
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(b+516))) = 65536
	co = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = co
	h = 2499
	p = 3
	d = -256
	ak = 0
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if J != 0 {
		goto ae
	}
	aW = h
af:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = aW
	al = ak << 3
	if h != J {
		goto ag
	}
	aX = 0
ah:
	if aX == 0 {
		goto ai
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if K != 0 {
		goto aj
	}
	aY = h
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = aY
	if K == 0 {
		goto g
	}
	if h == K {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if L != 0 {
		goto al
	}
	aZ = h
am:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))) = aZ
	if L == 0 {
		goto h
	}
	if h == L {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if N != 0 {
		goto an
	}
	a0 = h
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))) = a0
	if N == 0 {
		goto i
	}
	if h == N {
		goto i
	}
	a1 = 4
	a2 = d + 32
	if a2 != 0 {
		p = p + a1
		d = a2
		ak = ak + a1
		goto ad
	}
	Q = -1
ap:
	*(*int32)(unsafe.Add(a, uint32(b+1332))) = Q
	am = Q
	R = base.B2i32(Q == -1)
	k = aV
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(P+4))) = 0
	Q = O
	goto ap
g:
	O = p - 2
	P = al + 18739532
	goto c
h:
	O = p - 1
	P = al + 18739540
	goto c
i:
	O = p
	P = d + 18739804
	goto c
ae:
	aW = J
	goto af
ag:
	aX = J
	goto ah
ai:
	O = p - 3
	P = al + 18739524
	goto c
aj:
	aY = K
	goto ak
al:
	aZ = L
	goto am
an:
	a0 = N
	goto ao
x:
	cq = *(*int32)(unsafe.Add(a, _consts[45]))
	if cq == -1 {
		goto aq
	}
ar:
	ap = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+84))) = ap
	cs = 32
	*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(cs)
	aq = b + 168
	*(*int32)(unsafe.Add(a, uint32(b+172))) = aq
	ct = 64
	*(*uint16)(unsafe.Add(a, uint32(b+112))) = uint16(ct)
	ba = 256
	ar = b + ba
	*(*int32)(unsafe.Add(a, uint32(b+260))) = ar
	cu = 128
	*(*uint16)(unsafe.Add(a, uint32(b+200))) = uint16(cu)
	as = b + 344
	*(*int32)(unsafe.Add(a, uint32(b+348))) = as
	*(*uint16)(unsafe.Add(a, uint32(b+288))) = uint16(ba)
	at = b + 432
	*(*int32)(unsafe.Add(a, uint32(b+436))) = at
	Y = b + 376
	cv = 512
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(ap))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar))) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = as
	*(*int32)(unsafe.Add(a, uint32(at))) = at
	bb = *(*int32)(unsafe.Add(a, _consts[46]))
	if bb == 0 {
		goto as
	}
	bj = base.B2i32(b != bb)
	if bj == 0 {
		aD = bj
		aE = Y
		ac = 16384
		goto f
	}
	av = 0
	bk = *(*int32)(unsafe.Add(a, _consts[37]))
	if bk == av {
		goto at
	}
	ab = bk
	ax = Y
au:
	if ab != 0 {
		goto av
	}
aw:
	E = ab
	ay = ax
j:
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if cA == 1 {
		goto ax
	}
ay:
	if E == 0 {
		goto az
	}
	bo = E + 328
aA:
	cG = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = cG
aB:
	by = E
	bz = ay
	aC = bp
	goto I
aq:
	i = 2500
	q = 3
	e = -256
	an = 0
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if S != 0 {
		goto aD
	}
	a3 = i
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))) = a3
	ao = an << 3
	if i != S {
		goto aF
	}
	a4 = 0
aG:
	if a4 == 0 {
		goto aH
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if T != 0 {
		goto aI
	}
	a5 = i
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))) = a5
	if T == 0 {
		goto k
	}
	if i == T {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if U != 0 {
		goto aK
	}
	a6 = i
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = a6
	if U == 0 {
		goto l
	}
	if i == U {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	if V != 0 {
		goto aM
	}
	a7 = i
aN:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))) = a7
	if V == 0 {
		goto m
	}
	if i == V {
		goto m
	}
	a8 = 4
	a9 = e + 32
	if a9 != 0 {
		q = q + a8
		e = a9
		an = an + a8
		goto aC
	}
	D = -1
aO:
	*(*int32)(unsafe.Add(a, _consts[45])) = D
	cr = base.B2i32(D == -1)
	if D == -1 {
		az = D
		aA = cr
		goto B
	}
	goto ar
d:
	*(*int32)(unsafe.Add(a, uint32(X+4))) = 0
	D = W
	goto aO
k:
	W = q - 2
	X = ao + 18739532
	goto d
l:
	W = q - 1
	X = ao + 18739540
	goto d
m:
	W = q
	X = e + 18739804
	goto d
aD:
	a3 = S
	goto aE
aF:
	a4 = S
	goto aG
aH:
	W = q - 3
	X = ao + 18739524
	goto d
aI:
	a5 = T
	goto aJ
aK:
	a6 = U
	goto aL
aM:
	a7 = V
	goto aN
as:
	*(*int32)(unsafe.Add(a, _consts[46])) = b
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bc == 0 {
		goto aP
	}
	bh = bc
	bi = Y
aQ:
	*(*int64)(unsafe.Add(a, _consts[49])) = 1125899909464064
	aD = bh
	aE = bi
	ac = 16384
	goto f
aP:
	cw = 1
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(cw)
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = bd
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(bd)
	r = -60
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = r + 65
	if uint32(s) < 9 {
		au = 1
		goto n
	}
	if uint32(s) < 17 {
		au = 2
		goto n
	}
	if 32 < uint32(s) {
		goto aS
	}
	be = 3
aT:
	au = be
n:
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[52]))) = uint8(au)
	if uint32(s) < 8 {
		Z = 1
		goto o
	}
	if uint32(s) < 16 {
		Z = 2
		goto o
	}
	if 31 < uint32(s) {
		goto aU
	}
	bf = 3
aV:
	Z = bf
o:
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[53]))) = uint8(Z)
	bg = r + 2
	if bg != 0 {
		r = bg
		goto aR
	}
	bh = Z
	bi = r + 18727026
	goto aQ
aS:
	be = 4
	goto aT
aU:
	bf = 4
	goto aV
at:
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	cx = base.B2i32(aa == 0)
	if aa == 0 {
		E = av
		ay = cx
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	bl = base.B2i32(aw == 0)
	if aw == 0 {
		E = av
		ay = bl
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	ab = cy
	ax = bl
	goto au
av:
	bm = *(*int32)(unsafe.Add(a, _consts[54]))
	cz = base.B2i32(bm == 0)
	if bm == 0 {
		aB = ab
		bt = cz
		bu = ax
		goto F
	}
	goto aw
ax:
	cB = *(*int32)(unsafe.Add(a, _consts[38]))
	bn = cB + 616
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cC != 0 {
		bo = bn
		goto aA
	}
	goto ay
az:
	cD = *(*int32)(unsafe.Add(a, _consts[38]))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+32)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+328)))
	bp = cF
	goto aB
y:
	br = 0
	m.StepsLeft = c - 1
	Fn3982(m, 16935698, br)
	a = m.M
	c = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		w = am
		x = R
		y = I
		B = g
		z = br
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = c - 1
	Fn3982(m, 16884506, 0)
	a = m.M
	c = m.StepsLeft
	bs = 1
	cL = m.G1
	if cL == bs {
		w = az
		x = aA
		y = I
		B = g
		z = bs
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bw = bt
	bx = aB
	goto H
J:
	bB = by
	bC = aC
	goto K
L:
	bD = b + 16
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	cS = cR&49151 | ac
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(cS)
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b+1328))) = aF
	*(*int32)(unsafe.Add(a, uint32(b+524))) = aF
	cT = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b+488))) = 2147483648500
	bE = b + 496
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(bE))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b+480))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b+812))) = cT
	m.StepsLeft = c - 1
	bF = Fn9833(m, 2004)
	a = m.M
	c = m.StepsLeft
	l = bF
	ad = bE
	t = base.B2i32(bF == aF)
	goto M
N:
	if t != 0 {
		F = l
		G = ad
		H = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	bG = b + 484
	*(*int32)(unsafe.Add(a, uint32(bG))) = l
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(l+2000))) = bH
	m.StepsLeft = c - 1
	u = Fn9833(m, 2004)
	a = m.M
	c = m.StepsLeft
	if u == bH {
		F = l
		G = u
		H = g
		goto b
	}
	bI = b + 496
	*(*int32)(unsafe.Add(a, uint32(bI))) = 2
	*(*int32)(unsafe.Add(a, uint32(bG))) = u
	*(*int32)(unsafe.Add(a, uint32(u+2000))) = l
	m.StepsLeft = c - 1
	n = Fn9833(m, 2004)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		F = n
		G = u
		H = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = 3
	bJ = b + 484
	*(*int32)(unsafe.Add(a, uint32(bJ))) = n
	*(*int32)(unsafe.Add(a, uint32(n+2000))) = u
	m.StepsLeft = c - 1
	ae = Fn9833(m, 2004)
	a = m.M
	c = m.StepsLeft
	if ae == 0 {
		F = n
		G = ae
		H = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b+496))) = 17179869188
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ae
	bK = ae + 2000
	*(*int32)(unsafe.Add(a, uint32(bK))) = n
	af = n
	aG = bK
	goto O
P:
	cW = m.G1
	if cW == 2 {
		goto aW
	}
	f = k
	aQ = 0
aX:
	c2 = m.G1
	if c2 == 2 {
		goto aY
	}
	bM = 0
aZ:
	c9 = m.G1
	if c9 != 0 {
		goto a0
	}
	bN = 0
a1:
	da = m.G1
	if da == 0 {
		goto a2
	}
a3:
	db = m.G1
	bO = 0
	if base.B2i32(db == bO)|base.B2i32(bM == bO) != 0 {
		goto a4
	}
	aR = aQ
a5:
	dd = m.G1
	if dd == 0 {
		goto a6
	}
a7:
	df = m.G1
	if df == 0 {
		goto a8
	}
a9:
	dg = m.G1
	if dg == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dq = m.G1
	if dq == 1 {
		w = af
		x = aG
		y = t
		B = g
		z = 2
		goto a
	}
	aH = ag
	goto Q
aW:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	eg = *(*int64)(unsafe.Add(a, uint32(bL)+4))
	f = c1
	aQ = eg
	goto aX
bb:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = f
	*(*int64)(unsafe.Add(a, uint32(bP)+4)) = aQ
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 12
	ag = 0
	goto e
aY:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bM = c8
	goto aZ
a0:
	bN = 1
	goto a1
a2:
	switch bN {
	case 0:
	case 1:
		goto a7
	default:
		goto a9
	}
	goto a3
a4:
	m.StepsLeft = c - 1
	eh = Fn9642(m)
	a = m.M
	c = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto bb
	}
	aR = eh
	goto a5
a6:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = b0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = b0
	b1 = 1000000000
	b2 = base.I64_div_u_s(aR, b1)
	*(*int64)(unsafe.Add(a, uint32(f))) = b2
	de = base.I32_div_u_s(base.I32_wrap_i64(aR-b2*b1), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(de)
	ag = 0
	goto e
a8:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
	ag = 0
	goto e
ba:
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	ag = -1
	goto e
R:
	if aH != 0 {
		goto bc
	}
	ds = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ei = *(*int64)(unsafe.Add(a, uint32(k)))
	b3 = base.F64_add(base.F64_mul(base.F64_convert_i32_s(ds*1000), float64(1e-09)), base.F64_convert_i64_s(ei))
bd:
	bQ = b + 600
	*(*float64)(unsafe.Add(a, uint32(bQ))) = b3
	aI = bQ
	goto S
bc:
	b3 = float64(0)
	goto bd
T:
	m.StepsLeft = c - 1
	ej = Fn8022(m)
	a = m.M
	c = m.StepsLeft
	du = m.G1
	if du == 1 {
		w = af
		x = aI
		y = t
		B = g
		z = 3
		goto a
	}
	aj = ej
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b+588))) = 4096
	bR = b + 608
	*(*int64)(unsafe.Add(a, uint32(bR))) = aj
	ah = b + 556
	aJ = bR
	goto W
X:
	aK = 0
	dx = m.G1
	if dx == 2 {
		goto be
	}
	aL = aK
	aM = aK
bf:
	dE = m.G1
	if dE == 2 {
		goto bg
	}
	aN = aK
bh:
	dL = m.G1
	bT = 0
	if base.B2i32(dL == bT)|base.B2i32(aN == bT) != 0 {
		goto bi
	}
	aO = aM
bj:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aN == 1) != 0 {
		goto bk
	}
	v = aL
bl:
	dR = m.G1
	if dR == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d1 = m.G1
	if d1 == 1 {
		w = ah
		x = aJ
		y = t
		B = aj
		z = 4
		goto a
	}
	aP = bY
	goto Y
be:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 8
	dB = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bS)))
	dD = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	aL = dC
	aM = dD
	goto bf
q:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bW
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aL
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	bY = 0
	goto p
bg:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aN = dK
	goto bh
bi:
	m.StepsLeft = c - 1
	dM = Fn4561(m, 48)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bV = aM
		bW = 0
		goto q
	}
	aO = dM
	goto bj
bk:
	m.StepsLeft = c - 1
	dP = Fn4561(m, 24)
	a = m.M
	c = m.StepsLeft
	bU = 1
	dQ = m.G1
	if dQ == bU {
		bV = aO
		bW = bU
		goto q
	}
	v = dP
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aO
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 18076176
	*(*int64)(unsafe.Add(a, uint32(v))) = 770
	bY = v
	goto p
Z:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP
	ek = int64(*(*uint32)(unsafe.Add(a, uint32(b+616))))
	el = int64(*(*uint32)(unsafe.Add(a, uint32(b+620))))
	em = int64(*(*uint32)(unsafe.Add(a, uint32(b+628))))
	en = *(*int64)(unsafe.Add(a, uint32(b+720)))
	eo = *(*int64)(unsafe.Add(a, uint32(b+744)))
	*(*int64)(unsafe.Add(a, uint32(b+1392))) = eo
	*(*int64)(unsafe.Add(a, uint32(b+1384))) = en
	*(*int64)(unsafe.Add(a, uint32(b+1376))) = em
	*(*int64)(unsafe.Add(a, uint32(b+1368))) = el
	*(*int64)(unsafe.Add(a, uint32(b+1360))) = ek
	m.G0 = k + 32
	m.StepsLeft = c
	return
aa:
	m.StepsLeft = c - 1
	Fn4421(m)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		w = F
		x = G
		y = t
		B = H
		z = 5
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bl, bm, bn, bo, bp, j, bq, br, bs, bt, bu, bv, bw, bx, e int32
	var h, g, ax, x, ay, ab, ac, by, bz, bA, bB, bC, bD, bE, i, bF int32
	var bG, az, c, K, bH, bI, aA, aB, bJ, aC, aD, aE, ad, ae, af, ag int32
	var bK, aF, aG, bL, bM, ah, ai, bN, aH, aI, f, aJ, d, bO, aK, bP int32
	var bQ, bR, bS, bT, aL, A, y, B, aj, bU, C, bV, aM, bW, bX, aN int32
	var bY, aO, ak, bZ, b0, D, b1, b2, b3, b4, b5, aP, E, F, v, L int32
	var b6, b7, b8, b9, ca, cb, aQ, aR, aS, z, cc, aT, cd, ce, cf, cg int32
	var ch, aU, G, N, ci, cj, ck, cl, cm, cn, aV, H, O, co, cp, cq int32
	var aW, cr, al, cs, aX, P, ct, cu, aY, aZ, Q, a0, cv, I, cw, cx int32
	var cy, a1, cz, am, a2, a3, a4, cA, R, an, cB, S, cC, cD, cE, a5 int32
	var ao, T, ap, cF, U, cG, a6, cH, a7, cI, cJ, a8, cK, cL, a9, cM int32
	var ba, J, V, cN, cO, cP, cQ, aq, bb, bc, cR, W, bd, be, X, cS int32
	var cT, bf, Y, cU, cV, cW, bg, ar, as, cX, cY, bh, bi, bj, at, au int32
	var av, cZ, Z, aa, c0, c1, bk, aw, c2, k, l, n, o, p, q, r int32
	var s, t, c3, c4, c5, c6, c7, c8, u, c9, da, db int32
	_, _ = b8, cO
	w = 0
	bl = m.G1
	if bl == 2 {
		goto m
	}
	e = l0
	h = l1
	g = l2
	ax = w
	x = w
	ay = w
	ab = w
	ac = w
n:
	by = m.G1
	if by == 2 {
		goto o
	}
	i = w
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	c = ax
	K = ay
r:
	bH = m.G1
	if bH == 0 {
		goto s
	}
	af = x
	ag = K
t:
	bK = m.G1
	aF = 0
	if base.B2i32(bK == aF)|base.B2i32(i == aF) != 0 {
		goto u
	}
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	ah = af
	ai = ag
g:
	bN = m.G1
	if bN == 0 {
		goto x
	}
	aH = h
	aI = ai
y:
	f = aH
	aJ = ah
	d = aI
z:
	bO = m.G1
	if bO == 0 {
		goto A
	}
	y = aJ
	B = ab
	aj = ac
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	C = aj
D:
	bV = m.G1
	aM = 0
	if C&base.B2i32(bV == aM) == aM {
		goto E
	}
	ak = y
F:
	bZ = m.G1
	if bZ == 0 {
		goto G
	}
	F = ak
	v = B
	L = C
H:
	b6 = m.G1
	if b6 == 0 {
		goto I
	}
J:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
e:
	ca = m.G1
	if ca == 0 {
		goto L
	}
	aQ = v
M:
	aR = F
	aS = aQ
	z = L
N:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	G = aR
	N = aS
P:
	ci = m.G1
	if ci == 0 {
		goto Q
	}
	O = N
R:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(i == 3) != 0 {
		goto S
	}
	aW = G
T:
	cr = m.G1
	if cr == 0 {
		goto U
	}
	aX = aW
	P = O
V:
	ct = m.G1
	if ct == 0 {
		goto W
	}
	Q = aX
	a0 = P
X:
	cv = m.G1
	if cv == 0 {
		goto Y
	}
	I = a0
Z:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(i == 4) != 0 {
		goto aa
	}
	a1 = Q
ab:
	cz = m.G1
	if cz == 0 {
		goto ac
	}
	a2 = a1
ad:
	a3 = a2
	a4 = I
ae:
	cA = m.G1
	if cA == 0 {
		goto af
	}
	R = a3
	an = a4
ag:
	cB = m.G1
	if cB == 0 {
		goto ah
	}
	S = c
ai:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(i == 5) != 0 {
		goto aj
	}
	a5 = S
ak:
	ao = a5
	T = R
	ap = an
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
	J = g
	V = ao
an:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(i == 6) != 0 {
		goto ao
	}
ap:
	cQ = m.G1
	if cQ == 0 {
		goto aq
	}
	bb = J
	bc = V
ar:
	cR = m.G1
	if cR == 0 {
		goto as
	}
	bd = bc
at:
	be = bb
	X = bd
au:
	cS = m.G1
	if cS == 0 {
		goto av
	}
	Y = e
aw:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 7) != 0 {
		goto ax
	}
	bg = Y
ay:
	ar = bg
	as = X
h:
	cX = m.G1
	if cX == 0 {
		goto az
	}
	bi = ar
	bj = T
aA:
	at = bi
	au = as
	av = bj
i:
	cZ = m.G1
	if cZ == 0 {
		goto aB
	}
	Z = at
	aa = au
f:
	c0 = m.G1
	if c0 == 0 {
		goto aC
	}
	aw = aa
j:
	c2 = m.G1
	if c2 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 32
	bp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	br = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = bq
	h = bx
	g = br
	ax = bs
	x = bt
	ay = bu
	ab = bv
	ac = bw
	goto n
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = t
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 32
	m.StepsLeft = b
	return 0
o:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	i = bE
	goto p
q:
	if g != 0 {
		goto aE
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e+564)))
	az = bG
aF:
	c = az
	K = base.B2i32(h&255 == 14)
	goto r
aE:
	az = g
	goto aF
s:
	if K != 0 {
		ah = x
		ai = K
		goto g
	}
	bI = base.B2i32(h == 0)
	if h == 0 {
		ad = x
		ae = bI
		goto k
	}
	aA = h & 3
	if aA != 0 {
		ad = x
		ae = aA
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = base.B2i32(aB&31 == 20)
	if aB&31 == 20 {
		ah = x
		ai = bJ
		goto g
	}
	aC = 2
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = base.B2i32(aD&31 == 8)
	if aD&31 == 8 {
		f = h
		aJ = aE
		d = aC
		goto z
	}
	ad = aE
	ae = aC
k:
	af = ad
	ag = ae
	goto t
u:
	aG = 0
	m.StepsLeft = b - 1
	Fn3982(m, 16845094, aG)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		k = e
		l = h
		n = g
		o = c
		p = af
		q = ag
		r = ab
		s = ac
		t = aG
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aH = 2
	aI = h
	goto y
A:
	aK = *(*int32)(unsafe.Add(a, _consts[56]))
	if c&1 != 0 {
		goto aG
	}
	if c&2 != 0 {
		goto aH
	}
	if c&4 != 0 {
		goto aI
	}
	if c&8 != 0 {
		goto aJ
	}
	bT = *(*int32)(unsafe.Add(a, _consts[61]))
	if c&32 != 0 {
		goto aK
	}
	aL = 2
aL:
	A = aL
b:
	y = A
	B = aK
	aj = base.B2i32(d == aK)
	goto B
aG:
	bP = *(*int32)(unsafe.Add(a, _consts[57]))
	A = bP
	goto b
aH:
	bQ = *(*int32)(unsafe.Add(a, _consts[58]))
	A = bQ
	goto b
aI:
	bR = *(*int32)(unsafe.Add(a, _consts[59]))
	A = bR
	goto b
aJ:
	bS = *(*int32)(unsafe.Add(a, _consts[60]))
	A = bS
	goto b
aK:
	aL = bT
	goto aL
C:
	if aj != 0 {
		at = e
		au = c
		av = y
		goto i
	}
	C = base.B2i32(f == 2)
	goto D
E:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 1) != 0 {
		goto aM
	}
	aO = y
aN:
	ak = aO
	goto F
aM:
	m.StepsLeft = b - 1
	bX = Fn4744(m, f, B, y)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bY = m.G1
	if bY == aN {
		k = e
		l = f
		n = g
		o = c
		p = y
		q = d
		r = B
		s = C
		t = aN
		goto a
	}
	aO = bX
	goto aN
G:
	if g != 0 {
		aR = ak
		aS = B
		z = C
		goto N
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[69]))
	D = *(*int32)(unsafe.Add(a, uint32(e+784)))
	if D&1 != 0 {
		goto aO
	}
	if D&2 != 0 {
		goto aP
	}
	if D&4 != 0 {
		goto aQ
	}
	if D&8 != 0 {
		goto aR
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[61]))
	if D&32 != 0 {
		goto aS
	}
	aP = 2
aT:
	E = aP
c:
	F = E
	v = b0
	L = base.B2i32(f == 2)
	goto H
aO:
	b1 = *(*int32)(unsafe.Add(a, _consts[57]))
	E = b1
	goto c
aP:
	b2 = *(*int32)(unsafe.Add(a, _consts[58]))
	E = b2
	goto c
aQ:
	b3 = *(*int32)(unsafe.Add(a, _consts[59]))
	E = b3
	goto c
aR:
	b4 = *(*int32)(unsafe.Add(a, _consts[60]))
	E = b4
	goto c
aS:
	aP = b5
	goto aT
I:
	if L != 0 {
		goto e
	}
	if d == v {
		goto e
	}
	goto J
K:
	m.StepsLeft = b - 1
	b8 = Fn4744(m, f, v, F)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		k = e
		l = f
		n = g
		o = c
		p = F
		q = d
		r = v
		s = L
		t = 2
		goto a
	}
	goto e
L:
	cb = base.B2i32(d == v)
	if d == v {
		at = e
		au = c
		av = F
		goto i
	}
	aQ = cb
	goto M
O:
	aT = *(*int32)(unsafe.Add(a, _consts[62]))
	if aT != d {
		G = aT
		N = base.B2i32(f == 2)
		goto P
	}
	if c&256 != 0 {
		goto aU
	}
	if c&512 != 0 {
		goto aV
	}
	if c&1024 != 0 {
		goto aW
	}
	if c&2048 != 0 {
		goto aX
	}
	ch = *(*int32)(unsafe.Add(a, _consts[67]))
	if c&4096 != 0 {
		goto aY
	}
	aU = 2
aZ:
	m.StepsLeft = b
	return aU
aU:
	cd = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b
	return cd
aV:
	ce = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b
	return ce
aW:
	cf = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b
	return cf
aX:
	cg = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b
	return cg
aY:
	aU = ch
	goto aZ
Q:
	if N != 0 {
		aX = G
		P = N
		goto V
	}
	if c&256 != 0 {
		goto a0
	}
	if c&512 != 0 {
		goto a1
	}
	if c&1024 != 0 {
		goto a2
	}
	if c&2048 != 0 {
		goto a3
	}
	cn = *(*int32)(unsafe.Add(a, _consts[67]))
	if c&4096 != 0 {
		goto a4
	}
	aV = 2
a5:
	H = aV
d:
	O = H
	goto R
a0:
	cj = *(*int32)(unsafe.Add(a, _consts[63]))
	H = cj
	goto d
a1:
	ck = *(*int32)(unsafe.Add(a, _consts[64]))
	H = ck
	goto d
a2:
	cl = *(*int32)(unsafe.Add(a, _consts[65]))
	H = cl
	goto d
a3:
	cm = *(*int32)(unsafe.Add(a, _consts[66]))
	H = cm
	goto d
a4:
	aV = cn
	goto a5
S:
	m.StepsLeft = b - 1
	cp = Fn4744(m, f, G, O)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		k = e
		l = f
		n = g
		o = c
		p = G
		q = d
		r = O
		s = z
		t = 3
		goto a
	}
	aW = cp
	goto T
U:
	al = *(*int32)(unsafe.Add(a, _consts[68]))
	cs = base.B2i32(d != al)
	if d != al {
		Q = al
		a0 = cs
		goto X
	}
	aw = c
	goto j
W:
	cu = *(*int32)(unsafe.Add(a, _consts[68]))
	if d == cu {
		aw = c
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, _consts[70]))
	aZ = base.B2i32(d == aY)
	if d == aY {
		a3 = aZ
		a4 = P
		goto ae
	}
	ao = c
	T = aZ
	ap = P
	goto al
Y:
	I = c << 17 >> 31 & 6
	goto Z
aa:
	m.StepsLeft = b - 1
	cx = Fn4744(m, f, Q, I)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		k = e
		l = f
		n = g
		o = c
		p = Q
		q = d
		r = I
		s = z
		t = 4
		goto a
	}
	a1 = cx
	goto ab
ac:
	am = *(*int32)(unsafe.Add(a, _consts[70]))
	if d != am {
		R = am
		an = I
		goto ag
	}
	a2 = am
	goto ad
af:
	m.StepsLeft = b
	return c << 18 >> 31 & 6
ah:
	S = c << 18 >> 31 & 6
	goto ai
aj:
	m.StepsLeft = b - 1
	cD = Fn4744(m, f, R, S)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		k = e
		l = f
		n = g
		o = S
		p = R
		q = d
		r = an
		s = z
		t = 5
		goto a
	}
	a5 = cD
	goto ak
am:
	if g != 0 {
		bb = g
		bc = ao
		goto ar
	}
	U = *(*int32)(unsafe.Add(a, _consts[71]))
	if U == d {
		goto a6
	}
	if f != 2 {
		goto a7
	}
	cL = *(*int32)(unsafe.Add(a, _consts[72]))
	if d == cL {
		Z = e
		aa = U
		goto f
	}
	ar = e
	as = U
	goto h
a6:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	a6 = cG & 3
	if a6 == 0 {
		goto a8
	}
	if a6 == 1 {
		goto a9
	}
	a7 = 18727280
ba:
	cI = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.StepsLeft = b
	return cI
a8:
	cH = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b
	return cH
a9:
	a7 = 18727276
	goto ba
l:
	J = ba
	V = U
	goto an
bb:
	if a8 == 1 {
		goto bc
	}
	a9 = 18727280
bd:
	cM = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cM
	goto l
a7:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	a8 = cJ & 3
	if a8 != 0 {
		goto bb
	}
	cK = *(*int32)(unsafe.Add(a, _consts[73]))
	ba = cK
	goto l
bc:
	a9 = 18727276
	goto bd
ao:
	m.StepsLeft = b - 1
	cO = Fn4744(m, f, V, J)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		k = e
		l = f
		n = J
		o = V
		p = T
		q = d
		r = ap
		s = z
		t = 6
		goto a
	}
	goto ap
aq:
	aq = *(*int32)(unsafe.Add(a, _consts[72]))
	if d != aq {
		be = J
		X = aq
		goto au
	}
	Z = e
	aa = aq
	goto f
as:
	W = *(*int32)(unsafe.Add(a, _consts[72]))
	if d == W {
		Z = e
		aa = W
		goto f
	}
	if f == 2 {
		ar = e
		as = W
		goto h
	}
	bd = W
	goto at
av:
	cT = *(*int32)(unsafe.Add(a, uint32(e+768)))
	bf = 1
	Y = cT<<(uint(bf)%32) | bf
	goto aw
ax:
	m.StepsLeft = b - 1
	cV = Fn4744(m, f, X, Y)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		k = Y
		l = f
		n = be
		o = X
		p = T
		q = d
		r = ap
		s = z
		t = 7
		goto a
	}
	bg = cV
	goto ay
az:
	cY = base.B2i32(d == 2)
	if d == 2 {
		goto be
	}
	bh = 10
bf:
	bi = cY
	bj = bh
	goto aA
be:
	bh = f
	goto bf
aB:
	m.StepsLeft = b
	return av
aC:
	c1 = *(*int32)(unsafe.Add(a, uint32(Z+768)))
	bk = 1
	m.StepsLeft = b
	return c1<<(uint(bk)%32) | bk
aD:
	m.StepsLeft = b
	return aw << 17 >> 31 & 6
}
func Fn4994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, cP, cQ, cR, cS, cT, q, cU, cV, cW, cX, cY, cZ, c0, r, d int32
	var aC, F, bm, Z, aa, c1, c2, c3, c4, c5, c6, c7, G, c8, c9, bn int32
	var n, da, db, bo, ab, dc, dd, de, df, dg, ac, dh, di, dj, dk, ad int32
	var aD, aE, aF, dl, dm, dn, do, dp, dq, dr, aG, ds, dt, ae, du, bp int32
	var bq, dv, dw, I, dx, dy, dz, dA, aH, aI, aJ, dB, dC, br, dD, bs int32
	var dE, bt, bu, bv, bw, bx, dF, dG, dH, dI, dJ, dK, af, dL, dM, dN int32
	var by, dO, ag, dP, dQ, bz, dR, bA, bB, J, dS, bC, ah, K, dT, dU int32
	var dV, aK, dW, dX, dY, dZ, d0, bD, d1, d2, bE, bF, d3, d4, d5, d6 int32
	var d7, d8, d9, bG, ea, eb, ai, ec, aL, bH, ed, ee, aM, aN, aj, ef int32
	var bI, eg, eh, aO, ei, bJ, ej, ek, bK, ak, el, em, en, eo, ep, eq int32
	var er, bL, es, et, eu, aP, ev, bM, i, ew, ex, aQ, bN, bO, ey, ez int32
	var aR, aS, H, bP, bQ, aT, aU, aV, aW, eA, bR, eB, eC, eD, eE, eF int32
	var j, eG, eH, eI, eJ, eK, eL, eM, eN, eO, al, L, bS, e, s, bT int32
	var f, aX, aY, eP, eQ, eR, eS, eT, eU, eV, o, eW, eX, am, g, an int32
	var eY, bU, eZ, e0, h, e1, bV, ao, p, e2, N, e3, ap, e4, e5, bW int32
	var e6, bX, e7, e8, bY, aq, e9, aZ, fa, fb, fc, fd, fe, bZ, ff, fg int32
	var O, b0, fh, fi, fj, fk, fl, fm, fn, a0, fo, fp, b1, P, b2, fq int32
	var fr, b3, fs, ft, fu, fv, a1, fw, b4, fx, fy, b5, b6, fz, fA, fB int32
	var fC, fD, fE, b7, fF, fG, fH, fI, fJ, b8, a2, fK, b9, ar, ca, c int32
	var a3, Q, fL, as, fM, a4, fN, fO, fP, fQ, fR, cb, fS, fT, at, cc int32
	var fU, fV, fW, fX, fY, fZ, f0, cd, f1, ce, t, cf, f2, f3, f4, cg int32
	var f5, f6, a5, f7, ch, f8, f9, ga, gb, gc, gd, ge, ci, gf, gg, gh int32
	var cj, gi, ck, gj, gk, au, gl, cl, gm, gn, gp, gq, gr, cm, gs, gt int32
	var u, cn, gu, gv, gw, gx, gy, gz, gA, co, gB, gC, a6, gD, gE, a7 int32
	var gF, cp, cq, gG, gH, cr, cs, gI, gJ, gK, gL, gM, gN, gO, ct, gP int32
	var gQ, gR, cu, gS, cv, v, gT, av, gU, aw, a8, gV, ax, cw, a9, R int32
	var gW, gX, gY, ay, gZ, g0, ba, g1, w, g2, cx, cy, cz, cA, bb, bc int32
	var bd, g3, cB, cC, cD, g4, g5, g6, g7, x, y, z, A, B, C, D int32
	var g8, g9, ha, hb, hc, hd, k, he, hf, hg, cE, hh, az, hi, cF, hj int32
	var aA, be, hk, bf, hl, hm, hn, ho, hp, bg, hq, hr, hs, aB, cG, cH int32
	var ht, hu, hv, hw, hx, hy, hz, cI, hA, hB, bh, bi, S, hC, cJ, hD int32
	var hE, bj, hF, cK, hG, hH, bk, cL, hI, hJ, hK, hL, hM, hN, bl, hO int32
	var hP, hQ, cM, hR, cN, hS, cO, hT, T, U, V, W, X, Y, hU, hV int32
	var hW, hX, hY, hZ, E, h0, h1, h2 int32
	var h3, h4, h5 int64
	_ = g1
	l = 0
	cP = m.G1
	if cP == 2 {
		goto r
	}
	r = l0
	d = l1
	aC = l2
	F = l3
	bm = l
	Z = l
	aa = l
s:
	c1 = m.G1
	if c1 == 2 {
		goto t
	}
	G = l
u:
	c8 = m.G1
	if c8 == 0 {
		goto v
	}
	n = bm
w:
	da = m.G1
	if da|F != 0 {
		goto x
	}
	bB = F
	J = 2
y:
	dS = m.G1
	if dS == 0 {
		goto z
	}
	ah = bB
	K = aa
A:
	dT = m.G1
	if dT|ah == 0 {
		goto B
	}
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(G == 2) != 0 {
		goto C
	}
	bM = ah
D:
	i = bM
E:
	ew = m.G1
	if ew == 0 {
		goto F
	}
	aW = i
G:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(G == 3) != 0 {
		goto H
	}
	az = d
I:
	hi = m.G1
	if hi == 0 {
		goto J
	}
	aA = r
	be = aW
K:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(G == 4) != 0 {
		goto L
	}
	cN = aA
M:
	hS = m.G1
	if hS == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 28
	cT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	cV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = cU
	d = c0
	aC = cV
	F = cW
	bm = cX
	Z = cY
	aa = cZ
	goto s
b:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = Y
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = T
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = X
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 28
	m.StepsLeft = b
	return 0
t:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	G = c7
	goto u
v:
	c9 = m.G0
	bn = c9 - 16
	m.G0 = bn
	n = bn
	goto w
x:
	db = m.G1
	bo = 0
	if base.B2i32(db == bo)|base.B2i32(G == bo) != 0 {
		goto O
	}
	ag = F
P:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(G == 1) != 0 {
		goto Q
	}
	bA = Z
R:
	bB = ag
	J = bA
	goto y
O:
	ab = 0
	dc = m.G1
	if dc == 2 {
		goto S
	}
	ad = F
	aD = ab
	aE = ab
	aF = ab
T:
	dl = m.G1
	if dl == 2 {
		goto U
	}
	aG = ab
V:
	ds = m.G1
	if ds == 0 {
		goto W
	}
	ae = ad
X:
	du = m.G1
	bp = 0
	if base.B2i32(du == bp)|base.B2i32(aG == bp) != 0 {
		goto Y
	}
Z:
	dw = m.G1
	if dw == 0 {
		goto aa
	}
	I = ae
ab:
	dx = m.G1
	if dx == 0 {
		goto ac
	}
	aH = aD
	aI = aE
	aJ = aF
ad:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(aG == 1) != 0 {
		goto ae
	}
	bs = I
af:
	dE = m.G1
	if dE == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dO = m.G1
	if dO == 1 {
		T = r
		U = d
		V = F
		W = Z
		X = aa
		Y = 0
		goto b
	}
	ag = by
	goto P
S:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 16
	dg = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ac)))
	di = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = dh
	aD = dk
	aE = di
	aF = dj
	goto T
g:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bx
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bt
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bu
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 16
	by = 0
	goto f
U:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aG = dr
	goto V
W:
	if ad != 0 {
		I = ad
		goto ab
	}
	dt = *(*int32)(unsafe.Add(a, _consts[19]))
	ae = dt
	goto X
Y:
	bq = 0
	m.StepsLeft = b - 1
	Fn3962(m, ae, 16845058, bq)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		bt = ae
		bu = aD
		bv = aE
		bw = aF
		bx = bq
		goto g
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	dy = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	dz = Fn9825(m, I)
	a = m.M
	b = m.StepsLeft
	dA = *(*int32)(unsafe.Add(a, _consts[74]))
	aH = dz
	aI = dA
	aJ = dy
	goto ad
ae:
	m.StepsLeft = b - 1
	dC = Fn7496(m, aJ, I, aH, aI)
	a = m.M
	b = m.StepsLeft
	br = 1
	dD = m.G1
	if dD == br {
		bt = I
		bu = aH
		bv = aI
		bw = aJ
		bx = br
		goto g
	}
	bs = dC
	goto af
ag:
	by = bs
	goto f
Q:
	m.StepsLeft = b - 1
	dQ = Fn6046(m, ag)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dR = m.G1
	if dR == bz {
		T = r
		U = d
		V = ag
		W = Z
		X = aa
		Y = bz
		goto b
	}
	bA = dQ
	goto R
z:
	bC = d & 4
	ah = base.B2i32(bC == 0)
	K = bC
	goto A
B:
	dU = *(*int32)(unsafe.Add(a, _consts[74]))
	i = dU
	goto E
C:
	aK = 0
	dW = m.G1
	if dW == 2 {
		goto ah
	}
	bE = aK
	bF = aK
ai:
	d3 = m.G1
	if d3 == 2 {
		goto aj
	}
	bG = aK
ak:
	ea = m.G1
	if ea == 0 {
		goto al
	}
	ai = bF
am:
	ec = m.G1
	if ec == 0 {
		goto an
	}
	aN = bE
	aj = ai
ao:
	ef = m.G1
	bI = 0
	if base.B2i32(ef == bI)|base.B2i32(bG == bI) != 0 {
		goto ap
	}
	aO = aN
aq:
	ei = m.G1
	if ei == 0 {
		goto ar
	}
	bK = aj
as:
	ak = bK
c:
	el = m.G1
	if el == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ev = m.G1
	if ev == 1 {
		T = r
		U = d
		V = ah
		W = J
		X = K
		Y = 2
		goto b
	}
	bM = aP
	goto D
ah:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 8
	d0 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bE = d2
	bF = d1
	goto ai
au:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = 0
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aj
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aN
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 8
	aP = 0
	goto d
aj:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bG = d9
	goto ak
al:
	eb = *(*int32)(unsafe.Add(a, _consts[75]))
	ai = eb
	goto am
an:
	if ai != 0 {
		ak = ai
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, _consts[76]))
	if !(0 <= aL) {
		aN = aL
		aj = 0
		goto ao
	}
	bH = aL & 16777215
	ed = *(*int32)(unsafe.Add(a, _consts[77]))
	if bH < ed {
		goto av
	}
	aM = 0
aw:
	*(*int32)(unsafe.Add(a, _consts[75])) = aM
	aP = aM
	goto d
av:
	ee = *(*int32)(unsafe.Add(a, uint32(bH<<4)+uint32(_consts[78])))
	aM = ee
	goto aw
ap:
	m.StepsLeft = b - 1
	eg = Fn3583(m)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto au
	}
	aO = eg
	goto aq
ar:
	if aO < 0 {
		ak = aj
		goto c
	}
	bJ = aO & 16777215
	ej = *(*int32)(unsafe.Add(a, _consts[77]))
	if ej <= bJ {
		ak = 0
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bJ<<4)+uint32(_consts[78])))
	bK = ek
	goto as
at:
	aP = ak
	goto d
F:
	ex = *(*int32)(unsafe.Add(a, _consts[74]))
	if i == ex {
		goto ax
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[79]))
	if aQ != 0 {
		aS = aQ
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, _consts[80]))
	if bN < 0 {
		aS = aQ
		goto h
	}
	bO = bN & 16777215
	ey = *(*int32)(unsafe.Add(a, _consts[77]))
	if bO < ey {
		goto ay
	}
	aR = 0
az:
	*(*int32)(unsafe.Add(a, _consts[79])) = aR
	aS = aR
h:
	H = aS
aA:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 2
	switch H {
	case 0, 2:
		goto i
	default:
	}
	if d&1048576 != 0 {
		aT = H
		aU = i
		goto j
	}
	if i == H {
		goto i
	}
	aT = H
	aU = i
j:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if d&5 == 1 {
		goto aB
	}
	aV = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aV
	aW = aV
	goto G
ax:
	H = 0
	goto aA
ay:
	ez = *(*int32)(unsafe.Add(a, uint32(bO<<4)+uint32(_consts[78])))
	aR = ez
	goto az
i:
	if i == H {
		goto aD
	}
	bP = 0
aE:
	if K != 0 {
		goto aF
	}
	bQ = bP
aG:
	aT = bQ
	aU = 0
	goto j
aD:
	bP = i
	goto aE
aF:
	bQ = i
	goto aG
aB:
	aV = int32(uint32(d)>>4) & 256
	goto aC
H:
	bR = 2
	eB = m.G1
	if eB == bR {
		goto aH
	}
	al = aC
	L = d
	bS = l
	e = r
	s = J
	bT = l
	f = n
	aX = l
	aY = bR
aI:
	eP = m.G1
	if eP == 2 {
		goto aJ
	}
	o = l
aK:
	eW = m.G1
	if eW == 0 {
		goto aL
	}
	g = bS
	an = bT
aM:
	eY = m.G1
	bU = 0
	if base.B2i32(eY == bU)|base.B2i32(o == bU) != 0 {
		goto aN
	}
	h = an
aO:
	e1 = m.G1
	if e1 == 0 {
		goto aP
	}
	ao = al
	p = aX
aQ:
	e2 = m.G1
	if e2 == 0 {
		goto aR
	}
	N = L
aS:
	e3 = m.G1
	if e3 == 0 {
		goto aT
	}
	ap = ao
aU:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(o == 1) != 0 {
		goto aV
	}
	bX = ap
aW:
	e7 = m.G1
	if e7 == 0 {
		goto aX
	}
	bY = bX
aY:
	aq = bY
aZ:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(o == 2) != 0 {
		goto a0
	}
a1:
	fJ = m.G1
	if fJ == 0 {
		goto a2
	}
	b8 = aq
	a2 = N
a3:
	fK = m.G1
	if fK == 0 {
		goto a4
	}
	c = b8
	a3 = a2
	Q = s
a5:
	fL = m.G1
	if fL == 0 {
		goto a6
	}
	as = a3
a7:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(o == 3) != 0 {
		goto a8
	}
	ck = as
a9:
	gj = m.G1
	if gj == 0 {
		goto ba
	}
	au = ck
bb:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(o == 4) != 0 {
		goto bc
	}
	cv = au
bd:
	v = cv
be:
	gT = m.G1
	if gT == 0 {
		goto bf
	}
	aw = c
	a8 = Q
bg:
	gV = m.G1
	if gV == 0 {
		goto bh
	}
	a9 = aw
	R = f
bi:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(o == 5) != 0 {
		goto bj
	}
	ay = a9
bk:
	gZ = m.G1
	if gZ == 0 {
		goto bl
	}
	cy = ay
	cz = v
	cA = R
bm:
	bb = cy
	bc = cz
	bd = cA
k:
	g3 = m.G1
	if g3 == 0 {
		goto bn
	}
	cB = bb
	cC = bc
	cD = bd
bo:
	g4 = m.G1
	if g4 == 0 {
		goto bp
	}
bq:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(o == 6) != 0 {
		goto br
	}
bs:
	g7 = m.G1
	if g7 == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hh = m.G1
	if hh == 1 {
		T = r
		U = d
		V = aW
		W = J
		X = K
		Y = 3
		goto b
	}
	az = cE
	goto I
aH:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 36
	eF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	eH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eK = *(*int32)(unsafe.Add(a, uint32(j)+24))
	eL = *(*int32)(unsafe.Add(a, uint32(j)+28))
	eM = *(*int32)(unsafe.Add(a, uint32(j)+32))
	eN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = eG
	L = eO
	bS = eK
	e = eN
	s = eH
	bT = eL
	f = eJ
	aX = eM
	aY = eI
	goto aI
a:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = D
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = C
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 36
	cE = 0
	goto l
aJ:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	o = eV
	goto aK
aL:
	eX = m.G0
	am = eX - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = s
	g = am
	an = am + 4
	goto aM
aN:
	m.StepsLeft = b - 1
	eZ = Fn4117(m, 2807, al, an)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		x = al
		y = L
		z = s
		A = an
		B = f
		C = aX
		D = 0
		goto a
	}
	h = eZ
	goto aO
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = bV
	p = base.B2i32(bV == 0)
	goto aQ
aR:
	if p != 0 {
		b8 = ao
		a2 = L
		goto a3
	}
	N = L & 65536
	goto aS
aT:
	if N != 0 {
		aq = ao
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	ap = g + 12
	goto aU
aV:
	m.StepsLeft = b - 1
	e5 = Fn8061(m, 2804, ap, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	bW = 1
	e6 = m.G1
	if e6 == bW {
		x = ap
		y = N
		z = s
		A = h
		B = f
		C = p
		D = bW
		goto a
	}
	bX = e5
	goto aW
aX:
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = e8
	goto aY
a0:
	aZ = 0
	fa = m.G1
	if fa == 2 {
		goto bu
	}
	O = aq
	b0 = aZ
bv:
	fh = m.G1
	if fh == 2 {
		goto bw
	}
	a0 = aZ
bx:
	fo = m.G1
	if fo == 0 {
		goto by
	}
	P = b0
	b2 = aZ
bz:
	fq = m.G1
	if fq == 0 {
		goto bA
	}
bB:
	fr = m.G1
	b3 = 0
	if base.B2i32(fr == b3)|base.B2i32(a0 == b3) != 0 {
		goto bC
	}
bD:
	ft = m.G1
	if ft == 0 {
		goto bE
	}
bF:
	fu = m.G1
	if fu == 0 {
		goto bG
	}
	a1 = P
bH:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(a0 == 1) != 0 {
		goto bI
	}
bJ:
	fy = m.G1
	if fy == 0 {
		goto bK
	}
bL:
	fI = m.G1
	if fI == 1 {
		x = aq
		y = N
		z = s
		A = h
		B = f
		C = p
		D = 2
		goto a
	}
	goto a1
bu:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 8
	fe = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fg = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	O = ff
	b0 = fg
	goto bv
m:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = b6
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = O
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = b5
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 8
	goto bL
bw:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	a0 = fn
	goto bx
by:
	fp = m.G0
	b1 = fp - 16
	m.G0 = b1
	P = b1
	b2 = base.B2i32(4294967287 < uint32(O-9))
	goto bz
bA:
	if b2 != 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn3982(m, 16904625, P)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		b5 = P
		b6 = 0
		goto m
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	m.StepsLeft = b - 1
	fv = Fn4096(m)
	a = m.M
	b = m.StepsLeft
	a1 = fv
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4111(m, a1, O)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	fx = m.G1
	if fx == b4 {
		b5 = a1
		b6 = b4
		goto m
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	b9 = 12
	ar = *(*int32)(unsafe.Add(a, uint32(h+b9)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = h
	*(*int32)(unsafe.Add(a, uint32(ar+b9))) = a2
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = e
	ca = 2
	c = ar
	a3 = ca
	Q = base.B2i32(s == ca)
	goto a5
a6:
	if Q != 0 {
		v = a3
		goto be
	}
	as = g + 8
	goto a7
a8:
	a4 = 0
	fN = m.G1
	if fN == 2 {
		goto bM
	}
	at = as
	cc = a4
bN:
	fU = m.G1
	if fU == 2 {
		goto bO
	}
	cd = a4
bP:
	f1 = m.G1
	if f1 == 0 {
		goto bQ
	}
	t = cc
	cf = a4
bR:
	f2 = m.G1
	if f2 == 0 {
		goto bS
	}
bT:
	f4 = m.G1
	cg = 0
	if base.B2i32(f4 == cg)|base.B2i32(cd == cg) != 0 {
		goto bU
	}
	a5 = t
bV:
	f7 = m.G1
	if f7 == 0 {
		goto bW
	}
bX:
	ch = a5
bY:
	f8 = m.G1
	if f8 == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gi = m.G1
	if gi == 1 {
		x = c
		y = as
		z = Q
		A = h
		B = f
		C = p
		D = 3
		goto a
	}
	ck = cj
	goto a9
bM:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(cb)))
	fT = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	at = fS
	cc = fT
	goto bN
b0:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = at
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = t
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 8
	cj = 0
	goto n
bO:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cd = f0
	goto bP
bQ:
	ce = *(*int32)(unsafe.Add(a, uint32(at)))
	t = ce
	cf = base.B2i32(ce == 0)
	goto bR
bS:
	if cf != 0 {
		goto o
	}
	if t&3 != 0 {
		goto o
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if f3&31 == 5 {
		ch = t
		goto bY
	}
o:
	goto bT
bU:
	m.StepsLeft = b - 1
	f5 = Fn6063(m, t, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto b0
	}
	a5 = f5
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(at))) = a5
	goto bX
bZ:
	cj = ch
	goto n
ba:
	gk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = gk
	goto bb
bc:
	cl = 0
	gm = m.G1
	if gm == 2 {
		goto b1
	}
	u = au
	cn = cl
b2:
	gu = m.G1
	if gu == 2 {
		goto b3
	}
	co = cl
b4:
	gB = m.G1
	if gB == 0 {
		goto b5
	}
	a6 = cn
b6:
	gD = m.G1
	if gD == 0 {
		goto b7
	}
	a7 = a6
b8:
	gF = m.G1
	cp = 0
	if base.B2i32(gF == cp)|base.B2i32(co == cp) != 0 {
		goto b9
	}
	cr = u
ca:
	cs = cr
cb:
	gI = m.G1
	if gI == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gS = m.G1
	if gS == 1 {
		x = c
		y = au
		z = Q
		A = h
		B = f
		C = p
		D = 4
		goto a
	}
	cv = cu
	goto bd
b1:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 8
	gr = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(cm)))
	gt = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	u = gs
	cn = gt
	goto b2
cd:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = 0
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = u
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = a7
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 8
	cu = 0
	goto p
b3:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	co = gA
	goto b4
b5:
	gC = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = base.B2i32(gC&18432 == 2048)
	goto b6
b7:
	if a6 != 0 {
		cs = u
		goto cb
	}
	m.StepsLeft = b - 1
	gE = Fn6026(m, u)
	a = m.M
	b = m.StepsLeft
	a7 = gE
	goto b8
b9:
	cq = 1
	m.StepsLeft = b - 1
	gG = Fn7501(m, a7, u, cq)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == cq {
		goto cd
	}
	cr = gG
	goto ca
cc:
	cu = cs
	goto p
bf:
	av = c + 132
	*(*int32)(unsafe.Add(a, uint32(c+136))) = av
	*(*int32)(unsafe.Add(a, uint32(c+128))) = aY
	*(*int32)(unsafe.Add(a, uint32(c+24))) = v
	*(*int64)(unsafe.Add(a, uint32(c+140))) = 8589934592
	gU = *(*int32)(unsafe.Add(a, _consts[38]))
	h3 = *(*int64)(unsafe.Add(a, uint32(gU+192)))
	*(*int64)(unsafe.Add(a, uint32(c+152))) = h3
	*(*int32)(unsafe.Add(a, uint32(av))) = av
	if f != 0 {
		goto ce
	}
cf:
	aw = base.B2i32(e < 0)
	a8 = av
	goto bg
ce:
	h4 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c+76))) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c+68))) = h5
	goto cf
bh:
	if aw != 0 {
		bb = aw
		bc = v
		bd = f
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, _consts[81]))
	cw = base.B2i32(uint32(e) <= uint32(ax))
	if uint32(e) <= uint32(ax) {
		bb = cw
		bc = v
		bd = ax
		goto k
	}
	a9 = cw
	R = ax
	goto bi
bj:
	m.StepsLeft = b - 1
	gX = Fn9655(m, e, 3, 0)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		x = a9
		y = v
		z = a8
		A = h
		B = R
		C = p
		D = 5
		goto a
	}
	ay = gX
	goto bk
bl:
	if ay == -1 {
		goto cg
	}
ch:
	ba = R
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = 18697576
	w = *(*int32)(unsafe.Add(a, _consts[81]))
	g2 = base.B2i32(ba == w)
	if ba == w {
		goto cj
	}
	cx = w
ck:
	*(*int32)(unsafe.Add(a, _consts[81])) = cx
	if uint32(w) < uint32(e) {
		ba = w
		goto ci
	}
	cy = w
	cz = g2
	cA = w
	goto bm
cg:
	g0 = *(*int32)(unsafe.Add(a, _consts[26]))
	if g0 == 8 {
		cB = ay
		cC = v
		cD = R
		goto bo
	}
	goto ch
cj:
	cx = e
	goto ck
bn:
	m.G0 = g + 16
	cE = h
	goto l
bp:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	goto bq
br:
	m.StepsLeft = b - 1
	Fn3982(m, 16953263, g)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		x = cB
		y = cC
		z = a8
		A = h
		B = cD
		C = p
		D = 6
		goto a
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cF = *(*int32)(unsafe.Add(a, uint32(az+12)))
	hj = *(*int32)(unsafe.Add(a, uint32(cF+8)))
	aA = hj
	be = cF
	goto K
L:
	bf = 0
	hl = m.G1
	if hl == 2 {
		goto cl
	}
	aB = aA
	cG = bf
	cH = bf
cm:
	ht = m.G1
	if ht == 2 {
		goto cn
	}
	cI = bf
co:
	hA = m.G1
	if hA == 0 {
		goto cp
	}
	bi = cG
	S = cH
cq:
	hC = m.G1
	cJ = 0
	if base.B2i32(hC == cJ)|base.B2i32(cI == cJ) != 0 {
		goto cr
	}
	bj = aB
cs:
	hF = m.G1
	if hF == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hR = m.G1
	if hR == 1 {
		T = aA
		U = az
		V = be
		W = J
		X = K
		Y = 4
		goto b
	}
	cN = cM
	goto M
cl:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 12
	hp = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(bg)))
	hr = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	aB = hq
	cG = hs
	cH = hr
	goto cm
cu:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = 0
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aB
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bi
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 12
	cM = 0
	goto q
cn:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	cI = hz
	goto co
cp:
	hB = m.G0
	bh = hB - 32
	m.G0 = bh
	bi = bh + 8
	S = bh
	goto cq
cr:
	m.StepsLeft = b - 1
	hD = Fn9679(m, aB, bi)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		goto cu
	}
	bj = hD
	goto cs
ct:
	if bj != 0 {
		bk = bj
		goto e
	}
	cK = 59
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if hG != 2 {
		bk = cK
		goto e
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if hH&36 != 0 {
		bk = cK
		goto e
	}
	cL = 1
cv:
	m.G0 = S + 32
	cM = cL
	goto q
e:
	*(*int32)(unsafe.Add(a, _consts[26])) = bk
	cL = 0
	goto cv
N:
	if cN != 0 {
		goto cw
	}
cx:
	m.G0 = n + 16
	m.StepsLeft = b
	return az
cw:
	cO = be + 12
	hT = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = hT | 48
	goto cx
}
func Fn5255(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ez, eA, eB, eC, eD, c, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, P, Q, cM, bz, bA, bB, cN, bC, bD, bE int32
	var bF, bG, cO, bH, bI, eT, eU, eV, eW, eX, eY, eZ, h, e0, e1, cP int32
	var cQ, e2, aO, d, W, e3, cR, cS, cT, I, R, X, Y, Z, aP, bJ int32
	var S, bK, an, ao, ap, e4, cU, cV, aQ, aq, ar, e5, cW, e6, cX, e7 int32
	var e8, bL, e9, fa, fb, bM, cY, cZ, c0, bN, aR, fc, bO, fd, fe, ff int32
	var fg, fh, bP, fi, fj, fk, as, c1, c2, fl, fm, fn, fo, fp, fq, fr int32
	var c3, fs, c4, ft, aS, aT, fu, c5, bQ, fv, fw, aa, fx, bR, c6, fy int32
	var c7, c8, fz, fA, fB, fC, fD, fE, bS, fF, fG, fH, c9, da, fI, bT int32
	var fJ, ab, aU, ac, T, fK, bU, fL, db, fM, aV, aW, ag, aX, ad, fN int32
	var bV, fO, fP, N, fQ, fR, aY, fS, fT, dc, bW, bX, fU, dd, de, fV int32
	var aZ, bY, fW, fX, fY, fZ, f0, f1, f2, f3, a0, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, df, gc, gd, dg, ge, gf, gg, gh, gi, gj, dh, gk, gl int32
	var gm, gn, gp, di, gq, bZ, gr, a1, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, J, K, gs, dt, du, dv, D, E, F, at, au, b0, b1, ah int32
	var av, aw, ax, ay, gt, gu, a2, a3, gv, b2, gw, gx, e, gy, dw, a4 int32
	var a5, gz, dx, dy, G, B, C, b3, j, O, b4, az, gA, gB, gC, k int32
	var gD, b5, gE, dz, gF, gG, a6, L, gH, b6, dA, gI, gJ, gK, gL, gM int32
	var a7, gN, gO, gP, gQ, U, ai, a8, b7, gR, gS, gT, gU, gV, gW, gX int32
	var aj, gY, dB, b8, dC, gZ, g0, dD, g1, dE, dF, b9, ca, g2, dG, g3 int32
	var g4, cb, a9, g5, g6, dH, g7, dI, g8, g9, dJ, dK, cc, ha, dL, cd int32
	var hb, hc, ba, hd, he, hf, ce, cf, hg, hh, hi, hj, cg, hk, hl, hm int32
	var aA, aB, aC, hn, ho, hp, hq, hr, hs, bb, ht, hu, hv, ch, hw, H int32
	var hx, aD, hy, dM, hz, bc, hA, hB, hC, ci, cj, hD, hE, hF, dN, bd int32
	var dO, V, hG, hH, dP, dQ, dR, dS, hI, ck, aE, be, hJ, bf, hK, hL int32
	var hM, hN, hO, bg, hP, hQ, hR, hS, bh, cl, cm, cn, hT, hU, hV, hW int32
	var hX, hY, hZ, co, h0, h1, bi, h2, dT, dU, h3, h4, aF, h5, h6, h7 int32
	var h8, cp, cq, cr, h9, ia, dV, ib, dW, ic, dX, dY, dZ, d0, d1, id int32
	var ie, ig, ih, ii, ij, bj, ik, il, im, d2, in, bk, io, d3, ip, iq int32
	var ir, is, it, cs, iu, iv, iw, ct, cu, d4, ix, iy, iz, iA, iB, iC int32
	var iD, cv, iE, iF, aG, iG, bl, bm, iH, d5, iI, iJ, d6, iK, bn, iL int32
	var cw, iM, iN, d7, iO, d8, d9, iP, iQ, iR, iS, iT, iU, cx, iV, iW int32
	var iX, ea, iY, cy, iZ, cz, aH, bo, bp, bq, i0, cA, eb, ec, ed, cB int32
	var br, i1, cC, i2, i3, i4, i5, i6, cD, i7, i8, i9, aI, ee, ef, ja int32
	var jb, jc, jd, je, jf, jg, eg, jh, eh, ji, bs, bt, jj, ei, cE, jk int32
	var jl, ae, jm, cF, ej, jn, ek, el, jo, jp, jq, jr, js, jt, cG, ju int32
	var jv, jw, em, jx, cH, jy, bu, bv, af, cI, bw, cJ, bx, jz, aJ, en int32
	var eo, ep, eq, er, ak, al, cK, aK, am, aL, aM, aN, jA, jB, es, et int32
	var jC, jD, cL, jE, jF, jG, jH, jI, jJ, jK, jL, by, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, eu, jU, jV, ev, jW, jX, jY, jZ, j0, j1, ew, j2 int32
	var j3, j4, j5, j6, ex, j7, ey, i, j8, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, j9, ka, kb, kc, kd, ke, f, kf int32
	var kg, kh int32
	g = 0
	ez = m.G1
	if ez == 2 {
		goto s
	}
	P = l0
	Q = l1
	cM = g
	bz = g
	bA = g
	bB = g
	cN = g
	bC = g
	bD = g
	bE = g
	bF = g
	bG = g
	cO = g
	bH = g
	bI = g
t:
	eT = m.G1
	if eT == 2 {
		goto u
	}
	h = g
v:
	e0 = m.G1
	if e0 == 0 {
		goto w
	}
	aO = cM
	d = cN
	W = cO
x:
	e3 = m.G1
	if e3 == 0 {
		goto y
	}
	cS = aO
	cT = bA
	I = bB
	R = bE
	X = bH
	Y = bI
z:
	Z = P
	aP = cS
	bJ = bz
	S = cT
	bK = bC
	an = bD
	ao = bF
	ap = bG
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = m.G1
	if e4 == 0 {
		goto A
	}
	aQ = aP
	aq = bJ
	ar = bK
B:
	e5 = m.G1
	if aq != 0 {
		goto C
	}
	cW = 1
D:
	if cW == 0 {
		ab = Z
		aU = aQ
		ac = S
		T = ar
		goto f
	}
	e6 = m.G1
	cX = 0
	if base.B2i32(e6 == cX)|base.B2i32(h == cX) != 0 {
		goto E
	}
	bL = aQ
F:
	e9 = m.G1
	if e9 == 0 {
		goto G
	}
	bN = Z
	aR = bL
H:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(h == 1) != 0 {
		goto I
	}
	bT = S
J:
	fJ = m.G1
	if fJ == 0 {
		i = bT
		goto a
	}
	ab = bN
	aU = aR
	ac = bT
	T = ar
f:
	fK = m.G1
	if fK == 0 {
		goto K
	}
	aV = aU
	aW = aq
	ag = an
	aX = ao
	ad = ap
L:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	N = aV
N:
	fQ = m.G1
	if fQ == 0 {
		goto O
	}
	bW = aW
	bX = aX
P:
	fU = m.G1
	if fU == 0 {
		goto Q
	}
	aZ = ab
	bY = Q
R:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
	bZ = ac
T:
	gr = m.G1
	if gr == 0 {
		i = bZ
		goto a
	}
	a1 = aZ
	dj = bY
	dk = N
	dl = bW
	dm = bZ
	dn = I
	do = T
	dp = ag
	dq = R
	dr = bX
	ds = ad
	J = X
	K = Y
U:
	gs = m.G1
	if gs == 0 {
		goto V
	}
	du = dm
	dv = dp
	D = dq
	E = ds
	F = W
W:
	at = a1
	au = dj
	b0 = dk
	b1 = dl
	ah = du
	av = dn
	aw = do
	ax = dv
	ay = dr
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = m.G1
	if gt == 0 {
		goto X
	}
	a2 = b0
	a3 = b1
Y:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(h == 4) != 0 {
		goto Z
	}
	e = ax
aa:
	gy = m.G1
	if gy == 0 {
		goto ab
	}
	a4 = a2
	a5 = a3
ac:
	gz = m.G1
	if gz == 0 {
		goto ad
	}
	dx = a4
	dy = av
ae:
	G = at
	B = au
	C = dx
	b3 = a5
	j = ah
	O = dy
	b4 = aw
	az = ay
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(h == 5) != 0 {
		goto ag
	}
	k = b4
ah:
	gD = m.G1
	if gD != 0 {
		goto ai
	}
	b5 = base.B2i32(k <= 0)
aj:
	gE = m.G1
	if gE == 0 {
		goto ak
	}
	a6 = b5
	L = az
al:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(h == 6) != 0 {
		goto am
	}
	H = O
an:
	hx = m.G1
	if hx != 0 {
		goto ao
	}
	aD = base.B2i32(H&-3 == 0)
ap:
	hy = m.G1
	if hy == 0 {
		goto aq
	}
	bc = G
ar:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(h == 7) != 0 {
		goto as
	}
at:
	hC = m.G1
	if hC == 0 {
		goto au
	}
	ci = bc
	cj = aD
av:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(h == 8) != 0 {
		goto aw
	}
	dN = H
ax:
	bd = ci
	dO = cj
	V = dN
ay:
	hG = m.G1
	if hG == 0 {
		goto az
	}
	ck = bd
	aE = B
	be = dO
aA:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(h == 9) != 0 {
		goto aB
	}
	bk = ck
aC:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(h == 10) != 0 {
		goto aD
	}
	cy = j
aE:
	iZ = m.G1
	if iZ == 0 {
		i = cy
		goto a
	}
	cz = bk
	aH = aE
	bo = be
	bp = cy
	bq = V
h:
	i0 = m.G1
	if i0 == 0 {
		goto aF
	}
	cB = cz
	br = C
aG:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(h == 11) != 0 {
		goto aH
	}
	cH = bp
aI:
	jy = m.G1
	if jy == 0 {
		i = cH
		goto a
	}
	bu = cB
	bv = aH
	af = br
	cI = bo
	bw = cH
	cJ = bq
	bx = L
i:
	jz = m.G1
	if jz == 0 {
		goto aJ
	}
	ep = cI
	eq = cJ
	er = k
aK:
	ak = bu
	al = bv
	cK = af
	aK = ep
	am = bw
	aL = eq
	aM = er
	aN = bx
j:
	jA = m.G1
	if jA == 0 {
		goto aL
	}
	et = cK
aM:
	jC = m.G1
	if jC == 0 {
		goto aN
	}
	cL = ak
aO:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(h == 12) != 0 {
		goto aP
	}
	ey = am
aQ:
	i = ey
a:
	j8 = m.G1
	if j8 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 60
	eD = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = eE
	Q = eS
	cM = eF
	bz = eG
	bA = eI
	bB = eH
	cN = eJ
	bC = eK
	bD = eL
	bE = eM
	bF = eO
	bG = eN
	cO = eP
	bH = eQ
	bI = eR
	goto t
b:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = A
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = z
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 60
	m.StepsLeft = b
	return 0
u:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	h = eZ
	goto v
w:
	e1 = m.G0
	cP = e1 - 1040
	m.G0 = cP
	cQ = P + 32
	e2 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aO = base.B2i32(e2 == 0)
	d = cP
	W = cQ
	goto x
y:
	if aO != 0 {
		a1 = P
		dj = Q
		dk = aO
		dl = bz
		dm = bA
		dn = bB
		do = bC
		dp = bD
		dq = bE
		dr = bF
		ds = bG
		J = bH
		K = bI
		goto U
	}
	cR = 2
	cS = cR
	cT = cR
	I = P + 40
	R = P + 44
	X = P + 36
	Y = P + 104
	goto z
A:
	if aP != 2 {
		i = S
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(I)))
	cV = *(*int32)(unsafe.Add(a, uint32(R)))
	aQ = cU
	aq = base.B2i32(cU != cV)
	ar = cV
	goto B
C:
	cW = e5
	goto D
E:
	m.StepsLeft = b - 1
	e7 = Fn4986(m, Z)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		l = Z
		n = Q
		o = aQ
		p = aq
		q = S
		r = I
		s = ar
		t = an
		u = R
		v = ao
		w = ap
		x = W
		y = X
		z = Y
		A = 0
		goto b
	}
	bL = e7
	goto F
G:
	if 0 <= bL {
		goto aS
	}
	if Q != 0 {
		goto aT
	}
	bM = *(*int32)(unsafe.Add(a, _consts[26]))
	cY = 0
	cZ = base.B2i32(bM+1073741824 < cY)
	if cZ == cY {
		goto aU
	}
	bN = cZ
	aR = bM
	goto H
aS:
	fa = *(*int32)(unsafe.Add(a, uint32(R)))
	fb = *(*int32)(unsafe.Add(a, uint32(I)))
	ab = Z
	aU = fb
	ac = S
	T = fa
	goto f
aT:
	i = 6
	goto a
aU:
	c0 = 1
	i = bM<<(uint(c0)%32) | c0
	goto a
I:
	bO = 0
	fd = m.G1
	if fd == 2 {
		goto aV
	}
	as = aR
	c1 = bO
	c2 = bO
aW:
	fl = m.G1
	if fl == 2 {
		goto aX
	}
	c3 = bO
aY:
	fs = m.G1
	if fs == 0 {
		goto aZ
	}
	aS = c1
	aT = c2
a0:
	fu = m.G1
	c5 = 0
	if base.B2i32(fu == c5)|base.B2i32(c3 == c5) != 0 {
		goto a1
	}
	aa = aS
a2:
	fx = m.G1
	if fx == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	da = 1
	fI = m.G1
	if fI == da {
		l = bN
		n = Q
		o = aR
		p = aq
		q = S
		r = I
		s = ar
		t = an
		u = R
		v = ao
		w = ap
		x = W
		y = X
		z = Y
		A = da
		goto b
	}
	bT = c9
	goto J
aV:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 12
	fh = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(bP)))
	fj = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	as = fi
	c1 = fj
	c2 = fk
	goto aW
a4:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = as
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = aT
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	c9 = 0
	goto k
aX:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	c3 = fr
	goto aY
aZ:
	c4 = as >> 31
	ft = *(*int32)(unsafe.Add(a, _consts[20]))
	aS = ft
	aT = c4 ^ as - c4
	goto a0
a1:
	bQ = 1
	m.StepsLeft = b - 1
	fv = Fn3221(m, aS, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == bQ {
		goto a4
	}
	aa = fv
	goto a2
a3:
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bR&16384 != 0 {
		goto a5
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aT
	c7 = bR
	c8 = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = c8
	if as < 0 {
		goto a7
	}
a8:
	c9 = aa
	goto k
a5:
	c6 = bR&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aa))) = c6
	c7 = c6
	c8 = aT
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7 & -8193
	goto a8
K:
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	fL = *(*int32)(unsafe.Add(a, uint32(X)))
	db = bU + fL + aU
	*(*int32)(unsafe.Add(a, uint32(d)+1036)) = db
	fM = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = T + bU
	aW = d + 1036
	ag = bU
	aX = fM
	ad = db
	goto L
M:
	bV = 0
	m.StepsLeft = b - 1
	fO = Fn8311(m, aX, bV, bV, aW, aV, bV)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		l = ab
		n = Q
		o = aV
		p = aW
		q = ac
		r = I
		s = T
		t = ag
		u = R
		v = aX
		w = ad
		x = W
		y = X
		z = Y
		A = 2
		goto b
	}
	N = fO
	goto N
O:
	fR = *(*int32)(unsafe.Add(a, uint32(d)+1036))
	aY = fR - ad
	fS = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aY + fS
	fT = base.B2i32(6 < uint32(N))
	if 6 < uint32(N) {
		Z = ab
		aP = N
		bJ = fT
		S = ac
		bK = T
		an = ag
		ao = aY
		ap = ad
		goto e
	}
	dc = base.B2i32(int32(1)<<(uint(N)%32)&67 == 0)
	if int32(1)<<(uint(N)%32)&67 == 0 {
		Z = ab
		aP = N
		bJ = dc
		S = ac
		bK = T
		an = ag
		ao = aY
		ap = ad
		goto e
	}
	bW = dc
	bX = aY
	goto P
Q:
	dd = 0
	de = base.B2i32(Q == dd)
	if de != dd {
		fV = *(*int32)(unsafe.Add(a, uint32(ab+104)))
		aZ = fV
		bY = de
		goto R
	}
	i = 6
	goto a
S:
	fX = m.G1
	if fX == 2 {
		goto a9
	}
	a0 = aZ
ba:
	f4 = m.G1
	f5 = m.G1
	if f5 == 2 {
		goto bb
	}
	df = 0
bc:
	if base.B2i32(f4 == 0)|base.B2i32(df == 0) != 0 {
		goto bd
	}
	dg = a0
be:
	ge = m.G1
	if ge == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gq = m.G1
	if gq == 1 {
		l = aZ
		n = bY
		o = N
		p = bW
		q = ac
		r = I
		s = T
		t = ag
		u = R
		v = bX
		w = ad
		x = W
		y = X
		z = Y
		A = 3
		goto b
	}
	bZ = di
	goto T
a9:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	a0 = f3
	goto ba
bg:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	dh = 4
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + dh
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = a0
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + dh
	di = 0
	goto l
bb:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	df = gb
	goto bc
bd:
	m.StepsLeft = b - 1
	gc = Fn8320(m, a0)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		goto bg
	}
	dg = gc
	goto be
bf:
	di = dg
	goto l
V:
	dt = 2
	du = dt
	dv = dt
	D = d + 1024
	E = a1 + 8
	F = a1 + 104
	goto W
X:
	if ax != 2 {
		i = ah
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(d)+1036)) = d
	a2 = gu
	a3 = d + 1036
	goto Y
Z:
	b2 = 0
	m.StepsLeft = b - 1
	gw = Fn8311(m, a2, b2, b2, a3, D, b2)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		l = at
		n = au
		o = a2
		p = a3
		q = ah
		r = av
		s = aw
		t = ax
		u = D
		v = ay
		w = E
		x = F
		y = J
		z = K
		A = 4
		goto b
	}
	e = gw
	goto aa
ab:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+1036))
	a4 = dw
	a5 = base.B2i32(d == dw)
	goto ac
ad:
	if a5 != 0 {
		ak = at
		al = au
		cK = a4
		aK = a5
		am = ah
		aL = av
		aM = aw
		aN = ay
		goto j
	}
	dx = d
	dy = a4 - d
	goto ae
ag:
	m.StepsLeft = b - 1
	gB = Fn5226(m, G, C, O)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		l = G
		n = B
		o = C
		p = b3
		q = j
		r = O
		s = b4
		t = e
		u = D
		v = az
		w = E
		x = F
		y = J
		z = K
		A = 5
		goto b
	}
	k = gB
	goto ah
ai:
	b5 = b3
	goto aj
ak:
	if b5 != 0 {
		gF = *(*int32)(unsafe.Add(a, _consts[26]))
		gG = *(*int32)(unsafe.Add(a, uint32(G)))
		a6 = gG
		L = gF
		goto al
	}
	dz = base.B2i32(O == k)
	if O == k {
		ak = G
		al = B
		cK = C
		aK = dz
		am = j
		aL = O
		aM = k
		aN = az
		goto j
	}
	bu = G
	bv = B
	af = C + k
	cI = dz
	bw = j
	cJ = O
	bx = az
	goto i
am:
	b6 = 0
	dA = 2
	gI = m.G1
	if gI == dA {
		goto bh
	}
	U = L
	ai = a6
	a8 = 5
	b7 = dA
bi:
	gR = m.G1
	if gR == 2 {
		goto bj
	}
	aj = b6
bk:
	gY = m.G1
	if gY == 0 {
		goto bl
	}
	b8 = b6
	dC = b6
bm:
	gZ = m.G1
	if gZ == 0 {
		goto bn
	}
	dD = b8
bo:
	g1 = m.G1
	if g1 == 0 {
		goto bp
	}
	b9 = U
	ca = ai
bq:
	g2 = m.G1
	dG = 0
	if base.B2i32(g2 == dG)|base.B2i32(aj == dG) != 0 {
		goto br
	}
bs:
	g4 = m.G1
	if g4 == 0 {
		goto bt
	}
	cb = b9
	a9 = ca
bu:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(aj == 1) != 0 {
		goto bv
	}
	dI = a9
bw:
	g8 = m.G1
	if g8 == 0 {
		goto bx
	}
	dJ = cb
by:
	dK = dJ
	cc = dI
bz:
	ha = m.G1
	if ha == 0 {
		goto bA
	}
	dL = dK
	cd = cc
bB:
	hb = m.G1
	if hb == 0 {
		goto bC
	}
	ba = dL
bD:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(aj == 2) != 0 {
		goto bE
	}
bF:
	hf = m.G1
	if hf == 0 {
		goto bG
	}
	ce = ba
	cf = cd
bH:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(aj == 3) != 0 {
		goto bI
	}
bJ:
	hi = m.G1
	if hi == 0 {
		goto bK
	}
	cg = ce
bL:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(aj == 4) != 0 {
		goto bM
	}
bN:
	hm = m.G1
	if hm == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hw = m.G1
	if hw == 1 {
		l = G
		n = B
		o = C
		p = a6
		q = j
		r = O
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 6
		goto b
	}
	H = ch
	goto an
bh:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 16
	gM = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(a7)))
	gO = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	U = gN
	ai = gO
	a8 = gP
	b7 = gQ
	goto bi
c:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = aC
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = aA
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = b7
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 16
	ch = 0
	goto d
bj:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	aj = gX
	goto bk
bl:
	dB = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	b8 = dB
	dC = base.B2i32(dB == 0)
	goto bm
bn:
	if dC != 0 {
		dL = U
		cd = ai
		goto bB
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	if g0 < 0 {
		ce = U
		cf = ai
		goto bH
	}
	dD = base.B2i32(U == 6)
	goto bo
bp:
	if dD != 0 {
		cb = U
		a9 = ai
		goto bu
	}
	dE = 2
	dF = base.B2i32(U != 27)
	if U != 27 {
		dK = dF
		cc = dE
		goto bz
	}
	b9 = dF
	ca = dE
	goto bq
br:
	m.StepsLeft = b - 1
	Fn8057(m)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		aA = b9
		aB = ca
		aC = 0
		goto c
	}
	goto bs
bt:
	ch = a8
	goto d
bv:
	m.StepsLeft = b - 1
	g6 = Fn4992(m, a9, a8, b7)
	a = m.M
	b = m.StepsLeft
	dH = 1
	g7 = m.G1
	if g7 == dH {
		aA = cb
		aB = a9
		aC = dH
		goto c
	}
	dI = g6
	goto bw
bx:
	g9 = 18896756
	*(*int32)(unsafe.Add(a, _consts[26])) = 6
	dJ = g9
	goto by
bA:
	ch = cc
	goto d
bC:
	hc = *(*int32)(unsafe.Add(a, _consts[82]))
	ba = hc
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn3962(m, ba, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		aA = ba
		aB = cd
		aC = 2
		goto c
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.StepsLeft = b - 1
	Fn8057(m)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		aA = ce
		aB = cf
		aC = 3
		goto c
	}
	goto bJ
bK:
	hj = *(*int32)(unsafe.Add(a, _consts[82]))
	cg = hj
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn3962(m, cg, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		aA = cg
		aB = cf
		aC = 4
		goto c
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aD = a6
	goto ap
aq:
	if aD == 0 {
		goto bP
	}
	if H != 0 {
		cz = G
		aH = B
		bo = aD
		bp = j
		bq = H
		goto h
	}
	hz = *(*int32)(unsafe.Add(a, _consts[83]))
	bc = hz
	goto ar
bP:
	dM = base.B2i32(H&1 == 0)
	if H&1 == 0 {
		ci = G
		cj = dM
		goto av
	}
	bd = G
	dO = dM
	V = H >> 1
	goto ay
as:
	m.StepsLeft = b - 1
	Fn3962(m, bc, 16984397, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		l = bc
		n = B
		o = C
		p = aD
		q = j
		r = H
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 7
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	hE = Fn5870(m, H)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		l = ci
		n = B
		o = C
		p = cj
		q = j
		r = H
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 8
		goto b
	}
	dN = hE
	goto ax
az:
	hH = base.B2i32(V == 0)
	if V == 0 {
		cz = bd
		aH = B
		bo = hH
		bp = j
		bq = V
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	dQ = base.B2i32(0 <= dP)
	if 0 <= dP {
		bu = bd
		bv = B
		af = C
		cI = dQ
		bw = j
		cJ = V
		bx = L
		goto i
	}
	dR = 0
	dS = base.B2i32(B == dR)
	if dS != dR {
		hI = *(*int32)(unsafe.Add(a, _consts[82]))
		ck = dS
		aE = hI
		be = dQ
		goto aA
	}
	i = 6
	goto a
aB:
	bf = 0
	hK = m.G1
	if hK == 2 {
		goto bQ
	}
	bh = 17962768
	cl = bf
	cm = bf
	cn = bf
bR:
	hT = m.G1
	if hT == 2 {
		goto bS
	}
	co = bf
bT:
	h0 = m.G1
	if h0 == 0 {
		goto bU
	}
	bi = bh
bV:
	h2 = m.G1
	dT = 0
	if base.B2i32(h2 == dT)|base.B2i32(co == dT) != 0 {
		goto bW
	}
bX:
	h4 = m.G1
	if h4 == 0 {
		goto bY
	}
	aF = bi
bZ:
	h5 = m.G1
	if h5 == 0 {
		goto b0
	}
	cp = cl
	cq = cm
	cr = cn
b1:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(co == 1) != 0 {
		goto b2
	}
	dW = aF
b3:
	ic = m.G1
	if ic == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	in = m.G1
	if in == 1 {
		l = ck
		n = aE
		o = C
		p = be
		q = j
		r = V
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 9
		goto b
	}
	bk = d2
	goto aC
bQ:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 16
	hO = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(bg)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = hP
	cl = hS
	cm = hQ
	cn = hR
	goto bR
n:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = d1
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = dX
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = d0
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = dY
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 16
	d2 = 0
	goto m
bS:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	co = hZ
	goto bT
bU:
	if bh != 0 {
		aF = bh
		goto bZ
	}
	h1 = *(*int32)(unsafe.Add(a, _consts[19]))
	bi = h1
	goto bV
bW:
	dU = 0
	m.StepsLeft = b - 1
	Fn3962(m, bi, 16845058, dU)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		dX = bi
		dY = cl
		dZ = cm
		d0 = cn
		d1 = dU
		goto n
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	h6 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	h7 = Fn9825(m, aF)
	a = m.M
	b = m.StepsLeft
	h8 = *(*int32)(unsafe.Add(a, _consts[74]))
	cp = h7
	cq = h8
	cr = h6
	goto b1
b2:
	m.StepsLeft = b - 1
	ia = Fn7496(m, cr, aF, cp, cq)
	a = m.M
	b = m.StepsLeft
	dV = 1
	ib = m.G1
	if ib == dV {
		dX = aF
		dY = cp
		dZ = cq
		d0 = cr
		d1 = dV
		goto n
	}
	dW = ia
	goto b3
b4:
	d2 = dW
	goto m
aD:
	d3 = 0
	ip = m.G1
	if ip == 2 {
		goto b5
	}
	ct = aE
	cu = bk
	d4 = d3
b6:
	ix = m.G1
	if ix == 2 {
		goto b7
	}
	cv = d3
b8:
	iE = m.G1
	if iE == 0 {
		goto b9
	}
	bl = cu
	bm = d4
ca:
	iH = m.G1
	d5 = 0
	if base.B2i32(iH == d5)|base.B2i32(cv == d5) != 0 {
		goto cb
	}
	d6 = bl
cc:
	iK = m.G1
	if iK != 0 {
		goto cd
	}
	bn = bm + 8
ce:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(cv == 1) != 0 {
		goto cf
	}
	d7 = bn
cg:
	iO = m.G1
	if iO == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iY = m.G1
	if iY == 1 {
		l = bk
		n = aE
		o = C
		p = be
		q = j
		r = V
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 10
		goto b
	}
	cy = ea
	goto aE
b5:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 12
	it = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(cs)))
	iv = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = iu
	cu = iw
	d4 = iv
	goto b6
p:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = d9
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ct
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = bm
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 12
	ea = 0
	goto o
b7:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	cv = iD
	goto b8
b9:
	iF = m.G0
	aG = iF - 16
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cu
	iG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = iG
	bl = aG + 8
	bm = aG
	goto ca
cb:
	m.StepsLeft = b - 1
	iI = Fn7575(m, bl)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		d8 = bl
		d9 = 0
		goto p
	}
	d6 = iI
	goto cc
cd:
	bn = d6
	goto ce
cf:
	cw = 1
	m.StepsLeft = b - 1
	iM = Fn6056(m, cw, bn, ct)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == cw {
		d8 = bn
		d9 = cw
		goto p
	}
	d7 = iM
	goto cg
ch:
	m.G0 = bm + 16
	ea = d7
	goto o
aF:
	if aH != 0 {
		goto ci
	}
	cA = *(*int32)(unsafe.Add(a, _consts[26]))
	eb = 0
	ec = base.B2i32(cA+1073741824 < eb)
	if ec == eb {
		goto cj
	}
	cB = ec
	br = cA
	goto aG
ci:
	i = 6
	goto a
cj:
	ed = 1
	i = cA<<(uint(ed)%32) | ed
	goto a
aH:
	cC = 0
	i2 = m.G1
	if i2 == 2 {
		goto ck
	}
	aI = br
	ee = cC
	ef = cC
cl:
	ja = m.G1
	if ja == 2 {
		goto cm
	}
	eg = cC
cn:
	jh = m.G1
	if jh == 0 {
		goto co
	}
	bs = ee
	bt = ef
cp:
	jj = m.G1
	ei = 0
	if base.B2i32(jj == ei)|base.B2i32(eg == ei) != 0 {
		goto cq
	}
	ae = bs
cr:
	jm = m.G1
	if jm == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jx = m.G1
	if jx == 1 {
		l = cB
		n = aH
		o = br
		p = bo
		q = bp
		r = bq
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 11
		goto b
	}
	cH = em
	goto aI
ck:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 12
	i6 = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(cD)))
	i8 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	aI = i7
	ee = i8
	ef = i9
	goto cl
ct:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = 0
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aI
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = bt
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 12
	em = 0
	goto q
cm:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	eg = jg
	goto cn
co:
	eh = aI >> 31
	ji = *(*int32)(unsafe.Add(a, _consts[20]))
	bs = ji
	bt = eh ^ aI - eh
	goto cp
cq:
	cE = 1
	m.StepsLeft = b - 1
	jk = Fn3221(m, bs, cE, cE)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == cE {
		goto ct
	}
	ae = jk
	goto cr
cs:
	cF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cF&16384 != 0 {
		goto cu
	}
	jn = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = bt
	ek = cF
	el = 1
cv:
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = el
	if aI < 0 {
		goto cw
	}
cx:
	em = ae
	goto q
cu:
	ej = cF&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ae))) = ej
	ek = ej
	el = bt
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ek & -8193
	goto cx
aJ:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+1036))
	en = aJ - af
	eo = base.B2i32(af != aJ)
	if af != aJ {
		G = bu
		B = bv
		C = af
		b3 = eo
		j = bw
		O = en
		b4 = aJ
		az = bx
		goto af
	}
	ep = eo
	eq = en
	er = aJ
	goto aK
aL:
	jB = base.B2i32(6 < uint32(e))
	if 6 < uint32(e) {
		at = ak
		au = al
		b0 = jB
		b1 = aK
		ah = am
		av = aL
		aw = aM
		ax = e
		ay = aN
		goto g
	}
	es = base.B2i32(int32(1)<<(uint(e)%32)&67 == 0)
	if int32(1)<<(uint(e)%32)&67 == 0 {
		at = ak
		au = al
		b0 = es
		b1 = aK
		ah = am
		av = aL
		aw = aM
		ax = e
		ay = aN
		goto g
	}
	et = es
	goto aM
aN:
	if al == 0 {
		jD = *(*int32)(unsafe.Add(a, uint32(ak+104)))
		cL = jD
		goto aO
	}
	i = 6
	goto a
aP:
	jF = m.G1
	if jF == 2 {
		goto cy
	}
	by = cL
cz:
	jM = m.G1
	jN = m.G1
	if jN == 2 {
		goto cA
	}
	eu = 0
cB:
	if base.B2i32(jM == 0)|base.B2i32(eu == 0) != 0 {
		goto cC
	}
	ev = by
cD:
	jW = m.G1
	if jW == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	j7 = m.G1
	if j7 == 1 {
		l = cL
		n = al
		o = et
		p = aK
		q = am
		r = aL
		s = aM
		t = e
		u = D
		v = aN
		w = E
		x = F
		y = J
		z = K
		A = 12
		goto b
	}
	ey = ex
	goto aQ
cy:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 4
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	by = jL
	goto cz
cF:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = 0
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	ew = 4
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + ew
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = by
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + ew
	ex = 0
	goto r
cA:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	eu = jT
	goto cB
cC:
	m.StepsLeft = b - 1
	jU = Fn8320(m, by)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		goto cF
	}
	ev = jU
	goto cD
cE:
	ex = ev
	goto r
aR:
	m.G0 = d + 1040
	m.StepsLeft = b
	return i
}
func Fn5292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cj, ck, cl, cm, cn, A, co, cp, cq, cr, cs, ct, l, n, c int32
	var S, bq, q, cu, cv, cw, cx, cy, cz, cA, d, cB, B, cC, T, H int32
	var I, cD, br, ao, cE, bs, cF, cG, J, cH, cI, r, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, x, cR, cS, cT, cU, cV, cW, cX, bt, cY, bu, cZ int32
	var ap, c0, bv, bw, c1, c2, c3, c4, c5, c6, c7, bx, c8, c9, da, db int32
	var dc, aq, by, dd, U, de, bz, bA, ar, df, dg, V, as, dh, di, dj int32
	var dk, dl, dm, dn, do, W, dp, dq, dr, ds, dt, du, dv, dw, bB, bC int32
	var dx, dy, bD, dz, dA, dB, dC, dD, dE, bE, dF, dG, dH, dI, dJ, bF int32
	var dK, bG, bH, C, D, dL, bI, dM, dN, t, K, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, y, dW, dX, dY, dZ, d0, d1, d2, bJ, d3, bK, d4, at int32
	var d5, bL, bM, d6, d7, d8, d9, ea, eb, ec, bN, ed, ee, ef, eg, eh int32
	var au, ei, X, ej, Y, ek, el, em, en, eo, ep, eq, er, es, Z, et int32
	var eu, ev, ew, ex, ey, ez, eA, bO, bP, eB, eC, bQ, eD, eE, eF, eG int32
	var eH, eI, bR, eJ, eK, eL, eM, eN, bS, eO, bT, av, eP, bU, aw, aa int32
	var u, o, v, eQ, eR, bV, s, ax, w, eS, bW, ab, eT, bX, ay, bY int32
	var eU, bZ, b0, az, ac, z, E, eV, ad, aA, aB, eW, eX, eY, b1, eZ int32
	var b2, e0, p, F, e1, aC, e2, b3, b4, e3, e4, ae, aD, aE, e5, e6 int32
	var e7, L, N, O, P, Q, e8, e9, fa, af, aF, aG, aH, aI, fb, fc int32
	var fd, b5, aJ, aK, aL, aM, fe, ff, ag, fg, fh, fi, b6, aN, aO, aP int32
	var aQ, fj, fk, ah, fl, fm, fn, b7, aR, aS, aT, aU, fo, fp, ai, fq int32
	var fr, fs, b8, aV, aW, aX, aY, aZ, a0, ft, fu, aj, fv, fw, fx, b9 int32
	var a1, a2, a3, a4, a5, a6, fy, fz, ak, fA, fB, fC, ca, a7, a8, a9 int32
	var ba, bb, bc, fD, fE, al, fF, fG, fH, bd, be, am, bf, bg, bh, bi int32
	var fI, fJ, fK, cb, bj, bk, bl, bm, bn, bo, fL, fM, an, fN, fO, fP int32
	var cc, cd, ce, cf, cg, ch, ci, fQ, fR, bp, fS, fT, fU, e, f, g int32
	var h, i, j, k, fV, fW, fX, fY, fZ, f0, G, f1, f2, f3 int32
	R = 0
	cj = m.G1
	if cj == 2 {
		goto l
	}
	l = l0
	n = l1
	c = l2
	S = R
	bq = R
	q = R
m:
	cu = m.G1
	if cu == 2 {
		goto n
	}
	d = R
o:
	cB = m.G1
	if cB != 0 {
		goto p
	}
	B = base.B2i32(c == 0)
q:
	cC = m.G1
	if cC == 0 {
		goto r
	}
	H = S
	I = B
s:
	cD = m.G1
	if I != 0 {
		goto t
	}
	br = 1
u:
	ao = 0
	cE = m.G1
	if base.B2i32(cE == ao)|base.B2i32(d == ao) != 0 {
		goto v
	}
	bs = ao
w:
	if bs != 0 {
		goto x
	}
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	J = I
A:
	cH = m.G1
	if cH == 0 {
		goto B
	}
	r = H
C:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
	U = J
E:
	de = m.G1
	if de == 0 {
		goto F
	}
	bA = r
	ar = U
G:
	df = m.G1
	if df == 0 {
		goto H
	}
	V = bA
	as = ar
I:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
	bG = q
K:
	bH = V
	C = as
	D = bG
L:
	dL = m.G1
	if dL == 0 {
		goto M
	}
	t = l
	K = bH
N:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
	X = n
P:
	ej = m.G1
	if ej == 0 {
		goto Q
	}
	Y = X
R:
	ek = m.G1
	if ek|Y != 0 {
		goto S
	}
	av = t >> 1
T:
	eP = m.G1
	if eP != 0 {
		goto U
	}
	bU = av & 207
V:
	aw = av
	aa = Y
	u = C
	o = D
	v = bU
h:
	eQ = m.G1
	if eQ == 0 {
		goto W
	}
	az = aw
	ac = aa
	z = v
	E = u
X:
	eV = m.G1
	if eV == 0 {
		goto Y
	}
	aB = az
Z:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
ab:
	eY = m.G1
	if eY == 0 {
		goto ac
	}
	b1 = aB
ad:
	eZ = m.G1
	if eZ == 0 {
		goto ae
	}
	ae = b1
	aD = ac
	aE = E
af:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
ah:
	e7 = m.G1
	if e7 == 0 {
		goto ai
	}
	L = ae
	N = aD
	O = z
	P = aE
	Q = o
b:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
ak:
	fa = m.G1
	if fa == 0 {
		goto al
	}
	af = L
	aF = N
	aG = O
	aH = P
	aI = Q
am:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
ao:
	fd = m.G1
	if fd == 0 {
		goto ap
	}
	b5 = af
	aJ = aF
	aK = aG
	aL = aH
	aM = aI
aq:
	fe = m.G1
	if fe == 0 {
		goto ar
	}
	ag = b5
as:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 9) != 0 {
		goto at
	}
au:
	fi = m.G1
	if fi == 0 {
		goto av
	}
	b6 = ag
	aN = aJ
	aO = aK
	aP = aL
	aQ = aM
aw:
	fj = m.G1
	if fj == 0 {
		goto ax
	}
	ah = b6
ay:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 10) != 0 {
		goto az
	}
aA:
	fn = m.G1
	if fn == 0 {
		goto aB
	}
	b7 = ah
	aR = aN
	aS = aO
	aT = aP
	aU = aQ
aC:
	fo = m.G1
	if fo == 0 {
		goto aD
	}
	ai = b7
aE:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(d == 11) != 0 {
		goto aF
	}
aG:
	fs = m.G1
	if fs == 0 {
		goto aH
	}
	b8 = ai
	aV = aR
	aW = c
	aX = aS
	aY = d
	aZ = aT
	a0 = aU
aI:
	ft = m.G1
	if ft == 0 {
		goto aJ
	}
	aj = b8
aK:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aY == 12) != 0 {
		goto aL
	}
aM:
	fx = m.G1
	if fx == 0 {
		goto aN
	}
	b9 = aj
	a1 = aV
	a2 = aW
	a3 = aX
	a4 = aY
	a5 = aZ
	a6 = a0
aO:
	fy = m.G1
	if fy == 0 {
		goto aP
	}
	ak = b9
aQ:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(a4 == 13) != 0 {
		goto aR
	}
aS:
	fC = m.G1
	if fC == 0 {
		goto aT
	}
	ca = ak
	a7 = a1
	a8 = a2
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
aU:
	fD = m.G1
	if fD == 0 {
		goto aV
	}
	al = ca
aW:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(ba == 14) != 0 {
		goto aX
	}
aY:
	fH = m.G1
	if fH == 0 {
		goto aZ
	}
	bd = al
	be = a7
	am = a8
	bf = a9
	bg = ba
	bh = bb
	bi = bc
a0:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(bg == 15) != 0 {
		goto a1
	}
a2:
	fK = m.G1
	if fK == 0 {
		goto a3
	}
	cb = bd
	bj = be
	bk = am
	bl = bf
	bm = bg
	bn = bh
	bo = bi
a4:
	fL = m.G1
	if fL == 0 {
		goto a5
	}
	an = cb
a6:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(bm == 16) != 0 {
		goto a7
	}
a8:
	fP = m.G1
	if fP == 0 {
		goto a9
	}
	cc = an
	cd = bj
	ce = bk
	cf = bl
	cg = bm
	ch = bn
	ci = bo
ba:
	fQ = m.G1
	if fQ == 0 {
		goto bb
	}
	bp = cc
bc:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(cg == 17) != 0 {
		goto bd
	}
be:
	fU = m.G1
	if fU == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 24
	cn = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	cp = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = co
	n = ct
	c = cp
	S = cq
	bq = cr
	q = cs
	goto m
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = k
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = j
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 24
	m.StepsLeft = b
	return 0
n:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	d = cA
	goto o
p:
	B = bq
	goto q
r:
	if B != 0 {
		L = l
		N = n
		O = S
		P = B
		Q = q
		goto b
	}
	if c&3 != 0 {
		L = l
		N = n
		O = S
		P = B
		Q = q
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&2048 != 0 {
		L = l
		N = n
		O = T
		P = B
		Q = q
		goto b
	}
	H = T
	I = base.B2i32(T&16415 != 16389)
	goto s
t:
	br = cD
	goto u
v:
	bs = br
	goto w
x:
	m.StepsLeft = b - 1
	Fn7533(m, c)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		e = l
		f = n
		g = c
		h = H
		i = I
		j = q
		k = 0
		goto a
	}
	goto y
z:
	if 3 <= uint32(l) {
		af = l
		aF = n
		aG = H
		aH = I
		aI = q
		goto am
	}
	J = base.B2i32(l == 0)
	goto A
B:
	if J != 0 {
		bA = H
		ar = J
		goto G
	}
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	r = cI
	goto C
D:
	cK = m.G1
	if cK == 2 {
		goto bg
	}
	x = r
bh:
	cR = m.G1
	if cR == 2 {
		goto bi
	}
	bt = 0
bj:
	cY = m.G1
	if cY == 0 {
		goto bk
	}
	ap = x
bl:
	c0 = m.G1
	bv = 0
	if base.B2i32(c0 == bv)|base.B2i32(bt == bv) != 0 {
		goto bm
	}
bn:
	c2 = m.G1
	if c2 == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	by = 1
	dd = m.G1
	if dd == by {
		e = l
		f = n
		g = c
		h = r
		i = J
		j = q
		k = by
		goto a
	}
	U = aq
	goto E
bg:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	x = cQ
	goto bh
bp:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bw
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + bx
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ap
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + bx
	aq = 0
	goto c
bi:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	bt = cX
	goto bj
bk:
	if x&1 != 0 {
		goto bq
	}
	if x == 0 {
		goto d
	}
	if x&2 != 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if bu&31 != 10 {
		goto d
	}
	aq = base.B2i32(bu&8192 == 0)
	goto c
bq:
	aq = int32(uint32(x) >> 31)
	goto c
d:
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = cZ
	goto bl
bm:
	bw = 0
	m.StepsLeft = b - 1
	Fn3962(m, ap, 16829442, bw)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto bp
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if U != 0 {
		b5 = l
		aJ = n
		aK = r
		aL = U
		aM = q
		goto aq
	}
	bz = base.B2i32(r&1 == 0)
	if r&1 == 0 {
		V = r
		as = bz
		goto I
	}
	bH = r
	C = bz
	D = r >> 1
	goto L
H:
	dg = *(*int32)(unsafe.Add(a, _consts[84]))
	aw = l
	aa = n
	u = ar
	o = dg
	v = 0
	goto h
J:
	di = m.G1
	if di == 2 {
		goto br
	}
	W = V
bs:
	dp = m.G1
	dq = m.G1
	if dq == 2 {
		goto bt
	}
	bB = 0
bu:
	if base.B2i32(dp == 0)|base.B2i32(bB == 0) != 0 {
		goto bv
	}
	bD = W
bw:
	dz = m.G1
	if dz == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dK = m.G1
	if dK == 1 {
		e = l
		f = n
		g = c
		h = V
		i = as
		j = q
		k = 2
		goto a
	}
	bG = bF
	goto K
br:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	W = do
	goto bs
by:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bC
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + bE
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = W
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + bE
	bF = 0
	goto i
bt:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bB = dw
	goto bu
bv:
	bC = 0
	m.StepsLeft = b - 1
	dx = Fn5895(m, W, bC)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto by
	}
	bD = dx
	goto bw
bx:
	bF = bD
	goto i
M:
	bI = 0
	dM = base.B2i32(l != 2)
	if l != 2 {
		aw = dM
		aa = n
		u = C
		o = D
		v = bI
		goto h
	}
	dN = *(*int32)(unsafe.Add(a, uint32(n+4)))
	t = dN
	K = bI
	goto N
O:
	dP = m.G1
	if dP == 2 {
		goto bz
	}
	y = t
bA:
	dW = m.G1
	if dW == 2 {
		goto bB
	}
	bJ = 0
bC:
	d3 = m.G1
	if d3 == 0 {
		goto bD
	}
	at = y
bE:
	d5 = m.G1
	bL = 0
	if base.B2i32(d5 == bL)|base.B2i32(bJ == bL) != 0 {
		goto bF
	}
bG:
	d7 = m.G1
	if d7 == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ei = m.G1
	if ei == 1 {
		e = t
		f = n
		g = c
		h = K
		i = C
		j = D
		k = 3
		goto a
	}
	X = au
	goto P
bz:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	y = dV
	goto bA
bI:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bM
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + bN
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = at
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + bN
	au = 0
	goto e
bB:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bJ = d2
	goto bC
bD:
	if y&1 != 0 {
		goto bJ
	}
	if y == 0 {
		goto f
	}
	if y&2 != 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if bK&31 != 10 {
		goto f
	}
	au = base.B2i32(bK&8192 == 0)
	goto e
bJ:
	au = int32(uint32(y) >> 31)
	goto e
f:
	d4 = *(*int32)(unsafe.Add(a, _consts[0]))
	at = d4
	goto bE
bF:
	bM = 0
	m.StepsLeft = b - 1
	Fn3962(m, at, 16829442, bM)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto bI
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if X != 0 {
		b6 = t
		aN = X
		aO = K
		aP = C
		aQ = D
		goto aw
	}
	Y = base.B2i32(t&1 == 0)
	goto R
S:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 4) != 0 {
		goto bK
	}
	bT = t
bL:
	av = bT
	goto T
bK:
	em = m.G1
	if em == 2 {
		goto bM
	}
	Z = t
bN:
	et = m.G1
	eu = m.G1
	if eu == 2 {
		goto bO
	}
	bO = 0
bP:
	if base.B2i32(et == 0)|base.B2i32(bO == 0) != 0 {
		goto bQ
	}
	bQ = Z
bR:
	eD = m.G1
	if eD == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eO = m.G1
	if eO == 1 {
		e = t
		f = Y
		g = c
		h = K
		i = C
		j = D
		k = 4
		goto a
	}
	bT = bS
	goto bL
bM:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	Z = es
	goto bN
bT:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bP
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bR = 4
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + bR
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = Z
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + bR
	bS = 0
	goto j
bO:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bO = eA
	goto bP
bQ:
	bP = 0
	m.StepsLeft = b - 1
	eB = Fn5895(m, Z, bP)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bT
	}
	bQ = eB
	goto bR
bS:
	bS = bQ
	goto j
U:
	bU = K
	goto V
W:
	if o == 0 {
		goto bU
	}
	if v&6 != 0 {
		s = v
		goto k
	}
	if v&72 != 0 {
		goto bV
	}
	eR = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(o) < uint32(eR) {
		goto bW
	}
	bV = 4
bX:
	s = v | bV
k:
	ax = 6
	w = s & ax
	eS = base.B2i32(w == ax)
	if w == ax {
		b7 = eS
		aR = w
		aS = s
		aT = u
		aU = o
		goto aC
	}
	bW = s & 1
	if bW != 0 {
		b8 = bW
		aV = w
		aW = c
		aX = s
		aY = d
		aZ = u
		a0 = o
		goto aI
	}
	ab = s & 72
	if base.B2i32(ab != 0)&base.B2i32(w != 4) != 0 {
		b9 = ab
		a1 = w
		a2 = c
		a3 = s
		a4 = d
		a5 = u
		a6 = o
		goto aO
	}
	eT = base.B2i32(ab == 72)
	if ab == 72 {
		ca = eT
		a7 = w
		a8 = c
		a9 = s
		ba = d
		bb = u
		bc = o
		goto aU
	}
	bX = w
	ay = s
bY:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	eU = base.B2i32(bY&31 != 12)
	if bY&31 != 12 {
		bd = eU
		be = bX
		am = c
		bf = ay
		bg = d
		bh = u
		bi = o
		goto a0
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	b0 = bZ & -2
	az = b0
	ac = bZ
	z = ay
	E = b0
	goto X
bU:
	bX = aa
	ay = 0
	goto bY
bV:
	s = v | 4
	goto k
bW:
	bV = 2
	goto bX
Y:
	ad = az
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 17962992 {
		b1 = ad
		goto ad
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if aA != 0 {
		ad = aA
		goto bZ
	}
	aB = aA
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3988(m, E, 17962992)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		e = aB
		f = ac
		g = c
		h = z
		i = E
		j = o
		k = 5
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	b2 = c + 20
	if ac&1 == 0 {
		goto b0
	}
	p = b2
b1:
	F = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if F&512 != 0 {
		cb = p
		bj = F
		bk = c
		bl = z
		bm = d
		bn = E
		bo = o
		goto a4
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if e1 != 0 {
		cc = p
		cd = F
		ce = c
		cf = z
		cg = d
		ch = E
		ci = o
		goto ba
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if aC == 0 {
		goto g
	}
	if F&2 != 0 {
		goto b2
	}
	b3 = F
b3:
	if b3&4 == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	e3 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	e4 = *(*int32)(unsafe.Add(a, uint32(b4-8)))
	if e3 != e4 {
		goto b4
	}
	m.StepsLeft = b - 1
	Fn9834(m, b4-24)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(p+8))) = 8589934592
	ae = p
	aD = F
	aE = aC
	goto af
b0:
	e0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	p = e0
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn9834(m, aC)
	a = m.M
	b = m.StepsLeft
	e2 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	b3 = e2
	goto b3
b4:
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	goto g
ag:
	m.StepsLeft = b - 1
	Fn5286(m, c, ae, 0, o, z, 2)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		e = ae
		f = aD
		g = c
		h = z
		i = aE
		j = o
		k = 6
		goto a
	}
	goto ah
ai:
	m.StepsLeft = b
	return c
aj:
	m.StepsLeft = b - 1
	Fn4072(m, c)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		e = L
		f = N
		g = c
		h = O
		i = P
		j = Q
		k = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn8570(m, af, 0, 2)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		e = af
		f = aF
		g = c
		h = aG
		i = aH
		j = aI
		k = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	ff = *(*int32)(unsafe.Add(a, _consts[19]))
	ag = ff
	goto as
at:
	m.StepsLeft = b - 1
	Fn3962(m, ag, 16984132, 0)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		e = ag
		f = aJ
		g = c
		h = aK
		i = aL
		j = aM
		k = 9
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	fk = *(*int32)(unsafe.Add(a, _consts[19]))
	ah = fk
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3962(m, ah, 16984056, 0)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		e = ah
		f = aN
		g = c
		h = aO
		i = aP
		j = aQ
		k = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	fp = *(*int32)(unsafe.Add(a, _consts[19]))
	ai = fp
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3962(m, ai, 16984989, 0)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		e = ai
		f = aR
		g = c
		h = aS
		i = aT
		j = aU
		k = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	fu = *(*int32)(unsafe.Add(a, _consts[19]))
	aj = fu
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3962(m, aj, 16982532, 0)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		e = aj
		f = aV
		g = aW
		h = aX
		i = aZ
		j = a0
		k = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	fz = *(*int32)(unsafe.Add(a, _consts[19]))
	ak = fz
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3962(m, ak, 16984918, 0)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		e = ak
		f = a1
		g = a2
		h = a3
		i = a5
		j = a6
		k = 13
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	fE = *(*int32)(unsafe.Add(a, _consts[19]))
	al = fE
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3962(m, al, 16984849, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		e = al
		f = a7
		g = a8
		h = a9
		i = bb
		j = bc
		k = 14
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.StepsLeft = b - 1
	Fn3989(m, am, 16829635)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		e = bd
		f = be
		g = am
		h = bf
		i = bh
		j = bi
		k = 15
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	fM = *(*int32)(unsafe.Add(a, _consts[86]))
	an = fM
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn3962(m, an, 16983512, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		e = an
		f = bj
		g = bk
		h = bl
		i = bn
		j = bo
		k = 16
		goto a
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	fR = *(*int32)(unsafe.Add(a, _consts[87]))
	bp = fR
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn3962(m, bp, 16983283, 0)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		e = bp
		f = cd
		g = ce
		h = cf
		i = ch
		j = ci
		k = 17
		goto a
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bU, bV, bW, bX, bY, f, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, c, j, ad, k, X, C, a4, a5, ae, a6 int32
	var af, a7, Y, O, P, ce, cf, cg, ch, ci, cj, ck, h, cl, cm, a8 int32
	var a9, cn, ag, ah, F, i, co, ba, bb, cp, cq, cr, at, cs, ct, cu int32
	var au, ai, av, cv, cw, bc, cx, d, cy, aw, cz, bd, be, bf, ax, ay int32
	var cA, cB, az, bg, cC, cD, bh, aj, aA, G, I, aB, cE, cF, cG, e int32
	var cH, cI, bi, bj, bk, aC, cJ, bl, J, aD, aE, cK, bm, cL, cM, cN int32
	var cO, cP, aF, cQ, cR, cS, aG, aH, aI, cT, cU, cV, cW, cX, cY, cZ int32
	var bn, c0, ak, c1, bo, c2, c3, bp, c4, c5, c6, c7, c8, c9, da, aJ int32
	var db, dc, dd, bq, de, l, df, br, aK, dg, bs, dh, di, dj, dk, dl int32
	var aL, dm, dn, do, al, aM, bt, dp, dq, dr, ds, dt, du, dv, bu, dw int32
	var dx, aN, dy, bv, bw, dz, dA, bx, dB, dC, dD, dE, dF, dG, dH, aO int32
	var dI, dJ, dK, by, dL, am, dM, bz, dN, dO, an, ao, dP, dQ, dR, K int32
	var dS, dT, dU, bA, dV, T, bB, dW, bC, dX, aP, dY, dZ, ap, L, N int32
	var d0, d1, d2, Q, d3, d4, bD, d5, d6, aQ, d7, aR, bE, aS, aT, bF int32
	var aU, bG, d8, aV, bH, aW, R, U, V, d9, ea, eb, D, ec, aX, aY int32
	var ed, aZ, bI, ee, bJ, bK, ef, eg, a0, eh, ei, Z, bL, aa, ab, ej int32
	var bM, ek, a1, el, a2, S, a3, em, en, eo, ep, eq, er, es, et, aq int32
	var eu, ev, ew, ex, ey, ez, eA, eB, bN, bO, eC, eD, bP, eE, eF, eG int32
	var eH, eI, eJ, bQ, eK, eL, eM, eN, eO, bR, eP, H, eQ, eR, eS, W int32
	var ac, eT, eU, eV, ar, as, eW, eX, eY, eZ, e0, e1, e2, e3, e4, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, A, B, e5, e6 int32
	var e7, e8, e9, fa, g, fb, fc, fd int32
	var bS, bT int64
	_ = e2
	E = 0
	bU = m.G1
	if bU == 2 {
		goto j
	}
	c = l0
	j = l1
	ad = l2
	k = l3
	X = l4
	C = l5
	a4 = E
	a5 = E
	ae = E
	a6 = E
	af = E
	a7 = E
	Y = E
	O = E
	P = E
k:
	ce = m.G1
	if ce == 2 {
		goto l
	}
	h = E
m:
	cl = m.G1
	if cl == 0 {
		goto n
	}
	ag = a4
	ah = a5
	F = a6
	i = a7
o:
	co = m.G1
	ba = 0
	if base.B2i32(co == ba)|base.B2i32(h == ba) != 0 {
		goto p
	}
q:
	cq = m.G1
	if cq == 0 {
		goto r
	}
	at = ad
s:
	cs = m.G1
	if cs == 0 {
		goto t
	}
	ai = at
	av = ah
u:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	d = X
w:
	cy = m.G1
	if cy == 0 {
		goto x
	}
	aj = ai
	aA = ag
	G = av
	I = ae
	aB = af
y:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	e = aj
A:
	cH = m.G1
	if cH == 0 {
		goto B
	}
	J = aA
	aD = aB
	aE = Y
C:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	l = aD
E:
	df = m.G1
	if df == 0 {
		goto F
	}
	aK = aE
G:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
	am = O
I:
	dM = m.G1
	if dM == 0 {
		goto J
	}
	an = aK
	ao = P
K:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	K = am
M:
	dS = m.G1
	if dS == 0 {
		goto N
	}
	ap = I
	L = an
	N = ao
O:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 6) != 0 {
		goto P
	}
	Q = ap
Q:
	d3 = m.G1
	if d3 == 0 {
		goto R
	}
	aW = j
	R = k
	U = J
	V = G
S:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 7) != 0 {
		goto T
	}
	D = aW
U:
	ec = m.G1
	if ec == 0 {
		goto V
	}
	Z = e
	bL = d
	aa = C
	ab = i
W:
	ej = m.G1
	if ej == 0 {
		goto X
	}
	S = Z
	a3 = bL
Y:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(h == 8) != 0 {
		goto Z
	}
	H = a3
aa:
	eQ = m.G1
	if eQ == 0 {
		goto ab
	}
ac:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(h == 9) != 0 {
		goto ad
	}
ae:
	W = S
	ac = H
b:
	eT = m.G1
	if eT == 0 {
		goto af
	}
	ar = c
	as = ac
ag:
	eW = m.G1
	if eW == 0 {
		goto ah
	}
ai:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(h == 10) != 0 {
		goto aj
	}
c:
	e0 = m.G1
	if e0 == 0 {
		goto ak
	}
al:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(h == 11) != 0 {
		goto am
	}
d:
	e4 = m.G1
	if e4 == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
j:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 60
	bY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bZ
	j = cd
	ad = b0
	k = b1
	X = b2
	C = b3
	a4 = b4
	a5 = b5
	ae = b6
	a6 = b7
	af = b8
	a7 = b9
	Y = ca
	O = cc
	P = cb
	goto k
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = B
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = z
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 60
	m.StepsLeft = b
	return
l:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	h = ck
	goto m
n:
	cm = m.G0
	a8 = cm - 32
	m.G0 = a8
	a9 = j + 12
	cn = *(*int32)(unsafe.Add(a, uint32(a9)))
	ag = a9
	ah = 0
	F = a8
	i = cn
	goto o
p:
	bb = 0
	m.StepsLeft = b - 1
	Fn5527(m, c, j, ad, k, X, bb)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		n = c
		o = j
		p = ad
		q = k
		r = X
		s = C
		t = ag
		u = ah
		v = ae
		w = af
		x = i
		y = Y
		z = O
		A = P
		B = bb
		goto a
	}
	goto q
r:
	cr = *(*int32)(unsafe.Add(a, uint32(k+4)))
	at = base.B2i32(cr == 0)
	goto s
t:
	if at != 0 {
		goto d
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ct&16 != 0 {
		goto ap
	}
	au = ah
aq:
	ai = au + 44
	av = au
	goto u
ap:
	cu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	au = cu
	goto aq
v:
	m.StepsLeft = b - 1
	cw = Fn5387(m, ai, 36)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cx = m.G1
	if cx == bc {
		n = c
		o = j
		p = ai
		q = k
		r = X
		s = C
		t = ag
		u = av
		v = ae
		w = af
		x = i
		y = Y
		z = O
		A = P
		B = bc
		goto a
	}
	d = cw
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	aw = c + 8
	cz = *(*int32)(unsafe.Add(a, uint32(aw)))
	bd = cz + 68
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf
	bS = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = bS
	ax = 16
	*(*int64)(unsafe.Add(a, uint32(d+ax))) = bS
	*(*int32)(unsafe.Add(a, uint32(d+12))) = be
	ay = d + 32
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cB = cA & 192
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(cB)
	az = 0
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cC = base.B2i32(bg&ax == az)
	if bg&ax == az {
		goto ar
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	bh = cD
as:
	aj = bh + 44
	aA = cC
	G = ay
	I = aw
	aB = bf
	goto y
ar:
	bh = az
	goto as
z:
	m.StepsLeft = b - 1
	cF = Fn5387(m, aj, 36)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		n = c
		o = j
		p = aj
		q = k
		r = d
		s = C
		t = aA
		u = G
		v = I
		w = aB
		x = i
		y = Y
		z = O
		A = P
		B = 2
		goto a
	}
	e = cF
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	bi = cI + 68
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk
	bT = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bT
	*(*int64)(unsafe.Add(a, uint32(e+16))) = bT
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bj
	aC = e + 32
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bl = cJ & 192
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bl)
	J = aC
	aD = bl
	aE = bk
	goto C
D:
	bm = 0
	cL = m.G1
	if cL == 2 {
		goto at
	}
	aG = 4
	aH = bm
	aI = 16
au:
	cT = m.G1
	if cT == 2 {
		goto av
	}
	bn = bm
aw:
	c0 = m.G1
	if c0 == 0 {
		goto ax
	}
	ak = aG
ay:
	c1 = m.G1
	bo = 0
	if base.B2i32(c1 == bo)|base.B2i32(bn == bo) != 0 {
		goto az
	}
	bp = ak
aA:
	c4 = m.G1
	if c4 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	de = m.G1
	if de == 1 {
		n = c
		o = j
		p = e
		q = k
		r = d
		s = C
		t = J
		u = G
		v = I
		w = aD
		x = i
		y = aE
		z = O
		A = P
		B = 3
		goto a
	}
	l = bq
	goto E
at:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 12
	cP = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	cR = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aG = cQ
	aH = cR
	aI = cS
	goto au
aC:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ak
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aI
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	bq = 0
	goto e
av:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bn = cZ
	goto aw
ax:
	ak = aG<<12 | 0 | 26
	goto ay
az:
	m.StepsLeft = b - 1
	c2 = Fn4432(m, aH, ak, aI)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aC
	}
	bp = c2
	goto aA
aB:
	bq = bp
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
	br = l + 8
	*(*int32)(unsafe.Add(a, uint32(br))) = 3099
	aK = br
	goto G
H:
	bs = 0
	dh = m.G1
	if dh == 2 {
		goto aD
	}
	al = 16985793
	aM = 17
	bt = bs
aE:
	dp = m.G1
	if dp == 2 {
		goto aF
	}
	bu = bs
aG:
	dw = m.G1
	if dw == 0 {
		goto aH
	}
	aN = bt
aI:
	dy = m.G1
	bv = 0
	if base.B2i32(dy == bv)|base.B2i32(bu == bv) != 0 {
		goto aJ
	}
	bx = al
aK:
	dB = m.G1
	if dB == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dL = m.G1
	if dL == 1 {
		n = c
		o = j
		p = e
		q = k
		r = d
		s = C
		t = J
		u = G
		v = I
		w = l
		x = i
		y = aK
		z = O
		A = P
		B = 4
		goto a
	}
	am = by
	goto I
aD:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(aL)))
	dn = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	do = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	al = dm
	aM = dn
	bt = do
	goto aE
aM:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bw
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = al
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	by = 0
	goto f
aF:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bu = dv
	goto aG
aH:
	dx = *(*int32)(unsafe.Add(a, _consts[8]))
	aN = dx
	goto aI
aJ:
	bw = 0
	m.StepsLeft = b - 1
	dz = Fn7521(m, aN, al, aM, bw)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto aM
	}
	bx = dz
	goto aK
aL:
	by = bx
	goto f
J:
	bz = c + 4
	dN = *(*int32)(unsafe.Add(a, uint32(bz)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+32)))
	an = bz
	ao = dO
	goto K
L:
	m.StepsLeft = b - 1
	dQ = Fn7605(m, am, ao)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		n = c
		o = j
		p = e
		q = k
		r = d
		s = C
		t = J
		u = G
		v = I
		w = l
		x = i
		y = an
		z = am
		A = ao
		B = 5
		goto a
	}
	K = dQ
	goto M
N:
	dT = *(*int32)(unsafe.Add(a, uint32(an)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT+28)))
	bA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bA+84))))
	if dV&64 != 0 {
		aP = 2
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if T == 0 {
		goto h
	}
	if T&3 != 0 {
		goto h
	}
	if bB&31 == 5 {
		aP = T
		goto g
	}
h:
	if bB&8192 != 0 {
		goto aN
	}
	dW = *(*int32)(unsafe.Add(a, uint32(T+20)))
	bC = dW
aO:
	dX = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	aP = dX
g:
	dY = *(*int32)(unsafe.Add(a, uint32(I)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+100)))
	ap = dZ
	L = dU
	N = aP
	goto O
aN:
	bC = T + 12
	goto aO
P:
	m.StepsLeft = b - 1
	d1 = Fn5634(m, l, K, L, N, 0, c, 4, ap)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		n = c
		o = j
		p = e
		q = k
		r = d
		s = C
		t = J
		u = G
		v = ap
		w = l
		x = i
		y = L
		z = K
		A = N
		B = 6
		goto a
	}
	Q = d1
	goto Q
R:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bD = 249
	d5 = d4&bD | 2
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(d5)
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aQ = 4
	d7 = d6&bD | aQ
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(d7)
	aR = 8
	*(*int32)(unsafe.Add(a, uint32(d+aR))) = i
	bE = i + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(d+aQ))) = aS
	*(*int32)(unsafe.Add(a, uint32(aS+aR))) = d
	*(*int32)(unsafe.Add(a, uint32(bE))) = d
	aT = j + 12
	bF = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = e
	if bF == i {
		goto aP
	}
	aU = bF
aQ:
	*(*int32)(unsafe.Add(a, uint32(e+aR))) = aU
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = e
	if C != 0 {
		goto d
	}
	bG = k + 4
	d8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(F+16))) = d8 | aV
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e | aV
	bH = d | aV
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(F))) = 3
	aW = bH
	R = bG
	U = aS
	V = aT
	goto S
aP:
	aU = d
	goto aQ
T:
	m.StepsLeft = b - 1
	ea = Fn3034(m, 5, F)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		n = c
		o = aW
		p = e
		q = R
		r = d
		s = C
		t = U
		u = V
		v = Q
		w = l
		x = i
		y = L
		z = K
		A = N
		B = 7
		goto a
	}
	D = ea
	goto U
V:
	aX = 28
	aY = d + aX
	ed = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ed + aZ
	bI = d + 32
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	bJ = ee | 8
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(bJ)
	bK = e + aX
	ef = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ef + aZ
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	a0 = eg + aX
	eh = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = eh + aZ
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Z = ei & 16
	bL = a0
	aa = bJ
	ab = aY
	goto W
X:
	if Z == 0 {
		goto aR
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	el = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	if el != 2 {
		W = Z
		ac = a1
		goto b
	}
	a2 = a1
aS:
	S = a2 + 4
	a3 = a2
	goto Y
aR:
	bM = 0
	ek = *(*int32)(unsafe.Add(a, 4))
	if ek == 2 {
		a2 = bM
		goto aS
	}
	W = Z
	ac = bM
	goto b
Z:
	en = m.G1
	if en == 2 {
		goto aT
	}
	aq = 3
aU:
	eu = m.G1
	ev = m.G1
	if ev == 2 {
		goto aV
	}
	bN = 0
aW:
	if base.B2i32(eu == 0)|base.B2i32(bN == 0) != 0 {
		goto aX
	}
	bP = aq
aY:
	eE = m.G1
	if eE == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eP = m.G1
	if eP == 1 {
		n = c
		o = D
		p = S
		q = R
		r = a3
		s = aa
		t = U
		u = V
		v = Q
		w = l
		x = ab
		y = L
		z = K
		A = N
		B = 8
		goto a
	}
	H = bR
	goto aa
aT:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aq = et
	goto aU
a0:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bO
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bQ = 4
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + bQ
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aq
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + bQ
	bR = 0
	goto i
aV:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bN = eB
	goto aW
aX:
	bO = 0
	m.StepsLeft = b - 1
	eC = Fn3032(m, bO, aq)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto a0
	}
	bP = eC
	goto aY
aZ:
	bR = bP
	goto i
ab:
	*(*int32)(unsafe.Add(a, uint32(S))) = H
	if H == 0 {
		W = S
		ac = H
		goto b
	}
	if H&3 != 0 {
		W = S
		ac = H
		goto b
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4436(m, c, H)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		n = c
		o = D
		p = S
		q = R
		r = H
		s = aa
		t = U
		u = V
		v = Q
		w = l
		x = ab
		y = L
		z = K
		A = N
		B = 9
		goto a
	}
	goto ae
af:
	eU = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+4)))
	ar = base.B2i32(D == 0)
	as = eV
	goto ag
ah:
	if ar != 0 {
		goto c
	}
	if D&3 != 0 {
		goto c
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if eX&8 != 0 {
		goto c
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn8400(m, D)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		n = ar
		o = D
		p = W
		q = R
		r = as
		s = aa
		t = U
		u = V
		v = Q
		w = l
		x = ab
		y = L
		z = K
		A = N
		B = 10
		goto a
	}
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 0
	goto al
am:
	m.StepsLeft = b - 1
	e2 = Fn3046(m, as, D)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		n = ar
		o = D
		p = W
		q = R
		r = as
		s = aa
		t = U
		u = V
		v = Q
		w = l
		x = ab
		y = L
		z = K
		A = N
		B = 11
		goto a
	}
	goto d
an:
	m.G0 = F + 32
	goto ao
}
func Fn5557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, dI, dJ, dK, dL, dM, i, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, d, e, C, b8, b9, ca, ai, T, cb, G, H, dY, dZ, d0 int32
	var d1, d2, d3, d4, j, d5, cc, cd, ce, cf, A, U, I, cg, ch, d6 int32
	var N, aj, d7, bb, d8, ci, cj, ak, bc, bd, al, ck, cl, cm, d9, cn int32
	var co, be, cp, cq, cr, cs, ct, cu, bf, bg, bh, bi, bj, bk, bl, ea int32
	var am, V, W, X, f, an, Y, eb, ec, Z, ed, cv, bm, ee, ef, eg int32
	var eh, ei, ao, ej, ek, el, em, ap, O, cw, cx, en, eo, ep, eq, er int32
	var es, et, bn, eu, ev, cy, aq, ar, ew, cz, ex, ey, D, ez, cA, cB int32
	var eA, eB, cC, bo, bp, eC, eD, cD, eE, eF, eG, eH, cE, cF, cG, cH int32
	var eI, eJ, eK, eL, eM, eN, as, eO, eP, eQ, cI, eR, bq, eS, br, bs int32
	var eT, at, eU, eV, eW, eX, eY, au, eZ, e0, e1, e2, g, cJ, bt, aa int32
	var e3, e4, e5, e6, e7, e8, e9, av, fa, aw, fb, fc, cK, ax, ay, fd int32
	var cL, fe, ff, B, fg, az, fh, fi, cM, aA, aB, fj, fk, cN, fl, cO int32
	var fm, fn, cP, cQ, cR, cS, cT, fo, cU, cV, cW, cX, fp, fq, bu, fr int32
	var fs, ft, bv, bw, bx, by, bz, fu, fv, fw, fx, fy, fz, aC, fA, fB int32
	var fC, cY, cZ, fD, c0, c1, c, fE, aD, fF, c2, l, c3, c4, ab, c5 int32
	var E, n, fG, ac, aE, c6, J, aF, ad, bA, bB, c7, c8, c9, bC, bD int32
	var bE, da, db, dc, dd, de, bF, df, dg, fH, dh, di, bG, P, bH, ae int32
	var Q, dj, F, R, aG, aH, dk, dl, dm, bI, bJ, aI, dn, do, dp, dq int32
	var dr, ds, bK, dt, fI, du, dv, dw, bL, bM, bN, bO, bP, bQ, aJ, K int32
	var L, S, fJ, fK, fL, af, fM, fN, fO, ag, fP, fQ, fR, fS, aK, dx int32
	var dy, dz, aL, dA, aM, aN, aO, aP, aQ, fT, bR, fU, dB, aR, aS, fV int32
	var aT, fW, dC, fX, bS, bT, fY, fZ, ah, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, aU, f8, f9, ga, gb, gc, gd, ge, gf, dD, gg, gh, gi, gj, gk int32
	var gl, gm, dE, gn, gp, gq, gr, gs, dF, gt, dG, dH, gu, bU, aV, aW int32
	var aX, aY, aZ, a0, a1, gv, gw, a2, gx, gy, gz, bV, a3, a4, a5, a6 int32
	var a7, a8, a9, gA, gB, ba, gC, gD, gE, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, gF, gG, b7, gH, gI, gJ, o, p, q, r, s, t int32
	var u, v, w, x, y, z, gK, gL, gM, gN, gO, gP, k, gQ, gR, gS int32
	_, _ = eD, fQ
	h = 0
	dI = m.G1
	if dI == 2 {
		goto q
	}
	d = l0
	e = l1
	C = l2
	b8 = h
	b9 = h
	ca = h
	ai = h
	T = h
	cb = h
	G = h
	H = h
r:
	dY = m.G1
	if dY == 2 {
		goto s
	}
	j = h
t:
	d5 = m.G1
	if d5 == 0 {
		goto u
	}
	A = b8
	U = b9
	I = ca
	cg = h
	ch = h
v:
	d6 = m.G1
	if d6 == 0 {
		goto w
	}
	am = C
	V = A
	W = U
	X = I
	f = ai
	an = T
	Y = cb
x:
	eb = m.G1
	if eb == 0 {
		goto y
	}
	Z = am
z:
	ed = m.G1
	cv = 0
	if base.B2i32(ed == cv)|base.B2i32(j == cv) != 0 {
		goto A
	}
	bq = an
B:
	eS = m.G1
	if eS == 0 {
		c1 = Z
		c = bq
		goto C
	}
	br = Z
	bs = bq
D:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	c0 = bs
F:
	c1 = br
	c = c0
C:
	fE = m.G1
	if fE != 0 {
		goto G
	}
	aD = base.B2i32(f <= 0)
H:
	fF = m.G1
	if fF == 0 {
		goto I
	}
	c2 = G
	l = H
J:
	c3 = aD
	c4 = V
	ab = W
	c5 = X
	E = Y
	n = c2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = m.G1
	if fG == 0 {
		goto L
	}
	bQ = c3
	aJ = c4
	K = ab
	L = c5
	S = E
M:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(j == 2) != 0 {
		goto N
	}
	af = bQ
O:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(j == 3) != 0 {
		goto P
	}
	ag = aJ
Q:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(j == 4) != 0 {
		goto R
	}
S:
	fS = m.G1
	if fS == 0 {
		goto T
	}
	dy = af
	dz = n
U:
	aL = dy
	dA = ag
	aM = K
	aN = L
	aO = S
	aP = dz
	aQ = l
V:
	fT = m.G1
	if fT == 0 {
		goto W
	}
	aR = d
	aS = dA
X:
	fV = m.G1
	if fV == 0 {
		goto Y
	}
	aT = aR
Z:
	fW = m.G1
	if fW == 0 {
		goto aa
	}
	bT = aT
ab:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(j == 5) != 0 {
		goto ac
	}
ad:
	ah = bT
b:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(j == 6) != 0 {
		goto ae
	}
	dG = ah
af:
	dH = dG
ag:
	gu = m.G1
	if gu == 0 {
		goto ah
	}
	bU = dH
	aV = aL
	aW = aS
	aX = aM
	aY = aN
	aZ = aO
	a0 = aP
	a1 = aQ
d:
	gv = m.G1
	if gv == 0 {
		goto ai
	}
	a2 = bU
aj:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(j == 7) != 0 {
		goto ak
	}
al:
	gz = m.G1
	if gz == 0 {
		goto am
	}
	bV = a2
	a3 = aV
	a4 = aW
	a5 = aX
	a6 = aY
	a7 = aZ
	a8 = a0
	a9 = a1
e:
	gA = m.G1
	if gA == 0 {
		goto an
	}
	ba = bV
ao:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(j == 8) != 0 {
		goto ap
	}
aq:
	gE = m.G1
	if gE == 0 {
		goto ar
	}
	bW = ba
	bX = e
	bY = a3
	bZ = a4
	b0 = a5
	b1 = a6
	b2 = f
	b3 = c
	b4 = a7
	b5 = a8
	b6 = a9
f:
	gF = m.G1
	if gF == 0 {
		goto as
	}
	b7 = bW
at:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(j == 9) != 0 {
		goto au
	}
av:
	gJ = m.G1
	if gJ == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 44
	dM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(i)+40))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = dN
	e = dX
	C = dO
	b8 = dP
	b9 = dQ
	ca = dR
	ai = dS
	T = dT
	cb = dU
	G = dV
	H = dW
	goto r
a:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = z
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = y
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 44
	m.StepsLeft = b
	return 0
s:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	j = d4
	goto t
u:
	cc = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = cd + C
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	A = cf
	U = cf & 1
	I = cc
	cg = cd
	ch = ce
	goto v
w:
	if U == 0 {
		goto ax
	}
	bb = C + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if uint32(d8) < uint32(bb) {
		bW = d
		bX = e
		bY = C
		bZ = A
		b0 = U
		b1 = I
		b2 = ai
		b3 = T
		b4 = bb
		b5 = G
		b6 = H
		goto f
	}
	bg = A
	bh = U
	bi = I
	bj = int32(uint32(A) >> 1)
	bk = T
	bl = bb
g:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	am = base.B2i32(ea&64 == 0)
	V = bg
	W = bh
	X = bi
	f = bj
	an = bk
	Y = bl
	goto x
ay:
	ci = N - 1
	cj = 3
	ak = ci & cj
	bc = base.B2i32(uint32(cj) <= uint32(N-2))
	if bc == 0 {
		goto az
	}
	bd = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = bd + 4
	if ci&-4 != al {
		bd = al
		goto aA
	}
	ck = *(*int32)(unsafe.Add(a, uint32(al+ch-3)))
	cl = 16711935
	cm = base.I32_rotr(ck&cl, int32(8)) | base.I32_rotr(ck, int32(24))&cl
	d9 = base.B2i32(ak == 0)
	if ak == 0 {
		bg = al
		bh = d9
		bi = ak
		bj = cm
		bk = bc
		bl = aj
		goto g
	}
	cn = cm
	co = bd + 5
aB:
	be = cg + (co + C)
	cp = ak
	cq = cn
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cs = cr | cq<<8
	ct = 1
	cu = be + ct
	bf = cp - ct
	if bf != 0 {
		be = cu
		cp = bf
		cq = cs
		goto aC
	}
	bg = cu
	bh = cr
	bi = bf
	bj = cs
	bk = bc
	bl = aj
	goto g
ax:
	if A != 0 {
		goto aD
	}
	N = 9
aE:
	aj = N + C
	d7 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if uint32(aj) <= uint32(d7) {
		goto ay
	}
	bW = d
	bX = e
	bY = C
	bZ = A
	b0 = N
	b1 = I
	b2 = ai
	b3 = T
	b4 = aj
	b5 = G
	b6 = H
	goto f
aD:
	N = base.I32_ctz(A) + 1
	goto aE
az:
	cn = int32(uint32(A) >> (uint(N) % 32))
	co = 1
	goto aB
y:
	if am != 0 {
		br = am
		bs = an
		goto D
	}
	ec = *(*int32)(unsafe.Add(a, _consts[88]))
	Z = ec
	goto z
A:
	bm = 0
	ee = m.G1
	if ee == 2 {
		goto aF
	}
	ap = Z
	O = f
	cw = bm
	cx = bm
aG:
	en = m.G1
	if en == 2 {
		goto aH
	}
	bn = bm
aI:
	eu = m.G1
	if eu == 0 {
		goto aJ
	}
	aq = cw
	ar = cx
aK:
	ew = m.G1
	cz = 0
	if base.B2i32(ew == cz)|base.B2i32(bn == cz) != 0 {
		goto aL
	}
	D = ap
aM:
	ez = m.G1
	if ez == 0 {
		goto aN
	}
	cB = aq
aO:
	eA = m.G1
	if eA == 0 {
		goto aP
	}
	bo = cB
	bp = ar
aQ:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(bn == 1) != 0 {
		goto aR
	}
aS:
	eF = m.G1
	if eF == 0 {
		goto aT
	}
h:
	eH = m.G1
	if eH == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eR = m.G1
	if eR == 1 {
		o = d
		p = e
		q = Z
		r = V
		s = W
		t = X
		u = f
		v = an
		w = Y
		x = G
		y = H
		z = 0
		goto a
	}
	bq = cI
	goto B
aF:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ao)))
	ek = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	el = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	em = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = ej
	O = em
	cw = ek
	cx = el
	goto aG
j:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cH
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cE
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = cG
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	cI = 0
	goto i
aH:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bn = et
	goto aI
aJ:
	ev = base.B2i32(uint32(O) < 5)
	if uint32(O) < 5 {
		goto aV
	}
	cy = 40
aW:
	aq = cy
	ar = ev
	goto aK
aV:
	cy = O<<3 + 20
	goto aW
aL:
	m.StepsLeft = b - 1
	ex = Fn4432(m, ap, 8, aq)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		cE = ap
		cF = aq
		cG = ar
		cH = 0
		goto j
	}
	D = ex
	goto aM
aN:
	cA = D + 12
	*(*int64)(unsafe.Add(a, uint32(cA))) = 2
	cB = cA
	goto aO
aP:
	if ar != 0 {
		goto h
	}
	eB = *(*int32)(unsafe.Add(a, uint32(D)))
	if eB&16777216 != 0 {
		goto aX
	}
	cC = 17962144
aY:
	bo = cC
	bp = D + 16
	goto aQ
aX:
	cC = 17962032
	goto aY
aR:
	m.StepsLeft = b - 1
	eD = Fn7419(m, bp, bo, O)
	a = m.M
	b = m.StepsLeft
	cD = 1
	eE = m.G1
	if eE == cD {
		cE = D
		cF = bo
		cG = bp
		cH = cD
		goto j
	}
	goto aS
aT:
	eG = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = eG | 32768
	goto h
aU:
	cI = D
	goto i
E:
	at = 0
	eU = m.G1
	if eU == 2 {
		goto aZ
	}
	g = f
	cJ = at
	bt = at
	aa = at
a0:
	e3 = m.G1
	if e3 == 2 {
		goto a1
	}
	av = at
a2:
	fa = m.G1
	if fa != 0 {
		goto a3
	}
	aw = base.B2i32(g < 0)
a4:
	fb = m.G1
	if fb == 0 {
		goto a5
	}
	ax = aw
	ay = bt
a6:
	fd = m.G1
	cL = 0
	if base.B2i32(fd == cL)|base.B2i32(av == cL) != 0 {
		goto a7
	}
	B = ax
a8:
	fg = m.G1
	if fg == 0 {
		goto a9
	}
	az = ay
ba:
	fh = m.G1
	if fh == 0 {
		goto bb
	}
	aA = az
	aB = aa
bc:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(av == 1) != 0 {
		goto bd
	}
	cO = g
be:
	fm = m.G1
	if fm == 0 {
		goto bf
	}
	cQ = cO
bg:
	cR = cQ
	cS = aA
	cT = aB
bh:
	fo = m.G1
	if fo == 0 {
		goto bi
	}
	cU = cR
	cV = B
	cW = cS
	cX = cT
bj:
	fp = m.G1
	if fp == 0 {
		goto bk
	}
	bu = cU
bl:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(av == 2) != 0 {
		goto bm
	}
bn:
	ft = m.G1
	if ft == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cZ = 1
	fD = m.G1
	if fD == cZ {
		o = d
		p = e
		q = br
		r = V
		s = W
		t = X
		u = f
		v = bs
		w = Y
		x = G
		y = H
		z = cZ
		goto a
	}
	c0 = cY
	goto F
aZ:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 16
	eY = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(au)))
	e0 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	g = eZ
	cJ = e2
	bt = e0
	aa = e1
	goto a0
c:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = bz
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bv
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = by
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	cY = 0
	goto k
a1:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	av = e9
	goto a2
a3:
	aw = cJ
	goto a4
a5:
	if aw != 0 {
		cU = g
		cV = aw
		cW = bt
		cX = aa
		goto bj
	}
	fc = *(*int32)(unsafe.Add(a, _consts[88]))
	if 4 < uint32(g) {
		goto l
	}
	if uint32(g) <= 2 {
		goto l
	}
	cK = g<<3 + 20
bp:
	ax = fc
	ay = cK
	goto a6
l:
	cK = 40
	goto bp
a7:
	m.StepsLeft = b - 1
	fe = Fn4432(m, ax, 8, ay)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		bv = g
		bw = ax
		bx = ay
		by = aa
		bz = 0
		goto c
	}
	B = fe
	goto a8
a9:
	*(*int64)(unsafe.Add(a, uint32(B+12))) = 2
	az = base.B2i32(uint32(g) < 5)
	goto ba
bb:
	if az != 0 {
		cR = g
		cS = az
		cT = aa
		goto bh
	}
	fi = *(*int32)(unsafe.Add(a, uint32(B)))
	if fi&16777216 != 0 {
		goto bq
	}
	cM = 17962144
br:
	aA = B + 16
	aB = cM
	goto bc
bq:
	cM = 17962032
	goto br
bd:
	m.StepsLeft = b - 1
	fk = Fn7419(m, aA, aB, g)
	a = m.M
	b = m.StepsLeft
	cN = 1
	fl = m.G1
	if fl == cN {
		bv = g
		bw = B
		bx = aA
		by = aB
		bz = cN
		goto c
	}
	cO = fk
	goto be
bf:
	fn = *(*int32)(unsafe.Add(a, uint32(B)))
	cP = fn | 32768
	*(*int32)(unsafe.Add(a, uint32(B))) = cP
	cQ = cP
	goto bg
bi:
	cY = B
	goto k
bk:
	fq = *(*int32)(unsafe.Add(a, _consts[19]))
	bu = fq
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn3962(m, bu, 16964819, 0)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		bv = bu
		bw = cV
		bx = cW
		by = cX
		bz = 2
		goto c
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aD = c1
	goto H
I:
	if aD != 0 {
		aL = aD
		dA = V
		aM = W
		aN = X
		aO = Y
		aP = G
		aQ = H
		goto V
	}
	c2 = 0
	l = d - -64
	goto J
L:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	c6 = aE + E
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if J&1 == 0 {
		goto bs
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	c7 = E + 1
	if uint32(bB) < uint32(c7) {
		bV = d
		a3 = bB
		a4 = J
		a5 = ab
		a6 = ac
		a7 = E
		a8 = n
		a9 = l
		goto e
	}
	P = bB
	bH = ab
	ae = int32(uint32(J) >> 1)
	Q = c7
m:
	dj = Q + aE
	F = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if F&1 == 0 {
		goto bt
	}
	aH = Q + 1
	dk = base.B2i32(uint32(P) < uint32(aH))
	if uint32(P) < uint32(aH) {
		bU = d
		aV = dk
		aW = F
		aX = bH
		aY = ae
		aZ = aH
		a0 = n
		a1 = l
		goto d
	}
	bM = dk
	bN = F
	bO = int32(uint32(F) >> 1)
	bP = aH
n:
	bQ = bM
	aJ = bN
	K = bO
	L = ae
	S = bP
	goto M
bu:
	c8 = ad - 1
	c9 = 3
	bC = c8 & c9
	if uint32(ad-2) < uint32(c9) {
		goto bv
	}
	bD = 0
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = bD + 4
	if c8&-4 != bE {
		bD = bE
		goto bw
	}
	da = *(*int32)(unsafe.Add(a, uint32(bE+c6-3)))
	db = 16711935
	dc = base.I32_rotr(da&db, int32(8)) | base.I32_rotr(da, int32(24))&db
	if bC == 0 {
		P = aF
		bH = bC
		ae = dc
		Q = bA
		goto m
	}
	dd = dc
	de = bD + 5
bx:
	bF = aE + (de + E)
	df = bC
	dg = dd
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	dh = fH | dg<<8
	di = 1
	bG = df - di
	if bG != 0 {
		bF = bF + di
		df = bG
		dg = dh
		goto by
	}
	P = aF
	bH = bG
	ae = dh
	Q = bA
	goto m
bs:
	aF = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if J != 0 {
		goto bz
	}
	ad = 9
bA:
	bA = E + ad
	if uint32(bA) <= uint32(aF) {
		goto bu
	}
	bV = d
	a3 = aF
	a4 = J
	a5 = ab
	a6 = ac
	a7 = E
	a8 = n
	a9 = l
	goto e
bz:
	ad = base.I32_ctz(J) + 1
	goto bA
bv:
	dd = int32(uint32(J) >> (uint(ad) % 32))
	de = 1
	goto bx
bB:
	dl = R - 1
	dm = 3
	bI = dl & dm
	if uint32(R-2) < uint32(dm) {
		goto bC
	}
	bJ = 0
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = bJ + 4
	if dl&-4 != aI {
		bJ = aI
		goto bD
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aI+dj-3)))
	do = 16711935
	dp = base.I32_rotr(dn&do, int32(8)) | base.I32_rotr(dn, int32(24))&do
	if bI == 0 {
		bM = bI
		bN = aI
		bO = dp
		bP = aG
		goto n
	}
	dq = dp
	dr = bJ + 5
bE:
	ds = bI
	bK = aE + (dr + Q)
	dt = dq
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	du = fI | dt<<8
	dv = 1
	dw = bK + dv
	bL = ds - dv
	if bL != 0 {
		ds = bL
		bK = dw
		dt = du
		goto bF
	}
	bM = bL
	bN = dw
	bO = du
	bP = aG
	goto n
bt:
	if F != 0 {
		goto bG
	}
	R = 9
bH:
	aG = Q + R
	if uint32(aG) <= uint32(P) {
		goto bB
	}
	bU = d
	aV = P
	aW = F
	aX = R
	aY = ae
	aZ = aG
	a0 = n
	a1 = l
	goto d
bG:
	R = base.I32_ctz(F) + 1
	goto bH
bC:
	dq = int32(uint32(F) >> (uint(R) % 32))
	dr = 1
	goto bE
N:
	m.StepsLeft = b - 1
	fK = Fn5404(m, d, L)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		o = d
		p = e
		q = bQ
		r = aJ
		s = K
		t = L
		u = f
		v = c
		w = S
		x = n
		y = l
		z = 2
		goto a
	}
	af = fK
	goto O
P:
	m.StepsLeft = b - 1
	fN = Fn5404(m, d, K)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		o = d
		p = e
		q = af
		r = aJ
		s = K
		t = L
		u = f
		v = c
		w = S
		x = n
		y = l
		z = 3
		goto a
	}
	ag = fN
	goto Q
R:
	m.StepsLeft = b - 1
	fQ = Fn4744(m, c, af, ag)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		o = d
		p = e
		q = af
		r = ag
		s = K
		t = L
		u = f
		v = c
		w = S
		x = n
		y = l
		z = 4
		goto a
	}
	goto S
T:
	aK = n + 1
	dx = base.B2i32(aK != f)
	if aK != f {
		c3 = dx
		c4 = ag
		ab = K
		c5 = L
		E = S
		n = aK
		goto K
	}
	dy = dx
	dz = aK
	goto U
W:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if bR < 0 {
		goto bI
	}
	dB = bR
bJ:
	aR = base.B2i32(dB&64 == 0)
	aS = bR
	goto X
bI:
	if c == 0 {
		goto o
	}
	if c&3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
o:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dB = fU
	goto bJ
Y:
	if aR != 0 {
		dH = aR
		goto ag
	}
	aT = base.B2i32(c == 0)
	goto Z
aa:
	if aT != 0 {
		ah = aT
		goto b
	}
	dC = c & 3
	if dC != 0 {
		ah = dC
		goto b
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bS = fX & 8
	if bS != 0 {
		ah = bS
		goto b
	}
	bT = bS
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn8400(m, c)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		o = bT
		p = e
		q = aL
		r = aS
		s = aM
		t = aN
		u = f
		v = c
		w = aO
		x = aP
		y = aQ
		z = 5
		goto a
	}
	goto ad
ae:
	f1 = m.G1
	if f1 == 2 {
		goto bK
	}
	aU = c
bL:
	f8 = m.G1
	f9 = m.G1
	if f9 == 2 {
		goto bM
	}
	dD = 0
bN:
	if base.B2i32(f8 == 0)|base.B2i32(dD == 0) != 0 {
		goto bO
	}
bP:
	gh = m.G1
	if gh == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gt = m.G1
	if gt == 1 {
		o = ah
		p = e
		q = aL
		r = aS
		s = aM
		t = aN
		u = f
		v = c
		w = aO
		x = aP
		y = aQ
		z = 6
		goto a
	}
	dG = dF
	goto af
bK:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	aU = f7
	goto bL
bR:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	dE = 4
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + dE
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = aU
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + dE
	dF = 0
	goto p
bM:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	dD = gf
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn6599(m, aU)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bR
	}
	goto bP
bQ:
	dF = aU
	goto p
ah:
	m.StepsLeft = b
	return c
ai:
	gw = *(*int32)(unsafe.Add(a, _consts[89]))
	a2 = gw
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3962(m, a2, 16888684, 0)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		o = a2
		p = e
		q = aV
		r = aW
		s = aX
		t = aY
		u = f
		v = c
		w = aZ
		x = a0
		y = a1
		z = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	gB = *(*int32)(unsafe.Add(a, _consts[89]))
	ba = gB
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3962(m, ba, 16888684, 0)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		o = ba
		p = e
		q = a3
		r = a4
		s = a5
		t = a6
		u = f
		v = c
		w = a7
		x = a8
		y = a9
		z = 8
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	gG = *(*int32)(unsafe.Add(a, _consts[89]))
	b7 = gG
	goto at
au:
	m.StepsLeft = b - 1
	Fn3962(m, b7, 16888684, 0)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		o = b7
		p = bX
		q = bY
		r = bZ
		s = b0
		t = b1
		u = b2
		v = b3
		w = b4
		x = b5
		y = b6
		z = 9
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, gN, gO, gP, gQ, gR, E, gS, gT, gU, gV, gW, gX, gY, gZ, ak int32
	var x, dO, dP, al, am, an, p, g0, g1, g2, g3, g4, g5, g6, d, g7 int32
	var g8, dQ, g9, ao, c, ha, dR, hb, dS, hc, hd, b2, he, A, hf, aP int32
	var hg, b3, dT, hh, dU, b4, dV, hi, dW, dX, aQ, b5, aR, ap, hj, b6 int32
	var hk, hl, hm, hn, ho, dY, hp, hq, T, dZ, hr, hs, ht, hu, hv, hw int32
	var hx, b7, hy, d0, aS, d1, hz, aT, hA, d2, hB, hC, b8, hD, aq, d3 int32
	var hE, hF, b9, hG, hH, d4, hI, d5, hJ, d6, d7, d8, hK, hL, hM, hN int32
	var hO, hP, d9, hQ, hR, hS, ca, ea, hT, cb, hU, cc, eb, ec, aU, cd int32
	var ce, cf, cg, hV, ed, hW, hX, ar, o, K, ch, ci, hY, cj, hZ, ee int32
	var ck, cl, h0, ef, h1, cm, cn, co, cp, s, B, L, h2, cq, h3, h4 int32
	var h5, h6, h7, cr, h8, h9, ia, C, eg, eh, ib, ic, id, ie, ig, ih int32
	var ii, as, ij, ik, ei, aV, U, il, im, in, at, io, ej, ip, ek, iq int32
	var ir, cs, is, au, it, el, iu, em, iv, ct, iw, aW, ix, iy, iz, en int32
	var iA, iB, eo, aX, ep, iC, iD, iE, eq, iF, aY, aZ, a0, iG, iH, iI int32
	var iJ, iK, iL, cu, iM, iN, iO, er, iP, cv, iQ, cw, iR, a1, av, iS int32
	var iT, iU, cx, iV, a2, iW, iX, iY, iZ, a3, i0, i1, i2, y, i3, es int32
	var i4, a4, n, i5, aw, i6, i7, i8, i9, ja, V, jb, jc, jd, je, jf int32
	var jg, a5, a6, cy, cz, cA, cB, jh, ji, jj, jk, jl, jm, jn, cC, jo int32
	var et, jp, jq, a7, jr, js, eu, cD, ev, ew, ex, F, ax, a8, cE, ey int32
	var ez, jt, eA, ju, jv, jw, eB, cF, jx, eC, eD, eE, eF, eG, eH, eI int32
	var jy, jz, jA, jB, jC, jD, W, jE, jF, jG, eJ, jH, a9, jI, jJ, jK int32
	var jL, X, jM, Y, jN, jO, jP, jQ, jR, ay, jS, jT, jU, jV, jW, D int32
	var cG, cH, az, eK, jX, jY, jZ, j0, j1, j2, j3, cI, j4, Z, j5, j6 int32
	var eL, eM, eN, ba, bb, j7, cJ, eO, j8, eP, j9, ka, kb, eQ, kc, eR int32
	var eS, eT, bc, bd, kd, eU, ke, kf, eV, eW, eX, kg, kh, ki, kj, kk int32
	var kl, aA, km, kn, ko, eY, kp, eZ, kq, kr, be, ks, cK, kt, ku, kv int32
	var kw, kx, bf, ky, kz, kA, kB, bg, aB, e0, cL, kC, kD, kE, kF, kG int32
	var kH, kI, cM, kJ, kK, e1, q, kL, e2, kM, kN, cN, kO, e3, cO, e4 int32
	var kP, kQ, e5, cP, bh, kR, kS, e6, kT, e7, kU, e8, e9, fa, fb, kV int32
	var kW, kX, kY, kZ, k0, bi, k1, k2, k3, fc, k4, r, k5, fd, k6, aC int32
	var N, k7, k8, G, k9, bj, la, lb, lc, ld, le, bk, lf, lg, lh, li int32
	var t, fe, aa, ff, lj, lk, ll, lm, ln, lo, lp, cQ, lq, ab, O, lr int32
	var ls, fg, fh, cR, aD, aE, lt, bl, cS, cT, lu, fi, lv, lw, fj, lx int32
	var fk, cU, ly, fl, fm, cV, bm, cW, cX, lz, aF, bn, bo, bp, lA, fn int32
	var lB, lC, fo, fp, fq, fr, fs, lD, lE, lF, lG, lH, lI, bq, lJ, lK int32
	var lL, ft, lM, cY, lN, br, lO, bs, lP, lQ, fu, bt, aG, lR, lS, lT int32
	var bu, lU, lV, lW, fv, aH, aI, aJ, lX, bv, lY, lZ, l3, l4, l5, bw int32
	var l6, l7, l8, l9, u, fw, ac, fx, ma, mb, mc, md, me, mf, mg, cZ int32
	var mh, ad, P, mi, mj, fy, fz, c0, aK, aL, mk, bx, c1, c2, ml, fA int32
	var mm, mn, fB, mo, fC, c3, mp, fD, fE, c4, by, c5, c6, mq, aM, bz int32
	var bA, bB, mr, fF, ms, mt, fG, fH, fI, fJ, fK, mu, mv, mw, mx, my int32
	var mz, bC, mA, mB, mC, fL, mD, z, mE, fM, fN, fO, mF, fP, ae, af int32
	var ag, mG, bD, mH, mI, mJ, mK, mL, bE, mM, mN, mO, mP, bF, c7, fQ int32
	var c8, mQ, mR, mS, mT, mU, mV, mW, c9, mX, mY, fR, bG, mZ, fS, m0 int32
	var m1, bH, m2, da, m3, db, m4, m5, dc, dd, de, m6, m7, fT, m8, m9 int32
	var na, fU, fV, fW, fX, nb, nc, nd, ne, nf, ng, bI, nh, ni, nj, fY int32
	var nk, fZ, nl, f0, f1, df, nm, f2, nn, no, np, nq, nr, dg, ns, nt int32
	var nu, bJ, Q, f3, nv, nw, nx, ny, nz, nA, nB, bK, nC, nD, dh, v int32
	var nE, f4, di, nF, f5, nG, nH, bL, nI, nJ, nK, bM, nL, nM, f6, nN int32
	var dj, nO, bN, dk, nP, nQ, nR, f7, nS, dl, dm, dn, nT, nU, nV, nW int32
	var nX, nY, do, nZ, n0, n1, f8, n2, R, n3, n4, H, n5, f9, ga, n6 int32
	var n7, n8, n9, oa, bO, ob, oc, od, oe, bP, bQ, bR, dp, of, og, oh int32
	var oi, oj, ok, ol, dq, om, gb, on, oo, dr, gc, op, ds, oq, or, gd int32
	var os, ge, ot, gf, gg, gh, ou, ov, ow, ox, oy, oz, bS, oA, oB, oC int32
	var gi, oD, ah, oE, ai, oF, gj, dt, oG, oH, bT, oI, du, oJ, oK, oL int32
	var oM, oN, dv, oO, oP, oQ, I, gk, dw, oR, oS, oT, oU, oV, oW, oX int32
	var aN, oY, oZ, bU, o0, gl, o1, o2, w, o3, gm, o4, o5, gn, aO, o6 int32
	var o7, gp, o8, o9, bV, pa, pb, pc, pd, pe, pf, pg, ph, bW, bX, bY int32
	var bZ, pi, pj, pk, pl, pm, pn, dx, po, pp, pq, gq, pr, dy, ps, pt int32
	var b0, pu, pv, pw, px, py, dz, pz, pA, pB, aj, gr, gs, pC, pD, pE int32
	var pF, pG, pH, pI, gt, pJ, pK, pL, gu, pM, dA, dB, gv, pN, pO, dC int32
	var pP, gw, gx, pQ, pR, pS, pT, pU, pV, pW, pX, pY, dD, pZ, p0, p1 int32
	var p2, p3, dE, gy, gz, gA, gB, gC, gD, p4, b1, dF, dG, dH, dI, dJ int32
	var dK, p5, gE, p6, p7, gF, gG, dL, gH, dM, gI, gJ, p8, p9, qa, qb int32
	var qc, qd, qe, qf, qg, dN, qh, qi, qj, qk, ql, qm, qn, qo, gK, qp int32
	var qq, qr, qs, qt, qu, qv, gL, qw, qx, qy, qz, qA, qB, qC, e, f int32
	var g, h, i, j, k, l, qD, qE, qF, qG, qH, qI, J, qJ, qK, qL int32
	var gM int64
	_, _, _ = m7, pf, pQ
	S = 0
	gN = m.G1
	if gN == 2 {
		goto M
	}
	ak = l0
	x = l1
	dO = l2
	dP = S
	al = S
	am = S
	an = S
	p = S
N:
	g0 = m.G1
	if g0 == 2 {
		goto O
	}
	d = S
P:
	g7 = m.G1
	if g7 == 0 {
		goto Q
	}
	ao = dO
	c = dP
R:
	ha = m.G1
	if ao != 0 {
		goto S
	}
	dR = 1
T:
	if dR != 0 {
		goto U
	}
	A = ak
V:
	hf = m.G1
	if hf != 0 {
		goto W
	}
	aP = base.B2i32(A <= 0)
X:
	hg = m.G1
	if hg == 0 {
		goto Y
	}
	aQ = aP
	b5 = al
	aR = am
	ap = an
Z:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(d == 1) != 0 {
		goto aa
	}
	cb = b5
ab:
	hU = m.G1
	if hU == 0 {
		goto ac
	}
	eb = A
	ec = aQ
ad:
	aU = eb
	cd = ec
	ce = cb
	cf = aR
	cg = ap
ae:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(d == 2) != 0 {
		goto af
	}
ag:
	hX = m.G1
	if hX == 0 {
		goto ah
	}
	ar = aU
	o = cd
	K = ce
	ch = cf
	ci = cg
m:
	hY = m.G1
	if hY == 0 {
		goto ai
	}
	cp = ar
	s = K
	B = ch
	L = ci
aj:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(d == 3) != 0 {
		goto ak
	}
	cv = cp
al:
	iQ = m.G1
	if iQ == 0 {
		goto am
	}
	a1 = cv
	av = x
an:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(d == 4) != 0 {
		goto ao
	}
	cx = a1
ap:
	iV = m.G1
	if iV == 0 {
		goto aq
	}
	a2 = cx
ar:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(d == 5) != 0 {
		goto as
	}
at:
	iY = m.G1
	if iY == 0 {
		goto au
	}
	a3 = a2
av:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(d == 6) != 0 {
		goto aw
	}
	y = av
ax:
	i3 = m.G1
	if i3 == 0 {
		goto ay
	}
	a4 = a3
	n = L
az:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(d == 7) != 0 {
		goto aA
	}
	a9 = a4
aB:
	jI = m.G1
	if jI == 0 {
		goto aC
	}
aD:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(d == 8) != 0 {
		goto aE
	}
	X = a9
aF:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(d == 9) != 0 {
		goto aG
	}
	eZ = o
aH:
	kq = m.G1
	if kq == 0 {
		goto aI
	}
	be = eZ
aJ:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(d == 10) != 0 {
		goto aK
	}
	r = X
aL:
	k5 = m.G1
	if k5 == 0 {
		goto aM
	}
	aC = be
	N = B
aN:
	k7 = m.G1
	if k7 == 0 {
		goto aO
	}
	G = p
aP:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(d == 11) != 0 {
		goto aQ
	}
	cY = aC
aR:
	lN = m.G1
	if lN == 0 {
		goto aS
	}
	bt = cY
	aG = s
aT:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(d == 12) != 0 {
		goto aU
	}
	bu = bt
aV:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(d == 13) != 0 {
		goto aW
	}
	fv = bu
aX:
	aH = fv
	aI = aG
	aJ = G
e:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(d == 14) != 0 {
		goto aY
	}
	z = aH
aZ:
	mE = m.G1
	if mE == 0 {
		goto a0
	}
	ae = aI
	af = N
	ag = aJ
a1:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
	fZ = y
a3:
	nl = m.G1
	if nl == 0 {
		goto a4
	}
	df = fZ
a5:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(d == 16) != 0 {
		goto a6
	}
	R = ae
a7:
	n3 = m.G1
	if n3 == 0 {
		goto a8
	}
	H = df
a9:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(d == 17) != 0 {
		goto ba
	}
	ah = af
bb:
	oE = m.G1
	if oE != 0 {
		goto bc
	}
	ai = c + 12
bd:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(d == 18) != 0 {
		goto be
	}
	bT = r
bf:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(d == 19) != 0 {
		goto bg
	}
	dy = bT
bh:
	ps = m.G1
	if ps == 0 {
		goto bi
	}
bj:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(d == 20) != 0 {
		goto bk
	}
bl:
	p3 = m.G1
	if p3 == 0 {
		goto bm
	}
bn:
	dE = dy
	gy = H
	gz = z
	gA = R
	gB = ah
	gC = n
	gD = ai
bo:
	p4 = m.G1
	if p4 == 0 {
		goto bp
	}
	b1 = dE
	dF = gy
	dG = gz
	dH = gA
	dI = gB
	dJ = gC
	dK = gD
bq:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(d == 21) != 0 {
		goto br
	}
bs:
	p7 = m.G1
	if p7 == 0 {
		goto bt
	}
	gF = b1
	gG = dF
	dL = dG
	gH = dH
	dM = dI
	gI = dJ
	gJ = dK
bu:
	p8 = m.G1
	if p8 == 0 {
		goto bv
	}
bw:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(d == 22) != 0 {
		goto bx
	}
by:
	qC = m.G1
	if qC == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 32
	gR = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(E)))
	gT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gW = *(*int32)(unsafe.Add(a, uint32(E)+20))
	gX = *(*int32)(unsafe.Add(a, uint32(E)+24))
	gY = *(*int32)(unsafe.Add(a, uint32(E)+28))
	gZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ak = gS
	x = gZ
	dO = gT
	dP = gU
	al = gV
	am = gW
	an = gX
	p = gY
	goto N
a:
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = l
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 4
	qI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = k
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 32
	m.StepsLeft = b
	return 0
O:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	d = g6
	goto P
Q:
	g8 = m.G0
	dQ = g8 - 32
	m.G0 = dQ
	g9 = *(*int32)(unsafe.Add(a, _consts[90]))
	ao = base.B2i32(g9 != 1)
	c = dQ
	goto R
S:
	dR = ha
	goto T
U:
	hb = m.G1
	dS = 0
	if base.B2i32(hb == dS)|base.B2i32(d == dS) != 0 {
		goto bA
	}
	b2 = ak
bB:
	he = m.G1
	if he == 0 {
		dE = b2
		gy = x
		gz = ao
		gA = al
		gB = am
		gC = an
		gD = p
		goto bo
	}
	A = b2
	goto V
bA:
	m.StepsLeft = b - 1
	hc = Fn5676(m, ak, x, c)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		e = ak
		f = x
		g = ao
		h = al
		i = am
		j = an
		k = p
		l = 0
		goto a
	}
	b2 = hc
	goto bB
W:
	aP = ao
	goto X
Y:
	if aP != 0 {
		aU = A
		cd = aP
		ce = al
		cf = am
		cg = an
		goto ae
	}
	b3 = 2
	dT = *(*int32)(unsafe.Add(a, uint32(A<<(uint(b3)%32)+x-4)))
	hh = m.G0
	dU = 16
	b4 = hh - dU
	m.G0 = b4
	dV = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = dV
	hi = *(*int32)(unsafe.Add(a, uint32(dV+8)))
	m.StepsLeft = b - 1
	dW = Fn8556(m, hi)
	a = m.M
	b = m.StepsLeft
	m.G0 = b4 + dU
	dX = base.B2i32(dW == 0)
	if dW == 0 {
		ar = A
		o = A
		K = b3
		ch = dX
		ci = dT
		goto m
	}
	aQ = A
	b5 = b3
	aR = dX
	ap = dT
	goto Z
aa:
	b6 = 0
	hk = m.G1
	if hk == 2 {
		goto bC
	}
	T = ap
	dZ = b6
bD:
	hr = m.G1
	if hr == 2 {
		goto bE
	}
	b7 = b6
bF:
	hy = m.G1
	if hy == 0 {
		goto bG
	}
	aS = dZ
	d1 = b6
bH:
	hz = m.G1
	if hz == 0 {
		goto bI
	}
	aT = aS
bJ:
	hA = m.G1
	d2 = 0
	if base.B2i32(hA == d2)|base.B2i32(b7 == d2) != 0 {
		goto bK
	}
	b8 = T
bL:
	hD = m.G1
	if hD == 0 {
		goto bM
	}
	aq = b8
	d3 = aT
bN:
	hE = m.G1
	if hE == 0 {
		goto bO
	}
	b9 = d3
bP:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(b7 == 1) != 0 {
		goto bQ
	}
	d5 = aq
bR:
	hJ = m.G1
	if hJ == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ea = 1
	hT = m.G1
	if hT == ea {
		e = A
		f = x
		g = aQ
		h = b5
		i = aR
		j = ap
		k = p
		l = ea
		goto a
	}
	cb = ca
	goto ab
bC:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 8
	ho = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(dY)))
	hq = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	T = hp
	dZ = hq
	goto bD
n:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = d8
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = d6
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = d7
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 8
	ca = 0
	goto f
bE:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	b7 = hx
	goto bF
bG:
	d0 = *(*int32)(unsafe.Add(a, uint32(T)))
	aS = d0
	d1 = d0 & 32768
	goto bH
bI:
	if d1 != 0 {
		aq = T
		d3 = aS
		goto bN
	}
	aT = int32(uint32(aS)>>16) & 15
	goto bJ
bK:
	m.StepsLeft = b - 1
	hB = Fn4714(m, T, aT)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		d6 = T
		d7 = aT
		d8 = 0
		goto n
	}
	b8 = hB
	goto bL
bM:
	ca = b8
	goto f
bO:
	hF = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	b9 = hF
	goto bP
bQ:
	m.StepsLeft = b - 1
	hH = Fn4714(m, aq, b9)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	hI = m.G1
	if hI == d4 {
		d6 = aq
		d7 = b9
		d8 = d4
		goto n
	}
	d5 = hH
	goto bR
bS:
	ca = d5
	goto f
ac:
	cc = aQ - 1
	if cc != 0 {
		ar = A
		o = cc
		K = cb
		ch = aR
		ci = ap
		goto m
	}
	eb = 0
	ec = cc
	goto ad
af:
	ed = 1
	m.StepsLeft = b - 1
	Fn8570(m, aU, ed, -1)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == ed {
		e = aU
		f = x
		g = cd
		h = ce
		i = cf
		j = cg
		k = p
		l = 2
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cj
	hZ = base.B2i32(uint32(o) <= 1)
	if uint32(o) <= 1 {
		cm = ar
		cn = K
		co = hZ
		goto o
	}
	ee = 2
	if K == ee {
		goto bT
	}
	ck = 1
bU:
	cl = base.B2i32(uint32(ck) < uint32(o))
	if uint32(ck) < uint32(o) {
		b1 = ar
		dF = x
		dG = o
		dH = K
		dI = cl
		dJ = cj
		dK = p
		goto bq
	}
	h0 = base.B2i32(o != 2)
	if o != 2 {
		cm = h0
		cn = K
		co = cl
		goto o
	}
	ef = x + 4
	h1 = *(*int32)(unsafe.Add(a, uint32(ef)))
	cm = ef
	cn = h1
	co = cl
o:
	cp = cm
	s = cn
	B = co
	L = cj
	goto aj
bT:
	ck = ee
	goto bU
ak:
	cq = 0
	h3 = m.G1
	if h3 == 2 {
		goto bV
	}
	C = L
	eg = cq
	eh = cq
bW:
	ib = m.G1
	if ib == 2 {
		goto bX
	}
	as = cq
bY:
	ij = m.G1
	if ij == 0 {
		goto bZ
	}
	aV = eg
	U = eh
b0:
	il = m.G1
	if il == 0 {
		goto b1
	}
	at = aV
b2:
	io = m.G1
	if at != 0 {
		goto b3
	}
	ej = 1
b4:
	if ej != 0 {
		goto b5
	}
	au = at
b6:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(as == 1) != 0 {
		goto b7
	}
	ct = C
b8:
	iw = m.G1
	if iw == 0 {
		goto b9
	}
	aW = ct
ca:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(as == 2) != 0 {
		goto cb
	}
	en = aW
cc:
	iA = m.G1
	if iA == 0 {
		goto cd
	}
	eo = en
ce:
	aX = eo
	ep = au
cf:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(as == 3) != 0 {
		goto cg
	}
	eq = aX
ch:
	iF = m.G1
	if iF == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iP = m.G1
	if iP == 1 {
		e = cp
		f = x
		g = o
		h = s
		i = B
		j = L
		k = p
		l = 3
		goto a
	}
	cv = er
	goto al
bV:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 12
	h7 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	h9 = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	C = h8
	eg = ia
	eh = h9
	goto bW
b:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = a0
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aY
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = U
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 12
	er = 0
	goto p
bX:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	as = ii
	goto bY
bZ:
	ik = m.G0
	ei = ik - 16
	m.G0 = ei
	aV = base.B2i32(C == 0)
	U = ei
	goto b0
b1:
	if aV != 0 {
		goto q
	}
	if C&3 != 0 {
		goto q
	}
	im = *(*int32)(unsafe.Add(a, uint32(C)))
	if im&31 == 5 {
		aX = C
		ep = aV
		goto cf
	}
q:
	in = *(*int32)(unsafe.Add(a, _consts[91]))
	at = in
	goto b2
b3:
	ej = io
	goto b4
b5:
	ip = m.G1
	ek = 0
	if base.B2i32(ip == ek)|base.B2i32(as == ek) != 0 {
		goto cj
	}
	cs = at
ck:
	is = m.G1
	if is == 0 {
		goto cl
	}
cm:
	au = cs
	goto b6
cj:
	m.StepsLeft = b - 1
	iq = Fn7908(m, 16856143, 7)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		aY = C
		aZ = at
		a0 = 0
		goto b
	}
	cs = iq
	goto ck
cl:
	*(*int32)(unsafe.Add(a, _consts[91])) = cs
	goto cm
b7:
	el = 0
	m.StepsLeft = b - 1
	iu = Fn8732(m, C, au, el, el, C)
	a = m.M
	b = m.StepsLeft
	em = 1
	iv = m.G1
	if iv == em {
		aY = C
		aZ = au
		a0 = em
		goto b
	}
	ct = iu
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ct
	aW = U + 12
	goto ca
cb:
	m.StepsLeft = b - 1
	iy = Fn7575(m, aW)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		aY = aW
		aZ = au
		a0 = 2
		goto b
	}
	en = iy
	goto cc
cd:
	iB = *(*int32)(unsafe.Add(a, uint32(U)+12))
	eo = iB
	goto ce
cg:
	m.StepsLeft = b - 1
	iD = Fn4252(m, aX)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		aY = aX
		aZ = ep
		a0 = 3
		goto b
	}
	eq = iD
	goto ch
ci:
	m.G0 = U + 16
	er = eq
	goto p
am:
	cw = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv
	iR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a1 = iR
	av = cw
	goto an
ao:
	m.StepsLeft = b - 1
	iT = Fn7495(m, a1)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		e = a1
		f = av
		g = o
		h = s
		i = B
		j = L
		k = p
		l = 4
		goto a
	}
	cx = iT
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cx
	a2 = c + 12
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5635(m, a2, s)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		e = a2
		f = av
		g = o
		h = s
		i = B
		j = L
		k = p
		l = 5
		goto a
	}
	goto at
au:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a3 = iZ
	goto av
aw:
	m.StepsLeft = b - 1
	i1 = Fn5038(m, a3, 16831828)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		e = a3
		f = av
		g = o
		h = s
		i = B
		j = L
		k = p
		l = 6
		goto a
	}
	y = i1
	goto ax
ay:
	es = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = es
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = i4
	n = es
	goto az
aA:
	aw = 0
	i6 = m.G1
	if i6 == 2 {
		goto cn
	}
	a5 = n
	a6 = a4
	cy = aw
	cz = aw
	cA = aw
	cB = aw
co:
	jh = m.G1
	if jh == 2 {
		goto cp
	}
	cC = aw
cq:
	jo = m.G1
	et = 0
	if base.B2i32(jo == et)|base.B2i32(cC == et) != 0 {
		goto cr
	}
	a7 = cz
cs:
	jr = m.G1
	js = m.G1
	if js != 0 {
		goto ct
	}
	eu = a5 + 8
	cD = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = 28
	ew = cD - ev
	ex = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	F = cD
	ax = ex
	a8 = ew
	cE = eu
	ey = base.B2i32(uint32(ex+ev) < uint32(ew))
cu:
	if ey != 0 {
		goto cv
	}
	ez = 1
cw:
	if ez != 0 {
		goto cx
	}
cy:
	jw = m.G1
	if jw == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jH = m.G1
	if jH == 1 {
		e = a4
		f = y
		g = o
		h = s
		i = B
		j = n
		k = p
		l = 7
		goto a
	}
	a9 = eJ
	goto aB
cn:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 24
	ja = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(V)))
	jc = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(V)+12))
	je = *(*int32)(unsafe.Add(a, uint32(V)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(V)+20))
	jg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a5 = jb
	a6 = jg
	cy = jc
	cz = jd
	cA = je
	cB = jf
	goto co
s:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = eI
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(W))) = eD
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = eG
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = eH
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 24
	eJ = 0
	goto r
cp:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	cC = jn
	goto cq
cr:
	m.StepsLeft = b - 1
	jp = Fn5619(m, a6)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		eD = a5
		eE = a6
		eF = cy
		eG = cz
		eH = cB
		eI = 0
		goto s
	}
	a7 = jp
	goto cs
ct:
	F = a5
	ax = a6
	a8 = cy
	cE = cB
	ey = cA
	goto cu
cv:
	ez = jr
	goto cw
cx:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(cC == 1) != 0 {
		goto cA
	}
cB:
	jv = m.G1
	if jv == 0 {
		goto cC
	}
	goto cy
cA:
	m.StepsLeft = b - 1
	Fn8568(m)
	a = m.M
	b = m.StepsLeft
	eA = 1
	ju = m.G1
	if ju == eA {
		eD = F
		eE = ax
		eF = a8
		eG = a7
		eH = cE
		eI = eA
		goto s
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	eB = 8
	gM = 0
	*(*int64)(unsafe.Add(a, uint32(F-eB))) = gM
	cF = 12
	jx = *(*int32)(unsafe.Add(a, uint32(F+cF)))
	eC = ax + eB
	*(*int32)(unsafe.Add(a, uint32(eC))) = 2040070179
	*(*int64)(unsafe.Add(a, uint32(ax))) = gM
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	*(*int32)(unsafe.Add(a, uint32(F-cF))) = eC
	*(*int32)(unsafe.Add(a, uint32(F-20))) = a7
	*(*int32)(unsafe.Add(a, uint32(F-24))) = ax + cF
	*(*int32)(unsafe.Add(a, uint32(cE))) = a8
	*(*int32)(unsafe.Add(a, uint32(F-16))) = jx
	eJ = a7
	goto r
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a9
	goto aD
aE:
	m.StepsLeft = b - 1
	jK = Fn7203(m)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		e = a9
		f = y
		g = o
		h = s
		i = B
		j = n
		k = p
		l = 8
		goto a
	}
	X = jK
	goto aF
aG:
	Y = 0
	jN = m.G1
	if jN == 2 {
		goto cD
	}
	D = X
	cG = Y
	cH = Y
	az = Y
	eK = Y
cE:
	jX = m.G1
	if jX == 2 {
		goto cF
	}
	cI = Y
cG:
	j4 = m.G1
	if j4 != 0 {
		goto cH
	}
	Z = base.B2i32(D == 0)
cI:
	j5 = m.G1
	if j5 == 0 {
		goto cJ
	}
	eN = Y
	ba = az
	bb = Z
cK:
	j7 = m.G1
	if j7 == 0 {
		goto cL
	}
cM:
	j8 = m.G1
	eP = 0
	if base.B2i32(j8 == eP)|base.B2i32(cI == eP) != 0 {
		goto cN
	}
cO:
	ka = m.G1
	if ka == 0 {
		goto cP
	}
cQ:
	kb = m.G1
	if kb == 0 {
		goto cR
	}
	bc = ba
	bd = bb
g:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(cI == 1) != 0 {
		goto cS
	}
cT:
	kf = m.G1
	if kf == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kp = m.G1
	if kp == 1 {
		e = X
		f = y
		g = o
		h = s
		i = B
		j = n
		k = p
		l = 9
		goto a
	}
	eZ = eY
	goto aH
cD:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 20
	jR = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(ay)))
	jT = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	D = jS
	cG = jT
	cH = jU
	az = jW
	eK = jV
	goto cE
u:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = eX
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = D
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = eW
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = eV
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 20
	eY = 0
	goto t
cF:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	cI = j3
	goto cG
cH:
	Z = eK
	goto cI
cJ:
	if Z != 0 {
		bc = az
		bd = Z
		goto g
	}
	if D&3 != 0 {
		bc = az
		bd = Z
		goto g
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if j6&31 != 12 {
		bc = az
		bd = Z
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(D+16)))
	eM = eL & -2
	eN = eM
	ba = eL
	bb = eM
	goto cK
cL:
	cJ = eN
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cJ == 18074364 {
		goto cQ
	}
	eO = *(*int32)(unsafe.Add(a, uint32(cJ+52)))
	if eO != 0 {
		cJ = eO
		goto cV
	}
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn3988(m, bb, 18074364)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		eV = ba
		eW = bb
		eX = 0
		goto u
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	eQ = D + 20
	if ba&1 != 0 {
		goto cW
	}
	kc = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = kc
cX:
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS+236))) = cG
	if cH != 0 {
		goto cY
	}
	eT = 2
cZ:
	*(*int32)(unsafe.Add(a, uint32(eS+260))) = eT
	eY = D
	goto t
cW:
	eR = eQ
	goto cX
cY:
	eT = 0
	goto cZ
cS:
	m.StepsLeft = b - 1
	Fn3989(m, D, 16828005)
	a = m.M
	b = m.StepsLeft
	eU = 1
	ke = m.G1
	if ke == eU {
		eV = bc
		eW = bd
		eX = eU
		goto u
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	kr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	be = kr
	goto aJ
aK:
	cK = 0
	kt = m.G1
	if kt == 2 {
		goto c0
	}
	bg = X
	aB = be
	e0 = cK
	cL = cK
c1:
	kC = m.G1
	if kC == 2 {
		goto c2
	}
	cM = cK
c3:
	kJ = m.G1
	if kJ == 0 {
		goto c4
	}
	q = e0
c5:
	kL = m.G1
	e2 = 0
	if base.B2i32(kL == e2)|base.B2i32(cM == e2) != 0 {
		goto c6
	}
	cN = cL
c7:
	kO = m.G1
	if kO == 0 {
		goto c8
	}
	cP = bg
	bh = aB
c9:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(cM == 1) != 0 {
		goto da
	}
	e7 = bh
db:
	kU = m.G1
	if kU == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	k4 = m.G1
	if k4 == 1 {
		e = X
		f = y
		g = be
		h = s
		i = B
		j = n
		k = p
		l = 10
		goto a
	}
	r = fc
	goto aL
c0:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 16
	kx = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(bf)))
	kz = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = ky
	aB = kB
	e0 = kz
	cL = kA
	goto c1
w:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = fb
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = e8
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = fa
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 16
	fc = 0
	goto v
c2:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	cM = kI
	goto c3
c4:
	kK = m.G0
	e1 = kK - 96
	m.G0 = e1
	q = e1
	goto c5
c6:
	m.StepsLeft = b - 1
	kM = Fn7170(m, aB)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		e8 = bg
		e9 = aB
		fa = cL
		fb = 0
		goto w
	}
	cN = kM
	goto c7
c8:
	e3 = q + 4
	cO = 0
	base.MemoryFill(m, e3, cO, int32(72))
	*(*int64)(unsafe.Add(a, uint32(q)+60)) = -9223372036854775800
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = 30
	e4 = -1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = e4
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = e4
	kP = *(*int32)(unsafe.Add(a, _consts[38]))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP+540)))
	*(*uint16)(unsafe.Add(a, uint32(q)+72)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = kQ
	*(*int32)(unsafe.Add(a, uint32(q)+92)) = cN
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = cO
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = aB
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = bg
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = e3
	e5 = q + 76
	cP = e5
	bh = e5
	goto c9
da:
	m.StepsLeft = b - 1
	kS = Fn4119(m, 3980, cP, 3981, bh)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	kT = m.G1
	if kT == e6 {
		e8 = cP
		e9 = bh
		fa = cN
		fb = e6
		goto w
	}
	e7 = kS
	goto db
dc:
	m.G0 = q + 96
	fc = e7
	goto v
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	fd = 2
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	aC = base.B2i32(k6&fd == 0)
	N = fd
	goto aN
aO:
	if aC != 0 {
		aH = aC
		aI = s
		aJ = p
		goto e
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = k8
	goto aP
aQ:
	bj = 0
	la = m.G1
	if la == 2 {
		goto dd
	}
	t = r
	fe = bj
	aa = bj
	ff = bj
de:
	lj = m.G1
	if lj == 2 {
		goto df
	}
	cQ = bj
dg:
	lq = m.G1
	if lq == 0 {
		goto dh
	}
	ab = fe
	O = ff
di:
	lr = m.G1
	if lr == 0 {
		goto dj
	}
	cR = ab
	aD = aa
	aE = O
dk:
	lt = m.G1
	if lt == 0 {
		goto dl
	}
	cT = cR
dm:
	lu = m.G1
	fi = 0
	if base.B2i32(lu == fi)|base.B2i32(cQ == fi) != 0 {
		goto dn
	}
do:
	lw = m.G1
	if lw == 0 {
		goto dp
	}
	fj = cT
dq:
	lx = m.G1
	if lx == 0 {
		goto dr
	}
	fl = t
	fm = fj
ds:
	cV = fl
	bm = fm
	cW = aD
	cX = aE
x:
	lz = m.G1
	if lz == 0 {
		goto dt
	}
	aF = cV
	bn = bm
	bo = cW
	bp = cX
h:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(cQ == 1) != 0 {
		goto du
	}
dv:
	lC = m.G1
	if lC == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lM = m.G1
	if lM == 1 {
		e = r
		f = y
		g = aC
		h = s
		i = N
		j = n
		k = G
		l = 11
		goto a
	}
	cY = ft
	goto aR
dd:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 16
	le = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(le)))
	lf = *(*int32)(unsafe.Add(a, uint32(bk)))
	lg = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	li = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	t = lf
	fe = lg
	aa = li
	ff = lh
	goto de
z:
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = fs
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 4
	lI = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = fo
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = fp
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = fq
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 16
	ft = 0
	goto y
df:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 4
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	cQ = lp
	goto dg
dh:
	ab = 0
	O = base.B2i32(t == 2)
	goto di
dj:
	if O != 0 {
		cV = t
		bm = ab
		cW = aa
		cX = O
		goto x
	}
	if t == 0 {
		aF = t
		bn = ab
		bo = aa
		bp = O
		goto h
	}
	if t&3 != 0 {
		aF = t
		bn = ab
		bo = aa
		bp = O
		goto h
	}
	ls = *(*int32)(unsafe.Add(a, uint32(t)))
	if ls&31 != 12 {
		aF = t
		bn = ab
		bo = aa
		bp = O
		goto h
	}
	fg = *(*int32)(unsafe.Add(a, uint32(t+16)))
	fh = fg & -2
	cR = fh
	aD = fg
	aE = fh
	goto dk
dl:
	bl = cR
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bl == 18074428 {
		fj = bl
		goto dq
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bl+52)))
	if cS != 0 {
		bl = cS
		goto dx
	}
	cT = cS
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn3988(m, aE, 18074428)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		fo = t
		fp = cT
		fq = aD
		fr = aE
		fs = 0
		goto z
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	fk = t + 20
	cU = aD & 1
	if cU != 0 {
		cV = cU
		bm = fk
		cW = aD
		cX = aE
		goto x
	}
	ly = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = cU
	fm = ly
	goto ds
dt:
	ft = bm
	goto y
du:
	m.StepsLeft = b - 1
	Fn3989(m, aF, 16915162)
	a = m.M
	b = m.StepsLeft
	fn = 1
	lB = m.G1
	if lB == fn {
		fo = aF
		fp = bn
		fq = bo
		fr = bp
		fs = fn
		goto z
	}
	goto dv
dw:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	br = *(*int32)(unsafe.Add(a, uint32(cY+16)))
	lO = *(*int32)(unsafe.Add(a, _consts[38]))
	bs = *(*int32)(unsafe.Add(a, uint32(lO+560)))
	if br < 0 {
		aH = br
		aI = bs
		aJ = G
		goto e
	}
	if bs&-3 == 0 {
		aH = br
		aI = bs
		aJ = G
		goto e
	}
	lP = *(*int32)(unsafe.Add(a, _consts[38]))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP+572)))
	if lQ&8 != 0 {
		goto dy
	}
	fu = br
dz:
	bt = fu
	aG = bs
	goto aT
dy:
	fu = 0
	goto dz
aU:
	m.StepsLeft = b - 1
	lS = Fn8162(m, bt)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		e = r
		f = y
		g = bt
		h = aG
		i = N
		j = n
		k = G
		l = 12
		goto a
	}
	bu = lS
	goto aV
aW:
	m.StepsLeft = b - 1
	lV = Fn4744(m, aG, G, bu)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		e = r
		f = y
		g = bu
		h = aG
		i = N
		j = n
		k = G
		l = 13
		goto a
	}
	fv = lV
	goto aX
aY:
	bv = 0
	lY = m.G1
	if lY == 2 {
		goto dA
	}
	u = r
	fw = bv
	ac = bv
	fx = bv
dB:
	ma = m.G1
	if ma == 2 {
		goto dC
	}
	cZ = bv
dD:
	mh = m.G1
	if mh == 0 {
		goto dE
	}
	ad = fw
	P = fx
dF:
	mi = m.G1
	if mi == 0 {
		goto dG
	}
	c0 = ad
	aK = ac
	aL = P
dH:
	mk = m.G1
	if mk == 0 {
		goto dI
	}
	c2 = c0
dJ:
	ml = m.G1
	fA = 0
	if base.B2i32(ml == fA)|base.B2i32(cZ == fA) != 0 {
		goto dK
	}
dL:
	mn = m.G1
	if mn == 0 {
		goto dM
	}
	fB = c2
dN:
	mo = m.G1
	if mo == 0 {
		goto dO
	}
	fD = u
	fE = fB
dP:
	c4 = fD
	by = fE
	c5 = aK
	c6 = aL
A:
	mq = m.G1
	if mq == 0 {
		goto dQ
	}
	aM = c4
	bz = by
	bA = c5
	bB = c6
i:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(cZ == 1) != 0 {
		goto dR
	}
dS:
	mt = m.G1
	if mt == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mD = m.G1
	if mD == 1 {
		e = r
		f = y
		g = aH
		h = aI
		i = N
		j = n
		k = aJ
		l = 14
		goto a
	}
	z = fL
	goto aZ
dA:
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 - 16
	l5 = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(l5)))
	l6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	l7 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	u = l6
	fw = l7
	ac = l9
	fx = l8
	goto dB
C:
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = fK
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 4
	mz = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = fG
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = fH
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = fJ
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = fI
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 16
	fL = 0
	goto B
dC:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	cZ = mg
	goto dD
dE:
	ad = 0
	P = base.B2i32(u == 2)
	goto dF
dG:
	if P != 0 {
		c4 = u
		by = ad
		c5 = ac
		c6 = P
		goto A
	}
	if u == 0 {
		aM = u
		bz = ad
		bA = ac
		bB = P
		goto i
	}
	if u&3 != 0 {
		aM = u
		bz = ad
		bA = ac
		bB = P
		goto i
	}
	mj = *(*int32)(unsafe.Add(a, uint32(u)))
	if mj&31 != 12 {
		aM = u
		bz = ad
		bA = ac
		bB = P
		goto i
	}
	fy = *(*int32)(unsafe.Add(a, uint32(u+16)))
	fz = fy & -2
	c0 = fz
	aK = fy
	aL = fz
	goto dH
dI:
	bx = c0
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx == 18074428 {
		fB = bx
		goto dN
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bx+52)))
	if c1 != 0 {
		bx = c1
		goto dU
	}
	c2 = c1
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn3988(m, aL, 18074428)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		fG = u
		fH = c2
		fI = aK
		fJ = aL
		fK = 0
		goto C
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	fC = u + 20
	c3 = aK & 1
	if c3 != 0 {
		c4 = c3
		by = fC
		c5 = aK
		c6 = aL
		goto A
	}
	mp = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = c3
	fE = mp
	goto dP
dQ:
	fL = by
	goto B
dR:
	m.StepsLeft = b - 1
	Fn3989(m, aM, 16915162)
	a = m.M
	b = m.StepsLeft
	fF = 1
	ms = m.G1
	if ms == fF {
		fG = aM
		fH = bz
		fI = bA
		fJ = bB
		fK = fF
		goto C
	}
	goto dS
dT:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	fM = z + 8
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	if fN == 0 {
		goto dV
	}
	fP = N
dW:
	ae = fM
	af = fP
	ag = fN
	goto a1
dV:
	fO = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fO
	mF = *(*int32)(unsafe.Add(a, uint32(fO+76)))
	fP = mF
	goto dW
a2:
	bD = 0
	mH = m.G1
	if mH == 2 {
		goto dX
	}
	bF = y
	c7 = bD
	fQ = bD
	c8 = bD
dY:
	mQ = m.G1
	if mQ == 2 {
		goto dZ
	}
	c9 = bD
d0:
	mX = m.G1
	if mX == 0 {
		goto d1
	}
	bG = fQ
d2:
	mZ = m.G1
	fS = 0
	if base.B2i32(mZ == fS)|base.B2i32(c9 == fS) != 0 {
		goto d3
	}
	bH = bF
d4:
	m2 = m.G1
	if m2 != 0 {
		goto d5
	}
	da = base.B2i32(bH == 0)
d6:
	m3 = m.G1
	if m3 == 0 {
		goto d7
	}
	dc = bH
	dd = da
	de = c8
d8:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(c9 == 1) != 0 {
		goto d9
	}
ea:
	m9 = m.G1
	if m9 == 0 {
		goto eb
	}
j:
	na = m.G1
	if na == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	nk = m.G1
	if nk == 1 {
		e = r
		f = y
		g = z
		h = ae
		i = af
		j = n
		k = ag
		l = 15
		goto a
	}
	fZ = fY
	goto a3
dX:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 16
	mL = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(mL)))
	mM = *(*int32)(unsafe.Add(a, uint32(bE)))
	mN = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	mO = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	mP = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bF = mM
	c7 = mP
	fQ = mN
	c8 = mO
	goto dY
E:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = fX
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = fU
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = fV
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = fW
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 16
	fY = 0
	goto D
dZ:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 4
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	c9 = mW
	goto d0
d1:
	mY = m.G0
	fR = mY - 16
	m.G0 = fR
	bG = fR
	goto d2
d3:
	m.StepsLeft = b - 1
	m0 = Fn5026(m, bF)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		fU = bF
		fV = c7
		fW = c8
		fX = 0
		goto E
	}
	bH = m0
	goto d4
d5:
	da = c7
	goto d6
d7:
	if da != 0 {
		goto j
	}
	db = bH + 16
	m4 = *(*int32)(unsafe.Add(a, uint32(db)))
	if m4 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn6502(m)
	a = m.M
	b = m.StepsLeft
	m5 = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = db
	dd = m5
	de = bG + 12
	goto d8
d9:
	m.StepsLeft = b - 1
	m7 = Fn6505(m, dd, de)
	a = m.M
	b = m.StepsLeft
	fT = 1
	m8 = m.G1
	if m8 == fT {
		fU = dc
		fV = dd
		fW = de
		fX = fT
		goto E
	}
	goto ea
eb:
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	goto j
ec:
	m.G0 = bG + 16
	fY = 2
	goto D
a4:
	f0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	f1 = base.B2i32(f0 == 0)
	if f0 == 0 {
		gF = r
		gG = f1
		dL = z
		gH = ae
		dM = af
		gI = n
		gJ = ag
		goto bu
	}
	df = f1
	goto a5
a6:
	f2 = 0
	nn = m.G1
	if nn == 2 {
		goto ed
	}
	bJ = 16939416
	Q = 6
	f3 = f2
ee:
	nv = m.G1
	if nv == 2 {
		goto ef
	}
	bK = f2
eg:
	nC = m.G1
	if nC == 0 {
		goto eh
	}
	v = f3
ei:
	nE = m.G1
	if nE == 0 {
		goto ej
	}
	di = bJ
ek:
	nF = m.G1
	f5 = 0
	if base.B2i32(nF == f5)|base.B2i32(bK == f5) != 0 {
		goto el
	}
em:
	nH = m.G1
	if nH == 0 {
		goto en
	}
	bL = di
F:
	nI = m.G1
	if nI == 0 {
		goto eo
	}
	bM = bL
ep:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(bK == 1) != 0 {
		goto eq
	}
	dj = bM
er:
	nO = m.G1
	if nO == 0 {
		goto es
	}
	bN = dj
	dk = Q
et:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(bK == 2) != 0 {
		goto eu
	}
	f7 = bN
ev:
	nS = m.G1
	if nS == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	n2 = m.G1
	if n2 == 1 {
		e = r
		f = df
		g = z
		h = ae
		i = af
		j = n
		k = ag
		l = 16
		goto a
	}
	R = f8
	goto a7
ed:
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq - 12
	nr = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(nr)))
	ns = *(*int32)(unsafe.Add(a, uint32(dg)))
	nt = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	bJ = ns
	Q = nu
	f3 = nt
	goto ee
k:
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = dn
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 4
	nY = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dl
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = v
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 12
	f8 = 0
	goto G
ef:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 4
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	bK = nB
	goto eg
eh:
	nD = m.G0
	dh = nD - 32
	m.G0 = dh
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = 1610612736
	v = dh
	goto ei
ej:
	if bJ != 0 {
		bL = bJ
		goto F
	}
	f4 = 17012021
	if Q == 0 {
		bL = f4
		goto F
	}
	di = f4
	goto ek
el:
	m.StepsLeft = b - 1
	Fn3986(m, 16908116, 755, 16820121, 16950392)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		dl = di
		dm = Q
		dn = 0
		goto k
	}
	goto em
en:
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Q
	nJ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = nJ
	nK = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+30)) = uint16(nK)
	bM = v + 4
	goto ep
eq:
	m.StepsLeft = b - 1
	nM = Fn7498(m, bM)
	a = m.M
	b = m.StepsLeft
	f6 = 1
	nN = m.G1
	if nN == f6 {
		dl = bM
		dm = Q
		dn = f6
		goto k
	}
	dj = nM
	goto er
es:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = dj
	bN = v + 4
	dk = v + 30
	goto et
eu:
	m.StepsLeft = b - 1
	nQ = Fn7482(m, 18732848, bN, dk)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		dl = bN
		dm = dk
		dn = 2
		goto k
	}
	f7 = nQ
	goto ev
ew:
	m.G0 = v + 32
	f8 = f7
	goto G
a8:
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = n4
	goto a9
ba:
	f9 = 0
	ga = 2
	n6 = m.G1
	if n6 == ga {
		goto ex
	}
	bP = H
	bQ = 1
	bR = ga
	dp = f9
ey:
	of = m.G1
	if of == 2 {
		goto ez
	}
	dq = f9
eA:
	om = m.G1
	gb = 0
	if base.B2i32(om == gb)|base.B2i32(dq == gb) != 0 {
		goto eB
	}
	dr = dp
eC:
	if bQ != 0 {
		goto eD
	}
	gc = 1
eE:
	op = m.G1
	if op != 0 {
		goto eF
	}
	ds = gc
eG:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(dq == 1) != 0 {
		goto eH
	}
	ge = bR
eI:
	ot = m.G1
	if ot == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	oD = m.G1
	if oD == 1 {
		e = r
		f = H
		g = z
		h = R
		i = af
		j = n
		k = ag
		l = 17
		goto a
	}
	ah = gi
	goto bb
ex:
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 - 16
	oa = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(oa)))
	ob = *(*int32)(unsafe.Add(a, uint32(bO)))
	oc = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	od = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	oe = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	bP = oe
	bQ = oc
	bR = ob
	dp = od
	goto ey
I:
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = gh
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 4
	oz = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = gf
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = gg
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 16
	gi = 0
	goto H
ez:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 4
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	dq = ol
	goto eA
eB:
	m.StepsLeft = b - 1
	on = Fn3539(m, bP)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		gf = bQ
		gg = dp
		gh = 0
		goto I
	}
	dr = on
	goto eC
eD:
	gc = 2
	goto eE
eF:
	ds = bQ
	goto eG
eH:
	m.StepsLeft = b - 1
	or = Fn4276(m, bR, bP, dr, ds)
	a = m.M
	b = m.StepsLeft
	gd = 1
	os = m.G1
	if os == gd {
		gf = ds
		gg = dr
		gh = gd
		goto I
	}
	ge = or
	goto eI
eJ:
	gi = ge
	goto H
bc:
	ai = ag
	goto bd
be:
	gj = 1
	dt = 0
	m.StepsLeft = b - 1
	oG = Fn5625(m, r, R, H, ah, gj, dt, dt, dt, ai, 2)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == gj {
		e = r
		f = H
		g = z
		h = R
		i = ah
		j = n
		k = ai
		l = 18
		goto a
	}
	bT = oG
	goto bf
bg:
	du = 0
	oJ = m.G1
	if oJ == 2 {
		goto eK
	}
	I = bT
	gk = du
	dw = du
eL:
	oR = m.G1
	if oR == 2 {
		goto eM
	}
	aN = du
eN:
	oY = m.G1
	if oY == 0 {
		goto eO
	}
	bU = gk
eP:
	o0 = m.G1
	gl = 0
	if base.B2i32(o0 == gl)|base.B2i32(aN == gl) != 0 {
		goto eQ
	}
	w = bU
eR:
	o3 = m.G1
	if o3 == 0 {
		goto eS
	}
	aO = dw
eT:
	o6 = m.G1
	if o6 == 0 {
		goto eU
	}
eV:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(aN == 1) != 0 {
		goto eW
	}
l:
	o9 = m.G1
	if o9 != 0 {
		goto eX
	}
	bV = base.B2i32(w == 0)
eY:
	pa = m.G1
	if pa == 0 {
		goto eZ
	}
e0:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(aN == 2) != 0 {
		goto e1
	}
c:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(aN == 3) != 0 {
		goto e2
	}
e3:
	ph = m.G1
	if ph == 0 {
		goto e4
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	pr = m.G1
	if pr == 1 {
		e = bT
		f = H
		g = z
		h = R
		i = ah
		j = n
		k = ai
		l = 19
		goto a
	}
	dy = gq
	goto bh
eK:
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM - 12
	oN = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(oN)))
	oO = *(*int32)(unsafe.Add(a, uint32(dv)))
	oP = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	oQ = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	I = oO
	gk = oQ
	dw = oP
	goto eL
d:
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = bZ
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm + 4
	pn = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = bW
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = bY
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 12
	gq = 0
	goto J
eM:
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU - 4
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	aN = oX
	goto eN
eO:
	oZ = *(*int32)(unsafe.Add(a, _consts[92]))
	bU = oZ
	goto eP
eQ:
	m.StepsLeft = b - 1
	o1 = Fn4442(m, bU, 4, 17969204)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		bW = I
		bX = bU
		bY = dw
		bZ = 0
		goto d
	}
	w = o1
	goto eR
eS:
	gm = w + 20
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if o4&1 != 0 {
		goto e5
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = o5
e6:
	*(*int32)(unsafe.Add(a, uint32(gn))) = I
	aO = base.B2i32(I == 0)
	goto eT
e5:
	gn = gm
	goto e6
eU:
	if aO != 0 {
		goto l
	}
	if I&3 != 0 {
		goto l
	}
	goto eV
eW:
	m.StepsLeft = b - 1
	Fn4436(m, w, I)
	a = m.M
	b = m.StepsLeft
	gp = 1
	o8 = m.G1
	if o8 == gp {
		bW = I
		bX = w
		bY = aO
		bZ = gp
		goto d
	}
	goto l
eX:
	bV = I
	goto eY
eZ:
	if bV != 0 {
		goto c
	}
	if w&3 != 0 {
		goto c
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if pb&8 != 0 {
		goto c
	}
	goto e0
e1:
	m.StepsLeft = b - 1
	Fn8400(m, w)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		bW = bV
		bX = w
		bY = aO
		bZ = 2
		goto d
	}
	goto c
e2:
	m.StepsLeft = b - 1
	pf = Fn6600(m, w)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		bW = bV
		bX = w
		bY = aO
		bZ = 3
		goto d
	}
	goto e3
e4:
	gq = w
	goto J
bi:
	m.StepsLeft = b - 1
	Fn5842(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 20
	goto bj
bk:
	b0 = 0
	pu = m.G1
	if pu == 2 {
		goto e7
	}
	aj = n
	gr = b0
	gs = b0
e8:
	pC = m.G1
	if pC == 2 {
		goto e9
	}
	gt = b0
fa:
	pJ = m.G1
	if pJ == 0 {
		goto fb
	}
	dA = gr
	dB = gs
	gv = b0
fc:
	pN = m.G1
	if pN == 0 {
		goto fd
	}
	dC = aj
fe:
	pP = m.G1
	gw = 0
	if base.B2i32(pP == gw)|base.B2i32(gt == gw) != 0 {
		goto ff
	}
K:
	pS = m.G1
	if pS == 0 {
		goto fg
	}
L:
	p2 = m.G1
	if p2 == 1 {
		e = dy
		f = H
		g = z
		h = R
		i = ah
		j = n
		k = ai
		l = 20
		goto a
	}
	goto bl
e7:
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px - 12
	py = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(py)))
	pz = *(*int32)(unsafe.Add(a, uint32(dz)))
	pA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	aj = pz
	gr = pB
	gs = pA
	goto e8
fh:
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = gx
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 4
	pY = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = dA
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 + 12
	goto L
e9:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 4
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	gt = pI
	goto fa
fb:
	pK = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	pL = *(*int32)(unsafe.Add(a, uint32(aj+20)))
	gu = aj + 8
	pM = *(*int32)(unsafe.Add(a, uint32(gu)))
	dA = pM
	dB = gu
	gv = base.B2i32(pK&(pL^-1) == 0)
	goto fc
fd:
	if gv != 0 {
		goto K
	}
	pO = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	dC = pO
	goto fe
ff:
	gx = 0
	m.StepsLeft = b - 1
	pQ = Fn7982(m, dC, gx)
	a = m.M
	b = m.StepsLeft
	pR = m.G1
	if pR == 1 {
		goto fh
	}
	goto K
fg:
	*(*int32)(unsafe.Add(a, uint32(dB))) = dA + 28
	goto L
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 8
	goto bn
bp:
	m.G0 = c + 32
	m.StepsLeft = b
	return dE
br:
	gE = 1
	m.StepsLeft = b - 1
	Fn8570(m, b1, gE, 2)
	a = m.M
	b = m.StepsLeft
	p6 = m.G1
	if p6 == gE {
		e = b1
		f = dF
		g = dG
		h = dH
		i = dI
		j = dJ
		k = dK
		l = 21
		goto a
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	m.StepsLeft = b - 1
	Fn5842(m, dL)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	qa = m.G1
	if qa == 2 {
		goto fi
	}
	dN = dM
fj:
	qh = m.G1
	qi = m.G1
	if qi == 2 {
		goto fk
	}
	gK = 0
fl:
	if base.B2i32(qh == 0)|base.B2i32(gK == 0) != 0 {
		goto fm
	}
fn:
	qq = m.G1
	if qq == 0 {
		goto fo
	}
fp:
	qB = m.G1
	if qB == 1 {
		e = gF
		f = gG
		g = dL
		h = gH
		i = dM
		j = gI
		k = gJ
		l = 22
		goto a
	}
	goto by
fi:
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd - 4
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	dN = qg
	goto fj
fq:
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = 0
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	gL = 4
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv + gL
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = dN
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + gL
	goto fp
fk:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 4
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	gK = qo
	goto fl
fm:
	m.StepsLeft = b - 1
	Fn4103(m, dN, 6, 10)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		goto fq
	}
	goto fn
fo:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5824(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, cb, cc, cd, ce, cf, B, cg, ch, ci, cj, a3, c, I, a4, ck int32
	var cl, cm, cn, co, cp, cq, d, cr, cs, a5, Q, J, ct, a6, a7, cu int32
	var a8, n, ar, cv, cw, a9, ba, bb, as, at, cx, bc, bd, cy, cz, be int32
	var au, o, cA, cB, l, cC, bf, cD, cE, cF, cG, K, cH, cI, cJ, cK int32
	var R, cL, cM, cN, cO, cP, S, cQ, cR, cS, bg, bh, bi, cT, cU, cV int32
	var cW, cX, cY, cZ, av, c0, c1, aw, bj, c2, T, U, ax, c3, bk, c4 int32
	var c5, v, c6, ay, c7, c8, c9, bl, da, db, bm, bn, bo, dc, dd, de int32
	var df, dg, dh, V, di, dj, dk, bp, dl, L, dm, dn, W, do, dp, dq int32
	var dr, ds, X, dt, du, dv, bq, br, bs, dw, dx, dy, dz, dA, dB, dC int32
	var az, dD, dE, aA, bt, dF, Y, Z, aB, dG, bu, dH, dI, w, dJ, aC int32
	var dK, dL, dM, bv, dN, dO, bw, bx, by, dP, dQ, dR, dS, dT, dU, aa int32
	var dV, dW, dX, bz, dY, N, dZ, bA, d0, d1, d2, d3, d4, aD, d5, d6 int32
	var d7, ab, aE, bB, d8, d9, ea, eb, ec, ed, ee, bC, ef, eg, aF, eh int32
	var bD, ei, ej, bE, ek, el, em, en, eo, ep, eq, aG, er, es, et, bF int32
	var eu, aH, ev, O, p, q, ew, ex, ey, bG, G, ez, bH, eA, ac, eB int32
	var eC, eD, eE, eF, ad, eG, eH, eI, bI, bJ, bK, eJ, eK, eL, eM, eN int32
	var eO, eP, aI, eQ, eR, aJ, bL, eS, ae, af, aK, eT, bM, eU, eV, x int32
	var eW, aL, eX, eY, eZ, bN, e0, e1, bO, bP, bQ, e2, e3, e4, e5, e6 int32
	var e7, ag, e8, e9, fa, bR, fb, aM, fc, aN, fd, fe, ah, ff, fg, fh int32
	var fi, fj, ai, fk, fl, fm, bS, bT, bU, fn, fo, fp, fq, fr, fs, ft int32
	var aO, fu, fv, aP, bV, fw, aj, ak, aQ, fx, bW, fy, fz, y, fA, aR int32
	var fB, fC, fD, bX, fE, fF, bY, bZ, b0, fG, fH, fI, fJ, fK, fL, al int32
	var fM, fN, fO, b1, fP, b2, aS, am, aT, fQ, b3, b4, b5, fR, fS, aU int32
	var fT, fU, fV, e, f, g, h, fW, fX, fY, fZ, f0, f1, C, f2, f3 int32
	var f4 int32
	var aV, f5, f6, f7, D, r, s, an, ao, f8, E, f9, z, F, ga, aW float64
	var b6, b7, H, gb, aX, P, t, u, gc, A, gd, aY, ap, ge, aZ, a0 float64
	var a1, a2, b8, b9, ca, i, j, k float64
	aq = 0
	aV = float64(0)
	cb = m.G1
	if cb == 2 {
		goto s
	}
	a3 = l0
	c = l1
	I = aq
	a4 = aq
	D = aV
	r = aV
	s = aV
t:
	ck = m.G1
	if ck == 2 {
		goto u
	}
	d = aq
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	Q = a3
	J = a4
x:
	ct = m.G1
	if ct == 0 {
		goto y
	}
	n = Q
	ar = I
z:
	cv = m.G1
	if cv == 0 {
		goto A
	}
	at = ar
B:
	cx = m.G1
	bc = 0
	if base.B2i32(cx == bc)|base.B2i32(d == bc) != 0 {
		goto C
	}
	be = n
D:
	au = at
	ao = D
	o = be
h:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	l = au
F:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
	E = ao
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 2) != 0 {
		goto I
	}
	K = c
J:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
	z = r
L:
	cJ = m.G1
	if cJ == 0 {
		goto M
	}
	F = s
N:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 4) != 0 {
		goto O
	}
	L = K
P:
	dm = m.G1
	if dm == 0 {
		goto Q
	}
	H = E
R:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 5) != 0 {
		goto S
	}
	N = o
T:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
	aH = L
V:
	ev = m.G1
	if ev == 0 {
		aS = N
		am = aH
		aT = l
		a0 = H
		a1 = z
		a2 = F
		goto i
	}
	O = N
	p = aH
	q = l
	P = H
	t = z
	u = F
f:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(d == 7) != 0 {
		goto W
	}
	A = P
X:
	ey = m.G1
	if ey == 0 {
		goto Y
	}
	G = O
Z:
	ez = m.G1
	if G != 0 {
		goto aa
	}
	bH = 1
ab:
	if bH != 0 {
		goto ac
	}
	aN = p
ad:
	fd = m.G1
	if fd != 0 {
		goto ae
	}
	ap = base.F64_sqrt(A)
af:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(d == 9) != 0 {
		goto ag
	}
	b2 = aN
ah:
	aS = G
	am = b2
	aT = q
	a0 = ap
	a1 = t
	a2 = u
i:
	fQ = m.G1
	if fQ == 0 {
		goto ai
	}
	b3 = aS
	b4 = am
	b5 = aT
	b8 = a0
	b9 = a1
	ca = a2
aj:
	fR = m.G1
	if fR == 0 {
		goto ak
	}
	aU = b3
al:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(d == 10) != 0 {
		goto am
	}
an:
	fV = m.G1
	if fV == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 40
	cf = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	f5 = *(*float64)(unsafe.Add(a, uint32(B)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(B)+20))
	f6 = *(*float64)(unsafe.Add(a, uint32(B)+24))
	f7 = *(*float64)(unsafe.Add(a, uint32(B)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a3 = cg
	c = cj
	I = ch
	a4 = ci
	D = f5
	r = f6
	s = f7
	goto t
a:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = h
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*float64)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = J
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = j
	*(*float64)(unsafe.Add(a, uint32(C)+32)) = k
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 40
	m.StepsLeft = b
	return 0
u:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	d = cq
	goto v
w:
	cs = m.G0
	a5 = cs - 16
	m.G0 = a5
	Q = base.B2i32(c == 0)
	J = a5
	goto x
y:
	if Q != 0 {
		O = Q
		p = c
		q = I
		P = D
		t = r
		u = s
		goto f
	}
	a6 = c & 3
	if a6 != 0 {
		O = a6
		p = c
		q = I
		P = D
		t = r
		u = s
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = base.B2i32(a7&31 != 14)
	if a7&31 != 14 {
		O = cu
		p = c
		q = I
		P = D
		t = r
		u = s
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	n = a8
	ar = base.B2i32(a8 == 0)
	goto z
A:
	if ar != 0 {
		goto g
	}
	if n&3 != 0 {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if cw&31 != 4 {
		goto g
	}
	an = *(*float64)(unsafe.Add(a, uint32(n+12)))
	a9 = base.F64_eq(an, an)
	if a9 != 0 {
		goto ap
	}
	ba = 0
aq:
	au = a9
	ao = an
	o = ba
	goto h
g:
	bb = 0
	as = base.B2i32(n&1 == bb)
	if as == bb {
		au = as
		ao = D
		o = n >> 31 & 6
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	at = as
	goto B
ap:
	ba = base.I32_wrap_i64(base.I64_reinterpret_f64(an)>>63) & 6
	goto aq
C:
	bd = 1
	m.StepsLeft = b - 1
	cy = Fn8594(m, n, 60, bd, J)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == bd {
		e = n
		f = c
		g = at
		i = D
		j = r
		k = s
		h = 0
		goto a
	}
	be = cy
	goto D
E:
	cB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	l = cB
	goto F
G:
	m.StepsLeft = b - 1
	f8 = Fn6086(m, l)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cD = m.G1
	if cD == bf {
		e = o
		f = c
		g = l
		i = ao
		j = r
		k = s
		h = bf
		goto a
	}
	E = f8
	goto H
I:
	m.StepsLeft = b - 1
	cF = Fn3477(m, c)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		e = o
		f = c
		g = l
		i = E
		j = r
		k = s
		h = 2
		goto a
	}
	K = cF
	goto J
K:
	m.StepsLeft = b - 1
	f9 = Fn6086(m, K)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		e = o
		f = K
		g = l
		i = E
		j = r
		k = s
		h = 3
		goto a
	}
	z = f9
	goto L
M:
	F = base.F64_sqrt(base.F64_mul(base.F64_add(E, z), float64(0.5)))
	goto N
O:
	R = 0
	cL = m.G1
	if cL == 2 {
		goto ar
	}
	aW = F
	bg = R
	bh = R
	bi = R
as:
	cT = m.G1
	if cT == 2 {
		goto at
	}
	av = R
au:
	c0 = m.G1
	if c0 == 0 {
		goto av
	}
	T = bg
	U = bh
	ax = bi
aw:
	c3 = m.G1
	bk = 0
	if base.B2i32(c3 == bk)|base.B2i32(av == bk) != 0 {
		goto ax
	}
	v = T
ay:
	c6 = m.G1
	if c6 == 0 {
		goto az
	}
	ay = U
aA:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
aC:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(av == 1) != 0 {
		goto aD
	}
b:
	db = m.G1
	if db == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dl = m.G1
	if dl == 1 {
		e = o
		f = K
		g = l
		i = E
		j = z
		k = F
		h = 4
		goto a
	}
	L = bp
	goto P
ar:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cP)))
	ga = *(*float64)(unsafe.Add(a, uint32(S)))
	cQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(S)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aW = ga
	bg = cS
	bh = cQ
	bi = cR
	goto as
k:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bo
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*float64)(unsafe.Add(a, uint32(V))) = aW
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = ax
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	bp = 0
	goto j
at:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	av = cZ
	goto au
av:
	c1 = m.G0
	aw = c1 - 16
	m.G0 = aw
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bj
	c2 = *(*int32)(unsafe.Add(a, _consts[94]))
	T = bj
	U = c2
	ax = aw
	goto aw
ax:
	m.StepsLeft = b - 1
	c4 = Fn4431(m, T, U, 4, 20)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bm = T
		bn = U
		bo = 0
		goto k
	}
	v = c4
	goto ay
az:
	*(*float64)(unsafe.Add(a, uint32(v+12))) = aW
	ay = base.B2i32(v == 0)
	goto aA
aB:
	if ay != 0 {
		goto b
	}
	if v&3 != 0 {
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if c8&8 != 0 {
		goto b
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn8400(m, v)
	a = m.M
	b = m.StepsLeft
	bl = 1
	da = m.G1
	if da == bl {
		bm = v
		bn = ay
		bo = bl
		goto k
	}
	goto b
aE:
	m.G0 = ax + 16
	bp = v
	goto j
Q:
	b6 = base.F64_sqrt(base.F64_mul(base.F64_sub(z, E), float64(0.5)))
	if o != 0 {
		goto aF
	}
	b7 = b6
aG:
	H = b7
	goto R
aF:
	b7 = base.F64_neg(b6)
	goto aG
S:
	W = 0
	do = m.G1
	if do == 2 {
		goto aH
	}
	aX = H
	bq = W
	br = W
	bs = W
aI:
	dw = m.G1
	if dw == 2 {
		goto aJ
	}
	az = W
aK:
	dD = m.G1
	if dD == 0 {
		goto aL
	}
	Y = bq
	Z = br
	aB = bs
aM:
	dG = m.G1
	bu = 0
	if base.B2i32(dG == bu)|base.B2i32(az == bu) != 0 {
		goto aN
	}
	w = Y
aO:
	dJ = m.G1
	if dJ == 0 {
		goto aP
	}
	aC = Z
aQ:
	dK = m.G1
	if dK == 0 {
		goto aR
	}
aS:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(az == 1) != 0 {
		goto aT
	}
c:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dY = m.G1
	if dY == 1 {
		e = o
		f = L
		g = l
		i = H
		j = z
		k = F
		h = 5
		goto a
	}
	N = bz
	goto T
aH:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 20
	ds = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ds)))
	gb = *(*float64)(unsafe.Add(a, uint32(X)))
	dt = *(*int32)(unsafe.Add(a, uint32(X)+12))
	du = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aX = gb
	bq = dv
	br = dt
	bs = du
	goto aI
m:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = by
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*float64)(unsafe.Add(a, uint32(aa))) = aX
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = aB
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	bz = 0
	goto l
aJ:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	az = dC
	goto aK
aL:
	dE = m.G0
	aA = dE - 16
	m.G0 = aA
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bt
	dF = *(*int32)(unsafe.Add(a, _consts[94]))
	Y = bt
	Z = dF
	aB = aA
	goto aM
aN:
	m.StepsLeft = b - 1
	dH = Fn4431(m, Y, Z, 4, 20)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		bw = Y
		bx = Z
		by = 0
		goto m
	}
	w = dH
	goto aO
aP:
	*(*float64)(unsafe.Add(a, uint32(w+12))) = aX
	aC = base.B2i32(w == 0)
	goto aQ
aR:
	if aC != 0 {
		goto c
	}
	if w&3 != 0 {
		goto c
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if dL&8 != 0 {
		goto c
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn8400(m, w)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dN = m.G1
	if dN == bv {
		bw = w
		bx = aC
		by = bv
		goto m
	}
	goto c
aU:
	m.G0 = aB + 16
	bz = w
	goto l
U:
	bA = 0
	d0 = m.G1
	if d0 == 2 {
		goto aV
	}
	ab = L
	aE = N
	bB = bA
aW:
	d8 = m.G1
	if d8 == 2 {
		goto aX
	}
	bC = bA
aY:
	ef = m.G1
	if ef == 0 {
		goto aZ
	}
	aF = bB
a0:
	eh = m.G1
	bD = 0
	if base.B2i32(eh == bD)|base.B2i32(bC == bD) != 0 {
		goto a1
	}
	bE = ab
a2:
	ek = m.G1
	if ek == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eu = m.G1
	if eu == 1 {
		e = N
		f = L
		g = l
		i = H
		j = z
		k = F
		h = 6
		goto a
	}
	aH = bF
	goto V
aV:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 12
	d4 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ab = d5
	aE = d6
	bB = d7
	goto aW
a4:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = ab
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 12
	bF = 0
	goto n
aX:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bC = ee
	goto aY
aZ:
	eg = *(*int32)(unsafe.Add(a, _consts[95]))
	aF = eg
	goto a0
a1:
	m.StepsLeft = b - 1
	ei = Fn3460(m, aF, ab, aE)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto a4
	}
	bE = ei
	goto a2
a3:
	bF = bE
	goto n
W:
	m.StepsLeft = b - 1
	gc = Fn6086(m, p)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		e = O
		f = p
		g = q
		i = P
		j = t
		k = u
		h = 7
		goto a
	}
	A = gc
	goto X
Y:
	bG = base.F64_lt(A, float64(0))
	if bG != 0 {
		b3 = bG
		b4 = p
		b5 = q
		b8 = A
		b9 = t
		ca = u
		goto aj
	}
	G = base.F64_ne(A, float64(0))
	goto Z
aa:
	bH = ez
	goto ab
ac:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(d == 8) != 0 {
		goto a5
	}
	aM = p
a6:
	fc = m.G1
	if fc == 0 {
		aS = G
		am = aM
		aT = q
		a0 = A
		a1 = t
		a2 = u
		goto i
	}
	aN = aM
	goto ad
a5:
	ac = 0
	eB = m.G1
	if eB == 2 {
		goto a7
	}
	aY = float64(0)
	bI = ac
	bJ = ac
	bK = ac
a8:
	eJ = m.G1
	if eJ == 2 {
		goto a9
	}
	aI = ac
ba:
	eQ = m.G1
	if eQ == 0 {
		goto bb
	}
	ae = bI
	af = bJ
	aK = bK
bc:
	eT = m.G1
	bM = 0
	if base.B2i32(eT == bM)|base.B2i32(aI == bM) != 0 {
		goto bd
	}
	x = ae
be:
	eW = m.G1
	if eW == 0 {
		goto bf
	}
	aL = af
bg:
	eX = m.G1
	if eX == 0 {
		goto bh
	}
bi:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(aI == 1) != 0 {
		goto bj
	}
d:
	e1 = m.G1
	if e1 == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fb = m.G1
	if fb == 1 {
		e = G
		f = p
		g = q
		i = A
		j = t
		k = u
		h = 8
		goto a
	}
	aM = bR
	goto a6
a7:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 20
	eF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eF)))
	gd = *(*float64)(unsafe.Add(a, uint32(ad)))
	eG = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aY = gd
	bI = eI
	bJ = eG
	bK = eH
	goto a8
p:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = bQ
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*float64)(unsafe.Add(a, uint32(ag))) = aY
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aK
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 20
	bR = 0
	goto o
a9:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	aI = eP
	goto ba
bb:
	eR = m.G0
	aJ = eR - 16
	m.G0 = aJ
	bL = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bL
	eS = *(*int32)(unsafe.Add(a, _consts[94]))
	ae = bL
	af = eS
	aK = aJ
	goto bc
bd:
	m.StepsLeft = b - 1
	eU = Fn4431(m, ae, af, 4, 20)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bO = ae
		bP = af
		bQ = 0
		goto p
	}
	x = eU
	goto be
bf:
	*(*float64)(unsafe.Add(a, uint32(x+12))) = aY
	aL = base.B2i32(x == 0)
	goto bg
bh:
	if aL != 0 {
		goto d
	}
	if x&3 != 0 {
		goto d
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if eY&8 != 0 {
		goto d
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn8400(m, x)
	a = m.M
	b = m.StepsLeft
	bN = 1
	e0 = m.G1
	if e0 == bN {
		bO = x
		bP = aL
		bQ = bN
		goto p
	}
	goto d
bk:
	m.G0 = aK + 16
	bR = x
	goto o
ae:
	ap = A
	goto af
ag:
	ah = 0
	ff = m.G1
	if ff == 2 {
		goto bl
	}
	aZ = ap
	bS = ah
	bT = ah
	bU = ah
bm:
	fn = m.G1
	if fn == 2 {
		goto bn
	}
	aO = ah
bo:
	fu = m.G1
	if fu == 0 {
		goto bp
	}
	aj = bS
	ak = bT
	aQ = bU
bq:
	fx = m.G1
	bW = 0
	if base.B2i32(fx == bW)|base.B2i32(aO == bW) != 0 {
		goto br
	}
	y = aj
bs:
	fA = m.G1
	if fA == 0 {
		goto bt
	}
	aR = ak
bu:
	fB = m.G1
	if fB == 0 {
		goto bv
	}
bw:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(aO == 1) != 0 {
		goto bx
	}
e:
	fF = m.G1
	if fF == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fP = m.G1
	if fP == 1 {
		e = G
		f = aN
		g = q
		i = ap
		j = t
		k = u
		h = 9
		goto a
	}
	b2 = b1
	goto ah
bl:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 20
	fj = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fj)))
	ge = *(*float64)(unsafe.Add(a, uint32(ai)))
	fk = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aZ = ge
	bS = fm
	bT = fk
	bU = fl
	goto bm
r:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = b0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*float64)(unsafe.Add(a, uint32(al))) = aZ
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = aQ
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 20
	b1 = 0
	goto q
bn:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	aO = ft
	goto bo
bp:
	fv = m.G0
	aP = fv - 16
	m.G0 = aP
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bV
	fw = *(*int32)(unsafe.Add(a, _consts[94]))
	aj = bV
	ak = fw
	aQ = aP
	goto bq
br:
	m.StepsLeft = b - 1
	fy = Fn4431(m, aj, ak, 4, 20)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		bY = aj
		bZ = ak
		b0 = 0
		goto r
	}
	y = fy
	goto bs
bt:
	*(*float64)(unsafe.Add(a, uint32(y+12))) = aZ
	aR = base.B2i32(y == 0)
	goto bu
bv:
	if aR != 0 {
		goto e
	}
	if y&3 != 0 {
		goto e
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if fC&8 != 0 {
		goto e
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn8400(m, y)
	a = m.M
	b = m.StepsLeft
	bX = 1
	fE = m.G1
	if fE == bX {
		bY = y
		bZ = aR
		b0 = bX
		goto r
	}
	goto e
by:
	m.G0 = aQ + 16
	b1 = y
	goto q
ai:
	m.G0 = J + 16
	m.StepsLeft = b
	return am
ak:
	fS = *(*int32)(unsafe.Add(a, _consts[93]))
	aU = fS
	goto al
am:
	m.StepsLeft = b - 1
	Fn3962(m, aU, 16787449, 0)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		e = aU
		f = b4
		g = b5
		i = b8
		j = b9
		k = ca
		h = 10
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5830(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, cd, ce, aQ, ah, s, cf, g, D, cg, ai, e, aR, E, ch, F float64
	var ci, aj, d, aS, cj, aT, aU, c, aV, x, aW, aX, aY, ck, aZ, cl float64
	var a0, a1, a2, ak, a3, G, cm, cn, co, a4, a5, a6, cp, cq, y, al float64
	var cr, cs, ct, cu, cv, am, a7, an, a8, z, a9, ba, bb, bc, bd, p float64
	var be, bf, bg, bh, bi, f, j, bj, h, bk, bl, bm, H, k, bn, i float64
	var bo, bp, bq, I, ao, br, bs, bt, q, bu, J, ap, cw, aq, bv, bw float64
	var t, u float64
	var cx, cy, cz, cA, cB, K, cC, cD, ar, as, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, r, cM, bx, cN, cO, L, cP, cQ, cR, N, cS, by, cT, cU int32
	var bz, cV, A, cW, cX, O, cY, cZ, c0, c1, c2, P, c3, c4, c5, bA int32
	var bB, bC, c6, c7, c8, c9, da, db, dc, at, dd, de, au, bD, df, Q int32
	var R, av, dg, bE, dh, di, l, dj, aw, dk, dl, dm, bF, dn, do, bG int32
	var bH, bI, dp, dq, dr, ds, dt, du, S, dv, dw, dx, bJ, dy, ax, dz int32
	var bK, dA, T, dB, bL, dC, dD, bM, ay, dE, U, dF, dG, dH, dI, dJ int32
	var V, dK, dL, dM, bN, bO, bP, dN, dO, dP, dQ, dR, dS, dT, az, dU int32
	var dV, aA, bQ, dW, W, X, aB, dX, bR, dY, dZ, n, d0, aC, d1, d2 int32
	var d3, bS, d4, d5, bT, bU, bV, d6, d7, d8, d9, ea, eb, Y, ec, ed int32
	var ee, bW, ef, aD, eg, Z, eh, aE, aa, bX, B, bY, bZ, b0, b1, aF int32
	var ei, ab, ej, ek, el, em, en, ac, eo, ep, eq, b2, b3, b4, er, es int32
	var et, eu, ev, ew, ex, aG, ey, ez, aH, b5, eA, ad, ae, aI, eB, b6 int32
	var eC, eD, o, eE, aJ, eF, eG, eH, b7, eI, eJ, b8, b9, ca, eK, eL int32
	var eM, eN, eO, eP, af, eQ, eR, eS, cb, eT, aK, eU, cc, eV, eW, aL int32
	var eX, eY, eZ, v, w, e0, e1, e2, e3, e4, e5, ag, e6, e7, e8 int32
	var aM, aN, aO, e9, aP int64
	C = float64(0)
	cx = m.G1
	if cx == 2 {
		goto q
	}
	ar = l0
	as = l1
	aQ = C
	ah = C
r:
	cE = m.G1
	if cE != 0 {
		goto s
	}
	s = math.Float64frombits(uint64(0x7ff0000000000000))
t:
	cF = m.G1
	if cF == 2 {
		goto u
	}
	r = 0
v:
	cM = m.G1
	bx = 0
	if base.B2i32(cM == bx)|base.B2i32(r == bx) != 0 {
		goto w
	}
	g = ah
x:
	cO = m.G1
	if cO != 0 {
		goto y
	}
	L = base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000)))
z:
	cP = m.G1
	if cP == 0 {
		goto A
	}
	N = L
B:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(r == 1) != 0 {
		goto C
	}
D:
	cU = m.G1
	if cU == 0 {
		goto E
	}
	bz = N
F:
	cV = m.G1
	if cV != 0 {
		goto G
	}
	A = base.F64_ne(g, float64(0))
H:
	cW = m.G1
	if cW == 0 {
		goto I
	}
	D = g
J:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(r == 2) != 0 {
		goto K
	}
	ax = A
L:
	dz = m.G1
	if dz == 0 {
		goto M
	}
	bK = ax
	e = D
N:
	dA = m.G1
	if dA == 0 {
		goto O
	}
	T = bK
	E = s
P:
	dB = m.G1
	if dB == 0 {
		goto Q
	}
	ay = T
	F = e
R:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(r == 3) != 0 {
		goto S
	}
	aD = ay
T:
	eg = m.G1
	if eg == 0 {
		goto U
	}
	Z = aD
	d = F
g:
	eh = m.G1
	if eh == 0 {
		goto V
	}
	bu = E
W:
	aF = Z
	J = bu
	ap = d
X:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(r == 4) != 0 {
		goto Y
	}
	aK = aF
Z:
	eU = m.G1
	if eU == 0 {
		goto aa
	}
	cc = aK
	bv = J
	bw = ap
ab:
	eV = m.G1
	if eV == 0 {
		goto ac
	}
	aL = cc
ad:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(r == 5) != 0 {
		goto ae
	}
af:
	eZ = m.G1
	if eZ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 24
	cB = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(K)))
	cd = *(*float64)(unsafe.Add(a, uint32(K)+8))
	ce = *(*float64)(unsafe.Add(a, uint32(K)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ar = cC
	as = cD
	aQ = ce
	ah = cd
	goto r
a:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = w
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = v
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = as
	*(*float64)(unsafe.Add(a, uint32(ag)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(ag)+16)) = t
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 24
	m.StepsLeft = b
	return 0
s:
	s = aQ
	goto t
u:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	r = cL
	goto v
w:
	m.StepsLeft = b - 1
	cf = Fn6086(m, as)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		v = ar
		t = s
		u = ah
		w = 0
		goto a
	}
	g = cf
	goto x
y:
	L = ar
	goto z
A:
	if L != 0 {
		bz = L
		goto F
	}
	cQ = base.B2i32(0 <= base.I64_reinterpret_f64(g))
	if 0 <= base.I64_reinterpret_f64(g) {
		aF = cQ
		J = s
		ap = g
		goto X
	}
	cR = *(*int32)(unsafe.Add(a, _consts[93]))
	N = cR
	goto B
C:
	m.StepsLeft = b - 1
	Fn3962(m, N, 16909744, 0)
	a = m.M
	b = m.StepsLeft
	by = 1
	cT = m.G1
	if cT == by {
		v = N
		t = s
		u = g
		w = by
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	A = bz
	goto H
I:
	if A != 0 {
		bK = A
		e = g
		goto N
	}
	D = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), g)
	goto J
K:
	O = 0
	cY = m.G1
	if cY == 2 {
		goto ah
	}
	ai = D
	bA = O
	bB = O
	bC = O
ai:
	c6 = m.G1
	if c6 == 2 {
		goto aj
	}
	at = O
ak:
	dd = m.G1
	if dd == 0 {
		goto al
	}
	Q = bA
	R = bB
	av = bC
am:
	dg = m.G1
	bE = 0
	if base.B2i32(dg == bE)|base.B2i32(at == bE) != 0 {
		goto an
	}
	l = Q
ao:
	dj = m.G1
	if dj == 0 {
		goto ap
	}
	aw = R
aq:
	dk = m.G1
	if dk == 0 {
		goto ar
	}
as:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(at == 1) != 0 {
		goto at
	}
d:
	do = m.G1
	if do == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dy = m.G1
	if dy == 1 {
		v = A
		t = s
		u = D
		w = 2
		goto a
	}
	ax = bJ
	goto L
ah:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 20
	c2 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c2)))
	cg = *(*float64)(unsafe.Add(a, uint32(P)))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ai = cg
	bA = c5
	bB = c3
	bC = c4
	goto ai
j:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bI
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*float64)(unsafe.Add(a, uint32(S))) = ai
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = av
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	bJ = 0
	goto i
aj:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	at = dc
	goto ak
al:
	de = m.G0
	au = de - 16
	m.G0 = au
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bD
	df = *(*int32)(unsafe.Add(a, _consts[94]))
	Q = bD
	R = df
	av = au
	goto am
an:
	m.StepsLeft = b - 1
	dh = Fn4431(m, Q, R, 4, 20)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		bG = Q
		bH = R
		bI = 0
		goto j
	}
	l = dh
	goto ao
ap:
	*(*float64)(unsafe.Add(a, uint32(l+12))) = ai
	aw = base.B2i32(l == 0)
	goto aq
ar:
	if aw != 0 {
		goto d
	}
	if l&3 != 0 {
		goto d
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if dl&8 != 0 {
		goto d
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn8400(m, l)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dn = m.G1
	if dn == bF {
		bG = l
		bH = aw
		bI = bF
		goto j
	}
	goto d
au:
	m.G0 = av + 16
	bJ = l
	goto i
M:
	m.StepsLeft = b
	return ax
O:
	aR = base.F64_floor(e)
	T = base.F64_ne(aR, e)
	E = aR
	goto P
Q:
	if T != 0 {
		Z = T
		d = e
		goto g
	}
	bL = base.F64_lt(e, float64(0))
	if bL != 0 {
		cc = bL
		bv = E
		bw = e
		goto ab
	}
	dC = base.B2i32(base.F64_ge(e, float64(1)) == 0)
	if base.F64_ge(e, float64(1)) == 0 {
		Z = dC
		d = e
		goto g
	}
	dD = base.B2i32(base.F64_le(e, float64(23)) == 0)
	if base.F64_le(e, float64(23)) == 0 {
		Z = dD
		d = e
		goto g
	}
	bM = base.I32_trunc_sat_f64_s(e) << 3
	ch = *(*float64)(unsafe.Add(a, uint32(bM)+uint32(_consts[108])))
	ay = bM + 17969752
	F = ch
	goto R
S:
	U = 0
	dF = m.G1
	if dF == 2 {
		goto av
	}
	aj = F
	bN = U
	bO = U
	bP = U
aw:
	dN = m.G1
	if dN == 2 {
		goto ax
	}
	az = U
ay:
	dU = m.G1
	if dU == 0 {
		goto az
	}
	W = bN
	X = bO
	aB = bP
aA:
	dX = m.G1
	bR = 0
	if base.B2i32(dX == bR)|base.B2i32(az == bR) != 0 {
		goto aB
	}
	n = W
aC:
	d0 = m.G1
	if d0 == 0 {
		goto aD
	}
	aC = X
aE:
	d1 = m.G1
	if d1 == 0 {
		goto aF
	}
aG:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(az == 1) != 0 {
		goto aH
	}
e:
	d5 = m.G1
	if d5 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ef = m.G1
	if ef == 1 {
		v = ay
		t = E
		u = F
		w = 3
		goto a
	}
	aD = bW
	goto T
av:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 20
	dJ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dJ)))
	ci = *(*float64)(unsafe.Add(a, uint32(V)))
	dK = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(V)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aj = ci
	bN = dM
	bO = dK
	bP = dL
	goto aw
l:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bV
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*float64)(unsafe.Add(a, uint32(Y))) = aj
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = aB
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	bW = 0
	goto k
ax:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	az = dT
	goto ay
az:
	dV = m.G0
	aA = dV - 16
	m.G0 = aA
	bQ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bQ
	dW = *(*int32)(unsafe.Add(a, _consts[94]))
	W = bQ
	X = dW
	aB = aA
	goto aA
aB:
	m.StepsLeft = b - 1
	dY = Fn4431(m, W, X, 4, 20)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		bT = W
		bU = X
		bV = 0
		goto l
	}
	n = dY
	goto aC
aD:
	*(*float64)(unsafe.Add(a, uint32(n+12))) = aj
	aC = base.B2i32(n == 0)
	goto aE
aF:
	if aC != 0 {
		goto e
	}
	if n&3 != 0 {
		goto e
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if d2&8 != 0 {
		goto e
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn8400(m, n)
	a = m.M
	b = m.StepsLeft
	bS = 1
	d4 = m.G1
	if d4 == bS {
		bT = n
		bU = aC
		bV = bS
		goto l
	}
	goto e
aI:
	m.G0 = aB + 16
	bW = n
	goto k
U:
	m.StepsLeft = b
	return aD
V:
	aM = base.I64_reinterpret_f64(d)
	aE = base.I32_wrap_i64(int64(uint64(aM)>>32)) & 2147483647
	if 2146435072 <= uint32(aE) {
		q = base.F64_add(d, math.Float64frombits(uint64(0x7ff0000000000000)))
		goto b
	}
	if uint32(aE) <= 1016070143 {
		q = base.F64_div(float64(1), d)
		goto b
	}
	aS = base.F64_floor(d)
	if base.F64_ne(d, aS) != 0 {
		goto m
	}
	if aM < 0 {
		q = math.Float64frombits(uint64(0x7ff8000000000000))
		goto b
	}
	if base.F64_le(d, float64(23)) == 0 {
		goto m
	}
	cj = *(*float64)(unsafe.Add(a, uint32(base.I32_trunc_sat_f64_s(d)<<3)+uint32(_consts[109])))
	q = cj
b:
	bu = q
	goto W
m:
	if 1080492032 <= uint32(aE) {
		goto aJ
	}
	c = base.F64_abs(d)
	aV = float64(5.52468004077673)
	x = base.F64_add(c, aV)
	aW = float64(-5.52468004077673)
	if base.F64_lt(c, float64(8)) == 0 {
		goto aK
	}
	a1 = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(c, float64(66)), c), float64(1925)), c), float64(32670)), c), float64(357423)), c), float64(2.637558e+06)), c), float64(1.3339535e+07)), c), float64(4.599573e+07)), c), float64(1.05258076e+08)), c), float64(1.50917976e+08)), c), float64(1.2054384e+08)), c), float64(3.99168e+07)), c), float64(0))
	a2 = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(c, float64(2.5066282746310002)), float64(210.82427775157936)), c), float64(8071.672002365816)), c), float64(186056.26539522348)), c), float64(2.8763706289353725e+06)), c), float64(3.1426415585400194e+07)), c), float64(2.4887455786205417e+08)), c), float64(1.4397204073117216e+09)), c), float64(6.039542586352028e+09)), c), float64(1.792103442603721e+10)), c), float64(3.571195923735567e+10)), c), float64(4.29198036426491e+10)), c), float64(2.353137688041076e+10))
aL:
	if base.F64_gt(c, aV) != 0 {
		goto aM
	}
	ak = base.F64_sub(base.F64_add(x, aW), c)
aN:
	a3 = base.F64_add(c, float64(-0.5))
	G = base.F64_neg(x)
	aN = base.I64_reinterpret_f64(G)
	B = base.I32_wrap_i64(int64(uint64(aN)>>52)) & 2047
	if uint32(B-969) < 63 {
		goto aO
	}
	if uint32(B) < 969 {
		goto aP
	}
	if uint32(B) < 1033 {
		bY = 0
		goto n
	}
	if aN == -4503599627370496 {
		goto aQ
	}
	if B == 2047 {
		goto aR
	}
	if aN < 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	cn = Fn9759(m, 0)
	a = m.M
	b = m.StepsLeft
	p = cn
c:
	be = base.F64_mul(p, base.F64_div(a2, a1))
	if base.F64_lt(d, float64(0)) != 0 {
		goto aT
	}
	ao = be
	br = ak
	bs = a3
aU:
	m.StepsLeft = b - 1
	bt = Fn9773(m, x, base.F64_mul(bs, float64(0.5)))
	a = m.M
	b = m.StepsLeft
	q = base.F64_mul(bt, base.F64_mul(bt, base.F64_add(ao, base.F64_div(base.F64_mul(base.F64_mul(br, float64(6.02468004077673)), ao), x))))
	goto b
aJ:
	aT = float64(0.5)
	if base.F64_eq(base.F64_floor(base.F64_mul(d, aT)), base.F64_mul(aS, aT)) != 0 {
		goto aV
	}
	aU = math.Float64frombits(uint64(0x8000000000000000))
aW:
	if aM < 0 {
		q = aU
		goto b
	}
	q = base.F64_mul(d, float64(8.98846567431158e+307))
	goto b
aV:
	aU = float64(0)
	goto aW
aK:
	aX = C
	aY = C
	aa = -104
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*float64)(unsafe.Add(a, uint32(aa)+uint32(_consts[96])))
	aZ = base.F64_add(base.F64_div(aX, c), ck)
	cl = *(*float64)(unsafe.Add(a, uint32(aa)+uint32(_consts[97])))
	a0 = base.F64_add(base.F64_div(aY, c), cl)
	bX = aa + 8
	if bX != 0 {
		aX = aZ
		aY = a0
		aa = bX
		goto aX
	}
	a1 = aZ
	a2 = a0
	goto aL
aM:
	ak = base.F64_add(base.F64_sub(x, c), aW)
	goto aN
n:
	co = *(*float64)(unsafe.Add(a, _consts[98]))
	a4 = *(*float64)(unsafe.Add(a, _consts[99]))
	a5 = base.F64_add(base.F64_mul(G, co), a4)
	a6 = base.F64_sub(a5, a4)
	cp = *(*float64)(unsafe.Add(a, _consts[100]))
	cq = *(*float64)(unsafe.Add(a, _consts[101]))
	y = base.F64_add(base.F64_mul(a6, cp), base.F64_add(base.F64_mul(a6, cq), G))
	al = base.F64_mul(y, y)
	cr = *(*float64)(unsafe.Add(a, _consts[102]))
	cs = *(*float64)(unsafe.Add(a, _consts[103]))
	ct = *(*float64)(unsafe.Add(a, _consts[104]))
	cu = *(*float64)(unsafe.Add(a, _consts[105]))
	aO = base.I64_reinterpret_f64(a5)
	bZ = base.I32_wrap_i64(aO) << 4 & 2032
	cv = *(*float64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[106])))
	am = base.F64_add(base.F64_mul(base.F64_mul(al, al), base.F64_add(base.F64_mul(y, cr), cs)), base.F64_add(base.F64_mul(al, base.F64_add(base.F64_mul(y, ct), cu)), base.F64_add(cv, y)))
	e9 = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[107])))
	aP = e9 + aO<<45
	if bY == 0 {
		goto aY
	}
	bd = base.F64_reinterpret_i64(aP)
	p = base.F64_add(base.F64_mul(bd, am), bd)
	goto c
aO:
	bY = B
	goto n
aP:
	p = float64(1)
	goto c
aQ:
	p = float64(0)
	goto c
aR:
	p = base.F64_add(G, float64(1))
	goto c
aS:
	m.StepsLeft = b - 1
	cm = Fn9758(m, 0)
	a = m.M
	b = m.StepsLeft
	p = cm
	goto c
aY:
	if aO&2147483648 == 0 {
		goto aZ
	}
	an = base.F64_reinterpret_i64(aP + 4602678819172646912)
	a8 = base.F64_mul(an, am)
	z = base.F64_add(a8, an)
	if base.F64_lt(z, float64(1)) != 0 {
		goto a0
	}
	bb = z
a1:
	bc = base.F64_mul(bb, float64(2.2250738585072014e-308))
a2:
	p = bc
	goto c
aZ:
	a7 = base.F64_reinterpret_i64(aP - 4544132024016830464)
	bc = base.F64_mul(base.F64_add(base.F64_mul(a7, am), a7), float64(5.486124068793689e+303))
	goto a2
a0:
	a9 = float64(1)
	ba = base.F64_add(z, a9)
	bb = base.F64_add(base.F64_add(ba, base.F64_add(base.F64_add(a8, base.F64_sub(an, z)), base.F64_add(z, base.F64_sub(a9, ba)))), float64(-1))
	goto a1
aT:
	bf = float64(0.5)
	bg = base.F64_mul(c, bf)
	bh = base.F64_sub(bg, base.F64_floor(bg))
	bi = base.F64_add(bh, bh)
	b0 = 1
	b1 = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_mul(bi, float64(4)))+b0, int32(2))
	f = base.F64_mul(base.F64_sub(bi, base.F64_mul(base.F64_convert_i32_s(b1), bf)), float64(3.141592653589793))
	switch b1 - b0 {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		goto a5
	default:
	}
	j = base.F64_mul(f, f)
	I = base.F64_add(base.F64_mul(base.F64_mul(f, j), base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(base.F64_mul(j, base.F64_mul(j, j)), base.F64_add(base.F64_mul(j, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), f)
h:
	ao = base.F64_div(float64(-3.141592653589793), base.F64_mul(be, base.F64_mul(c, I)))
	br = base.F64_neg(ak)
	bs = base.F64_neg(a3)
	goto aU
a5:
	bn = float64(1)
	i = base.F64_mul(f, f)
	bo = base.F64_mul(i, float64(0.5))
	bp = base.F64_sub(bn, bo)
	bq = base.F64_mul(i, i)
	I = base.F64_neg(base.F64_add(bp, base.F64_add(base.F64_sub(base.F64_sub(bn, bp), bo), base.F64_sub(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(bq, bq), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(f, float64(0))))))
	goto h
a4:
	H = base.F64_neg(f)
	k = base.F64_mul(H, H)
	I = base.F64_add(base.F64_mul(base.F64_mul(H, k), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(base.F64_mul(k, base.F64_mul(k, k)), base.F64_add(base.F64_mul(k, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), H)
	goto h
a3:
	bj = float64(1)
	h = base.F64_mul(f, f)
	bk = base.F64_mul(h, float64(0.5))
	bl = base.F64_sub(bj, bk)
	bm = base.F64_mul(h, h)
	I = base.F64_add(bl, base.F64_add(base.F64_sub(base.F64_sub(bj, bl), bk), base.F64_sub(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(bm, bm), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(f, float64(0)))))
	goto h
Y:
	ab = 0
	ej = m.G1
	if ej == 2 {
		goto a6
	}
	aq = J
	b2 = ab
	b3 = ab
	b4 = ab
a7:
	er = m.G1
	if er == 2 {
		goto a8
	}
	aG = ab
a9:
	ey = m.G1
	if ey == 0 {
		goto ba
	}
	ad = b2
	ae = b3
	aI = b4
bb:
	eB = m.G1
	b6 = 0
	if base.B2i32(eB == b6)|base.B2i32(aG == b6) != 0 {
		goto bc
	}
	o = ad
bd:
	eE = m.G1
	if eE == 0 {
		goto be
	}
	aJ = ae
bf:
	eF = m.G1
	if eF == 0 {
		goto bg
	}
bh:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(aG == 1) != 0 {
		goto bi
	}
f:
	eJ = m.G1
	if eJ == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eT = m.G1
	if eT == 1 {
		v = aF
		t = J
		u = ap
		w = 4
		goto a
	}
	aK = cb
	goto Z
a6:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 20
	en = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(en)))
	cw = *(*float64)(unsafe.Add(a, uint32(ac)))
	eo = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	eq = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aq = cw
	b2 = eq
	b3 = eo
	b4 = ep
	goto a7
p:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = ca
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*float64)(unsafe.Add(a, uint32(af))) = aq
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aI
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 20
	cb = 0
	goto o
a8:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aG = ex
	goto a9
ba:
	ez = m.G0
	aH = ez - 16
	m.G0 = aH
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = b5
	eA = *(*int32)(unsafe.Add(a, _consts[94]))
	ad = b5
	ae = eA
	aI = aH
	goto bb
bc:
	m.StepsLeft = b - 1
	eC = Fn4431(m, ad, ae, 4, 20)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		b8 = ad
		b9 = ae
		ca = 0
		goto p
	}
	o = eC
	goto bd
be:
	*(*float64)(unsafe.Add(a, uint32(o+12))) = aq
	aJ = base.B2i32(o == 0)
	goto bf
bg:
	if aJ != 0 {
		goto f
	}
	if o&3 != 0 {
		goto f
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if eG&8 != 0 {
		goto f
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn8400(m, o)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eI = m.G1
	if eI == b7 {
		b8 = o
		b9 = aJ
		ca = b7
		goto p
	}
	goto f
bj:
	m.G0 = aI + 16
	cb = o
	goto o
aa:
	m.StepsLeft = b
	return aK
ac:
	eW = *(*int32)(unsafe.Add(a, _consts[93]))
	aL = eW
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3962(m, aL, 16909744, 0)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		v = aL
		t = bv
		u = bw
		w = 5
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6306(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, fI, fJ, fK, fL, fM, Y, fN, fO, fP, fQ, fR, fS, fT, bJ, aK int32
	var do, bK, bL, dp, bM, fU, fV, fW, fX, fY, fZ, f0, bN, f1, f2, dq int32
	var aL, bO, f3, dr, d, j, ds, dt, f, e, c, du, f4, f5, dv, k int32
	var F, g, f6, dw, aM, dx, aN, aj, aO, f7, dy, f8, f9, aP, ga, gb int32
	var p, dz, dA, gc, dB, ar, as, gd, dC, ge, gf, dD, gg, aQ, gh, dE int32
	var dF, gi, aR, dG, gj, dH, dI, bP, dJ, gk, dK, dL, bQ, aS, bR, gl int32
	var dM, aT, dN, Z, aU, gm, gn, aV, gp, aW, gq, L, gr, gs, gt, gu int32
	var gv, G, gw, gx, gy, gz, gA, gB, gC, gD, gE, l, at, bS, aX, bT int32
	var dO, dP, dQ, bU, gF, gG, gH, gI, gJ, gK, gL, bV, gM, gN, dR, gO int32
	var gP, gQ, dS, dT, gR, gS, aY, aZ, bW, bX, gT, dU, gU, gV, dV, gW int32
	var dW, gX, gY, dX, gZ, g0, g1, a0, bY, bZ, b0, g2, g3, dY, g4, dZ int32
	var g5, d0, d1, d2, d3, d4, g6, g7, g8, g9, ha, hb, H, hc, hd, he int32
	var hf, hg, ak, hh, hi, a1, hj, hk, hl, aa, hm, b1, b2, b3, d5, d6 int32
	var d7, d8, b4, au, b5, hn, d9, b6, ea, b7, b8, ab, ho, a2, eb, ec int32
	var ed, N, ee, a3, ac, hp, ef, hq, hr, a4, hs, ht, hu, O, hv, b9 int32
	var ca, cb, cc, cd, ce, hw, av, eg, eh, a5, ad, hx, ei, a6, a7, hy int32
	var ej, ek, el, a8, cf, hz, P, hA, hB, hC, hD, hE, I, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, n, aw, cg, a9, ch, em, en, eo, ci, hO int32
	var hP, hQ, hR, hS, hT, hU, cj, hV, hW, ep, hX, hY, hZ, eq, er, h0 int32
	var h1, ba, bb, ck, cl, h2, es, h3, h4, et, h5, eu, h6, h7, ev, h8 int32
	var h9, ia, bc, cm, cn, co, ib, ic, ew, id, ex, ie, ey, ez, eA, eB int32
	var eC, ig, ih, ii, ij, ik, il, J, im, in, io, ip, iq, ax, eD, ir int32
	var eE, is, eF, eG, al, eH, bd, ae, it, iu, be, iv, iw, ix, am, iy int32
	var an, cp, cq, eI, eJ, cr, cs, ct, cu, iz, bf, eK, eL, bg, bh, iA int32
	var eM, iB, bi, cv, iC, eN, cw, cx, bj, iD, iE, bk, iF, iG, iH, bl int32
	var iI, cy, cz, cA, eO, eP, eQ, cB, cC, cD, iJ, iK, cE, cF, cG, cH int32
	var cI, iL, iM, ay, eR, cJ, Q, af, iN, bm, cK, eS, eT, az, bn, cL int32
	var iO, iP, iQ, ag, iR, eU, eV, iS, bo, eW, cM, eX, eY, iT, ao, cN int32
	var eZ, cO, cP, e0, e1, e2, cQ, bp, cR, bq, e3, iU, cS, iV, iW, aA int32
	var br, aB, e4, iX, cT, e5, iY, e6, e7, e8, iZ, bs, e9, i0, fa, cU int32
	var i1, aC, bt, ap, cV, cW, cX, i2, i3, aD, bu, aE, fb, i4, cY, fc int32
	var i5, fd, fe, i6, bv, ff, i7, fg, cZ, c0, i8, c1, i9, fh, fi, c2 int32
	var fj, fk, c3, bw, ja, fl, fm, jb, fn, c4, jc, fo, jd, c5, c6, je int32
	var aF, c7, c8, jf, c9, da, bx, db, dc, dd, de, df, jg, fp, R, K int32
	var S, T, U, V, W, X, jh, fq, q, r, s, t, u, v, o, w int32
	var ji, by, fr, fs, ft, dg, fu, bz, fv, jj, jk, jl, dh, bA, bB, jm int32
	var bC, jn, jo, jp, jq, jr, aG, js, jt, ju, jv, jw, bD, bE, bF, aH int32
	var fw, jx, jy, jz, jA, jB, jC, jD, di, jE, jF, fx, jG, jH, aq, fy int32
	var jI, jJ, fz, fA, jK, jL, dj, jM, jN, jO, dk, dl, dm, jP, dn, jQ int32
	var jR, jS, fB, fC, fD, fE, fF, jT, jU, jV, jW, jX, jY, aI, jZ, j0 int32
	var j1, j2, j3, bG, bH, aJ, bI, fG, j4, fH, h, i, j5, x, y, z int32
	var A, B, C, D, E, j6, j7, j8, j9, ka, kb, ah, kc, kd, ke int32
	_ = jQ
	ai = 0
	fI = m.G1
	if fI == 2 {
		goto z
	}
	bJ = l0
	aK = l1
	do = ai
	bK = ai
	bL = ai
	dp = ai
	bM = ai
A:
	fU = m.G1
	if fU == 2 {
		goto B
	}
	bN = ai
C:
	f1 = m.G1
	if f1 == 0 {
		goto D
	}
	aL = do
	bO = dp
E:
	f3 = m.G1
	if f3 == 0 {
		goto F
	}
	dr = bL
G:
	d = bJ
	j = aK
	ds = aL
	dt = bK
	f = dr
	e = bN
	c = bO
	du = bM
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = m.G1
	if f4 == 0 {
		goto I
	}
	k = ds
	F = dt
	g = du
J:
	f6 = m.G1
	if f6 == 0 {
		goto K
	}
	aN = j
	aj = k
	aO = F
L:
	f7 = m.G1
	dy = 0
	if base.B2i32(f7 == dy)|base.B2i32(e == dy) != 0 {
		goto M
	}
	aP = aN
N:
	ga = m.G1
	if ga == 0 {
		goto O
	}
	p = aP
	dz = aj
	dA = aO
P:
	gc = m.G1
	if gc == 0 {
		goto Q
	}
	ar = dz
	as = dA
R:
	gd = m.G1
	if as != 0 {
		goto S
	}
	dC = 1
T:
	if dC != 0 {
		goto U
	}
	dF = ar
V:
	gi = m.G1
	if gi == 0 {
		goto W
	}
	dH = dF
	dI = as
X:
	bP = dH
	dJ = dI
Y:
	gk = m.G1
	if gk == 0 {
		goto Z
	}
	bQ = bP
	aS = dJ
	bR = f
aa:
	gl = m.G1
	if aS != 0 {
		goto ab
	}
	dM = 1
ac:
	if dM != 0 {
		goto ad
	}
	d8 = bQ
	b4 = aS
	au = bR
	b5 = g
ae:
	hn = m.G1
	if hn == 0 {
		goto af
	}
	b6 = p
	ea = d8
	b7 = b4
	b8 = au
	ab = b5
ag:
	ho = m.G1
	if ho == 0 {
		goto ah
	}
	ec = b6
	ed = ea
ai:
	N = ec
	ee = ed
	a3 = b7
	ac = b8
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = m.G1
	if hp == 0 {
		goto ak
	}
	a4 = ee
al:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(e == 4) != 0 {
		goto am
	}
	O = a4
an:
	hv = m.G1
	if hv == 0 {
		goto ao
	}
	cc = N
	cd = a3
	ce = ac
ap:
	hw = m.G1
	if hw == 0 {
		q = d
		r = cc
		s = O
		t = cd
		u = ce
		v = e
		o = c
		w = ab
		goto c
	}
	av = cc
	eg = O
	eh = cd
	a5 = ce
	ad = ab
aq:
	hx = m.G1
	if hx == 0 {
		goto ar
	}
	a6 = eg
	a7 = eh
as:
	hy = m.G1
	if hy == 0 {
		goto at
	}
	a8 = a6
	cf = a7
au:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(e == 5) != 0 {
		goto av
	}
aw:
	iq = m.G1
	if iq == 0 {
		h = a8
		i = c
		goto a
	}
	ax = a8
	eD = cf
ax:
	ir = m.G1
	if ir == 0 {
		goto ay
	}
	eF = av
	eG = eD
az:
	al = eF
	eH = ax
	bd = eG
	ae = a5
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = m.G1
	if it == 0 {
		goto aB
	}
	be = eH
aC:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(e == 6) != 0 {
		goto aD
	}
	am = be
aE:
	iy = m.G1
	if iy == 0 {
		goto aF
	}
	cr = al
	cs = am
	ct = bd
	cu = ae
aG:
	iz = m.G1
	if iz == 0 {
		R = d
		K = cr
		S = cs
		T = ct
		U = cu
		V = e
		W = c
		X = ad
		goto d
	}
	bf = cr
	eK = cs
	eL = ct
	bg = cu
	bh = ad
aH:
	iA = m.G1
	if iA == 0 {
		goto aI
	}
	bi = eK
	cv = eL
aJ:
	iC = m.G1
	if bi != 0 {
		goto aK
	}
	eN = 1
aL:
	if eN != 0 {
		goto aM
	}
	cB = bf
	cC = bi
	cD = cv
aN:
	iJ = m.G1
	if iJ == 0 {
		goto aO
	}
	cE = cB
	cF = cC
	cG = cD
	cH = bg
	cI = bh
aP:
	iL = m.G1
	if iL == 0 {
		goto aQ
	}
	ay = cE
	eR = cF
	cJ = cG
	Q = cH
	af = cI
aR:
	iN = m.G1
	if iN == 0 {
		goto aS
	}
	az = ay
	bn = eR
	cL = cJ
aT:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(e == 8) != 0 {
		goto aU
	}
	ag = bn
aV:
	iR = m.G1
	if iR == 0 {
		goto aW
	}
	bo = az
	eW = ag
	cM = cL
	eX = Q
	eY = af
aX:
	iT = m.G1
	if iT == 0 {
		goto aY
	}
	c9 = d
	da = bo
	bx = eW
	db = cM
	dc = eX
	dd = e
	de = c
	df = eY
j:
	jg = m.G1
	if jg != 0 {
		goto aZ
	}
	fp = bx
a0:
	R = c9
	K = fp
	S = bx
	T = db
	U = dc
	V = dd
	W = de
	X = df
d:
	jh = m.G1
	if K != 0 {
		goto a1
	}
	fq = 1
a2:
	if fq == 0 {
		d = R
		j = K
		ds = S
		dt = T
		f = U
		e = V
		c = W
		du = X
		goto H
	}
	q = R
	r = K
	s = S
	t = T
	u = U
	v = V
	o = W
	w = X
c:
	ji = m.G1
	if ji == 0 {
		goto a3
	}
	by = q
	fr = r
	fs = s
	ft = t
	dg = u
	fu = v
	bz = o
	fv = w
a4:
	jj = m.G1
	if jj == 0 {
		goto a5
	}
	dh = by
	bA = fr
	bB = fs
a6:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(fu == 9) != 0 {
		goto a7
	}
a8:
	j3 = m.G1
	if j3 == 0 {
		h = bB
		i = bz
		goto a
	}
	bG = bA
	bH = bB
	aJ = dg
	bI = bz
g:
	if aJ != 0 {
		goto a9
	}
	fG = bG
ba:
	j4 = m.G1
	if j4 != 0 {
		goto bb
	}
	fH = fG
bc:
	h = fH
	i = bI
a:
	j5 = m.G1
	if j5 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 28
	fM = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(Y)))
	fO = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	fS = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	fT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bJ = fN
	aK = fT
	do = fO
	bK = fP
	bL = fQ
	dp = fR
	bM = fS
	goto A
b:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = E
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = D
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 28
	m.StepsLeft = b
	return 0
B:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	bN = f0
	goto C
D:
	f2 = m.G0
	dq = f2 - 16
	m.G0 = dq
	aL = base.B2i32(aK == 0)
	bO = dq
	goto E
F:
	if aL != 0 {
		by = bJ
		fr = aK
		fs = aL
		ft = bK
		dg = bL
		fu = bN
		bz = bO
		fv = bM
		goto a4
	}
	dr = 0
	goto G
I:
	f5 = *(*int32)(unsafe.Add(a, uint32(j)))
	dv = int32(uint32(f5)>>8) & 127
	k = 0
	F = dv
	g = dv - 1
	goto J
K:
	switch g {
	case 0:
		bf = j
		eK = k
		eL = F
		bg = f
		bh = g
		goto aH
	case 1, 2:
		ay = j
		eR = k
		cJ = F
		Q = f
		af = g
		goto aR
	case 3, 4:
		b6 = j
		ea = k
		b7 = F
		b8 = f
		ab = g
		goto ag
	case 5:
		av = j
		eg = k
		eh = F
		a5 = f
		ad = g
		goto aq
	default:
		h = k
		i = c
		goto a
	case 13, 14, 15, 16, 45:
		bG = j
		bH = k
		aJ = f
		bI = c
		goto g
	case 17:
		cE = j
		cF = k
		cG = F
		cH = f
		cI = g
		goto aP
	case 18:
		p = j
		dz = k
		dA = F
		goto P
	case 20:
	case 23, 24, 25:
		bo = j
		eW = k
		cM = F
		eX = f
		eY = g
		goto aX
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aM = *(*int32)(unsafe.Add(a, uint32(j+24)))
	dx = base.B2i32(aM == 0)
	if aM == 0 {
		c9 = d
		da = aM
		bx = dw
		db = dx
		dc = f
		dd = e
		de = c
		df = g
		goto j
	}
	aN = aM
	aj = dw
	aO = dx
	goto L
M:
	m.StepsLeft = b - 1
	f8 = Fn6306(m, d, aN)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		x = d
		y = aN
		z = aj
		A = aO
		B = f
		C = c
		D = g
		E = 0
		goto b
	}
	aP = f8
	goto N
O:
	gb = base.B2i32(aP == 0)
	if aP == 0 {
		c9 = d
		da = gb
		bx = aj
		db = aO
		dc = f
		dd = e
		de = c
		df = g
		goto j
	}
	bG = aj
	bH = aj
	aJ = f
	bI = c
	goto g
Q:
	dB = *(*int32)(unsafe.Add(a, uint32(p+24)))
	ar = dB
	as = base.B2i32(dB == 0)
	goto R
S:
	dC = gd
	goto T
U:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(e == 1) != 0 {
		goto be
	}
	aQ = ar
bf:
	gh = m.G1
	if aQ != 0 {
		goto bg
	}
	dE = 1
bh:
	if dE == 0 {
		bP = aQ
		dJ = as
		goto Y
	}
	dF = aQ
	goto V
be:
	m.StepsLeft = b - 1
	gf = Fn6306(m, d, ar)
	a = m.M
	b = m.StepsLeft
	dD = 1
	gg = m.G1
	if gg == dD {
		x = d
		y = p
		z = ar
		A = as
		B = f
		C = c
		D = g
		E = dD
		goto b
	}
	aQ = gf
	goto bf
bg:
	dE = gh
	goto bh
W:
	aR = 0
	dG = *(*int32)(unsafe.Add(a, uint32(p+32)))
	gj = base.B2i32(dG == aR)
	if dG == aR {
		h = aR
		i = c
		goto a
	}
	dH = aR
	dI = gj
	goto X
Z:
	if f != 0 {
		goto bi
	}
	dK = bP
bj:
	dL = *(*int32)(unsafe.Add(a, uint32(p+28)))
	bQ = dL
	aS = base.B2i32(dL == 0)
	bR = dK
	goto aa
bi:
	dK = f
	goto bj
ab:
	dM = gl
	goto ac
ad:
	aT = bQ
	dN = aS
	Z = bR
	aU = g
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = m.G1
	if gm == 0 {
		goto bl
	}
	aV = dN
bm:
	gp = m.G1
	if gp == 0 {
		goto bn
	}
	aW = aT
bo:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(e == 2) != 0 {
		goto bp
	}
bq:
	hg = m.G1
	if hg == 0 {
		h = aW
		i = c
		goto a
	}
	ak = aW
br:
	hh = m.G1
	if hh == 0 {
		goto bs
	}
	a1 = aV
bt:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(e == 3) != 0 {
		goto bu
	}
	aa = a1
bv:
	hm = m.G1
	if hm == 0 {
		goto bw
	}
	d5 = ak
	d6 = Z
	d7 = aU
bx:
	d8 = d5
	b4 = aa
	au = d6
	b5 = d7
	goto ae
bl:
	gn = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = base.B2i32(gn&32512 == 5120)
	goto bm
bn:
	if aV != 0 {
		ak = aT
		goto br
	}
	aW = 0
	goto bo
bp:
	L = 0
	gr = m.G1
	if gr == 2 {
		goto by
	}
	l = d
	at = L
	bS = 16884807
	aX = L
	bT = L
	dO = L
	dP = L
	dQ = L
	bU = L
bz:
	gF = m.G1
	if gF == 2 {
		goto bA
	}
	bV = L
bB:
	gM = m.G1
	if gM == 0 {
		goto bC
	}
	aY = at
	aZ = dO
	bW = dP
	bX = dQ
bD:
	gT = m.G1
	dU = 0
	if base.B2i32(gT == dU)|base.B2i32(bV == dU) != 0 {
		goto bE
	}
	dV = aY
bF:
	gW = m.G1
	if gW == 0 {
		goto bG
	}
	a0 = l
	bY = dV
	bZ = bT
	b0 = bU
bH:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(bV == 1) != 0 {
		goto bI
	}
	dZ = a0
bJ:
	g5 = m.G1
	if g5 == 0 {
		goto bK
	}
k:
	hf = m.G1
	if hf == 1 {
		x = d
		y = p
		z = aW
		A = aV
		B = Z
		C = c
		D = aU
		E = 2
		goto b
	}
	goto bq
by:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 36
	gv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(G)))
	gx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(G)+20))
	gB = *(*int32)(unsafe.Add(a, uint32(G)+24))
	gC = *(*int32)(unsafe.Add(a, uint32(G)+28))
	gD = *(*int32)(unsafe.Add(a, uint32(G)+32))
	gE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l = gw
	at = gE
	bS = gx
	aX = gy
	bT = gz
	dO = gA
	dP = gB
	dQ = gC
	bU = gD
	goto bz
l:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = d4
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d0
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = d2
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aZ
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = bW
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = bX
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = d3
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 36
	goto k
bA:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	bV = gL
	goto bB
bC:
	gN = m.G0
	dR = gN - 16
	m.G0 = dR
	if at != 0 {
		goto bL
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l+40)))
	gQ = *(*int32)(unsafe.Add(a, uint32(l+36)))
	dS = gP - gQ
	dT = l + 144
bM:
	gR = *(*int32)(unsafe.Add(a, uint32(dT)))
	gS = *(*int32)(unsafe.Add(a, uint32(l+180)))
	aY = gS
	aZ = dR
	bW = dS
	bX = gR
	goto bD
bL:
	gO = *(*int32)(unsafe.Add(a, uint32(at+12)))
	dS = gO
	dT = at + 8
	goto bM
bE:
	m.StepsLeft = b - 1
	gU = Fn5001(m, aY)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		d0 = l
		d1 = aY
		d2 = bT
		d3 = bU
		d4 = 0
		goto l
	}
	dV = gU
	goto bF
bG:
	dW = l + 240
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(dW))))
	gY = gX | 4096
	*(*uint16)(unsafe.Add(a, uint32(dW))) = uint16(gY)
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = aX
	dX = l + 260
	gZ = *(*int32)(unsafe.Add(a, uint32(dX)))
	g0 = *(*int32)(unsafe.Add(a, uint32(l+152)))
	g1 = *(*int32)(unsafe.Add(a, uint32(l+156)))
	a0 = g1
	bY = dX
	bZ = gZ
	b0 = g0
	goto bH
bI:
	m.StepsLeft = b - 1
	g3 = Fn3961(m, bZ, b0, bX, bW, a0, bS, aX)
	a = m.M
	b = m.StepsLeft
	dY = 1
	g4 = m.G1
	if g4 == dY {
		d0 = a0
		d1 = bY
		d2 = bZ
		d3 = b0
		d4 = dY
		goto l
	}
	dZ = g3
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(bY))) = dZ
	m.G0 = aZ + 16
	goto k
bs:
	hi = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	a1 = hi
	goto bt
bu:
	m.StepsLeft = b - 1
	hk = Fn6306(m, d, a1)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		x = d
		y = p
		z = ak
		A = a1
		B = Z
		C = c
		D = aU
		E = 3
		goto b
	}
	aa = hk
	goto bv
bw:
	b1 = base.B2i32(aa == 0)
	if aa == 0 {
		q = d
		r = p
		s = ak
		t = aa
		u = Z
		v = e
		o = c
		w = b1
		goto c
	}
	if Z != 0 {
		goto bN
	}
	b2 = aa
bO:
	b3 = *(*int32)(unsafe.Add(a, uint32(ak+36)))
	if b3 != 0 {
		aT = b3
		dN = aa
		Z = b2
		aU = b1
		goto bk
	}
	d5 = b3
	d6 = b2
	d7 = b1
	goto bx
bN:
	b2 = Z
	goto bO
af:
	d9 = *(*int32)(unsafe.Add(a, uint32(p+32)))
	if d9 != 0 {
		R = d
		K = d9
		S = au
		T = b4
		U = au
		V = e
		W = c
		X = b5
		goto d
	}
	h = au
	i = c
	goto a
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(b6+28)))
	eb = base.B2i32(a2 == 0)
	if a2 == 0 {
		q = d
		r = a2
		s = eb
		t = b7
		u = b8
		v = e
		o = c
		w = ab
		goto c
	}
	ec = a2
	ed = eb
	goto ai
ak:
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	hq = base.B2i32(ef&32512 != 1792)
	if ef&32512 != 1792 {
		R = d
		K = N
		S = hq
		T = a3
		U = ac
		V = e
		W = c
		X = ab
		goto d
	}
	hr = *(*int32)(unsafe.Add(a, uint32(N+28)))
	a4 = hr
	goto al
am:
	m.StepsLeft = b - 1
	ht = Fn6306(m, d, a4)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		x = d
		y = N
		z = a4
		A = a3
		B = ac
		C = c
		D = ab
		E = 4
		goto b
	}
	O = ht
	goto an
ao:
	b9 = base.B2i32(O == 0)
	if O == 0 {
		q = d
		r = N
		s = O
		t = b9
		u = ac
		v = e
		o = c
		w = ab
		goto c
	}
	if ac != 0 {
		goto bP
	}
	ca = O
bQ:
	cb = *(*int32)(unsafe.Add(a, uint32(N+32)))
	if cb != 0 {
		N = cb
		ee = O
		a3 = b9
		ac = ca
		goto aj
	}
	cc = cb
	cd = b9
	ce = ca
	goto ap
bP:
	ca = ac
	goto bQ
ar:
	ei = *(*int32)(unsafe.Add(a, uint32(av+28)))
	a6 = ei
	a7 = base.B2i32(ei == 0)
	goto as
at:
	if a7 == 0 {
		goto bR
	}
	el = a7
bS:
	a8 = 0
	cf = el
	goto au
bR:
	ej = *(*int32)(unsafe.Add(a, uint32(a6)))
	ek = base.B2i32(ej&32512 == 2048)
	if ej&32512 == 2048 {
		ax = a6
		eD = ek
		goto ax
	}
	el = ek
	goto bS
av:
	P = 0
	hA = m.G1
	if hA == 2 {
		goto bT
	}
	n = d
	aw = P
	cg = 16884807
	a9 = P
	ch = P
	em = P
	en = P
	eo = P
	ci = P
bU:
	hO = m.G1
	if hO == 2 {
		goto bV
	}
	cj = P
bW:
	hV = m.G1
	if hV == 0 {
		goto bX
	}
	ba = aw
	bb = em
	ck = en
	cl = eo
bY:
	h2 = m.G1
	es = 0
	if base.B2i32(h2 == es)|base.B2i32(cj == es) != 0 {
		goto bZ
	}
	et = ba
b0:
	h5 = m.G1
	if h5 == 0 {
		goto b1
	}
	bc = n
	cm = et
	cn = ch
	co = ci
b2:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(cj == 1) != 0 {
		goto b3
	}
	ex = bc
b4:
	ie = m.G1
	if ie == 0 {
		goto b5
	}
m:
	ip = m.G1
	if ip == 1 {
		x = d
		y = av
		z = a8
		A = cf
		B = a5
		C = c
		D = ad
		E = 5
		goto b
	}
	goto aw
bT:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 36
	hE = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(I)))
	hG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(I)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(I)+24))
	hL = *(*int32)(unsafe.Add(a, uint32(I)+28))
	hM = *(*int32)(unsafe.Add(a, uint32(I)+32))
	hN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = hF
	aw = hN
	cg = hG
	a9 = hH
	ch = hI
	em = hJ
	en = hK
	eo = hL
	ci = hM
	goto bU
n:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = eC
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ey
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = eA
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = ck
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = cl
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = eB
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 36
	goto m
bV:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	cj = hU
	goto bW
bX:
	hW = m.G0
	ep = hW - 16
	m.G0 = ep
	if aw != 0 {
		goto b6
	}
	hY = *(*int32)(unsafe.Add(a, uint32(n+40)))
	hZ = *(*int32)(unsafe.Add(a, uint32(n+36)))
	eq = hY - hZ
	er = n + 144
b7:
	h0 = *(*int32)(unsafe.Add(a, uint32(er)))
	h1 = *(*int32)(unsafe.Add(a, uint32(n+180)))
	ba = h1
	bb = ep
	ck = eq
	cl = h0
	goto bY
b6:
	hX = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	eq = hX
	er = aw + 8
	goto b7
bZ:
	m.StepsLeft = b - 1
	h3 = Fn5001(m, ba)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		ey = n
		ez = ba
		eA = ch
		eB = ci
		eC = 0
		goto n
	}
	et = h3
	goto b0
b1:
	eu = n + 240
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(eu))))
	h7 = h6 | 4096
	*(*uint16)(unsafe.Add(a, uint32(eu))) = uint16(h7)
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = a9
	ev = n + 260
	h8 = *(*int32)(unsafe.Add(a, uint32(ev)))
	h9 = *(*int32)(unsafe.Add(a, uint32(n+152)))
	ia = *(*int32)(unsafe.Add(a, uint32(n+156)))
	bc = ia
	cm = ev
	cn = h8
	co = h9
	goto b2
b3:
	m.StepsLeft = b - 1
	ic = Fn3961(m, cn, co, cl, ck, bc, cg, a9)
	a = m.M
	b = m.StepsLeft
	ew = 1
	id = m.G1
	if id == ew {
		ey = bc
		ez = cm
		eA = cn
		eB = co
		eC = ew
		goto n
	}
	ex = ic
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(cm))) = ex
	m.G0 = bb + 16
	goto m
ay:
	eE = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	is = base.B2i32(eE == 0)
	if eE == 0 {
		bG = av
		bH = ax
		aJ = a5
		bI = c
		goto g
	}
	eF = ax
	eG = is
	goto az
aB:
	iu = *(*int32)(unsafe.Add(a, uint32(al+28)))
	be = iu
	goto aC
aD:
	m.StepsLeft = b - 1
	iw = Fn6306(m, d, be)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		x = d
		y = al
		z = be
		A = bd
		B = ae
		C = c
		D = ad
		E = 6
		goto b
	}
	am = iw
	goto aE
aF:
	if am == 0 {
		q = d
		r = al
		s = am
		t = bd
		u = ae
		v = e
		o = c
		w = ad
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(al+32)))
	cp = base.B2i32(an == 0)
	if an == 0 {
		q = d
		r = an
		s = am
		t = cp
		u = ae
		v = e
		o = c
		w = ad
		goto c
	}
	if ae != 0 {
		goto b8
	}
	cq = am
b9:
	eI = *(*int32)(unsafe.Add(a, uint32(an)))
	eJ = base.B2i32(eI&32512 == 2048)
	if eI&32512 == 2048 {
		al = an
		eH = eJ
		bd = cp
		ae = cq
		goto aA
	}
	cr = an
	cs = eJ
	ct = cp
	cu = cq
	goto aG
b8:
	cq = ae
	goto b9
aI:
	eM = bf + 32
	iB = *(*int32)(unsafe.Add(a, uint32(eM)))
	bi = base.B2i32(iB == 0)
	cv = eM
	goto aJ
aK:
	eN = iC
	goto aL
aM:
	cw = bf
	cx = bi
	bj = cv
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = m.G1
	if iD == 0 {
		goto cb
	}
	bk = cw
cc:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 7) != 0 {
		goto cd
	}
	bl = cx
ce:
	iI = m.G1
	if iI == 0 {
		goto cf
	}
	eO = bk
	eP = bl
	eQ = bj
cg:
	cB = eO
	cC = eP
	cD = eQ
	goto aN
cb:
	iE = *(*int32)(unsafe.Add(a, uint32(cw+24)))
	bk = iE
	goto cc
cd:
	m.StepsLeft = b - 1
	iG = Fn6306(m, d, bk)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		x = d
		y = bk
		z = cx
		A = bj
		B = bg
		C = c
		D = bh
		E = 7
		goto b
	}
	bl = iG
	goto ce
cf:
	if bl != 0 {
		h = bl
		i = c
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bj)))
	cz = cy + 32
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA != 0 {
		cw = cy
		cx = cA
		bj = cz
		goto ca
	}
	eO = cy
	eP = cA
	eQ = cz
	goto cg
aO:
	iK = *(*int32)(unsafe.Add(a, uint32(cB+24)))
	R = d
	K = iK
	S = cC
	T = cD
	U = bg
	V = e
	W = c
	X = bh
	goto d
aQ:
	iM = *(*int32)(unsafe.Add(a, uint32(cE+24)))
	R = d
	K = iM
	S = cF
	T = cG
	U = cH
	V = e
	W = c
	X = cI
	goto d
aS:
	bm = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if bm == 0 {
		q = d
		r = ay
		s = bm
		t = cJ
		u = Q
		v = e
		o = c
		w = af
		goto c
	}
	cK = ay + 32
	eS = *(*int32)(unsafe.Add(a, uint32(cK)))
	eT = base.B2i32(eS == 0)
	if eS == 0 {
		q = d
		r = cK
		s = bm
		t = eT
		u = Q
		v = e
		o = c
		w = af
		goto c
	}
	az = cK
	bn = bm
	cL = eT
	goto aT
aU:
	m.StepsLeft = b - 1
	iP = Fn6306(m, d, bn)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		x = d
		y = az
		z = bn
		A = cL
		B = Q
		C = c
		D = af
		E = 8
		goto b
	}
	ag = iP
	goto aV
aW:
	eU = base.B2i32(ag == 0)
	if ag == 0 {
		q = d
		r = az
		s = ag
		t = eU
		u = Q
		v = e
		o = c
		w = af
		goto c
	}
	if Q != 0 {
		goto ch
	}
	eV = ag
ci:
	iS = *(*int32)(unsafe.Add(a, uint32(az)))
	R = d
	K = iS
	S = ag
	T = eU
	U = eV
	V = e
	W = c
	X = af
	goto d
ch:
	eV = Q
	goto ci
aY:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	switch cM - 25 {
	case 0:
		goto cj
	case 1:
		goto ck
	default:
		h = ao
		i = c
		goto a
	}
o:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c8 == 0 {
		h = ao
		i = c
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = jf | -2147483648
	h = ao
	i = c
	goto a
ck:
	ap = *(*int32)(unsafe.Add(a, uint32(bo+24)))
	cV = c + 12
	cW = *(*int32)(unsafe.Add(a, uint32(d+128)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+4)))
	if 2 <= uint32(cX) {
		goto cl
	}
	fh = cX
cm:
	fi = 0
	if fh != 1 {
		aF = fi
		goto e
	}
	if uint32(ap) < 3904 {
		goto p
	}
	if ap&14 != 0 {
		goto p
	}
	if 4294967285 < uint32(int32(uint32(ap)>>4)-253) {
		aF = fi
		goto e
	}
p:
	c2 = 0
	fj = *(*int32)(unsafe.Add(a, uint32(d+236)))
	if fj == c2 {
		c5 = c2
		goto q
	}
	fk = fj
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = 4
	bw = *(*int32)(unsafe.Add(a, uint32(fk+c3)))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(bw+84))))
	fl = ja & 31
	if base.B2i32(uint32(c3) <= uint32(fl-c3))&base.B2i32(fl != 2) != 0 {
		c5 = c2
		goto q
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	if fm == 0 {
		goto r
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bw+24)))
	fn = fm
	c4 = jb
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c4)))
	if ap != jc {
		goto cp
	}
	c5 = 1
q:
	c7 = c5
s:
	if c7 == 0 {
		h = ao
		i = c
		goto a
	}
	goto o
cj:
	cN = *(*int32)(unsafe.Add(a, uint32(bo+24)))
	eZ = c + 12
	cO = 0
	cP = *(*int32)(unsafe.Add(a, uint32(d+128)))
	e0 = *(*int32)(unsafe.Add(a, uint32(cP)))
	e1 = *(*int32)(unsafe.Add(a, uint32(cP+8)))
	e2 = *(*int32)(unsafe.Add(a, uint32(cP+4)))
	if e2 == cO {
		goto cq
	}
	cQ = e0
	bp = e1
	cR = e2
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(cR+12)))
	if 2 <= uint32(bq) {
		goto cs
	}
	if bq != 1 {
		aA = cQ
		br = bp
		aB = cR
		goto h
	}
	iV = *(*int32)(unsafe.Add(a, uint32(d+236)))
	m.StepsLeft = b - 1
	iW = Fn5400(m, cN, iV)
	a = m.M
	b = m.StepsLeft
	bt = iW
i:
	if bt != 0 {
		goto o
	}
	h = ao
	i = c
	goto a
h:
	if uint32(aA) < 2 {
		goto t
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if e4 <= 0 {
		goto t
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aA)))
	cT = iX
	e5 = e4
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cN == iY {
		goto cu
	}
	e6 = e5 - 1
	if e6 != 0 {
		cT = cT + 4
		e5 = e6
		goto ct
	}
t:
	e7 = 0
	if uint32(aB) < 2 {
		aC = e7
		goto f
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if e8 <= 0 {
		aC = e7
		goto f
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	bs = 0
	e9 = e8
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bs+iZ)))
	if i0 == cN {
		goto cw
	}
	fa = e9 - 1
	if fa != 0 {
		bs = bs + 4
		e9 = fa
		goto cv
	}
	bt = 0
	goto i
cq:
	aA = e0
	br = e1
	aB = cO
	goto h
cs:
	e3 = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	if bp != 0 {
		goto cx
	}
	cS = 0
cy:
	if bq != 0 {
		cQ = e3
		bp = cS
		cR = bq
		goto cr
	}
	aA = e3
	br = cS
	aB = cO
	goto h
cx:
	iU = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	cS = iU
	goto cy
cu:
	bt = 1
	goto i
f:
	bt = aC
	goto i
cw:
	cU = 1
	if eZ == 0 {
		aC = cU
		goto f
	}
	if br == 0 {
		aC = cU
		goto f
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = i1 + bs
	aC = cU
	goto f
e:
	c7 = aF
	goto s
cz:
	c6 = 1
	if cV == 0 {
		aF = c6
		goto e
	}
	if aD == 0 {
		aF = c6
		goto e
	}
	je = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = je + bv
	aF = c6
	goto e
cl:
	i2 = *(*int32)(unsafe.Add(a, uint32(cW+8)))
	i3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	aD = i2
	bu = cX
	aE = i3
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aE) < 2 {
		goto u
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if fb <= 0 {
		goto u
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	cY = i4
	fc = fb
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if ap == i5 {
		goto cC
	}
	fd = fc - 1
	if fd != 0 {
		cY = cY + 4
		fc = fd
		goto cB
	}
u:
	fe = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	if 0 < fe {
		goto cD
	}
cE:
	cZ = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	c0 = 0
	if cV == c0 {
		c1 = c0
		goto v
	}
	if aD == 0 {
		c1 = c0
		goto v
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	c1 = i8
v:
	i9 = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	if 1 < uint32(cZ) {
		aD = c1
		bu = cZ
		aE = i9
		goto cA
	}
	fh = cZ
	goto cm
cC:
	c7 = 1
	goto s
cD:
	i6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = 0
	ff = fe
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bv+i6)))
	if i7 == ap {
		goto cz
	}
	fg = ff - 1
	if fg != 0 {
		bv = bv + 4
		ff = fg
		goto cF
	}
	goto cE
r:
	jd = *(*int32)(unsafe.Add(a, uint32(bw+104)))
	fk = jd
	goto cn
cp:
	fo = fn - 1
	if fo != 0 {
		fn = fo
		c4 = c4 + 4
		goto co
	}
	goto r
aZ:
	fp = da
	goto a0
a1:
	fq = jh
	goto a2
a3:
	h = 0
	i = o
	goto a
a5:
	jk = *(*int32)(unsafe.Add(a, uint32(by+148)))
	jl = *(*int32)(unsafe.Add(a, uint32(by+144)))
	dh = jl
	bA = jk
	bB = 0
	goto a6
a7:
	bC = 0
	jn = m.G1
	if jn == 2 {
		goto cG
	}
	bD = bA
	bE = dh
	bF = 16842431
	aH = bC
	fw = bC
cH:
	jx = m.G1
	if jx == 2 {
		goto cI
	}
	di = bC
cJ:
	jE = m.G1
	if jE == 0 {
		goto cK
	}
	aq = fw
	fy = bC
cL:
	jI = m.G1
	if jI == 0 {
		goto cM
	}
cN:
	jJ = m.G1
	fz = 0
	if base.B2i32(jJ == fz)|base.B2i32(di == fz) != 0 {
		goto cO
	}
	dj = aH
cP:
	jM = m.G1
	if jM == 0 {
		goto cQ
	}
	dk = bD
	dl = bE
	dm = bF
cR:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(di == 1) != 0 {
		goto cS
	}
w:
	jS = m.G1
	if jS == 0 {
		goto cT
	}
x:
	j2 = m.G1
	if j2 == 1 {
		x = dh
		y = bA
		z = bB
		A = ft
		B = dg
		C = bz
		D = fv
		E = 9
		goto b
	}
	goto a8
cG:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 20
	jr = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(aG)))
	jt = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	jw = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	bD = js
	bE = jt
	bF = ju
	aH = jv
	fw = jw
	goto cH
y:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = fF
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = fB
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = fD
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = aq
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 20
	goto x
cI:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	di = jD
	goto cJ
cK:
	jF = m.G0
	fx = jF - 16
	m.G0 = fx
	m.StepsLeft = b - 1
	jG = Fn8697(m)
	a = m.M
	b = m.StepsLeft
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	aq = fx
	fy = base.B2i32(jH&-3 == 0)
	goto cL
cM:
	if fy != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aH
	goto cN
cO:
	fA = 0
	m.StepsLeft = b - 1
	jK = Fn3969(m, fA, bD, bE, bF, aH)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		fB = bD
		fC = bE
		fD = bF
		fE = aH
		fF = fA
		goto y
	}
	dj = jK
	goto cP
cQ:
	jN = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = dj
	jO = *(*int32)(unsafe.Add(a, _consts[2]))
	dk = jO
	dl = aq + 12
	dm = jN
	goto cR
cS:
	dn = 1
	m.StepsLeft = b - 1
	jQ = Fn8681(m, dm, dk, dn, dl)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == dn {
		fB = dk
		fC = dl
		fD = dm
		fE = dj
		fF = dn
		goto y
	}
	goto w
cT:
	m.G0 = aq + 16
	goto x
a9:
	fG = aJ
	goto ba
bb:
	fH = bH
	goto bc
bd:
	m.G0 = i + 16
	m.StepsLeft = b
	return h
}
func Fn6354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b1, b2, b3, b4, b5, h, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, b, G, an, A, W, bi, bj, H, l, i, bk, k, ci int32
	var cj, ck, cl, cm, cn, co, n, cp, bl, aK, aL, I, X, Y, aM, cq int32
	var cr, cs, ct, cu, cv, B, ao, J, K, L, cw, bm, aN, cx, cy, cz int32
	var cA, cB, aO, cC, cD, cE, ap, aP, bn, cF, cG, cH, cI, cJ, cK, cL int32
	var bo, cM, cN, N, cO, bp, cP, cQ, aQ, cR, cS, cT, cU, cV, cW, cX int32
	var aR, cY, cZ, c0, bq, c1, Z, c2, c3, aq, c4, c5, br, c6, f, c7 int32
	var aS, aT, c8, bs, bt, bu, bv, aU, bw, aa, c9, da, db, dc, dd, de int32
	var C, ar, O, ab, P, df, aV, dg, dh, di, dj, dk, aW, dl, dm, dn int32
	var as, aX, bx, do, dp, dq, dr, ds, dt, du, by, dv, dw, Q, dx, bz int32
	var dy, dz, aY, dA, dB, dC, dD, dE, dF, dG, aZ, dH, dI, dJ, bA, dK int32
	var ac, dL, dM, at, dN, dO, dP, g, dQ, a0, a1, dR, bB, bC, bD, ad int32
	var ae, bE, bF, bG, dS, dT, dU, dV, dW, dX, D, au, R, E, S, dY int32
	var a2, dZ, d0, d1, d2, d3, a3, d4, d5, d6, av, a4, bH, d7, d8, d9 int32
	var ea, eb, ec, ed, bI, ee, ef, T, eg, bJ, eh, ei, a5, ej, ek, el int32
	var em, en, eo, ep, a6, eq, er, es, bK, et, af, eu, ev, aw, ew, ex int32
	var ey, d, ez, a7, a8, eA, bL, ag, bM, ah, ai, bN, aj, bO, bP, eB int32
	var eC, eD, eE, eF, eG, ax, F, U, ak, al, eH, a9, eI, eJ, eK, eL int32
	var eM, ba, eN, eO, eP, ay, bb, bQ, eQ, eR, eS, eT, eU, eV, eW, bR int32
	var eX, eY, V, eZ, bS, e0, e1, bc, e2, e3, e4, e5, e6, e7, e8, bd int32
	var e9, fa, fb, bT, fc, az, fd, fe, aA, ff, fg, fh, e, fi, bU, be int32
	var bf, fj, bV, bW, aB, am, aC, aD, aE, aF, aG, aH, aI, aJ, fk, fl int32
	var fm, bg, fn, fo, bh, fp, fq, fr, fs, o, p, q, r, s, t, u int32
	var v, w, x, y, ft, fu, fv, fw, fx, fy, j, fz, fA, fB int32
	var bX, bY, bZ, b0 int64
	_ = fq
	z = 0
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	b = l0
	G = l1
	an = l2
	A = l3
	W = l4
	bi = z
	bj = z
	H = z
	l = z
	i = z
	bk = z
	k = z
m:
	ci = m.G1
	if ci == 2 {
		goto n
	}
	n = z
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	I = an
	X = bi
	Y = bj
	aM = bk
q:
	cq = m.G1
	if cq == 0 {
		goto r
	}
	B = G
	ao = I
	J = W
	K = X
	L = Y
s:
	cw = m.G1
	bm = 0
	if base.B2i32(cw == bm)|base.B2i32(n == bm) != 0 {
		goto t
	}
	Z = H
u:
	c2 = m.G1
	if c2 == 0 {
		goto v
	}
	aq = ao
w:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
	f = aq
y:
	c7 = m.G1
	if c7 == 0 {
		goto z
	}
	bt = B
	bu = f
	bv = J
	aU = K
	bw = L
	aa = Z
A:
	c9 = m.G1
	if c9 == 0 {
		goto B
	}
	C = bt
	ar = bu
	O = A
	ab = bv
	P = bw
C:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(n == 2) != 0 {
		goto D
	}
	ac = aU
E:
	dL = m.G1
	if dL == 0 {
		goto F
	}
	at = ar
G:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
	g = at
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	bC = C
	bD = g
	ad = O
	ae = ab
	bE = ac
	bF = P
	bG = aa
K:
	dS = m.G1
	if dS == 0 {
		goto L
	}
	D = bC
	au = bD
	R = bE
	E = bF
	S = bG
M:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
	af = l
O:
	eu = m.G1
	if eu == 0 {
		goto P
	}
	aw = au
Q:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(n == 5) != 0 {
		goto R
	}
	d = aw
S:
	ez = m.G1
	if ez == 0 {
		goto T
	}
	ag = D
	bM = d
	ah = ad
	ai = ae
	bN = R
	aj = E
	bO = S
	bP = af
U:
	eB = m.G1
	if eB == 0 {
		goto V
	}
	ax = bM
	F = bN
	U = bO
	ak = bP
	al = k
W:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(n == 6) != 0 {
		goto X
	}
	az = i
Y:
	fd = m.G1
	if fd == 0 {
		goto Z
	}
	aA = ax
aa:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(n == 7) != 0 {
		goto ab
	}
	e = aA
ac:
	fi = m.G1
	if fi == 0 {
		goto ad
	}
	bV = ag
	bW = ah
ae:
	aB = bV
	am = e
	aC = bW
	aD = ai
	aE = F
	aF = aj
	aG = U
	aH = ak
	aI = az
	aJ = al
b:
	fk = m.G1
	if fk == 0 {
		goto af
	}
	bg = aB
ag:
	fn = m.G1
	if fn == 0 {
		goto ah
	}
	bh = bg
ai:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(n == 8) != 0 {
		goto aj
	}
c:
	fs = m.G1
	if fs == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 48
	b5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = b6
	G = ch
	an = b7
	A = b8
	W = b9
	bi = ca
	bj = cb
	H = cc
	l = cd
	i = cg
	bk = ce
	k = cf
	goto m
a:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = y
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aM
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = w
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 48
	m.StepsLeft = c
	return 0
n:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	n = co
	goto o
p:
	bl = an & 1
	if bl != 0 {
		goto al
	}
	aK = G
am:
	if 2 <= uint32(an) {
		goto an
	}
	aL = aK
ao:
	I = aL - 314
	X = aK
	Y = bl
	aM = aL
	goto q
al:
	aK = 316
	goto am
an:
	aL = 317
	goto ao
r:
	switch I - 1 {
	case 0:
		bt = G
		bu = I
		bv = W
		aU = X
		bw = Y
		aa = H
		goto A
	case 1:
		bC = G
		bD = I
		ad = A
		ae = W
		bE = X
		bF = Y
		bG = H
		goto K
	case 2:
		ag = G
		bM = I
		ah = A
		ai = W
		bN = X
		aj = Y
		bO = H
		bP = l
		goto U
	default:
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b+48)))
	cs = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ct = *(*int32)(unsafe.Add(a, uint32(b+36)))
	cu = *(*int32)(unsafe.Add(a, uint32(b+124)))
	cv = *(*int32)(unsafe.Add(a, uint32(b+144)))
	B = cv
	ao = cu
	J = ct
	K = cs
	L = cr
	goto s
t:
	aN = 0
	cx = m.G1
	if cx == 2 {
		goto ap
	}
	ap = ao
	aP = aN
	bn = aN
aq:
	cF = m.G1
	if cF == 2 {
		goto ar
	}
	bo = aN
as:
	cM = m.G1
	if cM == 0 {
		goto at
	}
	N = bn
au:
	cO = m.G1
	bp = 0
	if base.B2i32(cO == bp)|base.B2i32(bo == bp) != 0 {
		goto av
	}
	aQ = aP
aw:
	cR = m.G1
	if cR == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c1 = m.G1
	if c1 == 1 {
		o = B
		p = ao
		q = A
		r = J
		s = K
		t = L
		u = H
		v = l
		w = i
		x = k
		y = 0
		goto a
	}
	Z = bq
	goto u
ap:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aO)))
	cD = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ap = cC
	aP = cE
	bn = cD
	goto aq
ay:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ap
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aP
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	bq = 0
	goto d
ar:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	bo = cL
	goto as
at:
	m.StepsLeft = c - 1
	cN = Fn9825(m, ap)
	a = m.M
	c = m.StepsLeft
	N = cN + 1
	goto au
av:
	m.StepsLeft = c - 1
	cP = Fn4561(m, N)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto ay
	}
	aQ = cP
	goto aw
ax:
	if N == 0 {
		goto e
	}
	if N == 0 {
		goto e
	}
	base.MemoryCopy(m, aQ, ap, N)
e:
	bq = aQ
	goto d
v:
	c3 = *(*int32)(unsafe.Add(a, uint32(b+204)))
	aq = c3
	goto w
x:
	m.StepsLeft = c - 1
	c5 = Fn5837(m, aq, 59, 36)
	a = m.M
	c = m.StepsLeft
	br = 1
	c6 = m.G1
	if c6 == br {
		o = B
		p = aq
		q = A
		r = J
		s = K
		t = L
		u = Z
		v = l
		w = i
		x = k
		y = br
		goto a
	}
	f = c5
	goto y
z:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = bX
	*(*int64)(unsafe.Add(a, uint32(f+12))) = bX
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 15104
	*(*int32)(unsafe.Add(a, uint32(f+16))) = K - J
	*(*int32)(unsafe.Add(a, uint32(f+12))) = B
	*(*int32)(unsafe.Add(a, uint32(f+8))) = L - J
	*(*int32)(unsafe.Add(a, uint32(f+4))) = B
	*(*int32)(unsafe.Add(a, uint32(f+32))) = A
	*(*int32)(unsafe.Add(a, uint32(f+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+24))) = Z
	aS = b + 208
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aT
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c8&32767 | B<<15
	bs = aT + 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = bs
	aB = bs
	am = f
	aC = aS
	aD = aT
	aE = K
	aF = L
	aG = Z
	aH = l
	aI = i
	aJ = k
	goto b
B:
	da = *(*int32)(unsafe.Add(a, uint32(b+48)))
	db = *(*int32)(unsafe.Add(a, uint32(b+40)))
	dc = *(*int32)(unsafe.Add(a, uint32(b+36)))
	dd = *(*int32)(unsafe.Add(a, uint32(b+124)))
	de = *(*int32)(unsafe.Add(a, uint32(b+144)))
	C = de
	ar = dd
	O = dc
	ab = da
	P = db
	goto C
D:
	aV = 0
	dg = m.G1
	if dg == 2 {
		goto az
	}
	as = ar
	aX = aV
	bx = aV
aA:
	do = m.G1
	if do == 2 {
		goto aB
	}
	by = aV
aC:
	dv = m.G1
	if dv == 0 {
		goto aD
	}
	Q = bx
aE:
	dx = m.G1
	bz = 0
	if base.B2i32(dx == bz)|base.B2i32(by == bz) != 0 {
		goto aF
	}
	aY = aX
aG:
	dA = m.G1
	if dA == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dK = m.G1
	if dK == 1 {
		o = C
		p = ar
		q = O
		r = ab
		s = aU
		t = P
		u = aa
		v = l
		w = i
		x = k
		y = 2
		goto a
	}
	ac = bA
	goto E
az:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aW)))
	dm = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	as = dl
	aX = dn
	bx = dm
	goto aA
aI:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = as
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aX
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	bA = 0
	goto f
aB:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	by = du
	goto aC
aD:
	m.StepsLeft = c - 1
	dw = Fn9825(m, as)
	a = m.M
	c = m.StepsLeft
	Q = dw + 1
	goto aE
aF:
	m.StepsLeft = c - 1
	dy = Fn4561(m, Q)
	a = m.M
	c = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aI
	}
	aY = dy
	goto aG
aH:
	if Q == 0 {
		goto g
	}
	if Q == 0 {
		goto g
	}
	base.MemoryCopy(m, aY, as, Q)
g:
	bA = aY
	goto f
F:
	dM = *(*int32)(unsafe.Add(a, uint32(b+204)))
	at = dM
	goto G
H:
	m.StepsLeft = c - 1
	dO = Fn5837(m, at, 60, 32)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		o = C
		p = at
		q = O
		r = ab
		s = ac
		t = P
		u = aa
		v = l
		w = i
		x = k
		y = 3
		goto a
	}
	g = dO
	goto I
J:
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = bY
	*(*int64)(unsafe.Add(a, uint32(g+12))) = bY
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 15360
	*(*int32)(unsafe.Add(a, uint32(g+16))) = P - O
	*(*int32)(unsafe.Add(a, uint32(g+12))) = C
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ab - O
	*(*int32)(unsafe.Add(a, uint32(g+4))) = C
	*(*int32)(unsafe.Add(a, uint32(g+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+24))) = ac
	a0 = b + 208
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = a1
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dR&32767 | C<<15
	bB = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = bB
	aB = bB
	am = g
	aC = a0
	aD = a1
	aE = ac
	aF = P
	aG = aa
	aH = l
	aI = i
	aJ = k
	goto b
L:
	dT = *(*int32)(unsafe.Add(a, uint32(b+48)))
	dU = *(*int32)(unsafe.Add(a, uint32(b+40)))
	dV = *(*int32)(unsafe.Add(a, uint32(b+36)))
	dW = *(*int32)(unsafe.Add(a, uint32(b+124)))
	dX = *(*int32)(unsafe.Add(a, uint32(b+144)))
	D = dX
	au = dW
	R = dT
	E = dV
	S = dU
	goto M
N:
	a2 = 0
	dZ = m.G1
	if dZ == 2 {
		goto aJ
	}
	av = au
	a4 = a2
	bH = a2
aK:
	d7 = m.G1
	if d7 == 2 {
		goto aL
	}
	bI = a2
aM:
	ee = m.G1
	if ee == 0 {
		goto aN
	}
	T = bH
aO:
	eg = m.G1
	bJ = 0
	if base.B2i32(eg == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aP
	}
	a5 = a4
aQ:
	ej = m.G1
	if ej == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	et = m.G1
	if et == 1 {
		o = D
		p = au
		q = ad
		r = ae
		s = R
		t = E
		u = S
		v = l
		w = i
		x = k
		y = 4
		goto a
	}
	af = bK
	goto O
aJ:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	av = d4
	a4 = d6
	bH = d5
	goto aK
aS:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = av
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a4
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	bK = 0
	goto h
aL:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bI = ed
	goto aM
aN:
	m.StepsLeft = c - 1
	ef = Fn9825(m, av)
	a = m.M
	c = m.StepsLeft
	T = ef + 1
	goto aO
aP:
	m.StepsLeft = c - 1
	eh = Fn4561(m, T)
	a = m.M
	c = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aS
	}
	a5 = eh
	goto aQ
aR:
	if T == 0 {
		goto i
	}
	if T == 0 {
		goto i
	}
	base.MemoryCopy(m, a5, av, T)
i:
	bK = a5
	goto h
P:
	ev = *(*int32)(unsafe.Add(a, uint32(b+204)))
	aw = ev
	goto Q
R:
	m.StepsLeft = c - 1
	ex = Fn5837(m, aw, 61, 40)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		o = D
		p = aw
		q = ad
		r = ae
		s = R
		t = E
		u = S
		v = af
		w = i
		x = k
		y = 5
		goto a
	}
	d = ex
	goto S
T:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = bZ
	*(*int64)(unsafe.Add(a, uint32(d+12))) = bZ
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 15616
	*(*int32)(unsafe.Add(a, uint32(d+16))) = S - E
	*(*int32)(unsafe.Add(a, uint32(d+12))) = D
	*(*int32)(unsafe.Add(a, uint32(d+8))) = R - E
	*(*int32)(unsafe.Add(a, uint32(d+4))) = D
	*(*int32)(unsafe.Add(a, uint32(d+36))) = ae
	*(*int32)(unsafe.Add(a, uint32(d+32))) = ad
	*(*int32)(unsafe.Add(a, uint32(d+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = af
	a7 = b + 208
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = a8
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eA&32767 | D<<15
	bL = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = bL
	aB = bL
	am = d
	aC = a7
	aD = a8
	aE = R
	aF = E
	aG = S
	aH = af
	aI = i
	aJ = k
	goto b
V:
	eC = *(*int32)(unsafe.Add(a, uint32(b+48)))
	eD = *(*int32)(unsafe.Add(a, uint32(b+144)))
	eE = *(*int32)(unsafe.Add(a, uint32(b+40)))
	eF = *(*int32)(unsafe.Add(a, uint32(b+36)))
	eG = *(*int32)(unsafe.Add(a, uint32(b+124)))
	ax = eG
	F = eD
	U = eF
	ak = eC
	al = eE
	goto W
X:
	a9 = 0
	eI = m.G1
	if eI == 2 {
		goto aT
	}
	ay = ax
	bb = a9
	bQ = a9
aU:
	eQ = m.G1
	if eQ == 2 {
		goto aV
	}
	bR = a9
aW:
	eX = m.G1
	if eX == 0 {
		goto aX
	}
	V = bQ
aY:
	eZ = m.G1
	bS = 0
	if base.B2i32(eZ == bS)|base.B2i32(bR == bS) != 0 {
		goto aZ
	}
	bc = bb
a0:
	e2 = m.G1
	if e2 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fc = m.G1
	if fc == 1 {
		o = ag
		p = ax
		q = ah
		r = ai
		s = F
		t = aj
		u = U
		v = ak
		w = i
		x = al
		y = 6
		goto a
	}
	az = bT
	goto Y
aT:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 12
	eM = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(ba)))
	eO = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	ay = eN
	bb = eP
	bQ = eO
	goto aU
a2:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ay
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bb
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 12
	bT = 0
	goto j
aV:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	bR = eW
	goto aW
aX:
	m.StepsLeft = c - 1
	eY = Fn9825(m, ay)
	a = m.M
	c = m.StepsLeft
	V = eY + 1
	goto aY
aZ:
	m.StepsLeft = c - 1
	e0 = Fn4561(m, V)
	a = m.M
	c = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto a2
	}
	bc = e0
	goto a0
a1:
	if V == 0 {
		goto k
	}
	if V == 0 {
		goto k
	}
	base.MemoryCopy(m, bc, ay, V)
k:
	bT = bc
	goto j
Z:
	fe = *(*int32)(unsafe.Add(a, uint32(b+204)))
	aA = fe
	goto aa
ab:
	m.StepsLeft = c - 1
	fg = Fn5837(m, aA, 62, 44)
	a = m.M
	c = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		o = ag
		p = aA
		q = ah
		r = ai
		s = F
		t = aj
		u = U
		v = ak
		w = az
		x = al
		y = 7
		goto a
	}
	e = fg
	goto ac
ad:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = b0
	*(*int64)(unsafe.Add(a, uint32(e+12))) = b0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 15872
	*(*int32)(unsafe.Add(a, uint32(e+16))) = al - U
	*(*int32)(unsafe.Add(a, uint32(e+12))) = F
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ak - U
	*(*int32)(unsafe.Add(a, uint32(e+4))) = F
	if aj != 0 {
		goto a3
	}
	bU = base.B2i32(ag == 315)
a4:
	*(*int32)(unsafe.Add(a, uint32(e+40))) = bU
	*(*int32)(unsafe.Add(a, uint32(e+36))) = ai
	*(*int32)(unsafe.Add(a, uint32(e+32))) = ah
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = az
	be = b + 208
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bf
	fj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fj&32767 | F<<15
	*(*int32)(unsafe.Add(a, uint32(be))) = bf + 1
	bV = be
	bW = bf
	goto ae
a3:
	bU = 2
	goto a4
af:
	fl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = am
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b+241))))
	bg = base.B2i32(fm&1 == 0)
	goto ag
ah:
	if bg != 0 {
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	bh = fo
	goto ai
aj:
	m.StepsLeft = c - 1
	fq = Fn6178(m, b, bh, 2, 9347)
	a = m.M
	c = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		o = bh
		p = am
		q = aC
		r = aD
		s = aE
		t = aF
		u = aG
		v = aH
		w = aI
		x = aJ
		y = 8
		goto a
	}
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = 2
	m.StepsLeft = c
	return aM
}
func Fn6882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, d6, d7, d8, d9, ea, h, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, c, d, f, R, b8, b9, ca, cb, cc, by, ad, em, en, eo int32
	var ep, eq, er, es, g, et, eu, cd, bz, ce, bA, I, aB, e, aC, ev int32
	var ew, aD, aE, aF, ex, cf, cg, ey, ez, ae, eA, ch, ci, cj, ck, cl int32
	var cm, J, L, y, af, eB, aG, eC, cn, eD, bB, aH, aI, z, A, eE int32
	var eF, co, eG, H, eH, eI, cp, S, ag, cq, eJ, eK, cr, eL, eM, eN int32
	var eO, eP, cs, eQ, eR, aJ, ct, eS, eT, eU, eV, eW, eX, eY, cu, eZ int32
	var e0, aK, e1, cv, bC, e2, e3, T, e4, cw, e5, cx, e6, e7, e8, e9 int32
	var fa, fb, cy, fc, fd, fe, cz, ff, cA, ah, fg, fh, fi, fj, ai, fk int32
	var fl, aj, fm, fn, fo, aL, fp, bD, fq, fr, fs, ft, fu, aM, fv, fw int32
	var fx, fy, U, N, cB, cC, fz, fA, fB, fC, fD, fE, fF, ak, fG, fH int32
	var cD, i, aN, fI, cE, fJ, cF, fK, fL, bE, fM, B, fN, al, fO, fP int32
	var fQ, fR, cG, fS, bF, fT, am, fU, aO, aP, fV, fW, fX, fY, fZ, aQ int32
	var f0, cH, f1, f2, cI, bG, f3, aR, aS, aT, aU, f4, f5, f6, f7, f8 int32
	var f9, aV, ga, gb, gc, cJ, gd, cK, aW, bH, aX, ge, an, gf, cL, V int32
	var aY, bI, aZ, a0, gg, gh, bJ, bK, a1, bL, bM, bN, gi, cM, gj, gk int32
	var gl, gm, gn, cN, gp, gq, a2, cO, gr, gs, gt, gu, gv, gw, gx, cP int32
	var gy, gz, a3, gA, cQ, bO, gB, gC, W, gD, cR, gE, cS, gF, gG, gH int32
	var gI, gJ, gK, cT, gL, gM, gN, cU, gO, cV, cW, cX, cY, cZ, c0, c1 int32
	var gP, gQ, c2, C, c3, K, c4, c5, ao, gR, ap, aq, gS, c6, c7, c8 int32
	var bP, c9, a4, a5, a6, X, Y, gT, gU, gV, D, gW, ar, gX, da, bQ int32
	var a7, as, O, gY, db, bR, gZ, bS, g0, g1, g2, g3, g4, a8, g5, g6 int32
	var g7, g8, Z, P, dc, dd, g9, ha, hb, hc, hd, he, hf, at, hg, hh int32
	var de, j, a9, hi, df, hj, dg, hk, hl, bT, hm, E, hn, au, ho, hp int32
	var hq, hr, dh, hs, bU, ht, av, hu, ba, bb, hv, hw, hx, hy, hz, bc int32
	var hA, di, hB, hC, dj, bV, hD, bd, be, bf, bg, hE, hF, hG, hH, hI int32
	var hJ, bh, hK, hL, hM, dk, hN, bW, hO, dl, hP, dm, hQ, aw, dn, hR int32
	var bX, hS, hT, hU, hV, hW, bi, hX, hY, hZ, h0, aa, Q, do, dp, h1 int32
	var h2, h3, h4, h5, h6, h7, ax, h8, h9, dq, k, bj, ia, dr, ib, ds int32
	var ic, id, bY, ie, F, ig, ay, ih, ii, ij, ik, dt, il, bZ, im, az int32
	var in, bk, bl, io, ip, iq, ir, is, bm, it, du, iu, iv, dv, b0, iw int32
	var bn, bo, bp, bq, ix, iy, iz, iA, iB, iC, br, iD, iE, iF, dw, iG int32
	var dx, bs, iH, iI, iJ, iK, iL, iM, iN, iO, ab, iP, iQ, iR, iS, iT int32
	var iU, iV, b1, b2, iW, iX, dy, dz, iY, dA, dB, iZ, i0, i1, i2, i3 int32
	var dC, i4, i5, aA, dD, i6, i7, i8, i9, ja, jb, jc, b3, jd, bt, je int32
	var dE, dF, dG, dH, dI, b4, bu, jf, dJ, jg, jh, b5, ji, bv, dK, jj int32
	var jk, dL, jl, dM, jm, dN, dO, dP, jn, jo, jp, jq, jr, js, dQ, jt int32
	var ju, jv, bw, jw, b6, jx, ac, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, bx, jI, jJ, jK, jL, jM, jN, jO, jP, dR, jQ, jR, dS, jS, jT int32
	var jU, jV, jW, jX, dT, jY, jZ, j0, j1, j2, dU, dV, j3, dW, j4, dX int32
	var dY, j5, j6, j7, j8, j9, dZ, ka, kb, kc, kd, ke, b7, kf, d0, d1 int32
	var d2, kg, d3, d4, d5, kh, l, ki, n, o, p, q, r, s, t, u int32
	var v, w, kj, kk, kl, km, kn, ko, x, kp, kq, kr int32
	G = 0
	d6 = m.G1
	if d6 == 2 {
		goto x
	}
	c = l0
	d = l1
	f = l2
	R = l3
	b8 = G
	b9 = G
	ca = G
	cb = G
	cc = G
	by = G
	ad = G
y:
	em = m.G1
	if em == 2 {
		goto z
	}
	g = G
A:
	et = m.G1
	if et == 0 {
		goto B
	}
	bA = b8
	I = b9
	aB = ca
	e = cb
	aC = cc
C:
	ev = m.G1
	if ev == 0 {
		goto D
	}
	aD = bA
	aE = aB
	aF = aC
E:
	ex = m.G1
	cf = 0
	if base.B2i32(ex == cf)|base.B2i32(g == cf) != 0 {
		goto F
	}
	ae = aD
G:
	eA = m.G1
	if eA != 0 {
		goto H
	}
	if ae == 2 {
		l = aE
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	ci = 1
	cj = ch
	ck = ci
	cl = base.B2i32(ae == ci)
	cm = 0
I:
	J = cj
	L = ck
	y = cl
	af = cm
k:
	eB = m.G1
	if eB != 0 {
		goto J
	}
	aG = base.B2i32(uint32(d) <= uint32(J))
K:
	eC = m.G1
	if eC == 0 {
		goto L
	}
	aH = af
	aI = J
	z = aG
	A = ad
M:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(g == 1) != 0 {
		goto N
	}
	H = aI
O:
	eH = m.G1
	if eH == 0 {
		goto P
	}
	S = aH
	ag = L
Q:
	cq = 1
	eJ = m.G1
	if eJ|S == 0 {
		ah = ag<<(uint(cq)%32) | cq
		goto R
	}
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
	cA = ag
T:
	ah = cA
R:
	fg = m.G1
	if fg == 0 {
		goto U
	}
V:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 3) != 0 {
		goto W
	}
	ai = ah
X:
	fk = m.G1
	if fk == 0 {
		goto Y
	}
	aj = S
Z:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(g == 4) != 0 {
		goto aa
	}
	aL = ai
ab:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
	cK = H
ad:
	aW = aj
	bH = cK
	aX = aL
ae:
	ge = m.G1
	if ge == 0 {
		goto af
	}
	V = aW
	aY = bH
	bI = aX
	aZ = z
	a0 = A
l:
	gg = m.G1
	if gg == 0 {
		goto ag
	}
	bJ = f
	bK = V
	a1 = aY
	bL = bI
	bM = aZ
	bN = a0
ah:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	cV = bJ
aj:
	cW = bK
	cX = a1
	cY = bL
	cZ = bM
	c0 = bN
	c1 = cV
ak:
	gP = m.G1
	if gP == 0 {
		goto al
	}
	c2 = cX
am:
	C = c1
	c3 = cW
	K = c2
	c4 = cY
	c5 = cZ
	ao = c0
an:
	gR = m.G1
	if gR == 0 {
		goto ao
	}
	a4 = d
	a5 = c3
	a6 = c4
	X = y
	Y = c5
ap:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(g == 7) != 0 {
		goto aq
	}
	D = a4
ar:
	gW = m.G1
	if gW != 0 {
		goto as
	}
	ar = base.B2i32(D == 2)
at:
	gX = m.G1
	if gX == 0 {
		goto au
	}
	a7 = c
	as = K
	O = a6
av:
	gY = m.G1
	if gY == 0 {
		goto aw
	}
	bR = a7
ax:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(g == 8) != 0 {
		goto ay
	}
	bW = bR
az:
	hO = m.G1
	if hO == 0 {
		goto aA
	}
	dl = bW
aB:
	hP = m.G1
	dm = 1
	hQ = m.G1
	if hQ != 0 {
		goto aC
	}
	aw = base.B2i32(C == dm)
aD:
	if aw != 0 {
		goto aE
	}
	dn = dm
aF:
	if dn != 0 {
		goto aG
	}
	bs = D
aH:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(g == 10) != 0 {
		goto aI
	}
	d0 = bs
aJ:
	d1 = aw
	d2 = d0
aK:
	kg = m.G1
	if kg == 0 {
		goto aL
	}
	d3 = d1
	d4 = as
	d5 = O
aM:
	kh = m.G1
	if kh == 0 {
		goto aN
	}
aO:
	l = d5
b:
	ki = m.G1
	if ki == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 44
	ea = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	ec = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(h)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(h)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ei = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ej = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ek = *(*int32)(unsafe.Add(a, uint32(h)+40))
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = eb
	d = el
	f = ec
	R = ed
	b8 = ee
	b9 = ef
	ca = eg
	cb = eh
	cc = ei
	by = ej
	ad = ek
	goto y
a:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = w
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = v
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 44
	m.StepsLeft = b
	return 0
z:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	g = es
	goto A
B:
	eu = m.G0
	cd = eu - 16
	m.G0 = cd
	bz = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = bz
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = base.B2i32(uint32(ce) < uint32(d))
	I = ce
	aB = 0
	e = cd
	aC = bz
	goto C
D:
	if bA == 0 {
		J = I
		L = aB
		y = aC
		af = 1
		goto k
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ew == 46 {
		J = I
		L = aB
		y = aC
		af = 1
		goto k
	}
	aD = d - I
	aE = 0
	aF = e + 12
	goto E
F:
	cg = 0
	m.StepsLeft = b - 1
	ey = Fn3250(m, I, aD, aF, cg, 10, 2)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		n = c
		o = d
		p = f
		q = aD
		r = I
		s = aE
		t = aF
		u = by
		v = ad
		w = cg
		goto a
	}
	ae = ey
	goto G
H:
	cj = I
	ck = aE
	cl = aF
	cm = ae
	goto I
J:
	aG = by
	goto K
L:
	if aG != 0 {
		V = af
		aY = J
		bI = L
		aZ = aG
		a0 = ad
		goto l
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	eD = base.B2i32(cn != 46)
	if cn != 46 {
		V = af
		aY = J
		bI = L
		aZ = eD
		a0 = ad
		goto l
	}
	bB = J + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	aH = d - bB
	aI = bB
	z = e + 12
	A = e + 8
	goto M
N:
	m.StepsLeft = b - 1
	eF = Fn3250(m, aI, aH, z, A, 10, 2)
	a = m.M
	b = m.StepsLeft
	co = 1
	eG = m.G1
	if eG == co {
		n = c
		o = d
		p = f
		q = aH
		r = aI
		s = L
		t = y
		u = z
		v = A
		w = co
		goto a
	}
	H = eF
	goto O
P:
	if H == 2 {
		l = L
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = eI
	cp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = base.B2i32(1073741823 < uint32(cp))
	ag = cp
	goto Q
S:
	cr = 0
	eL = m.G1
	if eL == 2 {
		goto aQ
	}
	aJ = ag
	ct = cr
aR:
	eS = m.G1
	if eS == 2 {
		goto aS
	}
	cu = cr
aT:
	eZ = m.G1
	if eZ == 0 {
		goto aU
	}
	aK = ct
aV:
	e1 = m.G1
	cv = 0
	if base.B2i32(e1 == cv)|base.B2i32(cu == cv) != 0 {
		goto aW
	}
	T = aK
aX:
	e4 = m.G1
	if e4 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ff = m.G1
	if ff == 1 {
		n = c
		o = d
		p = f
		q = S
		r = H
		s = ag
		t = y
		u = z
		v = A
		w = 2
		goto a
	}
	cA = cz
	goto T
aQ:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 8
	eP = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	eR = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	aJ = eQ
	ct = eR
	goto aR
aZ:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aJ
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = aK
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	cz = 0
	goto m
aS:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	cu = eY
	goto aT
aU:
	e0 = *(*int32)(unsafe.Add(a, _consts[20]))
	aK = e0
	goto aV
aW:
	bC = 1
	m.StepsLeft = b - 1
	e2 = Fn3221(m, aK, bC, bC)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == bC {
		goto aZ
	}
	T = e2
	goto aX
aY:
	cw = *(*int32)(unsafe.Add(a, uint32(T)))
	if cw&16384 != 0 {
		goto a0
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = aJ
	cx = 1
a1:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = cx
	cz = T
	goto m
a0:
	*(*int32)(unsafe.Add(a, uint32(T))) = cw&-16744449 | 32768
	cx = aJ
	goto a1
U:
	*(*int32)(unsafe.Add(a, uint32(R))) = ah
	goto V
W:
	m.StepsLeft = b - 1
	fi = Fn5919(m, 21, ah)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		n = c
		o = d
		p = f
		q = S
		r = H
		s = ah
		t = y
		u = z
		v = A
		w = 3
		goto a
	}
	ai = fi
	goto X
Y:
	if y != 0 {
		aW = S
		bH = H
		aX = ai
		goto ae
	}
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = fl
	goto Z
aa:
	m.StepsLeft = b - 1
	fn = Fn5882(m, aj, ai)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		n = c
		o = d
		p = f
		q = aj
		r = H
		s = ai
		t = y
		u = z
		v = A
		w = 4
		goto a
	}
	aL = fn
	goto ab
ac:
	bD = 0
	fq = m.G1
	if fq == 2 {
		goto a2
	}
	U = aL
	N = H
	cB = bD
	cC = bD
a3:
	fz = m.G1
	if fz == 2 {
		goto a4
	}
	ak = bD
a5:
	fG = m.G1
	if fG == 0 {
		goto a6
	}
	i = cB
	aN = cC
a7:
	fI = m.G1
	if aN != 0 {
		goto a8
	}
	cE = 1
a9:
	if cE != 0 {
		goto ba
	}
	B = U
bb:
	fN = m.G1
	if fN != 0 {
		goto bc
	}
	al = base.B2i32(B == 0)
bd:
	fO = m.G1
	if fO == 0 {
		goto be
	}
bf:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(ak == 1) != 0 {
		goto bg
	}
	bF = B
bh:
	fT = m.G1
	if fT == 0 {
		bG = bF
		goto n
	}
	am = bF
g:
	fU = m.G1
	if fU == 0 {
		goto bi
	}
	aO = am
	aP = N
bj:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(ak == 2) != 0 {
		goto bk
	}
bl:
	fX = m.G1
	if fX == 0 {
		goto bm
	}
	aQ = aO
bn:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(ak == 3) != 0 {
		goto bo
	}
	cI = aQ
bp:
	bG = cI
n:
	f3 = m.G1
	if f3 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gd = m.G1
	if gd == 1 {
		n = c
		o = d
		p = f
		q = aj
		r = H
		s = aL
		t = y
		u = z
		v = A
		w = 5
		goto a
	}
	cK = cJ
	goto ad
a2:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 16
	fu = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(aM)))
	fw = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	U = fv
	N = fy
	cB = fw
	cC = fx
	goto a3
c:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = aU
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aR
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aT
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	cJ = 0
	goto o
a4:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	ak = fF
	goto a5
a6:
	fH = m.G0
	cD = fH - 16
	m.G0 = cD
	i = cD
	aN = base.B2i32(U&1 == 0)
	goto a7
a8:
	cE = fI
	goto a9
ba:
	fJ = m.G1
	cF = 0
	if base.B2i32(fJ == cF)|base.B2i32(ak == cF) != 0 {
		goto br
	}
	bE = U
bs:
	fM = m.G1
	if fM == 0 {
		bG = bE
		goto n
	}
	B = bE
	goto bb
br:
	m.StepsLeft = b - 1
	fK = Fn5887(m, U, N)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		aR = U
		aS = N
		aT = aN
		aU = 0
		goto c
	}
	bE = fK
	goto bs
bc:
	al = aN
	goto bd
be:
	if al != 0 {
		am = B
		goto g
	}
	if B&2 != 0 {
		am = B
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(B)))
	if fP&31 != 10 {
		am = B
		goto g
	}
	goto bf
bg:
	m.StepsLeft = b - 1
	fR = Fn3278(m, B, N)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fS = m.G1
	if fS == cG {
		aR = B
		aS = N
		aT = al
		aU = cG
		goto c
	}
	bF = fR
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	aO = i + 12
	aP = i + 8
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn5852(m, aO, aP)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		aR = aO
		aS = aP
		aT = al
		aU = 2
		goto c
	}
	goto bl
bm:
	fY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = fZ
	goto bn
bo:
	cH = 1
	m.StepsLeft = b - 1
	f1 = Fn8594(m, aQ, 43, cH, i)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == cH {
		aR = aQ
		aS = aP
		aT = al
		aU = 3
		goto c
	}
	cI = f1
	goto bp
bq:
	m.G0 = i + 16
	cJ = bG
	goto o
af:
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gf = base.B2i32(1073741823 < uint32(an))
	if 1073741823 < uint32(an) {
		bJ = gf
		bK = aW
		a1 = an
		bL = aX
		bM = z
		bN = A
		goto ah
	}
	cL = 1
	cW = aW
	cX = an
	cY = aX
	cZ = z
	c0 = A
	c1 = an<<(uint(cL)%32) | cL
	goto ak
ag:
	gh = base.B2i32(V == 0)
	if V == 0 {
		C = 1
		c3 = V
		K = aY
		c4 = gh
		c5 = aZ
		ao = a0
		goto an
	}
	l = 0
	goto b
ai:
	cM = 0
	gj = m.G1
	if gj == 2 {
		goto bt
	}
	a2 = a1
	cO = cM
bu:
	gr = m.G1
	if gr == 2 {
		goto bv
	}
	cP = cM
bw:
	gy = m.G1
	if gy == 0 {
		goto bx
	}
	a3 = cO
by:
	gA = m.G1
	cQ = 0
	if base.B2i32(gA == cQ)|base.B2i32(cP == cQ) != 0 {
		goto bz
	}
	W = a3
bA:
	gD = m.G1
	if gD == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gO = m.G1
	if gO == 1 {
		n = c
		o = d
		p = bJ
		q = bK
		r = a1
		s = bL
		t = y
		u = bM
		v = bN
		w = 6
		goto a
	}
	cV = cU
	goto aj
bt:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 8
	gn = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(cN)))
	gq = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	a2 = gp
	cO = gq
	goto bu
bC:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = a2
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = a3
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 8
	cU = 0
	goto p
bv:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	cP = gx
	goto bw
bx:
	gz = *(*int32)(unsafe.Add(a, _consts[20]))
	a3 = gz
	goto by
bz:
	bO = 1
	m.StepsLeft = b - 1
	gB = Fn3221(m, a3, bO, bO)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == bO {
		goto bC
	}
	W = gB
	goto bA
bB:
	cR = *(*int32)(unsafe.Add(a, uint32(W)))
	if cR&16384 != 0 {
		goto bD
	}
	gE = *(*int32)(unsafe.Add(a, uint32(W+16)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = a2
	cS = 1
bE:
	*(*int32)(unsafe.Add(a, uint32(W+12))) = cS
	cU = W
	goto p
bD:
	*(*int32)(unsafe.Add(a, uint32(W))) = cR&-16744449 | 32768
	cS = a2
	goto bE
al:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = gQ
	goto am
ao:
	ap = 1
	if uint32(d) <= uint32(K) {
		l = ap
		goto b
	}
	aq = K + 1
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	c6 = gS & 223
	if c6 == 82 {
		goto bF
	}
	if uint32(d) <= uint32(aq) {
		l = ap
		goto b
	}
	if c6 != 69 {
		l = ap
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	switch c7 - 43 {
	case 0, 2:
		goto bG
	default:
		bP = aq
		c9 = 0
	}
bH:
	a4 = d - bP
	a5 = bP
	a6 = ap
	X = c9
	Y = e + 12
	goto ap
bF:
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	l = ap
	goto b
bG:
	c8 = K + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = c8
	bP = c8
	c9 = base.B2i32(c7 == 45)
	goto bH
aq:
	m.StepsLeft = b - 1
	gU = Fn3250(m, a5, a4, Y, 0, 10, 2)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		n = c
		o = a4
		p = C
		q = a5
		r = K
		s = a6
		t = X
		u = Y
		v = ao
		w = 7
		goto a
	}
	D = gU
	goto ar
as:
	ar = a5
	goto at
au:
	if ar != 0 {
		d3 = c
		d4 = K
		d5 = a6
		goto aM
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = da
	bQ = 1
	if D == bQ {
		l = bQ
		goto b
	}
	a7 = base.B2i32(X == 0)
	as = da
	O = bQ
	goto av
aw:
	if a7 != 0 {
		dl = a7
		goto aB
	}
	db = base.B2i32(C == 1)
	if C == 1 {
		d1 = db
		d2 = D
		goto aK
	}
	bR = db
	goto ax
ay:
	bS = 0
	g0 = m.G1
	if g0 == 2 {
		goto bI
	}
	Z = D
	P = C
	dc = bS
	dd = bS
bJ:
	g9 = m.G1
	if g9 == 2 {
		goto bK
	}
	at = bS
bL:
	hg = m.G1
	if hg == 0 {
		goto bM
	}
	j = dc
	a9 = dd
bN:
	hi = m.G1
	if a9 != 0 {
		goto bO
	}
	df = 1
bP:
	if df != 0 {
		goto bQ
	}
	E = Z
bR:
	hn = m.G1
	if hn != 0 {
		goto bS
	}
	au = base.B2i32(E == 0)
bT:
	ho = m.G1
	if ho == 0 {
		goto bU
	}
bV:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(at == 1) != 0 {
		goto bW
	}
	bU = E
bX:
	ht = m.G1
	if ht == 0 {
		bV = bU
		goto q
	}
	av = bU
h:
	hu = m.G1
	if hu == 0 {
		goto bY
	}
	ba = av
	bb = P
bZ:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(at == 2) != 0 {
		goto b0
	}
b1:
	hx = m.G1
	if hx == 0 {
		goto b2
	}
	bc = ba
b3:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(at == 3) != 0 {
		goto b4
	}
	dj = bc
b5:
	bV = dj
q:
	hD = m.G1
	if hD == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hN = m.G1
	if hN == 1 {
		n = bR
		o = D
		p = C
		q = ar
		r = as
		s = O
		t = X
		u = Y
		v = ao
		w = 8
		goto a
	}
	bW = dk
	goto az
bI:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 16
	g4 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	g6 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	Z = g5
	P = g8
	dc = g6
	dd = g7
	goto bJ
d:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = bg
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bd
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = bf
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 16
	dk = 0
	goto r
bK:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	at = hf
	goto bL
bM:
	hh = m.G0
	de = hh - 16
	m.G0 = de
	j = de
	a9 = base.B2i32(Z&1 == 0)
	goto bN
bO:
	df = hi
	goto bP
bQ:
	hj = m.G1
	dg = 0
	if base.B2i32(hj == dg)|base.B2i32(at == dg) != 0 {
		goto b7
	}
	bT = Z
b8:
	hm = m.G1
	if hm == 0 {
		bV = bT
		goto q
	}
	E = bT
	goto bR
b7:
	m.StepsLeft = b - 1
	hk = Fn5887(m, Z, P)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		bd = Z
		be = P
		bf = a9
		bg = 0
		goto d
	}
	bT = hk
	goto b8
bS:
	au = a9
	goto bT
bU:
	if au != 0 {
		av = E
		goto h
	}
	if E&2 != 0 {
		av = E
		goto h
	}
	hp = *(*int32)(unsafe.Add(a, uint32(E)))
	if hp&31 != 10 {
		av = E
		goto h
	}
	goto bV
bW:
	m.StepsLeft = b - 1
	hr = Fn3278(m, E, P)
	a = m.M
	b = m.StepsLeft
	dh = 1
	hs = m.G1
	if hs == dh {
		bd = E
		be = P
		bf = au
		bg = dh
		goto d
	}
	bU = hr
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	ba = j + 12
	bb = j + 8
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn5852(m, ba, bb)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		bd = ba
		be = bb
		bf = au
		bg = 2
		goto d
	}
	goto b1
b2:
	hy = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bc = hz
	goto b3
b4:
	di = 1
	m.StepsLeft = b - 1
	hB = Fn8594(m, bc, 43, di, j)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == di {
		bd = bc
		be = bb
		bf = au
		bg = 3
		goto d
	}
	dj = hB
	goto b5
b6:
	m.G0 = j + 16
	dk = bV
	goto r
aA:
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	l = O
	goto b
aC:
	aw = dl
	goto aD
aE:
	dn = hP
	goto aF
aG:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(g == 9) != 0 {
		goto b9
	}
	dx = D
ca:
	bs = dx
	goto aH
b9:
	bX = 0
	hS = m.G1
	if hS == 2 {
		goto cb
	}
	aa = D
	Q = C
	do = bX
	dp = bX
cc:
	h1 = m.G1
	if h1 == 2 {
		goto cd
	}
	ax = bX
ce:
	h8 = m.G1
	if h8 == 0 {
		goto cf
	}
	k = do
	bj = dp
cg:
	ia = m.G1
	if bj != 0 {
		goto ch
	}
	dr = 1
ci:
	if dr != 0 {
		goto cj
	}
	F = aa
ck:
	ig = m.G1
	if ig != 0 {
		goto cl
	}
	ay = base.B2i32(F == 0)
cm:
	ih = m.G1
	if ih == 0 {
		goto cn
	}
co:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(ax == 1) != 0 {
		goto cp
	}
	bZ = F
cq:
	im = m.G1
	if im == 0 {
		b0 = bZ
		goto s
	}
	az = bZ
i:
	in = m.G1
	if in == 0 {
		goto cr
	}
	bk = az
	bl = Q
cs:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(ax == 2) != 0 {
		goto ct
	}
cu:
	iq = m.G1
	if iq == 0 {
		goto cv
	}
	bm = bk
cw:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(ax == 3) != 0 {
		goto cx
	}
	dv = bm
cy:
	b0 = dv
s:
	iw = m.G1
	if iw == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iG = m.G1
	if iG == 1 {
		n = aw
		o = D
		p = C
		q = ar
		r = as
		s = O
		t = X
		u = Y
		v = ao
		w = 9
		goto a
	}
	dx = dw
	goto ca
cb:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 16
	hW = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(bi)))
	hY = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aa = hX
	Q = h0
	do = hY
	dp = hZ
	goto cc
e:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = bq
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bn
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = bp
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 16
	dw = 0
	goto t
cd:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	ax = h7
	goto ce
cf:
	h9 = m.G0
	dq = h9 - 16
	m.G0 = dq
	k = dq
	bj = base.B2i32(aa&1 == 0)
	goto cg
ch:
	dr = ia
	goto ci
cj:
	ib = m.G1
	ds = 0
	if base.B2i32(ib == ds)|base.B2i32(ax == ds) != 0 {
		goto cA
	}
	bY = aa
cB:
	ie = m.G1
	if ie == 0 {
		b0 = bY
		goto s
	}
	F = bY
	goto ck
cA:
	m.StepsLeft = b - 1
	ic = Fn5888(m, aa, Q)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		bn = aa
		bo = Q
		bp = bj
		bq = 0
		goto e
	}
	bY = ic
	goto cB
cl:
	ay = bj
	goto cm
cn:
	if ay != 0 {
		az = F
		goto i
	}
	if F&2 != 0 {
		az = F
		goto i
	}
	ii = *(*int32)(unsafe.Add(a, uint32(F)))
	if ii&31 != 10 {
		az = F
		goto i
	}
	goto co
cp:
	m.StepsLeft = b - 1
	ik = Fn3283(m, F, Q)
	a = m.M
	b = m.StepsLeft
	dt = 1
	il = m.G1
	if il == dt {
		bn = F
		bo = Q
		bp = ay
		bq = dt
		goto e
	}
	bZ = ik
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Q
	bk = k + 12
	bl = k + 8
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn5852(m, bk, bl)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		bn = bk
		bo = bl
		bp = ay
		bq = 2
		goto e
	}
	goto cu
cv:
	ir = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = ir
	is = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bm = is
	goto cw
cx:
	du = 1
	m.StepsLeft = b - 1
	iu = Fn8594(m, bm, 45, du, k)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == du {
		bn = bm
		bo = bl
		bp = ay
		bq = 3
		goto e
	}
	dv = iu
	goto cy
cz:
	m.G0 = k + 16
	dw = b0
	goto t
aI:
	iI = m.G1
	if iI == 2 {
		goto cC
	}
	ab = bs
cD:
	iP = m.G1
	if iP == 2 {
		goto cE
	}
	b1 = G
cF:
	b2 = 1
	iW = m.G1
	iX = m.G1
	if iX != 0 {
		goto cG
	}
	dy = ab & b2
cH:
	if dy != 0 {
		goto cI
	}
	dz = iW
cJ:
	if dz != 0 {
		goto cK
	}
	ac = ab
cL:
	jy = m.G1
	if jy == 0 {
		goto cM
	}
cN:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(b1 == 1) != 0 {
		goto cO
	}
	dW = ac
cP:
	j4 = m.G1
	if j4 == 0 {
		b7 = dW
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	kf = m.G1
	if kf == 1 {
		n = aw
		o = bs
		p = C
		q = ar
		r = as
		s = O
		t = X
		u = Y
		v = ao
		w = 10
		goto a
	}
	d0 = b7
	goto aJ
cC:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	ab = iO
	goto cD
u:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = dY
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	dZ = 4
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + dZ
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = dX
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + dZ
	b7 = 0
	goto j
cE:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	b1 = iV
	goto cF
cG:
	dy = b2
	goto cH
cI:
	dz = b2
	goto cJ
cK:
	iY = m.G1
	dA = 0
	if base.B2i32(iY == dA)|base.B2i32(b1 == dA) != 0 {
		goto cQ
	}
	b6 = ab
cR:
	jx = m.G1
	if jx == 0 {
		b7 = b6
		goto j
	}
	ac = b6
	goto cL
cQ:
	dB = 0
	iZ = m.G1
	if iZ == 2 {
		goto cS
	}
	aA = ab
	dD = dB
cT:
	i6 = m.G1
	if i6 == 2 {
		goto cU
	}
	b3 = dB
cV:
	jd = m.G1
	if jd != 0 {
		goto cW
	}
	bt = base.B2i32(aA&1 == 0)
cX:
	je = m.G1
	if je == 0 {
		goto cY
	}
	b4 = aA
	bu = bt
cZ:
	jf = m.G1
	dJ = 0
	if base.B2i32(jf == dJ)|base.B2i32(b3 == dJ) != 0 {
		goto c0
	}
	b5 = b4
c1:
	ji = m.G1
	if ji == 0 {
		goto c2
	}
	bv = b5
	dK = bu
c3:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(b3 == 1) != 0 {
		goto c4
	}
	dM = bv
c5:
	jm = m.G1
	if jm == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	jw = m.G1
	if jw == 1 {
		dX = ab
		dY = 0
		goto u
	}
	b6 = bw
	goto cR
cS:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 8
	i3 = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(dC)))
	i5 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	aA = i4
	dD = i5
	goto cT
v:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = dP
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dN
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = dO
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 8
	bw = 0
	goto f
cU:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	b3 = jc
	goto cV
cW:
	bt = dD
	goto cX
cY:
	if bt != 0 {
		bv = aA
		dK = bt
		goto c3
	}
	dE = 0
	dF = aA >> 1
	dG = dE - dF
	dH = base.B2i32(dF == -1073741824)
	if dH != dE {
		b4 = dH
		bu = dG
		goto cZ
	}
	dI = 1
	bw = dG<<(uint(dI)%32) | dI
	goto f
c0:
	m.StepsLeft = b - 1
	jg = Fn3238(m, bu)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		dN = b4
		dO = bu
		dP = 0
		goto v
	}
	b5 = jg
	goto c1
c2:
	bw = b5
	goto f
c4:
	m.StepsLeft = b - 1
	jk = Fn3277(m, bv)
	a = m.M
	b = m.StepsLeft
	dL = 1
	jl = m.G1
	if jl == dL {
		dN = bv
		dO = dK
		dP = dL
		goto v
	}
	dM = jk
	goto c5
c6:
	bw = dM
	goto f
cM:
	jz = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = jz ^ 8192
	goto cN
cO:
	jB = m.G1
	if jB == 2 {
		goto c7
	}
	bx = ac
c8:
	jI = m.G1
	jJ = m.G1
	if jJ == 2 {
		goto c9
	}
	dR = 0
da:
	if base.B2i32(jI == 0)|base.B2i32(dR == 0) != 0 {
		goto db
	}
	dS = bx
dc:
	jS = m.G1
	if jS == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dV = 1
	j3 = m.G1
	if j3 == dV {
		dX = ac
		dY = dV
		goto u
	}
	dW = dU
	goto cP
c7:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	bx = jH
	goto c8
de:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = 0
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	dT = 4
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + dT
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = bx
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + dT
	dU = 0
	goto w
c9:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	dR = jP
	goto da
db:
	m.StepsLeft = b - 1
	jQ = Fn3236(m, bx)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		goto de
	}
	dS = jQ
	goto dc
dd:
	dU = dS
	goto w
aL:
	*(*int32)(unsafe.Add(a, uint32(R))) = d2
	l = O
	goto b
aN:
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	goto aO
aP:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
}
func Fn7634(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, b9, ca, cb, cc, cd, x, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, f, c, bc, ak, bd, be, al, bf, K, am, bg, L int32
	var N, cr, cs, ct, cu, cv, cw, cx, i, cy, cz, bh, aK, bi, bj, cA int32
	var cB, cC, bk, bl, O, g, U, cD, cE, d, V, cF, bm, cG, bn, cH int32
	var cI, aL, cJ, j, cK, bo, cL, cM, cN, cO, cP, bp, cQ, cR, an, bq int32
	var cS, aM, cT, cU, cV, cW, cX, cY, cZ, c0, br, c1, c2, aN, c3, bs int32
	var c4, c5, aO, c6, c7, c8, c9, da, db, bt, dc, dd, de, bu, bv, df int32
	var ao, dg, aP, dh, di, dj, bw, e, B, h, dk, aQ, dl, ap, aq, dm int32
	var bx, dn, by, ar, do, aR, dp, bz, dq, dr, ds, dt, du, bA, dv, dw int32
	var as, bB, dx, aS, dy, dz, dA, dB, dC, dD, dE, dF, bC, dG, dH, aT int32
	var dI, bD, dJ, dK, aU, dL, dM, dN, dO, dP, dQ, bE, dR, dS, dT, bF int32
	var dU, W, dV, bG, dW, dX, at, J, C, dY, X, dZ, bH, aV, d0, d1 int32
	var d2, aW, d3, Y, Z, d4, d5, P, d6, d7, d8, au, d9, bI, aX, ea int32
	var eb, ec, aY, ed, aa, y, H, ee, ef, eg, Q, eh, bJ, av, aw, ei int32
	var bK, bL, ax, ay, ej, bM, ek, el, em, bN, az, en, bO, bP, eo, ep int32
	var aZ, eq, er, bQ, es, aA, aB, aC, et, eu, ev, a0, ew, ex, bR, bS int32
	var a1, a2, a3, ey, ez, bT, bU, a4, a5, bV, eA, eB, bW, a6, bX, a7 int32
	var bY, ab, a8, eC, eD, eE, a9, eF, bZ, aD, D, ac, b0, ad, ae, af int32
	var eG, eH, b1, G, R, b2, aE, I, aF, eI, aG, eJ, eK, eL, F, eM int32
	var eN, aH, eO, eP, eQ, ba, eR, b3, b4, ag, aI, ah, eS, eT, eU, eV int32
	var ai, eW, eX, eY, bb, eZ, b5, e0, b6, b7, aJ, aj, e1, e2, S, T int32
	var e3, b8, E, e4, k, l, n, o, p, q, r, s, t, u, v, w int32
	var e5, e6, e7, e8, e9, fa, z, fb, fc, fd int32
	A = 0
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	f = l0
	c = l1
	bc = A
	ak = A
	bd = A
	be = A
	al = A
	bf = A
	K = A
	am = A
	bg = A
	L = A
	N = A
k:
	cr = m.G1
	if cr == 2 {
		goto l
	}
	i = A
m:
	cy = m.G1
	if cy == 0 {
		goto n
	}
	bl = bc
	O = bd
	g = be
	U = bg
o:
	cD = m.G1
	if cD == 0 {
		goto p
	}
	d = bl
	V = bf
q:
	cF = m.G1
	if V != 0 {
		goto r
	}
	bm = 1
s:
	if bm != 0 {
		goto t
	}
	j = O
u:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	ao = ak
w:
	dg = m.G1
	if dg == 0 {
		goto x
	}
	e = al
	B = V
	h = am
y:
	dk = m.G1
	if dk == 0 {
		goto z
	}
	aR = ao
A:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	W = aR
C:
	dV = m.G1
	if dV == 0 {
		goto D
	}
	at = K
	J = L
	C = N
E:
	dY = m.G1
	if dY == 0 {
		goto F
	}
	X = at
G:
	dZ = m.G1
	if dZ == 0 {
		goto H
	}
	aV = W
I:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	aW = j
K:
	d3 = m.G1
	if d3 == 0 {
		E = aW
		goto b
	}
	Y = aV
	Z = aW
L:
	d4 = m.G1
	if d4 == 0 {
		goto M
	}
	P = X
N:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(i == 4) != 0 {
		goto O
	}
	au = Y
P:
	d9 = m.G1
	if d9 == 0 {
		goto Q
	}
	aX = au
R:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
	aY = Z
T:
	ed = m.G1
	if ed == 0 {
		E = aY
		goto b
	}
	aa = aX
	y = aY
	H = P
d:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
	Q = J
V:
	eh = m.G1
	if eh == 0 {
		goto W
	}
	av = f
	aw = aa
X:
	ei = m.G1
	if ei == 0 {
		goto Y
	}
	ax = av
	ay = aw
Z:
	ej = m.G1
	if ay != 0 {
		goto aa
	}
	bM = 1
ab:
	if bM != 0 {
		goto ac
	}
	az = ax
ad:
	en = m.G1
	if en == 0 {
		goto ae
	}
	aA = az
	aB = ay
	aC = B
af:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(i == 8) != 0 {
		goto ag
	}
	a0 = aA
ah:
	ew = m.G1
	if ew == 0 {
		goto ai
	}
	bS = aC
aj:
	a1 = a0
	a2 = aB
	a3 = bS
ak:
	ey = m.G1
	if ey == 0 {
		goto al
	}
	ab = a1
	a8 = c
am:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(i == 9) != 0 {
		goto an
	}
	a9 = a8
ao:
	eF = m.G1
	if eF == 0 {
		goto ap
	}
	bZ = ab
	aD = a9
	D = a2
	ac = y
	b0 = a3
	ad = H
	ae = Q
	af = C
aq:
	eG = m.G1
	if eG == 0 {
		goto ar
	}
	b1 = bZ
	G = ac
	R = e
as:
	b2 = b1
	aE = aD
	I = d
	aF = b0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = m.G1
	if eI != 0 {
		goto au
	}
	aG = I - aE
av:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(i == 10) != 0 {
		goto aw
	}
	F = aG
ax:
	eM = m.G1
	if eM == 0 {
		goto ay
	}
	aH = aE
az:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(i == 11) != 0 {
		goto aA
	}
	ba = aH
aB:
	eR = m.G1
	if eR == 0 {
		goto aC
	}
	ag = ba
	aI = I
	ah = aF
aD:
	eS = m.G1
	if eS|ah == 0 {
		goto aE
	}
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(i == 12) != 0 {
		goto aF
	}
	ai = aI
aG:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(i == 13) != 0 {
		goto aH
	}
	bb = ag
aI:
	eZ = m.G1
	if eZ == 0 {
		goto aJ
	}
	b6 = bb
	b7 = ai
aK:
	aJ = b6
	aj = b7
aL:
	e1 = m.G1
	if e1 == 0 {
		goto aM
	}
aN:
	S = aj
	T = G
c:
	e3 = m.G1
	if e3 != 0 {
		goto aO
	}
	b8 = S - g
aP:
	E = b8
b:
	e4 = m.G1
	if e4 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 52
	cd = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	cf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(x)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(x)+40))
	co = *(*int32)(unsafe.Add(a, uint32(x)+44))
	cp = *(*int32)(unsafe.Add(a, uint32(x)+48))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f = ce
	c = cq
	bc = cf
	ak = cg
	bd = ci
	be = ch
	al = cj
	bf = ck
	K = cl
	am = cn
	bg = cm
	L = co
	N = cp
	goto k
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = w
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = v
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 52
	m.StepsLeft = b
	return 0
l:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	i = cx
	goto m
n:
	cz = m.G0
	bh = 16
	aK = cz - bh
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = c
	bi = f + bh
	bj = f + 12
	cA = *(*int32)(unsafe.Add(a, uint32(bj)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cB&32 != 0 {
		goto aR
	}
	bk = bi
aS:
	bl = bj
	O = cA
	g = bk
	U = aK
	goto o
aR:
	cC = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = cC
	goto aS
p:
	if O != 0 {
		cE = *(*int32)(unsafe.Add(a, _consts[110]))
		d = O + g
		V = base.B2i32(cE != c)
		goto q
	}
	E = 0
	goto b
r:
	bm = cF
	goto s
t:
	cG = m.G1
	bn = 0
	if base.B2i32(cG == bn)|base.B2i32(i == bn) != 0 {
		goto aT
	}
	aL = O
aU:
	cJ = m.G1
	if cJ == 0 {
		E = aL
		goto b
	}
	j = aL
	goto u
aT:
	m.StepsLeft = b - 1
	cH = Fn7635(m, f, d, g)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		k = f
		l = c
		n = d
		o = ak
		p = O
		q = al
		r = V
		s = K
		t = am
		u = L
		v = N
		w = 0
		goto a
	}
	aL = cH
	goto aU
v:
	bo = 0
	cL = m.G1
	if cL == 2 {
		goto aV
	}
	an = f
	bq = bo
aW:
	cS = m.G1
	if cS != 0 {
		goto aX
	}
	aM = 0
aY:
	cT = m.G1
	cU = m.G1
	if cU == 2 {
		goto aZ
	}
	br = bo
a0:
	if base.B2i32(cT == 0)|base.B2i32(br == 0) != 0 {
		goto a1
	}
	aN = an
a2:
	c3 = m.G1
	if c3 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bv = 1
	df = m.G1
	if df == bv {
		k = f
		l = c
		n = d
		o = ak
		p = j
		q = al
		r = V
		s = K
		t = am
		u = L
		v = N
		w = bv
		goto a
	}
	ao = bu
	goto w
a4:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = an
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aM
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	bu = 0
	goto e
aV:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 8
	cP = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	cR = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	an = cQ
	bq = cR
	goto aW
aX:
	aM = bq
	goto aY
aZ:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	br = c0
	goto a0
a1:
	m.StepsLeft = b - 1
	c1 = Fn3537(m, an)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto a4
	}
	aN = c1
	goto a2
a3:
	if aN < 0 {
		aO = aM
		goto f
	}
	bs = aN & 16777215
	c4 = *(*int32)(unsafe.Add(a, _consts[77]))
	if c4 <= bs {
		aO = 0
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bs<<4)+uint32(_consts[78])))
	aO = c5
f:
	bu = aO
	goto e
x:
	aP = c + 16
	dh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if di&32 != 0 {
		goto a5
	}
	bw = aP
a6:
	e = dh
	B = aP
	h = bw
	goto y
a5:
	dj = *(*int32)(unsafe.Add(a, uint32(aP)))
	bw = dj
	goto a6
z:
	if e == 0 {
		goto a7
	}
	do = base.B2i32(j < e)
	if j < e {
		E = j
		goto b
	}
	aR = do
	goto A
a7:
	aQ = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	dl = base.B2i32(1 < aQ)
	if 1 < aQ {
		bZ = dl
		aD = aQ
		D = ao
		ac = j
		b0 = B
		ad = K
		ae = L
		af = N
		goto aq
	}
	if uint32(d) <= uint32(g) {
		S = d
		T = j
		goto c
	}
	ap = d
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = ap - 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if dm != 10 {
		S = ap
		T = j
		goto c
	}
	if uint32(aq) <= uint32(g) {
		goto a9
	}
	bx = ap - 2
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if dn == 13 {
		goto ba
	}
	by = aq
bb:
	ar = by
bc:
	if uint32(g) < uint32(ar) {
		ap = ar
		goto a8
	}
	S = ar
	T = j
	goto c
a9:
	ar = aq
	goto bc
ba:
	by = bx
	goto bb
B:
	bz = 0
	dq = m.G1
	if dq == 2 {
		goto bd
	}
	as = c
	bB = bz
be:
	dx = m.G1
	if dx != 0 {
		goto bf
	}
	aS = 0
bg:
	dy = m.G1
	dz = m.G1
	if dz == 2 {
		goto bh
	}
	bC = bz
bi:
	if base.B2i32(dy == 0)|base.B2i32(bC == 0) != 0 {
		goto bj
	}
	aT = as
bk:
	dI = m.G1
	if dI == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dU = m.G1
	if dU == 1 {
		k = f
		l = c
		n = d
		o = aR
		p = j
		q = e
		r = B
		s = K
		t = h
		u = L
		v = N
		w = 2
		goto a
	}
	W = bF
	goto C
bm:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = as
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = aS
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 8
	bF = 0
	goto g
bd:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(bA)))
	dw = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	as = dv
	bB = dw
	goto be
bf:
	aS = bB
	goto bg
bh:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bC = dF
	goto bi
bj:
	m.StepsLeft = b - 1
	dG = Fn3537(m, as)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto bm
	}
	aT = dG
	goto bk
bl:
	if aT < 0 {
		aU = aS
		goto h
	}
	bD = aT & 16777215
	dJ = *(*int32)(unsafe.Add(a, _consts[77]))
	if dJ <= bD {
		aU = 0
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bD<<4)+uint32(_consts[78])))
	aU = dK
h:
	bF = aU
	goto g
D:
	bG = e + h
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bG-1))))
	dX = *(*int32)(unsafe.Add(a, uint32(W+12)))
	at = base.B2i32(dX != e)
	J = bG
	C = dW
	goto E
F:
	if at != 0 {
		aa = W
		y = j
		H = at
		goto d
	}
	X = base.B2i32(e != 1)
	goto G
H:
	if X != 0 {
		Y = W
		Z = j
		goto L
	}
	bH = base.B2i32(C != 10)
	if C != 10 {
		aa = bH
		y = j
		H = X
		goto d
	}
	aV = bH
	goto I
J:
	m.StepsLeft = b - 1
	d1 = Fn7635(m, f, d, g)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = f
		l = c
		n = d
		o = aV
		p = j
		q = e
		r = B
		s = X
		t = h
		u = J
		v = C
		w = 3
		goto a
	}
	aW = d1
	goto K
M:
	d5 = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	P = d5
	goto N
O:
	m.StepsLeft = b - 1
	d7 = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, h, J, Y)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		k = f
		l = c
		n = d
		o = Y
		p = Z
		q = e
		r = B
		s = P
		t = h
		u = J
		v = C
		w = 4
		goto a
	}
	au = d7
	goto P
Q:
	bI = base.B2i32(au == 0)
	if au == 0 {
		aa = bI
		y = Z
		H = P
		goto d
	}
	aX = bI
	goto R
S:
	m.StepsLeft = b - 1
	eb = Fn7635(m, f, d, g)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		k = f
		l = c
		n = d
		o = aX
		p = Z
		q = e
		r = B
		s = P
		t = h
		u = J
		v = C
		w = 5
		goto a
	}
	aY = eb
	goto T
U:
	m.StepsLeft = b - 1
	ef = Fn3571(m, f, c)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		k = f
		l = c
		n = d
		o = aa
		p = y
		q = e
		r = B
		s = H
		t = h
		u = J
		v = C
		w = 6
		goto a
	}
	Q = ef
	goto V
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	av = bJ & 3145728
	aw = bJ
	goto X
Y:
	if av != 0 {
		a1 = av
		a2 = aw
		a3 = B
		goto ak
	}
	bK = 127
	bL = int32(uint32(aw)>>22) & bK
	ax = bL
	ay = base.B2i32(bL != bK)
	goto Z
aa:
	bM = ej
	goto ab
ac:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(i == 7) != 0 {
		goto bn
	}
	bN = ax
bo:
	az = bN
	goto ad
bn:
	m.StepsLeft = b - 1
	el = Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		k = ax
		l = c
		n = d
		o = ay
		p = y
		q = e
		r = B
		s = H
		t = h
		u = Q
		v = C
		w = 7
		goto a
	}
	bN = el
	goto bo
ae:
	bO = 0
	if az < bO {
		aZ = bO
		goto i
	}
	bP = az & 16777215
	eo = *(*int32)(unsafe.Add(a, _consts[77]))
	if eo <= bP {
		aZ = 0
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bP<<4)+uint32(_consts[78])))
	aZ = ep
i:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eq&32 != 0 {
		goto bp
	}
	bQ = B
bq:
	es = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aA = aZ
	aB = es
	aC = bQ
	goto af
bp:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	bQ = er
	goto bq
ag:
	m.StepsLeft = b - 1
	eu = Fn7509(m, aC, aB, aA)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		k = aA
		l = c
		n = d
		o = aB
		p = y
		q = e
		r = aC
		s = H
		t = h
		u = Q
		v = C
		w = 8
		goto a
	}
	a0 = eu
	goto ah
ai:
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = ex&-3145729 | a0
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	bS = bR
	goto aj
al:
	if a1 == 3145728 {
		E = y
		goto b
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	if C != ez {
		E = y
		goto b
	}
	bT = d - e
	bU = base.B2i32(e < 2)
	if bU == 0 {
		goto br
	}
	bY = bU
bs:
	ab = bT
	a8 = bY
	goto am
br:
	if e != 0 {
		goto bt
	}
bu:
	a7 = 0
bv:
	if a7 != 0 {
		E = y
		goto b
	}
	bY = a7
	goto bs
bt:
	a4 = h
	a5 = bT
	bV = e
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	bW = eA - eB
	if bW != 0 {
		a7 = bW
		goto bv
	}
	a6 = 1
	bX = bV - a6
	if bX != 0 {
		a4 = a4 + a6
		a5 = a5 + a6
		bV = bX
		goto bw
	}
	goto bu
an:
	m.StepsLeft = b - 1
	eD = Fn7078(m, Q, g, ab, d)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		k = ab
		l = a8
		n = d
		o = a2
		p = y
		q = e
		r = a3
		s = H
		t = h
		u = Q
		v = C
		w = 9
		goto a
	}
	a9 = eD
	goto ao
ap:
	if ab != a9 {
		*(*int32)(unsafe.Add(a, uint32(U)+8)) = U + 12
		E = y
		goto b
	}
	E = y - e
	goto b
ar:
	eH = base.B2i32(ac < aD)
	if ac < aD {
		S = d
		T = ac
		goto c
	}
	b1 = eH
	G = D + 12
	R = D + 16
	goto as
au:
	aG = b2
	goto av
aw:
	m.StepsLeft = b - 1
	eK = Fn7078(m, D, g, aG, I)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		k = aG
		l = aE
		n = I
		o = D
		p = G
		q = R
		r = aF
		s = ad
		t = h
		u = ae
		v = af
		w = 10
		goto a
	}
	F = eK
	goto ax
ay:
	eN = *(*int32)(unsafe.Add(a, uint32(R)))
	aH = eN
	goto az
aA:
	m.StepsLeft = b - 1
	eP = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, F, I, D)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		k = F
		l = aH
		n = I
		o = D
		p = G
		q = R
		r = aF
		s = ad
		t = h
		u = ae
		v = af
		w = 11
		goto a
	}
	ba = eP
	goto aB
aC:
	if ba == 0 {
		S = I
		T = G
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	b4 = F - b3
	ag = b3
	aI = b4
	ah = base.B2i32(uint32(g) <= uint32(b4))
	goto aD
aE:
	aJ = ag
	aj = F
	goto aL
aF:
	m.StepsLeft = b - 1
	eU = Fn7078(m, D, g, aI, F)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		k = F
		l = ag
		n = aI
		o = D
		p = G
		q = R
		r = ah
		s = ad
		t = h
		u = ae
		v = af
		w = 12
		goto a
	}
	ai = eU
	goto aG
aH:
	m.StepsLeft = b - 1
	eX = Fn3579(m, ai, F, 0, D)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		k = F
		l = ag
		n = ai
		o = D
		p = G
		q = R
		r = ah
		s = ad
		t = h
		u = ae
		v = af
		w = 13
		goto a
	}
	bb = eX
	goto aI
aJ:
	if bb == 13 {
		goto bx
	}
	b5 = F
by:
	e0 = *(*int32)(unsafe.Add(a, uint32(G)))
	b6 = e0
	b7 = b5
	goto aK
bx:
	b5 = ai
	goto by
aM:
	e2 = base.B2i32(aJ <= aj-g)
	if aJ <= aj-g {
		b2 = e2
		aE = aJ
		I = aj
		aF = ah
		goto at
	}
	goto aN
aO:
	b8 = T
	goto aP
aQ:
	m.G0 = U + 16
	m.StepsLeft = b
	return E
}
func Fn8226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bH, fB, fC, fD, fE, fF, Y, fG, fH, fI, fJ, fK, ai, aj, u, c9 int32
	var da, fL, fM, fN, fO, fP, fQ, fR, d, fS, fT, db, aR, F, fU, aS int32
	var v, fV, ak, fW, al, am, fX, fY, dc, fZ, f0, dd, w, f1, de, aT int32
	var f2, f3, f4, f5, f6, f7, df, f8, f9, aU, bI, ga, gb, gc, gd, ge int32
	var gf, gg, gh, dg, gi, gj, dh, gk, gl, gm, gn, gp, gq, gr, di, gs int32
	var gt, gu, dj, dk, gv, aV, gw, dl, gx, gy, gz, gA, gB, bJ, gC, gD int32
	var gE, aW, bK, dm, gF, gG, gH, gI, gJ, gK, gL, dn, gM, gN, bL, gO int32
	var do, gP, gQ, dp, gR, gS, gT, gU, gV, gW, gX, bM, gY, gZ, g0, dq int32
	var g1, dr, an, Z, c, g2, ao, g3, g4, g5, g6, g7, ap, g8, g9, ha int32
	var hb, hc, x, aq, ar, ds, dt, hd, he, hf, hg, hh, hi, hj, aX, hk int32
	var hl, du, aa, as, hm, hn, dv, dw, bN, at, au, ho, aY, bO, bP, hp int32
	var dx, hq, hr, dy, hs, dz, ht, aZ, hu, av, aw, ax, hv, dA, hw, hx int32
	var dB, dC, dD, hy, hz, hA, bQ, hB, hC, hD, bR, bS, bT, bU, hE, hF int32
	var hG, hH, hI, hJ, ay, hK, hL, hM, dE, hN, k, hO, a0, hP, dF, dG int32
	var bV, hQ, dH, hR, hS, hT, hU, hV, bW, hW, dI, hX, hY, hZ, h0, h1 int32
	var h2, h3, dJ, h4, dK, h5, a1, h6, dL, dM, h7, h8, y, h9, dN, dO int32
	var dP, ia, dQ, ib, ic, id, ie, ig, ih, ii, bX, ij, ik, il, bY, im int32
	var bZ, in, dR, io, dS, Q, ip, a2, iq, b0, b1, b2, dT, dU, dV, b3 int32
	var ir, b4, is, it, iu, iv, iw, a3, ix, iy, iz, iA, p, G, dW, dX int32
	var iB, iC, iD, iE, iF, iG, iH, az, iI, iJ, b5, a4, a5, iK, dY, dZ int32
	var d0, b6, iL, d1, iM, iN, b7, iO, r, a6, iP, aA, iQ, iR, a7, iS int32
	var b8, iT, iU, b9, iV, R, iW, iX, iY, ca, iZ, i0, i1, d2, cb, i2 int32
	var a8, a9, ba, bb, i3, i4, i5, i6, i7, i8, bc, i9, ja, jb, d3, jc int32
	var d4, d5, q, jd, cc, je, jf, d6, jg, jh, l, d7, d8, ji, d9, ea int32
	var eb, n, cd, jj, ce, jk, jl, jm, jn, jo, cf, jp, jq, jr, bd, ab int32
	var ec, js, jt, ju, jv, jw, jx, jy, ed, jz, jA, ee, ac, jB, ef, jC int32
	var jD, H, jE, eg, eh, jF, jG, cg, ei, be, ch, aB, ci, ej, ek, jH int32
	var cj, jI, el, ck, jJ, jK, jL, jM, jN, jO, cl, jP, jQ, jR, em, jS int32
	var bf, jT, jU, bg, jV, aC, jW, jX, jY, jZ, j0, z, j1, j2, j3, j4 int32
	var j5, j6, j7, j8, j9, aD, cm, cn, co, cp, cq, en, cr, cs, ka, kb int32
	var kc, kd, ke, kf, kg, ct, kh, ki, cu, I, kj, eo, kk, kl, cv, km int32
	var ep, eq, S, er, cw, cx, cy, kn, ko, cz, cA, cB, bh, cC, cD, kp int32
	var kq, es, kr, et, ks, eu, ev, ew, ex, kt, ku, kv, kw, kx, ky, A int32
	var kz, kA, kB, ey, kC, ad, kD, ez, kE, eA, s, B, kF, aE, J, kG int32
	var bi, kH, eB, eC, cE, kI, eD, kJ, kK, kL, kM, kN, cF, kO, eE, kP int32
	var kQ, kR, kS, kT, kU, kV, eF, kW, eG, kX, bj, kY, eH, eI, kZ, k0 int32
	var C, k1, eJ, eK, eL, k2, eM, k3, k4, k5, k6, k7, k8, k9, cG, la int32
	var lb, lc, cH, ld, cI, le, eN, lf, eO, aF, lg, bk, lh, li, lj, lk int32
	var ll, bl, lm, ln, lo, lp, o, ae, eP, bm, lq, lr, ls, lt, lu, lv int32
	var lw, bn, lx, ly, eQ, cJ, aG, lz, aH, cK, cL, aI, bo, eR, eS, eT int32
	var af, lA, lB, lC, eU, lD, lE, cM, lF, aJ, lG, lH, cN, lI, lJ, eV int32
	var bp, aK, lK, eW, eX, lL, lM, lN, cO, cP, cQ, lO, lP, lQ, lR, lS int32
	var lT, bq, lU, lV, lW, eY, lX, K, lY, lZ, l3, l4, l5, l6, eZ, l7 int32
	var l8, br, cR, l9, ma, mb, mc, md, me, mf, mg, e0, mh, mi, e1, mj int32
	var mk, ml, mm, mn, mo, mp, e2, mq, mr, ms, e3, mt, bs, mu, bt, mv int32
	var e4, cS, e5, cT, e6, bu, bv, mw, cU, mx, my, mz, mA, mB, cV, mC int32
	var mD, mE, aL, e7, e8, mF, mG, mH, mI, mJ, mK, mL, e9, mM, fa, mN int32
	var bw, bx, mO, fb, cW, mP, mQ, T, mR, cX, fc, mS, fd, fe, mT, mU int32
	var mV, mW, mX, mY, cY, mZ, m0, m1, ff, m2, cZ, m3, U, fg, m4, by int32
	var m5, fh, fi, fj, bz, m6, m7, m8, c0, m9, ag, aM, na, nb, fk, nc int32
	var nd, fl, V, aN, ne, nf, bA, ng, fm, nh, ni, c1, nj, bB, c2, c3 int32
	var c4, nk, fn, nl, nm, fo, fp, fq, fr, nn, no, c5, np, nq, nr, e int32
	var f, g, h, i, ns, nt, nu, nv, nw, nx, ah, ny, nz, nA int32
	var nB, L, fs, bC, bD, aO, nC, nD, W, ft, fu, N, c6, t, aP, bE int64
	var fv, bF, fw, D, fx, O, bG, aQ, nE, nF, X, fy, fz, P, c7, E int64
	var c8, fA, j int64
	bH = 0
	fB = m.G1
	if fB == 2 {
		goto J
	}
	ai = l0
	aj = l1
	u = l2
	c9 = bH
	da = bH
	L = 0
K:
	fL = m.G1
	if fL == 2 {
		goto L
	}
	d = bH
M:
	fS = m.G1
	if fS == 0 {
		goto N
	}
	aR = c9
	F = da
O:
	fU = m.G1
	if fU == 0 {
		goto P
	}
	aS = ai
	v = aR
Q:
	fV = m.G1
	if fV == 0 {
		goto R
	}
	al = aS
	am = aj
S:
	fX = m.G1
	if fX|am == 0 {
		w = al >> 1
		goto T
	}
	fY = m.G1
	dc = 0
	if base.B2i32(fY == dc)|base.B2i32(d == dc) != 0 {
		goto U
	}
	dd = al
V:
	w = dd
T:
	f1 = m.G1
	if f1 == 0 {
		goto W
	}
	aT = am
X:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 1) != 0 {
		goto Y
	}
	aV = w
Z:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(d == 2) != 0 {
		goto aa
	}
	dr = v
ab:
	an = aV
	Z = aT
	c = dr
f:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(d == 3) != 0 {
		goto ac
	}
	k = u
ad:
	hO = m.G1
	if hO == 0 {
		goto ae
	}
	a0 = an
	bC = L
af:
	hP = m.G1
	if hP == 0 {
		goto ag
	}
	bV = a0
	aO = bC
ah:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(d == 4) != 0 {
		goto ai
	}
	bZ = bV
aj:
	in = m.G1
	if in == 0 {
		Q = bZ
		t = aO
		goto r
	}
	dR = bZ
	c6 = aO
ak:
	io = m.G1
	if io != 0 {
		goto al
	}
	dS = base.I32_wrap_i64(c6)
am:
	Q = dS
	t = c6
r:
	ip = m.G1
	if ip != 0 {
		goto an
	}
	a2 = base.B2i32(Q&1 == 0)
ao:
	iq = m.G1
	if iq == 0 {
		goto ap
	}
	b3 = a2
aq:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(d == 5) != 0 {
		goto ar
	}
	d4 = Q
as:
	d5 = b3
	q = d4
at:
	jd = m.G1
	if jd != 0 {
		goto au
	}
	cc = base.B2i32(q == 0)
av:
	je = m.G1
	if je == 0 {
		goto aw
	}
	n = q
	cd = cc
ax:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(d == 6) != 0 {
		goto ay
	}
	bf = cd
az:
	jT = m.G1
	if jT == 0 {
		goto aA
	}
	bg = bf
	aP = t
aB:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(d == 7) != 0 {
		goto aC
	}
	ad = bg
aD:
	kD = m.G1
	if kD == 0 {
		goto aE
	}
	s = n
	B = ad
	D = aP
b:
	kF = m.G1
	if kF != 0 {
		goto aF
	}
	fx = base.I64_extend_i32_u(s)
aG:
	aE = s
	J = B
	O = fx
c:
	kG = m.G1
	if kG != 0 {
		goto aH
	}
	bi = base.B2i32(O&1 == 0)
aI:
	kH = m.G1
	if kH == 0 {
		goto aJ
	}
	cE = bi
	aQ = O
aK:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(d == 8) != 0 {
		goto aL
	}
	cI = cE
aM:
	le = m.G1
	if le == 0 {
		aF = cI
		E = aQ
		goto s
	}
	eN = cI
	c7 = aQ
aN:
	lf = m.G1
	if lf != 0 {
		goto aO
	}
	eO = base.I32_wrap_i64(c7)
aP:
	aF = eO
	E = c7
s:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(d == 9) != 0 {
		goto aQ
	}
	K = aF
aR:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(d == 10) != 0 {
		goto aS
	}
	bs = J
aT:
	mu = m.G1
	if mu == 0 {
		goto aU
	}
	bt = bs
aV:
	mv = m.G1
	if mv == 0 {
		goto aW
	}
	bu = K
	bv = bt
aX:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(d == 11) != 0 {
		goto aY
	}
	cZ = bu
aZ:
	m3 = m.G1
	if m3 == 0 {
		V = cZ
		aN = bv
		goto d
	}
	U = cZ
	fg = bv
a0:
	m4 = m.G1
	if m4 != 0 {
		goto a1
	}
	by = base.B2i32(c == 0)
a2:
	m5 = m.G1
	if m5 == 0 {
		goto a3
	}
	bz = by
a4:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(d == 12) != 0 {
		goto a5
	}
	c0 = U
a6:
	m9 = m.G1
	if m9 == 0 {
		V = c0
		aN = bz
		goto d
	}
	ag = c0
	aM = bz
g:
	na = m.G1
	if na == 0 {
		goto a7
	}
a8:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(d == 13) != 0 {
		goto a9
	}
	fl = ag
ba:
	V = fl
	aN = aM
d:
	ne = m.G1
	if ne == 0 {
		goto bb
	}
	bA = aN
bc:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(d == 14) != 0 {
		goto bd
	}
	c1 = V
be:
	nj = m.G1
	if nj == 0 {
		goto bf
	}
	bB = c1
	c2 = bA
	c3 = k
	c4 = c
	c8 = E
bg:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(d == 15) != 0 {
		goto bh
	}
bi:
	nm = m.G1
	if nm == 0 {
		goto bj
	}
	fo = bB
	fp = c2
	fq = c3
	fr = c4
	fA = c8
bk:
	nn = m.G1
	if nn == 0 {
		goto bl
	}
	c5 = fo
bm:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(d == 16) != 0 {
		goto bn
	}
bo:
	nr = m.G1
	if nr == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 28
	fF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(Y)))
	fH = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	nB = *(*int64)(unsafe.Add(a, uint32(Y)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	fJ = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	fK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ai = fG
	aj = fK
	u = fH
	c9 = fI
	da = fJ
	L = nB
	goto K
a:
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = i
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 4
	nx = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = e
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(ah)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = F
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 28
	m.StepsLeft = b
	return 0
L:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	d = fR
	goto M
N:
	fT = m.G0
	db = fT - 16
	m.G0 = db
	aR = base.B2i32(2 <= uint32(ai))
	F = db
	goto O
P:
	if aR != 0 {
		bB = ai
		c2 = aj
		c3 = u
		c4 = aR
		c8 = L
		goto bg
	}
	aS = base.B2i32(ai == 0)
	v = 3
	goto Q
R:
	if aS != 0 {
		an = aS
		Z = aj
		c = v
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	fW = base.B2i32(ak == 2)
	if ak == 2 {
		an = ak
		Z = fW
		c = v
		goto f
	}
	al = ak
	am = base.B2i32(ak&1 == 0)
	goto S
U:
	m.StepsLeft = b - 1
	fZ = Fn5870(m, al)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		e = al
		f = am
		g = u
		h = v
		j = L
		i = 0
		goto a
	}
	dd = fZ
	goto V
W:
	if w < 0 {
		fo = w
		fp = am
		fq = u
		fr = v
		fA = L
		goto bk
	}
	de = base.B2i32(w == 0)
	if w == 0 {
		an = w
		Z = de
		c = v
		goto f
	}
	aT = de
	goto X
Y:
	f3 = m.G1
	if f3 == 2 {
		goto bq
	}
	aU = 10
	bI = w
br:
	ga = m.G1
	gb = m.G1
	if gb == 2 {
		goto bs
	}
	dg = 0
bt:
	if base.B2i32(ga == 0)|base.B2i32(dg == 0) != 0 {
		goto bu
	}
	dh = aU
bv:
	gk = m.G1
	if gk == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dk = 1
	gv = m.G1
	if gv == dk {
		e = w
		f = aT
		g = u
		h = v
		j = L
		i = dk
		goto a
	}
	aV = dj
	goto Z
bq:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 8
	f7 = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(df)))
	f9 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	aU = f8
	bI = f9
	goto br
bx:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = 0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aU
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = bI
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 8
	dj = 0
	goto t
bs:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	dg = gh
	goto bt
bu:
	m.StepsLeft = b - 1
	gi = Fn5878(m, aU, bI)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		goto bx
	}
	dh = gi
	goto bv
bw:
	dj = dh
	goto t
aa:
	dl = 0
	gx = m.G1
	if gx == 2 {
		goto by
	}
	aW = 3
	bK = aV
	dm = dl
bz:
	gF = m.G1
	if gF == 2 {
		goto bA
	}
	dn = dl
bB:
	gM = m.G1
	if gM == 0 {
		goto bC
	}
	bL = dm
bD:
	gO = m.G1
	do = 0
	if base.B2i32(gO == do)|base.B2i32(dn == do) != 0 {
		goto bE
	}
	dp = aW
bF:
	gR = m.G1
	if gR == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	g1 = m.G1
	if g1 == 1 {
		e = aV
		f = aT
		g = u
		h = v
		j = L
		i = 2
		goto a
	}
	dr = dq
	goto ab
by:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 12
	gB = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	gD = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	aW = gC
	bK = gD
	dm = gE
	goto bz
bH:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = 0
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aW
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = bL
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 12
	dq = 0
	goto u
bA:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	dn = gL
	goto bB
bC:
	gN = *(*int32)(unsafe.Add(a, _consts[111]))
	bL = gN
	goto bD
bE:
	m.StepsLeft = b - 1
	gP = Fn6839(m, bL, aW, bK)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		goto bH
	}
	dp = gP
	goto bF
bG:
	dq = dp
	goto u
ac:
	ao = 0
	g3 = m.G1
	if g3 == 2 {
		goto bI
	}
	x = u
	aq = ao
	ar = ao
	ds = ao
	dt = ao
bJ:
	hd = m.G1
	if hd == 2 {
		goto bK
	}
	aX = ao
bL:
	hk = m.G1
	if hk == 0 {
		goto bM
	}
	aa = ds
	as = dt
bN:
	hm = m.G1
	if hm == 0 {
		goto bO
	}
	bN = aq
	at = ar
	au = aa
bP:
	ho = m.G1
	if ho == 0 {
		goto bQ
	}
	bP = bN
bR:
	hp = m.G1
	dx = 0
	if base.B2i32(hp == dx)|base.B2i32(aX == dx) != 0 {
		goto bS
	}
bT:
	hr = m.G1
	if hr == 0 {
		goto bU
	}
	dy = bP
bV:
	hs = m.G1
	if hs == 0 {
		goto bW
	}
	av = dy
	aw = at
	ax = au
h:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(aX == 1) != 0 {
		goto bX
	}
bY:
	hx = m.G1
	if hx == 0 {
		goto bZ
	}
	dB = av
	dC = aw
	dD = ax
b0:
	hy = m.G1
	if hy == 0 {
		goto b1
	}
	bQ = dB
b2:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(aX == 2) != 0 {
		goto b3
	}
b4:
	hD = m.G1
	if hD == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hN = m.G1
	if hN == 1 {
		e = an
		f = Z
		g = u
		h = c
		j = L
		i = 3
		goto a
	}
	k = dE
	goto ad
bI:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 20
	g7 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	g9 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	x = g8
	aq = g9
	ar = hc
	ds = ha
	dt = hb
	goto bJ
i:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = bU
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = x
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = bS
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 20
	dE = 0
	goto v
bK:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	aX = hj
	goto bL
bM:
	hl = m.G0
	du = hl - 16
	m.G0 = du
	aa = base.B2i32(x == 0)
	as = du
	goto bN
bO:
	if aa != 0 {
		av = aq
		aw = ar
		ax = aa
		goto h
	}
	if x&3 != 0 {
		av = aq
		aw = ar
		ax = aa
		goto h
	}
	hn = *(*int32)(unsafe.Add(a, uint32(x)))
	if hn&31 != 12 {
		av = aq
		aw = ar
		ax = aa
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(x+16)))
	dw = dv & -2
	bN = dw
	at = dv
	au = dw
	goto bP
bQ:
	aY = bN
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 18079216 {
		dy = aY
		goto bV
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aY+52)))
	if bO != 0 {
		aY = bO
		goto b6
	}
	bP = bO
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn3988(m, au, 18079216)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		bR = bP
		bS = at
		bT = au
		bU = 0
		goto i
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	dz = x + 20
	if at&1 == 0 {
		goto b7
	}
	aZ = dz
b8:
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+28))))
	if hu&14336 == 6144 {
		dB = aZ
		dC = at
		dD = au
		goto b0
	}
	m.G0 = as + 16
	dE = aZ
	goto v
b7:
	ht = *(*int32)(unsafe.Add(a, uint32(dz)))
	aZ = ht
	goto b8
bX:
	m.StepsLeft = b - 1
	Fn3989(m, x, 16876733)
	a = m.M
	b = m.StepsLeft
	dA = 1
	hw = m.G1
	if hw == dA {
		bR = av
		bS = aw
		bT = ax
		bU = dA
		goto i
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	hz = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	hA = Fn6026(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as))) = hA
	bQ = hz
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn3962(m, bQ, 16994321, as)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		bR = bQ
		bS = dC
		bT = dD
		bU = 2
		goto i
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	fs = *(*int64)(unsafe.Add(a, uint32(k)))
	a0 = base.B2i32(fs&1 == 0)
	bC = fs
	goto af
ag:
	if a0 != 0 {
		dR = a0
		c6 = bC
		goto ak
	}
	bD = bC >> 1
	dF = base.B2i32(2147483647 < uint64(bD+1073741824))
	if dF != 0 {
		bV = dF
		aO = bD
		goto ah
	}
	dG = 1
	Q = base.I32_wrap_i64(bD)<<(uint(dG)%32) | dG
	t = bD
	goto r
ai:
	dH = 0
	hR = m.G1
	if hR == 2 {
		goto b9
	}
	W = aO
	dI = dH
	ft = 0
ca:
	hX = m.G1
	if hX == 2 {
		goto cb
	}
	dJ = dH
cc:
	h4 = m.G1
	if h4 == 0 {
		goto cd
	}
	a1 = dI
	N = ft
ce:
	h6 = m.G1
	dL = 0
	if base.B2i32(h6 == dL)|base.B2i32(dJ == dL) != 0 {
		goto cf
	}
	y = a1
cg:
	h9 = m.G1
	if h9 == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	im = m.G1
	if im == 1 {
		e = bV
		f = Z
		g = k
		h = c
		j = aO
		i = 4
		goto a
	}
	bZ = bY
	goto aj
b9:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 20
	hV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(hV)))
	nC = *(*int64)(unsafe.Add(a, uint32(bW)))
	nD = *(*int64)(unsafe.Add(a, uint32(bW)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	W = nC
	dI = hW
	ft = nD
	goto ca
ci:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int64)(unsafe.Add(a, uint32(bX))) = W
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(bX)+12)) = N
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 20
	bY = 0
	goto j
cb:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	dJ = h3
	goto cc
cd:
	if !(uint64(W+1073741824) <= 2147483647) {
		fu = W >> 63
		h5 = *(*int32)(unsafe.Add(a, _consts[20]))
		a1 = h5
		N = fu ^ W - fu
		goto ce
	}
	dK = 1
	bY = base.I32_wrap_i64(W)<<(uint(dK)%32) | dK
	goto j
cf:
	dM = 1
	m.StepsLeft = b - 1
	h7 = Fn3221(m, a1, 2, dM)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == dM {
		goto ci
	}
	y = h7
	goto cg
ch:
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	if dN&16384 != 0 {
		goto cj
	}
	ia = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int64)(unsafe.Add(a, uint32(ia))) = N
	if 4294967296 <= uint64(N) {
		goto ck
	}
	dQ = base.B2i32(base.I32_wrap_i64(N) != 0)
cl:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = dQ
cm:
	if W < 0 {
		goto cn
	}
co:
	bY = y
	goto j
cj:
	*(*int64)(unsafe.Add(a, uint32(y+12))) = N
	if base.I32_wrap_i64(N) != 0 {
		goto cp
	}
	dO = 0
cq:
	if 4294967296 <= uint64(N) {
		goto cr
	}
	dP = dO
cs:
	*(*int32)(unsafe.Add(a, uint32(y))) = dN&-16744449 | dP
	goto cm
cp:
	dO = 32768
	goto cq
cr:
	dP = 65536
	goto cs
ck:
	dQ = 2
	goto cl
cn:
	ib = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ib & -8193
	goto co
al:
	dS = dR
	goto am
an:
	a2 = Z
	goto ao
ap:
	if a2 != 0 {
		dV = a2
		goto w
	}
	b0 = Q >> 1
	b1 = 1000000000
	b2 = base.I32_div_s(b0, b1)
	dT = base.B2i32(b2*b1 != b0)
	if b2*b1 != b0 {
		dV = dT
		goto w
	}
	dU = 1
	d5 = dT
	q = b2<<(uint(dU)%32) | dU
	goto at
w:
	b3 = dV
	goto aq
ar:
	b4 = 0
	is = m.G1
	if is == 2 {
		goto ct
	}
	p = Q
	G = 2000000001
	dW = b4
	dX = b4
cu:
	iB = m.G1
	if iB == 2 {
		goto cv
	}
	az = b4
cw:
	iI = m.G1
	if iI == 0 {
		goto cx
	}
	a4 = dW
	a5 = dX
cy:
	iK = m.G1
	if iK == 0 {
		goto cz
	}
	b6 = a4
cA:
	iL = m.G1
	d1 = 0
	if base.B2i32(iL == d1)|base.B2i32(az == d1) != 0 {
		goto cB
	}
	b7 = G
cC:
	iO = m.G1
	if iO == 0 {
		cb = b7
		goto x
	}
	r = b7
	a6 = b6
k:
	iP = m.G1
	if iP != 0 {
		goto cD
	}
	aA = base.B2i32(r == 0)
cE:
	iQ = m.G1
	if iQ == 0 {
		goto cF
	}
	a7 = r
cG:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(az == 1) != 0 {
		goto cH
	}
	b9 = a7
cI:
	iV = m.G1
	if iV == 0 {
		cb = b9
		goto x
	}
	R = b9
l:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(az == 2) != 0 {
		goto cJ
	}
	ca = p
cK:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(az == 3) != 0 {
		goto cL
	}
	d2 = R
cM:
	cb = d2
x:
	i2 = m.G1
	if i2 == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jc = m.G1
	if jc == 1 {
		e = Q
		f = b3
		g = k
		h = c
		j = t
		i = 5
		goto a
	}
	d4 = d3
	goto as
ct:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 16
	iw = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, uint32(a3)))
	iy = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	p = ix
	G = iA
	dW = iy
	dX = iz
	goto cu
e:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = bb
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = a8
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = a5
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 16
	d3 = 0
	goto y
cv:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	az = iH
	goto cw
cx:
	iJ = m.G0
	b5 = iJ - 16
	m.G0 = b5
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = G
	a4 = base.B2i32(p == 0)
	a5 = b5
	goto cy
cz:
	if a4 != 0 {
		r = G
		a6 = a4
		goto k
	}
	dY = p & 3
	if dY != 0 {
		r = G
		a6 = dY
		goto k
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(p)))
	d0 = base.B2i32(dZ&31 != 14)
	if dZ&31 != 14 {
		r = G
		a6 = d0
		goto k
	}
	b6 = d0
	goto cA
cB:
	m.StepsLeft = b - 1
	iM = Fn3474(m, p, G)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		a8 = p
		a9 = G
		ba = b6
		bb = 0
		goto e
	}
	b7 = iM
	goto cC
cD:
	aA = a6
	goto cE
cF:
	if aA != 0 {
		R = r
		goto l
	}
	if r&3 != 0 {
		R = r
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(r)))
	if iR&31 != 4 {
		R = r
		goto l
	}
	a7 = a5 + 12
	goto cG
cH:
	b8 = 1
	m.StepsLeft = b - 1
	iT = Fn8681(m, p, 3729, b8, a7)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == b8 {
		a8 = p
		a9 = a7
		ba = aA
		bb = b8
		goto e
	}
	b9 = iT
	goto cI
cJ:
	m.StepsLeft = b - 1
	iX = Fn6061(m, p, 15, 16851414, 16831807)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		a8 = p
		a9 = R
		ba = aA
		bb = 2
		goto e
	}
	ca = iX
	goto cK
cL:
	m.StepsLeft = b - 1
	i0 = Fn6848(m, ca, R)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		a8 = ca
		a9 = R
		ba = aA
		bb = 3
		goto e
	}
	d2 = i0
	goto cM
cN:
	m.G0 = a5 + 16
	d3 = cb
	goto y
au:
	cc = d5
	goto av
aw:
	if cc != 0 {
		l = q
		goto m
	}
	if q&3 != 0 {
		l = q
		goto m
	}
	jf = *(*int32)(unsafe.Add(a, uint32(q)))
	if jf&31 != 15 {
		l = q
		goto m
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	jg = base.B2i32(d6 != 3)
	if d6 != 3 {
		s = q
		B = jg
		D = t
		goto b
	}
	jh = *(*int32)(unsafe.Add(a, uint32(q+12)))
	l = jh
m:
	d7 = 0
	d8 = base.B2i32(l&1 == d7)
	if d8 == d7 {
		goto cO
	}
	ji = base.B2i32(l == 0)
	if l == 0 {
		s = l
		B = ji
		D = t
		goto b
	}
	d9 = l & 2
	if d9 != 0 {
		s = l
		B = d9
		D = t
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l)))
	eb = base.B2i32(ea&31 != 10)
	if ea&31 != 10 {
		s = l
		B = eb
		D = t
		goto b
	}
	n = l
	cd = eb
	goto ax
cO:
	aE = l
	J = d8
	O = base.I64_extend_i32_s(l)
	goto c
ay:
	ce = 0
	jk = m.G1
	if jk == 2 {
		goto cP
	}
	bd = n
	ab = ce
	ec = ce
cQ:
	js = m.G1
	if js == 2 {
		goto cR
	}
	ed = ce
cS:
	jz = m.G1
	if jz == 0 {
		goto cT
	}
	ac = ec
cU:
	jB = m.G1
	ef = 0
	if base.B2i32(jB == ef)|base.B2i32(ed == ef) != 0 {
		goto cV
	}
	H = bd
cW:
	jE = m.G1
	if jE == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	jS = m.G1
	if jS == 1 {
		e = n
		f = cd
		g = k
		h = c
		j = t
		i = 6
		goto a
	}
	bf = em
	goto az
cP:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 12
	jo = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(cf)))
	jq = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	bd = jp
	ab = jr
	ec = jq
	goto cQ
cY:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = 0
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 4
	jO = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = bd
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = ac
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 12
	em = 0
	goto z
cR:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	ed = jy
	goto cS
cT:
	jA = m.G0
	ee = jA - 16
	m.G0 = ee
	ac = ee
	goto cU
cV:
	m.StepsLeft = b - 1
	jC = Fn6067(m, bd)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		goto cY
	}
	H = jC
	goto cW
cX:
	if H&1 != 0 {
		goto cZ
	}
	eh = *(*int32)(unsafe.Add(a, uint32(H)))
	if eh&16384 == 0 {
		goto c0
	}
	cg = H + 12
	ei = int32(uint32(eh)>>15) & 511
c1:
	be = cg
	ch = ei<<2 + cg
c2:
	aB = ch
	ci = be - ch
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aB) <= uint32(be) {
		goto c4
	}
	ej = 4
	ek = aB - ej
	jH = *(*int32)(unsafe.Add(a, uint32(ek)))
	if jH == 0 {
		aB = ek
		ci = ci + ej
		goto c3
	}
c4:
	if aB == be {
		goto c5
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aB-4)))
	el = base.I32_clz(jI)
	if ab != 0 {
		goto c6
	}
c7:
	ck = 0 - (ci + int32(uint32(el)>>3))
A:
	m.G0 = ac + 16
	em = ck
	goto z
cZ:
	eg = H >> 31
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = H>>1 ^ eg - eg
	be = ac + 12
	ch = ac + 16
	goto c2
c0:
	jF = *(*int32)(unsafe.Add(a, uint32(H+16)))
	jG = *(*int32)(unsafe.Add(a, uint32(H+12)))
	cg = jF
	ei = jG
	goto c1
c5:
	cj = 0
	if ab == cj {
		ck = cj
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ck = cj
	goto A
c6:
	*(*int32)(unsafe.Add(a, uint32(ab))) = el & 7
	goto c7
aA:
	jU = base.B2i32(8 < uint32(bf))
	if 8 < uint32(bf) {
		s = n
		B = jU
		D = t
		goto b
	}
	bg = F + 8
	aP = 1
	goto aB
aC:
	aC = 0
	jW = m.G1
	if jW == 2 {
		goto c8
	}
	aD = n
	cm = bg
	cn = 1
	co = 8
	cp = aC
	cq = 64
	en = aC
	cr = aC
	cs = aC
c9:
	ka = m.G1
	if ka == 2 {
		goto da
	}
	ct = aC
db:
	kh = m.G1
	if kh == 0 {
		goto dc
	}
	I = en
dd:
	kj = m.G1
	eo = 0
	if base.B2i32(kj == eo)|base.B2i32(ct == eo) != 0 {
		goto de
	}
	cv = aD
df:
	km = m.G1
	if km == 0 {
		goto dg
	}
	bh = cv
	cC = cr
	cD = cs
dh:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(ct == 1) != 0 {
		goto di
	}
	et = bh
dj:
	ks = m.G1
	if ks == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	kC = m.G1
	if kC == 1 {
		e = n
		f = bg
		g = k
		h = c
		j = aP
		i = 7
		goto a
	}
	ad = ey
	goto aD
c8:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 36
	j0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = *(*int32)(unsafe.Add(a, uint32(z)))
	j2 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j4 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	j5 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	j6 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	j7 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	j8 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	j9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aD = j1
	cm = j9
	cn = j2
	co = j3
	cp = j4
	cq = j5
	en = j6
	cr = j7
	cs = j8
	goto c9
C:
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = ex
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 4
	ky = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(A))) = eu
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = cq
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = ev
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = ew
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 36
	ey = 0
	goto B
da:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 4
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	ct = kg
	goto db
dc:
	ki = m.G0
	cu = ki - 16
	m.G0 = cu
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = aD
	I = cu
	goto dd
de:
	m.StepsLeft = b - 1
	kk = Fn6067(m, aD)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		eu = aD
		ev = cr
		ew = cs
		ex = 0
		goto C
	}
	cv = kk
	goto df
dg:
	ep = I + 12
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(ep))) = cv
	eq = 1
	S = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if S&eq != 0 {
		goto dl
	}
	cx = *(*int32)(unsafe.Add(a, uint32(S)))
	if cx&8192 != 0 {
		goto dm
	}
	cy = -1
dn:
	if cx&16384 == 0 {
		goto do
	}
	cz = int32(uint32(cx)>>15) & 511
	cA = cy
	cB = S + 12
D:
	bh = cB
	cC = cz
	cD = cA
	goto dh
dl:
	er = 1
	cw = S >> 31
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = S>>(uint(er)%32) ^ cw - cw
	cz = eq
	cA = cw | er
	cB = I + 8
	goto D
dm:
	cy = 1
	goto dn
do:
	kn = *(*int32)(unsafe.Add(a, uint32(S+12)))
	ko = *(*int32)(unsafe.Add(a, uint32(S+16)))
	cz = kn
	cA = cy
	cB = ko
	goto D
di:
	m.StepsLeft = b - 1
	kq = Fn3241(m, cD, bh, cC, cm, cn, co, cp, cq)
	a = m.M
	b = m.StepsLeft
	es = 1
	kr = m.G1
	if kr == es {
		eu = bh
		ev = cC
		ew = cD
		ex = es
		goto C
	}
	et = kq
	goto dj
dk:
	m.G0 = I + 16
	ey = et
	goto B
aE:
	switch ad + 1 {
	case 0:
		goto dp
	case 1:
		aE = n
		J = ad
		O = aP
		goto c
	default:
	}
	kE = base.B2i32(ad != 1)
	if ad != 1 {
		s = n
		B = kE
		D = aP
		goto b
	}
	bF = *(*int64)(unsafe.Add(a, uint32(F)+8))
	eA = base.B2i32(4611686018427387903 < uint64(bF))
	if 4611686018427387903 < uint64(bF) {
		s = n
		B = eA
		D = bF
		goto b
	}
	fw = 1
	aE = n
	J = eA
	O = bF<<(uint(fw)%64) | fw
	goto c
dp:
	bE = *(*int64)(unsafe.Add(a, uint32(F)+8))
	ez = base.B2i32(4611686018427387904 < uint64(bE))
	if 4611686018427387904 < uint64(bE) {
		s = n
		B = ez
		D = bE
		goto b
	}
	fv = 1
	aE = n
	J = ez
	O = fv - bE<<(uint(fv)%64)
	goto c
aF:
	fx = D
	goto aG
aH:
	bi = aE
	goto aI
aJ:
	if bi != 0 {
		eN = bi
		c7 = O
		goto aN
	}
	bG = O >> 1
	eB = base.B2i32(2147483647 < uint64(bG+1073741824))
	if eB != 0 {
		cE = eB
		aQ = bG
		goto aK
	}
	eC = 1
	aF = base.I32_wrap_i64(bG)<<(uint(eC)%32) | eC
	E = bG
	goto s
aL:
	eD = 0
	kJ = m.G1
	if kJ == 2 {
		goto dq
	}
	X = aQ
	eE = eD
	fy = 0
dr:
	kP = m.G1
	if kP == 2 {
		goto ds
	}
	eF = eD
dt:
	kW = m.G1
	if kW == 0 {
		goto du
	}
	bj = eE
	P = fy
dv:
	kY = m.G1
	eH = 0
	if base.B2i32(kY == eH)|base.B2i32(eF == eH) != 0 {
		goto dw
	}
	C = bj
dx:
	k1 = m.G1
	if k1 == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ld = m.G1
	if ld == 1 {
		e = cE
		f = J
		g = k
		h = c
		j = aQ
		i = 8
		goto a
	}
	cI = cH
	goto aM
dq:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 20
	kN = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(kN)))
	nE = *(*int64)(unsafe.Add(a, uint32(cF)))
	nF = *(*int64)(unsafe.Add(a, uint32(cF)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	X = nE
	eE = kO
	fy = nF
	goto dr
dz:
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = 0
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 4
	k9 = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int64)(unsafe.Add(a, uint32(cG))) = X
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(cG)+12)) = P
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 20
	cH = 0
	goto n
ds:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	eF = kV
	goto dt
du:
	if !(uint64(X+1073741824) <= 2147483647) {
		fz = X >> 63
		kX = *(*int32)(unsafe.Add(a, _consts[20]))
		bj = kX
		P = fz ^ X - fz
		goto dv
	}
	eG = 1
	cH = base.I32_wrap_i64(X)<<(uint(eG)%32) | eG
	goto n
dw:
	eI = 1
	m.StepsLeft = b - 1
	kZ = Fn3221(m, bj, 2, eI)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == eI {
		goto dz
	}
	C = kZ
	goto dx
dy:
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if eJ&16384 != 0 {
		goto dA
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int64)(unsafe.Add(a, uint32(k2))) = P
	if 4294967296 <= uint64(P) {
		goto dB
	}
	eM = base.B2i32(base.I32_wrap_i64(P) != 0)
dC:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = eM
dD:
	if X < 0 {
		goto dE
	}
dF:
	cH = C
	goto n
dA:
	*(*int64)(unsafe.Add(a, uint32(C+12))) = P
	if base.I32_wrap_i64(P) != 0 {
		goto dG
	}
	eK = 0
dH:
	if 4294967296 <= uint64(P) {
		goto dI
	}
	eL = eK
dJ:
	*(*int32)(unsafe.Add(a, uint32(C))) = eJ&-16744449 | eL
	goto dD
dG:
	eK = 32768
	goto dH
dI:
	eL = 65536
	goto dJ
dB:
	eM = 2
	goto dC
dE:
	k3 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k3 & -8193
	goto dF
aO:
	eO = eN
	goto aP
aQ:
	bk = 0
	lh = m.G1
	if lh == 2 {
		goto dK
	}
	o = aF
	ae = c
	eP = bk
	bm = bk
dL:
	lq = m.G1
	if lq == 2 {
		goto dM
	}
	bn = bk
dN:
	lx = m.G1
	if lx == 0 {
		goto dO
	}
	cJ = bk
	aG = eP
dP:
	lz = m.G1
	if lz == 0 {
		goto dQ
	}
	eT = cJ
	af = bm
dR:
	lA = m.G1
	if lA == 0 {
		goto dS
	}
dT:
	lC = m.G1
	eU = 0
	if base.B2i32(lC == eU)|base.B2i32(bn == eU) != 0 {
		goto dU
	}
	cM = af
dV:
	lF = m.G1
	if lF == 0 {
		bp = o
		aK = cM
		goto o
	}
	aJ = cM
p:
	lG = m.G1
	if lG == 0 {
		goto dW
	}
dX:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(bn == 1) != 0 {
		goto dY
	}
	eV = aJ
dZ:
	bp = o
	aK = eV
o:
	lK = m.G1
	if lK == 0 {
		goto d0
	}
	eW = bp
	eX = aK
d1:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(bn == 2) != 0 {
		goto d2
	}
d3:
	lN = m.G1
	if lN == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lX = m.G1
	if lX == 1 {
		e = aF
		f = J
		g = k
		h = c
		j = E
		i = 9
		goto a
	}
	K = eY
	goto aR
dK:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 16
	ll = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ln = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	o = lm
	ae = ln
	eP = lp
	bm = lo
	goto dL
q:
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = cQ
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 4
	lT = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = cO
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = aG
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 16
	eY = 0
	goto E
dM:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	bn = lw
	goto dN
dO:
	ly = m.G0
	eQ = ly - 16
	m.G0 = eQ
	cJ = base.B2i32(ae&1 == 0)
	aG = eQ
	goto dP
dQ:
	if cJ != 0 {
		eS = bm
		goto F
	}
	aH = ae >> 1
	if aH == 0 {
		eW = o
		eX = bm
		goto d1
	}
	cK = 1
	if o&cK == 0 {
		eS = cK
		goto F
	}
	cL = o >> 1
	if base.B2i32(cL == -1073741824)&base.B2i32(aH == -1) != 0 {
		bp = cL
		aK = cK
		goto o
	}
	aI = base.I32_rem_s(cL, aH)
	if 0 < aH {
		goto d5
	}
	if aI <= 0 {
		bo = aI
		goto G
	}
d6:
	bo = aI + aH
G:
	eR = 1
	bp = bo
	aK = bo<<(uint(eR)%32) | eR
	goto o
F:
	eT = base.B2i32(o == 0)
	af = eS
	goto dR
d5:
	if aI < 0 {
		goto d6
	}
	bo = aI
	goto G
dS:
	if eT != 0 {
		aJ = af
		goto p
	}
	if o&3 != 0 {
		aJ = af
		goto p
	}
	lB = *(*int32)(unsafe.Add(a, uint32(o)))
	if lB&31 != 10 {
		aJ = af
		goto p
	}
	goto dT
dU:
	m.StepsLeft = b - 1
	lD = Fn3291(m, o, ae)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		cO = o
		cP = af
		cQ = 0
		goto q
	}
	cM = lD
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(aG))) = ae
	goto dX
dY:
	cN = 1
	m.StepsLeft = b - 1
	lI = Fn8594(m, o, 37, cN, aG)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == cN {
		cO = o
		cP = aJ
		cQ = cN
		goto q
	}
	eV = lI
	goto dZ
d0:
	m.G0 = aG + 16
	eY = aK
	goto E
d2:
	m.StepsLeft = b - 1
	Fn5845(m)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		cO = eW
		cP = eX
		cQ = 2
		goto q
	}
	goto d3
d4:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	lZ = m.G1
	if lZ == 2 {
		goto d7
	}
	br = K
	cR = 1
d8:
	l9 = m.G1
	ma = m.G1
	if ma == 2 {
		goto d9
	}
	e0 = 0
ea:
	if base.B2i32(l9 == 0)|base.B2i32(e0 == 0) != 0 {
		goto eb
	}
	e1 = br
ec:
	mj = m.G1
	if mj == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	mt = m.G1
	if mt == 1 {
		e = K
		f = J
		g = k
		h = c
		j = E
		i = 10
		goto a
	}
	bs = e3
	goto aT
d7:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 8
	l6 = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	l8 = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	br = l7
	cR = l8
	goto d8
ee:
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = 0
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 4
	mp = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = br
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = cR
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 8
	e3 = 0
	goto H
d9:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	e0 = mg
	goto ea
eb:
	m.StepsLeft = b - 1
	mh = Fn3092(m, br, cR)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		goto ee
	}
	e1 = mh
	goto ec
ed:
	e3 = e1
	goto H
aU:
	if bs != 0 {
		V = K
		aN = bs
		goto d
	}
	bt = base.B2i32(K&c&1 == 0)
	goto aV
aW:
	if bt != 0 {
		U = K
		fg = bt
		goto a0
	}
	e4 = 1
	cS = c>>(uint(e4)%32) - K>>(uint(e4)%32)
	e5 = 0
	cT = base.B2i32(cS+1073741824 < e5)
	if cT != e5 {
		bu = cS
		bv = cT
		goto aX
	}
	e6 = 1
	V = cS<<(uint(e6)%32) | e6
	aN = cT
	goto d
aY:
	cU = 0
	mx = m.G1
	if mx == 2 {
		goto ef
	}
	aL = bu
	e7 = cU
	e8 = cU
eg:
	mF = m.G1
	if mF == 2 {
		goto eh
	}
	e9 = cU
ei:
	mM = m.G1
	if mM == 0 {
		goto ej
	}
	bw = e7
	bx = e8
ek:
	mO = m.G1
	fb = 0
	if base.B2i32(mO == fb)|base.B2i32(e9 == fb) != 0 {
		goto el
	}
	T = bw
em:
	mR = m.G1
	if mR == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m2 = m.G1
	if m2 == 1 {
		e = bu
		f = bv
		g = k
		h = c
		j = E
		i = 11
		goto a
	}
	cZ = ff
	goto aZ
ef:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 12
	mB = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = *(*int32)(unsafe.Add(a, uint32(cV)))
	mD = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	aL = mC
	e7 = mD
	e8 = mE
	goto eg
eo:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = 0
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aL
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = bx
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 12
	ff = 0
	goto I
eh:
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI - 4
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	e9 = mL
	goto ei
ej:
	fa = aL >> 31
	mN = *(*int32)(unsafe.Add(a, _consts[20]))
	bw = mN
	bx = fa ^ aL - fa
	goto ek
el:
	cW = 1
	m.StepsLeft = b - 1
	mP = Fn3221(m, bw, cW, cW)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == cW {
		goto eo
	}
	T = mP
	goto em
en:
	cX = *(*int32)(unsafe.Add(a, uint32(T)))
	if cX&16384 != 0 {
		goto ep
	}
	mS = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = bx
	fd = cX
	fe = 1
eq:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = fe
	if aL < 0 {
		goto er
	}
es:
	ff = T
	goto I
ep:
	fc = cX&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(T))) = fc
	fd = fc
	fe = bx
	goto eq
er:
	*(*int32)(unsafe.Add(a, uint32(T))) = fd & -8193
	goto es
a1:
	by = fg
	goto a2
a3:
	if by != 0 {
		ag = U
		aM = by
		goto g
	}
	fh = c & 3
	if fh != 0 {
		ag = U
		aM = fh
		goto g
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	fj = base.B2i32(fi&31 != 10)
	if fi&31 != 10 {
		ag = U
		aM = fj
		goto g
	}
	bz = fj
	goto a4
a5:
	m.StepsLeft = b - 1
	m7 = Fn3283(m, c, U)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		e = U
		f = bz
		g = k
		h = c
		j = E
		i = 12
		goto a
	}
	c0 = m7
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	goto a8
a9:
	fk = 1
	m.StepsLeft = b - 1
	nc = Fn8594(m, c, 45, fk, F)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == fk {
		e = ag
		f = aM
		g = k
		h = c
		j = E
		i = 13
		goto a
	}
	fl = nc
	goto ba
bb:
	nf = *(*int32)(unsafe.Add(a, _consts[112]))
	bA = nf
	goto bc
bd:
	fm = 1
	m.StepsLeft = b - 1
	nh = Fn8266(m, bA, k, V, fm)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == fm {
		e = V
		f = bA
		g = k
		h = c
		j = E
		i = 14
		goto a
	}
	c1 = nh
	goto be
bf:
	m.G0 = F + 16
	m.StepsLeft = b
	return c1
bh:
	fn = 1
	m.StepsLeft = b - 1
	Fn8570(m, bB, 0, fn)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == fn {
		e = bB
		f = c2
		g = c3
		h = c4
		j = c8
		i = 15
		goto a
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	no = *(*int32)(unsafe.Add(a, _consts[19]))
	c5 = no
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn3962(m, c5, 16844970, 0)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		e = c5
		f = fp
		g = fq
		h = fr
		j = fA
		i = 16
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8400(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, dy, dz, dA, dB, dC, v, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var c, bL, bM, ag, bN, bO, bP, g, ah, dM, dN, dO, dP, dQ, dR, dS int32
	var h, dT, dU, bQ, aN, E, dV, bR, aO, bS, L, ai, aj, ak, dW, al int32
	var dX, bT, N, dY, dZ, d0, d1, d2, am, d3, d4, d5, d6, an, bU, bV int32
	var bW, d7, d8, d9, ea, eb, ec, ed, bX, ee, ef, aP, bY, bZ, b0, b1 int32
	var b2, eg, ao, eh, b3, ap, b4, aq, ei, b5, ej, b6, b7, b8, b9, ca int32
	var ek, aQ, aR, el, cb, em, en, eo, ep, eq, er, es, et, ar, eu, ev int32
	var ew, ex, aS, ey, ez, F, cc, aT, O, as, eA, cd, ce, aU, cf, aV int32
	var t, aW, aX, aY, i, eB, eC, cg, aZ, ch, ci, P, u, d, e, eD int32
	var eE, a0, eF, eG, eH, eI, eJ, cj, eK, eL, ck, cl, eM, eN, eO, eP int32
	var eQ, eR, eS, cm, eT, eU, cn, eV, at, au, eW, eX, co, av, eY, cp int32
	var eZ, e0, cq, a1, e1, e2, e3, e4, e5, e6, e7, cr, e8, e9, fa, cs int32
	var ct, fb, y, fc, fd, cu, a2, a3, a4, fe, ff, fg, cv, a5, aw, fh int32
	var cw, G, C, fi, cx, fj, fk, fl, fm, H, fn, fo, fp, fq, fr, I int32
	var fs, ft, fu, fv, fw, fx, a6, ax, a7, cy, cz, cA, fy, fz, fA, fB int32
	var fC, fD, fE, cB, fF, fG, a8, fH, fI, cC, cD, ay, a9, ba, bb, bc int32
	var fJ, cE, cF, fK, fL, cG, fM, fN, fO, fP, fQ, fR, fS, J, fT, fU int32
	var fV, cH, fW, f, fX, fY, fZ, f0, az, f1, f2, bd, f3, f4, f5, f6 int32
	var f7, cI, f8, f9, cJ, cK, ga, gb, gc, gd, ge, gf, gg, cL, gh, gi int32
	var cM, gj, aA, aB, gk, gl, cN, aC, gm, cO, gn, gp, cP, be, gq, gr int32
	var gs, gt, gu, gv, gw, cQ, gx, gy, gz, cR, gA, z, gB, gC, cS, bf int32
	var bg, bh, gD, gE, gF, cT, bi, A, gG, cU, gH, Q, w, gI, gJ, gK int32
	var gL, cV, cW, bj, gM, bk, cX, bl, cY, gN, aD, gO, bm, gP, gQ, cZ int32
	var R, gR, gS, gT, c0, c1, c2, c3, gU, c4, c5, bn, bo, gV, S, gW int32
	var gX, gY, gZ, g0, T, g1, g2, g3, g4, g5, bp, U, c6, c7, c8, g6 int32
	var g7, g8, g9, ha, hb, hc, aE, hd, he, c9, hf, D, bq, hg, V, hh int32
	var br, da, hi, bs, bt, aF, db, hj, aG, W, hk, dc, hl, hm, bu, hn int32
	var aH, dd, ho, aI, hp, hq, de, hr, df, dg, hs, ht, hu, hv, hw, hx int32
	var bv, bw, bx, hy, hz, hA, hB, hC, hD, X, hE, hF, hG, hH, dh, Y int32
	var aJ, Z, hI, K, by, hJ, di, aK, bz, bA, bB, bC, bD, hK, dj, aL int32
	var dk, bE, dl, dm, hL, hM, aa, ab, ac, ad, ae, af, hN, hO, aM, hP int32
	var hQ, bF, hR, dn, hS, bG, hT, do, hU, hV, hW, hX, hY, hZ, h0, h1 int32
	var dp, h2, h3, h4, h5, h6, h7, h8, dq, h9, dr, ds, bH, bI, B, bJ int32
	var ia, ib, ic, id, dt, du, bK, ie, dv, ig, ih, dw, ii, ij, ik, il int32
	var im, dx, in, io, ip, iq, ir, is, it, j, k, l, n, o, p, q int32
	var r, iu, iv, iw, ix, iy, iz, x, iA, iB, iC int32
	var iD int64
	_, _ = hq, hv
	s = 0
	dy = m.G1
	if dy == 2 {
		goto B
	}
	c = l0
	bL = s
	bM = s
	ag = s
	bN = s
	bO = s
	bP = s
	g = s
	ah = s
C:
	dM = m.G1
	if dM == 2 {
		goto D
	}
	h = s
E:
	dT = m.G1
	if dT == 0 {
		goto F
	}
	aN = bM
	E = bO
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	L = bL
	ai = aN
	aj = bN
	ak = bP
I:
	dW = m.G1
	if dW == 0 {
		goto J
	}
	al = L
K:
	dX = m.G1
	bT = 0
	if base.B2i32(dX == bT)|base.B2i32(h == bT) != 0 {
		goto L
	}
M:
	aS = al
l:
	ey = m.G1
	if ey == 0 {
		goto N
	}
	t = aS
	aW = ai
	aX = ag
	aY = aj
	i = ak
O:
	eB = m.G1
	if eB == 0 {
		goto P
	}
	P = aW
	u = aX
	d = aY
	e = ah
Q:
	eD = m.G1
	if eD|P == 0 {
		a5 = P
		aw = c + 16
		goto m
	}
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(h == 1) != 0 {
		goto R
	}
	y = t
S:
	fc = m.G1
	if fc == 0 {
		goto T
	}
	a4 = P
U:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(h == 2) != 0 {
		goto V
	}
	cv = y
W:
	a5 = a4
	aw = cv
m:
	fh = m.G1
	if fh == 0 {
		goto X
	}
	G = aw
	C = a5
Y:
	fi = m.G1
	if C != 0 {
		goto Z
	}
	cx = 1
aa:
	if cx != 0 {
		goto ab
	}
ac:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 4) != 0 {
		goto ad
	}
	f = G
ae:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(h == 5) != 0 {
		goto af
	}
ag:
	fZ = m.G1
	if fZ == 0 {
		goto ah
	}
	az = C
ai:
	f1 = m.G1
	if f1|az == 0 {
		bi = u
		A = c + 16
		goto n
	}
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(h == 6) != 0 {
		goto aj
	}
	z = az
ak:
	gB = m.G1
	if gB == 0 {
		goto al
	}
	bh = u
am:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(h == 7) != 0 {
		goto an
	}
	cT = z
ao:
	bi = bh
	A = cT
n:
	gG = m.G1
	if gG == 0 {
		goto ap
	}
	Q = bi
	w = g
aq:
	gI = m.G1
	if gI == 0 {
		goto ar
	}
as:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 8) != 0 {
		goto at
	}
f:
	gL = m.G1
	if gL == 0 {
		goto au
	}
	bo = f
av:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(h == 9) != 0 {
		goto aw
	}
ax:
	dh = bo
	Y = A
	aJ = Q
	Z = w
ay:
	hI = m.G1
	if hI == 0 {
		goto az
	}
	aK = dh
	bz = Y
	bA = aJ
	bB = d
	bC = Z
	bD = e
aA:
	hK = m.G1
	if hK == 0 {
		goto aB
	}
	dj = aK
	aL = bz
	dk = bA
	bE = bB
	dl = bC
	dm = bD
aC:
	hL = m.G1
	if hL == 0 {
		goto aD
	}
aE:
	aa = dj
	ab = aL
	ac = dk
	ad = bE
	ae = dl
	af = dm
d:
	hN = m.G1
	if hN == 0 {
		goto aF
	}
	do = aa
aG:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(h == 10) != 0 {
		goto aH
	}
b:
	it = m.G1
	if it == 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b
	return
B:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 36
	dC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(v)))
	dE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dK = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = dD
	bL = dL
	bM = dE
	ag = dF
	bN = dG
	bO = dH
	bP = dI
	g = dJ
	ah = dK
	goto C
a:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = r
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = q
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 36
	m.StepsLeft = b
	return
D:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	h = dS
	goto E
F:
	dU = m.G0
	bQ = dU - 16
	m.G0 = bQ
	aN = base.B2i32(c == 0)
	E = bQ
	goto G
H:
	if aN != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aO
	bS = *(*int32)(unsafe.Add(a, _consts[37]))
	L = base.B2i32(bR&256 == aO)
	ai = int32(uint32(bR) >> 8)
	aj = base.B2i32(bS == aO)
	ak = bS
	goto I
J:
	if L != 0 {
		aS = L
		goto l
	}
	if ak != 0 {
		aS = L
		goto l
	}
	al = E + 12
	goto K
L:
	N = 0
	dY = m.G1
	if dY == 2 {
		goto aK
	}
	an = al
	bU = N
	bV = N
	bW = N
aL:
	d7 = m.G1
	if d7 == 2 {
		goto aM
	}
	bX = N
aN:
	ee = m.G1
	if ee == 0 {
		goto aO
	}
	b3 = N
	ap = bU
	b4 = bV
	aq = bW
aP:
	ei = m.G1
	if ei == 0 {
		goto aQ
	}
	aR = b4
aR:
	el = m.G1
	cb = 0
	if base.B2i32(el == cb)|base.B2i32(bX == cb) != 0 {
		goto aS
	}
o:
	en = m.G1
	if en == 0 {
		goto aT
	}
p:
	ex = m.G1
	if ex == 1 {
		j = al
		k = ai
		l = ag
		n = aj
		o = ak
		p = g
		q = ah
		r = 0
		goto a
	}
	goto M
aK:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 16
	d2 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(am)))
	d4 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = d3
	bU = d6
	bV = d4
	bW = d5
	goto aL
aU:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = 0
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ap
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 16
	goto p
aM:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bX = ed
	goto aN
aO:
	ef = m.G0
	aP = ef - 16
	m.G0 = aP
	bY = *(*int32)(unsafe.Add(a, _consts[38]))
	bZ = *(*int32)(unsafe.Add(a, _consts[37]))
	if bZ != 0 {
		ao = bZ
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = b0
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	if b2 == b1 {
		ao = b1
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	ao = eg
q:
	eh = *(*int32)(unsafe.Add(a, uint32(bY+44)))
	b3 = base.B2i32(ao != eh)
	ap = aP
	b4 = ao
	aq = bY
	goto aP
aQ:
	if b3 == 0 {
		goto aV
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[37]))
	if b7 != 0 {
		aQ = b7
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = b8
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, uint32(b8+28)))
	if ca == b9 {
		aQ = b9
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	aQ = ek
r:
	aR = aQ
	goto aR
aV:
	b5 = aq + 48
	ej = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = ej + 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	*(*int32)(unsafe.Add(a, uint32(an))) = b6
	goto o
aS:
	m.StepsLeft = b - 1
	Fn9054(m, aR, aq, an)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto aU
	}
	goto o
aT:
	m.G0 = ap + 16
	goto p
N:
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ez
	cc = ag
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = F | 2048
	if F != aT {
		goto aX
	}
	cd = cc
	ce = aT
aY:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 == 5 {
		goto aZ
	}
	aV = aU
a0:
	t = aV
	aW = base.B2i32(aV&31 != 26)
	aX = cd
	aY = ce
	i = ai & aj
	goto O
aX:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if F == O {
		goto a1
	}
	as = O
a2:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	eA = base.B2i32(F != O)
	if F != O {
		F = O
		cc = as
		goto aW
	}
	cd = as
	ce = eA
	goto aY
a1:
	as = aT
	goto a2
aZ:
	cf = aU & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	aV = cf
	goto a0
P:
	if aW == 0 {
		goto a3
	}
a4:
	cg = c + 8
	aZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = aZ | 134217728
	ci = base.B2i32(t&30 != 2)
	if t&30 != 2 {
		dj = t
		aL = cg
		dk = ci
		bE = ch
		dl = g
		dm = aZ
		goto aC
	}
	P = base.B2i32(t&16384 == 0)
	u = ci
	d = ch
	e = aZ
	goto Q
a3:
	eC = base.B2i32(t&127002 != 53274)
	if t&127002 != 53274 {
		aK = t
		bz = eC
		bA = aX
		bB = aY
		bC = g
		bD = ah
		goto aA
	}
	goto a4
R:
	a0 = 0
	eF = m.G1
	if eF == 2 {
		goto a5
	}
	ck = a0
	cl = a0
a6:
	eM = m.G1
	if eM == 2 {
		goto a7
	}
	cm = a0
a8:
	eT = m.G1
	if eT == 0 {
		goto a9
	}
	at = ck
	au = cl
ba:
	eW = m.G1
	if eW == 0 {
		goto bb
	}
	av = at
bc:
	eY = m.G1
	cp = 0
	if base.B2i32(eY == cp)|base.B2i32(cm == cp) != 0 {
		goto bd
	}
	cq = av
be:
	a1 = cq
s:
	e1 = m.G1
	if e1 == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ct = 1
	fb = m.G1
	if fb == ct {
		j = t
		k = P
		l = u
		n = d
		o = i
		p = g
		q = e
		r = ct
		goto a
	}
	y = cs
	goto S
a5:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 8
	eJ = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(cj)))
	eL = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = eK
	cl = eL
	goto a6
bg:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = av
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = au
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 8
	cs = 0
	goto t
a7:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	cm = eS
	goto a8
a9:
	eU = m.G0
	cn = eU - 16
	m.G0 = cn
	eV = *(*int32)(unsafe.Add(a, _consts[113]))
	at = eV
	au = cn
	goto ba
bb:
	if at == 0 {
		goto bh
	}
	eX = *(*int32)(unsafe.Add(a, _consts[114]))
	if eX == 0 {
		a1 = at
		goto s
	}
	co = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = co
	av = co
	goto bc
bh:
	a1 = 18715472
	goto s
bd:
	m.StepsLeft = b - 1
	eZ = Fn8833(m, av)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bg
	}
	cq = eZ
	goto be
bf:
	m.G0 = au + 16
	cs = a1
	goto t
T:
	fd = base.B2i32(y == 0)
	if y == 0 {
		a3 = fd
		goto g
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(y+72))))
	if cu != 0 {
		a3 = cu
		goto g
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(y+73))))
	if a2 != 0 {
		a3 = a2
		goto g
	}
	a5 = a2
	aw = c + 16
	goto m
g:
	a4 = a3
	goto U
V:
	m.StepsLeft = b - 1
	ff = Fn3361(m, c, y)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		j = y
		k = a4
		l = u
		n = d
		o = i
		p = g
		q = e
		r = 2
		goto a
	}
	cv = ff
	goto W
X:
	cw = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	G = cw
	C = base.B2i32(cw == 0)
	goto Y
Z:
	cx = fi
	goto aa
ab:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(h == 3) != 0 {
		goto bi
	}
bj:
	fl = m.G1
	if fl == 0 {
		dh = G
		Y = C
		aJ = u
		Z = g
		goto ay
	}
	goto ac
bi:
	m.StepsLeft = b - 1
	Fn8400(m, G)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		j = G
		k = C
		l = u
		n = d
		o = i
		p = g
		q = e
		r = 3
		goto a
	}
	goto bj
ad:
	H = 0
	fn = m.G1
	if fn == 2 {
		goto bk
	}
	a6 = c
	ax = H
	a7 = H
	cy = H
	cz = H
	cA = H
bl:
	fy = m.G1
	if fy == 2 {
		goto bm
	}
	cB = H
bn:
	fF = m.G1
	if fF == 0 {
		goto bo
	}
	ay = ax
	a9 = a7
	ba = cy
	bb = cz
	bc = cA
bp:
	fJ = m.G1
	cE = 0
	if base.B2i32(fJ == cE)|base.B2i32(cB == cE) != 0 {
		goto bq
	}
	cG = ay
br:
	fM = m.G1
	if fM == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fW = m.G1
	if fW == 1 {
		j = G
		k = C
		l = u
		n = d
		o = i
		p = g
		q = e
		r = 4
		goto a
	}
	f = cH
	goto ae
bk:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 24
	fr = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(I)))
	ft = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(I)+20))
	a6 = fs
	ax = ft
	a7 = fu
	cy = fx
	cz = fv
	cA = fw
	goto bl
bt:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = ba
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 24
	cH = 0
	goto u
bm:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	cB = fE
	goto bn
bo:
	fG = m.G0
	a8 = fG - 16
	m.G0 = a8
	fH = *(*int32)(unsafe.Add(a, _consts[115]))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fH+ax&524287*20+17))))
	cC = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cC
	if a7 != 0 {
		goto bu
	}
	cD = 53274
bv:
	ay = ax & -1610612737
	a9 = cD
	ba = cC
	bb = a8
	bc = fI<<2 + 12
	goto bp
bu:
	cD = 53530
	goto bv
bq:
	cF = 1
	m.StepsLeft = b - 1
	fK = Fn4428(m, ba, a6, a9, ay, cF, bc)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == cF {
		goto bt
	}
	cG = fK
	goto br
bs:
	m.G0 = bb + 16
	cH = cG
	goto u
af:
	m.StepsLeft = b - 1
	Fn8400(m, f)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		j = f
		k = C
		l = u
		n = d
		o = i
		p = g
		q = e
		r = 5
		goto a
	}
	goto ag
ah:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	az = base.B2i32(f0&64 == 0)
	goto ai
aj:
	bd = 0
	f3 = m.G1
	if f3 == 2 {
		goto bw
	}
	cJ = bd
	cK = bd
bx:
	ga = m.G1
	if ga == 2 {
		goto by
	}
	cL = bd
bz:
	gh = m.G1
	if gh == 0 {
		goto bA
	}
	aA = cJ
	aB = cK
bB:
	gk = m.G1
	if gk == 0 {
		goto bC
	}
	aC = aA
bD:
	gm = m.G1
	cO = 0
	if base.B2i32(gm == cO)|base.B2i32(cL == cO) != 0 {
		goto bE
	}
	cP = aC
bF:
	be = cP
v:
	gq = m.G1
	if gq == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gA = m.G1
	if gA == 1 {
		j = f
		k = az
		l = u
		n = d
		o = i
		p = g
		q = e
		r = 6
		goto a
	}
	z = cR
	goto ak
bw:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 8
	f7 = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(cI)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	cJ = f8
	cK = f9
	goto bx
bH:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aC
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = aB
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 8
	cR = 0
	goto w
by:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cL = gg
	goto bz
bA:
	gi = m.G0
	cM = gi - 16
	m.G0 = cM
	gj = *(*int32)(unsafe.Add(a, _consts[113]))
	aA = gj
	aB = cM
	goto bB
bC:
	if aA == 0 {
		goto bI
	}
	gl = *(*int32)(unsafe.Add(a, _consts[114]))
	if gl == 0 {
		be = aA
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cN
	aC = cN
	goto bD
bI:
	be = 18715472
	goto v
bE:
	m.StepsLeft = b - 1
	gn = Fn8833(m, aC)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		goto bH
	}
	cP = gn
	goto bF
bG:
	m.G0 = aB + 16
	cR = be
	goto w
al:
	gC = base.B2i32(z == 0)
	if z == 0 {
		bg = gC
		goto h
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if cS != 0 {
		bg = cS
		goto h
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if bf != 0 {
		bg = bf
		goto h
	}
	bi = bf
	A = c + 16
	goto n
h:
	bh = bg
	goto am
an:
	m.StepsLeft = b - 1
	gE = Fn3361(m, c, z)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		j = f
		k = z
		l = bh
		n = d
		o = i
		p = g
		q = e
		r = 7
		goto a
	}
	cT = gE
	goto ao
ap:
	cU = A + 8
	gH = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = f
	Q = base.B2i32(f == 0)
	w = gH
	goto aq
ar:
	if Q != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn4436(m, c, f)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		j = f
		k = A
		l = Q
		n = d
		o = i
		p = w
		q = e
		r = 8
		goto a
	}
	goto f
au:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(A+12))) = cV
	if w == cV {
		bn = f
		goto x
	}
	cW = base.B2i32(f == w)
	if f == w {
		bn = cW
		goto x
	}
	bj = 0
	gM = m.G0
	bk = gM - 16
	m.G0 = bk
	cX = *(*int32)(unsafe.Add(a, _consts[37]))
	if cX == bj {
		goto bJ
	}
	aD = cX
bK:
	if aD != 0 {
		goto bL
	}
bM:
	bm = aD
y:
	m.StepsLeft = b - 1
	gP = Fn4417(m, bm)
	a = m.M
	b = m.StepsLeft
	cZ = gP
bN:
	R = *(*int32)(unsafe.Add(a, uint32(w&-65536)))
	gR = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if gR != 0 {
		goto bO
	}
bP:
	iD = *(*int64)(unsafe.Add(a, uint32(R+8)))
	gT = *(*int32)(unsafe.Add(a, uint32(R+4)))
	c0 = base.I32_wrap_i64(int64(uint64(iD*base.I64_extend_i32_u(w-gT)) >> 48))
	c1 = int32(1) << (uint(c0) % 32)
	c2 = R + int32(uint32(c0)>>3)&8188 + 1596
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if c1&c3 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3 & int32(int64(c1)^int64(int32(-1)))
	gU = *(*int32)(unsafe.Add(a, uint32(R+36)))
	c4 = gU + 512
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if c5 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5 - 1
i:
	m.G0 = bk + 16
	bn = cW
x:
	bo = bn
	goto av
bQ:
	gQ = *(*int32)(unsafe.Add(a, uint32(aD+328)))
	cZ = gQ
	goto bN
bJ:
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bl
	if bl == 0 {
		bm = bj
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bl+28)))
	if cY == 0 {
		bm = bj
		goto y
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cY+12)))
	aD = gN
	goto bK
bL:
	gO = *(*int32)(unsafe.Add(a, _consts[54]))
	if gO == 0 {
		goto bQ
	}
	goto bM
bO:
	gS = *(*int32)(unsafe.Add(a, uint32(R+36)))
	if gS != cZ {
		goto i
	}
	goto bP
aw:
	S = 0
	gW = m.G1
	if gW == 2 {
		goto bR
	}
	bp = c
	U = A
	c6 = S
	c7 = S
	c8 = S
bS:
	g6 = m.G1
	if g6 == 2 {
		goto bT
	}
	aE = S
bU:
	hd = m.G1
	if hd == 0 {
		goto bV
	}
	D = c6
	bq = c7
bW:
	hg = m.G1
	if hg == 0 {
		goto bX
	}
	bt = bq
	aF = c8
	db = S
bY:
	hj = m.G1
	if hj == 0 {
		goto bZ
	}
	aG = bt
	W = aF
b0:
	hk = m.G1
	dc = 0
	if base.B2i32(hk == dc)|base.B2i32(aE == dc) != 0 {
		goto b1
	}
	bu = aG
b2:
	hn = m.G1
	if hn == 0 {
		df = bu
		dg = W
		goto b3
	}
	aH = bu
	dd = W
b4:
	ho = m.G1
	if ho != 0 {
		goto b5
	}
	aI = D + 15
b6:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(aE == 1) != 0 {
		goto b7
	}
b8:
	df = aH
	dg = aI
b3:
	hs = m.G1
	if hs == 0 {
		goto b9
	}
ca:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(aE == 2) != 0 {
		goto cb
	}
e:
	hx = m.G1
	if hx == 0 {
		goto cc
	}
z:
	hH = m.G1
	if hH == 1 {
		j = bo
		k = A
		l = Q
		n = d
		o = i
		p = w
		q = e
		r = 9
		goto a
	}
	goto ax
bR:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 20
	g0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(T)))
	g2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	bp = g1
	U = g2
	c6 = g5
	c7 = g3
	c8 = g4
	goto bS
j:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = bx
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bp
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = D
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 20
	goto z
bT:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	aE = hc
	goto bU
bV:
	he = m.G0
	c9 = he - 16
	m.G0 = c9
	hf = *(*int32)(unsafe.Add(a, uint32(U+12)))
	D = c9
	bq = hf
	goto bW
bX:
	if bq != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if V == 0 {
		goto e
	}
	hh = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(hh)
	if V&3 != 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	if br&31 != 26 {
		goto k
	}
	if br&127002 == 53274 {
		goto k
	}
	if br&131072 != 0 {
		goto cd
	}
	da = 1610612736
ce:
	bs = da
cf:
	bt = bs
	aF = V
	db = base.B2i32(bs&67108864 == 0)
	goto bY
k:
	hi = *(*int32)(unsafe.Add(a, uint32(V+8)))
	bs = hi
	goto cf
cd:
	da = 1879048193
	goto ce
bZ:
	if db != 0 {
		aH = bt
		dd = aF
		goto b4
	}
	aG = aF + 12
	W = D + 15
	goto b0
b1:
	m.StepsLeft = b - 1
	hl = Fn7449(m, aG, 4643, W)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		bv = aG
		bw = W
		bx = 0
		goto j
	}
	bu = hl
	goto b2
b5:
	aI = dd
	goto b6
b7:
	m.StepsLeft = b - 1
	hq = Fn7381(m, aH, 4644, aI)
	a = m.M
	b = m.StepsLeft
	de = 1
	hr = m.G1
	if hr == de {
		bv = aH
		bw = aI
		bx = de
		goto j
	}
	goto b8
b9:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(D)+15)))
	if ht != 1 {
		goto e
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	hv = Fn8439(m, bp, U)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		bv = df
		bw = dg
		bx = 2
		goto j
	}
	goto e
cc:
	m.G0 = D + 16
	goto z
az:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K&31 != 26 {
		goto A
	}
	if K&127002 == 53274 {
		goto A
	}
	if e&268435456 != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K & -131078
	aa = K
	ab = Y
	ac = aJ
	ad = d
	ae = Z
	af = e
	goto d
A:
	by = c + 8
	hJ = *(*int32)(unsafe.Add(a, uint32(by)))
	di = hJ & 1677197312
	*(*int32)(unsafe.Add(a, uint32(by))) = di | d&-1677197313
	aa = by
	ab = Y
	ac = di
	ad = d
	ae = Z
	af = e
	goto d
cg:
	*(*int32)(unsafe.Add(a, uint32(c))) = K | 131072
	aa = K
	ab = Y
	ac = aJ
	ad = d
	ae = Z
	af = e
	goto d
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	aa = aK
	ab = bz
	ac = bA
	ad = bB
	ae = bC
	af = bD
	goto d
aD:
	hM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bE&-1677197313 | hM&1677197312
	goto aE
aF:
	hO = *(*int32)(unsafe.Add(a, _consts[37]))
	if base.B2i32(hO == 0)&i != 0 {
		goto ch
	}
ci:
	bG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bG == 0 {
		goto b
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if hT&8223 != 8194 {
		goto b
	}
	do = bG
	goto aG
ch:
	aM = *(*int32)(unsafe.Add(a, _consts[38]))
	hP = *(*int32)(unsafe.Add(a, uint32(aM+184)))
	hQ = *(*int32)(unsafe.Add(a, uint32(aM+44)))
	if hP == hQ {
	}
	bF = aM + 48
	hR = *(*int32)(unsafe.Add(a, uint32(bF)))
	dn = hR - 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = dn
	*(*int32)(unsafe.Add(a, uint32(E+12))) = dn
	hS = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hS == 0 {
		goto cj
	}
ck:
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(aM+44))) = 0
	goto ck
aH:
	hV = m.G1
	if hV == 2 {
		goto cl
	}
	dp = 0
cm:
	h2 = m.G1
	if h2 == 2 {
		goto cn
	}
	dq = s
co:
	h9 = m.G1
	if h9 == 0 {
		goto cp
	}
	ds = dp
cq:
	bI = c
	bJ = ds
	bH = bI
	B = bJ
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = m.G1
	ib = m.G1
	if ib != 0 {
		goto cs
	}
	ic = *(*int32)(unsafe.Add(a, uint32(B)))
	if ic&10240 != 8192 {
		goto c
	}
	id = *(*int32)(unsafe.Add(a, uint32(B+68)))
	if id != bH {
		goto c
	}
	dt = B & 3
ct:
	if dt != 0 {
		goto cu
	}
	du = 1
cv:
	bK = 0
	ie = m.G1
	if base.B2i32(ie == bK)|base.B2i32(dq == bK) != 0 {
		goto cw
	}
	dv = bK
cx:
	if dv != 0 {
		goto cy
	}
cz:
	ih = m.G1
	if ih == 0 {
		goto cA
	}
c:
	is = m.G1
	if is == 1 {
		j = do
		k = ab
		l = ac
		n = ad
		o = i
		p = ae
		q = af
		r = 10
		goto a
	}
	goto b
cl:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	dp = h1
	goto cm
cB:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = 0
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + dx
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = B
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + dx
	goto c
cn:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	dq = h8
	goto co
cp:
	dr = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dr == 0 {
		goto c
	}
	ds = dr
	goto cq
cs:
	dt = bH
	goto ct
cu:
	du = ia
	goto cv
cw:
	dv = du
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn8400(m, B)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto cB
	}
	goto cz
cA:
	dw = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dw != 0 {
		bI = B
		bJ = dw
		bH = bI
		B = bJ
		goto cr
	}
	goto c
aI:
	m.G0 = E + 16
	goto aJ
}
func Fn8701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ch, ci, cj, ck, cl, l, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var d, f, ad, c, h, bc, bd, be, aE, cv, cw, cx, cy, cz, cA, cB int32
	var i, cC, cD, aF, B, g, ae, cE, bf, cF, cG, e, cH, af, cI, F int32
	var cJ, cK, cL, aG, ag, j, cM, cN, aH, cO, cP, cQ, cR, cS, aI, cT int32
	var cU, cV, aJ, bg, bh, cW, cX, cY, cZ, c0, c1, c2, bi, c3, c4, aK int32
	var c5, ah, aL, ai, c6, bj, c7, c8, aM, c9, da, bk, db, dc, dd, de int32
	var df, dg, aN, dh, di, dj, bl, bm, dk, G, dl, bn, bo, bp, dm, dn int32
	var aj, do, aO, aP, aQ, dp, dq, dr, ds, dt, du, dv, dw, ak, dx, dy int32
	var dz, dA, dB, dC, dD, bq, dE, dF, al, dG, br, dH, dI, bs, dJ, dK int32
	var dL, dM, dN, dO, bt, dP, dQ, dR, dS, dT, aR, dU, k, dV, dW, H int32
	var dX, bu, dY, dZ, d0, d1, d2, bv, d3, d4, aS, aT, d5, d6, d7, d8 int32
	var d9, ea, eb, aU, ec, ed, I, ee, bw, ef, eg, aV, eh, bx, ei, ej int32
	var by, ek, bz, bA, el, bB, bC, em, en, eo, ep, eq, er, bD, es, et int32
	var eu, bE, ev, aW, ew, ex, aX, bF, J, am, an, ey, bG, ez, eA, eB int32
	var eC, aY, ao, eD, aZ, ap, eE, bH, aq, bI, bJ, eF, eG, bK, Q, R int32
	var S, a0, eH, eI, eJ, eK, bL, ar, eL, a1, eM, eN, eO, eP, eQ, eR int32
	var K, eS, eT, eU, eV, eW, eX, bM, y, T, z, U, V, eY, eZ, e0 int32
	var e1, e2, e3, e4, W, e5, e6, bN, bO, e7, bP, bQ, bR, bS, e8, a2 int32
	var e9, bT, A, fa, fb, bU, bV, fc, fd, L, fe, ff, as, N, fg, fh int32
	var bW, fi, X, fj, at, bX, bY, bZ, fk, a3, a4, au, a5, fl, fm, b0 int32
	var b1, b2, b3, b4, fn, b5, b6, a6, b7, b8, fo, fp, a7, fq, fr, fs int32
	var av, aw, ax, ay, az, aA, ft, fu, fv, fw, fx, fy, O, fz, fA, fB int32
	var fC, n, C, D, E, fD, a8, fE, aB, aC, aD, fF, fG, fH, a9, fI int32
	var b9, ca, cb, Y, Z, aa, ab, P, ac, fJ, cc, cd, ce, cf, ba, cg int32
	var fK, fL, bb, fM, fN, fO, o, p, q, r, s, t, u, v, fP, fQ int32
	var fR, fS, fT, fU, w, fV, fW, fX int32
	_ = ex
	x = 0
	ch = m.G1
	if ch == 2 {
		goto l
	}
	d = l0
	f = l1
	ad = l2
	c = l3
	h = l4
	bc = x
	bd = x
	be = x
	aE = x
m:
	cv = m.G1
	if cv == 2 {
		goto n
	}
	i = x
o:
	cC = m.G1
	if cC == 0 {
		goto p
	}
	B = bc
	g = bd
	ae = be
q:
	cE = m.G1
	bf = 0
	if base.B2i32(cE == bf)|base.B2i32(i == bf) != 0 {
		goto r
	}
	e = ae
s:
	cH = m.G1
	if cH != 0 {
		goto t
	}
	af = base.B2i32(e == 0)
u:
	cI = m.G1
	if cI == 0 {
		goto v
	}
	ag = B
	j = af
w:
	cM = m.G1
	if cM|h == 0 {
		goto x
	}
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	G = ag
z:
	dl = m.G1
	if dl == 0 {
		goto A
	}
	aP = h
	aQ = G
B:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	k = aQ
D:
	dV = m.G1
	if dV == 0 {
		goto E
	}
	H = aP
F:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	aW = c
H:
	ew = m.G1
	if ew == 0 {
		goto I
	}
	J = f
	am = aW
	an = H
J:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
L:
	eA = m.G1
	if eA == 0 {
		goto M
	}
	Q = J
	R = am
	S = an
	a0 = k
N:
	eH = m.G1
	if eH|R == 0 {
		ar = Q >> 1
		goto O
	}
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(i == 5) != 0 {
		goto P
	}
	bL = a0
Q:
	ar = bL
O:
	eL = m.G1
	if eL != 0 {
		goto R
	}
	a1 = 1
S:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(i == 6) != 0 {
		goto T
	}
U:
	n = a1
	C = R
	D = S
	E = ar
b:
	fD = m.G1
	if fD == 0 {
		goto V
	}
	aB = C
	aC = D
	aD = E
W:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(i == 7) != 0 {
		goto X
	}
	a9 = n
Y:
	fI = m.G1
	if fI == 0 {
		goto Z
	}
	ca = d
	cb = aD
aa:
	Y = ca
	Z = a9
	aa = aB
	ab = aC
	P = cb
	ac = j
c:
	fJ = m.G1
	if fJ == 0 {
		goto ab
	}
	cc = Y
	cd = Z
	ce = aa
	cf = ab
	ba = P
	cg = ac
ac:
	fK = m.G1
	if fK == 0 {
		goto ad
	}
	bb = cc
ae:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(i == 8) != 0 {
		goto af
	}
ag:
	fO = m.G1
	if fO == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 36
	cl = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	co = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = cm
	f = cu
	ad = cn
	c = co
	h = cp
	bc = cq
	bd = cr
	be = cs
	aE = ct
	goto m
a:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = v
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = u
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 36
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
	i = cB
	goto o
p:
	cD = m.G0
	aF = cD - 48
	m.G0 = aF
	B = -1
	g = aF
	ae = aF + 40
	goto q
r:
	m.StepsLeft = b - 1
	cF = Fn8587(m, f, 157, ae)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		o = d
		p = f
		q = c
		r = h
		s = B
		t = ae
		u = aE
		v = 0
		goto a
	}
	e = cF
	goto s
t:
	af = aE
	goto u
v:
	if af != 0 {
		Y = d
		Z = f
		aa = c
		ab = h
		P = B
		ac = af
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if F == 0 {
		Y = d
		Z = f
		aa = c
		ab = h
		P = B
		ac = F
		goto c
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cJ&15 == 7 {
		Y = d
		Z = f
		aa = c
		ab = h
		P = B
		ac = F
		goto c
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cK&16 != 0 {
		Y = d
		Z = f
		aa = c
		ab = h
		P = B
		ac = F
		goto c
	}
	if c&1 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	cL = Fn7914(m, c)
	a = m.M
	b = m.StepsLeft
	aG = cL
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 6
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aG
	ag = aG
	j = F
	goto w
ai:
	aG = c<<8 | 14
	goto aj
x:
	n = 1
	C = c
	D = h
	E = ag
	goto b
y:
	aH = 0
	cO = m.G1
	if cO == 2 {
		goto ak
	}
	aJ = e
	bg = aH
	bh = aH
al:
	cW = m.G1
	if cW == 2 {
		goto am
	}
	bi = aH
an:
	c3 = m.G1
	if c3 == 0 {
		goto ao
	}
	ah = aJ
	aL = bg
	ai = bh
ap:
	c6 = m.G1
	bj = 0
	if base.B2i32(c6 == bj)|base.B2i32(bi == bj) != 0 {
		goto aq
	}
	aM = ah
ar:
	c9 = m.G1
	if c9 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bm = 1
	dk = m.G1
	if dk == bm {
		o = d
		p = f
		q = c
		r = h
		s = ag
		t = e
		u = j
		v = bm
		goto a
	}
	G = bl
	goto z
ak:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 12
	cS = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(aI)))
	cU = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = cT
	bg = cV
	bh = cU
	goto al
at:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ah
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aL
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	bl = 0
	goto f
am:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	bi = c2
	goto an
ao:
	c4 = m.G0
	aK = c4 - 16
	m.G0 = aK
	c5 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	ah = c5
	aL = aK + 12
	ai = aK
	goto ap
aq:
	m.StepsLeft = b - 1
	c7 = Fn6395(m, ah, aL)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto at
	}
	aM = c7
	goto ar
as:
	da = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.G0 = ai + 16
	if aM != da {
		goto au
	}
	bk = 0
av:
	bl = bk ^ aM
	goto f
au:
	bk = -1
	goto av
A:
	if 3 <= G {
		cc = d
		cd = f
		ce = c
		cf = h
		ba = G
		cg = j
		goto ac
	}
	bn = base.B2i32(G == 1)
	if bn == 0 {
		goto aw
	}
	bo = *(*int32)(unsafe.Add(a, _consts[37]))
	if bo == 0 {
		goto ax
	}
	aj = bo
ay:
	do = *(*int32)(unsafe.Add(a, uint32(aj+312)))
	aO = base.B2i32(do != 2)
	if aO == 0 {
		goto az
	}
	aP = aO
	aQ = aj
	goto B
aw:
	n = 2
	C = c
	D = bn
	E = G
	goto b
ax:
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bp
	dm = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+12)))
	aj = dn
	goto ay
az:
	n = 1
	C = c
	D = aO
	E = aj
	goto b
C:
	dq = m.G1
	if dq == 2 {
		goto aA
	}
	ak = e
aB:
	dx = m.G1
	if dx == 2 {
		goto aC
	}
	bq = 0
aD:
	dE = m.G1
	if dE == 0 {
		goto aE
	}
	al = ak
aF:
	dG = m.G1
	br = 0
	if base.B2i32(dG == br)|base.B2i32(bq == br) != 0 {
		goto aG
	}
	bs = al
aH:
	dJ = m.G1
	if dJ == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dU = m.G1
	if dU == 1 {
		o = d
		p = f
		q = c
		r = aP
		s = aQ
		t = e
		u = j
		v = 2
		goto a
	}
	k = aR
	goto D
aA:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ak = dw
	goto aB
aJ:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + bt
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = al
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bt
	aR = 0
	goto e
aC:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bq = dD
	goto aD
aE:
	if ak != 0 {
		dF = *(*int32)(unsafe.Add(a, uint32(ak+8)))
		al = dF
		goto aF
	}
	aR = 2
	goto e
aG:
	m.StepsLeft = b - 1
	dH = Fn6420(m, al)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aJ
	}
	bs = dH
	goto aH
aI:
	aR = bs
	goto e
E:
	dW = *(*int32)(unsafe.Add(a, uint32(f)))
	H = dW
	goto F
G:
	bu = 0
	dY = m.G1
	if dY == 2 {
		goto aK
	}
	aS = c
	aT = bu
aL:
	d5 = m.G1
	if d5 == 2 {
		goto aM
	}
	aU = bu
aN:
	ec = m.G1
	if ec == 0 {
		goto aO
	}
	I = aS
aP:
	ee = m.G1
	bw = 0
	if base.B2i32(ee == bw)|base.B2i32(aU == bw) != 0 {
		goto aQ
	}
	aV = aT
aR:
	eh = m.G1
	if aV != 0 {
		goto aS
	}
	bx = 1
aT:
	if bx != 0 {
		goto aU
	}
	bA = I
aV:
	el = m.G1
	if el == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ev = m.G1
	if ev == 1 {
		o = d
		p = f
		q = c
		r = H
		s = k
		t = e
		u = j
		v = 3
		goto a
	}
	aW = bE
	goto H
aK:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 8
	d2 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	aS = d3
	aT = d4
	goto aL
h:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bC
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = I
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bB
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 8
	bE = 0
	goto g
aM:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aU = eb
	goto aN
aO:
	m.StepsLeft = b - 1
	ed = Fn7899(m, aS)
	a = m.M
	b = m.StepsLeft
	I = ed
	goto aP
aQ:
	m.StepsLeft = b - 1
	ef = Fn7641(m, I)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		bB = aT
		bC = 0
		goto h
	}
	aV = ef
	goto aR
aS:
	bx = eh
	goto aT
aU:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(aU == 1) != 0 {
		goto aX
	}
	bz = I
aY:
	bA = bz
	goto aV
aX:
	m.StepsLeft = b - 1
	ej = Fn7628(m, I)
	a = m.M
	b = m.StepsLeft
	by = 1
	ek = m.G1
	if ek == by {
		bB = aV
		bC = by
		goto h
	}
	bz = ej
	goto aY
aW:
	bE = bA
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aW
	ex = base.B2i32(H&8223 == 8194)
	if H&8223 == 8194 {
		goto aZ
	}
	aX = 35
a0:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aX
	if H&8223 == 8194 {
		goto a1
	}
	bF = f
a2:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bF
	J = 1
	am = g + 16
	an = aX
	goto J
aZ:
	aX = 46
	goto a0
a1:
	bF = ad
	goto a2
K:
	bG = 1
	m.StepsLeft = b - 1
	Fn3973(m, bG, 16826956, am)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == bG {
		o = d
		p = J
		q = am
		r = an
		s = k
		t = e
		u = j
		v = 4
		goto a
	}
	goto L
M:
	eB = base.B2i32(k == 2)
	if k == 2 {
		n = J
		C = eB
		D = an
		E = k
		goto b
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if eC&32 == 0 {
		goto a3
	}
	aZ = k + 12
	ap = *(*int32)(unsafe.Add(a, uint32(aZ)))
	eE = base.B2i32(ap == 2)
	if ap == 2 {
		n = J
		C = aZ
		D = eE
		E = ap
		goto b
	}
	bH = aZ
	aq = ap
a4:
	bI = aq + 16
	bJ = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if eF&32 != 0 {
		goto a5
	}
	bK = bI
a6:
	Q = bJ
	R = base.B2i32(bJ&1 == 0)
	S = bK
	a0 = aq
	goto N
a3:
	aY = *(*int32)(unsafe.Add(a, uint32(k+20)))
	ao = *(*int32)(unsafe.Add(a, uint32(aY)))
	eD = base.B2i32(ao != 2)
	if ao != 2 {
		bH = aY
		aq = ao
		goto a4
	}
	n = J
	C = aY
	D = eD
	E = ao
	goto b
a5:
	eG = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = eG
	goto a6
P:
	m.StepsLeft = b - 1
	eJ = Fn5870(m, Q)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		o = d
		p = Q
		q = R
		r = S
		s = a0
		t = e
		u = j
		v = 5
		goto a
	}
	bL = eJ
	goto Q
R:
	a1 = Q
	goto S
T:
	eN = m.G1
	if eN == 2 {
		goto a7
	}
	bM = x
	y = x
	T = S
	z = 1
	U = 16874369
	V = ar
a8:
	eY = m.G1
	if eY == 2 {
		goto a9
	}
	W = x
ba:
	e5 = m.G1
	if e5 == 0 {
		goto bb
	}
	bT = 0
	A = bM
bc:
	fa = m.G1
	if fa == 0 {
		goto bd
	}
be:
	fb = m.G1
	bU = 0
	if base.B2i32(fb == bU)|base.B2i32(W == bU) != 0 {
		goto bf
	}
	L = U
bg:
	fe = m.G1
	if fe == 0 {
		goto bh
	}
	as = T
	N = V
bi:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(W == 1) != 0 {
		goto bj
	}
	X = as
bk:
	fj = m.G1
	if fj == 0 {
		goto bl
	}
	au = y
	a5 = z
bm:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(W == 2) != 0 {
		goto bn
	}
bo:
	b0 = au
	b1 = X
	b2 = a5
	b3 = L
	b4 = N
bp:
	fn = m.G1
	if fn == 0 {
		goto bq
	}
	b5 = b0
	b6 = b1
	a6 = b2
	b7 = b3
	b8 = b4
br:
	fo = m.G1
	if fo == 0 {
		goto bs
	}
	a7 = a6
bt:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(W == 3) != 0 {
		goto bu
	}
bv:
	fs = m.G1
	if fs == 0 {
		goto bw
	}
i:
	fC = m.G1
	if fC == 1 {
		o = d
		p = a1
		q = R
		r = S
		s = ar
		t = e
		u = j
		v = 6
		goto a
	}
	goto U
a7:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 24
	eR = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(K)))
	eT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(K)+20))
	bM = eX
	y = eW
	T = eT
	z = eS
	U = eV
	V = eU
	goto a8
d:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = aA
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ax
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = A
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 24
	goto i
a9:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	W = e4
	goto ba
bb:
	e6 = m.G0
	bN = 16
	bO = e6 - bN
	m.G0 = bO
	e7 = m.G0
	bP = *(*int32)(unsafe.Add(a, _consts[37]))
	if bP != 0 {
		a2 = bP
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(e7-bN)+12)) = bQ
	bR = 0
	bS = *(*int32)(unsafe.Add(a, uint32(bQ+28)))
	if bS == bR {
		a2 = bR
		goto j
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	a2 = e8
j:
	e9 = *(*int32)(unsafe.Add(a, uint32(a2+312)))
	bT = base.B2i32(e9 == 2)
	A = bO
	goto bc
bd:
	if bT != 0 {
		b0 = y
		b1 = T
		b2 = z
		b3 = U
		b4 = V
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	goto be
bf:
	bV = 0
	m.StepsLeft = b - 1
	fc = Fn3969(m, bV, T, V, U, y)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		av = y
		aw = T
		ax = z
		ay = U
		az = V
		aA = bV
		goto d
	}
	L = fc
	goto bg
bh:
	ff = *(*int32)(unsafe.Add(a, _consts[117]))
	as = ff
	N = A + 12
	goto bi
bj:
	m.StepsLeft = b - 1
	fh = Fn7433(m, as, z, N)
	a = m.M
	b = m.StepsLeft
	bW = 1
	fi = m.G1
	if fi == bW {
		av = y
		aw = as
		ax = z
		ay = L
		az = N
		aA = bW
		goto d
	}
	X = fh
	goto bk
bl:
	if X == 0 {
		b5 = y
		b6 = X
		a6 = z
		b7 = L
		b8 = N
		goto br
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if at == 0 {
		a3 = z
		a4 = 2
		goto k
	}
	bX = 0
	bY = base.B2i32(at&1 == bX)
	if bY == bX {
		goto bx
	}
	m.StepsLeft = b - 1
	fk = Fn7914(m, at)
	a = m.M
	b = m.StepsLeft
	a3 = bY
	a4 = fk
k:
	au = a4
	a5 = a3
	goto bm
bx:
	bZ = at << 8
	a3 = bZ
	a4 = bZ | 14
	goto k
bn:
	m.StepsLeft = b - 1
	Fn3971(m, L, au)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		av = au
		aw = X
		ax = a5
		ay = L
		az = N
		aA = 2
		goto d
	}
	goto bo
bq:
	m.G0 = A + 16
	goto i
bs:
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	fp = *(*int32)(unsafe.Add(a, _consts[19]))
	a7 = fp
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn3962(m, a7, 16905610, A)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		av = b5
		aw = b6
		ax = a7
		ay = b7
		az = b8
		aA = 3
		goto d
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	a8 = d + 80
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	aB = fE
	aC = g + 32
	aD = a8
	goto W
X:
	m.StepsLeft = b - 1
	fG = Fn8612(m, d, ad, 157, n, aC, e, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		o = d
		p = n
		q = aB
		r = aC
		s = aD
		t = e
		u = j
		v = 7
		goto a
	}
	a9 = fG
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aB
	b9 = a9 & -3
	ca = b9
	cb = base.B2i32(b9 != 0)
	goto aa
ab:
	m.G0 = g + 48
	m.StepsLeft = b
	return P
ad:
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	fL = *(*int32)(unsafe.Add(a, _consts[19]))
	bb = fL
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3962(m, bb, 16968104, g)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		o = bb
		p = cd
		q = ce
		r = cf
		s = ba
		t = e
		u = cg
		v = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ej, ek, el, em, en, d, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ex, ey, ez, eA, eB, eC, H, bn, aO, aP, aQ, cs, ct, cu, cv, aR int32
	var cw, cx, cy, cz, cA, eD, eE, eF, eG, eH, eI, eJ, l, eK, eL, cB int32
	var bo, bp, cC, cD, cE, cF, aS, I, ax, Y, J, bq, K, s, eM, eN int32
	var cG, eO, br, cH, aT, n, eP, bs, aU, aV, aW, bt, cI, cJ, cK, cL int32
	var cM, cN, cO, c, aX, L, aY, N, o, p, eQ, bu, cP, ay, aZ, eR int32
	var cQ, eS, cR, eT, eU, bv, bw, t, a0, a1, O, eV, cS, eW, cT, a2 int32
	var eX, eY, eZ, e0, e1, bx, e2, e3, e4, P, cU, cV, e5, e6, e7, e8 int32
	var e9, fa, fb, by, fc, cW, cX, fd, fe, bz, ff, bA, az, cY, fg, fh int32
	var fi, a3, fj, cZ, bB, fk, c0, fl, fm, fn, bC, fo, fp, c1, fq, a4 int32
	var fr, fs, ft, c2, fu, c3, c4, fv, c5, c6, fw, fx, fy, fz, fA, fB int32
	var bD, fC, fD, fE, c7, fF, c8, fG, fH, c9, Z, aA, fI, da, bE, bF int32
	var a5, fJ, aa, ab, ac, ad, ae, fK, fL, db, fM, aB, fN, bG, fO, fP int32
	var fQ, fR, fS, af, fT, fU, fV, fW, fX, fY, bH, aC, aD, bI, bJ, dc int32
	var fZ, f0, f1, f2, f3, f4, f5, bK, f6, a6, f7, f8, a7, f9, dd, de int32
	var ga, gb, a8, gc, gd, bL, bM, bN, ge, gf, df, gg, dg, gh, dh, di int32
	var dj, dk, dl, gi, gj, gk, gl, gm, gn, ag, gp, gq, gr, dm, gs, bO int32
	var gt, a9, bP, bQ, dn, do, dp, bR, gu, bS, gv, bT, bU, bV, ah, gw int32
	var dq, dr, gx, bW, ds, gy, dt, du, bX, gz, dv, dw, dx, dy, dz, dA int32
	var Q, bY, aE, aF, aG, ba, R, S, u, gA, dB, gB, gC, aH, v, dC int32
	var dD, bb, aI, ai, dE, dF, dG, dH, dI, dJ, bZ, b0, b1, b2, b3, aj int32
	var b4, b5, b6, gD, gE, b7, bc, gF, dK, gG, dL, gH, b8, gI, dM, T int32
	var aJ, gJ, dN, gK, gL, bd, gM, dO, gN, gO, q, be, dP, ak, al, U int32
	var am, i, V, e, h, j, gP, b9, gQ, gR, f, gS, aK, gT, ca, bf int32
	var bg, gU, cb, gV, gW, gX, gY, gZ, dQ, g0, g1, an, dR, g2, g3, g4 int32
	var g5, g6, g7, g8, cc, g9, dS, bh, dT, ha, bi, hb, dU, hc, hd, cd int32
	var he, aL, dV, hf, hg, ce, hh, hi, dW, hj, dX, hk, dY, dZ, d0, hl int32
	var hm, hn, ho, hp, hq, d1, hr, hs, ht, cf, hu, W, hv, bj, hw, hx int32
	var hy, hz, hA, r, cg, hB, hC, aM, w, aN, d2, hD, ch, d3, bk, X int32
	var ci, bl, cj, ck, hE, hF, hG, d4, d5, cl, d6, d7, d8, d9, ea, eb int32
	var ec, hH, ao, ap, aq, ar, as, at, au, av, aw, hI, ed, ee, hJ, hK int32
	var hL, hM, hN, cm, hO, hP, hQ, bm, cn, co, hR, hS, hT, hU, hV, hW int32
	var hX, cp, hY, ef, hZ, h0, cq, h1, eg, h2, h3, eh, ei, h4, h5, h6 int32
	var h7, h8, h9, cr, ia, ib, ic, id, ie, x, y, z, A, B, C, D int32
	var E, F, G, ig, ih, ii, ij, ik, il, g, im, in, io int32
	var ip int64
	k = 0
	ej = m.G1
	if ej == 2 {
		goto v
	}
	H = l0
	bn = l1
	aO = l2
	aP = l3
	aQ = l4
	cs = k
	ct = k
	cu = k
	cv = k
	aR = k
	cw = k
	cx = k
	cy = k
	cz = k
	cA = k
w:
	eD = m.G1
	if eD == 2 {
		goto x
	}
	l = k
y:
	eK = m.G1
	if eK == 0 {
		goto z
	}
	aS = cs
	I = ct
	ax = cu
	Y = cv
	J = cw
	bq = cx
	K = cy
	s = cA
A:
	eM = m.G1
	if eM == 0 {
		goto B
	}
	cK = aS
	cL = I
	cM = aR
	cN = bq
	cO = cz
C:
	c = cK
	aX = cL
	L = ax
	aY = Y
	N = cM
	o = cN
	p = cO
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = m.G1
	if eQ == 0 {
		goto D
	}
	ay = aX
	aZ = aY
E:
	eR = m.G1
	if eR == 0 {
		goto F
	}
	t = ay
	a0 = L
	a1 = aZ
	O = N
G:
	eV = m.G1
	if a1 != 0 {
		goto H
	}
	cS = 1
I:
	if cS != 0 {
		goto J
	}
	Z = a0
	aA = o
K:
	fI = m.G1
	if fI == 0 {
		goto L
	}
	aa = t
	ab = Z
	ac = a1
	ad = O
	ae = aA
k:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(l == 1) != 0 {
		goto M
	}
	aB = H
N:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(l == 2) != 0 {
		goto O
	}
	bO = c
P:
	gt = m.G1
	if gt == 0 {
		d5 = aB
		cl = bO
		d6 = aa
		d7 = ab
		d8 = ac
		d9 = ad
		ea = ae
		eb = p
		ec = s
		goto Q
	}
	a9 = aB
	bP = bO
	bQ = aa
	dn = ab
	do = ac
	dp = ad
	bR = ae
R:
	gu = m.G1
	if gu == 0 {
		goto S
	}
	dv = bP
	dw = bQ
	dx = dn
	dy = do
	dz = dp
	dA = s
T:
	Q = a9
	bY = dv
	aE = dw
	aF = dx
	aG = dy
	ba = dz
	R = bR
	S = p
	u = dA
l:
	gA = m.G1
	if gA == 0 {
		goto U
	}
	dF = bY
	dG = aE
	dH = aF
	dI = aG
	dJ = ba
V:
	bZ = Q
	b0 = dF
	b1 = dG
	b2 = dH
	b3 = dI
	aj = dJ
	b4 = R
	b5 = S
	b6 = u
m:
	gD = m.G1
	if gD == 0 {
		goto W
	}
	dP = b2
X:
	ak = bZ
	al = b0
	U = b1
	am = dP
	i = b3
	V = aj
	e = b4
	h = b5
	j = b6
e:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(l == 3) != 0 {
		goto Y
	}
	f = am
Z:
	gS = m.G1
	if gS != 0 {
		goto aa
	}
	aK = base.B2i32(e == 0)
ab:
	gT = m.G1
	if gT == 0 {
		goto ac
	}
	bf = aK
	bg = al
ad:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(l == 4) != 0 {
		goto ae
	}
	W = bg
af:
	hv = m.G1
	if hv == 0 {
		goto ag
	}
	bj = bf
ah:
	hw = m.G1
	if hw == 0 {
		goto ai
	}
aj:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(l == 5) != 0 {
		goto ak
	}
f:
	hz = m.G1
	if hz == 0 {
		goto al
	}
am:
	r = bj
	cg = W
n:
	hB = m.G1
	if hB == 0 {
		goto an
	}
	bl = cg
	cj = U
	ck = V
ao:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(l == 6) != 0 {
		goto ap
	}
	d4 = bl
aq:
	d5 = r
	cl = d4
	d6 = cj
	d7 = f
	d8 = i
	d9 = ck
	ea = e
	eb = h
	ec = j
Q:
	hH = m.G1
	if hH == 0 {
		goto ar
	}
	ao = d5
	ap = cl
	aq = d6
	ar = d7
	as = d8
	at = d9
	au = ea
	av = eb
	aw = ec
c:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(l == 7) != 0 {
		goto as
	}
at:
	ie = m.G1
	if ie == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 60
	en = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	er = *(*int32)(unsafe.Add(a, uint32(d)+16))
	es = *(*int32)(unsafe.Add(a, uint32(d)+20))
	et = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+48))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+52))
	eB = *(*int32)(unsafe.Add(a, uint32(d)+56))
	eC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = eo
	bn = eC
	aO = ep
	aP = eq
	aQ = er
	cs = es
	ct = et
	cu = eu
	cv = ev
	aR = ew
	cw = ex
	cx = ey
	cy = ez
	cz = eA
	cA = eB
	goto w
a:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = G
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = F
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 60
	m.StepsLeft = b
	return 0
x:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	l = eJ
	goto y
z:
	eL = m.G0
	cB = 16
	bo = eL - cB
	m.G0 = bo
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	cC = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+cB)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = cE & 2147418113
	aS = base.B2i32(cF == 858980353)
	I = cF
	ax = cE
	Y = cD
	J = bo
	bq = 0
	K = bp
	s = cC
	goto A
B:
	if aS != 0 {
		aU = aS
		aV = I
		aW = aR
		goto g
	}
	eN = base.B2i32(I == 1145307137)
	if I == 1145307137 {
		aU = eN
		aV = I
		aW = aR
		goto g
	}
	if ax&2 == 0 {
		goto av
	}
	aT = Y
	n = I
aw:
	eP = base.B2i32(n == 1145307137)
	if n == 1145307137 {
		aU = aT
		aV = n
		aW = eP
		goto g
	}
	bs = base.B2i32(n != 858980353)
	if n != 858980353 {
		goto ax
	}
	aU = aT
	aV = n
	aW = bs
g:
	Q = H
	bY = aU
	aE = aV
	aF = ax
	aG = Y
	ba = aW
	R = bq
	S = 0
	u = s
	goto l
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(aT-4)))
	if bt == 0 {
		goto ay
	}
	cJ = 0
	cK = bt
	cL = n
	cM = bs
	cN = cJ
	cO = cJ
	goto C
av:
	cG = Y
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(cG-4)))
	br = eO & -4
	cH = *(*int32)(unsafe.Add(a, uint32(br)))
	if cH&2 == 0 {
		cG = br
		goto az
	}
	aT = br
	n = cH & 2147418113
	goto aw
ay:
	cI = 0
	Q = H
	bY = bt
	aE = n
	aF = ax
	aG = Y
	ba = bs
	R = cI
	S = cI
	u = s
	goto l
D:
	bu = c & 3
	cP = bu - 1
	switch cP {
	case 0, 2:
		a9 = H
		bP = c
		bQ = bu
		dn = L
		do = cP
		dp = N
		bR = o
		goto R
	default:
	}
	ay = bu
	aZ = base.B2i32(c&255 == 14)
	goto E
F:
	if aZ != 0 {
		aa = ay
		ab = L
		ac = aZ
		ad = N
		ae = o
		goto k
	}
	if c == 0 {
		goto o
	}
	if ay != 0 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	eS = base.B2i32(cQ&31 == 20)
	if cQ&31 == 20 {
		aa = ay
		ab = L
		ac = eS
		ad = N
		ae = o
		goto k
	}
o:
	cR = c + 20
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if eT&1 == 0 {
		goto aA
	}
	bv = cR
aB:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	t = bv
	a0 = bw
	a1 = base.B2i32(bw&2048 == 0)
	O = int32(uint32(bw) >> 9)
	goto G
aA:
	eU = *(*int32)(unsafe.Add(a, uint32(cR)))
	bv = eU
	goto aB
H:
	cS = eV
	goto I
J:
	eW = m.G1
	cT = 0
	if base.B2i32(eW == cT)|base.B2i32(l == cT) != 0 {
		goto aC
	}
	c8 = o
aD:
	fG = m.G1
	if fG != 0 {
		goto aE
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	c9 = fH
aF:
	Z = c9
	aA = c8
	goto K
aC:
	a2 = 0
	eX = m.G1
	if eX == 2 {
		goto aG
	}
	P = c
	cU = a2
	cV = a2
aH:
	e5 = m.G1
	if e5 == 2 {
		goto aI
	}
	by = a2
aJ:
	fc = m.G1
	if fc == 0 {
		goto aK
	}
	bA = cU
	az = cV
	cY = a2
aL:
	fg = m.G1
	if fg == 0 {
		goto aM
	}
	a3 = bA
aN:
	fj = m.G1
	if a3 != 0 {
		goto aO
	}
	cZ = 1
aP:
	bB = 0
	fk = m.G1
	if base.B2i32(fk == bB)|base.B2i32(by == bB) != 0 {
		goto aQ
	}
	c0 = bB
aR:
	if c0 != 0 {
		goto aS
	}
aT:
	fm = m.G1
	if fm == 0 {
		goto aU
	}
	bC = az
aV:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(by == 1) != 0 {
		goto aW
	}
	a4 = P
aX:
	fr = m.G1
	if fr == 0 {
		goto aY
	}
	c3 = a3
aZ:
	c4 = c3
a0:
	fv = m.G1
	if fv == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fF = m.G1
	if fF == 1 {
		x = H
		y = c
		z = t
		A = a0
		B = a1
		C = O
		D = o
		E = p
		F = s
		G = 0
		goto a
	}
	c8 = c7
	goto aD
aG:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 12
	e1 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	P = e2
	cU = e4
	cV = e3
	goto aH
q:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = c6
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = P
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = a3
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 12
	c7 = 0
	goto p
aI:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	by = fb
	goto aJ
aK:
	cW = P + 20
	cX = 0
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if fd&1 == cX {
		goto a2
	}
	bz = cW
a3:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	bA = cX
	az = bz
	cY = base.B2i32(ff&8 == 0)
	goto aL
a2:
	fe = *(*int32)(unsafe.Add(a, uint32(cW)))
	bz = fe
	goto a3
aM:
	if cY != 0 {
		c4 = bA
		goto a0
	}
	fh = *(*int32)(unsafe.Add(a, uint32(az+12)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+2)))
	a3 = fi & 64
	goto aN
aO:
	cZ = fj
	goto aP
aQ:
	c0 = cZ
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn6376(m, P, az)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		c5 = az
		c6 = 0
		goto q
	}
	goto aT
aU:
	fn = *(*int32)(unsafe.Add(a, _consts[118]))
	bC = fn
	goto aV
aW:
	m.StepsLeft = b - 1
	fp = Fn8456(m, P, bC)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	fq = m.G1
	if fq == c1 {
		c5 = bC
		c6 = c1
		goto q
	}
	a4 = fp
	goto aX
aY:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	if fs&32 != 0 {
		goto a4
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	c2 = ft
a5:
	fu = *(*int32)(unsafe.Add(a, uint32(c2+4)))
	c3 = fu
	goto aZ
a4:
	c2 = a4 + 12
	goto a5
a1:
	c7 = c4
	goto p
aE:
	c9 = a0
	goto aF
L:
	da = 1
	bE = O & da
	bF = t + 4
	a5 = Z & 255
	switch a5 - da {
	case 0:
		goto a6
	case 1, 2:
		goto a7
	default:
	}
	c = bF | 1
	aX = t
	L = Z
	aY = a5
	N = O
	o = aA
	p = bE
	goto d
a7:
	fJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	c = fJ
	aX = t
	L = Z
	aY = a5
	N = O
	o = aA
	p = bE
	goto d
a6:
	c = bF | 3
	aX = t
	L = Z
	aY = a5
	N = O
	o = aA
	p = bE
	goto d
M:
	m.StepsLeft = b - 1
	fL = Fn7901(m, c)
	a = m.M
	b = m.StepsLeft
	db = 1
	fM = m.G1
	if fM == db {
		x = H
		y = c
		z = aa
		A = ab
		B = ac
		C = ad
		D = ae
		E = p
		F = s
		G = db
		goto a
	}
	aB = fL
	goto N
O:
	bG = 0
	fO = m.G1
	if fO == 2 {
		goto a8
	}
	bH = aB
	aC = aO
	aD = aP
	bI = aQ
	bJ = bG
	dc = bG
a9:
	fZ = m.G1
	if fZ == 2 {
		goto ba
	}
	bK = bG
bb:
	f6 = m.G1
	if f6 != 0 {
		goto bc
	}
	a6 = base.B2i32(0 < aC)
bd:
	f7 = m.G1
	if f7 == 0 {
		goto be
	}
	a7 = bH
bf:
	f9 = m.G1
	dd = 0
	if base.B2i32(f9 == dd)|base.B2i32(bK == dd) != 0 {
		goto bg
	}
bh:
	gb = m.G1
	if gb == 0 {
		goto bi
	}
	a8 = a7
bj:
	gc = m.G1
	if gc == 0 {
		goto bk
	}
	bL = aC
	bM = aD
	bN = a6
bl:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(bK == 1) != 0 {
		goto bm
	}
	dg = a8
bn:
	gh = m.G1
	if gh == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gs = m.G1
	if gs == 1 {
		x = aB
		y = c
		z = aa
		A = ab
		B = ac
		C = ad
		D = ae
		E = p
		F = s
		G = 2
		goto a
	}
	bO = dm
	goto P
a8:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 24
	fS = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(af)))
	fU = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(af)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(af)+20))
	bH = fT
	aC = fU
	aD = fV
	bI = fW
	bJ = fX
	dc = fY
	goto a9
s:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = dl
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = dk
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 24
	dm = 0
	goto r
ba:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	bK = f5
	goto bb
bc:
	a6 = dc
	goto bd
be:
	if a6 != 0 {
		a8 = bH
		goto bj
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[19]))
	a7 = f8
	goto bf
bg:
	de = 0
	m.StepsLeft = b - 1
	Fn3962(m, a7, 16845040, de)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		dh = a7
		di = aC
		dj = aD
		dk = a6
		dl = de
		goto s
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	gd = *(*int32)(unsafe.Add(a, uint32(aD)))
	bL = aC - 1
	bM = aD + 4
	bN = gd
	goto bl
bm:
	m.StepsLeft = b - 1
	gf = Fn8743(m, bN, a8, bL, bM, bJ, bI)
	a = m.M
	b = m.StepsLeft
	df = 1
	gg = m.G1
	if gg == df {
		dh = a8
		di = bL
		dj = bM
		dk = bN
		dl = df
		goto s
	}
	dg = gf
	goto bn
bo:
	dm = dg
	goto r
S:
	bS = bP & -4
	ip = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(J))) = ip
	gv = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	bT = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	bU = bQ | J
	bV = *(*int32)(unsafe.Add(a, uint32(K+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(bV+16)))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	dq = gw & 2
	if dq == 0 {
		goto bp
	}
	dt = ah
	du = dq
bq:
	bX = dt - 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = bU
	if bT != 0 {
		bZ = a9
		b0 = bX
		b1 = bU
		b2 = du
		b3 = ah
		aj = bT
		b4 = bR
		b5 = p
		b6 = bV
		goto m
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ah)))
	dv = bX
	dw = bU
	dx = gz
	dy = ah
	dz = bT
	dA = bV
	goto T
bp:
	dr = ah
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = *(*int32)(unsafe.Add(a, uint32(dr-4)))
	bW = gx & -4
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	gy = base.B2i32(ds&2 == 0)
	if ds&2 == 0 {
		dr = bW
		goto br
	}
	dt = bW
	du = gy
	goto bq
U:
	dB = aF & 128
	if dB == 0 {
		goto bs
	}
	gB = *(*int32)(unsafe.Add(a, uint32(K)))
	gC = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aH = gB + gC<<2
	v = u + 44
	dC = aE
	dD = ba
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 0
	if uint32(aH) <= uint32(v-16) {
		ak = Q
		al = v
		U = dC
		am = bb
		i = aH
		V = dD
		e = R
		h = S
		j = u
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(aI)))
	if ai&128 != 0 {
		goto bu
	}
	if v == 16 {
		ak = Q
		al = v
		U = ai
		am = bb
		i = aH
		V = aI
		e = R
		h = S
		j = u
		goto e
	}
	dF = v
	dG = ai
	dH = bb
	dI = aH
	dJ = aI
	goto V
bs:
	bZ = Q
	b0 = dB
	b1 = aE
	b2 = aF
	b3 = aG
	aj = aG
	b4 = R
	b5 = S
	b6 = u
	goto m
bu:
	dE = v + 28
	if ai&2048 != 0 {
		v = dE
		dC = ai
		dD = aI
		goto bt
	}
	ak = Q
	al = dE
	U = ai
	am = bb
	i = aH
	V = aI
	e = R
	h = S
	j = u
	goto e
W:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if gE&2 == 0 {
		goto bv
	}
	dM = aj
bw:
	T = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(dM-8)))
	if aJ == T {
		q = T
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	switch int32(uint32(gJ)>>12)&31 - 1 {
	case 0:
		goto bx
	case 1:
		goto by
	default:
		q = T
	case 5:
		goto bz
	}
b:
	be = q
h:
	dP = be
	goto X
bv:
	b7 = aj
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b7-8)))
	if bc == 0 {
		goto i
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bc)))
	switch int32(uint32(gF)>>12)&31 - 1 {
	case 0:
		q = bc
		goto b
	default:
	case 5:
		goto bB
	}
i:
	gH = *(*int32)(unsafe.Add(a, uint32(b7-4)))
	b8 = gH & -4
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if gI&2 == 0 {
		b7 = b8
		goto bA
	}
	dM = b8
	goto bw
bB:
	dK = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if gG&15 != 0 {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(dK+12)))
	if dL != 0 {
		q = dL
		goto b
	}
	goto i
by:
	bd = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if bd == 0 {
		q = T
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bd)))
	switch int32(uint32(gM)>>12)&31 - 1 {
	case 0:
		goto bC
	default:
		q = T
		goto b
	case 5:
		goto bD
	}
bx:
	be = aJ
	goto h
bz:
	dN = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if gK&15 != 0 {
		q = T
		goto b
	}
	gL = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	be = gL
	goto h
bC:
	q = bd
	goto b
bD:
	dO = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if gN&15 != 0 {
		q = T
		goto b
	}
	gO = *(*int32)(unsafe.Add(a, uint32(dO+12)))
	be = gO
	goto h
Y:
	b9 = 1
	m.StepsLeft = b - 1
	gQ = Fn8559(m, ak, b9, 0, am, b9, bn)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == b9 {
		x = ak
		y = al
		z = U
		A = am
		B = i
		C = V
		D = e
		E = h
		F = j
		G = 3
		goto a
	}
	f = gQ
	goto Z
aa:
	aK = ak
	goto ab
ac:
	if aK != 0 {
		r = aK
		cg = al
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ca == 2 {
		r = aK
		cg = ca
		goto n
	}
	bf = f + 4
	bg = ca
	goto ad
ae:
	cb = 0
	gV = m.G1
	if gV == 2 {
		goto bE
	}
	an = bg
	dR = cb
bF:
	g2 = m.G1
	if g2 == 2 {
		goto bG
	}
	cc = cb
bH:
	g9 = m.G1
	if g9 == 0 {
		goto bI
	}
	bh = dR
	dT = cb
bJ:
	ha = m.G1
	if ha == 0 {
		goto bK
	}
	bi = bh
bL:
	hb = m.G1
	dU = 0
	if base.B2i32(hb == dU)|base.B2i32(cc == dU) != 0 {
		goto bM
	}
	cd = an
bN:
	he = m.G1
	if he == 0 {
		goto bO
	}
	aL = cd
	dV = bi
bP:
	hf = m.G1
	if hf == 0 {
		goto bQ
	}
	ce = dV
bR:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(cc == 1) != 0 {
		goto bS
	}
	dX = aL
bT:
	hk = m.G1
	if hk == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hu = m.G1
	if hu == 1 {
		x = bf
		y = bg
		z = U
		A = f
		B = i
		C = V
		D = e
		E = h
		F = j
		G = 4
		goto a
	}
	W = cf
	goto af
bE:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 8
	gZ = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	an = g0
	dR = g1
	goto bF
t:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = d0
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = dY
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = dZ
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 8
	cf = 0
	goto j
bG:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	cc = g8
	goto bH
bI:
	dS = *(*int32)(unsafe.Add(a, uint32(an)))
	bh = dS
	dT = dS & 32768
	goto bJ
bK:
	if dT != 0 {
		aL = an
		dV = bh
		goto bP
	}
	bi = int32(uint32(bh)>>16) & 15
	goto bL
bM:
	m.StepsLeft = b - 1
	hc = Fn4714(m, an, bi)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		dY = an
		dZ = bi
		d0 = 0
		goto t
	}
	cd = hc
	goto bN
bO:
	cf = cd
	goto j
bQ:
	hg = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	ce = hg
	goto bR
bS:
	m.StepsLeft = b - 1
	hi = Fn4714(m, aL, ce)
	a = m.M
	b = m.StepsLeft
	dW = 1
	hj = m.G1
	if hj == dW {
		dY = aL
		dZ = ce
		d0 = dW
		goto t
	}
	dX = hi
	goto bT
bU:
	cf = dX
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(bf))) = W
	bj = base.B2i32(W == 0)
	goto ah
ai:
	if bj != 0 {
		goto f
	}
	if W&3 != 0 {
		goto f
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4436(m, f, W)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		x = bj
		y = W
		z = U
		A = f
		B = i
		C = V
		D = e
		E = h
		F = j
		G = 5
		goto a
	}
	goto f
al:
	hA = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = hA | 8388608
	goto am
an:
	hC = *(*int32)(unsafe.Add(a, uint32(K+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(hC+16)))
	w = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = w & 2147418113
	if aN == 858980353 {
		ao = r
		ap = aM
		aq = aN
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	if aN == 1145307137 {
		ao = r
		ap = aM
		aq = aN
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	if w&2 == 0 {
		goto bV
	}
	bk = aM
	X = aN
bW:
	if X == 858980353 {
		ao = r
		ap = bk
		aq = X
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	if X == 1145307137 {
		ao = r
		ap = bk
		aq = X
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(bk-4)))
	if ci == 0 {
		ao = r
		ap = ci
		aq = X
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	bl = ci
	cj = X
	ck = w
	goto ao
bV:
	d2 = aM
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d2-4)))
	ch = hD & -4
	d3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if d3&2 == 0 {
		d2 = ch
		goto bX
	}
	bk = ch
	X = d3 & 2147418113
	goto bW
ap:
	m.StepsLeft = b - 1
	hF = Fn8745(m, K, bl, aO, aP, aQ, f, h, 0)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		x = r
		y = bl
		z = cj
		A = f
		B = i
		C = ck
		D = e
		E = h
		F = j
		G = 6
		goto a
	}
	d4 = hF
	goto aq
ar:
	m.G0 = J + 16
	m.StepsLeft = b
	return cl
as:
	ed = 2
	ee = 0
	hJ = m.G1
	if hJ == ed {
		goto bY
	}
	bm = 16845135
	cn = ed
	co = ee
bZ:
	hR = m.G1
	if hR == 2 {
		goto b0
	}
	cp = ee
b1:
	hY = m.G1
	ef = 0
	if base.B2i32(hY == ef)|base.B2i32(cp == ef) != 0 {
		goto b2
	}
	cq = bm
b3:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(cp == 1) != 0 {
		goto b4
	}
b5:
	h3 = m.G1
	if h3 == 0 {
		goto b6
	}
b7:
	id = m.G1
	if id == 1 {
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = 7
		goto a
	}
	goto at
bY:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 12
	hN = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(cm)))
	hP = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	bm = hO
	cn = hP
	co = hQ
	goto bZ
u:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = ei
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = eh
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = co
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 12
	goto b7
b0:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	cp = hX
	goto b1
b2:
	m.StepsLeft = b - 1
	hZ = Fn8822(m, bm, cn, co)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		eh = bm
		ei = 0
		goto u
	}
	cq = hZ
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn4091(m, cq)
	a = m.M
	b = m.StepsLeft
	eg = 1
	h2 = m.G1
	if h2 == eg {
		eh = cq
		ei = eg
		goto u
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var k, bW, bX, bY, bZ, b0, g, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, c, U, l, i, d, aZ, a0, a1, O, P int32
	var V, W, X, Y, Z, cg, ch, ci, cj, ck, cl, cm, o, cn, a2, a3 int32
	var co, cp, Q, aa, b, n, cq, a4, cr, a5, a6, cs, ct, p, cu, cv int32
	var cw, cx, ab, ac, ad, ae, cy, a7, cz, aB, aC, aD, aE, cA, cB, a8 int32
	var cC, a9, cD, ba, bb, af, ag, ah, ai, aj, s, t, u, v, cE, cF int32
	var cG, e, cH, bc, ak, aF, al, bd, cI, cJ, cK, cL, w, cM, be, bf int32
	var bg, cN, cO, cP, bh, bi, bj, aG, cQ, bk, bl, cR, bm, cS, bn, bo int32
	var cT, am, R, aH, an, ao, cU, bp, cV, ap, aq, cW, cX, cY, bq, cZ int32
	var br, c0, c1, ar, as, at, au, c2, aI, c3, c4, c5, c6, c7, x, c8 int32
	var c9, da, db, dc, dd, av, aJ, aK, aL, aM, bs, de, df, dg, dh, di int32
	var dj, dk, bt, dl, bu, q, bv, dm, dn, aN, bw, bx, aw, do, by, dp int32
	var dq, bz, r, dr, ds, dt, du, dv, dw, dx, dy, y, dz, dA, dB, bA int32
	var dC, bB, bC, bD, bE, aO, dD, bF, bG, dE, dF, bH, dG, dH, aP, bI int32
	var bJ, bK, dI, bL, bM, bN, dJ, aQ, aR, S, bO, T, bP, dK, dL, dM int32
	var ax, aS, aT, aU, dN, dO, dP, dQ, dR, dS, ay, dT, dU, dV, dW, az int32
	var aV, aW, aX, dX, dY, dZ, d0, d1, d2, d3, d4, bQ, bR, d5, d6, bS int32
	var d7, d8, d9, ea, eb, ec, ed, aA, ee, ef, eg, bT, eh, aY, ei, bU int32
	var ej, z, A, B, C, D, E, F, G, H, I, J, K, L, N, ek int32
	var el, em, en, eo, ep, h, eq, er, es int32
	var j, bV, et, eu, ev, ew, ex, ey int64
	k = 0
	bW = m.G1
	if bW == 2 {
		goto h
	}
	c = l0
	U = l1
	l = l2
	i = l3
	d = l4
	aZ = k
	a0 = k
	a1 = k
	O = k
	P = k
	V = k
	W = k
	X = k
	Y = k
	Z = k
i:
	cg = m.G1
	if cg == 2 {
		goto j
	}
	o = k
k:
	cn = m.G1
	if cn == 0 {
		goto l
	}
	Q = U
	aa = aZ
	b = a0
	n = a1
m:
	cq = m.G1
	if Q != 0 {
		goto n
	}
	a4 = 1
o:
	if a4 == 0 {
		aB = Q
		aC = aa
		aD = O
		aE = P
		goto c
	}
	cr = m.G1
	a5 = 0
	if base.B2i32(cr == a5)|base.B2i32(o == a5) != 0 {
		goto p
	}
	p = Q
q:
	cu = m.G1
	if cu == 0 {
		goto r
	}
	ab = p
	ac = aa
	ad = O
	ae = P
s:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
u:
	aB = ab
	aC = ac
	aD = ad
	aE = ae
c:
	cA = m.G1
	if cA == 0 {
		goto v
	}
	af = aB
	ag = aC
	ah = aD
	ai = aE
	aj = V
	s = W
	t = X
	u = Y
	v = Z
w:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
	e = af
y:
	cH = m.G1
	if cH == 0 {
		goto z
	}
	am = ag
	R = n
	aH = ah
	an = ai
	ao = aj
A:
	cU = m.G1
	if cU == 0 {
		goto B
	}
	ap = am
	aq = aH
C:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(o == 3) != 0 {
		goto D
	}
E:
	cY = m.G1
	if cY == 0 {
		goto F
	}
	ar = ap
	as = R
	at = aq
	au = an
G:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(o == 4) != 0 {
		goto H
	}
	bB = as
I:
	bC = ar
	bD = at
	bE = au
	aO = bB
J:
	dD = m.G1
	if dD == 0 {
		goto K
	}
	aQ = l
	aR = i
	S = d
	bO = bC
	T = aO
	bP = bD
L:
	dK = m.G1
	if dK == 0 {
		goto M
	}
	ax = aR
	aS = bO
	aT = bP
	aU = bE
N:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(o == 5) != 0 {
		goto O
	}
	aY = ax
P:
	ei = m.G1
	if ei == 0 {
		goto Q
	}
R:
	bU = aY
S:
	ej = m.G1
	if ej == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 60
	b0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+48))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+56))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = b1
	U = cf
	l = b2
	i = b3
	d = b4
	aZ = b5
	a0 = b6
	a1 = b7
	O = b8
	P = b9
	V = ca
	W = cb
	X = cc
	Y = cd
	Z = ce
	goto i
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = N
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = L
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 60
	m.StepsLeft = f
	return 0
j:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	o = cm
	goto k
l:
	a2 = m.G0
	a3 = a2 - 112
	m.G0 = a3
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	cp = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Q = base.B2i32(cp == 4)
	aa = a2
	b = a3
	n = co
	goto m
n:
	a4 = cq
	goto o
p:
	a6 = 1
	m.StepsLeft = f - 1
	cs = Fn9430(m, c, n, a6)
	a = m.M
	f = m.StepsLeft
	ct = m.G1
	if ct == a6 {
		z = Q
		A = l
		B = i
		C = d
		D = aa
		E = n
		F = O
		G = P
		H = V
		I = W
		J = X
		K = Y
		L = Z
		N = 0
		goto a
	}
	p = cs
	goto q
r:
	cv = base.B2i32(p == 0)
	if p == 0 {
		aB = p
		aC = cv
		aD = O
		aE = P
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p+8)))
	cx = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ab = cx
	ac = c + 4
	ad = c + 276
	ae = cw
	goto s
t:
	m.StepsLeft = f - 1
	Fn9195(m, ac, ad, ae, ab, 295)
	a = m.M
	f = m.StepsLeft
	a7 = 1
	cz = m.G1
	if cz == a7 {
		z = ab
		A = l
		B = i
		C = d
		D = ac
		E = n
		F = ad
		G = ae
		H = V
		I = W
		J = X
		K = Y
		L = Z
		N = a7
		goto a
	}
	goto u
v:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	a8 = c + 28
	cC = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cC + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	ba = 32
	if cB == 134 {
		goto U
	}
	bb = 0
V:
	af = bb
	ag = a9
	ah = cD
	ai = b + 56
	aj = b + 48
	s = b + 40
	t = b + ba
	u = b + 24
	v = b + 16
	goto w
U:
	bb = ba
	goto V
x:
	m.StepsLeft = f - 1
	cF = Fn9235(m, ah, ag, af, ai, aj, s, t, u, v)
	a = m.M
	f = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		z = af
		A = l
		B = i
		C = d
		D = ag
		E = n
		F = ah
		G = ai
		H = aj
		I = s
		J = t
		K = u
		L = v
		N = 2
		goto a
	}
	e = cF
	goto y
z:
	bc = 8
	ak = *(*int32)(unsafe.Add(a, uint32(n+bc)))
	*(*int32)(unsafe.Add(a, uint32(e+bc))) = ak
	aF = *(*int32)(unsafe.Add(a, uint32(d+32)))
	al = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if al != 0 {
		goto W
	}
	if aF != 0 {
		goto X
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if cL == 0 {
		goto Y
	}
	w = d + 16
b:
	if w == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bf = w
	bg = cM
Z:
	cN = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bg + (cN - ak)
	cO = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bi = cO
aa:
	bj = e + 20
	aG = 8
	cQ = *(*int32)(unsafe.Add(a, uint32(l+aG)))
	bk = 4
	bl = *(*int32)(unsafe.Add(a, uint32(l+bk)))
	bV = 32
	*(*int64)(unsafe.Add(a, uint32(bj))) = base.I64_extend_i32_u(cQ-bl)<<(uint(bV)%64) | base.I64_extend_i32_u(bl-bi)
	*(*int32)(unsafe.Add(a, uint32(e+16))) = n
	cR = *(*int32)(unsafe.Add(a, uint32(i+aG)))
	bm = *(*int32)(unsafe.Add(a, uint32(i+bk)))
	cS = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bn = bm - cS
	*(*int64)(unsafe.Add(a, uint32(e+32))) = base.I64_extend_i32_u(cR-bm)<<(uint(bV)%64) | base.I64_extend_i32_u(bn)
	et = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e+40))) = et
	bo = d + aG
	cT = *(*int32)(unsafe.Add(a, uint32(bo)))
	am = cT
	R = bo
	aH = bn
	an = bj
	ao = ak
	goto A
d:
	cP = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = cP - (ak + bh)
	bi = bh
	goto aa
Y:
	be = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if be == 0 {
		goto d
	}
	bf = d
	bg = be
	goto Z
W:
	if aF != 0 {
		goto ab
	}
ac:
	w = al + 8
	goto b
ab:
	bd = d + 28
	cI = *(*int32)(unsafe.Add(a, uint32(bd)))
	cJ = *(*int32)(unsafe.Add(a, uint32(al+12)))
	cK = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if uint32(cJ+cK) < uint32(cI+aF) {
		w = bd
		goto b
	}
	goto ac
X:
	w = d + 28
	goto b
B:
	bp = 0
	if am == bp {
		bC = am
		bD = aH
		bE = an
		aO = bp
		goto J
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = c + 156
	aq = cV
	goto C
D:
	m.StepsLeft = f - 1
	Fn9225(m, ap, aq, R)
	a = m.M
	f = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		z = e
		A = l
		B = i
		C = d
		D = ap
		E = R
		F = aq
		G = an
		H = ao
		I = s
		J = t
		K = u
		L = v
		N = 3
		goto a
	}
	goto E
F:
	bq = c + 28
	cZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+24))))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	eu = *(*int64)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ev
	ar = br
	as = b + 8
	at = c0
	au = c1
	goto G
H:
	aI = 0
	c3 = m.G1
	if c3 == 2 {
		goto ad
	}
	av = au
	aJ = ar
	aK = at
	aL = as
	aM = b
	bs = aI
ae:
	de = m.G1
	if de == 2 {
		goto af
	}
	bt = aI
ag:
	dl = m.G1
	if dl == 0 {
		goto ah
	}
	q = bs
	bv = aI
ai:
	dm = m.G1
	if dm == 0 {
		goto aj
	}
ak:
	do = m.G1
	by = 0
	if base.B2i32(do == by)|base.B2i32(bt == by) != 0 {
		goto al
	}
	bz = q
am:
	r = bz
an:
	dr = m.G1
	if dr == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dC = m.G1
	if dC == 1 {
		z = e
		A = l
		B = i
		C = d
		D = ar
		E = as
		F = at
		G = au
		H = ao
		I = s
		J = t
		K = u
		L = v
		N = 4
		goto a
	}
	bB = bA
	goto I
ad:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 24
	c7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	da = *(*int32)(unsafe.Add(a, uint32(x)+12))
	db = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	av = c8
	aJ = dd
	aK = c9
	aL = da
	aM = db
	bs = dc
	goto ae
ap:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 24
	bA = 0
	goto e
af:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bt = dk
	goto ag
ah:
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	q = bu
	bv = base.B2i32(bu == 0)
	goto ai
aj:
	if bv != 0 {
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bw = dn - aN
	bx = q + aN
	aw = (-12 - bx) & 3
	if uint32(bw) < uint32(aw) {
		goto f
	}
	if !(uint32(bw-aw) < 24) {
		*(*int32)(unsafe.Add(a, uint32(q+8))) = aw + aN + 24
		r = aw + (bx + 12)
		goto an
	}
f:
	goto ak
al:
	m.StepsLeft = f - 1
	dp = Fn9150(m, av, 24, 4)
	a = m.M
	f = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto ap
	}
	bz = dp
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aJ
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(aK)
	ds = 5
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ds)
	ew = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ex
	bA = r
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(e+48))) = aO
	bF = d + 28
	ey = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(e+52))) = ey
	bG = e + 68
	dE = *(*int32)(unsafe.Add(a, uint32(d+36)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if dF == 23 {
		goto aq
	}
ar:
	aP = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bI = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(bJ != 157)&base.B2i32(bJ != 27) == 0 {
		goto as
	}
	bM = aP
at:
	bN = c + 32
	dJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	aQ = bN
	aR = base.B2i32(bI != dJ)
	S = bM
	bO = bG
	T = bI
	bP = bF
	goto L
aq:
	bH = e + 2
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	dH = dG | 4
	*(*uint16)(unsafe.Add(a, uint32(bH))) = uint16(dH)
	goto ar
as:
	bK = aP - 1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if dI == 64 {
		goto au
	}
	bL = aP
av:
	bM = bL
	goto at
au:
	bL = bK
	goto av
M:
	if aR != 0 {
		goto aw
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if S == dL {
		dM = *(*int32)(unsafe.Add(a, uint32(c+40)))
		bU = dM
		goto S
	}
aw:
	ax = c + 4
	aS = c + 40
	aT = c + 364
	aU = S - T
	goto N
O:
	dO = m.G1
	if dO == 2 {
		goto ax
	}
	az = ax
	aV = aT
	aW = T
	aX = aU
ay:
	dX = m.G1
	dY = m.G1
	if dY == 2 {
		goto az
	}
	bQ = 0
aA:
	if base.B2i32(dX == 0)|base.B2i32(bQ == 0) != 0 {
		goto aB
	}
	bS = az
aC:
	d7 = m.G1
	if d7 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eh = m.G1
	if eh == 1 {
		z = e
		A = aQ
		B = ax
		C = S
		D = aS
		E = T
		F = aT
		G = aU
		H = ao
		I = s
		J = t
		K = u
		L = v
		N = 5
		goto a
	}
	aY = bT
	goto P
ax:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 16
	dS = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(ay)))
	dU = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = dT
	aV = dU
	aW = dV
	aX = dW
	goto ay
aE:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bR
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aX
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 16
	bT = 0
	goto g
az:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bQ = d4
	goto aA
aB:
	bR = 0
	m.StepsLeft = f - 1
	d5 = Fn9189(m, az, aV, aW, aX, bR)
	a = m.M
	f = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto aE
	}
	bS = d5
	goto aC
aD:
	bT = bS
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(aS))) = aY
	*(*int32)(unsafe.Add(a, uint32(c+36))) = S
	*(*int32)(unsafe.Add(a, uint32(aQ))) = T
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = bU
	m.G0 = b + 112
	m.StepsLeft = f
	return e
}
