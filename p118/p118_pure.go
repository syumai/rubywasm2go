package p118

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p108"
	"unsafe"
)

func Fn168(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aI, aJ, aK, aL, aM, x, aN, aO, aP, aQ, aR, c, d, am, D int32
	var p, aS, aT, aU, aV, aW, aX, aY, e, aZ, r, a0, E, y, F, a1 int32
	var an, a2, ao, a3, a4, a5, ap, G, a6, aq, ar, H, R, z, a7, I int32
	var S, T, a8, as, a9, ba, at, bb, au, bc, av, bd, be, U, aw, ax int32
	var q, f, bf, bg, A, bh, ay, bi, bj, bk, V, bl, s, bm, W, bn int32
	var bo, bp, bq, br, J, bs, bt, bu, bv, K, X, Y, Z, bw, bx, by int32
	var bz, bA, bB, bC, bD, az, aA, bE, bF, aB, bG, bH, bI, bJ, bK, bL int32
	var bM, L, bN, bO, bP, aC, bQ, g, bR, bS, bT, aa, aD, ab, aE, aF int32
	var h, ac, aG, bU, N, O, P, bV, aH, bW, bX, bY, Q, bZ, b0, b1 int32
	var b2, t, u, v, w, b3, b4, b5, ad, ae, af, ag, b6, b7, b8, ah int32
	var ai, aj, ak, b9, ca, al, cb, cc, cd, i, j, k, l, n, o, ce int32
	var cf, cg, ch, ci, cj, B, ck, cl, cm int32
	C = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	c = l0
	d = l1
	am = C
	D = C
	p = C
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	e = C
k:
	aZ = m.G1
	if aZ != 0 {
		goto l
	}
	r = base.B2i32(c == 0)
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	y = r
	F = D
o:
	a1 = m.G1
	if y != 0 {
		goto p
	}
	an = 1
q:
	if an != 0 {
		goto r
	}
	G = F
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	H = y
	R = G
	z = p
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
	T = R
w:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	ba = m.G1
	if ba == 0 {
		goto z
	}
	at = T
A:
	bb = m.G1
	if bb == 0 {
		goto B
	}
	q = H
	f = at
C:
	bf = m.G1
	if bf == 0 {
		goto D
	}
	A = z
E:
	bh = m.G1
	if A != 0 {
		goto F
	}
	ay = 1
G:
	if ay != 0 {
		goto H
	}
	s = A
I:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	g = d
K:
	bR = m.G1
	if bR == 0 {
		goto L
	}
	aF = q
M:
	h = g
	ac = aF
	aG = s
N:
	bU = m.G1
	if bU == 0 {
		goto O
	}
	O = ac
	P = aG
P:
	bV = m.G1
	if O != 0 {
		goto Q
	}
	aH = 1
R:
	if aH != 0 {
		goto S
	}
T:
	bY = m.G1
	if bY == 0 {
		goto U
	}
	Q = O
V:
	bZ = m.G1
	if bZ == 0 {
		goto W
	}
X:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
c:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	t = h
	u = Q
	v = f
	w = P
b:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	ad = t
	ae = u
	af = v
	ag = w
ad:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	b8 = m.G1
	if b8 == 0 {
		goto ag
	}
	ah = ad
	ai = ae
	aj = af
	ak = ag
f:
	b9 = m.G1
	if b9 == 0 {
		goto ah
	}
	al = c
ai:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
ak:
	cd = m.G1
	if cd == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = aN
	d = aR
	am = aO
	D = aP
	p = aQ
	goto i
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = o
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	m.StepsLeft = b
	return 0
j:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	e = aY
	goto k
l:
	r = am
	goto m
n:
	if r != 0 {
		t = d
		u = r
		v = D
		w = p
		goto b
	}
	if c&3 != 0 {
		t = d
		u = r
		v = D
		w = p
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&2048 != 0 {
		t = d
		u = r
		v = E
		w = p
		goto b
	}
	y = base.B2i32(E&16415 != 16389)
	F = E
	goto o
p:
	an = a1
	goto q
r:
	a2 = m.G1
	ao = 0
	if base.B2i32(a2 == ao)|base.B2i32(e == ao) != 0 {
		goto am
	}
an:
	a4 = m.G1
	if a4 != 0 {
		goto ao
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = a5
ap:
	G = ap
	goto s
am:
	m.StepsLeft = b - 1
	Fn9522(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		i = c
		j = d
		k = y
		l = F
		n = p
		o = 0
		goto a
	}
	goto an
ao:
	ap = F
	goto ap
t:
	if G&31 != 12 {
		ad = d
		ae = y
		af = G
		ag = p
		goto ad
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = aq & -2
	H = ar
	R = ar
	z = aq
	goto u
v:
	I = R
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 25588752 {
		at = I
		goto A
	}
	S = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if S != 0 {
		I = S
		goto aq
	}
	T = S
	goto w
x:
	m.StepsLeft = b - 1
	Fn5081(m, H, 25588752)
	a = m.M
	b = m.StepsLeft
	as = 1
	a9 = m.G1
	if a9 == as {
		i = c
		j = d
		k = H
		l = T
		n = z
		o = as
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	au = c + 20
	if z&1 == 0 {
		goto ar
	}
	av = au
as:
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd&31 != 12 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+16)))
	U = be & -2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 27855584 {
		ax = 6
		goto au
	}
	aw = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aw != 0 {
		U = aw
		goto at
	}
d:
	ax = 0
au:
	q = ax
	f = av
	goto C
ar:
	bc = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bc
	goto as
D:
	if q != 0 {
		h = d
		ac = q
		aG = z
		goto N
	}
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	A = bg
	goto E
F:
	ay = bh
	goto G
H:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 2) != 0 {
		goto av
	}
	V = A
aw:
	bl = m.G1
	if bl == 0 {
		goto ax
	}
ay:
	s = V
	goto I
av:
	m.StepsLeft = b - 1
	bj = Fn9951(m, 25297217, 7)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		i = c
		j = d
		k = q
		l = f
		n = A
		o = 2
		goto a
	}
	V = bj
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[0])) = V
	goto ay
J:
	W = 0
	bn = m.G1
	if bn == 2 {
		goto az
	}
	K = d
	X = s
	Y = W
	Z = W
aA:
	bw = m.G1
	bx = m.G1
	if bx == 2 {
		goto aB
	}
	az = W
aC:
	if base.B2i32(bw == 0)|base.B2i32(az == 0) != 0 {
		goto aD
	}
	aB = K
aE:
	bG = m.G1
	if bG == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bQ = m.G1
	if bQ == 1 {
		i = c
		j = d
		k = q
		l = f
		n = s
		o = 3
		goto a
	}
	g = aC
	goto K
az:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	bt = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = bs
	X = bt
	Y = bu
	Z = bv
	goto aA
aG:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aA
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = Z
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 16
	aC = 0
	goto g
aB:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	az = bD
	goto aC
aD:
	aA = 0
	m.StepsLeft = b - 1
	bE = Fn10854(m, K, X, Y, Z, 10, aA)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto aG
	}
	aB = bE
	goto aE
aF:
	aC = aB
	goto g
L:
	if g == 10 {
		ah = g
		ai = q
		aj = f
		ak = s
		goto f
	}
	if g == 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if bS&31 != 12 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aa = bT & -2
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 27855584 {
		ab = 6
		goto aI
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aD != 0 {
		aa = aD
		goto aH
	}
e:
	ab = 0
aI:
	aE = base.B2i32(ab == 0)
	if ab == 0 {
		ah = g
		ai = aE
		aj = f
		ak = s
		goto f
	}
	aF = aE
	goto M
O:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N&2048 != 0 {
		t = h
		u = ac
		v = f
		w = N
		goto b
	}
	O = base.B2i32(N&16415 != 16389)
	P = N
	goto P
Q:
	aH = bV
	goto R
S:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 4) != 0 {
		goto aJ
	}
aK:
	goto T
aJ:
	m.StepsLeft = b - 1
	Fn9522(m, c)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		i = c
		j = h
		k = O
		l = f
		n = P
		o = 4
		goto a
	}
	goto aK
U:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	Q = base.B2i32(h == 0)
	goto V
W:
	if Q != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5611(m, c, h)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = c
		j = h
		k = Q
		l = f
		n = P
		o = 5
		goto a
	}
	goto c
Z:
	m.StepsLeft = b
	return 2
aa:
	m.StepsLeft = b - 1
	Fn5185(m, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = c
		j = t
		k = u
		l = v
		n = w
		o = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5082(m, c, 25258590)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		i = c
		j = ad
		k = ae
		l = af
		n = ag
		o = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	al = ca
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5041(m, al, 25297561, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		i = al
		j = ah
		k = ai
		l = aj
		n = ak
		o = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bl, cA, cB, cC, cD, cE, D, cF, cG, cH, cI, cJ, y, d, S, h int32
	var bm, cK, cL, cM, cN, cO, cP, cQ, i, cR, cS, bn, l, cT, at, cU int32
	var au, E, T, cV, bo, av, cW, cX, cY, cZ, c0, U, c1, c2, c3, c4 int32
	var V, aw, ax, ay, c5, c6, c7, c8, c9, da, db, dc, bp, bq, dd, de int32
	var br, df, dg, dh, di, dj, dk, dl, W, dm, dn, do, bs, dp, c, dq int32
	var F, dr, az, G, ds, bt, dt, X, du, dv, dw, dx, dy, Y, dz, dA int32
	var dB, dC, j, bu, bv, aA, dD, dE, dF, dG, dH, dI, dJ, aB, dK, dL int32
	var bw, bx, Z, aC, dM, by, aD, dN, bz, dO, dP, aE, dQ, bA, dR, dS int32
	var dT, dU, bB, aa, aF, aG, dV, dW, bC, dX, aH, dY, dZ, bD, bE, bF int32
	var bG, d0, d1, d2, d3, d4, d5, ab, d6, d7, d8, bH, bI, d9, bJ, t int32
	var ea, aI, eb, H, ec, aJ, bK, bL, aK, aL, ed, bM, ee, ef, eg, eh int32
	var ei, aM, ej, ek, el, aN, ac, ad, em, en, eo, ep, eq, er, es, aO int32
	var et, eu, bN, ev, bO, ew, ex, aP, ey, bP, ez, eA, bQ, bR, eB, eC int32
	var eD, eE, eF, eG, aQ, eH, eI, eJ, eK, eL, z, u, eM, eN, eO, eP int32
	var bS, bT, eQ, ae, eR, eS, eT, eU, eV, eW, aR, eX, eY, eZ, aS, af int32
	var ag, e0, e1, e2, e3, e4, e5, e6, aT, e7, e8, bU, e9, bV, fa, fb int32
	var aU, fc, bW, fd, fe, bX, bY, ff, fg, fh, fi, fj, fk, aV, fl, fm int32
	var fn, fo, fp, f, A, g, fq, bZ, fr, fs, ft, fu, fv, I, fw, fx int32
	var fy, fz, fA, aW, aX, aY, ah, b0, fB, fC, fD, fE, fF, fG, fH, b1 int32
	var fI, fJ, ai, fK, aj, fL, b2, fM, fN, b3, fO, fP, fQ, fR, fS, fT int32
	var fU, J, fV, fW, fX, b4, fY, e, fZ, aZ, K, f0, b5, f1, ak, f2 int32
	var f3, f4, f5, f6, al, f7, f8, f9, ga, k, b6, b7, a0, gb, gc, gd int32
	var ge, gf, gg, gh, a1, gi, gj, b8, b9, am, a2, gk, ca, a3, gl, cb int32
	var gm, gn, a4, gp, cc, gq, gr, gs, gt, cd, an, a5, a6, gu, gv, ce int32
	var gw, a7, gx, gy, cf, cg, ch, ci, gz, gA, gB, gC, gD, gE, ao, gF int32
	var gG, gH, cj, gI, ck, B, gJ, gK, L, gL, gM, cl, v, w, n, x int32
	var gN, N, O, C, P, gO, cm, gP, gQ, gR, gS, gT, a8, gU, gV, gW int32
	var Q, a9, cn, gX, gY, gZ, g0, g1, g2, g3, ba, g4, g5, ap, co, g6 int32
	var cp, cq, g7, g8, g9, ha, bb, hb, cr, hc, hd, cs, ct, he, hf, hg int32
	var hh, hi, hj, bc, hk, hl, hm, hn, ho, bd, be, aq, bf, hp, cu, hq int32
	var hr, hs, ht, hu, bg, hv, hw, hx, bh, ar, as, hy, hz, hA, hB, hC int32
	var hD, hE, bi, hF, hG, cv, hH, cw, hI, hJ, bj, hK, cx, hL, hM, cy int32
	var cz, hN, hO, hP, hQ, hR, hS, bk, hT, hU, hV, hW, hX, o, p, q int32
	var r, s, hY, hZ, h0, h1, h2, h3, R, h4, h5, h6 int32
	bl = 0
	cA = m.G1
	if cA == 2 {
		goto s
	}
	y = l0
	d = l1
	S = l2
	h = l3
	bm = bl
t:
	cK = m.G1
	if cK == 2 {
		goto u
	}
	i = bl
v:
	cR = m.G1
	if cR == 0 {
		goto w
	}
	l = bm
x:
	cT = m.G1
	if cT == 0 {
		goto y
	}
	E = y
	T = S
z:
	cV = m.G1
	bo = 0
	if base.B2i32(cV == bo)|base.B2i32(i == bo) != 0 {
		goto A
	}
	c = T
B:
	dq = m.G1
	if dq == 0 {
		goto C
	}
	F = E
D:
	dr = m.G1
	if dr == 0 {
		goto E
	}
	G = F
F:
	ds = m.G1
	if G != 0 {
		goto G
	}
	bt = 1
H:
	if bt != 0 {
		goto I
	}
	t = G
J:
	ea = m.G1
	if ea == 0 {
		goto K
	}
	aK = t
	aL = h
L:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(i == 2) != 0 {
		goto M
	}
N:
	eL = m.G1
	if eL == 0 {
		goto O
	}
	z = aK
	u = aL
d:
	eM = m.G1
	if eM == 0 {
		goto P
	}
Q:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
S:
	fp = m.G1
	if fp == 0 {
		goto T
	}
	f = z
	A = c
	g = u
c:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(i == 4) != 0 {
		goto U
	}
	e = A
V:
	fZ = m.G1
	if fZ == 0 {
		goto W
	}
	K = d
X:
	f0 = m.G1
	if K != 0 {
		goto Y
	}
	b5 = 1
Z:
	if b5 != 0 {
		goto aa
	}
	B = K
ab:
	gJ = m.G1
	if gJ == 0 {
		goto ac
	}
	cl = B
ad:
	v = f
	w = cl
	n = e
	x = g
b:
	gN = m.G1
	if gN == 0 {
		goto ae
	}
	N = v
	O = w
	C = n
	P = x
e:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(i == 6) != 0 {
		goto af
	}
ag:
	ho = m.G1
	if ho == 0 {
		goto ah
	}
	bd = N
	be = O
	aq = C
	bf = P
g:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(i == 7) != 0 {
		goto ai
	}
aj:
	hX = m.G1
	if hX == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	cG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	y = cF
	d = cJ
	S = cG
	h = cH
	bm = cI
	goto t
a:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = s
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = l
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 20
	m.StepsLeft = b
	return 0
u:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	i = cQ
	goto v
w:
	cS = m.G0
	bn = cS - 16
	m.G0 = bn
	l = bn
	goto x
y:
	if S != 0 {
		f = y
		A = S
		g = h
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(at)+40)))
	if cU != 1 {
		f = y
		A = at
		g = h
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if au&-3 == 0 {
		f = y
		A = au
		g = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	E = l + 8
	T = au
	goto z
A:
	av = 2
	cW = m.G1
	if cW == av {
		goto al
	}
	V = T
	aw = av
	ax = E
	ay = av
am:
	c5 = m.G1
	c6 = m.G1
	if c6 == 2 {
		goto an
	}
	bp = 0
ao:
	if base.B2i32(c5 == 0)|base.B2i32(bp == 0) != 0 {
		goto ap
	}
	br = V
aq:
	df = m.G1
	if df == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dp = m.G1
	if dp == 1 {
		o = E
		p = d
		q = T
		r = h
		s = 0
		goto a
	}
	c = bs
	goto B
al:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 16
	c0 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(U)))
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = c1
	aw = c2
	ax = c3
	ay = c4
	goto am
as:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = bq
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ay
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 16
	bs = 0
	goto h
an:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bp = dc
	goto ao
ap:
	bq = 0
	m.StepsLeft = b - 1
	dd = Fn8063(m, V, aw, ax, ay, bq)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto as
	}
	br = dd
	goto aq
ar:
	bs = br
	goto h
C:
	if d == c {
		f = E
		A = c
		g = h
		goto c
	}
	F = base.B2i32(c == 0)
	goto D
E:
	if F != 0 {
		z = F
		u = h
		goto d
	}
	if c&3 != 0 {
		z = F
		u = h
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&31 != 5 {
		z = az
		u = h
		goto d
	}
	G = az & 3145728
	goto F
G:
	bt = ds
	goto H
I:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 1) != 0 {
		goto at
	}
	bJ = G
au:
	t = bJ
	goto J
at:
	X = 0
	du = m.G1
	if du == 2 {
		goto av
	}
	j = c
	bu = X
	bv = X
	aA = X
aw:
	dD = m.G1
	if dD == 2 {
		goto ax
	}
	aB = X
ay:
	dK = m.G1
	if dK == 0 {
		goto az
	}
	Z = bu
	aC = bv
aA:
	dM = m.G1
	if Z != 0 {
		goto aB
	}
	by = 1
aC:
	aD = 0
	dN = m.G1
	if base.B2i32(dN == aD)|base.B2i32(aB == aD) != 0 {
		goto aD
	}
	bz = aD
aE:
	if bz != 0 {
		goto aF
	}
	aE = aC
aG:
	dQ = m.G1
	if dQ == 0 {
		goto aH
	}
	aa = Z
	aF = aE
	aG = aA
aI:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aB == 1) != 0 {
		goto aJ
	}
	aH = aa
aK:
	dY = m.G1
	if dY == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bI = 1
	d9 = m.G1
	if d9 == bI {
		o = G
		p = d
		q = c
		r = h
		s = bI
		goto a
	}
	bJ = bH
	goto au
av:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 16
	dy = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(Y)))
	dA = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	j = dz
	bu = dC
	bv = dA
	aA = dB
	goto aw
j:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = bG
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = j
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bF
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	bH = 0
	goto i
ax:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aB = dJ
	goto ay
az:
	dL = *(*int32)(unsafe.Add(a, uint32(j)))
	bw = 127
	bx = int32(uint32(dL)>>22) & bw
	Z = base.B2i32(bx != bw)
	aC = bx
	goto aA
aB:
	by = dM
	goto aC
aD:
	bz = by
	goto aE
aF:
	m.StepsLeft = b - 1
	dO = Fn4566(m, j)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		bD = Z
		bE = aC
		bF = aA
		bG = 0
		goto j
	}
	aE = dO
	goto aG
aH:
	bA = j + 16
	m.StepsLeft = b - 1
	dR = Fn4573(m, aE)
	a = m.M
	b = m.StepsLeft
	dS = *(*int32)(unsafe.Add(a, uint32(j+12)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if dT&32 != 0 {
		goto aM
	}
	bB = bA
aN:
	aa = bB
	aF = dR
	aG = dS
	goto aI
aM:
	dU = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dU
	goto aN
aJ:
	m.StepsLeft = b - 1
	dW = Fn9497(m, aa, aG, aF)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dX = m.G1
	if dX == bC {
		bD = aa
		bE = aF
		bF = aG
		bG = bC
		goto j
	}
	aH = dW
	goto aK
aL:
	dZ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ&-3145729 | aH
	bH = aH
	goto i
K:
	aI = base.B2i32(t == 1048576)
	if t == 1048576 {
		v = t
		w = d
		n = c
		x = aI
		goto b
	}
	if t == 2097152 {
		goto aO
	}
	bK = t
	bL = aI
aP:
	aK = bK
	aL = bL
	goto L
aO:
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	H = int32(uint32(eb)>>22) & 127
	ec = *(*int32)(unsafe.Add(a, _consts[3]))
	if H == ec {
		v = H
		w = d
		n = c
		x = aI
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	if aJ == H {
		v = H
		w = d
		n = c
		x = aJ
		goto b
	}
	bK = H
	bL = aJ
	goto aP
M:
	bM = 0
	ee = m.G1
	if ee == 2 {
		goto aQ
	}
	aN = d
	ac = 25336743
	ad = bM
aR:
	em = m.G1
	if em == 2 {
		goto aS
	}
	aO = bM
aT:
	et = m.G1
	if et == 0 {
		goto aU
	}
aV:
	ev = m.G1
	bO = 0
	if base.B2i32(ev == bO)|base.B2i32(aO == bO) != 0 {
		goto aW
	}
	aP = ac
aX:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aO == 1) != 0 {
		goto aY
	}
aZ:
	eA = m.G1
	if eA == 0 {
		goto a0
	}
a1:
	eK = m.G1
	if eK == 1 {
		o = aK
		p = d
		q = c
		r = aL
		s = 2
		goto a
	}
	goto N
aQ:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 12
	ei = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(aM)))
	ek = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	el = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aN = ej
	ac = ek
	ad = el
	goto aR
k:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bR
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = ad
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	goto a1
aS:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	aO = es
	goto aT
aU:
	eu = m.G0
	bN = eu - 16
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = ad
	goto aV
aW:
	m.StepsLeft = b - 1
	ew = Fn9370(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bQ = ac
		bR = 0
		goto k
	}
	aP = ew
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn235(m, aN, aP)
	a = m.M
	b = m.StepsLeft
	bP = 1
	ez = m.G1
	if ez == bP {
		bQ = aP
		bR = bP
		goto k
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if u == 0 {
		v = z
		w = d
		n = c
		x = u
		goto b
	}
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ae = eN
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	goto Q
l:
	switch c {
	case 0:
		bT = 28506244
		goto a2
	default:
	case 2:
		goto a3
	case 6:
		goto a4
	}
	if c&1 != 0 {
		goto a5
	}
	bS = 28507740
a6:
	bT = bS
a2:
	eQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	ae = eQ
	goto f
a4:
	eP = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = eP
	goto f
a3:
	eO = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = eO
	goto f
a5:
	bS = 28506172
	goto a6
R:
	eS = m.G1
	if eS == 2 {
		goto a7
	}
	aS = c
	af = 25313839
	ag = l
a8:
	e0 = m.G1
	if e0 == 2 {
		goto a9
	}
	aT = 0
ba:
	e7 = m.G1
	if e7 == 0 {
		goto bb
	}
bc:
	e9 = m.G1
	bV = 0
	if base.B2i32(e9 == bV)|base.B2i32(aT == bV) != 0 {
		goto bd
	}
	aU = af
be:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aT == 1) != 0 {
		goto bf
	}
bg:
	fe = m.G1
	if fe == 0 {
		goto bh
	}
bi:
	fo = m.G1
	if fo == 1 {
		o = z
		p = d
		q = c
		r = u
		s = 3
		goto a
	}
	goto S
a7:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 12
	eW = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(aR)))
	eY = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aS = eX
	af = eY
	ag = eZ
	goto a8
m:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = bY
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = ag
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 12
	goto bi
a9:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aT = e6
	goto ba
bb:
	e8 = m.G0
	bU = e8 - 16
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = ag
	goto bc
bd:
	m.StepsLeft = b - 1
	fa = Fn9370(m, af, ag)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		bX = af
		bY = 0
		goto m
	}
	aU = fa
	goto be
bf:
	m.StepsLeft = b - 1
	Fn235(m, aS, aU)
	a = m.M
	b = m.StepsLeft
	bW = 1
	fd = m.G1
	if fd == bW {
		bX = aU
		bY = bW
		goto m
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bZ = 0
	fr = m.G1
	if fr == 2 {
		goto bj
	}
	aW = 187
	aX = d
	aY = 188
	ah = d
	b0 = bZ
bk:
	fB = m.G1
	if fB == 2 {
		goto bl
	}
	b1 = bZ
bm:
	fI = m.G1
	if fI == 0 {
		goto bn
	}
	aj = b0
bo:
	fL = m.G1
	b2 = 0
	if base.B2i32(fL == b2)|base.B2i32(b1 == b2) != 0 {
		goto bp
	}
	b3 = ah
bq:
	fO = m.G1
	if fO == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fY = m.G1
	if fY == 1 {
		o = f
		p = d
		q = A
		r = g
		s = 4
		goto a
	}
	e = b4
	goto V
bj:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 20
	fv = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(I)))
	fx = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aW = fw
	aX = fx
	aY = fy
	ah = fz
	b0 = fA
	goto bk
bs:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aW
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aj
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 20
	b4 = 0
	goto n
bl:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	b1 = fH
	goto bm
bn:
	fJ = m.G0
	ai = fJ - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 0
	fK = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ai))) = fK
	aj = ai
	goto bo
bp:
	m.StepsLeft = b - 1
	fM = Fn5254(m, aW, aX, aY, ah, aj)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto bs
	}
	b3 = fM
	goto bq
br:
	m.G0 = aj + 16
	b4 = b3
	goto n
W:
	if e == 0 {
		N = f
		O = d
		C = e
		P = g
		goto e
	}
	if e&3 != 0 {
		N = f
		O = d
		C = e
		P = g
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aZ&31 != 5 {
		N = f
		O = aZ
		C = e
		P = g
		goto e
	}
	K = aZ & 3145728
	goto X
Y:
	b5 = f0
	goto Z
aa:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(i == 5) != 0 {
		goto bt
	}
	ck = K
bu:
	B = ck
	goto ab
bt:
	ak = 0
	f2 = m.G1
	if f2 == 2 {
		goto bv
	}
	k = e
	b6 = ak
	b7 = ak
	a0 = ak
bw:
	gb = m.G1
	if gb == 2 {
		goto bx
	}
	a1 = ak
by:
	gi = m.G1
	if gi == 0 {
		goto bz
	}
	am = b6
	a2 = b7
bA:
	gk = m.G1
	if am != 0 {
		goto bB
	}
	ca = 1
bC:
	a3 = 0
	gl = m.G1
	if base.B2i32(gl == a3)|base.B2i32(a1 == a3) != 0 {
		goto bD
	}
	cb = a3
bE:
	if cb != 0 {
		goto bF
	}
	a4 = a2
bG:
	gp = m.G1
	if gp == 0 {
		goto bH
	}
	an = am
	a5 = a4
	a6 = a0
bI:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(a1 == 1) != 0 {
		goto bJ
	}
	a7 = an
bK:
	gx = m.G1
	if gx == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gI = m.G1
	if gI == 1 {
		o = f
		p = K
		q = e
		r = g
		s = 5
		goto a
	}
	ck = cj
	goto bu
bv:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 16
	f6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(al)))
	f8 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(al)+4))
	k = f7
	b6 = ga
	b7 = f8
	a0 = f9
	goto bw
p:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = ci
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = k
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ch
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 16
	cj = 0
	goto o
bx:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	a1 = gh
	goto by
bz:
	gj = *(*int32)(unsafe.Add(a, uint32(k)))
	b8 = 127
	b9 = int32(uint32(gj)>>22) & b8
	am = base.B2i32(b9 != b8)
	a2 = b9
	goto bA
bB:
	ca = gk
	goto bC
bD:
	cb = ca
	goto bE
bF:
	m.StepsLeft = b - 1
	gm = Fn4566(m, k)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		cf = am
		cg = a2
		ch = a0
		ci = 0
		goto p
	}
	a4 = gm
	goto bG
bH:
	cc = k + 16
	m.StepsLeft = b - 1
	gq = Fn4573(m, a4)
	a = m.M
	b = m.StepsLeft
	gr = *(*int32)(unsafe.Add(a, uint32(k+12)))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if gs&32 != 0 {
		goto bM
	}
	cd = cc
bN:
	an = cd
	a5 = gq
	a6 = gr
	goto bI
bM:
	gt = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = gt
	goto bN
bJ:
	m.StepsLeft = b - 1
	gv = Fn9497(m, an, a6, a5)
	a = m.M
	b = m.StepsLeft
	ce = 1
	gw = m.G1
	if gw == ce {
		cf = an
		cg = a5
		ch = a6
		ci = ce
		goto p
	}
	a7 = gv
	goto bK
bL:
	gy = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = gy&-3145729 | a7
	cj = a7
	goto o
ac:
	if B == 1048576 {
		v = f
		w = B
		n = e
		x = g
		goto b
	}
	if B != 2097152 {
		bd = f
		be = B
		aq = e
		bf = g
		goto g
	}
	gK = *(*int32)(unsafe.Add(a, uint32(e)))
	L = int32(uint32(gK)>>22) & 127
	gL = *(*int32)(unsafe.Add(a, _consts[3]))
	if L == gL {
		v = f
		w = L
		n = e
		x = g
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, _consts[4]))
	if L != gM {
		bd = f
		be = L
		aq = e
		bf = g
		goto g
	}
	cl = L
	goto ad
ae:
	m.G0 = l + 16
	m.StepsLeft = b
	return n
af:
	cm = 0
	gP = m.G1
	if gP == 2 {
		goto bO
	}
	Q = C
	a9 = 5
	cn = cm
bP:
	gX = m.G1
	if gX == 2 {
		goto bQ
	}
	ba = cm
bR:
	g4 = m.G1
	g5 = m.G1
	if g5 != 0 {
		goto bS
	}
	ap = base.B2i32(Q != 10)
bT:
	if ap != 0 {
		goto bU
	}
	co = 1
bV:
	if co != 0 {
		goto bW
	}
bX:
	g9 = m.G1
	if g9 == 0 {
		goto bY
	}
	bb = ap
bZ:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(ba == 1) != 0 {
		goto b0
	}
b1:
	hd = m.G1
	if hd == 0 {
		goto b2
	}
b3:
	hn = m.G1
	if hn == 1 {
		o = N
		p = O
		q = C
		r = P
		s = 6
		goto a
	}
	goto ag
bO:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 12
	gT = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(a8)))
	gV = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	Q = gU
	a9 = gV
	cn = gW
	goto bP
q:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = ct
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = Q
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = cs
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 12
	goto b3
bQ:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	ba = g3
	goto bR
bS:
	ap = cn
	goto bT
bU:
	co = g4
	goto bV
bW:
	g6 = m.G1
	cp = 0
	if base.B2i32(g6 == cp)|base.B2i32(ba == cp) != 0 {
		goto b4
	}
b5:
	g8 = m.G1
	if g8 == 0 {
		goto b6
	}
	goto bX
b4:
	cq = 0
	m.StepsLeft = b - 1
	Fn5071(m, 25280652, cq)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		cs = ap
		ct = cq
		goto q
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	m.StepsLeft = b - 1
	ha = Fn5085(m, Q)
	a = m.M
	b = m.StepsLeft
	bb = ha
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn5084(m, Q, bb, a9)
	a = m.M
	b = m.StepsLeft
	cr = 1
	hc = m.G1
	if hc == cr {
		cs = bb
		ct = cr
		goto q
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cu = 0
	hq = m.G1
	if hq == 2 {
		goto b7
	}
	bh = aq
	ar = 25336743
	as = cu
b8:
	hy = m.G1
	if hy == 2 {
		goto b9
	}
	bi = cu
ca:
	hF = m.G1
	if hF == 0 {
		goto cb
	}
cc:
	hH = m.G1
	cw = 0
	if base.B2i32(hH == cw)|base.B2i32(bi == cw) != 0 {
		goto cd
	}
	bj = ar
ce:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(bi == 1) != 0 {
		goto cf
	}
cg:
	hM = m.G1
	if hM == 0 {
		goto ch
	}
ci:
	hW = m.G1
	if hW == 1 {
		o = bd
		p = be
		q = aq
		r = bf
		s = 7
		goto a
	}
	goto aj
b7:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 12
	hu = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(bg)))
	hw = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	bh = hv
	ar = hw
	as = hx
	goto b8
r:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = cz
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = as
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 12
	goto ci
b9:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	bi = hE
	goto ca
cb:
	hG = m.G0
	cv = hG - 16
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = as
	goto cc
cd:
	m.StepsLeft = b - 1
	hI = Fn9370(m, ar, as)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		cy = ar
		cz = 0
		goto r
	}
	bj = hI
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn235(m, bh, bj)
	a = m.M
	b = m.StepsLeft
	cx = 1
	hL = m.G1
	if hL == cx {
		cy = bj
		cz = cx
		goto r
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn424(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ba, bb, bc, bd, be, t, bf, bg, bh, bi, bj, bk, c, ax, A int32
	var B, ay, C, bl, bm, bn, bo, bp, bq, br, h, bs, bt, az, u, f int32
	var bu, bv, aA, aB, ah, v, P, bw, D, aC, ai, aj, ak, bx, aD, by int32
	var bz, aE, Q, bA, aF, bB, al, bC, g, R, bD, aG, bE, S, bF, bG int32
	var bH, bI, bJ, T, bK, bL, bM, d, aH, aI, bN, bO, bP, bQ, bR, bS int32
	var bT, aJ, bU, bV, aK, aL, U, aM, i, bW, bX, bY, am, aN, aO, E int32
	var aP, aQ, an, aR, aS, bZ, aT, aU, ao, b0, aV, b1, b2, aW, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, V, cf, cg, ch, aX, ci int32
	var cj, ck, F, cl, cm, cn, W, co, G, cp, cq, cr, cs, w, H, ct int32
	var cu, cv, I, cw, J, cx, j, cy, aY, aZ, K, L, X, ap, aq, cz int32
	var ar, cA, cB, cC, cD, cE, x, cF, cG, cH, cI, cJ, cK, r, Y, as int32
	var Z, a0, a1, cL, cM, cN, cO, cP, cQ, cR, a2, cS, cT, a3, aa, e int32
	var cU, a4, cV, a5, at, au, a6, cW, a7, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, y, c9, da, db, dc, dd, a8, ab, ac, N, de int32
	var df, dg, av, dh, O, ad, ae, af, ag, di, dj, dk, k, l, n, o int32
	var p, q, dl, dm, dn, do, dp, dq, z, dr, ds, dt int32
	var du, aw, dv, a9 float64
	_, _ = cy, cX
	s = 0
	ba = m.G1
	if ba == 2 {
		goto i
	}
	c = l0
	ax = s
	A = s
	B = s
	ay = s
	C = s
j:
	bl = m.G1
	if bl == 2 {
		goto k
	}
	h = s
l:
	bs = m.G1
	if bs == 0 {
		goto m
	}
	u = ax
	f = ay
n:
	bu = m.G1
	if bu == 0 {
		goto o
	}
	ah = u
	v = A
	P = B
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	aj = ah
	ak = C
r:
	bx = m.G1
	aD = 0
	if base.B2i32(bx == aD)|base.B2i32(h == aD) != 0 {
		goto s
	}
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
	aE = aj
	Q = ak
v:
	bA = m.G1
	if bA == 0 {
		goto w
	}
	g = aE
	R = P
x:
	bD = m.G1
	if R != 0 {
		goto y
	}
	aG = 1
z:
	if aG != 0 {
		goto A
	}
B:
	cj = m.G1
	if cj == 0 {
		goto C
	}
	F = R
D:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	W = v
F:
	co = m.G1
	if co != 0 {
		goto G
	}
	G = f + 16
H:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	cr = m.G1
	if cr == 0 {
		goto K
	}
	w = W
	H = F
L:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	I = g
N:
	cw = m.G1
	if cw != 0 {
		goto O
	}
	J = base.B2i32(w&1 == 0)
P:
	cx = m.G1
	if cx == 0 {
		goto Q
	}
	X = I
	ap = w
	aq = H
R:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	dd = m.G1
	if dd != 0 {
		goto U
	}
	a8 = f + 16
V:
	ab = X
	ac = ap
	N = a8
e:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 6) != 0 {
		goto W
	}
	av = c
X:
	dh = m.G1
	if dh == 0 {
		goto Y
	}
	O = av
	ad = ab
	ae = ac
	af = N
	ag = J
b:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 7) != 0 {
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
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 24
	be = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bf
	ax = bk
	A = bg
	B = bh
	ay = bi
	C = bj
	goto j
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = q
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 24
	m.StepsLeft = b
	return 0
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	h = br
	goto l
m:
	bt = m.G0
	az = bt - 48
	m.G0 = az
	u = base.B2i32(c == 0)
	f = az
	goto n
o:
	if u != 0 {
		O = c
		ad = u
		ae = A
		af = B
		ag = C
		goto b
	}
	if c&3 != 0 {
		O = c
		ad = u
		ae = A
		af = B
		ag = C
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv&31 != 12 {
		O = c
		ad = u
		ae = A
		af = B
		ag = C
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = aA & -2
	ah = aB
	v = aA
	P = aB
	goto p
q:
	D = ah
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(D == 25600644)
	if D == 25600644 {
		aE = D
		Q = aC
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if ai != 0 {
		D = ai
		goto ac
	}
	aj = ai
	ak = aC
	goto r
s:
	m.StepsLeft = b - 1
	Fn5081(m, P, 25600644)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		k = c
		l = aj
		n = v
		o = P
		p = ak
		q = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aF = c + 20
	if v&1 == 0 {
		goto ad
	}
	al = aF
ae:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	g = al
	R = base.B2i32(bC&128 == 0)
	goto x
ad:
	bB = *(*int32)(unsafe.Add(a, uint32(aF)))
	al = bB
	goto ae
y:
	aG = bD
	goto z
A:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 1) != 0 {
		goto af
	}
ag:
	goto B
af:
	S = 0
	bF = m.G1
	if bF == 2 {
		goto ah
	}
	d = g
	aH = S
	aI = S
	aw = float64(0)
ai:
	bN = m.G1
	if bN == 2 {
		goto aj
	}
	aJ = S
ak:
	bU = m.G1
	if bU == 0 {
		goto al
	}
	U = aH
	aM = S
	i = aI
am:
	bW = m.G1
	if bW == 0 {
		goto an
	}
	ao = U
ao:
	b0 = m.G1
	aV = 0
	if base.B2i32(b0 == aV)|base.B2i32(aJ == aV) != 0 {
		goto ap
	}
	a9 = aw
aq:
	b2 = m.G1
	if b2 == 0 {
		goto ar
	}
f:
	b8 = m.G1
	if b8 == 0 {
		goto as
	}
g:
	aX = 1
	ci = m.G1
	if ci == aX {
		k = c
		l = g
		n = v
		o = R
		p = Q
		q = aX
		goto a
	}
	goto ag
ah:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	bL = *(*int32)(unsafe.Add(a, uint32(T)+8))
	du = *(*float64)(unsafe.Add(a, uint32(T)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d = bK
	aH = bM
	aI = bL
	aw = du
	goto ai
at:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(V)+12)) = aw
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	goto g
aj:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aJ = bT
	goto ak
al:
	bV = m.G0
	aK = bV - 16
	m.G0 = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aL
	aM = aL & 4
	i = aK
	goto am
an:
	if aM != 0 {
		goto f
	}
	if U&2 != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U | 2
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aN = 63
	aO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	E = am&aN - aO + int32(uint32(am)>>12)&31*3600 + int32(uint32(am)>>6)&aN*60
	aP = 86400
	if 86399 < uint32(E) {
		goto av
	}
	aQ = E
aw:
	if E < 0 {
		goto ax
	}
	an = aQ
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = an
	aR = an
	aS = aO
az:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = aR + aS
	if aT < 0 {
		goto aA
	}
	aU = base.B2i32(86399 < uint32(aT))
aB:
	ao = bZ + aU
	goto ao
au:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aR = bY
	aS = bX
	goto az
av:
	aQ = E - aP
	goto aw
ax:
	an = E + aP
	goto ay
aA:
	aU = -1
	goto aB
ap:
	m.StepsLeft = b - 1
	dv = Fn486(m, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto at
	}
	a9 = dv
	goto aq
ar:
	aW = 4
	m.StepsLeft = b - 1
	Fn484(m, ao, a9, i+12, i+8, i+aW)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 | aW
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b5&131071 | b6<<22 | b7<<17
	goto f
as:
	m.G0 = i + 16
	goto g
C:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = ck
	goto D
E:
	m.StepsLeft = b - 1
	cm = Fn479(m, g)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		k = c
		l = g
		n = v
		o = F
		p = Q
		q = 2
		goto a
	}
	W = cm
	goto F
G:
	G = Q
	goto H
I:
	m.StepsLeft = b - 1
	Fn480(m, F, W, G)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		k = c
		l = g
		n = W
		o = F
		p = G
		q = 3
		goto a
	}
	goto J
K:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = cs
	H = 25294772
	goto L
M:
	m.StepsLeft = b - 1
	cu = Fn481(m, g)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		k = c
		l = g
		n = w
		o = H
		p = G
		q = 4
		goto a
	}
	I = cu
	goto N
O:
	J = G
	goto P
Q:
	if J != 0 {
		ab = I
		ac = w
		N = H
		goto e
	}
	j = w >> 1
	if j < 2405160 {
		ab = I
		ac = j
		N = H
		goto e
	}
	if uint32(j) < 2419614 {
		goto aC
	}
	if uint32(j) < 2424875 {
		goto aD
	}
	if uint32(j) < 2447535 {
		goto aE
	}
	cy = base.B2i32(uint32(j) < 2458605)
	if uint32(j) < 2458605 {
		goto aF
	}
	aY = 82
aG:
	if uint32(j) < 2458605 {
		goto aH
	}
	aZ = -2018
aI:
	K = aY
	L = aZ
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L + I>>1
	X = f + 16
	ap = K
	aq = L
	goto R
aC:
	K = 77
	L = -1867
	goto c
aD:
	K = 84
	L = -1911
	goto c
aE:
	K = 83
	L = -1925
	goto c
aF:
	aY = 72
	goto aG
aH:
	aZ = -1988
	goto aI
S:
	ar = 0
	cA = m.G1
	if cA == 2 {
		goto aJ
	}
	r = X
	Y = 18
	as = 25294786
	Z = f
	a0 = ar
	a1 = ar
aK:
	cL = m.G1
	if cL == 2 {
		goto aL
	}
	a2 = ar
aM:
	cS = m.G1
	if cS == 0 {
		goto aN
	}
	aa = a0
	e = a1
aO:
	cU = m.G1
	if cU == 0 {
		goto aP
	}
	au = Y
	a6 = aa
aQ:
	cW = m.G1
	a7 = 0
	if base.B2i32(cW == a7)|base.B2i32(a2 == a7) != 0 {
		goto aR
	}
aS:
	cZ = m.G1
	if cZ == 0 {
		goto aT
	}
d:
	c2 = m.G1
	if c2 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dc = m.G1
	if dc == 1 {
		k = c
		l = X
		n = ap
		o = aq
		p = J
		q = 5
		goto a
	}
	goto T
aJ:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 24
	cE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(x)+20))
	r = cF
	Y = cG
	as = cH
	Z = cI
	a0 = cK
	a1 = cJ
	goto aK
aV:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = a6
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 24
	goto h
aL:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	a2 = cR
	goto aM
aN:
	cT = m.G0
	a3 = cT - 32
	m.G0 = a3
	aa = base.B2i32(r == 0)
	e = a3
	goto aO
aP:
	if aa == 0 {
		goto aW
	}
	a4 = aa
aX:
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	cV = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(cV)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 4431
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a5
	if r != 0 {
		goto aY
	}
	at = a5
aZ:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at
	au = e + 4
	a6 = a4
	goto aQ
aW:
	if Y <= 0 {
		goto d
	}
	a4 = -1
	goto aX
aY:
	at = Y - 1
	goto aZ
aR:
	m.StepsLeft = b - 1
	cX = Fn9365(m, au, as, Z)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aV
	}
	goto aS
aT:
	if r == 0 {
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(c1)
	goto d
aU:
	m.G0 = e + 32
	goto h
U:
	a8 = aq
	goto V
W:
	m.StepsLeft = b - 1
	df = Fn496(m, N, c)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		k = c
		l = ab
		n = ac
		o = N
		p = J
		q = 6
		goto a
	}
	av = df
	goto X
Y:
	m.G0 = f + 48
	m.StepsLeft = b
	return av
Z:
	m.StepsLeft = b - 1
	Fn5082(m, O, 25261287)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		k = O
		l = ad
		n = ae
		o = af
		p = ag
		q = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn613(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, b0, b1, b2, b3, b4, s, b5, b6, b7, b8, b9, ca, cb, d, aU int32
	var aV, z, A, aq, B, cc, cd, ce, cf, cg, ch, ci, g, cj, aW, aX int32
	var ar, c, ck, aY, aZ, cl, cm, cn, co, cp, cq, cr, a0, cs, ct, cu int32
	var cv, cw, cx, cy, a1, cz, cA, W, cB, a2, cC, cD, as, cE, cF, cG int32
	var cH, cI, cJ, a3, cK, cL, cM, cN, cO, a4, cP, e, cQ, C, cR, cS int32
	var a5, a6, at, D, y, cT, H, a7, au, av, aw, cU, a8, cV, cW, ax int32
	var I, cX, a9, cY, ba, ay, h, X, cZ, az, c0, c1, c2, c3, c4, J int32
	var c5, c6, c7, c8, K, f, bb, bc, c9, da, db, dc, dd, de, df, Y int32
	var dg, dh, bd, di, Z, E, dj, be, bf, dk, dl, aa, dm, dn, L, do int32
	var dp, bg, dq, ab, dr, bh, bi, bj, ds, dt, bk, bl, du, aA, dv, dw int32
	var aB, aC, aD, dx, dy, dz, dA, dB, dC, N, dD, dE, dF, dG, dH, bm int32
	var aE, ac, dI, bn, O, bo, bp, aF, dJ, ad, ae, dK, dL, dM, dN, dO int32
	var P, t, u, dP, aG, dQ, dR, dS, dT, dU, af, dV, dW, dX, dY, ag int32
	var aH, bq, br, dZ, d0, d1, d2, d3, d4, d5, bs, d6, d7, d8, aI, aJ int32
	var d9, bt, ea, eb, bu, ec, ed, ee, ef, eg, eh, ei, ah, ej, ek, el int32
	var bv, em, Q, en, aK, eo, ep, eq, er, es, ai, et, eu, ev, ew, aj int32
	var aL, bw, bx, ex, ey, ez, eA, eB, eC, eD, by, eE, eF, eG, aM, aN int32
	var eH, bz, eI, eJ, bA, eK, eL, eM, eN, eO, eP, eQ, ak, eR, eS, eT int32
	var bB, eU, F, eV, eW, eX, bC, eY, al, eZ, e0, e1, e2, e3, e4, bD int32
	var e5, e6, am, an, e7, e8, e9, fa, fb, fc, fd, bE, fe, ff, fg, bF int32
	var fh, fi, fj, fk, fl, fm, fn, bG, fo, fp, fq, fr, fs, aO, bH, bI int32
	var bJ, bK, bL, ft, G, R, S, T, U, fu, fv, fw, bM, bN, bO, bP int32
	var bQ, fx, bR, fy, fz, fA, fB, fC, fD, fE, bS, fF, fG, fH, fI, fJ int32
	var fK, fL, bT, fM, fN, aP, fO, bU, bV, fP, fQ, fR, fS, fT, fU, fV int32
	var bW, fW, fX, fY, fZ, f0, f1, f2, i, j, k, l, n, o, p, f3 int32
	var f4, f5, f6, f7, f8, v, f9, ga, gb int32
	var gc, r, gd, aQ, ge, gf, ao, gg, aR, aS, aT, w, gh, gi, ap, bX int64
	var bY, V, bZ, q int64
	x = 0
	b0 = m.G1
	if b0 == 2 {
		goto i
	}
	d = l0
	aU = x
	aV = x
	z = x
	A = x
	r = 0
	aq = x
	B = x
j:
	cc = m.G1
	if cc == 2 {
		goto k
	}
	g = x
l:
	cj = m.G1
	if cj == 0 {
		goto m
	}
	ar = aU
	c = aV
n:
	ck = m.G1
	aY = 0
	if base.B2i32(ck == aY)|base.B2i32(g == aY) != 0 {
		goto o
	}
	e = aq
p:
	cQ = m.G1
	if cQ != 0 {
		goto q
	}
	C = base.B2i32(d == 0)
r:
	cR = m.G1
	if cR == 0 {
		goto s
	}
	at = C
	D = z
	y = A
t:
	cT = m.G1
	if cT == 0 {
		goto u
	}
	av = at
	aw = B
v:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	ax = av
	I = aw
z:
	cX = m.G1
	if cX == 0 {
		goto A
	}
	h = d
	X = ax
B:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	dH = m.G1
	if dH == 0 {
		goto E
	}
	aE = X
	ac = D
	aT = r
F:
	dI = m.G1
	if ac != 0 {
		goto G
	}
	bn = 1
H:
	if bn != 0 {
		goto I
	}
	bI = aE
	bJ = ac
	bK = y
	bY = aT
	bL = I
J:
	ft = m.G1
	if ft == 0 {
		goto K
	}
	G = h
	R = bI
	S = bJ
	T = bK
	V = bY
	U = bL
c:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(g == 8) != 0 {
		goto L
	}
M:
	fw = m.G1
	if fw == 0 {
		goto N
	}
	bM = G
	bN = R
	bO = S
	bP = T
	bZ = V
	bQ = U
O:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(g == 9) != 0 {
		goto P
	}
Q:
	f2 = m.G1
	if f2 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 36
	b4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	gc = *(*int64)(unsafe.Add(a, uint32(s)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(s)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = b5
	aU = cb
	aV = b6
	z = b7
	A = b8
	r = gc
	aq = b9
	B = ca
	goto j
a:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = p
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = o
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 36
	m.StepsLeft = b
	return 0
k:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	g = ci
	goto l
m:
	aW = m.G0
	aX = aW - 32
	m.G0 = aX
	ar = aW
	c = aX
	goto n
o:
	aZ = 0
	cl = m.G1
	if cl == 2 {
		goto S
	}
	a0 = aZ
T:
	cs = m.G1
	if cs == 2 {
		goto U
	}
	a1 = aZ
V:
	cz = m.G1
	if cz == 0 {
		goto W
	}
	W = a0
X:
	cB = m.G1
	a2 = 0
	if base.B2i32(cB == a2)|base.B2i32(a1 == a2) != 0 {
		goto Y
	}
	as = W
Z:
	cE = m.G1
	if cE == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cP = m.G1
	if cP == 1 {
		i = d
		j = ar
		k = z
		l = A
		q = r
		n = aq
		o = B
		p = 0
		goto a
	}
	e = a4
	goto p
S:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	a0 = cr
	goto T
ab:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + a3
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = W
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + a3
	a4 = 0
	goto f
U:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	a1 = cy
	goto V
W:
	cA = *(*int32)(unsafe.Add(a, _consts[7]))
	W = cA
	goto X
Y:
	m.StepsLeft = b - 1
	cC = Fn5607(m, W, 8, 40)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ab
	}
	as = cC
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(as+12))) = 2
	a4 = as
	goto f
q:
	C = ar
	goto r
s:
	if C != 0 {
		G = d
		R = C
		S = z
		T = A
		V = r
		U = B
		goto c
	}
	if d&3 != 0 {
		G = d
		R = C
		S = z
		T = A
		V = r
		U = B
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if cS&31 != 12 {
		G = d
		R = C
		S = z
		T = A
		V = r
		U = B
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = a5 & -2
	at = a6
	D = a6
	y = a5
	goto t
u:
	H = at
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = base.B2i32(H == 25612340)
	if H == 25612340 {
		ax = H
		I = a7
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if au != 0 {
		H = au
		goto ac
	}
	av = au
	aw = a7
	goto v
w:
	m.StepsLeft = b - 1
	Fn5081(m, D, 25612340)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cV = m.G1
	if cV == a8 {
		i = d
		j = av
		k = D
		l = y
		q = r
		n = e
		o = aw
		p = a8
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a9 = d + 20
	if y&1 != 0 {
		goto ad
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cY
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if ay == 0 {
		bM = ay
		bN = ax
		bO = D
		bP = y
		bZ = r
		bQ = I
		goto O
	}
	h = ay
	X = c + 16
	goto B
ad:
	ba = a9
	goto ae
C:
	az = 0
	c0 = m.G1
	if c0 == 2 {
		goto af
	}
	K = X
	f = h
	bb = az
	bc = az
	aQ = 0
ag:
	c9 = m.G1
	if c9 == 2 {
		goto ah
	}
	Y = az
ai:
	dg = m.G1
	if dg == 0 {
		goto aj
	}
	Z = bb
	E = bc
ak:
	dj = m.G1
	be = 0
	if base.B2i32(dj == be)|base.B2i32(Y == be) != 0 {
		goto al
	}
	ao = aQ
am:
	dl = m.G1
	if dl != 0 {
		goto an
	}
	aa = base.B2i32(ao < 0)
ao:
	dm = m.G1
	if dm == 0 {
		goto ap
	}
	L = aa
aq:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(Y == 1) != 0 {
		goto ar
	}
	ab = E
as:
	dr = m.G1
	bh = 0
	if base.B2i32(dr == bh)&base.B2i32(bh <= ab) != 0 {
		bk = L
		bl = ab
		goto at
	}
	bi = L
	bj = ab
au:
	ds = m.G1
	if ds == 0 {
		goto av
	}
	bk = bi
	bl = bj
at:
	du = m.G1
	if du == 0 {
		goto aw
	}
ax:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(Y == 2) != 0 {
		goto ay
	}
b:
	dG = m.G1
	if dG == 1 {
		i = h
		j = X
		k = D
		l = y
		q = r
		n = e
		o = I
		p = 2
		goto a
	}
	goto D
af:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 24
	c4 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(J)))
	c6 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gd = *(*int64)(unsafe.Add(a, uint32(J)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = c5
	f = c8
	bb = c6
	bc = c7
	aQ = gd
	goto ag
d:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = aD
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(N))) = K
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aC
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = aR
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 24
	goto b
ah:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	Y = df
	goto ai
aj:
	if f != 0 {
		bd = f + 44
		base.MemoryFill(m, bd, int32(0), int32(1024))
		di = *(*int32)(unsafe.Add(a, uint32(f)+4))
		Z = di
		E = bd
		goto ak
	}
	m.StepsLeft = b - 1
	dh = Fn5307(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dh))) = 28
	ge = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(K))) = ge
	goto b
al:
	bf = 0
	m.StepsLeft = b - 1
	gf = Fn12443(m, Z, 0, bf)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		aB = Z
		aC = E
		aR = aQ
		aD = bf
		goto d
	}
	ao = gf
	goto am
an:
	aa = Z
	goto ao
ap:
	if aa != 0 {
		bi = aa
		bj = E
		goto au
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = dn
	goto aq
ar:
	m.StepsLeft = b - 1
	dp = Fn12446(m, L, E, 1024)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dq = m.G1
	if dq == bg {
		aB = L
		aC = E
		aR = ao
		aD = bg
		goto d
	}
	ab = dp
	goto as
av:
	gg = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(K))) = gg
	dt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dt | 2
	goto b
aw:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aA
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn248(m, K, f)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		aB = bk
		aC = bl
		aR = ao
		aD = 2
		goto d
	}
	goto b
E:
	aS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aS
	bm = base.I32_wrap_i64(aS)
	aE = bm
	ac = base.B2i32(bm == 0)
	aT = aS
	goto F
G:
	bn = dI
	goto H
I:
	O = aE
	bo = ac
	bp = y
	w = aT
	aF = I
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = m.G1
	if dJ == 0 {
		goto aA
	}
	ad = bo
	ae = bp
aB:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 3) != 0 {
		goto aC
	}
aD:
	dM = m.G1
	if dM == 0 {
		goto aE
	}
	P = ad
	t = ae
	u = aF
aF:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 4) != 0 {
		goto aG
	}
	Q = O
aH:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(g == 5) != 0 {
		goto aI
	}
	F = P
aJ:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(g == 6) != 0 {
		goto aK
	}
	bC = Q
aL:
	eY = m.G1
	if eY != 0 {
		goto aM
	}
	al = c + 16
aN:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(g == 7) != 0 {
		goto aO
	}
aP:
	fs = m.G1
	if fs == 0 {
		goto aQ
	}
	bH = al
	bX = w
aR:
	bI = bH
	bJ = F
	bK = t
	bY = bX
	bL = u
	goto J
aA:
	gh = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gh
	ad = c + 16
	ae = c + 8
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn243(m, ad, h, ae)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		i = h
		j = O
		k = ad
		l = ae
		q = w
		n = e
		o = aF
		p = 3
		goto a
	}
	goto aD
aE:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = dO
	t = dN
	u = base.I32_wrap_i64(int64(uint64(w) >> 32))
	goto aF
aG:
	aG = 0
	dQ = m.G1
	if dQ == 2 {
		goto aS
	}
	ag = O
	aH = u
	bq = aG
	br = aG
aT:
	dZ = m.G1
	if dZ == 2 {
		goto aU
	}
	bs = aG
aV:
	d6 = m.G1
	if d6 == 0 {
		goto aW
	}
	aI = bq
	aJ = br
aX:
	d9 = m.G1
	bt = 0
	if base.B2i32(d9 == bt)|base.B2i32(bs == bt) != 0 {
		goto aY
	}
	bu = ag
aZ:
	ec = m.G1
	if ec == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	em = m.G1
	if em == 1 {
		i = h
		j = O
		k = P
		l = t
		q = w
		n = e
		o = u
		p = 4
		goto a
	}
	Q = bv
	goto aH
aS:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(af)))
	dW = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = dV
	aH = dW
	bq = dY
	br = dX
	goto aT
a1:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aI
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	bv = 0
	goto g
aU:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bs = d5
	goto aV
aW:
	d7 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	d8 = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	aI = d7
	aJ = d8
	goto aX
aY:
	m.StepsLeft = b - 1
	ea = Fn9478(m, aI, ag, aH, aJ)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto a1
	}
	bu = ea
	goto aZ
a0:
	bv = bu
	goto g
aI:
	aK = 0
	eo = m.G1
	if eo == 2 {
		goto a2
	}
	aj = P
	aL = t
	bw = aK
	bx = aK
a3:
	ex = m.G1
	if ex == 2 {
		goto a4
	}
	by = aK
a5:
	eE = m.G1
	if eE == 0 {
		goto a6
	}
	aM = bw
	aN = bx
a7:
	eH = m.G1
	bz = 0
	if base.B2i32(eH == bz)|base.B2i32(by == bz) != 0 {
		goto a8
	}
	bA = aj
a9:
	eK = m.G1
	if eK == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eU = m.G1
	if eU == 1 {
		i = h
		j = Q
		k = P
		l = t
		q = w
		n = e
		o = u
		p = 5
		goto a
	}
	F = bB
	goto aJ
a2:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 16
	es = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(ai)))
	eu = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = et
	aL = eu
	bw = ew
	bx = ev
	goto a3
bb:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aM
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 16
	bB = 0
	goto h
a4:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	by = eD
	goto a5
a6:
	eF = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	eG = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	aM = eF
	aN = eG
	goto a7
a8:
	m.StepsLeft = b - 1
	eI = Fn9478(m, aM, aj, aL, aN)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bb
	}
	bA = eI
	goto a9
ba:
	bB = bA
	goto h
aK:
	m.StepsLeft = b - 1
	eW = Fn5995(m, e, F, Q)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		i = h
		j = Q
		k = F
		l = t
		q = w
		n = e
		o = u
		p = 6
		goto a
	}
	bC = eW
	goto aL
aM:
	al = bC
	goto aN
aO:
	e0 = m.G1
	if e0 == 2 {
		goto bc
	}
	am = al
	an = h
bd:
	e7 = m.G1
	if e7 == 2 {
		goto be
	}
	bE = 0
bf:
	fe = m.G1
	if fe|an == 0 {
		goto bg
	}
	fg = m.G1
	bF = 0
	if base.B2i32(fg == bF)|base.B2i32(bE == bF) != 0 {
		goto bh
	}
e:
	fr = m.G1
	if fr == 1 {
		i = h
		j = al
		k = F
		l = t
		q = w
		n = e
		o = u
		p = 7
		goto a
	}
	goto aP
bc:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	am = e5
	an = e6
	goto bd
bi:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = am
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = an
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 8
	goto e
be:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	bE = fd
	goto bf
bg:
	m.StepsLeft = b - 1
	ff = Fn5307(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ff))) = 28
	gi = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(am))) = gi
	goto e
bh:
	m.StepsLeft = b - 1
	Fn248(m, am, an)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bi
	}
	goto e
aQ:
	ap = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aO = base.I32_wrap_i64(ap)
	if aO != 0 {
		O = aO
		bo = F
		bp = t
		w = ap
		aF = u
		goto az
	}
	bH = aO
	bX = ap
	goto aR
K:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
L:
	m.StepsLeft = b - 1
	Fn5082(m, G, 25237821)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		i = G
		j = R
		k = S
		l = T
		q = V
		n = e
		o = U
		p = 8
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bR = 0
	fy = m.G1
	if fy == 2 {
		goto bj
	}
	bS = bR
bk:
	fF = m.G1
	if fF == 2 {
		goto bl
	}
	bT = bR
bm:
	fM = m.G1
	if fM == 0 {
		goto bn
	}
	aP = bS
bo:
	fO = m.G1
	bU = 0
	if base.B2i32(fO == bU)|base.B2i32(bT == bU) != 0 {
		goto bp
	}
bq:
	fQ = m.G1
	if fQ == 0 {
		goto br
	}
bs:
	f1 = m.G1
	if f1 == 1 {
		i = bM
		j = bN
		k = bO
		l = bP
		q = bZ
		n = e
		o = bQ
		p = 9
		goto a
	}
	goto Q
bj:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	bS = fE
	goto bk
bt:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = bV
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	bW = 4
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + bW
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = aP
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + bW
	goto bs
bl:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	bT = fL
	goto bm
bn:
	fN = *(*int32)(unsafe.Add(a, _consts[10]))
	aP = fN
	goto bo
bp:
	bV = 0
	m.StepsLeft = b - 1
	Fn5041(m, aP, 25269749, bV)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		goto bt
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn619(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b2, b3, b4, b5, b6, t, b7, b8, b9, ca, cb, cc, cd, f, aU int32
	var aV, F, G, H, h, ce, cf, cg, ch, ci, cj, ck, g, cl, cm, aW int32
	var B, c, cn, co, aX, aY, at, A, u, cp, I, aZ, au, av, aw, cq int32
	var a0, cr, cs, a1, X, ct, a2, cu, a3, Y, a4, d, ax, cv, a5, cw int32
	var cx, cy, cz, cA, cB, cC, a6, cD, cE, cF, cG, cH, cI, cJ, a7, cK int32
	var cL, Z, cM, a8, cN, cO, ay, cP, cQ, cR, cS, cT, cU, a9, cV, cW int32
	var cX, cY, cZ, ba, bb, c0, i, c1, aa, c2, az, c3, c4, c5, c6, c7 int32
	var J, c8, c9, da, db, K, e, bc, bd, dc, dd, de, df, dg, dh, di int32
	var ab, dj, dk, be, dl, ac, C, dm, bf, bg, dn, do, ad, dp, dq, L int32
	var dr, ds, bh, dt, ae, du, bi, bj, bk, dv, dw, bl, bm, dx, aA, dy int32
	var dz, aB, aC, aD, dA, dB, dC, dD, dE, dF, N, dG, dH, dI, dJ, dK int32
	var bn, aE, af, dL, bo, O, bp, bq, aF, dM, ag, ah, dN, dO, dP, dQ int32
	var dR, P, v, w, dS, aG, dT, dU, dV, dW, dX, ai, dY, dZ, d0, d1 int32
	var aj, aH, br, bs, d2, d3, d4, d5, d6, d7, d8, bt, d9, ea, eb, aI int32
	var aJ, ec, bu, ed, ee, bv, ef, eg, eh, ei, ej, ek, el, ak, em, en int32
	var eo, bw, ep, Q, eq, aK, er, es, et, eu, ev, al, ew, ex, ey, ez int32
	var am, aL, bx, by, eA, eB, eC, eD, eE, eF, eG, bz, eH, eI, eJ, aM int32
	var aN, eK, bA, eL, eM, bB, eN, eO, eP, eQ, eR, eS, eT, an, eU, eV int32
	var eW, bC, eX, D, eY, eZ, e0, bD, e1, ao, e2, e3, e4, e5, e6, e7 int32
	var bE, e8, e9, ap, aq, fa, fb, fc, fd, fe, ff, fg, bF, fh, fi, fj int32
	var bG, fk, fl, fm, fn, fo, fp, fq, bH, fr, fs, ft, fu, fv, aO, bI int32
	var bJ, bK, bL, bM, fw, E, R, S, T, U, V, fx, fy, fz, bN, bO int32
	var bP, bQ, bR, bS, fA, bT, fB, fC, fD, fE, fF, fG, fH, bU, fI, fJ int32
	var fK, fL, fM, fN, fO, bV, fP, fQ, aP, fR, bW, bX, fS, fT, fU, fV int32
	var fW, fX, fY, bY, fZ, f0, f1, f2, f3, f4, f5, j, k, l, n, o int32
	var p, q, f6, f7, f8, f9, ga, gb, x, gc, gd, ge int32
	var gf, s, gg, aQ, gh, gi, ar, gj, aR, aS, aT, y, gk, gl, as, bZ int64
	var b0, W, b1, r int64
	z = 0
	b2 = m.G1
	if b2 == 2 {
		goto i
	}
	f = l0
	aU = z
	aV = z
	F = z
	G = z
	s = 0
	H = z
	h = z
j:
	ce = m.G1
	if ce == 2 {
		goto k
	}
	g = z
l:
	cl = m.G1
	if cl == 0 {
		goto m
	}
	B = aU
	c = aV
n:
	cn = m.G1
	if cn == 0 {
		goto o
	}
	at = B
	A = F
	u = G
p:
	cp = m.G1
	if cp == 0 {
		goto q
	}
	av = at
	aw = H
r:
	cq = m.G1
	a0 = 0
	if base.B2i32(cq == a0)|base.B2i32(g == a0) != 0 {
		goto s
	}
t:
	cs = m.G1
	if cs == 0 {
		goto u
	}
	a1 = av
	X = aw
v:
	ct = m.G1
	if ct == 0 {
		goto w
	}
	d = f
	ax = a1
x:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	i = X
z:
	c1 = m.G1
	if c1 != 0 {
		goto A
	}
	aa = c + 16
B:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	dK = m.G1
	if dK == 0 {
		goto E
	}
	aE = aa
	af = A
	aT = s
F:
	dL = m.G1
	if af != 0 {
		goto G
	}
	bo = 1
H:
	if bo != 0 {
		goto I
	}
	bJ = aE
	bK = af
	bL = u
	b0 = aT
	bM = h
J:
	fw = m.G1
	if fw == 0 {
		goto K
	}
	E = d
	R = bJ
	S = bK
	T = bL
	W = b0
	U = i
	V = bM
c:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(g == 8) != 0 {
		goto L
	}
M:
	fz = m.G1
	if fz == 0 {
		goto N
	}
	bN = E
	bO = R
	bP = S
	bQ = T
	b1 = W
	bR = U
	bS = V
O:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(g == 9) != 0 {
		goto P
	}
Q:
	f5 = m.G1
	if f5 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 36
	b6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+16))
	gf = *(*int64)(unsafe.Add(a, uint32(t)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = b7
	aU = cd
	aV = b8
	F = b9
	G = ca
	s = gf
	H = cb
	h = cc
	goto j
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = q
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = p
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 36
	m.StepsLeft = b
	return 0
k:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	g = ck
	goto l
m:
	cm = m.G0
	aW = cm - 32
	m.G0 = aW
	B = base.B2i32(f == 0)
	c = aW
	goto n
o:
	if B != 0 {
		E = f
		R = B
		S = F
		T = G
		W = s
		U = H
		V = h
		goto c
	}
	if f&3 != 0 {
		E = f
		R = B
		S = F
		T = G
		W = s
		U = H
		V = h
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if co&31 != 12 {
		E = f
		R = B
		S = F
		T = G
		W = s
		U = H
		V = h
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = aX & -2
	at = aY
	A = aY
	u = aX
	goto p
q:
	I = at
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = base.B2i32(I == 25612340)
	if I == 25612340 {
		a1 = I
		X = aZ
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if au != 0 {
		I = au
		goto S
	}
	av = au
	aw = aZ
	goto r
s:
	m.StepsLeft = b - 1
	Fn5081(m, A, 25612340)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		j = f
		k = av
		l = A
		n = u
		r = s
		o = aw
		p = h
		q = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a2 = f + 20
	if u&1 != 0 {
		goto T
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cu
U:
	Y = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a4 = base.B2i32(Y == 0)
	if Y == 0 {
		bN = Y
		bO = a4
		bP = A
		bQ = u
		b1 = s
		bR = X
		bS = h
		goto O
	}
	d = Y
	ax = a4
	goto x
T:
	a3 = a2
	goto U
y:
	a5 = 0
	cw = m.G1
	if cw == 2 {
		goto V
	}
	a6 = a5
W:
	cD = m.G1
	if cD == 2 {
		goto X
	}
	a7 = a5
Y:
	cK = m.G1
	if cK == 0 {
		goto Z
	}
	Z = a6
aa:
	cM = m.G1
	a8 = 0
	if base.B2i32(cM == a8)|base.B2i32(a7 == a8) != 0 {
		goto ab
	}
	ay = Z
ac:
	cP = m.G1
	if cP == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bb = 1
	c0 = m.G1
	if c0 == bb {
		j = d
		k = ax
		l = A
		n = u
		r = s
		o = X
		p = h
		q = bb
		goto a
	}
	i = ba
	goto z
V:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a6 = cC
	goto W
ae:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a9 = 4
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + a9
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = Z
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + a9
	ba = 0
	goto f
X:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	a7 = cJ
	goto Y
Z:
	cL = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = cL
	goto aa
ab:
	m.StepsLeft = b - 1
	cN = Fn5607(m, Z, 8, 40)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto ae
	}
	ay = cN
	goto ac
ad:
	*(*int64)(unsafe.Add(a, uint32(ay+12))) = 2
	ba = ay
	goto f
A:
	aa = ax
	goto B
C:
	az = 0
	c3 = m.G1
	if c3 == 2 {
		goto af
	}
	K = aa
	e = d
	bc = az
	bd = az
	aQ = 0
ag:
	dc = m.G1
	if dc == 2 {
		goto ah
	}
	ab = az
ai:
	dj = m.G1
	if dj == 0 {
		goto aj
	}
	ac = bc
	C = bd
ak:
	dm = m.G1
	bf = 0
	if base.B2i32(dm == bf)|base.B2i32(ab == bf) != 0 {
		goto al
	}
	ar = aQ
am:
	do = m.G1
	if do != 0 {
		goto an
	}
	ad = base.B2i32(ar < 0)
ao:
	dp = m.G1
	if dp == 0 {
		goto ap
	}
	L = ad
aq:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(ab == 1) != 0 {
		goto ar
	}
	ae = C
as:
	du = m.G1
	bi = 0
	if base.B2i32(du == bi)&base.B2i32(bi <= ae) != 0 {
		bl = L
		bm = ae
		goto at
	}
	bj = L
	bk = ae
au:
	dv = m.G1
	if dv == 0 {
		goto av
	}
	bl = bj
	bm = bk
at:
	dx = m.G1
	if dx == 0 {
		goto aw
	}
ax:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(ab == 2) != 0 {
		goto ay
	}
b:
	dJ = m.G1
	if dJ == 1 {
		j = d
		k = aa
		l = A
		n = u
		r = s
		o = i
		p = h
		q = 2
		goto a
	}
	goto D
af:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 24
	c7 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(J)))
	c9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	da = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gg = *(*int64)(unsafe.Add(a, uint32(J)+16))
	db = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = c8
	e = db
	bc = c9
	bd = da
	aQ = gg
	goto ag
d:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = aD
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(N))) = K
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aC
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = aR
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 24
	goto b
ah:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	ab = di
	goto ai
aj:
	if e != 0 {
		be = e + 44
		base.MemoryFill(m, be, int32(0), int32(1024))
		dl = *(*int32)(unsafe.Add(a, uint32(e)+4))
		ac = dl
		C = be
		goto ak
	}
	m.StepsLeft = b - 1
	dk = Fn5307(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dk))) = 28
	gh = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(K))) = gh
	goto b
al:
	bg = 0
	m.StepsLeft = b - 1
	gi = Fn12443(m, ac, 0, bg)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		aB = ac
		aC = C
		aR = aQ
		aD = bg
		goto d
	}
	ar = gi
	goto am
an:
	ad = ac
	goto ao
ap:
	if ad != 0 {
		bj = ad
		bk = C
		goto au
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = dq
	goto aq
ar:
	m.StepsLeft = b - 1
	ds = Fn12446(m, L, C, 1024)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dt = m.G1
	if dt == bh {
		aB = L
		aC = C
		aR = ar
		aD = bh
		goto d
	}
	ae = ds
	goto as
av:
	gj = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(K))) = gj
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dw | 2
	goto b
aw:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn248(m, K, e)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		aB = bl
		aC = bm
		aR = ar
		aD = 2
		goto d
	}
	goto b
E:
	aS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aS
	bn = base.I32_wrap_i64(aS)
	aE = bn
	af = base.B2i32(bn == 0)
	aT = aS
	goto F
G:
	bo = dL
	goto H
I:
	O = aE
	bp = af
	bq = u
	y = aT
	aF = h
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = m.G1
	if dM == 0 {
		goto aA
	}
	ag = bp
	ah = bq
aB:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 3) != 0 {
		goto aC
	}
aD:
	dP = m.G1
	if dP == 0 {
		goto aE
	}
	P = ag
	v = ah
	w = aF
aF:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 4) != 0 {
		goto aG
	}
	Q = O
aH:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(g == 5) != 0 {
		goto aI
	}
	D = P
aJ:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(g == 6) != 0 {
		goto aK
	}
	bD = Q
aL:
	e1 = m.G1
	if e1 != 0 {
		goto aM
	}
	ao = c + 16
aN:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(g == 7) != 0 {
		goto aO
	}
aP:
	fv = m.G1
	if fv == 0 {
		goto aQ
	}
	bI = ao
	bZ = y
aR:
	bJ = bI
	bK = D
	bL = v
	b0 = bZ
	bM = w
	goto J
aA:
	gk = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gk
	ag = c + 16
	ah = c + 8
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn243(m, ag, d, ah)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		j = d
		k = O
		l = ag
		n = ah
		r = y
		o = i
		p = aF
		q = 3
		goto a
	}
	goto aD
aE:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = dR
	v = dQ
	w = base.I32_wrap_i64(int64(uint64(y) >> 32))
	goto aF
aG:
	aG = 0
	dT = m.G1
	if dT == 2 {
		goto aS
	}
	aj = O
	aH = w
	br = aG
	bs = aG
aT:
	d2 = m.G1
	if d2 == 2 {
		goto aU
	}
	bt = aG
aV:
	d9 = m.G1
	if d9 == 0 {
		goto aW
	}
	aI = br
	aJ = bs
aX:
	ec = m.G1
	bu = 0
	if base.B2i32(ec == bu)|base.B2i32(bt == bu) != 0 {
		goto aY
	}
	bv = aj
aZ:
	ef = m.G1
	if ef == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ep = m.G1
	if ep == 1 {
		j = d
		k = O
		l = P
		n = v
		r = y
		o = i
		p = w
		q = 4
		goto a
	}
	Q = bw
	goto aH
aS:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 16
	dX = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = dY
	aH = dZ
	br = d1
	bs = d0
	goto aT
a1:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aI
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	bw = 0
	goto g
aU:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bt = d8
	goto aV
aW:
	ea = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	eb = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	aI = ea
	aJ = eb
	goto aX
aY:
	m.StepsLeft = b - 1
	ed = Fn9478(m, aI, aj, aH, aJ)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto a1
	}
	bv = ed
	goto aZ
a0:
	bw = bv
	goto g
aI:
	aK = 0
	er = m.G1
	if er == 2 {
		goto a2
	}
	am = P
	aL = v
	bx = aK
	by = aK
a3:
	eA = m.G1
	if eA == 2 {
		goto a4
	}
	bz = aK
a5:
	eH = m.G1
	if eH == 0 {
		goto a6
	}
	aM = bx
	aN = by
a7:
	eK = m.G1
	bA = 0
	if base.B2i32(eK == bA)|base.B2i32(bz == bA) != 0 {
		goto a8
	}
	bB = am
a9:
	eN = m.G1
	if eN == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eX = m.G1
	if eX == 1 {
		j = d
		k = Q
		l = P
		n = v
		r = y
		o = i
		p = w
		q = 5
		goto a
	}
	D = bC
	goto aJ
a2:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 16
	ev = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(al)))
	ex = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(al)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = ew
	aL = ex
	bx = ez
	by = ey
	goto a3
bb:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aM
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 16
	bC = 0
	goto h
a4:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bz = eG
	goto a5
a6:
	eI = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	eJ = Fn4584(m)
	a = m.M
	b = m.StepsLeft
	aM = eI
	aN = eJ
	goto a7
a8:
	m.StepsLeft = b - 1
	eL = Fn9478(m, aM, am, aL, aN)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto bb
	}
	bB = eL
	goto a9
ba:
	bC = bB
	goto h
aK:
	m.StepsLeft = b - 1
	eZ = Fn5995(m, i, Q, D)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		j = d
		k = Q
		l = D
		n = v
		r = y
		o = i
		p = w
		q = 6
		goto a
	}
	bD = eZ
	goto aL
aM:
	ao = bD
	goto aN
aO:
	e3 = m.G1
	if e3 == 2 {
		goto bc
	}
	ap = ao
	aq = d
bd:
	fa = m.G1
	if fa == 2 {
		goto be
	}
	bF = 0
bf:
	fh = m.G1
	if fh|aq == 0 {
		goto bg
	}
	fj = m.G1
	bG = 0
	if base.B2i32(fj == bG)|base.B2i32(bF == bG) != 0 {
		goto bh
	}
e:
	fu = m.G1
	if fu == 1 {
		j = d
		k = ao
		l = D
		n = v
		r = y
		o = i
		p = w
		q = 7
		goto a
	}
	goto aP
bc:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 8
	e7 = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bE)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ap = e8
	aq = e9
	goto bd
bi:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ap
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aq
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 8
	goto e
be:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bF = fg
	goto bf
bg:
	m.StepsLeft = b - 1
	fi = Fn5307(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fi))) = 28
	gl = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(ap))) = gl
	goto e
bh:
	m.StepsLeft = b - 1
	Fn248(m, ap, aq)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bi
	}
	goto e
aQ:
	as = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = as
	aO = base.I32_wrap_i64(as)
	if aO != 0 {
		O = aO
		bp = D
		bq = v
		y = as
		aF = w
		goto az
	}
	bI = aO
	bZ = as
	goto aR
K:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
L:
	m.StepsLeft = b - 1
	Fn5082(m, E, 25237821)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		j = E
		k = R
		l = S
		n = T
		r = W
		o = U
		p = V
		q = 8
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bT = 0
	fB = m.G1
	if fB == 2 {
		goto bj
	}
	bU = bT
bk:
	fI = m.G1
	if fI == 2 {
		goto bl
	}
	bV = bT
bm:
	fP = m.G1
	if fP == 0 {
		goto bn
	}
	aP = bU
bo:
	fR = m.G1
	bW = 0
	if base.B2i32(fR == bW)|base.B2i32(bV == bW) != 0 {
		goto bp
	}
bq:
	fT = m.G1
	if fT == 0 {
		goto br
	}
bs:
	f4 = m.G1
	if f4 == 1 {
		j = bN
		k = bO
		l = bP
		n = bQ
		r = b1
		o = bR
		p = bS
		q = 9
		goto a
	}
	goto Q
bj:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	bU = fH
	goto bk
bt:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = bX
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	bY = 4
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + bY
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = aP
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + bY
	goto bs
bl:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	bV = fO
	goto bm
bn:
	fQ = *(*int32)(unsafe.Add(a, _consts[10]))
	aP = fQ
	goto bo
bp:
	bX = 0
	m.StepsLeft = b - 1
	Fn5041(m, aP, 25269749, bX)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto bt
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, y, z, A, B, C, e, D, E, F, G, f, n, c, t, H int32
	var I, J, K, L, N, O, g, P, h, Q, R, u, S, T, v, d int32
	var U, i, V, W, j, X, w, Y, Z, k, aa, ab, ac, x, ad, o int32
	var p, q, r, ae, af, ag, ah, ai, aj, l, ak, al, am int32
	s = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	f = l0
	n = l1
	c = l2
	t = s
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	g = s
e:
	P = m.G1
	if P != 0 {
		goto f
	}
	h = base.B2i32(c&1 == 0)
g:
	Q = m.G1
	if h|Q != 0 {
		goto h
	}
	d = c >> 1
i:
	U = m.G1
	if U != 0 {
		goto j
	}
	i = base.B2i32(0 <= d)
k:
	V = m.G1
	if V == 0 {
		goto l
	}
	j = f
m:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	Z = m.G1
	if Z == 0 {
		goto p
	}
	k = j
q:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	x = k
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = D
	n = G
	c = E
	t = F
	goto c
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = r
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 16
	m.StepsLeft = b
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	g = O
	goto e
f:
	h = t
	goto g
h:
	R = m.G1
	u = 0
	if base.B2i32(R == u)|base.B2i32(g == u) != 0 {
		goto u
	}
	v = c
v:
	d = v
	goto i
u:
	m.StepsLeft = b - 1
	S = Fn7412(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		o = f
		p = c
		q = h
		r = 0
		goto a
	}
	v = S
	goto v
j:
	i = h
	goto k
l:
	if i != 0 {
		k = f
		goto q
	}
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	j = W
	goto m
n:
	m.StepsLeft = b - 1
	Fn5041(m, j, 25233688, 0)
	a = m.M
	b = m.StepsLeft
	w = 1
	Y = m.G1
	if Y == w {
		o = j
		p = d
		q = i
		r = w
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	ab = Fn641(m, k, n, d)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		o = k
		p = d
		q = i
		r = 2
		goto a
	}
	x = ab
	goto s
t:
	m.StepsLeft = b
	return x
}
func Fn810(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aC, aD, aE, aF, aG, f, aH, aI, aJ, aK, aL, aM, aN, aO, g int32
	var n, U, V, W, X, Y, L, aP, aQ, aR, aS, aT, aU, aV, N, aW int32
	var aX, Z, aa, ab, ac, t, O, d, A, s, aY, ad, h, aZ, ae, a0 int32
	var af, a1, a2, ag, a3, B, ah, a4, a5, C, P, D, a6, ai, E, a7 int32
	var a8, F, a9, ba, aj, u, v, w, bb, ak, al, am, G, H, I, i int32
	var Q, bc, an, c, ao, e, bd, be, x, bf, bg, J, ap, j, aq, o int32
	var bh, bi, K, bj, bk, y, z, p, q, r, ar, as, R, bl, S, bm int32
	var at, bn, au, bo, bp, av, T, bq, aw, ax, ay, az, aA, aB, br, bs int32
	var bt, bu, bv, bw, k, bx, by, bz int32
	l = 0
	aC = m.G1
	if aC == 2 {
		goto i
	}
	g = l0
	n = l1
	U = l
	V = l
	W = l
	X = l
	Y = l
	L = l
j:
	aP = m.G1
	if aP == 2 {
		goto k
	}
	N = l
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	t = U
	O = V
	d = W
	A = X
	s = Y
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	C = t
	P = O
	D = d
p:
	a6 = m.G1
	ai = 0
	if base.B2i32(a6 == ai)|base.B2i32(N == ai) != 0 {
		goto q
	}
	F = C
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
	aj = F
t:
	u = aj
	v = P
	w = D
c:
	bb = m.G1
	if bb == 0 {
		goto u
	}
	G = u
	H = v
	I = w
	i = A
	Q = L
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	ar = G
	as = H
	R = i
x:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(N == 1) != 0 {
		goto y
	}
	au = g
z:
	bo = m.G1
	if au|bo == 0 {
		T = I
		goto g
	}
b:
	bp = m.G1
	if bp != 0 {
		goto A
	}
	av = 1
B:
	T = av
g:
	bq = m.G1
	if bq == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 32
	aG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aH
	n = aO
	U = aI
	V = aJ
	W = aK
	X = aL
	Y = aM
	L = aN
	goto j
h:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aB
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aA
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 32
	m.StepsLeft = b
	return 0
k:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	N = aV
	goto l
m:
	aX = m.G0
	Z = aX - 16
	m.G0 = Z
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ac = ab - 10
	t = ab
	O = ac
	d = aa
	A = base.B2i32(22 < uint32(ac))
	s = Z
	goto n
o:
	if A == 0 {
		goto D
	}
E:
	h = base.B2i32(t == 226)
	if h == 0 {
		goto F
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	a1 = base.B2i32(af != 128)
	if af != 128 {
		u = a1
		v = h
		w = d
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if a2 == 168 {
		B = h
		goto e
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	a3 = base.B2i32(ag != 169)
	if ag != 169 {
		u = a3
		v = h
		w = d
		goto c
	}
	B = h
e:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+15)) = uint8(ah)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+68)))
	a5 = a4 + 48
	*(*uint8)(unsafe.Add(a, uint32(s)+14)) = uint8(a5)
	C = s + 14
	P = B
	D = ah
	goto p
D:
	ad = int32(1) << (uint(O) % 32) & 4194313
	if ad != 0 {
		B = ad
		goto e
	}
	goto E
F:
	aZ = base.B2i32(t != 194)
	if t != 194 {
		u = aZ
		v = h
		w = d
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	a0 = base.B2i32(ae == 133)
	if ae == 133 {
		B = h
		goto e
	}
	u = a0
	v = h
	w = d
	goto c
q:
	E = 0
	m.StepsLeft = b - 1
	a7 = Fn800(m, g, C, E, E, E)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		aw = C
		ax = P
		ay = D
		az = A
		aA = L
		aB = E
		goto h
	}
	F = a7
	goto r
s:
	ba = base.B2i32(F == 0)
	if F == 0 {
		T = D
		goto g
	}
	aj = ba
	goto t
u:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	G = al
	H = base.B2i32(al == am)
	I = ak
	i = 25348829
	Q = am
	goto v
w:
	if H != 0 {
		p = G
		q = H
		r = i
		goto a
	}
	an = G
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = an - 1
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if ao < -64 {
		an = c
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	e = ao & 255
	switch e - 10 {
	case 0, 3:
		J = e
		goto f
	case 1, 2:
		p = c
		q = e
		r = i
		goto a
	default:
	}
	if e != 226 {
		goto H
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if be != 128 {
		p = c
		q = e
		r = i
		goto a
	}
	x = c + 2
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bf == 168 {
		J = x
		goto f
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bg != 169 {
		p = c
		q = x
		r = i
		goto a
	}
	J = x
f:
	if c == Q {
		y = c
		z = J
		goto d
	}
	ap = c
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = ap - 1
	aq = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if aq < -64 {
		ap = j
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = j
	o = aq & 255
	switch o - 10 {
	case 0, 3:
		y = j
		z = o
		goto d
	case 1, 2:
		goto b
	default:
	}
	if o != 226 {
		goto J
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if bi != 128 {
		goto b
	}
	K = j + 2
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bj == 168 {
		y = K
		z = o
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bk != 169 {
		goto b
	}
	y = K
	z = o
d:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = 2
	p = y
	q = z
	r = 25348899
a:
	ar = p
	as = q
	R = r
	goto x
H:
	if e != 194 {
		p = c
		q = e
		r = i
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if bd == 133 {
		J = e
		goto f
	}
	p = c
	q = e
	r = i
	goto a
J:
	if o != 194 {
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if bh == 133 {
		y = j
		z = o
		goto d
	}
	goto b
y:
	S = 0
	m.StepsLeft = b - 1
	bm = Fn800(m, g, R, S, S, S)
	a = m.M
	b = m.StepsLeft
	at = 1
	bn = m.G1
	if bn == at {
		aw = ar
		ax = as
		ay = I
		az = R
		aA = Q
		aB = at
		goto h
	}
	au = bm
	goto z
A:
	av = I
	goto B
C:
	m.G0 = s + 16
	m.StepsLeft = b
	return T
}
func Fn1136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, au, av, aw, ax, ay, h, az, aA, aB, aC, aD, aE, aF, g, e int32
	var f, P, r, D, Q, aG, aH, aI, aJ, aK, aL, aM, l, aN, aO, R int32
	var E, n, aP, aQ, s, aR, aS, t, aT, S, T, aU, aV, b, aW, U int32
	var aX, V, aY, W, X, aZ, Y, a0, Z, aa, i, F, o, ab, a1, a2 int32
	var ac, u, p, a3, a4, a5, q, a6, ad, a7, a8, a9, ba, bb, G, bc int32
	var bd, be, v, H, ae, bf, bg, bh, bi, bj, bk, bl, af, bm, bn, I int32
	var bo, ag, bp, bq, ah, br, bs, bt, bu, bv, bw, bx, J, by, bz, bA int32
	var ai, aj, bB, K, bC, bD, w, bE, ak, bF, bG, al, am, an, bH, bI int32
	var L, bJ, bK, bL, x, bM, ao, bN, bO, c, bP, ap, bQ, bR, aq, N int32
	var ar, bS, O, bT, y, z, A, B, C, bU, bV, bW, bX, bY, bZ, j int32
	var b0, b1, b2 int32
	var as, b3, b4, at, b5, b6, b7 int64
	k = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	g = l0
	e = l1
	f = l2
	P = k
	r = k
	D = k
	Q = k
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	l = k
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	E = P
	n = Q
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	s = E
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	t = s
m:
	aT = m.G1
	S = 0
	if base.B2i32(aT == S)|base.B2i32(l == S) != 0 {
		goto n
	}
	b = r
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	W = t
	X = b
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
	Z = W
	aa = X
s:
	i = e
	F = Z
	o = aa
	ab = D
t:
	a1 = m.G1
	if a1 == 0 {
		goto u
	}
	u = F
	p = ab
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	q = u
x:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	K = p
z:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	w = K
B:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
	al = q
D:
	am = al
	an = w
E:
	bH = m.G1
	if bH == 0 {
		goto F
	}
	L = am
G:
	bJ = m.G1
	if bJ == 0 {
		goto H
	}
	x = L
I:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(l == 3) != 0 {
		goto J
	}
	c = x
K:
	bP = m.G1
	if bP == 0 {
		goto L
	}
	aq = f
M:
	N = aq
	ar = c
N:
	bS = m.G1
	if bS == 0 {
		goto O
	}
P:
	O = i
b:
	bT = m.G1
	if bT == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 28
	ay = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = az
	e = aF
	f = aA
	P = aB
	r = aC
	D = aD
	Q = aE
	goto e
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = C
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = n
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 28
	m.StepsLeft = d
	return 0
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	l = aM
	goto g
h:
	aO = m.G0
	R = aO - 16
	m.G0 = R
	E = base.B2i32(f == 0)
	n = R
	goto i
j:
	if E != 0 {
		O = e
		goto b
	}
	if e != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(e)))
		s = base.B2i32(aQ&32512 == 256)
		goto k
	}
	O = f
	goto b
l:
	if s != 0 {
		W = s
		X = r
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+204))
	t = aS
	goto m
n:
	T = 1
	m.StepsLeft = d - 1
	aU = Fn7371(m, t, T, 36, 4)
	a = m.M
	d = m.StepsLeft
	aV = m.G1
	if aV == T {
		y = e
		z = t
		A = r
		B = D
		C = 0
		goto a
	}
	b = aU
	goto o
p:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = as
	*(*int64)(unsafe.Add(a, uint32(b+12))) = as
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 256
	b3 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	U = *(*int32)(unsafe.Add(a, uint32(g)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = U + 1
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = aX << 15
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V | aY&32767
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	i = b
	F = e
	o = b
	ab = V
	goto t
r:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	Z = a0
	aa = Y
	goto s
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	ac = int32(uint32(a2)>>8) & 127
	u = ac
	p = base.B2i32(uint32(ac-14) < 4)
	goto v
w:
	if p == 0 {
		goto R
	}
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+256))
	q = a5
	goto x
R:
	a4 = base.B2i32(u != 46)
	if u != 46 {
		am = a4
		an = p
		goto E
	}
	goto S
y:
	ad = 0
	a7 = m.G1
	if a7 == 2 {
		goto T
	}
	v = 25292466
	H = 21
	ae = ad
U:
	bf = m.G1
	if bf == 2 {
		goto V
	}
	af = ad
W:
	bm = m.G1
	if bm == 0 {
		goto X
	}
	I = ae
Y:
	bo = m.G1
	ag = 0
	if base.B2i32(bo == ag)|base.B2i32(af == ag) != 0 {
		goto Z
	}
	ah = v
aa:
	br = m.G1
	if br == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = 1
	bB = m.G1
	if bB == aj {
		y = i
		z = q
		A = o
		B = p
		C = aj
		goto a
	}
	K = ai
	goto z
T:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	be = *(*int32)(unsafe.Add(a, uint32(G)+8))
	v = bc
	H = bd
	ae = be
	goto U
ac:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(J))) = v
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	ai = 0
	goto c
V:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	af = bl
	goto W
X:
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	I = bn
	goto Y
Z:
	m.StepsLeft = d - 1
	bp = Fn9509(m, I, v, H, 2)
	a = m.M
	d = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto ac
	}
	ah = bp
	goto aa
ab:
	ai = ah
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	bD = *(*int32)(unsafe.Add(a, _consts[12]))
	w = bD
	goto B
C:
	ak = 1
	m.StepsLeft = d - 1
	bF = Fn10839(m, q, w, ak, n)
	a = m.M
	d = m.StepsLeft
	bG = m.G1
	if bG == ak {
		y = i
		z = q
		A = o
		B = w
		C = 2
		goto a
	}
	al = bF
	goto D
F:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	L = base.B2i32(bI&32512 != 256)
	goto G
H:
	if L != 0 {
		bL = *(*int32)(unsafe.Add(a, uint32(g)+204))
		x = bL
		goto I
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+28))
	N = f
	ar = bK
	goto N
J:
	ao = 1
	m.StepsLeft = d - 1
	bN = Fn7371(m, x, ao, 36, 4)
	a = m.M
	d = m.StepsLeft
	bO = m.G1
	if bO == ao {
		y = i
		z = x
		A = o
		B = an
		C = 3
		goto a
	}
	c = bN
	goto K
L:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = at
	*(*int64)(unsafe.Add(a, uint32(c+12))) = at
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 256
	b5 = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ap = *(*int32)(unsafe.Add(a, uint32(g)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = ap + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ&32767 | bR<<15
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c
	aq = c
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = N
	b7 = *(*int64)(unsafe.Add(a, uint32(N)+12))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = b7
	goto P
Q:
	m.G0 = n + 16
	m.StepsLeft = d
	return O
}
func Fn1270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ah, ai, aj, ak, al, t, am, an, ao, ap, h, u, j, v, aq int32
	var ar, as, at, au, av, aw, k, ax, ay, w, az, P, x, aA, aB, aC int32
	var aD, aE, y, aF, aG, aH, aI, z, G, H, Q, aJ, aK, aL, aM, aN int32
	var aO, aP, R, aQ, aR, aS, I, J, aT, S, aU, aV, T, aW, aX, aY int32
	var aZ, a0, a1, a2, A, a3, a4, a5, U, a6, r, a7, a8, B, a9, ba int32
	var V, bb, d, bc, W, bd, be, X, K, bf, bg, bh, L, bi, s, e int32
	var f, Y, bj, bk, C, bl, bm, bn, bo, bp, bq, br, N, bs, i, bt int32
	var bu, D, bv, Z, bw, bx, c, by, aa, ab, bz, bA, bB, E, bC, bD int32
	var bE, g, bF, ac, ad, bG, bH, l, n, o, p, q, bI, bJ, bK, bL int32
	var bM, bN, F, bO, bP, bQ int32
	var ae, bR, bS, bT, bU, af, bV, bW, ag, bX, bY int64
	O = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	h = l0
	u = l1
	j = l2
	v = O
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	k = O
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	w = u
h:
	az = m.G1
	P = 0
	if base.B2i32(az == P)|base.B2i32(k == P) != 0 {
		goto i
	}
	r = v
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	B = w
l:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	d = B
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	K = j
p:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(k == 2) != 0 {
		goto q
	}
	L = h
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	s = L
	e = d
	f = K
	Y = r
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	C = Y
v:
	bl = m.G1
	if bl == 0 {
		goto w
	}
x:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(k == 3) != 0 {
		goto y
	}
	N = s
z:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	i = N
B:
	bt = m.G1
	if bt == 0 {
		goto C
	}
	D = C
D:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
	c = D
F:
	by = m.G1
	if by == 0 {
		goto G
	}
	E = e
H:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(k == 5) != 0 {
		goto I
	}
	g = E
J:
	bF = m.G1
	if bF == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	an = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = am
	u = ap
	j = an
	v = ao
	goto d
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = q
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = p
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	m.StepsLeft = b
	return 0
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	k = aw
	goto f
g:
	if u != 0 {
		s = h
		e = u
		f = j
		Y = v
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+156))
	w = ay
	goto h
i:
	x = 0
	aA = m.G1
	if aA == 2 {
		goto L
	}
	z = x
	G = x
	H = w
	Q = x
M:
	aJ = m.G1
	if aJ == 2 {
		goto N
	}
	R = x
O:
	aQ = m.G1
	if aQ == 0 {
		goto P
	}
	I = H
	J = Q
Q:
	aT = m.G1
	S = 0
	if base.B2i32(aT == S)|base.B2i32(R == S) != 0 {
		goto R
	}
	T = z
S:
	aW = m.G1
	if aW == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a6 = m.G1
	if a6 == 1 {
		l = h
		n = w
		o = j
		p = v
		q = 0
		goto a
	}
	r = U
	goto j
L:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = aF
	G = aG
	H = aH
	Q = aI
	goto M
U:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = J
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	U = 0
	goto b
N:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = aP
	goto O
P:
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aS = Fn4562(m, H)
	a = m.M
	b = m.StepsLeft
	I = aS
	J = aR
	goto Q
R:
	m.StepsLeft = b - 1
	aU = Fn9509(m, J, z, G, I)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto U
	}
	T = aU
	goto S
T:
	U = T
	goto b
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+204))
	B = a8
	goto l
m:
	m.StepsLeft = b - 1
	ba = Fn7371(m, B, 101, 28, 4)
	a = m.M
	b = m.StepsLeft
	V = 1
	bb = m.G1
	if bb == V {
		l = h
		n = B
		o = j
		p = r
		q = V
		goto a
	}
	d = ba
	goto n
o:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = ae
	*(*int64)(unsafe.Add(a, uint32(d+12))) = ae
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 25856
	bR = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bS
	W = *(*int32)(unsafe.Add(a, uint32(h)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = W + 1
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	X = bd&32767 | be<<15
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	K = X
	goto p
q:
	m.StepsLeft = b - 1
	bg = Fn7756(m, h, r)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		l = h
		n = d
		o = K
		p = r
		q = 2
		goto a
	}
	L = bg
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	m.StepsLeft = b
	return d
u:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	C = int32(uint32(bk)>>8)&127 - 63
	goto v
w:
	switch C {
	case 0:
	case 1:
		goto V
	default:
		i = s
		goto B
	}
	goto x
V:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bm&-32513 | 26112
	bT = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bU
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bn&32767 | bo<<15
	m.StepsLeft = b
	return e
y:
	m.StepsLeft = b - 1
	bq = Fn1306(m, s, e, f)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		l = s
		n = e
		o = f
		p = C
		q = 3
		goto a
	}
	N = bq
	goto z
A:
	m.StepsLeft = b
	return N
C:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+204))
	D = bu
	goto D
E:
	Z = 4
	m.StepsLeft = b - 1
	bw = Fn7371(m, D, 43, 36, Z)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		l = i
		n = e
		o = f
		p = D
		q = Z
		goto a
	}
	c = bw
	goto F
G:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = af
	*(*int64)(unsafe.Add(a, uint32(c+12))) = af
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	bV = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bW
	aa = *(*int32)(unsafe.Add(a, uint32(i)+208))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = aa + ab
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aa
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bA&32767 | bz<<15
	bB = *(*int32)(unsafe.Add(a, uint32(i)+204))
	E = bB
	goto H
I:
	m.StepsLeft = b - 1
	bD = Fn7371(m, E, 102, 36, 4)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		l = i
		n = E
		o = f
		p = c
		q = 5
		goto a
	}
	g = bD
	goto J
K:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = ag
	*(*int64)(unsafe.Add(a, uint32(g+12))) = ag
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 26112
	bX = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = bY
	ac = *(*int32)(unsafe.Add(a, uint32(i)+208))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = ac + ad
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ac
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bG&32767 | bH<<15
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ad
	m.StepsLeft = b
	return g
}
func Fn1950(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, eI, eJ, eK, eL, eM, Q, eN, eO, eP, eQ, eR, eS, c, b3, b4 int32
	var b5, b6, b7, eT, eU, eV, eW, eX, eY, eZ, Y, b8, b9, Z, bf, aa int32
	var e0, ca, aB, s, e1, ab, e2, e3, bg, cb, e4, e5, cc, cd, e6, aC int32
	var bh, bi, bj, e7, ce, R, ac, aD, ad, cf, e8, e9, ae, fa, fb, cg int32
	var fc, fd, af, fe, aE, aF, ch, ci, cj, ff, fg, ck, l, G, t, aG int32
	var fh, fi, bk, cl, cm, cn, fj, bl, fk, bm, co, cp, fl, fm, bn, cq int32
	var cr, cs, fn, fo, ct, S, H, T, bo, cu, cv, I, cw, cx, cy, cz int32
	var cA, fp, aH, ag, j, fq, ah, fr, ai, fs, aj, ak, ft, cB, fu, aI int32
	var fv, fw, fx, fy, cC, fz, aJ, fA, fB, fC, fD, cD, fE, aK, fF, fG int32
	var fH, fI, cE, fJ, aL, fK, fL, fM, fN, cF, cG, cH, cI, J, cJ, cK int32
	var cL, cM, fO, fP, fQ, fR, fS, cN, d, e, f, fT, cO, fU, cP, fV int32
	var cQ, fW, cR, fX, cS, fY, cT, fZ, cU, f0, cV, f1, cW, f2, cX, f3 int32
	var cY, f4, cZ, f5, c0, f6, c1, f7, c2, f8, c3, f9, c4, ga, c5, gb int32
	var c6, gc, bp, bq, aM, br, o, c7, gd, x, u, ge, p, c8, gf, gg int32
	var c9, gh, gi, da, gj, gk, db, gl, gm, dc, gn, gp, dd, gq, gr, de int32
	var df, gs, gt, dg, dh, bs, aN, y, z, gu, gv, bt, gw, di, gx, bu int32
	var gy, gz, bv, gA, gB, bw, gC, gD, bx, gE, gF, by, gG, gH, A, bz int32
	var dj, dk, bA, dl, dm, al, am, dn, do, aO, gI, B, an, gJ, gK, bB int32
	var dp, dq, gL, gM, dr, gN, bC, ds, dt, aP, aQ, aR, gO, du, gP, gQ int32
	var bD, aS, ao, aT, ap, gR, dv, gS, dw, bE, bF, bG, bH, aq, gT, dx int32
	var gU, gV, U, gW, aU, aV, dy, dz, dA, dB, gX, gY, dC, n, K, v int32
	var aW, gZ, g0, bI, dD, dE, dF, g1, bJ, g2, bK, dG, dH, g3, g4, bL int32
	var dI, dJ, dK, g5, g6, dL, V, L, W, bM, dM, dN, N, dO, dP, dQ int32
	var dR, dS, g7, aX, ar, k, g8, as, g9, at, ha, au, av, hb, dT, hc int32
	var aY, hd, he, hf, hg, dU, hh, aZ, hi, hj, hk, hl, dV, hm, a0, hn int32
	var ho, hp, hq, dW, hr, a1, hs, ht, hu, hv, dX, dY, dZ, d0, O, d1 int32
	var d2, d3, d4, hw, hx, hy, hz, hA, d5, g, h, i, hB, d6, hC, d7 int32
	var hD, d8, hE, d9, hF, ea, hG, eb, hH, ec, hI, ed, hJ, ee, hK, ef int32
	var hL, eg, hM, eh, hN, ei, hO, ej, hP, ek, hQ, el, hR, em, hS, en int32
	var hT, eo, hU, bN, bO, a2, bP, q, ep, hV, C, w, hW, r, eq, hX int32
	var hY, er, hZ, h0, es, h1, h2, et, h3, h4, eu, h5, h6, ev, h7, h8 int32
	var ew, ex, h9, ia, ey, ez, bQ, a3, D, E, ib, ic, bR, id, eA, ie int32
	var bS, ig, ih, bT, ii, ij, bU, ik, il, bV, im, in, bW, io, ip, F int32
	var bX, eB, eC, eD, bY, eE, bZ, b0, b1, b2, iq, eF, eG, eH, aw, ax int32
	var ay, az, aA, ir, a4, a5, a6, a7, a8, is, it, iu, a9, ba, bb, bc int32
	var bd, be, iv, iw, ix, iy, iz, iA, X, iB, iC, iD int32
	P = 0
	eI = m.G1
	if eI == 2 {
		goto p
	}
	c = l0
	b3 = P
	b4 = P
	b5 = P
	b6 = P
	b7 = P
q:
	eT = m.G1
	if eT == 2 {
		goto r
	}
	Y = P
s:
	b8 = b3
	b9 = b4
	Z = b5
	bf = b6
	aa = b7
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = m.G1
	if e0 == 0 {
		goto u
	}
	aB = b8
	s = b9
v:
	e1 = m.G1
	if e1 == 0 {
		goto w
	}
	aC = aB
	bh = Z
	bi = bf
	bj = aa
x:
	e7 = m.G1
	if e7 == 0 {
		goto y
	}
	ce = aC
z:
	R = ce
	ac = s
	aD = bh
	ad = bi
	cf = bj
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = m.G1
	if e8 == 0 {
		goto B
	}
	ae = cf
C:
	fa = m.G1
	if fa|ae == 0 {
		goto D
	}
	fb = m.G1
	cg = 0
	if base.B2i32(fb == cg)|base.B2i32(Y == cg) != 0 {
		goto E
	}
	af = ad
F:
	fe = m.G1
	if fe == 0 {
		goto G
	}
	dl = R
	dm = ac
	al = aD
	am = ae
H:
	dn = dl
	do = dm
	aO = af
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = m.G1
	if gI == 0 {
		goto J
	}
	aP = dn
	aQ = do
	aR = aO
K:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(Y == 1) != 0 {
		goto L
	}
M:
	gQ = m.G1
	if gQ == 0 {
		dn = aP
		do = aQ
		aO = aR
		goto I
	}
	bD = aP
	aS = aQ
	ao = al
	aT = aR
	ap = am
g:
	gR = m.G1
	if gR == 0 {
		goto N
	}
	dw = bD
O:
	bE = dw
	bF = aS
	bG = ao
	bH = aT
	aq = ap
P:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(Y == 2) != 0 {
		goto Q
	}
	U = bH
R:
	gW = m.G1
	if gW == 0 {
		goto S
	}
	eE = bE
	bZ = bF
	b0 = bG
	b1 = U
	b2 = aq
T:
	iq = m.G1
	if iq == 0 {
		goto U
	}
	eH = eE
V:
	aw = eH
	ax = bZ
	ay = b0
	az = b1
	aA = b2
c:
	ir = m.G1
	if ir == 0 {
		goto W
	}
	a4 = aw
	a5 = ax
	a6 = ay
	a7 = az
	a8 = aA
h:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(Y == 3) != 0 {
		goto X
	}
i:
	iu = m.G1
	if iu == 0 {
		b8 = a4
		b9 = a5
		Z = a6
		bf = a7
		aa = a8
		goto t
	}
	m.StepsLeft = b
	return
p:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 24
	eM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(Q)))
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	eR = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = eN
	b3 = eS
	b4 = eO
	b5 = eP
	b6 = eR
	b7 = eQ
	goto q
d:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = be
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(X))) = c
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bd
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 24
	m.StepsLeft = b
	return
r:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	Y = eZ
	goto s
u:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = base.B2i32(ca == 2)
	s = ca
	goto v
w:
	if aB != 0 {
		eE = aB
		bZ = s
		b0 = Z
		b1 = bf
		b2 = aa
		goto T
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ab == e2 {
		goto Y
	}
	cb = s + 16
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if e4&32 != 0 {
		goto Z
	}
	cc = cb
aa:
	cd = cc + ab
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	aC = base.B2i32(e6 != 10)
	bh = cd
	bi = ab
	bj = 0
	goto x
Y:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bg = e3 & 4
	if bg != 0 {
		aw = bg
		ax = s
		ay = Z
		az = ab
		aA = aa
		goto c
	}
	a4 = bg
	a5 = s
	a6 = Z
	a7 = ab
	a8 = aa
	goto h
Z:
	e5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = e5
	goto aa
y:
	if aC != 0 {
		bE = aC
		bF = s
		bG = bh
		bH = bi
		aq = bj
		goto P
	}
	ce = 1
	goto z
B:
	e9 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = base.B2i32(e9-ad <= R)
	goto C
D:
	bD = R
	aS = ac
	ao = aD + 1
	aT = ad
	ap = R
	goto g
E:
	m.StepsLeft = b - 1
	fc = Fn1891(m, c)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		a9 = R
		ba = ac
		bb = aD
		bc = ad
		bd = ae
		be = 0
		goto d
	}
	af = fc
	goto F
G:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aF = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ch = base.B2i32(aE < aF)
	if ch == 0 {
		goto ab
	}
	ci = af + 16
	cj = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if ff&32 != 0 {
		goto ac
	}
	ck = ci
ad:
	l = ck + aE
	G = aF - aE
	t = 0
	if l == t {
		goto ae
	}
	aG = cj ^ -1
	if 23 <= uint32(G) {
		goto af
	}
	bp = aG
	bq = l
	aM = G
ag:
	if 8 <= uint32(aM) {
		goto ah
	}
	aN = bp
	y = bq
	z = aM
ai:
	if z == 0 {
		A = aN
		goto a
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	gv = *(*int32)(unsafe.Add(a, uint32((gu^aN)&255<<2)+uint32(_consts[13])))
	bt = gv ^ int32(uint32(aN)>>8)
	if z == 1 {
		A = bt
		goto a
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	di = 2
	gx = *(*int32)(unsafe.Add(a, uint32((gw^bt)&255<<(uint(di)%32))+uint32(_consts[13])))
	bu = gx ^ int32(uint32(bt)>>8)
	if z == di {
		A = bu
		goto a
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	gz = *(*int32)(unsafe.Add(a, uint32((gy^bu)&255<<2)+uint32(_consts[13])))
	bv = gz ^ int32(uint32(bu)>>8)
	if z == 3 {
		A = bv
		goto a
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	gB = *(*int32)(unsafe.Add(a, uint32((gA^bv)&255<<2)+uint32(_consts[13])))
	bw = gB ^ int32(uint32(bv)>>8)
	if z == 4 {
		A = bw
		goto a
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	gD = *(*int32)(unsafe.Add(a, uint32((gC^bw)&255<<2)+uint32(_consts[13])))
	bx = gD ^ int32(uint32(bw)>>8)
	if z == 5 {
		A = bx
		goto a
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	gF = *(*int32)(unsafe.Add(a, uint32((gE^bx)&255<<2)+uint32(_consts[13])))
	by = gF ^ int32(uint32(bx)>>8)
	if z == 6 {
		A = by
		goto a
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	gH = *(*int32)(unsafe.Add(a, uint32((gG^by)&255<<2)+uint32(_consts[13])))
	A = gH ^ int32(uint32(by)>>8)
a:
	bz = A ^ -1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bz
	dj = bz
	dk = cj
	bA = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bA
	dl = dj
	dm = bA
	al = aF
	am = dk
	goto H
ab:
	dj = ch
	dk = ae
	bA = aE - aF
	goto ak
ac:
	fg = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = fg
	goto ad
ae:
	bz = 0
	goto aj
af:
	if l&3 == 0 {
		S = aG
		H = l
		T = G
		goto e
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	fi = *(*int32)(unsafe.Add(a, uint32((fh^aG)&255<<2)+uint32(_consts[13])))
	bk = fi ^ int32(uint32(aG)>>8)
	cl = 1
	cm = l + cl
	cn = G - cl
	if cn == 0 {
		goto j
	}
	if cm&3 == 0 {
		goto j
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	bl = 2
	fk = *(*int32)(unsafe.Add(a, uint32((fj^bk)&255<<(uint(bl)%32))+uint32(_consts[13])))
	bm = fk ^ int32(uint32(bk)>>8)
	co = l + bl
	cp = G - bl
	if cp == 0 {
		goto k
	}
	if co&3 == 0 {
		goto k
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	fm = *(*int32)(unsafe.Add(a, uint32((fl^bm)&255<<2)+uint32(_consts[13])))
	bn = fm ^ int32(uint32(bm)>>8)
	cq = 3
	cr = l + cq
	cs = G - cq
	if cs == 0 {
		goto l
	}
	if cr&3 == 0 {
		goto l
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	fo = *(*int32)(unsafe.Add(a, uint32((fn^bn)&255<<2)+uint32(_consts[13])))
	ct = 4
	S = fo ^ int32(uint32(bn)>>8)
	H = l + ct
	T = G - ct
e:
	bo = base.I32_div_u_s(T, int32(20))
	cu = bo - 1
	if cu == 0 {
		goto al
	}
	cv = S
	I = H
	cw = t
	cx = t
	cy = t
	cz = t
	cA = cu
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = *(*int32)(unsafe.Add(a, uint32(I)))
	aH = fp ^ cv
	ag = 22
	j = 1020
	fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(ag)%32))&j)+uint32(_consts[14])))
	ah = 14
	fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(ah)%32))&j)+uint32(_consts[15])))
	ai = 6
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(ai)%32))&j)+uint32(_consts[16])))
	aj = 255
	ak = 2
	ft = *(*int32)(unsafe.Add(a, uint32(aH&aj<<(uint(ak)%32))+uint32(_consts[17])))
	cB = fq ^ (fr ^ (fs ^ ft))
	fu = *(*int32)(unsafe.Add(a, uint32(I+16)))
	aI = fu ^ cz
	fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(ag)%32))&j)+uint32(_consts[14])))
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(ah)%32))&j)+uint32(_consts[15])))
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(ai)%32))&j)+uint32(_consts[16])))
	fy = *(*int32)(unsafe.Add(a, uint32(aI&aj<<(uint(ak)%32))+uint32(_consts[17])))
	cC = fv ^ (fw ^ (fx ^ fy))
	fz = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aJ = fz ^ cy
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(ag)%32))&j)+uint32(_consts[14])))
	fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(ah)%32))&j)+uint32(_consts[15])))
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(ai)%32))&j)+uint32(_consts[16])))
	fD = *(*int32)(unsafe.Add(a, uint32(aJ&aj<<(uint(ak)%32))+uint32(_consts[17])))
	cD = fA ^ (fB ^ (fC ^ fD))
	fE = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aK = fE ^ cw
	fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(ag)%32))&j)+uint32(_consts[14])))
	fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(ah)%32))&j)+uint32(_consts[15])))
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(ai)%32))&j)+uint32(_consts[16])))
	fI = *(*int32)(unsafe.Add(a, uint32(aK&aj<<(uint(ak)%32))+uint32(_consts[17])))
	cE = fF ^ (fG ^ (fH ^ fI))
	fJ = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aL = fJ ^ cx
	fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(ag)%32))&j)+uint32(_consts[14])))
	fL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(ah)%32))&j)+uint32(_consts[15])))
	fM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(ai)%32))&j)+uint32(_consts[16])))
	fN = *(*int32)(unsafe.Add(a, uint32(aL&aj<<(uint(ak)%32))+uint32(_consts[17])))
	cF = fK ^ (fL ^ (fM ^ fN))
	cG = cA - 1
	if cG != 0 {
		cv = cB
		I = I + 20
		cw = cE
		cx = cF
		cy = cD
		cz = cC
		cA = cG
		goto am
	}
	cH = 20
	cI = cB
	J = H + bo*cH - cH
	cJ = cE
	cK = cF
	cL = cD
	cM = cC
an:
	fO = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(J)))
	cN = fS ^ cI
	d = 8
	e = 255
	f = 2
	fT = *(*int32)(unsafe.Add(a, uint32(cN&e<<(uint(f)%32))+uint32(_consts[13])))
	cO = int32(uint32(cN)>>(uint(d)%32)) ^ fT
	fU = *(*int32)(unsafe.Add(a, uint32(cO&e<<(uint(f)%32))+uint32(_consts[13])))
	cP = int32(uint32(cO)>>(uint(d)%32)) ^ fU
	fV = *(*int32)(unsafe.Add(a, uint32(cP&e<<(uint(f)%32))+uint32(_consts[13])))
	cQ = int32(uint32(cP)>>(uint(d)%32)) ^ fV
	fW = *(*int32)(unsafe.Add(a, uint32(cQ&e<<(uint(f)%32))+uint32(_consts[13])))
	cR = fR ^ (fW ^ cK) ^ int32(uint32(cQ)>>(uint(d)%32))
	fX = *(*int32)(unsafe.Add(a, uint32(cR&e<<(uint(f)%32))+uint32(_consts[13])))
	cS = int32(uint32(cR)>>(uint(d)%32)) ^ fX
	fY = *(*int32)(unsafe.Add(a, uint32(cS&e<<(uint(f)%32))+uint32(_consts[13])))
	cT = int32(uint32(cS)>>(uint(d)%32)) ^ fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cT&e<<(uint(f)%32))+uint32(_consts[13])))
	cU = int32(uint32(cT)>>(uint(d)%32)) ^ fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(cU&e<<(uint(f)%32))+uint32(_consts[13])))
	cV = fQ ^ (f0 ^ cJ) ^ int32(uint32(cU)>>(uint(d)%32))
	f1 = *(*int32)(unsafe.Add(a, uint32(cV&e<<(uint(f)%32))+uint32(_consts[13])))
	cW = int32(uint32(cV)>>(uint(d)%32)) ^ f1
	f2 = *(*int32)(unsafe.Add(a, uint32(cW&e<<(uint(f)%32))+uint32(_consts[13])))
	cX = int32(uint32(cW)>>(uint(d)%32)) ^ f2
	f3 = *(*int32)(unsafe.Add(a, uint32(cX&e<<(uint(f)%32))+uint32(_consts[13])))
	cY = int32(uint32(cX)>>(uint(d)%32)) ^ f3
	f4 = *(*int32)(unsafe.Add(a, uint32(cY&e<<(uint(f)%32))+uint32(_consts[13])))
	cZ = fP ^ (f4 ^ cL) ^ int32(uint32(cY)>>(uint(d)%32))
	f5 = *(*int32)(unsafe.Add(a, uint32(cZ&e<<(uint(f)%32))+uint32(_consts[13])))
	c0 = int32(uint32(cZ)>>(uint(d)%32)) ^ f5
	f6 = *(*int32)(unsafe.Add(a, uint32(c0&e<<(uint(f)%32))+uint32(_consts[13])))
	c1 = int32(uint32(c0)>>(uint(d)%32)) ^ f6
	f7 = *(*int32)(unsafe.Add(a, uint32(c1&e<<(uint(f)%32))+uint32(_consts[13])))
	c2 = int32(uint32(c1)>>(uint(d)%32)) ^ f7
	f8 = *(*int32)(unsafe.Add(a, uint32(c2&e<<(uint(f)%32))+uint32(_consts[13])))
	c3 = fO ^ (f8 ^ cM) ^ int32(uint32(c2)>>(uint(d)%32))
	f9 = *(*int32)(unsafe.Add(a, uint32(c3&e<<(uint(f)%32))+uint32(_consts[13])))
	c4 = int32(uint32(c3)>>(uint(d)%32)) ^ f9
	ga = *(*int32)(unsafe.Add(a, uint32(c4&e<<(uint(f)%32))+uint32(_consts[13])))
	c5 = int32(uint32(c4)>>(uint(d)%32)) ^ ga
	gb = *(*int32)(unsafe.Add(a, uint32(c5&e<<(uint(f)%32))+uint32(_consts[13])))
	c6 = int32(uint32(c5)>>(uint(d)%32)) ^ gb
	gc = *(*int32)(unsafe.Add(a, uint32(c6&e<<(uint(f)%32))+uint32(_consts[13])))
	bp = int32(uint32(c6)>>(uint(d)%32)) ^ gc
	bq = J + 20
	aM = T + bo*-20
	goto ag
j:
	S = bk
	H = cm
	T = cn
	goto e
k:
	S = bm
	H = co
	T = cp
	goto e
l:
	S = bn
	H = cr
	T = cs
	goto e
al:
	cI = S
	J = H
	cJ = t
	cK = t
	cL = t
	cM = t
	goto an
ah:
	br = bp
	o = bq
	c7 = aM
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = 255
	u = 2
	ge = *(*int32)(unsafe.Add(a, uint32((gd^br)&x<<(uint(u)%32))+uint32(_consts[13])))
	p = 8
	c8 = ge ^ int32(uint32(br)>>(uint(p)%32))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	gg = *(*int32)(unsafe.Add(a, uint32((gf^c8)&x<<(uint(u)%32))+uint32(_consts[13])))
	c9 = int32(uint32(c8)>>(uint(p)%32)) ^ gg
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(o+u))))
	gi = *(*int32)(unsafe.Add(a, uint32((gh^c9)&x<<(uint(u)%32))+uint32(_consts[13])))
	da = int32(uint32(c9)>>(uint(p)%32)) ^ gi
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	gk = *(*int32)(unsafe.Add(a, uint32((gj^da)&x<<(uint(u)%32))+uint32(_consts[13])))
	db = int32(uint32(da)>>(uint(p)%32)) ^ gk
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(o+4))))
	gm = *(*int32)(unsafe.Add(a, uint32((gl^db)&x<<(uint(u)%32))+uint32(_consts[13])))
	dc = int32(uint32(db)>>(uint(p)%32)) ^ gm
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	gp = *(*int32)(unsafe.Add(a, uint32((gn^dc)&x<<(uint(u)%32))+uint32(_consts[13])))
	dd = int32(uint32(dc)>>(uint(p)%32)) ^ gp
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(o+6))))
	gr = *(*int32)(unsafe.Add(a, uint32((gq^dd)&x<<(uint(u)%32))+uint32(_consts[13])))
	de = int32(uint32(dd)>>(uint(p)%32)) ^ gr
	df = 7
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(o+df))))
	gt = *(*int32)(unsafe.Add(a, uint32((gs^de)&x<<(uint(u)%32))+uint32(_consts[13])))
	dg = int32(uint32(de)>>(uint(p)%32)) ^ gt
	dh = o + p
	bs = c7 - p
	if uint32(df) < uint32(bs) {
		br = dg
		o = dh
		c7 = bs
		goto ao
	}
	aN = dg
	y = dh
	z = bs
	goto ai
J:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B != 2 {
		goto ap
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bC = gN & 4
	if bC != 0 {
		aw = bC
		ax = B
		ay = al
		az = aO
		aA = am
		goto c
	}
	ds = bC
	dt = aO
aq:
	aP = ds
	aQ = B
	aR = dt
	goto K
ap:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if an == gJ {
		goto ar
	}
	dp = B + 16
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	gL = base.B2i32(dq&32 == 0)
	if dq&32 == 0 {
		goto as
	}
	gM = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = gM
at:
	bD = gL
	aS = B
	ao = dr + an
	aT = an
	ap = 0
	goto g
ar:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bB = gK & 4
	if bB != 0 {
		aw = bB
		ax = B
		ay = al
		az = an
		aA = am
		goto c
	}
	ds = bB
	dt = an
	goto aq
as:
	dr = dp
	goto at
L:
	m.StepsLeft = b - 1
	Fn1906(m, c, 2)
	a = m.M
	b = m.StepsLeft
	du = 1
	gP = m.G1
	if gP == du {
		a9 = aP
		ba = aQ
		bb = al
		bc = aR
		bd = am
		be = du
		goto d
	}
	goto M
N:
	dv = ap + 1
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if gS == 10 {
		R = dv
		ac = aS
		aD = ao
		ad = aT
		cf = ap
		goto A
	}
	dw = dv
	goto O
Q:
	dx = 2
	m.StepsLeft = b - 1
	gU = Fn1918(m, c, aq, dx)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		a9 = bE
		ba = bF
		bb = bG
		bc = bH
		bd = aq
		be = dx
		goto d
	}
	U = gU
	goto R
S:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aV = *(*int32)(unsafe.Add(a, uint32(U)+12))
	dy = base.B2i32(aU < aV)
	if dy == 0 {
		goto au
	}
	dz = U + 16
	dA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	gX = base.B2i32(dB&32 == 0)
	if dB&32 == 0 {
		goto av
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dz)))
	dC = gY
aw:
	n = dC + aU
	K = aV - aU
	v = 0
	if n == v {
		goto ax
	}
	aW = dA ^ -1
	if 23 <= uint32(K) {
		goto ay
	}
	bN = aW
	bO = n
	a2 = K
az:
	if 8 <= uint32(a2) {
		goto aA
	}
	a3 = bN
	D = bO
	E = a2
aB:
	if E == 0 {
		F = a3
		goto b
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ic = *(*int32)(unsafe.Add(a, uint32((ib^a3)&255<<2)+uint32(_consts[13])))
	bR = ic ^ int32(uint32(a3)>>8)
	if E == 1 {
		F = bR
		goto b
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	eA = 2
	ie = *(*int32)(unsafe.Add(a, uint32((id^bR)&255<<(uint(eA)%32))+uint32(_consts[13])))
	bS = ie ^ int32(uint32(bR)>>8)
	if E == eA {
		F = bS
		goto b
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	ih = *(*int32)(unsafe.Add(a, uint32((ig^bS)&255<<2)+uint32(_consts[13])))
	bT = ih ^ int32(uint32(bS)>>8)
	if E == 3 {
		F = bT
		goto b
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	ij = *(*int32)(unsafe.Add(a, uint32((ii^bT)&255<<2)+uint32(_consts[13])))
	bU = ij ^ int32(uint32(bT)>>8)
	if E == 4 {
		F = bU
		goto b
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	il = *(*int32)(unsafe.Add(a, uint32((ik^bU)&255<<2)+uint32(_consts[13])))
	bV = il ^ int32(uint32(bU)>>8)
	if E == 5 {
		F = bV
		goto b
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(D)+5)))
	in = *(*int32)(unsafe.Add(a, uint32((im^bV)&255<<2)+uint32(_consts[13])))
	bW = in ^ int32(uint32(bV)>>8)
	if E == 6 {
		F = bW
		goto b
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(D)+6)))
	ip = *(*int32)(unsafe.Add(a, uint32((io^bW)&255<<2)+uint32(_consts[13])))
	F = ip ^ int32(uint32(bW)>>8)
b:
	bX = F ^ -1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bX
	eB = bX
	eC = gX
	eD = dA
	bY = 0
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bY
	aw = eB
	ax = bY
	ay = aV
	az = eC
	aA = eD
	goto c
au:
	eB = dy
	eC = U
	eD = aq
	bY = aU - aV
	goto aD
av:
	dC = dz
	goto aw
ax:
	bX = 0
	goto aC
ay:
	if n&3 == 0 {
		V = aW
		L = n
		W = K
		goto f
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	g0 = *(*int32)(unsafe.Add(a, uint32((gZ^aW)&255<<2)+uint32(_consts[13])))
	bI = g0 ^ int32(uint32(aW)>>8)
	dD = 1
	dE = n + dD
	dF = K - dD
	if dF == 0 {
		goto m
	}
	if dE&3 == 0 {
		goto m
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	bJ = 2
	g2 = *(*int32)(unsafe.Add(a, uint32((g1^bI)&255<<(uint(bJ)%32))+uint32(_consts[13])))
	bK = g2 ^ int32(uint32(bI)>>8)
	dG = n + bJ
	dH = K - bJ
	if dH == 0 {
		goto n
	}
	if dG&3 == 0 {
		goto n
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	g4 = *(*int32)(unsafe.Add(a, uint32((g3^bK)&255<<2)+uint32(_consts[13])))
	bL = g4 ^ int32(uint32(bK)>>8)
	dI = 3
	dJ = n + dI
	dK = K - dI
	if dK == 0 {
		goto o
	}
	if dJ&3 == 0 {
		goto o
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	g6 = *(*int32)(unsafe.Add(a, uint32((g5^bL)&255<<2)+uint32(_consts[13])))
	dL = 4
	V = g6 ^ int32(uint32(bL)>>8)
	L = n + dL
	W = K - dL
f:
	bM = base.I32_div_u_s(W, int32(20))
	dM = bM - 1
	if dM == 0 {
		goto aE
	}
	dN = V
	N = L
	dO = v
	dP = v
	dQ = v
	dR = v
	dS = dM
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(N)))
	aX = g7 ^ dN
	ar = 22
	k = 1020
	g8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(ar)%32))&k)+uint32(_consts[14])))
	as = 14
	g9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(as)%32))&k)+uint32(_consts[15])))
	at = 6
	ha = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(at)%32))&k)+uint32(_consts[16])))
	au = 255
	av = 2
	hb = *(*int32)(unsafe.Add(a, uint32(aX&au<<(uint(av)%32))+uint32(_consts[17])))
	dT = g8 ^ (g9 ^ (ha ^ hb))
	hc = *(*int32)(unsafe.Add(a, uint32(N+16)))
	aY = hc ^ dR
	hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(ar)%32))&k)+uint32(_consts[14])))
	he = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(as)%32))&k)+uint32(_consts[15])))
	hf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(at)%32))&k)+uint32(_consts[16])))
	hg = *(*int32)(unsafe.Add(a, uint32(aY&au<<(uint(av)%32))+uint32(_consts[17])))
	dU = hd ^ (he ^ (hf ^ hg))
	hh = *(*int32)(unsafe.Add(a, uint32(N+12)))
	aZ = hh ^ dQ
	hi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(ar)%32))&k)+uint32(_consts[14])))
	hj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(as)%32))&k)+uint32(_consts[15])))
	hk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(at)%32))&k)+uint32(_consts[16])))
	hl = *(*int32)(unsafe.Add(a, uint32(aZ&au<<(uint(av)%32))+uint32(_consts[17])))
	dV = hi ^ (hj ^ (hk ^ hl))
	hm = *(*int32)(unsafe.Add(a, uint32(N+8)))
	a0 = hm ^ dO
	hn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(ar)%32))&k)+uint32(_consts[14])))
	ho = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(as)%32))&k)+uint32(_consts[15])))
	hp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(at)%32))&k)+uint32(_consts[16])))
	hq = *(*int32)(unsafe.Add(a, uint32(a0&au<<(uint(av)%32))+uint32(_consts[17])))
	dW = hn ^ (ho ^ (hp ^ hq))
	hr = *(*int32)(unsafe.Add(a, uint32(N+4)))
	a1 = hr ^ dP
	hs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(ar)%32))&k)+uint32(_consts[14])))
	ht = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(as)%32))&k)+uint32(_consts[15])))
	hu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(at)%32))&k)+uint32(_consts[16])))
	hv = *(*int32)(unsafe.Add(a, uint32(a1&au<<(uint(av)%32))+uint32(_consts[17])))
	dX = hs ^ (ht ^ (hu ^ hv))
	dY = dS - 1
	if dY != 0 {
		dN = dT
		N = N + 20
		dO = dW
		dP = dX
		dQ = dV
		dR = dU
		dS = dY
		goto aF
	}
	dZ = 20
	d0 = dT
	O = L + bM*dZ - dZ
	d1 = dW
	d2 = dX
	d3 = dV
	d4 = dU
aG:
	hw = *(*int32)(unsafe.Add(a, uint32(O)+16))
	hx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(O)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(O)))
	d5 = hA ^ d0
	g = 8
	h = 255
	i = 2
	hB = *(*int32)(unsafe.Add(a, uint32(d5&h<<(uint(i)%32))+uint32(_consts[13])))
	d6 = int32(uint32(d5)>>(uint(g)%32)) ^ hB
	hC = *(*int32)(unsafe.Add(a, uint32(d6&h<<(uint(i)%32))+uint32(_consts[13])))
	d7 = int32(uint32(d6)>>(uint(g)%32)) ^ hC
	hD = *(*int32)(unsafe.Add(a, uint32(d7&h<<(uint(i)%32))+uint32(_consts[13])))
	d8 = int32(uint32(d7)>>(uint(g)%32)) ^ hD
	hE = *(*int32)(unsafe.Add(a, uint32(d8&h<<(uint(i)%32))+uint32(_consts[13])))
	d9 = hz ^ (hE ^ d2) ^ int32(uint32(d8)>>(uint(g)%32))
	hF = *(*int32)(unsafe.Add(a, uint32(d9&h<<(uint(i)%32))+uint32(_consts[13])))
	ea = int32(uint32(d9)>>(uint(g)%32)) ^ hF
	hG = *(*int32)(unsafe.Add(a, uint32(ea&h<<(uint(i)%32))+uint32(_consts[13])))
	eb = int32(uint32(ea)>>(uint(g)%32)) ^ hG
	hH = *(*int32)(unsafe.Add(a, uint32(eb&h<<(uint(i)%32))+uint32(_consts[13])))
	ec = int32(uint32(eb)>>(uint(g)%32)) ^ hH
	hI = *(*int32)(unsafe.Add(a, uint32(ec&h<<(uint(i)%32))+uint32(_consts[13])))
	ed = hy ^ (hI ^ d1) ^ int32(uint32(ec)>>(uint(g)%32))
	hJ = *(*int32)(unsafe.Add(a, uint32(ed&h<<(uint(i)%32))+uint32(_consts[13])))
	ee = int32(uint32(ed)>>(uint(g)%32)) ^ hJ
	hK = *(*int32)(unsafe.Add(a, uint32(ee&h<<(uint(i)%32))+uint32(_consts[13])))
	ef = int32(uint32(ee)>>(uint(g)%32)) ^ hK
	hL = *(*int32)(unsafe.Add(a, uint32(ef&h<<(uint(i)%32))+uint32(_consts[13])))
	eg = int32(uint32(ef)>>(uint(g)%32)) ^ hL
	hM = *(*int32)(unsafe.Add(a, uint32(eg&h<<(uint(i)%32))+uint32(_consts[13])))
	eh = hx ^ (hM ^ d3) ^ int32(uint32(eg)>>(uint(g)%32))
	hN = *(*int32)(unsafe.Add(a, uint32(eh&h<<(uint(i)%32))+uint32(_consts[13])))
	ei = int32(uint32(eh)>>(uint(g)%32)) ^ hN
	hO = *(*int32)(unsafe.Add(a, uint32(ei&h<<(uint(i)%32))+uint32(_consts[13])))
	ej = int32(uint32(ei)>>(uint(g)%32)) ^ hO
	hP = *(*int32)(unsafe.Add(a, uint32(ej&h<<(uint(i)%32))+uint32(_consts[13])))
	ek = int32(uint32(ej)>>(uint(g)%32)) ^ hP
	hQ = *(*int32)(unsafe.Add(a, uint32(ek&h<<(uint(i)%32))+uint32(_consts[13])))
	el = hw ^ (hQ ^ d4) ^ int32(uint32(ek)>>(uint(g)%32))
	hR = *(*int32)(unsafe.Add(a, uint32(el&h<<(uint(i)%32))+uint32(_consts[13])))
	em = int32(uint32(el)>>(uint(g)%32)) ^ hR
	hS = *(*int32)(unsafe.Add(a, uint32(em&h<<(uint(i)%32))+uint32(_consts[13])))
	en = int32(uint32(em)>>(uint(g)%32)) ^ hS
	hT = *(*int32)(unsafe.Add(a, uint32(en&h<<(uint(i)%32))+uint32(_consts[13])))
	eo = int32(uint32(en)>>(uint(g)%32)) ^ hT
	hU = *(*int32)(unsafe.Add(a, uint32(eo&h<<(uint(i)%32))+uint32(_consts[13])))
	bN = int32(uint32(eo)>>(uint(g)%32)) ^ hU
	bO = O + 20
	a2 = W + bM*-20
	goto az
m:
	V = bI
	L = dE
	W = dF
	goto f
n:
	V = bK
	L = dG
	W = dH
	goto f
o:
	V = bL
	L = dJ
	W = dK
	goto f
aE:
	d0 = V
	O = L
	d1 = v
	d2 = v
	d3 = v
	d4 = v
	goto aG
aA:
	bP = bN
	q = bO
	ep = a2
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	C = 255
	w = 2
	hW = *(*int32)(unsafe.Add(a, uint32((hV^bP)&C<<(uint(w)%32))+uint32(_consts[13])))
	r = 8
	eq = hW ^ int32(uint32(bP)>>(uint(r)%32))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	hY = *(*int32)(unsafe.Add(a, uint32((hX^eq)&C<<(uint(w)%32))+uint32(_consts[13])))
	er = int32(uint32(eq)>>(uint(r)%32)) ^ hY
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(q+w))))
	h0 = *(*int32)(unsafe.Add(a, uint32((hZ^er)&C<<(uint(w)%32))+uint32(_consts[13])))
	es = int32(uint32(er)>>(uint(r)%32)) ^ h0
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	h2 = *(*int32)(unsafe.Add(a, uint32((h1^es)&C<<(uint(w)%32))+uint32(_consts[13])))
	et = int32(uint32(es)>>(uint(r)%32)) ^ h2
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+4))))
	h4 = *(*int32)(unsafe.Add(a, uint32((h3^et)&C<<(uint(w)%32))+uint32(_consts[13])))
	eu = int32(uint32(et)>>(uint(r)%32)) ^ h4
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	h6 = *(*int32)(unsafe.Add(a, uint32((h5^eu)&C<<(uint(w)%32))+uint32(_consts[13])))
	ev = int32(uint32(eu)>>(uint(r)%32)) ^ h6
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(q+6))))
	h8 = *(*int32)(unsafe.Add(a, uint32((h7^ev)&C<<(uint(w)%32))+uint32(_consts[13])))
	ew = int32(uint32(ev)>>(uint(r)%32)) ^ h8
	ex = 7
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(q+ex))))
	ia = *(*int32)(unsafe.Add(a, uint32((h9^ew)&C<<(uint(w)%32))+uint32(_consts[13])))
	ey = int32(uint32(ew)>>(uint(r)%32)) ^ ia
	ez = q + r
	bQ = ep - r
	if uint32(ex) < uint32(bQ) {
		bP = ey
		q = ez
		ep = bQ
		goto aH
	}
	a3 = ey
	D = ez
	E = bQ
	goto aB
U:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	eG = base.B2i32(eF&4 == 0)
	if eF&4 == 0 {
		a4 = eG
		a5 = bZ
		a6 = b0
		a7 = b1
		a8 = b2
		goto h
	}
	eH = eG
	goto V
W:
	m.StepsLeft = b
	return
X:
	m.StepsLeft = b - 1
	Fn1906(m, c, 2)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		a9 = a4
		ba = a5
		bb = a6
		bc = a7
		bd = a8
		be = 3
		goto d
	}
	goto i
	goto i
}
func Fn2061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aP, aQ, aR, aS, aT, s, aU, aV, aW, aX, aY, aZ, h, d, g int32
	var y, an, z, a0, a1, a2, a3, a4, a5, a6, i, a7, t, a8, a9, ao int32
	var ap, Y, e, j, ba, L, Z, aa, bb, aq, bc, bd, ar, be, as, N int32
	var bf, at, bg, O, f, bh, au, bi, bj, bk, bl, bm, av, bn, bo, ab int32
	var ac, bp, bq, br, bs, bt, bu, bv, bw, aw, bx, by, A, bz, ax, bA int32
	var bB, P, bC, bD, bE, bF, bG, bH, bI, ay, bJ, bK, bL, az, aA, bM int32
	var c, bN, bO, bP, aB, bQ, bR, aC, aD, bS, aE, aF, Q, ad, u, bT int32
	var R, ae, af, bU, bV, bW, aG, bX, aH, S, bY, ag, T, U, bZ, b0 int32
	var b1, b2, B, C, v, D, E, F, b3, b4, b5, aI, ah, ai, aj, ak int32
	var al, b6, b7, V, b8, b9, ca, W, G, w, H, I, J, cb, cc, X int32
	var cd, ce, cf, aJ, aK, aL, aM, aN, aO, cg, ch, am, ci, cj, ck, k int32
	var l, n, o, p, q, r, cl, cm, cn, co, cp, cq, x, cr, cs, ct int32
	K = 0
	aP = m.G1
	if aP == 2 {
		goto e
	}
	h = l0
	d = l1
	g = l2
	y = K
	an = K
	z = K
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	i = K
h:
	a7 = m.G1
	if a7 != 0 {
		goto i
	}
	t = base.B2i32(g == 0)
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	Y = y
	e = t
	j = z
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	aa = Y
n:
	bb = m.G1
	aq = 0
	if base.B2i32(bb == aq)|base.B2i32(i == aq) != 0 {
		goto o
	}
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	ar = aa
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	O = g
	f = ar
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	c = O
v:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	aB = h
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	Q = aB
	ad = d
	u = j
z:
	bT = m.G1
	if bT == 0 {
		goto A
	}
	af = ad
B:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	aG = af
F:
	bX = m.G1
	if bX == 0 {
		goto G
	}
	T = Q
	U = aG
H:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	b1 = m.G1
	if b1 == 0 {
		goto K
	}
	B = T
	C = U
	v = c
	D = f
	E = e
	F = u
b:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
M:
	b5 = m.G1
	if b5 == 0 {
		goto N
	}
	aI = B
	ah = C
	ai = v
	aj = D
	ak = E
	al = F
O:
	b6 = m.G1
	if b6 == 0 {
		goto P
	}
	V = aI
Q:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 6) != 0 {
		goto R
	}
S:
	ca = m.G1
	if ca == 0 {
		goto T
	}
	W = V
	G = ah
	w = ai
	H = aj
	I = ak
	J = al
c:
	cb = m.G1
	if cb == 0 {
		goto U
	}
	X = W
V:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 7) != 0 {
		goto W
	}
X:
	cf = m.G1
	if cf == 0 {
		goto Y
	}
	aJ = X
	aK = G
	aL = w
	aM = H
	aN = I
	aO = J
Z:
	cg = m.G1
	if cg == 0 {
		goto aa
	}
	am = aJ
ab:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(i == 8) != 0 {
		goto ac
	}
ad:
	ck = m.G1
	if ck == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = aU
	d = aZ
	g = aV
	y = aW
	an = aX
	z = aY
	goto f
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = r
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = q
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 24
	m.StepsLeft = b
	return 0
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	i = a6
	goto h
i:
	t = an
	goto j
k:
	if t != 0 {
		B = h
		C = d
		v = g
		D = y
		E = t
		F = z
		goto b
	}
	if g&3 != 0 {
		B = h
		C = d
		v = g
		D = y
		E = t
		F = z
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9&31 != 12 {
		B = h
		C = d
		v = g
		D = y
		E = t
		F = z
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ap = ao & -2
	Y = ap
	e = ap
	j = ao
	goto l
m:
	L = Y
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 27706004 {
		ar = L
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if Z != 0 {
		L = Z
		goto af
	}
	aa = Z
	goto n
o:
	m.StepsLeft = b - 1
	Fn5081(m, e, 27706004)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		k = h
		l = d
		n = g
		o = aa
		p = e
		q = j
		r = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	as = g + 20
	if j&1 == 0 {
		goto ag
	}
	at = as
ah:
	bg = *(*int32)(unsafe.Add(a, _consts[18]))
	O = bg
	f = at
	goto t
ag:
	N = *(*int32)(unsafe.Add(a, uint32(as)))
	bf = base.B2i32(N == 0)
	if N == 0 {
		aI = h
		ah = d
		ai = bf
		aj = N
		ak = e
		al = j
		goto O
	}
	at = N
	goto ah
u:
	au = 0
	bi = m.G1
	if bi == 2 {
		goto ai
	}
	ab = O
	ac = au
aj:
	bp = m.G1
	bq = m.G1
	if bq == 2 {
		goto ak
	}
	aw = au
al:
	if base.B2i32(bp == 0)|base.B2i32(aw == 0) != 0 {
		goto am
	}
	A = ac
an:
	bz = m.G1
	if bz == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = 1
	bM = m.G1
	if bM == aA {
		k = h
		l = d
		n = O
		o = f
		p = e
		q = j
		r = aA
		goto a
	}
	c = az
	goto v
ai:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(av)))
	bo = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ab = bn
	ac = bo
	goto aj
ap:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ab
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ac
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	az = 0
	goto d
ak:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aw = bw
	goto al
am:
	m.StepsLeft = b - 1
	bx = Fn5617(m, ab, 104, 27705940)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ap
	}
	A = bx
	goto an
ao:
	ax = A + 20
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if bA&1 == 0 {
		goto aq
	}
	P = ax
ar:
	m.StepsLeft = b - 1
	Fn2000(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+84)) = A
	bC = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(P)+80)) = bC
	az = A
	goto d
aq:
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	P = bB
	goto ar
w:
	m.StepsLeft = b - 1
	bO = Fn2024(m, h, d, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		k = h
		l = d
		n = c
		o = f
		p = e
		q = j
		r = 2
		goto a
	}
	aB = bO
	goto x
y:
	bR = base.B2i32(c == 0)
	if c == 0 {
		W = bR
		G = d
		w = c
		H = f
		I = e
		J = j
		goto c
	}
	aC = c & 3
	if aC != 0 {
		W = aC
		G = d
		w = c
		H = f
		I = e
		J = j
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = base.B2i32(aD&31 != 12)
	if aD&31 != 12 {
		W = bS
		G = d
		w = c
		H = f
		I = e
		J = j
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = aE & -2
	Q = aE
	ad = aF
	u = aF
	goto z
A:
	R = ad
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 27705940 {
		aG = R
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(R)+52))
	if ae != 0 {
		R = ae
		goto as
	}
	af = ae
	goto B
C:
	m.StepsLeft = b - 1
	Fn5081(m, u, 27705940)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		k = Q
		l = af
		n = c
		o = f
		p = e
		q = u
		r = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aH = c + 20
	if Q&1 == 0 {
		goto at
	}
	ag = aH
au:
	T = ag + 96
	U = ag
	goto H
at:
	S = *(*int32)(unsafe.Add(a, uint32(aH)))
	bY = base.B2i32(S == 0)
	if S == 0 {
		aJ = bY
		aK = S
		aL = c
		aM = f
		aN = e
		aO = u
		goto Z
	}
	ag = S
	goto au
I:
	m.StepsLeft = b - 1
	Fn2017(m, c, f, T)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		k = T
		l = U
		n = c
		o = f
		p = e
		q = u
		r = 4
		goto a
	}
	goto J
K:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	*(*uint16)(unsafe.Add(a, uint32(U)+93)) = uint16(b2)
	m.StepsLeft = b
	return c
L:
	m.StepsLeft = b - 1
	Fn5082(m, v, 25167228)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		k = B
		l = C
		n = v
		o = D
		p = E
		q = F
		r = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b7 = *(*int32)(unsafe.Add(a, _consts[11]))
	V = b7
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5041(m, V, 25186440, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		k = V
		l = ah
		n = ai
		o = aj
		p = ak
		q = al
		r = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cc = *(*int32)(unsafe.Add(a, _consts[20]))
	X = cc
	goto V
W:
	m.StepsLeft = b - 1
	Fn5082(m, w, X)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		k = X
		l = G
		n = w
		o = H
		p = I
		q = J
		r = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ch = *(*int32)(unsafe.Add(a, _consts[11]))
	am = ch
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5041(m, am, 25186653, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		k = am
		l = aK
		n = aL
		o = aM
		p = aN
		q = aO
		r = 8
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, ae, af, ag, ah, ai, f, aj, ak, al, am, an, ao, p, d, g int32
	var C, L, N, ap, aq, ar, as, at, au, av, j, aw, k, ax, O, ay int32
	var P, D, q, b, Q, az, E, aA, R, r, l, h, aB, S, T, F int32
	var G, aC, e, s, aD, aE, aF, aG, aH, aI, U, aJ, aK, V, aL, W int32
	var aM, t, aN, X, aO, aP, H, aQ, aR, aS, aT, u, aU, aV, v, aW int32
	var aX, Y, aY, I, aZ, a0, a1, a2, a3, Z, aa, ab, a4, a5, w, a6 int32
	var a7, ac, ad, a8, x, y, a9, ba, J, bb, bc, bd, K, be, bf, bg int32
	var bh, n, bi, z, A, B, bj, bk, bl, bm, bn, bo, i, bp, bq, br int32
	_, _, _, _, _, _ = aF, aH, aJ, aR, a0, a2
	o = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	p = l0
	d = l1
	g = l2
	C = l3
	L = o
	N = o
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	j = o
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	D = p
	q = L
	b = N
	Q = o
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	r = D
	l = g
	h = q
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	e = d
	s = h
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	t = s
o:
	aN = m.G1
	X = 0
	if base.B2i32(aN == X)|base.B2i32(j == X) != 0 {
		goto p
	}
	H = t
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	u = H
s:
	aU = m.G1
	if aU == 0 {
		goto t
	}
	v = u
u:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	I = v
w:
	aZ = m.G1
	if aZ == 0 {
		goto x
	}
	aa = I
y:
	ab = aa
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	w = ab
B:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
D:
	ac = e
	ad = w
E:
	a8 = m.G1
	if a8 == 0 {
		goto F
	}
G:
	x = ac
	y = ad
c:
	a9 = m.G1
	if a9 == 0 {
		goto H
	}
	J = x
I:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
	K = r
K:
	be = m.G1
	if be == 0 {
		goto L
	}
M:
	n = K
a:
	bi = m.G1
	if bi == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 24
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+20))
	p = aj
	d = ak
	g = al
	C = am
	L = an
	N = ao
	goto e
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = B
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = b
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = c
	return 0
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	j = av
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*uint8)(unsafe.Add(a, uint32(k)+22)) = uint8(g)
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ax
	O = *(*int32)(unsafe.Add(a, uint32(k)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+40))
	P = O - ay
	D = base.B2i32(P != g)
	q = P
	b = k
	Q = O
	goto i
j:
	if D == 0 {
		goto O
	}
P:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if aA&2 != 0 {
		n = 8
		goto a
	}
	if q < g {
		goto Q
	}
	R = q
R:
	r = b + 36
	l = R
	h = base.B2i32(65024 < uint32(d-512))
	goto k
O:
	E = 0
	if d == E {
		n = E
		goto a
	}
	if d == Q {
		n = E
		goto a
	}
	goto P
Q:
	R = g
	goto R
l:
	if h != 0 {
		x = d
		y = h
		goto c
	}
	if (d+131071)&d != 0 {
		x = d
		y = h
		goto c
	}
	if 32 < l {
		goto S
	}
	S = d
T:
	if d == 512 {
		goto U
	}
	T = d
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		x = F
		y = h
		goto c
	}
	G = F - 4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	aC = *(*int32)(unsafe.Add(a, _consts[21]))
	e = G
	s = base.B2i32(uint32(G) < uint32(aC))
	goto m
S:
	S = 1024
	goto T
U:
	T = S
	goto V
n:
	if s != 0 {
		goto W
	}
	aE = *(*int32)(unsafe.Add(a, _consts[22]))
	if !(uint32(aE) <= uint32(e)) {
		aF = 28480856
		aG = *(*int32)(unsafe.Add(a, _consts[23]))
		*(*int32)(unsafe.Add(a, uint32(e))) = aG
		*(*int32)(unsafe.Add(a, _consts[23])) = e
		aH = 28480492
		aI = *(*int32)(unsafe.Add(a, _consts[24]))
		U = 1
		*(*int32)(unsafe.Add(a, _consts[24])) = aI - U
		aJ = 28480860
		aK = *(*int32)(unsafe.Add(a, _consts[25]))
		V = aK + U
		*(*int32)(unsafe.Add(a, _consts[25])) = V
		aL = *(*int32)(unsafe.Add(a, _consts[26]))
		W = base.B2i32(V < aL)
		*(*int32)(unsafe.Add(a, _consts[27])) = W
		ac = W
		ad = s
		goto E
	}
W:
	aM = *(*int32)(unsafe.Add(a, _consts[28]))
	t = aM
	goto o
p:
	m.StepsLeft = c - 1
	aO = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		z = e
		A = t
		B = 0
		goto b
	}
	H = aO
	goto q
r:
	aR = 28480496
	aS = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = aS - H
	aT = *(*int32)(unsafe.Add(a, _consts[30]))
	u = base.B2i32(aT == 0)
	goto s
t:
	if u != 0 {
		ab = u
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, _consts[28]))
	v = aV
	goto u
v:
	m.StepsLeft = c - 1
	aX = m.T0[v].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	Y = 1
	aY = m.G1
	if aY == Y {
		z = e
		A = v
		B = Y
		goto b
	}
	I = aX
	goto w
x:
	a0 = 28480488
	a1 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = a1 - I
	a2 = 28480524
	a3 = *(*int32)(unsafe.Add(a, _consts[32]))
	Z = a3 - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = Z
	aa = Z
	goto y
A:
	a5 = *(*int32)(unsafe.Add(a, _consts[33]))
	w = a5
	goto B
C:
	m.StepsLeft = c - 1
	m.T0[w].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		z = e
		A = w
		B = 2
		goto b
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto G
H:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	J = ba
	goto I
J:
	m.StepsLeft = c - 1
	bc = Fn2576(m, J, r, l)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		z = J
		A = y
		B = 3
		goto b
	}
	K = bc
	goto K
L:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bf - l&65535
	if C == 0 {
		n = K
		goto a
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	bh = bg | 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bh)
	goto M
N:
	m.StepsLeft = c
	return n
}
func Fn2492(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aa, ab, ac, ad, ae, h, af, ag, ah, ai, aj, ak, c, l, D int32
	var E, F, G, al, am, an, ao, ap, aq, ar, n, as, at, H, I, au int32
	var av, aw, ax, f, o, g, p, t, ay, az, aA, aB, aC, aD, aE, J int32
	var K, L, N, u, O, P, aF, v, Q, w, k, aG, R, S, aH, x int32
	var d, e, aI, aJ, aK, aL, aM, aN, q, aO, T, aP, U, aQ, aR, aS int32
	var aT, r, aU, aV, s, aW, aX, V, aY, y, aZ, a0, a1, a2, a3, W int32
	var X, Y, Z, a4, a5, z, a6, a7, a8, a9, A, B, C, ba, bb, bc int32
	var bd, be, bf, i, bg, bh, bi int32
	_, _ = a0, a2
	j = 0
	aa = m.G1
	if aa == 2 {
		goto h
	}
	c = l0
	l = l1
	D = j
	E = j
	F = j
	G = j
i:
	al = m.G1
	if al == 2 {
		goto j
	}
	n = j
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	v = D
	Q = E
	w = F
	k = G
m:
	aG = m.G1
	if aG == 0 {
		goto n
	}
	x = c
	d = v
	e = Q
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	q = x
q:
	aO = m.G1
	if q != 0 {
		goto r
	}
	T = 1
s:
	if T != 0 {
		goto t
	}
u:
	aS = m.G1
	if aS == 0 {
		goto v
	}
	r = q
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	s = r
y:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	y = d
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	X = s
C:
	Y = X
	Z = y
D:
	a4 = m.G1
	if a4 == 0 {
		goto E
	}
	z = Y
F:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(n == 2) != 0 {
		goto G
	}
a:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
d:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = af
	l = ak
	D = ag
	E = ah
	F = ai
	G = aj
	goto i
b:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = C
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = k
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 24
	m.StepsLeft = b
	return
j:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	n = ar
	goto k
l:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+72))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+153)))
	av = au&207 | 16
	*(*uint8)(unsafe.Add(a, uint32(c)+153)) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+108))
	f = at
	o = aw + ax*20
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = o - 36
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = g + 16
	t = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32(t) <= 65 {
		goto K
	}
L:
	g = g - 20
	goto e
M:
	v = base.B2i32(I == 0)
	Q = t
	w = f
	k = H
	goto m
f:
	O = g + 24
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 0 <= P {
		f = u
		o = p
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(I+(P^-1)<<2)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aF
	f = u
	o = p
	goto c
N:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if f < L {
		goto O
	}
	N = f
P:
	u = N
	goto f
Q:
	J = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if f < J {
		goto R
	}
	K = f
S:
	f = K
	o = p
	goto c
T:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+153)))
	aE = aD&207 | 32
	*(*uint8)(unsafe.Add(a, uint32(c)+153)) = uint8(aE)
	g = g - 20
	goto e
K:
	switch t {
	case 0, 1:
	case 2:
		goto U
	case 3, 4, 5:
		goto T
	case 6:
		goto N
	case 7:
		goto Q
	case 8:
		goto M
	default:
		u = f
		goto f
	}
g:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+153)))
	aC = aB | 32
	*(*uint8)(unsafe.Add(a, uint32(c)+153)) = uint8(aC)
	goto L
U:
	ay = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if ay == 0 {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+153)))
	aA = az & 239
	*(*uint8)(unsafe.Add(a, uint32(c)+153)) = uint8(aA)
	goto g
R:
	K = J
	goto S
O:
	N = L
	goto P
n:
	if v != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+72))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(S)+380))
	x = base.B2i32(uint32(aH) <= uint32(R))
	d = S
	e = R
	goto o
p:
	if x != 0 {
		goto V
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(aJ) <= uint32(e) {
		goto W
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(e) < uint32(aL)) {
		aM = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = aM
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = e
		goto a
	}
V:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+552))
	q = base.B2i32(aN == 0)
	goto q
W:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = e
	goto a
r:
	T = aO
	goto s
t:
	aP = m.G1
	U = 0
	if base.B2i32(aP == U)|base.B2i32(n == U) != 0 {
		goto X
	}
Y:
	aR = m.G1
	if aR == 0 {
		goto a
	}
	goto u
X:
	m.StepsLeft = b - 1
	Fn2247(m, d, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		A = q
		B = d
		C = 0
		goto b
	}
	goto Y
v:
	if e == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[30]))
	r = base.B2i32(aT == 0)
	goto w
x:
	if r != 0 {
		Y = r
		Z = d
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, _consts[28]))
	s = aV
	goto y
z:
	m.StepsLeft = b - 1
	aX = m.T0[s].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	V = 1
	aY = m.G1
	if aY == V {
		A = s
		B = d
		C = V
		goto b
	}
	y = aX
	goto A
B:
	a0 = 28480488
	a1 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = a1 - y
	a2 = 28480524
	a3 = *(*int32)(unsafe.Add(a, _consts[32]))
	W = a3 - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = W
	X = W
	goto C
E:
	a5 = *(*int32)(unsafe.Add(a, _consts[33]))
	z = a5
	goto F
G:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		A = z
		B = Z
		C = 2
		goto b
	}
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = 0
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	goto J
}
func Fn2816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aE, aF, aG, aH, aI, d, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, n, A, o, W, X, Y, Z, aa, ab, ac, ad, aU, aV, aW int32
	var aX, aY, aZ, a0, r, a1, a2, ae, af, ag, ah, ai, a3, aj, ak, al int32
	var a4, am, B, b, an, ao, ap, k, s, C, aq, p, j, ar, D, E int32
	var a5, F, a6, a7, as, t, g, h, l, a8, G, a9, ba, bb, bc, at int32
	var H, u, bd, v, be, au, bf, bg, I, bh, av, bi, q, J, bj, bk int32
	var K, bl, w, aw, ax, x, L, bm, N, y, z, bn, ay, bo, bp, O int32
	var az, aA, aB, aC, bq, aD, P, br, bs, bt, i, bu, Q, R, S, T int32
	var U, V, bv, bw, bx, by, bz, bA, e, bB, bC, bD int32
	f = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	n = l0
	A = l1
	o = l2
	W = f
	X = f
	Y = f
	Z = f
	aa = f
	ab = f
	ac = f
	ad = f
d:
	aU = m.G1
	if aU == 2 {
		goto e
	}
	r = f
f:
	a1 = m.G1
	if a1 == 0 {
		goto g
	}
	am = n
	B = W
	b = X
	an = Y
	ao = f
	ap = Z
	k = aa
	s = ab
	C = ad
h:
	aq = am
	p = A
	j = an
	ar = ao
	D = ap
	E = ac
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	t = aq
	g = j
	h = D
	l = E
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	H = t
	u = p
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	v = H
o:
	be = m.G1
	au = 0
	if base.B2i32(be == au)|base.B2i32(r == au) != 0 {
		goto p
	}
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	I = v
s:
	bh = m.G1
	if bh == 0 {
		goto t
	}
	q = I
	J = u
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	ax = q
	x = g
	L = h
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	y = ax
	z = J
y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(r == 1) != 0 {
		goto z
	}
A:
	bp = m.G1
	if bp == 0 {
		goto B
	}
	O = y
	az = z
	aA = x
	aB = L
	aC = l
C:
	bq = m.G1
	if bq == 0 {
		goto D
	}
	P = az
E:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(r == 2) != 0 {
		goto F
	}
G:
	bt = m.G1
	if bt == 0 {
		goto H
	}
I:
	i = P
a:
	bu = m.G1
	if bu == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 44
	aI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	n = aJ
	A = aK
	o = aL
	W = aT
	X = aM
	Y = aN
	Z = aO
	aa = aP
	ab = aQ
	ac = aR
	ad = aS
	goto d
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = V
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = B
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 44
	m.StepsLeft = c
	return 0
e:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	r = a0
	goto f
g:
	a2 = m.G0
	ae = a2 - 48
	m.G0 = ae
	af = *(*int32)(unsafe.Add(a, uint32(n)+56))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	ah = ag + 1
	ai = af + ah
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = a3 << 8
	ak = *(*int32)(unsafe.Add(a, uint32(n)+52))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	am = ak
	B = al
	b = ae
	an = aj | a4
	ao = ah
	ap = aj
	k = af
	s = al - A
	C = ag
	goto h
j:
	if s < j {
		O = j
		az = p
		aA = j
		aB = D
		aC = E
		goto C
	}
	F = j + k
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	as = a6<<8 | a7 - p
	t = j
	g = F
	h = as
	l = base.B2i32(as < 0)
	goto k
l:
	if l != 0 {
		q = t
		J = p
		goto u
	}
	if !(uint32(h) <= 3) {
		at = t + h
		H = at
		u = base.B2i32(uint32(at) <= uint32(s))
		goto m
	}
	G = k + C
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+7)))
	if 57 < uint32(a9) {
		i = 0
		goto a
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(ar+k))) = uint16(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(G)+7)))
	bc = h + bb
	*(*uint8)(unsafe.Add(a, uint32(G)+7)) = uint8(bc)
	i = g
	goto a
n:
	if u != 0 {
		I = H
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25337407
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75936
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25227845
	v = b + 16
	goto o
p:
	m.StepsLeft = c - 1
	Fn2241(m, 11, 25302986, v)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		Q = v
		R = u
		S = g
		T = h
		U = l
		V = 0
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = 11
	i = 0
	goto a
t:
	av = 8
	bi = h<<(uint(av)%32) | int32(uint32(h&65280)>>(uint(av)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(bi)
	i = I + k
	goto a
v:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	K = bk << 8
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	w = K | bl
	aw = base.B2i32(uint32(q) < uint32(w))
	if uint32(q) < uint32(w) {
		aq = aw
		p = J
		j = w
		ar = q
		D = K
		E = l
		goto i
	}
	ax = aw
	x = w
	L = K
	goto w
x:
	N = 0
	if x == N {
		i = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25337407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 75951
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25227845
	y = b + 32
	z = N
	goto y
z:
	m.StepsLeft = c - 1
	Fn2241(m, 11, 25302986, y)
	a = m.M
	c = m.StepsLeft
	ay = 1
	bo = m.G1
	if bo == ay {
		Q = y
		R = z
		S = x
		T = L
		U = l
		V = ay
		goto b
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(o))) = 11
	i = z
	goto a
D:
	aD = 0
	if O <= B-4 {
		i = aD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25337407
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 75958
	*(*int32)(unsafe.Add(a, uint32(b))) = 25227845
	P = aD
	goto E
F:
	m.StepsLeft = c - 1
	Fn2241(m, 11, 25302986, b)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		Q = O
		R = P
		S = aA
		T = aB
		U = aC
		V = 2
		goto b
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(o))) = 11
	goto I
J:
	m.G0 = b + 48
	m.StepsLeft = c
	return i
}
func Fn2856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var x, aw, ax, ay, az, aA, h, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var y, q, i, z, g, A, V, W, X, aK, aL, aM, aN, aO, aP, aQ int32
	var s, aR, aS, Y, Z, I, j, B, aT, J, aa, aU, aV, r, t, C int32
	var aW, ab, aX, ac, aY, aZ, a0, a1, ad, a2, K, a3, u, o, L, a4 int32
	var a5, l, a6, b, d, ae, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var af, bh, ag, bi, bj, bk, bl, ah, ai, aj, bm, N, bn, bo, p, bp int32
	var n, bq, c, e, ak, br, bs, bt, bu, bv, bw, bx, by, bz, bA, al int32
	var bB, am, bC, bD, bE, bF, an, ao, ap, bG, O, bH, P, bI, bJ, bK int32
	var bL, aq, bM, bN, bO, bP, bQ, v, w, Q, bR, ar, bS, bT, bU, bV int32
	var as, bW, bX, at, D, bY, E, F, G, H, bZ, b0, b1, b2, b3, b4 int32
	var k, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int64
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, R, au, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, S, av, c5 int64
	var T, U float64
	x = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	y = l0
	q = l1
	i = l2
	z = l3
	g = l4
	A = l5
	V = x
	W = x
	X = x
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	s = x
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	I = V
	j = W
	B = X
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	r = y
	t = I
	C = B
l:
	aW = m.G1
	if t != 0 {
		goto m
	}
	ab = 1
n:
	if ab != 0 {
		goto o
	}
p:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(s == 1) != 0 {
		goto q
	}
	K = t
r:
	a3 = m.G1
	if a3 == 0 {
		D = K
		goto d
	}
	u = r
	o = K
	L = C
s:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	v = u
	w = o
	Q = L
u:
	bR = m.G1
	if w != 0 {
		goto v
	}
	ar = 1
w:
	if ar != 0 {
		goto x
	}
y:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(s == 3) != 0 {
		goto z
	}
	at = w
A:
	D = at
d:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 36
	aA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = aB
	q = aJ
	i = aC
	z = aD
	g = aE
	A = aF
	V = aG
	W = aH
	X = aI
	goto f
c:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = H
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = G
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 36
	m.StepsLeft = f
	return 0
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	s = aQ
	goto h
i:
	aS = m.G0
	Y = aS - 48
	m.G0 = Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	I = Z
	j = Y
	B = base.B2i32(Z == 6)
	goto j
k:
	if B == 0 {
		goto C
	}
	aa = B
D:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = *(*int32)(unsafe.Add(a, uint32(y)+16))
	r = aV
	t = aU
	C = aa
	goto l
C:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if J != 6 {
		u = y
		o = I
		L = J
		goto s
	}
	aa = J
	goto D
m:
	ab = aW
	goto n
o:
	aX = m.G1
	ac = 0
	if base.B2i32(aX == ac)|base.B2i32(s == ac) != 0 {
		goto E
	}
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
H:
	goto p
E:
	m.StepsLeft = f - 1
	Fn2782(m, A, g, r)
	a = m.M
	f = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		E = r
		F = t
		G = C
		H = 0
		goto c
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto H
q:
	m.StepsLeft = f - 1
	a1 = Fn2766(m, z, i, r, 0)
	a = m.M
	f = m.StepsLeft
	ad = 1
	a2 = m.G1
	if a2 == ad {
		E = r
		F = t
		G = C
		H = ad
		goto c
	}
	K = a1
	goto r
t:
	if o == 7 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	b = a6 + i
	d = j + 8
	switch o {
	case 0, 11:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	case 8, 9:
		goto R
	case 10:
		goto S
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	N = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = int32(uint32(o-12) >> (uint(N) % 32))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(o&N<<(uint(N)%32))+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bn)
a:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cB = *(*int64)(unsafe.Add(a, uint32(j)+8))
	p = bo
	T = base.F64_convert_i64_s(cB)
T:
	if p == 7 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = bq + g
	e = j + 8
	switch p {
	case 0, 11:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8, 9:
		goto ad
	case 10:
		goto ae
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	O = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = int32(uint32(p-12) >> (uint(O) % 32))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(p&O<<(uint(O)%32))+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bH)
b:
	c5 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	U = base.F64_convert_i64_s(c5)
af:
	if base.F64_lt(T, U) != 0 {
		goto ag
	}
	if base.F64_gt(T, U) == 0 {
		goto ah
	}
	P = 1
ai:
	bI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if bL != 0 {
		goto aj
	}
	aq = P
ak:
	D = aq
	goto d
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+28))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN)+6)))
	if uint32(bO) < 2 {
		D = 0
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = bQ
	w = bP
	Q = p
	goto u
I:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	l = a5 + i
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(l))))
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	p = L
	T = base.F64_reinterpret_i64(b9 + (b8<<48 | ca<<56 | cb<<40 | cc<<32 | cd<<24 | ce<<16 | cf<<8))
	goto T
R:
	bm = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bm)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(o - 8)
	goto a
Q:
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(b))))
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	R = ct + (cu<<48 | cv<<56 | cw<<40 | cx<<32 | cy<<24 | cz<<16 | cA<<8)
	*(*int64)(unsafe.Add(a, uint32(d))) = R
	ah = 8
	if R&4503599627370495 != 0 {
		goto al
	}
	ai = ah
am:
	au = 9218868437227405312
	if R&au != au {
		goto an
	}
	aj = ai
ao:
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(aj)
	goto a
P:
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	co = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(b))))
	bl = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(d))) = cl + (cr<<48 | cs<<56 | cq<<40 | cp<<32 | co<<24 | cn<<16 | cm<<8)
	goto a
O:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bj = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bk = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bk)
	*(*int64)(unsafe.Add(a, uint32(d))) = ch | (cj<<16 | ck<<24 | ci<<8) | base.I64_extend_i32_u(bi|bj<<8)<<32
	goto a
N:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	bh = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bh)
	ag = 16711935
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(base.I32_rotr(af, int32(24))&ag | base.I32_rotr(af&ag, int32(8)))
	goto a
M:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bf = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	bg = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bg)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(bd | (be<<8 | bf<<16))
	goto a
L:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	bc = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bc)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_s(ba | bb<<8)
	goto a
K:
	cg = int64(*(*int8)(unsafe.Add(a, uint32(b))))
	a9 = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(a9)
	*(*int64)(unsafe.Add(a, uint32(d))) = cg
	goto a
J:
	a8 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(a8)
	goto a
S:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	a7 = 1025
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	goto a
al:
	ai = 1
	goto am
an:
	aj = ah
	goto ao
U:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = bp + g
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(n)+7)))
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	U = base.F64_reinterpret_i64(cD + (cC<<48 | cE<<56 | cF<<40 | cG<<32 | cH<<24 | cI<<16 | cJ<<8))
	goto af
ad:
	bG = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bG)
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(p - 8)
	goto b
ac:
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	S = cX + (cY<<48 | cZ<<56 | c0<<40 | c1<<32 | c2<<24 | c3<<16 | c4<<8)
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	an = 8
	if S&4503599627370495 != 0 {
		goto ap
	}
	ao = an
aq:
	av = 9218868437227405312
	if S&av != av {
		goto ar
	}
	ap = ao
as:
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(ap)
	goto b
ab:
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	bF = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bF)
	*(*int64)(unsafe.Add(a, uint32(e))) = cP + (cV<<48 | cW<<56 | cU<<40 | cT<<32 | cS<<24 | cR<<16 | cQ<<8)
	goto b
aa:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bE = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bE)
	*(*int64)(unsafe.Add(a, uint32(e))) = cL | (cN<<16 | cO<<24 | cM<<8) | base.I64_extend_i32_u(bC|bD<<8)<<32
	goto b
Z:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bB)
	am = 16711935
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_s(base.I32_rotr(al, int32(24))&am | base.I32_rotr(al&am, int32(8)))
	goto b
Y:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bz = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	bA = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bA)
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_s(bx | (by<<8 | bz<<16))
	goto b
X:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bv = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	bw = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_s(bu | bv<<8)
	goto b
W:
	cK = int64(*(*int8)(unsafe.Add(a, uint32(c))))
	bt = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bt)
	*(*int64)(unsafe.Add(a, uint32(e))) = cK
	goto b
V:
	bs = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bs)
	goto b
ae:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	br = 1025
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	goto b
ap:
	ao = 1
	goto aq
ar:
	ap = an
	goto as
ag:
	P = -1
	goto ai
aj:
	aq = 0 - P
	goto ak
v:
	ar = bR
	goto w
x:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(s == 2) != 0 {
		goto at
	}
au:
	bU = m.G1
	if bU == 0 {
		goto av
	}
aw:
	goto y
at:
	m.StepsLeft = f - 1
	Fn2782(m, A, g, v)
	a = m.M
	f = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		E = v
		F = w
		G = Q
		H = 2
		goto c
	}
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto aw
z:
	as = 1
	m.StepsLeft = f - 1
	bW = Fn2766(m, z, i, v, as)
	a = m.M
	f = m.StepsLeft
	bX = m.G1
	if bX == as {
		E = v
		F = w
		G = Q
		H = 3
		goto c
	}
	at = bW
	goto A
B:
	m.G0 = j + 48
	m.StepsLeft = f
	return D
}
func Fn3009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, af, ag, ah, ai, aj, g, ak, al, am, an, ao, ap, h, p, i int32
	var S, T, U, aq, ar, as, at, au, av, aw, j, ax, ay, V, F, q int32
	var az, G, x, H, aA, y, z, aB, W, aC, aD, I, aE, aF, A, aG int32
	var aH, X, aI, d, aJ, aK, aL, Y, aM, Z, e, f, aa, J, aN, aO int32
	var B, aP, aQ, aR, b, aS, C, aT, ab, aU, K, aV, ac, ad, D, aW int32
	var L, N, O, aX, aY, aZ, E, ae, a0, P, a1, Q, R, a2, a3, k int32
	var a4, r, s, t, u, v, a5, a6, a7, a8, a9, ba, l, bb, bc, bd int32
	var n, o int64
	w = 0
	af = m.G1
	if af == 2 {
		goto d
	}
	h = l0
	p = l1
	i = l2
	S = w
	T = w
	U = w
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	j = w
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	F = S
	q = U
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	y = F
	z = T
k:
	aB = m.G1
	W = 0
	if base.B2i32(aB == W)|base.B2i32(j == W) != 0 {
		goto l
	}
	I = i
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	A = h
o:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	d = y
q:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	e = A
	f = I
	aa = d
	J = z
s:
	aN = m.G1
	if aN == 0 {
		goto t
	}
	B = aa
u:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	b = B
w:
	aS = m.G1
	if aS != 0 {
		goto x
	}
	C = base.B2i32(b == 0)
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	N = f
	O = C
A:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	aZ = m.G1
	if aZ == 0 {
		k = b
		goto a
	}
	E = N
	ae = O
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	Q = e
	R = b
F:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
H:
	k = R
a:
	a4 = m.G1
	if a4 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 24
	aj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ak
	p = ap
	i = al
	S = am
	T = an
	U = ao
	goto e
b:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = v
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = q
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 24
	m.StepsLeft = c
	return 0
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	j = aw
	goto g
h:
	ay = m.G0
	V = ay - 16
	m.G0 = V
	F = i
	q = V
	goto i
j:
	G = F
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if 2 <= uint32(x-173) {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(G)+12))
	G = aA
	goto J
L:
	y = H
	z = x
	goto k
K:
	H = x - 118
	switch H {
	case 0, 36, 37, 38:
	default:
		e = h
		f = i
		aa = H
		J = x
		goto s
	}
	goto L
l:
	m.StepsLeft = c - 1
	aC = Fn3104(m, h, 1486, i)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		r = h
		s = i
		t = y
		u = z
		v = 0
		goto b
	}
	I = aC
	goto m
n:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	A = aF
	goto o
p:
	m.StepsLeft = c - 1
	aH = Fn2272(m, A, 52)
	a = m.M
	c = m.StepsLeft
	X = 1
	aI = m.G1
	if aI == X {
		r = A
		s = I
		t = y
		u = z
		v = X
		goto b
	}
	d = aH
	goto q
r:
	if d == 0 {
		goto M
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n
	aK = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(aK)
	aL = 156
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aL)
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	aM = base.B2i32(p == 52)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aM
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(Y)
	if p == 52 {
		goto N
	}
	Z = 545261568
O:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	k = d
	goto a
M:
	k = 0
	goto a
N:
	Z = 276826112
	goto O
t:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	B = aO
	goto u
v:
	m.StepsLeft = c - 1
	aQ = Fn2272(m, B, 52)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		r = e
		s = f
		t = B
		u = J
		v = 2
		goto b
	}
	b = aQ
	goto w
x:
	C = J
	goto y
z:
	if C != 0 {
		E = f
		ae = C
		goto D
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	aU = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(aU)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	K = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	if f == ab {
		D = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV & 4194824
	ac = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ac <= 0 {
		D = K
		goto c
	}
	ad = ac + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	D = ad
c:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(aW)+140))
	if D <= L {
		k = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	N = L
	O = D
	goto A
B:
	m.StepsLeft = c - 1
	Fn2316(m, e, 25360222, q)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		r = e
		s = N
		t = b
		u = O
		v = 3
		goto b
	}
	goto C
E:
	P = 0
	if E == P {
		k = P
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = a1
	R = P
	goto F
G:
	m.StepsLeft = c - 1
	Fn2248(m, Q, E)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		r = Q
		s = E
		t = R
		u = ae
		v = 4
		goto b
	}
	goto H
I:
	m.G0 = q + 16
	m.StepsLeft = c
	return k
}
func Fn3205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, az, aA, aB, aC, aD, c, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, d, u, j, v, w, o, n, R, S, T, U, aP, aQ, aR int32
	var aS, aT, aU, aV, V, aW, aX, W, X, Y, Z, x, y, e, aa, p int32
	var ab, aY, aZ, q, g, a0, a1, ac, z, A, ad, ae, af, B, a2, C int32
	var a3, D, E, F, ag, a4, a5, ah, ai, G, a6, aj, ak, al, am, H int32
	var I, a7, k, an, a8, ao, a9, J, ba, ap, K, bb, bc, L, aq, N int32
	var O, P, bd, ar, be, bf, as, bg, at, au, r, s, bh, Q, t, bi int32
	var av, aw, ax, i, h, bj, ay, bk, bl, bm, bn, bo, bp, bq, f, br int32
	var bs, bt int32
	l = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	d = l0
	u = l1
	j = l2
	v = l3
	w = l4
	o = l5
	n = l6
	R = l
	S = l
	T = l
	U = l
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	V = l
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	Y = R
	Z = S
	x = T
	y = U
j:
	e = u
	aa = v
	p = Y
	ab = Z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = m.G1
	if aY == 0 {
		goto l
	}
	q = aa
	g = ab
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	H = q
	I = p
o:
	a7 = m.G1
	if a7|H == 0 {
		goto p
	}
	O = H
	P = I
q:
	bd = m.G1
	ar = 0
	if base.B2i32(bd == ar)|base.B2i32(V == ar) != 0 {
		goto r
	}
	as = P
s:
	bg = m.G1
	if bg == 0 {
		goto t
	}
	au = O
u:
	r = au
	s = as
v:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	Q = r
	t = s
c:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	aw = Q
	ax = t
y:
	i = aw
	h = ax
a:
	bj = m.G1
	if bj == 0 {
		goto z
	}
A:
	bk = m.G1
	if bk == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 44
	aD = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = aE
	u = aO
	j = aF
	v = aG
	w = aH
	o = aI
	n = aJ
	R = aK
	S = aL
	T = aM
	U = aN
	goto f
C:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 44
	m.StepsLeft = b
	return 0
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	V = aV
	goto h
i:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+43)))
	W = base.B2i32(aX != 2)
	if W == 0 {
		goto D
	}
	if u == 0 {
		goto E
	}
	if j != 0 {
		goto F
	}
	X = 129
G:
	Y = 0
	Z = W
	x = X
	y = v << 2
	goto j
D:
	m.StepsLeft = b
	return -1
E:
	m.StepsLeft = b
	return 0
F:
	X = 130
	goto G
l:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	q = base.B2i32(x == aZ)
	g = p
	goto m
n:
	if q == 0 {
		i = q
		h = p
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	ac = w & a1
	if ac == 0 {
		goto H
	}
	if j == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if z == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = 0
	ae = base.B2i32(ad < A)
	if ae == ad {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	B = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < af {
		goto K
	}
L:
	G = B + 1
	a6 = base.B2i32(A != G)
	if A != G {
		B = G
		goto J
	}
	i = a6
	h = g
	goto a
H:
	i = ac
	h = g
	goto a
b:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if aj != 0 {
		i = aj
		h = -1
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ak != 0 {
		goto M
	}
	al = d
N:
	am = *(*int32)(unsafe.Add(a, uint32(al)+120))
	H = base.B2i32(am == 0)
	I = am
	goto o
I:
	i = ae
	h = g
	goto a
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(B<<4+j)+12))
	C = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z+4+C<<2)))
	D = a2
	E = a3
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if F == ag {
		goto Q
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[35]))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[35]))))
	if a4 != a5 {
		goto R
	}
S:
	ah = 1
	D = D + ah
	E = E + ah
	goto P
R:
	ai = C + 1
	if af != ai {
		C = ai
		goto O
	}
	goto L
Q:
	if F != 0 {
		goto S
	}
	goto b
M:
	al = ak
	goto N
p:
	k = I
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	a8 = base.B2i32(an != e)
	if an != e {
		aq = a8
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a9 = base.B2i32(n != ao)
	if n != ao {
		aq = a9
		goto d
	}
	if d == 0 {
		Q = d
		t = k
		goto c
	}
	J = d
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)+128))
	if e == ba {
		goto V
	}
W:
	L = *(*int32)(unsafe.Add(a, uint32(J)+164))
	if L != 0 {
		J = L
		goto U
	}
	r = L
	s = k
	goto v
X:
	O = aq
	P = N
	goto q
d:
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if N != 0 {
		k = N
		goto T
	}
	goto X
V:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ap != 0 {
		goto Y
	}
	K = d
Z:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(K)+27)))
	bc = bb | 2
	*(*uint16)(unsafe.Add(a, uint32(K)+27)) = uint16(bc)
	goto W
Y:
	K = ap
	goto Z
r:
	m.StepsLeft = b - 1
	be = Fn3446(m, d, e, o, n)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto C
	}
	as = be
	goto s
t:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(at)+68)) = -1
	au = at
	goto u
w:
	if s != 0 {
		Q = r
		t = s
		goto c
	}
	i = r
	h = g
	goto a
x:
	av = *(*int32)(unsafe.Add(a, uint32(t+y)+16))
	aw = av
	ax = g | av
	goto y
z:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ay != 0 {
		e = ay
		aa = i
		p = h
		ab = g
		goto k
	}
	goto A
B:
	m.StepsLeft = b
	return h
}
func Fn3237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, at, au, av, aw, ax, d, ay, az, aA, aB, aC, aD, b, g, h int32
	var O, P, F, aE, aF, aG, aH, aI, aJ, aK, i, aL, Q, aM, j, e int32
	var aN, R, aO, S, T, U, aP, aQ, G, aR, V, aS, W, t, X, Y int32
	var Z, aa, aT, H, aU, k, u, l, aV, ab, aW, v, aX, aY, I, aZ int32
	var w, a0, ac, a1, n, ad, x, ae, a2, af, a3, y, o, a4, ag, a5 int32
	var J, a6, a7, K, a8, z, a9, ah, p, ba, ai, aj, ak, L, bb, N int32
	var bc, bd, al, be, A, am, an, bf, ao, bg, bh, ap, bi, aq, bj, bk int32
	var q, bl, bm, bn, bo, bp, ar, r, bq, br, bs, bt, bu, B, C, D int32
	var E, bv, bw, bx, by, bz, bA, f, bB, bC, bD int32
	var as int64
	s = 0
	at = m.G1
	if at == 2 {
		goto d
	}
	b = l0
	g = l1
	h = l2
	O = s
	P = s
	F = s
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	i = s
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	j = O
	e = P
i:
	aN = m.G1
	if j != 0 {
		goto j
	}
	R = 1
k:
	if R != 0 {
		goto l
	}
	V = j
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	X = V
	Y = e
o:
	Z = X
	aa = Y
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
	k = Z
	u = aa
	l = F
r:
	aV = m.G1
	if l != 0 {
		goto s
	}
	ab = 1
t:
	if ab != 0 {
		goto u
	}
	w = u
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	ad = l
x:
	x = w
	ae = ad
y:
	a2 = m.G1
	if a2 == 0 {
		goto z
	}
	y = k
	o = ae
A:
	a4 = m.G1
	if o != 0 {
		goto B
	}
	ag = 1
C:
	if ag != 0 {
		goto D
	}
	z = y
E:
	a9 = m.G1
	if a9 == 0 {
		goto F
	}
	ai = z
	aj = o
G:
	ak = ai
	L = aj
H:
	bb = m.G1
	if bb != 0 {
		goto I
	}
	N = base.B2i32(h < 0)
J:
	bc = m.G1
	bd = m.G1
	if bd != 0 {
		goto K
	}
	if N != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	A = al
	am = base.B2i32(al < be)
L:
	if am != 0 {
		goto M
	}
	an = 1
N:
	if an != 0 {
		goto O
	}
	aq = g
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
c:
	bl = m.G1
	if bl == 0 {
		goto R
	}
a:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = ay
	g = aD
	h = az
	O = aA
	P = aB
	F = aC
	goto e
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = E
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 24
	m.StepsLeft = c
	return 0
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	i = aK
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	j = base.B2i32(Q < aM)
	e = Q
	goto i
j:
	R = aN
	goto k
l:
	aO = m.G1
	S = 0
	if base.B2i32(aO == S)|base.B2i32(i == S) != 0 {
		goto T
	}
	G = j
U:
	aR = m.G1
	if aR == 0 {
		Z = G
		aa = e
		goto p
	}
	V = G
	goto m
T:
	T = 1
	U = 0
	m.StepsLeft = c - 1
	aP = Fn2487(m, b, 85, 3, T, U)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == T {
		B = j
		C = e
		D = F
		E = U
		goto b
	}
	G = aP
	goto U
n:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = W + e*20
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(t))) = 12884901973
	X = W
	Y = t
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	k = H + 2
	u = H
	l = base.B2i32(H < aU)
	goto r
s:
	ab = aV
	goto t
u:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(i == 1) != 0 {
		goto V
	}
	I = u
W:
	aZ = m.G1
	if aZ == 0 {
		x = I
		ae = l
		goto y
	}
	w = I
	goto v
V:
	v = 1
	m.StepsLeft = c - 1
	aX = Fn2487(m, b, 60, v, k, v)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == v {
		B = k
		C = u
		D = l
		E = v
		goto b
	}
	I = aX
	goto W
w:
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w + ac
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = a1 + w*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967356
	ad = n
	goto x
z:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	y = af
	o = base.B2i32(af < a3)
	goto A
B:
	ag = a4
	goto C
D:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 2) != 0 {
		goto X
	}
	K = y
Y:
	a8 = m.G1
	if a8 == 0 {
		ak = K
		L = o
		goto H
	}
	z = K
	goto E
X:
	J = 0
	m.StepsLeft = c - 1
	a6 = Fn2487(m, b, 71, J, J, J)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = y
		C = x
		D = o
		E = 2
		goto b
	}
	K = a6
	goto Y
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = ah + z*20
	as = 0
	*(*int64)(unsafe.Add(a, uint32(p)+1)) = as
	ba = 71
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(p)+9)) = as
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	ai = p
	aj = ah
	goto G
I:
	N = ak
	goto J
K:
	A = N
	am = L
	goto L
M:
	an = bc
	goto N
O:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(i == 3) != 0 {
		goto Z
	}
	ap = g
aa:
	bi = m.G1
	if bi == 0 {
		goto c
	}
	aq = ap
	goto P
Z:
	ao = 3
	m.StepsLeft = c - 1
	bg = Fn2487(m, b, 95, g, h, ao)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		B = A
		C = x
		D = L
		E = ao
		goto b
	}
	ap = bg
	goto aa
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A + 1
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = bk + A*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(q))) = 95
	goto c
R:
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+83)))
	if bn == 0 {
		goto ab
	}
	r = 28480904
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bq != 3 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if br != 95 {
		goto a
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	bt = bs | 128
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bt)
	goto a
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ar = 20
	r = bo + bp*ar - ar
	goto ac
S:
	m.StepsLeft = c
	return x
}
func Fn3301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, ax, ay, az, aA, aB, l, aC, aD, aE, aF, aG, aH, aI, n, C int32
	var g, o, Q, R, S, aJ, aK, aL, aM, aN, aO, aP, s, aQ, Z, aR int32
	var aS, T, aT, aU, U, aa, d, e, ab, ac, aV, aW, c, f, aX, ad int32
	var aY, V, ae, aZ, D, E, t, a0, W, a1, a2, F, a3, af, a4, u int32
	var v, G, a5, ag, a6, a7, H, a8, ah, ai, aj, ak, a9, al, w, am int32
	var I, ba, bb, J, bc, bd, be, K, bf, bg, L, N, X, bh, an, ao int32
	var ap, aq, ar, p, h, q, bi, as, at, au, bj, av, i, j, k, bk int32
	var bl, O, bm, bn, bo, Y, bp, aw, bq, br, x, y, z, A, B, bs int32
	var bt, bu, bv, bw, bx, r, by, bz, bA int32
	P = 0
	ax = m.G1
	if ax == 2 {
		goto d
	}
	n = l0
	C = l1
	g = l2
	o = l3
	Q = l4
	R = P
	S = P
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	s = P
g:
	aQ = m.G1
	Z = 0
	if base.B2i32(aQ == Z)|base.B2i32(s == Z) != 0 {
		goto h
	}
	T = R
i:
	aT = m.G1
	aU = m.G1
	if aU != 0 {
		goto j
	}
	U = base.B2i32(T == 0)
k:
	if U != 0 {
		goto l
	}
	aa = 1
m:
	if aa != 0 {
		goto n
	}
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = aC
	C = aI
	g = aD
	o = aE
	Q = aF
	R = aG
	S = aH
	goto e
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = B
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = A
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 28
	m.StepsLeft = b
	return 0
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	s = aP
	goto g
h:
	m.StepsLeft = b - 1
	aR = Fn3288(m, n, C, g, o)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		x = C
		y = Q
		z = R
		A = S
		B = 0
		goto c
	}
	T = aR
	goto i
j:
	U = T
	goto k
l:
	aa = aT
	goto m
n:
	d = C
	e = Q
	ab = U
	ac = S
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto r
	}
	c = ab
	f = ac
s:
	aX = m.G1
	if aX == 0 {
		goto t
	}
	D = e
	E = c
	t = f
u:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
	F = D
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
	u = F
	v = E
	G = t
y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(s == 2) != 0 {
		goto z
	}
	H = G
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	ai = u
	aj = v
	ak = H
C:
	a9 = m.G1
	if a9 != 0 {
		goto D
	}
	al = 1
E:
	w = al
	am = aj
	I = ak
F:
	ba = m.G1
	if ba == 0 {
		goto G
	}
	J = am
H:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(s == 3) != 0 {
		goto I
	}
	K = J
J:
	bf = m.G1
	if bf == 0 {
		goto K
	}
	L = w
	N = K
	X = I
L:
	bh = m.G1
	if bh == 0 {
		goto M
	}
	aq = L
	ar = X
N:
	p = aq
	h = N
	q = ar
a:
	bi = m.G1
	if bi == 0 {
		goto O
	}
	as = p
	at = h
	au = q
P:
	bj = m.G1
	if bj != 0 {
		goto Q
	}
	av = 1
R:
	i = av
	j = at
	k = au
b:
	bk = m.G1
	if bk == 0 {
		goto S
	}
	O = d
T:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(s == 4) != 0 {
		goto U
	}
	Y = j
V:
	bp = m.G1
	if Y != 0 {
		goto W
	}
	aw = 1
X:
	if aw == 0 {
		d = O
		e = i
		ab = Y
		ac = k
		goto q
	}
	goto o
r:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c = 0
	f = aW - 19
	goto s
t:
	switch f {
	case 0, 96:
		as = e
		at = c
		au = f
		goto P
	default:
		p = e
		h = c
		q = f
		goto a
	case 30:
	case 31:
		goto Y
	case 34, 35, 36, 37, 38, 39, 85, 86, 87, 88, 89, 93:
		ai = e
		aj = c
		ak = f
		goto C
	case 84, 90, 91, 92:
		w = e
		am = c
		I = f
		goto F
	case 95, 154, 155, 162:
		i = e
		j = c
		k = f
		goto b
	case 156:
		L = e
		N = c
		X = f
		goto L
	}
	if e != 0 {
		p = e
		h = c
		q = f
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	D = aZ
	E = 1
	t = ae
	goto u
Y:
	if e == 0 {
		goto Z
	}
	ad = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	V = aY & 16
	if V != 0 {
		p = ad
		h = c
		q = V
		goto a
	}
	i = ad
	j = c
	k = V
	goto b
Z:
	i = 1
	j = c
	k = f
	goto b
v:
	W = 1
	m.StepsLeft = b - 1
	a1 = Fn3301(m, n, D, g, o, W)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == W {
		x = d
		y = D
		z = E
		A = t
		B = W
		goto c
	}
	F = a1
	goto w
x:
	if F != 0 {
		p = F
		h = E
		q = t
		goto a
	}
	af = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	u = af
	v = af
	G = a4
	goto y
z:
	ag = 1
	m.StepsLeft = b - 1
	a6 = Fn3301(m, n, G, g, o, ag)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == ag {
		x = d
		y = u
		z = v
		A = G
		B = 2
		goto c
	}
	H = a6
	goto A
B:
	ah = base.B2i32(H == 0)
	if H == 0 {
		i = u
		j = v
		k = ah
		goto b
	}
	p = u
	h = v
	q = ah
	goto a
D:
	al = ai
	goto E
G:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = bb
	goto H
I:
	m.StepsLeft = b - 1
	bd = Fn3301(m, n, J, g, o, w)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		x = d
		y = w
		z = J
		A = I
		B = 3
		goto c
	}
	K = bd
	goto J
K:
	bg = base.B2i32(K == 0)
	if K == 0 {
		i = w
		j = bg
		k = I
		goto b
	}
	m.StepsLeft = b
	return 1
M:
	if L != 0 {
		p = L
		h = N
		q = X
		goto a
	}
	an = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ap = base.B2i32(ao == 45)
	if ao == 45 {
		i = an
		j = N
		k = ap
		goto b
	}
	aq = an
	ar = ap
	goto N
O:
	m.StepsLeft = b
	return h
Q:
	av = as
	goto R
S:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = bl
	goto T
U:
	m.StepsLeft = b - 1
	bn = Fn3288(m, n, O, g, o)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		x = O
		y = i
		z = j
		A = k
		B = 4
		goto c
	}
	Y = bn
	goto V
W:
	aw = bp
	goto X
p:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	m.StepsLeft = b
	return base.B2i32(br != 122)
}
func Fn3302(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, az, aA, aB, aC, aD, v, aE, aF, aG, aH, d, f, X, Y, aI int32
	var aJ, aK, aL, aM, aN, aO, i, aP, Z, aa, j, H, c, aQ, aR, aS int32
	var ab, aT, aU, aV, aW, ac, aX, aY, g, w, aZ, ad, a0, a1, ae, a2 int32
	var a3, I, a4, J, a5, a6, af, a7, ag, a8, x, y, K, a9, L, ba int32
	var bb, N, bc, z, O, P, bd, be, bf, ah, bg, k, l, ai, aj, bh int32
	var ak, n, o, bi, al, bj, bk, bl, am, an, bm, ao, bn, bo, A, Q int32
	var bp, bq, br, bs, bt, bu, R, bv, bw, bx, h, B, C, by, bz, bA int32
	var bB, bC, bD, bE, S, bF, bG, bH, ap, bI, bJ, bK, bL, aq, bM, bN int32
	var ar, bO, as, bP, bQ, bR, bS, bT, bU, T, bV, bW, bX, bY, bZ, U int32
	var D, b0, at, au, b1, av, V, b2, E, b3, aw, W, b4, ax, F, b5 int32
	var ay, e, b6, p, q, r, s, t, b7, b8, b9, ca, cb, cc, G, cd int32
	var ce, cf int32
	_, _ = bI, bN
	u = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	d = l0
	f = l1
	X = u
	Y = u
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	i = u
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	j = X
	H = u
	c = Y
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	ab = H
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	g = f
	w = j
p:
	aZ = m.G1
	ad = 0
	if base.B2i32(aZ == ad)|base.B2i32(i == ad) != 0 {
		goto q
	}
	ae = w
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	J = ae
t:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	ag = d
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	x = ag
	y = g
	K = J
x:
	a9 = m.G1
	if a9 == 0 {
		goto y
	}
	z = y
	O = K
	P = c
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	ah = x
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
	k = ah
	l = z
	ai = O
	aj = P
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	n = ai
	o = aj
F:
	bi = m.G1
	if n != 0 {
		goto G
	}
	al = 1
H:
	if al != 0 {
		goto I
	}
	an = n
J:
	bm = m.G1
	if bm == 0 {
		goto K
	}
	A = l
	Q = an
L:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	bZ = m.G1
	if bZ == 0 {
		goto O
	}
	U = A
	D = o
P:
	b0 = m.G1
	if b0 == 0 {
		goto Q
	}
	ax = D
R:
	F = ax
d:
	b5 = m.G1
	if b5 != 0 {
		goto S
	}
	ay = 0
T:
	e = ay
a:
	b6 = m.G1
	if b6 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d = aE
	f = aF
	X = aG
	Y = aH
	goto h
c:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = t
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = s
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	m.StepsLeft = b
	return 0
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	i = aO
	goto j
k:
	Z = 1
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aa
	H = aa & Z
	c = Z
	goto l
m:
	if H != 0 {
		e = c
		goto a
	}
	if j&2 != 0 {
		goto V
	}
W:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ab = aS - 43
	goto n
V:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if aR != 0 {
		e = c
		goto a
	}
	goto W
o:
	switch ab {
	case 0, 1:
	case 2, 3, 8, 9, 115, 129, 132, 134:
		e = c
		goto a
	default:
		F = c
		goto d
	case 6:
		k = d
		l = f
		ai = j
		aj = c
		goto D
	case 7:
		x = d
		y = f
		K = j
		goto x
	case 10, 11, 12, 13, 14, 15:
		U = f
		D = c
		goto P
	case 125:
		goto X
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ac == 0 {
		e = c
		goto a
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	if aX != 0 {
		e = c
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = aY
	w = ac
	goto p
X:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aU != aV {
		e = c
		goto a
	}
	aW = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(aW)
	m.StepsLeft = b
	return 2
q:
	m.StepsLeft = b - 1
	a0 = Fn2471(m, d, w)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		p = d
		q = g
		r = w
		s = c
		t = 0
		goto c
	}
	ae = a0
	goto r
s:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	if a3 == 0 {
		e = c
		goto a
	}
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(I)
	a4 = base.B2i32(g == I)
	if g == I {
		e = c
		goto a
	}
	J = a4
	goto t
u:
	m.StepsLeft = b - 1
	a6 = Fn2471(m, d, g)
	a = m.M
	b = m.StepsLeft
	af = 1
	a7 = m.G1
	if a7 == af {
		p = d
		q = g
		r = J
		s = c
		t = af
		goto c
	}
	ag = a6
	goto v
w:
	m.StepsLeft = b
	return 1
y:
	if K&4096 != 0 {
		e = c
		goto a
	}
	L = 1
	ba = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb <= 0 {
		e = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bc = base.B2i32(N == 0)
	if N == 0 {
		e = L
		goto a
	}
	z = N
	O = bc
	P = L
	goto z
A:
	m.StepsLeft = b - 1
	be = Fn2471(m, x, z)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		p = x
		q = z
		r = O
		s = P
		t = 2
		goto c
	}
	ah = be
	goto B
C:
	m.StepsLeft = b
	return 1
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = base.B2i32(ak == 0)
	o = ak
	goto F
G:
	al = bi
	goto H
I:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 3) != 0 {
		goto Y
	}
	am = n
Z:
	an = am
	goto J
Y:
	m.StepsLeft = b - 1
	bk = Fn2471(m, k, o)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		p = k
		q = l
		r = n
		s = o
		t = 3
		goto c
	}
	am = bk
	goto Z
K:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	A = bo
	Q = bn
	goto L
M:
	bq = m.G1
	if bq == 2 {
		goto aa
	}
	h = k
	B = Q
	C = A
ab:
	by = m.G1
	if by == 2 {
		goto ac
	}
	S = 0
ad:
	bF = m.G1
	if bF == 0 {
		goto ae
	}
af:
	bH = m.G1
	ap = 0
	if base.B2i32(bH == ap)|base.B2i32(S == ap) != 0 {
		goto ag
	}
ah:
	bK = m.G1
	if bK == 0 {
		goto ai
	}
aj:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(S == 1) != 0 {
		goto ak
	}
b:
	bY = m.G1
	if bY == 1 {
		p = k
		q = A
		r = Q
		s = o
		t = 4
		goto c
	}
	goto N
aa:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 12
	bu = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(R)))
	bw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h = bv
	B = bw
	C = bx
	goto ab
e:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = as
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = C
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	goto b
ac:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	S = bE
	goto ad
ae:
	if B == 0 {
		goto b
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(h)+20)))
	if bG != 0 {
		goto b
	}
	goto af
ag:
	m.StepsLeft = b - 1
	bI = Fn2471(m, h, B)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		as = 0
		goto e
	}
	goto ah
ai:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(h)+20)))
	if bL == 0 {
		goto b
	}
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(aq)
	if C == aq {
		goto b
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	bN = Fn2471(m, h, C)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bO = m.G1
	if bO == ar {
		as = ar
		goto e
	}
	goto b
O:
	m.StepsLeft = b
	return 1
Q:
	at = *(*int32)(unsafe.Add(a, uint32(U)+16))
	au = *(*int32)(unsafe.Add(a, uint32(U)+12))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if b1 != 168 {
		E = D
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)+44))
	if av == 0 {
		E = D
		goto f
	}
	V = 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+43)))
	if b2 == V {
		e = V
		goto a
	}
	E = V
f:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if b3 != 168 {
		F = E
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(at)+44))
	if aw == 0 {
		F = E
		goto d
	}
	W = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+43)))
	if b4 == W {
		e = W
		goto a
	}
	ax = W
	goto R
S:
	ay = F
	goto T
U:
	m.StepsLeft = b
	return e
}
func Fn3666(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, T, U, V, W, X, y, Y, Z, c, z, aa, ab, ac, ad, ae int32
	var af, ag, d, ah, ai, g, aj, A, ak, al, B, am, an, h, ao, ap int32
	var C, aq, D, ar, as, i, at, au, av, E, aw, ax, j, ay, az, aA int32
	var F, aB, aC, k, aD, aE, aF, G, aG, aH, l, aI, aJ, aK, H, aL int32
	var aM, n, aN, aO, aP, I, aQ, aR, o, aS, aT, aU, J, aV, aW, p int32
	var aX, aY, aZ, K, a0, a1, q, a2, a3, a4, L, a5, a6, r, a7, a8 int32
	var a9, N, ba, bb, s, bc, bd, be, O, bf, bg, t, bh, bi, u, bj int32
	var bk, bl, v, bm, bn, bo, bp, bq, P, Q, R, br, bs, w, bt, bu int32
	var e, f, bv, bw, bx, by, bz, bA, S, bB, bC, bD int32
	_, _ = bn, bp
	x = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	c = l0
	z = x
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	d = x
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	g = z
h:
	aj = m.G1
	A = 0
	if base.B2i32(aj == A)|base.B2i32(d == A) != 0 {
		goto i
	}
	B = g
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	h = B
l:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(d == 1) != 0 {
		goto m
	}
	D = h
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	i = D
p:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
	E = i
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	j = E
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
	F = j
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	k = F
x:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
	G = k
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	l = G
B:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 5) != 0 {
		goto C
	}
	H = l
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
	n = H
F:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(d == 6) != 0 {
		goto G
	}
	I = n
H:
	aQ = m.G1
	if aQ == 0 {
		goto I
	}
	o = I
J:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(d == 7) != 0 {
		goto K
	}
	J = o
L:
	aV = m.G1
	if aV == 0 {
		goto M
	}
	p = J
N:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(d == 8) != 0 {
		goto O
	}
	K = p
P:
	a0 = m.G1
	if a0 == 0 {
		goto Q
	}
	q = K
R:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(d == 9) != 0 {
		goto S
	}
	L = q
T:
	a5 = m.G1
	if a5 == 0 {
		goto U
	}
	r = L
V:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(d == 10) != 0 {
		goto W
	}
	N = r
X:
	ba = m.G1
	if ba == 0 {
		goto Y
	}
	s = N
Z:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 11) != 0 {
		goto aa
	}
	O = s
ab:
	bf = m.G1
	if bf == 0 {
		goto ac
	}
	t = O
ad:
	bh = m.G1
	if bh == 0 {
		goto ae
	}
	u = t
af:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 12) != 0 {
		goto ag
	}
	v = u
ah:
	bm = m.G1
	if bm == 0 {
		goto ai
	}
	Q = v
aj:
	R = Q
ak:
	br = m.G1
	if br == 0 {
		goto al
	}
	w = R
am:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(d == 13) != 0 {
		goto an
	}
b:
	m.StepsLeft = b
	return
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = Y
	z = Z
	goto d
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = f
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = e
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	m.StepsLeft = b
	return
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	d = ag
	goto f
g:
	if c == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = ai
	goto h
i:
	m.StepsLeft = b - 1
	ak = Fn2310(m, g)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		e = g
		f = 0
		goto a
	}
	B = ak
	goto j
k:
	an = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h = an
	goto l
m:
	m.StepsLeft = b - 1
	ap = Fn2310(m, h)
	a = m.M
	b = m.StepsLeft
	C = 1
	aq = m.G1
	if aq == C {
		e = h
		f = C
		goto a
	}
	D = ap
	goto n
o:
	as = *(*int32)(unsafe.Add(a, uint32(c)+40))
	i = as
	goto p
q:
	m.StepsLeft = b - 1
	au = Fn2310(m, i)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		e = i
		f = 2
		goto a
	}
	E = au
	goto r
s:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j = ax
	goto t
u:
	m.StepsLeft = b - 1
	az = Fn2310(m, j)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		e = j
		f = 3
		goto a
	}
	F = az
	goto v
w:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k = aC
	goto x
y:
	m.StepsLeft = b - 1
	aE = Fn2310(m, k)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		e = k
		f = 4
		goto a
	}
	G = aE
	goto z
A:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	l = aH
	goto B
C:
	m.StepsLeft = b - 1
	aJ = Fn2310(m, l)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		e = l
		f = 5
		goto a
	}
	H = aJ
	goto D
E:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	n = aM
	goto F
G:
	m.StepsLeft = b - 1
	aO = Fn2310(m, n)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		e = n
		f = 6
		goto a
	}
	I = aO
	goto H
I:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	o = aR
	goto J
K:
	m.StepsLeft = b - 1
	aT = Fn2310(m, o)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		e = o
		f = 7
		goto a
	}
	J = aT
	goto L
M:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	p = aW
	goto N
O:
	m.StepsLeft = b - 1
	aY = Fn2310(m, p)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		e = p
		f = 8
		goto a
	}
	K = aY
	goto P
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	q = a1
	goto R
S:
	m.StepsLeft = b - 1
	a3 = Fn2310(m, q)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		e = q
		f = 9
		goto a
	}
	L = a3
	goto T
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	r = a6
	goto V
W:
	m.StepsLeft = b - 1
	a8 = Fn2310(m, r)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		e = r
		f = 10
		goto a
	}
	N = a8
	goto X
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+76))
	s = bb
	goto Z
aa:
	m.StepsLeft = b - 1
	bd = Fn2310(m, s)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		e = s
		f = 11
		goto a
	}
	O = bd
	goto ab
ac:
	bg = *(*int32)(unsafe.Add(a, _consts[30]))
	t = base.B2i32(bg == 0)
	goto ad
ae:
	if t != 0 {
		R = t
		goto ak
	}
	bi = *(*int32)(unsafe.Add(a, _consts[28]))
	u = bi
	goto af
ag:
	m.StepsLeft = b - 1
	bk = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		e = u
		f = 12
		goto a
	}
	v = bk
	goto ah
ai:
	bn = 28480488
	bo = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = bo - v
	bp = 28480524
	bq = *(*int32)(unsafe.Add(a, _consts[32]))
	P = bq - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = P
	Q = P
	goto aj
al:
	bs = *(*int32)(unsafe.Add(a, _consts[33]))
	w = bs
	goto am
an:
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		e = w
		f = 13
		goto a
	}
	goto b
	goto b
}
func Fn3668(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ag, ah, ai, aj, ak, n, al, am, an, ao, ap, aq, e, P, Q int32
	var R, S, T, ar, as, at, au, av, aw, ax, d, ay, q, o, r, az int32
	var J, s, t, c, j, u, K, aA, U, V, aB, aC, v, aD, aE, w int32
	var aF, aG, x, y, aH, aI, W, aJ, z, aK, X, Y, k, aL, aM, L int32
	var aN, Z, aO, aP, A, aQ, aR, aS, B, aT, aa, ab, aU, aV, C, aW int32
	var aX, aY, aZ, D, a0, a1, a2, a3, E, a4, a5, a6, a7, ac, F, G int32
	var a8, a9, H, ba, bb, bc, N, bd, be, bf, bg, bh, ad, ae, af, bi int32
	var bj, O, bk, bl, I, bm, f, g, h, i, bn, bo, bp, bq, br, bs int32
	var p, bt, bu, bv int32
	var bw, bx int64
	_, _ = be, bg
	l = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	e = l0
	P = l
	Q = l
	R = l
	S = l
	T = l
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	d = l
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	t = P
	c = Q
	j = R
	u = S
	K = T
h:
	aA = m.G1
	U = 0
	if base.B2i32(aA == U)|base.B2i32(d == U) != 0 {
		goto i
	}
	v = t
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	w = v
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	x = w
	y = u
n:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	z = x
p:
	aK = m.G1
	if z != 0 {
		goto q
	}
	X = 1
r:
	if X == 0 {
		I = z
		goto b
	}
	Y = z
	k = y
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	L = Y
u:
	aN = m.G1
	if aN == 0 {
		goto v
	}
	A = L
w:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	B = A
y:
	aT = m.G1
	if B != 0 {
		goto z
	}
	aa = 1
A:
	if aa == 0 {
		I = B
		goto b
	}
	ab = B
B:
	aU = m.G1
	if aU == 0 {
		goto C
	}
	C = ab
D:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
F:
	aY = m.G1
	if aY == 0 {
		goto G
	}
	D = C
H:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
J:
	a2 = m.G1
	if a2 == 0 {
		goto K
	}
	E = D
L:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
N:
	a6 = m.G1
	if a6 == 0 {
		goto O
	}
	F = E
	G = c
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	H = G
R:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
	N = H
T:
	bd = m.G1
	if bd == 0 {
		goto U
	}
	ae = N
V:
	af = ae
W:
	bi = m.G1
	if bi == 0 {
		goto X
	}
	O = af
Y:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(d == 7) != 0 {
		goto Z
	}
aa:
	I = F
b:
	bm = m.G1
	if bm == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = al
	P = aq
	Q = am
	R = an
	S = ao
	T = ap
	goto d
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = i
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = K
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 24
	m.StepsLeft = b
	return 0
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	d = ax
	goto f
g:
	q = m.G0
	o = q + -64
	m.G0 = o
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(q+-12))) = s
	*(*int32)(unsafe.Add(a, uint32(q+-16))) = J
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = J
	t = q + -32
	c = r
	j = o
	u = s
	K = az
	goto h
i:
	V = 0
	m.StepsLeft = b - 1
	aB = Fn3669(m, K, V, 25333342, t)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		f = t
		g = c
		h = u
		i = V
		goto a
	}
	v = aB
	goto j
k:
	if v != 0 {
		I = v
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	w = base.B2i32(aE == 0)
	goto l
m:
	if w != 0 {
		Y = w
		k = u
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bw
	x = aG
	y = j + 16
	goto n
o:
	m.StepsLeft = b - 1
	aI = Fn3669(m, x, 0, 25333446, y)
	a = m.M
	b = m.StepsLeft
	W = 1
	aJ = m.G1
	if aJ == W {
		f = x
		g = c
		h = y
		i = W
		goto a
	}
	z = aI
	goto p
q:
	X = aK
	goto r
t:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	L = base.B2i32(aM == 0)
	goto u
v:
	if L == 0 {
		goto ac
	}
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = bx
	A = aP
	goto w
ac:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aO = base.B2i32(Z == 0)
	if Z == 0 {
		ab = aO
		goto B
	}
	goto ad
x:
	m.StepsLeft = b - 1
	aR = Fn3669(m, A, 0, 25333233, j)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		f = A
		g = c
		h = k
		i = 2
		goto a
	}
	B = aR
	goto y
z:
	aa = aT
	goto A
C:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = aV
	goto D
E:
	m.StepsLeft = b - 1
	Fn3665(m, C)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		f = C
		g = c
		h = k
		i = 3
		goto a
	}
	goto F
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	D = aZ
	goto H
I:
	m.StepsLeft = b - 1
	Fn3666(m, D)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		f = D
		g = c
		h = k
		i = 4
		goto a
	}
	goto J
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = a3
	goto L
M:
	m.StepsLeft = b - 1
	Fn3667(m, E)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		f = E
		g = c
		h = k
		i = 5
		goto a
	}
	goto N
O:
	a7 = *(*int32)(unsafe.Add(a, _consts[30]))
	ac = 0
	F = ac
	G = base.B2i32(a7 == ac)
	goto P
Q:
	if G != 0 {
		af = G
		goto W
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[28]))
	H = a9
	goto R
S:
	m.StepsLeft = b - 1
	bb = m.T0[H].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		f = F
		g = H
		h = k
		i = 6
		goto a
	}
	N = bb
	goto T
U:
	be = 28480488
	bf = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = bf - N
	bg = 28480524
	bh = *(*int32)(unsafe.Add(a, _consts[32]))
	ad = bh - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = ad
	ae = ad
	goto V
X:
	bj = *(*int32)(unsafe.Add(a, _consts[33]))
	O = bj
	goto Y
Z:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		f = F
		g = O
		h = k
		i = 7
		goto a
	}
	goto aa
ab:
	m.G0 = j - -64
	m.StepsLeft = b
	return I
}
func Fn3762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR, aS, aT, l, c int32
	var d, i, aa, F, G, aU, aV, aW, aX, aY, aZ, a0, u, a1, a2, a3 int32
	var v, a4, a5, ab, ac, n, w, ad, a6, a7, x, a8, ae, a9, ba, af int32
	var y, ag, ah, ai, aj, ak, bb, al, am, an, bc, H, h, ao, ap, aq int32
	var ar, as, at, au, j, k, I, o, bd, av, J, aw, K, be, L, z int32
	var A, B, N, ax, bf, ay, az, aA, C, p, O, bg, bh, bi, aB, bj int32
	var e, q, bk, aC, bl, bm, aD, bn, P, bo, aE, aF, bp, bq, br, bs int32
	var D, bt, aG, aH, bu, Q, r, bv, R, bw, s, bx, S, T, U, V int32
	var W, X, by, bz, bA, bB, bC, bD, g, bE, bF, bG int32
	var bH, E, Y, Z int64
	t = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	l = l0
	c = l1
	d = l2
	i = l3
	aa = t
	F = t
	G = t
	E = 0
f:
	aU = m.G1
	if aU == 2 {
		goto g
	}
	u = t
h:
	a1 = m.G1
	if a1 == 0 {
		goto i
	}
	v = aa
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	ab = v
	ac = F
l:
	n = ab
	w = ac
	ad = G
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	x = ad
o:
	a8 = m.G1
	ae = 0
	if base.B2i32(a8 == ae)|base.B2i32(u == ae) != 0 {
		goto p
	}
q:
	ba = m.G1
	if ba == 0 {
		goto r
	}
	ai = n
	aj = w
	ak = x
s:
	bb = m.G1
	if bb == 0 {
		goto a
	}
	al = ai
	am = aj
	an = ak
t:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	aA = c
	C = al
	p = am
	O = an
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	e = aA
	q = i
x:
	bk = m.G1
	if q != 0 {
		goto y
	}
	aC = 1
z:
	if aC != 0 {
		goto A
	}
	aF = q
B:
	bp = m.G1
	if bp != 0 {
		goto C
	}
	Y = base.I64_extend_i32_u(e)
D:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(u == 2) != 0 {
		goto E
	}
	D = p
F:
	bt = m.G1
	if D != 0 {
		goto G
	}
	aG = 1
H:
	if aG == 0 {
		r = D
		goto I
	}
	aH = D
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	r = aH
I:
	bv = m.G1
	if bv == 0 {
		goto L
	}
M:
	s = r
b:
	bx = m.G1
	if bx == 0 {
		goto N
	}
a:
	m.StepsLeft = b
	return
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 36
	aM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = *(*int64)(unsafe.Add(a, uint32(f)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = aN
	c = aT
	d = aO
	i = aP
	aa = aQ
	F = aR
	G = aS
	E = bH
	goto f
c:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = X
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = Z
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 36
	m.StepsLeft = b
	return
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	u = a0
	goto h
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	v = a3 - 4
	goto j
k:
	switch v {
	case 0, 5:
		al = v
		am = F
		an = G
		goto t
	default:
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if a5 <= 0 {
		goto a
	}
	ab = c + 40
	ac = 0
	goto l
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	x = a7
	goto o
p:
	m.StepsLeft = b - 1
	Fn3762(m, l, x, d, i)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		S = c
		T = i
		U = n
		V = w
		W = x
		Z = E
		X = 0
		goto c
	}
	goto q
r:
	af = n + 4
	y = w + 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ah = base.B2i32(y < ag)
	if y < ag {
		n = af
		w = y
		ad = ah
		goto m
	}
	ai = af
	aj = y
	ak = ah
	goto s
u:
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ao = 0
	ap = base.B2i32(h == ao)
	if ap == ao {
		goto O
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = 0
	az = base.B2i32(bf == ay)
	if az == ay {
		goto P
	}
	aA = az
	C = H
	p = ap
	O = h
	goto v
O:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if ar <= aq {
		goto Q
	}
	as = 4
	at = h + as
	au = 0
	j = au
	k = au
	I = ar
	o = aq
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if j < bd {
		goto S
	}
	N = k
T:
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto a
	}
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	m.StepsLeft = b
	return
Q:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto U
S:
	av = 2
	J = *(*int32)(unsafe.Add(a, uint32(at+o<<(uint(av)%32))))
	aw = *(*int32)(unsafe.Add(a, uint32(d+as+j<<(uint(av)%32))))
	if J == aw {
		goto V
	}
	if aw < J {
		goto W
	}
	L = j
	z = k
	A = I
	B = o + 1
d:
	if B < A {
		j = L
		k = z
		I = A
		o = B
		goto R
	}
	N = z
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(at+k<<2))) = J
	K = 1
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	L = j + K
	z = k + K
	A = be
	B = o + K
	goto d
W:
	L = j + 1
	z = k
	A = I
	B = o
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return
w:
	if d != 0 {
		bh = *(*int32)(unsafe.Add(a, _consts[36]))
		bi = *(*int32)(unsafe.Add(a, uint32(d)))
		aB = 2
		bj = base.I32_div_s(bi+aB, aB)
		e = bj << 3
		q = bh
		goto x
	}
	s = 0
	goto b
y:
	aC = bk
	goto z
A:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(u == 1) != 0 {
		goto X
	}
	P = q
Y:
	bo = m.G1
	if P != 0 {
		goto Z
	}
	aE = 1
aa:
	if aE == 0 {
		aH = p
		goto J
	}
	aF = P
	goto B
X:
	m.StepsLeft = b - 1
	bm = Fn2252(m)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bn = m.G1
	if bn == aD {
		S = e
		T = q
		U = C
		V = p
		W = O
		Z = E
		X = aD
		goto c
	}
	P = bm
	goto Y
Z:
	aE = bo
	goto aa
C:
	Y = E
	goto D
E:
	m.StepsLeft = b - 1
	br = Fn2256(m, Y)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		S = e
		T = aF
		U = C
		V = p
		W = O
		Z = Y
		X = 2
		goto c
	}
	D = br
	goto F
G:
	aG = bt
	goto H
K:
	Q = 0
	if e == Q {
		s = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 7
	s = Q
	goto b
L:
	R = 0
	bw = base.B2i32(e == R)
	if bw == R {
		goto ab
	}
ac:
	if e == R {
		s = r
		goto b
	}
	base.MemoryCopy(m, r, d, e)
	goto M
ab:
	base.MemoryFill(m, r, int32(0), e)
	goto ac
N:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
	goto a
}
func Fn4066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bu, bv, bw, bx, by, g, bz, bA, bB, bC, bD, bE, bF, bG, c int32
	var p, e, aL, aM, W, aN, G, bH, bI, bJ, bK, bL, bM, bN, q, bO int32
	var bP, aO, t, H, k, bQ, bR, aP, bS, X, Y, aQ, bT, bU, aR, Z int32
	var aS, bV, bW, d, I, J, h, f, bX, aT, aa, bY, aU, u, bZ, b0 int32
	var b1, b2, b3, v, b4, b5, b6, b7, b8, w, r, aV, aW, ab, b9, ca int32
	var cb, cc, cd, ce, cf, K, cg, ch, aX, ci, cj, ac, i, ck, L, cl int32
	var aY, cm, cn, N, co, cp, O, cq, cr, aZ, cs, ad, ct, cu, cv, ae int32
	var af, ag, cw, a0, cx, cy, cz, ah, ai, aj, ak, al, cA, cB, cC, cD int32
	var cE, cF, x, cG, cH, cI, cJ, am, cK, P, cL, cM, cN, a1, cO, a2 int32
	var y, cP, an, cQ, cR, a3, cS, a4, ao, s, Q, cT, cU, a5, a6, l int32
	var n, a7, a8, cV, cW, cX, ap, cY, aq, cZ, c0, c1, a9, ba, c2, ar int32
	var bb, c3, R, bc, as, S, at, c4, c5, c6, bd, be, bf, bg, bh, c7 int32
	var bi, bj, au, bk, bl, av, c8, bm, c9, bn, bo, aw, ax, ay, az, T int32
	var da, U, aA, aB, aC, aD, aE, db, bp, dc, dd, de, df, dg, aF, dh int32
	var di, dj, V, aG, aH, dk, dl, dm, dn, do, dp, dq, aI, dr, bq, ds int32
	var dt, aJ, du, br, dv, dw, bs, bt, dx, dy, dz, dA, dB, dC, aK, dD int32
	var dE, dF, dG, dH, z, A, B, C, D, E, F, dI, dJ, dK, dL, dM int32
	var dN, j, dO, dP, dQ int32
	_ = cx
	o = 0
	bu = m.G1
	if bu == 2 {
		goto k
	}
	c = l0
	p = l1
	e = l2
	aL = o
	aM = o
	W = o
	aN = o
	G = o
l:
	bH = m.G1
	if bH == 2 {
		goto m
	}
	q = o
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	t = aL
	H = aM
	k = aN
p:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	d = p
	I = t
	J = H
	h = W
	f = G
r:
	bX = m.G1
	if bX == 0 {
		goto s
	}
	aa = I
t:
	bY = m.G1
	aU = 0
	if base.B2i32(bY == aU)|base.B2i32(q == aU) != 0 {
		goto u
	}
v:
	am = aa
c:
	cK = m.G1
	if cK != 0 {
		goto w
	}
	P = base.B2i32(d&1 == 0)
x:
	cL = m.G1
	if P|cL != 0 {
		goto y
	}
	y = d >> 1
z:
	cP = m.G1
	if cP != 0 {
		goto A
	}
	an = base.B2i32(0 <= y)
B:
	cQ = m.G1
	cR = m.G1
	if cR != 0 {
		goto C
	}
	if an != 0 {
		s = y
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3&8192 != 0 {
		goto D
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a4 = cS
E:
	ao = a4 + y
	if 0 <= ao {
		s = ao
		goto d
	}
	a5 = ao
	a6 = 1
F:
	l = a5
	n = a6
	a7 = base.B2i32(f == 0)
G:
	if a7 != 0 {
		goto H
	}
	a8 = 1
I:
	if a8 != 0 {
		goto J
	}
	aq = h
K:
	cZ = m.G1
	if cZ == 0 {
		goto L
	}
	as = c
	S = d
	at = aq
M:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(q == 3) != 0 {
		goto N
	}
O:
	c6 = m.G1
	if c6 == 0 {
		goto P
	}
	bd = as
	be = S
	bf = l
	bg = n
	bh = at
Q:
	c7 = m.G1
	if c7 != 0 {
		goto R
	}
	bi = e + 12
S:
	bj = be
	au = bf
	bk = bg
	bl = bh
	av = bi
T:
	c8 = m.G1
	if c8 == 0 {
		goto U
	}
	bn = av
	bo = bl
V:
	aw = bn
	ax = bj
	ay = au
	az = bk
	T = bo
e:
	da = m.G1
	if da == 0 {
		goto W
	}
	U = aw
	aA = ax
	aB = ay
	aC = az
	aD = T
	aE = f
f:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(q == 4) != 0 {
		goto X
	}
Y:
	dH = m.G1
	if dH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 32
	by = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bz
	p = bG
	e = bA
	aL = bB
	aM = bC
	W = bD
	aN = bE
	G = bF
	goto l
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = F
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = E
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 32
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
	q = bN
	goto n
o:
	bP = m.G0
	aO = bP - 16
	m.G0 = aO
	t = 1
	H = base.B2i32(c <= 0)
	k = aO
	goto p
q:
	if H != 0 {
		U = c
		aA = p
		aB = t
		aC = H
		aD = W
		aE = G
		goto f
	}
	bR = base.B2i32(c == 1)
	if c == 1 {
		goto aa
	}
	aP = p + 4
	bS = *(*int32)(unsafe.Add(a, uint32(aP)))
	X = aP
	Y = bS
	aQ = base.B2i32(c == 2)
ab:
	if aQ == 0 {
		U = c
		aA = p
		aB = t
		aC = X
		aD = Y
		aE = G
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	bU = m.G0
	aR = 16
	Z = bU - aR
	m.G0 = Z
	m.StepsLeft = b - 1
	aS = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aS
	bV = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	bW = Fn10786(m, bV)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + aR
	d = bT
	I = base.B2i32(c != 2)
	J = X
	h = Y
	f = base.B2i32(bW != 0)
	goto r
aa:
	X = bR
	Y = 2
	aQ = t
	goto ab
s:
	if I != 0 {
		am = I
		goto c
	}
	aT = base.B2i32(f == 0)
	if f == 0 {
		am = aT
		goto c
	}
	aa = aT
	goto t
u:
	u = 0
	bZ = m.G1
	if bZ == 2 {
		goto ac
	}
	w = 25179540
	r = u
	aV = u
	aW = u
	ab = u
ad:
	b9 = m.G1
	if b9 == 2 {
		goto ae
	}
	K = u
af:
	cg = m.G1
	if cg == 0 {
		goto ag
	}
	ac = aV
	i = aW
ah:
	ck = m.G1
	if ck == 0 {
		goto ai
	}
	L = ac
aj:
	cl = m.G1
	aY = 0
	if base.B2i32(cl == aY)|base.B2i32(K == aY) != 0 {
		goto ak
	}
	N = L
al:
	co = m.G1
	if co == 0 {
		goto am
	}
	O = ab
an:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(K == 1) != 0 {
		goto ao
	}
	ad = r
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	ae = w
	af = ad
	ag = N
ar:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(K == 2) != 0 {
		goto as
	}
g:
	cz = m.G1
	if cz == 0 {
		goto at
	}
h:
	cJ = m.G1
	if cJ == 1 {
		z = c
		A = d
		B = aa
		C = J
		D = h
		E = f
		F = 0
		goto a
	}
	goto v
ac:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 20
	b3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = b4
	r = b8
	aV = b5
	aW = b6
	ab = b7
	goto ad
b:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = al
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ak
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 20
	goto h
ae:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	K = cf
	goto af
ag:
	ch = m.G0
	aX = ch - 16
	m.G0 = aX
	m.StepsLeft = b - 1
	ci = Fn10981(m)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ac = base.B2i32(cj == 2)
	i = aX
	goto ah
ai:
	if ac != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	L = i + 8
	goto aj
ak:
	m.StepsLeft = b - 1
	cm = Fn11103(m, L)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ah = w
		ai = r
		aj = L
		ak = ab
		al = 0
		goto b
	}
	N = cm
	goto al
am:
	cp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = cp
	goto an
ao:
	m.StepsLeft = b - 1
	cr = Fn5049(m, 0, N, O, w, r)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cs = m.G1
	if cs == aZ {
		ah = w
		ai = r
		aj = N
		ak = O
		al = aZ
		goto b
	}
	ad = cr
	goto ap
aq:
	cu = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	cv = *(*int32)(unsafe.Add(a, _consts[38]))
	ae = cu
	af = cv
	ag = i + 12
	goto ar
as:
	a0 = 1
	m.StepsLeft = b - 1
	cx = Fn10958(m, ae, af, a0, ag)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == a0 {
		ah = ae
		ai = af
		aj = ag
		ak = O
		al = 2
		goto b
	}
	goto g
at:
	m.G0 = i + 16
	goto h
w:
	P = am
	goto x
y:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(q == 1) != 0 {
		goto au
	}
	a2 = P
av:
	y = a2
	goto z
au:
	m.StepsLeft = b - 1
	cN = Fn7412(m, d)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cO = m.G1
	if cO == a1 {
		z = c
		A = d
		B = P
		C = J
		D = h
		E = f
		F = a1
		goto a
	}
	a2 = cN
	goto av
A:
	an = J
	goto B
C:
	l = y
	n = an
	a7 = f
	goto G
d:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&8192 == 0 {
		goto aw
	}
	if uint32(s) < uint32(int32(uint32(Q)>>15)&127) {
		bd = c
		be = d
		bf = s
		bg = Q
		bh = h
		goto Q
	}
ax:
	a5 = s
	a6 = 0
	goto F
D:
	a4 = int32(uint32(a3)>>15) & 127
	goto E
aw:
	cT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cT <= s {
		goto ax
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bj = d
	au = s
	bk = Q
	bl = h
	av = cU
	goto T
H:
	a8 = cQ
	goto I
J:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(q == 2) != 0 {
		goto ay
	}
	ap = h
az:
	cY = m.G1
	if cY == 0 {
		aw = c
		ax = d
		ay = l
		az = n
		T = ap
		goto e
	}
	aq = ap
	goto K
ay:
	m.StepsLeft = b - 1
	cW = Fn11038(m, d)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		z = c
		A = d
		B = l
		C = n
		D = h
		E = f
		F = 2
		goto a
	}
	ap = cW
	goto az
L:
	c0 = base.B2i32(c != 1)
	if c != 1 {
		aw = c0
		ax = d
		ay = l
		az = n
		T = aq
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[39]))
	a9 = 0
	if n == a9 {
		ar = a9
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if ba&8192 != 0 {
		goto aA
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ar = c2
i:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if bb&8192 != 0 {
		goto aB
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	R = c3
aC:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(k))) = l - ar
	bc = 0 - R
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bc
	as = bc
	S = c1
	at = R
	goto M
aA:
	ar = int32(uint32(ba)>>15) & 127
	goto i
aB:
	R = int32(uint32(bb)>>15) & 127
	goto aC
N:
	m.StepsLeft = b - 1
	Fn5041(m, S, 25283888, k)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		z = as
		A = S
		B = l
		C = n
		D = at
		E = f
		F = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bi = bd
	goto S
U:
	bm = au<<2 + av
	c9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = bm
	bo = c9
	goto V
W:
	m.G0 = k + 16
	m.StepsLeft = b
	return T
X:
	bp = 2
	dc = m.G1
	if dc == bp {
		goto aD
	}
	V = U
	aG = 1
	aH = bp
aE:
	dk = m.G1
	if dk == 2 {
		goto aF
	}
	aI = 0
aG:
	dr = m.G1
	bq = 0
	if base.B2i32(dr == bq)|base.B2i32(aI == bq) != 0 {
		goto aH
	}
	aJ = V
aI:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(aI == 1) != 0 {
		goto aJ
	}
aK:
	dw = m.G1
	if dw == 0 {
		goto aL
	}
aM:
	dG = m.G1
	if dG == 1 {
		z = U
		A = aA
		B = aB
		C = aC
		D = aD
		E = aE
		F = 4
		goto a
	}
	goto Y
aD:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aF)))
	di = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	V = dh
	aG = di
	aH = dj
	goto aE
j:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bt
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bs
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aH
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	goto aM
aF:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aI = dq
	goto aG
aH:
	m.StepsLeft = b - 1
	ds = Fn10805(m, V, aG, aH)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		bs = V
		bt = 0
		goto j
	}
	aJ = ds
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5215(m, aJ)
	a = m.M
	b = m.StepsLeft
	br = 1
	dv = m.G1
	if dv == br {
		bs = aJ
		bt = br
		goto j
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aW, aX, aY, aZ, a0, d, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, k, G, p, h, ai, H, aj, I, J, K, L, bc, bd, be int32
	var bf, bg, bh, bi, q, bj, ak, al, N, r, bk, am, O, bl, bm, bn int32
	var bo, bp, an, bq, br, ao, ap, bs, bt, bu, bv, bw, bx, by, aq, bz int32
	var bA, ar, bB, s, t, bC, bD, as, u, bE, at, bF, bG, au, P, bH int32
	var bI, bJ, bK, bL, bM, bN, av, bO, bP, bQ, aw, bR, l, bS, bT, ax int32
	var ay, az, v, aA, aB, Q, aC, w, x, o, y, z, A, bU, R, bV int32
	var bW, c, bX, bY, bZ, S, T, aD, aE, b0, b1, b2, b3, U, aF, aG int32
	var aH, aI, b4, V, B, b5, aJ, b6, b7, aK, aL, b8, aM, aN, n, aO int32
	var C, i, b9, aP, aQ, j, aR, W, g, aS, ca, D, E, F, X, aT int32
	var aU, aV, cb, cc, cd, ce, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var cf, cg, ch, ci, cj, ck, e, cl, cm, cn int32
	var co int64
	f = 0
	aW = m.G1
	if aW == 2 {
		goto i
	}
	k = l0
	G = l1
	p = l2
	h = l3
	ai = f
	H = f
	aj = f
	I = f
	J = f
	K = f
	L = f
j:
	bc = m.G1
	if bc == 2 {
		goto k
	}
	q = f
l:
	bj = m.G1
	if bj == 0 {
		goto m
	}
	N = ai
	r = aj
n:
	bk = m.G1
	am = 0
	if base.B2i32(bk == am)|base.B2i32(q == am) != 0 {
		goto o
	}
	l = H
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	w = p
	x = N
	o = I
	y = J
	z = K
	A = L
r:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	c = w
t:
	bX = m.G1
	if bX == 0 {
		goto u
	}
	X = k
	aT = h
	aU = x
	aV = l
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
x:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(q == 2) != 0 {
		goto y
	}
a:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 44
	a0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = a1
	G = bb
	p = a2
	h = a3
	ai = a4
	H = a5
	aj = a6
	I = a7
	J = a8
	K = a9
	L = ba
	goto j
b:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ah
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ag
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 44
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
	q = bi
	goto l
m:
	ak = m.G0
	al = ak - 16
	m.G0 = al
	N = ak
	r = al
	goto n
o:
	O = 0
	bl = m.G1
	if bl == 2 {
		goto A
	}
	ao = O
	ap = O
B:
	bs = m.G1
	if bs == 2 {
		goto C
	}
	aq = O
D:
	bz = m.G1
	if bz == 0 {
		goto E
	}
	s = ao
	t = ap
F:
	bC = m.G1
	if bC == 0 {
		goto G
	}
	u = s
H:
	bE = m.G1
	at = 0
	if base.B2i32(bE == at)|base.B2i32(aq == at) != 0 {
		goto I
	}
	au = u
J:
	P = au
e:
	bH = m.G1
	if bH == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bR = m.G1
	if bR == 1 {
		Y = k
		Z = p
		aa = h
		ab = N
		ac = H
		ad = I
		ae = J
		af = K
		ag = L
		ah = 0
		goto b
	}
	l = aw
	goto p
A:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(an)))
	br = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = bq
	ap = br
	goto B
L:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(av))) = u
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = t
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 8
	aw = 0
	goto f
C:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	aq = by
	goto D
E:
	bA = m.G0
	ar = bA - 16
	m.G0 = ar
	bB = *(*int32)(unsafe.Add(a, _consts[40]))
	s = bB
	t = ar
	goto F
G:
	if s == 0 {
		goto M
	}
	bD = *(*int32)(unsafe.Add(a, _consts[41]))
	if bD == 0 {
		P = s
		goto e
	}
	m.StepsLeft = b - 1
	as = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = as
	u = as
	goto H
M:
	P = 28490368
	goto e
I:
	m.StepsLeft = b - 1
	bF = Fn11152(m, u)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto L
	}
	au = bF
	goto J
K:
	m.G0 = t + 16
	aw = P
	goto f
q:
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	ax = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ax
	ay = 1
	az = bT ^ ay | p
	v = az & ay
	if v != 0 {
		goto N
	}
	aA = 256
O:
	if v != 0 {
		goto P
	}
	aB = 536870912
Q:
	if v != 0 {
		goto R
	}
	Q = 96
S:
	if h != 0 {
		goto T
	}
	aC = Q
U:
	w = aC
	x = v
	o = az
	y = ax
	z = aA | k
	A = aB
	goto r
N:
	aA = 65792
	goto O
P:
	aB = 1610612736
	goto Q
R:
	Q = 104
	goto S
T:
	aC = Q | 4
	goto U
s:
	R = 1
	m.StepsLeft = b - 1
	bV = Fn5603(m, y, G, z, A, R, w)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == R {
		Y = k
		Z = w
		aa = h
		ab = x
		ac = l
		ad = o
		ae = y
		af = z
		ag = A
		ah = R
		goto b
	}
	c = bV
	goto t
u:
	base.MemoryFill(m, c+12, int32(0), int32(84))
	if k == 28 {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, _consts[44]))
	if bY != 0 {
		goto c
	}
	bZ = m.G0
	S = 16
	T = bZ - S
	m.G0 = T
	m.StepsLeft = b - 1
	aD = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aE+S)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+32)))
	m.G0 = T + S
	if b2 == b0 {
		goto c
	}
	b3 = m.G0
	U = b3 - 16
	m.G0 = U
	aF = *(*int32)(unsafe.Add(a, _consts[44]))
	if aF != 0 {
		V = aF
		goto g
	}
	m.StepsLeft = b - 1
	aG = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aG
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if aI == aH {
		V = aH
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	V = b4
g:
	m.G0 = U + 16
	co = *(*int64)(unsafe.Add(a, uint32(V+8)))
	*(*int64)(unsafe.Add(a, uint32(c+80))) = co
c:
	if x != 0 {
		goto V
	}
W:
	B = c + 94
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if h != 0 {
		goto X
	}
	aJ = 0
Y:
	b6 = b5&223 | aJ
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(b6)
	if h != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l
	if base.B2i32(l != 0)&o != 0 {
		goto ab
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if o&1 != 0 {
		aQ = aM
		goto h
	}
	aN = aM
ac:
	n = aN
	aO = B
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = n | 16384
	if C == n {
		D = n
		E = aO
		F = C
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	b9 = base.B2i32(i == n)
	if i == n {
		goto ae
	}
	aP = i
af:
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if b9 == 0 {
		n = i
		aO = i
		goto ad
	}
	D = i
	E = i
	F = C
d:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = c
	X = base.B2i32(c == 0)
	aT = D
	aU = E
	aV = F
	goto v
V:
	*(*int32)(unsafe.Add(a, uint32(c+96))) = 0
	goto W
X:
	aJ = 32
	goto Y
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b7&65536 != 0 {
		goto ag
	}
	aK = 96
ah:
	*(*int32)(unsafe.Add(a, uint32(c+aK))) = 2
	goto aa
ag:
	aK = 104
	goto ah
h:
	j = aQ
	aR = B
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = j & -16385
	if W == j {
		D = j
		E = aR
		F = W
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == j {
		goto aj
	}
	aS = g
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	ca = base.B2i32(j != g)
	if j != g {
		j = g
		aR = g
		goto ai
	}
	D = g
	E = g
	F = ca
	goto d
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l+73))))
	if b8 != 0 {
		aN = aL
		goto ac
	}
	aQ = aL
	goto h
ae:
	aP = C
	goto af
aj:
	aS = W
	goto ak
w:
	if X != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn5611(m, c, c)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		Y = X
		Z = c
		aa = aT
		ab = aU
		ac = aV
		ad = o
		ae = y
		af = z
		ag = A
		ah = 2
		goto b
	}
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = 2
	m.G0 = r + 16
	m.StepsLeft = b
	return c
}
func Fn4505(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bm, bn, bo, bp, bq, z, br, bs, bt, bu, k, ax, ay, az, bv int32
	var bw, bx, by, bz, bA, bB, e, bC, aA, s, bD, bE, aB, d, A, c int32
	var o, bF, bG, aC, bH, p, aD, B, bI, aE, aF, bJ, bK, bL, bM, bN int32
	var aG, bO, bP, t, aH, bQ, bR, bS, bT, bU, bV, bW, aa, bX, C, bY int32
	var aI, aJ, aK, aL, aM, ab, D, bZ, aN, b0, b1, ac, b2, E, aO, b3 int32
	var b4, aP, b5, aQ, b6, aR, aS, aT, b7, b8, b9, ca, cb, cc, aU, cd int32
	var ce, cf, F, cg, ad, ch, G, H, ci, ae, cj, ck, cl, cm, cn, I int32
	var co, cp, cq, af, aV, aW, cr, cs, ct, cu, cv, cw, cx, ag, cy, cz int32
	var ah, aX, cA, J, K, ai, cB, aY, cC, cD, l, cE, aj, cF, cG, cH int32
	var aZ, cI, cJ, a0, a1, a2, cK, cL, cM, cN, cO, cP, L, cQ, cR, cS int32
	var a3, a4, cT, ak, cU, N, O, cV, al, cW, cX, cY, cZ, c0, am, c1 int32
	var c2, c3, f, a5, a6, c4, c5, c6, c7, c8, c9, da, an, db, a7, u int32
	var dc, dd, ao, P, de, a8, df, dg, ap, dh, di, Q, dj, dk, a9, dl int32
	var ba, dm, bb, bc, bd, dn, do, dp, dq, dr, ds, aq, dt, du, dv, be int32
	var dw, ar, dx, R, S, dy, dz, dA, as, dB, q, v, dC, bf, dD, dE int32
	var bg, n, r, dF, bh, dG, dH, dI, at, dJ, w, dK, dL, T, bi, dM int32
	var dN, dO, au, dP, x, dQ, dR, U, dS, bj, dT, dU, dV, av, dW, V int32
	var dX, dY, dZ, W, X, d0, d1, d2, Y, d3, d4, d5, bk, d6, g, h int32
	var i, j, d7, d8, d9, ea, eb, ec, Z, ed, ee, ef int32
	var eg, bl, eh, aw float64
	y = 0
	bm = m.G1
	if bm == 2 {
		goto o
	}
	k = l0
	ax = y
	ay = y
	az = y
p:
	bv = m.G1
	if bv == 2 {
		goto q
	}
	e = y
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	d = k
	A = ax
	c = ay
	o = az
t:
	bF = m.G1
	if bF == 0 {
		goto u
	}
	B = A
v:
	bI = m.G1
	aE = 0
	if base.B2i32(bI == aE)|base.B2i32(e == aE) != 0 {
		goto w
	}
	ad = d
x:
	ch = m.G1
	if ch == 0 {
		n = ad
		r = B
		goto b
	}
	G = ad
	H = B
y:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	ak = G
A:
	cU = m.G1
	if cU == 0 {
		n = ak
		r = H
		goto b
	}
	N = ak
	O = H
B:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	ar = N
D:
	dx = m.G1
	if dx == 0 {
		n = ar
		r = O
		goto b
	}
	R = ar
	S = O
E:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	as = R
G:
	dB = m.G1
	if dB == 0 {
		n = as
		r = S
		goto b
	}
	q = as
	v = S
g:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	bg = q
I:
	n = bg
	r = v
b:
	dF = m.G1
	if c != 0 {
		goto J
	}
	bh = 1
K:
	if bh != 0 {
		goto L
	}
	w = n
M:
	dK = m.G1
	dL = m.G1
	if dL != 0 {
		goto N
	}
	T = base.B2i32(c&3 == 0)
O:
	if T != 0 {
		goto P
	}
	bi = 1
Q:
	if bi != 0 {
		goto R
	}
	x = w
S:
	dQ = m.G1
	if dQ == 0 {
		goto T
	}
	U = T
U:
	dS = m.G1
	if U != 0 {
		goto V
	}
	bj = 1
W:
	if bj != 0 {
		goto X
	}
	V = x
Y:
	dX = m.G1
	if dX == 0 {
		goto Z
	}
	W = U
	X = c
aa:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
	Y = V
ac:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 9) != 0 {
		goto ad
	}
	bk = Y
ae:
	d6 = m.G1
	if d6 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	k = br
	ax = bu
	ay = bt
	az = bs
	goto p
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = j
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = o
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	m.StepsLeft = b
	return 0
q:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	e = bB
	goto r
s:
	if k == 0 {
		goto h
	}
	if k&3 != 0 {
		goto h
	}
	s = k + 4
c:
	bD = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = *(*int32)(unsafe.Add(a, uint32(k+16)))
	d = aB
	A = aB & 1
	c = bD
	o = bE
	goto t
h:
	switch k {
	case 0:
		s = 28506244
		goto c
	default:
	case 2:
		goto ag
	case 6:
		goto ah
	}
	if k&1 != 0 {
		goto ai
	}
	aA = 28507740
aj:
	s = aA
	goto c
ah:
	s = 28506240
	goto c
ag:
	s = 28506236
	goto c
ai:
	aA = 28506172
	goto aj
u:
	if A != 0 {
		aD = A
		goto ak
	}
	bG = base.B2i32(d == 0)
	if d == 0 {
		q = d
		v = bG
		goto g
	}
	aC = d & 2
	if aC != 0 {
		q = d
		v = aC
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	p = bH&31 - 4
	switch p {
	case 0:
		G = d
		H = p
		goto y
	default:
		q = d
		v = p
		goto g
	case 6:
		aD = p
	case 10:
		R = d
		S = p
		goto E
	case 11:
		N = d
		O = p
		goto B
	}
ak:
	B = aD
	goto v
w:
	aF = 0
	bJ = m.G1
	if bJ == 2 {
		goto al
	}
	t = d
	aH = aF
am:
	bQ = m.G1
	if bQ == 2 {
		goto an
	}
	aa = aF
ao:
	bX = m.G1
	if bX != 0 {
		goto ap
	}
	C = base.B2i32(t&1 == 0)
aq:
	bY = m.G1
	if bY == 0 {
		goto ar
	}
	ab = t
	D = C
as:
	bZ = m.G1
	aN = 0
	if base.B2i32(bZ == aN)|base.B2i32(aa == aN) != 0 {
		goto at
	}
	ac = ab
au:
	b2 = m.G1
	if b2 == 0 {
		goto av
	}
	E = ac
	aO = D
aw:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(aa == 1) != 0 {
		goto ax
	}
	aQ = E
ay:
	b6 = m.G1
	if b6 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cg = m.G1
	if cg == 1 {
		g = d
		h = B
		i = c
		j = 0
		goto a
	}
	ad = F
	goto x
al:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 8
	bN = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(aG)))
	bP = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	t = bO
	aH = bP
	goto am
i:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aT
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aS
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	F = 0
	goto d
an:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aa = bW
	goto ao
ap:
	C = aH
	goto aq
ar:
	if C != 0 {
		E = t
		aO = C
		goto aw
	}
	aI = 0
	aJ = t >> 1
	aK = aI - aJ
	aL = base.B2i32(aJ == -1073741824)
	if aL != aI {
		ab = aL
		D = aK
		goto as
	}
	aM = 1
	F = aK<<(uint(aM)%32) | aM
	goto d
at:
	m.StepsLeft = b - 1
	b0 = Fn4200(m, D)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aR = ab
		aS = D
		aT = 0
		goto i
	}
	ac = b0
	goto au
av:
	F = ac
	goto d
ax:
	m.StepsLeft = b - 1
	b4 = Fn4251(m, E)
	a = m.M
	b = m.StepsLeft
	aP = 1
	b5 = m.G1
	if b5 == aP {
		aR = E
		aS = aO
		aT = aP
		goto i
	}
	aQ = b4
	goto ay
az:
	F = aQ
	goto d
z:
	ae = 0
	cj = m.G1
	if cj == 2 {
		goto aA
	}
	af = G
	aV = ae
	aW = ae
	bl = float64(0)
aB:
	cr = m.G1
	if cr == 2 {
		goto aC
	}
	ag = ae
aD:
	cy = m.G1
	if cy == 0 {
		goto aE
	}
	J = af
	K = aV
	ai = aW
	aw = bl
aF:
	cB = m.G1
	aY = 0
	if base.B2i32(cB == aY)|base.B2i32(ag == aY) != 0 {
		goto aG
	}
	l = J
aH:
	cE = m.G1
	if cE == 0 {
		goto aI
	}
	aj = K
aJ:
	cF = m.G1
	if cF == 0 {
		goto aK
	}
aL:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(ag == 1) != 0 {
		goto aM
	}
e:
	cJ = m.G1
	if cJ == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a4 = 1
	cT = m.G1
	if cT == a4 {
		g = G
		h = H
		i = c
		j = a4
		goto a
	}
	ak = a3
	goto A
aA:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 20
	cn = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	eg = *(*float64)(unsafe.Add(a, uint32(I)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	af = co
	aV = cp
	aW = cq
	bl = eg
	goto aB
k:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = a2
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(L))) = a0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ai
	*(*float64)(unsafe.Add(a, uint32(L)+12)) = aw
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
	a3 = 0
	goto j
aC:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ag = cx
	goto aD
aE:
	cz = m.G0
	ah = cz - 16
	m.G0 = ah
	eh = *(*float64)(unsafe.Add(a, uint32(af+12)))
	m.StepsLeft = b - 1
	aX = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aX
	cA = *(*int32)(unsafe.Add(a, _consts[45]))
	J = aX
	K = cA
	ai = ah
	aw = eh
	goto aF
aG:
	m.StepsLeft = b - 1
	cC = Fn5606(m, J, K, 4, 20)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		a0 = J
		a1 = K
		a2 = 0
		goto k
	}
	l = cC
	goto aH
aI:
	*(*float64)(unsafe.Add(a, uint32(l+12))) = base.F64_neg(aw)
	aj = base.B2i32(l == 0)
	goto aJ
aK:
	if aj != 0 {
		goto e
	}
	if l&3 != 0 {
		goto e
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cG&8 != 0 {
		goto e
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn10565(m, l)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cI = m.G1
	if cI == aZ {
		a0 = l
		a1 = aj
		a2 = aZ
		goto k
	}
	goto e
aN:
	m.G0 = ai + 16
	a3 = l
	goto j
C:
	al = 0
	cW = m.G1
	if cW == 2 {
		goto aO
	}
	f = N
	a5 = al
	a6 = al
aP:
	c4 = m.G1
	if c4 == 2 {
		goto aQ
	}
	an = al
aR:
	db = m.G1
	if db == 0 {
		goto aS
	}
	ao = a5
	P = a6
aT:
	de = m.G1
	a8 = 0
	if base.B2i32(de == a8)|base.B2i32(an == a8) != 0 {
		goto aU
	}
	ap = P
aV:
	dh = m.G1
	if dh == 0 {
		goto aW
	}
	Q = f
aX:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(an == 1) != 0 {
		goto aY
	}
	ba = Q
aZ:
	dm = m.G1
	if dm == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dw = m.G1
	if dw == 1 {
		g = N
		h = O
		i = c
		j = 2
		goto a
	}
	ar = be
	goto D
aO:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	c2 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	f = c1
	a5 = c3
	a6 = c2
	goto aP
m:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bd
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bb
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bc
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	be = 0
	goto l
aQ:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	an = da
	goto aR
aS:
	if f == 0 {
		goto n
	}
	if f&3 != 0 {
		goto n
	}
	u = f + 4
f:
	dc = *(*int32)(unsafe.Add(a, uint32(f+12)))
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	ao = dd
	P = dc
	goto aT
n:
	switch f {
	case 0:
		u = 28506244
		goto f
	default:
	case 2:
		goto a1
	case 6:
		goto a2
	}
	if f&1 != 0 {
		goto a3
	}
	a7 = 28507740
a4:
	u = a7
	goto f
a2:
	u = 28506240
	goto f
a1:
	u = 28506236
	goto f
a3:
	a7 = 28506172
	goto a4
aU:
	m.StepsLeft = b - 1
	df = Fn7449(m, P)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		bb = f
		bc = P
		bd = 0
		goto m
	}
	ap = df
	goto aV
aW:
	di = *(*int32)(unsafe.Add(a, uint32(f+16)))
	Q = di
	goto aX
aY:
	m.StepsLeft = b - 1
	dk = Fn8622(m, ao, ap, Q)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dl = m.G1
	if dl == a9 {
		bb = Q
		bc = ap
		bd = a9
		goto m
	}
	ba = dk
	goto aZ
a0:
	be = ba
	goto l
F:
	m.StepsLeft = b - 1
	dz = Fn4478(m, R)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		g = R
		h = S
		i = c
		j = 3
		goto a
	}
	as = dz
	goto G
H:
	bf = 0
	m.StepsLeft = b - 1
	dD = Fn10839(m, q, 133, bf, bf)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		g = q
		h = v
		i = c
		j = 4
		goto a
	}
	bg = dD
	goto I
J:
	bh = dF
	goto K
L:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 5) != 0 {
		goto a5
	}
	at = n
a6:
	dJ = m.G1
	if dJ == 0 {
		goto a7
	}
	w = at
	goto M
a5:
	m.StepsLeft = b - 1
	dH = Fn4474(m, o, c, n)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		g = n
		h = r
		i = c
		j = 5
		goto a
	}
	at = dH
	goto a6
a7:
	m.StepsLeft = b
	return at
N:
	T = r
	goto O
P:
	bi = dK
	goto Q
R:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 6) != 0 {
		goto a8
	}
	au = w
a9:
	dP = m.G1
	if dP == 0 {
		goto ba
	}
	x = au
	goto S
a8:
	m.StepsLeft = b - 1
	dN = Fn4474(m, o, c, w)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		g = w
		h = T
		i = c
		j = 6
		goto a
	}
	au = dN
	goto a9
ba:
	m.StepsLeft = b
	return au
T:
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	U = base.B2i32(dR&31 == 14)
	goto U
V:
	bj = dS
	goto W
X:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 7) != 0 {
		goto bb
	}
	av = x
bc:
	dW = m.G1
	if dW == 0 {
		goto bd
	}
	V = av
	goto Y
bb:
	m.StepsLeft = b - 1
	dU = Fn4474(m, o, c, x)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		g = x
		h = U
		i = c
		j = 7
		goto a
	}
	av = dU
	goto bc
bd:
	m.StepsLeft = b
	return av
Z:
	dY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	W = dY
	X = dZ
	goto aa
ab:
	m.StepsLeft = b - 1
	d1 = Fn4480(m, X, V)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		g = V
		h = W
		i = X
		j = 8
		goto a
	}
	Y = d1
	goto ac
ad:
	m.StepsLeft = b - 1
	d4 = Fn4474(m, o, W, Y)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		g = Y
		h = W
		i = X
		j = 9
		goto a
	}
	bk = d4
	goto ae
af:
	m.StepsLeft = b
	return bk
}
func Fn4860(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bG, bH, bI, bJ, bK, u, bL, bM, bN, bO, bP, bQ, c, aJ, C int32
	var aK, D, E, bR, bS, bT, bU, bV, bW, bX, e, bY, bZ, aL, v, f int32
	var b0, b1, aM, aN, F, ae, G, b2, H, aO, af, ag, ah, b3, aP, b4 int32
	var b5, aQ, ai, b6, aR, b7, w, aS, b8, b9, aT, R, I, q, h, ca int32
	var aj, cb, cc, cd, ce, cf, x, cg, ch, ci, cj, ck, cl, r, S, ak int32
	var T, aU, aV, cm, cn, co, cp, cq, cr, cs, aW, ct, cu, aX, U, d int32
	var cv, aY, aZ, cw, a0, al, am, an, cx, a1, cy, cz, ao, cA, cB, cC int32
	var ap, cD, cE, cF, cG, cH, cI, cJ, y, cK, cL, cM, a2, a3, cN, a4 int32
	var cO, V, cP, cQ, aq, a5, a6, J, s, cR, a7, cS, ar, cT, cU, cV int32
	var cW, cX, as, cY, cZ, c0, g, a8, a9, c1, c2, c3, c4, c5, c6, c7 int32
	var at, c8, c9, ba, bb, K, da, W, z, db, bc, dc, dd, au, de, df int32
	var dg, bd, dh, be, di, bf, bg, dj, dk, dl, dm, dn, do, av, dp, dq int32
	var dr, bh, ds, i, dt, bi, bj, aw, ax, du, dv, dw, X, dx, dy, dz int32
	var Y, dA, bk, dB, dC, dD, dE, dF, ay, dG, dH, dI, az, L, aA, dJ int32
	var dK, dL, dM, dN, dO, dP, aB, dQ, dR, Z, dS, bl, bm, dT, dU, aa int32
	var dV, dW, aC, dX, dY, bn, dZ, bo, d0, bp, bq, br, d1, d2, d3, d4 int32
	var d5, d6, aD, d7, d8, d9, bs, ea, aE, eb, ab, bt, ec, aF, bu, bv int32
	var ed, ee, bw, ac, ad, aG, ef, eg, eh, bx, aH, by, bz, bA, ei, A int32
	var N, O, P, Q, ej, ek, el, bB, bC, bD, bE, bF, em, en, aI, eo int32
	var ep, eq, j, k, l, n, o, p, er, es, et, eu, ev, ew, B, ex int32
	var ey, ez int32
	_, _ = du, dv
	t = 0
	bG = m.G1
	if bG == 2 {
		goto l
	}
	c = l0
	aJ = t
	C = t
	aK = t
	D = t
	E = t
m:
	bR = m.G1
	if bR == 2 {
		goto n
	}
	e = t
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	v = aJ
	f = aK
q:
	b0 = m.G1
	if b0 == 0 {
		goto r
	}
	F = v
	ae = C
	G = D
s:
	b2 = m.G1
	if b2 == 0 {
		goto t
	}
	ag = ae
	ah = E
u:
	b3 = m.G1
	aP = 0
	if base.B2i32(b3 == aP)|base.B2i32(e == aP) != 0 {
		goto v
	}
w:
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	aQ = ag
	ai = ah
y:
	b6 = m.G1
	if b6 == 0 {
		goto z
	}
	R = F
	I = aQ
	q = G
	h = ai
A:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	a4 = R
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	J = a4
	s = I
E:
	cR = m.G1
	if J != 0 {
		goto F
	}
	a7 = 1
G:
	if a7 != 0 {
		goto H
	}
	ab = c
	bt = J
I:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	ac = bt
	ad = s
	aG = q
K:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	bx = ab
M:
	aH = bx
	by = ac
	bz = ad
	bA = aG
N:
	ei = m.G1
	if ei == 0 {
		goto O
	}
	A = aH
	N = by
	O = bz
	P = bA
	Q = h
c:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
Q:
	el = m.G1
	if el == 0 {
		goto R
	}
	bB = A
	bC = N
	bD = O
	bE = P
	bF = Q
S:
	em = m.G1
	if em == 0 {
		goto T
	}
	aI = bB
U:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
W:
	eq = m.G1
	if eq == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c = bL
	aJ = bP
	C = bQ
	aK = bM
	D = bN
	E = bO
	goto m
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = p
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = o
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 24
	m.StepsLeft = b
	return 0
n:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	e = bX
	goto o
p:
	bZ = m.G0
	aL = bZ - 48
	m.G0 = aL
	v = base.B2i32(c == 0)
	f = aL
	goto q
r:
	if v != 0 {
		A = c
		N = v
		O = C
		P = D
		Q = E
		goto c
	}
	if c&3 != 0 {
		A = c
		N = v
		O = C
		P = D
		Q = E
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1&31 != 12 {
		A = c
		N = v
		O = C
		P = D
		Q = E
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aN = aM & -2
	F = aN
	ae = aN
	G = aM
	goto s
t:
	H = ae
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = base.B2i32(H == 27747028)
	if H == 27747028 {
		aQ = H
		ai = aO
		goto y
	}
	af = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if af != 0 {
		H = af
		goto Y
	}
	ag = af
	ah = aO
	goto u
v:
	m.StepsLeft = b - 1
	Fn5081(m, F, 27747028)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		j = c
		k = F
		l = ag
		n = G
		o = ah
		p = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aR = c + 20
	if G&1 == 0 {
		goto Z
	}
	w = aR
aa:
	if w == 0 {
		bB = c
		bC = F
		bD = w
		bE = G
		bF = ai
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[47]))))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8&3<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if aS != 0 {
		goto ab
	}
	aT = 25353163
ac:
	R = aT
	I = w
	q = aS
	h = f + 16
	goto A
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	w = b7
	goto aa
ab:
	aT = 25356502
	goto ac
B:
	aj = 0
	cb = m.G1
	if cb == 2 {
		goto ad
	}
	r = h
	S = 32
	ak = R
	T = f
	aU = aj
	aV = aj
ae:
	cm = m.G1
	if cm == 2 {
		goto af
	}
	aW = aj
ag:
	ct = m.G1
	if ct == 0 {
		goto ah
	}
	U = aU
	d = aV
ai:
	cv = m.G1
	if cv == 0 {
		goto aj
	}
	am = S
	an = U
ak:
	cx = m.G1
	a1 = 0
	if base.B2i32(cx == a1)|base.B2i32(aW == a1) != 0 {
		goto al
	}
	ao = an
am:
	cA = m.G1
	if cA == 0 {
		goto an
	}
ao:
	ap = ao
e:
	cD = m.G1
	if cD == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = 1
	cN = m.G1
	if cN == a3 {
		j = c
		k = R
		l = I
		n = q
		o = h
		p = a3
		goto a
	}
	a4 = a2
	goto C
ad:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 24
	cf = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	ch = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(x)+20))
	r = cg
	S = ch
	ak = ci
	T = cj
	aU = cl
	aV = ck
	goto ae
aq:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = an
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 24
	a2 = 0
	goto f
af:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aW = cs
	goto ag
ah:
	cu = m.G0
	aX = cu - 32
	m.G0 = aX
	U = base.B2i32(r == 0)
	d = aX
	goto ai
aj:
	if U == 0 {
		goto ar
	}
	aZ = U
as:
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	cw = 520
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cw)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4431
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a0
	if r != 0 {
		goto at
	}
	al = a0
au:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	am = d + 4
	an = aZ
	goto ak
ar:
	aY = -1
	if S <= 0 {
		ap = aY
		goto e
	}
	aZ = aY
	goto as
at:
	al = S - 1
	goto au
al:
	m.StepsLeft = b - 1
	cy = Fn9365(m, am, ak, T)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto aq
	}
	ao = cy
	goto am
an:
	if r == 0 {
		ap = ao
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(cC)
	goto ao
ap:
	m.G0 = d + 32
	a2 = ap
	goto f
D:
	V = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49])))
	if V == 0 {
		goto d
	}
	if V&3 != 0 {
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(V)))
	if cP&31 != 12 {
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(V+16)))
	aq = cQ & -2
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 27855584 {
		a6 = 6
		goto aw
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aq+52)))
	if a5 != 0 {
		aq = a5
		goto av
	}
d:
	a6 = 0
aw:
	J = a6
	s = I + 196824
	goto E
F:
	a7 = cR
	goto G
H:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 2) != 0 {
		goto ax
	}
	i = c
ay:
	dt = m.G1
	if dt == 0 {
		goto az
	}
	X = J
aA:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 3) != 0 {
		goto aB
	}
aC:
	dz = m.G1
	if dz != 0 {
		goto aD
	}
	Y = f + 16
aE:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 4) != 0 {
		goto aF
	}
	aE = Y
aG:
	eb = m.G1
	if eb == 0 {
		aH = i
		by = aE
		bz = s
		bA = q
		goto N
	}
	ab = i
	bt = aE
	goto I
ax:
	ar = 0
	cT = m.G1
	if cT == 2 {
		goto aH
	}
	g = c
	a8 = ar
	a9 = ar
aI:
	c1 = m.G1
	if c1 == 2 {
		goto aJ
	}
	at = ar
aK:
	c8 = m.G1
	if c8 == 0 {
		goto aL
	}
	W = a8
	z = a9
aM:
	db = m.G1
	bc = 0
	if base.B2i32(db == bc)|base.B2i32(at == bc) != 0 {
		goto aN
	}
	au = W
aO:
	de = m.G1
	if de == 0 {
		goto aP
	}
aQ:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(at == 1) != 0 {
		goto aR
	}
	be = g
aS:
	di = m.G1
	if di == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		j = c
		k = J
		l = s
		n = q
		o = h
		p = 2
		goto a
	}
	i = bh
	goto ay
aH:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(as)))
	cZ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	g = cY
	a8 = c0
	a9 = cZ
	goto aI
h:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bg
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(av))) = g
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = z
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	bh = 0
	goto g
aJ:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	at = c7
	goto aK
aL:
	c9 = m.G0
	ba = c9 - 16
	m.G0 = ba
	if g == 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	K = g + 4
b:
	da = *(*int32)(unsafe.Add(a, uint32(K)))
	W = da
	z = ba
	goto aM
i:
	switch g {
	case 0:
		K = 28506244
		goto b
	default:
	case 2:
		goto aU
	case 6:
		goto aV
	}
	if g&1 != 0 {
		goto aW
	}
	bb = 28507740
aX:
	K = bb
	goto b
aV:
	K = 28506240
	goto b
aU:
	K = 28506236
	goto b
aW:
	bb = 28506172
	goto aX
aN:
	m.StepsLeft = b - 1
	dc = Fn10575(m, W)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		bf = W
		bg = 0
		goto h
	}
	au = dc
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	goto aQ
aR:
	m.StepsLeft = b - 1
	dg = Fn9371(m, 25331189, z)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dh = m.G1
	if dh == bd {
		bf = au
		bg = bd
		goto h
	}
	be = dg
	goto aS
aT:
	m.G0 = z + 16
	bh = be
	goto g
az:
	bi = f + 16
	bj = 25332106
	aw = 32
	m.StepsLeft = b - 1
	ax = Fn12686(m, bi, aw)
	a = m.M
	b = m.StepsLeft
	if ax == aw {
		goto aY
	}
	m.StepsLeft = b - 1
	dv = Fn12680(m, bi+ax, bj, aw-ax)
	a = m.M
	b = m.StepsLeft
aZ:
	dw = *(*int32)(unsafe.Add(a, uint32(i+12)))
	X = dw - 1
	goto aA
aY:
	m.StepsLeft = b - 1
	du = Fn12681(m, bj)
	a = m.M
	b = m.StepsLeft
	goto aZ
aB:
	m.StepsLeft = b - 1
	Fn9519(m, i, X)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		j = i
		k = X
		l = s
		n = q
		o = h
		p = 3
		goto a
	}
	goto aC
aD:
	Y = X
	goto aE
aF:
	bk = 0
	dB = m.G1
	if dB == 2 {
		goto a0
	}
	az = i
	L = Y
	aA = bk
a1:
	dJ = m.G1
	if dJ == 2 {
		goto a2
	}
	aB = bk
a3:
	dQ = m.G1
	if dQ == 0 {
		goto a4
	}
	Z = az
a5:
	dS = m.G1
	bl = 0
	if base.B2i32(dS == bl)|base.B2i32(aB == bl) != 0 {
		goto a6
	}
a7:
	dU = m.G1
	if dU == 0 {
		goto a8
	}
	aa = Z
a9:
	dV = m.G1
	if dV == 0 {
		goto ba
	}
	aC = aA
bb:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aB == 1) != 0 {
		goto bc
	}
	bo = aa
bd:
	d0 = m.G1
	if d0 == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ea = m.G1
	if ea == 1 {
		j = i
		k = Y
		l = s
		n = q
		o = h
		p = 4
		goto a
	}
	aE = bs
	goto aG
a0:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 12
	dF = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(ay)))
	dH = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	az = dG
	L = dH
	aA = dI
	goto a1
k:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = br
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bp
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bq
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	bs = 0
	goto j
a2:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aB = dP
	goto a3
a4:
	if L != 0 {
		aa = az
		goto a9
	}
	dR = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = dR
	goto a5
a6:
	bm = 0
	m.StepsLeft = b - 1
	Fn5041(m, Z, 25235084, bm)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bp = Z
		bq = aA
		br = bm
		goto k
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	m.StepsLeft = b - 1
	dW = Fn12681(m, L)
	a = m.M
	b = m.StepsLeft
	aC = dW
	goto bb
bc:
	m.StepsLeft = b - 1
	dY = Fn9523(m, aa, L, aC)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dZ = m.G1
	if dZ == bn {
		bp = aa
		bq = aC
		br = bn
		goto k
	}
	bo = dY
	goto bd
be:
	bs = bo
	goto j
J:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	bu = aF + 20
	bv = 16
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aF+bv))))
	if ed&1 != 0 {
		goto bf
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = ee
bg:
	ac = f + bv
	ad = bw
	aG = aF
	goto K
bf:
	bw = bu
	goto bg
L:
	m.StepsLeft = b - 1
	eg = Fn8081(m, ab, ad, ac)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		j = ab
		k = ac
		l = ad
		n = aG
		o = h
		p = 5
		goto a
	}
	bx = eg
	goto M
O:
	m.G0 = f + 48
	m.StepsLeft = b
	return aH
P:
	m.StepsLeft = b - 1
	Fn5082(m, A, 25220169)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		j = A
		k = N
		l = O
		n = P
		o = Q
		p = 6
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	en = *(*int32)(unsafe.Add(a, _consts[50]))
	aI = en
	goto U
V:
	m.StepsLeft = b - 1
	Fn5041(m, aI, 25220078, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		j = aI
		k = bC
		l = bD
		n = bE
		o = bF
		p = 7
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4941(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aK, aL, aM, aN, aO, v, aP, aQ, aR, aS, aT, aU, c, d, ak int32
	var q, r, s, aV, aW, aX, aY, aZ, a0, a1, e, a2, a3, D, al, a4 int32
	var am, a5, a6, E, a7, a8, an, ao, ac, F, f, a9, G, ap, ad, ae int32
	var af, ba, aq, bb, bc, t, u, bd, ar, be, g, w, bf, as, at, x int32
	var ag, h, H, y, bg, T, ah, ai, bh, bi, bj, au, bk, av, bl, I int32
	var U, V, bm, bn, bo, bp, aw, ax, ay, az, aA, aB, aC, aD, bq, z int32
	var J, K, L, N, br, bs, bt, W, X, Y, Z, aa, bu, bv, ab, bw int32
	var bx, by, A, O, P, Q, R, S, bz, bA, bB, aE, aF, aG, aH, aI int32
	var aJ, bC, bD, aj, bE, bF, bG, i, j, k, l, n, o, p, bH, bI int32
	var bJ, bK, bL, bM, B, bN, bO, bP int32
	C = 0
	aK = m.G1
	if aK == 2 {
		goto f
	}
	c = l0
	d = l1
	ak = C
	q = C
	r = C
	s = C
g:
	aV = m.G1
	if aV == 2 {
		goto h
	}
	e = C
i:
	a2 = m.G1
	a3 = m.G1
	if a3 != 0 {
		goto j
	}
	D = base.B2i32(c == d)
k:
	if D != 0 {
		goto l
	}
	al = 1
m:
	if al != 0 {
		goto n
	}
	az = d
	aA = D
	aB = q
	aC = r
	aD = s
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	z = az
	J = aA
	K = aB
	L = aC
	N = aD
b:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 4) != 0 {
		goto q
	}
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	W = z
	X = J
	Y = K
	Z = L
	aa = N
e:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	ab = c
u:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 5) != 0 {
		goto v
	}
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	A = ab
	O = W
	P = X
	Q = Y
	R = Z
	S = aa
c:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 6) != 0 {
		goto y
	}
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	aE = A
	aF = O
	aG = P
	aH = Q
	aI = R
	aJ = S
B:
	bC = m.G1
	if bC == 0 {
		goto C
	}
	aj = aE
D:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 7) != 0 {
		goto E
	}
F:
	bG = m.G1
	if bG == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = aP
	d = aU
	ak = aQ
	q = aR
	r = aS
	s = aT
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = p
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = o
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	m.StepsLeft = b
	return 0
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	e = a1
	goto i
j:
	D = ak
	goto k
l:
	al = a2
	goto m
n:
	a4 = m.G1
	am = 0
	if base.B2i32(a4 == am)|base.B2i32(e == am) != 0 {
		goto H
	}
	E = D
I:
	a7 = m.G1
	if a7 == 0 {
		goto J
	}
	ac = E
	F = q
	f = r
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	ae = ac
	af = s
M:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 1) != 0 {
		goto N
	}
O:
	bc = m.G1
	if bc == 0 {
		goto P
	}
	t = ae
	u = af
Q:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	x = d
	ag = t
	h = F
	H = f
	y = u
S:
	bg = m.G1
	if bg == 0 {
		goto T
	}
	ai = ag
U:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 2) != 0 {
		goto V
	}
W:
	bj = m.G1
	if bj == 0 {
		goto X
	}
	au = ai
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	U = au
	V = H
aa:
	bm = m.G1
	if bm == 0 {
		goto ab
	}
ac:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 3) != 0 {
		goto ad
	}
d:
	bp = m.G1
	if bp == 0 {
		goto ae
	}
	ay = x
af:
	az = ay
	aA = U
	aB = h
	aC = V
	aD = y
	goto o
H:
	m.StepsLeft = b - 1
	a5 = Fn7598(m, c, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		i = c
		j = d
		k = D
		l = q
		n = r
		o = s
		p = 0
		goto a
	}
	E = a5
	goto I
J:
	if d == 0 {
		z = d
		J = E
		K = q
		L = r
		N = s
		goto b
	}
	if d&3 != 0 {
		z = d
		J = E
		K = q
		L = r
		N = s
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8&31 != 12 {
		z = d
		J = E
		K = q
		L = r
		N = s
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ao = an & -2
	ac = ao
	F = an
	f = ao
	goto K
L:
	G = ac
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = base.B2i32(G == 27747860)
	if G == 27747860 {
		t = G
		u = ap
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if ad != 0 {
		G = ad
		goto ag
	}
	ae = ad
	af = ap
	goto M
N:
	m.StepsLeft = b - 1
	Fn5081(m, f, 27747860)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bb = m.G1
	if bb == aq {
		i = c
		j = d
		k = ae
		l = F
		n = f
		o = af
		p = aq
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ar = d + 20
	if F&1 == 0 {
		goto ah
	}
	g = ar
ai:
	if g == 0 {
		W = g
		X = t
		Y = F
		Z = f
		aa = u
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w == 10 {
		W = g
		X = t
		Y = w
		Z = f
		aa = u
		goto e
	}
	if c == 0 {
		A = c
		O = g
		P = t
		Q = w
		R = f
		S = u
		goto c
	}
	if c&3 != 0 {
		A = c
		O = g
		P = t
		Q = w
		R = f
		S = u
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&31 != 12 {
		A = c
		O = g
		P = t
		Q = w
		R = f
		S = u
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = as & -2
	x = g
	ag = at
	h = w
	H = as
	y = at
	goto S
ah:
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	g = be
	goto ai
T:
	T = ag
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 27747860 {
		au = T
		goto Y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if ah != 0 {
		T = ah
		goto aj
	}
	ai = ah
	goto U
V:
	m.StepsLeft = b - 1
	Fn5081(m, y, 27747860)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		i = c
		j = x
		k = ai
		l = h
		n = H
		o = y
		p = 2
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	av = c + 20
	if H&1 == 0 {
		goto ak
	}
	I = av
al:
	if I == 0 {
		aE = c
		aF = x
		aG = I
		aH = h
		aI = H
		aJ = y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	U = I
	V = base.B2i32(h == 0)
	goto aa
ak:
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	I = bl
	goto al
ab:
	if V != 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5611(m, c, h)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		i = c
		j = x
		k = U
		l = h
		n = V
		o = y
		p = 3
		goto a
	}
	goto d
ae:
	aw = 4
	ax = *(*int32)(unsafe.Add(a, uint32(x+aw)))
	*(*int32)(unsafe.Add(a, uint32(U+aw))) = ax
	ay = ax
	goto af
p:
	m.StepsLeft = b
	return c
q:
	m.StepsLeft = b - 1
	Fn5082(m, z, 25234650)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		i = c
		j = z
		k = J
		l = K
		n = L
		o = N
		p = 4
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bv = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = bv
	goto u
v:
	m.StepsLeft = b - 1
	Fn5041(m, ab, 25234618, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		i = ab
		j = W
		k = X
		l = Y
		n = Z
		o = aa
		p = 5
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn5082(m, A, 25234650)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		i = A
		j = O
		k = P
		l = Q
		n = R
		o = S
		p = 6
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bD = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = bD
	goto D
E:
	m.StepsLeft = b - 1
	Fn5041(m, aj, 25234638, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = aj
		j = aF
		k = aG
		l = aH
		n = aI
		o = aJ
		p = 7
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5199(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a8, a9, ba, bb, bc, f, bd, be, bf, bg, bh, bi, bj, bk, i int32
	var ai, t, aj, I, u, v, w, bl, bm, bn, bo, bp, bq, br, x, bs int32
	var ak, al, J, j, bt, am, k, bu, bv, bw, bx, by, p, bz, bA, bB int32
	var bC, bD, an, ao, ap, K, y, bE, bF, bG, bH, bI, bJ, bK, z, bL int32
	var bM, aq, bN, bO, q, A, B, bP, ar, bQ, as, bR, bS, L, bT, C int32
	var bU, at, D, bV, bW, au, bX, r, bY, av, aw, N, O, bZ, b0, b1 int32
	var ax, b2, ay, b3, P, Q, R, S, b4, b5, b6, b7, b8, b9, s, ca int32
	var cb, cc, az, cd, l, ce, E, cf, cg, F, ch, ci, aA, cj, aB, aC int32
	var ck, aD, n, aE, aF, T, U, aG, d, G, cl, V, aH, cm, cn, aI int32
	var c, W, aJ, aK, aL, aM, aN, o, X, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, co, g, cp, cq, cr, cs, ct, cu, a1, a2 int32
	var Y, a3, cv, Z, a4, a5, cw, a6, H, cx, cy, cz, a7, cA, cB, aa int32
	var ab, ac, ad, ae, af, ag, ah, cC, cD, cE, cF, cG, cH, h, cI, cJ int32
	var cK int32
	e = 0
	a8 = m.G1
	if a8 == 2 {
		goto f
	}
	i = l0
	ai = e
	t = e
	aj = e
	I = e
	u = e
	v = e
	w = e
g:
	bl = m.G1
	if bl == 2 {
		goto h
	}
	x = e
i:
	bs = m.G1
	if bs == 0 {
		goto j
	}
	J = ai
	j = aj
k:
	bt = m.G1
	am = 0
	if base.B2i32(bt == am)|base.B2i32(x == am) != 0 {
		goto l
	}
	l = I
m:
	ce = m.G1
	if ce != 0 {
		goto n
	}
	E = base.B2i32(i&2 == 0)
o:
	cf = m.G1
	if cf == 0 {
		goto p
	}
	F = E
q:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(x == 1) != 0 {
		goto r
	}
	aB = F
s:
	aC = aB
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	n = aC
	aE = t
	aF = u
	T = v
	U = w
v:
	aG = i
	d = aE
	G = aF
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = m.G1
	if cl == 0 {
		goto x
	}
	H = aG
y:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(x == 2) != 0 {
		goto z
	}
	a7 = H
A:
	cA = m.G1
	if cA == 0 {
		goto B
	}
a:
	cB = m.G1
	if cB == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = bd
	ai = bk
	t = be
	aj = bf
	I = bg
	u = bh
	v = bi
	w = bj
	goto g
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = ah
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ag
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 32
	m.StepsLeft = b
	return 0
h:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	x = br
	goto i
j:
	ak = m.G0
	al = ak - 16
	m.G0 = al
	J = ak
	j = al
	goto k
l:
	k = 0
	bu = m.G1
	if bu == 2 {
		goto D
	}
	an = k
	ao = k
	ap = k
	K = k
	y = k
E:
	bE = m.G1
	if bE == 2 {
		goto F
	}
	z = k
G:
	bL = m.G1
	if bL == 0 {
		goto H
	}
	q = an
	A = ao
	B = ap
I:
	bP = m.G1
	if A != 0 {
		goto J
	}
	ar = 1
K:
	if ar != 0 {
		goto L
	}
	C = q
M:
	bU = m.G1
	if bU == 0 {
		goto N
	}
	D = A
O:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(z == 1) != 0 {
		goto P
	}
	r = C
Q:
	bY = m.G1
	if bY == 0 {
		goto R
	}
	N = D
	O = y
S:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(z == 2) != 0 {
		goto T
	}
	ax = K
U:
	b2 = m.G1
	if b2 == 0 {
		goto V
	}
W:
	ay = r
X:
	b3 = m.G1
	if b3 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cd = m.G1
	if cd == 1 {
		aa = i
		ab = J
		ac = t
		ad = I
		ae = u
		af = v
		ag = w
		ah = 0
		goto b
	}
	l = az
	goto m
D:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	bA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	an = bz
	ao = bD
	ap = bA
	K = bC
	y = bB
	goto E
c:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = S
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = K
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
	az = 0
	goto d
F:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	z = bK
	goto G
H:
	bM = m.G0
	aq = bM - 16
	m.G0 = aq
	bN = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	bO = Fn5760(m, 24)
	a = m.M
	b = m.StepsLeft
	q = bN
	A = base.B2i32(bO == 0)
	B = aq
	goto I
J:
	ar = bP
	goto K
L:
	bQ = m.G1
	as = 0
	if base.B2i32(bQ == as)|base.B2i32(z == as) != 0 {
		goto Z
	}
	L = q
aa:
	bT = m.G1
	if bT == 0 {
		ay = L
		goto X
	}
	C = L
	goto M
Z:
	m.StepsLeft = b - 1
	bR = Fn5607(m, q, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		P = q
		Q = A
		R = y
		S = 0
		goto c
	}
	L = bR
	goto aa
N:
	m.StepsLeft = b - 1
	at = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = at
	D = at
	goto O
P:
	m.StepsLeft = b - 1
	bW = Fn5606(m, D, C, 7, 24)
	a = m.M
	b = m.StepsLeft
	au = 1
	bX = m.G1
	if bX == au {
		P = C
		Q = D
		R = y
		S = au
		goto c
	}
	r = bW
	goto Q
R:
	av = r + 20
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = r + 12
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	N = av
	O = aw
	goto S
T:
	m.StepsLeft = b - 1
	b0 = Fn5704(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		P = r
		Q = N
		R = O
		S = 2
		goto c
	}
	ax = b0
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = ax
	goto W
Y:
	m.G0 = B + 16
	az = ay
	goto d
n:
	E = J
	goto o
p:
	if E != 0 {
		aC = E
		goto t
	}
	m.StepsLeft = b - 1
	cg = Fn9959(m, 154)
	a = m.M
	b = m.StepsLeft
	F = cg
	goto q
r:
	m.StepsLeft = b - 1
	ci = Fn3989(m, l, F)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cj = m.G1
	if cj == aA {
		aa = i
		ab = F
		ac = t
		ad = l
		ae = u
		af = v
		ag = w
		ah = aA
		goto b
	}
	aB = ci
	goto s
u:
	aD = int32(uint32(i) >> 2)
	n = aD
	aE = 0
	aF = 7
	T = i & 1
	U = aD * 12
	goto v
x:
	if T != 0 {
		goto ab
	}
	V = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = V
	aH = V + 20
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(V+16))))
	if cm&1 != 0 {
		goto ac
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cn
ad:
	c = aI + 8
	W = U + c
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aJ == 0 {
		goto ae
	}
	aK = 1
	aL = aJ
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = aK + 1
	aN = *(*int32)(unsafe.Add(a, uint32(aL*12+c)))
	if aN != 0 {
		aK = aM
		aL = aN
		goto af
	}
	o = aM
ag:
	if uint32(o) <= uint32(d) {
		goto a
	}
	X = o - 1
	if uint32(X) <= uint32(d) {
		Y = n
		goto e
	}
	if (d^-1+o)&7 != 0 {
		goto ah
	}
	aW = n
	aX = X
	aY = W
ai:
	if uint32(o-d-2) < 7 {
		Y = aW
		goto e
	}
	aZ = aX
	a0 = aY
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	g = 12
	cp = *(*int32)(unsafe.Add(a, uint32(co*g+c)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp*g+c)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq*g+c)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr*g+c)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs*g+c)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct*g+c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cu*g+c)))
	a2 = aZ - 8
	if uint32(d) < uint32(a2) {
		aZ = a2
		a0 = a1*g + c
		goto aj
	}
	Y = a1
e:
	a3 = 12
	cv = *(*int32)(unsafe.Add(a, uint32(Y*a3+c+4)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + a3
	Z = cv
ak:
	a4 = Z & 1
	a5 = a4 | Z<<3 | 10
	if a4 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	cw = Fn9959(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = cw
am:
	H = a6
	goto y
ab:
	if n == 0 {
		goto a
	}
	if d == 0 {
		Z = n
		goto ak
	}
	goto a
ac:
	aI = aH
	goto ad
ae:
	o = 1
	goto ag
ah:
	aO = (o + G) & 7
	aP = X
	aQ = W
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	aS = aP - aR
	aT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aU = aT*12 + c
	aV = aO - aR
	if aV != 0 {
		aO = aV
		aP = aS
		aQ = aU
		goto an
	}
	aW = aT
	aX = aS
	aY = aU
	goto ai
al:
	a6 = a5<<8 | 14
	goto am
z:
	m.StepsLeft = b - 1
	cy = Fn3989(m, l, H)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aa = H
		ab = n
		ac = d
		ad = l
		ae = G
		af = T
		ag = U
		ah = 2
		goto b
	}
	a7 = cy
	goto A
B:
	aG = a7
	d = d + 1
	G = G + 7
	goto w
C:
	m.G0 = j + 16
	m.StepsLeft = b
	return l
}
func Fn5223(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bI, bJ, bK, bL, bM, s, bN, bO, bP, bQ, bR, ar, as, at, l int32
	var n, bS, bT, bU, bV, bW, bX, bY, c, bZ, b0, au, b1, j, d, k int32
	var b2, av, b3, aw, b4, b5, ax, b6, b7, ay, b8, b9, ca, cb, cc, cd int32
	var ce, Q, cf, cg, ch, ci, cj, ck, cl, R, cm, az, cn, co, cp, aA int32
	var cq, E, cr, aB, cs, ct, t, aC, cu, cv, cw, cx, cy, aD, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, aE, cI, cJ, cK, cL, cM, cN, cO, S int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, aF, cX, cY, F, cZ, c0, c1, aG int32
	var c2, c3, c4, c5, c6, c7, aH, c8, c9, da, db, dc, dd, de, T, df int32
	var dg, dh, di, dj, aI, dk, dl, aJ, aK, dm, dn, do, dp, dq, dr, ds int32
	var G, dt, aL, H, U, du, aM, aN, dv, dw, V, dx, dy, aO, dz, o int32
	var dA, aP, dB, dC, W, dD, dE, dF, dG, X, Y, dH, dI, dJ, dK, dL int32
	var dM, aQ, dN, dO, dP, dQ, dR, aR, dS, dT, dU, dV, dW, dX, dY, Z int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, aS, d7, d8, aT, d9, ea, eb, ec int32
	var ed, ee, aU, ef, eg, eh, ei, ej, ek, el, aV, em, en, eo, ep, eq int32
	var er, es, aa, et, eu, ev, ew, ex, ey, ez, ab, eA, aW, eB, eC, ac int32
	var eD, eE, aX, eF, aY, aZ, eG, eH, eI, eJ, eK, a0, eL, eM, eN, eO int32
	var eP, eQ, eR, u, ad, a1, a2, a3, a4, eS, eT, a5, a6, eU, a7, ae int32
	var af, I, v, p, eV, eW, eX, q, eY, eZ, a8, e0, e1, e2, e3, e4 int32
	var a9, e5, e6, J, ba, e7, e8, ag, e9, fa, fb, fc, fd, fe, ff, fg int32
	var bb, fh, fi, bc, fj, fk, fl, fm, fn, fo, fp, bd, fq, fr, fs, be int32
	var ft, ah, fu, w, fv, fw, x, fx, y, fy, fz, fA, fB, fC, K, fD int32
	var fE, fF, fG, z, bf, bg, bh, fH, fI, fJ, fK, fL, fM, fN, bi, fO int32
	var fP, bj, bk, bl, bm, fQ, bn, bo, bp, fR, fS, fT, ai, bq, aj, ak int32
	var al, br, bs, am, fU, bt, fV, fW, fX, fY, fZ, f0, f1, f2, L, f3 int32
	var f4, f5, bu, f6, an, f7, bv, A, f8, bw, bx, N, O, f9, ga, gb int32
	var gc, gd, ge, by, gf, gg, gh, gi, bz, bA, bB, B, bC, bD, bE, gj int32
	var gk, ao, gl, bF, ap, aq, bG, gm, C, gn, gp, P, gq, bH, gr, e int32
	var f, g, h, i, gs, gt, gu, gv, gw, gx, D, gy, gz, gA int32
	r = 0
	bI = m.G1
	if bI == 2 {
		goto o
	}
	ar = r
	as = r
	at = r
	l = r
	n = r
p:
	bS = m.G1
	if bS == 2 {
		goto q
	}
	c = r
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	j = ar
	d = as
	k = at
t:
	b2 = m.G1
	if j != 0 {
		goto u
	}
	av = 1
v:
	if av != 0 {
		goto w
	}
	bH = k
x:
	gr = m.G1
	if gr == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 20
	bM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ar = bN
	as = bR
	at = bQ
	l = bO
	n = bP
	goto p
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = i
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = h
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 20
	m.StepsLeft = b
	return 0
q:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	c = bY
	goto r
s:
	b0 = m.G0
	au = b0 - 32
	m.G0 = au
	b1 = *(*int32)(unsafe.Add(a, _consts[53]))
	j = b1
	d = au
	k = 0
	goto t
u:
	av = b2
	goto v
w:
	b3 = m.G1
	aw = 0
	if base.B2i32(b3 == aw)|base.B2i32(c == aw) != 0 {
		goto z
	}
A:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(c == 1) != 0 {
		goto B
	}
C:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(c == 2) != 0 {
		goto D
	}
E:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(c == 3) != 0 {
		goto F
	}
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(c == 4) != 0 {
		goto H
	}
I:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(c == 5) != 0 {
		goto J
	}
K:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 6) != 0 {
		goto L
	}
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(c == 7) != 0 {
		goto N
	}
O:
	eR = m.G1
	if eR == 0 {
		goto P
	}
	af = j
	I = k
	v = l
	p = n
Q:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(c == 8) != 0 {
		goto R
	}
	q = af
S:
	eY = m.G1
	if eY == 0 {
		goto T
	}
U:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(c == 9) != 0 {
		goto V
	}
	ah = I
W:
	fu = m.G1
	if fu != 0 {
		goto X
	}
	w = base.B2i32(ah == 0)
Y:
	fv = m.G1
	if fv == 0 {
		goto Z
	}
	x = v
aa:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(c == 10) != 0 {
		goto ab
	}
	an = w
ac:
	f7 = m.G1
	if f7 == 0 {
		B = q
		bC = an
		bD = x
		bE = p
		goto ad
	}
	bv = an
	A = x
ae:
	f8 = m.G1
	if f8 == 0 {
		goto af
	}
	N = q
	O = bv
ag:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(c == 11) != 0 {
		goto ah
	}
ai:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(c == 12) != 0 {
		goto aj
	}
ak:
	gd = m.G1
	if gd == 0 {
		goto al
	}
	bz = N
	bA = O
	bB = p
am:
	B = bz
	bC = bA
	bD = A
	bE = bB
ad:
	gj = m.G1
	if gj == 0 {
		goto an
	}
ao:
	bH = bC
	goto x
z:
	m.StepsLeft = b - 1
	Fn11199(m)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		e = j
		f = k
		g = l
		h = n
		i = 0
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn9318(m)
	a = m.M
	b = m.StepsLeft
	ax = 1
	b6 = m.G1
	if b6 == ax {
		e = j
		f = k
		g = l
		h = n
		i = ax
		goto a
	}
	goto C
D:
	ay = 0
	b8 = m.G1
	if b8 == 2 {
		goto ap
	}
	Q = ay
aq:
	cf = m.G1
	if cf == 2 {
		goto ar
	}
	R = ay
as:
	cm = m.G1
	az = 0
	if base.B2i32(cm == az)|base.B2i32(R == az) != 0 {
		goto at
	}
au:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(R == 1) != 0 {
		goto av
	}
	E = Q
aw:
	cr = m.G1
	if cr == 0 {
		goto ax
	}
e:
	cE = m.G1
	if cE == 1 {
		e = j
		f = k
		g = l
		h = n
		i = 2
		goto a
	}
	goto E
ap:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	Q = ce
	goto aq
f:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aC
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aD = 4
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aD
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = Q
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aD
	goto e
ar:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	R = cl
	goto as
at:
	m.StepsLeft = b - 1
	Fn5729(m, 28501396)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aC = 0
		goto f
	}
	goto au
av:
	m.StepsLeft = b - 1
	cp = Fn5198(m, 1023)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cq = m.G1
	if cq == aA {
		aC = aA
		goto f
	}
	E = cp
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[52])) = E
	aB = E + 20
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if cs&1 == 0 {
		goto ay
	}
	t = aB
az:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*int32)(unsafe.Add(a, _consts[54])) = t
	*(*int64)(unsafe.Add(a, uint32(t+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(t+16))) = 0
	goto e
ay:
	ct = *(*int32)(unsafe.Add(a, uint32(aB)))
	t = ct
	goto az
F:
	m.StepsLeft = b - 1
	Fn7145(m)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		e = j
		f = k
		g = l
		h = n
		i = 3
		goto a
	}
	goto G
H:
	aE = 0
	cI = m.G1
	if cI == 2 {
		goto aA
	}
	S = aE
aB:
	cP = m.G1
	cQ = m.G1
	if cQ == 2 {
		goto aC
	}
	aF = aE
aD:
	if base.B2i32(cP == 0)|base.B2i32(aF == 0) != 0 {
		goto aE
	}
	F = S
aF:
	cZ = m.G1
	if cZ == 0 {
		goto aG
	}
g:
	dd = m.G1
	if dd == 1 {
		e = j
		f = k
		g = l
		h = n
		i = 4
		goto a
	}
	goto I
aA:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	S = cO
	goto aB
aH:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + aH
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = S
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + aH
	goto g
aC:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aF = cW
	goto aD
aE:
	m.StepsLeft = b - 1
	cX = Fn12540(m, 25304338)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aH
	}
	F = cX
	goto aF
aG:
	if F == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	c0 = Fn12681(m, F)
	a = m.M
	b = m.StepsLeft
	if c0 != 1 {
		goto h
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if c1 == 49 {
		aG = 28490360
		goto aI
	}
h:
	aG = 28490361
aI:
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(c2)
	goto g
J:
	T = 0
	df = m.G1
	if df == 2 {
		goto aJ
	}
	aJ = T
	aK = T
aK:
	dm = m.G1
	if dm == 2 {
		goto aL
	}
	G = T
aM:
	dt = m.G1
	if dt == 0 {
		goto aN
	}
	H = aJ
	U = aK
aO:
	du = m.G1
	aM = 0
	if base.B2i32(du == aM)|base.B2i32(G == aM) != 0 {
		goto aP
	}
	V = H
aQ:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(G == 1) != 0 {
		goto aR
	}
	o = V
aS:
	dA = m.G1
	if dA == 0 {
		goto aT
	}
aU:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(G == 2) != 0 {
		goto aV
	}
aW:
	dF = m.G1
	if dF == 0 {
		goto aX
	}
i:
	dQ = m.G1
	if dQ == 1 {
		e = j
		f = k
		g = l
		h = n
		i = 5
		goto a
	}
	goto K
aJ:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 8
	dj = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(aI)))
	dl = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = dk
	aK = dl
	goto aK
c:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = Y
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = X
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = U
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	goto i
aL:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	G = ds
	goto aM
aN:
	aL = *(*int32)(unsafe.Add(a, _consts[53]))
	H = aL + 628
	U = aL
	goto aO
aP:
	aN = 0
	m.StepsLeft = b - 1
	dv = Fn9372(m, H, 27870480, aN)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		X = H
		Y = aN
		goto c
	}
	V = dv
	goto aQ
aR:
	m.StepsLeft = b - 1
	dy = Fn5617(m, 0, 12, 27870152)
	a = m.M
	b = m.StepsLeft
	aO = 1
	dz = m.G1
	if dz == aO {
		X = V
		Y = aO
		goto c
	}
	o = dy
	goto aS
aT:
	aP = o + 20
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if dB&1 == 0 {
		goto aY
	}
	W = aP
aZ:
	*(*int64)(unsafe.Add(a, uint32(W))) = 0
	*(*int32)(unsafe.Add(a, uint32(W+8))) = 0
	goto aU
aY:
	dC = *(*int32)(unsafe.Add(a, uint32(aP)))
	W = dC
	goto aZ
aV:
	m.StepsLeft = b - 1
	Fn5622(m, o)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		X = o
		Y = 2
		goto c
	}
	goto aW
aX:
	dG = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = dG | 256
	m.StepsLeft = b - 1
	Fn5717(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U+716))) = o
	goto i
L:
	aR = 0
	dS = m.G1
	if dS == 2 {
		goto a0
	}
	Z = aR
a1:
	dZ = m.G1
	d0 = m.G1
	if d0 == 2 {
		goto a2
	}
	aS = aR
a3:
	if base.B2i32(dZ == 0)|base.B2i32(aS == 0) != 0 {
		goto a4
	}
	aT = Z
a5:
	d9 = m.G1
	if d9 == 0 {
		goto a6
	}
j:
	ek = m.G1
	if ek == 1 {
		e = j
		f = k
		g = l
		h = n
		i = 6
		goto a
	}
	goto M
a0:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	Z = dY
	goto a1
a7:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + aU
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = Z
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + aU
	goto j
a2:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aS = d6
	goto a3
a4:
	m.StepsLeft = b - 1
	d7 = Fn9379(m)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto a7
	}
	aT = d7
	goto a5
a6:
	*(*int32)(unsafe.Add(a, _consts[55])) = aT
	goto j
N:
	aV = 0
	em = m.G1
	if em == 2 {
		goto a8
	}
	aa = aV
a9:
	et = m.G1
	if et == 2 {
		goto ba
	}
	ab = aV
bb:
	eA = m.G1
	aW = 0
	if base.B2i32(eA == aW)|base.B2i32(ab == aW) != 0 {
		goto bc
	}
	ac = aa
bd:
	eD = m.G1
	if eD == 0 {
		goto be
	}
bf:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(ab == 1) != 0 {
		goto bg
	}
k:
	eQ = m.G1
	if eQ == 1 {
		e = j
		f = k
		g = l
		h = n
		i = 7
		goto a
	}
	goto O
a8:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	aa = es
	goto a9
l:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = aZ
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	a0 = 4
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + a0
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = aY
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + a0
	goto k
ba:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ab = ez
	goto bb
bc:
	m.StepsLeft = b - 1
	eB = Fn9453(m, 27864144, 8192)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		aY = aa
		aZ = 0
		goto l
	}
	ac = eB
	goto bd
be:
	*(*int32)(unsafe.Add(a, _consts[56])) = ac
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn5729(m, 28507696)
	a = m.M
	b = m.StepsLeft
	aX = 1
	eF = m.G1
	if eF == aX {
		aY = ac
		aZ = aX
		goto l
	}
	goto k
P:
	u = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 10
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	a1 = 12
	a2 = *(*int32)(unsafe.Add(a, uint32(u+a1)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(u+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+16)))
	eS = *(*int32)(unsafe.Add(a, uint32(a4+44)))
	eT = *(*int32)(unsafe.Add(a, uint32(a3+a1)))
	a5 = base.B2i32(eS != eT)
	if a5 == ad {
		goto bh
	}
	a7 = a5
	ae = ad
bi:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ae
	af = a7
	I = ae
	v = u
	p = a2
	goto Q
bh:
	a6 = a4 + 48
	eU = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = a6
	ae = eU
	goto bi
R:
	m.StepsLeft = b - 1
	eW = Fn5780(m, 98328)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		e = af
		f = I
		g = v
		h = p
		i = 8
		goto a
	}
	q = eW
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	goto U
V:
	a8 = 0
	e0 = m.G1
	if e0 == 2 {
		goto bj
	}
	J = q
	ba = a8
bk:
	e7 = m.G0
	e8 = m.G1
	if e8 != 0 {
		goto bl
	}
	ag = e7
bm:
	e9 = m.G1
	fa = m.G1
	if fa == 2 {
		goto bn
	}
	bb = a8
bo:
	if base.B2i32(e9 == 0)|base.B2i32(bb == 0) != 0 {
		goto bp
	}
	bc = J
bq:
	fj = m.G1
	if fj == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ft = m.G1
	if ft == 1 {
		e = q
		f = I
		g = v
		h = p
		i = 9
		goto a
	}
	ah = be
	goto W
bs:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = J
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ag
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 8
	be = 0
	goto m
bj:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	e6 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	J = e5
	ba = e6
	goto bk
bl:
	ag = ba
	goto bm
bn:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bb = fg
	goto bo
bp:
	m.StepsLeft = b - 1
	fh = Fn12365(m, J)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto bs
	}
	bc = fh
	goto bq
br:
	m.G0 = ag
	be = bc
	goto m
X:
	w = ah
	goto Y
Z:
	if w != 0 {
		bv = w
		A = v
		goto ae
	}
	fw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	x = fw
	goto aa
ab:
	y = 0
	fy = m.G1
	if fy == 2 {
		goto bt
	}
	z = x
	bf = y
	bg = y
	bh = y
bu:
	fH = m.G1
	if fH == 2 {
		goto bv
	}
	bi = y
bw:
	fO = m.G1
	fP = m.G1
	if fP != 0 {
		goto bx
	}
	bj = 12
	bk = *(*int32)(unsafe.Add(a, uint32(z+bj)))
	bl = 16
	bm = bk + bl
	fQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(z+28)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+bl)))
	fR = *(*int32)(unsafe.Add(a, uint32(bp+44)))
	fS = *(*int32)(unsafe.Add(a, uint32(bo+bj)))
	if fR == fS {
		goto by
	}
	ai = bn
bz:
	bq = *(*int32)(unsafe.Add(a, uint32(bk+20)))
	aj = fQ
	ak = bq
	al = ai
	br = base.B2i32(ai == bq)
bA:
	if br != 0 {
		goto bB
	}
	bs = 1
bC:
	am = 0
	fU = m.G1
	if base.B2i32(fU == am)|base.B2i32(bi == am) != 0 {
		goto bD
	}
	bt = am
bE:
	if bt != 0 {
		goto bF
	}
bG:
	fW = m.G1
	if fW == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f6 = m.G1
	if f6 == 1 {
		e = q
		f = w
		g = x
		h = p
		i = 10
		goto a
	}
	an = bu
	goto ac
bt:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 16
	fC = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(K)))
	fE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	z = fD
	bf = fG
	bg = fE
	bh = fF
	goto bu
bI:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = 0
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(L))) = z
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aj
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 16
	bu = 0
	goto n
bv:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	bi = fN
	goto bw
bx:
	aj = bf
	ak = bg
	al = bh
	br = y
	goto bA
by:
	fT = *(*int32)(unsafe.Add(a, uint32(bp+48)))
	ai = fT
	goto bz
bB:
	bs = fO
	goto bC
bD:
	bt = bs
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn11449(m, z, ak, al)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		goto bI
	}
	goto bG
bH:
	bu = aj
	goto n
af:
	bw = A + 12
	bx = d + 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	N = bw
	O = bx
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn6249(m)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		e = N
		f = O
		g = A
		h = p
		i = 11
		goto a
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn9054(m)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		e = N
		f = O
		g = A
		h = p
		i = 12
		goto a
	}
	goto ak
al:
	ge = *(*int32)(unsafe.Add(a, _consts[53]))
	by = ge + 200
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	gg = gf | 1
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(gg)
	gh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = gi
	bA = 0
	bB = gh
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(bD+12))) = bE
	gk = m.G0
	ao = gk - 16
	m.G0 = ao
	if B == 0 {
		goto d
	}
	gl = *(*int32)(unsafe.Add(a, _consts[53]))
	if gl != 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn12697(m, B)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = ao + 16
	goto ao
bJ:
	bF = *(*int32)(unsafe.Add(a, _consts[44]))
	if bF == 0 {
		goto bK
	}
	C = bF
bL:
	if C == 0 {
		P = C
		goto b
	}
	gn = *(*int32)(unsafe.Add(a, _consts[58]))
	if gn != 0 {
		P = C
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(C+328)))
	m.StepsLeft = b - 1
	Fn5705(m, gp, B)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	gq = Fn5587(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, gq, B)
	a = m.M
	b = m.StepsLeft
	goto d
bK:
	m.StepsLeft = b - 1
	ap = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ap
	aq = 0
	if ap == aq {
		P = aq
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	if bG == 0 {
		P = aq
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	C = gm
	goto bL
y:
	m.G0 = d + 32
	m.StepsLeft = b
	return bH
}
func Fn5231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, a5, a6, a7, a8, a9, w, ba, bb, bc, bd, be, bf, d, f, D int32
	var ax, ay, e, bg, bh, bi, bj, bk, bl, bm, g, bn, ab, h, bo, ac int32
	var bp, bq, br, bs, L, bt, az, bu, bv, ad, bw, E, bx, by, N, bz int32
	var bA, bB, bC, bD, bE, aA, bF, bG, O, ae, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, aB, bP, bQ, aC, bR, bS, bT, bU, bV, bW, bX, aD, bY, bZ int32
	var b0, aE, aF, b1, x, b2, aG, i, c, b3, b4, P, b5, b6, b7, af int32
	var b8, r, b9, ca, Q, cb, cc, cd, ce, cf, cg, aH, ch, ci, R, ag int32
	var cj, ck, cl, cm, cn, co, cp, cq, aI, cr, cs, aJ, ct, cu, cv, cw int32
	var cx, cy, cz, aK, cA, cB, cC, aL, cD, s, cE, cF, t, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, u, cO, cP, cQ, cR, cS, cT, cU, aM, cV, cW int32
	var aN, aO, aP, F, aQ, S, cX, aR, ah, cY, ai, aS, cZ, aj, c0, aT int32
	var aU, c1, c2, c3, c4, c5, c6, c7, aV, c8, c9, da, db, dc, aW, dd int32
	var ak, de, y, z, T, df, dg, A, U, dh, di, dj, al, dk, dl, V int32
	var W, dm, dn, do, dp, dq, dr, aX, ds, dt, X, am, du, dv, dw, dx int32
	var dy, dz, dA, dB, aY, dC, dD, aZ, dE, dF, dG, dH, dI, dJ, dK, a0 int32
	var dL, dM, dN, a1, dO, G, dP, an, ao, ap, a2, aq, ar, dQ, as, dR int32
	var dS, dT, a3, B, H, v, I, J, dU, at, au, av, dV, a4, Y, aw int32
	var Z, dW, aa, dX, j, k, l, n, o, p, q, dY, dZ, d0, d1, d2 int32
	var d3, C, d4, d5, d6 int32
	K = 0
	a5 = m.G1
	if a5 == 2 {
		goto o
	}
	d = l0
	f = l1
	D = l2
	ax = K
	ay = K
	e = K
p:
	bg = m.G1
	if bg == 2 {
		goto q
	}
	g = K
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	ab = ax
	h = ay
t:
	bo = m.G1
	if bo == 0 {
		goto u
	}
	ac = ab
v:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	L = ac
x:
	bt = m.G1
	az = 0
	if base.B2i32(bt == az)|base.B2i32(g == az) != 0 {
		goto y
	}
	ad = L
z:
	bw = m.G1
	if bw != 0 {
		goto A
	}
	E = base.B2i32(ad == 0)
B:
	bx = m.G1
	if bx == 0 {
		goto C
	}
	N = D
D:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
	x = d
F:
	b2 = m.G1
	if b2 == 0 {
		goto G
	}
	i = x
	c = N
H:
	b3 = m.G1
	if b3 == 0 {
		goto I
	}
	P = E
J:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	af = P
L:
	b8 = m.G1
	if b8 != 0 {
		goto M
	}
	r = base.B2i32(af == 0)
N:
	b9 = m.G1
	if b9 == 0 {
		goto O
	}
	Q = f
P:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	s = e
R:
	cE = m.G1
	if cE == 0 {
		goto S
	}
	t = Q
T:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
	ak = i
V:
	de = m.G1
	if de == 0 {
		goto W
	}
	y = ak
	z = t
	T = s
X:
	df = m.G1
	if df == 0 {
		goto Y
	}
	A = r
	U = h
Z:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	al = U
ab:
	dk = m.G1
	if dk == 0 {
		goto ac
	}
	V = al
	W = T
ad:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 6) != 0 {
		goto ae
	}
	G = W
af:
	dP = m.G1
	if dP == 0 {
		goto ag
	}
	an = y
	ao = z
	ap = c
	a2 = A
	aq = V
	ar = G
ah:
	dQ = m.G1
	if dQ != 0 {
		goto ai
	}
	as = 2
aj:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(g == 7) != 0 {
		goto ak
	}
	a3 = aq
al:
	B = ao
	H = ap
	v = as
	I = a3
	J = ar
b:
	dU = m.G1
	if dU == 0 {
		goto am
	}
	at = H
	au = v
	av = J
f:
	dV = m.G1
	if dV != 0 {
		goto an
	}
	a4 = 5
ao:
	Y = at
	aw = av
	Z = a4
g:
	dW = m.G1
	if dW == 0 {
		goto ap
	}
aq:
	aa = Z
d:
	dX = m.G1
	if dX == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 24
	a9 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	bb = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+16))
	be = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = ba
	f = bf
	D = bb
	ax = bc
	ay = bd
	e = be
	goto p
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = q
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = p
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 24
	m.StepsLeft = b
	return 0
q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	g = bm
	goto r
s:
	ab = 0
	h = base.B2i32(d == 2)
	goto t
u:
	if h != 0 {
		aa = ab
		goto d
	}
	ac = base.B2i32(d == 0)
	goto v
w:
	if ac != 0 {
		goto h
	}
	if d&3 != 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq&31 == 26 {
		br = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
		B = f
		H = D
		v = 2
		I = br
		J = e
		goto b
	}
h:
	bs = *(*int32)(unsafe.Add(a, _consts[59]))
	L = bs
	goto x
y:
	m.StepsLeft = b - 1
	bu = Fn7603(m, d, L)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		j = d
		k = f
		l = D
		n = L
		o = h
		p = e
		q = 0
		goto a
	}
	ad = bu
	goto z
A:
	E = ad
	goto B
C:
	if E != 0 {
		i = d
		c = D
		goto H
	}
	by = *(*int32)(unsafe.Add(a, _consts[61]))
	N = by
	goto D
E:
	bA = m.G1
	if bA == 2 {
		goto as
	}
	O = d
	ae = N
at:
	bH = m.G1
	bI = m.G1
	if bI == 2 {
		goto au
	}
	aB = 0
av:
	if base.B2i32(bH == 0)|base.B2i32(aB == 0) != 0 {
		goto aw
	}
	aC = O
ax:
	bR = m.G1
	if bR == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aF = 1
	b1 = m.G1
	if b1 == aF {
		j = d
		k = f
		l = N
		n = E
		o = h
		p = e
		q = aF
		goto a
	}
	x = aE
	goto F
as:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(aA)))
	bG = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	O = bF
	ae = bG
	goto at
az:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = O
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ae
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	aE = 0
	goto i
au:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aB = bO
	goto av
aw:
	m.StepsLeft = b - 1
	bP = Fn10647(m, O, ae, 2)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto az
	}
	aC = bP
	goto ax
ay:
	aE = aC
	goto i
G:
	aG = base.B2i32(x&1 == 0)
	if x&1 == 0 {
		an = x
		ao = f
		ap = aG
		a2 = E
		aq = h
		ar = e
		goto ah
	}
	B = f
	H = aG
	v = 2
	I = x >> 1
	J = e
	goto b
I:
	b4 = *(*int32)(unsafe.Add(a, _consts[60]))
	P = b4
	goto J
K:
	m.StepsLeft = b - 1
	b6 = Fn7603(m, i, P)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		j = i
		k = f
		l = c
		n = P
		o = h
		p = e
		q = 2
		goto a
	}
	af = b6
	goto L
M:
	r = af
	goto N
O:
	if r != 0 {
		y = i
		z = f
		T = e
		goto X
	}
	ca = *(*int32)(unsafe.Add(a, _consts[62]))
	Q = ca
	goto P
Q:
	cc = m.G1
	if cc == 2 {
		goto aA
	}
	R = i
	ag = Q
aB:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto aC
	}
	aI = 0
aD:
	if base.B2i32(cj == 0)|base.B2i32(aI == 0) != 0 {
		goto aE
	}
	aJ = R
aF:
	ct = m.G1
	if ct == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cD = m.G1
	if cD == 1 {
		j = i
		k = Q
		l = c
		n = r
		o = h
		p = e
		q = 3
		goto a
	}
	s = aL
	goto R
aA:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aH)))
	ci = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	R = ch
	ag = ci
	goto aB
aH:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = R
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ag
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aL = 0
	goto j
aC:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aI = cq
	goto aD
aE:
	m.StepsLeft = b - 1
	cr = Fn10647(m, R, ag, 2)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto aH
	}
	aJ = cr
	goto aF
aG:
	aL = aJ
	goto j
S:
	if s == 23 {
		at = c
		au = r
		av = s
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, _consts[60]))
	t = cF
	goto T
U:
	cH = m.G1
	if cH == 2 {
		goto aI
	}
	u = i
aJ:
	cO = m.G1
	if cO == 2 {
		goto aK
	}
	aM = 0
aL:
	cV = m.G1
	if cV == 0 {
		goto aM
	}
	aj = u
aN:
	c0 = m.G1
	aT = 0
	if base.B2i32(c0 == aT)|base.B2i32(aM == aT) != 0 {
		goto aO
	}
aP:
	c2 = m.G1
	if c2 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dd = m.G1
	if dd == 1 {
		j = i
		k = t
		l = c
		n = r
		o = h
		p = s
		q = 4
		goto a
	}
	ak = aW
	goto V
aI:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	u = cN
	goto aJ
aR:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aU
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + aV
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = aj
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + aV
	aW = 0
	goto k
aK:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aM = cU
	goto aL
aM:
	if t == 0 {
		goto e
	}
	if t&3 != 0 {
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	aN = cW & 31
	aO = 2
	if base.B2i32(uint32(aO) <= uint32(aN-aO))&base.B2i32(aN != 28) != 0 {
		goto e
	}
	if u == 0 {
		goto l
	}
	if u&3 != 0 {
		goto l
	}
	F = u + 4
c:
	aQ = 0
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if S == aQ {
		ai = aQ
		goto m
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if cX&8220 == 0 {
		goto aS
	}
	aR = S
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(aR+20)))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if cY&8220 != 0 {
		aR = ah
		goto aT
	}
	ai = ah
m:
	if ai == t {
		goto aU
	}
	aS = 0
aV:
	aW = aS
	goto k
e:
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = cZ
	goto aN
l:
	switch u {
	case 0:
		F = 28506244
		goto c
	default:
	case 2:
		goto aW
	case 6:
		goto aX
	}
	if u&1 != 0 {
		goto aY
	}
	aP = 28507740
aZ:
	F = aP
	goto c
aX:
	F = 28506240
	goto c
aW:
	F = 28506236
	goto c
aY:
	aP = 28506172
	goto aZ
aS:
	ai = S
	goto m
aU:
	aS = 6
	goto aV
aO:
	aU = 0
	m.StepsLeft = b - 1
	Fn5041(m, aj, 25289514, aU)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aR
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if ak == 0 {
		at = c
		au = r
		av = s
		goto f
	}
	Y = c
	aw = s
	Z = 4
	goto g
Y:
	dg = *(*int32)(unsafe.Add(a, _consts[63]))
	A = 3
	U = dg
	goto Z
aa:
	m.StepsLeft = b - 1
	di = Fn7603(m, y, U)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		j = y
		k = z
		l = c
		n = A
		o = U
		p = T
		q = 5
		goto a
	}
	al = di
	goto ab
ac:
	if al != 0 {
		dl = *(*int32)(unsafe.Add(a, _consts[62]))
		V = 1
		W = dl
		goto ad
	}
	B = z
	H = c
	v = A
	I = 1
	J = T
	goto b
ae:
	dn = m.G1
	if dn == 2 {
		goto a0
	}
	X = y
	am = W
a1:
	du = m.G1
	dv = m.G1
	if dv == 2 {
		goto a2
	}
	aY = 0
a3:
	if base.B2i32(du == 0)|base.B2i32(aY == 0) != 0 {
		goto a4
	}
	aZ = X
a5:
	dE = m.G1
	if dE == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dO = m.G1
	if dO == 1 {
		j = y
		k = z
		l = c
		n = A
		o = V
		p = W
		q = 6
		goto a
	}
	G = a1
	goto af
a0:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(aX)))
	dt = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	X = ds
	am = dt
	goto a1
a7:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = X
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = am
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 8
	a1 = 0
	goto n
a2:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	aY = dB
	goto a3
a4:
	m.StepsLeft = b - 1
	dC = Fn10647(m, X, am, 2)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto a7
	}
	aZ = dC
	goto a5
a6:
	a1 = aZ
	goto n
ag:
	if G&1 == 0 {
		B = z
		H = c
		v = A
		I = V
		J = G
		goto b
	}
	Y = c
	aw = G
	Z = 4
	goto g
ai:
	as = a2
	goto aj
ak:
	m.StepsLeft = b - 1
	dS = Fn7412(m, an)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		j = an
		k = ao
		l = ap
		n = as
		o = aq
		p = ar
		q = 7
		goto a
	}
	a3 = dS
	goto al
am:
	if B == 0 {
		aa = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I
	m.StepsLeft = b
	return v
an:
	a4 = au
	goto ao
ap:
	if Y == 0 {
		aa = Z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw >> 1
	goto aq
ar:
	m.StepsLeft = b
	return aa
}
func Fn5515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aE, aF, aG, aH, aI, q, aJ, aK, aL, aM, aN, c, e, ag, r int32
	var s, aO, aP, aQ, aR, aS, aT, aU, f, aV, ah, z, O, aW, ai, T int32
	var aX, aj, ak, P, aY, al, aZ, a0, U, a1, t, a2, a3, am, an, g int32
	var V, h, a4, Q, W, X, a5, ao, a6, a7, u, a8, ap, a9, i, ba int32
	var bb, bc, aq, ar, Y, A, B, v, bd, R, Z, aa, be, bf, bg, as int32
	var bh, at, bi, C, bj, au, av, aw, w, D, E, F, bk, bl, bm, ax int32
	var ab, ac, ad, bn, bo, S, bp, bq, br, G, H, I, J, bs, bt, bu int32
	var ay, az, aA, aB, bv, bw, ae, bx, by, bz, j, k, l, n, o, bA int32
	var bB, bC, bD, bE, bF, x, bG, bH, bI int32
	var bJ, d, bK, y, aC, K, af, L, aD, p int64
	N = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	c = l0
	e = l1
	ag = N
	r = N
	s = N
	d = 0
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	f = N
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	P = ag
k:
	aY = m.G1
	al = 0
	if base.B2i32(aY == al)|base.B2i32(f == al) != 0 {
		goto l
	}
	U = P
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
	t = U
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	g = t
	V = r
	h = s
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	X = V
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
	u = X
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	Y = c
	A = g
	B = u
	v = h
	y = d
y:
	bd = m.G1
	if bd == 0 {
		goto z
	}
	aa = Y
A:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
	as = aa
E:
	bh = m.G1
	if bh == 0 {
		goto F
	}
	w = as
	D = A
	E = B
	F = v
	K = y
c:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	bm = m.G1
	if bm == 0 {
		goto I
	}
	ax = w
	ab = D
	ac = E
	ad = F
	af = K
J:
	bn = m.G1
	if bn == 0 {
		goto K
	}
	S = ax
L:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	br = m.G1
	if br == 0 {
		goto O
	}
	G = S
	H = ab
	I = ac
	J = ad
	L = af
d:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	bu = m.G1
	if bu == 0 {
		goto R
	}
	ay = G
	az = H
	aA = I
	aB = J
	aD = L
S:
	bv = m.G1
	if bv == 0 {
		goto T
	}
	ae = ay
U:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	bz = m.G1
	if bz == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bJ = *(*int64)(unsafe.Add(a, uint32(q)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aJ
	e = aN
	ag = aK
	r = aL
	s = aM
	d = bJ
	goto g
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = o
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = p
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 28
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
	f = aU
	goto i
j:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	z = c + 4
b:
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if O == 0 {
		goto Y
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if aW&8220 != 0 {
		goto Z
	}
	aj = O
aa:
	ak = aj
ab:
	P = ak
	goto k
e:
	switch c {
	case 0:
		z = 28506244
		goto b
	default:
	case 2:
		goto ac
	case 6:
		goto ad
	}
	if c&1 != 0 {
		goto ae
	}
	ah = 28507740
af:
	z = ah
	goto b
ad:
	z = 28506240
	goto b
ac:
	z = 28506236
	goto b
ae:
	ah = 28506172
	goto af
Y:
	ak = 0
	goto ab
Z:
	ai = O
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(ai+20)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if aX&8220 != 0 {
		ai = T
		goto ag
	}
	aj = T
	goto aa
l:
	m.StepsLeft = b - 1
	aZ = Fn7603(m, e, P)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		j = c
		k = P
		l = r
		n = s
		p = d
		o = 0
		goto a
	}
	U = aZ
	goto m
n:
	if U != 0 {
		t = base.B2i32(c == 0)
		goto o
	}
	m.StepsLeft = b
	return 2
p:
	if t != 0 {
		w = c
		D = t
		E = r
		F = s
		K = d
		goto c
	}
	if c&3 != 0 {
		w = c
		D = t
		E = r
		F = s
		K = d
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&31 != 12 {
		w = c
		D = t
		E = r
		F = s
		K = d
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = am & -2
	g = an
	V = an
	h = am
	goto q
r:
	Q = V
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 27749032 {
		u = Q
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if W != 0 {
		Q = W
		goto ah
	}
	X = W
	goto s
t:
	m.StepsLeft = b - 1
	Fn5081(m, g, 27749032)
	a = m.M
	b = m.StepsLeft
	ao = 1
	a6 = m.G1
	if a6 == ao {
		j = c
		k = g
		l = X
		n = h
		p = d
		o = ao
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ap = c + 20
	if h&1 == 0 {
		goto ai
	}
	i = ap
aj:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i+144))))
	if ba == 0 {
		ax = i
		ab = g
		ac = u
		ad = h
		af = d
		goto J
	}
	if e == 0 {
		G = i
		H = g
		I = u
		J = h
		L = d
		goto d
	}
	if e&3 != 0 {
		G = i
		H = g
		I = u
		J = h
		L = d
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if bb&31 != 12 {
		G = i
		H = g
		I = u
		J = h
		L = d
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i+96)))
	bK = *(*int64)(unsafe.Add(a, uint32(i+88)))
	aq = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ar = aq & -2
	Y = ar
	A = ar
	B = aq
	v = bc
	y = bK
	goto y
ai:
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	i = a9
	goto aj
z:
	R = Y
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 27749032 {
		as = R
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if Z != 0 {
		R = Z
		goto ak
	}
	aa = Z
	goto A
B:
	m.StepsLeft = b - 1
	Fn5081(m, A, 27749032)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = aa
		k = A
		l = B
		n = v
		p = y
		o = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	at = e + 20
	if B&1 == 0 {
		goto al
	}
	C = at
am:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C+144))))
	if bj == 0 {
		ay = C
		az = A
		aA = B
		aB = v
		aD = y
		goto S
	}
	aC = *(*int64)(unsafe.Add(a, uint32(C+88)))
	if y == aC {
		goto an
	}
	if y < aC {
		goto ao
	}
	aw = 3
ap:
	m.StepsLeft = b
	return aw
al:
	bi = *(*int32)(unsafe.Add(a, uint32(at)))
	C = bi
	goto am
an:
	au = *(*int32)(unsafe.Add(a, uint32(C+96)))
	if au == v {
		goto aq
	}
	if v < au {
		goto ar
	}
	av = 3
as:
	m.StepsLeft = b
	return av
aq:
	m.StepsLeft = b
	return 1
ar:
	av = -1
	goto as
ao:
	aw = -1
	goto ap
G:
	m.StepsLeft = b - 1
	Fn5082(m, w, 25187558)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		j = w
		k = D
		l = E
		n = F
		p = K
		o = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	S = bo
	goto L
M:
	m.StepsLeft = b - 1
	Fn5041(m, S, 25187563, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		j = S
		k = ab
		l = ac
		n = ad
		p = af
		o = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn5082(m, e, 25187558)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		j = G
		k = H
		l = I
		n = J
		p = L
		o = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = bw
	goto U
V:
	m.StepsLeft = b - 1
	Fn5041(m, ae, 25187563, 0)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		j = ae
		k = az
		l = aA
		n = aB
		p = aD
		o = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, aX, aY, aZ, E int32
	var F, c, j, ab, ac, ad, ae, a0, a1, a2, a3, a4, a5, a6, k, a7 int32
	var a8, af, ag, a9, ah, o, p, g, G, ba, q, bb, L, r, ai, aj int32
	var bc, N, ak, O, P, Q, bd, al, am, be, bf, bg, bh, bi, an, bj int32
	var bk, R, H, bl, bm, bn, bo, bp, bq, br, ao, bs, bt, ap, bu, aq int32
	var bv, bw, bx, by, bz, bA, bB, bC, ar, bD, bE, bF, bG, bH, s, t int32
	var h, bI, as, I, bJ, at, bK, bL, bM, u, l, S, T, bN, U, au int32
	var bO, i, V, v, bP, av, J, w, K, bQ, bR, W, X, Y, Z, bS int32
	var bT, bU, aw, d, ax, bV, ay, x, az, bW, bX, bY, aA, aB, bZ, aC int32
	var b0, aD, b1, aa, b2, aE, aF, b3, aG, b4, aH, b5, aI, aJ, aK, aL int32
	var aM, b6, b7, b8, y, z, A, B, C, D, b9, ca, cb, cc, cd, ce int32
	var f, cf, cg, ch int32
	var ci, cj, ck int64
	n = 0
	aN = m.G1
	if aN == 2 {
		goto d
	}
	E = l0
	F = l1
	c = l2
	j = l3
	ab = n
	ac = n
	ad = n
	ae = n
e:
	a0 = m.G1
	if a0 == 2 {
		goto f
	}
	k = n
g:
	a7 = m.G1
	if a7 == 0 {
		goto h
	}
	o = ab
	p = ac
	g = ad
	G = ae
i:
	ba = m.G1
	if ba == 0 {
		goto j
	}
	q = o
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	O = E
	P = F
	Q = p
m:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(k == al) != 0 {
		goto n
	}
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	s = O
	t = P
	h = Q
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	I = q
s:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
u:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	u = s
	l = t
	S = I
	T = h
b:
	bN = m.G1
	if bN == 0 {
		goto x
	}
	i = S
	V = T
	v = g
y:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	Y = V
	Z = v
A:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
	aw = Y
C:
	d = aw
	ax = Z
D:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	aI = u
	aJ = l
	aK = i
	aL = d
	aM = ax
F:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(k == 4) != 0 {
		goto G
	}
H:
	b8 = m.G1
	if b8 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = aS
	F = aZ
	c = aT
	j = aU
	ab = aV
	ac = aW
	ad = aX
	ae = aY
	goto e
a:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = D
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = G
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 32
	m.StepsLeft = b
	return 0
f:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	k = a6
	goto g
h:
	a8 = m.G0
	af = 16
	ag = a8 - af
	m.G0 = ag
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+af))))
	o = ah & 64
	p = a9
	g = ah
	G = ag
	goto i
j:
	if o|p&1 == 0 {
		u = E
		l = F
		S = o
		T = p
		goto b
	}
	q = base.B2i32(o == 0)
	goto k
l:
	if q != 0 {
		s = E
		t = F
		h = p
		goto q
	}
	L = g&65463 | 8
	*(*uint16)(unsafe.Add(a, uint32(c+16))) = uint16(L)
	r = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = r
	ai = 0
	aj = base.B2i32(r == ai)
	if aj == ai {
		goto J
	}
	ak = aj
K:
	O = ak
	P = L
	Q = r
	goto m
J:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(r+84))))
	N = bc & 4
	if N != 0 {
		aI = N
		aJ = L
		aK = q
		aL = r
		aM = g
		goto F
	}
	ak = N
	goto K
n:
	am = 0
	be = m.G1
	if be == 2 {
		goto L
	}
	R = 25262726
	H = am
M:
	bl = m.G1
	if bl == 2 {
		goto N
	}
	ao = am
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
Q:
	bu = m.G1
	aq = 0
	if base.B2i32(bu == aq)|base.B2i32(ao == aq) != 0 {
		goto R
	}
S:
	bw = m.G1
	if bw == 0 {
		goto T
	}
U:
	bG = m.G1
	if bG == 1 {
		y = O
		z = P
		A = q
		B = Q
		C = g
		D = 0
		goto a
	}
	goto o
L:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(an)))
	bk = *(*int32)(unsafe.Add(a, uint32(an)+4))
	R = bj
	H = bk
	goto M
V:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = R
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = H
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	goto U
N:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ao = br
	goto O
P:
	bt = m.G0
	ap = bt - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = H
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5069(m, R, H)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto V
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	as = base.B2i32(h&1 == 0)
	if h&1 == 0 {
		u = s
		l = t
		S = as
		T = h
		goto b
	}
	I = as
	goto s
t:
	m.StepsLeft = b - 1
	Fn5653(m, c)
	a = m.M
	b = m.StepsLeft
	at = 1
	bK = m.G1
	if bK == at {
		y = s
		z = t
		A = I
		B = h
		C = g
		D = at
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5732(m, c, 256)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		y = s
		z = t
		A = I
		B = h
		C = g
		D = 2
		goto a
	}
	goto w
x:
	U = j*88 + c
	au = *(*int32)(unsafe.Add(a, uint32(U+60)))
	bO = *(*int32)(unsafe.Add(a, uint32(U - -64)))
	i = U + 24
	V = au
	v = base.B2i32(uint32(au) < uint32(bO))
	goto y
z:
	if v == 0 {
		goto W
	}
	w = V
X:
	K = i + 16
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ + 1
	bR = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(i+36))) = bR + w
	if w != 0 {
		d = w
		ax = K
		goto D
	}
	W = w
	X = K
c:
	Y = W
	Z = X
	goto A
W:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c+1400))))
	if av != 0 {
		W = av
		X = v
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if J == 0 {
		W = J
		X = v
		goto c
	}
	ci = *(*int64)(unsafe.Add(a, uint32(J+4)))
	*(*int64)(unsafe.Add(a, uint32(i+40))) = ci
	w = J
	goto X
B:
	m.StepsLeft = b - 1
	bT = Fn5862(m, c, j)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		y = u
		z = l
		A = i
		B = Y
		C = Z
		D = 3
		goto a
	}
	aw = bT
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+4))) = u
	ay = d & -65536
	if l&256 != 0 {
		goto Y
	}
Z:
	aa = *(*int32)(unsafe.Add(a, uint32(ay)))
	ck = *(*int64)(unsafe.Add(a, uint32(aa+8)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	aE = base.I32_wrap_i64(int64(uint64(ck*base.I64_extend_i32_u(d-b2)) >> 48))
	aF = aa + int32(uint32(aE)>>3)&8188 + 60
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = int32(int64(b3) | int64(aG<<(uint(aE)%32)))
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if b4 == aG {
		goto aa
	}
ab:
	m.G0 = G + 16
	m.StepsLeft = b
	return d
Y:
	x = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = x + 28
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bX = bW | 16
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bX)
	cj = *(*int64)(unsafe.Add(a, uint32(x+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(x+4)))
	aA = base.I32_wrap_i64(int64(uint64(cj*base.I64_extend_i32_u(d-bY)) >> 48))
	aB = x + int32(uint32(aA)>>3)&8188 + 1340
	bZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = int32(int64(bZ) | int64(aC<<(uint(aA)%32)))
	b0 = *(*int32)(unsafe.Add(a, uint32(x+36)))
	aD = b0 + 512
	b1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = b1 + aC
	goto Z
aa:
	aH = c + j*88
	b5 = *(*int32)(unsafe.Add(a, uint32(aH+60)))
	*(*int32)(unsafe.Add(a, uint32(aH - -64))) = b5
	goto ab
G:
	m.StepsLeft = b - 1
	Fn5592(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		y = aI
		z = aJ
		A = aK
		B = aL
		C = aM
		D = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ar, as, at, au, av, o, aw, ax, ay, az, aA, aB, d, e, w int32
	var F, Y, Z, aC, aD, aE, aF, aG, aH, aI, f, aJ, aK, aa, c, p int32
	var aL, aM, x, q, G, ab, ac, aN, ad, aO, aP, aQ, ae, R, aR, S int32
	var aS, af, y, H, aT, ag, T, aU, ah, U, ai, aV, aj, g, aW, aX int32
	var ak, aY, al, aZ, am, I, z, a0, V, W, a1, a2, J, a3, A, X int32
	var K, B, a4, a5, a6, C, L, an, a7, ao, h, a8, a9, ba, ap, bb int32
	var aq, n, D, bc, bd, be, bf, E, N, bg, bh, r, s, t, bi, O int32
	var P, Q, bj, bk, bl, i, j, k, l, bm, bn, bo, bp, bq, br, u int32
	var bs, bt, bu int32
	v = 0
	ar = m.G1
	if ar == 2 {
		goto h
	}
	d = l0
	e = l1
	w = l2
	F = v
	Y = v
	Z = v
i:
	aC = m.G1
	if aC == 2 {
		goto j
	}
	f = v
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	c = Y
	p = Z
m:
	aL = m.G1
	aM = m.G1
	if aM != 0 {
		goto n
	}
	if p != 0 {
		O = e
		P = F
		Q = p
		goto d
	}
	if d&3 != 0 {
		O = e
		P = F
		Q = p
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&2048 != 0 {
		O = e
		P = x
		Q = p
		goto d
	}
	q = x
	G = x
	ab = base.B2i32(x&16415 != 16389)
o:
	if ab != 0 {
		goto p
	}
	ac = 1
q:
	if ac != 0 {
		goto r
	}
	R = G
s:
	aR = m.G1
	if aR != 0 {
		goto t
	}
	S = R & 16777216
u:
	aS = m.G1
	if aS == 0 {
		goto v
	}
	g = S
w:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	al = e
y:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
	I = al
	z = q
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	W = I
C:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	J = W
f:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	K = J
	B = z
G:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	a6 = m.G1
	if a6 == 0 {
		r = K
		s = B
		t = g
		goto b
	}
	C = K
	L = B
	an = g
J:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
	h = an
L:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	ap = C
N:
	bb = m.G1
	if bb == 0 {
		goto O
	}
	n = ap
	D = L
P:
	bc = m.G1
	if bc == 0 {
		goto Q
	}
R:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
e:
	bf = m.G1
	if bf == 0 {
		goto T
	}
	N = D
U:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	r = n
	s = N
	t = h
b:
	bi = m.G1
	if bi == 0 {
		goto X
	}
	O = r
	P = s
	Q = t
d:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 7) != 0 {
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
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 24
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+20))
	d = aw
	e = ax
	w = ay
	F = aB
	Y = aA
	Z = az
	goto i
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = l
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = j
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 24
	m.StepsLeft = b
	return 0
j:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	f = aI
	goto k
l:
	aK = m.G0
	aa = aK - 32
	m.G0 = aa
	c = aa
	p = base.B2i32(d == 0)
	goto m
n:
	q = F
	G = p
	ab = v
	goto o
p:
	ac = aL
	goto q
r:
	aN = m.G1
	ad = 0
	if base.B2i32(aN == ad)|base.B2i32(f == ad) != 0 {
		goto ab
	}
ac:
	aP = m.G1
	if aP != 0 {
		goto ad
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = aQ
ae:
	R = ae
	goto s
ab:
	m.StepsLeft = b - 1
	Fn9522(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = e
		j = q
		k = G
		l = 0
		goto a
	}
	goto ac
ad:
	ae = G
	goto ae
t:
	S = R
	goto u
v:
	if S == 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	if 33554431 < uint32(q) {
		goto ah
	}
	aj = 2901
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	g = c + 12
	goto w
af:
	if e == 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	y = e + 4
c:
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if H == 0 {
		goto aj
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aT&8220 != 0 {
		goto ak
	}
	ah = H
al:
	U = ah
am:
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	aV = base.B2i32(U == ai)
	if U == ai {
		C = e
		L = q
		an = aV
		goto J
	}
	goto ag
g:
	switch e {
	case 0:
		y = 28506244
		goto c
	default:
	case 2:
		goto an
	case 6:
		goto ao
	}
	if e&1 != 0 {
		goto ap
	}
	af = 28507740
aq:
	y = af
	goto c
ao:
	y = 28506240
	goto c
an:
	y = 28506236
	goto c
ap:
	af = 28506172
	goto aq
aj:
	U = 0
	goto am
ak:
	ag = H
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(ag+20)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if aU&8220 != 0 {
		ag = T
		goto ar
	}
	ah = T
	goto al
ah:
	aj = 2900
	goto ai
x:
	m.StepsLeft = b - 1
	aX = Fn5966(m, d, e, 2902, g)
	a = m.M
	b = m.StepsLeft
	ak = 1
	aY = m.G1
	if aY == ak {
		i = e
		j = q
		k = g
		l = ak
		goto a
	}
	al = aX
	goto y
z:
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = base.B2i32(am == 0)
	z = am
	goto A
B:
	if I != 0 {
		J = I
		goto f
	}
	V = z & 3
	if V != 0 {
		J = V
		goto f
	}
	W = V
	goto C
D:
	m.StepsLeft = b - 1
	Fn5611(m, d, z)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		i = W
		j = z
		k = g
		l = 2
		goto a
	}
	goto E
F:
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if A == 0 {
		r = J
		s = A
		t = g
		goto b
	}
	X = A & 3
	if X != 0 {
		r = X
		s = A
		t = g
		goto b
	}
	K = X
	B = A
	goto G
H:
	m.StepsLeft = b - 1
	Fn5611(m, d, B)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		i = K
		j = B
		k = g
		l = 3
		goto a
	}
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	if 33554431 < uint32(L) {
		goto as
	}
	ao = 2904
at:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
	h = c + 12
	goto L
as:
	ao = 2903
	goto at
M:
	m.StepsLeft = b - 1
	a9 = Fn5966(m, d, C, 2902, h)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		i = C
		j = L
		k = h
		l = 4
		goto a
	}
	ap = a9
	goto N
O:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = base.B2i32(aq == 0)
	D = aq
	goto P
Q:
	if n != 0 {
		goto e
	}
	if D&3 != 0 {
		goto e
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5611(m, d, D)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		i = n
		j = D
		k = h
		l = 5
		goto a
	}
	goto e
T:
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if E == 0 {
		r = n
		s = E
		t = h
		goto b
	}
	if E&3 != 0 {
		r = n
		s = E
		t = h
		goto b
	}
	N = E
	goto U
V:
	m.StepsLeft = b - 1
	Fn5611(m, d, N)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		i = n
		j = N
		k = h
		l = 6
		goto a
	}
	goto W
X:
	m.G0 = c + 32
	m.StepsLeft = b
	return w
Y:
	m.StepsLeft = b - 1
	Fn5185(m, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		i = O
		j = P
		k = Q
		l = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, bm, bn, bo, bp, bq, r, br, bs, bt, bu, bv, s, t, c, av int32
	var aw, bw, bx, by, bz, bA, bB, bC, e, bD, bE, ax, o, u, bF, D int32
	var bG, ay, v, E, bH, bI, az, bJ, bK, aA, l, bL, aB, F, d, bM int32
	var bN, aC, G, bO, aD, bP, bQ, bR, bS, bT, aE, bU, bV, H, aF, bW int32
	var bX, bY, bZ, b0, b1, b2, aG, b3, b4, aa, b5, aH, b6, b7, aI, b8 int32
	var b9, ca, cb, cc, cd, ce, aJ, cf, cg, ch, aK, aL, ci, w, cj, ck int32
	var cl, ab, cm, cn, aM, I, co, aN, cp, cq, cr, cs, ct, aO, cu, cv int32
	var J, aP, cw, cx, cy, cz, cA, cB, cC, aQ, cD, cE, ac, cF, aR, cG int32
	var cH, aS, cI, cJ, cK, cL, cM, cN, cO, aT, cP, cQ, cR, aU, cS, f int32
	var cT, cU, cV, aV, K, L, cW, aW, cX, N, x, cY, cZ, c0, c1, c2 int32
	var c3, O, c4, c5, c6, c7, P, ad, ae, af, c8, c9, da, db, dc, dd int32
	var de, df, aX, aY, dg, dh, aZ, di, dj, dk, dl, dm, dn, do, Q, dp int32
	var dq, dr, a0, ds, ag, dt, ah, p, du, dv, y, dw, ai, dx, dy, dz int32
	var dA, dB, R, dC, dD, dE, dF, aj, ak, al, am, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, a1, a2, dO, dP, dQ, dR, dS, dT, dU, dV, dW, S, dX int32
	var dY, dZ, d0, d1, a3, T, n, U, d2, a4, d3, a5, V, d4, a6, d5 int32
	var d6, d7, d8, d9, a7, ea, eb, W, a8, ec, ed, ee, ef, eg, eh, ei int32
	var a9, ej, ek, an, el, ba, em, en, bb, eo, ep, eq, er, es, et, eu int32
	var bc, ev, ew, ex, bd, ey, X, ez, eA, q, z, A, B, eB, ao, be int32
	var bf, bg, eC, bh, eD, eE, eF, eG, eH, ap, eI, eJ, eK, Y, aq, ar int32
	var eL, eM, eN, eO, eP, eQ, eR, as, eS, bi, eT, eU, at, eV, bj, eW int32
	var eX, bk, bl, eY, eZ, e0, e1, e2, e3, au, e4, e5, e6, e7, e8, g int32
	var h, i, j, k, e9, fa, fb, fc, fd, fe, C, ff, fg, fh int32
	_ = dO
	Z = 0
	bm = m.G1
	if bm == 2 {
		goto i
	}
	s = l0
	t = l1
	c = l2
	av = Z
	aw = Z
j:
	bw = m.G1
	if bw == 2 {
		goto k
	}
	e = Z
l:
	bD = m.G1
	if bD == 0 {
		goto m
	}
	o = av
	u = aw
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	D = s
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	v = D
	E = t
r:
	bH = m.G1
	if bH|E == 0 {
		l = v >> 1
		goto s
	}
	bI = m.G1
	az = 0
	if base.B2i32(bI == az)|base.B2i32(e == az) != 0 {
		goto t
	}
	aA = E
u:
	l = aA
s:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	F = v
	d = o
w:
	bM = m.G1
	if bM == 0 {
		goto x
	}
	G = F
y:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	w = G
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
C:
	cl = m.G1
	if cl == 0 {
		q = w
		z = l
		A = c
		B = d
		goto b
	}
	ab = w
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	I = ab
F:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	f = I
H:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	cV = m.G1
	if cV == 0 {
		goto K
	}
	K = l
	L = c
L:
	cW = m.G1
	if cW == 0 {
		goto M
	}
	N = K
	x = L
N:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
	ag = N
P:
	dt = m.G1
	if dt == 0 {
		q = f
		z = ag
		A = x
		B = d
		goto b
	}
	ah = ag
	p = x
Q:
	du = m.G1
	if du == 0 {
		goto R
	}
	y = ah
S:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	d1 = m.G1
	if d1 == 0 {
		q = f
		z = y
		A = p
		B = d
		goto b
	}
	a3 = f
	T = y
	n = p
	U = d
V:
	d2 = m.G1
	if d2 == 0 {
		goto W
	}
	V = a3
X:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
	X = V
Z:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 8) != 0 {
		goto aa
	}
ab:
	q = X
	z = T
	A = n
	B = U
b:
	eB = m.G1
	if eB == 0 {
		goto ac
	}
	ao = q
	be = z
	bf = A
	bg = B
ad:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
af:
	e8 = m.G1
	if e8 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = br
	t = bv
	c = bs
	av = bt
	aw = bu
	goto j
a:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = k
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = u
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 20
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
	e = bC
	goto l
m:
	bE = m.G0
	ax = bE - 16
	m.G0 = ax
	o = base.B2i32(2 <= uint32(s))
	u = ax
	goto n
o:
	if o != 0 {
		ao = s
		be = t
		bf = c
		bg = o
		goto ad
	}
	D = base.B2i32(s == 0)
	goto p
q:
	if D != 0 {
		a3 = D
		T = t
		n = c
		U = o
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ay
	E = base.B2i32(ay&1 == 0)
	goto r
t:
	m.StepsLeft = b - 1
	bJ = Fn7412(m, v)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		g = v
		h = E
		i = c
		j = o
		k = 0
		goto a
	}
	aA = bJ
	goto u
v:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	F = aB & 32768
	d = aB
	goto w
x:
	if l != 0 {
		ab = F
		goto D
	}
	if F != 0 {
		goto ah
	}
	aC = int32(uint32(d)>>16) & 15
ai:
	G = aC
	goto y
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = bN
	goto ai
z:
	aD = 0
	bP = m.G1
	if bP == 2 {
		goto aj
	}
	H = G
	aF = aD
ak:
	bW = m.G1
	if bW == 2 {
		goto al
	}
	aG = aD
am:
	b3 = m.G1
	if b3 == 0 {
		goto an
	}
	aa = aF
ao:
	b5 = m.G1
	aH = 0
	if base.B2i32(b5 == aH)|base.B2i32(aG == aH) != 0 {
		goto ap
	}
	aI = H
aq:
	b8 = m.G1
	if b8 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aL = 1
	ci = m.G1
	if ci == aL {
		g = G
		h = l
		i = c
		j = d
		k = aL
		goto a
	}
	w = aK
	goto A
aj:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aE)))
	bV = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	H = bU
	aF = bV
	goto ak
as:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = H
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aa
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	aK = 0
	goto c
al:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aG = b2
	goto am
an:
	b4 = *(*int32)(unsafe.Add(a, _consts[51]))
	aa = b4
	goto ao
ap:
	m.StepsLeft = b - 1
	b6 = Fn3969(m, aa, H)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto as
	}
	aI = b6
	goto aq
ar:
	aK = aI
	goto c
B:
	m.StepsLeft = b - 1
	Fn5949(m, c, 3018, w)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		g = w
		h = l
		i = c
		j = d
		k = 2
		goto a
	}
	goto C
E:
	if ab != 0 {
		goto at
	}
	aM = int32(uint32(d)>>16) & 15
au:
	I = aM << 1
	goto F
at:
	cn = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aM = cn
	goto au
G:
	aN = 0
	cp = m.G1
	if cp == 2 {
		goto av
	}
	J = I
	aP = aN
aw:
	cw = m.G1
	if cw == 2 {
		goto ax
	}
	aQ = aN
ay:
	cD = m.G1
	if cD == 0 {
		goto az
	}
	ac = aP
aA:
	cF = m.G1
	aR = 0
	if base.B2i32(cF == aR)|base.B2i32(aQ == aR) != 0 {
		goto aB
	}
	aS = J
aC:
	cI = m.G1
	if cI == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cS = m.G1
	if cS == 1 {
		g = I
		h = l
		i = c
		j = d
		k = 3
		goto a
	}
	f = aU
	goto H
av:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(aO)))
	cv = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	J = cu
	aP = cv
	goto aw
aE:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ac
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	aU = 0
	goto d
ax:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aQ = cC
	goto ay
az:
	cE = *(*int32)(unsafe.Add(a, _consts[51]))
	ac = cE
	goto aA
aB:
	m.StepsLeft = b - 1
	cG = Fn3969(m, ac, J)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aE
	}
	aS = cG
	goto aC
aD:
	aU = aS
	goto d
I:
	m.StepsLeft = b - 1
	Fn5949(m, c, 3029, f)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		g = f
		h = l
		i = c
		j = d
		k = 4
		goto a
	}
	goto J
K:
	aV = l - 1
	K = base.B2i32(aV <= 0)
	L = aV
	goto L
M:
	if K != 0 {
		ah = K
		p = L
		goto Q
	}
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L<<(uint(aW)%32) | aW
	cX = *(*int32)(unsafe.Add(a, _consts[66]))
	N = cX
	x = u + 12
	goto N
O:
	cZ = m.G1
	if cZ == 2 {
		goto aF
	}
	P = f
	ad = N
	ae = 1
	af = x
aG:
	c8 = m.G1
	c9 = m.G1
	if c9 == 2 {
		goto aH
	}
	aX = 0
aI:
	if base.B2i32(c8 == 0)|base.B2i32(aX == 0) != 0 {
		goto aJ
	}
	aZ = P
aK:
	di = m.G1
	if di == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ds = m.G1
	if ds == 1 {
		g = f
		h = N
		i = x
		j = d
		k = 5
		goto a
	}
	ag = a0
	goto P
aF:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(O)))
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = c4
	ad = c5
	ae = c6
	af = c7
	goto aG
aM:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = af
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	a0 = 0
	goto e
aH:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aX = df
	goto aI
aJ:
	aY = 1
	m.StepsLeft = b - 1
	dg = Fn10872(m, P, ad, ae, af, aY)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == aY {
		goto aM
	}
	aZ = dg
	goto aK
aL:
	a0 = aZ
	goto e
R:
	if 0 <= p {
		q = f
		z = ah
		A = p
		B = d
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, _consts[66]))
	y = dv
	goto S
T:
	ai = 0
	dx = m.G1
	if dx == 2 {
		goto aN
	}
	aj = f
	ak = y
	al = ai
	am = ai
aO:
	dG = m.G1
	dH = m.G1
	if dH == 2 {
		goto aP
	}
	a1 = ai
aQ:
	if base.B2i32(dG == 0)|base.B2i32(a1 == 0) != 0 {
		goto aR
	}
aS:
	dQ = m.G1
	if dQ == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d0 = m.G1
	if d0 == 1 {
		g = f
		h = y
		i = p
		j = d
		k = 6
		goto a
	}
	goto U
aN:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 16
	dB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(R)))
	dD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	aj = dC
	ak = dD
	al = dE
	am = dF
	goto aO
aT:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aj
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = am
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	goto f
aP:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	a1 = dN
	goto aQ
aR:
	a2 = 1
	m.StepsLeft = b - 1
	dO = Fn10872(m, aj, ak, al, am, a2)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == a2 {
		goto aT
	}
	goto aS
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a4&32768 == 0 {
		goto aU
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(n+28)))
	a5 = d3
aV:
	V = a5 << 1
	goto X
aU:
	a5 = int32(uint32(a4)>>16) & 15
	goto aV
Y:
	a6 = 0
	d5 = m.G1
	if d5 == 2 {
		goto aW
	}
	W = V
	a8 = a6
aX:
	ec = m.G1
	if ec == 2 {
		goto aY
	}
	a9 = a6
aZ:
	ej = m.G1
	if ej == 0 {
		goto a0
	}
	an = a8
a1:
	el = m.G1
	ba = 0
	if base.B2i32(el == ba)|base.B2i32(a9 == ba) != 0 {
		goto a2
	}
	bb = W
a3:
	eo = m.G1
	if eo == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ey = m.G1
	if ey == 1 {
		g = V
		h = T
		i = n
		j = U
		k = 7
		goto a
	}
	X = bd
	goto Z
aW:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(a7)))
	eb = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	W = ea
	a8 = eb
	goto aX
a5:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = W
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = an
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	bd = 0
	goto g
aY:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	a9 = ei
	goto aZ
a0:
	ek = *(*int32)(unsafe.Add(a, _consts[51]))
	an = ek
	goto a1
a2:
	m.StepsLeft = b - 1
	em = Fn3969(m, an, W)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto a5
	}
	bb = em
	goto a3
a4:
	bd = bb
	goto g
aa:
	m.StepsLeft = b - 1
	Fn5949(m, n, 3029, X)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		g = X
		h = T
		i = n
		j = U
		k = 8
		goto a
	}
	goto ab
ac:
	m.G0 = u + 16
	m.StepsLeft = b
	return q
ae:
	bh = 0
	eD = m.G1
	if eD == 2 {
		goto a6
	}
	Y = ao
	aq = bh
	ar = 1
a7:
	eL = m.G1
	if eL == 2 {
		goto a8
	}
	as = bh
a9:
	eS = m.G1
	bi = 0
	if base.B2i32(eS == bi)|base.B2i32(as == bi) != 0 {
		goto ba
	}
	at = Y
bb:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(as == 1) != 0 {
		goto bc
	}
bd:
	eX = m.G1
	if eX == 0 {
		goto be
	}
bf:
	e7 = m.G1
	if e7 == 1 {
		g = ao
		h = be
		i = bf
		j = bg
		k = 9
		goto a
	}
	goto af
a6:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(ap)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Y = eI
	aq = eJ
	ar = eK
	goto a7
h:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bl
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bk
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ar
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	goto bf
a8:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	as = eR
	goto a9
ba:
	m.StepsLeft = b - 1
	eT = Fn10805(m, Y, aq, ar)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		bk = Y
		bl = 0
		goto h
	}
	at = eT
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5215(m, at)
	a = m.M
	b = m.StepsLeft
	bj = 1
	eW = m.G1
	if eW == bj {
		bk = at
		bl = bj
		goto h
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6285(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ca, cb, cc, cd, ce, t, cf, cg, ch, ci, cj, ck, c, a6, ag int32
	var a7, O, P, cl, cm, cn, co, cp, cq, cr, f, cs, ct, a8, cu, Q int32
	var d, cv, cw, cx, a9, ah, R, S, cy, ba, bb, cz, cA, ai, cB, bc int32
	var bd, cC, cD, T, aj, cE, u, g, be, bf, cF, cG, cH, U, V, cI int32
	var cJ, bg, cK, v, cL, bh, q, cM, ak, cN, cO, cP, cQ, cR, al, cS int32
	var cT, cU, r, bi, bj, cV, cW, cX, cY, cZ, c0, c1, w, c2, c3, c4 int32
	var c5, W, X, c6, bk, c7, c8, e, c9, x, da, db, Y, dc, bl, dd int32
	var de, am, df, dg, dh, bm, an, Z, di, bn, bo, bp, dj, ao, D, dk int32
	var bq, dl, ap, dm, dn, do, dp, aq, dq, dr, ds, ar, dt, E, F, G int32
	var H, du, dv, dw, dx, dy, dz, as, dA, dB, dC, br, dD, aa, dE, bs int32
	var dF, dG, bt, at, y, dH, ab, dI, dJ, dK, dL, dM, I, dN, dO, dP int32
	var dQ, dR, au, ac, bu, av, bv, dS, dT, dU, dV, dW, dX, dY, aw, dZ int32
	var bw, ax, ay, az, d0, bx, d1, d2, z, d3, by, d4, d5, bz, aA, d6 int32
	var bA, d7, d8, bB, bC, bD, d9, ea, eb, ec, ed, ee, J, ef, eg, eh int32
	var bE, ei, A, ej, bF, K, L, ek, bG, el, aB, em, en, eo, ep, eq int32
	var aC, er, es, et, aD, h, bH, eu, ev, ew, ex, ey, ez, eA, aE, eB int32
	var eC, aF, bI, ad, eD, eE, eF, bJ, eG, eH, aG, eI, ae, eJ, eK, bK int32
	var eL, bL, eM, bM, bN, eN, eO, eP, eQ, eR, eS, aH, eT, eU, eV, bO int32
	var eW, bP, aI, eX, eY, eZ, e0, e1, e2, aJ, e3, e4, e5, af, aK, aL int32
	var e6, e7, e8, e9, fa, fb, fc, aM, fd, bQ, fe, ff, aN, fg, bR, fh int32
	var fi, bS, bT, fj, fk, fl, fm, fn, fo, aO, fp, fq, fr, fs, ft, B int32
	var N, aP, aQ, aR, fu, fv, aS, bU, bV, bW, bX, bY, bZ, b0, aT, aU int32
	var b1, b2, fw, aV, aW, aX, aY, aZ, a0, fx, a1, fy, fz, fA, fB, fC int32
	var b3, fD, fE, b4, b5, fF, fG, fH, fI, fJ, fK, fL, b6, fM, fN, a2 int32
	var b7, a3, a4, fO, b8, fP, fQ, fR, fS, fT, fU, fV, fW, b9, fX, fY int32
	var fZ, f0, f1, f2, a5, f3, f4, f5, i, j, k, l, n, o, p, f6 int32
	var f7, f8, f9, ga, gb, C, gc, gd, ge int32
	s = 0
	ca = m.G1
	if ca == 2 {
		goto l
	}
	c = l0
	a6 = s
	ag = s
	a7 = s
	O = s
	P = s
m:
	cl = m.G1
	if cl == 2 {
		goto n
	}
	f = s
o:
	cs = m.G1
	if cs == 0 {
		goto p
	}
	Q = a6
	d = a7
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	R = Q
	S = ag
s:
	cy = m.G1
	ba = 0
	if base.B2i32(cy == ba)|base.B2i32(f == ba) != 0 {
		goto t
	}
	ai = R
u:
	cB = m.G1
	if cB == 0 {
		goto v
	}
w:
	bc = ai
	bd = S
x:
	cC = m.G1
	if cC == 0 {
		goto y
	}
	T = bc
	aj = bd
z:
	cE = m.G1
	if cE == 0 {
		goto A
	}
	u = aj
	g = P
B:
	be = T
	bf = O
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF == 0 {
		goto D
	}
	U = be
	V = bf
E:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
	v = U
G:
	cL = m.G1
	if cL == 0 {
		goto H
	}
	q = V
I:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	aa = v
K:
	dE = m.G1
	if aa != 0 {
		goto L
	}
	bs = 1
M:
	if bs == 0 {
		be = aa
		bf = q
		goto C
	}
	dF = m.G1
	if dF == 0 {
		goto N
	}
	at = aa
	y = u
O:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	A = at
Q:
	ej = m.G1
	if ej == 0 {
		goto R
	}
	K = c
	L = d
S:
	ek = m.G1
	if L != 0 {
		goto T
	}
	bG = 1
U:
	if bG != 0 {
		goto V
	}
	aI = K
W:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	ft = m.G1
	if ft == 0 {
		goto Z
	}
	B = aI
	N = A
	aP = y
	aQ = L
	aR = q
aa:
	fu = m.G1
	if fu == 0 {
		goto ab
	}
	bW = B
	bX = N
	bY = aP
ac:
	bZ = bW
	b0 = bX
	aT = bY
	aU = aQ
	b1 = aR
	b2 = g
ad:
	fw = m.G1
	if fw == 0 {
		goto ae
	}
	aV = bZ
	aW = b0
	aX = aT
	aY = aU
	aZ = b1
	a0 = b2
af:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
ah:
	f1 = m.G1
	if f1 == 0 {
		goto ai
	}
	a5 = aV
aj:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	f5 = m.G1
	if f5 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 24
	ce = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cf
	a6 = ck
	ag = cg
	a7 = ch
	O = ci
	P = cj
	goto m
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = p
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 24
	m.StepsLeft = b
	return 0
n:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	f = cr
	goto o
p:
	ct = m.G0
	a8 = ct - 16
	m.G0 = a8
	cu = *(*int32)(unsafe.Add(a, uint32(c+48)))
	Q = cu
	d = a8
	goto q
r:
	if Q != 0 {
		bc = Q
		bd = ag
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(c+52))) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if cw == 0 {
		goto an
	}
	ah = 131072
ao:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = ah
	R = ah
	S = c + 48
	goto s
an:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	if cx&16 != 0 {
		goto ap
	}
	a9 = 8192
aq:
	ah = a9
	goto ao
ap:
	a9 = 131072
	goto aq
t:
	bb = 1
	m.StepsLeft = b - 1
	cz = Fn5704(m, R, bb)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == bb {
		i = c
		j = R
		k = S
		l = d
		n = O
		o = P
		p = 0
		goto a
	}
	ai = cz
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(S))) = ai
	goto w
y:
	cD = *(*int32)(unsafe.Add(a, uint32(c+56)))
	T = cD
	aj = 0
	goto z
A:
	if T != 0 {
		bZ = c
		b0 = T
		aT = aj
		aU = d
		b1 = O
		b2 = P
		goto ad
	}
	u = c + 60
	g = c + 48
	goto B
D:
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	U = cH
	V = cG
	goto E
F:
	m.StepsLeft = b - 1
	cJ = Fn6287(m, c, U, V)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cK = m.G1
	if cK == bg {
		i = c
		j = U
		k = u
		l = d
		n = V
		o = g
		p = bg
		goto a
	}
	v = cJ
	goto G
H:
	bh = base.B2i32(0 <= v)
	if 0 <= v {
		B = c
		N = v
		aP = u
		aQ = d
		aR = bh
		goto aa
	}
	q = bh
	goto I
J:
	ak = 0
	cN = m.G1
	if cN == 2 {
		goto ar
	}
	r = c
	bi = ak
	bj = ak
as:
	cV = m.G1
	if cV == 2 {
		goto at
	}
	w = ak
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	W = bi
	X = bj
aw:
	c6 = m.G1
	bk = 0
	if base.B2i32(c6 == bk)|base.B2i32(w == bk) != 0 {
		goto ax
	}
	e = W
ay:
	c9 = m.G1
	if c9 != 0 {
		goto az
	}
	x = base.B2i32(e&-3 == 0)
aA:
	da = m.G1
	if da == 0 {
		goto aB
	}
	Y = r
aC:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(w == 1) != 0 {
		goto aD
	}
aE:
	de = m.G1
	if de == 0 {
		goto aF
	}
	am = Y
aG:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(w == 2) != 0 {
		goto aH
	}
	bm = e
aI:
	an = am
	Z = bm
aJ:
	di = m.G1
	if Z != 0 {
		goto aK
	}
	bn = 1
aL:
	if bn == 0 {
		ao = an
		D = Z
		goto aM
	}
	bo = an
	bp = Z
aN:
	dj = m.G1
	if dj == 0 {
		goto aO
	}
	ao = bo
	D = bp
aM:
	dk = m.G1
	if dk == 0 {
		goto aP
	}
	ap = ao
aQ:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(w == 3) != 0 {
		goto aR
	}
aS:
	do = m.G1
	if do == 0 {
		goto aT
	}
	aq = ap
aU:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(w == 4) != 0 {
		goto aV
	}
aW:
	ds = m.G1
	if ds == 0 {
		goto aX
	}
	ar = D
c:
	dt = m.G1
	if dt == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dD = m.G1
	if dD == 1 {
		i = c
		j = v
		k = u
		l = d
		n = q
		o = g
		p = 2
		goto a
	}
	aa = br
	goto K
ar:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	cT = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(al)+4))
	r = cS
	bi = cU
	bj = cT
	goto as
b:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = H
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(as))) = E
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = G
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 12
	br = 0
	goto d
at:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	w = c1
	goto au
av:
	m.StepsLeft = b - 1
	c3 = Fn5307(m)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	W = c4
	X = c5
	goto aw
ax:
	m.StepsLeft = b - 1
	c7 = Fn6270(m, W, X, 3, 2)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		E = r
		F = W
		G = X
		H = 0
		goto b
	}
	e = c7
	goto ay
az:
	x = X
	goto aA
aB:
	if x == 0 {
		goto aZ
	}
	if e != 0 {
		bo = r
		bp = e
		goto aN
	}
	db = *(*int32)(unsafe.Add(a, _consts[67]))
	Y = db
	goto aC
aZ:
	if e&1 == 0 {
		am = r
		goto aG
	}
	an = r
	Z = e >> 1
	goto aJ
aD:
	m.StepsLeft = b - 1
	Fn5041(m, Y, 25376492, 0)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dd = m.G1
	if dd == bl {
		E = Y
		F = e
		G = x
		H = bl
		goto b
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	dg = Fn7412(m, e)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		E = am
		F = e
		G = x
		H = 2
		goto b
	}
	bm = dg
	goto aI
aK:
	bn = di
	goto aL
aO:
	ar = 0
	goto c
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	dl = base.B2i32(0 <= bq)
	if 0 <= bq {
		ar = D
		goto c
	}
	ap = dl
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn10151(m)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		E = ap
		F = D
		G = x
		H = 3
		goto b
	}
	goto aS
aT:
	dp = *(*int32)(unsafe.Add(a, _consts[68]))
	aq = dp
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5041(m, aq, 27750416, 0)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		E = aq
		F = D
		G = x
		H = 4
		goto b
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	br = ar
	goto d
L:
	bs = dE
	goto M
N:
	dG = *(*int32)(unsafe.Add(a, _consts[69]))
	bt = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	at = bt
	y = dG
	goto O
P:
	ab = 0
	dI = m.G1
	if dI == 2 {
		goto a0
	}
	au = 25378347
	ac = d
	bu = ab
	av = ab
	bv = ab
a1:
	dS = m.G1
	if dS == 2 {
		goto a2
	}
	aw = ab
a3:
	dZ = m.G1
	if dZ == 0 {
		goto a4
	}
	ay = bu
	az = bv
a5:
	d0 = m.G1
	bx = 0
	if base.B2i32(d0 == bx)|base.B2i32(aw == bx) != 0 {
		goto a6
	}
	z = ay
a7:
	d3 = m.G1
	if d3 == 0 {
		goto a8
	}
	aA = av
a9:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aw == 1) != 0 {
		goto ba
	}
bb:
	d8 = m.G1
	if d8 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ei = m.G1
	if ei == 1 {
		i = c
		j = at
		k = y
		l = d
		n = q
		o = g
		p = 3
		goto a
	}
	A = bE
	goto Q
a0:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 20
	dM = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(I)))
	dO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	au = dN
	ac = dR
	bu = dO
	av = dP
	bv = dQ
	goto a1
f:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bD
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(J))) = au
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = az
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 20
	bE = 0
	goto e
a2:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aw = dY
	goto a3
a4:
	bw = m.G0
	ax = bw - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ac
	ay = bw
	az = ax
	goto a5
a6:
	m.StepsLeft = b - 1
	d1 = Fn9516(m, 120)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		bB = ay
		bC = av
		bD = 0
		goto f
	}
	z = d1
	goto a7
a8:
	by = z + 16
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if d4&32 != 0 {
		goto bd
	}
	bz = by
be:
	aA = bz
	goto a9
bd:
	d5 = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = d5
	goto be
ba:
	m.StepsLeft = b - 1
	Fn9367(m, z, aA, au, ac)
	a = m.M
	b = m.StepsLeft
	bA = 1
	d7 = m.G1
	if d7 == bA {
		bB = z
		bC = aA
		bD = bA
		goto f
	}
	goto bb
bc:
	m.G0 = az + 16
	bE = z
	goto e
R:
	bF = *(*int32)(unsafe.Add(a, uint32(c+24)))
	K = bF
	L = base.B2i32(bF == 2)
	goto S
T:
	bG = ek
	goto U
V:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 4) != 0 {
		goto bf
	}
	bP = K
bg:
	aI = bP
	goto W
bf:
	aB = 0
	em = m.G1
	if em == 2 {
		goto bh
	}
	aD = A
	h = K
	bH = aB
bi:
	eu = m.G1
	if eu == 2 {
		goto bj
	}
	aE = aB
bk:
	eB = m.G1
	if eB == 0 {
		goto bl
	}
	bI = aB
	ad = bH
bm:
	eD = m.G1
	if eD == 0 {
		goto bn
	}
bo:
	eF = m.G1
	bJ = 0
	if base.B2i32(eF == bJ)|base.B2i32(aE == bJ) != 0 {
		goto bp
	}
	aG = h
bq:
	eI = m.G1
	if eI == 0 {
		goto br
	}
bs:
	ae = aG
bt:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(aE == 1) != 0 {
		goto bu
	}
	bL = ae
bv:
	eM = m.G1
	if eM == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eW = m.G1
	if eW == 1 {
		i = K
		j = A
		k = y
		l = L
		n = q
		o = g
		p = 4
		goto a
	}
	bP = bO
	goto bg
bh:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 12
	eq = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(aC)))
	es = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	et = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = er
	h = es
	bH = et
	goto bi
h:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bN
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = ad
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 12
	bO = 0
	goto g
bj:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aE = eA
	goto bk
bl:
	eC = m.G0
	aF = eC - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = h
	bI = base.B2i32(h == 0)
	ad = aF
	goto bm
bn:
	if bI != 0 {
		goto i
	}
	if h&3 != 0 {
		goto i
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if eE&31 == 5 {
		ae = h
		goto bt
	}
i:
	goto bo
bp:
	m.StepsLeft = b - 1
	eG = Fn7627(m, h, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		bM = h
		bN = 0
		goto h
	}
	aG = eG
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aG
	goto bs
bu:
	m.StepsLeft = b - 1
	eK = Fn9612(m, aD, ae)
	a = m.M
	b = m.StepsLeft
	bK = 1
	eL = m.G1
	if eL == bK {
		bM = ae
		bN = bK
		goto h
	}
	bL = eK
	goto bv
bw:
	m.G0 = ad + 16
	bO = bL
	goto g
X:
	eY = m.G1
	if eY == 2 {
		goto bx
	}
	af = 25252860
	aK = y
	aL = A
by:
	e6 = m.G1
	if e6 == 2 {
		goto bz
	}
	aM = 0
bA:
	fd = m.G1
	bQ = 0
	if base.B2i32(fd == bQ)|base.B2i32(aM == bQ) != 0 {
		goto bB
	}
	aN = af
bC:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(aM == 1) != 0 {
		goto bD
	}
bE:
	fi = m.G1
	if fi == 0 {
		goto bF
	}
bG:
	fs = m.G1
	if fs == 1 {
		i = aI
		j = A
		k = y
		l = L
		n = q
		o = g
		p = 5
		goto a
	}
	goto Y
bx:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 12
	e2 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	af = e3
	aK = e4
	aL = e5
	goto by
j:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bT
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bS
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aL
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 12
	goto bG
bz:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aM = fc
	goto bA
bB:
	m.StepsLeft = b - 1
	fe = Fn5177(m, af, aK, aL)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		bS = af
		bT = 0
		goto j
	}
	aN = fe
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn5215(m, aN)
	a = m.M
	b = m.StepsLeft
	bR = 1
	fh = m.G1
	if fh == bR {
		bS = aN
		bT = bR
		goto j
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if N == 0 {
		goto bH
	}
	fv = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if fv < 0 {
		aV = B
		aW = N
		aX = aP
		aY = aQ
		aZ = aR
		a0 = g
		goto af
	}
	aS = N
	bU = 0
bI:
	*(*int32)(unsafe.Add(a, uint32(B+56))) = aS
	bV = B + 52
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = bV
	bX = aS
	bY = bU
	goto ac
bH:
	aS = 0
	bU = -1
	goto bI
ae:
	m.G0 = aU + 16
	m.StepsLeft = b
	return aT
ag:
	a1 = 0
	fy = m.G1
	if fy == 2 {
		goto bJ
	}
	b4 = a1
	b5 = a1
bK:
	fF = m.G1
	if fF == 2 {
		goto bL
	}
	b6 = a1
bM:
	fM = m.G1
	if fM == 0 {
		goto bN
	}
	a3 = b4
	a4 = b5
bO:
	fO = m.G1
	b8 = 0
	if base.B2i32(fO == b8)|base.B2i32(b6 == b8) != 0 {
		goto bP
	}
bQ:
	fQ = m.G1
	if fQ == 0 {
		goto bR
	}
k:
	f0 = m.G1
	if f0 == 1 {
		i = aV
		j = aW
		k = aX
		l = aY
		n = aZ
		o = a0
		p = 6
		goto a
	}
	goto ah
bJ:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 8
	fC = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(b3)))
	fE = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b4 = fE
	b5 = fD
	goto bK
bS:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = 0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = a4
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = a3
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 8
	goto k
bL:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	b6 = fL
	goto bM
bN:
	fN = m.G0
	a2 = fN - 16
	m.G0 = a2
	m.StepsLeft = b - 1
	b7 = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b7
	a3 = b7
	a4 = a2
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn10150(m, a3)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		goto bS
	}
	goto bQ
bR:
	m.G0 = a4 + 16
	goto k
ai:
	f2 = *(*int32)(unsafe.Add(a, _consts[68]))
	a5 = f2
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5041(m, a5, 27750416, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		i = a5
		j = aW
		k = aX
		l = aY
		n = aZ
		o = a0
		p = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6303(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, a0, a1, a2, a3, a4, C, a5, a6, a7, c, D, k, a8, a9, ba int32
	var bb, bc, bd, be, e, bf, aj, bg, bh, bi, n, bj, ak, al, am, an int32
	var E, bk, o, bl, bm, bn, bo, bp, F, bq, br, bs, ao, ap, aq, bt int32
	var bu, bv, bw, bx, by, bz, ar, bA, bB, as, bC, p, G, l, bD, at int32
	var au, bE, bF, bG, av, aw, bH, bI, ax, H, ay, q, I, bJ, az, bK int32
	var bL, aA, bM, r, bN, bO, bP, bQ, bR, bS, bT, bU, J, bV, bW, bX int32
	var aB, aC, bY, d, bZ, b0, s, b1, aD, b2, b3, aE, K, t, L, b4 int32
	var aF, aG, N, b5, b6, b7, aH, j, b8, b9, ca, O, cb, aI, aJ, u int32
	var aK, cc, cd, ce, P, Q, cf, cg, v, ch, ci, cj, R, w, x, ck int32
	var S, cl, cm, cn, co, cp, aL, cq, cr, aM, aN, cs, ct, cu, cv, cw int32
	var cx, cy, aO, cz, cA, T, aP, U, V, cB, aQ, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, aR, cK, cL, cM, cN, cO, cP, y, cQ, cR, cS, W, X int32
	var z, cT, cU, cV, aS, Y, Z, cW, cX, A, cY, cZ, c0, aa, ab, ac int32
	var c1, ad, c2, c3, c4, c5, c6, aT, c7, c8, aU, aV, c9, da, db, dc int32
	var dd, de, df, aW, dg, dh, ae, aX, af, ag, di, aY, dj, dk, dl, dm int32
	var dn, do, dp, dq, aZ, dr, ds, dt, du, dv, dw, ah, dx, dy, dz, f int32
	var g, h, i, dA, dB, dC, dD, dE, dF, ai, dG, dH, dI int32
	B = 0
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	c = l0
	D = B
	k = B
h:
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	e = B
j:
	bf = m.G1
	aj = 0
	if base.B2i32(bf == aj)|base.B2i32(e == aj) != 0 {
		goto k
	}
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	n = D
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	E = n
p:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	d = k
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	s = E
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	N = s
v:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	aH = N
x:
	j = aH
b:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	O = j
z:
	cb = m.G1
	if cb == 0 {
		goto A
	}
	P = O
	Q = d
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	v = c
D:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	cj = m.G1
	if cj == 0 {
		goto G
	}
	R = v
	w = P
	x = Q
H:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	y = R
L:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
N:
	cS = m.G1
	if cS == 0 {
		goto O
	}
	W = y
	X = w
	z = x
P:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 7) != 0 {
		goto Q
	}
R:
	cV = m.G1
	if cV == 0 {
		goto S
	}
	aS = W
	Y = X
	Z = z
T:
	cW = m.G1
	if cW == 0 {
		goto U
	}
	A = aS
V:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 8) != 0 {
		goto W
	}
X:
	c0 = m.G1
	if c0 == 0 {
		goto Y
	}
	aa = A
	ab = Y
	ac = Z
Z:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 9) != 0 {
		goto aa
	}
ab:
	dv = m.G1
	if dv == 0 {
		goto ac
	}
	ah = aa
ad:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 10) != 0 {
		goto ae
	}
af:
	dz = m.G1
	if dz == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = a5
	D = a7
	k = a6
	goto h
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = i
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = f
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = h
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	m.StepsLeft = b
	return 0
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto j
k:
	m.StepsLeft = b - 1
	Fn6266(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		f = c
		g = D
		h = k
		i = 0
		goto a
	}
	goto l
m:
	bi = *(*int32)(unsafe.Add(a, uint32(c+96)))
	n = bi
	goto n
o:
	if n != 0 {
		P = n
		Q = k
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if ak == 0 {
		goto ah
	}
	an = ak
ai:
	E = an
	goto p
ah:
	al = *(*int32)(unsafe.Add(a, uint32(c+8)))
	am = base.B2i32(al < 0)
	if al < 0 {
		R = c
		w = am
		x = k
		goto H
	}
	an = am
	goto ai
q:
	o = 0
	bl = m.G1
	if bl == 2 {
		goto aj
	}
	ao = o
	ap = o
	aq = o
ak:
	bt = m.G1
	if bt == 2 {
		goto al
	}
	ar = o
am:
	bA = m.G1
	if bA == 0 {
		goto an
	}
	p = ao
	G = ap
	l = aq
ao:
	bD = m.G1
	if bD == 0 {
		goto ap
	}
	q = p
	I = G
aq:
	bJ = m.G1
	az = 0
	if base.B2i32(bJ == az)|base.B2i32(ar == az) != 0 {
		goto ar
	}
	aA = I
as:
	bM = m.G1
	if bM == 0 {
		goto at
	}
au:
	r = q
c:
	bN = m.G1
	if bN == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = 1
	bY = m.G1
	if bY == aC {
		f = c
		g = E
		h = k
		i = aC
		goto a
	}
	d = aB
	goto r
aj:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	br = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ao = bq
	ap = bs
	aq = br
	goto ak
aw:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = l
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	aB = 0
	goto d
al:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ar = bz
	goto am
an:
	bB = m.G0
	as = bB - 16
	m.G0 = as
	bC = *(*int32)(unsafe.Add(a, _consts[44]))
	p = 28502784
	G = bC
	l = as
	goto ao
ap:
	if G != 0 {
		r = p
		goto c
	}
	m.StepsLeft = b - 1
	at = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = at
	au = *(*int32)(unsafe.Add(a, uint32(at+28)))
	bE = *(*int32)(unsafe.Add(a, uint32(au+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(au+16)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+32)))
	if bE == bG {
		r = p
		goto c
	}
	av = *(*int32)(unsafe.Add(a, _consts[44]))
	if av != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	aw = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aw
	bH = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	ax = bI
ay:
	H = ax + 304
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if ay != 0 {
		r = H
		goto c
	}
	q = H
	I = ay
	goto aq
ax:
	ax = av
	goto ay
ar:
	m.StepsLeft = b - 1
	bK = Fn6355(m)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto aw
	}
	aA = bK
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	goto au
av:
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	m.G0 = l + 16
	aB = bO
	goto d
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	s = b0
	goto t
u:
	if s != 0 {
		j = s
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	b2 = base.B2i32(aD&16 == 0)
	if aD&16 == 0 {
		j = b2
		goto b
	}
	b3 = base.B2i32(d == 0)
	if d == 0 {
		j = b3
		goto b
	}
	aE = d & 3
	if aE != 0 {
		j = aE
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	t = base.B2i32(K&31 != 11)
	if K&31 != 11 {
		j = t
		goto b
	}
	if K&2048 != 0 {
		W = c
		X = t
		z = d
		goto P
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if L == 0 {
		aS = c
		Y = t
		Z = d
		goto T
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if b4 < 0 {
		aa = c
		ab = t
		ac = d
		goto Z
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L+12))))
	aG = base.B2i32(aF&16 == 0)
	if aF&16 == 0 {
		j = aG
		goto b
	}
	N = aG
	goto v
w:
	m.StepsLeft = b - 1
	b6 = Fn6282(m, d, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		f = c
		g = N
		h = d
		i = 2
		goto a
	}
	aH = b6
	goto x
y:
	m.StepsLeft = b - 1
	b9 = Fn6285(m, c)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		f = c
		g = j
		h = d
		i = 3
		goto a
	}
	O = b9
	goto z
A:
	if !(O < 0) {
		aI = c + 52
		aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
		u = 1
		*(*int32)(unsafe.Add(a, uint32(aI))) = aJ + u
		aK = c + 56
		cc = *(*int32)(unsafe.Add(a, uint32(aK)))
		*(*int32)(unsafe.Add(a, uint32(aK))) = cc - u
		cd = *(*int32)(unsafe.Add(a, uint32(c+48)))
		ce = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+cd))))
		m.StepsLeft = b
		return ce<<(uint(u)%32) | u
	}
	m.StepsLeft = b
	return 2
C:
	cg = *(*int32)(unsafe.Add(a, _consts[68]))
	v = cg
	goto D
E:
	m.StepsLeft = b - 1
	Fn5041(m, v, 25313411, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		f = v
		g = P
		h = Q
		i = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	S = 0
	cl = m.G1
	if cl == 2 {
		goto az
	}
	aM = S
	aN = S
aA:
	cs = m.G1
	if cs == 2 {
		goto aB
	}
	aO = S
aC:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
	U = aM
	V = aN
aE:
	cB = m.G1
	aQ = 0
	if base.B2i32(cB == aQ)|base.B2i32(aO == aQ) != 0 {
		goto aF
	}
aG:
	cD = m.G1
	if cD == 0 {
		goto aH
	}
e:
	cN = m.G1
	if cN == 1 {
		f = R
		g = w
		h = x
		i = 5
		goto a
	}
	goto J
az:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aL)))
	cr = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = cr
	aN = cq
	goto aA
aI:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = V
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = U
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	goto e
aB:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aO = cy
	goto aC
aD:
	cA = m.G0
	T = cA - 16
	m.G0 = T
	m.StepsLeft = b - 1
	aP = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aP
	U = aP
	V = T
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn10150(m, U)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aI
	}
	goto aG
aH:
	m.G0 = V + 16
	goto e
K:
	cP = *(*int32)(unsafe.Add(a, _consts[68]))
	y = cP
	goto L
M:
	m.StepsLeft = b - 1
	Fn5041(m, y, 27750416, 0)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		f = y
		g = w
		h = x
		i = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn5185(m, z)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		f = W
		g = X
		h = z
		i = 7
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cX = *(*int32)(unsafe.Add(a, _consts[68]))
	A = cX
	goto V
W:
	m.StepsLeft = b - 1
	Fn5041(m, A, 25238166, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		f = A
		g = Y
		h = Z
		i = 8
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ad = 0
	c2 = m.G1
	if c2 == 2 {
		goto aJ
	}
	aU = ad
	aV = ad
aK:
	c9 = m.G1
	if c9 == 2 {
		goto aL
	}
	aW = ad
aM:
	dg = m.G1
	if dg == 0 {
		goto aN
	}
	af = aU
	ag = aV
aO:
	di = m.G1
	aY = 0
	if base.B2i32(di == aY)|base.B2i32(aW == aY) != 0 {
		goto aP
	}
aQ:
	dk = m.G1
	if dk == 0 {
		goto aR
	}
f:
	du = m.G1
	if du == 1 {
		f = aa
		g = ab
		h = ac
		i = 9
		goto a
	}
	goto ab
aJ:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 8
	c6 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = c8
	aV = c7
	goto aK
aS:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ag
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = af
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	goto f
aL:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aW = df
	goto aM
aN:
	dh = m.G0
	ae = dh - 16
	m.G0 = ae
	m.StepsLeft = b - 1
	aX = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aX
	af = aX
	ag = ae
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn10150(m, af)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aS
	}
	goto aQ
aR:
	m.G0 = ag + 16
	goto f
ac:
	dw = *(*int32)(unsafe.Add(a, _consts[68]))
	ah = dw
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5041(m, ah, 27750416, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		f = ah
		g = ab
		h = ac
		i = 10
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6330(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bh, bi, bj, bk, bl, x, bm, bn, bo, bp, bq, br, c, at, L int32
	var j, ab, au, bs, bt, bu, bv, bw, bx, by, g, bz, av, aw, ac, k int32
	var bA, ax, bB, bC, h, bD, N, bE, bF, ay, B, l, bG, az, O, bH int32
	var ad, bI, bJ, bK, bL, bM, aA, bN, bO, aB, aC, bP, bQ, bR, bS, bT int32
	var bU, bV, aD, bW, bX, aE, bY, ae, P, bZ, aF, af, ag, aG, b0, C int32
	var b1, b2, Q, b3, aH, ah, b4, aI, D, aJ, b5, b6, b7, b8, b9, ca int32
	var cb, cc, aK, cd, ce, cf, aL, cg, ch, ci, cj, E, ck, aM, aN, R int32
	var S, cl, T, U, F, cm, aO, aP, cn, e, V, f, y, co, aQ, ai int32
	var cp, aR, cq, cr, W, cs, ct, aS, cu, G, aT, cv, aU, aV, d, n int32
	var cw, o, cx, aW, aj, i, X, cy, cz, cA, ak, cB, aX, cC, aY, cD int32
	var p, aZ, cE, a0, a1, a2, H, I, J, K, z, cF, al, am, an, Y int32
	var ao, cG, cH, cI, cJ, cK, cL, cM, a3, cN, cO, ap, Z, cP, cQ, cR int32
	var cS, cT, cU, cV, a4, cW, cX, a5, cY, a6, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, a7, c7, c8, c9, da, db, a8, a9, ba, aq, bb, dc, ar, dd int32
	var de, df, dg, dh, di, bc, dj, dk, as, aa, dl, dm, dn, do, dp, dq int32
	var dr, bd, ds, dt, be, du, bf, dv, dw, dx, dy, dz, dA, dB, dC, bg int32
	var dD, dE, dF, dG, dH, q, r, s, t, u, v, dI, dJ, dK, dL, dM int32
	var dN, A, dO, dP, dQ int32
	_, _ = cu, cD
	w = 0
	bh = m.G1
	if bh == 2 {
		goto i
	}
	c = l0
	at = w
	L = w
	j = w
	ab = w
	au = w
j:
	bs = m.G1
	if bs == 2 {
		goto k
	}
	g = w
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	ac = at
	k = au
n:
	bA = m.G1
	ax = 0
	if base.B2i32(bA == ax)|base.B2i32(g == ax) != 0 {
		goto o
	}
	h = ab
p:
	bD = m.G1
	if bD != 0 {
		goto q
	}
	N = base.B2i32(0 <= h)
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
	B = N
	l = L
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	O = B
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	E = h
z:
	ck = m.G1
	if ck == 0 {
		goto A
	}
	aN = O
B:
	R = aN
	S = E
d:
	cl = m.G1
	if cl == 0 {
		goto C
	}
	T = R
	U = l
	F = S
e:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	e = T
	V = U
	f = j
	y = F
E:
	co = m.G1
	if co == 0 {
		goto F
	}
	ai = V
G:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
	W = ai
I:
	cs = m.G1
	if cs == 0 {
		goto J
	}
	aU = e
	aV = W
K:
	d = aU
	n = aV
f:
	cw = m.G1
	if cw == 0 {
		goto L
	}
	aj = c
	i = f
	X = y
M:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	ak = aj
O:
	cB = m.G1
	if cB == 0 {
		goto P
	}
	a0 = ak
	a1 = d
	a2 = n
Q:
	H = a0
	I = a1
	J = a2
	K = i
	z = X
b:
	cF = m.G1
	if cF == 0 {
		goto R
	}
	al = H
	am = I
	an = J
	Y = K
	ao = z
S:
	cG = m.G1
	if cG == 0 {
		goto T
	}
U:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
W:
	db = m.G1
	if db == 0 {
		goto X
	}
	a8 = al
	a9 = am
	ba = an
	aq = Y
	bb = ao
Y:
	dc = m.G1
	if dc == 0 {
		goto Z
	}
	ar = a8
aa:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
ac:
	dH = m.G1
	if dH == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 24
	bl = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	br = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bm
	at = br
	L = bq
	j = bn
	ab = bo
	au = bp
	goto j
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = v
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = k
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 24
	m.StepsLeft = b
	return 0
k:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	g = by
	goto l
m:
	av = m.G0
	aw = av - 32
	m.G0 = aw
	ac = av
	k = aw
	goto n
o:
	m.StepsLeft = b - 1
	bB = Fn6257(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		q = c
		r = ac
		s = L
		t = j
		u = ab
		v = 0
		goto a
	}
	h = bB
	goto p
q:
	N = ac
	goto r
s:
	if N != 0 {
		T = N
		U = L
		F = h
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, _consts[69]))
	ay = bF - 33
	B = ay
	l = base.B2i32(15 < uint32(ay))
	goto t
u:
	if l != 0 {
		R = B
		S = h
		goto d
	}
	az = base.B2i32(int32(1)<<(uint(B)%32)&33025 == 0)
	if int32(1)<<(uint(B)%32)&33025 == 0 {
		R = az
		S = h
		goto d
	}
	O = az
	goto v
w:
	ad = 0
	bI = m.G1
	if bI == 2 {
		goto ae
	}
	aB = ad
	aC = ad
af:
	bP = m.G1
	if bP == 2 {
		goto ag
	}
	aD = ad
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	ae = aB
	P = aC
aj:
	bZ = m.G1
	if bZ == 0 {
		goto ak
	}
	ah = ae
al:
	b4 = m.G1
	aI = 0
	if base.B2i32(b4 == aI)|base.B2i32(aD == aI) != 0 {
		goto am
	}
g:
	b6 = m.G1
	if b6 == 0 {
		goto an
	}
h:
	aL = 1
	cg = m.G1
	if cg == aL {
		q = c
		r = O
		s = l
		t = j
		u = h
		v = aL
		goto a
	}
	goto x
ae:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(aA)))
	bO = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = bN
	aC = bO
	goto af
ao:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aJ
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ah
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = P
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	goto h
ag:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aD = bV
	goto ah
ai:
	bX = m.G0
	aE = bX - 16
	m.G0 = aE
	bY = *(*int32)(unsafe.Add(a, _consts[53]))
	ae = base.B2i32(bY == 0)
	P = aE
	goto aj
ak:
	if ae != 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, _consts[44]))
	if aF == 0 {
		goto ap
	}
	C = aF
aq:
	if C == 0 {
		Q = C
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[58]))
	if b1 != 0 {
		Q = C
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(C+328)))
	aH = b2
ar:
	ah = aH
	goto al
c:
	m.StepsLeft = b - 1
	b3 = Fn5587(m, Q)
	a = m.M
	b = m.StepsLeft
	aH = b3
	goto ar
ap:
	m.StepsLeft = b - 1
	af = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = af
	ag = 0
	if af == ag {
		Q = ag
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if aG == 0 {
		Q = ag
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	C = b0
	goto aq
am:
	D = 1
	aJ = 0
	m.StepsLeft = b - 1
	Fn5758(m, ah, D, D, D, aJ, D)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == D {
		goto ao
	}
	goto g
an:
	m.G0 = P + 16
	goto h
y:
	m.StepsLeft = b - 1
	ci = Fn6257(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		q = c
		r = O
		s = l
		t = j
		u = h
		v = 2
		goto a
	}
	E = ci
	goto z
A:
	aM = base.B2i32(0 <= E)
	if 0 <= E {
		T = aM
		U = l
		F = E
		goto e
	}
	aN = aM
	goto B
C:
	H = 28745332
	I = R
	J = l
	K = j
	z = S
	goto b
D:
	if F != 0 {
		H = c
		I = T
		J = U
		K = j
		z = F
		goto b
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	cn = *(*int32)(unsafe.Add(a, _consts[70]))
	e = cn
	V = base.B2i32(aP < aO)
	f = aP
	y = aO
	goto E
F:
	if V != 0 {
		d = e
		n = V
		goto f
	}
	aQ = base.B2i32(uint32(f) <= uint32(e))
	if uint32(f) <= uint32(e) {
		d = e
		n = aQ
		goto f
	}
	ai = aQ
	goto G
H:
	aR = 3
	m.StepsLeft = b - 1
	cq = Fn12423(m, f, aR, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		q = c
		r = e
		s = ai
		t = f
		u = y
		v = aR
		goto a
	}
	W = cq
	goto I
J:
	if W == -1 {
		goto as
	}
at:
	aS = e
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = 28472392
	G = *(*int32)(unsafe.Add(a, _consts[70]))
	if G == aS {
		goto av
	}
	aT = G
aw:
	*(*int32)(unsafe.Add(a, _consts[70])) = aT
	if uint32(G) < uint32(f) {
		aS = G
		goto au
	}
	cv = *(*int32)(unsafe.Add(a, _consts[70]))
	aU = cv
	aV = G
	goto K
as:
	ct = *(*int32)(unsafe.Add(a, _consts[69]))
	if ct == 8 {
		al = c
		am = e
		an = W
		Y = f
		ao = y
		goto S
	}
	goto at
av:
	aT = f
	goto aw
L:
	o = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cx = base.B2i32(o < 0)
	if o < 0 {
		H = cx
		I = d
		J = n
		K = o
		z = y
		goto b
	}
	aW = base.B2i32(uint32(o) <= uint32(d))
	if uint32(o) <= uint32(d) {
		H = aW
		I = d
		J = n
		K = o
		z = y
		goto b
	}
	aj = aW
	i = o
	X = 0
	goto M
N:
	m.StepsLeft = b - 1
	cz = Fn12423(m, i, 3, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		q = aj
		r = d
		s = n
		t = i
		u = X
		v = 4
		goto a
	}
	ak = cz
	goto O
P:
	if ak == -1 {
		goto ax
	}
ay:
	aY = d
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = 28472392
	p = *(*int32)(unsafe.Add(a, _consts[70]))
	if p == aY {
		goto aA
	}
	aZ = p
aB:
	*(*int32)(unsafe.Add(a, _consts[70])) = aZ
	cE = base.B2i32(uint32(p) < uint32(i))
	if uint32(p) < uint32(i) {
		aY = p
		goto az
	}
	a0 = cE
	a1 = p
	a2 = p
	goto Q
ax:
	aX = *(*int32)(unsafe.Add(a, _consts[69]))
	cC = base.B2i32(aX == 8)
	if aX == 8 {
		a8 = cC
		a9 = d
		ba = n
		aq = i
		bb = X
		goto Y
	}
	goto ay
aA:
	aZ = i
	goto aB
R:
	m.G0 = k + 32
	m.StepsLeft = b
	return z
T:
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	goto U
V:
	cI = m.G1
	if cI == 2 {
		goto aC
	}
	ap = 25345150
	Z = k
aD:
	cP = m.G1
	if cP == 2 {
		goto aE
	}
	a4 = 0
aF:
	cW = m.G1
	if cW == 0 {
		goto aG
	}
aH:
	cY = m.G1
	a6 = 0
	if base.B2i32(cY == a6)|base.B2i32(a4 == a6) != 0 {
		goto aI
	}
aJ:
	c0 = m.G1
	if c0 == 0 {
		goto aK
	}
aL:
	da = m.G1
	if da == 1 {
		q = al
		r = am
		s = an
		t = Y
		u = ao
		v = 5
		goto a
	}
	goto W
aC:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(a3)))
	cO = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ap = cN
	Z = cO
	goto aD
aM:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ap
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = Z
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	goto aL
aE:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a4 = cV
	goto aF
aG:
	cX = m.G0
	a5 = cX - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = Z
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5069(m, ap, Z)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aM
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aq
	ar = k + 16
	goto aa
ab:
	de = m.G1
	if de == 2 {
		goto aN
	}
	as = 25345150
	aa = ar
aO:
	dl = m.G1
	if dl == 2 {
		goto aP
	}
	bd = 0
aQ:
	ds = m.G1
	if ds == 0 {
		goto aR
	}
aS:
	du = m.G1
	bf = 0
	if base.B2i32(du == bf)|base.B2i32(bd == bf) != 0 {
		goto aT
	}
aU:
	dw = m.G1
	if dw == 0 {
		goto aV
	}
aW:
	dG = m.G1
	if dG == 1 {
		q = ar
		r = a9
		s = ba
		t = aq
		u = bb
		v = 6
		goto a
	}
	goto ac
aN:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bc)))
	dk = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	as = dj
	aa = dk
	goto aO
aX:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = as
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aa
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	goto aW
aP:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bd = dr
	goto aQ
aR:
	dt = m.G0
	be = dt - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = aa
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5069(m, as, aa)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aX
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6755(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bx, by, bz, bA, bB, f, bC, bD, bE, bF, bG, bH, bI, d, ay int32
	var az, aA, r, s, t, bJ, bK, bL, bM, bN, bO, bP, l, bQ, aB, aC int32
	var V, u, n, bR, aD, bS, v, bT, aE, bU, aF, bV, aG, aH, w, x int32
	var bW, aI, bX, bY, c, bZ, j, aJ, W, b0, b1, X, y, b2, Y, aK int32
	var Z, aL, aM, aN, aO, o, g, aP, z, p, b3, b4, b5, b6, aa, A int32
	var ab, b7, aQ, b8, B, C, b9, D, ca, cb, cc, cd, ce, E, cf, cg int32
	var ch, ci, F, aR, aS, aT, cj, ck, cl, cm, cn, co, cp, ac, cq, cr int32
	var ad, cs, k, G, ae, ct, aU, cu, cv, af, cw, cx, cy, cz, aV, cA int32
	var cB, aW, aX, cC, cD, cE, cF, cG, cH, H, cI, cJ, cK, aY, aZ, cL int32
	var I, cM, cN, a0, a1, cO, ag, ah, ai, cP, aj, cQ, cR, cS, cT, cU int32
	var ak, cV, cW, cX, al, am, a2, cY, cZ, c0, c1, c2, c3, c4, a3, c5 int32
	var a4, c6, c7, q, an, c8, a5, c9, a6, da, db, h, dc, dd, a7, J int32
	var a8, a9, ba, de, df, dg, dh, di, dj, dk, ao, dl, dm, dn, ap, do int32
	var aq, dp, ar, K, as, L, dq, dr, ds, dt, bb, bc, bd, be, bf, at int32
	var bg, bh, bi, bj, bk, du, au, bl, bm, bn, bo, bp, dv, bq, dw, dx int32
	var dy, dz, dA, br, dB, dC, av, bs, dD, dE, dF, dG, dH, dI, dJ, bt int32
	var dK, dL, N, dM, aw, ax, dN, bu, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var bv, dW, dX, dY, dZ, d0, O, P, Q, R, S, T, U, d1, d2, d3 int32
	var d4, d5, d6, i, d7, d8, d9 int32
	var bw int64
	e = 0
	bx = m.G1
	if bx == 2 {
		goto f
	}
	d = l0
	ay = e
	az = e
	aA = e
	r = e
	s = e
	t = e
g:
	bJ = m.G1
	if bJ == 2 {
		goto h
	}
	l = e
i:
	bQ = m.G1
	if bQ == 0 {
		goto j
	}
	V = ay
	u = az
	n = aA
k:
	bR = m.G1
	if bR == 0 {
		goto l
	}
	w = V
	x = u
m:
	bW = m.G1
	aI = 0
	if base.B2i32(bW == aI)|base.B2i32(l == aI) != 0 {
		goto n
	}
	c = r
o:
	bZ = m.G1
	if bZ == 0 {
		goto p
	}
	aL = w
	aM = x
	aN = n
	aO = s
	o = t
q:
	g = aL
	aP = aM
	z = aN
	p = aO
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	A = aP
	ab = z
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
	B = A
	C = ab
v:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	I = p
x:
	cM = m.G1
	if cM == 0 {
		goto y
	}
	ag = B
	ah = C
	ai = I
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	aq = ag
B:
	dp = m.G1
	if dp == 0 {
		goto C
	}
	bc = g
	bd = aq
	be = ah
	bf = o
D:
	at = bc
	bg = bd
	bh = be
	bi = c
	bj = ai
	bk = bf
E:
	du = m.G1
	if du == 0 {
		goto F
	}
	au = at
	bl = bg
	bm = bh
	bn = bi
	bo = bj
	bp = bk
G:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 28
	bB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bC
	ay = bI
	az = bH
	aA = bD
	r = bE
	s = bG
	t = bF
	goto g
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = U
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = S
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 28
	m.StepsLeft = b
	return 0
h:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	l = bP
	goto i
j:
	aB = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+80)))
	V = aB
	u = base.B2i32(aC == 0)
	n = aC
	goto k
l:
	if u == 0 {
		goto K
	}
	v = V
L:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(v+86))))
	if bT&128 == 0 {
		goto M
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v+80)))
	aF = bU + 24
	bV = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = aF
	aH = bV
N:
	w = aH
	x = aG
	goto m
K:
	aD = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if aD != 0 {
		at = aD
		bg = u
		bh = n
		bi = r
		bj = s
		bk = t
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	v = bS
	goto L
M:
	aE = *(*int32)(unsafe.Add(a, uint32(v+88)))
	aG = aE
	aH = aE & 8191
	goto N
n:
	m.StepsLeft = b - 1
	bX = Fn5704(m, w, 4)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		O = w
		P = x
		Q = n
		R = r
		S = s
		T = t
		U = 0
		goto a
	}
	c = bX
	goto o
p:
	j = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(j+86))))
	if W&128 == 0 {
		goto O
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j+80)))
	X = *(*int32)(unsafe.Add(a, uint32(b1+24)))
	if 1073741824 <= uint32(X) {
		au = X
		bl = x
		bm = j
		bn = c
		bo = W
		bp = aJ
		goto G
	}
	y = X
P:
	b2 = base.B2i32(y == 0)
	if y == 0 {
		Z = b2
		goto c
	}
	Y = y << 2
	aK = base.B2i32(Y == 0)
	if Y == 0 {
		Z = aK
		goto c
	}
	base.MemoryCopy(m, c, aJ, Y)
	Z = aK
c:
	aL = 0
	aM = Z
	aN = j
	aO = W
	o = d + 4
	goto q
O:
	b0 = *(*int32)(unsafe.Add(a, uint32(j+88)))
	y = b0 & 8191
	goto P
s:
	if p&128 == 0 {
		goto Q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(z+80)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+24)))
	aa = b6
R:
	A = base.B2i32(uint32(aa) <= uint32(g))
	ab = aa
	goto t
Q:
	b4 = *(*int32)(unsafe.Add(a, uint32(z+88)))
	aa = b4 & 8191
	goto R
u:
	if A != 0 {
		ag = A
		ah = ab
		ai = p
		goto z
	}
	aQ = c + g<<2
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	B = b8
	C = aQ
	goto v
w:
	D = 0
	ca = m.G1
	if ca == 2 {
		goto S
	}
	F = B
	aR = D
	aS = D
	aT = D
T:
	cj = m.G1
	if cj == 2 {
		goto U
	}
	ac = D
V:
	cq = m.G1
	if cq == 0 {
		goto W
	}
	k = aR
	G = aS
	ae = aT
X:
	ct = m.G1
	aU = 0
	if base.B2i32(ct == aU)|base.B2i32(ac == aU) != 0 {
		goto Y
	}
	af = G
Z:
	cw = m.G1
	if cw == 0 {
		goto aa
	}
ab:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(ac == 1) != 0 {
		goto ac
	}
ad:
	cB = m.G1
	if cB == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = 1
	cL = m.G1
	if cL == aZ {
		O = g
		P = B
		Q = C
		R = c
		S = p
		T = o
		U = aZ
		goto a
	}
	I = aY
	goto x
S:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	cg = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = cf
	aR = ci
	aS = ch
	aT = cg
	goto T
e:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aX
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ae
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	aY = 0
	goto d
U:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	ac = cp
	goto V
W:
	cr = m.G0
	ad = cr - 16
	m.G0 = ad
	cs = *(*int32)(unsafe.Add(a, _consts[71]))
	k = ad
	G = cs
	ae = ad + 12
	goto X
Y:
	m.StepsLeft = b - 1
	cu = Fn9388(m, G, F, ae)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aW = G
		aX = 0
		goto e
	}
	af = cu
	goto Z
aa:
	if af == 0 {
		*(*int32)(unsafe.Add(a, uint32(k))) = F
		goto ab
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.G0 = k + 16
	aY = cy
	goto d
ac:
	m.StepsLeft = b - 1
	Fn5071(m, 25224189, k)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cA = m.G1
	if cA == aV {
		aW = af
		aX = aV
		goto e
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(C))) = I
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[72]))))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = a0 + 86
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	g = g + cN
	aP = a1
	z = a0
	p = cO
	goto r
A:
	aj = 0
	cQ = m.G1
	if cQ == 2 {
		goto af
	}
	al = d
	am = aj
	a2 = aj
ag:
	cY = m.G1
	if cY == 2 {
		goto ah
	}
	a3 = aj
ai:
	c5 = m.G1
	if c5 == 0 {
		goto aj
	}
	q = al
	an = a2
ak:
	c8 = m.G1
	if q != 0 {
		goto al
	}
	a5 = 1
am:
	if a5 != 0 {
		goto an
	}
	ba = q
ao:
	de = m.G1
	if de == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	do = m.G1
	if do == 1 {
		O = g
		P = ag
		Q = ah
		R = c
		S = ai
		T = o
		U = 2
		goto a
	}
	aq = ap
	goto B
af:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	cW = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = cV
	am = cW
	a2 = cX
	goto ag
aq:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = q
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 12
	ap = 0
	goto b
ah:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	a3 = c4
	goto ai
aj:
	a4 = al + 4
	c6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+80)))
	q = c7
	an = a4
	goto ak
al:
	a5 = c8
	goto am
an:
	c9 = m.G1
	a6 = 0
	if base.B2i32(c9 == a6)|base.B2i32(a3 == a6) != 0 {
		goto ar
	}
	h = am
as:
	dc = m.G1
	if dc == 0 {
		goto at
	}
	a9 = q
au:
	ba = a9
	goto ao
ar:
	m.StepsLeft = b - 1
	da = Fn5780(m, 24)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aq
	}
	h = da
	goto as
at:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(h))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bw
	dd = *(*int32)(unsafe.Add(a, uint32(an)))
	a7 = dd + 80
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	if J != 0 {
		goto av
	}
	a8 = h
aw:
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	if J == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn5805(m, h, 24)
	a = m.M
	b = m.StepsLeft
	a9 = J
	goto au
av:
	a8 = J
	goto aw
ax:
	ap = h
	goto b
ap:
	ap = ba
	goto b
C:
	ar = aq + 16
	K = *(*int32)(unsafe.Add(a, uint32(ar)))
	if K != 0 {
		goto ay
	}
	as = c
az:
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if K == 0 {
		goto aA
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(L+86))))
	if dq&128 == 0 {
		goto aB
	}
	ds = *(*int32)(unsafe.Add(a, uint32(L+80)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+24)))
	bb = dt
aC:
	m.StepsLeft = b - 1
	Fn5805(m, c, bb<<2)
	a = m.M
	b = m.StepsLeft
	bc = K
	bd = ar
	be = L
	bf = as
	goto D
ay:
	as = K
	goto az
aA:
	m.StepsLeft = b
	return c
aB:
	dr = *(*int32)(unsafe.Add(a, uint32(L+88)))
	bb = dr & 8191
	goto aC
F:
	m.StepsLeft = b
	return at
H:
	bq = 0
	dw = m.G1
	if dw == 2 {
		goto aD
	}
	av = 4
	bs = bq
aE:
	dD = m.G1
	if dD == 2 {
		goto aF
	}
	bt = bq
aG:
	dK = m.G1
	if dK == 0 {
		goto aH
	}
	aw = av
	ax = bs
aI:
	dN = m.G1
	bu = 0
	if base.B2i32(dN == bu)|base.B2i32(bt == bu) != 0 {
		goto aJ
	}
aK:
	dP = m.G1
	if dP == 0 {
		goto aL
	}
aM:
	dZ = m.G1
	if dZ == 1 {
		O = au
		P = bl
		Q = bm
		R = bn
		S = bo
		T = bp
		U = 3
		goto a
	}
	goto I
aD:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(br)))
	dC = *(*int32)(unsafe.Add(a, uint32(br)+4))
	av = dB
	bs = dC
	goto aE
aN:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aw
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = ax
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	goto aM
aF:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bt = dJ
	goto aG
aH:
	dL = m.G0
	N = dL - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N))) = av
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = au
	dM = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = dM
	ax = N
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5041(m, aw, 25349861, ax)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aN
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, al, am, an, ao, ap, e, aq, ar, as, at, au, av, aw, ax, d int32
	var k, t, g, h, c, D, E, ay, az, aA, aB, aC, aD, aE, u, aF int32
	var aG, l, F, aH, aI, G, H, v, I, J, K, aJ, aK, L, aL, aM int32
	var w, N, n, i, aN, aO, O, P, aP, aQ, aR, x, Q, y, o, p int32
	var aS, R, aT, aU, j, aV, S, T, z, aW, A, U, V, W, aX, aY int32
	var X, aZ, a0, q, Y, Z, aa, a1, a2, ab, ac, B, a3, a4, a5, C int32
	var ad, ae, a6, af, a7, a8, ag, ah, ai, aj, a9, ba, bb, bc, bd, be int32
	var f, bf, bg, bh int32
	var r, ak int64
	s = 0
	al = m.G1
	if al == 2 {
		goto f
	}
	d = l0
	k = l1
	t = l2
	g = l3
	h = l4
	c = l5
	D = s
	E = s
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	u = s
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	o = D
	p = E
k:
	aS = m.G1
	R = 0
	if base.B2i32(aS == R)|base.B2i32(u == R) != 0 {
		goto l
	}
	j = o
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	z = k
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	C = z
	ad = g
	ae = j
q:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
a:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
f:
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
	d = aq
	k = ax
	t = ar
	g = as
	h = at
	c = au
	D = av
	E = aw
	goto g
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = aj
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 32
	m.StepsLeft = b
	return
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	u = aE
	goto i
j:
	aG = m.G0
	l = aG - 16
	m.G0 = l
	if c == 0 {
		n = d
		goto c
	}
	if c&1 != 0 {
		goto u
	}
	H = c
	v = d
v:
	if c == 1 {
		n = v
		goto c
	}
	I = H
	J = v
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(J+K)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+104)))
	L = *(*int32)(unsafe.Add(a, uint32(aK+K)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(L+86))))
	if aL&32 != 0 {
		goto x
	}
	w = 0
y:
	N = I - 2
	if N != 0 {
		I = N
		J = w
		goto w
	}
	n = w
c:
	i = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(i+86))))
	if aN&32 != 0 {
		goto z
	}
A:
	r = *(*int64)(unsafe.Add(a, uint32(i+16)))
	O = base.I32_wrap_i64(r)
	ak = r & 1
	if ak == 0 {
		goto B
	}
	P = i + 17
C:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aP&64 == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ak == 0 {
		goto D
	}
	if r&16384 == 0 {
		x = 0
		goto e
	}
	x = base.I32_wrap_i64(int64(uint64(r)>>40))&255 - 1
e:
	if aQ-x == h {
		Q = 30
		goto E
	}
d:
	Q = 28
E:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c<<(uint(y)%32) | y
	*(*int32)(unsafe.Add(a, uint32(l))) = h<<(uint(y)%32) + 5
	o = Q
	p = l
	goto k
u:
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(F+86))))
	if aH&32 != 0 {
		goto F
	}
	G = 0
G:
	H = c - 1
	v = G
	goto v
F:
	aI = *(*int32)(unsafe.Add(a, uint32(F+104)))
	G = aI
	goto G
x:
	aM = *(*int32)(unsafe.Add(a, uint32(L+104)))
	w = aM
	goto y
z:
	aO = *(*int32)(unsafe.Add(a, uint32(i+108)))
	if n != aO {
		goto d
	}
	goto A
B:
	P = O
	goto C
D:
	aR = *(*int32)(unsafe.Add(a, uint32(O+20)))
	x = aR
	goto e
l:
	m.StepsLeft = b - 1
	aT = Fn6741(m, d, t, g, o, 2, p)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		ag = k
		ah = g
		ai = o
		aj = 0
		goto b
	}
	j = aT
	goto m
n:
	S = k + 12
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = T
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(T+4))) = j
	z = base.B2i32(c <= 0)
	goto o
p:
	if z != 0 {
		goto a
	}
	if c != 1 {
		goto H
	}
	Z = g
	aa = d
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+104)))
	ab = Z
	ac = a2
J:
	B = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(B+24)))
	a4 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3+(a4-h)<<2)))
	C = a5
	ad = ab
	ae = B
	goto q
H:
	A = c & 1
	U = c & 2147483646
	V = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 4
	aX = *(*int32)(unsafe.Add(a, uint32(V+W)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+104)))
	X = *(*int32)(unsafe.Add(a, uint32(aY+W)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(X+86))))
	if aZ&32 != 0 {
		goto L
	}
	q = 0
M:
	Y = U - 2
	if Y != 0 {
		U = Y
		V = q
		goto K
	}
	if A == 0 {
		ab = A
		ac = q
		goto J
	}
	Z = A
	aa = q
	goto I
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(X+104)))
	q = a0
	goto M
r:
	m.StepsLeft = b - 1
	Fn6754(m, d, c, C)
	a = m.M
	b = m.StepsLeft
	af = 1
	a7 = m.G1
	if a7 == af {
		ag = C
		ah = ad
		ai = ae
		aj = af
		goto b
	}
	goto a
s:
	m.G0 = p + 16
	goto t
}
func Fn7054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aK, aL, aM, aN, aO, g, aP, aQ, aR, aS, aT, aU, aV, aW, y int32
	var j, z, c, aa, ab, ac, ad, aX, aY, aZ, a0, a1, a2, a3, A, a4 int32
	var a5, p, i, ae, d, q, B, e, af, a6, C, D, a7, ag, E, k int32
	var F, ah, ai, aj, ak, al, G, H, I, a8, am, r, a9, an, s, J int32
	var t, u, ba, v, K, ao, bb, ap, l, L, aq, ar, bc, N, as, O int32
	var at, P, Q, au, n, bd, o, w, be, bf, av, aw, R, ax, ay, S int32
	var T, U, bg, az, bh, bi, bj, bk, bl, aA, bm, bn, V, x, bo, bp int32
	var bq, br, bs, bt, bu, aB, bv, bw, aC, bx, aD, by, bz, bA, bB, bC int32
	var bD, bE, bF, aE, bG, bH, bI, bJ, bK, W, X, Y, bL, bM, Z, bN int32
	var aF, bO, bP, aG, aH, aI, aJ, bQ, bR, bS, bT, bU, bV, h, bW, bX int32
	var bY int32
	_ = ba
	f = 0
	aK = m.G1
	if aK == 2 {
		goto d
	}
	y = l0
	j = l1
	z = l2
	c = l3
	aa = f
	ab = f
	ac = f
	ad = f
e:
	aX = m.G1
	if aX == 2 {
		goto f
	}
	A = f
g:
	a4 = m.G1
	if a4 == 0 {
		goto h
	}
	N = j
	as = aa
	O = ab
	at = f
	P = ac
	Q = f
	au = f
	n = ad
i:
	bd = m.G1
	if bd == 0 {
		goto j
	}
	S = c
	T = as
	U = O
k:
	bg = m.G1
	az = 0
	if base.B2i32(bg == az)|base.B2i32(A == az) != 0 {
		goto l
	}
m:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	W = S
	X = T
	Y = U
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	Z = W
q:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(A == 1) != 0 {
		goto r
	}
s:
	bP = m.G1
	if bP == 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
d:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 32
	aO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = aP
	j = aW
	z = aQ
	c = aR
	aa = aS
	ab = aT
	ac = aU
	ad = aV
	goto e
c:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aJ
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = n
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 32
	m.StepsLeft = b
	return
f:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	A = a3
	goto g
h:
	a5 = m.G0
	p = a5 - 16
	m.G0 = p
	i = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	ae = 8
	d = *(*int32)(unsafe.Add(a, uint32(j+ae)))
	q = *(*int32)(unsafe.Add(a, uint32(c+60)))
	B = *(*int32)(unsafe.Add(a, uint32(q+ae)))
	e = *(*int32)(unsafe.Add(a, uint32(c+112)))
	af = B + e<<2
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(a6) <= uint32(d) {
		goto v
	}
	ak = e - 8
	if uint32(e) < uint32(ak) {
		goto w
	}
	al = ak
x:
	G = e
	H = af - 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(G) <= uint32(al) {
		goto b
	}
	I = G - 1
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(d) < uint32(a8) {
		G = I
		H = H - 4
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c+112))) = I
	l = I + i
a:
	L = *(*int32)(unsafe.Add(a, uint32(j+16)))
	aq = L & 2147483647
	ar = 4
	bc = *(*int32)(unsafe.Add(a, uint32(j+ar)))
	N = bc
	as = aq
	O = 0
	at = L - 1
	P = l
	Q = L
	au = aq - ar
	n = p
	goto i
b:
	am = 8
	r = p + am
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(q+am)))
	s = 0
	J = a9 - 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(uint32(J-s)>>1) + s
	u = *(*int32)(unsafe.Add(a, uint32(an+t<<2)))
	if d == u {
		goto A
	}
	ba = base.B2i32(uint32(u) < uint32(d))
	if uint32(u) < uint32(d) {
		goto B
	}
	v = s
C:
	if uint32(u) < uint32(d) {
		goto D
	}
	K = t - 1
E:
	if uint32(v) <= uint32(K) {
		s = v
		J = K
		goto z
	}
	ao = v - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao + i
	bb = *(*int32)(unsafe.Add(a, uint32(an+ao<<2)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d - bb
F:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c+112))) = ap - i
	l = ap
	goto a
v:
	C = e + 1
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(C) < uint32(D) {
		goto G
	}
H:
	l = e + i
	goto a
I:
	ag = e + 9
	if uint32(ag) < uint32(D) {
		goto J
	}
	E = D
K:
	if uint32(E) <= uint32(C) {
		goto b
	}
	k = e
	F = B + e<<2 + 4
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(d) < uint32(ah) {
		goto M
	}
	if d == ah {
		goto N
	}
	aj = k + 1
	if E-1 != aj {
		k = aj
		F = F + 4
		goto L
	}
	goto b
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(B+C<<2)))
	if uint32(a7) <= uint32(d) {
		goto I
	}
	goto H
J:
	E = ag
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = k
	l = k + i
	goto a
N:
	ai = k + 1
	*(*int32)(unsafe.Add(a, uint32(c+112))) = ai
	l = ai + i
	goto a
w:
	al = 0
	goto x
A:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = i + t
	goto F
B:
	v = t + 1
	goto C
D:
	K = J
	goto E
j:
	o = c
	w = O
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if Q < 0 {
		goto P
	}
	av = at
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(be+av<<2)))
	if aw != -1 {
		W = o
		X = aw
		Y = w
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(o+16)))
	ax = 0
	ay = base.B2i32(R == ax)
	if ay == ax {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	S = R
	T = ay
	U = w
	goto k
P:
	bf = *(*int32)(unsafe.Add(a, uint32(o+92)))
	av = au + bf
	goto Q
R:
	o = R
	w = w + 1
	goto O
l:
	bh = m.G1
	if bh == 2 {
		goto S
	}
	V = 25174909
	x = n
T:
	bo = m.G1
	if bo == 2 {
		goto U
	}
	aB = 0
V:
	bv = m.G1
	if bv == 0 {
		goto W
	}
X:
	bx = m.G1
	aD = 0
	if base.B2i32(bx == aD)|base.B2i32(aB == aD) != 0 {
		goto Y
	}
Z:
	bz = m.G1
	if bz == 0 {
		goto aa
	}
ab:
	bJ = m.G1
	if bJ == 1 {
		aG = S
		aH = T
		aI = U
		aJ = 0
		goto c
	}
	goto m
S:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(aA)))
	bn = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	V = bm
	x = bn
	goto T
ac:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = V
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = x
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	goto ab
U:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	aB = bu
	goto V
W:
	bw = m.G0
	aC = bw - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = x
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5069(m, V, x)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ac
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5072(m)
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
	bM = *(*int32)(unsafe.Add(a, uint32(W+80)))
	Z = bM - X
	goto q
r:
	m.StepsLeft = b - 1
	Fn6834(m, y, z, P, N, Z, Y)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bO = m.G1
	if bO == aF {
		aG = Z
		aH = X
		aI = Y
		aJ = aF
		goto c
	}
	goto s
t:
	m.G0 = n + 16
	goto u
}
func Fn7080(m *base.Module, l0 int32, l1 int32, l2 int32) {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var k, aV, aW, aX, aY, aZ, f, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, g, b, j, as, at, au, E, R, I, o, av, bb, bc, bd int32
	var be, bf, bg, bh, S, bi, aw, ax, s, p, J, K, bj, c, bk, d int32
	var bl, e, ay, L, az, aA, N, O, n, bm, F, G, bn, t, u, v int32
	var w, x, T, U, V, W, X, bo, aB, bp, bq, y, br, aC, Y, P int32
	var Z, aa, ab, bs, ac, aD, Q, ad, ae, af, ag, H, bt, aE, aF, aG int32
	var ah, ai, aj, ak, al, am, bu, bv, bw, aH, aI, aJ, an, ao, aK, ap int32
	var aq, aL, ar, bx, l, q, z, A, B, C, D, by, bz, aM, bA, r int32
	var bB, aN, aO, aP, aQ, aR, aS, aT, aU, bC, bD, bE, bF, bG, bH, h int32
	var bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS int64
	k = 0
	aV = m.G1
	if aV == 2 {
		goto e
	}
	g = l0
	b = l1
	j = l2
	as = k
	at = k
	au = k
	E = k
	R = k
	I = k
	o = k
	av = k
f:
	bb = m.G1
	if bb == 2 {
		goto g
	}
	S = k
h:
	bi = m.G1
	if bi == 0 {
		goto i
	}
	s = as
	p = at
	J = au
	K = av
j:
	bj = m.G1
	if bj == 0 {
		goto k
	}
	T = J
	U = E
	V = R
	W = I
	X = o
l:
	bo = m.G1
	aB = 0
	if base.B2i32(bo == aB)|base.B2i32(S == aB) != 0 {
		goto m
	}
	y = s
n:
	br = m.G1
	if br == 0 {
		goto o
	}
	aC = y
	Y = T
	P = U
	Z = V
	aa = W
	ab = X
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	aD = aC
r:
	Q = aD
	ad = Y
	ae = P
	af = Z
	ag = aa
	H = ab
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	aG = Q
u:
	ah = aG
	ai = ad
	aj = ae
	ak = af
	al = ag
	am = H
c:
	bu = m.G1
	if bu != 0 {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	aH = 1
	aI = bv
	aJ = bw<<(uint(aH)%32) | aH
w:
	an = aI
	ao = ai
	aK = aj
	ap = ak
	aq = al
	aL = am
	ar = aJ
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	l = ar
	q = an
	z = ao
	A = aK
	B = ap
	C = aq
	D = aL
a:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(S == 1) != 0 {
		goto z
	}
	r = q
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
C:
	m.StepsLeft = i
	return
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 44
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
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = a0
	b = ba
	j = a1
	as = a2
	at = a3
	au = a4
	E = a5
	R = a6
	I = a7
	o = a8
	av = a9
	goto f
d:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aU
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = aT
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = K
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 44
	m.StepsLeft = i
	return
g:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	S = bh
	goto h
i:
	aw = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	s = ax & 48
	p = ax
	J = base.B2i32(255 < uint32(aw))
	K = aw
	goto j
k:
	if J != 0 {
		t = J
		u = E
		v = R
		w = I
		x = o
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bk = base.B2i32(255 < uint32(c))
	if 255 < uint32(c) {
		t = c
		u = E
		v = bk
		w = I
		x = o
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bl = base.B2i32(255 < uint32(d))
	if 255 < uint32(d) {
		t = c
		u = E
		v = d
		w = bl
		x = o
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ay = base.B2i32(255 < uint32(e))
	if 255 < uint32(e) {
		t = c
		u = ay
		v = d
		w = e
		x = o
		goto b
	}
	if p&64 != 0 {
		goto D
	}
	N = ay
	O = o
E:
	if s == 0 {
		goto F
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if 255 < uint32(n) {
		l = b
		q = n
		z = c
		A = N
		B = d
		C = e
		D = O
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if 127 < uint32(bm) {
		l = b
		q = n
		z = c
		A = N
		B = d
		C = e
		D = O
		goto a
	}
	F = p & 32
	G = d + (c + (K + int32(uint32(p)>>2)&1))
	if p&16 == 0 {
		aC = n
		Y = c
		P = F
		Z = d
		aa = e
		ab = G
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bn != n+G {
		l = b
		q = n
		z = c
		A = F
		B = d
		C = e
		D = G
		goto a
	}
	if F == 0 {
		ah = n
		ai = c
		aj = F
		ak = d
		al = e
		am = G
		goto c
	}
	Q = n + 1
	ad = c
	ae = F
	af = d
	ag = e
	H = G
	goto s
b:
	if s != 0 {
		l = b
		q = s
		z = t
		A = u
		B = v
		C = w
		D = x
		goto a
	}
	T = t
	U = u
	V = v
	W = w
	X = x
	goto l
D:
	L = e - 1
	az = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aA = base.B2i32(L != az)
	if L != az {
		t = c
		u = aA
		v = d
		w = e
		x = L
		goto b
	}
	N = aA
	O = L
	goto E
F:
	an = 0
	ao = c
	aK = N
	ap = d
	aq = e
	aL = O
	ar = 1
	goto x
m:
	m.StepsLeft = i - 1
	bp = Fn5780(m, 24)
	a = m.M
	i = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		aN = b
		aO = s
		aP = T
		aQ = U
		aR = V
		aS = W
		aT = X
		aU = 0
		goto d
	}
	y = bp
	goto n
o:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(y))) = bN
	*(*int64)(unsafe.Add(a, uint32(g+16))) = base.I64_extend_i32_u(y)
	m.StepsLeft = i
	return
q:
	ac = 0
	if P == ac {
		ah = ac
		ai = Y
		aj = P
		ak = Z
		al = aa
		am = ab
		goto c
	}
	aD = ac
	goto r
t:
	aE = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aF = base.B2i32(aE != Q+H)
	if aE != Q+H {
		l = b
		q = aF
		z = ad
		A = ae
		B = af
		C = ag
		D = H
		goto a
	}
	aG = aF
	goto u
v:
	aI = ah
	aJ = b
	goto w
y:
	*(*uint8)(unsafe.Add(a, uint32(g+23))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(g+22))) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(g+21))) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(g+20))) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(g+19))) = uint8(ao)
	*(*uint16)(unsafe.Add(a, uint32(g+17))) = uint16(p)
	*(*uint8)(unsafe.Add(a, uint32(g+16))) = uint8(ar)
	m.StepsLeft = i
	return
z:
	m.StepsLeft = i - 1
	bz = Fn5780(m, 40)
	a = m.M
	i = m.StepsLeft
	aM = 1
	bA = m.G1
	if bA == aM {
		aN = l
		aO = q
		aP = z
		aQ = A
		aR = B
		aS = C
		aT = D
		aU = aM
		goto d
	}
	r = bz
	goto A
B:
	bO = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(r))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(j)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(g+16))) = base.I64_extend_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bS
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = bR
	goto C
}
func Fn7090(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, br, bs, bt, bu, bv, c, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, i, g, aF, C, aG, D, r, s, E, t, u, v int32
	var w, bJ, bK, bL, bM, bN, bO, bP, F, bQ, bR, aH, bS, G, h, bT int32
	var bU, aI, aJ, bV, aK, aL, aa, ab, aM, bW, ac, ad, H, l, I, J int32
	var j, bX, aN, bY, bZ, ae, b0, af, aO, b1, ag, x, aP, aQ, aR, aS int32
	var aT, n, o, p, q, d, aU, ah, ai, aj, ak, b2, b3, b4, b5, b6 int32
	var al, b7, aV, b8, y, aW, b9, aX, aY, aZ, am, a0, a1, an, a2, a3 int32
	var ca, a4, ao, cb, ap, a5, cc, cd, z, K, A, k, B, ce, cf, a6 int32
	var cg, L, ch, a7, a8, N, aq, ci, a9, ba, bb, O, P, Q, R, S int32
	var T, U, V, W, X, Y, cj, bc, ar, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, ck, cl, cm, cn, co, cp, cq, cr, bm, cs, ct, as, Z, cu int32
	var cv, cw, cx, cy, cz, cA, bn, cB, cC, bo, cD, bp, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, bq, cM, cN, cO, cP, cQ, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, cR, cS, cT, cU, cV, cW, e, cX, cY, cZ int32
	var c0, c1, c2 int64
	f = 0
	br = m.G1
	if br == 2 {
		goto f
	}
	i = l0
	g = l1
	aF = f
	C = f
	aG = f
	D = f
	r = f
	s = f
	E = f
	t = f
	u = f
	v = f
	w = f
g:
	bJ = m.G1
	if bJ == 2 {
		goto h
	}
	F = f
i:
	bQ = m.G1
	if bQ == 0 {
		goto j
	}
	G = aF
	h = aG
k:
	bT = m.G1
	if bT == 0 {
		goto l
	}
	H = G
	l = C
	I = D
	J = r
	j = E
m:
	bX = m.G1
	aN = 0
	if base.B2i32(bX == aN)|base.B2i32(F == aN) != 0 {
		goto n
	}
	ae = H
o:
	b0 = m.G1
	if b0 == 0 {
		goto p
	}
	aQ = g
	aR = ae
	aS = I
	aT = J
	n = t
	o = u
	p = v
	q = w
q:
	d = aQ
	aU = aR
	ah = l
	ai = aS
	aj = aT
	ak = s
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	z = aU
	K = ah
	A = ai
	k = aj
	B = ak
t:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(F == 1) != 0 {
		goto u
	}
	L = K
v:
	ch = m.G1
	if ch == 0 {
		goto w
	}
	O = d
	P = z
	Q = L
	R = A
	S = k
	T = B
	U = j
	V = n
	W = o
	X = p
	Y = q
a:
	cj = m.G1
	if cj == 0 {
		goto x
	}
	bc = O
	ar = P
	bd = Q
	be = R
	bf = S
	bg = T
	bh = U
	bi = V
	bj = W
	bk = X
	bl = Y
y:
	ck = m.G1
	if ck == 0 {
		goto z
	}
A:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(F == 2) != 0 {
		goto B
	}
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	m.StepsLeft = b
	return
f:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 52
	bv = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = bw
	g = bI
	aF = bx
	C = by
	aG = bz
	D = bA
	r = bB
	s = bC
	E = bD
	t = bE
	u = bF
	v = bG
	w = bH
	goto g
b:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aE
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aD
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 52
	m.StepsLeft = b
	return
h:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	F = bP
	goto i
j:
	bR = m.G0
	aH = bR - 16
	m.G0 = aH
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(i+12))))
	G = base.B2i32(bS == g)
	h = aH
	goto k
l:
	if G != 0 {
		O = g
		P = G
		Q = C
		R = D
		S = r
		T = s
		U = E
		V = t
		W = u
		X = v
		Y = w
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	aI = bU & 24
	if aI != 0 {
		O = g
		P = aI
		Q = C
		R = D
		S = r
		T = s
		U = E
		V = t
		W = u
		X = v
		Y = w
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, _consts[44]))
	if aK != 0 {
		ac = aK
		ad = r
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aL
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	aM = base.B2i32(ab == aa)
	if ab == aa {
		ac = aa
		ad = aM
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	ac = bW
	ad = aM
c:
	H = ac + 36
	l = aJ
	I = h + 12
	J = ad
	j = bV
	goto m
n:
	m.StepsLeft = b - 1
	bY = Fn9388(m, H, i, I)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		at = g
		au = H
		av = l
		aw = I
		ax = J
		ay = s
		az = j
		aA = t
		aB = u
		aC = v
		aD = w
		aE = 0
		goto b
	}
	ae = bY
	goto o
p:
	if ae == 0 {
		ag = J
		x = g
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = base.B2i32(af == 0)
	if af == 0 {
		ag = aO
		x = g
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = aO
	x = b1 | g
d:
	aP = i + 12
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(g)
	aQ = 0
	aR = x
	aS = aP
	aT = ag
	n = x | x<<5&768
	o = l + 86
	p = l + 88
	q = l + 80
	goto q
s:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if b3&128 == 0 {
		goto E
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+24)))
	al = b6
F:
	b7 = base.B2i32(uint32(al) <= uint32(d))
	if uint32(al) <= uint32(d) {
		O = d
		P = b7
		Q = ah
		R = ai
		S = aj
		T = ak
		U = j
		V = n
		W = o
		X = p
		Y = q
		goto a
	}
	aV = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	y = *(*int32)(unsafe.Add(a, uint32(b8+60)))
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	switch aW {
	case 0:
		ap = aV
		goto e
	case 1:
		goto G
	default:
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aX = y + (b9+aW<<3+15)&-8
	if d <= 53 {
		goto H
	}
	am = d - 54
	a0 = aX + int32(uint32(am)>>9)*80
	a1 = a0 + 48
	an = int32(uint32(am)>>6) & 7
	if an != 0 {
		goto I
	}
	a3 = 0
J:
	c2 = *(*int64)(unsafe.Add(a, uint32(a1+an<<3+16)))
	ca = *(*int32)(unsafe.Add(a, uint32(a1)))
	a4 = base.I32_wrap_i64(base.I64_popcnt(c2<<(uint(base.I64_extend_i32_u(am^-1))%64))) + (ca + a3)
K:
	ao = y + a4<<3
L:
	if ao == 0 {
		ap = aV
		goto e
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ao+4))))
	ap = cb
e:
	a5 = j + d<<2
	cc = *(*int32)(unsafe.Add(a, uint32(a5)))
	cd = *(*int32)(unsafe.Add(a, _consts[71]))
	z = a5
	K = cd
	A = ap
	k = cc
	B = h + 12
	goto t
E:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	al = b4 & 8191
	goto F
G:
	ao = y + 8
	goto L
H:
	aY = 9
	aZ = base.I32_div_s(d, aY)
	c0 = *(*int64)(unsafe.Add(a, uint32(aX+aZ<<3)))
	a4 = base.I32_wrap_i64(int64(uint64(c0)>>(uint(base.I64_extend_i32_u((d-aZ*aY)*7))%64))) & 127
	goto K
I:
	c1 = *(*int64)(unsafe.Add(a, uint32(a0+56)))
	a2 = 9
	a3 = base.I32_wrap_i64(int64(uint64(c1)>>(uint(base.I64_extend_i32_u(an*a2-a2))%64))) & 511
	goto J
u:
	m.StepsLeft = b - 1
	cf = Fn9388(m, K, k, B)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cg = m.G1
	if cg == a6 {
		at = d
		au = z
		av = K
		aw = A
		ax = k
		ay = B
		az = j
		aA = n
		aB = o
		aC = p
		aD = q
		aE = a6
		goto b
	}
	L = cf
	goto v
w:
	if L == 0 {
		bc = d
		ar = z
		bd = L
		be = A
		bf = k
		bg = B
		bh = j
		bi = n
		bj = o
		bk = p
		bl = q
		goto y
	}
	if A&n&65535 != 0 {
		goto M
	}
	a7 = 8
N:
	a8 = 12
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(N+a8)))
	ci = base.B2i32(aq != k)
	if aq != k {
		goto O
	}
	a9 = a8
P:
	ba = *(*int32)(unsafe.Add(a, uint32(a9+N)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(N+4)))
	d = bb + d
	aU = bb
	ah = N
	ai = ba
	aj = ci
	ak = aq
	goto r
M:
	a7 = 12
	goto N
O:
	a9 = a7
	goto P
x:
	m.G0 = h + 16
	m.StepsLeft = b
	return
z:
	cl = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	goto A
B:
	cn = m.G1
	if cn == 2 {
		goto Q
	}
	as = 25224146
	Z = h
R:
	cu = m.G1
	if cu == 2 {
		goto S
	}
	bn = 0
T:
	cB = m.G1
	if cB == 0 {
		goto U
	}
V:
	cD = m.G1
	bp = 0
	if base.B2i32(cD == bp)|base.B2i32(bn == bp) != 0 {
		goto W
	}
X:
	cF = m.G1
	if cF == 0 {
		goto Y
	}
Z:
	cP = m.G1
	if cP == 1 {
		at = bc
		au = ar
		av = bd
		aw = be
		ax = bf
		ay = bg
		az = bh
		aA = bi
		aB = bj
		aC = bk
		aD = bl
		aE = 2
		goto b
	}
	goto C
Q:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 8
	cr = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(bm)))
	ct = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	as = cs
	Z = ct
	goto R
aa:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = as
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = Z
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	goto Z
S:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	bn = cA
	goto T
U:
	cC = m.G0
	bo = cC - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = Z
	goto V
W:
	m.StepsLeft = b - 1
	Fn5069(m, as, Z)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto aa
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aO, aP, aQ, aR, aS, c, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var g, r, Q, R, x, S, y, z, A, a2, a3, a4, a5, a6, a7, a8 int32
	var B, a9, ba, T, U, bb, h, C, f, bc, bd, V, be, W, bf, X int32
	var Y, Z, aa, n, i, s, ab, ac, D, bg, bh, bi, bj, bk, j, k int32
	var t, bl, bm, u, o, bn, ad, bo, bp, v, bq, br, bs, ae, E, F int32
	var G, bt, bu, p, af, ag, ah, ai, bv, bw, aj, H, l, ak, al, am int32
	var an, bx, q, I, by, ao, ap, aq, J, ar, as, K, at, au, bz, av int32
	var L, bA, N, O, aw, ax, ay, az, aA, bB, bC, bD, bE, bF, bG, bH int32
	var aB, bI, bJ, P, w, bK, bL, bM, bN, bO, bP, bQ, aC, bR, bS, aD int32
	var bT, aE, bU, bV, bW, bX, bY, bZ, b0, b1, aF, b2, b3, b4, aG, b5 int32
	var b6, aH, aI, aJ, aK, aL, aM, aN, b7, b8, b9, ca, cb, cc, d, cd int32
	var ce, cf int32
	var cg, ch, ci int64
	e = 0
	aO = m.G1
	if aO == 2 {
		goto c
	}
	g = l0
	r = l1
	Q = e
	R = e
	x = e
	S = e
	y = e
	z = e
	A = e
d:
	a2 = m.G1
	if a2 == 2 {
		goto e
	}
	B = e
f:
	a9 = m.G1
	if a9 == 0 {
		goto g
	}
	h = Q
	C = R
	f = S
h:
	bc = m.G1
	if bc == 0 {
		goto i
	}
	Z = h
	aa = C
	n = y
	i = z
j:
	s = Z
	ab = aa
	ac = x
	D = A
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto l
	}
	j = s
	k = ab
	t = ac
m:
	bl = m.G1
	if bl == 0 {
		goto n
	}
	u = t
	o = D
o:
	bn = m.G1
	ad = 0
	if base.B2i32(bn == ad)|base.B2i32(B == ad) != 0 {
		goto p
	}
	v = u
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	ae = j
s:
	E = ae
	F = v
	G = o
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	ah = E
	ai = F
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	aj = ah
x:
	H = aj
	l = k
	ak = ai
	al = n
	am = i
	an = G
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	O = H
	aw = l
	ax = ak
	ay = al
	az = am
	aA = an
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
C:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(B == 1) != 0 {
		goto D
	}
E:
	b6 = m.G1
	if b6 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 36
	aS = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aT
	r = a1
	Q = aU
	R = aV
	x = aW
	S = aX
	y = aY
	z = aZ
	A = a0
	goto d
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aN
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aM
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 36
	m.StepsLeft = b
	return 0
e:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	B = a8
	goto f
g:
	ba = m.G0
	T = ba - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(U+84))))
	h = U
	C = base.B2i32(bb < 0)
	f = T
	goto h
i:
	if C == 0 {
		goto G
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(h+86))))
	if bd&128 == 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(h+80)))
	W = be + 24
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	X = W
	Y = bf
I:
	Z = 0
	aa = X
	n = g + 4
	i = Y
	goto j
G:
	H = h
	l = r
	ak = x
	al = y
	am = z
	an = A
	goto y
H:
	V = *(*int32)(unsafe.Add(a, uint32(h+88)))
	X = V
	Y = V & 8191
	goto I
l:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+s<<2)))
	j = bk
	k = s
	t = base.B2i32(bh&32 == 0)
	goto m
n:
	if t != 0 {
		E = j
		F = t
		G = D
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, _consts[71]))
	u = bm
	o = f + 12
	goto o
p:
	m.StepsLeft = b - 1
	bo = Fn9388(m, u, j, o)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		aH = j
		aI = k
		aJ = u
		aK = n
		aL = i
		aM = o
		aN = 0
		goto a
	}
	v = bo
	goto q
r:
	if v == 0 {
		O = j
		aw = k
		ax = v
		ay = n
		az = i
		aA = o
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ae = bs
	goto s
u:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[72]))))
	p = k + bu
	if uint32(p) <= uint32(r) {
		goto J
	}
	ag = F
K:
	ah = p
	ai = ag
	goto v
J:
	af = base.B2i32(uint32(p) < uint32(i))
	if uint32(p) < uint32(i) {
		s = p
		ab = k
		ac = af
		D = G
		goto k
	}
	ag = af
	goto K
w:
	bw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aj = bw
	goto x
z:
	q = *(*int32)(unsafe.Add(a, uint32(H+60)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	switch I {
	case 0:
		N = I
		goto b
	case 1:
		goto L
	default:
	}
	by = *(*int32)(unsafe.Add(a, uint32(q+4)))
	ao = (by+I<<3+15)&-8 + q
	if l <= 53 {
		goto M
	}
	J = l - 54
	ar = ao + int32(uint32(J)>>9)*80
	as = ar + 48
	K = int32(uint32(J)>>6) & 7
	if K != 0 {
		goto N
	}
	au = 0
O:
	ci = *(*int64)(unsafe.Add(a, uint32(as+K<<3+16)))
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	av = base.I32_wrap_i64(base.I64_popcnt(ci<<(uint(base.I64_extend_i32_u(J^-1))%64))) + (bz + au)
P:
	L = av<<3 + q
Q:
	if L == 0 {
		goto R
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bA
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return N
L:
	L = q + 8
	goto Q
M:
	ap = 9
	aq = base.I32_div_s(l, ap)
	cg = *(*int64)(unsafe.Add(a, uint32(aq<<3+ao)))
	av = base.I32_wrap_i64(int64(uint64(cg)>>(uint(base.I64_extend_i32_u((l-aq*ap)*7))%64))) & 127
	goto P
N:
	ch = *(*int64)(unsafe.Add(a, uint32(ar+56)))
	at = 9
	au = base.I32_wrap_i64(int64(uint64(ch)>>(uint(base.I64_extend_i32_u(K*at-at))%64))) & 511
	goto O
R:
	N = 0
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	goto C
D:
	bD = m.G1
	if bD == 2 {
		goto S
	}
	P = 25224189
	w = f
T:
	bK = m.G1
	if bK == 2 {
		goto U
	}
	aC = 0
V:
	bR = m.G1
	if bR == 0 {
		goto W
	}
X:
	bT = m.G1
	aE = 0
	if base.B2i32(bT == aE)|base.B2i32(aC == aE) != 0 {
		goto Y
	}
Z:
	bV = m.G1
	if bV == 0 {
		goto aa
	}
ab:
	aG = 1
	b5 = m.G1
	if b5 == aG {
		aH = O
		aI = aw
		aJ = ax
		aK = ay
		aL = az
		aM = aA
		aN = aG
		goto a
	}
	goto E
S:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(aB)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	P = bI
	w = bJ
	goto T
ac:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = P
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = w
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 8
	goto ab
U:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aC = bQ
	goto V
W:
	bS = m.G0
	aD = bS - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = w
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5069(m, P, w)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto ac
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7476(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bN, eV, eW, eX, eY, eZ, aC, e0, e1, e2, e3, q, e, cM, bO, e4 int32
	var e5, e6, e7, e8, e9, fa, d, fb, L, fc, c, fd, cN, fe, cO, ff int32
	var fg, cP, fh, aD, fi, cQ, fj, N, cR, fk, bP, fl, fm, fn, fo, fp int32
	var bQ, fq, fr, fs, O, cS, cT, ft, fu, fv, fw, fx, fy, fz, cU, fA int32
	var cV, fB, aE, aF, fC, cW, bR, fD, fE, r, fF, bS, cX, fG, cY, cZ int32
	var fH, fI, fJ, fK, fL, fM, bT, fN, fO, fP, c0, c1, fQ, aG, fR, bU int32
	var fS, fT, fU, fV, fW, aH, fX, fY, fZ, f0, bV, aI, c2, P, f1, f2 int32
	var f3, f4, f5, f6, f7, B, f8, c3, f9, aJ, c4, s, f, c5, ga, aK int32
	var gb, c6, c7, c8, aL, gc, c9, da, gd, ge, aM, gf, gg, db, gh, bW int32
	var gi, C, Q, gj, gk, gl, R, gm, dc, dd, aN, S, de, gn, bX, df int32
	var dg, aO, aP, aQ, gp, gq, gr, aR, gs, gt, gu, dh, gv, T, U, V int32
	var W, X, gw, gx, gy, gz, gA, gB, aS, gC, gD, gE, bY, gF, bZ, gG int32
	var aT, gH, b0, t, aU, b1, gI, di, p, u, gJ, dj, b2, gK, b3, gL int32
	var gM, gN, gO, gP, b4, gQ, gR, gS, Y, dk, dl, gT, gU, gV, gW, gX int32
	var gY, gZ, dm, g0, dn, g1, aV, aW, g2, do, b5, g3, g4, v, g5, b6 int32
	var dp, g6, dq, dr, g7, g8, g9, ha, hb, hc, b7, hd, he, hf, ds, hg int32
	var b8, hh, b9, hi, ca, hj, hk, hl, hm, hn, cb, ho, hp, hq, Z, dt int32
	var du, hr, hs, ht, hu, hv, hw, hx, dv, hy, dw, hz, aX, aY, hA, dx int32
	var cc, hB, hC, w, hD, cd, dy, hE, dz, dA, hF, hG, hH, hI, hJ, hK int32
	var ce, hL, hM, hN, dB, hO, cf, hP, dC, dD, aZ, cg, dE, hQ, a0, hR int32
	var ch, hS, hT, hU, hV, hW, a1, hX, hY, hZ, h0, ci, a2, dF, aa, h1 int32
	var h2, h3, h4, h5, h6, h7, D, h8, dG, h9, a3, dH, x, g, dI, ia int32
	var a4, ib, dJ, dK, dL, a5, ic, dM, dN, id, ie, a6, ig, ih, dO, ii int32
	var cj, ij, E, ab, ik, il, im, ac, in, dP, dQ, a7, a8, dR, io, dS int32
	var ck, dT, dU, a9, ba, bb, ip, iq, ir, bc, is, it, iu, dV, iv, ad int32
	var ae, af, ag, ah, iw, ix, iy, iz, iA, iB, bd, iC, iD, iE, cl, iF int32
	var cm, iG, ai, cn, be, iH, dW, iI, iJ, iK, iL, iM, dX, iN, iO, bf int32
	var dY, iP, iQ, iR, iS, iT, iU, iV, dZ, iW, iX, bg, iY, d0, co, iZ int32
	var i0, F, i1, d1, i2, d2, i3, i4, i5, i6, i7, i8, d3, i9, ja, jb int32
	var d4, jc, bh, jd, cp, je, jf, jg, jh, ji, bi, jj, jk, jl, jm, cq int32
	var bj, d5, aj, jn, jo, jp, jq, jr, js, jt, G, ju, d6, jv, bk, d7 int32
	var y, h, d8, jw, bl, jx, d9, ea, eb, bm, jy, ec, ed, jz, jA, bn int32
	var jB, jC, ee, jD, cr, jE, H, ak, jF, jG, jH, al, jI, ef, eg, bo int32
	var bp, eh, jJ, ei, cs, ej, ek, bq, br, bs, jK, jL, jM, bt, jN, jO int32
	var jP, el, jQ, am, an, ao, ap, aq, jR, jS, jT, jU, jV, jW, bu, jX int32
	var jY, jZ, ct, j0, cu, j1, em, cv, cw, j2, cx, en, eo, ep, bv, cy int32
	var j3, cz, j4, j5, j6, j7, j8, cA, j9, ka, kb, ar, eq, er, kc, kd int32
	var ke, kf, kg, kh, ki, es, kj, et, kk, bw, bx, kl, eu, cB, km, kn int32
	var z, ko, cC, ev, kp, ew, ex, kq, kr, ks, kt, ku, kv, cD, kw, kx int32
	var ky, ey, kz, cE, kA, by, ez, eA, kB, eB, I, cF, eC, eD, kC, bz int32
	var kD, cG, kE, cH, kF, kG, kH, kI, kJ, bA, kK, kL, kM, kN, cI, bB int32
	var eE, as, kO, kP, kQ, kR, kS, kT, kU, J, kV, eF, kW, bC, eG, A int32
	var i, eH, kX, bD, kY, eI, eJ, eK, bE, kZ, eL, eM, k0, k1, bF, k2 int32
	var k3, eN, k4, cJ, k5, K, at, k6, k7, k8, au, k9, eO, eP, bG, av int32
	var eQ, la, cK, eR, eS, bH, bI, bJ, lb, lc, ld, bK, le, lf, lg, eT int32
	var lh, aw, ax, ay, az, aA, li, lj, lk, ll, lm, ln, bL, lo, lp, lq int32
	var cL, lr, eU, aB, ls, j, k, l, n, o, lt, lu, lv, lw, lx, ly int32
	var bM, lz, lA, lB int32
	bN = 0
	eV = m.G1
	if eV == 2 {
		goto t
	}
	q = l0
	e = l1
	cM = bN
	bO = bN
u:
	e4 = m.G1
	if e4 == 2 {
		goto v
	}
	d = bN
w:
	fb = m.G1
	if fb != 0 {
		goto x
	}
	L = base.B2i32(q&1 == 0)
y:
	fc = m.G1
	if fc == 0 {
		goto z
	}
	c = bO
A:
	fd = m.G1
	if c != 0 {
		goto B
	}
	cN = 1
C:
	if cN != 0 {
		goto D
	}
	aD = q
E:
	fi = m.G1
	cQ = 1
	fj = m.G1
	if fj != 0 {
		goto F
	}
	N = e & cQ
G:
	if N != 0 {
		goto H
	}
	cR = cQ
I:
	if cR != 0 {
		goto J
	}
	aT = aD
K:
	gH = m.G1
	if gH == 0 {
		goto L
	}
	t = aT
	aU = e
	b1 = N
M:
	gI = m.G1
	if gI == 0 {
		goto N
	}
	p = aU
	u = b1
O:
	gJ = m.G1
	if gJ == 0 {
		goto P
	}
	b2 = t
Q:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(d == 3) != 0 {
		goto R
	}
	b8 = b2
S:
	hh = m.G1
	if hh == 0 {
		aZ = b8
		cg = u
		goto T
	}
	b9 = b8
U:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	cf = b9
W:
	hP = m.G1
	if hP == 0 {
		goto X
	}
	dD = u
Y:
	aZ = cf
	cg = dD
T:
	dE = 1
	hQ = m.G1
	if hQ != 0 {
		goto Z
	}
	a0 = p<<(uint(dE)%32) | dE
aa:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(d == 5) != 0 {
		goto ab
	}
	cm = aZ
ac:
	iG = m.G1
	if iG == 0 {
		goto ad
	}
	ai = cm
	cn = a0
	be = cg
ae:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(d == 6) != 0 {
		goto af
	}
	bh = cn
ag:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
	cu = ai
ai:
	j1 = m.G1
	if j1 == 0 {
		goto aj
	}
	em = cu
	cv = bh
	cw = be
ak:
	j2 = m.G1
	if j2 == 0 {
		goto al
	}
	bv = em
	cy = cv
am:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	cE = bv
ao:
	kA = m.G1
	if kA == 0 {
		goto ap
	}
	by = cE
	ez = cy
	eA = cw
aq:
	kB = m.G1
	if kB == 0 {
		goto ar
	}
	I = by
	cF = ez
	eC = eA
	eD = c
as:
	kC = m.G1
	if kC == 0 {
		goto at
	}
	cG = eC
au:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(d == 9) != 0 {
		goto av
	}
	eU = cG
aw:
	aB = eU
f:
	ls = m.G1
	if ls == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 16
	eZ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	q = e0
	e = e3
	cM = e1
	bO = e2
	goto u
a:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = o
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 4
	ly = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = j
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = n
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 16
	m.StepsLeft = b
	return 0
v:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	d = fa
	goto w
x:
	L = cM
	goto y
z:
	if L != 0 {
		I = q
		cF = e
		eC = L
		eD = bO
		goto as
	}
	c = q >> 1
	goto A
B:
	cN = fd
	goto C
D:
	fe = m.G1
	cO = 0
	if base.B2i32(fe == cO)|base.B2i32(d == cO) != 0 {
		goto ay
	}
	cP = q
az:
	fh = m.G1
	if fh == 0 {
		goto aA
	}
	aD = cP
	goto E
ay:
	m.StepsLeft = b - 1
	ff = Fn7632(m, e)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		j = q
		k = e
		l = L
		n = c
		o = 0
		goto a
	}
	cP = ff
	goto az
aA:
	m.StepsLeft = b
	return 1
F:
	N = L
	goto G
H:
	cR = fi
	goto I
J:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 1) != 0 {
		goto aB
	}
	aG = aD
aC:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(d == 2) != 0 {
		goto aD
	}
	bZ = aG
aE:
	gG = m.G1
	if gG == 0 {
		goto aF
	}
	aT = bZ
	goto K
aB:
	bP = 0
	fl = m.G1
	if fl == 2 {
		goto aG
	}
	O = c
	cS = bP
	cT = bP
aH:
	ft = m.G1
	if ft == 2 {
		goto aI
	}
	cU = bP
aJ:
	fA = m.G1
	if fA == 0 {
		goto aK
	}
	aE = cS
	aF = cT
aL:
	fC = m.G1
	cW = 0
	if base.B2i32(fC == cW)|base.B2i32(cU == cW) != 0 {
		goto aM
	}
	r = aE
aN:
	fF = m.G1
	if fF == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c1 = 1
	fQ = m.G1
	if fQ == c1 {
		j = aD
		k = e
		l = N
		n = c
		o = c1
		goto a
	}
	aG = c0
	goto aC
aG:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 12
	fp = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	fr = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	O = fq
	cS = fr
	cT = fs
	goto aH
aP:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = O
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = aF
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	c0 = 0
	goto o
aI:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	cU = fz
	goto aJ
aK:
	cV = O >> 31
	fB = *(*int32)(unsafe.Add(a, _consts[73]))
	aE = fB
	aF = cV ^ O - cV
	goto aL
aM:
	bR = 1
	m.StepsLeft = b - 1
	fD = Fn4179(m, aE, bR, bR)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == bR {
		goto aP
	}
	r = fD
	goto aN
aO:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if bS&16384 != 0 {
		goto aQ
	}
	fG = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = aF
	cY = bS
	cZ = 1
aR:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = cZ
	if O < 0 {
		goto aS
	}
aT:
	c0 = r
	goto o
aQ:
	cX = bS&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = cX
	cY = cX
	cZ = aF
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(r))) = cY & -8193
	goto aT
aD:
	bU = 0
	fS = m.G1
	if fS == 2 {
		goto aU
	}
	bV = aG
	aI = e
	c2 = bU
	P = bU
aV:
	f1 = m.G1
	if f1 == 2 {
		goto aW
	}
	B = bU
aX:
	f8 = m.G1
	c3 = 1
	f9 = m.G1
	if f9 != 0 {
		goto aY
	}
	aJ = aI & c3
aZ:
	if aJ != 0 {
		goto a0
	}
	c4 = c3
a1:
	if c4 != 0 {
		goto a2
	}
	aN = bV
	S = aI
	de = aJ
a3:
	gn = m.G1
	if gn == 0 {
		goto a4
	}
	aO = S
	aP = de
	aQ = P
a5:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(B == 3) != 0 {
		goto a6
	}
	aR = aN
a7:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(B == 4) != 0 {
		goto a8
	}
	dh = aR
a9:
	gv = m.G1
	if gv == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gF = m.G1
	if gF == 1 {
		j = aG
		k = e
		l = N
		n = c
		o = 2
		goto a
	}
	bZ = bY
	goto aE
aU:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 16
	fW = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(aH)))
	fY = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bV = fX
	aI = f0
	c2 = fY
	P = fZ
	goto aV
b:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = X
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = T
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = W
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 16
	bY = 0
	goto g
aW:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	B = f7
	goto aX
aY:
	aJ = c2
	goto aZ
a0:
	c4 = f8
	goto a1
a2:
	s = bV
	f = aI
	c5 = aJ
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = m.G1
	if ga != 0 {
		goto bc
	}
	aK = base.B2i32(f == 0)
bd:
	gb = m.G1
	if gb == 0 {
		goto be
	}
	aL = aK
bf:
	gc = m.G1
	c9 = 0
	if base.B2i32(gc == c9)|base.B2i32(B == c9) != 0 {
		goto bg
	}
	aM = s
bh:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(B == 1) != 0 {
		goto bi
	}
	bW = aM
bj:
	gi = m.G1
	if gi == 0 {
		goto bk
	}
	C = bW
	Q = aL
h:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(B == 2) != 0 {
		goto bl
	}
	R = f
bm:
	gm = m.G1
	if gm == 0 {
		goto bn
	}
	dd = Q
bo:
	aN = C
	S = R
	de = dd
	goto a3
bc:
	aK = c5
	goto bd
be:
	if aK != 0 {
		C = s
		Q = aK
		goto h
	}
	c6 = f & 2
	if c6 != 0 {
		C = s
		Q = c6
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	c8 = base.B2i32(c7&31 != 10)
	if c7&31 != 10 {
		C = s
		Q = c8
		goto h
	}
	aL = c8
	goto bf
bg:
	da = 0
	m.StepsLeft = b - 1
	gd = Fn4280(m, s, da, f)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		T = s
		U = f
		V = aL
		W = P
		X = da
		goto b
	}
	aM = gd
	goto bh
bi:
	m.StepsLeft = b - 1
	gg = Fn4198(m, aM)
	a = m.M
	b = m.StepsLeft
	db = 1
	gh = m.G1
	if gh == db {
		T = aM
		U = f
		V = aL
		W = P
		X = db
		goto b
	}
	bW = gg
	goto bj
bk:
	bY = bW
	goto g
bl:
	m.StepsLeft = b - 1
	gk = Fn7632(m, f)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		T = C
		U = f
		V = Q
		W = P
		X = 2
		goto b
	}
	R = gk
	goto bm
bn:
	dc = base.B2i32(R&1 == 0)
	if R&1 == 0 {
		s = C
		f = R
		c5 = dc
		goto bb
	}
	dd = dc
	goto bo
a4:
	bX = 31
	df = S >> (uint(bX) % 32)
	dg = S>>1 ^ df - df
	aO = dg & bX
	aP = int32(uint32(S) >> (uint(bX) % 32))
	aQ = int32(uint32(dg) >> 5)
	goto a5
a6:
	m.StepsLeft = b - 1
	gq = Fn4273(m, aN, aP, aQ, aO)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		T = aN
		U = aO
		V = aP
		W = aQ
		X = 3
		goto b
	}
	aR = gq
	goto a7
a8:
	m.StepsLeft = b - 1
	gt = Fn4198(m, aR)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		T = aR
		U = aO
		V = aP
		W = aQ
		X = 4
		goto b
	}
	dh = gt
	goto a9
ba:
	bY = dh
	goto g
aF:
	m.StepsLeft = b
	return bZ
L:
	b0 = e >> 1
	if b0 == 0 {
		aB = aT
		goto f
	}
	t = b0
	aU = base.B2i32(0 <= b0)
	b1 = aT
	goto M
N:
	if aU != 0 {
		by = t
		ez = aU
		eA = b1
		goto aq
	}
	di = 0 - t
	p = di
	u = base.B2i32(31 < uint32(di))
	goto O
P:
	if u != 0 {
		b9 = t
		goto U
	}
	dj = base.B2i32(int32(uint32(c)>>(uint(t+31)%32)) == 0)
	if int32(uint32(c)>>(uint(t+31)%32)) == 0 {
		em = dj
		cv = p
		cw = u
		goto ak
	}
	b2 = dj
	goto Q
R:
	b3 = 0
	gL = m.G1
	if gL == 2 {
		goto bp
	}
	Y = c
	dk = b3
	dl = b3
bq:
	gT = m.G1
	if gT == 2 {
		goto br
	}
	dm = b3
bs:
	g0 = m.G1
	if g0 == 0 {
		goto bt
	}
	aV = dk
	aW = dl
bu:
	g2 = m.G1
	do = 0
	if base.B2i32(g2 == do)|base.B2i32(dm == do) != 0 {
		goto bv
	}
	v = aV
bw:
	g5 = m.G1
	if g5 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hg = m.G1
	if hg == 1 {
		j = b2
		k = p
		l = u
		n = c
		o = 3
		goto a
	}
	b8 = ds
	goto S
bp:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 12
	gP = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(b4)))
	gR = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	Y = gQ
	dk = gR
	dl = gS
	goto bq
by:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = 0
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = Y
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = aW
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 12
	ds = 0
	goto p
br:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	dm = gZ
	goto bs
bt:
	dn = Y >> 31
	g1 = *(*int32)(unsafe.Add(a, _consts[73]))
	aV = g1
	aW = dn ^ Y - dn
	goto bu
bv:
	b5 = 1
	m.StepsLeft = b - 1
	g3 = Fn4179(m, aV, b5, b5)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == b5 {
		goto by
	}
	v = g3
	goto bw
bx:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b6&16384 != 0 {
		goto bz
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = aW
	dq = b6
	dr = 1
bA:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = dr
	if Y < 0 {
		goto bB
	}
bC:
	ds = v
	goto p
bz:
	dp = b6&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(v))) = dp
	dq = dp
	dr = aW
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(v))) = dq & -8193
	goto bC
V:
	ca = 0
	hj = m.G1
	if hj == 2 {
		goto bD
	}
	Z = c
	dt = ca
	du = ca
bE:
	hr = m.G1
	if hr == 2 {
		goto bF
	}
	dv = ca
bG:
	hy = m.G1
	if hy == 0 {
		goto bH
	}
	aX = dt
	aY = du
bI:
	hA = m.G1
	dx = 0
	if base.B2i32(hA == dx)|base.B2i32(dv == dx) != 0 {
		goto bJ
	}
	w = aX
bK:
	hD = m.G1
	if hD == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hO = m.G1
	if hO == 1 {
		j = b9
		k = p
		l = u
		n = c
		o = 4
		goto a
	}
	cf = dB
	goto W
bD:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 12
	hn = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(cb)))
	hp = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	Z = ho
	dt = hp
	du = hq
	goto bE
bM:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = 0
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = Z
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = aY
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 12
	dB = 0
	goto q
bF:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	dv = hx
	goto bG
bH:
	dw = Z >> 31
	hz = *(*int32)(unsafe.Add(a, _consts[73]))
	aX = hz
	aY = dw ^ Z - dw
	goto bI
bJ:
	cc = 1
	m.StepsLeft = b - 1
	hB = Fn4179(m, aX, cc, cc)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == cc {
		goto bM
	}
	w = hB
	goto bK
bL:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if cd&16384 != 0 {
		goto bN
	}
	hE = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = aY
	dz = cd
	dA = 1
bO:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = dA
	if Z < 0 {
		goto bP
	}
bQ:
	dB = w
	goto q
bN:
	dy = cd&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(w))) = dy
	dz = dy
	dA = aY
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(w))) = dz & -8193
	goto bQ
X:
	dC = base.B2i32(1073741823 < uint32(p))
	if 1073741823 < uint32(p) {
		ai = cf
		cn = p
		be = dC
		goto ae
	}
	dD = dC
	goto Y
Z:
	a0 = p
	goto aa
ab:
	ch = 0
	hS = m.G1
	if hS == 2 {
		goto bR
	}
	ci = aZ
	a2 = a0
	dF = ch
	aa = ch
bS:
	h1 = m.G1
	if h1 == 2 {
		goto bT
	}
	D = ch
bU:
	h8 = m.G1
	dG = 1
	h9 = m.G1
	if h9 != 0 {
		goto bV
	}
	a3 = a2 & dG
bW:
	if a3 != 0 {
		goto bX
	}
	dH = dG
bY:
	if dH != 0 {
		goto bZ
	}
	a7 = ci
	a8 = a2
	dR = a3
b0:
	io = m.G1
	if io == 0 {
		goto b1
	}
	a9 = a8
	ba = dR
	bb = aa
b2:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(D == 3) != 0 {
		goto b3
	}
	bc = a7
b4:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(D == 4) != 0 {
		goto b5
	}
	dV = bc
b6:
	iv = m.G1
	if iv == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iF = m.G1
	if iF == 1 {
		j = aZ
		k = a0
		l = cg
		n = c
		o = 5
		goto a
	}
	cm = cl
	goto ac
bR:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 16
	hW = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(a1)))
	hY = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ci = hX
	a2 = h0
	dF = hY
	aa = hZ
	goto bS
c:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = ah
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ad
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = ag
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 16
	cl = 0
	goto i
bT:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	D = h7
	goto bU
bV:
	a3 = dF
	goto bW
bX:
	dH = h8
	goto bY
bZ:
	x = ci
	g = a2
	dI = a3
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = m.G1
	if ia != 0 {
		goto b9
	}
	a4 = base.B2i32(g == 0)
ca:
	ib = m.G1
	if ib == 0 {
		goto cb
	}
	a5 = a4
cc:
	ic = m.G1
	dM = 0
	if base.B2i32(ic == dM)|base.B2i32(D == dM) != 0 {
		goto cd
	}
	a6 = x
ce:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(D == 1) != 0 {
		goto cf
	}
	cj = a6
cg:
	ij = m.G1
	if ij == 0 {
		goto ch
	}
	E = cj
	ab = a5
j:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(D == 2) != 0 {
		goto ci
	}
	ac = g
cj:
	in = m.G1
	if in == 0 {
		goto ck
	}
	dQ = ab
cl:
	a7 = E
	a8 = ac
	dR = dQ
	goto b0
b9:
	a4 = dI
	goto ca
cb:
	if a4 != 0 {
		E = x
		ab = a4
		goto j
	}
	dJ = g & 2
	if dJ != 0 {
		E = x
		ab = dJ
		goto j
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	dL = base.B2i32(dK&31 != 10)
	if dK&31 != 10 {
		E = x
		ab = dL
		goto j
	}
	a5 = dL
	goto cc
cd:
	dN = 1
	m.StepsLeft = b - 1
	id = Fn4280(m, x, dN, g)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == dN {
		ad = x
		ae = g
		af = a5
		ag = aa
		ah = 0
		goto c
	}
	a6 = id
	goto ce
cf:
	m.StepsLeft = b - 1
	ih = Fn4198(m, a6)
	a = m.M
	b = m.StepsLeft
	dO = 1
	ii = m.G1
	if ii == dO {
		ad = a6
		ae = g
		af = a5
		ag = aa
		ah = dO
		goto c
	}
	cj = ih
	goto cg
ch:
	cl = cj
	goto i
ci:
	m.StepsLeft = b - 1
	il = Fn7632(m, g)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		ad = E
		ae = g
		af = ab
		ag = aa
		ah = 2
		goto c
	}
	ac = il
	goto cj
ck:
	dP = base.B2i32(ac&1 == 0)
	if ac&1 == 0 {
		x = E
		g = ac
		dI = dP
		goto b8
	}
	dQ = dP
	goto cl
b1:
	dS = a8 >> 1
	ck = 31
	dT = a8 >> (uint(ck) % 32)
	dU = dS ^ dT - dT
	a9 = dU & ck
	ba = int32(uint32(dU) >> 5)
	bb = int32(uint32(dS^-1) >> (uint(ck) % 32))
	goto b2
b3:
	m.StepsLeft = b - 1
	iq = Fn4273(m, a7, bb, ba, a9)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		ad = a7
		ae = a9
		af = ba
		ag = bb
		ah = 3
		goto c
	}
	bc = iq
	goto b4
b5:
	m.StepsLeft = b - 1
	it = Fn4198(m, bc)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		ad = bc
		ae = a9
		af = ba
		ag = bb
		ah = 4
		goto c
	}
	dV = it
	goto b6
b7:
	cl = dV
	goto i
ad:
	m.StepsLeft = b
	return cm
af:
	dW = 0
	iI = m.G1
	if iI == 2 {
		goto cm
	}
	bf = 1073741824
	dY = dW
cn:
	iP = m.G1
	if iP == 2 {
		goto co
	}
	dZ = dW
cp:
	iW = m.G1
	if iW == 0 {
		goto cq
	}
	bg = dY
cr:
	iY = m.G1
	d0 = 0
	if base.B2i32(iY == d0)|base.B2i32(dZ == d0) != 0 {
		goto cs
	}
	F = bg
ct:
	i1 = m.G1
	if i1 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jc = m.G1
	if jc == 1 {
		j = ai
		k = cn
		l = be
		n = c
		o = 6
		goto a
	}
	bh = d4
	goto ag
cm:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 8
	iM = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(dX)))
	iO = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	bf = iN
	dY = iO
	goto cn
cv:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bf
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = bg
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 8
	d4 = 0
	goto r
co:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	dZ = iV
	goto cp
cq:
	iX = *(*int32)(unsafe.Add(a, _consts[73]))
	bg = iX
	goto cr
cs:
	co = 1
	m.StepsLeft = b - 1
	iZ = Fn4179(m, bg, co, co)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == co {
		goto cv
	}
	F = iZ
	goto ct
cu:
	d1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if d1&16384 != 0 {
		goto cw
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = bf
	d2 = 1
cx:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = d2
	d4 = F
	goto r
cw:
	*(*int32)(unsafe.Add(a, uint32(F))) = d1&-16744449 | 32768
	d2 = bf
	goto cx
ah:
	cp = 0
	je = m.G1
	if je == 2 {
		goto cy
	}
	cq = ai
	bj = bh
	d5 = cp
	aj = cp
cz:
	jn = m.G1
	if jn == 2 {
		goto cA
	}
	G = cp
cB:
	ju = m.G1
	d6 = 1
	jv = m.G1
	if jv != 0 {
		goto cC
	}
	bk = bj & d6
cD:
	if bk != 0 {
		goto cE
	}
	d7 = d6
cF:
	if d7 != 0 {
		goto cG
	}
	bo = cq
	bp = bj
	eh = bk
cH:
	jJ = m.G1
	if jJ == 0 {
		goto cI
	}
	bq = bp
	br = eh
	bs = aj
cJ:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(G == 3) != 0 {
		goto cK
	}
	bt = bo
cL:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(G == 4) != 0 {
		goto cM
	}
	el = bt
cN:
	jQ = m.G1
	if jQ == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j0 = m.G1
	if j0 == 1 {
		j = ai
		k = bh
		l = be
		n = c
		o = 7
		goto a
	}
	cu = ct
	goto ai
cy:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 16
	ji = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(ji)))
	jj = *(*int32)(unsafe.Add(a, uint32(bi)))
	jk = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	cq = jj
	bj = jm
	d5 = jk
	aj = jl
	goto cz
d:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = aq
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = am
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = ap
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 16
	ct = 0
	goto k
cA:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	G = jt
	goto cB
cC:
	bk = d5
	goto cD
cE:
	d7 = ju
	goto cF
cG:
	y = cq
	h = bj
	d8 = bk
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = m.G1
	if jw != 0 {
		goto cQ
	}
	bl = base.B2i32(h == 0)
cR:
	jx = m.G1
	if jx == 0 {
		goto cS
	}
	bm = bl
cT:
	jy = m.G1
	ec = 0
	if base.B2i32(jy == ec)|base.B2i32(G == ec) != 0 {
		goto cU
	}
	bn = y
cV:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(G == 1) != 0 {
		goto cW
	}
	cr = bn
cX:
	jE = m.G1
	if jE == 0 {
		goto cY
	}
	H = cr
	ak = bm
l:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(G == 2) != 0 {
		goto cZ
	}
	al = h
c0:
	jI = m.G1
	if jI == 0 {
		goto c1
	}
	eg = ak
c2:
	bo = H
	bp = al
	eh = eg
	goto cH
cQ:
	bl = d8
	goto cR
cS:
	if bl != 0 {
		H = y
		ak = bl
		goto l
	}
	d9 = h & 2
	if d9 != 0 {
		H = y
		ak = d9
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(h)))
	eb = base.B2i32(ea&31 != 10)
	if ea&31 != 10 {
		H = y
		ak = eb
		goto l
	}
	bm = eb
	goto cT
cU:
	ed = 1
	m.StepsLeft = b - 1
	jz = Fn4280(m, y, ed, h)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == ed {
		am = y
		an = h
		ao = bm
		ap = aj
		aq = 0
		goto d
	}
	bn = jz
	goto cV
cW:
	m.StepsLeft = b - 1
	jC = Fn4198(m, bn)
	a = m.M
	b = m.StepsLeft
	ee = 1
	jD = m.G1
	if jD == ee {
		am = bn
		an = h
		ao = bm
		ap = aj
		aq = ee
		goto d
	}
	cr = jC
	goto cX
cY:
	ct = cr
	goto k
cZ:
	m.StepsLeft = b - 1
	jG = Fn7632(m, h)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		am = H
		an = h
		ao = ak
		ap = aj
		aq = 2
		goto d
	}
	al = jG
	goto c0
c1:
	ef = base.B2i32(al&1 == 0)
	if al&1 == 0 {
		y = H
		h = al
		d8 = ef
		goto cP
	}
	eg = ef
	goto c2
cI:
	ei = bp >> 1
	cs = 31
	ej = bp >> (uint(cs) % 32)
	ek = ei ^ ej - ej
	bq = ek & cs
	br = int32(uint32(ek) >> 5)
	bs = int32(uint32(ei^-1) >> (uint(cs) % 32))
	goto cJ
cK:
	m.StepsLeft = b - 1
	jL = Fn4273(m, bo, bs, br, bq)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		am = bo
		an = bq
		ao = br
		ap = bs
		aq = 3
		goto d
	}
	bt = jL
	goto cL
cM:
	m.StepsLeft = b - 1
	jO = Fn4198(m, bt)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		am = bt
		an = bq
		ao = br
		ap = bs
		aq = 4
		goto d
	}
	el = jO
	goto cN
cO:
	ct = el
	goto k
aj:
	m.StepsLeft = b
	return cu
al:
	cx = c << (uint(cv) % 32)
	en = 0
	eo = base.B2i32(int32(int64(cx)+int64(int32(1073741824))) < en)
	if eo != en {
		bv = cx
		cy = eo
		goto am
	}
	ep = 1
	m.StepsLeft = b
	return cx<<(uint(ep)%32) | ep
an:
	cz = 0
	j4 = m.G1
	if j4 == 2 {
		goto c3
	}
	ar = bv
	eq = cz
	er = cz
c4:
	kc = m.G1
	if kc == 2 {
		goto c5
	}
	es = cz
c6:
	kj = m.G1
	if kj == 0 {
		goto c7
	}
	bw = eq
	bx = er
c8:
	kl = m.G1
	eu = 0
	if base.B2i32(kl == eu)|base.B2i32(es == eu) != 0 {
		goto c9
	}
	z = bw
da:
	ko = m.G1
	if ko == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kz = m.G1
	if kz == 1 {
		j = bv
		k = cy
		l = cw
		n = c
		o = 8
		goto a
	}
	cE = ey
	goto ao
c3:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 12
	j8 = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(cA)))
	ka = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	ar = j9
	eq = ka
	er = kb
	goto c4
dc:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = 0
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = ar
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = bx
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 12
	ey = 0
	goto s
c5:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 4
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	es = ki
	goto c6
c7:
	et = ar >> 31
	kk = *(*int32)(unsafe.Add(a, _consts[73]))
	bw = kk
	bx = et ^ ar - et
	goto c8
c9:
	cB = 1
	m.StepsLeft = b - 1
	km = Fn4179(m, bw, cB, cB)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == cB {
		goto dc
	}
	z = km
	goto da
db:
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if cC&16384 != 0 {
		goto dd
	}
	kp = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = bx
	ew = cC
	ex = 1
de:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = ex
	if ar < 0 {
		goto df
	}
dg:
	ey = z
	goto s
dd:
	ev = cC&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(z))) = ev
	ew = ev
	ex = bx
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(z))) = ew & -8193
	goto dg
ap:
	m.StepsLeft = b
	return cE
ar:
	if !(31 <= uint32(by)) {
		eB = 1
		m.StepsLeft = b
		return c>>(uint(by)%32)<<(uint(eB)%32) | eB
	}
	m.StepsLeft = b
	return c>>31 | 1
at:
	bz = 2
	if I == 0 {
		aB = bz
		goto f
	}
	if I&2 != 0 {
		aB = bz
		goto f
	}
	kD = *(*int32)(unsafe.Add(a, uint32(I)))
	if kD&31 != 10 {
		aB = bz
		goto f
	}
	cG = bz
	goto au
av:
	cH = 0
	kF = m.G1
	if kF == 2 {
		goto dh
	}
	cI = I
	bB = cF
	eE = cH
	as = cH
di:
	kO = m.G1
	if kO == 2 {
		goto dj
	}
	J = cH
dk:
	kV = m.G1
	eF = 1
	kW = m.G1
	if kW != 0 {
		goto dl
	}
	bC = bB & eF
dm:
	if bC != 0 {
		goto dn
	}
	eG = eF
do:
	if eG != 0 {
		goto dp
	}
	bG = cI
	av = bB
	eQ = bC
dq:
	la = m.G1
	if la == 0 {
		goto dr
	}
	bH = av
	bI = eQ
	bJ = as
ds:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(J == 3) != 0 {
		goto dt
	}
	bK = bG
du:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(J == 4) != 0 {
		goto dv
	}
	eT = bK
dw:
	lh = m.G1
	if lh == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	lr = m.G1
	if lr == 1 {
		j = I
		k = cF
		l = cG
		n = eD
		o = 9
		goto a
	}
	eU = cL
	goto aw
dh:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 16
	kJ = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kK = *(*int32)(unsafe.Add(a, uint32(bA)))
	kL = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	kN = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	cI = kK
	bB = kN
	eE = kL
	as = kM
	goto di
e:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = aA
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 4
	ln = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aw
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = az
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 16
	cL = 0
	goto m
dj:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	J = kU
	goto dk
dl:
	bC = eE
	goto dm
dn:
	eG = kV
	goto do
dp:
	A = cI
	i = bB
	eH = bC
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = m.G1
	if kX != 0 {
		goto dz
	}
	bD = base.B2i32(i == 0)
dA:
	kY = m.G1
	if kY == 0 {
		goto dB
	}
	bE = bD
dC:
	kZ = m.G1
	eL = 0
	if base.B2i32(kZ == eL)|base.B2i32(J == eL) != 0 {
		goto dD
	}
	bF = A
dE:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(J == 1) != 0 {
		goto dF
	}
	cJ = bF
dG:
	k5 = m.G1
	if k5 == 0 {
		goto dH
	}
	K = cJ
	at = bE
n:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(J == 2) != 0 {
		goto dI
	}
	au = i
dJ:
	k9 = m.G1
	if k9 == 0 {
		goto dK
	}
	eP = at
dL:
	bG = K
	av = au
	eQ = eP
	goto dq
dz:
	bD = eH
	goto dA
dB:
	if bD != 0 {
		K = A
		at = bD
		goto n
	}
	eI = i & 2
	if eI != 0 {
		K = A
		at = eI
		goto n
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(i)))
	eK = base.B2i32(eJ&31 != 10)
	if eJ&31 != 10 {
		K = A
		at = eK
		goto n
	}
	bE = eK
	goto dC
dD:
	eM = 0
	m.StepsLeft = b - 1
	k0 = Fn4280(m, A, eM, i)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		aw = A
		ax = i
		ay = bE
		az = as
		aA = eM
		goto e
	}
	bF = k0
	goto dE
dF:
	m.StepsLeft = b - 1
	k3 = Fn4198(m, bF)
	a = m.M
	b = m.StepsLeft
	eN = 1
	k4 = m.G1
	if k4 == eN {
		aw = bF
		ax = i
		ay = bE
		az = as
		aA = eN
		goto e
	}
	cJ = k3
	goto dG
dH:
	cL = cJ
	goto m
dI:
	m.StepsLeft = b - 1
	k7 = Fn7632(m, i)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		aw = K
		ax = i
		ay = at
		az = as
		aA = 2
		goto e
	}
	au = k7
	goto dJ
dK:
	eO = base.B2i32(au&1 == 0)
	if au&1 == 0 {
		A = K
		i = au
		eH = eO
		goto dy
	}
	eP = eO
	goto dL
dr:
	cK = 31
	eR = av >> (uint(cK) % 32)
	eS = av>>1 ^ eR - eR
	bH = eS & cK
	bI = int32(uint32(av) >> (uint(cK) % 32))
	bJ = int32(uint32(eS) >> 5)
	goto ds
dt:
	m.StepsLeft = b - 1
	lc = Fn4273(m, bG, bI, bJ, bH)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		aw = bG
		ax = bH
		ay = bI
		az = bJ
		aA = 3
		goto e
	}
	bK = lc
	goto du
dv:
	m.StepsLeft = b - 1
	lf = Fn4198(m, bK)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		aw = bK
		ax = bH
		ay = bI
		az = bJ
		aA = 4
		goto e
	}
	eT = lf
	goto dw
dx:
	cL = eT
	goto m
ax:
	m.StepsLeft = b
	return aB
}
func Fn7539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bf, bg, bh, bi, bj, e, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var c, g, w, x, N, aw, ax, ay, O, bt, bu, bv, bw, bx, by, bz int32
	var j, bA, bB, az, P, d, bC, Q, bD, bE, aA, R, aB, bF, S, y int32
	var bG, aC, z, T, A, bH, aD, U, bI, bJ, bK, bL, bM, aE, bN, bO int32
	var k, aF, bP, bQ, bR, bS, bT, bU, bV, V, bW, aG, B, aH, bX, C int32
	var bY, aI, bZ, b0, W, b1, p, aJ, b2, b3, X, b4, b5, aK, b6, aL int32
	var b7, aM, aN, aO, b8, b9, ca, cb, cc, cd, aP, ce, cf, cg, Y, ch int32
	var Z, ci, aQ, aR, aS, aa, ab, ac, aT, cj, ad, ae, af, ck, cl, aU int32
	var aV, h, ag, D, l, cm, aW, ah, ai, cn, aX, aY, E, aj, ak, al int32
	var am, co, aZ, a0, cp, cq, cr, cs, ct, an, cu, cv, cw, F, ao, ap int32
	var cx, cy, cz, cA, cB, cC, cD, aq, cE, a1, cF, cG, ar, cH, a2, cI int32
	var cJ, a3, a4, cK, cL, cM, cN, cO, cP, as, cQ, cR, cS, a5, cT, cU int32
	var a6, at, i, n, G, cV, au, cW, cX, cY, H, cZ, a7, c0, c1, a8 int32
	var c2, a9, I, J, c3, c4, K, c5, c6, c7, ba, c8, bb, c9, L, da int32
	var db, dc, av, dd, bc, bd, be, de, df, q, r, s, t, u, v, dg int32
	var dh, di, dj, dk, dl, f, dm, dn, do int32
	o = 0
	bf = m.G1
	if bf == 2 {
		goto g
	}
	c = l0
	g = l1
	w = l2
	x = l3
	N = l4
	aw = o
	ax = o
	ay = o
	O = o
h:
	bt = m.G1
	if bt == 2 {
		goto i
	}
	j = o
j:
	bA = m.G1
	if bA == 0 {
		goto k
	}
	P = aw
	d = ax
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	z = P
	T = ay
	A = O
n:
	bH = m.G1
	aD = 0
	if base.B2i32(bH == aD)|base.B2i32(j == aD) != 0 {
		goto o
	}
	Z = T
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	aR = z
	aS = A
r:
	aa = aR
	ab = Z
	ac = aS
s:
	aT = 0
	cj = m.G1
	if cj == aT {
		h = aa
		ag = ab
		D = ac
		l = aT
		goto t
	}
	ad = aa
	ae = ab
	af = ac
d:
	ck = m.G1
	if ck != 0 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = cl
	aV = 1
v:
	h = ad
	ag = ae
	D = aU
	l = aV
t:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	aX = l
	aY = g
x:
	E = aX
	aj = aY
	ak = h
	al = ag
	am = D
y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
A:
	cU = m.G1
	if cU == 0 {
		goto B
	}
	a6 = E
	at = aj
	i = ak
	n = al
	G = am
C:
	cV = m.G1
	if cV != 0 {
		goto D
	}
	au = base.B2i32(n == 2)
E:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	H = au
G:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
	a8 = H
I:
	c2 = m.G1
	if c2 == 0 {
		goto J
	}
	I = a8
	J = at
K:
	c3 = m.G1
	if c3 == 0 {
		goto L
	}
	K = I
M:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(j == 3) != 0 {
		goto N
	}
O:
	c7 = m.G1
	if c7 == 0 {
		goto P
	}
	ba = K
Q:
	c8 = m.G1
	if c8 == 0 {
		goto R
	}
	L = ba
S:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(j == 4) != 0 {
		goto T
	}
U:
	dc = m.G1
	if dc == 0 {
		goto V
	}
	av = L
W:
	dd = m.G1
	if dd == 0 {
		goto X
	}
	bd = av
Y:
	be = bd
Z:
	de = m.G1
	if de == 0 {
		goto aa
	}
b:
	df = m.G1
	if df == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 36
	bj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	br = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bk
	g = bs
	w = bl
	x = bm
	N = bn
	aw = bo
	ax = bp
	ay = bq
	O = br
	goto h
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = v
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 36
	m.StepsLeft = b
	return 0
i:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	j = bz
	goto j
k:
	bB = m.G0
	az = bB - 16
	m.G0 = az
	P = base.B2i32(c <= 0)
	d = az
	goto l
m:
	if P == 0 {
		goto ac
	}
	y = 0
	bG = base.B2i32(c < y)
	if c < y {
		E = c
		aj = g
		ak = y
		al = bG
		am = O
		goto y
	}
	aC = 2
	aa = y
	ab = aC
	ac = aC
	goto s
ad:
	z = bD
	T = Q
	A = S
	goto n
ac:
	Q = 2
	bD = *(*int32)(unsafe.Add(a, uint32(c<<(uint(Q)%32)+g-4)))
	bE = m.G0
	aA = 16
	R = bE - aA
	m.G0 = R
	m.StepsLeft = b - 1
	aB = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aB
	bF = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	m.StepsLeft = b - 1
	S = Fn10785(m, bF)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + aA
	if S != 0 {
		goto ad
	}
	ad = c
	ae = Q
	af = S
	goto d
o:
	U = 0
	bI = m.G1
	if bI == 2 {
		goto ae
	}
	k = z
	aF = U
af:
	bP = m.G1
	if bP == 2 {
		goto ag
	}
	V = U
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	B = aF
	aH = U
aj:
	bX = m.G1
	if bX == 0 {
		goto ak
	}
	C = B
al:
	bY = m.G1
	aI = 0
	if base.B2i32(bY == aI)|base.B2i32(V == aI) != 0 {
		goto am
	}
	W = k
an:
	b1 = m.G1
	if b1 == 0 {
		goto ao
	}
	p = W
	aJ = C
ap:
	b2 = m.G1
	if b2 == 0 {
		goto aq
	}
	X = aJ
ar:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(V == 1) != 0 {
		goto as
	}
	aL = p
at:
	b7 = m.G1
	if b7 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ch = m.G1
	if ch == 1 {
		q = c
		r = g
		s = z
		t = T
		u = A
		v = 0
		goto a
	}
	Z = Y
	goto p
ae:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	bO = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	k = bN
	aF = bO
	goto af
e:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aO
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aM
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	Y = 0
	goto c
ag:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	V = bV
	goto ah
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	B = aG
	aH = aG & 32768
	goto aj
ak:
	if aH != 0 {
		p = k
		aJ = B
		goto ap
	}
	C = int32(uint32(B)>>16) & 15
	goto al
am:
	m.StepsLeft = b - 1
	bZ = Fn5961(m, k, C)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aM = k
		aN = C
		aO = 0
		goto e
	}
	W = bZ
	goto an
ao:
	Y = W
	goto c
aq:
	b3 = *(*int32)(unsafe.Add(a, uint32(p+28)))
	X = b3
	goto ar
as:
	m.StepsLeft = b - 1
	b5 = Fn5961(m, p, X)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b6 = m.G1
	if b6 == aK {
		aM = p
		aN = X
		aO = aK
		goto e
	}
	aL = b5
	goto at
au:
	Y = aL
	goto c
q:
	aQ = c - 1
	if aQ != 0 {
		ad = aQ
		ae = Z
		af = A
		goto d
	}
	aR = 0
	aS = 2
	goto r
u:
	aU = af
	aV = c
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	if uint32(h) <= uint32(l) {
		goto av
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l<<2+g)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	ah = l + 1
	ai = aW
aw:
	cn = base.B2i32(ah == h)
	if ah == h {
		a6 = cn
		at = ai
		i = h
		n = ag
		G = D
		goto C
	}
	aX = h
	aY = ai
	goto x
av:
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	ah = l
	ai = g
	goto aw
z:
	aZ = 0
	a0 = 2
	cp = m.G1
	if cp == a0 {
		goto ax
	}
	F = E
	ao = aZ
	ap = a0
ay:
	cx = m.G1
	if cx == 2 {
		goto az
	}
	aq = aZ
aA:
	cE = m.G1
	a1 = 0
	if base.B2i32(cE == a1)|base.B2i32(aq == a1) != 0 {
		goto aB
	}
	ar = F
aC:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(aq == 1) != 0 {
		goto aD
	}
aE:
	cJ = m.G1
	if cJ == 0 {
		goto aF
	}
aG:
	a5 = 1
	cT = m.G1
	if cT == a5 {
		q = E
		r = aj
		s = ak
		t = al
		u = am
		v = a5
		goto a
	}
	goto A
ax:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(an)))
	cv = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(an)+8))
	F = cu
	ao = cv
	ap = cw
	goto ay
f:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = a4
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(as))) = a3
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ap
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	goto aG
az:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aq = cD
	goto aA
aB:
	m.StepsLeft = b - 1
	cF = Fn10805(m, F, ao, ap)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		a3 = F
		a4 = 0
		goto f
	}
	ar = cF
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5215(m, ar)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cI = m.G1
	if cI == a2 {
		a3 = ar
		a4 = a2
		goto f
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	au = a6
	goto E
F:
	if au != 0 {
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cX
	cY = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cY
	H = d + 8
	goto G
H:
	a7 = 2
	m.StepsLeft = b - 1
	c0 = Fn4457(m, n, H, 0, a7, d)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		q = H
		r = at
		s = i
		t = n
		u = G
		v = a7
		goto a
	}
	a8 = c0
	goto I
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	I = a9
	J = base.B2i32(a9 == 10)
	goto K
L:
	if J != 0 {
		ba = I
		goto Q
	}
	if i == 0 {
		av = I
		goto W
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[11]))
	K = c4
	goto M
N:
	m.StepsLeft = b - 1
	Fn5041(m, K, 25279918, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		q = K
		r = J
		s = i
		t = n
		u = G
		v = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bb == 10 {
		goto b
	}
	if uint32(i) < 2 {
		be = bb
		goto Z
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[11]))
	L = c9
	goto S
T:
	m.StepsLeft = b - 1
	Fn5041(m, L, 25279898, 0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		q = L
		r = J
		s = i
		t = n
		u = G
		v = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bc == 10 {
		goto b
	}
	bd = bc
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(N))) = be
	goto b
ab:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
}
func Fn7644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cu, cv, cw, cx, cy, h, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var aI, Z, aa, x, bh, bi, ab, J, ac, cI, cJ, cK, cL, cM, cN, cO int32
	var o, cP, cQ, K, bj, ad, e, j, cR, bk, aJ, cS, cT, cU, cV, cW int32
	var bl, cX, cY, ae, bm, cZ, c0, c1, c2, c3, c4, c5, bn, c6, bo, p int32
	var bp, c7, c8, c9, bq, da, db, aK, dc, br, dd, de, df, dg, dh, di int32
	var dj, bs, dk, dl, dm, bt, dn, bu, do, dp, af, dq, aL, dr, ds, dt int32
	var du, dv, aM, dw, dx, dy, ag, bv, aN, dz, dA, dB, dC, dD, dE, dF int32
	var ah, dG, dH, bw, L, dI, bx, dJ, dK, N, dL, ai, dM, aj, dN, dO int32
	var dP, ak, dQ, by, dR, dS, al, dT, dU, dV, aO, dW, dX, dY, aP, aQ int32
	var aR, dZ, d0, d1, d2, d3, d4, aS, d5, d6, d7, bz, d8, d9, aT, bA int32
	var ea, eb, aU, c, k, y, ec, d, bB, ed, bC, O, bD, bE, P, ee int32
	var bF, Q, bG, bH, R, ef, aV, S, bI, bJ, T, eg, bK, bL, f, g int32
	var l, eh, am, aW, ei, bM, bN, bO, bP, aX, aY, an, z, A, ao, bQ int32
	var ej, bR, bS, bT, bU, ek, bV, ap, U, q, el, aq, em, V, en, eo int32
	var ep, eq, er, r, es, et, eu, ev, ew, ex, ey, aZ, W, a0, bW, bX int32
	var ar, as, ez, eA, eB, eC, eD, eE, eF, at, eG, eH, bY, au, av, eI int32
	var eJ, aw, eK, bZ, b0, eL, eM, X, eN, b1, ax, eO, b2, eP, b3, eQ int32
	var s, eR, b4, eS, b5, a1, a2, eT, eU, eV, a3, eW, a4, a5, a6, a7 int32
	var a8, eX, eY, eZ, e0, e1, e2, t, e3, e4, e5, b6, e6, a9, e7, b7 int32
	var e8, b8, ba, b9, ay, e9, az, fa, ca, fb, fc, cb, cc, aA, u, v int32
	var B, fd, cd, fe, ff, fg, fh, fi, ce, fj, fk, aB, cf, fl, bb, fm int32
	var fn, fo, fp, fq, fr, fs, ft, cg, fu, fv, bc, fw, ch, fx, fy, bd int32
	var fz, fA, fB, fC, fD, fE, ci, fF, fG, fH, cj, fI, aC, fJ, fK, fL int32
	var fM, aD, fN, be, ck, fO, cl, fP, cm, fQ, cn, aE, aF, aG, aH, fR int32
	var co, cp, cq, cr, fS, fT, bf, fU, fV, fW, C, D, E, F, G, H int32
	var fX, fY, fZ, f0, f1, f2, i, f3, f4, f5 int32
	var f6, n, cs, f7, bg, Y, ct, I float64
	w = 0
	cu = m.G1
	if cu == 2 {
		goto u
	}
	aI = l0
	Z = l1
	aa = l2
	x = l3
	bh = w
	bi = w
	ab = w
	J = w
	n = float64(0)
	ac = w
v:
	cI = m.G1
	if cI == 2 {
		goto w
	}
	o = w
x:
	cP = m.G1
	if cP == 0 {
		goto y
	}
	ad = aI
	e = bh
	j = bi
z:
	cR = m.G1
	bk = 0
	if base.B2i32(cR == bk)|base.B2i32(o == bk) != 0 {
		goto A
	}
	bu = ad
B:
	do = m.G1
	if do == 0 {
		goto C
	}
	af = bu
D:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(o == 1) != 0 {
		goto E
	}
F:
	d9 = m.G1
	if d9 == 0 {
		goto G
	}
	c = af
	k = ab
	y = ac
H:
	ec = m.G1
	if ec == 0 {
		goto I
	}
	ap = j
	U = k
	q = J
J:
	el = m.G1
	if el == 0 {
		goto K
	}
	aq = ap
L:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(o == 2) != 0 {
		goto M
	}
	a9 = aq
N:
	e7 = m.G1
	if e7 == 0 {
		ay = a9
		goto O
	}
	b7 = a9
P:
	e8 = m.G1
	if e8 == 0 {
		goto Q
	}
	b9 = b7
R:
	ay = b9
O:
	e9 = m.G1
	if e9 == 0 {
		goto S
	}
T:
	az = ay
g:
	fa = m.G1
	if fa == 0 {
		goto U
	}
	cb = c
	cc = U
V:
	aA = cb
	u = az
	v = cc
	B = q
h:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(o == 3) != 0 {
		goto W
	}
	aC = aA
X:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(o == 4) != 0 {
		goto Y
	}
	bg = n
Z:
	fL = m.G1
	if fL == 0 {
		goto aa
	}
	cn = aC
ab:
	aE = cn
	aF = u
	aG = v
	aH = B
	Y = bg
d:
	fR = m.G1
	if fR == 0 {
		goto ac
	}
	co = aE
	cp = aF
	cq = aG
	cr = aH
	ct = Y
ad:
	fS = m.G1
	if fS == 0 {
		goto ae
	}
	bf = co
af:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(o == 5) != 0 {
		goto ag
	}
ah:
	fW = m.G1
	if fW == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 44
	cy = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+32))
	f6 = *(*float64)(unsafe.Add(a, uint32(h)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = cz
	Z = cH
	aa = cA
	x = cB
	bh = cC
	bi = cD
	ab = cE
	J = cF
	n = f6
	ac = cG
	goto v
b:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = H
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = G
	*(*float64)(unsafe.Add(a, uint32(i)+36)) = I
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 44
	m.StepsLeft = b
	return float64(0)
w:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	o = cO
	goto x
y:
	cQ = m.G0
	K = cQ - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aI
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bj
	ad = K + 12
	e = K
	j = bj
	goto z
A:
	aJ = 0
	cS = m.G1
	if cS == 2 {
		goto aj
	}
	ae = ad
	bm = aJ
ak:
	cZ = m.G1
	if cZ == 2 {
		goto al
	}
	bn = aJ
am:
	c6 = m.G1
	if c6 == 0 {
		goto an
	}
	p = bm
	bp = aJ
ao:
	c7 = m.G1
	if c7 == 0 {
		goto ap
	}
aq:
	c9 = m.G1
	bq = 0
	if base.B2i32(c9 == bq)|base.B2i32(bn == bq) != 0 {
		goto ar
	}
	aK = p
as:
	dc = m.G1
	if dc == 0 {
		goto at
	}
au:
	br = aK
av:
	dd = m.G1
	if dd == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dn = m.G1
	if dn == 1 {
		C = ad
		D = j
		E = ab
		F = J
		I = n
		G = ac
		H = 0
		goto b
	}
	bu = bt
	goto B
aj:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(bl)))
	cY = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	ae = cX
	bm = cY
	goto ak
ax:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ae
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = p
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	bt = 0
	goto i
al:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bn = c5
	goto am
an:
	bo = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = bo
	bp = base.B2i32(bo == 0)
	goto ao
ap:
	if bp != 0 {
		goto j
	}
	if p&3 != 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c8&31 == 5 {
		br = p
		goto av
	}
j:
	goto aq
ar:
	m.StepsLeft = b - 1
	da = Fn7627(m, p, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto ax
	}
	aK = da
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK
	goto au
aw:
	bt = br
	goto i
C:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = dp
	goto D
E:
	aL = 0
	dr = m.G1
	if dr == 2 {
		goto ay
	}
	ag = af
	bv = aL
	aN = aL
az:
	dz = m.G1
	if dz == 2 {
		goto aA
	}
	ah = aL
aB:
	dG = m.G1
	if dG == 0 {
		goto aC
	}
	L = bv
aD:
	dI = m.G1
	bx = 0
	if base.B2i32(dI == bx)|base.B2i32(ah == bx) != 0 {
		goto aE
	}
	N = ag
aF:
	dL = m.G1
	if dL != 0 {
		goto aG
	}
	ai = base.B2i32(N == -1)
aH:
	dM = m.G1
	if dM == 0 {
		goto aI
	}
	ak = N
aJ:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(ah == 1) != 0 {
		goto aK
	}
aL:
	dS = m.G1
	if dS == 0 {
		goto aM
	}
	al = ak
k:
	dT = m.G1
	if dT == 0 {
		goto aN
	}
	aO = al
aO:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(ah == 2) != 0 {
		goto aP
	}
aQ:
	dY = m.G1
	if dY == 0 {
		goto aR
	}
l:
	bz = 1
	d8 = m.G1
	if d8 == bz {
		C = af
		D = j
		E = ab
		F = J
		I = n
		G = ac
		H = bz
		goto b
	}
	goto F
ay:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(aM)))
	dx = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ag = dw
	bv = dy
	aN = dx
	goto az
e:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aR
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aP
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aQ
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 12
	goto l
aA:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ah = dF
	goto aB
aC:
	dH = m.G0
	bw = dH - 16
	m.G0 = bw
	L = bw
	goto aD
aE:
	m.StepsLeft = b - 1
	dJ = Fn4566(m, ag)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		aP = ag
		aQ = aN
		aR = 0
		goto e
	}
	N = dJ
	goto aF
aG:
	ai = aN
	goto aH
aI:
	if ai != 0 {
		dP = *(*int32)(unsafe.Add(a, _consts[1]))
		ak = dP
		goto aJ
	}
	if 3 <= uint32(N) {
		goto aS
	}
aT:
	m.G0 = L + 16
	goto l
aS:
	m.StepsLeft = b - 1
	aj = Fn4573(m, N)
	a = m.M
	b = m.StepsLeft
	dN = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	if dN != 1 {
		al = aj
		goto k
	}
	m.StepsLeft = b - 1
	dO = Fn4563(m, aj)
	a = m.M
	b = m.StepsLeft
	if dO != 0 {
		al = aj
		goto k
	}
	goto aT
aK:
	m.StepsLeft = b - 1
	Fn5041(m, ak, 25186911, 0)
	a = m.M
	b = m.StepsLeft
	by = 1
	dR = m.G1
	if dR == by {
		aP = ak
		aQ = ai
		aR = by
		goto e
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	dU = *(*int32)(unsafe.Add(a, uint32(al+4)))
	*(*int32)(unsafe.Add(a, uint32(L))) = dU
	dV = *(*int32)(unsafe.Add(a, _consts[76]))
	aO = dV
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5041(m, aO, 25205852, L)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		aP = aO
		aQ = ai
		aR = 2
		goto e
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bA = aT + 16
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if ea&32 != 0 {
		goto aU
	}
	aU = bA
aV:
	c = aU
	k = aT
	y = base.B2i32(aU == 0)
	goto H
aU:
	eb = *(*int32)(unsafe.Add(a, uint32(bA)))
	aU = eb
	goto aV
I:
	if y != 0 {
		aA = c
		u = j
		v = k
		B = J
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if Z == 0 {
		goto m
	}
	bB = 0
	if c&3 == bB {
		goto n
	}
	if d == 0 {
		goto n
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ed == 0 {
		goto aW
	}
	bC = 1
	O = d - bC
	bD = 0
	bE = base.B2i32(O != bD)
	P = c + bC
	if P&3 == bD {
		f = P
		g = O
		l = bE
		goto a
	}
	if O == 0 {
		f = P
		g = O
		l = bE
		goto a
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ee == 0 {
		z = P
		A = O
		goto c
	}
	bF = 2
	Q = d - bF
	bG = 0
	bH = base.B2i32(Q != bG)
	R = c + bF
	if R&3 == bG {
		f = R
		g = Q
		l = bH
		goto a
	}
	if Q == 0 {
		f = R
		g = Q
		l = bH
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ef == 0 {
		z = R
		A = Q
		goto c
	}
	aV = 3
	S = d - aV
	bI = 0
	bJ = base.B2i32(S != bI)
	T = c + aV
	if T&aV == bI {
		f = T
		g = S
		l = bJ
		goto a
	}
	if S == 0 {
		f = T
		g = S
		l = bJ
		goto a
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if eg == 0 {
		z = T
		A = S
		goto c
	}
	bK = 4
	bL = d - bK
	f = c + bK
	g = bL
	l = base.B2i32(bL != 0)
a:
	if l == 0 {
		goto o
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eh == 0 {
		aY = f
		an = g
		goto p
	}
	if uint32(g) < 4 {
		aY = f
		an = g
		goto p
	}
	am = f
	aW = g
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(am)))
	bM = ei ^ 0
	bN = -2139062144
	if (16843008-bM|bM)&bN != bN {
		z = am
		A = aW
		goto c
	}
	bO = 4
	bP = am + bO
	aX = aW - bO
	if 3 < uint32(aX) {
		am = bP
		aW = aX
		goto aX
	}
	aY = bP
	an = aX
p:
	if an == 0 {
		goto o
	}
	z = aY
	A = an
c:
	ao = z
	bQ = A
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if 0 == ej {
		goto aZ
	}
	bR = 1
	bS = bQ - bR
	if bS != 0 {
		ao = ao + bR
		bQ = bS
		goto aY
	}
o:
	bT = 0
a0:
	if bT == 0 {
		goto m
	}
	if aa != 0 {
		co = c
		cp = j
		cq = k
		cr = d
		ct = n
		goto ad
	}
	cs = float64(0)
	bU = base.B2i32(x == 0)
	if x == 0 {
		aE = bU
		aF = j
		aG = k
		aH = d
		Y = cs
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	aE = bU
	aF = j
	aG = k
	aH = d
	Y = cs
	goto d
m:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c+d))))
	if ek == 0 {
		goto a1
	}
	bV = d + 1
	ap = base.B2i32(uint32(bV) < 1024)
	U = bV
	q = d
	goto J
n:
	f = c
	g = d
	l = base.B2i32(d != bB)
	goto a
aW:
	z = c
	A = d
	goto c
aZ:
	bT = ao
	goto a0
a1:
	aA = c
	u = c
	v = k
	B = d
	goto h
K:
	if ap != 0 {
		b7 = ap
		goto P
	}
	aq = e + 8
	goto L
M:
	V = 0
	en = m.G1
	if en == 2 {
		goto a2
	}
	aZ = aq
	W = U
	a0 = 1
	bW = V
	bX = V
	ar = V
	as = V
a3:
	ez = m.G1
	if ez == 2 {
		goto a4
	}
	at = V
a5:
	eG = m.G1
	if eG == 0 {
		goto a6
	}
	au = bW
	av = bX
a7:
	eI = m.G1
	if eI == 0 {
		goto a8
	}
	aw = aZ
a9:
	eK = m.G1
	bZ = 0
	if base.B2i32(eK == bZ)|base.B2i32(at == bZ) != 0 {
		goto ba
	}
bb:
	eM = m.G1
	if eM == 0 {
		goto bc
	}
	X = aw
bd:
	eN = m.G1
	if eN == 0 {
		goto be
	}
	ax = au
bf:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(at == 1) != 0 {
		goto bg
	}
	s = ax
bh:
	eR = m.G1
	if eR == 0 {
		goto bi
	}
	a1 = ar
	a2 = as
bj:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(at == 2) != 0 {
		goto bk
	}
	a3 = X
bl:
	eW = m.G1
	if eW == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	e6 = m.G1
	if e6 == 1 {
		C = c
		D = aq
		E = U
		F = q
		I = n
		G = y
		H = 2
		goto b
	}
	a9 = b6
	goto N
a2:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 28
	er = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	et = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(r)+24))
	ey = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aZ = es
	W = ey
	a0 = et
	bW = eu
	bX = ev
	ar = ew
	as = ex
	goto a3
f:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = a8
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = a7
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 28
	b6 = 0
	goto q
a4:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	at = eF
	goto a5
a6:
	eH = m.G0
	bY = eH - 16
	m.G0 = bY
	au = base.B2i32(0 <= W)
	av = bY
	goto a7
a8:
	if au != 0 {
		X = aZ
		goto bd
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = eJ
	goto a9
ba:
	b0 = 0
	m.StepsLeft = b - 1
	Fn5041(m, aw, 25356688, b0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		a4 = aw
		a5 = au
		a6 = ar
		a7 = as
		a8 = b0
		goto f
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	b1 = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = b1
	ax = b1
	goto bf
bg:
	b2 = 0
	m.StepsLeft = b - 1
	eP = Fn5603(m, ax, b2, 32794, 1610612736, b2, 16)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	eQ = m.G1
	if eQ == b3 {
		a4 = X
		a5 = ax
		a6 = ar
		a7 = as
		a8 = b3
		goto f
	}
	s = eP
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5613(m, s)
	a = m.M
	b = m.StepsLeft
	b4 = s + 12
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(eS)
	b5 = s + 4
	*(*int64)(unsafe.Add(a, uint32(b5))) = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = s
	a1 = b4
	a2 = b5
	goto bj
bk:
	m.StepsLeft = b - 1
	eU = Fn5780(m, W)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		a4 = X
		a5 = s
		a6 = a1
		a7 = a2
		a8 = 2
		goto f
	}
	a3 = eU
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = W
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(a0)
	m.G0 = av + 16
	b6 = a3
	goto q
Q:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b8
	ba = e - (U+15)&-16
	m.G0 = ba
	if q == b8 {
		az = ba
		goto g
	}
	b9 = ba
	goto R
S:
	if q == 0 {
		az = ay
		goto g
	}
	base.MemoryCopy(m, ay, c, q)
	goto T
U:
	ca = az + q
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(fb)
	fc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cb = ca
	cc = fc
	goto V
W:
	cd = 0
	fe = m.G1
	if fe == 2 {
		goto bn
	}
	aB = v
	cf = cd
bo:
	fl = m.G1
	if fl != 0 {
		goto bp
	}
	bb = 0
bq:
	fm = m.G1
	fn = m.G1
	if fn == 2 {
		goto br
	}
	cg = cd
bs:
	if base.B2i32(fm == 0)|base.B2i32(cg == 0) != 0 {
		goto bt
	}
	bc = aB
bu:
	fw = m.G1
	if fw == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fI = m.G1
	if fI == 1 {
		C = aA
		D = u
		E = v
		F = B
		I = n
		G = y
		H = 3
		goto b
	}
	aC = cj
	goto X
bw:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aB
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = bb
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 8
	cj = 0
	goto r
bn:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 8
	fi = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(ce)))
	fk = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	aB = fj
	cf = fk
	goto bo
bp:
	bb = cf
	goto bq
br:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cg = ft
	goto bs
bt:
	m.StepsLeft = b - 1
	fu = Fn4566(m, aB)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bw
	}
	bc = fu
	goto bu
bv:
	if bc < 0 {
		bd = bb
		goto s
	}
	ch = bc & 16777215
	fx = *(*int32)(unsafe.Add(a, _consts[77]))
	if fx <= ch {
		bd = 0
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ch<<4)+uint32(_consts[78])))
	bd = fy
s:
	cj = bd
	goto r
Y:
	m.StepsLeft = b - 1
	f7 = Fn7642(m, u, aC, Z, aa, x)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		C = aC
		D = u
		E = v
		F = B
		I = n
		G = y
		H = 4
		goto b
	}
	bg = f7
	goto Z
aa:
	fM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fM == 0 {
		cm = e + 12
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = cm
		fQ = *(*int32)(unsafe.Add(a, uint32(cm)))
		cn = fQ
		goto ab
	}
	aD = e + 8
	fN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if fN == 0 {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(aD)))
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = ck
	if be == ck {
		goto t
	}
	fO = *(*int32)(unsafe.Add(a, uint32(be+8)))
	cl = be + 4
	fP = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(cl))) = 0
	m.StepsLeft = b - 1
	Fn5805(m, fP, fO)
	a = m.M
	b = m.StepsLeft
t:
	aE = aD
	aF = u
	aG = v
	aH = B
	Y = bg
	goto d
ac:
	m.G0 = e + 16
	m.StepsLeft = b
	return Y
ae:
	fT = *(*int32)(unsafe.Add(a, _consts[11]))
	bf = fT
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5041(m, bf, 25257789, 0)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		C = bf
		D = cp
		E = cq
		F = cr
		I = ct
		G = y
		H = 5
		goto b
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, aK, aL, aM, aN, aO, h, aP, aQ, aR, aS, aT, aU, g, f, e int32
	var V, q, E, aV, aW, aX, aY, aZ, a0, a1, r, a2, F, a3, a4, s int32
	var a5, a6, t, a7, W, X, a8, a9, b, ba, Y, Z, aa, ab, ac, bb int32
	var ad, bc, ae, af, bd, ag, be, ah, ai, i, G, u, aj, bf, bg, ak int32
	var v, w, bh, bi, bj, bk, x, y, bl, z, bm, bn, bo, bp, bq, l int32
	var br, bs, bt, bu, bv, A, B, C, n, al, bw, bx, by, bz, bA, bB int32
	var bC, H, bD, bE, am, bF, bG, j, an, bH, bI, ao, ap, bJ, bK, I int32
	var bL, bM, bN, J, K, L, bO, N, bP, bQ, bR, aq, ar, as, at, au int32
	var bS, bT, bU, bV, bW, bX, o, bY, bZ, b0, av, b1, aw, ax, b2, b3 int32
	var O, b4, b5, b6, D, b7, ay, b8, b9, c, ca, az, aA, aB, aC, aD int32
	var cb, cc, aE, P, aF, cd, aG, aH, ce, Q, R, S, T, U, cf, cg int32
	var ch, ci, cj, ck, k, cl, cm, cn int32
	var aI, co, cp, aJ, cq, cr, cs int64
	_ = bP
	p = 0
	aK = m.G1
	if aK == 2 {
		goto e
	}
	g = l0
	f = l1
	e = l2
	V = p
	q = p
	E = p
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	r = p
h:
	a2 = m.G1
	if a2 != 0 {
		goto i
	}
	F = base.B2i32(e == 0)
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	s = F
l:
	a5 = m.G1
	if a5 == 0 {
		goto m
	}
	t = s
n:
	a7 = m.G1
	W = 0
	if base.B2i32(a7 == W)|base.B2i32(r == W) != 0 {
		goto o
	}
	b = q
p:
	ba = m.G1
	if ba == 0 {
		goto q
	}
	ae = t
	af = b
r:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	ah = ae
	ai = af
t:
	i = f
	G = ah
	u = ai
	aj = E
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	v = G
	w = aj
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	x = v
	y = w
y:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(r == 1) != 0 {
		goto z
	}
A:
	aw = x
	ax = y
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	O = aw
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	D = O
F:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(r == 2) != 0 {
		goto G
	}
	c = D
H:
	ca = m.G1
	if ca == 0 {
		goto I
	}
	aE = e
J:
	P = aE
	aF = c
K:
	cd = m.G1
	if cd == 0 {
		goto L
	}
M:
	aH = i
N:
	ce = m.G1
	if ce == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = aP
	f = aU
	e = aQ
	V = aR
	q = aS
	E = aT
	goto f
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = U
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = T
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 24
	m.StepsLeft = d
	return 0
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	r = a1
	goto h
i:
	F = V
	goto j
k:
	if F != 0 {
		aH = f
		goto N
	}
	if f != 0 {
		a4 = *(*int32)(unsafe.Add(a, uint32(f)))
		s = base.B2i32(a4&32512 == 256)
		goto l
	}
	m.StepsLeft = d
	return e
m:
	if s != 0 {
		ae = s
		af = q
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g+204)))
	t = a6
	goto n
o:
	X = 1
	m.StepsLeft = d - 1
	a8 = Fn7371(m, t, X, 36, 4)
	a = m.M
	d = m.StepsLeft
	a9 = m.G1
	if a9 == X {
		Q = f
		R = t
		S = q
		T = E
		U = 0
		goto a
	}
	b = a8
	goto p
q:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aI
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aI
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 256
	Y = 12
	co = *(*int64)(unsafe.Add(a, uint32(f+Y)))
	*(*int64)(unsafe.Add(a, uint32(b+Y))) = co
	Z = 4
	aa = f + Z
	cp = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(b+Z))) = cp
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b
	*(*int32)(unsafe.Add(a, uint32(b+24))) = f
	ab = g + 208
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ac
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + 1
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = bb & 32767
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad | bc<<15
	i = b
	G = f
	u = b
	aj = ad
	goto u
s:
	ag = *(*int32)(unsafe.Add(a, uint32(f+28)))
	be = *(*int32)(unsafe.Add(a, uint32(ag+24)))
	ah = be
	ai = ag
	goto t
v:
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = int32(uint32(bg)>>8) & 127
	v = ak
	w = base.B2i32(uint32(ak-14) < 4)
	goto w
x:
	if w == 0 {
		goto P
	}
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = *(*int32)(unsafe.Add(a, uint32(g+148)))
	x = bk
	y = bj >> 15
	goto y
P:
	bi = base.B2i32(v != 46)
	if v != 46 {
		aw = bi
		ax = w
		goto B
	}
	goto Q
z:
	z = 0
	bm = m.G1
	if bm == 2 {
		goto R
	}
	A = x
	B = y
	C = 25292466
	n = z
	al = z
S:
	bw = m.G1
	if bw == 2 {
		goto T
	}
	H = z
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	j = al
	an = z
W:
	bH = m.G1
	if bH == 0 {
		goto X
	}
Y:
	bI = m.G1
	ao = 0
	if base.B2i32(bI == ao)|base.B2i32(H == ao) != 0 {
		goto Z
	}
	I = n
aa:
	bL = m.G1
	if bL == 0 {
		goto ab
	}
	J = A
	K = B
	L = C
ac:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(H == 1) != 0 {
		goto ad
	}
b:
	bR = m.G1
	if bR == 0 {
		goto ae
	}
c:
	av = 1
	b1 = m.G1
	if b1 == av {
		Q = i
		R = x
		S = u
		T = y
		U = av
		goto a
	}
	goto A
R:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	A = br
	B = bs
	C = bt
	n = bu
	al = bv
	goto S
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = au
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 20
	goto c
T:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	H = bC
	goto U
V:
	bE = m.G0
	am = bE - 16
	m.G0 = am
	m.StepsLeft = d - 1
	bF = Fn10981(m)
	a = m.M
	d = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	j = am
	an = base.B2i32(bG&-3 == 0)
	goto W
X:
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	goto Y
Z:
	ap = 0
	m.StepsLeft = d - 1
	bJ = Fn5049(m, ap, A, B, C, n)
	a = m.M
	d = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		aq = A
		ar = B
		as = C
		at = n
		au = ap
		goto d
	}
	I = bJ
	goto aa
ab:
	bM = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	bN = *(*int32)(unsafe.Add(a, _consts[38]))
	J = bN
	K = j + 12
	L = bM
	goto ac
ad:
	N = 1
	m.StepsLeft = d - 1
	bP = Fn10958(m, L, J, N, K)
	a = m.M
	d = m.StepsLeft
	bQ = m.G1
	if bQ == N {
		aq = J
		ar = K
		as = L
		at = I
		au = N
		goto d
	}
	goto b
ae:
	m.G0 = j + 16
	goto c
C:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	O = base.B2i32(b3&32512 != 256)
	goto D
E:
	if O != 0 {
		b6 = *(*int32)(unsafe.Add(a, uint32(g+204)))
		D = b6
		goto F
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	P = e
	aF = b5
	goto K
G:
	ay = 1
	m.StepsLeft = d - 1
	b8 = Fn7371(m, D, ay, 36, 4)
	a = m.M
	d = m.StepsLeft
	b9 = m.G1
	if b9 == ay {
		Q = i
		R = D
		S = u
		T = ax
		U = 2
		goto a
	}
	c = b8
	goto H
I:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aJ
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aJ
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 256
	az = 12
	cq = *(*int64)(unsafe.Add(a, uint32(e+az)))
	*(*int64)(unsafe.Add(a, uint32(c+az))) = cq
	aA = 4
	aB = e + aA
	cr = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(c+aA))) = cr
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c
	*(*int32)(unsafe.Add(a, uint32(c+24))) = e
	aC = g + 208
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aD
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD + 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	cc = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cb&32767 | cc<<15
	aE = c
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = aF
	*(*int32)(unsafe.Add(a, uint32(u+32))) = P
	aG = 12
	cs = *(*int64)(unsafe.Add(a, uint32(P+aG)))
	*(*int64)(unsafe.Add(a, uint32(i+aG))) = cs
	goto M
O:
	m.StepsLeft = d
	return aH
}
func Fn7795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var V, az, aA, aB, aC, aD, d, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, j, p, g, E, F, h, q, s, t, u, G, aP, aQ, aR int32
	var aS, aT, aU, aV, v, aW, W, w, aX, aY, aZ, a0, a1, H, a2, a3 int32
	var a4, x, k, X, a5, a6, a7, a8, a9, ba, bb, I, bc, Y, Z, J int32
	var aa, bd, ab, y, be, z, K, n, ac, bf, A, ad, ae, bg, af, ag int32
	var l, bh, bi, B, L, bj, ah, bk, o, i, bl, N, bm, ai, bn, aj int32
	var ak, al, bo, bp, bq, br, bs, bt, O, bu, bv, bw, bx, by, r, bz int32
	var bA, bB, am, bC, C, bD, bE, an, bF, e, bG, P, ao, bH, bI, ap int32
	var aq, ar, Q, as, at, bJ, bK, D, bL, bM, bN, b, bO, au, av, bP int32
	var bQ, aw, bR, R, S, T, U, bS, bT, bU, bV, bW, bX, f, bY, bZ int32
	var b0 int32
	var b1, b2, ax, b3, b4, ay, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	V = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	j = l0
	p = l1
	g = l2
	E = l3
	F = l4
	h = l5
	q = l6
	s = l7
	t = l8
	u = l9
	G = V
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	v = V
h:
	aW = m.G1
	W = 0
	if base.B2i32(aW == W)|base.B2i32(v == W) != 0 {
		goto i
	}
j:
	by = m.G1
	if by != 0 {
		goto k
	}
	r = base.B2i32(g == 0)
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	C = g
n:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(v == 1) != 0 {
		goto o
	}
	e = C
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	aq = h
	ar = r
r:
	Q = e
	as = aq
	at = ar
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	D = as
u:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(v == 2) != 0 {
		goto v
	}
	b = D
w:
	bO = m.G1
	if bO == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 44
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
	aN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = aE
	p = aO
	g = aF
	E = aG
	F = aH
	h = aI
	q = aJ
	s = aK
	t = aL
	u = aM
	G = aN
	goto f
c:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = U
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = T
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 44
	m.StepsLeft = c
	return 0
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	v = aV
	goto h
i:
	w = 0
	aX = m.G1
	if aX == 2 {
		goto y
	}
	x = j
	k = g
	X = w
z:
	a5 = m.G1
	if a5 == 2 {
		goto A
	}
	I = w
B:
	bc = m.G1
	if bc == 0 {
		goto C
	}
	Z = w
	J = X
	aa = w
D:
	bd = m.G1
	if bd == 0 {
		goto E
	}
	B = k
	L = J
F:
	bj = m.G1
	ah = 0
	if base.B2i32(bj == ah)|base.B2i32(I == ah) != 0 {
		goto G
	}
H:
	o = B
	i = L
a:
	bl = m.G1
	if bl == 0 {
		goto I
	}
	N = o
J:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(I == 1) != 0 {
		goto K
	}
b:
	bx = m.G1
	if bx == 1 {
		R = g
		S = h
		T = G
		U = 0
		goto c
	}
	goto j
y:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	x = a2
	k = a3
	X = a4
	goto z
d:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = al
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ak
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	goto b
A:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	I = bb
	goto B
C:
	if k == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = Y
	J = 0
	aa = base.B2i32(Y&32512 == 20224)
	goto D
E:
	if aa != 0 {
		goto L
	}
	z = k
	K = Z
	n = J
M:
	switch int32(uint32(K)>>8)&127 - 76 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		A = z
		ad = K
	}
P:
	if ad&32512 != 11008 {
		o = A
		i = n
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+32)))
	if ae != 0 {
		goto Q
	}
	af = A
R:
	ag = af + 24
S:
	l = *(*int32)(unsafe.Add(a, uint32(ag)))
	if l == 0 {
		o = l
		i = n
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if bh&32512 != 11520 {
		o = l
		i = n
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if bi != 0 {
		o = l
		i = n
		goto a
	}
	B = l + 4
	L = n
	goto F
L:
	ab = *(*int32)(unsafe.Add(a, uint32(k+28)))
	y = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if y == 0 {
		o = y
		i = ab
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	z = y
	K = be
	n = ab
	goto M
N:
	ac = *(*int32)(unsafe.Add(a, uint32(z+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	A = ac
	ad = bf
	goto P
O:
	ag = z + 28
	goto S
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	af = bg
	goto R
G:
	m.StepsLeft = c - 1
	Fn7779(m, x, B, 25179978)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		aj = B
		ak = L
		al = 0
		goto d
	}
	goto H
I:
	if i == 0 {
		goto b
	}
	N = i + 4
	goto J
K:
	m.StepsLeft = c - 1
	Fn7779(m, x, N, 25179942)
	a = m.M
	c = m.StepsLeft
	ai = 1
	bn = m.G1
	if bn == ai {
		aj = N
		ak = i
		al = ai
		goto d
	}
	goto b
k:
	r = G
	goto l
m:
	if r != 0 {
		bC = *(*int32)(unsafe.Add(a, uint32(j+204)))
		C = bC
		goto n
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = b2
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	am = bA&32767 | bB<<15
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	Q = g
	as = am
	at = r
	goto s
o:
	m.StepsLeft = c - 1
	bE = Fn7371(m, C, 44, 24, 4)
	a = m.M
	c = m.StepsLeft
	an = 1
	bF = m.G1
	if bF == an {
		R = C
		S = h
		T = r
		U = an
		goto c
	}
	e = bE
	goto p
q:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = ax
	*(*int64)(unsafe.Add(a, uint32(e+12))) = ax
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11264
	b3 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = b4
	P = j + 208
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ao
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = bH&32767 | bI<<15
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	aq = ap
	ar = P
	goto r
t:
	bK = *(*int32)(unsafe.Add(a, uint32(j+204)))
	D = bK
	goto u
v:
	m.StepsLeft = c - 1
	bM = Fn7371(m, D, 31, 104, 4)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		R = Q
		S = D
		T = at
		U = 2
		goto c
	}
	b = bM
	goto w
x:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ay
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ay
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 7936
	b5 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = b6
	au = j + 208
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(b+36))) = F
	*(*int32)(unsafe.Add(a, uint32(b+32))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+28))) = E
	*(*int32)(unsafe.Add(a, uint32(b+24))) = p
	*(*int32)(unsafe.Add(a, uint32(b+20))) = av
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	b7 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = b7
	b8 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = b8
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = bQ & 32767
	*(*int32)(unsafe.Add(a, uint32(b))) = aw | bP<<15
	b9 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b+56))) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b+72))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b+80))) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b+88))) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b+96))) = ce
	if p != 0 {
		goto T
	}
U:
	m.StepsLeft = c
	return b
T:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bR&-32768 | aw
	goto U
}
func Fn7977(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ce, cf, cg, ch, ci, C, cj, ck, cl, cm, c, a6, a7, a8, cn int32
	var co, cp, cq, cr, cs, ct, ac, cu, cv, a9, ad, D, ba, bb, cw, ae int32
	var cx, bc, bd, af, ag, d, n, cy, be, ah, cz, bf, ai, g, h, E int32
	var cA, aj, cB, bg, ak, al, bh, cC, o, cD, cE, F, cF, cG, am, cH int32
	var bi, an, ao, bj, cI, p, cJ, cK, G, cL, cM, ap, cN, bk, aq, ar int32
	var bl, cO, q, cP, cQ, H, cR, bm, as, cS, bn, at, i, I, cT, au int32
	var cU, bo, av, aw, bp, cV, r, cW, cX, J, cY, cZ, ax, c0, bq, ay int32
	var az, br, c1, s, c2, c3, K, c4, bs, L, c5, aA, c6, bt, aB, aC int32
	var bu, c7, t, c8, c9, N, da, db, aD, dc, bv, aE, aF, bw, dd, u int32
	var de, df, O, dg, bx, dh, by, aG, P, di, bz, v, bA, dj, dk, f int32
	var dl, bB, dm, dn, bC, bD, bE, do, aH, bF, j, dp, dq, aI, dr, bG int32
	var aJ, aK, bH, ds, w, dt, du, Q, dv, bI, bJ, e, bK, bL, bM, aL int32
	var bN, bO, k, R, dw, aM, dx, bP, aN, aO, bQ, dy, x, dz, dA, S int32
	var dB, dC, aP, dD, bR, aQ, aR, bS, dE, y, dF, dG, T, dH, dI, aS int32
	var bT, dJ, aT, dK, bU, aU, aV, bV, dL, z, dM, dN, U, dO, V, dP int32
	var aW, dQ, bW, W, dR, aX, dS, bX, bY, X, dT, aY, dU, bZ, aZ, a0 int32
	var b0, dV, A, dW, dX, Y, dY, b1, dZ, a1, d0, b2, a2, a3, b3, d1 int32
	var B, d2, d3, Z, d4, a4, b4, d5, d6, d7, d8, d9, ea, eb, b5, ec int32
	var ed, a5, aa, ee, ef, eg, eh, ei, ej, ek, b6, el, em, b7, en, b8 int32
	var eo, ep, eq, er, es, et, eu, ev, b9, ew, ex, ey, ca, ez, eA, cb int32
	var cc, cd, eB, eC, eD, eE, eF, eG, ab, eH, eI, eJ int32
	l = 0
	ce = m.G1
	if ce == 2 {
		goto C
	}
	c = l0
	a6 = l
	a7 = l
	a8 = l
D:
	cn = m.G1
	if cn == 2 {
		goto E
	}
	ac = l
F:
	cu = m.G1
	if cu == 0 {
		goto G
	}
	af = a6
	ag = a7
	d = l
	n = a8
H:
	cy = m.G1
	if cy == 0 {
		goto I
	}
	aG = af
	P = ag
J:
	di = m.G1
	if P != 0 {
		goto K
	}
	bz = 1
L:
	if bz != 0 {
		goto M
	}
	bD = aG
	bE = P
N:
	do = m.G1
	if do == 0 {
		goto O
	}
	a4 = bD
	b4 = bE
P:
	d5 = m.G1
	if d5 == 0 {
		goto Q
	}
R:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(ac == 1) != 0 {
		goto S
	}
T:
	eA = m.G1
	if eA == 0 {
		goto U
	}
	m.StepsLeft = b
	return
C:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(C)))
	ck = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = cj
	a6 = cm
	a7 = ck
	a8 = cl
	goto D
B:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = cd
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = c
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = n
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 16
	m.StepsLeft = b
	return
E:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	ac = ct
	goto F
G:
	cv = m.G0
	a9 = cv - 16
	m.G0 = a9
	ad = *(*int32)(unsafe.Add(a, uint32(c+204)))
	if ad != 0 {
		goto V
	}
W:
	D = *(*int32)(unsafe.Add(a, uint32(c+212)))
	ba = 0
	bb = base.B2i32(D == ba)
	if bb == ba {
		goto X
	}
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(c+276)))
	af = base.B2i32(bd == 0)
	ag = bb
	d = bd
	n = a9
	goto H
V:
	m.StepsLeft = b - 1
	Fn7377(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5708(m, ad)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	cw = *(*int32)(unsafe.Add(a, uint32(D+20)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if 5 <= uint32(ae) {
		goto Z
	}
	bc = 0
aa:
	m.StepsLeft = b - 1
	Fn5805(m, cw, int32(int64(bc)+int64(int32(12)<<(uint(ae)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5805(m, D, 24)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	cx = *(*int32)(unsafe.Add(a, uint32(ae<<3)+uint32(_consts[81])))
	bc = cx << 2
	goto aa
I:
	if af == 0 {
		goto ab
	}
ac:
	bx = *(*int32)(unsafe.Add(a, uint32(c+124)))
	if bx != 0 {
		goto ad
	}
ae:
	by = *(*int32)(unsafe.Add(a, uint32(c+128)))
	aG = by
	P = base.B2i32(by == 0)
	goto J
ab:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	switch be - 1 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
	default:
		a4 = be
		b4 = ag
		goto P
	}
a:
	L = *(*int32)(unsafe.Add(a, uint32(d+4)))
	c5 = m.G0
	aA = c5 - 16
	m.G0 = aA
	if L == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[53]))
	if c6 != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn12697(m, L)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = aA + 16
	db = m.G0
	aD = db - 16
	m.G0 = aD
	if d == 0 {
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, _consts[53]))
	if dc != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn12697(m, d)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = aD + 16
	goto ac
ag:
	as = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cS = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bn = as + cS<<2
	if uint32(bn) <= uint32(as) {
		goto a
	}
	at = as
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	if i != 0 {
		goto ak
	}
al:
	bs = at + 4
	if uint32(bs) < uint32(bn) {
		at = bs
		goto aj
	}
	goto a
af:
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bf = ah + cz<<2
	if uint32(bf) <= uint32(ah) {
		goto a
	}
	ai = ah
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(ai)))
	if g != 0 {
		goto an
	}
ao:
	bm = ai + 4
	if uint32(bm) < uint32(bf) {
		ai = bm
		goto am
	}
	goto a
an:
	h = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if h != 0 {
		goto ap
	}
aq:
	cM = m.G0
	ap = cM - 16
	m.G0 = ap
	if g == 0 {
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, _consts[53]))
	if cN != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn12697(m, g)
	a = m.M
	b = m.StepsLeft
q:
	m.G0 = ap + 16
	goto ao
ap:
	E = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cA = m.G0
	aj = cA - 16
	m.G0 = aj
	if E == 0 {
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, _consts[53]))
	if cB != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn12697(m, E)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = aj + 16
	cG = m.G0
	am = cG - 16
	m.G0 = am
	if h == 0 {
		goto s
	}
	cH = *(*int32)(unsafe.Add(a, _consts[53]))
	if cH != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn12697(m, h)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = am + 16
	goto aq
as:
	bg = *(*int32)(unsafe.Add(a, _consts[44]))
	if bg == 0 {
		goto au
	}
	o = bg
av:
	if o == 0 {
		F = o
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, _consts[58]))
	if cD != 0 {
		F = o
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o+328)))
	m.StepsLeft = b - 1
	Fn5705(m, cE, E)
	a = m.M
	b = m.StepsLeft
	goto r
b:
	m.StepsLeft = b - 1
	cF = Fn5587(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, cF, E)
	a = m.M
	b = m.StepsLeft
	goto r
au:
	m.StepsLeft = b - 1
	ak = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ak
	al = 0
	if ak == al {
		F = al
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if bh == 0 {
		F = al
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	o = cC
	goto av
at:
	bi = *(*int32)(unsafe.Add(a, _consts[44]))
	if bi == 0 {
		goto aw
	}
	p = bi
ax:
	if p == 0 {
		G = p
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[58]))
	if cJ != 0 {
		G = p
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(p+328)))
	m.StepsLeft = b - 1
	Fn5705(m, cK, h)
	a = m.M
	b = m.StepsLeft
	goto s
c:
	m.StepsLeft = b - 1
	cL = Fn5587(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, cL, h)
	a = m.M
	b = m.StepsLeft
	goto s
aw:
	m.StepsLeft = b - 1
	an = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = an
	ao = 0
	if an == ao {
		G = ao
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if bj == 0 {
		G = ao
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	p = cI
	goto ax
ar:
	bk = *(*int32)(unsafe.Add(a, _consts[44]))
	if bk == 0 {
		goto ay
	}
	q = bk
az:
	if q == 0 {
		H = q
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, _consts[58]))
	if cP != 0 {
		H = q
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn5705(m, cQ, g)
	a = m.M
	b = m.StepsLeft
	goto q
d:
	m.StepsLeft = b - 1
	cR = Fn5587(m, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, cR, g)
	a = m.M
	b = m.StepsLeft
	goto q
ay:
	m.StepsLeft = b - 1
	aq = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aq
	ar = 0
	if aq == ar {
		H = ar
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	if bl == 0 {
		H = ar
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	q = cO
	goto az
ak:
	I = *(*int32)(unsafe.Add(a, uint32(i+12)))
	cT = m.G0
	au = cT - 16
	m.G0 = au
	if I == 0 {
		goto t
	}
	cU = *(*int32)(unsafe.Add(a, _consts[53]))
	if cU != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn12697(m, I)
	a = m.M
	b = m.StepsLeft
t:
	m.G0 = au + 16
	cZ = m.G0
	ax = cZ - 16
	m.G0 = ax
	if i == 0 {
		goto u
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[53]))
	if c0 != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn12697(m, i)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = ax + 16
	goto al
aA:
	bo = *(*int32)(unsafe.Add(a, _consts[44]))
	if bo == 0 {
		goto aC
	}
	r = bo
aD:
	if r == 0 {
		J = r
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, _consts[58]))
	if cW != 0 {
		J = r
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(r+328)))
	m.StepsLeft = b - 1
	Fn5705(m, cX, I)
	a = m.M
	b = m.StepsLeft
	goto t
e:
	m.StepsLeft = b - 1
	cY = Fn5587(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, cY, I)
	a = m.M
	b = m.StepsLeft
	goto t
aC:
	m.StepsLeft = b - 1
	av = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = av
	aw = 0
	if av == aw {
		J = aw
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if bp == 0 {
		J = aw
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	r = cV
	goto aD
aB:
	bq = *(*int32)(unsafe.Add(a, _consts[44]))
	if bq == 0 {
		goto aE
	}
	s = bq
aF:
	if s == 0 {
		K = s
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[58]))
	if c2 != 0 {
		K = s
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s+328)))
	m.StepsLeft = b - 1
	Fn5705(m, c3, i)
	a = m.M
	b = m.StepsLeft
	goto u
f:
	m.StepsLeft = b - 1
	c4 = Fn5587(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, c4, i)
	a = m.M
	b = m.StepsLeft
	goto u
aE:
	m.StepsLeft = b - 1
	ay = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ay
	az = 0
	if ay == az {
		K = az
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if br == 0 {
		K = az
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(br+12)))
	s = c1
	goto aF
ah:
	bt = *(*int32)(unsafe.Add(a, _consts[44]))
	if bt == 0 {
		goto aG
	}
	t = bt
aH:
	if t == 0 {
		N = t
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[58]))
	if c8 != 0 {
		N = t
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(t+328)))
	m.StepsLeft = b - 1
	Fn5705(m, c9, L)
	a = m.M
	b = m.StepsLeft
	goto o
g:
	m.StepsLeft = b - 1
	da = Fn5587(m, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, da, L)
	a = m.M
	b = m.StepsLeft
	goto o
aG:
	m.StepsLeft = b - 1
	aB = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aB
	aC = 0
	if aB == aC {
		N = aC
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	if bu == 0 {
		N = aC
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	t = c7
	goto aH
ai:
	bv = *(*int32)(unsafe.Add(a, _consts[44]))
	if bv == 0 {
		goto aI
	}
	u = bv
aJ:
	if u == 0 {
		O = u
		goto h
	}
	de = *(*int32)(unsafe.Add(a, _consts[58]))
	if de != 0 {
		O = u
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(u+328)))
	m.StepsLeft = b - 1
	Fn5705(m, df, d)
	a = m.M
	b = m.StepsLeft
	goto p
h:
	m.StepsLeft = b - 1
	dg = Fn5587(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, dg, d)
	a = m.M
	b = m.StepsLeft
	goto p
aI:
	m.StepsLeft = b - 1
	aE = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aE
	aF = 0
	if aE == aF {
		O = aF
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	if bw == 0 {
		O = aF
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	u = dd
	goto aJ
ad:
	dh = *(*int32)(unsafe.Add(a, uint32(c+108)))
	m.StepsLeft = b - 1
	Fn5805(m, bx, dh)
	a = m.M
	b = m.StepsLeft
	goto ae
K:
	bz = di
	goto L
M:
	v = aG
	bA = P
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if dj == 0 {
		goto aL
	}
	f = bA
aM:
	dl = m.G1
	bB = 0
	if base.B2i32(dl == bB)|base.B2i32(ac == bB) != 0 {
		goto aN
	}
aO:
	dn = m.G1
	if dn == 0 {
		goto aP
	}
	bC = v
aQ:
	bD = bC
	bE = f
	goto N
aL:
	dk = *(*int32)(unsafe.Add(a, uint32(v+12)))
	f = dk
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn7935(m, c, v)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		cb = v
		cc = f
		cd = 0
		goto B
	}
	goto aO
aP:
	if f != 0 {
		v = f
		bA = f
		goto aK
	}
	bC = f
	goto aQ
O:
	aH = c + 160
	bF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bF != 0 {
		goto aR
	}
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if bJ != 0 {
		goto aT
	}
aU:
	V = *(*int32)(unsafe.Add(a, uint32(c+132)))
	if V != 0 {
		goto aV
	}
aW:
	W = *(*int32)(unsafe.Add(a, uint32(c+164)))
	if 2 <= uint32(W) {
		goto aX
	}
aY:
	bY = c + 8
	X = *(*int32)(unsafe.Add(a, uint32(bY)))
	dT = m.G0
	aY = dT - 16
	m.G0 = aY
	if X == 0 {
		goto v
	}
	dU = *(*int32)(unsafe.Add(a, _consts[53]))
	if dU != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn12697(m, X)
	a = m.M
	b = m.StepsLeft
v:
	m.G0 = aY + 16
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(bY))) = b1
	dZ = m.G0
	a1 = dZ - 16
	m.G0 = a1
	if c == b1 {
		goto w
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[53]))
	if d0 != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn12697(m, c)
	a = m.M
	b = m.StepsLeft
w:
	m.G0 = a1 + 16
	m.G0 = n + 16
	m.StepsLeft = b
	return
aR:
	j = bF
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = dp
	dq = m.G0
	aI = dq - 16
	m.G0 = aI
	if j == 0 {
		goto x
	}
	dr = *(*int32)(unsafe.Add(a, _consts[53]))
	if dr != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn12697(m, j)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = aI + 16
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bI != 0 {
		j = bI
		goto a1
	}
	goto aS
a2:
	bG = *(*int32)(unsafe.Add(a, _consts[44]))
	if bG == 0 {
		goto a3
	}
	w = bG
a4:
	if w == 0 {
		Q = w
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, _consts[58]))
	if dt != 0 {
		Q = w
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(w+328)))
	m.StepsLeft = b - 1
	Fn5705(m, du, j)
	a = m.M
	b = m.StepsLeft
	goto x
i:
	m.StepsLeft = b - 1
	dv = Fn5587(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, dv, j)
	a = m.M
	b = m.StepsLeft
	goto x
a3:
	m.StepsLeft = b - 1
	aJ = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = aJ
	aK = 0
	if aJ == aK {
		Q = aK
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	if bH == 0 {
		Q = aK
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	w = ds
	goto a4
aT:
	e = bJ
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	bL = e + 8
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 0 < bM {
		goto a6
	}
a7:
	dJ = m.G0
	aT = dJ - 16
	m.G0 = aT
	if e == 0 {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, _consts[53]))
	if dK != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn12697(m, e)
	a = m.M
	b = m.StepsLeft
y:
	m.G0 = aT + 16
	if bK != 0 {
		e = bK
		goto a5
	}
	goto aU
a6:
	aL = e + 12
	bN = bM
	bO = 0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(aL)))
	if k != 0 {
		goto ba
	}
	aS = bN
bb:
	bT = bO + 1
	if bT < aS {
		aL = aL + 4
		bN = aS
		bO = bT
		goto a9
	}
	goto a7
ba:
	R = *(*int32)(unsafe.Add(a, uint32(k+12)))
	dw = m.G0
	aM = dw - 16
	m.G0 = aM
	if R == 0 {
		goto z
	}
	dx = *(*int32)(unsafe.Add(a, _consts[53]))
	if dx != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn12697(m, R)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = aM + 16
	dC = m.G0
	aP = dC - 16
	m.G0 = aP
	if k == 0 {
		goto A
	}
	dD = *(*int32)(unsafe.Add(a, _consts[53]))
	if dD != 0 {
		goto bd
	}
	m.StepsLeft = b - 1
	Fn12697(m, k)
	a = m.M
	b = m.StepsLeft
A:
	m.G0 = aP + 16
	dI = *(*int32)(unsafe.Add(a, uint32(bL)))
	aS = dI
	goto bb
bc:
	bP = *(*int32)(unsafe.Add(a, _consts[44]))
	if bP == 0 {
		goto be
	}
	x = bP
bf:
	if x == 0 {
		S = x
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, _consts[58]))
	if dz != 0 {
		S = x
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(x+328)))
	m.StepsLeft = b - 1
	Fn5705(m, dA, R)
	a = m.M
	b = m.StepsLeft
	goto z
j:
	m.StepsLeft = b - 1
	dB = Fn5587(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, dB, R)
	a = m.M
	b = m.StepsLeft
	goto z
be:
	m.StepsLeft = b - 1
	aN = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aN
	aO = 0
	if aN == aO {
		S = aO
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	if bQ == 0 {
		S = aO
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	x = dy
	goto bf
bd:
	bR = *(*int32)(unsafe.Add(a, _consts[44]))
	if bR == 0 {
		goto bg
	}
	y = bR
bh:
	if y == 0 {
		T = y
		goto k
	}
	dF = *(*int32)(unsafe.Add(a, _consts[58]))
	if dF != 0 {
		T = y
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(y+328)))
	m.StepsLeft = b - 1
	Fn5705(m, dG, k)
	a = m.M
	b = m.StepsLeft
	goto A
k:
	m.StepsLeft = b - 1
	dH = Fn5587(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, dH, k)
	a = m.M
	b = m.StepsLeft
	goto A
bg:
	m.StepsLeft = b - 1
	aQ = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aQ
	aR = 0
	if aQ == aR {
		T = aR
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if bS == 0 {
		T = aR
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	y = dE
	goto bh
a8:
	bU = *(*int32)(unsafe.Add(a, _consts[44]))
	if bU == 0 {
		goto bi
	}
	z = bU
bj:
	if z == 0 {
		U = z
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, _consts[58]))
	if dM != 0 {
		U = z
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(z+328)))
	m.StepsLeft = b - 1
	Fn5705(m, dN, e)
	a = m.M
	b = m.StepsLeft
	goto y
l:
	m.StepsLeft = b - 1
	dO = Fn5587(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, dO, e)
	a = m.M
	b = m.StepsLeft
	goto y
bi:
	m.StepsLeft = b - 1
	aU = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = aU
	aV = 0
	if aU == aV {
		U = aV
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	if bV == 0 {
		U = aV
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	z = dL
	goto bj
aV:
	dP = *(*int32)(unsafe.Add(a, uint32(V+20)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 5 <= uint32(aW) {
		goto bk
	}
	bW = 0
bl:
	m.StepsLeft = b - 1
	Fn5805(m, dP, int32(int64(bW)+int64(int32(12)<<(uint(aW)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5805(m, V, 24)
	a = m.M
	b = m.StepsLeft
	goto aW
bk:
	dQ = *(*int32)(unsafe.Add(a, uint32(aW<<3)+uint32(_consts[81])))
	bW = dQ << 2
	goto bl
aX:
	dR = *(*int32)(unsafe.Add(a, uint32(W+20)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if 5 <= uint32(aX) {
		goto bm
	}
	bX = 0
bn:
	m.StepsLeft = b - 1
	Fn5805(m, dR, int32(int64(bX)+int64(int32(12)<<(uint(aX)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5805(m, W, 24)
	a = m.M
	b = m.StepsLeft
	goto aY
bm:
	dS = *(*int32)(unsafe.Add(a, uint32(aX<<3)+uint32(_consts[81])))
	bX = dS << 2
	goto bn
aZ:
	bZ = *(*int32)(unsafe.Add(a, _consts[44]))
	if bZ == 0 {
		goto bo
	}
	A = bZ
bp:
	if A == 0 {
		Y = A
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, _consts[58]))
	if dW != 0 {
		Y = A
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(A+328)))
	m.StepsLeft = b - 1
	Fn5705(m, dX, X)
	a = m.M
	b = m.StepsLeft
	goto v
m:
	m.StepsLeft = b - 1
	dY = Fn5587(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, dY, X)
	a = m.M
	b = m.StepsLeft
	goto v
bo:
	m.StepsLeft = b - 1
	aZ = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = aZ
	a0 = 0
	if aZ == a0 {
		Y = a0
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	if b0 == 0 {
		Y = a0
		goto m
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	A = dV
	goto bp
a0:
	b2 = *(*int32)(unsafe.Add(a, _consts[44]))
	if b2 == 0 {
		goto bq
	}
	B = b2
br:
	if B == 0 {
		Z = B
		goto n
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[58]))
	if d2 != 0 {
		Z = B
		goto n
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(B+328)))
	m.StepsLeft = b - 1
	Fn5705(m, d3, c)
	a = m.M
	b = m.StepsLeft
	goto w
n:
	m.StepsLeft = b - 1
	d4 = Fn5587(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, d4, c)
	a = m.M
	b = m.StepsLeft
	goto w
bq:
	m.StepsLeft = b - 1
	a2 = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = a2
	a3 = 0
	if a2 == a3 {
		Z = a3
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	if b3 == 0 {
		Z = a3
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	B = d1
	goto br
Q:
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	goto R
S:
	d7 = m.G1
	if d7 == 2 {
		goto bs
	}
	a5 = 25296627
	aa = n
bt:
	ee = m.G1
	if ee == 2 {
		goto bu
	}
	b6 = 0
bv:
	el = m.G1
	if el == 0 {
		goto bw
	}
bx:
	en = m.G1
	b8 = 0
	if base.B2i32(en == b8)|base.B2i32(b6 == b8) != 0 {
		goto by
	}
bz:
	ep = m.G1
	if ep == 0 {
		goto bA
	}
bB:
	ca = 1
	ez = m.G1
	if ez == ca {
		cb = a4
		cc = b4
		cd = ca
		goto B
	}
	goto T
bs:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 8
	eb = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(b5)))
	ed = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	a5 = ec
	aa = ed
	goto bt
bC:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = a5
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = aa
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 8
	goto bB
bu:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	b6 = ek
	goto bv
bw:
	em = m.G0
	b7 = em - 16
	m.G0 = b7
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = aa
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5069(m, a5, aa)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto bC
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7997(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var b, I, Y, o, j, A, Z, p, B, aT, aU, aV, aW, aX, aY, aZ int32
	var k, a0, a1, aa, a2, C, q, a3, ab, J, a4, ac, a5, a6, a7, D int32
	var a8, K, L, N, ad, a9, e, O, i, l, n, ba, P, bb, bc, f int32
	var bd, E, be, ae, bf, bg, r, bh, af, ag, F, Q, bi, R, ah, bj int32
	var S, T, U, bk, bl, ai, aj, ak, al, am, an, bm, ao, ap, G, V int32
	var s, aq, ar, as, bn, at, au, bo, W, av, aw, ax, ay, az, bp, bq int32
	var br, bs, bt, bu, bv, aA, bw, bx, X, H, by, bz, bA, bB, bC, bD int32
	var bE, aB, bF, bG, aC, bH, aD, bI, bJ, bK, bL, bM, bN, bO, bP, aE int32
	var bQ, bR, bS, bT, bU, t, u, v, w, x, y, z, bV, bW, bX, bY int32
	var bZ, b0, g, b1, b2, b3 int32
	h = 0
	aF = m.G1
	if aF == 2 {
		goto c
	}
	b = l0
	I = l1
	Y = h
	o = h
	j = h
	A = h
	Z = h
	p = h
	B = h
d:
	aT = m.G1
	if aT == 2 {
		goto e
	}
	k = h
f:
	a0 = m.G1
	if a0 == 0 {
		goto g
	}
	C = Y
	q = Z
h:
	a3 = m.G1
	if C != 0 {
		goto i
	}
	ab = 1
j:
	J = 0
	a4 = m.G1
	if base.B2i32(a4 == J)|base.B2i32(k == J) != 0 {
		goto k
	}
	ac = J
l:
	if ac != 0 {
		goto m
	}
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	D = C
p:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	e = D
	O = o
	i = A
	l = p
	n = B
r:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	f = O
t:
	bd = m.G1
	if bd != 0 {
		goto u
	}
	E = e + 1
v:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	r = E
x:
	bh = m.G1
	if bh == 0 {
		goto y
	}
	S = e
	T = r
	U = i
z:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	ai = S
	aj = f
	ak = T
	al = U
	am = l
	an = n
C:
	bm = m.G1
	if bm == 0 {
		goto D
	}
	W = ai
	av = aj
	aw = ak
	ax = al
	ay = am
	az = an
E:
	bp = m.G1
	if bp == 0 {
		goto F
	}
G:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(k == 4) != 0 {
		goto H
	}
I:
	bU = m.G1
	if bU == 0 {
		goto J
	}
	m.StepsLeft = c
	return
c:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 36
	aJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aK
	I = aS
	Y = aL
	o = aM
	j = aN
	A = aO
	Z = aP
	p = aQ
	B = aR
	goto d
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = z
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 36
	m.StepsLeft = c
	return
e:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	k = aZ
	goto f
g:
	a1 = m.G0
	aa = a1 - 16
	m.G0 = aa
	a2 = *(*int32)(unsafe.Add(a, uint32(b+184)))
	C = base.B2i32(a2 == 0)
	q = aa
	goto h
i:
	ab = a3
	goto j
k:
	ac = ab
	goto l
m:
	m.StepsLeft = c - 1
	Fn7764(m, b, 321, 9356)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		t = C
		u = o
		v = j
		w = A
		x = p
		y = B
		z = 0
		goto a
	}
	goto n
o:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+256))))
	D = base.B2i32(a7&32 == 0)
	goto p
q:
	if D != 0 {
		ai = D
		aj = o
		ak = j
		al = A
		am = p
		an = B
		goto C
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+44)))
	L = *(*int32)(unsafe.Add(a, uint32(b+48)))
	N = K - L
	if N < 0 {
		W = N
		av = o
		aw = j
		ax = L
		ay = p
		az = K
		goto E
	}
	ad = b + 156
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	e = N
	O = ad
	i = L
	l = a9
	n = K
	goto r
s:
	P = 1
	m.StepsLeft = c - 1
	bb = Fn5619(m, P, 16)
	a = m.M
	c = m.StepsLeft
	bc = m.G1
	if bc == P {
		t = e
		u = O
		v = j
		w = i
		x = l
		y = n
		z = P
		goto a
	}
	f = bb
	goto t
u:
	E = j
	goto v
w:
	ae = 1
	m.StepsLeft = c - 1
	bf = Fn5619(m, E, ae)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == ae {
		t = e
		u = f
		v = E
		w = i
		x = l
		y = n
		z = 2
		goto a
	}
	r = bf
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	if i == 0 {
		goto b
	}
	if i == n {
		goto b
	}
	if e == 0 {
		goto b
	}
	base.MemoryCopy(m, r, i, e)
b:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	ag = 4
	F = *(*int32)(unsafe.Add(a, uint32(b+ag)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(F))) = Q
	bi = *(*int32)(unsafe.Add(a, uint32(b+48)))
	R = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(F+ag))) = bi - R
	*(*int32)(unsafe.Add(a, uint32(F+8))) = Q
	ah = F + 12
	bj = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bj - R
	S = ah
	T = R
	U = Q
	goto z
A:
	m.StepsLeft = c - 1
	Fn7993(m, b, f, 357, I)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		t = S
		u = f
		v = T
		w = U
		x = l
		y = n
		z = 3
		goto a
	}
	goto B
D:
	ao = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ao
	ap = 4
	G = *(*int32)(unsafe.Add(a, uint32(b+ap)))
	V = 8
	s = *(*int32)(unsafe.Add(a, uint32(b+V)))
	aq = 12
	ar = *(*int32)(unsafe.Add(a, uint32(s+aq)))
	*(*int32)(unsafe.Add(a, uint32(G+V))) = ar
	*(*int32)(unsafe.Add(a, uint32(G))) = ar
	as = 16
	bn = *(*int32)(unsafe.Add(a, uint32(s+as)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s+20))))
	au = *(*int32)(unsafe.Add(a, uint32(s+V)))
	*(*int32)(unsafe.Add(a, uint32(G+aq))) = bn + (at + au)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(s+21))))
	*(*int32)(unsafe.Add(a, uint32(G+ap))) = au - (at + int32(uint32(bo)>>5)&1) - 2
	m.G0 = q + as
	m.StepsLeft = c
	return
F:
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	goto G
H:
	br = m.G1
	if br == 2 {
		goto K
	}
	X = 25284569
	H = q
L:
	by = m.G1
	if by == 2 {
		goto M
	}
	aB = 0
N:
	bF = m.G1
	if bF == 0 {
		goto O
	}
P:
	bH = m.G1
	aD = 0
	if base.B2i32(bH == aD)|base.B2i32(aB == aD) != 0 {
		goto Q
	}
R:
	bJ = m.G1
	if bJ == 0 {
		goto S
	}
T:
	bT = m.G1
	if bT == 1 {
		t = W
		u = av
		v = aw
		w = ax
		x = ay
		y = az
		z = 4
		goto a
	}
	goto I
K:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(aA)))
	bx = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	X = bw
	H = bx
	goto L
U:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = X
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = H
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	goto T
M:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aB = bE
	goto N
O:
	bG = m.G0
	aC = bG - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = H
	goto P
Q:
	m.StepsLeft = c - 1
	Fn5069(m, X, H)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto U
	}
	goto R
S:
	m.StepsLeft = c - 1
	Fn5072(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8015(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bu, bv, bw, bx, by, e, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var c, v, aA, aB, aC, w, aD, aE, n, bI, bJ, bK, bL, bM, bN, bO int32
	var o, bP, bQ, aF, bR, aG, bS, bT, p, x, q, y, r, bU, aH, bV int32
	var bW, j, bX, z, bY, bZ, aI, ac, b0, k, b1, b2, b3, b4, b5, f int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, d, s, ad, A, ae, aJ, aK int32
	var aL, af, cf, cg, ch, ci, cj, ck, cl, ag, cm, cn, aM, co, cp, cq int32
	var aN, aO, cr, cs, B, C, ah, ai, ct, aP, cu, cv, aQ, cw, aR, cx int32
	var cy, aS, cz, cA, cB, D, aj, ak, al, cC, cD, aT, cE, aU, cF, aV int32
	var aW, aX, aY, aZ, cG, cH, cI, cJ, cK, cL, g, cM, cN, cO, a0, cP int32
	var cQ, l, cR, am, a1, a2, cS, cT, a3, a4, E, F, t, G, cU, a5 int32
	var cV, H, I, cW, cX, cY, cZ, c0, c1, an, c2, c3, c4, J, ao, ap int32
	var c5, c6, c7, c8, c9, da, db, dc, a6, a7, dd, de, a8, df, dg, dh int32
	var di, dj, dk, dl, aq, dm, dn, do, a9, dp, ar, dq, ba, bb, dr, bc int32
	var as, bd, ds, be, bf, dt, at, bg, K, L, u, au, av, du, bh, N int32
	var bi, dv, O, P, Q, dw, dx, dy, dz, dA, dB, aw, dC, dD, dE, R int32
	var ax, ay, dF, dG, dH, dI, dJ, dK, dL, dM, bj, bk, dN, dO, bl, dP int32
	var dQ, dR, dS, dT, dU, dV, az, dW, dX, dY, bm, dZ, S, d0, d1, d2 int32
	var bn, bo, bp, d3, d4, bq, br, bs, bt, d5, T, d6, U, V, W, X int32
	var Y, Z, aa, ab, d7, d8, d9, ea, eb, ec, h, ed, ee, ef int32
	i = 0
	bu = m.G1
	if bu == 2 {
		goto g
	}
	c = l0
	v = l1
	aA = i
	aB = i
	aC = i
	w = i
	aD = i
	aE = i
	n = i
h:
	bI = m.G1
	if bI == 2 {
		goto i
	}
	o = i
j:
	bP = m.G1
	if bP == 0 {
		goto k
	}
	p = aA
	x = aB
	q = aC
	y = aD
	r = aE
l:
	bU = m.G1
	aH = 0
	if base.B2i32(bU == aH)|base.B2i32(o == aH) != 0 {
		goto m
	}
	j = y
n:
	bX = m.G1
	if bX != 0 {
		goto o
	}
	z = base.B2i32(0 < j)
p:
	bY = m.G1
	if bY == 0 {
		goto q
	}
	ac = v
r:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	cQ = m.G1
	if cQ == 0 {
		goto u
	}
	l = ac
v:
	cR = m.G1
	if cR == 0 {
		goto w
	}
	E = p
	F = z
	t = q
	G = w
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	H = E
	I = F
z:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	ar = H
B:
	dq = m.G1
	if dq == 0 {
		goto C
	}
D:
	ba = ar
	bb = I
E:
	dr = m.G1
	if dr == 0 {
		goto F
	}
	K = ba
	L = bb
	u = t
	au = G
	av = n
G:
	du = m.G1
	if du == 0 {
		goto H
	}
	O = K
	P = L
	Q = au
I:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	S = O
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	bn = S
	bo = P
	bp = Q
M:
	d3 = m.G1
	if d3 == 0 {
		goto N
	}
	bq = bn
O:
	br = bq
	bs = bo
	bt = bp
P:
	d5 = m.G1
	if d5 == 0 {
		goto Q
	}
R:
	T = l
b:
	d6 = m.G1
	if d6 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 36
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bz
	v = bH
	aA = bA
	aB = bB
	aC = bC
	w = bD
	aD = bE
	aE = bF
	n = bG
	goto h
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ab
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aa
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 36
	m.StepsLeft = b
	return 0
i:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	o = bO
	goto j
k:
	bQ = m.G0
	aF = bQ - 16
	m.G0 = aF
	bR = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aG = c + 156
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	bT = *(*int32)(unsafe.Add(a, uint32(c+40)))
	p = aG
	x = bT - 1
	q = bR
	y = bS
	r = aF
	goto l
m:
	m.StepsLeft = b - 1
	bV = Fn4610(m, x, q, y)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		U = v
		V = p
		W = x
		X = q
		Y = w
		Z = y
		aa = n
		ab = 0
		goto a
	}
	j = bV
	goto n
o:
	z = x
	goto p
q:
	if z != 0 {
		l = v
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	ac = aI
	goto r
s:
	k = 0
	b1 = m.G1
	if b1 == 2 {
		goto T
	}
	d = c
	s = k
	ad = 25352749
	A = r
	ae = k
	aJ = k
	aK = k
	aL = k
	af = k
U:
	cf = m.G1
	if cf == 2 {
		goto V
	}
	ag = k
W:
	cm = m.G1
	if cm == 0 {
		goto X
	}
	B = s
	C = aJ
	ah = aK
	ai = aL
Y:
	ct = m.G1
	aP = 0
	if base.B2i32(ct == aP)|base.B2i32(ag == aP) != 0 {
		goto Z
	}
	aQ = B
aa:
	cw = m.G1
	if cw == 0 {
		goto ab
	}
	D = d
	aj = aQ
	ak = ae
	al = af
ac:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ag == 1) != 0 {
		goto ad
	}
	aU = D
ae:
	cF = m.G1
	if cF == 0 {
		goto af
	}
c:
	a0 = 1
	cP = m.G1
	if cP == a0 {
		U = ac
		V = p
		W = z
		X = q
		Y = w
		Z = j
		aa = n
		ab = a0
		goto a
	}
	goto t
T:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 36
	b5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = b6
	s = ce
	ad = b7
	A = b8
	ae = b9
	aJ = ca
	aK = cb
	aL = cc
	af = cd
	goto U
d:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aZ
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aY
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 36
	goto c
V:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ag = cl
	goto W
X:
	cn = m.G0
	aM = cn - 16
	m.G0 = aM
	if s != 0 {
		goto ag
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d+40)))
	cq = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aN = cp - cq
	aO = d + 144
ah:
	cr = *(*int32)(unsafe.Add(a, uint32(aO)))
	cs = *(*int32)(unsafe.Add(a, uint32(d+180)))
	B = cs
	C = aM
	ah = aN
	ai = cr
	goto Y
ag:
	co = *(*int32)(unsafe.Add(a, uint32(s+12)))
	aN = co
	aO = s + 8
	goto ah
Z:
	m.StepsLeft = b - 1
	cu = Fn6283(m, B)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aV = d
		aW = B
		aX = ae
		aY = af
		aZ = 0
		goto d
	}
	aQ = cu
	goto aa
ab:
	aR = d + 240
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	cy = cx | 4096
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	aS = d + 260
	cz = *(*int32)(unsafe.Add(a, uint32(aS)))
	cA = *(*int32)(unsafe.Add(a, uint32(d+152)))
	cB = *(*int32)(unsafe.Add(a, uint32(d+156)))
	D = cB
	aj = aS
	ak = cz
	al = cA
	goto ac
ad:
	m.StepsLeft = b - 1
	cD = Fn5040(m, ak, al, ai, ah, D, ad, A)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cE = m.G1
	if cE == aT {
		aV = D
		aW = aj
		aX = ak
		aY = al
		aZ = aT
		goto d
	}
	aU = cD
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU
	m.G0 = C + 16
	goto c
u:
	T = -1
	goto b
w:
	am = c + 104
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a1 + 1
	a2 = c + 124
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*uint8)(unsafe.Add(a, uint32(cS+a1))) = uint8(l)
	cT = *(*int32)(unsafe.Add(a, uint32(am)))
	a3 = c + 108
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	E = a3
	F = a4
	t = a2
	G = base.B2i32(cT < a4)
	goto x
y:
	if G != 0 {
		ba = E
		bb = F
		goto E
	}
	a5 = F << 1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	H = cV
	I = a5
	goto z
A:
	cX = m.G1
	if cX == 2 {
		goto ai
	}
	J = H
	ao = I
	ap = 1
aj:
	c5 = m.G1
	c6 = m.G1
	if c6 == 2 {
		goto ak
	}
	a6 = 0
al:
	if base.B2i32(c5 == 0)|base.B2i32(a6 == 0) != 0 {
		goto am
	}
	a8 = J
an:
	df = m.G1
	if df == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dp = m.G1
	if dp == 1 {
		U = l
		V = H
		W = I
		X = t
		Y = G
		Z = j
		aa = n
		ab = 2
		goto a
	}
	ar = a9
	goto B
ai:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(an)))
	c3 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	J = c2
	ao = c3
	ap = c4
	goto aj
ap:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = a7
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = J
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	a9 = 0
	goto e
ak:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	a6 = dc
	goto al
am:
	a7 = 0
	m.StepsLeft = b - 1
	dd = Fn5803(m, J, ao, ap, a7)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto ap
	}
	a8 = dd
	goto an
ao:
	a9 = a8
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	goto D
F:
	bc = 1
	as = j - bc
	bd = c + 40
	ds = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = as + ds
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	if j == bc {
		T = l
		goto b
	}
	bf = c + 104
	dt = *(*int32)(unsafe.Add(a, uint32(bf)))
	at = as + dt
	*(*int32)(unsafe.Add(a, uint32(bf))) = at
	bg = *(*int32)(unsafe.Add(a, uint32(c+108)))
	K = bg
	L = at
	u = as
	au = be
	av = base.B2i32(at < bg)
	goto G
H:
	if av != 0 {
		bn = K
		bo = L
		bp = au
		goto M
	}
	bh = K
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = bh << 1
	if N <= L {
		bh = N
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c+108))) = N
	bi = c + 124
	dv = *(*int32)(unsafe.Add(a, uint32(bi)))
	O = N
	P = bi
	Q = dv
	goto I
J:
	dx = m.G1
	if dx == 2 {
		goto ar
	}
	R = Q
	ax = O
	ay = 1
as:
	dF = m.G1
	dG = m.G1
	if dG == 2 {
		goto at
	}
	bj = 0
au:
	if base.B2i32(dF == 0)|base.B2i32(bj == 0) != 0 {
		goto av
	}
	bl = R
aw:
	dP = m.G1
	if dP == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dZ = m.G1
	if dZ == 1 {
		U = l
		V = O
		W = P
		X = u
		Y = Q
		Z = j
		aa = av
		ab = 3
		goto a
	}
	S = bm
	goto K
ar:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	dD = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	R = dC
	ax = dD
	ay = dE
	goto as
ay:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bk
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(az))) = R
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	bm = 0
	goto f
at:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bj = dM
	goto au
av:
	bk = 0
	m.StepsLeft = b - 1
	dN = Fn5803(m, R, ax, ay, bk)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto ay
	}
	bl = dN
	goto aw
ax:
	bm = bl
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(P))) = S
	d1 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	d2 = *(*int32)(unsafe.Add(a, uint32(c+104)))
	br = S
	bs = d2
	bt = d1
	goto P
N:
	d4 = *(*int32)(unsafe.Add(a, uint32(c+124)))
	bq = d4
	goto O
Q:
	if u == 0 {
		T = l
		goto b
	}
	base.MemoryCopy(m, br+(bs-u), bt-j+1, u)
	goto R
S:
	m.G0 = r + 16
	m.StepsLeft = b
	return T
}
func Fn8066(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aw, ax, ay, az, aA, o, aB, aC, aD, aE, F, f, p, c, aF int32
	var aG, aH, aI, aJ, aK, aL, q, aM, g, G, aN, R, S, i, T, r int32
	var aO, aP, aQ, U, V, W, d, X, s, t, Y, Z, aa, ab, aR, aS int32
	var u, v, w, H, I, J, aT, aU, ac, aV, x, ad, h, aW, e, aX int32
	var ae, af, y, ag, j, k, aY, K, ah, aZ, ai, a0, a1, a2, aj, a3 int32
	var ak, a4, a5, z, a6, a7, al, a8, L, a9, A, am, an, ba, bb, bc int32
	var ao, ap, aq, bd, ar, as, at, be, l, B, C, bf, bg, bh, N, O int32
	var P, Q, bi, bj, bk, bl, bm, bn, D, bo, bp, bq int32
	var E, au, av int64
	n = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	F = l0
	f = l1
	p = n
	c = n
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	q = n
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	x = F
	ad = n
	h = p
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	y = x
	ag = ad
	j = h
	k = c
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
n:
	aZ = m.G1
	ai = 0
	if base.B2i32(aZ == ai)|base.B2i32(q == ai) != 0 {
		goto o
	}
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	z = y
t:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
	L = z
v:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	A = L
	am = j
	an = k
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	ao = A
	ap = am
	aq = an
z:
	bd = m.G1
	if bd == 0 {
		goto A
	}
	ar = ao
	as = ap
	at = aq
B:
	be = m.G1
	if be == 0 {
		goto C
	}
	l = ar
	B = as
	C = at
a:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(q == 2) != 0 {
		goto D
	}
E:
	bh = m.G1
	if bh == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	F = aB
	f = aC
	p = aE
	c = aD
	goto f
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = Q
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(D))) = N
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = O
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
	m.StepsLeft = b
	return 0
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	q = aL
	goto h
i:
	g = F
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if G != 3 {
		goto H
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+20)))
	g = aU
	goto G
I:
	ac = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aV = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	x = ac
	ad = G
	h = base.B2i32(aV != 3821)
	goto j
H:
	switch G {
	case 0:
		goto J
	case 1:
	case 2:
		ao = g
		ap = p
		aq = c
		goto z
	default:
		ar = g
		as = p
		at = c
		goto B
	}
	goto I
J:
	aN = *(*int32)(unsafe.Add(a, uint32(g+12)))
	R = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	S = R + 16
	E = *(*int64)(unsafe.Add(a, uint32(S)))
	i = base.I32_wrap_i64(E)
	au = E & 1
	if au == 0 {
		goto K
	}
	T = R + 17
L:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if r&4 != 0 {
		goto M
	}
	if au == 0 {
		goto N
	}
	U = base.I32_wrap_i64(int64(uint64(E)>>56)) + int32(uint32(i)>>24)
	V = base.I32_wrap_i64(int64(uint64(E)>>32)) & 255
O:
	W = V + (base.B2i32(r&8240 != 0) + U)
P:
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	av = *(*int64)(unsafe.Add(a, uint32(S)))
	d = base.I32_wrap_i64(av)
	if d&1 == 0 {
		goto Q
	}
	Y = int32(uint32(d) >> 24)
	Z = base.I32_wrap_i64(int64(uint64(av)>>32)) & 255
	aa = 0
	if r&16 == aa {
		H = Y
		I = Z
		J = aa
		goto d
	}
	u = Y
	v = Z
	w = int32(uint32(d)>>1) & 127
c:
	H = u
	I = v
	J = base.B2i32(0 < w)
d:
	m.StepsLeft = b
	return J + (H + I)
K:
	T = i
	goto L
M:
	W = -1
	goto P
N:
	aO = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	U = aO + aP
	V = aQ
	goto O
R:
	ab = 0
	if d == -24 {
		u = t
		v = s
		w = ab
		goto c
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if aR&48 == 0 {
		u = t
		v = s
		w = ab
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d+28)))
	u = t
	v = s
	w = aS
	goto c
Q:
	X = 16
	s = *(*int32)(unsafe.Add(a, uint32(d+X)))
	t = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if r&X != 0 {
		goto R
	}
	H = t
	I = s
	J = 0
	goto d
k:
	if h != 0 {
		A = x
		am = h
		an = c
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if e == 0 {
		l = e
		B = h
		C = c
		goto a
	}
	if e&3 != 0 {
		l = e
		B = h
		C = c
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if aX&31 != 12 {
		l = e
		B = h
		C = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+16)))
	af = ae & -2
	y = e
	ag = af
	j = af
	k = ae
	goto l
m:
	K = ag
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 27855712 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if ah != 0 {
		K = ah
		goto S
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5081(m, j, 27855712)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		N = y
		O = j
		P = k
		Q = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aj = y + 20
	if k&1 != 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a3
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	z = a5
	goto t
T:
	ak = aj
	goto U
u:
	m.StepsLeft = b - 1
	a7 = Fn8068(m, z, f)
	a = m.M
	b = m.StepsLeft
	al = 1
	a8 = m.G1
	if a8 == al {
		N = z
		O = j
		P = k
		Q = al
		goto b
	}
	L = a7
	goto v
w:
	m.StepsLeft = b
	return L
y:
	bb = int32(*(*int16)(unsafe.Add(a, uint32(A+18))))
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	bc = int32(*(*int16)(unsafe.Add(a, uint32(A+16))))
	m.StepsLeft = b
	return bc
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	m.StepsLeft = b
	return 1
C:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	m.StepsLeft = b
	return 0
D:
	m.StepsLeft = b - 1
	Fn5082(m, l, 25282084)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		N = l
		O = B
		P = C
		Q = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, a5, a6, a7, a8, a9, r, ba, bb, bc, bd, be, bf, d, s, c int32
	var R, ao, ap, bg, bh, bi, bj, bk, bl, bm, e, bn, bo, S, F, f int32
	var bp, aq, bq, br, g, bs, bt, G, bu, bv, x, bw, ar, bx, by, as int32
	var bz, T, bA, U, bB, at, bC, h, bD, au, bE, av, V, aw, bF, bG int32
	var H, bH, W, bI, bJ, bK, bL, bM, ax, bN, bO, t, ay, bP, bQ, bR int32
	var bS, bT, bU, bV, X, bW, az, I, aA, bX, J, bY, aB, bZ, b0, Y int32
	var b1, y, aC, b2, b3, Z, b4, b5, aD, b6, aE, b7, aF, aG, aH, b8 int32
	var b9, ca, cb, cc, cd, aI, ce, cf, cg, aa, ch, i, ci, aJ, cj, K int32
	var ck, aK, cl, cm, aL, cn, L, aM, aN, z, aO, co, aP, aQ, A, N int32
	var cp, ab, cq, cr, cs, ct, cu, ac, cv, cw, cx, O, ad, ae, cy, cz int32
	var cA, cB, cC, cD, cE, af, cF, aR, cG, cH, ag, cI, aS, cJ, cK, aT int32
	var aU, cL, cM, cN, cO, cP, cQ, ah, cR, cS, cT, cU, cV, u, v, cW int32
	var aV, cX, cY, aW, B, C, cZ, c0, c1, q, c2, D, c3, aX, aY, aZ int32
	var ai, aj, ak, P, al, c4, c5, c6, am, c7, a0, a1, a2, an, c8, c9 int32
	var Q, da, db, dc, a3, a4, dd, j, k, l, n, o, p, de, df, dg int32
	var dh, di, dj, w, dk, dl, dm int32
	E = 0
	a5 = m.G1
	if a5 == 2 {
		goto h
	}
	d = l0
	s = l1
	c = l2
	R = E
	ao = E
	ap = E
i:
	bg = m.G1
	if bg == 2 {
		goto j
	}
	e = E
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	F = ao
	f = ap
m:
	bp = m.G1
	aq = 0
	if base.B2i32(bp == aq)|base.B2i32(e == aq) != 0 {
		goto n
	}
	g = F
o:
	bs = m.G1
	if bs == 0 {
		goto p
	}
	G = R
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	x = G
s:
	bw = m.G1
	if x != 0 {
		goto t
	}
	ar = 1
u:
	if ar != 0 {
		goto v
	}
	U = x
w:
	bB = m.G1
	if bB == 0 {
		goto x
	}
y:
	at = U
z:
	bC = m.G1
	if bC != 0 {
		goto A
	}
	h = base.B2i32(d <= 0)
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	H = s
D:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	i = H
F:
	ci = m.G1
	if ci == 0 {
		goto G
	}
	K = d
H:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	aL = K
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	z = aL
	aO = i
L:
	co = m.G1
	if co == 0 {
		goto M
	}
	aQ = aO
N:
	A = z
	N = aQ
d:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	cV = m.G1
	if cV == 0 {
		goto Q
	}
	u = A
	v = N
b:
	cW = m.G1
	if cW == 0 {
		goto R
	}
	B = u
	C = v
S:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
	q = c
U:
	c2 = m.G1
	if c2 == 0 {
		goto V
	}
	ak = B
	P = q
	al = g
W:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
	am = ak
Y:
	c7 = m.G1
	if c7 == 0 {
		a4 = am
		goto Z
	}
	a0 = am
	a1 = C
	a2 = P
	an = al
aa:
	c8 = m.G1
	if c8 == 0 {
		goto ab
	}
	Q = a0
ac:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
	a3 = Q
ae:
	a4 = a3
Z:
	dd = m.G1
	if dd == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 24
	a9 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(r)+16))
	be = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = ba
	s = bf
	c = bb
	R = bc
	ao = be
	ap = bd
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
	w = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	m.StepsLeft = b
	return 0
j:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	e = bm
	goto k
l:
	bo = m.G0
	S = bo - 16
	m.G0 = S
	F = S + 4
	f = S
	goto m
n:
	m.StepsLeft = b - 1
	bq = Fn8072(m, c, F)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		j = d
		k = s
		l = c
		n = R
		o = F
		p = 0
		goto a
	}
	g = bq
	goto o
p:
	bt = *(*int32)(unsafe.Add(a, _consts[82]))
	G = bt
	goto q
r:
	if G != 0 {
		at = G
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, _consts[83]))
	x = bv
	goto s
t:
	ar = bw
	goto u
v:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 1) != 0 {
		goto ag
	}
	T = x
ah:
	bA = m.G1
	if bA == 0 {
		goto ai
	}
aj:
	U = T
	goto w
ag:
	m.StepsLeft = b - 1
	by = Fn9951(m, 25300750, 6)
	a = m.M
	b = m.StepsLeft
	as = 1
	bz = m.G1
	if bz == as {
		j = d
		k = s
		l = c
		n = x
		o = g
		p = as
		goto a
	}
	T = by
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[83])) = T
	goto aj
x:
	*(*int32)(unsafe.Add(a, _consts[82])) = U
	goto y
A:
	h = at
	goto B
C:
	if h != 0 {
		z = d
		aO = s
		goto L
	}
	au = *(*int32)(unsafe.Add(a, uint32(d<<2+s-4)))
	bE = m.G0
	av = 16
	V = bE - av
	m.G0 = V
	m.StepsLeft = b - 1
	aw = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aw
	bF = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	bG = Fn10785(m, bF)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + av
	if bG == 0 {
		A = d
		N = au
		goto d
	}
	H = au
	goto D
E:
	W = 0
	bI = m.G1
	if bI == 2 {
		goto ak
	}
	t = H
	ay = W
al:
	bP = m.G1
	if bP == 2 {
		goto am
	}
	X = W
an:
	bW = m.G1
	if bW == 0 {
		goto ao
	}
	I = ay
	aA = W
ap:
	bX = m.G1
	if bX == 0 {
		goto aq
	}
	J = I
ar:
	bY = m.G1
	aB = 0
	if base.B2i32(bY == aB)|base.B2i32(X == aB) != 0 {
		goto as
	}
	Y = t
at:
	b1 = m.G1
	if b1 == 0 {
		goto au
	}
	y = Y
	aC = J
av:
	b2 = m.G1
	if b2 == 0 {
		goto aw
	}
	Z = aC
ax:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(X == 1) != 0 {
		goto ay
	}
	aE = y
az:
	b7 = m.G1
	if b7 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ch = m.G1
	if ch == 1 {
		j = d
		k = H
		l = c
		n = h
		o = g
		p = 2
		goto a
	}
	i = aa
	goto F
ak:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(ax)))
	bO = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	t = bN
	ay = bO
	goto al
e:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aH
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aF
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	aa = 0
	goto c
am:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	X = bV
	goto an
ao:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	I = az
	aA = az & 32768
	goto ap
aq:
	if aA != 0 {
		y = t
		aC = I
		goto av
	}
	J = int32(uint32(I)>>16) & 15
	goto ar
as:
	m.StepsLeft = b - 1
	bZ = Fn5961(m, t, J)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aF = t
		aG = J
		aH = 0
		goto e
	}
	Y = bZ
	goto at
au:
	aa = Y
	goto c
aw:
	b3 = *(*int32)(unsafe.Add(a, uint32(y+28)))
	Z = b3
	goto ax
ay:
	m.StepsLeft = b - 1
	b5 = Fn5961(m, y, Z)
	a = m.M
	b = m.StepsLeft
	aD = 1
	b6 = m.G1
	if b6 == aD {
		aF = y
		aG = Z
		aH = aD
		goto e
	}
	aE = b5
	goto az
aA:
	aa = aE
	goto c
G:
	aJ = d - 1
	if aJ != 0 {
		A = aJ
		N = i
		goto d
	}
	cj = base.B2i32(i == 2)
	if i == 2 {
		u = cj
		v = i
		goto b
	}
	K = f + 8
	goto H
I:
	aK = 1
	m.StepsLeft = b - 1
	cl = Fn4457(m, i, 28506596, 0, aK, K)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == aK {
		j = K
		k = i
		l = c
		n = h
		o = g
		p = 3
		goto a
	}
	aL = cl
	goto J
K:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aM = base.B2i32(L == 2)
	if L == 2 {
		u = L
		v = aM
		goto b
	}
	aN = base.B2i32(L&-3 == 0)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aN
	u = aN
	v = aM
	goto b
M:
	aP = base.B2i32(0 <= z)
	if 0 <= z {
		u = z
		v = aP
		goto b
	}
	aQ = aP
	goto N
O:
	ab = 0
	cq = m.G1
	if cq == 2 {
		goto aB
	}
	O = A
	ad = ab
	ae = ab
aC:
	cy = m.G1
	if cy == 2 {
		goto aD
	}
	af = ab
aE:
	cF = m.G1
	aR = 0
	if base.B2i32(cF == aR)|base.B2i32(af == aR) != 0 {
		goto aF
	}
	ag = O
aG:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(af == 1) != 0 {
		goto aH
	}
aI:
	cK = m.G1
	if cK == 0 {
		goto aJ
	}
aK:
	cU = m.G1
	if cU == 1 {
		j = A
		k = N
		l = c
		n = h
		o = g
		p = 4
		goto a
	}
	goto P
aB:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	cw = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	O = cv
	ad = cw
	ae = cx
	goto aC
f:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aU
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aT
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	goto aK
aD:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	af = cE
	goto aE
aF:
	m.StepsLeft = b - 1
	cG = Fn10805(m, O, ad, ae)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		aT = O
		aU = 0
		goto f
	}
	ag = cG
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5215(m, ag)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cJ = m.G1
	if cJ == aS {
		aT = ag
		aU = aS
		goto f
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if g != 0 {
		a0 = u
		a1 = v
		a2 = c
		an = g
		goto aa
	}
	aV = c + 20
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if cX&1 != 0 {
		goto aL
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cY
aM:
	B = aW
	C = f + 12
	goto S
aL:
	aW = aV
	goto aM
T:
	m.StepsLeft = b - 1
	c0 = Fn8066(m, B, C)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		j = B
		k = C
		l = c
		n = h
		o = g
		p = 5
		goto a
	}
	q = c0
	goto U
V:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if c3&2 != 0 {
		goto aN
	}
	aY = base.B2i32(D != -1)
	if D != -1 {
		ai = aY
		aj = q
		goto g
	}
	aZ = aY
aO:
	ai = aZ
	aj = q ^ -1
g:
	ak = ai
	P = aj
	al = D
	goto W
aN:
	aX = base.B2i32(q != D)
	if q != D {
		aZ = aX
		goto aO
	}
	ai = aX
	aj = q
	goto g
X:
	m.StepsLeft = b - 1
	c5 = Fn8078(m, P)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		j = ak
		k = C
		l = P
		n = h
		o = al
		p = 6
		goto a
	}
	am = c5
	goto Y
ab:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = c9
	goto ac
ad:
	m.StepsLeft = b - 1
	db = Fn7143(m, an, Q)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		j = Q
		k = a1
		l = a2
		n = h
		o = an
		p = 7
		goto a
	}
	a3 = db
	goto ae
af:
	m.G0 = f + 16
	m.StepsLeft = b
	return a4
}
func Fn8300(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, I, J, K, L, N, z, O, P, Q, c, D, E, R, S, T int32
	var U, V, W, X, d, Y, Z, aa, h, A, ab, F, ac, ad, i, ae int32
	var af, j, ag, G, ah, ai, aj, k, ak, al, am, an, l, ao, ap, H int32
	var aq, ar, n, as, at, au, av, o, aw, ax, ay, az, p, aA, aB, aC int32
	var aD, q, aE, aF, aG, aH, r, aI, aJ, aK, aL, s, aM, aN, aO, aP int32
	var t, aQ, aR, aS, aT, u, aU, aV, aW, aX, v, aY, aZ, a0, a1, w int32
	var a2, a3, a4, a5, x, a6, a7, a8, a9, B, ba, bb, e, f, g, bc int32
	var bd, be, bf, bg, bh, C, bi, bj, bk int32
	y = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	D = y
	E = y
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	d = y
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	h = D
	A = E
h:
	ab = m.G1
	F = 0
	if base.B2i32(ab == F)|base.B2i32(d == F) != 0 {
		goto i
	}
j:
	ad = m.G1
	if ad != 0 {
		goto k
	}
	i = h & 1
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	j = i
n:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
	k = j
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
t:
	am = m.G1
	if am == 0 {
		goto u
	}
	l = k
v:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
x:
	H = l
y:
	aq = m.G1
	if aq == 0 {
		goto z
	}
	n = H
A:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(d == 4) != 0 {
		goto B
	}
C:
	au = m.G1
	if au == 0 {
		goto D
	}
	o = n
E:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 5) != 0 {
		goto F
	}
G:
	ay = m.G1
	if ay == 0 {
		goto H
	}
	p = o
I:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(d == 6) != 0 {
		goto J
	}
K:
	aC = m.G1
	if aC == 0 {
		goto L
	}
	q = p
M:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(d == 7) != 0 {
		goto N
	}
O:
	aG = m.G1
	if aG == 0 {
		goto P
	}
	r = q
Q:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 8) != 0 {
		goto R
	}
S:
	aK = m.G1
	if aK == 0 {
		goto T
	}
	s = r
U:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 9) != 0 {
		goto V
	}
W:
	aO = m.G1
	if aO == 0 {
		goto X
	}
	t = s
Y:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(d == 10) != 0 {
		goto Z
	}
aa:
	aS = m.G1
	if aS == 0 {
		goto ab
	}
	u = t
ac:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 11) != 0 {
		goto ad
	}
ae:
	aW = m.G1
	if aW == 0 {
		goto af
	}
	v = u
ag:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(d == 12) != 0 {
		goto ah
	}
ai:
	a0 = m.G1
	if a0 == 0 {
		goto aj
	}
	w = v
ak:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(d == 13) != 0 {
		goto al
	}
am:
	a4 = m.G1
	if a4 == 0 {
		goto an
	}
	x = w
ao:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(d == 14) != 0 {
		goto ap
	}
aq:
	a8 = m.G1
	if a8 == 0 {
		goto ar
	}
	B = c
as:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 15) != 0 {
		goto at
	}
b:
	m.StepsLeft = b
	return
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	P = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = O
	D = P
	E = Q
	goto d
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = g
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	m.StepsLeft = b
	return
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	d = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+32))))
	h = aa
	A = Z
	goto h
i:
	m.StepsLeft = b - 1
	Fn5674(m, A)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		e = c
		f = h
		g = 0
		goto a
	}
	goto j
k:
	i = h
	goto l
m:
	if i != 0 {
		H = i
		goto y
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	j = af
	goto n
o:
	m.StepsLeft = b - 1
	Fn5674(m, j)
	a = m.M
	b = m.StepsLeft
	G = 1
	ah = m.G1
	if ah == G {
		e = c
		f = j
		g = G
		goto a
	}
	goto p
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c+8)))
	k = aj
	goto r
s:
	m.StepsLeft = b - 1
	Fn5674(m, k)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		e = c
		f = k
		g = 2
		goto a
	}
	goto t
u:
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	l = an
	goto v
w:
	m.StepsLeft = b - 1
	Fn5674(m, l)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		e = c
		f = l
		g = 3
		goto a
	}
	goto x
z:
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	n = ar
	goto A
B:
	m.StepsLeft = b - 1
	Fn5674(m, n)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		e = c
		f = n
		g = 4
		goto a
	}
	goto C
D:
	av = *(*int32)(unsafe.Add(a, uint32(c+20)))
	o = av
	goto E
F:
	m.StepsLeft = b - 1
	Fn5674(m, o)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		e = c
		f = o
		g = 5
		goto a
	}
	goto G
H:
	az = *(*int32)(unsafe.Add(a, uint32(c+24)))
	p = az
	goto I
J:
	m.StepsLeft = b - 1
	Fn5674(m, p)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		e = c
		f = p
		g = 6
		goto a
	}
	goto K
L:
	aD = *(*int32)(unsafe.Add(a, uint32(c+28)))
	q = aD
	goto M
N:
	m.StepsLeft = b - 1
	Fn5674(m, q)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		e = c
		f = q
		g = 7
		goto a
	}
	goto O
P:
	aH = *(*int32)(unsafe.Add(a, uint32(c+48)))
	r = aH
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5674(m, r)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		e = c
		f = r
		g = 8
		goto a
	}
	goto S
T:
	aL = *(*int32)(unsafe.Add(a, uint32(c+68)))
	s = aL
	goto U
V:
	m.StepsLeft = b - 1
	Fn5674(m, s)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		e = c
		f = s
		g = 9
		goto a
	}
	goto W
X:
	aP = *(*int32)(unsafe.Add(a, uint32(c+72)))
	t = aP
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5674(m, t)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		e = c
		f = t
		g = 10
		goto a
	}
	goto aa
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(c+76)))
	u = aT
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5674(m, u)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		e = c
		f = u
		g = 11
		goto a
	}
	goto ae
af:
	aX = *(*int32)(unsafe.Add(a, uint32(c+80)))
	v = aX
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5674(m, v)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		e = c
		f = v
		g = 12
		goto a
	}
	goto ai
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+84)))
	w = a1
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5674(m, w)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		e = c
		f = w
		g = 13
		goto a
	}
	goto am
an:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+88)))
	x = a5
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5674(m, x)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		e = c
		f = x
		g = 14
		goto a
	}
	goto aq
ar:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+92)))
	B = a9
	goto as
at:
	m.StepsLeft = b - 1
	Fn5674(m, B)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		e = B
		f = x
		g = 15
		goto a
	}
	goto b
	goto b
}
func Fn8331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, b1, b2, b3, b4, b5, h, b6, b7, b8, b9, ca, cb, cc, cd, v int32
	var n, i, aK, aL, aM, aN, aO, ce, cf, cg, ch, ci, cj, ck, w, cl int32
	var cm, aP, aQ, cn, co, cp, Z, aR, j, c, x, e, o, cq, aa, aS int32
	var ab, aT, aU, cr, cs, aV, ct, aW, ac, cu, cv, cw, cx, cy, I, cz int32
	var cA, cB, cC, y, p, ad, aX, cD, cE, cF, cG, cH, cI, cJ, ae, cK int32
	var cL, f, cM, aY, aZ, a0, a1, J, q, cN, a2, cO, cP, cQ, a3, a4 int32
	var af, cR, cS, cT, a5, ag, a6, cU, a7, cV, cW, a8, cX, cY, cZ, c0 int32
	var a9, ba, bb, c1, c2, c3, c4, c5, c6, K, c7, c8, c9, bc, da, ah int32
	var db, z, dc, bd, ai, A, dd, be, de, df, dg, dh, di, L, dj, dk int32
	var dl, dm, B, r, aj, bf, dn, do, dp, dq, dr, ds, dt, ak, du, dv int32
	var g, dw, bg, bh, bi, bj, N, s, dx, bk, dy, dz, dA, bl, bm, al int32
	var dB, dC, dD, bn, am, bo, dE, bp, dF, dG, bq, dH, dI, dJ, dK, br int32
	var bs, bt, dL, dM, dN, dO, dP, dQ, O, dR, dS, dT, bu, bv, dU, an int32
	var dV, bw, ao, ap, dW, aq, dX, dY, dZ, d0, d1, bx, d2, d3, by, bz int32
	var d4, d5, d6, d7, d8, d9, ea, ar, eb, ec, as, P, k, ed, bA, ee int32
	var ef, at, eg, au, eh, av, ei, bB, ej, ek, bC, bD, el, em, en, eo int32
	var ep, eq, bE, er, es, et, eu, ev, bF, C, D, E, u, ew, aw, bG int32
	var bH, ex, ey, bI, ez, bJ, bK, bL, eA, ax, eB, bM, bN, bO, d, bP int32
	var bQ, bR, eC, ay, bS, az, aA, eD, aB, aC, Q, bT, eE, eF, eG, aD int32
	var eH, aE, aF, aG, aH, eI, eJ, R, S, T, U, V, W, X, eK, eL int32
	var eM, eN, eO, eP, l, eQ, eR, eS int32
	var eT, F, aI, G, eU, bU, eV, bV, eW, bW, bX, bY, bZ, b0, aJ, eX int64
	var H, Y int64
	t = 0
	b1 = m.G1
	if b1 == 2 {
		goto k
	}
	v = l0
	n = l1
	i = l2
	aK = t
	aL = t
	aM = t
	aN = t
	aO = t
	F = 0
l:
	ce = m.G1
	if ce == 2 {
		goto m
	}
	w = t
n:
	cl = m.G1
	if cl == 0 {
		goto o
	}
	j = aK
	c = aL
	x = aM
	e = aN
	o = aO
p:
	cq = m.G1
	if cq|o == 0 {
		goto q
	}
	cs = m.G1
	if i != 0 {
		goto r
	}
	aV = 1
s:
	if aV != 0 {
		goto t
	}
	z = v
u:
	dc = m.G1
	if dc == 0 {
		goto v
	}
	A = j
	G = F
w:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(w == 1) != 0 {
		goto x
	}
	an = z
y:
	dV = m.G1
	if dV == 0 {
		goto z
	}
	ap = an
A:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(w == 2) != 0 {
		goto B
	}
	aJ = G
C:
	ev = m.G1
	if ev != 0 {
		goto D
	}
	eX = *(*int64)(unsafe.Add(a, uint32(i)))
	bF = base.B2i32(uint64(aJ) < uint64(eX))
E:
	C = ap
	D = A
	E = e
	H = aJ
	u = bF
a:
	ew = m.G1
	if ew == 0 {
		goto F
	}
	bK = C
	bL = D
G:
	eA = m.G1
	if eA == 0 {
		goto H
	}
	bM = bK
	bN = bL
I:
	bO = bM
	d = bN
	bP = x
	bQ = E
	bR = o
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = m.G1
	if eC == 0 {
		goto K
	}
	aB = bO
	aC = bP
	Q = bQ
	bT = bR
L:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(w == 3) != 0 {
		goto M
	}
	aD = aC
N:
	eH = m.G1
	if eH == 0 {
		goto O
	}
b:
	eJ = m.G1
	if eJ == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 40
	b5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	eT = *(*int64)(unsafe.Add(a, uint32(h)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = b6
	n = cd
	i = b7
	aK = b8
	aL = b9
	aM = ca
	aN = cb
	aO = cc
	F = eT
	goto l
c:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = X
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = W
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = Y
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 40
	m.StepsLeft = b
	return 0
m:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	w = ck
	goto n
o:
	cm = m.G0
	aP = cm - 16
	m.G0 = aP
	aQ = *(*int32)(unsafe.Add(a, _consts[43]))
	if aQ != 0 {
		goto Q
	}
R:
	Z = *(*int32)(unsafe.Add(a, uint32(n+68)))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	j = Z
	c = aP
	x = n - -64
	e = aR
	o = base.B2i32(Z == aR)
	goto p
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+12)))
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(co+320))) = uint8(cp)
	goto R
q:
	aa = 4
	aS = j + aa
	ab = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	aT = e + aa
	aU = c + aa
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	*(*int32)(unsafe.Add(a, uint32(aS))) = j
	cr = 256
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cr)
	*(*int32)(unsafe.Add(a, uint32(ab))) = aU
	*(*int32)(unsafe.Add(a, uint32(j))) = j
	C = ab
	D = j
	E = aT
	H = F
	u = 1
	goto a
r:
	aV = cs
	goto s
t:
	ct = m.G1
	aW = 0
	if base.B2i32(ct == aW)|base.B2i32(w == aW) != 0 {
		goto S
	}
	ah = v
T:
	db = m.G1
	if db == 0 {
		C = ah
		D = j
		E = e
		H = F
		u = 1
		goto a
	}
	z = ah
	goto u
S:
	ac = 0
	cu = m.G1
	if cu == 2 {
		goto U
	}
	y = v
	p = n
	ad = ac
	aX = ac
V:
	cD = m.G1
	if cD == 2 {
		goto W
	}
	ae = ac
X:
	cK = m.G1
	if cK == 0 {
		goto Y
	}
	J = ad
	q = aX
Z:
	cN = m.G1
	a2 = 0
	if base.B2i32(cN == a2)|base.B2i32(ae == a2) != 0 {
		goto aa
	}
ab:
	cP = m.G1
	if cP == 0 {
		goto ac
	}
	ag = p
	a6 = J
ad:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(ae == 1) != 0 {
		goto ae
	}
af:
	cW = m.G1
	if cW == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	da = m.G1
	if da == 1 {
		R = v
		S = i
		T = j
		U = x
		V = e
		W = o
		Y = F
		X = 0
		goto c
	}
	ah = bc
	goto T
U:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(I)))
	cA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	y = cz
	p = cA
	ad = cB
	aX = cC
	goto V
e:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bb
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(K))) = y
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = q
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	bc = 0
	goto d
W:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ae = cJ
	goto X
Y:
	cL = m.G0
	f = cL - 32
	m.G0 = f
	cM = *(*int32)(unsafe.Add(a, uint32(y+28)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p + 72
	aY = p + 76
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ad
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aZ
	J = f + 8
	q = f
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn10058(m, y, p, 4030, J)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		a9 = p
		ba = J
		bb = 0
		goto e
	}
	goto ab
ac:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cQ == 0 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	af = Fn11096(m)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto aj
	}
ak:
	a5 = p - -64
	m.StepsLeft = b - 1
	Fn10039(m, a5)
	a = m.M
	b = m.StepsLeft
	ag = a5
	a6 = af
	goto ad
ah:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	*(*int32)(unsafe.Add(a, uint32(a4+4))) = a3
	goto ai
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(af+28)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+12)))
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(cS+320))) = uint8(cT)
	goto ak
ae:
	m.StepsLeft = b - 1
	Fn10150(m, y)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cV = m.G1
	if cV == a7 {
		a9 = ag
		ba = a6
		bb = a7
		goto e
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn10038(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a8 = Fn11096(m)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto al
	}
am:
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + 32
	bc = c0
	goto d
al:
	cX = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+12)))
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(cY+320))) = uint8(cZ)
	goto am
v:
	bd = 0
	aI = *(*int64)(unsafe.Add(a, uint32(i)))
	ai = base.B2i32(aI != 0)
	if ai == bd {
		C = z
		D = ai
		E = e
		H = aI
		u = bd
		goto a
	}
	A = ai
	G = aI
	goto w
x:
	be = 0
	de = m.G1
	if de == 2 {
		goto an
	}
	B = z
	r = n
	aj = i
	bf = be
ao:
	dn = m.G1
	if dn == 2 {
		goto ap
	}
	ak = be
aq:
	du = m.G1
	if du == 0 {
		goto ar
	}
	N = aj
	s = bf
as:
	dx = m.G1
	bk = 0
	if base.B2i32(dx == bk)|base.B2i32(ak == bk) != 0 {
		goto at
	}
au:
	dz = m.G1
	if dz == 0 {
		goto av
	}
	am = r
	bo = N
aw:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(ak == 1) != 0 {
		goto ax
	}
ay:
	dG = m.G1
	if dG == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = 1
	dU = m.G1
	if dU == bv {
		R = z
		S = i
		T = A
		U = x
		V = e
		W = o
		Y = G
		X = bv
		goto c
	}
	an = bu
	goto y
an:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	dk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	B = dj
	r = dk
	aj = dl
	bf = dm
	goto ao
g:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bt
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = B
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = s
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bu = 0
	goto f
ap:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	ak = dt
	goto aq
ar:
	dv = m.G0
	g = dv - 32
	m.G0 = g
	dw = *(*int32)(unsafe.Add(a, uint32(B+28)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r + 72
	bg = r + 76
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = g + 16
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aj
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bj
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dw
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bh
	N = g + 8
	s = g
	goto as
at:
	m.StepsLeft = b - 1
	Fn10058(m, B, r, 4030, N)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		br = r
		bs = N
		bt = 0
		goto g
	}
	goto au
av:
	dA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dA == 0 {
		goto aA
	}
aB:
	m.StepsLeft = b - 1
	al = Fn11096(m)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto aC
	}
aD:
	bn = r - -64
	m.StepsLeft = b - 1
	Fn10039(m, bn)
	a = m.M
	b = m.StepsLeft
	am = bn
	bo = al
	goto aw
aA:
	bl = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = bl
	goto aB
aC:
	dB = *(*int32)(unsafe.Add(a, uint32(al+28)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+12)))
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(dC+320))) = uint8(dD)
	goto aD
ax:
	m.StepsLeft = b - 1
	Fn10150(m, B)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dF = m.G1
	if dF == bp {
		br = am
		bs = bo
		bt = bp
		goto g
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn10038(m, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bq = Fn11096(m)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto aE
	}
aF:
	dK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + 32
	bu = dK
	goto f
aE:
	dH = *(*int32)(unsafe.Add(a, uint32(bq+28)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+12)))
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(dI+320))) = uint8(dJ)
	goto aF
z:
	bw = 0
	ao = base.B2i32(an == bw)
	if ao == bw {
		C = ao
		D = A
		E = e
		H = G
		u = 1
		goto a
	}
	ap = ao
	goto A
B:
	aq = 0
	dX = m.G1
	if dX == 2 {
		goto aG
	}
	by = aq
	bz = aq
aH:
	d4 = m.G1
	if d4 == 2 {
		goto aI
	}
	ar = aq
aJ:
	eb = m.G1
	if eb == 0 {
		goto aK
	}
	P = by
	k = bz
aL:
	ed = m.G1
	bA = 0
	if base.B2i32(ed == bA)|base.B2i32(ar == bA) != 0 {
		goto aM
	}
	at = P
aN:
	eg = m.G1
	if eg != 0 {
		goto aO
	}
	au = base.B2i32(at == 0)
aP:
	eh = m.G1
	if eh == 0 {
		goto aQ
	}
	av = au
aR:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(ar == 1) != 0 {
		goto aS
	}
h:
	ek = m.G1
	if ek == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eu = m.G1
	if eu == 1 {
		R = ap
		S = i
		T = A
		U = x
		V = e
		W = o
		Y = G
		X = 2
		goto c
	}
	aJ = b0
	goto C
aG:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = d3
	bz = d2
	goto aH
j:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bD
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = k
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 8
	b0 = 0
	goto i
aI:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ar = ea
	goto aJ
aK:
	ec = m.G0
	as = ec - 32
	m.G0 = as
	P = as + 16
	k = as
	goto aL
aM:
	m.StepsLeft = b - 1
	ee = Fn12436(m, 28445888, P)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bC = P
		bD = 0
		goto j
	}
	at = ee
	goto aN
aO:
	au = at
	goto aP
aQ:
	if au != 0 {
		goto h
	}
	av = k + 16
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn10321(m, av)
	a = m.M
	b = m.StepsLeft
	bB = 1
	ej = m.G1
	if ej == bB {
		bC = av
		bD = bB
		goto j
	}
	goto h
aT:
	eU = *(*int64)(unsafe.Add(a, uint32(k)+16))
	bU = 0
	m.StepsLeft = b - 1
	Fn12719(m, k, eU, bU, 1000000000, bU)
	a = m.M
	b = m.StepsLeft
	eV = int64(*(*int32)(unsafe.Add(a, uint32(k)+24)))
	bV = *(*int64)(unsafe.Add(a, uint32(k)))
	eW = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + 32
	bW = eV + bV
	bX = -1
	if uint64(bW) < uint64(bV) {
		goto aU
	}
	bY = bW
aV:
	if eW != 0 {
		goto aW
	}
	bZ = bY
aX:
	b0 = bZ
	goto i
aU:
	bY = bX
	goto aV
aW:
	bZ = bX
	goto aX
D:
	bF = i
	goto E
F:
	aw = *(*int32)(unsafe.Add(a, _consts[43]))
	bG = 0
	bH = base.B2i32(aw == bG)
	if bH == bG {
		goto aY
	}
	bJ = bH
aZ:
	bK = bJ
	bL = aw
	goto G
aY:
	ex = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+12)))
	bI = ey + 320
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(ez)
	bJ = bI
	goto aZ
H:
	if o != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = base.B2i32(ax == c+4)
	if ax == c+4 {
		goto b
	}
	bM = eB
	bN = ax
	goto I
K:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	bS = 4
	az = d + bS
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay+bS))) = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = ay
	if d == 12 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	eD = *(*int32)(unsafe.Add(a, uint32(d-8)))
	aB = eD
	aC = ay
	Q = az
	bT = aA
	goto L
M:
	m.StepsLeft = b - 1
	eF = Fn8490(m, n, aB, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		R = aB
		S = u
		T = d
		U = aC
		V = Q
		W = bT
		Y = H
		X = 3
		goto c
	}
	aD = eF
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	aE = 4
	aF = aD + aE
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG
	*(*int32)(unsafe.Add(a, uint32(aG))) = d
	*(*int32)(unsafe.Add(a, uint32(aF))) = d
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eI = base.B2i32(aH != c+aE)
	if aH != c+aE {
		bO = eI
		d = aH
		bP = aF
		bQ = Q
		bR = aG
		goto J
	}
	goto b
P:
	m.G0 = c + 16
	m.StepsLeft = b
	return u
}
func Fn8411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aJ, aK, aL, aM, aN, f, aO, aP, aQ, aR, aS, aT, aU, aV, c int32
	var i, N, ag, ah, ai, O, y, aW, aX, aY, aZ, a0, a1, a2, j, a3 int32
	var a4, z, aj, ak, P, Q, al, a5, A, R, a6, B, d, e, C, a7 int32
	var a8, D, a9, am, ba, bb, S, bc, an, bd, ao, ap, T, E, F, be int32
	var bf, G, bg, bh, aq, bi, U, bj, ar, bk, as, bl, at, g, au, w int32
	var bm, V, x, l, bn, bo, bp, bq, av, br, bs, aw, ax, bt, bu, H int32
	var I, bv, ay, bw, bx, az, J, K, by, W, bz, bA, bB, bC, bD, n int32
	var bE, bF, bG, bH, bI, bJ, X, Y, Z, L, aA, aB, bK, bL, bM, bN int32
	var bO, bP, bQ, aC, bR, bS, aa, aD, ab, ac, bT, aE, bU, bV, aF, bW int32
	var bX, bY, bZ, b0, b1, b2, o, b3, b4, b5, aG, b6, aH, b7, aI, ad int32
	var ae, b8, b9, af, ca, cb, cc, cd, p, q, r, s, t, u, v, ce int32
	var cf, cg, ch, ci, cj, h, ck, cl, cm int32
	k = 0
	aJ = m.G1
	if aJ == 2 {
		goto e
	}
	c = l0
	i = l1
	N = l2
	ag = k
	ah = k
	ai = k
	O = k
	y = k
f:
	aW = m.G1
	if aW == 2 {
		goto g
	}
	j = k
h:
	a3 = m.G1
	if a3 == 0 {
		goto i
	}
	B = ag
	d = ah
	e = ai
	C = O
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	D = B
l:
	a9 = m.G1
	am = 0
	if base.B2i32(a9 == am)|base.B2i32(j == am) != 0 {
		goto m
	}
	S = D
n:
	bc = m.G1
	if bc == 0 {
		g = S
		au = C
		w = y
		goto o
	}
	an = S
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	T = an
	E = C
	F = y
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	G = T
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	U = G
v:
	bj = m.G1
	if bj == 0 {
		goto w
	}
x:
	ar = U
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
	at = E
A:
	g = ar
	au = at
	w = F
o:
	bm = m.G1
	if bm == 0 {
		goto B
	}
	x = d
	l = au
C:
	bn = m.G1
	if bn == 0 {
		goto D
	}
E:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 2) != 0 {
		goto F
	}
b:
	bq = m.G1
	if bq == 0 {
		goto G
	}
	H = i
	I = x
H:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	J = c
	K = H
L:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
	aH = J
N:
	b7 = m.G1
	if b7 == 0 {
		goto O
	}
	ad = aH
	ae = I
P:
	b8 = m.G1
	if b8 == 0 {
		goto Q
	}
	af = ad
R:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
T:
	cc = m.G1
	if cc == 0 {
		goto U
	}
V:
	cd = m.G1
	if cd == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 32
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aO
	i = aV
	N = aP
	ag = aR
	ah = aQ
	ai = aS
	O = aT
	y = aU
	goto f
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = v
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = u
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 32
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
	j = a2
	goto h
i:
	a4 = m.G0
	z = a4 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	aj = *(*int32)(unsafe.Add(a, _consts[44]))
	if aj != 0 {
		A = aj
		R = O
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ak
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	al = base.B2i32(Q == P)
	if Q == P {
		A = P
		R = al
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	A = a5
	R = al
c:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(A+96))))
	B = base.B2i32(a6 != 1)
	d = A
	e = z
	C = R
	goto j
k:
	if B != 0 {
		an = B
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[84]))
	D = a8
	goto l
m:
	m.StepsLeft = b - 1
	ba = Fn8320(m, D, d)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		p = c
		q = i
		r = D
		s = d
		t = C
		u = y
		v = 0
		goto a
	}
	S = ba
	goto n
q:
	ao = d + 92
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	T = ap
	E = ao
	F = ap & -3
	goto r
s:
	if F != 0 {
		ar = T
		goto y
	}
	bf = *(*int32)(unsafe.Add(a, _consts[84]))
	G = bf
	goto t
u:
	m.StepsLeft = b - 1
	bh = Fn8320(m, G, d)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bi = m.G1
	if bi == aq {
		p = c
		q = i
		r = G
		s = d
		t = E
		u = F
		v = aq
		goto a
	}
	U = bh
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(E))) = U
	goto x
z:
	as = d + 96
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bl)
	at = as
	goto A
B:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	x = V
	l = base.B2i32(V == 0)
	goto C
D:
	if l != 0 {
		goto b
	}
	if x&3 != 0 {
		goto b
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn5611(m, c, x)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		p = c
		q = i
		r = g
		s = x
		t = l
		u = w
		v = 2
		goto a
	}
	goto b
G:
	av = g + 20
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if br&1 != 0 {
		goto X
	}
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bs
Y:
	ax = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	*(*int32)(unsafe.Add(a, uint32(i+4))) = ax
	bt = *(*int32)(unsafe.Add(a, _consts[53]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+32)))
	H = bu
	I = ax
	goto H
X:
	aw = av
	goto Y
I:
	ay = 1
	m.StepsLeft = b - 1
	Fn10296(m, H, N, c, ay)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == ay {
		p = c
		q = H
		r = g
		s = I
		t = l
		u = w
		v = 3
		goto a
	}
	goto J
K:
	az = e + 4
	J = az
	K = az
	goto L
M:
	W = 0
	bz = m.G1
	if bz == 2 {
		goto Z
	}
	X = 4008
	Y = J
	Z = 4009
	L = K
	aA = W
	aB = W
aa:
	bK = m.G1
	if bK == 2 {
		goto ab
	}
	aC = W
ac:
	bR = m.G1
	if bR == 0 {
		goto ad
	}
	ab = aA
	ac = aB
ae:
	bT = m.G1
	aE = 0
	if base.B2i32(bT == aE)|base.B2i32(aC == aE) != 0 {
		goto af
	}
	aF = L
ag:
	bW = m.G1
	if bW == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b6 = m.G1
	if b6 == 1 {
		p = J
		q = K
		r = g
		s = I
		t = l
		u = w
		v = 4
		goto a
	}
	aH = aG
	goto N
Z:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 24
	bD = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	X = bE
	Y = bF
	Z = bG
	L = bH
	aA = bJ
	aB = bI
	goto aa
ai:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ab
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 24
	aG = 0
	goto d
ab:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aC = bQ
	goto ac
ad:
	bS = m.G0
	aa = bS - 16
	m.G0 = aa
	m.StepsLeft = b - 1
	aD = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aD
	ab = aD
	ac = aa
	goto ae
af:
	m.StepsLeft = b - 1
	bU = Fn5258(m, ab, X, Y, Z, L)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto ai
	}
	aF = bU
	goto ag
ah:
	m.G0 = ac + 16
	aG = aF
	goto d
O:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = base.B2i32(aI != 10)
	ae = aI
	goto P
Q:
	if ad != 0 {
		goto V
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[85]))
	af = b9
	goto R
S:
	m.StepsLeft = b - 1
	Fn5041(m, af, 25287981, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		p = af
		q = K
		r = g
		s = ae
		t = l
		u = w
		v = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	m.G0 = e + 16
	m.StepsLeft = b
	return ae
}
func Fn9115(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a8, a9, ba, bb, bc, x, bd, be, bf, bg, c, ar, D, as, bh int32
	var bi, bj, bk, bl, bm, bn, e, bo, bp, at, Y, y, bq, E, br, au int32
	var av, s, o, bs, aw, bt, F, G, bu, ax, bv, bw, p, bx, ay, Z int32
	var by, az, bz, bA, aA, aB, bB, aC, bC, H, I, bD, bE, bF, q, bG int32
	var J, bH, aa, ab, bI, bJ, ac, bK, aD, bL, K, z, bM, bN, bO, r int32
	var bP, bQ, bR, bS, ad, ae, bT, aE, af, bU, L, bV, bW, bX, bY, bZ int32
	var N, b0, b1, b2, aF, aG, aH, b3, b4, b5, b6, b7, b8, b9, ag, ca int32
	var cb, ah, aI, cc, O, P, ai, cd, aJ, ce, cf, n, cg, aj, ch, ci int32
	var cj, aK, ck, cl, aL, aM, aN, cm, cn, co, cp, cq, cr, Q, cs, ct int32
	var cu, aO, cv, ak, cw, t, u, v, cx, al, cy, cz, cA, cB, cC, aP int32
	var cD, cE, f, aQ, cF, cG, cH, cI, cJ, cK, cL, aR, cM, R, aS, cN int32
	var cO, am, an, cP, aT, cQ, cR, aU, S, cS, cT, cU, cV, cW, cX, cY int32
	var aV, cZ, c0, c1, T, c2, U, c3, c4, c5, c6, c7, c8, c9, aW, da int32
	var db, ao, V, dc, dd, de, df, dg, dh, di, aX, dj, dk, aY, dl, aZ int32
	var dm, dn, do, dp, dq, dr, ds, dt, a0, du, dv, dw, dx, dy, A, ap int32
	var a1, dz, dA, dB, dC, dD, dE, dF, dG, dH, W, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, a2, dQ, dR, a3, dS, dT, dU, dV, dW, dX, a4, dY, dZ int32
	var d0, d1, d2, a5, d3, a6, l, d4, g, h, i, j, d5, d6, d7, d8 int32
	var d9, ea, B, eb, ec, ed int32
	var ee, d, ef, X, eg, aq, w, a7, k float64
	C = 0
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	c = l0
	ar = C
	D = C
	as = C
	d = float64(0)
m:
	bh = m.G1
	if bh == 2 {
		goto n
	}
	e = C
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	Y = ar
	y = as
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	E = Y
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	s = E
	o = D
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	F = s
	G = o
w:
	bu = m.G1
	ax = 0
	if base.B2i32(bu == ax)|base.B2i32(e == ax) != 0 {
		goto x
	}
	p = F
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	Z = G
A:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	bA = m.G1
	if bA == 0 {
		l = c
		goto b
	}
	aA = p
	aB = Z
D:
	bB = m.G1
	if bB == 0 {
		goto E
	}
	H = aA
	I = aB
F:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	q = H
H:
	bG = m.G1
	if bG == 0 {
		goto I
	}
	J = I
J:
	bH = m.G1
	if bH == 0 {
		goto K
	}
	ab = J
L:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
N:
	ac = ab
g:
	bK = m.G1
	if bK == 0 {
		goto O
	}
	K = q
	z = ac
P:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
	r = K
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
T:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	bS = m.G1
	if bS == 0 {
		l = c
		goto b
	}
	ad = r
	ae = z
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
	af = c
	X = d
Y:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	ak = af
aa:
	cw = m.G1
	if cw == 0 {
		l = ak
		goto b
	}
	t = ak
	u = ad
	v = ae
	w = X
e:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	U = t
ac:
	c3 = m.G1
	if c3 == 0 {
		goto ad
	}
ae:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
ag:
	dy = m.G1
	if dy == 0 {
		goto ah
	}
	A = U
	ap = u
	a1 = v
	a7 = w
ai:
	dz = m.G1
	if dz == 0 {
		goto aj
	}
ak:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
	a6 = A
am:
	l = a6
b:
	d4 = m.G1
	if d4 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	be = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ee = *(*float64)(unsafe.Add(a, uint32(x)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bd
	ar = bg
	D = be
	as = bf
	d = ee
	goto m
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = j
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = y
	*(*float64)(unsafe.Add(a, uint32(B)+16)) = k
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 24
	m.StepsLeft = b
	return 0
n:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	e = bn
	goto o
p:
	bp = m.G0
	at = bp - 16
	m.G0 = at
	Y = base.B2i32(c&1 == 0)
	y = at
	goto q
r:
	if Y != 0 {
		E = base.B2i32(c == 0)
		goto s
	}
	l = 1 - c&-2
	goto b
t:
	if E != 0 {
		t = c
		u = E
		v = D
		w = d
		goto e
	}
	au = c & 2
	if au != 0 {
		t = c
		u = au
		v = D
		w = d
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	s = av
	o = av&31 - 4
	goto u
v:
	switch o {
	case 0:
		ad = s
		ae = o
		goto W
	default:
		t = c
		u = s
		v = o
		w = d
		goto e
	case 6:
		A = c
		ap = s
		a1 = o
		a7 = d
		goto ai
	case 10:
		aA = s
		aB = o
		goto D
	case 11:
	}
	aw = c + 12
	bt = *(*int32)(unsafe.Add(a, uint32(aw)))
	F = bt
	G = aw
	goto w
x:
	m.StepsLeft = b - 1
	bv = Fn9115(m, F)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		g = c
		h = F
		i = G
		k = d
		j = 0
		goto a
	}
	p = bv
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	if p == 0 {
		l = c
		goto b
	}
	ay = p & 3
	if ay != 0 {
		l = c
		goto b
	}
	Z = ay
	goto A
B:
	m.StepsLeft = b - 1
	Fn5611(m, c, p)
	a = m.M
	b = m.StepsLeft
	az = 1
	bz = m.G1
	if bz == az {
		g = c
		h = p
		i = Z
		k = d
		j = az
		goto a
	}
	goto C
E:
	aC = c + 12
	bC = *(*int32)(unsafe.Add(a, uint32(aC)))
	H = bC
	I = aC
	goto F
G:
	m.StepsLeft = b - 1
	bE = Fn9115(m, H)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		g = c
		h = H
		i = I
		k = d
		j = 2
		goto a
	}
	q = bE
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	J = base.B2i32(q == 0)
	goto J
K:
	if J != 0 {
		ac = J
		goto g
	}
	aa = q & 3
	if aa != 0 {
		ac = aa
		goto g
	}
	ab = aa
	goto L
M:
	m.StepsLeft = b - 1
	Fn5611(m, c, q)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = c
		h = q
		i = ab
		k = d
		j = 3
		goto a
	}
	goto N
O:
	aD = c + 16
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	K = bL
	z = aD
	goto P
Q:
	m.StepsLeft = b - 1
	bN = Fn9115(m, K)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = c
		h = K
		i = z
		k = d
		j = 4
		goto a
	}
	r = bN
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	if r == 0 {
		l = c
		goto b
	}
	if r&3 != 0 {
		l = c
		goto b
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn5611(m, c, r)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = c
		h = r
		i = z
		k = d
		j = 5
		goto a
	}
	goto V
X:
	aE = c + 12
	ef = *(*float64)(unsafe.Add(a, uint32(aE)))
	af = aE
	X = base.F64_neg(ef)
	goto Y
Z:
	L = 0
	bV = m.G1
	if bV == 2 {
		goto ao
	}
	aq = X
	aF = L
	aG = L
	aH = L
ap:
	b3 = m.G1
	if b3 == 2 {
		goto aq
	}
	ag = L
ar:
	ca = m.G1
	if ca == 0 {
		goto as
	}
	O = aF
	P = aG
	ai = aH
at:
	cd = m.G1
	aJ = 0
	if base.B2i32(cd == aJ)|base.B2i32(ag == aJ) != 0 {
		goto au
	}
	n = O
av:
	cg = m.G1
	if cg == 0 {
		goto aw
	}
	aj = P
ax:
	ch = m.G1
	if ch == 0 {
		goto ay
	}
az:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(ag == 1) != 0 {
		goto aA
	}
c:
	cl = m.G1
	if cl == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cv = m.G1
	if cv == 1 {
		g = af
		h = ad
		i = ae
		k = X
		j = 6
		goto a
	}
	ak = aO
	goto aa
ao:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 20
	bZ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bZ)))
	eg = *(*float64)(unsafe.Add(a, uint32(N)))
	b0 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	aq = eg
	aF = b2
	aG = b0
	aH = b1
	goto ap
i:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aN
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*float64)(unsafe.Add(a, uint32(Q))) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ai
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	aO = 0
	goto h
aq:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ag = b9
	goto ar
as:
	cb = m.G0
	ah = cb - 16
	m.G0 = ah
	m.StepsLeft = b - 1
	aI = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aI
	cc = *(*int32)(unsafe.Add(a, _consts[45]))
	O = aI
	P = cc
	ai = ah
	goto at
au:
	m.StepsLeft = b - 1
	ce = Fn5606(m, O, P, 4, 20)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aL = O
		aM = P
		aN = 0
		goto i
	}
	n = ce
	goto av
aw:
	*(*float64)(unsafe.Add(a, uint32(n+12))) = aq
	aj = base.B2i32(n == 0)
	goto ax
ay:
	if aj != 0 {
		goto c
	}
	if n&3 != 0 {
		goto c
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ci&8 != 0 {
		goto c
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn10565(m, n)
	a = m.M
	b = m.StepsLeft
	aK = 1
	ck = m.G1
	if ck == aK {
		aL = n
		aM = aj
		aN = aK
		goto i
	}
	goto c
aB:
	m.G0 = ai + 16
	aO = n
	goto h
ab:
	al = 0
	cy = m.G1
	if cy == 2 {
		goto aC
	}
	f = t
	aQ = al
aD:
	cF = m.G1
	if cF == 2 {
		goto aE
	}
	aR = al
aF:
	cM = m.G1
	if cM == 0 {
		goto aG
	}
	R = aQ
	aS = al
aH:
	cN = m.G1
	if cN == 0 {
		goto aI
	}
	an = R
aJ:
	cP = m.G1
	aT = 0
	if base.B2i32(cP == aT)|base.B2i32(aR == aT) != 0 {
		goto aK
	}
	aU = an
aL:
	S = aU
f:
	cS = m.G1
	if cS == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c2 = m.G1
	if c2 == 1 {
		g = t
		h = u
		i = v
		k = w
		j = 7
		goto a
	}
	U = T
	goto ac
aC:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aP)))
	cE = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	f = cD
	aQ = cE
	goto aD
aN:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = f
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = an
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 8
	T = 0
	goto d
aE:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aR = cL
	goto aF
aG:
	if f == 2 {
		goto aO
	}
	if f&1 != 0 {
		goto aP
	}
	R = 25238890
	aS = base.B2i32(f&254 == 14)
	goto aH
aO:
	T = 25239929
	goto d
aP:
	T = 25218643
	goto d
aI:
	if aS != 0 {
		S = R
		goto f
	}
	if f == 0 {
		goto j
	}
	if f&2 != 0 {
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if cO&31 == 20 {
		S = R
		goto f
	}
j:
	if f == 6 {
		goto aQ
	}
	am = 25262666
aR:
	switch f {
	case 0, 6:
		S = am
		goto f
	default:
	}
	an = am
	goto aJ
aQ:
	am = 25256474
	goto aR
aK:
	m.StepsLeft = b - 1
	cQ = Fn10577(m, f)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aN
	}
	aU = cQ
	goto aL
aM:
	T = S
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	goto ae
af:
	c5 = m.G1
	if c5 == 2 {
		goto aS
	}
	ao = 25298023
	V = y
aT:
	dc = m.G1
	if dc == 2 {
		goto aU
	}
	aX = 0
aV:
	dj = m.G1
	if dj == 0 {
		goto aW
	}
aX:
	dl = m.G1
	aZ = 0
	if base.B2i32(dl == aZ)|base.B2i32(aX == aZ) != 0 {
		goto aY
	}
aZ:
	dn = m.G1
	if dn == 0 {
		goto a0
	}
a1:
	dx = m.G1
	if dx == 1 {
		g = U
		h = u
		i = v
		k = w
		j = 8
		goto a
	}
	goto ag
aS:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 8
	c9 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(aW)))
	db = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ao = da
	V = db
	goto aT
a2:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ao
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = V
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 8
	goto a1
aU:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aX = di
	goto aV
aW:
	dk = m.G0
	aY = dk - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = V
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5069(m, ao, V)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto a2
	}
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(A))) = ap ^ 8192
	goto ak
al:
	dB = m.G1
	if dB == 2 {
		goto a3
	}
	W = A
a4:
	dI = m.G1
	dJ = m.G1
	if dJ == 2 {
		goto a5
	}
	a2 = 0
a6:
	if base.B2i32(dI == 0)|base.B2i32(a2 == 0) != 0 {
		goto a7
	}
	a3 = W
a8:
	dS = m.G1
	if dS == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d3 = m.G1
	if d3 == 1 {
		g = A
		h = ap
		i = a1
		k = a7
		j = 9
		goto a
	}
	a6 = a5
	goto am
a3:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	W = dH
	goto a4
ba:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + a4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = W
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + a4
	a5 = 0
	goto k
a5:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	a2 = dP
	goto a6
a7:
	m.StepsLeft = b - 1
	dQ = Fn4198(m, W)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto ba
	}
	a3 = dQ
	goto a8
a9:
	a5 = a3
	goto k
an:
	m.G0 = y + 16
	m.StepsLeft = b
	return l
}
func Fn9223(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bb, bc, bd, be, bf, v, bg, bh, bi, bj, bk, w, av, W, n int32
	var f, bl, bm, bn, bo, bp, bq, br, e, bs, bt, aw, X, ax, bu, bv int32
	var G, bw, bx, Y, ay, by, az, bz, bA, H, aA, aB, aC, bB, aD, aE int32
	var Z, I, bC, aF, J, bD, bE, bF, bG, bH, q, bI, bJ, bK, bL, bM int32
	var bN, K, aa, ab, ac, ad, aG, bO, bP, bQ, bR, bS, bT, bU, aH, bV int32
	var bW, ae, bX, aI, bY, bZ, aJ, b0, b1, b2, b3, b4, b5, b6, r, b7 int32
	var b8, b9, aK, ca, af, cb, c, aL, L, cc, s, cd, N, O, P, ce int32
	var aM, cf, aN, cg, ch, aO, x, Q, ci, aP, ag, cj, aQ, aR, R, ck int32
	var ah, cl, cm, cn, co, cp, y, cq, cr, cs, ct, cu, ai, aj, S, aS int32
	var aT, cv, cw, cx, cy, cz, cA, cB, aU, cC, cD, ak, aV, cE, cF, cG int32
	var al, am, cH, aW, cI, cJ, aX, cK, cL, cM, cN, cO, cP, cQ, z, cR int32
	var cS, cT, aY, cU, d, cV, aZ, cW, a0, cX, a1, T, U, cY, cZ, c0 int32
	var an, c1, c2, a2, a3, ao, o, p, c3, V, ap, aq, c4, c5, c6, ar int32
	var c7, c8, as, c9, a4, da, A, a5, a6, db, dc, dd, de, df, dg, dh int32
	var di, at, dj, t, B, C, D, E, dk, dl, dm, au, a7, a8, a9, ba int32
	var dn, do, dp, g, h, i, j, k, l, dq, dr, ds, dt, du, dv, F int32
	var dw, dx, dy int32
	_ = dc
	u = 0
	bb = m.G1
	if bb == 2 {
		goto g
	}
	w = l0
	av = u
	W = u
	n = u
	f = u
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	e = u
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	G = av
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	Z = G
	I = W
n:
	bC = m.G1
	aF = 0
	if base.B2i32(bC == aF)|base.B2i32(e == aF) != 0 {
		goto o
	}
	af = w
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	c = af
	aL = Z
	L = I
r:
	cc = m.G1
	if cc != 0 {
		goto s
	}
	s = base.B2i32(c == 0)
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	O = s
	P = L
v:
	ce = m.G1
	if O != 0 {
		goto w
	}
	aM = 1
x:
	if aM != 0 {
		goto y
	}
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	R = O
B:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	d = P
D:
	cV = m.G1
	if cV == 0 {
		goto E
	}
	T = R
	U = n
F:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	an = T
H:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	ao = an
	o = U
	p = f
J:
	c3 = m.G1
	if c3 == 0 {
		goto K
	}
	aq = ao
L:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
N:
	c6 = m.G1
	if c6 == 0 {
		goto O
	}
	ar = aq
P:
	c7 = m.G1
	c8 = m.G1
	if c8 != 0 {
		goto Q
	}
	as = c + 20
	if p&1 != 0 {
		goto R
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(as)))
	a4 = c9
S:
	da = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	A = as
	a5 = base.B2i32(da != 27862332)
T:
	if a5 != 0 {
		goto U
	}
	a6 = 1
V:
	if a6 != 0 {
		goto W
	}
X:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
Z:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
	at = c
ab:
	dj = m.G1
	if dj == 0 {
		goto ac
	}
	t = at
	B = A
	C = d
	D = o
	E = p
c:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 8) != 0 {
		goto ad
	}
ae:
	dm = m.G1
	if dm == 0 {
		goto af
	}
	au = t
	a7 = B
	a8 = C
	a9 = D
	ba = E
ag:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 9) != 0 {
		goto ah
	}
ai:
	dp = m.G1
	if dp == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = bg
	av = bk
	W = bh
	n = bi
	f = bj
	goto h
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = l
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = k
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 20
	m.StepsLeft = b
	return 0
i:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	e = br
	goto j
k:
	bt = m.G0
	aw = 16
	X = bt - aw
	m.G0 = X
	m.StepsLeft = b - 1
	ax = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ax
	bu = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	m.StepsLeft = b - 1
	bv = Fn10786(m, bu)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + aw
	G = base.B2i32(bv != 0)
	goto l
m:
	if G != 0 {
		c = w
		aL = G
		L = W
		goto r
	}
	bx = m.G0
	Y = bx - 16
	m.G0 = Y
	m.StepsLeft = b - 1
	ay = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ay
	by = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	az = Fn10810(m, by)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto ak
	}
	H = 0
al:
	m.G0 = Y + 16
	aA = 0
	aB = base.B2i32(H&1 == aA)
	if aB == aA {
		goto am
	}
	m.StepsLeft = b - 1
	bB = Fn9959(m, H)
	a = m.M
	b = m.StepsLeft
	aD = aB
	aE = bB
an:
	Z = aD
	I = aE
	goto n
ak:
	bz = *(*int32)(unsafe.Add(a, uint32(az+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+32)))
	H = bA
	goto al
am:
	aC = H << 8
	aD = aC
	aE = aC | 14
	goto an
o:
	J = 0
	bD = m.G1
	if bD == 2 {
		goto ao
	}
	K = w
	aa = I
	ab = J
	ac = J
	ad = 4387
	aG = J
ap:
	bO = m.G1
	if bO == 2 {
		goto aq
	}
	aH = J
ar:
	bV = m.G1
	if bV == 0 {
		goto as
	}
	ae = aG
at:
	bX = m.G1
	aI = 0
	if base.B2i32(bX == aI)|base.B2i32(aH == aI) != 0 {
		goto au
	}
	aJ = K
av:
	b0 = m.G1
	if b0 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ca = m.G1
	if ca == 1 {
		g = w
		h = Z
		i = I
		j = n
		k = f
		l = 0
		goto a
	}
	af = aK
	goto p
ao:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+20))
	K = bI
	aa = bJ
	ab = bK
	ac = bL
	ad = bM
	aG = bN
	goto ap
ax:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ae
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 24
	aK = 0
	goto d
aq:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aH = bU
	goto ar
as:
	m.StepsLeft = b - 1
	bW = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	ae = bW
	goto at
au:
	m.StepsLeft = b - 1
	bY = Fn4875(m, K, aa, ab, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ax
	}
	aJ = bY
	goto av
aw:
	aK = aJ
	goto d
q:
	m.StepsLeft = b
	return af
s:
	s = aL
	goto t
u:
	if s != 0 {
		t = c
		B = s
		C = L
		D = n
		E = f
		goto c
	}
	if c&3 != 0 {
		t = c
		B = s
		C = L
		D = n
		E = f
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N&2048 != 0 {
		t = c
		B = s
		C = N
		D = n
		E = f
		goto c
	}
	O = base.B2i32(N&16415 != 16389)
	P = N
	goto v
w:
	aM = ce
	goto x
y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(e == 1) != 0 {
		goto ay
	}
az:
	goto z
ay:
	m.StepsLeft = b - 1
	Fn9522(m, c)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cg = m.G1
	if cg == aN {
		g = c
		h = O
		i = P
		j = n
		k = f
		l = aN
		goto a
	}
	goto az
A:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	x = c + 4
b:
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q == 0 {
		goto aA
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if ci&8220 != 0 {
		goto aB
	}
	aQ = Q
aC:
	aR = aQ
aD:
	R = aR
	goto B
e:
	switch c {
	case 0:
		x = 28506244
		goto b
	default:
	case 2:
		goto aE
	case 6:
		goto aF
	}
	if c&1 != 0 {
		goto aG
	}
	aO = 28507740
aH:
	x = aO
	goto b
aF:
	x = 28506240
	goto b
aE:
	x = 28506236
	goto b
aG:
	aO = 28506172
	goto aH
aA:
	aR = 0
	goto aD
aB:
	aP = Q
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aP+20)))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if cj&8220 != 0 {
		aP = ag
		goto aI
	}
	aQ = ag
	goto aC
C:
	ah = 0
	cl = m.G1
	if cl == 2 {
		goto aJ
	}
	ai = R
	aj = 24
	S = 27862268
	aS = ah
	aT = ah
aK:
	cv = m.G1
	if cv == 2 {
		goto aL
	}
	aU = ah
aM:
	cC = m.G1
	if cC == 0 {
		goto aN
	}
	al = aS
	am = aT
aO:
	cH = m.G1
	aW = 0
	if base.B2i32(cH == aW)|base.B2i32(aU == aW) != 0 {
		goto aP
	}
	aX = S
aQ:
	cK = m.G1
	if cK == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cU = m.G1
	if cU == 1 {
		g = c
		h = R
		i = P
		j = n
		k = f
		l = 2
		goto a
	}
	d = aY
	goto D
aJ:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ai = cq
	aj = cr
	S = cs
	aS = cu
	aT = ct
	goto aK
aS:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = al
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	aY = 0
	goto f
aL:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aU = cB
	goto aM
aN:
	cD = m.G0
	ak = cD - 16
	m.G0 = ak
	m.StepsLeft = b - 1
	aV = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aV
	cE = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+12)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+328)))
	al = cG
	am = ak
	goto aO
aP:
	m.StepsLeft = b - 1
	cI = Fn5618(m, al, ai, aj, S)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aS
	}
	aX = cI
	goto aQ
aR:
	m.G0 = am + 16
	aY = aX
	goto f
E:
	aZ = d + 20
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	a0 = cW & 1
	if a0 != 0 {
		goto aT
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = cX
aU:
	T = a1
	U = a0
	goto F
aT:
	a1 = aZ
	goto aU
G:
	m.StepsLeft = b - 1
	cZ = Fn9427(m, T, 27862340, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		g = c
		h = T
		i = d
		j = U
		k = f
		l = 3
		goto a
	}
	an = cZ
	goto H
I:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c2&31 != 12 {
		au = c
		a7 = an
		a8 = d
		a9 = U
		ba = f
		goto ag
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a3 = a2 & -2
	ao = a3
	o = a3
	p = a2
	goto J
K:
	V = ao
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 27862268 {
		ar = V
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if ap != 0 {
		V = ap
		goto aV
	}
	aq = ap
	goto L
M:
	m.StepsLeft = b - 1
	Fn5081(m, o, 27862268)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		g = c
		h = aq
		i = d
		j = o
		k = p
		l = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	A = ar
	a5 = ar
	goto T
R:
	a4 = as
	goto S
U:
	a6 = c7
	goto V
W:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 5) != 0 {
		goto aW
	}
aX:
	goto X
aW:
	m.StepsLeft = b - 1
	dc = Fn9224(m, d)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		g = c
		h = A
		i = d
		j = o
		k = p
		l = 5
		goto a
	}
	goto aX
Y:
	m.StepsLeft = b - 1
	Fn9194(m, c, 4389, d)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		g = c
		h = A
		i = d
		j = o
		k = p
		l = 6
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	dh = Fn9214(m, c, d)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		g = c
		h = A
		i = d
		j = o
		k = p
		l = 7
		goto a
	}
	at = dh
	goto ab
ac:
	m.StepsLeft = b
	return at
ad:
	m.StepsLeft = b - 1
	Fn5185(m, t)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		g = t
		h = B
		i = C
		j = D
		k = E
		l = 8
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	Fn5082(m, au, 25185210)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		g = au
		h = a7
		i = a8
		j = a9
		k = ba
		l = 9
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, bo, bp, bq, br, bs, k, bt, bu, bv, bw, bx, by, bz, c, e int32
	var w, p, aD, aE, aF, bA, bB, bC, bD, bE, bF, bG, q, bH, bI, aG int32
	var aH, ao, i, P, bJ, aI, bK, bL, bM, bN, r, x, bO, aJ, bP, bQ int32
	var j, bR, Q, bS, aK, aL, bT, aM, bU, y, s, bV, aN, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, R, b4, b5, b6, b7, b8, b9, ca, cb, aO, aP int32
	var cc, cd, aQ, ce, cf, cg, ch, ci, cj, aR, ck, cl, cm, cn, co, aS int32
	var aT, cp, ap, cq, l, cr, aU, z, S, cs, aV, aq, ct, aW, aX, g int32
	var T, cu, aY, A, U, cv, aZ, ar, cw, a0, a1, a2, d, as, cx, cy int32
	var cz, cA, cB, cC, V, W, X, B, cD, cE, cF, f, cG, a3, cH, cI int32
	var cJ, at, cK, a4, a5, cL, a6, cM, au, av, cN, Y, cO, cP, cQ, cR int32
	var cS, Z, cT, cU, cV, cW, aa, a7, a8, a9, cX, cY, cZ, c0, c1, c2 int32
	var c3, aw, c4, c5, ax, ab, ac, ay, c6, ba, c7, c8, ad, c9, da, bb int32
	var bc, db, dc, bd, dd, be, bf, de, bg, bh, df, dg, dh, di, dj, dk int32
	var ae, dl, dm, dn, bi, do, az, dp, dq, af, dr, ds, dt, du, dv, t int32
	var dw, dx, dy, dz, dA, dB, n, C, ag, bj, bk, aA, dC, dD, dE, dF int32
	var dG, dH, dI, D, dJ, dK, bl, dL, dM, aB, u, dN, dO, ah, dP, bm int32
	var dQ, dR, E, dS, dT, F, dU, dV, bn, dW, ai, dX, dY, dZ, aC, d0 int32
	var d1, d2, aj, ak, al, am, an, d3, d4, d5, d6, d7, d8, v, d9, ea int32
	var eb, ec, h, ed, G, H, I, J, K, L, N, ee, ef, eg, eh, ei int32
	var ej, o, ek, el, em int32
	O = 0
	bo = m.G1
	if bo == 2 {
		goto q
	}
	c = l0
	e = l1
	w = l2
	p = l3
	aD = O
	aE = O
	aF = O
r:
	bA = m.G1
	if bA == 2 {
		goto s
	}
	q = O
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	ao = aD
	i = aE
	P = aF
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	r = ao
	x = P
x:
	bO = m.G1
	aJ = 0
	if base.B2i32(bO == aJ)|base.B2i32(q == aJ) != 0 {
		goto y
	}
	j = p
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	Q = w
B:
	bS = m.G1
	if bS == 0 {
		goto C
	}
	y = c
	s = Q
D:
	bV = m.G1
	if s != 0 {
		goto E
	}
	aN = 1
F:
	if aN != 0 {
		goto G
	}
	l = y
H:
	cr = m.G1
	if cr == 0 {
		goto I
	}
	g = l
	T = s
f:
	cu = m.G1
	if cu == 0 {
		goto J
	}
	a2 = g
K:
	d = a2
	as = T
h:
	cx = m.G1
	if cx == 0 {
		goto L
	}
	V = e
	W = as
	X = r
	B = x
M:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(q == 2) != 0 {
		goto N
	}
	f = X
O:
	cG = m.G1
	if cG == 0 {
		goto P
	}
	au = V
	av = W
Q:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(q == 3) != 0 {
		goto R
	}
	az = au
S:
	dp = m.G1
	if dp == 0 {
		goto T
	}
U:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(q == 4) != 0 {
		goto V
	}
W:
	h = f
a:
	ed = m.G1
	if ed == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 28
	bs = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+20))
	by = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = bt
	e = bz
	w = bu
	p = bv
	aD = bw
	aE = bx
	aF = by
	goto r
b:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = N
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = L
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 28
	m.StepsLeft = b
	return 0
s:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	q = bG
	goto t
u:
	bI = m.G0
	aG = bI - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ao = base.B2i32(aH != 524287)
	i = aG
	P = aH
	goto v
w:
	if ao == 0 {
		goto Y
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e+18))))
	if bK != 1 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bL != w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	bM = *(*int32)(unsafe.Add(a, _consts[86]))
	h = bM + P&524287*20
	goto a
Y:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	h = aI
	goto a
i:
	bN = *(*int32)(unsafe.Add(a, _consts[86]))
	r = 0
	x = bN + P&524287*20
	goto x
y:
	m.StepsLeft = b - 1
	bP = Fn9307(m, c, x, w, p)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		G = c
		H = e
		I = w
		J = p
		K = r
		L = x
		N = 0
		goto b
	}
	j = bP
	goto z
A:
	if j == 0 {
		h = r
		goto a
	}
	Q = base.B2i32(c == 0)
	goto B
C:
	if Q != 0 {
		g = c
		T = Q
		goto f
	}
	aK = c & 3
	if aK != 0 {
		g = c
		T = aK
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = base.B2i32(aL&127007 != 53274)
	if aL&127007 != 53274 {
		g = c
		T = bT
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	y = aM
	s = base.B2i32(bU&30 != 2)
	goto D
E:
	aN = bV
	goto F
G:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(q == 1) != 0 {
		goto Z
	}
	ap = y
aa:
	cq = m.G1
	if cq == 0 {
		d = ap
		as = s
		goto h
	}
	l = ap
	goto H
Z:
	bX = m.G1
	if bX == 2 {
		goto ab
	}
	R = y
ac:
	b4 = m.G1
	b5 = m.G1
	if b5 == 2 {
		goto ad
	}
	aO = 0
ae:
	if base.B2i32(b4 == 0)|base.B2i32(aO == 0) != 0 {
		goto af
	}
	aQ = R
ag:
	ce = m.G1
	if ce == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aT = 1
	cp = m.G1
	if cp == aT {
		G = y
		H = e
		I = s
		J = j
		K = r
		L = x
		N = aT
		goto b
	}
	ap = aS
	goto aa
ab:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	R = b3
	goto ac
ai:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aR
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = R
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aR
	aS = 0
	goto j
ad:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aO = cb
	goto ae
af:
	aP = 1
	m.StepsLeft = b - 1
	cc = Fn4407(m, R, aP, 10)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == aP {
		goto ai
	}
	aQ = cc
	goto ag
ah:
	aS = aQ
	goto j
I:
	if l == 0 {
		goto k
	}
	if l&3 != 0 {
		goto k
	}
	z = l + 4
c:
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if S == 0 {
		goto aj
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if cs&8220 != 0 {
		goto ak
	}
	aW = S
al:
	aX = aW
am:
	d = aX
	as = s
	goto h
k:
	switch l {
	case 0:
		z = 28506244
		goto c
	default:
	case 2:
		goto an
	case 6:
		goto ao
	}
	if l&1 != 0 {
		goto ap
	}
	aU = 28507740
aq:
	z = aU
	goto c
ao:
	z = 28506240
	goto c
an:
	z = 28506236
	goto c
ap:
	aU = 28506172
	goto aq
aj:
	aX = 0
	goto am
ak:
	aV = S
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if ct&8220 != 0 {
		aV = aq
		goto ar
	}
	aW = aq
	goto al
J:
	if g == 0 {
		goto l
	}
	if g&3 != 0 {
		goto l
	}
	A = g + 4
d:
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if U == 0 {
		goto as
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if cv&8220 != 0 {
		goto at
	}
	a0 = U
au:
	a1 = a0
av:
	a2 = a1
	goto K
l:
	switch g {
	case 0:
		A = 28506244
		goto d
	default:
	case 2:
		goto aw
	case 6:
		goto ax
	}
	if g&1 != 0 {
		goto ay
	}
	aY = 28507740
az:
	A = aY
	goto d
ax:
	A = 28506240
	goto d
aw:
	A = 28506236
	goto d
ay:
	aY = 28506172
	goto az
as:
	a1 = 0
	goto av
at:
	aZ = U
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aZ+20)))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if cw&8220 != 0 {
		aZ = ar
		goto aA
	}
	a0 = ar
	goto au
L:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if uint32(cz) <= uint32(cy) {
		h = r
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d+91))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e+18))))
	V = cC
	W = cA
	X = i + 15
	B = base.B2i32(uint32(cB) < 8)
	goto M
N:
	m.StepsLeft = b - 1
	cE = Fn9303(m, j, W, V, X, B)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		G = d
		H = V
		I = W
		J = j
		K = X
		L = B
		N = 2
		goto b
	}
	f = cE
	goto O
P:
	if f == 0 {
		h = f
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d+90))))
	if uint32(a3) <= uint32(cH) {
		goto m
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d+94))))
	if cI&16 != 0 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(d+90))) = uint8(a3)
m:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	if cJ != 1 {
		h = f
		goto a
	}
	at = d + 91
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	a4 = 1
	a5 = cK + a4
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(a5)
	cL = *(*int32)(unsafe.Add(a, _consts[88]))
	if base.B2i32(int32(uint32(cL)>>3)&a4 == 0) == 0 {
		h = f
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cM = base.B2i32(uint32(a6) < 8)
	if uint32(a6) < 8 {
		h = f
		goto a
	}
	au = cM
	av = a5
	goto Q
R:
	Y = 0
	cO = m.G1
	if cO == 2 {
		goto aB
	}
	aa = d
	a7 = Y
	a8 = Y
	a9 = Y
aC:
	cX = m.G1
	if cX == 2 {
		goto aD
	}
	aw = Y
aE:
	c4 = m.G1
	if c4 == 0 {
		goto aF
	}
	ab = a7
	ac = a8
	ay = a9
aG:
	c6 = m.G1
	ba = 0
	if base.B2i32(c6 == ba)|base.B2i32(aw == ba) != 0 {
		goto aH
	}
	ad = aa
aI:
	c9 = m.G1
	da = m.G1
	if da != 0 {
		goto aJ
	}
	bb = base.B2i32(ad == 2)
aK:
	if bb != 0 {
		goto aL
	}
	bc = 1
aM:
	if bc != 0 {
		goto aN
	}
	bf = ab
aO:
	de = m.G1
	if de == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	do = m.G1
	if do == 1 {
		G = d
		H = au
		I = av
		J = j
		K = f
		L = B
		N = 3
		goto b
	}
	az = bi
	goto S
aB:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(Z)))
	cU = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = cT
	a7 = cV
	a8 = cW
	a9 = cU
	goto aC
o:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bh
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ab
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	bi = 0
	goto n
aD:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aw = c3
	goto aE
aF:
	c5 = m.G0
	ax = c5 - 16
	m.G0 = ax
	ab = 2
	ac = ax + 15
	ay = ax
	goto aG
aH:
	m.StepsLeft = b - 1
	c7 = Fn10564(m, aa, ac, 4924)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		bg = aa
		bh = 0
		goto o
	}
	ad = c7
	goto aI
aJ:
	bb = ac
	goto aK
aL:
	bc = c9
	goto aM
aN:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(aw == 1) != 0 {
		goto aQ
	}
	be = ab
aR:
	bf = be
	goto aO
aQ:
	m.StepsLeft = b - 1
	dc = Fn9518(m, ad)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dd = m.G1
	if dd == bd {
		bg = ad
		bh = bd
		goto o
	}
	be = dc
	goto aR
aP:
	m.G0 = ay + 16
	bi = bf
	goto n
T:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	goto U
V:
	af = 0
	dr = m.G1
	if dr == 2 {
		goto aS
	}
	n = 3
	C = 25346336
	ag = i
	bj = af
	bk = af
	aA = af
aT:
	dC = m.G1
	if dC == 2 {
		goto aU
	}
	D = af
aV:
	dJ = m.G1
	if dJ == 0 {
		goto aW
	}
	aB = bj
	u = bk
aX:
	dN = m.G1
	if dN == 0 {
		goto aY
	}
	ah = aB
aZ:
	dP = m.G1
	bm = 0
	if base.B2i32(dP == bm)|base.B2i32(D == bm) != 0 {
		goto a0
	}
	E = ah
a1:
	dS = m.G1
	if dS == 0 {
		goto a2
	}
	F = aA
a3:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(D == 1) != 0 {
		goto a4
	}
	ai = C
a5:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(D == 2) != 0 {
		goto a6
	}
	aC = n
a7:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(D == 3) != 0 {
		goto a8
	}
g:
	d2 = m.G1
	if d2 == 0 {
		goto a9
	}
p:
	ec = m.G1
	if ec == 1 {
		G = d
		H = az
		I = av
		J = j
		K = f
		L = B
		N = 4
		goto b
	}
	goto W
aS:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	dx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	n = dw
	C = dB
	ag = dx
	bj = dy
	bk = dz
	aA = dA
	goto aT
e:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = an
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = am
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 24
	goto p
aU:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	D = dI
	goto aV
aW:
	dK = m.G0
	bl = dK - 16
	m.G0 = bl
	m.StepsLeft = b - 1
	dL = Fn10981(m)
	a = m.M
	b = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aB = base.B2i32(dM == 2)
	u = bl
	goto aX
aY:
	if aB != 0 {
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, _consts[88]))
	if int32(uint32(dO)>>(uint(n)%32))&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ag
	ah = u + 12
	goto aZ
a0:
	m.StepsLeft = b - 1
	dQ = Fn11103(m, ah)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		aj = n
		ak = C
		al = ah
		am = aA
		an = 0
		goto e
	}
	E = dQ
	goto a1
a2:
	dT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	F = dT
	goto a3
a4:
	m.StepsLeft = b - 1
	dV = Fn5049(m, 0, E, F, C, ag)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dW = m.G1
	if dW == bn {
		aj = n
		ak = C
		al = E
		am = F
		an = bn
		goto e
	}
	ai = dV
	goto a5
a6:
	m.StepsLeft = b - 1
	dY = Fn5055(m, n)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		aj = n
		ak = ai
		al = E
		am = F
		an = 2
		goto e
	}
	aC = dY
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5054(m, ai, aC)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		aj = aC
		ak = ai
		al = E
		am = F
		an = 3
		goto e
	}
	goto g
a9:
	m.G0 = u + 16
	goto p
X:
	m.G0 = i + 16
	m.StepsLeft = b
	return h
}
func Fn9334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bK, bL, bM, bN, bO, d, bP, bQ, bR, bS, bT, bU, bV, bW, E int32
	var j, aB, aC, aD, aE, aF, W, bX, bY, bZ, b0, b1, b2, b3, k, b4 int32
	var b5, F, X, aG, aH, c, G, e, H, I, b6, aI, Y, aJ, aK, aL int32
	var Z, b7, b8, aM, b9, aa, ab, J, p, K, ca, aN, cb, cc, f, cd int32
	var ce, aO, cf, cg, ch, ci, cj, aP, ck, cl, L, aQ, cm, cn, ac, co int32
	var cp, cq, cr, cs, ct, cu, cv, aR, cw, cx, aS, cy, cz, cA, cB, cC int32
	var cD, cE, aT, cF, cG, cH, aU, aV, cI, g, cJ, l, cK, cL, y, cM int32
	var z, cN, cO, cP, cQ, cR, N, cS, cT, cU, cV, A, aW, aX, aY, cW int32
	var cX, cY, cZ, c0, c1, c2, aZ, c3, c4, a0, a1, a2, a3, c5, a4, a5 int32
	var a6, c6, c7, c8, ad, a7, ae, af, ag, a8, a9, ah, c9, ba, da, db int32
	var dc, dd, de, df, dg, dh, O, di, dj, dk, bb, dl, ai, dm, q, B int32
	var dn, bc, P, Q, do, bd, be, dp, aj, dq, dr, ds, dt, du, ak, dv int32
	var dw, dx, C, bf, bg, dy, dz, dA, dB, dC, dD, dE, bh, dF, bi, dG int32
	var R, S, dH, bj, al, dI, dJ, n, dK, am, bk, dL, bl, bm, dM, dN int32
	var dO, dP, dQ, dR, an, dS, dT, dU, bn, dV, bo, bp, ao, dW, ap, T int32
	var dX, bq, dY, dZ, d0, d1, d2, br, bs, aq, o, ar, U, d3, d4, as int32
	var d5, bt, at, au, bu, d6, D, d7, d8, V, d9, av, ea, bv, bw, bx int32
	var by, bz, bA, aw, eb, ax, bB, ay, bC, bD, bE, ec, ed, ee, ef, eg int32
	var eh, ei, ej, az, ek, el, em, en, eo, ep, eq, bF, er, bG, es, aA int32
	var et, bH, bI, eu, ev, ew, ex, ey, ez, eA, bJ, eB, eC, eD, eE, eF int32
	var eG, eH, r, s, t, u, v, w, x, eI, eJ, eK, eL, eM, eN, h int32
	var eO, eP, eQ int32
	_ = dY
	i = 0
	bK = m.G1
	if bK == 2 {
		goto g
	}
	E = l0
	j = l1
	aB = i
	aC = i
	aD = i
	aE = i
	aF = i
	W = i
h:
	bX = m.G1
	if bX == 2 {
		goto i
	}
	k = i
j:
	b4 = m.G1
	if b4 == 0 {
		goto k
	}
	c = aB
	G = aC
	e = aD
	H = aE
	I = aF
l:
	b6 = m.G1
	if b6 == 0 {
		goto m
	}
	ab = G
	J = H
	p = I
	K = W
n:
	ca = m.G1
	aN = 0
	if base.B2i32(ca == aN)|base.B2i32(k == aN) != 0 {
		goto o
	}
	f = ab
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
r:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	g = J
t:
	cJ = m.G1
	if cJ != 0 {
		goto u
	}
	l = base.B2i32(g == 0)
v:
	cK = m.G1
	if cK == 0 {
		goto w
	}
	y = e
x:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	ai = j
z:
	dm = m.G1
	if dm == 0 {
		aq = ai
		o = f
		ar = y
		U = p
		goto A
	}
	q = ai
	B = y
B:
	dn = m.G1
	if dn == 0 {
		goto C
	}
	P = f
	Q = p
D:
	do = m.G1
	if do|P == 0 {
		goto E
	}
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	bo = P
G:
	bp = q
	ao = bo
H:
	dW = m.G1
	if dW == 0 {
		goto I
	}
	ap = bp
	T = ao
J:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	d0 = m.G1
	if d0 == 0 {
		goto M
	}
	br = T
	bs = Q
N:
	aq = ap
	o = br
	ar = B
	U = bs
A:
	d3 = m.G1
	if d3 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = U
	d4 = m.G0
	as = d4 - 16
	m.G0 = as
	if o == 0 {
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[53]))
	if d5 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn12697(m, o)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = as + 16
	av = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	ea = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(av+20))) = ea
	if g != 0 {
		ax = aq
		bB = o
		ay = av
		bC = g
		bD = U
		bE = l
		goto Q
	}
	bv = 1
R:
	bw = aq
	bx = o
	by = g
	bz = U
	bA = l
	aw = bv
S:
	eb = m.G1
	if eb == 0 {
		goto T
	}
	ax = bw
	bB = bx
	ay = aw
	bC = by
	bD = bz
	bE = bA
Q:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(k == 5) != 0 {
		goto U
	}
V:
	eH = m.G1
	if eH == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = bP
	j = bW
	aB = bQ
	aC = bR
	aD = bS
	aE = bT
	aF = bU
	W = bV
	goto h
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = x
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = w
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 32
	m.StepsLeft = b
	return 0
i:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	k = b3
	goto j
k:
	b5 = m.G0
	F = b5 - 48
	m.G0 = F
	X = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = X
	aG = X + 20
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = aH
	c = F
	G = aG
	e = X
	H = base.B2i32(E&3 == 0)
	I = aH
	goto l
m:
	aI = 0
	if H == aI {
		bw = j
		bx = G
		by = H
		bz = I
		bA = W
		aw = aI
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = I | 8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	aJ = 12
	aK = *(*int32)(unsafe.Add(a, uint32(e+aJ)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e+28)))
	Z = *(*int32)(unsafe.Add(a, uint32(aL+16)))
	b7 = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aL+aJ)))
	aM = base.B2i32(b7 != b8)
	if aM == Y {
		goto X
	}
	aa = Y
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aa
	ab = aa
	J = aM
	p = aK
	K = Z
	goto n
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	aa = b9
	goto Y
o:
	m.StepsLeft = b - 1
	cb = Fn5780(m, 98328)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		r = j
		s = ab
		t = e
		u = J
		v = p
		w = K
		x = 0
		goto a
	}
	f = cb
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	goto r
s:
	aO = 0
	cf = m.G1
	if cf == 2 {
		goto Z
	}
	L = f
	aQ = aO
aa:
	cm = m.G0
	cn = m.G1
	if cn != 0 {
		goto ab
	}
	ac = cm
ac:
	co = m.G1
	cp = m.G1
	if cp == 2 {
		goto ad
	}
	aR = aO
ae:
	if base.B2i32(co == 0)|base.B2i32(aR == 0) != 0 {
		goto af
	}
	aS = L
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aV = 1
	cI = m.G1
	if cI == aV {
		r = j
		s = f
		t = e
		u = J
		v = p
		w = K
		x = aV
		goto a
	}
	g = aU
	goto t
ai:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = L
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ac
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	aU = 0
	goto d
Z:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aP)))
	cl = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	L = ck
	aQ = cl
	goto aa
ab:
	ac = aQ
	goto ac
ad:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aR = cv
	goto ae
af:
	m.StepsLeft = b - 1
	cw = Fn12365(m, L)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ai
	}
	aS = cw
	goto ag
ah:
	m.G0 = ac
	aU = aS
	goto d
u:
	l = K
	goto v
w:
	if l != 0 {
		q = j
		B = e
		goto B
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	y = cL
	goto x
y:
	z = 0
	cN = m.G1
	if cN == 2 {
		goto aj
	}
	A = y
	aW = z
	aX = z
	aY = z
ak:
	cW = m.G1
	if cW == 2 {
		goto al
	}
	aZ = z
am:
	c3 = m.G1
	c4 = m.G1
	if c4 != 0 {
		goto an
	}
	a0 = 12
	a1 = *(*int32)(unsafe.Add(a, uint32(A+a0)))
	a2 = 16
	a3 = a1 + a2
	c5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(A+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+a2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(a6+44)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a5+a0)))
	if c6 == c7 {
		goto ao
	}
	ad = a4
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(a1+20)))
	ae = c5
	af = a7
	ag = ad
	a8 = base.B2i32(ad == a7)
aq:
	if a8 != 0 {
		goto ar
	}
	a9 = 1
as:
	ah = 0
	c9 = m.G1
	if base.B2i32(c9 == ah)|base.B2i32(aZ == ah) != 0 {
		goto at
	}
	ba = ah
au:
	if ba != 0 {
		goto av
	}
aw:
	db = m.G1
	if db == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dl = m.G1
	if dl == 1 {
		r = j
		s = f
		t = y
		u = g
		v = p
		w = l
		x = 2
		goto a
	}
	ai = bb
	goto z
aj:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 16
	cR = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	cT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(N)+12))
	A = cS
	aW = cV
	aX = cT
	aY = cU
	goto ak
ay:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(O))) = A
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ae
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	bb = 0
	goto e
al:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aZ = c2
	goto am
an:
	ae = aW
	af = aX
	ag = aY
	a8 = z
	goto aq
ao:
	c8 = *(*int32)(unsafe.Add(a, uint32(a6+48)))
	ad = c8
	goto ap
ar:
	a9 = c3
	goto as
at:
	ba = a9
	goto au
av:
	m.StepsLeft = b - 1
	Fn11449(m, A, af, ag)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto ay
	}
	goto aw
ax:
	bb = ae
	goto e
C:
	bc = c + 16
	*(*int32)(unsafe.Add(a, uint32(B+12))) = bc
	P = base.B2i32(q+1073741824 < 0)
	Q = bc
	goto D
E:
	bd = 1
	be = q << (uint(bd) % 32)
	bp = be
	ao = be | bd
	goto H
F:
	aj = 0
	dq = m.G1
	if dq == 2 {
		goto az
	}
	C = q
	bf = aj
	bg = aj
aA:
	dy = m.G1
	if dy == 2 {
		goto aB
	}
	bh = aj
aC:
	dF = m.G1
	if dF == 0 {
		goto aD
	}
	R = bf
	S = bg
aE:
	dH = m.G1
	bj = 0
	if base.B2i32(dH == bj)|base.B2i32(bh == bj) != 0 {
		goto aF
	}
	n = R
aG:
	dK = m.G1
	if dK == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dV = m.G1
	if dV == 1 {
		r = q
		s = P
		t = B
		u = g
		v = Q
		w = l
		x = 3
		goto a
	}
	bo = bn
	goto G
az:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 12
	du = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(ak)))
	dw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	C = dv
	bf = dw
	bg = dx
	goto aA
aI:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(an))) = C
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = S
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	bn = 0
	goto f
aB:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bh = dE
	goto aC
aD:
	bi = C >> 31
	dG = *(*int32)(unsafe.Add(a, _consts[73]))
	R = dG
	S = bi ^ C - bi
	goto aE
aF:
	al = 1
	m.StepsLeft = b - 1
	dI = Fn4179(m, R, al, al)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == al {
		goto aI
	}
	n = dI
	goto aG
aH:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if am&16384 != 0 {
		goto aJ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n+16)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = S
	bl = am
	bm = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = bm
	if C < 0 {
		goto aL
	}
aM:
	bn = n
	goto f
aJ:
	bk = am&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	bl = bk
	bm = S
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(n))) = bl & -8193
	goto aM
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	ap = 0
	T = c + 12
	goto J
K:
	bq = 1
	m.StepsLeft = b - 1
	dY = Fn11059(m, E, bq, T, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == bq {
		r = ap
		s = T
		t = B
		u = g
		v = Q
		w = l
		x = 4
		goto a
	}
	goto L
M:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	br = d2
	bs = d1
	goto N
O:
	bv = ar
	goto R
P:
	bt = *(*int32)(unsafe.Add(a, _consts[44]))
	if bt == 0 {
		goto aN
	}
	D = bt
aO:
	if D == 0 {
		V = D
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[58]))
	if d7 != 0 {
		V = D
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(D+328)))
	m.StepsLeft = b - 1
	Fn5705(m, d8, o)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	d9 = Fn5587(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5705(m, d9, o)
	a = m.M
	b = m.StepsLeft
	goto c
aN:
	m.StepsLeft = b - 1
	at = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	au = 0
	if at == au {
		V = au
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if bu == 0 {
		V = au
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	D = d6
	goto aO
T:
	m.G0 = c + 48
	m.StepsLeft = b
	return aw
U:
	ed = m.G1
	if ed == 2 {
		goto aP
	}
	az = ay
aQ:
	ek = m.G1
	if ek == 2 {
		goto aR
	}
	bF = 0
aS:
	er = m.G1
	if er == 0 {
		goto aT
	}
	aA = az
aU:
	et = m.G1
	bH = 0
	if base.B2i32(et == bH)|base.B2i32(bF == bH) != 0 {
		goto aV
	}
aW:
	ev = m.G1
	if ev == 0 {
		goto aX
	}
aY:
	eG = m.G1
	if eG == 1 {
		r = ax
		s = bB
		t = ay
		u = bC
		v = bD
		w = bE
		x = 5
		goto a
	}
	goto V
aP:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	az = ej
	goto aQ
aZ:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bJ = 4
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + bJ
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = aA
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + bJ
	goto aY
aR:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bF = eq
	goto aS
aT:
	bG = *(*int32)(unsafe.Add(a, uint32(az+12)))
	*(*int32)(unsafe.Add(a, uint32(bG+16))) = ax
	es = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	aA = es
	goto aU
aV:
	bI = 1
	m.StepsLeft = b - 1
	Fn12366(m, aA, bI)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bI {
		goto aZ
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9455(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bH, bI, bJ, bK, bL, d, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, Y, C, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, bY int32
	var bZ, b0, b1, b2, b3, b4, D, b5, aJ, aK, aL, j, aM, E, s, t int32
	var F, n, u, v, w, x, b6, Z, aN, b7, aO, b8, aP, aa, h, b9 int32
	var ca, cb, G, cc, aQ, cd, ce, ab, cf, aR, ac, aS, aT, aU, aV, k int32
	var cg, aW, ch, ci, aX, aY, aZ, a0, ad, ae, a1, a2, o, p, cj, a3 int32
	var y, af, a4, g, q, ck, i, cl, a5, cm, c, cn, a6, H, co, z int32
	var cp, cq, cr, cs, ct, I, cu, cv, cw, cx, J, a7, a8, a9, cy, cz int32
	var cA, cB, cC, cD, cE, ba, cF, cG, ag, bb, bc, bd, be, bf, cH, K int32
	var cI, bg, L, bh, N, cJ, bi, cK, bj, bk, bl, bm, bn, cL, ah, ai int32
	var cM, bo, aj, cN, cO, cP, cQ, cR, cS, cT, cU, O, cV, cW, cX, bp int32
	var cY, cZ, bq, br, l, c0, bs, c1, c2, ak, c3, bt, c4, P, c5, A int32
	var c6, al, bu, am, bv, c7, Q, c8, an, c9, da, R, S, db, dc, dd int32
	var de, df, T, dg, dh, bw, di, r, dj, dk, U, dl, dm, dn, ao, do int32
	var bx, by, bz, bA, bB, B, V, W, dp, dq, bC, ap, bD, bE, X, dr int32
	var bF, bG, ds, aq, ar, as, at, au, av, aw, ax, ay, dt, du, dv, dw int32
	var dx, dy, e, dz, dA, dB int32
	var dC int64
	f = 0
	bH = m.G1
	if bH == 2 {
		goto m
	}
	Y = l0
	C = l1
	az = f
	aA = f
	aB = f
	aC = f
	aD = f
	aE = f
	aF = f
	aG = f
	aH = f
	aI = f
n:
	bY = m.G1
	if bY == 2 {
		goto o
	}
	D = f
p:
	b5 = m.G1
	if b5 == 0 {
		goto q
	}
	aL = az
	j = aD
	aM = aE
r:
	E = aL
	s = aA
	t = aB
	F = aC
	n = aM
	u = aF
	v = aG
	w = aH
	x = aI
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	aa = E
	h = F
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
	}
	G = aa
v:
	cc = m.G1
	aQ = 0
	if base.B2i32(cc == aQ)|base.B2i32(D == aQ) != 0 {
		goto w
	}
	ab = G
x:
	cf = m.G1
	if cf == 0 {
		goto y
	}
	aT = ab
	aU = n
z:
	aV = aT
	k = aU
A:
	cg = m.G1
	if cg == 0 {
		goto B
	}
	ad = aV
	ae = s
	a1 = u
	a2 = v
	o = w
	p = x
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	a3 = ad
E:
	y = a3
	af = ae
	a4 = t
	g = a1
	q = a2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = m.G1
	if ck != 0 {
		goto G
	}
	i = base.B2i32(k == g&2147483647)
H:
	cl = m.G1
	if cl == 0 {
		goto I
	}
	c = af
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	H = y
L:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(D == 1) != 0 {
		goto M
	}
N:
	cZ = m.G1
	if cZ == 0 {
		goto O
	}
	P = H
P:
	c5 = m.G1
	if c5 == 0 {
		goto Q
	}
	U = i
R:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(D == 2) != 0 {
		goto S
	}
	ao = U
T:
	do = m.G1
	if do == 0 {
		goto U
	}
	bA = c
	bB = ao
V:
	B = P
	V = bA
	W = bB
c:
	dp = m.G1
	if dp == 0 {
		goto W
	}
	bE = V
X:
	X = bE
d:
	dr = m.G1
	if dr != 0 {
		goto Y
	}
	bF = 0
Z:
	bG = bF
aa:
	ds = m.G1
	if ds == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 48
	bL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = bM
	C = bX
	az = bN
	aA = bO
	aB = bP
	aC = bQ
	aD = bR
	aE = bS
	aF = bT
	aG = bU
	aH = bV
	aI = bW
	goto n
e:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = ay
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ax
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 48
	m.StepsLeft = b
	return 0
o:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	D = b4
	goto p
q:
	aJ = m.G0
	aK = aJ - 16
	m.G0 = aK
	aL = aJ
	j = aK
	aM = 0
	goto r
s:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Z
	aN = Z + 20
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	aO = b7 & 1
	if aO != 0 {
		goto ac
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = b8
ad:
	aa = aO
	h = aP
	goto t
ac:
	aP = aN
	goto ad
u:
	if n != 0 {
		aV = aa
		k = n
		goto A
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	G = cb
	goto v
w:
	m.StepsLeft = b - 1
	cd = m.T0[G].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aq = G
		ar = s
		as = t
		at = n
		au = u
		av = v
		aw = w
		ax = x
		ay = 0
		goto e
	}
	ab = cd
	goto x
y:
	aR = 2147483647
	ac = ab & aR
	if ac != 0 {
		goto ae
	}
	aS = aR
af:
	aT = ac
	aU = aS
	goto z
ae:
	aS = ac
	goto af
B:
	aW = h + 16
	ch = *(*int32)(unsafe.Add(a, uint32(aW)))
	ci = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aX = ci - 1
	aY = aX & k
	aZ = ch + aY<<3
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ad = base.B2i32(a0 == 0)
	ae = aZ
	a1 = a0
	a2 = aY
	o = aW
	p = aX
	goto C
D:
	if ad != 0 {
		X = ae
		goto d
	}
	a3 = 1
	goto E
G:
	i = a4
	goto H
I:
	if i != 0 {
		cm = *(*int32)(unsafe.Add(a, uint32(af+4)))
		c = cm
		goto J
	}
	a5 = base.B2i32(g < 0)
	if g < 0 {
		B = y
		V = a5
		W = i
		goto c
	}
	X = a5
	goto d
K:
	switch c {
	case 0, 1:
		B = y
		V = c
		W = i
		goto c
	case 2:
	default:
		P = y
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[44]))
	if a6 != 0 {
		E = a6
		s = c
		t = i
		F = h
		n = k
		u = g
		v = q
		w = o
		x = p
		goto b
	}
	H = j + 8
	goto L
M:
	z = 0
	cp = m.G1
	if cp == 2 {
		goto ag
	}
	J = H
	a7 = z
	a8 = z
	a9 = z
ah:
	cy = m.G1
	if cy == 2 {
		goto ai
	}
	ba = z
aj:
	cF = m.G1
	if cF == 0 {
		goto ak
	}
	bg = z
	L = a7
	bh = a8
	N = a9
al:
	cJ = m.G1
	if cJ == 0 {
		goto am
	}
	ai = bh
an:
	cM = m.G1
	bo = 0
	if base.B2i32(cM == bo)|base.B2i32(ba == bo) != 0 {
		goto ao
	}
f:
	cO = m.G1
	if cO == 0 {
		goto ap
	}
g:
	bp = 1
	cY = m.G1
	if cY == bp {
		aq = H
		ar = c
		as = i
		at = k
		au = g
		av = q
		aw = o
		ax = p
		ay = bp
		goto e
	}
	goto N
ag:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 16
	ct = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	cv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = cu
	a7 = cx
	a8 = cv
	a9 = cw
	goto ah
aq:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aj
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(O))) = J
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = L
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	goto g
ai:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	ba = cE
	goto aj
ak:
	cG = m.G0
	ag = cG - 16
	m.G0 = ag
	bb = *(*int32)(unsafe.Add(a, _consts[53]))
	bc = *(*int32)(unsafe.Add(a, _consts[44]))
	if bc != 0 {
		K = bc
		goto h
	}
	m.StepsLeft = b - 1
	bd = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bd
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(bd+28)))
	if bf == be {
		K = be
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	K = cH
h:
	cI = *(*int32)(unsafe.Add(a, uint32(bb+44)))
	bg = base.B2i32(K != cI)
	L = ag
	bh = K
	N = bb
	goto al
am:
	if bg == 0 {
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, _consts[44]))
	if bk != 0 {
		ah = bk
		goto i
	}
	m.StepsLeft = b - 1
	bl = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bl
	bm = 0
	bn = *(*int32)(unsafe.Add(a, uint32(bl+28)))
	if bn == bm {
		ah = bm
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	ah = cL
i:
	ai = ah
	goto an
ar:
	bi = N + 48
	cK = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = cK + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	goto f
ao:
	aj = 0
	m.StepsLeft = b - 1
	Fn11442(m, ai, N, aj, aj, J)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aq
	}
	goto f
ap:
	m.G0 = L + 16
	goto g
O:
	bq = *(*int32)(unsafe.Add(a, _consts[44]))
	if bq != 0 {
		E = bq
		s = c
		t = i
		F = h
		n = k
		u = g
		v = q
		w = o
		x = p
		goto b
	}
	br = j + 8
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	c0 = *(*int32)(unsafe.Add(a, uint32(l+184)))
	bs = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if c0 != bs {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l+188)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if c1 != c2 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10057(m, l, bs)
	a = m.M
	b = m.StepsLeft
j:
	ak = l + 48
	c3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	bt = c3 - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bt
	*(*int32)(unsafe.Add(a, uint32(br))) = bt
	c4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if c4 == 0 {
		goto as
	}
at:
	E = br
	s = c
	t = i
	F = h
	n = k
	u = g
	v = q
	w = o
	x = p
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(l+44))) = 0
	m.StepsLeft = b - 1
	Fn10039(m, l+40)
	a = m.M
	b = m.StepsLeft
	goto at
Q:
	if c&3 == 0 {
		goto au
	}
av:
	dj = *(*int32)(unsafe.Add(a, uint32(h+12)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+4)))
	U = dk
	goto R
au:
	A = 0
	c6 = m.G0
	al = c6 - 16
	m.G0 = al
	if c == A {
		r = A
		goto a
	}
	if c&3 != 0 {
		r = A
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, _consts[44]))
	if bu == 0 {
		goto aw
	}
	Q = bu
ax:
	if Q != 0 {
		goto ay
	}
az:
	an = Q
k:
	m.StepsLeft = b - 1
	c9 = Fn5587(m, an)
	a = m.M
	b = m.StepsLeft
	R = c9
aA:
	S = 0
	db = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if db == S {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+36)))
	if dd == R {
		goto l
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(R+16))))
	if de&128 == 0 {
		r = S
		goto a
	}
l:
	df = *(*int32)(unsafe.Add(a, uint32(R+1340)))
	if df == 0 {
		r = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(T+28))))
	if dg&1 == 0 {
		r = S
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(T+8)))
	dh = *(*int32)(unsafe.Add(a, uint32(T+4)))
	bw = base.I32_wrap_i64(int64(uint64(dC*base.I64_extend_i32_u(c-dh)) >> 48))
	di = *(*int32)(unsafe.Add(a, uint32(T+int32(uint32(bw)>>3)&8188+316)))
	r = int32(uint32(di^-1)>>(uint(bw)%32)) & 1
a:
	m.G0 = al + 16
	if r != 0 {
		B = P
		V = c
		W = r
		goto c
	}
	goto av
aB:
	da = *(*int32)(unsafe.Add(a, uint32(Q+328)))
	R = da
	goto aA
aw:
	m.StepsLeft = b - 1
	am = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	if am == 0 {
		an = A
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if bv == 0 {
		an = A
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	Q = c7
	goto ax
ay:
	c8 = *(*int32)(unsafe.Add(a, _consts[58]))
	if c8 == 0 {
		goto aB
	}
	goto az
S:
	m.StepsLeft = b - 1
	dm = m.T0[U].(func(*base.Module, int32, int32) int32)(m, C, c)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		aq = P
		ar = c
		as = U
		at = k
		au = g
		av = q
		aw = o
		ax = p
		ay = 2
		goto e
	}
	ao = dm
	goto T
U:
	bx = 0
	by = base.B2i32(ao == bx)
	if by == bx {
		goto aC
	}
	bz = base.B2i32(0 <= g)
	if 0 <= g {
		X = bz
		goto d
	}
	bA = bz
	bB = by
	goto V
aC:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 12
	bG = c
	goto aa
W:
	dq = *(*int32)(unsafe.Add(a, uint32(o)))
	bC = (B + q) & p
	ap = dq + bC<<3
	bD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bD != 0 {
		y = B + 1
		af = ap
		a4 = W
		g = bD
		q = bC
		goto F
	}
	bE = ap
	goto X
Y:
	bF = X
	goto Z
ab:
	m.G0 = j + 16
	m.StepsLeft = b
	return bG
}
func Fn9657(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aD, aE, aF, aG, aH, i, aI, aJ, aK, aL, aM, aN, e, f, J int32
	var Y, Z, t, aO, aP, aQ, aR, aS, aT, aU, g, aV, aW, K, w, c int32
	var aX, aa, ab, ac, L, N, aY, ad, aZ, a0, O, a1, d, ae, a2, af int32
	var x, y, a3, ag, ah, z, A, a4, ai, a5, a6, aj, a7, ak, B, a8 int32
	var al, am, an, a9, ba, P, bb, bc, bd, ao, C, D, E, be, bf, bg int32
	var Q, bh, bi, ap, aq, j, R, u, bj, F, bk, bl, ar, bm, as, at int32
	var G, h, au, av, bn, bo, bp, aw, H, bq, ax, ay, br, bs, k, az int32
	var bt, bu, aA, S, bv, bw, bx, I, by, bz, bA, v, T, U, bB, bC int32
	var bD, bE, V, bF, bG, aB, W, X, aC, bH, bI, bJ, l, n, o, p int32
	var q, bK, bL, bM, bN, bO, bP, r, bQ, bR, bS int32
	s = 0
	aD = m.G1
	if aD == 2 {
		goto f
	}
	e = l0
	f = l1
	J = s
	Y = s
	Z = s
	t = s
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	g = s
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	w = Y
	c = Z
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	N = w
m:
	aY = m.G1
	ad = 0
	if base.B2i32(aY == ad)|base.B2i32(g == ad) != 0 {
		goto n
	}
	O = e
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
q:
	d = O
	ae = N
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	x = J
	y = ae
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	z = x
	A = y
v:
	a4 = m.G1
	if z != 0 {
		goto w
	}
	ai = 1
x:
	if ai != 0 {
		goto y
	}
	B = A
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	C = z
	D = B
	E = t
B:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	Q = C
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	aq = D
F:
	j = Q
	R = aq
	u = E
G:
	bj = m.G1
	if bj != 0 {
		goto H
	}
	F = base.B2i32(j == 3145728)
I:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto J
	}
	if F != 0 {
		aA = F
		S = R
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = 127
	at = int32(uint32(bm)>>22) & as
	G = at
	h = ar
	au = base.B2i32(at != as)
L:
	if au != 0 {
		goto M
	}
	av = 1
N:
	if av != 0 {
		goto O
	}
	H = G
P:
	bq = m.G1
	if bq == 0 {
		goto Q
	}
	aA = H
	S = h
K:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	I = aA
S:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
U:
	bA = m.G1
	if bA == 0 {
		goto V
	}
	v = I
	T = j
	U = S
b:
	bB = m.G1
	if bB == 0 {
		goto W
	}
	W = v
	X = T
	aC = U
X:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
Z:
	bJ = m.G1
	if bJ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = aI
	f = aN
	J = aJ
	Y = aK
	Z = aL
	t = aM
	goto g
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = q
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 24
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
	g = aU
	goto i
j:
	aW = m.G0
	K = aW - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = e
	w = base.B2i32(e == 0)
	c = K
	goto k
l:
	if w != 0 {
		L = w
		goto c
	}
	aa = e & 3
	if aa != 0 {
		L = aa
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = base.B2i32(ab&31 == 5)
	if ab&31 == 5 {
		d = e
		ae = ac
		goto r
	}
	L = ac
c:
	N = L
	goto m
n:
	m.StepsLeft = b - 1
	aZ = Fn7627(m, e, 5, 25250458, 3377)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		l = e
		n = J
		o = N
		p = t
		q = 0
		goto a
	}
	O = aZ
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	x = af & 3145728
	y = af
	goto t
u:
	if x != 0 {
		j = x
		R = y
		u = t
		goto G
	}
	ag = 127
	ah = int32(uint32(y)>>22) & ag
	z = base.B2i32(ah != ag)
	A = ah
	goto v
w:
	ai = a4
	goto x
y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 1) != 0 {
		goto ab
	}
	ak = A
ac:
	B = ak
	goto z
ab:
	m.StepsLeft = b - 1
	a6 = Fn4566(m, d)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a7 = m.G1
	if a7 == aj {
		l = d
		n = z
		o = A
		p = t
		q = aj
		goto a
	}
	ak = a6
	goto ac
A:
	al = d + 16
	am = 0
	if B < am {
		P = am
		goto d
	}
	an = B & 16777215
	a9 = *(*int32)(unsafe.Add(a, _consts[77]))
	if a9 <= an {
		P = 0
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(an<<4)+uint32(_consts[78])))
	P = ba
d:
	bb = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bc&32 != 0 {
		goto ad
	}
	ao = al
ae:
	C = ao
	D = P
	E = bb
	goto B
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = bd
	goto ae
C:
	m.StepsLeft = b - 1
	bf = Fn9497(m, C, E, D)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		l = d
		n = C
		o = D
		p = E
		q = 2
		goto a
	}
	Q = bf
	goto D
E:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = Q | bi&-3145729
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
	goto F
H:
	F = d
	goto I
J:
	G = F
	h = R
	au = u
	goto L
M:
	av = bk
	goto N
O:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 3) != 0 {
		goto af
	}
	aw = G
ag:
	H = aw
	goto P
af:
	m.StepsLeft = b - 1
	bo = Fn4566(m, h)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		l = G
		n = j
		o = h
		p = u
		q = 3
		goto a
	}
	aw = bo
	goto ag
Q:
	ax = 0
	if H < ax {
		k = ax
		goto e
	}
	ay = H & 16777215
	br = *(*int32)(unsafe.Add(a, _consts[77]))
	if br <= ay {
		k = 0
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ay<<4)+uint32(_consts[78])))
	k = bs
e:
	if j == 1048576 {
		goto ah
	}
	bu = base.B2i32(k != f)
	if k != f {
		v = k
		T = bu
		U = h
		goto b
	}
ai:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
ah:
	az = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bt = base.B2i32(az == 1)
	if az == 1 {
		goto ai
	}
	v = k
	T = bt
	U = h
	goto b
R:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	bx = *(*int32)(unsafe.Add(a, _consts[11]))
	I = bx
	goto S
T:
	m.StepsLeft = b - 1
	Fn5041(m, I, 25370548, c)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		l = I
		n = j
		o = S
		p = u
		q = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bC = *(*int32)(unsafe.Add(a, _consts[76]))
	bD = *(*int32)(unsafe.Add(a, _consts[90]))
	if bD == f {
		goto aj
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	V = bE
ak:
	bF = *(*int32)(unsafe.Add(a, _consts[90]))
	if bF == v {
		goto al
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aB = bG
am:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	W = c + 16
	X = bC
	aC = V
	goto X
aj:
	V = 25360722
	goto ak
al:
	aB = 25360722
	goto am
Y:
	m.StepsLeft = b - 1
	Fn5041(m, X, 25203596, W)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		l = W
		n = X
		o = aC
		p = u
		q = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aG, aH, aI, aJ, aK, c, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, g, G, H, U, V, W, X, Y, Z, aa, aV, aW, aX, aY, aZ int32
	var a0, a1, I, a2, a3, ab, ac, J, i, ad, a4, ae, n, af, ag, s int32
	var h, K, a5, ah, t, u, a6, a7, L, j, a8, o, v, e, a9, ba int32
	var w, bb, N, ai, aj, bc, bd, O, ak, be, bf, P, al, bg, bh, am int32
	var k, bi, x, an, p, y, bj, ao, bk, bl, Q, bm, z, A, q, bn int32
	var ap, aq, ar, R, r, l, bo, bp, bq, B, br, bs, as, bt, S, bu int32
	var at, T, bv, C, bw, au, bx, av, by, aw, bz, ax, ay, az, aA, D int32
	var E, F, bA, aB, bB, aC, aD, aE, aF, bC, bD, bE, bF, bG, bH, d int32
	var bI, bJ, bK int32
	f = 0
	aG = m.G1
	if aG == 2 {
		goto g
	}
	g = l0
	G = l1
	H = l2
	U = f
	V = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	I = f
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	J = U
	i = Y
	ad = aa
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	ae = X
	n = Z
n:
	af = J
	ag = V
	s = W
	h = ae
	K = ad
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	t = af
	u = ag
q:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	o = t
	v = u
	e = s
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	w = v
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	p = o
	y = w
w:
	bj = m.G1
	ao = 0
	if base.B2i32(bj == ao)|base.B2i32(I == ao) != 0 {
		goto x
	}
	Q = e
y:
	bm = m.G1
	if bm == 0 {
		R = p
		r = y
		l = Q
		goto d
	}
	z = p
	A = y
	q = Q
a:
	bn = m.G1
	if bn == 0 {
		goto z
	}
	aq = z
	ar = q
A:
	R = aq
	r = A
	l = ar
d:
	bo = m.G1
	if bo == 0 {
		goto B
	}
	B = R
C:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(I == 1) != 0 {
		goto D
	}
	S = B
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
	ay = S
	az = r
	aA = l
G:
	D = ay
	E = az
	F = aA
b:
	bA = m.G1
	if bA == 0 {
		goto H
	}
c:
	bB = m.G1
	if bB == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 40
	aK = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aL
	G = aU
	H = aM
	U = aN
	V = aO
	W = aP
	X = aQ
	Y = aR
	Z = aS
	aa = aT
	goto h
e:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aF
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = K
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 40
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
	I = a1
	goto j
k:
	a3 = m.G0
	ab = a3 - 16
	m.G0 = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	J = base.B2i32(ac <= 0)
	i = ab
	ad = ac
	goto l
m:
	if J != 0 {
		goto c
	}
	ae = 0
	n = g + 12
	goto n
p:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	t = ah
	u = base.B2i32(ah == 0)
	goto q
r:
	if u != 0 {
		D = t
		E = u
		F = s
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	L = 2
	j = *(*int32)(unsafe.Add(a, uint32(h+(a7<<(uint(L)%32)+t))))
	a8 = base.B2i32(uint32(j) < uint32(L))
	if uint32(j) < uint32(L) {
		D = j
		E = a8
		F = s
		goto b
	}
	o = j
	v = base.B2i32(uint32(j) < 350)
	e = int32(uint32(j) >> 1)
	goto s
t:
	if v != 0 {
		R = o
		r = v
		l = e
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, _consts[91]))
	w = base.B2i32(uint32(ba) <= uint32(e))
	goto u
v:
	if w != 0 {
		z = o
		A = w
		q = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	ai = int32(uint32(o) >> 10)
	aj = N + 20
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if bc&1 == 0 {
		goto K
	}
	O = aj
L:
	ak = 0
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(be) <= uint32(ai) {
		k = ak
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = *(*int32)(unsafe.Add(a, uint32(bf+ai<<2)))
	if P == 0 {
		k = ak
		goto f
	}
	al = P + 20
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if bg&1 != 0 {
		goto M
	}
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bh
N:
	k = am + e&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	bi = base.B2i32(k == 0)
	if k == 0 {
		z = bi
		A = k
		q = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	an = base.B2i32(x == 0)
	if x == 0 {
		z = x
		A = an
		q = e
		goto a
	}
	p = x
	y = an
	goto w
K:
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	O = bd
	goto L
M:
	am = al
	goto N
x:
	m.StepsLeft = b - 1
	bk = Fn9941(m, p)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		aC = p
		aD = y
		aE = e
		aF = 0
		goto e
	}
	Q = bk
	goto y
z:
	ap = q << 4
	aq = ap
	ar = ap | 15
	goto A
B:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	bq = *(*int32)(unsafe.Add(a, uint32(h+bp)))
	B = bq
	goto C
D:
	m.StepsLeft = b - 1
	bs = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l, B, H)
	a = m.M
	b = m.StepsLeft
	as = 1
	bt = m.G1
	if bt == as {
		aC = B
		aD = r
		aE = l
		aF = as
		goto e
	}
	S = bs
	goto E
F:
	at = S - 1
	switch at {
	case 0:
		goto c
	case 1:
	default:
		D = at
		E = r
		F = l
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	C = h + (T + bv<<2)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bw&1 == 0 {
		goto O
	}
P:
	av = g + 4
	by = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(av))) = by - aw
	*(*int32)(unsafe.Add(a, uint32(T+h))) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	ax = bz & aw
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	ay = C
	az = ax
	aA = T
	goto G
O:
	au = g + 8
	bx = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bx - 1
	goto P
H:
	aB = K - 1
	if aB != 0 {
		af = D
		ag = E
		s = F
		h = h + 4
		K = aB
		goto o
	}
	goto c
I:
	m.G0 = i + 16
	goto J
}
func Fn10274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a4, a5, a6, a7, a8, v, a9, ba, bb, bc, bd, d, i, j, aj int32
	var ak, be, bf, bg, bh, bi, bj, bk, f, bl, bm, H, I, al, g, c int32
	var J, am, bn, bo, bp, bq, an, ao, br, ap, aq, bs, bt, K, ar, z int32
	var k, w, bu, as, L, bv, bw, bx, by, bz, l, bA, bB, bC, bD, bE int32
	var bF, N, O, P, A, at, au, bG, bH, bI, bJ, bK, bL, bM, av, bN int32
	var bO, Q, aw, R, S, bP, ax, bQ, bR, ay, bS, bT, bU, bV, bW, bX int32
	var bY, n, bZ, b0, b1, az, b2, x, b3, T, o, U, b4, b5, aA, B int32
	var e, b6, h, b7, aB, V, b8, b9, ca, cb, cc, cd, aC, ce, cf, W int32
	var C, cg, ch, ci, cj, ck, cl, cm, aD, cn, co, aE, cp, aF, cq, cr int32
	var cs, ct, cu, cv, cw, cx, aG, cy, cz, cA, aH, cB, cC, aI, cD, cE int32
	var aJ, aK, aL, X, Y, cF, cG, cH, cI, cJ, cK, cL, cM, Z, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, aM, cV, cW, cX, cY, cZ, c0, c1, aN, c2 int32
	var c3, c4, c5, c6, c7, c8, D, aa, c9, da, aO, aP, aQ, aR, ab, db int32
	var aS, ac, ad, ae, dc, dd, E, de, df, dg, aT, af, ag, ah, dh, di int32
	var F, dj, dk, dl, aU, aV, aW, aX, dm, aY, dn, do, dp, dq, dr, aZ int32
	var ds, dt, ai, G, du, dv, dw, dx, dy, dz, dA, a0, dB, dC, a1, dD int32
	var a2, dE, dF, dG, dH, dI, dJ, dK, dL, a3, dM, dN, dO, dP, dQ, p int32
	var q, r, s, t, dR, dS, dT, dU, dV, dW, y, dX, dY, dZ int32
	u = 0
	a4 = m.G1
	if a4 == 2 {
		goto f
	}
	d = l0
	i = l1
	j = l2
	aj = u
	ak = u
g:
	be = m.G1
	if be == 2 {
		goto h
	}
	f = u
i:
	bl = m.G1
	if bl == 0 {
		goto j
	}
	g = aj
	c = ak
	J = u
	am = u
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	ao = J
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	z = i
	k = j
	w = g
o:
	bu = m.G1
	as = 0
	if base.B2i32(bu == as)|base.B2i32(f == as) != 0 {
		goto p
	}
	x = z
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	T = x
	o = k
	U = w
b:
	b4 = m.G1
	if b4 == 0 {
		goto s
	}
	B = T
	e = U
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	h = B
v:
	b7 = m.G1
	if b7 == 0 {
		goto w
	}
	V = d
x:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	aI = V
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	Y = aI
D:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	c8 = m.G1
	if c8 == 0 {
		goto G
	}
	D = Y
	aa = h
c:
	c9 = m.G1
	if c9 != 0 {
		goto H
	}
	da = *(*int32)(unsafe.Add(a, uint32(D+8)))
	aO = da
I:
	aP = aa
	aQ = o
	aR = e
	ab = aO
J:
	db = m.G1
	if db == 0 {
		goto K
	}
	aS = ab
	ac = aP
	ad = aQ
	ae = aR
L:
	dc = m.G1
	if dc == 0 {
		goto M
	}
	E = aS
N:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
P:
	dg = m.G1
	if dg == 0 {
		goto Q
	}
	aT = E
	af = ac
	ag = ad
	ah = ae
R:
	dh = m.G1
	if dh == 0 {
		goto S
	}
	F = aT
T:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
V:
	dl = m.G1
	if dl == 0 {
		goto W
	}
	aU = F
	aV = af
	aW = ag
	aX = ah
X:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
Z:
	dQ = m.G1
	if dQ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 20
	a8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = a9
	i = ba
	j = bb
	aj = bd
	ak = bc
	goto g
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = t
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	m.StepsLeft = b
	return 0
h:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	f = bk
	goto i
j:
	bm = m.G0
	H = bm - 32
	m.G0 = H
	I = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = I
	al = *(*int32)(unsafe.Add(a, uint32(I+28)))
	g = al
	c = H
	J = base.B2i32(al == d)
	am = I
	goto k
l:
	if J != 0 {
		aS = d
		ac = i
		ad = j
		ae = g
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+232)))
	if bp == d {
		aT = d
		af = i
		ag = j
		ah = g
		goto R
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	an = 3
	ao = base.B2i32(bq&an == an)
	goto m
n:
	if ao != 0 {
		T = i
		o = j
		U = g
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(am+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	aq = d + 220
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bs
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[47]))))
	*(*int32)(unsafe.Add(a, uint32(aq))) = c + 20
	if int32(uint32(bt)>>3)&1 != 0 {
		goto ab
	}
	K = ap
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	ar = c + 4
	z = ar
	k = ar
	w = K
	goto o
ab:
	K = 0
	goto ac
p:
	L = 0
	bv = m.G1
	if bv == 2 {
		goto ad
	}
	N = 4765
	O = z
	P = 4766
	A = k
	at = L
	au = L
ae:
	bG = m.G1
	if bG == 2 {
		goto af
	}
	av = L
ag:
	bN = m.G1
	if bN == 0 {
		goto ah
	}
	R = at
	S = au
ai:
	bP = m.G1
	ax = 0
	if base.B2i32(bP == ax)|base.B2i32(av == ax) != 0 {
		goto aj
	}
	ay = A
ak:
	bS = m.G1
	if bS == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b2 = m.G1
	if b2 == 1 {
		p = d
		q = z
		r = k
		s = w
		t = 0
		goto a
	}
	x = az
	goto q
ad:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+20))
	N = bA
	O = bB
	P = bC
	A = bD
	at = bF
	au = bE
	goto ae
am:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = R
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 24
	az = 0
	goto d
af:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	av = bM
	goto ag
ah:
	bO = m.G0
	Q = bO - 16
	m.G0 = Q
	m.StepsLeft = b - 1
	aw = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aw
	R = aw
	S = Q
	goto ai
aj:
	m.StepsLeft = b - 1
	bQ = Fn5258(m, R, N, O, P, A)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto am
	}
	ay = bQ
	goto ak
al:
	m.G0 = S + 16
	az = ay
	goto d
r:
	if x != 0 {
		T = x
		o = k
		U = w
		goto b
	}
	aP = x
	aQ = k
	aR = w
	ab = 2
	goto J
s:
	b5 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aA = *(*int32)(unsafe.Add(a, uint32(b5+76)))
	B = base.B2i32(aA == 2)
	e = aA
	goto t
u:
	if B != 0 {
		D = d
		aa = B
		goto c
	}
	h = base.B2i32(e&1 == 0)
	goto v
w:
	if h != 0 {
		aI = d
		goto B
	}
	switch e - 5 {
	case 0, 12:
		D = d
		aa = h
		goto c
	default:
	}
	aB = e >> 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	V = aB
	goto x
y:
	b9 = m.G1
	if b9 == 2 {
		goto an
	}
	W = 25345790
	C = c
ao:
	cg = m.G1
	if cg == 2 {
		goto ap
	}
	aD = 0
aq:
	cn = m.G1
	if cn == 0 {
		goto ar
	}
as:
	cp = m.G1
	aF = 0
	if base.B2i32(cp == aF)|base.B2i32(aD == aF) != 0 {
		goto at
	}
au:
	cr = m.G1
	if cr == 0 {
		goto av
	}
aw:
	aH = 1
	cB = m.G1
	if cB == aH {
		p = V
		q = h
		r = o
		s = e
		t = aH
		goto a
	}
	goto z
an:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	cf = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	W = ce
	C = cf
	goto ao
ax:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = W
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = C
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	goto aw
ap:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aD = cm
	goto aq
ar:
	co = m.G0
	aE = co - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = C
	goto as
at:
	m.StepsLeft = b - 1
	Fn5069(m, W, C)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ax
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cE = base.B2i32(e == 0)
	if e == 0 {
		X = cE
		goto e
	}
	aJ = e & 2
	if aJ != 0 {
		X = aJ
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = base.B2i32(aK&31 == 26)
	if aK&31 == 26 {
		aU = aL
		aV = h
		aW = o
		aX = e
		goto X
	}
	X = aL
e:
	Y = X
	goto D
E:
	cG = m.G1
	if cG == 2 {
		goto ay
	}
	Z = e
az:
	cN = m.G1
	cO = m.G1
	if cO == 2 {
		goto aA
	}
	aM = 0
aB:
	if base.B2i32(cN == 0)|base.B2i32(aM == 0) != 0 {
		goto aC
	}
aD:
	cW = m.G1
	if cW == 0 {
		goto aE
	}
aF:
	c7 = m.G1
	if c7 == 1 {
		p = Y
		q = h
		r = o
		s = e
		t = 2
		goto a
	}
	goto F
ay:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	Z = cM
	goto az
aG:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + aN
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = Z
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + aN
	goto aF
aA:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aM = cU
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5239(m, Z, 6, 10)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aO = D
	goto I
K:
	m.G0 = c + 32
	m.StepsLeft = b
	return ab
M:
	dd = *(*int32)(unsafe.Add(a, _consts[93]))
	E = dd
	goto N
O:
	m.StepsLeft = b - 1
	Fn5041(m, E, 25293470, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		p = E
		q = ac
		r = ad
		s = ae
		t = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	di = *(*int32)(unsafe.Add(a, _consts[93]))
	F = di
	goto T
U:
	m.StepsLeft = b - 1
	Fn5041(m, F, 25293543, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		p = F
		q = af
		r = ag
		s = ah
		t = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aY = 0
	dn = m.G1
	if dn == 2 {
		goto aH
	}
	ai = 25345743
	G = aY
aI:
	du = m.G1
	if du == 2 {
		goto aJ
	}
	a0 = aY
aK:
	dB = m.G1
	if dB == 0 {
		goto aL
	}
aM:
	dD = m.G1
	a2 = 0
	if base.B2i32(dD == a2)|base.B2i32(a0 == a2) != 0 {
		goto aN
	}
aO:
	dF = m.G1
	if dF == 0 {
		goto aP
	}
aQ:
	dP = m.G1
	if dP == 1 {
		p = aU
		q = aV
		r = aW
		s = aX
		t = 5
		goto a
	}
	goto Z
aH:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dt = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ai = ds
	G = dt
	goto aI
aR:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ai
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = G
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	goto aQ
aJ:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	a0 = dA
	goto aK
aL:
	dC = m.G0
	a1 = dC - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = G
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5069(m, ai, G)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aR
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5072(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10977(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bU, bV, bW, bX, bY, v, bZ, b0, b1, b2, b3, b4, d, c, a3 int32
	var a4, w, ai, b5, b6, b7, b8, b9, ca, cb, i, cc, cd, a5, E, t int32
	var ce, a6, cf, a7, aj, cg, ch, ci, cj, ck, cl, cm, h, cn, co, cp int32
	var cq, cr, cs, ct, N, cu, ak, cv, a8, a9, ba, cw, cx, bb, O, cy int32
	var bc, cz, cA, P, cB, bd, cC, cD, Q, cE, be, cF, cG, al, am, cH int32
	var cI, cJ, cK, cL, bf, cM, cN, cO, cP, cQ, cR, cS, R, cT, cU, S int32
	var cV, an, F, cW, ao, bg, cX, cY, ap, bh, cZ, c0, aq, bi, c1, c2 int32
	var bj, T, ar, as, bk, c3, c4, u, at, c5, U, c6, c7, c8, c9, da int32
	var G, db, dc, dd, de, df, H, x, bl, bm, au, dg, dh, di, dj, dk int32
	var dl, dm, V, dn, do, bn, dp, dq, av, k, dr, W, ds, bo, dt, du int32
	var X, dv, dw, Y, dx, dy, bp, dz, aw, dA, dB, dC, ax, ay, az, dD int32
	var bq, dE, dF, dG, aA, aB, aC, aD, aE, dH, dI, dJ, dK, dL, dM, I int32
	var dN, dO, dP, br, dQ, J, dR, bs, dS, dT, e, dU, dV, bt, dW, Z int32
	var bu, bv, dX, dY, dZ, K, d0, aF, bw, y, d1, d2, aG, aH, bx, by int32
	var bz, aI, d3, bA, d4, d5, d6, bB, d7, d8, bC, bD, aa, ab, ac, d9 int32
	var bE, ea, eb, bF, ec, bG, aJ, aK, aL, ed, ee, ad, ef, eg, eh, j int32
	var g, l, n, ei, ae, ej, aM, L, ek, aN, bH, el, em, aO, bI, en int32
	var eo, aP, bJ, ep, eq, bK, af, er, aQ, bL, aR, es, aS, et, eu, ev int32
	var ew, ex, aT, ey, ez, eA, f, aU, bM, eB, eC, eD, eE, eF, eG, eH int32
	var ag, eI, bN, z, bO, eJ, aV, eK, bP, bQ, aW, eL, bR, eM, eN, ah int32
	var eO, A, B, eP, eQ, bS, eR, bT, aX, aY, eS, eT, eU, aZ, a0, a1 int32
	var eV, eW, eX, eY, eZ, e0, a2, e1, e2, e3, e4, e5, o, p, q, r int32
	var s, e6, e7, e8, e9, fa, fb, C, fc, fd, fe int32
	_ = dE
	D = 0
	bU = m.G1
	if bU == 2 {
		goto q
	}
	d = l0
	c = l1
	a3 = D
	a4 = D
	w = D
	ai = D
r:
	b5 = m.G1
	if b5 == 2 {
		goto s
	}
	i = D
t:
	cc = m.G1
	if cc == 0 {
		goto u
	}
	E = a3
	t = a4
v:
	ce = m.G1
	if E != 0 {
		goto w
	}
	a6 = 1
x:
	if a6 != 0 {
		goto y
	}
	bG = d
	aJ = c
	aK = E
	aL = w
z:
	ed = m.G1
	if ed == 0 {
		goto A
	}
	ad = bG
B:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(i == 6) != 0 {
		goto C
	}
D:
	eh = m.G1
	if eh == 0 {
		goto E
	}
	j = ad
	g = aJ
	l = aK
	n = aL
b:
	ei = m.G1
	if ei == 0 {
		goto F
	}
	aR = g
G:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(i == 7) != 0 {
		goto H
	}
I:
	e5 = m.G1
	if e5 == 0 {
		goto J
	}
	m.StepsLeft = b
	return
q:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 24
	bY = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = bZ
	c = b4
	a3 = b0
	a4 = b1
	w = b2
	ai = b3
	goto r
a:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = s
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ai
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 24
	m.StepsLeft = b
	return
s:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	i = cb
	goto t
u:
	cd = m.G0
	a5 = cd - 16
	m.G0 = a5
	E = base.B2i32(d == 2)
	t = a5
	goto v
w:
	a6 = ce
	goto x
y:
	cf = m.G1
	a7 = 0
	if base.B2i32(cf == a7)|base.B2i32(i == a7) != 0 {
		goto K
	}
L:
	cS = m.G1
	if cS != 0 {
		goto M
	}
	R = c - 2897
N:
	cT = m.G1
	if cT == 0 {
		goto O
	}
	at = R
P:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(i == 1) != 0 {
		goto Q
	}
R:
	J = at
h:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 2) != 0 {
		goto S
	}
	e = w
T:
	dU = m.G1
	dV = m.G1
	if dV != 0 {
		goto U
	}
	if e == 0 {
		j = d
		g = c
		l = J
		n = e
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	Z = bt
	bu = base.B2i32(dW&15 != 11)
V:
	if bu != 0 {
		goto W
	}
	bv = 1
X:
	if bv != 0 {
		goto Y
	}
	y = Z
Z:
	d1 = m.G1
	if d1 == 0 {
		goto aa
	}
	aI = y
ab:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(i == 4) != 0 {
		goto ac
	}
ad:
	d5 = m.G1
	if d5 == 0 {
		goto ae
	}
	aa = d
	ab = c
	ac = aI
af:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(i == 5) != 0 {
		goto ag
	}
	bF = aa
ah:
	ec = m.G1
	if ec == 0 {
		goto ai
	}
	bG = bF
	aJ = ab
	aK = ac
	aL = e
	goto z
K:
	aj = 0
	cg = m.G1
	if cg == 2 {
		goto aj
	}
	h = d
ak:
	cn = m.G1
	if cn == 2 {
		goto al
	}
	N = aj
am:
	cu = m.G1
	if cu != 0 {
		goto an
	}
	ak = base.B2i32(h == 0)
ao:
	cv = m.G1
	if cv == 0 {
		goto ap
	}
	a9 = ak
	ba = aj
aq:
	cw = m.G1
	if cw == 0 {
		goto ar
	}
	O = h
as:
	cy = m.G1
	bc = 0
	if base.B2i32(cy == bc)|base.B2i32(N == bc) != 0 {
		goto at
	}
au:
	cA = m.G1
	if cA == 0 {
		goto av
	}
	P = O
aw:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(N == 1) != 0 {
		goto ax
	}
ay:
	cD = m.G1
	if cD == 0 {
		goto i
	}
	Q = P
j:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(N == 2) != 0 {
		goto az
	}
aA:
	cG = m.G1
	if cG == 0 {
		goto aB
	}
i:
	cR = m.G1
	if cR == 1 {
		o = d
		p = c
		q = E
		r = w
		s = 0
		goto a
	}
	goto L
aj:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	h = cm
	goto ak
e:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = am
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + bf
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = al
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + bf
	goto i
al:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	N = ct
	goto am
an:
	ak = aj
	goto ao
ap:
	if ak != 0 {
		Q = h
		goto j
	}
	if h&3 != 0 {
		Q = h
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = a8
	ba = base.B2i32(a8&2048 == 0)
	goto aq
ar:
	if ba != 0 {
		P = h
		goto aw
	}
	if a9&8223 == 8194 {
		goto aC
	}
	bb = h
aD:
	O = bb
	goto as
aC:
	cx = *(*int32)(unsafe.Add(a, uint32(h+68)))
	bb = cx
	goto aD
at:
	m.StepsLeft = b - 1
	Fn5185(m, O)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		al = O
		am = 0
		goto e
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn4368(m, P)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cC = m.G1
	if cC == bd {
		al = P
		am = bd
		goto e
	}
	goto ay
az:
	be = 2
	m.StepsLeft = b - 1
	Fn5044(m, Q, be)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		al = Q
		am = be
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	R = E
	goto N
O:
	switch R {
	case 0, 16:
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		J = R
		goto h
	default:
	}
	if c == 3281 {
		goto k
	}
	cU = base.B2i32(c != 3233)
	if c != 3233 {
		J = cU
		goto h
	}
k:
	S = 0
	cV = m.G0
	an = cV - 16
	if 174 < uint32(c) {
		goto aE
	}
	F = c
aF:
	if F == 0 {
		u = S
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(cW) <= uint32(F) {
		u = S
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ao
	bg = ao + 20
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if cX&1 == 0 {
		goto aG
	}
	ap = bg
aH:
	bh = int32(uint32(F) >> 9)
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(cZ) <= uint32(bh) {
		T = S
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(c0+bh<<2)))
	if aq == 0 {
		T = S
		goto l
	}
	bi = aq + 20
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if c1&1 == 0 {
		goto aI
	}
	bj = bi
aJ:
	T = bj + F&511<<3 + 8
l:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = an + 12
	ar = 0
	if T == ar {
		u = ar
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if as == 0 {
		u = ar
		goto c
	}
	bk = as + 16
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if c3&32 == 0 {
		u = bk
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	u = c4
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	at = u
	goto P
aE:
	F = int32(uint32(c) >> 4)
	goto aF
aG:
	cY = *(*int32)(unsafe.Add(a, uint32(bg)))
	ap = cY
	goto aH
aI:
	c2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = c2
	goto aJ
Q:
	U = 0
	c6 = m.G1
	if c6 == 2 {
		goto aK
	}
	H = 25195904
	x = t
	bl = U
	bm = U
	au = U
aL:
	dg = m.G1
	if dg == 2 {
		goto aM
	}
	V = U
aN:
	dn = m.G1
	if dn == 0 {
		goto aO
	}
	av = bl
	k = bm
aP:
	dr = m.G1
	if dr == 0 {
		goto aQ
	}
	W = av
aR:
	ds = m.G1
	bo = 0
	if base.B2i32(ds == bo)|base.B2i32(V == bo) != 0 {
		goto aS
	}
	X = W
aT:
	dv = m.G1
	if dv == 0 {
		goto aU
	}
	Y = au
aV:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(V == 1) != 0 {
		goto aW
	}
	aw = x
aX:
	dA = m.G1
	if dA == 0 {
		goto aY
	}
	ax = H
	ay = aw
	az = X
aZ:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(V == 2) != 0 {
		goto a0
	}
m:
	dG = m.G1
	if dG == 0 {
		goto a1
	}
n:
	br = 1
	dQ = m.G1
	if dQ == br {
		o = d
		p = c
		q = at
		r = w
		s = br
		goto a
	}
	goto R
aK:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 20
	da = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	de = *(*int32)(unsafe.Add(a, uint32(G)+16))
	df = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = db
	x = df
	bl = dc
	bm = dd
	au = de
	goto aL
f:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = aE
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aA
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aD
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 20
	goto n
aM:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	V = dm
	goto aN
aO:
	do = m.G0
	bn = do - 16
	m.G0 = bn
	m.StepsLeft = b - 1
	dp = Fn10981(m)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	av = base.B2i32(dq == 2)
	k = bn
	goto aP
aQ:
	if av != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	W = k + 8
	goto aR
aS:
	m.StepsLeft = b - 1
	dt = Fn11103(m, W)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aA = H
		aB = x
		aC = W
		aD = au
		aE = 0
		goto f
	}
	X = dt
	goto aT
aU:
	dw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Y = dw
	goto aV
aW:
	m.StepsLeft = b - 1
	dy = Fn5049(m, 0, X, Y, H, x)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dz = m.G1
	if dz == bp {
		aA = H
		aB = x
		aC = X
		aD = Y
		aE = bp
		goto f
	}
	aw = dy
	goto aX
aY:
	dB = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aw
	dC = *(*int32)(unsafe.Add(a, _consts[38]))
	ax = dB
	ay = dC
	az = k + 12
	goto aZ
a0:
	bq = 1
	m.StepsLeft = b - 1
	dE = Fn10958(m, ax, ay, bq, az)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == bq {
		aA = ax
		aB = ay
		aC = az
		aD = Y
		aE = 2
		goto f
	}
	goto m
a1:
	m.G0 = k + 16
	goto n
S:
	bs = 0
	m.StepsLeft = b - 1
	dS = Fn10902(m, d, c, bs, bs)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		o = d
		p = c
		q = J
		r = w
		s = 2
		goto a
	}
	e = dS
	goto T
U:
	Z = J
	bu = ai
	goto V
W:
	bv = dU
	goto X
Y:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(i == 3) != 0 {
		goto a2
	}
	K = Z
a3:
	d0 = m.G1
	if d0 == 0 {
		goto a4
	}
	bw = K
a5:
	y = bw
	goto Z
a2:
	m.StepsLeft = b - 1
	dY = Fn10963(m, 2, e, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		o = d
		p = c
		q = Z
		r = e
		s = 3
		goto a
	}
	K = dY
	goto a3
a4:
	if K == 0 {
		j = d
		g = c
		l = K
		n = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aF == 0 {
		j = d
		g = c
		l = aF
		n = e
		goto b
	}
	bw = aF
	goto a5
aa:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	switch d2&15 - 7 {
	case 0:
		j = d
		g = c
		l = y
		n = e
		goto b
	default:
		bz = y
	case 4:
		goto a6
	}
a7:
	aI = bz
	goto ab
a6:
	aG = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if aG == 0 {
		j = d
		g = c
		l = aG
		n = e
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if aH == 0 {
		j = d
		g = c
		l = aH
		n = e
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	by = base.B2i32(bx&15 == 7)
	if bx&15 == 7 {
		j = d
		g = c
		l = by
		n = e
		goto b
	}
	bz = by
	goto a7
ac:
	bA = 1
	m.StepsLeft = b - 1
	Fn10920(m, d, c, 7, 0, bA)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bA {
		o = d
		p = c
		q = aI
		r = e
		s = 4
		goto a
	}
	goto ad
ae:
	if c&1 != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	d6 = Fn9959(m, c)
	a = m.M
	b = m.StepsLeft
	bB = d6
a9:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bB
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d7&8223 == 8194 {
		goto ba
	}
	bC = 3041
	bD = d
bb:
	aa = bD
	ab = bC
	ac = t + 12
	goto af
a8:
	bB = c<<8 | 14
	goto a9
ba:
	d8 = *(*int32)(unsafe.Add(a, uint32(d+68)))
	bC = 3057
	bD = d8
	goto bb
ag:
	bE = 1
	m.StepsLeft = b - 1
	ea = Fn10923(m, aa, ab, bE, ac)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == bE {
		o = aa
		p = ab
		q = ac
		r = e
		s = 5
		goto a
	}
	bF = ea
	goto ah
ai:
	m.G0 = t + 16
	m.StepsLeft = b
	return
A:
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = ee
	goto B
C:
	m.StepsLeft = b - 1
	Fn5041(m, ad, 25282036, 0)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		o = ad
		p = aJ
		q = aK
		r = aL
		s = 6
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ae = 0
	ej = m.G0
	aM = ej - 16
	if 174 < uint32(g) {
		goto bc
	}
	L = g
bd:
	if L == 0 {
		aQ = ae
		goto o
	}
	ek = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(ek) <= uint32(L) {
		aQ = ae
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aN
	bH = aN + 20
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aN+16))))
	if el&1 == 0 {
		goto be
	}
	aO = bH
bf:
	bI = int32(uint32(L) >> 9)
	en = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(en) <= uint32(bI) {
		af = ae
		goto p
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(eo+bI<<2)))
	if aP == 0 {
		af = ae
		goto p
	}
	bJ = aP + 20
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aP+16))))
	if ep&1 == 0 {
		goto bg
	}
	bK = bJ
bh:
	af = bK + L&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aM + 12
	if af == 0 {
		goto bi
	}
	er = *(*int32)(unsafe.Add(a, uint32(af+4)))
	aQ = er
o:
	bL = aQ
bj:
	aR = bL
	goto G
bc:
	L = int32(uint32(g) >> 4)
	goto bd
be:
	em = *(*int32)(unsafe.Add(a, uint32(bH)))
	aO = em
	goto bf
bg:
	eq = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = eq
	goto bh
bi:
	bL = 0
	goto bj
H:
	aS = 0
	et = m.G1
	if et == 2 {
		goto bk
	}
	f = j
	aU = aR
	bM = aS
bl:
	eB = m.G1
	if eB == 2 {
		goto bm
	}
	ag = aS
bn:
	eI = m.G1
	if eI == 0 {
		goto bo
	}
	z = bM
	bO = aS
bp:
	eJ = m.G1
	if eJ == 0 {
		goto bq
	}
	aW = z
br:
	eL = m.G1
	bR = 0
	if base.B2i32(eL == bR)|base.B2i32(ag == bR) != 0 {
		goto bs
	}
	ah = aW
bt:
	eO = m.G1
	if base.B2i32(eO == 0)&base.B2i32(ah != 10) != 0 {
		aX = f
		aY = ah
		goto bu
	}
	A = f
	B = ah
d:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(ag == 1) != 0 {
		goto bv
	}
	bT = B
bw:
	aX = A
	aY = bT
bu:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(ag == 2) != 0 {
		goto bx
	}
by:
	eU = m.G1
	if eU == 0 {
		goto bz
	}
bA:
	e4 = m.G1
	if e4 == 1 {
		o = j
		p = aR
		q = l
		r = n
		s = 7
		goto a
	}
	goto I
bk:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 12
	ex = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(aT)))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	f = ey
	aU = eA
	bM = ez
	goto bl
g:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = a1
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 12
	goto bA
bm:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	ag = eH
	goto bn
bo:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	z = bN
	bO = base.B2i32(bN&8223 != 8194)
	goto bp
bq:
	if bO == 0 {
		goto bB
	}
	if f == 0 {
		A = f
		B = z
		goto d
	}
	if f&3 != 0 {
		A = f
		B = z
		goto d
	}
	bQ = base.B2i32(z&31 != 3)
	if z&31 != 3 {
		A = f
		B = bQ
		goto d
	}
	aW = bQ
	goto br
bB:
	aV = *(*int32)(unsafe.Add(a, uint32(f+68)))
	eK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eK&30 == 2 {
		goto bC
	}
	bP = f
bD:
	A = bP
	B = aV
	goto d
bC:
	bP = aV
	goto bD
bs:
	m.StepsLeft = b - 1
	eM = Fn9492(m, 25368171, 41)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		aZ = f
		a0 = aW
		a1 = 0
		goto g
	}
	ah = eM
	goto bt
bv:
	m.StepsLeft = b - 1
	eQ = Fn9492(m, 25367983, 40)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eR = m.G1
	if eR == bS {
		aZ = A
		a0 = B
		a1 = bS
		goto g
	}
	bT = eQ
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn8084(m, aY, aX, aU)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		aZ = aX
		a0 = aY
		a1 = 2
		goto g
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aR, aS, aT, aU, aV, g, aW, aX, aY, aZ, a0, a1, a2, a3, d int32
	var V, C, aj, D, ak, i, e, a4, a5, a6, a7, a8, a9, ba, n, bb int32
	var al, E, F, W, r, bc, am, bd, be, j, bf, s, bg, bh, t, bi int32
	var an, X, bj, Y, bk, bl, bm, bn, bo, ao, bp, bq, ap, aq, br, bs int32
	var bt, bu, bv, bw, bx, ar, by, bz, as, bA, G, H, bB, bC, at, I int32
	var bD, au, bE, bF, av, Z, bG, bH, bI, bJ, bK, bL, bM, aw, bN, bO int32
	var bP, ax, ay, bQ, f, bR, bS, bT, bU, az, o, J, bV, aa, bW, K int32
	var u, v, bX, bY, bZ, L, b0, aA, b1, aB, aC, p, N, O, P, b2 int32
	var aD, aE, aF, aG, ab, ac, ad, Q, b3, b4, aH, R, ae, af, ag, b5 int32
	var aI, b6, b7, k, b8, aJ, b9, aK, S, T, ah, ca, q, cb, cc, cd int32
	var U, ce, aL, cf, aM, aN, aO, ai, aP, cg, ch, ci, aQ, c, cj, w int32
	var x, y, z, A, B, ck, cl, cm, cn, co, cp, h, cq, cr, cs int32
	l = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	d = l0
	V = l1
	C = l2
	aj = l
	D = l
	ak = l
	i = l
	e = l
i:
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	n = l
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	F = V
	W = aj
	r = ak
m:
	bc = m.G1
	am = 0
	if base.B2i32(bc == am)|base.B2i32(n == am) != 0 {
		goto n
	}
	j = F
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	s = W
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	t = D
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	X = s
u:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	f = t
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	o = X
	J = i
y:
	bV = m.G1
	if bV == 0 {
		goto z
	}
	K = f
	u = J
	v = e
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(n == 2) != 0 {
		goto B
	}
	L = K
C:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	aB = o
	aC = L
E:
	p = aB
	N = aC
	O = u
	P = v
c:
	b2 = m.G1
	if b2 != 0 {
		goto F
	}
	aD = d + 16
	if p != 0 {
		goto G
	}
	aE = aD
H:
	aF = aD
	aG = aE
I:
	ab = aF
	ac = O
	ad = P
	Q = aG
d:
	b3 = m.G1
	if b3 == 0 {
		goto J
	}
	aH = Q
K:
	R = aH
	ae = ab
	af = ac
	ag = ad
L:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(n == 3) != 0 {
		goto M
	}
	k = R
N:
	b8 = m.G1
	if b8 == 0 {
		goto O
	}
	S = j
	T = ae
	ah = af
P:
	ca = m.G1
	if ca == 0 {
		goto Q
	}
	q = S
R:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(n == 4) != 0 {
		goto S
	}
	U = k
T:
	ce = m.G1
	if ce == 0 {
		goto U
	}
	aN = T
V:
	aO = q
	ai = U
	aP = aN
W:
	cg = m.G1
	if cg == 0 {
		goto X
	}
	aQ = aO
Y:
	c = aQ
a:
	cj = m.G1
	if cj == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 32
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aW
	V = a3
	C = aX
	aj = aY
	D = aZ
	ak = a0
	i = a1
	e = a2
	goto i
b:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = B
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = A
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 32
	m.StepsLeft = b
	return 0
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	n = ba
	goto k
l:
	al = m.G0
	E = al - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = V
	F = E + 8
	W = al
	r = E
	goto m
n:
	m.StepsLeft = b - 1
	bd = Fn9974(m, F)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		w = F
		x = W
		y = D
		z = i
		A = e
		B = 0
		goto b
	}
	j = bd
	goto o
p:
	if j != 0 {
		s = d
		goto q
	}
	c = 0
	goto a
r:
	if C != 0 {
		R = s
		ae = D
		af = i
		ag = e
		goto L
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	t = base.B2i32(bh&1 == 0)
	goto s
t:
	if t == 0 {
		goto aa
	}
ab:
	ab = t
	ac = i
	ad = e
	Q = d + 16
	goto d
ac:
	X = an
	goto u
aa:
	an = *(*int32)(unsafe.Add(a, uint32(s+96)))
	if an != 0 {
		goto ac
	}
	goto ab
v:
	Y = 0
	bk = m.G1
	if bk == 2 {
		goto ad
	}
	ap = Y
	aq = Y
ae:
	br = m.G1
	if br == 2 {
		goto af
	}
	ar = Y
ag:
	by = m.G1
	if by == 0 {
		goto ah
	}
	G = ap
	H = aq
ai:
	bB = m.G1
	if bB == 0 {
		goto aj
	}
	I = G
ak:
	bD = m.G1
	au = 0
	if base.B2i32(bD == au)|base.B2i32(ar == au) != 0 {
		goto al
	}
	av = I
am:
	Z = av
e:
	bG = m.G1
	if bG == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = 1
	bQ = m.G1
	if bQ == ay {
		w = j
		x = X
		y = t
		z = i
		A = e
		B = ay
		goto b
	}
	f = ax
	goto w
ad:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ao)))
	bq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = bp
	aq = bq
	goto ae
ao:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = H
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 8
	ax = 0
	goto f
af:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ar = bx
	goto ag
ah:
	bz = m.G0
	as = bz - 16
	m.G0 = as
	bA = *(*int32)(unsafe.Add(a, _consts[40]))
	G = bA
	H = as
	goto ai
aj:
	if G == 0 {
		goto ap
	}
	bC = *(*int32)(unsafe.Add(a, _consts[41]))
	if bC == 0 {
		Z = G
		goto e
	}
	m.StepsLeft = b - 1
	at = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = at
	I = at
	goto ak
ap:
	Z = 28490368
	goto e
al:
	m.StepsLeft = b - 1
	bE = Fn11152(m, I)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto ao
	}
	av = bE
	goto am
an:
	m.G0 = H + 16
	ax = Z
	goto f
x:
	if f == 0 {
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if bS != 0 {
		goto g
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if bT == 0 {
		ab = f
		ac = i
		ad = e
		Q = d + 16
		goto d
	}
g:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	az = 0
	o = az
	J = base.B2i32(bU&1 == az)
	goto y
z:
	if J != 0 {
		p = o
		N = f
		O = J
		P = e
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if aa == 0 {
		p = o
		N = f
		O = aa
		P = e
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	K = bW
	u = aa
	v = r + 12
	goto A
B:
	m.StepsLeft = b - 1
	bY = Fn9388(m, u, K, v)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		w = j
		x = o
		y = K
		z = u
		A = v
		B = 2
		goto b
	}
	L = bY
	goto C
D:
	aA = base.B2i32(L == 0)
	if L == 0 {
		p = o
		N = aA
		O = u
		P = v
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aB = b1
	aC = aA
	goto E
F:
	aF = N
	aG = p
	goto I
G:
	aE = p
	goto H
J:
	b4 = *(*int32)(unsafe.Add(a, uint32(Q+44)))
	aH = b4
	goto K
M:
	aI = 0
	m.StepsLeft = b - 1
	b6 = Fn10902(m, R, j, aI, aI)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		w = j
		x = R
		y = ae
		z = af
		A = ag
		B = 3
		goto b
	}
	k = b6
	goto N
O:
	if k == 0 {
		goto aq
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aJ == 0 {
		goto ar
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aK = b9 & 15
	S = 0
	T = aK
	ah = aK - 7
	goto P
aq:
	c = 0
	goto a
ar:
	c = 0
	goto a
Q:
	switch ah {
	case 0:
		c = S
		goto a
	default:
		aO = S
		ai = k
		aP = T
		goto W
	case 4:
	}
	q = 0
	goto R
S:
	m.StepsLeft = b - 1
	cc = Fn10963(m, 2, k, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		w = q
		x = k
		y = T
		z = ah
		A = ag
		B = 4
		goto b
	}
	U = cc
	goto T
U:
	if U == 0 {
		c = q
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if aL == 0 {
		c = q
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = cf & 15
	if aM == 7 {
		c = q
		goto a
	}
	aN = aM
	goto V
X:
	if aP == 8 {
		goto as
	}
	if C == 0 {
		goto at
	}
au:
	ci = *(*int32)(unsafe.Add(a, uint32(ai)))
	aQ = int32(uint32(ci)>>18) & 3
	goto Y
as:
	c = 0
	goto a
at:
	ch = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	if ch != d {
		c = 0
		goto a
	}
	goto au
Z:
	m.G0 = r + 16
	m.StepsLeft = b
	return c
}
func Fn11231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bd, be, bf, bg, bh, c, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, k, h, o, aq, ar, i, as, x, L, l, bs, bt, bu, bv, bw int32
	var bx, by, y, bz, at, au, av, N, d, j, bA, bB, aw, p, bC, ax int32
	var ay, az, bD, aA, O, z, n, aB, A, B, bE, aC, bF, q, r, s int32
	var t, u, P, Q, R, S, T, bG, aD, bH, bI, U, bJ, aE, V, W int32
	var aF, aG, aH, bK, aI, aJ, aK, aL, v, aM, C, g, X, w, D, bL int32
	var bM, E, bN, Y, aN, aO, F, aP, G, aQ, H, bO, I, bP, bQ, bR int32
	var Z, aa, aR, aS, aT, aU, aV, ab, aW, ac, bS, aX, aY, J, ad, aZ int32
	var ae, af, K, bT, bU, a0, bV, ag, bW, a1, a2, a3, a4, bX, a5, bY int32
	var bZ, b0, b1, b2, b3, b4, a6, b5, b6, b7, b8, b9, ca, cb, a7, cc int32
	var cd, a8, a9, ah, ce, ba, bb, cf, cg, ch, ci, cj, ck, cl, bc, cm int32
	var cn, co, cp, cq, cr, cs, ai, aj, ak, al, am, an, ao, ap, ct, cu int32
	var cv, cw, cx, cy, e, cz, cA, cB int32
	f = 0
	bd = m.G1
	if bd == 2 {
		goto d
	}
	k = l0
	h = l1
	o = l2
	aq = f
	ar = f
	i = f
	as = f
	x = f
	L = f
	l = f
e:
	bs = m.G1
	if bs == 2 {
		goto f
	}
	y = f
g:
	bz = m.G1
	if bz == 0 {
		goto h
	}
	N = aq
	d = ar
	j = as
i:
	bA = m.G1
	if bA == 0 {
		goto j
	}
	P = N
	Q = d
	R = i
	S = x
	T = l
k:
	bG = m.G1
	aD = 0
	if base.B2i32(bG == aD)|base.B2i32(y == aD) != 0 {
		goto l
	}
	U = k
m:
	bJ = m.G1
	if bJ == 0 {
		goto n
	}
	aE = U
	V = P
	W = Q
	aF = R
	aG = S
	aH = T
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	aJ = V
	aK = aF
	aL = L
q:
	v = aE
	aM = aJ
	C = W
	g = aK
	X = aG
	w = aL
	D = aH
r:
	bL = m.G1
	if bL == 0 {
		goto s
	}
	E = aM
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	ae = E
	af = C
	K = X
v:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(y == 1) != 0 {
		goto w
	}
	ag = v
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
	a1 = ag
	a2 = ae
	a3 = af
	a4 = K
z:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(y == 2) != 0 {
		goto A
	}
B:
	cs = m.G1
	if cs == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 40
	bh = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = bi
	h = br
	o = bj
	aq = bk
	ar = bl
	i = bm
	as = bn
	x = bo
	L = bp
	l = bq
	goto e
b:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ap
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ao
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 40
	m.StepsLeft = b
	return 0
f:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	y = by
	goto g
h:
	at = 4
	au = *(*int32)(unsafe.Add(a, uint32(h+at)))
	av = *(*int32)(unsafe.Add(a, uint32(au-at)))
	N = base.B2i32(av == 2)
	d = av
	j = au
	goto i
j:
	if N == 0 {
		goto D
	}
E:
	z = j - 8
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	A = aB & 8192
	if A != 0 {
		aE = k
		V = aB
		W = n
		aF = i
		aG = A
		aH = z
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+12)))
	bE = base.B2i32(128 < B)
	if 128 < B {
		q = bE
		r = n
		s = B
		t = A
		u = z
		goto a
	}
	aC = n + 20
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	v = k
	aM = aC
	C = n
	g = B
	X = A
	w = bF
	D = z
	goto r
a:
	P = q
	Q = r
	R = s
	S = t
	T = u
	goto k
D:
	bB = base.B2i32(d == 0)
	if d == 0 {
		q = bB
		r = d
		s = i
		t = x
		u = l
		goto a
	}
	aw = d & 3
	if aw != 0 {
		q = aw
		r = d
		s = i
		t = x
		u = l
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = base.B2i32(p&31 != 8)
	if p&31 != 8 {
		q = p
		r = d
		s = i
		t = bC
		u = l
		goto a
	}
	ax = p & 32768
	if ax == 0 {
		goto F
	}
	az = d + 28
	bD = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = az
	O = bD
G:
	if O != 0 {
		q = aA
		r = O
		s = i
		t = ax
		u = l
		goto a
	}
	goto E
F:
	ay = int32(uint32(p) >> 16)
	aA = ay
	O = ay & 15
	goto G
l:
	m.StepsLeft = b - 1
	bH = Fn11233(m, k, h, o)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		ai = k
		aj = P
		ak = Q
		al = R
		am = S
		an = L
		ao = T
		ap = 0
		goto b
	}
	U = bH
	goto m
n:
	m.StepsLeft = b
	return U
p:
	aI = int32(uint32(V) >> 15)
	aJ = aI
	aK = aI & 127
	aL = W + 12
	goto q
s:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(o+20))) = uint8(bM)
	E = base.B2i32(uint32(h) <= uint32(j+g<<2+28))
	goto t
u:
	if E != 0 {
		a1 = v
		a2 = E
		a3 = C
		a4 = X
		goto z
	}
	Y = j - 12
	if g <= 0 {
		J = Y
		ad = C
		goto c
	}
	aN = g & 3
	aO = 0
	if 4 <= uint32(g) {
		goto H
	}
	aS = Y
	aT = aO
I:
	aU = aN
	aV = aS
	ab = w + aT<<2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 4
	ac = aV + aW
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bS
	aX = ab + aW
	aY = aU - 1
	if aY != 0 {
		aU = aY
		aV = ac
		ab = aX
		goto J
	}
	J = ac
	ad = aX
c:
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(h+aZ))) = J + aZ
	ae = J
	af = ad
	K = Y
	goto v
H:
	F = aO
	aP = f
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F + j
	aQ = 8
	H = F + w
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G-aQ))) = bO
	I = 4
	bP = *(*int32)(unsafe.Add(a, uint32(H+I)))
	*(*int32)(unsafe.Add(a, uint32(G-I))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(H+aQ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(H+12)))
	*(*int32)(unsafe.Add(a, uint32(G+I))) = bR
	Z = F + 16
	aa = aP - I
	if 0-g&2147483644 != aa {
		F = Z
		aP = aa
		goto K
	}
	aR = Z + j - 12
	if aN == 0 {
		J = aR
		ad = Z
		goto c
	}
	aS = aR
	aT = 0 - aa
	goto I
w:
	m.StepsLeft = b - 1
	bU = Fn11294(m, v, h, o, g, D, K)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bV = m.G1
	if bV == a0 {
		ai = v
		aj = ae
		ak = af
		al = g
		am = K
		an = w
		ao = D
		ap = a0
		goto b
	}
	ag = bU
	goto x
y:
	m.StepsLeft = b
	return ag
A:
	a5 = 0
	bY = m.G1
	if bY == 2 {
		goto L
	}
	a6 = a5
M:
	b5 = m.G1
	if b5 == 2 {
		goto N
	}
	a7 = a5
O:
	cc = m.G1
	if cc == 0 {
		goto P
	}
	ah = a6
Q:
	ce = m.G1
	ba = 0
	if base.B2i32(ce == ba)|base.B2i32(a7 == ba) != 0 {
		goto R
	}
S:
	cg = m.G1
	if cg == 0 {
		goto T
	}
U:
	cr = m.G1
	if cr == 1 {
		ai = a1
		aj = a2
		ak = a3
		al = g
		am = a4
		an = w
		ao = D
		ap = 2
		goto b
	}
	goto B
L:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	a6 = b4
	goto M
V:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	bc = 4
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + bc
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ah
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + bc
	goto U
N:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	a7 = cb
	goto O
P:
	cd = m.G0
	a8 = cd - 16
	m.G0 = a8
	a9 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = a9
	ah = a9
	goto Q
R:
	bb = 1
	m.StepsLeft = b - 1
	Fn10797(m, ah, bb)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == bb {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11532(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aZ, a0, a1, a2, a3, d, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, g, au, H, h, av, l, I, r, J, i, j, bf, bg, bh int32
	var bi, bj, bk, bl, n, bm, bn, aw, s, o, bo, bp, ax, ay, P, ai int32
	var t, bq, K, az, aj, ak, al, br, aA, bs, bt, Q, R, bu, aB, bv int32
	var am, bw, bx, S, k, by, bz, bA, bB, bC, bD, bE, bF, T, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, aC, aD, bO, bP, aE, bQ, bR, bS, bT, bU int32
	var bV, aF, bW, bX, bY, bZ, b0, aG, aH, b1, f, b2, b3, U, b4, aI int32
	var b5, b6, b7, b8, b9, V, ca, cb, cc, cd, an, ao, W, aJ, ce, cf int32
	var cg, ch, ci, cj, ck, aK, cl, cm, L, ap, aq, cn, aL, ar, co, cp int32
	var aM, cq, cr, cs, ct, cu, cv, cw, X, cx, cy, cz, aN, cA, aO, cB int32
	var aP, aQ, aR, u, N, aS, p, aT, v, aU, cC, aV, cD, cE, aW, cF int32
	var cG, q, Y, w, cH, cI, cJ, as, cK, cL, O, aX, cM, cN, cO, aY int32
	var at, cP, Z, aa, ab, ac, ad, ae, af, ag, ah, cQ, cR, cS, x, y int32
	var z, A, B, C, D, E, F, G, cT, cU, cV, cW, cX, cY, e, cZ int32
	var c0, c1 int32
	c = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	g = l0
	au = c
	H = c
	h = c
	av = c
	l = c
	I = c
	r = c
	J = c
	i = c
	j = c
g:
	bf = m.G1
	if bf == 2 {
		goto h
	}
	n = c
i:
	bm = m.G1
	if bm == 0 {
		goto j
	}
	s = au
	o = av
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	P = s
	ai = H
	t = I
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	ak = ai
	al = J
o:
	br = m.G1
	aA = 0
	if base.B2i32(br == aA)|base.B2i32(n == aA) != 0 {
		goto p
	}
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	Q = ak
	R = al
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	S = P
	k = r
u:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	f = l
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	U = S
y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	aO = U
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	aQ = Q
	aR = t
	u = R
	N = i
C:
	aS = aO
	p = aQ
	aT = h
	v = aR
	aU = j
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto E
	}
	q = aS
	Y = aT
	w = aU
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(n == 3) != 0 {
		goto G
	}
	as = Y
H:
	cK = m.G1
	cL = m.G1
	if cL != 0 {
		goto I
	}
	O = base.B2i32(as == 0)
J:
	if O != 0 {
		goto K
	}
	aX = 1
L:
	if aX != 0 {
		goto M
	}
	at = q
N:
	cP = m.G1
	if cP == 0 {
		goto O
	}
	Z = at
	aa = p
	ab = O
	ac = f
	ad = v
	ae = k
	af = u
	ag = N
	ah = w
b:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(n == 5) != 0 {
		goto P
	}
Q:
	cS = m.G1
	if cS == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 44
	a3 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+40))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = a4
	au = be
	H = a5
	h = a6
	av = a7
	l = ba
	I = a8
	r = a9
	J = bb
	i = bc
	j = bd
	goto g
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = G
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = F
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 44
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
	n = bl
	goto i
j:
	bn = m.G0
	aw = bn - 16
	m.G0 = aw
	s = base.B2i32(g == 0)
	o = aw
	goto k
l:
	if s != 0 {
		Z = s
		aa = H
		ab = h
		ac = l
		ad = I
		ae = r
		af = J
		ag = i
		ah = j
		goto b
	}
	if g&3 != 0 {
		Z = s
		aa = H
		ab = h
		ac = l
		ad = I
		ae = r
		af = J
		ag = i
		ah = j
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if bp&31 != 12 {
		Z = s
		aa = H
		ab = h
		ac = l
		ad = I
		ae = r
		af = J
		ag = i
		ah = j
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ay = ax & -2
	P = ay
	ai = ay
	t = ax
	goto m
n:
	K = ai
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = base.B2i32(K == 27872692)
	if K == 27872692 {
		Q = K
		R = az
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if aj != 0 {
		K = aj
		goto S
	}
	ak = aj
	al = az
	goto o
p:
	m.StepsLeft = b - 1
	Fn5081(m, P, 27872692)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		x = P
		y = ak
		z = h
		A = l
		B = t
		C = r
		D = al
		E = i
		F = j
		G = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aB = g + 20
	if t&1 == 0 {
		goto T
	}
	am = aB
U:
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	S = bx << 1
	k = am
	goto u
T:
	bv = *(*int32)(unsafe.Add(a, uint32(aB)))
	am = bv
	goto U
v:
	bz = m.G1
	if bz == 2 {
		goto V
	}
	T = S
W:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto X
	}
	aC = 0
Y:
	if base.B2i32(bG == 0)|base.B2i32(aC == 0) != 0 {
		goto Z
	}
	aE = T
aa:
	bQ = m.G1
	if bQ == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aH = 1
	b1 = m.G1
	if b1 == aH {
		x = S
		y = Q
		z = h
		A = l
		B = t
		C = k
		D = R
		E = i
		F = j
		G = aH
		goto a
	}
	f = aG
	goto w
V:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	T = bF
	goto W
ac:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aD
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + aF
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = T
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + aF
	aG = 0
	goto c
X:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aC = bN
	goto Y
Z:
	aD = 0
	m.StepsLeft = b - 1
	bO = Fn3969(m, aD, T)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ac
	}
	aE = bO
	goto aa
ab:
	aG = aE
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	U = b3
	goto y
z:
	aI = 0
	b5 = m.G1
	if b5 == 2 {
		goto ad
	}
	an = U
	ao = 5263
	W = f
	aJ = aI
ae:
	ce = m.G1
	if ce == 2 {
		goto af
	}
	aK = aI
ag:
	cl = m.G1
	if cl == 0 {
		goto ah
	}
	ap = ao
	aq = aJ
ai:
	cn = m.G1
	aL = 0
	if base.B2i32(cn == aL)|base.B2i32(aK == aL) != 0 {
		goto aj
	}
	aM = W
ak:
	cq = m.G1
	if cq == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cA = m.G1
	if cA == 1 {
		x = U
		y = Q
		z = h
		A = f
		B = t
		C = k
		D = R
		E = i
		F = j
		G = 2
		goto a
	}
	aO = aN
	goto A
ad:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	cb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(V)+12))
	an = ca
	ao = cb
	W = cc
	aJ = cd
	goto ae
am:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ar
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(X))) = an
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aq
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	aN = 0
	goto d
af:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aK = ck
	goto ag
ah:
	cm = m.G0
	L = cm - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	ap = L + 8
	aq = L
	goto ai
aj:
	ar = 0
	m.StepsLeft = b - 1
	co = Fn9408(m, an, 4434, ar, ap, ar)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto am
	}
	aM = co
	goto ak
al:
	m.G0 = aq + 16
	aN = aM
	goto d
B:
	aP = 0
	aQ = aP
	aR = aP
	u = f + 12
	N = f + 20
	goto C
E:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if aV&8192 == 0 {
		goto an
	}
	if p < int32(uint32(aV)>>15)&127 {
		aW = u
		goto e
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + 12
	m.G0 = o + 16
	m.StepsLeft = b
	return g
e:
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	cG = *(*int32)(unsafe.Add(a, uint32(aW+v)))
	q = cG
	Y = cF
	w = o + 8
	goto F
an:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if cD <= p {
		goto ao
	}
	cE = *(*int32)(unsafe.Add(a, uint32(N)))
	aW = cE
	goto e
G:
	m.StepsLeft = b - 1
	cI = Fn9388(m, Y, q, w)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		x = q
		y = p
		z = Y
		A = f
		B = v
		C = k
		D = u
		E = N
		F = w
		G = 3
		goto a
	}
	as = cI
	goto H
I:
	O = as
	goto J
K:
	aX = cK
	goto L
M:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(n == 4) != 0 {
		goto ap
	}
	aY = q
aq:
	at = aY
	goto N
ap:
	m.StepsLeft = b - 1
	cN = Fn11038(m, q)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		x = q
		y = p
		z = O
		A = f
		B = v
		C = k
		D = u
		E = N
		F = w
		G = 4
		goto a
	}
	aY = cN
	goto aq
O:
	aS = at
	p = p + 2
	aT = O
	v = v + 8
	aU = w
	goto D
P:
	m.StepsLeft = b - 1
	Fn5082(m, g, 25223301)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		x = Z
		y = aa
		z = ab
		A = ac
		B = ad
		C = ae
		D = af
		E = ag
		F = ah
		G = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11533(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aZ, a0, a1, a2, a3, d, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, g, av, H, aw, n, I, q, J, h, i, j, bf, bg, bh int32
	var bi, bj, bk, bl, o, bm, bn, ax, r, k, bo, bp, ay, az, O, aj int32
	var s, bq, K, aA, ak, al, am, br, aB, bs, bt, P, Q, bu, aC, bv int32
	var an, bw, bx, R, l, by, bz, bA, bB, bC, bD, bE, bF, S, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, aD, aE, bO, bP, aF, bQ, bR, bS, bT, bU int32
	var bV, aG, bW, bX, bY, bZ, b0, aH, aI, b1, f, b2, b3, T, b4, aJ int32
	var b5, b6, b7, b8, b9, U, ca, cb, cc, cd, ao, ap, V, aK, ce, cf int32
	var cg, ch, ci, cj, ck, aL, cl, cm, L, aq, ar, cn, aM, as, co, cp int32
	var aN, cq, cr, cs, ct, cu, cv, cw, W, cx, cy, cz, aO, cA, aP, cB int32
	var aQ, aR, aS, t, N, aT, p, u, aU, aV, cC, aW, cD, cE, aX, cF int32
	var cG, X, v, w, cH, cI, cJ, at, cK, Y, cL, cM, Z, cN, cO, cP int32
	var aY, au, cQ, aa, ab, ac, ad, ae, af, ag, ah, ai, cR, cS, cT, x int32
	var y, z, A, B, C, D, E, F, G, cU, cV, cW, cX, cY, cZ, e int32
	var c0, c1, c2 int32
	c = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	g = l0
	av = c
	H = c
	aw = c
	n = c
	I = c
	q = c
	J = c
	h = c
	i = c
	j = c
g:
	bf = m.G1
	if bf == 2 {
		goto h
	}
	o = c
i:
	bm = m.G1
	if bm == 0 {
		goto j
	}
	r = av
	k = aw
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	O = r
	aj = H
	s = I
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	al = aj
	am = J
o:
	br = m.G1
	aB = 0
	if base.B2i32(br == aB)|base.B2i32(o == aB) != 0 {
		goto p
	}
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	P = al
	Q = am
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	R = O
	l = q
u:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	f = n
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	T = R
y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	aP = T
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	aR = P
	aS = s
	t = Q
	N = i
C:
	aT = aP
	p = aR
	u = aS
	aU = h
	aV = j
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto E
	}
	X = aT
	v = aU
	w = aV
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
	at = X
H:
	cK = m.G1
	if cK != 0 {
		goto I
	}
	Y = base.B2i32(at == 0)
J:
	cL = m.G1
	if cL == 0 {
		goto K
	}
	Z = Y
L:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
	aY = Z
N:
	au = aY
O:
	cQ = m.G1
	if cQ == 0 {
		goto P
	}
	aa = au
	ab = p
	ac = f
	ad = u
	ae = l
	af = t
	ag = v
	ah = N
	ai = w
b:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(o == 5) != 0 {
		goto Q
	}
R:
	cT = m.G1
	if cT == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 44
	a3 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+40))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = a4
	av = be
	H = a5
	aw = a6
	n = a9
	I = a7
	q = a8
	J = ba
	h = bb
	i = bc
	j = bd
	goto g
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = G
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = F
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 44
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
	o = bl
	goto i
j:
	bn = m.G0
	ax = bn - 16
	m.G0 = ax
	r = base.B2i32(g == 0)
	k = ax
	goto k
l:
	if r != 0 {
		aa = r
		ab = H
		ac = n
		ad = I
		ae = q
		af = J
		ag = h
		ah = i
		ai = j
		goto b
	}
	if g&3 != 0 {
		aa = r
		ab = H
		ac = n
		ad = I
		ae = q
		af = J
		ag = h
		ah = i
		ai = j
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if bp&31 != 12 {
		aa = r
		ab = H
		ac = n
		ad = I
		ae = q
		af = J
		ag = h
		ah = i
		ai = j
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+16)))
	az = ay & -2
	O = az
	aj = az
	s = ay
	goto m
n:
	K = aj
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = base.B2i32(K == 27872692)
	if K == 27872692 {
		P = K
		Q = aA
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if ak != 0 {
		K = ak
		goto T
	}
	al = ak
	am = aA
	goto o
p:
	m.StepsLeft = b - 1
	Fn5081(m, O, 27872692)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		x = O
		y = al
		z = n
		A = s
		B = q
		C = am
		D = h
		E = i
		F = j
		G = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aC = g + 20
	if s&1 == 0 {
		goto U
	}
	an = aC
V:
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	R = bx << 1
	l = an
	goto u
U:
	bv = *(*int32)(unsafe.Add(a, uint32(aC)))
	an = bv
	goto V
v:
	bz = m.G1
	if bz == 2 {
		goto W
	}
	S = R
X:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto Y
	}
	aD = 0
Z:
	if base.B2i32(bG == 0)|base.B2i32(aD == 0) != 0 {
		goto aa
	}
	aF = S
ab:
	bQ = m.G1
	if bQ == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = 1
	b1 = m.G1
	if b1 == aI {
		x = R
		y = P
		z = n
		A = s
		B = l
		C = Q
		D = h
		E = i
		F = j
		G = aI
		goto a
	}
	f = aH
	goto w
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	S = bF
	goto X
ad:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aE
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + aG
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = S
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + aG
	aH = 0
	goto c
Y:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aD = bN
	goto Z
aa:
	aE = 0
	m.StepsLeft = b - 1
	bO = Fn3969(m, aE, S)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ad
	}
	aF = bO
	goto ab
ac:
	aH = aF
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	T = b3
	goto y
z:
	aJ = 0
	b5 = m.G1
	if b5 == 2 {
		goto ae
	}
	ao = T
	ap = 5263
	V = f
	aK = aJ
af:
	ce = m.G1
	if ce == 2 {
		goto ag
	}
	aL = aJ
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	aq = ap
	ar = aK
aj:
	cn = m.G1
	aM = 0
	if base.B2i32(cn == aM)|base.B2i32(aL == aM) != 0 {
		goto ak
	}
	aN = V
al:
	cq = m.G1
	if cq == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cA = m.G1
	if cA == 1 {
		x = T
		y = P
		z = f
		A = s
		B = l
		C = Q
		D = h
		E = i
		F = j
		G = 2
		goto a
	}
	aP = aO
	goto A
ae:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	cb = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ao = ca
	ap = cb
	V = cc
	aK = cd
	goto af
an:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = as
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ao
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ar
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	aO = 0
	goto d
ag:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aL = ck
	goto ah
ai:
	cm = m.G0
	L = cm - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ap
	aq = L + 8
	ar = L
	goto aj
ak:
	as = 0
	m.StepsLeft = b - 1
	co = Fn9408(m, ao, 4434, as, aq, as)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto an
	}
	aN = co
	goto al
am:
	m.G0 = ar + 16
	aO = aN
	goto d
B:
	aQ = 0
	aR = aQ
	aS = aQ
	t = f + 12
	N = f + 20
	goto C
E:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW&8192 == 0 {
		goto ao
	}
	if p < int32(uint32(aW)>>15)&127 {
		aX = t
		goto e
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 12
	m.G0 = k + 16
	m.StepsLeft = b
	return g
e:
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	cG = *(*int32)(unsafe.Add(a, uint32(aX+u)))
	X = cG
	v = cF
	w = k + 8
	goto F
ao:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if cD <= p {
		goto ap
	}
	cE = *(*int32)(unsafe.Add(a, uint32(N)))
	aX = cE
	goto e
G:
	m.StepsLeft = b - 1
	cI = Fn9388(m, v, X, w)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		x = X
		y = p
		z = f
		A = u
		B = l
		C = t
		D = v
		E = N
		F = w
		G = 3
		goto a
	}
	at = cI
	goto H
I:
	Y = at
	goto J
K:
	if Y != 0 {
		au = Y
		goto O
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = cM
	goto L
M:
	m.StepsLeft = b - 1
	cO = Fn11038(m, Z)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		x = Z
		y = p
		z = f
		A = u
		B = l
		C = t
		D = v
		E = N
		F = w
		G = 4
		goto a
	}
	aY = cO
	goto N
P:
	aT = au
	p = p + 2
	u = u + 8
	aU = v
	aV = w
	goto D
Q:
	m.StepsLeft = b - 1
	Fn5082(m, g, 25223301)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		x = aa
		y = ab
		z = ac
		A = ad
		B = ae
		C = af
		D = ag
		E = ah
		F = ai
		G = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11583(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bf, bg, bh, bi, bj, d, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, c, Z, j, aJ, aK, aL, aa, q, aM, aN, r, bv, bw, bx int32
	var by, bz, bA, bB, J, bC, bD, ab, ac, ad, aO, aP, aQ, ae, aR, aS int32
	var v, K, k, af, L, w, bE, ag, N, aT, aU, ah, g, l, s, h int32
	var bF, aV, bG, aW, ai, O, aj, aX, aY, bH, x, P, Q, bI, aZ, bJ int32
	var bK, ak, bL, a0, R, al, am, bM, bN, a1, a2, an, y, z, S, n int32
	var o, t, bO, A, bP, T, a3, a4, U, i, p, u, bQ, bR, a5, ao int32
	var V, ap, a6, a7, bS, B, W, X, bT, bU, a8, bV, aq, bW, ar, Y int32
	var as, at, bX, au, av, aw, ax, ay, az, bY, C, D, E, F, G, H int32
	var I, bZ, a9, b0, b1, b2, b3, b4, b5, b6, ba, b7, b8, b9, ca, cb int32
	var cc, cd, bb, ce, cf, aA, cg, bc, bd, ch, ci, cj, ck, cl, cm, cn int32
	var co, be, cp, cq, cr, cs, ct, cu, cv, aB, aC, aD, aE, aF, aG, aH int32
	var aI, cw, cx, cy, cz, cA, cB, e, cC, cD, cE int32
	_ = ch
	f = 0
	bf = m.G1
	if bf == 2 {
		goto e
	}
	c = l0
	Z = l1
	j = l2
	aJ = f
	aK = f
	aL = f
	aa = f
	q = f
	aM = f
	aN = f
	r = f
f:
	bv = m.G1
	if bv == 2 {
		goto g
	}
	J = f
h:
	bC = m.G1
	if bC == 0 {
		goto i
	}
	v = Z
	K = aJ
	k = aK
	af = aL
	L = aM
	w = aN
j:
	bE = m.G1
	if bE == 0 {
		goto k
	}
	ah = v
	g = j
	l = K
	s = af
	h = aa
l:
	bF = m.G1
	if bF == 0 {
		goto m
	}
	x = ah
	P = q
	Q = r
n:
	bI = m.G1
	aZ = 0
	if base.B2i32(bI == aZ)|base.B2i32(J == aZ) != 0 {
		goto o
	}
	ak = l
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
r:
	a0 = x
	R = ak
	al = P
	am = Q
s:
	bM = m.G1
	if bM == 0 {
		goto t
	}
	a2 = a0
u:
	an = a2
	y = g
	z = R
	S = s
	n = h
	o = al
	t = am
c:
	bO = m.G1
	if bO != 0 {
		goto v
	}
	A = base.B2i32(k == 0)
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	U = A
	i = y
	p = z
	u = S
y:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	B = U
	W = n
	X = o
A:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(J == 1) != 0 {
		goto B
	}
	aq = p
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
E:
	ar = B
	Y = aq
	as = W
	at = X
F:
	bX = m.G1
	if bX == 0 {
		goto G
	}
H:
	au = ar
	av = i
	aw = Y
	ax = u
	ay = as
	az = at
d:
	bY = m.G1
	if bY == 0 {
		goto I
	}
	C = au
	D = av
	E = aw
	F = ax
	G = ay
	H = az
	I = t
a:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(J == 2) != 0 {
		goto J
	}
K:
	cv = m.G1
	if cv == 0 {
		goto L
	}
	m.StepsLeft = b
	return
e:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 44
	bj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	br = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bk
	Z = bu
	j = bl
	aJ = bm
	aK = bn
	aL = bo
	aa = bp
	q = bq
	aM = br
	aN = bs
	r = bt
	goto f
b:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aI
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aH
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 44
	m.StepsLeft = b
	return
g:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	J = bB
	goto h
i:
	bD = m.G0
	ab = bD - 16
	m.G0 = ab
	ac = Z
	ad = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 15
	aP = ad + ab + aO
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac&aO)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(aQ)
	ae = ad - 1
	aR = int32(uint32(ac) >> 4)
	if aR != 0 {
		ac = aR
		ad = ae
		goto M
	}
	aS = 0 - ae
	v = base.B2i32(uint32(j) <= uint32(aS))
	K = aP
	k = ae
	af = aQ
	L = ab
	w = aS
	goto j
k:
	if v != 0 {
		an = v
		y = j
		z = K
		S = af
		n = aa
		o = q
		t = r
		goto c
	}
	ag = j + k
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(N^-1) < uint32(ag) {
		C = v
		D = j
		E = K
		F = N
		G = ag
		H = q
		I = r
		goto a
	}
	aT = k + (j + N)
	aU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ah = base.B2i32(uint32(aU) < uint32(aT))
	g = aT
	l = aU
	s = N
	h = ag
	goto l
m:
	if ah == 0 {
		goto N
	}
	aW = 1
	if uint32(l) <= uint32(aW) {
		goto O
	}
	ai = l
P:
	if 2 <= uint32(g) {
		goto Q
	}
	aX = ai
R:
	aY = c + 8
	bH = *(*int32)(unsafe.Add(a, uint32(aY)))
	x = aX
	P = aY
	Q = bH
	goto n
N:
	aV = c + 8
	bG = *(*int32)(unsafe.Add(a, uint32(aV)))
	a0 = aV
	R = bG
	al = q
	am = r
	goto s
O:
	ai = aW
	goto P
Q:
	O = ai
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O < 0 {
		C = O
		D = g
		E = l
		F = s
		G = h
		H = q
		I = r
		goto a
	}
	aj = O << 1
	if uint32(aj) < uint32(g) {
		O = aj
		goto S
	}
	aX = aj
	goto R
o:
	m.StepsLeft = b - 1
	bJ = Fn5800(m, Q, x, l)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		aB = x
		aC = g
		aD = l
		aE = s
		aF = h
		aG = P
		aH = Q
		aI = 0
		goto b
	}
	ak = bJ
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = x
	*(*int32)(unsafe.Add(a, uint32(P))) = ak
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	bN = base.B2i32(h == 0)
	if h == 0 {
		an = bN
		y = g
		z = R
		S = s
		n = h
		o = al
		t = am
		goto c
	}
	a1 = R + s
	base.MemoryFill(m, a1, int32(48), h)
	a2 = a1
	goto u
v:
	A = an
	goto w
x:
	if A != 0 {
		au = A
		av = y
		aw = z
		ax = S
		ay = n
		az = o
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(T^-1) < uint32(w) {
		C = A
		D = y
		E = z
		F = T
		G = n
		H = o
		I = t
		goto a
	}
	a3 = T - k
	a4 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	U = base.B2i32(uint32(a4) < uint32(a3))
	i = a3
	p = a4
	u = T
	goto y
z:
	if U == 0 {
		goto T
	}
	a5 = 1
	if uint32(p) <= uint32(a5) {
		goto U
	}
	ao = p
V:
	if 2 <= uint32(i) {
		goto W
	}
	a6 = ao
X:
	a7 = c + 8
	bS = *(*int32)(unsafe.Add(a, uint32(a7)))
	B = a6
	W = a7
	X = bS
	goto A
T:
	bR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ar = U
	Y = bR
	as = n
	at = o
	goto F
U:
	ao = a5
	goto V
W:
	V = ao
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V < 0 {
		C = V
		D = i
		E = p
		F = u
		G = n
		H = o
		I = t
		goto a
	}
	ap = V << 1
	if uint32(ap) < uint32(i) {
		V = ap
		goto Y
	}
	a6 = ap
	goto X
B:
	m.StepsLeft = b - 1
	bU = Fn5800(m, X, B, p)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	bV = m.G1
	if bV == a8 {
		aB = B
		aC = i
		aD = p
		aE = u
		aF = W
		aG = X
		aH = t
		aI = a8
		goto b
	}
	aq = bU
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = B
	*(*int32)(unsafe.Add(a, uint32(W))) = aq
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if w == 0 {
		au = ar
		av = i
		aw = Y
		ax = u
		ay = as
		az = at
		goto d
	}
	base.MemoryCopy(m, Y+u, k+L+16, w)
	goto H
I:
	m.G0 = L + 16
	m.StepsLeft = b
	return
J:
	a9 = 0
	b0 = m.G1
	if b0 == 2 {
		goto Z
	}
	ba = a9
aa:
	b7 = m.G1
	if b7 == 2 {
		goto ab
	}
	bb = a9
ac:
	ce = m.G1
	if ce == 0 {
		goto ad
	}
	aA = ba
ae:
	cg = m.G1
	bc = 0
	if base.B2i32(cg == bc)|base.B2i32(bb == bc) != 0 {
		goto af
	}
ag:
	cj = m.G1
	if cj == 0 {
		goto ah
	}
ai:
	cu = m.G1
	if cu == 1 {
		aB = C
		aC = D
		aD = E
		aE = F
		aF = G
		aG = H
		aH = I
		aI = 2
		goto b
	}
	goto K
Z:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	ba = b6
	goto aa
aj:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + be
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aA
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + be
	goto ai
ab:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	bb = cd
	goto ac
ad:
	cf = *(*int32)(unsafe.Add(a, _consts[95]))
	aA = cf
	goto ae
af:
	bd = 1
	m.StepsLeft = b - 1
	ch = Fn12642(m, 25393233, 33, bd, aA)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == bd {
		goto aj
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn12489(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12002(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var f, aO, aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, c, n, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, a6, a7, a8, a9, ba, bb, bc, p, bd, be, b, ak, w, al, bf int32
	var q, am, an, ao, ap, aq, bg, ar, as, at, au, av, x, r, s, o int32
	var y, z, A, B, C, D, E, bh, aw, F, bi, bj, bk, bl, bm, i int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, t, G, H, I, J, K, L int32
	var N, ax, bw, bx, by, bz, bA, bB, bC, ay, bD, az, k, aA, bE, bF int32
	var O, aB, aC, u, bG, aD, bH, bI, aE, h, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, j, bR, bS, bT, aF, bU, l, bV, aG, aH, bW, v, P, bX int32
	var aI, Q, R, bY, aJ, bZ, b0, b1, S, b2, T, b3, aK, b4, b5, aL int32
	var aM, b6, U, V, W, X, Y, b7, b8, b9, ca, cb, cc, e, cd, ce int32
	var cf int32
	var aN, cg, ch, ci, cj, ck, cl, cm, cn, co int64
	f = 0
	aO = m.G1
	if aO == 2 {
		goto e
	}
	c = l0
	n = l1
	Z = f
	aa = f
	ab = f
	ac = f
	ad = f
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
	aj = f
f:
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	p = f
h:
	bd = m.G1
	if bd == 0 {
		goto i
	}
	x = Z
	r = aa
	s = ab
	o = ac
	y = ad
	z = ae
	A = af
	B = ag
	C = ah
	D = ai
	E = aj
j:
	bh = m.G1
	aw = 0
	if base.B2i32(bh == aw)|base.B2i32(p == aw) != 0 {
		goto k
	}
	l = r
l:
	bV = m.G1
	if bV == 0 {
		goto m
	}
	Q = s
	R = o
n:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(p == 1) != 0 {
		goto o
	}
p:
	b0 = m.G1
	if b0 == 0 {
		goto q
	}
	S = Q
r:
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	T = n
t:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(p == 2) != 0 {
		goto u
	}
	aL = l
v:
	aM = aL
w:
	b6 = m.G1
	if b6 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 52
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
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aT
	n = a5
	Z = aU
	aa = aV
	ab = aW
	ac = aX
	ad = aY
	ae = aZ
	af = a0
	ag = a1
	ah = a2
	ai = a3
	aj = a4
	goto f
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = Y
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = E
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 52
	m.StepsLeft = g
	return 0
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	p = bc
	goto h
i:
	be = m.G0
	b = be - 80
	m.G0 = b
	ak = *(*int32)(unsafe.Add(a, uint32(c+204)))
	w = *(*int32)(unsafe.Add(a, uint32(c+200)))
	al = c + 28
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	am = bf + q
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak - w
	an = *(*int32)(unsafe.Add(a, uint32(c+172)))
	ao = w - an
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = w + q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak - ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap - an
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+477))))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	ar = c + 416
	cj = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cj
	as = 0
	at = 32
	if aq == q {
		goto y
	}
	au = as
z:
	if aq == 255 {
		goto A
	}
	av = au
B:
	x = b
	r = av
	s = bg
	o = as
	y = am
	z = ar
	A = b + 40
	B = b + at
	C = b + 24
	D = b + 16
	E = b + 8
	goto j
y:
	au = 18
	goto z
A:
	av = at
	goto B
k:
	F = 0
	bi = m.G1
	if bi == 2 {
		goto C
	}
	t = s
	G = y
	H = r
	I = A
	J = B
	K = C
	L = D
	N = E
	ax = F
D:
	bw = m.G1
	if bw == 2 {
		goto E
	}
	ay = F
F:
	bD = m.G1
	if bD == 0 {
		goto G
	}
	k = ax
	aA = F
H:
	bE = m.G1
	if bE == 0 {
		goto I
	}
J:
	bG = m.G1
	aD = 0
	if base.B2i32(bG == aD)|base.B2i32(ay == aD) != 0 {
		goto K
	}
	aE = k
L:
	h = aE
M:
	bJ = m.G1
	if bJ == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bU = m.G1
	if bU == 1 {
		U = n
		V = r
		W = s
		X = o
		Y = 0
		goto a
	}
	l = aF
	goto l
C:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 36
	bm = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	br = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = bn
	G = bv
	H = bo
	I = bp
	J = bq
	K = br
	L = bs
	N = bt
	ax = bu
	goto D
O:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = k
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 36
	aF = 0
	goto c
E:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ay = bC
	goto F
G:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	k = az
	aA = base.B2i32(az == 0)
	goto H
I:
	if aA != 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k+4)))
	O = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aB = bF - O
	aC = k + O
	u = (-12 - aC) & 3
	if uint32(aB) < uint32(u) {
		goto d
	}
	if !(uint32(aB-u) < 48) {
		*(*int32)(unsafe.Add(a, uint32(k+8))) = u + O + 48
		h = u + (aC + 12)
		goto M
	}
d:
	goto J
K:
	m.StepsLeft = g - 1
	bH = Fn11570(m, t, 48, 4)
	a = m.M
	g = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto O
	}
	aE = bH
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(H)
	bK = 142
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bK)
	ck = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = co
	aF = h
	goto c
m:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(c+420))) = aG
	*(*int32)(unsafe.Add(a, uint32(z))) = 27887816
	aH = *(*int32)(unsafe.Add(a, uint32(c+456)))
	if aH == aG {
		v = o
		goto b
	}
	if aH == 27879632 {
		goto P
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+336)))
	if bW != 27879644 {
		v = o
		goto b
	}
	v = 8
b:
	P = l + 2
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	aI = v | bX
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(aI)
	Q = P
	R = aI
	goto n
P:
	v = 4
	goto b
o:
	m.StepsLeft = g - 1
	Fn11941(m, c)
	a = m.M
	g = m.StepsLeft
	aJ = 1
	bZ = m.G1
	if bZ == aJ {
		U = n
		V = l
		W = Q
		X = R
		Y = aJ
		goto a
	}
	goto p
q:
	b1 = *(*int32)(unsafe.Add(a, uint32(c+196)))
	S = base.B2i32(b1 != 153)
	goto r
s:
	if S != 0 {
		aM = l
		goto w
	}
	T = (n + 1) & 65535
	goto t
u:
	aK = 0
	m.StepsLeft = g - 1
	b4 = Fn12014(m, c, l, aK, aK, T)
	a = m.M
	g = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		U = T
		V = l
		W = S
		X = R
		Y = 2
		goto a
	}
	aL = b4
	goto v
x:
	m.G0 = x + 80
	m.StepsLeft = g
	return aM
}
func Fn12003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a8, a9, ba, bb, bc, f, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var h, d, D, i, P, av, aw, ae, ax, bm, bn, bo, bp, bq, br, bs int32
	var j, bt, bu, Q, ay, az, c, af, E, bv, aA, bw, bx, aB, k, R int32
	var by, F, bz, aC, bA, ag, bB, bC, bD, bE, bF, aD, bG, bH, v, aE int32
	var bI, bJ, bK, bL, bM, bN, bO, aF, bP, G, aG, bQ, aH, bR, ah, bS int32
	var aI, bT, bU, aJ, bV, aK, bW, bX, aL, ai, bY, bZ, b0, b1, b2, b3 int32
	var b4, aM, b5, b6, b7, aj, aN, b8, H, b9, ak, aO, ca, aP, w, S int32
	var cb, n, o, cc, T, cd, ce, cf, aQ, cg, U, ch, ci, cj, al, ck int32
	var cl, l, V, W, X, cm, Y, cn, co, cp, x, cq, am, cr, cs, Z int32
	var ct, cu, cv, I, cw, an, cx, cy, cz, cA, cB, aa, cC, cD, cE, cF int32
	var e, J, y, aR, cG, cH, cI, cJ, cK, cL, cM, ao, cN, cO, cP, aS int32
	var cQ, cR, z, aT, cS, cT, A, cU, cV, cW, aU, cX, aV, aW, ab, K int32
	var aX, aY, cY, aZ, cZ, c0, c1, a0, ac, c2, c3, L, ap, c4, c5, a1 int32
	var N, O, c6, c7, c8, aq, ar, as, at, c9, a2, da, a3, a4, a5, a6 int32
	var a7, db, dc, dd, de, df, dg, ad, dh, di, dj, dk, dl, au, dm, dn int32
	var p, q, r, s, t, u, do, dp, dq, dr, ds, dt, g, du, dv, dw int32
	var dx, B int64
	C = 0
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	h = l0
	d = l1
	D = l2
	i = l3
	P = l4
	av = C
	aw = C
	ae = C
	ax = C
l:
	bm = m.G1
	if bm == 2 {
		goto m
	}
	j = C
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	c = av
	af = aw
	E = ax
p:
	bv = m.G1
	aA = 0
	if base.B2i32(bv == aA)|base.B2i32(j == aA) != 0 {
		goto q
	}
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	k = af
	R = ae
t:
	by = m.G1
	if by == 0 {
		goto u
	}
	F = R
v:
	bz = m.G1
	if F != 0 {
		goto w
	}
	aC = 1
x:
	if aC != 0 {
		goto y
	}
	w = k
	S = F
z:
	cb = m.G1
	if cb == 0 {
		goto A
	}
B:
	n = w
	o = S
c:
	cc = m.G1
	if cc == 0 {
		goto C
	}
	T = D
D:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	aQ = T
F:
	cg = m.G1
	if cg != 0 {
		goto G
	}
	U = c + 48
H:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
	al = d
J:
	ck = m.G1
	if ck == 0 {
		goto K
	}
	l = al
	V = U
	W = n
	X = o
L:
	cm = m.G1
	if cm != 0 {
		goto M
	}
	Y = l + 184
N:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(j == 4) != 0 {
		goto O
	}
	x = Y
P:
	cq = m.G1
	if cq != 0 {
		goto Q
	}
	am = base.B2i32(V != 2)
R:
	cr = m.G1
	if cr == 0 {
		goto S
	}
	Z = am
T:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(j == 5) != 0 {
		goto U
	}
	I = x
V:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(j == 6) != 0 {
		goto W
	}
X:
	dl = m.G1
	if dl == 0 {
		goto Y
	}
	au = I
h:
	dm = m.G1
	if dm == 0 {
		goto Z
	}
e:
	dn = m.G1
	if dn == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
k:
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
	h = bd
	d = bl
	D = be
	i = bf
	P = bg
	av = bh
	aw = bi
	ae = bj
	ax = bk
	goto l
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = u
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 36
	m.StepsLeft = b
	return
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	j = bs
	goto n
o:
	bu = m.G0
	Q = bu + -64
	m.G0 = Q
	ay = *(*int32)(unsafe.Add(a, uint32(d+204)))
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = ay
	az = d + 196
	dx = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(Q)+48)) = dx
	c = Q
	af = ay
	E = az
	goto p
q:
	m.StepsLeft = b - 1
	Fn11941(m, d)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		p = d
		q = D
		r = i
		s = af
		t = ae
		u = 0
		goto a
	}
	goto r
s:
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	k = aB
	R = base.B2i32(aB == 129)
	goto t
u:
	if R != 0 {
		n = k
		o = R
		goto c
	}
	F = base.B2i32(i&1 == 0)
	goto v
w:
	aC = bz
	goto x
y:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 1) != 0 {
		goto ac
	}
	H = F
ad:
	b9 = m.G1
	if b9 != 0 {
		goto ae
	}
	if H != 0 {
		n = k
		o = H
		goto c
	}
	ak = k - 158
	if int32(1)<<(uint(ak)%32)&385 != 0 {
		goto af
	}
	aO = 0
ag:
	if aO != 0 {
		n = ak
		o = H
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	aP = ca
ah:
	w = aP
	S = H
	goto z
ac:
	ag = 0
	bB = m.G1
	if bB == 2 {
		goto ai
	}
	v = k
	aE = ag
aj:
	bI = m.G1
	if bI == 2 {
		goto ak
	}
	aF = ag
al:
	bP = m.G1
	if bP == 0 {
		goto am
	}
	G = aE
	aG = ag
an:
	bQ = m.G1
	if bQ == 0 {
		goto ao
	}
	ah = v
ap:
	bS = m.G1
	aI = 0
	if base.B2i32(bS == aI)|base.B2i32(aF == aI) != 0 {
		goto aq
	}
ar:
	bU = m.G1
	if bU == 0 {
		goto as
	}
	aJ = ah
at:
	bV = m.G1
	if bV == 0 {
		goto au
	}
	aK = aJ
av:
	bW = m.G1
	if bW == 0 {
		goto aw
	}
	aL = G
ax:
	ai = aL
i:
	bY = m.G1
	if bY == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = 1
	b8 = m.G1
	if b8 == aN {
		p = d
		q = D
		r = i
		s = k
		t = F
		u = aN
		goto a
	}
	H = aj
	goto ad
ai:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(aD)))
	bH = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	v = bG
	aE = bH
	goto aj
az:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = ah
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = G
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	aj = 0
	goto f
ak:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aF = bO
	goto al
am:
	G = 0
	aG = v - 1
	goto an
ao:
	switch aG {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		ai = G
		goto i
	default:
		aK = v
		goto av
	case 26, 156, 158, 159, 160, 161, 162, 163:
		aJ = v
		goto at
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v*12)+uint32(_consts[96])))
	bR = base.B2i32(aH == 0)
	if aH == 0 {
		ai = G
		goto i
	}
	ah = bR
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn12546(m, 25307324, 25298763, 13365, 25223508)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto az
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aj = 1
	goto f
aw:
	bX = *(*int32)(unsafe.Add(a, uint32(aK*12)+uint32(_consts[96])))
	aL = base.B2i32(bX == 0)
	goto ax
ay:
	aj = ai
	goto f
ae:
	aP = k
	goto ah
af:
	aO = base.B2i32(uint32(ak) <= 8)
	goto ag
A:
	if w == 30 {
		n = w
		o = S
		goto c
	}
	if w != 6 {
		l = d
		V = D
		W = w
		X = S
		goto L
	}
	goto B
C:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	T = (P + 1) & 65535
	goto D
E:
	m.StepsLeft = b - 1
	ce = Fn12013(m, d, c, 0, i, T)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		p = d
		q = T
		r = i
		s = n
		t = o
		u = 2
		goto a
	}
	aQ = ce
	goto F
G:
	U = aQ
	goto H
I:
	m.StepsLeft = b - 1
	ci = Fn12075(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		p = d
		q = U
		r = i
		s = n
		t = o
		u = 3
		goto a
	}
	al = ci
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	cl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cl
	goto e
M:
	Y = i
	goto N
O:
	m.StepsLeft = b - 1
	co = Fn12113(m, l, Y)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		p = l
		q = V
		r = Y
		s = W
		t = X
		u = 4
		goto a
	}
	x = co
	goto P
Q:
	am = V
	goto R
S:
	if am != 0 {
		au = x
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if cs != 3 {
		au = x
		goto h
	}
	Z = (P + 1) & 65535
	goto T
U:
	m.StepsLeft = b - 1
	cu = Fn12096(m, l, x, Z)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		p = l
		q = Z
		r = x
		s = W
		t = X
		u = 5
		goto a
	}
	I = cu
	goto V
W:
	an = 0
	cx = m.G1
	if cx == 2 {
		goto aA
	}
	e = l
	J = I
	y = 1
	aR = an
aB:
	cG = m.G1
	if cG == 2 {
		goto aC
	}
	ao = an
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
	z = aR
	aT = an
aF:
	cS = m.G1
	cT = m.G1
	if cT != 0 {
		goto aG
	}
	switch z {
	case 0:
		goto aH
	default:
		N = y
		O = z
	case 8:
		goto aI
	case 9:
		goto aJ
	}
d:
	c6 = m.G1
	if c6 == 0 {
		goto aK
	}
	aq = e
	ar = J
	as = N
	at = O
aL:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(ao == 1) != 0 {
		goto aM
	}
b:
	dk = m.G1
	if dk == 1 {
		p = l
		q = Z
		r = I
		s = W
		t = X
		u = 6
		goto a
	}
	goto X
aA:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 16
	cB = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	e = cC
	J = cD
	y = cE
	aR = cF
	goto aB
j:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a7
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a6
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	goto b
aC:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ao = cM
	goto aD
aE:
	if y != 0 {
		goto aN
	}
aO:
	cP = *(*int32)(unsafe.Add(a, uint32(e+320)))
	aS = cP << 3
	cQ = *(*int32)(unsafe.Add(a, uint32(e+316)))
	cR = *(*int32)(unsafe.Add(a, uint32(aS+cQ)))
	z = cR - 16
	aT = aS
	goto aF
aN:
	cO = *(*int32)(unsafe.Add(a, uint32(e+196)))
	if cO == 54 {
		goto b
	}
	goto aO
g:
	c4 = m.G1
	if c4 == 0 {
		goto aP
	}
	a1 = L
aQ:
	N = a1
	O = ap
	goto d
aG:
	ab = y
	K = z
	aX = aT
aR:
	if aX != 0 {
		goto aS
	}
	aY = 1
aT:
	if aY != 0 {
		goto aU
	}
	ac = ab
aV:
	c2 = m.G1
	if c2 == 0 {
		goto aW
	}
	L = ac
	ap = K
	goto g
aJ:
	cX = base.B2i32(y == 0)
	if y == 0 {
		N = cX
		O = z
		goto d
	}
	aV = e + 196
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	ab = aW
	K = aV
	aX = base.B2i32(aW != 15)
	goto aR
aH:
	cW = *(*int32)(unsafe.Add(a, uint32(e+196)))
	aU = cW - 3
	switch aU {
	case 0, 8:
		goto b
	default:
		N = aU
		O = z
		goto d
	}
aI:
	A = *(*int32)(unsafe.Add(a, uint32(e+196)))
	cU = base.B2i32(17 < uint32(A))
	if 17 < uint32(A) {
		L = A
		ap = cU
		goto g
	}
	cV = base.B2i32(int32(1)<<(uint(A)%32)&165896 == 0)
	if int32(1)<<(uint(A)%32)&165896 == 0 {
		L = A
		ap = cV
		goto g
	}
	goto b
aS:
	aY = cS
	goto aT
aU:
	cY = m.G1
	aZ = 0
	if base.B2i32(cY == aZ)|base.B2i32(ao == aZ) != 0 {
		goto aX
	}
aY:
	c0 = m.G1
	if c0 != 0 {
		goto aZ
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(K)))
	a0 = c1
a0:
	ac = a0
	goto aV
aX:
	m.StepsLeft = b - 1
	Fn11941(m, e)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		a3 = e
		a4 = J
		a5 = ab
		a6 = K
		a7 = 0
		goto j
	}
	goto aY
aZ:
	a0 = ab
	goto a0
aW:
	c3 = base.B2i32(ac == 17)
	if ac == 17 {
		goto b
	}
	N = c3
	O = K
	goto d
aP:
	c5 = base.B2i32(L == 54)
	if L == 54 {
		goto b
	}
	a1 = c5
	goto aQ
aK:
	c7 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	c8 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	aq = e + 276
	ar = c8
	as = e + 4
	at = c7
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn11636(m, as, aq, at, ar, 299)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	da = m.G1
	if da == a2 {
		a3 = aq
		a4 = ar
		a5 = as
		a6 = at
		a7 = a2
		goto j
	}
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	goto e
Z:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	goto e
aa:
	m.G0 = c - -64
	goto ab
}
func Fn12213(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a3, a4, a5, a6, a7, j, a8, a9, ba, bb, bc, bd, be, bf, k int32
	var c, y, U, t, V, W, u, bg, bh, bi, bj, bk, bl, bm, D, bn int32
	var bo, X, Y, bp, Z, l, v, bq, br, r, aa, ab, E, ac, ad, w int32
	var e, x, ae, z, bs, bt, F, af, ag, A, bu, ah, bv, bw, ai, s int32
	var bx, aj, G, B, ak, by, H, al, bz, am, I, an, bA, C, ao, ap int32
	var aq, J, ar, as, at, au, av, bB, bC, aw, ax, bD, ay, az, K, aA int32
	var n, f, aB, aC, aD, aE, aF, aG, aH, o, g, aI, bE, aJ, bF, p int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, d, aK, L, aL int32
	var h, aM, bS, aN, aO, bT, aP, bU, N, O, P, Q, bV, aQ, bW, bX int32
	var bY, bZ, b0, b1, b2, aR, b3, b4, b5, b6, b7, b8, b9, aS, ca, cb int32
	var R, cc, aT, aU, cd, ce, cf, cg, ch, ci, cj, ck, aV, cl, cm, cn int32
	var co, cp, aW, cq, cr, aX, aY, aZ, a0, a1, cs, ct, cu, cv, cw, cx int32
	var q, cy, cz, cA int32
	var a2, S, T, cB, cC, cD, cE, cF, cG int64
	_ = cd
	i = 0
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	k = l0
	c = l1
	y = l2
	U = i
	t = i
	V = i
	W = i
	u = i
h:
	bg = m.G1
	if bg == 2 {
		goto i
	}
	D = i
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	Z = U
	l = V
	v = W
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	w = i
	e = Z
	x = t
	ae = i
	z = u
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
p:
	bu = m.G1
	ah = 0
	if base.B2i32(bu == ah)|base.B2i32(D == ah) != 0 {
		goto q
	}
	ai = k
r:
	s = ai
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	ar = e
u:
	as = s
	at = ar
	au = x
	av = z
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	N = as
	O = at
	P = au
	Q = av
c:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(D == 1) != 0 {
		goto x
	}
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	m.StepsLeft = b
	return
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 32
	a7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	be = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+28))
	k = a8
	c = a9
	y = ba
	U = bb
	t = bf
	V = bc
	W = bd
	u = be
	goto h
d:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = a1
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = aZ
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 32
	m.StepsLeft = b
	return
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	D = bm
	goto j
k:
	bo = m.G0
	X = bo - 16
	m.G0 = X
	Y = c + 12
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = Y
	l = X
	v = bp
	goto l
m:
	if v == 0 {
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if uint32(br) < uint32(int32(uint32(r)>>2)*3) {
		as = k
		at = r
		au = t
		av = u
		goto v
	}
	if r < 0 {
		N = k
		O = r
		P = t
		Q = u
		goto c
	}
	if 134217728 <= uint32(r) {
		N = k
		O = r
		P = t
		Q = u
		goto c
	}
	aa = 1
	ab = r << (uint(aa) % 32)
	E = ab
	ac = ab - aa
B:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	w = ad
	e = E << 4
	x = ac
	ae = base.B2i32(ad == 0)
	z = E
	goto n
A:
	E = 16
	ac = 15
	goto B
o:
	if ae != 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w+4)))
	F = *(*int32)(unsafe.Add(a, uint32(w+8)))
	af = bt - F
	ag = w + F
	A = (-12 - ag) & 7
	if uint32(af) < uint32(A) {
		goto e
	}
	if !(uint32(af-A) < uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(w+8))) = A + (e + F)
		s = A + (ag + 12)
		goto s
	}
e:
	goto p
q:
	m.StepsLeft = b - 1
	bv = Fn11570(m, k, e, 8)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		aX = k
		aY = e
		aZ = x
		a0 = z
		a1 = 0
		goto d
	}
	ai = bv
	goto r
t:
	if e != 0 {
		goto C
	}
D:
	if v == 0 {
		J = e
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aj == 0 {
		J = e
		goto f
	}
	G = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = v + G<<4
	ak = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ak != 0 {
		goto F
	}
	ap = B
G:
	aq = G + 1
	if aj != aq {
		G = aq
		goto E
	}
	J = ap
f:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = z
	*(*int32)(unsafe.Add(a, uint32(c+12))) = s
	ar = J
	goto u
C:
	base.MemoryFill(m, s, int32(0), e)
	goto D
F:
	by = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a2 = *(*int64)(unsafe.Add(a, uint32(B)))
	H = x & base.I32_wrap_i64(a2)
	al = H<<4 + s
	bz = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if bz != 0 {
		goto H
	}
	C = al
	ao = H
I:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = by
	*(*int64)(unsafe.Add(a, uint32(C))) = a2
	*(*int32)(unsafe.Add(a, uint32(C+8))) = ak
	ap = ao
	goto G
H:
	am = H
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = x & (am + 1)
	an = I<<4 + s
	bA = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if bA != 0 {
		am = I
		goto J
	}
	C = an
	ao = I
	goto I
w:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int64)(unsafe.Add(a, uint32(bC+y<<3)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = S
	m.StepsLeft = b - 1
	T = Fn12251(m, base.I32_wrap_i64(S), base.I32_wrap_i64(int64(uint64(S)>>32)))
	a = m.M
	b = m.StepsLeft
	cB = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = cB
	aw = c + 12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	bD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ay = bD - 1
	az = ay & base.I32_wrap_i64(T)
	K = ax + az<<4
	aA = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aA == 0 {
		h = K
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aB = 8
	aC = f - aB
	aD = 4
	aE = f - aD
	aF = 2
	aG = f - aF
	aH = aA
	o = K
	g = ax
	aI = az
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int64)(unsafe.Add(a, uint32(o)))
	if cC != T {
		d = g
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = bE + aH<<3
	bF = *(*int32)(unsafe.Add(a, uint32(aJ-4)))
	if bF != f {
		d = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aJ-8)))
	if base.B2i32(uint32(f) < 17) == 0 {
		goto L
	}
	if base.B2i32(uint32(f) < uint32(aB)) == 0 {
		goto M
	}
	if base.B2i32(uint32(f) < uint32(aD)) == 0 {
		goto N
	}
	if base.B2i32(uint32(f) < uint32(aF)) == 0 {
		goto O
	}
	if f != 1 {
		h = o
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bQ == bR {
		h = o
		goto b
	}
	d = g
a:
	aK = (aI + 1) & ay
	L = d + aK<<4
	aL = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if aL != 0 {
		aH = aL
		o = L
		g = d
		aI = aK
		goto K
	}
	h = L
b:
	aM = h + 8
	bS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bS == 0 {
		goto P
	}
Q:
	aP = h + 12
	bU = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bU + 1
	m.G0 = l + 16
	m.StepsLeft = b
	return
L:
	m.StepsLeft = b - 1
	bG = Fn11671(m, p, n, f)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		h = o
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aw)))
	d = bH
	goto a
M:
	cD = *(*int64)(unsafe.Add(a, uint32(p)))
	cE = *(*int64)(unsafe.Add(a, uint32(n)))
	if cD != cE {
		d = g
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(p+aC)))
	cG = *(*int64)(unsafe.Add(a, uint32(n+aC)))
	if cF != cG {
		d = g
		goto a
	}
	h = o
	goto b
N:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if bI != bJ {
		d = g
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p+aE)))
	bL = *(*int32)(unsafe.Add(a, uint32(n+aE)))
	if bK != bL {
		d = g
		goto a
	}
	h = o
	goto b
O:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if bM != bN {
		d = g
		goto a
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(p+aG))))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(n+aG))))
	if bO != bP {
		d = g
		goto a
	}
	h = o
	goto b
P:
	*(*int64)(unsafe.Add(a, uint32(h))) = T
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = y + aN
	aO = c + 16
	bT = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bT + aN
	goto Q
x:
	aQ = 0
	bW = m.G1
	if bW == 2 {
		goto R
	}
	aR = aQ
S:
	b3 = m.G1
	if b3 == 2 {
		goto T
	}
	aS = aQ
U:
	ca = m.G1
	if ca == 0 {
		goto V
	}
	R = aR
W:
	cc = m.G1
	aT = 0
	if base.B2i32(cc == aT)|base.B2i32(aS == aT) != 0 {
		goto X
	}
Y:
	cf = m.G1
	if cf == 0 {
		goto Z
	}
aa:
	aW = 1
	cq = m.G1
	if cq == aW {
		aX = N
		aY = O
		aZ = P
		a0 = Q
		a1 = aW
		goto d
	}
	goto y
R:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aR = b2
	goto S
ab:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aV
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = R
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aV
	goto aa
T:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aS = b9
	goto U
V:
	cb = *(*int32)(unsafe.Add(a, _consts[95]))
	R = cb
	goto W
X:
	aU = 1
	m.StepsLeft = b - 1
	cd = Fn12642(m, 25393233, 33, aU, R)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aU {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn12489(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12218(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c1, c2, c3, c4, c5, e, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, c, y, d, a3, h, aC, aD, i, j, o, k, l, di int32
	var dj, dk, dl, dm, dn, do, p, dp, bT, dq, dr, ds, z, dt, A, du int32
	var dv, dw, dx, dy, q, dz, dA, dB, dC, dD, dE, dF, dG, r, B, bU int32
	var aE, aF, a4, V, W, dH, dI, dJ, dK, dL, dM, dN, a5, dO, af, dP int32
	var aG, bV, bW, C, aH, s, X, dQ, dR, bX, a6, aI, a7, bY, bZ, dS int32
	var ag, aJ, aK, dT, b0, dU, dV, a8, dW, aL, a9, ba, bb, dX, bc, bd int32
	var be, bf, bg, bh, dY, bi, bj, bk, bl, bm, bn, dZ, b1, d0, d1, b2 int32
	var b3, b4, b5, b6, b7, b8, d2, d3, d4, d5, d6, d7, t, d8, d9, ea int32
	var b9, eb, ec, ca, ed, n, ah, ee, ef, eg, eh, ei, cb, aM, aN, ej int32
	var bo, aO, cc, ek, aP, bp, bq, D, el, E, em, en, eo, ep, eq, u int32
	var er, es, et, eu, ev, ew, ex, ey, v, F, cd, aQ, aR, br, Y, Z int32
	var ez, eA, eB, eC, eD, eE, eF, bs, eG, ai, eH, aS, ce, cf, G, aT int32
	var w, aa, eI, eJ, cg, bt, aU, bu, ch, ci, eK, aj, aV, aW, eL, cj int32
	var eM, eN, bv, eO, aX, bw, bx, by, eP, bz, bA, bB, bC, bD, bE, eQ int32
	var bF, bG, bH, bI, bJ, bK, eR, ck, eS, eT, cl, cm, cn, co, cp, cq int32
	var cr, eU, eV, eW, eX, eY, eZ, x, e0, e1, e2, e3, e4, cs, ct, aY int32
	var bL, ab, e5, cu, cv, cw, ac, ad, ae, H, bM, aZ, cx, cy, a0, e6 int32
	var e7, e8, cz, ak, al, e9, bN, fa, cA, cB, cC, fb, cD, fc, cE, fd int32
	var a1, am, an, ao, ap, fe, ff, fg, bO, fh, fi, cF, aq, bP, cG, bQ int32
	var bR, fj, cH, a2, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, fk, ar, as, at, au, av, aw, ax, ay, az, aA, aB, fl, cV, fm int32
	var fn, fo, fp, fq, fr, fs, cW, ft, fu, fv, fw, fx, fy, fz, cX, fA int32
	var fB, bS, fC, cY, cZ, fD, fE, fF, fG, fH, fI, fJ, fK, c0, fL, fM int32
	var fN, fO, fP, fQ, fR, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, fS, fT, fU, fV, fW, fX, f, fY, fZ, f0 int32
	_ = fD
	g = 0
	c1 = m.G1
	if c1 == 2 {
		goto k
	}
	c = l0
	y = l1
	d = l2
	a3 = g
	h = g
	aC = g
	aD = g
	i = g
	j = g
	o = g
	k = g
	l = g
l:
	di = m.G1
	if di == 2 {
		goto m
	}
	p = g
n:
	dp = m.G1
	bT = 0
	if base.B2i32(dp == bT)|base.B2i32(p == bT) != 0 {
		goto o
	}
p:
	dr = m.G1
	if dr == 0 {
		goto q
	}
	z = a3
r:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	ec = m.G1
	if ec == 0 {
		goto u
	}
	n = aC
	ah = aD
v:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
x:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(p == 3) != 0 {
		goto y
	}
z:
	ei = m.G1
	if ei == 0 {
		goto A
	}
	aM = y
	aN = ah
B:
	ej = m.G1
	if ej == 0 {
		goto C
	}
	aP = aM
	bp = z
	bq = aN
	D = o
D:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(p == 4) != 0 {
		goto E
	}
F:
	e4 = m.G1
	if e4 == 0 {
		goto G
	}
	aY = aP
	bL = bp
	ab = bq
H:
	e5 = m.G1
	if e5 == 0 {
		goto I
	}
	cv = c
	cw = aY
	ac = k
	ad = l
J:
	ae = cv
	H = cw
	bM = bL
	aZ = h
	cx = n
	cy = i
	a0 = j
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = m.G1
	if e6 == 0 {
		goto L
	}
	ak = cx
	al = cy
M:
	e9 = m.G1
	if e9 == 0 {
		goto N
	}
	a1 = bM
	am = aZ
	an = ak
	ao = al
	ap = a0
O:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(p == 5) != 0 {
		goto P
	}
Q:
	fg = m.G1
	if fg == 0 {
		goto R
	}
	cF = a1
S:
	aq = cF
	bP = am
	cG = an
	bQ = ao
	bR = ap
T:
	fj = m.G1
	if fj == 0 {
		goto U
	}
	cJ = ae
	cK = H
	cL = cG
V:
	cM = cJ
	cN = cK
	cO = aq
	cP = bP
	cQ = cL
	cR = bQ
	cS = bR
	cT = ac
	cU = ad
W:
	fk = m.G1
	if fk == 0 {
		goto X
	}
	ar = cM
	as = cN
	at = cO
	au = cP
	av = cQ
	aw = ab
	ax = cR
	ay = cS
	az = D
	aA = cT
	aB = cU
b:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(p == 6) != 0 {
		goto Y
	}
Z:
	fR = m.G1
	if fR == 0 {
		goto aa
	}
	m.StepsLeft = b
	return
k:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 48
	c5 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	da = *(*int32)(unsafe.Add(a, uint32(e)+16))
	db = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	de = *(*int32)(unsafe.Add(a, uint32(e)+32))
	df = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+44))
	c = c6
	y = c7
	d = c8
	a3 = c9
	h = dh
	aC = da
	aD = db
	i = dc
	j = dd
	o = de
	k = df
	l = dg
	goto l
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = U
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = L
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 48
	m.StepsLeft = b
	return
m:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	p = do
	goto n
o:
	m.StepsLeft = b - 1
	Fn12219(m, c, d)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		I = c
		J = y
		K = a3
		L = h
		N = aC
		O = aD
		P = i
		Q = j
		R = o
		S = k
		T = l
		U = 0
		goto a
	}
	goto p
q:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ds
	goto r
s:
	A = 0
	du = m.G1
	if du == 2 {
		goto ab
	}
	r = d
	B = 4
	bU = A
	aE = A
	aF = A
	a4 = A
	V = A
	W = A
ac:
	dH = m.G1
	if dH == 2 {
		goto ad
	}
	a5 = A
ae:
	dO = m.G1
	if dO != 0 {
		goto af
	}
	af = base.B2i32(B == 0)
ag:
	dP = m.G1
	if dP == 0 {
		goto ah
	}
	C = af
	aH = aE
	s = aF
	X = a4
ai:
	dQ = m.G1
	if dQ == 0 {
		goto aj
	}
	ag = aH
	aJ = V
	aK = W
ak:
	dT = m.G1
	b0 = 0
	if base.B2i32(dT == b0)|base.B2i32(a5 == b0) != 0 {
		goto al
	}
	a8 = C
am:
	dW = m.G1
	if dW == 0 {
		goto an
	}
ao:
	aL = a8
	a9 = ag
	ba = aJ
	bb = aK
ap:
	dX = m.G1
	if dX == 0 {
		goto aq
	}
ar:
	bc = aL
	bd = a9
	be = s
	bf = X
	bg = ba
	bh = bb
c:
	dY = m.G1
	if dY == 0 {
		goto d
	}
	bi = bc
	bj = bd
	bk = be
	bl = bf
	bm = bg
	bn = bh
e:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(a5 == 1) != 0 {
		goto as
	}
at:
	d1 = m.G1
	if d1 == 0 {
		goto au
	}
d:
	b9 = 1
	eb = m.G1
	if eb == b9 {
		I = c
		J = y
		K = z
		L = h
		N = aC
		O = aD
		P = i
		Q = j
		R = o
		S = k
		T = l
		U = b9
		goto a
	}
	goto t
ab:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 32
	dy = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(q)))
	dA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(q)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(q)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = dz
	B = dG
	bU = dA
	aE = dB
	aF = dC
	a4 = dD
	V = dE
	W = dF
	goto ac
f:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = b8
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(t))) = r
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = b5
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = b6
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = b7
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 32
	goto d
ad:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	a5 = dN
	goto ae
af:
	af = bU
	goto ag
ah:
	if af != 0 {
		bc = af
		bd = aE
		be = aF
		bf = a4
		bg = V
		bh = W
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aG^-1) < uint32(B) {
		bi = af
		bj = aE
		bk = aF
		bl = aG
		bm = V
		bn = W
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bW = B + aG
	C = bV
	aH = base.B2i32(uint32(bV) < uint32(bW))
	s = bW
	X = aG
	goto ai
aj:
	if aH == 0 {
		goto av
	}
	bX = 1
	if uint32(C) <= uint32(bX) {
		goto aw
	}
	a6 = C
ax:
	if 2 <= uint32(s) {
		goto ay
	}
	bY = a6
az:
	bZ = r + 8
	dS = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ag = bY
	aJ = dS
	aK = bZ
	goto ak
av:
	dR = *(*int32)(unsafe.Add(a, uint32(r+8)))
	aL = dR
	a9 = aH
	ba = V
	bb = W
	goto ap
aw:
	a6 = bX
	goto ax
ay:
	aI = a6
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI < 0 {
		bi = C
		bj = aI
		bk = s
		bl = X
		bm = V
		bn = W
		goto e
	}
	a7 = aI << 1
	if uint32(a7) < uint32(s) {
		aI = a7
		goto aA
	}
	bY = a7
	goto az
al:
	m.StepsLeft = b - 1
	dU = Fn5800(m, aJ, ag, C)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		b2 = C
		b3 = ag
		b4 = s
		b5 = X
		b6 = aJ
		b7 = aK
		b8 = 0
		goto f
	}
	a8 = dU
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(aK))) = a8
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if B == 0 {
		bc = aL
		bd = a9
		be = s
		bf = X
		bg = ba
		bh = bb
		goto c
	}
	base.MemoryFill(m, aL+X, int32(0), B)
	goto ar
as:
	m.StepsLeft = b - 1
	Fn11579(m)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	d0 = m.G1
	if d0 == b1 {
		b2 = bi
		b3 = bj
		b4 = bk
		b5 = bl
		b6 = bm
		b7 = bn
		b8 = b1
		goto f
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ca = c + 372
	ed = *(*int32)(unsafe.Add(a, uint32(ca)))
	n = ca
	ah = ed
	goto v
w:
	m.StepsLeft = b - 1
	Fn11591(m, d, ah)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		I = c
		J = y
		K = z
		L = h
		N = n
		O = ah
		P = i
		Q = j
		R = o
		S = k
		T = l
		U = 2
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn12220(m, y, d)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		I = c
		J = y
		K = z
		L = h
		N = n
		O = ah
		P = i
		Q = j
		R = o
		S = k
		T = l
		U = 3
		goto a
	}
	goto z
A:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = cb
	aN = base.B2i32(cb == -1)
	goto B
C:
	if aN != 0 {
		ar = c
		as = aM
		at = z
		au = h
		av = n
		aw = aN
		ax = i
		ay = j
		az = o
		aA = k
		aB = l
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(bo+z))) = aM
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	cc = base.B2i32(536870912 <= uint32(aO))
	if 536870912 <= uint32(aO) {
		ar = c
		as = aO
		at = cc
		au = h
		av = n
		aw = bo
		ax = i
		ay = j
		az = o
		aA = k
		aB = l
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = aO << 3
	bp = cc
	bq = bo
	D = ek
	goto D
E:
	E = 0
	em = m.G1
	if em == 2 {
		goto aB
	}
	v = d
	F = aP
	cd = E
	aQ = E
	aR = E
	br = E
	Y = E
	Z = E
aC:
	ez = m.G1
	if ez == 2 {
		goto aD
	}
	bs = E
aE:
	eG = m.G1
	if eG != 0 {
		goto aF
	}
	ai = base.B2i32(F == 0)
aG:
	eH = m.G1
	if eH == 0 {
		goto aH
	}
	G = ai
	aT = aQ
	w = aR
	aa = br
aI:
	eI = m.G1
	if eI == 0 {
		goto aJ
	}
	aj = aT
	aV = Y
	aW = Z
aK:
	eL = m.G1
	cj = 0
	if base.B2i32(eL == cj)|base.B2i32(bs == cj) != 0 {
		goto aL
	}
	bv = G
aM:
	eO = m.G1
	if eO == 0 {
		goto aN
	}
aO:
	aX = bv
	bw = aj
	bx = aV
	by = aW
aP:
	eP = m.G1
	if eP == 0 {
		goto aQ
	}
aR:
	bz = aX
	bA = bw
	bB = w
	bC = aa
	bD = bx
	bE = by
g:
	eQ = m.G1
	if eQ == 0 {
		goto h
	}
	bF = bz
	bG = bA
	bH = bB
	bI = bC
	bJ = bD
	bK = bE
i:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(bs == 1) != 0 {
		goto aS
	}
aT:
	eT = m.G1
	if eT == 0 {
		goto aU
	}
h:
	e3 = m.G1
	if e3 == 1 {
		I = c
		J = aP
		K = bp
		L = h
		N = n
		O = bq
		P = i
		Q = j
		R = D
		S = k
		T = l
		U = 4
		goto a
	}
	goto F
aB:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 32
	eq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(u)))
	es = *(*int32)(unsafe.Add(a, uint32(u)+8))
	et = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(u)+28))
	ey = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = er
	F = ey
	cd = es
	aQ = et
	aR = eu
	br = ev
	Y = ew
	Z = ex
	goto aC
j:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = cr
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = v
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cn
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = cp
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = cq
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 32
	goto h
aD:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bs = eF
	goto aE
aF:
	ai = cd
	goto aG
aH:
	if ai != 0 {
		bz = ai
		bA = aQ
		bB = aR
		bC = br
		bD = Y
		bE = Z
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aS^-1) < uint32(F) {
		bF = ai
		bG = aQ
		bH = aR
		bI = aS
		bJ = Y
		bK = Z
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cf = F + aS
	G = ce
	aT = base.B2i32(uint32(ce) < uint32(cf))
	w = cf
	aa = aS
	goto aI
aJ:
	if aT == 0 {
		goto aV
	}
	cg = 1
	if uint32(G) <= uint32(cg) {
		goto aW
	}
	bt = G
aX:
	if 2 <= uint32(w) {
		goto aY
	}
	ch = bt
aZ:
	ci = v + 8
	eK = *(*int32)(unsafe.Add(a, uint32(ci)))
	aj = ch
	aV = eK
	aW = ci
	goto aK
aV:
	eJ = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aX = eJ
	bw = aT
	bx = Y
	by = Z
	goto aP
aW:
	bt = cg
	goto aX
aY:
	aU = bt
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU < 0 {
		bF = G
		bG = aU
		bH = w
		bI = aa
		bJ = Y
		bK = Z
		goto i
	}
	bu = aU << 1
	if uint32(bu) < uint32(w) {
		aU = bu
		goto a0
	}
	ch = bu
	goto aZ
aL:
	m.StepsLeft = b - 1
	eM = Fn5800(m, aV, aj, G)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		cl = G
		cm = aj
		cn = w
		co = aa
		cp = aV
		cq = aW
		cr = 0
		goto j
	}
	bv = eM
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(v+4))) = aj
	*(*int32)(unsafe.Add(a, uint32(aW))) = bv
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if F == 0 {
		bz = aX
		bA = bw
		bB = w
		bC = aa
		bD = bx
		bE = by
		goto g
	}
	base.MemoryFill(m, aX+aa, int32(0), F)
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn11579(m)
	a = m.M
	b = m.StepsLeft
	ck = 1
	eS = m.G1
	if eS == ck {
		cl = bF
		cm = bG
		cn = bH
		co = bI
		cp = bJ
		cq = bK
		cr = ck
		goto j
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cs = c + 376
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aY = base.B2i32(ct == 0)
	bL = ct
	ab = cs
	goto H
I:
	if aY != 0 {
		cM = c
		cN = aY
		cO = bL
		cP = h
		cQ = n
		cR = i
		cS = j
		cT = k
		cU = l
		goto W
	}
	cu = 0
	cv = cu
	cw = cu
	ac = c + 364
	ad = c + 368
	goto J
L:
	e7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+H)))
	cz = e8 & 1073741823
	ak = cz
	al = base.B2i32(cz == 0)
	goto M
N:
	if al != 0 {
		aq = bM
		bP = aZ
		cG = ak
		bQ = al
		bR = a0
		goto T
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if bN == -1 {
		ar = ae
		as = H
		at = bN
		au = aZ
		av = ak
		aw = ab
		ax = al
		ay = a0
		az = D
		aA = ac
		aB = ad
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ad)))
	cA = (ak - 1) << 3
	cB = D + cA
	cC = d + 8
	fb = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB+fb))) = bN
	cD = cA + fa
	fc = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = cD + 4
	fd = *(*int32)(unsafe.Add(a, uint32(cE)))
	a1 = cE
	am = cB
	an = fc
	ao = cC
	ap = fd
	goto O
P:
	m.StepsLeft = b - 1
	Fn11589(m, d, an, ap)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		I = ae
		J = H
		K = a1
		L = am
		N = an
		O = ab
		P = ao
		Q = ap
		R = D
		S = ac
		T = ad
		U = 5
		goto a
	}
	goto Q
R:
	bO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if bO == -1 {
		ar = ae
		as = H
		at = bO
		au = am
		av = an
		aw = ab
		ax = ao
		ay = ap
		az = D
		aA = ac
		aB = ad
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(am+fh+4))) = bO
	fi = *(*int32)(unsafe.Add(a, uint32(ab)))
	cF = fi
	goto S
U:
	cH = H + 8
	a2 = ae + 1
	cI = base.B2i32(uint32(a2) < uint32(aq))
	if uint32(a2) < uint32(aq) {
		ae = a2
		H = cH
		bM = aq
		aZ = bP
		cx = cI
		cy = bQ
		a0 = bR
		goto K
	}
	cJ = a2
	cK = cH
	cL = cI
	goto V
X:
	m.StepsLeft = b
	return
Y:
	cV = 0
	fm = m.G1
	if fm == 2 {
		goto a1
	}
	cW = cV
a2:
	ft = m.G1
	if ft == 2 {
		goto a3
	}
	cX = cV
a4:
	fA = m.G1
	if fA == 0 {
		goto a5
	}
	bS = cW
a6:
	fC = m.G1
	cY = 0
	if base.B2i32(fC == cY)|base.B2i32(cX == cY) != 0 {
		goto a7
	}
a8:
	fF = m.G1
	if fF == 0 {
		goto a9
	}
ba:
	fQ = m.G1
	if fQ == 1 {
		I = ar
		J = as
		K = at
		L = au
		N = av
		O = aw
		P = ax
		Q = ay
		R = az
		S = aA
		T = aB
		U = 6
		goto a
	}
	goto Z
a1:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	cW = fs
	goto a2
bb:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = 0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	c0 = 4
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + c0
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = bS
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + c0
	goto ba
a3:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	cX = fz
	goto a4
a5:
	fB = *(*int32)(unsafe.Add(a, _consts[95]))
	bS = fB
	goto a6
a7:
	cZ = 1
	m.StepsLeft = b - 1
	fD = Fn12642(m, 25393233, 33, cZ, bS)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == cZ {
		goto bb
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn12489(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bl, bm, bn, bo, bp, u, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, G, E, H, v, y, z, A, B, Z, I, bA, bB, bC, bD, bE int32
	var bF, bG, e, bH, ar, as, bI, bJ, bK, bL, bM, bN, bO, aa, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, at, au, bX, bY, av, bZ, b0, b1, b2, b3 int32
	var b4, aw, b5, b6, b7, b8, b9, ax, ca, d, cb, ay, cc, cd, ce, cf int32
	var cg, J, ch, ci, cj, ck, cl, ab, ac, ad, ae, af, cm, cn, co, cp int32
	var cq, cr, cs, ag, ct, az, cu, cv, O, cw, aA, cx, cy, aB, aC, cz int32
	var cA, cB, cC, cD, cE, K, cF, cG, cH, aD, aE, cI, c, cJ, cK, cL int32
	var r, cM, cN, cO, cP, ah, cQ, cR, cS, P, cT, aF, cU, cV, cW, cX int32
	var cY, aG, cZ, c0, Q, aH, c1, ai, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var aI, da, db, aj, dc, aJ, aK, aL, dd, de, aM, df, dg, dh, di, dj int32
	var dk, aN, dl, dm, dn, aO, do, s, dp, dq, dr, R, f, ds, aP, dt int32
	var du, dv, dw, dx, aQ, dy, dz, S, aR, dA, dB, dC, dD, dE, dF, dG int32
	var aS, dH, dI, ak, dJ, aT, dK, dL, aU, dM, dN, dO, dP, dQ, dR, dS int32
	var aV, dT, dU, dV, aW, dW, t, dX, al, dY, dZ, aX, T, L, am, d0 int32
	var aY, d1, d2, d3, d4, d5, aZ, d6, d7, U, a0, d8, d9, ea, eb, ec int32
	var ed, ee, a1, ef, eg, an, eh, a2, ei, ej, a3, ek, el, em, en, eo int32
	var ep, eq, a4, er, es, et, a5, eu, x, ev, a6, a7, N, ao, ew, a8 int32
	var ex, ey, ez, eA, eB, a9, eC, eD, V, ba, eE, eF, eG, eH, eI, eJ int32
	var eK, bb, eL, eM, ap, eN, bc, eO, eP, bd, eQ, eR, eS, eT, eU, eV int32
	var eW, be, eX, eY, eZ, bf, e0, C, e1, e2, e3, D, e4, e5, e6, e7 int32
	var e8, e9, fa, W, fb, fc, aq, fd, fe, ff, bg, fg, fh, bh, X, bi int32
	var fi, bj, Y, bk, fj, g, h, i, j, k, l, n, o, p, q, fk int32
	var fl, fm, fn, fo, fp, w, fq, fr, fs int32
	F = 0
	bl = m.G1
	if bl == 2 {
		goto k
	}
	G = l0
	E = l1
	H = l2
	v = l3
	y = l4
	z = F
	A = F
	B = F
	Z = F
	I = F
l:
	bA = m.G1
	if bA == 2 {
		goto m
	}
	e = F
n:
	bH = m.G1
	ar = 0
	if base.B2i32(bH == ar)|base.B2i32(e == ar) != 0 {
		goto o
	}
	d = Z
p:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	c = H
r:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
	r = I
t:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 3) != 0 {
		goto u
	}
v:
	cO = m.G1
	if cO == 0 {
		goto w
	}
	ah = E
x:
	cQ = m.G1
	if cQ == 0 {
		goto y
	}
	P = ah
z:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 4) != 0 {
		goto A
	}
	s = y
B:
	dp = m.G1
	if dp == 0 {
		goto C
	}
	R = P
	f = v
D:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 5) != 0 {
		goto E
	}
	t = R
F:
	dX = m.G1
	if dX == 0 {
		goto G
	}
	T = z
	L = A
	am = B
H:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 6) != 0 {
		goto I
	}
	x = T
J:
	ev = m.G1
	if ev == 0 {
		goto K
	}
	N = L
	ao = am
L:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 7) != 0 {
		goto M
	}
	C = ao
N:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 8) != 0 {
		goto O
	}
	D = N
P:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(e == 9) != 0 {
		goto Q
	}
R:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 10) != 0 {
		goto S
	}
T:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 11) != 0 {
		goto U
	}
	W = t
V:
	fb = m.G1
	if fb == 0 {
		goto W
	}
	aq = x
X:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 12) != 0 {
		goto Y
	}
	bg = W
Z:
	fg = m.G1
	if fg == 0 {
		goto aa
	}
b:
	fh = m.G1
	if fh == 0 {
		goto ab
	}
ac:
	m.StepsLeft = b
	return
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 40
	bp = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+32))
	by = *(*int32)(unsafe.Add(a, uint32(u)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = bq
	E = bz
	H = br
	v = bs
	y = bt
	z = bu
	A = bv
	B = bw
	Z = bx
	I = by
	goto l
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = q
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(w))) = G
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = p
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 40
	m.StepsLeft = b
	return
m:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	e = bG
	goto n
o:
	as = 0
	bI = m.G1
	if bI == 2 {
		goto ad
	}
	aa = as
ae:
	bP = m.G1
	bQ = m.G1
	if bQ == 2 {
		goto af
	}
	at = as
ag:
	if base.B2i32(bP == 0)|base.B2i32(at == 0) != 0 {
		goto ah
	}
	av = aa
ai:
	bZ = m.G1
	if bZ == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ca = m.G1
	if ca == 1 {
		g = E
		h = H
		i = v
		j = y
		k = z
		l = A
		n = B
		o = Z
		p = I
		q = 0
		goto a
	}
	d = ax
	goto p
ad:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aa = bO
	goto ae
ak:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + aw
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aa
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + aw
	ax = 0
	goto c
af:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	at = bW
	goto ag
ah:
	au = 1
	m.StepsLeft = b - 1
	bX = Fn5619(m, au, 12)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == au {
		goto ak
	}
	av = bX
	goto ai
aj:
	ax = av
	goto c
q:
	ay = 0
	cc = m.G1
	if cc == 2 {
		goto al
	}
	ab = d
	ac = E
	ad = H
	ae = v
	af = ay
am:
	cm = m.G1
	if cm == 2 {
		goto an
	}
	ag = ay
ao:
	ct = m.G1
	az = 0
	if base.B2i32(ct == az)|base.B2i32(ag == az) != 0 {
		goto ap
	}
	O = af
aq:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ag == 1) != 0 {
		goto ar
	}
as:
	cy = m.G1
	if cy == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = 1
	cI = m.G1
	if cI == aE {
		g = E
		h = H
		i = v
		j = y
		k = z
		l = A
		n = B
		o = d
		p = I
		q = aE
		goto a
	}
	c = aD
	goto r
al:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	ci = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ab = ch
	ac = ci
	ad = cj
	ae = ck
	af = cl
	goto am
e:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aC
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aB
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	aD = 0
	goto d
an:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ag = cs
	goto ao
ap:
	m.StepsLeft = b - 1
	cu = Fn5780(m, 576)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aB = af
		aC = 0
		goto e
	}
	O = cu
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn11932(m, ab, O, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cx = m.G1
	if cx == aA {
		aB = O
		aC = aA
		goto e
	}
	goto as
at:
	aD = O
	goto d
s:
	m.StepsLeft = b - 1
	cK = Fn11940(m, c)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		g = E
		h = c
		i = v
		j = y
		k = z
		l = A
		n = B
		o = d
		p = I
		q = 2
		goto a
	}
	r = cK
	goto t
u:
	m.StepsLeft = b - 1
	Fn12287(m, G, c, v, y)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		g = E
		h = c
		i = v
		j = y
		k = z
		l = A
		n = B
		o = d
		p = r
		q = 3
		goto a
	}
	goto v
w:
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	ah = cP
	goto x
y:
	if ah != 0 {
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+336)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	P = cS
	goto z
A:
	aF = 0
	cU = m.G1
	if cU == 2 {
		goto au
	}
	Q = P
	aH = aF
av:
	c1 = m.G1
	if c1 != 0 {
		goto aw
	}
	ai = 0
ax:
	c2 = m.G1
	c3 = m.G1
	if c3 == 2 {
		goto ay
	}
	aI = aF
az:
	if base.B2i32(c2 == 0)|base.B2i32(aI == 0) != 0 {
		goto aA
	}
	aj = Q
aB:
	dc = m.G1
	if dc == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	do = m.G1
	if do == 1 {
		g = P
		h = c
		i = v
		j = y
		k = z
		l = A
		n = B
		o = d
		p = r
		q = 4
		goto a
	}
	s = aO
	goto B
aD:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = Q
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ai
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 8
	aO = 0
	goto f
au:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 8
	cY = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Q = cZ
	aH = c0
	goto av
aw:
	ai = aH
	goto ax
ay:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aI = c9
	goto az
aA:
	m.StepsLeft = b - 1
	da = Fn4567(m, Q)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aD
	}
	aj = da
	goto aB
aC:
	aJ = 0
	if aJ < aj {
		goto aE
	}
	aK = aJ
aF:
	aL = aK & 16777215
	dd = *(*int32)(unsafe.Add(a, _consts[77]))
	if aL < dd {
		goto aG
	}
	aM = ai
aH:
	aO = aM
	goto f
aE:
	aK = aj
	goto aF
aG:
	de = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[78])))
	aM = de
	goto aH
C:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(v+50))))
	dr = *(*int32)(unsafe.Add(a, uint32(c+216)))
	R = dr
	f = dq
	goto D
E:
	aP = 0
	dt = m.G1
	if dt == 2 {
		goto aI
	}
	S = R
	aR = aP
aJ:
	dA = m.G1
	if dA == 2 {
		goto aK
	}
	aS = aP
aL:
	dH = m.G1
	if dH == 0 {
		goto aM
	}
	ak = aR
aN:
	dJ = m.G1
	aT = 0
	if base.B2i32(dJ == aT)|base.B2i32(aS == aT) != 0 {
		goto aO
	}
	aU = S
aP:
	dM = m.G1
	if dM == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dW = m.G1
	if dW == 1 {
		g = R
		h = c
		i = f
		j = s
		k = z
		l = A
		n = B
		o = d
		p = r
		q = 5
		goto a
	}
	t = aW
	goto F
aI:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 8
	dx = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dz = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	S = dy
	aR = dz
	goto aJ
aR:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = S
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ak
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	aW = 0
	goto g
aK:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aS = dG
	goto aL
aM:
	dI = *(*int32)(unsafe.Add(a, _consts[51]))
	ak = dI
	goto aN
aO:
	m.StepsLeft = b - 1
	dK = Fn3969(m, ak, S)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto aR
	}
	aU = dK
	goto aP
aQ:
	aW = aU
	goto g
G:
	al = *(*int32)(unsafe.Add(a, uint32(c+240)))
	dY = base.B2i32(al == 0)
	if al == 0 {
		goto aS
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+216)))
	aX = dZ
aT:
	T = aX
	L = al
	am = dY
	goto H
aS:
	aX = 0
	goto aT
I:
	aY = 0
	d1 = m.G1
	if d1 == 2 {
		goto aU
	}
	U = T
	a0 = aY
aV:
	d8 = m.G1
	if d8 == 2 {
		goto aW
	}
	a1 = aY
aX:
	ef = m.G1
	if ef == 0 {
		goto aY
	}
	an = a0
aZ:
	eh = m.G1
	a2 = 0
	if base.B2i32(eh == a2)|base.B2i32(a1 == a2) != 0 {
		goto a0
	}
	a3 = U
a1:
	ek = m.G1
	if ek == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eu = m.G1
	if eu == 1 {
		g = t
		h = c
		i = f
		j = s
		k = T
		l = L
		n = am
		o = d
		p = r
		q = 6
		goto a
	}
	x = a5
	goto J
aU:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	U = d6
	a0 = d7
	goto aV
a3:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = U
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = an
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 8
	a5 = 0
	goto h
aW:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	a1 = ee
	goto aX
aY:
	eg = *(*int32)(unsafe.Add(a, _consts[51]))
	an = eg
	goto aZ
a0:
	m.StepsLeft = b - 1
	ei = Fn3969(m, an, U)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto a3
	}
	a3 = ei
	goto a1
a2:
	a5 = a3
	goto h
K:
	a6 = L + 1
	if L != 0 {
		goto a4
	}
	a7 = 0
a5:
	N = a7
	ao = a6
	goto L
a4:
	a7 = a6
	goto a5
M:
	a8 = 0
	ex = m.G1
	if ex == 2 {
		goto a6
	}
	V = N
	ba = a8
a7:
	eE = m.G1
	if eE == 2 {
		goto a8
	}
	bb = a8
a9:
	eL = m.G1
	if eL == 0 {
		goto ba
	}
	ap = ba
bb:
	eN = m.G1
	bc = 0
	if base.B2i32(eN == bc)|base.B2i32(bb == bc) != 0 {
		goto bc
	}
	bd = V
bd:
	eQ = m.G1
	if eQ == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e0 = m.G1
	if e0 == 1 {
		g = t
		h = c
		i = f
		j = s
		k = x
		l = N
		n = ao
		o = d
		p = r
		q = 7
		goto a
	}
	C = bf
	goto N
a6:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 8
	eB = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(a9)))
	eD = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	V = eC
	ba = eD
	goto a7
bf:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(be))) = V
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ap
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 8
	bf = 0
	goto i
a8:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bb = eK
	goto a9
ba:
	eM = *(*int32)(unsafe.Add(a, _consts[51]))
	ap = eM
	goto bb
bc:
	m.StepsLeft = b - 1
	eO = Fn3969(m, ap, V)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto bf
	}
	bd = eO
	goto bd
be:
	bf = bd
	goto i
O:
	m.StepsLeft = b - 1
	e2 = Fn12253(m, c, s, t, x, C, f)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		g = t
		h = c
		i = f
		j = s
		k = x
		l = N
		n = C
		o = d
		p = r
		q = 8
		goto a
	}
	D = e2
	goto P
Q:
	m.StepsLeft = b - 1
	Fn12291(m, c, t, D, f)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		g = t
		h = c
		i = f
		j = s
		k = x
		l = D
		n = C
		o = d
		p = r
		q = 9
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn12292(m, c, t, x, C, f)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		g = t
		h = c
		i = f
		j = s
		k = x
		l = D
		n = C
		o = d
		p = r
		q = 10
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	e9 = Fn12254(m, c, r, s, D, f)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		g = t
		h = c
		i = f
		j = s
		k = x
		l = D
		n = C
		o = d
		p = r
		q = 11
		goto a
	}
	W = e9
	goto V
W:
	fc = *(*int32)(unsafe.Add(a, _consts[97]))
	aq = fc
	goto X
Y:
	m.StepsLeft = b - 1
	fe = Fn12293(m, aq, c, W, s, D, f)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		g = W
		h = c
		i = f
		j = s
		k = aq
		l = D
		n = C
		o = d
		p = r
		q = 12
		goto a
	}
	bg = fe
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(bg) << 32
	goto b
ab:
	m.StepsLeft = b - 1
	Fn11599(m, c+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11572(m, c+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11572(m, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5805(m, c, 576)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh != 0 {
		goto bg
	}
bh:
	bj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bj != 0 {
		goto bi
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn5805(m, d, 12)
	a = m.M
	b = m.StepsLeft
	goto ac
bg:
	X = bh
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	fi = *(*int32)(unsafe.Add(a, uint32(X+4)))
	m.StepsLeft = b - 1
	Fn5805(m, X, fi+12)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		X = bi
		goto bj
	}
	goto bh
bi:
	Y = bj
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Y)))
	fj = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	m.StepsLeft = b - 1
	Fn5805(m, Y, fj+12)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		Y = bk
		goto bk
	}
	goto j
	goto j
}
