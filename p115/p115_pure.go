package p115

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p105"
	"unsafe"
)

func Fn153(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7564(m, c)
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
	if I == 17198544 {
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
	Fn4019(m, H, 17198544)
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
	if U == 18074496 {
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
	bj = Fn7939(m, 16907277, 7)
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
	bE = Fn8637(m, K, X, Y, Z, 10, aA)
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
	if aa == 18074496 {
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
	Fn7564(m, c)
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
	Fn4467(m, c, h)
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
	Fn4103(m, c)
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
	Fn4020(m, c, 16868816)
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
	Fn3993(m, al, 16907621, 0)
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
func Fn197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, cl, cm, cn, co, cp, D, cq, cr, cs, ct, cu, y, d, R, h int32
	var bf, cv, cw, cx, cy, cz, cA, cB, i, cC, cD, bg, l, cE, ar, cF int32
	var as, E, S, cG, bh, at, cH, cI, cJ, cK, cL, T, cM, cN, cO, cP int32
	var U, au, av, aw, cQ, cR, cS, cT, cU, cV, cW, cX, bi, bj, cY, cZ int32
	var bk, c0, c1, c2, c3, c4, c5, c6, V, c7, c8, c9, bl, da, c, db int32
	var F, dc, ax, G, dd, bm, de, W, df, dg, dh, di, dj, X, dk, dl int32
	var dm, dn, j, bn, bo, ay, do, dp, dq, dr, ds, dt, du, az, dv, dw int32
	var bp, bq, Y, aA, dx, br, aB, dy, bs, dz, dA, aC, dB, bt, dC, dD int32
	var dE, dF, bu, Z, aD, aE, dG, dH, bv, dI, aF, dJ, dK, bw, bx, by int32
	var bz, dL, dM, dN, dO, dP, dQ, aa, dR, dS, dT, bA, bB, dU, bC, t int32
	var dV, aG, dW, H, dX, aH, bD, bE, aI, aJ, dY, bF, dZ, d0, d1, d2 int32
	var d3, aK, d4, d5, d6, aL, ab, ac, d7, d8, d9, ea, eb, ec, ed, aM int32
	var ee, ef, bG, eg, bH, eh, ei, aN, ej, bI, ek, el, bJ, bK, em, en int32
	var eo, ep, eq, er, aO, es, et, eu, ev, ew, z, u, ex, ey, ez, eA int32
	var bL, bM, eB, ad, eC, eD, eE, eF, eG, eH, aP, eI, eJ, eK, aQ, ae int32
	var af, eL, eM, eN, eO, eP, eQ, eR, aR, eS, eT, bN, eU, bO, eV, eW int32
	var aS, eX, bP, eY, eZ, bQ, bR, e0, e1, e2, e3, e4, e5, aT, e6, e7 int32
	var e8, e9, fa, f, A, g, fb, bS, fc, fd, fe, ff, fg, I, fh, fi int32
	var fj, fk, fl, aU, aV, aW, ag, bT, fm, fn, fo, fp, fq, fr, fs, bU int32
	var ft, fu, ah, fv, ai, fw, bV, fx, fy, bW, fz, fA, fB, fC, fD, fE int32
	var fF, J, fG, fH, fI, bX, fJ, e, fK, aX, K, fL, bY, fM, aj, fN int32
	var fO, fP, fQ, fR, ak, fS, fT, fU, fV, k, bZ, b0, aY, fW, fX, fY int32
	var fZ, f0, f1, f2, aZ, f3, f4, b1, b2, al, a0, f5, b3, a1, f6, b4 int32
	var f7, f8, a2, f9, b5, ga, gb, gc, gd, b6, am, a3, a4, ge, gf, b7 int32
	var gg, a5, gh, gi, b8, b9, ca, cb, gj, gk, gl, gm, gn, gp, an, gq int32
	var gr, gs, cc, gt, cd, B, gu, gv, L, gw, gx, ce, v, w, n, x int32
	var gy, N, O, C, P, gz, gA, gB, a6, a7, ao, a8, gC, cf, gD, gE int32
	var gF, gG, gH, a9, gI, gJ, gK, ba, ap, aq, gL, gM, gN, gO, gP, gQ int32
	var gR, bb, gS, gT, cg, gU, ch, gV, gW, bc, gX, ci, gY, gZ, cj, ck int32
	var g0, g1, g2, g3, g4, g5, bd, g6, g7, g8, g9, ha, o, p, q, r int32
	var s, hb, hc, hd, he, hf, hg, Q, hh, hi, hj int32
	be = 0
	cl = m.G1
	if cl == 2 {
		goto r
	}
	y = l0
	d = l1
	R = l2
	h = l3
	bf = be
s:
	cv = m.G1
	if cv == 2 {
		goto t
	}
	i = be
u:
	cC = m.G1
	if cC == 0 {
		goto v
	}
	l = bf
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	E = y
	S = R
y:
	cG = m.G1
	bh = 0
	if base.B2i32(cG == bh)|base.B2i32(i == bh) != 0 {
		goto z
	}
	c = S
A:
	db = m.G1
	if db == 0 {
		goto B
	}
	F = E
C:
	dc = m.G1
	if dc == 0 {
		goto D
	}
	G = F
E:
	dd = m.G1
	if G != 0 {
		goto F
	}
	bm = 1
G:
	if bm != 0 {
		goto H
	}
	t = G
I:
	dV = m.G1
	if dV == 0 {
		goto J
	}
	aI = t
	aJ = h
K:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(i == 2) != 0 {
		goto L
	}
M:
	ew = m.G1
	if ew == 0 {
		goto N
	}
	z = aI
	u = aJ
d:
	ex = m.G1
	if ex == 0 {
		goto O
	}
P:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(i == 3) != 0 {
		goto Q
	}
R:
	fa = m.G1
	if fa == 0 {
		goto S
	}
	f = z
	A = c
	g = u
c:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	e = A
U:
	fK = m.G1
	if fK == 0 {
		goto V
	}
	K = d
W:
	fL = m.G1
	if K != 0 {
		goto X
	}
	bY = 1
Y:
	if bY != 0 {
		goto Z
	}
	B = K
aa:
	gu = m.G1
	if gu == 0 {
		goto ab
	}
	ce = B
ac:
	v = f
	w = ce
	n = e
	x = g
b:
	gy = m.G1
	if gy == 0 {
		goto ad
	}
	N = v
	O = w
	C = n
	P = x
e:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(i == 6) != 0 {
		goto ae
	}
af:
	gB = m.G1
	if gB == 0 {
		goto ag
	}
	a6 = N
	a7 = O
	ao = C
	a8 = P
g:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(i == 7) != 0 {
		goto ah
	}
ai:
	ha = m.G1
	if ha == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	y = cq
	d = cu
	R = cr
	h = cs
	bf = ct
	goto s
a:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = s
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = l
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 20
	m.StepsLeft = b
	return 0
t:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	i = cB
	goto u
v:
	cD = m.G0
	bg = cD - 16
	m.G0 = bg
	l = bg
	goto w
x:
	if R != 0 {
		f = y
		A = R
		g = h
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+40)))
	if cF != 1 {
		f = y
		A = ar
		g = h
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if as&-3 == 0 {
		f = y
		A = as
		g = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	E = l + 8
	S = as
	goto y
z:
	at = 2
	cH = m.G1
	if cH == at {
		goto ak
	}
	U = S
	au = at
	av = E
	aw = at
al:
	cQ = m.G1
	cR = m.G1
	if cR == 2 {
		goto am
	}
	bi = 0
an:
	if base.B2i32(cQ == 0)|base.B2i32(bi == 0) != 0 {
		goto ao
	}
	bk = U
ap:
	c0 = m.G1
	if c0 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	da = m.G1
	if da == 1 {
		o = E
		p = d
		q = S
		r = h
		s = 0
		goto a
	}
	c = bl
	goto A
ak:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	cN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = cM
	au = cN
	av = cO
	aw = cP
	goto al
ar:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bj
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aw
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	bl = 0
	goto h
am:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	bi = cX
	goto an
ao:
	bj = 0
	m.StepsLeft = b - 1
	cY = Fn6421(m, U, au, av, aw, bj)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto ar
	}
	bk = cY
	goto ap
aq:
	bl = bk
	goto h
B:
	if d == c {
		f = E
		A = c
		g = h
		goto c
	}
	F = base.B2i32(c == 0)
	goto C
D:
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
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&31 != 5 {
		z = ax
		u = h
		goto d
	}
	G = ax & 3145728
	goto E
F:
	bm = dd
	goto G
H:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(i == 1) != 0 {
		goto as
	}
	bC = G
at:
	t = bC
	goto I
as:
	W = 0
	df = m.G1
	if df == 2 {
		goto au
	}
	j = c
	bn = W
	bo = W
	ay = W
av:
	do = m.G1
	if do == 2 {
		goto aw
	}
	az = W
ax:
	dv = m.G1
	if dv == 0 {
		goto ay
	}
	Y = bn
	aA = bo
az:
	dx = m.G1
	if Y != 0 {
		goto aA
	}
	br = 1
aB:
	aB = 0
	dy = m.G1
	if base.B2i32(dy == aB)|base.B2i32(az == aB) != 0 {
		goto aC
	}
	bs = aB
aD:
	if bs != 0 {
		goto aE
	}
	aC = aA
aF:
	dB = m.G1
	if dB == 0 {
		goto aG
	}
	Z = Y
	aD = aC
	aE = ay
aH:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(az == 1) != 0 {
		goto aI
	}
	aF = Z
aJ:
	dJ = m.G1
	if dJ == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = 1
	dU = m.G1
	if dU == bB {
		o = G
		p = d
		q = c
		r = h
		s = bB
		goto a
	}
	bC = bA
	goto at
au:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 16
	dj = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(X)))
	dl = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	j = dk
	bn = dn
	bo = dl
	ay = dm
	goto av
j:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bz
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = j
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = by
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bA = 0
	goto i
aw:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	az = du
	goto ax
ay:
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	bp = 127
	bq = int32(uint32(dw)>>22) & bp
	Y = base.B2i32(bq != bp)
	aA = bq
	goto az
aA:
	br = dx
	goto aB
aC:
	bs = br
	goto aD
aE:
	m.StepsLeft = b - 1
	dz = Fn3568(m, j)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		bw = Y
		bx = aA
		by = ay
		bz = 0
		goto j
	}
	aC = dz
	goto aF
aG:
	bt = j + 16
	m.StepsLeft = b - 1
	dC = Fn3575(m, aC)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(j+12)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if dE&32 != 0 {
		goto aL
	}
	bu = bt
aM:
	Z = bu
	aD = dC
	aE = dD
	goto aH
aL:
	dF = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dF
	goto aM
aI:
	m.StepsLeft = b - 1
	dH = Fn7540(m, Z, aE, aD)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dI = m.G1
	if dI == bv {
		bw = Z
		bx = aD
		by = aE
		bz = bv
		goto j
	}
	aF = dH
	goto aJ
aK:
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dK&-3145729 | aF
	bA = aF
	goto i
J:
	aG = base.B2i32(t == 1048576)
	if t == 1048576 {
		v = t
		w = d
		n = c
		x = aG
		goto b
	}
	if t == 2097152 {
		goto aN
	}
	bD = t
	bE = aG
aO:
	aI = bD
	aJ = bE
	goto K
aN:
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	H = int32(uint32(dW)>>22) & 127
	dX = *(*int32)(unsafe.Add(a, _consts[3]))
	if H == dX {
		v = H
		w = d
		n = c
		x = aG
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	if aH == H {
		v = H
		w = d
		n = c
		x = aH
		goto b
	}
	bD = H
	bE = aH
	goto aO
L:
	bF = 0
	dZ = m.G1
	if dZ == 2 {
		goto aP
	}
	aL = d
	ab = 16946636
	ac = bF
aQ:
	d7 = m.G1
	if d7 == 2 {
		goto aR
	}
	aM = bF
aS:
	ee = m.G1
	if ee == 0 {
		goto aT
	}
aU:
	eg = m.G1
	bH = 0
	if base.B2i32(eg == bH)|base.B2i32(aM == bH) != 0 {
		goto aV
	}
	aN = ab
aW:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aM == 1) != 0 {
		goto aX
	}
aY:
	el = m.G1
	if el == 0 {
		goto aZ
	}
a0:
	ev = m.G1
	if ev == 1 {
		o = aI
		p = d
		q = c
		r = aJ
		s = 2
		goto a
	}
	goto M
aP:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aL = d4
	ab = d5
	ac = d6
	goto aQ
k:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bK
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = ac
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 12
	goto a0
aR:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	aM = ed
	goto aS
aT:
	ef = m.G0
	bG = ef - 16
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = ac
	goto aU
aV:
	m.StepsLeft = b - 1
	eh = Fn7448(m, ab, ac)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		bJ = ab
		bK = 0
		goto k
	}
	aN = eh
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn202(m, aL, aN)
	a = m.M
	b = m.StepsLeft
	bI = 1
	ek = m.G1
	if ek == bI {
		bJ = aN
		bK = bI
		goto k
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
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
	ey = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ad = ey
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	goto P
l:
	switch c {
	case 0:
		bM = 18725124
		goto a1
	default:
	case 2:
		goto a2
	case 6:
		goto a3
	}
	if c&1 != 0 {
		goto a4
	}
	bL = 18726620
a5:
	bM = bL
a1:
	eB = *(*int32)(unsafe.Add(a, uint32(bM)))
	ad = eB
	goto f
a3:
	eA = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = eA
	goto f
a2:
	ez = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = ez
	goto f
a4:
	bL = 18725052
	goto a5
Q:
	eD = m.G1
	if eD == 2 {
		goto a6
	}
	aQ = c
	ae = 16923841
	af = l
a7:
	eL = m.G1
	if eL == 2 {
		goto a8
	}
	aR = 0
a9:
	eS = m.G1
	if eS == 0 {
		goto ba
	}
bb:
	eU = m.G1
	bO = 0
	if base.B2i32(eU == bO)|base.B2i32(aR == bO) != 0 {
		goto bc
	}
	aS = ae
bd:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(aR == 1) != 0 {
		goto be
	}
bf:
	eZ = m.G1
	if eZ == 0 {
		goto bg
	}
bh:
	e9 = m.G1
	if e9 == 1 {
		o = z
		p = d
		q = c
		r = u
		s = 3
		goto a
	}
	goto R
a6:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(aP)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = eI
	ae = eJ
	af = eK
	goto a7
m:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = bR
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = af
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	goto bh
a8:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	aR = eR
	goto a9
ba:
	eT = m.G0
	bN = eT - 16
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = af
	goto bb
bc:
	m.StepsLeft = b - 1
	eV = Fn7448(m, ae, af)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		bQ = ae
		bR = 0
		goto m
	}
	aS = eV
	goto bd
be:
	m.StepsLeft = b - 1
	Fn202(m, aQ, aS)
	a = m.M
	b = m.StepsLeft
	bP = 1
	eY = m.G1
	if eY == bP {
		bQ = aS
		bR = bP
		goto m
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bS = 0
	fc = m.G1
	if fc == 2 {
		goto bi
	}
	aU = 145
	aV = d
	aW = 146
	ag = d
	bT = bS
bj:
	fm = m.G1
	if fm == 2 {
		goto bk
	}
	bU = bS
bl:
	ft = m.G1
	if ft == 0 {
		goto bm
	}
	ai = bT
bn:
	fw = m.G1
	bV = 0
	if base.B2i32(fw == bV)|base.B2i32(bU == bV) != 0 {
		goto bo
	}
	bW = ag
bp:
	fz = m.G1
	if fz == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fJ = m.G1
	if fJ == 1 {
		o = f
		p = d
		q = A
		r = g
		s = 4
		goto a
	}
	e = bX
	goto U
bi:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 20
	fg = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	fi = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aU = fh
	aV = fi
	aW = fj
	ag = fk
	bT = fl
	goto bj
br:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aU
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ai
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 20
	bX = 0
	goto n
bk:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	bU = fs
	goto bl
bm:
	fu = m.G0
	ah = fu - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 0
	fv = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ah))) = fv
	ai = ah
	goto bn
bo:
	m.StepsLeft = b - 1
	fx = Fn4146(m, aU, aV, aW, ag, ai)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto br
	}
	bW = fx
	goto bp
bq:
	m.G0 = ai + 16
	bX = bW
	goto n
V:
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
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if aX&31 != 5 {
		N = f
		O = aX
		C = e
		P = g
		goto e
	}
	K = aX & 3145728
	goto W
X:
	bY = fL
	goto Y
Z:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(i == 5) != 0 {
		goto bs
	}
	cd = K
bt:
	B = cd
	goto aa
bs:
	aj = 0
	fN = m.G1
	if fN == 2 {
		goto bu
	}
	k = e
	bZ = aj
	b0 = aj
	aY = aj
bv:
	fW = m.G1
	if fW == 2 {
		goto bw
	}
	aZ = aj
bx:
	f3 = m.G1
	if f3 == 0 {
		goto by
	}
	al = bZ
	a0 = b0
bz:
	f5 = m.G1
	if al != 0 {
		goto bA
	}
	b3 = 1
bB:
	a1 = 0
	f6 = m.G1
	if base.B2i32(f6 == a1)|base.B2i32(aZ == a1) != 0 {
		goto bC
	}
	b4 = a1
bD:
	if b4 != 0 {
		goto bE
	}
	a2 = a0
bF:
	f9 = m.G1
	if f9 == 0 {
		goto bG
	}
	am = al
	a3 = a2
	a4 = aY
bH:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(aZ == 1) != 0 {
		goto bI
	}
	a5 = am
bJ:
	gh = m.G1
	if gh == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gt = m.G1
	if gt == 1 {
		o = f
		p = K
		q = e
		r = g
		s = 5
		goto a
	}
	cd = cc
	goto bt
bu:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 16
	fR = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(ak)))
	fT = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	k = fS
	bZ = fV
	b0 = fT
	aY = fU
	goto bv
p:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = cb
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(an))) = k
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ca
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 16
	cc = 0
	goto o
bw:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	aZ = f2
	goto bx
by:
	f4 = *(*int32)(unsafe.Add(a, uint32(k)))
	b1 = 127
	b2 = int32(uint32(f4)>>22) & b1
	al = base.B2i32(b2 != b1)
	a0 = b2
	goto bz
bA:
	b3 = f5
	goto bB
bC:
	b4 = b3
	goto bD
bE:
	m.StepsLeft = b - 1
	f7 = Fn3568(m, k)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		b8 = al
		b9 = a0
		ca = aY
		cb = 0
		goto p
	}
	a2 = f7
	goto bF
bG:
	b5 = k + 16
	m.StepsLeft = b - 1
	ga = Fn3575(m, a2)
	a = m.M
	b = m.StepsLeft
	gb = *(*int32)(unsafe.Add(a, uint32(k+12)))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if gc&32 != 0 {
		goto bL
	}
	b6 = b5
bM:
	am = b6
	a3 = ga
	a4 = gb
	goto bH
bL:
	gd = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = gd
	goto bM
bI:
	m.StepsLeft = b - 1
	gf = Fn7540(m, am, a4, a3)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	gg = m.G1
	if gg == b7 {
		b8 = am
		b9 = a3
		ca = a4
		cb = b7
		goto p
	}
	a5 = gf
	goto bJ
bK:
	gi = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = gi&-3145729 | a5
	cc = a5
	goto o
ab:
	if B == 1048576 {
		v = f
		w = B
		n = e
		x = g
		goto b
	}
	if B != 2097152 {
		a6 = f
		a7 = B
		ao = e
		a8 = g
		goto g
	}
	gv = *(*int32)(unsafe.Add(a, uint32(e)))
	L = int32(uint32(gv)>>22) & 127
	gw = *(*int32)(unsafe.Add(a, _consts[3]))
	if L == gw {
		v = f
		w = L
		n = e
		x = g
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, _consts[4]))
	if L != gx {
		a6 = f
		a7 = L
		ao = e
		a8 = g
		goto g
	}
	ce = L
	goto ac
ad:
	m.G0 = l + 16
	m.StepsLeft = b
	return n
ae:
	m.StepsLeft = b - 1
	Fn3996(m, C, 5)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		o = N
		p = O
		q = C
		r = P
		s = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cf = 0
	gD = m.G1
	if gD == 2 {
		goto bN
	}
	ba = ao
	ap = 16946636
	aq = cf
bO:
	gL = m.G1
	if gL == 2 {
		goto bP
	}
	bb = cf
bQ:
	gS = m.G1
	if gS == 0 {
		goto bR
	}
bS:
	gU = m.G1
	ch = 0
	if base.B2i32(gU == ch)|base.B2i32(bb == ch) != 0 {
		goto bT
	}
	bc = ap
bU:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(bb == 1) != 0 {
		goto bV
	}
bW:
	gZ = m.G1
	if gZ == 0 {
		goto bX
	}
bY:
	g9 = m.G1
	if g9 == 1 {
		o = a6
		p = a7
		q = ao
		r = a8
		s = 7
		goto a
	}
	goto ai
bN:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 12
	gH = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(a9)))
	gJ = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ba = gI
	ap = gJ
	aq = gK
	goto bO
q:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = ck
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ba
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = aq
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 12
	goto bY
bP:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bb = gR
	goto bQ
bR:
	gT = m.G0
	cg = gT - 16
	m.G0 = cg
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = aq
	goto bS
bT:
	m.StepsLeft = b - 1
	gV = Fn7448(m, ap, aq)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		cj = ap
		ck = 0
		goto q
	}
	bc = gV
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn202(m, ba, bc)
	a = m.M
	b = m.StepsLeft
	ci = 1
	gY = m.G1
	if gY == ci {
		cj = bc
		ck = ci
		goto q
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn310(m *base.Module, l0 int32) int32 {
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
	aC = base.B2i32(D == 17201076)
	if D == 17201076 {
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
	Fn4019(m, P, 17201076)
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
	bL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(T)+8))
	du = *(*float64)(unsafe.Add(a, uint32(T)+12))
	d = bK
	aH = bL
	aI = bM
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
	dv = Fn366(m, d)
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
	Fn367(m, ao, a9, i+12, i+8, i+aW)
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
	cm = Fn362(m, g)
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
	Fn363(m, F, W, G)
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
	H = 16904832
	goto L
M:
	m.StepsLeft = b - 1
	cu = Fn364(m, g)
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
	as = 16904846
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 4155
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
	cX = Fn7443(m, au, as, Z)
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
	df = Fn377(m, N, c)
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
	Fn4020(m, O, 16871513)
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
func Fn602(m *base.Module, l0 int32, l1 int32) int32 {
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
	a7 = Fn592(m, g, C, E, E, E)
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
	i = 16958676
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
	r = 16958746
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
	bm = Fn592(m, g, R, S, S, S)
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
func Fn725(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, s, as, at, au, av, aw, c, Q, t, R int32
	var u, ax, ay, az, aA, aB, aC, aD, f, aE, aF, S, j, g, aG, aH int32
	var T, U, z, G, e, aI, A, H, I, aJ, V, aK, aL, W, aM, X int32
	var aN, Y, B, h, aO, aP, aQ, aR, aS, aT, aU, aV, d, aW, aX, aY int32
	var aZ, a0, a1, a2, Z, a3, aa, a4, ab, ac, a5, a6, a7, a8, a9, ba int32
	var bb, ad, bc, bd, be, bf, bg, bh, bi, ae, bj, bk, k, J, bl, af int32
	var bm, bn, bo, bp, bq, br, bs, bt, ag, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, ah, bH, bI, bJ, bK, bL, ai, aj, bM, C int32
	var bN, D, bO, bP, bQ, E, bR, v, w, x, bS, bT, bU, K, L, N int32
	var bV, bW, F, bX, bY, bZ, ak, al, O, am, b0, b1, b2, P, b3, b4 int32
	var b5, l, n, o, p, q, b6, b7, b8, b9, ca, cb, y, cc, cd, ce int32
	var r int64
	_ = bm
	i = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	c = l0
	Q = i
	t = i
	R = i
	u = i
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	f = i
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	j = Q
	g = R
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	z = j
	G = t
	e = u
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	I = G
m:
	aJ = m.G1
	V = 0
	if base.B2i32(aJ == V)|base.B2i32(f == V) != 0 {
		goto n
	}
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	W = I
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	B = z
	h = W
s:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	C = B
u:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	D = C
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	E = D
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	v = E
	w = h
	x = e
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	K = v
	L = w
	N = x
D:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	F = c
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	ak = F
	al = K
	O = L
	am = N
J:
	b0 = m.G1
	if b0 == 0 {
		goto K
	}
	P = ak
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	b5 = m.G1
	if b5 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	Q = aw
	t = at
	R = au
	u = av
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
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
	f = aD
	goto g
h:
	aF = m.G0
	S = aF + -64
	m.G0 = S
	j = base.B2i32(c == 0)
	g = S
	goto i
j:
	if j != 0 {
		v = j
		w = t
		x = u
		goto b
	}
	if c&3 != 0 {
		v = j
		w = t
		x = u
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&31 != 12 {
		v = j
		w = t
		x = u
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T & -2
	z = U
	G = U
	e = T
	goto k
l:
	A = G
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17218296 {
		W = A
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if H != 0 {
		A = H
		goto P
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, z, 17218296)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		l = c
		n = z
		o = I
		p = e
		q = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = c + 20
	if e&1 == 0 {
		goto Q
	}
	Y = X
R:
	B = g + 8
	h = Y
	goto s
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aN
	goto R
t:
	aP = m.G1
	if aP == 2 {
		goto S
	}
	d = B
T:
	aW = m.G1
	if aW == 2 {
		goto U
	}
	Z = i
V:
	a3 = m.G1
	if d != 0 {
		goto W
	}
	aa = 1
X:
	if aa != 0 {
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
c:
	aj = 1
	bM = m.G1
	if bM == aj {
		l = c
		n = B
		o = h
		p = e
		q = aj
		goto a
	}
	C = ai
	goto u
S:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	d = aV
	goto T
ab:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ah
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = d
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ah
	ai = 0
	goto c
U:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	Z = a2
	goto V
W:
	aa = a3
	goto X
Y:
	a4 = m.G1
	ab = 0
	if base.B2i32(a4 == ab)|base.B2i32(Z == ab) != 0 {
		goto ac
	}
ad:
	bA = m.G1
	if bA == 0 {
		goto ae
	}
	goto Z
ac:
	ac = 0
	a5 = m.G1
	if a5 == 2 {
		goto af
	}
	ad = ac
ag:
	bc = m.G1
	if bc == 2 {
		goto ah
	}
	ae = ac
ai:
	bj = m.G1
	if bj == 0 {
		goto aj
	}
	J = ad
ak:
	bl = m.G1
	af = 0
	if base.B2i32(bl == af)|base.B2i32(ae == af) != 0 {
		goto al
	}
am:
	bo = m.G1
	if bo == 0 {
		goto an
	}
ao:
	bz = m.G1
	if bz == 1 {
		goto ab
	}
	goto ad
af:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ad = bb
	goto ag
ap:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + ag
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = J
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ag
	goto ao
ah:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ae = bi
	goto ai
aj:
	bk = m.G0
	k = bk - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 690
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16865041
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(k))) = 16789877
	J = k
	goto ak
al:
	m.StepsLeft = b - 1
	bm = Fn9809(m, 18694048, 17011899, J)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = r
	ai = 1
	goto c
v:
	if C == 0 {
		K = C
		L = h
		N = e
		goto D
	}
	D = g + 8
	goto w
x:
	m.StepsLeft = b - 1
	bP = Fn587(m, h, D)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		l = c
		n = D
		o = h
		p = e
		q = 2
		goto a
	}
	E = bP
	goto y
z:
	if E == 0 {
		ak = c
		al = E
		O = h
		am = e
		goto J
	}
	m.G0 = g - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16826116)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		l = c
		n = v
		o = w
		p = x
		q = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bW = *(*int32)(unsafe.Add(a, _consts[7]))
	F = bW
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16789766, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		l = F
		n = K
		o = L
		p = N
		q = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	b2 = *(*int32)(unsafe.Add(a, _consts[7]))
	P = b2
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16819710, g)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		l = P
		n = al
		o = O
		p = am
		q = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn730(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, s, as, at, au, av, aw, c, Q, t, R int32
	var u, ax, ay, az, aA, aB, aC, aD, f, aE, aF, S, j, g, aG, aH int32
	var T, U, z, G, e, aI, A, H, I, aJ, V, aK, aL, W, aM, X int32
	var aN, Y, B, h, aO, aP, aQ, aR, aS, aT, aU, aV, d, aW, aX, aY int32
	var aZ, a0, a1, a2, Z, a3, aa, a4, ab, ac, a5, a6, a7, a8, a9, ba int32
	var bb, ad, bc, bd, be, bf, bg, bh, bi, ae, bj, bk, k, J, bl, af int32
	var bm, bn, bo, bp, bq, br, bs, bt, ag, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, ah, bH, bI, bJ, bK, bL, ai, aj, bM, C int32
	var bN, D, bO, bP, bQ, E, bR, v, w, x, bS, bT, bU, K, L, N int32
	var bV, bW, F, bX, bY, bZ, ak, al, O, am, b0, b1, b2, P, b3, b4 int32
	var b5, l, n, o, p, q, b6, b7, b8, b9, ca, cb, y, cc, cd, ce int32
	var r int64
	_ = bm
	i = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	c = l0
	Q = i
	t = i
	R = i
	u = i
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	f = i
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	j = Q
	g = R
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	z = j
	G = t
	e = u
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	I = G
m:
	aJ = m.G1
	V = 0
	if base.B2i32(aJ == V)|base.B2i32(f == V) != 0 {
		goto n
	}
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	W = I
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	B = z
	h = W
s:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	C = B
u:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	D = C
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	E = D
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	v = E
	w = h
	x = e
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	K = v
	L = w
	N = x
D:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	F = c
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	ak = F
	al = K
	O = L
	am = N
J:
	b0 = m.G1
	if b0 == 0 {
		goto K
	}
	P = ak
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	b5 = m.G1
	if b5 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	Q = aw
	t = at
	R = au
	u = av
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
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
	f = aD
	goto g
h:
	aF = m.G0
	S = aF + -64
	m.G0 = S
	j = base.B2i32(c == 0)
	g = S
	goto i
j:
	if j != 0 {
		v = j
		w = t
		x = u
		goto b
	}
	if c&3 != 0 {
		v = j
		w = t
		x = u
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&31 != 12 {
		v = j
		w = t
		x = u
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T & -2
	z = U
	G = U
	e = T
	goto k
l:
	A = G
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17218296 {
		W = A
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if H != 0 {
		A = H
		goto P
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, z, 17218296)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		l = c
		n = z
		o = I
		p = e
		q = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = c + 20
	if e&1 == 0 {
		goto Q
	}
	Y = X
R:
	B = g + 8
	h = Y
	goto s
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aN
	goto R
t:
	aP = m.G1
	if aP == 2 {
		goto S
	}
	d = B
T:
	aW = m.G1
	if aW == 2 {
		goto U
	}
	Z = i
V:
	a3 = m.G1
	if d != 0 {
		goto W
	}
	aa = 1
X:
	if aa != 0 {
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
c:
	aj = 1
	bM = m.G1
	if bM == aj {
		l = c
		n = B
		o = h
		p = e
		q = aj
		goto a
	}
	C = ai
	goto u
S:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	d = aV
	goto T
ab:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ah
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = d
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ah
	ai = 0
	goto c
U:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	Z = a2
	goto V
W:
	aa = a3
	goto X
Y:
	a4 = m.G1
	ab = 0
	if base.B2i32(a4 == ab)|base.B2i32(Z == ab) != 0 {
		goto ac
	}
ad:
	bA = m.G1
	if bA == 0 {
		goto ae
	}
	goto Z
ac:
	ac = 0
	a5 = m.G1
	if a5 == 2 {
		goto af
	}
	ad = ac
ag:
	bc = m.G1
	if bc == 2 {
		goto ah
	}
	ae = ac
ai:
	bj = m.G1
	if bj == 0 {
		goto aj
	}
	J = ad
ak:
	bl = m.G1
	af = 0
	if base.B2i32(bl == af)|base.B2i32(ae == af) != 0 {
		goto al
	}
am:
	bo = m.G1
	if bo == 0 {
		goto an
	}
ao:
	bz = m.G1
	if bz == 1 {
		goto ab
	}
	goto ad
af:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ad = bb
	goto ag
ap:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + ag
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = J
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ag
	goto ao
ah:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ae = bi
	goto ai
aj:
	bk = m.G0
	k = bk - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 918
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16865108
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(k))) = 16789877
	J = k
	goto ak
al:
	m.StepsLeft = b - 1
	bm = Fn9809(m, 18694048, 17011899, J)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = r
	ai = 1
	goto c
v:
	if C == 0 {
		K = C
		L = h
		N = e
		goto D
	}
	D = g + 8
	goto w
x:
	m.StepsLeft = b - 1
	bP = Fn587(m, h, D)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		l = c
		n = D
		o = h
		p = e
		q = 2
		goto a
	}
	E = bP
	goto y
z:
	if E == 0 {
		ak = c
		al = E
		O = h
		am = e
		goto J
	}
	m.G0 = g - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16826116)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		l = c
		n = v
		o = w
		p = x
		q = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bW = *(*int32)(unsafe.Add(a, _consts[7]))
	F = bW
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16789843, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		l = F
		n = K
		o = L
		p = N
		q = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	b2 = *(*int32)(unsafe.Add(a, _consts[7]))
	P = b2
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16819710, g)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		l = P
		n = al
		o = O
		p = am
		q = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn732(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, s, as, at, au, av, aw, c, Q, t, R int32
	var u, ax, ay, az, aA, aB, aC, aD, f, aE, aF, S, j, g, aG, aH int32
	var T, U, z, G, e, aI, A, H, I, aJ, V, aK, aL, W, aM, X int32
	var aN, Y, B, h, aO, aP, aQ, aR, aS, aT, aU, aV, d, aW, aX, aY int32
	var aZ, a0, a1, a2, Z, a3, aa, a4, ab, ac, a5, a6, a7, a8, a9, ba int32
	var bb, ad, bc, bd, be, bf, bg, bh, bi, ae, bj, bk, k, J, bl, af int32
	var bm, bn, bo, bp, bq, br, bs, bt, ag, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, ah, bH, bI, bJ, bK, bL, ai, aj, bM, C int32
	var bN, D, bO, bP, bQ, E, bR, v, w, x, bS, bT, bU, K, L, N int32
	var bV, bW, F, bX, bY, bZ, ak, al, O, am, b0, b1, b2, P, b3, b4 int32
	var b5, l, n, o, p, q, b6, b7, b8, b9, ca, cb, y, cc, cd, ce int32
	var r int64
	_ = bm
	i = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	c = l0
	Q = i
	t = i
	R = i
	u = i
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	f = i
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	j = Q
	g = R
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	z = j
	G = t
	e = u
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	I = G
m:
	aJ = m.G1
	V = 0
	if base.B2i32(aJ == V)|base.B2i32(f == V) != 0 {
		goto n
	}
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	W = I
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	B = z
	h = W
s:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	C = B
u:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	D = C
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	E = D
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	v = E
	w = h
	x = e
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	K = v
	L = w
	N = x
D:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	F = c
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	ak = F
	al = K
	O = L
	am = N
J:
	b0 = m.G1
	if b0 == 0 {
		goto K
	}
	P = ak
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	b5 = m.G1
	if b5 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	Q = aw
	t = at
	R = au
	u = av
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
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
	f = aD
	goto g
h:
	aF = m.G0
	S = aF + -64
	m.G0 = S
	j = base.B2i32(c == 0)
	g = S
	goto i
j:
	if j != 0 {
		v = j
		w = t
		x = u
		goto b
	}
	if c&3 != 0 {
		v = j
		w = t
		x = u
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&31 != 12 {
		v = j
		w = t
		x = u
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T & -2
	z = U
	G = U
	e = T
	goto k
l:
	A = G
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17218296 {
		W = A
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if H != 0 {
		A = H
		goto P
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, z, 17218296)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		l = c
		n = z
		o = I
		p = e
		q = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = c + 20
	if e&1 == 0 {
		goto Q
	}
	Y = X
R:
	B = g + 8
	h = Y
	goto s
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aN
	goto R
t:
	aP = m.G1
	if aP == 2 {
		goto S
	}
	d = B
T:
	aW = m.G1
	if aW == 2 {
		goto U
	}
	Z = i
V:
	a3 = m.G1
	if d != 0 {
		goto W
	}
	aa = 1
X:
	if aa != 0 {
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
c:
	aj = 1
	bM = m.G1
	if bM == aj {
		l = c
		n = B
		o = h
		p = e
		q = aj
		goto a
	}
	C = ai
	goto u
S:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	d = aV
	goto T
ab:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ah
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = d
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ah
	ai = 0
	goto c
U:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	Z = a2
	goto V
W:
	aa = a3
	goto X
Y:
	a4 = m.G1
	ab = 0
	if base.B2i32(a4 == ab)|base.B2i32(Z == ab) != 0 {
		goto ac
	}
ad:
	bA = m.G1
	if bA == 0 {
		goto ae
	}
	goto Z
ac:
	ac = 0
	a5 = m.G1
	if a5 == 2 {
		goto af
	}
	ad = ac
ag:
	bc = m.G1
	if bc == 2 {
		goto ah
	}
	ae = ac
ai:
	bj = m.G1
	if bj == 0 {
		goto aj
	}
	J = ad
ak:
	bl = m.G1
	af = 0
	if base.B2i32(bl == af)|base.B2i32(ae == af) != 0 {
		goto al
	}
am:
	bo = m.G1
	if bo == 0 {
		goto an
	}
ao:
	bz = m.G1
	if bz == 1 {
		goto ab
	}
	goto ad
af:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ad = bb
	goto ag
ap:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + ag
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = J
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ag
	goto ao
ah:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ae = bi
	goto ai
aj:
	bk = m.G0
	k = bk - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 973
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16865074
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(k))) = 16789877
	J = k
	goto ak
al:
	m.StepsLeft = b - 1
	bm = Fn9809(m, 18694048, 17011899, J)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = r
	ai = 1
	goto c
v:
	if C == 0 {
		K = C
		L = h
		N = e
		goto D
	}
	D = g + 8
	goto w
x:
	m.StepsLeft = b - 1
	bP = Fn587(m, h, D)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		l = c
		n = D
		o = h
		p = e
		q = 2
		goto a
	}
	E = bP
	goto y
z:
	if E == 0 {
		ak = c
		al = E
		O = h
		am = e
		goto J
	}
	m.G0 = g - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16826116)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		l = c
		n = v
		o = w
		p = x
		q = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bW = *(*int32)(unsafe.Add(a, _consts[7]))
	F = bW
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16789804, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		l = F
		n = K
		o = L
		p = N
		q = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	b2 = *(*int32)(unsafe.Add(a, _consts[7]))
	P = b2
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16819710, g)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		l = P
		n = al
		o = O
		p = am
		q = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aU = Fn5868(m, t, T, 36)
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
	v = 16902526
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
	bn = *(*int32)(unsafe.Add(a, _consts[8]))
	I = bn
	goto Y
Z:
	m.StepsLeft = d - 1
	bp = Fn7552(m, I, v, H, 2)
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
	bD = *(*int32)(unsafe.Add(a, _consts[9]))
	w = bD
	goto B
C:
	ak = 1
	m.StepsLeft = d - 1
	bF = Fn8625(m, q, w, ak, n)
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
	bN = Fn5868(m, x, ao, 36)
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
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ag, ah, ai, aj, ak, t, al, am, an, ao, h, u, j, v, ap int32
	var aq, ar, as, at, au, av, k, aw, ax, w, ay, P, x, az, aA, aB int32
	var aC, aD, y, aE, aF, aG, aH, z, G, H, Q, aI, aJ, aK, aL, aM int32
	var aN, aO, R, aP, aQ, aR, I, J, aS, S, aT, aU, T, aV, aW, aX int32
	var aY, aZ, a0, a1, A, a2, a3, a4, U, a5, r, a6, a7, B, a8, a9 int32
	var V, ba, d, bb, W, bc, bd, X, K, be, bf, bg, L, bh, s, e int32
	var f, Y, bi, bj, C, bk, bl, bm, bn, bo, bp, bq, N, br, i, bs int32
	var bt, D, bu, bv, bw, c, bx, Z, aa, by, bz, bA, E, bB, bC, bD int32
	var g, bE, ab, ac, bF, bG, l, n, o, p, q, bH, bI, bJ, bK, bL int32
	var bM, F, bN, bO, bP int32
	var ad, bQ, bR, bS, bT, ae, bU, bV, af, bW, bX int64
	O = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	h = l0
	u = l1
	j = l2
	v = O
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	k = O
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	w = u
h:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(k == P) != 0 {
		goto i
	}
	r = v
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	B = w
l:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	d = B
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	K = j
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 2) != 0 {
		goto q
	}
	L = h
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	s = L
	e = d
	f = K
	Y = r
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	C = Y
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
x:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 3) != 0 {
		goto y
	}
	N = s
z:
	br = m.G1
	if br == 0 {
		goto A
	}
	i = N
B:
	bs = m.G1
	if bs == 0 {
		goto C
	}
	D = C
D:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
	c = D
F:
	bx = m.G1
	if bx == 0 {
		goto G
	}
	E = e
H:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 5) != 0 {
		goto I
	}
	g = E
J:
	bE = m.G1
	if bE == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	am = *(*int32)(unsafe.Add(a, uint32(t)+8))
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = al
	u = ao
	j = am
	v = an
	goto d
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = q
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = p
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 16
	m.StepsLeft = b
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	k = av
	goto f
g:
	if u != 0 {
		s = h
		e = u
		f = j
		Y = v
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+156))
	w = ax
	goto h
i:
	x = 0
	az = m.G1
	if az == 2 {
		goto L
	}
	z = x
	G = x
	H = w
	Q = x
M:
	aI = m.G1
	if aI == 2 {
		goto N
	}
	R = x
O:
	aP = m.G1
	if aP == 0 {
		goto P
	}
	I = H
	J = Q
Q:
	aS = m.G1
	S = 0
	if base.B2i32(aS == S)|base.B2i32(R == S) != 0 {
		goto R
	}
	T = z
S:
	aV = m.G1
	if aV == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a5 = m.G1
	if a5 == 1 {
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
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = aE
	G = aF
	H = aG
	Q = aH
	goto M
U:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = J
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	U = 0
	goto b
N:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	R = aO
	goto O
P:
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	aR = Fn3564(m, H)
	a = m.M
	b = m.StepsLeft
	I = aR
	J = aQ
	goto Q
R:
	m.StepsLeft = b - 1
	aT = Fn7552(m, J, z, G, I)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto U
	}
	T = aT
	goto S
T:
	U = T
	goto b
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+204))
	B = a7
	goto l
m:
	m.StepsLeft = b - 1
	a9 = Fn5868(m, B, 101, 28)
	a = m.M
	b = m.StepsLeft
	V = 1
	ba = m.G1
	if ba == V {
		l = h
		n = B
		o = j
		p = r
		q = V
		goto a
	}
	d = a9
	goto n
o:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = ad
	*(*int64)(unsafe.Add(a, uint32(d+12))) = ad
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 25856
	bQ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bR
	W = *(*int32)(unsafe.Add(a, uint32(h)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = W + 1
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	X = bc&32767 | bd<<15
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	K = X
	goto p
q:
	m.StepsLeft = b - 1
	bf = Fn6202(m, h, r)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		l = h
		n = d
		o = K
		p = r
		q = 2
		goto a
	}
	L = bf
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	m.StepsLeft = b
	return d
u:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	C = int32(uint32(bj)>>8)&127 - 63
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
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bl&-32513 | 26112
	bS = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bT
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bm&32767 | bn<<15
	m.StepsLeft = b
	return e
y:
	m.StepsLeft = b - 1
	bp = Fn898(m, s, e, f)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		l = s
		n = e
		o = f
		p = C
		q = 3
		goto a
	}
	N = bp
	goto z
A:
	m.StepsLeft = b
	return N
C:
	bt = *(*int32)(unsafe.Add(a, uint32(i)+204))
	D = bt
	goto D
E:
	m.StepsLeft = b - 1
	bv = Fn5868(m, D, 43, 36)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		l = i
		n = e
		o = f
		p = D
		q = 4
		goto a
	}
	c = bv
	goto F
G:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = ae
	*(*int64)(unsafe.Add(a, uint32(c+12))) = ae
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	bU = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bV
	Z = *(*int32)(unsafe.Add(a, uint32(i)+208))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = Z + aa
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bz&32767 | by<<15
	bA = *(*int32)(unsafe.Add(a, uint32(i)+204))
	E = bA
	goto H
I:
	m.StepsLeft = b - 1
	bC = Fn5868(m, E, 102, 36)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		l = i
		n = E
		o = f
		p = c
		q = 5
		goto a
	}
	g = bC
	goto J
K:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = af
	*(*int64)(unsafe.Add(a, uint32(g+12))) = af
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 26112
	bW = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = bX
	ab = *(*int32)(unsafe.Add(a, uint32(i)+208))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = ab + ac
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ab
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bF&32767 | bG<<15
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ac
	m.StepsLeft = b
	return g
}
func Fn1412(m *base.Module, l0 int32) {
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
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	c = eN
	b3 = eO
	b4 = eP
	b5 = eQ
	b6 = eS
	b7 = eR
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
	fc = Fn1353(m, c)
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
	gv = *(*int32)(unsafe.Add(a, uint32((gu^aN)&255<<2)+uint32(_consts[10])))
	bt = gv ^ int32(uint32(aN)>>8)
	if z == 1 {
		A = bt
		goto a
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	di = 2
	gx = *(*int32)(unsafe.Add(a, uint32((gw^bt)&255<<(uint(di)%32))+uint32(_consts[10])))
	bu = gx ^ int32(uint32(bt)>>8)
	if z == di {
		A = bu
		goto a
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	gz = *(*int32)(unsafe.Add(a, uint32((gy^bu)&255<<2)+uint32(_consts[10])))
	bv = gz ^ int32(uint32(bu)>>8)
	if z == 3 {
		A = bv
		goto a
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	gB = *(*int32)(unsafe.Add(a, uint32((gA^bv)&255<<2)+uint32(_consts[10])))
	bw = gB ^ int32(uint32(bv)>>8)
	if z == 4 {
		A = bw
		goto a
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	gD = *(*int32)(unsafe.Add(a, uint32((gC^bw)&255<<2)+uint32(_consts[10])))
	bx = gD ^ int32(uint32(bw)>>8)
	if z == 5 {
		A = bx
		goto a
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	gF = *(*int32)(unsafe.Add(a, uint32((gE^bx)&255<<2)+uint32(_consts[10])))
	by = gF ^ int32(uint32(bx)>>8)
	if z == 6 {
		A = by
		goto a
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	gH = *(*int32)(unsafe.Add(a, uint32((gG^by)&255<<2)+uint32(_consts[10])))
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
	fi = *(*int32)(unsafe.Add(a, uint32((fh^aG)&255<<2)+uint32(_consts[10])))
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
	fk = *(*int32)(unsafe.Add(a, uint32((fj^bk)&255<<(uint(bl)%32))+uint32(_consts[10])))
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
	fm = *(*int32)(unsafe.Add(a, uint32((fl^bm)&255<<2)+uint32(_consts[10])))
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
	fo = *(*int32)(unsafe.Add(a, uint32((fn^bn)&255<<2)+uint32(_consts[10])))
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
	fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(ag)%32))&j)+uint32(_consts[11])))
	ah = 14
	fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(ah)%32))&j)+uint32(_consts[12])))
	ai = 6
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(ai)%32))&j)+uint32(_consts[13])))
	aj = 255
	ak = 2
	ft = *(*int32)(unsafe.Add(a, uint32(aH&aj<<(uint(ak)%32))+uint32(_consts[14])))
	cB = fq ^ (fr ^ (fs ^ ft))
	fu = *(*int32)(unsafe.Add(a, uint32(I+16)))
	aI = fu ^ cz
	fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(ag)%32))&j)+uint32(_consts[11])))
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(ah)%32))&j)+uint32(_consts[12])))
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(ai)%32))&j)+uint32(_consts[13])))
	fy = *(*int32)(unsafe.Add(a, uint32(aI&aj<<(uint(ak)%32))+uint32(_consts[14])))
	cC = fv ^ (fw ^ (fx ^ fy))
	fz = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aJ = fz ^ cy
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(ag)%32))&j)+uint32(_consts[11])))
	fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(ah)%32))&j)+uint32(_consts[12])))
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(ai)%32))&j)+uint32(_consts[13])))
	fD = *(*int32)(unsafe.Add(a, uint32(aJ&aj<<(uint(ak)%32))+uint32(_consts[14])))
	cD = fA ^ (fB ^ (fC ^ fD))
	fE = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aK = fE ^ cw
	fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(ag)%32))&j)+uint32(_consts[11])))
	fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(ah)%32))&j)+uint32(_consts[12])))
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(ai)%32))&j)+uint32(_consts[13])))
	fI = *(*int32)(unsafe.Add(a, uint32(aK&aj<<(uint(ak)%32))+uint32(_consts[14])))
	cE = fF ^ (fG ^ (fH ^ fI))
	fJ = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aL = fJ ^ cx
	fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(ag)%32))&j)+uint32(_consts[11])))
	fL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(ah)%32))&j)+uint32(_consts[12])))
	fM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(ai)%32))&j)+uint32(_consts[13])))
	fN = *(*int32)(unsafe.Add(a, uint32(aL&aj<<(uint(ak)%32))+uint32(_consts[14])))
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
	fT = *(*int32)(unsafe.Add(a, uint32(cN&e<<(uint(f)%32))+uint32(_consts[10])))
	cO = int32(uint32(cN)>>(uint(d)%32)) ^ fT
	fU = *(*int32)(unsafe.Add(a, uint32(cO&e<<(uint(f)%32))+uint32(_consts[10])))
	cP = int32(uint32(cO)>>(uint(d)%32)) ^ fU
	fV = *(*int32)(unsafe.Add(a, uint32(cP&e<<(uint(f)%32))+uint32(_consts[10])))
	cQ = int32(uint32(cP)>>(uint(d)%32)) ^ fV
	fW = *(*int32)(unsafe.Add(a, uint32(cQ&e<<(uint(f)%32))+uint32(_consts[10])))
	cR = fR ^ (fW ^ cK) ^ int32(uint32(cQ)>>(uint(d)%32))
	fX = *(*int32)(unsafe.Add(a, uint32(cR&e<<(uint(f)%32))+uint32(_consts[10])))
	cS = int32(uint32(cR)>>(uint(d)%32)) ^ fX
	fY = *(*int32)(unsafe.Add(a, uint32(cS&e<<(uint(f)%32))+uint32(_consts[10])))
	cT = int32(uint32(cS)>>(uint(d)%32)) ^ fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cT&e<<(uint(f)%32))+uint32(_consts[10])))
	cU = int32(uint32(cT)>>(uint(d)%32)) ^ fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(cU&e<<(uint(f)%32))+uint32(_consts[10])))
	cV = fQ ^ (f0 ^ cJ) ^ int32(uint32(cU)>>(uint(d)%32))
	f1 = *(*int32)(unsafe.Add(a, uint32(cV&e<<(uint(f)%32))+uint32(_consts[10])))
	cW = int32(uint32(cV)>>(uint(d)%32)) ^ f1
	f2 = *(*int32)(unsafe.Add(a, uint32(cW&e<<(uint(f)%32))+uint32(_consts[10])))
	cX = int32(uint32(cW)>>(uint(d)%32)) ^ f2
	f3 = *(*int32)(unsafe.Add(a, uint32(cX&e<<(uint(f)%32))+uint32(_consts[10])))
	cY = int32(uint32(cX)>>(uint(d)%32)) ^ f3
	f4 = *(*int32)(unsafe.Add(a, uint32(cY&e<<(uint(f)%32))+uint32(_consts[10])))
	cZ = fP ^ (f4 ^ cL) ^ int32(uint32(cY)>>(uint(d)%32))
	f5 = *(*int32)(unsafe.Add(a, uint32(cZ&e<<(uint(f)%32))+uint32(_consts[10])))
	c0 = int32(uint32(cZ)>>(uint(d)%32)) ^ f5
	f6 = *(*int32)(unsafe.Add(a, uint32(c0&e<<(uint(f)%32))+uint32(_consts[10])))
	c1 = int32(uint32(c0)>>(uint(d)%32)) ^ f6
	f7 = *(*int32)(unsafe.Add(a, uint32(c1&e<<(uint(f)%32))+uint32(_consts[10])))
	c2 = int32(uint32(c1)>>(uint(d)%32)) ^ f7
	f8 = *(*int32)(unsafe.Add(a, uint32(c2&e<<(uint(f)%32))+uint32(_consts[10])))
	c3 = fO ^ (f8 ^ cM) ^ int32(uint32(c2)>>(uint(d)%32))
	f9 = *(*int32)(unsafe.Add(a, uint32(c3&e<<(uint(f)%32))+uint32(_consts[10])))
	c4 = int32(uint32(c3)>>(uint(d)%32)) ^ f9
	ga = *(*int32)(unsafe.Add(a, uint32(c4&e<<(uint(f)%32))+uint32(_consts[10])))
	c5 = int32(uint32(c4)>>(uint(d)%32)) ^ ga
	gb = *(*int32)(unsafe.Add(a, uint32(c5&e<<(uint(f)%32))+uint32(_consts[10])))
	c6 = int32(uint32(c5)>>(uint(d)%32)) ^ gb
	gc = *(*int32)(unsafe.Add(a, uint32(c6&e<<(uint(f)%32))+uint32(_consts[10])))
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
	ge = *(*int32)(unsafe.Add(a, uint32((gd^br)&x<<(uint(u)%32))+uint32(_consts[10])))
	p = 8
	c8 = ge ^ int32(uint32(br)>>(uint(p)%32))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	gg = *(*int32)(unsafe.Add(a, uint32((gf^c8)&x<<(uint(u)%32))+uint32(_consts[10])))
	c9 = int32(uint32(c8)>>(uint(p)%32)) ^ gg
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(o+u))))
	gi = *(*int32)(unsafe.Add(a, uint32((gh^c9)&x<<(uint(u)%32))+uint32(_consts[10])))
	da = int32(uint32(c9)>>(uint(p)%32)) ^ gi
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	gk = *(*int32)(unsafe.Add(a, uint32((gj^da)&x<<(uint(u)%32))+uint32(_consts[10])))
	db = int32(uint32(da)>>(uint(p)%32)) ^ gk
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(o+4))))
	gm = *(*int32)(unsafe.Add(a, uint32((gl^db)&x<<(uint(u)%32))+uint32(_consts[10])))
	dc = int32(uint32(db)>>(uint(p)%32)) ^ gm
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	gp = *(*int32)(unsafe.Add(a, uint32((gn^dc)&x<<(uint(u)%32))+uint32(_consts[10])))
	dd = int32(uint32(dc)>>(uint(p)%32)) ^ gp
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(o+6))))
	gr = *(*int32)(unsafe.Add(a, uint32((gq^dd)&x<<(uint(u)%32))+uint32(_consts[10])))
	de = int32(uint32(dd)>>(uint(p)%32)) ^ gr
	df = 7
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(o+df))))
	gt = *(*int32)(unsafe.Add(a, uint32((gs^de)&x<<(uint(u)%32))+uint32(_consts[10])))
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
	Fn1368(m, c, 2)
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
	gU = Fn1380(m, c, aq, dx)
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
	ic = *(*int32)(unsafe.Add(a, uint32((ib^a3)&255<<2)+uint32(_consts[10])))
	bR = ic ^ int32(uint32(a3)>>8)
	if E == 1 {
		F = bR
		goto b
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	eA = 2
	ie = *(*int32)(unsafe.Add(a, uint32((id^bR)&255<<(uint(eA)%32))+uint32(_consts[10])))
	bS = ie ^ int32(uint32(bR)>>8)
	if E == eA {
		F = bS
		goto b
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	ih = *(*int32)(unsafe.Add(a, uint32((ig^bS)&255<<2)+uint32(_consts[10])))
	bT = ih ^ int32(uint32(bS)>>8)
	if E == 3 {
		F = bT
		goto b
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	ij = *(*int32)(unsafe.Add(a, uint32((ii^bT)&255<<2)+uint32(_consts[10])))
	bU = ij ^ int32(uint32(bT)>>8)
	if E == 4 {
		F = bU
		goto b
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	il = *(*int32)(unsafe.Add(a, uint32((ik^bU)&255<<2)+uint32(_consts[10])))
	bV = il ^ int32(uint32(bU)>>8)
	if E == 5 {
		F = bV
		goto b
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(D)+5)))
	in = *(*int32)(unsafe.Add(a, uint32((im^bV)&255<<2)+uint32(_consts[10])))
	bW = in ^ int32(uint32(bV)>>8)
	if E == 6 {
		F = bW
		goto b
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(D)+6)))
	ip = *(*int32)(unsafe.Add(a, uint32((io^bW)&255<<2)+uint32(_consts[10])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32((gZ^aW)&255<<2)+uint32(_consts[10])))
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
	g2 = *(*int32)(unsafe.Add(a, uint32((g1^bI)&255<<(uint(bJ)%32))+uint32(_consts[10])))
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
	g4 = *(*int32)(unsafe.Add(a, uint32((g3^bK)&255<<2)+uint32(_consts[10])))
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
	g6 = *(*int32)(unsafe.Add(a, uint32((g5^bL)&255<<2)+uint32(_consts[10])))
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
	g8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(ar)%32))&k)+uint32(_consts[11])))
	as = 14
	g9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(as)%32))&k)+uint32(_consts[12])))
	at = 6
	ha = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(at)%32))&k)+uint32(_consts[13])))
	au = 255
	av = 2
	hb = *(*int32)(unsafe.Add(a, uint32(aX&au<<(uint(av)%32))+uint32(_consts[14])))
	dT = g8 ^ (g9 ^ (ha ^ hb))
	hc = *(*int32)(unsafe.Add(a, uint32(N+16)))
	aY = hc ^ dR
	hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(ar)%32))&k)+uint32(_consts[11])))
	he = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(as)%32))&k)+uint32(_consts[12])))
	hf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(at)%32))&k)+uint32(_consts[13])))
	hg = *(*int32)(unsafe.Add(a, uint32(aY&au<<(uint(av)%32))+uint32(_consts[14])))
	dU = hd ^ (he ^ (hf ^ hg))
	hh = *(*int32)(unsafe.Add(a, uint32(N+12)))
	aZ = hh ^ dQ
	hi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(ar)%32))&k)+uint32(_consts[11])))
	hj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(as)%32))&k)+uint32(_consts[12])))
	hk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(at)%32))&k)+uint32(_consts[13])))
	hl = *(*int32)(unsafe.Add(a, uint32(aZ&au<<(uint(av)%32))+uint32(_consts[14])))
	dV = hi ^ (hj ^ (hk ^ hl))
	hm = *(*int32)(unsafe.Add(a, uint32(N+8)))
	a0 = hm ^ dO
	hn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(ar)%32))&k)+uint32(_consts[11])))
	ho = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(as)%32))&k)+uint32(_consts[12])))
	hp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(at)%32))&k)+uint32(_consts[13])))
	hq = *(*int32)(unsafe.Add(a, uint32(a0&au<<(uint(av)%32))+uint32(_consts[14])))
	dW = hn ^ (ho ^ (hp ^ hq))
	hr = *(*int32)(unsafe.Add(a, uint32(N+4)))
	a1 = hr ^ dP
	hs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(ar)%32))&k)+uint32(_consts[11])))
	ht = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(as)%32))&k)+uint32(_consts[12])))
	hu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(at)%32))&k)+uint32(_consts[13])))
	hv = *(*int32)(unsafe.Add(a, uint32(a1&au<<(uint(av)%32))+uint32(_consts[14])))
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
	hB = *(*int32)(unsafe.Add(a, uint32(d5&h<<(uint(i)%32))+uint32(_consts[10])))
	d6 = int32(uint32(d5)>>(uint(g)%32)) ^ hB
	hC = *(*int32)(unsafe.Add(a, uint32(d6&h<<(uint(i)%32))+uint32(_consts[10])))
	d7 = int32(uint32(d6)>>(uint(g)%32)) ^ hC
	hD = *(*int32)(unsafe.Add(a, uint32(d7&h<<(uint(i)%32))+uint32(_consts[10])))
	d8 = int32(uint32(d7)>>(uint(g)%32)) ^ hD
	hE = *(*int32)(unsafe.Add(a, uint32(d8&h<<(uint(i)%32))+uint32(_consts[10])))
	d9 = hz ^ (hE ^ d2) ^ int32(uint32(d8)>>(uint(g)%32))
	hF = *(*int32)(unsafe.Add(a, uint32(d9&h<<(uint(i)%32))+uint32(_consts[10])))
	ea = int32(uint32(d9)>>(uint(g)%32)) ^ hF
	hG = *(*int32)(unsafe.Add(a, uint32(ea&h<<(uint(i)%32))+uint32(_consts[10])))
	eb = int32(uint32(ea)>>(uint(g)%32)) ^ hG
	hH = *(*int32)(unsafe.Add(a, uint32(eb&h<<(uint(i)%32))+uint32(_consts[10])))
	ec = int32(uint32(eb)>>(uint(g)%32)) ^ hH
	hI = *(*int32)(unsafe.Add(a, uint32(ec&h<<(uint(i)%32))+uint32(_consts[10])))
	ed = hy ^ (hI ^ d1) ^ int32(uint32(ec)>>(uint(g)%32))
	hJ = *(*int32)(unsafe.Add(a, uint32(ed&h<<(uint(i)%32))+uint32(_consts[10])))
	ee = int32(uint32(ed)>>(uint(g)%32)) ^ hJ
	hK = *(*int32)(unsafe.Add(a, uint32(ee&h<<(uint(i)%32))+uint32(_consts[10])))
	ef = int32(uint32(ee)>>(uint(g)%32)) ^ hK
	hL = *(*int32)(unsafe.Add(a, uint32(ef&h<<(uint(i)%32))+uint32(_consts[10])))
	eg = int32(uint32(ef)>>(uint(g)%32)) ^ hL
	hM = *(*int32)(unsafe.Add(a, uint32(eg&h<<(uint(i)%32))+uint32(_consts[10])))
	eh = hx ^ (hM ^ d3) ^ int32(uint32(eg)>>(uint(g)%32))
	hN = *(*int32)(unsafe.Add(a, uint32(eh&h<<(uint(i)%32))+uint32(_consts[10])))
	ei = int32(uint32(eh)>>(uint(g)%32)) ^ hN
	hO = *(*int32)(unsafe.Add(a, uint32(ei&h<<(uint(i)%32))+uint32(_consts[10])))
	ej = int32(uint32(ei)>>(uint(g)%32)) ^ hO
	hP = *(*int32)(unsafe.Add(a, uint32(ej&h<<(uint(i)%32))+uint32(_consts[10])))
	ek = int32(uint32(ej)>>(uint(g)%32)) ^ hP
	hQ = *(*int32)(unsafe.Add(a, uint32(ek&h<<(uint(i)%32))+uint32(_consts[10])))
	el = hw ^ (hQ ^ d4) ^ int32(uint32(ek)>>(uint(g)%32))
	hR = *(*int32)(unsafe.Add(a, uint32(el&h<<(uint(i)%32))+uint32(_consts[10])))
	em = int32(uint32(el)>>(uint(g)%32)) ^ hR
	hS = *(*int32)(unsafe.Add(a, uint32(em&h<<(uint(i)%32))+uint32(_consts[10])))
	en = int32(uint32(em)>>(uint(g)%32)) ^ hS
	hT = *(*int32)(unsafe.Add(a, uint32(en&h<<(uint(i)%32))+uint32(_consts[10])))
	eo = int32(uint32(en)>>(uint(g)%32)) ^ hT
	hU = *(*int32)(unsafe.Add(a, uint32(eo&h<<(uint(i)%32))+uint32(_consts[10])))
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
	hW = *(*int32)(unsafe.Add(a, uint32((hV^bP)&C<<(uint(w)%32))+uint32(_consts[10])))
	r = 8
	eq = hW ^ int32(uint32(bP)>>(uint(r)%32))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	hY = *(*int32)(unsafe.Add(a, uint32((hX^eq)&C<<(uint(w)%32))+uint32(_consts[10])))
	er = int32(uint32(eq)>>(uint(r)%32)) ^ hY
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(q+w))))
	h0 = *(*int32)(unsafe.Add(a, uint32((hZ^er)&C<<(uint(w)%32))+uint32(_consts[10])))
	es = int32(uint32(er)>>(uint(r)%32)) ^ h0
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	h2 = *(*int32)(unsafe.Add(a, uint32((h1^es)&C<<(uint(w)%32))+uint32(_consts[10])))
	et = int32(uint32(es)>>(uint(r)%32)) ^ h2
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+4))))
	h4 = *(*int32)(unsafe.Add(a, uint32((h3^et)&C<<(uint(w)%32))+uint32(_consts[10])))
	eu = int32(uint32(et)>>(uint(r)%32)) ^ h4
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	h6 = *(*int32)(unsafe.Add(a, uint32((h5^eu)&C<<(uint(w)%32))+uint32(_consts[10])))
	ev = int32(uint32(eu)>>(uint(r)%32)) ^ h6
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(q+6))))
	h8 = *(*int32)(unsafe.Add(a, uint32((h7^ev)&C<<(uint(w)%32))+uint32(_consts[10])))
	ew = int32(uint32(ev)>>(uint(r)%32)) ^ h8
	ex = 7
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(q+ex))))
	ia = *(*int32)(unsafe.Add(a, uint32((h9^ew)&C<<(uint(w)%32))+uint32(_consts[10])))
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
	Fn1368(m, c, 2)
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
func Fn1505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aG, aH, aI, aJ, aK, h, aL, aM, aN, aO, aP, aQ, aR, aS, c int32
	var d, D, e, E, ai, aj, u, aT, aU, aV, aW, aX, aY, aZ, f, a0 int32
	var a1, ak, r, s, a2, F, al, am, P, x, g, a3, G, Q, R, a4 int32
	var an, a5, a6, ao, a7, ap, S, aq, i, v, a8, a9, ba, ar, bb, as int32
	var t, bc, bd, be, T, at, au, H, bf, bg, bh, bi, bj, y, z, A int32
	var B, bk, bl, I, bm, bn, bo, J, U, V, W, X, bp, bq, br, av int32
	var Y, Z, aa, ab, bs, bt, K, bu, bv, bw, aw, L, ac, ad, ae, bx int32
	var by, N, bz, bA, bB, ax, ay, az, aA, aB, bC, bD, aC, C, O, bE int32
	var aD, af, bF, aE, aF, ag, ah, bG, bH, bI, j, k, l, n, o, p int32
	var bJ, bK, bL, bM, bN, bO, q, bP, bQ, bR int32
	w = 0
	aG = m.G1
	if aG == 2 {
		goto f
	}
	c = l0
	d = l1
	D = l2
	e = l3
	E = w
	ai = w
	aj = w
	u = w
g:
	aT = m.G1
	if aT == 2 {
		goto h
	}
	f = w
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	r = ai
	s = aj
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	P = E
	x = r
	g = u
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	R = P
o:
	a4 = m.G1
	an = 0
	if base.B2i32(a4 == an)|base.B2i32(f == an) != 0 {
		goto p
	}
q:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	ao = R
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	i = ao
	v = x
u:
	a8 = m.G1
	if a8|v != 0 {
		goto v
	}
	t = d >> 1
w:
	bc = m.G1
	if bc == 0 {
		goto x
	}
	H = v
y:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
A:
	bh = m.G1
	if bh == 0 {
		goto B
	}
	y = t
	z = i
	A = H
	B = g
c:
	bk = m.G1
	if bk == 0 {
		goto C
	}
	I = c
D:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	bo = m.G1
	if bo == 0 {
		goto G
	}
	J = I
	U = y
	V = z
	W = A
	X = B
H:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	av = J
	Y = U
	Z = V
	aa = W
	ab = X
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
	K = av
N:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	bw = m.G1
	if bw == 0 {
		goto Q
	}
	aw = K
	L = Y
	ac = Z
	ad = aa
	ae = ab
R:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	N = aw
T:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	bB = m.G1
	if bB == 0 {
		goto W
	}
	ax = N
	ay = L
	az = ac
	aA = ad
	aB = ae
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	ag = ax
	ah = ay
Z:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
ab:
	bI = m.G1
	if bI == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	c = aL
	d = aS
	D = aM
	e = aN
	E = aO
	ai = aP
	aj = aQ
	u = aR
	goto g
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = p
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = o
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 32
	m.StepsLeft = b
	return 0
h:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	f = aZ
	goto i
j:
	a1 = m.G0
	ak = a1 - 32
	m.G0 = ak
	r = base.B2i32(c == 0)
	s = ak
	goto k
l:
	if r != 0 {
		y = d
		z = E
		A = r
		B = u
		goto c
	}
	if c&3 != 0 {
		y = d
		z = E
		A = r
		B = u
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&2048 != 0 {
		y = d
		z = F
		A = r
		B = u
		goto c
	}
	if F&31 != 12 {
		J = c
		U = d
		V = F
		W = r
		X = u
		goto H
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = al & -2
	P = am
	x = am
	g = al
	goto m
n:
	G = P
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 17924852 {
		ao = G
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if Q != 0 {
		G = Q
		goto ad
	}
	R = Q
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, x, 17924852)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		j = c
		k = d
		l = R
		n = x
		o = g
		p = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ap = c + 20
	if g&1 == 0 {
		goto ae
	}
	aq = ap
af:
	i = aq
	v = base.B2i32(d&1 == 0)
	goto u
ae:
	S = *(*int32)(unsafe.Add(a, uint32(ap)))
	if S == 0 {
		av = c
		Y = d
		Z = S
		aa = x
		ab = g
		goto L
	}
	aq = S
	goto af
v:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 1) != 0 {
		goto ag
	}
	as = d
ah:
	t = as
	goto w
ag:
	m.StepsLeft = b - 1
	ba = Fn5901(m, d)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bb = m.G1
	if bb == ar {
		j = c
		k = d
		l = i
		n = v
		o = g
		p = ar
		goto a
	}
	as = ba
	goto ah
x:
	if uint32(t-128) <= 4294967039 {
		aw = c
		L = t
		ac = i
		ad = v
		ae = g
		goto R
	}
	if e == 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if bd&31 != 12 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(e+16)))
	T = be & -2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 18074496 {
		au = 6
		goto aj
	}
	at = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if at != 0 {
		T = at
		goto ai
	}
d:
	au = 0
aj:
	if au == 0 {
		ax = c
		ay = t
		az = i
		aA = v
		aB = g
		goto X
	}
	H = i + 96
	goto y
z:
	m.StepsLeft = b - 1
	Fn1471(m, c, H, D, t, 0, e)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		j = c
		k = t
		l = i
		n = H
		o = g
		p = 2
		goto a
	}
	goto A
B:
	bi = *(*int32)(unsafe.Add(a, _consts[15]))
	if bi == D {
		goto ak
	}
al:
	m.G0 = s + 32
	m.StepsLeft = b
	return 2
ak:
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+94)) = uint8(bj)
	goto al
C:
	bl = *(*int32)(unsafe.Add(a, _consts[16]))
	I = bl
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, I, 16828849, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		j = I
		k = y
		l = z
		n = A
		o = B
		p = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn4020(m, J, 16828834)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		j = J
		k = U
		l = V
		n = W
		o = X
		p = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bt = *(*int32)(unsafe.Add(a, _consts[17]))
	K = bt
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		j = K
		k = Y
		l = Z
		n = aa
		o = ab
		p = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	by = *(*int32)(unsafe.Add(a, _consts[18]))
	N = by
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, N, 16978344, s)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		j = N
		k = L
		l = ac
		n = ad
		o = ae
		p = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	if e == 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	C = e + 4
b:
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if O == 0 {
		goto am
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if bE&8220 != 0 {
		goto an
	}
	aE = O
ao:
	aF = aE
ap:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aF
	ag = bD
	ah = s + 16
	goto Z
e:
	switch e {
	case 0:
		C = 18725124
		goto b
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if e&1 != 0 {
		goto as
	}
	aC = 18726620
at:
	C = aC
	goto b
ar:
	C = 18725120
	goto b
aq:
	C = 18725116
	goto b
as:
	aC = 18725052
	goto at
am:
	aF = 0
	goto ap
an:
	aD = O
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(aD+20)))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if bF&8220 != 0 {
		aD = af
		goto au
	}
	aE = af
	goto ao
aa:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16970344, ah)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		j = ag
		k = ah
		l = az
		n = aA
		o = aB
		p = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1571(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bL, bM, bN, bO, bP, t, bQ, bR, bS, bT, bU, bV, c, u, aT int32
	var aU, aq, v, bW, bX, bY, bZ, b0, b1, b2, d, b3, b4, aV, D, o int32
	var b5, b6, aW, b7, b8, aX, e, b9, w, ca, cb, aY, aZ, ar, l, n int32
	var cc, K, as, at, cd, a0, ce, cf, L, cg, a1, ch, x, ci, cj, p int32
	var N, ck, O, cl, cm, cn, co, cp, P, cq, cr, cs, ct, y, a2, a3 int32
	var z, cu, cv, cw, cx, cy, cz, cA, Q, cB, cC, cD, R, S, cE, a4 int32
	var cF, cG, q, cH, T, cI, a5, a6, cJ, cK, U, cL, au, V, W, cM int32
	var X, av, aw, cN, cO, a7, cP, Y, cQ, cR, cS, ax, ay, cT, cU, cV int32
	var az, cW, a8, cX, aA, aB, aC, aD, cY, cZ, c0, c1, c2, c3, Z, c4 int32
	var c5, c6, c7, c8, c9, aa, da, db, dc, r, dd, aE, de, df, dg, a9 int32
	var ab, dh, di, aF, dj, dk, dl, dm, dn, aG, do, dp, dq, E, ba, bb int32
	var dr, ds, dt, du, dv, dw, dx, bc, dy, bd, dz, ac, ad, dA, be, aH int32
	var dB, dC, s, dD, aI, bf, dE, bg, bh, dF, dG, dH, dI, dJ, dK, aJ int32
	var dL, dM, dN, bi, dO, bj, bk, aK, dP, A, F, G, H, dQ, dR, dS int32
	var aL, ae, af, ag, dT, dU, dV, dW, dX, dY, dZ, d0, ah, d1, d2, d3 int32
	var d4, d5, d6, d7, aM, d8, bl, d9, ea, ai, eb, ec, bm, ed, bn, ee int32
	var bo, bp, ef, eg, eh, ei, ej, bq, ek, el, em, en, eo, br, ep, aj int32
	var eq, er, es, aN, ak, al, am, et, eu, ev, ew, ex, ey, ez, eA, an int32
	var eB, eC, eD, eE, eF, eG, eH, aO, eI, bs, eJ, eK, ao, eL, eM, bt int32
	var eN, bu, eO, bv, bw, eP, eQ, eR, eS, eT, bx, eU, eV, eW, eX, eY int32
	var by, eZ, ap, e0, e1, e2, aP, bz, bA, bB, e3, aQ, e4, e5, e6, e7 int32
	var e8, bC, e9, fa, I, bD, fb, fc, fd, fe, ff, fg, fh, aR, fi, fj int32
	var bE, J, bF, fk, fl, bG, fm, fn, fo, fp, aS, fq, bH, fr, fs, bI int32
	var bJ, ft, fu, fv, fw, fx, fy, bK, fz, fA, fB, fC, fD, f, g, h int32
	var i, j, k, fE, fF, fG, fH, fI, fJ, B, fK, fL, fM int32
	_ = cU
	C = 0
	bL = m.G1
	if bL == 2 {
		goto l
	}
	c = l0
	u = l1
	aT = C
	aU = C
	aq = C
	v = C
m:
	bW = m.G1
	if bW == 2 {
		goto n
	}
	d = C
o:
	b3 = m.G1
	if b3 == 0 {
		goto p
	}
	D = aT
	o = aU
q:
	b5 = m.G1
	if b5|o != 0 {
		goto r
	}
	e = u >> 1
s:
	b9 = m.G1
	if b9 != 0 {
		goto t
	}
	w = base.B2i32(c == 0)
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	ar = w
	l = o
	n = v
w:
	cc = m.G1
	if cc == 0 {
		goto x
	}
	at = ar
y:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	L = at
C:
	cg = m.G1
	if cg == 0 {
		goto D
	}
	p = c
	N = L
E:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	aa = N
I:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
	r = aa
K:
	dd = m.G1
	if dd == 0 {
		goto L
	}
	ab = p
M:
	dh = m.G1
	if dh|ab != 0 {
		goto N
	}
	bk = 1
	aK = r<<(uint(bk)%32) | bk
O:
	dP = m.G1
	if dP == 0 {
		goto P
	}
	A = aK
	F = r
	G = l
	H = n
b:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	dS = m.G1
	if dS == 0 {
		goto S
	}
	aL = A
	ae = F
	af = G
	ag = H
T:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
	aj = aL
V:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 7) != 0 {
		goto W
	}
X:
	es = m.G1
	if es == 0 {
		goto Y
	}
	aN = aj
	ak = ae
	al = af
	am = ag
Z:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(d == 8) != 0 {
		goto aa
	}
	ap = aN
ab:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(d == 9) != 0 {
		goto ac
	}
ad:
	e2 = m.G1
	if e2 == 0 {
		goto ae
	}
	aP = ap
	bz = ak
	bA = al
	bB = am
af:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(d == 10) != 0 {
		goto ag
	}
ah:
	fD = m.G1
	if fD == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 24
	bP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bQ
	u = bV
	aT = bR
	aU = bS
	aq = bT
	v = bU
	goto m
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = k
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = j
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 24
	m.StepsLeft = b
	return 0
n:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	d = b2
	goto o
p:
	b4 = m.G0
	aV = b4 - 16
	m.G0 = aV
	D = aV
	o = base.B2i32(u&1 == 0)
	goto q
r:
	b6 = m.G1
	aW = 0
	if base.B2i32(b6 == aW)|base.B2i32(d == aW) != 0 {
		goto aj
	}
	aX = aq
ak:
	e = aX
	goto s
aj:
	m.StepsLeft = b - 1
	b7 = Fn5901(m, u)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		f = c
		g = u
		h = o
		i = aq
		j = v
		k = 0
		goto a
	}
	aX = b7
	goto ak
t:
	w = u
	goto u
v:
	if w != 0 {
		A = c
		F = w
		G = o
		H = v
		goto b
	}
	if c&3 != 0 {
		A = c
		F = w
		G = o
		H = v
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb&31 != 12 {
		A = c
		F = w
		G = o
		H = v
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aZ = aY & -2
	ar = aZ
	l = aZ
	n = aY
	goto w
x:
	K = ar
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 17925108 {
		L = K
		goto C
	}
	as = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if as != 0 {
		K = as
		goto al
	}
	at = as
	goto y
z:
	m.StepsLeft = b - 1
	Fn4019(m, l, 17925108)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	ce = m.G1
	if ce == a0 {
		f = c
		g = at
		h = l
		i = e
		j = n
		k = a0
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a1 = c + 20
	if n&1 == 0 {
		goto am
	}
	x = a1
an:
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if ci == 0 {
		aL = x
		ae = L
		af = l
		ag = n
		goto T
	}
	cj = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if cj != 0 {
		aN = x
		ak = L
		al = l
		am = n
		goto Z
	}
	p = x
	N = D + 4
	goto E
am:
	ch = *(*int32)(unsafe.Add(a, uint32(a1)))
	x = ch
	goto an
F:
	O = 0
	cl = m.G1
	if cl == 2 {
		goto ao
	}
	y = N
	a2 = O
	a3 = O
	z = O
ap:
	cu = m.G1
	if cu == 2 {
		goto aq
	}
	Q = O
ar:
	cB = m.G1
	if cB == 0 {
		goto as
	}
	R = a2
	S = a3
at:
	cE = m.G1
	a4 = 0
	if base.B2i32(cE == a4)|base.B2i32(Q == a4) != 0 {
		goto au
	}
	q = R
av:
	cH = m.G1
	if cH != 0 {
		goto aw
	}
	T = base.B2i32(q == 0)
ax:
	cI = m.G1
	if cI == 0 {
		goto ay
	}
	X = q
	av = T
	aw = z
az:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(Q == 1) != 0 {
		goto aA
	}
	Y = X
aB:
	cQ = m.G1
	if cQ == 0 {
		goto aC
	}
	ax = av
	ay = aw
aD:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(Q == 2) != 0 {
		goto aE
	}
aF:
	az = Y
aG:
	cW = m.G1
	if cW == 0 {
		goto aH
	}
e:
	c7 = m.G1
	if c7 == 1 {
		f = p
		g = N
		h = l
		i = e
		j = n
		k = 2
		goto a
	}
	goto G
ao:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	cr = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(P)+4))
	y = cq
	a2 = ct
	a3 = cr
	z = cs
	goto ap
c:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aD
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = y
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aC
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	goto e
aq:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	Q = cA
	goto ar
as:
	m.StepsLeft = b - 1
	cC = Fn8118(m)
	a = m.M
	b = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, _consts[19]))
	R = cC
	S = cD
	goto at
au:
	m.StepsLeft = b - 1
	cF = Fn8120(m, R, S)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		aA = R
		aB = S
		aC = z
		aD = 0
		goto c
	}
	q = cF
	goto av
aw:
	T = S
	goto ax
ay:
	if T != 0 {
		V = T
		W = z
		goto d
	}
	a5 = q & 3
	if a5 != 0 {
		V = a5
		W = z
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	cJ = base.B2i32(a6&31 != 12)
	if a6&31 != 12 {
		V = cJ
		W = z
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	U = cK & -2
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = base.B2i32(U == 17925044)
	if U == 17925044 {
		az = q
		goto aG
	}
	au = *(*int32)(unsafe.Add(a, uint32(U)+52))
	if au != 0 {
		U = au
		goto aI
	}
	V = au
	W = cL
d:
	cM = *(*int32)(unsafe.Add(a, _consts[20]))
	X = cM
	av = V
	aw = W
	goto az
aA:
	m.StepsLeft = b - 1
	cO = Fn4473(m, X, 4, 17925044)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cP = m.G1
	if cP == a7 {
		aA = X
		aB = av
		aC = aw
		aD = a7
		goto c
	}
	Y = cO
	goto aB
aC:
	m.StepsLeft = b - 1
	cR = Fn8118(m)
	a = m.M
	b = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, _consts[19]))
	ax = cR
	ay = cS
	goto aD
aE:
	m.StepsLeft = b - 1
	cU = Fn8121(m, ax, ay, Y)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		aA = Y
		aB = ax
		aC = ay
		aD = 2
		goto c
	}
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = az
	a8 = *(*int32)(unsafe.Add(a, uint32(az)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = cX
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 1
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = c9
	goto I
J:
	m.StepsLeft = b - 1
	db = Fn1744(m, aa, e)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		f = p
		g = aa
		h = l
		i = e
		j = n
		k = 3
		goto a
	}
	r = db
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	aE = D + 4
	de = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	df = *(*int32)(unsafe.Add(a, uint32(de)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if a9 != 0 {
		aP = a9
		bz = r
		bA = l
		bB = n
		goto af
	}
	ab = base.B2i32(r+1073741824 < 0)
	goto M
N:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(d == 4) != 0 {
		goto aJ
	}
	bj = ab
aK:
	aK = bj
	goto O
aJ:
	aF = 0
	dj = m.G1
	if dj == 2 {
		goto aL
	}
	E = r
	ba = aF
	bb = aF
aM:
	dr = m.G1
	if dr == 2 {
		goto aN
	}
	bc = aF
aO:
	dy = m.G1
	if dy == 0 {
		goto aP
	}
	ac = ba
	ad = bb
aQ:
	dA = m.G1
	be = 0
	if base.B2i32(dA == be)|base.B2i32(bc == be) != 0 {
		goto aR
	}
	s = ac
aS:
	dD = m.G1
	if dD == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dO = m.G1
	if dO == 1 {
		f = ab
		g = r
		h = l
		i = e
		j = n
		k = 4
		goto a
	}
	bj = bi
	goto aK
aL:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(aG)))
	dp = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	E = do
	ba = dp
	bb = dq
	goto aM
aU:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = E
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = ad
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	bi = 0
	goto f
aN:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bc = dx
	goto aO
aP:
	bd = E >> 31
	dz = *(*int32)(unsafe.Add(a, _consts[21]))
	ac = dz
	ad = bd ^ E - bd
	goto aQ
aR:
	aH = 1
	m.StepsLeft = b - 1
	dB = Fn3252(m, ac, aH, aH)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == aH {
		goto aU
	}
	s = dB
	goto aS
aT:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if aI&16384 != 0 {
		goto aV
	}
	dE = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = ad
	bg = aI
	bh = 1
aW:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = bh
	if E < 0 {
		goto aX
	}
aY:
	bi = s
	goto f
aV:
	bf = aI&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	bg = bf
	bh = ad
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(s))) = bg & -8193
	goto aY
P:
	m.G0 = D + 16
	m.StepsLeft = b
	return aK
Q:
	m.StepsLeft = b - 1
	Fn4020(m, A, 16832837)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		f = A
		g = F
		h = G
		i = e
		j = H
		k = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dU = m.G1
	if dU == 2 {
		goto aZ
	}
	ah = 16839278
a0:
	d1 = m.G1
	if d1 == 2 {
		goto a1
	}
	aM = 0
a2:
	d8 = m.G1
	bl = 0
	if base.B2i32(d8 == bl)|base.B2i32(aM == bl) != 0 {
		goto a3
	}
	ai = ah
a4:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aM == 1) != 0 {
		goto a5
	}
	bn = ai
a6:
	ee = m.G1
	if ee == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ep = m.G1
	if ep == 1 {
		f = aL
		g = ae
		h = af
		i = e
		j = ag
		k = 6
		goto a
	}
	aj = br
	goto V
aZ:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	ah = d0
	goto a0
h:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bp
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + bq
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = bo
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + bq
	br = 0
	goto g
a1:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	aM = d7
	goto a2
a3:
	m.StepsLeft = b - 1
	d9 = Fn7547(m, ah)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bo = ah
		bp = 0
		goto h
	}
	ai = d9
	goto a4
a5:
	m.StepsLeft = b - 1
	ec = Fn8435(m, ai)
	a = m.M
	b = m.StepsLeft
	bm = 1
	ed = m.G1
	if ed == bm {
		bo = ai
		bp = bm
		goto h
	}
	bn = ec
	goto a6
a7:
	br = bn
	goto g
W:
	m.StepsLeft = b - 1
	Fn3993(m, aj, 16832810, 0)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		f = aj
		g = ae
		h = af
		i = e
		j = ag
		k = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	eu = m.G1
	if eu == 2 {
		goto a8
	}
	an = 16839278
a9:
	eB = m.G1
	if eB == 2 {
		goto ba
	}
	aO = 0
bb:
	eI = m.G1
	bs = 0
	if base.B2i32(eI == bs)|base.B2i32(aO == bs) != 0 {
		goto bc
	}
	ao = an
bd:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(aO == 1) != 0 {
		goto be
	}
	bu = ao
bf:
	eO = m.G1
	if eO == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eZ = m.G1
	if eZ == 1 {
		f = aN
		g = ak
		h = al
		i = e
		j = am
		k = 8
		goto a
	}
	ap = by
	goto ab
a8:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	an = eA
	goto a9
j:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bw
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + bx
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = bv
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + bx
	by = 0
	goto i
ba:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aO = eH
	goto bb
bc:
	m.StepsLeft = b - 1
	eJ = Fn7547(m, an)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		bv = an
		bw = 0
		goto j
	}
	ao = eJ
	goto bd
be:
	m.StepsLeft = b - 1
	eM = Fn8435(m, ao)
	a = m.M
	b = m.StepsLeft
	bt = 1
	eN = m.G1
	if eN == bt {
		bv = ao
		bw = bt
		goto j
	}
	bu = eM
	goto bf
bg:
	by = bu
	goto i
ac:
	m.StepsLeft = b - 1
	Fn3993(m, ap, 16833872, 0)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		f = ap
		g = ak
		h = al
		i = e
		j = am
		k = 9
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aQ = 0
	e4 = m.G1
	if e4 == 2 {
		goto bh
	}
	I = aP
	bD = aQ
bi:
	fb = m.G1
	if fb == 2 {
		goto bj
	}
	aR = aQ
bk:
	fi = m.G1
	if fi == 0 {
		goto bl
	}
	J = bD
	bF = aQ
bm:
	fk = m.G1
	if fk == 0 {
		goto bn
	}
bo:
	fl = m.G1
	bG = 0
	if base.B2i32(fl == bG)|base.B2i32(aR == bG) != 0 {
		goto bp
	}
bq:
	fn = m.G1
	if fn == 0 {
		goto br
	}
bs:
	fo = m.G1
	if fo == 0 {
		goto bt
	}
	aS = J
bu:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aR == 1) != 0 {
		goto bv
	}
bw:
	fs = m.G1
	if fs == 0 {
		goto bx
	}
by:
	fC = m.G1
	if fC == 1 {
		f = aP
		g = bz
		h = bA
		i = e
		j = bB
		k = 10
		goto a
	}
	goto ah
bh:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 8
	e8 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bC)))
	fa = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	I = e9
	bD = fa
	goto bi
k:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = bJ
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = I
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 8
	goto by
bj:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	aR = fh
	goto bk
bl:
	fj = m.G0
	bE = fj - 16
	m.G0 = bE
	J = bE
	bF = base.B2i32(4294967287 < uint32(I-9))
	goto bm
bn:
	if bF != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, J)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bI = J
		bJ = 0
		goto k
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	m.StepsLeft = b - 1
	fp = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	aS = fp
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn4142(m, aS, I)
	a = m.M
	b = m.StepsLeft
	bH = 1
	fr = m.G1
	if fr == bH {
		bI = aS
		bJ = bH
		goto k
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, _consts[22]))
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
	aE = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(uint32(aE) <= uint32(e)) {
		aF = 18699736
		aG = *(*int32)(unsafe.Add(a, _consts[24]))
		*(*int32)(unsafe.Add(a, uint32(e))) = aG
		*(*int32)(unsafe.Add(a, _consts[24])) = e
		aH = 18699372
		aI = *(*int32)(unsafe.Add(a, _consts[25]))
		U = 1
		*(*int32)(unsafe.Add(a, _consts[25])) = aI - U
		aJ = 18699740
		aK = *(*int32)(unsafe.Add(a, _consts[26]))
		V = aK + U
		*(*int32)(unsafe.Add(a, _consts[26])) = V
		aL = *(*int32)(unsafe.Add(a, _consts[27]))
		W = base.B2i32(V < aL)
		*(*int32)(unsafe.Add(a, _consts[28])) = W
		ac = W
		ad = s
		goto E
	}
W:
	aM = *(*int32)(unsafe.Add(a, _consts[29]))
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
	aR = 18699376
	aS = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = aS - H
	aT = *(*int32)(unsafe.Add(a, _consts[31]))
	u = base.B2i32(aT == 0)
	goto s
t:
	if u != 0 {
		ab = u
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, _consts[29]))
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
	a0 = 18699368
	a1 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = a1 - I
	a2 = 18699404
	a3 = *(*int32)(unsafe.Add(a, _consts[33]))
	Z = a3 - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = Z
	aa = Z
	goto y
A:
	a5 = *(*int32)(unsafe.Add(a, _consts[34]))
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
	bc = Fn1915(m, J, r, l)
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
func Fn1863(m *base.Module, l0 int32, l1 int32) {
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
	Fn1663(m, d, e)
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
	aT = *(*int32)(unsafe.Add(a, _consts[31]))
	r = base.B2i32(aT == 0)
	goto w
x:
	if r != 0 {
		Y = r
		Z = d
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, _consts[29]))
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
	a0 = 18699368
	a1 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = a1 - y
	a2 = 18699404
	a3 = *(*int32)(unsafe.Add(a, _consts[33]))
	W = a3 - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = W
	X = W
	goto C
E:
	a5 = *(*int32)(unsafe.Add(a, _consts[34]))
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
func Fn2101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75936
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16838181
	v = b + 16
	goto o
p:
	m.StepsLeft = c - 1
	Fn1658(m, 11, 16913046, v)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 75951
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16838181
	y = b + 32
	z = N
	goto y
z:
	m.StepsLeft = c - 1
	Fn1658(m, 11, 16913046, y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 75958
	*(*int32)(unsafe.Add(a, uint32(b))) = 16838181
	P = aD
	goto E
F:
	m.StepsLeft = c - 1
	Fn1658(m, 11, 16913046, b)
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
func Fn2269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aC = Fn2333(m, h, 1211, i)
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
	aH = Fn1684(m, A, 52)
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
	aQ = Fn1684(m, B, 52)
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
	Fn1725(m, e, 16970054, q)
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
	Fn1664(m, Q, E)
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
func Fn2345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ai, aj, ak, al, am, j, an, ao, ap, aq, ar, as, f, e, g int32
	var k, U, V, at, au, av, aw, ax, ay, az, h, aA, W, u, J, aB int32
	var X, K, Y, c, d, Z, aC, aD, aE, aF, aG, aH, aI, aJ, aa, aK int32
	var aL, aM, aN, z, aO, aP, A, aQ, aR, ab, aS, L, aT, aU, aV, aW int32
	var aX, ac, ad, ae, aY, aZ, B, a0, a1, C, a2, v, D, a3, E, a4 int32
	var a5, F, G, a6, a7, a8, N, a9, i, af, O, ba, bb, H, bc, bd int32
	var be, w, bf, bg, I, bh, bi, P, Q, R, bj, ag, bk, bl, S, x int32
	var bm, bn, bo, ah, T, bp, l, n, o, p, q, r, s, bq, br, bs int32
	var bt, bu, bv, t, bw, bx, by int32
	_, _ = aU, aW
	y = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	f = l0
	e = l1
	g = l2
	k = l3
	U = y
	V = y
g:
	at = m.G1
	if at == 2 {
		goto h
	}
	h = y
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	u = U
	J = V
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	c = u
	d = J
	Z = y
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
o:
	aJ = m.G1
	aa = 0
	if base.B2i32(aJ == aa)|base.B2i32(h == aa) != 0 {
		goto p
	}
q:
	aL = m.G1
	if aL == 0 {
		C = c
		goto b
	}
c:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	z = c
s:
	aO = m.G1
	if aO == 0 {
		goto t
	}
	A = z
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	L = A
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	ad = L
y:
	ae = ad
z:
	aY = m.G1
	if aY == 0 {
		goto A
	}
	B = ae
B:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	C = B
b:
	a2 = m.G1
	if a2 == 0 {
		goto E
	}
F:
	v = C
	D = d
d:
	a3 = m.G1
	if a3 != 0 {
		goto G
	}
	E = base.B2i32(k == 0)
H:
	a4 = m.G1
	if a4 == 0 {
		goto I
	}
	F = E
	G = D
J:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	N = g
L:
	a9 = m.G1
	if a9|N == 0 {
		T = F
		goto e
	}
	i = N
	af = F
	O = G
M:
	ba = m.G1
	if ba == 0 {
		goto N
	}
	H = af
O:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
	w = H
Q:
	bf = m.G1
	if bf == 0 {
		goto R
	}
S:
	bg = m.G1
	if bg == 0 {
		goto T
	}
	P = f
	Q = e
	R = w
U:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
W:
	bl = m.G1
	if bl == 0 {
		goto X
	}
	S = Q
	x = R
Y:
	bm = m.G1
	if bm == 0 {
		goto Z
	}
	ah = x
aa:
	T = ah
e:
	bp = m.G1
	if bp == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 24
	am = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	as = *(*int32)(unsafe.Add(a, uint32(j)+20))
	f = an
	e = ao
	g = ap
	k = aq
	U = ar
	V = as
	goto g
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = s
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 24
	m.StepsLeft = b
	return 0
h:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	h = az
	goto i
j:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	u = base.B2i32(W&1 == 0)
	J = W
	goto k
l:
	if u == 0 {
		goto ac
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if K == 0 {
		v = u
		D = K
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	c = Y
	d = K
	Z = base.B2i32(Y == 0)
	goto m
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	X = J & 254
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(X)
	v = u
	D = X
	goto d
n:
	if Z != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(aD) <= uint32(d) {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(aE) <= uint32(d) {
		goto ae
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(aG)) {
		aH = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aH
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		C = c
		goto b
	}
ad:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if aI == 0 {
		goto c
	}
	goto o
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	C = c
	goto b
p:
	m.StepsLeft = b - 1
	Fn1663(m, c, d)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		l = f
		n = e
		o = g
		p = k
		q = c
		r = d
		s = 0
		goto a
	}
	goto q
r:
	aN = *(*int32)(unsafe.Add(a, _consts[31]))
	z = base.B2i32(aN == 0)
	goto s
t:
	if z != 0 {
		ae = z
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, _consts[29]))
	A = aP
	goto u
v:
	m.StepsLeft = b - 1
	aR = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aS = m.G1
	if aS == ab {
		l = f
		n = e
		o = g
		p = k
		q = A
		r = d
		s = ab
		goto a
	}
	L = aR
	goto w
x:
	aU = 18699368
	aV = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = aV - L
	aW = 18699404
	aX = *(*int32)(unsafe.Add(a, _consts[33]))
	ac = aX - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = ac
	ad = ac
	goto y
A:
	aZ = *(*int32)(unsafe.Add(a, _consts[34]))
	B = aZ
	goto B
C:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		l = f
		n = e
		o = g
		p = k
		q = B
		r = d
		s = 2
		goto a
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	goto F
G:
	E = k
	goto H
I:
	if E != 0 {
		i = g
		af = E
		O = D
		goto M
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	F = 0
	G = a5
	goto J
K:
	m.StepsLeft = b - 1
	a7 = Fn2329(m, G, g, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		l = f
		n = e
		o = g
		p = F
		q = v
		r = G
		s = 3
		goto a
	}
	N = a7
	goto L
N:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	H = bb
	goto O
P:
	m.StepsLeft = b - 1
	bd = Fn1684(m, H, 16)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		l = f
		n = e
		o = i
		p = H
		q = v
		r = O
		s = 4
		goto a
	}
	w = bd
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = w
	goto S
T:
	if w != 0 {
		S = e
		x = w
		goto Y
	}
	I = 0
	bh = base.B2i32(i == I)
	if i == I {
		T = I
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	P = bi
	Q = bh
	R = I
	goto U
V:
	ag = 1
	m.StepsLeft = b - 1
	Fn2120(m, P, i, ag)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == ag {
		l = P
		n = Q
		o = i
		p = R
		q = v
		r = O
		s = 5
		goto a
	}
	goto W
X:
	m.StepsLeft = b
	return 0
Z:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(S)+13)))
	bo = bn | 4
	*(*uint16)(unsafe.Add(a, uint32(S)+13)) = uint16(bo)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	ah = 1
	goto aa
ab:
	m.StepsLeft = b
	return T
}
func Fn2435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aP = Fn1858(m, b, 85, 3, T, U)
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
	aX = Fn1858(m, b, 60, v, k, v)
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
	a6 = Fn1858(m, b, 71, J, J, J)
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
	bg = Fn1858(m, b, 95, g, h, ao)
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
	r = 18699784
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
func Fn2453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aD, aE, aF, aG, aH, f, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, c, l, q, d, W, ac, ad, ae, af, ag, aS, aT, aU, aV, aW int32
	var aX, aY, n, aZ, a0, ah, ai, aj, a1, ak, al, X, am, an, a2, ao int32
	var ap, a3, a4, F, G, H, j, I, a5, aq, ar, a6, a7, e, a8, J int32
	var a9, as, at, Y, au, av, ba, Z, bb, aw, ax, ay, aa, K, i, h int32
	var bc, az, L, bd, aA, be, bf, ab, bg, bh, bi, N, bj, o, bk, r int32
	var bl, bm, bn, bo, s, t, O, P, bp, bq, br, Q, bs, aB, R, S int32
	var T, U, V, bt, aC, u, v, w, x, p, bu, bv, bw, y, z, A int32
	var B, C, D, E, bx, by, bz, bA, bB, bC, g, bD, bE, bF int32
	k = 0
	aD = m.G1
	if aD == 2 {
		goto d
	}
	c = l0
	l = l1
	q = l2
	d = l3
	W = l4
	ac = k
	ad = k
	ae = k
	af = k
	ag = k
e:
	aS = m.G1
	if aS == 2 {
		goto f
	}
	n = k
g:
	aZ = m.G1
	if aZ == 0 {
		goto h
	}
	F = ac
	G = ad
	H = ae
	j = af
	I = ag
i:
	a5 = m.G1
	aq = 0
	if base.B2i32(a5 == aq)|base.B2i32(n == aq) != 0 {
		goto j
	}
	e = H
k:
	a8 = m.G1
	if a8 != 0 {
		goto l
	}
	J = base.B2i32(e == 0)
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	K = q
	i = J
	h = G
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	L = K
q:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	bf = m.G1
	if bf == 0 {
		u = c
		v = L
		w = d
		x = i
		p = h
		goto b
	}
	ab = L
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	N = ab
v:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	o = N
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	s = o
	t = d
	O = i
	P = h
z:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
	Q = c
B:
	bs = m.G1
	if Q != 0 {
		goto C
	}
	aB = 1
D:
	if aB == 0 {
		u = Q
		v = s
		w = t
		x = O
		p = P
		goto b
	}
	R = Q
	S = s
	T = t
	U = O
	V = P
c:
	bt = m.G1
	if bt != 0 {
		goto E
	}
	aC = e
F:
	u = R
	v = S
	w = T
	x = U
	p = aC
b:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(n == 4) != 0 {
		goto G
	}
H:
	bw = m.G1
	if bw == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 40
	aH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aI
	l = aR
	q = aJ
	d = aK
	W = aL
	ac = aM
	ad = aN
	ae = aO
	af = aP
	ag = aQ
	goto e
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = E
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = I
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 40
	m.StepsLeft = b
	return 0
f:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	n = aY
	goto g
h:
	a0 = m.G0
	ah = a0 - 16
	m.G0 = ah
	ai = l + 52
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+23)))
	if a1&1 != 0 {
		goto J
	}
	ap = ai
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	F = a3
	G = 0
	H = a4
	j = ah
	I = aj
	goto i
J:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ai)))
	if al == 0 {
		goto L
	}
	X = ak + 12
	am = -1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = am + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if al != a2 {
		X = X + 16
		am = an
		goto M
	}
	ao = an
N:
	ap = ak + ao<<4
	goto K
L:
	ao = -32768
	goto N
j:
	ar = 0
	m.StepsLeft = b - 1
	a6 = Fn1840(m, c, ar, H, F)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		y = c
		z = q
		A = d
		B = F
		C = G
		D = H
		E = ar
		goto a
	}
	e = a6
	goto k
l:
	J = F
	goto m
n:
	if J != 0 {
		u = c
		v = q
		w = d
		x = J
		p = G
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(I)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if at == 0 {
		goto O
	}
	Y = as + 12
	au = -1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = au + 1
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	if at != ba {
		Y = Y + 16
		au = av
		goto P
	}
	Z = av
Q:
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	bb = *(*int32)(unsafe.Add(a, uint32(as+Z<<4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	aw = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if ax == 2 {
		goto R
	}
	ay = aw
S:
	if ax == 1 {
		goto T
	}
	aa = ay
U:
	K = base.B2i32(aa == 0)
	i = aa
	h = aw
	goto o
O:
	Z = -32768
	goto Q
R:
	ay = 16783891
	goto S
T:
	aa = 16880821
	goto U
p:
	if K != 0 {
		ab = K
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = 16863230
	L = az
	goto q
r:
	m.StepsLeft = b - 1
	Fn1725(m, c, 16981633, j)
	a = m.M
	b = m.StepsLeft
	aA = 1
	be = m.G1
	if be == aA {
		y = c
		z = L
		A = d
		B = i
		C = h
		D = e
		E = aA
		goto a
	}
	goto s
u:
	m.StepsLeft = b - 1
	bh = Fn2447(m, c, e)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		y = c
		z = ab
		A = d
		B = i
		C = h
		D = e
		E = 2
		goto a
	}
	N = bh
	goto v
w:
	if N != 0 {
		u = c
		v = N
		w = d
		x = i
		p = h
		goto b
	}
	o = base.B2i32(W == 0)
	goto x
y:
	if o != 0 {
		R = c
		S = o
		T = d
		U = i
		V = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = *(*int32)(unsafe.Add(a, uint32(r)+388))
	if bl == 0 {
		R = c
		S = o
		T = d
		U = r
		V = h
		goto c
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+201)))
	if bm != 0 {
		R = c
		S = o
		T = d
		U = r
		V = h
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	s = bn
	t = bo
	O = r
	P = 0
	goto z
A:
	m.StepsLeft = b - 1
	bq = Fn2292(m, c, 26, s, t, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		y = c
		z = s
		A = t
		B = O
		C = P
		D = e
		E = 3
		goto a
	}
	Q = bq
	goto B
C:
	aB = bs
	goto D
E:
	aC = V
	goto F
G:
	m.StepsLeft = b - 1
	Fn2119(m, I, l)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		y = u
		z = v
		A = w
		B = x
		C = p
		D = e
		E = 4
		goto a
	}
	goto H
I:
	m.G0 = j + 16
	m.StepsLeft = b
	return p
}
func Fn2482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aR = Fn2472(m, n, C, g, o)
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
	a1 = Fn2482(m, n, D, g, o, W)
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
	a6 = Fn2482(m, n, G, g, o, ag)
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
	bd = Fn2482(m, n, J, g, o, w)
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
	bn = Fn2472(m, n, O, g, o)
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
func Fn2797(m *base.Module, l0 int32) {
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
	ak = Fn1720(m, g)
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
	ap = Fn1720(m, h)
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
	au = Fn1720(m, i)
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
	az = Fn1720(m, j)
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
	aE = Fn1720(m, k)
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
	aJ = Fn1720(m, l)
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
	aO = Fn1720(m, n)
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
	aT = Fn1720(m, o)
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
	aY = Fn1720(m, p)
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
	a3 = Fn1720(m, q)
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
	a8 = Fn1720(m, r)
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
	bd = Fn1720(m, s)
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
	bg = *(*int32)(unsafe.Add(a, _consts[31]))
	t = base.B2i32(bg == 0)
	goto ad
ae:
	if t != 0 {
		R = t
		goto ak
	}
	bi = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bn = 18699368
	bo = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bo - v
	bp = 18699404
	bq = *(*int32)(unsafe.Add(a, _consts[33]))
	P = bq - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = P
	Q = P
	goto aj
al:
	bs = *(*int32)(unsafe.Add(a, _consts[34]))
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
func Fn2802(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aN, aO, aP, aQ, aR, d, aS, aT, aU, aV, aW, aX, aY, n, K int32
	var ag, ah, ai, y, z, aZ, a0, a1, a2, a3, a4, a5, h, a6, a7, A int32
	var a8, L, a9, N, aj, ak, al, am, an, ba, O, P, Q, e, bb, ao int32
	var bc, bd, R, be, B, S, ap, T, U, c, bf, aq, C, V, bg, ar int32
	var as, o, W, i, at, au, bh, av, j, k, bi, bj, D, bk, bl, E int32
	var bm, bn, aw, bo, X, bp, bq, ax, br, bs, ay, az, aA, aB, Y, bt int32
	var bu, F, bv, bw, bx, by, aC, p, Z, bz, aD, G, aE, aF, aG, aH int32
	var aI, aa, H, ab, ac, bA, bB, I, bC, bD, J, bE, bF, bG, ad, bH int32
	var bI, bJ, bK, bL, aJ, aK, aL, aM, bM, bN, ae, bO, bP, bQ, bR, bS int32
	var q, r, s, t, u, v, w, bT, bU, bV, bW, bX, bY, f, bZ, b0 int32
	var b1 int32
	var b2, af, b3, l, b4, x int64
	_, _, _, _ = bq, br, bI, bK
	g = 0
	aN = m.G1
	if aN == 2 {
		goto e
	}
	n = l0
	K = g
	ag = g
	ah = g
	ai = g
	y = g
	z = g
	af = 0
f:
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	h = g
h:
	a6 = m.G1
	if a6 == 0 {
		goto i
	}
	O = n
	P = ag
	Q = ah
	e = ai
j:
	bb = m.G1
	ao = 0
	if base.B2i32(bb == ao)|base.B2i32(h == ao) != 0 {
		goto k
	}
	l = af
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	R = O
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	T = R
	U = P
	c = Q
p:
	bf = m.G1
	if bf == 0 {
		goto q
	}
	C = T
	V = K
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	ar = C
	as = U
t:
	o = ar
	W = V
	i = as
	at = y
	au = z
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if bh == 0 {
		goto v
	}
	j = at
	k = au
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	D = W
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
	E = D
A:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	X = E
C:
	bp = m.G1
	if bp == 0 {
		goto D
	}
	az = X
	aA = k
E:
	aB = az
	Y = aA
F:
	bt = m.G1
	if bt == 0 {
		goto G
	}
	F = aB
H:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	aC = F
L:
	p = aC
	Z = Y
M:
	bz = m.G1
	if bz == 0 {
		goto N
	}
	aF = o
	aG = i
	aH = j
O:
	aI = aF
	aa = p
	H = aG
	ab = aH
	ac = Z
P:
	bA = m.G1
	if bA == 0 {
		goto Q
	}
	I = aI
R:
	bC = m.G1
	if bC == 0 {
		goto S
	}
	J = I
T:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
	ad = H
V:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	aK = J
X:
	aL = aK
	aM = ad
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
	ae = aL
aa:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
c:
	bQ = m.G1
	if bQ == 0 {
		goto ac
	}
b:
	bR = m.G1
	if bR == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 36
	aR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = aS
	K = aT
	ag = aY
	ah = aU
	ai = aV
	y = aW
	z = aX
	af = b2
	goto f
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = w
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = x
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 36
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
	h = a5
	goto h
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	A = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	a8 = base.B2i32(A == 0)
	if A == 0 {
		al = A
		am = a8
		goto d
	}
	L = A
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if n != a9 {
		goto af
	}
	m.StepsLeft = b
	return 0
d:
	an = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(an)+4))
	O = an
	P = al
	Q = am
	e = ba
	goto j
af:
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aj = 0
	ak = base.B2i32(N == aj)
	if ak == aj {
		L = N
		goto ae
	}
	al = N
	am = ak
	goto d
k:
	m.StepsLeft = b - 1
	b3 = Fn2874(m, e)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		q = O
		r = K
		s = P
		t = Q
		u = y
		v = z
		x = af
		w = 0
		goto a
	}
	l = b3
	goto l
m:
	b4 = *(*int64)(unsafe.Add(a, uint32(e)+104))
	R = base.B2i32(b4 == l)
	goto n
o:
	if R != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if B == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = S - ap
	T = base.B2i32(ap < S)
	U = S
	c = B
	goto p
q:
	if T != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = base.B2i32(aq <= 0)
	V = aq
	goto r
s:
	if C != 0 {
		aI = C
		aa = V
		H = U
		ab = y
		ac = z
		goto P
	}
	ar = 0
	as = c + 40
	goto t
v:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	j = av
	k = base.B2i32(av == 0)
	goto w
x:
	if k != 0 {
		p = W
		Z = k
		goto M
	}
	bj = *(*int32)(unsafe.Add(a, _consts[31]))
	D = base.B2i32(bj == 0)
	goto y
z:
	if D != 0 {
		aB = D
		Y = k
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, _consts[29]))
	E = bl
	goto A
B:
	m.StepsLeft = b - 1
	bn = m.T0[E].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bo = m.G1
	if bo == aw {
		q = o
		r = E
		s = i
		t = c
		u = j
		v = k
		x = l
		w = aw
		goto a
	}
	X = bn
	goto C
D:
	bq = 18699368
	ax = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = ax - X
	br = 18699404
	bs = *(*int32)(unsafe.Add(a, _consts[33]))
	ay = bs - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = ay
	az = ay
	aA = ax
	goto E
G:
	bu = *(*int32)(unsafe.Add(a, _consts[34]))
	F = bu
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		q = o
		r = F
		s = i
		t = c
		u = j
		v = Y
		x = l
		w = 2
		goto a
	}
	goto J
K:
	by = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = by
	goto L
N:
	aD = i + 12
	G = o + 1
	aE = base.B2i32(G < p)
	if G < p {
		o = G
		W = p
		i = aD
		at = aE
		au = Z
		goto u
	}
	aF = G
	aG = aD
	aH = aE
	goto O
Q:
	bB = *(*int32)(unsafe.Add(a, _consts[31]))
	I = base.B2i32(bB == 0)
	goto R
S:
	if I != 0 {
		aL = I
		aM = H
		goto Y
	}
	bD = *(*int32)(unsafe.Add(a, _consts[29]))
	J = bD
	goto T
U:
	m.StepsLeft = b - 1
	bF = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		q = J
		r = aa
		s = H
		t = c
		u = ab
		v = ac
		x = l
		w = 3
		goto a
	}
	ad = bF
	goto V
W:
	bI = 18699368
	bJ = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bJ - ad
	bK = 18699404
	bL = *(*int32)(unsafe.Add(a, _consts[33]))
	aJ = bL - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = aJ
	aK = aJ
	goto X
Z:
	bN = *(*int32)(unsafe.Add(a, _consts[34]))
	ae = bN
	goto aa
ab:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		q = ae
		r = aa
		s = aM
		t = c
		u = ab
		v = ac
		x = l
		w = 4
		goto a
	}
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 0
	goto b
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	m.StepsLeft = b
	return bS
}
func Fn2867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aH, aI, aJ, aK, aL, e, aM, aN, aO, aP, aQ, aR, aS, k, d int32
	var h, l, aa, n, ab, aT, aU, aV, aW, aX, aY, aZ, o, a0, a1, v int32
	var a2, w, a3, ac, x, a4, P, i, ad, ae, af, ag, Q, ah, ai, aj int32
	var R, ak, al, a5, p, am, a6, q, r, a7, an, a8, ao, a9, ba, s int32
	var bb, ap, t, bc, bd, be, aq, bf, y, bg, ar, as, at, bh, c, S int32
	var bi, au, z, av, aw, A, T, U, B, V, bj, ax, C, ay, az, W int32
	var X, bk, j, aA, aB, bl, bm, bn, D, E, bo, bp, F, bq, br, bs int32
	var Y, bt, bu, bv, bw, bx, aC, aD, aE, aF, by, bz, Z, bA, bB, bC int32
	var G, H, I, J, K, bD, bE, bF, bG, bH, bI, f, bJ, bK, bL int32
	var bM, L, u, aG, N, O int64
	_, _ = bu, bw
	g = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	k = l0
	d = l1
	h = l2
	l = l3
	aa = g
	n = g
	ab = g
	L = 0
h:
	aT = m.G1
	if aT == 2 {
		goto i
	}
	o = g
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	q = aa
	r = ab
l:
	a7 = m.G1
	if r != 0 {
		goto m
	}
	an = 1
n:
	if an == 0 {
		t = r
		goto d
	}
	a8 = m.G1
	ao = 0
	if base.B2i32(a8 == ao)|base.B2i32(o == ao) != 0 {
		goto o
	}
	s = r
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	t = s
d:
	bc = m.G1
	if bc != 0 {
		goto r
	}
	u = base.I64_extend_i32_u(q) + 1
s:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	y = n
u:
	bg = m.G1
	if bg == 0 {
		goto v
	}
w:
	as = y
	at = t
	aG = u
x:
	bh = m.G1
	if bh == 0 {
		goto y
	}
	c = as
	S = at
	N = aG
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	D = k
	E = q
B:
	bo = m.G1
	if bo == 0 {
		goto C
	}
	F = D
D:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(o == 2) != 0 {
		goto E
	}
	Y = E
F:
	bt = m.G1
	if bt == 0 {
		goto G
	}
	aD = F
H:
	aE = aD
	aF = Y
I:
	by = m.G1
	if by == 0 {
		goto J
	}
	Z = aE
K:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(o == 3) != 0 {
		goto L
	}
M:
	bC = m.G1
	if bC == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 36
	aL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bM = *(*int64)(unsafe.Add(a, uint32(e)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = aM
	d = aS
	h = aN
	l = aO
	aa = aP
	n = aQ
	ab = aR
	L = bM
	goto h
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = K
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = O
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 36
	m.StepsLeft = b
	return 0
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	o = aZ
	goto j
k:
	if d&3 == 0 {
		i = d
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a1 == 0 {
		goto O
	}
	v = d + 1
	if v&3 == 0 {
		i = v
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a2 == 0 {
		p = v
		goto c
	}
	w = d + 2
	if w&3 == 0 {
		i = w
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a3 == 0 {
		p = w
		goto c
	}
	ac = 3
	x = d + ac
	if x&ac == 0 {
		i = x
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a4 == 0 {
		p = x
		goto c
	}
	P = d + 4
	if P&3 != 0 {
		p = P
		goto c
	}
	i = P
b:
	ad = i - 5
	ae = i - 4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 4
	ag = ad + af
	Q = ae + af
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	ai = -2139062144
	if (16843008-ah|ah)&ai == ai {
		ad = ag
		ae = Q
		goto P
	}
	aj = ag
	R = Q
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	al = aj + ak
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a5 != 0 {
		aj = al
		R = R + ak
		goto Q
	}
	p = al
c:
	am = p - d
R:
	a6 = *(*int32)(unsafe.Add(a, _consts[35]))
	q = am
	r = a6
	goto l
O:
	am = 0
	goto R
m:
	an = a7
	goto n
o:
	m.StepsLeft = b - 1
	a9 = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		G = k
		H = q
		I = n
		J = r
		O = L
		K = 0
		goto a
	}
	s = a9
	goto p
q:
	if s == 0 {
		t = s
		goto d
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	as = n
	at = s
	aG = L
	goto x
r:
	u = L
	goto s
t:
	m.StepsLeft = b - 1
	be = Fn1669(m, u)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bf = m.G1
	if bf == aq {
		G = k
		H = q
		I = n
		J = t
		O = u
		K = aq
		goto a
	}
	y = be
	goto u
v:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if y != 0 {
		c = y
		S = t
		N = u
		goto z
	}
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	m.StepsLeft = b
	return 0
A:
	au = base.I32_wrap_i64(N)
	if au != 0 {
		goto S
	}
T:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch z - 34 {
	case 0, 5:
		goto e
	case 1, 2, 3, 4:
		goto U
	default:
	}
	switch z - 91 {
	case 0, 5:
		goto e
	default:
	}
U:
	j = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = d + j
	aB = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	if 0 <= aB {
		goto W
	}
X:
	j = j + 1
	goto V
S:
	base.MemoryCopy(m, c, d, au)
	goto T
e:
	av = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aw == 0 {
		W = av
		X = g
		goto f
	}
	if z == 91 {
		goto Y
	}
	A = z
Z:
	T = aw
	U = av
	B = g
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = U + 1
	if A != T&255 {
		goto ab
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c+V))))
	if bj != A {
		goto ac
	}
	ax = A
	C = U + 2
ad:
	*(*uint8)(unsafe.Add(a, uint32(c+B))) = uint8(ax)
	ay = B + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(C+c))))
	if az != 0 {
		T = az
		U = C
		B = ay
		goto aa
	}
	W = C
	X = ay
f:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(c+X))) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	m.StepsLeft = b
	return d + W
Y:
	A = 93
	goto Z
ab:
	ax = T
	C = V
	goto ad
ac:
	W = V
	X = B
	goto f
ae:
	if j != 0 {
		goto af
	}
	bn = *(*int32)(unsafe.Add(a, _consts[31]))
	D = base.B2i32(bn == 0)
	E = j
	goto B
W:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[36]))))
	if bl == 0 {
		goto ae
	}
	goto X
af:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(j+c))) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	m.StepsLeft = b
	return aA
C:
	if D != 0 {
		aE = D
		aF = E
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, _consts[29]))
	F = bp
	goto D
E:
	m.StepsLeft = b - 1
	br = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		G = F
		H = E
		I = c
		J = S
		O = N
		K = 2
		goto a
	}
	Y = br
	goto F
G:
	bu = 18699368
	bv = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bv - Y
	bw = 18699404
	bx = *(*int32)(unsafe.Add(a, _consts[33]))
	aC = bx - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = aC
	aD = aC
	goto H
J:
	bz = *(*int32)(unsafe.Add(a, _consts[34]))
	Z = bz
	goto K
L:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		G = Z
		H = aF
		I = c
		J = S
		O = N
		K = 3
		goto a
	}
	goto M
N:
	m.StepsLeft = b
	return 0
}
func Fn2883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2883(m, l, x, d, i)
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
		bh = *(*int32)(unsafe.Add(a, _consts[35]))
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
	bm = Fn1668(m)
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
	br = Fn1669(m, Y)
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
func Fn3054(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, G, H, I, J, K, B, L, N, c, C, O, P, Q, R, S int32
	var T, U, d, V, W, h, X, D, Y, Z, aa, i, ab, E, ac, ad int32
	var ae, j, af, ag, ah, ai, k, aj, ak, al, am, l, an, ao, ap, aq int32
	var n, ar, as, at, au, o, av, aw, ax, ay, p, az, aA, aB, aC, q int32
	var aD, aE, aF, aG, r, aH, aI, aJ, aK, s, aL, aM, aN, aO, t, aP int32
	var aQ, aR, aS, u, aT, aU, aV, aW, v, aX, aY, aZ, a0, w, a1, a2 int32
	var a3, a4, x, a5, a6, a7, a8, y, a9, ba, bb, bc, z, bd, be, e int32
	var f, g, bf, bg, bh, bi, bj, bk, F, bl, bm, bn int32
	A = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	C = A
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	d = A
f:
	V = m.G1
	if V == 0 {
		goto g
	}
	h = C
h:
	X = m.G1
	D = 0
	if base.B2i32(X == D)|base.B2i32(d == D) != 0 {
		goto i
	}
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	i = h
l:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(d == 1) != 0 {
		goto m
	}
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
	j = i
p:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
r:
	ah = m.G1
	if ah == 0 {
		goto s
	}
	k = j
t:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
v:
	al = m.G1
	if al == 0 {
		goto w
	}
	l = k
x:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
z:
	ap = m.G1
	if ap == 0 {
		goto A
	}
	n = l
B:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(d == 5) != 0 {
		goto C
	}
D:
	at = m.G1
	if at == 0 {
		goto E
	}
	o = n
F:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(d == 6) != 0 {
		goto G
	}
H:
	ax = m.G1
	if ax == 0 {
		goto I
	}
	p = o
J:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(d == 7) != 0 {
		goto K
	}
L:
	aB = m.G1
	if aB == 0 {
		goto M
	}
	q = p
N:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(d == 8) != 0 {
		goto O
	}
P:
	aF = m.G1
	if aF == 0 {
		goto Q
	}
	r = q
R:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 9) != 0 {
		goto S
	}
T:
	aJ = m.G1
	if aJ == 0 {
		goto U
	}
	s = r
V:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(d == 10) != 0 {
		goto W
	}
X:
	aN = m.G1
	if aN == 0 {
		goto Y
	}
	t = s
Z:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(d == 11) != 0 {
		goto aa
	}
ab:
	aR = m.G1
	if aR == 0 {
		goto ac
	}
	u = t
ad:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(d == 12) != 0 {
		goto ae
	}
af:
	aV = m.G1
	if aV == 0 {
		goto ag
	}
	v = u
ah:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(d == 13) != 0 {
		goto ai
	}
aj:
	aZ = m.G1
	if aZ == 0 {
		goto ak
	}
	w = v
al:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(d == 14) != 0 {
		goto am
	}
an:
	a3 = m.G1
	if a3 == 0 {
		goto ao
	}
	x = w
ap:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 15) != 0 {
		goto aq
	}
ar:
	a7 = m.G1
	if a7 == 0 {
		goto as
	}
	y = x
at:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 16) != 0 {
		goto au
	}
av:
	bb = m.G1
	if bb == 0 {
		goto aw
	}
	z = c
ax:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(d == 17) != 0 {
		goto ay
	}
b:
	m.StepsLeft = b
	return
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 8
	K = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = L
	C = N
	goto d
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = g
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = f
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 8
	m.StepsLeft = b
	return
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	d = U
	goto f
g:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	h = W
	goto h
i:
	m.StepsLeft = b - 1
	Fn4514(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		e = c
		f = h
		g = 0
		goto a
	}
	goto j
k:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = aa
	goto l
m:
	m.StepsLeft = b - 1
	Fn4514(m, i)
	a = m.M
	b = m.StepsLeft
	E = 1
	ac = m.G1
	if ac == E {
		e = c
		f = i
		g = E
		goto a
	}
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = ae
	goto p
q:
	m.StepsLeft = b - 1
	Fn4514(m, j)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		e = c
		f = j
		g = 2
		goto a
	}
	goto r
s:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = ai
	goto t
u:
	m.StepsLeft = b - 1
	Fn4514(m, k)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		e = c
		f = k
		g = 3
		goto a
	}
	goto v
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = am
	goto x
y:
	m.StepsLeft = b - 1
	Fn4514(m, l)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		e = c
		f = l
		g = 4
		goto a
	}
	goto z
A:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = aq
	goto B
C:
	m.StepsLeft = b - 1
	Fn4514(m, n)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		e = c
		f = n
		g = 5
		goto a
	}
	goto D
E:
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = au
	goto F
G:
	m.StepsLeft = b - 1
	Fn4514(m, o)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		e = c
		f = o
		g = 6
		goto a
	}
	goto H
I:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+36))
	p = ay
	goto J
K:
	m.StepsLeft = b - 1
	Fn4514(m, p)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		e = c
		f = p
		g = 7
		goto a
	}
	goto L
M:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = aC
	goto N
O:
	m.StepsLeft = b - 1
	Fn4514(m, q)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		e = c
		f = q
		g = 8
		goto a
	}
	goto P
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r = aG
	goto R
S:
	m.StepsLeft = b - 1
	Fn4514(m, r)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		e = c
		f = r
		g = 9
		goto a
	}
	goto T
U:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	s = aK
	goto V
W:
	m.StepsLeft = b - 1
	Fn4514(m, s)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		e = c
		f = s
		g = 10
		goto a
	}
	goto X
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	t = aO
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4514(m, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		e = c
		f = t
		g = 11
		goto a
	}
	goto ab
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	u = aS
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4514(m, u)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		e = c
		f = u
		g = 12
		goto a
	}
	goto af
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	v = aW
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4514(m, v)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		e = c
		f = v
		g = 13
		goto a
	}
	goto aj
ak:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	w = a0
	goto al
am:
	m.StepsLeft = b - 1
	Fn4514(m, w)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		e = c
		f = w
		g = 14
		goto a
	}
	goto an
ao:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	x = a4
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4514(m, x)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		e = c
		f = x
		g = 15
		goto a
	}
	goto ar
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	y = a8
	goto at
au:
	m.StepsLeft = b - 1
	Fn4514(m, y)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		e = c
		f = y
		g = 16
		goto a
	}
	goto av
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+108))
	z = bc
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4514(m, z)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		e = z
		f = y
		g = 17
		goto a
	}
	goto b
	goto b
}
func Fn3114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Z, aa, ab, ac, ad, t, ae, af, ag, d, g, D, ah, ai, aj int32
	var ak, al, am, an, i, ao, ap, E, u, h, aq, ar, F, G, H, v int32
	var as, I, at, au, J, av, aw, K, L, ax, e, w, N, ay, az, f int32
	var aA, c, aB, x, j, O, aC, P, Q, R, k, l, aD, y, S, aE int32
	var T, U, n, o, aF, z, V, aG, W, p, q, aH, A, X, aI, Y int32
	var r, aJ, aK, aL, B, aM, aN, aO, aP, aQ, aR, C, aS, aT, aU int32
	s = 0
	Z = m.G1
	if Z == 2 {
		goto f
	}
	d = l0
	g = l1
	D = s
g:
	ah = m.G1
	if ah == 2 {
		goto h
	}
	i = s
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	u = s
	h = D
k:
	aq = m.G1
	ar = m.G1
	if ar != 0 {
		goto l
	}
	if u != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&2048 != 0 {
		goto a
	}
	G = base.B2i32(F&16415 != 16389)
m:
	if G != 0 {
		goto n
	}
	H = 1
o:
	v = 0
	as = m.G1
	if base.B2i32(as == v)|base.B2i32(i == v) != 0 {
		goto p
	}
	I = v
q:
	if I != 0 {
		goto r
	}
s:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
a:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	aL = m.G1
	if aL == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = ae
	g = ag
	D = af
	goto g
b:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = B
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 12
	m.StepsLeft = b
	return 0
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	i = an
	goto i
j:
	ap = m.G0
	E = ap - 16
	m.G0 = E
	u = base.B2i32(d == 0)
	h = E
	goto k
l:
	G = u
	goto m
n:
	H = aq
	goto o
p:
	I = H
	goto q
r:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		B = 0
		goto b
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn3058(m, d)
	a = m.M
	b = m.StepsLeft
	J = 1
	av = m.G1
	if av == J {
		B = J
		goto b
	}
	goto u
v:
	if g == 0 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = K & 8192
	if L != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+12)))
	e = ax
B:
	w = 2
	if e < w {
		r = w
		goto c
	}
	if g < 0 {
		goto C
	}
	az = base.I32_rem_u_s(g, e)
	f = az
D:
	if f <= 0 {
		r = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	if L != 0 {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+20)))
	c = aA
F:
	if f == 1 {
		goto G
	}
	j = e - 1
	if f == j {
		goto H
	}
	if uint32(j) <= uint32(f) {
		goto e
	}
	Q = 2
	R = f<<(uint(Q)%32) + c
	if uint32(j<<(uint(Q)%32)+c) <= uint32(R) {
		goto e
	}
	k = R
	l = e<<2 + c - 8
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	y = 4
	S = l + y
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	*(*int32)(unsafe.Add(a, uint32(S))) = aD
	T = k + y
	if uint32(T) < uint32(l) {
		k = T
		l = l - y
		goto I
	}
e:
	U = f<<2 + c
	if uint32(c) < uint32(U-4) {
		goto J
	}
K:
	if uint32(j<<2+c) <= uint32(c) {
		goto d
	}
	p = c
	q = e<<2 + c - 8
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	A = 4
	X = q + A
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	*(*int32)(unsafe.Add(a, uint32(X))) = aH
	Y = p + A
	if uint32(Y) < uint32(q) {
		p = Y
		q = q - A
		goto L
	}
d:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	r = d
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return r
z:
	r = 2
	goto c
A:
	e = int32(uint32(K)>>15) & 127
	goto B
C:
	N = -1
	ay = base.I32_rem_u_s(g^N, e)
	f = e + (ay ^ N)
	goto D
E:
	c = d + 12
	goto F
G:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	x = e<<2 - 4
	if x != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c+x))) = aB
	goto d
M:
	base.MemoryCopy(m, c, c+4, x)
	goto N
H:
	O = 2
	aC = *(*int32)(unsafe.Add(a, uint32(e<<(uint(O)%32)+c-4)))
	P = f << (uint(O) % 32)
	if P != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	goto d
O:
	base.MemoryCopy(m, c+4, c, P)
	goto P
J:
	n = U - 8
	o = c
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	z = 4
	V = n + z
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
	W = o + z
	if uint32(W) < uint32(n) {
		n = n - z
		o = W
		goto Q
	}
	goto K
w:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		B = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3519(m *base.Module, l0 int32) int32 {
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
		s = 18725124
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
	aA = 18726620
aj:
	s = aA
	goto c
ah:
	s = 18725120
	goto c
ag:
	s = 18725116
	goto c
ai:
	aA = 18725052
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
	b0 = Fn3269(m, D)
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
	b4 = Fn3308(m, E)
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
	cp = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	af = co
	aV = cq
	aW = cp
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
	aX = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aX
	cA = *(*int32)(unsafe.Add(a, _consts[38]))
	J = aX
	K = cA
	ai = ah
	aw = eh
	goto aF
aG:
	m.StepsLeft = b - 1
	cC = Fn4462(m, J, K, 4, 20)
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
	Fn8431(m, l)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	f = c1
	a5 = c2
	a6 = c3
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
	dc = *(*int32)(unsafe.Add(a, uint32(u)))
	dd = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ao = dc
	P = dd
	goto aT
n:
	switch f {
	case 0:
		u = 18725124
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
	a7 = 18726620
a4:
	u = a7
	goto f
a2:
	u = 18725120
	goto f
a1:
	u = 18725116
	goto f
a3:
	a7 = 18725052
	goto a4
aU:
	m.StepsLeft = b - 1
	df = Fn5937(m, P)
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
	dk = Fn6870(m, ao, ap, Q)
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
	dz = Fn3495(m, R)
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
	dD = Fn8625(m, q, 133, bf, bf)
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
	dH = Fn3491(m, o, c, n)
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
	dN = Fn3491(m, o, c, w)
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
	dU = Fn3491(m, o, c, x)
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
	d1 = Fn3497(m, X, V)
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
	d4 = Fn3491(m, o, W, Y)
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
func Fn3905(m *base.Module, l0 int32, l1 int32) int32 {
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
	a5 = Fn6070(m, c, d)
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
	ap = base.B2i32(G == 17966772)
	if G == 17966772 {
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
	Fn4019(m, f, 17966772)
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
	if T == 17966772 {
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
	Fn4019(m, y, 17966772)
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
	Fn4467(m, c, h)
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
	Fn4020(m, z, 16844986)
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
	bv = *(*int32)(unsafe.Add(a, _consts[17]))
	ab = bv
	goto u
v:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16844954, 0)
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
	Fn4020(m, A, 16844986)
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
	bD = *(*int32)(unsafe.Add(a, _consts[17]))
	aj = bD
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, aj, 16844974, 0)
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
func Fn4130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bs = *(*int32)(unsafe.Add(a, _consts[39]))
	L = bs
	goto x
y:
	m.StepsLeft = b - 1
	bu = Fn6075(m, d, L)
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
	by = *(*int32)(unsafe.Add(a, _consts[41]))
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
	bP = Fn8485(m, O, ae, 2)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[40]))
	P = b4
	goto J
K:
	m.StepsLeft = b - 1
	b6 = Fn6075(m, i, P)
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
	ca = *(*int32)(unsafe.Add(a, _consts[42]))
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
	cr = Fn8485(m, R, ag, 2)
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
	cF = *(*int32)(unsafe.Add(a, _consts[40]))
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
		F = 18725124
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
	aP = 18726620
aZ:
	F = aP
	goto c
aX:
	F = 18725120
	goto c
aW:
	F = 18725116
	goto c
aY:
	aP = 18725052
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
	Fn3993(m, aj, 16899645, aU)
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
	dg = *(*int32)(unsafe.Add(a, _consts[43]))
	A = 3
	U = dg
	goto Z
aa:
	m.StepsLeft = b - 1
	di = Fn6075(m, y, U)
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
		dl = *(*int32)(unsafe.Add(a, _consts[42]))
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
	dC = Fn8485(m, X, am, 2)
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
	dS = Fn5901(m, an)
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
func Fn4154(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bb, bc, bd, be, bf, q, bg, bh, bi, bj, bk, bl, bm, d, c int32
	var at, G, au, z, r, bn, bo, bp, bq, br, bs, bt, e, bu, bv, av int32
	var bw, af, s, bx, aw, ag, by, ax, ah, bz, bA, bB, bC, bD, ay, bE int32
	var bF, az, aA, bG, bH, bI, bJ, bK, bL, bM, aB, bN, bO, aC, bP, H int32
	var I, bQ, bR, aD, J, bS, aE, bT, bU, aF, ai, bV, bW, bX, bY, bZ int32
	var b0, b1, aG, b2, b3, b4, aH, b5, f, b6, b7, b8, b9, aI, x, K int32
	var ca, aj, cb, L, A, B, cc, cd, aJ, ce, N, cf, aK, cg, aL, aM int32
	var y, O, P, Q, ch, aN, aO, aP, aQ, ak, g, h, R, ci, aR, S int32
	var T, cj, aS, ck, cl, cm, cn, aT, U, t, co, cp, cq, aU, cr, C int32
	var D, cs, aV, ct, cu, cv, al, cw, V, cx, cy, cz, cA, cB, cC, aW int32
	var cD, cE, W, am, cF, cG, cH, cI, cJ, cK, cL, cM, aX, cN, cO, aY int32
	var cP, cQ, cR, cS, cT, cU, cV, aZ, cW, cX, cY, a0, cZ, E, c0, c1 int32
	var X, a1, c2, c3, c4, Y, a2, c5, c6, Z, c7, aa, c8, c9, da, db int32
	var dc, ab, dd, de, df, dg, u, a3, a4, a5, dh, di, dj, dk, dl, dm int32
	var dn, a6, do, dp, an, a7, F, dq, dr, ao, ac, ap, aq, ds, a8, dt int32
	var du, ad, dv, a9, dw, dx, ar, dy, dz, dA, dB, dC, dD, ae, dE, dF int32
	var dG, ba, dH, as, dI, dJ, dK, dL, i, j, k, l, n, o, p, dM int32
	var dN, dO, dP, dQ, dR, v, dS, dT, dU int32
	w = 0
	bb = m.G1
	if bb == 2 {
		goto l
	}
	d = l0
	c = l1
	at = w
	G = w
	au = w
	z = w
	r = w
m:
	bn = m.G1
	if bn == 2 {
		goto n
	}
	e = w
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	af = at
	s = au
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	ag = af
s:
	by = m.G1
	ax = 0
	if base.B2i32(by == ax)|base.B2i32(e == ax) != 0 {
		goto t
	}
	f = G
u:
	b6 = m.G1
	if b6 == 0 {
		goto v
	}
	x = ag
	K = z
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	L = f
	A = K
	B = r
y:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	N = L
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	aL = x
	aM = N
C:
	y = aL
	O = aM
	P = A
	Q = B
c:
	ch = m.G1
	if ch != 0 {
		goto D
	}
	aN = c + 16
	if y != 0 {
		goto E
	}
	aO = aN
F:
	aP = aN
	aQ = aO
G:
	ak = aP
	g = P
	h = Q
	R = aQ
d:
	ci = m.G1
	if ci == 0 {
		goto H
	}
	S = R
	T = ak
I:
	cj = m.G1
	if T != 0 {
		goto J
	}
	aS = 1
K:
	if aS != 0 {
		goto L
	}
M:
	cm = m.G1
	if cm == 0 {
		goto N
	}
	U = S
	t = T
O:
	co = m.G1
	if co == 0 {
		goto P
	}
	C = c
	D = U
Q:
	cs = m.G1
	if D != 0 {
		goto R
	}
	aV = 1
S:
	if aV != 0 {
		goto T
	}
	V = D
U:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	E = C
W:
	c0 = m.G1
	c1 = m.G1
	if c1 != 0 {
		goto X
	}
	X = base.B2i32(E == 2)
Y:
	if X != 0 {
		goto Z
	}
	a1 = 1
aa:
	if a1 != 0 {
		goto ab
	}
ac:
	c4 = m.G1
	if c4 == 0 {
		goto ad
	}
	Y = E
	a2 = X
ae:
	c5 = m.G1
	if c5 == 0 {
		goto af
	}
	Z = a2
ag:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
	as = d
ai:
	dI = m.G1
	if dI == 0 {
		goto aj
	}
ak:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 7) != 0 {
		goto al
	}
am:
	dL = m.G1
	if dL == 0 {
		goto an
	}
	m.StepsLeft = b
	return
l:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 28
	bf = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = bg
	c = bm
	at = bh
	G = bi
	au = bj
	z = bk
	r = bl
	goto m
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = p
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 28
	m.StepsLeft = b
	return
n:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	e = bt
	goto o
p:
	bv = m.G0
	av = bv - 16
	m.G0 = av
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	af = base.B2i32(bw&1 == 0)
	s = av
	goto q
r:
	if af == 0 {
		goto ao
	}
ap:
	ak = G
	g = z
	h = r
	R = c + 16
	goto d
aq:
	ag = aw
	goto s
ao:
	aw = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aw != 0 {
		goto aq
	}
	goto ap
t:
	ah = 0
	bz = m.G1
	if bz == 2 {
		goto ar
	}
	az = ah
	aA = ah
as:
	bG = m.G1
	if bG == 2 {
		goto at
	}
	aB = ah
au:
	bN = m.G1
	if bN == 0 {
		goto av
	}
	H = az
	I = aA
aw:
	bQ = m.G1
	if bQ == 0 {
		goto ax
	}
	J = H
ay:
	bS = m.G1
	aE = 0
	if base.B2i32(bS == aE)|base.B2i32(aB == aE) != 0 {
		goto az
	}
	aF = J
aA:
	ai = aF
e:
	bV = m.G1
	if bV == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b5 = m.G1
	if b5 == 1 {
		i = d
		j = c
		k = ag
		l = G
		n = z
		o = r
		p = 0
		goto a
	}
	f = aH
	goto u
ar:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(ay)))
	bF = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = bE
	aA = bF
	goto as
aC:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = J
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = I
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 8
	aH = 0
	goto f
at:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aB = bM
	goto au
av:
	bO = m.G0
	aC = bO - 16
	m.G0 = aC
	bP = *(*int32)(unsafe.Add(a, _consts[44]))
	H = bP
	I = aC
	goto aw
ax:
	if H == 0 {
		goto aD
	}
	bR = *(*int32)(unsafe.Add(a, _consts[45]))
	if bR == 0 {
		ai = H
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aD
	J = aD
	goto ay
aD:
	ai = 18709248
	goto e
az:
	m.StepsLeft = b - 1
	bT = Fn8865(m, J)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aC
	}
	aF = bT
	goto aA
aB:
	m.G0 = I + 16
	aH = ai
	goto f
v:
	if f == 0 {
		goto g
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if b7 != 0 {
		goto g
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if b8 == 0 {
		ak = f
		g = z
		h = r
		R = c + 16
		goto d
	}
g:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aI = 0
	x = aI
	K = base.B2i32(b9&1 == aI)
	goto w
x:
	if K != 0 {
		y = x
		O = f
		P = K
		Q = r
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aj == 0 {
		y = x
		O = f
		P = aj
		Q = r
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	L = cb
	A = aj
	B = s + 12
	goto y
z:
	m.StepsLeft = b - 1
	cd = Fn7464(m, A, L, B)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	ce = m.G1
	if ce == aJ {
		i = d
		j = c
		k = x
		l = L
		n = A
		o = B
		p = aJ
		goto a
	}
	N = cd
	goto A
B:
	aK = base.B2i32(N == 0)
	if N == 0 {
		y = x
		O = aK
		P = A
		Q = B
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aL = cg
	aM = aK
	goto C
D:
	aP = O
	aQ = y
	goto G
E:
	aO = y
	goto F
H:
	aR = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = aR
	T = base.B2i32(aR == 0)
	goto I
J:
	aS = cj
	goto K
L:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 2) != 0 {
		goto aE
	}
aF:
	goto M
aE:
	m.StepsLeft = b - 1
	Fn4154(m, d, S)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		i = d
		j = c
		k = S
		l = T
		n = g
		o = h
		p = 2
		goto a
	}
	goto aF
N:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = cn & 31
	U = aT
	t = base.B2i32(aT == 3)
	goto O
P:
	if t == 0 {
		goto aG
	}
	aU = c
aH:
	cr = *(*int32)(unsafe.Add(a, _consts[46]))
	C = aU
	D = cr
	goto Q
aG:
	cp = base.B2i32(U != 28)
	if U != 28 {
		Y = c
		a2 = cp
		goto ae
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aU = cq
	goto aH
R:
	aV = cs
	goto S
T:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 3) != 0 {
		goto aI
	}
	al = D
aJ:
	cw = m.G1
	if cw == 0 {
		goto aK
	}
aL:
	V = al
	goto U
aI:
	m.StepsLeft = b - 1
	cu = Fn7939(m, 16912519, 15)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = d
		j = C
		k = D
		l = t
		n = g
		o = h
		p = 3
		goto a
	}
	al = cu
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, _consts[46])) = al
	goto aL
V:
	cy = m.G1
	if cy == 2 {
		goto aM
	}
	W = C
	am = V
aN:
	cF = m.G1
	cG = m.G1
	if cG == 2 {
		goto aO
	}
	aX = 0
aP:
	if base.B2i32(cF == 0)|base.B2i32(aX == 0) != 0 {
		goto aQ
	}
	aY = W
aR:
	cP = m.G1
	if cP == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cZ = m.G1
	if cZ == 1 {
		i = d
		j = C
		k = V
		l = t
		n = g
		o = h
		p = 4
		goto a
	}
	E = a0
	goto W
aM:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aW)))
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	W = cD
	am = cE
	goto aN
aT:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = W
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = am
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	a0 = 0
	goto h
aO:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aX = cM
	goto aP
aQ:
	m.StepsLeft = b - 1
	cN = Fn8485(m, W, am, 2)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aT
	}
	aY = cN
	goto aR
aS:
	a0 = aY
	goto h
X:
	X = V
	goto Y
Z:
	a1 = c0
	goto aa
ab:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 5) != 0 {
		goto aU
	}
aV:
	goto ac
aU:
	m.StepsLeft = b - 1
	Fn4734(m, E, 2290, d)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		i = d
		j = E
		k = X
		l = t
		n = g
		o = h
		p = 5
		goto a
	}
	goto aV
ad:
	m.G0 = s + 16
	m.StepsLeft = b
	return
af:
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = c6
	goto ag
ah:
	aa = 0
	c8 = m.G1
	if c8 == 2 {
		goto aW
	}
	u = Y
	a3 = aa
	a4 = aa
	a5 = aa
aX:
	dh = m.G1
	if dh == 2 {
		goto aY
	}
	a6 = aa
aZ:
	do = m.G1
	if do == 0 {
		goto a0
	}
	ao = u
	ac = a3
	ap = a4
	aq = a5
a1:
	ds = m.G1
	a8 = 0
	if base.B2i32(ds == a8)|base.B2i32(a6 == a8) != 0 {
		goto a2
	}
	ad = ac
a3:
	dv = m.G1
	if dv == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		i = d
		j = Y
		k = Z
		l = t
		n = g
		o = h
		p = 6
		goto a
	}
	as = ba
	goto ai
aW:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(ab)))
	de = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	df = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	u = dd
	a3 = de
	a4 = dg
	a5 = df
	goto aX
a5:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ao
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ap
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	ba = 0
	goto i
aY:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	a6 = dn
	goto aZ
a0:
	dp = m.G0
	an = dp - 16
	m.G0 = an
	if u == 0 {
		goto j
	}
	if u&3 != 0 {
		goto j
	}
	F = u + 4
b:
	dq = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	dr = Fn6056(m, dq)
	a = m.M
	b = m.StepsLeft
	ao = 0
	ac = dr
	ap = an + 15
	aq = an
	goto a1
j:
	switch u {
	case 0:
		F = 18725124
		goto b
	default:
	case 2:
		goto a6
	case 6:
		goto a7
	}
	if u&1 != 0 {
		goto a8
	}
	a7 = 18726620
a9:
	F = a7
	goto b
a7:
	F = 18725120
	goto b
a6:
	F = 18725116
	goto b
a8:
	a7 = 18725052
	goto a9
a2:
	m.StepsLeft = b - 1
	dt = Fn8430(m, ac, ap, 4644)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto a5
	}
	ad = dt
	goto a3
a4:
	if ad == 2 {
		ar = ao
		goto k
	}
	a9 = ad + 16
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if dw&32 == 0 {
		ar = a9
		goto k
	}
	dx = *(*int32)(unsafe.Add(a, uint32(a9)))
	ar = dx
k:
	m.G0 = aq + 16
	ba = ar
	goto i
aj:
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16967680, s)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = as
		j = Y
		k = Z
		l = t
		n = g
		o = h
		p = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aJ, aK, aL, aM, aN, c, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var i, d, A, ad, B, ae, C, af, S, aX, aY, aZ, a0, a1, a2, a3 int32
	var f, a4, ag, T, a5, D, x, E, a6, ah, a7, ai, a8, a9, U, ba int32
	var g, bb, bc, F, bd, aj, be, bf, ak, bg, V, bh, j, bi, J, bj int32
	var al, am, K, y, G, an, ao, bk, ap, z, L, bl, aq, W, X, Y int32
	var bm, bn, bo, k, bp, l, bq, br, N, bs, bt, bu, O, bv, ar, Z int32
	var as, at, bw, au, av, aw, H, ax, n, ay, bx, by, P, Q, bz, bA int32
	var bB, az, bC, bD, R, I, bE, bF, bG, aa, bH, aA, ab, aB, aC, bI int32
	var bJ, ac, aD, aE, aF, aG, aH, bK, aI, bL, bM, o, p, q, r, s int32
	var t, u, v, w, bN, bO, bP, bQ, bR, bS, e, bT, bU, bV int32
	h = 0
	aJ = m.G1
	if aJ == 2 {
		goto c
	}
	i = l0
	d = l1
	A = l2
	ad = h
	B = h
	ae = h
	C = h
	af = h
	S = h
d:
	aX = m.G1
	if aX == 2 {
		goto e
	}
	f = h
f:
	a4 = m.G1
	if a4 == 0 {
		goto g
	}
	D = ad
	x = ae
	E = af
h:
	a6 = m.G1
	if E != 0 {
		goto i
	}
	ah = 1
j:
	if ah != 0 {
		goto k
	}
	g = E
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	F = S
n:
	bd = m.G1
	if F != 0 {
		goto o
	}
	aj = 1
p:
	if aj != 0 {
		goto q
	}
	j = F
r:
	bi = m.G1
	if bi != 0 {
		goto s
	}
	J = base.B2i32(i <= 0)
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	al = J
	am = D
v:
	K = i
	y = al
	G = am
	an = B
	ao = C
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = m.G1
	if bk == 0 {
		goto x
	}
	z = an
	L = ao
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	Y = L
A:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	bo = m.G1
	if bo == 0 {
		goto D
	}
	k = Y
E:
	bp = m.G1
	if bp != 0 {
		goto F
	}
	l = base.B2i32(k&8192 == 0)
G:
	bq = m.G1
	if bq == 0 {
		goto H
	}
	N = K
I:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	bu = m.G1
	if bu == 0 {
		goto L
	}
	O = N
M:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	as = y
	at = G
O:
	bw = m.G1
	if bw == 0 {
		goto P
	}
	av = d
	aw = as
Q:
	H = O
	ax = av
	n = aw
	ay = at
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = m.G1
	if bx == 0 {
		goto S
	}
	P = ax
	Q = ay
T:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
	az = P
V:
	bC = m.G1
	if bC == 0 {
		goto W
	}
	R = az
	I = Q
X:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	aa = R
Z:
	bH = m.G1
	if bH == 0 {
		goto aa
	}
	aB = H
	aC = n
ab:
	bI = m.G1
	if bI == 0 {
		goto ac
	}
	ac = aB
	aD = aa
	aE = aC
	aF = I
	aG = l
	aH = k
ad:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 36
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
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = aO
	d = aW
	A = aP
	ad = aQ
	B = aR
	ae = aS
	C = aT
	af = aU
	S = aV
	goto d
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = w
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 36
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
	f = a3
	goto f
g:
	ag = m.G0
	T = ag - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = A
	a5 = *(*int32)(unsafe.Add(a, _consts[47]))
	D = ag
	x = T
	E = a5
	goto h
i:
	ah = a6
	goto j
k:
	a7 = m.G1
	ai = 0
	if base.B2i32(a7 == ai)|base.B2i32(f == ai) != 0 {
		goto ah
	}
	U = E
ai:
	ba = m.G1
	if ba == 0 {
		goto aj
	}
ak:
	g = U
	goto l
ah:
	m.StepsLeft = b - 1
	a8 = Fn7939(m, 16797546, 13)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		o = i
		p = d
		q = A
		r = D
		s = B
		t = C
		u = E
		v = S
		w = 0
		goto a
	}
	U = a8
	goto ai
aj:
	*(*int32)(unsafe.Add(a, _consts[47])) = U
	goto ak
m:
	bc = *(*int32)(unsafe.Add(a, _consts[48]))
	F = bc
	goto n
o:
	aj = bd
	goto p
q:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 1) != 0 {
		goto al
	}
	V = F
am:
	bh = m.G1
	if bh == 0 {
		goto an
	}
ao:
	j = V
	goto r
al:
	m.StepsLeft = b - 1
	bf = Fn7939(m, 16902785, 8)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bg = m.G1
	if bg == ak {
		o = i
		p = d
		q = A
		r = D
		s = B
		t = C
		u = g
		v = F
		w = ak
		goto a
	}
	V = bf
	goto am
an:
	*(*int32)(unsafe.Add(a, _consts[48])) = V
	goto ao
s:
	J = A
	goto t
u:
	if J != 0 {
		ac = i
		aD = d
		aE = J
		aF = D
		aG = B
		aH = C
		goto ad
	}
	al = d
	am = i
	goto v
x:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ap
	L = base.B2i32(ap == 0)
	goto y
z:
	if L != 0 {
		X = L
		goto b
	}
	aq = z & 3
	if aq != 0 {
		X = aq
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if W&31 == 3 {
		k = W
		goto E
	}
	X = W
b:
	Y = X
	goto A
B:
	m.StepsLeft = b - 1
	Fn3996(m, z, 3)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		o = K
		p = d
		q = y
		r = G
		s = z
		t = Y
		u = g
		v = j
		w = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	l = z
	goto G
H:
	if l != 0 {
		O = K
		goto M
	}
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	N = br
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, N, 16793044, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		o = N
		p = d
		q = y
		r = G
		s = l
		t = k
		u = g
		v = j
		w = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ar = y + 4
	Z = G - 1
	if Z != 0 {
		K = O
		y = ar
		G = Z
		an = l
		ao = k
		goto w
	}
	as = ar
	at = Z
	goto O
P:
	au = O<<2 + d
	av = au
	aw = au - 4
	goto Q
S:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	P = by
	Q = x + 12
	goto T
U:
	m.StepsLeft = b - 1
	bA = Fn8686(m, P, g, Q)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		o = H
		p = P
		q = n
		r = Q
		s = l
		t = k
		u = g
		v = j
		w = 4
		goto a
	}
	az = bA
	goto V
W:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	R = bD
	I = x + 12
	goto X
Y:
	m.StepsLeft = b - 1
	bF = Fn8686(m, R, j, I)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		o = H
		p = R
		q = n
		r = I
		s = l
		t = k
		u = g
		v = j
		w = 5
		goto a
	}
	aa = bF
	goto Z
aa:
	aA = n - 4
	ab = H - 1
	if ab != 0 {
		H = ab
		ax = aa
		n = aA
		ay = I
		goto R
	}
	aB = ab
	aC = aA
	goto ab
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.G0 = x + 16
	m.StepsLeft = b
	return bJ
ae:
	aI = 1
	m.StepsLeft = b - 1
	Fn8601(m, ac, aI, -1)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == aI {
		o = ac
		p = aD
		q = aE
		r = aF
		s = aG
		t = aH
		u = g
		v = j
		w = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bc, bd, be, bf, bg, e, bh, bi, bj, bk, bl, bm, bn, n, c int32
	var f, aw, ax, ay, E, bo, bp, bq, br, bs, bt, bu, o, bv, bw, az int32
	var aA, bx, F, r, p, by, bz, G, bA, aB, g, bB, bC, bD, bE, bF int32
	var h, bG, bH, bI, bJ, bK, bL, bM, i, aC, aD, aE, aF, aG, aH, bN int32
	var bO, bP, bQ, bR, bS, bT, aI, bU, bV, aJ, bW, aK, H, X, Y, Z int32
	var aa, ab, bX, aL, bY, bZ, s, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var j, b9, ca, cb, aM, cc, k, cd, aN, ce, ac, t, u, cf, cg, aO int32
	var ch, ci, cj, aP, ck, cl, cm, I, J, K, cn, co, cp, cq, cr, cs int32
	var v, ct, cu, cv, cw, cx, ad, aQ, ae, af, ag, cy, cz, cA, cB, cC int32
	var cD, cE, aR, cF, cG, q, ah, ai, cH, aS, aT, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, w, cQ, cR, cS, cT, cU, aU, aj, ak, al, am, cV, cW int32
	var cX, L, N, cY, O, cZ, c0, c1, c2, c3, P, c4, c5, c6, c7, Q int32
	var aV, aW, aX, c8, c9, da, db, dc, dd, de, an, df, dg, ao, R, S int32
	var ap, dh, aY, di, dj, T, dk, dl, aZ, a0, dm, dn, a1, do, a2, a3 int32
	var dp, a4, a5, dq, dr, ds, dt, du, dv, U, dw, dx, dy, a6, dz, aq int32
	var dA, V, dB, ar, x, dC, as, a7, dD, dE, at, a8, dF, dG, au, a9 int32
	var dH, dI, ba, W, dJ, av, bb, dK, dL, dM, y, z, A, B, C, D int32
	var dN, dO, dP, dQ, dR, dS, l, dT, dU, dV int32
	d = 0
	bc = m.G1
	if bc == 2 {
		goto i
	}
	n = l0
	c = l1
	f = l2
	aw = d
	ax = d
	ay = d
	E = d
j:
	bo = m.G1
	if bo == 2 {
		goto k
	}
	o = d
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	F = aw
	r = ax
	p = ay
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	G = F
p:
	bA = m.G1
	aB = 0
	if base.B2i32(bA == aB)|base.B2i32(o == aB) != 0 {
		goto q
	}
	k = r
r:
	cd = m.G1
	if cd == 0 {
		goto s
	}
	t = G
	u = E
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
v:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
b:
	ci = m.G1
	if ci == 0 {
		goto x
	}
	I = c
	J = f
	K = t
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
A:
	cU = m.G1
	if cU == 0 {
		goto B
	}
	aU = I
	aj = J
	ak = K
	al = k
	am = u
C:
	cV = m.G1
	if cV == 0 {
		goto D
	}
	L = aU
	N = aj
E:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
	aq = ak
G:
	dA = m.G1
	if dA == 0 {
		goto H
	}
I:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(o == 4) != 0 {
		goto J
	}
K:
	dM = m.G1
	if dM == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 28
	bg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = bh
	c = bn
	f = bi
	aw = bj
	ax = bk
	ay = bl
	E = bm
	goto j
a:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = D
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = C
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 28
	m.StepsLeft = b
	return 0
k:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	o = bu
	goto l
m:
	bw = m.G0
	az = bw - 16
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	F = aA
	r = bx & 15
	p = az
	goto n
o:
	if r != 0 {
		aU = c
		aj = f
		ak = F
		al = r
		am = E
		goto C
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F+12)))
	G = bz
	goto p
q:
	g = 0
	bB = m.G1
	if bB == 2 {
		goto M
	}
	i = G
	aC = g
	aD = g
	aE = g
	aF = g
	aG = g
	aH = g
N:
	bN = m.G1
	if bN == 2 {
		goto O
	}
	aI = g
P:
	bU = m.G1
	if bU == 0 {
		goto Q
	}
	H = aC
	X = aD
	Y = aE
	Z = aF
	aa = aG
	ab = aH
R:
	bX = m.G1
	aL = 0
	if base.B2i32(bX == aL)|base.B2i32(aI == aL) != 0 {
		goto S
	}
	s = H
T:
	b0 = m.G1
	if b0 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		y = c
		z = f
		A = G
		B = r
		C = E
		D = 0
		goto a
	}
	k = aM
	goto r
M:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 28
	bF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+24))
	i = bG
	aC = bH
	aD = bM
	aE = bI
	aF = bJ
	aG = bK
	aH = bL
	goto N
V:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = X
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 28
	aM = 0
	goto c
O:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aI = bT
	goto P
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	bW = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	H = aK & 2097152
	X = aK & 524288
	Y = bV
	Z = aJ & 7
	aa = int32(uint32(aJ)>>3) & 1
	ab = bW
	goto R
S:
	m.StepsLeft = b - 1
	bY = Fn8590(m, Y, Z, aa, ab, X, H)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto V
	}
	s = bY
	goto T
U:
	b1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if b1 != 2 {
		goto W
	}
X:
	aM = s
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b2 & -1048577
	goto X
s:
	aN = 4
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(ce+aN)))
	*(*int32)(unsafe.Add(a, uint32(k+aN))) = ac
	t = ac
	u = base.B2i32(ac == 0)
	goto t
u:
	if u != 0 {
		goto b
	}
	if t&3 != 0 {
		goto b
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn4467(m, k, t)
	a = m.M
	b = m.StepsLeft
	aO = 1
	ch = m.G1
	if ch == aO {
		y = c
		z = f
		A = t
		B = k
		C = u
		D = aO
		goto a
	}
	goto b
x:
	cj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aP = 8
	ck = *(*int32)(unsafe.Add(a, uint32(c+aP)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+aP)))
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	I = int32(uint32(cm)>>18) & 3
	J = cj
	K = cl
	goto y
z:
	co = m.G1
	if co == 2 {
		goto Y
	}
	ad = I
	aQ = d
	ae = K
	af = J
	ag = n
Z:
	cy = m.G1
	if cy == 2 {
		goto aa
	}
	aR = d
ab:
	cF = m.G1
	if cF == 0 {
		goto ac
	}
	ah = aQ
	ai = ae
ad:
	cH = m.G1
	aS = 0
	if base.B2i32(cH == aS)|base.B2i32(aR == aS) != 0 {
		goto ae
	}
af:
	cJ = m.G1
	if cJ == 0 {
		goto ag
	}
d:
	cT = m.G1
	if cT == 1 {
		y = I
		z = J
		A = K
		B = k
		C = u
		D = 2
		goto a
	}
	goto A
Y:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ad = cw
	aQ = cx
	ae = cv
	af = ct
	ag = cu
	goto Z
ah:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aT
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ah
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
	goto d
aa:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aR = cE
	goto ab
ac:
	cG = m.G0
	q = cG - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ae
	ah = q
	ai = q + 4
	goto ad
ae:
	aT = 0
	m.StepsLeft = b - 1
	Fn8683(m, af, ag, aT, ai, ad)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto ah
	}
	goto af
ag:
	m.G0 = ah + 16
	goto d
B:
	m.G0 = p + 16
	m.StepsLeft = b
	return 0
D:
	cW = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	cX = *(*int32)(unsafe.Add(a, _consts[17]))
	L = cX
	N = cW
	goto E
F:
	O = 0
	cZ = m.G1
	if cZ == 2 {
		goto ai
	}
	Q = N
	aV = O
	aW = O
	aX = O
aj:
	c8 = m.G1
	if c8 == 2 {
		goto ak
	}
	an = O
al:
	df = m.G1
	if df == 0 {
		goto am
	}
	R = aV
	S = aW
	ap = aX
an:
	dh = m.G1
	aY = 0
	if base.B2i32(dh == aY)|base.B2i32(an == aY) != 0 {
		goto ao
	}
	T = Q
ap:
	dk = m.G1
	dl = m.G1
	if dl != 0 {
		goto aq
	}
	aZ = base.B2i32(T == 2)
ar:
	if aZ != 0 {
		goto as
	}
	a0 = 1
at:
	if a0 != 0 {
		goto au
	}
	a3 = R
av:
	dp = m.G1
	if dp == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dz = m.G1
	if dz == 1 {
		y = L
		z = N
		A = ak
		B = al
		C = am
		D = 3
		goto a
	}
	aq = a6
	goto G
ai:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(P)))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = c4
	aV = c7
	aW = c5
	aX = c6
	goto aj
f:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = a5
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a4
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = R
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	a6 = 0
	goto e
ak:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	an = de
	goto al
am:
	dg = m.G0
	ao = dg - 16
	m.G0 = ao
	R = 2
	S = ao + 15
	ap = ao
	goto an
ao:
	m.StepsLeft = b - 1
	di = Fn8430(m, Q, S, 4644)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		a4 = Q
		a5 = 0
		goto f
	}
	T = di
	goto ap
aq:
	aZ = S
	goto ar
as:
	a0 = dk
	goto at
au:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(an == 1) != 0 {
		goto ax
	}
	a2 = R
ay:
	a3 = a2
	goto av
ax:
	m.StepsLeft = b - 1
	dn = Fn7560(m, T)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	do = m.G1
	if do == a1 {
		a4 = T
		a5 = a1
		goto f
	}
	a2 = dn
	goto ay
aw:
	m.G0 = ap + 16
	a6 = a3
	goto e
H:
	V = 0
	dB = m.G0
	ar = dB - 16
	if 174 < uint32(n) {
		goto az
	}
	x = n
aA:
	if x == 0 {
		av = V
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(dC) <= uint32(x) {
		av = V
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = as
	a7 = as + 20
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if dD&1 == 0 {
		goto aB
	}
	at = a7
aC:
	a8 = int32(uint32(x) >> 9)
	dF = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(dF) <= uint32(a8) {
		W = V
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = *(*int32)(unsafe.Add(a, uint32(dG+a8<<2)))
	if au == 0 {
		W = V
		goto h
	}
	a9 = au + 20
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(au+16))))
	if dH&1 != 0 {
		goto aD
	}
	dI = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = dI
aE:
	W = ba + x&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ar + 12
	if W == 0 {
		goto aF
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(W+4)))
	av = dJ
g:
	bb = av
aG:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	goto I
az:
	x = int32(uint32(n) >> 4)
	goto aA
aB:
	dE = *(*int32)(unsafe.Add(a, uint32(a7)))
	at = dE
	goto aC
aD:
	ba = a9
	goto aE
aF:
	bb = 0
	goto aG
J:
	m.StepsLeft = b - 1
	Fn3993(m, L, 16994889, p)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		y = L
		z = N
		A = aq
		B = al
		C = am
		D = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4194(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cb, cc, cd, ce, cf, A, cg, ch, ci, cj, aW, aX, B, aY, ck int32
	var cl, cm, cn, co, cp, cq, h, cr, aZ, a0, C, V, a1, cs, ct, a2 int32
	var W, D, c, X, cu, a3, cv, a4, cw, cx, cy, cz, cA, Y, cB, cC int32
	var cD, Z, a5, aa, cE, E, cF, cG, cH, cI, cJ, cK, cL, F, cM, a6 int32
	var cN, cO, p, cP, ab, a7, cQ, cR, a8, ac, G, cS, a9, f, H, ba int32
	var cT, ad, cU, ae, cV, bb, af, ag, bc, cW, q, cX, cY, I, cZ, i int32
	var ah, c0, c1, bd, c2, r, c3, ai, be, c4, c5, bf, J, bg, bh, aj int32
	var bi, bj, c6, j, bk, ak, c7, c8, al, c9, bl, am, an, bm, da, s int32
	var db, dc, K, dd, de, df, dg, dh, di, dj, bn, dk, dl, L, ao, dm int32
	var dn, do, dp, dq, dr, ds, ap, dt, bo, du, dv, aq, dw, bp, dx, dy int32
	var bq, br, dz, dA, dB, dC, dD, dE, bs, dF, dG, dH, dI, dJ, ar, as int32
	var at, au, dK, dL, dM, dN, dO, dP, av, dQ, dR, dS, bt, dT, t, dU int32
	var aw, dV, dW, dX, dY, dZ, k, d0, d1, d2, d3, d4, d5, ax, ay, az int32
	var N, bu, bv, d6, d7, d8, d9, ea, eb, ec, bw, ed, ee, aA, bx, aB int32
	var aC, ef, by, eg, eh, bz, ei, ej, ek, el, em, en, eo, l, ep, eq int32
	var er, bA, bB, es, aD, et, bC, eu, ev, O, ew, P, ex, bD, Q, ey int32
	var aE, n, bE, bF, bG, bH, aF, bI, bJ, bK, aG, bL, bM, ez, u, v int32
	var o, eA, bN, eB, eC, bO, aH, aI, bP, eD, eE, bQ, aJ, bR, bS, aK int32
	var w, eF, aL, eG, eH, eI, eJ, eK, R, eL, eM, eN, eO, S, aM, bT int32
	var bU, eP, eQ, eR, eS, eT, eU, eV, bV, eW, eX, eY, aN, aO, eZ, bW int32
	var e0, e1, bX, e2, e3, e4, e5, e6, e7, e8, T, e9, fa, fb, bY, fc int32
	var g, fd, aP, fe, ff, fg, fh, fi, bZ, fj, fk, d, b0, fl, fm, fn int32
	var fo, fp, fq, fr, aQ, fs, b1, b2, b3, aR, ft, fu, fv, aS, fw, b4 int32
	var fx, fy, aT, fz, fA, b5, fB, fC, b6, b7, fD, fE, fF, fG, fH, fI int32
	var b8, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, aU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, b9, f3, f4, f5, f6, f7, f8, f9, ca, ga int32
	var gb, gc, gd, ge, gf, gg, aV, gh, x, y, z, gi, gj, gk, gl, gm int32
	var gn, U, gp, gq, gr int32
	_ = fA
	e = 0
	cb = m.G1
	if cb == 2 {
		goto w
	}
	aW = e
	aX = e
	B = e
	aY = e
x:
	ck = m.G1
	if ck == 2 {
		goto y
	}
	h = e
z:
	cr = m.G1
	if cr == 0 {
		goto A
	}
	D = aW
	c = aX
	X = aY
B:
	cu = m.G1
	if c != 0 {
		goto C
	}
	a3 = 1
D:
	if a3 != 0 {
		goto E
	}
	bC = D
F:
	eu = m.G1
	if eu == 0 {
		goto G
	}
	aK = bC
	w = B
H:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	g = aK
J:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
L:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	gg = m.G1
	if gg == 0 {
		goto O
	}
P:
	aV = g
k:
	gh = m.G1
	if gh == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 16
	cf = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aW = cg
	aX = cj
	B = ch
	aY = ci
	goto x
a:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = z
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(U))) = x
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = X
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 16
	m.StepsLeft = b
	return 0
y:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	h = cq
	goto z
A:
	aZ = m.G0
	a0 = 4096
	C = aZ - a0
	m.G0 = C
	V = *(*int32)(unsafe.Add(a, _consts[51]))
	if C == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	cs = Fn9840(m, V)
	a = m.M
	b = m.StepsLeft
	if uint32(a0) < uint32(cs+1) {
		goto S
	}
	m.StepsLeft = b - 1
	ct = Fn9836(m, C, V)
	a = m.M
	b = m.StepsLeft
	a2 = ct
T:
	W = a2
l:
	D = aZ
	c = W
	X = C
	goto B
R:
	m.StepsLeft = b - 1
	a1 = Fn9838(m, V)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		a2 = a1
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 48
	W = 0
	goto l
S:
	*(*int32)(unsafe.Add(a, _consts[52])) = 68
	W = 0
	goto l
C:
	a3 = cu
	goto D
E:
	cv = m.G1
	a4 = 0
	if base.B2i32(cv == a4)|base.B2i32(h == a4) != 0 {
		goto U
	}
	t = D
V:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 1) != 0 {
		goto W
	}
	aD = t
X:
	et = m.G1
	if et == 0 {
		aV = aD
		goto k
	}
	bC = aD
	goto F
U:
	cw = m.G1
	if cw == 2 {
		goto Y
	}
	Z = 0
	a5 = e
	aa = e
Z:
	cE = m.G1
	if cE != 0 {
		goto aa
	}
	E = 200
ab:
	cF = m.G1
	if cF == 2 {
		goto ac
	}
	F = e
ad:
	cM = m.G1
	a6 = 0
	if base.B2i32(cM == a6)|base.B2i32(F == a6) != 0 {
		goto ae
	}
	p = Z
af:
	cP = m.G1
	if cP == 0 {
		goto ag
	}
	G = aa
ah:
	cS = m.G1
	if G != 0 {
		goto ai
	}
	a9 = 1
aj:
	if a9 != 0 {
		goto ak
	}
	aj = p
	bi = E
	bj = G
al:
	c6 = m.G1
	if c6 == 0 {
		bt = aj
		goto m
	}
	j = aj
	bk = bi
	ak = bj
am:
	c7 = m.G1
	if c7 == 0 {
		goto an
	}
ao:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(F == 2) != 0 {
		goto ap
	}
aq:
	dJ = m.G1
	if dJ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dT = m.G1
	if dT == 1 {
		x = D
		y = B
		z = 0
		goto a
	}
	t = bt
	goto V
Y:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(Y)))
	cC = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = cD
	a5 = cB
	aa = cC
	goto Z
g:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = au
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(av))) = as
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = at
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 12
	bt = 0
	goto m
aa:
	E = a5
	goto ab
ac:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	F = cL
	goto ad
ae:
	m.StepsLeft = b - 1
	cN = Fn4592(m, 200)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		ar = Z
		as = E
		at = aa
		au = 0
		goto g
	}
	p = cN
	goto af
ag:
	ab = *(*int32)(unsafe.Add(a, _consts[51]))
	if p == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	cQ = Fn9840(m, ab)
	a = m.M
	b = m.StepsLeft
	if 200 < uint32(cQ+1) {
		goto at
	}
	m.StepsLeft = b - 1
	cR = Fn9836(m, p, ab)
	a = m.M
	b = m.StepsLeft
	a8 = cR
au:
	ac = a8
n:
	G = ac
	goto ah
as:
	m.StepsLeft = b - 1
	a7 = Fn9838(m, ab)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		a8 = a7
		goto au
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 48
	ac = 0
	goto n
at:
	*(*int32)(unsafe.Add(a, _consts[52])) = 68
	ac = 0
	goto n
ai:
	a9 = cS
	goto aj
ak:
	f = p
	H = E
	ba = G
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto aw
	}
	i = H
	ah = ba
ax:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(F == 1) != 0 {
		goto ay
	}
	r = f
az:
	c3 = m.G1
	if c3 == 0 {
		goto aA
	}
	bh = ah
aB:
	aj = r
	bi = i
	bj = bh
	goto al
aw:
	ad = *(*int32)(unsafe.Add(a, _consts[52]))
	if ad != 68 {
		j = f
		bk = H
		ak = ad
		goto am
	}
	cU = m.G0
	ae = cU - 16
	m.G0 = ae
	if f == 0 {
		goto h
	}
	cV = *(*int32)(unsafe.Add(a, _consts[53]))
	if cV != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn9849(m, f)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = ae + 16
	i = H << 1
	ah = ad
	goto ax
aC:
	bb = *(*int32)(unsafe.Add(a, _consts[54]))
	if bb == 0 {
		goto aD
	}
	q = bb
aE:
	if q == 0 {
		I = q
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, _consts[55]))
	if cX != 0 {
		I = q
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn4538(m, cY, f)
	a = m.M
	b = m.StepsLeft
	goto h
b:
	m.StepsLeft = b - 1
	cZ = Fn4448(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, cZ, f)
	a = m.M
	b = m.StepsLeft
	goto h
aD:
	af = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = af
	ag = 0
	if af == ag {
		I = ag
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if bc == 0 {
		I = ag
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	q = cW
	goto aE
ay:
	m.StepsLeft = b - 1
	c1 = Fn4592(m, i)
	a = m.M
	b = m.StepsLeft
	bd = 1
	c2 = m.G1
	if c2 == bd {
		ar = f
		as = i
		at = ah
		au = bd
		goto g
	}
	r = c1
	goto az
aA:
	ai = *(*int32)(unsafe.Add(a, _consts[51]))
	if r == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	c4 = Fn9840(m, ai)
	a = m.M
	b = m.StepsLeft
	if uint32(i) < uint32(c4+1) {
		goto aG
	}
	m.StepsLeft = b - 1
	c5 = Fn9836(m, r, ai)
	a = m.M
	b = m.StepsLeft
	bf = c5
aH:
	J = bf
o:
	bg = base.B2i32(J == 0)
	if J == 0 {
		f = r
		H = i
		ba = bg
		goto av
	}
	bh = bg
	goto aB
aF:
	m.StepsLeft = b - 1
	be = Fn9838(m, ai)
	a = m.M
	b = m.StepsLeft
	if be != 0 {
		bf = be
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 48
	J = 0
	goto o
aG:
	*(*int32)(unsafe.Add(a, _consts[52])) = 68
	J = 0
	goto o
an:
	c8 = m.G0
	al = c8 - 16
	m.G0 = al
	if j == 0 {
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[53]))
	if c9 != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn9849(m, j)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = al + 16
	goto ao
aI:
	bl = *(*int32)(unsafe.Add(a, _consts[54]))
	if bl == 0 {
		goto aJ
	}
	s = bl
aK:
	if s == 0 {
		K = s
		goto c
	}
	db = *(*int32)(unsafe.Add(a, _consts[55]))
	if db != 0 {
		K = s
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(s+328)))
	m.StepsLeft = b - 1
	Fn4538(m, dc, j)
	a = m.M
	b = m.StepsLeft
	goto i
c:
	m.StepsLeft = b - 1
	dd = Fn4448(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, dd, j)
	a = m.M
	b = m.StepsLeft
	goto i
aJ:
	am = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	an = 0
	if am == an {
		K = an
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if bm == 0 {
		K = an
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	s = da
	goto aK
ap:
	df = m.G1
	if df == 2 {
		goto aL
	}
	L = ak
	ao = 16891369
aM:
	dm = m.G1
	if dm == 2 {
		goto aN
	}
	ap = 0
aO:
	dt = m.G1
	bo = 0
	if base.B2i32(dt == bo)|base.B2i32(ap == bo) != 0 {
		goto aP
	}
	aq = L
aQ:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(ap == 1) != 0 {
		goto aR
	}
aS:
	dy = m.G1
	if dy == 0 {
		goto aT
	}
aU:
	dI = m.G1
	if dI == 1 {
		ar = j
		as = bk
		at = ak
		au = 2
		goto g
	}
	goto aq
aL:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 8
	dj = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(bn)))
	dl = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	L = dk
	ao = dl
	goto aM
p:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = br
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bq
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = ao
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	goto aU
aN:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	ap = ds
	goto aO
aP:
	m.StepsLeft = b - 1
	du = Fn4092(m, L, ao)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		bq = L
		br = 0
		goto p
	}
	aq = du
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4122(m, aq)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dx = m.G1
	if dx == bp {
		bq = aq
		br = bp
		goto p
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aw = 0
	dV = m.G1
	if dV == 2 {
		goto aV
	}
	ax = 2321
	ay = t
	az = 2322
	N = t
	bu = aw
	bv = aw
aW:
	d6 = m.G1
	if d6 == 2 {
		goto aX
	}
	bw = aw
aY:
	ed = m.G1
	if ed == 0 {
		goto aZ
	}
	aB = bu
	aC = bv
a0:
	ef = m.G1
	by = 0
	if base.B2i32(ef == by)|base.B2i32(bw == by) != 0 {
		goto a1
	}
	bz = N
a2:
	ei = m.G1
	if ei == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bB = 1
	es = m.G1
	if es == bB {
		x = t
		y = B
		z = bB
		goto a
	}
	aD = bA
	goto X
aV:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 24
	dZ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	d1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ax = d0
	ay = d1
	az = d2
	N = d3
	bu = d5
	bv = d4
	goto aW
a4:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aB
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 24
	bA = 0
	goto q
aX:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bw = ec
	goto aY
aZ:
	ee = m.G0
	aA = ee - 16
	m.G0 = aA
	bx = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bx
	aB = bx
	aC = aA
	goto a0
a1:
	m.StepsLeft = b - 1
	eg = Fn4149(m, aB, ax, ay, az, N)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto a4
	}
	bz = eg
	goto a2
a3:
	m.G0 = aC + 16
	bA = bz
	goto q
G:
	if c&3 == 0 {
		n = c
		goto d
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ev == 0 {
		goto a5
	}
	O = c + 1
	if O&3 == 0 {
		n = O
		goto d
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ew == 0 {
		u = O
		goto e
	}
	P = c + 2
	if P&3 == 0 {
		n = P
		goto d
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ex == 0 {
		u = P
		goto e
	}
	bD = 3
	Q = c + bD
	if Q&bD == 0 {
		n = Q
		goto d
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ey == 0 {
		u = Q
		goto e
	}
	aE = c + 4
	if aE&3 != 0 {
		u = aE
		goto e
	}
	n = aE
d:
	bE = n - 5
	bF = n - 4
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 4
	bH = bE + bG
	aF = bF + bG
	bI = *(*int32)(unsafe.Add(a, uint32(aF)))
	bJ = -2139062144
	if (16843008-bI|bI)&bJ == bJ {
		bE = bH
		bF = aF
		goto a6
	}
	bK = bH
	aG = aF
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = 1
	bM = bK + bL
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if ez != 0 {
		bK = bM
		aG = aG + bL
		goto a7
	}
	u = bM
e:
	v = u - c
a8:
	o = *(*int32)(unsafe.Add(a, _consts[56]))
	if o == 0 {
		goto r
	}
	eA = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if v != eA {
		goto r
	}
	bN = o + 16
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if eB&32 != 0 {
		goto a9
	}
	bO = bN
ba:
	if v != 0 {
		goto bb
	}
bc:
	bS = 0
bd:
	if bS == 0 {
		aV = o
		goto k
	}
r:
	aK = o
	w = v
	goto H
a5:
	v = 0
	goto a8
a9:
	eC = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = eC
	goto ba
bb:
	aH = bO
	aI = c
	bP = v
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bQ = eD - eE
	if bQ != 0 {
		bS = bQ
		goto bd
	}
	aJ = 1
	bR = bP - aJ
	if bR != 0 {
		aH = aH + aJ
		aI = aI + aJ
		bP = bR
		goto be
	}
	goto bc
I:
	aL = 0
	eG = m.G1
	if eG == 2 {
		goto bf
	}
	S = c
	aM = w
	bT = aL
	bU = aL
bg:
	eP = m.G1
	if eP == 2 {
		goto bh
	}
	bV = aL
bi:
	eW = m.G1
	if eW == 0 {
		goto bj
	}
	aN = bT
	aO = bU
bk:
	eZ = m.G1
	bW = 0
	if base.B2i32(eZ == bW)|base.B2i32(bV == bW) != 0 {
		goto bl
	}
	bX = S
bm:
	e2 = m.G1
	if e2 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fc = m.G1
	if fc == 1 {
		x = aK
		y = w
		z = 2
		goto a
	}
	g = bY
	goto J
bf:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 16
	eK = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(R)))
	eM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = eL
	aM = eM
	bT = eO
	bU = eN
	goto bg
bo:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aN
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	bY = 0
	goto s
bh:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bV = eV
	goto bi
bj:
	eX = *(*int32)(unsafe.Add(a, _consts[57]))
	eY = *(*int32)(unsafe.Add(a, _consts[8]))
	aN = eY
	aO = eX
	goto bk
bl:
	m.StepsLeft = b - 1
	e0 = Fn7527(m, aN, S, aM, aO)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto bo
	}
	bX = e0
	goto bm
bn:
	bY = bX
	goto s
K:
	aP = 0
	fe = m.G1
	if fe == 2 {
		goto bp
	}
	d = g
	b0 = aP
bq:
	fl = m.G1
	if fl == 2 {
		goto br
	}
	aQ = aP
bs:
	fs = m.G1
	if fs == 0 {
		goto bt
	}
	b3 = aP
	aR = b0
bu:
	ft = m.G1
	if ft == 0 {
		goto bv
	}
	aS = aR
bw:
	fw = m.G1
	b4 = 0
	if base.B2i32(fw == b4)|base.B2i32(aQ == b4) != 0 {
		goto bx
	}
	aT = d
by:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(aQ == 1) != 0 {
		goto bz
	}
f:
	fC = m.G1
	if fC == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fM = m.G1
	if fM == 1 {
		x = g
		y = w
		z = 3
		goto a
	}
	goto L
bp:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 8
	fi = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fk = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	d = fj
	b0 = fk
	goto bq
u:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = b7
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b6
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = aS
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 8
	goto t
br:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	aQ = fr
	goto bs
bt:
	b1 = d & 3
	if d == 0 {
		goto j
	}
	if b1 != 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b2&16415 != 16389 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b2 & -16411
j:
	b3 = base.B2i32(d == 0)
	aR = b1
	goto bu
bv:
	if b3 != 0 {
		goto f
	}
	if aR != 0 {
		goto f
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fu&8 != 0 {
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aS = fv
	goto bw
bx:
	m.StepsLeft = b - 1
	fx = Fn7528(m, d, aS)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		b6 = d
		b7 = 0
		goto u
	}
	aT = fx
	goto by
bz:
	m.StepsLeft = b - 1
	fA = Fn6077(m, aT)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	fB = m.G1
	if fB == b5 {
		b6 = aT
		b7 = b5
		goto u
	}
	goto f
M:
	fO = m.G1
	if fO == 2 {
		goto bA
	}
	aU = g
bB:
	fV = m.G1
	fW = m.G1
	if fW == 2 {
		goto bC
	}
	b9 = 0
bD:
	if base.B2i32(fV == 0)|base.B2i32(b9 == 0) != 0 {
		goto bE
	}
bF:
	f4 = m.G1
	if f4 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gf = m.G1
	if gf == 1 {
		x = g
		y = w
		z = 4
		goto a
	}
	goto N
bA:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	aU = fU
	goto bB
bG:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = 0
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + ca
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = aU
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + ca
	goto v
bC:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	b9 = f2
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn6630(m, aU)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		goto bG
	}
	goto bF
O:
	*(*int32)(unsafe.Add(a, _consts[56])) = g
	goto P
Q:
	m.G0 = X + 4096
	m.StepsLeft = b
	return aV
}
func Fn4387(m *base.Module, l0 int32, l1 int32) int32 {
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
		z = 18725124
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
	ah = 18726620
af:
	z = ah
	goto b
ad:
	z = 18725120
	goto b
ac:
	z = 18725116
	goto b
ae:
	ah = 18725052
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
	aZ = Fn6075(m, e, P)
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
	if Q == 17967944 {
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
	Fn4019(m, g, 17967944)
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
	if R == 17967944 {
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
	Fn4019(m, A, 17967944)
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
	Fn4020(m, w, 16798736)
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
	Fn3993(m, S, 16798741, 0)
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
	Fn4020(m, e, 16798736)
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
	Fn3993(m, ae, 16798741, 0)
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
func Fn4775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7564(m, d)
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
	aj = 2626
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
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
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
		y = 18725124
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
	af = 18726620
aq:
	y = af
	goto c
ao:
	y = 18725120
	goto c
an:
	y = 18725116
	goto c
ap:
	af = 18725052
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
	aj = 2625
	goto ai
x:
	m.StepsLeft = b - 1
	aX = Fn4749(m, d, e, 2627, g)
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
	Fn4467(m, d, z)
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
	Fn4467(m, d, B)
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
	ao = 2629
at:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
	h = c + 12
	goto L
as:
	ao = 2628
	goto at
M:
	m.StepsLeft = b - 1
	a9 = Fn4749(m, d, C, 2627, h)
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
	Fn4467(m, d, D)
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
	Fn4467(m, d, N)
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
	Fn4103(m, d)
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
func Fn4845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, bb, bc, bd, be, bf, r, bg, bh, bi, bj, bk, s, t, c, ao int32
	var ap, bl, bm, bn, bo, bp, bq, br, e, bs, bt, aq, o, u, bu, D int32
	var bv, ar, v, E, bw, bx, as, by, bz, at, l, bA, au, F, d, bB int32
	var bC, av, G, bD, aw, bE, bF, bG, bH, bI, ax, bJ, bK, H, ay, bL int32
	var bM, bN, bO, bP, bQ, bR, az, bS, bT, Z, bU, aA, bV, bW, aB, bX int32
	var bY, bZ, b0, b1, b2, b3, aC, b4, b5, b6, aD, aE, b7, w, b8, b9 int32
	var ca, aa, cb, cc, aF, I, cd, aG, ce, cf, cg, ch, ci, aH, cj, ck int32
	var J, aI, cl, cm, cn, co, cp, cq, cr, aJ, cs, ct, ab, cu, aK, cv int32
	var cw, aL, cx, cy, cz, cA, cB, cC, cD, aM, cE, cF, cG, aN, cH, f int32
	var cI, cJ, cK, aO, K, L, cL, aP, cM, N, x, cN, cO, cP, cQ, cR int32
	var cS, O, cT, cU, cV, cW, P, ac, ad, ae, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, aQ, aR, c5, c6, aS, c7, c8, c9, da, db, dc, dd, Q, de int32
	var df, dg, aT, dh, af, di, ag, p, dj, dk, y, dl, ah, dm, dn, do int32
	var dp, dq, R, dr, ds, dt, du, ai, aj, ak, al, dv, dw, dx, dy, dz int32
	var dA, dB, dC, aU, aV, dD, dE, dF, dG, dH, dI, dJ, dK, dL, S, dM int32
	var dN, dO, dP, dQ, aW, T, n, U, dR, aX, dS, aY, V, dT, aZ, dU int32
	var dV, dW, dX, dY, a0, dZ, d0, W, a1, d1, d2, d3, d4, d5, d6, d7 int32
	var a2, d8, d9, am, ea, a3, eb, ec, a4, ed, ee, ef, eg, eh, ei, ej int32
	var a5, ek, el, em, a6, en, X, eo, ep, q, z, A, B, eq, an, a7 int32
	var a8, a9, er, ba, es, et, g, h, i, j, k, eu, ev, ew, ex, ey int32
	var ez, C, eA, eB, eC int32
	_ = dD
	Y = 0
	bb = m.G1
	if bb == 2 {
		goto h
	}
	s = l0
	t = l1
	c = l2
	ao = Y
	ap = Y
i:
	bl = m.G1
	if bl == 2 {
		goto j
	}
	e = Y
k:
	bs = m.G1
	if bs == 0 {
		goto l
	}
	o = ao
	u = ap
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	D = s
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	v = D
	E = t
q:
	bw = m.G1
	if bw|E == 0 {
		l = v >> 1
		goto r
	}
	bx = m.G1
	as = 0
	if base.B2i32(bx == as)|base.B2i32(e == as) != 0 {
		goto s
	}
	at = E
t:
	l = at
r:
	bA = m.G1
	if bA == 0 {
		goto u
	}
	F = v
	d = o
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	G = F
x:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	w = G
z:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	ca = m.G1
	if ca == 0 {
		q = w
		z = l
		A = c
		B = d
		goto b
	}
	aa = w
C:
	cb = m.G1
	if cb == 0 {
		goto D
	}
	I = aa
E:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	f = I
G:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	cK = m.G1
	if cK == 0 {
		goto J
	}
	K = l
	L = c
K:
	cL = m.G1
	if cL == 0 {
		goto L
	}
	N = K
	x = L
M:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	af = N
O:
	di = m.G1
	if di == 0 {
		q = f
		z = af
		A = x
		B = d
		goto b
	}
	ag = af
	p = x
P:
	dj = m.G1
	if dj == 0 {
		goto Q
	}
	y = ag
R:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
T:
	dQ = m.G1
	if dQ == 0 {
		q = f
		z = y
		A = p
		B = d
		goto b
	}
	aW = f
	T = y
	n = p
	U = d
U:
	dR = m.G1
	if dR == 0 {
		goto V
	}
	V = aW
W:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
	X = V
Y:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 8) != 0 {
		goto Z
	}
aa:
	q = X
	z = T
	A = n
	B = U
b:
	eq = m.G1
	if eq == 0 {
		goto ab
	}
	an = q
	a7 = z
	a8 = A
	a9 = B
ac:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 9) != 0 {
		goto ad
	}
ae:
	et = m.G1
	if et == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bg
	t = bk
	c = bh
	ao = bi
	ap = bj
	goto i
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = k
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = u
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 20
	m.StepsLeft = b
	return 0
j:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	e = br
	goto k
l:
	bt = m.G0
	aq = bt - 16
	m.G0 = aq
	o = base.B2i32(2 <= uint32(s))
	u = aq
	goto m
n:
	if o != 0 {
		an = s
		a7 = t
		a8 = c
		a9 = o
		goto ac
	}
	D = base.B2i32(s == 0)
	goto o
p:
	if D != 0 {
		aW = D
		T = t
		n = c
		U = o
		goto U
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ar
	E = base.B2i32(ar&1 == 0)
	goto q
s:
	m.StepsLeft = b - 1
	by = Fn5901(m, v)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		g = v
		h = E
		i = c
		j = o
		k = 0
		goto a
	}
	at = by
	goto t
u:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	F = au & 32768
	d = au
	goto v
w:
	if l != 0 {
		aa = F
		goto C
	}
	if F != 0 {
		goto ag
	}
	av = int32(uint32(d)>>16) & 15
ah:
	G = av
	goto x
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(c+28)))
	av = bC
	goto ah
y:
	aw = 0
	bE = m.G1
	if bE == 2 {
		goto ai
	}
	H = G
	ay = aw
aj:
	bL = m.G1
	if bL == 2 {
		goto ak
	}
	az = aw
al:
	bS = m.G1
	if bS == 0 {
		goto am
	}
	Z = ay
an:
	bU = m.G1
	aA = 0
	if base.B2i32(bU == aA)|base.B2i32(az == aA) != 0 {
		goto ao
	}
	aB = H
ap:
	bX = m.G1
	if bX == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = 1
	b7 = m.G1
	if b7 == aE {
		g = G
		h = l
		i = c
		j = d
		k = aE
		goto a
	}
	w = aD
	goto z
ai:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 8
	bI = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	bK = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	H = bJ
	ay = bK
	goto aj
ar:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = H
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = Z
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	aD = 0
	goto c
ak:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	az = bR
	goto al
am:
	bT = *(*int32)(unsafe.Add(a, _consts[58]))
	Z = bT
	goto an
ao:
	m.StepsLeft = b - 1
	bV = Fn3063(m, Z, H)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto ar
	}
	aB = bV
	goto ap
aq:
	aD = aB
	goto c
A:
	m.StepsLeft = b - 1
	Fn4734(m, c, 2743, w)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		g = w
		h = l
		i = c
		j = d
		k = 2
		goto a
	}
	goto B
D:
	if aa != 0 {
		goto as
	}
	aF = int32(uint32(d)>>16) & 15
at:
	I = aF << 1
	goto E
as:
	cc = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aF = cc
	goto at
F:
	aG = 0
	ce = m.G1
	if ce == 2 {
		goto au
	}
	J = I
	aI = aG
av:
	cl = m.G1
	if cl == 2 {
		goto aw
	}
	aJ = aG
ax:
	cs = m.G1
	if cs == 0 {
		goto ay
	}
	ab = aI
az:
	cu = m.G1
	aK = 0
	if base.B2i32(cu == aK)|base.B2i32(aJ == aK) != 0 {
		goto aA
	}
	aL = J
aB:
	cx = m.G1
	if cx == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cH = m.G1
	if cH == 1 {
		g = I
		h = l
		i = c
		j = d
		k = 3
		goto a
	}
	f = aN
	goto G
au:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 8
	ci = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aH)))
	ck = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	J = cj
	aI = ck
	goto av
aD:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = J
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = ab
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 8
	aN = 0
	goto d
aw:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aJ = cr
	goto ax
ay:
	ct = *(*int32)(unsafe.Add(a, _consts[58]))
	ab = ct
	goto az
aA:
	m.StepsLeft = b - 1
	cv = Fn3063(m, ab, J)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aD
	}
	aL = cv
	goto aB
aC:
	aN = aL
	goto d
H:
	m.StepsLeft = b - 1
	Fn4734(m, c, 2754, f)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = f
		h = l
		i = c
		j = d
		k = 4
		goto a
	}
	goto I
J:
	aO = l - 1
	K = base.B2i32(aO <= 0)
	L = aO
	goto K
L:
	if K != 0 {
		ag = K
		p = L
		goto P
	}
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L<<(uint(aP)%32) | aP
	cM = *(*int32)(unsafe.Add(a, _consts[59]))
	N = cM
	x = u + 12
	goto M
N:
	cO = m.G1
	if cO == 2 {
		goto aE
	}
	P = f
	ac = N
	ad = 1
	ae = x
aF:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto aG
	}
	aQ = 0
aH:
	if base.B2i32(cX == 0)|base.B2i32(aQ == 0) != 0 {
		goto aI
	}
	aS = P
aJ:
	c7 = m.G1
	if c7 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dh = m.G1
	if dh == 1 {
		g = f
		h = N
		i = x
		j = d
		k = 5
		goto a
	}
	af = aT
	goto O
aE:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	cU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = cT
	ac = cU
	ad = cV
	ae = cW
	goto aF
aL:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ae
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	aT = 0
	goto e
aG:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aQ = c4
	goto aH
aI:
	aR = 1
	m.StepsLeft = b - 1
	c5 = Fn8649(m, P, ac, ad, ae, aR)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == aR {
		goto aL
	}
	aS = c5
	goto aJ
aK:
	aT = aS
	goto e
Q:
	if 0 <= p {
		q = f
		z = ag
		A = p
		B = d
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, _consts[59]))
	y = dk
	goto R
S:
	ah = 0
	dm = m.G1
	if dm == 2 {
		goto aM
	}
	ai = f
	aj = y
	ak = ah
	al = ah
aN:
	dv = m.G1
	dw = m.G1
	if dw == 2 {
		goto aO
	}
	aU = ah
aP:
	if base.B2i32(dv == 0)|base.B2i32(aU == 0) != 0 {
		goto aQ
	}
aR:
	dF = m.G1
	if dF == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dP = m.G1
	if dP == 1 {
		g = f
		h = y
		i = p
		j = d
		k = 6
		goto a
	}
	goto T
aM:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(R)))
	ds = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(R)+8))
	du = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ai = dr
	aj = ds
	ak = dt
	al = du
	goto aN
aS:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ai
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = al
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	goto f
aO:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aU = dC
	goto aP
aQ:
	aV = 1
	m.StepsLeft = b - 1
	dD = Fn8649(m, ai, aj, ak, al, aV)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == aV {
		goto aS
	}
	goto aR
V:
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if aX&32768 == 0 {
		goto aT
	}
	dS = *(*int32)(unsafe.Add(a, uint32(n+28)))
	aY = dS
aU:
	V = aY << 1
	goto W
aT:
	aY = int32(uint32(aX)>>16) & 15
	goto aU
X:
	aZ = 0
	dU = m.G1
	if dU == 2 {
		goto aV
	}
	W = V
	a1 = aZ
aW:
	d1 = m.G1
	if d1 == 2 {
		goto aX
	}
	a2 = aZ
aY:
	d8 = m.G1
	if d8 == 0 {
		goto aZ
	}
	am = a1
a0:
	ea = m.G1
	a3 = 0
	if base.B2i32(ea == a3)|base.B2i32(a2 == a3) != 0 {
		goto a1
	}
	a4 = W
a2:
	ed = m.G1
	if ed == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	en = m.G1
	if en == 1 {
		g = V
		h = T
		i = n
		j = U
		k = 7
		goto a
	}
	X = a6
	goto Y
aV:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	d0 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	W = dZ
	a1 = d0
	goto aW
a4:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = W
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = am
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	a6 = 0
	goto g
aX:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	a2 = d7
	goto aY
aZ:
	d9 = *(*int32)(unsafe.Add(a, _consts[58]))
	am = d9
	goto a0
a1:
	m.StepsLeft = b - 1
	eb = Fn3063(m, am, W)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a4
	}
	a4 = eb
	goto a2
a3:
	a6 = a4
	goto g
Z:
	m.StepsLeft = b - 1
	Fn4734(m, n, 2754, X)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		g = X
		h = T
		i = n
		j = U
		k = 8
		goto a
	}
	goto aa
ab:
	m.G0 = u + 16
	m.StepsLeft = b
	return q
ad:
	ba = 1
	m.StepsLeft = b - 1
	Fn8601(m, an, 0, ba)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == ba {
		g = an
		h = a7
		i = a8
		j = a9
		k = 9
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4930(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ce, cf, cg, ch, ci, e, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var aZ, C, D, ar, a0, i, j, k, N, cs, ct, cu, cv, cw, cx, cy int32
	var g, cz, a1, a2, O, h, cA, a3, x, cB, cC, cD, cE, cF, E, cG int32
	var cH, cI, cJ, cK, a4, a5, a6, as, P, cL, cM, cN, cO, cP, cQ, cR int32
	var Q, cS, cT, a7, cU, cV, F, R, S, cW, a8, cX, a9, cY, cZ, at int32
	var c0, T, c1, ba, U, c2, c3, bb, c4, G, c5, bc, bd, au, av, c6 int32
	var c7, c8, be, c9, bf, da, aw, ax, ay, az, db, dc, dd, de, df, dg int32
	var H, dh, di, dj, bg, dk, c, dl, aA, dm, dn, do, dp, dq, bh, dr int32
	var ds, aB, bi, dt, aC, du, dv, dw, dx, dy, dz, dA, dB, bj, dC, dD int32
	var aD, dE, bk, dF, dG, aE, dH, dI, dJ, dK, dL, dM, bl, dN, dO, dP int32
	var bm, bn, dQ, l, dR, dS, V, dT, W, dU, I, dV, dW, dX, dY, dZ int32
	var X, d0, d1, d2, d3, Y, bo, bp, bq, d4, d5, d6, d7, d8, d9, ea int32
	var br, eb, ec, aF, bs, bt, bu, bv, bw, ed, Z, ee, bx, aa, by, ab int32
	var ef, bz, eg, bA, bB, bC, bD, bE, eh, aG, aH, ei, bF, ej, ek, el int32
	var em, en, eo, ep, eq, ac, er, es, et, eu, bG, ev, bH, bI, ad, aI int32
	var ae, ew, bJ, bK, aJ, y, ex, bL, bM, ey, aK, af, J, ez, ag, eA int32
	var ah, eB, eC, eD, eE, eF, ai, eG, eH, eI, eJ, aj, aL, aM, aN, eK int32
	var eL, eM, eN, eO, eP, eQ, aO, eR, eS, ak, eT, bN, bO, eU, eV, K int32
	var eW, eX, eY, eZ, aP, aQ, aR, e0, e1, bP, e2, bQ, e3, bR, bS, bT int32
	var bU, bV, e4, e5, e6, e7, e8, e9, al, fa, fb, fc, bW, fd, am, fe int32
	var ff, fg, bX, aS, fh, aT, bY, bZ, b0, b1, b2, b3, fi, b4, fj, an int32
	var fk, fl, aU, fm, b5, fn, z, b6, b7, L, b8, A, b9, n, fo, ao int32
	var fp, fq, fr, ca, cb, fs, ap, aV, ft, fu, fv, B, fw, fx, fy, cc int32
	var aq, fz, aW, aX, fA, fB, aY, fC, cd, fD, o, p, q, r, s, t int32
	var u, v, w, fE, fF, fG, fH, fI, fJ, f, fK, fL, fM int32
	d = 0
	ce = m.G1
	if ce == 2 {
		goto n
	}
	aZ = d
	C = d
	D = d
	ar = d
	a0 = d
	i = d
	j = d
	k = d
	N = d
o:
	cs = m.G1
	if cs == 2 {
		goto p
	}
	g = d
q:
	cz = m.G1
	if cz == 0 {
		goto r
	}
	O = aZ
	h = a0
s:
	cA = m.G1
	a3 = 0
	if base.B2i32(cA == a3)|base.B2i32(g == a3) != 0 {
		goto t
	}
	c = ar
u:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	l = N
w:
	dR = m.G1
	if dR == 0 {
		goto x
	}
	V = O
y:
	dT = m.G1
	if dT == 0 {
		goto z
	}
	W = V
A:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	bG = W
D:
	ev = m.G1
	if ev == 0 {
		goto E
	}
	ad = bG
	aI = C
	ae = D
F:
	ew = m.G1
	if ew == 0 {
		goto G
	}
	bJ = ae
H:
	bK = ad
	aJ = aI
	y = bJ
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = m.G1
	if ex == 0 {
		goto J
	}
	af = bK
	J = aJ
K:
	ez = m.G1
	if ez == 0 {
		goto L
	}
	ag = af
M:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
	am = ag
O:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
	bX = am
Q:
	aS = bX
R:
	fh = m.G1
	if fh == 0 {
		goto S
	}
	bZ = J
	b0 = y
T:
	b1 = aS
	b2 = bZ
	b3 = b0
U:
	fi = m.G1
	if fi == 0 {
		goto V
	}
	z = b1
	b6 = b3
	b7 = j
	L = k
W:
	b8 = b2
	A = b6
	b9 = i
	n = b7
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = m.G1
	if fo == 0 {
		goto Y
	}
	ap = b8
	aV = b9
Z:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	B = ap
ab:
	fw = m.G1
	if fw == 0 {
		goto ac
	}
	aq = aV
ad:
	fz = m.G1
	if fz == 0 {
		goto ae
	}
	aX = aq
af:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
ah:
	aY = aX
c:
	fC = m.G1
	if fC == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 36
	ci = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	co = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = cj
	C = cr
	D = ck
	ar = cl
	a0 = cn
	i = cm
	j = co
	k = cp
	N = cq
	goto o
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = w
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 36
	m.StepsLeft = b
	return 0
p:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	g = cy
	goto q
r:
	a1 = m.G0
	a2 = a1 - 16
	m.G0 = a2
	O = a1
	h = a2
	goto s
t:
	x = 0
	cB = m.G1
	if cB == 2 {
		goto aj
	}
	a4 = x
	a5 = x
	a6 = x
	as = x
	P = x
ak:
	cL = m.G1
	if cL == 2 {
		goto al
	}
	Q = x
am:
	cS = m.G1
	if cS == 0 {
		goto an
	}
	F = a4
	R = a5
	S = a6
ao:
	cW = m.G1
	if R != 0 {
		goto ap
	}
	a8 = 1
aq:
	if a8 != 0 {
		goto ar
	}
	T = F
as:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	U = R
au:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(Q == 1) != 0 {
		goto av
	}
	G = T
aw:
	c5 = m.G1
	if c5 == 0 {
		goto ax
	}
	au = U
	av = P
ay:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(Q == 2) != 0 {
		goto az
	}
	be = as
aA:
	c9 = m.G1
	if c9 == 0 {
		goto aB
	}
aC:
	bf = G
aD:
	da = m.G1
	if da == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dk = m.G1
	if dk == 1 {
		o = O
		p = C
		q = D
		r = ar
		s = i
		t = j
		u = k
		v = N
		w = 0
		goto a
	}
	c = bg
	goto u
aj:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 20
	cF = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	cH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(E)+16))
	a4 = cG
	a5 = cH
	a6 = cI
	as = cK
	P = cJ
	goto ak
b:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = az
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = as
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
	bg = 0
	goto d
al:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	Q = cR
	goto am
an:
	cT = m.G0
	a7 = cT - 16
	m.G0 = a7
	cU = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	cV = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	F = cU
	R = base.B2i32(cV == 0)
	S = a7
	goto ao
ap:
	a8 = cW
	goto aq
ar:
	cX = m.G1
	a9 = 0
	if base.B2i32(cX == a9)|base.B2i32(Q == a9) != 0 {
		goto aF
	}
	at = F
aG:
	c0 = m.G1
	if c0 == 0 {
		bf = at
		goto aD
	}
	T = at
	goto as
aF:
	m.StepsLeft = b - 1
	cY = Fn4463(m, F, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aw = F
		ax = R
		ay = P
		az = 0
		goto b
	}
	at = cY
	goto aG
at:
	ba = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ba
	U = ba
	goto au
av:
	m.StepsLeft = b - 1
	c3 = Fn4462(m, U, T, 7, 24)
	a = m.M
	b = m.StepsLeft
	bb = 1
	c4 = m.G1
	if c4 == bb {
		aw = T
		ax = U
		ay = P
		az = bb
		goto b
	}
	G = c3
	goto aw
ax:
	bc = G + 20
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = G + 12
	*(*int64)(unsafe.Add(a, uint32(bd))) = 0
	au = bc
	av = bd
	goto ay
az:
	m.StepsLeft = b - 1
	c7 = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		aw = G
		ax = au
		ay = av
		az = 2
		goto b
	}
	be = c7
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = be
	goto aC
aE:
	m.G0 = S + 16
	bg = bf
	goto d
v:
	aA = 0
	dm = m.G1
	if dm == 2 {
		goto aH
	}
	aB = aA
	bi = aA
aI:
	dt = m.G1
	if dt != 0 {
		goto aJ
	}
	aC = 0
aK:
	du = m.G1
	dv = m.G1
	if dv == 2 {
		goto aL
	}
	bj = aA
aM:
	if base.B2i32(du == 0)|base.B2i32(bj == 0) != 0 {
		goto aN
	}
	aD = aB
aO:
	dE = m.G1
	if dE == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bn = 1
	dQ = m.G1
	if dQ == bn {
		o = O
		p = C
		q = D
		r = c
		s = i
		t = j
		u = k
		v = N
		w = bn
		goto a
	}
	l = bm
	goto w
aH:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 8
	dq = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(bh)))
	ds = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	aB = ds
	bi = dr
	goto aI
aQ:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aC
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aB
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	bm = 0
	goto e
aJ:
	aC = bi
	goto aK
aL:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bj = dB
	goto aM
aN:
	m.StepsLeft = b - 1
	dC = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aQ
	}
	aD = dC
	goto aO
aP:
	if aD < 0 {
		aE = aC
		goto f
	}
	bk = aD & 16777215
	dF = *(*int32)(unsafe.Add(a, _consts[60]))
	if dF <= bk {
		aE = 0
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bk<<4)+uint32(_consts[61])))
	aE = dG
f:
	bm = aE
	goto e
x:
	dS = *(*int32)(unsafe.Add(a, _consts[54]))
	V = dS
	goto y
z:
	if V != 0 {
		bG = V
		goto D
	}
	W = h + 4
	goto A
B:
	I = 0
	dV = m.G1
	if dV == 2 {
		goto aR
	}
	Y = W
	bo = I
	bp = I
	bq = I
aS:
	d4 = m.G1
	if d4 == 2 {
		goto aT
	}
	br = I
aU:
	eb = m.G1
	if eb == 0 {
		goto aV
	}
	bx = I
	aa = bo
	by = bp
	ab = bq
aW:
	ef = m.G1
	if ef == 0 {
		goto aX
	}
	aH = by
aY:
	ei = m.G1
	bF = 0
	if base.B2i32(ei == bF)|base.B2i32(br == bF) != 0 {
		goto aZ
	}
g:
	ek = m.G1
	if ek == 0 {
		goto a0
	}
h:
	eu = m.G1
	if eu == 1 {
		o = W
		p = C
		q = D
		r = c
		s = i
		t = j
		u = k
		v = l
		w = 2
		goto a
	}
	goto C
aR:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 16
	dZ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(X)))
	d1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = d0
	bo = d3
	bp = d1
	bq = d2
	goto aS
a1:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aa
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 16
	goto h
aT:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	br = ea
	goto aU
aV:
	ec = m.G0
	aF = ec - 16
	m.G0 = aF
	bs = *(*int32)(unsafe.Add(a, _consts[53]))
	bt = *(*int32)(unsafe.Add(a, _consts[54]))
	if bt != 0 {
		Z = bt
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bu
	bv = 0
	bw = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	if bw == bv {
		Z = bv
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	Z = ed
i:
	ee = *(*int32)(unsafe.Add(a, uint32(bs+44)))
	bx = base.B2i32(Z != ee)
	aa = aF
	by = Z
	ab = bs
	goto aW
aX:
	if bx == 0 {
		goto a2
	}
	bB = *(*int32)(unsafe.Add(a, _consts[54]))
	if bB != 0 {
		aG = bB
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bC
	bD = 0
	bE = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	if bE == bD {
		aG = bD
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	aG = eh
j:
	aH = aG
	goto aY
a2:
	bz = ab + 48
	eg = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = eg + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	*(*int32)(unsafe.Add(a, uint32(Y))) = bA
	goto g
aZ:
	m.StepsLeft = b - 1
	Fn9086(m, aH, ab, Y)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto a1
	}
	goto g
a0:
	m.G0 = aa + 16
	goto h
E:
	bH = *(*int32)(unsafe.Add(a, _consts[62]))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ad = base.B2i32(bI == 0)
	aI = bI
	ae = bH
	goto F
G:
	if ad != 0 {
		b1 = ad
		b2 = aI
		b3 = ae
		goto U
	}
	bJ = ae + 4
	goto H
J:
	bL = 61
	m.StepsLeft = b - 1
	bM = Fn9834(m, aJ, bL)
	a = m.M
	b = m.StepsLeft
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if ey == bL {
		goto a3
	}
	aK = 0
a4:
	af = base.B2i32(aK == 0)
	J = aK
	goto K
a3:
	aK = bM
	goto a4
L:
	if af != 0 {
		aS = af
		goto R
	}
	ag = J + 1
	goto M
N:
	ah = 0
	eB = m.G1
	if eB == 2 {
		goto a5
	}
	aj = ag
	aL = ah
	aM = ah
	aN = ah
a6:
	eK = m.G1
	if eK == 2 {
		goto a7
	}
	aO = ah
a8:
	eR = m.G1
	if eR == 0 {
		goto a9
	}
	ak = aj
ba:
	eT = m.G1
	bN = 0
	if base.B2i32(eT == bN)|base.B2i32(aO == bN) != 0 {
		goto bb
	}
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	K = ak
be:
	eW = m.G1
	if eW == 0 {
		goto bf
	}
	aP = aL
	aQ = aM
	aR = aN
bg:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(aO == 1) != 0 {
		goto bh
	}
	bQ = K
bi:
	e3 = m.G1
	if e3 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fd = m.G1
	if fd == 1 {
		o = ag
		p = J
		q = y
		r = c
		s = i
		t = j
		u = k
		v = l
		w = 3
		goto a
	}
	am = bW
	goto O
a5:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(ai)))
	eH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = eG
	aL = eJ
	aM = eH
	aN = eI
	goto a6
l:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = bV
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bR
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bS
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	bW = 0
	goto k
a7:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	aO = eQ
	goto a8
a9:
	if aj != 0 {
		K = aj
		goto be
	}
	eS = *(*int32)(unsafe.Add(a, _consts[17]))
	ak = eS
	goto ba
bb:
	bO = 0
	m.StepsLeft = b - 1
	Fn3993(m, ak, 16845420, bO)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		bR = ak
		bS = aL
		bT = aM
		bU = aN
		bV = bO
		goto l
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	eX = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	eY = Fn9840(m, K)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, _consts[57]))
	aP = eY
	aQ = eZ
	aR = eX
	goto bg
bh:
	m.StepsLeft = b - 1
	e1 = Fn7527(m, aR, K, aP, aQ)
	a = m.M
	b = m.StepsLeft
	bP = 1
	e2 = m.G1
	if e2 == bP {
		bR = K
		bS = aP
		bT = aQ
		bU = aR
		bV = bP
		goto l
	}
	bQ = e1
	goto bi
bj:
	bW = bQ
	goto k
P:
	m.StepsLeft = b - 1
	ff = Fn3077(m, c, am)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		o = am
		p = J
		q = y
		r = c
		s = i
		t = j
		u = k
		v = l
		w = 4
		goto a
	}
	bX = ff
	goto Q
S:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	bY = y + 4
	if aT != 0 {
		bK = aS
		aJ = aT
		y = bY
		goto I
	}
	bZ = aT
	b0 = bY
	goto T
V:
	b4 = 0
	fj = *(*int32)(unsafe.Add(a, _consts[54]))
	if fj == b4 {
		goto bk
	}
bl:
	z = c + 12
	b6 = b4
	b7 = 0
	L = c + 20
	goto W
bk:
	an = *(*int32)(unsafe.Add(a, _consts[53]))
	fk = *(*int32)(unsafe.Add(a, uint32(an+184)))
	fl = *(*int32)(unsafe.Add(a, uint32(an+44)))
	if fk == fl {
	}
	aU = an + 48
	fm = *(*int32)(unsafe.Add(a, uint32(aU)))
	b5 = fm - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = b5
	*(*int32)(unsafe.Add(a, uint32(h+4))) = b5
	fn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if fn == 0 {
		goto bm
	}
bn:
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(an+44))) = 0
	goto bn
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&8192 == 0 {
		goto bo
	}
	fr = base.B2i32(uint32(n) < uint32(int32(uint32(ao)>>15)&127))
	if uint32(n) < uint32(int32(uint32(ao)>>15)&127) {
		ca = z
		cb = fr
		goto m
	}
bp:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
m:
	fs = *(*int32)(unsafe.Add(a, uint32(ca+A)))
	ap = fs
	aV = cb
	goto Z
bo:
	fp = *(*int32)(unsafe.Add(a, uint32(z)))
	if fp <= n {
		goto bp
	}
	fq = *(*int32)(unsafe.Add(a, uint32(L)))
	ca = fq
	cb = ao
	goto m
aa:
	m.StepsLeft = b - 1
	fu = Fn4806(m, ap, l)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		o = z
		p = ap
		q = A
		r = c
		s = aV
		t = n
		u = L
		v = l
		w = 5
		goto a
	}
	B = fu
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fx&32 != 0 {
		goto bq
	}
	fy = *(*int32)(unsafe.Add(a, uint32(L)))
	cc = fy
br:
	*(*int32)(unsafe.Add(a, uint32(cc+A))) = B
	aq = base.B2i32(B == 0)
	goto ad
bq:
	cc = z
	goto br
ae:
	if aq != 0 {
		aY = aq
		goto c
	}
	aW = B & 3
	if aW != 0 {
		aY = aW
		goto c
	}
	aX = aW
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4467(m, c, B)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		o = z
		p = B
		q = A
		r = c
		s = aX
		t = n
		u = L
		v = l
		w = 6
		goto a
	}
	goto ah
ai:
	cd = h + 12
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cd
	fD = *(*int32)(unsafe.Add(a, uint32(cd)))
	b8 = fD
	A = A + 4
	b9 = aY
	n = n + 1
	goto X
}
func Fn5034(m *base.Module, l0 int32) int32 {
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
	var W, X, c5, bk, c6, c7, e, c8, x, c9, da, Y, db, bl, dc, dd int32
	var am, de, df, dg, bm, an, Z, dh, bn, bo, bp, di, ao, D, dj, bq int32
	var dk, ap, dl, dm, dn, do, aq, dp, dq, dr, ar, ds, E, F, G, H int32
	var dt, du, dv, dw, dx, dy, as, dz, dA, dB, br, dC, aa, dD, bs, dE int32
	var dF, bt, at, y, dG, ab, dH, dI, dJ, dK, dL, I, dM, dN, dO, dP int32
	var dQ, au, ac, bu, av, bv, dR, dS, dT, dU, dV, dW, dX, aw, dY, bw int32
	var ax, ay, az, dZ, bx, d0, d1, z, d2, by, d3, d4, bz, aA, d5, bA int32
	var d6, d7, bB, bC, bD, d8, d9, ea, eb, ec, ed, J, ee, ef, eg, bE int32
	var eh, A, ei, bF, K, L, ej, bG, ek, aB, el, em, en, eo, ep, aC int32
	var eq, er, es, aD, h, bH, et, eu, ev, ew, ex, ey, ez, aE, eA, eB int32
	var aF, bI, ad, eC, eD, eE, bJ, eF, eG, aG, eH, ae, eI, eJ, bK, eK int32
	var bL, eL, bM, bN, eM, eN, eO, eP, eQ, eR, aH, eS, eT, eU, bO, eV int32
	var bP, aI, eW, eX, eY, eZ, e0, e1, aJ, e2, e3, e4, af, aK, aL, e5 int32
	var e6, e7, e8, e9, fa, fb, aM, fc, bQ, fd, fe, aN, ff, bR, fg, fh int32
	var bS, bT, fi, fj, fk, fl, fm, fn, aO, fo, fp, fq, fr, fs, B, N int32
	var aP, aQ, aR, ft, fu, aS, bU, bV, bW, bX, bY, bZ, b0, aT, aU, b1 int32
	var b2, fv, aV, aW, aX, aY, aZ, a0, fw, a1, fx, fy, fz, fA, fB, b3 int32
	var fC, fD, b4, b5, fE, fF, fG, fH, fI, fJ, fK, b6, fL, fM, a2, b7 int32
	var a3, a4, fN, b8, fO, fP, fQ, fR, fS, fT, fU, fV, b9, fW, fX, fY int32
	var fZ, f0, f1, a5, f2, f3, f4, i, j, k, l, n, o, p, f5, f6 int32
	var f7, f8, f9, ga, C, gb, gc, gd int32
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
	dD = m.G1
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
	dE = m.G1
	if dE == 0 {
		goto N
	}
	at = aa
	y = u
O:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	A = at
Q:
	ei = m.G1
	if ei == 0 {
		goto R
	}
	K = c
	L = d
S:
	ej = m.G1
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
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	fs = m.G1
	if fs == 0 {
		goto Z
	}
	B = aI
	N = A
	aP = y
	aQ = L
	aR = q
aa:
	ft = m.G1
	if ft == 0 {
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
	fv = m.G1
	if fv == 0 {
		goto ae
	}
	aV = bZ
	aW = b0
	aX = aT
	aY = aU
	aZ = b1
	a0 = b2
af:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
ah:
	f0 = m.G1
	if f0 == 0 {
		goto ai
	}
	a5 = aV
aj:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	f4 = m.G1
	if f4 == 0 {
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
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = p
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 24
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
	cz = Fn4537(m, R, bb)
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
	cJ = Fn5036(m, c, U, V)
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
	c5 = m.G1
	bk = 0
	if base.B2i32(c5 == bk)|base.B2i32(w == bk) != 0 {
		goto ax
	}
	e = W
ay:
	c8 = m.G1
	if c8 != 0 {
		goto az
	}
	x = base.B2i32(e&-3 == 0)
aA:
	c9 = m.G1
	if c9 == 0 {
		goto aB
	}
	Y = r
aC:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(w == 1) != 0 {
		goto aD
	}
aE:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
	am = Y
aG:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(w == 2) != 0 {
		goto aH
	}
	bm = e
aI:
	an = am
	Z = bm
aJ:
	dh = m.G1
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
	di = m.G1
	if di == 0 {
		goto aO
	}
	ao = bo
	D = bp
aM:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
	ap = ao
aQ:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(w == 3) != 0 {
		goto aR
	}
aS:
	dn = m.G1
	if dn == 0 {
		goto aT
	}
	aq = ap
aU:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(w == 4) != 0 {
		goto aV
	}
aW:
	dr = m.G1
	if dr == 0 {
		goto aX
	}
	ar = D
c:
	ds = m.G1
	if ds == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dC = m.G1
	if dC == 1 {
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
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = H
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(as))) = E
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = G
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 12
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
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	c4 = *(*int32)(unsafe.Add(a, _consts[52]))
	W = c4
	X = c3
	goto aw
ax:
	m.StepsLeft = b - 1
	c6 = Fn5020(m, W, X, 3)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		E = r
		F = W
		G = X
		H = 0
		goto b
	}
	e = c6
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
	da = *(*int32)(unsafe.Add(a, _consts[63]))
	Y = da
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
	Fn3993(m, Y, 16986324, 0)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dc = m.G1
	if dc == bl {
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
	df = Fn5901(m, e)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		E = am
		F = e
		G = x
		H = 2
		goto b
	}
	bm = df
	goto aI
aK:
	bn = dh
	goto aL
aO:
	ar = 0
	goto c
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	dk = base.B2i32(0 <= bq)
	if 0 <= bq {
		ar = D
		goto c
	}
	ap = dk
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		E = ap
		F = D
		G = x
		H = 3
		goto b
	}
	goto aS
aT:
	do = *(*int32)(unsafe.Add(a, _consts[64]))
	aq = do
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn3993(m, aq, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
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
	bs = dD
	goto M
N:
	dF = *(*int32)(unsafe.Add(a, _consts[52]))
	bt = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	at = bt
	y = dF
	goto O
P:
	ab = 0
	dH = m.G1
	if dH == 2 {
		goto a0
	}
	au = 16988179
	ac = d
	bu = ab
	av = ab
	bv = ab
a1:
	dR = m.G1
	if dR == 2 {
		goto a2
	}
	aw = ab
a3:
	dY = m.G1
	if dY == 0 {
		goto a4
	}
	ay = bu
	az = bv
a5:
	dZ = m.G1
	bx = 0
	if base.B2i32(dZ == bx)|base.B2i32(aw == bx) != 0 {
		goto a6
	}
	z = ay
a7:
	d2 = m.G1
	if d2 == 0 {
		goto a8
	}
	aA = av
a9:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aw == 1) != 0 {
		goto ba
	}
bb:
	d7 = m.G1
	if d7 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eh = m.G1
	if eh == 1 {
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
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 20
	dL = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	dN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	au = dM
	ac = dQ
	bu = dN
	av = dO
	bv = dP
	goto a1
f:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bD
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(J))) = au
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = az
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 20
	bE = 0
	goto e
a2:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aw = dX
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
	d0 = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		bB = ay
		bC = av
		bD = 0
		goto f
	}
	z = d0
	goto a7
a8:
	by = z + 16
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if d3&32 != 0 {
		goto bd
	}
	bz = by
be:
	aA = bz
	goto a9
bd:
	d4 = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = d4
	goto be
ba:
	m.StepsLeft = b - 1
	Fn7445(m, z, aA, au, ac)
	a = m.M
	b = m.StepsLeft
	bA = 1
	d6 = m.G1
	if d6 == bA {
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
	bG = ej
	goto U
V:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 4) != 0 {
		goto bf
	}
	bP = K
bg:
	aI = bP
	goto W
bf:
	aB = 0
	el = m.G1
	if el == 2 {
		goto bh
	}
	aD = A
	h = K
	bH = aB
bi:
	et = m.G1
	if et == 2 {
		goto bj
	}
	aE = aB
bk:
	eA = m.G1
	if eA == 0 {
		goto bl
	}
	bI = aB
	ad = bH
bm:
	eC = m.G1
	if eC == 0 {
		goto bn
	}
bo:
	eE = m.G1
	bJ = 0
	if base.B2i32(eE == bJ)|base.B2i32(aE == bJ) != 0 {
		goto bp
	}
	aG = h
bq:
	eH = m.G1
	if eH == 0 {
		goto br
	}
bs:
	ae = aG
bt:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(aE == 1) != 0 {
		goto bu
	}
	bL = ae
bv:
	eL = m.G1
	if eL == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eV = m.G1
	if eV == 1 {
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
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 12
	ep = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(aC)))
	er = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	es = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = eq
	h = er
	bH = es
	goto bi
h:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bN
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = ad
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 12
	bO = 0
	goto g
bj:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	aE = ez
	goto bk
bl:
	eB = m.G0
	aF = eB - 16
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
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if eD&31 == 5 {
		ae = h
		goto bt
	}
i:
	goto bo
bp:
	m.StepsLeft = b - 1
	eF = Fn6094(m, h, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		bM = h
		bN = 0
		goto h
	}
	aG = eF
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aG
	goto bs
bu:
	m.StepsLeft = b - 1
	eJ = Fn7633(m, aD, ae)
	a = m.M
	b = m.StepsLeft
	bK = 1
	eK = m.G1
	if eK == bK {
		bM = ae
		bN = bK
		goto h
	}
	bL = eJ
	goto bv
bw:
	m.G0 = ad + 16
	bO = bL
	goto g
X:
	eX = m.G1
	if eX == 2 {
		goto bx
	}
	af = 16863086
	aK = y
	aL = A
by:
	e5 = m.G1
	if e5 == 2 {
		goto bz
	}
	aM = 0
bA:
	fc = m.G1
	bQ = 0
	if base.B2i32(fc == bQ)|base.B2i32(aM == bQ) != 0 {
		goto bB
	}
	aN = af
bC:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(aM == 1) != 0 {
		goto bD
	}
bE:
	fh = m.G1
	if fh == 0 {
		goto bF
	}
bG:
	fr = m.G1
	if fr == 1 {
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
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 12
	e1 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	e3 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	af = e2
	aK = e3
	aL = e4
	goto by
j:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = bT
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bS
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aL
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 12
	goto bG
bz:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	aM = fb
	goto bA
bB:
	m.StepsLeft = b - 1
	fd = Fn4099(m, af, aK, aL)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		bS = af
		bT = 0
		goto j
	}
	aN = fd
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn4122(m, aN)
	a = m.M
	b = m.StepsLeft
	bR = 1
	fg = m.G1
	if fg == bR {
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
	fu = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if fu < 0 {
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
	fx = m.G1
	if fx == 2 {
		goto bJ
	}
	b4 = a1
	b5 = a1
bK:
	fE = m.G1
	if fE == 2 {
		goto bL
	}
	b6 = a1
bM:
	fL = m.G1
	if fL == 0 {
		goto bN
	}
	a3 = b4
	a4 = b5
bO:
	fN = m.G1
	b8 = 0
	if base.B2i32(fN == b8)|base.B2i32(b6 == b8) != 0 {
		goto bP
	}
bQ:
	fP = m.G1
	if fP == 0 {
		goto bR
	}
k:
	fZ = m.G1
	if fZ == 1 {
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
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 8
	fB = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(b3)))
	fD = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b4 = fD
	b5 = fC
	goto bK
bS:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = a4
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = a3
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 8
	goto k
bL:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	b6 = fK
	goto bM
bN:
	fM = m.G0
	a2 = fM - 16
	m.G0 = a2
	b7 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b7
	a3 = b7
	a4 = a2
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn8087(m, a3)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		goto bS
	}
	goto bQ
bR:
	m.G0 = a4 + 16
	goto k
ai:
	f1 = *(*int32)(unsafe.Add(a, _consts[64]))
	a5 = f1
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3993(m, a5, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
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
func Fn5094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bz, bA, bB, bC, bD, e, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, F, R, c, S, aO, aP, aQ, T, aR, U, bO, bP, bQ, bR, bS int32
	var bT, bU, g, bV, bW, aS, aT, bX, aU, bY, am, w, d, an, bZ, aV int32
	var b0, b1, ao, b2, aW, aX, A, i, b3, b4, j, b5, aY, aZ, a0, B int32
	var ap, b6, V, a1, a2, G, W, b7, b8, a3, b9, aq, ca, x, X, Y int32
	var cb, cc, cd, ce, cf, cg, Z, aa, ab, ch, ci, cj, a4, H, a5, k int32
	var l, ck, cl, a6, cm, a7, a8, ar, C, cn, co, cp, cq, a9, cr, as int32
	var cs, ct, cu, I, cv, ba, cw, D, ac, ad, E, cx, cy, bb, at, bc int32
	var cz, cA, ae, J, cB, af, cC, cD, cE, cF, cG, n, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, au, av, aw, ax, ay, bd, be, bf, cP, cQ, cR, cS int32
	var cT, cU, cV, bg, cW, cX, az, aA, cY, cZ, bh, ag, aB, aC, aD, c0 int32
	var bi, c1, c2, bj, c3, c4, c5, c6, c7, c8, c9, o, da, db, dc, bk int32
	var dd, ah, de, aE, bl, bm, bn, df, aF, aG, bo, bp, bq, K, L, y int32
	var N, O, P, dg, ai, dh, di, dj, dk, dl, aj, dm, dn, do, dp, aH int32
	var br, bs, bt, dq, dr, ds, dt, du, dv, dw, bu, dx, dy, aI, Q, dz int32
	var z, dA, dB, dC, dD, dE, dF, bv, dG, dH, aJ, dI, bw, dJ, aK, dK int32
	var ak, aL, aM, aN, dL, bx, by, dM, dN, dO, dP, dQ, dR, dS, dT, al int32
	var dU, dV, dW, dX, dY, p, q, r, s, t, u, v, dZ, d0, d1, d2 int32
	var d3, d4, f, d5, d6, d7 int32
	h = 0
	bz = m.G1
	if bz == 2 {
		goto h
	}
	F = l0
	R = l1
	c = l2
	S = h
	aO = h
	aP = h
	aQ = h
	T = h
	aR = h
	U = h
i:
	bO = m.G1
	if bO == 2 {
		goto j
	}
	g = h
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	am = aO
	w = aP
	d = aQ
	an = aR
m:
	bZ = m.G1
	aV = 0
	if base.B2i32(bZ == aV)|base.B2i32(g == aV) != 0 {
		goto n
	}
	ao = am
o:
	b2 = m.G1
	if b2|ao == 0 {
		goto p
	}
	aW = S
	aX = ao
	A = T
	i = U
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	B = aW
	ap = aX
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
	G = ap
	W = A
u:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	aq = B
w:
	ca = m.G1
	if ca == 0 {
		H = aq
		a5 = G
		k = W
		l = i
		goto x
	}
	x = aq
	X = G
	Y = W
e:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
	Z = X
	aa = Y
	ab = i
B:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
	a4 = x
D:
	H = a4
	a5 = Z
	k = aa
	l = ab
x:
	ck = m.G1
	if ck == 0 {
		goto E
	}
	ar = H
	C = a5
F:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	cp = m.G1
	if cp == 0 {
		goto I
	}
	as = ar
J:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 5) != 0 {
		goto K
	}
	I = as
L:
	cv = m.G1
	if I != 0 {
		goto M
	}
	ba = 1
N:
	if ba == 0 {
		aW = I
		aX = C
		A = k
		i = l
		goto q
	}
	cw = m.G1
	if cw == 0 {
		K = c
		L = I
		y = C
		N = d
		O = k
		P = l
		goto b
	}
	D = I
	ac = C
	ad = k
	E = l
c:
	cx = m.G1
	if cx == 0 {
		goto O
	}
	ae = ac
	J = ad
P:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 6) != 0 {
		goto Q
	}
	ah = D
R:
	de = m.G1
	if base.B2i32(de == 0)&base.B2i32(ah == 2) != 0 {
		K = c
		L = ah
		y = ae
		N = d
		O = J
		P = E
		goto b
	}
	aE = ah
	bl = ae
	bm = J
	bn = E
S:
	df = m.G1
	if df == 0 {
		goto T
	}
	bo = c
	bp = bl
	bq = d
U:
	K = bo
	L = aE
	y = bp
	N = bq
	O = bm
	P = bn
b:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 7) != 0 {
		goto V
	}
W:
	dY = m.G1
	if dY == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 40
	bD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = bE
	R = bN
	c = bF
	S = bH
	aO = bG
	aP = bI
	aQ = bJ
	T = bK
	aR = bL
	U = bM
	goto i
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = v
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 40
	m.StepsLeft = b
	return 0
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	g = bU
	goto k
l:
	bW = m.G0
	aS = bW - 16
	m.G0 = aS
	aT = c + 20
	bX = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = bX + 12
	bY = *(*int32)(unsafe.Add(a, uint32(aU)))
	am = aU
	w = aS
	d = aT
	an = bY
	goto m
n:
	m.StepsLeft = b - 1
	b0 = Fn5093(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		p = c
		q = S
		r = am
		s = d
		t = T
		u = U
		v = 0
		goto a
	}
	ao = b0
	goto o
p:
	K = c
	L = S
	y = 2
	N = d
	O = T
	P = U
	goto b
r:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	b5 = base.B2i32(j == 0)
	if j == 0 {
		D = j
		ac = b5
		ad = A
		E = i
		goto c
	}
	aY = j & 3
	if aY != 0 {
		D = j
		ac = aY
		ad = A
		E = i
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = base.B2i32(aZ&31 != 11)
	if aZ&31 != 11 {
		D = j
		ac = a0
		ad = A
		E = i
		goto c
	}
	B = j
	ap = a0
	goto s
t:
	if F != 0 {
		x = B
		X = ap
		Y = A
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[65]))
	a1 = *(*int32)(unsafe.Add(a, _consts[66]))
	a2 = base.B2i32(V != a1)
	if V != a1 {
		x = B
		X = V
		Y = a2
		goto e
	}
	G = V
	W = a2
	goto u
v:
	m.StepsLeft = b - 1
	b8 = Fn5041(m, G, -1, 0, B)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	b9 = m.G1
	if b9 == a3 {
		p = c
		q = B
		r = G
		s = d
		t = W
		u = i
		v = a3
		goto a
	}
	aq = b8
	goto w
y:
	m.StepsLeft = b - 1
	Fn5255(m, F, R, w, x)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		p = c
		q = x
		r = X
		s = d
		t = Y
		u = i
		v = 2
		goto a
	}
	goto z
A:
	ce = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	Z = cg & 1
	aa = cf
	ab = ce
	goto B
C:
	m.StepsLeft = b - 1
	ci = Fn5041(m, ab, aa, Z, x)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		p = c
		q = x
		r = Z
		s = d
		t = aa
		u = ab
		v = 3
		goto a
	}
	a4 = ci
	goto D
E:
	cl = base.B2i32(H != 2)
	if H != 2 {
		aE = H
		bl = cl
		bm = k
		bn = l
		goto S
	}
	a6 = 2
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(cm+41))))
	a8 = base.B2i32(a7 == 255)
	if a7 == 255 {
		K = c
		L = a8
		y = a6
		N = d
		O = k
		P = l
		goto b
	}
	ar = a8
	C = a6
	goto F
G:
	m.StepsLeft = b - 1
	Fn5096(m, c)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		p = c
		q = ar
		r = C
		s = d
		t = k
		u = l
		v = 4
		goto a
	}
	goto H
I:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = cq + 41
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cr)
	as = a9
	goto J
K:
	m.StepsLeft = b - 1
	ct = Fn5093(m, c)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		p = c
		q = as
		r = C
		s = d
		t = k
		u = l
		v = 5
		goto a
	}
	I = ct
	goto L
M:
	ba = cv
	goto N
O:
	cy = m.G0
	bb = 16
	at = cy - bb
	m.G0 = at
	bc = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bc
	cz = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	m.StepsLeft = b - 1
	cA = Fn8587(m, cz)
	a = m.M
	b = m.StepsLeft
	m.G0 = at + bb
	ae = 2
	J = base.B2i32(cA != 0)
	goto P
Q:
	af = 0
	cC = m.G1
	if cC == 2 {
		goto Y
	}
	au = D
	av = 3137
	aw = F
	ax = R
	ay = J
	bd = af
	be = af
	bf = af
Z:
	cP = m.G1
	if cP == 2 {
		goto aa
	}
	bg = af
ab:
	cW = m.G1
	if cW == 0 {
		goto ac
	}
	ag = ay
	aB = bd
	aC = be
	aD = bf
ad:
	c0 = m.G1
	bi = 0
	if base.B2i32(c0 == bi)|base.B2i32(bg == bi) != 0 {
		goto ae
	}
	bj = ag
af:
	c3 = m.G1
	if c3 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dd = m.G1
	if dd == 1 {
		p = c
		q = D
		r = ae
		s = d
		t = J
		u = E
		v = 6
		goto a
	}
	ah = bk
	goto R
Y:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 32
	cG = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(n)+28))
	au = cH
	av = cI
	aw = cJ
	ax = cK
	ay = cL
	bd = cO
	be = cM
	bf = cN
	goto Z
ah:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aB
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 32
	bk = 0
	goto f
aa:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	bg = cV
	goto ab
ac:
	cX = m.G0
	az = cX - 16
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	cY = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+12)))
	if ay != 0 {
		goto ai
	}
	bh = 0
aj:
	ag = bh
	aB = cZ
	aC = az
	aD = aA
	goto ad
ai:
	bh = 3
	goto aj
ae:
	m.StepsLeft = b - 1
	c1 = Fn8768(m, aD, au, av, aw, ax, ag, aB)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto ah
	}
	bj = c1
	goto af
ag:
	m.G0 = aC + 16
	bk = bj
	goto f
T:
	aF = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aG = an + 1
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = aG
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = aG
	bo = aG
	bp = aE
	bq = aF
	goto U
V:
	ai = 0
	dh = m.G1
	if dh == 2 {
		goto ak
	}
	aH = y
	br = ai
	bs = ai
	bt = ai
al:
	dq = m.G1
	if dq == 2 {
		goto am
	}
	bu = ai
an:
	dx = m.G1
	if dx == 0 {
		goto ao
	}
	aL = br
	aM = bs
	aN = bt
ap:
	dL = m.G1
	bx = 0
	if base.B2i32(dL == bx)|base.B2i32(bu == bx) != 0 {
		goto aq
	}
ar:
	dN = m.G1
	if dN == 0 {
		goto as
	}
g:
	dX = m.G1
	if dX == 1 {
		p = K
		q = L
		r = y
		s = N
		t = O
		u = P
		v = 7
		goto a
	}
	goto W
ak:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 16
	dl = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(aj)))
	dn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	do = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	aH = dm
	br = dn
	bs = dp
	bt = do
	goto al
at:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = by
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aH
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aM
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 16
	goto g
am:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bu = dw
	goto an
ao:
	dy = m.G0
	aI = dy - 16
	m.G0 = aI
	Q = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = Q
	dz = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	z = dz
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(z)))
	if dA != 0 {
		goto av
	}
aw:
	dC = *(*int32)(unsafe.Add(a, uint32(z+16)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if dD&2147418113 == 1717960705 {
		goto ax
	}
	bv = z + 28
	dG = *(*int32)(unsafe.Add(a, uint32(Q)))
	dH = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if uint32(bv) < uint32(dG+dH<<2) {
		z = bv
		goto au
	}
	ak = 0
d:
	aL = ak
	aM = Q
	aN = aI
	goto ap
ay:
	aJ = *(*int32)(unsafe.Add(a, uint32(z+16)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if dI&2 != 0 {
		ak = aJ
		goto d
	}
	bw = aJ
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bw-4)))
	aK = dJ & -4
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if dK&2 == 0 {
		bw = aK
		goto az
	}
	ak = aK
	goto d
av:
	dB = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if dB != 0 {
		goto ay
	}
	goto aw
ax:
	dE = *(*int32)(unsafe.Add(a, uint32(z+8)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+4)))
	ak = dF
	goto d
aq:
	by = 0
	m.StepsLeft = b - 1
	Fn8653(m, aM, aL, by, aH)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto at
	}
	goto ar
as:
	m.G0 = aN + 16
	goto g
X:
	m.G0 = w + 16
	m.StepsLeft = b
	return y
}
func Fn5253(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bM, bN, bO, bP, bQ, q, bR, bS, bT, bU, bV, bW, c, aU, aV int32
	var ap, aW, aq, bX, bY, bZ, b0, b1, b2, b3, e, b4, b5, aX, aY, b6 int32
	var J, r, l, b7, K, L, ar, aZ, a0, as, N, B, b8, a1, b9, ca int32
	var s, cb, cc, O, a2, cd, ce, a3, at, a4, cf, cg, P, Q, R, ch int32
	var C, ci, cj, ck, cl, cm, t, cn, co, cp, cq, cr, cs, S, T, U int32
	var a5, au, a6, ct, cu, cv, cw, cx, cy, cz, av, cA, cB, a7, V, W int32
	var cC, a8, cD, cE, D, cF, cG, a9, ba, cH, cI, bb, cJ, X, cK, bc int32
	var cL, bd, cM, be, cN, bf, aw, cO, bg, bh, cP, cQ, cR, cS, cT, cU int32
	var u, cV, cW, cX, bi, bj, cY, bk, cZ, v, w, d, c0, c1, Y, c2 int32
	var Z, aa, ax, bl, bm, x, ay, E, c3, c4, c5, F, c6, ab, c7, c8 int32
	var bn, az, bo, c9, da, ac, ad, ae, db, G, dc, dd, de, df, dg, y int32
	var dh, di, dj, dk, dl, dm, af, ag, ah, bp, aA, bq, dn, do, dp, dq int32
	var dr, ds, dt, aB, du, dv, br, bs, ai, dw, bt, dx, dy, H, dz, dA int32
	var bu, bv, dB, dC, bw, dD, aj, dE, dF, dG, dH, bx, dI, dJ, by, bz int32
	var dK, dL, dM, dN, dO, dP, z, dQ, dR, dS, dT, dU, n, I, o, dV int32
	var aC, bA, aD, aE, aF, aG, dW, dX, ak, dY, dZ, d0, bB, aH, aI, aJ int32
	var aK, d1, d2, al, d3, d4, d5, aL, aM, am, aN, aO, d6, d7, an, d8 int32
	var d9, ea, eb, ec, ed, bC, ee, ef, ao, aP, eg, eh, ei, ej, ek, el int32
	var em, aQ, en, bD, eo, ep, aR, eq, bE, er, es, bF, bG, et, eu, ev int32
	var ew, ex, ey, bH, ez, eA, eB, eC, eD, aS, bI, bJ, bK, bL, eE, eF int32
	var aT, eG, eH, eI, f, g, h, i, j, k, eJ, eK, eL, eM, eN, eO int32
	var A, eP, eQ, eR int32
	p = 0
	bM = m.G1
	if bM == 2 {
		goto k
	}
	c = l0
	aU = p
	aV = p
	ap = p
	aW = p
	aq = p
l:
	bX = m.G1
	if bX == 2 {
		goto m
	}
	e = p
n:
	b4 = m.G1
	if b4 == 0 {
		goto o
	}
	J = aU
	r = aV
	l = aW
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	as = J
	N = ap
	B = aq
r:
	b8 = m.G1
	a1 = 0
	if base.B2i32(b8 == a1)|base.B2i32(e == a1) != 0 {
		goto s
	}
	s = as
t:
	cb = m.G1
	if cb == 0 {
		goto u
	}
	P = s
	Q = N
	R = B
v:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	bk = Q
x:
	cZ = m.G1
	if cZ == 0 {
		goto y
	}
z:
	v = P
	w = bk
	d = R
b:
	c0 = m.G1
	if c0 == 0 {
		goto A
	}
	Y = r
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	x = v
	ay = Y
	E = w
D:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	F = ay
F:
	c6 = m.G1
	if c6 == 0 {
		goto G
	}
	ac = x
	ad = F
	ae = E
H:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
J:
	dU = m.G1
	if dU == 0 {
		goto K
	}
L:
	n = ac
	I = ad
	o = ae
c:
	dV = m.G1
	if dV == 0 {
		goto M
	}
	aD = n
	aE = I
	aF = o
	aG = d
N:
	dW = m.G1
	if dW == 0 {
		goto O
	}
	ak = c
P:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
R:
	d0 = m.G1
	if d0 == 0 {
		goto S
	}
	bB = ak
	aH = aD
	aI = aE
	aJ = aF
	aK = aG
T:
	d1 = m.G1
	if d1 == 0 {
		goto U
	}
	al = bB
V:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
X:
	d5 = m.G1
	if d5 == 0 {
		goto Y
	}
	aL = al
	aM = aH
	am = aI
	aN = aJ
	aO = aK
Z:
	d6 = m.G1
	if d6 == 0 {
		goto aa
	}
	an = aL
ab:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
ad:
	eD = m.G1
	if eD == 0 {
		goto ae
	}
	aS = an
	bI = aM
	bJ = am
	bK = aN
	bL = aO
af:
	eE = m.G1
	if eE == 0 {
		goto ag
	}
	aT = aS
ah:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 7) != 0 {
		goto ai
	}
aj:
	eI = m.G1
	if eI == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = bR
	aU = bV
	aV = bW
	ap = bS
	aW = bT
	aq = bU
	goto l
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = k
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = j
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 24
	m.StepsLeft = b
	return 0
m:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	e = b3
	goto n
o:
	b5 = m.G0
	aX = b5 - 16
	m.G0 = aX
	aY = c + 40
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	J = base.B2i32(b6&1 == 0)
	r = aY
	l = aX
	goto p
q:
	if J != 0 {
		v = J
		w = ap
		d = aq
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	ar = base.B2i32(L == 0)
	if L == 0 {
		aD = L
		aE = r
		aF = K
		aG = ar
		goto N
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(L+8)))
	a0 = base.B2i32(aZ < 0)
	if aZ < 0 {
		v = a0
		w = K
		d = ar
		goto b
	}
	as = a0
	N = K
	B = ar
	goto r
s:
	m.StepsLeft = b - 1
	b9 = Fn5057(m, N)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		f = c
		g = as
		h = r
		i = N
		j = B
		k = 0
		goto a
	}
	s = b9
	goto t
u:
	cc = base.B2i32(s == 0)
	if s == 0 {
		v = s
		w = cc
		d = B
		goto b
	}
	O = s + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	cd = base.B2i32(a2 == 0)
	if a2 == 0 {
		v = O
		w = cd
		d = B
		goto b
	}
	ce = m.G0
	a3 = 16
	at = ce - a3
	m.G0 = at
	a4 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = a4
	cf = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	*(*int32)(unsafe.Add(a, uint32(cf+144))) = 2
	m.G0 = at + a3
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	P = O
	Q = cg
	R = l + 8
	goto v
w:
	C = 0
	ci = m.G1
	if ci == 2 {
		goto al
	}
	S = Q
	T = R
	U = C
	a5 = C
	au = C
	a6 = C
am:
	ct = m.G1
	if ct == 2 {
		goto an
	}
	av = C
ao:
	cA = m.G1
	if cA == 0 {
		goto ap
	}
	V = a5
	W = a6
aq:
	cC = m.G1
	a8 = 0
	if base.B2i32(cC == a8)|base.B2i32(av == a8) != 0 {
		goto ar
	}
	D = U
as:
	cF = m.G1
	cG = m.G1
	if cG != 0 {
		goto at
	}
	a9 = base.B2i32(D == 2)
au:
	if a9 != 0 {
		goto av
	}
	ba = 1
aw:
	if ba == 0 {
		aw = V
		goto e
	}
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(av == 1) != 0 {
		goto ax
	}
	X = au
ay:
	cK = m.G1
	if cK == 0 {
		goto az
	}
	bf = V
aA:
	aw = bf
e:
	cO = m.G1
	if cO == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bj = 1
	cY = m.G1
	if cY == bj {
		f = c
		g = P
		h = r
		i = Q
		j = R
		k = bj
		goto a
	}
	bk = bi
	goto x
al:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 24
	cm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	co = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	S = cn
	T = cs
	U = co
	a5 = cp
	au = cr
	a6 = cq
	goto am
g:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bh
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = au
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	bi = 0
	goto f
an:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	av = cz
	goto ao
ap:
	cB = m.G0
	a7 = cB - 16
	m.G0 = a7
	V = 0
	W = a7
	goto aq
ar:
	m.StepsLeft = b - 1
	cD = Fn6534(m, S, U)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		bg = U
		bh = 0
		goto g
	}
	D = cD
	goto as
at:
	a9 = S
	goto au
av:
	ba = cF
	goto aw
ax:
	m.StepsLeft = b - 1
	cI = Fn4021(m, D, 18074828)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cJ = m.G1
	if cJ == bb {
		bg = D
		bh = bb
		goto g
	}
	X = cI
	goto ay
az:
	bc = *(*int32)(unsafe.Add(a, uint32(X)))
	if T != 0 {
		goto aC
	}
aD:
	bd = -1
	if bc == bd {
		goto aE
	}
	be = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = be
	cN = *(*int32)(unsafe.Add(a, uint32(be+28)))
	*(*int32)(unsafe.Add(a, uint32(cN+144))) = D
	bf = bc
	goto aA
aC:
	cL = *(*int32)(unsafe.Add(a, uint32(X+4)))
	*(*int32)(unsafe.Add(a, uint32(T))) = cL
	goto aD
aE:
	cM = *(*int32)(unsafe.Add(a, uint32(X+8)))
	*(*int32)(unsafe.Add(a, _consts[52])) = cM
	aw = bd
	goto e
aB:
	m.G0 = W + 16
	bi = aw
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	goto z
A:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Y = base.B2i32(c1&2 == 0)
	goto B
C:
	if Y != 0 {
		n = v
		I = Y
		o = w
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	ax = base.B2i32(aa == 0)
	if aa == 0 {
		bB = c
		aH = Z
		aI = aa
		aJ = ax
		aK = d
		goto T
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	bm = base.B2i32(bl < 0)
	if bl < 0 {
		n = Z
		I = bm
		o = ax
		goto c
	}
	x = Z
	ay = bm
	E = ax
	goto D
E:
	m.StepsLeft = b - 1
	c4 = Fn5057(m, x)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		f = c
		g = x
		h = ay
		i = E
		j = d
		k = 2
		goto a
	}
	F = c4
	goto F
G:
	if F == 0 {
		n = x
		I = F
		o = E
		goto c
	}
	ab = F + 16
	c7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c7 == 0 {
		n = x
		I = ab
		o = E
		goto c
	}
	c8 = m.G0
	bn = 16
	az = c8 - bn
	m.G0 = az
	bo = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bo
	c9 = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	*(*int32)(unsafe.Add(a, uint32(c9+144))) = 2
	m.G0 = az + bn
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = da
	ad = ab
	ae = l + 12
	goto H
I:
	G = 0
	dc = m.G1
	if dc == 2 {
		goto aF
	}
	af = ac
	ag = ae
	ah = G
	bp = G
	aA = G
	bq = G
aG:
	dn = m.G1
	if dn == 2 {
		goto aH
	}
	aB = G
aI:
	du = m.G1
	if du == 0 {
		goto aJ
	}
	bs = bp
	ai = bq
aK:
	dw = m.G1
	bt = 0
	if base.B2i32(dw == bt)|base.B2i32(aB == bt) != 0 {
		goto aL
	}
	H = ah
aM:
	dz = m.G1
	dA = m.G1
	if dA != 0 {
		goto aN
	}
	bu = base.B2i32(H == 2)
aO:
	if bu != 0 {
		goto aP
	}
	bv = 1
aQ:
	if bv == 0 {
		goto d
	}
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(aB == 1) != 0 {
		goto aR
	}
	aj = aA
aS:
	dE = m.G1
	if dE == 0 {
		goto aT
	}
d:
	dJ = m.G1
	if dJ == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dT = m.G1
	if dT == 1 {
		f = c
		g = ac
		h = ad
		i = ae
		j = d
		k = 3
		goto a
	}
	goto J
aF:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 24
	dg = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	di = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	af = dh
	ag = dm
	ah = di
	bp = dj
	aA = dl
	bq = dk
	goto aG
i:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bz
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(z))) = af
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aA
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 24
	goto h
aH:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aB = dt
	goto aI
aJ:
	dv = m.G0
	br = dv - 16
	m.G0 = br
	bs = 0
	ai = br
	goto aK
aL:
	m.StepsLeft = b - 1
	dx = Fn6534(m, af, ah)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		by = ah
		bz = 0
		goto i
	}
	H = dx
	goto aM
aN:
	bu = af
	goto aO
aP:
	bv = dz
	goto aQ
aR:
	m.StepsLeft = b - 1
	dC = Fn4021(m, H, 18074828)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dD = m.G1
	if dD == bw {
		by = H
		bz = bw
		goto i
	}
	aj = dC
	goto aS
aT:
	dF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ag != 0 {
		goto aV
	}
aW:
	if dF == -1 {
		goto aX
	}
	bx = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bx
	dI = *(*int32)(unsafe.Add(a, uint32(bx+28)))
	*(*int32)(unsafe.Add(a, uint32(dI+144))) = H
	goto d
aV:
	dG = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = dG
	goto aW
aX:
	dH = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	*(*int32)(unsafe.Add(a, _consts[52])) = dH
	goto d
aU:
	m.G0 = ai + 16
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	goto L
M:
	aC = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aC != 0 {
		aL = c
		aM = n
		am = aC
		aN = o
		aO = d
		goto Z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if bA != 0 {
		aS = bA
		bI = n
		bJ = aC
		bK = o
		bL = d
		goto af
	}
	m.G0 = l + 16
	m.StepsLeft = b
	return 2
O:
	dX = *(*int32)(unsafe.Add(a, _consts[64]))
	ak = dX
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3993(m, ak, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		f = ak
		g = aD
		h = aE
		i = aF
		j = aG
		k = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	d2 = *(*int32)(unsafe.Add(a, _consts[64]))
	al = d2
	goto V
W:
	m.StepsLeft = b - 1
	Fn3993(m, al, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		f = al
		g = aH
		h = aI
		i = aJ
		j = aK
		k = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	d7 = *(*int32)(unsafe.Add(a, uint32(aL+44)))
	an = d7
	goto ab
ac:
	d9 = m.G1
	if d9 == 2 {
		goto aY
	}
	ao = an
	aP = am
aZ:
	eg = m.G1
	if eg == 2 {
		goto a0
	}
	aQ = 0
a1:
	en = m.G1
	bD = 0
	if base.B2i32(en == bD)|base.B2i32(aQ == bD) != 0 {
		goto a2
	}
	aR = ao
a3:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aQ == 1) != 0 {
		goto a4
	}
a5:
	es = m.G1
	if es == 0 {
		goto a6
	}
a7:
	eC = m.G1
	if eC == 1 {
		f = an
		g = aM
		h = am
		i = aN
		j = aO
		k = 6
		goto a
	}
	goto ad
aY:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 8
	ed = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(bC)))
	ef = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ao = ee
	aP = ef
	goto aZ
j:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bG
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bF
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aP
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	goto a7
a0:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	aQ = em
	goto a1
a2:
	m.StepsLeft = b - 1
	eo = Fn4092(m, ao, aP)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		bF = ao
		bG = 0
		goto j
	}
	aR = eo
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4122(m, aR)
	a = m.M
	b = m.StepsLeft
	bE = 1
	er = m.G1
	if er == bE {
		bF = aR
		bG = bE
		goto j
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	eF = *(*int32)(unsafe.Add(a, _consts[67]))
	aT = eF
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3993(m, aT, 16897345, l)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = aT
		g = bI
		h = bJ
		i = bK
		j = bL
		k = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	aT = Fn5417(m, d, t, g, o, 2, p)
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
	Fn5427(m, d, c, C)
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
func Fn5475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ay, az, aA, aB, aC, g, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var k, d, e, E, u, A, W, X, Y, aM, aN, aO, aP, aQ, aR, aS int32
	var i, aT, aU, Z, aa, ab, f, c, l, aV, aW, aX, ac, aY, aZ, ad int32
	var P, a0, a1, a2, B, a3, ae, a4, af, a5, a6, a7, a8, a9, ba, bb int32
	var F, bc, bd, be, bf, bg, bh, bi, bj, ag, bk, bl, ah, bm, bn, bo int32
	var bp, bq, br, ai, bs, bt, bu, bv, bw, aj, bx, Q, by, ak, bz, G int32
	var al, R, S, bA, bB, bC, bD, bE, bF, bG, bH, H, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, am, bQ, bR, an, bS, bT, bU, bV, bW, bX, ao, bY int32
	var bZ, b0, b1, b2, ap, aq, b3, ar, n, C, b4, v, b5, b6, b7, I int32
	var b8, b9, ca, J, cb, as, cc, cd, K, T, L, ce, at, cf, cg, U int32
	var ch, w, j, x, y, D, ci, cj, ck, cl, cm, N, V, cn, au, co int32
	var cp, av, O, cq, aw, ax, cr, o, p, q, r, s, t, cs, ct, cu int32
	var cv, cw, cx, h, cy, cz, cA int32
	z = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	k = l0
	d = l1
	e = l2
	E = l3
	u = l4
	A = l5
	W = z
	X = z
	Y = z
h:
	aM = m.G1
	if aM == 2 {
		goto i
	}
	i = z
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	ab = z
	f = W
	c = X
	l = Y
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	P = u
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	B = P
p:
	a3 = m.G1
	if B != 0 {
		goto q
	}
	ae = 1
r:
	if ae != 0 {
		goto s
	}
	ak = B
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
	R = ak
	S = c
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	ar = R
x:
	n = ar
	C = S
b:
	b4 = m.G1
	if b4 != 0 {
		goto y
	}
	v = l + 12
z:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	I = n
B:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
	J = d
D:
	cb = m.G1
	if cb == 0 {
		goto E
	}
	K = e
	T = I
	L = f
F:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
	U = J
H:
	ch = m.G1
	if ch == 0 {
		O = U
		goto I
	}
	w = U
	j = K
	x = T
	y = L
	D = v
c:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(i == 5) != 0 {
		goto J
	}
K:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	N = w
	V = j
M:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(i == 6) != 0 {
		goto N
	}
	av = N
O:
	O = av
I:
	cq = m.G1
	if cq == 0 {
		goto P
	}
d:
	cr = m.G1
	if cr == 0 {
		goto Q
	}
R:
	m.StepsLeft = b
	return
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 36
	aC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+32))
	k = aD
	d = aE
	e = aF
	E = aG
	u = aH
	A = aI
	W = aL
	X = aJ
	Y = aK
	goto h
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = t
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = r
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 36
	m.StepsLeft = b
	return
i:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	i = aS
	goto j
k:
	aU = m.G0
	Z = aU - 16
	m.G0 = Z
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	ab = base.B2i32(aa&8192 == 0)
	f = d + 24
	c = aa
	l = Z
	goto l
m:
	if ab == 0 {
		goto S
	}
T:
	if u != 0 {
		goto d
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ad
	P = base.B2i32(c&2176 == ad)
	goto n
S:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW != 1 {
		w = d
		j = e
		x = u
		y = f
		D = c
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if aY != 48 {
		w = d
		j = e
		x = u
		y = f
		D = c
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac+2))))
	if aZ&4 == 0 {
		w = d
		j = e
		x = u
		y = f
		D = c
		goto c
	}
	goto T
o:
	if P == 0 {
		goto U
	}
	if c&512 != 0 {
		goto V
	}
	B = base.B2i32(c&64 == 0)
	goto p
U:
	a1 = *(*int32)(unsafe.Add(a, _consts[57]))
	n = a1
	C = c
	goto b
V:
	a2 = *(*int32)(unsafe.Add(a, _consts[68]))
	n = a2
	C = c
	goto b
q:
	ae = a3
	goto r
s:
	a4 = m.G1
	af = 0
	if base.B2i32(a4 == af)|base.B2i32(i == af) != 0 {
		goto W
	}
	Q = B
X:
	by = m.G1
	if by == 0 {
		n = Q
		C = c
		goto b
	}
	ak = Q
	goto t
W:
	a5 = m.G1
	if a5 == 2 {
		goto Y
	}
	F = 10
Z:
	bc = m.G1
	bd = m.G1
	if bd == 2 {
		goto aa
	}
	ag = 0
ab:
	if base.B2i32(bc == 0)|base.B2i32(ag == 0) != 0 {
		goto ac
	}
	ah = F
ad:
	bm = m.G1
	if bm == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bx = m.G1
	if bx == 1 {
		o = d
		p = e
		q = B
		r = f
		s = c
		t = 0
		goto a
	}
	Q = aj
	goto X
Y:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	F = bb
	goto Z
af:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + ai
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = F
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + ai
	aj = 0
	goto e
aa:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ag = bj
	goto ab
ac:
	m.StepsLeft = b - 1
	bk = Fn3590(m, F)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto af
	}
	ah = bk
	goto ad
ae:
	aj = ah
	goto e
u:
	G = 0
	al = base.B2i32(c&256 == G)
	if c&256 == G {
		n = G
		C = al
		goto b
	}
	R = G
	S = al
	goto v
w:
	bB = m.G1
	if bB == 2 {
		goto ag
	}
	H = 11
ah:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto ai
	}
	am = 0
aj:
	if base.B2i32(bI == 0)|base.B2i32(am == 0) != 0 {
		goto ak
	}
	an = H
al:
	bS = m.G1
	if bS == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	b3 = m.G1
	if b3 == aq {
		o = d
		p = e
		q = R
		r = f
		s = S
		t = aq
		goto a
	}
	ar = ap
	goto x
ag:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	H = bH
	goto ah
an:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + ao
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = H
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + ao
	ap = 0
	goto f
ai:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	am = bP
	goto aj
ak:
	m.StepsLeft = b - 1
	bQ = Fn3590(m, H)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto an
	}
	an = bQ
	goto al
am:
	ap = an
	goto f
y:
	v = C
	goto z
A:
	m.StepsLeft = b - 1
	b6 = Fn5607(m, k, A, f, v, n)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		o = d
		p = e
		q = n
		r = f
		s = v
		t = 2
		goto a
	}
	I = b6
	goto B
C:
	m.StepsLeft = b - 1
	b9 = Fn5608(m, k, A, d, I)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		o = d
		p = e
		q = I
		r = f
		s = v
		t = 3
		goto a
	}
	J = b9
	goto D
E:
	as = e + 4
	cc = *(*int32)(unsafe.Add(a, uint32(as)))
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	K = cd
	T = as
	L = cc
	goto F
G:
	at = 1
	m.StepsLeft = b - 1
	cf = Fn5417(m, k, K, L, 7, at, l)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == at {
		o = J
		p = K
		q = T
		r = L
		s = v
		t = 4
		goto a
	}
	U = cf
	goto H
J:
	m.StepsLeft = b - 1
	Fn5477(m, k, w, y, j, E, A)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		o = w
		p = j
		q = x
		r = y
		s = D
		t = 5
		goto a
	}
	goto K
L:
	if x == 0 {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	cm = *(*int32)(unsafe.Add(a, uint32(j+4)))
	N = cl
	V = cm
	goto M
N:
	au = 0
	m.StepsLeft = b - 1
	co = Fn5414(m, k, N, V, 9, au, au)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		o = N
		p = V
		q = x
		r = y
		s = D
		t = 6
		goto a
	}
	av = co
	goto O
P:
	aw = E + 12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = ax
	*(*int32)(unsafe.Add(a, uint32(aw))) = O
	*(*int32)(unsafe.Add(a, uint32(ax+4))) = O
	goto d
Q:
	m.G0 = l + 16
	goto R
}
func Fn5584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aW, aX, aY, aZ, a0, d, a1, a2, a3, a4, a5, a6, a7, a8, t int32
	var g, Q, R, ao, ap, S, T, a9, ba, bb, bc, bd, be, bf, p, bg int32
	var bh, u, H, h, I, bi, aq, bj, bk, ar, as, at, au, av, e, q int32
	var v, i, j, r, bl, w, U, bm, aw, bn, ax, ay, az, V, W, aA int32
	var aB, aC, aD, aE, X, aF, aG, bo, aH, aI, aJ, Y, Z, bp, aK, aL int32
	var aM, bq, br, aa, x, k, s, l, bs, bt, y, bu, bv, aN, bw, ab int32
	var bx, J, n, by, aO, bz, bA, bB, bC, bD, K, bE, bF, bG, bH, L int32
	var ac, ad, aP, bI, bJ, bK, bL, bM, bN, bO, aQ, bP, bQ, ae, bR, aR int32
	var bS, bT, aS, bU, bV, bW, bX, bY, bZ, b0, N, b1, b2, b3, aT, b4 int32
	var c, b5, b6, b7, O, b8, aU, af, b9, ca, cb, aV, P, ag, ah, cc int32
	var ai, aj, ak, al, am, cd, ce, an, cf, cg, ch, z, A, B, C, D int32
	var E, F, G, ci, cj, ck, cl, cm, cn, f, co, cp, cq int32
	o = 0
	aW = m.G1
	if aW == 2 {
		goto h
	}
	t = l0
	g = l1
	Q = l2
	R = o
	ao = o
	ap = o
	S = o
	T = o
i:
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	p = o
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	H = Q
	h = ao
	I = ap
m:
	bi = m.G1
	aq = 0
	if base.B2i32(bi == aq)|base.B2i32(p == aq) != 0 {
		goto n
	}
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	e = t
	q = H
	v = R
	i = I
	j = S
	r = T
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	x = e
	k = q
	s = v
	l = i
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	y = g
u:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
	ab = x
w:
	bx = m.G1
	if bx == 0 {
		P = ab
		ag = y
		ah = k
		goto b
	}
	J = ab
	n = y
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
	c = J
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	af = k
B:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(p == 3) != 0 {
		goto C
	}
	aV = c
D:
	P = aV
	ag = n
	ah = af
b:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	ai = P
	aj = ag
	ak = ah
	al = s
	am = l
c:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	an = ai
G:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(p == 4) != 0 {
		goto H
	}
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 32
	a0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = a1
	g = a8
	Q = a2
	R = a3
	ao = a4
	ap = a5
	S = a6
	T = a7
	goto i
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = G
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = F
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 32
	m.StepsLeft = b
	return 0
j:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	p = bf
	goto k
l:
	bh = m.G0
	u = bh - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Q
	H = u + 4
	h = u
	I = u + 12
	goto m
n:
	m.StepsLeft = b - 1
	Fn5585(m, H, t, I)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		z = t
		A = g
		B = H
		C = R
		D = I
		E = S
		F = T
		G = 0
		goto a
	}
	goto o
p:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(t - -64)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = ar + at
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	e = av
	q = as
	v = av & 1
	i = ar
	j = at
	r = au
	goto q
r:
	if v == 0 {
		goto K
	}
	aw = i + 1
	bn = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(bn) < uint32(aw) {
		ai = e
		aj = g
		ak = q
		al = v
		am = i
		goto c
	}
	Y = int32(uint32(e) >> 1)
	Z = aw
d:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = 0
	if aK < aL {
		aa = aL
		goto e
	}
	aM = aK & 16777215
	bq = *(*int32)(unsafe.Add(a, _consts[60]))
	if bq <= aM {
		aa = 0
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(aM<<4)+uint32(_consts[61])))
	aa = br
e:
	x = j + Z
	k = Y
	s = base.B2i32(bp&192 != 64)
	l = aa
	goto s
L:
	ax = w - 1
	ay = 3
	az = ax & ay
	if uint32(w-2) < uint32(ay) {
		goto M
	}
	V = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = V + 4
	if ax&-4 != W {
		V = W
		goto N
	}
	aA = *(*int32)(unsafe.Add(a, uint32(W+r-3)))
	aB = 16711935
	aC = base.I32_rotr(aA&aB, int32(8)) | base.I32_rotr(aA, int32(24))&aB
	if az == 0 {
		Y = aC
		Z = U
		goto d
	}
	aD = aC
	aE = V + 5
O:
	X = j + (aE + i)
	aF = aD
	aG = az
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aH = bo | aF<<8
	aI = 1
	aJ = aG - aI
	if aJ != 0 {
		X = X + aI
		aF = aH
		aG = aJ
		goto P
	}
	Y = aH
	Z = U
	goto d
K:
	if e != 0 {
		goto Q
	}
	w = 9
R:
	U = w + i
	bm = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(U) <= uint32(bm) {
		goto L
	}
	ai = e
	aj = g
	ak = q
	al = v
	am = i
	goto c
Q:
	w = base.I32_ctz(e) + 1
	goto R
M:
	aD = int32(uint32(e) >> (uint(w) % 32))
	aE = 1
	goto O
t:
	if s != 0 {
		J = x
		n = g
		goto x
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y = bt
	goto u
v:
	m.StepsLeft = b - 1
	bv = Fn7683(m, x, k, l, y)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bw = m.G1
	if bw == aN {
		z = x
		A = y
		B = k
		C = s
		D = l
		E = j
		F = r
		G = aN
		goto a
	}
	ab = bv
	goto w
y:
	aO = 0
	bz = m.G1
	if bz == 2 {
		goto S
	}
	L = J
	ac = k
	ad = l
	aP = aO
T:
	bI = m.G1
	if bI == 2 {
		goto U
	}
	aQ = aO
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
	ae = aP
X:
	bR = m.G1
	aR = 0
	if base.B2i32(bR == aR)|base.B2i32(aQ == aR) != 0 {
		goto Y
	}
	aS = L
Z:
	bU = m.G1
	if bU == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b4 = m.G1
	if b4 == 1 {
		z = J
		A = n
		B = k
		C = s
		D = l
		E = j
		F = r
		G = 2
		goto a
	}
	c = aT
	goto z
S:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	bF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bE
	ac = bF
	ad = bG
	aP = bH
	goto T
ab:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	aT = 0
	goto f
U:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aQ = bO
	goto V
W:
	bQ = *(*int32)(unsafe.Add(a, _consts[8]))
	ae = bQ
	goto X
Y:
	m.StepsLeft = b - 1
	bS = Fn7527(m, ae, L, ac, ad)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto ab
	}
	aS = bS
	goto Z
aa:
	aT = aS
	goto f
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 | b7&-3145729
	O = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if O < 0 {
		goto ac
	}
	aU = O
ad:
	if aU&64 == 0 {
		P = c
		ag = n
		ah = O
		goto b
	}
	af = O
	goto B
ac:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
g:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aU = b8
	goto ad
C:
	m.StepsLeft = b - 1
	ca = Fn7526(m, c)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		z = c
		A = n
		B = af
		C = s
		D = l
		E = j
		F = r
		G = 3
		goto a
	}
	aV = ca
	goto D
E:
	m.G0 = h + 16
	m.StepsLeft = b
	return P
F:
	ce = *(*int32)(unsafe.Add(a, _consts[7]))
	an = ce
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, an, 16889301, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		z = an
		A = aj
		B = ak
		C = al
		D = am
		E = j
		F = r
		G = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5645(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bp = Fn4592(m, 24)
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
	bz = Fn4592(m, 40)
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
func Fn5963(m *base.Module, l0 int32, l1 int32) int32 {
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
	ff = Fn6098(m, e)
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
	fB = *(*int32)(unsafe.Add(a, _consts[21]))
	aE = fB
	aF = cV ^ O - cV
	goto aL
aM:
	bR = 1
	m.StepsLeft = b - 1
	fD = Fn3252(m, aE, bR, bR)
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
	gd = Fn3335(m, s, da, f)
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
	gg = Fn3267(m, aM)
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
	gk = Fn6098(m, f)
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
	gq = Fn3328(m, aN, aP, aQ, aO)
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
	gt = Fn3267(m, aR)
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
	g1 = *(*int32)(unsafe.Add(a, _consts[21]))
	aV = g1
	aW = dn ^ Y - dn
	goto bu
bv:
	b5 = 1
	m.StepsLeft = b - 1
	g3 = Fn3252(m, aV, b5, b5)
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
	hz = *(*int32)(unsafe.Add(a, _consts[21]))
	aX = hz
	aY = dw ^ Z - dw
	goto bI
bJ:
	cc = 1
	m.StepsLeft = b - 1
	hB = Fn3252(m, aX, cc, cc)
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
	id = Fn3335(m, x, dN, g)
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
	ih = Fn3267(m, a6)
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
	il = Fn6098(m, g)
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
	iq = Fn3328(m, a7, bb, ba, a9)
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
	it = Fn3267(m, bc)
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
	iX = *(*int32)(unsafe.Add(a, _consts[21]))
	bg = iX
	goto cr
cs:
	co = 1
	m.StepsLeft = b - 1
	iZ = Fn3252(m, bg, co, co)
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
	jz = Fn3335(m, y, ed, h)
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
	jC = Fn3267(m, bn)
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
	jG = Fn6098(m, h)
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
	jL = Fn3328(m, bo, bs, br, bq)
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
	jO = Fn3267(m, bt)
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
	kk = *(*int32)(unsafe.Add(a, _consts[21]))
	bw = kk
	bx = et ^ ar - et
	goto c8
c9:
	cB = 1
	m.StepsLeft = b - 1
	km = Fn3252(m, bw, cB, cB)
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
	k0 = Fn3335(m, A, eM, i)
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
	k3 = Fn3267(m, bF)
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
	k7 = Fn6098(m, i)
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
	lc = Fn3328(m, bG, bI, bJ, bH)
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
	lf = Fn3267(m, bK)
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
func Fn5965(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, an, ao, ap, aq, ar, as, at, f, au, av, aw, ax, ay, az, aA int32
	var n, aB, z, aC, A, B, o, C, aD, D, aE, aF, aG, aH, aI, E int32
	var aJ, aK, d, F, aL, aM, aN, aO, aP, aQ, aR, p, aS, G, h, H int32
	var aT, aU, aV, q, c, I, J, g, K, L, N, aW, r, aX, aY, aZ int32
	var s, O, P, Q, R, t, S, T, a0, U, V, k, W, X, a1, l int32
	var i, a2, Y, u, a3, a4, e, a5, Z, a6, aa, ab, ac, a7, a8, v int32
	var a9, ad, ba, bb, ae, af, ag, bc, bd, be, bf, bg, bh, ah, bi, bj int32
	var bk, w, bl, x, bm, ai, bn, bo, y, bp, aj, bq, br, ak, al, bs int32
	var bt, bu, bv, bw, am, bx, by, bz, bA, bB int32
	j = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	f = l0
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	n = j
g:
	aB = m.G1
	z = 1
	aC = m.G1
	if aC != 0 {
		goto h
	}
	A = f & z
i:
	B = 0
	if aB|base.B2i32(A == B) == B {
		goto j
	}
	aD = m.G1
	D = 0
	if base.B2i32(aD == D)|base.B2i32(n == D) != 0 {
		goto k
	}
	x = f
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	ai = x
n:
	bn = m.G1
	if bn == 0 {
		goto o
	}
	y = ai
p:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	f = at
	goto e
b:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = al
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + am
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ak
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + am
	m.StepsLeft = b
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	n = aA
	goto g
h:
	A = z
	goto i
j:
	o = f >> 1
	if o < 0 {
		ai = o
		goto n
	}
	C = 1
	m.StepsLeft = b
	return base.I32_popcnt(o)<<(uint(C)%32) | C
k:
	aE = m.G1
	if aE == 2 {
		goto t
	}
	d = f
	F = j
u:
	aL = m.G1
	if aL == 2 {
		goto v
	}
	p = j
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	h = F
	H = j
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	l = d
	i = h
A:
	a2 = m.G1
	Y = 0
	if base.B2i32(a2 == Y)|base.B2i32(p == Y) != 0 {
		goto B
	}
	e = l
C:
	a5 = m.G1
	if a5 == 0 {
		goto D
	}
	ab = e
	ac = i
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
	v = ab
G:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(p == 1) != 0 {
		goto H
	}
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bl = m.G1
	if bl == 1 {
		ak = f
		al = 0
		goto b
	}
	x = w
	goto l
t:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = aJ
	F = aK
	goto u
c:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ag
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	w = 0
	goto a
v:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	p = aR
	goto w
x:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	h = G
	H = base.B2i32(G&8192 == 0)
	goto y
z:
	if H != 0 {
		ab = d
		ac = h
		goto E
	}
	if h&16384 == 0 {
		goto K
	}
	q = d + 12
	c = int32(uint32(h)>>15) & 511
L:
	if c == 0 {
		goto M
	}
	I = c & 3
	J = 0
	if 4 <= uint32(c) {
		goto N
	}
	Q = J
	R = c
O:
	t = q + R<<2 - 4
	S = Q
	T = I
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	U = S + base.I32_popcnt(a0)
	V = T - 1
	if V != 0 {
		t = t - 4
		S = U
		T = V
		goto P
	}
	k = U
Q:
	if 1073741823 < uint32(k) {
		goto R
	}
	W = k
S:
	X = 1
	w = W<<(uint(X)%32) | X
	goto a
R:
	a1 = *(*int32)(unsafe.Add(a, _consts[21]))
	l = a1
	i = k
	goto A
K:
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(d+12)))
	q = aU
	c = aV
	goto L
M:
	W = 0
	goto S
N:
	g = q + c<<2 - 16
	K = J
	L = c
	N = c & -4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	r = 4
	aX = *(*int32)(unsafe.Add(a, uint32(g+r)))
	aY = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	s = base.I32_popcnt(aW) + (base.I32_popcnt(aX) + (base.I32_popcnt(aY) + (base.I32_popcnt(aZ) + K)))
	O = L - r
	P = N - r
	if P != 0 {
		g = g - 16
		K = s
		L = O
		N = P
		goto T
	}
	if I == 0 {
		k = s
		goto Q
	}
	Q = s
	R = O
	goto O
B:
	u = 1
	m.StepsLeft = b - 1
	a3 = Fn3252(m, l, u, u)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == u {
		ae = l
		af = i
		ag = 0
		goto c
	}
	e = a3
	goto C
D:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z&16384 != 0 {
		goto U
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = i
	aa = 1
V:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aa
	w = e
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(e))) = Z&-16744449 | 32768
	aa = i
	goto V
F:
	a8 = *(*int32)(unsafe.Add(a, _consts[17]))
	v = a8
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16805206, 0)
	a = m.M
	b = m.StepsLeft
	ad = 1
	ba = m.G1
	if ba == ad {
		ae = v
		af = ac
		ag = ad
		goto c
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b
	return x
o:
	bo = *(*int32)(unsafe.Add(a, _consts[17]))
	y = bo
	goto p
q:
	m.StepsLeft = b - 1
	Fn3993(m, y, 16805206, 0)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bq = m.G1
	if bq == aj {
		ak = y
		al = aj
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var c, g, w, x, L, ap, aq, ar, N, bg, bh, bi, bj, bk, bl, bm int32
	var j, bn, bo, as, O, d, bp, P, bq, br, at, Q, au, bs, R, y int32
	var bt, av, z, S, A, bu, aw, T, bv, bw, bx, by, bz, ax, bA, bB int32
	var k, ay, bC, bD, bE, bF, bG, bH, bI, U, bJ, az, B, aA, bK, C int32
	var bL, aB, bM, bN, V, bO, p, aC, bP, bQ, W, bR, bS, aD, bT, aE int32
	var bU, aF, aG, aH, bV, bW, bX, bY, bZ, b0, aI, b1, b2, b3, X, b4 int32
	var Y, b5, aJ, aK, aL, Z, aa, ab, aM, b6, ac, ad, ae, b7, b8, aN int32
	var aO, h, af, D, l, b9, aP, ag, ah, ca, aQ, aR, E, ai, aj, ak int32
	var al, cb, aS, cc, cd, aT, am, i, n, F, ce, an, cf, cg, ch, G int32
	var ci, aU, cj, ck, aV, cl, aW, H, I, cm, cn, J, co, cp, cq, aX int32
	var cr, aY, cs, K, ct, cu, cv, ao, cw, aZ, a0, a1, cx, cy, q, r int32
	var s, t, u, v, cz, cA, cB, cC, cD, cE, f, cF, cG, cH int32
	o = 0
	a2 = m.G1
	if a2 == 2 {
		goto f
	}
	c = l0
	g = l1
	w = l2
	x = l3
	L = l4
	ap = o
	aq = o
	ar = o
	N = o
g:
	bg = m.G1
	if bg == 2 {
		goto h
	}
	j = o
i:
	bn = m.G1
	if bn == 0 {
		goto j
	}
	O = ap
	d = aq
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	z = O
	S = ar
	A = N
m:
	bu = m.G1
	aw = 0
	if base.B2i32(bu == aw)|base.B2i32(j == aw) != 0 {
		goto n
	}
	Y = S
o:
	b5 = m.G1
	if b5 == 0 {
		goto p
	}
	aK = z
	aL = A
q:
	Z = aK
	aa = Y
	ab = aL
r:
	aM = 0
	b6 = m.G1
	if b6 == aM {
		h = Z
		af = aa
		D = ab
		l = aM
		goto s
	}
	ac = Z
	ad = aa
	ae = ab
d:
	b7 = m.G1
	if b7 != 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = b8
	aO = 1
u:
	h = ac
	af = ad
	D = aN
	l = aO
s:
	b9 = m.G1
	if b9 == 0 {
		goto v
	}
	aQ = l
	aR = g
w:
	E = aQ
	ai = aR
	aj = h
	ak = af
	al = D
x:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
	aT = E
	am = ai
	i = aj
	n = ak
	F = al
B:
	ce = m.G1
	if ce != 0 {
		goto C
	}
	an = base.B2i32(n == 2)
D:
	cf = m.G1
	if cf == 0 {
		goto E
	}
	G = an
F:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	aV = G
H:
	cl = m.G1
	if cl == 0 {
		goto I
	}
	H = aV
	I = am
J:
	cm = m.G1
	if cm == 0 {
		goto K
	}
	J = H
L:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
N:
	cq = m.G1
	if cq == 0 {
		goto O
	}
	aX = J
P:
	cr = m.G1
	if cr == 0 {
		goto Q
	}
	K = aX
R:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(j == 4) != 0 {
		goto S
	}
T:
	cv = m.G1
	if cv == 0 {
		goto U
	}
	ao = K
V:
	cw = m.G1
	if cw == 0 {
		goto W
	}
	a0 = ao
X:
	a1 = a0
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
b:
	cy = m.G1
	if cy == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 36
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	be = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = a7
	g = bf
	w = a8
	x = a9
	L = ba
	ap = bb
	aq = bc
	ar = bd
	N = be
	goto g
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = v
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 36
	m.StepsLeft = b
	return 0
h:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	j = bm
	goto i
j:
	bo = m.G0
	as = bo - 16
	m.G0 = as
	O = base.B2i32(c <= 0)
	d = as
	goto k
l:
	if O == 0 {
		goto ab
	}
	y = 0
	bt = base.B2i32(c < y)
	if c < y {
		E = c
		ai = g
		aj = y
		ak = bt
		al = N
		goto x
	}
	av = 2
	Z = y
	aa = av
	ab = av
	goto r
ac:
	z = bq
	S = P
	A = R
	goto m
ab:
	P = 2
	bq = *(*int32)(unsafe.Add(a, uint32(c<<(uint(P)%32)+g-4)))
	br = m.G0
	at = 16
	Q = br - at
	m.G0 = Q
	au = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = au
	bs = *(*int32)(unsafe.Add(a, uint32(au+8)))
	m.StepsLeft = b - 1
	R = Fn8587(m, bs)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + at
	if R != 0 {
		goto ac
	}
	ac = c
	ad = P
	ae = R
	goto d
n:
	T = 0
	bv = m.G1
	if bv == 2 {
		goto ad
	}
	k = z
	ay = T
ae:
	bC = m.G1
	if bC == 2 {
		goto af
	}
	U = T
ag:
	bJ = m.G1
	if bJ == 0 {
		goto ah
	}
	B = ay
	aA = T
ai:
	bK = m.G1
	if bK == 0 {
		goto aj
	}
	C = B
ak:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)|base.B2i32(U == aB) != 0 {
		goto al
	}
	V = k
am:
	bO = m.G1
	if bO == 0 {
		goto an
	}
	p = V
	aC = C
ao:
	bP = m.G1
	if bP == 0 {
		goto ap
	}
	W = aC
aq:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(U == 1) != 0 {
		goto ar
	}
	aE = p
as:
	bU = m.G1
	if bU == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		q = c
		r = g
		s = z
		t = S
		u = A
		v = 0
		goto a
	}
	Y = X
	goto o
ad:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	bB = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	k = bA
	ay = bB
	goto ae
e:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aH
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aF
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 8
	X = 0
	goto c
af:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	U = bI
	goto ag
ah:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	B = az
	aA = az & 32768
	goto ai
aj:
	if aA != 0 {
		p = k
		aC = B
		goto ao
	}
	C = int32(uint32(B)>>16) & 15
	goto ak
al:
	m.StepsLeft = b - 1
	bM = Fn4745(m, k, C)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		aF = k
		aG = C
		aH = 0
		goto e
	}
	V = bM
	goto am
an:
	X = V
	goto c
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(p+28)))
	W = bQ
	goto aq
ar:
	m.StepsLeft = b - 1
	bS = Fn4745(m, p, W)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bT = m.G1
	if bT == aD {
		aF = p
		aG = W
		aH = aD
		goto e
	}
	aE = bS
	goto as
at:
	X = aE
	goto c
p:
	aJ = c - 1
	if aJ != 0 {
		ac = aJ
		ad = Y
		ae = A
		goto d
	}
	aK = 0
	aL = 2
	goto q
t:
	aN = ae
	aO = c
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	if uint32(h) <= uint32(l) {
		goto au
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l<<2+g)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	ag = l + 1
	ah = aP
av:
	ca = base.B2i32(ag == h)
	if ag == h {
		aT = ca
		am = ah
		i = h
		n = af
		F = D
		goto B
	}
	aQ = h
	aR = ah
	goto w
au:
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	ag = l
	ah = g
	goto av
y:
	m.StepsLeft = b - 1
	Fn8601(m, E, 0, 2)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cc = m.G1
	if cc == aS {
		q = E
		r = ai
		s = aj
		t = ak
		u = al
		v = aS
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	an = aT
	goto D
E:
	if an != 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cg
	ch = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ch
	G = d + 8
	goto F
G:
	aU = 2
	m.StepsLeft = b - 1
	cj = Fn3477(m, n, G, aU, d)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		q = G
		r = am
		s = i
		t = n
		u = F
		v = aU
		goto a
	}
	aV = cj
	goto H
I:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	H = aW
	I = base.B2i32(aW == 10)
	goto J
K:
	if I != 0 {
		aX = H
		goto P
	}
	if i == 0 {
		ao = H
		goto V
	}
	cn = *(*int32)(unsafe.Add(a, _consts[17]))
	J = cn
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16890078, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		q = J
		r = I
		s = i
		t = n
		u = F
		v = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aY == 10 {
		goto b
	}
	if uint32(i) < 2 {
		a1 = aY
		goto Y
	}
	cs = *(*int32)(unsafe.Add(a, _consts[17]))
	K = cs
	goto R
S:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16890058, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		q = K
		r = I
		s = i
		t = n
		u = F
		v = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aZ == 10 {
		goto b
	}
	a0 = aZ
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(L))) = a1
	goto b
aa:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
}
func Fn6109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cu, cv, cw, cx, cy, h, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var aI, Z, aa, w, bg, bh, ab, J, ac, cI, cJ, cK, cL, cM, cN, cO int32
	var o, cP, cQ, K, bi, ad, e, j, cR, bj, aJ, cS, cT, cU, cV, cW int32
	var bk, cX, cY, ae, bl, cZ, c0, c1, c2, c3, c4, c5, bm, c6, bn, p int32
	var bo, c7, c8, c9, bp, da, db, aK, dc, bq, dd, de, df, dg, dh, di int32
	var dj, br, dk, dl, dm, bs, dn, bt, do, dp, af, dq, aL, dr, ds, dt int32
	var du, dv, aM, dw, dx, dy, ag, bu, aN, dz, dA, dB, dC, dD, dE, dF int32
	var ah, dG, dH, bv, L, dI, bw, dJ, dK, N, dL, ai, dM, aj, dN, dO int32
	var dP, ak, dQ, bx, dR, dS, al, dT, dU, dV, aO, dW, dX, dY, aP, aQ int32
	var aR, dZ, d0, d1, d2, d3, d4, aS, d5, d6, d7, by, d8, d9, aT, bz int32
	var ea, eb, aU, c, k, x, ec, d, bA, ed, bB, O, bC, bD, P, ee int32
	var bE, Q, bF, bG, R, ef, aV, S, bH, bI, T, eg, bJ, bK, f, g int32
	var l, eh, am, aW, ei, bL, bM, bN, bO, aX, aY, an, y, z, ao, bP int32
	var ej, bQ, bR, bS, bT, ek, bU, ap, U, q, el, aq, em, V, en, eo int32
	var ep, eq, er, r, es, et, eu, ev, ew, ex, ey, aZ, W, a0, bV, bW int32
	var ar, as, ez, eA, eB, eC, eD, eE, eF, at, eG, eH, bX, au, av, eI int32
	var eJ, aw, eK, bY, bZ, eL, eM, X, eN, b0, ax, eO, b1, eP, b2, eQ int32
	var A, eR, b3, eS, b4, a1, a2, eT, eU, eV, a3, eW, a4, a5, a6, a7 int32
	var a8, eX, eY, eZ, e0, e1, e2, s, e3, e4, e5, b5, e6, a9, e7, b6 int32
	var e8, b7, ba, b8, ay, e9, az, fa, b9, fb, fc, ca, cb, aA, t, u int32
	var B, fd, cc, fe, ff, fg, fh, fi, cd, fj, fk, aB, ce, fl, bb, fm int32
	var fn, fo, fp, fq, fr, fs, ft, cf, fu, fv, bc, fw, cg, fx, fy, bd int32
	var fz, fA, fB, fC, fD, fE, ch, fF, fG, fH, ci, fI, aC, fJ, fK, fL int32
	var fM, aD, fN, cj, ck, cl, fO, cm, fP, cn, aE, aF, aG, aH, fQ, co int32
	var cp, cq, cr, fR, fS, be, fT, fU, fV, C, D, E, F, G, H, fW int32
	var fX, fY, fZ, f0, f1, i, f2, f3, f4 int32
	var f5, n, cs, f6, bf, Y, ct, I float64
	v = 0
	cu = m.G1
	if cu == 2 {
		goto u
	}
	aI = l0
	Z = l1
	aa = l2
	w = l3
	bg = v
	bh = v
	ab = v
	J = v
	ac = v
	n = float64(0)
v:
	cI = m.G1
	if cI == 2 {
		goto w
	}
	o = v
x:
	cP = m.G1
	if cP == 0 {
		goto y
	}
	ad = aI
	e = bg
	j = bh
z:
	cR = m.G1
	bj = 0
	if base.B2i32(cR == bj)|base.B2i32(o == bj) != 0 {
		goto A
	}
	bt = ad
B:
	do = m.G1
	if do == 0 {
		goto C
	}
	af = bt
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
	x = ac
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
	b6 = a9
P:
	e8 = m.G1
	if e8 == 0 {
		goto Q
	}
	b8 = b6
R:
	ay = b8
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
	ca = c
	cb = U
V:
	aA = ca
	t = az
	u = cb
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
	bf = n
Z:
	fL = m.G1
	if fL == 0 {
		goto aa
	}
	cn = aC
ab:
	aE = cn
	aF = t
	aG = u
	aH = B
	Y = bf
d:
	fQ = m.G1
	if fQ == 0 {
		goto ac
	}
	co = aE
	cp = aF
	cq = aG
	cr = aH
	ct = Y
ad:
	fR = m.G1
	if fR == 0 {
		goto ae
	}
	be = co
af:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(o == 5) != 0 {
		goto ag
	}
ah:
	fV = m.G1
	if fV == 0 {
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
	f5 = *(*float64)(unsafe.Add(a, uint32(h)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = cz
	Z = cH
	aa = cA
	w = cB
	bg = cC
	bh = cD
	ab = cE
	J = cF
	ac = cG
	n = f5
	goto v
b:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = H
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = G
	*(*float64)(unsafe.Add(a, uint32(i)+36)) = I
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 44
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
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bi
	ad = K + 12
	e = K
	j = bi
	goto z
A:
	aJ = 0
	cS = m.G1
	if cS == 2 {
		goto aj
	}
	ae = ad
	bl = aJ
ak:
	cZ = m.G1
	if cZ == 2 {
		goto al
	}
	bm = aJ
am:
	c6 = m.G1
	if c6 == 0 {
		goto an
	}
	p = bl
	bo = aJ
ao:
	c7 = m.G1
	if c7 == 0 {
		goto ap
	}
aq:
	c9 = m.G1
	bp = 0
	if base.B2i32(c9 == bp)|base.B2i32(bm == bp) != 0 {
		goto ar
	}
	aK = p
as:
	dc = m.G1
	if dc == 0 {
		goto at
	}
au:
	bq = aK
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
		G = ac
		I = n
		H = 0
		goto b
	}
	bt = bs
	goto B
aj:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(bk)))
	cY = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ae = cX
	bl = cY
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
	br = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ae
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = p
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	bs = 0
	goto i
al:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bm = c5
	goto am
an:
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = bn
	bo = base.B2i32(bn == 0)
	goto ao
ap:
	if bo != 0 {
		goto j
	}
	if p&3 != 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c8&31 == 5 {
		bq = p
		goto av
	}
j:
	goto aq
ar:
	m.StepsLeft = b - 1
	da = Fn6094(m, p, 5, 16860765, 3377)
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
	bs = bq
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
	bu = aL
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
	L = bu
aD:
	dI = m.G1
	bw = 0
	if base.B2i32(dI == bw)|base.B2i32(ah == bw) != 0 {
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
	by = 1
	d8 = m.G1
	if d8 == by {
		C = af
		D = j
		E = ab
		F = J
		G = ac
		I = n
		H = by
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
	bu = dy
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
	bv = dH - 16
	m.G0 = bv
	L = bv
	goto aD
aE:
	m.StepsLeft = b - 1
	dJ = Fn3568(m, ag)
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
	aj = Fn3575(m, N)
	a = m.M
	b = m.StepsLeft
	dN = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	if dN != 1 {
		al = aj
		goto k
	}
	m.StepsLeft = b - 1
	dO = Fn3565(m, aj)
	a = m.M
	b = m.StepsLeft
	if dO != 0 {
		al = aj
		goto k
	}
	goto aT
aK:
	m.StepsLeft = b - 1
	Fn3993(m, ak, 16798089, 0)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dR = m.G1
	if dR == bx {
		aP = ak
		aQ = ai
		aR = bx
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
	dV = *(*int32)(unsafe.Add(a, _consts[71]))
	aO = dV
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3993(m, aO, 16816984, L)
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
	bz = aT + 16
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if ea&32 != 0 {
		goto aU
	}
	aU = bz
aV:
	c = aU
	k = aT
	x = base.B2i32(aU == 0)
	goto H
aU:
	eb = *(*int32)(unsafe.Add(a, uint32(bz)))
	aU = eb
	goto aV
I:
	if x != 0 {
		aA = c
		t = j
		u = k
		B = J
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if Z == 0 {
		goto m
	}
	bA = 0
	if c&3 == bA {
		goto n
	}
	if d == 0 {
		goto n
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ed == 0 {
		goto aW
	}
	bB = 1
	O = d - bB
	bC = 0
	bD = base.B2i32(O != bC)
	P = c + bB
	if P&3 == bC {
		f = P
		g = O
		l = bD
		goto a
	}
	if O == 0 {
		f = P
		g = O
		l = bD
		goto a
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ee == 0 {
		y = P
		z = O
		goto c
	}
	bE = 2
	Q = d - bE
	bF = 0
	bG = base.B2i32(Q != bF)
	R = c + bE
	if R&3 == bF {
		f = R
		g = Q
		l = bG
		goto a
	}
	if Q == 0 {
		f = R
		g = Q
		l = bG
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ef == 0 {
		y = R
		z = Q
		goto c
	}
	aV = 3
	S = d - aV
	bH = 0
	bI = base.B2i32(S != bH)
	T = c + aV
	if T&aV == bH {
		f = T
		g = S
		l = bI
		goto a
	}
	if S == 0 {
		f = T
		g = S
		l = bI
		goto a
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if eg == 0 {
		y = T
		z = S
		goto c
	}
	bJ = 4
	bK = d - bJ
	f = c + bJ
	g = bK
	l = base.B2i32(bK != 0)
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
	bL = ei ^ 0
	bM = -2139062144
	if (16843008-bL|bL)&bM != bM {
		y = am
		z = aW
		goto c
	}
	bN = 4
	bO = am + bN
	aX = aW - bN
	if 3 < uint32(aX) {
		am = bO
		aW = aX
		goto aX
	}
	aY = bO
	an = aX
p:
	if an == 0 {
		goto o
	}
	y = aY
	z = an
c:
	ao = y
	bP = z
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if 0 == ej {
		goto aZ
	}
	bQ = 1
	bR = bP - bQ
	if bR != 0 {
		ao = ao + bQ
		bP = bR
		goto aY
	}
o:
	bS = 0
a0:
	if bS == 0 {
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
	bT = base.B2i32(w == 0)
	if w == 0 {
		aE = bT
		aF = j
		aG = k
		aH = d
		Y = cs
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	aE = bT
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
	bU = d + 1
	ap = base.B2i32(uint32(bU) < 1024)
	U = bU
	q = d
	goto J
n:
	f = c
	g = d
	l = base.B2i32(d != bA)
	goto a
aW:
	y = c
	z = d
	goto c
aZ:
	bS = ao
	goto a0
a1:
	aA = c
	t = c
	u = k
	B = d
	goto h
K:
	if ap != 0 {
		b6 = ap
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
	bV = V
	bW = V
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
	au = bV
	av = bW
a7:
	eI = m.G1
	if eI == 0 {
		goto a8
	}
	aw = aZ
a9:
	eK = m.G1
	bY = 0
	if base.B2i32(eK == bY)|base.B2i32(at == bY) != 0 {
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
	A = ax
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
		G = x
		I = n
		H = 2
		goto b
	}
	a9 = b5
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
	bV = eu
	bW = ev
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
	s = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = a7
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 28
	b5 = 0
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
	bX = eH - 16
	m.G0 = bX
	au = base.B2i32(0 <= W)
	av = bX
	goto a7
a8:
	if au != 0 {
		X = aZ
		goto bd
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[17]))
	aw = eJ
	goto a9
ba:
	bZ = 0
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16966520, bZ)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		a4 = aw
		a5 = au
		a6 = ar
		a7 = as
		a8 = bZ
		goto f
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	b0 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = b0
	ax = b0
	goto bf
bg:
	b1 = 0
	m.StepsLeft = b - 1
	eP = Fn4459(m, ax, b1, 32794, 1610612736, b1, 16)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	eQ = m.G1
	if eQ == b2 {
		a4 = X
		a5 = ax
		a6 = ar
		a7 = as
		a8 = b2
		goto f
	}
	A = eP
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	b3 = A + 12
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(eS)
	b4 = A + 4
	*(*int64)(unsafe.Add(a, uint32(b4))) = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = A
	a1 = b3
	a2 = b4
	goto bj
bk:
	m.StepsLeft = b - 1
	eU = Fn4592(m, W)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		a4 = X
		a5 = A
		a6 = a1
		a7 = a2
		a8 = 2
		goto f
	}
	a3 = eU
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = W
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(a0)
	m.G0 = av + 16
	b5 = a3
	goto q
Q:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b7
	ba = e - (U+15)&-16
	m.G0 = ba
	if q == b7 {
		az = ba
		goto g
	}
	b8 = ba
	goto R
S:
	if q == 0 {
		az = ay
		goto g
	}
	base.MemoryCopy(m, ay, c, q)
	goto T
U:
	b9 = az + q
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(fb)
	fc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ca = b9
	cb = fc
	goto V
W:
	cc = 0
	fe = m.G1
	if fe == 2 {
		goto bn
	}
	aB = u
	ce = cc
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
	cf = cc
bs:
	if base.B2i32(fm == 0)|base.B2i32(cf == 0) != 0 {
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
		D = t
		E = u
		F = B
		G = x
		I = n
		H = 3
		goto b
	}
	aC = ci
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
	ch = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aB
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = bb
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 8
	ci = 0
	goto r
bn:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 8
	fi = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(cd)))
	fk = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	aB = fj
	ce = fk
	goto bo
bp:
	bb = ce
	goto bq
br:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cf = ft
	goto bs
bt:
	m.StepsLeft = b - 1
	fu = Fn3568(m, aB)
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
	cg = bc & 16777215
	fx = *(*int32)(unsafe.Add(a, _consts[60]))
	if fx <= cg {
		bd = 0
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cg<<4)+uint32(_consts[61])))
	bd = fy
s:
	ci = bd
	goto r
Y:
	m.StepsLeft = b - 1
	f6 = Fn6107(m, t, aC, Z, aa, w)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		C = aC
		D = t
		E = u
		F = B
		G = x
		I = n
		H = 4
		goto b
	}
	bf = f6
	goto Z
aa:
	fM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fM == 0 {
		cm = e + 12
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = cm
		fP = *(*int32)(unsafe.Add(a, uint32(cm)))
		cn = fP
		goto ab
	}
	aD = e + 8
	fN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if fN == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aD)))
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = ck
	if cj == ck {
		goto t
	}
	cl = cj + 4
	fO = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(cl))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, fO)
	a = m.M
	b = m.StepsLeft
t:
	aE = aD
	aF = t
	aG = u
	aH = B
	Y = bf
	goto d
ac:
	m.G0 = e + 16
	m.StepsLeft = b
	return Y
ae:
	fS = *(*int32)(unsafe.Add(a, _consts[17]))
	be = fS
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3993(m, be, 16868015, 0)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		C = be
		D = cp
		E = cq
		F = cr
		G = x
		I = ct
		H = 5
		goto b
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a8 = Fn5868(m, t, X, 36)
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
	C = 16902526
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
	bF = Fn8728(m)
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
	bJ = Fn4000(m, ap, A, B, C, n)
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
	bM = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	bN = *(*int32)(unsafe.Add(a, _consts[73]))
	J = bN
	K = j + 12
	L = bM
	goto ac
ad:
	N = 1
	m.StepsLeft = d - 1
	bP = Fn8712(m, L, J, N, K)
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
	b8 = Fn5868(m, D, ay, 36)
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
func Fn6233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
	Fn6219(m, x, B, 16791280)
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
	Fn6219(m, x, N, 16791244)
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
	bE = Fn5868(m, C, 44, 24)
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
	bM = Fn5868(m, D, 31, 104)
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
	b7 = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = b7
	b8 = *(*int64)(unsafe.Add(a, _consts[75]))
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
func Fn6371(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ay, az, aA, aB, aC, d, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var b, H, W, o, j, A, X, p, B, aM, aN, aO, aP, aQ, aR, aS int32
	var k, aT, aU, Y, aV, C, q, aW, Z, I, aX, aa, aY, aZ, a0, D int32
	var a1, J, K, L, ab, a2, e, N, i, l, n, a3, O, a4, a5, f int32
	var a6, E, a7, ac, a8, a9, r, ba, ad, ae, F, P, bb, Q, af, bc int32
	var R, S, T, bd, be, ag, ah, ai, aj, ak, al, bf, am, an, G, U int32
	var s, ao, ap, aq, bg, ar, as, bh, V, at, au, av, aw, ax, bi, bj int32
	var bk, bl, t, u, v, w, x, y, z, bm, bn, bo, bp, bq, br, g int32
	var bs, bt, bu int32
	h = 0
	ay = m.G1
	if ay == 2 {
		goto c
	}
	b = l0
	H = l1
	W = h
	o = h
	j = h
	A = h
	X = h
	p = h
	B = h
d:
	aM = m.G1
	if aM == 2 {
		goto e
	}
	k = h
f:
	aT = m.G1
	if aT == 0 {
		goto g
	}
	C = W
	q = X
h:
	aW = m.G1
	if C != 0 {
		goto i
	}
	Z = 1
j:
	I = 0
	aX = m.G1
	if base.B2i32(aX == I)|base.B2i32(k == I) != 0 {
		goto k
	}
	aa = I
l:
	if aa != 0 {
		goto m
	}
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	D = C
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	e = D
	N = o
	i = A
	l = p
	n = B
r:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	f = N
t:
	a6 = m.G1
	if a6 != 0 {
		goto u
	}
	E = e + 1
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	r = E
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	R = e
	S = r
	T = i
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	ag = R
	ah = f
	ai = S
	aj = T
	ak = l
	al = n
C:
	bf = m.G1
	if bf == 0 {
		goto D
	}
	V = ag
	at = ah
	au = ai
	av = aj
	aw = ak
	ax = al
E:
	bi = m.G1
	if bi == 0 {
		goto F
	}
G:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(k == 4) != 0 {
		goto H
	}
I:
	bl = m.G1
	if bl == 0 {
		goto J
	}
	m.StepsLeft = c
	return
c:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 36
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aD
	H = aL
	W = aE
	o = aF
	j = aG
	A = aH
	X = aI
	p = aJ
	B = aK
	goto d
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = z
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 36
	m.StepsLeft = c
	return
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	k = aS
	goto f
g:
	aU = m.G0
	Y = aU - 16
	m.G0 = Y
	aV = *(*int32)(unsafe.Add(a, uint32(b+184)))
	C = base.B2i32(aV == 0)
	q = Y
	goto h
i:
	Z = aW
	goto j
k:
	aa = Z
	goto l
m:
	m.StepsLeft = c - 1
	Fn6206(m, b, 321, 9356)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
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
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+256))))
	D = base.B2i32(a0&32 == 0)
	goto p
q:
	if D != 0 {
		ag = D
		ah = o
		ai = j
		aj = A
		ak = p
		al = B
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+44)))
	K = *(*int32)(unsafe.Add(a, uint32(b+48)))
	L = J - K
	if L < 0 {
		V = L
		at = o
		au = j
		av = K
		aw = p
		ax = J
		goto E
	}
	ab = b + 156
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	e = L
	N = ab
	i = K
	l = a2
	n = J
	goto r
s:
	O = 1
	m.StepsLeft = c - 1
	a4 = Fn4475(m, O, 16)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == O {
		t = e
		u = N
		v = j
		w = i
		x = l
		y = n
		z = O
		goto a
	}
	f = a4
	goto t
u:
	E = j
	goto v
w:
	ac = 1
	m.StepsLeft = c - 1
	a8 = Fn4475(m, E, ac)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == ac {
		t = e
		u = f
		v = E
		w = i
		x = l
		y = n
		z = 2
		goto a
	}
	r = a8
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
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	ae = 4
	F = *(*int32)(unsafe.Add(a, uint32(b+ae)))
	P = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(F))) = P
	bb = *(*int32)(unsafe.Add(a, uint32(b+48)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(F+ae))) = bb - Q
	*(*int32)(unsafe.Add(a, uint32(F+8))) = P
	af = F + 12
	bc = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bc - Q
	R = af
	S = Q
	T = P
	goto z
A:
	m.StepsLeft = c - 1
	Fn6369(m, b, f, 357, H)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		t = R
		u = f
		v = S
		w = T
		x = l
		y = n
		z = 3
		goto a
	}
	goto B
D:
	am = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = am
	*(*int32)(unsafe.Add(a, uint32(b+40))) = am
	an = 4
	G = *(*int32)(unsafe.Add(a, uint32(b+an)))
	U = 8
	s = *(*int32)(unsafe.Add(a, uint32(b+U)))
	ao = 12
	ap = *(*int32)(unsafe.Add(a, uint32(s+ao)))
	*(*int32)(unsafe.Add(a, uint32(G+U))) = ap
	*(*int32)(unsafe.Add(a, uint32(G))) = ap
	aq = 16
	bg = *(*int32)(unsafe.Add(a, uint32(s+aq)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s+20))))
	as = *(*int32)(unsafe.Add(a, uint32(s+U)))
	*(*int32)(unsafe.Add(a, uint32(G+ao))) = bg + (ar + as)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(s+21))))
	*(*int32)(unsafe.Add(a, uint32(G+an))) = as - (ar + int32(uint32(bh)>>5)&1) - 2
	m.G0 = q + aq
	m.StepsLeft = c
	return
F:
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	goto G
H:
	m.StepsLeft = c - 1
	Fn4013(m, 16894700, q)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		t = V
		u = at
		v = au
		w = av
		x = aw
		y = ax
		z = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6424(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = base.B2i32(aV != 3545)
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
	if K == 18074624 {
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
	Fn4019(m, j, 18074624)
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
	a7 = Fn6426(m, z, f)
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
	Fn4020(m, l, 16892237)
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
func Fn6473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aU, aV, aW, aX, aY, r, aZ, a0, a1, a2, a3, a4, d, s, c int32
	var Q, ag, ah, a5, a6, a7, a8, a9, ba, bb, e, bc, bd, R, F, f int32
	var be, ai, bf, bg, g, bh, bi, G, bj, bk, x, bl, aj, bm, bn, ak int32
	var bo, S, bp, T, bq, al, br, h, bs, am, bt, an, U, ao, bu, bv int32
	var H, bw, V, bx, by, bz, bA, bB, ap, bC, bD, t, aq, bE, bF, bG int32
	var bH, bI, bJ, bK, W, bL, ar, I, as, bM, J, bN, at, bO, bP, X int32
	var bQ, y, au, bR, bS, Y, bT, bU, av, bV, aw, bW, ax, ay, az, bX int32
	var bY, bZ, b0, b1, b2, aA, b3, b4, b5, Z, b6, i, b7, aB, b8, K int32
	var b9, aC, ca, cb, aD, cc, L, aE, aF, z, aG, cd, aH, aI, A, N int32
	var ce, aJ, cf, cg, u, v, ch, aK, ci, cj, aL, B, C, ck, cl, cm int32
	var q, cn, D, co, aM, aN, aO, aa, ab, ac, O, ad, cp, cq, cr, ae int32
	var cs, aP, aQ, aR, af, ct, cu, P, cv, cw, cx, aS, aT, cy, j, k int32
	var l, n, o, p, cz, cA, cB, cC, cD, cE, w, cF, cG, cH int32
	E = 0
	aU = m.G1
	if aU == 2 {
		goto g
	}
	d = l0
	s = l1
	c = l2
	Q = E
	ag = E
	ah = E
h:
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	e = E
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	F = ag
	f = ah
l:
	be = m.G1
	ai = 0
	if base.B2i32(be == ai)|base.B2i32(e == ai) != 0 {
		goto m
	}
	g = F
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	G = Q
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	x = G
r:
	bl = m.G1
	if x != 0 {
		goto s
	}
	aj = 1
t:
	if aj != 0 {
		goto u
	}
	T = x
v:
	bq = m.G1
	if bq == 0 {
		goto w
	}
x:
	al = T
y:
	br = m.G1
	if br != 0 {
		goto z
	}
	h = base.B2i32(d <= 0)
A:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	H = s
C:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	i = H
E:
	b7 = m.G1
	if b7 == 0 {
		goto F
	}
	K = d
G:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	aD = K
I:
	cc = m.G1
	if cc == 0 {
		goto J
	}
	z = aD
	aG = i
K:
	cd = m.G1
	if cd == 0 {
		goto L
	}
	aI = aG
M:
	A = z
	N = aI
d:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	cg = m.G1
	if cg == 0 {
		goto P
	}
	u = A
	v = N
b:
	ch = m.G1
	if ch == 0 {
		goto Q
	}
	B = u
	C = v
R:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	q = c
T:
	cn = m.G1
	if cn == 0 {
		goto U
	}
	ac = B
	O = q
	ad = g
V:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
	ae = ac
X:
	cs = m.G1
	if cs == 0 {
		aT = ae
		goto Y
	}
	aP = ae
	aQ = C
	aR = O
	af = ad
Z:
	ct = m.G1
	if ct == 0 {
		goto aa
	}
	P = aP
ab:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
	aS = P
ad:
	aT = aS
Y:
	cy = m.G1
	if cy == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 24
	aY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = aZ
	s = a4
	c = a0
	Q = a1
	ag = a3
	ah = a2
	goto h
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = p
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	m.StepsLeft = b
	return 0
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	e = bb
	goto j
k:
	bd = m.G0
	R = bd - 16
	m.G0 = R
	F = R + 4
	f = R
	goto l
m:
	m.StepsLeft = b - 1
	bf = Fn6429(m, c, F)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		j = d
		k = s
		l = c
		n = Q
		o = F
		p = 0
		goto a
	}
	g = bf
	goto n
o:
	bi = *(*int32)(unsafe.Add(a, _consts[76]))
	G = bi
	goto p
q:
	if G != 0 {
		al = G
		goto y
	}
	bk = *(*int32)(unsafe.Add(a, _consts[77]))
	x = bk
	goto r
s:
	aj = bl
	goto t
u:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 1) != 0 {
		goto af
	}
	S = x
ag:
	bp = m.G1
	if bp == 0 {
		goto ah
	}
ai:
	T = S
	goto v
af:
	m.StepsLeft = b - 1
	bn = Fn7939(m, 16910810, 6)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bo = m.G1
	if bo == ak {
		j = d
		k = s
		l = c
		n = x
		o = g
		p = ak
		goto a
	}
	S = bn
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[77])) = S
	goto ai
w:
	*(*int32)(unsafe.Add(a, _consts[76])) = T
	goto x
z:
	h = al
	goto A
B:
	if h != 0 {
		z = d
		aG = s
		goto K
	}
	am = *(*int32)(unsafe.Add(a, uint32(d<<2+s-4)))
	bt = m.G0
	an = 16
	U = bt - an
	m.G0 = U
	ao = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ao
	bu = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	m.StepsLeft = b - 1
	bv = Fn8587(m, bu)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + an
	if bv == 0 {
		A = d
		N = am
		goto d
	}
	H = am
	goto C
D:
	V = 0
	bx = m.G1
	if bx == 2 {
		goto aj
	}
	t = H
	aq = V
ak:
	bE = m.G1
	if bE == 2 {
		goto al
	}
	W = V
am:
	bL = m.G1
	if bL == 0 {
		goto an
	}
	I = aq
	as = V
ao:
	bM = m.G1
	if bM == 0 {
		goto ap
	}
	J = I
aq:
	bN = m.G1
	at = 0
	if base.B2i32(bN == at)|base.B2i32(W == at) != 0 {
		goto ar
	}
	X = t
as:
	bQ = m.G1
	if bQ == 0 {
		goto at
	}
	y = X
	au = J
au:
	bR = m.G1
	if bR == 0 {
		goto av
	}
	Y = au
aw:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(W == 1) != 0 {
		goto ax
	}
	aw = y
ay:
	bW = m.G1
	if bW == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b6 = m.G1
	if b6 == 1 {
		j = d
		k = H
		l = c
		n = h
		o = g
		p = 2
		goto a
	}
	i = Z
	goto E
aj:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	bD = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	t = bC
	aq = bD
	goto ak
e:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = az
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	Z = 0
	goto c
al:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	W = bK
	goto am
an:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	I = ar
	as = ar & 32768
	goto ao
ap:
	if as != 0 {
		y = t
		au = I
		goto au
	}
	J = int32(uint32(I)>>16) & 15
	goto aq
ar:
	m.StepsLeft = b - 1
	bO = Fn4745(m, t, J)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ax = t
		ay = J
		az = 0
		goto e
	}
	X = bO
	goto as
at:
	Z = X
	goto c
av:
	bS = *(*int32)(unsafe.Add(a, uint32(y+28)))
	Y = bS
	goto aw
ax:
	m.StepsLeft = b - 1
	bU = Fn4745(m, y, Y)
	a = m.M
	b = m.StepsLeft
	av = 1
	bV = m.G1
	if bV == av {
		ax = y
		ay = Y
		az = av
		goto e
	}
	aw = bU
	goto ay
az:
	Z = aw
	goto c
F:
	aB = d - 1
	if aB != 0 {
		A = aB
		N = i
		goto d
	}
	b8 = base.B2i32(i == 2)
	if i == 2 {
		u = b8
		v = i
		goto b
	}
	K = f + 8
	goto G
H:
	aC = 1
	m.StepsLeft = b - 1
	ca = Fn3477(m, i, 18725476, aC, K)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aC {
		j = K
		k = i
		l = c
		n = h
		o = g
		p = 3
		goto a
	}
	aD = ca
	goto I
J:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = base.B2i32(L == 2)
	if L == 2 {
		u = L
		v = aE
		goto b
	}
	aF = base.B2i32(L&-3 == 0)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aF
	u = aF
	v = aE
	goto b
L:
	aH = base.B2i32(0 <= z)
	if 0 <= z {
		u = z
		v = aH
		goto b
	}
	aI = aH
	goto M
N:
	aJ = 0
	m.StepsLeft = b - 1
	Fn8601(m, A, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		j = A
		k = N
		l = c
		n = h
		o = g
		p = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if g != 0 {
		aP = u
		aQ = v
		aR = c
		af = g
		goto Z
	}
	aK = c + 20
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if ci&1 != 0 {
		goto aA
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = cj
aB:
	B = aL
	C = f + 12
	goto R
aA:
	aL = aK
	goto aB
S:
	m.StepsLeft = b - 1
	cl = Fn6424(m, B, C)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		j = B
		k = C
		l = c
		n = h
		o = g
		p = 5
		goto a
	}
	q = cl
	goto T
U:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if co&2 != 0 {
		goto aC
	}
	aN = base.B2i32(D != -1)
	if D != -1 {
		aa = aN
		ab = q
		goto f
	}
	aO = aN
aD:
	aa = aO
	ab = q ^ -1
f:
	ac = aa
	O = ab
	ad = D
	goto V
aC:
	aM = base.B2i32(q != D)
	if q != D {
		aO = aM
		goto aD
	}
	aa = aM
	ab = q
	goto f
W:
	m.StepsLeft = b - 1
	cq = Fn6434(m, O)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		j = ac
		k = C
		l = O
		n = h
		o = ad
		p = 6
		goto a
	}
	ae = cq
	goto X
aa:
	cu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = cu
	goto ab
ac:
	m.StepsLeft = b - 1
	cw = Fn5682(m, af, P)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		j = P
		k = aQ
		l = aR
		n = h
		o = af
		p = 7
		goto a
	}
	aS = cw
	goto ad
ae:
	m.G0 = f + 16
	m.StepsLeft = b
	return aT
}
func Fn6611(m *base.Module, l0 int32) {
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
	Fn4514(m, A)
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
	Fn4514(m, j)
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
	Fn4514(m, k)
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
	Fn4514(m, l)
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
	Fn4514(m, n)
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
	Fn4514(m, o)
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
	Fn4514(m, p)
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
	Fn4514(m, q)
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
	Fn4514(m, r)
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
	Fn4514(m, s)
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
	Fn4514(m, t)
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
	Fn4514(m, u)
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
	Fn4514(m, v)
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
	Fn4514(m, w)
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
	Fn4514(m, x)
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
	Fn4514(m, B)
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
func Fn7083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, R, S, T, U, V, g, W, X, Y, Z, aa, ab, ac, b, j int32
	var n, t, u, v, w, ad, ae, af, ag, ah, ai, aj, x, ak, y, z int32
	var al, k, e, o, p, am, A, B, an, ao, C, ap, aq, ar, as, D int32
	var E, q, c, at, F, au, av, aw, G, ax, H, I, ay, az, aA, J int32
	var K, r, f, L, N, aB, O, s, P, Q, l, aC, aD, aE, aF, aG int32
	var aH, h, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	i = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	b = l0
	j = l1
	n = l2
	t = i
	u = i
	v = i
	w = i
f:
	ad = m.G1
	if ad == 2 {
		goto g
	}
	x = i
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	k = t
	e = u
	o = v
	p = w
j:
	am = m.G1
	A = 0
	if base.B2i32(am == A)|base.B2i32(x == A) != 0 {
		goto k
	}
	C = j
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b = W
	j = X
	n = Y
	t = Z
	u = aa
	v = ac
	w = ab
	goto f
n:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = B
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 28
	m.StepsLeft = d
	return 0
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	x = aj
	goto h
i:
	y = m.G0
	z = y + -64
	m.G0 = z
	al = *(*int32)(unsafe.Add(a, uint32(b+8)))
	k = -122
	e = z
	o = y + -52
	p = al
	goto j
k:
	B = 0
	m.StepsLeft = d - 1
	an = Fn7094(m, p, j, o, B)
	a = m.M
	d = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto n
	}
	C = an
	goto l
m:
	switch C + 1 {
	case 0:
		l = k
		goto a
	case 1:
		goto o
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n+12)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+8))))
	if as&64 == 0 {
		l = k
		goto a
	}
	D = 4
	E = *(*int32)(unsafe.Add(a, uint32(b+D)))
	q = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	at = *(*int32)(unsafe.Add(a, uint32(c+D)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	au = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	aL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(q)))
	aS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)))
	aU = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aL
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aN
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aR
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	aV = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aw != 0 {
		goto b
	}
	G = b + 4
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	H = b + 20
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	I = b + 8
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H + (ay - ax)
b:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aA != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 20
c:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	J = 8
	*(*int32)(unsafe.Add(a, uint32(c+J))) = at
	K = *(*int32)(unsafe.Add(a, uint32(b+J)))
	if K != 0 {
		goto p
	}
q:
	if E != 8192 {
		goto d
	}
	s = b
r:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	P = 8
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(s+P)))
	if Q != 0 {
		s = Q
		goto r
	}
d:
	l = 0
a:
	m.G0 = e - -64
	m.StepsLeft = d
	return l
o:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aq
	goto d
p:
	r = K
s:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	m.StepsLeft = d - 1
	f = Fn9848(m, 44)
	a = m.M
	d = m.StepsLeft
	if f != 0 {
		goto t
	}
u:
	if f == 0 {
		goto v
	}
	L = 8
	N = r + 4
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f+L))) = aB
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	O = *(*int32)(unsafe.Add(a, uint32(r+L)))
	if O != 0 {
		r = O
		goto s
	}
	goto q
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(f+8))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(f+4))) = E
	goto u
v:
	l = -5
	goto a
}
func Fn7250(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, a1, a2, a3, a4, a5, x, a6, a7, a8, a9, b, ap, D, aq, ba int32
	var bb, bc, bd, be, bf, bg, e, bh, bi, ar, X, y, bj, E, bk, as int32
	var at, s, o, bl, au, bm, F, G, bn, av, bo, bp, p, bq, aw, Y int32
	var br, ax, bs, bt, ay, az, bu, aA, bv, H, I, bw, bx, by, q, bz int32
	var J, bA, Z, aa, bB, bC, ab, bD, aB, bE, K, z, bF, bG, bH, r int32
	var bI, bJ, bK, bL, ac, ad, bM, aC, ae, bN, L, bO, bP, bQ, bR, bS int32
	var N, bT, bU, bV, aD, aE, aF, bW, bX, bY, bZ, b0, b1, b2, af, b3 int32
	var b4, ag, aG, b5, O, P, ah, b6, aH, b7, b8, n, b9, ai, ca, cb int32
	var cc, aI, cd, ce, aJ, aK, aL, cf, cg, ch, ci, cj, ck, Q, cl, cm int32
	var cn, aM, co, aj, cp, t, u, v, cq, ak, cr, cs, ct, cu, cv, aN int32
	var cw, cx, f, aO, cy, cz, cA, cB, cC, cD, cE, aP, cF, R, aQ, cG int32
	var cH, al, am, cI, aR, cJ, cK, aS, S, cL, cM, cN, cO, cP, cQ, cR int32
	var aT, cS, cT, cU, T, cV, U, cW, cX, cY, cZ, A, an, aU, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, V, c9, da, db, dc, dd, de, df, dg int32
	var aV, dh, di, aW, dj, dk, dl, dm, dn, do, aX, dp, dq, dr, ds, dt int32
	var aY, du, aZ, l, dv, g, h, i, j, dw, dx, dy, dz, dA, dB, B int32
	var dC, dD, dE int32
	var dF, d, dG, W, dH, ao, w, a0, k float64
	C = 0
	a1 = m.G1
	if a1 == 2 {
		goto l
	}
	b = l0
	ap = C
	D = C
	aq = C
	d = float64(0)
m:
	ba = m.G1
	if ba == 2 {
		goto n
	}
	e = C
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	X = ap
	y = aq
q:
	bj = m.G1
	if bj == 0 {
		goto r
	}
	E = X
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	s = E
	o = D
u:
	bl = m.G1
	if bl == 0 {
		goto v
	}
	F = s
	G = o
w:
	bn = m.G1
	av = 0
	if base.B2i32(bn == av)|base.B2i32(e == av) != 0 {
		goto x
	}
	p = F
y:
	bq = m.G1
	if bq == 0 {
		goto z
	}
	Y = G
A:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	bt = m.G1
	if bt == 0 {
		l = b
		goto b
	}
	ay = p
	az = Y
D:
	bu = m.G1
	if bu == 0 {
		goto E
	}
	H = ay
	I = az
F:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	q = H
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	J = I
J:
	bA = m.G1
	if bA == 0 {
		goto K
	}
	aa = J
L:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
N:
	ab = aa
g:
	bD = m.G1
	if bD == 0 {
		goto O
	}
	K = q
	z = ab
P:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
	r = K
R:
	bI = m.G1
	if bI == 0 {
		goto S
	}
T:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	bL = m.G1
	if bL == 0 {
		l = b
		goto b
	}
	ac = r
	ad = z
W:
	bM = m.G1
	if bM == 0 {
		goto X
	}
	ae = b
	W = d
Y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	aj = ae
aa:
	cp = m.G1
	if cp == 0 {
		l = aj
		goto b
	}
	t = aj
	u = ac
	v = ad
	w = W
e:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	U = t
ac:
	cW = m.G1
	if cW == 0 {
		goto ad
	}
ae:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
ag:
	cZ = m.G1
	if cZ == 0 {
		goto ah
	}
	A = U
	an = u
	aU = v
	a0 = w
ai:
	c0 = m.G1
	if c0 == 0 {
		goto aj
	}
ak:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
	aZ = A
am:
	l = aZ
b:
	dv = m.G1
	if dv == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 24
	a5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dF = *(*float64)(unsafe.Add(a, uint32(x)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = a6
	ap = a9
	D = a7
	aq = a8
	d = dF
	goto m
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = j
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = y
	*(*float64)(unsafe.Add(a, uint32(B)+16)) = k
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 24
	m.StepsLeft = c
	return 0
n:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	e = bg
	goto o
p:
	bi = m.G0
	ar = bi - 16
	m.G0 = ar
	X = base.B2i32(b&1 == 0)
	y = ar
	goto q
r:
	if X != 0 {
		E = base.B2i32(b == 0)
		goto s
	}
	l = 1 - b&-2
	goto b
t:
	if E != 0 {
		t = b
		u = E
		v = D
		w = d
		goto e
	}
	as = b & 2
	if as != 0 {
		t = b
		u = as
		v = D
		w = d
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	s = at
	o = at&31 - 4
	goto u
v:
	switch o {
	case 0:
		ac = s
		ad = o
		goto W
	default:
		t = b
		u = s
		v = o
		w = d
		goto e
	case 6:
		A = b
		an = s
		aU = o
		a0 = d
		goto ai
	case 10:
		ay = s
		az = o
		goto D
	case 11:
	}
	au = b + 12
	bm = *(*int32)(unsafe.Add(a, uint32(au)))
	F = bm
	G = au
	goto w
x:
	m.StepsLeft = c - 1
	bo = Fn7250(m, F)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		g = b
		h = F
		i = G
		k = d
		j = 0
		goto a
	}
	p = bo
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	if p == 0 {
		l = b
		goto b
	}
	aw = p & 3
	if aw != 0 {
		l = b
		goto b
	}
	Y = aw
	goto A
B:
	m.StepsLeft = c - 1
	Fn4467(m, b, p)
	a = m.M
	c = m.StepsLeft
	ax = 1
	bs = m.G1
	if bs == ax {
		g = b
		h = p
		i = Y
		k = d
		j = ax
		goto a
	}
	goto C
E:
	aA = b + 12
	bv = *(*int32)(unsafe.Add(a, uint32(aA)))
	H = bv
	I = aA
	goto F
G:
	m.StepsLeft = c - 1
	bx = Fn7250(m, H)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		g = b
		h = H
		i = I
		k = d
		j = 2
		goto a
	}
	q = bx
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	J = base.B2i32(q == 0)
	goto J
K:
	if J != 0 {
		ab = J
		goto g
	}
	Z = q & 3
	if Z != 0 {
		ab = Z
		goto g
	}
	aa = Z
	goto L
M:
	m.StepsLeft = c - 1
	Fn4467(m, b, q)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		g = b
		h = q
		i = aa
		k = d
		j = 3
		goto a
	}
	goto N
O:
	aB = b + 16
	bE = *(*int32)(unsafe.Add(a, uint32(aB)))
	K = bE
	z = aB
	goto P
Q:
	m.StepsLeft = c - 1
	bG = Fn7250(m, K)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		g = b
		h = K
		i = z
		k = d
		j = 4
		goto a
	}
	r = bG
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	if r == 0 {
		l = b
		goto b
	}
	if r&3 != 0 {
		l = b
		goto b
	}
	goto T
U:
	m.StepsLeft = c - 1
	Fn4467(m, b, r)
	a = m.M
	c = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		g = b
		h = r
		i = z
		k = d
		j = 5
		goto a
	}
	goto V
X:
	aC = b + 12
	dG = *(*float64)(unsafe.Add(a, uint32(aC)))
	ae = aC
	W = base.F64_neg(dG)
	goto Y
Z:
	L = 0
	bO = m.G1
	if bO == 2 {
		goto ao
	}
	ao = W
	aD = L
	aE = L
	aF = L
ap:
	bW = m.G1
	if bW == 2 {
		goto aq
	}
	af = L
ar:
	b3 = m.G1
	if b3 == 0 {
		goto as
	}
	O = aD
	P = aE
	ah = aF
at:
	b6 = m.G1
	aH = 0
	if base.B2i32(b6 == aH)|base.B2i32(af == aH) != 0 {
		goto au
	}
	n = O
av:
	b9 = m.G1
	if b9 == 0 {
		goto aw
	}
	ai = P
ax:
	ca = m.G1
	if ca == 0 {
		goto ay
	}
az:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(af == 1) != 0 {
		goto aA
	}
c:
	ce = m.G1
	if ce == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	co = m.G1
	if co == 1 {
		g = ae
		h = ac
		i = ad
		k = W
		j = 6
		goto a
	}
	aj = aM
	goto aa
ao:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bS)))
	dH = *(*float64)(unsafe.Add(a, uint32(N)))
	bT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(N)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ao = dH
	aD = bV
	aE = bT
	aF = bU
	goto ap
i:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aL
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*float64)(unsafe.Add(a, uint32(Q))) = ao
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ah
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	aM = 0
	goto h
aq:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	af = b2
	goto ar
as:
	b4 = m.G0
	ag = b4 - 16
	m.G0 = ag
	aG = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aG
	b5 = *(*int32)(unsafe.Add(a, _consts[38]))
	O = aG
	P = b5
	ah = ag
	goto at
au:
	m.StepsLeft = c - 1
	b7 = Fn4462(m, O, P, 4, 20)
	a = m.M
	c = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aJ = O
		aK = P
		aL = 0
		goto i
	}
	n = b7
	goto av
aw:
	*(*float64)(unsafe.Add(a, uint32(n+12))) = ao
	ai = base.B2i32(n == 0)
	goto ax
ay:
	if ai != 0 {
		goto c
	}
	if n&3 != 0 {
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if cb&8 != 0 {
		goto c
	}
	goto az
aA:
	m.StepsLeft = c - 1
	Fn8431(m, n)
	a = m.M
	c = m.StepsLeft
	aI = 1
	cd = m.G1
	if cd == aI {
		aJ = n
		aK = ai
		aL = aI
		goto i
	}
	goto c
aB:
	m.G0 = ah + 16
	aM = n
	goto h
ab:
	ak = 0
	cr = m.G1
	if cr == 2 {
		goto aC
	}
	f = t
	aO = ak
aD:
	cy = m.G1
	if cy == 2 {
		goto aE
	}
	aP = ak
aF:
	cF = m.G1
	if cF == 0 {
		goto aG
	}
	R = aO
	aQ = ak
aH:
	cG = m.G1
	if cG == 0 {
		goto aI
	}
	am = R
aJ:
	cI = m.G1
	aR = 0
	if base.B2i32(cI == aR)|base.B2i32(aP == aR) != 0 {
		goto aK
	}
	aS = am
aL:
	S = aS
f:
	cL = m.G1
	if cL == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cV = m.G1
	if cV == 1 {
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
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 8
	cv = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(aN)))
	cx = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	f = cw
	aO = cx
	goto aD
aN:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = f
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = am
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	T = 0
	goto d
aE:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aP = cE
	goto aF
aG:
	if f == 2 {
		goto aO
	}
	if f&1 != 0 {
		goto aP
	}
	R = 16849216
	aQ = base.B2i32(f&254 == 14)
	goto aH
aO:
	T = 16850255
	goto d
aP:
	T = 16829761
	goto d
aI:
	if aQ != 0 {
		S = R
		goto f
	}
	if f == 0 {
		goto j
	}
	if f&2 != 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if cH&31 == 20 {
		S = R
		goto f
	}
j:
	if f == 6 {
		goto aQ
	}
	al = 16872869
aR:
	switch f {
	case 0, 6:
		S = al
		goto f
	default:
	}
	am = al
	goto aJ
aQ:
	al = 16866700
	goto aR
aK:
	m.StepsLeft = c - 1
	cJ = Fn8440(m, f)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aN
	}
	aS = cJ
	goto aL
aM:
	T = S
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	goto ae
af:
	m.StepsLeft = c - 1
	Fn4013(m, 16908083, y)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = U
		h = u
		i = v
		k = w
		j = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(A))) = an ^ 8192
	goto ak
al:
	c2 = m.G1
	if c2 == 2 {
		goto aS
	}
	V = A
aT:
	c9 = m.G1
	da = m.G1
	if da == 2 {
		goto aU
	}
	aV = 0
aV:
	if base.B2i32(c9 == 0)|base.B2i32(aV == 0) != 0 {
		goto aW
	}
	aW = V
aX:
	dj = m.G1
	if dj == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	du = m.G1
	if du == 1 {
		g = A
		h = an
		i = aU
		k = a0
		j = 9
		goto a
	}
	aZ = aY
	goto am
aS:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	V = c8
	goto aT
aZ:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + aX
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = V
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + aX
	aY = 0
	goto k
aU:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aV = dg
	goto aV
aW:
	m.StepsLeft = c - 1
	dh = Fn3267(m, V)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aZ
	}
	aW = dh
	goto aX
aY:
	aY = aW
	goto k
an:
	m.G0 = y + 16
	m.StepsLeft = c
	return l
}
func Fn7329(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bK, bL, bM, bN, bO, z, bP, bQ, bR, bS, bT, A, aS, aq, o int32
	var g, bU, bV, bW, bX, bY, bZ, b0, f, b1, b2, aT, ar, aU, b3, b4 int32
	var S, b5, b6, as, aV, b7, aW, b8, b9, T, aX, aY, aZ, ca, a0, a1 int32
	var at, U, cb, a2, V, cc, cd, ce, cf, cg, r, ch, ci, cj, ck, cl int32
	var cm, W, au, av, aw, ax, a3, cn, co, cp, cq, cr, cs, ct, a4, cu int32
	var cv, ay, cw, a5, cx, cy, a6, cz, cA, cB, cC, cD, cE, cF, s, cG int32
	var cH, cI, a7, cJ, az, cK, c, a8, X, cL, t, cM, Y, Z, aa, cN int32
	var a9, cO, ba, cP, cQ, bb, B, ab, cR, bc, aA, cS, bd, be, ac, cT int32
	var aB, cU, cV, cW, cX, cY, C, cZ, c0, c1, c2, c3, aC, aD, ad, bf int32
	var bg, c4, c5, c6, c7, c8, c9, da, bh, db, dc, aE, bi, dd, de, df int32
	var aF, aG, dg, bj, dh, di, bk, dj, dk, dl, dm, dn, do, dp, D, dq int32
	var dr, ds, bl, dt, d, du, bm, dv, bn, dw, bo, ae, af, dx, dy, dz int32
	var aH, dA, dB, bp, bq, aI, p, q, dC, ag, aJ, aK, dD, dE, dF, aL int32
	var dG, dH, aM, dI, br, dJ, E, bs, bt, dK, F, dL, dM, dN, dO, dP int32
	var ah, dQ, dR, dS, dT, e, bu, G, ai, dU, dV, dW, dX, dY, dZ, d0 int32
	var H, d1, u, d2, aN, bv, bw, bx, aj, v, w, d3, aO, by, d4, bz int32
	var d5, d6, d7, bA, d8, bB, d9, I, ea, eb, ec, bC, ed, ee, J, K int32
	var L, ef, eg, eh, bD, bE, bF, ei, ej, aP, ek, el, em, ak, al, am int32
	var an, ao, en, eo, ep, eq, er, es, ap, et, eu, ev, ew, ex, ey, ez int32
	var eA, eB, aQ, eC, x, N, O, P, Q, eD, eE, eF, aR, bG, bH, bI int32
	var bJ, eG, eH, eI, h, i, j, k, l, n, eJ, eK, eL, eM, eN, eO int32
	var R, eP, eQ, eR int32
	_ = ec
	y = 0
	bK = m.G1
	if bK == 2 {
		goto k
	}
	A = l0
	aS = y
	aq = y
	o = y
	g = y
l:
	bU = m.G1
	if bU == 2 {
		goto m
	}
	f = y
n:
	b1 = m.G1
	if b1 == 0 {
		goto o
	}
	S = aS
p:
	b5 = m.G1
	if b5 == 0 {
		goto q
	}
	at = S
	U = aq
r:
	cb = m.G1
	a2 = 0
	if base.B2i32(cb == a2)|base.B2i32(f == a2) != 0 {
		goto s
	}
	az = A
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	c = az
	a8 = at
	X = U
v:
	cL = m.G1
	if cL != 0 {
		goto w
	}
	t = base.B2i32(c == 0)
x:
	cM = m.G1
	if cM == 0 {
		goto y
	}
	Z = t
	aa = X
z:
	cN = m.G1
	if Z != 0 {
		goto A
	}
	a9 = 1
B:
	if a9 != 0 {
		goto C
	}
D:
	cQ = m.G1
	if cQ == 0 {
		goto E
	}
	ac = Z
F:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	d = aa
H:
	du = m.G1
	if du == 0 {
		goto I
	}
	ae = ac
	af = o
J:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	aH = ae
L:
	dA = m.G1
	if dA == 0 {
		goto M
	}
	aI = aH
	p = af
	q = g
N:
	dC = m.G1
	if dC == 0 {
		goto O
	}
	aK = aI
P:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	dF = m.G1
	if dF == 0 {
		goto S
	}
	aL = aK
T:
	dG = m.G1
	dH = m.G1
	if dH != 0 {
		goto U
	}
	aM = c + 20
	if q&1 != 0 {
		goto V
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aM)))
	br = dI
W:
	dJ = *(*int32)(unsafe.Add(a, uint32(br+8)))
	E = aM
	bs = base.B2i32(dJ != 18081244)
X:
	if bs != 0 {
		goto Y
	}
	bt = 1
Z:
	if bt != 0 {
		goto aa
	}
ab:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
ad:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 7) != 0 {
		goto ae
	}
	aQ = c
af:
	eC = m.G1
	if eC == 0 {
		goto ag
	}
	x = aQ
	N = E
	O = d
	P = p
	Q = q
d:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 8) != 0 {
		goto ah
	}
ai:
	eF = m.G1
	if eF == 0 {
		goto aj
	}
	aR = x
	bG = N
	bH = O
	bI = P
	bJ = Q
ak:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	eI = m.G1
	if eI == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 20
	bO = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = bP
	aS = bT
	aq = bQ
	o = bR
	g = bS
	goto l
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = n
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = l
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
	m.StepsLeft = b
	return 0
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	f = b0
	goto n
o:
	b2 = m.G0
	aT = 16
	ar = b2 - aT
	m.G0 = ar
	aU = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aU
	b3 = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	m.StepsLeft = b - 1
	b4 = Fn8588(m, b3)
	a = m.M
	b = m.StepsLeft
	m.G0 = ar + aT
	S = base.B2i32(b4 != 0)
	goto p
q:
	if S != 0 {
		c = A
		a8 = S
		X = aq
		goto v
	}
	b6 = m.G0
	as = b6 - 16
	m.G0 = as
	aV = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aV
	b7 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	m.StepsLeft = b - 1
	aW = Fn8605(m, b7)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto ao
	}
	T = 0
ap:
	m.G0 = as + 16
	aX = 0
	aY = base.B2i32(T&1 == aX)
	if aY == aX {
		goto aq
	}
	m.StepsLeft = b - 1
	ca = Fn7945(m, T)
	a = m.M
	b = m.StepsLeft
	a0 = aY
	a1 = ca
ar:
	at = a0
	U = a1
	goto r
ao:
	b8 = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+32)))
	T = b9
	goto ap
aq:
	aZ = T << 8
	a0 = aZ
	a1 = aZ | 14
	goto ar
s:
	V = 0
	cc = m.G1
	if cc == 2 {
		goto as
	}
	W = A
	au = U
	av = V
	aw = V
	ax = 4111
	a3 = V
at:
	cn = m.G1
	if cn == 2 {
		goto au
	}
	a4 = V
av:
	cu = m.G1
	if cu == 0 {
		goto aw
	}
	ay = a3
ax:
	cw = m.G1
	a5 = 0
	if base.B2i32(cw == a5)|base.B2i32(a4 == a5) != 0 {
		goto ay
	}
	a6 = W
az:
	cz = m.G1
	if cz == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cJ = m.G1
	if cJ == 1 {
		h = A
		i = at
		j = U
		k = o
		l = g
		n = 0
		goto a
	}
	az = a7
	goto t
as:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 24
	cg = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(r)))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(r)+20))
	W = ch
	au = ci
	av = cj
	aw = ck
	ax = cl
	a3 = cm
	goto at
aB:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ay
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	a7 = 0
	goto f
au:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	a4 = ct
	goto av
aw:
	m.StepsLeft = b - 1
	cv = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	ay = cv
	goto ax
ay:
	m.StepsLeft = b - 1
	cx = Fn3843(m, W, au, av, aw, ax, ay)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto aB
	}
	a6 = cx
	goto az
aA:
	a7 = a6
	goto f
u:
	m.StepsLeft = b
	return az
w:
	t = a8
	goto x
y:
	if t != 0 {
		x = c
		N = t
		O = X
		P = o
		Q = g
		goto d
	}
	if c&3 != 0 {
		x = c
		N = t
		O = X
		P = o
		Q = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&2048 != 0 {
		x = c
		N = t
		O = Y
		P = o
		Q = g
		goto d
	}
	Z = base.B2i32(Y&16415 != 16389)
	aa = Y
	goto z
A:
	a9 = cN
	goto B
C:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 1) != 0 {
		goto aC
	}
aD:
	goto D
aC:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cP = m.G1
	if cP == ba {
		h = c
		i = Z
		j = aa
		k = o
		l = g
		n = ba
		goto a
	}
	goto aD
E:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	B = c + 4
b:
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if ab == 0 {
		goto aE
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if cR&8220 != 0 {
		goto aF
	}
	bd = ab
aG:
	be = bd
aH:
	ac = be
	goto F
g:
	switch c {
	case 0:
		B = 18725124
		goto b
	default:
	case 2:
		goto aI
	case 6:
		goto aJ
	}
	if c&1 != 0 {
		goto aK
	}
	bb = 18726620
aL:
	B = bb
	goto b
aJ:
	B = 18725120
	goto b
aI:
	B = 18725116
	goto b
aK:
	bb = 18725052
	goto aL
aE:
	be = 0
	goto aH
aF:
	bc = ab
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bc+20)))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if cS&8220 != 0 {
		bc = aA
		goto aM
	}
	bd = aA
	goto aG
G:
	aB = 0
	cU = m.G1
	if cU == 2 {
		goto aN
	}
	aC = ac
	aD = 24
	ad = 18081180
	bf = aB
	bg = aB
aO:
	c4 = m.G1
	if c4 == 2 {
		goto aP
	}
	bh = aB
aQ:
	db = m.G1
	if db == 0 {
		goto aR
	}
	aF = bf
	aG = bg
aS:
	dg = m.G1
	bj = 0
	if base.B2i32(dg == bj)|base.B2i32(bh == bj) != 0 {
		goto aT
	}
	bk = ad
aU:
	dj = m.G1
	if dj == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dt = m.G1
	if dt == 1 {
		h = c
		i = ac
		j = aa
		k = o
		l = g
		n = 2
		goto a
	}
	d = bl
	goto H
aN:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 20
	cY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(C)))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aC = cZ
	aD = c0
	ad = c1
	bf = c3
	bg = c2
	goto aO
aW:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aF
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 20
	bl = 0
	goto h
aP:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bh = da
	goto aQ
aR:
	dc = m.G0
	aE = dc - 16
	m.G0 = aE
	bi = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bi
	dd = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+12)))
	df = *(*int32)(unsafe.Add(a, uint32(de+328)))
	aF = df
	aG = aE
	goto aS
aT:
	m.StepsLeft = b - 1
	dh = Fn4474(m, aF, aC, aD, ad)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aW
	}
	bk = dh
	goto aU
aV:
	m.G0 = aG + 16
	bl = bk
	goto h
I:
	bm = d + 20
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	bn = dv & 1
	if bn != 0 {
		goto aX
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = dw
aY:
	ae = bo
	af = bn
	goto J
aX:
	bo = bm
	goto aY
K:
	m.StepsLeft = b - 1
	dy = Fn7492(m, ae, 18081252, 0)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = c
		i = ae
		j = d
		k = af
		l = g
		n = 3
		goto a
	}
	aH = dy
	goto L
M:
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if dB&31 != 12 {
		aR = c
		bG = aH
		bH = d
		bI = af
		bJ = g
		goto ak
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bq = bp & -2
	aI = bq
	p = bq
	q = bp
	goto N
O:
	ag = aI
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 18081180 {
		aL = ag
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ag+52)))
	if aJ != 0 {
		ag = aJ
		goto aZ
	}
	aK = aJ
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4019(m, p, 18081180)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		h = c
		i = aK
		j = d
		k = p
		l = q
		n = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	E = aL
	bs = aL
	goto X
V:
	br = aM
	goto W
Y:
	bt = dG
	goto Z
aa:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 5) != 0 {
		goto a0
	}
a1:
	goto ab
a0:
	F = 0
	dL = m.G1
	if dL == 2 {
		goto a2
	}
	e = d
	bu = F
	G = F
	ai = F
a3:
	dU = m.G1
	if dU == 2 {
		goto a4
	}
	H = F
a5:
	d1 = m.G1
	if d1 != 0 {
		goto a6
	}
	u = base.B2i32(e == 0)
a7:
	d2 = m.G1
	if d2 == 0 {
		goto a8
	}
	bx = F
	aj = u
	v = G
	w = ai
a9:
	d3 = m.G1
	if d3 == 0 {
		goto ba
	}
bb:
	d4 = m.G1
	bz = 0
	if base.B2i32(d4 == bz)|base.B2i32(H == bz) != 0 {
		goto bc
	}
bd:
	d6 = m.G1
	if d6 == 0 {
		goto be
	}
bf:
	d7 = m.G1
	if d7 == 0 {
		goto bg
	}
	I = aj
bh:
	ea = m.G1
	if ea == 0 {
		goto bi
	}
bj:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(H == 1) != 0 {
		goto bk
	}
i:
	ee = m.G1
	if ee == 0 {
		goto j
	}
	J = I
	K = v
	L = w
e:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(H == 2) != 0 {
		goto bl
	}
bm:
	eh = m.G1
	if eh == 0 {
		goto bn
	}
	bD = J
	bE = K
	bF = L
bo:
	ei = m.G1
	if ei == 0 {
		goto bp
	}
	aP = e
bq:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(H == 3) != 0 {
		goto br
	}
bs:
	em = m.G1
	if em == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ew = m.G1
	if ew == 1 {
		h = c
		i = E
		j = d
		k = p
		l = q
		n = 5
		goto a
	}
	goto a1
a2:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 16
	dP = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	dR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	e = dQ
	bu = dR
	G = dT
	ai = dS
	goto a3
c:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = ao
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ak
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = am
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	goto j
a4:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	H = d0
	goto a5
a6:
	u = bu
	goto a7
a8:
	if u != 0 {
		J = u
		K = G
		L = ai
		goto e
	}
	if e&3 != 0 {
		J = u
		K = G
		L = ai
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN&31 != 12 {
		J = u
		K = G
		L = aN
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bw = bv & -2
	bx = bw
	aj = bw
	v = bv
	w = aN
	goto a9
ba:
	aO = bx
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 18081180 {
		goto bf
	}
	by = *(*int32)(unsafe.Add(a, uint32(aO+52)))
	if by != 0 {
		aO = by
		goto bu
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn4019(m, aj, 18081180)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		ak = e
		al = aj
		am = v
		an = w
		ao = 0
		goto c
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	bA = e + 20
	if v&1 != 0 {
		goto bv
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = d8
bw:
	d9 = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	I = base.B2i32(d9 == 18081244)
	goto bh
bv:
	bB = bA
	goto bw
bi:
	if I != 0 {
		goto i
	}
	if 33554432 <= uint32(w) {
		bD = I
		bE = v
		bF = w
		goto bo
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	ec = Fn7373(m, e, 18081244)
	a = m.M
	b = m.StepsLeft
	bC = 1
	ed = m.G1
	if ed == bC {
		ak = e
		al = I
		am = v
		an = w
		ao = bC
		goto c
	}
	goto i
bl:
	m.StepsLeft = b - 1
	Fn4020(m, e, 16796388)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		ak = e
		al = J
		am = K
		an = L
		ao = 2
		goto c
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	ej = *(*int32)(unsafe.Add(a, _consts[7]))
	aP = ej
	goto bq
br:
	m.StepsLeft = b - 1
	Fn3993(m, aP, 16841481, 0)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		ak = aP
		al = bD
		am = bE
		an = bF
		ao = 3
		goto c
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn7304(m, c, 4113, d)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		h = c
		i = E
		j = d
		k = p
		l = q
		n = 6
		goto a
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	eA = Fn7320(m, c, d)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		h = c
		i = E
		j = d
		k = p
		l = q
		n = 7
		goto a
	}
	aQ = eA
	goto af
ag:
	m.StepsLeft = b
	return aQ
ah:
	m.StepsLeft = b - 1
	Fn4103(m, x)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		h = x
		i = N
		j = O
		k = P
		l = Q
		n = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	Fn4020(m, aR, 16796388)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		h = aR
		i = bG
		j = bH
		k = bI
		l = bJ
		n = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7498(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, br, bs, bt, bu, bv, c, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, l, x, aL, V, W, X, Y, Z, aa int32
	var ab, ac, ad, aM, ae, af, ag, bM, bN, bO, bP, bQ, bR, bS, H, bT int32
	var aN, bU, bV, I, ah, bW, aO, bX, bY, A, bZ, b0, aP, aQ, y, B int32
	var C, D, w, o, p, q, r, s, t, u, v, b1, b2, J, b3, ai int32
	var aR, b4, aS, aT, aU, aV, aW, aX, aY, f, g, h, n, i, j, aZ int32
	var a0, k, b5, b6, aj, K, b7, L, ak, a1, a2, b8, b9, N, O, ca int32
	var cb, a3, cc, E, cd, a4, ce, a5, cf, a6, a7, a8, a9, ba, F, bb int32
	var cg, bc, P, bd, Q, be, bf, bg, bh, bi, ch, R, S, G, T, ci int32
	var bj, bk, bl, al, U, cj, am, bm, bn, an, ao, ap, aq, ar, as, at int32
	var au, ck, z, cl, cm, cn, bo, co, bp, av, cp, bq, aw, cq, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, cr, cs, ct, cu int32
	var cv, cw, d, cx, cy, cz int32
	e = 0
	br = m.G1
	if br == 2 {
		goto f
	}
	l = l0
	x = l1
	aL = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
	aM = e
	ae = e
	af = e
	ag = e
g:
	bM = m.G1
	if bM == 2 {
		goto h
	}
	H = e
i:
	bT = m.G1
	if bT == 0 {
		goto j
	}
	I = aL
	ah = aM
k:
	bW = m.G1
	aO = 0
	if base.B2i32(bW == aO)|base.B2i32(H == aO) != 0 {
		goto l
	}
	A = I
m:
	bZ = m.G1
	if bZ == 0 {
		goto n
	}
	aQ = V
	y = X
	B = Z
	C = aa
	D = ab
o:
	w = A
	o = aQ
	p = W
	q = Y
	r = ac
	s = ad
	t = ae
	u = af
	v = ag
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	J = w
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	aW = J
	aX = o
	aY = q
	f = r
	g = s
	h = t
	n = u
	i = v
s:
	j = aW
	aZ = aX
	a0 = p
	k = aY
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	aj = aZ
	K = a0
v:
	b7 = m.G1
	if b7 == 0 {
		goto w
	}
	N = aj
	O = K
x:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(H == 1) != 0 {
		goto y
	}
	E = N
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
	a9 = E
	ba = O
B:
	F = a9
	bb = ba
C:
	cg = m.G1
	if cg == 0 {
		goto D
	}
	bf = j
	bg = F
	bh = bb
	bi = k
E:
	ch = m.G1
	if ch == 0 {
		goto F
	}
	R = bf
	S = bg
	G = bh
	T = bi
c:
	ci = m.G1
	if G != 0 {
		goto G
	}
	bj = 1
H:
	if bj == 0 {
		w = R
		o = S
		p = G
		q = T
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	}
	bk = R
	bl = S
	al = G
	U = T
I:
	cj = m.G1
	if cj == 0 {
		goto J
	}
	bn = bk
	an = bl
	ao = al
	ap = U
	aq = f
	ar = g
	as = h
	at = n
	au = i
K:
	ck = m.G1
	if ck != 0 {
		goto L
	}
	z = 0
M:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(H == 2) != 0 {
		goto N
	}
	bo = an
O:
	co = m.G1
	if co == 0 {
		goto P
	}
	av = z
d:
	cp = m.G1
	if cp != 0 {
		goto Q
	}
	bq = 1
R:
	aw = bq
e:
	cq = m.G1
	if cq == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + -64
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
	bI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = bw
	x = bL
	aL = bx
	V = by
	W = bz
	X = bA
	Y = bB
	Z = bC
	aa = bD
	ab = bE
	ac = bF
	ad = bG
	aM = bH
	ae = bI
	af = bJ
	ag = bK
	goto g
b:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aK
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aJ
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - -64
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
	H = bS
	goto i
j:
	aN = l + 8
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	I = bV
	ah = aN
	goto k
l:
	m.StepsLeft = b - 1
	bX = m.T0[I].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		ax = I
		ay = V
		az = W
		aA = X
		aB = Y
		aC = Z
		aD = aa
		aE = ab
		aF = ac
		aG = ad
		aH = ae
		aI = af
		aJ = ag
		aK = 0
		goto b
	}
	A = bX
	goto m
n:
	b0 = base.B2i32(A == -1)
	if A == -1 {
		goto T
	}
	aP = A
U:
	aQ = b0
	y = l + 20
	B = aP
	C = l + 16
	D = l + 12
	goto o
T:
	aP = 0
	goto U
p:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	J = base.B2i32(4 < uint32(b2))
	goto q
r:
	if J != 0 {
		bn = J
		an = o
		ao = p
		ap = q
		aq = r
		ar = s
		as = t
		at = u
		au = v
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if !(uint32(aR) <= uint32(ai)) {
		b4 = *(*int32)(unsafe.Add(a, uint32(D)))
		aS = 3
		aT = l + aS
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
		aV = *(*int32)(unsafe.Add(a, uint32(y)))
		aW = aV + ai<<(uint(aS)%32)
		aX = aU
		aY = ai
		f = aR
		g = aV
		h = b4
		n = aT
		i = aU
		goto s
	}
	m.StepsLeft = b
	return 0
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = 0
	K = base.B2i32(B != b6)
	goto v
w:
	if K != 0 {
		F = aj
		bb = K
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ak = base.B2i32(L != x)
	if ak != 0 {
		b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
		b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
		N = L
		O = b9
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	a2 = base.B2i32(g != a1)
	if g != a1 {
		w = a2
		o = L
		p = ak
		q = k
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	}
	bk = a2
	bl = L
	al = ak
	U = k
	goto I
y:
	m.StepsLeft = b - 1
	cb = m.T0[O].(func(*base.Module, int32, int32) int32)(m, x, N)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cc = m.G1
	if cc == a3 {
		ax = j
		ay = N
		az = O
		aA = y
		aB = k
		aC = B
		aD = C
		aE = D
		aF = f
		aG = g
		aH = h
		aI = n
		aJ = i
		aK = a3
		goto b
	}
	E = cb
	goto z
A:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ce = base.B2i32(i != a4)
	if i != a4 {
		w = j
		o = E
		p = ce
		q = k
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	cf = base.B2i32(f != a5)
	if f != a5 {
		w = j
		o = E
		p = cf
		q = k
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	}
	a6 = base.B2i32(E == 0)
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	a8 = base.B2i32(h != a7)
	if h != a7 {
		w = j
		o = a6
		p = a8
		q = k
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	}
	a9 = a6
	ba = a8
	goto B
D:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	P = base.B2i32(g != bc)
	if g != bc {
		R = j
		S = F
		G = P
		T = k
		goto c
	}
	if F != 0 {
		R = j
		S = F
		G = P
		T = k
		goto c
	}
	bd = j + 8
	Q = k + 1
	be = base.B2i32(f != Q)
	if f != Q {
		j = bd
		aZ = be
		a0 = P
		k = Q
		goto t
	}
	bf = bd
	bg = be
	bh = P
	bi = Q
	goto E
F:
	m.StepsLeft = b
	return 0
G:
	bj = ci
	goto H
J:
	am = 0
	bm = U + 2
	switch bm {
	case 0:
		w = am
		o = bm
		p = al
		q = U
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	case 1:
		aw = am
		goto e
	default:
		av = am
		goto d
	}
L:
	z = bn
	goto M
N:
	m.StepsLeft = b - 1
	cm = Fn7499(m, l, B, x)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ax = z
		ay = an
		az = ao
		aA = y
		aB = ap
		aC = B
		aD = C
		aE = D
		aF = aq
		aG = ar
		aH = as
		aI = at
		aJ = au
		aK = 2
		goto b
	}
	bo = cm
	goto O
P:
	bp = bo + 2
	switch bp {
	case 0:
		w = z
		o = bp
		p = ao
		q = ap
		r = aq
		s = ar
		t = as
		u = at
		v = au
		goto a
	case 1:
		aw = z
		goto e
	default:
		av = z
		goto d
	}
Q:
	bq = av
	goto R
S:
	m.StepsLeft = b
	return aw
}
func Fn7499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, a4, a5, a6, a7, a8, b, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, f, l, w, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, bs, bt, bu int32
	var bv, bw, bx, by, ay, bz, az, aA, aB, aC, aD, aE, aF, aG, x, y int32
	var aH, F, G, H, I, J, aI, aJ, h, g, n, K, L, o, p, bA int32
	var bB, z, bC, bD, bE, bF, bG, q, N, r, bH, bI, aK, bJ, O, P int32
	var i, bK, aL, aM, bL, aN, bM, bN, bO, A, Q, B, j, k, bP, aO int32
	var bQ, bR, s, bS, aP, bT, bU, aQ, t, u, v, C, bV, bW, aR, aS int32
	var R, bX, S, T, U, V, W, bY, aT, X, aU, aV, aW, aX, aY, bZ int32
	var aZ, D, Y, Z, aa, ab, ac, b0, ad, ae, af, E, ag, ah, b1, a0 int32
	var a1, a2, a3, b2, b3, b4, b5, b6, b7, c, b8, b9, ca int32
	d = 0
	a4 = m.G1
	if a4 == 2 {
		goto e
	}
	f = l0
	l = l1
	w = l2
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
	ax = d
f:
	bs = m.G1
	if bs == 2 {
		goto g
	}
	ay = d
h:
	bz = m.G1
	if bz == 0 {
		goto i
	}
	aE = al
	aF = am
	aG = ao
	x = ap
	y = aq
	aH = ar
	F = as
	G = at
	H = au
	I = av
j:
	J = ai
	aI = aj
	aJ = ak
	h = aE
	g = aF
	n = an
	K = aG
	L = aH
	o = aw
	p = ax
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bA = m.G1
	if bA == 0 {
		goto l
	}
	N = aI
	r = aJ
m:
	bH = m.G1
	if bH == 0 {
		goto n
	}
	O = J
	P = N
	i = K
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	A = O
	Q = P
	B = n
	j = o
	k = p
q:
	bP = m.G1
	aO = 0
	if base.B2i32(bP == aO)|base.B2i32(ay == aO) != 0 {
		goto r
	}
	s = B
s:
	bS = m.G1
	if bS != 0 {
		goto t
	}
	aP = -2
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if k != bT {
		D = aP
		Y = g
		Z = s
		aa = i
		ab = j
		ac = k
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if j != bU {
		D = aP
		Y = g
		Z = s
		aa = i
		ab = j
		ac = k
		goto b
	}
	aQ = base.B2i32(s == 0)
u:
	t = s
	u = j
	v = k
	C = aQ
c:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	S = C
	T = t
	U = i
	V = u
	W = v
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	aT = S
	X = g
	aU = T
	aV = U
	aW = V
	aX = W
y:
	if X != 0 {
		goto z
	}
	aY = r
A:
	bZ = m.G1
	if bZ != 0 {
		goto B
	}
	aZ = aY
C:
	D = aZ
	Y = X
	Z = aU
	aa = aV
	ab = aW
	ac = aX
b:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	ad = D
	ae = Y
	af = Z
	E = aa
	ag = ab
	ah = ac
d:
	b1 = m.G1
	if b1 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 76
	a8 = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = a9
	l = br
	w = ba
	ai = bb
	aj = bc
	ak = bd
	al = be
	am = bf
	an = bh
	ao = bg
	ap = bi
	aq = bj
	ar = bk
	as = bl
	at = bm
	au = bn
	av = bo
	aw = bp
	ax = bq
	goto f
F:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 76
	m.StepsLeft = e
	return 0
g:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ay = by
	goto h
i:
	az = -1
	aA = f + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aC = f + 20
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = int32(int64(az<<(uint(aB)%32))^int64(az)) & l
	aF = aD
	aG = aB
	x = f + 12
	y = f + 16
	aH = l
	F = aA
	G = f + 2
	H = aC
	I = aD
	goto j
l:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = int32(int64(g) + int64(int32(8)<<(uint(bB)%32)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch bC {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z+h<<2)))
	q = bG
a:
	N = base.B2i32(uint32(q) < 2)
	r = q
	goto m
I:
	bF = *(*int32)(unsafe.Add(a, uint32(z+h<<2)))
	q = bF
	goto a
H:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(z+h<<1))))
	q = bE
	goto a
G:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(z+h))))
	q = bD
	goto a
n:
	if N != 0 {
		S = J
		T = n
		U = K
		V = o
		W = p
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	aK = I + r<<3
	bJ = *(*int32)(unsafe.Add(a, uint32(aK-16)))
	O = aK
	P = base.B2i32(bJ == l)
	i = bI
	goto o
p:
	aL = 0
	if P == aL {
		t = n
		u = o
		v = p
		C = aL
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(O-12)))
	if w == aM {
		t = n
		u = o
		v = p
		C = 1
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	aN = f + 3
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bN = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	A = aM
	Q = aN
	B = bO
	j = bL
	k = bM
	goto q
r:
	m.StepsLeft = e - 1
	bQ = m.T0[B].(func(*base.Module, int32, int32) int32)(m, w, A)
	a = m.M
	e = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto F
	}
	s = bQ
	goto s
t:
	aQ = A
	goto u
v:
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if bW != i {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	aS = base.B2i32(g != aR)
	R = (aS | C) & 1
	if R != 0 {
		aT = R
		X = aS
		aU = t
		aV = i
		aW = u
		aX = v
		goto y
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ad = R
	ae = aR
	af = t
	E = bX
	ag = u
	ah = v
	goto d
J:
	m.StepsLeft = e
	return -2
x:
	if r != 0 {
		ad = S
		ae = g
		af = T
		E = U
		ag = V
		ah = W
		goto d
	}
	m.StepsLeft = e
	return -1
z:
	aY = -2
	goto A
B:
	aZ = aT
	goto C
D:
	m.StepsLeft = e
	return D
E:
	a0 = int32(uint32(L) >> 11)
	a1 = a0 + h*5 + 1
	a2 = -1
	a3 = int32(int64(a2<<(uint(E)%32)) ^ int64(a2))
	J = ad
	aI = a1
	aJ = a3
	h = a1 & a3
	g = ae
	n = af
	K = E
	L = a0
	o = ag
	p = ah
	goto k
}
func Fn7503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, a1, a2, a3, a4, a5, b, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, f, l, v, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, bo, bp, bq, br, bs int32
	var bt, bu, au, bv, av, aw, ax, ay, az, aA, aB, aC, aD, w, x, E int32
	var F, G, H, aE, aF, g, h, n, I, J, o, p, bw, bx, y, by int32
	var bz, bA, bB, bC, q, z, K, bD, bE, aG, bF, L, N, i, bG, aH int32
	var aI, bH, aJ, bI, bJ, bK, A, O, B, j, k, bL, aK, bM, bN, r int32
	var bO, aL, bP, bQ, aM, s, t, u, C, bR, bS, aN, aO, aP, bT, P int32
	var Q, R, S, T, bU, aQ, U, aR, aS, aT, aU, aV, bV, aW, V, W int32
	var X, Y, Z, aa, bW, ab, ac, D, ad, ae, bX, aX, aY, aZ, a0, bY int32
	var bZ, b0, b1, b2, b3, c, b4, b5, b6 int32
	d = 0
	a1 = m.G1
	if a1 == 2 {
		goto e
	}
	f = l0
	l = l1
	v = l2
	af = d
	ag = d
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
f:
	bo = m.G1
	if bo == 2 {
		goto g
	}
	au = d
h:
	bv = m.G1
	if bv == 0 {
		goto i
	}
	aA = ah
	aB = ai
	aC = ak
	aD = al
	w = am
	x = an
	E = ap
	F = aq
	G = ar
	H = as
j:
	aE = af
	aF = ag
	g = aA
	h = aB
	n = aj
	I = aC
	J = aD
	o = ao
	p = at
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bw = m.G1
	if bw == 0 {
		goto l
	}
	z = aE
	K = aF
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	L = z
	N = K
	i = I
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	A = L
	O = N
	B = n
	j = o
	k = p
q:
	bL = m.G1
	aK = 0
	if base.B2i32(bL == aK)|base.B2i32(au == aK) != 0 {
		goto r
	}
	r = B
s:
	bO = m.G1
	if bO != 0 {
		goto t
	}
	aL = -2
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if j != bP {
		V = aL
		W = h
		X = r
		Y = i
		Z = j
		aa = k
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if k != bQ {
		V = aL
		W = h
		X = r
		Y = i
		Z = j
		aa = k
		goto b
	}
	aM = base.B2i32(r == 0)
u:
	s = r
	t = j
	u = k
	C = aM
c:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	P = C
	Q = s
	R = i
	S = t
	T = u
w:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	aQ = P
	U = h
	aR = Q
	aS = R
	aT = S
	aU = T
y:
	if U != 0 {
		goto z
	}
	aV = g
A:
	bV = m.G1
	if bV != 0 {
		goto B
	}
	aW = aV
C:
	V = aW
	W = U
	X = aR
	Y = aS
	Z = aT
	aa = aU
b:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	ab = W
	ac = X
	D = Y
	ad = Z
	ae = aa
d:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 72
	a5 = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = a6
	l = bn
	v = a7
	af = a8
	ag = a9
	ah = ba
	ai = bb
	aj = be
	ak = bc
	al = bd
	am = bf
	an = bg
	ao = bh
	ap = bi
	aq = bj
	ar = bk
	as = bl
	at = bm
	goto f
F:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 72
	m.StepsLeft = e
	return 0
g:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	au = bu
	goto h
i:
	av = -1
	aw = f + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ay = f + 20
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = int32(int64(av<<(uint(ax)%32))^int64(av)) & l
	aB = az
	aC = ax
	aD = l
	w = f + 12
	x = f + 16
	E = aw
	F = f + 2
	G = ay
	H = az
	goto j
l:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = int32(int64(h) + int64(int32(8)<<(uint(bx)%32)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch by {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y+g<<2)))
	q = bC
a:
	z = q
	K = base.B2i32(uint32(q) < 2)
	goto m
I:
	bB = *(*int32)(unsafe.Add(a, uint32(y+g<<2)))
	q = bB
	goto a
H:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(y+g<<1))))
	q = bA
	goto a
G:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(y+g))))
	q = bz
	goto a
n:
	if K != 0 {
		P = z
		Q = n
		R = I
		S = o
		T = p
		goto w
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = H + z<<3
	bF = *(*int32)(unsafe.Add(a, uint32(aG-16)))
	L = aG
	N = base.B2i32(bF == l)
	i = bE
	goto o
p:
	aH = 0
	if N == aH {
		s = n
		t = o
		u = p
		C = aH
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(L-12)))
	if v == aI {
		s = n
		t = o
		u = p
		C = 1
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	aJ = f + 3
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bJ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	A = aI
	O = aJ
	B = bK
	j = bI
	k = bH
	goto q
r:
	m.StepsLeft = e - 1
	bM = m.T0[B].(func(*base.Module, int32, int32) int32)(m, v, A)
	a = m.M
	e = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto F
	}
	r = bM
	goto s
t:
	aM = A
	goto u
v:
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if bS != i {
		goto J
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	aO = base.B2i32(h != aN)
	aP = (aO | C) & 1
	if aP != 0 {
		aQ = aP
		U = aO
		aR = s
		aS = i
		aT = t
		aU = u
		goto y
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ab = aN
	ac = s
	D = bT
	ad = t
	ae = u
	goto d
J:
	m.StepsLeft = e
	return -2
x:
	if P != 0 {
		ab = h
		ac = Q
		D = R
		ad = S
		ae = T
		goto d
	}
	m.StepsLeft = e
	return -1
z:
	aV = -2
	goto A
B:
	aW = aQ
	goto C
D:
	m.StepsLeft = e
	return V
E:
	aX = int32(uint32(J) >> 11)
	aY = aX + g*5 + 1
	aZ = -1
	a0 = int32(int64(aZ<<(uint(D)%32)) ^ int64(aZ))
	aE = a0
	aF = aY
	g = aY & a0
	h = ab
	n = ac
	I = D
	J = aX
	o = ad
	p = ae
	goto k
}
func Fn7512(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bF, bG, bH, bI, bJ, d, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, Y, B, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, bW int32
	var bX, bY, bZ, b0, b1, b2, C, b3, aI, aJ, aK, j, aL, D, r, s int32
	var E, l, t, u, v, w, b4, Z, aM, b5, aN, b6, aO, aa, h, b7 int32
	var b8, b9, F, ca, aP, cb, cc, ab, cd, aQ, ac, aR, aS, aT, aU, k int32
	var ce, aV, cf, cg, aW, aX, aY, aZ, ad, ae, a0, a1, n, o, ch, a2 int32
	var x, af, a3, g, p, ci, i, cj, a4, ck, c, cl, a5, G, cm, y int32
	var cn, co, cp, cq, cr, H, cs, ct, cu, cv, I, a6, a7, a8, cw, cx int32
	var cy, cz, cA, cB, cC, a9, cD, cE, ag, ba, bb, bc, bd, be, cF, J int32
	var cG, bf, K, bg, L, cH, bh, cI, bi, bj, bk, bl, bm, cJ, ah, ai int32
	var cK, bn, cL, cM, cN, cO, cP, cQ, cR, cS, N, cT, cU, cV, bo, cW int32
	var cX, bp, bq, O, cY, cZ, aj, c0, br, c1, P, c2, z, c3, ak, bs int32
	var al, bt, c4, Q, c5, am, c6, c7, R, S, c8, c9, da, db, dc, T int32
	var dd, de, bu, df, q, dg, dh, U, di, dj, dk, an, dl, bv, bw, bx int32
	var by, bz, A, V, W, dm, dn, bA, ao, bB, bC, X, do, bD, bE, dp int32
	var ap, aq, ar, as, at, au, av, aw, ax, dq, dr, ds, dt, du, dv, e int32
	var dw, dx, dy int32
	var dz int64
	f = 0
	bF = m.G1
	if bF == 2 {
		goto l
	}
	Y = l0
	B = l1
	ay = f
	az = f
	aA = f
	aB = f
	aC = f
	aD = f
	aE = f
	aF = f
	aG = f
	aH = f
m:
	bW = m.G1
	if bW == 2 {
		goto n
	}
	C = f
o:
	b3 = m.G1
	if b3 == 0 {
		goto p
	}
	aK = ay
	j = aC
	aL = aD
q:
	D = aK
	r = az
	s = aA
	E = aB
	l = aL
	t = aE
	u = aF
	v = aG
	w = aH
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	aa = D
	h = E
s:
	b7 = m.G1
	if b7 == 0 {
		goto t
	}
	F = aa
u:
	ca = m.G1
	aP = 0
	if base.B2i32(ca == aP)|base.B2i32(C == aP) != 0 {
		goto v
	}
	ab = F
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	aS = ab
	aT = l
y:
	aU = aS
	k = aT
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	ad = aU
	ae = r
	a0 = t
	a1 = u
	n = v
	o = w
B:
	ch = m.G1
	if ch == 0 {
		goto C
	}
	a2 = ad
D:
	x = a2
	af = ae
	a3 = s
	g = a0
	p = a1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = m.G1
	if ci != 0 {
		goto F
	}
	i = base.B2i32(k == g&2147483647)
G:
	cj = m.G1
	if cj == 0 {
		goto H
	}
	c = af
I:
	cl = m.G1
	if cl == 0 {
		goto J
	}
	G = x
K:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(C == 1) != 0 {
		goto L
	}
M:
	cX = m.G1
	if cX == 0 {
		goto N
	}
	P = G
O:
	c2 = m.G1
	if c2 == 0 {
		goto P
	}
	U = i
Q:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(C == 2) != 0 {
		goto R
	}
	an = U
S:
	dl = m.G1
	if dl == 0 {
		goto T
	}
	by = c
	bz = an
U:
	A = P
	V = by
	W = bz
c:
	dm = m.G1
	if dm == 0 {
		goto V
	}
	bC = V
W:
	X = bC
d:
	do = m.G1
	if do != 0 {
		goto X
	}
	bD = 0
Y:
	bE = bD
Z:
	dp = m.G1
	if dp == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 48
	bJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = bK
	B = bV
	ay = bL
	az = bM
	aA = bN
	aB = bO
	aC = bP
	aD = bQ
	aE = bR
	aF = bS
	aG = bT
	aH = bU
	goto m
e:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ax
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aw
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 48
	m.StepsLeft = b
	return 0
n:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	C = b2
	goto o
p:
	aI = m.G0
	aJ = aI - 16
	m.G0 = aJ
	aK = aI
	j = aJ
	aL = 0
	goto q
r:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Z
	aM = Z + 20
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	aN = b5 & 1
	if aN != 0 {
		goto ab
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = b6
ac:
	aa = aN
	h = aO
	goto s
ab:
	aO = aM
	goto ac
t:
	if l != 0 {
		aU = aa
		k = l
		goto z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	F = b9
	goto u
v:
	m.StepsLeft = b - 1
	cb = m.T0[F].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		ap = F
		aq = r
		ar = s
		as = l
		at = t
		au = u
		av = v
		aw = w
		ax = 0
		goto e
	}
	ab = cb
	goto w
x:
	aQ = 2147483647
	ac = ab & aQ
	if ac != 0 {
		goto ad
	}
	aR = aQ
ae:
	aS = ac
	aT = aR
	goto y
ad:
	aR = ac
	goto ae
A:
	aV = h + 16
	cf = *(*int32)(unsafe.Add(a, uint32(aV)))
	cg = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aW = cg - 1
	aX = aW & k
	aY = cf + aX<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	ad = base.B2i32(aZ == 0)
	ae = aY
	a0 = aZ
	a1 = aX
	n = aV
	o = aW
	goto B
C:
	if ad != 0 {
		X = ae
		goto d
	}
	a2 = 1
	goto D
F:
	i = a3
	goto G
H:
	if i != 0 {
		ck = *(*int32)(unsafe.Add(a, uint32(af+4)))
		c = ck
		goto I
	}
	a4 = base.B2i32(g < 0)
	if g < 0 {
		A = x
		V = a4
		W = i
		goto c
	}
	X = a4
	goto d
J:
	switch c {
	case 0, 1:
		A = x
		V = c
		W = i
		goto c
	case 2:
	default:
		P = x
		goto O
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[54]))
	if a5 != 0 {
		D = a5
		r = c
		s = i
		E = h
		l = k
		t = g
		u = p
		v = n
		w = o
		goto b
	}
	G = j + 8
	goto K
L:
	y = 0
	cn = m.G1
	if cn == 2 {
		goto af
	}
	I = G
	a6 = y
	a7 = y
	a8 = y
ag:
	cw = m.G1
	if cw == 2 {
		goto ah
	}
	a9 = y
ai:
	cD = m.G1
	if cD == 0 {
		goto aj
	}
	bf = y
	K = a6
	bg = a7
	L = a8
ak:
	cH = m.G1
	if cH == 0 {
		goto al
	}
	ai = bg
am:
	cK = m.G1
	bn = 0
	if base.B2i32(cK == bn)|base.B2i32(a9 == bn) != 0 {
		goto an
	}
f:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
g:
	bo = 1
	cW = m.G1
	if cW == bo {
		ap = G
		aq = c
		ar = i
		as = k
		at = g
		au = p
		av = n
		aw = o
		ax = bo
		goto e
	}
	goto M
af:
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
	I = cs
	a6 = cv
	a7 = ct
	a8 = cu
	goto ag
ap:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(N))) = I
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 16
	goto g
ah:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a9 = cC
	goto ai
aj:
	cE = m.G0
	ag = cE - 16
	m.G0 = ag
	ba = *(*int32)(unsafe.Add(a, _consts[53]))
	bb = *(*int32)(unsafe.Add(a, _consts[54]))
	if bb != 0 {
		J = bb
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bc
	bd = 0
	be = *(*int32)(unsafe.Add(a, uint32(bc+28)))
	if be == bd {
		J = bd
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(be+12)))
	J = cF
h:
	cG = *(*int32)(unsafe.Add(a, uint32(ba+44)))
	bf = base.B2i32(J != cG)
	K = ag
	bg = J
	L = ba
	goto ak
al:
	if bf == 0 {
		goto aq
	}
	bj = *(*int32)(unsafe.Add(a, _consts[54]))
	if bj != 0 {
		ah = bj
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bk
	bl = 0
	bm = *(*int32)(unsafe.Add(a, uint32(bk+28)))
	if bm == bl {
		ah = bl
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	ah = cJ
i:
	ai = ah
	goto am
aq:
	bh = L + 48
	cI = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = cI + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	*(*int32)(unsafe.Add(a, uint32(I))) = bi
	goto f
an:
	m.StepsLeft = b - 1
	Fn9086(m, ai, L, I)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto ap
	}
	goto f
ao:
	m.G0 = K + 16
	goto g
N:
	bp = *(*int32)(unsafe.Add(a, _consts[54]))
	if bp != 0 {
		D = bp
		r = c
		s = i
		E = h
		l = k
		t = g
		u = p
		v = n
		w = o
		goto b
	}
	bq = j + 8
	O = *(*int32)(unsafe.Add(a, _consts[53]))
	cY = *(*int32)(unsafe.Add(a, uint32(O+184)))
	cZ = *(*int32)(unsafe.Add(a, uint32(O+44)))
	if cY == cZ {
	}
	aj = O + 48
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	br = c0 - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = br
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if c1 == 0 {
		goto ar
	}
as:
	D = bq
	r = c
	s = i
	E = h
	l = k
	t = g
	u = p
	v = n
	w = o
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(O+44))) = 0
	goto as
P:
	if c&3 == 0 {
		goto at
	}
au:
	dg = *(*int32)(unsafe.Add(a, uint32(h+12)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	U = dh
	goto Q
at:
	z = 0
	c3 = m.G0
	ak = c3 - 16
	m.G0 = ak
	if c == z {
		q = z
		goto a
	}
	if c&3 != 0 {
		q = z
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[54]))
	if bs == 0 {
		goto av
	}
	Q = bs
aw:
	if Q != 0 {
		goto ax
	}
ay:
	am = Q
j:
	m.StepsLeft = b - 1
	c6 = Fn4448(m, am)
	a = m.M
	b = m.StepsLeft
	R = c6
az:
	S = 0
	c8 = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if c8 == S {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	da = *(*int32)(unsafe.Add(a, uint32(c9+36)))
	if da == R {
		goto k
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(R+16))))
	if db&128 == 0 {
		q = S
		goto a
	}
k:
	dc = *(*int32)(unsafe.Add(a, uint32(R+1340)))
	if dc == 0 {
		q = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(T+28))))
	if dd&1 == 0 {
		q = S
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(T+8)))
	de = *(*int32)(unsafe.Add(a, uint32(T+4)))
	bu = base.I32_wrap_i64(int64(uint64(dz*base.I64_extend_i32_u(c-de)) >> 48))
	df = *(*int32)(unsafe.Add(a, uint32(T+int32(uint32(bu)>>3)&8188+316)))
	q = int32(uint32(df^-1)>>(uint(bu)%32)) & 1
a:
	m.G0 = ak + 16
	if q != 0 {
		A = P
		V = c
		W = q
		goto c
	}
	goto au
aA:
	c7 = *(*int32)(unsafe.Add(a, uint32(Q+328)))
	R = c7
	goto az
av:
	al = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	if al == 0 {
		am = z
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if bt == 0 {
		am = z
		goto j
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	Q = c4
	goto aw
ax:
	c5 = *(*int32)(unsafe.Add(a, _consts[55]))
	if c5 == 0 {
		goto aA
	}
	goto ay
R:
	m.StepsLeft = b - 1
	dj = m.T0[U].(func(*base.Module, int32, int32) int32)(m, B, c)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		ap = P
		aq = c
		ar = U
		as = k
		at = g
		au = p
		av = n
		aw = o
		ax = 2
		goto e
	}
	an = dj
	goto S
T:
	bv = 0
	bw = base.B2i32(an == bv)
	if bw == bv {
		goto aB
	}
	bx = base.B2i32(0 <= g)
	if 0 <= g {
		X = bx
		goto d
	}
	by = bx
	bz = bw
	goto U
aB:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 12
	bE = c
	goto Z
V:
	dn = *(*int32)(unsafe.Add(a, uint32(n)))
	bA = (A + p) & o
	ao = dn + bA<<3
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bB != 0 {
		x = A + 1
		af = ao
		a3 = W
		g = bB
		p = bA
		goto E
	}
	bC = ao
	goto W
X:
	bD = X
	goto Y
aa:
	m.G0 = j + 16
	m.StepsLeft = b
	return bE
}
func Fn7737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aP, aQ, aR, aS, aT, q, aU, aV, aW, aX, aY, r, s, c, ag int32
	var Q, aZ, a0, a1, a2, a3, a4, a5, h, a6, a7, ah, g, a8, ai, a9 int32
	var ba, d, bb, bc, t, bd, be, bf, bg, bh, u, bi, bj, bk, bl, bm int32
	var e, aj, ak, R, S, bn, bo, bp, bq, br, bs, bt, x, bu, al, y int32
	var z, bv, am, bw, an, bx, by, i, bz, A, T, B, C, bA, ao, ap int32
	var D, E, bB, aq, bC, bD, ar, bE, as, U, bF, bG, at, bH, au, av int32
	var V, W, bI, bJ, bK, bL, aw, j, bM, ax, X, Y, Z, aa, ab, bN int32
	var bO, bP, bQ, bR, bS, v, bT, bU, bV, ay, bW, bX, bY, az, aA, F int32
	var G, bZ, aB, b0, b1, b2, aC, H, b3, aD, aE, b4, b5, I, b6, ac int32
	var f, b7, b8, b9, aF, ca, aG, cb, aH, cc, cd, J, ce, ad, p, aI int32
	var aJ, aK, cf, aL, aM, cg, ch, K, ci, cj, ck, ae, cl, L, cm, N int32
	var cn, co, cp, aN, cq, O, cr, cs, ct, af, cu, cv, cw, cx, cy, cz int32
	var aO, k, l, n, o, cA, cB, cC, cD, cE, cF, w, cG, cH, cI int32
	P = 0
	aP = m.G1
	if aP == 2 {
		goto k
	}
	r = l0
	s = l1
	c = l2
	ag = P
	Q = P
l:
	aZ = m.G1
	if aZ == 2 {
		goto m
	}
	h = P
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	g = ag
p:
	a8 = m.G1
	ai = 0
	if base.B2i32(a8 == ai)|base.B2i32(h == ai) != 0 {
		goto q
	}
	d = Q
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
t:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	F = r
	G = s
x:
	bZ = m.G1
	if F != 0 {
		goto y
	}
	aB = 1
z:
	if aB != 0 {
		goto A
	}
	H = G
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	ac = F
	f = H
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	K = ac
F:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	ck = m.G1
	if ck == 0 {
		goto I
	}
	ae = K
f:
	cl = m.G1
	if cl != 0 {
		goto J
	}
	L = base.B2i32(uint32(d) < 4194304)
K:
	cm = m.G1
	if cm == 0 {
		goto L
	}
	N = L
M:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 4) != 0 {
		goto N
	}
O:
	cp = m.G1
	if cp == 0 {
		goto b
	}
	aN = N
P:
	cq = m.G1
	if cq != 0 {
		goto Q
	}
	O = g + 12
R:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
	af = O
T:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 6) != 0 {
		goto U
	}
V:
	cw = m.G1
	if cw == 0 {
		goto b
	}
g:
	cx = m.G1
	if cx == 0 {
		goto W
	}
b:
	cy = m.G1
	if cy == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = aU
	s = aY
	c = aV
	ag = aW
	Q = aX
	goto l
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = o
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 20
	m.StepsLeft = b
	return 0
m:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	h = a5
	goto n
o:
	a7 = m.G0
	ah = a7 - 16
	m.G0 = ah
	g = ah
	goto p
q:
	m.StepsLeft = b - 1
	a9 = Fn7830(m, r, s, 8192)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = r
		l = s
		n = Q
		o = 0
		goto a
	}
	d = a9
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	goto t
u:
	t = 0
	bd = m.G1
	if bd == 2 {
		goto Y
	}
	e = c
	aj = t
	ak = t
	R = t
	S = t
Z:
	bn = m.G1
	if bn == 2 {
		goto aa
	}
	x = t
ab:
	bu = m.G1
	if bu == 0 {
		goto ac
	}
	y = aj
	z = ak
ad:
	bv = m.G1
	if z != 0 {
		goto ae
	}
	am = 1
af:
	if am == 0 {
		j = y
		goto c
	}
	bw = m.G1
	an = 0
	if base.B2i32(bw == an)|base.B2i32(x == an) != 0 {
		goto ag
	}
ah:
	by = m.G1
	if by == 0 {
		goto ai
	}
	A = y
	T = z
	B = R
	C = S
aj:
	bA = m.G1
	if bA == 0 {
		goto ak
	}
	D = A
	E = T
al:
	bB = m.G1
	if E != 0 {
		goto am
	}
	aq = 1
an:
	if aq != 0 {
		goto ao
	}
	U = D
ap:
	bF = m.G1
	if bF == 0 {
		goto aq
	}
	au = U
	av = E
ar:
	V = au
	W = av
as:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(x == 2) != 0 {
		goto at
	}
au:
	bK = m.G1
	if bK == 0 {
		goto av
	}
	aw = V
aw:
	j = aw
c:
	bM = m.G1
	ax = 3145728
	if base.B2i32(bM == 0)&base.B2i32(j&ax == ax) != 0 {
		goto ax
	}
h:
	ay = 1
	bW = m.G1
	if bW == ay {
		k = r
		l = s
		n = d
		o = ay
		goto a
	}
	goto v
Y:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bi
	aj = bm
	ak = bj
	R = bl
	S = bk
	goto Z
d:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ab
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Z
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	goto h
aa:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	x = bt
	goto ab
ac:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	y = al
	z = base.B2i32(al&1074288640 == 0)
	goto ad
ae:
	am = bv
	goto af
ag:
	m.StepsLeft = b - 1
	Fn7531(m, e)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		X = y
		Y = z
		Z = R
		aa = S
		ab = 0
		goto d
	}
	goto ah
ai:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i&8192 == 0 {
		j = i
		goto c
	}
	if e == 0 {
		j = i
		goto c
	}
	if e&3 != 0 {
		j = i
		goto c
	}
	if i&1073745920 == 0 {
		j = i
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e+12)))
	A = i
	T = 1
	B = base.B2i32(uint32(i&532676608) < 12582912)
	C = bz
	goto aj
ak:
	if B != 0 {
		V = A
		W = T
		goto as
	}
	ao = 127
	ap = int32(uint32(A)>>22) & ao
	D = ap
	E = base.B2i32(ap != ao)
	goto al
am:
	aq = bB
	goto an
ao:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(x == 1) != 0 {
		goto ay
	}
	as = D
az:
	U = as
	goto ap
ay:
	m.StepsLeft = b - 1
	bD = Fn3568(m, e)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bE = m.G1
	if bE == ar {
		X = D
		Y = E
		Z = B
		aa = C
		ab = ar
		goto d
	}
	as = bD
	goto az
aq:
	m.StepsLeft = b - 1
	bG = Fn3575(m, U)
	a = m.M
	b = m.StepsLeft
	at = bG + 12
	bH = *(*int32)(unsafe.Add(a, uint32(at)))
	au = at
	av = bH
	goto ar
at:
	m.StepsLeft = b - 1
	Fn7521(m, e, C, 0, W)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		X = V
		Y = W
		Z = B
		aa = C
		ab = 2
		goto d
	}
	goto au
av:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = bL
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(e))) = j & -3145729
	goto h
w:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	az = 127
	aA = int32(uint32(bY)>>22) & az
	F = base.B2i32(aA != az)
	G = aA
	goto x
y:
	aB = bZ
	goto z
A:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 2) != 0 {
		goto aA
	}
	aC = G
aB:
	H = aC
	goto B
aA:
	m.StepsLeft = b - 1
	b1 = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		k = F
		l = G
		n = d
		o = 2
		goto a
	}
	aC = b1
	goto aB
C:
	aD = 0
	if H < aD {
		I = aD
		goto i
	}
	aE = H & 16777215
	b4 = *(*int32)(unsafe.Add(a, _consts[60]))
	if b4 <= aE {
		I = 0
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aE<<4)+uint32(_consts[61])))
	I = b5
i:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(I+71))))
	ac = b6 & 1
	f = I
	goto D
E:
	if ac != 0 {
		cg = *(*int32)(unsafe.Add(a, uint32(f+4)))
		*(*int32)(unsafe.Add(a, uint32(g))) = cg
		ch = *(*int32)(unsafe.Add(a, _consts[71]))
		K = ch
		goto F
	}
	if 4194304 <= uint32(d) {
		goto aC
	}
aD:
	aF = d & 1048576
	if aF != 0 {
		ae = aF
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if ca&3145728 == 1048576 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, _consts[57]))
	cb = base.B2i32(f != aG)
	if f != aG {
		ae = cb
		goto f
	}
e:
	aH = c + 16
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cc&32 != 0 {
		goto aE
	}
	J = aH
aF:
	ce = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ad = J + ce
	if uint32(ad) <= uint32(J) {
		goto b
	}
	p = J
	aI = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 26 <= uint32((aJ-97)&255) {
		goto aG
	}
	cf = aJ - 32
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cf)
	aL = 1
	aM = p + aL
	if aM != ad {
		p = aM
		aI = aL
		goto j
	}
	goto g
aC:
	b8 = *(*int32)(unsafe.Add(a, _consts[68]))
	if f == b8 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if b9 == 1 {
		goto e
	}
	goto aD
aE:
	cd = *(*int32)(unsafe.Add(a, uint32(aH)))
	J = cd
	goto aF
aG:
	aK = p + 1
	if aK != ad {
		p = aK
		goto j
	}
	if aI == 0 {
		goto b
	}
	goto g
G:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16816346, g)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		k = K
		l = f
		n = d
		o = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	L = ae
	goto K
L:
	if L != 0 {
		aN = L
		goto P
	}
	N = g + 12
	goto M
N:
	m.StepsLeft = b - 1
	Fn7831(m, c, c, N, f)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		k = N
		l = f
		n = d
		o = 4
		goto a
	}
	goto O
Q:
	O = aN
	goto R
S:
	m.StepsLeft = b - 1
	cs = Fn7832(m, c, O, f)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		k = O
		l = f
		n = d
		o = 5
		goto a
	}
	af = cs
	goto T
U:
	m.StepsLeft = b - 1
	Fn7584(m, c, af)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		k = af
		l = f
		n = d
		o = 6
		goto a
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d | 262144
	goto b
X:
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.G0 = g + 16
	if cz&262144 != 0 {
		goto aH
	}
	aO = 2
aI:
	m.StepsLeft = b
	return aO
aH:
	aO = c
	goto aI
}
func Fn7738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aP, aQ, aR, aS, aT, q, aU, aV, aW, aX, aY, r, s, c, ag int32
	var Q, aZ, a0, a1, a2, a3, a4, a5, h, a6, a7, ah, g, a8, ai, a9 int32
	var ba, d, bb, bc, t, bd, be, bf, bg, bh, u, bi, bj, bk, bl, bm int32
	var e, aj, ak, R, S, bn, bo, bp, bq, br, bs, bt, x, bu, al, y int32
	var z, bv, am, bw, an, bx, by, i, bz, A, T, B, C, bA, ao, ap int32
	var D, E, bB, aq, bC, bD, ar, bE, as, U, bF, bG, at, bH, au, av int32
	var V, W, bI, bJ, bK, bL, aw, j, bM, ax, X, Y, Z, aa, ab, bN int32
	var bO, bP, bQ, bR, bS, v, bT, bU, bV, ay, bW, bX, bY, az, aA, F int32
	var G, bZ, aB, b0, b1, b2, aC, H, b3, aD, aE, b4, b5, I, b6, ac int32
	var f, b7, b8, b9, aF, ca, aG, cb, aH, cc, cd, J, ce, ad, p, aI int32
	var aJ, aK, cf, aL, aM, cg, ch, K, ci, cj, ck, ae, cl, L, cm, N int32
	var cn, co, cp, aN, cq, O, cr, cs, ct, af, cu, cv, cw, cx, cy, cz int32
	var aO, k, l, n, o, cA, cB, cC, cD, cE, cF, w, cG, cH, cI int32
	P = 0
	aP = m.G1
	if aP == 2 {
		goto k
	}
	r = l0
	s = l1
	c = l2
	ag = P
	Q = P
l:
	aZ = m.G1
	if aZ == 2 {
		goto m
	}
	h = P
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	g = ag
p:
	a8 = m.G1
	ai = 0
	if base.B2i32(a8 == ai)|base.B2i32(h == ai) != 0 {
		goto q
	}
	d = Q
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
t:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	F = r
	G = s
x:
	bZ = m.G1
	if F != 0 {
		goto y
	}
	aB = 1
z:
	if aB != 0 {
		goto A
	}
	H = G
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	ac = F
	f = H
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	K = ac
F:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	ck = m.G1
	if ck == 0 {
		goto I
	}
	ae = K
f:
	cl = m.G1
	if cl != 0 {
		goto J
	}
	L = base.B2i32(uint32(d) < 4194304)
K:
	cm = m.G1
	if cm == 0 {
		goto L
	}
	N = L
M:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 4) != 0 {
		goto N
	}
O:
	cp = m.G1
	if cp == 0 {
		goto b
	}
	aN = N
P:
	cq = m.G1
	if cq != 0 {
		goto Q
	}
	O = g + 12
R:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
	af = O
T:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 6) != 0 {
		goto U
	}
V:
	cw = m.G1
	if cw == 0 {
		goto b
	}
g:
	cx = m.G1
	if cx == 0 {
		goto W
	}
b:
	cy = m.G1
	if cy == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = aU
	s = aY
	c = aV
	ag = aW
	Q = aX
	goto l
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = o
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 20
	m.StepsLeft = b
	return 0
m:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	h = a5
	goto n
o:
	a7 = m.G0
	ah = a7 - 16
	m.G0 = ah
	g = ah
	goto p
q:
	m.StepsLeft = b - 1
	a9 = Fn7830(m, r, s, 16384)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = r
		l = s
		n = Q
		o = 0
		goto a
	}
	d = a9
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	goto t
u:
	t = 0
	bd = m.G1
	if bd == 2 {
		goto Y
	}
	e = c
	aj = t
	ak = t
	R = t
	S = t
Z:
	bn = m.G1
	if bn == 2 {
		goto aa
	}
	x = t
ab:
	bu = m.G1
	if bu == 0 {
		goto ac
	}
	y = aj
	z = ak
ad:
	bv = m.G1
	if z != 0 {
		goto ae
	}
	am = 1
af:
	if am == 0 {
		j = y
		goto c
	}
	bw = m.G1
	an = 0
	if base.B2i32(bw == an)|base.B2i32(x == an) != 0 {
		goto ag
	}
ah:
	by = m.G1
	if by == 0 {
		goto ai
	}
	A = y
	T = z
	B = R
	C = S
aj:
	bA = m.G1
	if bA == 0 {
		goto ak
	}
	D = A
	E = T
al:
	bB = m.G1
	if E != 0 {
		goto am
	}
	aq = 1
an:
	if aq != 0 {
		goto ao
	}
	U = D
ap:
	bF = m.G1
	if bF == 0 {
		goto aq
	}
	au = U
	av = E
ar:
	V = au
	W = av
as:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(x == 2) != 0 {
		goto at
	}
au:
	bK = m.G1
	if bK == 0 {
		goto av
	}
	aw = V
aw:
	j = aw
c:
	bM = m.G1
	ax = 3145728
	if base.B2i32(bM == 0)&base.B2i32(j&ax == ax) != 0 {
		goto ax
	}
h:
	ay = 1
	bW = m.G1
	if bW == ay {
		k = r
		l = s
		n = d
		o = ay
		goto a
	}
	goto v
Y:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bi
	aj = bm
	ak = bj
	R = bl
	S = bk
	goto Z
d:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ab
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Z
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	goto h
aa:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	x = bt
	goto ab
ac:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	y = al
	z = base.B2i32(al&1074288640 == 0)
	goto ad
ae:
	am = bv
	goto af
ag:
	m.StepsLeft = b - 1
	Fn7531(m, e)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		X = y
		Y = z
		Z = R
		aa = S
		ab = 0
		goto d
	}
	goto ah
ai:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i&8192 == 0 {
		j = i
		goto c
	}
	if e == 0 {
		j = i
		goto c
	}
	if e&3 != 0 {
		j = i
		goto c
	}
	if i&1073745920 == 0 {
		j = i
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e+12)))
	A = i
	T = 1
	B = base.B2i32(uint32(i&532676608) < 12582912)
	C = bz
	goto aj
ak:
	if B != 0 {
		V = A
		W = T
		goto as
	}
	ao = 127
	ap = int32(uint32(A)>>22) & ao
	D = ap
	E = base.B2i32(ap != ao)
	goto al
am:
	aq = bB
	goto an
ao:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(x == 1) != 0 {
		goto ay
	}
	as = D
az:
	U = as
	goto ap
ay:
	m.StepsLeft = b - 1
	bD = Fn3568(m, e)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bE = m.G1
	if bE == ar {
		X = D
		Y = E
		Z = B
		aa = C
		ab = ar
		goto d
	}
	as = bD
	goto az
aq:
	m.StepsLeft = b - 1
	bG = Fn3575(m, U)
	a = m.M
	b = m.StepsLeft
	at = bG + 12
	bH = *(*int32)(unsafe.Add(a, uint32(at)))
	au = at
	av = bH
	goto ar
at:
	m.StepsLeft = b - 1
	Fn7521(m, e, C, 0, W)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		X = V
		Y = W
		Z = B
		aa = C
		ab = 2
		goto d
	}
	goto au
av:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = bL
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(e))) = j & -3145729
	goto h
w:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	az = 127
	aA = int32(uint32(bY)>>22) & az
	F = base.B2i32(aA != az)
	G = aA
	goto x
y:
	aB = bZ
	goto z
A:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 2) != 0 {
		goto aA
	}
	aC = G
aB:
	H = aC
	goto B
aA:
	m.StepsLeft = b - 1
	b1 = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		k = F
		l = G
		n = d
		o = 2
		goto a
	}
	aC = b1
	goto aB
C:
	aD = 0
	if H < aD {
		I = aD
		goto i
	}
	aE = H & 16777215
	b4 = *(*int32)(unsafe.Add(a, _consts[60]))
	if b4 <= aE {
		I = 0
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aE<<4)+uint32(_consts[61])))
	I = b5
i:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(I+71))))
	ac = b6 & 1
	f = I
	goto D
E:
	if ac != 0 {
		cg = *(*int32)(unsafe.Add(a, uint32(f+4)))
		*(*int32)(unsafe.Add(a, uint32(g))) = cg
		ch = *(*int32)(unsafe.Add(a, _consts[71]))
		K = ch
		goto F
	}
	if 4194304 <= uint32(d) {
		goto aC
	}
aD:
	aF = d & 1048576
	if aF != 0 {
		ae = aF
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if ca&3145728 == 1048576 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, _consts[57]))
	cb = base.B2i32(f != aG)
	if f != aG {
		ae = cb
		goto f
	}
e:
	aH = c + 16
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cc&32 != 0 {
		goto aE
	}
	J = aH
aF:
	ce = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ad = J + ce
	if uint32(ad) <= uint32(J) {
		goto b
	}
	p = J
	aI = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 26 <= uint32((aJ-65)&255) {
		goto aG
	}
	cf = aJ | 32
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cf)
	aL = 1
	aM = p + aL
	if aM != ad {
		p = aM
		aI = aL
		goto j
	}
	goto g
aC:
	b8 = *(*int32)(unsafe.Add(a, _consts[68]))
	if f == b8 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if b9 == 1 {
		goto e
	}
	goto aD
aE:
	cd = *(*int32)(unsafe.Add(a, uint32(aH)))
	J = cd
	goto aF
aG:
	aK = p + 1
	if aK != ad {
		p = aK
		goto j
	}
	if aI == 0 {
		goto b
	}
	goto g
G:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16816346, g)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		k = K
		l = f
		n = d
		o = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	L = ae
	goto K
L:
	if L != 0 {
		aN = L
		goto P
	}
	N = g + 12
	goto M
N:
	m.StepsLeft = b - 1
	Fn7831(m, c, c, N, f)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		k = N
		l = f
		n = d
		o = 4
		goto a
	}
	goto O
Q:
	O = aN
	goto R
S:
	m.StepsLeft = b - 1
	cs = Fn7832(m, c, O, f)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		k = O
		l = f
		n = d
		o = 5
		goto a
	}
	af = cs
	goto T
U:
	m.StepsLeft = b - 1
	Fn7584(m, c, af)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		k = af
		l = f
		n = d
		o = 6
		goto a
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d | 262144
	goto b
X:
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.G0 = g + 16
	if cz&262144 != 0 {
		goto aH
	}
	aO = 2
aI:
	m.StepsLeft = b
	return aO
aH:
	aO = c
	goto aI
}
func Fn7918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, bv, bw, bx, by, bz, e, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, u, z, ac, at, au, av, aw, ax, ay, az, aA, aB, bM int32
	var bN, bO, bP, bQ, bR, bS, ad, bT, aC, aD, aE, bU, L, bV, aF, aG int32
	var aH, aI, aJ, ae, af, ag, aK, aL, aM, j, A, N, ah, bW, bX, bY int32
	var aN, aO, bZ, b0, aP, aQ, c, O, b, b1, b2, P, b3, q, b4, b5 int32
	var b6, aR, aS, b7, ai, v, g, b8, b9, aT, aU, ca, aV, Q, aW, aX int32
	var aj, k, cb, aY, cc, cd, R, ce, cf, aZ, cg, ch, w, a0, ci, cj int32
	var B, ak, al, am, a1, ck, cl, a2, an, a3, S, T, a4, cm, a5, U int32
	var a6, a7, a8, a9, r, s, t, cn, V, co, cp, cq, cr, cs, C, ct int32
	var cu, cv, cw, cx, y, W, ba, bb, bc, cy, cz, cA, cB, cC, cD, cE int32
	var ao, cF, cG, x, bd, D, X, Y, cH, be, cI, cJ, E, cK, ap, cL int32
	var aq, Z, cM, cN, bf, aa, bg, cO, ar, cP, cQ, as, cR, bh, bi, bj int32
	var cS, bk, bl, bm, cT, cU, cV, cW, cX, cY, F, cZ, c0, c1, bn, bo int32
	var c2, ab, c3, bp, l, n, o, p, i, c4, G, H, I, J, K, c5 int32
	var bq, c6, br, bs, bt, bu, c7, c8, c9, da, db, dc, f, dd, de, df int32
	h = 0
	bv = m.G1
	if bv == 2 {
		goto i
	}
	u = l0
	z = l1
	ac = l2
	at = h
	au = h
	av = h
	aw = h
	ax = h
	ay = h
	az = h
	aA = h
	aB = h
j:
	bM = m.G1
	if bM == 2 {
		goto k
	}
	ad = h
l:
	bT = m.G1
	if bT == 0 {
		goto m
	}
	aG = ac
	aH = au
	aI = aw
	aJ = ay
	ae = az
	af = aA
	ag = aB
n:
	aK = aG
	aL = at
	aM = aH
	j = av
	A = aI
	N = ax
	ah = aJ
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bW = m.G1
	if bW == 0 {
		goto p
	}
	c = aK
	O = aL
	b = aM
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	P = O
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	ai = P
	v = j
	g = N
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
	aj = ai
	k = v
w:
	cb = m.G1
	aY = 0
	if base.B2i32(cb == aY)|base.B2i32(ad == aY) != 0 {
		goto x
	}
	R = aj
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	T = R
	a4 = k
A:
	cm = m.G1
	if cm == 0 {
		goto B
	}
	a7 = T
	a8 = a4
	a9 = g
C:
	r = a7
	s = a8
	t = a9
b:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(ad == 1) != 0 {
		goto D
	}
	ab = c
E:
	c3 = m.G1
	if c3 == 0 {
		goto F
	}
	bp = t
G:
	l = ab
	n = r
	o = b
	p = s
	i = bp
a:
	c4 = m.G1
	if c4 == 0 {
		goto H
	}
	G = l
	H = n
	I = o
	J = p
	K = i
c:
	c5 = m.G1
	if c5 == 0 {
		goto I
	}
e:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 48
	bz = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = bA
	z = bL
	ac = bB
	at = bC
	au = bD
	av = bE
	aw = bF
	ax = bG
	ay = bH
	az = bJ
	aA = bI
	aB = bK
	goto j
f:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bu
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ag
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 48
	m.StepsLeft = d
	return 0
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ad = bS
	goto l
m:
	if ac != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = 0
	aE = base.B2i32(aC&1040384 == aD)
	if aE == aD {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(u+16)))
	L = bU
L:
	bV = base.B2i32(L <= 0)
	if L <= 0 {
		goto e
	}
	aF = 16
	aG = bV
	aH = aE
	aI = 0
	aJ = L
	ae = u + aF
	af = z + aF
	ag = u + 20
	goto n
K:
	L = int32(uint32(aC)>>13) & 127
	goto L
p:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(u)+1)))
	if bX&4064 != 0 {
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ag)))
	aN = bY
N:
	aO = *(*int32)(unsafe.Add(a, uint32(aN+A)))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(z)+1)))
	if bZ&4064 != 0 {
		goto O
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z+20)))
	aP = b0
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+A)))
	c = aO
	O = base.B2i32(aO == aQ)
	b = aQ
	goto q
M:
	aN = ae
	goto N
O:
	aP = af
	goto P
r:
	if O != 0 {
		G = c
		H = O
		I = b
		J = j
		K = N
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	P = b2 & 32
	goto s
t:
	if P != 0 {
		r = P
		s = j
		t = N
		goto b
	}
	q = 0
	b4 = base.B2i32(c == q)
	if c == q {
		l = c
		n = b4
		o = b
		p = j
		i = q
		goto a
	}
	if c&3 == 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(c+4)))
		b7 = *(*int32)(unsafe.Add(a, _consts[8]))
		ai = aS
		v = base.B2i32(aS != b7)
		g = q
		goto u
	}
	b5 = base.B2i32(c&1 == 0)
	if c&1 == 0 {
		l = c
		n = b5
		o = b
		p = j
		i = q
		goto a
	}
	b6 = base.B2i32(b == 0)
	if b == 0 {
		l = c
		n = b6
		o = b
		p = j
		i = q
		goto a
	}
	aR = base.B2i32(b&3 == 0)
	if b&3 == 0 {
		r = aR
		s = j
		t = q
		goto b
	}
	l = c
	n = aR
	o = b
	p = j
	i = q
	goto a
v:
	if v != 0 {
		T = ai
		a4 = v
		goto A
	}
	b9 = base.B2i32(b == 0)
	if b == 0 {
		r = b9
		s = v
		t = g
		goto b
	}
	aT = b & 3
	if aT != 0 {
		r = aT
		s = v
		t = g
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	ca = base.B2i32(aU&31 != 5)
	if aU&31 != 5 {
		r = ca
		s = v
		t = g
		goto b
	}
	aV = 12
	Q = *(*int32)(unsafe.Add(a, uint32(c+aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+aV)))
	aX = base.B2i32(Q != aW)
	if Q != aW {
		l = c
		n = aX
		o = b
		p = Q
		i = g
		goto a
	}
	aj = aX
	k = Q
	goto w
x:
	m.StepsLeft = d - 1
	cc = Fn7639(m, c, b)
	a = m.M
	d = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		br = aj
		bs = k
		bt = g
		bu = 0
		goto f
	}
	R = cc
	goto y
z:
	cf = base.B2i32(R == 0)
	if R == 0 {
		l = c
		n = cf
		o = b
		p = k
		i = g
		goto a
	}
	aZ = c + 16
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cg&32 != 0 {
		goto Q
	}
	w = aZ
R:
	a0 = b + 16
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ci&32 != 0 {
		goto S
	}
	B = a0
T:
	ak = base.B2i32(B == w)
	if B == w {
		G = B
		H = w
		I = ak
		J = k
		K = g
		goto c
	}
	if k != 0 {
		goto U
	}
V:
	S = 0
W:
	if S != 0 {
		l = S
		n = w
		o = ak
		p = k
		i = g
		goto a
	}
	G = S
	H = w
	I = ak
	J = k
	K = g
	goto c
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)))
	w = ch
	goto R
S:
	cj = *(*int32)(unsafe.Add(a, uint32(a0)))
	B = cj
	goto T
U:
	al = w
	am = B
	a1 = k
X:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	a2 = ck - cl
	if a2 != 0 {
		S = a2
		goto W
	}
	an = 1
	a3 = a1 - an
	if a3 != 0 {
		al = al + an
		am = am + an
		a1 = a3
		goto X
	}
	goto V
B:
	a5 = 0
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	a6 = base.B2i32(U == T)
	if U == T {
		l = c
		n = a6
		o = b
		p = U
		i = a5
		goto a
	}
	a7 = a6
	a8 = U
	a9 = a5
	goto C
D:
	V = 0
	co = m.G1
	if co == 2 {
		goto Y
	}
	y = c
	W = b
	ba = V
	bb = V
	bc = V
Z:
	cy = m.G1
	if cy == 2 {
		goto aa
	}
	ao = V
ab:
	cF = m.G1
	if cF == 0 {
		goto ac
	}
	D = ba
	X = bb
	Y = bc
ad:
	cH = m.G1
	be = 0
	if base.B2i32(cH == be)|base.B2i32(ao == be) != 0 {
		goto ae
	}
	E = X
af:
	cK = m.G1
	if cK != 0 {
		goto ag
	}
	ap = base.B2i32(E == 0)
ah:
	cL = m.G1
	if cL == 0 {
		goto ai
	}
	bg = E
aj:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(ao == 1) != 0 {
		goto ak
	}
	as = y
al:
	cR = m.G1
	if cR != 0 {
		goto am
	}
	if as&-3 != 0 {
		goto an
	}
	bh = 0
ao:
	bi = bh
ap:
	bj = bi
aq:
	cS = m.G1
	if cS == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bo = 1
	c2 = m.G1
	if c2 == bo {
		br = r
		bs = s
		bt = t
		bu = bo
		goto f
	}
	ab = bn
	goto E
Y:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	cu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	y = ct
	W = cx
	ba = cu
	bb = cv
	bc = cw
	goto Z
h:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = bm
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(F))) = y
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bl
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
	bn = 0
	goto g
aa:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	ao = cE
	goto ab
ac:
	cG = m.G0
	x = cG - 32
	m.G0 = x
	bd = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = bd
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 303130
	D = x
	X = bd
	Y = x + 8
	goto ad
ae:
	m.StepsLeft = d - 1
	cI = Fn8624(m, X, y, 140, Y)
	a = m.M
	d = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		bk = X
		bl = Y
		bm = 0
		goto h
	}
	E = cI
	goto af
ag:
	ap = Y
	goto ah
ai:
	if ap != 0 {
		aa = E
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if aq == 0 {
		aa = aq
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cM&15 != 1 {
		aa = Z
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if cN != 3406 {
		aa = Z
		goto d
	}
	if y == W {
		goto as
	}
	bf = 0
at:
	bj = bf
	goto aq
d:
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	bg = aa
	goto aj
as:
	bf = 6
	goto at
ak:
	ar = 1
	m.StepsLeft = d - 1
	cP = Fn8625(m, y, 140, ar, D)
	a = m.M
	d = m.StepsLeft
	cQ = m.G1
	if cQ == ar {
		bk = bg
		bl = ap
		bm = ar
		goto h
	}
	as = cP
	goto al
am:
	bi = as
	goto ap
an:
	bh = 6
	goto ao
ar:
	m.G0 = D + 32
	bn = bj
	goto g
F:
	if ab != 0 {
		G = ab
		H = r
		I = b
		J = s
		K = t
		goto c
	}
	bp = 0
	goto G
H:
	m.StepsLeft = d
	return i
I:
	bq = ah - 1
	if bq != 0 {
		aK = G
		aL = H
		aM = I
		j = J
		A = A + 4
		N = K
		ah = bq
		goto o
	}
	goto e
J:
	m.StepsLeft = d
	return 6
}
func Fn7919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bx, by, bz, bA, bB, e, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, j, u, V, as, at, au, av, aw, ax, ay, az, aA, bO int32
	var bP, bQ, bR, bS, bT, bU, W, bV, D, bW, aB, aC, aD, bX, E, bY int32
	var aE, aF, aG, aH, aI, X, Y, Z, aJ, aK, aL, F, v, w, aa, bZ int32
	var b0, b1, aM, aN, b2, b3, aO, aP, d, G, c, b4, b5, H, b6, k int32
	var b7, aQ, b8, i, ab, l, b9, ca, aR, aS, cb, aT, ac, aU, cc, n int32
	var ad, cd, aV, ce, cf, I, cg, aW, aX, ch, ci, s, aY, cj, ck, x int32
	var aZ, ae, af, a0, cl, cm, a1, ag, a2, a3, a4, J, a5, cn, a6, ah int32
	var co, a7, a8, a9, o, p, q, cp, K, cq, cr, cs, ct, cu, y, cv int32
	var cw, cx, cy, cz, t, L, ba, bb, bc, cA, cB, cC, cD, cE, cF, cG int32
	var ai, cH, cI, r, bd, z, N, O, cJ, be, cK, cL, A, cM, aj, cN int32
	var ak, P, cO, cP, bf, Q, bg, cQ, al, cR, cS, am, cT, bh, bi, bj int32
	var cU, bk, bl, bm, cV, cW, cX, cY, cZ, c0, B, c1, c2, c3, bn, bo int32
	var c4, bp, an, ao, ap, aq, ar, c5, bq, R, C, S, T, U, c6, br int32
	var c7, bs, h, c8, bt, bu, bv, bw, c9, da, db, dc, dd, de, f, df int32
	var dg, dh int32
	g = 0
	bx = m.G1
	if bx == 2 {
		goto h
	}
	j = l0
	u = l1
	V = l2
	as = g
	at = g
	au = g
	av = g
	aw = g
	ax = g
	ay = g
	az = g
	aA = g
i:
	bO = m.G1
	if bO == 2 {
		goto j
	}
	W = g
k:
	bV = m.G1
	if bV != 0 {
		goto l
	}
	D = 6
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	aF = V
	aG = at
	aH = aw
	aI = ax
	X = ay
	Y = az
	Z = aA
o:
	aJ = aF
	aK = D
	aL = aG
	F = au
	v = av
	w = aH
	aa = aI
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	d = aJ
	G = aK
	c = aL
r:
	b4 = m.G1
	if b4 == 0 {
		goto s
	}
	H = G
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	i = H
	ab = F
	l = v
v:
	b9 = m.G1
	if b9 == 0 {
		goto w
	}
	n = ab
	ad = l
x:
	cd = m.G1
	aV = 0
	if base.B2i32(cd == aV)|base.B2i32(W == aV) != 0 {
		goto y
	}
	I = ad
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	J = n
	a5 = I
B:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	a7 = i
	a8 = J
	a9 = a5
D:
	o = a7
	p = a8
	q = a9
b:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(W == 1) != 0 {
		goto E
	}
	bp = d
F:
	an = o
	ao = c
	ap = p
	aq = q
	ar = bp
G:
	c5 = m.G1
	if c5 == 0 {
		goto H
	}
	R = ar
	C = an
	S = ao
	T = ap
	U = aq
d:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
J:
	c7 = m.G1
	if c7 != 0 {
		goto K
	}
	bs = 6
L:
	h = bs
a:
	c8 = m.G1
	if c8 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 48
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
	bM = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = bC
	u = bN
	V = bD
	as = bE
	at = bF
	au = bG
	av = bH
	aw = bI
	ax = bJ
	ay = bL
	az = bK
	aA = bM
	goto i
e:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bw
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Z
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 48
	m.StepsLeft = b
	return 0
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	W = bU
	goto k
l:
	D = as
	goto m
n:
	if V != 0 {
		h = D
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = 0
	aD = base.B2i32(aB&1040384 == aC)
	if aD == aC {
		goto N
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j+16)))
	E = bX
O:
	bY = base.B2i32(E <= 0)
	if E <= 0 {
		h = D
		goto a
	}
	aE = 16
	aF = bY
	aG = aD
	aH = 0
	aI = E
	X = j + aE
	Y = u + aE
	Z = j + 20
	goto o
N:
	E = int32(uint32(aB)>>13) & 127
	goto O
q:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if b0&4064 != 0 {
		goto P
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aM = b1
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(aM+w)))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+1)))
	if b2&4064 != 0 {
		goto R
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u+20)))
	aO = b3
S:
	aP = *(*int32)(unsafe.Add(a, uint32(aO+w)))
	d = aN
	G = base.B2i32(aN == aP)
	c = aP
	goto r
P:
	aM = X
	goto Q
R:
	aO = Y
	goto S
s:
	if G != 0 {
		R = d
		C = G
		S = c
		T = F
		U = v
		goto d
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	H = b5 & 32
	goto t
u:
	if H != 0 {
		o = H
		p = F
		q = v
		goto b
	}
	k = 0
	if d == k {
		h = k
		goto a
	}
	if d&3 == 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
		b8 = *(*int32)(unsafe.Add(a, _consts[8]))
		i = k
		ab = aQ
		l = base.B2i32(aQ != b8)
		goto v
	}
	if d&1 == 0 {
		h = k
		goto a
	}
	if c == 0 {
		h = k
		goto a
	}
	b7 = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		o = k
		p = b7
		q = v
		goto b
	}
	h = k
	goto a
w:
	if l != 0 {
		J = ab
		a5 = l
		goto B
	}
	ca = base.B2i32(c == 0)
	if c == 0 {
		o = i
		p = ca
		q = l
		goto b
	}
	aR = c & 3
	if aR != 0 {
		o = i
		p = aR
		q = l
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = base.B2i32(aS&31 != 5)
	if aS&31 != 5 {
		o = i
		p = cb
		q = l
		goto b
	}
	aT = 12
	ac = *(*int32)(unsafe.Add(a, uint32(d+aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(c+aT)))
	cc = base.B2i32(ac != aU)
	if ac != aU {
		h = i
		goto a
	}
	n = ac
	ad = cc
	goto x
y:
	m.StepsLeft = b - 1
	ce = Fn7639(m, d, c)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		bt = i
		bu = n
		bv = ad
		bw = 0
		goto e
	}
	I = ce
	goto z
A:
	aW = base.B2i32(I == 0)
	if I == 0 {
		h = i
		goto a
	}
	aX = d + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ch&32 != 0 {
		goto T
	}
	s = aX
U:
	aY = c + 16
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cj&32 != 0 {
		goto V
	}
	x = aY
W:
	aZ = base.B2i32(x == s)
	if x == s {
		R = x
		C = s
		S = aZ
		T = n
		U = aW
		goto d
	}
	if n != 0 {
		goto X
	}
Y:
	a3 = 0
Z:
	if a3 != 0 {
		goto aa
	}
	a4 = 6
ab:
	an = s
	ao = aZ
	ap = n
	aq = aW
	ar = a4
	goto G
T:
	ci = *(*int32)(unsafe.Add(a, uint32(aX)))
	s = ci
	goto U
V:
	ck = *(*int32)(unsafe.Add(a, uint32(aY)))
	x = ck
	goto W
X:
	ae = s
	af = x
	a0 = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a1 = cl - cm
	if a1 != 0 {
		a3 = a1
		goto Z
	}
	ag = 1
	a2 = a0 - ag
	if a2 != 0 {
		ae = ae + ag
		af = af + ag
		a0 = a2
		goto ac
	}
	goto Y
aa:
	a4 = 0
	goto ab
C:
	a6 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	co = base.B2i32(ah == J)
	if ah == J {
		h = a6
		goto a
	}
	a7 = a6
	a8 = co
	a9 = ah
	goto D
E:
	K = 0
	cq = m.G1
	if cq == 2 {
		goto ad
	}
	t = d
	L = c
	ba = K
	bb = K
	bc = K
ae:
	cA = m.G1
	if cA == 2 {
		goto af
	}
	ai = K
ag:
	cH = m.G1
	if cH == 0 {
		goto ah
	}
	z = ba
	N = bb
	O = bc
ai:
	cJ = m.G1
	be = 0
	if base.B2i32(cJ == be)|base.B2i32(ai == be) != 0 {
		goto aj
	}
	A = N
ak:
	cM = m.G1
	if cM != 0 {
		goto al
	}
	aj = base.B2i32(A == 0)
am:
	cN = m.G1
	if cN == 0 {
		goto an
	}
	bg = A
ao:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(ai == 1) != 0 {
		goto ap
	}
	am = t
aq:
	cT = m.G1
	if cT != 0 {
		goto ar
	}
	if am&-3 != 0 {
		goto as
	}
	bh = 0
at:
	bi = bh
au:
	bj = bi
av:
	cU = m.G1
	if cU == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = 1
	c4 = m.G1
	if c4 == bo {
		bt = o
		bu = p
		bv = q
		bw = bo
		goto e
	}
	bp = bn
	goto F
ad:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(y)))
	cw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	t = cv
	L = cz
	ba = cw
	bb = cx
	bc = cy
	goto ae
g:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = bm
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(B))) = t
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bl
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 20
	bn = 0
	goto f
af:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	ai = cG
	goto ag
ah:
	cI = m.G0
	r = cI - 32
	m.G0 = r
	bd = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bd
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 156
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 303130
	z = r
	N = bd
	O = r + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	cK = Fn8624(m, N, t, 156, O)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		bk = N
		bl = O
		bm = 0
		goto g
	}
	A = cK
	goto ak
al:
	aj = O
	goto am
an:
	if aj != 0 {
		Q = A
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if ak == 0 {
		Q = ak
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cO&15 != 1 {
		Q = P
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if cP != 3406 {
		Q = P
		goto c
	}
	if t == L {
		goto ax
	}
	bf = 0
ay:
	bj = bf
	goto av
c:
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	bg = Q
	goto ao
ax:
	bf = 6
	goto ay
ap:
	al = 1
	m.StepsLeft = b - 1
	cR = Fn8625(m, t, 156, al, z)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == al {
		bk = bg
		bl = aj
		bm = al
		goto g
	}
	am = cR
	goto aq
ar:
	bi = am
	goto au
as:
	bh = 6
	goto at
aw:
	m.G0 = z + 32
	bn = bj
	goto f
H:
	bq = ar & -3
	if bq != 0 {
		R = bq
		C = an
		S = ao
		T = ap
		U = aq
		goto d
	}
	m.StepsLeft = b
	return 0
I:
	br = aa - 1
	if br != 0 {
		aJ = R
		aK = C
		aL = S
		F = T
		v = U
		w = w + 4
		aa = br
		goto p
	}
	goto J
K:
	bs = C
	goto L
M:
	m.StepsLeft = b
	return h
}
func Fn8186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aP, aQ, aR, aS, aT, v, aU, aV, aW, aX, aY, d, i, j, af int32
	var ag, aZ, a0, a1, a2, a3, a4, a5, f, a6, a7, F, G, ah, g, c int32
	var H, ai, a8, a9, ba, bb, aj, ak, bc, al, am, bd, be, I, an, z int32
	var k, w, bf, ao, J, bg, bh, bi, bj, bk, l, bl, bm, bn, bo, bp int32
	var bq, K, L, N, A, ap, aq, br, bs, bt, bu, bv, bw, bx, ar, by int32
	var bz, O, as, P, Q, bA, at, bB, bC, au, bD, bE, bF, bG, bH, bI int32
	var bJ, n, bK, bL, bM, av, bN, x, bO, R, o, S, bP, bQ, aw, B int32
	var e, bR, h, bS, ax, T, bT, ay, bU, bV, az, bW, bX, aA, aB, aC int32
	var U, V, bY, bZ, b0, b1, b2, b3, b4, b5, W, b6, b7, b8, b9, ca int32
	var cb, cc, cd, aD, ce, cf, cg, ch, ci, cj, ck, aE, cl, cm, cn, co int32
	var cp, cq, cr, C, X, cs, ct, aF, aG, aH, aI, Y, cu, aJ, Z, aa int32
	var ab, cv, cw, D, cx, cy, cz, aK, ac, ad, ae, cA, cB, E, cC, cD int32
	var cE, aL, aM, aN, aO, cF, cG, cH, p, q, r, s, t, cI, cJ, cK int32
	var cL, cM, cN, y, cO, cP, cQ int32
	u = 0
	aP = m.G1
	if aP == 2 {
		goto f
	}
	d = l0
	i = l1
	j = l2
	af = u
	ag = u
g:
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	f = u
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	g = af
	c = ag
	H = u
	ai = u
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	ak = H
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	z = i
	k = j
	w = g
o:
	bf = m.G1
	ao = 0
	if base.B2i32(bf == ao)|base.B2i32(f == ao) != 0 {
		goto p
	}
	x = z
q:
	bO = m.G1
	if bO == 0 {
		goto r
	}
	R = x
	o = k
	S = w
b:
	bP = m.G1
	if bP == 0 {
		goto s
	}
	B = R
	e = S
t:
	bR = m.G1
	if bR == 0 {
		goto u
	}
	h = B
v:
	bS = m.G1
	if bS == 0 {
		goto w
	}
	T = d
x:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	bV = m.G1
	if bV == 0 {
		goto A
	}
	az = T
B:
	bW = m.G1
	if bW == 0 {
		goto C
	}
	V = az
D:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	cr = m.G1
	if cr == 0 {
		goto G
	}
	C = V
	X = h
c:
	cs = m.G1
	if cs != 0 {
		goto H
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aF = ct
I:
	aG = X
	aH = o
	aI = e
	Y = aF
J:
	cu = m.G1
	if cu == 0 {
		goto K
	}
	aJ = Y
	Z = aG
	aa = aH
	ab = aI
L:
	cv = m.G1
	if cv == 0 {
		goto M
	}
	D = aJ
N:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
P:
	cz = m.G1
	if cz == 0 {
		goto Q
	}
	aK = D
	ac = Z
	ad = aa
	ae = ab
R:
	cA = m.G1
	if cA == 0 {
		goto S
	}
	E = aK
T:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
V:
	cE = m.G1
	if cE == 0 {
		goto W
	}
	aL = E
	aM = ac
	aN = ad
	aO = ae
X:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
Z:
	cH = m.G1
	if cH == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = aU
	i = aV
	j = aW
	af = aY
	ag = aX
	goto g
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = t
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	m.StepsLeft = b
	return 0
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	f = a5
	goto i
j:
	a7 = m.G0
	F = a7 - 32
	m.G0 = F
	G = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = G
	ah = *(*int32)(unsafe.Add(a, uint32(G+28)))
	g = ah
	c = F
	H = base.B2i32(ah == d)
	ai = G
	goto k
l:
	if H != 0 {
		aJ = d
		Z = i
		aa = j
		ab = g
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+232)))
	if ba == d {
		aK = d
		ac = i
		ad = j
		ae = g
		goto R
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	aj = 3
	ak = base.B2i32(bb&aj == aj)
	goto m
n:
	if ak != 0 {
		R = i
		o = j
		S = g
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(ai+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	am = d + 220
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[81]))))
	*(*int32)(unsafe.Add(a, uint32(am))) = c + 20
	if int32(uint32(be)>>3)&1 != 0 {
		goto ab
	}
	I = al
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	an = c + 4
	z = an
	k = an
	w = I
	goto o
ab:
	I = 0
	goto ac
p:
	J = 0
	bg = m.G1
	if bg == 2 {
		goto ad
	}
	K = 4488
	L = z
	N = 4489
	A = k
	ap = J
	aq = J
ae:
	br = m.G1
	if br == 2 {
		goto af
	}
	ar = J
ag:
	by = m.G1
	if by == 0 {
		goto ah
	}
	P = ap
	Q = aq
ai:
	bA = m.G1
	at = 0
	if base.B2i32(bA == at)|base.B2i32(ar == at) != 0 {
		goto aj
	}
	au = A
ak:
	bD = m.G1
	if bD == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bN = m.G1
	if bN == 1 {
		p = d
		q = z
		r = k
		s = w
		t = 0
		goto a
	}
	x = av
	goto q
ad:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	K = bl
	L = bm
	N = bn
	A = bo
	ap = bq
	aq = bp
	goto ae
am:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = P
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 24
	av = 0
	goto d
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
	O = bz - 16
	m.G0 = O
	as = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = as
	P = as
	Q = O
	goto ai
aj:
	m.StepsLeft = b - 1
	bB = Fn4149(m, P, K, L, N, A)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto am
	}
	au = bB
	goto ak
al:
	m.G0 = Q + 16
	av = au
	goto d
r:
	if x != 0 {
		R = x
		o = k
		S = w
		goto b
	}
	aG = x
	aH = k
	aI = w
	Y = 2
	goto J
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(bQ+76)))
	B = base.B2i32(aw == 2)
	e = aw
	goto t
u:
	if B != 0 {
		C = d
		X = B
		goto c
	}
	h = base.B2i32(e&1 == 0)
	goto v
w:
	if h != 0 {
		az = d
		goto B
	}
	switch e - 5 {
	case 0, 12:
		C = d
		X = h
		goto c
	default:
	}
	ax = e >> 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	T = ax
	goto x
y:
	m.StepsLeft = b - 1
	Fn4013(m, 16955637, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bU = m.G1
	if bU == ay {
		p = T
		q = h
		r = o
		s = e
		t = ay
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bX = base.B2i32(e == 0)
	if e == 0 {
		U = bX
		goto e
	}
	aA = e & 2
	if aA != 0 {
		U = aA
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = base.B2i32(aB&31 == 26)
	if aB&31 == 26 {
		aL = aC
		aM = h
		aN = o
		aO = e
		goto X
	}
	U = aC
e:
	V = U
	goto D
E:
	bZ = m.G1
	if bZ == 2 {
		goto an
	}
	W = e
ao:
	b6 = m.G1
	b7 = m.G1
	if b7 == 2 {
		goto ap
	}
	aD = 0
aq:
	if base.B2i32(b6 == 0)|base.B2i32(aD == 0) != 0 {
		goto ar
	}
as:
	cf = m.G1
	if cf == 0 {
		goto at
	}
au:
	cq = m.G1
	if cq == 1 {
		p = V
		q = h
		r = o
		s = e
		t = 2
		goto a
	}
	goto F
an:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	W = b5
	goto ao
av:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aE
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = W
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aE
	goto au
ap:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aD = cd
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4134(m, W, 6, 10)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto av
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aF = C
	goto I
K:
	m.G0 = c + 32
	m.StepsLeft = b
	return Y
M:
	cw = *(*int32)(unsafe.Add(a, _consts[80]))
	D = cw
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, D, 16903530, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		p = D
		q = Z
		r = aa
		s = ab
		t = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cB = *(*int32)(unsafe.Add(a, _consts[80]))
	E = cB
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16903603, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		p = E
		q = ac
		r = ad
		s = ae
		t = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn4013(m, 16955590, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = aL
		q = aM
		r = aN
		s = aO
		t = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8628(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a7, a8, a9, ba, bb, p, bc, bd, be, bf, bg, bh, e, ai, aj int32
	var R, S, ak, bi, bj, bk, bl, bm, bn, bo, f, bp, bq, al, am, br int32
	var an, bs, y, T, r, bt, bu, z, bv, A, bw, ao, s, bx, by, bz int32
	var bA, bB, B, bC, bD, bE, bF, C, ap, aq, ar, bG, bH, bI, bJ, bK int32
	var bL, bM, as, bN, bO, U, at, au, av, aw, ax, bP, D, bQ, ay, E int32
	var az, F, bR, aA, bS, aB, aC, aD, aE, aF, bT, V, W, bU, aG, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, G, b3, b4, b5, b6, aH, b7, aI, aJ int32
	var b8, aK, b9, t, l, X, ca, cb, cc, H, I, cd, ce, aL, cf, u int32
	var cg, ch, J, ci, cj, ck, c, cl, aM, cm, K, v, cn, aN, co, Y int32
	var L, cp, aO, cq, cr, d, cs, ct, Z, cu, aP, aa, ab, cv, ac, cw int32
	var cx, cy, cz, cA, aQ, cB, cC, aR, aS, cD, cE, cF, cG, cH, cI, cJ int32
	var aT, cK, cL, aU, cM, N, O, cN, cO, aV, P, cP, aW, cQ, cR, aX int32
	var ad, cS, cT, cU, cV, cW, cX, cY, aY, cZ, c0, c1, aZ, c2, w, c3 int32
	var c4, a0, x, c5, c6, c7, c8, a1, a2, c9, da, db, ae, a3, af, a4 int32
	var a5, dc, dd, n, de, df, Q, dg, dh, ag, di, a6, dj, ah, dk, g int32
	var h, i, j, k, dl, dm, dn, do, dp, dq, q, dr, ds, dt int32
	_ = ct
	o = 0
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	e = l0
	ai = o
	aj = o
	R = o
	S = o
	ak = o
k:
	bi = m.G1
	if bi == 2 {
		goto l
	}
	f = o
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	y = ai
	T = aj
	r = ak
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	z = T
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
	A = z
s:
	bw = m.G1
	ao = 0
	if base.B2i32(bw == ao)|base.B2i32(f == ao) != 0 {
		goto t
	}
u:
	aH = A
v:
	b7 = m.G1
	if b7 == 0 {
		goto w
	}
	t = y
	l = aH
	X = S
x:
	ca = m.G1
	if ca == 0 {
		goto y
	}
	H = R
	I = X
z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	u = H
B:
	cg = m.G1
	if cg == 0 {
		goto C
	}
	J = I
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	c = l
F:
	cl = m.G1
	if cl == 0 {
		goto G
	}
	K = t
	v = J
H:
	cn = m.G1
	if cn == 0 {
		goto I
	}
	Y = K
	L = u
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	d = Y
L:
	cs = m.G1
	if cs == 0 {
		goto M
	}
	aa = L
	ab = v
N:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	w = aa
P:
	c3 = m.G1
	if c3 == 0 {
		goto Q
	}
	x = ab
R:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	c7 = m.G1
	c8 = m.G1
	if c8 != 0 {
		goto U
	}
	a1 = base.B2i32(c == 0)
V:
	if a1 != 0 {
		goto W
	}
	a2 = 1
X:
	if a2 != 0 {
		goto Y
	}
Z:
	db = m.G1
	if db == 0 {
		goto aa
	}
	a3 = d
ab:
	af = a3
	a4 = w
	a5 = x
ac:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
ae:
	n = c
b:
	de = m.G1
	if de == 0 {
		goto af
	}
ag:
	ah = n
c:
	dk = m.G1
	if dk == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 24
	bb = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	be = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e = bc
	ai = bg
	aj = bd
	R = bh
	S = be
	ak = bf
	goto k
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = k
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = r
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 24
	m.StepsLeft = b
	return 0
l:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	f = bo
	goto m
n:
	bq = m.G0
	al = bq - 16
	m.G0 = al
	am = 8
	br = *(*int32)(unsafe.Add(a, uint32(e+am)))
	an = *(*int32)(unsafe.Add(a, uint32(br+am)))
	bs = *(*int32)(unsafe.Add(a, uint32(an+4)))
	y = bs
	T = an
	r = al
	goto o
p:
	if y != 0 {
		ah = T
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, _consts[54]))
	z = bu
	goto q
r:
	if z != 0 {
		aH = z
		goto v
	}
	A = r + 12
	goto s
t:
	s = 0
	bx = m.G1
	if bx == 2 {
		goto ai
	}
	C = A
	ap = s
	aq = s
	ar = s
aj:
	bG = m.G1
	if bG == 2 {
		goto ak
	}
	as = s
al:
	bN = m.G1
	if bN == 0 {
		goto am
	}
	ay = s
	E = ap
	az = aq
	F = ar
an:
	bR = m.G1
	if bR == 0 {
		goto ao
	}
	W = az
ap:
	bU = m.G1
	aG = 0
	if base.B2i32(bU == aG)|base.B2i32(as == aG) != 0 {
		goto aq
	}
d:
	bW = m.G1
	if bW == 0 {
		goto ar
	}
e:
	b6 = m.G1
	if b6 == 1 {
		g = y
		h = A
		i = R
		j = S
		k = 0
		goto a
	}
	goto u
ai:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 16
	bB = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	bD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bC
	ap = bF
	aq = bD
	ar = bE
	goto aj
as:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	goto e
ak:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	as = bM
	goto al
am:
	bO = m.G0
	U = bO - 16
	m.G0 = U
	at = *(*int32)(unsafe.Add(a, _consts[53]))
	au = *(*int32)(unsafe.Add(a, _consts[54]))
	if au != 0 {
		D = au
		goto f
	}
	av = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if ax == aw {
		D = aw
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	D = bP
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(at+44)))
	ay = base.B2i32(D != bQ)
	E = U
	az = D
	F = at
	goto an
ao:
	if ay == 0 {
		goto at
	}
	aC = *(*int32)(unsafe.Add(a, _consts[54]))
	if aC != 0 {
		V = aC
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		V = aE
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	V = bT
g:
	W = V
	goto ap
at:
	aA = F + 48
	bS = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bS + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	goto d
aq:
	m.StepsLeft = b - 1
	Fn9086(m, W, F, C)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto as
	}
	goto d
ar:
	m.G0 = E + 16
	goto e
w:
	aI = 8
	aJ = e + aI
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(b8+aI)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	t = aJ
	l = aK
	X = b9
	goto x
y:
	if X != 0 {
		n = l
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l+16)))
	cc = *(*int32)(unsafe.Add(a, uint32(e+4)))
	H = cc
	I = cb
	goto z
A:
	m.StepsLeft = b - 1
	ce = Fn8627(m, H, I)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cf = m.G1
	if cf == aL {
		g = t
		h = l
		i = H
		j = I
		k = aL
		goto a
	}
	u = ce
	goto B
C:
	ch = *(*int32)(unsafe.Add(a, uint32(e+12)))
	J = ch
	goto D
E:
	m.StepsLeft = b - 1
	cj = Fn8629(m, l, J, u)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		g = t
		h = l
		i = u
		j = J
		k = 2
		goto a
	}
	c = cj
	goto F
G:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	cm = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	K = aM
	v = base.B2i32(cm != 1)
	goto H
I:
	if v != 0 {
		aN = K + 32
		co = *(*int32)(unsafe.Add(a, uint32(aN)))
		Y = aN
		L = co
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K+8))) = c
	if c == 0 {
		n = c
		goto b
	}
	if c&3 == 0 {
		af = c
		a4 = u
		a5 = v
		goto ac
	}
	n = c
	goto b
K:
	aO = 1
	m.StepsLeft = b - 1
	cq = Fn4475(m, aO, 48)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == aO {
		g = Y
		h = c
		i = L
		j = v
		k = 3
		goto a
	}
	d = cq
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	ct = 18691708
	Z = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Z
	*(*int32)(unsafe.Add(a, _consts[82])) = Z + 1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aP = cu&240 | 6
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aP)
	aa = Z
	ab = aP
	goto N
O:
	ac = 0
	cw = m.G1
	if cw == 2 {
		goto au
	}
	aR = ac
	aS = ac
av:
	cD = m.G1
	if cD == 2 {
		goto aw
	}
	aT = ac
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
	N = aR
	O = aS
az:
	cN = m.G1
	if cN == 0 {
		goto aA
	}
	P = N
aB:
	cP = m.G1
	aW = 0
	if base.B2i32(cP == aW)|base.B2i32(aT == aW) != 0 {
		goto aC
	}
	aX = P
aD:
	ad = aX
h:
	cS = m.G1
	if cS == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c2 = m.G1
	if c2 == 1 {
		g = d
		h = c
		i = aa
		j = ab
		k = 4
		goto a
	}
	w = aZ
	goto P
au:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cC = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aR = cB
	aS = cC
	goto av
aF:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = O
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 8
	aZ = 0
	goto i
aw:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aT = cJ
	goto ax
ay:
	cL = m.G0
	aU = cL - 16
	m.G0 = aU
	cM = *(*int32)(unsafe.Add(a, _consts[44]))
	N = cM
	O = aU
	goto az
aA:
	if N == 0 {
		goto aG
	}
	cO = *(*int32)(unsafe.Add(a, _consts[45]))
	if cO == 0 {
		ad = N
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aV
	P = aV
	goto aB
aG:
	ad = 18709248
	goto h
aC:
	m.StepsLeft = b - 1
	cQ = Fn8865(m, P)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aF
	}
	aX = cQ
	goto aD
aE:
	m.G0 = O + 16
	aZ = ad
	goto i
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = w
	c4 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c4+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a0
	x = a0
	goto R
S:
	m.StepsLeft = b - 1
	Fn8630(m, e, d, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = d
		h = c
		i = w
		j = x
		k = 5
		goto a
	}
	goto T
U:
	a1 = x
	goto V
W:
	a2 = c7
	goto X
Y:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 6) != 0 {
		goto aH
	}
aI:
	goto Z
aH:
	m.StepsLeft = b - 1
	Fn4467(m, e, c)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = d
		h = c
		i = w
		j = x
		k = 6
		goto a
	}
	goto aI
aa:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ae == 0 {
		n = c
		goto b
	}
	if ae&3 != 0 {
		n = c
		goto b
	}
	a3 = ae
	goto ab
ad:
	m.StepsLeft = b - 1
	Fn4467(m, e, af)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		g = af
		h = c
		i = a4
		j = a5
		k = 7
		goto a
	}
	goto ae
af:
	df = *(*int32)(unsafe.Add(a, _consts[54]))
	if df != 0 {
		ah = n
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[53]))
	dg = *(*int32)(unsafe.Add(a, uint32(Q+184)))
	dh = *(*int32)(unsafe.Add(a, uint32(Q+44)))
	if dg == dh {
	}
	ag = Q + 48
	di = *(*int32)(unsafe.Add(a, uint32(ag)))
	a6 = di - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6
	*(*int32)(unsafe.Add(a, uint32(r+12))) = a6
	dj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dj == 0 {
		goto aJ
	}
aK:
	goto ag
aJ:
	*(*int32)(unsafe.Add(a, uint32(Q+44))) = 0
	goto aK
ah:
	m.G0 = r + 16
	m.StepsLeft = b
	return ah
}
func Fn8755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bd = Fn7957(m, F)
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
	bA = *(*int32)(unsafe.Add(a, _consts[44]))
	G = bA
	H = as
	goto ai
aj:
	if G == 0 {
		goto ap
	}
	bC = *(*int32)(unsafe.Add(a, _consts[45]))
	if bC == 0 {
		Z = G
		goto e
	}
	at = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = at
	I = at
	goto ak
ap:
	Z = 18709248
	goto e
al:
	m.StepsLeft = b - 1
	bE = Fn8865(m, I)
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
	bY = Fn7464(m, u, K, v)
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
	b6 = Fn8669(m, R, j, aI, aI)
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
	cc = Fn8716(m, 2, k, 0)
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
func Fn9151(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, a0, a1, a2, a3, a4, d, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, h, av, aw, H, i, n, I, q, J, j, k, bg, bh, bi int32
	var bj, bk, bl, bm, o, bn, bo, ax, r, e, bp, bq, ay, az, P, ai int32
	var s, br, K, aA, aj, ak, al, bs, aB, bt, bu, Q, R, bv, aC, bw int32
	var am, bx, by, S, l, bz, bA, bB, bC, bD, bE, bF, bG, T, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, aD, aE, bP, bQ, aF, bR, bS, bT, bU, bV int32
	var bW, aG, bX, bY, bZ, b0, b1, aH, aI, b2, g, b3, b4, U, b5, aJ int32
	var b6, b7, b8, b9, ca, V, cb, cc, cd, ce, an, ao, W, aK, cf, cg int32
	var ch, ci, cj, ck, cl, aL, cm, cn, L, ap, aq, co, aM, ar, cp, cq int32
	var aN, cr, cs, ct, cu, cv, cw, cx, X, cy, cz, cA, aO, cB, aP, cC int32
	var aQ, aR, aS, t, N, aT, p, aU, u, aV, cD, aW, cE, cF, aX, cG int32
	var cH, v, Y, w, cI, cJ, cK, as, cL, O, cM, aY, at, cN, cO, cP int32
	var aZ, au, cQ, Z, aa, ab, ac, ad, ae, af, ag, ah, cR, cS, cT, x int32
	var y, z, A, B, C, D, E, F, G, cU, cV, cW, cX, cY, cZ, f int32
	var c0, c1, c2 int32
	c = 0
	a0 = m.G1
	if a0 == 2 {
		goto f
	}
	h = l0
	av = c
	aw = c
	H = c
	i = c
	n = c
	I = c
	q = c
	J = c
	j = c
	k = c
g:
	bg = m.G1
	if bg == 2 {
		goto h
	}
	o = c
i:
	bn = m.G1
	if bn == 0 {
		goto j
	}
	r = av
	e = aw
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	P = r
	ai = H
	s = I
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	ak = ai
	al = J
o:
	bs = m.G1
	aB = 0
	if base.B2i32(bs == aB)|base.B2i32(o == aB) != 0 {
		goto p
	}
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	Q = ak
	R = al
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	S = P
	l = q
u:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	g = n
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	U = S
y:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	aP = U
A:
	cC = m.G1
	if cC == 0 {
		goto B
	}
	aR = Q
	aS = s
	t = R
	N = j
C:
	aT = aP
	p = aR
	aU = i
	u = aS
	aV = k
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = m.G1
	if cD == 0 {
		goto E
	}
	v = aT
	Y = aU
	w = aV
F:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
	as = Y
H:
	cL = m.G1
	if cL != 0 {
		goto I
	}
	O = base.B2i32(as == 0)
J:
	cM = m.G1
	if cM == 0 {
		goto K
	}
	at = v
L:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
	aZ = at
N:
	au = aZ
O:
	cQ = m.G1
	if cQ == 0 {
		goto P
	}
	Z = au
	aa = p
	ab = O
	ac = g
	ad = u
	ae = l
	af = t
	ag = N
	ah = w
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
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 44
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
	be = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = a5
	av = bf
	aw = a6
	H = a7
	i = a8
	n = bb
	I = a9
	q = ba
	J = bc
	j = bd
	k = be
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
	f = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = F
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 44
	m.StepsLeft = b
	return 0
h:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	o = bm
	goto i
j:
	bo = m.G0
	ax = bo - 16
	m.G0 = ax
	r = base.B2i32(h == 0)
	e = ax
	goto k
l:
	if r != 0 {
		Z = r
		aa = H
		ab = i
		ac = n
		ad = I
		ae = q
		af = J
		ag = j
		ah = k
		goto b
	}
	if h&3 != 0 {
		Z = r
		aa = H
		ab = i
		ac = n
		ad = I
		ae = q
		af = J
		ag = j
		ah = k
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if bq&31 != 12 {
		Z = r
		aa = H
		ab = i
		ac = n
		ad = I
		ae = q
		af = J
		ag = j
		ah = k
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+16)))
	az = ay & -2
	P = az
	ai = az
	s = ay
	goto m
n:
	K = ai
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = base.B2i32(K == 18091604)
	if K == 18091604 {
		Q = K
		R = aA
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if aj != 0 {
		K = aj
		goto T
	}
	ak = aj
	al = aA
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, P, 18091604)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		x = P
		y = ak
		z = i
		A = n
		B = s
		C = q
		D = al
		E = j
		F = k
		G = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aC = h + 20
	if s&1 == 0 {
		goto U
	}
	am = aC
V:
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	by = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	S = by << 1
	l = am
	goto u
U:
	bw = *(*int32)(unsafe.Add(a, uint32(aC)))
	am = bw
	goto V
v:
	bA = m.G1
	if bA == 2 {
		goto W
	}
	T = S
X:
	bH = m.G1
	bI = m.G1
	if bI == 2 {
		goto Y
	}
	aD = 0
Z:
	if base.B2i32(bH == 0)|base.B2i32(aD == 0) != 0 {
		goto aa
	}
	aF = T
ab:
	bR = m.G1
	if bR == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = 1
	b2 = m.G1
	if b2 == aI {
		x = S
		y = Q
		z = i
		A = n
		B = s
		C = l
		D = R
		E = j
		F = k
		G = aI
		goto a
	}
	g = aH
	goto w
W:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	T = bG
	goto X
ad:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aE
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + aG
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = T
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + aG
	aH = 0
	goto c
Y:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aD = bO
	goto Z
aa:
	aE = 0
	m.StepsLeft = b - 1
	bP = Fn3063(m, aE, T)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto ad
	}
	aF = bP
	goto ab
ac:
	aH = aF
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	U = b4
	goto y
z:
	aJ = 0
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	an = U
	ao = 4983
	W = g
	aK = aJ
af:
	cf = m.G1
	if cf == 2 {
		goto ag
	}
	aL = aJ
ah:
	cm = m.G1
	if cm == 0 {
		goto ai
	}
	ap = ao
	aq = aK
aj:
	co = m.G1
	aM = 0
	if base.B2i32(co == aM)|base.B2i32(aL == aM) != 0 {
		goto ak
	}
	aN = W
al:
	cr = m.G1
	if cr == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cB = m.G1
	if cB == 1 {
		x = U
		y = Q
		z = i
		A = g
		B = s
		C = l
		D = R
		E = j
		F = k
		G = 2
		goto a
	}
	aP = aO
	goto A
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	cc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(V)+12))
	an = cb
	ao = cc
	W = cd
	aK = ce
	goto af
an:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = ar
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(X))) = an
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aq
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	aO = 0
	goto d
ag:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aL = cl
	goto ah
ai:
	cn = m.G0
	L = cn - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	ap = L + 8
	aq = L
	goto aj
ak:
	ar = 0
	m.StepsLeft = b - 1
	cp = Fn7479(m, an, 4158, ar, ap, ar)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto an
	}
	aN = cp
	goto al
am:
	m.G0 = aq + 16
	aO = aN
	goto d
B:
	aQ = 0
	aR = aQ
	aS = aQ
	t = g + 12
	N = g + 20
	goto C
E:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if aW&8192 == 0 {
		goto ao
	}
	if p < int32(uint32(aW)>>15)&127 {
		aX = t
		goto e
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.G0 = e + 16
	m.StepsLeft = b
	return h
e:
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	cH = *(*int32)(unsafe.Add(a, uint32(aX+u)))
	v = cH
	Y = cG
	w = e + 8
	goto F
ao:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if cE <= p {
		goto ap
	}
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	aX = cF
	goto e
G:
	m.StepsLeft = b - 1
	cJ = Fn7464(m, Y, v, w)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		x = v
		y = p
		z = Y
		A = g
		B = u
		C = l
		D = t
		E = N
		F = w
		G = 3
		goto a
	}
	as = cJ
	goto H
I:
	O = as
	goto J
K:
	if O != 0 {
		au = v
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aY
	at = aY
	goto L
M:
	m.StepsLeft = b - 1
	cO = Fn8779(m, 2, e)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		x = at
		y = p
		z = O
		A = g
		B = u
		C = l
		D = t
		E = N
		F = w
		G = 4
		goto a
	}
	aZ = cO
	goto N
P:
	aT = au
	p = p + 2
	aU = O
	u = u + 8
	aV = w
	goto D
Q:
	m.StepsLeft = b - 1
	Fn4020(m, h, 16834362)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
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
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9153(m *base.Module, l0 int32) int32 {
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
	aA = base.B2i32(K == 18091604)
	if K == 18091604 {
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
	Fn4019(m, O, 18091604)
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
	bO = Fn3063(m, aE, S)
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
	ap = 4983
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
	co = Fn7479(m, ao, 4158, as, aq, as)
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
	cI = Fn7464(m, v, X, w)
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
	cO = Fn8777(m, Z)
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
	Fn4020(m, g, 16834362)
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
func Fn9193(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac&aO)+uint32(_consts[83]))))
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
	bJ = Fn4610(m, Q, x, l)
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
	bU = Fn4610(m, X, B, p)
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
	cf = *(*int32)(unsafe.Add(a, _consts[84]))
	aA = cf
	goto ae
af:
	bd = 1
	m.StepsLeft = b - 1
	ch = Fn9814(m, 17003065, 33, bd, aA)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == bd {
		goto aj
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, av, aw, ax, ay, az, h, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var o, n, r, Q, R, S, T, U, V, aJ, aK, aL, aM, aN, aO, aP int32
	var W, aQ, aR, X, Y, s, B, e, C, aS, f, t, g, aT, aU, aV int32
	var Z, k, aa, aW, aX, aY, u, aZ, a0, a1, ab, p, D, ac, E, ad int32
	var a2, F, G, ae, af, ag, ah, ai, aj, ak, al, am, a3, an, v, ao int32
	var H, w, x, ap, q, y, I, l, J, a4, a5, aq, a6, a7, a8, a9 int32
	var ar, ba, K, L, N, z, O, bb, as, bc, bd, P, be, at, au, b int32
	var c, bf, A, bg, bh, bi, bj, bk, bl, bm, i, bn, bo, bp int32
	var bq, br int64
	j = 0
	av = m.G1
	if av == 2 {
		goto g
	}
	o = l0
	n = l1
	r = l2
	Q = j
	R = j
	S = j
	T = j
	U = j
	V = j
h:
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	W = j
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	s = Q
	B = T
	e = U
	C = V
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	q = s
	y = R
	I = S
	l = B
	J = C
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	K = o
	L = n
	N = q
	z = l
	O = J
p:
	bb = m.G1
	as = 0
	if base.B2i32(bb == as)|base.B2i32(W == as) != 0 {
		goto q
	}
r:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	P = z
d:
	be = m.G1
	if be == 0 {
		goto t
	}
	at = y
	au = I
u:
	b = at
	c = au
a:
	bf = m.G1
	if bf == 0 {
		goto v
	}
w:
	A = c
c:
	bg = m.G1
	if bg == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 36
	az = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+32))
	o = aA
	n = aB
	r = aC
	Q = aD
	R = aI
	S = aE
	T = aF
	U = aG
	V = aH
	goto h
y:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = y
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 36
	m.StepsLeft = d
	return 0
i:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	W = aP
	goto j
k:
	aR = m.G0
	X = aR - 32
	m.G0 = X
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	s = n
	B = Y
	e = X
	C = base.B2i32(Y != 48)
	goto l
m:
	if C != 0 {
		p = s
		D = B
		goto e
	}
	f = 0
	t = *(*int32)(unsafe.Add(a, uint32(s+24)))
	if t == f {
		goto z
	}
	g = 1
	aT = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if aT != g {
		b = f
		c = g
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	if aU&8 != 0 {
		b = f
		c = g
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t+20)))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)))
	if Z == 0 {
		b = f
		c = g
		goto a
	}
	k = Z
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aa != 11 {
		p = k
		D = aa
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if aW != 0 {
		b = f
		c = g
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if aX != 0 {
		b = f
		c = g
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k+36)))
	if aY != 0 {
		b = f
		c = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if u == 0 {
		b = f
		c = g
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if aZ != 1 {
		goto B
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	if a0&8 != 0 {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u+20)))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ab != 0 {
		k = ab
		goto A
	}
	b = f
	c = g
	goto a
e:
	ac = *(*int32)(unsafe.Add(a, uint32(o+336)))
	E = 0
	if D != 86 {
		goto D
	}
	am = 1
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	an = a3 & 1920
	if base.I32_popcnt(an) != am {
		b = E
		c = am
		goto a
	}
	v = 0
	switch base.I32_ctz(an) - 8 {
	case 0:
		ao = v
		H = ac
		goto f
	case 1:
		w = v
		x = 18098544
		goto b
	case 2:
		goto E
	default:
		A = v
		goto c
	}
z:
	b = f
	c = 1
	goto a
B:
	b = f
	c = g
	goto a
C:
	b = f
	c = g
	goto a
b:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	q = ap
	y = E
	I = w
	l = x
	J = base.B2i32(ap == 0)
	goto n
f:
	if H != 0 {
		w = ao
		x = H
		goto b
	}
	A = 0
	goto c
D:
	if D != 142 {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if ad == 0 {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p+40)))
	F = a2
	G = ad - 1
H:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	af = 0
	if ae < af {
		goto I
	}
	ag = 1
	if G != 0 {
		F = F + ag
		G = G - ag
		goto H
	}
I:
	ah = base.B2i32(af <= ae)
J:
	if ah != 0 {
		goto K
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	aj = ai & 4
	if aj != 0 {
		w = aj
		x = 18098544
		goto b
	}
	ak = 18098568
	if ai&8 != 0 {
		goto L
	}
	al = ac
M:
	ao = ak
	H = al
	goto f
F:
	b = E
	c = 1
	goto a
G:
	ah = 1
	goto J
K:
	A = 0
	goto c
L:
	al = ak
	goto M
E:
	w = v
	x = 18098568
	goto b
o:
	if J != 0 {
		P = l
		goto d
	}
	if q == l {
		P = l
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a5
	aq = 9
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(q+aq))))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l+aq))))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ar = 8
	ba = *(*int32)(unsafe.Add(a, uint32(n+ar)))
	bq = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = br
	K = e + ar
	L = ba
	N = a9
	z = o + 276
	O = o + 4
	goto p
q:
	m.StepsLeft = d - 1
	Fn9232(m, O, z, L, N, 271, K, e)
	a = m.M
	d = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto y
	}
	goto r
s:
	b = y
	c = 2
	goto a
t:
	at = P
	au = 1
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	goto w
x:
	m.G0 = e + 32
	m.StepsLeft = d
	return A
}
func Fn9620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b3, b4, b5, b6, b7, u, b8, b9, ca, cb, cc, cd, ce, s, t int32
	var c, f, aM, ag, aN, cf, cg, ch, ci, cj, ck, cl, h, cm, cn, aO int32
	var d, K, co, aP, cp, cq, aQ, ah, aR, cr, cs, aS, e, L, ct, cu int32
	var aT, ai, cv, cw, cx, cy, cz, aU, cA, cB, w, aV, cC, cD, cE, cF int32
	var cG, cH, cI, aj, cJ, aW, N, aX, cK, O, cL, aY, cM, cN, ak, cO int32
	var A, aZ, cP, cQ, al, cR, cS, a0, cT, a1, cU, a2, a3, a4, cV, cW int32
	var cX, cY, cZ, c0, a5, c1, c2, c3, am, c4, P, c5, a6, B, i, c6 int32
	var c7, Q, R, c8, c9, a7, da, C, db, dc, D, dd, a8, de, S, df int32
	var dg, dh, di, dj, T, dk, dl, dm, dn, k, E, a9, ba, do, dp, dq int32
	var dr, ds, dt, du, an, dv, dw, bb, dx, bc, dy, bd, U, g, be, dz int32
	var F, dA, bf, dB, dC, ao, dD, dE, bg, ap, dF, bh, bi, dG, dH, aq int32
	var dI, bj, dJ, dK, bk, bl, bm, bn, dL, dM, dN, dO, dP, dQ, V, dR int32
	var dS, dT, bo, dU, ar, dV, dW, W, j, dX, dY, dZ, as, d0, bp, x int32
	var y, d1, G, d2, bq, br, d3, at, bs, d4, d5, bt, d6, d7, d8, X int32
	var d9, ea, eb, ec, ed, ee, bu, ef, eg, Y, au, eh, ei, ej, ek, el int32
	var em, en, av, eo, bv, ep, eq, aw, er, bw, es, et, bx, by, eu, ev int32
	var ew, ex, ey, ez, bz, eA, eB, eC, eD, eE, ax, eF, bA, bB, eG, ay int32
	var bC, eH, eI, bD, eJ, eK, eL, eM, eN, eO, eP, eQ, bE, eR, eS, Z int32
	var az, eT, eU, eV, eW, eX, eY, eZ, aA, e0, bF, e1, e2, aB, e3, bG int32
	var e4, e5, bH, bI, e6, e7, e8, e9, fa, fb, bJ, fc, fd, fe, ff, fg int32
	var bK, fh, bL, bM, fi, aC, bN, fj, fk, bO, fl, fm, fn, fo, aa, fp int32
	var fq, fr, aD, fs, bP, aE, aF, aG, ft, bQ, bR, fu, aH, bS, fv, fw int32
	var bT, fx, fy, fz, ab, fA, aI, fB, fC, fD, fE, fF, bU, fG, fH, H int32
	var bV, fI, fJ, fK, fL, fM, fN, fO, aJ, fP, fQ, bW, I, bX, fR, fS int32
	var bY, fT, fU, fV, fW, aK, fX, bZ, fY, fZ, b0, b1, f0, f1, f2, f3 int32
	var f4, f5, b2, f6, f7, f8, f9, ga, J, ac, ad, ae, af, gb, aL, gc int32
	var gd, l, n, o, p, q, r, ge, gf, gg, gh, gi, gj, v, gk, gl int32
	var gm int32
	z = 0
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	s = l0
	t = l1
	c = l2
	f = l3
	aM = z
	ag = z
	aN = z
n:
	cf = m.G1
	if cf == 2 {
		goto o
	}
	h = z
p:
	cm = m.G1
	if cm == 0 {
		goto q
	}
	d = aM
	K = aN
r:
	co = m.G1
	if co == 0 {
		goto s
	}
	aS = z
	e = ag
	L = K
t:
	ct = m.G1
	if aS&base.B2i32(ct == 0) != 0 {
		B = s
		i = L
		goto d
	}
	cu = m.G1
	aT = 0
	if base.B2i32(cu == aT)|base.B2i32(h == aT) != 0 {
		goto u
	}
	P = L
v:
	c5 = m.G1
	if c5 == 0 {
		goto w
	}
	B = s
	i = P
d:
	c6 = m.G1
	if c6 == 0 {
		goto x
	}
	Q = B
	R = t
y:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	C = Q
A:
	db = m.G1
	if db == 0 {
		goto B
	}
	D = R
C:
	dd = m.G1
	if D != 0 {
		goto D
	}
	a8 = 1
E:
	if a8 != 0 {
		goto F
	}
	bP = C
	aE = D
	aF = f
	aG = i
G:
	ft = m.G1
	if ft == 0 {
		goto H
	}
	ab = bP
I:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(h == 7) != 0 {
		goto J
	}
K:
	ga = m.G1
	if ga == 0 {
		goto L
	}
	J = ab
	ac = aE
	ad = aF
	ae = e
	af = aG
b:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(h == 8) != 0 {
		goto M
	}
N:
	gd = m.G1
	if gd == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 28
	b7 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(u)+24))
	s = b8
	t = b9
	c = ca
	f = cb
	aM = cc
	ag = ce
	aN = cd
	goto n
a:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = r
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = p
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 28
	m.StepsLeft = b
	return 0
o:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	h = cl
	goto p
q:
	cn = m.G0
	aO = cn - 16
	m.G0 = aO
	d = aO
	K = base.B2i32(s <= 0)
	goto r
s:
	if K != 0 {
		J = s
		ac = t
		ad = f
		ae = ag
		af = K
		goto b
	}
	aP = 2
	cp = *(*int32)(unsafe.Add(a, uint32(s<<(uint(aP)%32)+t-4)))
	cq = m.G0
	aQ = 16
	ah = cq - aQ
	m.G0 = ah
	aR = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aR
	cr = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	m.StepsLeft = b - 1
	cs = Fn8587(m, cr)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + aQ
	aS = base.B2i32(cs == 0)
	e = cp
	L = aP
	goto t
u:
	ai = 0
	cv = m.G1
	if cv == 2 {
		goto P
	}
	w = e
	aV = ai
Q:
	cC = m.G1
	if cC == 2 {
		goto R
	}
	aj = ai
S:
	cJ = m.G1
	if cJ == 0 {
		goto T
	}
	N = aV
	aX = ai
U:
	cK = m.G1
	if cK == 0 {
		goto V
	}
	O = N
W:
	cL = m.G1
	aY = 0
	if base.B2i32(cL == aY)|base.B2i32(aj == aY) != 0 {
		goto X
	}
	ak = w
Y:
	cO = m.G1
	if cO == 0 {
		goto Z
	}
	A = ak
	aZ = O
aa:
	cP = m.G1
	if cP == 0 {
		goto ab
	}
	al = aZ
ac:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(aj == 1) != 0 {
		goto ad
	}
	a1 = A
ae:
	cU = m.G1
	if cU == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c4 = m.G1
	if c4 == 1 {
		l = s
		n = t
		o = f
		p = e
		q = L
		r = 0
		goto a
	}
	P = am
	goto v
P:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aU)))
	cB = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	w = cA
	aV = cB
	goto Q
e:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = a4
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a2
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a3
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	am = 0
	goto c
R:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aj = cI
	goto S
T:
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	N = aW
	aX = aW & 32768
	goto U
V:
	if aX != 0 {
		A = w
		aZ = N
		goto aa
	}
	O = int32(uint32(N)>>16) & 15
	goto W
X:
	m.StepsLeft = b - 1
	cM = Fn4745(m, w, O)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		a2 = w
		a3 = O
		a4 = 0
		goto e
	}
	ak = cM
	goto Y
Z:
	am = ak
	goto c
ab:
	cQ = *(*int32)(unsafe.Add(a, uint32(A+28)))
	al = cQ
	goto ac
ad:
	m.StepsLeft = b - 1
	cS = Fn4745(m, A, al)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cT = m.G1
	if cT == a0 {
		a2 = A
		a3 = al
		a4 = a0
		goto e
	}
	a1 = cS
	goto ae
af:
	am = a1
	goto c
w:
	a6 = s - 1
	if a6 != 0 {
		B = a6
		i = P
		goto d
	}
	J = 0
	ac = t
	ad = f
	ae = e
	af = P
	goto b
x:
	if B != 1 {
		J = B
		ac = t
		ad = f
		ae = e
		af = i
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Q = c7
	R = d + 12
	goto y
z:
	m.StepsLeft = b - 1
	c9 = Fn4148(m, 5034, Q, R)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	da = m.G1
	if da == a7 {
		l = Q
		n = R
		o = f
		p = e
		q = i
		r = a7
		goto a
	}
	C = c9
	goto A
B:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = dc
	goto C
D:
	a8 = dd
	goto E
F:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 2) != 0 {
		goto ag
	}
	ar = C
ah:
	dV = m.G1
	if dV == 0 {
		goto ai
	}
	W = ar
	j = D
aj:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(h == 3) != 0 {
		goto ak
	}
	as = W
al:
	d0 = m.G1
	if d0 == 0 {
		goto am
	}
	x = f
	y = i
an:
	d1 = m.G1
	if d1 == 0 {
		goto ao
	}
	G = as
ap:
	d2 = m.G1
	if d2 == 0 {
		goto aq
	}
	X = G
ar:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 4) != 0 {
		goto as
	}
at:
	eE = m.G1
	if eE == 0 {
		goto au
	}
	ax = X
av:
	eF = m.G1
	if eF == 0 {
		goto aw
	}
ax:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(h == 5) != 0 {
		goto ay
	}
az:
	fg = m.G1
	if fg == 0 {
		goto aA
	}
	bK = ax
aB:
	fh = m.G1
	if fh == 0 {
		goto aC
	}
	aa = bK
aD:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(h == 6) != 0 {
		goto aE
	}
aF:
	fr = m.G1
	if fr == 0 {
		goto aG
	}
	aD = aa
aH:
	fs = m.G1
	if fs == 0 {
		goto aI
	}
	bP = aD
	aE = j
	aF = x
	aG = y
	goto G
ag:
	S = 0
	df = m.G1
	if df == 2 {
		goto aJ
	}
	k = c
	E = C
	a9 = S
	ba = S
aK:
	do = m.G1
	if do == 2 {
		goto aL
	}
	an = S
aM:
	dv = m.G1
	if dv == 0 {
		goto aN
	}
	U = a9
	g = ba
	be = S
aO:
	dz = m.G1
	if dz == 0 {
		goto aP
	}
	F = E
aQ:
	dA = m.G1
	bf = 0
	if base.B2i32(dA == bf)|base.B2i32(an == bf) != 0 {
		goto aR
	}
	ao = U
aS:
	dD = m.G1
	if dD == 0 {
		goto aT
	}
aU:
	bg = F
	ap = ao
aV:
	dF = m.G1
	if dF == 0 {
		goto aW
	}
	bh = bg
	bi = ap
aX:
	dG = m.G1
	if dG == 0 {
		goto aY
	}
	aq = k
aZ:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(an == 1) != 0 {
		goto a0
	}
a1:
	dK = m.G1
	if dK == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dU = m.G1
	if dU == 1 {
		l = C
		n = D
		o = f
		p = e
		q = i
		r = 2
		goto a
	}
	ar = bo
	goto ah
aJ:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 16
	dj = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(T)))
	dl = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(T)+12))
	k = dk
	E = dl
	a9 = dn
	ba = dm
	goto aK
g:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bn
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bk
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bm
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bo = 0
	goto f
aL:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	an = du
	goto aM
aN:
	dw = m.G0
	bb = dw - 16
	m.G0 = bb
	m.StepsLeft = b - 1
	Fn9305(m, k, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dx = Fn9309(m, k, 18088788, 3)
	a = m.M
	b = m.StepsLeft
	if dx != 0 {
		goto h
	}
	bc = int32(*(*int8)(unsafe.Add(a, _consts[85])))
	if 51 <= bc {
		goto a3
	}
a4:
	m.StepsLeft = b - 1
	Fn9311(m, k)
	a = m.M
	b = m.StepsLeft
h:
	bd = 2
	U = bd
	g = bb
	be = base.B2i32(E != bd)
	goto aO
i:
	m.StepsLeft = b - 1
	Fn9312(m, k)
	a = m.M
	b = m.StepsLeft
	goto h
a3:
	if bc != 51 {
		goto i
	}
	dy = int32(*(*int8)(unsafe.Add(a, _consts[86])))
	if 50 < dy {
		goto i
	}
	goto a4
aP:
	if base.B2i32(be == 0)&base.B2i32(i == 2) != 0 {
		bg = E
		ap = U
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	F = g + 4
	goto aQ
aR:
	m.StepsLeft = b - 1
	dB = Fn4148(m, 5035, F, g)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bk = k
		bl = F
		bm = U
		bn = 0
		goto g
	}
	ao = dB
	goto aS
aT:
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if dE != 0 {
		bh = F
		bi = ao
		goto aX
	}
	goto aU
aW:
	m.G0 = g + 16
	bo = ap
	goto f
aY:
	m.StepsLeft = b - 1
	Fn9300(m, k)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = dH
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4141(m, aq)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dJ = m.G1
	if dJ == bj {
		bk = aq
		bl = bh
		bm = bi
		bn = bj
		goto g
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	dW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	W = d + 8
	j = dW
	goto aj
ak:
	m.StepsLeft = b - 1
	dY = Fn9575(m, j, W)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		l = W
		n = j
		o = f
		p = e
		q = i
		r = 3
		goto a
	}
	as = dY
	goto al
am:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = base.B2i32(bp == 0)
	y = bp
	goto an
ao:
	if x != 0 {
		aD = as
		goto aH
	}
	G = y - 1
	goto ap
aq:
	switch G {
	case 0:
	case 1:
		ax = G
		goto av
	default:
		bK = G
		goto aB
	}
	bq = 0
	br = c + 32
	d3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if d3 != 0 {
		goto a5
	}
a6:
	d7 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn4615(m, d7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, c)
	a = m.M
	b = m.StepsLeft
	d8 = *(*int32)(unsafe.Add(a, _consts[52]))
	X = d8
	goto ar
a5:
	at = bq
	bs = bq
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+at+4)))
	m.StepsLeft = b - 1
	Fn4615(m, d5)
	a = m.M
	b = m.StepsLeft
	bt = bs + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(bt) < uint32(d6) {
		at = at + 12
		bs = bt
		goto a7
	}
	goto a6
as:
	ea = m.G1
	if ea == 2 {
		goto a8
	}
	Y = X
	au = j
a9:
	eh = m.G1
	if eh == 2 {
		goto ba
	}
	av = 0
bb:
	eo = m.G1
	bv = 0
	if base.B2i32(eo == bv)|base.B2i32(av == bv) != 0 {
		goto bc
	}
	aw = Y
bd:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(av == 1) != 0 {
		goto be
	}
bf:
	et = m.G1
	if et == 0 {
		goto bg
	}
bh:
	eD = m.G1
	if eD == 1 {
		l = X
		n = j
		o = x
		p = e
		q = y
		r = 4
		goto a
	}
	goto at
a8:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 8
	ee = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(bu)))
	eg = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	Y = ef
	au = eg
	goto a9
j:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = by
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bx
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = au
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 8
	goto bh
ba:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	av = en
	goto bb
bc:
	m.StepsLeft = b - 1
	ep = Fn4092(m, Y, au)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		bx = Y
		by = 0
		goto j
	}
	aw = ep
	goto bd
be:
	m.StepsLeft = b - 1
	Fn4122(m, aw)
	a = m.M
	b = m.StepsLeft
	bw = 1
	es = m.G1
	if es == bw {
		bx = aw
		by = bw
		goto j
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	bA = 0
	bB = c + 32
	eG = *(*int32)(unsafe.Add(a, uint32(bB)))
	if eG != 0 {
		goto bi
	}
bj:
	eK = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn4615(m, eK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, c)
	a = m.M
	b = m.StepsLeft
	goto ax
bi:
	ay = bA
	bC = bA
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c+36)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH+ay+4)))
	m.StepsLeft = b - 1
	Fn4615(m, eI)
	a = m.M
	b = m.StepsLeft
	bD = bC + 1
	eJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(bD) < uint32(eJ) {
		ay = ay + 12
		bC = bD
		goto bk
	}
	goto bj
ay:
	eM = m.G1
	if eM == 2 {
		goto bl
	}
	Z = 31
	az = j
bm:
	eT = m.G1
	if eT == 2 {
		goto bn
	}
	aA = 0
bo:
	e0 = m.G1
	bF = 0
	if base.B2i32(e0 == bF)|base.B2i32(aA == bF) != 0 {
		goto bp
	}
	aB = Z
bq:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(aA == 1) != 0 {
		goto br
	}
bs:
	e5 = m.G1
	if e5 == 0 {
		goto bt
	}
bu:
	ff = m.G1
	if ff == 1 {
		l = ax
		n = j
		o = x
		p = e
		q = y
		r = 5
		goto a
	}
	goto az
bl:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 8
	eQ = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(bE)))
	eS = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	Z = eR
	az = eS
	goto bm
k:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = bI
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bH
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = az
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	goto bu
bn:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	aA = eZ
	goto bo
bp:
	m.StepsLeft = b - 1
	e1 = Fn4092(m, Z, az)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		bH = Z
		bI = 0
		goto k
	}
	aB = e1
	goto bq
br:
	m.StepsLeft = b - 1
	Fn4122(m, aB)
	a = m.M
	b = m.StepsLeft
	bG = 1
	e4 = m.G1
	if e4 == bG {
		bH = aB
		bI = bG
		goto k
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bL = 0
	bM = c + 32
	fi = *(*int32)(unsafe.Add(a, uint32(bM)))
	if fi != 0 {
		goto bv
	}
bw:
	fm = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn4615(m, fm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	fn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = fn
	fo = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = fo
	goto aD
bv:
	aC = bL
	bN = bL
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c+36)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+aC+4)))
	m.StepsLeft = b - 1
	Fn4615(m, fk)
	a = m.M
	b = m.StepsLeft
	bO = bN + 1
	fl = *(*int32)(unsafe.Add(a, uint32(bM)))
	if uint32(bO) < uint32(fl) {
		aC = aC + 12
		bN = bO
		goto bx
	}
	goto bw
aE:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 16817653, d)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		l = aa
		n = j
		o = x
		p = e
		q = y
		r = 6
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.G0 = d + 16
	m.StepsLeft = b
	return aD
H:
	bQ = 0
	bR = c + 32
	fu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if fu != 0 {
		goto by
	}
bz:
	fy = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn4615(m, fy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, c)
	a = m.M
	b = m.StepsLeft
	fz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = fz
	goto I
by:
	aH = bQ
	bS = bQ
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c+36)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+aH+4)))
	m.StepsLeft = b - 1
	Fn4615(m, fw)
	a = m.M
	b = m.StepsLeft
	bT = bS + 1
	fx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if uint32(bT) < uint32(fx) {
		aH = aH + 12
		bS = bT
		goto bA
	}
	goto bz
J:
	aI = 0
	fB = m.G1
	if fB == 2 {
		goto bB
	}
	H = ab
	bV = aI
bC:
	fI = m.G1
	if fI == 2 {
		goto bD
	}
	aJ = aI
bE:
	fP = m.G1
	if fP == 0 {
		goto bF
	}
	I = bV
	bX = aI
bG:
	fR = m.G1
	if fR == 0 {
		goto bH
	}
bI:
	fS = m.G1
	bY = 0
	if base.B2i32(fS == bY)|base.B2i32(aJ == bY) != 0 {
		goto bJ
	}
bK:
	fU = m.G1
	if fU == 0 {
		goto bL
	}
bM:
	fV = m.G1
	if fV == 0 {
		goto bN
	}
	aK = I
bO:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(aJ == 1) != 0 {
		goto bP
	}
bQ:
	fZ = m.G1
	if fZ == 0 {
		goto bR
	}
bS:
	f9 = m.G1
	if f9 == 1 {
		l = ab
		n = aE
		o = aF
		p = e
		q = aG
		r = 7
		goto a
	}
	goto K
bB:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 8
	fF = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(bU)))
	fH = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	H = fG
	bV = fH
	goto bC
l:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = b1
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = H
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	goto bS
bD:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	aJ = fO
	goto bE
bF:
	fQ = m.G0
	bW = fQ - 16
	m.G0 = bW
	I = bW
	bX = base.B2i32(4294967287 < uint32(H-9))
	goto bG
bH:
	if bX != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, I)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		b0 = I
		b1 = 0
		goto l
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.StepsLeft = b - 1
	fW = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	aK = fW
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn4142(m, aK, H)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	fY = m.G1
	if fY == bZ {
		b0 = aK
		b1 = bZ
		goto l
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aL = 1
	m.StepsLeft = b - 1
	Fn8601(m, J, aL, aL)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == aL {
		l = J
		n = ac
		o = ad
		p = ae
		q = af
		r = 8
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bl, bm, bn, bo, bp, u, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, G, E, H, v, y, z, A, B, X, I, bA, bB, bC, bD, bE int32
	var bF, bG, e, bH, ar, as, bI, bJ, bK, bL, bM, bN, bO, Y, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, at, au, bX, bY, av, bZ, b0, b1, b2, b3 int32
	var b4, aw, b5, b6, b7, b8, b9, ax, ca, d, cb, ay, cc, cd, ce, cf int32
	var cg, J, ch, ci, cj, ck, cl, Z, aa, ab, ac, ad, cm, cn, co, cp int32
	var cq, cr, cs, ae, ct, az, cu, cv, O, cw, aA, cx, cy, aB, aC, cz int32
	var cA, cB, cC, cD, cE, K, cF, cG, cH, aD, aE, cI, c, cJ, cK, cL int32
	var r, cM, cN, cO, cP, af, cQ, cR, cS, P, cT, aF, cU, cV, cW, cX int32
	var cY, aG, cZ, c0, Q, aH, c1, ag, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var aI, da, db, ah, dc, aJ, aK, aL, dd, de, aM, df, dg, dh, di, dj int32
	var dk, aN, dl, dm, dn, aO, do, s, dp, dq, dr, R, f, ds, aP, dt int32
	var du, dv, dw, dx, aQ, dy, dz, S, aR, dA, dB, dC, dD, dE, dF, dG int32
	var aS, dH, dI, ai, dJ, aT, dK, dL, aU, dM, dN, dO, dP, dQ, dR, dS int32
	var aV, dT, dU, dV, aW, dW, t, dX, aj, dY, dZ, aX, T, L, ak, d0 int32
	var aY, d1, d2, d3, d4, d5, aZ, d6, d7, U, a0, d8, d9, ea, eb, ec int32
	var ed, ee, a1, ef, eg, al, eh, a2, ei, ej, a3, ek, el, em, en, eo int32
	var ep, eq, a4, er, es, et, a5, eu, x, ev, a6, a7, N, am, ew, a8 int32
	var ex, ey, ez, eA, eB, a9, eC, eD, V, ba, eE, eF, eG, eH, eI, eJ int32
	var eK, bb, eL, eM, an, eN, bc, eO, eP, bd, eQ, eR, eS, eT, eU, eV int32
	var eW, be, eX, eY, eZ, bf, e0, C, e1, e2, e3, D, e4, e5, e6, e7 int32
	var e8, e9, fa, W, fb, fc, ao, fd, fe, ff, bg, fg, fh, bh, ap, bi int32
	var bj, aq, bk, g, h, i, j, k, l, n, o, p, q, fi, fj, fk int32
	var fl, fm, fn, w, fo, fp, fq int32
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
	X = F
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
	d = X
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
	af = E
x:
	cQ = m.G1
	if cQ == 0 {
		goto y
	}
	P = af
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
	ak = B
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
	am = ak
L:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 7) != 0 {
		goto M
	}
	C = am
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
	ao = x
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
	X = bx
	I = by
	goto l
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = q
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fn)))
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
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 40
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
	Y = as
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
	av = Y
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
		o = X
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
	Y = bO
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
	*(*int32)(unsafe.Add(a, uint32(b6))) = Y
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
	bX = Fn4475(m, au, 12)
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
	Z = d
	aa = E
	ab = H
	ac = v
	ad = ay
am:
	cm = m.G1
	if cm == 2 {
		goto an
	}
	ae = ay
ao:
	ct = m.G1
	az = 0
	if base.B2i32(ct == az)|base.B2i32(ae == az) != 0 {
		goto ap
	}
	O = ad
aq:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ae == 1) != 0 {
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
	Z = ch
	aa = ci
	ab = cj
	ac = ck
	ad = cl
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
	*(*int32)(unsafe.Add(a, uint32(K))) = Z
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ac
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
	ae = cs
	goto ao
ap:
	m.StepsLeft = b - 1
	cu = Fn4592(m, 576)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aB = ad
		aC = 0
		goto e
	}
	O = cu
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn9363(m, Z, O, aa, ab, ac)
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
	cK = Fn9370(m, c)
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
	Fn9622(m, G, c, v, y)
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
	af = cP
	goto x
y:
	if af != 0 {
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
	ag = 0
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
	ah = Q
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
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ag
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
	ag = aH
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
	da = Fn3569(m, Q)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aD
	}
	ah = da
	goto aB
aC:
	aJ = 0
	if aJ < ah {
		goto aE
	}
	aK = aJ
aF:
	aL = aK & 16777215
	dd = *(*int32)(unsafe.Add(a, _consts[60]))
	if aL < dd {
		goto aG
	}
	aM = ag
aH:
	aO = aM
	goto f
aE:
	aK = ah
	goto aF
aG:
	de = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[61])))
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
	ai = aR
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
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ai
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
	dI = *(*int32)(unsafe.Add(a, _consts[58]))
	ai = dI
	goto aN
aO:
	m.StepsLeft = b - 1
	dK = Fn3063(m, ai, S)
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
	aj = *(*int32)(unsafe.Add(a, uint32(c+240)))
	dY = base.B2i32(aj == 0)
	if aj == 0 {
		goto aS
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+216)))
	aX = dZ
aT:
	T = aX
	L = aj
	ak = dY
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
	al = a0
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
		n = ak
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
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = al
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
	eg = *(*int32)(unsafe.Add(a, _consts[58]))
	al = eg
	goto aZ
a0:
	m.StepsLeft = b - 1
	ei = Fn3063(m, al, U)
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
	am = a6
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
	an = ba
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
		n = am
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
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = an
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
	eM = *(*int32)(unsafe.Add(a, _consts[58]))
	an = eM
	goto bb
bc:
	m.StepsLeft = b - 1
	eO = Fn3063(m, an, V)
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
	e2 = Fn9593(m, c, s, t, x, C, f)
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
	Fn9626(m, c, t, D, f)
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
	Fn9627(m, c, t, x, C, f)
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
	e9 = Fn9594(m, c, r, s, D, f)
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
	fc = *(*int32)(unsafe.Add(a, _consts[87]))
	ao = fc
	goto X
Y:
	m.StepsLeft = b - 1
	fe = Fn9628(m, ao, c, W, s, D, f)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		g = W
		h = c
		i = f
		j = s
		k = ao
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
	Fn4615(m, d)
	a = m.M
	b = m.StepsLeft
	goto ac
bg:
	ap = bh
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	Fn4615(m, ap)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		ap = bi
		goto bj
	}
	goto bh
bi:
	aq = bj
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	Fn4615(m, aq)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		aq = bk
		goto bk
	}
	goto j
	goto j
}
func Fn9679(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, d, p, L, q, r, s, t, N, u, v, w, x, y, O, z int32
	var A, P, B, Q, C, D, E, R, F, S, c, i, e, T, j int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, k int64
	var b, l, G, H, I, n, o, aj, ak, f, g, h, J, al, am, an int64
	var ao float64
	K = m.G0
	d = K - 16
	m.G0 = d
	switch l1 - 9 {
	case 0:
		p = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
		L = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = L
	case 1:
		q = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
		U = int64(*(*int32)(unsafe.Add(a, uint32(q))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = U
	case 2:
		r = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = r + 4
		V = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = V
	case 3:
		N = *(*int32)(unsafe.Add(a, uint32(l2)))
		u = (N + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = u + 8
		Y = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	case 4:
		s = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = s + 4
		W = int64(*(*int32)(unsafe.Add(a, uint32(s))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = W
	case 5:
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = t + 4
		X = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = X
	case 6:
		v = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = v + 4
		Z = int64(*(*int16)(unsafe.Add(a, uint32(v))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	case 7:
		w = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = w + 4
		aa = int64(*(*uint16)(unsafe.Add(a, uint32(w))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	case 8:
		x = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = x + 4
		ab = int64(*(*int8)(unsafe.Add(a, uint32(x))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	case 9:
		y = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = y + 4
		ac = int64(*(*uint8)(unsafe.Add(a, uint32(y))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	case 10:
		O = *(*int32)(unsafe.Add(a, uint32(l2)))
		z = (O + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = z + 8
		ad = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	case 11:
		A = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = A + 4
		ae = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	case 12:
		P = *(*int32)(unsafe.Add(a, uint32(l2)))
		B = (P + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = B + 8
		af = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = af
	case 13:
		Q = *(*int32)(unsafe.Add(a, uint32(l2)))
		C = (Q + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = C + 8
		ag = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	case 14:
		D = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = D + 4
		ah = int64(*(*int32)(unsafe.Add(a, uint32(D))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	case 15:
		E = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = E + 4
		ai = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	case 16:
		R = *(*int32)(unsafe.Add(a, uint32(l2)))
		F = (R + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = F + 8
		ao = *(*float64)(unsafe.Add(a, uint32(F)))
		S = m.G0
		c = S - 16
		m.G0 = c
		k = base.I64_reinterpret_f64(ao)
		b = k & 4503599627370495
		l = int64(uint64(k)>>52) & 2047
		if l != 0 {
			if l != 2047 {
				f = l + 15360
				g = int64(uint64(b) >> 4)
				h = b << 60
			} else {
				f = 32767
				g = int64(uint64(b) >> 4)
				h = b << 60
			}
		} else {
			if b == 0 {
				G = 0
				f = G
				g = 0
				h = G
			} else {
				H = 0
				i = base.I32_wrap_i64(base.I64_clz(b))
				e = i + 49
				if e&64 != 0 {
					n = 0
					o = b << (uint(base.I64_extend_i32_u(i+-15)) % 64)
				} else {
					if e == 0 {
						n = b
						o = H
					} else {
						I = base.I64_extend_i32_u(e)
						n = b << (uint(I) % 64)
						o = H<<(uint(I)%64) | int64(uint64(b)>>(uint(base.I64_extend_i32_u(64-e))%64))
					}
				}
				*(*int64)(unsafe.Add(a, uint32(c))) = n
				*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
				aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
				ak = *(*int64)(unsafe.Add(a, uint32(c)))
				f = base.I64_extend_i32_u(15372 - i)
				g = aj ^ 281474976710656
				h = ak
			}
		}
		*(*int64)(unsafe.Add(a, uint32(d))) = h
		J = k&int64(-9223372036854775807-1) | f<<48 | g
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
		m.G0 = c + 16
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
		al = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = al
	case 17:
		T = *(*int32)(unsafe.Add(a, uint32(l2)))
		j = (T + 15) & -16
		*(*int32)(unsafe.Add(a, uint32(l2))) = j + 16
		am = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = am
		an = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	default:
	}
	m.G0 = d + 16
	return
}
func Fn9822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ax, ay, az, aA, aB, c, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, h, j, k, l, B, C, S, T, U, V, W int32
	var X, Y, Z, aQ, aR, aS, aT, aU, aV, aW, s, aX, aY, D, E, g int32
	var aZ, aa, ab, ac, F, t, G, H, u, n, ad, ae, a0, af, ag, ah int32
	var a1, o, i, I, a2, ai, a3, a4, J, a5, a6, p, aj, a7, a8, ak int32
	var a9, v, ba, bb, al, K, bc, bd, be, w, bf, bg, L, am, an, x int32
	var bh, ao, q, bi, ap, y, aq, ar, e, as, z, bj, at, r, N, au int32
	var O, P, A, av, bk, aw, bl, Q, R, bm, bn, bo, bp, bq, br, d int32
	var bs, bt, bu int32
	f = 0
	ax = m.G1
	if ax == 2 {
		goto c
	}
	h = l0
	j = l1
	k = l2
	l = l3
	B = l4
	C = l5
	S = f
	T = f
	U = f
	V = f
	W = f
	X = f
	Y = f
	Z = f
d:
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	s = f
f:
	aX = m.G1
	if aX == 0 {
		goto g
	}
	E = S
	g = X
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	aa = E
	ab = U
	ac = V
	F = Z
j:
	t = B
	G = aa
	H = T
	u = ab
	n = ac
	ad = W
	ae = Y
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	o = G
	i = ad
	I = ae
m:
	a2 = m.G1
	ai = 0
	if base.B2i32(a2 == ai)|base.B2i32(s == ai) != 0 {
		goto n
	}
	J = H
o:
	a5 = m.G1
	a6 = m.G1
	if a6 != 0 {
		goto p
	}
	p = base.B2i32(J < 0)
q:
	if p != 0 {
		goto r
	}
	aj = 1
s:
	if aj != 0 {
		goto t
	}
	K = p
u:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(s == 2) != 0 {
		goto v
	}
	w = K
w:
	bf = m.G1
	if bf == 0 {
		goto x
	}
	ao = n
y:
	q = ao
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
a:
	bl = m.G1
	if bl == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
c:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 56
	aB = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aC
	j = aP
	k = aD
	l = aE
	B = aF
	C = aG
	S = aH
	T = aI
	U = aJ
	V = aK
	W = aL
	X = aM
	Y = aN
	Z = aO
	goto d
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = R
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = F
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 56
	m.StepsLeft = b
	return
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	s = aW
	goto f
g:
	aY = m.G0
	D = aY - 496
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	E = base.B2i32(B <= 1)
	g = D
	goto h
i:
	if E != 0 {
		goto a
	}
	aa = h
	ab = g | 4
	ac = 1
	F = 0 - j
	goto j
l:
	af = G + F
	ag = 2
	ah = t - ag
	a1 = *(*int32)(unsafe.Add(a, uint32(ah<<(uint(ag)%32)+C)))
	o = af
	i = af - a1
	I = ah
	goto m
n:
	m.StepsLeft = b - 1
	a3 = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, i, l)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		Q = H
		R = 0
		goto b
	}
	J = a3
	goto o
p:
	p = J
	goto q
r:
	aj = a5
	goto s
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(s == 1) != 0 {
		goto D
	}
	v = p
E:
	ba = m.G1
	if ba == 0 {
		goto F
	}
	al = v
G:
	K = al
	goto u
D:
	m.StepsLeft = b - 1
	a8 = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, o, l)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a9 = m.G1
	if a9 == ak {
		Q = p
		R = ak
		goto b
	}
	v = a8
	goto E
F:
	bb = base.B2i32(0 <= v)
	if 0 <= v {
		q = n
		goto z
	}
	al = bb
	goto G
v:
	m.StepsLeft = b - 1
	bd = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, i, o, l)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		Q = K
		R = 2
		goto b
	}
	w = bd
	goto w
x:
	bg = base.B2i32(0 <= w)
	if 0 <= w {
		goto H
	}
	L = o
I:
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	am = 1
	an = n + am
	if 0 <= w {
		goto J
	}
	x = I
K:
	bh = base.B2i32(1 < x)
	if 1 < x {
		t = x
		G = L
		H = bg
		u = u + 4
		n = an
		ad = i
		ae = bh
		goto k
	}
	ao = an
	goto y
H:
	L = i
	goto I
J:
	x = t - am
	goto K
A:
	if uint32(q) < 2 {
		goto a
	}
	ap = g + q<<2
	*(*int32)(unsafe.Add(a, uint32(ap))) = g + 240
	if j == 0 {
		goto a
	}
	y = j
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = 256
	if uint32(ar) <= uint32(y) {
		goto M
	}
	e = y
N:
	as = 0
	z = base.B2i32(e == as)
	if z == as {
		goto O
	}
P:
	at = q & -2
	r = g
	N = aq
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = r + 4
	O = *(*int32)(unsafe.Add(a, uint32(au)))
	if z == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(r))) = e + N
	P = r + 8
	A = *(*int32)(unsafe.Add(a, uint32(P)))
	if z == 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(au))) = e + O
	av = at - 2
	if av != 0 {
		at = av
		r = P
		N = A
		goto Q
	}
	if q&1 != 0 {
		goto V
	}
W:
	aw = y - e
	if aw != 0 {
		y = aw
		goto L
	}
	goto a
M:
	e = ar
	goto N
O:
	bj = *(*int32)(unsafe.Add(a, uint32(ap)))
	base.MemoryCopy(m, bj, aq, e)
	goto P
R:
	base.MemoryCopy(m, N, O, e)
	goto S
T:
	base.MemoryCopy(m, O, A, e)
	goto U
V:
	if z == 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(P))) = e + A
	goto W
X:
	bk = *(*int32)(unsafe.Add(a, uint32(r+12)))
	base.MemoryCopy(m, A, bk, e)
	goto Y
B:
	m.G0 = g + 496
	goto C
}
func Fn9850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h := m.M
	var d, e, f, b, c, i int32
	var g int64
	d = 0
	if l0 == d {
		b = d
	} else {
		g = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
		e = base.I32_wrap_i64(g)
		if uint32(l0|l1) < 65536 {
			b = e
		} else {
			if base.I32_wrap_i64(int64(uint64(g)>>32)) != 0 {
				f = -1
			} else {
				f = e
			}
			b = f
		}
	}
	m.StepsLeft = a - 1
	c = Fn9848(m, b)
	h = m.M
	a = m.StepsLeft
	if c == 0 {
	} else {
		i = int32(*(*uint8)(unsafe.Add(h, uint32(c-4))))
		if i&3 == 0 {
		} else {
			if b == 0 {
			} else {
				base.MemoryFill(m, c, int32(0), b)
			}
		}
	}
	m.StepsLeft = a
	return c
}
