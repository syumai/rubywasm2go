package p119

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p109"
	"math"
	"unsafe"
)

func Fn81(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aO, aP, aQ, aR, aS, t, aT, aU, aV, aW, aX, aY, d, e, c int32
	var J, ao, q, aZ, a0, a1, a2, a3, a4, a5, g, a6, u, a7, K, L int32
	var B, a8, ap, a9, aq, ba, bb, bc, ar, N, bd, as, at, W, f, v int32
	var be, O, X, Y, bf, au, bg, bh, av, bi, aw, bj, h, bk, bl, r int32
	var bm, C, D, bn, Z, bo, bp, bq, br, bs, ax, bt, bu, w, ay, bv int32
	var bw, bx, by, bz, bA, bB, aa, bC, az, P, aA, bD, Q, bE, aB, bF int32
	var bG, aC, bH, R, aD, bI, bJ, ab, bK, bL, aE, bM, bN, aF, aG, aH int32
	var bO, bP, bQ, bR, bS, bT, aI, bU, bV, bW, bX, bY, ac, bZ, E, F int32
	var G, b0, b1, b2, ad, ae, af, b3, b4, b5, ag, ah, ai, b6, b7, S int32
	var b8, b9, ca, T, aj, ak, aJ, cb, aK, aL, s, x, y, z, cc, aM int32
	var cd, ce, al, am, H, U, an, V, cf, aN, cg, ch, i, j, k, l int32
	var n, o, p, ci, cj, ck, cl, cm, cn, A, co, cp, cq int32
	_ = bL
	I = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	d = l0
	e = l1
	c = l2
	J = I
	ao = I
	q = I
h:
	aZ = m.G1
	if aZ == 2 {
		goto i
	}
	g = I
j:
	a6 = m.G1
	if a6 != 0 {
		goto k
	}
	u = base.B2i32(c == 0)
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	L = J
	B = u
n:
	a8 = m.G1
	if B != 0 {
		goto o
	}
	ap = 1
p:
	if ap != 0 {
		goto q
	}
	N = L
r:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	W = N
	f = B
	v = q
t:
	be = m.G1
	if be == 0 {
		goto u
	}
	Y = W
v:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	bh = m.G1
	if bh == 0 {
		goto y
	}
	av = Y
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	C = av
	D = v
B:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	bY = m.G1
	if bY == 0 {
		goto E
	}
	E = C
	F = f
	G = D
c:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	b2 = m.G1
	if b2 == 0 {
		goto H
	}
	ad = E
	ae = F
	af = G
I:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	ag = ad
	ah = ae
	ai = af
M:
	b6 = m.G1
	if b6 == 0 {
		goto N
	}
	S = d
O:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	ca = m.G1
	if ca == 0 {
		goto R
	}
	T = S
	aj = ag
	ak = ah
	aJ = ai
S:
	cb = m.G1
	if cb == 0 {
		goto T
	}
	aL = aJ
U:
	s = T
	x = aj
	y = ak
	z = aL
b:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	ce = m.G1
	if ce == 0 {
		goto X
	}
	al = s
	am = e
	H = c
	U = x
	an = y
	V = z
e:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 7) != 0 {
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
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+20))
	d = aT
	e = aU
	c = aV
	J = aW
	ao = aY
	q = aX
	goto h
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = p
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	m.StepsLeft = b
	return 0
i:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	g = a5
	goto j
k:
	u = ao
	goto l
m:
	if u != 0 {
		E = J
		F = u
		G = q
		goto c
	}
	if c&3 != 0 {
		E = J
		F = u
		G = q
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K&2048 != 0 {
		E = K
		F = u
		G = q
		goto c
	}
	L = K
	B = base.B2i32(K&16415 != 16389)
	goto n
o:
	ap = a8
	goto p
q:
	a9 = m.G1
	aq = 0
	if base.B2i32(a9 == aq)|base.B2i32(g == aq) != 0 {
		goto ab
	}
ac:
	bb = m.G1
	if bb != 0 {
		goto ad
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = bc
ae:
	N = ar
	goto r
ab:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		i = d
		j = e
		k = c
		l = L
		n = B
		o = q
		p = 0
		goto a
	}
	goto ac
ad:
	ar = L
	goto ae
s:
	if N&31 != 12 {
		ad = N
		ae = B
		af = q
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = as & -2
	W = at
	f = at
	v = as
	goto t
u:
	O = W
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 17198480 {
		av = O
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if X != 0 {
		O = X
		goto af
	}
	Y = X
	goto v
w:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17198480)
	a = m.M
	b = m.StepsLeft
	au = 1
	bg = m.G1
	if bg == au {
		i = d
		j = e
		k = c
		l = Y
		n = f
		o = v
		p = au
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aw = c + 20
	if v&1 == 0 {
		goto ag
	}
	h = aw
ah:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+382)))
	if bk == 1 {
		ag = h
		ah = f
		ai = v
		goto M
	}
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+382)) = uint8(bl)
	if d <= 0 {
		T = d
		aj = h
		ak = f
		aJ = v
		goto S
	}
	r = *(*int32)(unsafe.Add(a, uint32(d<<2+e-4)))
	if r == 0 {
		s = d
		x = h
		y = f
		z = r
		goto b
	}
	if r&3 != 0 {
		s = d
		x = h
		y = f
		z = r
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if bm&31 != 8 {
		s = d
		x = h
		y = f
		z = r
		goto b
	}
	C = h
	D = r
	goto B
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(aw)))
	h = bj
	goto ah
C:
	Z = 0
	bo = m.G1
	if bo == 2 {
		goto ai
	}
	w = D
	ay = Z
aj:
	bv = m.G1
	if bv == 2 {
		goto ak
	}
	aa = Z
al:
	bC = m.G1
	if bC == 0 {
		goto am
	}
	P = ay
	aA = Z
an:
	bD = m.G1
	if bD == 0 {
		goto ao
	}
	Q = P
ap:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(aa == aB) != 0 {
		goto aq
	}
	aC = w
ar:
	bH = m.G1
	if bH == 0 {
		goto d
	}
	R = aC
	aD = Q
as:
	bI = m.G1
	if bI == 0 {
		goto at
	}
	ab = aD
au:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(aa == 1) != 0 {
		goto av
	}
aw:
	bN = m.G1
	if bN == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bX = m.G1
	if bX == 1 {
		i = d
		j = e
		k = c
		l = C
		n = f
		o = D
		p = 2
		goto a
	}
	goto D
ai:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	bu = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	w = bt
	ay = bu
	goto aj
f:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aH
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aF
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	goto d
ak:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aa = bB
	goto al
am:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	P = az
	aA = az & 32768
	goto an
ao:
	if aA != 0 {
		R = w
		aD = P
		goto as
	}
	Q = int32(uint32(P)>>16) & 15
	goto ap
aq:
	m.StepsLeft = b - 1
	bF = Fn4745(m, w, Q)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		aF = w
		aG = Q
		aH = 0
		goto f
	}
	aC = bF
	goto ar
at:
	bJ = *(*int32)(unsafe.Add(a, uint32(R+28)))
	ab = bJ
	goto au
av:
	m.StepsLeft = b - 1
	bL = Fn4745(m, R, ab)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bM = m.G1
	if bM == aE {
		aF = R
		aG = ab
		aH = aE
		goto f
	}
	goto aw
E:
	ac = d - 1
	if ac != 0 {
		s = ac
		x = C
		y = f
		z = D
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	al = ac
	am = e
	H = c
	U = C
	an = f
	V = bZ
	goto e
F:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = d
		j = e
		k = c
		l = E
		n = F
		o = G
		p = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16828288)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = d
		j = e
		k = c
		l = ad
		n = ae
		o = af
		p = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	S = b7
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16828261, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = S
		j = e
		k = c
		l = ag
		n = ah
		o = ai
		p = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aK = 2
	if 0 <= T {
		al = T
		am = e
		H = c
		U = aj
		an = ak
		V = aK
		goto e
	}
	aL = aK
	goto U
V:
	aM = 0
	m.StepsLeft = b - 1
	Fn8601(m, s, aM, aM)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		i = s
		j = e
		k = c
		l = x
		n = y
		o = z
		p = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aN = 1
	m.StepsLeft = b - 1
	Fn92(m, U, V, H, aN)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == aN {
		i = al
		j = am
		k = H
		l = U
		n = an
		o = V
		p = 7
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return H
}
func Fn103(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cH, cI, cJ, cK, cL, z, cM, cN, cO, cP, cQ, cR, c, ax, J int32
	var ay, az, aA, cS, cT, cU, cV, cW, cX, cY, K, cZ, c0, ae, c1, af int32
	var aB, bg, bh, bi, bj, w, d, aC, q, e, A, c2, c3, bk, c4, c5 int32
	var bl, n, f, bm, c6, bn, L, bo, bp, N, c7, bq, O, br, bs, P int32
	var c8, aD, Q, bt, bu, R, c9, bv, bw, g, h, r, da, ag, aE, db int32
	var bx, by, bz, bA, aF, aG, ah, B, C, ai, bB, dc, bC, bD, aH, bE int32
	var aI, aJ, dd, bF, de, df, dg, dh, di, aK, dj, dk, dl, aL, aM, aN int32
	var dm, dn, do, dp, dq, dr, ds, dt, bG, bH, du, dv, dw, dx, dy, dz int32
	var dA, dB, aO, dC, dD, dE, dF, dG, bI, aP, dH, bJ, dI, bK, o, s int32
	var bL, dJ, bM, S, bN, bO, T, dK, bP, U, bQ, bR, V, dL, aQ, W int32
	var bS, bT, X, dM, bU, bV, i, j, t, dN, aj, aR, dO, bW, bX, bY int32
	var bZ, aS, aT, ak, D, E, al, b0, dP, b1, b2, aU, x, p, dQ, b3 int32
	var dR, b4, u, b5, dS, Y, b6, b7, Z, dT, aa, b8, b9, ab, dU, ca int32
	var ac, cb, cc, ad, dV, cd, k, l, v, dW, am, aV, dX, ce, cf, cg int32
	var ch, aW, aX, an, F, G, ao, ci, dY, cj, ck, aY, cl, cm, dZ, aZ int32
	var a0, a1, d0, d1, d2, d3, d4, d5, a2, d6, d7, d8, a3, a4, a5, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, cn, co, eh, ei, ej, ek, el, em, en int32
	var eo, a6, ep, eq, er, cp, es, et, a7, H, cq, eu, ap, ev, ew, ex int32
	var ey, ez, eA, a8, eB, eC, eD, a9, aq, ba, eE, eF, eG, eH, eI, eJ int32
	var eK, cr, eL, eM, cs, eN, eO, eP, eQ, eR, eS, eT, eU, bb, eV, eW int32
	var eX, eY, eZ, bc, ct, e0, cu, cv, bd, cw, e1, cx, cy, cz, cA, cB int32
	var e2, e3, e4, e5, e6, e7, cC, e8, e9, be, bf, fa, fb, fc, fd, fe int32
	var ff, fg, fh, cD, cE, fi, fj, fk, fl, fm, fn, fo, fp, cF, fq, fr int32
	var fs, ft, fu, ar, as, at, au, av, aw, fv, fw, fx, fy, fz, fA, I int32
	var fB, fC, fD, cG int32
	y = 0
	cH = m.G1
	if cH == 2 {
		goto s
	}
	c = l0
	ax = l1
	J = l2
	ay = y
	az = y
	aA = y
t:
	cS = m.G1
	if cS == 2 {
		goto u
	}
	K = y
v:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	ae = ax
x:
	c1 = m.G1
	if c1 == 0 {
		goto y
	}
	w = ae
	d = J
	aC = y
	q = ay
	e = az
	A = aA
z:
	c2 = m.G1
	if c2 == 0 {
		goto A
	}
	bk = y
B:
	c4 = m.G1
	if c4 == 0 {
		goto C
	}
	aI = w
	aJ = A
D:
	dd = m.G1
	bF = 0
	if base.B2i32(dd == bF)|base.B2i32(K == bF) != 0 {
		goto E
	}
F:
	dG = m.G1
	if dG == 0 {
		goto G
	}
	bI = aI
	aP = aJ
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	a0 = bI
	a1 = aP
J:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(K == 1) != 0 {
		goto K
	}
L:
	et = m.G1
	if et == 0 {
		goto M
	}
	a7 = a0
	H = a1
h:
	if H != 0 {
		goto N
	}
	cq = e
O:
	eu = m.G1
	if eu != 0 {
		goto P
	}
	ap = cq
Q:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(K == 2) != 0 {
		goto R
	}
S:
	eZ = m.G1
	if eZ == 0 {
		goto T
	}
	bc = ap
	ct = H
U:
	e0 = m.G1
	if e0 != 0 {
		goto V
	}
	cu = bc + 1
W:
	cv = bc
	bd = cu
	cw = ct
X:
	e1 = m.G1
	if e1 == 0 {
		goto Y
	}
	cx = cv
	cy = bd
	cz = q
	cA = e
	cB = cw
Z:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(K == 3) != 0 {
		goto aa
	}
ab:
	fu = m.G1
	if fu == 0 {
		goto ac
	}
	m.StepsLeft = b
	return
s:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 24
	cL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(z)))
	cN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(z)+20))
	c = cM
	ax = cN
	J = cO
	ay = cR
	az = cP
	aA = cQ
	goto t
g:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = aw
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = at
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 24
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
	K = cY
	goto v
w:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	ae = base.B2i32(c0 == 0)
	goto x
y:
	if ae != 0 {
		cx = ae
		cy = J
		cz = ay
		cA = az
		cB = aA
		goto Z
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = af + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	bg = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if bg != 0 {
		goto ad
	}
	bh = af
ae:
	if J != 0 {
		goto af
	}
	bi = af
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = aB
	d = bj
	aC = bg
	q = bi
	e = af
	A = base.B2i32(uint32(bj) <= uint32(aB))
	goto z
ad:
	bh = J
	goto ae
af:
	bi = bh
	goto ag
A:
	if A != 0 {
		a7 = w
		H = A
		goto h
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bk = c3 - 42
	goto B
C:
	switch bk {
	case 0:
		bI = w
		aP = A
		goto H
	default:
		a7 = w
		H = A
		goto h
	case 5:
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if c5 == e {
		goto ah
	}
	n = w
ai:
	f = d - n
	bm = 0
	if n&3 == bm {
		goto i
	}
	if f == 0 {
		goto i
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if c6 == 10 {
		goto aj
	}
	bn = 1
	L = f - bn
	bo = 0
	bp = base.B2i32(L != bo)
	N = n + bn
	if N&3 == bo {
		g = N
		h = L
		r = bp
		goto a
	}
	if L == 0 {
		g = N
		h = L
		r = bp
		goto a
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if c7 == 10 {
		B = N
		C = L
		goto d
	}
	bq = 2
	O = f - bq
	br = 0
	bs = base.B2i32(O != br)
	P = n + bq
	if P&3 == br {
		g = P
		h = O
		r = bs
		goto a
	}
	if O == 0 {
		g = P
		h = O
		r = bs
		goto a
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if c8 == 10 {
		B = P
		C = O
		goto d
	}
	aD = 3
	Q = f - aD
	bt = 0
	bu = base.B2i32(Q != bt)
	R = n + aD
	if R&aD == bt {
		g = R
		h = Q
		r = bu
		goto a
	}
	if Q == 0 {
		g = R
		h = Q
		r = bu
		goto a
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if c9 == 10 {
		B = R
		C = Q
		goto d
	}
	bv = 4
	bw = f - bv
	g = n + bv
	h = bw
	r = base.B2i32(bw != 0)
a:
	if r == 0 {
		goto j
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if da == 10 {
		aG = g
		ah = h
		goto k
	}
	if uint32(h) < 4 {
		aG = g
		ah = h
		goto k
	}
	ag = g
	aE = h
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(ag)))
	bx = db ^ 168430090
	by = -2139062144
	if (16843008-bx|bx)&by != by {
		B = ag
		C = aE
		goto d
	}
	bz = 4
	bA = ag + bz
	aF = aE - bz
	if 3 < uint32(aF) {
		ag = bA
		aE = aF
		goto ak
	}
	aG = bA
	ah = aF
k:
	if ah == 0 {
		goto j
	}
	B = aG
	C = ah
d:
	ai = B
	bB = C
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if 10 == dc {
		goto am
	}
	bC = 1
	bD = bB - bC
	if bD != 0 {
		ai = ai + bC
		bB = bD
		goto al
	}
j:
	aH = 0
an:
	if aH != 0 {
		bc = aH
		ct = f
		goto U
	}
	bE = base.B2i32(aC == 0)
	if aC == 0 {
		cv = bE
		bd = d
		cw = f
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = e
	aI = bE
	aJ = f
	goto D
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bl
	n = bl
	goto ai
i:
	g = n
	h = f
	r = base.B2i32(f != bm)
	goto a
aj:
	B = n
	C = f
	goto d
am:
	aH = ai
	goto an
E:
	de = m.G1
	if de == 2 {
		goto ao
	}
	aL = 16876681
	aM = c
	aN = q
ap:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto aq
	}
	bG = 0
ar:
	if base.B2i32(dm == 0)|base.B2i32(bG == 0) != 0 {
		goto as
	}
at:
	dv = m.G1
	if dv == 0 {
		goto au
	}
av:
	dF = m.G1
	if dF == 1 {
		ar = aI
		as = d
		at = q
		au = e
		av = aJ
		aw = 0
		goto g
	}
	goto F
ao:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 12
	di = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(aK)))
	dk = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aL = dj
	aM = dk
	aN = dl
	goto ap
aw:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 12
	goto av
aq:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bG = dt
	goto ar
as:
	bH = 1
	m.StepsLeft = b - 1
	Fn115(m, aL, aM, aN, bH)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == bH {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bJ = e + 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
	dI = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if dI == e {
		goto ax
	}
	o = bJ
ay:
	s = d - o
	bL = 0
	if o&3 == bL {
		goto l
	}
	if s == 0 {
		goto l
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if dJ == 42 {
		goto az
	}
	bM = 1
	S = s - bM
	bN = 0
	bO = base.B2i32(S != bN)
	T = o + bM
	if T&3 == bN {
		i = T
		j = S
		t = bO
		goto b
	}
	if S == 0 {
		i = T
		j = S
		t = bO
		goto b
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if dK == 42 {
		D = T
		E = S
		goto e
	}
	bP = 2
	U = s - bP
	bQ = 0
	bR = base.B2i32(U != bQ)
	V = o + bP
	if V&3 == bQ {
		i = V
		j = U
		t = bR
		goto b
	}
	if U == 0 {
		i = V
		j = U
		t = bR
		goto b
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dL == 42 {
		D = V
		E = U
		goto e
	}
	aQ = 3
	W = s - aQ
	bS = 0
	bT = base.B2i32(W != bS)
	X = o + aQ
	if X&aQ == bS {
		i = X
		j = W
		t = bT
		goto b
	}
	if W == 0 {
		i = X
		j = W
		t = bT
		goto b
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dM == 42 {
		D = X
		E = W
		goto e
	}
	bU = 4
	bV = s - bU
	i = o + bU
	j = bV
	t = base.B2i32(bV != 0)
b:
	if t == 0 {
		goto m
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if dN == 42 {
		aT = i
		ak = j
		goto n
	}
	if uint32(j) < 4 {
		aT = i
		ak = j
		goto n
	}
	aj = i
	aR = j
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aj)))
	bW = dO ^ 707406378
	bX = -2139062144
	if (16843008-bW|bW)&bX != bX {
		D = aj
		E = aR
		goto e
	}
	bY = 4
	bZ = aj + bY
	aS = aR - bY
	if 3 < uint32(aS) {
		aj = bZ
		aR = aS
		goto aA
	}
	aT = bZ
	ak = aS
n:
	if ak == 0 {
		goto m
	}
	D = aT
	E = ak
e:
	al = D
	b0 = E
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if 42 == dP {
		goto aC
	}
	b1 = 1
	b2 = b0 - b1
	if b2 != 0 {
		al = al + b1
		b0 = b2
		goto aB
	}
m:
	aU = 0
aD:
	if aU != 0 {
		goto aE
	}
	cl = aP
aF:
	if 3 <= d-e {
		goto aG
	}
aH:
	aZ = d
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = e
	a0 = aZ
	a1 = cl
	goto J
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bK
	o = bK
	goto ay
l:
	i = o
	j = s
	t = base.B2i32(s != bL)
	goto b
az:
	D = o
	E = s
	goto e
aC:
	aU = al
	goto aD
aE:
	x = aU
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = x + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	dQ = base.B2i32(uint32(d) <= uint32(p))
	if uint32(d) <= uint32(p) {
		b4 = dQ
		goto o
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	dR = base.B2i32(b3 != 47)
	if b3 != 47 {
		b4 = dR
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 2
	m.StepsLeft = b
	return
aK:
	cl = b4
	goto aF
o:
	u = d - p
	b5 = 0
	if p&3 == b5 {
		goto p
	}
	if u == 0 {
		goto p
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if dS == 42 {
		goto aL
	}
	Y = u - 1
	b6 = 0
	b7 = base.B2i32(Y != b6)
	Z = x + 2
	if Z&3 == b6 {
		k = Z
		l = Y
		v = b7
		goto c
	}
	if Y == 0 {
		k = Z
		l = Y
		v = b7
		goto c
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if dT == 42 {
		F = Z
		G = Y
		goto f
	}
	aa = u - 2
	b8 = 0
	b9 = base.B2i32(aa != b8)
	cG = 3
	ab = x + cG
	if ab&cG == b8 {
		k = ab
		l = aa
		v = b9
		goto c
	}
	if aa == 0 {
		k = ab
		l = aa
		v = b9
		goto c
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if dU == 42 {
		F = ab
		G = aa
		goto f
	}
	ca = 3
	ac = u - ca
	cb = 0
	cc = base.B2i32(ac != cb)
	ad = x + 4
	if ad&ca == cb {
		k = ad
		l = ac
		v = cc
		goto c
	}
	if ac == 0 {
		k = ad
		l = ac
		v = cc
		goto c
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if dV == 42 {
		F = ad
		G = ac
		goto f
	}
	cd = u - 4
	k = x + 5
	l = cd
	v = base.B2i32(cd != 0)
c:
	if v == 0 {
		goto q
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dW == 42 {
		aX = k
		an = l
		goto r
	}
	if uint32(l) < 4 {
		aX = k
		an = l
		goto r
	}
	am = k
	aV = l
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = *(*int32)(unsafe.Add(a, uint32(am)))
	ce = dX ^ 707406378
	cf = -2139062144
	if (16843008-ce|ce)&cf != cf {
		F = am
		G = aV
		goto f
	}
	cg = 4
	ch = am + cg
	aW = aV - cg
	if 3 < uint32(aW) {
		am = ch
		aV = aW
		goto aM
	}
	aX = ch
	an = aW
r:
	if an == 0 {
		goto q
	}
	F = aX
	G = an
f:
	ao = F
	ci = G
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if 42 == dY {
		goto aO
	}
	cj = 1
	ck = ci - cj
	if ck != 0 {
		ao = ao + cj
		ci = ck
		goto aN
	}
q:
	aY = 0
aP:
	if aY != 0 {
		x = aY
		goto aJ
	}
	goto aK
p:
	k = p
	l = u
	v = base.B2i32(u != b5)
	goto c
aL:
	F = p
	G = u
	goto f
aO:
	aY = ao
	goto aP
aG:
	cm = d - 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if dZ == 42 {
		aZ = cm
		goto aI
	}
	goto aH
K:
	d1 = m.G1
	if d1 == 2 {
		goto aQ
	}
	a3 = 16979464
	a4 = c
	a5 = q
aR:
	d9 = m.G1
	ea = m.G1
	if ea == 2 {
		goto aS
	}
	cn = 0
aT:
	if base.B2i32(d9 == 0)|base.B2i32(cn == 0) != 0 {
		goto aU
	}
aV:
	ei = m.G1
	if ei == 0 {
		goto aW
	}
aX:
	cp = 1
	es = m.G1
	if es == cp {
		ar = a0
		as = d
		at = q
		au = e
		av = a1
		aw = cp
		goto g
	}
	goto L
aQ:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 12
	d5 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	d7 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a3 = d6
	a4 = d7
	a5 = d8
	goto aR
aY:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a5
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	goto aX
aS:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	cn = eg
	goto aT
aU:
	co = 1
	m.StepsLeft = b - 1
	Fn115(m, a3, a4, a5, co)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == co {
		goto aY
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cq = q
	goto O
P:
	ap = a7
	goto Q
R:
	ew = m.G1
	if ew == 2 {
		goto aZ
	}
	a9 = 16814001
	aq = c
	ba = H
a0:
	eE = m.G1
	if eE == 2 {
		goto a1
	}
	cr = 0
a2:
	eL = m.G1
	if eL == 0 {
		goto a3
	}
a4:
	eM = m.G1
	cs = 0
	if base.B2i32(eM == cs)|base.B2i32(cr == cs) != 0 {
		goto a5
	}
a6:
	eO = m.G1
	if eO == 0 {
		goto a7
	}
a8:
	eY = m.G1
	if eY == 1 {
		ar = ap
		as = d
		at = q
		au = e
		av = H
		aw = 2
		goto g
	}
	goto S
aZ:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(a8)))
	eC = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	a9 = eB
	aq = eC
	ba = eD
	goto a0
a9:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = 0
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a9
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = ba
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 12
	goto a8
a1:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	cr = eK
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ap
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn104(m, a9, aq, ba)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto a9
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cu = d
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd
	m.StepsLeft = b
	return
aa:
	e3 = m.G1
	if e3 == 2 {
		goto ba
	}
	be = 16814001
	bf = c
bb:
	fa = m.G1
	fb = m.G1
	if fb == 2 {
		goto bc
	}
	cD = 0
bd:
	if base.B2i32(fa == 0)|base.B2i32(cD == 0) != 0 {
		goto be
	}
bf:
	fj = m.G1
	if fj == 0 {
		goto bg
	}
bh:
	ft = m.G1
	if ft == 1 {
		ar = cx
		as = cy
		at = cz
		au = cA
		av = cB
		aw = 3
		goto g
	}
	goto ab
ba:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 8
	e7 = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(cC)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	be = e8
	bf = e9
	goto bb
bi:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = cE
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = be
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = bf
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 8
	goto bh
bc:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	cD = fh
	goto bd
be:
	cE = 0
	m.StepsLeft = b - 1
	Fn104(m, be, bf, cE)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto bi
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bm, bn, bo, bp, bq, c, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var d, i, R, aB, aC, F, G, S, j, bA, bB, bC, bD, bE, bF, bG int32
	var k, bH, bI, aD, T, f, bJ, U, bK, bL, aE, V, aF, bM, bN, W int32
	var aG, H, X, bO, aH, Y, bP, bQ, bR, bS, bT, aI, bU, bV, l, aJ int32
	var bW, bX, bY, bZ, b0, b1, b2, Z, b3, aK, I, aL, b4, J, b5, aM int32
	var b6, b7, aa, b8, q, aN, b9, ca, ab, cb, cc, aO, cd, aP, ce, aQ int32
	var aR, aS, cf, cg, ch, ci, cj, ck, aT, cl, cm, cn, ac, co, ad, cp int32
	var aU, aV, aW, ae, af, ag, aX, cq, ah, ai, aj, cr, cs, aY, aZ, g int32
	var ak, al, n, ct, cu, am, r, cv, an, ao, cw, a0, a1, a2, K, ap int32
	var aq, ar, as, at, cx, a3, cy, cz, au, L, s, t, o, p, cA, N int32
	var O, cB, a4, cC, cD, cE, cF, cG, av, cH, cI, cJ, P, aw, a5, cK int32
	var cL, cM, cN, cO, cP, cQ, a6, cR, cS, ax, cT, a7, a8, cU, cV, a9 int32
	var cW, cX, cY, cZ, c0, c1, c2, ay, c3, c4, c5, ba, c6, az, c7, bb int32
	var bc, bd, c8, be, bf, bg, bh, c9, bi, u, v, w, da, bj, bk, Q int32
	var x, db, dc, dd, aA, de, df, dg, bl, dh, y, z, A, B, C, D int32
	var E, di, dj, dk, dl, dm, dn, e, do, dp, dq int32
	h = 0
	bm = m.G1
	if bm == 2 {
		goto g
	}
	d = l0
	i = l1
	R = l2
	aB = h
	aC = h
	F = h
	G = h
	S = h
	j = h
h:
	bA = m.G1
	if bA == 2 {
		goto i
	}
	k = h
j:
	bH = m.G1
	if bH == 0 {
		goto k
	}
	T = aB
	f = aC
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	H = T
	X = S
n:
	bO = m.G1
	aH = 0
	if base.B2i32(bO == aH)|base.B2i32(k == aH) != 0 {
		goto o
	}
	ad = X
p:
	cp = m.G1
	if cp == 0 {
		goto q
	}
	aV = H
	aW = j
r:
	ae = aV
	af = ad
	ag = aW
s:
	aX = 0
	cq = m.G1
	if cq == aX {
		g = ae
		ak = af
		al = ag
		n = aX
		goto t
	}
	ah = ae
	ai = af
	aj = ag
c:
	cr = m.G1
	if cr != 0 {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	aY = cs
	aZ = 1
v:
	g = ah
	ak = ai
	al = aY
	n = aZ
t:
	ct = m.G1
	if ct == 0 {
		goto w
	}
	a0 = n
	a1 = F
	a2 = G
x:
	K = a0
	ap = g
	aq = a1
	ar = a2
	as = ak
	at = al
y:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
A:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	au = K
	L = ap
	s = aq
	t = ar
	o = as
	p = at
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
	N = s
	O = t
E:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	az = p
G:
	c7 = m.G1
	if c7 == 0 {
		u = N
		v = O
		w = az
		goto d
	}
	bb = N
	bc = O
	bd = az
H:
	c8 = m.G1
	if c8 != 0 {
		goto I
	}
	be = 6
J:
	bf = bb
	bg = be
	bh = bd
K:
	c9 = m.G1
	if c9 != 0 {
		goto L
	}
	bi = 4598323
M:
	u = bi
	v = bg
	w = bh
d:
	da = m.G1
	if da == 0 {
		goto N
	}
	Q = au
	x = L
O:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(k == 3) != 0 {
		goto P
	}
	aA = Q
Q:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(k == 4) != 0 {
		goto R
	}
	bl = x
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 36
	bq = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = br
	i = bz
	R = bs
	aB = bt
	aC = bu
	F = bv
	G = bw
	S = bx
	j = by
	goto h
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = E
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 36
	m.StepsLeft = b
	return 0
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	k = bG
	goto j
k:
	bI = m.G0
	aD = bI - 16
	m.G0 = aD
	T = base.B2i32(d <= 0)
	f = aD
	goto l
m:
	if T == 0 {
		goto U
	}
	W = 0
	if d < W {
		K = d
		ap = W
		aq = F
		ar = G
		as = S
		at = j
		goto y
	}
	aG = 2
	ae = W
	af = aG
	ag = aG
	goto s
V:
	H = bK
	X = U
	goto n
U:
	U = 2
	bK = *(*int32)(unsafe.Add(a, uint32(d<<(uint(U)%32)+i-4)))
	bL = m.G0
	aE = 16
	V = bL - aE
	m.G0 = V
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aF
	bM = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	m.StepsLeft = b - 1
	bN = Fn8587(m, bM)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + aE
	if bN != 0 {
		goto V
	}
	ah = d
	ai = U
	aj = j
	goto c
o:
	Y = 0
	bP = m.G1
	if bP == 2 {
		goto W
	}
	l = H
	aJ = Y
X:
	bW = m.G1
	if bW == 2 {
		goto Y
	}
	Z = Y
Z:
	b3 = m.G1
	if b3 == 0 {
		goto aa
	}
	I = aJ
	aL = Y
ab:
	b4 = m.G1
	if b4 == 0 {
		goto ac
	}
	J = I
ad:
	b5 = m.G1
	aM = 0
	if base.B2i32(b5 == aM)|base.B2i32(Z == aM) != 0 {
		goto ae
	}
	aa = l
af:
	b8 = m.G1
	if b8 == 0 {
		goto ag
	}
	q = aa
	aN = J
ah:
	b9 = m.G1
	if b9 == 0 {
		goto ai
	}
	ab = aN
aj:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(Z == 1) != 0 {
		goto ak
	}
	aP = q
al:
	ce = m.G1
	if ce == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	co = m.G1
	if co == 1 {
		y = d
		z = H
		A = F
		B = G
		C = X
		D = j
		E = 0
		goto a
	}
	ad = ac
	goto p
W:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aI)))
	bV = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	l = bU
	aJ = bV
	goto X
e:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aS
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 8
	ac = 0
	goto b
Y:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	Z = b2
	goto Z
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	I = aK
	aL = aK & 32768
	goto ab
ac:
	if aL != 0 {
		q = l
		aN = I
		goto ah
	}
	J = int32(uint32(I)>>16) & 15
	goto ad
ae:
	m.StepsLeft = b - 1
	b6 = Fn4745(m, l, J)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		aQ = l
		aR = J
		aS = 0
		goto e
	}
	aa = b6
	goto af
ag:
	ac = aa
	goto b
ai:
	ca = *(*int32)(unsafe.Add(a, uint32(q+28)))
	ab = ca
	goto aj
ak:
	m.StepsLeft = b - 1
	cc = Fn4745(m, q, ab)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cd = m.G1
	if cd == aO {
		aQ = q
		aR = ab
		aS = aO
		goto e
	}
	aP = cc
	goto al
am:
	ac = aP
	goto b
q:
	aU = d - 1
	if aU != 0 {
		ah = aU
		ai = ad
		aj = j
		goto c
	}
	aV = 0
	aW = 2
	goto r
u:
	aY = aj
	aZ = d
	goto v
w:
	if uint32(g) <= uint32(n) {
		goto an
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i+n<<2)))
	am = cu
	r = n + 1
ao:
	if uint32(g) <= uint32(r) {
		goto ap
	}
	cv = *(*int32)(unsafe.Add(a, uint32(r<<2+i)))
	an = cv
	ao = r + 1
aq:
	cw = base.B2i32(ao == g)
	if ao == g {
		au = cw
		L = g
		s = an
		t = am
		o = ak
		p = al
		goto C
	}
	a0 = g
	a1 = an
	a2 = am
	goto x
an:
	am = 2
	r = n
	goto ao
ap:
	an = 2
	ao = r
	goto aq
z:
	m.StepsLeft = b - 1
	Fn8601(m, K, 0, 3)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cy = m.G1
	if cy == a3 {
		y = K
		z = ap
		A = aq
		B = ar
		C = as
		D = at
		E = a3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	switch L {
	case 0:
	case 1:
		bb = s
		bc = t
		bd = p
		goto H
	case 2:
		bf = s
		bg = t
		bh = p
		goto K
	default:
		u = s
		v = t
		w = p
		goto d
	}
	N = 4598323
	O = 6
	goto E
F:
	a4 = 0
	cC = m.G1
	if cC == 2 {
		goto ar
	}
	P = 16949904
	aw = 11
	a5 = a4
as:
	cK = m.G1
	if cK == 2 {
		goto at
	}
	a6 = a4
au:
	cR = m.G1
	if cR == 0 {
		goto av
	}
	ax = a5
aw:
	cT = m.G1
	a7 = 0
	if base.B2i32(cT == a7)|base.B2i32(a6 == a7) != 0 {
		goto ax
	}
	a9 = P
ay:
	cW = m.G1
	if cW == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c6 = m.G1
	if c6 == 1 {
		y = au
		z = L
		A = N
		B = O
		C = o
		D = p
		E = 2
		goto a
	}
	az = ba
	goto G
ar:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(av)))
	cI = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(av)+8))
	P = cH
	aw = cI
	a5 = cJ
	goto as
aA:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = a8
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = P
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	ba = 0
	goto f
at:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a6 = cQ
	goto au
av:
	cS = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = cS
	goto aw
ax:
	a8 = 0
	m.StepsLeft = b - 1
	cU = Fn7552(m, ax, P, aw, a8)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aA
	}
	a9 = cU
	goto ay
az:
	ba = a9
	goto f
I:
	be = bc
	goto J
L:
	bi = bf
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	bj = 2
	if o != bj {
		goto aB
	}
	bk = bj
aC:
	Q = f + 4
	x = bk
	goto O
aB:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	bk = 3
	goto aC
P:
	m.StepsLeft = b - 1
	dc = Fn238(m, x, Q, f)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		y = Q
		z = x
		A = u
		B = v
		C = o
		D = w
		E = 3
		goto a
	}
	aA = dc
	goto Q
R:
	m.StepsLeft = b - 1
	df = Fn357(m, R, aA, u)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		y = aA
		z = x
		A = u
		B = v
		C = o
		D = w
		E = 4
		goto a
	}
	bl = df
	goto S
T:
	m.G0 = f + 16
	m.StepsLeft = b
	return bl
}
func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bs, bt, bu, bv, bw, c, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var d, e, S, aF, aG, G, H, T, j, bG, bH, bI, bJ, bK, bL, bM int32
	var k, bN, bO, aH, U, g, bP, V, bQ, bR, aI, W, aJ, bS, bT, X int32
	var aK, I, Y, bU, aL, Z, bV, bW, bX, bY, bZ, aM, b0, b1, l, aN int32
	var b2, b3, b4, b5, b6, b7, b8, aa, b9, aO, J, aP, ca, K, cb, aQ int32
	var cc, cd, ab, ce, r, aR, cf, cg, ac, ch, ci, aS, cj, aT, ck, aU int32
	var aV, aW, cl, cm, cn, co, cp, cq, aX, cr, cs, ct, ad, cu, ae, cv int32
	var aY, aZ, a0, af, ag, ah, a1, cw, ai, aj, ak, cx, cy, a2, a3, h int32
	var al, am, n, cz, cA, an, s, a4, cB, ao, ap, aq, cC, a5, a6, a7 int32
	var a8, L, ar, as, at, au, av, aw, cD, a9, cE, cF, ax, ay, o, t int32
	var u, p, q, cG, N, O, cH, ba, cI, cJ, cK, cL, cM, az, cN, cO int32
	var cP, P, aA, bb, cQ, cR, cS, cT, cU, cV, cW, bc, cX, cY, aB, cZ int32
	var bd, be, c0, c1, bf, c2, c3, c4, c5, c6, c7, c8, aC, c9, da, db int32
	var bg, dc, aD, dd, bh, bi, bj, de, bk, bl, bm, bn, df, bo, v, w int32
	var x, dg, bp, bq, Q, R, dh, di, dj, aE, dk, dl, dm, br, dn, y int32
	var z, A, B, C, D, E, F, do, dp, dq, dr, ds, dt, f, du, dv int32
	var dw int32
	i = 0
	bs = m.G1
	if bs == 2 {
		goto g
	}
	d = l0
	e = l1
	S = l2
	aF = i
	aG = i
	G = i
	H = i
	T = i
	j = i
h:
	bG = m.G1
	if bG == 2 {
		goto i
	}
	k = i
j:
	bN = m.G1
	if bN == 0 {
		goto k
	}
	U = aF
	g = aG
l:
	bP = m.G1
	if bP == 0 {
		goto m
	}
	I = U
	Y = T
n:
	bU = m.G1
	aL = 0
	if base.B2i32(bU == aL)|base.B2i32(k == aL) != 0 {
		goto o
	}
	ae = Y
p:
	cv = m.G1
	if cv == 0 {
		goto q
	}
	aZ = I
	a0 = j
r:
	af = aZ
	ag = ae
	ah = a0
s:
	a1 = 0
	cw = m.G1
	if cw == a1 {
		h = af
		al = ag
		am = ah
		n = a1
		goto t
	}
	ai = af
	aj = ag
	ak = ah
c:
	cx = m.G1
	if cx != 0 {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = cy
	a3 = 1
v:
	h = ai
	al = aj
	am = a2
	n = a3
t:
	cz = m.G1
	if cz == 0 {
		goto w
	}
	a5 = n
	a6 = e
	a7 = G
	a8 = H
x:
	L = a5
	ar = a6
	as = h
	at = a7
	au = a8
	av = al
	aw = am
y:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
A:
	cF = m.G1
	if cF == 0 {
		goto B
	}
	ax = L
	ay = ar
	o = as
	t = at
	u = au
	p = av
	q = aw
C:
	cG = m.G1
	if cG == 0 {
		goto D
	}
	N = t
	O = u
E:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	aD = q
G:
	dd = m.G1
	if dd == 0 {
		v = N
		w = O
		x = aD
		goto d
	}
	bh = N
	bi = O
	bj = aD
H:
	de = m.G1
	if de != 0 {
		goto I
	}
	bk = 6
J:
	bl = bh
	bm = bk
	bn = bj
K:
	df = m.G1
	if df != 0 {
		goto L
	}
	bo = 4598323
M:
	v = bo
	w = bm
	x = bn
d:
	dg = m.G1
	if dg == 0 {
		goto N
	}
	Q = ax
	R = ay
O:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 3) != 0 {
		goto P
	}
	aE = Q
Q:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(k == 4) != 0 {
		goto R
	}
	br = o
S:
	dn = m.G1
	if dn == 0 {
		goto T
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
	c = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = bx
	e = bF
	S = by
	aF = bz
	aG = bA
	G = bB
	H = bC
	T = bD
	j = bE
	goto h
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = F
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = E
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 36
	m.StepsLeft = b
	return 0
i:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	k = bM
	goto j
k:
	bO = m.G0
	aH = bO - 16
	m.G0 = aH
	U = base.B2i32(d <= 0)
	g = aH
	goto l
m:
	if U == 0 {
		goto U
	}
	X = 0
	if d < X {
		L = d
		ar = e
		as = X
		at = G
		au = H
		av = T
		aw = j
		goto y
	}
	aK = 2
	af = X
	ag = aK
	ah = aK
	goto s
V:
	I = bQ
	Y = V
	goto n
U:
	V = 2
	bQ = *(*int32)(unsafe.Add(a, uint32(d<<(uint(V)%32)+e-4)))
	bR = m.G0
	aI = 16
	W = bR - aI
	m.G0 = W
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aJ
	bS = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	bT = Fn8587(m, bS)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + aI
	if bT != 0 {
		goto V
	}
	ai = d
	aj = V
	ak = j
	goto c
o:
	Z = 0
	bV = m.G1
	if bV == 2 {
		goto W
	}
	l = I
	aN = Z
X:
	b2 = m.G1
	if b2 == 2 {
		goto Y
	}
	aa = Z
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	J = aN
	aP = Z
ab:
	ca = m.G1
	if ca == 0 {
		goto ac
	}
	K = J
ad:
	cb = m.G1
	aQ = 0
	if base.B2i32(cb == aQ)|base.B2i32(aa == aQ) != 0 {
		goto ae
	}
	ab = l
af:
	ce = m.G1
	if ce == 0 {
		goto ag
	}
	r = ab
	aR = K
ah:
	cf = m.G1
	if cf == 0 {
		goto ai
	}
	ac = aR
aj:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(aa == 1) != 0 {
		goto ak
	}
	aT = r
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cu = m.G1
	if cu == 1 {
		y = d
		z = e
		A = I
		B = G
		C = H
		D = Y
		E = j
		F = 0
		goto a
	}
	ae = ad
	goto p
W:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	l = b0
	aN = b1
	goto X
e:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aW
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	ad = 0
	goto b
Y:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aa = b8
	goto Z
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	J = aO
	aP = aO & 32768
	goto ab
ac:
	if aP != 0 {
		r = l
		aR = J
		goto ah
	}
	K = int32(uint32(J)>>16) & 15
	goto ad
ae:
	m.StepsLeft = b - 1
	cc = Fn4745(m, l, K)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aU = l
		aV = K
		aW = 0
		goto e
	}
	ab = cc
	goto af
ag:
	ad = ab
	goto b
ai:
	cg = *(*int32)(unsafe.Add(a, uint32(r+28)))
	ac = cg
	goto aj
ak:
	m.StepsLeft = b - 1
	ci = Fn4745(m, r, ac)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cj = m.G1
	if cj == aS {
		aU = r
		aV = ac
		aW = aS
		goto e
	}
	aT = ci
	goto al
am:
	ad = aT
	goto b
q:
	aY = d - 1
	if aY != 0 {
		ai = aY
		aj = ae
		ak = j
		goto c
	}
	aZ = 0
	a0 = 2
	goto r
u:
	a2 = ak
	a3 = d
	goto v
w:
	if uint32(h) <= uint32(n) {
		goto an
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e+n<<2)))
	an = cA
	s = n + 1
ao:
	if uint32(h) <= uint32(s) {
		goto ap
	}
	a4 = s<<2 + e
	cB = *(*int32)(unsafe.Add(a, uint32(a4)))
	ao = a4
	ap = cB
	aq = s + 1
aq:
	cC = base.B2i32(aq == h)
	if aq == h {
		ax = cC
		ay = ao
		o = h
		t = ap
		u = an
		p = al
		q = am
		goto C
	}
	a5 = h
	a6 = ao
	a7 = ap
	a8 = an
	goto x
an:
	an = 2
	s = n
	goto ao
ap:
	ao = e
	ap = 2
	aq = s
	goto aq
z:
	m.StepsLeft = b - 1
	Fn8601(m, L, 0, 3)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cE = m.G1
	if cE == a9 {
		y = L
		z = ar
		A = as
		B = at
		C = au
		D = av
		E = aw
		F = a9
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	switch o {
	case 0:
	case 1:
		bh = t
		bi = u
		bj = q
		goto H
	case 2:
		bl = t
		bm = u
		bn = q
		goto K
	default:
		v = t
		w = u
		x = q
		goto d
	}
	N = 4598323
	O = 6
	goto E
F:
	ba = 0
	cI = m.G1
	if cI == 2 {
		goto ar
	}
	P = 16951158
	aA = 26
	bb = ba
as:
	cQ = m.G1
	if cQ == 2 {
		goto at
	}
	bc = ba
au:
	cX = m.G1
	if cX == 0 {
		goto av
	}
	aB = bb
aw:
	cZ = m.G1
	bd = 0
	if base.B2i32(cZ == bd)|base.B2i32(bc == bd) != 0 {
		goto ax
	}
	bf = P
ay:
	c2 = m.G1
	if c2 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dc = m.G1
	if dc == 1 {
		y = ax
		z = ay
		A = o
		B = N
		C = O
		D = p
		E = q
		F = 2
		goto a
	}
	aD = bg
	goto G
ar:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(az)))
	cO = *(*int32)(unsafe.Add(a, uint32(az)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(az)+8))
	P = cN
	aA = cO
	bb = cP
	goto as
aA:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = be
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = P
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	bg = 0
	goto f
at:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bc = cW
	goto au
av:
	cY = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = cY
	goto aw
ax:
	be = 0
	m.StepsLeft = b - 1
	c0 = Fn7552(m, aB, P, aA, be)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aA
	}
	bf = c0
	goto ay
az:
	bg = bf
	goto f
I:
	bk = bi
	goto J
L:
	bo = bl
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	bp = 2
	if p == bp {
		goto aB
	}
	bq = 3
aC:
	Q = bq
	R = g + 4
	goto O
aB:
	bq = bp
	goto aC
P:
	m.StepsLeft = b - 1
	di = Fn238(m, Q, R, g)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		y = Q
		z = R
		A = o
		B = v
		C = w
		D = p
		E = x
		F = 3
		goto a
	}
	aE = di
	goto Q
R:
	m.StepsLeft = b - 1
	dl = Fn385(m, S, aE, v)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		y = aE
		z = R
		A = o
		B = v
		C = w
		D = p
		E = x
		F = 4
		goto a
	}
	br = dl
	goto S
T:
	m.G0 = g + 16
	m.StepsLeft = b
	return br
}
func Fn368(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aE, aF, aG, aH, aI, p, aJ, aK, aL, aM, aN, c, X, z, Y int32
	var A, aO, aP, aQ, aR, aS, aT, aU, h, aV, aW, Z, aX, B, f, aY int32
	var aa, N, aZ, ab, C, a0, a1, a2, a3, a4, D, a5, a6, a7, d, ac int32
	var ad, a8, a9, ba, bb, bc, bd, be, ae, bf, bg, af, ag, E, ah, g int32
	var bh, bi, bj, O, ai, aj, u, ak, al, P, am, an, bk, ao, ap, Q int32
	var bl, aq, bm, bn, ar, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, F, bA, bB, bC, bD, bE, bF, e, bG, bH, as, bI, v, bJ, bK int32
	var w, bL, at, bM, bN, bO, bP, bQ, bR, bS, G, q, bT, bU, R, au int32
	var H, av, bV, bW, I, bX, aw, bY, bZ, J, b0, ax, b1, x, b2, b3 int32
	var b4, S, b5, K, b6, b7, b8, b9, L, ay, ca, az, aA, cb, i, j int32
	var k, l, n, cc, cd, ce, cf, cg, ch, r, ci, cj, ck int32
	var cl, s, cm, T, cn, aB, co, U, V, cp, aC, y, aD, W, o float64
	t = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	c = l0
	X = t
	z = t
	Y = t
	A = t
	s = float64(0)
h:
	aO = m.G1
	if aO == 2 {
		goto i
	}
	h = t
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	B = X
	f = Y
l:
	aY = m.G1
	if B != 0 {
		goto m
	}
	aa = 1
n:
	N = 0
	aZ = m.G1
	if base.B2i32(aZ == N)|base.B2i32(h == N) != 0 {
		goto o
	}
	ab = N
p:
	if ab != 0 {
		goto q
	}
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
	e = B
t:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	v = A
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	w = z
x:
	bL = m.G1
	if w != 0 {
		goto y
	}
	at = 1
z:
	if at != 0 {
		goto A
	}
	V = s
B:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	aC = V
D:
	y = aC
E:
	bR = m.G1
	if bR == 0 {
		goto F
	}
	G = w
	q = v
G:
	bT = m.G1
	if bT == 0 {
		goto H
	}
	I = G
I:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
	J = I
K:
	b0 = m.G1
	if b0 == 0 {
		goto L
	}
	ax = J
M:
	b1 = m.G1
	if base.B2i32(b1 == 0)&base.B2i32(uint32(e) < 2) != 0 {
		L = c
		goto b
	}
	x = ax
c:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(h == 5) != 0 {
		goto N
	}
	S = c
O:
	b5 = m.G1
	if b5 == 0 {
		goto P
	}
	K = S
	W = y
Q:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(h == 6) != 0 {
		goto R
	}
S:
	b8 = m.G1
	if b8 == 0 {
		goto T
	}
	L = K
b:
	ay = 1
	ca = m.G1
	if ca != 0 {
		goto U
	}
	az = q<<(uint(ay)%32) | ay
V:
	aA = az
W:
	cb = m.G1
	if cb == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cl = *(*float64)(unsafe.Add(a, uint32(p)+20))
	c = aJ
	X = aK
	z = aL
	Y = aM
	A = aN
	s = cl
	goto h
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = n
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l
	*(*float64)(unsafe.Add(a, uint32(r)+20)) = o
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 28
	m.StepsLeft = b
	return 0
i:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	h = aU
	goto j
k:
	aW = m.G0
	Z = aW - 16
	m.G0 = Z
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = base.B2i32(aX&128 == 0)
	f = Z
	goto l
m:
	aa = aY
	goto n
o:
	ab = aa
	goto p
q:
	C = 0
	a0 = m.G1
	if a0 == 2 {
		goto Y
	}
	d = c
	ac = C
	ad = C
	T = float64(0)
Z:
	a8 = m.G1
	if a8 == 2 {
		goto aa
	}
	ae = C
ab:
	bf = m.G1
	if bf == 0 {
		goto ac
	}
	E = ac
	ah = C
	g = ad
ad:
	bh = m.G1
	if bh == 0 {
		goto ae
	}
	Q = E
af:
	bl = m.G1
	aq = 0
	if base.B2i32(bl == aq)|base.B2i32(ae == aq) != 0 {
		goto ag
	}
	aB = T
ah:
	bn = m.G1
	if bn == 0 {
		goto ai
	}
d:
	bt = m.G1
	if bt == 0 {
		goto aj
	}
e:
	bD = m.G1
	if bD == 1 {
		i = c
		j = B
		k = z
		l = A
		o = s
		n = 0
		goto a
	}
	goto r
Y:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cm = *(*float64)(unsafe.Add(a, uint32(D)+12))
	d = a5
	ac = a6
	ad = a7
	T = cm
	goto Z
ak:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(F)+12)) = T
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	goto e
aa:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ae = be
	goto ab
ac:
	bg = m.G0
	af = bg - 16
	m.G0 = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	E = ag
	ah = ag & 4
	g = af
	goto ad
ae:
	if ah != 0 {
		goto d
	}
	if E&2 != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E | 2
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = 63
	aj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	u = O&ai - aj + int32(uint32(O)>>12)&31*3600 + int32(uint32(O)>>6)&ai*60
	ak = 86400
	if 86399 < uint32(u) {
		goto am
	}
	al = u
an:
	if u < 0 {
		goto ao
	}
	P = al
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	am = P
	an = aj
aq:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = am + an
	if ao < 0 {
		goto ar
	}
	ap = base.B2i32(86399 < uint32(ao))
as:
	Q = bk + ap
	goto af
al:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	am = bj
	an = bi
	goto aq
am:
	al = u - ak
	goto an
ao:
	P = u + ak
	goto ap
ar:
	ap = -1
	goto as
ag:
	m.StepsLeft = b - 1
	cn = Fn366(m, d)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto ak
	}
	aB = cn
	goto ah
ai:
	ar = 4
	m.StepsLeft = b - 1
	Fn367(m, Q, aB, g+12, g+8, g+ar)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bp | ar
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	br = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bq&131071 | br<<22 | bs<<17
	goto d
aj:
	m.G0 = g + 16
	goto e
s:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = bF
	goto t
u:
	m.StepsLeft = b - 1
	bH = Fn362(m, c)
	a = m.M
	b = m.StepsLeft
	as = 1
	bI = m.G1
	if bI == as {
		i = c
		j = e
		k = z
		l = A
		o = s
		n = as
		goto a
	}
	v = bH
	goto v
w:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	w = bK & 128
	goto x
y:
	at = bL
	goto z
A:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 2) != 0 {
		goto at
	}
	U = s
au:
	bO = m.G1
	if bO == 0 {
		y = U
		goto E
	}
	V = U
	goto B
at:
	m.StepsLeft = b - 1
	co = Fn366(m, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		i = c
		j = e
		k = w
		l = v
		o = s
		n = 2
		goto a
	}
	U = co
	goto au
C:
	m.StepsLeft = b - 1
	cp = Fn366(m, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		i = c
		j = e
		k = w
		l = v
		o = V
		n = 3
		goto a
	}
	aC = cp
	goto D
F:
	m.StepsLeft = b - 1
	Fn369(m, v, y, f+12, f+8, f+4)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = base.B2i32(e == 0)
	q = bS
	goto G
H:
	if G != 0 {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	H = G
	av = bU & 31
av:
	switch av - 10 {
	case 0:
		x = H
		goto c
	default:
	case 5:
		goto aw
	case 11:
		ax = H
		goto M
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	I = bW
	goto I
aw:
	bV = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bV == 1 {
		L = c
		goto b
	}
	x = H
	goto c
f:
	R = base.I32_rotl(e, int32(31))
	if int32(1)<<(uint(R)%32)&43 != 0 {
		goto ay
	}
	au = 0
az:
	if au != 0 {
		goto ax
	}
	H = R
	av = e&1 | 20
	goto av
ay:
	au = base.B2i32(uint32(R) <= 5)
	goto az
J:
	aw = 1
	m.StepsLeft = b - 1
	bY = Fn8625(m, e, I, aw, f)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == aw {
		i = c
		j = e
		k = I
		l = q
		o = y
		n = 4
		goto a
	}
	J = bY
	goto K
L:
	if J == 0 {
		x = J
		goto c
	}
	L = c
	goto b
N:
	m.StepsLeft = b - 1
	b3 = Fn370(m, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = c
		j = e
		k = x
		l = q
		o = y
		n = 5
		goto a
	}
	S = b3
	goto O
P:
	if S != 0 {
		goto aA
	}
	aD = float64(-1)
aB:
	K = f + 12
	W = aD
	goto Q
aA:
	aD = float64(1)
	goto aB
R:
	m.StepsLeft = b - 1
	Fn399(m, e, q, W, K)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		i = K
		j = e
		k = x
		l = q
		o = W
		n = 6
		goto a
	}
	goto S
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = b9
	goto W
U:
	az = L
	goto V
X:
	m.G0 = f + 16
	m.StepsLeft = b
	return aA
}
func Fn567(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, a9, ba, bb, bc, bd, s, be, bf, bg, bh, bi, q, k, Y, Z int32
	var aa, bj, bk, bl, bm, bn, bo, bp, c, bq, br, ab, bs, A, d, r int32
	var bt, ac, bu, bv, S, bw, bx, t, ad, by, ae, bz, bA, bB, bC, bD int32
	var bE, bF, e, bG, bH, bI, bJ, bK, bL, bM, af, bN, ag, bO, bP, ah int32
	var ai, bQ, aj, bR, bS, ak, B, bT, bU, bV, bW, bX, bY, al, bZ, b0 int32
	var b1, b2, b3, am, an, b4, C, b5, b6, n, b7, ao, b8, b9, D, ca int32
	var cb, ap, cc, cd, ce, cf, cg, ch, ci, f, cj, ck, cl, cm, cn, co int32
	var cp, aq, cq, ar, cr, cs, as, at, ct, au, cu, cv, av, E, cw, cx int32
	var cy, cz, cA, cB, aw, cC, cD, cE, cF, cG, ax, cH, F, cI, cJ, u int32
	var cK, ay, cL, cM, G, cN, H, v, az, cO, cP, w, cQ, aA, cR, cS int32
	var I, cT, cU, aB, cV, cW, cX, cY, cZ, c0, c1, l, c2, c3, c4, c5 int32
	var c6, c7, c8, aC, c9, aD, da, db, dc, aE, dd, de, aF, aG, df, dg int32
	var dh, di, dj, dk, aH, dl, dm, dn, do, dp, aI, dq, x, dr, ds, aJ int32
	var aK, J, K, dt, L, du, T, dv, dw, dx, dy, dz, aL, dA, dB, N int32
	var aM, dC, dD, dE, dF, dG, dH, dI, aN, dJ, aO, o, aP, dK, dL, dM int32
	var aQ, dN, dO, U, dP, aR, dQ, dR, dS, dT, dU, dV, dW, aS, dX, dY int32
	var dZ, aT, d0, aU, d1, O, d2, V, d3, d4, d5, d6, d7, aV, d8, d9 int32
	var P, aW, ea, eb, ec, ed, ee, ef, eg, aX, eh, aY, p, aZ, ei, ej int32
	var ek, a0, el, em, W, en, a1, eo, ep, eq, er, es, et, eu, a2, ev int32
	var ew, ex, a3, ey, a4, ez, a5, eA, a6, eB, Q, X, eC, eD, eE, a7 int32
	var eF, a8, R, eG, g, h, i, j, eH, eI, eJ, eK, eL, eM, y, eN int32
	var eO, eP int32
	z = 0
	a9 = m.G1
	if a9 == 2 {
		goto m
	}
	q = l0
	k = l1
	Y = z
	Z = z
	aa = z
n:
	bj = m.G1
	if bj == 2 {
		goto o
	}
	c = z
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	A = Y
	d = Z
	r = aa
r:
	bt = m.G1
	ac = 0
	if base.B2i32(bt == ac)|base.B2i32(c == ac) != 0 {
		goto s
	}
	S = A
t:
	bw = m.G1
	bx = m.G1
	if bx != 0 {
		goto u
	}
	t = base.B2i32(S != 6)
v:
	if t != 0 {
		goto w
	}
	ad = 1
x:
	if ad != 0 {
		goto y
	}
	H = q
	v = k
	az = t
z:
	cO = m.G1
	if cO == 0 {
		goto A
	}
	w = az
B:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(c == 5) != 0 {
		goto C
	}
	I = H
D:
	cT = m.G1
	if cT == 0 {
		goto E
	}
F:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(c == 6) != 0 {
		goto G
	}
	x = v
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	aJ = I
J:
	aK = aJ
	J = x
	K = w
K:
	dt = m.G1
	if dt != 0 {
		goto L
	}
	L = d + 12
M:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(c == 7) != 0 {
		goto N
	}
	aU = L
O:
	d1 = m.G1
	if d1 != 0 {
		goto P
	}
	O = d + 8
Q:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(c == 8) != 0 {
		goto R
	}
	a4 = O
S:
	ez = m.G1
	if ez == 0 {
		goto T
	}
	Q = a4
	X = J
U:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(c == 9) != 0 {
		goto V
	}
	a7 = Q
W:
	eF = m.G1
	if eF == 0 {
		goto X
	}
	a8 = r
Y:
	R = a8
b:
	eG = m.G1
	if eG == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	q = be
	k = bi
	Y = bf
	Z = bg
	aa = bh
	goto n
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = j
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = r
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 20
	m.StepsLeft = b
	return 0
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	c = bp
	goto p
q:
	br = m.G0
	ab = br - 16
	m.G0 = ab
	bs = *(*int32)(unsafe.Add(a, _consts[4]))
	A = bs
	d = ab
	r = 0
	goto r
s:
	m.StepsLeft = b - 1
	bu = Fn6075(m, k, A)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		g = q
		h = k
		i = A
		j = 0
		goto a
	}
	S = bu
	goto t
u:
	t = S
	goto v
w:
	ad = bw
	goto x
y:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(c == 1) != 0 {
		goto aa
	}
	C = q
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	n = t
ad:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(c == 2) != 0 {
		goto ae
	}
	D = C
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
ah:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(c == 3) != 0 {
		goto ai
	}
	F = D
aj:
	cI = m.G1
	if cI == 0 {
		goto ak
	}
	u = k
al:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(c == 4) != 0 {
		goto am
	}
	G = F
an:
	cN = m.G1
	if cN == 0 {
		goto ao
	}
	H = G
	v = u
	az = n
	goto z
aa:
	ae = 0
	bz = m.G1
	if bz == 2 {
		goto ap
	}
	e = q
aq:
	bG = m.G1
	if bG == 2 {
		goto ar
	}
	af = ae
as:
	bN = m.G1
	if bN != 0 {
		goto at
	}
	ag = base.B2i32(e == 0)
au:
	bO = m.G1
	if bO == 0 {
		goto av
	}
aw:
	bQ = m.G1
	aj = 0
	if base.B2i32(bQ == aj)|base.B2i32(af == aj) != 0 {
		goto ax
	}
	ak = e
ay:
	B = ak
c:
	bT = m.G1
	if bT == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = 1
	b4 = m.G1
	if b4 == an {
		g = q
		h = k
		i = t
		j = an
		goto a
	}
	C = am
	goto ab
ap:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	e = bF
	goto aq
aA:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + al
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = e
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + al
	am = 0
	goto e
ar:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	af = bM
	goto as
at:
	ag = ae
	goto au
av:
	if ag != 0 {
		B = e
		goto c
	}
	if e&3 != 0 {
		B = e
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = bP & 31
	if int32(1)<<(uint(ah)%32)&1098768 != 0 {
		goto aB
	}
	ai = 0
aC:
	if ai != 0 {
		B = e
		goto c
	}
	goto aw
aB:
	ai = base.B2i32(uint32(ah) <= 20)
	goto aC
ax:
	m.StepsLeft = b - 1
	bR = Fn6064(m, e, 2)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto aA
	}
	ak = bR
	goto ay
az:
	am = B
	goto e
ac:
	b6 = *(*int32)(unsafe.Add(a, _consts[5]))
	n = b6
	goto ad
ae:
	ao = 0
	m.StepsLeft = b - 1
	b8 = Fn8625(m, C, n, ao, ao)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		g = C
		h = k
		i = n
		j = 2
		goto a
	}
	D = b8
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	goto ah
ai:
	ap = 0
	cc = m.G1
	if cc == 2 {
		goto aD
	}
	f = k
aE:
	cj = m.G1
	if cj == 2 {
		goto aF
	}
	aq = ap
aG:
	cq = m.G1
	if cq != 0 {
		goto aH
	}
	ar = base.B2i32(f == 0)
aI:
	cr = m.G1
	if cr == 0 {
		goto aJ
	}
aK:
	ct = m.G1
	au = 0
	if base.B2i32(ct == au)|base.B2i32(aq == au) != 0 {
		goto aL
	}
	av = f
aM:
	E = av
d:
	cw = m.G1
	if cw == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cH = m.G1
	if cH == 1 {
		g = D
		h = k
		i = n
		j = 3
		goto a
	}
	F = ax
	goto aj
aD:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	f = ci
	goto aE
aO:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + aw
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = f
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aw
	ax = 0
	goto f
aF:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aq = cp
	goto aG
aH:
	ar = ap
	goto aI
aJ:
	if ar != 0 {
		E = f
		goto d
	}
	if f&3 != 0 {
		E = f
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	as = cs & 31
	if int32(1)<<(uint(as)%32)&1098768 != 0 {
		goto aP
	}
	at = 0
aQ:
	if at != 0 {
		E = f
		goto d
	}
	goto aK
aP:
	at = base.B2i32(uint32(as) <= 20)
	goto aQ
aL:
	m.StepsLeft = b - 1
	cu = Fn6064(m, f, 2)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto aO
	}
	av = cu
	goto aM
aN:
	ax = E
	goto f
ak:
	cJ = *(*int32)(unsafe.Add(a, _consts[5]))
	u = cJ
	goto al
am:
	ay = 0
	m.StepsLeft = b - 1
	cL = Fn8625(m, F, u, ay, ay)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		g = F
		h = u
		i = n
		j = 4
		goto a
	}
	G = cL
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	aK = G
	J = u
	K = n
	goto K
A:
	cP = *(*int32)(unsafe.Add(a, _consts[6]))
	w = cP
	goto B
C:
	aA = 0
	m.StepsLeft = b - 1
	cR = Fn8625(m, H, w, aA, aA)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		g = H
		h = v
		i = w
		j = 5
		goto a
	}
	I = cR
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	goto F
G:
	aB = 0
	cV = m.G1
	if cV == 2 {
		goto aR
	}
	l = v
aS:
	c2 = m.G1
	if c2 == 2 {
		goto aT
	}
	aC = aB
aU:
	c9 = m.G1
	if c9 != 0 {
		goto aV
	}
	aD = base.B2i32(l == 0)
aW:
	da = m.G1
	if da == 0 {
		goto aX
	}
aY:
	dc = m.G1
	aE = 0
	if base.B2i32(dc == aE)|base.B2i32(aC == aE) != 0 {
		goto aZ
	}
	aF = l
a0:
	aG = aF
a1:
	df = m.G1
	if df == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dq = m.G1
	if dq == 1 {
		g = I
		h = v
		i = w
		j = 6
		goto a
	}
	x = aI
	goto H
aR:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	l = c1
	goto aS
a3:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + aH
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = l
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + aH
	aI = 0
	goto g
aT:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aC = c8
	goto aU
aV:
	aD = aB
	goto aW
aX:
	if aD != 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if db&31 == 5 {
		aG = l
		goto a1
	}
h:
	goto aY
aZ:
	m.StepsLeft = b - 1
	dd = Fn6096(m, l, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto a3
	}
	aF = dd
	goto a0
a2:
	aI = aG
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	ds = base.B2i32(x == 2)
	if x == 2 {
		R = r
		goto b
	}
	aJ = ds
	goto J
L:
	L = aK
	goto M
N:
	T = 0
	dv = m.G1
	if dv == 2 {
		goto a4
	}
	N = L
	aM = T
a5:
	dC = m.G1
	if dC == 2 {
		goto a6
	}
	aN = T
a7:
	dJ = m.G1
	if dJ == 0 {
		goto a8
	}
	o = aM
	aP = T
a9:
	dK = m.G1
	if dK == 0 {
		goto ba
	}
bb:
	dM = m.G1
	aQ = 0
	if base.B2i32(dM == aQ)|base.B2i32(aN == aQ) != 0 {
		goto bc
	}
	U = o
bd:
	dP = m.G1
	if dP == 0 {
		goto be
	}
bf:
	aR = U
bg:
	dQ = m.G1
	if dQ == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d0 = m.G1
	if d0 == 1 {
		g = L
		h = J
		i = K
		j = 7
		goto a
	}
	aU = aT
	goto O
a4:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 8
	dz = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(aL)))
	dB = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	N = dA
	aM = dB
	goto a5
bi:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = N
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = o
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	aT = 0
	goto i
a6:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aN = dI
	goto a7
a8:
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	o = aO
	aP = base.B2i32(aO == 0)
	goto a9
ba:
	if aP != 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	dL = *(*int32)(unsafe.Add(a, uint32(o)))
	if dL&31 == 5 {
		aR = o
		goto bg
	}
j:
	goto bb
bc:
	m.StepsLeft = b - 1
	dN = Fn6094(m, o, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto bi
	}
	U = dN
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(N))) = U
	goto bf
bh:
	aT = aR
	goto i
P:
	O = aU
	goto Q
R:
	V = 0
	d3 = m.G1
	if d3 == 2 {
		goto bj
	}
	P = O
	aW = V
bk:
	ea = m.G1
	if ea == 2 {
		goto bl
	}
	aX = V
bm:
	eh = m.G1
	if eh == 0 {
		goto bn
	}
	p = aW
	aZ = V
bo:
	ei = m.G1
	if ei == 0 {
		goto bp
	}
bq:
	ek = m.G1
	a0 = 0
	if base.B2i32(ek == a0)|base.B2i32(aX == a0) != 0 {
		goto br
	}
	W = p
bs:
	en = m.G1
	if en == 0 {
		goto bt
	}
bu:
	a1 = W
bv:
	eo = m.G1
	if eo == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ey = m.G1
	if ey == 1 {
		g = O
		h = J
		i = K
		j = 8
		goto a
	}
	a4 = a3
	goto S
bj:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	P = d8
	aW = d9
	goto bk
bx:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = P
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = p
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	a3 = 0
	goto k
bl:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aX = eg
	goto bm
bn:
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	p = aY
	aZ = base.B2i32(aY == 0)
	goto bo
bp:
	if aZ != 0 {
		goto l
	}
	if p&3 != 0 {
		goto l
	}
	ej = *(*int32)(unsafe.Add(a, uint32(p)))
	if ej&31 == 5 {
		a1 = p
		goto bv
	}
l:
	goto bq
br:
	m.StepsLeft = b - 1
	el = Fn6094(m, p, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto bx
	}
	W = el
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(P))) = W
	goto bu
bw:
	a3 = a1
	goto k
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if eA != eB {
		R = r
		goto b
	}
	Q = a6
	X = a5
	goto U
V:
	m.StepsLeft = b - 1
	eD = Fn7640(m, X, Q)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		g = Q
		h = X
		i = K
		j = 9
		goto a
	}
	a7 = eD
	goto W
X:
	if a7 != 0 {
		R = r
		goto b
	}
	a8 = 6
	goto Y
Z:
	m.G0 = d + 16
	m.StepsLeft = b
	return R
}
func Fn598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, b, j, f, B int32
	var v, aq, ar, as, at, au, av, aw, w, ax, ay, k, az, aA, C, l int32
	var n, aB, D, aC, E, aD, aE, x, aF, aG, F, o, aH, G, H, aI int32
	var aJ, I, J, K, L, N, aK, y, aL, p, d, O, P, aM, aN, aO int32
	var q, aP, Q, aQ, aR, R, aS, S, aT, aU, g, h, T, aV, U, V int32
	var aW, W, aX, X, z, aY, Y, aZ, Z, a0, r, s, A, t, aa, a1 int32
	var a2, a3, ab, ac, ad, ae, af, a4, a5, a6, a7, a8, a9, i, ba, bb int32
	var bc int32
	u = 0
	ag = m.G1
	if ag == 2 {
		goto e
	}
	b = l0
	j = l1
	f = l2
	B = u
	v = u
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	w = u
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	k = B
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	l = k
	n = v
l:
	aB = m.G1
	if n != 0 {
		goto m
	}
	D = 1
n:
	if D != 0 {
		goto o
	}
	o = l
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	J = o
	K = n
r:
	L = J
	N = K
s:
	aK = m.G1
	if aK != 0 {
		goto t
	}
	y = base.B2i32(f == 0)
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
	p = N
w:
	d = j
	O = f
	P = y
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = m.G1
	if aM == 0 {
		goto y
	}
	q = O
z:
	aP = m.G1
	if q != 0 {
		goto A
	}
	Q = 1
B:
	if Q == 0 {
		goto b
	}
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(w == 1) != 0 {
		goto C
	}
	S = q
D:
	aT = m.G1
	if aT == 0 {
		goto E
	}
b:
	aU = m.G1
	if aU == 0 {
		goto F
	}
c:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = al
	j = ap
	f = am
	B = an
	v = ao
	goto f
d:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = af
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
	m.StepsLeft = c
	return 0
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	w = aw
	goto h
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+172))
	k = ay
	goto j
k:
	if k != 0 {
		L = k
		N = v
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = C
	n = base.B2i32(uint32(C+5) < uint32(aA))
	goto l
m:
	D = aB
	goto n
o:
	aC = m.G1
	E = 0
	if base.B2i32(aC == E)|base.B2i32(w == E) != 0 {
		goto H
	}
	x = l
I:
	aF = m.G1
	if aF != 0 {
		goto J
	}
	if x == 0 {
		goto K
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	F = aG
L:
	o = F
	goto p
H:
	m.StepsLeft = c - 1
	aD = Fn1228(m, b)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		ab = j
		ac = f
		ad = l
		ae = n
		af = 0
		goto d
	}
	x = aD
	goto I
J:
	F = x
	goto L
K:
	m.StepsLeft = c
	return 0
q:
	G = 1
	H = o + G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	aI = 32
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	I = aJ + G
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	J = I
	K = H
	goto r
t:
	y = L
	goto u
v:
	if y != 0 {
		goto c
	}
	p = j + f
	goto w
y:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = base.B2i32(uint32(aO+5) < uint32(aN))
	goto z
A:
	Q = aP
	goto B
C:
	m.StepsLeft = c - 1
	aR = Fn1228(m, b)
	a = m.M
	c = m.StepsLeft
	R = 1
	aS = m.G1
	if aS == R {
		ab = d
		ac = q
		ad = P
		ae = p
		af = R
		goto d
	}
	S = aR
	goto D
E:
	if S != 0 {
		goto b
	}
	m.StepsLeft = c
	return 0
F:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h = base.I32_extend8_s(g)
	if 0 <= h {
		r = h
		s = d + 1
		goto a
	}
	if g&224 == 192 {
		goto M
	}
	if g&240 == 224 {
		goto N
	}
	if g&248 != 240 {
		t = d
		aa = g
		goto O
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + z
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(h)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + z
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + z
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	r = a0
	s = d + 4
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 1
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(r)
	t = s
	aa = A
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a1 + 1
	a2 = base.B2i32(t != p)
	if t != p {
		d = t
		O = a2
		P = aa
		goto x
	}
	goto c
M:
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 1
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(h)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	r = aV
	s = d + 2
	goto a
N:
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + V
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(h)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + V
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	r = aX
	s = d + 3
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 0
	m.StepsLeft = c
	return 1
}
func Fn665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, br, bs, bt, bu, bv, f, bw, bx, by, bz, bA, bB, bC, bD, K int32
	var B, aA, aB, L, N, ai, O, bE, bF, bG, bH, bI, bJ, bK, d, bL int32
	var bM, aC, e, P, bN, aD, aE, bO, bP, bQ, bR, bS, aF, bT, bU, g int32
	var x, bV, bW, bX, bY, bZ, b0, b1, C, b2, aj, b3, aG, b4, D, b5 int32
	var aH, aI, aJ, ak, b6, Q, al, b7, aK, aL, b8, b9, am, an, ca, cb int32
	var aM, cc, ao, cd, h, ap, ce, cf, aq, cg, aN, ar, aO, aP, ch, ci int32
	var cj, R, as, ck, aQ, cl, cm, S, T, U, cn, co, cp, cq, cr, cs int32
	var aR, ct, cu, cv, at, cw, c, cx, V, cy, aS, cz, cA, aT, aU, u int32
	var i, y, aV, W, X, cB, cC, E, cD, aW, cE, cF, cG, F, cH, aX int32
	var v, Y, aY, cI, cJ, aZ, cK, cL, cM, cN, cO, a0, cP, cQ, Z, a1 int32
	var cR, cS, cT, cU, cV, cW, cX, a2, cY, cZ, aa, c0, a3, au, c1, c2 int32
	var z, c3, a4, c4, a5, c5, c6, c7, c8, c9, da, a6, db, dc, dd, a7 int32
	var de, a8, ab, df, av, dg, dh, di, j, a9, G, H, dj, ba, ac, bb int32
	var aw, bc, ad, dk, dl, I, dm, bd, dn, be, do, dp, ax, dq, J, dr int32
	var ds, bf, ae, af, dt, du, bg, dv, dw, dx, dy, dz, bh, dA, dB, ag int32
	var bi, dC, dD, dE, dF, dG, dH, dI, bj, dJ, dK, ah, dL, bk, ay, dM int32
	var dN, A, dO, bl, dP, bm, dQ, dR, dS, dT, dU, dV, bn, dW, dX, dY int32
	var bo, dZ, bp, bq, az, d0, d1, d2, d3, k, l, n, o, p, q, r int32
	var s, d4, d5, d6, d7, d8, d9, t, ea, eb, ec int32
	_, _ = dh, d1
	w = 0
	br = m.G1
	if br == 2 {
		goto h
	}
	K = l0
	B = l1
	aA = l2
	aB = w
	L = w
	N = w
	ai = w
	O = w
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	d = w
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	e = aA
	P = aB
m:
	bN = m.G1
	aD = 0
	if base.B2i32(bN == aD)|base.B2i32(d == aD) != 0 {
		goto n
	}
	c = ai
o:
	cx = m.G1
	if cx == 0 {
		goto p
	}
	V = K
q:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
s:
	cA = m.G1
	if cA == 0 {
		goto t
	}
	aT = V
	aU = B
u:
	u = aT
	i = aU
	y = P
	aV = L
	W = N
	X = O
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = m.G1
	if cB == 0 {
		goto w
	}
	E = aV
x:
	cD = m.G1
	if E != 0 {
		goto y
	}
	aW = 1
z:
	if aW != 0 {
		goto A
	}
	j = y
	a9 = E
	G = W
	H = X
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	aw = u
	bc = i
	ad = a9
D:
	dk = m.G1
	if dk == 0 {
		goto E
	}
	I = bc
F:
	dm = m.G1
	if I != 0 {
		goto G
	}
	bd = 1
H:
	if bd != 0 {
		goto I
	}
	J = I
J:
	dr = m.G1
	if dr == 0 {
		goto K
	}
	ae = aw
	af = J
L:
	dt = m.G1
	if dt|ae != 0 {
		goto M
	}
	bq = 1
	az = j<<(uint(bq)%32) | bq
N:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(d == 7) != 0 {
		goto O
	}
P:
	d3 = m.G1
	if d3 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 32
	bv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = bw
	B = bD
	aA = bx
	aB = by
	L = bz
	N = bA
	ai = bB
	O = bC
	goto i
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = s
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = r
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 32
	m.StepsLeft = b
	return 0
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	d = bK
	goto k
l:
	bM = m.G0
	aC = bM - 144
	m.G0 = aC
	e = aC
	P = 0
	goto m
n:
	aE = 0
	bO = m.G1
	if bO == 2 {
		goto R
	}
	g = K
	x = B
S:
	bV = m.G1
	if bV == 2 {
		goto T
	}
	C = aE
U:
	b2 = m.G1
	if b2 != 0 {
		goto V
	}
	aj = base.B2i32(g < 0)
W:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	aG = aj
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	Q = g
	al = x
aa:
	b7 = m.G1
	aK = 0
	if base.B2i32(b7 == aK)|base.B2i32(C == aK) != 0 {
		goto ab
	}
ac:
	b9 = m.G1
	if b9 == 0 {
		goto ad
	}
	am = Q
	an = al
ae:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(C == 1) != 0 {
		goto af
	}
	ao = am
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
	h = ao
	ap = an
ai:
	ce = m.G1
	cf = m.G1
	if cf != 0 {
		goto aj
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if aq&32768 == 0 {
		goto ak
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aN = cg
al:
	ar = aq
	aO = base.B2i32(aN == 0)
am:
	if aO != 0 {
		goto an
	}
	aP = 1
ao:
	if aP != 0 {
		goto ap
	}
aq:
	cj = m.G1
	if cj == 0 {
		goto ar
	}
	R = h
	as = ar
d:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(C == 3) != 0 {
		goto as
	}
at:
	cm = m.G1
	if cm == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cw = m.G1
	if cw == 1 {
		k = K
		l = B
		n = P
		o = L
		p = N
		q = ai
		r = O
		s = 0
		goto a
	}
	c = at
	goto o
R:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 8
	bS = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	g = bT
	x = bU
	goto S
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = U
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = S
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = T
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	at = 0
	goto c
T:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	C = b1
	goto U
V:
	aj = aE
	goto W
X:
	if aj != 0 {
		R = g
		as = x
		goto d
	}
	aG = base.B2i32(g == 0)
	goto Y
Z:
	if aG != 0 {
		am = g
		an = x
		goto ae
	}
	if g != 1 {
		R = g
		as = x
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	b5 = base.B2i32(D == 0)
	if D == 0 {
		ak = b5
		goto e
	}
	aH = D & 3
	if aH != 0 {
		ak = aH
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	aJ = base.B2i32(aI&31 == 8)
	if aI&31 == 8 {
		h = D
		ap = aJ
		goto ai
	}
	ak = aJ
e:
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = b6
	al = ak
	goto aa
ab:
	aL = 0
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16845570, aL)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		S = Q
		T = al
		U = aL
		goto b
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	cb = Fn4742(m)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cc = m.G1
	if cc == aM {
		S = am
		T = an
		U = aM
		goto b
	}
	ao = cb
	goto ag
ah:
	at = ao
	goto c
aj:
	ar = ap
	aO = ap
	goto am
ak:
	aN = int32(uint32(aq)>>16) & 15
	goto al
an:
	aP = ce
	goto ao
ap:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(C == 2) != 0 {
		goto av
	}
aw:
	goto aq
av:
	m.StepsLeft = b - 1
	Fn4734(m, h, 503, h)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		S = h
		T = ar
		U = 2
		goto b
	}
	goto aw
ar:
	at = h
	goto c
as:
	aQ = 1
	m.StepsLeft = b - 1
	Fn8601(m, R, 0, aQ)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == aQ {
		S = R
		T = as
		U = 3
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.MemoryFill(m, e, int32(0), int32(128))
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = 496
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = e
	V = e + 136
	goto q
r:
	m.StepsLeft = b - 1
	Fn4557(m, 495, V)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cz = m.G1
	if cz == aS {
		k = V
		l = B
		n = P
		o = L
		p = N
		q = c
		r = O
		s = aS
		goto a
	}
	goto s
t:
	aT = 0
	aU = e
	goto u
w:
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	E = base.B2i32(cC == 0)
	goto x
y:
	aW = cD
	goto z
A:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 2) != 0 {
		goto ax
	}
	F = X
ay:
	cH = m.G1
	if cH == 0 {
		goto az
	}
	v = E
	Y = W
aA:
	aY = 1
	cI = m.G1
	if cI|Y == 0 {
		ab = v<<(uint(aY)%32) | aY
		goto aB
	}
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 3) != 0 {
		goto aC
	}
	a8 = Y
aD:
	ab = a8
aB:
	df = m.G1
	if df != 0 {
		goto aE
	}
	av = y + v
aF:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 4) != 0 {
		goto aG
	}
aH:
	j = av
	a9 = v
	G = ab
	H = F
	goto B
ax:
	m.StepsLeft = b - 1
	cF = Fn680(m, u)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		k = u
		l = i
		n = y
		o = E
		p = W
		q = c
		r = X
		s = 2
		goto a
	}
	F = cF
	goto ay
az:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	v = aX
	Y = base.B2i32(1073741823 < uint32(aX))
	goto aA
aC:
	aZ = 0
	cK = m.G1
	if cK == 2 {
		goto aI
	}
	Z = v
	a1 = aZ
aJ:
	cR = m.G1
	if cR == 2 {
		goto aK
	}
	a2 = aZ
aL:
	cY = m.G1
	if cY == 0 {
		goto aM
	}
	aa = a1
aN:
	c0 = m.G1
	a3 = 0
	if base.B2i32(c0 == a3)|base.B2i32(a2 == a3) != 0 {
		goto aO
	}
	z = aa
aP:
	c3 = m.G1
	if c3 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	de = m.G1
	if de == 1 {
		k = u
		l = i
		n = y
		o = v
		p = Y
		q = c
		r = F
		s = 3
		goto a
	}
	a8 = a7
	goto aD
aI:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(a0)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Z = cP
	a1 = cQ
	goto aJ
aR:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Z
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aa
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	a7 = 0
	goto f
aK:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	a2 = cX
	goto aL
aM:
	cZ = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = cZ
	goto aN
aO:
	au = 1
	m.StepsLeft = b - 1
	c1 = Fn3252(m, aa, au, au)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == au {
		goto aR
	}
	z = c1
	goto aP
aQ:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a4&16384 != 0 {
		goto aS
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = Z
	a5 = 1
aT:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = a5
	a7 = z
	goto f
aS:
	*(*int32)(unsafe.Add(a, uint32(z))) = a4&-16744449 | 32768
	a5 = Z
	goto aT
aE:
	av = y
	goto aF
aG:
	m.StepsLeft = b - 1
	dh = Fn4775(m, c, F, ab)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		k = u
		l = i
		n = av
		o = v
		p = ab
		q = c
		r = F
		s = 4
		goto a
	}
	goto aH
C:
	ba = i + 4
	ac = u + 1
	bb = base.B2i32(ac != 32)
	if ac != 32 {
		u = ac
		i = ba
		y = j
		aV = bb
		W = G
		X = H
		goto v
	}
	aw = ac
	bc = ba
	ad = bb
	goto D
E:
	dl = *(*int32)(unsafe.Add(a, _consts[8]))
	I = dl
	goto F
G:
	bd = dm
	goto H
I:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 5) != 0 {
		goto aU
	}
	ax = I
aV:
	dq = m.G1
	if dq == 0 {
		goto aW
	}
aX:
	J = ax
	goto J
aU:
	be = 5
	m.StepsLeft = b - 1
	do = Fn7939(m, 16926610, be)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		k = aw
		l = I
		n = j
		o = ad
		p = G
		q = c
		r = H
		s = be
		goto a
	}
	ax = do
	goto aV
aW:
	*(*int32)(unsafe.Add(a, _consts[8])) = ax
	goto aX
K:
	if J&1 != 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	ds = Fn7945(m, J)
	a = m.M
	b = m.StepsLeft
	bf = ds
aZ:
	ae = base.B2i32(1073741823 < uint32(j))
	af = bf
	goto L
aY:
	bf = J<<8 | 14
	goto aZ
M:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 6) != 0 {
		goto a0
	}
	bp = ae
a1:
	az = bp
	goto N
a0:
	bg = 0
	dv = m.G1
	if dv == 2 {
		goto a2
	}
	ag = j
	bi = bg
a3:
	dC = m.G1
	if dC == 2 {
		goto a4
	}
	bj = bg
a5:
	dJ = m.G1
	if dJ == 0 {
		goto a6
	}
	ah = bi
a7:
	dL = m.G1
	bk = 0
	if base.B2i32(dL == bk)|base.B2i32(bj == bk) != 0 {
		goto a8
	}
	A = ah
a9:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dZ = m.G1
	if dZ == 1 {
		k = ae
		l = af
		n = j
		o = ad
		p = G
		q = c
		r = H
		s = 6
		goto a
	}
	bp = bo
	goto a1
a2:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 8
	dz = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bh)))
	dB = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ag = dA
	bi = dB
	goto a3
bb:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ag
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = ah
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	bo = 0
	goto g
a4:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bj = dI
	goto a5
a6:
	dK = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = dK
	goto a7
a8:
	ay = 1
	m.StepsLeft = b - 1
	dM = Fn3252(m, ah, ay, ay)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == ay {
		goto bb
	}
	A = dM
	goto a9
ba:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if bl&16384 != 0 {
		goto bc
	}
	dP = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = ag
	bm = 1
bd:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = bm
	bo = A
	goto g
bc:
	*(*int32)(unsafe.Add(a, uint32(A))) = bl&-16744449 | 32768
	bm = ag
	goto bd
O:
	m.StepsLeft = b - 1
	d1 = Fn4775(m, c, af, az)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = az
		l = af
		n = j
		o = ad
		p = G
		q = c
		r = H
		s = 7
		goto a
	}
	goto P
Q:
	m.G0 = e + 144
	m.StepsLeft = b
	return c
}
func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ba, bb, bc, bd, be, n, bf, bg, bh, bi, bj, bk, bl, c, d int32
	var L, p, q, aa, ab, bm, bn, bo, bp, bq, br, bs, e, bt, N, bu int32
	var bv, u, f, bw, ac, ad, bx, O, g, by, ae, bz, bA, bB, bC, bD int32
	var bE, bF, v, bG, bH, bI, bJ, bK, bL, bM, bN, af, bO, bP, ag, bQ int32
	var bR, bS, bT, bU, bV, ah, bW, bX, bY, bZ, b0, ai, b1, w, b2, aj int32
	var b3, b4, b5, b6, b7, ak, b8, b9, x, al, ca, cb, cc, cd, ce, cf int32
	var cg, am, ch, ci, y, cj, ck, z, cl, an, ao, cm, cn, ap, co, aq int32
	var ar, cp, cq, cr, cs, ct, cu, as, cv, cw, cx, at, au, cy, s, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, t, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, av, cQ, cR, aw, cS, cT, cU, cV, cW, cX, ax, cY, cZ, c0, c1 int32
	var c2, ay, c3, az, c4, c5, A, c6, aA, c7, c8, c9, da, db, dc, dd int32
	var h, de, df, dg, dh, di, dj, dk, P, dl, Q, dm, dn, aB, aC, aD int32
	var R, do, aE, dp, dq, dr, aF, ds, dt, aG, du, dv, dw, dx, dy, aH int32
	var dz, dA, dB, dC, dD, aI, dE, S, dF, dG, r, dH, aJ, dI, dJ, dK int32
	var dL, dM, dN, dO, B, dP, dQ, dR, dS, dT, dU, dV, C, dW, aK, dX int32
	var aL, dY, dZ, D, d0, aM, aN, d1, d2, T, d3, aO, d4, d5, d6, U int32
	var d7, d8, d9, V, W, ea, eb, ec, ed, ee, aP, ef, eg, eh, ei, ej int32
	var ek, el, em, en, aQ, aR, E, F, eo, ep, eq, G, er, aS, aT, aU int32
	var aV, X, es, et, eu, ev, ew, ex, ey, ez, H, eA, eB, eC, eD, eE int32
	var eF, eG, eH, aW, aX, eI, eJ, aY, eK, eL, eM, eN, eO, eP, aZ, eQ int32
	var eR, eS, eT, eU, a0, eV, I, eW, a1, eX, Y, eY, a2, a3, Z, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, J, e7, e8, e9, fa, fb, fc, fd, fe int32
	var a4, a5, ff, fg, a6, fh, fi, fj, fk, fl, fm, a7, fn, fo, fp, fq int32
	var fr, a8, fs, a9, ft, i, j, k, l, fu, fv, fw, fx, fy, fz, o int32
	var fA, fB, fC int32
	K = 0
	ba = m.G1
	if ba == 2 {
		goto n
	}
	c = l0
	d = l1
	L = l2
	p = l3
	q = l4
	aa = K
	ab = K
o:
	bm = m.G1
	if bm == 2 {
		goto p
	}
	e = K
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	u = aa
	f = ab
s:
	bw = m.G1
	if bw == 0 {
		goto t
	}
	g = u
u:
	by = m.G1
	ae = 0
	if base.B2i32(by == ae)|base.B2i32(e == ae) != 0 {
		goto v
	}
	w = d
w:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	s = w
y:
	cz = m.G1
	if cz == 0 {
		goto z
	}
A:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	az = s
C:
	c4 = m.G1
	if c4 == 0 {
		goto D
	}
	A = az
E:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	S = A
G:
	dF = m.G1
	if dF == 0 {
		goto H
	}
	r = S
I:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	aQ = g
M:
	aR = r
	E = aQ
	F = f
N:
	eo = m.G1
	if eo == 0 {
		goto O
	}
	G = aR
P:
	er = m.G1
	if er == 0 {
		goto Q
	}
	X = G
R:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	I = X
T:
	eW = m.G1
	if eW == 0 {
		goto U
	}
	a1 = I
V:
	eX = m.G1
	if eX == 0 {
		goto W
	}
X:
	Y = a1
e:
	eY = m.G1
	if eY == 0 {
		goto Y
	}
	Z = Y
Z:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
	a9 = Z
ab:
	ft = m.G1
	if ft == 0 {
		goto ac
	}
ad:
	m.StepsLeft = b
	return
n:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 28
	be = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = bf
	d = bl
	L = bg
	p = bh
	q = bi
	aa = bj
	ab = bk
	goto o
a:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = l
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = k
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 28
	m.StepsLeft = b
	return
p:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	e = bs
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	bv = bu & 253
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bv)
	u = base.B2i32(d == N)
	f = N
	goto s
t:
	if u != 0 {
		O = u
		goto b
	}
	ac = d & 3
	if ac != 0 {
		O = ac
		goto b
	}
	ad = 0
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&31 != 5 {
		O = ad
		goto b
	}
	aR = d
	E = ad
	F = d
	goto N
b:
	g = O
	goto u
v:
	bz = m.G1
	if bz == 2 {
		goto ae
	}
	v = d
af:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto ag
	}
	af = 0
ah:
	if base.B2i32(bG == 0)|base.B2i32(af == 0) != 0 {
		goto ai
	}
	ag = v
aj:
	bQ = m.G1
	if bQ == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b1 = m.G1
	if b1 == 1 {
		i = d
		j = g
		k = f
		l = 0
		goto a
	}
	w = ai
	goto w
ae:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	v = bF
	goto af
al:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ah
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = v
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + ah
	ai = 0
	goto f
ag:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	af = bN
	goto ah
ai:
	m.StepsLeft = b - 1
	bO = Fn6094(m, v, 11, 16923455, 3441)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto al
	}
	ag = bO
	goto aj
ak:
	ai = ag
	goto f
x:
	aj = 0
	b3 = m.G1
	if b3 == 2 {
		goto am
	}
	x = w
	al = aj
an:
	ca = m.G1
	if ca == 2 {
		goto ao
	}
	am = aj
ap:
	ch = m.G1
	if ch == 0 {
		goto aq
	}
	y = al
ar:
	cj = m.G1
	if cj == 0 {
		goto as
	}
	z = x
at:
	cl = m.G1
	an = 0
	if base.B2i32(cl == an)|base.B2i32(am == an) != 0 {
		goto au
	}
av:
	cn = m.G1
	if cn == 0 {
		goto aw
	}
	ap = z
ax:
	co = m.G1
	if co == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = 1
	cy = m.G1
	if cy == au {
		i = w
		j = g
		k = f
		l = au
		goto a
	}
	s = at
	goto y
am:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	x = b8
	al = b9
	goto an
az:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ao
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(as))) = z
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = y
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 8
	at = 0
	goto g
ao:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	am = cg
	goto ap
aq:
	ci = *(*int32)(unsafe.Add(a, uint32(x+12)))
	y = ci
	goto ar
as:
	if y != 0 {
		ap = x
		goto ax
	}
	ck = *(*int32)(unsafe.Add(a, _consts[9]))
	z = ck
	goto at
au:
	ao = 0
	m.StepsLeft = b - 1
	Fn3993(m, z, 16848498, ao)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto az
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	aq = *(*int32)(unsafe.Add(a, uint32(y - -64)))
	if aq != 0 {
		goto aA
	}
	ar = ap
aB:
	at = ar
	goto g
aA:
	ar = aq
	goto aB
z:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	goto A
B:
	cB = m.G1
	if cB == 2 {
		goto aC
	}
	t = s
aD:
	cI = m.G1
	cJ = m.G1
	if cJ == 2 {
		goto aE
	}
	av = 0
aF:
	if base.B2i32(cI == 0)|base.B2i32(av == 0) != 0 {
		goto aG
	}
	aw = t
aH:
	cS = m.G1
	if cS == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c3 = m.G1
	if c3 == 1 {
		i = s
		j = g
		k = f
		l = 2
		goto a
	}
	az = ay
	goto C
aC:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	t = cH
	goto aD
aJ:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + ax
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = t
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + ax
	ay = 0
	goto h
aE:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	av = cP
	goto aF
aG:
	m.StepsLeft = b - 1
	cQ = Fn5031(m, t, t)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aJ
	}
	aw = cQ
	goto aH
aI:
	ay = aw
	goto h
D:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = c5
	goto E
F:
	aA = 0
	c7 = m.G1
	if c7 == 2 {
		goto aK
	}
	h = A
aL:
	de = m.G1
	if de == 2 {
		goto aM
	}
	P = aA
aN:
	dl = m.G1
	if dl != 0 {
		goto aO
	}
	Q = base.B2i32(h == 0)
aP:
	dm = m.G1
	dn = m.G1
	if dn != 0 {
		goto aQ
	}
	if Q != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if aB&2048 != 0 {
		goto c
	}
	aC = base.B2i32(aB&16415 != 16389)
aR:
	if aC != 0 {
		goto aS
	}
	aD = 1
aT:
	R = 0
	do = m.G1
	if base.B2i32(do == R)|base.B2i32(P == R) != 0 {
		goto aU
	}
	aE = R
aV:
	if aE != 0 {
		goto aW
	}
aX:
	dq = m.G1
	if dq == 0 {
		goto aY
	}
c:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(P == 1) != 0 {
		goto aZ
	}
a0:
	dt = m.G1
	if dt == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dE = m.G1
	if dE == 1 {
		i = A
		j = g
		k = f
		l = 3
		goto a
	}
	S = aI
	goto G
aK:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	h = dd
	goto aL
j:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = aG
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + aH
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = h
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + aH
	aI = 0
	goto i
aM:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	P = dk
	goto aN
aO:
	Q = aA
	goto aP
aQ:
	aC = Q
	goto aR
aS:
	aD = dm
	goto aT
aU:
	aE = aD
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn7564(m, h)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		aG = 0
		goto j
	}
	goto aX
aY:
	aI = h
	goto i
aZ:
	m.StepsLeft = b - 1
	Fn4103(m, h)
	a = m.M
	b = m.StepsLeft
	aF = 1
	ds = m.G1
	if ds == aF {
		aG = aF
		goto j
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	r = dG
	goto I
J:
	aJ = 0
	dI = m.G1
	if dI == 2 {
		goto a2
	}
	B = r
a3:
	dP = m.G1
	if dP == 2 {
		goto a4
	}
	C = aJ
a5:
	dW = m.G1
	if dW != 0 {
		goto a6
	}
	aK = base.B2i32(B == 0)
a7:
	dX = m.G1
	if dX == 0 {
		goto a8
	}
	D = B
a9:
	d0 = m.G1
	aM = 0
	if base.B2i32(d0 == aM)|base.B2i32(C == aM) != 0 {
		goto ba
	}
bb:
	d2 = m.G1
	if d2 == 0 {
		goto bc
	}
	T = D
bd:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(C == 1) != 0 {
		goto be
	}
bf:
	d5 = m.G1
	if d5 == 0 {
		goto bg
	}
	U = T
bh:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(C == 2) != 0 {
		goto bi
	}
bj:
	d9 = m.G1
	if d9 == 0 {
		goto bk
	}
k:
	ek = m.G1
	if ek == 1 {
		i = r
		j = g
		k = f
		l = 4
		goto a
	}
	goto K
a2:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	B = dO
	goto a3
d:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = W
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + aP
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = V
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + aP
	goto k
a4:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	C = dV
	goto a5
a6:
	aK = aJ
	goto a7
a8:
	if aK != 0 {
		dZ = *(*int32)(unsafe.Add(a, _consts[9]))
		D = dZ
		goto a9
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B+8)))
	dY = base.B2i32(aL < 0)
	if aL < 0 {
		T = dY
		goto bd
	}
	goto k
ba:
	aN = 0
	m.StepsLeft = b - 1
	Fn3993(m, D, 16848498, aN)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		V = D
		W = aN
		goto d
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	aO = 1
	d4 = m.G1
	if d4 == aO {
		V = T
		W = aO
		goto d
	}
	goto bf
bg:
	d6 = *(*int32)(unsafe.Add(a, _consts[9]))
	U = d6
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn3993(m, U, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		V = U
		W = 2
		goto d
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	em = Fn5091(m, r)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		i = r
		j = g
		k = f
		l = 5
		goto a
	}
	aQ = em
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	if L == 6 {
		goto bl
	}
bm:
	G = base.B2i32(p&-3 == 0)
	goto P
bl:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	eq = ep | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(eq)
	goto bm
Q:
	if G != 0 {
		a1 = G
		goto V
	}
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aS
	aT = 0
	aU = base.B2i32(p&aS == aT)
	if aU != aT {
		X = aU
		goto R
	}
	aV = p >> 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aV
	Y = aV
	goto e
S:
	et = m.G1
	if et == 2 {
		goto bn
	}
	H = p
bo:
	eA = m.G1
	eB = m.G1
	if eB == 2 {
		goto bp
	}
	aW = 0
bq:
	if base.B2i32(eA == 0)|base.B2i32(aW == 0) != 0 {
		goto br
	}
	aY = H
bs:
	eK = m.G1
	if eK == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eV = m.G1
	if eV == 1 {
		i = X
		j = E
		k = F
		l = 6
		goto a
	}
	I = a0
	goto T
bn:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	H = ez
	goto bo
bu:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = aX
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + aZ
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = H
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + aZ
	a0 = 0
	goto l
bp:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aW = eH
	goto bq
br:
	aX = 0
	m.StepsLeft = b - 1
	eI = Fn5926(m, H, aX)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bu
	}
	aY = eI
	goto bs
bt:
	a0 = aY
	goto l
U:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I
	Y = I
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto X
Y:
	if q&-3 == 0 {
		goto bv
	}
	a2 = 0
	a3 = base.B2i32(q&1 == a2)
	if a3 == a2 {
		goto bw
	}
	Z = a3
	goto Z
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	m.StepsLeft = b
	return
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = q >> 1
	m.StepsLeft = b
	return
aa:
	e0 = m.G1
	if e0 == 2 {
		goto bx
	}
	J = q
by:
	e7 = m.G1
	e8 = m.G1
	if e8 == 2 {
		goto bz
	}
	a4 = 0
bA:
	if base.B2i32(e7 == 0)|base.B2i32(a4 == 0) != 0 {
		goto bB
	}
	a6 = J
bC:
	fh = m.G1
	if fh == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fs = m.G1
	if fs == 1 {
		i = Z
		j = E
		k = F
		l = 7
		goto a
	}
	a9 = a8
	goto ab
bx:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	J = e6
	goto by
bE:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = a5
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + a7
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = J
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + a7
	a8 = 0
	goto m
bz:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	a4 = fe
	goto bA
bB:
	a5 = 0
	m.StepsLeft = b - 1
	ff = Fn5926(m, J, a5)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto bE
	}
	a6 = ff
	goto bC
bD:
	a8 = a6
	goto m
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a9
	goto ad
}
func Fn797(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ba, bb, bc, bd, be, f, bf, bg, bh, bi, bj, bk, bl, bm, c int32
	var g, e, aG, aH, y, z, n, bn, bo, bp, bq, br, bs, bt, A, bu int32
	var bv, aI, X, d, bw, aJ, bx, Y, aK, by, aL, aM, bz, aN, bA, bB int32
	var aO, Z, aa, ab, bC, h, B, ac, l, bD, aP, aQ, bE, bF, bG, bH int32
	var bI, C, bJ, bK, bL, bM, D, ad, ae, aR, bN, bO, bP, bQ, bR, bS int32
	var bT, aS, bU, bV, af, bW, aT, bX, bY, aU, bZ, b0, b1, b2, b3, b4 int32
	var b5, E, b6, b7, b8, aV, b9, ag, ca, cb, cc, F, o, p, cd, ah int32
	var ce, cf, aW, cg, ch, ci, aX, aY, G, H, I, J, K, cj, aZ, i int32
	var ai, ck, cl, a0, cm, a1, cn, aj, q, r, ak, al, co, cp, L, am int32
	var N, an, ao, ap, O, a2, P, Q, R, S, a3, a4, cq, aq, cr, cs int32
	var ct, cu, cv, s, cw, cx, cy, cz, cA, t, T, u, a5, ar, cB, cC int32
	var cD, cE, cF, cG, cH, U, cI, cJ, as, v, cK, a6, cL, cM, V, cN int32
	var cO, cP, w, W, cQ, a7, cR, cS, a8, cT, at, cU, au, cV, cW, a9 int32
	var cX, cY, cZ, c0, c1, av, aw, ax, ay, c2, c3, c4, c5, c6, c7, x int32
	var c8, c9, da, db, dc, dd, az, aA, aB, aC, aD, aE, aF, de, df, dg int32
	var dh, di, dj, j, dk, dl, dm int32
	_ = cX
	k = 0
	ba = m.G1
	if ba == 2 {
		goto k
	}
	c = l0
	g = l1
	e = l2
	aG = k
	aH = k
	y = k
	z = k
	n = k
l:
	bn = m.G1
	if bn == 2 {
		goto m
	}
	A = k
n:
	bu = m.G1
	if bu == 0 {
		goto o
	}
	X = aG
	d = aH
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	h = g
	B = X
	ac = y
	l = z
r:
	bD = m.G1
	aP = 0
	if base.B2i32(bD == aP)|base.B2i32(A == aP) != 0 {
		goto s
	}
	ag = B
t:
	ca = m.G1
	if ca == 0 {
		goto u
	}
	F = ag
	o = ac
	p = n
v:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(A == 1) != 0 {
		goto w
	}
	aW = F
x:
	cg = m.G1
	if cg == 0 {
		goto y
	}
	aY = aW
z:
	G = h
	H = aY
	I = o
	J = l
	K = p
a:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	i = G
	ai = H
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	aj = e
	q = ai
	r = I
	ak = J
	al = K
D:
	co = m.G1
	if co == 0 {
		goto E
	}
	a3 = r
	a4 = ak
F:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(A == 2) != 0 {
		goto G
	}
e:
	dc = m.G1
	if dc == 0 {
		goto H
	}
f:
	dd = m.G1
	if dd == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
k:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 32
	be = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bf
	g = bm
	e = bg
	aG = bh
	aH = bi
	y = bj
	z = bk
	n = bl
	goto l
b:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aF
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aE
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 32
	m.StepsLeft = b
	return
m:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	A = bt
	goto n
o:
	bv = m.G0
	aI = bv - 48
	m.G0 = aI
	X = base.B2i32(g == 146)
	d = aI
	goto p
q:
	if X == 0 {
		goto K
	}
L:
	Y = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+144))
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = base.B2i32(aK == by)
	if aL == Y {
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aM != aK {
		Z = Y
		aa = aM
		ab = 0
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aN + bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aO + aN
	Z = bB
	aa = aO
	ab = bz
g:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+156))
	h = Z
	B = bC
	ac = aa
	l = ab
	goto r
K:
	aJ = base.B2i32(uint32(g) < 175)
	if uint32(g) < 175 {
		G = g
		H = aJ
		I = y
		J = z
		K = n
		goto a
	}
	bx = base.B2i32(g&14 != 8)
	if g&14 != 8 {
		G = bx
		H = aJ
		I = y
		J = z
		K = n
		goto a
	}
	goto L
M:
	Z = Y
	aa = aL
	ab = 0
	goto g
s:
	aQ = 0
	bE = m.G1
	if bE == 2 {
		goto N
	}
	D = 16839748
	ad = 63
	ae = B
	aR = aQ
O:
	bN = m.G1
	if bN == 2 {
		goto P
	}
	aS = aQ
Q:
	bU = m.G1
	if bU == 0 {
		goto R
	}
	af = aR
S:
	bW = m.G1
	aT = 0
	if base.B2i32(bW == aT)|base.B2i32(aS == aT) != 0 {
		goto T
	}
	aU = D
U:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b9 = m.G1
	if b9 == 1 {
		az = h
		aA = e
		aB = B
		aC = ac
		aD = l
		aE = n
		aF = 0
		goto b
	}
	ag = aV
	goto t
N:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	bK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bJ
	ad = bK
	ae = bL
	aR = bM
	goto O
W:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = af
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	aV = 0
	goto h
P:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aS = bT
	goto Q
R:
	bV = *(*int32)(unsafe.Add(a, _consts[2]))
	af = bV
	goto S
T:
	m.StepsLeft = b - 1
	bX = Fn7527(m, af, D, ad, ae)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto W
	}
	aU = bX
	goto U
V:
	aV = aU
	goto h
u:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ag
	cc = *(*int32)(unsafe.Add(a, _consts[10]))
	F = cc
	o = cb
	p = d + 32
	goto v
w:
	ah = 1
	m.StepsLeft = b - 1
	ce = Fn8625(m, o, F, ah, p)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == ah {
		az = h
		aA = e
		aB = F
		aC = o
		aD = l
		aE = p
		aF = ah
		goto b
	}
	aW = ce
	goto x
y:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	ci = ch | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(ci)
	aX = base.B2i32(h == 0)
	if h == 0 {
		G = h
		H = aX
		I = o
		J = l
		K = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	aY = aX
	goto z
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+160))
	i = aZ
	ai = base.B2i32(aZ == 0)
	goto B
C:
	if ai != 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = cm
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = a0
	q = cl
	r = cn
	ak = base.B2i32(a1 == a0)
	al = a1
	goto D
E:
	if ak == 0 {
		goto X
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if q != r {
		R = r
		S = L
		goto i
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if N == 0 {
		P = am
		Q = N
		goto c
	}
	if am != N {
		P = am
		Q = N
		goto c
	}
	an = L + 1
	ao = 16863848
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if O == 0 {
		P = ap
		Q = O
		goto c
	}
	a2 = 1
	if ap == O {
		an = an + a2
		ao = ao + a2
		goto Y
	}
	P = ap
	Q = O
c:
	if Q-P == 0 {
		goto e
	}
	R = q
	S = L
i:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = S
	*(*int32)(unsafe.Add(a, uint32(d+16))) = R
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16863847
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	a3 = R
	a4 = S
	goto F
X:
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	R = r
	S = cp
	goto i
G:
	aq = 0
	cr = m.G1
	if cr == 2 {
		goto Z
	}
	t = c
	T = 16811951
	u = d
	a5 = aq
	ar = aq
aa:
	cB = m.G1
	if cB == 2 {
		goto ab
	}
	U = aq
ac:
	cI = m.G1
	if cI == 0 {
		goto ad
	}
	v = a5
ae:
	cK = m.G1
	a6 = 0
	if base.B2i32(cK == a6)|base.B2i32(U == a6) != 0 {
		goto af
	}
	V = T
ag:
	cN = m.G1
	if cN == 0 {
		goto ah
	}
	w = u
	W = ar
ai:
	cQ = m.G1
	if w != 0 {
		goto aj
	}
	a7 = 1
ak:
	if a7 != 0 {
		goto al
	}
	au = w
am:
	cV = m.G1
	if cV == 0 {
		goto an
	}
ao:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(U == 2) != 0 {
		goto ap
	}
aq:
	cZ = m.G1
	if cZ == 0 {
		goto ar
	}
j:
	db = m.G1
	if db == 1 {
		az = i
		aA = aj
		aB = q
		aC = a3
		aD = a4
		aE = al
		aF = 2
		goto b
	}
	goto e
Z:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 20
	cv = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = cw
	T = cA
	u = cx
	a5 = cy
	ar = cz
	goto aa
d:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ay
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ax
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	goto j
ab:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	U = cH
	goto ac
ad:
	cJ = m.G0
	as = cJ - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = u
	v = as
	goto ae
af:
	m.StepsLeft = b - 1
	cL = Fn7448(m, T, u)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		av = T
		aw = u
		ax = ar
		ay = 0
		goto d
	}
	V = cL
	goto ag
ah:
	cO = *(*int32)(unsafe.Add(a, uint32(t)+256))
	cP = *(*int32)(unsafe.Add(a, _consts[12]))
	w = cP
	W = cO
	goto ai
aj:
	a7 = cQ
	goto ak
al:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(U == 1) != 0 {
		goto as
	}
	at = w
at:
	cU = m.G1
	if cU == 0 {
		goto au
	}
av:
	au = at
	goto am
as:
	m.StepsLeft = b - 1
	cS = Fn7939(m, 16824143, 13)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cT = m.G1
	if cT == a8 {
		av = V
		aw = w
		ax = W
		ay = a8
		goto d
	}
	at = cS
	goto at
au:
	*(*int32)(unsafe.Add(a, _consts[12])) = at
	goto av
an:
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	goto ao
ap:
	a9 = 1
	m.StepsLeft = b - 1
	cX = Fn8625(m, W, au, a9, v)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == a9 {
		av = V
		aw = au
		ax = W
		ay = 2
		goto d
	}
	goto aq
ar:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+240)))
	c1 = c0 | 4096
	*(*uint16)(unsafe.Add(a, uint32(t)+240)) = uint16(c1)
	m.G0 = v + 16
	goto j
H:
	m.StepsLeft = b - 1
	Fn4615(m, i)
	a = m.M
	b = m.StepsLeft
	goto f
I:
	m.G0 = d + 48
	goto J
}
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, Z, aa, ab, ac, ad, j, ae, af, ag, ah, ai, aj, d, h, e int32
	var n, F, G, ak, al, am, an, ao, ap, aq, o, ar, H, i, as, at int32
	var I, x, p, q, au, J, K, av, r, y, aw, L, N, ax, ay, b int32
	var az, O, aA, P, aB, aC, s, z, aD, aE, Q, aF, f, aG, R, aH int32
	var aI, A, t, u, aJ, aK, v, aL, aM, aN, g, aO, S, aP, aQ, T int32
	var k, U, V, aR, B, C, D, E, aS, aT, aU, aV, aW, aX, l, aY int32
	var aZ, a0 int32
	var W, a1, a2, X, a3, a4, Y, a5, a6, a7, a8 int64
	w = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	d = l0
	h = l1
	e = l2
	n = l3
	F = w
	G = w
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	o = w
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	p = F
	q = G
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	r = p
	y = q
l:
	aw = m.G1
	L = 0
	if base.B2i32(aw == L)|base.B2i32(o == L) != 0 {
		goto m
	}
	b = r
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	s = h
	z = y
p:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	f = s
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	A = f
	t = b
	u = z
b:
	aJ = m.G1
	if aJ == 0 {
		goto t
	}
	v = A
u:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
	g = v
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
	T = u
y:
	k = g
	U = t
	V = T
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 24
	ad = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = ae
	h = aj
	e = af
	n = ag
	F = ah
	G = ai
	goto f
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = E
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = D
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 24
	m.StepsLeft = c
	return 0
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	o = aq
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(d)+224))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = H & -33
	if h != 0 {
		goto B
	}
C:
	x = 0
c:
	p = x
	q = base.B2i32(H&32 == 0)
	goto j
B:
	i = h
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	switch int32(uint32(as)>>8)&127 - 1 {
	case 0:
		goto E
	default:
		x = i
		goto c
	case 17:
		goto d
	}
F:
	goto C
d:
	I = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if I != 0 {
		i = I
		goto D
	}
	goto F
E:
	at = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if at != i {
		x = i
		goto c
	}
	goto d
k:
	if q != 0 {
		A = h
		t = p
		u = q
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	K = base.B2i32(J&32512 == 256)
	if J&32512 == 256 {
		A = h
		t = p
		u = K
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+204))
	r = av
	y = K
	goto l
m:
	N = 1
	m.StepsLeft = c - 1
	ax = Fn5868(m, r, N, 36)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == N {
		B = h
		C = r
		D = y
		E = 0
		goto a
	}
	b = ax
	goto n
o:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = W
	*(*int64)(unsafe.Add(a, uint32(b+12))) = W
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 256
	a1 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	O = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = O + 1
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	P = aA << 15
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P | aB&32767
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	aC = *(*int32)(unsafe.Add(a, uint32(d)+204))
	s = aC
	z = P
	goto p
q:
	m.StepsLeft = c - 1
	aE = Fn5868(m, s, 99, 44)
	a = m.M
	c = m.StepsLeft
	Q = 1
	aF = m.G1
	if aF == Q {
		B = s
		C = b
		D = z
		E = Q
		goto a
	}
	f = aE
	goto r
s:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = X
	*(*int64)(unsafe.Add(a, uint32(f+12))) = X
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 25344
	a3 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = a4
	R = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = R + 1
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aH&32767 | aI<<15
	k = f
	U = b
	V = R
	goto z
t:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+204))
	v = aK
	goto u
v:
	m.StepsLeft = c - 1
	aM = Fn5868(m, v, 99, 44)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		B = v
		C = t
		D = u
		E = 2
		goto a
	}
	g = aM
	goto w
x:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = Y
	*(*int64)(unsafe.Add(a, uint32(g+12))) = Y
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 25344
	a5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = a6
	S = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = S + 1
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aP&32767 | aQ<<15
	T = S
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = V
	a7 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = a8
	m.StepsLeft = c
	return k
}
func Fn976(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, ah, b, ai, aj, ak, I, al, am, an, ao, ap, i, J, aq, ar int32
	var K, as, L, at, N, au, av, O, aw, p, v, w, P, ax, x, Q int32
	var y, R, z, ay, az, n, aA, aB, S, aC, aD, A, aE, o, T, j int32
	var aF, U, aG, V, W, q, X, r, aH, aI, d, Y, aJ, f, k, s int32
	var B, t, l, aK, C, Z, D, aL, aM, g, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, h, u, E, F, aa, aV, aW, aX, ab, ac, ad, aY, ae, aZ int32
	var e, a0, af int32
	var a1, a2, a3, a4, G, a5, ag, a6, a7, a8, a9, ba, bb int64
	H = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ai == H {
		goto e
	}
	I = H
f:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if al != 0 {
		goto g
	}
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if O == aw {
		goto i
	}
	o = O
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = o + 24
	G = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(o))) = G
	T = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if T == 2147483647 {
		goto k
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = T + j
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = aF + j
	U = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = U + j
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aG - j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = l0 + 112
	W = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if 0 <= base.I32_extend8_s(q) {
		r = j
		goto b
	}
	if q&224 == 192 {
		r = 2
		goto b
	}
	if q&240 == 224 {
		r = 3
		goto b
	}
	if q&248 == 240 {
		goto l
	}
	X = 0
m:
	r = X
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = r + W
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	aH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH
	a6 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	aI = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = a7
	d = l0 + 148
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if Y == aJ {
		goto n
	}
	e = Y
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 40
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = bb
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = a0
	af = 1
p:
	m.G0 = b + 80
	m.StepsLeft = c
	return af
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	I = base.B2i32(aj == ak)
	goto f
a:
	af = 0
	goto p
g:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	J = i - 24
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if aq == 0 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i-20)))
	if ar != 0 {
		K = i - 12
		as = *(*int32)(unsafe.Add(a, uint32(K)+8))
		a2 = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 16780539
		*(*int32)(unsafe.Add(a, uint32(l0))) = 3
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a2
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = as
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16979411
		L = l0 + 112
		a3 = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a3
		at = *(*int32)(unsafe.Add(a, uint32(L)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = at
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	*(*int32)(unsafe.Add(a, uint32(i-20))) = I
	N = i - 12
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(N))) = a4
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = au
	av = base.I32_div_s(ao-an, int32(40))
	*(*int32)(unsafe.Add(a, uint32(i-16))) = av + ap
	goto h
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
i:
	p = l0 + 180
	v = l0 + 188
	w = l0 + 184
	P = 0
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = ax - x
	if 1073741822 < Q {
		A = P
		goto c
	}
	y = 1
	R = Q << (uint(y) % 32)
	if uint32(R) <= uint32(y) {
		goto s
	}
	z = R
t:
	if x != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	az = Fn9848(m, z)
	a = m.M
	c = m.StepsLeft
	n = az
v:
	if n == 0 {
		A = P
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n + (aA - aB)
	S = 1
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n + (aC-aD)<<(uint(S)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	A = S
c:
	if A == 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	o = aE
	goto j
s:
	z = y
	goto t
u:
	m.StepsLeft = c - 1
	ay = Fn9851(m, x, z)
	a = m.M
	c = m.StepsLeft
	n = ay
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
l:
	X = 4
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
n:
	f = l0 + 136
	k = l0 + 144
	s = l0 + 140
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != aK {
		h = B
		u = l
		E = t
		goto d
	}
	if B != t {
		h = B
		u = l
		E = t
		goto d
	}
	C = 1
	Z = (t - l) << (uint(C) % 32)
	if uint32(Z) <= uint32(C) {
		goto x
	}
	D = Z
y:
	if l != 0 {
		goto z
	}
	m.StepsLeft = c - 1
	aM = Fn9848(m, D)
	a = m.M
	c = m.StepsLeft
	g = aM
A:
	if g == 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g + (aN - aO)
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g + (aP - aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g + (aR-aS)<<1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	h = aT
	u = g
	E = aU
d:
	if h == E {
		goto C
	}
D:
	ae = 1
E:
	if ae == 0 {
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	e = aZ
	goto o
x:
	D = C
	goto y
z:
	m.StepsLeft = c - 1
	aL = Fn9851(m, l, D)
	a = m.M
	c = m.StepsLeft
	g = aL
	goto A
B:
	ae = 0
	goto E
C:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == F {
		goto F
	}
	aa = h - F
	if aa != 0 {
		goto G
	}
H:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aW
	ac = aV
	ad = aX
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = ad - ab + ac
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	goto D
F:
	ab = h
	ac = u
	ad = h
	goto I
G:
	base.MemoryCopy(m, u, F, aa)
	goto H
}
func Fn1087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a9, ba, bb, bc, bd, j, be, bf, bg, bh, bi, bj, bk, e, u int32
	var y, am, W, X, an, bl, bm, bn, bo, bp, bq, br, f, bs, bt, ao int32
	var d, z, bu, ap, G, bv, bw, bx, by, bz, H, bA, bB, bC, bD, g int32
	var v, A, aq, bE, bF, bG, bH, bI, bJ, bK, Y, bL, w, bM, bN, ar int32
	var as, at, I, J, bO, Z, au, bP, av, bQ, bR, bS, aw, bT, ax, K int32
	var L, bU, bV, aa, bW, ay, bX, bY, az, aA, aB, aC, bZ, b0, b1, b2 int32
	var b3, b4, N, b5, b6, b7, aD, b8, c, b9, O, ca, cb, cc, ab, B int32
	var aE, ac, h, C, cd, aF, ce, cf, cg, ch, ci, cj, ck, i, cl, cm int32
	var cn, co, cp, cq, cr, aG, cs, aH, ct, cu, cv, aI, cw, cx, aJ, aK int32
	var cy, cz, cA, cB, cC, cD, aL, cE, cF, cG, cH, cI, aM, aN, cJ, k int32
	var cK, P, cL, cM, D, cN, aO, cO, cP, cQ, ad, cR, ae, cS, Q, E int32
	var cT, aP, cU, cV, aQ, cW, aR, aS, aT, aU, aV, aW, cX, cY, aX, af int32
	var R, cZ, S, c0, ag, c1, c2, c3, c4, c5, aY, c6, c7, T, aZ, c8 int32
	var c9, da, db, dc, dd, de, a0, df, a1, l, a2, dg, dh, di, a3, dj int32
	var dk, ah, dl, a4, dm, dn, do, dp, dq, dr, ds, a5, dt, du, dv, a6 int32
	var dw, a7, dx, ai, F, U, dy, dz, dA, dB, dC, V, aj, ak, al, dD int32
	var a8, dE, dF, n, o, p, q, r, s, dG, dH, dI, dJ, dK, dL, t int32
	var dM, dN, dO int32
	x = 0
	a9 = m.G1
	if a9 == 2 {
		goto k
	}
	e = l0
	u = l1
	y = l2
	am = x
	W = x
	X = x
	an = x
l:
	bl = m.G1
	if bl == 2 {
		goto m
	}
	f = x
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
	d = am
	z = an
p:
	bu = m.G1
	ap = 0
	if base.B2i32(bu == ap)|base.B2i32(f == ap) != 0 {
		goto q
	}
	c = W
r:
	b9 = m.G1
	if b9 != 0 {
		goto s
	}
	O = base.B2i32(e <= 0)
t:
	ca = m.G1
	if ca == 0 {
		goto u
	}
	ac = u
	h = O
	C = z
v:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	k = e
x:
	cK = m.G1
	if cK != 0 {
		goto y
	}
	P = base.B2i32(k == 2)
z:
	cL = m.G1
	if cL == 0 {
		goto A
	}
	D = P
B:
	cN = m.G1
	if D != 0 {
		goto C
	}
	aO = 1
D:
	if aO != 0 {
		goto E
	}
	ae = D
F:
	cS = m.G1
	if cS == 0 {
		goto G
	}
	Q = ae
	E = C
H:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	aQ = k
J:
	cW = m.G1
	if cW == 0 {
		goto K
	}
	aU = aQ
	aV = Q
	aW = E
L:
	cX = m.G1
	if cX == 0 {
		goto M
	}
N:
	aX = aU
	af = aV
	R = aW
O:
	cZ = m.G1
	if cZ != 0 {
		goto P
	}
	S = d + 12
Q:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	a7 = S
S:
	dx = m.G1
	if dx == 0 {
		goto T
	}
	F = a7
	U = af
U:
	dy = m.G1
	if dy == 0 {
		goto V
	}
W:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
b:
	dB = m.G1
	if dB == 0 {
		goto Y
	}
	V = F
	aj = U
	ak = h
	al = R
d:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	dF = m.G1
	if dF == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 28
	bd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = be
	u = bk
	y = bf
	am = bg
	W = bh
	X = bi
	an = bj
	goto l
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = s
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = n
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 28
	m.StepsLeft = b
	return 0
m:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	f = br
	goto n
o:
	bt = m.G0
	ao = bt - 16
	m.G0 = ao
	d = ao
	z = 1
	goto p
q:
	G = 0
	bv = m.G1
	if bv == 2 {
		goto ac
	}
	g = y
	v = 17317340
	A = G
	aq = G
ad:
	bE = m.G1
	if bE == 2 {
		goto ae
	}
	Y = G
af:
	bL = m.G1
	if bL != 0 {
		goto ag
	}
	w = base.B2i32(g == 0)
ah:
	bM = m.G1
	if bM == 0 {
		goto ai
	}
	at = G
	I = A
	J = w
aj:
	bO = m.G1
	if bO == 0 {
		goto ak
	}
al:
	bP = m.G1
	av = 0
	if base.B2i32(bP == av)|base.B2i32(Y == av) != 0 {
		goto am
	}
an:
	bR = m.G1
	if bR == 0 {
		goto ao
	}
ap:
	bS = m.G1
	if bS == 0 {
		goto aq
	}
	K = I
	L = J
c:
	bU = m.G1
	if bU == 0 {
		goto ar
	}
	aa = v
as:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(Y == 1) != 0 {
		goto at
	}
au:
	bY = m.G1
	if bY == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b8 = m.G1
	if b8 == 1 {
		n = e
		o = u
		p = W
		q = X
		r = z
		s = 0
		goto a
	}
	c = aD
	goto r
ac:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	bB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	g = bA
	v = bB
	A = bD
	aq = bC
	goto ad
f:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aC
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aA
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	aD = 0
	goto e
ae:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	Y = bK
	goto af
ag:
	w = aq
	goto ah
ai:
	if w != 0 {
		K = A
		L = w
		goto c
	}
	if g&3 != 0 {
		K = A
		L = w
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if bN&31 != 12 {
		K = A
		L = w
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+16)))
	as = ar & -2
	at = as
	I = ar
	J = as
	goto aj
ak:
	Z = at
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == Z {
		goto ap
	}
	au = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if au != 0 {
		Z = au
		goto aw
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn4019(m, J, v)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		az = v
		aA = I
		aB = J
		aC = 0
		goto f
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aw = g + 20
	if I&1 != 0 {
		goto ax
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bT
ay:
	aD = ax
	goto e
ax:
	ax = aw
	goto ay
ar:
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = bV
	goto as
at:
	m.StepsLeft = b - 1
	Fn4020(m, g, aa)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bX = m.G1
	if bX == ay {
		az = aa
		aA = K
		aB = L
		aC = ay
		goto f
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	O = X
	goto t
u:
	if O != 0 {
		V = e
		aj = u
		ak = O
		al = z
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cb
	if e != 1 {
		goto az
	}
	ab = 2
	B = z
aA:
	aE = base.B2i32(B == 0)
	if B == 0 {
		V = e
		aj = aE
		ak = ab
		al = B
		goto d
	}
	ac = aE
	h = ab
	C = B
	goto v
az:
	cc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ab = cc
	B = base.B2i32(e == 2)
	goto aA
w:
	aF = 0
	ce = m.G1
	if ce == 2 {
		goto aB
	}
	i = h
aC:
	cl = m.G1
	if cl == 2 {
		goto aD
	}
	aG = aF
aE:
	cs = m.G1
	if cs != 0 {
		goto aF
	}
	aH = base.B2i32(i == 0)
aG:
	ct = m.G1
	if ct == 0 {
		goto aH
	}
aI:
	cv = m.G1
	aI = 0
	if base.B2i32(cv == aI)|base.B2i32(aG == aI) != 0 {
		goto aJ
	}
	aJ = i
aK:
	aK = aJ
aL:
	cy = m.G1
	if cy == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aN = 1
	cJ = m.G1
	if cJ == aN {
		n = e
		o = ac
		p = c
		q = h
		r = C
		s = aN
		goto a
	}
	k = aM
	goto x
aB:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	i = ck
	goto aC
aN:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aL
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = i
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + aL
	aM = 0
	goto g
aD:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aG = cr
	goto aE
aF:
	aH = aF
	goto aG
aH:
	if aH != 0 {
		goto h
	}
	if i&3 != 0 {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if cu&31 == 8 {
		aK = i
		goto aL
	}
h:
	goto aI
aJ:
	m.StepsLeft = b - 1
	cw = Fn6096(m, i, 8, 16857692, 3409)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto aN
	}
	aJ = cw
	goto aK
aM:
	aM = aK
	goto g
y:
	P = ac
	goto z
A:
	if P != 0 {
		aU = k
		aV = P
		aW = C
		goto L
	}
	cM = *(*int32)(unsafe.Add(a, _consts[13]))
	D = cM
	goto B
C:
	aO = cN
	goto D
E:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 2) != 0 {
		goto aO
	}
	ad = D
aP:
	cR = m.G1
	if cR == 0 {
		goto aQ
	}
aR:
	ae = ad
	goto F
aO:
	m.StepsLeft = b - 1
	cP = Fn7939(m, 16825579, 12)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		n = k
		o = D
		p = c
		q = h
		r = C
		s = 2
		goto a
	}
	ad = cP
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, _consts[13])) = ad
	goto aR
G:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	Q = d + 4
	E = d + 8
	goto H
I:
	aP = 1
	m.StepsLeft = b - 1
	cU = Fn3477(m, k, Q, aP, E)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == aP {
		n = k
		o = Q
		p = c
		q = h
		r = E
		s = 3
		goto a
	}
	aQ = cU
	goto J
K:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = base.B2i32(aR != 10)
	aT = aS & base.B2i32(aR&-3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aT)
	aX = aT
	af = aS
	R = E
	goto O
M:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(cY)
	goto N
P:
	S = aX
	goto Q
R:
	ag = 0
	c1 = m.G1
	if c1 == 2 {
		goto aS
	}
	T = S
	aZ = ag
aT:
	c8 = m.G1
	if c8 == 2 {
		goto aU
	}
	a0 = ag
aV:
	df = m.G1
	if df == 0 {
		goto aW
	}
	l = aZ
	a2 = ag
aX:
	dg = m.G1
	if dg == 0 {
		goto aY
	}
aZ:
	di = m.G1
	a3 = 0
	if base.B2i32(di == a3)|base.B2i32(a0 == a3) != 0 {
		goto a0
	}
	ah = l
a1:
	dl = m.G1
	if dl == 0 {
		goto a2
	}
a3:
	a4 = ah
a4:
	dm = m.G1
	if dm == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dw = m.G1
	if dw == 1 {
		n = S
		o = af
		p = c
		q = h
		r = R
		s = 4
		goto a
	}
	a7 = a6
	goto S
aS:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 8
	c5 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	T = c6
	aZ = c7
	goto aT
a6:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = T
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = l
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 8
	a6 = 0
	goto i
aU:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a0 = de
	goto aV
aW:
	a1 = *(*int32)(unsafe.Add(a, uint32(T)))
	l = a1
	a2 = base.B2i32(a1 == 0)
	goto aX
aY:
	if a2 != 0 {
		goto j
	}
	if l&3 != 0 {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l)))
	if dh&31 == 5 {
		a4 = l
		goto a4
	}
j:
	goto aZ
a0:
	m.StepsLeft = b - 1
	dj = Fn6094(m, l, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto a6
	}
	ah = dj
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(T))) = ah
	goto a3
a5:
	a6 = a4
	goto i
T:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	F = ai
	U = base.B2i32(ai == 0)
	goto U
V:
	if U != 0 {
		goto b
	}
	if F&3 != 0 {
		goto b
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn4467(m, y, F)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		n = F
		o = U
		p = c
		q = h
		r = R
		s = 5
		goto a
	}
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dC & -2
	m.G0 = d + 16
	m.StepsLeft = b
	return y
Z:
	a8 = 1
	m.StepsLeft = b - 1
	Fn8601(m, V, a8, 2)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == a8 {
		n = V
		o = aj
		p = c
		q = ak
		r = al
		s = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1294(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aA, aB, aC, aD, aE, p, aF, aG, aH, aI, aJ, aK, c, e, t int32
	var u, aa, ab, aL, aM, aN, aO, aP, aQ, aR, f, aS, aT, S, q, v int32
	var aU, aV, ac, ad, T, J, w, aW, K, U, V, aX, ae, aY, aZ, af int32
	var a0, ag, a1, L, N, d, x, g, a2, O, a3, W, a4, a5, a6, a7 int32
	var a8, ah, a9, ba, P, ai, bb, bc, bd, be, bf, bg, bh, aj, bi, ak int32
	var h, al, bj, bk, bl, am, bm, bn, X, bo, an, bp, bq, br, bs, bt int32
	var bu, bv, ao, bw, bx, by, ap, aq, bz, ar, bA, Y, as, bB, bC, at int32
	var bD, y, z, bE, bF, bG, A, B, bH, bI, bJ, bK, C, au, bL, bM int32
	var av, bN, Q, R, bO, bP, bQ, D, E, bR, F, G, H, I, bS, bT int32
	var bU, aw, ax, ay, az, bV, bW, Z, bX, bY, bZ, i, j, k, l, n int32
	var o, b0, b1, b2, b3, b4, b5, r, b6, b7, b8 int32
	s = 0
	aA = m.G1
	if aA == 2 {
		goto f
	}
	c = l0
	e = l1
	t = s
	u = s
	aa = s
	ab = s
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	f = s
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	q = aa
	v = ab
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	T = t
	J = u
	w = q
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	V = T
o:
	aX = m.G1
	ae = 0
	if base.B2i32(aX == ae)|base.B2i32(f == ae) != 0 {
		goto p
	}
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
	af = V
s:
	a0 = m.G1
	if a0 == 0 {
		goto t
	}
	d = af
	x = J
	g = w
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	O = e
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	ar = O
y:
	bA = m.G1
	if bA == 0 {
		goto z
	}
	y = ar
	z = x
A:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	bG = m.G1
	if bG == 0 {
		D = y
		E = z
		goto b
	}
	A = y
	B = z
D:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
	Q = A
	R = B
H:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	bQ = m.G1
	if bQ == 0 {
		goto K
	}
L:
	D = Q
	E = R
b:
	bR = m.G1
	if bR == 0 {
		goto M
	}
	F = D
	G = d
	H = E
	I = g
c:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
O:
	bU = m.G1
	if bU == 0 {
		goto P
	}
	aw = F
	ax = G
	ay = H
	az = I
Q:
	bV = m.G1
	if bV == 0 {
		goto R
	}
	Z = c
S:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
U:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aF
	e = aK
	t = aG
	u = aH
	aa = aI
	ab = aJ
	goto g
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = o
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = v
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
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
	f = aR
	goto i
j:
	aT = m.G0
	S = aT - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = e
	q = base.B2i32(c == 0)
	v = S
	goto k
l:
	if q != 0 {
		F = e
		G = t
		H = u
		I = q
		goto c
	}
	if c&3 != 0 {
		F = e
		G = t
		H = u
		I = q
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 12 {
		F = e
		G = t
		H = u
		I = q
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = ac & -2
	T = ad
	J = ac
	w = ad
	goto m
n:
	K = T
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 17924504 {
		af = K
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if U != 0 {
		K = U
		goto W
	}
	V = U
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, w, 17924504)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		i = c
		j = e
		k = V
		l = J
		n = w
		o = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ag = c + 20
	if J&1 == 0 {
		goto X
	}
	L = ag
Y:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N&1 == 0 {
		aw = e
		ax = L
		ay = N
		az = w
		goto Q
	}
	d = L
	x = N
	g = base.B2i32(N&4 == 0)
	goto u
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	L = a1
	goto Y
v:
	if g != 0 {
		A = e
		B = x
		goto D
	}
	if e == 2 {
		D = e
		E = x
		goto b
	}
	O = v + 12
	goto w
x:
	W = 0
	a4 = m.G1
	if a4 == 2 {
		goto Z
	}
	P = O
	ai = W
aa:
	bb = m.G1
	if bb == 2 {
		goto ab
	}
	aj = W
ac:
	bi = m.G1
	if bi == 0 {
		goto ad
	}
	h = ai
	al = W
ae:
	bj = m.G1
	if bj == 0 {
		goto af
	}
ag:
	bl = m.G1
	am = 0
	if base.B2i32(bl == am)|base.B2i32(aj == am) != 0 {
		goto ah
	}
	X = h
ai:
	bo = m.G1
	if bo == 0 {
		goto aj
	}
ak:
	an = X
al:
	bp = m.G1
	if bp == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = 1
	bz = m.G1
	if bz == aq {
		i = c
		j = O
		k = d
		l = x
		n = g
		o = aq
		goto a
	}
	ar = ap
	goto y
Z:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ba = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	P = a9
	ai = ba
	goto aa
an:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = P
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = h
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 8
	ap = 0
	goto d
ab:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	aj = bh
	goto ac
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	h = ak
	al = base.B2i32(ak == 0)
	goto ae
af:
	if al != 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if bk&31 == 5 {
		an = h
		goto al
	}
e:
	goto ag
ah:
	m.StepsLeft = b - 1
	bm = Fn6094(m, h, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto an
	}
	X = bm
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(P))) = X
	goto ak
am:
	ap = an
	goto d
z:
	Y = *(*int32)(unsafe.Add(a, uint32(v)+12))
	as = Y + 16
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if bB&32 != 0 {
		goto ao
	}
	at = as
ap:
	bD = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = bD
	z = at
	goto A
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bC
	goto ap
B:
	m.StepsLeft = b - 1
	Fn1363(m, d, z, y)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = c
		j = y
		k = d
		l = z
		n = g
		o = 2
		goto a
	}
	goto C
E:
	m.StepsLeft = b - 1
	Fn1364(m, d, A)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		i = c
		j = A
		k = d
		l = B
		n = g
		o = 3
		goto a
	}
	goto F
G:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bK&4 == 0 {
		D = A
		E = B
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == 2 {
		D = C
		E = B
		goto b
	}
	au = C + 16
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if bL&32 != 0 {
		goto aq
	}
	av = au
ar:
	bN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Q = bN
	R = av
	goto H
aq:
	bM = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bM
	goto ar
I:
	m.StepsLeft = b - 1
	Fn1363(m, d, R, Q)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		i = c
		j = Q
		k = d
		l = R
		n = g
		o = 4
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2
	goto L
M:
	m.G0 = v + 16
	m.StepsLeft = b
	return c
N:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16848381)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		i = c
		j = F
		k = G
		l = H
		n = I
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bW = *(*int32)(unsafe.Add(a, _consts[14]))
	Z = bW
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		i = Z
		j = aw
		k = ax
		l = ay
		n = az
		o = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cc, cd, ce, cf, cg, n, ch, ci, cj, ck, cl, cm, h, o, H int32
	var a4, an, ao, cn, co, cp, cq, cr, cs, ct, g, cu, cv, a5, d, cw int32
	var a6, I, cx, cy, cz, cA, cB, ap, cC, cD, cE, f, v, a7, cF, cG int32
	var cH, cI, cJ, cK, cL, w, cM, p, cN, cO, a8, a9, ba, q, r, cP int32
	var aq, bb, cQ, bc, cR, cS, cT, bd, cU, x, be, y, z, cV, bf, cW int32
	var cX, bg, ar, as, cY, cZ, J, c0, c1, c2, bh, bi, bj, c3, c4, at int32
	var c5, c6, c7, K, L, N, O, c8, c9, da, db, dc, dd, au, de, df int32
	var dg, bk, dh, c, di, dj, bl, bm, dk, bn, bo, P, dl, av, bp, bq int32
	var dm, br, aw, bs, dn, do, dp, bt, Q, ax, ay, R, dq, az, dr, ds int32
	var dt, du, dv, s, dw, dx, dy, dz, dA, dB, aA, aB, aC, S, bu, bv int32
	var dC, dD, dE, dF, dG, dH, dI, bw, dJ, dK, aD, bx, aE, aF, dL, by int32
	var dM, dN, bz, dO, dP, dQ, dR, dS, dT, dU, t, dV, dW, dX, bA, bB int32
	var dY, bC, dZ, aG, bD, aH, aI, d0, T, d1, d2, d3, d4, d5, U, d6 int32
	var d7, d8, d9, e, bE, bF, bG, ea, eb, ec, ed, ee, ef, eg, A, eh int32
	var ei, bH, bI, aJ, aK, B, ej, aL, bJ, ek, aM, aN, el, bK, em, en int32
	var aO, eo, ep, eq, V, W, er, aP, es, et, bL, eu, ev, ew, ex, X int32
	var Y, ey, ez, eA, aQ, eB, eC, eD, aR, aS, eE, bM, eF, eG, eH, Z int32
	var aa, ab, ac, eI, eJ, eK, eL, eM, eN, ad, eO, eP, eQ, eR, eS, eT int32
	var eU, ae, C, eV, aT, eW, eX, eY, eZ, e0, af, e1, e2, e3, e4, aU int32
	var ag, bN, bO, e5, e6, e7, e8, e9, fa, fb, bP, fc, fd, aV, bQ, aW int32
	var aX, fe, bR, bS, ff, fg, bT, fh, fi, fj, fk, fl, fm, fn, ah, fo int32
	var fp, fq, bU, fr, aY, fs, ai, ft, fu, fv, aj, ak, fw, bV, fx, fy int32
	var bW, bX, bY, fz, D, al, fA, bZ, fB, fC, b0, aZ, fD, fE, am, fF int32
	var fG, fH, a0, b1, fI, a1, fJ, fK, fL, fM, fN, b2, fO, fP, E, b3 int32
	var fQ, fR, fS, fT, fU, fV, fW, a2, fX, fY, b4, F, b5, fZ, f0, b6 int32
	var f1, f2, f3, f4, a3, f5, b7, f6, f7, b8, b9, f8, f9, ga, gb, gc int32
	var gd, ca, ge, gf, gg, gh, gi, i, j, k, l, gj, gk, gl, gm, gn int32
	var gp, u, gq, gr, gs int32
	var cb int64
	_ = eF
	G = 0
	cc = m.G1
	if cc == 2 {
		goto m
	}
	h = l0
	o = l1
	H = l2
	a4 = G
	an = G
	ao = G
n:
	cn = m.G1
	if cn == 2 {
		goto o
	}
	g = G
p:
	cu = m.G1
	if cu == 0 {
		goto q
	}
	d = a4
r:
	cw = m.G1
	a6 = 0
	if base.B2i32(cw == a6)|base.B2i32(g == a6) != 0 {
		goto s
	}
	c = an
t:
	di = m.G1
	dj = m.G1
	if dj != 0 {
		goto u
	}
	bl = base.B2i32(h < 0)
v:
	if bl != 0 {
		goto w
	}
	bm = 1
x:
	if bm == 0 {
		D = h
		al = o
		goto f
	}
	dk = m.G1
	if dk == 0 {
		goto y
	}
	ay = h
	R = o
z:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	bC = ay
B:
	dZ = m.G1
	if dZ == 0 {
		goto C
	}
	bD = bC
D:
	aH = bD
	aI = R
E:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	eS = m.G1
	if eS == 0 {
		goto H
	}
	ae = aH
	C = aI
I:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	aY = ae
K:
	fs = m.G1
	if fs != 0 {
		goto L
	}
	ai = base.B2i32(aY == 0)
M:
	ft = m.G1
	if ft == 0 {
		goto N
	}
	aj = ai
	ak = C
O:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
	bW = aj
Q:
	bX = bW
	bY = ak
R:
	fz = m.G1
	if fz == 0 {
		goto S
	}
	D = bX
	al = bY
f:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
U:
	fC = m.G1
	if fC == 0 {
		goto V
	}
	b0 = D
	aZ = al
W:
	fD = m.G1
	if fD == 0 {
		goto X
	}
	am = b0
Y:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
aa:
	fH = m.G1
	if fH == 0 {
		goto ab
	}
	a0 = am
	b1 = aZ
ac:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(g == 7) != 0 {
		goto ad
	}
ae:
	gi = m.G1
	if gi == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 24
	cg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = ch
	o = cm
	H = ci
	a4 = cj
	an = ck
	ao = cl
	goto n
a:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = l
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ao
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 24
	m.StepsLeft = b
	return 0
o:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	g = ct
	goto p
q:
	cv = m.G0
	a5 = cv - 32
	m.G0 = a5
	d = a5
	goto r
s:
	I = 0
	cx = m.G1
	if cx == 2 {
		goto ag
	}
	f = H
	v = I
	a7 = I
ah:
	cF = m.G1
	if cF == 2 {
		goto ai
	}
	w = I
aj:
	cM = m.G1
	if cM != 0 {
		goto ak
	}
	p = base.B2i32(f == 0)
al:
	cN = m.G1
	if cN == 0 {
		goto am
	}
	ba = I
	q = v
	r = p
an:
	cP = m.G1
	if cP == 0 {
		goto ao
	}
ap:
	cQ = m.G1
	bc = 0
	if base.B2i32(cQ == bc)|base.B2i32(w == bc) != 0 {
		goto aq
	}
ar:
	cS = m.G1
	if cS == 0 {
		goto as
	}
at:
	cT = m.G1
	if cT == 0 {
		goto au
	}
	y = q
	z = r
e:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(w == 1) != 0 {
		goto av
	}
aw:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
	bg = f
	ar = y
	as = z
ay:
	cY = m.G1
	if cY == 0 {
		goto az
	}
	J = bg
aA:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(w == 2) != 0 {
		goto aB
	}
aC:
	c2 = m.G1
	if c2 == 0 {
		goto aD
	}
	bh = J
	bi = ar
	bj = as
aE:
	c3 = m.G1
	if c3 == 0 {
		goto aF
	}
	at = bh
aG:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(w == 3) != 0 {
		goto aH
	}
aI:
	c7 = m.G1
	if c7 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dh = m.G1
	if dh == 1 {
		i = h
		j = o
		k = an
		l = 0
		goto a
	}
	c = bk
	goto t
ag:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(ap)))
	cD = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	f = cC
	v = cE
	a7 = cD
	goto ah
c:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = O
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(au))) = K
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = L
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	bk = 0
	goto g
ai:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	w = cL
	goto aj
ak:
	p = a7
	goto al
am:
	if p != 0 {
		y = v
		z = p
		goto e
	}
	if f&3 != 0 {
		y = v
		z = p
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if cO&31 != 12 {
		y = v
		z = p
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = a8 & -2
	ba = a9
	q = a8
	r = a9
	goto an
ao:
	aq = ba
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 17924592 {
		goto at
	}
	bb = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	if bb != 0 {
		aq = bb
		goto aK
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4019(m, r, 17924592)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		K = f
		L = q
		N = r
		O = 0
		goto c
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bd = f + 20
	if q&1 == 0 {
		goto aL
	}
	x = bd
aM:
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if be&1 == 0 {
		bg = x
		ar = q
		as = r
		goto ay
	}
	if be&64 != 0 {
		bh = x
		bi = q
		bj = r
		goto aE
	}
	bk = x
	goto g
aL:
	cU = *(*int32)(unsafe.Add(a, uint32(bd)))
	x = cU
	goto aM
av:
	m.StepsLeft = b - 1
	Fn4020(m, f, 16879315)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cW = m.G1
	if cW == bf {
		K = f
		L = y
		N = z
		O = bf
		goto c
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cZ = *(*int32)(unsafe.Add(a, _consts[15]))
	J = cZ
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16848438, 0)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		K = J
		L = ar
		N = as
		O = 2
		goto c
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	c4 = *(*int32)(unsafe.Add(a, _consts[16]))
	at = c4
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3993(m, at, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		K = at
		L = bi
		N = bj
		O = 3
		goto c
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bl = ao
	goto v
w:
	bm = di
	goto x
y:
	if h == 0 {
		goto aN
	}
	if h != 1 {
		D = h
		al = o
		goto f
	}
	bn = 2
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if bo == bn {
		av = bn
		goto h
	}
	P = bo >> 1
	dl = base.B2i32(P == 0)
	if P == 0 {
		aH = P
		aI = dl
		goto E
	}
	av = P
h:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = cb
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17013876
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&16 == bp {
		goto aO
	}
	bt = bp
	Q = bq
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bt
	ax = Q & 64
	if ax != 0 {
		b0 = ax
		aZ = Q
		goto W
	}
	ay = ax
	R = Q
	goto z
aN:
	av = 2
	goto h
aO:
	dm = m.G0
	br = 16
	aw = dm - br
	m.G0 = aw
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bs
	dn = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	m.StepsLeft = b - 1
	do = Fn8588(m, dn)
	a = m.M
	b = m.StepsLeft
	m.G0 = aw + br
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = base.B2i32(base.B2i32(do != 0) != 0)
	Q = dp
	goto aP
A:
	az = 0
	dr = m.G1
	if dr == 2 {
		goto aQ
	}
	aA = 917
	aB = d
	aC = 918
	S = d
	bu = az
	bv = az
aR:
	dC = m.G1
	if dC == 2 {
		goto aS
	}
	bw = az
aT:
	dJ = m.G1
	if dJ == 0 {
		goto aU
	}
	aE = bu
	aF = bv
aV:
	dL = m.G1
	by = 0
	if base.B2i32(dL == by)|base.B2i32(bw == by) != 0 {
		goto aW
	}
	bz = S
aX:
	dO = m.G1
	if dO == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = 1
	dY = m.G1
	if dY == bB {
		i = ay
		j = R
		k = c
		l = bB
		goto a
	}
	bC = bA
	goto B
aQ:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(s)))
	dx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aA = dw
	aB = dx
	aC = dy
	S = dz
	bu = dB
	bv = dA
	goto aR
aZ:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aE
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 24
	bA = 0
	goto i
aS:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bw = dI
	goto aT
aU:
	dK = m.G0
	aD = dK - 16
	m.G0 = aD
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bx
	aE = bx
	aF = aD
	goto aV
aW:
	m.StepsLeft = b - 1
	dM = Fn4149(m, aE, aA, aB, aC, S)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aZ
	}
	bz = dM
	goto aX
aY:
	m.G0 = aF + 16
	bA = bz
	goto i
C:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aG != 0 {
		a0 = aG
		b1 = R
		goto ac
	}
	bD = aG
	goto D
F:
	T = 0
	d1 = m.G1
	if d1 == 2 {
		goto a0
	}
	e = c
	bE = T
	bF = T
	bG = T
a1:
	ea = m.G1
	if ea == 2 {
		goto a2
	}
	A = T
a3:
	eh = m.G1
	if eh == 0 {
		goto a4
	}
	aJ = bE
	aK = bF
	B = bG
a5:
	ej = m.G1
	if ej == 0 {
		goto a6
	}
	aM = aJ
	aN = aK
a7:
	el = m.G1
	bK = 0
	if base.B2i32(el == bK)|base.B2i32(A == bK) != 0 {
		goto a8
	}
	aO = aM
a9:
	eo = m.G1
	if eo == 0 {
		goto ba
	}
	V = aO
	W = aN
bb:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(A == 1) != 0 {
		goto bc
	}
	bL = V
bd:
	eu = m.G1
	if eu == 0 {
		goto be
	}
	X = bL
	Y = W
bf:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(A == 2) != 0 {
		goto bg
	}
	aQ = X
bh:
	eB = m.G1
	if eB == 0 {
		goto bi
	}
	aR = e
	aS = aQ
bj:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(A == 3) != 0 {
		goto bk
	}
b:
	eH = m.G1
	if eH == 0 {
		goto bl
	}
j:
	eR = m.G1
	if eR == 1 {
		i = aH
		j = aI
		k = c
		l = 2
		goto a
	}
	goto G
a0:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 16
	d5 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	d7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	e = d6
	bE = d9
	bF = d7
	bG = d8
	goto a1
d:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ac
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = B
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	goto j
a2:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	A = eg
	goto a3
a4:
	ei = m.G0
	bH = ei - 16
	m.G0 = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = bI
	aK = base.B2i32(bI == 2)
	B = bH
	goto a5
a6:
	if aK != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ek = base.B2i32(bJ <= aL)
	if bJ <= aL {
		goto b
	}
	aM = ek
	aN = aL
	goto a7
a8:
	m.StepsLeft = b - 1
	em = Fn1353(m, e)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		Z = e
		aa = aM
		ab = aN
		ac = 0
		goto d
	}
	aO = em
	goto a9
ba:
	ep = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	eq = *(*int32)(unsafe.Add(a, _consts[17]))
	V = eq
	W = ep
	goto bb
bc:
	aP = 1
	m.StepsLeft = b - 1
	es = Fn8625(m, W, V, aP, B)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == aP {
		Z = e
		aa = V
		ab = W
		ac = aP
		goto d
	}
	bL = es
	goto bd
be:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ev&128 == 0 {
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, _consts[18]))
	ex = *(*int32)(unsafe.Add(a, uint32(e)+80))
	X = ex
	Y = ew
	goto bf
bg:
	m.StepsLeft = b - 1
	ez = Fn8734(m, X, Y)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		Z = e
		aa = X
		ab = Y
		ac = 2
		goto d
	}
	aQ = ez
	goto bh
bi:
	if aQ == 0 {
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, _consts[18]))
	eD = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aR = eD
	aS = eC
	goto bj
bk:
	bM = 0
	m.StepsLeft = b - 1
	eF = Fn8625(m, aR, aS, bM, bM)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		Z = aR
		aa = aS
		ab = Y
		ac = 3
		goto d
	}
	goto b
bl:
	m.G0 = B + 16
	goto j
H:
	eT = *(*int32)(unsafe.Add(a, _consts[18]))
	eU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ae = eU
	C = eT
	goto I
J:
	aT = 0
	eW = m.G1
	if eW == 2 {
		goto bm
	}
	aU = ae
	ag = C
	bN = aT
	bO = aT
bn:
	e5 = m.G1
	if e5 == 2 {
		goto bo
	}
	bP = aT
bp:
	fc = m.G1
	if fc == 0 {
		goto bq
	}
	aW = bN
	aX = bO
br:
	fe = m.G1
	bR = 0
	if base.B2i32(fe == bR)|base.B2i32(bP == bR) != 0 {
		goto bs
	}
	bT = ag
bt:
	fh = m.G1
	if fh == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fr = m.G1
	if fr == 1 {
		i = ae
		j = C
		k = c
		l = 3
		goto a
	}
	aY = bU
	goto K
bm:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 16
	e0 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(af)))
	e2 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aU = e1
	ag = e2
	bN = e4
	bO = e3
	goto bn
bv:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = bS
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aW
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 16
	bU = 0
	goto k
bo:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bP = fb
	goto bp
bq:
	fd = m.G0
	aV = fd - 16
	m.G0 = aV
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bQ
	aW = bQ
	aX = aV
	goto br
bs:
	bS = 0
	m.StepsLeft = b - 1
	ff = Fn8635(m, aW, aU, ag, bS)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto bv
	}
	bT = ff
	goto bt
bu:
	m.G0 = aX + 16
	bU = bT
	goto k
L:
	ai = aY
	goto M
N:
	if ai != 0 {
		bX = ai
		bY = C
		goto R
	}
	fu = *(*int32)(unsafe.Add(a, _consts[18]))
	fv = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aj = fv
	ak = fu
	goto O
P:
	bV = 0
	m.StepsLeft = b - 1
	fx = Fn8625(m, aj, ak, bV, bV)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		i = aj
		j = ak
		k = c
		l = 4
		goto a
	}
	bW = fx
	goto Q
S:
	m.G0 = d + 32
	m.StepsLeft = b
	return H
T:
	bZ = 1
	m.StepsLeft = b - 1
	Fn8601(m, D, 0, bZ)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == bZ {
		i = D
		j = al
		k = c
		l = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	fE = *(*int32)(unsafe.Add(a, _consts[16]))
	am = fE
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3993(m, am, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		i = am
		j = aZ
		k = c
		l = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	a1 = 0
	fJ = m.G1
	if fJ == 2 {
		goto bw
	}
	E = a0
	b3 = a1
bx:
	fQ = m.G1
	if fQ == 2 {
		goto by
	}
	a2 = a1
bz:
	fX = m.G1
	if fX == 0 {
		goto bA
	}
	F = b3
	b5 = a1
bB:
	fZ = m.G1
	if fZ == 0 {
		goto bC
	}
bD:
	f0 = m.G1
	b6 = 0
	if base.B2i32(f0 == b6)|base.B2i32(a2 == b6) != 0 {
		goto bE
	}
bF:
	f2 = m.G1
	if f2 == 0 {
		goto bG
	}
bH:
	f3 = m.G1
	if f3 == 0 {
		goto bI
	}
	a3 = F
bJ:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(a2 == 1) != 0 {
		goto bK
	}
bL:
	f7 = m.G1
	if f7 == 0 {
		goto bM
	}
bN:
	gh = m.G1
	if gh == 1 {
		i = a0
		j = b1
		k = c
		l = 7
		goto a
	}
	goto ae
bw:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 8
	fN = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(b2)))
	fP = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	E = fO
	b3 = fP
	goto bx
l:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = b9
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = E
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b8
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 8
	goto bN
by:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	a2 = fW
	goto bz
bA:
	fY = m.G0
	b4 = fY - 16
	m.G0 = b4
	F = b4
	b5 = base.B2i32(4294967287 < uint32(E-9))
	goto bB
bC:
	if b5 != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, F)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		b8 = F
		b9 = 0
		goto l
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.StepsLeft = b - 1
	f4 = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	a3 = f4
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn4142(m, a3, E)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	f6 = m.G1
	if f6 == b7 {
		b8 = a3
		b9 = b7
		goto l
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1742(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, ak, al, am, an, ao, f, ap, aq, ar, as, at, n, N, O, P int32
	var Q, au, av, aw, ax, ay, az, aA, g, aB, aC, R, S, aD, aE, b int32
	var o, E, h, aF, aG, aH, p, q, i, aI, T, F, aJ, aK, G, aL int32
	var r, aM, s, aN, aO, aP, aQ, H, aR, I, aS, t, u, J, aT, U int32
	var aU, aV, V, W, j, X, aW, Y, Z, v, aa, aX, aY, ab, aZ, w int32
	var x, a0, ac, a1, a2, K, a3, y, a4, a5, a6, a7, ad, a8, ae, L int32
	var z, a9, ba, bb, af, ag, k, ah, bc, ai, aj, d, bd, A, B, C int32
	var D, be, bf, bg, bh, bi, bj, l, bk, bl, bm int32
	e = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	n = l0
	N = e
	O = e
	P = e
	Q = e
d:
	au = m.G1
	if au == 2 {
		goto e
	}
	g = e
f:
	aB = m.G1
	if aB == 0 {
		goto g
	}
	b = N
	o = O
	E = P
	h = Q
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	p = n
	q = o
	i = E
j:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(g == T) != 0 {
		goto k
	}
	G = p
l:
	aL = m.G1
	if aL != 0 {
		goto m
	}
	r = base.B2i32(G == 0)
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	t = r
	u = q
	J = i
p:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	Z = t
	v = u
	aa = J
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	w = Z
	x = aa
v:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	K = w
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	L = K
	z = v
z:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	bb = m.G1
	if bb == 0 {
		goto C
	}
	aj = z
D:
	d = aj
a:
	bd = m.G1
	if bd == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = ap
	N = at
	O = aq
	P = ar
	Q = as
	goto d
b:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = D
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = h
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	m.StepsLeft = c
	return 0
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	g = aA
	goto f
g:
	aC = m.G0
	R = aC - 16
	m.G0 = R
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	b = S
	o = 0
	E = aE
	h = R
	goto h
i:
	if E != 0 {
		d = o
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+241)))
	if aG != 0 {
		d = o
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	p = aH
	q = 0
	i = h + 12
	goto j
k:
	F = 0
	m.StepsLeft = c - 1
	aJ = Fn1855(m, p, F, b, i, F, 542)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		A = p
		B = q
		C = i
		D = F
		goto b
	}
	G = aJ
	goto l
m:
	r = G
	goto n
o:
	if r != 0 {
		Z = r
		v = q
		aa = i
		goto t
	}
	s = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if aN != 0 {
		d = s
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if aO != 0 {
		d = s
		goto a
	}
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < aQ {
		goto F
	}
G:
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(H)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aR + 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aS = base.B2i32(I == H)
	if I == H {
		d = s
		goto a
	}
	t = I
	u = s
	J = aS
	goto p
F:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 1
	goto G
q:
	m.StepsLeft = c - 1
	Fn1725(m, t, 16779118, 0)
	a = m.M
	c = m.StepsLeft
	U = 1
	aU = m.G1
	if aU == U {
		A = t
		B = u
		C = J
		D = U
		goto b
	}
	goto r
s:
	V = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 7
	W = *(*int32)(unsafe.Add(a, uint32(V)+164))
	if W == 0 {
		d = u
		goto a
	}
	j = W
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 7
	X = 1
	aW = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aW + X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if Y != 0 {
		j = Y
		goto H
	}
	d = X
	goto a
u:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = ab
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	w = ab
	x = aZ
	goto v
w:
	ac = 0
	m.StepsLeft = c - 1
	a1 = Fn1746(m, w, x, ac, ac)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		A = w
		B = v
		C = x
		D = 2
		goto b
	}
	K = a1
	goto x
y:
	if K != 7 {
		d = v
		goto a
	}
	y = 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if a4 != 0 {
		d = y
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if a5 != 0 {
		d = y
		goto a
	}
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < a7 {
		goto I
	}
J:
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(ad)
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = a8 + 1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ae == ad {
		d = y
		goto a
	}
	L = ae
	z = y
	goto z
I:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 1
	goto J
A:
	m.StepsLeft = c - 1
	Fn1725(m, L, 16779118, 0)
	a = m.M
	c = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		A = L
		B = z
		C = x
		D = 3
		goto b
	}
	goto B
C:
	af = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 7
	ag = *(*int32)(unsafe.Add(a, uint32(af)+164))
	if ag == 0 {
		d = z
		goto a
	}
	k = ag
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 7
	ah = 1
	bc = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = bc + ah
	ai = *(*int32)(unsafe.Add(a, uint32(k)+164))
	if ai != 0 {
		k = ai
		goto K
	}
	aj = ah
	goto D
E:
	m.G0 = h + 16
	m.StepsLeft = c
	return d
}
func Fn1810(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, av, aw, ax, ay, az, s, aA, aB, aC, aD, aE, c, d, t, S int32
	var k, aF, aG, aH, aI, aJ, aK, aL, f, aM, aN, u, aO, aP, l, aQ int32
	var T, aR, U, F, aS, aT, V, aU, aV, aW, aX, aY, aZ, a0, n, o int32
	var a1, W, a2, X, a3, a4, a5, a6, a7, Y, y, z, a8, Z, a9, ba int32
	var bb, bc, bd, aa, be, bf, p, G, bg, bh, bi, bj, bk, bl, bm, H int32
	var bn, bo, ab, bp, v, ac, ad, bq, ae, br, bs, bt, bu, bv, I, bw int32
	var af, bx, e, J, by, bz, bA, bB, ag, bC, ah, K, bD, ai, bE, bF int32
	var aj, ak, w, bG, al, am, an, ao, bH, bI, bJ, bK, bL, bM, ap, bN int32
	var bO, bP, bQ, bR, L, N, bS, bT, A, bU, aq, bV, bW, ar, B, q int32
	var r, bX, O, bY, bZ, P, b0, b1, b2, b3, C, b4, b5, D, b6, b7 int32
	var b8, Q, b9, ca, cb, cc, cd, as, at, au, ce, cf, R, cg, ch, g int32
	var h, i, j, ci, cj, ck, cl, cm, cn, x, co, cp, cq int32
	_, _ = ca, cc
	E = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	c = l0
	d = l1
	t = l2
	S = E
	k = E
g:
	aF = m.G1
	if aF == 2 {
		goto h
	}
	f = E
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	u = S
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	l = u
m:
	aQ = m.G1
	if l != 0 {
		goto n
	}
	T = 1
o:
	if T != 0 {
		goto p
	}
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	n = l
	o = k
s:
	a1 = m.G1
	if t != 0 {
		goto t
	}
	W = 1
u:
	if W != 0 {
		goto v
	}
w:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
y:
	a7 = m.G1
	if a7 == 0 {
		goto z
	}
	y = n
	z = o
A:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 4) != 0 {
		goto B
	}
C:
	bR = m.G1
	if bR == 0 {
		B = c
		q = y
		r = z
		goto d
	}
	L = y
	N = z
D:
	bS = m.G1
	if bS == 0 {
		goto E
	}
	A = c
F:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 5) != 0 {
		goto G
	}
	ar = A
H:
	B = ar
	q = L
	r = N
d:
	bX = m.G1
	if bX != 0 {
		goto I
	}
	O = base.B2i32(d == 17927812)
J:
	bY = m.G1
	if bY == 0 {
		goto K
	}
	P = O
L:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
N:
	b2 = m.G1
	if b2 == 0 {
		goto O
	}
	C = P
P:
	b4 = m.G1
	if b4 == 0 {
		goto Q
	}
	D = C
R:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 7) != 0 {
		goto S
	}
	Q = D
T:
	b9 = m.G1
	if b9 == 0 {
		goto U
	}
	at = Q
V:
	au = at
W:
	ce = m.G1
	if ce == 0 {
		goto X
	}
	R = au
Y:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 8) != 0 {
		goto Z
	}
c:
	m.StepsLeft = b
	return
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aA
	d = aE
	t = aB
	S = aC
	k = aD
	goto g
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = j
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	m.StepsLeft = b
	return
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	f = aL
	goto i
j:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	u = aN
	goto k
l:
	switch u {
	case 0:
	default:
		L = u
		N = k
		goto D
	case 7:
		y = u
		z = k
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = aP
	goto m
n:
	T = aQ
	goto o
p:
	aR = m.G1
	U = 0
	if base.B2i32(aR == U)|base.B2i32(f == U) != 0 {
		goto aa
	}
ab:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 1) != 0 {
		goto ac
	}
ad:
	aV = m.G1
	if aV == 0 {
		B = c
		q = l
		r = k
		goto d
	}
	goto q
aa:
	F = 0
	m.StepsLeft = b - 1
	Fn1800(m, c, 17013876, F, 16, F)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		g = c
		h = l
		i = k
		j = F
		goto a
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1680(m, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	aU = m.G1
	if aU == V {
		g = c
		h = l
		i = k
		j = V
		goto a
	}
	goto ad
r:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(aX+l))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = a0
	o = aZ
	goto s
t:
	W = a1
	goto u
v:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 2) != 0 {
		goto ae
	}
af:
	a4 = m.G1
	if a4 == 0 {
		goto ag
	}
	goto w
ae:
	X = 1
	m.StepsLeft = b - 1
	Fn1800(m, c, o, n, X, -1)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == X {
		g = c
		h = n
		i = o
		j = 2
		goto a
	}
	goto af
ag:
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn1800(m, c, o, n, 16, 1149)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		g = c
		h = n
		i = o
		j = 3
		goto a
	}
	goto y
z:
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	B = c
	q = n
	r = o
	goto d
B:
	Z = 0
	a9 = m.G1
	if a9 == 2 {
		goto ah
	}
	p = c
	G = Z
ai:
	bg = m.G1
	if bg == 2 {
		goto aj
	}
	H = Z
ak:
	bn = m.G1
	bo = m.G1
	if bo != 0 {
		goto al
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+17)))
	v = ab
	ac = base.B2i32(bp&144 == 0)
am:
	if ac != 0 {
		goto an
	}
	ad = 1
ao:
	if ad != 0 {
		goto ap
	}
aq:
	bu = m.G1
	if bu == 0 {
		goto ar
	}
as:
	I = v
at:
	bw = m.G1
	if bw == 0 {
		goto au
	}
	e = p
	J = I
av:
	by = m.G1
	if by == 0 {
		goto aw
	}
	K = J
ax:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(H == 1) != 0 {
		goto ay
	}
az:
	bF = m.G1
	if bF == 0 {
		goto aA
	}
b:
	bQ = m.G1
	if bQ == 1 {
		g = c
		h = y
		i = z
		j = 4
		goto a
	}
	goto C
ah:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	p = be
	G = bf
	goto ai
e:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ao
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = am
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 8
	goto b
aj:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	H = bm
	goto ak
al:
	v = G
	ac = G
	goto am
an:
	ad = bn
	goto ao
ap:
	bq = m.G1
	ae = 0
	if base.B2i32(bq == ae)|base.B2i32(H == ae) != 0 {
		goto aB
	}
aC:
	bs = m.G1
	if bs == 0 {
		goto aD
	}
	goto aq
aB:
	m.StepsLeft = b - 1
	Fn1730(m, v)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		am = p
		an = v
		ao = 0
		goto e
	}
	goto aC
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	I = bt
	goto at
ar:
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(bv)
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 7
	af = *(*int32)(unsafe.Add(a, uint32(I)+20))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(af)+83)))
	e = af
	J = bx
	goto av
aw:
	if J != 0 {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if bz != 0 {
		goto b
	}
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < bB {
		goto aE
	}
aF:
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(ag)
	bC = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = bC + 1
	ah = *(*int32)(unsafe.Add(a, uint32(e)+288))
	if ah == ag {
		goto b
	}
	K = ah
	goto ax
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto aF
ay:
	m.StepsLeft = b - 1
	Fn1725(m, K, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bE = m.G1
	if bE == ai {
		am = e
		an = K
		ao = ai
		goto e
	}
	goto az
aA:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 7
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+164))
	if ak == 0 {
		goto b
	}
	w = ak
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 7
	bG = *(*int32)(unsafe.Add(a, uint32(w)+40))
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = bG + 1
	al = *(*int32)(unsafe.Add(a, uint32(w)+164))
	if al != 0 {
		w = al
		goto aG
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 18
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	A = bT
	goto F
G:
	aq = 1
	m.StepsLeft = b - 1
	bV = Fn1729(m, A, 16862758, -1, aq, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == aq {
		g = A
		h = L
		i = N
		j = 5
		goto a
	}
	ar = bV
	goto H
I:
	O = B
	goto J
K:
	if O != 0 {
		goto c
	}
	bZ = base.B2i32(t != 2)
	if t != 2 {
		goto c
	}
	P = bZ
	goto L
M:
	m.StepsLeft = b - 1
	Fn1680(m, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = P
		h = q
		i = r
		j = 6
		goto a
	}
	goto N
O:
	b3 = *(*int32)(unsafe.Add(a, _consts[19]))
	C = base.B2i32(b3 == 0)
	goto P
Q:
	if C != 0 {
		au = C
		goto W
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[20]))
	D = b5
	goto R
S:
	m.StepsLeft = b - 1
	b7 = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = D
		h = q
		i = r
		j = 7
		goto a
	}
	Q = b7
	goto T
U:
	ca = 18699368
	cb = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = cb - Q
	cc = 18699404
	cd = *(*int32)(unsafe.Add(a, _consts[22]))
	as = cd - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = as
	at = as
	goto V
X:
	cf = *(*int32)(unsafe.Add(a, _consts[23]))
	R = cf
	goto Y
Z:
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		g = R
		h = q
		i = r
		j = 8
		goto a
	}
	goto c
	goto c
}
func Fn1826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, aA, aB, aC, aD, aE, j, aF, aG, aH, aI, aJ, aK, aL, d, B int32
	var f, k, v, ae, C, aM, w, aN, aO, aP, aQ, aR, aS, aT, h, aU int32
	var af, aV, aW, D, aX, S, aY, l, c, i, aZ, a0, a1, ag, a2, T int32
	var a3, a4, ah, E, a5, a6, a7, F, a8, a9, ai, G, ba, bb, bc, aj int32
	var U, x, bd, ak, be, al, bf, V, am, bg, W, H, bh, bi, bj, an int32
	var I, g, bk, bl, ao, y, J, bm, bn, bo, bp, K, bq, X, br, bs int32
	var bt, bu, bv, ap, bw, bx, e, L, by, bz, bA, bB, bC, bD, bE, aq int32
	var bF, bG, N, ar, bH, bI, as, O, bJ, at, bK, Y, Z, aa, bL, au int32
	var bM, bN, av, bO, bP, bQ, bR, bS, bT, bU, bV, aw, bW, bX, bY, ab int32
	var bZ, ac, b0, ax, P, ad, Q, ay, az, b1, b2, b3, z, b4, n, o int32
	var p, q, r, s, t, b5, b6, b7, b8, b9, ca, u, cb, cc, cd int32
	var ce, A int64
	R = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	d = l0
	B = l1
	f = l2
	A = l3
	k = l4
	v = l5
	ae = R
	C = R
h:
	aM = m.G1
	if aM != 0 {
		goto i
	}
	w = B - 1
j:
	aN = m.G1
	if aN == 2 {
		goto k
	}
	h = R
l:
	aU = m.G1
	af = 0
	if base.B2i32(aU == af)|base.B2i32(h == af) != 0 {
		goto m
	}
	D = B
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	l = D
	c = w
	i = C
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
r:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	T = k
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	E = T
v:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	F = E
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	G = F
z:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	aj = G
B:
	U = f
	x = aj
e:
	bd = m.G1
	if bd == 0 {
		goto C
	}
	W = U
	H = x
D:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 4) != 0 {
		goto E
	}
	an = H
F:
	I = W
	g = an
c:
	bk = m.G1
	if bk == 0 {
		goto G
	}
	y = l
	J = I
H:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 5) != 0 {
		goto I
	}
J:
	bo = m.G1
	if bo == 0 {
		goto K
	}
	K = d
L:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(h == 6) != 0 {
		goto M
	}
	ac = K
N:
	b0 = m.G1
	if b0 == 0 {
		goto O
	}
	ax = ac
	P = y
	ad = J
	Q = g
	ay = c
	az = i
P:
	b1 = m.G1
	if base.B2i32(b1 == 0)&base.B2i32(4294967293 < uint32(Q-1)) != 0 {
		z = P
		goto b
	}
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(h == 7) != 0 {
		goto Q
	}
R:
	z = P
b:
	b4 = m.G1
	if b4 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 36
	aE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ce = *(*int64)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = aF
	B = aL
	f = aG
	A = ce
	k = aH
	v = aI
	ae = aJ
	C = aK
	goto h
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
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 36
	m.StepsLeft = b
	return 0
i:
	w = ae
	goto j
k:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	h = aT
	goto l
m:
	m.StepsLeft = b - 1
	aV = Fn1825(m, d, w)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		n = d
		o = B
		p = f
		q = k
		r = w
		s = C
		t = 0
		goto a
	}
	D = aV
	goto n
o:
	if D != 0 {
		ax = d
		P = D
		ad = f
		Q = k
		ay = w
		az = C
		goto P
	}
	S = 0
	if f == S {
		z = S
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+100))
	l = S
	c = aY + w*40
	i = v - 1
	goto p
q:
	switch i {
	case 0:
		G = k
		goto z
	default:
		E = k
		goto v
	case 15:
	}
	goto r
s:
	m.StepsLeft = b - 1
	a1 = Fn1801(m, c, f, A, k)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a2 = m.G1
	if a2 == ag {
		n = d
		o = l
		p = f
		q = k
		r = c
		s = i
		t = ag
		goto a
	}
	T = a1
	goto t
u:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	ah = a4 | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ah)
	U = ah
	x = T
	goto e
w:
	m.StepsLeft = b - 1
	a6 = Fn1729(m, c, f, A, v, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		n = d
		o = l
		p = f
		q = E
		r = c
		s = i
		t = 2
		goto a
	}
	F = a6
	goto x
y:
	if v != 0 {
		U = f
		x = F
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+80)))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ai)
	I = ai
	g = F
	goto c
A:
	m.StepsLeft = b - 1
	bb = Fn1801(m, c, f, A, G)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		n = d
		o = l
		p = f
		q = G
		r = c
		s = i
		t = 3
		goto a
	}
	aj = bb
	goto B
C:
	ak = base.B2i32(v == 0)
	if v == 0 {
		I = ak
		g = x
		goto c
	}
	if x != 0 {
		I = ak
		g = x
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(be)+80)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bf&2 == 0 {
		goto T
	}
	V = al & 255
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	bg = base.B2i32(V == am)
	if V == am {
		z = l
		goto b
	}
	W = bg
	H = V
	goto D
T:
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(al)
	m.StepsLeft = b
	return 0
E:
	m.StepsLeft = b - 1
	bi = Fn1803(m, c, H)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		n = d
		o = l
		p = W
		q = H
		r = c
		s = i
		t = 4
		goto a
	}
	an = bi
	goto F
G:
	bl = base.B2i32(g == 0)
	if g == 0 {
		z = l
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = g
	y = ao
	J = bl
	goto H
I:
	m.StepsLeft = b - 1
	Fn1732(m, y, g)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		n = d
		o = y
		p = J
		q = g
		r = c
		s = i
		t = 5
		goto a
	}
	goto J
K:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	K = bp
	goto L
M:
	X = 0
	br = m.G1
	if br == 2 {
		goto U
	}
	e = K
	L = g
V:
	by = m.G1
	if by == 2 {
		goto W
	}
	aq = X
X:
	bF = m.G1
	if bF == 0 {
		goto Y
	}
	N = X
	ar = X
Z:
	bH = m.G1
	if bH == 0 {
		goto aa
	}
	aa = L
ab:
	bL = m.G1
	au = 0
	if base.B2i32(bL == au)|base.B2i32(aq == au) != 0 {
		goto ac
	}
ad:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	av = aa
af:
	bO = m.G1
	if bO == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bZ = m.G1
	if bZ == 1 {
		n = K
		o = y
		p = J
		q = g
		r = c
		s = i
		t = 6
		goto a
	}
	ac = ab
	goto N
U:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(ap)))
	bx = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	e = bw
	L = bx
	goto V
ah:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = e
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = aa
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	ab = 0
	goto d
W:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aq = bE
	goto X
Y:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	N = bG
	ar = base.B2i32(L == 3082)
	goto Z
aa:
	if ar|N&255 == 0 {
		av = L
		goto af
	}
	bI = base.B2i32(N&255 == 0)
	if N&255 == 0 {
		Z = bI
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if as != 0 {
		Z = as
		goto f
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = O
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(O)
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+328))
	at = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = at
	if at == O {
		goto ai
	}
	Y = O
aj:
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(Y)
	Z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 7
	aa = Z
	goto ab
ai:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	Y = bK
	goto aj
ac:
	m.StepsLeft = b - 1
	Fn1732(m, e, 7)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto ah
	}
	goto ad
ae:
	ab = 7
	goto d
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+72))
	ab = av & bP
	goto d
O:
	m.StepsLeft = b
	return ac
Q:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		n = ax
		o = P
		p = ad
		q = Q
		r = ay
		s = az
		t = 7
		goto a
	}
	goto R
S:
	m.StepsLeft = b
	return z
}
func Fn1989(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, am, an, ao, ap, aq, p, ar, as, at, au, av, l, q, U, V int32
	var W, aw, ax, ay, az, aA, aB, aC, n, aD, aE, aF, aG, C, D, o int32
	var aH, X, Y, aI, aJ, e, aK, L, aL, r, E, aM, aN, d, aO, aP int32
	var h, aQ, Z, s, c, aR, f, aa, aS, g, aT, i, aU, aV, aW, ab int32
	var aX, j, aY, aZ, F, a0, a1, ac, a2, a3, ad, ae, G, a4, a5, N int32
	var a6, a7, a8, O, H, I, a9, k, J, K, ba, bb, bc, bd, P, Q int32
	var R, S, be, af, bf, t, bg, ag, T, ah, u, v, w, x, y, bh int32
	var bi, bj, bk, bl, bm, z, bn, bo, bp int32
	var bq, ai, br, aj, A, bs, ak, bt, bu, al, bv int64
	B = 0
	am = m.G1
	if am == 2 {
		goto f
	}
	l = l0
	q = l1
	U = B
	V = B
	W = B
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	n = B
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	C = U
	D = V
	o = W
k:
	aH = m.G1
	X = 0
	if base.B2i32(aH == X)|base.B2i32(n == X) != 0 {
		goto l
	}
	e = D
m:
	aK = m.G1
	if aK != 0 {
		goto n
	}
	L = base.B2i32(e == 0)
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	s = q
	c = L
q:
	aR = m.G1
	if aR|s == 0 {
		goto r
	}
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	j = o
t:
	aY = m.G1
	if aY == 0 {
		goto u
	}
	F = s
v:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	ac = F
y:
	a2 = m.G1
	if a2 == 0 {
		goto z
	}
	N = ac
A:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(n == 3) != 0 {
		goto B
	}
C:
	a8 = m.G1
	if a8 == 0 {
		t = j
		goto b
	}
	O = N
	H = e
	I = j
d:
	a9 = m.G1
	if a9 == 0 {
		goto D
	}
E:
	k = O
	J = H
	K = I
c:
	ba = m.G1
	if ba == 0 {
		goto F
	}
	P = k
	Q = c
	R = J
	S = K
G:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(n == 4) != 0 {
		goto H
	}
I:
	t = S
b:
	bg = m.G1
	if bg == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	au = *(*int32)(unsafe.Add(a, uint32(p)+16))
	av = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l = ar
	q = av
	U = as
	V = at
	W = au
	goto g
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = y
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 20
	m.StepsLeft = b
	return 0
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	n = aC
	goto i
j:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+228))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	aG = *(*int32)(unsafe.Add(a, _consts[24]))
	C = aF
	D = aG
	o = 0
	goto k
l:
	Y = 0
	m.StepsLeft = b - 1
	aI = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, C, q, Y)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		u = q
		v = C
		w = D
		x = o
		y = Y
		goto a
	}
	e = aI
	goto m
n:
	L = C
	goto o
p:
	if L != 0 {
		t = o
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+228))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM != 0 {
		goto K
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aN
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 48
	aP = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aO
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ == 0 {
		d = h
		goto L
	}
	bs = *(*int64)(unsafe.Add(a, uint32(r)+16))
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bs + ak
	bt = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bt + ak
	if h == 0 {
		t = o
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(h)+32))
	Z = h
	al = bu
M:
	s = base.B2i32(al != 1)
	c = Z
	goto q
K:
	bq = *(*int64)(unsafe.Add(a, uint32(r)+16))
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bq + ai
	br = *(*int64)(unsafe.Add(a, uint32(E)+32))
	aj = br + ai
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = aj
	Z = E
	al = aj
	goto M
r:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	aS = base.B2i32(aa&2 == 0)
	if aa&2 == 0 {
		k = f
		J = e
		K = aS
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c == aT {
		goto N
	}
O:
	i = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if i == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = g
	if g != 0 {
		O = f
		H = i
		I = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	k = f
	J = i
	K = g
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	goto O
Q:
	aU = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+41)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	k = f
	J = i
	K = g
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	if g == 0 {
		goto Q
	}
	O = f
	H = i
	I = g
	goto d
s:
	m.StepsLeft = b - 1
	aW = Fn1985(m, c)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aX = m.G1
	if aX == ab {
		u = s
		v = c
		w = e
		x = o
		y = ab
		goto a
	}
	j = aW
	goto t
u:
	if j != 0 {
		ac = s
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+216))
	F = aZ
	goto v
w:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		u = F
		v = c
		w = e
		x = j
		y = 2
		goto a
	}
	goto x
z:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	ad = 0
	ae = base.B2i32(a3&32 == ad)
	if ae != ad {
		N = ae
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+144))
	*(*int32)(unsafe.Add(a, uint32(G)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(G)+128))
	*(*int32)(unsafe.Add(a, uint32(G)+128)) = a5 - 1
	t = j
	goto b
B:
	m.StepsLeft = b - 1
	Fn1719(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		u = N
		v = c
		w = e
		x = j
		y = 3
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = H
	goto E
F:
	bv = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bv - 1
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, _consts[25]))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+52))
	P = bd
	Q = bb
	R = bc
	S = 0
	goto G
H:
	af = 1
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32, int32))(m, P, Q, af)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == af {
		u = P
		v = Q
		w = R
		x = S
		y = 4
		goto a
	}
	goto I
J:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if ag != 0 {
		goto R
	}
e:
	m.StepsLeft = b
	return t
R:
	T = ag
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = 1
	ah = *(*int32)(unsafe.Add(a, uint32(T)+48))
	if ah != 0 {
		T = ah
		goto S
	}
	goto e
	goto e
}
func Fn2014(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, Y, Z, aa, ab, ac, h, ad, ae, af, ag, ah, ai, b, n, K int32
	var L, N, q, aj, ak, al, am, an, ao, ap, r, aq, ar, O, as, s int32
	var t, g, at, P, Q, au, av, o, aw, u, ax, f, d, ay, i, az int32
	var v, aA, aB, aC, aD, w, x, y, aE, z, aF, R, S, T, aG, aH int32
	var aI, aJ, aK, A, B, C, D, aL, aM, aN, aO, U, j, e, aP, p int32
	var aQ, V, E, W, aR, aS, F, G, H, I, J, aT, aU, aV, aW, aX int32
	var aY, k, aZ, a0, a1 int32
	var a2, X, a3, a4 int64
	l = 0
	Y = m.G1
	if Y == 2 {
		goto g
	}
	b = l0
	n = l1
	K = l
	L = l
	N = l
	q = l
h:
	aj = m.G1
	if aj == 2 {
		goto i
	}
	r = l
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	s = K
	t = L
	g = N
l:
	at = m.G1
	P = 0
	if base.B2i32(at == P)|base.B2i32(r == P) != 0 {
		goto m
	}
	o = s
n:
	aw = m.G1
	if aw != 0 {
		goto o
	}
	u = base.B2i32(o == 0)
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	w = o
	x = u
	y = q
r:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
t:
	R = w
	S = x
	T = y
u:
	aG = m.G1
	if aG == 0 {
		goto v
	}
	A = R
	B = S
	C = g
	D = T
w:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(r == 2) != 0 {
		goto x
	}
y:
	aN = m.G1
	if aN == 0 {
		goto z
	}
A:
	m.StepsLeft = c
	return
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = ad
	n = ai
	K = ae
	L = af
	N = ag
	q = ah
	goto h
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = J
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = I
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 24
	m.StepsLeft = c
	return
i:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	r = ap
	goto j
k:
	ar = *(*int32)(unsafe.Add(a, _consts[24]))
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = *(*int32)(unsafe.Add(a, uint32(O)+52))
	s = as
	t = ar
	g = O
	goto l
m:
	Q = 0
	m.StepsLeft = c - 1
	au = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, s, n, Q)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == 1 {
		F = s
		G = t
		H = g
		I = q
		J = Q
		goto a
	}
	o = au
	goto n
o:
	u = t
	goto p
q:
	if u != 0 {
		R = o
		S = u
		T = q
		goto u
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	X = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a2 + X
	f = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a3 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = a3 + X
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if ay&2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+44))
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f == az {
		goto B
	}
C:
	v = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if v == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = i
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a4 - 1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aC = *(*int32)(unsafe.Add(a, _consts[25]))
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	w = aD
	x = aB
	y = aC
	goto r
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	goto C
c:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = v
	goto b
E:
	aA = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+41)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	if i == 0 {
		goto E
	}
	goto c
s:
	z = 1
	m.StepsLeft = c - 1
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, x, w, z)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == z {
		F = w
		G = x
		H = g
		I = y
		J = z
		goto a
	}
	goto t
v:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aK = *(*int32)(unsafe.Add(a, _consts[26]))
	A = aH
	B = aJ
	C = aI
	D = aK
	goto w
x:
	m.StepsLeft = c - 1
	m.T0[D].(func(*base.Module, int32, int32, int32, int32))(m, A, C, B, n)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		F = A
		G = B
		H = C
		I = D
		J = 2
		goto a
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	U = 10
	if aO&U == U {
		goto F
	}
G:
	goto A
F:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b == aP {
		goto H
	}
I:
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if p == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = j
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	W = p
K:
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = b
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	goto I
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if aR == 0 {
		goto e
	}
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+41)) = uint8(aS)
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = p
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	if E == V {
		goto f
	}
	W = E
	goto K
J:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	if j != 0 {
		goto d
	}
	aQ = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+41)) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	goto f
}
func Fn2169(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, Y, Z, aa, ab, ac, w, ad, ae, af, c, x, E, ag, ah, ai int32
	var aj, ak, al, am, d, an, ao, j, ap, F, aq, ar, G, as, H, I int32
	var k, h, at, au, l, av, aw, n, ax, ay, J, az, y, aA, aB, aC int32
	var aD, aE, K, L, N, aF, aG, o, aH, aI, O, aJ, P, Q, p, i int32
	var aK, aL, q, aM, aN, r, aO, aP, aQ, z, aR, aS, aT, aU, aV, R int32
	var S, T, aW, aX, s, aY, aZ, A, a0, U, a1, t, a2, a3, u, a4 int32
	var a5, a6, B, a7, a8, a9, ba, bb, V, W, X, bc, bd, C, be, bf int32
	var bg, e, f, g, bh, bi, bj, bk, bl, bm, D, bn, bo, bp int32
	_, _, _, _, _, _ = aB, aD, aS, aU, a8, ba
	v = 0
	Y = m.G1
	if Y == 2 {
		goto b
	}
	c = l0
	x = v
	E = v
c:
	ag = m.G1
	if ag == 2 {
		goto d
	}
	d = v
e:
	an = m.G1
	if an == 0 {
		goto f
	}
	j = E
g:
	ap = m.G1
	F = 0
	if base.B2i32(ap == F)|base.B2i32(d == F) != 0 {
		goto h
	}
	G = j
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	k = x
	h = G
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	l = k
m:
	av = m.G1
	if av == 0 {
		goto n
	}
	n = l
o:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	y = n
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	L = y
s:
	N = L
t:
	aF = m.G1
	if aF == 0 {
		goto u
	}
	o = N
v:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	O = o
y:
	aJ = m.G1
	if aJ == 0 {
		goto z
	}
	p = O
	i = h
A:
	aK = m.G1
	if aK == 0 {
		goto B
	}
	q = p
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	r = q
E:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	z = r
G:
	aR = m.G1
	if aR == 0 {
		goto H
	}
	S = z
I:
	T = S
J:
	aW = m.G1
	if aW == 0 {
		goto K
	}
	s = T
L:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
N:
	A = s
O:
	a0 = m.G1
	if a0 == 0 {
		goto P
	}
	t = i
Q:
	a2 = m.G1
	if a2 == 0 {
		goto R
	}
	u = t
S:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	B = u
U:
	a7 = m.G1
	if a7 == 0 {
		goto V
	}
	W = B
W:
	X = W
X:
	bc = m.G1
	if bc == 0 {
		goto Y
	}
	C = X
Z:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
ab:
	bg = m.G1
	if bg == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+8))
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = ad
	x = af
	E = ae
	goto c
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = g
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = f
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 12
	m.StepsLeft = b
	return 0
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	d = am
	goto e
f:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = ao
	goto g
h:
	m.StepsLeft = b - 1
	aq = Fn1720(m, j)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		e = x
		f = j
		g = 0
		goto a
	}
	G = aq
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = base.B2i32(I == H)
	h = I
	goto k
l:
	if k != 0 {
		O = k
		goto y
	}
	au = *(*int32)(unsafe.Add(a, _consts[19]))
	l = base.B2i32(au == 0)
	goto m
n:
	if l != 0 {
		N = l
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, _consts[20]))
	n = aw
	goto o
p:
	m.StepsLeft = b - 1
	ay = m.T0[n].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	J = 1
	az = m.G1
	if az == J {
		e = n
		f = h
		g = J
		goto a
	}
	y = ay
	goto q
r:
	aB = 18699368
	aC = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aC - y
	aD = 18699404
	aE = *(*int32)(unsafe.Add(a, _consts[22]))
	K = aE - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = K
	L = K
	goto s
u:
	aG = *(*int32)(unsafe.Add(a, _consts[23]))
	o = aG
	goto v
w:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		e = o
		f = h
		g = 2
		goto a
	}
	goto x
z:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = base.B2i32(Q == P)
	i = Q
	goto A
B:
	if p != 0 {
		A = p
		goto O
	}
	aL = *(*int32)(unsafe.Add(a, _consts[19]))
	q = base.B2i32(aL == 0)
	goto C
D:
	if q != 0 {
		T = q
		goto J
	}
	aN = *(*int32)(unsafe.Add(a, _consts[20]))
	r = aN
	goto E
F:
	m.StepsLeft = b - 1
	aP = m.T0[r].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		e = r
		f = i
		g = 3
		goto a
	}
	z = aP
	goto G
H:
	aS = 18699368
	aT = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aT - z
	aU = 18699404
	aV = *(*int32)(unsafe.Add(a, _consts[22]))
	R = aV - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = R
	S = R
	goto I
K:
	aX = *(*int32)(unsafe.Add(a, _consts[23]))
	s = aX
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		e = s
		f = i
		g = 4
		goto a
	}
	goto N
P:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	a1 = *(*int32)(unsafe.Add(a, _consts[19]))
	t = base.B2i32(a1 == U)
	goto Q
R:
	if t != 0 {
		X = t
		goto X
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[20]))
	u = a3
	goto S
T:
	m.StepsLeft = b - 1
	a5 = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		e = A
		f = u
		g = 5
		goto a
	}
	B = a5
	goto U
V:
	a8 = 18699368
	a9 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = a9 - B
	ba = 18699404
	bb = *(*int32)(unsafe.Add(a, _consts[22]))
	V = bb - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = V
	W = V
	goto W
Y:
	bd = *(*int32)(unsafe.Add(a, _consts[23]))
	C = bd
	goto Z
aa:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		e = A
		f = C
		g = 6
		goto a
	}
	goto ab
ac:
	m.StepsLeft = b
	return 0
}
func Fn2250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, T, U, V, W, X, h, Y, Z, aa, ab, ac, e, p, w, D int32
	var E, ad, ae, af, ag, ah, ai, aj, f, ak, al, x, am, F, i, g int32
	var an, G, ao, H, ap, aq, y, ar, I, as, at, q, au, av, r, aw int32
	var ax, J, ay, j, az, aA, aB, s, aC, aD, aE, d, aF, aG, t, aH int32
	var aI, aJ, z, aK, aL, aM, A, aN, aO, aP, B, aQ, K, L, aR, aS int32
	var u, aT, aU, aV, N, C, aW, c, aX, aY, aZ, k, l, n, a0, a1 int32
	var a2, a3, a4, a5, o, a6, a7, a8 int32
	var O, P, Q, R, S, a9 int64
	_, _ = aL, aO
	v = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	e = l0
	p = l1
	w = l2
	D = v
	E = v
f:
	ad = m.G1
	if ad == 2 {
		goto g
	}
	f = v
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	x = D
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	i = x
	g = E
l:
	an = m.G1
	if g != 0 {
		goto m
	}
	G = 1
n:
	if G != 0 {
		goto o
	}
	I = i
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	q = I
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	r = q
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	j = r
v:
	az = m.G1
	if az == 0 {
		goto w
	}
	s = g
x:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	d = j
z:
	aF = m.G1
	if aF == 0 {
		goto A
	}
	t = s
B:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	z = t
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
	K = d
	L = z
F:
	aR = m.G1
	if aR == 0 {
		goto G
	}
	u = K
H:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
	N = u
J:
	C = N
K:
	aW = m.G1
	if aW|C == 0 {
		goto a
	}
	c = C
d:
	aX = m.G1
	if aX == 0 {
		goto L
	}
a:
	aZ = m.G1
	if aZ == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = Y
	p = ac
	w = Z
	D = aa
	E = ab
	goto f
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = n
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
	m.StepsLeft = b
	return 0
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	f = aj
	goto h
i:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+242)))
	x = base.B2i32(al == 3)
	goto j
k:
	if x != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	i = F
	g = base.B2i32(F == 0)
	goto l
m:
	G = an
	goto n
o:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(f == H) != 0 {
		goto N
	}
	y = i
O:
	ar = m.G1
	if ar == 0 {
		C = y
		goto K
	}
	I = y
	goto p
N:
	m.StepsLeft = b - 1
	ap = Fn1684(m, i, 16)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		k = i
		l = g
		n = 0
		goto b
	}
	y = ap
	goto O
q:
	at = *(*int32)(unsafe.Add(a, _consts[19]))
	q = base.B2i32(at == 0)
	goto r
s:
	if q != 0 {
		K = q
		L = g
		goto F
	}
	av = *(*int32)(unsafe.Add(a, _consts[27]))
	r = av
	goto t
u:
	m.StepsLeft = b - 1
	ax = m.T0[r].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	J = 1
	ay = m.G1
	if ay == J {
		k = r
		l = g
		n = J
		goto b
	}
	j = ax
	goto v
w:
	aA = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(aA) <= 15 {
		goto P
	}
Q:
	O = *(*int64)(unsafe.Add(a, _consts[29]))
	if O <= 0 {
		goto c
	}
	P = base.I64_extend_i32_s(j)
	Q = int64(*(*uint32)(unsafe.Add(a, _consts[21])))
	if O-P <= Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
c:
	aB = *(*int32)(unsafe.Add(a, _consts[31]))
	s = aB
	goto x
P:
	*(*int32)(unsafe.Add(a, _consts[28])) = 16
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
	R = *(*int64)(unsafe.Add(a, _consts[32]))
	if R == 0 {
		goto c
	}
	if Q < R-P {
		goto c
	}
	goto a
y:
	m.StepsLeft = b - 1
	aD = m.T0[s].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		k = j
		l = s
		n = 2
		goto b
	}
	d = aD
	goto z
A:
	if d == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[20]))
	t = aG
	goto B
C:
	m.StepsLeft = b - 1
	aI = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		k = d
		l = t
		n = 3
		goto b
	}
	z = aI
	goto D
E:
	aL = 18699368
	aM = *(*int32)(unsafe.Add(a, _consts[21]))
	A = aM + z
	*(*int32)(unsafe.Add(a, _consts[21])) = A
	aN = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(aN) < uint32(A) {
		goto S
	}
T:
	aO = 18699404
	aP = *(*int32)(unsafe.Add(a, _consts[22]))
	B = aP + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = B
	aQ = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(B) <= uint32(aQ) {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = B
	c = d
	goto d
S:
	*(*int32)(unsafe.Add(a, _consts[33])) = A
	goto T
G:
	aS = *(*int32)(unsafe.Add(a, _consts[31]))
	u = aS
	goto H
I:
	m.StepsLeft = b - 1
	aU = m.T0[u].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		k = u
		l = L
		n = 4
		goto b
	}
	N = aU
	goto J
L:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	a9 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = a9
	aY = *(*int32)(unsafe.Add(a, uint32(e)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = c
	goto a
M:
	m.StepsLeft = b
	return p
}
func Fn2308(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, P, Q, R, S, T, f, U, V, W, X, Y, Z, e, u, l int32
	var B, C, D, aa, ab, ac, ad, ae, af, ag, g, ah, ai, E, aj, x int32
	var h, ak, al, F, am, b, n, an, G, ao, ap, c, aq, ar, as, at int32
	var au, y, H, av, i, aw, ax, I, ay, az, aA, j, aB, aC, aD, aE int32
	var aF, aG, aH, J, K, aI, aJ, aK, aL, aM, v, aN, aO, w, aP, aQ int32
	var aR, z, aS, aT, aU, aV, aW, L, N, O, aX, aY, A, aZ, a0, a1 int32
	var a2, a3, a4, o, p, q, r, s, a5, a6, a7, a8, a9, ba, k, bb int32
	var bc, bd int32
	_, _, _ = ax, aT, aV
	t = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	e = l0
	u = l1
	l = l2
	B = t
	C = t
	D = t
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	g = t
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	x = B
	h = D
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	b = x
	n = C
l:
	an = m.G1
	G = 0
	if base.B2i32(an == G)|base.B2i32(g == G) != 0 {
		goto m
	}
	c = l
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	i = u
p:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	az = m.G1
	if az == 0 {
		goto s
	}
	j = n
t:
	aB = m.G1
	aC = m.G1
	if aC != 0 {
		goto u
	}
	if j != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aD) <= uint32(c) {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if uint32(c) < uint32(aF) {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = c
c:
	a1 = m.G1
	if a1 == 0 {
		goto w
	}
b:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
y:
	m.StepsLeft = d
	return
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 24
	T = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = U
	u = Z
	l = V
	B = W
	C = X
	D = Y
	goto f
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = s
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = h
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 24
	m.StepsLeft = d
	return
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	g = ag
	goto h
i:
	ai = m.G0
	E = ai - 112
	m.G0 = E
	aj = *(*int32)(unsafe.Add(a, uint32(e)+40))
	x = aj
	h = E
	goto j
k:
	if x != 0 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+242)))
	if al != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = l
	b = F
	n = am
	goto l
m:
	m.StepsLeft = d - 1
	ao = Fn1740(m, b, u, l)
	a = m.M
	d = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		o = u
		p = l
		q = b
		r = n
		s = 0
		goto a
	}
	c = ao
	goto n
o:
	if c != 0 {
		at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
		au = at + 1
		*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(au)
		y = e + 204
		H = 100
		base.MemoryCopy(m, h, y, H)
		base.MemoryFill(m, y, int32(0), H)
		av = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = av | 2
		i = y
		goto p
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if ar == 0 {
		goto z
	}
A:
	as = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = as + 1
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 18
	goto A
q:
	m.StepsLeft = d - 1
	ax = Fn1876(m, e, c)
	a = m.M
	d = m.StepsLeft
	I = 1
	ay = m.G1
	if ay == I {
		o = i
		p = c
		q = b
		r = n
		s = I
		goto a
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	aA = *(*int32)(unsafe.Add(a, uint32(b)+380))
	j = base.B2i32(uint32(aA) <= uint32(c))
	goto t
u:
	J = j
B:
	if J != 0 {
		goto C
	}
	K = 1
D:
	if K != 0 {
		goto E
	}
F:
	aL = m.G1
	if aL == 0 {
		goto G
	}
	v = b
H:
	aN = m.G1
	if aN == 0 {
		goto I
	}
	w = v
J:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	z = w
L:
	aS = m.G1
	if aS == 0 {
		goto M
	}
	N = z
N:
	O = N
O:
	aX = m.G1
	if aX == 0 {
		goto P
	}
	A = O
Q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
S:
	goto c
d:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+552))
	J = base.B2i32(aH == 0)
	goto B
v:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c
	goto c
C:
	K = aB
	goto D
E:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(g == 2) != 0 {
		goto T
	}
U:
	aK = m.G1
	if aK == 0 {
		goto c
	}
	goto F
T:
	m.StepsLeft = d - 1
	Fn1663(m, b, c)
	a = m.M
	d = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		o = i
		p = c
		q = b
		r = j
		s = 2
		goto a
	}
	goto U
G:
	aM = *(*int32)(unsafe.Add(a, _consts[19]))
	v = base.B2i32(aM == 0)
	goto H
I:
	if v != 0 {
		O = v
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, _consts[20]))
	w = aO
	goto J
K:
	m.StepsLeft = d - 1
	aQ = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		o = i
		p = c
		q = w
		r = j
		s = 3
		goto a
	}
	z = aQ
	goto L
M:
	aT = 18699368
	aU = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aU - z
	aV = 18699404
	aW = *(*int32)(unsafe.Add(a, _consts[22]))
	L = aW - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = L
	N = L
	goto N
P:
	aY = *(*int32)(unsafe.Add(a, _consts[23]))
	A = aY
	goto Q
R:
	m.StepsLeft = d - 1
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	d = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		o = i
		p = c
		q = A
		r = j
		s = 4
		goto a
	}
	goto S
w:
	base.MemoryCopy(m, i, h, int32(100))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	a3 = a2 - 1
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(a3)
	goto b
x:
	m.G0 = h + 112
	goto y
}
func Fn2315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ay, az, aA, aB, aC, e, aD, aE, aF, aG, aH, aI, aJ, aK, f int32
	var c, S, T, U, V, l, W, aL, aM, aN, aO, aP, aQ, aR, n, aS int32
	var aT, X, aU, aV, Y, Z, aa, z, ab, ac, ad, ae, af, A, aW, aX int32
	var o, B, j, p, q, k, aY, ag, ah, aZ, a0, d, a1, ai, r, i int32
	var a2, C, aj, D, ak, al, E, s, a3, am, a4, F, t, a5, a6, a7 int32
	var G, a8, a9, ba, H, bb, I, an, u, bc, v, w, x, ao, bd, be int32
	var ap, aq, ar, as, at, au, av, y, aw, bf, bg, bh, bi, bj, J, bk int32
	var ax, K, bl, L, N, O, P, Q, R, bm, bn, bo, bp, bq, br, g int32
	var bs, bt, bu int32
	h = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	f = l0
	c = l1
	S = h
	T = h
	U = h
	V = h
	l = h
	W = h
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	n = h
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	o = S
	B = T
	j = U
	p = V
	q = l
	k = W
j:
	aY = m.G1
	ag = 0
	if base.B2i32(aY == ag)|base.B2i32(n == ag) != 0 {
		goto k
	}
	d = p
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	r = o
	i = B
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	E = r
	s = q
p:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	F = E
	t = s
b:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	G = F
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
	H = G
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	au = H
	av = i
	y = j
	aw = t
x:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
z:
	bh = m.G1
	if bh == 0 {
		goto A
	}
	J = y
c:
	bk = m.G1
	if bk != 0 {
		goto B
	}
	ax = d
C:
	K = ax
d:
	bl = m.G1
	if bl == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 32
	aC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aD
	c = aK
	S = aE
	T = aF
	U = aG
	V = aH
	l = aI
	W = aJ
	goto f
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = R
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = k
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 32
	m.StepsLeft = b
	return 0
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	n = aR
	goto h
i:
	aT = m.G0
	X = aT - 16
	m.G0 = X
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if aU&1 != 0 {
		goto E
	}
	af = l
	A = c + 52
F:
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = aW
	B = A
	j = 0
	p = aX
	q = af
	k = X
	goto j
E:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Z == 0 {
		goto G
	}
	aa = -1
	z = Y + 12
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = aa + 1
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if Z != ac {
		aa = ab
		z = z + 16
		goto H
	}
	ad = ab
	ae = ac
I:
	af = ae
	A = Y + ad<<4
	goto F
G:
	ad = -32768
	ae = l
	goto I
k:
	ah = 0
	m.StepsLeft = b - 1
	aZ = Fn1840(m, f, ah, p, o)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		L = o
		N = B
		O = j
		P = p
		Q = q
		R = ah
		goto a
	}
	d = aZ
	goto l
m:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = base.B2i32(ai == 0)
	i = ai
	goto n
o:
	if r != 0 {
		F = r
		t = q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(C)+552))
	if aj == 0 {
		goto J
	}
	al = aj
K:
	E = al
	s = C
	goto p
J:
	D = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ak = D - 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ak
	if ak != 0 {
		F = D
		t = C
		goto b
	}
	al = D
	goto K
q:
	m.StepsLeft = b - 1
	Fn1660(m, s, i)
	a = m.M
	b = m.StepsLeft
	am = 1
	a4 = m.G1
	if a4 == am {
		L = E
		N = i
		O = j
		P = d
		Q = s
		R = am
		goto a
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+21)))
	a7 = a6 | 1024
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(a7)
	G = base.B2i32(d == 0)
	goto t
u:
	if G != 0 {
		K = j
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a9 + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	H = base.B2i32(ba&2 == 0)
	goto v
w:
	if H != 0 {
		J = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+40))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if an != 0 {
		goto L
	}
	ar = i
	as = t
M:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	au = I
	av = ar
	y = at
	aw = as
	goto x
L:
	u = an
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	v = I
	w = bc
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if x == ao {
		goto P
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[35]))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[35]))))
	if bd != be {
		goto Q
	}
R:
	ap = 1
	v = v + ap
	w = w + ap
	goto O
S:
	ar = v
	as = x
	goto M
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aq != 0 {
		u = aq
		goto N
	}
	goto S
P:
	if x != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	J = w
	goto c
y:
	m.StepsLeft = b - 1
	Fn1725(m, f, 16815234, k)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		L = au
		N = av
		O = y
		P = d
		Q = aw
		R = 2
		goto a
	}
	goto z
A:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	bj = bi | 256
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(bj)
	K = y
	goto d
B:
	ax = J
	goto C
D:
	m.G0 = k + 16
	m.StepsLeft = b
	return K
}
func Fn2480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ak, al, am, an, ao, f, ap, aq, ar, as, at, au, av, e, s int32
	var k, R, S, T, U, aw, ax, ay, az, aA, aB, aC, l, aD, aE, V int32
	var W, X, n, G, aF, H, aG, aH, o, aI, aJ, aK, t, u, d, c int32
	var I, Y, aL, J, aM, v, aN, Z, aO, aP, aa, K, aQ, aR, ab, L int32
	var N, aS, ac, w, p, x, aT, aU, ad, aV, y, aW, g, O, ae, aX int32
	var af, aY, z, q, j, aZ, a0, r, a1, ag, a2, a3, a4, a5, a6, a7 int32
	var P, a8, a9, ba, ah, bb, bc, A, B, C, D, E, F, bd, be, bf int32
	var bg, bh, bi, h, bj, bk, bl int32
	var ai, Q int64
	var aj float64
	i = 0
	ak = m.G1
	if ak == 2 {
		goto g
	}
	e = l0
	s = l1
	k = l2
	R = i
	S = i
	T = i
	U = i
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	l = i
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	t = s
	u = R
	d = S
	c = T
	I = U
	Y = i
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	v = u
n:
	aN = m.G1
	Z = 0
	if base.B2i32(aN == Z)|base.B2i32(l == Z) != 0 {
		goto o
	}
	aa = v
p:
	K = aa
f:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	L = k
	N = K
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	w = t
	p = L
	x = N
t:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	y = x
v:
	aW = m.G1
	if aW == 0 {
		goto w
	}
	z = w
	q = p
	j = d
x:
	aZ = m.G1
	if aZ == 0 {
		goto y
	}
	r = e
z:
	a1 = m.G1
	if r != 0 {
		goto A
	}
	ag = 1
B:
	if ag != 0 {
		goto C
	}
D:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
F:
	a7 = m.G1
	if a7 == 0 {
		goto a
	}
	P = r
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
a:
	bc = m.G1
	if bc == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+20))
	au = *(*int32)(unsafe.Add(a, uint32(f)+24))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = ap
	s = av
	k = aq
	R = as
	S = ar
	T = at
	U = au
	goto h
b:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = F
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = I
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 28
	m.StepsLeft = b
	return
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	l = aC
	goto j
k:
	aE = m.G0
	V = aE - 32
	m.G0 = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	n = 0
	G = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	if G == n {
		o = n
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+43)))
	if aF != 0 {
		o = n
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if H == 0 {
		o = n
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if aG < G {
		o = n
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(G<<4+H-8)))
	o = aH
c:
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+388))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(X)+80)))
	t = aK
	u = W
	d = o
	c = V
	I = X
	Y = base.B2i32(aJ == 0)
	goto l
m:
	if Y != 0 {
		K = u
		goto f
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1187
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	aM = base.B2i32(d == J)
	if d == J {
		K = aM
		goto f
	}
	v = c + 4
	goto n
o:
	m.StepsLeft = b - 1
	aO = Fn1844(m, v, d)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		A = e
		B = t
		C = k
		D = v
		E = d
		F = 0
		goto b
	}
	aa = aO
	goto p
q:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	L = aR
	N = base.B2i32(d == ab)
	goto r
s:
	if N != 0 {
		goto a
	}
	ac = 255
	w = t & ac
	p = L & ac
	x = c + 4
	goto t
u:
	m.StepsLeft = b - 1
	aU = Fn1883(m, I, d, w, p, x)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aV = m.G1
	if aV == ad {
		A = e
		B = w
		C = p
		D = x
		E = d
		F = ad
		goto b
	}
	y = aU
	goto v
w:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p != 69 {
		goto d
	}
	if y != 0 {
		goto d
	}
	if g == 0 {
		goto d
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if O&4 == 0 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(g)))
	if 18446462598732840959 < uint64(Q-140737488355328) {
		goto e
	}
	ae = 8
	aX = O&62016 | ae
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aX)
	if O&ae != 0 {
		goto K
	}
	aj = base.F64_convert_i64_s(Q)
L:
	*(*float64)(unsafe.Add(a, uint32(g))) = aj
e:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(af)+83)))
	z = base.B2i32(aY == 0)
	q = af
	j = g
	goto x
d:
	if g == 0 {
		goto a
	}
	goto e
K:
	aj = base.F64_reinterpret_i64(Q)
	goto L
y:
	if z != 0 {
		P = e
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+552))
	r = a0
	goto z
A:
	ag = a1
	goto B
C:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(l == 2) != 0 {
		goto M
	}
N:
	a4 = m.G1
	if a4 == 0 {
		goto a
	}
	goto D
M:
	m.StepsLeft = b - 1
	Fn1787(m, j)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		A = r
		B = z
		C = q
		D = y
		E = j
		F = 2
		goto b
	}
	goto N
E:
	m.StepsLeft = b - 1
	Fn2021(m, q, j)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		A = r
		B = z
		C = q
		D = y
		E = j
		F = 3
		goto b
	}
	goto F
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+104))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+108))
	ah = a9 + ba*20
	*(*int32)(unsafe.Add(a, uint32(ah-4))) = j
	bb = 245
	*(*uint8)(unsafe.Add(a, uint32(ah-19))) = uint8(bb)
	goto a
I:
	m.G0 = c + 32
	goto J
}
func Fn2764(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, av, aw, ax, ay, az, d, aA, aB, aC, aD, aE, aF, e, ab, L int32
	var x, k, l, aG, aH, aI, aJ, aK, aL, aM, j, aN, y, aO, z, ac int32
	var N, A, aP, ad, aQ, B, n, aR, aS, aT, ae, aU, c, aV, C, O int32
	var aW, D, P, aX, E, af, Q, F, aY, aZ, R, G, a0, S, a1, a2 int32
	var ag, T, g, H, a3, U, V, o, W, a4, ah, a5, ai, aj, ak, a6 int32
	var I, J, a7, a8, K, a9, ba, bb, X, bc, bd, be, bf, bg, al, am int32
	var an, ao, bh, bi, Y, bj, bk, bl, p, q, r, s, t, u, bm, bn int32
	var bo, bp, bq, br, f, bs, bt, bu int32
	var ap, bv, bw, aq, ar, Z, as, at, au, aa, v, h, w int64
	_, _ = bd, bf
	i = 0
	ap = 0
	av = m.G1
	if av == 2 {
		goto g
	}
	e = l0
	ab = i
	L = i
	x = i
	k = i
	l = i
	aq = ap
	ar = ap
h:
	aG = m.G1
	if aG == 2 {
		goto i
	}
	j = i
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	y = ab
	aa = aq
	v = ar
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	N = y
	A = L
n:
	aP = m.G1
	ad = 0
	if base.B2i32(aP == ad)|base.B2i32(j == ad) != 0 {
		goto o
	}
p:
	B = N
	n = A
b:
	aR = m.G1
	if aR != 0 {
		goto q
	}
	h = v << 2
r:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	c = x
t:
	aV = m.G1
	if aV == 0 {
		goto u
	}
	D = B
	P = n
v:
	aX = m.G1
	if aX == 0 {
		goto w
	}
	Q = D
	F = P
x:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	R = Q
	G = F
c:
	a0 = m.G1
	if a0 != 0 {
		goto A
	}
	S = base.B2i32(c == 0)
B:
	a1 = m.G1
	if a1 == 0 {
		goto C
	}
	T = S
	g = k
	H = l
D:
	a3 = m.G1
	if a3 == 0 {
		goto E
	}
	I = T
	J = G
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	K = I
H:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
	X = J
J:
	bc = m.G1
	if bc == 0 {
		goto K
	}
	am = K
L:
	an = am
	ao = X
M:
	bh = m.G1
	if bh == 0 {
		goto N
	}
	Y = an
O:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(j == 4) != 0 {
		goto P
	}
d:
	bl = m.G1
	if bl == 0 {
		goto Q
	}
e:
	m.StepsLeft = b
	return
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 40
	az = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int64)(unsafe.Add(a, uint32(d)+12))
	bw = *(*int64)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = aA
	ab = aB
	L = aF
	x = aC
	k = aD
	l = aE
	aq = bv
	ar = bw
	goto h
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = u
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = t
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 40
	m.StepsLeft = b
	return
i:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	j = aM
	goto j
k:
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(e)+52)))
	as = Z << 1
	at = 256
	if uint64(at) < uint64(as) {
		goto R
	}
	au = at
S:
	y = base.B2i32(Z == 0)
	aa = Z
	v = au
	goto l
R:
	au = as
	goto S
m:
	if y != 0 {
		B = y
		n = L
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[36]))
	ac = base.B2i32(z == 0)
	if z == 0 {
		B = ac
		n = z
		goto b
	}
	N = ac
	A = z
	goto n
o:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		p = N
		q = A
		r = x
		s = k
		t = l
		w = aa
		u = 0
		goto a
	}
	goto p
q:
	h = aa
	goto r
s:
	m.StepsLeft = b - 1
	aT = Fn1669(m, h)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aU = m.G1
	if aU == ae {
		p = B
		q = n
		r = x
		s = k
		t = l
		w = h
		u = ae
		goto a
	}
	c = aT
	goto t
u:
	if c == 0 {
		O = n
		goto f
	}
	C = base.I32_wrap_i64(h)
	if C == 0 {
		O = C
		goto f
	}
	base.MemoryFill(m, c, int32(0), C)
	O = C
f:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+52))
	D = base.B2i32(aW == 0)
	P = O
	goto v
w:
	if D != 0 {
		R = D
		G = P
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[37]))
	af = base.B2i32(E == 0)
	if E == 0 {
		R = af
		G = E
		goto c
	}
	Q = af
	F = E
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		p = Q
		q = F
		r = c
		s = k
		t = l
		w = h
		u = 2
		goto a
	}
	goto z
A:
	S = R
	goto B
C:
	if S != 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+52))
	T = base.B2i32(ag == 0)
	g = a2
	H = ag
	goto D
E:
	if T == 0 {
		goto T
	}
	if g == 0 {
		goto d
	}
	ak = G
U:
	a6 = *(*int32)(unsafe.Add(a, _consts[19]))
	I = base.B2i32(a6 == 0)
	J = ak
	goto F
T:
	U = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+U<<2)))
	if V != 0 {
		goto W
	}
	ai = V
X:
	aj = U + 1
	if H != aj {
		U = aj
		goto V
	}
	ak = ai
	goto U
W:
	o = V
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = c + (base.I32_wrap_i64(v)-1)&a4<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(ah))) = o
	if W != 0 {
		o = W
		goto Y
	}
	ai = W
	goto X
G:
	if I != 0 {
		an = I
		ao = J
		goto M
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[20]))
	K = a8
	goto H
I:
	m.StepsLeft = b - 1
	ba = m.T0[K].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		p = K
		q = J
		r = c
		s = g
		t = H
		w = h
		u = 3
		goto a
	}
	X = ba
	goto J
K:
	bd = 18699368
	be = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = be - X
	bf = 18699404
	bg = *(*int32)(unsafe.Add(a, _consts[22]))
	al = bg - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = al
	am = al
	goto L
N:
	bi = *(*int32)(unsafe.Add(a, _consts[23]))
	Y = bi
	goto O
P:
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		p = Y
		q = ao
		r = c
		s = g
		t = H
		w = h
		u = 4
		goto a
	}
	goto d
Q:
	*(*uint32)(unsafe.Add(a, uint32(e)+52)) = uint32(v)
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = c
	goto e
}
func Fn2840(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aD, aE, aF, aG, aH, f, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var c, ag, ah, ai, aj, D, k, ak, al, aR, aS, aT, aU, aV, aW, aX int32
	var r, aY, aZ, am, a0, an, a1, h, s, i, l, t, a2, j, a3, u int32
	var a4, v, ao, w, a5, n, o, x, ap, aq, ar, a6, as, at, au, E int32
	var F, G, av, H, a7, I, J, K, y, L, N, O, P, Q, R, a8 int32
	var aw, a9, ba, S, T, d, U, V, bb, bc, bd, be, ax, ay, bf, z int32
	var p, A, B, C, bg, bh, az, bi, q, bj, aA, bk, bl, aB, bm, bn int32
	var aC, W, bo, bp, X, bq, Y, br, Z, aa, ab, ac, ad, ae, af, bs int32
	var bt, bu, bv, bw, bx, g, by, bz, bA int32
	e = 0
	aD = m.G1
	if aD == 2 {
		goto i
	}
	c = l0
	ag = e
	ah = e
	ai = e
	aj = e
	D = e
	k = e
	ak = e
	al = e
j:
	aR = m.G1
	if aR == 2 {
		goto k
	}
	r = e
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	h = ag
	s = ah
	i = aj
	l = ak
	t = al
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	N = h
	O = s
	P = ai
	Q = D
	R = k
p:
	a8 = m.G1
	aw = 0
	if base.B2i32(a8 == aw)|base.B2i32(r == aw) != 0 {
		goto q
	}
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	S = N
	T = O
	d = P
	U = Q
	V = R
c:
	bb = m.G1
	if bb == 0 {
		goto t
	}
	z = S
	p = T
	A = i
	B = U
	C = V
u:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
	q = z
w:
	bj = m.G1
	if bj == 0 {
		goto x
	}
y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(r == 2) != 0 {
		goto z
	}
A:
	X = q
d:
	bq = m.G1
	if bq == 0 {
		goto B
	}
C:
	Y = X
e:
	br = m.G1
	if br == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 36
	aH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aI
	ag = aQ
	ah = aJ
	ai = aK
	aj = aL
	D = aP
	k = aM
	ak = aN
	al = aO
	goto j
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = af
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = t
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 36
	m.StepsLeft = b
	return 0
k:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	r = aX
	goto l
m:
	aZ = m.G0
	am = aZ - 16
	m.G0 = am
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	an = *(*int32)(unsafe.Add(a, uint32(c)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = a1
	s = base.B2i32(an == 0)
	i = a0
	l = am
	t = an
	goto n
o:
	if s != 0 {
		G = s
		av = D
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	a3 = base.B2i32(j == 0)
	if j == 0 {
		G = a3
		av = j
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+44))
	a4 = base.B2i32(u == 0)
	if u == 0 {
		I = h
		J = a4
		K = u
		y = j
		L = k
		goto b
	}
	v = u
	ao = k
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	a5 = base.B2i32(w == 0)
	if w == 0 {
		at = w
		au = a5
		E = ao
		goto g
	}
	n = w
	o = j
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x == ap {
		goto G
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[35]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[35]))))
	a6 = base.B2i32(aq != ar)
	if aq != ar {
		at = n
		au = o
		E = a6
		goto g
	}
H:
	as = 1
	n = n + as
	o = o + as
	goto F
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	N = I
	O = J
	P = K
	Q = y
	R = L
	goto p
f:
	H = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if H != 0 {
		S = h
		T = G
		d = H
		U = av
		V = k
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	I = h
	J = G
	K = H
	y = a7
	L = k
	goto b
I:
	I = at
	J = au
	K = F
	y = j
	L = E
	goto b
g:
	F = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if F != 0 {
		v = F
		ao = E
		goto E
	}
	goto I
G:
	if x != 0 {
		goto H
	}
	S = n
	T = o
	d = v
	U = j
	V = x
	goto c
q:
	m.StepsLeft = b - 1
	Fn2848(m, c, 16816124, l)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		Z = N
		aa = O
		ab = P
		ac = i
		ad = Q
		ae = R
		af = 0
		goto a
	}
	goto r
s:
	X = 1
	goto d
t:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bc != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d + 12
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = be
K:
	if i != 0 {
		goto L
	}
	ay = 0
M:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = ax
	p = c + 76
	A = t - base.B2i32(t != 0)
	B = bf
	C = ay
	goto u
J:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d + 24
	bd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ax = bd
	goto K
L:
	ay = i + 4
	goto M
v:
	m.StepsLeft = b - 1
	bh = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, C, A, p)
	a = m.M
	b = m.StepsLeft
	az = 1
	bi = m.G1
	if bi == az {
		Z = z
		aa = p
		ab = d
		ac = A
		ad = B
		ae = C
		af = az
		goto a
	}
	q = bh
	goto w
x:
	switch q {
	case 0:
		goto N
	default:
	case 7:
		X = q
		goto d
	}
	goto y
N:
	aA = 0
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk != 0 {
		Y = aA
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bl != 1280 {
		W = 0
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if bm != 0 {
		W = 0
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bn != 0 {
		goto O
	}
	aC = 66
P:
	W = aC
h:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = W
	Y = aA
	goto e
O:
	aC = 65
	goto P
z:
	m.StepsLeft = b - 1
	Fn2848(m, c, 16820710, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		Z = q
		aa = p
		ab = d
		ac = A
		ad = B
		ae = C
		af = 2
		goto a
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 0
	goto C
D:
	m.G0 = l + 16
	m.StepsLeft = b
	return Y
}
func Fn2841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aH, aI, aJ, aK, aL, c, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, n, K, o, p, aa, ab, ac, L, ad, N, ae, af, aY int32
	var aZ, a0, a1, a2, a3, a4, O, a5, ag, P, ah, y, Q, ai, a6, a7 int32
	var R, a8, aj, a9, S, z, f, T, A, u, B, C, ba, ak, bb, bc int32
	var v, bd, al, U, am, be, an, ao, ap, V, aq, w, i, bf, bg, ar int32
	var W, g, bh, j, x, X, D, bi, bj, E, bk, as, q, at, bl, Y int32
	var F, G, Z, bm, bn, au, bo, av, bp, bq, aw, r, s, e, k, br int32
	var ax, bs, H, bt, ay, az, aA, aB, aC, aD, aE, bu, bv, bw, bx, by int32
	var bz, d, bA, bB, bC int32
	var bD, aF, bE, I, l, bF, J, t, aG int64
	h = 0
	aH = m.G1
	if aH == 2 {
		goto e
	}
	n = l0
	K = l1
	o = l2
	p = l3
	aa = l4
	ab = h
	ac = h
	L = h
	ad = h
	N = h
	ae = h
	af = h
	aF = 0
f:
	aY = m.G1
	if aY == 2 {
		goto g
	}
	O = h
h:
	a5 = m.G1
	if a5 == 0 {
		goto i
	}
	S = n
	z = K
	f = aa
	T = ab
	A = ac
	u = ad
	B = ae
	C = af
	I = aF
j:
	ba = m.G1
	ak = 0
	if base.B2i32(ba == ak)|base.B2i32(O == ak) != 0 {
		goto k
	}
	v = T
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	U = S
	am = N
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	an = L
p:
	ao = U
	ap = z
	V = p
	aq = v
	w = an
	i = am
	l = I
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = m.G1
	if bf == 0 {
		goto r
	}
	W = ao
	g = ap
s:
	bh = m.G1
	if bh == 0 {
		goto t
	}
	Y = W
	F = g
	G = V
	Z = aq
	J = l
u:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(O == 1) != 0 {
		goto v
	}
	av = Z
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	aw = i
y:
	r = F
	s = G
	e = av
	k = aw
	t = J
a:
	br = m.G1
	if br == 0 {
		goto z
	}
A:
	H = e
b:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 56
	aL = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bD = *(*int64)(unsafe.Add(a, uint32(c)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = aM
	K = aX
	o = aN
	p = aO
	aa = aP
	ab = aQ
	ac = aR
	L = aS
	ad = aT
	N = aU
	ae = aV
	af = aW
	aF = bD
	goto f
c:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aE
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = C
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 56
	m.StepsLeft = b
	return 0
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	O = a4
	goto h
i:
	ag = 1
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if K&ag == 0 {
		goto C
	}
	if P != 0 {
		ai = P
		goto D
	}
	Q = ag
E:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	ai = Q
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	bE = *(*int64)(unsafe.Add(a, uint32(y)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = 32768
	a8 = base.B2i32(p < R)
	if p < R {
		goto F
	}
	aj = R
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	S = a8
	z = a9
	f = aj
	T = ah
	A = y
	u = a6
	B = a7
	C = ai - 1
	I = bE
	goto j
C:
	Q = P + 1
	goto E
F:
	aj = p
	goto G
k:
	m.StepsLeft = b - 1
	bb = Fn2996(m, z, I, B, C, 48, o, f)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ay = S
		az = z
		aA = p
		aB = T
		aC = L
		aD = N
		aG = I
		aE = 0
		goto c
	}
	v = bb
	goto l
m:
	al = *(*int32)(unsafe.Add(a, uint32(u)+28))
	U = base.B2i32(al <= 0)
	am = al
	goto n
o:
	if U != 0 {
		H = v
		goto b
	}
	if v != 0 {
		H = v
		goto b
	}
	an = 0
	goto p
r:
	bg = *(*int32)(unsafe.Add(a, uint32(u)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(bg+w<<2)))
	W = base.B2i32(0 < ar)
	g = ar
	goto s
t:
	if W == 0 {
		goto H
	}
	j = 0
	x = j
	X = j
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f <= x {
		r = g
		s = x
		e = j
		k = i
		t = l
		goto a
	}
	D = x + 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(o+x))))
	if uint32(bi) < 192 {
		goto J
	}
	bj = base.B2i32(f <= D)
	if f <= D {
		r = g
		s = bj
		e = j
		k = i
		t = l
		goto a
	}
	E = D
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(E+o))))
	if -65 < bk {
		goto L
	}
	as = E + 1
	if f != as {
		E = as
		goto K
	}
	if g != X+1 {
		r = g
		s = f
		e = j
		k = i
		t = l
		goto a
	}
	q = f
d:
	at = X + 1
	if at != g {
		x = q
		X = at
		goto I
	}
	if q == 0 {
		r = g
		s = q
		e = j
		k = i
		t = l
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(A)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Y = bl
	F = base.I32_extend8_s(w + 49)
	G = q
	Z = j
	J = bF
	goto u
H:
	r = g
	s = V
	e = 0
	k = i
	t = l
	goto a
J:
	q = D
	goto d
L:
	q = E
	goto d
v:
	m.StepsLeft = b - 1
	bn = Fn2996(m, Y, J, B, C, F, o, G)
	a = m.M
	b = m.StepsLeft
	au = 1
	bo = m.G1
	if bo == au {
		ay = Y
		az = F
		aA = G
		aB = Z
		aC = w
		aD = i
		aG = J
		aE = au
		goto c
	}
	av = bn
	goto w
x:
	bq = *(*int32)(unsafe.Add(a, uint32(u)+28))
	aw = bq
	goto y
z:
	ax = w + 1
	if k <= ax {
		H = e
		goto b
	}
	bs = base.B2i32(e == 0)
	if e == 0 {
		ao = bs
		ap = r
		V = s
		aq = e
		w = ax
		i = k
		l = t
		goto q
	}
	goto A
B:
	m.StepsLeft = b
	return H
}
func Fn3037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, aW, b, aX, aY, aZ, a0, a1, I, J, a2, a3, h, K, a4, L int32
	var f, a5, a6, v, i, w, x, a7, d, j, k, N, O, P, Q, a8 int32
	var R, l, a9, S, T, U, V, W, ba, X, n, bb, Y, Z, aa, ab int32
	var ac, bc, ad, o, bd, ae, af, ag, ah, be, ai, bf, y, aj, ak, al int32
	var bg, am, p, z, bh, e, q, r, an, ao, ap, aq, bi, ar, s, bj int32
	var as, at, au, av, aw, bk, ax, t, bl, ay, az, aA, aB, aC, bm, aD int32
	var u, bn, aE, aF, aG, aH, bo, aI, bp, A, aJ, aK, aL, bq, aM, br int32
	var B, C, aN, bs, bt, aO, D, aP, aQ, E, F, aR, bu, bv, aS, G int32
	var aT, aU, bw, bx, by, bz, bA, aV int32
	var bB, bC, bD, bE, g, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, bU int64
	H = 0
	aW = m.G0
	b = aW - 416
	m.G0 = b
	if l3 < 3 {
		goto b
	}
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(aX)
	aY = 12330
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aZ != 42 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if a0 != 48 {
		goto b
	}
	a1 = 49
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(a1)
b:
	m.StepsLeft = c - 1
	I = Fn3038(m, l0, l1, l2, l3, 16)
	a = m.M
	c = m.StepsLeft
	bB = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+342)) = bE
	if I != 0 {
		goto f
	}
	h = 17959784
g:
	K = *(*int32)(unsafe.Add(a, _consts[42]))
	g = 6148914691236517205
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+398)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+390)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+382)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+374)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+366)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+358)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+350)) = g
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+412)) = uint8(a4)
	L = b + 350
	m.StepsLeft = c - 1
	f = Fn3038(m, 16777216, b+320, L, 61, 1)
	a = m.M
	c = m.StepsLeft
	if f != L {
		v = H
		goto d
	}
	bF = *(*int64)(unsafe.Add(a, uint32(f)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	bH = *(*int64)(unsafe.Add(a, uint32(f+8)))
	bI = *(*int64)(unsafe.Add(a, uint32(b+328)))
	bJ = *(*int64)(unsafe.Add(a, uint32(f+16)))
	bK = *(*int64)(unsafe.Add(a, uint32(b+336)))
	bL = *(*int64)(unsafe.Add(a, uint32(f+21)))
	bM = *(*int64)(unsafe.Add(a, uint32(b+341)))
	if bF^bG|(bH^bI)|(bJ^bK|(bL^bM)) != 0 {
		v = H
		goto d
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(f+61))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(h+32))))
	bN = *(*int64)(unsafe.Add(a, uint32(f)+29))
	bO = *(*int64)(unsafe.Add(a, uint32(h)))
	bP = *(*int64)(unsafe.Add(a, uint32(f+37)))
	bQ = *(*int64)(unsafe.Add(a, uint32(h+8)))
	bR = *(*int64)(unsafe.Add(a, uint32(f+45)))
	bS = *(*int64)(unsafe.Add(a, uint32(h+16)))
	bT = *(*int64)(unsafe.Add(a, uint32(f+53)))
	bU = *(*int64)(unsafe.Add(a, uint32(h+24)))
	v = base.B2i32(base.I64_extend_i32_u(a5^a6)&65535|(bN^bO|(bP^bQ)|(bR^bS|(bT^bU))) == 0)
d:
	i = 16947488
	w = b + 160
	x = 0
	a7 = m.G0
	d = a7 - 16
	j = i
	k = x
	N = x
	O = x
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	Q = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	R = P << 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	if a8 != 0 {
		goto i
	}
	l = i
j:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	S = R | a9
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	T = 8
	U = Q << (uint(T) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	V = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	W = U | V
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	X = S << (uint(T) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	if ba != 0 {
		goto k
	}
	n = i
l:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	Y = X | bb
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	Z = 8
	aa = W << (uint(Z) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	ab = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	ac = aa | ab
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ad = Y << (uint(Z) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	if bc != 0 {
		goto m
	}
	o = i
n:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ae = ad | bd
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	af = ac << 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	ag = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	ah = af | ag
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ai = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(b+240+k))) = ai
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(w+k))) = ai ^ bf
	y = ae ^ ah | N
	if be != 0 {
		goto o
	}
	aj = i
p:
	ak = (ag|(V|ab))&128 | O
	al = k + 4
	if al != 72 {
		j = aj
		k = al
		N = y
		O = ak
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	am = 65536
	*(*int32)(unsafe.Add(a, uint32(w))) = bg ^ (am-(y&65535|int32(uint32(y)>>16)))&(am&(ak<<9))
	p = 16947488
	z = 0
	bh = m.G0
	e = bh - 16
	q = p
	r = z
	an = z
	ao = z
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap
	aq = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aq
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ar = ap << 8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ar
	if bi != 0 {
		goto r
	}
	s = p
s:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	as = ar | bj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as
	at = 8
	au = aq << (uint(at) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = au
	av = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	aw = au | av
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aw
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ax = as << (uint(at) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ax
	if bk != 0 {
		goto t
	}
	t = p
u:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ay = ax | bl
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ay
	az = 8
	aA = aw << (uint(az) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	aB = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	aC = aA | aB
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aC
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aD = ay << (uint(az) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aD
	if bm != 0 {
		goto v
	}
	u = p
w:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aE = aD | bn
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aE
	aF = aC << 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aF
	aG = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aH = aF | aG
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aH
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aI = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(b+80+r))) = aI
	bp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b+r))) = aI ^ bp
	A = aE ^ aH | an
	if bo != 0 {
		goto x
	}
	aJ = p
y:
	aK = (aG|(av|aB))&128 | ao
	aL = r + 4
	if aL != 72 {
		q = aJ
		r = aL
		an = A
		ao = aK
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq ^ (65536-(A&65535|int32(uint32(A)>>16)))&(131072&(aK<<9))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aM ^ 65536
	if v == 0 {
		goto a
	}
	if aM != -610444868 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if br != 859059456 {
		goto a
	}
	B = b + 240
	C = b + 80
	aN = 72
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aO = bs - bt
	if aO != 0 {
		aQ = aO
		goto A
	}
	D = 1
	aP = aN - D
	if aP != 0 {
		B = B + D
		C = C + D
		aN = aP
		goto z
	}
	aQ = 0
A:
	if aQ != 0 {
		goto a
	}
	E = b + 160
	F = b
	aR = 72
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aS = bu - bv
	if aS != 0 {
		aU = aS
		goto C
	}
	G = 1
	aT = aR - G
	if aT != 0 {
		E = E + G
		F = F + G
		aR = aT
		goto B
	}
	aU = 0
C:
	*(*int32)(unsafe.Add(a, _consts[42])) = K
	if aU != 0 {
		goto e
	}
	aV = I
D:
	m.G0 = b + 416
	m.StepsLeft = c
	return aV
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+322)) = uint8(J)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[44]))))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2&1<<2)+uint32(_consts[45])))
	h = a3
	goto g
i:
	l = j + 1
	goto j
k:
	n = l + 1
	goto l
m:
	o = n + 1
	goto n
o:
	aj = o + 1
	goto p
r:
	s = q + 1
	goto s
t:
	t = s + 1
	goto u
v:
	u = t + 1
	goto w
x:
	aJ = u + 1
	goto y
e:
	if l3 < 3 {
		goto c
	}
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(bw)
	bx = 12330
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if by != 42 {
		goto c
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if bz != 48 {
		goto c
	}
	bA = 49
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(bA)
c:
	*(*int32)(unsafe.Add(a, _consts[42])) = 28
	aV = 0
	goto D
a:
	*(*int32)(unsafe.Add(a, _consts[42])) = K
	goto e
}
func Fn3306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, ar, as, at, au, av, k, aw, ax, ay, az, f, e, c, L, aA int32
	var aB, aC, aD, aE, aF, aG, l, aH, aI, U, u, V, aJ, aK, aL, W int32
	var aM, aN, N, aO, v, aP, aQ, X, D, O, Y, Z, P, aa, Q, aR int32
	var aS, ab, aT, E, aU, aV, aW, F, aX, aY, aZ, w, a0, ac, n, a1 int32
	var a2, G, a3, a4, a5, R, a6, ad, S, a7, o, x, a8, g, p, a9 int32
	var ae, H, af, ag, ah, ai, aj, ak, al, h, ba, y, z, A, bb, bc int32
	var bd, be, bf, bg, q, bh, bi, bj int32
	var am, bk, bl, r, s, d, an, I, ao, bm, t, i, J, K, B, C float64
	var j, ap, aq int64
	T = 0
	am = float64(0)
	ar = m.G1
	if ar == 2 {
		goto g
	}
	f = l0
	e = l1
	c = l2
	L = T
	r = am
	s = am
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	l = T
j:
	aH = m.G1
	if aH != 0 {
		goto k
	}
	aI = m.G0
	U = aI - 16
	m.G0 = U
	u = U
	V = e & 1
l:
	aJ = m.G1
	if V|aJ == 0 {
		goto m
	}
n:
	aL = m.G1
	W = 0
	if base.B2i32(aL == W)|base.B2i32(l == W) != 0 {
		goto o
	}
	N = e
p:
	aO = m.G1
	if aO == 0 {
		o = N
		x = c
		goto d
	}
	v = N
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	Q = v
	t = r
	i = s
s:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	E = Q
u:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
	F = E
w:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(l == 3) != 0 {
		goto x
	}
	w = F
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	n = w
	J = t
	K = i
e:
	a1 = m.G1
	if a1 == 0 {
		goto A
	}
	G = c
B:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 4) != 0 {
		goto C
	}
	R = n
D:
	a6 = m.G1
	if a6 == 0 {
		h = R
		goto a
	}
	ad = R
	S = G
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
	o = ad
	x = S
d:
	a8 = m.G1
	if a8 == 0 {
		goto G
	}
	g = o
	p = x
b:
	a9 = m.G1
	if a9 == 0 {
		goto H
	}
	al = g
I:
	h = al
a:
	ba = m.G1
	if ba == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 32
	av = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bk = *(*float64)(unsafe.Add(a, uint32(k)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bl = *(*float64)(unsafe.Add(a, uint32(k)+24))
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = aw
	e = az
	c = ax
	L = ay
	r = bk
	s = bl
	goto h
c:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = A
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(q)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = u
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = C
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 32
	m.StepsLeft = b
	return 0
i:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	l = aG
	goto j
k:
	u = L
	V = L
	goto l
m:
	if e == 0 {
		n = e
		J = r
		K = s
		goto e
	}
	if e&2 != 0 {
		n = e
		J = r
		K = s
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK&31 != 10 {
		v = e
		goto q
	}
	goto n
o:
	m.StepsLeft = b - 1
	aM = Fn3303(m, f, e)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		y = e
		z = c
		B = r
		C = s
		A = 0
		goto c
	}
	N = aM
	goto p
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aQ&31 != 4 {
		n = v
		J = r
		K = s
		goto e
	}
	d = *(*float64)(unsafe.Add(a, uint32(v+12)))
	if base.F64_ne(d, d) != 0 {
		goto K
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto L
	}
	D = u + 8
	j = base.I64_reinterpret_f64(d)
	O = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	Y = O - 1023
	if 1075 <= uint32(O) {
		goto M
	}
	if uint32(O) <= 1022 {
		goto N
	}
	ap = base.I64_extend_i32_u(Y)
	if j<<(uint(ap)%64)&4503599627370495 == 0 {
		goto O
	}
	aq = int64(-4503599627370496) >> (uint(ap) % 64) & j
	*(*int64)(unsafe.Add(a, uint32(D))) = aq
	an = base.F64_sub(d, base.F64_reinterpret_i64(aq))
P:
	I = an
f:
	Z = 0
	P = base.B2i32(f&1 == Z)
	if P == Z {
		goto Q
	}
	bm = *(*float64)(unsafe.Add(a, uint32(u)+8))
	Q = P
	t = bm
	i = I
	goto s
K:
	h = 0
	goto a
L:
	if base.F64_gt(d, float64(0)) != 0 {
		goto R
	}
	X = 3
S:
	g = X
	p = c
	goto b
R:
	X = -1
	goto S
M:
	*(*float64)(unsafe.Add(a, uint32(D))) = d
	if base.B2i32(Y == 1024)&base.B2i32(j&4503599627370495 != 0) != 0 {
		an = d
		goto P
	}
	I = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
	goto f
N:
	*(*int64)(unsafe.Add(a, uint32(D))) = j & int64(-9223372036854775807-1)
	I = d
	goto f
O:
	*(*float64)(unsafe.Add(a, uint32(D))) = d
	I = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
	goto f
Q:
	ao = base.F64_convert_i32_s(f >> 1)
	if base.F64_lt(ao, d) != 0 {
		ad = P
		S = c
		goto E
	}
	if base.F64_lt(d, ao) != 0 {
		goto T
	}
	aa = 1
U:
	g = aa
	p = c
	goto b
T:
	aa = 3
	goto U
t:
	m.StepsLeft = b - 1
	aS = Fn3299(m, t)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aT = m.G1
	if aT == ab {
		y = Q
		z = c
		B = t
		C = i
		A = ab
		goto c
	}
	E = aS
	goto u
v:
	m.StepsLeft = b - 1
	aV = Fn3267(m, E)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		y = E
		z = c
		B = t
		C = i
		A = 2
		goto c
	}
	F = aV
	goto w
x:
	m.StepsLeft = b - 1
	aY = Fn3303(m, f, F)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		y = F
		z = c
		B = t
		C = i
		A = 3
		goto c
	}
	w = aY
	goto y
z:
	if base.F64_eq(i, float64(0)) != 0 {
		o = w
		x = c
		goto d
	}
	if w != 1 {
		o = w
		x = c
		goto d
	}
	if base.F64_lt(i, float64(0)) != 0 {
		goto V
	}
	ac = -1
W:
	g = ac
	p = c
	goto b
V:
	ac = 3
	goto W
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[46])))
	G = a2
	goto B
C:
	m.StepsLeft = b - 1
	a4 = Fn5886(m, f, n, G)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		y = n
		z = G
		B = J
		C = K
		A = 4
		goto c
	}
	R = a4
	goto D
F:
	g = -1
	p = S
	goto b
G:
	if o != 2 {
		g = o
		p = x
		goto b
	}
	h = 0
	goto a
H:
	ae = 1
	H = g >> (uint(ae) % 32)
	switch p - ae {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	af = 0
	if af < H {
		goto aa
	}
	ag = af
ab:
	h = ag
	goto a
Z:
	aj = 0
	if H <= aj {
		goto ac
	}
	ak = aj
ad:
	al = ak
	goto I
Y:
	h = H >> 31 & 6
	goto a
X:
	ah = 0
	if ah <= H {
		goto ae
	}
	ai = ah
af:
	h = ai
	goto a
aa:
	ag = 6
	goto ab
ae:
	ai = 6
	goto af
ac:
	ak = 6
	goto ad
J:
	m.G0 = u + 16
	m.StepsLeft = b
	return h
}
func Fn3327(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, aN, aO, c int32
	var I, J, ac, ad, ae, af, ag, aP, aQ, aR, aS, aT, aU, aV, l, aW int32
	var aX, ah, K, ai, aY, aZ, aj, L, n, s, t, j, o, ak, a0, i int32
	var N, a1, a2, p, al, O, P, u, a3, am, a4, a5, a6, an, Q, R int32
	var S, k, a7, a8, a9, T, ao, ba, ap, U, aq, V, v, g, W, bb int32
	var X, ar, as, w, x, y, bc, bd, at, be, au, z, av, Y, Z, bf int32
	var A, bg, bh, bi, bj, aa, bk, bl, bm, d, aw, ax, ay, az, q, B int32
	var C, D, E, F, G, bn, bo, bp, bq, br, bs, f, bt, bu, bv int32
	var bw, ab, bx, H, aA, aB, r float64
	h = 0
	aC = m.G1
	if aC == 2 {
		goto d
	}
	c = l0
	I = l1
	J = l2
	ac = h
	ad = h
	ae = h
	af = h
	ag = h
	ab = float64(0)
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	l = h
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	n = ac
	s = ad
	t = ae
	j = af
	o = ag
	ak = h
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	O = n
	P = s
	u = t
k:
	a3 = m.G1
	am = 0
	if base.B2i32(a3 == am)|base.B2i32(l == am) != 0 {
		goto l
	}
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	an = j
o:
	Q = O
	R = P
	S = u
	k = an
c:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	v = Q
	g = R
	W = S
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	w = v
	x = W
	y = k
s:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	au = c
u:
	z = au
	av = w
	Y = x
	Z = y
v:
	bf = m.G1
	if bf != 0 {
		goto w
	}
	A = o + 12
x:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	aa = z
B:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
	H = ab
D:
	bm = m.G1
	if bm == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 40
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bw = *(*float64)(unsafe.Add(a, uint32(e)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aH
	I = aO
	J = aI
	ac = aJ
	ad = aK
	ae = aL
	af = aM
	ag = aN
	ab = bw
	goto e
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = G
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ab
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 40
	m.StepsLeft = b
	return float64(0)
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	l = aV
	goto g
h:
	aX = m.G0
	ah = aX - 16
	m.G0 = ah
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = K & 16384
	if ai != 0 {
		goto F
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aj = aY
	L = aZ
G:
	n = L
	s = aj
	t = base.B2i32(L == 0)
	j = K
	o = ah
	ak = ai
	goto i
F:
	aj = c + 12
	L = int32(uint32(K)>>15) & 511
	goto G
j:
	if t != 0 {
		Q = n
		R = s
		S = t
		k = j
		goto c
	}
	i = n
	N = n<<2 + s - 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 1 {
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a1 == 0 {
		i = i - 1
		N = N - 4
		goto H
	}
I:
	if ak == 0 {
		goto J
	}
	p = int32(uint32(j)>>15) & 511
K:
	al = base.B2i32(uint32(p) <= uint32(i))
	if uint32(p) <= uint32(i) {
		Q = al
		R = p
		S = i
		k = j
		goto c
	}
	O = al
	P = p
	u = i
	goto k
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	p = a2
	goto K
l:
	m.StepsLeft = b - 1
	Fn3260(m, c, u)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		B = c
		C = O
		D = P
		E = u
		F = j
		G = 0
		goto a
	}
	goto m
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	an = a6
	goto o
p:
	if k&16384 != 0 {
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = a8
	ao = a9
M:
	ba = *(*int32)(unsafe.Add(a, uint32(T<<2+ao-4)))
	ap = T<<5 - base.I32_clz(ba)
	U = ap - 128
	aq = U & (U >> 31)
	if 32 < U {
		goto N
	}
	V = aq
O:
	v = base.B2i32(V == 0)
	g = V
	W = aq
	goto q
L:
	T = int32(uint32(k)>>15) & 511
	ao = c + 12
	goto M
N:
	V = ap - 160
	goto O
r:
	if v != 0 {
		z = c
		av = v
		Y = W
		Z = k
		goto v
	}
	X = 31
	ar = g >> (uint(X) % 32)
	as = g ^ ar - ar
	w = as & X
	x = int32(uint32(g) >> (uint(X) % 32))
	y = int32(uint32(as) >> 5)
	goto s
t:
	m.StepsLeft = b - 1
	bd = Fn3328(m, c, x, y, w)
	a = m.M
	b = m.StepsLeft
	at = 1
	be = m.G1
	if be == at {
		B = c
		C = w
		D = g
		E = x
		F = y
		G = at
		goto a
	}
	au = bd
	goto u
w:
	A = av
	goto x
y:
	m.StepsLeft = b - 1
	Fn3323(m, z, I, A, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		B = z
		C = A
		D = g
		E = Y
		F = Z
		G = 2
		goto a
	}
	goto z
A:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aa = bj
	goto B
C:
	m.StepsLeft = b - 1
	bx = Fn3301(m, aa)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		B = aa
		C = A
		D = g
		E = Y
		F = Z
		G = 3
		goto a
	}
	H = bx
	goto D
E:
	d = g - J
	if 1024 <= d {
		goto P
	}
	if -1023 < d {
		r = H
		q = d
		goto b
	}
	aB = base.F64_mul(H, float64(2.004168360008973e-292))
	if 4294965304 < uint32(d) {
		goto Q
	}
	ay = -2960
	if uint32(d) <= uint32(ay) {
		goto R
	}
	az = d
S:
	r = base.F64_mul(aB, float64(2.004168360008973e-292))
	q = az + 1938
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return base.F64_mul(r, base.F64_reinterpret_i64(base.I64_extend_i32_u(q+1023)<<52))
P:
	aA = base.F64_mul(H, float64(8.98846567431158e+307))
	if uint32(d) < 2047 {
		goto T
	}
	aw = 3069
	if uint32(aw) <= uint32(d) {
		goto U
	}
	ax = d
V:
	r = base.F64_mul(aA, float64(8.98846567431158e+307))
	q = ax - 2046
	goto b
T:
	r = aA
	q = d - 1023
	goto b
U:
	ax = aw
	goto V
Q:
	r = aB
	q = d + 969
	goto b
R:
	az = ay
	goto S
}
func Fn3686(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bB, bC, bD, bE, bF, v, bG, bH, bI, bJ, bK, k, l, aN, n int32
	var aO, bL, bM, bN, bO, bP, bQ, bR, d, bS, bT, ad, F, G, bU, bV int32
	var aP, bW, bX, aQ, w, bY, H, bZ, b0, aR, ae, aS, b1, b2, I, b3 int32
	var b4, af, aT, b5, aU, b6, b7, J, b8, aV, x, y, b9, aW, ca, cb int32
	var cc, cd, ce, q, cf, cg, ch, ci, cj, ck, K, ag, ah, ai, aj, aX int32
	var cl, cm, cn, co, cp, cq, cr, aY, cs, ct, ak, cu, aZ, cv, cw, a0 int32
	var cx, cy, cz, cA, cB, cC, cD, r, cE, cF, cG, a1, a2, cH, al, cI int32
	var c, s, am, cJ, an, cK, cL, cM, cN, cO, L, cP, cQ, cR, cS, N int32
	var ao, ap, aq, cT, cU, cV, cW, cX, cY, cZ, c0, a3, a4, c1, c2, a5 int32
	var c3, c4, c5, c6, c7, c8, c9, O, da, db, dc, a6, dd, P, de, a7 int32
	var ar, a8, a9, o, Q, as, df, ba, dg, dh, di, dj, dk, bb, dl, dm int32
	var R, bc, dn, do, dp, dq, dr, ds, dt, bd, du, dv, at, dw, be, dx int32
	var dy, bf, dz, dA, dB, dC, dD, dE, dF, bg, dG, dH, dI, bh, dJ, j int32
	var dK, dL, dM, S, dN, z, dO, bi, dP, dQ, dR, dS, dT, T, dU, dV int32
	var dW, dX, au, av, aw, ax, dY, dZ, d0, d1, d2, d3, d4, d5, bj, bk int32
	var d6, d7, A, d8, d9, ea, eb, ec, ed, ee, U, ef, eg, eh, bl, ei int32
	var B, ej, V, ek, el, em, en, eo, t, ep, eq, er, es, et, eu, ay int32
	var W, az, X, aA, bm, ev, ew, ex, ey, ez, eA, eB, aB, eC, eD, p int32
	var aC, Y, aD, C, eE, bn, aE, eF, bo, bp, eG, eH, aF, eI, bq, aG int32
	var aH, eJ, eK, br, eL, eM, bs, bt, bu, bv, eN, eO, eP, eQ, eR, eS int32
	var u, eT, eU, eV, eW, eX, Z, aa, eY, bw, ab, aI, eZ, e0, e1, ac int32
	var aJ, aK, aL, e2, bx, by, bz, bA, e3, e4, aM, e5, e6, e7, e, f int32
	var g, h, i, e8, e9, fa, fb, fc, fd, D, fe, ff, fg int32
	_, _ = eK, e0
	E = 0
	bB = m.G1
	if bB == 2 {
		goto i
	}
	k = l0
	l = l1
	aN = E
	n = E
	aO = E
j:
	bL = m.G1
	if bL == 2 {
		goto k
	}
	d = E
l:
	bS = m.G1
	if bS == 0 {
		goto m
	}
	F = aN
	G = aO
n:
	bU = m.G1
	if bU|F != 0 {
		goto o
	}
	w = l >> 1
p:
	bY = m.G1
	if bY != 0 {
		goto q
	}
	H = base.B2i32(w <= 0)
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	I = H
t:
	b3 = m.G1
	if b3 == 0 {
		goto u
	}
	x = w
	y = I
v:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	al = k
x:
	cI = m.G1
	if cI == 0 {
		ac = al
		aJ = x
		aK = y
		aL = n
		goto b
	}
	c = al
	s = x
	am = y
y:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	P = am
A:
	de = m.G1
	if de == 0 {
		goto B
	}
	o = s
	Q = P
	as = n
C:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
	j = as
E:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(d == 4) != 0 {
		goto F
	}
	S = Q
G:
	dN = m.G1
	if dN == 0 {
		goto H
	}
	z = S
I:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
	B = o
K:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 6) != 0 {
		goto L
	}
M:
	eX = m.G1
	if eX == 0 {
		goto N
	}
	ab = B
	aI = z
O:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(d == 7) != 0 {
		goto P
	}
Q:
	ac = c
	aJ = ab
	aK = aI
	aL = j
b:
	e2 = m.G1
	if e2 == 0 {
		goto R
	}
	bx = ac
	by = aJ
	bz = aK
	bA = aL
S:
	e3 = m.G1
	if e3 == 0 {
		goto T
	}
	aM = bx
U:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(d == 8) != 0 {
		goto V
	}
W:
	e7 = m.G1
	if e7 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 20
	bF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k = bG
	l = bK
	aN = bH
	n = bI
	aO = bJ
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
	D = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = G
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	m.StepsLeft = b
	return 0
k:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	d = bR
	goto l
m:
	bT = m.G0
	ad = bT - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = l
	F = base.B2i32(l&1 == 0)
	G = ad
	goto n
o:
	bV = m.G1
	aP = 0
	if base.B2i32(bV == aP)|base.B2i32(d == aP) != 0 {
		goto Y
	}
	aQ = l
Z:
	w = aQ
	goto p
Y:
	m.StepsLeft = b - 1
	bW = Fn5901(m, l)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		e = k
		f = l
		g = F
		h = n
		i = 0
		goto a
	}
	aQ = bW
	goto Z
q:
	H = F
	goto r
s:
	if H != 0 {
		bx = k
		by = w
		bz = H
		bA = n
		goto S
	}
	b0 = m.G0
	aR = 16
	ae = b0 - aR
	m.G0 = ae
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aS
	b1 = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	b2 = Fn8588(m, b1)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + aR
	I = base.B2i32(b2 != 0)
	goto t
u:
	if I != 0 {
		c = k
		s = w
		am = I
		goto y
	}
	b4 = m.G0
	af = b4 - 16
	m.G0 = af
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aT
	b5 = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	m.StepsLeft = b - 1
	aU = Fn8605(m, b5)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto aa
	}
	J = 0
ab:
	m.G0 = af + 16
	if J&1 != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	b8 = Fn7945(m, J)
	a = m.M
	b = m.StepsLeft
	aV = b8
ad:
	x = aV
	y = G + 12
	goto v
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+32)))
	J = b7
	goto ab
ac:
	aV = J<<8 | 14
	goto ad
w:
	aW = 0
	ca = m.G1
	if ca == 2 {
		goto ae
	}
	K = k
	ag = x
	ah = 1
	ai = y
	aj = 2022
	aX = aW
af:
	cl = m.G1
	if cl == 2 {
		goto ag
	}
	aY = aW
ah:
	cs = m.G1
	if cs == 0 {
		goto ai
	}
	ak = aX
aj:
	cu = m.G1
	aZ = 0
	if base.B2i32(cu == aZ)|base.B2i32(aY == aZ) != 0 {
		goto ak
	}
	a0 = K
al:
	cx = m.G1
	if cx == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a2 = 1
	cH = m.G1
	if cH == a2 {
		e = k
		f = x
		g = y
		h = n
		i = a2
		goto a
	}
	al = a1
	goto x
ae:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 24
	ce = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(q)+20))
	K = cf
	ag = cg
	ah = ch
	ai = ci
	aj = cj
	aX = ck
	goto af
an:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ak
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 24
	a1 = 0
	goto c
ag:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aY = cr
	goto ah
ai:
	m.StepsLeft = b - 1
	ct = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	ak = ct
	goto aj
ak:
	m.StepsLeft = b - 1
	cv = Fn3843(m, K, ag, ah, ai, aj, ak)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto an
	}
	a0 = cv
	goto al
am:
	a1 = a0
	goto c
z:
	an = 0
	cK = m.G1
	if cK == 2 {
		goto ao
	}
	N = c
	ao = 3121
	ap = an
	aq = an
ap:
	cT = m.G1
	cU = m.G1
	if cU == 2 {
		goto aq
	}
	a3 = an
ar:
	if base.B2i32(cT == 0)|base.B2i32(a3 == 0) != 0 {
		goto as
	}
	a5 = N
at:
	c3 = m.G1
	if c3 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dd = m.G1
	if dd == 1 {
		e = c
		f = s
		g = am
		h = n
		i = 2
		goto a
	}
	P = a6
	goto A
ao:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = cP
	ao = cQ
	ap = cR
	aq = cS
	goto ap
av:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = a4
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aq
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	a6 = 0
	goto d
aq:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a3 = c0
	goto ar
as:
	a4 = 0
	m.StepsLeft = b - 1
	c1 = Fn8637(m, N, ao, ap, aq, 10, a4)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto av
	}
	a5 = c1
	goto at
au:
	a6 = a5
	goto d
B:
	a7 = P >> 1
	if uint32(s) < uint32(a7) {
		goto aw
	}
	ar = a7
ax:
	a8 = P & 1
	if a8 != 0 {
		goto ay
	}
	a9 = s
az:
	o = a9
	Q = a8
	as = ar
	goto C
aw:
	ar = s
	goto ax
ay:
	a9 = ar
	goto az
D:
	ba = 0
	dg = m.G1
	if dg == 2 {
		goto aA
	}
	R = o
	bc = ba
aB:
	dn = m.G1
	if dn == 2 {
		goto aC
	}
	bd = ba
aD:
	du = m.G1
	if du == 0 {
		goto aE
	}
	at = bc
aF:
	dw = m.G1
	be = 0
	if base.B2i32(dw == be)|base.B2i32(bd == be) != 0 {
		goto aG
	}
	bf = R
aH:
	dz = m.G1
	if dz == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dJ = m.G1
	if dJ == 1 {
		e = c
		f = o
		g = Q
		h = as
		i = 3
		goto a
	}
	j = bh
	goto E
aA:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(bb)))
	dm = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	R = dl
	bc = dm
	goto aB
aJ:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = R
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = at
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 8
	bh = 0
	goto e
aC:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bd = dt
	goto aD
aE:
	dv = *(*int32)(unsafe.Add(a, _consts[48]))
	at = dv
	goto aF
aG:
	m.StepsLeft = b - 1
	dx = Fn3063(m, at, R)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aJ
	}
	bf = dx
	goto aH
aI:
	bh = bf
	goto e
F:
	m.StepsLeft = b - 1
	dL = Fn6428(m)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		e = c
		f = o
		g = Q
		h = j
		i = 4
		goto a
	}
	S = dL
	goto G
H:
	z = base.B2i32(S == 1) | base.B2i32(S < 0)
	goto I
J:
	bi = 0
	dP = m.G1
	if dP == 2 {
		goto aK
	}
	au = j
	av = z
	aw = o
	ax = bi
aL:
	dY = m.G1
	dZ = m.G1
	if dZ == 2 {
		goto aM
	}
	bj = bi
aN:
	if base.B2i32(dY == 0)|base.B2i32(bj == 0) != 0 {
		goto aO
	}
	A = ax
aP:
	d8 = m.G1
	if d8 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ei = m.G1
	if ei == 1 {
		e = c
		f = o
		g = z
		h = j
		i = 5
		goto a
	}
	B = bl
	goto K
aK:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 16
	dT = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(T)))
	dV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	au = dU
	av = dV
	aw = dW
	ax = dX
	goto aL
aR:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bk
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(U))) = au
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ax
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	bl = 0
	goto f
aM:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bj = d5
	goto aN
aO:
	bk = 0
	m.StepsLeft = b - 1
	d6 = Fn4463(m, bk, 20506, 16)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto aR
	}
	A = d6
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = aw
	*(*int32)(unsafe.Add(a, uint32(A+8))) = av
	*(*int32)(unsafe.Add(a, uint32(A+4))) = au
	bl = A
	goto f
L:
	V = 0
	ek = m.G1
	if ek == 2 {
		goto aS
	}
	ay = c
	W = 3169
	az = V
	X = 2023
	aA = B
	bm = V
aT:
	ev = m.G1
	if ev == 2 {
		goto aU
	}
	aB = V
aV:
	eC = m.G1
	if eC == 0 {
		goto aW
	}
	Y = ay
	aD = az
	C = bm
aX:
	eE = m.G1
	if Y != 0 {
		goto aY
	}
	bn = 1
aZ:
	aE = 0
	eF = m.G1
	if base.B2i32(eF == aE)|base.B2i32(aB == aE) != 0 {
		goto a0
	}
	bo = aE
a1:
	if bo != 0 {
		goto a2
	}
	aF = aD
a3:
	eI = m.G1
	if eI == 0 {
		goto a4
	}
	aG = Y
	aH = W
a5:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(aB == 1) != 0 {
		goto a6
	}
a7:
	eM = m.G1
	if eM == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eW = m.G1
	if eW == 1 {
		e = c
		f = B
		g = z
		h = j
		i = 6
		goto a
	}
	goto M
aS:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 24
	eo = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(t)))
	eq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	er = *(*int32)(unsafe.Add(a, uint32(t)+8))
	es = *(*int32)(unsafe.Add(a, uint32(t)+12))
	et = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ay = ep
	W = eq
	az = er
	X = es
	aA = et
	bm = eu
	goto aT
h:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bv
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bs
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = C
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 24
	goto g
aU:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aB = eB
	goto aV
aW:
	eD = m.G0
	p = eD - 32
	m.G0 = p
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ay
	Y = base.B2i32(X == aC)
	aD = aC
	C = p
	goto aX
aY:
	bn = eE
	goto aZ
a0:
	bo = bn
	goto a1
a2:
	bp = 0
	m.StepsLeft = b - 1
	eG = Fn6413(m, X, aA, bp, -1)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		bs = Y
		bt = W
		bu = aD
		bv = bp
		goto h
	}
	aF = eG
	goto a3
a4:
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bq
	aG = C + 8
	aH = bq
	goto a5
a6:
	m.StepsLeft = b - 1
	eK = Fn8784(m, 4743, aG, aF, aH)
	a = m.M
	b = m.StepsLeft
	br = 1
	eL = m.G1
	if eL == br {
		bs = aG
		bt = aH
		bu = aF
		bv = br
		goto h
	}
	goto a7
a8:
	m.G0 = C + 32
	goto g
N:
	Z = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa&8192 != 0 {
		goto a9
	}
	eY = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	bw = eY
ba:
	if bw <= 0 {
		ac = c
		aJ = Z
		aK = aa
		aL = j
		goto b
	}
	ab = Z
	aI = aa
	goto O
a9:
	bw = int32(uint32(aa)>>15) & 127
	goto ba
P:
	m.StepsLeft = b - 1
	e0 = Fn8777(m, ab)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		e = c
		f = ab
		g = aI
		h = j
		i = 7
		goto a
	}
	goto Q
R:
	m.G0 = G + 16
	m.StepsLeft = b
	return ac
T:
	e4 = *(*int32)(unsafe.Add(a, _consts[47]))
	aM = e4
	goto U
V:
	m.StepsLeft = b - 1
	Fn3993(m, aM, 16864637, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		e = aM
		f = by
		g = bz
		h = bA
		i = 8
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a5, a6, a7, a8, a9, x, ba, bb, bc, bd, ax, i, p, q, be, bf int32
	var bg, bh, bi, bj, bk, n, bl, ay, R, bm, S, az, T, aA, bn, y int32
	var bo, U, bp, bq, aB, br, aC, bs, aD, o, z, bt, bu, bv, aE, V int32
	var bw, bx, by, bz, bA, A, bB, bC, bD, bE, j, B, aF, W, bF, bG int32
	var bH, bI, bJ, bK, bL, X, bM, bN, C, bO, aG, bP, bQ, h, bR, Y int32
	var bS, bT, aH, bU, bV, aI, bW, aJ, aK, aL, bX, bY, bZ, b0, b1, b2 int32
	var D, b3, b4, b5, Z, b6, aM, d, b7, aN, c, aa, b8, ab, b9, ca int32
	var aO, E, cb, aP, cc, r, cd, k, ce, cf, aQ, cg, ch, ac, ad, ci int32
	var cj, aR, ck, ae, cl, g, aS, cm, cn, aT, aU, co, cp, af, ag, cq int32
	var ah, cr, cs, ct, cu, cv, F, cw, cx, cy, cz, s, G, ai, aj, cA int32
	var cB, cC, cD, cE, cF, cG, H, cH, aV, cI, cJ, l, cK, I, cL, aW int32
	var aX, ak, cM, cN, aY, cO, al, cP, am, cQ, cR, cS, an, ao, ap, aq int32
	var cT, cU, cV, cW, cX, cY, J, cZ, c0, c1, ar, c2, as, c3, e, f int32
	var c4, c5, c6, c7, c8, c9, K, da, db, dc, dd, L, at, au, av, de int32
	var df, dg, dh, di, dj, dk, dl, aZ, a0, dm, dn, a1, do, dp, dq, dr int32
	var ds, dt, du, N, dv, dw, dx, a2, dy, O, dz, dA, aw, dB, dC, dD int32
	var a3, P, dE, a4, dF, dG, t, u, v, w, dH, dI, dJ, dK, dL, dM int32
	var Q, dN, dO, dP int32
	a5 = m.G1
	if a5 == 2 {
		goto n
	}
	ax = l0
	i = l1
	p = l2
	q = l3
o:
	be = m.G1
	if be == 2 {
		goto p
	}
	n = 0
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	o = ax
	z = i
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
u:
	bv = m.G1
	aE = 0
	if base.B2i32(bv == aE)|base.B2i32(n == aE) != 0 {
		goto v
	}
	aM = z
w:
	d = aM
i:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	c = p
	aa = q
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
	ab = aa
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	E = ab
C:
	cb = m.G1
	if cb == 0 {
		goto D
	}
	r = E
E:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	ad = r
G:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(n == 1) != 0 {
		goto H
	}
	ae = c
I:
	cl = m.G1
	if cl == 0 {
		P = ae
		goto c
	}
	g = ae
	aS = ad
J:
	cm = m.G1
	if cm == 0 {
		goto K
	}
	ag = aS
L:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(n == 2) != 0 {
		goto M
	}
	as = g
N:
	c3 = m.G1
	if c3 == 0 {
		P = as
		goto c
	}
	e = as
	f = ag
a:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(n == 3) != 0 {
		goto O
	}
	O = e
P:
	dz = m.G1
	if dz == 0 {
		goto Q
	}
	aw = f
R:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(n == 4) != 0 {
		goto S
	}
	a3 = O
T:
	P = a3
c:
	dE = m.G1
	a4 = 0
	if base.B2i32(dE == a4)&base.B2i32(a4 <= P) != 0 {
		goto d
	}
U:
	dF = m.G1
	if dF == 0 {
		goto V
	}
d:
	dG = m.G1
	if dG == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 16
	a9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	bb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ax = ba
	i = bb
	p = bc
	q = bd
	goto o
b:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = w
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = v
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 16
	m.StepsLeft = b
	return 0
p:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	n = bk
	goto q
r:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if ay&2048 != 0 {
		goto X
	}
	R = 0
	bm = m.G0
	S = bm - 16
	m.G0 = S
	az = *(*int32)(unsafe.Add(a, _consts[49]))
	if az == R {
		goto Y
	}
	y = az
Z:
	if y != 0 {
		goto aa
	}
ab:
	U = y
j:
	m.StepsLeft = b - 1
	bp = Fn4448(m, U)
	a = m.M
	b = m.StepsLeft
	aB = bp
ac:
	m.StepsLeft = b - 1
	Fn4543(m, aB, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = S + 16
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = br
ad:
	if aC&8192 != 0 {
		goto ae
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aD = bs
af:
	o = aD
	z = 2
	goto s
X:
	aC = ay
	goto ad
ag:
	bq = *(*int32)(unsafe.Add(a, uint32(y+328)))
	aB = bq
	goto ac
Y:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	if T == 0 {
		U = R
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if aA == 0 {
		U = R
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	y = bn
	goto Z
aa:
	bo = *(*int32)(unsafe.Add(a, _consts[50]))
	if bo == 0 {
		goto ag
	}
	goto ab
ae:
	aD = i + 12
	goto af
t:
	switch p {
	case 0:
		d = z
		goto i
	case 1:
		goto ah
	default:
	}
	goto u
ah:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	d = bu
	goto i
v:
	V = 0
	bw = m.G1
	if bw == 2 {
		goto ai
	}
	j = p
	B = q
	aF = V
	W = V
aj:
	bF = m.G1
	if bF == 2 {
		goto ak
	}
	X = V
al:
	bM = m.G1
	if bM == 0 {
		goto am
	}
	C = aF
an:
	bO = m.G1
	aG = 0
	if base.B2i32(bO == aG)|base.B2i32(X == aG) != 0 {
		goto ao
	}
	h = C
ap:
	bR = m.G1
	if bR != 0 {
		goto aq
	}
	Y = base.B2i32(j <= 0)
ar:
	bS = m.G1
	if bS == 0 {
		goto as
	}
at:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(X == 1) != 0 {
		goto au
	}
av:
	bV = m.G1
	if bV == 0 {
		goto aw
	}
e:
	bW = m.G1
	if bW == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b6 = m.G1
	if b6 == 1 {
		t = z
		u = p
		v = q
		w = 0
		goto b
	}
	aM = Z
	goto w
ai:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	bC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = bB
	B = bE
	aF = bC
	W = bD
	goto aj
k:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aL
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aK
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	Z = 0
	goto f
ak:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	X = bL
	goto al
am:
	bN = *(*int32)(unsafe.Add(a, _consts[48]))
	C = bN
	goto an
ao:
	m.StepsLeft = b - 1
	bP = Fn3063(m, C, j)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		aJ = C
		aK = W
		aL = 0
		goto k
	}
	h = bP
	goto ap
aq:
	Y = W
	goto ar
as:
	if Y != 0 {
		goto e
	}
	if B == 0 {
		goto e
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn3067(m, h, 0, j, B, h)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bU = m.G1
	if bU == aH {
		aJ = h
		aK = Y
		aL = aH
		goto k
	}
	goto av
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if aI&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(h+12))) = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aI&-4161537 | j<<15
	Z = h
	goto f
ax:
	Z = h
	goto f
x:
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	c = aN
	aa = base.B2i32(aN == 10)
	goto y
z:
	if aa != 0 {
		goto U
	}
	ab = base.B2i32(d&c&1 == 0)
	goto A
B:
	if ab != 0 {
		goto l
	}
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if ca&1 != 0 {
		goto l
	}
	if c < d {
		goto d
	}
	if d < c {
		goto ay
	}
	aO = 0
az:
	P = aO
	goto c
l:
	E = base.B2i32(d == 0)
	goto C
ay:
	aO = -1
	goto az
D:
	if E != 0 {
		e = c
		f = E
		goto a
	}
	aP = d & 3
	if aP != 0 {
		e = c
		f = aP
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	r = cc&31 - 4
	goto E
F:
	switch r {
	case 0:
		g = c
		aS = r
		goto J
	case 1:
	default:
		e = c
		f = r
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	if k != ce {
		e = c
		f = k
		goto a
	}
	if c == 0 {
		e = c
		f = k
		goto a
	}
	if c&3 != 0 {
		e = c
		f = k
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if cf&31 != 5 {
		e = c
		f = k
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cg = base.B2i32(aQ != k)
	if aQ != k {
		e = c
		f = cg
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	ac = ch & 4
	if ac != 0 {
		e = c
		f = ac
		goto a
	}
	ad = ac
	goto G
H:
	m.StepsLeft = b - 1
	cj = Fn7640(m, d, c)
	a = m.M
	b = m.StepsLeft
	aR = 1
	ck = m.G1
	if ck == aR {
		t = d
		u = c
		v = ad
		w = aR
		goto b
	}
	ae = cj
	goto I
K:
	cn = base.B2i32(g == 0)
	if g == 0 {
		e = g
		f = cn
		goto a
	}
	aT = g & 3
	if aT != 0 {
		e = g
		f = aT
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	co = base.B2i32(aU&31 != 4)
	if aU&31 != 4 {
		e = g
		f = co
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	af = cp & 2
	if af != 0 {
		e = g
		f = af
		goto a
	}
	ag = af
	goto L
M:
	ah = 0
	cr = m.G1
	if cr == 2 {
		goto aA
	}
	s = d
	G = g
	ai = ah
	aj = ah
aB:
	cA = m.G1
	if cA == 2 {
		goto aC
	}
	H = ah
aD:
	cH = m.G1
	aV = 0
	if base.B2i32(cH == aV)|base.B2i32(H == aV) != 0 {
		goto aE
	}
	l = ai
aF:
	cK = m.G1
	if cK != 0 {
		goto aG
	}
	I = base.B2i32(l == 2)
aH:
	cL = m.G1
	if cL == 0 {
		goto aI
	}
	ak = s
aJ:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(H == 1) != 0 {
		goto aK
	}
	al = ak
aL:
	cP = m.G1
	if cP == 0 {
		goto aM
	}
	am = al
aN:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(H == 2) != 0 {
		goto aO
	}
aP:
	cS = m.G1
	if cS == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c2 = m.G1
	if c2 == 1 {
		t = d
		u = g
		v = ag
		w = 2
		goto b
	}
	as = ar
	goto N
aA:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	cx = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	s = cw
	G = cz
	ai = cx
	aj = cy
	goto aB
h:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aq
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(J))) = an
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ap
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	ar = 0
	goto g
aC:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	H = cG
	goto aD
aE:
	m.StepsLeft = b - 1
	cI = Fn5900(m, s, G)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		an = s
		ao = ai
		ap = aj
		aq = 0
		goto h
	}
	l = cI
	goto aF
aG:
	I = aj
	goto aH
aI:
	if I != 0 {
		am = s
		goto aN
	}
	aW = 0
	aX = base.B2i32(l&1 == aW)
	if aX != aW {
		ak = aX
		goto aJ
	}
	ar = l >> 1
	goto g
aK:
	m.StepsLeft = b - 1
	cN = Fn5901(m, l)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cO = m.G1
	if cO == aY {
		an = ak
		ao = l
		ap = I
		aq = aY
		goto h
	}
	al = cN
	goto aL
aM:
	ar = al
	goto g
aO:
	m.StepsLeft = b - 1
	Fn3479(m, am, G, 16850235)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		an = am
		ao = l
		ap = I
		aq = 2
		goto h
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	c5 = m.G1
	if c5 == 2 {
		goto aR
	}
	L = d
	at = 135
	au = 1
	av = o
aS:
	de = m.G1
	df = m.G1
	if df == 2 {
		goto aT
	}
	aZ = 0
aU:
	if base.B2i32(de == 0)|base.B2i32(aZ == 0) != 0 {
		goto aV
	}
	a1 = L
aW:
	do = m.G1
	if do == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dy = m.G1
	if dy == 1 {
		t = d
		u = e
		v = f
		w = 3
		goto b
	}
	O = a2
	goto P
aR:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(K)))
	db = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = da
	at = db
	au = dc
	av = dd
	goto aS
aY:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = av
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 16
	a2 = 0
	goto m
aT:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aZ = dl
	goto aU
aV:
	a0 = 1
	m.StepsLeft = b - 1
	dm = Fn8649(m, L, at, au, av, a0)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == a0 {
		goto aY
	}
	a1 = dm
	goto aW
aX:
	a2 = a1
	goto m
Q:
	dA = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = dA
	goto R
S:
	m.StepsLeft = b - 1
	dC = Fn3263(m, O, d, aw)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		t = d
		u = O
		v = aw
		w = 4
		goto b
	}
	a3 = dC
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	goto d
W:
	m.StepsLeft = b
	return 2
}
func Fn3790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ba, bb, bc, bd, be, q, bf, bg, bh, bi, bj, av, h, r, i, aw int32
	var bk, bl, bm, bn, bo, bp, bq, f, br, bs, ax, ay, X, bt, Y, az int32
	var Z, aA, bu, y, bv, aa, bw, bx, aB, by, aC, bz, aD, z, d, c int32
	var bA, bB, bC, aE, ab, bD, bE, bF, bG, bH, A, bI, bJ, bK, bL, j int32
	var B, aF, ac, bM, bN, bO, bP, bQ, bR, bS, ad, bT, bU, C, bV, aG int32
	var bW, bX, e, bY, ae, bZ, b0, aH, b1, b2, aI, b3, aJ, aK, aL, b4 int32
	var b5, b6, b7, b8, b9, D, ca, cb, cc, af, cd, aM, E, ce, aN, s int32
	var F, cf, t, cg, ch, ci, cj, ck, cl, G, cm, cn, co, cp, H, ag int32
	var ah, ai, cq, cr, cs, ct, cu, cv, cw, cx, aO, aP, cy, cz, aQ, cA int32
	var cB, cC, cD, cE, cF, cG, I, cH, cI, cJ, aR, aS, cK, aj, cL, aT int32
	var ak, cM, cN, J, K, cO, cP, cQ, cR, cS, cT, L, cU, cV, cW, cX int32
	var N, al, am, an, cY, cZ, c0, c1, c2, c3, c4, c5, aU, aV, c6, c7 int32
	var aW, c8, c9, da, db, dc, dd, de, O, df, dg, dh, aX, di, aY, aZ int32
	var a0, ao, dj, a1, dk, P, g, u, dl, Q, dm, dn, R, do, dp, dq int32
	var dr, ds, dt, S, du, dv, dw, dx, T, ap, aq, ar, dy, dz, dA, dB int32
	var dC, dD, dE, dF, a2, a3, dG, dH, a4, dI, dJ, dK, dL, dM, dN, dO int32
	var U, dP, dQ, dR, a5, dS, a6, a7, dT, dU, V, dV, a8, dW, dX, as int32
	var dY, v, dZ, d0, w, W, d1, d2, a9, d3, d4, at, d5, au, d6, d7 int32
	var d8, d9, k, l, n, o, p, ea, eb, ec, ed, ee, ef, x, eg, eh int32
	var ei int32
	_ = d7
	ba = m.G1
	if ba == 2 {
		goto k
	}
	av = l0
	h = l1
	r = l2
	i = l3
	aw = l4
l:
	bk = m.G1
	if bk == 2 {
		goto m
	}
	f = 0
n:
	br = m.G1
	if br == 0 {
		goto o
	}
	z = av
	d = h
	c = aw
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
r:
	bC = m.G1
	aE = 0
	if base.B2i32(bC == aE)|base.B2i32(f == aE) != 0 {
		goto s
	}
	aM = z
t:
	E = aM
e:
	ce = m.G1
	if ce == 0 {
		goto u
	}
	s = E
	F = r
v:
	cf = m.G1
	if cf == 0 {
		goto w
	}
	t = F
x:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	aj = i
z:
	cL = m.G1
	if cL == 0 {
		aZ = s
		a0 = t
		ao = aj
		goto A
	}
	aT = t
	ak = aj
B:
	cM = m.G1
	if cM == 0 {
		goto C
	}
	J = s
	K = aT
D:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	aY = ak
F:
	aZ = J
	a0 = K
	ao = aY
A:
	dj = m.G1
	if dj == 0 {
		goto G
	}
	P = aZ
	g = a0
	u = ao
H:
	dl = m.G1
	if dl == 0 {
		goto I
	}
	Q = P
J:
	dm = m.G1
	if dm == 0 {
		goto K
	}
	R = Q
L:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	a6 = R
N:
	a7 = a6
O:
	dT = m.G1
	if dT == 0 {
		goto P
	}
	V = a7
Q:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	as = V
S:
	dY = m.G1
	if dY == 0 {
		goto T
	}
	v = as
U:
	dZ = m.G1
	if dZ == 0 {
		goto V
	}
	w = d
	W = u
W:
	d1 = m.G1
	if d1 == 0 {
		goto X
	}
Y:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	at = v
aa:
	d5 = m.G1
	if d5 == 0 {
		goto ab
	}
	au = at
ac:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
b:
	d9 = m.G1
	if d9 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	av = bf
	h = bg
	r = bh
	i = bi
	aw = bj
	goto l
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = p
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = c
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 20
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
	f = bq
	goto n
o:
	bs = m.G0
	ax = bs - 32
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay&2048 != 0 {
		goto af
	}
	X = 0
	bt = m.G0
	Y = bt - 16
	m.G0 = Y
	az = *(*int32)(unsafe.Add(a, _consts[49]))
	if az == X {
		goto ag
	}
	y = az
ah:
	if y != 0 {
		goto ai
	}
aj:
	aa = y
f:
	m.StepsLeft = b - 1
	bw = Fn4448(m, aa)
	a = m.M
	b = m.StepsLeft
	aB = bw
ak:
	m.StepsLeft = b - 1
	Fn4543(m, aB, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + 16
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = by
al:
	if aC&8192 != 0 {
		goto am
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aD = bz
an:
	z = 2
	d = aD
	c = ax
	goto p
af:
	aC = ay
	goto al
ao:
	bx = *(*int32)(unsafe.Add(a, uint32(y+328)))
	aB = bx
	goto ak
ag:
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = Z
	if Z == 0 {
		aa = X
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	if aA == 0 {
		aa = X
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	y = bu
	goto ah
ai:
	bv = *(*int32)(unsafe.Add(a, _consts[50]))
	if bv == 0 {
		goto ao
	}
	goto aj
am:
	aD = h + 12
	goto an
q:
	switch r {
	case 0:
		E = z
		goto e
	case 1:
		goto ap
	default:
	}
	goto r
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	E = bB
	goto e
s:
	ab = 0
	bD = m.G1
	if bD == 2 {
		goto aq
	}
	j = r
	B = i
	aF = ab
	ac = ab
ar:
	bM = m.G1
	if bM == 2 {
		goto as
	}
	ad = ab
at:
	bT = m.G1
	if bT == 0 {
		goto au
	}
	C = aF
av:
	bV = m.G1
	aG = 0
	if base.B2i32(bV == aG)|base.B2i32(ad == aG) != 0 {
		goto aw
	}
	e = C
ax:
	bY = m.G1
	if bY != 0 {
		goto ay
	}
	ae = base.B2i32(j <= 0)
az:
	bZ = m.G1
	if bZ == 0 {
		goto aA
	}
aB:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(ad == 1) != 0 {
		goto aC
	}
aD:
	b2 = m.G1
	if b2 == 0 {
		goto aE
	}
c:
	b3 = m.G1
	if b3 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cd = m.G1
	if cd == 1 {
		k = z
		l = d
		n = r
		o = i
		p = 0
		goto a
	}
	aM = af
	goto t
aq:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = bI
	B = bL
	aF = bJ
	ac = bK
	goto ar
g:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aL
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aK
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	af = 0
	goto d
as:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ad = bS
	goto at
au:
	bU = *(*int32)(unsafe.Add(a, _consts[48]))
	C = bU
	goto av
aw:
	m.StepsLeft = b - 1
	bW = Fn3063(m, C, j)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aJ = C
		aK = ac
		aL = 0
		goto g
	}
	e = bW
	goto ax
ay:
	ae = ac
	goto az
aA:
	if ae != 0 {
		goto c
	}
	if B == 0 {
		goto c
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3067(m, e, 0, j, B, e)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b1 = m.G1
	if b1 == aH {
		aJ = e
		aK = ae
		aL = aH
		goto g
	}
	goto aD
aE:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI&-4161537 | j<<15
	af = e
	goto d
aF:
	af = e
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	aN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = aN
	F = base.B2i32(aN == 2)
	goto v
w:
	if F != 0 {
		aT = F
		ak = i
		goto B
	}
	t = c + 28
	goto x
y:
	ch = m.G1
	if ch == 2 {
		goto aG
	}
	H = s
	ag = 141
	ah = 1
	ai = t
aH:
	cq = m.G1
	cr = m.G1
	if cr == 2 {
		goto aI
	}
	aO = 0
aJ:
	if base.B2i32(cq == 0)|base.B2i32(aO == 0) != 0 {
		goto aK
	}
	aQ = H
aL:
	cA = m.G1
	if cA == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = 1
	cK = m.G1
	if cK == aS {
		k = s
		l = d
		n = t
		o = i
		p = aS
		goto a
	}
	aj = aR
	goto z
aG:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 16
	cl = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(G)))
	cn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	co = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = cm
	ag = cn
	ah = co
	ai = cp
	goto aH
aN:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ai
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	aR = 0
	goto h
aI:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aO = cx
	goto aJ
aK:
	aP = 1
	m.StepsLeft = b - 1
	cy = Fn8649(m, H, ag, ah, ai, aP)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == aP {
		goto aN
	}
	aQ = cy
	goto aL
aM:
	aR = aQ
	goto h
C:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	J = cN
	K = c + 28
	goto D
E:
	cP = m.G1
	if cP == 2 {
		goto aO
	}
	N = J
	al = 3569
	am = 1
	an = K
aP:
	cY = m.G1
	cZ = m.G1
	if cZ == 2 {
		goto aQ
	}
	aU = 0
aR:
	if base.B2i32(cY == 0)|base.B2i32(aU == 0) != 0 {
		goto aS
	}
	aW = N
aT:
	c8 = m.G1
	if c8 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	di = m.G1
	if di == 1 {
		k = J
		l = d
		n = K
		o = ak
		p = 2
		goto a
	}
	aY = aX
	goto F
aO:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 16
	cT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(L)))
	cV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = cU
	al = cV
	am = cW
	an = cX
	goto aP
aV:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = an
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 16
	aX = 0
	goto i
aQ:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aU = c5
	goto aR
aS:
	aV = 1
	m.StepsLeft = b - 1
	c6 = Fn8649(m, N, al, am, an, aV)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == aV {
		goto aV
	}
	aW = c6
	goto aT
aU:
	aX = aW
	goto i
G:
	a1 = d + 8
	dk = *(*int32)(unsafe.Add(a, uint32(a1)))
	P = dk
	g = a1
	u = base.B2i32(ao&-3 == 0)
	goto H
I:
	if u != 0 {
		v = P
		goto U
	}
	Q = base.B2i32(P == 2)
	goto J
K:
	if Q != 0 {
		a7 = Q
		goto O
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d+12)))
	R = dn
	goto L
M:
	dp = m.G1
	if dp == 2 {
		goto aW
	}
	T = R
	ap = 136
	aq = 1
	ar = g
aX:
	dy = m.G1
	dz = m.G1
	if dz == 2 {
		goto aY
	}
	a2 = 0
aZ:
	if base.B2i32(dy == 0)|base.B2i32(a2 == 0) != 0 {
		goto a0
	}
	a4 = T
a1:
	dI = m.G1
	if dI == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dS = m.G1
	if dS == 1 {
		k = R
		l = d
		n = g
		o = u
		p = 3
		goto a
	}
	a6 = a5
	goto N
aW:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	dv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = du
	ap = dv
	aq = dw
	ar = dx
	goto aX
a3:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ar
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 16
	a5 = 0
	goto j
aY:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	a2 = dF
	goto aZ
a0:
	a3 = 1
	m.StepsLeft = b - 1
	dG = Fn8649(m, T, ap, aq, ar, a3)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == a3 {
		goto a3
	}
	a4 = dG
	goto a1
a2:
	a5 = a4
	goto j
P:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dU
	V = c + 16
	goto Q
R:
	a8 = 1
	m.StepsLeft = b - 1
	dW = Fn3065(m, a8, V)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == a8 {
		k = V
		l = d
		n = g
		o = u
		p = 4
		goto a
	}
	as = dW
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	goto b
V:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = d0
	W = base.B2i32(v != 2)
	goto W
X:
	if W != 0 {
		au = v
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	goto Y
Z:
	a9 = 1
	m.StepsLeft = b - 1
	d3 = Fn3065(m, a9, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == a9 {
		k = v
		l = w
		n = g
		o = W
		p = 5
		goto a
	}
	at = d3
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	goto b
ad:
	m.StepsLeft = b - 1
	d7 = Fn3077(m, au, w)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		k = au
		l = w
		n = g
		o = W
		p = 6
		goto a
	}
	goto b
ae:
	m.G0 = c + 32
	m.StepsLeft = b
	return 2
}
func Fn3964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, au, av, aw, ax, ay, o, az, aA, aB, aC, T, p, E, F, aD int32
	var aE, aF, aG, aH, aI, aJ, U, aK, aL, aM, q, G, aN, V, aO, aP int32
	var aQ, aR, aS, c, aT, aU, aV, aW, aX, aY, aZ, a0, a1, W, e, g int32
	var i, X, H, I, Y, J, a2, a3, a4, a5, a6, a7, a8, j, a9, K int32
	var ba, bb, L, bc, bd, be, k, r, N, bf, Z, bg, bh, bi, bj, bk int32
	var aa, bl, bm, s, O, bn, bo, bp, bq, br, bs, bt, bu, ab, bv, bw int32
	var ac, bx, by, bz, bA, bB, bC, bD, ad, bE, bF, bG, ae, bH, l, bI int32
	var n, bJ, af, bK, bL, bM, bN, bO, P, bP, bQ, bR, t, u, ag, bS int32
	var bT, bU, bV, bW, bX, bY, ah, bZ, v, b0, b1, b2, ai, b3, b4, aj int32
	var ak, b5, b6, b7, b8, b9, ca, cb, Q, cc, cd, ce, R, al, cf, h int32
	var cg, w, ch, ci, cj, ck, S, cl, am, an, ao, ap, aq, cm, cn, co int32
	var ar, cp, x, y, z, A, B, C, cq, cr, cs, ct, cu, cv, d, cw int32
	var cx, cy, as, cz, at, cA, cB, cC, cD, cE, cF, cG, D, cH, cI, cJ int32
	f = 0
	au = m.G1
	if au == 2 {
		goto f
	}
	T = l0
	p = l1
	E = l2
	F = l3
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	U = f
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	q = T
	G = p
k:
	aN = m.G1
	V = 0
	if base.B2i32(aN == V)|base.B2i32(U == V) != 0 {
		goto l
	}
	at = q
m:
	cA = m.G1
	if cA == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	T = az
	p = aA
	E = aB
	F = aC
	goto g
o:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = F
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	m.StepsLeft = b
	return 0
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	U = aJ
	goto i
j:
	aL = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(p+12)))
	q = aL
	G = aM
	goto k
l:
	aO = m.G1
	if aO == 2 {
		goto p
	}
	W = f
	e = q
	g = E
	i = F
	X = f
	H = f
	I = f
	Y = f
	J = G
q:
	a2 = m.G1
	if a2 == 2 {
		goto r
	}
	j = f
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	k = W
	r = X
	N = Y
u:
	bf = m.G1
	Z = 0
	if base.B2i32(bf == Z)|base.B2i32(j == Z) != 0 {
		goto v
	}
	l = I
w:
	bI = m.G1
	if bI != 0 {
		goto x
	}
	n = e + 8
y:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	h = k
A:
	cg = m.G1
	if cg == 0 {
		goto B
	}
	w = i
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
E:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 2) != 0 {
		goto F
	}
b:
	ck = m.G1
	if ck == 0 {
		goto G
	}
	ap = h
	aq = g
H:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
	ar = e
J:
	cp = m.G1
	if cp == 0 {
		as = ar
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cz = m.G1
	if cz == 1 {
		goto o
	}
	at = as
	goto m
p:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 36
	aS = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = a1
	e = aT
	g = aU
	i = aV
	X = aW
	H = aX
	I = aZ
	Y = aY
	J = a0
	goto q
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = C
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 36
	as = 0
	goto d
r:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	j = a8
	goto s
t:
	K = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if ba&32 != 0 {
		goto K
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K+20)))
	L = bb
L:
	bc = *(*int32)(unsafe.Add(a, uint32(L+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	be = *(*int32)(unsafe.Add(a, _consts[52]))
	k = be
	r = bd
	N = bc
	goto u
K:
	L = K + 12
	goto L
v:
	bg = m.G1
	if bg == 2 {
		goto M
	}
	s = r
	O = k
N:
	bn = m.G1
	bo = m.G1
	if bo == 2 {
		goto O
	}
	ab = 0
P:
	if base.B2i32(bn == 0)|base.B2i32(ab == 0) != 0 {
		goto Q
	}
	ac = s
R:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = m.G1
	if bH == 1 {
		x = k
		y = g
		z = i
		A = H
		B = I
		C = 0
		goto a
	}
	l = ae
	goto w
M:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	s = bl
	O = bm
	goto N
T:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = O
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	ae = 0
	goto e
O:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ab = bu
	goto P
Q:
	m.StepsLeft = b - 1
	bv = Fn8485(m, s, O, 2)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto T
	}
	ac = bv
	goto R
S:
	ae = ac
	goto e
x:
	n = H
	goto y
z:
	af = 0
	bK = m.G1
	if bK == 2 {
		goto U
	}
	t = g
	u = i
	ag = af
V:
	bS = m.G1
	if bS == 2 {
		goto W
	}
	ah = af
X:
	bZ = m.G1
	if bZ != 0 {
		goto Y
	}
	v = 2
Z:
	b0 = m.G1
	if b0 == 0 {
		goto aa
	}
ab:
	b2 = m.G1
	ai = 0
	if base.B2i32(b2 == ai)|base.B2i32(ah == ai) != 0 {
		goto ac
	}
	aj = v
ad:
	ak = aj
ae:
	b5 = m.G1
	if b5 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = 1
	cf = m.G1
	if cf == al {
		x = k
		y = g
		z = i
		A = n
		B = l
		C = al
		goto a
	}
	h = R
	goto A
U:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(P)+8))
	t = bP
	u = bQ
	ag = bR
	goto V
ag:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = v
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	R = 0
	goto c
W:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	ah = bY
	goto X
Y:
	v = ag
	goto Z
aa:
	switch t {
	case 0:
		ak = v
		goto ae
	case 1:
		goto ah
	default:
	}
	goto ab
ah:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	R = b1
	goto c
ac:
	m.StepsLeft = b - 1
	b3 = Fn3068(m, t, u)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ag
	}
	aj = b3
	goto ad
af:
	R = ak
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	w = base.B2i32(h == 0)
	goto C
D:
	if w != 0 {
		goto b
	}
	if h&3 != 0 {
		goto b
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn4467(m, e, h)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		x = h
		y = g
		z = w
		A = n
		B = l
		C = 2
		goto a
	}
	goto b
G:
	S = e + 12
	cl = *(*int32)(unsafe.Add(a, uint32(S)))
	am = 2
	if am <= g {
		goto ai
	}
	an = 0
aj:
	ao = cl&-3 | an
	*(*int32)(unsafe.Add(a, uint32(S))) = ao
	ap = S
	aq = ao
	goto H
ai:
	an = am
	goto aj
I:
	m.StepsLeft = b - 1
	cn = Fn3960(m, e, r, N, l, J)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		x = ap
		y = aq
		z = w
		A = n
		B = l
		C = 3
		goto a
	}
	ar = cn
	goto J
n:
	m.StepsLeft = b
	return at
}
func Fn4052(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cq, cr, cs, ct, cu, F, cv, cw, cx, cy, j, a3, a4, a5, cz int32
	var cA, cB, cC, cD, cE, cF, e, cG, cH, a6, a7, p, cI, k, aj, t int32
	var cJ, a8, ak, cK, cL, cM, cN, cO, al, cP, cQ, cR, l, a9, am, cS int32
	var cT, cU, cV, cW, cX, cY, an, cZ, c0, ba, bb, c1, ao, ap, c2, bc int32
	var aq, c3, c4, o, c5, ar, c6, c7, c8, c9, bd, da, be, bf, db, bg int32
	var bh, bi, dc, dd, de, df, dg, dh, as, di, dj, dk, at, dl, d, dm int32
	var dn, u, do, bj, dp, G, dq, dr, ds, dt, du, H, dv, dw, dx, dy int32
	var au, bk, bl, bm, dz, dA, dB, dC, dD, dE, dF, av, dG, dH, aw, dI int32
	var I, J, ax, K, dJ, bn, dK, dL, L, dM, dN, bo, bp, dO, dP, bq int32
	var dQ, br, bs, dR, bt, bu, dS, dT, dU, dV, dW, dX, N, dY, dZ, d0 int32
	var bv, bw, d1, ay, d2, az, d3, bx, v, d4, d5, d6, d7, d8, w, d9 int32
	var ea, eb, ec, ed, O, by, bz, bA, bB, ee, ef, eg, eh, ei, ej, ek int32
	var P, el, em, bC, bD, bE, aA, en, eo, x, y, z, Q, ep, bF, R int32
	var eq, bG, er, es, A, et, bH, q, bI, eu, bJ, S, ev, ew, bK, ex int32
	var r, ey, aB, ez, bL, eA, eB, aC, eC, eD, bM, eE, aD, aE, aF, aG int32
	var eF, eG, eH, eI, eJ, eK, B, eL, eM, eN, bN, eO, T, eP, eQ, eR int32
	var c, eS, U, eT, eU, eV, eW, eX, V, eY, eZ, e0, e1, aH, bO, bP int32
	var bQ, e2, e3, e4, e5, e6, e7, e8, aI, e9, fa, aJ, fb, W, X, aK int32
	var Y, fc, bR, fd, fe, Z, ff, fg, bS, bT, fh, fi, bU, fj, bV, bW int32
	var fk, bX, bY, fl, fm, fn, fo, fp, fq, aa, fr, fs, ft, bZ, fu, ab int32
	var fv, fw, fx, aL, fy, b0, fz, fA, fB, fC, fD, aM, fE, fF, fG, ac int32
	var aN, b1, fH, fI, fJ, fK, fL, fM, fN, b2, fO, fP, aO, fQ, b3, b4 int32
	var fR, fS, b5, fT, fU, fV, fW, fX, fY, fZ, aP, f0, f1, f2, b6, f3 int32
	var ad, f4, aQ, f5, f6, f7, f8, f9, aR, ga, gb, gc, aS, n, b7, gd int32
	var ge, gf, gg, gh, gi, gj, aT, gk, gl, aU, b8, ae, gm, gn, gp, b9 int32
	var gq, gr, aV, gs, af, gt, ca, gu, cb, gv, cc, gw, cd, ce, cf, gx int32
	var gy, gz, gA, gB, gC, aW, gD, gE, gF, cg, gG, aX, gH, s, gI, gJ int32
	var ch, gK, gL, gM, gN, gO, ag, gP, gQ, gR, gS, aY, aZ, C, ci, gT int32
	var gU, gV, gW, gX, gY, gZ, cj, g0, g1, a0, a1, g2, ck, g3, g4, cl int32
	var g5, g6, g7, g8, g9, ha, hb, ah, hc, hd, he, cm, hf, a2, hg, D int32
	var hh, hi, hj, hk, hl, hm, cn, hn, co, ho, hp, cp, hq, f, g, h int32
	var i, hr, hs, ht, hu, hv, hw, ai, hx, hy, hz int32
	_, _, _ = hi, hl, ho
	E = 0
	cq = m.G1
	if cq == 2 {
		goto s
	}
	j = l0
	a3 = E
	a4 = E
	a5 = E
t:
	cz = m.G1
	if cz == 2 {
		goto u
	}
	e = E
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
	k = a3
	aj = a4
	t = a5
x:
	cJ = m.G1
	a8 = 0
	if base.B2i32(cJ == a8)|base.B2i32(e == a8) != 0 {
		goto y
	}
	d = aj
z:
	dm = m.G1
	if dm == 0 {
		goto A
	}
	u = j
B:
	do = m.G1
	if u != 0 {
		goto C
	}
	bj = 1
D:
	if bj != 0 {
		goto E
	}
	az = u
F:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	T = az
H:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	c = T
J:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	ab = k
L:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	aL = ab
N:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
	ad = aL
P:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 7) != 0 {
		goto Q
	}
	aX = ad
R:
	gH = m.G1
	if gH != 0 {
		goto S
	}
	s = base.B2i32(aX&-3 == 0)
T:
	gI = m.G1
	if gI == 0 {
		goto U
	}
V:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(e == 8) != 0 {
		goto W
	}
	a2 = d
X:
	hg = m.G1
	if hg == 0 {
		cn = a2
		goto Y
	}
	D = a2
Z:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(e == 9) != 0 {
		goto aa
	}
ab:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 10) != 0 {
		goto ac
	}
ad:
	cn = D
Y:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(e == 11) != 0 {
		goto ae
	}
af:
	cp = c
ag:
	hq = m.G1
	if hq == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	cw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = cv
	a3 = cy
	a4 = cw
	a5 = cx
	goto t
a:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = i
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = f
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = t
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 16
	m.StepsLeft = b
	return 0
u:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	e = cF
	goto v
w:
	cH = m.G0
	a6 = cH - 16
	m.G0 = a6
	if j == 0 {
		goto f
	}
	if j&3 != 0 {
		goto f
	}
	p = j + 4
b:
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	k = cI
	aj = p
	t = a6
	goto x
f:
	switch j {
	case 0:
		p = 18725124
		goto b
	default:
	case 2:
		goto ai
	case 6:
		goto aj
	}
	if j&1 != 0 {
		goto ak
	}
	a7 = 18726620
al:
	p = a7
	goto b
aj:
	p = 18725120
	goto b
ai:
	p = 18725116
	goto b
ak:
	a7 = 18725052
	goto al
y:
	ak = 0
	cK = m.G1
	if cK == 2 {
		goto am
	}
	l = j
	a9 = ak
	am = ak
an:
	cS = m.G1
	if cS == 2 {
		goto ao
	}
	an = ak
ap:
	cZ = m.G1
	if cZ == 0 {
		goto aq
	}
	ap = a9
ar:
	c2 = m.G1
	bc = 0
	if base.B2i32(c2 == bc)|base.B2i32(an == bc) != 0 {
		goto as
	}
	o = ap
at:
	c5 = m.G1
	if c5 != 0 {
		goto au
	}
	ar = base.B2i32(o == 0)
av:
	c6 = m.G1
	if c6 == 0 {
		goto aw
	}
ax:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(an == 1) != 0 {
		goto ay
	}
	be = o
az:
	bf = be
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
		f = j
		g = k
		h = aj
		i = 0
		goto a
	}
	d = at
	goto z
am:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	cQ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(al)+4))
	l = cP
	a9 = cR
	am = cQ
	goto an
g:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bi
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(as))) = l
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bh
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	at = 0
	goto c
ao:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	an = cY
	goto ap
aq:
	c0 = base.B2i32(l == 0)
	if l == 0 {
		ao = c0
		goto d
	}
	ba = l & 3
	if ba != 0 {
		ao = ba
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	c1 = base.B2i32(bb&31 != 5)
	if bb&31 != 5 {
		ao = c1
		goto d
	}
	at = l
	goto c
d:
	ap = ao
	goto ar
as:
	aq = 0
	m.StepsLeft = b - 1
	c3 = Fn8625(m, l, 3473, aq, aq)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bg = ap
		bh = am
		bi = aq
		goto g
	}
	o = c3
	goto at
au:
	ar = am
	goto av
aw:
	if ar != 0 {
		goto h
	}
	if o&3 != 0 {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if c7&31 == 5 {
		bf = o
		goto aA
	}
h:
	goto ax
ay:
	m.StepsLeft = b - 1
	c9 = Fn6072(m, l)
	a = m.M
	b = m.StepsLeft
	bd = 1
	da = m.G1
	if da == bd {
		bg = o
		bh = ar
		bi = bd
		goto g
	}
	be = c9
	goto az
aB:
	at = bf
	goto c
A:
	dn = *(*int32)(unsafe.Add(a, uint32(d+12)))
	u = dn
	goto B
C:
	bj = do
	goto D
E:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 1) != 0 {
		goto aC
	}
	ay = u
aD:
	d2 = m.G1
	if d2 == 0 {
		cp = ay
		goto ag
	}
	az = ay
	goto F
aC:
	G = 0
	dq = m.G1
	if dq == 2 {
		goto aE
	}
	au = k
	bk = G
	bl = G
	bm = G
aF:
	dz = m.G1
	if dz == 2 {
		goto aG
	}
	av = G
aH:
	dG = m.G1
	if dG == 0 {
		goto aI
	}
	I = au
	J = bk
	ax = bl
	K = bm
aJ:
	dJ = m.G1
	bn = 0
	if base.B2i32(dJ == bn)|base.B2i32(av == bn) != 0 {
		goto aK
	}
	L = I
aL:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto aM
	}
	bo = base.B2i32(L == 2)
aN:
	if bo != 0 {
		goto aO
	}
	bp = 1
aP:
	if bp != 0 {
		goto aQ
	}
	bs = J
aR:
	dR = m.G1
	if dR == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bw = 1
	d1 = m.G1
	if d1 == bw {
		f = u
		g = k
		h = d
		i = bw
		goto a
	}
	ay = bv
	goto aD
aE:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(H)))
	dw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(H)+8))
	au = dv
	bk = dy
	bl = dw
	bm = dx
	goto aF
j:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bu
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bv = 0
	goto i
aG:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	av = dF
	goto aH
aI:
	dH = m.G0
	aw = dH - 16
	m.G0 = aw
	m.StepsLeft = b - 1
	dI = Fn6056(m, au)
	a = m.M
	b = m.StepsLeft
	I = dI
	J = 2
	ax = aw
	K = aw + 15
	goto aJ
aK:
	m.StepsLeft = b - 1
	dK = Fn8430(m, I, K, 4644)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bt = I
		bu = 0
		goto j
	}
	L = dK
	goto aL
aM:
	bo = K
	goto aN
aO:
	bp = dM
	goto aP
aQ:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(av == 1) != 0 {
		goto aT
	}
	br = J
aU:
	bs = br
	goto aR
aT:
	m.StepsLeft = b - 1
	dP = Fn7560(m, L)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dQ = m.G1
	if dQ == bq {
		bt = L
		bu = bq
		goto j
	}
	br = dP
	goto aU
aS:
	m.G0 = ax + 16
	bv = bs
	goto i
G:
	bx = 2
	v = 0
	d4 = m.G1
	if d4 == bx {
		goto aV
	}
	O = bx
	by = v
	bz = v
	bA = v
	bB = v
aW:
	ee = m.G1
	if ee == 2 {
		goto aX
	}
	P = v
aY:
	el = m.G1
	if el == 0 {
		goto aZ
	}
	x = by
	y = bz
	z = bA
	Q = bB
a0:
	ep = m.G1
	if ep == 0 {
		goto a1
	}
	R = O
a2:
	eq = m.G1
	bG = 0
	if base.B2i32(eq == bG)|base.B2i32(P == bG) != 0 {
		goto a3
	}
	A = x
a4:
	et = m.G1
	if et == 0 {
		goto a5
	}
	q = R
	bI = A
a6:
	eu = m.G1
	if eu == 0 {
		goto a7
	}
	S = bI
a8:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(P == 1) != 0 {
		goto a9
	}
	r = S
ba:
	ey = m.G1
	if ey == 0 {
		goto bb
	}
	aB = y
bc:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(P == 2) != 0 {
		goto bd
	}
	aC = q
be:
	eC = m.G1
	if eC == 0 {
		goto bf
	}
bg:
	bM = r
bh:
	eE = m.G1
	if eE == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eO = m.G1
	if eO == 1 {
		f = az
		g = k
		h = d
		i = 2
		goto a
	}
	T = bN
	goto H
aV:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ea = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(w)+4))
	O = d9
	by = ed
	bz = ea
	bA = eb
	bB = ec
	goto aW
e:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = aG
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = Q
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 20
	bN = 0
	goto k
aX:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	P = ek
	goto aY
aZ:
	em = m.G0
	bC = em - 16
	m.G0 = bC
	bD = O + 17
	bE = 24
	if uint32(bE) < uint32(bD) {
		goto bj
	}
	aA = bE
bk:
	m.StepsLeft = b - 1
	en = Fn4579(m, aA)
	a = m.M
	b = m.StepsLeft
	eo = *(*int32)(unsafe.Add(a, _consts[2]))
	x = base.B2i32(en == 0)
	y = aA
	z = bC
	Q = eo
	goto a0
bj:
	aA = bD
	goto bk
a1:
	if x != 0 {
		q = O
		bI = x
		goto a6
	}
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bF
	R = bF
	goto a2
a3:
	m.StepsLeft = b - 1
	er = Fn4462(m, R, Q, 5, y)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		aD = R
		aE = x
		aF = y
		aG = 0
		goto e
	}
	A = er
	goto a4
a5:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(A+16))) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(A+12))) = bH
	bM = A
	goto bh
a7:
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bJ
	S = bJ
	goto a8
a9:
	m.StepsLeft = b - 1
	ew = Fn4462(m, S, Q, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bK = 1
	ex = m.G1
	if ex == bK {
		aD = q
		aE = S
		aF = y
		aG = bK
		goto e
	}
	r = ew
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(r+20))) = q
	*(*int64)(unsafe.Add(a, uint32(r+12))) = 0
	aB = r + 16
	goto bc
bd:
	bL = 1
	m.StepsLeft = b - 1
	eA = Fn4617(m, q, bL)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bL {
		aD = q
		aE = r
		aF = aB
		aG = 2
		goto e
	}
	aC = eA
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(eD)
	goto bg
bi:
	m.G0 = z + 16
	bN = bM
	goto k
I:
	m.StepsLeft = b - 1
	eQ = Fn7565(m, T, 16942866, 2)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		f = T
		g = k
		h = d
		i = 3
		goto a
	}
	c = eQ
	goto J
K:
	U = 0
	eT = m.G1
	if eT == 2 {
		goto bl
	}
	aH = k
	bO = U
	bP = U
	bQ = U
bm:
	e2 = m.G1
	if e2 == 2 {
		goto bn
	}
	aI = U
bo:
	e9 = m.G1
	if e9 == 0 {
		goto bp
	}
	W = aH
	X = bO
	aK = bP
	Y = bQ
bq:
	fc = m.G1
	bR = 0
	if base.B2i32(fc == bR)|base.B2i32(aI == bR) != 0 {
		goto br
	}
	Z = W
bs:
	ff = m.G1
	fg = m.G1
	if fg != 0 {
		goto bt
	}
	bS = base.B2i32(Z == 2)
bu:
	if bS != 0 {
		goto bv
	}
	bT = 1
bw:
	if bT != 0 {
		goto bx
	}
	bW = X
by:
	fk = m.G1
	if fk == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fu = m.G1
	if fu == 1 {
		f = c
		g = k
		h = d
		i = 4
		goto a
	}
	ab = bZ
	goto L
bl:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 16
	eX = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(V)))
	eZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aH = eY
	bO = e1
	bP = eZ
	bQ = e0
	goto bm
m:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = bY
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	bZ = 0
	goto l
bn:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	aI = e8
	goto bo
bp:
	fa = m.G0
	aJ = fa - 16
	m.G0 = aJ
	m.StepsLeft = b - 1
	fb = Fn6056(m, aH)
	a = m.M
	b = m.StepsLeft
	W = fb
	X = 2
	aK = aJ
	Y = aJ + 15
	goto bq
br:
	m.StepsLeft = b - 1
	fd = Fn8430(m, W, Y, 4644)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		bX = W
		bY = 0
		goto m
	}
	Z = fd
	goto bs
bt:
	bS = Y
	goto bu
bv:
	bT = ff
	goto bw
bx:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(aI == 1) != 0 {
		goto bA
	}
	bV = X
bB:
	bW = bV
	goto by
bA:
	m.StepsLeft = b - 1
	fi = Fn7560(m, Z)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fj = m.G1
	if fj == bU {
		bX = Z
		bY = bU
		goto m
	}
	bV = fi
	goto bB
bz:
	m.G0 = aK + 16
	bZ = bW
	goto l
M:
	m.StepsLeft = b - 1
	fw = Fn7633(m, c, ab)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		f = c
		g = ab
		h = d
		i = 5
		goto a
	}
	aL = fw
	goto N
O:
	b0 = 0
	fz = m.G1
	if fz == 2 {
		goto bC
	}
	ac = 17013873
	aN = 1
	b1 = b0
bD:
	fH = m.G1
	if fH == 2 {
		goto bE
	}
	b2 = b0
bF:
	fO = m.G1
	if fO == 0 {
		goto bG
	}
	aO = b1
bH:
	fQ = m.G1
	b3 = 0
	if base.B2i32(fQ == b3)|base.B2i32(b2 == b3) != 0 {
		goto bI
	}
	b5 = ac
bJ:
	fT = m.G1
	if fT == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f3 = m.G1
	if f3 == 1 {
		f = c
		g = aL
		h = d
		i = 6
		goto a
	}
	ad = b6
	goto P
bC:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 12
	fD = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(aM)))
	fF = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	ac = fE
	aN = fF
	b1 = fG
	goto bD
bL:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = b4
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = ac
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 12
	b6 = 0
	goto n
bE:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	b2 = fN
	goto bF
bG:
	fP = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = fP
	goto bH
bI:
	b4 = 0
	m.StepsLeft = b - 1
	fR = Fn7552(m, aO, ac, aN, b4)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto bL
	}
	b5 = fR
	goto bJ
bK:
	b6 = b5
	goto n
Q:
	aQ = 0
	f5 = m.G1
	if f5 == 2 {
		goto bM
	}
	aS = d
	n = ad
	b7 = aQ
bN:
	gd = m.G1
	if gd == 2 {
		goto bO
	}
	aT = aQ
bP:
	gk = m.G1
	if gk == 0 {
		goto bQ
	}
	b8 = aQ
	ae = b7
bR:
	gm = m.G1
	if gm == 0 {
		goto bS
	}
bT:
	gp = m.G1
	b9 = 0
	if base.B2i32(gp == b9)|base.B2i32(aT == b9) != 0 {
		goto bU
	}
	aV = n
bV:
	gs = m.G1
	if gs == 0 {
		goto bW
	}
bX:
	af = aV
bY:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aT == 1) != 0 {
		goto bZ
	}
	cc = af
b0:
	gw = m.G1
	if gw == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gG = m.G1
	if gG == 1 {
		f = c
		g = ad
		h = d
		i = 7
		goto a
	}
	aX = cg
	goto R
bM:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 12
	f9 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(aR)))
	gb = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aS = ga
	n = gb
	b7 = gc
	goto bN
p:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = cf
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aS
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = ae
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 12
	cg = 0
	goto o
bO:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	aT = gj
	goto bP
bQ:
	gl = m.G0
	aU = gl - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = n
	b8 = base.B2i32(n == 0)
	ae = aU
	goto bR
bS:
	if b8 != 0 {
		goto q
	}
	if n&3 != 0 {
		goto q
	}
	gn = *(*int32)(unsafe.Add(a, uint32(n)))
	if gn&31 == 5 {
		af = n
		goto bY
	}
q:
	goto bT
bU:
	m.StepsLeft = b - 1
	gq = Fn6094(m, n, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		ce = n
		cf = 0
		goto p
	}
	aV = gq
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aV
	goto bX
bZ:
	ca = 0
	m.StepsLeft = b - 1
	gu = Fn7658(m, aS, af, ca, ca)
	a = m.M
	b = m.StepsLeft
	cb = 1
	gv = m.G1
	if gv == cb {
		ce = af
		cf = cb
		goto p
	}
	cc = gu
	goto b0
b1:
	m.G0 = ae + 16
	if cc != -1 {
		goto b2
	}
	cd = 0
b3:
	cg = cd
	goto o
b2:
	cd = 6
	goto b3
S:
	s = aX
	goto T
U:
	if s != 0 {
		D = d
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	goto V
W:
	ch = 0
	gK = m.G1
	if gK == 2 {
		goto b4
	}
	aY = c
	aZ = 16994334
	C = t
	ci = ch
b5:
	gT = m.G1
	if gT == 2 {
		goto b6
	}
	cj = ch
b7:
	g0 = m.G1
	if g0 == 0 {
		goto b8
	}
	a1 = ci
b9:
	g2 = m.G1
	ck = 0
	if base.B2i32(g2 == ck)|base.B2i32(cj == ck) != 0 {
		goto ca
	}
	cl = C
cb:
	g5 = m.G1
	if g5 == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hf = m.G1
	if hf == 1 {
		f = c
		g = s
		h = d
		i = 8
		goto a
	}
	a2 = cm
	goto X
b4:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 16
	gO = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(ag)))
	gQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aY = gP
	aZ = gQ
	C = gR
	ci = gS
	goto b5
cd:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = a1
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 16
	cm = 0
	goto r
b6:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	cj = gZ
	goto b7
b8:
	g1 = m.G0
	a0 = g1 - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = C
	a1 = a0
	goto b9
ca:
	m.StepsLeft = b - 1
	g3 = Fn7440(m, aY, aZ, C)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto cd
	}
	cl = g3
	goto cb
cc:
	m.G0 = a1 + 16
	cm = cl
	goto r
aa:
	m.StepsLeft = b - 1
	hi = Fn7565(m, c, 16993965, 2)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		f = c
		g = s
		h = D
		i = 9
		goto a
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	hl = Fn7633(m, c, D)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		f = c
		g = s
		h = D
		i = 10
		goto a
	}
	goto ad
ae:
	co = 1
	m.StepsLeft = b - 1
	ho = Fn7565(m, c, 16942009, co)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == co {
		f = c
		g = s
		h = cn
		i = 11
		goto a
	}
	goto af
ah:
	m.G0 = t + 16
	m.StepsLeft = b
	return cp
}
func Fn4103(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bO, bP, bQ, bR, bS, u, bT, bU, bV, bW, bX, c, aK, aL, ab int32
	var ac, bY, bZ, b0, b1, b2, b3, b4, e, b5, b6, v, b7, aM, w, C int32
	var b8, aN, ad, b9, aO, aP, D, f, ca, aQ, E, cb, cc, cd, ce, cf int32
	var x, cg, ch, ci, cj, ck, ae, F, aR, af, aS, cl, cm, cn, co, cp int32
	var cq, cr, ag, cs, aT, ah, ai, aj, ct, aU, cu, cv, q, cw, aV, cx int32
	var cy, aW, ak, cz, aX, cA, cB, aY, aZ, a0, cC, cD, cE, cF, cG, cH int32
	var y, cI, cJ, cK, a1, cL, d, cM, cN, cO, G, z, cP, al, cQ, cR int32
	var cS, cT, cU, a2, cV, cW, H, a3, cX, cY, cZ, c0, c1, c2, c3, a4 int32
	var c4, a5, n, a6, c5, c6, c7, a7, c8, c9, am, da, a8, db, dc, dd int32
	var de, df, dg, dh, a9, di, dj, dk, ba, bb, dl, bc, dm, I, dn, do int32
	var dp, dq, dr, ds, an, dt, du, dv, J, ao, ap, dw, dx, dy, dz, dA int32
	var dB, dC, dD, bd, be, dE, dF, bf, dG, dH, dI, dJ, dK, dL, dM, aq int32
	var dN, dO, dP, bg, dQ, g, dR, dS, K, dT, dU, dV, dW, dX, dY, ar int32
	var dZ, d0, d1, L, as, N, d2, d3, d4, d5, d6, d7, d8, at, d9, bh int32
	var ea, eb, ec, bi, ed, ee, bj, ef, eg, eh, ei, ej, ek, au, el, em int32
	var en, bk, eo, av, ep, bl, eq, er, es, et, eu, O, ev, ew, ex, ey int32
	var P, aw, ax, bm, ez, eA, eB, eC, eD, eE, eF, bn, eG, eH, ay, eI int32
	var bo, az, eJ, eK, bp, eL, eM, eN, eO, eP, eQ, eR, Q, eS, eT, eU int32
	var bq, eV, aA, eW, eX, eY, eZ, e0, e1, br, e2, e3, R, aB, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, bs, fc, fd, bt, fe, ff, fg, fh, fi, fj int32
	var fk, bu, fl, fm, fn, bv, fo, o, fp, S, fq, aC, bw, bx, A, T int32
	var fr, fs, ft, fu, by, r, fv, U, fw, aD, fx, fy, fz, fA, fB, bz int32
	var fC, fD, V, bA, fE, fF, fG, fH, fI, fJ, fK, bB, fL, bC, p, bD int32
	var fM, fN, fO, bE, fP, fQ, aE, fR, bF, fS, fT, fU, fV, fW, fX, fY int32
	var bG, fZ, f0, f1, bH, f2, s, f3, f4, bI, f5, f6, f7, f8, f9, W int32
	var ga, gb, gc, gd, aF, aG, X, bJ, ge, gf, gg, gh, gi, gj, gk, bK int32
	var gl, gm, aH, aI, gn, bL, gp, gq, gr, gs, gt, gu, gv, gw, gx, Y int32
	var gy, gz, gA, gB, Z, aa, gC, gD, gE, gF, gG, gH, gI, gJ, aJ, gK int32
	var gL, gM, gN, gO, gP, gQ, gR, bM, gS, gT, gU, gV, gW, gX, gY, bN int32
	var gZ, g0, g1, g2, g3, g4, g5, h, i, j, k, l, g6, g7, g8, g9 int32
	var ha, hb, B, hc, hd, he int32
	_, _ = ec, gp
	t = 0
	bO = m.G1
	if bO == 2 {
		goto q
	}
	c = l0
	aK = t
	aL = t
	ab = t
	ac = t
r:
	bY = m.G1
	if bY == 2 {
		goto s
	}
	e = t
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	D = aK
	f = aL
v:
	ca = m.G1
	aQ = 0
	if base.B2i32(ca == aQ)|base.B2i32(e == aQ) != 0 {
		goto w
	}
	d = ac
x:
	cM = m.G1
	if cM == 0 {
		goto y
	}
	G = D
	z = ab
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	bc = G
B:
	dm = m.G1
	if dm != 0 {
		goto C
	}
	I = f + 24
D:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	g = z
F:
	dR = m.G1
	if dR == 0 {
		goto G
	}
	K = I
H:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	av = K
J:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	aA = av
L:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	o = c
N:
	fp = m.G1
	if fp != 0 {
		goto O
	}
	S = base.B2i32(o == 2)
P:
	fq = m.G1
	if fq == 0 {
		goto Q
	}
	A = o
	T = S
R:
	fr = m.G1
	if fr|T == 0 {
		r = A >> 1
		goto S
	}
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
	by = A
U:
	r = by
S:
	fv = m.G1
	if fv != 0 {
		goto V
	}
	U = f + 28
W:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
	s = U
Y:
	f3 = m.G1
	if f3 == 0 {
		goto Z
	}
aa:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
ac:
	Z = r
	aa = s
c:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(e == 9) != 0 {
		goto ad
	}
ae:
	g5 = m.G1
	if g5 == 0 {
		goto af
	}
	m.StepsLeft = b
	return
q:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bT
	aK = bX
	aL = bU
	ab = bV
	ac = bW
	goto r
a:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = l
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 20
	m.StepsLeft = b
	return
s:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	e = b4
	goto t
u:
	b6 = m.G0
	v = b6 - 32
	m.G0 = v
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = b7
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	w = c + 4
b:
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if C == 0 {
		goto ag
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if b8&8220 != 0 {
		goto ah
	}
	aO = C
ai:
	aP = aO
aj:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aP
	D = v + 16
	f = v
	goto v
d:
	switch c {
	case 0:
		w = 18725124
		goto b
	default:
	case 2:
		goto ak
	case 6:
		goto al
	}
	if c&1 != 0 {
		goto am
	}
	aM = 18726620
an:
	w = aM
	goto b
al:
	w = 18725120
	goto b
ak:
	w = 18725116
	goto b
am:
	aM = 18725052
	goto an
ag:
	aP = 0
	goto aj
ah:
	aN = C
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if b9&8220 != 0 {
		aN = ad
		goto ao
	}
	aO = ad
	goto ai
w:
	E = 0
	cb = m.G1
	if cb == 2 {
		goto ap
	}
	ae = 16993931
	F = D
	aR = E
	af = E
	aS = E
aq:
	cl = m.G1
	if cl == 2 {
		goto ar
	}
	ag = E
as:
	cs = m.G1
	if cs == 0 {
		goto at
	}
	ai = aR
	aj = aS
au:
	ct = m.G1
	aU = 0
	if base.B2i32(ct == aU)|base.B2i32(ag == aU) != 0 {
		goto av
	}
	q = ai
aw:
	cw = m.G1
	if cw == 0 {
		goto ax
	}
	ak = af
ay:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(ag == 1) != 0 {
		goto az
	}
aA:
	cB = m.G1
	if cB == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cL = m.G1
	if cL == 1 {
		h = c
		i = D
		j = ab
		k = ac
		l = 0
		goto a
	}
	d = a1
	goto x
ap:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 20
	cf = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	ch = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ae = cg
	F = ck
	aR = ch
	af = ci
	aS = cj
	goto aq
f:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = a0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aj
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 20
	a1 = 0
	goto e
ar:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	ag = cr
	goto as
at:
	aT = m.G0
	ah = aT - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = F
	ai = aT
	aj = ah
	goto au
av:
	m.StepsLeft = b - 1
	cu = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aY = ai
		aZ = af
		a0 = 0
		goto f
	}
	q = cu
	goto aw
ax:
	aV = q + 16
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if cx&32 != 0 {
		goto aC
	}
	aW = aV
aD:
	ak = aW
	goto ay
aC:
	cy = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cy
	goto aD
az:
	m.StepsLeft = b - 1
	Fn7445(m, q, ak, ae, F)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cA = m.G1
	if cA == aX {
		aY = q
		aZ = ak
		a0 = aX
		goto f
	}
	goto aA
aB:
	m.G0 = aj + 16
	a1 = q
	goto e
y:
	cN = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cO
	G = f + 24
	z = cN
	goto z
A:
	al = 0
	cQ = m.G1
	if cQ == 2 {
		goto aE
	}
	H = G
	a3 = al
aF:
	cX = m.G1
	if cX == 2 {
		goto aG
	}
	a4 = al
aH:
	c4 = m.G1
	if c4 == 0 {
		goto aI
	}
	n = a3
	a6 = al
aJ:
	c5 = m.G1
	if c5 == 0 {
		goto aK
	}
aL:
	c7 = m.G1
	a7 = 0
	if base.B2i32(c7 == a7)|base.B2i32(a4 == a7) != 0 {
		goto aM
	}
	am = n
aN:
	da = m.G1
	if da == 0 {
		goto aO
	}
aP:
	a8 = am
aQ:
	db = m.G1
	if db == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bb = 1
	dl = m.G1
	if dl == bb {
		h = c
		i = G
		j = z
		k = d
		l = bb
		goto a
	}
	bc = ba
	goto B
aE:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(a2)))
	cW = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	H = cV
	a3 = cW
	goto aF
aS:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = H
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = n
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	ba = 0
	goto g
aG:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a4 = c3
	goto aH
aI:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	n = a5
	a6 = base.B2i32(a5 == 0)
	goto aJ
aK:
	if a6 != 0 {
		goto h
	}
	if n&3 != 0 {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c6&31 == 5 {
		a8 = n
		goto aQ
	}
h:
	goto aL
aM:
	m.StepsLeft = b - 1
	c8 = Fn6094(m, n, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aS
	}
	am = c8
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	goto aP
aR:
	ba = a8
	goto g
C:
	I = bc
	goto D
E:
	do = m.G1
	if do == 2 {
		goto aT
	}
	J = 1
	ao = I
	ap = z
aU:
	dw = m.G1
	dx = m.G1
	if dx == 2 {
		goto aV
	}
	bd = 0
aW:
	if base.B2i32(dw == 0)|base.B2i32(bd == 0) != 0 {
		goto aX
	}
	bf = J
aY:
	dG = m.G1
	if dG == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dQ = m.G1
	if dQ == 1 {
		h = c
		i = I
		j = z
		k = d
		l = 2
		goto a
	}
	g = bg
	goto F
aT:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 12
	ds = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	du = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(an)+8))
	J = dt
	ao = du
	ap = dv
	goto aU
a0:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = be
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = J
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	bg = 0
	goto i
aV:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bd = dD
	goto aW
aX:
	be = 0
	m.StepsLeft = b - 1
	dE = Fn6086(m, J, ao, ap, be)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto a0
	}
	bf = dE
	goto aY
aZ:
	bg = bf
	goto i
G:
	dS = *(*int32)(unsafe.Add(a, _consts[54]))
	K = dS
	goto H
I:
	dU = m.G1
	if dU == 2 {
		goto a1
	}
	L = g
	as = K
	N = c
a2:
	d2 = m.G1
	if d2 == 2 {
		goto a3
	}
	at = 0
a4:
	d9 = m.G1
	bh = 0
	if base.B2i32(d9 == bh)|base.B2i32(at == bh) != 0 {
		goto a5
	}
a6:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(at == 1) != 0 {
		goto a7
	}
a8:
	ee = m.G1
	if ee == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eo = m.G1
	if eo == 1 {
		h = c
		i = K
		j = g
		k = d
		l = 3
		goto a
	}
	av = bk
	goto J
a1:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 12
	dY = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	L = dZ
	as = d0
	N = d1
	goto a2
k:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bj
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(au))) = L
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = N
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	bk = 0
	goto j
a3:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	at = d8
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn8498(m, L)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bj = 0
		goto k
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	ec = Fn8501(m, L, as, N)
	a = m.M
	b = m.StepsLeft
	bi = 1
	ed = m.G1
	if ed == bi {
		bj = bi
		goto k
	}
	goto a8
a9:
	bk = N
	goto j
K:
	bl = 0
	eq = m.G1
	if eq == 2 {
		goto ba
	}
	P = 2281
	aw = c
	ax = d
	bm = bl
bb:
	ez = m.G1
	if ez == 2 {
		goto bc
	}
	bn = bl
bd:
	eG = m.G1
	if eG == 0 {
		goto be
	}
	ay = bm
bf:
	eI = m.G1
	bo = 0
	if base.B2i32(eI == bo)|base.B2i32(bn == bo) != 0 {
		goto bg
	}
	bp = P
bh:
	eL = m.G1
	if eL == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eV = m.G1
	if eV == 1 {
		h = c
		i = av
		j = g
		k = d
		l = 4
		goto a
	}
	aA = bq
	goto L
ba:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 16
	eu = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(O)))
	ew = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = ev
	aw = ew
	ax = ex
	bm = ey
	goto bb
bj:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = az
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ay
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 16
	bq = 0
	goto l
bc:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bn = eF
	goto bd
be:
	m.StepsLeft = b - 1
	eH = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	ay = eH
	goto bf
bg:
	az = 0
	m.StepsLeft = b - 1
	eJ = Fn8127(m, P, aw, az, ax, az, ay)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto bj
	}
	bp = eJ
	goto bh
bi:
	bq = bp
	goto l
M:
	eX = m.G1
	if eX == 2 {
		goto bk
	}
	R = c
	aB = 174
bl:
	e4 = m.G1
	e5 = m.G1
	if e5 == 2 {
		goto bm
	}
	bs = 0
bn:
	if base.B2i32(e4 == 0)|base.B2i32(bs == 0) != 0 {
		goto bo
	}
	bt = R
bp:
	fe = m.G1
	if fe == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fo = m.G1
	if fo == 1 {
		h = c
		i = aA
		j = g
		k = d
		l = 5
		goto a
	}
	o = bv
	goto N
bk:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 8
	e1 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(br)))
	e3 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	R = e2
	aB = e3
	goto bl
br:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = R
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aB
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 8
	bv = 0
	goto m
bm:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bs = fb
	goto bn
bo:
	m.StepsLeft = b - 1
	fc = Fn8485(m, R, aB, 2)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto br
	}
	bt = fc
	goto bp
bq:
	bv = bt
	goto m
O:
	S = aA
	goto P
Q:
	if S != 0 {
		Z = o
		aa = S
		goto c
	}
	m.StepsLeft = b - 1
	aC = Fn3087(m, o, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aC
	if aC == 2 {
		Z = o
		aa = aC
		goto c
	}
	bw = 1
	m.StepsLeft = b - 1
	bx = Fn3087(m, o, bw)
	a = m.M
	b = m.StepsLeft
	A = bx
	T = base.B2i32(bx&bw == 0)
	goto R
T:
	m.StepsLeft = b - 1
	ft = Fn5901(m, A)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		h = A
		i = T
		j = g
		k = d
		l = 6
		goto a
	}
	by = ft
	goto U
V:
	U = T
	goto W
X:
	aD = 0
	fx = m.G1
	if fx == 2 {
		goto bs
	}
	V = U
	bA = aD
bt:
	fE = m.G1
	if fE == 2 {
		goto bu
	}
	bB = aD
bv:
	fL = m.G1
	if fL == 0 {
		goto bw
	}
	p = bA
	bD = aD
bx:
	fM = m.G1
	if fM == 0 {
		goto by
	}
bz:
	fO = m.G1
	bE = 0
	if base.B2i32(fO == bE)|base.B2i32(bB == bE) != 0 {
		goto bA
	}
	aE = p
bB:
	fR = m.G1
	if fR == 0 {
		goto bC
	}
bD:
	bF = aE
bE:
	fS = m.G1
	if fS == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f2 = m.G1
	if f2 == 1 {
		h = r
		i = U
		j = g
		k = d
		l = 7
		goto a
	}
	s = bH
	goto Y
bs:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 8
	fB = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(bz)))
	fD = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	V = fC
	bA = fD
	goto bt
bG:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = V
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = p
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	bH = 0
	goto n
bu:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bB = fK
	goto bv
bw:
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	p = bC
	bD = base.B2i32(bC == 0)
	goto bx
by:
	if bD != 0 {
		goto o
	}
	if p&3 != 0 {
		goto o
	}
	fN = *(*int32)(unsafe.Add(a, uint32(p)))
	if fN&31 == 5 {
		bF = p
		goto bE
	}
o:
	goto bz
bA:
	m.StepsLeft = b - 1
	fP = Fn6094(m, p, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bG
	}
	aE = fP
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(V))) = aE
	goto bD
bF:
	bH = bF
	goto n
Z:
	if s == 2 {
		Z = r
		aa = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	goto aa
ab:
	bI = 0
	f5 = m.G1
	if f5 == 2 {
		goto bH
	}
	aF = d
	aG = 16904738
	X = f
	bJ = bI
bI:
	ge = m.G1
	if ge == 2 {
		goto bJ
	}
	bK = bI
bK:
	gl = m.G1
	if gl == 0 {
		goto bL
	}
	aI = bJ
bM:
	gn = m.G1
	bL = 0
	if base.B2i32(gn == bL)|base.B2i32(bK == bL) != 0 {
		goto bN
	}
bO:
	gr = m.G1
	if gr == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gB = m.G1
	if gB == 1 {
		h = r
		i = s
		j = g
		k = d
		l = 8
		goto a
	}
	goto ac
bH:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 16
	f9 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(W)))
	gb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aF = ga
	aG = gb
	X = gc
	bJ = gd
	goto bI
bQ:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = 0
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aI
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 16
	goto p
bJ:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	bK = gk
	goto bK
bL:
	gm = m.G0
	aH = gm - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = X
	aI = aH
	goto bM
bN:
	m.StepsLeft = b - 1
	gp = Fn7440(m, aF, aG, X)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto bQ
	}
	goto bO
bP:
	m.G0 = aI + 16
	goto p
ad:
	gD = m.G1
	if gD == 2 {
		goto bR
	}
	aJ = g
bS:
	gK = m.G1
	gL = m.G1
	if gL == 2 {
		goto bT
	}
	bM = 0
bU:
	if base.B2i32(gK == 0)|base.B2i32(bM == 0) != 0 {
		goto bV
	}
bW:
	gT = m.G1
	if gT == 0 {
		goto bX
	}
bY:
	g4 = m.G1
	if g4 == 1 {
		h = Z
		i = aa
		j = g
		k = d
		l = 9
		goto a
	}
	goto ae
bR:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	aJ = gJ
	goto bS
bZ:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + bN
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = aJ
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + bN
	goto bY
bT:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bM = gR
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn4134(m, aJ, 6, 10)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto bZ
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
}
func Fn4197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bd, be, bf, bg, bh, d, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, h, p, k, l, w, x, q, ay, az, aA, S, T int32
	var U, bv, bw, bx, by, bz, bA, bB, y, bC, bD, aB, aC, r, e, z int32
	var bE, aD, A, V, W, bF, aE, aF, bG, bH, X, bI, aG, aH, aI, aJ int32
	var bJ, aK, B, g, aL, c, bK, Y, C, bL, D, bM, E, bN, aM, F int32
	var bO, Z, n, aN, aO, aP, aQ, aa, aR, aS, aT, ab, aU, aV, bP, s int32
	var ac, ad, i, ae, af, aW, G, aX, bQ, H, bR, I, bS, aY, J, bT int32
	var ag, o, aZ, a0, a1, a2, ah, a3, a4, a5, ai, a6, a7, bU, t, a8 int32
	var K, L, N, u, v, O, bV, bW, a9, bX, P, bY, aj, bZ, ak, Q int32
	var al, b0, b1, b2, am, b3, ba, R, bb, bc, an, b4, ao, b5, ap, aq int32
	var ar, as, at, au, av, aw, ax, b6, b7, b8, b9, ca, cb, f, cc, cd int32
	var ce int32
	j = 0
	bd = m.G1
	if bd == 2 {
		goto j
	}
	h = l0
	p = l1
	k = l2
	l = l3
	w = l4
	x = l5
	q = l6
	ay = j
	az = j
	aA = j
	S = j
	T = j
	U = j
k:
	bv = m.G1
	if bv == 2 {
		goto l
	}
	y = j
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	r = ay
	e = az
	z = aA
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	A = p
	V = r
	W = z
q:
	bF = m.G1
	aE = 0
	if base.B2i32(bF == aE)|base.B2i32(y == aE) != 0 {
		goto r
	}
	X = k
s:
	bI = m.G1
	if bI == 0 {
		ao = X
		goto f
	}
	aG = A
	aH = X
	aI = V
	aJ = W
t:
	bJ = m.G1
	if bJ != 0 {
		goto u
	}
	aK = h + 1
v:
	B = aG
	g = aH
	aL = aI
	c = aK
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	K = h
	L = g
	N = aL
	u = S
	v = T
	O = U
y:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(y == 1) != 0 {
		goto z
	}
	P = K
A:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	aj = P
C:
	bZ = m.G1
	if bZ == 0 {
		goto D
	}
	ak = aj
	Q = L
	al = N
E:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(y == 2) != 0 {
		goto F
	}
	am = Q
G:
	b3 = m.G1
	if b3 == 0 {
		goto H
	}
I:
	an = am
g:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
K:
	ao = an
f:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 52
	bh = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	br = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = bi
	p = bu
	k = bj
	l = bk
	w = bl
	x = bm
	q = bn
	ay = bo
	az = bp
	aA = bq
	S = br
	T = bs
	U = bt
	goto k
e:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ax
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aw
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 52
	m.StepsLeft = b
	return 0
l:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	y = bB
	goto m
n:
	bD = m.G0
	aB = bD - 32
	m.G0 = aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = aC
	e = aB
	z = base.B2i32(aC == 47)
	goto o
p:
	if z != 0 {
		aG = p
		aH = k
		aI = r
		aJ = z
		goto t
	}
	aD = base.B2i32(r != 123)
	if r != 123 {
		B = p
		g = k
		aL = aD
		c = h
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	A = e + 12
	V = aD
	W = h
	goto q
r:
	aF = 0
	m.StepsLeft = b - 1
	bG = Fn4199(m, h, l, 2323, A, q, aF)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ap = h
		aq = A
		ar = k
		as = V
		at = W
		au = S
		av = T
		aw = U
		ax = aF
		goto e
	}
	X = bG
	goto s
u:
	aK = aJ
	goto v
x:
	Y = c - h
	C = 0
	if g == C {
		ad = h
		i = Y
		ae = C
		af = C
		goto h
	}
	if Y != 0 {
		ad = h
		i = Y
		ae = C
		af = 0
		goto h
	}
	if g&3 == 0 {
		n = g
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bL == 0 {
		goto M
	}
	D = g + 1
	if D&3 == 0 {
		n = D
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bM == 0 {
		s = D
		goto b
	}
	E = g + 2
	if E&3 == 0 {
		n = E
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bN == 0 {
		s = E
		goto b
	}
	aM = 3
	F = g + aM
	if F&aM == 0 {
		n = F
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bO == 0 {
		s = F
		goto b
	}
	Z = g + 4
	if Z&3 != 0 {
		s = Z
		goto b
	}
	n = Z
a:
	aN = n - 5
	aO = n - 4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 4
	aQ = aN + aP
	aa = aO + aP
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	aS = -2139062144
	if (16843008-aR|aR)&aS == aS {
		aN = aQ
		aO = aa
		goto N
	}
	aT = aQ
	ab = aa
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 1
	aV = aT + aU
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bP != 0 {
		aT = aV
		ab = ab + aU
		goto O
	}
	s = aV
b:
	ac = s - g
P:
	ad = g
	i = ac
	ae = ac
	af = 1
h:
	aW = -1
	m.StepsLeft = b - 1
	G = Fn9848(m, i+1)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		ao = aW
		goto f
	}
	if i == 0 {
		goto i
	}
	if i == 0 {
		goto i
	}
	base.MemoryCopy(m, G, ad, i)
i:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(i+G))) = uint8(aX)
	if c&3 == aX {
		o = c
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bQ == 0 {
		goto Q
	}
	H = c + 1
	if H&3 == 0 {
		o = H
		goto c
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bR == 0 {
		t = H
		goto d
	}
	I = c + 2
	if I&3 == 0 {
		o = I
		goto c
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bS == 0 {
		t = I
		goto d
	}
	aY = 3
	J = c + aY
	if J&aY == 0 {
		o = J
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bT == 0 {
		t = J
		goto d
	}
	ag = c + 4
	if ag&3 != 0 {
		t = ag
		goto d
	}
	o = ag
c:
	aZ = o - 5
	a0 = o - 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 4
	a2 = aZ + a1
	ah = a0 + a1
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a4 = -2139062144
	if (16843008-a3|a3)&a4 == a4 {
		aZ = a2
		a0 = ah
		goto R
	}
	a5 = a2
	ai = ah
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 1
	a7 = a5 + a6
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bU != 0 {
		a5 = a7
		ai = ai + a6
		goto S
	}
	t = a7
d:
	a8 = t - c
T:
	K = a8 + c
	L = aW
	N = i
	u = G
	v = ae
	O = af
	goto y
M:
	ac = 0
	goto P
Q:
	a8 = 0
	goto T
z:
	m.StepsLeft = b - 1
	bW = Fn4200(m, c, K, l, q)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	bX = m.G1
	if bX == a9 {
		ap = K
		aq = B
		ar = L
		as = N
		at = c
		au = u
		av = v
		aw = O
		ax = a9
		goto e
	}
	P = bW
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	aj = base.B2i32(P == 0)
	goto C
D:
	if aj != 0 {
		an = L
		goto g
	}
	ak = N - v
	Q = e + 12
	al = e + 16
	goto E
F:
	m.StepsLeft = b - 1
	b1 = Fn4201(m, B, u, v, ak, O, -2, Q, al, 0, l, w, x, q)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		ap = ak
		aq = B
		ar = Q
		as = al
		at = c
		au = u
		av = v
		aw = O
		ax = 2
		goto e
	}
	am = b1
	goto G
H:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ba == 0 {
		an = am
		goto g
	}
	R = ba
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(R+12)))
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	if bc != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn9849(m, R)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		R = bb
		goto U
	}
	goto I
V:
	m.StepsLeft = b - 1
	Fn9849(m, bc)
	a = m.M
	b = m.StepsLeft
	goto W
J:
	m.StepsLeft = b - 1
	Fn9849(m, u)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.G0 = e + 32
	m.StepsLeft = b
	return ao
}
func Fn4237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, aT, aU, aV, aW, B int32
	var q, u, ag, ah, ai, U, V, aX, aY, aZ, a0, a1, a2, a3, y, a4 int32
	var a5, aj, a6, a7, n, ak, a8, v, o, C, a9, ba, bb, bc, bd, al int32
	var am, an, be, bf, W, D, d, e, f, bg, ao, X, bh, bi, bj, bk int32
	var bl, w, bm, bn, bo, bp, bq, br, Y, E, F, Z, aa, ap, bs, bt int32
	var bu, bv, bw, bx, by, ab, bz, bA, r, G, s, bB, aq, ar, bC, bD int32
	var H, bE, ac, bF, bG, ad, bH, bI, as, bJ, bK, at, au, av, bL, bM int32
	var bN, bO, bP, bQ, x, bR, bS, bT, aw, bU, I, bV, bW, k, bX, bY int32
	var bZ, b0, b1, b2, b3, ax, ay, j, c, g, h, i, b4, z, b5, b6 int32
	var b7, az, b8, ae, b9, A, ca, aA, cb, cc, cd, ce, cf, aB, cg, ch int32
	var J, aC, ci, cj, ck, cl, cm, cn, co, aD, cp, cq, K, L, cr, aE int32
	var cs, ct, aF, cu, cv, cw, cx, cy, cz, cA, aG, cB, cC, cD, aH, cE int32
	var af, cF, cG, cH, aI, aJ, cI, N, O, P, Q, R, S, T, cJ, cK int32
	var cL, cM, cN, cO, p, cP, cQ, cR int32
	_ = bI
	t = 0
	aK = m.G1
	if aK == 2 {
		goto i
	}
	B = l0
	q = l1
	u = l2
	ag = t
	ah = t
	ai = t
	U = t
	V = t
j:
	aX = m.G1
	if aX == 2 {
		goto k
	}
	y = t
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	v = ag
	o = ah
	C = ai
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	D = u
	d = C
	e = U
	f = V
p:
	bg = m.G1
	ao = 0
	if base.B2i32(bg == ao)|base.B2i32(y == ao) != 0 {
		goto q
	}
	I = D
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	ax = I
	ay = v
t:
	j = ax
	c = ay
	g = d
	h = e
	i = f
a:
	b4 = m.G1
	if b4 != 0 {
		goto u
	}
	z = base.B2i32(B != 2)
v:
	b5 = m.G1
	if b5 == 0 {
		goto w
	}
x:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(y == 1) != 0 {
		goto y
	}
	ae = c
z:
	b9 = m.G1
	if b9 == 0 {
		aJ = ae
		goto A
	}
	A = ae
B:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(y == 2) != 0 {
		goto C
	}
	af = q
D:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(y == 3) != 0 {
		goto E
	}
	aI = A
F:
	aJ = aI
A:
	cI = m.G1
	if cI == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 32
	aO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	B = aP
	q = aW
	u = aQ
	ag = aR
	ah = aS
	ai = aT
	U = aU
	V = aV
	goto j
c:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = T
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = S
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 32
	m.StepsLeft = b
	return 0
k:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	y = a3
	goto l
m:
	a5 = m.G0
	aj = a5 - 160
	m.G0 = aj
	a6 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+8))))
	switch a7 - 1 {
	case 0:
		n = 18720424
		goto b
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	default:
	case 5:
		goto K
	case 6:
		goto L
	case 19:
		goto M
	}
	n = 18720416
b:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	a8 = *(*int32)(unsafe.Add(a, _consts[55]))
	v = ak
	o = aj
	C = base.B2i32(ak != a8)
	goto n
M:
	n = 18720448
	goto b
J:
	n = 18720408
	goto b
L:
	n = 18720400
	goto b
K:
	n = 18720440
	goto b
I:
	n = 18720392
	goto b
H:
	n = 18720432
	goto b
o:
	if C != 0 {
		j = u
		c = v
		g = C
		h = U
		i = V
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(u+4)))
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[56]))
	if am < al {
		W = al
		goto e
	}
	an = am & 16777215
	be = *(*int32)(unsafe.Add(a, _consts[57]))
	if be <= an {
		W = 0
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(an<<4)+uint32(_consts[58])))
	W = bf
e:
	D = bd + 9
	d = bc
	e = o + 16
	f = W
	goto p
q:
	X = 0
	bh = m.G1
	if bh == 2 {
		goto N
	}
	Y = d
	E = D
	F = e
	Z = X
	aa = f
	ap = X
O:
	bs = m.G1
	if bs == 2 {
		goto P
	}
	ab = X
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	G = Y
	s = ap
S:
	bB = m.G1
	aq = 0
	if base.B2i32(bB == aq)|base.B2i32(ab == aq) != 0 {
		goto T
	}
	H = F
U:
	bE = m.G1
	if bE != 0 {
		goto V
	}
	ac = base.B2i32(0 <= H)
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	ad = ac
Y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(ab == 1) != 0 {
		goto Z
	}
d:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bU = m.G1
	if bU == 1 {
		N = q
		O = D
		P = v
		Q = d
		R = e
		S = f
		T = 0
		goto c
	}
	I = aw
	goto r
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 24
	bl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+20))
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Y = bm
	E = br
	F = bn
	Z = bo
	aa = bp
	ap = bq
	goto O
g:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = av
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 24
	aw = 0
	goto f
P:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ab = by
	goto Q
R:
	bA = m.G0
	r = bA - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	G = r + 4
	s = r
	goto S
T:
	ar = 0
	m.StepsLeft = b - 1
	bC = Fn8092(m, 2378, G, -1, ar, 4)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		at = G
		au = F
		av = ar
		goto g
	}
	H = bC
	goto U
V:
	ac = G
	goto W
X:
	if ac != 0 {
		goto d
	}
	if 0 <= Z {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, _consts[42]))
	switch bG - 44 {
	case 0, 10:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 16798657
	ad = s + 20
	goto Y
Z:
	m.StepsLeft = b - 1
	bI = Fn4148(m, 2326, ad, 0)
	a = m.M
	b = m.StepsLeft
	as = 1
	bJ = m.G1
	if bJ == as {
		at = ad
		au = H
		av = as
		goto g
	}
	goto d
aa:
	m.G0 = s + 32
	aw = H
	goto f
s:
	if I != 0 {
		j = I
		c = v
		g = d
		h = e
		i = f
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)+40))
	k = int32(uint32(bW&61440-4096) >> 12)
	switch k {
	case 0:
		goto ab
	case 1:
	default:
		j = k
		c = v
		g = d
		h = e
		i = f
		goto a
	case 3:
		goto ac
	case 5:
		goto ad
	case 7:
		goto ae
	case 9:
		goto af
	case 11:
		goto ag
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[59]))
	ax = k
	ay = b3
	goto t
ad:
	b2 = *(*int32)(unsafe.Add(a, _consts[60]))
	j = k
	c = b2
	g = d
	h = e
	i = f
	goto a
ab:
	b1 = *(*int32)(unsafe.Add(a, _consts[61]))
	j = k
	c = b1
	g = d
	h = e
	i = f
	goto a
ag:
	b0 = *(*int32)(unsafe.Add(a, _consts[62]))
	j = k
	c = b0
	g = d
	h = e
	i = f
	goto a
ae:
	bZ = *(*int32)(unsafe.Add(a, _consts[63]))
	j = k
	c = bZ
	g = d
	h = e
	i = f
	goto a
af:
	bY = *(*int32)(unsafe.Add(a, _consts[64]))
	j = k
	c = bY
	g = d
	h = e
	i = f
	goto a
ac:
	bX = *(*int32)(unsafe.Add(a, _consts[65]))
	j = k
	c = bX
	g = d
	h = e
	i = f
	goto a
u:
	z = j
	goto v
w:
	if z != 0 {
		A = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	goto x
y:
	m.StepsLeft = b - 1
	b7 = Fn8779(m, 2, o)
	a = m.M
	b = m.StepsLeft
	az = 1
	b8 = m.G1
	if b8 == az {
		N = q
		O = z
		P = c
		Q = g
		R = h
		S = i
		T = az
		goto c
	}
	ae = b7
	goto z
C:
	aA = 0
	cb = m.G1
	if cb == 2 {
		goto ah
	}
	J = A
	aC = aA
ai:
	ci = m.G1
	if ci == 2 {
		goto aj
	}
	aD = aA
ak:
	cp = m.G1
	if cp == 0 {
		goto al
	}
	L = aC
am:
	cr = m.G1
	aE = 0
	if base.B2i32(cr == aE)|base.B2i32(aD == aE) != 0 {
		goto an
	}
	aF = J
ao:
	cu = m.G1
	if cu == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cE = m.G1
	if cE == 1 {
		N = q
		O = z
		P = A
		Q = g
		R = h
		S = i
		T = 2
		goto c
	}
	af = aH
	goto D
ah:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aB)))
	ch = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	J = cg
	aC = ch
	goto ai
aq:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = J
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = L
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	aH = 0
	goto h
aj:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aD = co
	goto ak
al:
	cq = m.G0
	K = cq - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	L = K
	goto am
an:
	m.StepsLeft = b - 1
	cs = Fn3065(m, 2, L)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto aq
	}
	aF = cs
	goto ao
ap:
	m.G0 = L + 16
	aH = aF
	goto h
E:
	m.StepsLeft = b - 1
	cG = Fn3077(m, B, af)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		N = af
		O = z
		P = A
		Q = g
		R = h
		S = i
		T = 3
		goto c
	}
	aI = cG
	goto F
G:
	m.G0 = o + 160
	m.StepsLeft = b
	return aJ
}
func Fn4261(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a2, a3, a4, a5, a6, ak, a7, a8, al, am, a9, ba, bb, bc, bd int32
	var be, bf, an, bg, bh, O, bi, P, C, bj, ao, bk, bl, bm, bn, bo int32
	var f, bp, bq, br, bs, bt, bu, bv, i, p, ap, aq, ar, Q, g, bw int32
	var bx, by, bz, bA, bB, bC, j, bD, bE, as, at, bF, au, av, aw, ax int32
	var bG, R, bH, c, S, bI, bJ, q, D, bK, ay, k, bL, bM, bN, bO int32
	var bP, r, bQ, bR, bS, bT, bU, l, az, aA, aB, aC, bV, bW, bX, bY int32
	var bZ, b0, b1, aD, b2, b3, T, E, b4, b5, aE, aF, U, V, s, W int32
	var aG, b6, F, b7, b8, aH, aI, G, H, b9, aJ, ca, aK, cb, cc, aL int32
	var cd, ce, cf, X, aM, cg, ch, aN, t, ci, cj, ck, cl, cm, cn, co int32
	var u, cp, cq, cr, aO, cs, n, ct, cu, o, cv, cw, aP, cx, e, cy int32
	var cz, I, cA, cB, cC, cD, aQ, cE, aR, Y, cF, aS, cG, cH, cI, cJ int32
	var cK, J, cL, cM, cN, cO, Z, aa, v, aT, cP, cQ, cR, cS, cT, cU int32
	var cV, aU, cW, cX, ab, ac, cY, aV, cZ, c0, aW, c1, c2, c3, c4, c5 int32
	var c6, c7, K, c8, c9, da, aX, db, aY, dc, dd, de, ad, ae, af, df int32
	var dg, dh, di, dj, dk, L, dl, dm, dn, do, ag, ah, ai, aj, dp, dq int32
	var dr, ds, dt, du, dv, dw, aZ, a0, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, N, dG, dH, dI, dJ, dK, dL, w, x, y, z, A, B, dM, dN int32
	var dO, dP, dQ, dR, h, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var a1, d3, d4, d5 int32
	var d6 int64
	_ = dx
	d = 0
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	al = d
	am = d
j:
	a9 = m.G1
	if a9 == 2 {
		goto k
	}
	an = d
l:
	bg = m.G1
	if bg == 0 {
		goto m
	}
	P = al
	C = am
n:
	bj = m.G1
	ao = 0
	if base.B2i32(bj == ao)|base.B2i32(an == ao) != 0 {
		goto o
	}
p:
	dW = m.G1
	if dW == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = a8
	am = a7
	goto j
r:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = C
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = P
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 8
	m.StepsLeft = b
	return 0
k:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	an = bf
	goto l
m:
	bh = m.G0
	O = bh - 16
	m.G0 = O
	bi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(O))) = d6
	P = bi
	C = O
	goto n
o:
	bk = m.G1
	if bk == 2 {
		goto s
	}
	i = C
	p = P
	ap = d
	aq = d
	ar = d
	Q = d
	g = 16816117
t:
	bw = m.G1
	if bw == 2 {
		goto u
	}
	j = d
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	c = ap
	S = aq
x:
	bI = m.G1
	if bI == 0 {
		goto y
	}
	q = S
	D = ar
z:
	bK = m.G1
	ay = 0
	if base.B2i32(bK == ay)|base.B2i32(j == ay) != 0 {
		goto A
	}
	n = D
B:
	ct = m.G1
	if ct == 0 {
		goto C
	}
	o = Q
D:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	e = i
F:
	cy = m.G1
	if cy == 0 {
		goto G
	}
	I = p
H:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(j == 2) != 0 {
		goto I
	}
J:
	cC = m.G1
	if cC == 0 {
		goto K
	}
	Y = I
L:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
	aY = Y
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	ad = e
	ae = aY
	af = g
P:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
R:
	dK = m.G1
	if dK == 0 {
		goto S
	}
c:
	dL = m.G1
	if dL == 0 {
		goto T
	}
d:
	dV = m.G1
	if dV == 1 {
		goto r
	}
	goto p
s:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 28
	bo = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	br = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = bv
	p = bp
	ap = bq
	aq = br
	ar = bs
	Q = bt
	g = bu
	goto t
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = B
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 28
	goto d
u:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	j = bC
	goto v
w:
	bE = m.G0
	as = 16
	at = bE - as
	m.G0 = at
	bF = m.G0
	au = *(*int32)(unsafe.Add(a, _consts[49]))
	if au != 0 {
		R = au
		goto e
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bF-as)+12)) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if ax == aw {
		R = aw
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	R = bG
e:
	bH = *(*int32)(unsafe.Add(a, uint32(R+312)))
	c = at
	S = base.B2i32(bH&-3 == 0)
	goto x
y:
	if S != 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	q = bJ
	D = c + 12
	goto z
A:
	k = 0
	bL = m.G1
	if bL == 2 {
		goto U
	}
	l = D
	az = k
	aA = k
	aB = k
	aC = k
V:
	bV = m.G1
	if bV == 2 {
		goto W
	}
	aD = k
X:
	b2 = m.G1
	if b2 == 0 {
		goto Y
	}
	U = az
	V = aA
	s = aB
	W = aC
	aG = k
Z:
	b6 = m.G1
	if b6 == 0 {
		goto aa
	}
	G = U
	H = V
ab:
	b9 = m.G1
	if H != 0 {
		goto ac
	}
	aJ = 1
ad:
	if aJ != 0 {
		goto ae
	}
af:
	ce = m.G1
	if ce == 0 {
		goto ag
	}
	aN = s
ah:
	t = aN
b:
	ci = m.G1
	if ci == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cs = m.G1
	if cs == 1 {
		w = i
		x = p
		y = D
		z = Q
		A = g
		B = 0
		goto a
	}
	n = aO
	goto B
U:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	bR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	l = bQ
	az = bR
	aA = bU
	aB = bS
	aC = bT
	goto V
aj:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = W
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 20
	aO = 0
	goto f
W:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aD = b1
	goto X
Y:
	b3 = m.G0
	T = b3 - 16
	m.G0 = T
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = E
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	b5 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	aE = b4 + b5<<2
	aF = *(*int32)(unsafe.Add(a, uint32(E+8)))
	U = aF
	V = aE
	s = 0
	W = T
	aG = base.B2i32(uint32(aE) <= uint32(aF))
	goto Z
aa:
	if aG == 0 {
		goto ak
	}
al:
	if l == 0 {
		t = s
		goto b
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	t = aI
	goto b
am:
	G = F
	H = base.B2i32(l == 0)
	goto ab
ak:
	F = U
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if b8&128 == 0 {
		goto am
	}
	aH = F + 28
	if uint32(aH) < uint32(V) {
		F = aH
		goto an
	}
	goto al
ac:
	aJ = b9
	goto ad
ae:
	ca = m.G1
	aK = 0
	if base.B2i32(ca == aK)|base.B2i32(aD == aK) != 0 {
		goto ao
	}
	aL = H
ap:
	cd = m.G1
	if cd == 0 {
		goto aq
	}
ar:
	goto af
ao:
	m.StepsLeft = b - 1
	cb = Fn9045(m, G)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto aj
	}
	aL = cb
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	goto ar
ag:
	cf = *(*int32)(unsafe.Add(a, uint32(G+8)))
	m.StepsLeft = b - 1
	X = Fn5667(m, cf)
	a = m.M
	b = m.StepsLeft
	if X == 2 {
		t = s
		goto b
	}
	aM = X + 16
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if cg&32 == 0 {
		t = aM
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = ch
	goto ah
ai:
	m.G0 = W + 16
	aO = t
	goto f
C:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = cu
	goto D
E:
	m.StepsLeft = b - 1
	cw = Fn4000(m, p, n, o, g, i)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cx = m.G1
	if cx == aP {
		w = i
		x = p
		y = n
		z = o
		A = g
		B = aP
		goto a
	}
	e = cw
	goto F
G:
	cz = *(*int32)(unsafe.Add(a, uint32(e+12)))
	I = cz - 1
	goto H
I:
	m.StepsLeft = b - 1
	Fn7561(m, e, I)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		w = e
		x = I
		y = n
		z = o
		A = g
		B = 2
		goto a
	}
	goto J
K:
	cD = *(*int32)(unsafe.Add(a, _consts[66]))
	if cD != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 18890564
as:
	if uint32(q) <= 76 {
		goto at
	}
	aQ = 0
au:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[67]))))
	aR = cE + 18664880
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	Y = aR
	goto L
at:
	aQ = q
	goto au
M:
	aS = 0
	cG = m.G1
	if cG == 2 {
		goto av
	}
	Z = e
	aa = 17001001
	v = c
	aT = aS
aw:
	cP = m.G1
	if cP == 2 {
		goto ax
	}
	aU = aS
ay:
	cW = m.G1
	if cW == 0 {
		goto az
	}
	ac = aT
aA:
	cY = m.G1
	aV = 0
	if base.B2i32(cY == aV)|base.B2i32(aU == aV) != 0 {
		goto aB
	}
	aW = v
aC:
	c1 = m.G1
	if c1 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	db = m.G1
	if db == 1 {
		w = e
		x = Y
		y = n
		z = o
		A = g
		B = 3
		goto a
	}
	aY = aX
	goto N
av:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(J)))
	cM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Z = cL
	aa = cM
	v = cN
	aT = cO
	goto aw
aE:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(K))) = Z
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ac
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	aX = 0
	goto g
ax:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aU = cV
	goto ay
az:
	cX = m.G0
	ab = cX - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = v
	ac = ab
	goto aA
aB:
	m.StepsLeft = b - 1
	cZ = Fn7440(m, Z, aa, v)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aE
	}
	aW = cZ
	goto aC
aD:
	m.G0 = ac + 16
	aX = aW
	goto g
O:
	dd = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	de = *(*int32)(unsafe.Add(a, _consts[69]))
	ad = c + 12
	ae = de
	af = dd
	goto P
Q:
	dg = m.G1
	if dg == 2 {
		goto aF
	}
	ag = af
	ah = ae
	ai = 1
	aj = ad
aG:
	dp = m.G1
	dq = m.G1
	if dq == 2 {
		goto aH
	}
	aZ = 0
aI:
	if base.B2i32(dp == 0)|base.B2i32(aZ == 0) != 0 {
		goto aJ
	}
aK:
	dz = m.G1
	if dz == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dJ = m.G1
	if dJ == 1 {
		w = ad
		x = ae
		y = n
		z = o
		A = af
		B = 4
		goto a
	}
	goto R
aF:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 16
	dk = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(L)))
	dm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(L)+8))
	do = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ag = dl
	ah = dm
	ai = dn
	aj = do
	goto aG
aL:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 16
	goto h
aH:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	aZ = dw
	goto aI
aJ:
	a0 = 1
	m.StepsLeft = b - 1
	dx = Fn8649(m, ag, ah, ai, aj, a0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == a0 {
		goto aL
	}
	goto aK
S:
	*(*int32)(unsafe.Add(a, _consts[42])) = q
	goto c
T:
	m.G0 = c + 16
	goto d
q:
	m.G0 = C + 16
	m.StepsLeft = b
	return 2
}
func Fn4272(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a4, a5, a6, a7, a8, P, a9, ba, bb, ao, ap, aq, bc, bd, be int32
	var bf, bg, bh, bi, ar, bj, bk, Q, bl, bm, bn, R, E, S, bo, as int32
	var bp, bq, br, bs, bt, f, bu, bv, bw, bx, by, bz, bA, j, at, au int32
	var g, q, T, h, bB, bC, bD, bE, bF, bG, bH, k, bI, bJ, av, aw int32
	var bK, ax, ay, az, aA, bL, U, bM, c, V, bN, F, bO, aB, l, bP int32
	var bQ, bR, bS, bT, r, bU, bV, bW, bX, bY, n, aC, aD, aE, aF, bZ int32
	var b0, b1, b2, b3, b4, b5, aG, b6, b7, W, G, b8, b9, aH, aI, X int32
	var Y, s, Z, aJ, ca, H, cb, cc, aK, aL, I, J, cd, aM, ce, aN int32
	var cf, cg, aO, ch, ci, cj, aa, aP, ck, cl, aQ, t, cm, cn, co, cp int32
	var cq, cr, cs, u, ct, cu, cv, aR, cw, o, cx, cy, p, cz, cA, aS int32
	var cB, e, cC, cD, v, cE, cF, cG, cH, aT, cI, aU, ab, cJ, aV, cK int32
	var cL, cM, cN, cO, K, cP, cQ, cR, cS, ac, ad, w, aW, cT, cU, cV int32
	var cW, cX, cY, cZ, aX, c0, c1, ae, af, c2, aY, c3, c4, aZ, c5, c6 int32
	var c7, c8, c9, da, db, L, dc, dd, de, a0, df, a1, dg, dh, di, ag int32
	var ah, ai, dj, dk, dl, dm, dn, do, N, dp, dq, dr, ds, aj, ak, al int32
	var am, dt, du, dv, dw, dx, dy, dz, dA, a2, a3, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, O, dK, dL, dM, dN, dO, x, y, z, A, B, C int32
	var D, dP, dQ, dR, dS, dT, dU, i, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, an, d6, d7, d8 int32
	_ = dB
	d = 0
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	ao = d
	ap = d
	aq = d
j:
	bc = m.G1
	if bc == 2 {
		goto k
	}
	ar = d
l:
	bj = m.G1
	if bj == 0 {
		goto m
	}
	R = ao
	E = ap
	S = aq
n:
	bo = m.G1
	as = 0
	if base.B2i32(bo == as)|base.B2i32(ar == as) != 0 {
		goto o
	}
p:
	dZ = m.G1
	if dZ == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ao = bb
	ap = a9
	aq = ba
	goto j
r:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(an))) = E
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = R
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 12
	m.StepsLeft = b
	return 0
k:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ar = bi
	goto l
m:
	bk = m.G0
	Q = bk - 16
	m.G0 = Q
	bl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn
	R = bm
	E = Q
	S = bl
	goto n
o:
	bp = m.G1
	if bp == 2 {
		goto s
	}
	j = E
	at = d
	au = d
	g = R
	q = S
	T = d
	h = 16819710
t:
	bB = m.G1
	if bB == 2 {
		goto u
	}
	k = d
v:
	bI = m.G1
	if bI == 0 {
		goto w
	}
	c = at
	V = au
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	F = V
z:
	bO = m.G1
	aB = 0
	if base.B2i32(bO == aB)|base.B2i32(k == aB) != 0 {
		goto A
	}
	o = F
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	p = T
D:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(k == 1) != 0 {
		goto E
	}
	e = j
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	v = q
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(k == 2) != 0 {
		goto I
	}
J:
	cG = m.G1
	if cG == 0 {
		goto K
	}
	ab = g
L:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 3) != 0 {
		goto M
	}
	a1 = ab
N:
	dg = m.G1
	if dg == 0 {
		goto O
	}
	ag = a1
	ah = v
	ai = h
P:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(k == 4) != 0 {
		goto Q
	}
c:
	dO = m.G1
	if dO == 0 {
		goto R
	}
d:
	dY = m.G1
	if dY == 1 {
		goto r
	}
	goto p
s:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 28
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	by = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = bA
	at = bw
	au = bx
	g = bu
	q = bz
	T = by
	h = bv
	goto t
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = D
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = B
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 28
	goto d
u:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	k = bH
	goto v
w:
	bJ = m.G0
	av = 16
	aw = bJ - av
	m.G0 = aw
	bK = m.G0
	ax = *(*int32)(unsafe.Add(a, _consts[49]))
	if ax != 0 {
		U = ax
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bK-av)+12)) = ay
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if aA == az {
		U = az
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	U = bL
e:
	bM = *(*int32)(unsafe.Add(a, uint32(U+312)))
	c = aw
	V = base.B2i32(bM&-3 == 0)
	goto x
y:
	if V != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	F = c + 12
	goto z
A:
	l = 0
	bP = m.G1
	if bP == 2 {
		goto S
	}
	n = F
	aC = l
	aD = l
	aE = l
	aF = l
T:
	bZ = m.G1
	if bZ == 2 {
		goto U
	}
	aG = l
V:
	b6 = m.G1
	if b6 == 0 {
		goto W
	}
	X = aC
	Y = aD
	s = aE
	Z = aF
	aJ = l
X:
	ca = m.G1
	if ca == 0 {
		goto Y
	}
	I = X
	J = Y
Z:
	cd = m.G1
	if J != 0 {
		goto aa
	}
	aM = 1
ab:
	if aM != 0 {
		goto ac
	}
ad:
	ci = m.G1
	if ci == 0 {
		goto ae
	}
	aQ = s
af:
	t = aQ
b:
	cm = m.G1
	if cm == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cw = m.G1
	if cw == 1 {
		x = j
		y = F
		z = g
		A = q
		B = T
		C = h
		D = 0
		goto a
	}
	o = aR
	goto B
S:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 20
	bT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	n = bU
	aC = bV
	aD = bY
	aE = bW
	aF = bX
	goto T
ah:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Z
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 20
	aR = 0
	goto f
U:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aG = b5
	goto V
W:
	b7 = m.G0
	W = b7 - 16
	m.G0 = W
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = G
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	b9 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	aH = b8 + b9<<2
	aI = *(*int32)(unsafe.Add(a, uint32(G+8)))
	X = aI
	Y = aH
	s = 0
	Z = W
	aJ = base.B2i32(uint32(aH) <= uint32(aI))
	goto X
Y:
	if aJ == 0 {
		goto ai
	}
aj:
	if n == 0 {
		t = s
		goto b
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	t = aL
	goto b
ak:
	I = H
	J = base.B2i32(n == 0)
	goto Z
ai:
	H = X
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(H+16)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if cc&128 == 0 {
		goto ak
	}
	aK = H + 28
	if uint32(aK) < uint32(Y) {
		H = aK
		goto al
	}
	goto aj
aa:
	aM = cd
	goto ab
ac:
	ce = m.G1
	aN = 0
	if base.B2i32(ce == aN)|base.B2i32(aG == aN) != 0 {
		goto am
	}
	aO = J
an:
	ch = m.G1
	if ch == 0 {
		goto ao
	}
ap:
	goto ad
am:
	m.StepsLeft = b - 1
	cf = Fn9045(m, I)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto ah
	}
	aO = cf
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	goto ap
ae:
	cj = *(*int32)(unsafe.Add(a, uint32(I+8)))
	m.StepsLeft = b - 1
	aa = Fn5667(m, cj)
	a = m.M
	b = m.StepsLeft
	if aa == 2 {
		t = s
		goto b
	}
	aP = aa + 16
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if ck&32 == 0 {
		t = aP
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cl
	goto af
ag:
	m.G0 = Z + 16
	aR = t
	goto f
C:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = cy
	goto D
E:
	m.StepsLeft = b - 1
	cA = Fn4000(m, q, o, p, h, j)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cB = m.G1
	if cB == aS {
		x = j
		y = o
		z = g
		A = q
		B = p
		C = h
		D = aS
		goto a
	}
	e = cA
	goto F
G:
	cD = *(*int32)(unsafe.Add(a, uint32(e+12)))
	v = cD - 1
	goto H
I:
	m.StepsLeft = b - 1
	Fn7561(m, e, v)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		x = e
		y = o
		z = g
		A = v
		B = p
		C = h
		D = 2
		goto a
	}
	goto J
K:
	cH = *(*int32)(unsafe.Add(a, _consts[66]))
	if cH != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 18890564
aq:
	if uint32(g) <= 76 {
		goto ar
	}
	aT = 0
as:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[67]))))
	aU = cI + 18664880
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	ab = aU
	goto L
ar:
	aT = g
	goto as
M:
	aV = 0
	cK = m.G1
	if cK == 2 {
		goto at
	}
	ac = e
	ad = 17001001
	w = c
	aW = aV
au:
	cT = m.G1
	if cT == 2 {
		goto av
	}
	aX = aV
aw:
	c0 = m.G1
	if c0 == 0 {
		goto ax
	}
	af = aW
ay:
	c2 = m.G1
	aY = 0
	if base.B2i32(c2 == aY)|base.B2i32(aX == aY) != 0 {
		goto az
	}
	aZ = w
aA:
	c5 = m.G1
	if c5 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	df = m.G1
	if df == 1 {
		x = e
		y = o
		z = ab
		A = v
		B = p
		C = h
		D = 3
		goto a
	}
	a1 = a0
	goto N
at:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(K)))
	cQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ac = cP
	ad = cQ
	w = cR
	aW = cS
	goto au
aC:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ac
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = af
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 16
	a0 = 0
	goto g
av:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aX = cZ
	goto aw
ax:
	c1 = m.G0
	ae = c1 - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = w
	af = ae
	goto ay
az:
	m.StepsLeft = b - 1
	c3 = Fn7440(m, ac, ad, w)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto aC
	}
	aZ = c3
	goto aA
aB:
	m.G0 = af + 16
	a0 = aZ
	goto g
O:
	dh = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	di = *(*int32)(unsafe.Add(a, _consts[69]))
	ag = di
	ah = c + 12
	ai = dh
	goto P
Q:
	dk = m.G1
	if dk == 2 {
		goto aD
	}
	aj = ai
	ak = ag
	al = 1
	am = ah
aE:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto aF
	}
	a2 = 0
aG:
	if base.B2i32(dt == 0)|base.B2i32(a2 == 0) != 0 {
		goto aH
	}
aI:
	dD = m.G1
	if dD == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dN = m.G1
	if dN == 1 {
		x = e
		y = o
		z = ag
		A = ah
		B = p
		C = ai
		D = 4
		goto a
	}
	goto c
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(N)))
	dq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aj = dp
	ak = dq
	al = dr
	am = ds
	goto aE
aJ:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = am
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	goto h
aF:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	a2 = dA
	goto aG
aH:
	a3 = 1
	m.StepsLeft = b - 1
	dB = Fn8649(m, aj, ak, al, am, a3)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == a3 {
		goto aJ
	}
	goto aI
R:
	m.G0 = c + 16
	goto d
q:
	m.G0 = E + 16
	m.StepsLeft = b
	return 2
}
func Fn4358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, bG, J, K int32
	var aD, r, aE, aF, s, bH, bI, bJ, bK, bL, bM, bN, e, bO, bP, ah int32
	var bQ, bR, aG, ai, aH, bS, bT, aj, L, c, bU, aI, bV, d, N, bW int32
	var aJ, ak, bX, bY, bZ, b0, b1, aK, b2, b3, t, aL, b4, b5, b6, b7 int32
	var b8, b9, ca, al, cb, aM, O, aN, cc, P, cd, aO, ce, cf, am, cg int32
	var z, aP, ch, ci, an, cj, ck, aQ, cl, aR, cm, aS, aT, aU, cn, co int32
	var cp, cq, cr, cs, aV, ct, cu, cv, ao, cw, u, cx, cy, A, cz, aW int32
	var cA, cB, aX, cC, ap, cD, aq, cE, cF, B, cG, aY, cH, cI, cJ, ar int32
	var cK, as, cL, C, Q, R, cM, cN, cO, aZ, cP, a0, S, T, g, cQ int32
	var a1, cR, at, cS, cT, cU, cV, cW, U, cX, cY, cZ, c0, v, V, a2 int32
	var a3, c1, c2, c3, c4, c5, c6, c7, au, c8, c9, a4, D, h, da, db int32
	var a5, dc, dd, a6, W, de, a7, df, dg, av, aw, dh, a8, di, dj, a9 int32
	var ba, bb, bc, dk, dl, dm, dn, do, dp, X, dq, dr, ds, bd, dt, Y int32
	var du, be, bf, bg, bh, E, F, dv, ax, Z, dw, ay, dx, dy, dz, dA int32
	var dB, aa, dC, dD, dE, dF, w, ab, bi, bj, dG, dH, dI, dJ, dK, dL int32
	var dM, az, dN, dO, bk, G, i, dP, dQ, bl, dR, dS, bm, ac, dT, bn int32
	var dU, dV, aA, aB, dW, bo, dX, dY, bp, bq, br, bs, dZ, d0, d1, d2 int32
	var d3, d4, ad, d5, d6, d7, bt, d8, ae, d9, ea, x, H, af, I, ag int32
	var eb, aC, ec, ed, ee, bu, ef, j, k, l, n, o, p, eg, eh, ei int32
	var ej, ek, el, q, em, en, eo int32
	y = 0
	bv = m.G1
	if bv == 2 {
		goto k
	}
	J = l0
	K = l1
	aD = l2
	r = y
	aE = y
	aF = y
	s = y
l:
	bH = m.G1
	if bH == 2 {
		goto m
	}
	e = y
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	aj = aD
	L = aE
	c = aF
p:
	bU = m.G1
	if bU == 0 {
		goto q
	}
	d = J
	N = aj
r:
	bW = m.G1
	aJ = 0
	if base.B2i32(bW == aJ)|base.B2i32(e == aJ) != 0 {
		goto s
	}
	u = L
t:
	cx = m.G1
	if cx == 0 {
		goto u
	}
	A = N
v:
	cz = m.G1
	if A != 0 {
		goto w
	}
	aW = 1
x:
	if aW != 0 {
		goto y
	}
	aq = A
z:
	cE = m.G1
	if cE == 0 {
		goto A
	}
	B = aq
B:
	cG = m.G1
	if B != 0 {
		goto C
	}
	aY = 1
D:
	if aY != 0 {
		goto E
	}
	as = B
F:
	cL = m.G1
	if cL == 0 {
		goto G
	}
	C = as
	Q = r
	R = s
H:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	aZ = u
J:
	cP = m.G1
	if cP == 0 {
		goto K
	}
	S = Q
	T = aZ
	g = R
L:
	cQ = m.G1
	if g != 0 {
		goto M
	}
	a1 = 1
N:
	if a1 != 0 {
		goto O
	}
	E = C
	F = T
P:
	dv = m.G1
	if dv == 0 {
		goto Q
	}
	Z = S
R:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	ae = Z
T:
	d9 = m.G1
	if d9 == 0 {
		goto U
	}
V:
	x = d
	H = E
	af = ae
	I = F
	ag = g
b:
	eb = m.G1
	if eb != 0 {
		goto W
	}
	aC = c + 30
X:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
	bu = x
Z:
	ef = m.G1
	if ef == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 28
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = bA
	K = bG
	aD = bB
	r = bD
	aE = bE
	aF = bC
	s = bF
	goto l
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = p
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 28
	m.StepsLeft = b
	return 0
m:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	e = bN
	goto n
o:
	bP = m.G0
	ah = bP - 32
	m.G0 = ah
	bQ = 0
	*(*uint16)(unsafe.Add(a, uint32(ah)+30)) = uint16(bQ)
	bR = m.G0
	aG = 16
	ai = bR - aG
	m.G0 = ai
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aH
	bS = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	m.StepsLeft = b - 1
	bT = Fn8587(m, bS)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + aG
	aj = 0
	L = bT
	c = ah
	goto p
q:
	if L != 0 {
		aI = J - 1
		bV = *(*int32)(unsafe.Add(a, uint32(aI<<2+K)))
		d = aI
		N = bV
		goto r
	}
	x = J
	H = aj
	af = r
	I = 2507
	ag = s
	goto b
s:
	ak = 0
	bX = m.G1
	if bX == 2 {
		goto ab
	}
	t = N
	aL = ak
ac:
	b4 = m.G1
	if b4 == 2 {
		goto ad
	}
	al = ak
ae:
	cb = m.G1
	if cb == 0 {
		goto af
	}
	O = aL
	aN = ak
ag:
	cc = m.G1
	if cc == 0 {
		goto ah
	}
	P = O
ai:
	cd = m.G1
	aO = 0
	if base.B2i32(cd == aO)|base.B2i32(al == aO) != 0 {
		goto aj
	}
	am = t
ak:
	cg = m.G1
	if cg == 0 {
		goto al
	}
	z = am
	aP = P
am:
	ch = m.G1
	if ch == 0 {
		goto an
	}
	an = aP
ao:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(al == 1) != 0 {
		goto ap
	}
	aR = z
aq:
	cm = m.G1
	if cm == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cw = m.G1
	if cw == 1 {
		j = d
		k = N
		l = r
		n = L
		o = s
		p = 0
		goto a
	}
	u = ao
	goto t
ab:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	t = b2
	aL = b3
	goto ac
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aU
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	ao = 0
	goto c
ad:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	al = ca
	goto ae
af:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	O = aM
	aN = aM & 32768
	goto ag
ah:
	if aN != 0 {
		z = t
		aP = O
		goto am
	}
	P = int32(uint32(O)>>16) & 15
	goto ai
aj:
	m.StepsLeft = b - 1
	ce = Fn4745(m, t, P)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aS = t
		aT = P
		aU = 0
		goto d
	}
	am = ce
	goto ak
al:
	ao = am
	goto c
an:
	ci = *(*int32)(unsafe.Add(a, uint32(z+28)))
	an = ci
	goto ao
ap:
	m.StepsLeft = b - 1
	ck = Fn4745(m, z, an)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cl = m.G1
	if cl == aQ {
		aS = z
		aT = an
		aU = aQ
		goto d
	}
	aR = ck
	goto aq
ar:
	ao = aR
	goto c
u:
	cy = *(*int32)(unsafe.Add(a, _consts[70]))
	A = cy
	goto v
w:
	aW = cz
	goto x
y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 1) != 0 {
		goto as
	}
	ap = A
at:
	cD = m.G1
	if cD == 0 {
		goto au
	}
av:
	aq = ap
	goto z
as:
	m.StepsLeft = b - 1
	cB = Fn7939(m, 16866312, 9)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cC = m.G1
	if cC == aX {
		j = d
		k = A
		l = r
		n = u
		o = s
		p = aX
		goto a
	}
	ap = cB
	goto at
au:
	*(*int32)(unsafe.Add(a, _consts[70])) = ap
	goto av
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	cF = *(*int32)(unsafe.Add(a, _consts[71]))
	B = cF
	goto B
C:
	aY = cG
	goto D
E:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 2) != 0 {
		goto aw
	}
	ar = B
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
az:
	as = ar
	goto F
aw:
	m.StepsLeft = b - 1
	cI = Fn7939(m, 16848075, 15)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = d
		k = B
		l = r
		n = u
		o = s
		p = 2
		goto a
	}
	ar = cI
	goto ax
ay:
	*(*int32)(unsafe.Add(a, _consts[71])) = ar
	goto az
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	C = 0
	Q = c + 20
	R = c + 12
	goto H
I:
	m.StepsLeft = b - 1
	cN = Fn3477(m, u, Q, 2, R)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		j = d
		k = C
		l = Q
		n = u
		o = R
		p = 3
		goto a
	}
	aZ = cN
	goto J
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = a0
	T = 2507
	g = base.B2i32(a0 == 10)
	goto L
M:
	a1 = cQ
	goto N
O:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(e == 4) != 0 {
		goto aA
	}
	Y = C
aB:
	du = m.G1
	if du != 0 {
		goto aC
	}
	if Y != 0 {
		goto aD
	}
	be = 2507
aE:
	if Y != 0 {
		goto aF
	}
	bf = 0
aG:
	bg = be
	bh = bf
aH:
	E = bh
	F = bg
	goto P
aA:
	at = 0
	cS = m.G1
	if cS == 2 {
		goto aI
	}
	v = S
	V = 16866312
	a2 = at
	a3 = at
aJ:
	c1 = m.G1
	if c1 == 2 {
		goto aK
	}
	au = at
aL:
	c8 = m.G1
	if c8 == 0 {
		goto aM
	}
	D = a2
	h = a3
aN:
	da = m.G1
	if da == 0 {
		goto aO
	}
	db = m.G1
	a5 = 0
	if base.B2i32(db == a5)|base.B2i32(au == a5) != 0 {
		goto aP
	}
aQ:
	dd = m.G1
	if dd != 0 {
		goto aR
	}
	a6 = base.B2i32(v != 2)
aS:
	W = a6
e:
	de = m.G1
	if de == 0 {
		goto aT
	}
	a7 = W
aU:
	df = m.G1
	if df == 0 {
		goto aV
	}
	av = v
	aw = V
aW:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(au == 1) != 0 {
		goto aX
	}
aY:
	dj = m.G1
	if dj == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dt = m.G1
	if dt == 1 {
		j = d
		k = C
		l = S
		n = T
		o = g
		p = 4
		goto a
	}
	Y = bd
	goto aB
aI:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	cY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = cX
	V = cY
	a2 = c0
	a3 = cZ
	goto aJ
g:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bc
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a9
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bb
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	bd = 0
	goto f
aK:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	au = c7
	goto aL
aM:
	c9 = m.G0
	a4 = c9 - 32
	m.G0 = a4
	D = 1
	h = a4
	goto aN
aO:
	switch v {
	case 0:
		goto a0
	default:
	case 6:
		W = D
		goto e
	}
	a7 = D
	goto aU
a0:
	W = 0
	goto e
aP:
	m.StepsLeft = b - 1
	Fn4006(m, 17977440, h)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		a9 = v
		ba = V
		bb = D
		bc = 0
		goto g
	}
	goto aQ
aR:
	a6 = D
	goto aS
aT:
	m.G0 = h + 32
	bd = W
	goto f
aV:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	dg = *(*int32)(unsafe.Add(a, _consts[47]))
	av = dg
	aw = h + 16
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3993(m, av, 17977440, aw)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	di = m.G1
	if di == a8 {
		a9 = av
		ba = aw
		bb = a7
		bc = a8
		goto g
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bg = T
	bh = Y
	goto aH
aD:
	be = 2508
	goto aE
aF:
	bf = 2509
	goto aG
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ax == 10 {
		x = d
		H = E
		af = ax
		I = F
		ag = g
		goto b
	}
	Z = ax
	goto R
S:
	ay = 0
	dx = m.G1
	if dx == 2 {
		goto a1
	}
	w = Z
	ab = 16848075
	bi = ay
	bj = ay
a2:
	dG = m.G1
	if dG == 2 {
		goto a3
	}
	az = ay
a4:
	dN = m.G1
	if dN == 0 {
		goto a5
	}
	G = bi
	i = bj
a6:
	dP = m.G1
	if dP == 0 {
		goto a7
	}
	dQ = m.G1
	bl = 0
	if base.B2i32(dQ == bl)|base.B2i32(az == bl) != 0 {
		goto a8
	}
a9:
	dS = m.G1
	if dS != 0 {
		goto ba
	}
	bm = base.B2i32(w != 2)
bb:
	ac = bm
h:
	dT = m.G1
	if dT == 0 {
		goto bc
	}
	bn = ac
bd:
	dU = m.G1
	if dU == 0 {
		goto be
	}
	aA = w
	aB = ab
bf:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(az == 1) != 0 {
		goto bg
	}
bh:
	dY = m.G1
	if dY == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d8 = m.G1
	if d8 == 1 {
		j = d
		k = E
		l = Z
		n = F
		o = g
		p = 5
		goto a
	}
	ae = bt
	goto T
a1:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 16
	dB = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	dD = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	w = dC
	ab = dD
	bi = dF
	bj = dE
	goto a2
j:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bs
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bp
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = br
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bt = 0
	goto i
a3:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	az = dM
	goto a4
a5:
	dO = m.G0
	bk = dO - 32
	m.G0 = bk
	G = 1
	i = bk
	goto a6
a7:
	switch w {
	case 0:
		goto bj
	default:
	case 6:
		ac = G
		goto h
	}
	bn = G
	goto bd
bj:
	ac = 0
	goto h
a8:
	m.StepsLeft = b - 1
	Fn4006(m, 17977440, i)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		bp = w
		bq = ab
		br = G
		bs = 0
		goto j
	}
	goto a9
ba:
	bm = G
	goto bb
bc:
	m.G0 = i + 32
	bt = ac
	goto i
be:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	dV = *(*int32)(unsafe.Add(a, _consts[47]))
	aA = dV
	aB = i + 16
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn3993(m, aA, 17977440, aB)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dX = m.G1
	if dX == bo {
		bp = aA
		bq = aB
		br = bn
		bs = bo
		goto j
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if ae != 0 {
		x = d
		H = E
		af = ae
		I = F
		ag = g
		goto b
	}
	ea = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(ea)
	goto V
W:
	aC = af
	goto X
Y:
	m.StepsLeft = b - 1
	ed = Fn4427(m, I, x, K, aC, H)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		j = x
		k = H
		l = aC
		n = I
		o = ag
		p = 6
		goto a
	}
	bu = ed
	goto Z
aa:
	m.G0 = c + 32
	m.StepsLeft = b
	return bu
}
func Fn4404(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a3, a4, a5, a6, a7, t, a8, a9, ba, bb, bc, c, av, u, v int32
	var w, bd, be, bf, bg, bh, bi, bj, f, bk, p, bl, bm, aw, ax, T int32
	var d, g, bn, x, ay, U, V, W, bo, az, bp, bq, h, L, br, X int32
	var bs, Y, bt, bu, N, bv, bw, bx, by, bz, Z, bA, bB, bC, e, y int32
	var aA, bD, bE, bF, bG, bH, bI, bJ, O, bK, q, bL, bM, aB, aC, z int32
	var A, aD, bN, aa, aE, bO, aF, bP, bQ, bR, aG, bS, P, bT, bU, aH int32
	var B, C, bV, aI, bW, bX, aJ, aK, aL, bY, bZ, ab, b0, b1, b2, ac int32
	var ad, ae, af, b3, b4, b5, b6, b7, b8, ag, b9, ca, cb, aM, aN, cc int32
	var ah, cd, D, ce, cf, aO, aP, ai, E, F, cg, Q, aj, ak, ch, ci int32
	var cj, aQ, ck, cl, aR, aS, cm, aT, aU, aV, al, cn, co, aW, r, G int32
	var H, I, J, cp, cq, cr, aX, am, an, ao, ap, cs, ct, R, cu, cv int32
	var cw, S, aq, ar, as, at, cx, cy, cz, aY, aZ, a0, a1, a2, cA, cB int32
	var au, cC, cD, cE, i, j, k, l, n, o, cF, cG, cH, cI, cJ, cK int32
	var K, cL, cM, cN int32
	s = 0
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	c = l0
	av = s
	u = s
	v = s
	w = s
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	f = s
i:
	bk = m.G1
	if bk != 0 {
		goto j
	}
	p = base.B2i32(c == 0)
k:
	bl = m.G1
	if bl == 0 {
		goto l
	}
	T = p
	d = v
	g = w
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	V = T
	W = u
o:
	bo = m.G1
	az = 0
	if base.B2i32(bo == az)|base.B2i32(f == az) != 0 {
		goto p
	}
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	h = V
	L = W
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	ah = L
v:
	cd = m.G1
	if cd != 0 {
		goto w
	}
	D = base.B2i32(ah == 0)
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	ai = c
	E = D
	F = g
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	ak = ai
B:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	cj = m.G1
	if cj == 0 {
		goto E
	}
	aQ = ak
F:
	ck = m.G1
	if ck != 0 {
		goto G
	}
	if F&1 != 0 {
		goto H
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = cl
I:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+144))))
	cm = base.B2i32(aS == 0)
	if aS == 0 {
		aY = cm
		aZ = h
		a0 = E
		a1 = d
		a2 = F
		goto J
	}
	aT = 4
K:
	aU = E
	aV = F
	al = aT
L:
	cn = m.G1
	if cn == 0 {
		goto M
	}
	r = al
	G = h
	H = aU
	I = d
	J = aV
b:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
O:
	cr = m.G1
	if cr == 0 {
		goto P
	}
	aX = r
	am = G
	an = H
	ao = I
	ap = J
Q:
	cs = m.G1
	if cs == 0 {
		goto R
	}
	R = aX
S:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
U:
	cw = m.G1
	if cw == 0 {
		goto V
	}
	S = R
	aq = am
	ar = an
	as = ao
	at = ap
W:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	cz = m.G1
	if cz == 0 {
		goto Z
	}
	aY = S
	aZ = aq
	a0 = ar
	a1 = as
	a2 = at
J:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	au = aY
ab:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
ad:
	cE = m.G1
	if cE == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = a8
	av = a9
	u = bc
	v = ba
	w = bb
	goto g
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = o
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 20
	m.StepsLeft = b
	return 0
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	f = bj
	goto i
j:
	p = av
	goto k
l:
	if p != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	if c&3 != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&31 != 12 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ax = aw & -2
	T = ax
	d = ax
	g = aw
	goto m
n:
	x = T
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = base.B2i32(x == 17967944)
	if x == 17967944 {
		h = x
		L = ay
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if U != 0 {
		x = U
		goto af
	}
	V = U
	W = ay
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, d, 17967944)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		i = c
		j = V
		k = W
		l = d
		n = g
		o = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	X = c + 20
	if g&1 == 0 {
		goto ag
	}
	Y = X
ah:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(Y+144))))
	if bt == 0 {
		aX = c
		am = Y
		an = L
		ao = X
		ap = g
		goto Q
	}
	m.StepsLeft = b
	return 6
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bs
	goto ah
u:
	N = 0
	bv = m.G1
	if bv == 2 {
		goto ai
	}
	e = c
	y = N
	aA = N
aj:
	bD = m.G1
	if bD == 2 {
		goto ak
	}
	O = N
al:
	bK = m.G1
	if bK != 0 {
		goto am
	}
	q = base.B2i32(e == 0)
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
	z = y
	A = q
	aD = N
ap:
	bN = m.G1
	if bN == 0 {
		goto aq
	}
ar:
	bO = m.G1
	aF = 0
	if base.B2i32(bO == aF)|base.B2i32(O == aF) != 0 {
		goto as
	}
at:
	bQ = m.G1
	if bQ == 0 {
		goto au
	}
av:
	bR = m.G1
	if bR == 0 {
		goto aw
	}
	B = z
	C = A
c:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(O == 1) != 0 {
		goto ax
	}
ay:
	bX = m.G1
	if bX == 0 {
		goto az
	}
	aJ = e
	aK = B
	aL = C
aA:
	bY = m.G1
	if bY == 0 {
		goto aB
	}
	ab = aJ
aC:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(O == 2) != 0 {
		goto aD
	}
aE:
	b2 = m.G1
	if b2 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	cc = m.G1
	if cc == aN {
		i = c
		j = h
		k = L
		l = d
		n = g
		o = aN
		goto a
	}
	ah = aM
	goto v
ai:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	e = bA
	y = bC
	aA = bB
	goto aj
d:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = af
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	aM = 0
	goto e
ak:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	O = bJ
	goto al
am:
	q = aA
	goto an
ao:
	if q != 0 {
		B = y
		C = q
		goto c
	}
	if e&3 != 0 {
		B = y
		C = q
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if bM&31 != 12 {
		B = y
		C = q
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aC = aB & -2
	z = aB
	A = aC
	aD = aC
	goto ap
aq:
	aa = aD
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 17967944 {
		goto av
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aE != 0 {
		aa = aE
		goto aG
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4019(m, A, 17967944)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ac = e
		ad = z
		ae = A
		af = 0
		goto d
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aG = e + 20
	if z&1 == 0 {
		goto aH
	}
	P = aG
aI:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(P+144))))
	if bT == 0 {
		aJ = P
		aK = z
		aL = A
		goto aA
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if bU != 0 {
		goto aJ
	}
	aH = 6
aK:
	aM = aH
	goto e
aH:
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	P = bS
	goto aI
aJ:
	aH = 0
	goto aK
ax:
	m.StepsLeft = b - 1
	Fn4020(m, e, 16798736)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bW = m.G1
	if bW == aI {
		ac = e
		ad = B
		ae = C
		af = aI
		goto d
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = bZ
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		ac = ab
		ad = aK
		ae = aL
		af = 2
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	D = ah
	goto x
y:
	if D == 0 {
		aU = D
		aV = g
		al = 256
		goto L
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if cf&31 != 12 {
		S = c
		aq = h
		ar = D
		as = d
		at = g
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aP = aO & -2
	ai = aP
	E = aP
	F = aO
	goto z
A:
	Q = ai
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 17967944 {
		aQ = Q
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if aj != 0 {
		Q = aj
		goto aL
	}
	ak = aj
	goto B
C:
	m.StepsLeft = b - 1
	Fn4019(m, E, 17967944)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		i = ak
		j = h
		k = E
		l = d
		n = F
		o = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aT = aQ
	goto K
H:
	aR = d
	goto I
M:
	co = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if co&al != 0 {
		goto aM
	}
	aW = 0
aN:
	m.StepsLeft = b
	return aW
aM:
	aW = 6
	goto aN
N:
	m.StepsLeft = b - 1
	Fn4020(m, r, 16798736)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		i = r
		j = G
		k = H
		l = I
		n = J
		o = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	R = ct
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = R
		j = am
		k = an
		l = ao
		n = ap
		o = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn4020(m, S, 16798736)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		i = S
		j = aq
		k = ar
		l = as
		n = at
		o = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	au = cB
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, au, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		i = au
		j = aZ
		k = a0
		l = a1
		n = a2
		o = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4406(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a3, a4, a5, a6, a7, t, a8, a9, ba, bb, bc, c, av, u, v int32
	var w, bd, be, bf, bg, bh, bi, bj, f, bk, p, bl, bm, aw, ax, T int32
	var d, g, bn, x, ay, U, V, W, bo, az, bp, bq, h, L, br, X int32
	var bs, Y, bt, bu, N, bv, bw, bx, by, bz, Z, bA, bB, bC, e, y int32
	var aA, bD, bE, bF, bG, bH, bI, bJ, O, bK, q, bL, bM, aB, aC, z int32
	var A, aD, bN, aa, aE, bO, aF, bP, bQ, bR, aG, bS, P, bT, bU, aH int32
	var B, C, bV, aI, bW, bX, aJ, aK, aL, bY, bZ, ab, b0, b1, b2, ac int32
	var ad, ae, af, b3, b4, b5, b6, b7, b8, ag, b9, ca, cb, aM, aN, cc int32
	var ah, cd, D, ce, cf, aO, aP, ai, E, F, cg, Q, aj, ak, ch, ci int32
	var cj, aQ, ck, cl, aR, aS, cm, aT, aU, aV, al, cn, co, aW, r, G int32
	var H, I, J, cp, cq, cr, aX, am, an, ao, ap, cs, ct, R, cu, cv int32
	var cw, S, aq, ar, as, at, cx, cy, cz, aY, aZ, a0, a1, a2, cA, cB int32
	var au, cC, cD, cE, i, j, k, l, n, o, cF, cG, cH, cI, cJ, cK int32
	var K, cL, cM, cN int32
	s = 0
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	c = l0
	av = s
	u = s
	v = s
	w = s
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	f = s
i:
	bk = m.G1
	if bk != 0 {
		goto j
	}
	p = base.B2i32(c == 0)
k:
	bl = m.G1
	if bl == 0 {
		goto l
	}
	T = p
	d = v
	g = w
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	V = T
	W = u
o:
	bo = m.G1
	az = 0
	if base.B2i32(bo == az)|base.B2i32(f == az) != 0 {
		goto p
	}
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	h = V
	L = W
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	ah = L
v:
	cd = m.G1
	if cd != 0 {
		goto w
	}
	D = base.B2i32(ah == 0)
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	ai = c
	E = D
	F = g
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	ak = ai
B:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	cj = m.G1
	if cj == 0 {
		goto E
	}
	aQ = ak
F:
	ck = m.G1
	if ck != 0 {
		goto G
	}
	if F&1 != 0 {
		goto H
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = cl
I:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+144))))
	cm = base.B2i32(aS == 0)
	if aS == 0 {
		aY = cm
		aZ = h
		a0 = E
		a1 = d
		a2 = F
		goto J
	}
	aT = 2
K:
	aU = E
	aV = F
	al = aT
L:
	cn = m.G1
	if cn == 0 {
		goto M
	}
	r = al
	G = h
	H = aU
	I = d
	J = aV
b:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
O:
	cr = m.G1
	if cr == 0 {
		goto P
	}
	aX = r
	am = G
	an = H
	ao = I
	ap = J
Q:
	cs = m.G1
	if cs == 0 {
		goto R
	}
	R = aX
S:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
U:
	cw = m.G1
	if cw == 0 {
		goto V
	}
	S = R
	aq = am
	ar = an
	as = ao
	at = ap
W:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	cz = m.G1
	if cz == 0 {
		goto Z
	}
	aY = S
	aZ = aq
	a0 = ar
	a1 = as
	a2 = at
J:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	au = aY
ab:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
ad:
	cE = m.G1
	if cE == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = a8
	av = a9
	u = bc
	v = ba
	w = bb
	goto g
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = o
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 20
	m.StepsLeft = b
	return 0
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	f = bj
	goto i
j:
	p = av
	goto k
l:
	if p != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	if c&3 != 0 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&31 != 12 {
		r = c
		G = p
		H = u
		I = v
		J = w
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ax = aw & -2
	T = ax
	d = ax
	g = aw
	goto m
n:
	x = T
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = base.B2i32(x == 17967944)
	if x == 17967944 {
		h = x
		L = ay
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if U != 0 {
		x = U
		goto af
	}
	V = U
	W = ay
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, d, 17967944)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		i = c
		j = V
		k = W
		l = d
		n = g
		o = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	X = c + 20
	if g&1 == 0 {
		goto ag
	}
	Y = X
ah:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(Y+144))))
	if bt == 0 {
		aX = c
		am = Y
		an = L
		ao = X
		ap = g
		goto Q
	}
	m.StepsLeft = b
	return 6
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bs
	goto ah
u:
	N = 0
	bv = m.G1
	if bv == 2 {
		goto ai
	}
	e = c
	y = N
	aA = N
aj:
	bD = m.G1
	if bD == 2 {
		goto ak
	}
	O = N
al:
	bK = m.G1
	if bK != 0 {
		goto am
	}
	q = base.B2i32(e == 0)
an:
	bL = m.G1
	if bL == 0 {
		goto ao
	}
	z = y
	A = q
	aD = N
ap:
	bN = m.G1
	if bN == 0 {
		goto aq
	}
ar:
	bO = m.G1
	aF = 0
	if base.B2i32(bO == aF)|base.B2i32(O == aF) != 0 {
		goto as
	}
at:
	bQ = m.G1
	if bQ == 0 {
		goto au
	}
av:
	bR = m.G1
	if bR == 0 {
		goto aw
	}
	B = z
	C = A
c:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(O == 1) != 0 {
		goto ax
	}
ay:
	bX = m.G1
	if bX == 0 {
		goto az
	}
	aJ = e
	aK = B
	aL = C
aA:
	bY = m.G1
	if bY == 0 {
		goto aB
	}
	ab = aJ
aC:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(O == 2) != 0 {
		goto aD
	}
aE:
	b2 = m.G1
	if b2 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	cc = m.G1
	if cc == aN {
		i = c
		j = h
		k = L
		l = d
		n = g
		o = aN
		goto a
	}
	ah = aM
	goto v
ai:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	bB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	e = bA
	y = bC
	aA = bB
	goto aj
d:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = af
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	aM = 0
	goto e
ak:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	O = bJ
	goto al
am:
	q = aA
	goto an
ao:
	if q != 0 {
		B = y
		C = q
		goto c
	}
	if e&3 != 0 {
		B = y
		C = q
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if bM&31 != 12 {
		B = y
		C = q
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aC = aB & -2
	z = aB
	A = aC
	aD = aC
	goto ap
aq:
	aa = aD
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 17967944 {
		goto av
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aE != 0 {
		aa = aE
		goto aG
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4019(m, A, 17967944)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ac = e
		ad = z
		ae = A
		af = 0
		goto d
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aG = e + 20
	if z&1 == 0 {
		goto aH
	}
	P = aG
aI:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(P+144))))
	if bT == 0 {
		aJ = P
		aK = z
		aL = A
		goto aA
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if bU != 0 {
		goto aJ
	}
	aH = 6
aK:
	aM = aH
	goto e
aH:
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	P = bS
	goto aI
aJ:
	aH = 0
	goto aK
ax:
	m.StepsLeft = b - 1
	Fn4020(m, e, 16798736)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bW = m.G1
	if bW == aI {
		ac = e
		ad = B
		ae = C
		af = aI
		goto d
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = bZ
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		ac = ab
		ad = aK
		ae = aL
		af = 2
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	D = ah
	goto x
y:
	if D == 0 {
		aU = D
		aV = g
		al = 128
		goto L
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if cf&31 != 12 {
		S = c
		aq = h
		ar = D
		as = d
		at = g
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aP = aO & -2
	ai = aP
	E = aP
	F = aO
	goto z
A:
	Q = ai
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 17967944 {
		aQ = Q
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if aj != 0 {
		Q = aj
		goto aL
	}
	ak = aj
	goto B
C:
	m.StepsLeft = b - 1
	Fn4019(m, E, 17967944)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		i = ak
		j = h
		k = E
		l = d
		n = F
		o = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aT = aQ
	goto K
H:
	aR = d
	goto I
M:
	co = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if co&al != 0 {
		goto aM
	}
	aW = 0
aN:
	m.StepsLeft = b
	return aW
aM:
	aW = 6
	goto aN
N:
	m.StepsLeft = b - 1
	Fn4020(m, r, 16798736)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		i = r
		j = G
		k = H
		l = I
		n = J
		o = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	R = ct
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = R
		j = am
		k = an
		l = ao
		n = ap
		o = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn4020(m, S, 16798736)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		i = S
		j = aq
		k = ar
		l = as
		n = at
		o = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	au = cB
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, au, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		i = au
		j = aZ
		k = a0
		l = a1
		n = a2
		o = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4408(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a5, a6, a7, a8, a9, t, ba, bb, bc, bd, be, c, az, u, v int32
	var w, bf, bg, bh, bi, bj, bk, bl, f, bm, p, bn, bo, aA, aB, X int32
	var N, e, bp, x, aC, Y, Z, aa, bq, aD, br, bs, aE, ab, bt, O int32
	var bu, P, bv, h, y, g, bw, bx, Q, by, bz, bA, bB, bC, ac, bD int32
	var bE, bF, d, z, aF, bG, bH, bI, bJ, bK, bL, bM, R, bN, q, bO int32
	var bP, aG, aH, A, B, aI, bQ, ad, aJ, bR, aK, bS, bT, bU, aL, bV int32
	var S, bW, bX, aM, C, D, bY, aN, bZ, b0, aO, aP, aQ, b1, b2, ae int32
	var b3, b4, b5, af, ag, ah, ai, b6, b7, b8, b9, ca, cb, aj, cc, cd int32
	var ce, aR, aS, cf, E, cg, ch, aT, aU, ak, F, G, ci, T, al, am int32
	var cj, ck, cl, aV, cm, an, cn, aW, co, aX, U, ao, ap, cp, cq, aY int32
	var r, H, I, J, K, cr, cs, ct, aZ, aq, ar, as, at, cu, cv, V int32
	var cw, cx, cy, W, au, av, aw, ax, cz, cA, cB, a0, a1, a2, a3, a4 int32
	var cC, cD, ay, cE, cF, cG, i, j, k, l, n, o, cH, cI, cJ, cK int32
	var cL, cM, L, cN, cO, cP int32
	s = 0
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	c = l0
	az = s
	u = s
	v = s
	w = s
h:
	bf = m.G1
	if bf == 2 {
		goto i
	}
	f = s
j:
	bm = m.G1
	if bm != 0 {
		goto k
	}
	p = base.B2i32(c == 0)
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	X = p
	N = v
	e = w
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	Z = X
	aa = u
p:
	bq = m.G1
	aD = 0
	if base.B2i32(bq == aD)|base.B2i32(f == aD) != 0 {
		goto q
	}
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	aE = Z
	ab = aa
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	h = aE
	y = ab
	g = N
v:
	bw = m.G1
	if bw|y == 0 {
		goto w
	}
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	E = y
y:
	cg = m.G1
	if cg == 0 {
		goto z
	}
	ak = c
	F = E
	G = e
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	am = ak
C:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	cl = m.G1
	if cl == 0 {
		goto F
	}
	aV = am
G:
	cm = m.G1
	if cm == 0 {
		goto H
	}
	aX = aV
I:
	U = aX
	ao = F
	ap = G
e:
	cp = m.G1
	if cp == 0 {
		goto J
	}
	r = U
	H = h
	I = ao
	J = g
	K = ap
b:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	ct = m.G1
	if ct == 0 {
		goto M
	}
	aZ = r
	aq = H
	ar = I
	as = J
	at = K
N:
	cu = m.G1
	if cu == 0 {
		goto O
	}
	V = aZ
P:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	cy = m.G1
	if cy == 0 {
		goto S
	}
	W = V
	au = aq
	av = ar
	aw = as
	ax = at
T:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
V:
	cB = m.G1
	if cB == 0 {
		goto W
	}
	a0 = W
	a1 = au
	a2 = av
	a3 = aw
	a4 = ax
X:
	cC = m.G1
	if cC == 0 {
		goto Y
	}
	ay = a0
Z:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
ab:
	cG = m.G1
	if cG == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	be = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = ba
	az = bb
	u = be
	v = bc
	w = bd
	goto h
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = o
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(L))) = i
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = n
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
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
	f = bl
	goto j
k:
	p = az
	goto l
m:
	if p != 0 {
		r = c
		H = p
		I = u
		J = v
		K = w
		goto b
	}
	if c&3 != 0 {
		r = c
		H = p
		I = u
		J = v
		K = w
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo&31 != 12 {
		r = c
		H = p
		I = u
		J = v
		K = w
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = aA & -2
	X = aB
	N = aB
	e = aA
	goto n
o:
	x = X
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(x == 17967944)
	if x == 17967944 {
		aE = x
		ab = aC
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if Y != 0 {
		x = Y
		goto ad
	}
	Z = Y
	aa = aC
	goto p
q:
	m.StepsLeft = b - 1
	Fn4019(m, N, 17967944)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		i = c
		j = Z
		k = aa
		l = N
		n = e
		o = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	O = c + 20
	if e&1 == 0 {
		goto ae
	}
	P = O
af:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(P+144))))
	if bv == 0 {
		aZ = c
		aq = P
		ar = ab
		as = O
		at = e
		goto N
	}
	h = P
	y = 0
	g = O
	goto v
ae:
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bu
	goto af
w:
	U = 73
	ao = y
	ap = e
	goto e
x:
	Q = 0
	by = m.G1
	if by == 2 {
		goto ag
	}
	d = c
	z = Q
	aF = Q
ah:
	bG = m.G1
	if bG == 2 {
		goto ai
	}
	R = Q
aj:
	bN = m.G1
	if bN != 0 {
		goto ak
	}
	q = base.B2i32(d == 0)
al:
	bO = m.G1
	if bO == 0 {
		goto am
	}
	A = z
	B = q
	aI = Q
an:
	bQ = m.G1
	if bQ == 0 {
		goto ao
	}
ap:
	bR = m.G1
	aK = 0
	if base.B2i32(bR == aK)|base.B2i32(R == aK) != 0 {
		goto aq
	}
ar:
	bT = m.G1
	if bT == 0 {
		goto as
	}
at:
	bU = m.G1
	if bU == 0 {
		goto au
	}
	C = A
	D = B
c:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(R == 1) != 0 {
		goto av
	}
aw:
	b0 = m.G1
	if b0 == 0 {
		goto ax
	}
	aO = d
	aP = C
	aQ = D
ay:
	b1 = m.G1
	if b1 == 0 {
		goto az
	}
	ae = aO
aA:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(R == 2) != 0 {
		goto aB
	}
aC:
	b5 = m.G1
	if b5 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = 1
	cf = m.G1
	if cf == aS {
		i = c
		j = h
		k = y
		l = g
		n = e
		o = aS
		goto a
	}
	E = aR
	goto y
ag:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	bE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	d = bD
	z = bF
	aF = bE
	goto ah
d:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ai
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ag
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aR = 0
	goto f
ai:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	R = bM
	goto aj
ak:
	q = aF
	goto al
am:
	if q != 0 {
		C = z
		D = q
		goto c
	}
	if d&3 != 0 {
		C = z
		D = q
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if bP&31 != 12 {
		C = z
		D = q
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	A = aG
	B = aH
	aI = aH
	goto an
ao:
	ad = aI
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 17967944 {
		goto at
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if aJ != 0 {
		ad = aJ
		goto aE
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4019(m, B, 17967944)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		af = d
		ag = A
		ah = B
		ai = 0
		goto d
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aL = d + 20
	if A&1 == 0 {
		goto aF
	}
	S = aL
aG:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(S+144))))
	if bW == 0 {
		aO = S
		aP = A
		aQ = B
		goto ay
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if bX != 0 {
		goto aH
	}
	aM = 6
aI:
	aR = aM
	goto f
aF:
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	S = bV
	goto aG
aH:
	aM = 0
	goto aI
av:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16798736)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bZ = m.G1
	if bZ == aN {
		af = d
		ag = C
		ah = D
		ai = aN
		goto d
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = b2
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3993(m, ae, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		af = ae
		ag = aP
		ah = aQ
		ai = 2
		goto d
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if E != 0 {
		goto aJ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if ch&31 != 12 {
		W = c
		au = h
		av = E
		aw = g
		ax = e
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aU = aT & -2
	ak = aU
	F = aU
	G = aT
	goto A
aJ:
	U = 64
	ao = E
	ap = e
	goto e
B:
	T = ak
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 17967944 {
		aV = T
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if al != 0 {
		T = al
		goto aK
	}
	am = al
	goto C
D:
	m.StepsLeft = b - 1
	Fn4019(m, F, 17967944)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		i = am
		j = h
		k = F
		l = g
		n = G
		o = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	an = 1
	if G&an != 0 {
		goto aL
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = cn
aM:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aW+144))))
	if co == 0 {
		a0 = an
		a1 = h
		a2 = F
		a3 = g
		a4 = G
		goto X
	}
	aX = an
	goto I
aL:
	aW = g
	goto aM
J:
	cq = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cq&U != 0 {
		goto aN
	}
	aY = 0
aO:
	m.StepsLeft = b
	return aY
aN:
	aY = 6
	goto aO
K:
	m.StepsLeft = b - 1
	Fn4020(m, r, 16798736)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		i = r
		j = H
		k = I
		l = J
		n = K
		o = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	V = cv
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3993(m, V, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		i = V
		j = aq
		k = ar
		l = as
		n = at
		o = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn4020(m, W, 16798736)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		i = W
		j = au
		k = av
		l = aw
		n = ax
		o = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = cD
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3993(m, ay, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		i = ay
		j = a1
		k = a2
		l = a3
		n = a4
		o = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4461(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, as, at, au, av, aw, f, ax, ay, az, aA, aB, g, F, G, H int32
	var I, aC, aD, aE, aF, aG, aH, aI, J, aJ, aK, d, q, aL, aM, k int32
	var r, K, L, N, O, aN, s, aO, P, Q, R, S, aP, t, T, aQ int32
	var U, aR, V, aS, aT, W, X, u, v, Y, aU, h, aV, aW, i, aX int32
	var aY, Z, aZ, a0, a1, a2, aa, a3, ab, ac, ad, ae, af, a4, a5, w int32
	var b, x, y, a6, l, z, a7, ag, a8, a9, ah, A, B, ba, ai, aj int32
	var bb, bc, C, ak, D, al, bd, n, be, o, bf, bg, am, bh, bi, bj int32
	var bk, an, bl, ao, bm, ap, aq, bn, bo, bp, p, bq, br, E, bs, ar int32
	var bt, bu, bv, bw, bx, by, bz, j, bA, bB, bC int32
	e = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	g = l0
	F = e
	G = e
	H = e
	I = e
g:
	aC = m.G1
	if aC == 2 {
		goto h
	}
	J = e
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	w = F
	b = G
	x = H
	y = I
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	A = g
	B = x
m:
	ba = m.G1
	ai = 0
	if base.B2i32(ba == ai)|base.B2i32(J == ai) != 0 {
		goto n
	}
a:
	bc = m.G1
	if bc == 0 {
		goto o
	}
p:
	m.StepsLeft = c
	return
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = ax
	F = ay
	G = az
	H = aA
	I = aB
	goto g
q:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aj
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = y
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	m.StepsLeft = c
	return
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	J = aI
	goto i
j:
	aK = m.G0
	d = aK - 48
	m.G0 = d
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	aL = *(*int32)(unsafe.Add(a, _consts[49]))
	if aL == q {
		goto r
	}
	V = q
s:
	aS = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS+16))))
	W = aT - 12
	if W != 0 {
		goto t
	}
u:
	X = *(*int32)(unsafe.Add(a, _consts[49]))
	if X == 0 {
		goto v
	}
	h = X
w:
	if h == 0 {
		i = h
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[50]))
	if aV != 0 {
		i = h
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+328)))
	ac = aW
x:
	ad = ac + 16
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	af = 8
	a4 = ae | af
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	w = ae & af
	b = d
	x = base.B2i32(a5&64 == 0)
	y = V
	goto k
r:
	aM = m.G0
	k = aM - 16
	m.G0 = k
	r = *(*int32)(unsafe.Add(a, _consts[72]))
	K = *(*int32)(unsafe.Add(a, _consts[49]))
	if K != 0 {
		s = K
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = L
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(L+28)))
	if O == N {
		s = N
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(O+12)))
	s = aN
c:
	aO = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if s != aO {
		goto y
	}
z:
	T = r + 48
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	*(*int32)(unsafe.Add(a, uint32(d+4))) = U
	m.G0 = k + 16
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = aR
	goto s
y:
	P = *(*int32)(unsafe.Add(a, _consts[49]))
	if P != 0 {
		t = P
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	if S == R {
		t = R
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(S+12)))
	t = aP
d:
	*(*int32)(unsafe.Add(a, uint32(r+44))) = t
	goto z
t:
	base.MemoryFill(m, g+12, int32(0), W)
	goto u
b:
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if aX == 1 {
		goto A
	}
B:
	if i == 0 {
		goto C
	}
	aa = i + 328
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = a3
E:
	ac = ab
	goto x
v:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	v = 0
	if u == v {
		i = v
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if Y == 0 {
		i = v
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	h = aU
	goto w
A:
	aY = *(*int32)(unsafe.Add(a, _consts[72]))
	Z = aY + 616
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aZ != 0 {
		aa = Z
		goto D
	}
	goto B
C:
	a0 = *(*int32)(unsafe.Add(a, _consts[72]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+328)))
	ab = a2
	goto E
l:
	if x != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	z = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if z == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+28)))
	ag = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+526))))
	if a8&64 == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4194304
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	A = b + 4
	B = ag + 520
	goto m
n:
	aj = 0
	m.StepsLeft = c - 1
	Fn9101(m, A, B, aj)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto q
	}
	goto a
o:
	if w == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	bp = *(*int32)(unsafe.Add(a, _consts[49]))
	if bp == 0 {
		goto H
	}
I:
	m.G0 = b + 48
	goto p
F:
	C = 0
	ak = *(*int32)(unsafe.Add(a, _consts[49]))
	if ak == C {
		goto J
	}
	n = ak
K:
	if n != 0 {
		goto L
	}
M:
	o = n
e:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if bf == 1 {
		goto N
	}
O:
	if o == 0 {
		goto P
	}
	an = o + 328
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bl
R:
	ap = ao
S:
	aq = ap + 16
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	bo = bn & 65527
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(bo)
	goto G
T:
	bm = *(*int32)(unsafe.Add(a, uint32(n+328)))
	ap = bm
	goto S
J:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if D == 0 {
		o = C
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if al == 0 {
		o = C
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(al+12)))
	n = bd
	goto K
L:
	be = *(*int32)(unsafe.Add(a, _consts[50]))
	if be == 0 {
		goto T
	}
	goto M
N:
	bg = *(*int32)(unsafe.Add(a, _consts[72]))
	am = bg + 616
	bh = *(*int32)(unsafe.Add(a, uint32(am)))
	if bh != 0 {
		an = am
		goto Q
	}
	goto O
P:
	bi = *(*int32)(unsafe.Add(a, _consts[72]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+32)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+328)))
	ao = bk
	goto R
H:
	p = *(*int32)(unsafe.Add(a, _consts[72]))
	bq = *(*int32)(unsafe.Add(a, uint32(p+184)))
	br = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if bq == br {
	}
	E = p + 48
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	ar = bs - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ar
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ar
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if bt == 0 {
		goto U
	}
V:
	goto I
U:
	*(*int32)(unsafe.Add(a, uint32(p+44))) = 0
	goto V
}
func Fn4806(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bs, bt, bu, bv, bw, u, bx, by, bz, bA, bB, bC, c, e, ay int32
	var az, aA, f, bD, bE, bF, bG, bH, bI, bJ, h, bK, bL, Y, aB, Z int32
	var aa, r, bM, bN, aC, ab, aD, aE, bO, bP, ac, ad, v, d, bQ, bR int32
	var aF, bS, bT, K, bU, aG, aH, aI, bV, ae, bW, aJ, L, bX, bY, bZ int32
	var b0, b1, b2, aK, b3, b4, D, E, b5, b6, b7, b8, b9, ca, cb, af int32
	var cc, aL, cd, aM, aN, ce, cf, ag, cg, N, ch, ci, ah, cj, ck, aO int32
	var cl, aP, cm, aQ, aR, aS, cn, co, cp, cq, cr, cs, aT, ct, cu, cv int32
	var ai, aU, cw, aj, cx, i, aV, cy, cz, O, cA, cB, ak, al, cC, cD int32
	var cE, P, cF, aW, Q, cG, cH, cI, cJ, cK, cL, aX, cM, cN, F, G int32
	var cO, cP, cQ, cR, cS, cT, cU, am, cV, aY, cW, aZ, a0, cX, cY, an int32
	var cZ, R, c0, c1, ao, c2, c3, a1, c4, a2, c5, a3, a4, a5, c6, c7 int32
	var c8, c9, da, db, a6, dc, dd, de, ap, df, aq, dg, g, S, dh, H int32
	var di, T, dj, dk, dl, dm, dn, U, do, dp, dq, dr, V, ar, as, a7 int32
	var ds, dt, du, dv, dw, dx, dy, a8, dz, dA, dB, at, au, dC, a9, dD int32
	var dE, ba, dF, dG, dH, dI, dJ, dK, dL, W, dM, dN, dO, bb, dP, j int32
	var dQ, dR, dS, dT, bc, X, w, dU, dV, dW, x, dX, dY, bd, be, dZ int32
	var d0, d1, d2, d3, d4, bf, d5, d6, I, J, d7, d8, d9, ea, eb, ec int32
	var ed, av, ee, bg, ef, bh, bi, eg, eh, bj, ei, aw, ej, ek, ax, el int32
	var em, bk, en, eo, bl, bm, bn, ep, eq, er, es, et, eu, bo, ev, ew int32
	var ex, ey, ez, eA, bp, s, y, z, t, A, eB, eC, eD, eE, eF, bq int32
	var br, eG, k, l, n, o, p, q, eH, eI, eJ, eK, eL, eM, B, eN int32
	var eO, eP int32
	_, _ = em, eC
	C = 0
	bs = m.G1
	if bs == 2 {
		goto l
	}
	c = l0
	e = l1
	ay = C
	az = C
	aA = C
	f = C
m:
	bD = m.G1
	if bD == 2 {
		goto n
	}
	h = C
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	Z = ay
	aa = az
	r = aA
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	v = Z
	d = aa
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
u:
	bR = m.G1
	aF = 0
	if base.B2i32(bR == aF)|base.B2i32(h == aF) != 0 {
		goto v
	}
	K = v
w:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	aH = K
y:
	aI = aH
z:
	bV = m.G1
	if bV != 0 {
		goto A
	}
	ae = base.B2i32(d == 0)
B:
	bW = m.G1
	if ae|bW == 0 {
		goto C
	}
	L = ae
D:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	aj = e
F:
	cx = m.G1
	if cx == 0 {
		s = c
		y = aj
		z = L
		t = d
		A = f
		goto b
	}
	i = aj
	aV = L
G:
	cy = m.G1
	if cy == 0 {
		goto H
	}
	O = aV
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	al = O
K:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	P = al
M:
	cF = m.G1
	if cF == 0 {
		goto N
	}
	Q = P
O:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
	aq = i
Q:
	dg = m.G1
	if dg == 0 {
		s = c
		y = aq
		z = Q
		t = d
		A = f
		goto b
	}
	g = aq
	S = Q
c:
	dh = m.G1
	if dh != 0 {
		goto R
	}
	H = c + 16
S:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
	j = d
U:
	dQ = m.G1
	if dQ == 0 {
		goto V
	}
	X = H
	w = f
W:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
	x = X
Y:
	dX = m.G1
	dY = m.G1
	if dY != 0 {
		goto Z
	}
	bd = base.B2i32(x != 2)
aa:
	if bd != 0 {
		goto ab
	}
	be = 1
ac:
	if be != 0 {
		goto ad
	}
ae:
	eA = m.G1
	if eA == 0 {
		goto af
	}
	bp = c
ag:
	s = bp
	y = g
	z = x
	t = j
	A = w
b:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(h == 7) != 0 {
		goto ah
	}
ai:
	eE = m.G1
	if eE == 0 {
		goto aj
	}
	bq = t
ak:
	br = bq
al:
	eG = m.G1
	if eG == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 24
	bw = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	by = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bx
	e = bC
	ay = by
	az = bz
	aA = bA
	f = bB
	goto m
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = q
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 24
	m.StepsLeft = b
	return 0
n:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	h = bJ
	goto o
p:
	bL = m.G0
	Y = bL - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c
	aB = 2
	Z = base.B2i32(c == aB)
	aa = aB
	r = Y
	goto q
r:
	if Z != 0 {
		br = aa
		goto al
	}
	if e == 0 {
		goto an
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e+68)))
	aC = bN & 16777215
ao:
	ab = *(*int32)(unsafe.Add(a, _consts[75]))
	if ab != 0 {
		ad = ab
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, _consts[76]))
	if aD < 0 {
		ad = ab
		goto g
	}
	aE = aD & 16777215
	bO = *(*int32)(unsafe.Add(a, _consts[57]))
	if aE < bO {
		goto ap
	}
	ac = 0
aq:
	*(*int32)(unsafe.Add(a, _consts[75])) = ac
	ad = ac
g:
	v = aC
	d = ad
	goto s
an:
	aC = 0
	goto ao
ap:
	bP = *(*int32)(unsafe.Add(a, uint32(aE<<4)+uint32(_consts[58])))
	ac = bP
	goto aq
t:
	switch v {
	case 0:
		s = c
		y = e
		z = v
		t = d
		A = f
		goto b
	default:
		aI = v
		goto z
	case 2:
	}
	goto u
v:
	m.StepsLeft = b - 1
	bS = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		k = c
		l = e
		n = v
		o = d
		p = f
		q = 0
		goto a
	}
	K = bS
	goto w
x:
	aG = base.B2i32(K == 0)
	if K == 0 {
		s = c
		y = e
		z = aG
		t = d
		A = f
		goto b
	}
	aH = aG
	goto y
A:
	ae = aI
	goto B
C:
	aJ = base.B2i32(e != d)
	if e != d {
		i = e
		aV = aJ
		goto G
	}
	L = aJ
	goto D
E:
	bY = m.G1
	if bY == 2 {
		goto ar
	}
	D = c
	E = e
as:
	b5 = m.G1
	if b5 == 2 {
		goto at
	}
	af = 0
au:
	cc = m.G1
	if E != 0 {
		goto av
	}
	aL = 1
aw:
	if aL != 0 {
		goto ax
	}
	N = D
ay:
	ch = m.G1
	if ch == 0 {
		goto az
	}
	ah = E
aA:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(af == 1) != 0 {
		goto aB
	}
	aP = N
aC:
	cm = m.G1
	if cm == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = 1
	cw = m.G1
	if cw == aU {
		k = c
		l = e
		n = L
		o = d
		p = f
		q = aU
		goto a
	}
	aj = ai
	goto F
ar:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	D = b3
	E = b4
	goto as
h:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aS
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	ai = 0
	goto d
at:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	af = cb
	goto au
av:
	aL = cc
	goto aw
ax:
	cd = m.G1
	aM = 0
	if base.B2i32(cd == aM)|base.B2i32(af == aM) != 0 {
		goto aE
	}
	ag = D
aF:
	cg = m.G1
	if cg == 0 {
		goto aG
	}
	N = ag
	goto ay
aE:
	aN = 0
	m.StepsLeft = b - 1
	ce = Fn3597(m, D, aN)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aQ = D
		aR = E
		aS = aN
		goto h
	}
	ag = ce
	goto aF
aG:
	ai = ag
	goto d
az:
	ci = *(*int32)(unsafe.Add(a, uint32(E+68)))
	ah = ci & 16777215
	goto aA
aB:
	m.StepsLeft = b - 1
	ck = Fn3597(m, N, ah)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cl = m.G1
	if cl == aO {
		aQ = N
		aR = ah
		aS = aO
		goto h
	}
	aP = ck
	goto aC
aD:
	ai = aP
	goto d
H:
	cz = *(*int32)(unsafe.Add(a, uint32(i+12)))
	O = base.B2i32(cz != 1)
	goto I
J:
	if O != 0 {
		g = i
		S = O
		goto c
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(i+71))))
	ak = cB & 1
	if ak != 0 {
		g = i
		S = ak
		goto c
	}
	al = ak
	goto K
L:
	m.StepsLeft = b - 1
	cD = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		k = c
		l = i
		n = al
		o = d
		p = f
		q = 2
		goto a
	}
	P = cD
	goto M
N:
	aW = base.B2i32(P == 0)
	if P == 0 {
		g = i
		S = aW
		goto c
	}
	Q = aW
	goto O
P:
	cH = m.G1
	if cH == 2 {
		goto aH
	}
	F = c
	G = d
aI:
	cO = m.G1
	if cO == 2 {
		goto aJ
	}
	am = 0
aK:
	cV = m.G1
	if G != 0 {
		goto aL
	}
	aY = 1
aM:
	if aY != 0 {
		goto aN
	}
	R = F
aO:
	c0 = m.G1
	if c0 == 0 {
		goto aP
	}
	ao = G
aQ:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(am == 1) != 0 {
		goto aR
	}
	a2 = R
aS:
	c5 = m.G1
	if c5 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	df = m.G1
	if df == 1 {
		k = c
		l = i
		n = Q
		o = d
		p = f
		q = 3
		goto a
	}
	aq = ap
	goto Q
aH:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aX)))
	cN = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	F = cM
	G = cN
	goto aI
i:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = a5
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	ap = 0
	goto e
aJ:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	am = cU
	goto aK
aL:
	aY = cV
	goto aM
aN:
	cW = m.G1
	aZ = 0
	if base.B2i32(cW == aZ)|base.B2i32(am == aZ) != 0 {
		goto aU
	}
	an = F
aV:
	cZ = m.G1
	if cZ == 0 {
		goto aW
	}
	R = an
	goto aO
aU:
	a0 = 0
	m.StepsLeft = b - 1
	cX = Fn3597(m, F, a0)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		a3 = F
		a4 = G
		a5 = a0
		goto i
	}
	an = cX
	goto aV
aW:
	ap = an
	goto e
aP:
	c1 = *(*int32)(unsafe.Add(a, uint32(G+68)))
	ao = c1 & 16777215
	goto aQ
aR:
	m.StepsLeft = b - 1
	c3 = Fn3597(m, R, ao)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	c4 = m.G1
	if c4 == a1 {
		a3 = R
		a4 = ao
		a5 = a1
		goto i
	}
	a2 = c3
	goto aS
aT:
	ap = a2
	goto e
R:
	H = S
	goto S
T:
	T = 0
	dj = m.G1
	if dj == 2 {
		goto aX
	}
	V = T
	ar = T
	as = d
	a7 = T
aY:
	ds = m.G1
	if ds == 2 {
		goto aZ
	}
	a8 = T
a0:
	dz = m.G1
	if dz == 0 {
		goto a1
	}
	at = as
	au = a7
a2:
	dC = m.G1
	a9 = 0
	if base.B2i32(dC == a9)|base.B2i32(a8 == a9) != 0 {
		goto a3
	}
	ba = V
a4:
	dF = m.G1
	if dF == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dP = m.G1
	if dP == 1 {
		k = c
		l = g
		n = H
		o = d
		p = f
		q = 4
		goto a
	}
	j = bb
	goto U
aX:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(U)))
	dp = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = do
	ar = dp
	as = dq
	a7 = dr
	goto aY
a6:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = au
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	bb = 0
	goto j
aZ:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	a8 = dy
	goto a0
a1:
	dA = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	dB = Fn3564(m, as)
	a = m.M
	b = m.StepsLeft
	at = dB
	au = dA
	goto a2
a3:
	m.StepsLeft = b - 1
	dD = Fn7552(m, au, V, ar, at)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a6
	}
	ba = dD
	goto a4
a5:
	bb = ba
	goto j
V:
	dR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dS&32 != 0 {
		goto a7
	}
	bc = H
a8:
	X = bc
	w = dR
	goto W
a7:
	dT = *(*int32)(unsafe.Add(a, uint32(H)))
	bc = dT
	goto a8
X:
	m.StepsLeft = b - 1
	dV = Fn7562(m, j, 0, X, w, g)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		k = c
		l = g
		n = X
		o = j
		p = w
		q = 5
		goto a
	}
	x = dV
	goto Y
Z:
	bd = x
	goto aa
ab:
	be = dX
	goto ac
ad:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(h == 6) != 0 {
		goto a9
	}
ba:
	ez = m.G1
	if ez == 0 {
		s = c
		y = g
		z = x
		t = j
		A = w
		goto b
	}
	goto ae
a9:
	d0 = m.G1
	if d0 == 2 {
		goto bb
	}
	I = c
	J = g
bc:
	d7 = m.G1
	if d7 == 2 {
		goto bd
	}
	av = 0
be:
	ee = m.G1
	if J != 0 {
		goto bf
	}
	bg = 1
bg:
	if bg != 0 {
		goto bh
	}
	aw = I
bi:
	ej = m.G1
	if ej == 0 {
		goto bj
	}
	ax = J
bk:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(av == 1) != 0 {
		goto bl
	}
bm:
	eo = m.G1
	if eo == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ey = m.G1
	if ey == 1 {
		k = c
		l = g
		n = x
		o = j
		p = w
		q = 6
		goto a
	}
	goto ba
bb:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	I = d5
	J = d6
	goto bc
k:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bn
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bl
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	goto f
bd:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	av = ed
	goto be
bf:
	bg = ee
	goto bg
bh:
	ef = m.G1
	bh = 0
	if base.B2i32(ef == bh)|base.B2i32(av == bh) != 0 {
		goto bn
	}
	bj = I
bo:
	ei = m.G1
	if ei == 0 {
		goto f
	}
	aw = bj
	goto bi
bn:
	bi = 0
	m.StepsLeft = b - 1
	eg = Fn3597(m, I, bi)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		bl = I
		bm = J
		bn = bi
		goto k
	}
	bj = eg
	goto bo
bj:
	ek = *(*int32)(unsafe.Add(a, uint32(J+68)))
	ax = ek & 16777215
	goto bk
bl:
	m.StepsLeft = b - 1
	em = Fn3597(m, aw, ax)
	a = m.M
	b = m.StepsLeft
	bk = 1
	en = m.G1
	if en == bk {
		bl = aw
		bm = ax
		bn = bk
		goto k
	}
	goto bm
af:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = r + 12
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	bp = j
	goto ag
ah:
	m.StepsLeft = b - 1
	eC = Fn6077(m, s)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		k = s
		l = y
		n = z
		o = t
		p = A
		q = 7
		goto a
	}
	goto ai
aj:
	eF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bq = eF
	goto ak
am:
	m.G0 = r + 16
	m.StepsLeft = b
	return br
}
func Fn5000(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, a7, a8, a9, ba, bb, bc, C, bd, be, bf, bg, bh, bi, bj, ab int32
	var bk, ac, q, bl, ad, r, bm, bn, bo, bp, bq, s, br, bs, bt, bu int32
	var c, ae, f, af, bv, bw, bx, by, bz, bA, bB, D, bC, g, e, bD int32
	var bE, ag, ah, E, k, l, bF, t, F, G, bG, ai, bH, bI, aj, bJ int32
	var ak, H, bK, al, am, I, u, J, K, bL, n, v, w, x, bM, an int32
	var bN, bO, ao, ap, aq, ar, as, bP, bQ, bR, bS, bT, bU, y, bV, bW int32
	var bX, at, bY, L, bZ, au, N, o, av, aw, O, ax, b0, ay, az, P int32
	var Q, aA, aB, R, b1, aC, aD, S, T, z, aE, aF, aG, aH, aI, h int32
	var aJ, b2, d, b3, b4, b5, b6, b7, aK, b8, b9, ca, cb, cc, cd, U int32
	var V, aL, aM, aN, W, aO, ce, aP, cf, cg, aQ, aR, i, X, A, aS int32
	var aT, aU, aV, aW, j, aX, ch, p, ci, cj, ck, aY, cl, cm, cn, co int32
	var Y, Z, aZ, a0, a1, aa, a2, cp, cq, a3, a4, B, cr, cs, ct, cu int32
	var cv, a5, cw, cx, cy, cz, cA int32
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	C = l0
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	ab = 0
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	q = C
l:
	bl = m.G1
	ad = 0
	if base.B2i32(bl == ad)|base.B2i32(ab == ad) != 0 {
		goto m
	}
	L = q
n:
	bZ = m.G1
	if bZ == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	C = bc
	goto h
p:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + a5
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = q
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + a5
	m.StepsLeft = b
	return 0
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ab = bj
	goto j
k:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if ac != 0 {
		q = ac
		goto l
	}
	m.StepsLeft = b
	return 8
m:
	r = 0
	bm = m.G1
	if bm == 2 {
		goto q
	}
	c = q
	ae = r
	f = r
	af = r
r:
	bv = m.G1
	if bv == 2 {
		goto s
	}
	D = r
t:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	g = ae
	e = af
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	E = g
	k = f
	l = e
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	G = E
z:
	bG = m.G1
	ai = 0
	if base.B2i32(bG == ai)|base.B2i32(D == ai) != 0 {
		goto A
	}
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	aj = G
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
	al = c
	am = aj
F:
	I = al
	u = am
	J = k
	K = l
d:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	n = I
	v = u
	w = J
	x = K
b:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(D == 1) != 0 {
		goto H
	}
I:
	bO = m.G1
	if bO == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bY = m.G1
	if bY == 1 {
		goto p
	}
	L = at
	goto n
q:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c = br
	ae = bs
	f = bu
	af = bt
	goto r
f:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = as
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aq
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
	at = 0
	goto e
s:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	D = bB
	goto t
u:
	g = 0
	e = base.B2i32(c == 2)
	goto v
w:
	if e != 0 {
		I = c
		u = g
		J = f
		K = e
		goto d
	}
	if c == 0 {
		n = c
		v = g
		w = f
		x = e
		goto b
	}
	if c&3 != 0 {
		n = c
		v = g
		w = f
		x = e
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&31 != 12 {
		n = c
		v = g
		w = f
		x = e
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = ag & -2
	E = ah
	k = ag
	l = ah
	goto x
y:
	t = E
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18080988 {
		aj = t
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto K
	}
	G = F
	goto z
A:
	m.StepsLeft = b - 1
	Fn4019(m, l, 18080988)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ao = c
		ap = G
		aq = k
		ar = l
		as = 0
		goto f
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ak = c + 20
	H = k & 1
	if H != 0 {
		I = H
		u = ak
		J = k
		K = l
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = H
	am = bK
	goto F
G:
	at = u
	goto e
H:
	m.StepsLeft = b - 1
	Fn4020(m, n, 16916253)
	a = m.M
	b = m.StepsLeft
	an = 1
	bN = m.G1
	if bN == an {
		ao = n
		ap = v
		aq = w
		ar = x
		as = an
		goto f
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	au = 0
	N = *(*int32)(unsafe.Add(a, uint32(L+12)))
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	if o == au {
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if av == aw {
		goto M
	}
	O = av
	ax = au
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	ay = ax + b0
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if az != aw {
		O = az
		ax = ay + 20
		goto N
	}
	P = ay + 68
O:
	Q = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if aA != 0 {
		goto P
	}
	S = P
Q:
	if Q == 0 {
		i = S
		goto a
	}
	T = S + 16
	z = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if z <= 0 {
		i = T
		goto a
	}
	aE = z & 3
	aF = 4
	aG = *(*int32)(unsafe.Add(a, uint32(Q+aF)))
	aH = 0
	if uint32(aF) <= uint32(z) {
		goto R
	}
	aL = T
	aM = aH
S:
	aN = aL
	W = aG + aM<<2
	aO = aE
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	aP = 8
	cf = *(*int32)(unsafe.Add(a, uint32(ce+aP)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+aP)))
	aQ = aN + cg + 45
	aR = aO - 1
	if aR != 0 {
		aN = aQ
		W = W + 4
		aO = aR
		goto T
	}
	i = aQ
a:
	if N == 0 {
		B = i
		goto c
	}
	X = i + 16
	A = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if A <= 0 {
		B = X
		goto c
	}
	aS = A & 3
	aT = 4
	aU = *(*int32)(unsafe.Add(a, uint32(N+aT)))
	aV = 0
	if uint32(aT) <= uint32(A) {
		goto U
	}
	aZ = X
	a0 = aV
V:
	a1 = aZ
	aa = aU + a0<<2
	a2 = aS
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	a3 = a1 + cq + 17
	a4 = a2 - 1
	if a4 != 0 {
		a1 = a3
		aa = aa + 4
		a2 = a4
		goto W
	}
	B = a3
c:
	m.StepsLeft = b
	return B + 8
L:
	i = 32
	goto a
M:
	P = 48
	goto O
P:
	aB = P
	R = aA
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	aC = aB + b1<<2 + 8
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if aD != 0 {
		aB = aC
		R = aD
		goto X
	}
	S = aC
	goto Q
R:
	aI = T
	h = aG
	aJ = aH
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	d = 8
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+d)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+d)))
	b5 = *(*int32)(unsafe.Add(a, uint32(h+d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+d)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+d)))
	aK = 4
	b8 = *(*int32)(unsafe.Add(a, uint32(h+aK)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+d)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+d)))
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+d)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+d)))
	U = b4 + (b7 + (ca + (aI + cd))) + 180
	V = aJ + aK
	if z&2147483644 != V {
		aI = U
		h = h + 16
		aJ = V
		goto Y
	}
	if aE == 0 {
		i = U
		goto a
	}
	aL = U
	aM = V
	goto S
U:
	aW = X
	j = aU
	aX = aV
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j+12)))
	p = 8
	ci = *(*int32)(unsafe.Add(a, uint32(ch+p)))
	cj = *(*int32)(unsafe.Add(a, uint32(j+p)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+p)))
	aY = 4
	cl = *(*int32)(unsafe.Add(a, uint32(j+aY)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+p)))
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+p)))
	Y = ci + (ck + (cm + (aW + co))) + 68
	Z = aX + aY
	if A&2147483644 != Z {
		aW = Y
		j = j + 16
		aX = Z
		goto Z
	}
	if aS == 0 {
		B = Y
		goto c
	}
	aZ = Y
	a0 = Z
	goto V
}
func Fn5180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aD, aE, aF, aG, aH, o, aI, aJ, aK, aL, aM, aN, c, N, d int32
	var af, y, f, aO, aP, aQ, aR, aS, aT, aU, e, aV, r, aW, O, P int32
	var z, A, aX, ag, Q, aY, ah, aZ, a0, s, ai, aj, l, R, a1, ak int32
	var a2, a3, a4, B, p, a5, a6, C, al, a7, a8, am, S, D, E, a9 int32
	var ba, bb, n, bc, F, bd, be, bf, bg, an, T, bh, ao, ap, aq, U int32
	var V, G, bi, t, u, v, w, bj, bk, bl, ar, W, X, Y, bm, bn int32
	var H, bo, bp, bq, Z, I, J, K, br, aa, bs, bt, bu, bv, bw, as int32
	var bx, by, at, au, bz, bA, bB, bC, bD, bE, bF, av, bG, bH, ab, aw int32
	var ac, ad, bI, ax, bJ, bK, bL, bM, bN, bO, bP, bQ, ay, bR, bS, bT int32
	var bU, bV, bW, L, bX, bY, bZ, ae, az, aA, aB, b0, aC, b1, b2, g int32
	var h, i, j, k, b3, b4, b5, b6, b7, b8, q, b9, ca, cb int32
	x = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	c = l0
	N = l1
	d = l2
	af = x
	y = x
	f = x
f:
	aO = m.G1
	if aO == 2 {
		goto g
	}
	e = x
h:
	aV = m.G1
	if aV != 0 {
		goto i
	}
	r = base.B2i32(d == 0)
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	z = r
	A = y
l:
	aX = m.G1
	if z != 0 {
		goto m
	}
	ag = 1
n:
	Q = 0
	aY = m.G1
	if base.B2i32(aY == Q)|base.B2i32(e == Q) != 0 {
		goto o
	}
	ah = Q
p:
	if ah != 0 {
		goto q
	}
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
	l = z
	R = A
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	B = R
	p = f
x:
	a5 = m.G1
	if a5 == 0 {
		goto y
	}
	S = c
	D = l
	E = B
z:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	n = D
B:
	bc = m.G1
	if bc == 0 {
		goto C
	}
	F = S
D:
	bd = m.G1
	if bd|F != 0 {
		goto E
	}
	T = n >> 1
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	ap = F
	aq = E
H:
	U = ap
	V = T
	G = aq
c:
	bi = m.G1
	if bi == 0 {
		goto I
	}
	t = U
	u = V
	v = G
	w = p
b:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bl = m.G1
	if bl == 0 {
		goto L
	}
	ar = t
	W = u
	X = v
	Y = w
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	H = ar
O:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	bq = m.G1
	if bq == 0 {
		goto R
	}
	Z = H
	I = W
	J = X
	K = Y
S:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	bV = m.G1
	if bV == 0 {
		goto V
	}
	L = Z
W:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
Y:
	bZ = m.G1
	if bZ == 0 {
		goto Z
	}
	ae = L
	az = I
	aA = J
	aB = K
aa:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
ac:
	b2 = m.G1
	if b2 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aI
	N = aN
	d = aJ
	af = aK
	y = aL
	f = aM
	goto f
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = k
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = j
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 24
	m.StepsLeft = b
	return 0
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	e = aU
	goto h
i:
	r = af
	goto j
k:
	if r != 0 {
		t = c
		u = r
		v = y
		w = f
		goto b
	}
	if d&3 != 0 {
		t = c
		u = r
		v = y
		w = f
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = O & 2048
	if P != 0 {
		t = c
		u = O
		v = P
		w = f
		goto b
	}
	z = base.B2i32(O&16415 != 16389)
	A = P
	goto l
m:
	ag = aX
	goto n
o:
	ah = ag
	goto p
q:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		g = c
		h = z
		i = A
		j = f
		k = 0
		goto a
	}
	goto r
s:
	s = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if s == 0 {
		ar = c
		W = s
		X = A
		Y = f
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s+8)))
	aj = base.B2i32(ai < 0)
	if ai < 0 {
		Z = c
		I = s
		J = aj
		K = f
		goto S
	}
	l = s
	R = aj
	goto t
u:
	m.StepsLeft = b - 1
	Fn5016(m, l)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a2 = m.G1
	if a2 == ak {
		g = c
		h = l
		i = R
		j = f
		k = ak
		goto a
	}
	goto v
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(l+96)))
	B = 6
	p = a4
	goto x
y:
	if p != 0 {
		U = c
		V = l
		G = B
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if a6 != 0 {
		U = c
		V = l
		G = B
		goto c
	}
	C = 2
	al = base.B2i32(uint32(C) <= uint32(c))
	if uint32(C) <= uint32(c) {
		ae = c
		az = C
		aA = al
		aB = p
		goto aa
	}
	a7 = base.B2i32(c != 1)
	if c != 1 {
		goto ae
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	am = a8
af:
	S = a7
	D = am
	E = al
	goto z
ae:
	am = C
	goto af
A:
	m.StepsLeft = b - 1
	ba = Fn5023(m, d, 3, D)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		g = S
		h = D
		i = E
		j = p
		k = 2
		goto a
	}
	n = ba
	goto B
C:
	if n&-3 != 0 {
		F = base.B2i32(n&1 == 0)
		goto D
	}
	m.StepsLeft = b
	return 2
E:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 3) != 0 {
		goto ag
	}
	an = n
ah:
	T = an
	goto F
ag:
	m.StepsLeft = b - 1
	bf = Fn5901(m, n)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		g = F
		h = n
		i = E
		j = p
		k = 3
		goto a
	}
	an = bf
	goto ah
G:
	ao = 0 - T&1
	ap = ao
	aq = d & ao
	goto H
I:
	m.StepsLeft = b
	return G
J:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		g = t
		h = u
		i = v
		j = w
		k = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	H = bn
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		g = H
		h = W
		i = X
		j = Y
		k = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aa = 0
	bs = m.G1
	if bs == 2 {
		goto ai
	}
	at = aa
	au = aa
aj:
	bz = m.G1
	if bz == 2 {
		goto ak
	}
	av = aa
al:
	bG = m.G1
	if bG == 0 {
		goto am
	}
	ac = at
	ad = au
an:
	bI = m.G1
	ax = 0
	if base.B2i32(bI == ax)|base.B2i32(av == ax) != 0 {
		goto ao
	}
ap:
	bK = m.G1
	if bK == 0 {
		goto aq
	}
d:
	bU = m.G1
	if bU == 1 {
		g = Z
		h = I
		i = J
		j = K
		k = 6
		goto a
	}
	goto U
ai:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(as)))
	by = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = by
	au = bx
	goto aj
ar:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ad
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ac
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	goto d
ak:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	av = bF
	goto al
am:
	bH = m.G0
	ab = bH - 16
	m.G0 = ab
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aw
	ac = aw
	ad = ab
	goto an
ao:
	m.StepsLeft = b - 1
	Fn8087(m, ac)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto ar
	}
	goto ap
aq:
	m.G0 = ad + 16
	goto d
V:
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	L = bW
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, L, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = L
		h = I
		i = J
		j = K
		k = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aC = 1
	m.StepsLeft = b - 1
	Fn8601(m, ae, 0, aC)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == aC {
		g = ae
		h = az
		i = aA
		j = aB
		k = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aD, aE, aF, aG, aH, o, aI, aJ, aK, aL, aM, aN, c, N, d int32
	var af, y, f, aO, aP, aQ, aR, aS, aT, aU, e, aV, r, aW, O, P int32
	var z, A, aX, ag, Q, aY, ah, aZ, a0, s, ai, aj, l, R, a1, ak int32
	var a2, a3, a4, B, p, a5, a6, C, al, a7, a8, am, S, D, E, a9 int32
	var ba, bb, n, bc, F, bd, be, bf, bg, an, T, bh, ao, ap, aq, U int32
	var V, G, bi, t, u, v, w, bj, bk, bl, ar, W, X, Y, bm, bn int32
	var H, bo, bp, bq, Z, I, J, K, br, aa, bs, bt, bu, bv, bw, as int32
	var bx, by, at, au, bz, bA, bB, bC, bD, bE, bF, av, bG, bH, ab, aw int32
	var ac, ad, bI, ax, bJ, bK, bL, bM, bN, bO, bP, bQ, ay, bR, bS, bT int32
	var bU, bV, bW, L, bX, bY, bZ, ae, az, aA, aB, b0, aC, b1, b2, g int32
	var h, i, j, k, b3, b4, b5, b6, b7, b8, q, b9, ca, cb int32
	x = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	c = l0
	N = l1
	d = l2
	af = x
	y = x
	f = x
f:
	aO = m.G1
	if aO == 2 {
		goto g
	}
	e = x
h:
	aV = m.G1
	if aV != 0 {
		goto i
	}
	r = base.B2i32(d == 0)
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	z = r
	A = y
l:
	aX = m.G1
	if z != 0 {
		goto m
	}
	ag = 1
n:
	Q = 0
	aY = m.G1
	if base.B2i32(aY == Q)|base.B2i32(e == Q) != 0 {
		goto o
	}
	ah = Q
p:
	if ah != 0 {
		goto q
	}
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
	l = z
	R = A
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	B = R
	p = f
x:
	a5 = m.G1
	if a5 == 0 {
		goto y
	}
	S = c
	D = l
	E = B
z:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	n = D
B:
	bc = m.G1
	if bc == 0 {
		goto C
	}
	F = S
D:
	bd = m.G1
	if bd|F != 0 {
		goto E
	}
	T = n >> 1
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	ap = F
	aq = E
H:
	U = ap
	V = T
	G = aq
c:
	bi = m.G1
	if bi == 0 {
		goto I
	}
	t = U
	u = V
	v = G
	w = p
b:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bl = m.G1
	if bl == 0 {
		goto L
	}
	ar = t
	W = u
	X = v
	Y = w
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	H = ar
O:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	bq = m.G1
	if bq == 0 {
		goto R
	}
	Z = H
	I = W
	J = X
	K = Y
S:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	bV = m.G1
	if bV == 0 {
		goto V
	}
	L = Z
W:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
Y:
	bZ = m.G1
	if bZ == 0 {
		goto Z
	}
	ae = L
	az = I
	aA = J
	aB = K
aa:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
ac:
	b2 = m.G1
	if b2 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aI
	N = aN
	d = aJ
	af = aK
	y = aL
	f = aM
	goto f
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = k
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = j
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 24
	m.StepsLeft = b
	return 0
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	e = aU
	goto h
i:
	r = af
	goto j
k:
	if r != 0 {
		t = c
		u = r
		v = y
		w = f
		goto b
	}
	if d&3 != 0 {
		t = c
		u = r
		v = y
		w = f
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = O & 2048
	if P != 0 {
		t = c
		u = O
		v = P
		w = f
		goto b
	}
	z = base.B2i32(O&16415 != 16389)
	A = P
	goto l
m:
	ag = aX
	goto n
o:
	ah = ag
	goto p
q:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		g = c
		h = z
		i = A
		j = f
		k = 0
		goto a
	}
	goto r
s:
	s = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if s == 0 {
		ar = c
		W = s
		X = A
		Y = f
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s+8)))
	aj = base.B2i32(ai < 0)
	if ai < 0 {
		Z = c
		I = s
		J = aj
		K = f
		goto S
	}
	l = s
	R = aj
	goto t
u:
	m.StepsLeft = b - 1
	Fn5016(m, l)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a2 = m.G1
	if a2 == ak {
		g = c
		h = l
		i = R
		j = f
		k = ak
		goto a
	}
	goto v
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(l+96)))
	B = 6
	p = a4
	goto x
y:
	if p != 0 {
		U = c
		V = l
		G = B
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if a6 != 0 {
		U = c
		V = l
		G = B
		goto c
	}
	C = 2
	al = base.B2i32(uint32(C) <= uint32(c))
	if uint32(C) <= uint32(c) {
		ae = c
		az = C
		aA = al
		aB = p
		goto aa
	}
	a7 = base.B2i32(c != 1)
	if c != 1 {
		goto ae
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	am = a8
af:
	S = a7
	D = am
	E = al
	goto z
ae:
	am = C
	goto af
A:
	m.StepsLeft = b - 1
	ba = Fn5023(m, d, 1025, D)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		g = S
		h = D
		i = E
		j = p
		k = 2
		goto a
	}
	n = ba
	goto B
C:
	if n&-3 != 0 {
		F = base.B2i32(n&1 == 0)
		goto D
	}
	m.StepsLeft = b
	return 2
E:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 3) != 0 {
		goto ag
	}
	an = n
ah:
	T = an
	goto F
ag:
	m.StepsLeft = b - 1
	bf = Fn5901(m, n)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		g = F
		h = n
		i = E
		j = p
		k = 3
		goto a
	}
	an = bf
	goto ah
G:
	ao = T << 22 >> 31
	ap = ao
	aq = d & ao
	goto H
I:
	m.StepsLeft = b
	return G
J:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		g = t
		h = u
		i = v
		j = w
		k = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	H = bn
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		g = H
		h = W
		i = X
		j = Y
		k = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aa = 0
	bs = m.G1
	if bs == 2 {
		goto ai
	}
	at = aa
	au = aa
aj:
	bz = m.G1
	if bz == 2 {
		goto ak
	}
	av = aa
al:
	bG = m.G1
	if bG == 0 {
		goto am
	}
	ac = at
	ad = au
an:
	bI = m.G1
	ax = 0
	if base.B2i32(bI == ax)|base.B2i32(av == ax) != 0 {
		goto ao
	}
ap:
	bK = m.G1
	if bK == 0 {
		goto aq
	}
d:
	bU = m.G1
	if bU == 1 {
		g = Z
		h = I
		i = J
		j = K
		k = 6
		goto a
	}
	goto U
ai:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(as)))
	by = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = by
	au = bx
	goto aj
ar:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ad
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ac
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	goto d
ak:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	av = bF
	goto al
am:
	bH = m.G0
	ab = bH - 16
	m.G0 = ab
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aw
	ac = aw
	ad = ab
	goto an
ao:
	m.StepsLeft = b - 1
	Fn8087(m, ac)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto ar
	}
	goto ap
aq:
	m.G0 = ad + 16
	goto d
V:
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	L = bW
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, L, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = L
		h = I
		i = J
		j = K
		k = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aC = 1
	m.StepsLeft = b - 1
	Fn8601(m, ae, 0, aC)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == aC {
		g = ae
		h = az
		i = aA
		j = aB
		k = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5292(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bF, bG, bH, bI, bJ, e, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var f, aN, aO, aP, aQ, al, aR, y, z, bT, bU, bV, bW, bX, bY, bZ int32
	var p, b0, b1, aS, aT, b2, l, A, h, c, k, b3, n, b4, b5, B int32
	var C, D, q, aU, am, aV, an, ao, aW, aX, b6, aY, aZ, a0, a1, b7 int32
	var ap, aq, a2, a3, ar, b8, as, a4, a5, a6, a7, a8, a9, at, au, av int32
	var aw, ax, ay, az, E, b9, ba, ca, cb, aA, cc, bb, F, G, H, I int32
	var J, K, L, N, cd, bc, bd, O, aB, be, bf, aC, aD, bg, ce, bh int32
	var bi, i, aE, P, r, bj, Q, R, S, cf, bk, cg, T, s, ch, t int32
	var ci, cj, ck, cl, cm, u, cn, co, cp, cq, j, v, bl, bm, cr, cs int32
	var ct, cu, cv, cw, cx, aF, cy, cz, aG, bn, aH, o, aI, cA, cB, bo int32
	var bp, bq, U, V, cC, aJ, br, cD, bs, cE, cF, cG, bt, cH, bu, bv int32
	var W, X, cI, bw, cJ, cK, bx, by, bz, cL, cM, cN, cO, cP, cQ, w int32
	var cR, cS, cT, bA, bB, cU, aK, cV, cW, Y, bC, cX, cY, cZ, aL, c0 int32
	var Z, c1, c2, aM, c3, c4, c5, bD, c6, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, c7, c8, c9, da, db, dc, g, dd, de, df int32
	var dg, x, dh, aj, di, ak, bE int64
	d = 0
	bF = m.G1
	if bF == 2 {
		goto f
	}
	f = l0
	aN = d
	aO = d
	aP = d
	aQ = d
	al = d
	aR = d
	y = d
	z = d
g:
	bT = m.G1
	if bT == 2 {
		goto h
	}
	p = d
i:
	b0 = m.G1
	if b0 == 0 {
		goto j
	}
	l = aN
	A = aO
	h = aP
	c = aQ
	k = aR
k:
	b3 = m.G1
	if b3 == 0 {
		goto l
	}
	at = f
	au = l
	av = A
	aw = h
	ax = al
	ay = k
	az = y
	E = z
m:
	b9 = m.G1
	ba = 0
	if base.B2i32(b9 == ba)|base.B2i32(p == ba) != 0 {
		goto n
	}
	aA = at
o:
	cc = m.G1
	if cc == 0 {
		goto p
	}
	F = aA
	G = au
	H = av
	I = aw
	J = ax
	K = ay
	L = az
	N = E
c:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	bd = F
	O = G
	aB = H
	be = I
	bf = J
	aC = K
	aD = L
	bg = N
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	bi = bf
t:
	i = bd
	aE = O
	P = aB
	r = be
	bj = bi
	Q = aC
	R = aD
	S = bg
u:
	cf = m.G1
	if cf == 0 {
		goto v
	}
	T = aE
	s = bj
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
	aK = T
y:
	cV = m.G1
	cW = m.G1
	if cW != 0 {
		goto z
	}
	Y = base.B2i32(aK == 0)
A:
	if Y != 0 {
		goto B
	}
	bC = 1
C:
	if bC != 0 {
		goto D
	}
	Z = i
E:
	c1 = m.G1
	if c1 == 0 {
		goto F
	}
	aM = Y
G:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(p == 3) != 0 {
		goto H
	}
	bD = Z
I:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 36
	bJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bK
	aN = bS
	aO = bL
	aP = bM
	aQ = bN
	al = bO
	aR = bP
	y = bQ
	z = bR
	goto g
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = ai
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ah
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 36
	m.StepsLeft = b
	return 0
h:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	p = bZ
	goto i
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+32)))
	b2 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	l = b2
	A = base.B2i32(aT == 0)
	h = b1
	c = aS
	k = aT
	goto k
l:
	if A != 0 {
		F = f
		G = l
		H = A
		I = h
		J = al
		K = k
		L = y
		N = z
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+40)))
	b4 = base.B2i32(n == 0)
	if n == 0 {
		F = f
		G = l
		H = n
		I = h
		J = b4
		K = k
		L = y
		N = z
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	B = *(*int32)(unsafe.Add(a, uint32(c+36)))
	C = B + n
	D = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if uint32(b5) < uint32(C+D) {
		bd = f
		O = l
		aB = n
		be = h
		bf = C
		aC = k
		aD = B
		bg = D
		goto r
	}
	if 2 <= h {
		goto K
	}
	as = n
	a4 = h
	a5 = C
	a6 = k
	a7 = B
L:
	a8 = c + 40
	a9 = as + D
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	at = a8
	au = a9
	av = as
	aw = a4
	ax = a5
	ay = a6
	az = a7
	E = D
	goto m
K:
	q = l + 12
	aU = h - 1
	am = C
	aV = k
	an = B
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if ao != 0 {
		goto N
	}
	ap = aV
	aq = an
	a2 = 0
O:
	a3 = a2 + am
	ar = aU - 1
	if ar != 0 {
		q = q + 8
		aU = ar
		am = a3
		aV = ap
		an = aq
		goto M
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	as = b8
	a4 = ar
	a5 = a3
	a6 = ap
	a7 = aq
	goto L
N:
	aW = 0
	aX = base.B2i32(ao == aW)
	if aX == aW {
		goto P
	}
	a0 = aX
	a1 = an
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	ap = a0
	aq = a1
	a2 = b7
	goto O
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aY = b6 + am
	aZ = *(*int32)(unsafe.Add(a, uint32(q-4)))
	base.MemoryCopy(m, aY, aZ, ao)
	a0 = aY
	a1 = aZ
	goto Q
n:
	m.StepsLeft = b - 1
	ca = Fn5017(m, c)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aa = at
		ab = au
		ac = av
		ad = aw
		ae = ax
		af = ay
		ag = az
		ah = E
		ai = 0
		goto a
	}
	aA = ca
	goto o
p:
	if aA < 0 {
		goto R
	}
	bb = E
S:
	m.StepsLeft = b
	return bb
R:
	bb = -1
	goto S
q:
	bc = I - 1
	if bc == 0 {
		m.StepsLeft = b
		return 0
	}
	i = F
	aE = G + 8
	P = H
	r = bc
	bj = J
	Q = K
	R = L
	S = N
	goto u
s:
	bh = O + 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = aB
	*(*int32)(unsafe.Add(a, uint32(O))) = aC + aD
	bi = bh
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = r
	*(*int32)(unsafe.Add(a, uint32(i+4))) = aE
	bk = c + 124
	cg = *(*int32)(unsafe.Add(a, uint32(bk)))
	T = cg
	s = bk
	goto w
x:
	t = 0
	ci = m.G1
	if ci == 2 {
		goto T
	}
	j = T
	v = t
	bl = t
	bm = t
	x = 0
U:
	cr = m.G1
	if cr == 2 {
		goto V
	}
	aF = t
W:
	cy = m.G1
	if cy == 0 {
		goto X
	}
	aH = t
	o = bl
	aI = bm
Y:
	cA = m.G1
	if cA == 0 {
		goto Z
	}
	bq = aH
	U = v
	V = o
	aj = x
aa:
	cC = m.G1
	if cC == 0 {
		goto ab
	}
ac:
	cD = m.G1
	bs = 0
	if base.B2i32(cD == bs)|base.B2i32(aF == bs) != 0 {
		goto ad
	}
ae:
	cF = m.G1
	if cF == 0 {
		goto af
	}
ag:
	cG = m.G1
	if cG == 0 {
		goto ah
	}
	W = U
	X = V
	ak = aj
b:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(aF == 1) != 0 {
		goto ai
	}
aj:
	cK = m.G1
	if cK == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = 1
	cU = m.G1
	if cU == bB {
		aa = i
		ab = T
		ac = P
		ad = r
		ae = s
		af = Q
		ag = R
		ah = S
		ai = bB
		goto a
	}
	aK = bA
	goto y
T:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 24
	cm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dg = *(*int64)(unsafe.Add(a, uint32(u)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+20))
	j = cn
	v = cq
	bl = co
	bm = cp
	x = dg
	goto U
e:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = bz
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bx
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 24
	bA = 0
	goto d
V:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aF = cx
	goto W
X:
	cz = m.G0
	aG = cz - 16
	m.G0 = aG
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bn
	aH = bn
	o = base.B2i32(j == 0)
	aI = aG
	goto Y
Z:
	if o != 0 {
		W = v
		X = o
		ak = x
		goto b
	}
	if j&3 != 0 {
		W = v
		X = o
		ak = x
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if cB&31 != 12 {
		W = v
		X = o
		ak = x
		goto b
	}
	dh = *(*int64)(unsafe.Add(a, uint32(aH+32)))
	bo = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bp = bo & -2
	bq = bp
	U = bo
	V = bp
	aj = dh
	goto aa
ab:
	aJ = bq
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 18084512 {
		goto ag
	}
	br = *(*int32)(unsafe.Add(a, uint32(aJ+52)))
	if br != 0 {
		aJ = br
		goto al
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4019(m, V, 18084512)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		bx = U
		by = V
		bE = aj
		bz = 0
		goto e
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bt = j + 20
	if U&1 != 0 {
		goto am
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = cH
an:
	di = *(*int64)(unsafe.Add(a, uint32(bu)))
	m.G0 = aI + 16
	if aj == di {
		goto ao
	}
	bv = 0
ap:
	bA = bv
	goto d
am:
	bu = bt
	goto an
ao:
	bv = 6
	goto ap
ai:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16782526)
	a = m.M
	b = m.StepsLeft
	bw = 1
	cJ = m.G1
	if cJ == bw {
		bx = W
		by = X
		bE = ak
		bz = bw
		goto e
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Y = aK
	goto A
B:
	bC = cV
	goto C
D:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(p == 2) != 0 {
		goto aq
	}
	aL = i
ar:
	c0 = m.G1
	if c0 == 0 {
		goto as
	}
	Z = aL
	goto E
aq:
	m.StepsLeft = b - 1
	cY = Fn5293(m, i)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aa = i
		ab = Y
		ac = P
		ad = r
		ae = s
		af = Q
		ag = R
		ah = S
		ai = 2
		goto a
	}
	aL = cY
	goto ar
as:
	m.StepsLeft = b
	return aL
F:
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	aM = c2
	goto G
H:
	m.StepsLeft = b - 1
	c4 = Fn8033(m, aM, 3024, Z)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		aa = Z
		ab = aM
		ac = P
		ad = r
		ae = s
		af = Q
		ag = R
		ah = S
		ai = 3
		goto a
	}
	bD = c4
	goto I
J:
	m.StepsLeft = b
	return bD
}
func Fn5324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bB, bC, bD, bE, bF, e, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, Z, n, o, aq, ar, as, at, au, av, aw, ax, bR, bS, bT int32
	var bU, bV, bW, bX, aa, bY, ay, bZ, p, az, aA, d, aB, aC, aD, q int32
	var j, f, r, b0, b1, ab, C, b2, c, t, s, b3, b4, aE, aF, ac int32
	var D, v, b5, w, aG, ad, ae, af, b6, aH, b7, b8, aI, ag, b9, aJ int32
	var aK, ca, ah, aL, aM, aN, aO, cb, aP, cc, aQ, aR, cd, aS, aT, aU int32
	var aV, aW, i, ai, aX, aY, k, aZ, ce, a0, l, E, cf, a1, a2, u int32
	var a3, aj, ak, a4, al, F, am, a5, cg, G, an, H, a6, a7, ao, I int32
	var a8, ch, x, ap, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, ci, bm, bn, J, K, L, y, N, O, z, A, cj, P, Q, R int32
	var B, S, T, U, V, W, X, Y, ck, bo, cl, cm, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, cn, co, cp, cq, cr, cs, g, ct int32
	var cu, cv int32
	h = 0
	bB = m.G1
	if bB == 2 {
		goto d
	}
	Z = l0
	n = l1
	o = l2
	aq = h
	ar = h
	as = h
	at = h
	au = h
	av = h
	aw = h
	ax = h
e:
	bR = m.G1
	if bR == 2 {
		goto f
	}
	aa = h
g:
	bY = m.G1
	if bY == 0 {
		goto h
	}
	p = ar
	az = av
	aA = aw
i:
	d = Z
	aB = aq
	aC = as
	aD = at
	q = au
	j = az
	f = aA
	r = ax
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = m.G1
	if b0 == 0 {
		goto k
	}
	c = aB
	t = aC
	s = aD
l:
	b3 = m.G1
	if b3 == 0 {
		goto m
	}
	ac = t
	D = s
	v = q
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	ae = ac
	af = r
p:
	b6 = m.G1
	aH = 0
	if base.B2i32(b6 == aH)|base.B2i32(aa == aH) != 0 {
		goto q
	}
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	aI = ae
	ag = af
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
	}
	aL = aI
	aM = D
	aN = v
	aO = ag
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	aT = c
	aU = aL
	aV = aM
	aW = j
x:
	i = aT
	ai = aU
	aX = aV
	aY = aN
	k = aW
	aZ = aO
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	aj = d
	ak = ai
	a4 = aX
	al = aY
	F = f
	am = aZ
A:
	if k != 0 {
		goto B
	}
	a5 = 0
C:
	cg = m.G1
	if cg == 0 {
		be = aj
		bf = i
		bg = ak
		bh = al
		bi = k
		bj = F
		bk = am
		bl = a5
		goto D
	}
	G = aj
	an = i
	H = ak
	a6 = a4
	a7 = al
	ao = k
	I = F
	a8 = am
E:
	ch = m.G1
	if ch != 0 {
		goto F
	}
	x = 0
	if H != 0 {
		J = G
		K = an
		L = H
		y = x
		N = ao
		O = I
		z = x
		A = x
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if ap != 0 {
		goto G
	}
	a9 = 0
H:
	ba = ap
	bb = x
	bc = x
	bd = a9
I:
	be = ba
	bf = an
	bg = H
	bh = bb
	bi = ao
	bj = I
	bk = bc
	bl = bd
D:
	ci = m.G1
	if ci != 0 {
		goto J
	}
	bm = 1
	bn = p
K:
	J = be
	K = bf
	L = bg
	y = bl
	N = bi
	O = bj
	z = bm
	A = bn
a:
	cj = m.G1
	if cj == 0 {
		goto L
	}
	P = J
	Q = n
	R = o
	B = K
	S = p
	T = L
	U = y
	V = A
	W = N
	X = O
	Y = z
b:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(aa == 1) != 0 {
		goto M
	}
N:
	cm = m.G1
	if cm == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 44
	bF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	Z = bG
	n = bH
	o = bI
	aq = bJ
	ar = bQ
	as = bK
	at = bL
	au = bM
	av = bN
	aw = bO
	ax = bP
	goto e
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = bA
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bw
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bx
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bz
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bt
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 44
	m.StepsLeft = b
	return 0
f:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aa = bX
	goto g
h:
	ay = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	p = bZ
	az = ay
	aA = ay
	goto i
k:
	b1 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ab = b1 & 512
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	b2 = base.B2i32(C == 2)
	if C == 2 {
		G = d
		an = C
		H = ab
		a6 = b2
		a7 = q
		ao = j
		I = f
		a8 = r
		goto E
	}
	c = C
	t = ab
	s = base.B2i32(ab == 0)
	goto l
m:
	if s != 0 {
		aL = t
		aM = s
		aN = q
		aO = r
		goto v
	}
	if c == 0 {
		P = d
		Q = n
		R = o
		B = c
		S = p
		T = t
		U = s
		V = q
		W = j
		X = f
		Y = r
		goto b
	}
	if c&3 != 0 {
		P = d
		Q = n
		R = o
		B = c
		S = p
		T = t
		U = s
		V = q
		W = j
		X = f
		Y = r
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4&31 != 12 {
		P = d
		Q = n
		R = o
		B = c
		S = p
		T = t
		U = s
		V = q
		W = j
		X = f
		Y = r
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aF = aE & -2
	ac = aF
	D = aF
	v = aE
	goto n
o:
	w = ac
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = base.B2i32(w == 17969552)
	if w == 17969552 {
		aI = w
		ag = aG
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if ad != 0 {
		w = ad
		goto P
	}
	ae = ad
	af = aG
	goto p
q:
	m.StepsLeft = b - 1
	Fn4019(m, D, 17969552)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		bp = d
		bq = n
		br = o
		bs = c
		bt = p
		bu = ae
		bv = D
		bw = v
		bx = j
		by = f
		bz = af
		bA = 0
		goto c
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aJ = c + 20
	aK = v & 1
	if aK == 0 {
		goto Q
	}
	ah = aJ
R:
	i = ah
	ai = ah + 4
	aX = aK
	aY = v
	k = j
	aZ = ag
	goto y
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ah = ca
	goto R
w:
	aP = c + 16
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aQ = 0
	aR = base.B2i32(cc&32 == aQ)
	if aR == aQ {
		goto S
	}
	aS = aP
T:
	aT = 0
	aU = c + 12
	aV = aR
	aW = aS
	goto x
S:
	cd = *(*int32)(unsafe.Add(a, uint32(aP)))
	aS = cd
	goto T
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(a0) < uint32(l) {
		goto U
	}
	E = 0
	cf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(cf) <= uint32(a0-l) {
		goto V
	}
	a1 = E
W:
	a2 = 0
	J = d
	K = i
	L = l
	y = a1
	N = k
	O = f
	z = a2
	A = a2
	goto a
V:
	u = 0
	if uint32(f^-1) < uint32(l) {
		J = d
		K = i
		L = l
		y = E
		N = k
		O = f
		z = u
		A = u
		goto a
	}
	a3 = l + f
	if i != 0 {
		d = i
		aB = i
		aC = l
		aD = E
		q = u
		j = k
		f = a3
		r = u
		goto j
	}
	aj = i
	ak = l
	a4 = E
	al = u
	F = a3
	am = u
	goto A
U:
	a1 = 0
	goto W
B:
	a5 = k + F
	goto C
F:
	ba = G
	bb = a7
	bc = a8
	bd = a6
	goto I
G:
	a9 = I + ap
	goto H
J:
	bm = bk
	bn = bh
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	m.StepsLeft = b
	return z
M:
	m.StepsLeft = b - 1
	Fn4020(m, B, 16829911)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cl = m.G1
	if cl == bo {
		bp = P
		bq = Q
		br = R
		bs = B
		bt = S
		bu = T
		bv = U
		bw = V
		bx = W
		by = X
		bz = Y
		bA = bo
		goto c
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aR, aS, aT, aU, aV, h, aW, aX, aY, aZ, a0, a1, a2, a3, r int32
	var c, i, x, y, v, ag, ah, a4, a5, a6, a7, a8, a9, ba, e, bb int32
	var ai, K, w, bc, bd, f, be, aj, bf, bg, bh, bi, bj, bk, bl, s int32
	var bm, bn, bo, bp, bq, br, bs, ak, bt, al, bu, L, bv, am, an, bw int32
	var bx, by, bz, bA, bB, bC, ao, bD, bE, bF, bG, bH, N, bI, d, bJ int32
	var ap, bK, bL, bM, bN, bO, bP, bQ, bR, bS, z, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, aq, ar, b1, b2, as, b3, b4, b5, b6, b7, b8, at, b9 int32
	var ca, cb, cc, cd, au, av, ce, aw, A, cf, t, cg, ax, ch, O, g int32
	var ci, cj, ck, cl, cm, cn, co, cp, u, cq, cr, cs, ct, cu, cv, cw int32
	var ay, cx, az, cy, P, cz, aA, aB, cA, cB, cC, cD, cE, cF, cG, aC int32
	var cH, cI, cJ, cK, cL, Q, cM, B, cN, aD, aE, R, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, C, cW, cX, cY, cZ, c0, c1, c2, c3, aF, aG, c4 int32
	var c5, aH, c6, c7, c8, c9, da, db, aI, dc, dd, de, df, dg, aJ, dh int32
	var S, di, T, D, dj, E, U, F, V, dk, G, dl, dm, dn, W, do int32
	var dp, aK, X, Y, Z, aa, dq, dr, H, ds, dt, du, aL, ab, ac, ad int32
	var ae, dv, dw, I, dx, dy, dz, aM, aN, aO, aP, aQ, dA, dB, af, dC int32
	var dD, dE, j, k, l, n, o, p, dF, dG, dH, dI, dJ, dK, q, dL int32
	var dM, dN int32
	J = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	r = l0
	c = l1
	i = l2
	x = l3
	y = l4
	v = l5
	ag = J
	ah = J
i:
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	e = J
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	K = ag
	w = ah
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	f = K
o:
	be = m.G1
	aj = 0
	if base.B2i32(be == aj)|base.B2i32(e == aj) != 0 {
		goto p
	}
	d = w
q:
	bJ = m.G1
	if bJ != 0 {
		goto r
	}
	if d != 0 {
		aK = r
		X = c
		Y = i
		Z = f
		aa = d
		goto s
	}
	ap = base.B2i32(f&1 == 0)
t:
	bK = m.G1
	if ap|bK != 0 {
		goto u
	}
	A = f >> 1
v:
	cf = m.G1
	if cf == 0 {
		goto w
	}
	t = i
x:
	cg = m.G1
	if cg == 0 {
		goto y
	}
	O = r
	g = A
z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	B = O
B:
	cN = m.G1
	if cN == 0 {
		goto C
	}
	R = B
D:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	S = R
F:
	di = m.G1
	if di == 0 {
		goto G
	}
	T = S
	D = g
H:
	dj = m.G1
	if base.B2i32(dj == 0)&base.B2i32(uint32(c) < uint32(D)) != 0 {
		aM = T
		aN = c
		aO = t
		aP = D
		aQ = d
		goto I
	}
	E = T
	U = t
	F = D
	V = d
J:
	dk = m.G1
	if dk != 0 {
		goto K
	}
	G = c - F
L:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	W = E
N:
	do = m.G1
	if do == 0 {
		goto O
	}
	aK = W
	X = G
	Y = U
	Z = F
	aa = V
s:
	dq = m.G1
	if dq == 0 {
		goto P
	}
	H = aK
Q:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	du = m.G1
	if du == 0 {
		goto T
	}
	aL = H
	ab = X
	ac = Y
	ad = Z
	ae = aa
U:
	dv = m.G1
	if dv == 0 {
		goto V
	}
	I = aL
W:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	dz = m.G1
	if dz == 0 {
		goto Z
	}
	aM = I
	aN = ab
	aO = ac
	aP = ad
	aQ = ae
I:
	dA = m.G1
	if dA == 0 {
		goto aa
	}
	af = aM
ab:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
ad:
	dE = m.G1
	if dE == 0 {
		goto ae
	}
	m.StepsLeft = b
	return
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 32
	aV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = aW
	c = a3
	i = aX
	x = aY
	y = aZ
	v = a0
	ag = a1
	ah = a2
	goto i
a:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = p
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = o
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 32
	m.StepsLeft = b
	return
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	e = ba
	goto k
l:
	ai = 0
	K = ai
	w = base.B2i32(ai < i)
	goto m
n:
	if w != 0 {
		bd = *(*int32)(unsafe.Add(a, uint32(x)))
		f = bd
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	E = r
	U = i
	F = K
	V = w
	goto J
p:
	bf = m.G1
	if bf == 2 {
		goto af
	}
	s = f
ag:
	bm = m.G1
	if bm == 2 {
		goto ah
	}
	ak = 0
ai:
	bt = m.G1
	if bt == 0 {
		goto aj
	}
	L = s
ak:
	bv = m.G1
	am = 0
	if base.B2i32(bv == am)|base.B2i32(ak == am) != 0 {
		goto al
	}
am:
	bx = m.G1
	if bx == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bI = m.G1
	if bI == 1 {
		j = r
		k = c
		l = i
		n = f
		o = w
		p = 0
		goto a
	}
	d = N
	goto q
af:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	s = bl
	goto ag
ao:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = an
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + ao
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = L
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + ao
	N = 0
	goto b
ah:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ak = bs
	goto ai
aj:
	if s&1 != 0 {
		goto ap
	}
	if s == 0 {
		goto c
	}
	if s&2 != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al&31 != 10 {
		goto c
	}
	N = base.B2i32(al&8192 == 0)
	goto b
ap:
	N = int32(uint32(s) >> 31)
	goto b
c:
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	L = bu
	goto ak
al:
	an = 0
	m.StepsLeft = b - 1
	Fn3993(m, L, 16829718, an)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto ao
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ap = d
	goto t
u:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 1) != 0 {
		goto aq
	}
	aw = f
ar:
	A = aw
	goto v
aq:
	bM = m.G1
	if bM == 2 {
		goto as
	}
	z = f
at:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto au
	}
	aq = 0
av:
	if base.B2i32(bT == 0)|base.B2i32(aq == 0) != 0 {
		goto aw
	}
	as = z
ax:
	b3 = m.G1
	if b3 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = 1
	ce = m.G1
	if ce == av {
		j = r
		k = c
		l = i
		n = f
		o = d
		p = av
		goto a
	}
	aw = au
	goto ar
as:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	z = bS
	goto at
az:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ar
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + at
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = z
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + at
	au = 0
	goto f
au:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aq = b0
	goto av
aw:
	ar = 0
	m.StepsLeft = b - 1
	b1 = Fn5926(m, z, ar)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto az
	}
	as = b1
	goto ax
ay:
	au = as
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	t = base.B2i32(i == 1)
	goto x
y:
	if t != 0 {
		T = r
		D = A
		goto H
	}
	ax = x + 4
	ch = *(*int32)(unsafe.Add(a, uint32(ax)))
	O = ax
	g = ch
	goto z
A:
	cj = m.G1
	if cj == 2 {
		goto aA
	}
	u = g
aB:
	cq = m.G1
	if cq == 2 {
		goto aC
	}
	ay = 0
aD:
	cx = m.G1
	if cx == 0 {
		goto aE
	}
	P = u
aF:
	cz = m.G1
	aA = 0
	if base.B2i32(cz == aA)|base.B2i32(ay == aA) != 0 {
		goto aG
	}
aH:
	cB = m.G1
	if cB == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cM = m.G1
	if cM == 1 {
		j = O
		k = c
		l = t
		n = g
		o = d
		p = 2
		goto a
	}
	B = Q
	goto B
aA:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	u = cp
	goto aB
aJ:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aB
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aC
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = P
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aC
	Q = 0
	goto d
aC:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ay = cw
	goto aD
aE:
	if u&1 != 0 {
		goto aK
	}
	if u == 0 {
		goto e
	}
	if u&2 != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if az&31 != 10 {
		goto e
	}
	Q = base.B2i32(az&8192 == 0)
	goto d
aK:
	Q = int32(uint32(u) >> 31)
	goto d
e:
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	P = cy
	goto aF
aG:
	aB = 0
	m.StepsLeft = b - 1
	Fn3993(m, P, 16829718, aB)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aJ
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if B != 0 {
		aL = B
		ab = c
		ac = t
		ad = g
		ae = d
		goto U
	}
	aD = 0
	aE = base.B2i32(g&1 == aD)
	if aE != aD {
		R = aE
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = g >> 1
	m.StepsLeft = b
	return
E:
	cP = m.G1
	if cP == 2 {
		goto aL
	}
	C = g
aM:
	cW = m.G1
	cX = m.G1
	if cX == 2 {
		goto aN
	}
	aF = 0
aO:
	if base.B2i32(cW == 0)|base.B2i32(aF == 0) != 0 {
		goto aP
	}
	aH = C
aQ:
	c6 = m.G1
	if c6 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dh = m.G1
	if dh == 1 {
		j = R
		k = c
		l = t
		n = g
		o = d
		p = 3
		goto a
	}
	S = aJ
	goto F
aL:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	C = cV
	goto aM
aS:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aG
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + aI
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = C
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + aI
	aJ = 0
	goto g
aN:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aF = c3
	goto aO
aP:
	aG = 0
	m.StepsLeft = b - 1
	c4 = Fn5926(m, C, aG)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aS
	}
	aH = c4
	goto aQ
aR:
	aJ = aH
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(v))) = S
	m.StepsLeft = b
	return
K:
	G = c
	goto L
M:
	m.StepsLeft = b - 1
	dm = Fn5397(m, E)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		j = E
		k = G
		l = U
		n = F
		o = V
		p = 4
		goto a
	}
	W = dm
	goto N
O:
	dp = base.I32_div_u_s(G, W)
	*(*int32)(unsafe.Add(a, uint32(v))) = dp
	m.StepsLeft = b
	return
P:
	dr = *(*int32)(unsafe.Add(a, _consts[47]))
	H = dr
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16985885, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = H
		k = X
		l = Y
		n = Z
		o = aa
		p = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	dw = *(*int32)(unsafe.Add(a, _consts[47]))
	I = dw
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, I, 16985860, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		j = I
		k = ab
		l = ac
		n = ad
		o = ae
		p = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dB = *(*int32)(unsafe.Add(a, _consts[47]))
	af = dB
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, af, 16985653, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		j = af
		k = aN
		l = aO
		n = aP
		o = aQ
		p = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aB, aC, aD, aE, aF, p, aG, aH, aI, aJ, aK, d, u, U, V int32
	var D, aL, aM, aN, aO, aP, aQ, aR, f, aS, W, X, v, g, Y, aT int32
	var E, Z, F, aa, ab, e, q, ac, ad, ae, G, w, af, ag, ah, ai int32
	var aj, H, ak, al, aU, am, an, ao, ap, I, J, x, r, h, aV, aq int32
	var aW, aX, y, aY, ar, aZ, as, a0, c, a1, K, a2, at, s, z, a3 int32
	var au, a4, a5, a6, A, a7, a8, a9, ba, bb, bc, bd, be, B, bf, bg int32
	var bh, bi, bj, bk, bl, bm, av, bn, bo, bp, bq, br, bs, bt, aw, bu int32
	var bv, bw, bx, by, ax, bz, ay, az, bA, aA, L, N, O, bB, bC, C int32
	var bD, bE, bF, P, Q, R, S, bG, bH, T, bI, bJ, bK, i, j, k int32
	var l, n, bL, bM, bN, bO, bP, bQ, t, bR, bS, bT int32
	o = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	d = l0
	u = l1
	U = o
	V = o
	D = o
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	f = o
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	v = U
	g = V
	Y = o
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	x = v
	r = g
	h = D
m:
	aV = m.G1
	aq = 0
	if base.B2i32(aV == aq)|base.B2i32(f == aq) != 0 {
		goto n
	}
	y = d
o:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	c = x
q:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	s = y
	z = r
s:
	a3 = m.G1
	if s != 0 {
		goto t
	}
	au = 1
u:
	if au != 0 {
		goto v
	}
	az = s
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	aA = az
	L = c
	N = z
	O = h
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	C = aA
A:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 4) != 0 {
		goto B
	}
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	P = C
	Q = L
	R = N
	S = O
b:
	bG = m.G1
	if bG == 0 {
		goto E
	}
	T = P
F:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 5) != 0 {
		goto G
	}
H:
	bK = m.G1
	if bK == 0 {
		goto I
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
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = aG
	u = aK
	U = aH
	V = aI
	D = aJ
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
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
	f = aR
	goto i
j:
	W = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	v = W
	g = X
	Y = base.B2i32(uint32(X) <= uint32(l2))
	goto k
l:
	if Y != 0 {
		aA = d
		L = v
		N = g
		O = D
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = E + l2
	F = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aa = 1
	ab = l2 + aa
	e = int32(*(*uint8)(unsafe.Add(a, uint32(E+ab))))
	if e&aa == 0 {
		goto J
	}
	if uint32(g) < uint32(l2+2) {
		P = d
		Q = e
		R = g
		S = F
		goto b
	}
	I = e
	J = int32(uint32(e) >> 1)
c:
	x = I
	r = J
	h = F
	goto m
K:
	ac = q - 1
	ad = 3
	ae = ac & ad
	if uint32(q-2) < uint32(ad) {
		goto L
	}
	G = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = G + 4
	if w != ac&-4 {
		G = w
		goto M
	}
	af = *(*int32)(unsafe.Add(a, uint32(w+Z-2)))
	ag = 16711935
	ah = base.I32_rotr(af&ag, int32(8)) | base.I32_rotr(af, int32(24))&ag
	if ae == 0 {
		I = w
		J = ah
		goto c
	}
	ai = ah
	aj = G + 5
N:
	H = E + (aj + l2) + 1
	ak = ai
	al = ae
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	am = aU | ak<<8
	an = 1
	ao = H + an
	ap = al - an
	if ap != 0 {
		H = ao
		ak = am
		al = ap
		goto O
	}
	I = ao
	J = am
	goto c
J:
	if e != 0 {
		goto P
	}
	q = 9
Q:
	if uint32(ab+q) <= uint32(g) {
		goto K
	}
	P = d
	Q = e
	R = g
	S = F
	goto b
P:
	q = base.I32_ctz(e) + 1
	goto Q
L:
	ai = int32(uint32(e) >> (uint(q) % 32))
	aj = 1
	goto N
n:
	m.StepsLeft = b - 1
	aW = Fn5435(m, d, r)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		i = d
		j = x
		k = r
		l = h
		n = 0
		goto a
	}
	y = aW
	goto o
p:
	ar = 0
	m.StepsLeft = b - 1
	aZ = Fn6974(m, y, h, ar, ar)
	a = m.M
	b = m.StepsLeft
	as = 1
	a0 = m.G1
	if a0 == as {
		i = y
		j = x
		k = r
		l = h
		n = as
		goto a
	}
	c = aZ
	goto q
r:
	K = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if K < 0 {
		goto R
	}
	at = K
S:
	s = base.B2i32(at&64 == 0)
	z = K
	goto s
R:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
d:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	at = a2
	goto S
t:
	au = a3
	goto u
v:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(f == 2) != 0 {
		goto T
	}
	A = s
U:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	ay = A
W:
	az = ay
	goto w
T:
	m.StepsLeft = b - 1
	a5 = Fn6077(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		i = s
		j = c
		k = z
		l = h
		n = 2
		goto a
	}
	A = a5
	goto U
V:
	a8 = m.G1
	if a8 == 2 {
		goto X
	}
	B = A
Y:
	bf = m.G1
	bg = m.G1
	if bg == 2 {
		goto Z
	}
	av = 0
aa:
	if base.B2i32(bf == 0)|base.B2i32(av == 0) != 0 {
		goto ab
	}
ac:
	bo = m.G1
	if bo == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bz = m.G1
	if bz == 1 {
		i = A
		j = c
		k = z
		l = h
		n = 3
		goto a
	}
	ay = ax
	goto W
X:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	B = be
	goto Y
ae:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + aw
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = B
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + aw
	ax = 0
	goto e
Z:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	av = bm
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn6630(m, B)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto ae
	}
	goto ac
ad:
	ax = B
	goto e
x:
	m.StepsLeft = b
	return c
z:
	bC = *(*int32)(unsafe.Add(a, _consts[77]))
	C = bC
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, C, 16885886, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		i = C
		j = L
		k = N
		l = O
		n = 4
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bH = *(*int32)(unsafe.Add(a, _consts[77]))
	T = bH
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16889301, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		i = T
		j = Q
		k = R
		l = S
		n = 5
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5854(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, bP, bQ, bR, bS, bT, y, bU, bV, bW, bX, aM, c, aN, at, bY int32
	var bZ, b0, b1, b2, b3, b4, e, b5, b6, aO, R, z, b7, aP, aQ, aR int32
	var au, b8, aS, aT, aU, b9, ca, A, cb, aV, B, aW, cc, aX, cd, aY int32
	var ce, cf, cg, ch, ci, aZ, cj, ck, S, a0, cl, cm, cn, co, cp, cq int32
	var cr, a1, cs, ct, T, cu, a2, av, cv, cw, p, cx, a3, cy, a4, cz int32
	var cA, cB, cC, cD, cE, a5, cF, cG, cH, a6, a7, cI, a8, U, cJ, aw int32
	var cK, cL, cM, cN, cO, V, cP, cQ, cR, cS, ax, W, a9, C, cT, cU int32
	var cV, cW, cX, cY, cZ, q, c0, ba, c1, X, bb, o, f, bc, c2, Y int32
	var c3, bd, be, bf, Z, c4, bg, bh, c5, c6, aa, c7, c8, bi, c9, ay int32
	var da, r, D, db, dc, dd, E, de, bj, bk, ab, F, bl, df, az, bm int32
	var bn, ac, ad, ae, dg, dh, di, af, dj, dk, dl, bo, dm, G, H, I int32
	var J, K, dn, do, dp, dq, dr, ds, ag, dt, du, dv, aA, dw, L, dx int32
	var dy, dz, dA, dB, ah, dC, s, dD, dE, dF, bp, bq, t, h, dG, dH int32
	var dI, br, aB, ai, bs, N, O, dJ, aj, dK, dL, dM, dN, dO, ak, dP int32
	var dQ, dR, bt, bu, bv, dS, dT, dU, dV, dW, dX, dY, aC, dZ, d0, aD int32
	var bw, d1, al, am, aE, d2, bx, d3, d4, n, d5, aF, d6, d7, d8, by int32
	var d9, ea, bz, bA, bB, eb, ec, ed, ee, ef, eg, an, eh, ei, ej, bC int32
	var ek, aG, el, bD, bE, em, en, aH, eo, ep, eq, i, j, k, er, es int32
	var et, eu, ev, ew, P, ex, ey, ez int32
	var eA, g, eB, ao, eC, ap, eD, u, eE, d, aI, aq, bF, bG, bH, v float64
	var bI, bJ, aJ, bK, aK, w, bL, ar, bM, x, eF, aL, bN, l float64
	var Q, bO int64
	as = 0
	bP = m.G1
	if bP == 2 {
		goto o
	}
	aM = l0
	c = l1
	aN = as
	at = as
	g = float64(0)
p:
	bY = m.G1
	if bY == 2 {
		goto q
	}
	e = as
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	R = aM
	z = aN
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
	au = R
v:
	b8 = m.G1
	aS = 0
	if base.B2i32(b8 == aS)|base.B2i32(e == aS) != 0 {
		goto w
	}
	A = au
x:
	cb = m.G1
	if cb != 0 {
		goto y
	}
	if uint32(A) < 1024 {
		t = A
		h = c
		u = g
		goto c
	}
	aV = A - 53
	B = aV
	aW = base.B2i32(1073741823 < uint32(aV))
z:
	cc = m.G1
	if aW|cc == 0 {
		goto A
	}
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	a8 = B
C:
	U = a8
D:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	L = U
F:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	ao = g
H:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	ah = L
J:
	dC = m.G1
	if dC != 0 {
		goto K
	}
	s = z + 12
L:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	ap = ao
N:
	dF = m.G1
	if dF == 0 {
		goto O
	}
	t = ah
	h = s
	u = ap
c:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
	d = u
Q:
	dI = m.G1
	if dI != 0 {
		goto R
	}
	br = base.F64_lt(d, float64(-1))
	if br != 0 {
		bD = br
		bE = h
		bN = d
		goto S
	}
	aB = base.F64_ne(d, float64(-1))
	if aB == 0 {
		N = aB
		O = h
		x = math.Float64frombits(uint64(0xfff0000000000000))
		goto e
	}
	aI = float64(0)
	Q = base.I64_reinterpret_f64(d)
	if Q <= 4601133429810003967 {
		goto T
	}
	if uint64(Q) <= 9218868437227405311 {
		goto i
	}
	ar = d
f:
	bs = aB
	bM = ar
U:
	N = bs
	O = h
	x = bM
e:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
	aG = O
W:
	el = m.G1
	if el == 0 {
		goto X
	}
	bD = N
	bE = aG
	bN = x
S:
	em = m.G1
	if em == 0 {
		goto Y
	}
	aH = bD
Z:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 8) != 0 {
		goto aa
	}
ab:
	eq = m.G1
	if eq == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 24
	bT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	eA = *(*float64)(unsafe.Add(a, uint32(y)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aM = bU
	c = bX
	aN = bV
	at = bW
	g = eA
	goto p
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = k
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = j
	*(*float64)(unsafe.Add(a, uint32(P)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = at
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 24
	m.StepsLeft = b
	return 0
q:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	e = b4
	goto r
s:
	b6 = m.G0
	aO = b6 - 16
	m.G0 = aO
	R = base.B2i32(c == 0)
	z = aO
	goto t
u:
	if R != 0 {
		t = R
		h = c
		u = g
		goto c
	}
	aP = c & 3
	if aP != 0 {
		t = aP
		h = c
		u = g
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = base.B2i32(aQ&8223 != 8202)
	if aQ&8223 != 8202 {
		t = aR
		h = c
		u = g
		goto c
	}
	au = aR
	goto v
w:
	aT = 1
	aU = 0
	m.StepsLeft = b - 1
	b9 = Fn3278(m, c, aT, aU)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == aT {
		i = au
		j = c
		l = g
		k = aU
		goto a
	}
	A = b9
	goto x
y:
	B = A
	aW = at
	goto z
A:
	aX = 1
	U = B<<(uint(aX)%32) | aX
	goto D
B:
	aY = 0
	ce = m.G1
	if ce == 2 {
		goto ad
	}
	S = B
	a0 = aY
ae:
	cl = m.G1
	if cl == 2 {
		goto af
	}
	a1 = aY
ag:
	cs = m.G1
	if cs == 0 {
		goto ah
	}
	T = a0
ai:
	cu = m.G1
	a2 = 0
	if base.B2i32(cu == a2)|base.B2i32(a1 == a2) != 0 {
		goto aj
	}
	p = T
ak:
	cx = m.G1
	if cx == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a7 = 1
	cI = m.G1
	if cI == a7 {
		i = B
		j = c
		l = g
		k = a7
		goto a
	}
	a8 = a6
	goto C
ad:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 8
	ci = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	S = cj
	a0 = ck
	goto ae
am:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = S
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = T
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	a6 = 0
	goto j
af:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	a1 = cr
	goto ag
ah:
	ct = *(*int32)(unsafe.Add(a, _consts[7]))
	T = ct
	goto ai
aj:
	av = 1
	m.StepsLeft = b - 1
	cv = Fn3252(m, T, av, av)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == av {
		goto am
	}
	p = cv
	goto ak
al:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a3&16384 != 0 {
		goto an
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = S
	a4 = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = a4
	a6 = p
	goto j
an:
	*(*int32)(unsafe.Add(a, uint32(p))) = a3&-16744449 | 32768
	a4 = S
	goto ao
E:
	aw = 0
	cK = m.G1
	if cK == 2 {
		goto ap
	}
	ax = c
	W = U
	a9 = aw
	C = aw
aq:
	cT = m.G1
	if cT == 2 {
		goto ar
	}
	q = aw
as:
	c0 = m.G1
	ba = 1
	c1 = m.G1
	if c1 != 0 {
		goto at
	}
	X = W & ba
au:
	if X != 0 {
		goto av
	}
	bb = ba
aw:
	if bb != 0 {
		goto ax
	}
	ab = ax
	F = W
	bl = X
ay:
	df = m.G1
	if df == 0 {
		goto az
	}
	ac = F
	ad = bl
	ae = C
aA:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(q == 3) != 0 {
		goto aB
	}
	af = ab
aC:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(q == 4) != 0 {
		goto aD
	}
	bo = af
aE:
	dm = m.G1
	if dm == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dw = m.G1
	if dw == 1 {
		i = U
		j = c
		l = g
		k = 2
		goto a
	}
	L = aA
	goto F
ap:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(V)))
	cQ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ax = cP
	W = cS
	a9 = cQ
	C = cR
	goto aq
b:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = K
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = G
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = J
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 16
	aA = 0
	goto g
ar:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	q = cZ
	goto as
at:
	X = a9
	goto au
av:
	bb = c0
	goto aw
ax:
	o = ax
	f = W
	bc = X
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = m.G1
	if c2 != 0 {
		goto aH
	}
	Y = base.B2i32(f == 0)
aI:
	c3 = m.G1
	if c3 == 0 {
		goto aJ
	}
	Z = Y
aK:
	c4 = m.G1
	bg = 0
	if base.B2i32(c4 == bg)|base.B2i32(q == bg) != 0 {
		goto aL
	}
	aa = o
aM:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(q == 1) != 0 {
		goto aN
	}
	ay = aa
aO:
	da = m.G1
	if da == 0 {
		goto aP
	}
	r = ay
	D = Z
h:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(q == 2) != 0 {
		goto aQ
	}
	E = f
aR:
	de = m.G1
	if de == 0 {
		goto aS
	}
	bk = D
aT:
	ab = r
	F = E
	bl = bk
	goto ay
aH:
	Y = bc
	goto aI
aJ:
	if Y != 0 {
		r = o
		D = Y
		goto h
	}
	bd = f & 2
	if bd != 0 {
		r = o
		D = bd
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = base.B2i32(be&31 != 10)
	if be&31 != 10 {
		r = o
		D = bf
		goto h
	}
	Z = bf
	goto aK
aL:
	bh = 0
	m.StepsLeft = b - 1
	c5 = Fn3335(m, o, bh, f)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		G = o
		H = f
		I = Z
		J = C
		K = bh
		goto b
	}
	aa = c5
	goto aM
aN:
	m.StepsLeft = b - 1
	c8 = Fn3267(m, aa)
	a = m.M
	b = m.StepsLeft
	bi = 1
	c9 = m.G1
	if c9 == bi {
		G = aa
		H = f
		I = Z
		J = C
		K = bi
		goto b
	}
	ay = c8
	goto aO
aP:
	aA = ay
	goto g
aQ:
	m.StepsLeft = b - 1
	dc = Fn6098(m, f)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		G = r
		H = f
		I = D
		J = C
		K = 2
		goto b
	}
	E = dc
	goto aR
aS:
	bj = base.B2i32(E&1 == 0)
	if E&1 == 0 {
		o = r
		f = E
		bc = bj
		goto aG
	}
	bk = bj
	goto aT
az:
	az = 31
	bm = F >> (uint(az) % 32)
	bn = F>>1 ^ bm - bm
	ac = bn & az
	ad = int32(uint32(F) >> (uint(az) % 32))
	ae = int32(uint32(bn) >> 5)
	goto aA
aB:
	m.StepsLeft = b - 1
	dh = Fn3328(m, ab, ad, ae, ac)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		G = ab
		H = ac
		I = ad
		J = ae
		K = 3
		goto b
	}
	af = dh
	goto aC
aD:
	m.StepsLeft = b - 1
	dk = Fn3267(m, af)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		G = af
		H = ac
		I = ad
		J = ae
		K = 4
		goto b
	}
	bo = dk
	goto aE
aF:
	aA = bo
	goto g
G:
	m.StepsLeft = b - 1
	eB = Fn6117(m, L)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		i = L
		j = c
		l = g
		k = 3
		goto a
	}
	ao = eB
	goto H
I:
	m.StepsLeft = b - 1
	dA = Fn3309(m, c, 3)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		i = L
		j = c
		l = ao
		k = 4
		goto a
	}
	ah = dA
	goto J
K:
	s = c
	goto L
M:
	m.StepsLeft = b - 1
	eC = Fn5829(m, ah, s)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		i = ah
		j = s
		l = ao
		k = 5
		goto a
	}
	ap = eC
	goto N
O:
	bp = base.F64_ne(ap, float64(0))
	if bp == 0 {
		N = bp
		O = s
		x = math.Float64frombits(uint64(0xfff0000000000000))
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	eD = Fn9784(m, ap)
	a = m.M
	b = m.StepsLeft
	N = bq
	O = s
	x = base.F64_add(base.F64_mul(base.F64_convert_i32_u(bq), float64(0.6931471805599453)), eD)
	goto e
P:
	m.StepsLeft = b - 1
	eE = Fn6117(m, h)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		i = t
		j = h
		l = u
		k = 6
		goto a
	}
	d = eE
	goto Q
R:
	bs = t
	bM = d
	goto U
k:
	ar = bL
	goto f
l:
	aJ = base.F64_div(v, base.F64_add(v, float64(2)))
	bK = base.F64_mul(v, base.F64_mul(v, float64(0.5)))
	aK = base.F64_mul(aJ, aJ)
	w = base.F64_mul(aK, aK)
	bL = base.F64_add(base.F64_mul(bI, float64(0.6931471803691238)), base.F64_add(v, base.F64_sub(base.F64_add(base.F64_mul(aJ, base.F64_add(bK, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(aK, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), bJ), bK)))
	goto k
i:
	aq = base.F64_add(d, float64(1))
	bO = base.I64_reinterpret_f64(aq)
	ai = base.I32_wrap_i64(int64(uint64(bO)>>32)) + 614242
	if uint32(ai) <= 1129316351 {
		goto aU
	}
	bG = aI
aV:
	bH = base.F64_convert_i32_s(int32(uint32(ai)>>20) - 1023)
	v = base.F64_add(base.F64_reinterpret_i64(bO&4294967295|base.I64_extend_i32_u(ai&1048575+1072079006)<<32), float64(-1))
	bI = bH
	bJ = base.F64_add(base.F64_mul(bH, float64(1.9082149292705877e-10)), bG)
	goto l
T:
	if 13830554455654793216 <= uint64(Q) {
		goto aW
	}
	if uint32(base.I32_wrap_i64(int64(uint64(Q)>>31))) < 2034237440 {
		goto aX
	}
	if 13822319959671308288 <= uint64(Q) {
		goto i
	}
	v = d
	bI = aI
	bJ = aI
	goto l
aW:
	if base.F64_eq(d, float64(-1)) != 0 {
		bL = math.Float64frombits(uint64(0xfff0000000000000))
		goto k
	}
	ar = base.F64_div(base.F64_sub(d, d), float64(0))
	goto f
aX:
	ar = d
	goto f
aU:
	if 1074790399 < uint32(ai) {
		goto aY
	}
	bF = base.F64_sub(d, base.F64_add(aq, float64(-1)))
aZ:
	bG = base.F64_div(bF, aq)
	goto aV
aY:
	bF = base.F64_add(base.F64_sub(d, aq), float64(1))
	goto aZ
V:
	aj = 0
	dK = m.G1
	if dK == 2 {
		goto a0
	}
	aL = x
	bt = aj
	bu = aj
	bv = aj
a1:
	dS = m.G1
	if dS == 2 {
		goto a2
	}
	aC = aj
a3:
	dZ = m.G1
	if dZ == 0 {
		goto a4
	}
	al = bt
	am = bu
	aE = bv
a5:
	d2 = m.G1
	bx = 0
	if base.B2i32(d2 == bx)|base.B2i32(aC == bx) != 0 {
		goto a6
	}
	n = al
a7:
	d5 = m.G1
	if d5 == 0 {
		goto a8
	}
	aF = am
a9:
	d6 = m.G1
	if d6 == 0 {
		goto ba
	}
bb:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(aC == 1) != 0 {
		goto bc
	}
d:
	ea = m.G1
	if ea == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ek = m.G1
	if ek == 1 {
		i = N
		j = O
		l = x
		k = 7
		goto a
	}
	aG = bC
	goto W
a0:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 20
	dO = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dO)))
	eF = *(*float64)(unsafe.Add(a, uint32(ak)))
	dP = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	aL = eF
	bt = dR
	bu = dP
	bv = dQ
	goto a1
n:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bB
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*float64)(unsafe.Add(a, uint32(an))) = aL
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = aE
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 20
	bC = 0
	goto m
a2:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aC = dY
	goto a3
a4:
	d0 = m.G0
	aD = d0 - 16
	m.G0 = aD
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bw
	d1 = *(*int32)(unsafe.Add(a, _consts[78]))
	al = bw
	am = d1
	aE = aD
	goto a5
a6:
	m.StepsLeft = b - 1
	d3 = Fn4462(m, al, am, 4, 20)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		bz = al
		bA = am
		bB = 0
		goto n
	}
	n = d3
	goto a7
a8:
	*(*float64)(unsafe.Add(a, uint32(n+12))) = aL
	aF = base.B2i32(n == 0)
	goto a9
ba:
	if aF != 0 {
		goto d
	}
	if n&3 != 0 {
		goto d
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if d7&8 != 0 {
		goto d
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn8431(m, n)
	a = m.M
	b = m.StepsLeft
	by = 1
	d9 = m.G1
	if d9 == by {
		bz = n
		bA = aF
		bB = by
		goto n
	}
	goto d
bd:
	m.G0 = aE + 16
	bC = n
	goto m
X:
	m.G0 = z + 16
	m.StepsLeft = b
	return aG
Y:
	en = *(*int32)(unsafe.Add(a, _consts[79]))
	aH = en
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3993(m, aH, 16834794, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		i = aH
		j = bE
		l = bN
		k = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5936(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aA, aB, aC, aD, aE, g, aF, aG, aH, aI, aJ, aK, aL, aM, l int32
	var n, ag, ah, o, p, T, q, aN, aO, aP, aQ, aR, aS, aT, h, aU int32
	var ai, aj, U, d, aV, ak, aW, aX, c, aY, A, aZ, a0, a1, D, E int32
	var a2, al, a3, a4, i, e, a5, am, V, a6, W, a7, a8, a9, ba, bb int32
	var F, bc, bd, be, bf, G, X, Y, an, bg, bh, bi, bj, bk, bl, bm int32
	var ao, bn, bo, Z, bp, ap, bq, br, aq, bs, bt, bu, bv, bw, bx, by int32
	var H, bz, bA, bB, ar, bC, f, bD, aa, bE, bF, bG, as, B, I, z int32
	var bH, bI, bJ, at, bK, bL, bM, ab, bN, J, C, bO, bP, bQ, K, bR int32
	var L, ac, N, O, P, Q, bS, bT, R, S, bU, bV, bW, ad, ae, au int32
	var av, aw, ax, bX, ay, bY, af, az, bZ, b0, b1, r, s, t, u, v int32
	var w, x, y, b2, b3, b4, b5, b6, b7, j, b8, b9, ca int32
	k = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	l = l0
	n = l1
	ag = k
	ah = k
	o = k
	p = k
	T = k
	q = k
e:
	aN = m.G1
	if aN == 2 {
		goto f
	}
	h = k
g:
	aU = m.G1
	if aU == 0 {
		goto h
	}
	U = ag
	d = ah
i:
	aV = m.G1
	ak = 0
	if base.B2i32(aV == ak)|base.B2i32(h == ak) != 0 {
		goto j
	}
	c = T
k:
	aY = m.G1
	if aY != 0 {
		goto l
	}
	A = c + 401
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	D = l
	E = n
o:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	i = D
	e = E
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	V = A
u:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	f = p
w:
	bD = m.G1
	if bD == 0 {
		goto x
	}
	B = V
	I = o
	z = q
y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	at = I
A:
	bK = m.G1
	if bK == 0 {
		goto B
	}
	J = B
	C = at
C:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(h == 4) != 0 {
		goto D
	}
	K = J
E:
	bR = m.G1
	if bR == 0 {
		goto F
	}
	L = i
	ac = e
	N = K
	O = C
	P = f
	Q = z
b:
	bS = m.G1
	if bS == 0 {
		goto G
	}
	R = L
	S = ac
H:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(h == 5) != 0 {
		goto I
	}
J:
	bW = m.G1
	if bW == 0 {
		goto K
	}
	ad = R
	ae = S
	au = N
	av = O
	aw = P
	ax = Q
L:
	bX = m.G1
	if bX == 0 {
		goto M
	}
	af = ad
	az = ae
N:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 6) != 0 {
		goto O
	}
P:
	b1 = m.G1
	if b1 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 32
	aE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = aF
	n = aM
	ag = aG
	ah = aH
	o = aI
	p = aJ
	T = aK
	q = aL
	goto e
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = y
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = x
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 32
	m.StepsLeft = b
	return 0
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	h = aT
	goto g
h:
	ai = m.G0
	aj = ai - 48
	m.G0 = aj
	U = ai
	d = aj
	goto i
j:
	m.StepsLeft = b - 1
	aW = Fn3612(m, l, n)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		r = l
		s = n
		t = U
		u = o
		v = p
		w = T
		x = q
		y = 0
		goto a
	}
	c = aW
	goto k
l:
	A = U
	goto m
n:
	switch A {
	case 0:
		L = l
		ac = n
		N = A
		O = o
		P = p
		Q = q
		goto b
	case 1:
	default:
		i = l
		e = n
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[80]))
	D = a1
	E = d + 16
	goto o
p:
	m.StepsLeft = b - 1
	Fn3993(m, D, 16813909, E)
	a = m.M
	b = m.StepsLeft
	al = 1
	a3 = m.G1
	if a3 == al {
		r = D
		s = E
		t = A
		u = o
		v = p
		w = c
		x = q
		y = al
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	am = base.B2i32(c == 0)
	if c == 0 {
		L = i
		ac = e
		N = am
		O = o
		P = p
		Q = q
		goto b
	}
	V = am
	goto u
v:
	W = 0
	a7 = m.G1
	if a7 == 2 {
		goto R
	}
	G = W
	X = c
	Y = e
	an = W
S:
	bg = m.G1
	if bg == 2 {
		goto T
	}
	ao = W
U:
	bn = m.G1
	if bn == 0 {
		goto V
	}
	Z = an
W:
	bp = m.G1
	ap = 0
	if base.B2i32(bp == ap)|base.B2i32(ao == ap) != 0 {
		goto X
	}
	aq = G
Y:
	bs = m.G1
	if bs == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bC = m.G1
	if bC == 1 {
		r = i
		s = e
		t = V
		u = o
		v = p
		w = c
		x = q
		y = 2
		goto a
	}
	f = ar
	goto w
R:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	be = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bc
	X = bd
	Y = be
	an = bf
	goto S
aa:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = Z
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	ar = 0
	goto c
T:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ao = bm
	goto U
V:
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = bo
	goto W
X:
	m.StepsLeft = b - 1
	bq = Fn7527(m, Z, G, X, Y)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto aa
	}
	aq = bq
	goto Y
Z:
	ar = aq
	goto c
x:
	aa = f + 16
	bE = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bF&32 != 0 {
		goto ab
	}
	as = aa
ac:
	B = aa
	I = as
	z = bE
	goto y
ab:
	bG = *(*int32)(unsafe.Add(a, uint32(aa)))
	as = bG
	goto ac
z:
	m.StepsLeft = b - 1
	bI = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, i, I, e)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		r = i
		s = e
		t = B
		u = I
		v = f
		w = c
		x = z
		y = 3
		goto a
	}
	at = bI
	goto A
B:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bL&32 != 0 {
		goto ad
	}
	ab = B
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(f+12)))
	J = ab
	C = bN + ab
	goto C
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	ab = bM
	goto ae
D:
	m.StepsLeft = b - 1
	bP = Fn3609(m, J, C, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		r = i
		s = e
		t = J
		u = C
		v = f
		w = c
		x = z
		y = 4
		goto a
	}
	K = bP
	goto E
F:
	if K != c {
		ad = i
		ae = e
		au = K
		av = C
		aw = f
		ax = z
		goto L
	}
	m.G0 = d + 48
	m.StepsLeft = b
	return f
G:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	bT = *(*int32)(unsafe.Add(a, _consts[80]))
	R = bT
	S = d + 32
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16883872, S)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		r = R
		s = S
		t = N
		u = O
		v = P
		w = c
		x = Q
		y = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ay = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ay
	bY = *(*int32)(unsafe.Add(a, _consts[80]))
	af = bY
	az = ay
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, af, 16813909, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		r = af
		s = az
		t = au
		u = av
		v = aw
		w = c
		x = ax
		y = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6295(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var E, ap, aq, ar, as, at, r, au, av, aw, ax, b, i, w, x, ay int32
	var az, aA, aB, aC, aD, aE, aF, F, aG, aH, c, aI, G, aJ, aK, H int32
	var I, j, aL, g, aM, s, k, e, J, K, L, N, t, O, P, Q int32
	var R, S, T, aN, U, y, V, l, aO, aP, aQ, aR, aS, aT, u, aU int32
	var aV, aW int32
	var n, W, X, aX, aY, f, h, Y, Z, aa, ab, z, A, o, v, ac int64
	var ad, p, B, ae, af, ag, C, ah, ai, aj, ak, q, D, al, am, an int64
	var ao int64
	E = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	b = l0
	i = l1
	w = l2
	x = E
d:
	ay = m.G1
	az = m.G1
	if az == 2 {
		goto e
	}
	F = E
f:
	if base.B2i32(ay == 0)|base.B2i32(F == 0) != 0 {
		goto g
	}
	c = x
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
j:
	m.StepsLeft = d
	return
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b = au
	i = av
	w = aw
	x = ax
	goto d
k:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = x
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	m.StepsLeft = d
	return
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	F = aF
	goto f
g:
	m.StepsLeft = d - 1
	aG = Fn4592(m, 56)
	a = m.M
	d = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto k
	}
	c = aG
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	G = b + 160
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aJ
	n = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = n
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aK != 45 {
		goto l
	}
	H = 0
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	I = 0
	j = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if j == I {
		l = I
		goto a
	}
	if n < 0 {
		l = 0
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+144)))
	if aL != base.I32_wrap_i64(n) {
		l = 0
		goto a
	}
	g = base.I32_wrap_i64(int64(uint64(n) >> 32))
	aM = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if aM-j < g {
		l = 0
		goto a
	}
	W = 0
	X = 1
	s = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if s <= 0 {
		goto n
	}
	if g < s {
		goto o
	}
	aX = int64(*(*int32)(unsafe.Add(a, uint32(b+60))))
	aY = int64(*(*int32)(unsafe.Add(a, uint32(b+56))))
	k = j + s
	e = s
	f = aX
	h = aY
b:
	if e < g {
		goto p
	}
	q = f
	D = h
	T = e
q:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = T
	aN = base.B2i32(q != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aN
	al = 2147483647
	if uint64(al) <= uint64(q) {
		goto r
	}
	am = q
s:
	U = base.I32_wrap_i64(am)
	*(*int32)(unsafe.Add(a, uint32(b+60))) = U
	an = 2147483647
	if uint64(an) <= uint64(D) {
		goto t
	}
	ao = D
u:
	y = base.I32_wrap_i64(ao)
	*(*int32)(unsafe.Add(a, uint32(b+56))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	if q != 0 {
		goto v
	}
	V = y
w:
	l = V
a:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	goto j
l:
	H = i
	goto m
n:
	k = j
	e = 0
	f = W
	h = X
	goto b
o:
	k = j
	e = 0
	f = W
	h = X
	goto b
p:
	if (g-e)&1 != 0 {
		goto x
	}
	L = k
	z = f
	A = h
	N = e
y:
	if e != g-1 {
		goto z
	}
	aj = z
	ak = A
A:
	q = aj
	D = ak
	T = g
	goto q
x:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if J != 9 {
		goto B
	}
	aa = f
	ab = (h-1)&-8 + 8
C:
	K = 1
	L = k + K
	z = aa
	A = ab + 1
	N = e + K
	goto y
B:
	if f != 0 {
		goto D
	}
	Y = h
E:
	if J == 32 {
		goto F
	}
	Z = Y
G:
	aa = Z
	ab = h
	goto C
D:
	Y = f
	goto E
F:
	Z = f
	goto G
z:
	t = L
	O = g - N
	o = z
	v = A
H:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if P == 9 {
		goto I
	}
	if o != 0 {
		goto J
	}
	ac = v
K:
	if P == 32 {
		goto L
	}
	ad = ac
M:
	p = ad
	B = v
N:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if Q != 9 {
		goto O
	}
	C = p
	ah = B&-8 + 8
P:
	R = 2
	ai = ah + 1
	S = O - R
	if S != 0 {
		t = t + R
		O = S
		o = C
		v = ai
		goto H
	}
	aj = C
	ak = ai
	goto A
I:
	p = o
	B = (v-1)&-8 + 8
	goto N
J:
	ac = o
	goto K
L:
	ad = o
	goto M
O:
	ae = B + 1
	if p != 0 {
		goto Q
	}
	af = ae
R:
	if Q == 32 {
		goto S
	}
	ag = af
T:
	C = ag
	ah = ae
	goto P
Q:
	af = p
	goto R
S:
	ag = p
	goto T
r:
	am = al
	goto s
t:
	ao = an
	goto u
v:
	V = U
	goto w
}
func Fn6346(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aa, ab, ac, ad, ae, j, af, ag, ah, ai, aj, d, B, C, D int32
	var E, ak, al, am, an, ao, ap, aq, k, ar, as, at, F, G, H, I int32
	var e, c, l, h, J, K, au, L, av, aw, ax, N, ay, az, aA, o int32
	var aB, p, aC, O, aD, w, aE, x, P, y, aF, Q, R, S, aG, q int32
	var z, f, aH, r, aI, aJ, T, aK, U, aL, V, W, X, aM, A, Y int32
	var i, aN, aO, aP, aQ, Z, s, t, u, v, aR, aS, aT, aU, aV, aW int32
	var n, aX, aY, aZ int32
	g = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	d = l0
	B = g
	C = g
	D = g
	E = g
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	k = g
g:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto h
	}
	at = m.G0
	F = at - 48
	m.G0 = F
	G = d + 128
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	e = I
	c = F
	l = H
	h = G
	J = base.B2i32(I == 0)
i:
	if J != 0 {
		goto j
	}
	K = 1
k:
	if K == 0 {
		y = l
		goto b
	}
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(k == L) != 0 {
		goto l
	}
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	o = l
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	p = o
q:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	w = p
t:
	aE = m.G1
	if aE == 0 {
		goto u
	}
	P = w
v:
	y = P
b:
	aF = m.G1
	if aF == 0 {
		goto w
	}
	q = e
	z = y
	f = h
x:
	aH = m.G1
	if aH == 0 {
		goto y
	}
	r = q
z:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
B:
	T = r
C:
	aK = m.G1
	if aK == 0 {
		goto D
	}
	A = T
	Y = z
	i = f
E:
	aN = m.G1
	if aN == 0 {
		goto F
	}
G:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
c:
	aQ = m.G1
	if aQ == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = af
	B = ag
	C = aj
	D = ah
	E = ai
	goto e
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = v
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 20
	m.StepsLeft = b
	return
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	k = aq
	goto g
h:
	e = B
	c = C
	l = D
	h = E
	J = g
	goto i
j:
	K = ar
	goto k
l:
	m.StepsLeft = b - 1
	Fn6332(m, d, l)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		s = e
		t = l
		u = h
		v = 0
		goto a
	}
	goto m
n:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	N = ax + 8
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	*(*int32)(unsafe.Add(a, uint32(N))) = az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d+241))))
	o = base.B2i32(aA&1 == 0)
	goto o
p:
	if o != 0 {
		w = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16833665
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 15712
	p = c + 32
	goto q
r:
	m.StepsLeft = b - 1
	Fn6204(m, d, 17011107, p)
	a = m.M
	b = m.StepsLeft
	O = 1
	aD = m.G1
	if aD == O {
		s = e
		t = p
		u = h
		v = O
		goto a
	}
	goto s
u:
	if uint32(e) < 2 {
		y = w
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x != 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn4615(m, e)
	a = m.M
	b = m.StepsLeft
	P = x
	goto v
K:
	m.StepsLeft = b - 1
	Fn4615(m, x)
	a = m.M
	b = m.StepsLeft
	goto L
w:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d+241))))
	q = base.B2i32(aG&1 == 0)
	z = S
	f = R
	goto x
y:
	if q != 0 {
		T = q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16833665
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 15701
	r = c + 16
	goto z
A:
	m.StepsLeft = b - 1
	Fn6204(m, d, 17011107, r)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		s = r
		t = z
		u = f
		v = 2
		goto a
	}
	goto B
D:
	if 2 <= uint32(f) {
		goto M
	}
N:
	aL = *(*int32)(unsafe.Add(a, uint32(d+128)))
	V = aL + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+241))))
	A = base.B2i32(aM&1 == 0)
	Y = X
	i = W
	goto E
M:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if U != 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn4615(m, f)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	m.StepsLeft = b - 1
	Fn4615(m, U)
	a = m.M
	b = m.StepsLeft
	goto P
F:
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16833665
	*(*int32)(unsafe.Add(a, uint32(c))) = 15701
	goto G
H:
	m.StepsLeft = b - 1
	Fn6204(m, d, 17011107, c)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		s = A
		t = Y
		u = i
		v = 3
		goto a
	}
	goto c
I:
	if 2 <= uint32(i) {
		goto Q
	}
R:
	m.G0 = c + 48
	goto J
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z != 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn4615(m, i)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	Fn4615(m, Z)
	a = m.M
	b = m.StepsLeft
	goto T
}
func Fn6392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, b1, b2, b3, b4, b5, f, b6, b7, b8, b9, ca, cb, cc, l, E int32
	var R, n, aO, aP, aQ, cd, ce, cf, cg, ch, ci, cj, S, ck, cl, aR int32
	var aS, aT, T, U, V, e, cm, aU, h, F, o, G, aV, cn, co, aW int32
	var cp, aX, cq, aY, cr, W, X, H, I, cs, aZ, Y, ct, cu, cv, cw int32
	var cx, p, cy, cz, cA, cB, cC, J, K, L, q, a0, cD, cE, cF, cG int32
	var cH, cI, cJ, Z, cK, cL, a1, cM, cN, i, a2, cO, cP, a3, a4, cQ int32
	var cR, aa, cS, cT, cU, ab, ac, ad, cV, ae, cW, cX, cY, a5, a6, a7 int32
	var a8, a9, cZ, c0, c1, c2, c3, c4, r, c5, c6, c7, c8, c9, af, ag int32
	var ah, s, da, N, db, ba, c, d, ai, aj, dc, dd, ak, al, bb, t int32
	var u, bc, bd, be, am, an, ao, bf, bg, bh, bi, bj, de, df, ap, aq int32
	var bk, v, w, bl, bm, bn, ar, as, at, bo, bp, bq, br, bs, dg, dh int32
	var au, av, bt, x, y, bu, bv, bw, aw, ax, ay, bx, by, bz, bA, bB int32
	var di, dj, az, aA, bC, z, A, bD, bE, bF, aB, aC, aD, bG, bH, bI int32
	var bJ, bK, dk, dl, dm, dn, aE, aF, aG, do, aH, dp, dq, dr, ds, dt int32
	var B, du, dv, dw, dx, dy, O, P, Q, C, bL, dz, dA, dB, dC, dD int32
	var dE, dF, aI, dG, dH, bM, dI, dJ, j, bN, dK, dL, bO, bP, dM, dN int32
	var aJ, dO, dP, dQ, aK, aL, aM, dR, aN, dS, dT, dU, bQ, bR, bS, bT int32
	var bU, dV, dW, dX, dY, dZ, d0, D, d1, d2, d3, bV, d4, d5, bW, bX int32
	var bY, bZ, b0, d6, d7, d8, d9, ea, eb, g, ec, ed, ee int32
	_, _ = cW, dS
	k = 0
	b1 = m.G1
	if b1 == 2 {
		goto k
	}
	l = l0
	E = l1
	R = l2
	n = l3
	aO = k
	aP = k
	aQ = k
l:
	cd = m.G1
	if cd == 2 {
		goto m
	}
	S = k
n:
	ck = m.G1
	if ck == 0 {
		goto o
	}
	T = aO
	U = aP
	V = k
	e = aQ
p:
	cm = m.G1
	if V != 0 {
		goto q
	}
	aU = 1
r:
	if aU == 0 {
		c = l
		d = R
		ai = T
		aj = U
		goto c
	}
	h = l
	F = R
	o = T
	G = U
	aV = V
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = m.G1
	if cn == 0 {
		goto t
	}
	aW = aV
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	W = h
	X = F
	H = o
	I = G
w:
	cs = m.G1
	aZ = 0
	if base.B2i32(cs == aZ)|base.B2i32(S == aZ) != 0 {
		goto x
	}
y:
	c9 = m.G1
	if c9 == 0 {
		goto b
	}
	af = W
	ag = X
	ah = H
	s = I
z:
	da = m.G1
	if da == 0 {
		goto A
	}
	ba = ah
B:
	c = af
	d = ag
	ai = ba
	aj = s
c:
	dc = m.G1
	if dc == 0 {
		goto C
	}
	aE = c
	aF = ai
	aG = aj
D:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(S == 1) != 0 {
		goto E
	}
b:
	d5 = m.G1
	if d5 == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
k:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 28
	b5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+24))
	l = b6
	E = b7
	R = b8
	n = b9
	aO = ca
	aP = cc
	aQ = cb
	goto l
d:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = b0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bW
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bZ
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 28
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
	S = cj
	goto n
o:
	cl = m.G0
	aR = cl - 32
	m.G0 = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l+36)))
	aT = *(*int32)(unsafe.Add(a, uint32(l+40)))
	T = aS
	U = aT
	V = base.B2i32(uint32(aT) <= uint32(aS))
	e = aR
	goto p
q:
	aU = cm
	goto r
t:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aW = co - 9
	goto u
v:
	switch aW {
	case 0, 23:
		af = h
		ag = F
		ah = o
		s = G
		goto z
	default:
	case 26:
		c = h
		d = F
		ai = o
		aj = G
		goto c
	}
	aX = h + 144
	cq = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = h + 148
	cr = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	W = aY
	X = aX
	H = cq
	I = cr
	goto w
x:
	Y = 0
	ct = m.G1
	if ct == 2 {
		goto H
	}
	J = I
	K = H
	L = 16876571
	q = e
	a0 = Y
I:
	cD = m.G1
	if cD == 2 {
		goto J
	}
	Z = Y
K:
	cK = m.G1
	if cK == 0 {
		goto L
	}
	i = a0
	a2 = Y
M:
	cO = m.G1
	if cO == 0 {
		goto N
	}
O:
	cP = m.G1
	a3 = 0
	if base.B2i32(cP == a3)|base.B2i32(Z == a3) != 0 {
		goto P
	}
	aa = q
Q:
	cS = m.G1
	if cS == 0 {
		goto R
	}
	ab = J
	ac = K
	ad = L
S:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(Z == 1) != 0 {
		goto T
	}
e:
	cY = m.G1
	if cY == 0 {
		goto U
	}
f:
	c8 = m.G1
	if c8 == 1 {
		bW = W
		bX = X
		bY = H
		bZ = I
		b0 = 0
		goto d
	}
	goto y
H:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 20
	cx = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	cz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	J = cy
	K = cz
	L = cA
	q = cB
	a0 = cC
	goto I
g:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = a9
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = i
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 20
	goto f
J:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	Z = cJ
	goto K
L:
	cL = m.G0
	a1 = cL - 16
	m.G0 = a1
	m.StepsLeft = b - 1
	cM = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	i = a1
	a2 = base.B2i32(cN&-3 == 0)
	goto M
N:
	if a2 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	goto O
P:
	a4 = 0
	m.StepsLeft = b - 1
	cQ = Fn4000(m, a4, J, K, L, q)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a5 = J
		a6 = K
		a7 = L
		a8 = q
		a9 = a4
		goto g
	}
	aa = cQ
	goto Q
R:
	cT = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aa
	cU = *(*int32)(unsafe.Add(a, _consts[69]))
	ab = cU
	ac = i + 12
	ad = cT
	goto S
T:
	ae = 1
	m.StepsLeft = b - 1
	cW = Fn8712(m, ad, ab, ae, ac)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == ae {
		a5 = ab
		a6 = ac
		a7 = ad
		a8 = aa
		a9 = ae
		goto g
	}
	goto e
U:
	m.G0 = i + 16
	goto f
A:
	N = ah + 1
	db = base.B2i32(s != N)
	if s != N {
		h = af
		F = ag
		o = N
		G = s
		aV = db
		goto s
	}
	ba = N
	goto B
C:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch dd - 69 {
	case 0, 32:
		goto V
	default:
	case 7, 39:
		goto W
	case 9, 41:
		goto X
	}
a:
	dm = *(*int32)(unsafe.Add(a, uint32(c+144)))
	dn = *(*int32)(unsafe.Add(a, uint32(c+148)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	aE = e + 16
	aF = dm
	aG = dn
	goto D
V:
	switch n - 17 {
	case 0:
		goto Y
	default:
		goto a
	case 6:
		goto Z
	}
W:
	if n != 7 {
		goto a
	}
	ap = d
	aq = 16851543
	bk = 7
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if w != 0 {
		goto ab
	}
	bl = 0
ac:
	if bl == 0 {
		goto ad
	}
	if uint32((v-65)&255) < 26 {
		goto ae
	}
	ar = v
af:
	if uint32((w-65)&255) < 26 {
		goto ag
	}
	as = w
ah:
	if ar == as&255 {
		goto ai
	}
	if base.I32_extend8_s(as) < base.I32_extend8_s(ar) {
		goto aj
	}
	bp = -1
ak:
	bq = bp
al:
	br = bq
am:
	if br != 0 {
		goto a
	}
	bs = c + 240
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	dh = dg&65507 | 4
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(dh)
	goto b
X:
	if n != 4 {
		goto a
	}
	ak = d
	al = 16876205
	bb = 4
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if u != 0 {
		goto ao
	}
	bc = 0
ap:
	if bc == 0 {
		goto aq
	}
	if uint32((t-65)&255) < 26 {
		goto ar
	}
	am = t
as:
	if uint32((u-65)&255) < 26 {
		goto at
	}
	an = u
au:
	if am == an&255 {
		goto av
	}
	if base.I32_extend8_s(an) < base.I32_extend8_s(am) {
		goto aw
	}
	bg = -1
ax:
	bh = bg
ay:
	bi = bh
az:
	if bi != 0 {
		goto a
	}
	bj = c + 240
	de = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	df = de & 65507
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(df)
	goto b
ao:
	bc = t
	goto ap
aq:
	if u&255 != 0 {
		goto aA
	}
	bd = 0
aB:
	if t != 0 {
		goto aC
	}
	be = bd
aD:
	bi = be
	goto az
aA:
	bd = -1
	goto aB
aC:
	be = 1
	goto aD
ar:
	am = t | 32
	goto as
at:
	an = u | 32
	goto au
av:
	ao = 1
	bf = bb - ao
	if bf == 0 {
		bh = 0
		goto ay
	}
	ak = ak + ao
	al = al + ao
	bb = bf
	goto an
aw:
	bg = 1
	goto ax
ab:
	bl = v
	goto ac
ad:
	if w&255 != 0 {
		goto aE
	}
	bm = 0
aF:
	if v != 0 {
		goto aG
	}
	bn = bm
aH:
	br = bn
	goto am
aE:
	bm = -1
	goto aF
aG:
	bn = 1
	goto aH
ae:
	ar = v | 32
	goto af
ag:
	as = w | 32
	goto ah
ai:
	at = 1
	bo = bk - at
	if bo == 0 {
		bq = 0
		goto al
	}
	ap = ap + at
	aq = aq + at
	bk = bo
	goto aa
aj:
	bp = 1
	goto ak
Z:
	az = d
	aA = 16861161
	bC = 23
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if A != 0 {
		goto aJ
	}
	bD = 0
aK:
	if bD == 0 {
		goto aL
	}
	if uint32((z-65)&255) < 26 {
		goto aM
	}
	aB = z
aN:
	if uint32((A-65)&255) < 26 {
		goto aO
	}
	aC = A
aP:
	if aB == aC&255 {
		goto aQ
	}
	if base.I32_extend8_s(aC) < base.I32_extend8_s(aB) {
		goto aR
	}
	bH = -1
aS:
	bI = bH
aT:
	bJ = bI
aU:
	if bJ != 0 {
		goto a
	}
	bK = c + 240
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	dl = dk&65507 | 12
	*(*uint16)(unsafe.Add(a, uint32(bK))) = uint16(dl)
	goto b
Y:
	au = d
	av = 16779576
	bt = 17
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if y != 0 {
		goto aW
	}
	bu = 0
aX:
	if bu == 0 {
		goto aY
	}
	if uint32((x-65)&255) < 26 {
		goto aZ
	}
	aw = x
a0:
	if uint32((y-65)&255) < 26 {
		goto a1
	}
	ax = y
a2:
	if aw == ax&255 {
		goto a3
	}
	if base.I32_extend8_s(ax) < base.I32_extend8_s(aw) {
		goto a4
	}
	by = -1
a5:
	bz = by
a6:
	bA = bz
a7:
	if bA != 0 {
		goto a
	}
	bB = c + 240
	di = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	dj = di&65507 | 8
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(dj)
	goto b
aW:
	bu = x
	goto aX
aY:
	if y&255 != 0 {
		goto a8
	}
	bv = 0
a9:
	if x != 0 {
		goto ba
	}
	bw = bv
bb:
	bA = bw
	goto a7
a8:
	bv = -1
	goto a9
ba:
	bw = 1
	goto bb
aZ:
	aw = x | 32
	goto a0
a1:
	ax = y | 32
	goto a2
a3:
	ay = 1
	bx = bt - ay
	if bx == 0 {
		bz = 0
		goto a6
	}
	au = au + ay
	av = av + ay
	bt = bx
	goto aV
a4:
	by = 1
	goto a5
aJ:
	bD = z
	goto aK
aL:
	if A&255 != 0 {
		goto bc
	}
	bE = 0
bd:
	if z != 0 {
		goto be
	}
	bF = bE
bf:
	bJ = bF
	goto aU
bc:
	bE = -1
	goto bd
be:
	bF = 1
	goto bf
aM:
	aB = z | 32
	goto aN
aO:
	aC = A | 32
	goto aP
aQ:
	aD = 1
	bG = bC - aD
	if bG == 0 {
		bI = 0
		goto aT
	}
	az = az + aD
	aA = aA + aD
	bC = bG
	goto aI
aR:
	bH = 1
	goto aS
E:
	aH = 0
	dp = m.G1
	if dp == 2 {
		goto bg
	}
	O = aG
	P = aF
	Q = 16815997
	C = aE
	bL = aH
bh:
	dz = m.G1
	if dz == 2 {
		goto bi
	}
	aI = aH
bj:
	dG = m.G1
	if dG == 0 {
		goto bk
	}
	j = bL
	bN = aH
bl:
	dK = m.G1
	if dK == 0 {
		goto bm
	}
bn:
	dL = m.G1
	bO = 0
	if base.B2i32(dL == bO)|base.B2i32(aI == bO) != 0 {
		goto bo
	}
	aJ = C
bp:
	dO = m.G1
	if dO == 0 {
		goto bq
	}
	aK = O
	aL = P
	aM = Q
br:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(aI == 1) != 0 {
		goto bs
	}
h:
	dU = m.G1
	if dU == 0 {
		goto bt
	}
i:
	bV = 1
	d4 = m.G1
	if d4 == bV {
		bW = aE
		bX = d
		bY = aF
		bZ = aG
		b0 = bV
		goto d
	}
	goto b
bg:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 20
	dt = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	dv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(B)+16))
	O = du
	P = dv
	Q = dw
	C = dx
	bL = dy
	goto bh
j:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bU
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = j
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 20
	goto i
bi:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aI = dF
	goto bj
bk:
	dH = m.G0
	bM = dH - 16
	m.G0 = bM
	m.StepsLeft = b - 1
	dI = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	j = bM
	bN = base.B2i32(dJ&-3 == 0)
	goto bl
bm:
	if bN != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	goto bn
bo:
	bP = 0
	m.StepsLeft = b - 1
	dM = Fn4000(m, bP, O, P, Q, C)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bQ = O
		bR = P
		bS = Q
		bT = C
		bU = bP
		goto j
	}
	aJ = dM
	goto bp
bq:
	dP = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aJ
	dQ = *(*int32)(unsafe.Add(a, _consts[69]))
	aK = dQ
	aL = j + 12
	aM = dP
	goto br
bs:
	aN = 1
	m.StepsLeft = b - 1
	dS = Fn8712(m, aM, aK, aN, aL)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == aN {
		bQ = aK
		bR = aL
		bS = aM
		bT = aJ
		bU = aN
		goto j
	}
	goto h
bt:
	m.G0 = j + 16
	goto i
F:
	m.G0 = e + 32
	goto G
}
func Fn6416(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a8, a9, ba, bb, bc, x, bd, be, bf, bg, bh, bi, c, F, az int32
	var aA, aB, aC, bj, bk, bl, bm, bn, bo, bp, i, bq, br, aD, W, X int32
	var bs, G, Y, aE, Z, aF, bt, aa, aG, aH, ab, bu, y, d, e, H int32
	var ac, bv, aI, aJ, g, bw, I, bx, aK, by, bz, aL, ad, bA, aM, ae int32
	var bB, bC, bD, bE, bF, af, bG, bH, bI, z, ag, ah, bJ, bK, bL, bM int32
	var bN, bO, bP, J, bQ, aN, bR, bS, B, bT, bU, aO, bV, K, bW, bX int32
	var aP, aQ, bY, bZ, b0, ai, aj, ak, b1, b2, b3, b4, b5, b6, al, b7 int32
	var b8, b9, aR, ca, j, cb, am, L, cc, aS, cd, ce, an, f, cf, cg int32
	var C, ch, aT, ci, ao, cj, ck, cl, cm, cn, D, co, cp, cq, cr, cs int32
	var ap, aq, N, aU, aV, ct, cu, cv, cw, cx, cy, cz, aW, cA, cB, ar int32
	var aX, cC, cD, cE, as, at, cF, aY, cG, cH, aZ, cI, cJ, cK, cL, cM int32
	var cN, cO, E, cP, cQ, cR, a0, cS, k, cT, a1, cU, cV, p, cW, cX int32
	var au, O, P, cY, cZ, c0, Q, av, R, c1, c2, c3, aw, c4, S, T int32
	var ax, U, c5, V, c6, c7, c8, a2, l, h, n, o, c9, a3, a4, a5 int32
	var a6, a7, da, db, ay, dc, dd, de, q, r, s, t, u, v, df, dg int32
	var dh, di, dj, dk, A, dl, dm, dn int32
	w = 0
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	c = l0
	F = l1
	az = w
	aA = w
	aB = w
	aC = w
i:
	bj = m.G1
	if bj == 2 {
		goto j
	}
	i = w
k:
	bq = m.G1
	if bq == 0 {
		goto l
	}
	d = az
	e = aA
	H = aB
	ac = aC
m:
	bv = m.G1
	if bv == 0 {
		goto n
	}
	aJ = w
	g = H
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
	I = F
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	ad = I
s:
	bA = m.G1
	aM = 0
	if base.B2i32(bA == aM)|base.B2i32(i == aM) != 0 {
		goto t
	}
	j = ad
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	L = d
w:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	ce = m.G1
	if ce == 0 {
		l = c
		h = j
		n = L
		o = e
		goto a
	}
	an = j
	f = L
e:
	cf = m.G1
	if cf == 0 {
		goto z
	}
	C = an
A:
	ch = m.G1
	if C != 0 {
		goto B
	}
	aT = 1
C:
	if aT != 0 {
		goto D
	}
	Q = c
	av = C
	R = e
E:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(i == 4) != 0 {
		goto F
	}
	aw = av
G:
	c4 = m.G1
	if c4 == 0 {
		l = Q
		h = aw
		n = f
		o = R
		goto a
	}
	S = Q
	T = aw
	ax = f
	U = R
H:
	c5 = m.G1
	if c5 != 0 {
		goto I
	}
	V = ax & -4
J:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
	a2 = T
L:
	l = S
	h = a2
	n = V
	o = U
a:
	c9 = m.G1
	if c9 == 0 {
		goto M
	}
	a3 = l
	a4 = h
	a5 = n
	a6 = o
	a7 = g
N:
	da = m.G1
	if da == 0 {
		goto O
	}
	ay = a3
P:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(i == 6) != 0 {
		goto Q
	}
R:
	de = m.G1
	if de == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	be = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(x)+20))
	c = bd
	F = be
	az = bf
	aA = bi
	aB = bg
	aC = bh
	goto i
b:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = v
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 24
	m.StepsLeft = b
	return 0
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	i = bp
	goto k
l:
	br = m.G0
	aD = 16
	W = br - aD
	m.G0 = W
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	bs = *(*int32)(unsafe.Add(a, uint32(X+8)))
	G = 0
	Y = *(*int32)(unsafe.Add(a, uint32(bs+aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aE & 2147418113
	if Z == 858980353 {
		y = G
		goto c
	}
	if Z == 1145307137 {
		y = G
		goto c
	}
	if aE&2 == 0 {
		goto T
	}
	aH = Y
	ab = Z
U:
	if ab == 858980353 {
		y = G
		goto c
	}
	if ab == 1145307137 {
		y = G
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aH-4)))
	y = bu
c:
	d = y
	e = X
	H = base.B2i32(y == 0)
	ac = W
	goto m
T:
	aF = Y
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aF-4)))
	aa = bt & -4
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aG&2 == 0 {
		aF = aa
		goto V
	}
	aH = aa
	ab = aG & 2147418113
	goto U
n:
	if H != 0 {
		a3 = c
		a4 = F
		a5 = d
		a6 = e
		a7 = H
		goto N
	}
	aI = d & 3
	aJ = aI - 1
	g = aI
	goto o
p:
	switch aJ {
	case 0, 2:
		S = c
		T = F
		ax = d
		U = e
		goto H
	default:
	}
	I = base.B2i32(d&255 == 14)
	goto q
r:
	if I != 0 {
		an = I
		f = d
		goto e
	}
	if g == 0 {
		goto W
	}
X:
	bz = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aL = base.B2i32(bz != c)
	if aL == 0 {
		goto Y
	}
	ad = aL
	goto s
W:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	by = base.B2i32(aK&31 == 20)
	if aK&31 == 20 {
		an = by
		f = d
		goto e
	}
	goto X
Y:
	l = c
	h = d
	n = d
	o = e
	goto a
t:
	ae = 0
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	z = d
	ag = ae
	ah = ae
aa:
	bJ = m.G1
	if bJ == 2 {
		goto ab
	}
	J = ae
ac:
	bQ = m.G1
	aN = 0
	if base.B2i32(bQ == aN)|base.B2i32(J == aN) != 0 {
		goto ad
	}
	B = ag
ae:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(J == 1) != 0 {
		goto af
	}
	K = z
ag:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto ah
	}
	aP = base.B2i32(K == 2)
ai:
	if aP != 0 {
		goto aj
	}
	aQ = 1
ak:
	if aQ != 0 {
		goto al
	}
am:
	b0 = m.G1
	if b0 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = m.G1
	if ca == 1 {
		q = c
		r = ad
		s = d
		t = e
		u = g
		v = 0
		goto b
	}
	j = aR
	goto u
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(af)))
	bH = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	z = bG
	ag = bI
	ah = bH
	goto aa
d:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ak
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ah
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	aR = 0
	goto f
ab:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	J = bP
	goto ac
ad:
	m.StepsLeft = b - 1
	bR = Fn8834(m, z)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		ai = z
		aj = ag
		ak = 0
		goto d
	}
	B = bR
	goto ae
af:
	m.StepsLeft = b - 1
	bU = Fn6400(m, z)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bV = m.G1
	if bV == aO {
		ai = z
		aj = B
		ak = aO
		goto d
	}
	K = bU
	goto ag
ah:
	aP = ah
	goto ai
aj:
	aQ = bW
	goto ak
al:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(J == 2) != 0 {
		goto ao
	}
ap:
	goto am
ao:
	m.StepsLeft = b - 1
	Fn6401(m, B, K)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		ai = K
		aj = B
		ak = 2
		goto d
	}
	goto ap
an:
	aR = B
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = c
	if c == 0 {
		l = c
		h = j
		n = d
		o = e
		goto a
	}
	am = c & 3
	if am != 0 {
		l = c
		h = j
		n = am
		o = e
		goto a
	}
	L = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn4467(m, j, c)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cd = m.G1
	if cd == aS {
		q = c
		r = j
		s = L
		t = e
		u = g
		v = aS
		goto b
	}
	goto y
z:
	cg = *(*int32)(unsafe.Add(a, _consts[81]))
	C = base.B2i32(cg == c)
	goto A
B:
	aT = ch
	goto C
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(i == 2) != 0 {
		goto aq
	}
	k = C
ar:
	cT = m.G1
	if cT == 0 {
		goto as
	}
	O = c
	P = e
at:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 3) != 0 {
		goto au
	}
av:
	c0 = m.G1
	if c0 == 0 {
		l = O
		h = k
		n = f
		o = P
		goto a
	}
	Q = O
	av = k
	R = P
	goto E
aq:
	ao = 0
	cj = m.G1
	if cj == 2 {
		goto aw
	}
	ap = c
	aq = 8
	N = 18074496
	aU = ao
	aV = ao
ax:
	ct = m.G1
	if ct == 2 {
		goto ay
	}
	aW = ao
az:
	cA = m.G1
	if cA == 0 {
		goto aA
	}
	as = aU
	at = aV
aB:
	cF = m.G1
	aY = 0
	if base.B2i32(cF == aY)|base.B2i32(aW == aY) != 0 {
		goto aC
	}
	aZ = N
aD:
	cI = m.G1
	if cI == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cS = m.G1
	if cS == 1 {
		q = c
		r = C
		s = f
		t = e
		u = g
		v = 2
		goto b
	}
	k = a0
	goto ar
aw:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 20
	cn = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	cp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ap = co
	aq = cp
	N = cq
	aU = cs
	aV = cr
	goto ax
aF:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ap
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = as
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	a0 = 0
	goto g
ay:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aW = cz
	goto az
aA:
	cB = m.G0
	ar = cB - 16
	m.G0 = ar
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aX
	cC = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+328)))
	as = cE
	at = ar
	goto aB
aC:
	m.StepsLeft = b - 1
	cG = Fn4474(m, as, ap, aq, N)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aF
	}
	aZ = cG
	goto aD
aE:
	m.G0 = at + 16
	a0 = aZ
	goto g
as:
	a1 = k + 20
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if cU&1 == 0 {
		goto aG
	}
	p = a1
aH:
	cW = 2
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cW)
	*(*int32)(unsafe.Add(a, uint32(p+4))) = f
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	au = cX | 512
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(au)
	if g != 0 {
		l = p
		h = k
		n = f
		o = au
		goto a
	}
	O = p
	P = au
	goto at
aG:
	cV = *(*int32)(unsafe.Add(a, uint32(a1)))
	p = cV
	goto aH
au:
	m.StepsLeft = b - 1
	Fn4467(m, k, f)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = O
		r = k
		s = f
		t = P
		u = g
		v = 3
		goto b
	}
	goto av
F:
	m.StepsLeft = b - 1
	c2 = Fn6417(m, f)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		q = Q
		r = av
		s = f
		t = R
		u = g
		v = 4
		goto b
	}
	aw = c2
	goto G
I:
	V = ax
	goto J
K:
	m.StepsLeft = b - 1
	c7 = Fn8604(m, U, V, S, T)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		q = S
		r = T
		s = V
		t = U
		u = g
		v = 5
		goto b
	}
	a2 = c7
	goto L
M:
	m.G0 = ac + 16
	m.StepsLeft = b
	return h
O:
	db = *(*int32)(unsafe.Add(a, _consts[47]))
	ay = db
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3993(m, ay, 18074704, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		q = ay
		r = a4
		s = a5
		t = a6
		u = a7
		v = 6
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6704(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aM, aN, aO, aP, aQ, d, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, o, i, aj, ak, F, G, H, I, p, q, a1, a2, a3, a4, a5 int32
	var a6, a7, r, a8, al, j, a9, am, b, s, ba, an, ao, bb, bc, k int32
	var bd, J, be, K, L, g, bf, ap, bg, aq, ar, t, N, h, u, bh int32
	var bi, v, w, bj, as, bk, bl, bm, bn, bo, x, bp, bq, br, bs, O int32
	var P, l, at, bt, bu, bv, bw, bx, by, bz, au, bA, bB, Q, R, bC int32
	var av, bD, bE, aw, bF, bG, bH, bI, bJ, bK, bL, y, bM, bN, bO, ax int32
	var ay, bP, az, bQ, aA, aB, n, bR, S, bS, aC, aD, z, T, A, aE int32
	var U, aF, bT, bU, bV, bW, aG, bX, V, B, bY, aH, bZ, b0, b1, b2 int32
	var b3, C, b4, b5, b6, b7, W, X, D, aI, b8, b9, ca, cb, cc, cd int32
	var ce, aJ, cf, cg, Y, Z, ch, aK, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, E, cr, cs, ct, cu, cv, aL, cw, cx, cy, cz, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, cA, cB, cC, cD, cE, cF, e, cG, cH, cI int32
	var cJ, cK int64
	_ = ci
	f = 0
	aM = m.G1
	if aM == 2 {
		goto g
	}
	o = l0
	i = l1
	aj = f
	ak = f
	F = f
	G = f
	H = f
	I = f
	p = f
	q = f
h:
	a1 = m.G1
	if a1 == 2 {
		goto i
	}
	r = f
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	b = aj
	s = ak
l:
	ba = m.G1
	an = 0
	if base.B2i32(ba == an)|base.B2i32(r == an) != 0 {
		goto m
	}
	k = I
n:
	bd = m.G1
	if bd != 0 {
		goto o
	}
	J = base.B2i32(i == 0)
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	L = J
	g = F
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	t = L
	N = s
	h = G
	u = H
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	v = t
	w = N
v:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	az = v
x:
	bQ = m.G1
	if bQ != 0 {
		goto y
	}
	aA = h - 4
z:
	aB = az
	n = aA
A:
	bR = m.G1
	if bR != 0 {
		goto B
	}
	S = base.B2i32(h <= n)
C:
	bS = m.G1
	if bS == 0 {
		goto D
	}
	aC = S
	aD = h
	z = u
	T = p
E:
	A = aC
	aE = n
	U = aD
	aF = q
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bT = m.G1
	if bT == 0 {
		goto G
	}
	V = aE
	B = aF
H:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(r == 2) != 0 {
		goto I
	}
J:
	cv = m.G1
	if cv == 0 {
		goto K
	}
c:
	cw = m.G1
	if cw == 0 {
		goto L
	}
d:
	cx = m.G1
	if cx == 0 {
		goto M
	}
a:
	cz = m.G1
	if cz == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	o = aR
	i = a0
	aj = aS
	ak = aT
	F = aU
	G = aV
	H = aW
	I = aX
	p = aY
	q = aZ
	goto h
b:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ai
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ah
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 40
	m.StepsLeft = c
	return 0
i:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	r = a7
	goto j
k:
	al = m.G0
	j = al + -64
	m.G0 = j
	a9 = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = a9
	cJ = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = cJ
	cK = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cK
	if i != 0 {
		goto O
	}
	am = 0
P:
	b = j
	s = am
	goto l
O:
	am = al + -32
	goto P
m:
	ao = 0
	m.StepsLeft = c - 1
	bb = Fn6660(m, o, 3716, s, ao)
	a = m.M
	c = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		aa = o
		ab = s
		ac = F
		ad = G
		ae = H
		af = I
		ag = p
		ah = q
		ai = ao
		goto b
	}
	k = bb
	goto n
o:
	J = o
	goto p
q:
	if J != 0 {
		goto a
	}
	if k == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	L = base.B2i32(K == 0)
	g = K
	goto r
s:
	if L != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap&8192 != 0 {
		goto Q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aq = bg
R:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = ar
	N = 0
	h = aq
	u = base.B2i32(ar < 19)
	goto t
Q:
	aq = int32(uint32(ap)>>15) & 127
	goto R
u:
	if u != 0 {
		aB = t
		n = N
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t - 13
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = bi
	w = b + 16
	goto v
w:
	as = 0
	bk = m.G1
	if bk == 2 {
		goto S
	}
	O = v
	P = 16957695
	l = w
	at = as
T:
	bt = m.G1
	if bt == 2 {
		goto U
	}
	au = as
V:
	bA = m.G1
	if bA == 0 {
		goto W
	}
	R = at
X:
	bC = m.G1
	av = 0
	if base.B2i32(bC == av)|base.B2i32(au == av) != 0 {
		goto Y
	}
	aw = l
Z:
	bF = m.G1
	if bF == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = 1
	bP = m.G1
	if bP == ay {
		aa = v
		ab = w
		ac = g
		ad = h
		ae = u
		af = k
		ag = p
		ah = q
		ai = ay
		goto b
	}
	az = ax
	goto x
S:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	bq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	br = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	O = bp
	P = bq
	l = br
	at = bs
	goto T
ab:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = R
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	ax = 0
	goto e
U:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	au = bz
	goto V
W:
	bB = m.G0
	Q = bB - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = l
	R = Q
	goto X
Y:
	m.StepsLeft = c - 1
	bD = Fn7440(m, O, P, l)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto ab
	}
	aw = bD
	goto Z
aa:
	m.G0 = R + 16
	ax = aw
	goto e
y:
	aA = w
	goto z
B:
	S = aB
	goto C
D:
	if S != 0 {
		goto c
	}
	aC = n << 2
	aD = h - n
	z = g + 12
	T = g + 20
	goto E
G:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bV&32 != 0 {
		goto ac
	}
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	aG = bW
ad:
	bX = *(*int32)(unsafe.Add(a, uint32(aG+A)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	V = z
	B = bU
	goto H
ac:
	aG = z
	goto ad
I:
	aH = 0
	bZ = m.G1
	if bZ == 2 {
		goto ae
	}
	W = B
	X = 16997743
	D = b
	aI = aH
af:
	b8 = m.G1
	if b8 == 2 {
		goto ag
	}
	aJ = aH
ah:
	cf = m.G1
	if cf == 0 {
		goto ai
	}
	Z = aI
aj:
	ch = m.G1
	aK = 0
	if base.B2i32(ch == aK)|base.B2i32(aJ == aK) != 0 {
		goto ak
	}
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cu = m.G1
	if cu == 1 {
		aa = A
		ab = V
		ac = g
		ad = U
		ae = z
		af = k
		ag = T
		ah = B
		ai = 2
		goto b
	}
	goto J
ae:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	W = b4
	X = b5
	D = b6
	aI = b7
	goto af
an:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = W
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Z
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	goto f
ag:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aJ = ce
	goto ah
ai:
	cg = m.G0
	Y = cg - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = D
	Z = Y
	goto aj
ak:
	m.StepsLeft = c - 1
	ci = Fn7440(m, W, X, D)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto an
	}
	goto al
am:
	m.G0 = Z + 16
	goto f
K:
	aL = U - 1
	if aL != 0 {
		A = A + 4
		aE = V
		U = aL
		aF = B
		goto F
	}
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 60
	goto d
M:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(i))) = cy
	goto a
N:
	m.G0 = b - -64
	m.StepsLeft = c
	return base.B2i32(k == 0)
}
func Fn6764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cf, cg, ch, ci, cj, B, ck, cl, cm, cn, co, cp, h, U, l int32
	var a4, a5, a6, cq, cr, cs, ct, cu, cv, cw, n, cx, cy, a7, a8, cz int32
	var V, o, C, cA, a9, cB, cC, au, cD, ba, cE, bb, W, av, cF, J int32
	var cG, X, cH, aw, K, cI, ax, bc, cJ, cK, ay, bd, cL, cM, az, be int32
	var cN, cO, bf, Y, cP, aA, q, cQ, bg, bh, cR, cS, i, bi, j, cT int32
	var bj, L, bk, bl, N, cU, bm, O, bn, bo, P, cV, aB, Q, bp, bq int32
	var R, cW, br, bs, e, f, p, cX, Z, aC, cY, bt, bu, bv, bw, aD int32
	var aE, aa, D, E, ab, bx, cZ, by, bz, bA, k, g, ac, ad, c0, c1 int32
	var aF, c2, bB, bC, bD, bE, c3, aG, c4, bF, c5, bG, bH, bI, aH, c6 int32
	var c7, bJ, c8, ae, c9, bK, aI, da, db, dc, bL, F, af, dd, de, df int32
	var dg, ag, S, dh, bM, di, dj, dk, dl, dm, aJ, dn, do, dp, r, s int32
	var bN, dq, dr, ds, dt, du, dv, dw, ah, dx, bO, G, dy, ai, aK, dz int32
	var bP, dA, dB, c, dC, bQ, dD, dE, bR, dF, dG, aj, dH, dI, bS, dJ int32
	var bT, aL, dK, dL, bU, dM, aM, dN, bV, bW, dO, dP, dQ, bX, ak, dR int32
	var aN, aO, aP, aQ, dS, dT, dU, dV, dW, dX, aR, dY, dZ, d0, bY, d1 int32
	var al, d2, am, d3, d4, d5, aS, t, an, ao, d6, d7, ap, d8, bZ, d9 int32
	var ea, eb, ec, ed, aT, ee, ef, eg, u, v, b0, eh, ei, ej, ek, el int32
	var em, en, aq, eo, b1, H, ep, ar, aU, eq, b2, er, es, d, et, b3 int32
	var eu, ev, b4, ew, ex, as, ey, ez, b5, eA, b6, aV, eB, eC, b7, eD int32
	var aW, eE, b8, b9, eF, eG, eH, ca, at, eI, aX, aY, aZ, a0, eJ, eK int32
	var eL, eM, eN, eO, a1, eP, eQ, eR, cb, eS, a2, eT, eU, eV, a3, eW int32
	var cc, cd, ce, eX, w, x, y, z, A, eY, eZ, e0, e1, e2, e3, I int32
	var e4, e5, e6 int32
	T = 0
	cf = m.G1
	if cf == 2 {
		goto w
	}
	h = l0
	U = l1
	l = l2
	a4 = T
	a5 = T
	a6 = T
x:
	cq = m.G1
	if cq == 2 {
		goto y
	}
	n = T
z:
	cx = m.G1
	if cx == 0 {
		goto A
	}
	V = a4
	o = a5
	C = a6
B:
	cA = m.G1
	a9 = 0
	if base.B2i32(cA == a9)|base.B2i32(n == a9) != 0 {
		goto C
	}
	au = U
D:
	cD = m.G1
	if cD == 0 {
		goto E
	}
	W = au
	av = V
F:
	cF = m.G1
	if cF == 0 {
		goto G
	}
	J = av
H:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	k = h
	g = W
	ac = J
	ad = C
J:
	c0 = m.G1
	if c0 == 0 {
		goto K
	}
	aH = ac
L:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(n == 1) != 0 {
		goto M
	}
	ae = aH
N:
	c9 = m.G1
	if ae != 0 {
		goto O
	}
	bK = 1
P:
	if bK == 0 {
		F = k
		af = ae
		goto f
	}
	aI = ae
Q:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(n == 2) != 0 {
		goto R
	}
	bL = k
S:
	F = bL
	af = aI
f:
	dd = m.G1
	if dd == 0 {
		goto T
	}
	ag = af
	S = ad
U:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(n == 3) != 0 {
		goto V
	}
	al = ag
W:
	d2 = m.G1
	if d2 == 0 {
		goto X
	}
	am = F
Y:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(n == 4) != 0 {
		goto Z
	}
aa:
	d5 = m.G1
	if d5 == 0 {
		a3 = g
		goto k
	}
	aS = am
	t = g
	an = al
	ao = S
l:
	d6 = m.G1
	if d6 == 0 {
		goto ab
	}
	ap = aS
ac:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(n == 5) != 0 {
		goto ad
	}
	a2 = ap
ae:
	eT = m.G1
	if eT == 0 {
		goto af
	}
ag:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(n == 6) != 0 {
		goto ah
	}
ai:
	a3 = t
k:
	eW = m.G1
	if eW != 0 {
		goto aj
	}
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(cc)
	cd = cc
ak:
	ce = cd
al:
	eX = m.G1
	if eX == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 24
	cj = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(B)))
	cl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(B)+16))
	co = *(*int32)(unsafe.Add(a, uint32(B)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h = ck
	U = cp
	l = cl
	a4 = cm
	a5 = cn
	a6 = co
	goto x
a:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = A
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(I))) = w
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = z
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 24
	m.StepsLeft = b
	return 0
y:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	n = cw
	goto z
A:
	cy = m.G0
	a7 = cy - 32
	m.G0 = a7
	a8 = l + 4
	cz = *(*int32)(unsafe.Add(a, uint32(a8)))
	V = a8
	o = a7
	C = cz
	goto B
C:
	m.StepsLeft = b - 1
	cB = Fn6663(m, U, C)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		w = h
		x = U
		y = V
		z = C
		A = 0
		goto a
	}
	au = cB
	goto D
E:
	ba = 0
	if au == ba {
		ce = ba
		goto al
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	bb = *(*int32)(unsafe.Add(a, uint32(cE+16)))
	W = bb
	av = base.B2i32(bb == 0)
	goto F
G:
	if av != 0 {
		a3 = W
		goto k
	}
	J = base.B2i32(base.B2i32(h&14 == 2)&base.B2i32(174 < uint32(h)) == 0)
	goto H
I:
	if J != 0 {
		aS = h
		t = W
		an = J
		ao = C
		goto l
	}
	X = 0
	cH = m.G0
	aw = cH - 16
	if 174 < uint32(h) {
		goto an
	}
	K = h
ao:
	if K == 0 {
		aA = X
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(cI) <= uint32(K) {
		aA = X
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = ax
	bc = ax + 20
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ax+16))))
	if cJ&1 == 0 {
		goto ap
	}
	ay = bc
aq:
	bd = int32(uint32(K) >> 9)
	cL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(cL) <= uint32(bd) {
		Y = X
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = *(*int32)(unsafe.Add(a, uint32(cM+bd<<2)))
	if az == 0 {
		Y = X
		goto n
	}
	be = az + 20
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(az+16))))
	if cN&1 != 0 {
		goto ar
	}
	cO = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = cO
as:
	Y = bf + K&511<<3 + 8
n:
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = aw + 12
	if Y == 0 {
		goto at
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	aA = cP
m:
	q = aA
au:
	cQ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(cQ+16)))
	if q == 0 {
		aS = q
		t = bg
		an = J
		ao = C
		goto l
	}
	bh = q + 16
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if cR&32 != 0 {
		goto av
	}
	i = bh
aw:
	bi = 0
	j = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if i&3 == bi {
		goto o
	}
	if j == 0 {
		goto o
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cT == 0 {
		goto ax
	}
	bj = 1
	L = j - bj
	bk = 0
	bl = base.B2i32(L != bk)
	N = i + bj
	if N&3 == bk {
		e = N
		f = L
		p = bl
		goto b
	}
	if L == 0 {
		e = N
		f = L
		p = bl
		goto b
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cU == 0 {
		D = N
		E = L
		goto c
	}
	bm = 2
	O = j - bm
	bn = 0
	bo = base.B2i32(O != bn)
	P = i + bm
	if P&3 == bn {
		e = P
		f = O
		p = bo
		goto b
	}
	if O == 0 {
		e = P
		f = O
		p = bo
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cV == 0 {
		D = P
		E = O
		goto c
	}
	aB = 3
	Q = j - aB
	bp = 0
	bq = base.B2i32(Q != bp)
	R = i + aB
	if R&aB == bp {
		e = R
		f = Q
		p = bq
		goto b
	}
	if Q == 0 {
		e = R
		f = Q
		p = bq
		goto b
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cW == 0 {
		D = R
		E = Q
		goto c
	}
	br = 4
	bs = j - br
	e = i + br
	f = bs
	p = base.B2i32(bs != 0)
b:
	if p == 0 {
		goto p
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cX == 0 {
		aE = e
		aa = f
		goto q
	}
	if uint32(f) < 4 {
		aE = e
		aa = f
		goto q
	}
	Z = e
	aC = f
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Z)))
	bt = cY ^ 0
	bu = -2139062144
	if (16843008-bt|bt)&bu != bu {
		D = Z
		E = aC
		goto c
	}
	bv = 4
	bw = Z + bv
	aD = aC - bv
	if 3 < uint32(aD) {
		Z = bw
		aC = aD
		goto ay
	}
	aE = bw
	aa = aD
q:
	if aa == 0 {
		goto p
	}
	D = aE
	E = aa
c:
	ab = D
	bx = E
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 0 == cZ {
		goto aA
	}
	by = 1
	bz = bx - by
	if bz != 0 {
		ab = ab + by
		bx = bz
		goto az
	}
p:
	bA = 0
aB:
	k = q
	g = bg
	ac = bA
	ad = j
	goto J
an:
	K = int32(uint32(h) >> 4)
	goto ao
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(bc)))
	ay = cK
	goto aq
ar:
	bf = be
	goto as
at:
	q = 0
	goto au
av:
	cS = *(*int32)(unsafe.Add(a, uint32(bh)))
	i = cS
	goto aw
o:
	e = i
	f = j
	p = base.B2i32(j != bi)
	goto b
ax:
	D = i
	E = j
	goto c
aA:
	bA = ab
	goto aB
K:
	if ac != 0 {
		aI = ac
		goto Q
	}
	c1 = m.G0
	aF = c1 - 16
	m.G0 = aF
	c2 = *(*int32)(unsafe.Add(a, _consts[72]))
	bB = *(*int32)(unsafe.Add(a, _consts[49]))
	if bB != 0 {
		aG = bB
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bC
	bD = 0
	bE = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	if bE == bD {
		aG = bD
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	aG = c3
r:
	c4 = *(*int32)(unsafe.Add(a, uint32(c2+44)))
	m.G0 = aF + 16
	bF = base.B2i32(c4 == aG)
	if bF == 0 {
		goto aC
	}
	bI = bF
aD:
	aH = bI
	goto L
aC:
	c5 = base.B2i32(g == 0)
	if g == 0 {
		F = k
		af = c5
		goto f
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g+17))))
	bH = base.B2i32(bG != 1)
	if bG != 1 {
		F = k
		af = bH
		goto f
	}
	bI = bH
	goto aD
M:
	m.StepsLeft = b - 1
	c7 = Fn7542(m, k)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	c8 = m.G1
	if c8 == bJ {
		w = k
		x = g
		y = aH
		z = ad
		A = bJ
		goto a
	}
	ae = c7
	goto N
O:
	bK = c9
	goto P
R:
	m.StepsLeft = b - 1
	db = Fn7659(m, k)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		w = k
		x = g
		y = aI
		z = ad
		A = 2
		goto a
	}
	bL = db
	goto S
T:
	de = *(*int32)(unsafe.Add(a, uint32(l+4)))
	df = *(*int32)(unsafe.Add(a, uint32(de+16)))
	dg = *(*int32)(unsafe.Add(a, uint32(l+8)))
	ag = dg
	S = df
	goto U
V:
	bM = 0
	di = m.G1
	if di == 2 {
		goto aE
	}
	r = ag
	s = S
	bN = bM
aF:
	dq = m.G1
	if dq == 2 {
		goto aG
	}
	ah = bM
aH:
	dx = m.G1
	if dx == 0 {
		goto aI
	}
	ai = r
	aK = bN
aJ:
	dz = m.G1
	bP = 0
	if base.B2i32(dz == bP)|base.B2i32(ah == bP) != 0 {
		goto aK
	}
	c = ai
aL:
	dC = m.G1
	if dC == 0 {
		goto aM
	}
	aj = aK
aN:
	dH = m.G1
	if dH == 0 {
		goto aO
	}
	aL = s
aP:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(ah == 1) != 0 {
		goto aQ
	}
	aM = aL
aR:
	dN = m.G1
	if aM != 0 {
		goto aS
	}
	bV = 1
aT:
	if bV == 0 {
		ak = c
		goto g
	}
	bW = aM
aU:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ah == 2) != 0 {
		goto aV
	}
	bX = c
aW:
	ak = bX
g:
	dR = m.G1
	if dR == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d1 = m.G1
	if d1 == 1 {
		w = F
		x = g
		y = ag
		z = S
		A = 3
		goto a
	}
	al = bY
	goto W
aE:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	do = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	r = dn
	s = dp
	bN = do
	goto aF
h:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = aQ
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aP
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	bY = 0
	goto s
aG:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ah = dw
	goto aH
aI:
	if r == 0 {
		goto t
	}
	if r&3 != 0 {
		goto t
	}
	G = r + 4
d:
	dy = *(*int32)(unsafe.Add(a, uint32(G)))
	ai = dy
	aK = G
	goto aJ
t:
	switch r {
	case 0:
		G = 18725124
		goto d
	default:
	case 2:
		goto aY
	case 6:
		goto aZ
	}
	if r&1 != 0 {
		goto a0
	}
	bO = 18726620
a1:
	G = bO
	goto d
aZ:
	G = 18725120
	goto d
aY:
	G = 18725116
	goto d
a0:
	bO = 18725052
	goto a1
aK:
	m.StepsLeft = b - 1
	dA = Fn8438(m, ai)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		aN = ai
		aO = s
		aP = aK
		aQ = 0
		goto h
	}
	c = dA
	goto aL
aM:
	bQ = c + 16
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dD&32 != 0 {
		goto a2
	}
	bR = bQ
a3:
	dF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	dG = Fn9830(m, bR, 0, dF)
	a = m.M
	b = m.StepsLeft
	aj = dG
	goto aN
a2:
	dE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = dE
	goto a3
aO:
	if aj != 0 {
		bW = s
		goto aU
	}
	m.StepsLeft = b - 1
	dI = Fn9084(m)
	a = m.M
	b = m.StepsLeft
	if dI == 0 {
		goto a4
	}
	bT = s
a5:
	aL = bT
	goto aP
a4:
	if s == 0 {
		ak = c
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(s+17))))
	dJ = base.B2i32(bS != 1)
	if bS != 1 {
		ak = c
		goto g
	}
	bT = dJ
	goto a5
aQ:
	m.StepsLeft = b - 1
	dL = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dM = m.G1
	if dM == bU {
		aN = c
		aO = aL
		aP = aj
		aQ = bU
		goto h
	}
	aM = dL
	goto aR
aS:
	bV = dN
	goto aT
aV:
	m.StepsLeft = b - 1
	dP = Fn7659(m, c)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		aN = c
		aO = bW
		aP = aj
		aQ = 2
		goto h
	}
	bX = dP
	goto aW
aX:
	bY = ak
	goto s
X:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = F
	am = o + 16
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn6657(m, g, 16995917, am)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		w = am
		x = g
		y = al
		z = S
		A = 4
		goto a
	}
	goto aa
ab:
	d7 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	ap = d7
	goto ac
ad:
	bZ = 0
	d9 = m.G1
	if d9 == 2 {
		goto a6
	}
	u = ap
	v = t
	b0 = bZ
a7:
	eh = m.G1
	if eh == 2 {
		goto a8
	}
	aq = bZ
a9:
	eo = m.G1
	if eo == 0 {
		goto ba
	}
	ar = u
	aU = b0
bb:
	eq = m.G1
	b2 = 0
	if base.B2i32(eq == b2)|base.B2i32(aq == b2) != 0 {
		goto bc
	}
	d = ar
bd:
	et = m.G1
	if et == 0 {
		goto be
	}
	as = aU
bf:
	ey = m.G1
	if ey == 0 {
		goto bg
	}
	aV = v
bh:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(aq == 1) != 0 {
		goto bi
	}
	aW = aV
bj:
	eE = m.G1
	if aW != 0 {
		goto bk
	}
	b8 = 1
bl:
	if b8 == 0 {
		at = d
		goto i
	}
	b9 = aW
bm:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(aq == 2) != 0 {
		goto bn
	}
	ca = d
bo:
	at = ca
i:
	eI = m.G1
	if eI == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eS = m.G1
	if eS == 1 {
		w = ap
		x = t
		y = an
		z = ao
		A = 5
		goto a
	}
	a2 = cb
	goto ae
a6:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(aT)))
	ef = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	u = ee
	v = eg
	b0 = ef
	goto a7
j:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = a0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aX
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = aZ
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 12
	cb = 0
	goto u
a8:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	aq = en
	goto a9
ba:
	if u == 0 {
		goto v
	}
	if u&3 != 0 {
		goto v
	}
	H = u + 4
e:
	ep = *(*int32)(unsafe.Add(a, uint32(H)))
	ar = ep
	aU = H
	goto bb
v:
	switch u {
	case 0:
		H = 18725124
		goto e
	default:
	case 2:
		goto bq
	case 6:
		goto br
	}
	if u&1 != 0 {
		goto bs
	}
	b1 = 18726620
bt:
	H = b1
	goto e
br:
	H = 18725120
	goto e
bq:
	H = 18725116
	goto e
bs:
	b1 = 18725052
	goto bt
bc:
	m.StepsLeft = b - 1
	er = Fn8438(m, ar)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		aX = ar
		aY = v
		aZ = aU
		a0 = 0
		goto j
	}
	d = er
	goto bd
be:
	b3 = d + 16
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eu&32 != 0 {
		goto bu
	}
	b4 = b3
bv:
	ew = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	ex = Fn9830(m, b4, 0, ew)
	a = m.M
	b = m.StepsLeft
	as = ex
	goto bf
bu:
	ev = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = ev
	goto bv
bg:
	if as != 0 {
		b9 = v
		goto bm
	}
	m.StepsLeft = b - 1
	ez = Fn9084(m)
	a = m.M
	b = m.StepsLeft
	if ez == 0 {
		goto bw
	}
	b6 = v
bx:
	aV = b6
	goto bh
bw:
	if v == 0 {
		at = d
		goto i
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(v+17))))
	eA = base.B2i32(b5 != 1)
	if b5 != 1 {
		at = d
		goto i
	}
	b6 = eA
	goto bx
bi:
	m.StepsLeft = b - 1
	eC = Fn7542(m, d)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eD = m.G1
	if eD == b7 {
		aX = d
		aY = aV
		aZ = as
		a0 = b7
		goto j
	}
	aW = eC
	goto bj
bk:
	b8 = eE
	goto bl
bn:
	m.StepsLeft = b - 1
	eG = Fn7659(m, d)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		aX = d
		aY = b9
		aZ = as
		a0 = 2
		goto j
	}
	ca = eG
	goto bo
bp:
	cb = at
	goto u
af:
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn6657(m, t, 16995953, o)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		w = a2
		x = t
		y = an
		z = ao
		A = 6
		goto a
	}
	goto ai
aj:
	cd = a3
	goto ak
am:
	m.G0 = o + 32
	m.StepsLeft = b
	return ce
}
func Fn6819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aH, aI, aJ, aK, aL, c, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, g, Q, R, i, v, ag, S, ah, ai, w, aj, x, aY int32
	var aZ, a0, a1, a2, a3, a4, p, a5, a6, q, r, y, h, s, a7, ak int32
	var a8, a9, z, ba, al, bb, bc, am, an, l, T, A, e, j, B, bd int32
	var ao, ap, U, be, bf, aq, bg, ar, k, bh, C, n, bi, D, bj, bk int32
	var bl, bm, as, at, bn, au, t, u, bo, V, o, av, aw, E, ax, F int32
	var W, X, ay, az, aA, Y, Z, aa, ab, ac, ad, G, bp, ae, aB, aC int32
	var aD, aE, aF, aG, bq, br, af, bs, bt, bu, H, I, J, K, L, N int32
	var O, P, bv, bw, bx, by, bz, bA, d, bB, bC, bD int32
	f = 0
	aH = m.G1
	if aH == 2 {
		goto e
	}
	g = l0
	Q = l1
	R = l2
	i = l3
	v = l4
	ag = f
	S = f
	ah = f
	ai = f
	w = f
	aj = f
	x = f
f:
	aY = m.G1
	if aY == 2 {
		goto g
	}
	p = f
h:
	a5 = m.G1
	if a5 == 0 {
		goto i
	}
	r = ag
	y = ah
	h = ai
	s = aj
j:
	a7 = m.G1
	ak = 0
	if base.B2i32(a7 == ak)|base.B2i32(p == ak) != 0 {
		goto k
	}
	z = y
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	l = r
	T = S
	A = z
	e = w
	j = s
	B = x
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	U = T
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	ar = U
r:
	k = ar
b:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	C = l
	n = B
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	D = A
v:
	bj = m.G1
	if bj|D != 0 {
		goto w
	}
	at = e >> 1
x:
	bn = m.G1
	if bn != 0 {
		goto y
	}
	au = j
z:
	t = at
	u = au
A:
	bo = m.G1
	if bo != 0 {
		goto B
	}
	if k < 0 {
		goto C
	}
	o = k
D:
	av = 0
	aw = t>>31&i + t
	E = base.B2i32(u == av)&base.B2i32(aw != 2147483647) + aw
	if v&-3 == av {
		goto E
	}
	F = E
F:
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	if o < F {
		goto G
	}
	W = 0
H:
	*(*int32)(unsafe.Add(a, uint32(R))) = W
	Y = W
	Z = F
	aa = u
	ab = e
	ac = j
	ad = n
	G = 6
c:
	bp = m.G1
	if bp == 0 {
		goto I
	}
	ae = Y
	aB = Z
	aC = G
	aD = aa
	aE = ab
	aF = ac
	aG = ad
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	af = ae
L:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(p == 3) != 0 {
		goto M
	}
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 48
	aL = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aM
	Q = aX
	R = aN
	i = aO
	v = aP
	ag = aQ
	S = aR
	ah = aS
	ai = aT
	w = aU
	aj = aV
	x = aW
	goto f
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = P
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = O
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 48
	m.StepsLeft = b
	return 0
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	p = a4
	goto h
i:
	a6 = m.G0
	q = a6 - 16
	m.G0 = q
	r = q + 4
	y = q + 12
	h = q
	s = q + 8
	goto j
k:
	m.StepsLeft = b - 1
	a8 = Fn6817(m, g, y, s, r)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		H = g
		I = r
		J = S
		K = y
		L = w
		N = s
		O = x
		P = 0
		goto a
	}
	z = a8
	goto l
m:
	al = 0
	if z == al {
		Y = g
		Z = r
		aa = z
		ab = w
		ac = s
		ad = x
		G = al
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = 0
	l = am
	T = an
	A = an
	e = bc
	j = bb
	B = base.B2i32(am == 2)
	goto n
o:
	if B != 0 {
		k = T
		goto b
	}
	ao = 0
	ap = base.B2i32(l&1 == ao)
	if ap != ao {
		U = ap
		goto p
	}
	k = l >> 1
	goto b
q:
	m.StepsLeft = b - 1
	bf = Fn5901(m, l)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bg = m.G1
	if bg == aq {
		H = g
		I = l
		J = U
		K = A
		L = e
		N = j
		O = B
		P = aq
		goto a
	}
	ar = bf
	goto r
s:
	C = -1
	n = base.B2i32(e == 2)
	goto t
u:
	if n != 0 {
		t = C
		u = A
		goto A
	}
	D = base.B2i32(e&1 == 0)
	goto v
w:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(p == 2) != 0 {
		goto P
	}
	as = C
Q:
	at = as
	goto x
P:
	m.StepsLeft = b - 1
	bl = Fn5901(m, e)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		H = g
		I = C
		J = k
		K = D
		L = e
		N = j
		O = n
		P = 2
		goto a
	}
	as = bl
	goto Q
y:
	au = D
	goto z
B:
	az = t
	aA = k
R:
	Y = g
	Z = az
	aa = u
	ab = e
	ac = j
	ad = n
	G = aA
	goto c
d:
	if v != 0 {
		ae = g
		aB = X
		aC = ay
		aD = u
		aE = e
		aF = j
		aG = n
		goto J
	}
	az = X
	aA = 2
	goto R
C:
	V = i + k
	if V < 0 {
		X = t
		ay = V
		goto d
	}
	o = V
	goto D
E:
	if i < o {
		X = E
		ay = o
		goto d
	}
	if E < i {
		goto S
	}
	ax = i
T:
	F = ax
	goto F
S:
	ax = E
	goto T
G:
	W = F - o
	goto H
I:
	m.G0 = h + 16
	m.StepsLeft = b
	return G
K:
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	br = *(*int32)(unsafe.Add(a, _consts[80]))
	af = br
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, af, 16884315, h)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		H = af
		I = aB
		J = aC
		K = aD
		L = aE
		N = aF
		O = aG
		P = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6902(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bD, bE, bF, bG, bH, u, bI, bJ, bK, bL, bM, f, d, ax, r int32
	var ay, bN, bO, bP, bQ, bR, bS, bT, h, bU, bV, az, A, B, bW, bX int32
	var aA, aB, aC, X, Y, bY, aD, bZ, b0, aE, j, Z, b1, C, b2, b3 int32
	var aF, aG, aH, aa, ab, b4, b5, aI, b6, aJ, e, ac, b7, ad, b8, aK int32
	var b9, ae, aL, D, ca, aM, cb, cc, cd, ce, cf, aN, cg, ch, v, aO int32
	var ci, cj, ck, cl, cm, cn, co, af, cp, E, cq, aP, aQ, aR, aS, aT int32
	var ag, F, cr, aU, cs, ct, ah, cu, G, aV, cv, cw, aW, cx, aX, cy int32
	var aY, aZ, a0, cz, cA, cB, cC, cD, cE, a1, cF, cG, cH, H, cI, ai int32
	var cJ, a2, cK, cL, cM, cN, cO, a3, cP, cQ, w, a4, cR, cS, cT, cU int32
	var cV, cW, cX, aj, cY, I, cZ, a5, a6, a7, a8, a9, ak, J, c0, ba int32
	var c1, c2, al, c3, K, bb, c4, c5, bc, c6, bd, c7, be, bf, bg, c8 int32
	var c9, da, db, dc, dd, bh, de, df, dg, L, dh, bi, i, g, am, di int32
	var dj, bj, N, O, dk, an, dl, dm, dn, do, dp, s, dq, dr, ds, dt int32
	var du, dv, ao, P, Q, R, bk, bl, dw, dx, dy, dz, dA, dB, dC, ap int32
	var dD, dE, aq, bm, dF, dG, dH, S, T, ar, dI, bn, bo, dJ, dK, k int32
	var dL, dM, bp, U, V, as, dN, bq, br, bs, dO, bt, bu, bv, bw, dP int32
	var bx, dQ, dR, by, bz, bA, bB, dS, dT, dU, dV, dW, dX, t, dY, dZ int32
	var d0, bC, d1, c, d2, x, d3, d4, d5, d6, W, d7, at, au, d8, d9 int32
	var av, ea, aw, eb, ec, ed, ee, ef, l, n, o, p, q, eg, eh, ei int32
	var ej, ek, el, y, em, en, eo int32
	z = 0
	bD = m.G1
	if bD == 2 {
		goto q
	}
	f = l0
	d = l1
	ax = z
	r = z
	ay = z
r:
	bN = m.G1
	if bN == 2 {
		goto s
	}
	h = z
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	A = ax
	B = ay
v:
	bW = m.G1
	if bW == 0 {
		goto w
	}
	Y = A
x:
	bY = m.G1
	aD = 0
	if base.B2i32(bY == aD)|base.B2i32(h == aD) != 0 {
		goto y
	}
	aE = f
z:
	j = aE
	Z = Y
g:
	b1 = m.G1
	if b1 != 0 {
		goto A
	}
	C = d & 1
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	ab = C
D:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	aJ = d
F:
	e = aJ
	ac = ab
h:
	b7 = m.G1
	if b7 != 0 {
		goto G
	}
	ad = base.B2i32(e&1 == 0)
H:
	b8 = m.G1
	if b8 == 0 {
		goto I
	}
	D = ad
J:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	ai = j
L:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	bi = e
N:
	i = ai
	g = bi
	am = D
i:
	di = m.G1
	if di == 0 {
		goto O
	}
	N = am
	O = r
P:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	c = N
R:
	d2 = m.G1
	if d2 == 0 {
		goto S
	}
	x = O
T:
	d3 = m.G1
	if d3 == 0 {
		goto U
	}
V:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
e:
	d6 = m.G1
	if d6 == 0 {
		goto X
	}
	W = i
Y:
	d7 = m.G1
	if d7 == 0 {
		goto Z
	}
	au = W
aa:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 6) != 0 {
		goto ab
	}
ac:
	av = au
j:
	ea = m.G1
	if ea != 0 {
		goto ad
	}
	aw = base.B2i32(c == 0)
ae:
	eb = m.G1
	if eb == 0 {
		goto af
	}
ag:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(h == 7) != 0 {
		goto ah
	}
b:
	ef = m.G1
	if ef == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = bI
	d = bM
	ax = bJ
	r = bK
	ay = bL
	goto r
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = q
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = B
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 20
	m.StepsLeft = b
	return 0
s:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	h = bT
	goto t
u:
	bV = m.G0
	az = bV - 16
	m.G0 = az
	A = f & 1
	B = az
	goto v
w:
	if A != 0 {
		j = f
		Z = A
		goto g
	}
	bX = base.B2i32(f == 0)
	if f == 0 {
		X = bX
		goto k
	}
	aA = f & 2
	if aA != 0 {
		X = aA
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = base.B2i32(aB&31 == 10)
	if aB&31 == 10 {
		j = f
		Z = aC
		goto g
	}
	X = aC
k:
	Y = X
	goto x
y:
	m.StepsLeft = b - 1
	bZ = Fn6098(m, f)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		l = f
		n = d
		o = Y
		p = r
		q = 0
		goto a
	}
	aE = bZ
	goto z
A:
	C = Z
	goto B
C:
	if C != 0 {
		e = d
		ac = C
		goto h
	}
	b3 = base.B2i32(d == 0)
	if d == 0 {
		aa = b3
		goto l
	}
	aF = d & 2
	if aF != 0 {
		aa = aF
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = base.B2i32(aG&31 == 10)
	if aG&31 == 10 {
		e = d
		ac = aH
		goto h
	}
	aa = aH
l:
	ab = aa
	goto D
E:
	m.StepsLeft = b - 1
	b5 = Fn6098(m, d)
	a = m.M
	b = m.StepsLeft
	aI = 1
	b6 = m.G1
	if b6 == aI {
		l = j
		n = d
		o = ab
		p = r
		q = aI
		goto a
	}
	aJ = b5
	goto F
G:
	ad = ac
	goto H
I:
	if ad == 0 {
		goto aj
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ae = b9 & 32
	if ae != 0 {
		i = j
		g = e
		am = ae
		goto i
	}
	aL = ae
ak:
	D = aL
	goto J
aj:
	aK = base.B2i32(e < 0)
	if e < 0 {
		aL = aK
		goto ak
	}
	i = j
	g = e
	am = aK
	goto i
K:
	aM = 0
	cb = m.G1
	if cb == 2 {
		goto al
	}
	v = j
	aO = aM
am:
	ci = m.G1
	if ci == 2 {
		goto an
	}
	af = aM
ao:
	cp = m.G1
	if cp != 0 {
		goto ap
	}
	E = base.B2i32(v&1 == 0)
aq:
	cq = m.G1
	if cq == 0 {
		goto ar
	}
	ag = v
	F = E
as:
	cr = m.G1
	aU = 0
	if base.B2i32(cr == aU)|base.B2i32(af == aU) != 0 {
		goto at
	}
	ah = ag
au:
	cu = m.G1
	if cu == 0 {
		goto av
	}
	G = ah
	aV = F
aw:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(af == 1) != 0 {
		goto ax
	}
	aX = G
ay:
	cy = m.G1
	if cy == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cI = m.G1
	if cI == 1 {
		l = j
		n = e
		o = D
		p = r
		q = 2
		goto a
	}
	ai = H
	goto L
al:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aN)))
	ch = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	v = cg
	aO = ch
	goto am
m:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aY
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	H = 0
	goto c
an:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	af = co
	goto ao
ap:
	E = aO
	goto aq
ar:
	if E != 0 {
		G = v
		aV = E
		goto aw
	}
	aP = 0
	aQ = v >> 1
	aR = aP - aQ
	aS = base.B2i32(aQ == -1073741824)
	if aS != aP {
		ag = aS
		F = aR
		goto as
	}
	aT = 1
	H = aR<<(uint(aT)%32) | aT
	goto c
at:
	m.StepsLeft = b - 1
	cs = Fn3269(m, F)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		aY = ag
		aZ = F
		a0 = 0
		goto m
	}
	ah = cs
	goto au
av:
	H = ah
	goto c
ax:
	m.StepsLeft = b - 1
	cw = Fn3308(m, G)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cx = m.G1
	if cx == aW {
		aY = G
		aZ = aV
		a0 = aW
		goto m
	}
	aX = cw
	goto ay
az:
	H = aX
	goto c
M:
	a2 = 0
	cK = m.G1
	if cK == 2 {
		goto aA
	}
	w = e
	a4 = a2
aB:
	cR = m.G1
	if cR == 2 {
		goto aC
	}
	aj = a2
aD:
	cY = m.G1
	if cY != 0 {
		goto aE
	}
	I = base.B2i32(w&1 == 0)
aF:
	cZ = m.G1
	if cZ == 0 {
		goto aG
	}
	ak = w
	J = I
aH:
	c0 = m.G1
	ba = 0
	if base.B2i32(c0 == ba)|base.B2i32(aj == ba) != 0 {
		goto aI
	}
	al = ak
aJ:
	c3 = m.G1
	if c3 == 0 {
		goto aK
	}
	K = al
	bb = J
aL:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(aj == 1) != 0 {
		goto aM
	}
	bd = K
aN:
	c7 = m.G1
	if c7 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dh = m.G1
	if dh == 1 {
		l = ai
		n = e
		o = D
		p = r
		q = 3
		goto a
	}
	bi = L
	goto N
aA:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(a3)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	w = cP
	a4 = cQ
	goto aB
n:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bg
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = be
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bf
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	L = 0
	goto d
aC:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aj = cX
	goto aD
aE:
	I = a4
	goto aF
aG:
	if I != 0 {
		K = w
		bb = I
		goto aL
	}
	a5 = 0
	a6 = w >> 1
	a7 = a5 - a6
	a8 = base.B2i32(a6 == -1073741824)
	if a8 != a5 {
		ak = a8
		J = a7
		goto aH
	}
	a9 = 1
	L = a7<<(uint(a9)%32) | a9
	goto d
aI:
	m.StepsLeft = b - 1
	c1 = Fn3269(m, J)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		be = ak
		bf = J
		bg = 0
		goto n
	}
	al = c1
	goto aJ
aK:
	L = al
	goto d
aM:
	m.StepsLeft = b - 1
	c5 = Fn3308(m, K)
	a = m.M
	b = m.StepsLeft
	bc = 1
	c6 = m.G1
	if c6 == bc {
		be = K
		bf = bb
		bg = bc
		goto n
	}
	bd = c5
	goto aN
aO:
	L = bd
	goto d
O:
	dj = *(*int32)(unsafe.Add(a, _consts[87]))
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bj
	N = dj
	O = bj
	goto P
Q:
	an = 0
	dl = m.G1
	if dl == 2 {
		goto aP
	}
	ao = O
	P = N
	Q = 15
	R = 20
	bk = an
	bl = an
aQ:
	dw = m.G1
	if dw == 2 {
		goto aR
	}
	ap = an
aS:
	dD = m.G1
	if dD == 0 {
		goto aT
	}
	S = ao
	T = bk
	ar = bl
aU:
	dI = m.G1
	bn = 0
	if base.B2i32(dI == bn)|base.B2i32(ap == bn) != 0 {
		goto aV
	}
	k = S
aW:
	dL = m.G1
	dM = m.G1
	if dM != 0 {
		goto aX
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if k&3 != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if U&31 != 26 {
		goto f
	}
	if U&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U & -131078
	br = U
	bs = bp
aY:
	dO = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	bt = br
	bu = bs
	bv = base.B2i32(dO&64 == 0)
aZ:
	if bv != 0 {
		goto a0
	}
	bw = 1
a1:
	if bw != 0 {
		goto a2
	}
a3:
	dR = m.G1
	if dR == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d1 = m.G1
	if d1 == 1 {
		l = i
		n = g
		o = N
		p = O
		q = 4
		goto a
	}
	c = bC
	goto R
aP:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 24
	dp = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(s)))
	dr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(s)+16))
	du = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ao = dq
	P = dv
	Q = dr
	R = ds
	bk = dt
	bl = du
	goto aQ
p:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bB
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ar
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 24
	bC = 0
	goto o
aR:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	ap = dC
	goto aS
aT:
	dE = m.G0
	aq = dE - 16
	m.G0 = aq
	bm = 12
	dF = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+bm)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+328)))
	S = dH
	T = aq
	ar = aq + bm
	goto aU
aV:
	bo = 1
	m.StepsLeft = b - 1
	dJ = Fn4460(m, S, P, Q, bo, R, ar)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bo {
		by = S
		bz = Q
		bA = R
		bB = 0
		goto p
	}
	k = dJ
	goto aW
aX:
	bt = Q
	bu = R
	bv = P
	goto aZ
f:
	V = int32(uint32(bp-12) >> 2)
	as = 127
	dN = base.B2i32(uint32(V) < uint32(as))
	if uint32(V) < uint32(as) {
		goto a5
	}
	bq = as
a6:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bq<<19 | 1610612736
	br = dN
	bs = V
	goto aY
a5:
	bq = V
	goto a6
a0:
	bw = dL
	goto a1
a2:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(ap == 1) != 0 {
		goto a7
	}
a8:
	goto a3
a7:
	m.StepsLeft = b - 1
	Fn4461(m, k)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dQ = m.G1
	if dQ == bx {
		by = k
		bz = bt
		bA = bu
		bB = bx
		goto p
	}
	goto a8
a4:
	m.G0 = T + 16
	bC = k
	goto o
S:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i
	x = base.B2i32(i == 0)
	goto T
U:
	if x != 0 {
		goto e
	}
	if i&3 != 0 {
		goto e
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn4467(m, c, i)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		l = i
		n = g
		o = c
		p = x
		q = 5
		goto a
	}
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = g
	W = base.B2i32(g == 0)
	goto Y
Z:
	if W != 0 {
		av = W
		goto j
	}
	at = g & 3
	if at != 0 {
		av = at
		goto j
	}
	au = at
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4467(m, c, g)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		l = au
		n = g
		o = c
		p = x
		q = 6
		goto a
	}
	goto ac
ad:
	aw = av
	goto ae
af:
	if aw != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ec&8 != 0 {
		goto b
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		l = aw
		n = g
		o = c
		p = x
		q = 7
		goto a
	}
	goto b
ai:
	m.G0 = B + 16
	m.StepsLeft = b
	return c
}
func Fn6944(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, bn, bo, bp, bq, br, h, bs, bt, bu, bv, bw, bx, by, i, b int32
	var aE, s, aF, o, aG, bz, bA, bB, bC, bD, bE, bF, t, bG, bH, aH int32
	var aI, aJ, E, u, p, bI, bJ, aK, bK, v, bL, aa, bM, bN, aL, F int32
	var bO, ab, aM, bP, bQ, ac, aN, bR, bS, ad, aO, bT, bU, aP, G, bV int32
	var ae, af, aQ, bW, aR, aS, ag, aT, aU, ah, ai, bX, aV, bY, bZ, aj int32
	var b0, aW, ak, al, b1, b2, H, b3, aX, b4, b5, d, f, am, q, I int32
	var b6, J, b7, aY, b8, b9, an, ca, j, K, k, r, cb, aZ, cc, cd int32
	var ce, cf, cg, w, ch, ci, cj, ck, cl, ao, ap, aq, x, a0, cm, cn int32
	var co, cp, cq, cr, cs, a1, ct, cu, ar, cv, y, g, cw, as, at, cx int32
	var a2, cy, cz, a3, cA, L, a4, a5, cB, a6, z, cC, cD, cE, cF, cG int32
	var cH, cI, A, cJ, cK, cL, a7, cM, e, cN, B, cO, a8, au, N, cP int32
	var a9, ba, cQ, bb, av, cR, cS, cT, aw, ax, ay, az, C, bc, bd, be int32
	var bf, bg, O, P, Q, R, D, cU, bh, cV, cW, cX, cY, cZ, bi, c0 int32
	var c1, aA, bj, c2, c3, c4, c5, c6, c7, c8, bk, c9, da, aB, db, aC int32
	var aD, dc, bl, dd, de, df, dg, dh, di, dj, dk, bm, dl, dm, dn, do int32
	var dp, S, dq, T, U, V, W, X, Y, Z, dr, ds, dt, du, dv, dw int32
	var l, dx, dy, dz int32
	n = 0
	bn = m.G1
	if bn == 2 {
		goto m
	}
	i = l0
	b = l1
	aE = n
	s = n
	aF = n
	o = n
	aG = n
n:
	bz = m.G1
	if bz == 2 {
		goto o
	}
	t = n
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	E = aE
	u = aF
	p = aG
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	ah = i
	ai = E
t:
	bX = m.G1
	aV = 0
	if base.B2i32(bX == aV)|base.B2i32(t == aV) != 0 {
		goto u
	}
	aj = o
v:
	b0 = m.G1
	if b0 == 0 {
		S = aj
		goto c
	}
	aW = ah
	ak = ai
	al = aj
w:
	b1 = m.G1
	if b1 == 0 {
		goto x
	}
	H = aW
y:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	d = H
	f = b
	am = ak
	q = u
	I = al
g:
	b6 = m.G1
	if b6 != 0 {
		goto C
	}
	J = base.B2i32(q == 2)
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	j = J
	K = s
	k = q
	r = I
F:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(t == 2) != 0 {
		goto G
	}
	e = K
H:
	cN = m.G1
	if cN == 0 {
		goto I
	}
	bc = d
	bd = j
	be = e
	bf = k
	bg = r
J:
	O = bc
	P = bd
	Q = be
	R = bf
	D = bg
d:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(t == 3) != 0 {
		goto K
	}
L:
	dp = m.G1
	if dp == 0 {
		goto M
	}
	S = D
c:
	dq = m.G1
	if dq == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 28
	br = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+24))
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = bs
	b = by
	aE = bt
	s = bu
	aF = bv
	o = bw
	aG = bx
	goto n
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = Z
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = p
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 28
	m.StepsLeft = c
	return 0
o:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	t = bF
	goto p
q:
	bH = m.G0
	aH = 16
	aI = bH - aH
	m.G0 = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i+aH)))
	E = base.B2i32(aJ == 0)
	u = aJ
	p = aI
	goto r
s:
	if E != 0 {
		aW = i
		ak = E
		al = o
		goto w
	}
	if b&255 != 14 {
		goto O
	}
P:
	v = 0
	bL = m.G0
	aa = bL - 16
	if b == v {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	if bM&31 != 20 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+16)))
	af = bN
h:
	aQ = i + 16
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	d = i
	f = af
	am = aQ
	q = bW
	I = o
	goto g
f:
	aT = 0
	aU = base.B2i32(b&1 == aT)
	if aU == aT {
		goto Q
	}
	ah = aU
	ai = ag
	goto t
R:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = base.B2i32(aR&31 == 5)
	if aR&31 == 5 {
		d = i
		f = b
		am = aS
		q = u
		I = o
		goto g
	}
	ag = aS
	goto f
O:
	bJ = base.B2i32(b == 0)
	if b == 0 {
		ag = bJ
		goto f
	}
	aK = b & 3
	if aK != 0 {
		ag = aK
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	if bK&31 != 20 {
		goto R
	}
	goto P
e:
	if 44799 < uint32(b) {
		goto S
	}
	aL = 8
T:
	F = int32(uint32(b) >> (uint(aL) % 32))
	if F == 0 {
		ae = v
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(bO) <= uint32(F) {
		ae = v
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ab
	aM = ab + 20
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if bP&1 == 0 {
		goto U
	}
	ac = aM
V:
	aN = int32(uint32(F) >> 9)
	bR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(bR) <= uint32(aN) {
		G = v
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(bS+aN<<2)))
	if ad == 0 {
		G = v
		goto j
	}
	aO = ad + 20
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if bT&1 != 0 {
		goto W
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = bU
X:
	G = aP + F&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aa + 12
	if G == 0 {
		goto Y
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G+4)))
	ae = bV
i:
	af = ae
	goto h
S:
	aL = 12
	goto T
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	ac = bQ
	goto V
W:
	aP = aO
	goto X
Y:
	af = 0
	goto h
Q:
	S = b >> 1
	goto c
u:
	m.StepsLeft = c - 1
	bY = Fn5901(m, b)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		T = ah
		U = b
		V = ai
		W = s
		X = u
		Y = o
		Z = 0
		goto a
	}
	aj = bY
	goto v
x:
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = b2
	goto y
z:
	m.StepsLeft = c - 1
	Fn3993(m, H, 16910062, 0)
	a = m.M
	c = m.StepsLeft
	aX = 1
	b4 = m.G1
	if b4 == aX {
		T = H
		U = b
		V = ak
		W = s
		X = u
		Y = al
		Z = aX
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	J = am
	goto D
E:
	if J != 0 {
		O = d
		P = J
		Q = s
		R = q
		D = I
		goto d
	}
	aY = f + 16
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if b8&32 != 0 {
		goto Z
	}
	an = aY
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(f+12)))
	j = an + ca
	K = an
	k = q + 20
	r = p + 12
	goto F
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	an = b9
	goto aa
G:
	aZ = 0
	cc = m.G1
	if cc == 2 {
		goto ab
	}
	ao = k
	ap = K
	aq = j
	x = r
	a0 = aZ
ac:
	cm = m.G1
	if cm == 2 {
		goto ad
	}
	a1 = aZ
ae:
	ct = m.G1
	if ct == 0 {
		goto af
	}
	y = ao
	g = a0
ag:
	cw = m.G1
	if cw == 0 {
		goto ah
	}
	as = ap
	at = aq
ai:
	cx = m.G1
	a2 = 0
	if base.B2i32(cx == a2)|base.B2i32(a1 == a2) != 0 {
		goto aj
	}
	a3 = y
ak:
	cA = m.G1
	if cA == 0 {
		goto al
	}
	a6 = a3
am:
	z = a6
b:
	cC = m.G1
	if cC == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cM = m.G1
	if cM == 1 {
		T = d
		U = f
		V = j
		W = K
		X = k
		Y = r
		Z = 2
		goto a
	}
	e = a7
	goto H
ab:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ao = ch
	ap = ci
	aq = cj
	x = ck
	a0 = cl
	goto ac
ao:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(A))) = y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = g
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 20
	a7 = 0
	goto k
ad:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	a1 = cs
	goto ae
af:
	cu = m.G0
	ar = cu - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(ao+68)))
	y = cv
	g = ar
	goto ag
ah:
	if y != 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = aq
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = ap
		as = g + 8
		at = g + 4
		goto ai
	}
	z = -217
	goto b
aj:
	m.StepsLeft = c - 1
	cy = Fn7464(m, y, as, at)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto ao
	}
	a3 = cy
	goto ak
al:
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L == 0 {
		goto ap
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	switch a4 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	cB = *(*int32)(unsafe.Add(a, uint32(L+20)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cB
	a6 = a4
	goto am
ap:
	z = -217
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 16
	z = 1
	goto b
aq:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	z = a5
	goto b
an:
	m.G0 = g + 16
	a7 = z
	goto k
I:
	if e < 0 {
		O = d
		P = j
		Q = e
		R = k
		D = r
		goto d
	}
	switch e {
	case 0:
		O = d
		P = j
		Q = e
		R = k
		D = r
		goto d
	case 1:
		goto as
	default:
	}
	B = d + 36
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	au = e
	N = a8 + e<<2 - 4
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cO&8192 != 0 {
		goto au
	}
	a9 = B
av:
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a9+ba<<2)))
	if cQ != -1 {
		aw = B
		ax = B
		ay = au
		az = N
		C = ba
		goto l
	}
	bb = N - 4
	av = au - 1
	if 0 < av {
		au = av
		N = bb
		goto at
	}
	cR = *(*int32)(unsafe.Add(a, uint32(a8+(e-1)<<2)))
	aw = B
	ax = B
	ay = av
	az = bb
	C = cR
l:
	if 0 < C {
		S = C
		goto c
	}
	bc = aw
	bd = ax
	be = ay
	bf = az
	bg = C
	goto J
as:
	cS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aw = d
	ax = j
	ay = e
	az = k
	C = cT
	goto l
au:
	cP = *(*int32)(unsafe.Add(a, uint32(d+44)))
	a9 = cP
	goto av
K:
	bh = 0
	cV = m.G1
	if cV == 2 {
		goto aw
	}
	aA = f
	bj = bh
ax:
	c2 = m.G1
	if c2 == 2 {
		goto ay
	}
	bk = bh
az:
	c9 = m.G1
	if c9 == 0 {
		goto aA
	}
	aC = aA
	aD = bj
aB:
	dc = m.G1
	bl = 0
	if base.B2i32(dc == bl)|base.B2i32(bk == bl) != 0 {
		goto aC
	}
aD:
	de = m.G1
	if de == 0 {
		goto aE
	}
aF:
	do = m.G1
	if do == 1 {
		T = O
		U = f
		V = P
		W = Q
		X = R
		Y = D
		Z = 3
		goto a
	}
	goto L
aw:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aA = c0
	bj = c1
	goto ax
aG:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aC
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = aD
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 8
	goto aF
ay:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bk = c8
	goto az
aA:
	da = m.G0
	aB = da - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	db = *(*int32)(unsafe.Add(a, _consts[88]))
	aC = db
	aD = aB
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn3993(m, aC, 16998016, aD)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = p + 16
	m.StepsLeft = c
	return S
}
func Fn6969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, by, bz, bA, bB, bC, e, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, x, c, v, A, ac, ad, ae, G, af, ag, H, bO, bP, bQ int32
	var bR, bS, bT, bU, h, bV, aD, aE, bW, bX, bY, bZ, b0, aF, b1, b2 int32
	var I, aG, b3, ah, b4, b5, b6, b7, b8, b9, ca, cb, aH, cc, cd, ai int32
	var ce, aI, cf, cg, aj, ch, ci, cj, ck, cl, cm, aJ, cn, co, cp, aK int32
	var cq, d, cr, J, ak, cs, K, ct, aL, L, B, al, cu, aM, cv, N int32
	var cw, cx, cy, cz, cA, O, cB, cC, cD, cE, i, aN, aO, am, cF, cG int32
	var cH, cI, cJ, cK, cL, an, cM, cN, aP, aQ, P, ao, cO, aR, ap, cP int32
	var aS, cQ, cR, aq, cS, aT, cT, cU, cV, cW, aU, Q, ar, as, cX, cY int32
	var aV, cZ, at, c0, c1, aW, aX, aY, aZ, c2, c3, c4, c5, c6, c7, R int32
	var c8, c9, da, a0, a1, db, a2, C, dc, dd, S, T, g, de, a3, df int32
	var dg, dh, a4, j, k, l, di, dj, dk, U, dl, a5, dm, a6, dn, do int32
	var dp, dq, dr, a7, ds, dt, V, a8, du, au, dv, dw, dx, dy, dz, dA int32
	var dB, dC, a9, dD, dE, av, dF, ba, dG, dH, aw, dI, dJ, dK, dL, dM int32
	var dN, bb, dO, dP, dQ, bc, dR, y, dS, dT, bd, be, dU, bf, dV, dW int32
	var dX, dY, dZ, bg, d0, d1, D, bh, d2, d3, d4, d5, d6, d7, d8, bi int32
	var d9, ea, ax, eb, bj, ec, ed, bk, ee, ef, eg, eh, ei, ej, ek, bl int32
	var el, em, en, bm, eo, W, ep, eq, er, es, et, eu, bn, ev, ew, E int32
	var F, ex, ey, ez, eA, eB, eC, eD, ay, eE, bo, eF, bp, bq, eG, eH int32
	var az, eI, X, eJ, eK, aA, eL, eM, br, eN, bs, eO, bt, bu, bv, eP int32
	var eQ, eR, eS, eT, eU, bw, eV, eW, eX, aB, eY, bx, Y, eZ, Z, e0 int32
	var e1, e2, z, e3, aa, aC, e4, e5, ab, e6, n, o, p, q, r, s int32
	var t, u, e7, e8, e9, fa, fb, fc, f, fd, fe, ff int32
	w = 0
	by = m.G1
	if by == 2 {
		goto m
	}
	x = l0
	c = l1
	v = l2
	A = l3
	ac = l4
	ad = l5
	ae = w
	G = w
	af = w
	ag = w
	H = w
n:
	bO = m.G1
	if bO == 2 {
		goto o
	}
	h = w
p:
	bV = m.G1
	aD = 0
	if base.B2i32(bV == aD)|base.B2i32(h == aD) != 0 {
		goto q
	}
	d = ag
r:
	cr = m.G1
	if cr == 0 {
		goto s
	}
	J = ae
	ak = af
t:
	cs = m.G1
	if cs == 0 {
		goto u
	}
	L = J
	B = G
	al = ak
v:
	cu = m.G1
	if B != 0 {
		goto w
	}
	aM = 1
x:
	if aM != 0 {
		goto y
	}
	C = B
z:
	dc = m.G1
	if dc == 0 {
		goto A
	}
	S = L
	T = C
	g = al
b:
	de = m.G1
	if de == 0 {
		goto B
	}
	j = S
	k = T
	l = H
C:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	U = v
E:
	dl = m.G1
	if U != 0 {
		goto F
	}
	a5 = 1
G:
	if a5 == 0 {
		ab = k
		goto c
	}
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	y = U
I:
	dS = m.G1
	dT = m.G1
	if dT != 0 {
		goto J
	}
	bd = base.B2i32(y == d)
K:
	if bd != 0 {
		goto L
	}
	be = 1
M:
	if be != 0 {
		goto N
	}
	Y = c
O:
	eZ = m.G1
	if eZ != 0 {
		goto P
	}
	Z = x + 12
Q:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(h == 6) != 0 {
		goto R
	}
	z = Y
S:
	e3 = m.G1
	if e3 == 0 {
		goto T
	}
	aC = k
U:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 7) != 0 {
		goto V
	}
W:
	ab = aC
c:
	e6 = m.G1
	if e6 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 44
	bC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = bD
	c = bN
	v = bE
	A = bF
	ac = bG
	ad = bH
	ae = bI
	G = bJ
	af = bK
	ag = bL
	H = bM
	goto n
a:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = u
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = t
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 44
	m.StepsLeft = b
	return 0
o:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	h = bU
	goto p
q:
	aE = 0
	bW = m.G1
	if bW == 2 {
		goto Y
	}
	I = c
	aG = aE
Z:
	b3 = m.G1
	if b3 != 0 {
		goto aa
	}
	ah = 0
ab:
	b4 = m.G1
	b5 = m.G1
	if b5 == 2 {
		goto ac
	}
	aH = aE
ad:
	if base.B2i32(b4 == 0)|base.B2i32(aH == 0) != 0 {
		goto ae
	}
	ai = I
af:
	ce = m.G1
	if ce == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cq = m.G1
	if cq == 1 {
		n = c
		o = v
		p = ae
		q = G
		r = af
		s = ag
		t = H
		u = 0
		goto a
	}
	d = aK
	goto r
ah:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ah
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	aK = 0
	goto e
Y:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	I = b1
	aG = b2
	goto Z
aa:
	ah = aG
	goto ab
ac:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aH = cb
	goto ad
ae:
	m.StepsLeft = b - 1
	cc = Fn3568(m, I)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto ah
	}
	ai = cc
	goto af
ag:
	if ai < 0 {
		aj = ah
		goto f
	}
	aI = ai & 16777215
	cf = *(*int32)(unsafe.Add(a, _consts[57]))
	if cf <= aI {
		aj = 0
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aI<<4)+uint32(_consts[58])))
	aj = cg
f:
	aK = aj
	goto e
s:
	J = base.B2i32(v&32 == 0)
	ak = d
	goto t
u:
	if J != 0 {
		S = J
		T = G
		g = ak
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[89]))
	ct = base.B2i32(d == K)
	if d == K {
		S = K
		T = ct
		g = d
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	L = K
	B = aL & 3145728
	al = aL
	goto v
w:
	aM = cu
	goto x
y:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 1) != 0 {
		goto ai
	}
	a2 = B
aj:
	C = a2
	goto z
ai:
	N = 0
	cw = m.G1
	if cw == 2 {
		goto ak
	}
	i = c
	aN = N
	aO = N
	am = N
al:
	cF = m.G1
	if cF == 2 {
		goto am
	}
	an = N
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	P = aN
	ao = aO
ap:
	cO = m.G1
	if P != 0 {
		goto aq
	}
	aR = 1
ar:
	ap = 0
	cP = m.G1
	if base.B2i32(cP == ap)|base.B2i32(an == ap) != 0 {
		goto as
	}
	aS = ap
at:
	if aS != 0 {
		goto au
	}
	aq = ao
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	Q = P
	ar = aq
	as = am
ax:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(an == 1) != 0 {
		goto ay
	}
	at = Q
az:
	c0 = m.G1
	if c0 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = 1
	db = m.G1
	if db == a1 {
		n = c
		o = v
		p = L
		q = B
		r = al
		s = d
		t = H
		u = a1
		goto a
	}
	a2 = a0
	goto aj
ak:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(O)))
	cC = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	i = cB
	aN = cE
	aO = cC
	am = cD
	goto al
h:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aZ
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aY
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	a0 = 0
	goto g
am:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	an = cL
	goto an
ao:
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = 127
	aQ = int32(uint32(cN)>>22) & aP
	P = base.B2i32(aQ != aP)
	ao = aQ
	goto ap
aq:
	aR = cO
	goto ar
as:
	aS = aR
	goto at
au:
	m.StepsLeft = b - 1
	cQ = Fn3568(m, i)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		aW = P
		aX = ao
		aY = am
		aZ = 0
		goto h
	}
	aq = cQ
	goto av
aw:
	aT = i + 16
	m.StepsLeft = b - 1
	cT = Fn3575(m, aq)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if cV&32 != 0 {
		goto aB
	}
	aU = aT
aC:
	Q = aU
	ar = cT
	as = cU
	goto ax
aB:
	cW = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cW
	goto aC
ay:
	m.StepsLeft = b - 1
	cY = Fn7540(m, Q, as, ar)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cZ = m.G1
	if cZ == aV {
		aW = Q
		aX = ar
		aY = as
		aZ = aV
		goto h
	}
	at = cY
	goto az
aA:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c1&-3145729 | at
	a0 = at
	goto g
A:
	dd = base.B2i32(C == 1048576)
	if C == 1048576 {
		S = dd
		T = C
		g = L
		goto b
	}
	base.MemoryCopy(m, A, int32(16788350), int32(70))
	m.StepsLeft = b
	return -1
B:
	a3 = c + 16
	df = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dg&32 != 0 {
		goto aD
	}
	a4 = a3
aE:
	j = a4
	k = -1
	l = df
	goto C
aD:
	dh = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = dh
	goto aE
D:
	m.StepsLeft = b - 1
	dj = Fn6972(m, x, j, l, g, v, A, ac, ad)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		n = c
		o = v
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 2
		goto a
	}
	U = dj
	goto E
F:
	a5 = dl
	goto G
H:
	a6 = 0
	dn = m.G1
	if dn == 2 {
		goto aF
	}
	V = x
	a8 = a6
aG:
	du = m.G1
	if du != 0 {
		goto aH
	}
	au = 0
aI:
	dv = m.G1
	dw = m.G1
	if dw == 2 {
		goto aJ
	}
	a9 = a6
aK:
	if base.B2i32(dv == 0)|base.B2i32(a9 == 0) != 0 {
		goto aL
	}
	av = V
aM:
	dF = m.G1
	if dF == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dR = m.G1
	if dR == 1 {
		n = c
		o = U
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 3
		goto a
	}
	y = bc
	goto I
aO:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = V
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = au
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bc = 0
	goto i
aF:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(a7)))
	dt = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	V = ds
	a8 = dt
	goto aG
aH:
	au = a8
	goto aI
aJ:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	a9 = dC
	goto aK
aL:
	m.StepsLeft = b - 1
	dD = Fn3568(m, V)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aO
	}
	av = dD
	goto aM
aN:
	if av < 0 {
		aw = au
		goto j
	}
	ba = av & 16777215
	dG = *(*int32)(unsafe.Add(a, _consts[57]))
	if dG <= ba {
		aw = 0
		goto j
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[58])))
	aw = dH
j:
	bc = aw
	goto i
J:
	bd = A
	goto K
L:
	be = dS
	goto M
N:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 4) != 0 {
		goto aP
	}
	W = c
aQ:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(h == 5) != 0 {
		goto aR
	}
	bx = W
aS:
	Y = bx
	goto O
aP:
	bf = 0
	dV = m.G1
	if dV == 2 {
		goto aT
	}
	D = c
	bh = bf
aU:
	d2 = m.G1
	if d2 == 2 {
		goto aV
	}
	bi = bf
aW:
	d9 = m.G1
	if d9 == 0 {
		goto aX
	}
	ax = bh
aY:
	eb = m.G1
	bj = 0
	if base.B2i32(eb == bj)|base.B2i32(bi == bj) != 0 {
		goto aZ
	}
	bk = D
a0:
	ee = m.G1
	if ee == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eo = m.G1
	if eo == 1 {
		n = c
		o = y
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 4
		goto a
	}
	W = bm
	goto aQ
aT:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 8
	dZ = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bg)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	D = d0
	bh = d1
	goto aU
a2:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = D
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = ax
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 8
	bm = 0
	goto k
aV:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bi = d8
	goto aW
aX:
	m.StepsLeft = b - 1
	ea = Fn6057(m, D)
	a = m.M
	b = m.StepsLeft
	ax = ea
	goto aY
aZ:
	m.StepsLeft = b - 1
	ec = Fn7557(m, ax, D)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto a2
	}
	bk = ec
	goto a0
a1:
	bm = bk
	goto k
aR:
	eq = m.G1
	if eq == 2 {
		goto a3
	}
	E = W
	F = y
a4:
	ex = m.G1
	if ex == 2 {
		goto a5
	}
	ay = 0
a6:
	eE = m.G1
	if F != 0 {
		goto a7
	}
	bo = 1
a8:
	if bo != 0 {
		goto a9
	}
	X = E
ba:
	eJ = m.G1
	if eJ == 0 {
		goto bb
	}
	aA = F
bc:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(ay == 1) != 0 {
		goto bd
	}
	bs = X
be:
	eO = m.G1
	if eO == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eY = m.G1
	if eY == 1 {
		n = W
		o = y
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 5
		goto a
	}
	bx = aB
	goto aS
a3:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 8
	eu = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(bn)))
	ew = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	E = ev
	F = ew
	goto a4
l:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bv
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bt
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bu
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 8
	aB = 0
	goto d
a5:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ay = eD
	goto a6
a7:
	bo = eE
	goto a8
a9:
	eF = m.G1
	bp = 0
	if base.B2i32(eF == bp)|base.B2i32(ay == bp) != 0 {
		goto bg
	}
	az = E
bh:
	eI = m.G1
	if eI == 0 {
		goto bi
	}
	X = az
	goto ba
bg:
	bq = 0
	m.StepsLeft = b - 1
	eG = Fn3597(m, E, bq)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		bt = E
		bu = F
		bv = bq
		goto l
	}
	az = eG
	goto bh
bi:
	aB = az
	goto d
bb:
	eK = *(*int32)(unsafe.Add(a, uint32(F+68)))
	aA = eK & 16777215
	goto bc
bd:
	m.StepsLeft = b - 1
	eM = Fn3597(m, X, aA)
	a = m.M
	b = m.StepsLeft
	br = 1
	eN = m.G1
	if eN == br {
		bt = X
		bu = aA
		bv = br
		goto l
	}
	bs = eM
	goto be
bf:
	aB = bs
	goto d
P:
	Z = y
	goto Q
R:
	m.StepsLeft = b - 1
	e1 = Fn7526(m, Y)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		n = Y
		o = Z
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 6
		goto a
	}
	z = e1
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(Z))) = z
	aa = 0
	if z == aa {
		ab = aa
		goto c
	}
	if z&3 != 0 {
		ab = aa
		goto c
	}
	aC = aa
	goto U
V:
	m.StepsLeft = b - 1
	Fn4467(m, x, z)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		n = z
		o = Z
		p = j
		q = aC
		r = g
		s = d
		t = l
		u = 7
		goto a
	}
	goto W
X:
	m.StepsLeft = b
	return ab
}
func Fn6985(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var x, ar, as, at, au, av, n, aw, ax, ay, az, aA, c, e, T, o int32
	var U, aB, aC, aD, aE, aF, aG, aH, f, aI, aJ, V, y, p, aK, W int32
	var z, A, q, aL, X, aM, Y, aN, aO, aP, Z, I, aQ, aa, ab, B int32
	var r, aR, aS, ac, aT, C, aU, aV, ad, J, s, l, aW, aX, aY, aZ int32
	var ae, af, K, a0, a1, a2, a3, a4, a5, ag, a6, a7, L, D, a8, a9 int32
	var ba, bb, bc, bd, be, N, bf, ah, bg, bh, O, bi, bj, ai, bk, aj int32
	var ak, bl, bm, bn, bo, bp, bq, al, br, bs, bt, bu, bv, am, bw, bx int32
	var by, E, F, bz, bA, bB, bC, t, u, v, bD, bE, bF, P, Q, R int32
	var bG, bH, G, bI, bJ, bK, an, ao, H, ap, bL, bM, aq, b, S, bN int32
	var bO, bP, g, h, i, j, k, bQ, bR, bS, bT, bU, bV, w, bW, bX int32
	var bY int32
	var bZ int64
	_ = bj
	x = 0
	ar = m.G1
	if ar == 2 {
		goto h
	}
	c = l0
	e = l1
	T = x
	o = x
	U = x
i:
	aB = m.G1
	if aB == 2 {
		goto j
	}
	f = x
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	y = T
	p = U
m:
	aK = m.G1
	if aK == 0 {
		goto n
	}
	A = y
	q = o
o:
	aL = m.G1
	if q != 0 {
		goto p
	}
	X = 1
q:
	if X != 0 {
		goto r
	}
	I = A
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	B = I
	r = q
u:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	C = B
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	s = C
	l = r
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
A:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
c:
	aZ = m.G1
	if aZ == 0 {
		goto C
	}
	K = s
D:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	bv = m.G1
	if bv == 0 {
		goto G
	}
	E = e
	F = K
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
J:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
d:
	bC = m.G1
	if bC == 0 {
		goto L
	}
	t = E
	u = F
	v = l
e:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	bF = m.G1
	if bF == 0 {
		goto O
	}
	P = t
	Q = u
	R = v
P:
	bG = m.G1
	if bG == 0 {
		goto Q
	}
	G = c
R:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	bK = m.G1
	if bK == 0 {
		goto U
	}
	an = G
	ao = P
	H = Q
	ap = R
V:
	bL = m.G1
	if bL == 0 {
		goto W
	}
	S = an
X:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	bP = m.G1
	if bP == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	az = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aw
	e = aA
	T = ax
	o = ay
	U = az
	goto i
b:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = k
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = p
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 20
	m.StepsLeft = d
	return 0
j:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	f = aH
	goto k
l:
	aJ = m.G0
	V = aJ - 16
	m.G0 = V
	y = base.B2i32(c == 0)
	p = V
	goto m
n:
	if y != 0 {
		t = e
		u = y
		v = o
		goto e
	}
	W = c & 3
	if W != 0 {
		t = e
		u = W
		v = o
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&2048 != 0 {
		t = e
		u = z
		v = o
		goto e
	}
	A = z
	q = base.B2i32(z&16415 != 16389)
	goto o
p:
	X = aL
	goto q
r:
	aM = m.G1
	Y = 0
	if base.B2i32(aM == Y)|base.B2i32(f == Y) != 0 {
		goto ab
	}
ac:
	aO = m.G1
	if aO != 0 {
		goto ad
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aP
ae:
	I = Z
	goto s
ab:
	m.StepsLeft = d - 1
	Fn7564(m, c)
	a = m.M
	d = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		g = c
		h = e
		i = A
		j = q
		k = 0
		goto b
	}
	goto ac
ad:
	Z = A
	goto ae
t:
	aa = I & 131072
	if aa != 0 {
		P = e
		Q = aa
		R = q
		goto P
	}
	ab = 20
	B = c + ab
	r = e + ab
	goto u
v:
	m.StepsLeft = d - 1
	aS = Fn7061(m, B, r)
	a = m.M
	d = m.StepsLeft
	ac = 1
	aT = m.G1
	if aT == ac {
		g = c
		h = e
		i = B
		j = r
		k = ac
		goto b
	}
	C = aS
	goto w
x:
	if C != 0 {
		an = c
		ao = e
		H = C
		ap = r
		goto V
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aV | 131072
	ad = 12
	J = *(*int32)(unsafe.Add(a, uint32(e+ad)))
	*(*int32)(unsafe.Add(a, uint32(c+ad))) = J
	s = J
	l = base.B2i32(J == 0)
	goto y
z:
	if l != 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	goto A
B:
	m.StepsLeft = d - 1
	Fn4467(m, c, s)
	a = m.M
	d = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		g = c
		h = e
		i = s
		j = l
		k = 2
		goto b
	}
	goto c
C:
	ae = 404
	af = c + ae
	bZ = *(*int64)(unsafe.Add(a, uint32(e+ae)))
	*(*int64)(unsafe.Add(a, uint32(af))) = bZ
	K = af
	goto D
E:
	a1 = m.G1
	if a1 == 2 {
		goto af
	}
	L = c
	D = e
ag:
	a8 = m.G1
	if a8 == 2 {
		goto ah
	}
	N = 0
ai:
	bf = m.G1
	ah = 0
	if base.B2i32(bf == ah)|base.B2i32(N == ah) != 0 {
		goto aj
	}
	O = D
ak:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(N == 1) != 0 {
		goto al
	}
f:
	bu = m.G1
	if bu == 1 {
		g = c
		h = e
		i = K
		j = l
		k = 3
		goto b
	}
	goto F
af:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 8
	a5 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	L = a6
	D = a7
	goto ag
g:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(al))) = L
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 8
	goto f
ah:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	N = be
	goto ai
aj:
	m.StepsLeft = d - 1
	bg = Fn3568(m, D)
	a = m.M
	d = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		aj = D
		ak = 0
		goto g
	}
	O = bg
	goto ak
al:
	m.StepsLeft = d - 1
	bj = Fn3597(m, L, O)
	a = m.M
	d = m.StepsLeft
	ai = 1
	bk = m.G1
	if bk == ai {
		aj = O
		ak = ai
		goto g
	}
	goto f
G:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = am | bw&327680
	bx = *(*int32)(unsafe.Add(a, uint32(c+4)))
	by = *(*int32)(unsafe.Add(a, _consts[90]))
	E = base.B2i32(bx != by)
	F = am
	goto H
I:
	if E != 0 {
		goto d
	}
	if F&2048 != 0 {
		goto d
	}
	goto J
K:
	m.StepsLeft = d - 1
	Fn8431(m, c)
	a = m.M
	d = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = c
		h = E
		i = F
		j = l
		k = 4
		goto b
	}
	goto d
L:
	m.G0 = p + 16
	m.StepsLeft = d
	return c
M:
	m.StepsLeft = d - 1
	Fn4103(m, c)
	a = m.M
	d = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		g = c
		h = t
		i = u
		j = v
		k = 5
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	G = bH
	goto R
S:
	m.StepsLeft = d - 1
	Fn3993(m, G, 16832376, 0)
	a = m.M
	d = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = G
		h = P
		i = Q
		j = R
		k = 6
		goto b
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bM = *(*int32)(unsafe.Add(a, _consts[91]))
	if 0 <= H {
		goto am
	}
	switch H + 403 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	default:
	case 177:
		goto ar
	case 178:
		goto as
	case 179:
		goto at
	case 180:
		goto au
	case 182:
		goto av
	case 183:
		goto aw
	case 184:
		goto ax
	case 185:
		goto ay
	case 186:
		goto az
	case 187:
		goto aA
	case 188:
		goto aB
	case 189:
		goto aC
	case 191:
		goto aD
	case 192:
		goto aE
	case 193:
		goto aF
	case 194:
		goto aG
	case 195:
		goto aH
	case 197:
		goto aI
	case 198:
		goto aJ
	case 200:
		goto aK
	case 201:
		goto aL
	case 202:
		goto aM
	case 203:
		goto aN
	case 279:
		goto aO
	case 280:
		goto aP
	case 281:
		goto aQ
	case 282:
		goto aR
	case 284:
		goto aS
	case 285:
		goto aT
	case 286:
		goto aU
	case 287:
		goto aV
	case 289:
		goto aW
	case 290:
		goto aX
	case 291:
		goto aY
	case 293:
		goto aZ
	case 294:
		goto a0
	case 295:
		goto a1
	case 297:
		goto a2
	case 298:
		goto a3
	case 299:
		goto a4
	case 300:
		goto a5
	case 301:
		goto a6
	case 303:
		goto a7
	case 373:
		goto a8
	case 382:
		goto a9
	case 387:
		goto ba
	case 388:
		goto bb
	case 389:
		goto bc
	case 390:
		goto bd
	case 391:
		goto be
	case 392:
		goto bf
	case 397:
		goto bg
	case 398:
		goto bh
	case 401:
		goto bi
	case 402:
		aq = 16857966
		goto bj
	}
	aq = 16885917
bj:
	b = aq
a:
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	S = bM
	goto X
am:
	b = 0
	goto a
an:
	b = 16805804
	goto a
ao:
	b = 16842079
	goto a
ap:
	b = 16867437
	goto a
aq:
	b = 16867246
	goto a
aF:
	b = 16902118
	goto a
ar:
	b = 16848232
	goto a
as:
	b = 16855012
	goto a
at:
	b = 16799350
	goto a
au:
	b = 16777279
	goto a
av:
	b = 16843567
	goto a
aw:
	b = 16849741
	goto a
ax:
	b = 16941187
	goto a
ay:
	b = 16889799
	goto a
az:
	b = 16889830
	goto a
aA:
	b = 16941131
	goto a
aB:
	b = 16941163
	goto a
aC:
	b = 16777635
	goto a
aD:
	b = 16867412
	goto a
aE:
	b = 16801916
	goto a
aG:
	b = 16967435
	goto a
aH:
	b = 16877698
	goto a
aI:
	b = 16860311
	goto a
aJ:
	b = 16902201
	goto a
aK:
	b = 16803565
	goto a
aL:
	b = 16883633
	goto a
aM:
	b = 16883601
	goto a
aN:
	b = 16830733
	goto a
aO:
	b = 16837635
	goto a
aP:
	b = 16777244
	goto a
aQ:
	b = 16892631
	goto a
aR:
	b = 16875222
	goto a
aS:
	b = 16838326
	goto a
aT:
	b = 16832594
	goto a
aU:
	b = 16807750
	goto a
aV:
	b = 16807722
	goto a
aW:
	b = 16895075
	goto a
aX:
	b = 16901831
	goto a
aY:
	b = 16803328
	goto a
aZ:
	b = 16884334
	goto a
a0:
	b = 16782899
	goto a
a1:
	b = 16782927
	goto a
a2:
	b = 16848731
	goto a
a3:
	b = 16909876
	goto a
a4:
	b = 16875737
	goto a
a5:
	b = 16803368
	goto a
a6:
	b = 16803311
	goto a
a7:
	b = 16890747
	goto a
a8:
	b = 16791000
	goto a
a9:
	b = 16795926
	goto a
ba:
	b = 16825928
	goto a
bb:
	b = 16825905
	goto a
bc:
	b = 16966136
	goto a
bd:
	b = 16966162
	goto a
be:
	b = 16966097
	goto a
bf:
	b = 16966069
	goto a
bg:
	b = 16966115
	goto a
bh:
	b = 16779170
	goto a
bi:
	b = 16841360
	goto a
Y:
	m.StepsLeft = d - 1
	Fn3993(m, S, 16819710, p)
	a = m.M
	d = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = S
		h = ao
		i = H
		j = ap
		k = 7
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bh, bi, bj, bk, bl, r, bm, bn, bo, bp, bq, C, o, c, an int32
	var ao, br, bs, bt, bu, bv, bw, bx, e, by, bz, ap, aq, bA, s, f int32
	var bB, bC, D, bD, ar, as, bE, bF, T, bG, at, bH, bI, bJ, bK, bL int32
	var bM, bN, au, bO, bP, bQ, bR, bS, bT, bU, av, bV, bW, E, bX, aw int32
	var bY, bZ, U, b0, b1, b2, b3, b4, b5, ax, b6, b7, b8, b9, ca, ay int32
	var az, cb, V, cc, g, cd, F, ce, aA, cf, aB, W, aC, cg, aD, aE int32
	var t, X, ch, Y, ci, cj, ck, cl, cm, aF, cn, co, p, aG, cp, cq int32
	var cr, cs, ct, cu, cv, Z, cw, aH, G, aI, cx, H, cy, aJ, cz, cA int32
	var aa, cB, u, aK, cC, cD, ab, cE, cF, aL, cG, aM, cH, aN, aO, aP int32
	var cI, cJ, cK, cL, cM, cN, aQ, cO, cP, cQ, ac, cR, d, cS, aR, aS int32
	var cT, cU, v, I, cV, aT, cW, cX, cY, ad, cZ, aU, c0, J, c1, aV int32
	var c2, c3, aW, c4, aX, aY, K, aZ, ae, c5, af, a0, w, L, N, c6 int32
	var a1, c7, c8, x, q, y, c9, a2, da, db, dc, dd, de, df, dg, a3 int32
	var dh, di, dj, dk, dl, dm, dn, a4, do, dp, O, dq, a5, dr, ds, ag int32
	var dt, du, dv, dw, dx, dy, a6, dz, dA, dB, dC, dD, a7, dE, P, dF int32
	var dG, ah, ai, dH, z, dI, dJ, dK, dL, dM, Q, dN, dO, dP, dQ, A int32
	var a8, a9, ba, dR, dS, dT, dU, dV, dW, dX, bb, dY, dZ, aj, ak, bc int32
	var h, al, bd, be, d0, d1, am, d2, bf, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, R, ed, ee, ef, eg, bg, eh, i, j, k, l, n, ei int32
	var ej, ek, el, em, en, B, eo, ep, eq int32
	_ = d3
	S = 0
	bh = m.G1
	if bh == 2 {
		goto i
	}
	C = l0
	o = l1
	c = l2
	an = S
	ao = S
j:
	br = m.G1
	if br == 2 {
		goto k
	}
	e = S
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	s = an
	f = ao
n:
	bB = m.G1
	if bB == 0 {
		goto o
	}
	D = C
p:
	bD = m.G1
	ar = 0
	if base.B2i32(bD == ar)|base.B2i32(e == ar) != 0 {
		goto q
	}
r:
	bF = m.G1
	if bF == 0 {
		goto s
	}
	T = D
t:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	V = T
v:
	cc = m.G1
	if cc == 0 {
		bg = V
		goto w
	}
	g = V
x:
	cd = m.G1
	if cd != 0 {
		goto y
	}
	F = base.B2i32(g <= 0)
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	t = o
	X = F
B:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	d = X
D:
	cS = m.G1
	if cS == 0 {
		goto E
	}
	v = g
	I = t
F:
	cV = m.G1
	if v != 0 {
		goto G
	}
	aT = 1
H:
	if aT != 0 {
		goto I
	}
	aU = v
J:
	c0 = m.G1
	if c0 != 0 {
		goto K
	}
	J = f + 4
L:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	aW = J
N:
	c4 = m.G1
	if c4 == 0 {
		goto O
	}
	K = aW
	aZ = I
	ae = d
P:
	c5 = m.G1
	if c5 == 0 {
		goto Q
	}
	a0 = aZ
R:
	w = K
	L = a0
	N = ae
d:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
T:
	c8 = m.G1
	if c8 == 0 {
		goto U
	}
	x = w
	q = L
	y = N
b:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
	P = x
W:
	dF = m.G1
	if dF == 0 {
		goto X
	}
	ah = q
	ai = c
Y:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 7) != 0 {
		goto Z
	}
aa:
	bg = P
w:
	eh = m.G1
	if eh == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	C = bm
	o = bq
	c = bn
	an = bo
	ao = bp
	goto j
a:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = n
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = f
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 20
	m.StepsLeft = b
	return 0
k:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	e = bx
	goto l
m:
	bz = m.G0
	ap = 16
	aq = bz - ap
	m.G0 = aq
	bA = *(*int32)(unsafe.Add(a, uint32(c+ap)))
	s = bA
	f = aq
	goto n
o:
	switch s {
	case 0:
	default:
		g = C
		goto x
	case 2:
		T = C
		goto t
	}
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	D = bC
	goto p
q:
	as = 0
	m.StepsLeft = b - 1
	Fn3993(m, D, 16910062, as)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		i = D
		j = o
		k = c
		l = s
		n = as
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	at = 0
	bH = m.G1
	if bH == 2 {
		goto ac
	}
	au = at
ad:
	bO = m.G1
	if bO == 2 {
		goto ae
	}
	av = at
af:
	bV = m.G1
	if bV == 0 {
		goto ag
	}
	E = au
ah:
	bX = m.G1
	aw = 0
	if base.B2i32(bX == aw)|base.B2i32(av == aw) != 0 {
		goto ai
	}
	U = E
aj:
	b0 = m.G1
	if b0 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = 1
	cb = m.G1
	if cb == az {
		i = T
		j = o
		k = c
		l = s
		n = az
		goto a
	}
	V = ay
	goto v
ac:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	au = bN
	goto ad
al:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + ax
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = E
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + ax
	ay = 0
	goto e
ae:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	av = bU
	goto af
ag:
	bW = *(*int32)(unsafe.Add(a, _consts[92]))
	E = bW
	goto ah
ai:
	m.StepsLeft = b - 1
	bY = Fn4463(m, E, 8, 40)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto al
	}
	U = bY
	goto aj
ak:
	*(*int64)(unsafe.Add(a, uint32(U+12))) = 2
	ay = U
	goto e
y:
	F = s
	goto z
A:
	if F != 0 {
		K = g
		aZ = o
		ae = F
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g<<2+o-4)))
	cf = m.G0
	aB = 16
	W = cf - aB
	m.G0 = W
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aC
	cg = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	m.StepsLeft = b - 1
	aD = Fn8587(m, cg)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + aB
	aE = base.B2i32(aD == 0)
	if aD == 0 {
		w = g
		L = aA
		N = aE
		goto d
	}
	t = aA
	X = aE
	goto B
C:
	Y = 0
	ci = m.G1
	if ci == 2 {
		goto am
	}
	p = t
	aG = Y
an:
	cp = m.G1
	if cp == 2 {
		goto ao
	}
	Z = Y
ap:
	cw = m.G1
	if cw == 0 {
		goto aq
	}
	G = aG
	aI = Y
ar:
	cx = m.G1
	if cx == 0 {
		goto as
	}
	H = G
at:
	cy = m.G1
	aJ = 0
	if base.B2i32(cy == aJ)|base.B2i32(Z == aJ) != 0 {
		goto au
	}
	aa = p
av:
	cB = m.G1
	if cB == 0 {
		goto aw
	}
	u = aa
	aK = H
ax:
	cC = m.G1
	if cC == 0 {
		goto ay
	}
	ab = aK
az:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(Z == 1) != 0 {
		goto aA
	}
	aM = u
aB:
	cH = m.G1
	if cH == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cR = m.G1
	if cR == 1 {
		i = g
		j = t
		k = c
		l = X
		n = 2
		goto a
	}
	d = ac
	goto D
am:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 8
	cm = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(aF)))
	co = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	p = cn
	aG = co
	goto an
f:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aP
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 8
	ac = 0
	goto c
ao:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	Z = cv
	goto ap
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	G = aH
	aI = aH & 32768
	goto ar
as:
	if aI != 0 {
		u = p
		aK = G
		goto ax
	}
	H = int32(uint32(G)>>16) & 15
	goto at
au:
	m.StepsLeft = b - 1
	cz = Fn4745(m, p, H)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aN = p
		aO = H
		aP = 0
		goto f
	}
	aa = cz
	goto av
aw:
	ac = aa
	goto c
ay:
	cD = *(*int32)(unsafe.Add(a, uint32(u+28)))
	ab = cD
	goto az
aA:
	m.StepsLeft = b - 1
	cF = Fn4745(m, u, ab)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cG = m.G1
	if cG == aL {
		aN = u
		aO = ab
		aP = aL
		goto f
	}
	aM = cF
	goto aB
aC:
	ac = aM
	goto c
E:
	aR = g - 1
	if aR != 0 {
		w = aR
		L = t
		N = d
		goto d
	}
	aS = 0
	cT = base.B2i32(d == 2)
	if d == 2 {
		x = cT
		q = aS
		y = d
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, _consts[93]))
	v = cU
	I = aS
	goto F
G:
	aT = cV
	goto H
I:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 3) != 0 {
		goto aD
	}
	ad = v
aE:
	cZ = m.G1
	if cZ == 0 {
		goto aF
	}
aG:
	aU = ad
	goto J
aD:
	m.StepsLeft = b - 1
	cX = Fn7939(m, 16809262, 15)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		i = v
		j = I
		k = c
		l = d
		n = 3
		goto a
	}
	ad = cX
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[93])) = ad
	goto aG
K:
	J = aU
	goto L
M:
	aV = 1
	m.StepsLeft = b - 1
	c2 = Fn3477(m, d, 18725912, aV, J)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == aV {
		i = J
		j = I
		k = c
		l = d
		n = 4
		goto a
	}
	aW = c2
	goto N
O:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = base.B2i32(aX&-3 != 0)
	x = aY
	q = base.B2i32(aX != 10) & aY
	y = d
	goto b
Q:
	af = 0
	if af <= K {
		x = K
		q = af
		y = ae
		goto b
	}
	a0 = af
	goto R
S:
	a1 = 0
	m.StepsLeft = b - 1
	Fn8601(m, w, a1, a1)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		i = w
		j = L
		k = c
		l = N
		n = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	a2 = 0
	da = m.G1
	if da == 2 {
		goto aH
	}
	a3 = a2
aI:
	dh = m.G1
	if dh == 2 {
		goto aJ
	}
	a4 = a2
aK:
	do = m.G1
	if do == 0 {
		goto aL
	}
	O = a3
aM:
	dq = m.G1
	a5 = 0
	if base.B2i32(dq == a5)|base.B2i32(a4 == a5) != 0 {
		goto aN
	}
	ag = O
aO:
	dt = m.G1
	if dt == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dE = m.G1
	if dE == 1 {
		i = x
		j = q
		k = c
		l = y
		n = 6
		goto a
	}
	P = a7
	goto W
aH:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	a3 = dg
	goto aI
aQ:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + a6
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = O
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + a6
	a7 = 0
	goto g
aJ:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	a4 = dn
	goto aK
aL:
	dp = *(*int32)(unsafe.Add(a, _consts[92]))
	O = dp
	goto aM
aN:
	m.StepsLeft = b - 1
	dr = Fn4463(m, O, 8, 40)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aQ
	}
	ag = dr
	goto aO
aP:
	*(*int64)(unsafe.Add(a, uint32(ag+12))) = 2
	a7 = ag
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	dG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = dG + 20
	ai = f + 4
	goto Y
Z:
	z = 0
	dI = m.G1
	if dI == 2 {
		goto aR
	}
	A = ah
	a8 = z
	a9 = z
	ba = z
aS:
	dR = m.G1
	if dR == 2 {
		goto aT
	}
	bb = z
aU:
	dY = m.G1
	if dY == 0 {
		goto aV
	}
	h = a8
	al = a9
	bd = ba
	be = z
aW:
	d0 = m.G1
	if d0 == 0 {
		goto aX
	}
	am = A
aY:
	d2 = m.G1
	bf = 0
	if base.B2i32(d2 == bf)|base.B2i32(bb == bf) != 0 {
		goto aZ
	}
a0:
	d5 = m.G1
	if d5 != 0 {
	}
a1:
	d6 = m.G1
	if d6 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eg = m.G1
	if eg == 1 {
		i = P
		j = ah
		k = ai
		l = y
		n = 7
		goto a
	}
	goto aa
aR:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 16
	dM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(Q)))
	dO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	A = dN
	a8 = dO
	a9 = dQ
	ba = dP
	goto aS
a3:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(R))) = am
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = al
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	goto h
aT:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bb = dX
	goto aU
aV:
	dZ = m.G0
	aj = dZ - 32
	m.G0 = aj
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = ak
	bc = *(*int32)(unsafe.Add(a, uint32(A+68)))
	h = aj
	al = bc
	bd = ak
	be = base.B2i32(bc == ak)
	goto aW
aX:
	if be != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 3992
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	d1 = *(*int32)(unsafe.Add(a, uint32(A+60)))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = d1
	am = h + 12
	goto aY
aZ:
	m.StepsLeft = b - 1
	d3 = Fn7480(m, al, 3997, am)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto a3
	}
	goto a0
a2:
	m.G0 = h + 32
	goto h
ab:
	m.G0 = f + 16
	m.StepsLeft = b
	return bg
}
func Fn7245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, a8, a9, ba, bb, bc, f, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var c, R, d, S, w, au, av, T, x, bm, bn, bo, bp, bq, br, bs int32
	var k, bt, aw, U, V, B, bu, ax, y, bv, bw, bx, by, bz, C, bA int32
	var bB, bC, bD, bE, W, X, D, ay, az, bF, bG, bH, bI, bJ, bK, bL int32
	var Y, bM, bN, Z, aA, bO, aa, aB, J, bP, bQ, K, bR, aC, aD, bS int32
	var bT, ab, bU, bV, bW, bX, ac, bY, bZ, aE, b0, aF, b1, aG, aH, aI int32
	var b2, b3, b4, b5, b6, b7, E, b8, b9, ca, aJ, cb, g, cc, z, cd int32
	var ce, aK, aL, ad, h, i, cf, L, ae, af, cg, aM, ch, ci, ag, cj int32
	var aN, ck, aO, e, cl, aP, cm, cn, co, cp, cq, aQ, cr, cs, N, aR int32
	var ct, ah, cu, cv, cw, cx, cy, cz, cA, cB, aS, cC, cD, ai, cE, aT int32
	var cF, cG, aj, cH, cI, cJ, cK, cL, cM, aU, cN, cO, cP, aV, cQ, l int32
	var cR, cS, cT, cU, aW, cV, cW, cX, cY, cZ, aX, c0, c1, n, aY, c2 int32
	var c3, c4, c5, c6, c7, c8, aZ, c9, da, ak, db, dc, al, dd, a0, a1 int32
	var de, df, a2, a3, dg, dh, di, dj, dk, dl, dm, a4, dn, do, dp, a5 int32
	var dq, am, dr, a6, a7, ds, O, P, Q, dt, du, dv, an, dw, A, F int32
	var G, H, I, dx, dy, dz, ao, ap, aq, ar, as, dA, dB, at, dC, dD int32
	var dE, o, p, q, r, s, t, u, dF, dG, dH, dI, dJ, dK, j, dL int32
	var dM, dN int32
	v = 0
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	c = l0
	R = l1
	d = l2
	S = l3
	w = v
	au = v
	av = v
	T = v
	x = v
j:
	bm = m.G1
	if bm == 2 {
		goto k
	}
	k = v
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	V = au
	B = av
n:
	bu = m.G1
	ax = 0
	if base.B2i32(bu == ax)|base.B2i32(k == ax) != 0 {
		goto o
	}
	g = T
p:
	cc = m.G1
	if cc != 0 {
		goto q
	}
	z = base.B2i32(c == 0)
r:
	cd = m.G1
	if cd == 0 {
		goto s
	}
	ad = w
	h = z
	i = x
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	af = ad
v:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
x:
	ci = m.G1
	if ci == 0 {
		goto y
	}
	ag = af
z:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	e = c
B:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	l = ag
D:
	cR = m.G1
	if cR == 0 {
		goto E
	}
F:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
	am = d
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	O = e
	P = am
	Q = l
J:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
	an = O
L:
	dw = m.G1
	if dw == 0 {
		goto M
	}
	A = an
	F = P
	G = Q
	H = h
	I = i
b:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(k == 5) != 0 {
		goto N
	}
O:
	dz = m.G1
	if dz == 0 {
		goto P
	}
	ao = A
	ap = F
	aq = G
	ar = H
	as = I
c:
	dA = m.G1
	if dA == 0 {
		goto Q
	}
	at = ao
R:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(k == 6) != 0 {
		goto S
	}
T:
	dE = m.G1
	if dE == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bd
	R = bl
	d = be
	S = bf
	w = bg
	au = bh
	av = bi
	T = bj
	x = bk
	goto j
a:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = u
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = t
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 36
	m.StepsLeft = b
	return 0
k:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	k = bs
	goto l
m:
	aw = m.G0
	U = aw - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = c
	V = aw
	B = U
	goto n
o:
	y = 0
	bv = m.G1
	if bv == 2 {
		goto V
	}
	W = y
	X = y
	D = 18080988
	ay = y
	az = y
W:
	bF = m.G1
	if bF == 2 {
		goto X
	}
	Y = y
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
	aa = ay
	aB = y
	J = az
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	K = W
ac:
	bR = m.G1
	aC = 0
	if base.B2i32(bR == aC)|base.B2i32(Y == aC) != 0 {
		goto ad
	}
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
	ab = K
ag:
	bU = m.G1
	if bU == 0 {
		goto ah
	}
	ac = J
ai:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(Y == 1) != 0 {
		goto aj
	}
	aF = D
ak:
	b1 = m.G1
	if b1 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		o = c
		p = d
		q = w
		r = V
		s = T
		t = x
		u = 0
		goto a
	}
	g = aJ
	goto p
V:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 20
	bz = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	bB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	W = bA
	X = bB
	D = bC
	ay = bE
	az = bD
	goto W
e:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aI
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aG
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aa
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	aJ = 0
	goto d
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	Y = bL
	goto Y
Z:
	bN = m.G0
	Z = bN - 16
	m.G0 = Z
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aA
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(D+60))))
	aa = Z
	aB = base.B2i32(bO&2 == 0)
	J = aA
	goto aa
ab:
	if aB != 0 {
		ab = W
		goto ag
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	K = bQ
	goto ac
ad:
	aD = 0
	m.StepsLeft = b - 1
	Fn3993(m, K, 16910086, aD)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aG = K
		aH = J
		aI = aD
		goto e
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bV = *(*int32)(unsafe.Add(a, uint32(J+28)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+328)))
	ac = bX
	goto ai
aj:
	m.StepsLeft = b - 1
	bZ = Fn4471(m, ac, ab, 0, X, D, 24)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b0 = m.G1
	if b0 == aE {
		aG = ab
		aH = ac
		aI = aE
		goto e
	}
	aF = bZ
	goto ak
al:
	m.G0 = aa + 16
	aJ = aF
	goto d
q:
	z = V
	goto r
s:
	if z != 0 {
		A = c
		F = d
		G = w
		H = z
		I = x
		goto b
	}
	if c&3 != 0 {
		A = c
		F = d
		G = w
		H = z
		I = x
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if ce&31 != 12 {
		A = c
		F = d
		G = w
		H = z
		I = x
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	ad = aL
	h = aL
	i = aK
	goto t
u:
	L = ad
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 18080924 {
		ag = L
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if ae != 0 {
		L = ae
		goto am
	}
	af = ae
	goto v
w:
	m.StepsLeft = b - 1
	Fn4019(m, h, 18080924)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ch = m.G1
	if ch == aM {
		o = c
		p = d
		q = af
		r = h
		s = g
		t = i
		u = aM
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aN = c + 20
	if i&1 != 0 {
		goto an
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = ck
ao:
	e = aO
	goto B
an:
	aO = aN
	goto ao
C:
	aP = 0
	cm = m.G1
	if cm == 2 {
		goto ap
	}
	N = d
	aR = aP
aq:
	ct = m.G1
	if ct != 0 {
		goto ar
	}
	ah = 0
as:
	cu = m.G1
	cv = m.G1
	if cv == 2 {
		goto at
	}
	aS = aP
au:
	if base.B2i32(cu == 0)|base.B2i32(aS == 0) != 0 {
		goto av
	}
	ai = N
aw:
	cE = m.G1
	if cE == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cQ = m.G1
	if cQ == 1 {
		o = e
		p = d
		q = ag
		r = h
		s = g
		t = i
		u = 2
		goto a
	}
	l = aV
	goto D
ay:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = N
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ah
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	aV = 0
	goto f
ap:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	N = cr
	aR = cs
	goto aq
ar:
	ah = aR
	goto as
at:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aS = cB
	goto au
av:
	m.StepsLeft = b - 1
	cC = Fn3568(m, N)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ay
	}
	ai = cC
	goto aw
ax:
	if ai < 0 {
		aj = ah
		goto g
	}
	aT = ai & 16777215
	cF = *(*int32)(unsafe.Add(a, _consts[57]))
	if cF <= aT {
		aj = 0
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aT<<4)+uint32(_consts[58])))
	aj = cG
g:
	aV = aj
	goto f
E:
	cS = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if cS != 1 {
		ao = e
		ap = d
		aq = l
		ar = h
		as = i
		goto c
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l+71))))
	if cT&1 != 0 {
		ao = e
		ap = d
		aq = l
		ar = h
		as = i
		goto c
	}
	goto F
G:
	aW = 0
	cV = m.G1
	if cV == 2 {
		goto az
	}
	n = d
	aY = aW
aA:
	c2 = m.G1
	if c2 == 2 {
		goto aB
	}
	aZ = aW
aC:
	c9 = m.G1
	if c9 == 0 {
		goto aD
	}
	ak = aY
aE:
	db = m.G1
	if db == 0 {
		goto aF
	}
	al = ak
aG:
	dd = m.G1
	a0 = 0
	if base.B2i32(dd == a0)|base.B2i32(aZ == a0) != 0 {
		goto aH
	}
	a2 = n
aI:
	a3 = a2
aJ:
	dg = m.G1
	if dg == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dq = m.G1
	if dq == 1 {
		o = e
		p = d
		q = l
		r = h
		s = g
		t = i
		u = 3
		goto a
	}
	am = a5
	goto H
az:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	n = c0
	aY = c1
	goto aA
aL:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = n
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = al
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	a5 = 0
	goto h
aB:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aZ = c8
	goto aC
aD:
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = base.B2i32(da&18432 == 2048)
	goto aE
aF:
	if ak != 0 {
		a3 = n
		goto aJ
	}
	m.StepsLeft = b - 1
	dc = Fn6057(m, n)
	a = m.M
	b = m.StepsLeft
	al = dc
	goto aG
aH:
	a1 = 1
	m.StepsLeft = b - 1
	de = Fn7532(m, al, n, a1)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == a1 {
		goto aL
	}
	a2 = de
	goto aI
aK:
	a5 = a3
	goto h
I:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = a6
	a7 = e + 8
	*(*int32)(unsafe.Add(a, uint32(a7))) = am
	*(*int32)(unsafe.Add(a, uint32(e+4))) = a6
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	O = ds
	P = g + 20
	Q = a7
	goto J
K:
	m.StepsLeft = b - 1
	du = Fn7242(m, O, 4026, R, Q, S)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		o = O
		p = P
		q = Q
		r = h
		s = g
		t = i
		u = 4
		goto a
	}
	an = du
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(P))) = an
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = B + 12
	m.G0 = B + 16
	m.StepsLeft = b
	return g
N:
	m.StepsLeft = b - 1
	Fn4020(m, A, 16828281)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		o = A
		p = F
		q = G
		r = H
		s = g
		t = I
		u = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	dB = *(*int32)(unsafe.Add(a, _consts[47]))
	at = dB
	goto R
S:
	m.StepsLeft = b - 1
	Fn3993(m, at, 16862129, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		o = at
		p = ap
		q = aq
		r = ar
		s = g
		t = as
		u = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bl, bm, bn, bo, bp, k, bq, br, bs, bt, bu, bv, bw, g, h int32
	var N, ac, ad, ae, l, bx, by, bz, bA, bB, bC, bD, j, bE, aB, af int32
	var bF, bG, bH, bI, bJ, F, bK, bL, bM, bN, bO, ag, ah, O, aC, aD int32
	var bP, bQ, bR, bS, bT, bU, bV, aE, bW, bX, ai, aF, bY, bZ, b0, aj int32
	var ak, b1, aG, b2, b3, aH, b4, b5, b6, b7, b8, b9, ca, G, cb, cc int32
	var cd, aI, ce, e, cf, al, cg, aJ, ch, aK, P, A, i, ci, cj, aL int32
	var ck, aM, cl, B, cm, cn, aN, aO, am, H, I, co, Q, an, ao, cp int32
	var cq, cr, aP, cs, ct, aQ, R, n, cu, C, D, o, aR, aS, cv, cw int32
	var cx, c, S, cy, aT, J, T, cz, aU, ap, cA, aV, aq, aW, cB, cC int32
	var aX, cD, ar, as, cE, aY, cF, cG, cH, cI, cJ, cK, cL, d, cM, cN int32
	var cO, cP, cQ, cR, cS, at, cT, aZ, U, cU, cV, a0, a1, au, K, a2 int32
	var cW, a3, av, a4, cX, a5, cY, cZ, c0, a6, c1, c2, aw, c3, p, c4 int32
	var c5, a7, c6, a8, c7, a9, ba, c8, c9, da, db, dc, bb, dd, de, df int32
	var dg, dh, ax, di, bc, f, q, dj, dk, dl, V, dm, dn, ay, az, do int32
	var dp, L, dq, bd, aA, be, bf, bg, bh, bi, bj, bk, dr, W, X, Y int32
	var Z, aa, ab, ds, dt, du, r, s, t, u, v, w, x, y, dv, dw int32
	var dx, dy, dz, dA, z, dB, dC, dD int32
	E = 0
	bl = m.G1
	if bl == 2 {
		goto n
	}
	g = l0
	h = l1
	N = l2
	ac = E
	ad = E
	ae = E
	l = E
o:
	bx = m.G1
	if bx == 2 {
		goto p
	}
	j = E
q:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(j == aB) != 0 {
		goto r
	}
	e = ad
s:
	cf = m.G1
	if cf == 0 {
		goto t
	}
	P = N
	A = ac
	i = ae
u:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	aM = P
w:
	cl = m.G1
	if cl != 0 {
		goto x
	}
	B = base.B2i32(e == 0)
y:
	cm = m.G1
	if cm == 0 {
		goto z
	}
	am = B
	H = A
	I = l
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	ao = am
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
E:
	cr = m.G1
	if cr == 0 {
		goto F
	}
	aP = ao
G:
	cs = m.G1
	if cs == 0 {
		goto H
	}
	R = aP
	n = i
I:
	cu = m.G1
	if cu == 0 {
		goto J
	}
	C = I
K:
	D = g
	o = h
	aR = R
	aS = H
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto M
	}
	c = aR
	S = aS
N:
	cy = m.G1
	if cy == 0 {
		goto O
	}
	as = S
P:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 3) != 0 {
		goto Q
	}
	bc = c
R:
	f = bc
	q = as
b:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(j == 4) != 0 {
		goto S
	}
	V = q
T:
	dm = m.G1
	if dm == 0 {
		goto U
	}
	az = V
V:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
X:
	L = az
f:
	dq = m.G1
	if dq == 0 {
		goto Y
	}
	be = D
	bf = o
Z:
	bg = be
	bh = bf
	bi = f
	bj = L
	bk = C
aa:
	dr = m.G1
	if dr == 0 {
		goto ab
	}
	W = bg
	X = bh
	Y = bi
	Z = bj
	aa = n
	ab = bk
g:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(j == 6) != 0 {
		goto ac
	}
ad:
	du = m.G1
	if du == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 28
	bp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	br = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = bq
	h = bw
	N = br
	ac = bs
	ad = bt
	ae = bu
	l = bv
	goto o
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = y
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = x
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 28
	m.StepsLeft = b
	return 0
p:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	j = bD
	goto q
r:
	af = 0
	bF = m.G1
	if bF == 2 {
		goto af
	}
	ag = N
	ah = 24
	O = 18081180
	aC = af
	aD = af
ag:
	bP = m.G1
	if bP == 2 {
		goto ah
	}
	aE = af
ai:
	bW = m.G1
	if bW == 0 {
		goto aj
	}
	aj = aC
	ak = aD
ak:
	b1 = m.G1
	aG = 0
	if base.B2i32(b1 == aG)|base.B2i32(aE == aG) != 0 {
		goto al
	}
	aH = O
am:
	b4 = m.G1
	if b4 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ce = m.G1
	if ce == 1 {
		r = g
		s = h
		t = N
		u = ac
		v = ad
		w = ae
		x = l
		y = 0
		goto a
	}
	e = aI
	goto s
af:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	bL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ag = bK
	ah = bL
	O = bM
	aC = bO
	aD = bN
	goto ag
ao:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ag
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aj
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	aI = 0
	goto k
ah:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aE = bV
	goto ai
aj:
	bX = m.G0
	ai = bX - 16
	m.G0 = ai
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aF
	bY = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+328)))
	aj = b0
	ak = ai
	goto ak
al:
	m.StepsLeft = b - 1
	b2 = Fn4474(m, aj, ag, ah, O)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ao
	}
	aH = b2
	goto am
an:
	m.G0 = ak + 16
	aI = aH
	goto k
t:
	al = e + 20
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	aJ = cg & 1
	if aJ != 0 {
		goto ap
	}
	ch = *(*int32)(unsafe.Add(a, uint32(al)))
	aK = ch
aq:
	P = aK
	A = aJ
	i = al
	goto u
ap:
	aK = al
	goto aq
v:
	m.StepsLeft = b - 1
	cj = Fn7492(m, P, 18081252, g)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ck = m.G1
	if ck == aL {
		r = g
		s = h
		t = P
		u = A
		v = e
		w = i
		x = l
		y = aL
		goto a
	}
	aM = cj
	goto w
x:
	B = aM
	goto y
z:
	if B != 0 {
		W = g
		X = h
		Y = B
		Z = A
		aa = i
		ab = l
		goto g
	}
	if e&3 != 0 {
		W = g
		X = h
		Y = B
		Z = A
		aa = i
		ab = l
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if cn&31 != 12 {
		W = g
		X = h
		Y = B
		Z = A
		aa = i
		ab = l
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aO = aN & -2
	am = aO
	H = aO
	I = aN
	goto A
B:
	Q = am
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 18081180 {
		aP = Q
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if an != 0 {
		Q = an
		goto ar
	}
	ao = an
	goto C
D:
	m.StepsLeft = b - 1
	Fn4019(m, H, 18081180)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		r = g
		s = h
		t = ao
		u = H
		v = e
		w = i
		x = I
		y = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if I&1 == 0 {
		goto as
	}
	aQ = i
at:
	R = base.B2i32(g <= 0)
	n = aQ
	goto I
as:
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = ct
	goto at
J:
	if R != 0 {
		bg = g
		bh = h
		bi = R
		bj = H
		bk = I
		goto aa
	}
	C = n + 8
	goto K
M:
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	c = cx
	S = base.B2i32(cw == 18081244)
	goto N
O:
	if S != 0 {
		f = c
		q = S
		goto b
	}
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	J = c + 4
c:
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	if T == 0 {
		goto au
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if cz&8220 != 0 {
		goto av
	}
	aV = T
aw:
	aq = aV
ax:
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	cB = base.B2i32(aq != aW)
	if aq != aW {
		f = c
		q = cB
		goto b
	}
	cC = base.B2i32(c == 0)
	if c == 0 {
		f = c
		q = cC
		goto b
	}
	aX = c & 3
	if aX != 0 {
		f = c
		q = aX
		goto b
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ar = cD & 8
	if ar != 0 {
		f = c
		q = ar
		goto b
	}
	as = ar
	goto P
l:
	switch c {
	case 0:
		J = 18725124
		goto c
	default:
	case 2:
		goto ay
	case 6:
		goto az
	}
	if c&1 != 0 {
		goto aA
	}
	aT = 18726620
aB:
	J = aT
	goto c
az:
	J = 18725120
	goto c
ay:
	J = 18725116
	goto c
aA:
	aT = 18725052
	goto aB
au:
	aq = 0
	goto ax
av:
	aU = T
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(aU+20)))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if cA&8220 != 0 {
		aU = ap
		goto aC
	}
	aV = ap
	goto aw
Q:
	aY = 0
	cF = m.G1
	if cF == 2 {
		goto aD
	}
	d = c
aE:
	cM = m.G1
	if cM == 2 {
		goto aF
	}
	at = aY
aG:
	cT = m.G1
	if cT == 0 {
		goto aH
	}
	U = aY
aI:
	cU = m.G1
	if cU == 0 {
		goto aJ
	}
aK:
	c0 = m.G1
	a6 = 0
	if base.B2i32(c0 == a6)|base.B2i32(at == a6) != 0 {
		goto aL
	}
	aw = d
aM:
	c3 = m.G1
	if c3 == 0 {
		goto aN
	}
	p = aw
d:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(at == 1) != 0 {
		goto aO
	}
	a8 = p
aP:
	c7 = m.G1
	if c7 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	di = m.G1
	if di == 1 {
		r = D
		s = o
		t = c
		u = as
		v = e
		w = n
		x = C
		y = 3
		goto a
	}
	bc = ax
	goto R
aD:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	d = cL
	goto aE
m:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ba
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + bb
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = a9
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + bb
	ax = 0
	goto h
aF:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	at = cS
	goto aG
aH:
	aZ = 0
	U = base.B2i32(d == aZ) | base.B2i32(d&3 != aZ)
	goto aI
aJ:
	if U == 0 {
		goto aR
	}
	a0 = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(a0)%32)&43 != 0 {
		goto aS
	}
	a1 = 0
aT:
	if a1 != 0 {
		goto e
	}
	au = d&1 | 20
aU:
	if uint32(au) < 4 {
		goto i
	}
	if au == 26 {
		goto aV
	}
	if U != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av&31 != 26 {
		goto e
	}
	if av&127002 == 53274 {
		goto e
	}
	if av&131072 != 0 {
		goto aW
	}
	a4 = 1610612736
aX:
	a5 = a4
aY:
	if a5&67633151 != 0 {
		p = d
		goto d
	}
i:
	cY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cZ = *(*int32)(unsafe.Add(a, _consts[2]))
	if cY != cZ {
		p = d
		goto d
	}
	goto aK
aZ:
	if K&131072 != 0 {
		p = d
		goto d
	}
	goto i
e:
	cX = *(*int32)(unsafe.Add(a, uint32(d+8)))
	a5 = cX
	goto aY
aR:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	au = cV & 31
	goto aU
aS:
	a1 = base.B2i32(uint32(a0) <= 5)
	goto aT
aV:
	if U != 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K&127007 == 53274 {
		goto aZ
	}
	if K&31 != 26 {
		goto j
	}
	if K&127002 == 53274 {
		goto j
	}
	if K&131072 != 0 {
		goto a0
	}
	a2 = 1610612736
a1:
	a3 = a2
a2:
	if a3&67633151 == 0 {
		goto i
	}
	p = d
	goto d
j:
	cW = *(*int32)(unsafe.Add(a, uint32(d+8)))
	a3 = cW
	goto a2
a0:
	a2 = 1879048193
	goto a1
aW:
	a4 = 1879048193
	goto aX
aL:
	m.StepsLeft = b - 1
	c1 = Fn7526(m, d)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		a9 = d
		ba = 0
		goto m
	}
	aw = c1
	goto aM
aN:
	ax = aw
	goto h
aO:
	m.StepsLeft = b - 1
	c5 = Fn7572(m, p)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	c6 = m.G1
	if c6 == a7 {
		a9 = p
		ba = a7
		goto m
	}
	a8 = c5
	goto aP
aQ:
	ax = a8
	goto h
S:
	m.StepsLeft = b - 1
	dk = Fn7500(m, n, f)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		r = D
		s = o
		t = f
		u = q
		v = e
		w = n
		x = C
		y = 4
		goto a
	}
	V = dk
	goto T
U:
	if V != 0 {
		L = V
		goto f
	}
	dn = base.B2i32(f == 0)
	if f == 0 {
		L = dn
		goto f
	}
	ay = f & 3
	if ay != 0 {
		L = ay
		goto f
	}
	az = ay
	goto V
W:
	m.StepsLeft = b - 1
	Fn4467(m, e, f)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		r = D
		s = o
		t = f
		u = az
		v = e
		w = n
		x = C
		y = 5
		goto a
	}
	goto X
Y:
	bd = o + 4
	aA = D - 1
	if aA != 0 {
		D = aA
		o = bd
		aR = f
		aS = L
		goto L
	}
	be = aA
	bf = bd
	goto Z
ab:
	m.StepsLeft = b
	return e
ac:
	m.StepsLeft = b - 1
	Fn4020(m, e, 16796388)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		r = W
		s = X
		t = Y
		u = Z
		v = e
		w = aa
		x = ab
		y = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7447(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, az, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, aL, c int32
	var y, Y, Z, aa, ab, ac, H, aM, aN, aO, aP, aQ, aR, aS, j, aT int32
	var z, I, aU, ad, aV, ae, k, l, A, f, i, aW, af, p, d, aX int32
	var aY, aZ, J, n, a0, B, K, a1, C, L, a2, ag, ah, a3, a4, q int32
	var r, a5, a6, ai, a7, a8, aj, a9, ak, ba, D, N, al, o, bb, am int32
	var E, O, bc, bd, an, F, P, Q, R, S, be, bf, ao, ap, aq, ar int32
	var as, bg, at, T, U, V, W, bh, bi, G, bj, bk, bl, au, av, aw int32
	var ax, ay, bm, bn, X, bo, bp, bq, s, t, u, v, w, x, br, bs int32
	var bt, bu, bv, bw, g, bx, by, bz int32
	_ = a6
	h = 0
	az = m.G1
	if az == 2 {
		goto c
	}
	c = l0
	y = l1
	Y = h
	Z = h
	aa = h
	ab = h
	ac = h
	H = h
d:
	aM = m.G1
	if aM == 2 {
		goto e
	}
	j = h
f:
	aT = m.G1
	if aT == 0 {
		goto g
	}
	k = Y
	l = Z
	A = aa
	f = ab
	i = ac
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	p = A
	d = H
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	J = k
	n = p
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	C = c
	L = J
n:
	a2 = m.G1
	ag = 0
	if base.B2i32(a2 == ag)|base.B2i32(j == ag) != 0 {
		goto o
	}
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	q = C
	r = L
r:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
	F = q
	P = r
	Q = n
	R = f
	S = d
v:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	ao = F
	ap = P
	aq = Q
	ar = R
	as = S
y:
	bg = m.G1
	if bg == 0 {
		goto z
	}
	at = ao
	T = ap
	U = aq
	V = ar
	W = as
A:
	bh = m.G1
	if bh == 0 {
		goto B
	}
	G = at
C:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	bl = m.G1
	if bl == 0 {
		goto F
	}
	au = G
	av = T
	aw = U
	ax = V
	ay = W
G:
	bm = m.G1
	if bm == 0 {
		goto H
	}
	X = au
I:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
K:
	bq = m.G1
	if bq == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 32
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c = aE
	y = aF
	Y = aG
	Z = aL
	aa = aH
	ab = aI
	ac = aJ
	H = aK
	goto d
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = x
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 32
	m.StepsLeft = b
	return 0
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	j = aS
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = z + 16
	aU = *(*int32)(unsafe.Add(a, uint32(z+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if ad&8192 != 0 {
		goto M
	}
	ae = I
N:
	k = ae
	l = I
	A = aU
	f = ad
	i = z
	goto h
M:
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	ae = aV
	goto N
i:
	if A != 0 {
		at = c
		T = k
		U = A
		V = f
		W = H
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(y+8)))
	p = base.B2i32(af == 0)
	d = af
	goto j
k:
	if p != 0 {
		ao = c
		ap = k
		aq = p
		ar = f
		as = d
		goto y
	}
	if 2147483646 < uint32(d) {
		au = c
		av = k
		aw = p
		ax = f
		ay = d
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	J = aZ
	n = aY - k
	goto l
m:
	B = J
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d <= B-n {
		q = c
		r = B
		goto r
	}
	K = B << 1
	if 0 <= K {
		B = K
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[47]))
	C = a1
	L = K
	goto n
o:
	ah = 0
	m.StepsLeft = b - 1
	Fn3993(m, C, 16829058, ah)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		s = C
		t = L
		u = n
		v = f
		w = d
		x = ah
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	a6 = Fn7528(m, i, r)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a7 = m.G1
	if a7 == ai {
		s = q
		t = r
		u = n
		v = f
		w = d
		x = ai
		goto a
	}
	goto t
u:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f&3145728 | aj&-3145729
	if aj&8192 != 0 {
		goto P
	}
	ak = l
Q:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = r
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	D = ba
	N = n + ak
	al = d
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if o == 0 {
		goto b
	}
	if o == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	base.MemoryCopy(m, N, bb, o)
b:
	am = D + 8
	E = o + N
	O = al - o
	if 0 < O {
		D = am
		N = E
		al = O
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if bc&8192 != 0 {
		goto S
	}
	an = l
T:
	F = E - an
	P = o
	Q = am
	R = E
	S = O
	goto v
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = a9
	goto Q
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	an = bd
	goto T
w:
	m.StepsLeft = b - 1
	Fn7561(m, i, F)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		s = F
		t = P
		u = Q
		v = R
		w = S
		x = 2
		goto a
	}
	goto x
z:
	m.StepsLeft = b
	return 0
B:
	bi = *(*int32)(unsafe.Add(a, _consts[77]))
	G = bi
	goto C
D:
	m.StepsLeft = b - 1
	Fn3993(m, G, 16899922, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		s = G
		t = T
		u = U
		v = V
		w = W
		x = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bn = *(*int32)(unsafe.Add(a, _consts[77]))
	X = bn
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16859959, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		s = X
		t = av
		u = aw
		v = ax
		w = ay
		x = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7716(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ad, ae, af, ag, ah, ai, aj, e, ak, al, am, an, ao, ap, aq int32
	var ar, w, as, at, x, f, au, av, h, y, z, A, B, p, C, c int32
	var D, E, F, G, H, I, J, q, K, r, j, L, N, O, k, s int32
	var P, t, i, Q, u, R, S, aw, ax, T, U, V, v, g, W, ay int32
	var n, az, X, aA, aB, Y, aC, aD, Z, aE, aF, aa, ab, aG, aH, aI int32
	var aJ, aK, ac, aL, aM, aN, aO, aP int32
	var aQ, d, aR, aS, aT, aU, aV, aW, aX, aY, o, aZ, a0, a1, a2 int64
	l = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	e = l0
d:
	ak = m.G1
	al = m.G1
	if al == 2 {
		goto e
	}
	w = l
f:
	if base.B2i32(ak == 0)|base.B2i32(w == 0) != 0 {
		goto g
	}
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	e = aj
	goto d
j:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + ac
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = e
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + ac
	m.StepsLeft = b
	return 0
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	w = ar
	goto f
g:
	m.StepsLeft = b - 1
	Fn7564(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto j
	}
	goto h
i:
	x = e + 16
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if au&32 != 0 {
		goto k
	}
	h = x
l:
	y = f & -8
	if f < 32 {
		k = l
		goto a
	}
	z = int32(uint32(f&2147483616-1) >> 5)
	if z == 0 {
		goto m
	}
	A = 1
	B = z + A
	p = l
	C = B & 268435454
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = p + h
	aQ = *(*int64)(unsafe.Add(a, uint32(c)))
	d = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = aQ ^ d
	D = c + 24
	aR = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(D))) = aR ^ d
	E = c + 16
	aS = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = aS ^ d
	F = c + 8
	aT = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(F))) = aT ^ d
	G = c + 32
	aU = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(G))) = aU ^ d
	H = c + 40
	aV = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(H))) = aV ^ d
	I = c + 48
	aW = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(I))) = aW ^ d
	J = c + 56
	aX = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = aX ^ d
	q = p - -64
	K = C - 2
	if K != 0 {
		p = q
		C = K
		goto n
	}
	if B&A == 0 {
		k = q
		goto a
	}
	r = q
o:
	j = r + h
	aY = *(*int64)(unsafe.Add(a, uint32(j)))
	o = -1
	*(*int64)(unsafe.Add(a, uint32(j))) = aY ^ o
	L = j + 24
	aZ = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(L))) = aZ ^ o
	N = j + 16
	a0 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(N))) = a0 ^ o
	O = j + 8
	a1 = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(O))) = a1 ^ o
	k = r + 32
a:
	if k < y {
		goto p
	}
	i = k
q:
	if f <= i {
		goto b
	}
	Q = (f - i) & 3
	if Q != 0 {
		goto r
	}
	v = i
s:
	if 4294967292 < uint32(i-f) {
		goto b
	}
	g = v + h
	W = f - v
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = -1
	az = ay ^ n
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(az)
	X = g + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aB = aA ^ n
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aB)
	Y = g + 2
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aD = aC ^ n
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aD)
	Z = g + 3
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aF = aE ^ n
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aF)
	aa = 4
	ab = W - aa
	if ab != 0 {
		g = g + aa
		W = ab
		goto t
	}
b:
	m.StepsLeft = b
	return e
k:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	h = av
	goto l
m:
	r = l
	goto o
p:
	s = k
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = s + h
	a2 = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(P))) = a2 ^ -1
	t = s + 8
	if t < y {
		s = t
		goto u
	}
	i = t
	goto q
r:
	u = i
	R = Q
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = u + h
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	ax = aw ^ -1
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(ax)
	T = 1
	U = u + T
	V = R - T
	if V != 0 {
		u = U
		R = V
		goto v
	}
	v = U
	goto s
}
func Fn8093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, az, aA, aB, aC, aD, d, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, e, j, s, t, k, N, O, P, Q, R, aO, aP, aQ, aR, aS int32
	var aT, aU, u, aV, aW, S, T, aX, U, V, v, w, x, c, W, X int32
	var aY, y, aZ, a0, a1, z, Y, Z, a2, aa, a3, a4, ab, ac, a5, a6 int32
	var A, a7, ad, B, h, a8, ae, af, a9, ba, C, bb, bc, bd, be, bf int32
	var D, E, bg, l, bh, bi, bj, bk, bl, n, bm, bn, bo, bp, o, ag int32
	var ah, F, bq, br, bs, bt, bu, bv, bw, G, bx, by, ai, bz, p, i int32
	var bA, aj, H, bB, bC, I, bD, J, bE, bF, K, bG, L, bH, bI, bJ int32
	var ak, al, am, bK, bL, bM, bN, bO, bP, q, bQ, bR, bS, an, bT, bU int32
	var ao, ap, bV, aq, r, bW, ar, bX, as, bY, at, bZ, au, b0, b1, av int32
	var b2, aw, ax, ay, b3, b4, b5, b6, b7, b8, f, b9, ca, cb int32
	_ = bH
	g = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	e = l0
	j = l1
	s = l2
	t = l3
	k = l4
	N = g
	O = g
	P = g
	Q = g
	R = g
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	u = g
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	U = k
	V = N
	v = P
	w = Q
	x = R
k:
	c = U
	W = V
	X = O
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = m.G1
	if aY != 0 {
		goto m
	}
	y = base.B2i32(w == 0)
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	B = y
	h = X
p:
	a8 = m.G1
	ae = 0
	if base.B2i32(a8 == ae)|base.B2i32(u == ae) != 0 {
		goto q
	}
	C = B
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	E = c
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(u == 1) != 0 {
		goto u
	}
a:
	bU = m.G1
	if bU == 0 {
		goto v
	}
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 40
	aD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aE
	j = aN
	s = aF
	t = aG
	k = aH
	N = aI
	O = aJ
	P = aK
	Q = aL
	R = aM
	goto g
b:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ay
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = x
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 40
	m.StepsLeft = b
	return 0
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	u = aU
	goto i
j:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e+160))))
	S = aW & 3
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	T = e + 24
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aX
	V = S
	v = k & 8
	w = k & 1
	x = T
	goto k
m:
	y = W
	goto n
o:
	if y == 0 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(z+180)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z&8192 != 0 {
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	aa = a2
A:
	if aa == 0 {
		goto B
	}
	ac = z + 160
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	a6 = a5 & 127
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(a6)
	A = c + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a7 | 2
	ad = A
C:
	B = ad
	h = z
	goto p
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if a0&(a1^-1) == 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
z:
	aa = int32(uint32(Z)>>15) & 127
	goto A
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ab = a3 & (a4 ^ -1)
	if ab != 0 {
		ad = ab
		goto C
	}
	goto a
q:
	af = 1
	m.StepsLeft = b - 1
	a9 = Fn8013(m, h, af)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == af {
		aw = c
		ax = B
		ay = 0
		goto b
	}
	C = a9
	goto r
s:
	if C == 0 {
		goto D
	}
E:
	be = *(*int32)(unsafe.Add(a, uint32(h+248)))
	if be != 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+244)))
	D = bf
G:
	if D == 2 {
		goto a
	}
	E = D
	goto t
D:
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bd = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if bc&(bd^-1)&10 == 0 {
		goto a
	}
	goto E
F:
	D = 2
	goto G
u:
	l = 0
	bh = m.G1
	if bh == 2 {
		goto H
	}
	o = E
	ag = l
	ah = l
	F = l
I:
	bq = m.G1
	if bq == 2 {
		goto J
	}
	G = l
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	p = ag
	i = ah
M:
	bA = m.G1
	aj = 0
	if base.B2i32(bA == aj)|base.B2i32(G == aj) != 0 {
		goto N
	}
	I = p
O:
	bD = m.G1
	if bD != 0 {
		goto P
	}
	J = base.B2i32(I != 10)
Q:
	bE = m.G1
	if bE == 0 {
		goto R
	}
	K = I
S:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(G == 1) != 0 {
		goto T
	}
c:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = 1
	bT = m.G1
	if bT == an {
		aw = E
		ax = C
		ay = an
		goto b
	}
	goto a
H:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = bm
	ag = bp
	ah = bn
	F = bo
	goto I
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = am
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = al
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	goto d
J:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	G = bw
	goto K
L:
	by = m.G0
	ai = by - 16
	m.G0 = ai
	bz = *(*int32)(unsafe.Add(a, _consts[94]))
	p = bz
	i = ai
	goto M
N:
	H = 0
	m.StepsLeft = b - 1
	bB = Fn8762(m, o, p, H, H)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		ak = p
		al = F
		am = H
		goto e
	}
	I = bB
	goto O
P:
	J = F
	goto Q
R:
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	bF = *(*int32)(unsafe.Add(a, _consts[95]))
	K = bF
	goto S
T:
	L = 1
	m.StepsLeft = b - 1
	bH = Fn8625(m, o, K, L, i)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == L {
		ak = K
		al = J
		am = L
		goto e
	}
	goto c
U:
	m.G0 = i + 16
	goto d
v:
	if v == 0 {
		goto V
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+180)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap&8192 != 0 {
		goto W
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	aq = bV
X:
	if aq != 0 {
		m.StepsLeft = b
		return 0
	}
V:
	r = *(*int32)(unsafe.Add(a, uint32(x)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(r+84))))
	if bW == 0 {
		goto Y
	}
Z:
	goto w
W:
	aq = int32(uint32(ap)>>15) & 127
	goto X
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bX = *(*int32)(unsafe.Add(a, uint32(r+20)))
	as = ar & (bX ^ -1)
	if as != 0 {
		c = r
		W = as
		X = ar
		goto l
	}
	goto Z
x:
	*(*int32)(unsafe.Add(a, uint32(e+196))) = t
	*(*int32)(unsafe.Add(a, uint32(e+192))) = s
	*(*int32)(unsafe.Add(a, uint32(e+168))) = j
	at = e + 160
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = 1
	b0 = bZ&252 | au
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	av = b1 + 172
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = b2 + au
	m.StepsLeft = b
	return 1
}
func Fn8171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ba, bb, bc, bd, be, ac, bf, bg, bh, J, ad, ae, bi, bj, bk int32
	var bl, bm, bn, bo, bp, av, bq, br, bs, bt, bu, e, bv, bw, bx, by int32
	var bz, bA, bB, K, aw, af, ax, s, t, ag, bC, bD, bE, bF, bG, bH int32
	var bI, h, bJ, bK, ay, c, u, bL, az, L, bM, bN, bO, bP, bQ, N int32
	var bR, bS, bT, bU, d, i, v, aA, bV, bW, bX, bY, bZ, b0, b1, ah int32
	var b2, j, b3, b4, aB, aC, aD, O, P, b5, ai, aE, b6, aF, b7, b8 int32
	var b9, aG, ca, aH, Q, R, cb, cc, aj, cd, aI, ce, cf, aJ, aK, aL int32
	var aM, cg, ch, ci, cj, ck, cl, S, cm, cn, co, aN, cp, T, cq, aO int32
	var ak, k, cr, aP, cs, f, w, l, ct, aQ, cu, aR, cv, n, cw, cx int32
	var o, cy, aS, cz, p, cA, cB, cC, cD, cE, x, cF, cG, cH, cI, cJ int32
	var aT, aU, aV, al, U, cK, cL, cM, cN, cO, cP, cQ, V, cR, cS, aW int32
	var cT, cU, y, W, X, cV, aX, cW, aY, cX, cY, am, cZ, Y, c0, aZ int32
	var Z, c1, c2, a0, c3, z, c4, a1, a2, an, ao, c5, c6, c7, a3, c8 int32
	var a4, c9, ap, aq, ar, as, da, db, dc, dd, de, df, A, dg, dh, di int32
	var a5, dj, at, dk, B, dl, aa, dm, a6, dn, do, ab, dp, dq, dr, ds int32
	var dt, a7, du, q, dv, C, D, E, F, G, H, I, dw, dx, dy, dz int32
	var dA, dB, g, dC, dD, dE, a8, dF, a9, dG, dH, dI, dJ, dK, dL, dM int32
	var au, dN, dO, dP int32
	r = 0
	ba = m.G1
	if ba == 2 {
		goto i
	}
	J = l0
	ad = l1
	ae = l2
j:
	bi = m.G1
	bj = m.G1
	if bj == 2 {
		goto k
	}
	av = 0
l:
	if base.B2i32(bi == 0)|base.B2i32(av == 0) != 0 {
		goto m
	}
	a9 = J
n:
	dG = m.G1
	if dG == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	J = bf
	ad = bg
	ae = bh
	goto j
p:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(au))) = J
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ae
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	m.StepsLeft = b
	return 0
k:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	av = bp
	goto l
m:
	bq = m.G1
	if bq == 2 {
		goto q
	}
	K = ae
	aw = r
	af = r
	ax = r
	s = ad
	t = J
	ag = r
r:
	bC = m.G1
	if bC == 2 {
		goto s
	}
	h = r
t:
	bJ = m.G1
	if bJ == 0 {
		goto u
	}
	c = aw
	u = ax
v:
	bL = m.G1
	az = 0
	if base.B2i32(bL == az)|base.B2i32(h == az) != 0 {
		goto w
	}
	T = af
x:
	cq = m.G1
	if cq == 0 {
		goto y
	}
	ak = K
	k = ag
z:
	cr = m.G1
	if cr == 0 {
		goto A
	}
	f = ak
	w = T
	l = u
B:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	n = s
D:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	o = t
F:
	cy = m.G1
	if o != 0 {
		goto G
	}
	aS = 1
H:
	if aS != 0 {
		goto I
	}
	B = l
J:
	dl = m.G1
	if dl != 0 {
		goto K
	}
	aa = c + 4
L:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	ab = f
N:
	dp = m.G1
	if dp == 0 {
		goto O
	}
P:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	a7 = B
R:
	du = m.G1
	if du == 0 {
		goto S
	}
T:
	q = a7
a:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dF = m.G1
	if dF == 1 {
		goto p
	}
	a9 = a8
	goto n
q:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 28
	bu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	by = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = bB
	aw = bw
	af = bx
	ax = by
	s = bA
	t = bv
	ag = bz
	goto r
b:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = I
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 28
	a8 = 0
	goto e
s:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	h = bI
	goto t
u:
	bK = m.G0
	ay = bK - 16
	m.G0 = ay
	c = ay
	u = 2
	goto v
w:
	L = 0
	bM = m.G1
	if bM == 2 {
		goto V
	}
	d = K
	i = 18089328
	v = L
	aA = L
W:
	bV = m.G1
	if bV == 2 {
		goto X
	}
	ah = L
Y:
	b2 = m.G1
	if b2 != 0 {
		goto Z
	}
	j = base.B2i32(d == 0)
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	aD = L
	O = v
	P = j
ac:
	b5 = m.G1
	if b5 == 0 {
		goto ad
	}
ae:
	b6 = m.G1
	aF = 0
	if base.B2i32(b6 == aF)|base.B2i32(ah == aF) != 0 {
		goto af
	}
ag:
	b8 = m.G1
	if b8 == 0 {
		goto ah
	}
ai:
	b9 = m.G1
	if b9 == 0 {
		goto aj
	}
	Q = O
	R = P
c:
	cb = m.G1
	if cb == 0 {
		goto ak
	}
	aj = i
al:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(ah == 1) != 0 {
		goto am
	}
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cp = m.G1
	if cp == 1 {
		C = K
		D = af
		E = u
		F = s
		G = t
		H = ag
		I = 0
		goto b
	}
	T = aN
	goto x
V:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	bS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d = bR
	i = bS
	v = bU
	aA = bT
	goto W
g:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aM
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aK
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	aN = 0
	goto f
X:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ah = b1
	goto Y
Z:
	j = aA
	goto aa
ab:
	if j != 0 {
		Q = v
		R = j
		goto c
	}
	if d&3 != 0 {
		Q = v
		R = j
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b4&31 != 12 {
		Q = v
		R = j
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aC = aB & -2
	aD = aC
	O = aB
	P = aC
	goto ac
ad:
	ai = aD
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == ai {
		goto ai
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ai+52)))
	if aE != 0 {
		ai = aE
		goto ap
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4019(m, P, i)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		aJ = i
		aK = O
		aL = P
		aM = 0
		goto g
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aG = d + 20
	if O&1 != 0 {
		goto aq
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = ca
ar:
	aN = aH
	goto f
aq:
	aH = aG
	goto ar
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = cc
	goto al
am:
	m.StepsLeft = b - 1
	Fn4020(m, d, aj)
	a = m.M
	b = m.StepsLeft
	aI = 1
	ce = m.G1
	if ce == aI {
		aJ = aj
		aK = Q
		aL = R
		aM = aI
		goto g
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(T+160))))
	ak = aO
	k = aO & 16
	goto z
A:
	if k != 0 {
		q = u
		goto a
	}
	aP = 3
	if ak&aP == aP {
		q = u
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(T+24)))
	f = cs
	w = c + 12
	l = 2
	goto B
C:
	aQ = 0
	m.StepsLeft = b - 1
	cu = Fn9059(m, f, t, s, aQ, aQ, w)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cv = m.G1
	if cv == aR {
		C = f
		D = w
		E = l
		F = s
		G = t
		H = k
		I = aR
		goto b
	}
	n = cu
	goto D
E:
	if n < 0 {
		q = l
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = cx
	goto F
G:
	aS = cy
	goto H
I:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 2) != 0 {
		goto as
	}
	at = l
at:
	dk = m.G1
	if dk == 0 {
		q = at
		goto a
	}
	B = at
	goto J
as:
	p = 0
	cA = m.G1
	if cA == 2 {
		goto au
	}
	aT = p
	aU = p
	aV = p
	al = p
	U = p
av:
	cK = m.G1
	if cK == 2 {
		goto aw
	}
	V = p
ax:
	cR = m.G1
	if cR == 0 {
		goto ay
	}
	y = aT
	W = aU
	X = aV
az:
	cV = m.G1
	if W != 0 {
		goto aA
	}
	aX = 1
aB:
	if aX != 0 {
		goto aC
	}
	Y = y
aD:
	c0 = m.G1
	if c0 == 0 {
		goto aE
	}
	Z = W
aF:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(V == 1) != 0 {
		goto aG
	}
	z = Y
aH:
	c4 = m.G1
	if c4 == 0 {
		goto aI
	}
	an = Z
	ao = U
aJ:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(V == 2) != 0 {
		goto aK
	}
	a3 = al
aL:
	c8 = m.G1
	if c8 == 0 {
		goto aM
	}
aN:
	a4 = z
aO:
	c9 = m.G1
	if c9 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dj = m.G1
	if dj == 1 {
		C = f
		D = w
		E = l
		F = n
		G = o
		H = k
		I = 2
		goto b
	}
	at = a5
	goto at
au:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aT = cF
	aU = cG
	aV = cH
	al = cJ
	U = cI
	goto av
d:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = as
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ap
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = al
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 20
	a5 = 0
	goto h
aw:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	V = cQ
	goto ax
ay:
	cS = m.G0
	aW = cS - 16
	m.G0 = aW
	cT = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	cU = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	y = cT
	W = base.B2i32(cU == 0)
	X = aW
	goto az
aA:
	aX = cV
	goto aB
aC:
	cW = m.G1
	aY = 0
	if base.B2i32(cW == aY)|base.B2i32(V == aY) != 0 {
		goto aQ
	}
	am = y
aR:
	cZ = m.G1
	if cZ == 0 {
		a4 = am
		goto aO
	}
	Y = am
	goto aD
aQ:
	m.StepsLeft = b - 1
	cX = Fn4463(m, y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		ap = y
		aq = W
		ar = U
		as = 0
		goto d
	}
	am = cX
	goto aR
aE:
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aZ
	Z = aZ
	goto aF
aG:
	m.StepsLeft = b - 1
	c2 = Fn4462(m, Z, Y, 7, 24)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	c3 = m.G1
	if c3 == a0 {
		ap = Y
		aq = Z
		ar = U
		as = a0
		goto d
	}
	z = c2
	goto aH
aI:
	a1 = z + 20
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = z + 12
	*(*int64)(unsafe.Add(a, uint32(a2))) = 0
	an = a1
	ao = a2
	goto aJ
aK:
	m.StepsLeft = b - 1
	c6 = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		ap = z
		aq = an
		ar = ao
		as = 2
		goto d
	}
	a3 = c6
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = a3
	goto aN
aP:
	m.G0 = X + 16
	a5 = a4
	goto h
K:
	aa = w
	goto L
M:
	a6 = 0
	m.StepsLeft = b - 1
	dn = Fn9052(m, f, n, o, aa, a6, a6)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		C = f
		D = aa
		E = B
		F = n
		G = o
		H = k
		I = 3
		goto b
	}
	ab = dn
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dq != 0 {
		q = B
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	ds = Fn9054(m, ab)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		C = ab
		D = aa
		E = B
		F = n
		G = o
		H = k
		I = 4
		goto b
	}
	a7 = ds
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	goto T
U:
	m.G0 = c + 16
	a8 = q
	goto e
o:
	m.StepsLeft = b
	return a9
}
func Fn8172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ba, bb, bc, bd, be, ac, bf, bg, bh, J, ad, ae, bi, bj, bk int32
	var bl, bm, bn, bo, bp, av, bq, br, bs, bt, bu, e, bv, bw, bx, by int32
	var bz, bA, bB, K, aw, af, ax, s, t, ag, bC, bD, bE, bF, bG, bH int32
	var bI, h, bJ, bK, ay, c, u, bL, az, L, bM, bN, bO, bP, bQ, N int32
	var bR, bS, bT, bU, d, i, v, aA, bV, bW, bX, bY, bZ, b0, b1, ah int32
	var b2, j, b3, b4, aB, aC, aD, O, P, b5, ai, aE, b6, aF, b7, b8 int32
	var b9, aG, ca, aH, Q, R, cb, cc, aj, cd, aI, ce, cf, aJ, aK, aL int32
	var aM, cg, ch, ci, cj, ck, cl, S, cm, cn, co, aN, cp, T, cq, aO int32
	var ak, k, cr, aP, cs, f, w, l, ct, aQ, cu, aR, cv, n, cw, cx int32
	var o, cy, aS, cz, p, cA, cB, cC, cD, cE, x, cF, cG, cH, cI, cJ int32
	var aT, aU, aV, al, U, cK, cL, cM, cN, cO, cP, cQ, V, cR, cS, aW int32
	var cT, cU, y, W, X, cV, aX, cW, aY, cX, cY, am, cZ, Y, c0, aZ int32
	var Z, c1, c2, a0, c3, z, c4, a1, a2, an, ao, c5, c6, c7, a3, c8 int32
	var a4, c9, ap, aq, ar, as, da, db, dc, dd, de, df, A, dg, dh, di int32
	var a5, dj, at, dk, B, dl, aa, dm, a6, dn, do, ab, dp, dq, dr, ds int32
	var dt, a7, du, q, dv, C, D, E, F, G, H, I, dw, dx, dy, dz int32
	var dA, dB, g, dC, dD, dE, a8, dF, a9, dG, dH, dI, dJ, dK, dL, dM int32
	var au, dN, dO, dP int32
	r = 0
	ba = m.G1
	if ba == 2 {
		goto i
	}
	J = l0
	ad = l1
	ae = l2
j:
	bi = m.G1
	bj = m.G1
	if bj == 2 {
		goto k
	}
	av = 0
l:
	if base.B2i32(bi == 0)|base.B2i32(av == 0) != 0 {
		goto m
	}
	a9 = J
n:
	dG = m.G1
	if dG == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	J = bf
	ad = bg
	ae = bh
	goto j
p:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(au))) = J
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ae
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	m.StepsLeft = b
	return 0
k:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	av = bp
	goto l
m:
	bq = m.G1
	if bq == 2 {
		goto q
	}
	K = ae
	aw = r
	af = r
	ax = r
	s = ad
	t = J
	ag = r
r:
	bC = m.G1
	if bC == 2 {
		goto s
	}
	h = r
t:
	bJ = m.G1
	if bJ == 0 {
		goto u
	}
	c = aw
	u = ax
v:
	bL = m.G1
	az = 0
	if base.B2i32(bL == az)|base.B2i32(h == az) != 0 {
		goto w
	}
	T = af
x:
	cq = m.G1
	if cq == 0 {
		goto y
	}
	ak = K
	k = ag
z:
	cr = m.G1
	if cr == 0 {
		goto A
	}
	f = ak
	w = T
	l = u
B:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	n = s
D:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	o = t
F:
	cy = m.G1
	if o != 0 {
		goto G
	}
	aS = 1
H:
	if aS != 0 {
		goto I
	}
	B = l
J:
	dl = m.G1
	if dl != 0 {
		goto K
	}
	aa = c + 4
L:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	ab = f
N:
	dp = m.G1
	if dp == 0 {
		goto O
	}
P:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	a7 = B
R:
	du = m.G1
	if du == 0 {
		goto S
	}
T:
	q = a7
a:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dF = m.G1
	if dF == 1 {
		goto p
	}
	a9 = a8
	goto n
q:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 28
	bu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	by = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = bB
	aw = bw
	af = bx
	ax = by
	s = bA
	t = bv
	ag = bz
	goto r
b:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = I
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 28
	a8 = 0
	goto e
s:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	h = bI
	goto t
u:
	bK = m.G0
	ay = bK - 16
	m.G0 = ay
	c = ay
	u = 2
	goto v
w:
	L = 0
	bM = m.G1
	if bM == 2 {
		goto V
	}
	d = K
	i = 18089328
	v = L
	aA = L
W:
	bV = m.G1
	if bV == 2 {
		goto X
	}
	ah = L
Y:
	b2 = m.G1
	if b2 != 0 {
		goto Z
	}
	j = base.B2i32(d == 0)
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	aD = L
	O = v
	P = j
ac:
	b5 = m.G1
	if b5 == 0 {
		goto ad
	}
ae:
	b6 = m.G1
	aF = 0
	if base.B2i32(b6 == aF)|base.B2i32(ah == aF) != 0 {
		goto af
	}
ag:
	b8 = m.G1
	if b8 == 0 {
		goto ah
	}
ai:
	b9 = m.G1
	if b9 == 0 {
		goto aj
	}
	Q = O
	R = P
c:
	cb = m.G1
	if cb == 0 {
		goto ak
	}
	aj = i
al:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(ah == 1) != 0 {
		goto am
	}
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cp = m.G1
	if cp == 1 {
		C = K
		D = af
		E = u
		F = s
		G = t
		H = ag
		I = 0
		goto b
	}
	T = aN
	goto x
V:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	bS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d = bR
	i = bS
	v = bU
	aA = bT
	goto W
g:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aM
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aK
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	aN = 0
	goto f
X:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ah = b1
	goto Y
Z:
	j = aA
	goto aa
ab:
	if j != 0 {
		Q = v
		R = j
		goto c
	}
	if d&3 != 0 {
		Q = v
		R = j
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b4&31 != 12 {
		Q = v
		R = j
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aC = aB & -2
	aD = aC
	O = aB
	P = aC
	goto ac
ad:
	ai = aD
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == ai {
		goto ai
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ai+52)))
	if aE != 0 {
		ai = aE
		goto ap
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4019(m, P, i)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		aJ = i
		aK = O
		aL = P
		aM = 0
		goto g
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aG = d + 20
	if O&1 != 0 {
		goto aq
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = ca
ar:
	aN = aH
	goto f
aq:
	aH = aG
	goto ar
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = cc
	goto al
am:
	m.StepsLeft = b - 1
	Fn4020(m, d, aj)
	a = m.M
	b = m.StepsLeft
	aI = 1
	ce = m.G1
	if ce == aI {
		aJ = aj
		aK = Q
		aL = R
		aM = aI
		goto g
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(T+160))))
	ak = aO
	k = aO & 16
	goto z
A:
	if k != 0 {
		q = u
		goto a
	}
	aP = 3
	if ak&aP == aP {
		q = u
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(T+24)))
	f = cs
	w = c + 12
	l = 2
	goto B
C:
	aQ = 0
	m.StepsLeft = b - 1
	cu = Fn9059(m, f, t, s, aQ, aQ, w)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cv = m.G1
	if cv == aR {
		C = f
		D = w
		E = l
		F = s
		G = t
		H = k
		I = aR
		goto b
	}
	n = cu
	goto D
E:
	if n < 0 {
		q = l
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = cx
	goto F
G:
	aS = cy
	goto H
I:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 2) != 0 {
		goto as
	}
	at = l
at:
	dk = m.G1
	if dk == 0 {
		q = at
		goto a
	}
	B = at
	goto J
as:
	p = 0
	cA = m.G1
	if cA == 2 {
		goto au
	}
	aT = p
	aU = p
	aV = p
	al = p
	U = p
av:
	cK = m.G1
	if cK == 2 {
		goto aw
	}
	V = p
ax:
	cR = m.G1
	if cR == 0 {
		goto ay
	}
	y = aT
	W = aU
	X = aV
az:
	cV = m.G1
	if W != 0 {
		goto aA
	}
	aX = 1
aB:
	if aX != 0 {
		goto aC
	}
	Y = y
aD:
	c0 = m.G1
	if c0 == 0 {
		goto aE
	}
	Z = W
aF:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(V == 1) != 0 {
		goto aG
	}
	z = Y
aH:
	c4 = m.G1
	if c4 == 0 {
		goto aI
	}
	an = Z
	ao = U
aJ:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(V == 2) != 0 {
		goto aK
	}
	a3 = al
aL:
	c8 = m.G1
	if c8 == 0 {
		goto aM
	}
aN:
	a4 = z
aO:
	c9 = m.G1
	if c9 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dj = m.G1
	if dj == 1 {
		C = f
		D = w
		E = l
		F = n
		G = o
		H = k
		I = 2
		goto b
	}
	at = a5
	goto at
au:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aT = cF
	aU = cG
	aV = cH
	al = cJ
	U = cI
	goto av
d:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = as
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ap
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = al
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 20
	a5 = 0
	goto h
aw:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	V = cQ
	goto ax
ay:
	cS = m.G0
	aW = cS - 16
	m.G0 = aW
	cT = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	cU = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	y = cT
	W = base.B2i32(cU == 0)
	X = aW
	goto az
aA:
	aX = cV
	goto aB
aC:
	cW = m.G1
	aY = 0
	if base.B2i32(cW == aY)|base.B2i32(V == aY) != 0 {
		goto aQ
	}
	am = y
aR:
	cZ = m.G1
	if cZ == 0 {
		a4 = am
		goto aO
	}
	Y = am
	goto aD
aQ:
	m.StepsLeft = b - 1
	cX = Fn4463(m, y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		ap = y
		aq = W
		ar = U
		as = 0
		goto d
	}
	am = cX
	goto aR
aE:
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aZ
	Z = aZ
	goto aF
aG:
	m.StepsLeft = b - 1
	c2 = Fn4462(m, Z, Y, 7, 24)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	c3 = m.G1
	if c3 == a0 {
		ap = Y
		aq = Z
		ar = U
		as = a0
		goto d
	}
	z = c2
	goto aH
aI:
	a1 = z + 20
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = z + 12
	*(*int64)(unsafe.Add(a, uint32(a2))) = 0
	an = a1
	ao = a2
	goto aJ
aK:
	m.StepsLeft = b - 1
	c6 = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		ap = z
		aq = an
		ar = ao
		as = 2
		goto d
	}
	a3 = c6
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = a3
	goto aN
aP:
	m.G0 = X + 16
	a5 = a4
	goto h
K:
	aa = w
	goto L
M:
	a6 = 0
	m.StepsLeft = b - 1
	dn = Fn9052(m, f, n, o, aa, a6, a6)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		C = f
		D = aa
		E = B
		F = n
		G = o
		H = k
		I = 3
		goto b
	}
	ab = dn
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dq != 0 {
		q = B
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	ds = Fn9057(m, ab)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		C = ab
		D = aa
		E = B
		F = n
		G = o
		H = k
		I = 4
		goto b
	}
	a7 = ds
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	goto T
U:
	m.G0 = c + 16
	a8 = q
	goto e
o:
	m.StepsLeft = b
	return a9
}
func Fn8296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cv, cw, cx, ba, bb, bc, cy, bd, be, d, t, aw, bf, ax, ay int64
	var bg, bh, e, az, bi, U, bj, aA, cz, cA, l, bk, bl, i, aB, V int64
	var n, W, bm, bn, bo, bp, bq, X, Y, G, aC, Z, aa, H, o, u int64
	var v, ab, I, cB, cC, p, br, bs, j, ac, aD, aE, cD, cE, q, bt int64
	var bu, k, aF, ad, aG, ae, af, ag, w, x, y int64
	var cF, cG, cH, cI, cJ, z, cK, cL, cM, J, aH, r, cN, cO, cP, cQ int32
	var cR, cS, cT, s, cU, ah, cV, ai, cW, aj, cX, K, cY, cZ, bv, bw int32
	var c0, c1, c2, c3, c4, c5, c6, bx, c7, c8, c9, da, db, dc, dd, by int32
	var de, df, aI, dg, bz, bA, dh, di, dj, dk, dl, dm, dn, bB, do, dp int32
	var dq, dr, ds, dt, du, dv, bC, aJ, dw, bD, dx, dy, dz, dA, dB, aK int32
	var dC, bE, dD, dE, dF, dG, dH, dI, dJ, bF, dK, bG, dL, ak, dM, bH int32
	var bI, dN, dO, f, dP, bJ, bK, bL, dQ, bM, dR, dS, dT, dU, dV, dW int32
	var dX, aL, dY, dZ, d0, aM, bN, d1, bO, d2, bP, d3, d4, bQ, bR, bS int32
	var aN, bT, al, d5, bU, d6, d7, bV, bW, d8, aO, d9, bX, bY, am, aP int32
	var ea, bZ, eb, ec, ed, ee, ef, aQ, eg, b0, eh, ei, ej, ek, el, em int32
	var en, b1, eo, b2, ep, an, eq, b3, b4, er, es, g, et, b5, b6, b7 int32
	var eu, b8, ev, ew, ex, ey, ez, eA, eB, aR, eC, eD, eE, aS, eF, aT int32
	var eG, aU, aV, eH, b9, eI, eJ, eK, eL, eM, aW, eN, ca, eO, eP, eQ int32
	var eR, eS, eT, eU, cb, eV, cc, eW, ao, eX, cd, ce, eY, eZ, h, e0 int32
	var cf, cg, ch, e1, ci, e2, e3, e4, e5, e6, e7, e8, aX, e9, fa, fb int32
	var aY, fc, cj, aZ, a0, fd, ck, L, N, fe, ap, ff, fg, fh, fi, fj int32
	var aq, fk, fl, fm, fn, c, A, cl, ar, fo, fp, fq, fr, fs, ft, fu int32
	var as, fv, fw, cm, a1, O, fx, P, a2, a3, Q, at, cn, co, cp, B int32
	var fy, fz, fA, cq, fB, fC, a4, fD, R, fE, fF, a5, fG, fH, cr, au int32
	var S, fI, cs, ct, fJ, fK, fL, a6, a7, a8, fM, fN, fO, fP, fQ, fR int32
	var av, fS, fT, fU, cu, fV, a9, fW, fX, C, D, E, fY, fZ, f0, f1 int32
	var f2, f3, F, f4, f5, f6 int32
	T = 0
	cF = m.G1
	if cF == 2 {
		goto p
	}
	J = l0
	aH = l1
	r = l2
	ba = T
	bb = T
	bc = T
q:
	cN = m.G1
	if cN == 2 {
		goto r
	}
	s = 0
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	ah = aH
	d = ba
	t = bb
	aw = bc
u:
	cV = m.G1
	if cV == 0 {
		goto v
	}
	ai = ah
	ax = aw
w:
	cW = m.G1
	if cW == 0 {
		goto x
	}
	aj = ai
	e = t
	az = ax
	bi = T
y:
	cX = m.G1
	if cX == 0 {
		goto z
	}
	K = aj
	U = az
A:
	cY = m.G1
	if cY == 0 {
		goto B
	}
C:
	cZ = m.G1
	bv = 0
	if base.B2i32(cZ == bv)|base.B2i32(s == bv) != 0 {
		goto D
	}
E:
	du = m.G1
	if du == 0 {
		goto F
	}
G:
	dv = m.G1
	if dv == 0 {
		goto H
	}
	aJ = K
	aA = U
I:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(s == 1) != 0 {
		goto J
	}
	bO = aJ
K:
	d2 = m.G1
	if d2 == 0 {
		goto L
	}
	bP = bO
	aB = aA
M:
	d3 = m.G1
	if d3 == 0 {
		goto N
	}
	bT = bP
	bo = d
	bp = e
	bq = aB
O:
	al = bT
	X = bo
	Y = bp
	G = bq
b:
	d5 = m.G1
	if d5 == 0 {
		goto P
	}
	bU = al
	aC = X
	Z = Y
	aa = G
Q:
	d6 = m.G1
	if d6 == 0 {
		goto R
	}
	bW = bU
	o = aC
	u = Z
	v = aa
S:
	d8 = m.G1
	if d8 == 0 {
		goto T
	}
	am = bW
	aP = r
	I = u
U:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(s == 2) != 0 {
		goto V
	}
	aT = aP
W:
	eG = m.G1
	if eG == 0 {
		L = am
		N = aT
		ae = o
		af = I
		ag = v
		goto i
	}
	aU = am
	aV = aT
	ac = o
	aD = I
	aE = v
X:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(s == 3) != 0 {
		goto Y
	}
	cj = aU
Z:
	aZ = aV
	aF = ac
	ad = aD
	aG = aE
	a0 = cj
j:
	fd = m.G1
	if fd != 0 {
		goto aa
	}
	ck = base.I32_wrap_i64(ad)
ab:
	L = a0
	N = ck
	ae = aF
	af = ad
	ag = aG
i:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(s == 4) != 0 {
		goto ac
	}
	a9 = L
ad:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(s == 5) != 0 {
		goto ae
	}
k:
	m.StepsLeft = b
	return
p:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 36
	cJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	cL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(z)+12))
	cw = *(*int64)(unsafe.Add(a, uint32(z)+20))
	cx = *(*int64)(unsafe.Add(a, uint32(z)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	J = cK
	aH = cM
	r = cL
	ba = cv
	bb = cw
	bc = cx
	goto q
a:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = E
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(F))) = J
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(F)+28)) = y
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 36
	m.StepsLeft = b
	return
r:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	s = cT
	goto s
t:
	cy = *(*int64)(unsafe.Add(a, uint32(r)))
	bd = *(*int64)(unsafe.Add(a, uint32(aH)))
	be = bd & 1
	ah = base.B2i32(be == 0)
	d = bd
	t = cy
	aw = be
	goto u
v:
	if ah != 0 {
		bW = ah
		o = d
		u = t
		v = aw
		goto S
	}
	bf = t & 1
	ai = base.B2i32(bf == 0)
	ax = bf
	goto w
x:
	if ai != 0 {
		bU = ai
		aC = d
		Z = t
		aa = ax
		goto Q
	}
	ay = 1
	bg = t >> (uint(ay) % 64)
	bh = bg + ay
	aj = base.B2i32(2 < uint64(bh))
	e = bg
	az = ay
	bi = bh
	goto y
z:
	if aj != 0 {
		bP = aj
		aB = az
		goto M
	}
	K = base.I32_wrap_i64(bi)
	U = e
	goto A
B:
	switch K - 1 {
	case 0:
	case 1:
		al = K
		X = d
		Y = e
		G = U
		goto b
	default:
		goto G
	}
	goto C
D:
	bw = 0
	c0 = m.G1
	if c0 == 2 {
		goto af
	}
	bx = bw
ag:
	c7 = m.G1
	if c7 == 2 {
		goto ah
	}
	by = bw
ai:
	de = m.G1
	if de == 0 {
		goto aj
	}
	aI = bx
ak:
	dg = m.G1
	bz = 0
	if base.B2i32(dg == bz)|base.B2i32(by == bz) != 0 {
		goto al
	}
am:
	di = m.G1
	if di == 0 {
		goto an
	}
ao:
	dt = m.G1
	if dt == 1 {
		C = K
		D = r
		w = d
		x = e
		y = U
		E = 0
		goto a
	}
	goto E
af:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bx = c6
	goto ag
ap:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bA
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + bB
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aI
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + bB
	goto ao
ah:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	by = dd
	goto ai
aj:
	df = *(*int32)(unsafe.Add(a, _consts[96]))
	aI = df
	goto ak
al:
	bA = 0
	m.StepsLeft = b - 1
	Fn3993(m, aI, 16951680, bA)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bj = 1
	bC = base.B2i32(-9223372036854775807 < d)
	if -9223372036854775807 < d {
		al = bC
		X = d
		Y = e
		G = bj
		goto b
	}
	aJ = bC
	aA = bj
	goto I
J:
	bD = 0
	dx = m.G1
	if dx == 2 {
		goto aq
	}
	l = 4611686018427387904
	bE = bD
	bk = 0
ar:
	dD = m.G1
	if dD == 2 {
		goto as
	}
	bF = bD
at:
	dK = m.G1
	if dK == 0 {
		goto au
	}
	ak = bE
	i = bk
av:
	dM = m.G1
	bH = 0
	if base.B2i32(dM == bH)|base.B2i32(bF == bH) != 0 {
		goto aw
	}
	f = ak
ax:
	dP = m.G1
	if dP == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = 1
	d1 = m.G1
	if d1 == bN {
		C = aJ
		D = r
		w = d
		x = e
		y = aA
		E = bN
		goto a
	}
	bO = aM
	goto K
aq:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 20
	dB = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dB)))
	cz = *(*int64)(unsafe.Add(a, uint32(aK)))
	cA = *(*int64)(unsafe.Add(a, uint32(aK)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	l = cz
	bE = dC
	bk = cA
	goto ar
az:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = l
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(aL)+12)) = i
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	aM = 0
	goto c
as:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bF = dJ
	goto at
au:
	if !(uint64(l+1073741824) <= 2147483647) {
		bl = l >> 63
		dL = *(*int32)(unsafe.Add(a, _consts[7]))
		ak = dL
		i = bl ^ l - bl
		goto av
	}
	bG = 1
	aM = base.I32_wrap_i64(l)<<(uint(bG)%32) | bG
	goto c
aw:
	bI = 1
	m.StepsLeft = b - 1
	dN = Fn3252(m, ak, 2, bI)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == bI {
		goto az
	}
	f = dN
	goto ax
ay:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if bJ&16384 != 0 {
		goto aA
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(dQ))) = i
	if 4294967296 <= uint64(i) {
		goto aB
	}
	bM = base.B2i32(base.I32_wrap_i64(i) != 0)
aC:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bM
aD:
	if l < 0 {
		goto aE
	}
aF:
	aM = f
	goto c
aA:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = i
	if base.I32_wrap_i64(i) != 0 {
		goto aG
	}
	bK = 0
aH:
	if 4294967296 <= uint64(i) {
		goto aI
	}
	bL = bK
aJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ&-16744449 | bL
	goto aD
aG:
	bK = 32768
	goto aH
aI:
	bL = 65536
	goto aJ
aB:
	bM = 2
	goto aC
aE:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dR & -8193
	goto aF
L:
	*(*int64)(unsafe.Add(a, uint32(J))) = 1
	m.StepsLeft = b
	return
N:
	V = d >> 1
	d4 = base.B2i32(V == 0)
	if V == 0 {
		al = d4
		X = V
		Y = e
		G = aB
		goto b
	}
	n = base.I64_rem_s(V, e)
	if 0 < e {
		goto aK
	}
	bR = base.B2i32(n <= 0)
	if n <= 0 {
		aN = bR
		W = n
		goto l
	}
	bS = bR
aL:
	aN = bS
	W = n + e
l:
	bm = 1
	bn = W << (uint(bm) % 64)
	bT = aN
	bo = W
	bp = bn
	bq = bn | bm
	goto O
aK:
	bQ = base.B2i32(n < 0)
	if n < 0 {
		bS = bQ
		goto aL
	}
	aN = bQ
	W = n
	goto l
P:
	*(*int64)(unsafe.Add(a, uint32(J))) = G
	m.StepsLeft = b
	return
R:
	H = aC >> 1
	d7 = base.B2i32(2147483647 < uint64(H+1073741824))
	if 2147483647 < uint64(H+1073741824) {
		aU = d7
		aV = r
		ac = H
		aD = Z
		aE = aa
		goto X
	}
	bV = 1
	aZ = r
	aF = H
	ad = Z
	aG = aa
	a0 = base.I32_wrap_i64(H)<<(uint(bV)%32) | bV
	goto j
T:
	aO = base.I32_wrap_i64(o)
	d9 = base.B2i32(u&1 == 0)
	if u&1 == 0 {
		aZ = d9
		aF = o
		ad = u
		aG = v
		a0 = aO
		goto j
	}
	ab = u >> 1
	bX = base.B2i32(2147483647 < uint64(ab+1073741824))
	if bX != 0 {
		am = aO
		aP = bX
		I = ab
		goto U
	}
	bY = 1
	L = aO
	N = base.I32_wrap_i64(ab)<<(uint(bY)%32) | bY
	ae = o
	af = ab
	ag = v
	goto i
V:
	bZ = 0
	eb = m.G1
	if eb == 2 {
		goto aM
	}
	p = I
	b0 = bZ
	br = 0
aN:
	eh = m.G1
	if eh == 2 {
		goto aO
	}
	b1 = bZ
aP:
	eo = m.G1
	if eo == 0 {
		goto aQ
	}
	an = b0
	j = br
aR:
	eq = m.G1
	b3 = 0
	if base.B2i32(eq == b3)|base.B2i32(b1 == b3) != 0 {
		goto aS
	}
	g = an
aT:
	et = m.G1
	if et == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eF = m.G1
	if eF == 1 {
		C = am
		D = aP
		w = o
		x = I
		y = v
		E = 2
		goto a
	}
	aT = aS
	goto W
aM:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 20
	ef = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ef)))
	cB = *(*int64)(unsafe.Add(a, uint32(aQ)))
	cC = *(*int64)(unsafe.Add(a, uint32(aQ)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	p = cB
	b0 = eg
	br = cC
	goto aN
aV:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = p
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(aR)+12)) = j
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 20
	aS = 0
	goto d
aO:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	b1 = en
	goto aP
aQ:
	if !(uint64(p+1073741824) <= 2147483647) {
		bs = p >> 63
		ep = *(*int32)(unsafe.Add(a, _consts[7]))
		an = ep
		j = bs ^ p - bs
		goto aR
	}
	b2 = 1
	aS = base.I32_wrap_i64(p)<<(uint(b2)%32) | b2
	goto d
aS:
	b4 = 1
	m.StepsLeft = b - 1
	er = Fn3252(m, an, 2, b4)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == b4 {
		goto aV
	}
	g = er
	goto aT
aU:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b5&16384 != 0 {
		goto aW
	}
	eu = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int64)(unsafe.Add(a, uint32(eu))) = j
	if 4294967296 <= uint64(j) {
		goto aX
	}
	b8 = base.B2i32(base.I32_wrap_i64(j) != 0)
aY:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = b8
aZ:
	if p < 0 {
		goto a0
	}
a1:
	aS = g
	goto d
aW:
	*(*int64)(unsafe.Add(a, uint32(g+12))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto a2
	}
	b6 = 0
a3:
	if 4294967296 <= uint64(j) {
		goto a4
	}
	b7 = b6
a5:
	*(*int32)(unsafe.Add(a, uint32(g))) = b5&-16744449 | b7
	goto aZ
a2:
	b6 = 32768
	goto a3
a4:
	b7 = 65536
	goto a5
aX:
	b8 = 2
	goto aY
a0:
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ev & -8193
	goto a1
Y:
	b9 = 0
	eI = m.G1
	if eI == 2 {
		goto a6
	}
	q = ac
	ca = b9
	bt = 0
a7:
	eO = m.G1
	if eO == 2 {
		goto a8
	}
	cb = b9
a9:
	eV = m.G1
	if eV == 0 {
		goto ba
	}
	ao = ca
	k = bt
bb:
	eX = m.G1
	cd = 0
	if base.B2i32(eX == cd)|base.B2i32(cb == cd) != 0 {
		goto bc
	}
	h = ao
bd:
	e0 = m.G1
	if e0 == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fc = m.G1
	if fc == 1 {
		C = aU
		D = aV
		w = ac
		x = aD
		y = aE
		E = 3
		goto a
	}
	cj = aY
	goto Z
a6:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 20
	eM = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(eM)))
	cD = *(*int64)(unsafe.Add(a, uint32(aW)))
	cE = *(*int64)(unsafe.Add(a, uint32(aW)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	q = cD
	ca = eN
	bt = cE
	goto a7
bf:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int64)(unsafe.Add(a, uint32(aX))) = q
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(aX)+12)) = k
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 20
	aY = 0
	goto e
a8:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	cb = eU
	goto a9
ba:
	if !(uint64(q+1073741824) <= 2147483647) {
		bu = q >> 63
		eW = *(*int32)(unsafe.Add(a, _consts[7]))
		ao = eW
		k = bu ^ q - bu
		goto bb
	}
	cc = 1
	aY = base.I32_wrap_i64(q)<<(uint(cc)%32) | cc
	goto e
bc:
	ce = 1
	m.StepsLeft = b - 1
	eY = Fn3252(m, ao, 2, ce)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == ce {
		goto bf
	}
	h = eY
	goto bd
be:
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if cf&16384 != 0 {
		goto bg
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(e1))) = k
	if 4294967296 <= uint64(k) {
		goto bh
	}
	ci = base.B2i32(base.I32_wrap_i64(k) != 0)
bi:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = ci
bj:
	if q < 0 {
		goto bk
	}
bl:
	aY = h
	goto e
bg:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = k
	if base.I32_wrap_i64(k) != 0 {
		goto bm
	}
	cg = 0
bn:
	if 4294967296 <= uint64(k) {
		goto bo
	}
	ch = cg
bp:
	*(*int32)(unsafe.Add(a, uint32(h))) = cf&-16744449 | ch
	goto bj
bm:
	cg = 32768
	goto bn
bo:
	ch = 65536
	goto bp
bh:
	ci = 2
	goto bi
bk:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e2 & -8193
	goto bl
aa:
	ck = aZ
	goto ab
ac:
	ap = 0
	ff = m.G1
	if ff == 2 {
		goto bq
	}
	c = L
	A = N
	cl = ap
	ar = ap
br:
	fo = m.G1
	if fo == 2 {
		goto bs
	}
	as = ap
bt:
	fv = m.G1
	if fv == 0 {
		goto bu
	}
	a1 = ap
	O = cl
bv:
	fx = m.G1
	if fx == 0 {
		goto bw
	}
	cp = a1
	B = ar
bx:
	fy = m.G1
	if fy == 0 {
		goto by
	}
bz:
	fA = m.G1
	cq = 0
	if base.B2i32(fA == cq)|base.B2i32(as == cq) != 0 {
		goto bA
	}
	a4 = B
bB:
	fD = m.G1
	if fD == 0 {
		au = c
		S = a4
		goto f
	}
	R = a4
g:
	fE = m.G1
	if fE == 0 {
		goto bC
	}
bD:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(as == 1) != 0 {
		goto bE
	}
	cr = R
bF:
	au = c
	S = cr
f:
	fI = m.G1
	if fI == 0 {
		goto bG
	}
	cs = au
	ct = S
bH:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(as == 2) != 0 {
		goto bI
	}
bJ:
	fL = m.G1
	if fL == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fV = m.G1
	if fV == 1 {
		C = L
		D = N
		w = ae
		x = af
		y = ag
		E = 4
		goto a
	}
	a9 = cu
	goto ad
bq:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 16
	fj = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(aq)))
	fl = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	c = fk
	A = fl
	cl = fn
	ar = fm
	goto br
h:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = a8
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a6
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = O
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 16
	cu = 0
	goto m
bs:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	as = fu
	goto bt
bu:
	fw = m.G0
	cm = fw - 16
	m.G0 = cm
	a1 = base.B2i32(A&1 == 0)
	O = cm
	goto bv
bw:
	if a1 != 0 {
		co = ar
		goto n
	}
	P = A >> 1
	if P == 0 {
		cs = c
		ct = ar
		goto bH
	}
	a2 = 1
	if c&a2 == 0 {
		co = a2
		goto n
	}
	a3 = c >> 1
	if base.B2i32(a3 == -1073741824)&base.B2i32(P == -1) != 0 {
		au = a3
		S = a2
		goto f
	}
	Q = base.I32_rem_s(a3, P)
	if 0 < P {
		goto bL
	}
	if Q <= 0 {
		at = Q
		goto o
	}
bM:
	at = Q + P
o:
	cn = 1
	au = at
	S = at<<(uint(cn)%32) | cn
	goto f
n:
	cp = base.B2i32(c == 0)
	B = co
	goto bx
bL:
	if Q < 0 {
		goto bM
	}
	at = Q
	goto o
by:
	if cp != 0 {
		R = B
		goto g
	}
	if c&3 != 0 {
		R = B
		goto g
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if fz&31 != 10 {
		R = B
		goto g
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	fB = Fn3322(m, c, A)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		a6 = c
		a7 = B
		a8 = 0
		goto h
	}
	a4 = fB
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(O))) = A
	goto bD
bE:
	a5 = 1
	m.StepsLeft = b - 1
	fG = Fn8625(m, c, 37, a5, O)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == a5 {
		a6 = c
		a7 = R
		a8 = a5
		goto h
	}
	cr = fG
	goto bF
bG:
	m.G0 = O + 16
	cu = S
	goto m
bI:
	m.StepsLeft = b - 1
	Fn5876(m)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		a6 = cs
		a7 = ct
		a8 = 2
		goto h
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn8221(m, J, a9)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		C = a9
		D = N
		w = ae
		x = af
		y = ag
		E = 5
		goto a
	}
	goto k
	goto k
}
func Fn8391(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aV, aW, aX, aY, aZ, q, a0, a1, a2, a3, e, h, an, j, a4 int32
	var a5, a6, a7, a8, a9, ba, r, bb, i, bc, bd, ao, ap, k, l, aq int32
	var be, G, ar, bf, as, bg, bh, bi, at, bj, d, s, bk, bl, H, au int32
	var f, g, av, I, J, K, t, aw, L, N, O, u, ax, v, w, ay int32
	var P, Q, R, x, az, S, T, U, y, aA, z, A, bm, bn, aB, V int32
	var W, X, B, aC, Y, Z, aa, C, aD, D, E, aE, ab, bo, aF, aG int32
	var aH, ac, ad, aI, bp, bq, aJ, ae, aK, aL, aM, af, br, aN, bs, bt int32
	var ag, ah, aO, bu, bv, bw, bx, aP, aQ, c, n, o, by, aR, bz, bA int32
	var aS, aT, aU, bB, bC, ai, bD, bE, bF, aj, ak, al, am, bG, bH, bI int32
	var bJ, bK, bL, F, bM, bN, bO int32
	p = 0
	aV = m.G1
	if aV == 2 {
		goto g
	}
	e = l0
	h = l1
	an = p
	j = p
h:
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	r = p
j:
	bb = m.G1
	if bb != 0 {
		goto k
	}
	i = base.B2i32(e == 0)
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	k = i
	l = j
	aq = p
n:
	be = m.G1
	if be == 0 {
		goto o
	}
p:
	bf = m.G1
	as = 0
	if base.B2i32(bf == as)|base.B2i32(r == as) != 0 {
		goto q
	}
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	n = k
	o = l
b:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	aS = e
	aT = n
	aU = o
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	ai = aS
A:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(r == 2) != 0 {
		goto B
	}
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e = a0
	h = a1
	an = a3
	j = a2
	goto h
c:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = am
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ak
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	m.StepsLeft = b
	return 0
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	r = ba
	goto j
k:
	i = an
	goto l
m:
	if i != 0 {
		n = i
		o = j
		goto b
	}
	if e&3 != 0 {
		n = i
		o = j
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if bd&31 != 12 {
		n = i
		o = j
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ap = ao & -2
	k = ap
	l = ao
	aq = ap
	goto n
o:
	G = aq
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 18087952 {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if ar != 0 {
		G = ar
		goto E
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn4019(m, k, 18087952)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		aj = e
		ak = k
		al = l
		am = 0
		goto c
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	at = e + 20
	if l&1 == 0 {
		goto F
	}
	d = at
G:
	if d == 0 {
		aS = d
		aT = k
		aU = l
		goto y
	}
	s = 2
	if h == 0 {
		c = s
		goto a
	}
	if h&3 != 0 {
		c = s
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if bk&31 != 12 {
		c = s
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h+16)))
	H = bl & -2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 18087952 {
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if au != 0 {
		H = au
		goto H
	}
	c = s
a:
	m.StepsLeft = b
	return c
F:
	bj = *(*int32)(unsafe.Add(a, uint32(at)))
	d = bj
	goto G
I:
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if g == f {
		c = f
		goto a
	}
	av = 8
	I = *(*int32)(unsafe.Add(a, uint32(g+av)))
	J = *(*int32)(unsafe.Add(a, uint32(d+av)))
	if I != J {
		goto J
	}
K:
	ay = 12
	P = *(*int32)(unsafe.Add(a, uint32(g+ay)))
	Q = *(*int32)(unsafe.Add(a, uint32(d+ay)))
	if P != Q {
		goto L
	}
M:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if bm != bn {
		c = f
		goto a
	}
	aB = 28
	V = *(*int32)(unsafe.Add(a, uint32(g+aB)))
	W = *(*int32)(unsafe.Add(a, uint32(d+aB)))
	if V != W {
		goto N
	}
O:
	aE = 20
	ab = *(*int32)(unsafe.Add(a, uint32(d+aE)))
	bo = *(*int32)(unsafe.Add(a, uint32(g+aE)))
	if ab != bo {
		c = f
		goto a
	}
	aF = 16
	aG = *(*int32)(unsafe.Add(a, uint32(d+aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(g+aF)))
	if aG != aH {
		goto P
	}
Q:
	aM = 60
	af = *(*int32)(unsafe.Add(a, uint32(d+aM)))
	br = *(*int32)(unsafe.Add(a, uint32(g+aM)))
	if af != br {
		c = f
		goto a
	}
	if af <= 0 {
		goto R
	}
	aN = 48
	bs = *(*int32)(unsafe.Add(a, uint32(g+aN)))
	bt = *(*int32)(unsafe.Add(a, uint32(d+aN)))
	ag = bt
	ah = bs
	aO = af
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ag)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bv != bx {
		c = f
		goto a
	}
	aP = 24
	aQ = aO - 1
	if aQ != 0 {
		ag = ag + aP
		ah = ah + aP
		aO = aQ
		goto S
	}
	m.StepsLeft = b
	return 6
J:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if t == 0 {
		v = K
		w = t
		goto d
	}
	if K != t {
		v = K
		w = t
		goto d
	}
	aw = 1
	L = J + aw
	N = I + aw
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if u == 0 {
		v = O
		w = u
		goto d
	}
	ax = 1
	if O == u {
		L = L + ax
		N = N + ax
		goto T
	}
	v = O
	w = u
d:
	if w-v != 0 {
		c = f
		goto a
	}
	goto K
L:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if x == 0 {
		z = R
		A = x
		goto e
	}
	if R != x {
		z = R
		A = x
		goto e
	}
	az = 1
	S = Q + az
	T = P + az
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if y == 0 {
		z = U
		A = y
		goto e
	}
	aA = 1
	if U == y {
		S = S + aA
		T = T + aA
		goto U
	}
	z = U
	A = y
e:
	if A-z != 0 {
		c = f
		goto a
	}
	goto M
N:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if B == 0 {
		D = X
		E = B
		goto f
	}
	if X != B {
		D = X
		E = B
		goto f
	}
	aC = 1
	Y = W + aC
	Z = V + aC
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if C == 0 {
		D = aa
		E = C
		goto f
	}
	aD = 1
	if aa == C {
		Y = Y + aD
		Z = Z + aD
		goto V
	}
	D = aa
	E = C
f:
	if E-D != 0 {
		c = f
		goto a
	}
	goto O
P:
	if ab != 0 {
		goto W
	}
X:
	aL = 0
Y:
	if aL != 0 {
		c = f
		goto a
	}
	goto Q
W:
	ac = aG
	ad = aH
	aI = ab
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aJ = bp - bq
	if aJ != 0 {
		aL = aJ
		goto Y
	}
	ae = 1
	aK = aI - ae
	if aK != 0 {
		ac = ac + ae
		ad = ad + ae
		aI = aK
		goto Z
	}
	goto X
R:
	m.StepsLeft = b
	return 6
v:
	m.StepsLeft = b - 1
	Fn4020(m, e, 16783904)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bz = m.G1
	if bz == aR {
		aj = e
		ak = n
		al = o
		am = aR
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bC
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, ai, 16826287, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		aj = ai
		ak = aT
		al = aU
		am = 2
		goto c
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8415(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	b := m.M
	var d, T, ap, a, x, c, U, y, V, z, n, W, A, o, X, B int32
	var p, Y, q, e, Z, aa, k, C, ab, D, ac, E, r, ad, F, s int32
	var ae, G, t, af, H, f, ag, ah, u, v, ai, aj, I, ak, J, K int32
	var w, l, aq, L, g, ar, N, h, as, O, i, at, P, Q, al, am int32
	var an, ao int32
	var R, S int64
	_, _, _, _ = aq, ar, as, at
	m.StepsLeft = j - 1
	d = Fn9848(m, 28)
	b = m.M
	j = m.StepsLeft
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = j
	return d
e:
	*(*int32)(unsafe.Add(b, uint32(d+12))) = 0
	*(*int64)(unsafe.Add(b, uint32(d+4))) = 8589934593
	R = base.I64_reinterpret_f64(l0)
	T = base.I32_wrap_i64(int64(uint64(R)>>32)) & 1048575
	S = int64(uint64(R&9218868437227405312) >> 52)
	ap = base.B2i32(S == 0)
	if S == 0 {
		goto g
	}
	a = T | 1048576
h:
	x = d + 20
	c = base.I32_wrap_i64(R)
	if c != 0 {
		goto i
	}
	if a&7 != 0 {
		goto j
	}
	ac = a & 65528
	if ac != 0 {
		goto k
	}
	E = 16
l:
	if ac != 0 {
		goto m
	}
	r = int32(uint32(a) >> 16)
n:
	ad = r & 255
	if ad != 0 {
		goto o
	}
	F = E | 8
p:
	if ad != 0 {
		goto q
	}
	s = int32(uint32(r) >> 8)
r:
	ae = s & 15
	if ae != 0 {
		goto s
	}
	G = F | 4
t:
	if ae != 0 {
		goto u
	}
	t = int32(uint32(s) >> 4)
v:
	af = t & 3
	if af != 0 {
		goto w
	}
	H = G | 2
x:
	if af != 0 {
		goto y
	}
	f = int32(uint32(t) >> 2)
z:
	if f&1 != 0 {
		goto A
	}
	if f != 0 {
		goto B
	}
	ag = 32
C:
	if f != 0 {
		goto D
	}
	ah = a
E:
	u = ah
	v = ag
a:
	ai = 1
	*(*int32)(unsafe.Add(b, uint32(d+16))) = ai
	*(*int32)(unsafe.Add(b, uint32(d+20))) = u
	K = ai
	w = v + 32
F:
	if ap == 0 {
		goto G
	}
	l = *(*int32)(unsafe.Add(b, uint32(x+K<<2-4)))
	aq = base.B2i32(uint32(l) < 65536)
	if uint32(l) < 65536 {
		goto H
	}
	L = 0
I:
	if uint32(l) < 65536 {
		goto J
	}
	g = l
K:
	ar = base.B2i32(uint32(g) < 16777216)
	if uint32(g) < 16777216 {
		goto L
	}
	N = L
M:
	if uint32(g) < 16777216 {
		goto N
	}
	h = g
O:
	as = base.B2i32(uint32(h) < 268435456)
	if uint32(h) < 268435456 {
		goto P
	}
	O = N
Q:
	if uint32(h) < 268435456 {
		goto R
	}
	i = h
S:
	at = base.B2i32(uint32(i) < 1073741824)
	if uint32(i) < 1073741824 {
		goto T
	}
	P = O
U:
	if uint32(i) < 1073741824 {
		goto V
	}
	Q = i
W:
	if uint32(Q) < 1073741824 {
		goto X
	}
	al = P + 1
Y:
	if Q < 0 {
		goto Z
	}
	am = al
aa:
	an = K<<5 - am
	ao = w - 1074
ab:
	*(*int32)(unsafe.Add(b, uint32(l1))) = ao
	*(*int32)(unsafe.Add(b, uint32(l2))) = an
	goto f
g:
	a = T
	goto h
b:
	if I != 0 {
		goto ac
	}
	J = 1
ad:
	*(*int32)(unsafe.Add(b, uint32(d+16))) = J
	*(*int32)(unsafe.Add(b, uint32(d+24))) = I
	K = J
	w = ak
	goto F
c:
	*(*int32)(unsafe.Add(b, uint32(x))) = aj
	I = a
	ak = 0
	goto b
i:
	if c&7 != 0 {
		goto ae
	}
	V = c & 65528
	if V != 0 {
		goto af
	}
	z = 16
ag:
	if V != 0 {
		goto ah
	}
	n = int32(uint32(c) >> 16)
ai:
	W = n & 255
	if W != 0 {
		goto aj
	}
	A = z | 8
ak:
	if W != 0 {
		goto al
	}
	o = int32(uint32(n) >> 8)
am:
	X = o & 15
	if X != 0 {
		goto an
	}
	B = A | 4
ao:
	if X != 0 {
		goto ap
	}
	p = int32(uint32(o) >> 4)
aq:
	Y = p & 3
	if Y != 0 {
		goto ar
	}
	q = B | 2
as:
	if Y != 0 {
		goto at
	}
	e = int32(uint32(p) >> 2)
au:
	if e&1 == 0 {
		goto av
	}
	if q == 0 {
		aj = e
		goto c
	}
	k = q
	C = e
d:
	*(*int32)(unsafe.Add(b, uint32(x))) = int32(int64(a<<(uint(32-k)%32)) | int64(C))
	I = int32(uint32(a) >> (uint(k) % 32))
	ak = k
	goto b
ae:
	if c&1 != 0 {
		goto aw
	}
	U = 2
	if c&U != 0 {
		goto ax
	}
	y = U
ay:
	k = y
	C = int32(uint32(c) >> (uint(y) % 32))
	goto d
aw:
	aj = c
	goto c
ax:
	y = 1
	goto ay
af:
	z = 0
	goto ag
ah:
	n = c
	goto ai
aj:
	A = z
	goto ak
al:
	o = n
	goto am
an:
	B = A
	goto ao
ap:
	p = o
	goto aq
ar:
	q = B
	goto as
at:
	e = p
	goto au
av:
	if e != 0 {
		goto az
	}
	Z = 32
aA:
	if e != 0 {
		goto aB
	}
	aa = c
aC:
	k = Z
	C = aa
	goto d
az:
	Z = q + 1
	goto aA
aB:
	aa = int32(uint32(e) >> 1)
	goto aC
j:
	if a&1 != 0 {
		u = a
		v = 0
		goto a
	}
	ab = 2
	if a&ab != 0 {
		goto aD
	}
	D = ab
aE:
	u = int32(uint32(a) >> (uint(D) % 32))
	v = D
	goto a
aD:
	D = 1
	goto aE
k:
	E = 0
	goto l
m:
	r = a
	goto n
o:
	F = E
	goto p
q:
	s = r
	goto r
s:
	G = F
	goto t
u:
	t = s
	goto v
w:
	H = G
	goto x
y:
	f = t
	goto z
A:
	u = f
	v = H
	goto a
B:
	ag = H + 1
	goto C
D:
	ah = int32(uint32(f) >> 1)
	goto E
ac:
	J = 2
	goto ad
G:
	an = 53 - w
	ao = base.I32_wrap_i64(S) + w - 1075
	goto ab
H:
	L = 16
	goto I
J:
	g = l << 16
	goto K
L:
	N = L | 8
	goto M
N:
	h = g << 8
	goto O
P:
	O = N | 4
	goto Q
R:
	i = h << 4
	goto S
T:
	P = O | 2
	goto U
V:
	Q = i << 2
	goto W
X:
	al = 32
	goto Y
Z:
	am = P
	goto aa
}
func Fn8481(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bA, bB, bC, bD, bE, d, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, g, r, av, aw, ax, ay, az, aA, aB, aC, bP, bQ, bR, bS, bT int32
	var bU, bV, l, bW, bX, h, S, bY, T, aD, U, aE, bZ, H, b0, V int32
	var b1, b2, aF, aG, aH, aI, b3, s, aJ, b4, aK, aL, aM, aN, aO, aP int32
	var b5, aQ, b6, W, i, X, t, n, I, J, k, o, b7, aR, b8, b9 int32
	var j, ca, cb, cc, cd, ce, cf, cg, aS, ch, ci, c, aT, cj, ck, Y int32
	var cl, cm, cn, co, cp, cq, cr, cs, aU, ct, aV, cu, Z, cv, aW, cw int32
	var cx, cy, cz, cA, cB, cC, aX, cD, cE, cF, aY, aZ, cG, p, cH, u int32
	var cI, cJ, v, cK, w, cL, cM, cN, cO, cP, K, cQ, cR, cS, cT, L int32
	var a0, a1, a2, cU, cV, cW, cX, cY, cZ, c0, a3, c1, c2, a4, a5, a6 int32
	var a7, c3, a8, a9, ba, c4, c5, c6, aa, bb, ab, ac, ad, bc, bd, ae int32
	var c7, be, c8, c9, da, db, dc, dd, de, df, N, dg, dh, di, bf, dj int32
	var af, dk, O, ag, dl, bg, dm, P, ah, dn, do, dp, bh, dq, dr, ds int32
	var bi, bj, bk, bl, ai, q, aj, ak, dt, bm, du, al, dv, bn, am, an int32
	var bo, dw, x, dx, dy, Q, dz, dA, ao, dB, ap, bp, aq, bq, dC, R int32
	var dD, ar, dE, dF, br, bs, bt, dG, dH, as, bu, dI, bv, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, at, dR, dS, dT, dU, dV, dW, dX, bw, dY, bx int32
	var dZ, au, d0, by, d1, d2, d3, d4, d5, d6, d7, bz, d8, d9, ea, eb int32
	var ec, ed, ee, ef, y, z, A, B, C, D, E, F, G, eg, eh, ei int32
	var ej, ek, el, e, em, en, eo int32
	f = 0
	bA = m.G1
	if bA == 2 {
		goto i
	}
	g = l0
	r = l1
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
	aC = f
j:
	bP = m.G1
	if bP == 2 {
		goto k
	}
	l = f
l:
	bW = m.G1
	if bW == 0 {
		goto m
	}
	i = av
	X = aw
	t = ax
	n = ay
	I = az
	J = aA
	k = aB
	o = aC
n:
	b7 = m.G1
	aR = 0
	if base.B2i32(b7 == aR)|base.B2i32(l == aR) != 0 {
		goto o
	}
	j = X
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
r:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	p = I
t:
	cH = m.G1
	if cH != 0 {
		goto u
	}
	u = base.B2i32(p == 0)
v:
	cI = m.G1
	if cI == 0 {
		goto w
	}
	v = r
x:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	af = n
z:
	dk = m.G1
	if dk == 0 {
		bl = g
		ai = v
		q = j
		aj = af
		ak = o
		goto A
	}
	O = v
	ag = af
B:
	dl = m.G1
	if dl == 0 {
		goto C
	}
	P = j
	ah = o
D:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
	bh = g
F:
	dq = m.G1
	if dq == 0 {
		goto G
	}
	bi = O
	bj = P
	bk = ah
H:
	bl = bh
	ai = bi
	q = bj
	aj = ag
	ak = bk
A:
	dt = m.G1
	if dt == 0 {
		goto I
	}
	as = bl
	bu = k
J:
	dI = m.G1
	if as != 0 {
		goto K
	}
	bv = 1
L:
	if bv != 0 {
		goto M
	}
N:
	ef = m.G1
	if ef == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 40
	bE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bF
	r = bO
	av = bG
	aw = bH
	ax = bI
	ay = bK
	az = bJ
	aA = bL
	aB = bM
	aC = bN
	goto j
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = G
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 40
	m.StepsLeft = b
	return
k:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	l = bV
	goto l
m:
	bX = m.G0
	h = bX - 32
	m.G0 = h
	S = 0
	bY = m.G0
	T = bY - 16
	m.G0 = T
	aD = *(*int32)(unsafe.Add(a, _consts[49]))
	if aD == S {
		goto Q
	}
	H = aD
R:
	if H != 0 {
		goto S
	}
T:
	V = H
e:
	m.StepsLeft = b - 1
	b1 = Fn4448(m, V)
	a = m.M
	b = m.StepsLeft
	aF = b1
U:
	aG = 16
	aH = aF + aG
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	b3 = aI | 8
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(b3)
	m.G0 = T + aG
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	aJ = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[49]))
	if b4 != aJ {
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 10
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aK
	aL = 12
	aM = *(*int32)(unsafe.Add(a, uint32(s+aL)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(s+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aN+aL)))
	aQ = base.B2i32(aP != b5)
	if aQ == aK {
		goto V
	}
	W = aJ
W:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = W
	i = h
	X = W
	t = s
	n = 0
	I = aQ
	J = aP
	k = aI << 28 >> 31 & 6
	o = aM
	goto n
X:
	b2 = *(*int32)(unsafe.Add(a, uint32(H+328)))
	aF = b2
	goto U
Q:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	if U == 0 {
		V = S
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if aE == 0 {
		V = S
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	H = bZ
	goto R
S:
	b0 = *(*int32)(unsafe.Add(a, _consts[50]))
	if b0 == 0 {
		goto X
	}
	goto T
V:
	b6 = *(*int32)(unsafe.Add(a, uint32(aO+48)))
	W = b6
	goto W
o:
	m.StepsLeft = b - 1
	b8 = Fn4592(m, 24600)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		y = g
		z = r
		A = X
		B = n
		C = I
		D = J
		E = k
		F = o
		G = 0
		goto a
	}
	j = b8
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97]))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	goto r
s:
	cc = m.G1
	if cc == 2 {
		goto Y
	}
	c = j
	aT = 0
Z:
	cj = m.G0
	ck = m.G1
	if ck != 0 {
		goto aa
	}
	Y = cj
ab:
	cl = m.G1
	cm = m.G1
	if cm == 2 {
		goto ac
	}
	aU = 0
ad:
	if base.B2i32(cl == 0)|base.B2i32(aU == 0) != 0 {
		goto ae
	}
	aW = c
af:
	cw = m.G1
	if cw == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aZ = 1
	cG = m.G1
	if cG == aZ {
		y = g
		z = r
		A = j
		B = n
		C = I
		D = J
		E = k
		F = o
		G = aZ
		goto a
	}
	p = aY
	goto t
ah:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = c
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = Y
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	aY = 0
	goto f
Y:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aS)))
	ci = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	c = ch
	aT = ci
	goto Z
aa:
	Y = aT
	goto ab
ac:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aU = cs
	goto ad
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	switch ct {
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
c:
	cv = m.G1
	if cv == 1 {
		goto ah
	}
	aW = Z
	goto af
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))) = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 24584
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[101])) = c
	m.StepsLeft = b - 1
	Fn9862(m, c)
	a = m.M
	b = m.StepsLeft
	Z = -1
	goto c
ak:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = 2
	*(*int32)(unsafe.Add(a, _consts[99])) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	Z = cu
	goto c
aj:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = 2
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = aV
	Z = aV
	goto c
ag:
	m.G0 = Y
	aY = aW
	goto f
u:
	u = J
	goto v
w:
	if u != 0 {
		O = r
		ag = n
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	v = cJ
	goto x
y:
	w = 0
	cL = m.G1
	if cL == 2 {
		goto al
	}
	L = v
	a0 = w
	a1 = w
	a2 = w
am:
	cU = m.G1
	if cU == 2 {
		goto an
	}
	a3 = w
ao:
	c1 = m.G1
	c2 = m.G1
	if c2 != 0 {
		goto ap
	}
	a4 = 12
	a5 = *(*int32)(unsafe.Add(a, uint32(L+a4)))
	a6 = 16
	a7 = a5 + a6
	c3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(L+28)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+a6)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ba+44)))
	c5 = *(*int32)(unsafe.Add(a, uint32(a9+a4)))
	if c4 == c5 {
		goto aq
	}
	aa = a8
ar:
	bb = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	ab = c3
	ac = bb
	ad = aa
	bc = base.B2i32(aa == bb)
as:
	if bc != 0 {
		goto at
	}
	bd = 1
au:
	ae = 0
	c7 = m.G1
	if base.B2i32(c7 == ae)|base.B2i32(a3 == ae) != 0 {
		goto av
	}
	be = ae
aw:
	if be != 0 {
		goto ax
	}
ay:
	c9 = m.G1
	if c9 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		y = g
		z = v
		A = j
		B = n
		C = p
		D = u
		E = k
		F = o
		G = 2
		goto a
	}
	af = bf
	goto z
al:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(K)))
	cR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = cQ
	a0 = cT
	a1 = cR
	a2 = cS
	goto am
aA:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ab
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	bf = 0
	goto g
an:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a3 = c0
	goto ao
ap:
	ab = a0
	ac = a1
	ad = a2
	bc = w
	goto as
aq:
	c6 = *(*int32)(unsafe.Add(a, uint32(ba+48)))
	aa = c6
	goto ar
at:
	bd = c1
	goto au
av:
	be = bd
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn9092(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aA
	}
	goto ay
az:
	bf = ab
	goto g
C:
	bg = i + 4
	*(*int32)(unsafe.Add(a, uint32(t+12))) = bg
	dm = *(*int32)(unsafe.Add(a, _consts[102]))
	P = dm
	ah = bg
	goto D
E:
	m.StepsLeft = b - 1
	do = Fn7467(m, P, g, O)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		y = g
		z = O
		A = P
		B = ag
		C = p
		D = u
		E = k
		F = ah
		G = 3
		goto a
	}
	bh = do
	goto F
G:
	dr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bi = t
	bj = dr
	bk = ds
	goto H
I:
	bm = k & -3
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = ak
	du = m.G0
	al = du - 16
	m.G0 = al
	if q == 0 {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, _consts[72]))
	if dv != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn9849(m, q)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = al + 16
	dA = *(*int32)(unsafe.Add(a, _consts[49]))
	if dA != 0 {
	}
	if bm == 0 {
		goto aC
	}
aD:
	as = base.B2i32(p == 0)
	bu = bm
	goto J
aB:
	bn = *(*int32)(unsafe.Add(a, _consts[49]))
	if bn == 0 {
		goto aE
	}
	x = bn
aF:
	if x == 0 {
		Q = x
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, _consts[50]))
	if dx != 0 {
		Q = x
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(x+328)))
	m.StepsLeft = b - 1
	Fn4538(m, dy, q)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	dz = Fn4448(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, dz, q)
	a = m.M
	b = m.StepsLeft
	goto d
aE:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	an = 0
	if am == an {
		Q = an
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if bo == 0 {
		Q = an
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	x = dw
	goto aF
aC:
	ao = 0
	dB = m.G0
	ap = dB - 16
	m.G0 = ap
	bp = *(*int32)(unsafe.Add(a, _consts[49]))
	if bp == ao {
		goto aG
	}
	R = bp
aH:
	if R != 0 {
		goto aI
	}
aJ:
	ar = R
h:
	m.StepsLeft = b - 1
	dE = Fn4448(m, ar)
	a = m.M
	b = m.StepsLeft
	br = dE
aK:
	bs = 16
	bt = br + bs
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	dH = dG & 65527
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(dH)
	m.G0 = ap + bs
	goto aD
aL:
	dF = *(*int32)(unsafe.Add(a, uint32(R+328)))
	br = dF
	goto aK
aG:
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aq
	if aq == 0 {
		ar = ao
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	if bq == 0 {
		ar = ao
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	R = dC
	goto aH
aI:
	dD = *(*int32)(unsafe.Add(a, _consts[50]))
	if dD == 0 {
		goto aL
	}
	goto aJ
K:
	bv = dI
	goto L
M:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(l == 4) != 0 {
		goto aM
	}
aN:
	ee = m.G1
	if ee == 0 {
		goto aO
	}
	goto N
aM:
	dK = m.G1
	if dK == 2 {
		goto aP
	}
	at = t
aQ:
	dR = m.G1
	if dR == 2 {
		goto aR
	}
	bw = 0
aS:
	dY = m.G1
	if dY == 0 {
		goto aT
	}
	au = at
aU:
	d0 = m.G1
	by = 0
	if base.B2i32(d0 == by)|base.B2i32(bw == by) != 0 {
		goto aV
	}
aW:
	d2 = m.G1
	if d2 == 0 {
		goto aX
	}
aY:
	ed = m.G1
	if ed == 1 {
		y = as
		z = ai
		A = q
		B = aj
		C = p
		D = u
		E = bu
		F = ak
		G = 4
		goto a
	}
	goto aN
aP:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	at = dQ
	goto aQ
aZ:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + bz
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = au
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + bz
	goto aY
aR:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bw = dX
	goto aS
aT:
	bx = *(*int32)(unsafe.Add(a, uint32(at+12)))
	*(*int32)(unsafe.Add(a, uint32(bx+16))) = aj
	dZ = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	au = dZ
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn9661(m, au)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aZ
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.G0 = i + 32
	goto P
}
func Fn8867(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aN, w, af, x, ag, aO, l, aP, y, aQ, aR, z, e, aS, aT int32
	var aU, aV, aW, ah, ai, A, aX, B, aj, C, ak, aY, n, aZ, D, a0 int32
	var a1, E, f, a2, a3, a4, a5, a6, al, am, F, a7, G, an, H, ao int32
	var a8, o, a9, I, ba, bb, J, g, bc, bd, be, bf, bg, ap, c, bh int32
	var aq, bi, ar, bj, d, bk, as, bl, at, bm, K, bn, L, au, N, av int32
	var bo, p, bp, q, bq, br, aw, bs, bt, bu, bv, ax, bw, ay, bx, O int32
	var by, r, az, h, bz, bA, bB, bC, bD, aA, aB, P, bE, Q, bF, R int32
	var aC, S, aD, bG, s, bH, T, bI, bJ, U, i, bK, bL, bM, bN, bO int32
	var aE, aF, V, bP, W, aG, X, aH, bQ, t, bR, Y, bS, bT, Z, j int32
	var bU, bV, bW, bX, bY, aI, aJ, aa, bZ, ab, aK, ac, aL, b0, u, b1 int32
	var ad, b2, b3, ae, k, b4, b5, b6, b7, b8, aM int32
	if l0 == 0 {
		goto h
	}
	v = 0
	aN = m.G0
	w = aN - 16
	m.G0 = w
	af = *(*int32)(unsafe.Add(a, _consts[49]))
	if af == v {
		goto x
	}
	l = af
y:
	if l != 0 {
		goto z
	}
A:
	y = l
i:
	m.StepsLeft = b - 1
	aQ = Fn4448(m, y)
	a = m.M
	b = m.StepsLeft
	z = aQ
B:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if aS == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+36)))
	if aU == z {
		goto j
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if aV&128 == 0 {
		goto a
	}
j:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW&31 != 30 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
a:
	m.G0 = w + 16
	ai = l0 + 552
	A = 0
	aX = m.G0
	B = aX - 16
	m.G0 = B
	aj = *(*int32)(unsafe.Add(a, _consts[49]))
	if aj == A {
		goto C
	}
	n = aj
D:
	if n != 0 {
		goto E
	}
F:
	D = n
k:
	m.StepsLeft = b - 1
	a0 = Fn4448(m, D)
	a = m.M
	b = m.StepsLeft
	E = a0
G:
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if a2 == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+36)))
	if a4 == E {
		goto l
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if a5&128 == 0 {
		goto b
	}
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a6&31 != 30 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if al == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = al
b:
	m.G0 = B + 16
	am = l0 + 716
	F = 0
	a7 = m.G0
	G = a7 - 16
	m.G0 = G
	an = *(*int32)(unsafe.Add(a, _consts[49]))
	if an == F {
		goto H
	}
	o = an
I:
	if o != 0 {
		goto J
	}
K:
	I = o
m:
	m.StepsLeft = b - 1
	ba = Fn4448(m, I)
	a = m.M
	b = m.StepsLeft
	J = ba
L:
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if bc == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+36)))
	if be == J {
		goto n
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(J+16))))
	if bf&128 == 0 {
		goto c
	}
n:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if bg&31 != 30 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ap == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ap
c:
	m.G0 = G + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0+228)))
	if c != 0 {
		goto M
	}
N:
	d = *(*int32)(unsafe.Add(a, uint32(l0+232)))
	if d != 0 {
		goto O
	}
P:
	K = 0
	bn = m.G0
	L = bn - 16
	m.G0 = L
	au = *(*int32)(unsafe.Add(a, _consts[49]))
	if au == K {
		goto Q
	}
	p = au
R:
	if p != 0 {
		goto S
	}
T:
	q = p
o:
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if bq == 1 {
		goto U
	}
V:
	if q == 0 {
		goto W
	}
	ax = q + 328
X:
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bw
Y:
	O = ay
Z:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	r = l0 + 260
	az = 65
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if h == 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if bz&31 != 30 {
		goto g
	}
	if by&1 == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+36)))
	if bB == O {
		goto p
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if bC&128 == 0 {
		aA = h
		goto ab
	}
p:
	bD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aA = bD
ab:
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
g:
	aB = az - 1
	if aB != 0 {
		r = r + 4
		az = aB
		goto aa
	}
	m.G0 = L + 16
	P = l0 + 560
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if bE == 0 {
		goto h
	}
	Q = 0
	bF = m.G0
	R = bF - 16
	m.G0 = R
	aC = *(*int32)(unsafe.Add(a, _consts[49]))
	if aC == Q {
		goto ac
	}
	s = aC
ad:
	if s != 0 {
		goto ae
	}
af:
	T = s
q:
	m.StepsLeft = b - 1
	bI = Fn4448(m, T)
	a = m.M
	b = m.StepsLeft
	U = bI
ag:
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	if i == 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if bK == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+36)))
	if bM == U {
		goto r
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(U+16))))
	if bN&128 == 0 {
		goto d
	}
r:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bO&31 != 30 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aE == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aE
d:
	m.G0 = R + 16
	aF = l0 + 564
	V = 0
	bP = m.G0
	W = bP - 16
	m.G0 = W
	aG = *(*int32)(unsafe.Add(a, _consts[49]))
	if aG == V {
		goto ah
	}
	t = aG
ai:
	if t != 0 {
		goto aj
	}
ak:
	Y = t
s:
	m.StepsLeft = b - 1
	bS = Fn4448(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = bS
al:
	j = *(*int32)(unsafe.Add(a, uint32(aF)))
	if j == 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if bU == 0 {
		goto t
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+36)))
	if bW == Z {
		goto t
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if bX&128 == 0 {
		goto e
	}
t:
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if bY&31 != 30 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aI == j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aI
e:
	m.G0 = W + 16
	aJ = l0 + 568
	aa = 0
	bZ = m.G0
	ab = bZ - 16
	m.G0 = ab
	aK = *(*int32)(unsafe.Add(a, _consts[49]))
	if aK == aa {
		goto am
	}
	u = aK
an:
	if u != 0 {
		goto ao
	}
u:
	ad = u
v:
	m.StepsLeft = b - 1
	b2 = Fn4448(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = b2
ap:
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if k == 0 {
		goto f
	}
	if k&3 != 0 {
		goto f
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if b4 == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k&-65536)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+36)))
	if b6 == ae {
		goto w
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if b7&128 == 0 {
		goto f
	}
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b8&31 != 30 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aM == k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aM
f:
	m.G0 = ab + 16
h:
	m.StepsLeft = b
	return
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(l+328)))
	z = aR
	goto B
x:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	if x == 0 {
		y = v
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x+28)))
	if ag == 0 {
		y = v
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	l = aO
	goto y
z:
	aP = *(*int32)(unsafe.Add(a, _consts[50]))
	if aP == 0 {
		goto aq
	}
	goto A
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(n+328)))
	E = a1
	goto G
C:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	if C == 0 {
		D = A
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C+28)))
	if ak == 0 {
		D = A
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	n = aY
	goto D
E:
	aZ = *(*int32)(unsafe.Add(a, _consts[50]))
	if aZ == 0 {
		goto ar
	}
	goto F
as:
	bb = *(*int32)(unsafe.Add(a, uint32(o+328)))
	J = bb
	goto L
H:
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = H
	if H == 0 {
		I = F
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(H+28)))
	if ao == 0 {
		I = F
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	o = a8
	goto I
J:
	a9 = *(*int32)(unsafe.Add(a, _consts[50]))
	if a9 == 0 {
		goto as
	}
	goto K
M:
	if c != 0 {
		goto at
	}
au:
	goto N
at:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh != 0 {
		goto av
	}
aw:
	aq = c + 8
	bi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bi != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	Fn4530(m, c+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4530(m, c+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4530(m, c+16)
	a = m.M
	b = m.StepsLeft
	ar = c + 20
	bj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bj != 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	Fn4530(m, c+32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4530(m, c+36)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4530(m, c+40)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4530(m, c+44)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4530(m, c+60)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4530(m, c - -64)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.StepsLeft = b - 1
	Fn4530(m, c)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4530(m, aq)
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4530(m, ar)
	a = m.M
	b = m.StepsLeft
	goto aA
O:
	if d != 0 {
		goto aB
	}
aC:
	goto P
aB:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk != 0 {
		goto aD
	}
aE:
	as = d + 8
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	if bl != 0 {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	Fn4530(m, d+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4530(m, d+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4530(m, d+16)
	a = m.M
	b = m.StepsLeft
	at = d + 20
	bm = *(*int32)(unsafe.Add(a, uint32(at)))
	if bm != 0 {
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	Fn4530(m, d+32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4530(m, d+36)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4530(m, d+40)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4530(m, d+44)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4530(m, d+60)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4530(m, d - -64)
	a = m.M
	b = m.StepsLeft
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4530(m, d)
	a = m.M
	b = m.StepsLeft
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4530(m, as)
	a = m.M
	b = m.StepsLeft
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4530(m, at)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	bx = *(*int32)(unsafe.Add(a, uint32(p+328)))
	O = bx
	goto Z
Q:
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = N
	if N == 0 {
		q = K
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if av == 0 {
		q = K
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(av+12)))
	p = bo
	goto R
S:
	bp = *(*int32)(unsafe.Add(a, _consts[50]))
	if bp == 0 {
		goto aJ
	}
	goto T
U:
	br = *(*int32)(unsafe.Add(a, _consts[72]))
	aw = br + 616
	bs = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bs != 0 {
		ax = aw
		goto X
	}
	goto V
W:
	bt = *(*int32)(unsafe.Add(a, _consts[72]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+32)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+328)))
	ay = bv
	goto Y
aK:
	bJ = *(*int32)(unsafe.Add(a, uint32(s+328)))
	U = bJ
	goto ag
ac:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	if S == 0 {
		T = Q
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if aD == 0 {
		T = Q
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	s = bG
	goto ad
ae:
	bH = *(*int32)(unsafe.Add(a, _consts[50]))
	if bH == 0 {
		goto aK
	}
	goto af
aL:
	bT = *(*int32)(unsafe.Add(a, uint32(t+328)))
	Z = bT
	goto al
ah:
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	if X == 0 {
		Y = V
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if aH == 0 {
		Y = V
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	t = bQ
	goto ai
aj:
	bR = *(*int32)(unsafe.Add(a, _consts[50]))
	if bR == 0 {
		goto aL
	}
	goto ak
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(u+328)))
	ae = b3
	goto ap
am:
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ac
	if ac == 0 {
		ad = aa
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if aL == 0 {
		ad = aa
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	u = b0
	goto an
ao:
	b1 = *(*int32)(unsafe.Add(a, _consts[50]))
	if b1 == 0 {
		goto aM
	}
	goto u
	goto u
}
func Fn9501(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aK, aL, aM, aN, aO, n, aP, aQ, aR, aS, aT, d, c, Y, Z int32
	var aa, aU, aV, aW, aX, aY, aZ, a0, i, a1, a2, ab, ac, ad, o, e int32
	var p, ae, a3, a4, af, a5, a6, a7, a8, a9, ag, ah, ai, y, z, ba int32
	var A, bb, bc, bd, be, bf, B, bg, bh, bi, bj, q, C, aj, ak, bk int32
	var bl, bm, bn, bo, bp, bq, al, br, bs, am, bt, an, f, bu, ao, bv int32
	var r, bw, ap, bx, aq, ar, as, H, I, J, by, at, bz, bA, bB, bC int32
	var bD, bE, bF, bG, D, bH, bI, bJ, au, bK, bL, bM, bN, bO, K, av int32
	var bP, aw, L, bQ, bR, bS, bT, N, O, bU, s, bV, bW, bX, bY, bZ int32
	var g, b0, b1, b2, b3, b4, b5, b6, b7, j, E, P, F, ax, ay, az int32
	var aA, b8, b9, ca, cb, cc, cd, ce, Q, cf, cg, R, ch, aB, ci, cj int32
	var t, S, k, G, T, ck, aC, cl, cm, U, V, W, X, cn, aD, co int32
	var cp, aE, aF, aG, aH, aI, cq, cr, cs, ct, cu, cv, h, cw, cx, cy int32
	var cz, cA, aJ, cB, u, v, w, cC, cD, cE, cF, cG, cH, x, cI, cJ int32
	var cK int32
	var cL, cM, cN, cO, cP, cQ int64
	l = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	d = l0
	c = l1
	Y = l
	Z = l
	aa = l
h:
	aU = m.G1
	if aU == 2 {
		goto i
	}
	i = l
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	o = Y
	e = Z
	p = aa
	ae = l
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
n:
	a4 = m.G1
	af = 0
	if base.B2i32(a4 == af)|base.B2i32(i == af) != 0 {
		goto o
	}
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	y = o
	z = p
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	K = y
	av = z
z:
	bP = m.G1
	if bP == 0 {
		goto A
	}
	L = av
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
	N = K
	O = L
F:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
c:
	cB = m.G1
	if cB == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = aP
	c = aQ
	Y = aT
	Z = aR
	aa = aS
	goto h
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = w
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = u
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 20
	m.StepsLeft = b
	return
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	i = a0
	goto j
k:
	a2 = m.G0
	ab = a2 - 16
	m.G0 = ab
	ac = c + 196
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	o = ad
	e = ab
	p = ac
	ae = ad - 6
	goto l
m:
	switch ae {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 39, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 87, 88, 89, 90, 91, 92, 94, 95, 96, 97, 98, 99, 100, 102, 104, 106, 107, 108, 109, 118:
	default:
		N = o
		O = p
		goto F
	case 12, 14, 19, 21, 22, 23, 29, 30, 32, 49, 50, 52, 58, 59, 60, 113, 114, 115, 116, 119, 126, 136, 141, 143, 145, 151, 152, 156, 157, 158, 159, 160:
		K = o
		av = p
		goto z
	case 63:
		goto r
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn9371(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		u = o
		v = p
		w = 0
		goto a
	}
	goto p
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(c+192)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7
	cL = *(*int64)(unsafe.Add(a, uint32(c+184)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cL
	goto c
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+204)))
	ag = *(*int32)(unsafe.Add(a, uint32(c+200)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a9 - ag
	ah = *(*int32)(unsafe.Add(a, uint32(c+172)))
	ai = ag - ah
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	cM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = cM
	y = ah
	z = ai
	goto t
u:
	A = 0
	bb = m.G1
	if bb == 2 {
		goto L
	}
	q = c
	C = e
	aj = A
	ak = A
M:
	bk = m.G1
	if bk == 2 {
		goto N
	}
	al = A
O:
	br = m.G1
	if br == 0 {
		goto P
	}
	an = A
	f = ak
Q:
	bu = m.G1
	if bu == 0 {
		goto R
	}
	H = q
	I = C
	J = aj
S:
	by = m.G1
	at = 0
	if base.B2i32(by == at)|base.B2i32(al == at) != 0 {
		goto T
	}
b:
	bA = m.G1
	if bA == 0 {
		goto U
	}
d:
	au = 1
	bK = m.G1
	if bK == au {
		u = y
		v = z
		w = au
		goto a
	}
	goto v
L:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	q = bg
	C = bh
	aj = bj
	ak = bi
	goto M
V:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(D))) = H
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = J
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	goto d
N:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	al = bq
	goto O
P:
	bs = m.G0
	am = bs - 16
	m.G0 = am
	bt = *(*int32)(unsafe.Add(a, uint32(C)+4))
	an = base.B2i32(bt != 2)
	f = am
	goto Q
R:
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	bv = *(*int32)(unsafe.Add(a, uint32(q+172)))
	r = ao + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bw != 95 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if ap == 48 {
		goto b
	}
	m.StepsLeft = b - 1
	bx = Fn9214(m, ap)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto b
	}
	aq = 2
	m.StepsLeft = b - 1
	ar = Fn9322(m, r, 0, aq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	if ar != 0 {
		goto W
	}
	as = aq
X:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as
	cN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = cN
	H = q + 276
	I = q + 4
	J = ao
	goto S
W:
	as = ar - r
	goto X
T:
	m.StepsLeft = b - 1
	Fn9231(m, I, H, J, 2, 213, f)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto V
	}
	goto b
U:
	m.G0 = f + 16
	goto d
w:
	m.StepsLeft = b - 1
	Fn9371(m, c)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		u = y
		v = z
		w = 2
		goto a
	}
	goto x
y:
	bO = *(*int32)(unsafe.Add(a, uint32(c+192)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bO
	cO = *(*int64)(unsafe.Add(a, uint32(c+184)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cO
	goto c
A:
	aw = c + 44
	*(*int32)(unsafe.Add(a, uint32(aw))) = 8
	L = aw
	goto B
C:
	m.StepsLeft = b - 1
	Fn9371(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		u = K
		v = L
		w = 3
		goto a
	}
	goto D
E:
	bT = *(*int32)(unsafe.Add(a, uint32(c+192)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bT
	cP = *(*int64)(unsafe.Add(a, uint32(c+184)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cP
	goto c
G:
	s = 0
	bV = m.G1
	if bV == 2 {
		goto Y
	}
	j = c
	E = O
	P = 65
	F = N
	ax = s
	ay = s
	az = s
	aA = s
Z:
	b8 = m.G1
	if b8 == 2 {
		goto aa
	}
	Q = s
ab:
	cf = m.G1
	if cf == 0 {
		goto ac
	}
	t = E
	S = ax
	k = ay
	G = az
	T = aA
ad:
	ck = m.G1
	aC = 0
	if base.B2i32(ck == aC)|base.B2i32(Q == aC) != 0 {
		goto ae
	}
af:
	cm = m.G1
	if cm == 0 {
		goto ag
	}
	U = j
	V = t
	W = F
	X = G
ah:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(Q == 1) != 0 {
		goto ai
	}
aj:
	cp = m.G1
	if cp == 0 {
		goto ak
	}
e:
	cz = m.G1
	if cz == 1 {
		u = N
		v = O
		w = 4
		goto a
	}
	goto H
Y:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 32
	bZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	j = b0
	E = b1
	P = b2
	F = b3
	ax = b7
	ay = b4
	az = b5
	aA = b6
	goto Z
f:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aI
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = S
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 32
	goto e
aa:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	Q = ce
	goto ab
ac:
	cg = m.G0
	R = cg - 16
	m.G0 = R
	ch = *(*int32)(unsafe.Add(a, uint32(j+172)))
	aB = 8
	ci = *(*int32)(unsafe.Add(a, uint32(E+aB)))
	cj = *(*int32)(unsafe.Add(a, uint32(E+4)))
	t = cj
	S = R + aB
	k = R
	G = ch
	T = ci
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn9591(m, S, F)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aE = j
		aF = t
		aG = F
		aH = G
		aI = 0
		goto f
	}
	goto af
ag:
	cQ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = cQ
	U = j + 276
	V = T - t
	W = j + 4
	X = t - G
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn9231(m, W, U, X, V, P, k)
	a = m.M
	b = m.StepsLeft
	aD = 1
	co = m.G1
	if co == aD {
		aE = U
		aF = V
		aG = W
		aH = X
		aI = aD
		goto f
	}
	goto aj
ak:
	m.G0 = k + 16
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(c+192)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	goto c
J:
	m.G0 = e + 16
	goto K
}
func Fn9516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, aV, aW, aX, aY, aZ, f, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var c, k, n, ae, af, ag, ah, ai, aj, a9, ba, bb, bc, bd, be, bf int32
	var r, bg, bh, b, ak, al, bi, am, an, ao, ap, aq, B, ar, bj, as int32
	var at, au, bk, av, aw, ax, s, t, u, v, p, C, D, bl, ay, az int32
	var E, bm, bn, bo, bp, bq, g, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var w, F, G, H, I, J, K, L, aA, bA, bB, bC, bD, bE, bF, bG int32
	var aB, bH, aC, l, aD, bI, bJ, N, aE, aF, x, bK, aG, bL, bM, aH int32
	var e, bN, bO, bP, bQ, bR, bS, bT, bU, h, bV, bW, bX, aI, bY, o int32
	var bZ, O, P, Q, aJ, b0, aK, aL, aM, aN, R, y, S, b1, aO, b2 int32
	var b3, b4, T, U, b5, aP, b6, b7, b8, b9, ca, V, cb, cc, cd, z int32
	var q, A, ce, cf, cg, ch, ci, cj, ck, aQ, cl, cm, aR, cn, aS, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, W, cx, cy, cz, cA, cB, aT, cC int32
	var cD, X, Y, Z, aa, ab, ac, ad, cE, cF, cG, cH, cI, cJ, i, cK int32
	var cL, cM int32
	var aU, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	j = 0
	aV = m.G1
	if aV == 2 {
		goto e
	}
	c = l0
	k = l1
	n = l2
	ae = j
	af = j
	ag = j
	ah = j
	ai = j
	aj = j
f:
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	r = j
h:
	bg = m.G1
	if bg == 0 {
		goto i
	}
	s = k
	t = ae
	u = af
	v = ag
	p = ah
	C = ai
	D = aj
j:
	bl = m.G1
	ay = 0
	if base.B2i32(bl == ay)|base.B2i32(r == ay) != 0 {
		goto k
	}
	o = s
l:
	bZ = m.G1
	if bZ == 0 {
		goto m
	}
	R = u
	y = v
	S = p
n:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
p:
	b3 = m.G1
	if b3 == 0 {
		goto q
	}
	T = c
	U = n
r:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(r == 2) != 0 {
		goto s
	}
t:
	cB = m.G1
	if cB == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 36
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = a0
	k = a8
	n = a1
	ae = a2
	af = a3
	ag = a4
	ah = a5
	ai = a6
	aj = a7
	goto f
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ad
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = D
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 36
	m.StepsLeft = d
	return 0
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	r = bf
	goto h
i:
	bh = m.G0
	b = bh - 80
	m.G0 = b
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 18106728
	al = c + 28
	bi = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bi + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	an = *(*int32)(unsafe.Add(a, uint32(c+204)))
	ao = c + 196
	if k != 0 {
		goto v
	}
	ap = ao
w:
	aq = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an - aq
	B = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq - B
	ar = 0
	if k != 0 {
		goto x
	}
	at = ar
	au = ar
y:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	if ao != 0 {
		goto z
	}
	aw = 0
	ax = ak
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	cN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	cP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
	s = b + 32
	t = b
	u = b + 24
	v = b + 16
	p = b + 8
	C = am
	D = bk
	goto j
v:
	ap = k
	goto w
x:
	bj = *(*int32)(unsafe.Add(a, uint32(k+8)))
	as = *(*int32)(unsafe.Add(a, uint32(k+4)))
	at = bj - as
	au = as - B
	goto y
z:
	av = *(*int32)(unsafe.Add(a, uint32(c+200)))
	aw = an - av
	ax = av - B
	goto A
k:
	az = 2
	E = 0
	bm = m.G1
	if bm == az {
		goto B
	}
	w = D
	F = C
	G = az
	H = s
	I = u
	J = v
	K = p
	L = t
	aA = E
C:
	bA = m.G1
	if bA == 2 {
		goto D
	}
	aB = E
E:
	bH = m.G1
	if bH == 0 {
		goto F
	}
	l = aA
	aD = E
G:
	bI = m.G1
	if bI == 0 {
		goto H
	}
I:
	bK = m.G1
	aG = 0
	if base.B2i32(bK == aG)|base.B2i32(aB == aG) != 0 {
		goto J
	}
	aH = l
K:
	e = aH
L:
	bN = m.G1
	if bN == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bY = m.G1
	if bY == 1 {
		X = c
		Y = s
		Z = n
		aa = u
		ab = v
		ac = p
		ad = 0
		goto a
	}
	o = aI
	goto l
B:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 36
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
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = br
	F = bz
	G = bs
	H = bt
	I = bu
	J = bv
	K = bw
	L = bx
	aA = by
	goto C
N:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 36
	aI = 0
	goto b
D:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aB = bG
	goto E
F:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	l = aC
	aD = base.B2i32(aC == 0)
	goto G
H:
	if aD != 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	N = *(*int32)(unsafe.Add(a, uint32(l+8)))
	aE = bJ - N
	aF = l + N
	x = (-12 - aF) & 3
	if uint32(aE) < uint32(x) {
		goto c
	}
	if !(uint32(aE-x) < 48) {
		*(*int32)(unsafe.Add(a, uint32(l+8))) = x + N + 48
		e = x + (aF + 12)
		goto L
	}
c:
	goto I
J:
	m.StepsLeft = d - 1
	bL = Fn9182(m, w, 48, 4)
	a = m.M
	d = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto N
	}
	aH = bL
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(G)
	bO = 144
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bO)
	cR = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cV
	aI = e
	goto b
m:
	O = *(*int32)(unsafe.Add(a, uint32(c+204)))
	P = *(*int32)(unsafe.Add(a, uint32(c+196)))
	if base.B2i32(P != 157)&base.B2i32(P != 27) == 0 {
		goto O
	}
	aL = P
	aM = O
	aN = p
P:
	if n != 0 {
		goto Q
	}
R:
	R = aL
	y = aM
	S = aN
	goto n
O:
	Q = O - 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	b0 = base.B2i32(aJ == 64)
	if aJ == 64 {
		goto S
	}
	aK = O
T:
	aL = Q
	aM = aK
	aN = b0
	goto P
S:
	aK = Q
	goto T
Q:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = n
	goto R
o:
	m.StepsLeft = d - 1
	Fn9371(m, c)
	a = m.M
	d = m.StepsLeft
	aO = 1
	b2 = m.G1
	if b2 == aO {
		X = c
		Y = o
		Z = n
		aa = R
		ab = y
		ac = S
		ad = aO
		goto a
	}
	goto p
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(c+188)))
	T = b4
	U = o + 40
	goto r
s:
	aP = 0
	b6 = m.G1
	if b6 == 2 {
		goto U
	}
	z = U
	q = T
	A = y
V:
	ce = m.G1
	if ce == 2 {
		goto W
	}
	aQ = aP
X:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto Y
	}
	aR = base.B2i32(uint32(q) <= uint32(A))
Z:
	if base.B2i32(cl == 0)&aR == 0 {
		goto aa
	}
ab:
	cq = m.G1
	if cq == 0 {
		goto ac
	}
d:
	cA = m.G1
	if cA == 1 {
		X = T
		Y = o
		Z = U
		aa = R
		ab = y
		ac = S
		ad = 2
		goto a
	}
	goto t
U:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	cc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(V)+8))
	z = cb
	q = cc
	A = cd
	goto V
ad:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = A
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 12
	goto d
W:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aQ = ck
	goto X
Y:
	aR = aP
	goto Z
aa:
	cn = m.G1
	aS = 0
	if base.B2i32(cn == aS)|base.B2i32(aQ == aS) != 0 {
		goto ae
	}
af:
	cp = m.G1
	if cp == 0 {
		goto ag
	}
	goto ab
ae:
	m.StepsLeft = d - 1
	Fn9753(m, 16893236, 16908552, 10, 16794253)
	a = m.M
	d = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ad
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(z))) = q
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = A - q
	goto d
u:
	aT = o + 2
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	cD = cC | 16
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(cD)
	m.G0 = t + 80
	m.StepsLeft = d
	return o
}
func Fn9523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aJ, aK, aL, aM, aN, k, aO, aP, aQ, aR, aS, aT, aU, c, d int32
	var e, R, an, ao, ap, aV, aW, aX, aY, aZ, a0, a1, A, a2, aq, ar int32
	var B, h, S, i, a3, p, j, a4, C, f, a5, D, a6, T, as, a7 int32
	var a8, at, E, F, G, H, I, a9, au, ba, bb, l, q, J, U, g int32
	var bc, V, bd, be, av, W, bf, bg, K, L, X, N, O, bh, aw, bi int32
	var bj, ax, Y, P, Z, s, bk, ay, az, aA, aB, t, u, v, w, x int32
	var r, y, bl, z, Q, aC, aD, aE, aF, aG, bm, aH, aa, bn, bo, ab int32
	var ac, aI, ad, ae, bp, bq, br, af, ag, ah, ai, aj, ak, al, am, bs int32
	var bt, bu, bv, bw, bx, n, by, bz, bA int32
	o = 0
	aJ = m.G1
	if aJ == 2 {
		goto e
	}
	c = l0
	d = l1
	e = l2
	R = o
	an = o
	ao = o
	ap = o
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	A = o
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	B = an
	h = ao
	S = o
	i = ap
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	C = R
	f = B
l:
	a5 = m.G1
	if a5 == 0 {
		goto m
	}
	E = c
	F = d
	G = e
	H = C
	I = i
n:
	a9 = m.G1
	au = 0
	if base.B2i32(a9 == au)|base.B2i32(A == au) != 0 {
		goto o
	}
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	l = E
	q = F
	J = G
	U = H
	g = I
c:
	bc = m.G1
	if bc != 0 {
		goto r
	}
	V = base.B2i32(f == 1)
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	K = l
	L = q
	X = J
	N = V
	O = f
u:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(A == 1) != 0 {
		goto v
	}
w:
	bj = m.G1
	if bj == 0 {
		goto x
	}
	ax = K
	Y = L
	P = X
	Z = N
	s = O
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
	aA = ax
	aB = h
A:
	t = aA
	u = Y
	v = P
	w = Z
	x = s
	r = aB
	y = g
a:
	bl = m.G1
	if bl == 0 {
		goto B
	}
	z = t
	Q = u
	aC = v
	aD = w
	aE = x
	aF = r
	aG = y
C:
	bm = m.G1
	if bm == 0 {
		goto D
	}
	ab = z
	ac = Q
	aI = aC
	ad = aD
	ae = aE
E:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(A == 2) != 0 {
		goto F
	}
G:
	br = m.G1
	if br == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+24))
	c = aO
	d = aP
	e = aQ
	R = aR
	an = aS
	ao = aU
	ap = aT
	goto f
b:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = am
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ak
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 28
	m.StepsLeft = b
	return 0
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	A = a1
	goto h
i:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[104])))
	B = base.B2i32(ar == 0)
	h = 1
	S = aq
	i = ar
	goto j
k:
	if B != 0 {
		t = c
		u = d
		v = e
		w = R
		x = B
		r = h
		y = i
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	j = S & 1073741823
	if base.B2i32(j != 69)&base.B2i32(j != 130) != 0 {
		goto I
	}
	if p == 6 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 5
		m.StepsLeft = b
		return 1
	}
I:
	if p&-2 != 4 {
		goto d
	}
	switch j - 149 {
	case 0, 16:
		z = c
		Q = d
		aC = e
		aD = j
		aE = p
		aF = h
		aG = i
		goto C
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto d
	default:
	}
	if j == 69 {
		t = c
		u = d
		v = e
		w = j
		x = p
		r = h
		y = i
		goto a
	}
	a4 = base.B2i32(j == 130)
	if j == 130 {
		t = c
		u = d
		v = e
		w = a4
		x = p
		r = h
		y = i
		goto a
	}
d:
	C = base.B2i32(S != 161)
	f = p
	goto l
m:
	if C != 0 {
		l = c
		q = d
		J = e
		U = C
		g = i
		goto c
	}
	D = 2
	a6 = base.B2i32(uint32(D) < uint32(f-D))
	if uint32(D) < uint32(f-D) {
		l = c
		q = d
		J = e
		U = a6
		g = i
		goto c
	}
	T = 4
	as = *(*int32)(unsafe.Add(a, uint32(d+T)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if f == T {
		goto J
	}
	at = 214
K:
	E = as - a7
	F = a8 - as
	G = at
	H = c + T
	I = c + 276
	goto n
J:
	at = 208
	goto K
o:
	m.StepsLeft = b - 1
	Fn9227(m, H, I, E, F, G)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		af = E
		ag = F
		ah = G
		ai = H
		aj = f
		ak = h
		al = I
		am = 0
		goto b
	}
	goto p
q:
	m.StepsLeft = b
	return 0
r:
	V = U
	goto s
t:
	if V == 0 {
		goto L
	}
M:
	av = 4
	W = *(*int32)(unsafe.Add(a, uint32(q+av)))
	bf = *(*int32)(unsafe.Add(a, uint32(l+172)))
	bg = *(*int32)(unsafe.Add(a, uint32(q+8)))
	K = W - bf
	L = bg - W
	X = W
	N = l + 276
	O = l + av
	goto u
L:
	be = base.B2i32(uint32(g) <= uint32(f))
	if uint32(g) <= uint32(f) {
		ax = l
		Y = q
		P = J
		Z = be
		s = f
		goto y
	}
	goto M
v:
	m.StepsLeft = b - 1
	Fn9227(m, O, N, K, L, 214)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bi = m.G1
	if bi == aw {
		af = K
		ag = L
		ah = X
		ai = N
		aj = O
		ak = h
		al = g
		am = aw
		goto b
	}
	goto w
x:
	m.StepsLeft = b
	return 0
z:
	ay = 1
	az = base.B2i32(uint32(s) <= uint32(g))
	if uint32(s) <= uint32(g) {
		t = az
		u = Y
		v = P
		w = Z
		x = s
		r = ay
		y = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = g
	aA = az
	aB = ay
	goto A
B:
	m.StepsLeft = b
	return r
D:
	aH = 4
	aa = *(*int32)(unsafe.Add(a, uint32(Q+aH)))
	bn = *(*int32)(unsafe.Add(a, uint32(z+172)))
	bo = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	ab = aa - bn
	ac = bo - aa
	aI = aa
	ad = z + 276
	ae = z + aH
	goto E
F:
	m.StepsLeft = b - 1
	Fn9227(m, ae, ad, ab, ac, 216)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		af = ab
		ag = ac
		ah = aI
		ai = ad
		aj = ae
		ak = aF
		al = aG
		am = 2
		goto b
	}
	goto G
H:
	m.StepsLeft = b
	return 0
}
func Fn9629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bi, bj, bk, bl, bm, r, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var C, z, D, d, s, u, v, w, U, bw, bx, by, bz, bA, bB, bC int32
	var f, bD, ap, aq, bE, bF, bG, bH, bI, bJ, bK, V, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, ar, as, bT, bU, at, bV, bW, bX, bY, bZ, b0, au int32
	var b1, b2, b3, b4, b5, av, b6, e, b7, aw, b8, b9, ca, cb, cc, E int32
	var cd, ce, cf, cg, ch, W, X, Y, Z, aa, ci, cj, ck, cl, cm, cn int32
	var co, ab, cp, ax, cq, cr, H, cs, ay, ct, cu, az, aA, cv, cw, cx int32
	var cy, cz, cA, F, cB, cC, cD, aB, aC, cE, c, cF, cG, cH, ac, cI int32
	var cJ, cK, cL, ad, cM, cN, cO, I, cP, aD, cQ, cR, cS, cT, cU, aE int32
	var cV, cW, J, aF, cX, ae, cY, cZ, c0, c1, c2, c3, c4, c5, aG, c6 int32
	var c7, af, c8, aH, aI, aJ, c9, da, aK, db, dc, dd, de, df, dg, aL int32
	var dh, di, dj, aM, dk, x, dl, dm, K, dn, aN, do, dp, dq, dr, ds int32
	var aO, dt, du, L, aP, dv, dw, dx, dy, dz, dA, dB, aQ, dC, dD, ag int32
	var dE, aR, dF, dG, aS, dH, dI, dJ, dK, dL, dM, dN, aT, dO, dP, dQ int32
	var aU, dR, q, dS, ah, dT, dU, aV, G, N, ai, dV, aW, dW, dX, dY int32
	var dZ, d0, aX, d1, d2, O, aY, d3, d4, d5, d6, d7, d8, d9, aZ, ea int32
	var eb, aj, ec, a0, ed, ee, a1, ef, eg, eh, ei, ej, ek, el, a2, em int32
	var en, eo, a3, ep, y, eq, a4, a5, P, ak, er, a6, es, et, eu, ev int32
	var ew, a7, ex, ey, Q, a8, ez, eA, eB, eC, eD, eE, eF, a9, eG, eH int32
	var al, eI, ba, eJ, eK, bb, eL, eM, eN, eO, eP, eQ, eR, bc, eS, eT int32
	var eU, bd, eV, A, eW, eX, R, eY, eZ, e0, S, e1, e2, T, e3, e4 int32
	var e5, e6, am, e7, e8, e9, fa, be, an, bf, bg, ao, bh, g, h, i int32
	var j, k, l, n, o, p, fb, fc, fd, fe, ff, fg, t, fh, fi, fj int32
	B = 0
	bi = m.G1
	if bi == 2 {
		goto k
	}
	C = l0
	z = l1
	D = l2
	d = l3
	s = l4
	u = B
	v = B
	w = B
	U = B
l:
	bw = m.G1
	if bw == 2 {
		goto m
	}
	f = B
n:
	bD = m.G1
	ap = 0
	if base.B2i32(bD == ap)|base.B2i32(f == ap) != 0 {
		goto o
	}
	e = U
p:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	c = D
r:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
	ac = z
t:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(f == 3) != 0 {
		goto u
	}
v:
	cK = m.G1
	if cK == 0 {
		goto w
	}
	ad = ac
x:
	cM = m.G1
	if cM == 0 {
		goto y
	}
	I = ad
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 4) != 0 {
		goto A
	}
	x = w
B:
	dl = m.G1
	if dl == 0 {
		goto C
	}
	K = I
D:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 5) != 0 {
		goto E
	}
	q = K
F:
	dS = m.G1
	if dS == 0 {
		goto G
	}
	G = s
	N = u
	ai = v
H:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 6) != 0 {
		goto I
	}
	y = N
J:
	eq = m.G1
	if eq == 0 {
		goto K
	}
	P = G
	ak = ai
L:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 7) != 0 {
		goto M
	}
	A = P
N:
	eW = m.G1
	if eW == 0 {
		goto O
	}
	R = ak
P:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 8) != 0 {
		goto Q
	}
	S = x
R:
	e1 = m.G1
	if e1 == 0 {
		goto S
	}
	T = R
T:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(f == 9) != 0 {
		goto U
	}
V:
	e5 = m.G1
	if e5 == 0 {
		goto W
	}
	am = d
X:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(f == 10) != 0 {
		goto Y
	}
Z:
	e9 = m.G1
	if e9 == 0 {
		goto aa
	}
b:
	fa = m.G1
	if fa == 0 {
		goto ab
	}
ac:
	m.StepsLeft = b
	return
k:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 36
	bm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+16))
	br = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	C = bn
	z = bv
	D = bo
	d = bp
	s = bq
	u = br
	v = bs
	w = bt
	U = bu
	goto l
a:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = p
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = o
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 36
	m.StepsLeft = b
	return
m:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	f = bC
	goto n
o:
	aq = 0
	bE = m.G1
	if bE == 2 {
		goto ad
	}
	V = aq
ae:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto af
	}
	ar = aq
ag:
	if base.B2i32(bL == 0)|base.B2i32(ar == 0) != 0 {
		goto ah
	}
	at = V
ai:
	bV = m.G1
	if bV == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b6 = m.G1
	if b6 == 1 {
		g = z
		h = D
		i = d
		j = s
		k = u
		l = v
		n = w
		o = U
		p = 0
		goto a
	}
	e = av
	goto p
ad:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	V = bK
	goto ae
ak:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + au
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = V
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + au
	av = 0
	goto c
af:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ar = bS
	goto ag
ah:
	as = 1
	m.StepsLeft = b - 1
	bT = Fn4475(m, as, 12)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == as {
		goto ak
	}
	at = bT
	goto ai
aj:
	av = at
	goto c
q:
	aw = 0
	b8 = m.G1
	if b8 == 2 {
		goto al
	}
	W = e
	X = z
	Y = D
	Z = d
	aa = aw
am:
	ci = m.G1
	if ci == 2 {
		goto an
	}
	ab = aw
ao:
	cp = m.G1
	ax = 0
	if base.B2i32(cp == ax)|base.B2i32(ab == ax) != 0 {
		goto ap
	}
	H = aa
aq:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ab == 1) != 0 {
		goto ar
	}
as:
	cu = m.G1
	if cu == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = 1
	cE = m.G1
	if cE == aC {
		g = z
		h = D
		i = d
		j = s
		k = u
		l = v
		n = w
		o = e
		p = aC
		goto a
	}
	c = aB
	goto r
al:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 20
	cc = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	ce = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(E)+16))
	W = cd
	X = ce
	Y = cf
	Z = cg
	aa = ch
	goto am
e:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aA
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(F))) = W
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = az
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	aB = 0
	goto d
an:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ab = co
	goto ao
ap:
	m.StepsLeft = b - 1
	cq = Fn4592(m, 576)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		az = aa
		aA = 0
		goto e
	}
	H = cq
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn9363(m, W, H, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	ay = 1
	ct = m.G1
	if ct == ay {
		az = H
		aA = ay
		goto e
	}
	goto as
at:
	aB = H
	goto d
s:
	m.StepsLeft = b - 1
	cG = Fn9370(m, c)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		g = z
		h = c
		i = d
		j = s
		k = u
		l = v
		n = w
		o = e
		p = 2
		goto a
	}
	ac = cG
	goto t
u:
	m.StepsLeft = b - 1
	Fn9622(m, C, c, d, s)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = ac
		h = c
		i = d
		j = s
		k = u
		l = v
		n = w
		o = e
		p = 3
		goto a
	}
	goto v
w:
	cL = *(*int32)(unsafe.Add(a, uint32(C)))
	ad = cL
	goto x
y:
	if ad != 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+336)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	I = cO
	goto z
A:
	aD = 0
	cQ = m.G1
	if cQ == 2 {
		goto au
	}
	J = I
	aF = aD
av:
	cX = m.G1
	if cX != 0 {
		goto aw
	}
	ae = 0
ax:
	cY = m.G1
	cZ = m.G1
	if cZ == 2 {
		goto ay
	}
	aG = aD
az:
	if base.B2i32(cY == 0)|base.B2i32(aG == 0) != 0 {
		goto aA
	}
	af = J
aB:
	c8 = m.G1
	if c8 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dk = m.G1
	if dk == 1 {
		g = I
		h = c
		i = d
		j = s
		k = u
		l = v
		n = w
		o = e
		p = 4
		goto a
	}
	x = aM
	goto B
aD:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = J
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ae
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	aM = 0
	goto f
au:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aE)))
	cW = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	J = cV
	aF = cW
	goto av
aw:
	ae = aF
	goto ax
ay:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aG = c5
	goto az
aA:
	m.StepsLeft = b - 1
	c6 = Fn3569(m, J)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aD
	}
	af = c6
	goto aB
aC:
	aH = 0
	if aH < af {
		goto aE
	}
	aI = aH
aF:
	aJ = aI & 16777215
	c9 = *(*int32)(unsafe.Add(a, _consts[57]))
	if aJ < c9 {
		goto aG
	}
	aK = ae
aH:
	aM = aK
	goto f
aE:
	aI = af
	goto aF
aG:
	da = *(*int32)(unsafe.Add(a, uint32(aJ<<4)+uint32(_consts[58])))
	aK = da
	goto aH
C:
	dm = *(*int32)(unsafe.Add(a, uint32(c+216)))
	K = dm
	goto D
E:
	aN = 0
	do = m.G1
	if do == 2 {
		goto aI
	}
	L = K
	aP = aN
aJ:
	dv = m.G1
	if dv == 2 {
		goto aK
	}
	aQ = aN
aL:
	dC = m.G1
	if dC == 0 {
		goto aM
	}
	ag = aP
aN:
	dE = m.G1
	aR = 0
	if base.B2i32(dE == aR)|base.B2i32(aQ == aR) != 0 {
		goto aO
	}
	aS = L
aP:
	dH = m.G1
	if dH == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dR = m.G1
	if dR == 1 {
		g = K
		h = c
		i = d
		j = s
		k = u
		l = v
		n = x
		o = e
		p = 5
		goto a
	}
	q = aU
	goto F
aI:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(aO)))
	du = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	L = dt
	aP = du
	goto aJ
aR:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = L
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ag
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	aU = 0
	goto g
aK:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	aQ = dB
	goto aL
aM:
	dD = *(*int32)(unsafe.Add(a, _consts[48]))
	ag = dD
	goto aN
aO:
	m.StepsLeft = b - 1
	dF = Fn3063(m, ag, L)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aR
	}
	aS = dF
	goto aP
aQ:
	aU = aS
	goto g
G:
	ah = *(*int32)(unsafe.Add(a, uint32(c+240)))
	dT = base.B2i32(ah == 0)
	if ah == 0 {
		goto aS
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c+216)))
	aV = dU
aT:
	G = ah
	N = aV
	ai = dT
	goto H
aS:
	aV = 0
	goto aT
I:
	aW = 0
	dW = m.G1
	if dW == 2 {
		goto aU
	}
	O = N
	aY = aW
aV:
	d3 = m.G1
	if d3 == 2 {
		goto aW
	}
	aZ = aW
aX:
	ea = m.G1
	if ea == 0 {
		goto aY
	}
	aj = aY
aZ:
	ec = m.G1
	a0 = 0
	if base.B2i32(ec == a0)|base.B2i32(aZ == a0) != 0 {
		goto a0
	}
	a1 = O
a1:
	ef = m.G1
	if ef == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ep = m.G1
	if ep == 1 {
		g = q
		h = c
		i = d
		j = G
		k = N
		l = ai
		n = x
		o = e
		p = 6
		goto a
	}
	y = a3
	goto J
aU:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 8
	d0 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	O = d1
	aY = d2
	goto aV
a3:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = O
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aj
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	a3 = 0
	goto h
aW:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	aZ = d9
	goto aX
aY:
	eb = *(*int32)(unsafe.Add(a, _consts[48]))
	aj = eb
	goto aZ
a0:
	m.StepsLeft = b - 1
	ed = Fn3063(m, aj, O)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto a3
	}
	a1 = ed
	goto a1
a2:
	a3 = a1
	goto h
K:
	a4 = G + 1
	if G != 0 {
		goto a4
	}
	a5 = 0
a5:
	P = a5
	ak = a4
	goto L
a4:
	a5 = a4
	goto a5
M:
	a6 = 0
	es = m.G1
	if es == 2 {
		goto a6
	}
	Q = P
	a8 = a6
a7:
	ez = m.G1
	if ez == 2 {
		goto a8
	}
	a9 = a6
a9:
	eG = m.G1
	if eG == 0 {
		goto ba
	}
	al = a8
bb:
	eI = m.G1
	ba = 0
	if base.B2i32(eI == ba)|base.B2i32(a9 == ba) != 0 {
		goto bc
	}
	bb = Q
bd:
	eL = m.G1
	if eL == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eV = m.G1
	if eV == 1 {
		g = q
		h = c
		i = d
		j = P
		k = y
		l = ak
		n = x
		o = e
		p = 7
		goto a
	}
	A = bd
	goto N
a6:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 8
	ew = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(a7)))
	ey = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Q = ex
	a8 = ey
	goto a7
bf:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = Q
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = al
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 8
	bd = 0
	goto i
a8:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	a9 = eF
	goto a9
ba:
	eH = *(*int32)(unsafe.Add(a, _consts[48]))
	al = eH
	goto bb
bc:
	m.StepsLeft = b - 1
	eJ = Fn3063(m, al, Q)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto bf
	}
	bb = eJ
	goto bd
be:
	bd = bb
	goto i
O:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d+50))))
	R = eX
	goto P
Q:
	m.StepsLeft = b - 1
	eZ = Fn9593(m, c, x, q, y, A, R)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		g = q
		h = c
		i = d
		j = A
		k = y
		l = R
		n = x
		o = e
		p = 8
		goto a
	}
	S = eZ
	goto R
S:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+50))))
	T = e2
	goto T
U:
	m.StepsLeft = b - 1
	Fn9626(m, c, q, S, T)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		g = q
		h = c
		i = d
		j = A
		k = y
		l = T
		n = S
		o = e
		p = 9
		goto a
	}
	goto V
W:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+50))))
	am = e6
	goto X
Y:
	m.StepsLeft = b - 1
	Fn9627(m, c, q, y, A, am)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		g = q
		h = c
		i = am
		j = A
		k = y
		l = T
		n = S
		o = e
		p = 10
		goto a
	}
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(q) << 32
	goto b
ab:
	m.StepsLeft = b - 1
	Fn9204(m, c+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9184(m, c+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9184(m, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, c)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if be != 0 {
		goto bg
	}
bh:
	bg = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bg != 0 {
		goto bi
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, e)
	a = m.M
	b = m.StepsLeft
	goto ac
bg:
	an = be
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = b - 1
	Fn4615(m, an)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		an = bf
		goto bj
	}
	goto bh
bi:
	ao = bg
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	Fn4615(m, ao)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		ao = bh
		goto bk
	}
	goto j
	goto j
}
