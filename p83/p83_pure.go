package p83

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p73"
	"math"
	"unsafe"
)

func Fn116(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var y, L, N, O, P, Q, p, R, S, T, q, h, z, U, V, W int32
	var X, Y, Z, aa, A, ab, r, f, B, c, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, e, i, aJ, aK, aL int32
	var aM, C, aN, b, aO, s, aP, j, aQ, k, l, aR, D, E, aS, aT int32
	var aU, aV, aW, n, aX, aY, aZ, a0, t, u, g, F, a1, a2, a3, a4 int32
	var a5, a6, a7, G, a8, a9, v, w, ba, H, bb, bc, I, bd, be, bf int32
	var bg, bh, bi, bj, o, bk, bl, bm, J, bn, K, bo, bp, bq, br, bs int32
	var bt, bu, x, bv, bw, bx int32
	y = 0
	L = m.G1
	if L == 2 {
		goto e
	}
	q = l0
	h = l1
	z = y
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	A = y
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	k = h
	l = z
j:
	aR = m.G1
	D = 0
	if base.B2i32(aR == D)|base.B2i32(A == D) != 0 {
		goto k
	}
	K = k
l:
	bo = m.G1
	if bo == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int32)(unsafe.Add(a, uint32(p)+8))
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = R
	h = T
	z = S
	goto f
n:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
	m.StepsLeft = d
	return 0
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	A = aa
	goto h
i:
	r = m.G0
	f = r + -64
	m.G0 = f
	B = 16928560
	c = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c == 0 {
		j = B
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(ac) <= uint32(c) {
		j = B
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ad {
	case 0, 9, 10, 13, 32:
		j = c
		goto b
	default:
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch ae {
	case 0, 9, 10, 13, 32:
		b = 1
		goto a
	default:
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch af {
	case 0, 9, 10, 13, 32:
		b = 2
		goto a
	default:
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	switch ag {
	case 0, 9, 10, 13, 32:
		b = 3
		goto a
	default:
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch ah {
	case 0, 9, 10, 13, 32:
		b = 4
		goto a
	default:
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	switch ai {
	case 0, 9, 10, 13, 32:
		b = 5
		goto a
	default:
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	switch aj {
	case 0, 9, 10, 13, 32:
		b = 6
		goto a
	default:
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	switch ak {
	case 0, 9, 10, 13, 32:
		b = 7
		goto a
	default:
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch al {
	case 0, 9, 10, 13, 32:
		b = 8
		goto a
	default:
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	switch am {
	case 0, 9, 10, 13, 32:
		b = 9
		goto a
	default:
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	switch an {
	case 0, 9, 10, 13, 32:
		b = 10
		goto a
	default:
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	switch ao {
	case 0, 9, 10, 13, 32:
		b = 11
		goto a
	default:
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch ap {
	case 0, 9, 10, 13, 32:
		b = 12
		goto a
	default:
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	switch aq {
	case 0, 9, 10, 13, 32:
		b = 13
		goto a
	default:
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	switch ar {
	case 0, 9, 10, 13, 32:
		b = 14
		goto a
	default:
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	switch as {
	case 0, 9, 10, 13, 32:
		b = 15
		goto a
	default:
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	switch at {
	case 0, 9, 10, 13, 32:
		b = 16
		goto a
	default:
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	switch au {
	case 0, 9, 10, 13, 32:
		b = 17
		goto a
	default:
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	switch av {
	case 0, 9, 10, 13, 32:
		b = 18
		goto a
	default:
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	switch aw {
	case 0, 9, 10, 13, 32:
		b = 19
		goto a
	default:
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	switch ax {
	case 0, 9, 10, 13, 32:
		b = 20
		goto a
	default:
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	switch ay {
	case 0, 9, 10, 13, 32:
		b = 21
		goto a
	default:
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	switch az {
	case 0, 9, 10, 13, 32:
		b = 22
		goto a
	default:
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	switch aA {
	case 0, 9, 10, 13, 32:
		b = 23
		goto a
	default:
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch aB {
	case 0, 9, 10, 13, 32:
		b = 24
		goto a
	default:
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	switch aC {
	case 0, 9, 10, 13, 32:
		b = 25
		goto a
	default:
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	switch aD {
	case 0, 9, 10, 13, 32:
		b = 26
		goto a
	default:
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	switch aE {
	case 0, 9, 10, 13, 32:
		b = 27
		goto a
	default:
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	switch aF {
	case 0, 9, 10, 13, 32:
		b = 28
		goto a
	default:
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	switch aG {
	case 0, 9, 10, 13, 32:
		b = 29
		goto a
	default:
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	switch aH {
	case 0, 9, 10, 13, 32:
		b = 30
		goto a
	default:
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	switch aI {
	case 0, 9, 10, 13, 32:
		b = 31
		goto a
	default:
	}
	e = 32
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	i = e + c
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if -65 < aJ {
		b = e
		goto a
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(i-1))))
	if -65 < aK {
		goto p
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(i-2))))
	if -65 < aL {
		goto q
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(i-3))))
	if -65 < aM {
		goto r
	}
	C = e - 4
	if C != 0 {
		e = C
		goto o
	}
	aN = 39
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aN)
	s = 0
c:
	aP = 39
	*(*uint16)(unsafe.Add(a, uint32(s+f+17))) = uint16(aP)
	j = r + -48
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aQ
	l = f
	goto j
a:
	aO = 39
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aO)
	if b == 0 {
		s = b
		goto c
	}
	base.MemoryCopy(m, r+-48|1, c, b)
	s = b
	goto c
r:
	b = e - 3
	goto a
q:
	b = e - 2
	goto a
p:
	b = e - 1
	goto a
k:
	E = 0
	aS = m.G1
	if aS == 2 {
		goto s
	}
	t = k
	u = q
	g = l
	F = E
t:
	a1 = m.G1
	if a1 == 2 {
		goto u
	}
	G = E
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	w = F
x:
	ba = m.G1
	H = 0
	if base.B2i32(ba == H)|base.B2i32(G == H) != 0 {
		goto y
	}
	I = g
z:
	bd = m.G1
	if bd == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bn = m.G1
	if bn == 1 {
		goto n
	}
	K = J
	goto l
s:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 16
	aW = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	t = aX
	u = aY
	g = aZ
	F = a0
	goto t
B:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	J = 0
	goto d
u:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	G = a7
	goto v
w:
	a9 = m.G0
	v = a9 - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = g
	w = v
	goto x
y:
	m.StepsLeft = d - 1
	bb = Fn7439(m, t, u, g)
	a = m.M
	d = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto B
	}
	I = bb
	goto z
A:
	m.G0 = w + 16
	J = I
	goto d
m:
	m.G0 = l - -64
	m.StepsLeft = d
	return K
}
func Fn193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c3, c4, c5, c6, c7, B, c8, c9, da, db, dc, dd, de, df, dg int32
	var d, k, f, ax, bV, bW, a7, F, G, dh, di, dj, dk, dl, dm, dn int32
	var g, do, dp, bX, dq, ay, e, dr, bY, a8, ds, dt, du, dv, dw, az int32
	var dx, dy, dz, dA, a9, aA, bZ, b0, dB, dC, dD, dE, dF, dG, dH, b1 int32
	var dI, dJ, ba, b2, bb, bc, dK, b3, b4, dL, dM, b5, dN, dO, dP, dQ int32
	var dR, dS, dT, aB, dU, dV, dW, b6, dX, h, dY, H, dZ, d0, ae, d1 int32
	var b7, d2, d3, d4, d5, d6, d7, W, d8, d9, ea, eb, ec, ed, b8, r int32
	var bd, be, bf, bg, ee, ef, eg, eh, ei, ej, ek, o, el, em, aC, en int32
	var b9, bh, eo, ep, eq, er, es, af, et, eu, ev, ew, ex, bi, bj, aD int32
	var ca, cb, ey, ez, eA, eB, eC, eD, eE, cc, eF, eG, bk, cd, eH, eI int32
	var eJ, bl, bm, eK, ce, eL, eM, cf, eN, eO, eP, eQ, eR, eS, eT, ag int32
	var eU, eV, eW, cg, eX, c, eY, bn, ch, ci, eZ, bo, X, I, Y, p int32
	var e0, e1, cj, bp, q, e2, aE, bq, br, e3, ck, e4, e5, cl, e6, e7 int32
	var C, Z, cm, ah, aF, i, e8, bs, bt, e9, fa, bu, fb, cn, ai, aG int32
	var fc, bv, bw, fd, fe, bx, ff, co, aj, aH, fg, by, bz, fh, fi, bA int32
	var fj, cp, ak, aI, fk, bB, bC, fl, fm, bD, fn, cq, al, aJ, fo, bE int32
	var bF, fp, fq, bG, fr, cr, aa, aK, fs, bH, bI, ft, fu, bJ, fv, cs int32
	var aL, am, fw, fx, fy, fz, aM, aN, aO, aP, fA, fB, fC, s, t, u int32
	var v, w, x, y, fD, fE, fF, fG, fH, fI, ab, fJ, fK, fL, ct, fM int32
	var fN, fO, cu, l, fP, fQ, cv, cw, bK, z, A, fR, aQ, bL, bM, fS int32
	var fT, fU, cx, fV, cy, fW, bN, fX, fY, ac, D, fZ, cz, f0, f1, n int32
	var f2, bO, f3, aR, aS, f4, cA, f5, cB, f6, f7, f8, f9, ga, cC, gb int32
	var gc, V, cD, gd, ge, gf, gg, gh, gi, gj, cE, gk, gl, bP, gm, gn int32
	var bQ, gp, cF, cG, gq, gr, cH, cI, gs, gt, gu, gv, gw, gx, gy, cJ int32
	var gz, gA, gB, cK, gC, aT, gD, gE, cL, bR, aU, gF, cM, gG, cN, cO int32
	var aV, aW, J, gH, gI, gJ, cP, aX, cQ, cR, gK, gL, gM, gN, cS, bS int32
	var gO, gP, gQ, cT, gR, cU, cV, cW, cX, cY, bT, cZ, bU, c0, c1, gS int32
	var an, ao, ap, ad, aq, ar, as, at, au, av, gT, gU, gV, aY, aZ, a0 int32
	var aw, a1, a2, a3, a4, a5, a6, gW, gX, gY, K, L, N, O, P, Q int32
	var R, S, T, U, gZ, g0, g1, g2, g3, g4, E, g5, g6, g7 int32
	var g8, g9, ha, hb, hc, c2 int64
	j = 0
	c3 = m.G1
	if c3 == 2 {
		goto q
	}
	d = l0
	k = l1
	f = l2
	ax = j
	bV = j
	bW = j
	a7 = j
	F = j
	G = j
r:
	dh = m.G1
	if dh == 2 {
		goto s
	}
	g = j
t:
	do = m.G1
	if do == 0 {
		goto u
	}
	ay = bV
	e = bW
v:
	dr = m.G1
	bY = 0
	if base.B2i32(dr == bY)|base.B2i32(g == bY) != 0 {
		goto w
	}
	h = a7
x:
	dY = m.G1
	if dY != 0 {
		goto y
	}
	H = base.B2i32(h == 0)
z:
	dZ = m.G1
	if dZ == 0 {
		goto A
	}
	ae = ax
B:
	d1 = m.G1
	if ae != 0 {
		goto C
	}
	b7 = 1
D:
	if b7 != 0 {
		goto E
	}
	l = ae
F:
	fP = m.G1
	if fP == 0 {
		goto G
	}
	bK = H
	z = F
	A = G
H:
	fR = m.G1
	if fR == 0 {
		goto I
	}
	bM = bK
J:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
L:
	fU = m.G1
	if fU == 0 {
		goto M
	}
	cx = bM
N:
	fV = m.G1
	if fV == 0 {
		goto O
	}
	ac = k
	D = cx
P:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	n = l
R:
	f2 = m.G1
	if f2 == 0 {
		goto S
	}
	aR = ac
	aS = f
T:
	f4 = m.G1
	if aS != 0 {
		goto U
	}
	cA = 1
V:
	if cA != 0 {
		goto W
	}
	bR = aR
	aU = n
X:
	gF = m.G1
	if gF == 0 {
		goto Y
	}
	aV = bR
	aW = aS
	J = aU
Z:
	gH = m.G1
	gI = m.G1
	if gI != 0 {
		goto aa
	}
	if aV != 0 {
		cT = aV
		goto ab
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = cP
	cQ = base.B2i32(uint32(J) <= uint32(gJ-cP))
ac:
	if cQ != 0 {
		goto ad
	}
	cR = 1
ae:
	if cR != 0 {
		goto af
	}
	bS = aX
ag:
	gO = m.G1
	if gO == 0 {
		goto ah
	}
ai:
	cT = bS
ab:
	gR = m.G1
	if gR == 0 {
		goto aj
	}
ak:
	cU = d
	cV = cT
	cW = aW
	cX = J
	cY = D
	bT = e
	cZ = g
	bU = h
	c0 = z
	c1 = A
al:
	gS = m.G1
	if gS == 0 {
		goto am
	}
	an = cU
	ao = cV
	ap = cW
	ad = cX
	aq = cY
	ar = bT
	as = cZ
	at = bU
	au = c0
	av = c1
c:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(as == 6) != 0 {
		goto an
	}
ao:
	gV = m.G1
	if gV == 0 {
		goto ap
	}
	aY = an
	aZ = ao
	a0 = ap
	aw = ad
	a1 = aq
	a2 = ar
	a3 = as
	a4 = at
	a5 = au
	a6 = av
d:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(a3 == 7) != 0 {
		goto aq
	}
ar:
	gY = m.G1
	if gY == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 36
	c7 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	da = *(*int32)(unsafe.Add(a, uint32(B)+12))
	db = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(B)+24))
	de = *(*int32)(unsafe.Add(a, uint32(B)+28))
	df = *(*int32)(unsafe.Add(a, uint32(B)+32))
	dg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = c8
	k = dg
	f = c9
	ax = da
	bV = db
	bW = dc
	a7 = dd
	F = de
	G = df
	goto r
b:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = U
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(E))) = K
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = T
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 36
	m.StepsLeft = b
	return 0
s:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	g = dn
	goto t
u:
	dp = m.G0
	bX = dp - 16
	m.G0 = bX
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = dq
	e = bX
	goto v
w:
	a8 = 0
	ds = m.G1
	if ds == 2 {
		goto at
	}
	a9 = f
	aA = ay
	bZ = a8
	b0 = a8
au:
	dB = m.G1
	if dB == 2 {
		goto av
	}
	b1 = a8
aw:
	dI = m.G1
	if dI == 0 {
		goto ax
	}
	bb = bZ
	bc = b0
ay:
	dK = m.G1
	b3 = 0
	if base.B2i32(dK == b3)|base.B2i32(b1 == b3) != 0 {
		goto az
	}
	b5 = aA
aA:
	dN = m.G1
	if dN == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dX = m.G1
	if dX == 1 {
		K = d
		L = k
		N = f
		O = ax
		P = ay
		Q = e
		R = a7
		S = F
		T = G
		U = 0
		goto b
	}
	h = b6
	goto x
at:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(az)))
	dy = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	a9 = dx
	aA = dy
	bZ = dA
	b0 = dz
	goto au
aC:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = b4
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = a9
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bb
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 16
	b6 = 0
	goto g
av:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	b1 = dH
	goto aw
ax:
	dJ = m.G0
	ba = dJ - 16
	m.G0 = ba
	b2 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = b2
	bb = b2
	bc = ba
	goto ay
az:
	b4 = 0
	m.StepsLeft = b - 1
	dL = Fn8635(m, bb, a9, aA, b4)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aC
	}
	b5 = dL
	goto aA
aB:
	m.G0 = bc + 16
	b6 = b5
	goto g
y:
	H = ay
	goto z
A:
	if H != 0 {
		cU = d
		cV = k
		cW = f
		cX = ax
		cY = H
		bT = e
		cZ = g
		bU = h
		c0 = F
		c1 = G
		goto al
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ae = d0
	goto B
C:
	b7 = d1
	goto D
E:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 1) != 0 {
		goto aD
	}
aE:
	fN = m.G1
	if fN != 0 {
		goto aF
	}
	fO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cu = fO
aG:
	l = cu
	goto F
aD:
	d3 = m.G1
	if d3 == 2 {
		goto aH
	}
	b8 = j
	r = k
	bd = j
	be = j
	bf = j
	bg = j
aI:
	ee = m.G1
	if ee == 2 {
		goto aJ
	}
	o = j
aK:
	el = m.G1
	if el == 0 {
		goto aL
	}
	aC = b8
aM:
	en = m.G1
	b9 = 0
	if base.B2i32(en == b9)|base.B2i32(o == b9) != 0 {
		goto aN
	}
	c = be
aO:
	eY = m.G1
	if eY == 0 {
		goto aP
	}
	X = aC
	I = bd
	Y = bf
	p = bg
aQ:
	e0 = m.G1
	if e0 == 0 {
		goto aR
	}
	bp = X
	q = Y
aS:
	e2 = m.G1
	if e2 == 0 {
		goto aT
	}
	br = bp
aU:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(o == 1) != 0 {
		goto aV
	}
aW:
	e5 = m.G1
	if e5 == 0 {
		goto aX
	}
	cl = br
aY:
	e6 = m.G1
	if e6 == 0 {
		goto aZ
	}
	ah = cl
	aF = r
	i = I
a0:
	e8 = m.G1
	if e8 == 0 {
		goto a1
	}
	bt = aF
a2:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(o == 2) != 0 {
		goto a3
	}
a4:
	bu = bt
h:
	fb = m.G1
	if fb == 0 {
		goto a5
	}
	ai = ah
	aG = bu
a6:
	fc = m.G1
	if fc == 0 {
		goto a7
	}
	bw = aG
a8:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(o == 3) != 0 {
		goto a9
	}
ba:
	bx = bw
i:
	ff = m.G1
	if ff == 0 {
		goto bb
	}
	aj = ai
	aH = bx
bc:
	fg = m.G1
	if fg == 0 {
		goto bd
	}
	bz = aH
be:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(o == 4) != 0 {
		goto bf
	}
bg:
	bA = bz
j:
	fj = m.G1
	if fj == 0 {
		goto bh
	}
	ak = aj
	aI = bA
bi:
	fk = m.G1
	if fk == 0 {
		goto bj
	}
	bC = aI
bk:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(o == 5) != 0 {
		goto bl
	}
bm:
	bD = bC
k:
	fn = m.G1
	if fn == 0 {
		goto bn
	}
	al = ak
	aJ = bD
bo:
	fo = m.G1
	if fo == 0 {
		goto bp
	}
	bF = aJ
bq:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(o == 6) != 0 {
		goto br
	}
bs:
	bG = bF
l:
	fr = m.G1
	if fr == 0 {
		goto bt
	}
	aa = al
	aK = bG
bu:
	fs = m.G1
	if fs == 0 {
		goto bv
	}
	bI = aK
bw:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(o == 7) != 0 {
		goto bx
	}
by:
	bJ = bI
m:
	fv = m.G1
	if fv == 0 {
		goto bz
	}
	aL = bJ
	am = i
bA:
	fw = m.G1
	if fw == 0 {
		goto bB
	}
bC:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(o == 8) != 0 {
		goto bD
	}
e:
	fz = m.G1
	if fz == 0 {
		goto n
	}
	aM = aa
	aN = aL
	aO = am
	aP = q
f:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(o == 9) != 0 {
		goto bE
	}
bF:
	fC = m.G1
	if fC == 0 {
		goto bG
	}
n:
	ct = 1
	fM = m.G1
	if fM == ct {
		K = d
		L = k
		N = f
		O = ae
		P = H
		Q = e
		R = h
		S = F
		T = G
		U = ct
		goto b
	}
	goto aE
aH:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 24
	d7 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(W)))
	d9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(W)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(W)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(W)+12))
	b8 = d9
	r = d8
	bd = ea
	be = ed
	bf = eb
	bg = ec
	goto aI
a:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = y
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = t
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = x
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 24
	goto n
aJ:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	o = ek
	goto aK
aL:
	em = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = em
	goto aM
aN:
	bh = 0
	eo = m.G1
	if eo == 2 {
		goto bH
	}
	bi = aC
	bj = 48
	aD = 17198544
	ca = bh
	cb = bh
bI:
	ey = m.G1
	if ey == 2 {
		goto bJ
	}
	cc = bh
bK:
	eF = m.G1
	if eF == 0 {
		goto bL
	}
	bl = ca
	bm = cb
bM:
	eK = m.G1
	ce = 0
	if base.B2i32(eK == ce)|base.B2i32(cc == ce) != 0 {
		goto bN
	}
	cf = aD
bO:
	eN = m.G1
	if eN == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eX = m.G1
	if eX == 1 {
		s = aC
		t = r
		u = bd
		v = be
		w = bf
		x = bg
		y = 0
		goto a
	}
	c = cg
	goto aO
bH:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 20
	es = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(af)))
	eu = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(af)+16))
	bi = et
	bj = eu
	aD = ev
	ca = ex
	cb = ew
	goto bI
bQ:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bi
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bl
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 20
	cg = 0
	goto o
bJ:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	cc = eE
	goto bK
bL:
	eG = m.G0
	bk = eG - 16
	m.G0 = bk
	cd = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = cd
	eH = *(*int32)(unsafe.Add(a, uint32(cd+28)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH+12)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+328)))
	bl = eJ
	bm = bk
	goto bM
bN:
	m.StepsLeft = b - 1
	eL = Fn4474(m, bl, bi, bj, aD)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto bQ
	}
	cf = eL
	goto bO
bP:
	m.G0 = bm + 16
	cg = cf
	goto o
aP:
	bn = c + 20
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ci = ch & 1
	if ci == 0 {
		goto bR
	}
	bo = bn
bS:
	*(*int32)(unsafe.Add(a, uint32(bo)+32)) = 1024
	*(*int32)(unsafe.Add(a, uint32(bo)+24)) = 100
	X = base.B2i32(c == 0)
	I = bn
	Y = ch
	p = ci
	goto aQ
bR:
	eZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = eZ
	goto bS
aR:
	if X != 0 {
		aM = X
		aN = r
		aO = I
		aP = Y
		goto f
	}
	if c&3 != 0 {
		aM = X
		aN = r
		aO = I
		aP = Y
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if e1&31 != 12 {
		aM = X
		aN = r
		aO = I
		aP = Y
		goto f
	}
	cj = Y & -2
	bp = cj
	q = cj
	goto aS
aT:
	aE = bp
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 17198544 {
		cl = aE
		goto aY
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	if bq != 0 {
		aE = bq
		goto bT
	}
	br = bq
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4019(m, q, 17198544)
	a = m.M
	b = m.StepsLeft
	ck = 1
	e4 = m.G1
	if e4 == ck {
		s = br
		t = r
		u = I
		v = c
		w = q
		x = p
		y = ck
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	if p == 0 {
		goto bU
	}
	C = I
bV:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g8 = *(*int64)(unsafe.Add(a, uint32(Z)+40))
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(Z)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(Z)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = hc
	c2 = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(C))) = c2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = C
	cm = base.I32_wrap_i64(c2)
	ah = cm
	aF = base.B2i32(cm == 0)
	i = C
	goto a0
bU:
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	C = e7
	goto bV
a1:
	if aF != 0 {
		bu = aF
		goto h
	}
	bs = ah & 3
	if bs != 0 {
		bu = bs
		goto h
	}
	bt = bs
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn4467(m, c, ah)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		s = ah
		t = bt
		u = i
		v = c
		w = q
		x = p
		y = 2
		goto a
	}
	goto a4
a5:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = cn
	aG = base.B2i32(cn == 0)
	goto a6
a7:
	if aG != 0 {
		bx = aG
		goto i
	}
	bv = ai & 3
	if bv != 0 {
		bx = bv
		goto i
	}
	bw = bv
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn4467(m, c, ai)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		s = ai
		t = bw
		u = i
		v = c
		w = q
		x = p
		y = 3
		goto a
	}
	goto ba
bb:
	co = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = co
	aH = base.B2i32(co == 0)
	goto bc
bd:
	if aH != 0 {
		bA = aH
		goto j
	}
	by = aj & 3
	if by != 0 {
		bA = by
		goto j
	}
	bz = by
	goto be
bf:
	m.StepsLeft = b - 1
	Fn4467(m, c, aj)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		s = aj
		t = bz
		u = i
		v = c
		w = q
		x = p
		y = 4
		goto a
	}
	goto bg
bh:
	cp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = cp
	aI = base.B2i32(cp == 0)
	goto bi
bj:
	if aI != 0 {
		bD = aI
		goto k
	}
	bB = ak & 3
	if bB != 0 {
		bD = bB
		goto k
	}
	bC = bB
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn4467(m, c, ak)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		s = ak
		t = bC
		u = i
		v = c
		w = q
		x = p
		y = 5
		goto a
	}
	goto bm
bn:
	cq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	al = cq
	aJ = base.B2i32(cq == 0)
	goto bo
bp:
	if aJ != 0 {
		bG = aJ
		goto l
	}
	bE = al & 3
	if bE != 0 {
		bG = bE
		goto l
	}
	bF = bE
	goto bq
br:
	m.StepsLeft = b - 1
	Fn4467(m, c, al)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		s = al
		t = bF
		u = i
		v = c
		w = q
		x = p
		y = 6
		goto a
	}
	goto bs
bt:
	cr = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aa = cr
	aK = base.B2i32(cr == 0)
	goto bu
bv:
	if aK != 0 {
		bJ = aK
		goto m
	}
	bH = aa & 3
	if bH != 0 {
		bJ = bH
		goto m
	}
	bI = bH
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn4467(m, c, aa)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		s = aa
		t = bI
		u = i
		v = c
		w = q
		x = p
		y = 7
		goto a
	}
	goto by
bz:
	cs = *(*int32)(unsafe.Add(a, uint32(i)+44))
	aL = base.B2i32(cs == 0)
	am = cs
	goto bA
bB:
	if aL != 0 {
		goto e
	}
	if am&3 != 0 {
		goto e
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn4467(m, c, am)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		s = aa
		t = aL
		u = am
		v = c
		w = q
		x = p
		y = 8
		goto a
	}
	goto e
bE:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16868816)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		s = aM
		t = aN
		u = aO
		v = c
		w = aP
		x = p
		y = 9
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	cu = ae
	goto aG
G:
	if l == 0 {
		an = d
		ao = k
		ap = f
		ad = l
		aq = H
		ar = e
		as = g
		at = h
		au = F
		av = G
		goto c
	}
	if l&3 != 0 {
		an = d
		ao = k
		ap = f
		ad = l
		aq = H
		ar = e
		as = g
		at = h
		au = F
		av = G
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if fQ&31 != 12 {
		an = d
		ao = k
		ap = f
		ad = l
		aq = H
		ar = e
		as = g
		at = h
		au = F
		av = G
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cw = cv & -2
	bK = cw
	z = cv
	A = cw
	goto H
I:
	aQ = bK
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 17198544 {
		cx = aQ
		goto N
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	if bL != 0 {
		aQ = bL
		goto bW
	}
	bM = bL
	goto J
K:
	m.StepsLeft = b - 1
	Fn4019(m, A, 17198544)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		K = d
		L = k
		N = f
		O = l
		P = bM
		Q = e
		R = h
		S = z
		T = A
		U = 2
		goto b
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cy = l + 20
	if z&1 == 0 {
		goto bX
	}
	bN = cy
bY:
	fX = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(bN)+28)) = fX
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	fY = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = fY
	D = bN
	goto P
bX:
	fW = *(*int32)(unsafe.Add(a, uint32(cy)))
	bN = fW
	goto bY
Q:
	cz = 1
	m.StepsLeft = b - 1
	f0 = Fn8625(m, f, ac, cz, e)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == cz {
		K = d
		L = ac
		N = f
		O = l
		P = D
		Q = e
		R = h
		S = z
		T = A
		U = 3
		goto b
	}
	n = f0
	goto R
S:
	if n == 0 {
		aY = d
		aZ = ac
		a0 = f
		aw = n
		a1 = D
		a2 = e
		a3 = g
		a4 = h
		a5 = z
		a6 = A
		goto d
	}
	if n&3 != 0 {
		aY = d
		aZ = ac
		a0 = f
		aw = n
		a1 = D
		a2 = e
		a3 = g
		a4 = h
		a5 = z
		a6 = A
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if bO&31 != 5 {
		aY = d
		aZ = bO
		a0 = f
		aw = n
		a1 = D
		a2 = e
		a3 = g
		a4 = h
		a5 = z
		a6 = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = bO
	aS = base.B2i32(f3 == 0)
	goto T
U:
	cA = f4
	goto V
W:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(g == 4) != 0 {
		goto bZ
	}
	aT = n
b0:
	gD = m.G1
	if gD != 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	gE = *(*int32)(unsafe.Add(a, uint32(aT)))
	cL = gE
b2:
	bR = cL
	aU = aT
	goto X
bZ:
	cB = 0
	f6 = m.G1
	if f6 == 2 {
		goto b3
	}
	V = n
	cD = cB
b4:
	gd = m.G1
	if gd == 2 {
		goto b5
	}
	cE = cB
b6:
	gk = m.G1
	if gk == 0 {
		goto b7
	}
	bP = cD
b8:
	gm = m.G1
	if gm == 0 {
		goto b9
	}
	bQ = bP
ca:
	gp = m.G1
	cF = 0
	if base.B2i32(gp == cF)|base.B2i32(cE == cF) != 0 {
		goto cb
	}
	cH = V
cc:
	cI = cH
cd:
	gs = m.G1
	if gs == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gC = m.G1
	if gC == 1 {
		K = d
		L = aR
		N = aS
		O = n
		P = D
		Q = e
		R = h
		S = z
		T = A
		U = 4
		goto b
	}
	aT = cK
	goto b0
b3:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 8
	ga = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(cC)))
	gc = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	V = gb
	cD = gc
	goto b4
cf:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = V
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = bQ
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 8
	cK = 0
	goto p
b5:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	cE = gj
	goto b6
b7:
	gl = *(*int32)(unsafe.Add(a, uint32(V)))
	bP = base.B2i32(gl&18432 == 2048)
	goto b8
b9:
	if bP != 0 {
		cI = V
		goto cd
	}
	m.StepsLeft = b - 1
	gn = Fn6057(m, V)
	a = m.M
	b = m.StepsLeft
	bQ = gn
	goto ca
cb:
	cG = 1
	m.StepsLeft = b - 1
	gq = Fn7532(m, bQ, V, cG)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == cG {
		goto cf
	}
	cH = gq
	goto cc
ce:
	cK = cI
	goto p
b1:
	cL = aR
	goto b2
Y:
	cM = aU + 16
	if bR&8192 != 0 {
		goto cg
	}
	cN = cM
ch:
	cO = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = base.B2i32(cO == 0)
	aW = cN
	J = cO
	goto Z
cg:
	gG = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = gG
	goto ch
aa:
	aX = aV
	cQ = D
	goto ac
ad:
	cR = gH
	goto ae
af:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(g == 5) != 0 {
		goto ci
	}
cj:
	gM = m.G1
	if gM != 0 {
		goto ck
	}
	gN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cS = gN
cl:
	bS = cS
	goto ag
ci:
	m.StepsLeft = b - 1
	Fn192(m, d, J)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		K = d
		L = aX
		N = aW
		O = J
		P = D
		Q = e
		R = h
		S = z
		T = A
		U = 5
		goto b
	}
	goto cj
ck:
	cS = aX
	goto cl
ah:
	if J != 0 {
		goto cm
	}
cn:
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J + gQ
	goto ai
cm:
	gP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, gP+bS, aW, J)
	goto cn
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	goto ak
am:
	m.G0 = bT + 16
	m.StepsLeft = b
	return base.B2i32(bU != 0)
an:
	m.StepsLeft = b - 1
	Fn4020(m, ad, 16868816)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		K = an
		L = ao
		N = ap
		O = ad
		P = aq
		Q = ar
		R = at
		S = au
		T = av
		U = 6
		goto b
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn3996(m, aw, 5)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		K = aY
		L = aZ
		N = a0
		O = aw
		P = a1
		Q = a2
		R = a4
		S = a5
		T = a6
		U = 7
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dR, dS, dT, dU, dV, z, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, c, Y, g, cx, cy, cz, bp, aI, bq, br, aJ, d7, d8, d9 int32
	var ea, eb, ec, ed, h, ee, ef, cA, cB, aK, aL, e, eg, bs, eh, Z int32
	var bt, ei, bu, aa, ej, bv, bw, ek, bx, ab, K, H, x, I, d, f int32
	var E, cC, el, em, cD, cE, en, eo, ep, eq, er, by, es, et, w, cF int32
	var eu, ev, ew, ex, ey, ez, eA, ac, eB, bz, eC, eD, cG, cH, bA, eE int32
	var cI, eF, eG, cJ, eH, eI, ad, eJ, eK, cK, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, cL, eU, eV, cM, eW, ap, aq, eX, eY, eZ, e0, e1, e2 int32
	var bB, e3, e4, e5, e6, e7, cN, cO, cP, cQ, bC, bD, e8, ar, e9, fa int32
	var fb, fc, fd, as, fe, ff, fg, fh, fi, at, ae, cR, cS, bE, fj, fk int32
	var fl, fm, fn, fo, fp, aM, fq, fr, cT, fs, ft, bF, P, fu, aN, fv int32
	var cU, fw, fx, aO, fy, fz, aP, fA, fB, cV, fC, bG, fD, fE, fF, bH int32
	var bI, bJ, fG, cW, fH, fI, fJ, bK, bL, bM, bN, bO, fK, fL, fM, fN int32
	var fO, fP, au, fQ, fR, fS, cX, fT, fU, aQ, fV, fW, aR, fX, fY, fZ int32
	var aS, f0, f1, aT, f2, f3, f4, af, cY, f5, aU, f6, f7, f8, f9, cZ int32
	var S, ga, c0, bP, A, gb, gc, c1, c2, T, c3, c4, c5, c6, gd, aV int32
	var ag, ge, c7, gf, gg, aW, gh, c8, ah, ai, gi, bQ, c9, av, aw, Q int32
	var ax, R, gj, gk, aX, ay, aY, aZ, gl, gm, gn, a0, gp, da, db, dc int32
	var az, dd, i, de, L, gq, a1, aj, ak, N, gr, gs, gt, a2, gu, gv int32
	var gw, gx, B, al, gy, bR, gz, gA, gB, gC, gD, aA, gE, gF, gG, gH int32
	var gI, bS, bT, a3, df, dg, gJ, gK, gL, gM, gN, gO, gP, dh, gQ, gR int32
	var bU, di, gS, gT, gU, bV, bW, gV, dj, gW, gX, dk, gY, gZ, g0, g1 int32
	var g2, g3, g4, aB, g5, g6, g7, dl, g8, C, g9, dm, ha, hb, bX, hc int32
	var hd, he, U, aC, am, O, hf, hg, hh, hi, bY, hj, hk, dn, bZ, do int32
	var dp, V, dq, dr, ds, dt, du, dv, hl, a4, a5, hm, dw, hn, ho, a6 int32
	var hp, dx, aD, aE, hq, hr, hs, dy, a7, a8, aF, ht, aG, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, hu, hv, hw, dz, dA, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, hx, hy, bi, bj, hz, hA, hB, dB, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, hC, hD, bk, hE, hF, hG, dC, dD, ch, ci, cj, ck int32
	var cl, cm, cn, co, hH, hI, bl, bm, hJ, hK, hL, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, hM, hN, cp, hO, hP, hQ, j, k, l, n, o int32
	var p, q, r, s, t, u, hR, hS, hT, hU, hV, hW, D, hX, hY, hZ int32
	var h0, bn, an, h1, W, h2, h3, cq, cr, h4, cs, ct, dO, h5, aH, ao float64
	var F, dP, y, h6, X, J, bo, cu, cv, cw, dQ, v float64
	_ = fH
	G = 0
	dR = m.G1
	if dR == 2 {
		goto s
	}
	c = l0
	Y = l1
	g = l2
	cx = G
	cy = G
	cz = G
	bp = G
	aI = G
	bq = G
	br = G
	aJ = G
	bn = float64(0)
t:
	d7 = m.G1
	if d7 == 2 {
		goto u
	}
	h = G
v:
	ee = m.G1
	if ee == 0 {
		goto w
	}
	aK = cx
	aL = cy
	e = cz
x:
	eg = m.G1
	if eg == 0 {
		goto y
	}
	ab = Y
	K = aK
	H = aL
	x = bp
	I = aI
	d = bq
	f = br
	E = aJ
	cC = G
	an = bn
z:
	el = m.G1
	if el == 0 {
		goto A
	}
B:
	em = m.G1
	cD = 0
	if base.B2i32(em == cD)|base.B2i32(h == cD) != 0 {
		goto C
	}
	F = an
D:
	e7 = m.G1
	if e7 == 0 {
		goto E
	}
	bD = ab
F:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
H:
	fU = m.G1
	if fU != 0 {
		goto I
	}
	dP = float64(2.299161e+06)
J:
	aQ = bD
	y = dP
g:
	fV = m.G1
	if fV == 0 {
		goto K
	}
	aR = aQ
L:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	aS = aR
N:
	f0 = m.G1
	if f0 == 0 {
		goto O
	}
	aT = aS
P:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	af = K
R:
	cY = 1
	f5 = m.G1
	if f5 != 0 {
		goto S
	}
	aU = base.B2i32(af&cY == 0)
T:
	f6 = m.G1
	if aU|f6 == 0 {
		S = af >> (uint(cY) % 32)
		goto U
	}
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
	cZ = I
W:
	S = cZ
U:
	ga = m.G1
	if ga == 0 {
		goto X
	}
	bP = aU
	A = af
Y:
	gb = m.G1
	if gb == 0 {
		goto Z
	}
	aV = bP
	ag = H
aa:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
	aW = aV
ac:
	gh = m.G1
	if gh == 0 {
		goto ad
	}
	ah = aW
	ai = ag
d:
	gi = m.G1
	if gi == 0 {
		goto ae
	}
	c9 = c
af:
	av = c9
	aw = ah
	Q = A
	ax = ai
	R = S
	X = y
e:
	gj = m.G1
	if gj == 0 {
		goto ag
	}
	aX = av
	ay = aw
	aY = ax
	aZ = E
ah:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(h == 6) != 0 {
		goto ai
	}
	a0 = aX
aj:
	gp = m.G1
	if gp == 0 {
		goto ak
	}
	db = a0
al:
	dc = db
	az = ay
	dd = Q
	i = aY
	de = R
	L = aZ
	J = X
am:
	gq = m.G1
	if gq == 0 {
		goto an
	}
	a1 = dc
	aj = dd
	ak = x
	N = de
ao:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(h == 7) != 0 {
		goto ap
	}
	a2 = a1
aq:
	gu = m.G1
	if gu == 0 {
		goto ar
	}
	B = a2
	al = az
as:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(h == 8) != 0 {
		goto at
	}
	C = ak
au:
	g9 = m.G1
	if g9 == 0 {
		goto av
	}
	aC = B
	am = g
	O = aj
aw:
	hf = m.G1
	if hf == 0 {
		goto ax
	}
ay:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(h == 9) != 0 {
		goto az
	}
h:
	hi = m.G1
	if hi == 0 {
		goto aA
	}
	bY = aC
aB:
	hj = m.G1
	if hj == 0 {
		goto aC
	}
	a4 = bY
	a5 = al
aD:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(h == 10) != 0 {
		goto aE
	}
	a6 = a4
aF:
	hp = m.G1
	if a6 != 0 {
		goto aG
	}
	dx = 1
aH:
	if dx == 0 {
		a7 = a6
		a8 = a5
		aF = C
		goto i
	}
	aD = a6
	aE = a5
j:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(h == 11) != 0 {
		goto aI
	}
	dy = C
aJ:
	a7 = aD
	a8 = aE
	aF = dy
i:
	ht = m.G1
	if ht == 0 {
		goto aK
	}
	aG = a7
	a9 = a8
	ba = am
	bb = O
	bc = i
	bd = aF
	be = N
	bf = d
	bg = f
	bh = L
	bo = J
l:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(h == 12) != 0 {
		goto aL
	}
aM:
	hw = m.G1
	if hw == 0 {
		goto aN
	}
	dz = aG
	dA = a9
	b0 = ba
	b1 = bb
	b2 = bc
	b3 = bd
	b4 = be
	b5 = bf
	b6 = bg
	b7 = bh
	cu = bo
aO:
	hx = m.G1
	if hx == 0 {
		goto aP
	}
	bi = dz
	bj = dA
aQ:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(h == 13) != 0 {
		goto aR
	}
aS:
	hB = m.G1
	if hB == 0 {
		goto aT
	}
	dB = bi
	b8 = bj
	b9 = b0
	ca = b1
	cb = b2
	cc = b3
	cd = b4
	ce = b5
	cf = b6
	cg = b7
	cv = cu
aU:
	hC = m.G1
	if hC == 0 {
		goto aV
	}
	bk = dB
aW:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(h == 14) != 0 {
		goto aX
	}
aY:
	hG = m.G1
	if hG == 0 {
		goto aZ
	}
	dC = bk
	dD = b8
	ch = b9
	ci = ca
	cj = cb
	ck = cc
	cl = cd
	cm = ce
	cn = cf
	co = cg
	cw = cv
a0:
	hH = m.G1
	if hH == 0 {
		goto a1
	}
	bl = dC
	bm = dD
a2:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(h == 15) != 0 {
		goto a3
	}
a4:
	hL = m.G1
	if hL == 0 {
		goto a5
	}
	dE = bl
	dF = bm
	dG = ch
	dH = ci
	dI = cj
	dJ = ck
	dK = cl
	dL = cm
	dM = cn
	dN = co
	dQ = cw
a6:
	hM = m.G1
	if hM == 0 {
		goto a7
	}
	cp = dE
a8:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(h == 16) != 0 {
		goto a9
	}
ba:
	hQ = m.G1
	if hQ == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 52
	dV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(z)))
	dX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	h0 = *(*float64)(unsafe.Add(a, uint32(z)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(z)+36))
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+40))
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+44))
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+48))
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = dW
	Y = d6
	g = dX
	cx = dY
	cy = dZ
	cz = d0
	bp = d1
	aI = d2
	bq = d3
	br = d4
	aJ = d5
	bn = h0
	goto t
a:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = u
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = p
	*(*float64)(unsafe.Add(a, uint32(D)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = t
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 52
	m.StepsLeft = b
	return 0
u:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	h = ed
	goto v
w:
	ef = m.G0
	cA = ef - 80
	m.G0 = cA
	cB = 0
	aK = cB
	aL = base.B2i32(c < cB)
	e = cA
	goto x
y:
	if aL != 0 {
		aG = c
		a9 = Y
		ba = g
		bb = aK
		bc = aL
		bd = bp
		be = aI
		bf = bq
		bg = br
		bh = aJ
		bo = bn
		goto l
	}
	bs = 2
	if c != 0 {
		goto bc
	}
	Z = aK
	bt = bs
bd:
	if uint32(c) <= uint32(Z) {
		bu = bs
		aa = Z
		goto be
	}
	ei = *(*int32)(unsafe.Add(a, uint32(Z<<2+Y)))
	bu = ei
	aa = Z + 1
be:
	if uint32(c) <= uint32(aa) {
		goto bf
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aa<<2+Y)))
	bv = ej
	bw = aa + 1
bg:
	ek = base.B2i32(bw != c)
	if bw != c {
		aG = c
		a9 = ek
		ba = g
		bb = Z
		bc = aa
		bd = bt
		be = aI
		bf = bu
		bg = bv
		bh = aJ
		bo = bn
		goto l
	}
	bx = 1
	ab = -9423
	K = c
	H = bx
	x = bt
	I = c
	d = bu
	f = bv
	E = bx
	cC = c - bx
	an = float64(2.299161e+06)
	goto z
bc:
	eh = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = 1
	bt = eh
	goto bd
bf:
	bv = bs
	bw = aa
	goto bg
A:
	switch cC {
	case 0:
		av = c
		aw = ab
		Q = K
		ax = H
		R = I
		X = an
		goto e
	case 1:
		aQ = ab
		y = an
		goto g
	case 2:
	default:
		dc = c
		az = ab
		dd = K
		i = H
		de = I
		L = E
		J = an
		goto am
	}
	goto B
C:
	cE = 0
	en = m.G1
	if en == 2 {
		goto bh
	}
	w = f
	cF = cE
	W = float64(0)
bi:
	eu = m.G1
	if eu == 2 {
		goto bj
	}
	ac = cE
bk:
	eB = m.G1
	if eB != 0 {
		goto bl
	}
	bz = base.B2i32(w == 0)
bm:
	eC = m.G1
	if eC == 0 {
		goto bn
	}
	bA = bz
bo:
	eE = m.G1
	cI = 0
	if base.B2i32(eE == cI)|base.B2i32(ac == cI) != 0 {
		goto bp
	}
bq:
	eG = m.G1
	if eG == 0 {
		goto br
	}
	cJ = bA
bs:
	eH = m.G1
	if eH == 0 {
		goto bt
	}
	ad = cJ
bu:
	eJ = m.G1
	if eJ == 0 {
		goto bv
	}
bw:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(ac == 1) != 0 {
		goto bx
	}
	cq = W
by:
	eM = m.G1
	if eM == 0 {
		goto bz
	}
	cr = cq
bA:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(ac == 2) != 0 {
		goto bB
	}
	cs = cr
bC:
	eP = m.G1
	if eP == 0 {
		goto bD
	}
	ct = cs
bE:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(ac == 3) != 0 {
		goto bF
	}
bG:
	eS = m.G1
	if eS == 0 {
		goto bH
	}
	dO = ct
bI:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(ac == 4) != 0 {
		goto bJ
	}
	cM = w
bK:
	eW = m.G1
	if eW == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e6 = m.G1
	if e6 == 1 {
		j = c
		k = ab
		l = g
		n = K
		o = H
		p = x
		q = I
		r = d
		s = f
		t = E
		v = an
		u = 0
		goto a
	}
	F = ao
	goto D
bh:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 16
	er = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(by)))
	et = *(*int32)(unsafe.Add(a, uint32(by)+4))
	h1 = *(*float64)(unsafe.Add(a, uint32(by)+8))
	w = es
	cF = et
	W = h1
	goto bi
c:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = aq
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = w
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = ap
	*(*float64)(unsafe.Add(a, uint32(bB)+8)) = aH
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	ao = float64(0)
	goto b
bj:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	ac = eA
	goto bk
bl:
	bz = cF
	goto bm
bn:
	if bz == 0 {
		goto bM
	}
bN:
	cG = 0
	cH = base.B2i32(w&1 == cG)
	if cH == cG {
		goto bO
	}
	bA = cH
	goto bo
bM:
	eD = base.B2i32(w&3 == 0)
	if w&3 == 0 {
		cJ = eD
		goto bs
	}
	goto bN
bO:
	ao = base.F64_convert_i32_s(w >> 1)
	goto b
bp:
	m.StepsLeft = b - 1
	Fn4036(m, w, 16798879)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		ap = bA
		aH = W
		aq = 0
		goto c
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	eI = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = eI&31 - 4
	goto bu
bv:
	switch ad {
	case 0:
		goto bP
	case 1:
		ct = W
		goto bE
	default:
		dO = W
		goto bI
	case 6:
	case 11:
		cr = W
		goto bA
	}
	goto bw
bP:
	h2 = *(*float64)(unsafe.Add(a, uint32(w+12)))
	ao = h2
	goto b
bx:
	m.StepsLeft = b - 1
	h3 = Fn3300(m, w)
	a = m.M
	b = m.StepsLeft
	cK = 1
	eL = m.G1
	if eL == cK {
		ap = ad
		aH = W
		aq = cK
		goto c
	}
	cq = h3
	goto by
bz:
	ao = cq
	goto b
bB:
	m.StepsLeft = b - 1
	h4 = Fn6115(m, w)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		ap = ad
		aH = cr
		aq = 2
		goto c
	}
	cs = h4
	goto bC
bD:
	ao = cs
	goto b
bF:
	m.StepsLeft = b - 1
	Fn4036(m, w, 16798879)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		ap = ad
		aH = ct
		aq = 3
		goto c
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	cL = 4
	m.StepsLeft = b - 1
	eU = Fn6094(m, w, cL, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		ap = ad
		aH = dO
		aq = cL
		goto c
	}
	cM = eU
	goto bK
bL:
	h5 = *(*float64)(unsafe.Add(a, uint32(cM+12)))
	ao = h5
	goto b
E:
	cN = base.F64_ne(F, F)
	if cN != 0 {
		bC = cN
		goto m
	}
	cO = base.F64_eq(base.F64_abs(F), math.Float64frombits(uint64(0x7ff0000000000000)))
	if cO != 0 {
		aQ = cO
		y = F
		goto g
	}
	cP = base.F64_lt(F, float64(2.298874e+06))
	if cP != 0 {
		bC = cP
		goto m
	}
	cQ = base.B2i32(base.F64_gt(F, float64(2.426355e+06)) == 0)
	if base.F64_gt(F, float64(2.426355e+06)) == 0 {
		aQ = cQ
		y = F
		goto g
	}
	bC = cQ
m:
	bD = bC
	goto F
G:
	ar = 0
	e9 = m.G1
	if e9 == 2 {
		goto bQ
	}
	at = 16899092
	ae = ar
	cR = ar
	cS = ar
	bE = ar
bR:
	fj = m.G1
	if fj == 2 {
		goto bS
	}
	aM = ar
bT:
	fq = m.G1
	if fq == 0 {
		goto bU
	}
	bF = cR
	P = cS
bV:
	fu = m.G1
	if fu == 0 {
		goto bW
	}
	aN = bF
bX:
	fv = m.G1
	cU = 0
	if base.B2i32(fv == cU)|base.B2i32(aM == cU) != 0 {
		goto bY
	}
	aO = aN
bZ:
	fy = m.G1
	if fy == 0 {
		goto b0
	}
	aP = bE
b1:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(aM == 1) != 0 {
		goto b2
	}
	bG = ae
b3:
	fD = m.G1
	if fD == 0 {
		goto b4
	}
	bH = at
	bI = bG
	bJ = aO
b5:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(aM == 2) != 0 {
		goto b6
	}
n:
	fJ = m.G1
	if fJ == 0 {
		goto b7
	}
o:
	cX = 1
	fT = m.G1
	if fT == cX {
		j = c
		k = bD
		l = g
		n = K
		o = H
		p = x
		q = I
		r = d
		s = f
		t = E
		v = F
		u = cX
		goto a
	}
	goto H
bQ:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 20
	fd = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(as)))
	ff = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(as)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(as)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = fe
	ae = fi
	cR = ff
	cS = fg
	bE = fh
	goto bR
k:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = bO
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bK
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bN
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 20
	goto o
bS:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	aM = fp
	goto bT
bU:
	fr = m.G0
	cT = fr - 16
	m.G0 = cT
	m.StepsLeft = b - 1
	fs = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	bF = base.B2i32(ft&-3 == 0)
	P = cT
	goto bV
bW:
	if bF != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ae
	aN = P + 8
	goto bX
bY:
	m.StepsLeft = b - 1
	fw = Fn8830(m, aN)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		bK = at
		bL = ae
		bM = aN
		bN = bE
		bO = 0
		goto k
	}
	aO = fw
	goto bZ
b0:
	fz = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aP = fz
	goto b1
b2:
	m.StepsLeft = b - 1
	fB = Fn4000(m, 0, aO, aP, at, ae)
	a = m.M
	b = m.StepsLeft
	cV = 1
	fC = m.G1
	if fC == cV {
		bK = at
		bL = ae
		bM = aO
		bN = aP
		bO = cV
		goto k
	}
	bG = fB
	goto b3
b4:
	fE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bG
	fF = *(*int32)(unsafe.Add(a, _consts[6]))
	bH = fE
	bI = fF
	bJ = P + 12
	goto b5
b6:
	cW = 1
	m.StepsLeft = b - 1
	fH = Fn8712(m, bH, bI, cW, bJ)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == cW {
		bK = bH
		bL = bI
		bM = bJ
		bN = aP
		bO = 2
		goto k
	}
	goto n
b7:
	m.G0 = P + 16
	goto o
I:
	dP = F
	goto J
K:
	fW = *(*int32)(unsafe.Add(a, _consts[7]))
	aR = fW
	goto L
M:
	m.StepsLeft = b - 1
	fY = Fn6075(m, d, aR)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		j = c
		k = aR
		l = g
		n = K
		o = H
		p = x
		q = I
		r = d
		s = f
		t = E
		v = y
		u = 2
		goto a
	}
	aS = fY
	goto N
O:
	f1 = base.B2i32(aS&-3 == 0)
	if aS&-3 == 0 {
		dz = c
		dA = f1
		b0 = g
		b1 = K
		b2 = H
		b3 = x
		b4 = I
		b5 = d
		b6 = f
		b7 = E
		cu = y
		goto aO
	}
	aT = e + 76
	goto P
Q:
	m.StepsLeft = b - 1
	f3 = Fn353(m, d, aT)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		j = c
		k = aT
		l = g
		n = K
		o = H
		p = x
		q = I
		r = d
		s = f
		t = E
		v = y
		u = 3
		goto a
	}
	af = f3
	goto R
S:
	aU = aT
	goto T
V:
	m.StepsLeft = b - 1
	f8 = Fn5901(m, af)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		j = c
		k = aU
		l = g
		n = af
		o = H
		p = x
		q = I
		r = d
		s = f
		t = E
		v = y
		u = 4
		goto a
	}
	cZ = f8
	goto W
X:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	bP = base.B2i32(c0 == 0)
	A = c0
	goto Y
Z:
	if bP != 0 {
		goto p
	}
	if A&3 != 0 {
		goto p
	}
	gc = *(*int32)(unsafe.Add(a, uint32(A)))
	T = gc & 31
b8:
	c3 = T - 10
	switch c3 {
	case 0:
		ah = c3
		ai = T
		goto d
	default:
	case 5:
		goto b9
	case 11:
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 1
	gd = *(*int32)(unsafe.Add(a, _consts[8]))
	aV = gd
	ag = e + 48
	goto aa
b9:
	c5 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	c6 = base.B2i32(c5 != 1)
	if c5 != 1 {
		ah = c6
		ai = T
		goto d
	}
	av = c
	aw = c6
	Q = 1
	ax = T
	R = S
	X = y
	goto e
ca:
	c4 = base.B2i32(2 <= uint32(A))
	if 2 <= uint32(A) {
		ah = c4
		ai = T
		goto d
	}
	av = c
	aw = c4
	Q = 1
	ax = T
	R = S
	X = y
	goto e
p:
	c1 = base.I32_rotl(A, int32(31))
	if int32(1)<<(uint(c1)%32)&43 != 0 {
		goto cc
	}
	c2 = 0
cd:
	if c2 != 0 {
		goto cb
	}
	T = A&1 | 20
	goto b8
cc:
	c2 = base.B2i32(uint32(c1) <= 5)
	goto cd
ab:
	c7 = 1
	m.StepsLeft = b - 1
	gf = Fn8625(m, A, aV, c7, ag)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == c7 {
		j = c
		k = aV
		l = g
		n = A
		o = ag
		p = x
		q = S
		r = d
		s = f
		t = E
		v = y
		u = 5
		goto a
	}
	aW = gf
	goto ac
ad:
	c8 = base.B2i32(aW == 0)
	if aW == 0 {
		ah = c8
		ai = ag
		goto d
	}
	av = c
	aw = c8
	Q = 1
	ax = ag
	R = S
	X = y
	goto e
ae:
	h6 = *(*float64)(unsafe.Add(a, _consts[9]))
	bQ = base.F64_lt(h6, base.F64_convert_i32_u(c))
	if bQ != 0 {
		dB = bQ
		b8 = ah
		b9 = g
		ca = A
		cb = ai
		cc = x
		cd = S
		ce = d
		cf = f
		cg = E
		cv = y
		goto aU
	}
	c9 = bQ
	goto af
ag:
	gk = *(*int32)(unsafe.Add(a, _consts[7]))
	aX = gk
	ay = x
	aY = Q
	aZ = R
	goto ah
ai:
	m.StepsLeft = b - 1
	gm = Fn6075(m, ay, aX)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		j = aX
		k = ay
		l = g
		n = Q
		o = aY
		p = x
		q = R
		r = d
		s = f
		t = aZ
		v = X
		u = 6
		goto a
	}
	a0 = gm
	goto aj
ak:
	da = base.B2i32(a0&-3 == 0)
	if a0&-3 == 0 {
		dC = da
		dD = ay
		ch = g
		ci = Q
		cj = aY
		ck = x
		cl = R
		cm = d
		cn = f
		co = aZ
		cw = X
		goto a0
	}
	db = da
	goto al
an:
	a1 = e + 72
	aj = e + 68
	ak = e + 60
	N = e - -64
	goto ao
ap:
	m.StepsLeft = b - 1
	gs = Fn349(m, az, L, J, a1, aj, N, ak)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		j = a1
		k = az
		l = g
		n = aj
		o = i
		p = ak
		q = N
		r = d
		s = f
		t = L
		v = J
		u = 7
		goto a
	}
	a2 = gs
	goto aq
ar:
	gv = base.B2i32(a2 == 0)
	if a2 == 0 {
		dE = gv
		dF = az
		dG = g
		dH = aj
		dI = i
		dJ = ak
		dK = N
		dL = d
		dM = f
		dN = L
		dQ = J
		goto a6
	}
	gw = *(*int32)(unsafe.Add(a, uint32(e)+64))
	gx = *(*int32)(unsafe.Add(a, uint32(e)+72))
	B = gx
	al = gw
	goto as
at:
	bR = 0
	gz = m.G1
	if gz == 2 {
		goto ce
	}
	bS = g
	bT = 36
	a3 = 17201076
	df = bR
	dg = bR
cf:
	gJ = m.G1
	if gJ == 2 {
		goto cg
	}
	dh = bR
ch:
	gQ = m.G1
	if gQ == 0 {
		goto ci
	}
	bV = df
	bW = dg
cj:
	gV = m.G1
	dj = 0
	if base.B2i32(gV == dj)|base.B2i32(dh == dj) != 0 {
		goto ck
	}
	dk = a3
cl:
	gY = m.G1
	if gY == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g8 = m.G1
	if g8 == 1 {
		j = B
		k = al
		l = g
		n = aj
		o = i
		p = ak
		q = N
		r = d
		s = f
		t = L
		v = J
		u = 8
		goto a
	}
	C = dl
	goto au
ce:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 20
	gD = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(aA)))
	gF = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	bS = gE
	bT = gF
	a3 = gG
	df = gI
	dg = gH
	goto cf
cn:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = 0
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bS
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = bV
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 20
	dl = 0
	goto q
cg:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	dh = gP
	goto ch
ci:
	gR = m.G0
	bU = gR - 16
	m.G0 = bU
	di = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = di
	gS = *(*int32)(unsafe.Add(a, uint32(di+28)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS+12)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT+328)))
	bV = gU
	bW = bU
	goto cj
ck:
	m.StepsLeft = b - 1
	gW = Fn4474(m, bV, bS, bT, a3)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		goto cn
	}
	dk = gW
	goto cl
cm:
	m.G0 = bW + 16
	dl = dk
	goto q
av:
	dm = C + 20
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if ha&1 == 0 {
		goto co
	}
	bX = dm
cp:
	if B == 0 {
		U = B
		goto f
	}
	if B&3 != 0 {
		U = B
		goto f
	}
	hc = *(*int32)(unsafe.Add(a, uint32(B)))
	if hc&31 != 15 {
		U = B
		goto f
	}
	hd = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if hd != 3 {
		U = B
		goto f
	}
	he = *(*int32)(unsafe.Add(a, uint32(B+12)))
	U = he
f:
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = U
	aC = U
	am = base.B2i32(U == 0)
	O = bX
	goto aw
co:
	hb = *(*int32)(unsafe.Add(a, uint32(dm)))
	bX = hb
	goto cp
ax:
	if am != 0 {
		goto h
	}
	if aC&3 != 0 {
		goto h
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4467(m, C, aC)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		j = aC
		k = al
		l = am
		n = O
		o = i
		p = C
		q = N
		r = d
		s = f
		t = L
		v = J
		u = 9
		goto a
	}
	goto h
aA:
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	*(*float32)(unsafe.Add(a, uint32(O)+12)) = base.F32_demote_f64(J)
	bY = base.B2i32(i == 0)
	goto aB
aC:
	if bY != 0 {
		goto r
	}
	if i&3 != 0 {
		goto r
	}
	hk = *(*int32)(unsafe.Add(a, uint32(i)))
	V = al
	dq = hk & 31
cq:
	dr = dq - 10
	switch dr {
	case 0:
		aD = dr
		aE = V
		goto j
	default:
		dv = V
	case 5:
		goto cr
	case 11:
		goto cs
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	hl = *(*int32)(unsafe.Add(a, _consts[8]))
	a4 = hl
	a5 = dv
	goto aD
cr:
	dt = *(*int32)(unsafe.Add(a, uint32(i+12)))
	du = base.B2i32(dt != 1)
	if dt != 1 {
		aD = du
		aE = V
		goto j
	}
	a7 = du
	a8 = V
	aF = C
	goto i
cs:
	ds = base.B2i32(2 <= uint32(i))
	if 2 <= uint32(i) {
		aD = ds
		aE = V
		goto j
	}
	a7 = ds
	a8 = V
	aF = C
	goto i
r:
	dn = base.I32_rotl(i, int32(31))
	bZ = base.B2i32(5 < uint32(dn))
	do = 1
	if do<<(uint(dn)%32)&43 != 0 {
		goto cu
	}
	dp = do
cv:
	if dp == 0 {
		dv = bZ
		goto ct
	}
	V = bZ
	dq = i&1 | 20
	goto cq
cu:
	dp = bZ
	goto cv
aE:
	dw = 1
	m.StepsLeft = b - 1
	hn = Fn8625(m, i, a4, dw, e)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == dw {
		j = a4
		k = a5
		l = am
		n = O
		o = i
		p = C
		q = N
		r = d
		s = f
		t = L
		v = J
		u = 10
		goto a
	}
	a6 = hn
	goto aF
aG:
	dx = hp
	goto aH
aI:
	m.StepsLeft = b - 1
	hr = Fn285(m, C, i)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		j = aD
		k = aE
		l = am
		n = O
		o = i
		p = C
		q = N
		r = d
		s = f
		t = L
		v = J
		u = 11
		goto a
	}
	dy = hr
	goto aJ
aK:
	m.G0 = e + 80
	m.StepsLeft = b
	return aF
aL:
	m.StepsLeft = b - 1
	Fn8601(m, aG, 0, 3)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		j = aG
		k = a9
		l = ba
		n = bb
		o = bc
		p = bd
		q = be
		r = bf
		s = bg
		t = bh
		v = bo
		u = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 16781414
	hy = *(*int32)(unsafe.Add(a, _consts[4]))
	bi = hy
	bj = e + 16
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3993(m, bi, 16970428, bj)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		j = bi
		k = bj
		l = b0
		n = b1
		o = b2
		p = b3
		q = b4
		r = b5
		s = b6
		t = b7
		v = cu
		u = 13
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	hD = *(*int32)(unsafe.Add(a, _consts[10]))
	bk = hD
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3993(m, bk, 16840995, 0)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		j = bk
		k = b8
		l = b9
		n = ca
		o = cb
		p = cc
		q = cd
		r = ce
		s = cf
		t = cg
		v = cv
		u = 14
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 16832027
	hI = *(*int32)(unsafe.Add(a, _consts[4]))
	bl = hI
	bm = e + 32
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn3993(m, bl, 16970428, bm)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		j = bl
		k = bm
		l = ch
		n = ci
		o = cj
		p = ck
		q = cl
		r = cm
		s = cn
		t = co
		v = cw
		u = 15
		goto a
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	hN = *(*int32)(unsafe.Add(a, _consts[10]))
	cp = hN
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn3993(m, cp, 16871209, 0)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		j = cp
		k = dF
		l = dG
		n = dH
		o = dI
		p = dJ
		q = dK
		r = dL
		s = dM
		t = dN
		v = dQ
		u = 16
		goto a
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn381(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cX, cY, cZ, c0, c1, z, c2, c3, c4, c5, c6, c7, c8, l, H int32
	var bP, bQ, e, bR, c, c9, da, db, dc, dd, de, df, d, dg, dh, bS int32
	var a4, r, di, dj, a5, bT, A, ak, bU, dk, al, am, dl, bV, dm, dn int32
	var an, do, bW, dp, ao, Q, dq, bX, dr, ds, bY, dt, a6, du, I, dv int32
	var bZ, dw, dx, R, dy, dz, ap, dA, dB, dC, aq, dD, b0, n, b1, b2 int32
	var dE, dF, a7, b3, B, ar, b4, dG, as, at, dH, dI, dJ, au, dK, b5 int32
	var dL, av, S, dM, b6, dN, dO, dP, a8, dQ, u, dR, b7, dS, dT, p int32
	var dU, dV, aw, dW, dX, dY, ax, dZ, d0, b8, b9, ca, a9, ba, d1, d2 int32
	var d3, q, T, J, d4, d5, v, cb, cc, cd, ce, U, bb, bc, d6, ay int32
	var V, az, d7, d8, d9, C, ea, eb, cf, W, X, aA, ec, cg, bd, ch int32
	var be, ed, ci, ee, aB, ef, bf, aC, aD, aE, aF, eg, eh, aG, ei, ej int32
	var ek, K, aH, Y, Z, aa, el, aI, em, cj, en, eo, ck, cl, cm, aJ int32
	var D, o, ep, eq, aK, w, er, es, et, bg, eu, cn, bh, co, cp, ev int32
	var ab, aL, ew, cq, ex, ey, ez, bi, eA, aM, eB, cr, eC, eD, s, eE int32
	var E, eF, cs, eG, aN, eH, ct, eI, eJ, aO, eK, cu, bj, eL, ac, eM int32
	var eN, eO, eP, eQ, ad, eR, eS, eT, eU, eV, ae, L, cv, cw, bk, eW int32
	var eX, eY, eZ, e0, e1, e2, aP, e3, e4, cx, e5, e6, bl, x, e7, aQ int32
	var e8, cy, e9, fa, aR, fb, fc, aS, fd, fe, cz, ff, bm, fg, fh, fi int32
	var bn, bo, bp, fj, cA, fk, fl, fm, bq, br, bs, bt, bu, fn, fo, fp int32
	var fq, fr, fs, af, ft, fu, fv, fw, aT, N, aU, fx, fy, cB, cC, bv int32
	var cD, fz, cE, cF, aV, bw, bx, by, bz, fA, cG, cH, cI, bA, aW, fB int32
	var ag, fC, fD, fE, fF, fG, ah, fH, fI, fJ, fK, fL, ai, O, cJ, cK int32
	var bB, fM, fN, fO, fP, fQ, fR, fS, aX, fT, fU, cL, fV, fW, bC, y int32
	var fX, aY, fY, cM, fZ, f0, aZ, f1, f2, a0, f3, f4, cN, f5, bD, f6 int32
	var f7, f8, bE, bF, bG, f9, cO, ga, gb, gc, bH, bI, bJ, bK, bL, gd int32
	var ge, gf, gg, gh, gi, aj, gj, gk, gl, gm, gn, bM, bN, gp, cP, cQ int32
	var cR, t, gq, f, g, h, i, j, k, gr, gs, gt, gu, gv, gw, F int32
	var gx, gy, gz int32
	var gA, cS, P, a1, a2, cT, a3, cU, cV, bO float64
	var cW int64
	_, _ = fk, ga
	G = 0
	cX = m.G1
	if cX == 2 {
		goto u
	}
	l = l0
	H = l1
	bP = G
	bQ = G
	e = G
	bR = G
	c = G
v:
	c9 = m.G1
	if c9 == 2 {
		goto w
	}
	d = G
x:
	dg = m.G1
	if dg == 0 {
		goto y
	}
	a4 = bP
	r = bR
z:
	di = m.G1
	if di == 0 {
		goto A
	}
	al = a4
	am = bQ
B:
	dl = m.G1
	bV = 0
	if base.B2i32(dl == bV)|base.B2i32(d == bV) != 0 {
		goto C
	}
	an = al
D:
	do = m.G1
	if do == 0 {
		goto E
	}
	ao = an
	Q = am
F:
	dq = m.G1
	if Q != 0 {
		goto G
	}
	bX = 1
H:
	if bX != 0 {
		goto I
	}
	I = Q
J:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	R = l
L:
	dy = m.G1
	if dy == 0 {
		goto M
	}
	ap = ao
N:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
	aq = ap
P:
	dD = m.G1
	if aq != 0 {
		goto Q
	}
	b0 = 1
R:
	if b0 == 0 {
		q = R
		T = aq
		J = I
		goto c
	}
	n = R
	b1 = aq
	b2 = I
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = m.G1
	if dE == 0 {
		goto T
	}
	as = b1
	at = b2
U:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	au = as
W:
	dK = m.G1
	if dK == 0 {
		goto X
	}
	av = au
	S = at
Y:
	dM = m.G1
	if S != 0 {
		goto Z
	}
	b6 = 1
aa:
	if b6 != 0 {
		goto ab
	}
	u = S
ac:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
	p = n
ae:
	dU = m.G1
	if dU == 0 {
		goto af
	}
	aw = av
ag:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
	ax = aw
ai:
	dZ = m.G1
	if dZ == 0 {
		goto aj
	}
	ba = ax
ak:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 8) != 0 {
		goto al
	}
am:
	d3 = m.G1
	if d3 == 0 {
		goto an
	}
	q = p
	T = ba
	J = u
c:
	d4 = m.G1
	if d4 == 0 {
		goto ao
	}
	U = q
	bb = T
	bc = J
i:
	d6 = m.G1
	if d6 == 0 {
		goto ap
	}
	ay = bb
	V = bc
	az = e
aq:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(d == 9) != 0 {
		goto ar
	}
	C = ay
as:
	ea = m.G1
	if ea == 0 {
		goto at
	}
	W = U
	X = az
	aA = c
au:
	ec = m.G1
	if ec == 0 {
		goto av
	}
	be = C
aw:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 10) != 0 {
		goto ax
	}
ay:
	aB = be
d:
	ef = m.G1
	if ef == 0 {
		goto az
	}
	bf = W
	aC = aB
	aD = V
	aE = X
	aF = aA
j:
	eg = m.G1
	if eg == 0 {
		goto aA
	}
	aG = bf
aB:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(d == 11) != 0 {
		goto aC
	}
aD:
	ek = m.G1
	if ek == 0 {
		goto aE
	}
	K = aG
	aH = aC
	Y = aD
	Z = aE
	aa = aF
e:
	el = m.G1
	if el == 0 {
		goto aF
	}
	aI = aH
aG:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(d == 12) != 0 {
		goto aH
	}
	ck = K
aI:
	cl = aI
	cm = Y
	aJ = Z
	D = aa
	o = ck
aJ:
	ep = m.G1
	if ep == 0 {
		goto aK
	}
	aK = cl
	w = cm
aL:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(d == 13) != 0 {
		goto aM
	}
	bg = aK
aN:
	eu = m.G1
	if eu == 0 {
		goto aO
	}
	ab = bg
	aL = aJ
aP:
	ew = m.G1
	if ab != 0 {
		goto aQ
	}
	cq = 1
aR:
	if cq != 0 {
		goto aS
	}
	aM = ab
aT:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 15) != 0 {
		goto aU
	}
	s = aM
aV:
	eE = m.G1
	if eE != 0 {
		goto aW
	}
	E = base.B2i32(o&s&1 == 0)
aX:
	eF = m.G1
	if eF == 0 {
		goto aY
	}
	aN = o
aZ:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(d == 16) != 0 {
		goto a0
	}
	aO = aN
a1:
	eK = m.G1
	if aO != 0 {
		goto a2
	}
	cu = 1
a3:
	if cu == 0 {
		aT = aO
		N = s
		aU = E
		goto f
	}
	bj = aO
a4:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(d == 17) != 0 {
		goto a5
	}
a6:
	aT = bj
	N = s
	aU = E
f:
	fx = m.G1
	if fx == 0 {
		goto a7
	}
	cB = aT
a8:
	cC = cB
	bv = N
	cD = aU
a9:
	fz = m.G1
	if fz == 0 {
		goto ba
	}
	aV = cC
	bw = bv
	bx = w
	by = cD
	bz = D
k:
	fA = m.G1
	if fA == 0 {
		goto bb
	}
	bA = aV
	aW = bx
bc:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(d == 18) != 0 {
		goto bd
	}
be:
	gn = m.G1
	if gn == 0 {
		t = aW
		goto b
	}
	bM = bA
	bN = aW
l:
	gp = m.G1
	if gp == 0 {
		goto bf
	}
	cR = bN
bg:
	t = cR
b:
	gq = m.G1
	if gq == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 28
	c1 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	l = c2
	H = c8
	bP = c3
	bQ = c4
	e = c5
	bR = c6
	c = c7
	goto v
a:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = k
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = j
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 28
	m.StepsLeft = b
	return 0
w:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	d = df
	goto x
y:
	dh = m.G0
	bS = dh - 32
	m.G0 = bS
	a4 = base.B2i32(l == 0)
	r = bS
	goto z
A:
	if a4 != 0 {
		goto m
	}
	if l&3 != 0 {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	A = dj & 31
bi:
	ak = A - 4
	switch ak {
	case 0:
		aV = l
		bw = ak
		bx = A
		by = e
		bz = c
		goto k
	case 1:
		U = l
		bb = ak
		bc = A
		goto i
	default:
		bU = A
	case 11:
		q = l
		T = ak
		J = A
		goto c
	case 17:
		bM = l
		bN = A
		goto l
	}
bj:
	dk = *(*int32)(unsafe.Add(a, _consts[7]))
	al = dk
	am = bU
	goto B
m:
	a5 = base.I32_rotl(l, int32(31))
	if int32(1)<<(uint(a5)%32)&43 != 0 {
		goto bk
	}
	bT = 0
bl:
	if bT != 0 {
		bU = a5
		goto bj
	}
	A = l&1 | 20
	goto bi
bk:
	bT = base.B2i32(uint32(a5) <= 5)
	goto bl
C:
	m.StepsLeft = b - 1
	dm = Fn6075(m, l, al)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		f = l
		g = al
		h = am
		i = e
		j = c
		k = 0
		goto a
	}
	an = dm
	goto D
E:
	bW = base.B2i32(an == 0)
	if an == 0 {
		bf = l
		aC = bW
		aD = am
		aE = e
		aF = c
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = bW
	Q = dp
	goto F
G:
	bX = dq
	goto H
I:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 1) != 0 {
		goto bm
	}
	a6 = Q
bn:
	du = m.G1
	if du == 0 {
		goto bo
	}
bp:
	I = a6
	goto J
bm:
	m.StepsLeft = b - 1
	ds = Fn7939(m, 16832083, 4)
	a = m.M
	b = m.StepsLeft
	bY = 1
	dt = m.G1
	if dt == bY {
		f = l
		g = ao
		h = Q
		i = e
		j = c
		k = bY
		goto a
	}
	a6 = ds
	goto bn
bo:
	*(*int32)(unsafe.Add(a, _consts[11])) = a6
	goto bp
K:
	bZ = 0
	m.StepsLeft = b - 1
	dw = Fn8625(m, l, I, bZ, bZ)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		f = l
		g = ao
		h = I
		i = e
		j = c
		k = 2
		goto a
	}
	R = dw
	goto L
M:
	dz = *(*int32)(unsafe.Add(a, _consts[12]))
	ap = dz
	goto N
O:
	m.StepsLeft = b - 1
	dB = Fn6075(m, R, ap)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		f = R
		g = ap
		h = I
		i = e
		j = c
		k = 3
		goto a
	}
	aq = dB
	goto P
Q:
	b0 = dD
	goto R
T:
	if n == 0 {
		goto n
	}
	if n&3 != 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	B = dF & 31
bq:
	ar = B - 4
	switch ar {
	case 0:
		aV = n
		bw = ar
		bx = B
		by = e
		bz = c
		goto k
	case 1:
		U = n
		bb = ar
		bc = B
		goto i
	default:
		b4 = B
	case 11:
		q = n
		T = ar
		J = B
		goto c
	case 17:
		bM = n
		bN = B
		goto l
	}
br:
	dG = *(*int32)(unsafe.Add(a, _consts[7]))
	as = dG
	at = b4
	goto U
n:
	a7 = base.I32_rotl(n, int32(31))
	if int32(1)<<(uint(a7)%32)&43 != 0 {
		goto bs
	}
	b3 = 0
bt:
	if b3 != 0 {
		b4 = a7
		goto br
	}
	B = n&1 | 20
	goto bq
bs:
	b3 = base.B2i32(uint32(a7) <= 5)
	goto bt
V:
	m.StepsLeft = b - 1
	dI = Fn6075(m, n, as)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		f = n
		g = as
		h = at
		i = e
		j = c
		k = 4
		goto a
	}
	au = dI
	goto W
X:
	b5 = base.B2i32(au == 0)
	if au == 0 {
		bf = n
		aC = b5
		aD = at
		aE = e
		aF = c
		goto j
	}
	dL = *(*int32)(unsafe.Add(a, _consts[11]))
	av = b5
	S = dL
	goto Y
Z:
	b6 = dM
	goto aa
ab:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 5) != 0 {
		goto bu
	}
	a8 = S
bv:
	dQ = m.G1
	if dQ == 0 {
		goto bw
	}
bx:
	u = a8
	goto ac
bu:
	m.StepsLeft = b - 1
	dO = Fn7939(m, 16832083, 4)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		f = n
		g = av
		h = S
		i = e
		j = c
		k = 5
		goto a
	}
	a8 = dO
	goto bv
bw:
	*(*int32)(unsafe.Add(a, _consts[11])) = a8
	goto bx
ad:
	b7 = 0
	m.StepsLeft = b - 1
	dS = Fn8625(m, n, u, b7, b7)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		f = n
		g = av
		h = u
		i = e
		j = c
		k = 6
		goto a
	}
	p = dS
	goto ae
af:
	dV = *(*int32)(unsafe.Add(a, _consts[12]))
	aw = dV
	goto ag
ah:
	m.StepsLeft = b - 1
	dX = Fn6075(m, p, aw)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		f = p
		g = aw
		h = u
		i = e
		j = c
		k = 7
		goto a
	}
	ax = dX
	goto ai
aj:
	if ax != 0 {
		q = p
		T = ax
		J = u
		goto c
	}
	d0 = base.B2i32(p == 0)
	if p == 0 {
		a9 = d0
		goto o
	}
	b8 = p & 3
	if b8 != 0 {
		a9 = b8
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	ca = base.B2i32(b9&31 == 15)
	if b9&31 == 15 {
		n = p
		b1 = ca
		b2 = u
		goto S
	}
	a9 = ca
o:
	ba = a9
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3996(m, p, 15)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		f = p
		g = ba
		h = u
		i = e
		j = c
		k = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	d5 = base.B2i32(q&1 == 0)
	if q&1 == 0 {
		K = q
		aH = d5
		Y = J
		Z = e
		aa = c
		goto e
	}
	v = q >> 1
	if v < 0 {
		goto by
	}
	cc = base.B2i32(12426 < uint32(v))
	if 12426 < uint32(v) {
		K = q
		aH = cc
		Y = v
		Z = e
		aa = c
		goto e
	}
	cd = cc
bz:
	ce = 1
	cl = cd
	cm = v
	aJ = e
	D = c
	o = int32(uint32(q)>>(uint(ce)%32))*172800 | ce
	goto aJ
by:
	cb = base.B2i32(4294954869 < uint32(v))
	if 4294954869 < uint32(v) {
		cd = cb
		goto bz
	}
	K = q
	aH = cb
	Y = v
	Z = e
	aa = c
	goto e
ap:
	ay = r + 28
	V = 0
	az = r + 24
	goto aq
ar:
	m.StepsLeft = b - 1
	d8 = Fn416(m, U, ay, az)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = U
		g = ay
		h = V
		i = az
		j = c
		k = 9
		goto a
	}
	C = d8
	goto as
at:
	eb = *(*int32)(unsafe.Add(a, uint32(r)+28))
	cf = C >> 1
	W = C & base.B2i32(uint32(cf+86400) < 172801)
	X = cf
	aA = base.B2i32(eb == 0)
	goto au
av:
	if aA != 0 {
		aB = C
		goto d
	}
	if W == 0 {
		aB = C
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if C&1 != 0 {
		goto bA
	}
	bd = 0
bB:
	ch = base.B2i32(cg == bd)
	if cg == bd {
		aB = ch
		goto d
	}
	be = ch
	goto aw
bA:
	bd = X
	goto bB
ax:
	ci = 1
	m.StepsLeft = b - 1
	Fn4004(m, ci, 16843777, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == ci {
		f = W
		g = be
		h = V
		i = X
		j = aA
		k = 10
		goto a
	}
	goto ay
az:
	if W == 0 {
		t = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X
	t = 1
	goto b
aA:
	eh = *(*int32)(unsafe.Add(a, _consts[4]))
	aG = eh
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3993(m, aG, 16908172, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		f = aG
		g = aC
		h = aD
		i = aE
		j = aF
		k = 11
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 172801
	aI = r + 16
	goto aG
aH:
	cj = 1
	m.StepsLeft = b - 1
	en = Fn8625(m, K, 42, cj, aI)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == cj {
		f = K
		g = aI
		h = Y
		i = Z
		j = aa
		k = 12
		goto a
	}
	ck = en
	goto aI
aK:
	eq = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = eq
	w = 0
	goto aL
aM:
	m.StepsLeft = b - 1
	es = Fn6075(m, o, aK)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		f = o
		g = aK
		h = w
		i = aJ
		j = D
		k = 13
		goto a
	}
	bg = es
	goto aN
aO:
	if bg == 0 {
		goto bC
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o+12)))
	bh = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if cn&1 != 0 {
		goto bD
	}
	cp = bh
bE:
	ev = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = ev
	aL = cp
	goto aP
bC:
	aT = o
	N = o
	aU = aJ
	goto f
bD:
	co = base.B2i32(bh == 3)
	if bh == 3 {
		cC = o
		bv = cn
		cD = co
		goto a9
	}
	cp = co
	goto bE
aQ:
	cq = ew
	goto aR
aS:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(d == 14) != 0 {
		goto bF
	}
	bi = ab
bG:
	eA = m.G1
	if eA == 0 {
		goto bH
	}
bI:
	aM = bi
	goto aT
bF:
	m.StepsLeft = b - 1
	ey = Fn7939(m, 16892270, 5)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		f = o
		g = ab
		h = w
		i = aL
		j = D
		k = 14
		goto a
	}
	bi = ey
	goto bG
bH:
	*(*int32)(unsafe.Add(a, _consts[13])) = bi
	goto bI
aU:
	cr = 0
	m.StepsLeft = b - 1
	eC = Fn8625(m, o, aM, cr, cr)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		f = o
		g = aM
		h = w
		i = aL
		j = D
		k = 15
		goto a
	}
	s = eC
	goto aV
aW:
	E = aL
	goto aX
aY:
	if E != 0 {
		*(*int32)(unsafe.Add(a, uint32(r))) = o
		eG = *(*int32)(unsafe.Add(a, _consts[8]))
		aN = eG
		goto aZ
	}
	cs = base.B2i32(2 <= uint32(o^s))
	if 2 <= uint32(o^s) {
		bj = cs
		goto a4
	}
	aT = cs
	N = s
	aU = E
	goto f
a0:
	ct = 1
	m.StepsLeft = b - 1
	eI = Fn8625(m, s, aN, ct, r)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == ct {
		f = aN
		g = s
		h = w
		i = E
		j = D
		k = 16
		goto a
	}
	aO = eI
	goto a1
a2:
	cu = eK
	goto a3
a5:
	ac = 0
	eM = m.G1
	if eM == 2 {
		goto bJ
	}
	ae = 16899117
	L = ac
	cv = ac
	cw = ac
	bk = ac
bK:
	eW = m.G1
	if eW == 2 {
		goto bL
	}
	aP = ac
bM:
	e3 = m.G1
	if e3 == 0 {
		goto bN
	}
	bl = cv
	x = cw
bO:
	e7 = m.G1
	if e7 == 0 {
		goto bP
	}
	aQ = bl
bQ:
	e8 = m.G1
	cy = 0
	if base.B2i32(e8 == cy)|base.B2i32(aP == cy) != 0 {
		goto bR
	}
	aR = aQ
bS:
	fb = m.G1
	if fb == 0 {
		goto bT
	}
	aS = bk
bU:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(aP == 1) != 0 {
		goto bV
	}
	bm = L
bW:
	fg = m.G1
	if fg == 0 {
		goto bX
	}
	bn = ae
	bo = bm
	bp = aR
bY:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(aP == 2) != 0 {
		goto bZ
	}
p:
	fm = m.G1
	if fm == 0 {
		goto b0
	}
q:
	fw = m.G1
	if fw == 1 {
		f = bj
		g = s
		h = w
		i = E
		j = D
		k = 17
		goto a
	}
	goto a6
bJ:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 20
	eQ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(ad)))
	eS = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = eR
	L = eV
	cv = eS
	cw = eT
	bk = eU
	goto bK
g:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = bu
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bq
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bt
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 20
	goto q
bL:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	aP = e2
	goto bM
bN:
	e4 = m.G0
	cx = e4 - 16
	m.G0 = cx
	m.StepsLeft = b - 1
	e5 = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bl = base.B2i32(e6&-3 == 0)
	x = cx
	goto bO
bP:
	if bl != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = L
	aQ = x + 8
	goto bQ
bR:
	m.StepsLeft = b - 1
	e9 = Fn8830(m, aQ)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		bq = ae
		br = L
		bs = aQ
		bt = bk
		bu = 0
		goto g
	}
	aR = e9
	goto bS
bT:
	fc = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aS = fc
	goto bU
bV:
	m.StepsLeft = b - 1
	fe = Fn4000(m, 0, aR, aS, ae, L)
	a = m.M
	b = m.StepsLeft
	cz = 1
	ff = m.G1
	if ff == cz {
		bq = ae
		br = L
		bs = aR
		bt = aS
		bu = cz
		goto g
	}
	bm = fe
	goto bW
bX:
	fh = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bm
	fi = *(*int32)(unsafe.Add(a, _consts[6]))
	bn = fh
	bo = fi
	bp = x + 12
	goto bY
bZ:
	cA = 1
	m.StepsLeft = b - 1
	fk = Fn8712(m, bn, bo, cA, bp)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == cA {
		bq = bn
		br = bo
		bs = bp
		bt = aS
		bu = 2
		goto g
	}
	goto p
b0:
	m.G0 = x + 16
	goto q
a7:
	fy = base.B2i32(N&1 == 0)
	if N&1 == 0 {
		t = w
		goto b
	}
	cB = fy
	goto a8
ba:
	cE = 1
	cF = bv >> (uint(cE) % 32)
	if !(uint32(cF-86401) < 4294794495) {
		*(*int32)(unsafe.Add(a, uint32(H))) = cF
		t = cE
		goto b
	}
	t = 0
	goto b
bb:
	gA = *(*float64)(unsafe.Add(a, uint32(aV+12)))
	cS = float64(86400)
	P = base.F64_mul(gA, cS)
	if base.F64_gt(base.F64_abs(P), cS) != 0 {
		goto b1
	}
	cW = base.I64_reinterpret_f64(P)
	cG = base.I32_wrap_i64(int64(uint64(cW)>>52)) & 2047
	if uint32(cG) <= 1074 {
		goto b2
	}
	cV = P
b3:
	bO = cV
b4:
	*(*int32)(unsafe.Add(a, uint32(H))) = base.I32_trunc_sat_f64_s(bO)
	cH = 1
	cI = base.F64_eq(P, base.F64_trunc(bO))
	if cI != 0 {
		t = cH
		goto b
	}
	bA = cI
	aW = cH
	goto bc
b1:
	t = 0
	goto b
b2:
	if uint32(cG) <= 1021 {
		goto b5
	}
	a1 = base.F64_abs(P)
	a2 = base.F64_sub(base.F64_add(base.F64_add(a1, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), a1)
	if base.F64_gt(a2, float64(0.5)) != 0 {
		goto b6
	}
	cT = base.F64_add(a1, a2)
	if base.F64_le(a2, float64(-0.5)) == 0 {
		a3 = cT
		goto r
	}
	a3 = base.F64_add(cT, float64(1))
r:
	if cW < 0 {
		goto b7
	}
	cU = a3
b8:
	cV = cU
	goto b3
b5:
	bO = base.F64_mul(P, float64(0))
	goto b4
b6:
	a3 = base.F64_add(base.F64_add(a1, a2), float64(-1))
	goto r
b7:
	cU = base.F64_neg(a3)
	goto b8
bd:
	ag = 0
	fC = m.G1
	if fC == 2 {
		goto b9
	}
	ai = 16899117
	O = ag
	cJ = ag
	cK = ag
	bB = ag
ca:
	fM = m.G1
	if fM == 2 {
		goto cb
	}
	aX = ag
cc:
	fT = m.G1
	if fT == 0 {
		goto cd
	}
	bC = cJ
	y = cK
ce:
	fX = m.G1
	if fX == 0 {
		goto cf
	}
	aY = bC
cg:
	fY = m.G1
	cM = 0
	if base.B2i32(fY == cM)|base.B2i32(aX == cM) != 0 {
		goto ch
	}
	aZ = aY
ci:
	f1 = m.G1
	if f1 == 0 {
		goto cj
	}
	a0 = bB
ck:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(aX == 1) != 0 {
		goto cl
	}
	bD = O
cm:
	f6 = m.G1
	if f6 == 0 {
		goto cn
	}
	bE = ai
	bF = bD
	bG = aZ
co:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(aX == 2) != 0 {
		goto cp
	}
s:
	gc = m.G1
	if gc == 0 {
		goto cq
	}
t:
	gm = m.G1
	if gm == 1 {
		f = bA
		g = bw
		h = aW
		i = by
		j = bz
		k = 18
		goto a
	}
	goto be
b9:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 20
	fG = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(ah)))
	fI = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = fH
	O = fL
	cJ = fI
	cK = fJ
	bB = fK
	goto ca
h:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = bL
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bH
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = bK
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 20
	goto t
cb:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	aX = fS
	goto cc
cd:
	fU = m.G0
	cL = fU - 16
	m.G0 = cL
	m.StepsLeft = b - 1
	fV = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	bC = base.B2i32(fW&-3 == 0)
	y = cL
	goto ce
cf:
	if bC != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = O
	aY = y + 8
	goto cg
ch:
	m.StepsLeft = b - 1
	fZ = Fn8830(m, aY)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		bH = ai
		bI = O
		bJ = aY
		bK = bB
		bL = 0
		goto h
	}
	aZ = fZ
	goto ci
cj:
	f2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a0 = f2
	goto ck
cl:
	m.StepsLeft = b - 1
	f4 = Fn4000(m, 0, aZ, a0, ai, O)
	a = m.M
	b = m.StepsLeft
	cN = 1
	f5 = m.G1
	if f5 == cN {
		bH = ai
		bI = O
		bJ = aZ
		bK = a0
		bL = cN
		goto h
	}
	bD = f4
	goto cm
cn:
	f7 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bD
	f8 = *(*int32)(unsafe.Add(a, _consts[6]))
	bE = f7
	bF = f8
	bG = y + 12
	goto co
cp:
	cO = 1
	m.StepsLeft = b - 1
	ga = Fn8712(m, bE, bF, cO, bG)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == cO {
		bH = bE
		bI = bF
		bJ = bG
		bK = a0
		bL = 2
		goto h
	}
	goto s
cq:
	m.G0 = y + 16
	goto t
bf:
	cP = 1
	cQ = bM >> (uint(cP) % 32)
	if !(uint32(cQ-2) < 4294967293) {
		*(*int32)(unsafe.Add(a, uint32(H))) = cQ * 86400
		cR = cP
		goto bg
	}
	t = 0
	goto b
bh:
	m.G0 = r + 32
	m.StepsLeft = b
	return t
}
func Fn634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var an, ao, ap, aq, ar, as, at, au, aY, c, F, av, aw, d, ax, ay int32
	var e, az, f, aA, aB, g, h, aC, i, j, aD, k, l, aE, n, o int32
	var aF, G, H, aG, aH, p, b, aZ, q, a0, I, aI, r, aJ, s, aK int32
	var t, aL, u, v, w, x, y, z, A, B, C, D, E, aM, aN, a1 int32
	var aO, J, aP, K, aQ, L, aR, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aS, aa, aT, ab, aU, ac, aV, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, aW, aX int32
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = 7
	d = base.I32_rotl(aq+(aY+(c&(F^av)^av))-680876936, aw) + c
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = 12
	e = base.I32_rotl(at+av+((c^F)&d^F)-389564586, ay) + d
	az = 17
	f = base.I32_rotl(F+ax+(e&(d^c)^c)+606105819, az) + e
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = 22
	g = base.I32_rotl(c+aA+((d^e)&f^d)-1044525330, aB) + f
	h = base.I32_rotl(an+d+((f^e)&g^e)-176418897, aw) + g
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = base.I32_rotl(e+au+((g^f)&h^f)+1200080426, ay) + h
	j = base.I32_rotl(aC+f+(i&(g^h)^g)-1473231341, az) + i
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	k = base.I32_rotl(aD+g+((i^h)&j^h)-45705983, aB) + j
	l = base.I32_rotl(ao+h+((j^i)&k^i)+1770035416, aw) + k
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	n = base.I32_rotl(i+ar+((k^j)&l^j)-1958414417, ay) + l
	o = base.I32_rotl(aE+j+(n&(k^l)^k)-42063, az) + n
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	G = base.I32_rotl(aF+k+((n^l)&o^l)-1990404162, aB) + o
	H = base.I32_rotl(ap+l+((o^n)&G^n)+1804603682, aw) + G
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	p = base.I32_rotl(n+as+((G^o)&H^o)-40341101, ay) + H
	b = -1
	aZ = p ^ b
	q = base.I32_rotl(aH+o+(p&H|G&aZ)-1502002290, az) + p
	a0 = q ^ b
	I = base.I32_rotl(aG+G+(q&p|H&a0)+1236535329, aB) + q
	aI = 5
	r = base.I32_rotl(at+H+(I&p|q&aZ)-165796510, aI) + I
	aJ = 9
	s = base.I32_rotl(p+aC+(q&r|I&a0)-1069501632, aJ) + r
	aK = 14
	t = base.I32_rotl(q+aF+((s^r)&I^r)+643717713, aK) + s
	aL = 20
	u = base.I32_rotl(I+aq+((t^s)&r^s)-373897302, aL) + t
	v = base.I32_rotl(au+r+((u^t)&s^t)-701558691, aI) + u
	w = base.I32_rotl(s+aE+((u^v)&t^u)+38016083, aJ) + v
	x = base.I32_rotl(t+aG+((w^v)&u^v)-660478335, aK) + w
	y = base.I32_rotl(u+an+((x^w)&v^w)-405537848, aL) + x
	z = base.I32_rotl(ar+v+((y^x)&w^x)+568446438, aI) + y
	A = base.I32_rotl(w+aH+((y^z)&x^y)-1019803690, aJ) + z
	B = base.I32_rotl(x+aA+((A^z)&y^z)-187363961, aK) + A
	C = base.I32_rotl(y+ao+((B^A)&z^A)+1163531501, aL) + B
	D = base.I32_rotl(as+z+((C^B)&A^B)-1444681467, aI) + C
	E = base.I32_rotl(A+ax+((C^D)&B^C)-51403784, aJ) + D
	aM = base.I32_rotl(B+aD+((E^D)&C^D)+1735328473, aK) + E
	aN = base.I32_rotl(C+ap+((aM^E)&D^E)-1926607734, aL) + aM
	a1 = aN ^ aM
	aO = 4
	J = base.I32_rotl(au+D+(a1^E)-378558, aO) + aN
	aP = 11
	K = base.I32_rotl(E+ao+(J^a1)-2022574463, aP) + J
	aQ = 16
	L = base.I32_rotl(aM+aF+(K^(J^aN))+1839030562, aQ) + K
	aR = 23
	N = base.I32_rotl(aN+aH+(K^J^L)-35309556, aR) + L
	O = base.I32_rotl(at+J+(L^K^N)-1530992060, aO) + N
	P = base.I32_rotl(K+an+(N^L^O)+1272893353, aP) + O
	Q = base.I32_rotl(L+aD+(P^(N^O))-155497632, aQ) + P
	R = base.I32_rotl(N+aE+(P^O^Q)-1094730640, aR) + Q
	S = base.I32_rotl(as+O+(Q^P^R)+681279174, aO) + R
	T = base.I32_rotl(P+aq+(R^Q^S)-358537222, aP) + S
	U = base.I32_rotl(Q+aA+(T^(R^S))-722521979, aQ) + T
	V = base.I32_rotl(R+aC+(T^S^U)+76029189, aR) + U
	W = base.I32_rotl(ar+S+(U^T^V)-640364487, aO) + V
	X = base.I32_rotl(T+ap+(V^U^W)-421815835, aP) + W
	Y = base.I32_rotl(U+aG+(V^W^X)+530742520, aQ) + X
	Z = base.I32_rotl(V+ax+(X^W^Y)-995338651, aR) + Y
	aS = 6
	aa = base.I32_rotl(aq+W+(Z|(X^b)^Y)-198630844, aS) + Z
	aT = 10
	ab = base.I32_rotl(X+aD+(aa|(Y^b)^Z)+1126891415, aT) + aa
	aU = 15
	ac = base.I32_rotl(Y+aH+(ab|(Z^b)^aa)-1416354905, aU) + ab
	aV = 21
	ad = base.I32_rotl(Z+au+(ac|(aa^b)^ab)-57434055, aV) + ac
	ae = base.I32_rotl(ap+aa+(ad|(ab^b)^ac)+1700485571, aS) + ad
	af = base.I32_rotl(ab+aA+(ae|(ac^b)^ad)-1894986606, aT) + ae
	ag = base.I32_rotl(ac+aE+(af|(ad^b)^ae)-1051523, aU) + af
	ah = base.I32_rotl(ad+at+(ag|(ae^b)^af)-2054922799, aV) + ag
	ai = base.I32_rotl(ao+ae+(ah|(af^b)^ag)+1873313359, aS) + ah
	aj = base.I32_rotl(af+aG+(ai|(ag^b)^ah)-30611744, aT) + ai
	ak = base.I32_rotl(ag+aC+(aj|(ah^b)^ai)-1560198380, aU) + aj
	al = base.I32_rotl(ah+as+(ak|(ai^b)^aj)+1309151649, aV) + ak
	am = base.I32_rotl(an+ai+(al|(aj^b)^ak)-145523070, aS) + al
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am + aY
	aW = base.I32_rotl(aj+aF+(am|(ak^b)^al)-1120210379, aT) + am
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = av + aW
	aX = base.I32_rotl(ak+ax+(aW|(al^b)^am)+718787259, aU) + aW
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F + aX
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aX + c + base.I32_rotl(al+ar+(aX|(am^b)^aW)-343485551, aV)
	return
}
func Fn728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, hh, hi, hj, hk, hl, G, hm, hn, ho, hp, hq, hr, hs, ht, hu int32
	var hv, hw, hx, e, F, j, f, g, h, d, d7, d8, aH, aI, aJ, hy int32
	var hz, hA, hB, hC, hD, hE, p, hF, hG, bG, bH, c, hH, d9, ea, hI int32
	var eb, ec, cv, ag, ad, hJ, aK, ed, cw, cx, cy, hK, ee, hL, hM, ef int32
	var al, hN, eg, hO, aL, hP, hQ, k, E, hR, eh, hS, hT, hU, hV, hW int32
	var cz, hX, hY, hZ, am, cA, cB, h0, h1, h2, h3, h4, h5, h6, cC, h7 int32
	var h8, h9, ei, ej, cD, ek, el, cE, ia, em, ib, ic, cF, id, ie, cG int32
	var ig, ih, en, ii, eo, ij, ep, eq, ik, il, im, in, io, ip, cH, iq int32
	var ir, is, er, es, it, cI, iu, et, aM, I, n, iv, eu, ev, cJ, iw int32
	var ew, ix, iy, iz, iA, iB, cK, iC, iD, iE, an, cL, cM, iF, iG, iH int32
	var iI, iJ, iK, iL, cN, iM, iN, iO, ex, ey, cO, ez, eA, cP, iP, eB int32
	var iQ, iR, cQ, iS, iT, cR, iU, iV, eC, iW, eD, iX, eE, eF, iY, iZ int32
	var i0, i1, i2, i3, cS, i4, i5, i6, eG, i7, bI, i8, eH, U, i9, ao int32
	var ja, eI, eJ, cT, jb, eK, jc, jd, je, jf, jg, cU, jh, ji, jj, ap int32
	var cV, cW, jk, jl, jm, jn, jo, jp, jq, cX, jr, js, jt, eL, eM, cY int32
	var eN, eO, cZ, ju, eP, jv, jw, c0, jx, jy, c1, jz, jA, eQ, jB, eR int32
	var jC, eS, eT, jD, jE, jF, jG, jH, jI, c2, jJ, jK, jL, eU, jM, bJ int32
	var jN, eV, eW, aq, jO, ar, bK, jP, c3, jQ, jR, jS, jT, jU, c4, jV int32
	var jW, jX, bL, eX, eY, jY, jZ, j0, j1, j2, j3, j4, eZ, j5, e0, bM int32
	var ah, j6, e1, c5, c6, c7, j7, e2, j8, j9, bN, ka, kb, e3, e4, e5 int32
	var kc, e6, kd, e7, ke, kf, kg, kh, ki, kj, c8, kk, kl, km, e8, kn int32
	var i, ko, bO, kp, bP, kq, bQ, kr, ks, kt, ku, kv, c9, kw, kx, ky int32
	var aN, e9, fa, kz, kA, kB, kC, kD, kE, kF, aO, kG, kH, fb, fc, ai int32
	var fd, aP, kI, kJ, kK, fe, kL, kM, da, kN, bR, kO, aQ, kP, kQ, ff int32
	var kR, bS, kS, fg, kT, bT, kU, kV, kW, db, kX, dc, kY, kZ, k0, bU int32
	var bV, bW, k1, k2, k3, k4, k5, k6, dd, k7, k8, k9, fh, la, fi, de int32
	var V, lb, bX, lc, bY, ld, le, lf, lg, lh, df, li, lj, lk, aR, fj int32
	var fk, ll, lm, ln, lo, lp, lq, lr, aS, ls, lt, fl, fm, aj, fn, aT int32
	var lu, lv, lw, fo, lx, ly, dg, lz, bZ, lA, aU, lB, lC, fp, lD, b0 int32
	var lE, fq, lF, b1, lG, lH, lI, dh, lJ, di, lK, lL, lM, b2, b3, b4 int32
	var lN, lO, lP, lQ, lR, lS, dj, lT, lU, lV, fr, lW, fs, ft, l, lX int32
	var dk, lY, lZ, aV, b5, W, ae, l7, l8, l9, ma, fu, ak, mb, o, mc int32
	var md, me, mf, mg, mh, b6, mi, mj, mk, ml, q, dl, fv, dm, mm, mn int32
	var mo, mp, mq, mr, ms, dn, mt, b7, mu, mv, b8, fw, b9, mw, ca, mx int32
	var cb, my, fx, cc, mz, do, as, fy, fz, fA, fB, dp, fC, fD, fE, dq int32
	var fF, fG, mA, aW, dr, ds, K, fH, L, mB, fI, mC, dt, fJ, fK, X int32
	var fL, Y, aX, fM, fN, fO, fP, fQ, fR, fS, fT, fU, mD, fV, fW, at int32
	var au, N, du, mE, dv, cd, aY, av, dw, mF, ce, mG, cf, mH, fX, cg int32
	var mI, dx, aw, fY, fZ, f0, f1, dy, f2, f3, f4, dz, f5, f6, mJ, aZ int32
	var dA, dB, O, f7, P, mK, f8, mL, dC, f9, ga, Z, gb, aa, a0, gc int32
	var gd, ge, gf, gg, gh, gi, gj, gk, mM, gl, gm, ax, ay, Q, dD, mN int32
	var dE, ch, ci, mO, cj, mP, ck, mQ, gn, cl, mR, dF, az, gp, gq, gr int32
	var gs, dG, gt, gu, gv, dH, gw, gx, mS, a1, gy, af, dI, R, gz, S int32
	var mT, gA, mU, dJ, gB, gC, ab, gD, ac, a2, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, mV, gN, gO, aA, aB, T, cm, mW, dK, gP, gQ, a3, mX int32
	var mY, gR, gS, mZ, m0, m1, m2, m3, m4, m5, gT, m6, m7, m8, m9, na int32
	var nb, nc, gU, nd, ne, aC, dL, nf, gV, ng, nh, ni, nj, nk, nl, nm int32
	var nn, gW, no, np, nq, nr, ns, nt, nu, dM, nv, gX, nw, nx, ny, nz int32
	var nA, nB, nC, gY, nD, nE, nF, nG, nH, nI, nJ, gZ, nK, nL, aD, dN int32
	var nM, g0, nN, nO, nP, nQ, nR, nS, nT, nU, g1, nV, nW, nX, nY, nZ int32
	var g2, n0, n1, dO, dP, dQ, dR, n2, g3, cn, dS, co, n3, g4, a4, n4 int32
	var g5, g6, n5, n6, n7, n8, n9, oa, cp, ob, oc, od, dT, oe, cq, of int32
	var cr, og, oh, oi, cs, oj, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var ok, ol, om, aE, bf, bg, bh, bi, bj, bk, bl, bm, bn, on, oo, op int32
	var bo, aF, bp, bq, br, bs, bt, bu, bv, bw, oq, or, os, bx, by, aG int32
	var bz, bA, bB, bC, bD, bE, bF, ot, ou, ov, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, d3, ow, ox, ct, oy, oz, oA, g7, g8, g9, ha, hb, hc int32
	var hd, d4, cu, he, hf, hg, oB, oC, oD, d5, oE, oF, oG, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, oH, oI, oJ, oK, oL, oM int32
	var H, oN, oO, oP int32
	var d6 int64
	_, _, _, _, _, _, _, _ = mB, mC, mK, mL, mT, mU, ng, nN
	J = 0
	hh = m.G1
	if hh == 2 {
		goto V
	}
	e = l0
	F = l1
	j = l2
	f = l3
	g = l4
	h = l5
	d = l6
	d7 = J
	d8 = J
	aH = J
	aI = J
	aJ = J
W:
	hy = m.G1
	if hy == 2 {
		goto X
	}
	p = J
Y:
	hF = m.G1
	if hF == 0 {
		goto Z
	}
	bH = d7
	c = d8
aa:
	hH = m.G1
	if hH == 0 {
		goto ab
	}
	cv = bH
	ag = aH
	ad = aI
ac:
	hJ = m.G1
	if hJ == 0 {
		goto ad
	}
	cx = cv
	cy = aJ
ae:
	hK = m.G1
	ee = 0
	if base.B2i32(hK == ee)|base.B2i32(p == ee) != 0 {
		goto af
	}
ag:
	hM = m.G1
	if hM == 0 {
		goto ah
	}
	ef = cx
	al = cy
ai:
	hN = m.G1
	if hN == 0 {
		goto aj
	}
	k = ef
	E = ag
ak:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(p == 1) != 0 {
		goto al
	}
	cI = F
am:
	iu = m.G1
	if iu == 0 {
		goto an
	}
	aM = cI
	I = ad
	n = al
ao:
	iv = m.G1
	if iv == 0 {
		goto ap
	}
	cJ = aM
aq:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(p == 2) != 0 {
		goto ar
	}
	bI = cJ
as:
	i8 = m.G1
	if i8 == 0 {
		goto at
	}
	eH = bI
au:
	U = eH
av:
	i9 = m.G1
	if i9 != 0 {
		goto aw
	}
	ao = base.B2i32(f == 2)
ax:
	ja = m.G1
	if ja == 0 {
		goto ay
	}
	cT = ao
az:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(p == 3) != 0 {
		goto aA
	}
	bJ = cT
aB:
	jN = m.G1
	if jN == 0 {
		goto aC
	}
	eV = I
aD:
	eW = bJ
	aq = eV
aE:
	jO = m.G1
	if jO == 0 {
		goto aF
	}
	ar = eW
	bK = f
aG:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(p == 4) != 0 {
		goto aH
	}
	i = E
aI:
	ko = m.G1
	if ko != 0 {
		goto aJ
	}
	bO = 0
aK:
	kp = m.G1
	if kp == 0 {
		goto aL
	}
	bP = U
aM:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(p == 5) != 0 {
		goto aN
	}
	fi = bO
aO:
	de = bP
	V = fi
aP:
	lb = m.G1
	if lb == 0 {
		goto aQ
	}
	bX = de
aR:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(p == 6) != 0 {
		goto aS
	}
	fs = ar
aT:
	ft = bX
	l = fs
aU:
	lX = m.G1
	if lX == 0 {
		goto aV
	}
	aV = ft
	b5 = g
	W = h
	ae = aq
aW:
	l7 = m.G1
	if l7|b5 != 0 {
		goto aX
	}
	ak = d >> 1
aY:
	mb = m.G1
	if mb != 0 {
		goto aZ
	}
	o = c + 12
a0:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(p == 8) != 0 {
		goto a1
	}
	cq = aV
a2:
	of = m.G1
	if of == 0 {
		goto a3
	}
	cr = cq
a4:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(p == 9) != 0 {
		goto a5
	}
	cs = cr
a6:
	oj = m.G1
	if oj == 0 {
		goto a7
	}
	a5 = cs
	a6 = l
	a7 = V
	a8 = o
	a9 = W
	ba = ak
	bb = k
	bc = i
	bd = ae
	be = n
q:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(p == 10) != 0 {
		goto a8
	}
a9:
	om = m.G1
	if om == 0 {
		goto ba
	}
	aE = a5
	bf = a6
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
	bm = bd
	bn = be
r:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(p == 11) != 0 {
		goto bb
	}
bc:
	op = m.G1
	if op == 0 {
		goto bd
	}
	bo = aE
	aF = bf
	bp = bg
	bq = bh
	br = bi
	bs = bj
	bt = bk
	bu = bl
	bv = bm
	bw = bn
s:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(p == 12) != 0 {
		goto be
	}
bf:
	os = m.G1
	if os == 0 {
		goto bg
	}
	bx = bo
	by = aF
	aG = bp
	bz = bq
	bA = br
	bB = bs
	bC = bt
	bD = bu
	bE = bv
	bF = bw
t:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(p == 13) != 0 {
		goto bh
	}
bi:
	ov = m.G1
	if ov == 0 {
		goto bj
	}
	dU = bx
	dV = by
	dW = aG
	dX = bz
	dY = bA
	dZ = bB
	d0 = bC
	d1 = bD
	d2 = bE
	d3 = bF
bk:
	ow = m.G1
	if ow == 0 {
		goto bl
	}
	ct = e
bm:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(p == 14) != 0 {
		goto bn
	}
bo:
	oA = m.G1
	if oA == 0 {
		goto bp
	}
	g7 = ct
	g8 = dU
	g9 = dV
	ha = dW
	hb = dX
	hc = dY
	hd = dZ
	d4 = d0
	cu = c
	he = d1
	hf = d2
	hg = d3
bq:
	oB = m.G1
	if oB == 0 {
		goto br
	}
	d5 = g7
bs:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(p == 15) != 0 {
		goto bt
	}
bu:
	oG = m.G1
	if oG == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 48
	hl = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(G)))
	hn = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(G)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(G)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(G)+24))
	hs = *(*int32)(unsafe.Add(a, uint32(G)+28))
	ht = *(*int32)(unsafe.Add(a, uint32(G)+32))
	hu = *(*int32)(unsafe.Add(a, uint32(G)+36))
	hv = *(*int32)(unsafe.Add(a, uint32(G)+40))
	hw = *(*int32)(unsafe.Add(a, uint32(G)+44))
	hx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e = hm
	F = hx
	j = hn
	f = ho
	g = hp
	h = hq
	d = hr
	d7 = hs
	d8 = ht
	aH = hu
	aI = hv
	aJ = hw
	goto W
a:
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = D
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 4
	oM = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = C
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP + 48
	m.StepsLeft = b
	return 0
X:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	p = hE
	goto Y
Z:
	hG = m.G0
	bG = hG - 80
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(bG)+72)) = j
	bH = base.B2i32(e == 0)
	c = bG
	goto aa
ab:
	if bH != 0 {
		a5 = F
		a6 = j
		a7 = f
		a8 = g
		a9 = h
		ba = d
		bb = bH
		bc = aH
		bd = aI
		be = aJ
		goto q
	}
	d9 = e & 3
	if d9 != 0 {
		a5 = F
		a6 = j
		a7 = f
		a8 = g
		a9 = h
		ba = d
		bb = d9
		bc = aH
		bd = aI
		be = aJ
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	hI = base.B2i32(ea&31 != 12)
	if ea&31 != 12 {
		a5 = F
		a6 = j
		a7 = f
		a8 = g
		a9 = h
		ba = d
		bb = hI
		bc = aH
		bd = aI
		be = aJ
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ec = eb & -2
	cv = ec
	ag = ec
	ad = eb
	goto ac
ad:
	aK = cv
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = base.B2i32(aK == 17218296)
	if aK == 17218296 {
		ef = aK
		al = ed
		goto ai
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	if cw != 0 {
		aK = cw
		goto bw
	}
	cx = cw
	cy = ed
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4019(m, ag, 17218296)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		r = e
		s = F
		t = j
		u = f
		v = g
		w = h
		x = d
		y = cx
		z = c
		A = ag
		B = ad
		C = cy
		D = 0
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	eg = e + 20
	if ad&1 == 0 {
		goto bx
	}
	aL = eg
by:
	if F == 0 {
		aE = F
		bf = j
		bg = f
		bh = g
		bi = h
		bj = d
		bk = aL
		bl = ag
		bm = ad
		bn = al
		goto r
	}
	if F&3 != 0 {
		aE = F
		bf = j
		bg = f
		bh = g
		bi = h
		bj = d
		bk = aL
		bl = ag
		bm = ad
		bn = al
		goto r
	}
	hP = *(*int32)(unsafe.Add(a, uint32(F)))
	if hP&31 != 5 {
		aE = F
		bf = j
		bg = f
		bh = g
		bi = h
		bj = d
		bk = aL
		bl = ag
		bm = ad
		bn = al
		goto r
	}
	hQ = *(*int32)(unsafe.Add(a, _consts[14]))
	k = aL
	E = hQ
	goto ak
bx:
	hO = *(*int32)(unsafe.Add(a, uint32(eg)))
	aL = hO
	goto by
al:
	eh = 0
	hS = m.G1
	if hS == 2 {
		goto bz
	}
	am = F
	cA = E
	cB = eh
bA:
	h0 = m.G1
	if h0 == 2 {
		goto bB
	}
	cC = eh
bC:
	h7 = m.G1
	h8 = m.G1
	if h8 != 0 {
		goto bD
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(am)))
	ei = 127
	ej = int32(uint32(h9)>>22) & ei
	cD = ej
	ek = base.B2i32(ej != ei)
bE:
	if ek != 0 {
		goto bF
	}
	el = 1
bG:
	cE = 0
	ia = m.G1
	if base.B2i32(ia == cE)|base.B2i32(cC == cE) != 0 {
		goto bH
	}
	em = cE
bI:
	if em != 0 {
		goto bJ
	}
	cF = cD
bK:
	id = m.G1
	if id == 0 {
		goto bL
	}
	cG = cF
bM:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(cC == 1) != 0 {
		goto bN
	}
	eo = am
bO:
	ij = m.G1
	if ij == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	es = 1
	it = m.G1
	if it == es {
		r = e
		s = F
		t = j
		u = f
		v = g
		w = h
		x = d
		y = k
		z = c
		A = E
		B = ad
		C = al
		D = es
		goto a
	}
	cI = er
	goto am
bz:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 12
	hW = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(cz)))
	hY = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	am = hX
	cA = hZ
	cB = hY
	goto bA
z:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = eq
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = am
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = ep
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 12
	er = 0
	goto y
bB:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	cC = h6
	goto bC
bD:
	cD = cB
	ek = cB
	goto bE
bF:
	el = h7
	goto bG
bH:
	em = el
	goto bI
bJ:
	m.StepsLeft = b - 1
	ib = Fn3568(m, am)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		ep = cD
		eq = 0
		goto z
	}
	cF = ib
	goto bK
bL:
	m.StepsLeft = b - 1
	ie = Fn3575(m, cF)
	a = m.M
	b = m.StepsLeft
	cG = ie
	goto bM
bN:
	m.StepsLeft = b - 1
	ih = Fn7556(m, am, cG, cA, 0, 2)
	a = m.M
	b = m.StepsLeft
	en = 1
	ii = m.G1
	if ii == en {
		ep = cG
		eq = en
		goto z
	}
	eo = ih
	goto bO
bP:
	er = eo
	goto y
an:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cI
	et = 1
	aM = et
	I = et
	n = base.B2i32(j == 2)
	goto ao
ap:
	if n != 0 {
		U = aM
		goto av
	}
	if j == 0 {
		bo = aM
		aF = j
		bp = f
		bq = g
		br = h
		bs = d
		bt = k
		bu = E
		bv = I
		bw = n
		goto s
	}
	if j&3 != 0 {
		bo = aM
		aF = j
		bp = f
		bq = g
		br = h
		bs = d
		bt = k
		bu = E
		bv = I
		bw = n
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)))
	ev = base.B2i32(eu&31 != 5)
	if eu&31 != 5 {
		bo = ev
		aF = j
		bp = f
		bq = g
		br = h
		bs = d
		bt = k
		bu = E
		bv = I
		bw = n
		goto s
	}
	cJ = ev
	goto aq
ar:
	ew = 0
	ix = m.G1
	if ix == 2 {
		goto bQ
	}
	an = j
	cL = E
	cM = ew
bR:
	iF = m.G1
	if iF == 2 {
		goto bS
	}
	cN = ew
bT:
	iM = m.G1
	iN = m.G1
	if iN != 0 {
		goto bU
	}
	iO = *(*int32)(unsafe.Add(a, uint32(an)))
	ex = 127
	ey = int32(uint32(iO)>>22) & ex
	cO = ey
	ez = base.B2i32(ey != ex)
bV:
	if ez != 0 {
		goto bW
	}
	eA = 1
bX:
	cP = 0
	iP = m.G1
	if base.B2i32(iP == cP)|base.B2i32(cN == cP) != 0 {
		goto bY
	}
	eB = cP
bZ:
	if eB != 0 {
		goto b0
	}
	cQ = cO
b1:
	iS = m.G1
	if iS == 0 {
		goto b2
	}
	cR = cQ
b3:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(cN == 1) != 0 {
		goto b4
	}
	eD = an
b5:
	iX = m.G1
	if iX == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	i7 = m.G1
	if i7 == 1 {
		r = e
		s = cJ
		t = j
		u = f
		v = g
		w = h
		x = d
		y = k
		z = c
		A = E
		B = I
		C = n
		D = 2
		goto a
	}
	bI = eG
	goto as
bQ:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 12
	iB = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(cK)))
	iD = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	an = iC
	cL = iE
	cM = iD
	goto bR
B:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = eF
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = an
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = eE
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	eG = 0
	goto A
bS:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	cN = iL
	goto bT
bU:
	cO = cM
	ez = cM
	goto bV
bW:
	eA = iM
	goto bX
bY:
	eB = eA
	goto bZ
b0:
	m.StepsLeft = b - 1
	iQ = Fn3568(m, an)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		eE = cO
		eF = 0
		goto B
	}
	cQ = iQ
	goto b1
b2:
	m.StepsLeft = b - 1
	iT = Fn3575(m, cQ)
	a = m.M
	b = m.StepsLeft
	cR = iT
	goto b3
b4:
	m.StepsLeft = b - 1
	iV = Fn7556(m, an, cR, cL, 0, 2)
	a = m.M
	b = m.StepsLeft
	eC = 1
	iW = m.G1
	if iW == eC {
		eE = cR
		eF = eC
		goto B
	}
	eD = iV
	goto b5
b6:
	eG = eD
	goto A
at:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bI
	eH = base.B2i32(bI == 2)
	goto au
aw:
	ao = j
	goto ax
ay:
	if ao != 0 {
		eW = ao
		aq = I
		goto aE
	}
	if f == 0 {
		bx = U
		by = ao
		aG = f
		bz = g
		bA = h
		bB = d
		bC = k
		bD = E
		bE = I
		bF = n
		goto t
	}
	if f&3 != 0 {
		bx = U
		by = ao
		aG = f
		bz = g
		bA = h
		bB = d
		bC = k
		bD = E
		bE = I
		bF = n
		goto t
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f)))
	eJ = base.B2i32(eI&31 != 5)
	if eI&31 != 5 {
		bx = U
		by = eJ
		aG = f
		bz = g
		bA = h
		bB = d
		bC = k
		bD = E
		bE = I
		bF = n
		goto t
	}
	cT = eJ
	goto az
aA:
	eK = 0
	jc = m.G1
	if jc == 2 {
		goto b7
	}
	ap = f
	cV = E
	cW = eK
b8:
	jk = m.G1
	if jk == 2 {
		goto b9
	}
	cX = eK
ca:
	jr = m.G1
	js = m.G1
	if js != 0 {
		goto cb
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ap)))
	eL = 127
	eM = int32(uint32(jt)>>22) & eL
	cY = eM
	eN = base.B2i32(eM != eL)
cc:
	if eN != 0 {
		goto cd
	}
	eO = 1
ce:
	cZ = 0
	ju = m.G1
	if base.B2i32(ju == cZ)|base.B2i32(cX == cZ) != 0 {
		goto cf
	}
	eP = cZ
cg:
	if eP != 0 {
		goto ch
	}
	c0 = cY
ci:
	jx = m.G1
	if jx == 0 {
		goto cj
	}
	c1 = c0
ck:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(cX == 1) != 0 {
		goto cl
	}
	eR = ap
cm:
	jC = m.G1
	if jC == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	jM = m.G1
	if jM == 1 {
		r = e
		s = U
		t = cT
		u = f
		v = g
		w = h
		x = d
		y = k
		z = c
		A = E
		B = I
		C = n
		D = 3
		goto a
	}
	bJ = eU
	goto aB
b7:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 12
	jg = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(jg)))
	jh = *(*int32)(unsafe.Add(a, uint32(cU)))
	ji = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	ap = jh
	cV = jj
	cW = ji
	goto b8
D:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = eT
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ap
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = eS
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 12
	eU = 0
	goto C
b9:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	cX = jq
	goto ca
cb:
	cY = cW
	eN = cW
	goto cc
cd:
	eO = jr
	goto ce
cf:
	eP = eO
	goto cg
ch:
	m.StepsLeft = b - 1
	jv = Fn3568(m, ap)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		eS = cY
		eT = 0
		goto D
	}
	c0 = jv
	goto ci
cj:
	m.StepsLeft = b - 1
	jy = Fn3575(m, c0)
	a = m.M
	b = m.StepsLeft
	c1 = jy
	goto ck
cl:
	m.StepsLeft = b - 1
	jA = Fn7556(m, ap, c1, cV, 0, 2)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	jB = m.G1
	if jB == eQ {
		eS = c1
		eT = eQ
		goto D
	}
	eR = jA
	goto cm
cn:
	eU = eR
	goto C
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bJ
	eV = base.B2i32(bJ == 2)
	goto aD
aF:
	ar = 0
	bK = c + 76
	goto aG
aH:
	c3 = 0
	jQ = m.G1
	if jQ == 2 {
		goto co
	}
	bL = bK
	eX = c3
	eY = c3
cp:
	jY = m.G1
	if jY == 2 {
		goto cq
	}
	eZ = c3
cr:
	j5 = m.G1
	if j5 == 0 {
		goto cs
	}
	bM = eX
	ah = eY
ct:
	j6 = m.G1
	if j6 == 0 {
		goto cu
	}
	c7 = bM
cv:
	j7 = m.G1
	e2 = 0
	if base.B2i32(j7 == e2)|base.B2i32(eZ == e2) != 0 {
		goto cw
	}
	bN = ah
cx:
	ka = m.G1
	if ka == 0 {
		goto cy
	}
	e3 = c7
cz:
	e4 = e3
	e5 = bN
cA:
	kc = m.G1
	if kc == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	kn = m.G1
	if kn == 1 {
		r = e
		s = U
		t = ar
		u = bK
		v = g
		w = h
		x = d
		y = k
		z = c
		A = E
		B = aq
		C = n
		D = 4
		goto a
	}
	i = e8
	goto aI
co:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 12
	jU = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(c4)))
	jW = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	bL = jV
	eX = jX
	eY = jW
	goto cp
cC:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = 0
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 4
	kj = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bL
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = c7
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 12
	e8 = 0
	goto E
cq:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	eZ = j4
	goto cr
cs:
	e0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = base.B2i32(e0 == 0)
	ah = e0
	goto ct
cu:
	if bM != 0 {
		c6 = bM
		goto F
	}
	e1 = ah & 3
	if e1 != 0 {
		c6 = e1
		goto F
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if c5&31 == 5 {
		e4 = c5
		e5 = ah
		goto cA
	}
	c6 = c5
F:
	c7 = c6
	goto cv
cw:
	m.StepsLeft = b - 1
	j8 = Fn6094(m, ah, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		goto cC
	}
	bN = j8
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN
	kb = *(*int32)(unsafe.Add(a, uint32(bN)))
	e3 = kb
	goto cz
cB:
	e6 = e5 + 16
	if e4&8192 != 0 {
		goto cD
	}
	e7 = e6
cE:
	e8 = e7
	goto E
cD:
	kd = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = kd
	goto cE
aJ:
	bO = bK
	goto aK
aL:
	if U != 0 {
		de = U
		V = bO
		goto aP
	}
	bP = c + 72
	goto aM
aN:
	bQ = 0
	kr = m.G1
	if kr == 2 {
		goto cF
	}
	aN = bP
	e9 = bQ
	fa = bQ
cG:
	kz = m.G1
	if kz == 2 {
		goto cH
	}
	aO = bQ
cI:
	kG = m.G1
	if kG == 0 {
		goto cJ
	}
	ai = e9
	fd = bQ
	aP = fa
cK:
	kI = m.G1
	if kI == 0 {
		goto cL
	}
cM:
	kK = m.G1
	fe = 0
	if base.B2i32(kK == fe)|base.B2i32(aO == fe) != 0 {
		goto cN
	}
	da = ai
cO:
	kN = m.G1
	if kN == 0 {
		goto cP
	}
cQ:
	bR = da
cR:
	kO = m.G1
	if kO != 0 {
		goto cS
	}
	aQ = aP + 12
cT:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(aO == 1) != 0 {
		goto cU
	}
	bS = bR
cV:
	kS = m.G1
	if kS == 0 {
		goto cW
	}
	bT = bS
cX:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(aO == 2) != 0 {
		goto cY
	}
cZ:
	kW = m.G1
	if kW == 0 {
		goto c0
	}
	db = bT
c1:
	kX = m.G1
	if kX == 0 {
		goto c2
	}
	dc = db
c3:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(aO == 3) != 0 {
		goto c4
	}
c5:
	k0 = m.G1
	if k0 == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	la = m.G1
	if la == 1 {
		r = e
		s = bP
		t = ar
		u = bO
		v = g
		w = h
		x = d
		y = k
		z = c
		A = i
		B = aq
		C = n
		D = 5
		goto a
	}
	fi = fh
	goto aO
cF:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 12
	kv = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(c9)))
	kx = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	aN = kw
	e9 = kx
	fa = ky
	goto cG
h:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = bW
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 4
	k6 = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bU
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = aP
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 12
	fh = 0
	goto G
cH:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 4
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	aO = kF
	goto cI
cJ:
	kH = m.G0
	fb = kH - 16
	m.G0 = fb
	fc = *(*int32)(unsafe.Add(a, uint32(aN)))
	ai = fc
	fd = base.B2i32(fc == 0)
	aP = fb
	goto cK
cL:
	if fd != 0 {
		goto H
	}
	if ai&3 != 0 {
		goto H
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if kJ&31 == 5 {
		bR = ai
		goto cR
	}
H:
	goto cM
cN:
	m.StepsLeft = b - 1
	kL = Fn6094(m, ai, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		bU = aN
		bV = ai
		bW = 0
		goto h
	}
	da = kL
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(aN))) = da
	goto cQ
cS:
	aQ = aN
	goto cT
cU:
	m.StepsLeft = b - 1
	kQ = Fn7614(m, bR, aQ)
	a = m.M
	b = m.StepsLeft
	ff = 1
	kR = m.G1
	if kR == ff {
		bU = aQ
		bV = bR
		bW = ff
		goto h
	}
	bS = kQ
	goto cV
cW:
	if bS != 0 {
		db = bS
		goto c1
	}
	fg = *(*int32)(unsafe.Add(a, _consts[15]))
	kT = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if kT != 0 {
		dc = fg
		goto c3
	}
	bT = fg
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn3993(m, bT, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		bU = aQ
		bV = bT
		bW = 2
		goto h
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	m.G0 = aP + 16
	fh = db
	goto G
c4:
	m.StepsLeft = b - 1
	Fn3993(m, dc, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		bU = aQ
		bV = dc
		bW = 3
		goto h
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if aq != 0 {
		ft = de
		l = ar
		goto aU
	}
	bX = c + 68
	goto aR
aS:
	bY = 0
	ld = m.G1
	if ld == 2 {
		goto c7
	}
	aR = bX
	fj = bY
	fk = bY
c8:
	ll = m.G1
	if ll == 2 {
		goto c9
	}
	aS = bY
da:
	ls = m.G1
	if ls == 0 {
		goto db
	}
	aj = fj
	fn = bY
	aT = fk
dc:
	lu = m.G1
	if lu == 0 {
		goto dd
	}
de:
	lw = m.G1
	fo = 0
	if base.B2i32(lw == fo)|base.B2i32(aS == fo) != 0 {
		goto df
	}
	dg = aj
dg:
	lz = m.G1
	if lz == 0 {
		goto dh
	}
di:
	bZ = dg
dj:
	lA = m.G1
	if lA != 0 {
		goto dk
	}
	aU = aT + 12
dl:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(aS == 1) != 0 {
		goto dm
	}
	b0 = bZ
dn:
	lE = m.G1
	if lE == 0 {
		goto do
	}
	b1 = b0
dp:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(aS == 2) != 0 {
		goto dq
	}
dr:
	lI = m.G1
	if lI == 0 {
		goto ds
	}
	dh = b1
dt:
	lJ = m.G1
	if lJ == 0 {
		goto du
	}
	di = dh
dv:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(aS == 3) != 0 {
		goto dw
	}
dx:
	lM = m.G1
	if lM == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	lW = m.G1
	if lW == 1 {
		r = e
		s = bX
		t = ar
		u = V
		v = g
		w = h
		x = d
		y = k
		z = c
		A = i
		B = aq
		C = n
		D = 6
		goto a
	}
	fs = fr
	goto aT
c7:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 12
	lh = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = *(*int32)(unsafe.Add(a, uint32(df)))
	lj = *(*int32)(unsafe.Add(a, uint32(df)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(df)+8))
	aR = li
	fj = lj
	fk = lk
	goto c8
i:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = b4
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = b2
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = aT
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 12
	fr = 0
	goto I
c9:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 4
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	aS = lr
	goto da
db:
	lt = m.G0
	fl = lt - 16
	m.G0 = fl
	fm = *(*int32)(unsafe.Add(a, uint32(aR)))
	aj = fm
	fn = base.B2i32(fm == 0)
	aT = fl
	goto dc
dd:
	if fn != 0 {
		goto J
	}
	if aj&3 != 0 {
		goto J
	}
	lv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if lv&31 == 5 {
		bZ = aj
		goto dj
	}
J:
	goto de
df:
	m.StepsLeft = b - 1
	lx = Fn6094(m, aj, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		b2 = aR
		b3 = aj
		b4 = 0
		goto i
	}
	dg = lx
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(aR))) = dg
	goto di
dk:
	aU = aR
	goto dl
dm:
	m.StepsLeft = b - 1
	lC = Fn7614(m, bZ, aU)
	a = m.M
	b = m.StepsLeft
	fp = 1
	lD = m.G1
	if lD == fp {
		b2 = aU
		b3 = bZ
		b4 = fp
		goto i
	}
	b0 = lC
	goto dn
do:
	if b0 != 0 {
		dh = b0
		goto dt
	}
	fq = *(*int32)(unsafe.Add(a, _consts[15]))
	lF = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if lF != 0 {
		di = fq
		goto dv
	}
	b1 = fq
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn3993(m, b1, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		b2 = aU
		b3 = b1
		b4 = 2
		goto i
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
du:
	m.G0 = aT + 16
	fr = dh
	goto I
dw:
	m.StepsLeft = b - 1
	Fn3993(m, di, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		b2 = aU
		b3 = di
		b4 = 3
		goto i
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dk = 0
	lY = *(*int32)(unsafe.Add(a, uint32(c)+76))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+12))
	aV = base.B2i32(h != dk)
	b5 = base.B2i32(d&1 == dk)
	W = lZ
	ae = base.B2i32(g != dk)
	goto aW
aX:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(p == 7) != 0 {
		goto dz
	}
	fu = d
dA:
	ak = fu
	goto aY
dz:
	m.StepsLeft = b - 1
	l9 = Fn5901(m, d)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		r = e
		s = aV
		t = l
		u = V
		v = b5
		w = W
		x = d
		y = k
		z = c
		A = i
		B = ae
		C = n
		D = 7
		goto a
	}
	fu = l9
	goto dA
aZ:
	o = b5
	goto a0
a1:
	md = m.G1
	if md == 2 {
		goto dB
	}
	q = V
	dl = J
	fv = J
	dm = J
dC:
	mm = m.G1
	if mm == 2 {
		goto dD
	}
	dn = J
dE:
	mt = m.G1
	if mt != 0 {
		goto dF
	}
	b7 = base.B2i32(o == 0)
dG:
	mu = m.G1
	if b7|mu == 0 {
		goto dH
	}
	mY = m.G1
	gR = 0
	if base.B2i32(mY == gR)|base.B2i32(dn == gR) != 0 {
		goto dI
	}
dJ:
	nu = m.G1
	if nu == 0 {
		goto dK
	}
	dM = b7
dL:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(dn == 1) != 0 {
		goto dM
	}
dN:
	n1 = m.G1
	if n1 == 0 {
		goto dO
	}
	dO = q
	dP = dl
	dQ = dM
	dR = dm
K:
	n2 = m.G1
	if n2 != 0 {
		goto dP
	}
	g3 = dQ
dQ:
	cn = g3
	dS = dP
	co = dR
L:
	n3 = m.G1
	if n3 == 0 {
		goto dR
	}
	a4 = dS
j:
	n4 = m.G1
	if n4 == 0 {
		dT = a4
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	oe = m.G1
	if oe == 1 {
		r = e
		s = aV
		t = l
		u = V
		v = o
		w = W
		x = ak
		y = k
		z = c
		A = i
		B = ae
		C = n
		D = 8
		goto a
	}
	cq = dT
	goto a2
dB:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 16
	mh = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(mh)))
	mi = *(*int32)(unsafe.Add(a, uint32(b6)))
	mj = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	mk = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	ml = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	q = mi
	dl = ml
	fv = mj
	dm = mk
	goto dC
M:
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = g6
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 4
	oa = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = q
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = g5
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = dl
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 16
	dT = 0
	goto u
dD:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	dn = ms
	goto dE
dF:
	b7 = fv
	goto dG
dH:
	mv = base.B2i32(i == 0)
	if i == 0 {
		dM = mv
		goto dL
	}
	b8 = 0
	fw = base.B2i32(q == b8)
	if fw == b8 {
		goto dS
	}
	aY = fw
	av = b8
dT:
	if l != 0 {
		goto dU
	}
	ci = b8
dV:
	if W < 0 {
		goto dW
	}
	af = W
dX:
	if af != 0 {
		goto dY
	}
dZ:
	T = 1
b:
	cm = T
N:
	mW = base.B2i32(cm == 0)
	if cm == 0 {
		dO = mW
		dP = aY
		dQ = ci
		dR = av
		goto K
	}
	dK = 1
	gP = af + dK
	if uint32(dK) < uint32(gP) {
		goto d0
	}
	gQ = dK
d1:
	m.StepsLeft = b - 1
	a3 = Fn9848(m, gQ)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		dO = a3
		dP = aY
		dQ = ci
		dR = av
		goto K
	}
	if af != 0 {
		goto d2
	}
d3:
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = d6
	*(*int32)(unsafe.Add(a, uint32(o))) = 6
	mX = 0
	*(*uint8)(unsafe.Add(a, uint32(a3+af))) = uint8(mX)
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = d6
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = d6
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = av
	a4 = 1
	goto j
dS:
	b9 = 0
	if q&3 == b9 {
		as = q
		goto k
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if mw == 0 {
		goto d4
	}
	ca = q + 1
	if ca&3 == 0 {
		as = ca
		goto k
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if mx == 0 {
		aW = ca
		goto l
	}
	cb = q + 2
	if cb&3 == 0 {
		as = cb
		goto k
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if my == 0 {
		aW = cb
		goto l
	}
	fx = 3
	cc = q + fx
	if cc&fx == 0 {
		as = cc
		goto k
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if mz == 0 {
		aW = cc
		goto l
	}
	do = q + 4
	if do&3 != 0 {
		aW = do
		goto l
	}
	as = do
k:
	fy = as - 5
	fz = as - 4
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = 4
	fB = fy + fA
	dp = fz + fA
	fC = *(*int32)(unsafe.Add(a, uint32(dp)))
	fD = -2139062144
	if (16843008-fC|fC)&fD == fD {
		fy = fB
		fz = dp
		goto d5
	}
	fE = fB
	dq = dp
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = 1
	fG = fE + fF
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if mA != 0 {
		fE = fG
		dq = dq + fF
		goto d6
	}
	aW = fG
l:
	dr = aW - q
d7:
	if dr != 0 {
		goto d8
	}
d9:
	N = 1
c:
	du = N
O:
	if du == 0 {
		a4 = b9
		goto j
	}
	m.StepsLeft = b - 1
	mE = Fn9840(m, q)
	a = m.M
	b = m.StepsLeft
	dv = mE + 1
	m.StepsLeft = b - 1
	cd = Fn9848(m, dv)
	a = m.M
	b = m.StepsLeft
	if cd == 0 {
		goto P
	}
	if dv == 0 {
		goto P
	}
	base.MemoryCopy(m, cd, q, dv)
P:
	if cd == 0 {
		a4 = b9
		goto j
	}
	aY = b9
	av = cd
	goto dT
d4:
	dr = 0
	goto d7
d8:
	ds = q + dr
	K = q
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if fH < 0 {
		goto eb
	}
	fM = K + 1
	if uint32(fM) <= uint32(ds) {
		au = fM
		goto e
	}
	du = 0
	goto O
e:
	if uint32(au) < uint32(ds) {
		K = au
		goto ea
	}
	goto d9
ec:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if fN&192 != 128 {
		N = Y
		goto c
	}
	fO = fL << 6
	if X == 2 {
		at = fO
		goto v
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	if fP&192 != 128 {
		N = Y
		goto c
	}
	fQ = (fN&63 | fO) << 6
	if X == 3 {
		at = fQ
		goto v
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	if fR&192 != 128 {
		N = Y
		goto c
	}
	fS = (fP&63 | fQ) << 6
	if X == 4 {
		at = fS
		goto v
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if fT&192 != 128 {
		N = Y
		goto c
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(K)+5)))
	if fU&192 != 128 {
		N = Y
		goto c
	}
	mD = int32(*(*int8)(unsafe.Add(a, uint32(K)+6)))
	if -65 < mD {
		N = Y
		goto c
	}
	fV = 63
	fW = 6
	at = (fU&fV | (fT<<(uint(fW)%32)&4032 | (fR&fV|fS)<<12)) << (uint(fW) % 32)
v:
	if X != 2 {
		goto Q
	}
	if uint32(at) <= 127 {
		goto Q
	}
	au = aX
	goto e
eb:
	L = fH & 255
	if L&224 != 192 {
		goto ed
	}
	X = 2
	fL = L & 31
ee:
	Y = 0
	aX = K + X
	if uint32(ds) < uint32(aX) {
		N = Y
		goto c
	}
	if 2 <= uint32(X) {
		goto ec
	}
	au = aX
	goto e
ed:
	mB = base.B2i32(L&248 == 240)
	if L&248 == 240 {
		goto ef
	}
	fI = 0
eg:
	mC = base.B2i32(L&240 == 224)
	if L&240 == 224 {
		goto eh
	}
	dt = fI
ei:
	if L&240 == 224 {
		goto ej
	}
	if L&248 == 240 {
		goto ek
	}
	fJ = 0
el:
	fK = fJ
em:
	if dt != 0 {
		X = dt
		fL = fK
		goto ee
	}
	du = 0
	goto O
ef:
	fI = 4
	goto eg
eh:
	dt = 3
	goto ei
ej:
	fK = L & 15
	goto em
ek:
	fJ = L & 7
	goto el
Q:
	if X != 3 {
		goto en
	}
	if !(uint32(at) <= 2047) {
		au = aX
		goto e
	}
en:
	if X != 4 {
		N = Y
		goto c
	}
	if uint32(at) < 65536 {
		N = Y
		goto c
	}
	au = aX
	goto e
dU:
	dw = 0
	if l&3 == dw {
		aw = l
		goto m
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if mF == 0 {
		goto eo
	}
	ce = l + 1
	if ce&3 == 0 {
		aw = ce
		goto m
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if mG == 0 {
		aZ = ce
		goto n
	}
	cf = l + 2
	if cf&3 == 0 {
		aw = cf
		goto m
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if mH == 0 {
		aZ = cf
		goto n
	}
	fX = 3
	cg = l + fX
	if cg&fX == 0 {
		aw = cg
		goto m
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if mI == 0 {
		aZ = cg
		goto n
	}
	dx = l + 4
	if dx&3 != 0 {
		aZ = dx
		goto n
	}
	aw = dx
m:
	fY = aw - 5
	fZ = aw - 4
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = 4
	f1 = fY + f0
	dy = fZ + f0
	f2 = *(*int32)(unsafe.Add(a, uint32(dy)))
	f3 = -2139062144
	if (16843008-f2|f2)&f3 == f3 {
		fY = f1
		fZ = dy
		goto ep
	}
	f4 = f1
	dz = dy
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = 1
	f6 = f4 + f5
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if mJ != 0 {
		f4 = f6
		dz = dz + f5
		goto eq
	}
	aZ = f6
n:
	dA = aZ - l
er:
	if dA != 0 {
		goto es
	}
et:
	Q = 1
d:
	dD = Q
R:
	if dD == 0 {
		cn = dw
		dS = aY
		co = av
		goto L
	}
	m.StepsLeft = b - 1
	mN = Fn9840(m, l)
	a = m.M
	b = m.StepsLeft
	dE = mN + 1
	m.StepsLeft = b - 1
	ch = Fn9848(m, dE)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		goto S
	}
	if dE == 0 {
		goto S
	}
	base.MemoryCopy(m, ch, l, dE)
S:
	if ch == 0 {
		cn = dw
		dS = aY
		co = av
		goto L
	}
	ci = ch
	goto dV
eo:
	dA = 0
	goto er
es:
	dB = l + dA
	O = l
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if f7 < 0 {
		goto ev
	}
	gc = O + 1
	if uint32(gc) <= uint32(dB) {
		ay = gc
		goto f
	}
	dD = 0
	goto R
f:
	if uint32(ay) < uint32(dB) {
		O = ay
		goto eu
	}
	goto et
ew:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if gd&192 != 128 {
		Q = aa
		goto d
	}
	ge = gb << 6
	if Z == 2 {
		ax = ge
		goto w
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if gf&192 != 128 {
		Q = aa
		goto d
	}
	gg = (gd&63 | ge) << 6
	if Z == 3 {
		ax = gg
		goto w
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	if gh&192 != 128 {
		Q = aa
		goto d
	}
	gi = (gf&63 | gg) << 6
	if Z == 4 {
		ax = gi
		goto w
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if gj&192 != 128 {
		Q = aa
		goto d
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(O)+5)))
	if gk&192 != 128 {
		Q = aa
		goto d
	}
	mM = int32(*(*int8)(unsafe.Add(a, uint32(O)+6)))
	if -65 < mM {
		Q = aa
		goto d
	}
	gl = 63
	gm = 6
	ax = (gk&gl | (gj<<(uint(gm)%32)&4032 | (gh&gl|gi)<<12)) << (uint(gm) % 32)
w:
	if Z != 2 {
		goto T
	}
	if uint32(ax) <= 127 {
		goto T
	}
	ay = a0
	goto f
ev:
	P = f7 & 255
	if P&224 != 192 {
		goto ex
	}
	Z = 2
	gb = P & 31
ey:
	aa = 0
	a0 = O + Z
	if uint32(dB) < uint32(a0) {
		Q = aa
		goto d
	}
	if 2 <= uint32(Z) {
		goto ew
	}
	ay = a0
	goto f
ex:
	mK = base.B2i32(P&248 == 240)
	if P&248 == 240 {
		goto ez
	}
	f8 = 0
eA:
	mL = base.B2i32(P&240 == 224)
	if P&240 == 224 {
		goto eB
	}
	dC = f8
eC:
	if P&240 == 224 {
		goto eD
	}
	if P&248 == 240 {
		goto eE
	}
	f9 = 0
eF:
	ga = f9
eG:
	if dC != 0 {
		Z = dC
		gb = ga
		goto ey
	}
	dD = 0
	goto R
ez:
	f8 = 4
	goto eA
eB:
	dC = 3
	goto eC
eD:
	ga = P & 15
	goto eG
eE:
	f9 = P & 7
	goto eF
T:
	if Z != 3 {
		goto eH
	}
	if !(uint32(ax) <= 2047) {
		ay = a0
		goto f
	}
eH:
	if Z != 4 {
		Q = aa
		goto d
	}
	if uint32(ax) < 65536 {
		Q = aa
		goto d
	}
	ay = a0
	goto f
dW:
	if i&3 == 0 {
		az = i
		goto o
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if mO == 0 {
		goto eI
	}
	cj = i + 1
	if cj&3 == 0 {
		az = cj
		goto o
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if mP == 0 {
		a1 = cj
		goto p
	}
	ck = i + 2
	if ck&3 == 0 {
		az = ck
		goto o
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if mQ == 0 {
		a1 = ck
		goto p
	}
	gn = 3
	cl = i + gn
	if cl&gn == 0 {
		az = cl
		goto o
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if mR == 0 {
		a1 = cl
		goto p
	}
	dF = i + 4
	if dF&3 != 0 {
		a1 = dF
		goto p
	}
	az = dF
o:
	gp = az - 5
	gq = az - 4
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = 4
	gs = gp + gr
	dG = gq + gr
	gt = *(*int32)(unsafe.Add(a, uint32(dG)))
	gu = -2139062144
	if (16843008-gt|gt)&gu == gu {
		gp = gs
		gq = dG
		goto eJ
	}
	gv = gs
	dH = dG
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = 1
	gx = gv + gw
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if mS != 0 {
		gv = gx
		dH = dH + gw
		goto eK
	}
	a1 = gx
p:
	gy = a1 - i
eL:
	af = gy
	goto dX
eI:
	gy = 0
	goto eL
dY:
	dI = i + af
	R = i
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if gz < 0 {
		goto eN
	}
	gE = R + 1
	if uint32(gE) <= uint32(dI) {
		aB = gE
		goto g
	}
	cm = 0
	goto N
g:
	if uint32(aB) < uint32(dI) {
		R = aB
		goto eM
	}
	goto dZ
eO:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if gF&192 != 128 {
		T = ac
		goto b
	}
	gG = gD << 6
	if ab == 2 {
		aA = gG
		goto x
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if gH&192 != 128 {
		T = ac
		goto b
	}
	gI = (gF&63 | gG) << 6
	if ab == 3 {
		aA = gI
		goto x
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	if gJ&192 != 128 {
		T = ac
		goto b
	}
	gK = (gH&63 | gI) << 6
	if ab == 4 {
		aA = gK
		goto x
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if gL&192 != 128 {
		T = ac
		goto b
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	if gM&192 != 128 {
		T = ac
		goto b
	}
	mV = int32(*(*int8)(unsafe.Add(a, uint32(R)+6)))
	if -65 < mV {
		T = ac
		goto b
	}
	gN = 63
	gO = 6
	aA = (gM&gN | (gL<<(uint(gO)%32)&4032 | (gJ&gN|gK)<<12)) << (uint(gO) % 32)
x:
	if ab != 2 {
		goto U
	}
	if uint32(aA) <= 127 {
		goto U
	}
	aB = a2
	goto g
eN:
	S = gz & 255
	if S&224 != 192 {
		goto eP
	}
	ab = 2
	gD = S & 31
eQ:
	ac = 0
	a2 = R + ab
	if uint32(dI) < uint32(a2) {
		T = ac
		goto b
	}
	if 2 <= uint32(ab) {
		goto eO
	}
	aB = a2
	goto g
eP:
	mT = base.B2i32(S&248 == 240)
	if S&248 == 240 {
		goto eR
	}
	gA = 0
eS:
	mU = base.B2i32(S&240 == 224)
	if S&240 == 224 {
		goto eT
	}
	dJ = gA
eU:
	if S&240 == 224 {
		goto eV
	}
	if S&248 == 240 {
		goto eW
	}
	gB = 0
eX:
	gC = gB
eY:
	if dJ != 0 {
		ab = dJ
		gD = gC
		goto eQ
	}
	cm = 0
	goto N
eR:
	gA = 4
	goto eS
eT:
	dJ = 3
	goto eU
eV:
	gC = S & 15
	goto eY
eW:
	gB = S & 7
	goto eX
U:
	if ab != 3 {
		goto eZ
	}
	if !(uint32(aA) <= 2047) {
		aB = a2
		goto g
	}
eZ:
	if ab != 4 {
		T = ac
		goto b
	}
	if uint32(aA) < 65536 {
		T = ac
		goto b
	}
	aB = a2
	goto g
d0:
	gQ = gP
	goto d1
d2:
	base.MemoryCopy(m, a3, i, af)
	goto d3
dI:
	gS = 0
	mZ = m.G1
	if mZ == 2 {
		goto e0
	}
	gT = gS
e1:
	m6 = m.G1
	if m6 == 2 {
		goto e2
	}
	gU = gS
e3:
	nd = m.G1
	if nd == 0 {
		goto e4
	}
	dL = gT
e5:
	nf = m.G1
	gV = 0
	if base.B2i32(nf == gV)|base.B2i32(gU == gV) != 0 {
		goto e6
	}
e7:
	ni = m.G1
	if ni == 0 {
		goto e8
	}
e9:
	nt = m.G1
	if nt == 1 {
		g5 = b7
		g6 = 0
		goto M
	}
	goto dJ
e0:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 4
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	gT = m5
	goto e1
fa:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = 0
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	gW = 4
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + gW
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = dL
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + gW
	goto e9
e2:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 4
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	gU = nc
	goto e3
e4:
	ne = m.G0
	aC = ne - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = 832
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 16864977
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(aC))) = 16789877
	dL = aC
	goto e5
e6:
	m.StepsLeft = b - 1
	ng = Fn9809(m, 18694048, 17011899, dL)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		goto fa
	}
	goto e7
e8:
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	gX = 0
	nw = m.G1
	if nw == 2 {
		goto fb
	}
	gY = gX
fc:
	nD = m.G1
	if nD == 2 {
		goto fd
	}
	gZ = gX
fe:
	nK = m.G1
	if nK == 0 {
		goto ff
	}
	dN = gY
fg:
	nM = m.G1
	g0 = 0
	if base.B2i32(nM == g0)|base.B2i32(gZ == g0) != 0 {
		goto fh
	}
fi:
	nP = m.G1
	if nP == 0 {
		goto fj
	}
fk:
	g2 = 1
	n0 = m.G1
	if n0 == g2 {
		g5 = dM
		g6 = g2
		goto M
	}
	goto dN
fb:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 4
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	gY = nC
	goto fc
fl:
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = 0
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	g1 = 4
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + g1
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = dN
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + g1
	goto fk
fd:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 4
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	gZ = nJ
	goto fe
ff:
	nL = m.G0
	aD = nL - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = 833
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 16864977
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(aD))) = 16867738
	dN = aD
	goto fg
fh:
	m.StepsLeft = b - 1
	nN = Fn9809(m, 18694048, 17011899, dN)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		goto fl
	}
	goto fi
fj:
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	g3 = dO
	goto dQ
dR:
	if co != 0 {
		goto fm
	}
fn:
	g4 = 0
	if cn == g4 {
		a4 = g4
		goto j
	}
	m.StepsLeft = b - 1
	Fn9849(m, cn)
	a = m.M
	b = m.StepsLeft
	dT = 0
	goto u
fm:
	m.StepsLeft = b - 1
	Fn9849(m, co)
	a = m.M
	b = m.StepsLeft
	goto fn
a3:
	if cq == 0 {
		dU = cq
		dV = l
		dW = V
		dX = o
		dY = W
		dZ = ak
		d0 = k
		d1 = i
		d2 = ae
		d3 = n
		goto bk
	}
	cr = c + 12
	goto a4
a5:
	m.StepsLeft = b - 1
	oh = Fn587(m, k, cr)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		r = e
		s = cr
		t = l
		u = V
		v = o
		w = W
		x = ak
		y = k
		z = c
		A = i
		B = ae
		C = n
		D = 9
		goto a
	}
	cs = oh
	goto a6
a7:
	if cs == 0 {
		g7 = e
		g8 = cs
		g9 = l
		ha = V
		hb = o
		hc = W
		hd = ak
		d4 = k
		cu = c
		he = i
		hf = ae
		hg = n
		goto bq
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return e
a8:
	m.StepsLeft = b - 1
	Fn4020(m, e, 16826116)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		r = e
		s = a5
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		y = bb
		z = c
		A = bc
		B = bd
		C = be
		D = 10
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	Fn3996(m, aE, 5)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		r = e
		s = aE
		t = bf
		u = bg
		v = bh
		w = bi
		x = bj
		y = bk
		z = c
		A = bl
		B = bm
		C = bn
		D = 11
		goto a
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	Fn3996(m, aF, 5)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		r = e
		s = bo
		t = aF
		u = bp
		v = bq
		w = br
		x = bs
		y = bt
		z = c
		A = bu
		B = bv
		C = bw
		D = 12
		goto a
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	Fn3996(m, aG, 5)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		r = e
		s = bx
		t = by
		u = aG
		v = bz
		w = bA
		x = bB
		y = bC
		z = c
		A = bD
		B = bE
		C = bF
		D = 13
		goto a
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	ox = *(*int32)(unsafe.Add(a, _consts[16]))
	ct = ox
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn3993(m, ct, 16789692, 0)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		r = ct
		s = dU
		t = dV
		u = dW
		v = dX
		w = dY
		x = dZ
		y = d0
		z = c
		A = d1
		B = d2
		C = d3
		D = 14
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	oC = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	*(*int32)(unsafe.Add(a, uint32(cu))) = oC
	oD = *(*int32)(unsafe.Add(a, _consts[16]))
	d5 = oD
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn3993(m, d5, 16819710, cu)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		r = d5
		s = g8
		t = g9
		u = ha
		v = hb
		w = hc
		x = hd
		y = d4
		z = cu
		A = he
		B = hf
		C = hg
		D = 15
		goto a
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, fY, fZ, f0, f1, f2, x, f3, f4, f5, f6, f7, f8, f9, ga, gb int32
	var gc, c, P, Q, y, dC, dD, dE, dF, dG, dH, gd, ge, gf, gg, gh int32
	var gi, gj, f, gk, cu, a3, gl, gm, dI, cv, a4, cw, dJ, cx, cy, R int32
	var S, gn, cz, dK, a5, cA, dL, cB, cC, dM, dN, dO, gp, dP, dQ, dR int32
	var dS, as, B, t, d, e, a6, gq, gr, dT, gs, dU, dV, dW, dX, T int32
	var U, v, gt, gu, gv, a7, at, gw, dY, gx, gy, gz, a8, gA, dZ, gB int32
	var gC, gD, gE, gF, a9, gG, gH, gI, gJ, ba, cD, cE, d0, gK, gL, gM int32
	var gN, gO, gP, gQ, d1, gR, gS, cF, gT, d2, gU, gV, d3, gW, gX, gY int32
	var gZ, g0, g1, g2, bb, g3, g4, g5, d4, d5, g6, au, g7, g8, g9, bc int32
	var av, aw, ha, d6, hb, hc, d7, hd, he, d8, cG, hf, ax, hg, hh, hi int32
	var hj, hk, V, hl, hm, hn, ho, hp, hq, q, H, d9, ea, eb, ec, hr int32
	var hs, ht, hu, hv, hw, hx, ay, hy, hz, ed, ee, ef, D, W, bd, az int32
	var hA, be, hB, hC, aA, X, hD, eg, hE, hF, aB, hG, hH, eh, hI, bf int32
	var hJ, hK, bg, hL, ei, hM, hN, cH, hO, hP, hQ, hR, ej, ek, el, em int32
	var hS, en, eo, ep, eq, hT, hU, cI, hV, hW, hX, bh, bi, bj, bk, bl int32
	var bm, hY, hZ, h0, h1, h2, h3, Y, h4, h5, h6, h7, h8, cJ, cK, er int32
	var Z, h9, es, ia, ib, bn, aC, bo, ic, id, ie, ig, bp, ih, et, ii int32
	var ij, ik, il, im, bq, in, io, ip, iq, br, cL, cM, eu, ir, is, it int32
	var iu, iv, iw, ix, ev, iy, iz, cN, iA, ew, iB, iC, ex, iD, iE, iF int32
	var iG, iH, iI, iJ, bs, iK, iL, iM, ey, iN, aD, iO, iP, iQ, bt, aE int32
	var aF, iR, ez, iS, iT, eA, iU, iV, eB, cO, iW, aG, iX, iY, iZ, i0 int32
	var i1, aa, i2, i3, i4, i5, i6, i7, r, I, eC, eD, eE, eF, i8, i9 int32
	var ja, jb, jc, jd, je, aH, jf, jg, eG, eH, eI, E, ab, bu, aI, jh int32
	var bv, ji, jj, aJ, ac, jk, eJ, jl, jm, aK, jn, jo, eK, jp, bw, jq int32
	var jr, bx, js, eL, jt, ju, cP, jv, jw, jx, jy, eM, eN, eO, eP, jz int32
	var eQ, eR, eS, eT, jA, jB, cQ, jC, jD, jE, by, bz, bA, bB, bC, bD int32
	var jF, jG, jH, jI, jJ, jK, ad, jL, jM, jN, jO, jP, bE, bF, bG, bH int32
	var ae, jQ, af, jR, jS, ag, bI, jT, eU, bJ, jU, aL, bK, cR, jV, jW int32
	var jX, jY, jZ, j0, cS, j1, j2, j3, bL, cT, cU, j4, j5, j6, j7, j8 int32
	var j9, ka, kb, eV, eW, kc, kd, eX, ke, kf, kg, kh, ki, kj, kk, cV int32
	var kl, km, kn, eY, ko, bM, kp, kq, kr, ah, cW, aM, F, ks, bN, kt int32
	var ku, eZ, bO, J, w, kv, e0, kw, bP, cX, kx, cY, ky, kz, kA, kB int32
	var kC, aN, kD, kE, kF, kG, kH, aO, bQ, aP, e1, cZ, kI, kJ, kK, kL int32
	var kM, kN, kO, bR, kP, kQ, c0, aQ, kR, e2, kS, kT, bS, kU, kV, kW int32
	var aR, bT, kX, e3, kY, kZ, e4, k0, c1, k1, c2, k2, k3, e5, k4, k5 int32
	var k6, k7, k8, c3, c4, c5, c6, k9, la, lb, lc, ld, le, aS, lf, lg int32
	var lh, li, lj, aT, K, lk, ll, lm, ln, ai, lo, lp, aj, bU, lq, e6 int32
	var bV, lr, aU, bW, c7, ls, lt, lu, lv, lw, lx, c8, ly, lz, lA, bX int32
	var c9, da, lB, lC, lD, lE, lF, lG, lH, lI, e7, e8, lJ, lK, e9, lL int32
	var lM, lN, lO, lP, lQ, lR, db, lS, lT, lU, fa, lV, bY, lW, lX, fb int32
	var dc, fc, dd, de, fd, lY, df, fe, lZ, ff, l4, fg, l5, bZ, b0, b1 int32
	var l6, l7, l8, l9, ma, mb, dg, mc, md, me, b2, dh, di, mf, mg, mh int32
	var mi, mj, mk, ml, mm, fh, fi, mn, mo, fj, mp, mq, mr, ms, mt, mu int32
	var mv, dj, mw, mx, my, fk, mz, dk, mA, dl, dm, fl, dn, b3, do, fm int32
	var mB, mC, fn, fo, fp, fq, fr, fs, ft, mD, mE, fu, fv, dp, b4, b5 int32
	var aV, b6, dq, mF, mG, b7, b8, mH, mI, mJ, fw, mK, b9, dr, ds, L int32
	var ca, cb, dt, cc, mL, du, mM, u, dv, dw, N, ak, al, aW, am, mN int32
	var mO, mP, cd, an, mQ, mR, mS, mT, ce, mU, fx, mV, mW, mX, mY, mZ int32
	var cf, m0, m1, m2, m3, cg, dx, dy, fy, m4, m5, m6, m7, m8, m9, na int32
	var fz, nb, nc, dz, nd, fA, ne, nf, fB, ng, nh, ni, nj, nk, nl, nm int32
	var ch, nn, no, np, fC, nq, ci, nr, ns, nt, cj, aX, nu, fD, nv, nw int32
	var nx, ny, nz, nA, aY, nB, nC, nD, nE, nF, ao, nG, nH, nI, nJ, nK int32
	var nL, s, O, fE, fF, fG, fH, nM, nN, nO, nP, nQ, nR, nS, aZ, nT int32
	var nU, fI, fJ, fK, G, ap, ck, a0, nV, cl, nW, nX, a1, aq, nY, fL int32
	var nZ, n0, a2, n1, n2, fM, n3, cm, n4, n5, cn, n6, fN, n7, n8, dA int32
	var n9, oa, ob, oc, fO, fP, fQ, fR, od, fS, fT, fU, fV, oe, of, dB int32
	var og, oh, oi, co, cp, cq, cr, cs, ct, oj, ok, ol, om, on, oo, ar int32
	var op, oq, or, os, ot, fW, ou, fX, z, ov, g, h, i, j, k, l int32
	var n, o, p, ow, ox, oy, oz, oA, oB, A, oC, oD, oE int32
	_, _, _, _, _ = hQ, jx, k4, nv, ob
	C = 0
	fY = m.G1
	if fY == 2 {
		goto x
	}
	c = l0
	P = l1
	Q = l2
	y = l3
	dC = C
	dD = C
	dE = C
	dF = C
	dG = C
	dH = C
y:
	gd = m.G1
	if gd == 2 {
		goto z
	}
	f = C
A:
	gk = m.G1
	if gk == 0 {
		goto B
	}
	dS = C
	as = dC
	B = dD
	t = dE
	d = dF
	e = dG
	a6 = dH
C:
	gq = m.G1
	if gq == 0 {
		goto D
	}
	T = y
	U = as
	v = a6
E:
	gt = m.G1
	if gt == 0 {
		goto F
	}
	a7 = P
	at = Q
G:
	gw = m.G1
	dY = 0
	if base.B2i32(gw == dY)|base.B2i32(f == dY) != 0 {
		goto H
	}
I:
	gy = m.G1
	if gy == 0 {
		goto J
	}
	a8 = a7
K:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
	au = T
M:
	g7 = m.G1
	if g7 == 0 {
		goto N
	}
	bc = a8
	av = at
	aw = U
O:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
	d7 = bc
Q:
	hd = m.G1
	if hd == 0 {
		goto R
	}
	cG = d7
S:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(f == 3) != 0 {
		goto T
	}
U:
	h8 = m.G1
	if h8 == 0 {
		z = e
		goto b
	}
	cJ = cG
	cK = av
	er = au
	Z = aw
V:
	h9 = m.G1
	if h9 == 0 {
		goto W
	}
	bn = cJ
	aC = cK
	bo = er
X:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
Z:
	ie = m.G1
	if ie == 0 {
		goto aa
	}
	bp = bn
ab:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
	aD = bo
ad:
	iO = m.G1
	if iO == 0 {
		goto ae
	}
	bt = bp
	aE = aC
	aF = Z
af:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
	eA = bt
ah:
	iU = m.G1
	if iU == 0 {
		goto ai
	}
	cO = eA
aj:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	jP = m.G1
	if jP == 0 {
		z = e
		goto b
	}
	bE = cO
	bF = aE
	bG = aD
	bH = aF
	ae = v
g:
	jQ = m.G1
	if jQ != 0 {
		goto am
	}
	af = base.B2i32(bF == 0)
an:
	jR = m.G1
	if jR == 0 {
		goto ao
	}
	aL = bE
	bK = bG
	cR = bH
ap:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
	bM = ae
ar:
	kp = m.G1
	if kp == 0 {
		goto as
	}
	ah = aL
	cW = bK
	aM = cR
	F = bM
at:
	ks = m.G1
	if ks != 0 {
		goto au
	}
	bN = base.B2i32(B < 128)
av:
	kt = m.G1
	if kt == 0 {
		goto aw
	}
	bO = bN
	J = cW
	w = d
ax:
	kv = m.G1
	if kv == 0 {
		goto ay
	}
	bP = ah
	cX = bO
az:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(f == 9) != 0 {
		goto aA
	}
aB:
	lj = m.G1
	if lj == 0 {
		z = e
		goto b
	}
	aT = bP
	K = cX
h:
	lk = m.G1
	if lk == 0 {
		goto aC
	}
aD:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(f == 10) != 0 {
		goto aE
	}
	ai = e
aF:
	lo = m.G1
	if lo == 0 {
		goto aG
	}
	aU = aT
	bW = J
	c7 = aM
aH:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(f == 11) != 0 {
		goto aI
	}
	bY = bW
aJ:
	lW = m.G1
	if lW == 0 {
		goto aK
	}
	fb = aU
	dc = K
	fc = bY
	dd = c7
	de = w
	fd = ai
aL:
	lY = m.G1
	if lY == 0 {
		goto aM
	}
	bZ = fb
	b0 = fc
	b1 = fd
aN:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(f == 12) != 0 {
		goto aO
	}
	dk = bZ
aP:
	mA = m.G1
	if mA == 0 {
		goto aQ
	}
	dl = dk
	dm = dc
	fl = b0
	dn = dd
	b3 = de
	do = b1
	fm = F
aR:
	mB = m.G1
	if mB == 0 {
		goto aS
	}
	fn = dl
	fo = dm
	fp = fl
	fq = dn
	fr = b3
	fs = do
	ft = fm
aT:
	mD = m.G1
	if mD == 0 {
		goto aU
	}
	fu = fp
aV:
	fv = fn
	dp = fo
	b4 = fu
	b5 = fq
	aV = fr
	b6 = fs
	dq = ft
aW:
	mF = m.G1
	if mF == 0 {
		goto aX
	}
	b7 = c
	b8 = fv
aY:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(f == 13) != 0 {
		goto aZ
	}
	fw = b7
a0:
	mK = m.G1
	if mK == 0 {
		goto a1
	}
	b9 = fw
	dr = b8
	ds = dp
	L = b4
	ca = b5
	cb = aV
	dt = b6
	cc = dq
i:
	mL = m.G1
	if mL == 0 {
		goto a2
	}
	u = b9
	dv = dr
	dw = ds
	N = L
	ak = ca
	al = cb
	aW = dt
	am = cc
j:
	mN = m.G1
	if mN == 0 {
		goto a3
	}
	cd = dv
	an = dw
a4:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(f == 14) != 0 {
		goto a5
	}
a6:
	mS = m.G1
	if mS == 0 {
		goto a7
	}
	ce = cd
a8:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(f == 15) != 0 {
		goto a9
	}
	ci = ak
ba:
	nr = m.G1
	if nr == 0 {
		goto bb
	}
	cj = ce
	aX = aW
bc:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(f == 16) != 0 {
		goto bd
	}
be:
	nx = m.G1
	if nx == 0 {
		goto bf
	}
bg:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(f == 17) != 0 {
		goto bh
	}
bi:
	ot = m.G1
	if ot == 0 {
		goto bj
	}
	fX = aX
bk:
	z = fX
b:
	ov = m.G1
	if ov == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 40
	f2 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(x)))
	f4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ga = *(*int32)(unsafe.Add(a, uint32(x)+28))
	gb = *(*int32)(unsafe.Add(a, uint32(x)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(x)+36))
	c = f3
	P = f4
	Q = f5
	y = f6
	dC = f7
	dD = gc
	dE = f8
	dF = f9
	dG = ga
	dH = gb
	goto y
a:
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = p
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA + 4
	oB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = B
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE + 40
	m.StepsLeft = b
	return 0
z:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	f = gj
	goto A
B:
	cu = m.G0
	a3 = cu + -64
	m.G0 = a3
	if y != 0 {
		goto bm
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cv = dI
	a4 = gm - dI
bn:
	*(*int32)(unsafe.Add(a, uint32(a3)+60)) = a4
	cw = 16
	dJ = cu + -8
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(dJ))) = cx
	if a4 != 0 {
		goto bo
	}
	dM = cx
	dN = cx
bp:
	*(*int32)(unsafe.Add(a, uint32(cu+-4))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(a3)+60))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dP = dO + gp
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dP
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dS = base.B2i32(dR == dQ)
	as = dP
	B = dM
	t = a3
	d = dO
	e = base.B2i32(y == dQ)
	a6 = dR
	goto C
bm:
	gl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cv = gl
	a4 = 4
	goto bn
bo:
	cy = a4
	R = 0
	S = cv
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cz = int32(*(*int8)(unsafe.Add(a, uint32(gn)+uint32(_consts[17]))))
	if cz == -1 {
		goto bq
	}
	if cw <= cz {
		goto br
	}
	dK = cw * R
	a5 = dK + cz
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(cw)*base.I64_extend_i32_u(R))>>32) == 0)&base.B2i32(uint32(dK) <= uint32(a5)) == 0 {
		goto bs
	}
bt:
	cA = S + 1
	if cy < 0 {
		R = a5
		S = cA
		goto k
	}
	dL = cy - 1
	if dL != 0 {
		cy = dL
		R = a5
		S = cA
		goto k
	}
	cB = a5
	cC = cA
l:
	dM = cB
	dN = cC - cv
	goto bp
bq:
	cB = R
	cC = S
	goto l
br:
	cB = R
	cC = S
	goto l
bs:
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 1
	goto bt
D:
	if dS != 0 {
		goto m
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if gr != 0 {
		goto m
	}
	dT = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gs = base.B2i32(dT == 7)
	if dT == 7 {
		bE = P
		bF = Q
		bG = y
		bH = as
		ae = gs
		goto g
	}
m:
	if y == 0 {
		goto bu
	}
	dV = base.B2i32(uint32(d) <= 3)
	if uint32(d) <= 3 {
		u = c
		dv = P
		dw = Q
		N = y
		ak = y
		al = d
		aW = e
		am = dV
		goto j
	}
	dW = y
	dX = dV
bv:
	T = base.B2i32(B < 1114112)
	U = dW
	v = dX
	goto E
bu:
	dU = base.B2i32(4294967290 <= uint32(d-7))
	if 4294967290 <= uint32(d-7) {
		dW = as
		dX = dU
		goto bv
	}
	u = c
	dv = P
	dw = Q
	N = y
	ak = as
	al = d
	aW = e
	am = dU
	goto j
F:
	if T != 0 {
		cJ = P
		cK = Q
		er = T
		Z = U
		goto V
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gv = *(*int32)(unsafe.Add(a, _consts[14]))
	a7 = gv
	at = gu - U
	goto G
H:
	m.StepsLeft = b - 1
	Fn916(m, c, a7, at)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		g = c
		h = a7
		i = at
		j = T
		k = U
		l = d
		n = e
		o = v
		p = 0
		goto a
	}
	goto I
J:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+156))
	a8 = gz
	goto K
L:
	dZ = 0
	gB = m.G1
	if gB == 2 {
		goto bw
	}
	ba = 16967976
	cD = 37
	cE = a8
	d0 = dZ
bx:
	gK = m.G1
	if gK == 2 {
		goto by
	}
	d1 = dZ
bz:
	gR = m.G1
	if gR == 0 {
		goto bA
	}
	cF = d0
bB:
	gT = m.G1
	d2 = 0
	if base.B2i32(gT == d2)|base.B2i32(d1 == d2) != 0 {
		goto bC
	}
	d3 = ba
bD:
	gW = m.G1
	if gW == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d5 = 1
	g6 = m.G1
	if g6 == d5 {
		g = c
		h = a8
		i = at
		j = T
		k = U
		l = d
		n = e
		o = v
		p = d5
		goto a
	}
	au = d4
	goto M
bw:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(a9)))
	gH = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = gG
	cD = gH
	cE = gI
	d0 = gJ
	goto bx
bF:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = 0
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cF
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 16
	d4 = 0
	goto n
by:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	d1 = gQ
	goto bz
bA:
	gS = *(*int32)(unsafe.Add(a, _consts[18]))
	cF = gS
	goto bB
bC:
	m.StepsLeft = b - 1
	gU = Fn7527(m, cF, ba, cD, cE)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto bF
	}
	d3 = gU
	goto bD
bE:
	d4 = d3
	goto n
N:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = au
	g9 = *(*int32)(unsafe.Add(a, _consts[19]))
	bc = g9
	av = t + 16
	aw = g8
	goto O
P:
	d6 = 1
	m.StepsLeft = b - 1
	hb = Fn8625(m, aw, bc, d6, av)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == d6 {
		g = c
		h = bc
		i = av
		j = au
		k = aw
		l = d
		n = e
		o = v
		p = 2
		goto a
	}
	d7 = hb
	goto Q
R:
	he = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	d8 = he | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(d8)
	cG = d8
	goto S
T:
	ax = 0
	hg = m.G1
	if hg == 2 {
		goto bG
	}
	q = c
	H = 321
	d9 = ax
	ea = ax
	eb = ax
	ec = ax
bH:
	hr = m.G1
	if hr == 2 {
		goto bI
	}
	ay = ax
bJ:
	hy = m.G1
	if hy == 0 {
		goto bK
	}
	D = d9
	W = ea
	bd = eb
	az = ec
bL:
	hA = m.G1
	if hA == 0 {
		goto bM
	}
	be = bd
bN:
	hB = m.G1
	if hB == 0 {
		goto bO
	}
	aA = W
	X = be
bP:
	hD = m.G1
	eg = 0
	if base.B2i32(hD == eg)|base.B2i32(ay == eg) != 0 {
		goto bQ
	}
	aB = D
bR:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(ay == 1) != 0 {
		goto bS
	}
	bf = aA
bT:
	hJ = m.G1
	if hJ == 0 {
		goto bU
	}
	bg = H
bV:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(ay == 2) != 0 {
		goto bW
	}
	cH = aB
bX:
	hO = m.G1
	if hO == 0 {
		goto bY
	}
bZ:
	ej = bg
	ek = cH
	el = bf
	em = X
b0:
	hS = m.G1
	if hS == 0 {
		goto b1
	}
	en = ej
	eo = ek
	ep = el
	eq = em
b2:
	hT = m.G1
	if hT == 0 {
		goto b3
	}
	cI = q
b4:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(ay == 3) != 0 {
		goto b5
	}
b6:
	hX = m.G1
	if hX == 0 {
		goto b7
	}
o:
	h7 = m.G1
	if h7 == 1 {
		g = c
		h = cG
		i = av
		j = au
		k = aw
		l = d
		n = e
		o = v
		p = 3
		goto a
	}
	goto U
bG:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 24
	hk = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(V)))
	hm = *(*int32)(unsafe.Add(a, uint32(V)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(V)+16))
	hp = *(*int32)(unsafe.Add(a, uint32(V)+20))
	hq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	q = hl
	H = hq
	d9 = hm
	ea = hn
	eb = ho
	ec = hp
	goto bH
c:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = bm
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bh
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = az
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 24
	goto o
bI:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	ay = hx
	goto bJ
bK:
	hz = m.G0
	ed = hz - 16
	m.G0 = ed
	ee = *(*int32)(unsafe.Add(a, uint32(q)+48))
	ef = *(*int32)(unsafe.Add(a, uint32(q)+40))
	D = ee
	W = ef
	bd = base.B2i32(uint32(ef) < uint32(ee))
	az = ed
	goto bL
bM:
	if bd != 0 {
		en = H
		eo = D
		ep = W
		eq = bd
		goto b2
	}
	be = base.B2i32(uint32(W) <= uint32(D))
	goto bN
bO:
	if be != 0 {
		ej = H
		ek = D
		el = W
		em = be
		goto b0
	}
	hC = *(*int32)(unsafe.Add(a, uint32(q)+156))
	aA = W - D
	X = hC
	goto bP
bQ:
	m.StepsLeft = b - 1
	hE = Fn7546(m, D, aA, X)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		bh = q
		bi = H
		bj = D
		bk = aA
		bl = X
		bm = 0
		goto c
	}
	aB = hE
	goto bR
bS:
	m.StepsLeft = b - 1
	hH = Fn625(m, H)
	a = m.M
	b = m.StepsLeft
	eh = 1
	hI = m.G1
	if hI == eh {
		bh = q
		bi = H
		bj = aB
		bk = aA
		bl = X
		bm = eh
		goto c
	}
	bf = hH
	goto bT
bU:
	hK = *(*int32)(unsafe.Add(a, uint32(q)+256))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB
	bg = hK
	goto bV
bW:
	ei = 1
	m.StepsLeft = b - 1
	hM = Fn8625(m, bg, bf, ei, az)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == ei {
		bh = q
		bi = bg
		bj = aB
		bk = bf
		bl = X
		bm = 2
		goto c
	}
	cH = hM
	goto bX
bY:
	hP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	hQ = Fn6356(m, q, hP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+268)) = cH
	hR = *(*int32)(unsafe.Add(a, uint32(q)+40))
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = hR
	goto bZ
b1:
	m.G0 = az + 16
	goto o
b3:
	hU = *(*int32)(unsafe.Add(a, _consts[16]))
	cI = hU
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn3993(m, cI, 16852553, 0)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		bh = cI
		bi = en
		bj = eo
		bk = ep
		bl = eq
		bm = 3
		goto c
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	es = base.B2i32(B&-2048 != 55296)
	if B&-2048 != 55296 {
		bE = cJ
		bF = cK
		bG = es
		bH = Z
		ae = v
		goto g
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ib = *(*int32)(unsafe.Add(a, _consts[14]))
	bn = ib
	aC = ia - Z
	bo = es
	goto X
Y:
	m.StepsLeft = b - 1
	Fn916(m, c, bn, aC)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		g = c
		h = bn
		i = aC
		j = bo
		k = Z
		l = d
		n = e
		o = v
		p = 4
		goto a
	}
	goto Z
aa:
	ig = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bp = ig
	goto ab
ac:
	et = 0
	ii = m.G1
	if ii == 2 {
		goto b8
	}
	br = 16789081
	cL = 25
	cM = bp
	eu = et
b9:
	ir = m.G1
	if ir == 2 {
		goto ca
	}
	ev = et
cb:
	iy = m.G1
	if iy == 0 {
		goto cc
	}
	cN = eu
cd:
	iA = m.G1
	ew = 0
	if base.B2i32(iA == ew)|base.B2i32(ev == ew) != 0 {
		goto ce
	}
	ex = br
cf:
	iD = m.G1
	if iD == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iN = m.G1
	if iN == 1 {
		g = c
		h = bp
		i = aC
		j = bo
		k = Z
		l = d
		n = e
		o = v
		p = 5
		goto a
	}
	aD = ey
	goto ad
b8:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 16
	im = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(bq)))
	io = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = in
	cL = io
	cM = ip
	eu = iq
	goto b9
ch:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = br
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = cN
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 16
	ey = 0
	goto p
ca:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	ev = ix
	goto cb
cc:
	iz = *(*int32)(unsafe.Add(a, _consts[18]))
	cN = iz
	goto cd
ce:
	m.StepsLeft = b - 1
	iB = Fn7527(m, cN, br, cL, cM)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto ch
	}
	ex = iB
	goto cf
cg:
	ey = ex
	goto p
ae:
	iP = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = aD
	iQ = *(*int32)(unsafe.Add(a, _consts[19]))
	bt = iQ
	aE = t + 32
	aF = iP
	goto af
ag:
	ez = 1
	m.StepsLeft = b - 1
	iS = Fn8625(m, aF, bt, ez, aE)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == ez {
		g = c
		h = bt
		i = aE
		j = aD
		k = aF
		l = d
		n = e
		o = v
		p = 6
		goto a
	}
	eA = iS
	goto ah
ai:
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	eB = iV | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(eB)
	cO = eB
	goto aj
ak:
	aG = 0
	iX = m.G1
	if iX == 2 {
		goto ci
	}
	r = c
	I = 321
	eC = aG
	eD = aG
	eE = aG
	eF = aG
cj:
	i8 = m.G1
	if i8 == 2 {
		goto ck
	}
	aH = aG
cl:
	jf = m.G1
	if jf == 0 {
		goto cm
	}
	E = eC
	ab = eD
	bu = eE
	aI = eF
cn:
	jh = m.G1
	if jh == 0 {
		goto co
	}
	bv = bu
cp:
	ji = m.G1
	if ji == 0 {
		goto cq
	}
	aJ = ab
	ac = bv
cr:
	jk = m.G1
	eJ = 0
	if base.B2i32(jk == eJ)|base.B2i32(aH == eJ) != 0 {
		goto cs
	}
	aK = E
ct:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(aH == 1) != 0 {
		goto cu
	}
	bw = aJ
cv:
	jq = m.G1
	if jq == 0 {
		goto cw
	}
	bx = I
cx:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(aH == 2) != 0 {
		goto cy
	}
	cP = aK
cz:
	jv = m.G1
	if jv == 0 {
		goto cA
	}
cB:
	eM = bx
	eN = cP
	eO = bw
	eP = ac
cC:
	jz = m.G1
	if jz == 0 {
		goto cD
	}
	eQ = eM
	eR = eN
	eS = eO
	eT = eP
cE:
	jA = m.G1
	if jA == 0 {
		goto cF
	}
	cQ = r
cG:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(aH == 3) != 0 {
		goto cH
	}
cI:
	jE = m.G1
	if jE == 0 {
		goto cJ
	}
q:
	jO = m.G1
	if jO == 1 {
		g = c
		h = cO
		i = aE
		j = aD
		k = aF
		l = d
		n = e
		o = v
		p = 7
		goto a
	}
	goto al
ci:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 24
	i1 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	i3 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	i7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	r = i2
	I = i7
	eC = i3
	eD = i4
	eE = i5
	eF = i6
	goto cj
d:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = bD
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = by
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = aI
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 24
	goto q
ck:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	aH = je
	goto cl
cm:
	jg = m.G0
	eG = jg - 16
	m.G0 = eG
	eH = *(*int32)(unsafe.Add(a, uint32(r)+48))
	eI = *(*int32)(unsafe.Add(a, uint32(r)+40))
	E = eH
	ab = eI
	bu = base.B2i32(uint32(eI) < uint32(eH))
	aI = eG
	goto cn
co:
	if bu != 0 {
		eQ = I
		eR = E
		eS = ab
		eT = bu
		goto cE
	}
	bv = base.B2i32(uint32(ab) <= uint32(E))
	goto cp
cq:
	if bv != 0 {
		eM = I
		eN = E
		eO = ab
		eP = bv
		goto cC
	}
	jj = *(*int32)(unsafe.Add(a, uint32(r)+156))
	aJ = ab - E
	ac = jj
	goto cr
cs:
	m.StepsLeft = b - 1
	jl = Fn7546(m, E, aJ, ac)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		by = r
		bz = I
		bA = E
		bB = aJ
		bC = ac
		bD = 0
		goto d
	}
	aK = jl
	goto ct
cu:
	m.StepsLeft = b - 1
	jo = Fn625(m, I)
	a = m.M
	b = m.StepsLeft
	eK = 1
	jp = m.G1
	if jp == eK {
		by = r
		bz = I
		bA = aK
		bB = aJ
		bC = ac
		bD = eK
		goto d
	}
	bw = jo
	goto cv
cw:
	jr = *(*int32)(unsafe.Add(a, uint32(r)+256))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK
	bx = jr
	goto cx
cy:
	eL = 1
	m.StepsLeft = b - 1
	jt = Fn8625(m, bx, bw, eL, aI)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == eL {
		by = r
		bz = bx
		bA = aK
		bB = bw
		bC = ac
		bD = 2
		goto d
	}
	cP = jt
	goto cz
cA:
	jw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	jx = Fn6356(m, r, jw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+268)) = cP
	jy = *(*int32)(unsafe.Add(a, uint32(r)+40))
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = jy
	goto cB
cD:
	m.G0 = aI + 16
	goto q
cF:
	jB = *(*int32)(unsafe.Add(a, _consts[16]))
	cQ = jB
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn3993(m, cQ, 16852553, 0)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		by = cQ
		bz = eQ
		bA = eR
		bB = eS
		bC = eT
		bD = 3
		goto d
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	af = bF
	goto an
ao:
	if af != 0 {
		ah = bE
		cW = bG
		aM = bH
		F = ae
		goto at
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ag = d + jS
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ag
	bI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	jT = base.B2i32(ag < bI)
	if ag < bI {
		dl = jT
		dm = af
		fl = bI
		dn = ag
		b3 = d
		do = e
		fm = ae
		goto aR
	}
	eU = bI
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = eU << 1
	if bJ <= ag {
		eU = bJ
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bJ
	jU = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aL = jU
	bK = bJ
	cR = ag
	goto ap
aq:
	jW = m.G1
	if jW == 2 {
		goto cL
	}
	bL = aL
	cT = bK
	cU = 1
cM:
	j4 = m.G1
	j5 = m.G1
	if j5 == 2 {
		goto cN
	}
	eV = 0
cO:
	if base.B2i32(j4 == 0)|base.B2i32(eV == 0) != 0 {
		goto cP
	}
	eX = bL
cQ:
	ke = m.G1
	if ke == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ko = m.G1
	if ko == 1 {
		g = c
		h = aL
		i = af
		j = bK
		k = cR
		l = d
		n = e
		o = ae
		p = 8
		goto a
	}
	bM = eY
	goto ar
cL:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 12
	j0 = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = *(*int32)(unsafe.Add(a, uint32(cS)))
	j2 = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	bL = j1
	cT = j2
	cU = j3
	goto cM
cS:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = eW
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = bL
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = cU
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 12
	eY = 0
	goto r
cN:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	eV = kb
	goto cO
cP:
	eW = 0
	m.StepsLeft = b - 1
	kc = Fn4613(m, bL, cT, cU, eW)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		goto cS
	}
	eX = kc
	goto cQ
cR:
	eY = eX
	goto r
as:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bM
	kq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	kr = *(*int32)(unsafe.Add(a, uint32(t)+60))
	b9 = c
	dr = aL
	ds = af
	L = kr
	ca = kq
	cb = d
	dt = e
	cc = bM
	goto i
au:
	bN = af
	goto av
aw:
	if bN != 0 {
		fb = ah
		dc = bN
		fc = cW
		dd = aM
		de = d
		fd = e
		goto aL
	}
	ku = *(*int32)(unsafe.Add(a, _consts[14]))
	eZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	bO = base.B2i32(eZ == 0)
	J = eZ
	w = ku
	goto ax
ay:
	if bO != 0 {
		aT = ah
		K = bO
		goto h
	}
	e0 = base.B2i32(J == w)
	if J == w {
		aT = ah
		K = e0
		goto h
	}
	kw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = kw
	bP = t + 48
	cX = e0
	goto az
aA:
	cY = 0
	ky = m.G1
	if ky == 2 {
		goto cT
	}
	aO = c
	bQ = 16888748
	aP = bP
	e1 = cY
	cZ = cY
cU:
	kI = m.G1
	if kI == 2 {
		goto cV
	}
	bR = cY
cW:
	kP = m.G1
	if kP == 0 {
		goto cX
	}
	aQ = e1
cY:
	kR = m.G1
	e2 = 0
	if base.B2i32(kR == e2)|base.B2i32(bR == e2) != 0 {
		goto cZ
	}
	bS = bQ
c0:
	kU = m.G1
	if kU == 0 {
		goto c1
	}
	aR = aP
	bT = cZ
c2:
	kX = m.G1
	if aR != 0 {
		goto c3
	}
	e3 = 1
c4:
	if e3 != 0 {
		goto c5
	}
	c2 = aR
c6:
	k2 = m.G1
	if k2 == 0 {
		goto c7
	}
c8:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(bR == 2) != 0 {
		goto c9
	}
da:
	k6 = m.G1
	if k6 == 0 {
		goto db
	}
s:
	li = m.G1
	if li == 1 {
		g = c
		h = bP
		i = cX
		j = J
		k = aM
		l = w
		n = e
		o = F
		p = 9
		goto a
	}
	goto aB
cT:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 20
	kC = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(aN)))
	kE = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	kH = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = kD
	bQ = kH
	aP = kE
	e1 = kF
	cZ = kG
	goto cU
f:
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = c6
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 4
	le = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = c5
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 20
	goto s
cV:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	bR = kO
	goto cW
cX:
	kQ = m.G0
	c0 = kQ - 16
	m.G0 = c0
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = aP
	aQ = c0
	goto cY
cZ:
	m.StepsLeft = b - 1
	kS = Fn7448(m, bQ, aP)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		c3 = bQ
		c4 = aP
		c5 = cZ
		c6 = 0
		goto f
	}
	bS = kS
	goto c0
c1:
	kV = *(*int32)(unsafe.Add(a, uint32(aO)+256))
	kW = *(*int32)(unsafe.Add(a, _consts[20]))
	aR = kW
	bT = kV
	goto c2
c3:
	e3 = kX
	goto c4
c5:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(bR == 1) != 0 {
		goto dc
	}
	c1 = aR
dd:
	k1 = m.G1
	if k1 == 0 {
		goto de
	}
df:
	c2 = c1
	goto c6
dc:
	m.StepsLeft = b - 1
	kZ = Fn7939(m, 16824143, 13)
	a = m.M
	b = m.StepsLeft
	e4 = 1
	k0 = m.G1
	if k0 == e4 {
		c3 = bS
		c4 = aR
		c5 = bT
		c6 = e4
		goto f
	}
	c1 = kZ
	goto dd
de:
	*(*int32)(unsafe.Add(a, _consts[20])) = c1
	goto df
c7:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bS
	goto c8
c9:
	e5 = 1
	m.StepsLeft = b - 1
	k4 = Fn8625(m, bT, c2, e5, aQ)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == e5 {
		c3 = bS
		c4 = c2
		c5 = bT
		c6 = 2
		goto f
	}
	goto da
db:
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+240)))
	k8 = k7 | 4096
	*(*uint16)(unsafe.Add(a, uint32(aO)+240)) = uint16(k8)
	m.G0 = aQ + 16
	goto s
aC:
	*(*int32)(unsafe.Add(a, uint32(aT))) = w
	goto aD
aE:
	m.StepsLeft = b - 1
	lm = Fn3612(m, B, w)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		g = c
		h = aT
		i = K
		j = J
		k = aM
		l = w
		n = e
		o = F
		p = 10
		goto a
	}
	ai = lm
	goto aF
aG:
	lp = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aj = ai + lp
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aj
	bU = *(*int32)(unsafe.Add(a, uint32(c)+108))
	lq = base.B2i32(aj < bU)
	if aj < bU {
		fn = lq
		fo = K
		fp = bU
		fq = aj
		fr = w
		fs = ai
		ft = F
		goto aT
	}
	e6 = bU
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = e6 << 1
	if bV <= aj {
		e6 = bV
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bV
	lr = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aU = lr
	bW = bV
	c7 = aj
	goto aH
aI:
	lt = m.G1
	if lt == 2 {
		goto dh
	}
	bX = aU
	c9 = bW
	da = 1
di:
	lB = m.G1
	lC = m.G1
	if lC == 2 {
		goto dj
	}
	e7 = 0
dk:
	if base.B2i32(lB == 0)|base.B2i32(e7 == 0) != 0 {
		goto dl
	}
	e9 = bX
dm:
	lL = m.G1
	if lL == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	lV = m.G1
	if lV == 1 {
		g = c
		h = aU
		i = K
		j = bW
		k = c7
		l = w
		n = ai
		o = F
		p = 11
		goto a
	}
	bY = fa
	goto aJ
dh:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 12
	lx = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(lx)))
	ly = *(*int32)(unsafe.Add(a, uint32(c8)))
	lz = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	bX = ly
	c9 = lz
	da = lA
	goto di
do:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = e8
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bX
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = da
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 12
	fa = 0
	goto t
dj:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	e7 = lI
	goto dk
dl:
	e8 = 0
	m.StepsLeft = b - 1
	lJ = Fn4613(m, bX, c9, da, e8)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		goto do
	}
	e9 = lJ
	goto dm
dn:
	fa = e9
	goto t
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bY
	lX = *(*int32)(unsafe.Add(a, uint32(c)+104))
	fv = aU
	dp = K
	b4 = bY
	b5 = lX
	aV = w
	b6 = ai
	dq = F
	goto aW
aM:
	df = 1
	fe = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = fe + df
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*uint8)(unsafe.Add(a, uint32(fe+lZ))) = uint8(B)
	ff = *(*int32)(unsafe.Add(a, uint32(c)+108))
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if l4 < ff {
		z = df
		goto b
	}
	fg = ff << 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = fg
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bZ = l5
	b0 = fg
	b1 = df
	goto aN
aO:
	l7 = m.G1
	if l7 == 2 {
		goto dp
	}
	b2 = bZ
	dh = b0
	di = 1
dq:
	mf = m.G1
	mg = m.G1
	if mg == 2 {
		goto dr
	}
	fh = 0
ds:
	if base.B2i32(mf == 0)|base.B2i32(fh == 0) != 0 {
		goto dt
	}
	fj = b2
du:
	mp = m.G1
	if mp == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	mz = m.G1
	if mz == 1 {
		g = c
		h = bZ
		i = dc
		j = b0
		k = dd
		l = de
		n = b1
		o = F
		p = 12
		goto a
	}
	dk = fk
	goto aP
dp:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 12
	mb = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(mb)))
	mc = *(*int32)(unsafe.Add(a, uint32(dg)))
	md = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	me = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	b2 = mc
	dh = md
	di = me
	goto dq
dw:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = fi
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = b2
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = di
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 12
	fk = 0
	goto u
dr:
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj - 4
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	fh = mm
	goto ds
dt:
	fi = 0
	m.StepsLeft = b - 1
	mn = Fn4613(m, b2, dh, di, fi)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		goto dw
	}
	fj = mn
	goto du
dv:
	fk = fj
	goto u
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dk
	z = b1
	goto b
aS:
	mC = *(*int32)(unsafe.Add(a, uint32(c)+124))
	b9 = c
	dr = dl
	ds = dm
	L = b3
	ca = dn
	cb = b3
	dt = do
	cc = mC
	goto i
aU:
	mE = *(*int32)(unsafe.Add(a, uint32(c)+124))
	fu = mE
	goto aV
aX:
	mG = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	b7 = b4 + (b5 - b6)
	b8 = mG
	goto aY
aZ:
	m.StepsLeft = b - 1
	mI = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, B, b7, aV)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		g = b7
		h = b8
		i = dp
		j = b4
		k = b5
		l = aV
		n = b6
		o = dq
		p = 13
		goto a
	}
	fw = mI
	goto a0
a1:
	z = 1
	goto b
a2:
	du = 1
	if L == 0 {
		z = du
		goto b
	}
	if L == 0 {
		z = du
		goto b
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b9)+40))
	base.MemoryCopy(m, cc+(ca-cb), mM-L, L)
	z = du
	goto b
a3:
	mO = *(*int32)(unsafe.Add(a, uint32(u)+40))
	mP = *(*int32)(unsafe.Add(a, _consts[14]))
	cd = mP
	an = mO - ak
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn916(m, u, cd, an)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		g = u
		h = cd
		i = an
		j = N
		k = ak
		l = al
		n = aW
		o = am
		p = 14
		goto a
	}
	goto a6
a7:
	mT = *(*int32)(unsafe.Add(a, uint32(u)+156))
	ce = mT
	goto a8
a9:
	fx = 0
	mV = m.G1
	if mV == 2 {
		goto dx
	}
	cg = 16875834
	dx = 22
	dy = ce
	fy = fx
dy:
	m4 = m.G1
	if m4 == 2 {
		goto dz
	}
	fz = fx
dA:
	nb = m.G1
	if nb == 0 {
		goto dB
	}
	dz = fy
dC:
	nd = m.G1
	fA = 0
	if base.B2i32(nd == fA)|base.B2i32(fz == fA) != 0 {
		goto dD
	}
	fB = cg
dE:
	ng = m.G1
	if ng == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	nq = m.G1
	if nq == 1 {
		g = u
		h = ce
		i = an
		j = N
		k = ak
		l = al
		n = aW
		o = am
		p = 15
		goto a
	}
	ci = fC
	goto ba
dx:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 16
	mZ = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	m1 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	m3 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = m0
	dx = m1
	dy = m2
	fy = m3
	goto dy
dG:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = 0
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	nm = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = dz
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 16
	fC = 0
	goto v
dz:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 4
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	fz = na
	goto dA
dB:
	nc = *(*int32)(unsafe.Add(a, _consts[18]))
	dz = nc
	goto dC
dD:
	m.StepsLeft = b - 1
	ne = Fn7527(m, dz, cg, dx, dy)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		goto dG
	}
	fB = ne
	goto dE
dF:
	fC = fB
	goto v
bb:
	ns = *(*int32)(unsafe.Add(a, uint32(u)+256))
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	nt = *(*int32)(unsafe.Add(a, _consts[19]))
	cj = nt
	aX = ns
	goto bc
bd:
	fD = 1
	m.StepsLeft = b - 1
	nv = Fn8625(m, aX, cj, fD, t)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == fD {
		g = u
		h = cj
		i = an
		j = N
		k = ci
		l = al
		n = aX
		o = am
		p = 16
		goto a
	}
	goto be
bf:
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(u)+240)))
	nz = ny | 4096
	*(*uint16)(unsafe.Add(a, uint32(u)+240)) = uint16(nz)
	goto bg
bh:
	aY = 0
	nB = m.G1
	if nB == 2 {
		goto dH
	}
	s = u
	O = 321
	fE = aY
	fF = aY
	fG = aY
	fH = aY
dI:
	nM = m.G1
	if nM == 2 {
		goto dJ
	}
	aZ = aY
dK:
	nT = m.G1
	if nT == 0 {
		goto dL
	}
	G = fE
	ap = fF
	ck = fG
	a0 = fH
dM:
	nV = m.G1
	if nV == 0 {
		goto dN
	}
	cl = ck
dO:
	nW = m.G1
	if nW == 0 {
		goto dP
	}
	a1 = ap
	aq = cl
dQ:
	nY = m.G1
	fL = 0
	if base.B2i32(nY == fL)|base.B2i32(aZ == fL) != 0 {
		goto dR
	}
	a2 = G
dS:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(aZ == 1) != 0 {
		goto dT
	}
	cm = a1
dU:
	n4 = m.G1
	if n4 == 0 {
		goto dV
	}
	cn = O
dW:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(aZ == 2) != 0 {
		goto dX
	}
	dA = a2
dY:
	n9 = m.G1
	if n9 == 0 {
		goto dZ
	}
d0:
	fO = cn
	fP = dA
	fQ = cm
	fR = aq
d1:
	od = m.G1
	if od == 0 {
		goto d2
	}
	fS = fO
	fT = fP
	fU = fQ
	fV = fR
d3:
	oe = m.G1
	if oe == 0 {
		goto d4
	}
	dB = s
d5:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(aZ == 3) != 0 {
		goto d6
	}
d7:
	oi = m.G1
	if oi == 0 {
		goto d8
	}
w:
	os = m.G1
	if os == 1 {
		g = u
		h = cj
		i = an
		j = N
		k = ci
		l = al
		n = aX
		o = am
		p = 17
		goto a
	}
	goto bi
dH:
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE - 24
	nF = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(nF)))
	nG = *(*int32)(unsafe.Add(a, uint32(ao)))
	nH = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	nI = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	nJ = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	nK = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	nL = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	s = nG
	O = nL
	fE = nH
	fF = nI
	fG = nJ
	fH = nK
	goto dI
e:
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = ct
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 4
	oo = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = co
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = a0
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or + 24
	goto w
dJ:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 4
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	aZ = nS
	goto dK
dL:
	nU = m.G0
	fI = nU - 16
	m.G0 = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(s)+48))
	fK = *(*int32)(unsafe.Add(a, uint32(s)+40))
	G = fJ
	ap = fK
	ck = base.B2i32(uint32(fK) < uint32(fJ))
	a0 = fI
	goto dM
dN:
	if ck != 0 {
		fS = O
		fT = G
		fU = ap
		fV = ck
		goto d3
	}
	cl = base.B2i32(uint32(ap) <= uint32(G))
	goto dO
dP:
	if cl != 0 {
		fO = O
		fP = G
		fQ = ap
		fR = cl
		goto d1
	}
	nX = *(*int32)(unsafe.Add(a, uint32(s)+156))
	a1 = ap - G
	aq = nX
	goto dQ
dR:
	m.StepsLeft = b - 1
	nZ = Fn7546(m, G, a1, aq)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		co = s
		cp = O
		cq = G
		cr = a1
		cs = aq
		ct = 0
		goto e
	}
	a2 = nZ
	goto dS
dT:
	m.StepsLeft = b - 1
	n2 = Fn625(m, O)
	a = m.M
	b = m.StepsLeft
	fM = 1
	n3 = m.G1
	if n3 == fM {
		co = s
		cp = O
		cq = a2
		cr = a1
		cs = aq
		ct = fM
		goto e
	}
	cm = n2
	goto dU
dV:
	n5 = *(*int32)(unsafe.Add(a, uint32(s)+256))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2
	cn = n5
	goto dW
dX:
	fN = 1
	m.StepsLeft = b - 1
	n7 = Fn8625(m, cn, cm, fN, a0)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == fN {
		co = s
		cp = cn
		cq = a2
		cr = cm
		cs = aq
		ct = 2
		goto e
	}
	dA = n7
	goto dY
dZ:
	oa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	ob = Fn6356(m, s, oa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+268)) = dA
	oc = *(*int32)(unsafe.Add(a, uint32(s)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = oc
	goto d0
d2:
	m.G0 = a0 + 16
	goto w
d4:
	of = *(*int32)(unsafe.Add(a, _consts[16]))
	dB = of
	goto d5
d6:
	m.StepsLeft = b - 1
	Fn3993(m, dB, 16852553, 0)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		co = dB
		cp = fS
		cq = fT
		cr = fU
		cs = fV
		ct = 3
		goto e
	}
	goto d7
d8:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	fW = 0
	ou = *(*int32)(unsafe.Add(a, uint32(t)+60))
	fX = base.B2i32(N == fW) & base.B2i32(ou != fW)
	goto bk
bl:
	m.G0 = t - -64
	m.StepsLeft = b
	return z
}
func Fn1049(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ff, fg, fh, fi, fj, Q, fk, fl, fm, fn, fo, fp, fq, c, g int32
	var bM, c9, bN, bO, a5, fr, fs, ft, fu, fv, fw, fx, f, fy, fz, bP int32
	var d, fA, da, db, fB, fC, fD, fE, fF, dc, fG, fH, r, dd, fI, fJ int32
	var fK, fL, fM, fN, fO, Z, fP, as, fQ, bQ, at, fR, de, bR, fS, df int32
	var fT, fU, fV, dg, fW, R, fX, fY, fZ, dh, f0, au, f1, f2, f3, bS int32
	var f4, f5, a6, f6, f7, f8, bT, bU, f9, ga, bV, gb, gc, gd, av, aw int32
	var ax, ge, gf, gg, gh, gi, gj, di, gk, gl, gm, dj, gn, p, gp, dk int32
	var G, a7, gq, dl, a8, a9, gr, dm, dn, aa, e, gs, do, gt, gu, gv int32
	var ba, gw, dp, gx, gy, gz, gA, gB, bW, gC, gD, gE, u, ay, az, gF int32
	var gG, gH, gI, gJ, gK, gL, ab, gM, bX, gN, gO, dq, dr, ds, bY, gP int32
	var dt, gQ, gR, gS, du, gT, ac, gU, gV, bb, gW, gX, dv, dw, gY, ad int32
	var gZ, g0, g1, dx, g2, g3, bc, g4, g5, g6, bd, g7, g8, bZ, g9, ha int32
	var hb, aA, aB, hc, hd, he, hf, hg, hh, b0, hi, hj, hk, hl, hm, be int32
	var b1, bf, S, hn, dy, dz, dA, b2, ho, hp, hq, b3, hr, hs, bg, ae int32
	var ht, bh, hu, b4, hv, hw, hx, hy, hz, dB, hA, hB, bi, dC, hC, hD int32
	var hE, hF, hG, hH, hI, dD, hJ, dE, T, dF, hK, hL, hM, dG, hN, hO int32
	var b5, hP, dH, hQ, hR, hS, hT, hU, hV, hW, dI, hX, hY, hZ, dJ, h0 int32
	var b6, h1, dK, h2, h3, h4, h5, h6, dL, h7, h8, s, dM, h9, ia, ib int32
	var ic, id, ie, ig, af, ih, aC, ii, b7, aD, ij, dN, b8, ik, dO, il int32
	var im, in, dP, io, U, ip, iq, ir, dQ, is, aE, it, iu, iv, b9, iw int32
	var ix, bj, iy, iz, iA, ca, cb, iB, iC, cc, iD, iE, iF, aF, aG, aH int32
	var iG, iH, iI, iJ, iK, iL, dR, iM, iN, iO, dS, iP, q, iQ, V, cd int32
	var dT, dU, dV, bk, aI, L, iR, iS, iT, dW, ce, iU, dX, iV, iW, iX int32
	var iY, iZ, cf, i0, i1, i2, v, aJ, aK, i3, i4, i5, i6, i7, i8, i9 int32
	var ag, ja, cg, jb, jc, dY, dZ, d0, ch, jd, d1, je, jf, jg, d2, jh int32
	var ah, ji, jj, bl, jk, jl, d3, d4, jm, ai, jn, jo, jp, d5, jq, jr int32
	var bm, js, jt, ju, bn, jv, jw, ci, jx, jy, jz, aL, aM, jA, jB, jC int32
	var jD, jE, jF, cj, jG, jH, jI, jJ, jK, bo, jL, d6, d7, bp, ck, jM int32
	var d8, jN, jO, jP, jQ, jR, d9, jS, jT, bq, ea, jU, cl, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, eb, j3, j4, cm, j5, ec, j6, j7, cn, j8, j9 int32
	var ka, kb, kc, kd, ed, ke, kf, kg, ee, kh, z, ki, kj, br, kk, ef int32
	var kl, km, kn, ko, kp, eg, kq, kr, bs, eh, ks, co, kt, ku, kv, kw int32
	var kx, ky, kz, kA, ei, kB, kC, cp, kD, ej, kE, kF, cq, kG, kH, kI int32
	var kJ, kK, kL, ek, kM, kN, kO, el, kP, N, kQ, bt, kR, em, en, kS int32
	var aN, aj, kT, kU, kV, kW, kX, kY, cr, kZ, k0, k1, bu, cs, ct, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, eo, ep, la, lb, eq, lc, ld, le, lf int32
	var lg, lh, li, cu, lj, lk, ll, er, lm, ak, ln, lo, es, lp, lq, lr int32
	var ls, lt, et, lu, lv, t, eu, lw, lx, ly, lz, lA, lB, lC, al, lD int32
	var aO, lE, cv, aP, lF, ev, cw, lG, ew, lH, lI, lJ, ex, lK, W, lL int32
	var lM, lN, ey, lO, aQ, lP, lQ, lR, cx, lS, lT, bv, lU, lV, lW, cy int32
	var cz, lX, lY, cA, lZ, l2, l3, aR, aS, aT, l4, l5, l6, l7, l8, l9 int32
	var ez, ma, mb, mc, eA, md, am, me, mf, mg, mh, mi, mj, bw, mk, ml int32
	var mm, mn, aU, eB, eC, bx, mo, mp, mq, mr, ms, mt, mu, by, mv, mw int32
	var eD, eE, H, x, eF, mx, eG, my, mz, mA, eH, mB, mC, mD, bz, mE int32
	var eI, mF, mG, mH, mI, mJ, cB, mK, mL, mM, w, aV, aW, mN, mO, mP int32
	var mQ, mR, mS, mT, an, mU, cC, mV, mW, eJ, eK, eL, cD, mX, eM, mY int32
	var mZ, m0, eN, m1, ao, m2, m3, bA, m4, m5, eO, eP, m6, ap, m7, m8 int32
	var m9, eQ, na, nb, bB, nc, nd, ne, bC, nf, ng, cE, nh, ni, nj, aX int32
	var aY, nk, nl, nm, nn, no, np, cF, nq, nr, ns, eR, nt, eS, nu, eT int32
	var nv, nw, cG, nx, ny, nz, cH, cI, cJ, nA, nB, nC, nD, nE, nF, bD int32
	var nG, nH, nI, nJ, nK, eU, eV, eW, bE, cK, O, bF, nL, P, cL, eX int32
	var nM, eY, eZ, e0, nN, cM, cN, aZ, bG, a0, bH, nO, nP, nQ, e1, cO int32
	var cP, cQ, cR, cS, nR, nS, bI, nT, nU, nV, cT, cU, cV, cW, cX, cY int32
	var nW, e2, cZ, c0, c1, c2, c3, nX, nY, bJ, nZ, n0, n1, a1, I, a2 int32
	var J, aq, ar, n2, e3, n3, n4, n5, n6, n7, e4, n8, n9, bK, e5, oa int32
	var c4, ob, oc, od, oe, of, og, oh, oi, e6, oj, ok, c5, ol, e7, om int32
	var on, c6, oo, op, oq, or, os, ot, e8, ou, ov, ow, e9, ox, K, oy int32
	var oz, oA, X, oB, oC, a3, a4, oD, oE, oF, fa, oG, bL, oH, oI, A int32
	var B, C, D, E, F, oJ, fb, c7, c8, fc, fd, fe, oK, oL, oM, oN int32
	var h, i, j, k, l, n, o, oO, oP, oQ, oR, oS, oT, Y, oU, oV int32
	var oW int32
	var oX, oY, oZ int64
	_ = oL
	y = 0
	ff = m.G1
	if ff == 2 {
		goto S
	}
	c = l0
	g = l1
	bM = y
	c9 = y
	bN = y
	bO = y
	a5 = y
T:
	fr = m.G1
	if fr == 2 {
		goto U
	}
	f = y
V:
	fy = m.G1
	if fy == 0 {
		goto W
	}
	d = c9
X:
	fA = m.G1
	da = 0
	if base.B2i32(fA == da)|base.B2i32(f == da) != 0 {
		goto Y
	}
	p = bN
Z:
	gp = m.G1
	if gp == 0 {
		goto aa
	}
	G = bM
	a7 = bO
ab:
	gq = m.G1
	if gq == 0 {
		goto ac
	}
	a8 = a7
	a9 = a5
ad:
	gr = m.G1
	if gr == 0 {
		goto ae
	}
	aa = a8
	e = a9
af:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(f == 1) != 0 {
		goto ag
	}
ah:
	gu = m.G1
	if gu == 0 {
		goto ai
	}
	ba = G
aj:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(f == 2) != 0 {
		goto ak
	}
al:
	hm = m.G1
	if hm == 0 {
		goto am
	}
	bf = ba
	S = aa
an:
	hn = m.G1
	if hn == 0 {
		goto ao
	}
	b2 = bf
ap:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(f == 3) != 0 {
		goto aq
	}
	b3 = g
ar:
	hr = m.G1
	if hr == 0 {
		goto as
	}
	bg = b3
	ae = b2
i:
	ht = m.G1
	if ht != 0 {
		goto at
	}
	bh = d + 56
au:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(f == 4) != 0 {
		goto av
	}
	b6 = bh
aw:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(f == 5) != 0 {
		goto ax
	}
	q = ae
ay:
	iQ = m.G1
	if iQ == 0 {
		goto az
	}
	bk = b6
	aI = p
	L = S
aA:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(f == 6) != 0 {
		goto aB
	}
aC:
	iT = m.G1
	if iT == 0 {
		goto aD
	}
	ce = bk
aE:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(f == 7) != 0 {
		goto aF
	}
aG:
	jK = m.G1
	if jK == 0 {
		goto aH
	}
	bp = ce
	ck = aI
aI:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(f == 8) != 0 {
		goto aJ
	}
	z = bp
aK:
	ki = m.G1
	if ki == 0 {
		goto aL
	}
	br = ck
aM:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(f == 9) != 0 {
		goto aN
	}
	N = br
aO:
	kQ = m.G1
	if kQ != 0 {
		goto aP
	}
	bt = base.B2i32(z == N)
aQ:
	kR = m.G1
	if kR == 0 {
		goto aR
	}
	aN = q
	aj = bt
aS:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(f == 10) != 0 {
		goto aT
	}
	ak = z
aU:
	ln = m.G1
	if ln == 0 {
		goto aV
	}
aW:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(f == 11) != 0 {
		goto aX
	}
	am = aN
aY:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(f == 12) != 0 {
		goto aZ
	}
a0:
	nK = m.G1
	if nK == 0 {
		goto a1
	}
	eW = c
a2:
	bE = eW
	cK = ak
	O = am
	bF = aj
t:
	nL = m.G1
	if nL == 0 {
		goto a3
	}
	aZ = bE
	bG = cK
	a0 = N
	bH = bF
a4:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(f == 13) != 0 {
		goto a5
	}
a6:
	nQ = m.G1
	if nQ == 0 {
		goto a7
	}
	e1 = aZ
	cO = bG
	cP = O
	cQ = a0
	cR = bH
	cS = e
a8:
	nR = m.G1
	if nR == 0 {
		goto a9
	}
	bI = e1
ba:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(f == 14) != 0 {
		goto bb
	}
bc:
	nV = m.G1
	if nV == 0 {
		goto bd
	}
	cT = bI
	cU = cO
	cV = cP
	cW = cQ
	cX = cR
	cY = cS
be:
	nW = m.G1
	if nW == 0 {
		goto bf
	}
	e2 = cT
	cZ = cU
	c0 = cV
	c1 = cW
	c2 = cX
	c3 = cY
bg:
	nX = m.G1
	if nX == 0 {
		goto bh
	}
	bJ = e2
bi:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(f == 15) != 0 {
		goto bj
	}
bk:
	n1 = m.G1
	if n1 == 0 {
		goto bl
	}
	a1 = bJ
	I = cZ
	a2 = c0
	J = c1
	aq = c2
	ar = c3
u:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(f == 16) != 0 {
		goto bm
	}
	K = a2
bn:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(f == 17) != 0 {
		goto bo
	}
	X = a1
bp:
	oB = m.G1
	if oB == 0 {
		goto bq
	}
	a3 = aq
	a4 = ar
br:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(f == 18) != 0 {
		goto bs
	}
	fa = I
bt:
	oG = m.G1
	if oG != 0 {
		goto bu
	}
	bL = d + 32
bv:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(f == 19) != 0 {
		goto bw
	}
bx:
	A = X
	B = bL
	C = K
	D = J
	E = a3
	F = a4
b:
	oJ = m.G1
	if oJ == 0 {
		goto by
	}
	fb = A
	c7 = B
	c8 = C
	fc = D
	fd = E
	fe = F
bz:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(f == 20) != 0 {
		goto bA
	}
bB:
	oN = m.G1
	if oN == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 28
	fj = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(Q)))
	fl = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	fp = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	fq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = fk
	g = fq
	bM = fl
	c9 = fm
	bN = fn
	bO = fo
	a5 = fp
	goto T
a:
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = o
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 4
	oT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = h
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = n
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 28
	m.StepsLeft = b
	return 0
U:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	f = fx
	goto V
W:
	fz = m.G0
	bP = fz + -64
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+56)) = g
	d = bP
	goto X
Y:
	db = 0
	fB = m.G1
	if fB == 2 {
		goto bD
	}
	r = c
	dd = db
bE:
	fI = m.G1
	if fI == 2 {
		goto bF
	}
	Z = db
bG:
	fP = m.G1
	if fP != 0 {
		goto bH
	}
	as = base.B2i32(r == 0)
bI:
	fQ = m.G1
	if fQ == 0 {
		goto bJ
	}
	at = as
bK:
	fR = m.G1
	if at != 0 {
		goto bL
	}
	de = 1
bM:
	bR = 0
	fS = m.G1
	if base.B2i32(fS == bR)|base.B2i32(Z == bR) != 0 {
		goto bN
	}
	df = bR
bO:
	if df != 0 {
		goto bP
	}
bQ:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(Z == 1) != 0 {
		goto bR
	}
	R = at
bS:
	fX = m.G1
	if fX == 0 {
		goto bT
	}
	au = R
j:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(Z == 2) != 0 {
		goto bU
	}
bV:
	f3 = m.G1
	if f3 == 0 {
		goto bW
	}
	bS = au
bX:
	f4 = m.G1
	if f4 == 0 {
		goto bY
	}
	a6 = r
bZ:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(Z == 3) != 0 {
		goto b0
	}
b1:
	f8 = m.G1
	if f8 == 0 {
		goto b2
	}
	bT = a6
	bU = bS
v:
	f9 = m.G1
	if f9 == 0 {
		goto b3
	}
	bV = bT
b4:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(Z == 4) != 0 {
		goto b5
	}
b6:
	gd = m.G1
	if gd == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gn = m.G1
	if gn == 1 {
		h = c
		i = g
		j = bM
		k = bN
		l = bO
		n = a5
		o = 0
		goto a
	}
	p = dj
	goto Z
bD:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 8
	fF = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(dc)))
	fH = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	r = fG
	dd = fH
	goto bE
c:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = ax
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = av
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = aw
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 8
	dj = 0
	goto w
bF:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	Z = fO
	goto bG
bH:
	as = dd
	goto bI
bJ:
	if as != 0 {
		au = as
		goto j
	}
	if r&3 != 0 {
		au = as
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if bQ&2048 != 0 {
		au = bQ
		goto j
	}
	at = base.B2i32(bQ&16415 != 16389)
	goto bK
bL:
	de = fR
	goto bM
bN:
	df = de
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn7564(m, r)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		av = r
		aw = at
		ax = 0
		goto c
	}
	goto bQ
bR:
	m.StepsLeft = b - 1
	fV = Fn4021(m, r, 17317276)
	a = m.M
	b = m.StepsLeft
	dg = 1
	fW = m.G1
	if fW == dg {
		av = r
		aw = at
		ax = dg
		goto c
	}
	R = fV
	goto bS
bT:
	if R == 0 {
		bS = R
		goto bX
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if fY&1 == 0 {
		bT = r
		bU = R
		goto v
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+16)))
	f0 = base.B2i32(dh&1 == 0)
	if dh&1 == 0 {
		bT = f0
		bU = R
		goto v
	}
	dj = R
	goto w
bU:
	m.StepsLeft = b - 1
	Fn4103(m, r)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		av = r
		aw = au
		ax = 2
		goto c
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	f5 = *(*int32)(unsafe.Add(a, _consts[21]))
	a6 = f5
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn3993(m, a6, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		av = a6
		aw = bS
		ax = 3
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	ga = *(*int32)(unsafe.Add(a, _consts[21]))
	bV = ga
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn3993(m, bV, 16862308, 0)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		av = bV
		aw = bU
		ax = 4
		goto c
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dk = *(*int32)(unsafe.Add(a, uint32(p)))
	G = dk
	a7 = base.B2i32(dk == 2)
	goto ab
ac:
	if a7 != 0 {
		A = c
		B = g
		C = G
		D = p
		E = a7
		F = a5
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(G)))
	a8 = dl
	a9 = dl & 2048
	goto ad
ae:
	if a9 != 0 {
		e1 = c
		cO = g
		cP = G
		cQ = p
		cR = a8
		cS = a9
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G
	dm = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dm
	dn = int32(uint32(a8)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(dn)
	aa = dn
	e = dm
	goto af
ag:
	m.StepsLeft = b - 1
	Fn7564(m, G)
	a = m.M
	b = m.StepsLeft
	do = 1
	gt = m.G1
	if gt == do {
		h = c
		i = g
		j = G
		k = p
		l = aa
		n = e
		o = do
		goto a
	}
	goto ah
ai:
	gv = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gv
	oX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = oX
	ba = d + 16
	goto aj
ak:
	dp = 0
	gx = m.G1
	if gx == 2 {
		goto b8
	}
	u = c
	ay = p
	az = ba
b9:
	gF = m.G1
	if gF == 2 {
		goto ca
	}
	ab = dp
cb:
	gM = m.G1
	if gM != 0 {
		goto cc
	}
	bX = base.B2i32(u == 0)
cd:
	gN = m.G1
	gO = m.G1
	if gO != 0 {
		goto ce
	}
	if bX != 0 {
		ad = u
		goto k
	}
	if u&3 != 0 {
		ad = u
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(u)))
	if dq&2048 != 0 {
		ad = u
		goto k
	}
	dr = base.B2i32(dq&16415 != 16389)
cf:
	if dr != 0 {
		goto cg
	}
	ds = 1
ch:
	bY = 0
	gP = m.G1
	if base.B2i32(gP == bY)|base.B2i32(ab == bY) != 0 {
		goto ci
	}
	dt = bY
cj:
	if dt != 0 {
		goto ck
	}
cl:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(ab == 1) != 0 {
		goto cm
	}
	ac = u
cn:
	gU = m.G1
	if gU == 0 {
		goto co
	}
	ad = ac
k:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(ab == 2) != 0 {
		goto cp
	}
cq:
	g1 = m.G1
	if g1 == 0 {
		goto cr
	}
	dx = ad
cs:
	g2 = m.G1
	if g2 == 0 {
		goto ct
	}
	bc = dx
cu:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(ab == 3) != 0 {
		goto cv
	}
cw:
	g6 = m.G1
	if g6 == 0 {
		goto cx
	}
	bd = bc
l:
	g7 = m.G1
	if g7 == 0 {
		goto cy
	}
	bZ = bd
cz:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(ab == 4) != 0 {
		goto cA
	}
cB:
	hb = m.G1
	if hb == 0 {
		goto cC
	}
x:
	hl = m.G1
	if hl == 1 {
		h = c
		i = g
		j = ba
		k = p
		l = aa
		n = e
		o = 2
		goto a
	}
	goto al
b8:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 12
	gB = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(bW)))
	gD = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	u = gC
	ay = gD
	az = gE
	goto b9
d:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = aB
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aA
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = az
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 12
	goto x
ca:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	ab = gL
	goto cb
cc:
	bX = dp
	goto cd
ce:
	dr = bX
	goto cf
cg:
	ds = gN
	goto ch
ci:
	dt = ds
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn7564(m, u)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		aA = u
		aB = 0
		goto d
	}
	goto cl
cm:
	m.StepsLeft = b - 1
	gS = Fn4021(m, u, 17317276)
	a = m.M
	b = m.StepsLeft
	du = 1
	gT = m.G1
	if gT == du {
		aA = u
		aB = du
		goto d
	}
	ac = gS
	goto cn
co:
	if ac == 0 {
		dx = ac
		goto cs
	}
	gV = base.B2i32(ac != ay)
	if ac != ay {
		bd = gV
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(az)))
	if bb == 2 {
		goto y
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if gW != bb {
		bd = bb
		goto l
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if gX != 1 {
		goto y
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gY = base.B2i32(dv != dw)
	if dv != dw {
		bd = gY
		goto l
	}
y:
	goto x
cp:
	m.StepsLeft = b - 1
	Fn4103(m, ad)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		aA = ad
		aB = 2
		goto d
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	g3 = *(*int32)(unsafe.Add(a, _consts[21]))
	bc = g3
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn3993(m, bc, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		aA = bc
		aB = 3
		goto d
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	g8 = *(*int32)(unsafe.Add(a, _consts[21]))
	bZ = g8
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn3993(m, bZ, 16901755, 0)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		aA = bZ
		aB = 4
		goto d
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if be == 2 {
		A = c
		B = g
		C = be
		D = p
		E = aa
		F = e
		goto b
	}
	if g == 2 {
		A = c
		B = g
		C = be
		D = p
		E = aa
		F = e
		goto b
	}
	b1 = g & 1
	if b1 != 0 {
		cT = c
		cU = g
		cV = be
		cW = p
		cX = b1
		cY = e
		goto be
	}
	bf = base.B2i32(g == 0)
	S = b1
	goto an
ao:
	if bf != 0 {
		bg = g
		ae = bf
		goto i
	}
	dy = g & 2
	if dy != 0 {
		bg = g
		ae = dy
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	dA = base.B2i32(dz&31 != 10)
	if dz&31 != 10 {
		bg = g
		ae = dA
		goto i
	}
	b2 = dA
	goto ap
aq:
	m.StepsLeft = b - 1
	hp = Fn5901(m, g)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		h = c
		i = g
		j = b2
		k = p
		l = S
		n = e
		o = 3
		goto a
	}
	b3 = hp
	goto ar
as:
	hs = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = c
	I = b3
	a2 = hs
	J = p
	aq = S
	ar = e
	goto u
at:
	bh = bg
	goto au
av:
	b4 = 0
	hv = m.G1
	if hv == 2 {
		goto cD
	}
	bi = bh
	dC = b4
cE:
	hC = m.G1
	if hC == 2 {
		goto cF
	}
	dD = b4
cG:
	hJ = m.G1
	if hJ == 0 {
		goto cH
	}
	T = dC
	dF = b4
cI:
	hK = m.G1
	if hK == 0 {
		goto cJ
	}
cK:
	hM = m.G1
	dG = 0
	if base.B2i32(hM == dG)|base.B2i32(dD == dG) != 0 {
		goto cL
	}
	b5 = T
cM:
	hP = m.G1
	if hP == 0 {
		goto cN
	}
cO:
	dH = b5
cP:
	hQ = m.G1
	if hQ == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	h0 = m.G1
	if h0 == 1 {
		h = c
		i = bh
		j = ae
		k = p
		l = S
		n = e
		o = 4
		goto a
	}
	b6 = dJ
	goto aw
cD:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 8
	hz = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(dB)))
	hB = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	bi = hA
	dC = hB
	goto cE
cR:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = 0
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = bi
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = T
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 8
	dJ = 0
	goto z
cF:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	dD = hI
	goto cG
cH:
	dE = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = dE
	dF = base.B2i32(dE == 0)
	goto cI
cJ:
	if dF != 0 {
		goto A
	}
	if T&3 != 0 {
		goto A
	}
	hL = *(*int32)(unsafe.Add(a, uint32(T)))
	if hL&31 == 5 {
		dH = T
		goto cP
	}
A:
	goto cK
cL:
	m.StepsLeft = b - 1
	hN = Fn6094(m, T, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		goto cR
	}
	b5 = hN
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(bi))) = b5
	goto cO
cQ:
	dJ = dH
	goto z
ax:
	dK = 0
	h2 = m.G1
	if h2 == 2 {
		goto cS
	}
	s = c
	dM = dK
cT:
	h9 = m.G1
	if h9 == 2 {
		goto cU
	}
	af = dK
cV:
	ih = m.G1
	if ih != 0 {
		goto cW
	}
	aC = base.B2i32(s == 0)
cX:
	ii = m.G1
	if ii == 0 {
		goto cY
	}
	aD = aC
cZ:
	ij = m.G1
	if aD != 0 {
		goto c0
	}
	dN = 1
c1:
	b8 = 0
	ik = m.G1
	if base.B2i32(ik == b8)|base.B2i32(af == b8) != 0 {
		goto c2
	}
	dO = b8
c3:
	if dO != 0 {
		goto c4
	}
c5:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(af == 1) != 0 {
		goto c6
	}
	U = aD
c7:
	ip = m.G1
	if ip == 0 {
		goto c8
	}
	aE = U
m:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(af == 2) != 0 {
		goto c9
	}
da:
	iv = m.G1
	if iv == 0 {
		goto db
	}
	b9 = aE
dc:
	iw = m.G1
	if iw == 0 {
		goto dd
	}
	bj = s
de:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(af == 3) != 0 {
		goto df
	}
dg:
	iA = m.G1
	if iA == 0 {
		goto dh
	}
	ca = bj
	cb = b9
B:
	iB = m.G1
	if iB == 0 {
		goto di
	}
	cc = ca
dj:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(af == 4) != 0 {
		goto dk
	}
dl:
	iF = m.G1
	if iF == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	iP = m.G1
	if iP == 1 {
		h = c
		i = b6
		j = ae
		k = p
		l = S
		n = e
		o = 5
		goto a
	}
	q = dS
	goto ay
cS:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 8
	h6 = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(dL)))
	h8 = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	s = h7
	dM = h8
	goto cT
e:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = aH
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aF
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = aG
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 8
	dS = 0
	goto C
cU:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	af = ig
	goto cV
cW:
	aC = dM
	goto cX
cY:
	if aC != 0 {
		aE = aC
		goto m
	}
	if s&3 != 0 {
		aE = aC
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b7&2048 != 0 {
		aE = b7
		goto m
	}
	aD = base.B2i32(b7&16415 != 16389)
	goto cZ
c0:
	dN = ij
	goto c1
c2:
	dO = dN
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn7564(m, s)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		aF = s
		aG = aD
		aH = 0
		goto e
	}
	goto c5
c6:
	m.StepsLeft = b - 1
	in = Fn4021(m, s, 17317276)
	a = m.M
	b = m.StepsLeft
	dP = 1
	io = m.G1
	if io == dP {
		aF = s
		aG = aD
		aH = dP
		goto e
	}
	U = in
	goto c7
c8:
	if U == 0 {
		b9 = U
		goto dc
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if iq&1 == 0 {
		ca = s
		cb = U
		goto B
	}
	ir = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ir)+16)))
	is = base.B2i32(dQ&1 == 0)
	if dQ&1 == 0 {
		ca = is
		cb = U
		goto B
	}
	dS = U
	goto C
c9:
	m.StepsLeft = b - 1
	Fn4103(m, s)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		aF = s
		aG = aE
		aH = 2
		goto e
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	ix = *(*int32)(unsafe.Add(a, _consts[21]))
	bj = ix
	goto de
df:
	m.StepsLeft = b - 1
	Fn3993(m, bj, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		aF = bj
		aG = b9
		aH = 3
		goto e
	}
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	iC = *(*int32)(unsafe.Add(a, _consts[21]))
	cc = iC
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn3993(m, cc, 16862308, 0)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		aF = cc
		aG = cb
		aH = 4
		goto e
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if V == 2 {
		A = c
		B = V
		C = q
		D = p
		E = S
		F = e
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	dT = cd & 2048
	if dT != 0 {
		e2 = c
		cZ = V
		c0 = q
		c1 = cd
		c2 = dT
		c3 = e
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = V
	dU = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dU
	dV = int32(uint32(cd)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(dV)
	bk = V
	aI = dV
	L = dU
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn7564(m, bk)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		h = c
		i = bk
		j = q
		k = aI
		l = L
		n = e
		o = 6
		goto a
	}
	goto aC
aD:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dW
	oY = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = oY
	ce = dW
	goto aE
aF:
	dX = 0
	iV = m.G1
	if iV == 2 {
		goto dn
	}
	v = c
	aJ = q
	aK = d
do:
	i3 = m.G1
	if i3 == 2 {
		goto dp
	}
	ag = dX
dq:
	ja = m.G1
	if ja != 0 {
		goto dr
	}
	cg = base.B2i32(v == 0)
ds:
	jb = m.G1
	jc = m.G1
	if jc != 0 {
		goto dt
	}
	if cg != 0 {
		ai = v
		goto n
	}
	if v&3 != 0 {
		ai = v
		goto n
	}
	dY = *(*int32)(unsafe.Add(a, uint32(v)))
	if dY&2048 != 0 {
		ai = v
		goto n
	}
	dZ = base.B2i32(dY&16415 != 16389)
du:
	if dZ != 0 {
		goto dv
	}
	d0 = 1
dw:
	ch = 0
	jd = m.G1
	if base.B2i32(jd == ch)|base.B2i32(ag == ch) != 0 {
		goto dx
	}
	d1 = ch
dy:
	if d1 != 0 {
		goto dz
	}
dA:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(ag == 1) != 0 {
		goto dB
	}
	ah = v
dC:
	ji = m.G1
	if ji == 0 {
		goto dD
	}
	ai = ah
n:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(ag == 2) != 0 {
		goto dE
	}
dF:
	jp = m.G1
	if jp == 0 {
		goto dG
	}
	d5 = ai
dH:
	jq = m.G1
	if jq == 0 {
		goto dI
	}
	bm = d5
dJ:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(ag == 3) != 0 {
		goto dK
	}
dL:
	ju = m.G1
	if ju == 0 {
		goto dM
	}
	bn = bm
o:
	jv = m.G1
	if jv == 0 {
		goto dN
	}
	ci = bn
dO:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(ag == 4) != 0 {
		goto dP
	}
dQ:
	jz = m.G1
	if jz == 0 {
		goto dR
	}
D:
	jJ = m.G1
	if jJ == 1 {
		h = c
		i = ce
		j = q
		k = aI
		l = L
		n = e
		o = 7
		goto a
	}
	goto aG
dn:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 12
	iZ = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	i1 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	v = i0
	aJ = i1
	aK = i2
	goto do
f:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = aM
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aL
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = aK
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 12
	goto D
dp:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ag = i9
	goto dq
dr:
	cg = dX
	goto ds
dt:
	dZ = cg
	goto du
dv:
	d0 = jb
	goto dw
dx:
	d1 = d0
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn7564(m, v)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		aL = v
		aM = 0
		goto f
	}
	goto dA
dB:
	m.StepsLeft = b - 1
	jg = Fn4021(m, v, 17317276)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	jh = m.G1
	if jh == d2 {
		aL = v
		aM = d2
		goto f
	}
	ah = jg
	goto dC
dD:
	if ah == 0 {
		d5 = ah
		goto dH
	}
	jj = base.B2i32(ah != aJ)
	if ah != aJ {
		bn = jj
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bl == 2 {
		goto E
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if jk != bl {
		bn = bl
		goto o
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+8)))
	if jl != 1 {
		goto E
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	jm = base.B2i32(d3 != d4)
	if d3 != d4 {
		bn = jm
		goto o
	}
E:
	goto D
dE:
	m.StepsLeft = b - 1
	Fn4103(m, ai)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		aL = ai
		aM = 2
		goto f
	}
	goto dF
dG:
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	jr = *(*int32)(unsafe.Add(a, _consts[21]))
	bm = jr
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn3993(m, bm, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		aL = bm
		aM = 3
		goto f
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	jw = *(*int32)(unsafe.Add(a, _consts[21]))
	ci = jw
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn3993(m, ci, 16901755, 0)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		aL = ci
		aM = 4
		goto f
	}
	goto dQ
dR:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if bo == 2 {
		A = c
		B = bo
		C = q
		D = aI
		E = L
		F = e
		goto b
	}
	jL = *(*int32)(unsafe.Add(a, uint32(d)+56))
	d6 = *(*int32)(unsafe.Add(a, uint32(jL)+12))
	d7 = base.B2i32(d6 == 0)
	if d6 == 0 {
		A = c
		B = bo
		C = q
		D = d7
		E = L
		F = e
		goto b
	}
	bp = bo
	ck = d7
	goto aI
aJ:
	d8 = 0
	jN = m.G1
	if jN == 2 {
		goto dS
	}
	bq = bp
	ea = d8
dT:
	jU = m.G1
	if jU != 0 {
		goto dU
	}
	cl = 0
dV:
	jV = m.G1
	jW = m.G1
	if jW == 2 {
		goto dW
	}
	eb = d8
dX:
	if base.B2i32(jV == 0)|base.B2i32(eb == 0) != 0 {
		goto dY
	}
	cm = bq
dZ:
	j5 = m.G1
	if j5 == 0 {
		goto d0
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	kh = m.G1
	if kh == 1 {
		h = c
		i = bp
		j = q
		k = ck
		l = L
		n = e
		o = 8
		goto a
	}
	z = ee
	goto aK
d1:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = 0
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bq
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = cl
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 8
	ee = 0
	goto F
dS:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 8
	jR = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(d9)))
	jT = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	bq = jS
	ea = jT
	goto dT
dU:
	cl = ea
	goto dV
dW:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 4
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	eb = j2
	goto dX
dY:
	m.StepsLeft = b - 1
	j3 = Fn3568(m, bq)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		goto d1
	}
	cm = j3
	goto dZ
d0:
	if cm < 0 {
		cn = cl
		goto G
	}
	ec = cm & 16777215
	j6 = *(*int32)(unsafe.Add(a, _consts[22]))
	if j6 <= ec {
		cn = 0
		goto G
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ec<<4)+uint32(_consts[23])))
	cn = j7
G:
	ee = cn
	goto F
aL:
	kj = *(*int32)(unsafe.Add(a, uint32(d)+56))
	br = kj
	goto aM
aN:
	ef = 0
	kl = m.G1
	if kl == 2 {
		goto d2
	}
	bs = br
	eh = ef
d3:
	ks = m.G1
	if ks != 0 {
		goto d4
	}
	co = 0
d5:
	kt = m.G1
	ku = m.G1
	if ku == 2 {
		goto d6
	}
	ei = ef
d7:
	if base.B2i32(kt == 0)|base.B2i32(ei == 0) != 0 {
		goto d8
	}
	cp = bs
d9:
	kD = m.G1
	if kD == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	kP = m.G1
	if kP == 1 {
		h = c
		i = z
		j = q
		k = br
		l = L
		n = e
		o = 9
		goto a
	}
	N = el
	goto aO
eb:
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = 0
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 4
	kL = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bs
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = co
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 8
	el = 0
	goto H
d2:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 8
	kp = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = *(*int32)(unsafe.Add(a, uint32(eg)))
	kr = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	bs = kq
	eh = kr
	goto d3
d4:
	co = eh
	goto d5
d6:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 4
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	ei = kA
	goto d7
d8:
	m.StepsLeft = b - 1
	kB = Fn3568(m, bs)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		goto eb
	}
	cp = kB
	goto d9
ea:
	if cp < 0 {
		cq = co
		goto I
	}
	ej = cp & 16777215
	kE = *(*int32)(unsafe.Add(a, _consts[22]))
	if kE <= ej {
		cq = 0
		goto I
	}
	kF = *(*int32)(unsafe.Add(a, uint32(ej<<4)+uint32(_consts[23])))
	cq = kF
I:
	el = cq
	goto H
aP:
	bt = L
	goto aQ
aR:
	if bt != 0 {
		bE = c
		cK = z
		O = q
		bF = bt
		goto t
	}
	em = *(*int32)(unsafe.Add(a, _consts[24]))
	en = base.B2i32(z == em)
	if z == em {
		bE = c
		cK = z
		O = q
		bF = en
		goto t
	}
	kS = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aN = kS
	aj = en
	goto aS
aT:
	kU = m.G1
	if kU == 2 {
		goto ec
	}
	bu = aN
	cs = N
	ct = z
ed:
	k2 = m.G1
	k3 = m.G1
	if k3 == 2 {
		goto ee
	}
	eo = 0
ef:
	if base.B2i32(k2 == 0)|base.B2i32(eo == 0) != 0 {
		goto eg
	}
	eq = bu
eh:
	lc = m.G1
	if lc == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	lm = m.G1
	if lm == 1 {
		h = c
		i = z
		j = aN
		k = N
		l = aj
		n = e
		o = 10
		goto a
	}
	ak = er
	goto aU
ec:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 12
	kY = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(kY)))
	kZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	k0 = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	bu = kZ
	cs = k0
	ct = k1
	goto ed
ej:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = ep
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = bu
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = ct
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 12
	er = 0
	goto J
ee:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	eo = k9
	goto ef
eg:
	ep = 0
	m.StepsLeft = b - 1
	la = Fn7556(m, bu, cs, ct, ep, 2)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		goto ej
	}
	eq = la
	goto eh
ei:
	er = eq
	goto J
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ak
	goto aW
aX:
	es = 0
	lp = m.G1
	if lp == 2 {
		goto ek
	}
	t = c
	eu = es
el:
	lw = m.G1
	if lw == 2 {
		goto em
	}
	al = es
en:
	lD = m.G1
	if lD != 0 {
		goto eo
	}
	aO = base.B2i32(t == 0)
ep:
	lE = m.G1
	if lE == 0 {
		goto eq
	}
	aP = aO
er:
	lF = m.G1
	if aP != 0 {
		goto es
	}
	ev = 1
et:
	cw = 0
	lG = m.G1
	if base.B2i32(lG == cw)|base.B2i32(al == cw) != 0 {
		goto eu
	}
	ew = cw
ev:
	if ew != 0 {
		goto ew
	}
ex:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(al == 1) != 0 {
		goto ey
	}
	W = aP
ez:
	lL = m.G1
	if lL == 0 {
		goto eA
	}
	aQ = W
p:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(al == 2) != 0 {
		goto eB
	}
eC:
	lR = m.G1
	if lR == 0 {
		goto eD
	}
	cx = aQ
eE:
	lS = m.G1
	if lS == 0 {
		goto eF
	}
	bv = t
eG:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(al == 3) != 0 {
		goto eH
	}
eI:
	lW = m.G1
	if lW == 0 {
		goto eJ
	}
	cy = bv
	cz = cx
K:
	lX = m.G1
	if lX == 0 {
		goto eK
	}
	cA = cy
eL:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(al == 4) != 0 {
		goto eM
	}
eN:
	l3 = m.G1
	if l3 == 0 {
		goto eO
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	md = m.G1
	if md == 1 {
		h = c
		i = ak
		j = aN
		k = N
		l = aj
		n = e
		o = 11
		goto a
	}
	am = eA
	goto aY
ek:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 8
	lt = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(et)))
	lv = *(*int32)(unsafe.Add(a, uint32(et)+4))
	t = lu
	eu = lv
	goto el
g:
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aT
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 4
	l9 = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = aR
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = aS
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 8
	eA = 0
	goto L
em:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	al = lC
	goto en
eo:
	aO = eu
	goto ep
eq:
	if aO != 0 {
		aQ = aO
		goto p
	}
	if t&3 != 0 {
		aQ = aO
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if cv&2048 != 0 {
		aQ = cv
		goto p
	}
	aP = base.B2i32(cv&16415 != 16389)
	goto er
es:
	ev = lF
	goto et
eu:
	ew = ev
	goto ev
ew:
	m.StepsLeft = b - 1
	Fn7564(m, t)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		aR = t
		aS = aP
		aT = 0
		goto g
	}
	goto ex
ey:
	m.StepsLeft = b - 1
	lJ = Fn4021(m, t, 17317276)
	a = m.M
	b = m.StepsLeft
	ex = 1
	lK = m.G1
	if lK == ex {
		aR = t
		aS = aP
		aT = ex
		goto g
	}
	W = lJ
	goto ez
eA:
	if W == 0 {
		cx = W
		goto eE
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if lM&1 == 0 {
		cy = t
		cz = W
		goto K
	}
	lN = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(lN)+16)))
	lO = base.B2i32(ey&1 == 0)
	if ey&1 == 0 {
		cy = lO
		cz = W
		goto K
	}
	eA = W
	goto L
eB:
	m.StepsLeft = b - 1
	Fn4103(m, t)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		aR = t
		aS = aQ
		aT = 2
		goto g
	}
	goto eC
eD:
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	lT = *(*int32)(unsafe.Add(a, _consts[21]))
	bv = lT
	goto eG
eH:
	m.StepsLeft = b - 1
	Fn3993(m, bv, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		aR = bv
		aS = cx
		aT = 3
		goto g
	}
	goto eI
eJ:
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	lY = *(*int32)(unsafe.Add(a, _consts[21]))
	cA = lY
	goto eL
eM:
	m.StepsLeft = b - 1
	Fn3993(m, cA, 16862308, 0)
	a = m.M
	b = m.StepsLeft
	l2 = m.G1
	if l2 == 1 {
		aR = cA
		aS = cz
		aT = 4
		goto g
	}
	goto eN
eO:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	mf = m.G1
	if mf == 2 {
		goto eP
	}
	aU = c
	eB = y
	eC = y
	bx = am
eQ:
	mo = m.G1
	if mo == 2 {
		goto eR
	}
	by = y
eS:
	mv = m.G1
	if mv == 0 {
		goto eT
	}
	H = eB
	x = eC
	eF = y
eU:
	mx = m.G1
	if mx == 0 {
		goto eV
	}
eW:
	mA = m.G1
	eH = 0
	if base.B2i32(mA == eH)|base.B2i32(by == eH) != 0 {
		goto eX
	}
eY:
	mC = m.G1
	if mC == 0 {
		goto eZ
	}
	bz = H
e0:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(by == 1) != 0 {
		goto e1
	}
e2:
	eS = bz
e3:
	nu = m.G1
	if nu == 0 {
		goto e4
	}
	eT = eS
e5:
	nv = m.G1
	if nv == 0 {
		goto e6
	}
	cG = aU
e7:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(by == 2) != 0 {
		goto e8
	}
e9:
	nz = m.G1
	if nz == 0 {
		goto fa
	}
M:
	nJ = m.G1
	if nJ == 1 {
		h = c
		i = ak
		j = am
		k = N
		l = aj
		n = e
		o = 12
		goto a
	}
	goto a0
eP:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 16
	mj = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(mj)))
	mk = *(*int32)(unsafe.Add(a, uint32(bw)))
	ml = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	mn = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	aU = mk
	eB = mn
	eC = mm
	bx = ml
	goto eQ
q:
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = cJ
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 4
	nF = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = cH
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = cI
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 16
	goto M
eR:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 4
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	by = mu
	goto eS
eT:
	mw = m.G0
	eD = mw - 32
	m.G0 = eD
	eE = *(*int32)(unsafe.Add(a, uint32(bx)))
	H = eE
	x = eD
	eF = base.B2i32(eE == 2)
	goto eU
eV:
	if eF != 0 {
		eS = H
		goto e3
	}
	eG = *(*int32)(unsafe.Add(a, uint32(H)))
	if eG&2048 != 0 {
		eT = H
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = H
	my = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = my
	mz = int32(uint32(eG)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(x)+28)) = uint8(mz)
	goto eW
eX:
	m.StepsLeft = b - 1
	Fn7564(m, H)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		cH = aU
		cI = H
		cJ = 0
		goto q
	}
	goto eY
eZ:
	mD = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = mD
	oZ = *(*int64)(unsafe.Add(a, uint32(x)+20))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = oZ
	bz = x + 8
	goto e0
e1:
	eI = 0
	mF = m.G1
	if mF == 2 {
		goto fb
	}
	w = aU
	aV = bx
	aW = bz
fc:
	mN = m.G1
	if mN == 2 {
		goto fd
	}
	an = eI
fe:
	mU = m.G1
	if mU != 0 {
		goto ff
	}
	cC = base.B2i32(w == 0)
fg:
	mV = m.G1
	mW = m.G1
	if mW != 0 {
		goto fh
	}
	if cC != 0 {
		ap = w
		goto r
	}
	if w&3 != 0 {
		ap = w
		goto r
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if eJ&2048 != 0 {
		ap = w
		goto r
	}
	eK = base.B2i32(eJ&16415 != 16389)
fi:
	if eK != 0 {
		goto fj
	}
	eL = 1
fk:
	cD = 0
	mX = m.G1
	if base.B2i32(mX == cD)|base.B2i32(an == cD) != 0 {
		goto fl
	}
	eM = cD
fm:
	if eM != 0 {
		goto fn
	}
fo:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(an == 1) != 0 {
		goto fp
	}
	ao = w
fq:
	m2 = m.G1
	if m2 == 0 {
		goto fr
	}
	ap = ao
r:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(an == 2) != 0 {
		goto fs
	}
ft:
	m9 = m.G1
	if m9 == 0 {
		goto fu
	}
	eQ = ap
fv:
	na = m.G1
	if na == 0 {
		goto fw
	}
	bB = eQ
fx:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(an == 3) != 0 {
		goto fy
	}
fz:
	ne = m.G1
	if ne == 0 {
		goto fA
	}
	bC = bB
s:
	nf = m.G1
	if nf == 0 {
		goto fB
	}
	cE = bC
fC:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(an == 4) != 0 {
		goto fD
	}
fE:
	nj = m.G1
	if nj == 0 {
		goto fF
	}
N:
	eR = 1
	nt = m.G1
	if nt == eR {
		cH = aU
		cI = bz
		cJ = eR
		goto q
	}
	goto e2
fb:
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI - 12
	mJ = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mK = *(*int32)(unsafe.Add(a, uint32(cB)))
	mL = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	w = mK
	aV = mL
	aW = mM
	goto fc
h:
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = aY
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 4
	np = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aX
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = aW
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 12
	goto N
fd:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	an = mT
	goto fe
ff:
	cC = eI
	goto fg
fh:
	eK = cC
	goto fi
fj:
	eL = mV
	goto fk
fl:
	eM = eL
	goto fm
fn:
	m.StepsLeft = b - 1
	Fn7564(m, w)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		aX = w
		aY = 0
		goto h
	}
	goto fo
fp:
	m.StepsLeft = b - 1
	m0 = Fn4021(m, w, 17317276)
	a = m.M
	b = m.StepsLeft
	eN = 1
	m1 = m.G1
	if m1 == eN {
		aX = w
		aY = eN
		goto h
	}
	ao = m0
	goto fq
fr:
	if ao == 0 {
		eQ = ao
		goto fv
	}
	m3 = base.B2i32(ao != aV)
	if ao != aV {
		bC = m3
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bA == 2 {
		goto O
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if m4 != bA {
		bC = bA
		goto s
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+8)))
	if m5 != 1 {
		goto O
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	m6 = base.B2i32(eO != eP)
	if eO != eP {
		bC = m6
		goto s
	}
O:
	goto N
fs:
	m.StepsLeft = b - 1
	Fn4103(m, ap)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		aX = ap
		aY = 2
		goto h
	}
	goto ft
fu:
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	nb = *(*int32)(unsafe.Add(a, _consts[21]))
	bB = nb
	goto fx
fy:
	m.StepsLeft = b - 1
	Fn3993(m, bB, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		aX = bB
		aY = 3
		goto h
	}
	goto fz
fA:
	base.Wasm_trap_unreachable()
	for {
	}
fB:
	ng = *(*int32)(unsafe.Add(a, _consts[21]))
	cE = ng
	goto fC
fD:
	m.StepsLeft = b - 1
	Fn3993(m, cE, 16901755, 0)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		aX = cE
		aY = 4
		goto h
	}
	goto fE
fF:
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	m.G0 = x + 32
	goto M
e6:
	nw = *(*int32)(unsafe.Add(a, _consts[21]))
	cG = nw
	goto e7
e8:
	m.StepsLeft = b - 1
	Fn3993(m, cG, 16860289, 0)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		cH = cG
		cI = eT
		cJ = 2
		goto q
	}
	goto e9
fa:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	eU = *(*int32)(unsafe.Add(a, uint32(am)))
	eV = base.B2i32(eU == 2)
	if eU == 2 {
		A = eV
		B = ak
		C = am
		D = N
		E = aj
		F = e
		goto b
	}
	eW = eV
	goto a2
a3:
	P = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = P
	cL = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if cL <= 0 {
		A = bE
		B = P
		C = O
		D = cL
		E = bF
		F = e
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(O)))
	nM = base.B2i32(eX == P)
	if eX == P {
		cM = 0
		cN = P
		goto P
	}
	eY = P + 16
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	e0 = base.B2i32(eZ&32 == 0)
	if eZ&32 == 0 {
		cM = eY
		cN = e0
		goto P
	}
	nN = *(*int32)(unsafe.Add(a, uint32(eY)))
	cM = nN
	cN = e0
P:
	aZ = cM
	bG = cN
	a0 = cL
	bH = nM
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn1078(m, O, aZ, a0)
	a = m.M
	b = m.StepsLeft
	nP = m.G1
	if nP == 1 {
		h = aZ
		i = bG
		j = O
		k = a0
		l = bH
		n = e
		o = 13
		goto a
	}
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = d + 32
	A = aZ
	B = bG
	C = O
	D = a0
	E = bH
	F = e
	goto b
a9:
	nS = *(*int32)(unsafe.Add(a, _consts[21]))
	bI = nS
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn3993(m, bI, 16860289, 0)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		h = bI
		i = cO
		j = cP
		k = cQ
		l = cR
		n = cS
		o = 14
		goto a
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	a1 = cT
	I = cU >> 1
	a2 = cV
	J = cW
	aq = cX
	ar = cY
	goto u
bh:
	nY = *(*int32)(unsafe.Add(a, _consts[21]))
	bJ = nY
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn3993(m, bJ, 16860289, 0)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		h = bJ
		i = cZ
		j = c0
		k = c1
		l = c2
		n = c3
		o = 15
		goto a
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	e3 = 0
	n3 = m.G1
	if n3 == 2 {
		goto fG
	}
	bK = a2
	e5 = e3
fH:
	oa = m.G1
	if oa != 0 {
		goto fI
	}
	c4 = 0
fJ:
	ob = m.G1
	oc = m.G1
	if oc == 2 {
		goto fK
	}
	e6 = e3
fL:
	if base.B2i32(ob == 0)|base.B2i32(e6 == 0) != 0 {
		goto fM
	}
	c5 = bK
fN:
	ol = m.G1
	if ol == 0 {
		goto fO
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ox = m.G1
	if ox == 1 {
		h = a1
		i = I
		j = a2
		k = J
		l = aq
		n = ar
		o = 16
		goto a
	}
	K = e9
	goto bn
fP:
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(op))) = 0
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os + 4
	ot = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bK
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = c4
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow + 8
	e9 = 0
	goto Q
fG:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 8
	n7 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n8 = *(*int32)(unsafe.Add(a, uint32(e4)))
	n9 = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	bK = n8
	e5 = n9
	goto fH
fI:
	c4 = e5
	goto fJ
fK:
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of - 4
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	e6 = oi
	goto fL
fM:
	m.StepsLeft = b - 1
	oj = Fn3568(m, bK)
	a = m.M
	b = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		goto fP
	}
	c5 = oj
	goto fN
fO:
	if c5 < 0 {
		c6 = c4
		goto R
	}
	e7 = c5 & 16777215
	om = *(*int32)(unsafe.Add(a, _consts[22]))
	if om <= e7 {
		c6 = 0
		goto R
	}
	on = *(*int32)(unsafe.Add(a, uint32(e7<<4)+uint32(_consts[23])))
	c6 = on
R:
	e9 = c6
	goto Q
bo:
	m.StepsLeft = b - 1
	oz = Fn3612(m, I, K)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		h = a1
		i = I
		j = K
		k = J
		l = aq
		n = ar
		o = 17
		goto a
	}
	X = oz
	goto bp
bq:
	if X <= 0 {
		fb = X
		c7 = I
		c8 = K
		fc = J
		fd = aq
		fe = ar
		goto bz
	}
	oC = *(*int32)(unsafe.Add(a, uint32(K)+28))
	a3 = d + 32
	a4 = oC
	goto br
bs:
	m.StepsLeft = b - 1
	oE = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, I, a3, K)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		h = X
		i = I
		j = K
		k = J
		l = a3
		n = a4
		o = 18
		goto a
	}
	fa = oE
	goto bt
bu:
	bL = fa
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn1078(m, J, bL, X)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
		h = X
		i = bL
		j = K
		k = J
		l = a3
		n = a4
		o = 19
		goto a
	}
	goto bx
by:
	m.G0 = d - -64
	m.StepsLeft = b
	return 2
bA:
	m.StepsLeft = b - 1
	oL = Fn5936(m, c7, c8)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		h = fb
		i = c7
		j = c8
		k = fc
		l = fd
		n = fe
		o = 20
		goto a
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cB, cC, cD, cE, cF, i, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, ae, y, Y, w, bx, af, by, G, H, P, I, J, cS int32
	var cT, cU, cV, cW, cX, cY, h, cZ, c0, bz, c1, aw, d, c2, ax, c3 int32
	var bA, c4, c5, bB, c6, ay, c7, az, aA, c8, bC, c9, da, Q, bD, db int32
	var aB, dc, dd, de, aC, df, dg, dh, aD, c, di, dj, a4, bE, a5, bF int32
	var ag, aE, aF, dk, dl, dm, j, a6, a7, dn, do, dp, aG, e, dq, bG int32
	var bH, bI, K, z, bJ, bK, bL, L, dr, ds, bM, dt, du, dv, bN, dw int32
	var aH, a8, x, dx, bO, bP, bQ, aI, aJ, dy, dz, dA, aK, dB, bR, bS int32
	var bT, dC, dD, aL, aM, dE, dF, dG, bU, dH, aN, ah, dI, aO, dJ, dK int32
	var dL, aP, dM, bV, bW, dN, bX, aQ, aR, bY, bZ, b0, b1, b2, b3, a9 int32
	var A, B, C, D, dO, dP, aS, dQ, dR, b4, b5, N, aT, dS, dT, dU int32
	var Z, dV, dW, ba, dX, bb, bc, dY, b6, b7, b8, b9, bd, dZ, aU, ai int32
	var aa, d0, aV, d1, d2, d3, aj, ak, d4, d5, d6, be, d7, ca, al, bf int32
	var d8, d9, am, ea, bg, eb, ec, ed, ee, ef, bh, eg, eh, ei, E, cb int32
	var cc, ej, ek, el, em, en, eo, ep, aW, eq, er, es, aX, ab, et, cd int32
	var ce, cf, cg, bi, bj, eu, ch, ev, ew, bk, ex, ac, bl, O, ey, ez int32
	var aY, eA, eB, ci, eC, aZ, cj, ck, eD, eE, cl, eF, bm, eG, bn, eH int32
	var eI, eJ, cm, cn, eK, bo, bp, bq, br, eL, eM, eN, eO, eP, eQ, bs int32
	var eR, eS, eT, an, eU, ao, eV, eW, eX, a0, eY, eZ, e0, e1, e2, e3 int32
	var ap, e4, e5, e6, e7, e8, aq, f, co, cp, cq, e9, fa, fb, fc, fd int32
	var fe, ff, cr, fg, a1, bt, ad, fh, fi, cs, ar, ct, fj, bu, fk, fl int32
	var fm, cu, cv, as, a2, bv, fn, cw, fo, fp, fq, cx, cy, cz, fr, fs int32
	var ft, fu, fv, fw, fx, fy, at, fz, fA, fB, fC, fD, cA, R, S, F int32
	var T, U, V, W, X, fE, au, fF, a3, fG, fH, bw, fI, fJ, av, fK int32
	var k, l, n, o, p, q, r, s, t, u, fL, fM, fN, fO, fP, fQ int32
	var v, fR, fS, fT int32
	var fU int64
	_ = fo
	g = 0
	cB = m.G1
	if cB == 2 {
		goto k
	}
	ae = l0
	y = l1
	Y = l2
	w = l3
	bx = g
	af = g
	by = g
	G = g
	H = g
	P = g
	I = g
	J = g
l:
	cS = m.G1
	if cS == 2 {
		goto m
	}
	h = g
n:
	cZ = m.G1
	if cZ == 0 {
		goto o
	}
	aw = bx
	d = by
p:
	c2 = m.G1
	if c2 == 0 {
		goto q
	}
	ax = aw
r:
	c3 = m.G1
	bA = 0
	if base.B2i32(c3 == bA)|base.B2i32(h == bA) != 0 {
		goto s
	}
t:
	c5 = m.G1
	if c5 == 0 {
		av = ax
		goto d
	}
	bB = ax
u:
	c6 = m.G1
	if c6 != 0 {
		goto v
	}
	ay = base.B2i32(Y < 42)
w:
	c7 = m.G1
	if c7 == 0 {
		goto x
	}
	az = ae
	aA = ay
y:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
A:
	da = m.G1
	if da == 0 {
		av = aA
		goto d
	}
	Q = az
	bD = aA
B:
	db = m.G1
	if db != 0 {
		goto C
	}
	aB = d + 76
D:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	aC = aB
F:
	df = m.G1
	if df == 0 {
		goto G
	}
	aD = aC
	c = af
H:
	di = m.G1
	if di == 0 {
		goto I
	}
	ag = Q
	aE = y
	aF = aD
J:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
L:
	dm = m.G1
	if dm == 0 {
		R = ag
		S = aE
		F = aF
		T = G
		U = H
		V = P
		W = I
		X = J
		goto b
	}
	j = ag
	a6 = aE
	a7 = aF
g:
	dn = m.G1
	if dn == 0 {
		goto M
	}
	aG = a6
	e = P
N:
	dq = m.G1
	if dq == 0 {
		goto O
	}
	bH = aG
	bI = I
	K = J
P:
	z = bH
	bJ = a7
	bK = G
	bL = H
	L = bI
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = m.G1
	if dr == 0 {
		goto R
	}
	aH = bJ
	a8 = bK
	x = bL
S:
	dx = m.G1
	if dx == 0 {
		goto T
	}
	aI = aH
	aJ = a8
U:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
	aK = aI
W:
	dB = m.G1
	if aK != 0 {
		goto X
	}
	bR = 1
Y:
	if bR == 0 {
		R = j
		S = z
		F = aK
		T = aJ
		U = x
		V = e
		W = L
		X = K
		goto b
	}
	bS = aK
	bT = aJ
Z:
	dC = m.G1
	if dC == 0 {
		goto aa
	}
	aL = bS
	aM = bT
ab:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
ad:
	dG = m.G1
	if dG == 0 {
		goto ae
	}
	aN = aL
	ah = aM
af:
	dI = m.G1
	if dI == 0 {
		goto ag
	}
	aO = aN
ah:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(h == 6) != 0 {
		goto ai
	}
	aP = aO
aj:
	dM = m.G1
	if aP != 0 {
		goto ak
	}
	bV = 1
al:
	if bV == 0 {
		R = j
		S = z
		F = aP
		T = ah
		U = x
		V = e
		W = L
		X = K
		goto b
	}
	bW = aP
am:
	dN = m.G1
	if dN == 0 {
		goto an
	}
	bZ = z
	b0 = bW
	b1 = x
	b2 = L
ao:
	b3 = bZ
	a9 = b0
	A = ah
	B = b1
	C = b2
	D = K
ap:
	dO = m.G1
	if dO == 0 {
		goto aq
	}
	aS = b3
ar:
	dQ = m.G1
	if dQ == 0 {
		goto as
	}
	N = aS
	aT = a9
at:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(h == 7) != 0 {
		goto au
	}
	Z = aT
av:
	dV = m.G1
	if dV == 0 {
		goto aw
	}
	bb = N
	bc = Z
ax:
	dY = m.G1
	if dY == 0 {
		goto ay
	}
	b7 = j
az:
	b8 = b7
	b9 = bb
	bd = bc
aA:
	dZ = m.G1
	if dZ == 0 {
		goto aB
	}
aC:
	aU = b8
	ai = b9
	aa = bd
e:
	d0 = m.G1
	if d0 != 0 {
		goto aD
	}
	aV = base.B2i32(Y&1 == 0)
aE:
	d1 = m.G1
	if d1 == 0 {
		goto aF
	}
	aj = aV
	ak = ai
aG:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 8) != 0 {
		goto aH
	}
	be = aa
aI:
	d7 = m.G1
	if d7 == 0 {
		R = aj
		S = ak
		F = be
		T = A
		U = B
		V = e
		W = C
		X = D
		goto b
	}
	ca = aj
	al = ak
	bf = be
aJ:
	d8 = m.G1
	if d8 == 0 {
		goto aK
	}
	am = ca
aL:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(h == 9) != 0 {
		goto aM
	}
	ao = bf
aN:
	eV = m.G1
	if eV == 0 {
		goto aO
	}
	a0 = am
aP:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(h == 10) != 0 {
		goto aQ
	}
aR:
	fD = m.G1
	if fD != 0 {
		goto aS
	}
	cA = 0
aT:
	R = a0
	S = al
	F = cA
	T = A
	U = B
	V = e
	W = C
	X = D
b:
	fE = m.G1
	if fE == 0 {
		goto aU
	}
	bw = c
aV:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(h == 11) != 0 {
		goto aW
	}
aX:
	av = F
d:
	fK = m.G1
	if fK == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 48
	cF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	cH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+40))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = cG
	y = cR
	Y = cH
	w = cI
	bx = cJ
	af = cK
	by = cL
	G = cM
	H = cN
	P = cO
	I = cP
	J = cQ
	goto l
a:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = u
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = t
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 48
	m.StepsLeft = b
	return 0
m:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	h = cY
	goto n
o:
	c0 = m.G0
	bz = c0 - 80
	m.G0 = bz
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	aw = base.B2i32(uint32(y) <= uint32(c1))
	d = bz
	goto p
q:
	if aw != 0 {
		bB = aw
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 84432
	*(*int32)(unsafe.Add(a, uint32(d))) = 16838181
	ax = 11
	goto r
s:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, d)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		k = ae
		l = y
		n = ax
		o = af
		p = G
		q = H
		r = P
		s = I
		t = J
		u = 0
		goto a
	}
	goto t
v:
	ay = bB
	goto w
x:
	if ay != 0 {
		Q = ae
		bD = ay
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 84435
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16838181
	az = d + 16
	aA = 11
	goto y
z:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, az)
	a = m.M
	b = m.StepsLeft
	bC = 1
	c9 = m.G1
	if c9 == bC {
		k = az
		l = y
		n = aA
		o = af
		p = G
		q = H
		r = P
		s = I
		t = J
		u = bC
		goto a
	}
	goto A
C:
	aB = bD
	goto D
E:
	m.StepsLeft = b - 1
	dd = Fn2095(m, Q, y, aB, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		k = Q
		l = y
		n = aB
		o = af
		p = G
		q = H
		r = P
		s = I
		t = J
		u = 2
		goto a
	}
	aC = dd
	goto F
G:
	if aC != 0 {
		av = aC
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	aD = dh & 4
	c = dg
	goto H
I:
	if aD != 0 {
		j = Q
		a6 = y
		a7 = aD
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a4 = *(*int32)(unsafe.Add(a, uint32(dj)+32))
	bE = 1
	if y == bE {
		goto aZ
	}
	a5 = bE
a0:
	bF = base.B2i32(a4 == a5)
	if a4 == a5 {
		j = Q
		a6 = bF
		a7 = a4
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 84442
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 16838181
	ag = d + 32
	aE = bF
	aF = 11
	goto J
aZ:
	a5 = 2
	goto a0
K:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, ag)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		k = ag
		l = aE
		n = aF
		o = c
		p = G
		q = H
		r = P
		s = I
		t = J
		u = 3
		goto a
	}
	goto L
M:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	aG = dp
	e = do
	goto N
O:
	if aG != 0 {
		bG = 1
		bH = bG
		bI = 0
		K = Y | bG + 2
		goto P
	}
	b3 = aG
	a9 = 0
	A = G
	B = H
	C = I
	D = J
	goto ap
R:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bM = ds + z
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bM-1))))
	du = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aH = dw
	a8 = bN
	x = du + (dt<<8|dv)&bN
	goto S
T:
	if aH != 0 {
		bS = aH
		bT = a8
		goto Z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	bP = 16711935
	bQ = base.I32_rotr(bO&bP, int32(8))
	aI = bQ | base.I32_rotr(bO, int32(24))&bP
	aJ = bQ
	goto U
V:
	m.StepsLeft = b - 1
	dz = Fn2090(m, j, aI, K, w)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		k = j
		l = z
		n = aI
		o = c
		p = aJ
		q = x
		r = e
		s = L
		t = K
		u = 4
		goto a
	}
	aK = dz
	goto W
X:
	bR = dB
	goto Y
aa:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aL = d + 48
	aM = dD
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32, int32, int32))(m, c, x, aL)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		k = j
		l = z
		n = aL
		o = c
		p = aM
		q = x
		r = e
		s = L
		t = K
		u = 5
		goto a
	}
	goto ad
ae:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aN = base.B2i32(bU == dH)
	ah = bU
	goto af
ag:
	if aN != 0 {
		bW = aN
		goto am
	}
	aO = d + 48
	goto ah
ai:
	m.StepsLeft = b - 1
	dK = Fn2099(m, c, x, aO)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		k = j
		l = z
		n = aO
		o = c
		p = ah
		q = x
		r = e
		s = L
		t = K
		u = 6
		goto a
	}
	aP = dK
	goto aj
ak:
	bV = dM
	goto al
an:
	bX = z + 2
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	aR = L + 1
	bY = base.B2i32(uint32(aR) < uint32(aQ))
	if uint32(aR) < uint32(aQ) {
		z = bX
		bJ = aQ
		bK = ah
		bL = bY
		L = aR
		goto Q
	}
	bZ = bX
	b0 = aQ
	b1 = bY
	b2 = aR
	goto ao
aq:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aS = dP
	goto ar
as:
	if aS != 0 {
		bb = aS
		bc = a9
		goto ax
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	b4 = *(*int32)(unsafe.Add(a, uint32(e+dR)+8))
	b5 = 16711935
	N = base.I32_rotr(b4&b5, int32(8)) | base.I32_rotr(b4, int32(24))&b5
	aT = Y | 1 + 2
	goto at
au:
	m.StepsLeft = b - 1
	dT = Fn2090(m, j, N, aT, w)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		k = j
		l = N
		n = aT
		o = c
		p = A
		q = B
		r = e
		s = C
		t = D
		u = 7
		goto a
	}
	Z = dT
	goto av
aw:
	if Z != 0 {
		R = j
		S = N
		F = Z
		T = A
		U = B
		V = e
		W = C
		X = D
		goto b
	}
	dW = base.B2i32(w == 0)
	if w == 0 {
		aU = dW
		ai = N
		aa = Z
		goto e
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ba != 0 {
		aU = ba
		ai = N
		aa = Z
		goto e
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	b8 = ba
	b9 = N
	bd = dX
	goto aA
ay:
	b6 = base.B2i32(w == 0)
	if w == 0 {
		aU = b6
		ai = bb
		aa = bc
		goto e
	}
	b7 = b6
	goto az
aB:
	fU = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(w))) = fU + base.I64_extend_i32_u(bd)&65535
	goto aC
aD:
	aV = aU
	goto aE
aF:
	if aV != 0 {
		ca = aV
		al = ai
		bf = aa
		goto aJ
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aj = d3
	ak = d2
	goto aG
aH:
	m.StepsLeft = b - 1
	d5 = Fn2106(m, aj, c, ak)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		k = aj
		l = ak
		n = aa
		o = c
		p = A
		q = B
		r = e
		s = C
		t = D
		u = 8
		goto a
	}
	be = d5
	goto aI
aK:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	am = d9
	goto aL
aM:
	bg = 0
	eb = m.G1
	if eb == 2 {
		goto a1
	}
	E = am
	cb = bg
	cc = bg
a2:
	ej = m.G1
	if ej == 2 {
		goto a3
	}
	aW = bg
a4:
	eq = m.G1
	if eq == 0 {
		goto a5
	}
	aX = cb
	ab = cc
a6:
	et = m.G1
	if et == 0 {
		goto a7
	}
	bi = aX
	bj = ab
a8:
	eu = m.G1
	ch = 0
	if base.B2i32(eu == ch)|base.B2i32(aW == ch) != 0 {
		goto a9
	}
	bk = E
ba:
	ex = m.G1
	if ex == 0 {
		goto bb
	}
	ac = bk
	bl = bi
	O = bj
h:
	ey = m.G1
	if ey == 0 {
		goto bc
	}
	aY = bl
bd:
	eA = m.G1
	eB = m.G1
	if eB != 0 {
		goto be
	}
	if aY != 0 {
		cn = aY
		goto bf
	}
	ci = *(*int32)(unsafe.Add(a, uint32(O)+156))
	eC = *(*int32)(unsafe.Add(a, uint32(O)+168))
	aZ = ci
	cj = base.B2i32(uint32(ci) <= uint32(eC))
bg:
	if cj != 0 {
		goto bh
	}
	ck = 1
bi:
	if ck != 0 {
		goto bj
	}
	bn = ac
bk:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(aW == 2) != 0 {
		goto bl
	}
	cm = aZ
bm:
	cn = cm
bf:
	eK = m.G1
	if eK == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eU = m.G1
	if eU == 1 {
		k = am
		l = al
		n = bf
		o = c
		p = A
		q = B
		r = e
		s = C
		t = D
		u = 9
		goto a
	}
	ao = an
	goto aN
a1:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 12
	ef = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(bh)))
	eh = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	E = eg
	cb = ei
	cc = eh
	goto a2
f:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = br
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bo
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = bq
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 12
	an = 0
	goto c
a3:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	aW = ep
	goto a4
a5:
	er = *(*int32)(unsafe.Add(a, uint32(E)+20))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(E)+28)))
	aX = base.B2i32(es&4 == 0)
	ab = er
	goto a6
a7:
	if aX != 0 {
		ac = E
		bl = aX
		O = ab
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(E)+24))
	cf = base.B2i32(uint32(cd) < uint32(ce))
	if uint32(cd) < uint32(ce) {
		ac = E
		bl = cf
		O = ab
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ab)+104))
	if cg != 0 {
		bi = cf
		bj = cg
		goto a8
	}
	an = 0
	goto c
a9:
	m.StepsLeft = b - 1
	ev = Fn1753(m, E)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		bo = E
		bp = bi
		bq = bj
		br = 0
		goto f
	}
	bk = ev
	goto ba
bb:
	an = bk
	goto c
bc:
	ez = *(*int32)(unsafe.Add(a, uint32(O)+44))
	aY = ez
	goto bd
be:
	aZ = aY
	cj = O
	goto bg
bh:
	ck = eA
	goto bi
bj:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(aW == 1) != 0 {
		goto bo
	}
	bm = ac
bp:
	eG = m.G1
	if eG == 0 {
		goto bq
	}
	bn = bm
	goto bk
bo:
	m.StepsLeft = b - 1
	eE = Fn1754(m, ac)
	a = m.M
	b = m.StepsLeft
	cl = 1
	eF = m.G1
	if eF == cl {
		bo = ac
		bp = aZ
		bq = O
		br = cl
		goto f
	}
	bm = eE
	goto bp
bq:
	an = bm
	goto c
bl:
	m.StepsLeft = b - 1
	eI = Fn1755(m, bn)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		bo = bn
		bp = aZ
		bq = O
		br = 2
		goto f
	}
	cm = eI
	goto bm
bn:
	an = cn
	goto c
aO:
	if ao != 0 {
		R = am
		S = al
		F = ao
		T = A
		U = B
		V = e
		W = C
		X = D
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(e+eW))))
	a0 = eX | 8
	goto aP
aQ:
	eZ = m.G1
	if eZ == 2 {
		goto br
	}
	aq = a0
	f = c
	co = g
	cp = g
	cq = g
bs:
	e9 = m.G1
	if e9 == 2 {
		goto bt
	}
	cr = g
bu:
	fg = m.G1
	if fg == 0 {
		goto bv
	}
	as = co
	a2 = cp
	bv = cq
bw:
	fn = m.G1
	cw = 0
	if base.B2i32(fn == cw)|base.B2i32(cr == cw) != 0 {
		goto bx
	}
by:
	fq = m.G1
	if fq == 0 {
		goto bz
	}
i:
	fC = m.G1
	if fC == 1 {
		k = a0
		l = al
		n = ao
		o = c
		p = A
		q = B
		r = e
		s = C
		t = D
		u = 10
		goto a
	}
	goto aR
br:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 20
	e3 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	aq = e5
	f = e4
	co = e8
	cp = e6
	cq = e7
	goto bs
bA:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 0
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(at))) = f
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = as
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 20
	goto i
bt:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	cr = ff
	goto bu
bv:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+52))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+24)))
	if fh&12 == 0 {
		goto j
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	cs = fi - a1
	if cs == 0 {
		goto j
	}
	base.MemoryFill(m, bt+a1, int32(0), cs)
j:
	ar = bt + a1
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(ar)+7)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(ar)+1)) = ct
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(aq)
	fj = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	bu = 8
	fk = int32(uint32(fj) >> (uint(bu) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ar)+5)) = uint8(fk)
	fl = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	*(*uint8)(unsafe.Add(a, uint32(ar)+6)) = uint8(fl)
	fm = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	if aq&bu != 0 {
		goto bB
	}
	cu = 12
bC:
	cv = a1 + cu
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = (fm - cv) & 65535
	as = bt
	a2 = cv
	bv = ad
	goto bw
bB:
	cu = bu
	goto bC
bx:
	m.StepsLeft = b - 1
	fo = Fn1995(m, f, aq)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bA
	}
	goto by
bz:
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = as + a2
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(cx)
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(cx)
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(bv)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = as + cz
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = as + fr
	fs = cz - cy
	*(*uint16)(unsafe.Add(a, uint32(f)+26)) = uint16(fs)
	goto i
aS:
	cA = ao
	goto aT
aU:
	au = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(au)+28)))
	if fF&32 == 0 {
		bw = au
		goto aV
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(au)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(a3)+144))
	*(*int32)(unsafe.Add(a, uint32(a3)+144)) = au
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(a3)+128))
	*(*int32)(unsafe.Add(a, uint32(a3)+128)) = fH - 1
	av = F
	goto d
aW:
	m.StepsLeft = b - 1
	Fn1719(m, bw)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		k = R
		l = S
		n = F
		o = bw
		p = T
		q = U
		r = V
		s = W
		t = X
		u = 11
		goto a
	}
	goto aX
aY:
	m.G0 = d + 80
	m.StepsLeft = b
	return av
}
func Fn2575(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cl, cm, cn, co, cp, r, cq, cr, cs, ct, cu, cv, cw, s, c int32
	var aP, aQ, U, aR, aS, cx, cy, cz, cA, cB, cC, cD, o, cE, cF, V int32
	var cG, aT, cH, W, cI, cJ, aU, cK, aV, d, cL, cM, X, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, aW, aX, al, am, cX, an, aY, aZ, ao int32
	var a0, a1, cY, cZ, c0, c1, J, a2, a3, a4, a5, a6, a7, a8, Y, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, a9, ba, ap, aq, dc, ar, bb int32
	var bc, as, bd, be, dd, de, df, dg, K, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, at, t, L, dh, au, av, N, u, bo, v, bp, bq, br, bs int32
	var bt, bu, bv, aw, l, ax, di, dj, ay, dk, dl, az, dm, bw, dn, aA int32
	var do, dp, Z, bx, by, bz, bA, aa, aB, dq, dr, aC, bB, aD, ds, dt int32
	var ab, bC, du, ac, bD, dv, aE, h, dw, dx, dy, dz, dA, dB, bE, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, bF, bG, ad, ae, dM, aF, E int32
	var O, P, g, aG, dN, bH, dO, bI, dP, dQ, j, dR, dS, aH, bJ, k int32
	var dT, bK, bL, bM, bN, bO, aI, Q, dU, bP, dV, aJ, i, dW, dX, dY int32
	var dZ, d0, d1, bQ, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, bR, bS int32
	var af, p, ec, R, ed, bT, aK, f, q, ee, bU, ef, eg, eh, aL, ei int32
	var ej, bV, ek, bW, el, S, em, bX, en, eo, ep, eq, er, ag, es, et int32
	var ah, eu, ev, ew, aM, ex, ey, ez, eA, eB, bY, bZ, b0, eC, eD, ai int32
	var eE, eF, aj, eG, aN, b1, F, G, e, H, eH, eI, eJ, b2, eK, ak int32
	var aO, eL, b3, eM, eN, eO, b4, eP, eQ, eR, b5, eS, eT, b6, eU, eV int32
	var b7, b8, b9, w, eW, eX, ca, eY, cb, n, eZ, x, y, z, A, B int32
	var e0, e1, e2, e3, e4, e5, C, e6, e7, e8 int32
	var T, e9, cc, cd, fa, ce, cf, cg, ch, fb, ci, cj, ck, I, fc, fd int64
	var fe, ff, fg, fh int64
	_, _ = ey, eA
	D = 0
	cl = m.G1
	if cl == 2 {
		goto A
	}
	s = l0
	c = l1
	aP = D
	aQ = D
	U = D
	aR = D
	aS = D
B:
	cx = m.G1
	if cx == 2 {
		goto C
	}
	o = D
D:
	cE = m.G1
	if cE == 0 {
		goto E
	}
	V = aP
F:
	cG = m.G1
	if cG == 0 {
		goto G
	}
	aF = s
	E = V
	O = aQ
	P = U
	g = aR
	aG = aS
H:
	dN = m.G1
	if O != 0 {
		goto I
	}
	bH = 1
J:
	if bH != 0 {
		goto K
	}
	k = O
L:
	dT = m.G1
	if dT == 0 {
		goto M
	}
	bM = aF
	bN = P
N:
	bO = bM
	aI = E
	Q = bN
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = m.G1
	if dU == 0 {
		goto P
	}
	aK = bO
	f = aI
	q = Q
Q:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(o == 1) != 0 {
		goto R
	}
S:
	eg = m.G1
	if eg == 0 {
		goto T
	}
	aL = aK
U:
	ei = m.G1
	if ei == 0 {
		goto V
	}
	S = aL
W:
	em = m.G1
	if S != 0 {
		goto X
	}
	bX = 1
Y:
	if bX != 0 {
		goto Z
	}
aa:
	eq = m.G1
	if eq == 0 {
		goto ab
	}
	ag = S
ac:
	es = m.G1
	if es == 0 {
		goto ad
	}
	ah = ag
ae:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(o == 3) != 0 {
		goto af
	}
	aM = ah
ag:
	ex = m.G1
	if ex == 0 {
		goto ah
	}
	bZ = aM
ai:
	b0 = bZ
aj:
	eC = m.G1
	if eC == 0 {
		goto ak
	}
	ai = b0
al:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(o == 4) != 0 {
		goto am
	}
an:
	aj = ai
l:
	eG = m.G1
	if eG == 0 {
		goto ao
	}
	b1 = aj
ap:
	F = b1
	G = f
	e = k
	H = q
e:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(o == 5) != 0 {
		goto aq
	}
ar:
	eJ = m.G1
	if eJ == 0 {
		goto as
	}
	ak = F
	aO = G
at:
	eL = m.G1
	if ak != 0 {
		goto au
	}
	b3 = 1
av:
	if b3 == 0 {
		goto s
	}
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(o == 6) != 0 {
		goto aw
	}
	b4 = ak
ax:
	eP = m.G1
	if eP == 0 {
		goto ay
	}
s:
	eQ = m.G1
	if eQ != 0 {
		goto az
	}
	fc = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = fh
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+44)))
	b5 = eR << 2
	if b5 != 0 {
		goto aA
	}
aB:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b6&1024 != 0 {
		goto aC
	}
	b7 = 0
	if b6&16384 == b7 {
		w = b7
		goto m
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b8
	b9 = b8
aD:
	w = b9
m:
	eW = m.G1
	if eW == 0 {
		goto aE
	}
aF:
	n = w
a:
	eZ = m.G1
	if eZ == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 28
	cp = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = cq
	c = cw
	aP = cr
	aQ = cs
	U = ct
	aR = cu
	aS = cv
	goto B
b:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = B
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = aG
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 28
	m.StepsLeft = b
	return 0
C:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	o = cD
	goto D
E:
	cF = *(*int32)(unsafe.Add(a, uint32(s)+20))
	V = cF
	goto F
G:
	if V == 0 {
		goto aH
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	cI = *(*int32)(unsafe.Add(a, uint32(W)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = V - 1
	aU = *(*int32)(unsafe.Add(a, uint32(W)+60))
	if aU == 0 {
		at = U
		goto t
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if cK&512 == 0 {
		at = U
		goto t
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	d = aU
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aV != cL {
		goto n
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if cM&2 == 0 {
		goto n
	}
	X = 0
	cN = int32(*(*int16)(unsafe.Add(a, uint32(d)+20)))
	cO = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if cN <= cO {
		goto u
	}
	cP = int32(*(*int16)(unsafe.Add(a, uint32(d)+22)))
	cQ = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	if cP <= cQ {
		goto u
	}
	a2 = 0
aJ:
	if a2 != 0 {
		goto aK
	}
	Y = 0
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	c3 = int32(*(*int16)(unsafe.Add(a, uint32(d)+20)))
	if c2 <= c3 {
		goto v
	}
	c4 = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	c5 = int32(*(*int16)(unsafe.Add(a, uint32(d)+22)))
	if c4 <= c5 {
		goto v
	}
	bf = 0
aL:
	if bf == 0 {
		goto n
	}
	bg = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	bh = int32(*(*int16)(unsafe.Add(a, uint32(d)+20)))
	if bg < bh {
		goto aM
	}
	bi = bg
aN:
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(bi)
	bj = int32(*(*int16)(unsafe.Add(a, uint32(d)+22)))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	if bj < bk {
		goto aO
	}
	bl = bj + 1
aP:
	bm = bl
aQ:
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(bm)
n:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if bn != 0 {
		d = bn
		goto aI
	}
	at = aV
t:
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != 0 {
		goto aR
	}
	ac = W + 60
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bD == 0 {
		ad = ac
		goto f
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aE = ac
	h = bD
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if dw != dv {
		goto c
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if dx != dy {
		goto c
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+41)))
	if dz&64 == 0 {
		goto o
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	if dA != 0 {
		goto o
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bE = 513
	if dB&bE != bE {
		goto o
	}
	cd = *(*int64)(unsafe.Add(a, uint32(c)))
	fa = *(*int64)(unsafe.Add(a, uint32(h)))
	if cd&fa == cd {
		ad = aE
		goto f
	}
o:
	ce = *(*int64)(unsafe.Add(a, uint32(c)))
	cf = *(*int64)(unsafe.Add(a, uint32(h)))
	cg = ce & cf
	if cg != cf {
		goto g
	}
	dC = int32(*(*int16)(unsafe.Add(a, uint32(h)+18)))
	dD = int32(*(*int16)(unsafe.Add(a, uint32(c)+18)))
	if dD < dC {
		goto g
	}
	dE = int32(*(*int16)(unsafe.Add(a, uint32(h)+20)))
	dF = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if dF < dE {
		goto g
	}
	dG = int32(*(*int16)(unsafe.Add(a, uint32(h)+22)))
	dH = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	if dH < dG {
		goto g
	}
	ae = 0
aT:
	if ae == 0 {
		goto aU
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ae)))
	aF = ac
	E = ae
	O = dM
	P = at
	g = cJ
	aG = W
	goto H
aH:
	aT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aT == 0 {
		n = 101
		goto a
	}
	cH = 0
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(cH)
	m.StepsLeft = b
	return 101
u:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if uint32(cS) <= uint32(cR) {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cT != cU {
		goto p
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+46)))
	if cV != 0 {
		goto p
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	if cW == 0 {
		goto w
	}
p:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+46)))
	if uint32(aX) < uint32(aW) {
		J = X
		goto h
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d)+44)))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	if am-aW <= al-aX {
		J = X
		goto h
	}
	if al != 0 {
		goto aV
	}
aW:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if c0&64 == 0 {
		goto w
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if c1&64 == 0 {
		J = X
		goto h
	}
w:
	J = 1
h:
	a2 = J
	goto aJ
aV:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+52))
	an = al
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = an - 1
	aZ = *(*int32)(unsafe.Add(a, uint32(cX+aY<<2)))
	if aZ != 0 {
		goto aY
	}
aZ:
	if 1 < an {
		an = aY
		goto aX
	}
	goto aW
aY:
	ao = am<<2 - 4
	a0 = am + 1
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = a0 - 1
	if a1 <= 0 {
		J = X
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+ao)))
	if cZ != aZ {
		ao = ao - 4
		a0 = a1
		goto a0
	}
	goto aZ
aK:
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(d)+20)))
	if a4 < a3 {
		goto a1
	}
	a5 = a3
a2:
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(a5)
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(d)+22)))
	a7 = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	if a7 < a6 {
		goto a3
	}
	a8 = a6 - 1
a4:
	bm = a8
	goto aQ
a1:
	a5 = a4
	goto a2
a3:
	a8 = a7
	goto a4
v:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if uint32(c7) <= uint32(c6) {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if c8 != c9 {
		goto q
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	if da != 0 {
		goto q
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(d)+46)))
	if db == 0 {
		goto x
	}
q:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+46)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	if uint32(ba) < uint32(a9) {
		K = Y
		goto i
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+44)))
	if aq-a9 <= ap-ba {
		K = Y
		goto i
	}
	if ap != 0 {
		goto a5
	}
a6:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if df&64 == 0 {
		goto x
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if dg&64 == 0 {
		K = Y
		goto i
	}
x:
	K = 1
i:
	bf = K
	goto aL
a5:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ar = ap
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = ar - 1
	bc = *(*int32)(unsafe.Add(a, uint32(dc+bb<<2)))
	if bc != 0 {
		goto a8
	}
a9:
	if 1 < ar {
		ar = bb
		goto a7
	}
	goto a6
a8:
	as = aq<<2 - 4
	bd = aq + 1
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = bd - 1
	if be <= 0 {
		K = Y
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+52))
	de = *(*int32)(unsafe.Add(a, uint32(dd+as)))
	if de != bc {
		as = as - 4
		bd = be
		goto ba
	}
	goto a9
aM:
	bi = bh
	goto aN
aO:
	bl = bk
	goto aP
aR:
	L = 0
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	if dh == L {
		n = L
		goto a
	}
	au = t + 8
	av = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	N = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	T = *(*int64)(unsafe.Add(a, uint32(c)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if u == 0 {
		goto y
	}
	bo = u
	v = t + 16
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = v - 8
	bq = int32(*(*int16)(unsafe.Add(a, uint32(v))))
	if N <= bq {
		goto bc
	}
bd:
	if bq <= N {
		goto be
	}
bf:
	br = bo - 1
	if br&65535 != 0 {
		bo = br
		v = v + 16
		goto bb
	}
	if uint32(u) < 3 {
		goto y
	}
	bs = 1
	bt = u - bs
	bu = 3
	bv = bt & bu
	if uint32(bu) <= uint32((u-2)&65535) {
		goto bg
	}
	by = au
	bz = bs
bh:
	bA = bv
	aa = t + bz<<4 + 8
	aB = by
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = int32(*(*int16)(unsafe.Add(a, uint32(aB)+8)))
	dr = int32(*(*int16)(unsafe.Add(a, uint32(aa+8))))
	if dq < dr {
		goto bj
	}
	aC = aB
bk:
	bB = bA - 1
	if bB != 0 {
		bA = bB
		aa = aa + 16
		aB = aC
		goto bi
	}
	aD = aC
bl:
	ds = int32(*(*int16)(unsafe.Add(a, uint32(aD)+8)))
	if N < ds {
		ab = aD
		goto z
	}
	n = L
	goto a
bm:
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(v-8))) = T
	bC = v + 2
	du = int32(*(*int16)(unsafe.Add(a, uint32(bC))))
	if du <= av {
		n = L
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(bC))) = uint16(av)
	m.StepsLeft = b
	return 0
z:
	*(*uint16)(unsafe.Add(a, uint32(ab)+8)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(ab))) = T
	*(*uint16)(unsafe.Add(a, uint32(ab)+10)) = uint16(av)
	m.StepsLeft = b
	return 0
y:
	dt = u + 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(dt)
	ab = au + u<<4
	goto z
bc:
	e9 = *(*int64)(unsafe.Add(a, uint32(bp)))
	if e9&T == T {
		goto bm
	}
	goto bd
be:
	cc = *(*int64)(unsafe.Add(a, uint32(bp)))
	if cc == T&cc {
		n = L
		goto a
	}
	goto bf
bg:
	aw = 0
	l = t
	ax = au
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = int32(*(*int16)(unsafe.Add(a, uint32(ax)+8)))
	dj = int32(*(*int16)(unsafe.Add(a, uint32(l+32))))
	if di < dj {
		goto bo
	}
	ay = ax
bp:
	dk = int32(*(*int16)(unsafe.Add(a, uint32(ay)+8)))
	dl = int32(*(*int16)(unsafe.Add(a, uint32(l+48))))
	if dk < dl {
		goto bq
	}
	az = ay
br:
	dm = int32(*(*int16)(unsafe.Add(a, uint32(az)+8)))
	bw = l - -64
	dn = int32(*(*int16)(unsafe.Add(a, uint32(bw))))
	if dm < dn {
		goto bs
	}
	aA = az
bt:
	do = int32(*(*int16)(unsafe.Add(a, uint32(aA)+8)))
	dp = int32(*(*int16)(unsafe.Add(a, uint32(l+80))))
	if do < dp {
		goto bu
	}
	Z = aA
bv:
	bx = aw + 4
	if bt&-4 != bx {
		aw = bx
		l = bw
		ax = Z
		goto bn
	}
	if bv == 0 {
		aD = Z
		goto bl
	}
	by = Z
	bz = aw + 5
	goto bh
bo:
	ay = l + 24
	goto bp
bq:
	az = l + 40
	goto br
bs:
	aA = l + 56
	goto bt
bu:
	Z = l + 72
	goto bv
bj:
	aC = aa
	goto bk
f:
	ae = ad
	goto aT
bw:
	ad = bF
	goto f
c:
	bF = h + 56
	bG = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if bG != 0 {
		aE = bF
		h = bG
		goto aS
	}
	goto bw
g:
	if ce != cg {
		goto c
	}
	dI = int32(*(*int16)(unsafe.Add(a, uint32(h)+20)))
	dJ = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if dI < dJ {
		goto c
	}
	dK = int32(*(*int16)(unsafe.Add(a, uint32(h)+22)))
	dL = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	if dL <= dK {
		ad = aE
		goto f
	}
	goto c
aU:
	m.StepsLeft = b
	return 0
I:
	bH = dN
	goto J
K:
	dO = m.G1
	bI = 0
	if base.B2i32(dO == bI)|base.B2i32(o == bI) != 0 {
		goto bx
	}
	j = O
by:
	dR = m.G1
	if dR == 0 {
		goto bz
	}
	k = j
	goto L
bx:
	m.StepsLeft = b - 1
	dP = Fn1684(m, g, 72)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		x = aF
		y = E
		z = O
		A = P
		B = 0
		goto b
	}
	j = dP
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	if j != 0 {
		dS = 3
		*(*uint16)(unsafe.Add(a, uint32(j)+48)) = uint16(dS)
		aH = 0
		*(*uint16)(unsafe.Add(a, uint32(j)+44)) = uint16(aH)
		*(*int32)(unsafe.Add(a, uint32(j)+56)) = aH
		*(*int32)(unsafe.Add(a, uint32(j)+40)) = aH
		bJ = j + 60
		*(*int32)(unsafe.Add(a, uint32(j)+52)) = bJ
		F = bJ
		G = E
		e = j
		H = P
		goto e
	}
	m.StepsLeft = b
	return 7
M:
	bK = *(*int32)(unsafe.Add(a, uint32(k)+56))
	bL = base.B2i32(bK == 0)
	if bK == 0 {
		F = bL
		G = E
		e = k
		H = P
		goto e
	}
	bM = bL
	bN = k + 56
	goto N
P:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bP == 0 {
		af = Q
		goto j
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aJ = Q
	i = bP
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if dW != dV {
		goto d
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if dX != dY {
		goto d
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+41)))
	if dZ&64 == 0 {
		goto r
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	if d0 != 0 {
		goto r
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bQ = 513
	if d1&bQ != bQ {
		goto r
	}
	ch = *(*int64)(unsafe.Add(a, uint32(c)))
	fb = *(*int64)(unsafe.Add(a, uint32(i)))
	if ch&fb == ch {
		af = aJ
		goto j
	}
r:
	ci = *(*int64)(unsafe.Add(a, uint32(c)))
	cj = *(*int64)(unsafe.Add(a, uint32(i)))
	ck = ci & cj
	if ck != cj {
		goto k
	}
	d2 = int32(*(*int16)(unsafe.Add(a, uint32(i)+18)))
	d3 = int32(*(*int16)(unsafe.Add(a, uint32(c)+18)))
	if d3 < d2 {
		goto k
	}
	d4 = int32(*(*int16)(unsafe.Add(a, uint32(i)+20)))
	d5 = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if d5 < d4 {
		goto k
	}
	d6 = int32(*(*int16)(unsafe.Add(a, uint32(i)+22)))
	d7 = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	if d7 < d6 {
		goto k
	}
	p = 0
bB:
	ec = base.B2i32(p == 0)
	if p == 0 {
		F = ec
		G = aI
		e = k
		H = p
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	ed = base.B2i32(R == 0)
	if R == 0 {
		F = ed
		G = R
		e = k
		H = p
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(R)+56))
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	aK = bT
	f = R
	q = p
	goto Q
j:
	p = af
	goto bB
bC:
	af = bR
	goto j
d:
	bR = i + 56
	bS = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if bS != 0 {
		aJ = bR
		i = bS
		goto bA
	}
	goto bC
k:
	if ci != ck {
		goto d
	}
	d8 = int32(*(*int16)(unsafe.Add(a, uint32(i)+20)))
	d9 = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if d8 < d9 {
		goto d
	}
	ea = int32(*(*int16)(unsafe.Add(a, uint32(i)+22)))
	eb = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	if eb <= ea {
		af = aJ
		goto j
	}
	goto d
R:
	m.StepsLeft = b - 1
	Fn2531(m, g, f)
	a = m.M
	b = m.StepsLeft
	bU = 1
	ef = m.G1
	if ef == bU {
		x = aK
		y = f
		z = k
		A = q
		B = bU
		goto b
	}
	goto S
T:
	eh = *(*int32)(unsafe.Add(a, uint32(g)+380))
	aL = base.B2i32(uint32(eh) <= uint32(f))
	goto U
V:
	if aL != 0 {
		goto bD
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g)+372))
	if uint32(ej) <= uint32(f) {
		goto bE
	}
	ek = *(*int32)(unsafe.Add(a, uint32(g)+376))
	if !(uint32(f) < uint32(ek)) {
		bW = *(*int32)(unsafe.Add(a, uint32(g)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = bW
		*(*int32)(unsafe.Add(a, uint32(g)+360)) = f
		aj = bW
		goto l
	}
bD:
	el = *(*int32)(unsafe.Add(a, uint32(g)+552))
	S = base.B2i32(el == 0)
	goto W
bE:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = f
	aj = bV
	goto l
X:
	bX = em
	goto Y
Z:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(o == 2) != 0 {
		goto bF
	}
bG:
	ep = m.G1
	if ep == 0 {
		aj = S
		goto l
	}
	goto aa
bF:
	m.StepsLeft = b - 1
	Fn1663(m, g, f)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		x = S
		y = f
		z = k
		A = q
		B = 2
		goto b
	}
	goto bG
ab:
	er = *(*int32)(unsafe.Add(a, _consts[25]))
	ag = base.B2i32(er == 0)
	goto ac
ad:
	if ag != 0 {
		b0 = ag
		goto aj
	}
	et = *(*int32)(unsafe.Add(a, _consts[26]))
	ah = et
	goto ae
af:
	m.StepsLeft = b - 1
	ev = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		x = ah
		y = f
		z = k
		A = q
		B = 3
		goto b
	}
	aM = ev
	goto ag
ah:
	ey = 18699368
	ez = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = ez - aM
	eA = 18699404
	eB = *(*int32)(unsafe.Add(a, _consts[28]))
	bY = eB - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = bY
	bZ = bY
	goto ai
ak:
	eD = *(*int32)(unsafe.Add(a, _consts[29]))
	ai = eD
	goto al
am:
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		x = ai
		y = f
		z = k
		A = q
		B = 4
		goto b
	}
	goto an
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if aN != 0 {
		bO = aN
		aI = f
		Q = q
		goto O
	}
	b1 = aN
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2579(m, g, e)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		x = F
		y = G
		z = e
		A = H
		B = 5
		goto b
	}
	goto ar
as:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+48)))
	ak = base.B2i32(uint32(b2) <= uint32(eK))
	aO = b2
	goto at
au:
	b3 = eL
	goto av
aw:
	m.StepsLeft = b - 1
	eN = Fn2559(m, g, e, aO)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		x = ak
		y = aO
		z = e
		A = H
		B = 6
		goto b
	}
	b4 = eN
	goto ax
ay:
	if b4 == 0 {
		goto s
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(e))) = I
	w = 7
	goto m
az:
	b9 = aG
	goto aD
aA:
	eS = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, eS, eT, b5)
	goto aB
aC:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	eV = eU & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(eV)
	w = 0
	goto m
aE:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	if eX&4 != 0 {
		n = w
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ca == 0 {
		n = w
		goto a
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(ca)+55)))
	cb = 3
	if eY&cb != cb {
		n = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	goto aF
aG:
	m.StepsLeft = b
	return n
}
func Fn2678(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cY, cZ, c0, c1, c2, f, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, e, bV, d, bW, bX, bY, br, bZ, ag, b0, ah, de, df, dg int32
	var dh, di, dj, dk, k, dl, dm, b1, dn, do, bs, b2, aN, R, aa, c int32
	var g, bt, dp, ai, b3, b4, dq, dr, b5, bu, bv, bw, bx, ds, b6, b7 int32
	var dt, du, b8, aO, aj, i, dv, b9, aP, S, dw, ak, ca, cb, dx, dy int32
	var by, bz, bA, dz, bB, dA, dB, cc, aQ, l, aR, dC, T, bC, dD, dE int32
	var cd, al, dF, dG, dH, dI, ce, cf, aS, U, am, dJ, an, cg, ch, dK int32
	var dL, bD, bE, bF, dM, ci, dN, dO, cj, aT, j, aU, dP, L, aV, dQ int32
	var dR, ck, ao, dS, dT, dU, dV, dW, cl, bG, cm, cn, N, dX, aW, n int32
	var o, dY, dZ, d0, aX, d1, aY, d2, ab, d3, co, d4, cp, d5, aZ, a0 int32
	var ap, d6, d7, d8, d9, cq, cr, ea, cs, a1, a2, p, eb, ct, a3, ac int32
	var ec, a4, ed, a5, ee, ef, eg, a6, eh, ei, cu, cv, a7, ej, a8, ek int32
	var bH, cw, cx, cy, cz, aq, cA, bI, el, ad, bJ, cB, cC, cD, bK, a9 int32
	var ar, bL, cE, em, cF, cG, cH, ba, bb, bc, bM, en, eo, bN, bO, ep int32
	var ae, as, at, au, cI, cJ, eq, av, bd, V, be, bf, bg, bh, er, cK int32
	var es, cL, et, eu, ev, ew, ex, cM, ey, af, ez, eA, eB, eC, eD, eE int32
	var eF, cN, eG, eH, eI, cO, cP, bP, eJ, cQ, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, eS, cR, eT, eU, eV, eW, eX, eY, eZ, aw, ax, ay, az, aA int32
	var aB, aC, e0, t, W, u, O, X, q, v, P, e1, e2, e3, bi, bj int32
	var bk, e4, e5, aD, aE, aF, aG, aH, aI, aJ, aK, e6, bQ, e7, e8, e9 int32
	var w, x, y, z, A, B, C, D, E, F, fa, fb, fc, fd, fe, ff int32
	var h, fg, fh, fi int32
	var bR, fj, fk, fl, bl, aL, bm, fm, cS, fn, Y, fo, bn, G, fp, cT int64
	var fq, Z, bo, cU, cV, cW, r, bp, cX, H, bq, fr, bS, Q, aM, I int64
	var J, K int64
	var bT, bU float64
	_, _ = dI, dV
	s = 0
	bR = 0
	cY = m.G1
	if cY == 2 {
		goto p
	}
	e = l0
	bV = l1
	d = l2
	bW = s
	bX = s
	bY = s
	br = s
	bZ = s
	ag = s
	b0 = s
	ah = s
	bl = bR
	aL = bR
	bm = bR
q:
	de = m.G1
	if de == 2 {
		goto r
	}
	k = s
s:
	dl = m.G1
	if dl == 0 {
		goto t
	}
	aN = bV
	R = bW
	aa = bX
	c = bY
	g = bZ
	bt = b0
u:
	dp = m.G1
	if dp == 0 {
		goto v
	}
	bv = aN
	bw = br
	bx = bt
w:
	ds = m.G1
	b6 = 0
	if base.B2i32(ds == b6)|base.B2i32(k == b6) != 0 {
		goto x
	}
	b8 = bx
y:
	aO = bv
	aj = bw
	i = b8
f:
	dv = m.G1
	if dv == 0 {
		goto z
	}
	aP = aO
	S = R
A:
	dw = m.G1
	if dw == 0 {
		goto B
	}
	bz = aP
	bA = aj
C:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	cc = aa
E:
	aQ = bz
	l = cc
	aR = bA
g:
	dC = m.G1
	if dC == 0 {
		goto F
	}
	aS = aQ
	U = S
	am = aR
	bn = bl
	G = bm
G:
	dJ = m.G1
	if dJ == 0 {
		goto H
	}
	bE = aS
	bF = ag
I:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(k == 2) != 0 {
		goto J
	}
	cj = am
K:
	aT = bE
	j = cj
	aU = bF
h:
	dP = m.G1
	if dP == 0 {
		goto L
	}
	bG = aT
	cm = U
	cn = aU
	N = ah
	bo = aL
M:
	dX = m.G1
	if dX == 0 {
		goto N
	}
	aW = bG
	n = cm
	o = cn
	r = bn
	bp = bo
O:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(k == 3) != 0 {
		goto P
	}
	aX = aW
Q:
	d1 = m.G1
	if d1 == 0 {
		goto R
	}
	aY = aX
	H = bp
S:
	d2 = m.G1
	if d2 == 0 {
		goto T
	}
	aZ = aY
	a0 = l
	ap = i
U:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(k == 4) != 0 {
		goto V
	}
W:
	d8 = m.G1
	if d8 == 0 {
		goto X
	}
	a1 = aZ
	a2 = a0
	p = ap
i:
	eb = m.G1
	if eb == 0 {
		goto Y
	}
	a3 = a1
	ac = a2
Z:
	ec = m.G1
	if ec == 0 {
		goto aa
	}
	a4 = a3
ab:
	ed = m.G1
	if ed == 0 {
		goto ac
	}
	a5 = a4
ad:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(k == 5) != 0 {
		goto ae
	}
	a6 = a5
af:
	eh = m.G1
	if eh == 0 {
		goto ag
	}
	cu = ac
ah:
	cv = a6
	a7 = cu
ai:
	ej = m.G1
	if ej == 0 {
		goto aj
	}
	av = e
	bd = cv
	V = d
	be = n
	bf = a7
	bg = j
	bh = o
ak:
	er = m.G1
	if av != 0 {
		goto al
	}
	cK = 1
am:
	if cK != 0 {
		goto an
	}
ao:
	eY = m.G1
	if eY == 0 {
		goto ap
	}
aq:
	aw = av
	ax = bd
	ay = V
	az = be
	aA = bf
	aB = bg
	aC = bh
j:
	e0 = m.G1
	if e0 == 0 {
		goto ar
	}
	t = aw
	W = ax
	u = ay
	O = az
	X = aA
	q = aB
	v = aC
	P = p
	Q = H
k:
	e1 = m.G1
	if e1 == 0 {
		goto as
	}
	bi = W
	bj = u
	bk = X
at:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(k == 7) != 0 {
		goto au
	}
av:
	aD = t
	aE = bi
	aF = bj
	aG = O
	aH = bk
	aI = q
	aJ = v
	aK = P
	aM = Q
d:
	e6 = m.G1
	if e6 != 0 {
		goto aw
	}
	bQ = c + 48
ax:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(k == 8) != 0 {
		goto ay
	}
l:
	e9 = m.G1
	if e9 == 0 {
		goto az
	}
aA:
	m.StepsLeft = b
	return
p:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 68
	c2 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fj = *(*int64)(unsafe.Add(a, uint32(f)+32))
	da = *(*int32)(unsafe.Add(a, uint32(f)+40))
	db = *(*int32)(unsafe.Add(a, uint32(f)+44))
	fk = *(*int64)(unsafe.Add(a, uint32(f)+48))
	fl = *(*int64)(unsafe.Add(a, uint32(f)+56))
	dc = *(*int32)(unsafe.Add(a, uint32(f)+64))
	dd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = c3
	bV = dd
	d = c4
	bW = c5
	bX = c6
	bY = c7
	br = c8
	bZ = c9
	ag = da
	b0 = db
	ah = dc
	bl = fj
	aL = fk
	bm = fl
	goto q
a:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = F
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = D
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = E
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 68
	m.StepsLeft = b
	return
r:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	k = dk
	goto s
t:
	dm = m.G0
	b1 = dm - 352
	m.G0 = b1
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+20))
	bs = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = base.B2i32(b2 == bs)
	R = b2
	aa = bs
	c = b1
	g = do
	bt = bs
	goto u
v:
	if aN != 0 {
		aO = aN
		aj = br
		i = bt
		goto f
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(R)+16)))
	b3 = 514
	if ai&b3 != b3 {
		goto aB
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+18)))
	dq = base.B2i32(b4 != 1)
	if b4 == 1 {
		dr = *(*int32)(unsafe.Add(a, uint32(R)+8))
		aO = dq
		aj = ai
		i = dr
		goto f
	}
aB:
	b5 = 0
	bu = ai & 1
	if bu != 0 {
		aO = bu
		aj = ai
		i = b5
		goto f
	}
	bv = bu
	bw = ai
	bx = b5
	goto w
x:
	b7 = 1
	m.StepsLeft = b - 1
	dt = Fn1677(m, R, b7)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == b7 {
		w = e
		x = bv
		y = d
		z = R
		A = aa
		B = bw
		C = ag
		D = bx
		E = ah
		I = bl
		J = aL
		K = bm
		F = 0
		goto a
	}
	b8 = dt
	goto y
z:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = base.B2i32(b9 == 0)
	S = b9
	goto A
B:
	if aP != 0 {
		aQ = aP
		l = aa
		aR = aj
		goto g
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(S)+16)))
	ca = 514
	if ak&ca != ca {
		goto aC
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(S)+18)))
	dx = base.B2i32(cb != 1)
	if cb == 1 {
		dy = *(*int32)(unsafe.Add(a, uint32(S)+8))
		aQ = dx
		l = dy
		aR = ak
		goto g
	}
aC:
	by = ak & 1
	if by != 0 {
		aQ = by
		l = aa
		aR = ak
		goto g
	}
	bz = by
	bA = ak
	goto C
D:
	bB = 1
	m.StepsLeft = b - 1
	dA = Fn1677(m, S, bB)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == bB {
		w = e
		x = bz
		y = d
		z = S
		A = aa
		B = bA
		C = ag
		D = i
		E = ah
		I = bl
		J = aL
		K = bm
		F = bB
		goto a
	}
	cc = dA
	goto E
F:
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(T)+16)))
	if bC&36 != 0 {
		goto aD
	}
	if bC&8 != 0 {
		goto aE
	}
	cS = 0
	if bC&18 == 0 {
		Y = cS
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dD == 0 {
		Y = cS
		goto b
	}
	dE = m.G0
	cd = 16
	al = dE - cd
	m.G0 = al
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(T)+18)))
	m.StepsLeft = b - 1
	dI = Fn1838(m, dF, al+8, dG, dH)
	a = m.M
	b = m.StepsLeft
	fn = *(*int64)(unsafe.Add(a, uint32(al)+8))
	m.G0 = al + cd
	Y = fn
b:
	fo = *(*int64)(unsafe.Add(a, uint32(g)+32))
	ce = 0
	cf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = base.B2i32(cf == ce)
	U = cf
	am = ce
	bn = Y
	G = fo
	goto G
aD:
	fm = *(*int64)(unsafe.Add(a, uint32(T)))
	Y = fm
	goto b
aE:
	bT = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(bT, float64(-9.223372036854775e+18)) != 0 {
		goto aF
	}
	if base.F64_gt(bT, float64(9.223372036854775e+18)) != 0 {
		goto aG
	}
	Y = base.I64_trunc_sat_f64_s(bT)
	goto b
aF:
	Y = int64(-9223372036854775807 - 1)
	goto b
aG:
	Y = 9223372036854775807
	goto b
H:
	if aS != 0 {
		aT = aS
		j = am
		aU = ag
		goto h
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(U)+16)))
	cg = 514
	if an&cg != cg {
		goto aH
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(U)+18)))
	dK = base.B2i32(ch != 1)
	if ch == 1 {
		dL = *(*int32)(unsafe.Add(a, uint32(U)+8))
		aT = dK
		j = dL
		aU = an
		goto h
	}
aH:
	bD = an & 1
	if bD != 0 {
		aT = bD
		j = am
		aU = an
		goto h
	}
	bE = bD
	bF = an
	goto I
J:
	ci = 1
	m.StepsLeft = b - 1
	dN = Fn1677(m, U, ci)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == ci {
		w = e
		x = bE
		y = d
		z = U
		A = l
		B = am
		C = bF
		D = i
		E = ah
		I = bn
		J = aL
		K = G
		F = 2
		goto a
	}
	cj = dN
	goto K
L:
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(L)+16)))
	if aV&36 != 0 {
		goto aI
	}
	if aV&8 != 0 {
		goto aJ
	}
	cT = 0
	if aV&18 == 0 {
		Z = cT
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if dQ == 0 {
		Z = cT
		goto c
	}
	dR = m.G0
	ck = 16
	ao = dR - ck
	m.G0 = ao
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(L)+18)))
	m.StepsLeft = b - 1
	dV = Fn1838(m, dS, ao+8, dT, dU)
	a = m.M
	b = m.StepsLeft
	fq = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	m.G0 = ao + ck
	Z = fq
c:
	dW = *(*int32)(unsafe.Add(a, uint32(g)+388))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(g)+388)) = cl
	bG = base.B2i32(i == cl)
	cm = L
	cn = aV
	N = dW
	bo = Z
	goto M
aI:
	fp = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	Z = fp
	goto c
aJ:
	bU = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(bU, float64(-9.223372036854775e+18)) != 0 {
		goto aK
	}
	if base.F64_gt(bU, float64(9.223372036854775e+18)) != 0 {
		goto aL
	}
	Z = base.I64_trunc_sat_f64_s(bU)
	goto c
aK:
	Z = int64(-9223372036854775807 - 1)
	goto c
aL:
	Z = 9223372036854775807
	goto c
N:
	if bG != 0 {
		goto l
	}
	if l == 0 {
		goto l
	}
	cU = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if base.I32_wrap_i64(bo) != 0 {
		goto aM
	}
	cW = bo
aN:
	aW = c + 48
	n = base.I32_wrap_i64(bn)
	o = 0
	r = cU
	bp = cW
	goto O
aM:
	cV = cU & -1610612737
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cV
	cW = cV
	goto aN
P:
	m.StepsLeft = b - 1
	dZ = Fn2667(m, aW, i, g, l, n)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		w = e
		x = aW
		y = d
		z = n
		A = l
		B = j
		C = o
		D = i
		E = N
		I = r
		J = bp
		K = G
		F = 3
		goto a
	}
	aX = dZ
	goto Q
R:
	if aX != 0 {
		t = e
		W = aX
		u = d
		O = n
		X = l
		q = j
		v = o
		P = i
		Q = bp
		goto k
	}
	cX = G & 67108864
	aY = base.B2i32(cX != 0)
	H = cX
	goto S
T:
	if aY != 0 {
		a1 = aY
		a2 = l
		p = i
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+316))
	d3 = base.B2i32(ab == 0)
	if ab == 0 {
		a1 = d3
		a2 = ab
		p = i
		goto i
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+43)))
	d4 = base.B2i32(co != 2)
	if co != 2 {
		a1 = d4
		a2 = ab
		p = i
		goto i
	}
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bq
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bq
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bq
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bq
	cp = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cp
	d5 = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	aZ = cp
	a0 = d5
	ap = c + 12
	goto U
V:
	m.StepsLeft = b - 1
	Fn2334(m, aZ, a0, ap)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		w = e
		x = aZ
		y = d
		z = n
		A = a0
		B = j
		C = o
		D = ap
		E = N
		I = r
		J = H
		K = G
		F = 4
		goto a
	}
	goto W
X:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cq = 0
	cr = base.B2i32(d9 == cq)
	ea = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cs = base.B2i32(ea == cq)
	t = e
	W = cr
	u = d
	O = n
	X = cs
	q = j
	v = cr | cs
	P = ap
	Q = H
	goto k
Y:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+324))
	a3 = base.B2i32(ct == 0)
	ac = ct
	goto Z
aa:
	if a3 != 0 {
		aw = e
		ax = a3
		ay = d
		az = n
		aA = ac
		aB = j
		aC = o
		goto j
	}
	a4 = base.B2i32(H != 0)
	goto ab
ac:
	if a4 != 0 {
		cv = a4
		a7 = ac
		goto ai
	}
	a5 = c + 48
	goto ad
ae:
	m.StepsLeft = b - 1
	ef = Fn2670(m, a5)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		w = e
		x = a5
		y = d
		z = n
		A = ac
		B = j
		C = o
		D = p
		E = N
		I = r
		J = H
		K = G
		F = 5
		goto a
	}
	a6 = ef
	goto af
ag:
	if a6 != 0 {
		t = e
		W = a6
		u = d
		O = n
		X = ac
		q = j
		v = o
		P = p
		Q = H
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+324))
	cu = ei
	goto ah
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	if a8 == 0 {
		goto aO
	}
	ek = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bH = ek + 12
	cw = -1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = cw + 1
	cy = *(*int32)(unsafe.Add(a, uint32(bH)))
	if a8 != cy {
		bH = bH + 16
		cw = cx
		goto aP
	}
	cz = cy
	aq = cx
aQ:
	cA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bI = cA - 1
	if cA <= 0 {
		goto aR
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ad = bI
	bJ = el + bI<<4
	cB = a8
	cC = o
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if cD == 0 {
		cG = cB
		cH = cC
		goto m
	}
	bK = cD
	a9 = p
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ar == bL {
		goto aU
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[30]))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[30]))))
	if cE != em {
		cG = ar
		cH = cE
		goto m
	}
aV:
	cF = 1
	bK = bK + cF
	a9 = a9 + cF
	goto aT
aO:
	cz = a7
	aq = -32768
	goto aQ
e:
	cI = base.B2i32(ae != aq)
	if ae != aq {
		aw = e
		ax = cI
		ay = ae
		az = as
		aA = at
		aB = aq
		aC = au
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+17)))
	av = base.B2i32(eq&144 == 0)
	bd = cI
	V = cJ
	be = as
	bf = at
	bg = aq
	bh = au
	goto ak
aR:
	ae = bI
	as = a8
	at = cz
	au = o
	goto e
aW:
	ae = -1
	as = bN
	at = ep
	au = bO
	goto e
m:
	if ad != 0 {
		bN = cG
		bO = cH
		goto n
	}
	ba = 0
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+p))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[31]))))
	bM = base.B2i32(bb != bc)
	if bM == 0 {
		goto aY
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[30]))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[30]))))
	if en != eo {
		bN = bb
		bO = bM
		goto n
	}
aZ:
	ba = ba + 1
	goto aX
aU:
	if ar != 0 {
		goto aV
	}
	ae = ad
	as = ar
	at = a9
	au = bL
	goto e
n:
	ep = base.B2i32(0 < ad)
	if 0 < ad {
		ad = ad - 1
		bJ = bJ - 16
		cB = bN
		cC = bO
		goto aS
	}
	goto aW
aY:
	if bc != 0 {
		goto aZ
	}
	ae = 0
	as = bb
	at = bc
	au = bM
	goto e
al:
	cK = er
	goto am
an:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(k == 6) != 0 {
		goto a0
	}
a1:
	eX = m.G1
	if eX == 0 {
		aw = av
		ax = bd
		ay = V
		az = be
		aA = bf
		aB = bg
		aC = bh
		goto j
	}
	goto ao
a0:
	cL = 0
	et = m.G1
	if et == 2 {
		goto a2
	}
	af = V
	bS = 1
a3:
	ez = m.G1
	if ez == 2 {
		goto a4
	}
	cN = cL
a5:
	eG = m.G1
	eH = m.G1
	if eH != 0 {
		goto a6
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	cO = base.B2i32(eI&144 == 0)
a7:
	if cO != 0 {
		goto a8
	}
	cP = 1
a9:
	bP = 0
	eJ = m.G1
	if base.B2i32(eJ == bP)|base.B2i32(cN == bP) != 0 {
		goto ba
	}
	cQ = bP
bb:
	if cQ != 0 {
		goto bc
	}
bd:
	eL = m.G1
	if eL == 0 {
		goto be
	}
o:
	eW = m.G1
	if eW == 1 {
		w = av
		x = bd
		y = V
		z = be
		A = bf
		B = bg
		C = bh
		D = p
		E = N
		I = r
		J = H
		K = G
		F = 6
		goto a
	}
	goto a1
a2:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 12
	ex = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(cM)))
	fr = *(*int64)(unsafe.Add(a, uint32(cM)+4))
	af = ey
	bS = fr
	goto a3
bf:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = af
	*(*int64)(unsafe.Add(a, uint32(cR)+4)) = bS
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 12
	goto o
a4:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	cN = eF
	goto a5
a6:
	cO = cL
	goto a7
a8:
	cP = eG
	goto a9
ba:
	cQ = cP
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn1730(m, af)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto bf
	}
	goto bd
be:
	eM = 4
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(eM)
	*(*int64)(unsafe.Add(a, uint32(af))) = bS
	goto o
ap:
	eZ = 4
	*(*uint16)(unsafe.Add(a, uint32(V)+16)) = uint16(eZ)
	*(*int64)(unsafe.Add(a, uint32(V))) = 1
	goto aq
ar:
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = r
	aD = aw
	aE = ax
	aF = ay
	aG = az
	aH = aA
	aI = aB
	aJ = aC
	aK = p
	aM = H
	goto d
as:
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = r
	if v != 0 {
		aD = t
		aE = W
		aF = u
		aG = O
		aH = X
		aI = q
		aJ = v
		aK = P
		aM = Q
		goto d
	}
	if q == 0 {
		aD = t
		aE = W
		aF = u
		aG = O
		aH = X
		aI = q
		aJ = v
		aK = P
		aM = Q
		goto d
	}
	if r&268435457 == 1 {
		aD = t
		aE = W
		aF = u
		aG = O
		aH = X
		aI = q
		aJ = v
		aK = P
		aM = Q
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bi = e2
	bj = e3
	bk = c + 48
	goto at
au:
	m.StepsLeft = b - 1
	Fn2673(m, t, q, bi, bj, bk)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		w = t
		x = bi
		y = bj
		z = O
		A = bk
		B = q
		C = v
		D = P
		E = N
		I = r
		J = Q
		K = G
		F = 7
		goto a
	}
	goto av
aw:
	bQ = aD
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2674(m, bQ)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		w = bQ
		x = aE
		y = aF
		z = aG
		A = aH
		B = aI
		C = aJ
		D = aK
		E = N
		I = r
		J = aM
		K = G
		F = 8
		goto a
	}
	goto l
az:
	*(*int32)(unsafe.Add(a, uint32(g)+388)) = N
	m.G0 = c + 352
	goto aA
}
func Fn2754(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cW, cX, cY, cZ, c0, t, c1, c2, c3, c4, c5, c6, c7, c8, q int32
	var r, bx, by, N, O, bz, bA, c9, da, db, dc, dd, de, df, f, dg int32
	var dh, bB, di, dj, bC, dk, al, am, e, an, dl, bD, dm, bE, ao, dn int32
	var do, dp, dq, dr, ap, ds, dt, du, dv, aq, G, bF, bG, dw, dx, dy int32
	var dz, dA, dB, dC, aZ, dD, dE, ar, g, dF, dG, as, dH, bH, dI, bI int32
	var dJ, dK, dL, dM, dN, bJ, a0, dO, dP, X, dQ, bK, dR, dS, bL, dT int32
	var bM, dU, dV, bN, dW, bO, bP, a1, dX, dY, dZ, d0, bQ, bR, bS, d1 int32
	var d2, d3, d4, d5, d6, at, d7, d8, d9, au, ea, a2, eb, a3, ec, ed int32
	var bT, c, ee, av, ef, Y, eg, bU, eh, bV, bW, ei, ej, ek, el, em int32
	var aw, en, eo, ep, eq, H, a4, P, a5, er, es, et, eu, ev, ew, ex int32
	var ey, bX, ez, eA, bY, eB, eC, eD, eE, eF, eG, eH, eI, eJ, ax, eK int32
	var eL, eM, bZ, eN, eO, eP, b0, eQ, b1, eR, b2, b3, b4, a6, eS, eT int32
	var ay, eU, eV, b5, eW, eX, eY, a7, b6, b7, az, b8, a8, eZ, Q, aA int32
	var R, Z, e0, b9, e1, e2, e3, e4, e5, aB, e6, e7, e8, e9, I, a9 int32
	var S, ba, fa, fb, fc, fd, fe, ff, fg, fh, ca, fi, fj, cb, fk, fl int32
	var fm, fn, fo, fp, fq, fr, fs, aC, ft, fu, fv, fw, fx, cc, cd, bb int32
	var fy, ce, fz, fA, aD, aE, aF, fB, fC, aa, cf, fD, cg, ch, fE, fF int32
	var fG, ci, fH, fI, bc, bd, be, bf, fJ, fK, cj, ck, cl, A, bg, cm int32
	var fL, fM, ab, T, aG, fN, cn, fO, co, fP, cp, fQ, fR, ac, cq, fS int32
	var cr, fT, cs, ct, ad, d, cu, x, fU, fV, J, cv, fW, fX, fY, aH int32
	var fZ, cw, f0, aI, cx, f1, aJ, K, f2, f3, aK, f4, f5, f6, bh, f7 int32
	var f8, f9, ga, gb, cy, cz, cA, aL, gc, gd, ae, ge, gf, gg, cB, aM int32
	var aN, gh, bi, bj, cC, cD, gi, gj, aO, B, C, gk, gl, cE, af, gm int32
	var cF, gn, gp, gq, bk, gr, cG, gs, gt, bl, cH, D, u, y, gu, gv int32
	var bm, gw, gx, bn, gy, aP, ag, gz, gA, aQ, gB, gC, gD, bo, gE, gF int32
	var gG, gH, gI, cI, cJ, cK, cL, gJ, gK, bp, gL, gM, gN, gO, gP, bq int32
	var gQ, gR, gS, gT, h, i, j, k, l, n, gU, gV, gW, gX, gY, gZ int32
	var v, g0, g1, g2 int32
	var cM, g3, g4, aR, aS, cN, cO, aT, s, g5, g6, g7, ah, ai, g8, aU int64
	var aV, br, bs, g9, cP, bt, cQ, ha, w, L, cR, cS, U, aj, bu, hb int64
	var aW, cT, cU, cV, z, V, aX, ak, aY, hc, W, hd, E, bv, bw, o int64
	var p int64
	_, _, _, _ = f8, ga, gF, gH
	F = 0
	cM = 0
	cW = m.G1
	if cW == 2 {
		goto n
	}
	q = l0
	r = l1
	bx = F
	by = F
	N = F
	O = F
	bz = F
	bA = F
	aR = cM
	aS = cM
o:
	c9 = m.G1
	if c9 == 2 {
		goto p
	}
	f = F
q:
	dg = m.G1
	if dg == 0 {
		goto r
	}
	al = bx
	am = by
	e = bz
	an = bA
s:
	dl = m.G1
	if al != 0 {
		goto t
	}
	bD = 1
u:
	if bD != 0 {
		goto v
	}
	a3 = am
w:
	ec = m.G1
	if ec == 0 {
		goto x
	}
	bT = a3
y:
	c = bT
z:
	ee = m.G1
	if ee != 0 {
		goto A
	}
	av = base.B2i32(c == 0)
B:
	ef = m.G1
	if ef == 0 {
		goto C
	}
	Y = av
	aT = aR
	s = aS
D:
	eg = m.G1
	if Y != 0 {
		goto E
	}
	bU = 1
F:
	if bU != 0 {
		goto G
	}
H:
	eP = m.G1
	if eP == 0 {
		goto I
	}
	b2 = Y
	b3 = N
J:
	b4 = b2
	a6 = b3
K:
	eS = m.G1
	if eS == 0 {
		goto L
	}
	ay = b4
M:
	eU = m.G1
	if eU == 0 {
		goto N
	}
O:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
Q:
	eX = m.G1
	if eX == 0 {
		goto f
	}
R:
	eY = m.G1
	if eY == 0 {
		goto S
	}
	aA = ay
	R = a6
	Z = O
	ai = aT
T:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(f == 3) != 0 {
		goto U
	}
V:
	fx = m.G1
	if fx == 0 {
		goto W
	}
	bb = aA
X:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
Z:
	fA = m.G1
	if fA == 0 {
		goto f
	}
	aD = bb
	aE = R
	aF = Z
	aU = ai
	aV = s
aa:
	fB = m.G1
	fC = m.G1
	if fC != 0 {
		goto ab
	}
	aa = base.B2i32(an&16 == 0)
ac:
	if aa != 0 {
		goto ad
	}
	cf = 1
ae:
	if cf != 0 {
		goto af
	}
ag:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	fI = m.G1
	if fI == 0 {
		goto c
	}
	bc = aa
	bd = aD
	be = aE
	bf = aF
	br = aU
	bs = aV
h:
	fJ = m.G1
	if fJ == 0 {
		goto aj
	}
	cj = bd
	ck = be
ak:
	cl = bc
	A = cj
	bg = ck
	cm = bf
	cP = br
	bt = bs
al:
	fL = m.G1
	if fL == 0 {
		goto am
	}
	cs = bg
	ct = cm
	cU = cP
	cV = bt
an:
	ad = cl
	d = A
	cu = cs
	x = ct
	z = cU
	V = cV
ao:
	fU = m.G1
	fV = m.G1
	if fV != 0 {
		goto ap
	}
	J = base.B2i32(an&16 == 0)
aq:
	if J != 0 {
		goto ar
	}
	cv = 1
as:
	if cv != 0 {
		goto at
	}
	bj = ad
	cC = J
	cD = x
	W = V
au:
	gi = m.G1
	if gi == 0 {
		goto av
	}
	aO = bj
	B = cC
	C = cD
aw:
	gk = m.G1
	if gk == 0 {
		goto ax
	}
	af = aO
ay:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
aA:
	gp = m.G1
	if gp == 0 {
		goto aB
	}
	bk = af
aC:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(f == 11) != 0 {
		goto aD
	}
aE:
	gt = m.G1
	if gt == 0 {
		goto aF
	}
	cH = bk
aG:
	D = cH
	u = B
	y = C
	E = W
b:
	gu = m.G1
	if gu == 0 {
		goto aH
	}
	bm = D
aI:
	gw = m.G1
	if gw == 0 {
		goto aJ
	}
	aP = bm
	ag = c
	bw = E
aK:
	gz = m.G1
	if gz == 0 {
		goto aL
	}
	aQ = aP
aM:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(f == 12) != 0 {
		goto aN
	}
	bo = u
aO:
	gE = m.G1
	if gE == 0 {
		goto aP
	}
	cJ = aQ
aQ:
	cK = cJ
	cL = bo
aR:
	gJ = m.G1
	if gJ == 0 {
		goto aS
	}
	bp = cK
aT:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(f == 13) != 0 {
		goto aU
	}
g:
	gN = m.G1
	if gN == 0 {
		goto aV
	}
c:
	gP = m.G1
	if gP == 0 {
		goto aW
	}
f:
	gT = m.G1
	if gT == 0 {
		goto aX
	}
aY:
	m.StepsLeft = b
	return
n:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 48
	c0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(t)))
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	g3 = *(*int64)(unsafe.Add(a, uint32(t)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	g4 = *(*int64)(unsafe.Add(a, uint32(t)+36))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+44))
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	q = c1
	r = c8
	bx = c2
	by = c3
	N = c4
	O = c5
	bz = c6
	bA = c7
	aR = g3
	aS = g4
	goto o
a:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = n
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(v)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = an
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 48
	m.StepsLeft = b
	return
p:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	f = df
	goto q
r:
	dh = m.G0
	bB = dh - 128
	m.G0 = bB
	di = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dk = int32(*(*int16)(unsafe.Add(a, uint32(bC)+16)))
	al = base.B2i32(dk < 0)
	am = bC
	e = bB
	an = dj
	goto s
t:
	bD = dl
	goto u
v:
	dm = m.G1
	bE = 0
	if base.B2i32(dm == bE)|base.B2i32(f == bE) != 0 {
		goto aZ
	}
	a2 = am
a0:
	eb = m.G1
	if eb == 0 {
		c = a2
		goto z
	}
	a3 = a2
	goto w
aZ:
	ao = 0
	dn = m.G1
	if dn == 2 {
		goto a1
	}
	aq = q
	G = ao
	bF = ao
	bG = ao
a2:
	dw = m.G1
	if dw == 2 {
		goto a3
	}
	aZ = ao
a4:
	dD = m.G1
	if dD == 0 {
		goto a5
	}
	ar = bF
	g = bG
a6:
	dF = m.G1
	if dF == 0 {
		goto a7
	}
	as = aq
a8:
	dH = m.G1
	if as != 0 {
		goto a9
	}
	bH = 1
ba:
	if bH != 0 {
		goto bb
	}
bc:
	dL = m.G1
	if dL == 0 {
		goto bd
	}
i:
	dN = m.G1
	if dN == 0 {
		goto be
	}
	a0 = as
bf:
	dO = m.G1
	if dO == 0 {
		goto bg
	}
	X = ar
bh:
	dQ = m.G1
	if X != 0 {
		goto bi
	}
	bK = 1
bj:
	if bK != 0 {
		goto bk
	}
	bN = X
bl:
	dW = m.G1
	if dW == 0 {
		goto bm
	}
	bP = bN
bn:
	a1 = bP
bo:
	dX = m.G1
	if dX == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ea = m.G1
	if ea == 1 {
		h = r
		i = al
		j = am
		k = N
		l = O
		o = aR
		p = aS
		n = 0
		goto a
	}
	a2 = au
	goto a0
a1:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(ap)))
	dt = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	du = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = ds
	G = dt
	bF = dv
	bG = du
	goto a2
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bS
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bQ
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bR
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	au = 0
	goto d
a3:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aZ = dC
	goto a4
a5:
	dE = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(0 < G)
	g = dE
	goto a6
a7:
	if ar != 0 {
		a0 = aq
		goto bf
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	as = base.B2i32(dG&144 == 0)
	goto a8
a9:
	bH = dH
	goto ba
bb:
	dI = m.G1
	bI = 0
	if base.B2i32(dI == bI)|base.B2i32(aZ == bI) != 0 {
		goto bq
	}
br:
	dK = m.G1
	if dK == 0 {
		goto i
	}
	goto bc
bq:
	m.StepsLeft = b - 1
	Fn1730(m, g)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bQ = as
		bR = ar
		bS = 0
		goto j
	}
	goto br
bd:
	dM = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dM)
	goto i
be:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bJ
	au = bJ
	goto d
bg:
	dP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	X = base.B2i32(G <= dP)
	goto bh
bi:
	bK = dQ
	goto bj
bk:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(aZ == 1) != 0 {
		goto bs
	}
	bM = X
bt:
	dU = m.G1
	if dU == 0 {
		goto bu
	}
	bN = bM
	goto bl
bs:
	m.StepsLeft = b - 1
	dS = Fn1726(m, g, G, 0)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dT = m.G1
	if dT == bL {
		bQ = a0
		bR = X
		bS = bL
		goto j
	}
	bM = dS
	goto bt
bu:
	dV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = dV
	goto bo
bm:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bO
	bP = bO
	goto bn
bp:
	dY = 32768
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dY)
	dZ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ
	if a1 == 0 {
		goto bv
	}
	if G != 0 {
		goto bw
	}
bx:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = d0
	goto d
bv:
	au = 0
	goto d
bw:
	base.MemoryFill(m, a1, int32(0), G)
	goto bx
x:
	ed = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	bT = ed
	goto y
A:
	av = al
	goto B
C:
	if av != 0 {
		aD = av
		aE = N
		aF = O
		aU = aR
		aV = aS
		goto aa
	}
	cN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	Y = base.B2i32(uint64(cO+2) < uint64(cN))
	aT = cN
	s = cO
	goto D
E:
	bU = eg
	goto F
G:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 1) != 0 {
		goto by
	}
bz:
	eO = m.G1
	if eO == 0 {
		b4 = Y
		a6 = N
		goto K
	}
	goto H
by:
	bV = 2
	bW = 0
	ei = m.G1
	if ei == bV {
		goto bA
	}
	H = c
	a4 = 16777334
	P = bV
	a5 = bW
bB:
	er = m.G1
	es = m.G1
	if es == 2 {
		goto bC
	}
	bX = bW
bD:
	if base.B2i32(er == 0)|base.B2i32(bX == 0) != 0 {
		goto bE
	}
	bY = a5
bF:
	eB = m.G1
	if bY|eB == 0 {
		goto bG
	}
k:
	bZ = 1
	eN = m.G1
	if eN == bZ {
		h = r
		i = Y
		j = c
		k = N
		l = O
		o = aT
		p = s
		n = bZ
		goto a
	}
	goto bz
bA:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 16
	em = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(aw)))
	eo = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	H = en
	a4 = eo
	P = ep
	a5 = eq
	goto bB
bH:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = H
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a5
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	goto k
bC:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bX = ey
	goto bD
bE:
	m.StepsLeft = b - 1
	ez = Fn2210(m, H, P)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto bH
	}
	bY = ez
	goto bF
bG:
	if P != 0 {
		goto bI
	}
bJ:
	g5 = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = g5 + base.I64_extend_i32_u(P)
	goto k
bI:
	eC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(H)+16))
	base.MemoryCopy(m, eC+eD, a4, P)
	goto bJ
I:
	b0 = base.I32_wrap_i64(s)
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = b0 + eQ
	eR = 125
	*(*uint16)(unsafe.Add(a, uint32(b1))) = uint16(eR)
	g6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g6 + 2
	b2 = b1
	b3 = b0
	goto J
L:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	ay = base.B2i32(eT == 0)
	goto M
N:
	if ay != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	goto O
P:
	b5 = 0
	m.StepsLeft = b - 1
	Fn2216(m, c, b5, b5)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		h = r
		i = ay
		j = c
		k = a6
		l = O
		o = aT
		p = s
		n = 2
		goto a
	}
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	g7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ah = g7 - 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	b7 = base.B2i32(b6 == 123)
	if b6 == 123 {
		ad = r
		d = c
		cu = a7
		x = b7
		z = ah
		V = s
		goto ao
	}
	if r != 0 {
		cl = r
		A = c
		bg = a7
		cm = b7
		cP = ah
		bt = s
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	az = e + 26
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 100
	b8 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(b8)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = eZ + b8
	if !(uint32(Q) <= 99) {
		aA = Q
		R = a8
		Z = az
		ai = ah
		goto T
	}
	if Q != 0 {
		goto bK
	}
bL:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(Q)
	bc = r
	bd = Q
	be = a8
	bf = az
	br = ah
	bs = s
	goto h
bK:
	base.MemoryCopy(m, az, a8, Q)
	goto bL
U:
	b9 = 0
	e1 = m.G1
	if e1 == 2 {
		goto bM
	}
	I = e
	a9 = R
	S = aA
	ba = b9
bN:
	fa = m.G1
	fb = m.G1
	if fb == 2 {
		goto bO
	}
	ca = b9
bP:
	if base.B2i32(fa == 0)|base.B2i32(ca == 0) != 0 {
		goto bQ
	}
	cb = ba
bR:
	fk = m.G1
	if cb|fk == 0 {
		goto bS
	}
l:
	fw = m.G1
	if fw == 1 {
		h = r
		i = aA
		j = c
		k = R
		l = Z
		o = ai
		p = s
		n = 3
		goto a
	}
	goto V
bM:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 16
	e5 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	I = e6
	a9 = e7
	S = e8
	ba = e9
	goto bN
bT:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = I
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = ba
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 16
	goto l
bO:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	ca = fh
	goto bP
bQ:
	m.StepsLeft = b - 1
	fi = Fn2210(m, I, S)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto bT
	}
	cb = fi
	goto bR
bS:
	if S != 0 {
		goto bU
	}
bV:
	g8 = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = g8 + base.I64_extend_i32_u(S)
	goto l
bU:
	fl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(I)+16))
	base.MemoryCopy(m, fl+fm, a9, S)
	goto bV
W:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	cd = base.B2i32(cc == 0)
	if cc == 0 {
		bc = r
		bd = cd
		be = R
		bf = Z
		br = ai
		bs = s
		goto h
	}
	bb = cd
	goto X
Y:
	ce = 0
	m.StepsLeft = b - 1
	Fn2216(m, e, ce, ce)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		h = r
		i = bb
		j = c
		k = R
		l = Z
		o = ai
		p = s
		n = 4
		goto a
	}
	goto Z
ab:
	aa = r
	goto ac
ad:
	cf = fB
	goto ae
af:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(f == 5) != 0 {
		goto bW
	}
bX:
	fF = m.G1
	if fF == 0 {
		goto c
	}
	goto ag
bW:
	cg = 1
	ch = 0
	m.StepsLeft = b - 1
	Fn1800(m, q, 17949776, cg, ch, ch)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == cg {
		h = aa
		i = aD
		j = c
		k = aE
		l = aF
		o = aU
		p = aV
		n = 5
		goto a
	}
	goto bX
ah:
	ci = 1
	m.StepsLeft = b - 1
	Fn1800(m, q, 16777241, 2, ci, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == ci {
		h = aa
		i = aD
		j = c
		k = aE
		l = aF
		o = aU
		p = aV
		n = 6
		goto a
	}
	goto ai
aj:
	g9 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g9 - 1
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = e
	ck = fK
	goto ak
am:
	fM = 123
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(fM)
	cQ = 1
	ha = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if 2 <= uint64(ha) {
		goto bY
	}
	aW = cQ
	cT = bt
bZ:
	cq = base.I32_wrap_i64(aW)
	fS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cr = cq + fS
	fT = 0
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(fT)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = aW
	cs = cr
	ct = cq
	cU = aW
	cV = cT
	goto an
bY:
	ab = 0
	w = cQ
	L = 1
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(T+base.I32_wrap_i64(L)))))
	if aG != 92 {
		goto b1
	}
	cn = base.I32_wrap_i64(w)
	fO = 92
	*(*uint8)(unsafe.Add(a, uint32(T+cn))) = uint8(fO)
	co = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cR = L + 1
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cR)+co))))
	*(*uint8)(unsafe.Add(a, uint32(co+cn+1))) = uint8(fP)
	ac = ab
	U = w + 2
	aj = cR
e:
	bu = aj + 1
	hb = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if uint64(bu) < uint64(hb) {
		ab = ac
		w = U
		L = bu
		goto b0
	}
	aW = U
	cT = bu
	goto bZ
b2:
	if aG != 64 {
		goto m
	}
	if ab != 0 {
		goto m
	}
	cp = 0
	cS = L + 1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(T+base.I32_wrap_i64(cS)))))
	if fQ == 44 {
		goto b3
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(T+base.I32_wrap_i64(w)-1))))
	ac = cp
	U = w - base.I64_extend_i32_u(base.B2i32(fR == 44))
	aj = L
	goto e
b1:
	if aG != 34 {
		goto b2
	}
	fN = 34
	*(*uint8)(unsafe.Add(a, uint32(T+base.I32_wrap_i64(w)))) = uint8(fN)
	ac = base.B2i32(ab == 0)
	U = w + 1
	aj = L
	goto e
m:
	*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)+T))) = uint8(aG)
	ac = ab
	U = w + 1
	aj = L
	goto e
b3:
	ac = cp
	U = w
	aj = cS
	goto e
ap:
	J = cu
	goto aq
ar:
	cv = fU
	goto as
at:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(f == 7) != 0 {
		goto b4
	}
b5:
	fY = m.G1
	if fY != 0 {
		goto b6
	}
	aH = base.B2i32(ad == 0)
b7:
	fZ = m.G1
	if fZ == 0 {
		goto b8
	}
	aJ = aH
	K = J
	ak = V
b9:
	f2 = m.G1
	if f2 == 0 {
		goto ca
	}
	aK = aJ
cb:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(f == 8) != 0 {
		goto cc
	}
	bh = x
cd:
	f7 = m.G1
	if f7 == 0 {
		goto ce
	}
	cz = aK
cf:
	cA = cz
	aL = bh
cg:
	gc = m.G1
	if gc == 0 {
		goto ch
	}
	ae = cA
ci:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(f == 9) != 0 {
		goto cj
	}
ck:
	gg = m.G1
	if gg == 0 {
		D = ae
		u = K
		y = aL
		E = ak
		goto b
	}
	cB = ae
	aM = K
	aN = aL
	aY = ak
cl:
	gh = m.G1
	if gh == 0 {
		goto cm
	}
	bj = cB
	cC = aM
	cD = aN
	W = aY
	goto au
b4:
	m.StepsLeft = b - 1
	Fn2219(m, d)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		h = ad
		i = d
		j = c
		k = J
		l = x
		o = z
		p = V
		n = 7
		goto a
	}
	goto b5
b6:
	aH = ad
	goto b7
b8:
	if aH != 0 {
		cB = aH
		aM = J
		aN = x
		aY = V
		goto cl
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if cw != 0 {
		D = cw
		u = J
		y = x
		E = V
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = f0 - 8
	aX = *(*int64)(unsafe.Add(a, uint32(aI)))
	cx = base.B2i32(uint64(aX) < 2)
	if cx != 0 {
		f1 = *(*int32)(unsafe.Add(a, _consts[25]))
		aJ = base.B2i32(f1 == 0)
		K = aI
		ak = aX
		goto b9
	}
	*(*int64)(unsafe.Add(a, uint32(aI))) = aX - 1
	D = cx
	u = aI
	y = x
	E = aX
	goto b
ca:
	if aJ != 0 {
		cA = aJ
		aL = x
		goto cg
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[26]))
	aK = f3
	goto cb
cc:
	m.StepsLeft = b - 1
	f5 = m.T0[aK].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		h = aK
		i = d
		j = c
		k = K
		l = x
		o = z
		p = ak
		n = 8
		goto a
	}
	bh = f5
	goto cd
ce:
	f8 = 18699368
	f9 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = f9 - bh
	ga = 18699404
	gb = *(*int32)(unsafe.Add(a, _consts[28]))
	cy = gb - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = cy
	cz = cy
	goto cf
ch:
	gd = *(*int32)(unsafe.Add(a, _consts[29]))
	ae = gd
	goto ci
cj:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		h = ae
		i = d
		j = c
		k = K
		l = aL
		o = z
		p = ak
		n = 9
		goto a
	}
	goto ck
cm:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if bi != 0 {
		D = bi
		u = aM
		y = aN
		E = aY
		goto b
	}
	hc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hc - 1
	D = bi
	u = aM
	y = aN
	E = aY
	goto b
av:
	gj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = base.B2i32(bj == 0)
	B = base.I32_wrap_i64(z)
	C = gj
	goto aw
ax:
	if aO != 0 {
		bk = aO
		goto aC
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if gl != 0 {
		goto cn
	}
	cE = 1148
co:
	af = cE
	goto ay
cn:
	cE = -1
	goto co
az:
	cF = 1
	m.StepsLeft = b - 1
	Fn1800(m, q, C, B, cF, af)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == cF {
		h = af
		i = d
		j = c
		k = B
		l = C
		o = z
		p = W
		n = 10
		goto a
	}
	goto aA
aB:
	gq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(gq)
	D = af
	u = B
	y = C
	E = W
	goto b
aD:
	cG = 1
	m.StepsLeft = b - 1
	Fn1800(m, q, C, B, cG, -1)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == cG {
		h = bk
		i = d
		j = c
		k = B
		l = C
		o = z
		p = W
		n = 11
		goto a
	}
	goto aE
aF:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if bl != 0 {
		D = bl
		u = B
		y = C
		E = W
		goto b
	}
	hd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hd - 1
	cH = bl
	goto aG
aH:
	if d == c {
		goto c
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	bm = gv
	goto aI
aJ:
	if bm != 0 {
		goto g
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = gx - 8
	bv = *(*int64)(unsafe.Add(a, uint32(bn)))
	if !(2 <= uint64(bv)) {
		gy = *(*int32)(unsafe.Add(a, _consts[25]))
		aP = base.B2i32(gy == 0)
		ag = bn
		bw = bv
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(bn))) = bv - 1
	goto g
aL:
	if aP != 0 {
		cK = aP
		cL = u
		goto aR
	}
	gA = *(*int32)(unsafe.Add(a, _consts[26]))
	aQ = gA
	goto aM
aN:
	m.StepsLeft = b - 1
	gC = m.T0[aQ].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		h = aQ
		i = d
		j = ag
		k = u
		l = y
		o = z
		p = bw
		n = 12
		goto a
	}
	bo = gC
	goto aO
aP:
	gF = 18699368
	gG = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = gG - bo
	gH = 18699404
	gI = *(*int32)(unsafe.Add(a, _consts[28]))
	cI = gI - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = cI
	cJ = cI
	goto aQ
aS:
	gK = *(*int32)(unsafe.Add(a, _consts[29]))
	bp = gK
	goto aT
aU:
	m.StepsLeft = b - 1
	m.T0[bp].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		h = bp
		i = d
		j = ag
		k = cL
		l = y
		o = z
		p = bw
		n = 13
		goto a
	}
	goto g
aV:
	gO = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(gO)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 26
	goto c
aW:
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	gQ = 74
	*(*uint8)(unsafe.Add(a, uint32(bq)+19)) = uint8(gQ)
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+16)))
	gS = gR | 2048
	*(*uint16)(unsafe.Add(a, uint32(bq)+16)) = uint16(gS)
	goto f
aX:
	m.G0 = e + 128
	goto aY
}
func Fn2827(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ce, cf, cg, ch, ci, u, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, d, aD, bg, bh, L, bi, v, q, t, r, ct, cu, cv, cw, cx int32
	var cy, cz, e, cA, cB, X, aE, bj, F, Y, s, cC, cD, Z, cE, cF int32
	var aa, cG, bk, cH, cI, aF, cJ, cK, bl, cL, cM, bm, bn, bo, bp, aG int32
	var cN, cO, ab, cP, bq, cQ, br, N, cR, bs, G, ac, cS, cT, ad, cU int32
	var cV, ae, cW, cX, cY, aH, cZ, c0, bt, c1, c2, bu, bv, bw, bx, aI int32
	var c3, c4, af, c5, c6, by, ag, c7, bz, ah, ai, c8, c9, da, z, db int32
	var dc, dd, aj, ak, de, bA, df, dg, al, dh, di, am, dj, dk, an, dl int32
	var dm, dn, aJ, do, dp, dq, dr, ds, bB, bC, bD, aK, dt, du, ao, dv int32
	var dw, O, bE, ap, dx, P, dy, dz, c, aq, dA, dB, dC, aL, dD, ar int32
	var dE, bF, aM, as, H, bG, Q, aN, dF, R, dG, dH, dI, w, dJ, at int32
	var dK, au, dL, bH, bI, bJ, bK, av, aO, dM, dN, aP, aQ, f, dO, bL int32
	var bM, bN, dP, aw, aR, dQ, dR, dS, S, T, dT, aS, dU, aT, dV, aU int32
	var dW, dX, dY, dZ, d0, bO, d1, d2, p, ax, d3, d4, d5, d6, d7, d8 int32
	var d9, bP, ea, eb, ay, bQ, ec, ed, bR, az, ee, bS, ef, aV, aW, aX int32
	var eg, bT, eh, ei, bU, ej, ek, el, em, en, eo, ep, eq, bV, er, es int32
	var et, aY, eu, bW, aZ, ev, bX, a0, a1, ew, aA, ex, U, a2, D, I int32
	var ey, a3, bY, ez, bZ, V, b0, b1, b2, a4, eA, b3, b4, eB, b5, W int32
	var eC, eD, eE, eF, a5, b6, b7, b8, a6, a7, a8, eG, eH, eI, b9, E int32
	var A, B, C, eJ, eK, eL, aB, eM, ca, cb, a9, ba, J, bb, bc, bd int32
	var eN, eO, eP, K, eQ, eR, eS, eT, eU, cc, aC, eV, g, h, i, j int32
	var k, l, n, o, eW, eX, eY, eZ, e0, e1, x, e2, e3, e4 int32
	var e5, e6, cd, e7, be int64
	var bf float64
	_, _, _, _, _, _, _ = cK, cL, c0, c1, dp, dr, eF
	y = 0
	ce = m.G1
	if ce == 2 {
		goto k
	}
	d = l0
	aD = l1
	bg = y
	bh = y
	L = y
	bi = y
	v = y
	q = y
	t = y
	r = y
l:
	ct = m.G1
	if ct == 2 {
		goto m
	}
	e = y
n:
	cA = m.G1
	if cA == 0 {
		goto o
	}
	F = bg
	Y = bh
	s = bi
p:
	cC = m.G1
	if cC == 0 {
		goto q
	}
	Z = Y
r:
	cE = m.G1
	if cE == 0 {
		goto s
	}
	aa = Z
t:
	cG = m.G1
	bk = 0
	if base.B2i32(cG == bk)|base.B2i32(e == bk) != 0 {
		goto u
	}
	aF = aa
v:
	cJ = m.G1
	if cJ == 0 {
		goto w
	}
	bn = aF
	bo = L
x:
	bp = bn
	aG = bo
y:
	cN = m.G1
	if cN == 0 {
		goto z
	}
	ab = bp
A:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	br = ab
	N = aG
D:
	cR = m.G1
	if cR == 0 {
		goto E
	}
	G = F
	ac = br
F:
	cS = m.G1
	if cS == 0 {
		goto G
	}
	ad = ac
H:
	cU = m.G1
	if cU == 0 {
		goto I
	}
	ae = ad
J:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
	aH = ae
L:
	cZ = m.G1
	if cZ == 0 {
		goto M
	}
	bv = aH
	bw = N
N:
	bx = bv
	aI = bw
O:
	c3 = m.G1
	if c3 == 0 {
		goto P
	}
	af = bx
Q:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
S:
	by = af
	ag = aI
T:
	c7 = m.G1
	if c7 == 0 {
		goto U
	}
	ah = G
	ai = by
V:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 4) != 0 {
		goto W
	}
	z = ai
X:
	db = m.G1
	if db == 0 {
		goto Y
	}
	aj = ah
	ak = ag
Z:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	al = aj
ab:
	dh = m.G1
	if dh == 0 {
		goto ac
	}
	am = ak
ad:
	dj = m.G1
	if dj == 0 {
		goto ae
	}
	an = am
af:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	aJ = t
ah:
	do = m.G1
	if do == 0 {
		goto ai
	}
	bC = an
aj:
	bD = bC
	aK = aJ
ak:
	dt = m.G1
	if dt == 0 {
		goto al
	}
	ao = bD
am:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 7) != 0 {
		goto an
	}
ao:
	O = al
	bE = ao
	ap = aK
ap:
	dx = m.G1
	if dx != 0 {
		goto aq
	}
	P = base.B2i32(O == 0)
ar:
	dy = m.G1
	if dy == 0 {
		goto as
	}
	c = bE
	aq = v
at:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 8) != 0 {
		goto au
	}
	aL = O
av:
	dD = m.G1
	if dD != 0 {
		goto aw
	}
	ar = base.B2i32(aL != 100)
ax:
	dE = m.G1
	if dE == 0 {
		goto ay
	}
	bF = aq
az:
	aM = ar
	as = P
	H = bF
	bG = q
	Q = ap
	aN = r
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = m.G1
	if dF != 0 {
		goto aB
	}
	R = 17930200
aC:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 9) != 0 {
		goto aD
	}
	w = aN
aE:
	dJ = m.G1
	if dJ != 0 {
		goto aF
	}
	at = base.B2i32(c == 0)
aG:
	dK = m.G1
	if dK == 0 {
		goto aH
	}
	av = at
	aO = as
aI:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 10) != 0 {
		goto aJ
	}
aK:
	aP = av
	aQ = aO
	f = R
e:
	dO = m.G1
	if dO == 0 {
		goto aL
	}
	aw = aP
	aR = aQ
aM:
	dQ = m.G1
	if dQ == 0 {
		goto aN
	}
	S = aw
	T = Q
aO:
	dT = m.G1
	if dT|T == 0 {
		goto aP
	}
	aT = aR
aQ:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(e == 11) != 0 {
		goto aR
	}
	bW = aT
aS:
	aZ = bW
aT:
	ev = m.G1
	if ev == 0 {
		goto aU
	}
aV:
	bX = S
	a0 = aZ
	a1 = T
aW:
	ew = m.G1
	if ew != 0 {
		goto aX
	}
	aA = base.B2i32(w == 0)
aY:
	ex = m.G1
	if ex == 0 {
		goto aZ
	}
	a6 = aA
	a7 = a0
	a8 = a1
a0:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 12) != 0 {
		goto a1
	}
	b9 = a6
a2:
	E = b9
	A = a7
	B = H
	C = a8
b:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 13) != 0 {
		goto a3
	}
	aB = E
a4:
	eM = m.G1
	if eM == 0 {
		goto a5
	}
	cb = aB
a6:
	a9 = cb
	ba = A
	J = B
	bb = f
	bc = C
	bd = w
a7:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 14) != 0 {
		goto a8
	}
	K = a9
a9:
	eQ = m.G1
	if eQ == 0 {
		goto ba
	}
bb:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 15) != 0 {
		goto bc
	}
bd:
	eT = m.G1
	if eT == 0 {
		goto be
	}
f:
	eU = m.G1
	if eU == 0 {
		goto bf
	}
	cc = K
bg:
	aC = cc
c:
	eV = m.G1
	if eV == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 40
	ci = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	ck = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(u)+20))
	co = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = cj
	aD = cs
	bg = ck
	bh = cl
	L = cm
	bi = cn
	v = co
	q = cp
	t = cq
	r = cr
	goto l
a:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = o
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = n
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 40
	m.StepsLeft = b
	return 0
m:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	e = cz
	goto n
o:
	cB = m.G0
	X = cB - 32
	m.G0 = X
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 17179873234
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 1048576
	*(*int64)(unsafe.Add(a, uint32(d)+132)) = 17179869200
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = aE
	bj = *(*int32)(unsafe.Add(a, uint32(d)+144))
	F = bj
	Y = base.B2i32(bj == aE)
	s = X
	goto p
q:
	if Y != 0 {
		br = Y
		N = L
		goto D
	}
	cD = *(*int32)(unsafe.Add(a, _consts[25]))
	Z = base.B2i32(cD == 0)
	goto r
s:
	if Z != 0 {
		bp = Z
		aG = L
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, _consts[26]))
	aa = cF
	goto t
u:
	m.StepsLeft = b - 1
	cH = m.T0[aa].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		g = F
		h = aa
		i = L
		j = v
		k = q
		l = t
		n = r
		o = 0
		goto a
	}
	aF = cH
	goto v
w:
	cK = 18699368
	bl = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = bl - aF
	cL = 18699404
	cM = *(*int32)(unsafe.Add(a, _consts[28]))
	bm = cM - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = bm
	bn = bm
	bo = bl
	goto x
z:
	cO = *(*int32)(unsafe.Add(a, _consts[29]))
	ab = cO
	goto A
B:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cQ = m.G1
	if cQ == bq {
		g = F
		h = ab
		i = aG
		j = v
		k = q
		l = t
		n = r
		o = bq
		goto a
	}
	goto C
E:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+148))
	G = bs
	ac = base.B2i32(bs == 0)
	goto F
G:
	if ac != 0 {
		by = ac
		ag = N
		goto T
	}
	cT = *(*int32)(unsafe.Add(a, _consts[25]))
	ad = base.B2i32(cT == 0)
	goto H
I:
	if ad != 0 {
		bx = ad
		aI = N
		goto O
	}
	cV = *(*int32)(unsafe.Add(a, _consts[26]))
	ae = cV
	goto J
K:
	m.StepsLeft = b - 1
	cX = m.T0[ae].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = G
		h = ae
		i = N
		j = v
		k = q
		l = t
		n = r
		o = 2
		goto a
	}
	aH = cX
	goto L
M:
	c0 = 18699368
	bt = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = bt - aH
	c1 = 18699404
	c2 = *(*int32)(unsafe.Add(a, _consts[28]))
	bu = c2 - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = bu
	bv = bu
	bw = bt
	goto N
P:
	c4 = *(*int32)(unsafe.Add(a, _consts[29]))
	af = c4
	goto Q
R:
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = G
		h = af
		i = aI
		j = v
		k = q
		l = t
		n = r
		o = 3
		goto a
	}
	goto S
U:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = bz
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = bz
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = 0
	e5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = e5
	ah = s + 24
	ai = s + 16
	goto V
W:
	m.StepsLeft = b - 1
	c9 = Fn2808(m, ah, 16978691, ai)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = ah
		h = ai
		i = ag
		j = v
		k = q
		l = t
		n = r
		o = 4
		goto a
	}
	z = c9
	goto X
Y:
	if z != 0 {
		dd = *(*int32)(unsafe.Add(a, uint32(d)))
		aj = dd
		ak = s + 28
		goto Z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(s)+24))
	O = dc
	bE = ag
	ap = t
	goto ap
aa:
	bA = 0
	m.StepsLeft = b - 1
	df = Fn1713(m, aj, z, -1, 160, bA, ak, bA)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		g = aj
		h = z
		i = ak
		j = v
		k = q
		l = t
		n = r
		o = 5
		goto a
	}
	al = df
	goto ab
ac:
	di = *(*int32)(unsafe.Add(a, _consts[25]))
	am = base.B2i32(di == 0)
	goto ad
ae:
	if am != 0 {
		bD = am
		aK = t
		goto ak
	}
	dk = *(*int32)(unsafe.Add(a, _consts[26]))
	an = dk
	goto af
ag:
	m.StepsLeft = b - 1
	dm = m.T0[an].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		g = al
		h = z
		i = an
		j = v
		k = q
		l = t
		n = r
		o = 6
		goto a
	}
	aJ = dm
	goto ah
ai:
	dp = 18699368
	dq = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = dq - aJ
	dr = 18699404
	ds = *(*int32)(unsafe.Add(a, _consts[28]))
	bB = ds - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = bB
	bC = bB
	goto aj
al:
	du = *(*int32)(unsafe.Add(a, _consts[29]))
	ao = du
	goto am
an:
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		g = al
		h = z
		i = ao
		j = v
		k = q
		l = aK
		n = r
		o = 7
		goto a
	}
	goto ao
aq:
	P = z
	goto ar
as:
	if P != 0 {
		dz = *(*int32)(unsafe.Add(a, uint32(s)+28))
		c = dz
		aq = 0
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 0
	aC = O
	goto c
au:
	m.StepsLeft = b - 1
	dB = Fn1714(m, c)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		g = O
		h = P
		i = c
		j = aq
		k = q
		l = ap
		n = r
		o = 8
		goto a
	}
	aL = dB
	goto av
aw:
	ar = aL
	goto ax
ay:
	if ar != 0 {
		a9 = ar
		ba = P
		J = aq
		bb = q
		bc = ap
		bd = r
		goto a7
	}
	bF = 0
	goto az
aB:
	R = bG
	goto aC
aD:
	m.StepsLeft = b - 1
	dH = Fn1734(m, c, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		g = aM
		h = as
		i = c
		j = H
		k = R
		l = Q
		n = aN
		o = 9
		goto a
	}
	w = dH
	goto aE
aF:
	at = aM
	goto aG
aH:
	if at != 0 {
		aP = at
		aQ = as
		f = R
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+120))
	dL = base.B2i32(au == 0)
	if au == 0 {
		bJ = dL
		goto g
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	bI = base.B2i32(uint32(bH) < 2)
	if uint32(bH) < 2 {
		bJ = bI
		goto g
	}
	aP = au
	aQ = bI
	f = au + 40
	goto e
g:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bK)+64)) = 25
	av = bK
	aO = bJ
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn1732(m, av, 25)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		g = av
		h = aO
		i = c
		j = H
		k = R
		l = Q
		n = w
		o = 10
		goto a
	}
	goto aK
aL:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	bM = 0
	bN = base.B2i32(bL&8192 == bM)
	if bN == bM {
		goto bi
	}
bj:
	aw = base.B2i32(c == 0)
	aR = bN
	goto aM
bi:
	dP = bL&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(dP)
	goto bj
aN:
	if aw != 0 {
		bX = aw
		a0 = aR
		a1 = Q
		goto aW
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	S = dS
	T = dR
	goto aO
aP:
	aS = 0
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+83)))
	if dU == aS {
		aZ = aS
		goto aT
	}
	aT = aS
	goto aQ
aR:
	aU = 0
	dW = m.G1
	if dW == 2 {
		goto bk
	}
	p = S
	ax = T
bl:
	d3 = m.G1
	if d3 == 2 {
		goto bm
	}
	bP = aU
bn:
	ea = m.G1
	if ea == 0 {
		goto bo
	}
	ay = aU
	bQ = aU
bp:
	ec = m.G1
	if ec == 0 {
		goto bq
	}
	aX = ax
br:
	eg = m.G1
	bT = 0
	if base.B2i32(eg == bT)|base.B2i32(bP == bT) != 0 {
		goto bs
	}
bt:
	ei = m.G1
	if ei == 0 {
		goto bu
	}
	bU = aX
bv:
	ej = m.G1
	if ej == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eu = m.G1
	if eu == 1 {
		g = S
		h = aT
		i = c
		j = H
		k = f
		l = T
		n = w
		o = 11
		goto a
	}
	bW = aY
	goto aS
bk:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 8
	d0 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bO)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	p = d1
	ax = d2
	goto bl
bx:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = p
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = aX
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 8
	aY = 0
	goto d
bm:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bP = d9
	goto bn
bo:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+83)))
	ay = eb
	bQ = base.B2i32(ax == 3082)
	goto bp
bq:
	if bQ|ay&255 == 0 {
		bU = ax
		goto bv
	}
	ed = base.B2i32(ay&255 == 0)
	if ay&255 == 0 {
		aW = ed
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(p)+220))
	if bR != 0 {
		aW = bR
		goto h
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(p)+320)) = az
	*(*uint8)(unsafe.Add(a, uint32(p)+83)) = uint8(az)
	ee = *(*int32)(unsafe.Add(a, uint32(p)+328))
	bS = ee - 1
	*(*int32)(unsafe.Add(a, uint32(p)+328)) = bS
	if bS == az {
		goto by
	}
	aV = az
bz:
	*(*uint16)(unsafe.Add(a, uint32(p)+332)) = uint16(aV)
	aW = aV
h:
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = 7
	aX = aW
	goto br
by:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(p)+334)))
	aV = ef
	goto bz
bs:
	m.StepsLeft = b - 1
	Fn1732(m, p, 7)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto bx
	}
	goto bt
bu:
	aY = 7
	goto d
bw:
	ek = *(*int32)(unsafe.Add(a, uint32(p)+72))
	aY = bU & ek
	goto d
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aZ
	goto aV
aX:
	aA = bX
	goto aY
aZ:
	if aA != 0 {
		b6 = aA
		b7 = a0
		b8 = a1
		goto i
	}
	U = 0
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(U+w))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[32]))))
	if a2 == D {
		goto bB
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[30]))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[30]))))
	ez = base.B2i32(a3 != bY)
	if a3 != bY {
		b6 = U
		b7 = ez
		b8 = a3
		goto i
	}
bC:
	U = U + 1
	goto bA
i:
	a6 = b6
	a7 = b7
	a8 = b8
	goto a0
bD:
	bZ = 0
	V = base.B2i32(I&8 == bZ)
	if V == bZ {
		goto bE
	}
	cd = 0
	eA = base.B2i32(I&18 == 0)
	if I&18 == 0 {
		a5 = eA
		be = cd
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b4 = base.B2i32(b3 == 0)
	if b3 == 0 {
		a5 = b4
		be = cd
		goto j
	}
	eB = m.G0
	b5 = 16
	W = eB - b5
	m.G0 = W
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	m.StepsLeft = b - 1
	eF = Fn1838(m, eC, W+8, eD, eE)
	a = m.M
	b = m.StepsLeft
	e7 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	m.G0 = W + b5
	a5 = b4
	be = e7
j:
	E = a5
	A = V
	B = base.I32_wrap_i64(be)
	C = D
	goto b
bB:
	if a2 != 0 {
		goto bC
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	ey = base.B2i32(I&36 == 0)
	if I&36 == 0 {
		goto bD
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(f)))
	E = I
	A = ey
	B = base.I32_wrap_i64(e6)
	C = D
	goto b
bE:
	bf = *(*float64)(unsafe.Add(a, uint32(f)))
	b0 = 0
	b1 = base.B2i32(base.F64_lt(bf, float64(-9.223372036854775e+18)) == b0)
	if b1 == b0 {
		goto bF
	}
	b2 = 0
	a4 = base.B2i32(base.F64_gt(bf, float64(9.223372036854775e+18)) == b2)
	if a4 == b2 {
		goto bG
	}
	E = a4
	A = V
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bf))
	C = D
	goto b
bF:
	E = b1
	A = V
	B = 0
	C = D
	goto b
bG:
	E = a4
	A = V
	B = -1
	C = D
	goto b
a1:
	m.StepsLeft = b - 1
	eH = Fn2849(m, d, w, f, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		g = a6
		h = a7
		i = c
		j = H
		k = f
		l = a8
		n = w
		o = 12
		goto a
	}
	b9 = eH
	goto a2
a3:
	m.StepsLeft = b - 1
	eK = Fn1714(m, c)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		g = E
		h = A
		i = c
		j = B
		k = f
		l = C
		n = w
		o = 13
		goto a
	}
	aB = eK
	goto a4
a5:
	ca = base.B2i32(aB == 100)
	if aB == 100 {
		aM = ca
		as = A
		H = B
		bG = f
		Q = C
		aN = w
		goto aA
	}
	cb = ca
	goto a6
a8:
	m.StepsLeft = b - 1
	eO = Fn1720(m, c)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		g = a9
		h = ba
		i = c
		j = J
		k = bb
		l = bc
		n = bd
		o = 14
		goto a
	}
	K = eO
	goto a9
ba:
	if K != 0 {
		goto f
	}
	if 4294967293 < uint32(J-6) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 21474836484
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn2848(m, d, 16978770, s)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		g = K
		h = ba
		i = c
		j = J
		k = bb
		l = bc
		n = bd
		o = 15
		goto a
	}
	goto bd
be:
	aC = 1
	goto c
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = J
	if K != 0 {
		aC = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = aD
	cc = 0
	goto bg
bh:
	m.G0 = s + 32
	m.StepsLeft = b
	return aC
}
func Fn2930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, dC, dD, dE, dF, dG, g, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, f, Z, aB, V, aC, bb, bc, aD int32
	var b6, aa, bd, ab, ac, b7, aE, ad, ae, dY, dZ, d0, d1, d2, d3, d4 int32
	var j, d5, b8, be, bf, O, d6, b9, d7, d8, d, d9, ca, af, ag, ea int32
	var cb, eb, ec, ed, c, h, ee, ef, eg, eh, aF, ei, e, cc, cd, bg int32
	var ah, G, H, D, I, ej, ce, ek, el, em, aG, P, en, eo, ep, cf int32
	var cg, an, eq, bh, bi, bj, ch, er, es, ci, bk, cj, aH, ck, cl, cm int32
	var aI, ao, aJ, et, eu, ev, bl, cn, co, bm, bn, bo, ap, bp, W, aq int32
	var ew, ex, cp, cq, ey, aK, Q, J, ai, ez, eA, eB, eC, bq, eD, eE int32
	var eF, eG, br, cr, eH, eI, aL, aM, eJ, bs, ar, aj, cs, ct, aN, cu int32
	var eK, bt, cv, as, cw, eL, eM, cx, cy, bu, cz, cA, aO, bv, bw, bx int32
	var by, bz, eN, cB, cC, bA, aP, aQ, eO, cD, at, cE, cF, aR, eP, cG int32
	var cH, cI, cJ, eQ, eR, au, aS, eS, cK, ak, eT, X, eU, bB, bC, bD int32
	var eV, eW, cL, cM, eX, eY, cN, bE, cO, cP, eZ, e0, e1, e2, e3, aT int32
	var aU, al, aV, e4, cQ, e5, aW, aX, e6, e7, e8, cR, cS, cT, cU, bF int32
	var av, e9, cV, cW, bG, bH, bI, bJ, fa, cX, fb, bK, fc, cY, cZ, c0 int32
	var c1, c2, bL, aY, R, S, T, U, K, fd, c3, fe, aw, c4, ff, c5 int32
	var c6, bM, bN, bO, bP, fg, fh, fi, bQ, fj, bR, c7, aZ, c8, a0, bS int32
	var fk, c9, da, E, L, F, N, y, z, A, B, fl, fm, fn, bT, fo int32
	var bU, db, dc, a1, bV, bW, fp, dd, de, df, ax, am, dg, ay, fq, dh int32
	var a2, Y, fr, fs, a3, ft, fu, a4, fv, fw, fx, bX, fy, fz, fA, fB int32
	var fC, di, dj, dk, bY, fD, fE, a5, fF, fG, fH, fI, dl, dm, az, fJ int32
	var dn, a6, do, dp, dq, dr, ds, bZ, a7, b0, b1, fK, fL, a8, fM, fN int32
	var a9, fO, fP, fQ, b2, fR, fS, fT, fU, fV, dt, du, dv, dw, fW, fX int32
	var b3, fY, fZ, f0, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, f1, f2, f3, f4, f5, f6, i, f7, f8, f9 int32
	var dx, dy, b4, ba, aA, dz, b5, dA, dB, ga int64
	_, _, _, _ = fz, fB, fS, fU
	C = 0
	dC = m.G1
	if dC == 2 {
		goto l
	}
	f = l0
	Z = l1
	aB = l2
	V = l3
	aC = l4
	bb = l5
	bc = l6
	aD = C
	b6 = C
	aa = C
	bd = C
	ab = C
	ac = C
	b7 = C
	aE = C
	ad = C
	ae = C
m:
	dY = m.G1
	if dY == 2 {
		goto n
	}
	j = C
o:
	d5 = m.G1
	if d5 == 0 {
		goto p
	}
	bf = b6
	O = b7
q:
	d6 = m.G1
	b9 = 0
	if base.B2i32(d6 == b9)|base.B2i32(j == b9) != 0 {
		goto r
	}
	d = bd
s:
	d9 = m.G1
	if d9 == 0 {
		goto t
	}
	af = aC
	ag = bf
u:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	ec = m.G1
	if ec == 0 {
		goto x
	}
	c = aD
	h = aE
y:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
A:
	eg = m.G1
	if eg == 0 {
		goto B
	}
	aF = Z
C:
	ei = m.G1
	if ei == 0 {
		goto D
	}
	e = ab
	cc = ad
E:
	cd = aF
	bg = af
	ah = ag
	G = aa
	H = ac
	D = cc
	I = ae
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = m.G1
	if ej == 0 {
		goto G
	}
	aG = cd
	P = bg
H:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
J:
	ep = m.G1
	if ep == 0 {
		goto K
	}
	aI = aG
	ao = P
	aJ = ah
L:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
N:
	ev = m.G1
	if ev == 0 {
		goto O
	}
	cn = aI
	co = D
P:
	bm = cn
	bn = ao
	bo = aJ
	ap = G
	bp = H
	W = co
	aq = I
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = m.G1
	if ew == 0 {
		goto Q
	}
	aK = bm
	Q = bn
	J = bo
	ai = bp
R:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
T:
	eB = m.G1
	if eB == 0 {
		goto U
	}
	bq = aK
V:
	eD = m.G1
	if eD == 0 {
		goto W
	}
	aO = bq
	bv = Q
	bw = J
	bx = ap
	by = ai
	bz = aq
X:
	eN = m.G1
	if aO != 0 {
		goto Y
	}
	cB = 1
Z:
	if cB == 0 {
		bG = aO
		bH = bv
		bI = bw
		bJ = bx
		goto e
	}
	cC = aO
	bA = bv
	aP = bw
	aQ = bx
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = m.G1
	if eO == 0 {
		goto ab
	}
	aU = cC
	al = bA
	aV = aQ
ac:
	e4 = m.G1
	if e4 == 0 {
		goto ad
	}
	aW = aU
	aX = aP
ae:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(j == 6) != 0 {
		goto af
	}
ag:
	e8 = m.G1
	if e8 == 0 {
		goto ah
	}
	cS = aW
	cT = aV
ai:
	cU = cS
	bF = aX
	av = cT
aj:
	e9 = m.G1
	if e9 == 0 {
		goto ak
	}
	cW = cU
al:
	bG = cW
	bH = al
	bI = bF
	bJ = av
e:
	fa = m.G1
	if fa == 0 {
		goto am
	}
	cZ = bG
	c0 = bH
	c1 = W
	c2 = bz
an:
	bL = cZ
	aY = c0
	R = bI
	S = bJ
	T = by
	U = c1
	K = c2
f:
	fd = m.G1
	if fd == 0 {
		goto ao
	}
	bO = bL
	bP = aY
ap:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(j == 7) != 0 {
		goto aq
	}
	bQ = bP
ar:
	fj = m.G1
	if fj == 0 {
		goto as
	}
	a0 = bO
	bS = bQ
at:
	fk = m.G1
	if fk == 0 {
		goto au
	}
	da = a0
av:
	E = da
	L = bS
	F = R
	N = S
	y = e
	z = T
	A = U
	B = K
b:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(j == 8) != 0 {
		goto aw
	}
ax:
	fn = m.G1
	if fn != 0 {
		goto ay
	}
	bT = base.B2i32(d == 0)
az:
	fo = m.G1
	if fo == 0 {
		goto aA
	}
	a1 = bT
	bV = L
	bW = N
aB:
	fp = m.G1
	if fp == 0 {
		goto aC
	}
	dd = E
	de = bV
aD:
	df = a1
	ax = dd
	am = de
	dg = F
	ay = bW
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = m.G1
	if fq == 0 {
		goto aF
	}
	a2 = df
	Y = dg
aG:
	fr = m.G1
	if fr == 0 {
		goto aH
	}
	a3 = a2
aI:
	ft = m.G1
	if ft == 0 {
		goto aJ
	}
	a4 = a3
aK:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(j == 9) != 0 {
		goto aL
	}
	bX = ay
aM:
	fy = m.G1
	if fy == 0 {
		goto aN
	}
	dj = a4
aO:
	dk = dj
	bY = bX
aP:
	fD = m.G1
	if fD == 0 {
		goto aQ
	}
	a5 = dk
aR:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(j == 10) != 0 {
		goto aS
	}
aT:
	fH = m.G1
	if fH == 0 {
		goto aU
	}
	dl = bY
aV:
	dm = a5
	az = dl
aW:
	fJ = m.G1
	if fJ == 0 {
		goto aX
	}
	dp = dm
	dq = ax
	dr = am
aY:
	ds = dp
	bZ = dq
	a7 = dr
	b0 = Y
	b1 = az
aZ:
	fK = m.G1
	if fK == 0 {
		goto a0
	}
	a8 = ds
a1:
	fM = m.G1
	if fM == 0 {
		goto a2
	}
	a9 = a8
a3:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(j == 11) != 0 {
		goto a4
	}
	b2 = a7
a5:
	fR = m.G1
	if fR == 0 {
		goto a6
	}
	du = a9
a7:
	dv = du
	dw = b2
a8:
	fW = m.G1
	if fW == 0 {
		goto a9
	}
	b3 = dv
ba:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(j == 12) != 0 {
		goto bb
	}
c:
	f0 = m.G1
	if f0 == 0 {
		goto bc
	}
bd:
	m.StepsLeft = b
	return
l:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 68
	dG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	dI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dN = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dO = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dP = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(g)+44))
	dS = *(*int32)(unsafe.Add(a, uint32(g)+48))
	dT = *(*int32)(unsafe.Add(a, uint32(g)+52))
	dU = *(*int32)(unsafe.Add(a, uint32(g)+56))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+60))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+64))
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = dH
	Z = dX
	aB = dI
	V = dJ
	aC = dK
	bb = dL
	bc = dM
	aD = dN
	b6 = dO
	aa = dP
	bd = dQ
	ab = dR
	ac = dS
	b7 = dT
	aE = dU
	ad = dV
	ae = dW
	goto m
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = x
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bc
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = w
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 68
	m.StepsLeft = b
	return
n:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	j = d4
	goto o
p:
	b8 = m.G0
	be = b8 - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = 0
	bf = b8
	O = be
	goto q
r:
	m.StepsLeft = b - 1
	d7 = Fn2831(m, f)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		k = f
		l = Z
		n = aC
		o = aD
		p = bf
		q = aa
		r = bd
		s = ab
		t = ac
		u = aE
		v = ad
		w = ae
		x = 0
		goto a
	}
	d = d7
	goto s
t:
	if aC != 0 {
		goto be
	}
	ca = 48
bf:
	af = ca
	ag = O + 8
	goto u
be:
	ca = 56
	goto bf
v:
	m.StepsLeft = b - 1
	Fn2924(m, f, d, af, Z, aB, V, -1, 0, ag)
	a = m.M
	b = m.StepsLeft
	cb = 1
	eb = m.G1
	if eb == cb {
		k = f
		l = Z
		n = af
		o = aD
		p = ag
		q = aa
		r = d
		s = ab
		t = ac
		u = aE
		v = ad
		w = ae
		x = cb
		goto a
	}
	goto w
x:
	ed = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c = ed
	h = f + 44
	goto y
z:
	m.StepsLeft = b - 1
	Fn2923(m, h, c)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		k = f
		l = Z
		n = af
		o = c
		p = ag
		q = aa
		r = d
		s = ab
		t = ac
		u = h
		v = ad
		w = ae
		x = 2
		goto a
	}
	goto A
B:
	eh = *(*int32)(unsafe.Add(a, uint32(f)+44))
	aF = eh
	goto C
D:
	if aF != 0 {
		E = aF
		L = af
		F = ag
		N = aa
		y = ab
		z = ac
		A = ad
		B = ae
		goto b
	}
	e = c + 80
	cc = 1
	goto E
G:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ce != 0 {
		E = ce
		L = bg
		F = ah
		N = G
		y = e
		z = H
		A = D
		B = I
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+72))
	el = int32(*(*uint16)(unsafe.Add(a, uint32(ek)+4)))
	em = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aG = em
	P = e + el*104
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32, int32))(m, c, P)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		k = f
		l = aG
		n = P
		o = c
		p = ah
		q = G
		r = d
		s = e
		t = H
		u = h
		v = D
		w = I
		x = 3
		goto a
	}
	goto J
K:
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if cf != 0 {
		E = cf
		L = P
		F = ah
		N = G
		y = e
		z = H
		A = D
		B = I
		goto b
	}
	if D == 0 {
		goto bg
	}
	an = *(*int32)(unsafe.Add(a, uint32(P)+76))
	eq = base.B2i32(an < V)
	if an < V {
		E = an
		L = P
		F = eq
		N = G
		y = e
		z = H
		A = D
		B = I
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if V != 0 {
		goto bh
	}
bi:
	aH = 0
bj:
	if aH != 0 {
		E = an
		L = bh
		F = aH
		N = G
		y = e
		z = H
		A = D
		B = I
		goto b
	}
	ck = an
	cl = bh
	cm = aH
bk:
	aI = ck
	ao = cl
	aJ = cm
	goto L
bg:
	cg = 0
	ck = cg
	cl = cg
	cm = ah
	goto bk
bh:
	bi = aB
	bj = bh
	ch = V
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	ci = er - es
	if ci != 0 {
		aH = ci
		goto bj
	}
	bk = 1
	cj = ch - bk
	if cj != 0 {
		bi = bi + bk
		bj = bj + bk
		ch = cj
		goto bl
	}
	goto bi
M:
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32, int32, int32, int32, int32))(m, f, bc, c, ao, aI)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		k = f
		l = aI
		n = ao
		o = c
		p = aJ
		q = G
		r = d
		s = e
		t = H
		u = h
		v = D
		w = I
		x = 4
		goto a
	}
	goto N
O:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if bl != 0 {
		E = bl
		L = ao
		F = aJ
		N = G
		y = e
		z = H
		A = D
		B = I
		goto b
	}
	cn = bl
	co = 0
	goto P
Q:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(ex)+4)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 0
	cq = e + cp*104
	ey = *(*int32)(unsafe.Add(a, uint32(cq)+36))
	aK = O + 12
	Q = cp
	J = cq
	ai = ey
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32, int32, int32))(m, f, J, aK)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		k = f
		l = aK
		n = Q
		o = c
		p = J
		q = ap
		r = d
		s = e
		t = ai
		u = h
		v = W
		w = aq
		x = 5
		goto a
	}
	goto T
U:
	eC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bq = base.B2i32(eC == 0)
	goto V
W:
	if bq == 0 {
		goto bm
	}
bn:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cx = Q
	cy = J
	bu = Q + eF
	cz = ai
	cA = aq
bo:
	aO = base.B2i32(bu < 2)
	bv = cx
	bw = cy
	bx = bu
	by = cz
	bz = cA
	goto X
bp:
	dx = *(*int64)(unsafe.Add(a, uint32(J)+88))
	dy = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if dx == dy {
		goto bq
	}
	br = base.B2i32(dx < dy)
	cr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eH = base.B2i32(br == cr)
	if br == cr {
		aL = br
		goto g
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bL = eH
	aY = Q
	R = J
	S = ap
	T = ai
	U = W
	K = eI
	goto f
bm:
	eE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if eE == 0 {
		goto bp
	}
	goto bn
g:
	if aL != 0 {
		goto br
	}
	b4 = 9223372036854775807
bs:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = b4
	aM = *(*int32)(unsafe.Add(a, uint32(c)+72))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bs = Q + eJ
	ar = bs
	aj = J
	cs = Q ^ 1
	ba = b4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 2
	aN = base.I32_div_s(ar, ct)
	cu = aN<<(uint(ct)%32) + aM
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+2)))
	if eK == 0 {
		as = aj
		b5 = ba
		goto h
	}
	bt = e + cs*104
	aA = *(*int64)(unsafe.Add(a, uint32(bt)+88))
	dz = *(*int64)(unsafe.Add(a, uint32(aj)+88))
	if aA == dz {
		cx = ar
		cy = aj
		bu = bs
		cz = bt
		cA = aM
		goto bo
	}
	if base.B2i32(dz < aA) != aL {
		goto bu
	}
	cv = bt
bv:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aA
	as = cv
	b5 = aA
h:
	cw = base.I32_div_s(as-e, int32(104))
	*(*uint16)(unsafe.Add(a, uint32(cu))) = uint16(cw)
	eL = base.B2i32(ar&-2 == 2)
	if ar&-2 == 2 {
		bL = aN
		aY = eL
		R = as
		S = bs
		T = cw
		U = W
		K = aM
		goto f
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(aM+(aN^1)<<2))))
	ar = aN
	aj = as
	cs = eM
	ba = b5
	goto bt
bq:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aL = eG
	goto g
br:
	b4 = int64(-9223372036854775807 - 1)
	goto bs
bu:
	if aL != base.B2i32(ba < aA) {
		as = aj
		b5 = ba
		goto h
	}
	cv = aj
	goto bv
Y:
	cB = eN
	goto Z
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if cD != 0 {
		bG = cD
		bH = bA
		bI = aP
		bJ = aQ
		goto e
	}
	at = int32(uint32(aQ) >> 1)
	cE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cF = 2
	aR = cE + at<<(uint(cF)%32)
	eP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cG = base.I32_div_s(eP, cF)
	if cG <= at {
		goto bw
	}
	cJ = cE + at<<3
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(cJ)+4)))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(cJ))))
	au = eQ
	aS = eR
bx:
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(aR)+2)) = uint8(eS)
	cK = c + 80
	ak = cK + aS*104
	eT = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if eT != 0 {
		goto by
	}
	cP = au
bz:
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(cP)
	aT = 0
i:
	aU = base.B2i32(aT == 0)
	al = aT
	aV = at
	goto ac
bw:
	cH = 1
	cI = (at - cG) << (uint(cH) % 32)
	au = cI | cH
	aS = cI
	goto bx
bA:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+101)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+101)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+100)))
	e2 = eZ | (e0 | e1)
	*(*uint8)(unsafe.Add(a, uint32(ak)+101)) = uint8(e2)
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+101)) = uint8(e3)
	aT = au
	goto i
by:
	X = cK + au*104
	eU = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if eU == 0 {
		goto bB
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ak)+76))
	bC = *(*int32)(unsafe.Add(a, uint32(X)+76))
	if bB < bC {
		goto bC
	}
	bD = bC
bD:
	if 0 < bD {
		goto bE
	}
bF:
	cM = bB - bC
	if cM != 0 {
		bE = cM
		goto j
	}
	eX = 1
	*(*uint8)(unsafe.Add(a, uint32(aR)+2)) = uint8(eX)
	dA = *(*int64)(unsafe.Add(a, uint32(ak)+88))
	dB = *(*int64)(unsafe.Add(a, uint32(X)+88))
	if dA == dB {
		goto bA
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if eY == base.B2i32(dB < dA) {
		goto bG
	}
	cN = 1
bH:
	bE = cN
j:
	if bE < 0 {
		goto bI
	}
	cO = au
bJ:
	cP = cO
	goto bz
bB:
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(aS)
	aT = 0
	goto i
bC:
	bD = bB
	goto bD
bE:
	eV = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	eW = *(*int32)(unsafe.Add(a, uint32(X)+72))
	m.StepsLeft = b - 1
	cL = Fn9657(m, eV, eW, bD)
	a = m.M
	b = m.StepsLeft
	if cL != 0 {
		bE = cL
		goto j
	}
	goto bF
bG:
	cN = -1
	goto bH
bI:
	cO = aS
	goto bJ
ad:
	if aU != 0 {
		cU = aU
		bF = aP
		av = aV
		goto aj
	}
	cQ = e + al*104
	e5 = *(*int32)(unsafe.Add(a, uint32(cQ)+36))
	aW = cQ
	aX = e5
	goto ae
af:
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32, int32, int32))(m, f, aW, 0)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		k = f
		l = aW
		n = al
		o = c
		p = aX
		q = aV
		r = d
		s = e
		t = by
		u = h
		v = W
		w = bz
		x = 6
		goto a
	}
	goto ag
ah:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cS = cR
	cT = al + cR
	goto ai
ak:
	cV = base.B2i32(1 < av)
	if 1 < av {
		cC = cV
		bA = al
		aP = bF
		aQ = av
		goto aa
	}
	cW = cV
	goto al
am:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(cX)+4)))
	bK = e + fb*104
	ga = *(*int64)(unsafe.Add(a, uint32(bK)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ga
	fc = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	cY = base.B2i32(fc == 0)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(cY)
	cZ = cY
	c0 = bK
	c1 = 1
	c2 = cX
	goto an
ao:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c3 != 0 {
		bM = c3
		bN = aY
		goto k
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	aw = e + fe*104
	c4 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ff = base.B2i32(c4 == 0)
	if c4 == 0 {
		bM = ff
		bN = aw
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aw)+96))
	c6 = base.B2i32(c5 == 0)
	if c5 == 0 {
		bm = c6
		bn = aw
		bo = R
		ap = S
		bp = T
		W = U
		aq = K
		goto d
	}
	bM = c6
	bN = aw
k:
	bO = bM
	bP = bN
	goto ap
aq:
	m.StepsLeft = b - 1
	fh = Fn2907(m, c)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		k = f
		l = bO
		n = bP
		o = c
		p = R
		q = S
		r = d
		s = e
		t = T
		u = h
		v = U
		w = K
		x = 7
		goto a
	}
	bQ = fh
	goto ar
as:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	c7 = 0
	aZ = base.B2i32(bQ == c7)
	if aZ != c7 {
		a0 = bR
		bS = aZ
		goto at
	}
	c8 = base.B2i32(bR == 0)
	if bR == 0 {
		bm = c8
		bn = aZ
		bo = R
		ap = S
		bp = T
		W = U
		aq = K
		goto d
	}
	E = c8
	L = aZ
	F = R
	N = S
	y = e
	z = T
	A = U
	B = K
	goto b
au:
	c9 = base.B2i32(a0 == 0)
	if a0 == 0 {
		cd = c9
		bg = bS
		ah = R
		G = S
		H = T
		D = U
		I = K
		goto F
	}
	da = c9
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2877(m, c)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		k = f
		l = E
		n = L
		o = c
		p = F
		q = N
		r = d
		s = y
		t = z
		u = h
		v = A
		w = B
		x = 8
		goto a
	}
	goto ax
ay:
	bT = f
	goto az
aA:
	if bT != 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	db = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU - db
	if db < bU {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a1 = base.B2i32(dc <= 0)
	bV = bU
	bW = dc
	goto aB
aC:
	if a1 != 0 {
		ds = a1
		bZ = E
		a7 = bV
		b0 = F
		b1 = bW
		goto aZ
	}
	dd = 0
	de = d + 40
	goto aD
aF:
	dh = *(*int32)(unsafe.Add(a, uint32(am)))
	a2 = base.B2i32(dh == 0)
	Y = dh
	goto aG
aH:
	if a2 != 0 {
		dm = a2
		az = ay
		goto aW
	}
	fs = *(*int32)(unsafe.Add(a, _consts[25]))
	a3 = base.B2i32(fs == 0)
	goto aI
aJ:
	if a3 != 0 {
		dk = a3
		bY = ay
		goto aP
	}
	fu = *(*int32)(unsafe.Add(a, _consts[26]))
	a4 = fu
	goto aK
aL:
	m.StepsLeft = b - 1
	fw = m.T0[a4].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		k = a4
		l = ax
		n = am
		o = c
		p = Y
		q = ay
		r = d
		s = y
		t = z
		u = h
		v = A
		w = B
		x = 9
		goto a
	}
	bX = fw
	goto aM
aN:
	fz = 18699368
	fA = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = fA - bX
	fB = 18699404
	fC = *(*int32)(unsafe.Add(a, _consts[28]))
	di = fC - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = di
	dj = di
	goto aO
aQ:
	fE = *(*int32)(unsafe.Add(a, _consts[29]))
	a5 = fE
	goto aR
aS:
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		k = a5
		l = ax
		n = am
		o = c
		p = Y
		q = bY
		r = d
		s = y
		t = z
		u = h
		v = A
		w = B
		x = 10
		goto a
	}
	goto aT
aU:
	fI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dl = fI
	goto aV
aX:
	dn = am + 12
	a6 = ax + 1
	do = base.B2i32(a6 < az)
	if a6 < az {
		df = do
		ax = a6
		am = dn
		dg = Y
		ay = az
		goto aE
	}
	dp = do
	dq = a6
	dr = dn
	goto aY
a0:
	fL = *(*int32)(unsafe.Add(a, _consts[25]))
	a8 = base.B2i32(fL == 0)
	goto a1
a2:
	if a8 != 0 {
		dv = a8
		dw = a7
		goto a8
	}
	fN = *(*int32)(unsafe.Add(a, _consts[26]))
	a9 = fN
	goto a3
a4:
	m.StepsLeft = b - 1
	fP = m.T0[a9].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		k = a9
		l = bZ
		n = a7
		o = c
		p = b0
		q = b1
		r = d
		s = y
		t = z
		u = h
		v = A
		w = B
		x = 11
		goto a
	}
	b2 = fP
	goto a5
a6:
	fS = 18699368
	fT = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = fT - b2
	fU = 18699404
	fV = *(*int32)(unsafe.Add(a, _consts[28]))
	dt = fV - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = dt
	du = dt
	goto a7
a9:
	fX = *(*int32)(unsafe.Add(a, _consts[29]))
	b3 = fX
	goto ba
bb:
	m.StepsLeft = b - 1
	m.T0[b3].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		k = b3
		l = bZ
		n = dw
		o = c
		p = b0
		q = b1
		r = d
		s = y
		t = z
		u = h
		v = A
		w = B
		x = 12
		goto a
	}
	goto c
bc:
	m.G0 = O + 16
	goto bd
}
func Fn2981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, dG, dH, dI, dJ, dK, i, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, c, k, f, g, cq, cr, cs, ct, cu, cv, a2 int32
	var ap, a3, Z, dZ, d0, d1, d2, d3, d4, d5, P, d6, d7, cw, aq, bK int32
	var h, d8, bL, cx, d9, ea, cy, eb, bM, s, ar, n, l, ec, ed, bN int32
	var bO, cz, cA, ee, ef, as, eg, cB, eh, cC, ei, ej, a4, ek, el, bP int32
	var em, cD, bQ, en, eo, cE, ep, N, eq, er, cF, cG, cH, bR, cI, cJ int32
	var es, bS, bT, cK, cL, a5, cM, et, bU, eu, cN, cO, bV, cP, bW, cQ int32
	var cR, bX, cS, cT, cU, cV, cW, bY, bZ, at, au, av, ev, ew, ex, aw int32
	var ey, cX, a6, ax, ez, t, Q, R, S, cY, b0, cZ, c0, d, e, q int32
	var T, aa, ay, az, eA, c1, eB, eC, b1, U, a7, eD, c2, eE, a8, aA int32
	var aB, eF, eG, eH, a9, eI, b2, c3, b3, ba, c4, c5, c6, aC, eJ, eK int32
	var eL, b4, c7, b5, c8, c9, eM, da, db, b6, b7, b8, b9, eN, aD, bb int32
	var aE, ab, ac, u, v, eO, dc, eP, eQ, eR, bc, eS, dd, de, eT, df int32
	var bd, be, eU, eV, eW, bf, aF, aG, eX, eY, eZ, ca, e0, dg, dh, di int32
	var e1, e2, e3, e4, e5, e6, bg, bh, bi, bj, bk, e7, e8, e9, dj, aH int32
	var aI, aJ, aK, aL, aM, aN, fa, fb, dk, bl, bm, bn, bo, ad, aO, cb int32
	var bp, bq, br, bs, bt, bu, bv, bw, fc, dl, dm, ae, af, ag, ah, ai int32
	var bx, aP, aj, ak, al, V, aQ, aR, aS, aT, fd, fe, by, ff, fg, bz int32
	var fh, fi, fj, cc, fk, fl, fm, fn, fo, dn, do, dp, fp, fq, cd, fr int32
	var fs, O, ce, bA, bB, aU, cf, cg, bC, ft, dq, fu, o, ch, fv, fw int32
	var ci, dr, fx, fy, ds, fz, fA, cj, dt, fB, fC, du, fD, fE, fF, fG int32
	var fH, fI, fJ, dv, bD, W, X, am, bE, Y, bF, an, fK, fL, dw, fM int32
	var ck, fN, fO, dx, fP, cl, dy, fQ, fR, fS, fT, dz, dA, aV, aW, aX int32
	var aY, fU, dB, bG, bH, fV, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, K, fW, fX, fY, fZ, f0, f1, j, f2, f3, f4 int32
	var f5, cm, ao, cn, bI, f6, co, dC, cp, dD, aZ, dE, r, f7, bJ, dF int64
	var a0, a1, f8, f9, L int64
	_, _, _ = fl, fn, fy
	p = 0
	dG = m.G1
	if dG == 2 {
		goto q
	}
	c = l0
	k = l1
	f = l2
	g = l3
	cq = p
	cr = p
	cs = p
	ct = p
	cu = p
	cv = p
	a2 = p
	ap = p
	a3 = p
	Z = p
	cm = 0
r:
	dZ = m.G1
	if dZ == 2 {
		goto s
	}
	P = p
t:
	d6 = m.G1
	if d6 == 0 {
		goto u
	}
	aq = cq
	bK = cr
	h = cv
v:
	d8 = m.G1
	if d8 == 0 {
		goto w
	}
	bM = aq
	s = bK
	ar = cs
	n = ct
	l = cu
x:
	ec = m.G1
	if ec == 0 {
		goto y
	}
	as = bM
z:
	eg = m.G1
	if as != 0 {
		goto A
	}
	cB = 1
B:
	if cB == 0 {
		bP = as
		goto i
	}
	eh = m.G1
	cC = 0
	if base.B2i32(eh == cC)|base.B2i32(P == cC) != 0 {
		goto C
	}
	a4 = as
D:
	ek = m.G1
	if ek == 0 {
		goto E
	}
	bP = a4
i:
	em = m.G1
	if em == 0 {
		goto F
	}
	bQ = bP
	ao = cm
G:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(P == 1) != 0 {
		goto H
	}
	N = a2
I:
	eq = m.G1
	if eq == 0 {
		goto J
	}
	bY = bQ
	bZ = ar
	at = ap
	au = a3
	av = Z
	aZ = ao
K:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(P == 2) != 0 {
		goto L
	}
	aw = bY
M:
	ey = m.G1
	if ey == 0 {
		goto N
	}
	a6 = s
	ax = bZ
O:
	ez = m.G1
	if ez == 0 {
		goto P
	}
	dE = aZ
Q:
	t = c
	Q = k
	R = f
	S = g
	cY = aw
	b0 = a6
	cZ = ax
	c0 = n
	d = l
	e = h
	q = N
	T = P
	aa = at
	ay = au
	az = av
	r = dE
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = m.G1
	if eA == 0 {
		goto S
	}
	b1 = cY
	U = cZ
	a7 = c0
T:
	eD = m.G1
	if eD == 0 {
		goto U
	}
	a8 = b1
	aA = b0
	aB = a7
V:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(T == 3) != 0 {
		goto W
	}
	a9 = a8
X:
	eI = m.G1
	if eI == 0 {
		goto Y
	}
	aD = a9
	bb = aA
	aE = U
	ab = aB
	ac = aa
	u = ay
	v = az
Z:
	eO = m.G1
	if aD != 0 {
		goto aa
	}
	dc = 1
ab:
	if dc != 0 {
		goto ac
	}
	de = aD
ad:
	eT = m.G1
	if eT == 0 {
		goto ae
	}
	bd = de
	be = bb
af:
	eU = m.G1
	if eU == 0 {
		goto ag
	}
	bf = bd
	aF = be
	aG = aE
ah:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(T == 5) != 0 {
		goto ai
	}
	ca = bf
aj:
	e0 = m.G1
	if e0 == 0 {
		aH = ca
		aI = aF
		aJ = aG
		aK = ab
		aL = ac
		aM = u
		aN = v
		goto c
	}
	dg = ca
	dh = aF
	di = aG
ak:
	e1 = m.G1
	if e1 == 0 {
		goto al
	}
	bg = dg
	bh = dh
	bi = di
	bj = ab
	bk = ac
am:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(T == 6) != 0 {
		goto an
	}
	dj = bg
ao:
	aH = dj
	aI = bh
	aJ = bi
	aK = bj
	aL = bk
	aM = u
	aN = v
c:
	fa = m.G1
	if fa == 0 {
		goto ap
	}
	dk = aI
aq:
	bl = t
	bm = Q
	bn = R
	bo = S
	ad = aH
	aO = dk
	cb = aJ
	bp = aK
	bq = d
	br = e
	bs = q
	bt = T
	bu = aL
	bv = aM
	bw = aN
ar:
	fc = m.G1
	if fc == 0 {
		goto as
	}
	dm = cb
	dF = r
at:
	ae = bl
	af = bm
	ag = bn
	ah = bo
	ai = ad
	bx = aO
	aP = dm
	aj = bp
	ak = bq
	al = br
	V = bs
	aQ = bt
	aR = bu
	aS = bv
	aT = bw
	a0 = dF
e:
	fd = m.G1
	if fd == 0 {
		goto au
	}
	by = bx
av:
	ff = m.G1
	if ff == 0 {
		goto aw
	}
	bz = by
ax:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(aQ == 7) != 0 {
		goto ay
	}
	cc = bz
az:
	fk = m.G1
	if fk == 0 {
		goto aA
	}
	do = cc
aB:
	dp = do
aC:
	fp = m.G1
	if fp == 0 {
		goto aD
	}
	cd = dp
aE:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(aQ == 8) != 0 {
		goto aF
	}
aG:
	O = ae
	ce = af
	bA = ag
	bB = ah
	aU = ai
	cf = aj
	cg = ak
	bC = al
j:
	ft = m.G1
	if ft == 0 {
		goto aH
	}
	dv = cf
aI:
	bD = O
	W = ce
	X = bA
	am = bB
	bE = aU
	Y = dv
	bF = cg
	an = bC
f:
	fK = m.G1
	if fK == 0 {
		goto aJ
	}
	aV = X
	aW = am
	aX = bE
	aY = an
d:
	fU = m.G1
	if fU == 0 {
		goto aK
	}
aL:
	bG = aX
	bH = aY
g:
	fV = m.G1
	if fV == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + -64
	dK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	dM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dR = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dS = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dT = *(*int32)(unsafe.Add(a, uint32(i)+36))
	f5 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+48))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+52))
	dW = *(*int32)(unsafe.Add(a, uint32(i)+56))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+60))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = dL
	k = dY
	f = dM
	g = dN
	cq = dO
	cr = dP
	cs = dQ
	ct = dR
	cu = dS
	cv = dT
	a2 = dU
	ap = dV
	a3 = dW
	Z = dX
	cm = f5
	goto r
a:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = K
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = F
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = J
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - -64
	m.StepsLeft = b
	return 0
s:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	P = d5
	goto t
u:
	d7 = m.G0
	cw = d7 - 32
	m.G0 = cw
	aq = 25
	bK = base.B2i32(k < 0)
	h = cw
	goto v
w:
	if bK != 0 {
		aV = f
		aW = g
		aX = aq
		aY = h
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bL == 0 {
		aV = f
		aW = g
		aX = aq
		aY = h
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if cx <= k {
		aV = f
		aW = g
		aX = aq
		aY = h
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cy)+68))
	bM = base.B2i32(eb == 0)
	s = bL
	ar = cx
	n = d9
	l = cy
	goto x
y:
	if bM == 0 {
		goto aN
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bO&64 == 0 {
		bD = c
		W = k
		X = f
		am = g
		bE = bO
		Y = n
		bF = l
		an = h
		goto f
	}
	cz = bO & -65
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cz
	bD = c
	W = k
	X = f
	am = g
	bE = cz
	Y = n
	bF = l
	an = h
	goto f
aO:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	ee = base.B2i32(cA&64 == 0)
	if cA&64 == 0 {
		bD = c
		W = k
		X = f
		am = g
		bE = ee
		Y = n
		bF = l
		an = h
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, _consts[33]))
	as = ef
	goto z
aN:
	ed = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if ed&-3 != 1 {
		goto aO
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	bG = bN
	bH = h
	goto g
A:
	cB = eg
	goto B
C:
	m.StepsLeft = b - 1
	ei = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		w = c
		x = k
		y = f
		z = g
		A = as
		B = s
		C = ar
		D = n
		E = l
		F = h
		G = a2
		H = ap
		I = a3
		J = Z
		L = cm
		K = 0
		goto a
	}
	a4 = ei
	goto D
E:
	el = base.B2i32(a4 == 0)
	if a4 == 0 {
		bP = el
		goto i
	}
	O = c
	ce = k
	bA = f
	bB = g
	aU = 7
	cf = n
	cg = l
	bC = h
	goto j
F:
	cD = ar << 4
	bQ = cD
	ao = base.I64_extend_i32_u(cD)
	goto G
H:
	m.StepsLeft = b - 1
	eo = Fn1669(m, ao)
	a = m.M
	b = m.StepsLeft
	cE = 1
	ep = m.G1
	if ep == cE {
		w = c
		x = k
		y = f
		z = g
		A = bQ
		B = s
		C = ar
		D = n
		E = l
		F = h
		G = a2
		H = ap
		I = a3
		J = Z
		L = ao
		K = cE
		goto a
	}
	N = eo
	goto I
J:
	if N == 0 {
		goto aP
	}
	er = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cF = er << 4
	cG = 0
	cH = base.B2i32(cF == cG)
	if cH == cG {
		goto aQ
	}
aR:
	bR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cI = 0
	cJ = base.B2i32(bR <= cI)
	if cJ == cI {
		goto aS
	}
	cS = cJ
	cT = cH
	cU = ap
	cV = bR
	cW = Z
	dD = ao
aT:
	bY = cS
	bZ = cT
	at = cU
	au = cV
	av = cW
	aZ = dD
	goto K
aP:
	O = c
	ce = k
	bA = f
	bB = g
	aU = 7
	cf = n
	cg = l
	bC = h
	goto j
aQ:
	base.MemoryFill(m, N, int32(0), cF)
	goto aR
aS:
	es = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bS = es
	bT = N + 12
	cK = bR
	cL = Z
	cn = ao
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if n != 0 {
		cP = cL
		dC = cn
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	et = base.B2i32(cM == 0)
	if cM == 0 {
		bV = et
		co = cn
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(a5)))
	bI = *(*int64)(unsafe.Add(a, uint32(bU)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	f6 = *(*int64)(unsafe.Add(a, uint32(eu)+24))
	if bI != f6 {
		bV = bU
		co = bI
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	cO = base.B2i32(cN == 0)
	if cN == 0 {
		cP = cO
		dC = bI
		goto k
	}
	bV = cO
	co = bI
l:
	*(*int32)(unsafe.Add(a, uint32(bT))) = 1
	bW = bV
	cp = co
aV:
	cQ = bS + 4
	cR = bT + 16
	bX = cK - 1
	if bX != 0 {
		bS = cQ
		bT = cR
		cK = bX
		cL = bW
		cn = cp
		goto aU
	}
	cS = cQ
	cT = cR
	cU = a5
	cV = bX
	cW = bW
	dD = cp
	goto aT
k:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = 0
	bW = cP
	cp = dC
	goto aV
L:
	m.StepsLeft = b - 1
	ew = Fn2823(m, c, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		w = c
		x = k
		y = f
		z = g
		A = bY
		B = s
		C = bZ
		D = n
		E = l
		F = h
		G = N
		H = at
		I = au
		J = av
		L = aZ
		K = 2
		goto a
	}
	aw = ew
	goto M
N:
	cX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a6 = cX
	ax = base.B2i32(cX <= 0)
	goto O
P:
	if ax != 0 {
		ae = c
		af = k
		ag = f
		ah = g
		ai = aw
		bx = a6
		aP = ax
		aj = n
		ak = l
		al = h
		V = N
		aQ = P
		aR = at
		aS = au
		aT = av
		a0 = aZ
		goto e
	}
	if aw != 0 {
		ae = c
		af = k
		ag = f
		ah = g
		ai = aw
		bx = a6
		aP = ax
		aj = n
		ak = l
		al = h
		V = N
		aQ = P
		aR = at
		aS = au
		aT = av
		a0 = aZ
		goto e
	}
	dE = 0
	goto Q
S:
	c1 = base.I32_wrap_i64(r)
	eB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c1+eB))))
	b1 = 0
	U = c1
	a7 = eC
	goto T
U:
	if a7 != 0 {
		bl = t
		bm = Q
		bn = R
		bo = S
		ad = b1
		aO = b0
		cb = U
		bp = a7
		bq = d
		br = e
		bs = q
		bt = T
		bu = aa
		bv = ay
		bw = az
		goto ar
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c2
	eE = *(*int32)(unsafe.Add(a, uint32(t)+48))
	a8 = eE
	aA = e + 12
	aB = e + 8
	goto V
W:
	m.StepsLeft = b - 1
	eG = Fn2824(m, d, a8, U, aA, aB)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		w = t
		x = Q
		y = R
		z = S
		A = a8
		B = aA
		C = U
		D = aB
		E = d
		F = e
		G = q
		H = aa
		I = ay
		J = az
		L = r
		K = 3
		goto a
	}
	a9 = eG
	goto X
Y:
	if a9 != 0 {
		aH = a9
		aI = aA
		aJ = U
		aK = aB
		aL = aa
		aM = ay
		aN = az
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+52))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r<<32 - 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b2
	ba = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	c4 = 0
	c5 = base.B2i32(ba <= c4)
	if c5 == c4 {
		goto aW
	}
	b7 = c5
	b8 = U
	b9 = aa
aX:
	if b3 == 0 {
		goto aY
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)+76))
	aD = eN
	bb = b7
	aE = b8
	ab = ba
	ac = b9
	u = b3
	v = c3
	goto Z
aW:
	c6 = *(*int32)(unsafe.Add(a, uint32(b2)+20))
	aC = 0
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c6+aC<<2)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	if b4 == 0 {
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if c7 <= 0 {
		goto n
	}
	b5 = b4 + 4
	c8 = c7
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = int64(*(*uint32)(unsafe.Add(a, uint32(b5))))
	if f7 == r {
		goto m
	}
	c9 = c8 - 1
	if c9 != 0 {
		b5 = b5 + 4
		c8 = c9
		goto a0
	}
n:
	da = 0
a1:
	db = q + aC<<4
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = da
	b6 = aC + 1
	if ba != b6 {
		aC = b6
		goto aZ
	}
	b7 = db
	b8 = b6
	b9 = c6
	goto aX
m:
	eM = *(*int32)(unsafe.Add(a, uint32(q+aC<<4)+12))
	if eM != 0 {
		goto n
	}
	da = 1
	goto a1
aY:
	aH = 0
	aI = b7
	aJ = b8
	aK = ba
	aL = b9
	aM = b3
	aN = c3
	goto c
aa:
	dc = eO
	goto ab
ac:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(T == 4) != 0 {
		goto a2
	}
	bc = aD
a3:
	eS = m.G1
	if bc != 0 {
		goto a4
	}
	dd = 1
a5:
	if dd == 0 {
		aH = bc
		aI = bb
		aJ = aE
		aK = ab
		aL = ac
		aM = u
		aN = v
		goto c
	}
	de = bc
	goto ad
a2:
	m.StepsLeft = b - 1
	eQ = Fn2840(m, d)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		w = t
		x = Q
		y = R
		z = S
		A = aD
		B = bb
		C = aE
		D = ab
		E = d
		F = e
		G = q
		H = ac
		I = u
		J = v
		L = r
		K = 4
		goto a
	}
	bc = eQ
	goto a3
a4:
	dd = eS
	goto a5
ae:
	df = *(*int32)(unsafe.Add(a, uint32(d)+84))
	bd = df
	be = base.B2i32(df == 0)
	goto af
ag:
	if be != 0 {
		dg = bd
		dh = be
		di = aE
		goto ak
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+76))
	eW = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	bf = eW
	aF = eV
	aG = e + 16
	goto ah
ai:
	m.StepsLeft = b - 1
	eY = m.T0[bf].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, aF, aG, 4, u, v, 1308)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		w = t
		x = Q
		y = R
		z = S
		A = bf
		B = aF
		C = aG
		D = ab
		E = d
		F = e
		G = q
		H = ac
		I = u
		J = v
		L = r
		K = 5
		goto a
	}
	ca = eY
	goto aj
al:
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	bg = e6
	bh = e + 16
	bi = e2
	bj = e3
	bk = e5
	goto am
an:
	m.StepsLeft = b - 1
	e8 = m.T0[bk].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, bg, bh, 4, u, v, bi, bj, 1308)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		w = t
		x = Q
		y = R
		z = S
		A = bg
		B = bh
		C = bi
		D = bj
		E = d
		F = e
		G = q
		H = bk
		I = u
		J = v
		L = r
		K = 6
		goto a
	}
	dj = e8
	goto ao
ap:
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dk = fb
	goto aq
as:
	bJ = r + 1
	if base.I64_extend_i32_s(aO) <= bJ {
		ae = bl
		af = bm
		ag = bn
		ah = bo
		ai = ad
		bx = aO
		aP = cb
		aj = bp
		ak = bq
		al = br
		V = bs
		aQ = bt
		aR = bu
		aS = bv
		aT = bw
		a0 = bJ
		goto e
	}
	dl = base.B2i32(ad == 0)
	if ad == 0 {
		t = bl
		Q = bm
		R = bn
		S = bo
		cY = ad
		b0 = aO
		cZ = dl
		c0 = bp
		d = bq
		e = br
		q = bs
		T = bt
		aa = bu
		ay = bv
		az = bw
		r = bJ
		goto R
	}
	dm = dl
	dF = bJ
	goto at
au:
	fe = *(*int32)(unsafe.Add(a, _consts[25]))
	by = base.B2i32(fe == 0)
	goto av
aw:
	if by != 0 {
		dp = by
		goto aC
	}
	fg = *(*int32)(unsafe.Add(a, _consts[26]))
	bz = fg
	goto ax
ay:
	m.StepsLeft = b - 1
	fi = m.T0[bz].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		B = bz
		C = aP
		D = aj
		E = ak
		F = al
		G = V
		H = aR
		I = aS
		J = aT
		L = a0
		K = 7
		goto a
	}
	cc = fi
	goto az
aA:
	fl = 18699368
	fm = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = fm - cc
	fn = 18699404
	fo = *(*int32)(unsafe.Add(a, _consts[28]))
	dn = fo - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = dn
	do = dn
	goto aB
aD:
	fq = *(*int32)(unsafe.Add(a, _consts[29]))
	cd = fq
	goto aE
aF:
	m.StepsLeft = b - 1
	m.T0[cd].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		w = ae
		x = af
		y = ag
		z = ah
		A = ai
		B = cd
		C = aP
		D = aj
		E = ak
		F = al
		G = V
		H = aR
		I = aS
		J = aT
		L = a0
		K = 8
		goto a
	}
	goto aG
aH:
	dq = *(*int32)(unsafe.Add(a, uint32(O)+56))
	if dq != 0 {
		goto a6
	}
a7:
	fI = *(*int32)(unsafe.Add(a, uint32(O)+60))
	*(*int32)(unsafe.Add(a, uint32(O)+60)) = fI & -65
	if aU != 0 {
		aV = bA
		aW = bB
		aX = aU
		aY = bC
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(O)+56))
	dv = fJ
	goto aI
a6:
	fu = *(*int32)(unsafe.Add(a, uint32(O)+52))
	o = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(dq)+8))
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ch
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = a1
	fv = *(*int32)(unsafe.Add(a, uint32(o)))
	switch fv {
	case 0, 4, 9:
		goto b
	case 1:
		goto a8
	case 2:
		goto a9
	default:
	}
	fE = *(*int32)(unsafe.Add(a, uint32(o)+40))
	m.StepsLeft = b - 1
	fF = Fn2990(m, fE, a1)
	a = m.M
	b = m.StepsLeft
	if fF == 0 {
		goto h
	}
	fG = *(*int32)(unsafe.Add(a, uint32(o)+44))
	m.StepsLeft = b - 1
	fH = Fn2990(m, fG, a1)
	a = m.M
	b = m.StepsLeft
	if fH != 0 {
		goto h
	}
b:
	goto a7
h:
	m.StepsLeft = b - 1
	Fn2991(m, o)
	a = m.M
	b = m.StepsLeft
	goto b
ba:
	cj = o + 40
	dt = ch
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cj)))
	m.StepsLeft = b - 1
	fC = Fn2990(m, fB, a1)
	a = m.M
	b = m.StepsLeft
	if fC == 0 {
		goto h
	}
	du = dt + 1
	fD = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if du < fD {
		cj = cj + 4
		dt = du
		goto bb
	}
	goto b
a9:
	fA = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if fA <= 0 {
		goto b
	}
	goto ba
a8:
	fw = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if fw <= 0 {
		goto b
	}
	ci = o + 40
	dr = ch
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ci)))
	m.StepsLeft = b - 1
	fy = Fn2990(m, fx, a1)
	a = m.M
	b = m.StepsLeft
	ds = dr + 1
	fz = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if ds < fz {
		ci = ci + 4
		dr = ds
		goto bc
	}
	goto b
aJ:
	if Y == 0 {
		goto o
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bF)+68))
	if fL != 0 {
		goto o
	}
	dw = 0
	if W != 0 {
		goto bd
	}
	ck = dw
be:
	fN = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(X))) = ck + fN
	fO = *(*int32)(unsafe.Add(a, uint32(Y+W<<2)+24))
	*(*int32)(unsafe.Add(a, uint32(am))) = fO - ck
	bG = dw
	bH = an
	goto g
o:
	dx = *(*int32)(unsafe.Add(a, uint32(bD)+52))
	fP = *(*int32)(unsafe.Add(a, uint32(dx)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(fP+W<<2)))
	dy = *(*int32)(unsafe.Add(a, uint32(cl)))
	fQ = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if fQ != 0 {
		goto p
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(dy)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	f9 = *(*int64)(unsafe.Add(a, uint32(fR)+24))
	if f8 != f9 {
		goto p
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	*(*int32)(unsafe.Add(a, uint32(X))) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	dA = fT
bf:
	*(*int32)(unsafe.Add(a, uint32(am))) = dA
	bG = 0
	bH = an
	goto g
bd:
	fM = *(*int32)(unsafe.Add(a, uint32(Y+W<<2+20)))
	ck = fM
	goto be
p:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = dz
	dA = dz
	goto bf
aK:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(aW))) = dB
	*(*int32)(unsafe.Add(a, uint32(aV))) = dB
	goto aL
aM:
	m.G0 = bH + 32
	m.StepsLeft = b
	return bG
}
func Fn3144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ep, eq, er, es, et, z, eu, ev, ew, ex, ey, ez, eA, eB, eC int32
	var A, C, c, cK, aD, r, cL, e, f, eD, eE, eF, eG, eH, eI, eJ int32
	var g, eK, eL, cM, am, W, eM, bo, bp, D, E, eN, cN, bq, eO, cO int32
	var eP, eQ, cP, eR, eS, J, cQ, eT, eU, X, eV, cR, eW, cS, cT, eX int32
	var cU, eY, aE, aF, br, aG, aH, eZ, cV, bs, cW, e0, cX, cY, aI, aJ int32
	var aK, e1, an, e2, e3, e4, e5, e6, ao, e7, e8, e9, fa, fb, ap, Y int32
	var cZ, c0, bt, fc, fd, fe, ff, fg, fh, fi, aL, fj, fk, c1, fl, fm int32
	var bu, F, fn, aM, fo, c2, fp, fq, aN, fr, fs, aO, ft, fu, c3, fv int32
	var bv, fw, fx, fy, bw, bx, by, fz, c4, fA, fB, fC, bz, bA, bB, bC int32
	var bD, fD, fE, fF, fG, fH, fI, aq, fJ, fK, fL, fM, fN, t, ar, c5 int32
	var fO, aP, fP, bE, aQ, c6, c7, bF, bG, fQ, fR, fS, c8, s, fT, c9 int32
	var da, aR, aS, fU, db, dc, dd, bH, bI, bJ, bK, fV, bL, fW, fX, fY int32
	var fZ, f0, Z, f1, f2, f3, f4, f5, f6, aT, aU, bM, aV, bN, de, f7 int32
	var as, f8, f9, ga, gb, gc, gd, ge, bO, gf, df, bP, gg, gh, v, gi int32
	var gj, dg, at, gk, bQ, bR, dh, gl, bS, di, gm, dj, gn, gp, dk, dl int32
	var dm, dn, gq, gr, gs, gt, gu, gv, aa, gw, gx, gy, do, gz, dp, G int32
	var dq, gA, aW, dr, aX, aY, gB, gC, gD, bT, gE, bU, bV, ds, au, bW int32
	var gF, dt, du, dv, dw, bX, bY, bZ, aZ, dx, gG, a0, a1, a2, av, a3 int32
	var gH, gI, gJ, dy, w, aw, u, a4, d, gK, a5, ax, a6, gL, dz, gM int32
	var gN, gO, gP, gQ, b0, dA, dB, dC, b1, ab, gR, gS, gT, gU, dD, b2 int32
	var dE, gV, gW, ac, gX, a7, gY, dF, gZ, ay, g0, g1, g2, g3, g4, az int32
	var g5, g6, g7, g8, g9, aA, ad, dG, dH, b3, ha, hb, hc, hd, he, hf int32
	var hg, a8, hh, hi, dI, hj, hk, b4, H, hl, a9, hm, dJ, hn, ho, ba int32
	var hp, hq, bb, hr, hs, dK, ht, b5, hu, hv, hw, b6, b7, b8, hx, dL int32
	var hy, hz, hA, b9, ca, cb, cc, cd, hB, hC, hD, hE, hF, hG, aB, hH int32
	var hI, hJ, hK, hL, hM, dM, dN, dO, K, x, dP, L, N, dQ, hN, bc int32
	var ae, hO, dR, hP, ce, hQ, hR, hS, hT, hU, cf, hV, hW, hX, aC, dS int32
	var dT, hY, hZ, h0, h1, h2, h3, h4, dU, h5, dV, h6, bd, be, h7, dW int32
	var cg, h8, h9, O, ia, ch, dX, ib, dY, dZ, ic, id, ie, ig, ih, ii int32
	var ci, ij, ik, il, d0, im, d1, bf, in, io, ip, bg, iq, ir, is, d2 int32
	var d3, cj, d4, d5, bh, d6, ck, cl, cm, cn, co, it, d7, cp, q, cq int32
	var bi, bj, iu, iv, iw, cr, cs, ct, d8, d9, cu, ea, cv, cw, y, eb int32
	var ec, cx, cy, cz, bk, bl, bm, ix, cA, cB, iy, iz, cC, iA, ed, ee int32
	var ef, eg, P, Q, R, S, T, U, V, iB, af, ag, ah, ai, aj, ak int32
	var al, iC, iD, iE, eh, cD, cE, cF, cG, cH, cI, iF, iG, bn, iH, iI int32
	var iJ, ei, ej, ek, el, em, en, eo, iK, iL, cJ, iM, iN, iO, h, i int32
	var j, k, l, n, o, p, iP, iQ, iR, iS, iT, iU, B, iV, iW, iX int32
	_, _ = fA, hy
	I = 0
	ep = m.G1
	if ep == 2 {
		goto u
	}
	A = l0
	C = l1
	c = l2
	cK = I
	aD = I
	r = I
	cL = I
	e = I
	f = I
v:
	eD = m.G1
	if eD == 2 {
		goto w
	}
	g = I
x:
	eK = m.G1
	if eK == 0 {
		goto y
	}
	am = cK
	W = cL
z:
	eM = m.G1
	if eM == 0 {
		goto A
	}
	D = am
	E = aD
B:
	eN = m.G1
	if D != 0 {
		goto C
	}
	cN = 1
D:
	bq = 0
	eO = m.G1
	if base.B2i32(eO == bq)|base.B2i32(g == bq) != 0 {
		goto E
	}
	cO = bq
F:
	if cO != 0 {
		goto G
	}
H:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(g == 1) != 0 {
		goto I
	}
J:
	eS = m.G1
	if eS == 0 {
		goto K
	}
	aI = A
	aJ = C
	aK = D
L:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
N:
	fN = m.G1
	if fN == 0 {
		P = aI
		Q = aJ
		R = aK
		S = E
		T = r
		U = e
		V = f
		goto b
	}
	t = aI
	ar = aJ
	c5 = aK
O:
	fO = m.G1
	if fO != 0 {
		goto P
	}
	aP = base.B2i32(t < 0)
Q:
	fP = m.G1
	if fP == 0 {
		goto R
	}
	bF = aP
	bG = E
S:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
U:
	fS = m.G1
	if fS == 0 {
		goto V
	}
	c8 = bF
	s = bG
W:
	fT = m.G1
	if fT == 0 {
		goto X
	}
	aR = ar
	aS = c8
Y:
	fU = m.G1
	if fU == 0 {
		goto Z
	}
	bJ = aR
	bK = aS
aa:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
	dp = bJ
ac:
	G = dp
	dq = bK
ad:
	gA = m.G1
	if gA == 0 {
		goto ae
	}
	aX = dq
	aY = r
af:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(g == 5) != 0 {
		goto ag
	}
	bT = t
ah:
	gE = m.G1
	if gE == 0 {
		P = bT
		Q = G
		R = aX
		S = s
		T = aY
		U = e
		V = f
		goto b
	}
	bU = bT
	bV = G
	ds = aX
	au = s
	bW = aY
ai:
	gF = m.G1
	if gF == 0 {
		goto aj
	}
	dv = bV
	dw = ds
ak:
	bX = bU
	bY = dv
	bZ = dw
	aZ = au
	dx = bW
al:
	gG = m.G1
	if gG == 0 {
		w = bX
		aw = bY
		u = bZ
		a4 = aZ
		d = aZ >> 1
		goto am
	}
	a0 = bX
	a1 = bY
	a2 = bZ
	av = aZ
	a3 = dx
g:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(g == 6) != 0 {
		goto an
	}
	dy = a3
ao:
	w = a0
	aw = a1
	u = a2
	a4 = av
	d = dy
am:
	gK = m.G1
	if gK == 0 {
		goto ap
	}
	ax = aw
	a6 = a4
aq:
	gL = m.G1
	if ax != 0 {
		goto ar
	}
	dz = 1
as:
	if dz != 0 {
		goto at
	}
au:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(g == 8) != 0 {
		goto av
	}
aw:
	gQ = m.G1
	if gQ == 0 {
		goto ax
	}
	b1 = ax
	ab = a6
ay:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(g == 9) != 0 {
		goto az
	}
aA:
	gT = m.G1
	if gT == 0 {
		goto aB
	}
	ac = b1
aC:
	gX = m.G1
	if gX == 0 {
		goto aD
	}
	a7 = w
aE:
	gY = m.G1
	if a7 != 0 {
		goto aF
	}
	dF = 1
aG:
	if dF != 0 {
		goto aH
	}
aI:
	hL = m.G1
	if hL == 0 {
		goto aJ
	}
	dM = a7
	dN = u
	dO = ab
	K = f
aK:
	x = dM
	dP = ac
	L = dN
	N = dO
	dQ = e
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = m.G1
	if hN == 0 {
		goto aM
	}
	bc = dP
	ae = dQ
aN:
	hO = m.G1
	dR = 0
	if ae&base.B2i32(hO == dR) == dR {
		goto aO
	}
	bf = bc
aP:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(g == 12) != 0 {
		goto aQ
	}
	bg = bf
aR:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(g == 13) != 0 {
		goto aS
	}
aT:
	is = m.G1
	if is == 0 {
		goto aU
	}
	ck = x
	cl = bg
	cm = L
	cn = N
	co = ae
aV:
	it = m.G1
	if it == 0 {
		P = ck
		Q = cl
		R = cm
		S = cn
		T = d
		U = co
		V = K
		goto b
	}
	d7 = ck
	cp = cl
	q = cm
	cq = cn
	bi = co
	bj = K
aW:
	iu = m.G1
	if iu == 0 {
		goto aX
	}
	bk = d7
	bl = cp
	bm = cq
aY:
	ix = m.G1
	if ix == 0 {
		goto aZ
	}
	cB = bk
a0:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(g == 14) != 0 {
		goto a1
	}
a2:
	cC = cB
h:
	iA = m.G1
	if iA == 0 {
		goto a3
	}
	eg = cC
a4:
	P = eg
	Q = bl
	R = q
	S = bm
	T = d
	U = bi
	V = bj
b:
	iB = m.G1
	if iB == 0 {
		goto a5
	}
	af = P
	ag = Q
	ah = R
	ai = S
	aj = T
	ak = U
	al = V
c:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(g == 15) != 0 {
		goto a6
	}
a7:
	iE = m.G1
	if iE == 0 {
		goto a8
	}
	eh = af
	cD = ag
	cE = ah
	cF = ai
	cG = aj
	cH = ak
	cI = al
a9:
	iF = m.G1
	if iF == 0 {
		goto ba
	}
	bn = eh
bb:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(g == 16) != 0 {
		goto bc
	}
bd:
	iJ = m.G1
	if iJ == 0 {
		goto be
	}
	ei = bn
	ej = cD
	ek = cE
	el = cF
	em = cG
	en = cH
	eo = cI
bf:
	iK = m.G1
	if iK == 0 {
		goto bg
	}
	cJ = ei
bh:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(g == 17) != 0 {
		goto bi
	}
bj:
	iO = m.G1
	if iO == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 36
	et = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(z)))
	ev = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(z)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(z)+24))
	eA = *(*int32)(unsafe.Add(a, uint32(z)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(z)+32))
	eC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = eu
	C = eC
	c = ev
	cK = ew
	aD = ex
	r = ey
	cL = ez
	e = eA
	f = eB
	goto v
a:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = p
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = o
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 36
	m.StepsLeft = b
	return 0
w:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	g = eJ
	goto x
y:
	eL = m.G0
	cM = eL - 16
	m.G0 = cM
	am = base.B2i32(c == 0)
	W = cM
	goto z
A:
	if am != 0 {
		af = A
		ag = C
		ah = am
		ai = aD
		aj = r
		ak = e
		al = f
		goto c
	}
	if c&3 != 0 {
		af = A
		ag = C
		ah = am
		ai = aD
		aj = r
		ak = e
		al = f
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = bo & 2048
	if bp != 0 {
		af = A
		ag = C
		ah = bo
		ai = bp
		aj = r
		ak = e
		al = f
		goto c
	}
	D = base.B2i32(bo&16415 != 16389)
	E = bp
	goto B
C:
	cN = eN
	goto D
E:
	cO = cN
	goto F
G:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		h = A
		i = C
		j = D
		k = E
		l = r
		n = e
		o = f
		p = 0
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn3058(m, c)
	a = m.M
	b = m.StepsLeft
	cP = 1
	eR = m.G1
	if eR == cP {
		h = A
		i = C
		j = D
		k = E
		l = r
		n = e
		o = f
		p = cP
		goto a
	}
	goto J
K:
	if A != 0 {
		t = A
		ar = C
		c5 = D
		goto O
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J&12288 == 0 {
		goto bl
	}
	eU = base.B2i32(J&4096 == 0)
	if J&4096 == 0 {
		br = J
		aG = eU
		aH = D
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	eV = base.B2i32(X == 0)
	if X == 0 {
		aE = J
		aF = eV
		goto d
	}
	cR = X & 3
	if cR != 0 {
		aE = J
		aF = cR
		goto d
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	cS = eW & 8
	if cS != 0 {
		aE = J
		aF = cS
		goto d
	}
	cT = X + 16
	eX = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = eX - 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = eY
	aF = cU
d:
	br = aE & -4097
	aG = aF
	aH = X
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = br&-4169729 | 8192
	eZ = m.G0
	cV = 16
	bs = eZ - cV
	m.G0 = bs
	cW = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = cW
	e0 = *(*int32)(unsafe.Add(a, uint32(cW+8)))
	m.StepsLeft = b - 1
	cX = Fn8588(m, e0)
	a = m.M
	b = m.StepsLeft
	m.G0 = bs + cV
	cY = base.B2i32(base.B2i32(cX != 0) == 0)
	if base.B2i32(cX != 0) == 0 {
		P = cY
		Q = aG
		R = aH
		S = E
		T = r
		U = e
		V = f
		goto b
	}
	aI = cY
	aJ = aG
	aK = aH
	goto L
bl:
	cQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	m.StepsLeft = b - 1
	Fn4615(m, cQ)
	a = m.M
	b = m.StepsLeft
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	br = eT
	aG = cQ
	aH = D
	goto i
M:
	an = 0
	e2 = m.G1
	if e2 == 2 {
		goto bm
	}
	ap = 16898753
	Y = an
	cZ = an
	c0 = an
	bt = an
bn:
	fc = m.G1
	if fc == 2 {
		goto bo
	}
	aL = an
bp:
	fj = m.G1
	if fj == 0 {
		goto bq
	}
	bu = cZ
	F = c0
br:
	fn = m.G1
	if fn == 0 {
		goto bs
	}
	aM = bu
bt:
	fo = m.G1
	c2 = 0
	if base.B2i32(fo == c2)|base.B2i32(aL == c2) != 0 {
		goto bu
	}
	aN = aM
bv:
	fr = m.G1
	if fr == 0 {
		goto bw
	}
	aO = bt
bx:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aL == 1) != 0 {
		goto by
	}
	bv = Y
bz:
	fw = m.G1
	if fw == 0 {
		goto bA
	}
	bw = ap
	bx = bv
	by = aN
bB:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(aL == 2) != 0 {
		goto bC
	}
j:
	fC = m.G1
	if fC == 0 {
		goto bD
	}
k:
	fM = m.G1
	if fM == 1 {
		h = aI
		i = aJ
		j = aK
		k = E
		l = r
		n = e
		o = f
		p = 2
		goto a
	}
	goto N
bm:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 20
	e6 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = e7
	Y = fb
	cZ = e8
	c0 = e9
	bt = fa
	goto bn
e:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = bD
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bz
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = bC
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 20
	goto k
bo:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aL = fi
	goto bp
bq:
	fk = m.G0
	c1 = fk - 16
	m.G0 = c1
	m.StepsLeft = b - 1
	fl = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	bu = base.B2i32(fm&-3 == 0)
	F = c1
	goto br
bs:
	if bu != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Y
	aM = F + 8
	goto bt
bu:
	m.StepsLeft = b - 1
	fp = Fn8830(m, aM)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		bz = ap
		bA = Y
		bB = aM
		bC = bt
		bD = 0
		goto e
	}
	aN = fp
	goto bv
bw:
	fs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aO = fs
	goto bx
by:
	m.StepsLeft = b - 1
	fu = Fn4000(m, 0, aN, aO, ap, Y)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	fv = m.G1
	if fv == c3 {
		bz = ap
		bA = Y
		bB = aN
		bC = aO
		bD = c3
		goto e
	}
	bv = fu
	goto bz
bA:
	fx = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bv
	fy = *(*int32)(unsafe.Add(a, _consts[6]))
	bw = fx
	bx = fy
	by = F + 12
	goto bB
bC:
	c4 = 1
	m.StepsLeft = b - 1
	fA = Fn8712(m, bw, bx, c4, by)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == c4 {
		bz = bw
		bA = bx
		bB = by
		bC = aO
		bD = 2
		goto e
	}
	goto j
bD:
	m.G0 = F + 16
	goto k
P:
	aP = c5
	goto Q
R:
	if aP != 0 {
		c6 = aP
		c7 = E
		goto bE
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ar)))
	aQ = t - 1
	switch aQ {
	case 0:
		c8 = aQ
		s = bE
		goto W
	case 1:
		bU = t
		bV = ar
		ds = aQ
		au = bE
		bW = r
		goto ai
	default:
		c6 = aQ
		c7 = bE
	}
bE:
	bF = c6
	bG = c7
	goto S
T:
	m.StepsLeft = b - 1
	Fn8601(m, t, 0, 2)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		h = t
		i = ar
		j = bF
		k = bG
		l = r
		n = e
		o = f
		p = 3
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	c9 = 2
	da = s & 1
	if da != 0 {
		bX = t
		bY = da
		bZ = c9
		aZ = s
		dx = r
		goto al
	}
	aR = base.B2i32(s == 0)
	aS = c9
	goto Y
Z:
	if aR != 0 {
		bH = aR
		bI = aS
		goto l
	}
	db = s & 2
	if db != 0 {
		bH = db
		bI = aS
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(s)))
	dd = base.B2i32(dc&31 == 7)
	if dc&31 == 7 {
		G = s
		dq = dd
		goto ad
	}
	bH = s
	bI = dd
l:
	bJ = bH
	bK = bI
	goto aa
ab:
	bL = 0
	fW = m.G1
	if fW == 2 {
		goto bF
	}
	aT = s
	aU = 7
	bM = 16781400
	aV = 3361
	bN = bL
	de = bL
bG:
	f7 = m.G1
	if f7 != 0 {
		goto bH
	}
	as = 2
bI:
	f8 = m.G1
	if f8 == 2 {
		goto bJ
	}
	bO = bL
bK:
	gf = m.G1
	df = 0
	if base.B2i32(gf == df)|base.B2i32(bO == df) != 0 {
		goto bL
	}
	v = bN
bM:
	gi = m.G1
	if gi == 0 {
		goto bN
	}
	bS = aU
	di = as
bO:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(bO == 1) != 0 {
		goto bP
	}
bQ:
	gp = m.G1
	if gp == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gz = m.G1
	if gz == 1 {
		h = t
		i = bJ
		j = bK
		k = s
		l = r
		n = e
		o = f
		p = 4
		goto a
	}
	dp = do
	goto ac
n:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = dn
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aT
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = dm
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = dl
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 24
	do = 0
	goto m
bF:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 24
	f0 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	f2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	aT = f1
	aU = f2
	bM = f3
	aV = f4
	bN = f5
	de = f6
	goto bG
bH:
	as = de
	goto bI
bJ:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	bO = ge
	goto bK
bL:
	bP = 0
	m.StepsLeft = b - 1
	gg = Fn8762(m, aT, aV, bP, bP)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		dk = aU
		dl = as
		dm = bN
		dn = bP
		goto n
	}
	v = gg
	goto bM
bN:
	switch v - 2 {
	case 0, 8:
		dh = as
		goto bS
	default:
	}
	if v == 0 {
		goto o
	}
	if v&3 != 0 {
		goto o
	}
	gj = *(*int32)(unsafe.Add(a, uint32(v)))
	bQ = as
	bR = gj & 31
p:
	if bR != aU {
		goto bT
	}
	dh = v
bS:
	do = dh
	goto m
bT:
	m.StepsLeft = b - 1
	gl = Fn7947(m, aV)
	a = m.M
	b = m.StepsLeft
	bS = gl
	di = bQ
	goto bO
o:
	dg = 1
	at = base.I32_rotl(v, int32(31))
	if base.B2i32(uint32(at) <= 5)&(int32(base.Ui32(int32(43))>>(uint(at)%32))&dg) == 0 {
		bQ = at
		bR = v&dg | 20
		goto p
	}
	gk = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[34])))
	bQ = at
	bR = gk
	goto p
bP:
	m.StepsLeft = b - 1
	Fn4040(m, aT, bM, bS, v)
	a = m.M
	b = m.StepsLeft
	dj = 1
	gn = m.G1
	if gn == dj {
		dk = bS
		dl = di
		dm = v
		dn = dj
		goto n
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aW = 2
	dr = base.B2i32(G == aW)
	if G == aW {
		a0 = t
		a1 = G
		a2 = aW
		av = s
		a3 = dr
		goto g
	}
	aX = aW
	aY = dr
	goto af
ag:
	m.StepsLeft = b - 1
	gC = Fn3125(m, c, G)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		h = t
		i = G
		j = aX
		k = s
		l = aY
		n = e
		o = f
		p = 5
		goto a
	}
	bT = gC
	goto ah
aj:
	dt = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	du = base.B2i32(au&1 == 0)
	if au&1 == 0 {
		a0 = bU
		a1 = du
		a2 = dt
		av = au
		a3 = bW
		goto g
	}
	dv = du
	dw = dt
	goto ak
an:
	m.StepsLeft = b - 1
	gI = Fn5901(m, av)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		h = a0
		i = a1
		j = a2
		k = av
		l = a3
		n = e
		o = f
		p = 6
		goto a
	}
	dy = gI
	goto ao
ap:
	if d < 0 {
		eh = w
		cD = aw
		cE = u
		cF = a4
		cG = d
		cH = e
		cI = f
		goto a9
	}
	if 536870912 <= uint32(d) {
		ei = w
		ej = aw
		ek = u
		el = a4
		em = d
		en = e
		eo = f
		goto bf
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5&2048 != 0 {
		af = w
		ag = aw
		ah = u
		ai = a5
		aj = d
		ak = e
		al = f
		goto c
	}
	ax = base.B2i32(a5&16415 != 16389)
	a6 = a5
	goto aq
ar:
	dz = gL
	goto as
at:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(g == 7) != 0 {
		goto bU
	}
bV:
	goto au
bU:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		h = w
		i = ax
		j = u
		k = a6
		l = d
		n = e
		o = f
		p = 7
		goto a
	}
	goto bV
av:
	m.StepsLeft = b - 1
	Fn3058(m, c)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		h = w
		i = ax
		j = u
		k = a6
		l = d
		n = e
		o = f
		p = 8
		goto a
	}
	goto aw
ax:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0&8192 != 0 {
		goto bW
	}
	dB = c + 12
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = dB
bX:
	b1 = dC
	ab = b0
	goto ay
bW:
	dA = b0 & -4161537
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	dC = dA
	goto bX
az:
	m.StepsLeft = b - 1
	Fn3076(m, c, d)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		h = w
		i = b1
		j = u
		k = ab
		l = d
		n = e
		o = f
		p = 9
		goto a
	}
	goto aA
aB:
	gU = m.G0
	dD = 16
	b2 = gU - dD
	m.G0 = b2
	dE = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = dE
	gV = *(*int32)(unsafe.Add(a, uint32(dE+8)))
	m.StepsLeft = b - 1
	gW = Fn8588(m, gV)
	a = m.M
	b = m.StepsLeft
	m.G0 = b2 + dD
	ac = base.B2i32(base.B2i32(gW != 0) == 0)
	goto aC
aD:
	if ac != 0 {
		d7 = w
		cp = ac
		q = u
		cq = ab
		bi = e
		bj = f
		goto aW
	}
	a7 = base.B2i32(w != 2)
	goto aE
aF:
	dF = gY
	goto aG
aH:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(g == 10) != 0 {
		goto bY
	}
bZ:
	goto aI
bY:
	ay = 0
	g0 = m.G1
	if g0 == 2 {
		goto b0
	}
	aA = 16790842
	ad = ay
	dG = ay
	dH = ay
	b3 = ay
b1:
	ha = m.G1
	if ha == 2 {
		goto b2
	}
	a8 = ay
b3:
	hh = m.G1
	if hh == 0 {
		goto b4
	}
	b4 = dG
	H = dH
b5:
	hl = m.G1
	if hl == 0 {
		goto b6
	}
	a9 = b4
b7:
	hm = m.G1
	dJ = 0
	if base.B2i32(hm == dJ)|base.B2i32(a8 == dJ) != 0 {
		goto b8
	}
	ba = a9
b9:
	hp = m.G1
	if hp == 0 {
		goto ca
	}
	bb = b3
cb:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(a8 == 1) != 0 {
		goto cc
	}
	b5 = ad
cd:
	hu = m.G1
	if hu == 0 {
		goto ce
	}
	b6 = aA
	b7 = b5
	b8 = ba
cf:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(a8 == 2) != 0 {
		goto cg
	}
q:
	hA = m.G1
	if hA == 0 {
		goto ch
	}
r:
	hK = m.G1
	if hK == 1 {
		h = a7
		i = ac
		j = u
		k = ab
		l = d
		n = e
		o = f
		p = 10
		goto a
	}
	goto bZ
b0:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 20
	g4 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(az)))
	g6 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(az)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = g5
	ad = g9
	dG = g6
	dH = g7
	b3 = g8
	goto b1
f:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = cd
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = b9
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = cc
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 20
	goto r
b2:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	a8 = hg
	goto b3
b4:
	hi = m.G0
	dI = hi - 16
	m.G0 = dI
	m.StepsLeft = b - 1
	hj = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	b4 = base.B2i32(hk == 2)
	H = dI
	goto b5
b6:
	if b4 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ad
	a9 = H + 8
	goto b7
b8:
	m.StepsLeft = b - 1
	hn = Fn8830(m, a9)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		b9 = aA
		ca = ad
		cb = a9
		cc = b3
		cd = 0
		goto f
	}
	ba = hn
	goto b9
ca:
	hq = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bb = hq
	goto cb
cc:
	m.StepsLeft = b - 1
	hs = Fn4000(m, 0, ba, bb, aA, ad)
	a = m.M
	b = m.StepsLeft
	dK = 1
	ht = m.G1
	if ht == dK {
		b9 = aA
		ca = ad
		cb = ba
		cc = bb
		cd = dK
		goto f
	}
	b5 = hs
	goto cd
ce:
	hv = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b5
	hw = *(*int32)(unsafe.Add(a, _consts[6]))
	b6 = hv
	b7 = hw
	b8 = H + 12
	goto cf
cg:
	dL = 1
	m.StepsLeft = b - 1
	hy = Fn8712(m, b6, b7, dL, b8)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == dL {
		b9 = b6
		ca = b7
		cb = b8
		cc = bb
		cd = 2
		goto f
	}
	goto q
ch:
	m.G0 = H + 16
	goto r
aJ:
	hM = base.B2i32(d == 0)
	if d == 0 {
		P = hM
		Q = ac
		R = u
		S = ab
		T = d
		U = e
		V = f
		goto b
	}
	dM = 0
	dN = 1
	dO = 32768
	K = c + 12
	goto aK
aM:
	bc = L
	ae = base.B2i32(0 <= x+1073741824)
	goto aN
aO:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(g == 11) != 0 {
		goto ci
	}
	d1 = bc
cj:
	bf = d1
	goto aP
ci:
	ce = 0
	hQ = m.G1
	if hQ == 2 {
		goto ck
	}
	aC = x
	dS = ce
	dT = ce
cl:
	hY = m.G1
	if hY == 2 {
		goto cm
	}
	dU = ce
cn:
	h5 = m.G1
	if h5 == 0 {
		goto co
	}
	bd = dS
	be = dT
cp:
	h7 = m.G1
	dW = 0
	if base.B2i32(h7 == dW)|base.B2i32(dU == dW) != 0 {
		goto cq
	}
	O = bd
cr:
	ia = m.G1
	if ia == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	im = m.G1
	if im == 1 {
		h = x
		i = bc
		j = L
		k = N
		l = d
		n = ae
		o = K
		p = 11
		goto a
	}
	d1 = d0
	goto cj
ck:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 12
	hU = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(cf)))
	hW = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	aC = hV
	dS = hW
	dT = hX
	goto cl
ct:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aC
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = be
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 12
	d0 = 0
	goto s
cm:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	dU = h4
	goto cn
co:
	dV = aC >> 31
	h6 = *(*int32)(unsafe.Add(a, _consts[35]))
	bd = h6
	be = dV ^ aC - dV
	goto cp
cq:
	cg = 1
	m.StepsLeft = b - 1
	h8 = Fn3252(m, bd, cg, cg)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == cg {
		goto ct
	}
	O = h8
	goto cr
cs:
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	if ch&16384 != 0 {
		goto cu
	}
	ib = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = be
	dY = ch
	dZ = 1
cv:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = dZ
	if aC < 0 {
		goto cw
	}
cx:
	d0 = O
	goto s
cu:
	dX = ch&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(O))) = dX
	dY = dX
	dZ = be
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(O))) = dY & -8193
	goto cx
aQ:
	m.StepsLeft = b - 1
	io = Fn8777(m, bf)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		h = x
		i = bf
		j = L
		k = N
		l = d
		n = ae
		o = K
		p = 12
		goto a
	}
	bg = io
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn3075(m, c, x, bg)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		h = x
		i = bg
		j = L
		k = N
		l = d
		n = ae
		o = K
		p = 13
		goto a
	}
	goto aT
aU:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	d3 = 0
	cj = base.B2i32(d2&8192 == d3)
	if cj == d3 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = x + 1
cz:
	d4 = L + 2
	d5 = N + 32768
	bh = x + 1
	d6 = base.B2i32(d != bh)
	if d != bh {
		x = bh
		dP = d6
		L = d4
		N = d5
		dQ = cj
		goto aL
	}
	ck = bh
	cl = d6
	cm = d4
	cn = d5
	co = cj
	goto aV
cy:
	*(*int32)(unsafe.Add(a, uint32(c))) = N | d2&-4161537
	goto cz
aX:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = c
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if iv&32 != 0 {
		goto cA
	}
	iw = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cr = iw
cB:
	if d == 0 {
		cy = cp
		cz = cq
		goto t
	}
	cs = d & 7
	if cs == 0 {
		goto cC
	}
	ct = cr
	d8 = cs
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = q
	d9 = ct + 4
	cu = d8 - 1
	if cu != 0 {
		ct = d9
		d8 = cu
		goto cD
	}
	ea = d9
	cv = d & -8
	cw = cu
cE:
	if uint32(d) < 8 {
		cy = cv
		cz = cw
		goto t
	}
	y = ea
	eb = cv
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	*(*int32)(unsafe.Add(a, uint32(y+28))) = q
	*(*int32)(unsafe.Add(a, uint32(y+24))) = q
	*(*int32)(unsafe.Add(a, uint32(y+20))) = q
	*(*int32)(unsafe.Add(a, uint32(y+16))) = q
	*(*int32)(unsafe.Add(a, uint32(y+12))) = q
	ec = 8
	*(*int32)(unsafe.Add(a, uint32(y+ec))) = q
	*(*int32)(unsafe.Add(a, uint32(y+4))) = q
	cx = eb - ec
	if cx != 0 {
		y = y + 32
		eb = cx
		goto cF
	}
	cy = cx
	cz = cw
t:
	bk = base.B2i32(q == 0)
	bl = cy
	bm = cz
	goto aY
cA:
	cr = c + 12
	goto cB
cC:
	ea = cr
	cv = d
	cw = cs
	goto cE
aZ:
	if bk != 0 {
		cC = bk
		goto h
	}
	cA = q & 3
	if cA != 0 {
		cC = cA
		goto h
	}
	cB = cA
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4467(m, c, q)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		h = cB
		i = bl
		j = q
		k = bm
		l = d
		n = bi
		o = bj
		p = 14
		goto a
	}
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = W + 12
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	if ed&8192 == 0 {
		ef = c + 12
		*(*int32)(unsafe.Add(a, uint32(ef))) = d
		eg = ef
		goto a4
	}
	ee = ed&-4161537 | d<<15
	*(*int32)(unsafe.Add(a, uint32(c))) = ee
	P = ee
	Q = bl
	R = q
	S = bm
	T = d
	U = bi
	V = bj
	goto b
a5:
	m.G0 = W + 16
	m.StepsLeft = b
	return c
a6:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		h = af
		i = ag
		j = ah
		k = ai
		l = aj
		n = ak
		o = al
		p = 15
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	iG = *(*int32)(unsafe.Add(a, _consts[15]))
	bn = iG
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3993(m, bn, 16864446, 0)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		h = bn
		i = cD
		j = cE
		k = cF
		l = cG
		n = cH
		o = cI
		p = 16
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	iL = *(*int32)(unsafe.Add(a, _consts[15]))
	cJ = iL
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn3993(m, cJ, 16862645, 0)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		h = cJ
		i = ej
		j = ek
		k = el
		l = em
		n = en
		o = eo
		p = 17
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, fX, fY, fZ, f0, f1, e, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var gb, gc, gd, ge, gf, gg, aa, ab, aA, c1, c2, ac, aB, F, f, c3 int32
	var B, g, h, i, j, gh, gi, gj, gk, gl, gm, gn, d, gp, gq, bO int32
	var bP, gr, bQ, c4, gs, gt, bR, aZ, P, gu, gv, bS, c5, gw, c6, gx int32
	var gy, a0, c7, c8, c9, gz, da, db, a1, bT, gA, dc, dd, gB, gC, gD int32
	var gE, gF, ak, gG, gH, gI, gJ, gK, gL, a2, bU, bV, bW, bX, de, gM int32
	var gN, gO, gP, gQ, gR, gS, df, gT, gU, bY, gV, dg, gW, gX, dh, gY int32
	var gZ, g0, g1, g2, g3, g4, al, g5, g6, g7, di, g8, bZ, g9, c, Q int32
	var dj, ha, G, hb, a3, hc, ad, hd, dk, b0, aC, a4, he, hf, dl, hg int32
	var b1, hh, b2, b3, b4, hi, dm, dn, b5, do, dp, hj, dq, dr, ds, a5 int32
	var a6, C, hk, b6, hl, a7, hm, a8, a9, T, hn, ho, aD, aE, hp, dt int32
	var hq, ba, hr, hs, ht, hu, hv, am, hw, hx, hy, hz, hA, hB, an, bb int32
	var bc, du, dv, dw, hC, hD, hE, hF, hG, hH, hI, b7, hJ, hK, bd, dx int32
	var dy, hL, hM, hN, be, aF, b8, hO, dz, dA, hP, hQ, U, hR, hS, dB int32
	var ao, b9, bf, ca, hT, dC, dD, dE, dF, hU, dG, dH, dI, dJ, dK, hV int32
	var dL, hW, hX, dM, dN, dO, dP, dQ, hY, hZ, h0, h1, h2, h3, ap, h4 int32
	var h5, h6, dR, h7, bg, h8, h9, ia, dS, ib, bh, ic, dT, bi, id, cb int32
	var ie, ig, ih, ii, ij, aq, ik, il, im, in, io, ip, cc, bj, bk, bl int32
	var dU, dV, iq, ir, is, it, iu, iv, iw, cd, ix, iy, ce, dW, iz, iA int32
	var iB, bm, bn, cf, iC, dX, dY, iD, iE, V, iF, iG, dZ, bo, bp, cg int32
	var iH, d0, d1, d2, iI, d3, d4, d5, d6, iJ, d7, iK, iL, d8, d9, ea int32
	var eb, iM, iN, iO, iP, iQ, iR, ar, iS, iT, iU, ec, iV, ae, iW, ed int32
	var ee, aG, aH, iX, iY, iZ, bq, i0, i1, i2, i3, ef, i4, eg, eh, ei int32
	var ej, i5, ek, el, em, aI, as, W, en, at, ch, af, i6, i7, i8, i9 int32
	var eo, ep, eq, ci, aJ, ja, er, jb, jc, br, jd, je, jf, cj, jg, jh int32
	var es, D, aK, et, H, aL, bs, ji, eu, au, aM, jj, ev, ew, bt, bu int32
	var jk, aN, jl, jm, jn, jo, jp, ag, jq, jr, js, jt, ju, jv, jw, ck int32
	var aO, cl, ex, ey, bv, bw, jx, jy, jz, jA, jB, jC, jD, bx, jE, jF int32
	var ez, by, bz, jG, jH, bA, jI, eA, eB, jJ, jK, aP, jL, eC, bB, jM int32
	var eD, jN, eE, jO, av, jP, eF, jQ, eG, cm, cn, jR, jS, jT, co, jU int32
	var cp, cq, cr, cs, ct, jV, jW, jX, jY, jZ, j0, ah, j1, j2, j3, eH int32
	var j4, eI, j5, j6, eJ, eK, eL, bC, L, j7, eM, eN, eO, j8, eP, eQ int32
	var cu, I, cv, bD, cw, j9, eR, ka, kb, aw, kc, eS, aQ, cx, cy, cz int32
	var cA, N, cB, cC, kd, eT, cD, eU, ax, X, eV, R, ai, bE, eW, ke int32
	var O, eX, Y, kf, eY, aR, eZ, e0, aS, kg, e1, aT, e2, e3, aU, kh int32
	var cE, aV, e4, e5, aW, ki, e6, e7, J, K, Z, kj, bF, cF, kk, e8 int32
	var e9, fa, fb, cG, cH, bG, ay, az, bH, fc, kl, fd, fe, aX, km, ff int32
	var fg, fh, fi, kn, cI, ko, bI, cJ, kp, fj, aj, fk, kq, kr, aY, ks int32
	var kt, ku, kv, bJ, kw, fl, fm, fn, kx, bK, fo, fp, fq, fr, fs, ky int32
	var ft, fu, kz, fv, fw, fx, kA, cK, kB, fy, fz, fA, kC, kD, fB, cL int32
	var kE, fC, fD, cM, kF, kG, bL, kH, kI, kJ, bM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, kK, fE, kL, kM, kN, kO, kP, fF, kQ, kR, cX int32
	var fG, kS, kT, kU, kV, kW, kX, kY, fH, kZ, k0, bN, k1, cY, cZ, k2 int32
	var fI, k3, k4, k5, k6, k7, k8, k9, la, fJ, lb, lc, ld, le, lf, c0 int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, lg, fW, lh, li int32
	var S, lj, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, lk, ll, lm, ln, lo, lp, A, lq, lr, ls int32
	E = 0
	fX = m.G1
	if fX == 2 {
		goto u
	}
	aa = l0
	ab = l1
	aA = l2
	c1 = E
	c2 = E
	ac = E
	aB = E
	F = E
	f = E
	c3 = E
	B = E
	g = E
	h = E
	i = E
	j = E
v:
	gh = m.G1
	if gh == 2 {
		goto w
	}
	d = E
x:
	gp = m.G1
	if gp == 0 {
		goto y
	}
	bR = c1
	aZ = c2
	P = c3
z:
	gu = m.G1
	if gu == 0 {
		goto A
	}
	a1 = bR
	bT = aZ
B:
	gA = m.G1
	dc = 0
	if base.B2i32(gA == dc)|base.B2i32(d == dc) != 0 {
		goto C
	}
	bZ = aA
D:
	g9 = m.G1
	if g9 == 0 {
		S = bZ
		goto b
	}
	c = bZ
	Q = a1
	dj = bT
E:
	ha = m.G1
	if ha != 0 {
		goto F
	}
	G = base.B2i32(2 <= uint32(aa))
G:
	hb = m.G1
	if hb == 0 {
		goto H
	}
	a3 = aa
I:
	hc = m.G1
	if hc == 0 {
		goto J
	}
	aC = a3
	a4 = ab
K:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(d == 1) != 0 {
		goto L
	}
	b1 = ac
M:
	hh = m.G1
	if hh == 0 {
		a5 = aC
		a6 = a4
		C = b1
		goto e
	}
	b2 = aC
	b3 = a4
	b4 = b1
i:
	hi = m.G1
	if hi == 0 {
		goto N
	}
	dq = b2
	dr = b3
	ds = b4
O:
	a5 = dq
	a6 = dr
	C = ds
e:
	hk = m.G1
	if hk == 0 {
		goto P
	}
	a8 = a5
	a9 = a6
	T = aB
Q:
	hn = m.G1
	if hn == 0 {
		goto R
	}
	aD = a8
	aE = a9
S:
	hp = m.G1
	if aE != 0 {
		goto T
	}
	dt = 1
U:
	if dt != 0 {
		goto V
	}
	bh = aD
W:
	ic = m.G1
	if ic == 0 {
		goto X
	}
	bi = aE
Y:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(d == 4) != 0 {
		goto Z
	}
	ae = bh
aa:
	iW = m.G1
	if iW == 0 {
		goto ab
	}
	aG = bi
	aH = Q
ac:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(d == 5) != 0 {
		goto ad
	}
	bq = F
ae:
	i0 = m.G1
	if i0 == 0 {
		goto af
	}
ag:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(d == 6) != 0 {
		goto ah
	}
	ef = ae
ai:
	i4 = m.G1
	if i4 == 0 {
		S = c
		goto b
	}
	eg = ef
	eh = aG
	ei = aH
	ej = bq
aj:
	i5 = m.G1
	if i5 == 0 {
		goto ak
	}
	el = eg
	em = ei
	aI = C
	as = ej
al:
	W = el
	en = eh
	at = em
	ch = G
	af = T
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = m.G1
	if i6 == 0 {
		goto an
	}
	ci = en
	aJ = ch
ao:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(d == 7) != 0 {
		goto ap
	}
	br = ci
aq:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(d == 8) != 0 {
		goto ar
	}
	cj = br
as:
	jg = m.G1
	if jg == 0 {
		goto at
	}
	es = W
	D = cj
	aK = at
	et = aJ
	H = aI
	aL = af
	bs = as
au:
	ji = m.G1
	if ji == 0 {
		goto av
	}
	au = es
	aM = et
aw:
	jj = m.G1
	if jj == 0 {
		goto ax
	}
	bt = au
	bu = aM
ay:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(d == 9) != 0 {
		goto az
	}
	eI = bs
aA:
	j5 = m.G1
	if j5 == 0 {
		goto aB
	}
	eJ = aL
aC:
	eK = bt
	eL = bu
	bC = eJ
	L = eI
aD:
	j7 = m.G1
	if j7 == 0 {
		goto aE
	}
	cu = eK
	I = aK
	cv = eL
	bD = bC
	cw = B
aF:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(d == 10) != 0 {
		goto aG
	}
	aw = h
aH:
	kc = m.G1
	if kc == 0 {
		goto aI
	}
	eS = cu
	aQ = j
aJ:
	cx = eS
	cy = cv
	cz = bD
	cA = f
	N = cw
	cB = g
	cC = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = m.G1
	if kd == 0 {
		goto aK
	}
	ax = cy
	X = cz
	eV = cA
	R = cB
	ai = cC
aL:
	bE = cx
	eW = eV
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = m.G1
	if ke == 0 {
		goto aN
	}
	bI = bE
	cJ = eW
aO:
	kp = m.G1
	if kp == 0 {
		goto aP
	}
	fj = bI
aQ:
	aj = fj
	fk = cJ
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = m.G1
	if kq == 0 {
		goto aS
	}
	aY = fk
aT:
	ks = m.G1
	if ks == 0 {
		goto aU
	}
aV:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(d == 11) != 0 {
		goto aW
	}
	bJ = aY
aX:
	kw = m.G1
	if kw == 0 {
		goto aY
	}
	fm = bJ
aZ:
	fn = fm
a0:
	kx = m.G1
	if kx == 0 {
		goto a1
	}
	fp = aj
	fq = fn
a2:
	fr = fp
	fs = fq
a3:
	ky = m.G1
	if ky == 0 {
		goto a4
	}
	fw = fr
	fx = fs
a5:
	kA = m.G1
	if kA == 0 {
		goto a6
	}
	fB = fw
	cL = fx
a7:
	kE = m.G1
	if kE == 0 {
		goto a8
	}
	fD = fB
	cM = cL
a9:
	kF = m.G1
	if kF == 0 {
		goto ba
	}
	bL = fD
bb:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(d == 12) != 0 {
		goto bc
	}
bd:
	kJ = m.G1
	if kJ == 0 {
		goto be
	}
	bM = bL
	cN = I
	cO = ax
	cP = X
	cQ = L
	cR = cM
	cS = N
	cT = R
	cU = aw
	cV = ai
	cW = aQ
bf:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(d == 13) != 0 {
		goto bg
	}
bh:
	lf = m.G1
	if lf == 0 {
		goto bi
	}
	c0 = bM
	fK = D
	fL = cN
	fM = cO
	fN = H
	fO = cP
	fP = cQ
	fQ = cR
	fR = cS
	fS = cT
	fT = cU
	fU = cV
	fV = cW
bj:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(d == 14) != 0 {
		goto bk
	}
bl:
	li = m.G1
	if li == 0 {
		goto bm
	}
	S = c
b:
	lj = m.G1
	if lj == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 60
	f1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(e)))
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ga = *(*int32)(unsafe.Add(a, uint32(e)+36))
	gb = *(*int32)(unsafe.Add(a, uint32(e)+40))
	gc = *(*int32)(unsafe.Add(a, uint32(e)+44))
	gd = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ge = *(*int32)(unsafe.Add(a, uint32(e)+52))
	gf = *(*int32)(unsafe.Add(a, uint32(e)+56))
	gg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = f2
	ab = gg
	aA = f3
	c1 = f4
	c2 = f5
	ac = f6
	aB = f7
	F = f8
	f = f9
	c3 = ga
	B = gb
	g = gc
	h = gd
	i = ge
	j = gf
	goto v
a:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = z
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = y
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 60
	m.StepsLeft = b
	return 0
w:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	d = gn
	goto x
y:
	gq = m.G0
	bO = 16
	bP = gq - bO
	m.G0 = bP
	gr = m.G0
	bQ = gr - bO
	m.G0 = bQ
	c4 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = c4
	gs = *(*int32)(unsafe.Add(a, uint32(c4+8)))
	m.StepsLeft = b - 1
	gt = Fn8588(m, gs)
	a = m.M
	b = m.StepsLeft
	m.G0 = bQ + bO
	bR = bP
	aZ = base.B2i32(gt != 0)
	P = bP
	goto z
A:
	if aZ != 0 {
		c = aA
		Q = bR
		dj = aZ
		goto E
	}
	gv = m.G0
	bS = gv - 16
	m.G0 = bS
	c5 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = c5
	gw = *(*int32)(unsafe.Add(a, uint32(c5+8)))
	m.StepsLeft = b - 1
	c6 = Fn8605(m, gw)
	a = m.M
	b = m.StepsLeft
	if c6 != 0 {
		goto bo
	}
	a0 = 0
bp:
	m.G0 = bS + 16
	c7 = 0
	c8 = base.B2i32(a0&1 == c7)
	if c8 == c7 {
		goto bq
	}
	m.StepsLeft = b - 1
	gz = Fn7945(m, a0)
	a = m.M
	b = m.StepsLeft
	da = c8
	db = gz
br:
	a1 = db
	bT = da
	goto B
bo:
	gx = *(*int32)(unsafe.Add(a, uint32(c6+8)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx+32)))
	a0 = gy
	goto bp
bq:
	c9 = a0 << 8
	da = c9
	db = c9 | 14
	goto br
C:
	dd = 0
	gB = m.G1
	if gB == 2 {
		goto bs
	}
	a2 = aA
	bU = a1
	bV = aa
	bW = ab
	bX = 1752
	de = dd
bt:
	gM = m.G1
	if gM == 2 {
		goto bu
	}
	df = dd
bv:
	gT = m.G1
	if gT == 0 {
		goto bw
	}
	bY = de
bx:
	gV = m.G1
	dg = 0
	if base.B2i32(gV == dg)|base.B2i32(df == dg) != 0 {
		goto by
	}
	dh = a2
bz:
	gY = m.G1
	if gY == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g8 = m.G1
	if g8 == 1 {
		k = aa
		l = ab
		n = aA
		o = a1
		p = bT
		q = ac
		r = aB
		s = F
		t = f
		u = B
		v = g
		w = h
		x = i
		y = j
		z = 0
		goto a
	}
	bZ = di
	goto D
bs:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 24
	gF = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(ak)))
	gH = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	a2 = gG
	bU = gH
	bV = gI
	bW = gJ
	bX = gK
	de = gL
	goto bt
bB:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = 0
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a2
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = bY
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 24
	di = 0
	goto k
bu:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	df = gS
	goto bv
bw:
	m.StepsLeft = b - 1
	gU = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	bY = gU
	goto bx
by:
	m.StepsLeft = b - 1
	gW = Fn3843(m, a2, bU, bV, bW, bX, bY)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		goto bB
	}
	dh = gW
	goto bz
bA:
	di = dh
	goto k
F:
	G = dj
	goto G
H:
	if G != 0 {
		c0 = aa
		fK = ab
		fL = Q
		fM = G
		fN = ac
		fO = aB
		fP = F
		fQ = f
		fR = B
		fS = g
		fT = h
		fU = i
		fV = j
		goto bj
	}
	a3 = base.B2i32(aa == 0)
	goto I
J:
	if a3 != 0 {
		b2 = a3
		b3 = ab
		b4 = ac
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ab)))
	hd = base.B2i32(ad == 2)
	if ad == 2 {
		b2 = ad
		b3 = hd
		b4 = ac
		goto i
	}
	dk = 0
	b0 = base.B2i32(ad&1 == dk)
	if b0 != dk {
		aC = ad
		a4 = b0
		goto K
	}
	a5 = ad
	a6 = b0
	C = ad >> 1
	goto e
L:
	m.StepsLeft = b - 1
	hf = Fn5901(m, aC)
	a = m.M
	b = m.StepsLeft
	dl = 1
	hg = m.G1
	if hg == dl {
		k = aC
		l = a4
		n = c
		o = Q
		p = G
		q = ac
		r = aB
		s = F
		t = f
		u = B
		v = g
		w = h
		x = i
		y = j
		z = dl
		goto a
	}
	b1 = hf
	goto M
N:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	dn = 0
	b5 = base.B2i32(dm&8192 == dn)
	if b5 != dn {
		dp = c + 12
		hj = *(*int32)(unsafe.Add(a, uint32(dp)))
		dq = dp
		dr = b5
		ds = hj
		goto O
	}
	do = int32(uint32(dm) >> 15)
	a5 = do
	a6 = b5
	C = do & 127
	goto e
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b6&8192 != 0 {
		goto bC
	}
	hl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a7 = hl
bD:
	if C < 0 {
		S = c
		goto b
	}
	hm = base.B2i32(a7 < C)
	if a7 < C {
		S = c
		goto b
	}
	a8 = hm
	a9 = a7
	T = b6
	goto Q
bC:
	a7 = int32(uint32(b6)>>15) & 127
	goto bD
R:
	switch C {
	case 0:
	case 1:
		eg = a8
		eh = a9
		ei = Q
		ej = F
		goto aj
	default:
		es = a8
		D = a9
		aK = Q
		et = G
		H = C
		aL = T
		bs = F
		goto au
	}
	ho = *(*int32)(unsafe.Add(a, _consts[36]))
	aD = ho
	aE = 0
	goto S
T:
	dt = hp
	goto U
V:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(d == 2) != 0 {
		goto bE
	}
	bg = aD
bF:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(d == 3) != 0 {
		goto bG
	}
	dS = bg
bH:
	ib = m.G1
	if ib == 0 {
		S = c
		goto b
	}
	bh = dS
	goto W
bE:
	ba = 0
	hr = m.G1
	if hr == 2 {
		goto bI
	}
	an = aD
	bb = 8199
	bc = 24
	du = ba
	dv = ba
	dw = ba
bJ:
	hC = m.G1
	if hC == 2 {
		goto bK
	}
	b7 = ba
bL:
	hJ = m.G1
	if hJ == 0 {
		goto bM
	}
	be = du
	aF = dv
	b8 = dw
bN:
	hO = m.G1
	dz = 0
	if base.B2i32(hO == dz)|base.B2i32(b7 == dz) != 0 {
		goto bO
	}
	U = bc
bP:
	hR = m.G1
	hS = m.G1
	if hS != 0 {
		goto bQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if U&3 != 0 {
		b9 = an
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if ao&31 != 26 {
		b9 = ao
		goto f
	}
	if ao&127002 == 53274 {
		b9 = ao
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao & -131078
	dD = ao
	dE = dB
	dF = aF
bR:
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	dG = dD
	dH = dE
	dI = dF
	dJ = base.B2i32(hU&64 == 0)
bS:
	if dJ != 0 {
		goto bT
	}
	dK = 1
bU:
	if dK != 0 {
		goto bV
	}
bW:
	hX = m.G1
	if hX == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h7 = m.G1
	if h7 == 1 {
		k = aD
		l = aE
		n = c
		o = Q
		p = G
		q = C
		r = T
		s = F
		t = f
		u = B
		v = g
		w = h
		x = i
		y = j
		z = 2
		goto a
	}
	bg = dR
	goto bF
bI:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 24
	hv = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(am)))
	hx = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(am)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(am)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(am)+20))
	hB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = hw
	bb = hB
	bc = hx
	du = hy
	dv = hz
	dw = hA
	goto bJ
m:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = dQ
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = dM
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = dP
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = b8
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 24
	dR = 0
	goto l
bK:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	b7 = hI
	goto bL
bM:
	hK = m.G0
	bd = hK - 16
	m.G0 = bd
	dx = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = dx
	dy = 12
	hL = *(*int32)(unsafe.Add(a, uint32(dx+28)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL+dy)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM+328)))
	be = bd
	aF = hN
	b8 = bd + dy
	goto bN
bO:
	dA = 1
	m.StepsLeft = b - 1
	hP = Fn4460(m, aF, an, bb, dA, bc, b8)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == dA {
		dM = an
		dN = bb
		dO = bc
		dP = aF
		dQ = 0
		goto m
	}
	U = hP
	goto bP
bQ:
	dG = an
	dH = bb
	dI = aF
	dJ = an
	goto bS
f:
	bf = int32(uint32(dB-12) >> 2)
	ca = 127
	hT = base.B2i32(uint32(bf) < uint32(ca))
	if uint32(bf) < uint32(ca) {
		goto bY
	}
	dC = ca
bZ:
	*(*int32)(unsafe.Add(a, uint32(U+8))) = dC<<19 | 1610612736
	dD = b9
	dE = bf
	dF = hT
	goto bR
bY:
	dC = bf
	goto bZ
bT:
	dK = hR
	goto bU
bV:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(b7 == 1) != 0 {
		goto b0
	}
b1:
	goto bW
b0:
	m.StepsLeft = b - 1
	Fn4461(m, U)
	a = m.M
	b = m.StepsLeft
	dL = 1
	hW = m.G1
	if hW == dL {
		dM = dG
		dN = dH
		dO = U
		dP = dI
		dQ = dL
		goto m
	}
	goto b1
bX:
	m.G0 = be + 16
	dR = U
	goto l
bG:
	m.StepsLeft = b - 1
	h9 = Fn8777(m, bg)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		k = bg
		l = aE
		n = c
		o = Q
		p = G
		q = C
		r = T
		s = F
		t = f
		u = B
		v = g
		w = h
		x = i
		y = j
		z = 3
		goto a
	}
	dS = h9
	goto bH
X:
	dT = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = dT
	bi = dT
	goto Y
Z:
	cb = 0
	ie = m.G1
	if ie == 2 {
		goto b2
	}
	cc = bi
	bj = bh
	bk = 7
	bl = 24
	dU = cb
	dV = cb
b3:
	iq = m.G1
	if iq == 2 {
		goto b4
	}
	cd = cb
b5:
	ix = m.G1
	if ix == 0 {
		goto b6
	}
	bm = cc
	bn = dU
	cf = dV
b7:
	iC = m.G1
	dX = 0
	if base.B2i32(iC == dX)|base.B2i32(cd == dX) != 0 {
		goto b8
	}
	V = bm
b9:
	iF = m.G1
	iG = m.G1
	if iG != 0 {
		goto ca
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if V&3 != 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if bo&31 != 26 {
		goto g
	}
	if bo&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bo & -131078
	d1 = bo
	d2 = dZ
cb:
	iI = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	d3 = d1
	d4 = d2
	d5 = base.B2i32(iI&64 == 0)
cc:
	if d5 != 0 {
		goto cd
	}
	d6 = 1
ce:
	if d6 != 0 {
		goto cf
	}
cg:
	iL = m.G1
	if iL == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iV = m.G1
	if iV == 1 {
		k = bh
		l = bi
		n = c
		o = Q
		p = G
		q = C
		r = T
		s = F
		t = f
		u = B
		v = g
		w = h
		x = i
		y = j
		z = 4
		goto a
	}
	ae = ec
	goto aa
b2:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 24
	ij = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(aq)))
	il = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	im = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	in = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	io = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	ip = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cc = ik
	bj = ip
	bk = il
	bl = im
	dU = in
	dV = io
	goto b3
o:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = eb
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = d8
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ea
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = cf
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 24
	ec = 0
	goto n
b4:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	cd = iw
	goto b5
b6:
	iy = m.G0
	ce = iy - 16
	m.G0 = ce
	dW = 12
	iz = *(*int32)(unsafe.Add(a, uint32(cc+28)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz+dW)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA+328)))
	bm = iB
	bn = ce
	cf = ce + dW
	goto b7
b8:
	dY = 1
	m.StepsLeft = b - 1
	iD = Fn4460(m, bm, bj, bk, dY, bl, cf)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == dY {
		d8 = bm
		d9 = bk
		ea = bl
		eb = 0
		goto o
	}
	V = iD
	goto b9
ca:
	d3 = bk
	d4 = bl
	d5 = bj
	goto cc
g:
	bp = int32(uint32(dZ-12) >> 2)
	cg = 127
	iH = base.B2i32(uint32(bp) < uint32(cg))
	if uint32(bp) < uint32(cg) {
		goto ci
	}
	d0 = cg
cj:
	*(*int32)(unsafe.Add(a, uint32(V+8))) = d0<<19 | 1610612736
	d1 = iH
	d2 = bp
	goto cb
ci:
	d0 = bp
	goto cj
cd:
	d6 = iF
	goto ce
cf:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(cd == 1) != 0 {
		goto ck
	}
cl:
	goto cg
ck:
	m.StepsLeft = b - 1
	Fn4461(m, V)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	iK = m.G1
	if iK == d7 {
		d8 = V
		d9 = d3
		ea = d4
		eb = d7
		goto o
	}
	goto cl
ch:
	m.G0 = bn + 16
	ec = V
	goto n
ab:
	ed = ae + 20
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = ae + 12
	*(*int64)(unsafe.Add(a, uint32(ee))) = 0
	aG = ee
	aH = ed
	goto ac
ad:
	m.StepsLeft = b - 1
	iY = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		k = ae
		l = aG
		n = c
		o = aH
		p = G
		q = C
		r = T
		s = F
		t = f
		u = B
		v = g
		w = h
		x = i
		y = j
		z = 5
		goto a
	}
	bq = iY
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = bq
	goto ag
ah:
	m.StepsLeft = b - 1
	i2 = Fn8777(m, ae)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		k = ae
		l = aG
		n = c
		o = aH
		p = G
		q = C
		r = T
		s = bq
		t = f
		u = B
		v = g
		w = h
		x = i
		y = j
		z = 6
		goto a
	}
	ef = i2
	goto ai
ak:
	ek = 0
	el = ek
	em = ek
	aI = c + 20
	as = c + 12
	goto al
an:
	if af&8192 == 0 {
		goto cm
	}
	i9 = base.B2i32(uint32(int32(uint32(af)>>15)&127) <= uint32(W))
	if uint32(int32(uint32(af)>>15)&127) <= uint32(W) {
		S = c
		goto b
	}
	eo = as
	ep = i9
cn:
	eq = *(*int32)(unsafe.Add(a, uint32(eo+at)))
	*(*int32)(unsafe.Add(a, uint32(P))) = eq
	ci = eq
	aJ = ep
	goto ao
cm:
	i7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if i7 <= W {
		S = c
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	eo = i8
	ep = ch
	goto cn
ap:
	er = 1
	m.StepsLeft = b - 1
	jb = Fn3065(m, er, P)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == er {
		k = W
		l = ci
		n = c
		o = at
		p = aJ
		q = aI
		r = af
		s = as
		t = f
		u = B
		v = g
		w = h
		x = i
		y = j
		z = 7
		goto a
	}
	br = jb
	goto aq
ar:
	m.StepsLeft = b - 1
	je = Fn8777(m, br)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		k = W
		l = br
		n = c
		o = at
		p = aJ
		q = aI
		r = af
		s = as
		t = f
		u = B
		v = g
		w = h
		x = i
		y = j
		z = 8
		goto a
	}
	cj = je
	goto as
at:
	jh = *(*int32)(unsafe.Add(a, uint32(c)))
	W = W + 1
	en = cj
	at = at + 4
	ch = aJ
	af = jh
	goto am
av:
	eu = H + int32(uint32(D+3)>>2)
	au = eu
	aM = base.B2i32(255 < uint32(eu))
	goto aw
ax:
	if aM == 0 {
		goto co
	}
	if 1073741824 <= uint32(au) {
		bM = au
		cN = aK
		cO = aM
		cP = aL
		cQ = bs
		cR = f
		cS = B
		cT = g
		cU = h
		cV = i
		cW = j
		goto bf
	}
	bt = au << 2
	bu = P + 8
	goto ay
co:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	ev = (au<<2 + 15) & -16
	ew = aK - ev
	m.G0 = ew
	eK = ev
	eL = aM
	bC = aL
	L = ew
	goto aD
az:
	aN = 0
	jl = m.G1
	if jl == 2 {
		goto cp
	}
	ck = bu
	aO = bt
	cl = 1
	ex = aN
	ey = aN
	bv = aN
	bw = aN
cq:
	jx = m.G1
	if jx == 2 {
		goto cr
	}
	bx = aN
cs:
	jE = m.G1
	if jE == 0 {
		goto ct
	}
	by = ex
	bz = ey
cu:
	jG = m.G1
	if jG == 0 {
		goto cv
	}
	bA = ck
cw:
	jI = m.G1
	eA = 0
	if base.B2i32(jI == eA)|base.B2i32(bx == eA) != 0 {
		goto cx
	}
cy:
	jK = m.G1
	if jK == 0 {
		goto cz
	}
	aP = bA
cA:
	jL = m.G1
	if jL == 0 {
		goto cB
	}
	bB = by
cC:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(bx == 1) != 0 {
		goto cD
	}
	av = bB
cE:
	jP = m.G1
	if jP == 0 {
		goto cF
	}
	cm = bv
	cn = bw
cG:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(bx == 2) != 0 {
		goto cH
	}
	co = aP
cI:
	jU = m.G1
	if jU == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	j4 = m.G1
	if j4 == 1 {
		k = bt
		l = D
		n = c
		o = aK
		p = bu
		q = H
		r = aL
		s = bs
		t = f
		u = B
		v = g
		w = h
		x = i
		y = j
		z = 9
		goto a
	}
	eI = eH
	goto aA
cp:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 28
	jp = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = *(*int32)(unsafe.Add(a, uint32(ag)))
	jr = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	js = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	jt = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ju = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	jv = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	jw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ck = jq
	aO = jw
	cl = jr
	ex = js
	ey = jt
	bv = ju
	bw = jv
	goto cq
h:
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = ct
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 4
	j0 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = cp
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = cr
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = cs
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 28
	eH = 0
	goto p
cr:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	bx = jD
	goto cs
ct:
	jF = m.G0
	ez = jF - 16
	m.G0 = ez
	by = base.B2i32(0 <= aO)
	bz = ez
	goto cu
cv:
	if by != 0 {
		aP = ck
		goto cA
	}
	jH = *(*int32)(unsafe.Add(a, _consts[15]))
	bA = jH
	goto cw
cx:
	eB = 0
	m.StepsLeft = b - 1
	Fn3993(m, bA, 16966520, eB)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		cp = bA
		cq = by
		cr = bv
		cs = bw
		ct = eB
		goto h
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	eC = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = eC
	bB = eC
	goto cC
cD:
	eD = 0
	m.StepsLeft = b - 1
	jN = Fn4459(m, bB, eD, 32794, 1610612736, eD, 16)
	a = m.M
	b = m.StepsLeft
	eE = 1
	jO = m.G1
	if jO == eE {
		cp = aP
		cq = bB
		cr = bv
		cs = bw
		ct = eE
		goto h
	}
	av = jN
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	eF = av + 12
	jQ = 0
	*(*uint8)(unsafe.Add(a, uint32(eF))) = uint8(jQ)
	eG = av + 4
	*(*int64)(unsafe.Add(a, uint32(eG))) = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = av
	cm = eF
	cn = eG
	goto cG
cH:
	m.StepsLeft = b - 1
	jS = Fn4592(m, aO)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		cp = aP
		cq = av
		cr = cm
		cs = cn
		ct = 2
		goto h
	}
	co = jS
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, uint32(av+8))) = aO
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(cl)
	m.G0 = bz + 16
	eH = co
	goto p
aB:
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	eJ = j6
	goto aC
aE:
	eM = H << 2
	if bC&8192 != 0 {
		goto cK
	}
	eO = c + 12
	j8 = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = eO
	eQ = j8
cL:
	cu = eM
	I = eM + L
	cv = eP
	bD = eQ
	cw = 0
	goto aF
cK:
	eN = int32(uint32(bC) >> 15)
	eP = eN
	eQ = eN & 127
	goto cL
aG:
	eR = 0
	m.StepsLeft = b - 1
	ka = Fn3089(m, c, eR, eR, bD)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		k = cu
		l = D
		n = c
		o = I
		p = cv
		q = H
		r = bD
		s = L
		t = f
		u = cw
		v = g
		w = h
		x = i
		y = j
		z = 10
		goto a
	}
	aw = ka
	goto aH
aI:
	if D != 0 {
		goto cM
	}
cN:
	eS = 0
	aQ = H - 1
	goto aJ
cM:
	base.MemoryFill(m, I, int32(0), D)
	goto cN
aK:
	eT = 2
	cD = N + 1
	eU = cD << (uint(eT) % 32)
	ax = cD
	X = L + eU
	eV = eU
	R = L + N<<(uint(eT)%32)
	ai = base.B2i32(cD < aQ)
	goto aL
aN:
	O = bE + I
	eX = 0
	Y = D - bE
	if O&3 == eX {
		goto q
	}
	if Y == 0 {
		goto q
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if kf == 0 {
		goto cO
	}
	eY = 1
	aR = Y - eY
	eZ = 0
	e0 = base.B2i32(aR != eZ)
	aS = O + eY
	if aS&3 == eZ {
		J = aS
		K = aR
		Z = e0
		goto c
	}
	if aR == 0 {
		J = aS
		K = aR
		Z = e0
		goto c
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if kg == 0 {
		ay = aS
		az = aR
		goto d
	}
	e1 = 2
	aT = Y - e1
	e2 = 0
	e3 = base.B2i32(aT != e2)
	aU = O + e1
	if aU&3 == e2 {
		J = aU
		K = aT
		Z = e3
		goto c
	}
	if aT == 0 {
		J = aU
		K = aT
		Z = e3
		goto c
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if kh == 0 {
		ay = aU
		az = aT
		goto d
	}
	cE = 3
	aV = Y - cE
	e4 = 0
	e5 = base.B2i32(aV != e4)
	aW = O + cE
	if aW&cE == e4 {
		J = aW
		K = aV
		Z = e5
		goto c
	}
	if aV == 0 {
		J = aW
		K = aV
		Z = e5
		goto c
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if ki == 0 {
		ay = aW
		az = aV
		goto d
	}
	e6 = 4
	e7 = Y - e6
	J = O + e6
	K = e7
	Z = base.B2i32(e7 != 0)
c:
	if Z == 0 {
		goto r
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if kj == 0 {
		cH = J
		bG = K
		goto s
	}
	if uint32(K) < 4 {
		cH = J
		bG = K
		goto s
	}
	bF = J
	cF = K
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = *(*int32)(unsafe.Add(a, uint32(bF)))
	e8 = kk ^ 0
	e9 = -2139062144
	if (16843008-e8|e8)&e9 != e9 {
		ay = bF
		az = cF
		goto d
	}
	fa = 4
	fb = bF + fa
	cG = cF - fa
	if 3 < uint32(cG) {
		bF = fb
		cF = cG
		goto cP
	}
	cH = fb
	bG = cG
s:
	if bG == 0 {
		goto r
	}
	ay = cH
	az = bG
d:
	bH = ay
	fc = az
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if 0 == kl {
		goto cR
	}
	fd = 1
	fe = fc - fd
	if fe != 0 {
		bH = bH + fd
		fc = fe
		goto cQ
	}
r:
	aX = 0
cS:
	if aX == 0 {
		goto cT
	}
	cI = aX - I
	*(*int32)(unsafe.Add(a, uint32(R))) = cI
	ko = 1
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(ko)
	if ai != 0 {
		fB = aX
		cL = cI
		goto a7
	}
	bI = base.B2i32(D == 0)
	cJ = cI
	goto aO
q:
	J = O
	K = Y
	Z = base.B2i32(Y != eX)
	goto c
cO:
	ay = O
	az = Y
	goto d
cR:
	aX = bH
	goto cS
cT:
	km = base.B2i32(N == 0)
	if N == 0 {
		fw = km
		fx = O
		goto a5
	}
	ff = 1
	fg = N - ff
	fh = *(*int32)(unsafe.Add(a, uint32(L+fg<<2)))
	fi = I + fh
	kn = 0
	*(*uint8)(unsafe.Add(a, uint32(fi))) = uint8(kn)
	cx = fh + ff
	cy = fi
	cz = X
	cA = O
	N = fg
	cB = R
	cC = ai
	goto j
aP:
	if bI != 0 {
		fr = bI
		fs = cJ
		goto a3
	}
	fj = 0
	goto aQ
aS:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(aj+I))))
	aY = kr
	goto aT
aU:
	if aY != 0 {
		fn = aY
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aj
	goto aV
aW:
	m.StepsLeft = b - 1
	ku = Fn3232(m, aw, H, L)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		k = aj
		l = D
		n = c
		o = I
		p = ax
		q = H
		r = X
		s = L
		t = aY
		u = N
		v = R
		w = aw
		x = ai
		y = aQ
		z = 11
		goto a
	}
	bJ = ku
	goto aX
aY:
	fl = base.B2i32(bJ == 0)
	if bJ == 0 {
		fD = aj
		cM = fl
		goto a9
	}
	fm = fl
	goto aZ
a1:
	bK = aj + 1
	fo = base.B2i32(D != bK)
	if D != bK {
		aj = bK
		fk = fo
		goto aR
	}
	fp = bK
	fq = fo
	goto a2
a4:
	ft = *(*int32)(unsafe.Add(a, uint32(R)))
	fu = I + ft
	kz = 0
	*(*uint8)(unsafe.Add(a, uint32(fu))) = uint8(kz)
	fv = ft + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = fv
	bE = fv
	eW = fu
	goto aM
a6:
	cK = P + 8
	kB = *(*int32)(unsafe.Add(a, uint32(cK)))
	if kB == 0 {
		goto t
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cK)))
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(cK))) = fz
	if fy == fz {
		goto t
	}
	fA = fy + 4
	kC = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int64)(unsafe.Add(a, uint32(fA))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, kC)
	a = m.M
	b = m.StepsLeft
t:
	kD = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = kD
	S = c
	goto b
a8:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = fC
	cx = fC
	cy = ax
	cz = X
	cA = cL
	N = ax
	cB = R
	cC = ai
	goto j
ba:
	kG = *(*int32)(unsafe.Add(a, _consts[16]))
	bL = kG
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3993(m, bL, 16899953, 0)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		k = bL
		l = D
		n = c
		o = I
		p = ax
		q = H
		r = X
		s = L
		t = cM
		u = N
		v = R
		w = aw
		x = ai
		y = aQ
		z = 12
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	fE = 0
	kL = m.G1
	if kL == 2 {
		goto cU
	}
	cX = bM
	fG = fE
cV:
	kS = m.G1
	if kS == 2 {
		goto cW
	}
	fH = fE
cX:
	kZ = m.G1
	if kZ == 0 {
		goto cY
	}
	cY = cX
	cZ = fG
cZ:
	k2 = m.G1
	fI = 0
	if base.B2i32(k2 == fI)|base.B2i32(fH == fI) != 0 {
		goto c0
	}
c1:
	k4 = m.G1
	if k4 == 0 {
		goto c2
	}
c3:
	le = m.G1
	if le == 1 {
		k = bM
		l = D
		n = c
		o = cN
		p = cO
		q = H
		r = cP
		s = cQ
		t = cR
		u = cS
		v = cT
		w = cU
		x = cV
		y = cW
		z = 13
		goto a
	}
	goto bh
cU:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 8
	kP = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(fF)))
	kR = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	cX = kQ
	fG = kR
	goto cV
c4:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = 0
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = cY
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = cZ
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 8
	goto c3
cW:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 4
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	fH = kY
	goto cX
cY:
	k0 = m.G0
	bN = k0 - 16
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN))) = cX
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = 4
	k1 = *(*int32)(unsafe.Add(a, _consts[15]))
	cY = k1
	cZ = bN
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn3993(m, cY, 16959708, cZ)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		goto c4
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	fW = 1
	m.StepsLeft = b - 1
	Fn8601(m, c0, 0, fW)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == fW {
		k = c0
		l = fK
		n = c
		o = fL
		p = fM
		q = fN
		r = fO
		s = fP
		t = fQ
		u = fR
		v = fS
		w = fT
		x = fU
		y = fV
		z = 14
		goto a
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.G0 = P + 16
	m.StepsLeft = b
	return S
}
func Fn3557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, f4, f5, f6, f7, f8, r, f9, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, o, l, D, dj, dk, dl, F, bO, bP, n, gj, gk, gl, gm, gn int32
	var gp, gq, p, gr, gs, dm, gt, aK, gu, aL, gv, dn, aM, gw, bQ, N int32
	var do, dp, dq, dr, bR, ds, dt, du, bS, dv, dw, gx, ac, dx, dy, bT int32
	var c, ad, gy, dz, dA, aN, gz, dB, O, gA, gB, gC, gD, gE, G, gF int32
	var gG, gH, gI, gJ, gK, gL, bU, ae, bV, dC, dD, aO, aP, gM, gN, gO int32
	var gP, gQ, gR, gS, aQ, gT, gU, dE, aR, aS, gV, gW, aT, gX, dF, dG int32
	var gY, gZ, af, g0, dH, aU, g1, dI, g2, dJ, g3, P, g4, dK, g5, dL int32
	var bW, bX, g6, g7, g8, bY, g9, bZ, b0, b1, b2, b3, ha, hb, hc, hd int32
	var he, hf, H, hg, hh, hi, dM, hj, dN, dO, B, hk, Q, R, dP, dQ int32
	var b4, dR, dS, hl, dT, dU, dV, dW, aV, aW, ag, aX, hm, dX, hn, aY int32
	var aZ, ho, b5, hp, hq, a0, hr, dY, dZ, hs, e, f, b6, d0, b7, ah int32
	var b8, b9, ht, hu, hv, d1, d2, ca, hw, a1, d3, cb, hx, hy, hz, d4 int32
	var hA, d5, d6, d7, ai, cc, cd, hB, hC, hD, d8, d9, ce, hE, a2, ea int32
	var aj, hF, hG, eb, hH, cf, ec, cg, hI, ed, hJ, ee, ef, hK, ch, eg int32
	var eh, ak, ci, cj, hL, hM, hN, ei, ej, ck, hO, a3, ek, cl, hP, hQ int32
	var hR, el, hS, em, en, eo, cm, a4, cn, hT, hU, hV, ep, eq, co, hW int32
	var a5, hX, er, hY, a6, a7, cp, es, et, al, I, d, a8, hZ, h0, h1 int32
	var k, h2, h3, eu, ev, S, J, C, h4, ew, h5, a9, ba, h6, ex, h7 int32
	var h8, bb, h9, bc, am, ia, ey, ez, g, h, cq, eA, cr, an, cs, ct int32
	var ib, ic, id, eB, eC, cu, ie, bd, eD, cv, ig, ih, ii, eE, ij, eF int32
	var eG, eH, ao, cw, cx, ik, il, im, eI, eJ, cy, in, be, eK, ap, io int32
	var ip, eL, iq, cz, eM, cA, ir, eN, is, eO, eP, it, cB, eQ, eR, aq int32
	var cC, cD, iu, iv, iw, eS, eT, cE, ix, bf, eU, cF, iy, iz, iA, eV int32
	var iB, eW, eX, eY, cG, bg, cH, iC, iD, iE, eZ, e0, cI, iF, bh, iG int32
	var e1, iH, bi, bj, ar, iI, e2, iJ, bk, iK, bl, iL, e3, bm, iM, cJ int32
	var T, e4, e5, e6, e7, cK, e8, e9, fa, cL, fb, fc, iN, as, bn, fd int32
	var fe, cM, at, iO, ff, cN, fg, fh, cO, au, E, av, iP, i, j, cP int32
	var fi, cQ, aw, cR, cS, iQ, iR, iS, fj, fk, cT, iT, bo, fl, cU, iU int32
	var iV, iW, fm, iX, fn, fo, fp, ax, cV, cW, iY, iZ, i0, fq, fr, cX int32
	var i1, bp, fs, ay, i2, i3, ft, i4, cY, fu, cZ, i5, fv, i6, fw, fx int32
	var i7, c0, fy, fz, az, c1, c2, i8, i9, ja, fA, fB, c3, jb, bq, fC int32
	var c4, jc, jd, je, fD, jf, fE, fF, fG, c5, br, c6, jg, jh, ji, fH int32
	var fI, c7, jj, bs, jk, fJ, jl, bt, bu, bv, jm, fK, jn, c8, jo, jp int32
	var jq, fL, jr, fM, js, fN, fO, bw, U, V, jt, fP, ju, bx, by, jv int32
	var jw, jx, bz, jy, bA, fQ, bB, bC, bD, jz, jA, bE, jB, fR, jC, jD int32
	var bF, jE, c9, bG, aA, bH, bI, jF, jG, jH, bJ, jI, jJ, jK, jL, jM int32
	var jN, da, jO, jP, jQ, bK, aB, fS, jR, jS, jT, jU, jV, jW, jX, bL int32
	var jY, jZ, db, j0, fT, j1, j2, aC, j3, j4, fU, j5, dc, j6, j7, j8 int32
	var fV, j9, dd, de, df, ka, kb, kc, kd, ke, kf, dg, kg, kh, ki, fW int32
	var kj, dh, kk, kl, fX, W, aD, aE, aF, aG, aH, aI, km, aJ, fY, kn int32
	var X, K, L, Y, Z, aa, ab, ko, kp, bM, kq, fZ, kr, ks, f0, kt int32
	var bN, ku, di, kv, f1, f2, f3, kw, s, t, u, v, w, x, y, z int32
	var kx, ky, kz, kA, kB, kC, A, kD, kE, kF int32
	q = 0
	f4 = m.G1
	if f4 == 2 {
		goto U
	}
	o = l0
	l = l1
	D = l2
	dj = q
	dk = q
	dl = q
	F = q
	bO = q
	bP = q
	n = q
V:
	gj = m.G1
	if gj == 2 {
		goto W
	}
	p = q
X:
	gr = m.G1
	if gr == 0 {
		goto Y
	}
	bT = dj
	c = dk
	ad = dl
Z:
	gy = m.G1
	if gy == 0 {
		goto aa
	}
	aN = bT
ab:
	gz = m.G1
	dB = 0
	if base.B2i32(gz == dB)|base.B2i32(p == dB) != 0 {
		goto ac
	}
	dN = ad
ad:
	dO = aN
	B = dN
ae:
	hk = m.G1
	if hk == 0 {
		goto af
	}
	aV = o
	aW = dO
	ag = bO
	aX = bP
ag:
	hm = m.G1
	if hm == 0 {
		goto ah
	}
	aY = aV
	aZ = aW
ai:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(p == 1) != 0 {
		goto aj
	}
	a0 = aZ
ak:
	hr = m.G1
	if hr == 0 {
		goto al
	}
	dY = aY
	dZ = a0
am:
	hs = m.G1
	if hs == 0 {
		goto an
	}
	al = dY
	I = dZ
	d = ag
	a8 = aX
ao:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(p == 2) != 0 {
		goto ap
	}
	k = B
aq:
	h2 = m.G1
	if h2 == 0 {
		goto ar
	}
	S = al
	J = F
	C = a8
as:
	h4 = m.G1
	if h4 == 0 {
		goto at
	}
	a9 = S
	ba = I
au:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(p == 3) != 0 {
		goto av
	}
	bb = ba
aw:
	h9 = m.G1
	if h9 == 0 {
		goto ax
	}
	bc = a9
	am = bb
ay:
	ia = m.G1
	if ia == 0 {
		goto az
	}
	cM = bc
	at = am
aA:
	iO = m.G1
	if iO == 0 {
		goto aB
	}
	cO = cM
	au = J
	E = C
	av = n
aC:
	iP = m.G1
	if iP == 0 {
		goto aD
	}
	c8 = cO
aE:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(p == 4) != 0 {
		goto aF
	}
	fL = av
aG:
	jr = m.G1
	if jr == 0 {
		goto aH
	}
	fN = c8
	fO = au
aI:
	bw = fN
	U = fO
	V = fL
aJ:
	jt = m.G1
	if jt == 0 {
		goto aK
	}
	bx = bw
	by = at
aL:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(p == 5) != 0 {
		goto aM
	}
	bz = by
aN:
	jy = m.G1
	if jy == 0 {
		goto aO
	}
	bA = bx
	fQ = bz
	bB = U
	bC = E
	bD = V
aP:
	jz = m.G1
	if jz == 0 {
		goto aQ
	}
	bE = fQ
aR:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(p == 6) != 0 {
		goto aS
	}
	bF = bE
aT:
	jE = m.G1
	if jE == 0 {
		goto aU
	}
	c9 = bA
	bG = bF
	aA = bB
	bH = bC
	bI = bD
aV:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(p == 7) != 0 {
		goto aW
	}
	bJ = c9
aX:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(p == 8) != 0 {
		goto aY
	}
	dh = bJ
aZ:
	kk = m.G1
	if kk == 0 {
		goto a0
	}
	fX = dh
a1:
	W = fX
	aD = bG
	aE = k
	aF = aA
	aG = d
	aH = bH
	aI = bI
c:
	km = m.G1
	if km == 0 {
		goto a2
	}
	X = W
	K = aD
	L = aE
	Y = aF
	Z = aG
	aa = aH
	ab = aI
b:
	ko = m.G1
	if ko == 0 {
		goto a3
	}
	bM = X
a4:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(p == 9) != 0 {
		goto a5
	}
	f0 = bM
a6:
	kt = m.G1
	if kt == 0 {
		goto a7
	}
a8:
	bN = K
n:
	ku = m.G1
	if ku == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 40
	f8 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(r)))
	ga = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ge = *(*int32)(unsafe.Add(a, uint32(r)+24))
	gf = *(*int32)(unsafe.Add(a, uint32(r)+28))
	gg = *(*int32)(unsafe.Add(a, uint32(r)+32))
	gh = *(*int32)(unsafe.Add(a, uint32(r)+36))
	gi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = f9
	l = gi
	D = ga
	dj = gb
	dk = gc
	dl = gd
	F = ge
	bO = gf
	bP = gg
	n = gh
	goto V
a:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = z
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(A))) = s
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = y
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 40
	m.StepsLeft = b
	return 0
W:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	p = gq
	goto X
Y:
	gs = m.G0
	dm = gs - 16
	m.G0 = dm
	if o&3 == 0 {
		N = o
		goto d
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if gt == 0 {
		goto ba
	}
	aK = o + 1
	if aK&3 == 0 {
		N = aK
		goto d
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if gu == 0 {
		ac = aK
		goto e
	}
	aL = o + 2
	if aL&3 == 0 {
		N = aL
		goto d
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if gv == 0 {
		ac = aL
		goto e
	}
	dn = 3
	aM = o + dn
	if aM&dn == 0 {
		N = aM
		goto d
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if gw == 0 {
		ac = aM
		goto e
	}
	bQ = o + 4
	if bQ&3 != 0 {
		ac = bQ
		goto e
	}
	N = bQ
d:
	do = N - 5
	dp = N - 4
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = 4
	dr = do + dq
	bR = dp + dq
	ds = *(*int32)(unsafe.Add(a, uint32(bR)))
	dt = -2139062144
	if (16843008-ds|ds)&dt == dt {
		do = dr
		dp = bR
		goto bb
	}
	du = dr
	bS = bR
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = 1
	dw = du + dv
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if gx != 0 {
		du = dw
		bS = bS + dv
		goto bc
	}
	ac = dw
e:
	dx = ac - o
bd:
	dy = dx + 1
	bT = base.B2i32(1023 < uint32(dy))
	c = dm
	ad = dy
	goto Z
ba:
	dx = 0
	goto bd
aa:
	if bT != 0 {
		aN = c + 4
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	dz = (ad + 15) & -16
	dA = c - dz
	m.G0 = dA
	dO = dz
	B = dA
	goto ae
ac:
	O = 0
	gA = m.G1
	if gA == 2 {
		goto be
	}
	bU = aN
	ae = ad
	bV = O
	dC = O
	dD = O
	aO = O
	aP = O
bf:
	gM = m.G1
	if gM == 2 {
		goto bg
	}
	aQ = O
bh:
	gT = m.G1
	if gT == 0 {
		goto bi
	}
	aR = dC
	aS = dD
bj:
	gV = m.G1
	if gV == 0 {
		goto bk
	}
	aT = bU
bl:
	gX = m.G1
	dF = 0
	if base.B2i32(gX == dF)|base.B2i32(aQ == dF) != 0 {
		goto bm
	}
bn:
	gZ = m.G1
	if gZ == 0 {
		goto bo
	}
	af = aT
bp:
	g0 = m.G1
	if g0 == 0 {
		goto bq
	}
	aU = aR
br:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(aQ == 1) != 0 {
		goto bs
	}
	P = aU
bt:
	g4 = m.G1
	if g4 == 0 {
		goto bu
	}
	bW = aO
	bX = aP
bv:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(aQ == 2) != 0 {
		goto bw
	}
	bY = af
bx:
	g9 = m.G1
	if g9 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	hj = m.G1
	if hj == 1 {
		s = o
		t = aN
		u = ad
		v = F
		w = bO
		x = bP
		y = n
		z = 0
		goto a
	}
	dN = dM
	goto ad
be:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 28
	gE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(G)))
	gG = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(G)+20))
	gK = *(*int32)(unsafe.Add(a, uint32(G)+24))
	gL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bU = gF
	ae = gL
	bV = gG
	dC = gH
	dD = gI
	aO = gJ
	aP = gK
	goto bf
o:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = b3
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = b1
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = b2
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 28
	dM = 0
	goto C
bg:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	aQ = gS
	goto bh
bi:
	gU = m.G0
	dE = gU - 16
	m.G0 = dE
	aR = base.B2i32(0 <= ae)
	aS = dE
	goto bj
bk:
	if aR != 0 {
		af = bU
		goto bp
	}
	gW = *(*int32)(unsafe.Add(a, _consts[15]))
	aT = gW
	goto bl
bm:
	dG = 0
	m.StepsLeft = b - 1
	Fn3993(m, aT, 16966520, dG)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		bZ = aT
		b0 = aR
		b1 = aO
		b2 = aP
		b3 = dG
		goto o
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	dH = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dH
	aU = dH
	goto br
bs:
	dI = 0
	m.StepsLeft = b - 1
	g2 = Fn4459(m, aU, dI, 32794, 1610612736, dI, 16)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	g3 = m.G1
	if g3 == dJ {
		bZ = af
		b0 = aU
		b1 = aO
		b2 = aP
		b3 = dJ
		goto o
	}
	P = g2
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	dK = P + 12
	g5 = 0
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(g5)
	dL = P + 4
	*(*int64)(unsafe.Add(a, uint32(dL))) = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = P
	bW = dK
	bX = dL
	goto bv
bw:
	m.StepsLeft = b - 1
	g7 = Fn4592(m, ae)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		bZ = af
		b0 = P
		b1 = bW
		b2 = bX
		b3 = 2
		goto o
	}
	bY = g7
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = ae
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(bV)
	m.G0 = aS + 16
	dM = bY
	goto C
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	Q = o
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if base.B2i32(5 <= uint32(R-9))&base.B2i32(R != 32) == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	dP = R - 43
	switch dP {
	case 0, 2:
		goto bB
	default:
	}
	dT = Q
	dU = R
	dV = 3
	dW = dP
bC:
	aV = dT
	aW = dU&255 - 73
	ag = dV
	aX = dW
	goto ag
bA:
	Q = Q + 1
	goto bz
bB:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(R)
	dQ = 1
	b4 = Q + dQ
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b4
	dR = B + dQ
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dR
	if R == 45 {
		goto bD
	}
	dS = 3
bE:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	dT = b4
	dU = hl
	dV = dS
	dW = dR
	goto bC
bD:
	dS = -1
	goto bE
ah:
	switch aW {
	case 0, 1, 32, 33:
	default:
		dY = aV
		dZ = aW
		goto am
	}
	dX = aV + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dX
	hn = *(*int32)(unsafe.Add(a, _consts[38]))
	aY = dX
	aZ = hn
	goto ai
aj:
	b5 = 1
	m.StepsLeft = b - 1
	hp = Fn3491(m, aZ, b5, ag)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == b5 {
		s = aY
		t = aZ
		u = B
		v = F
		w = ag
		x = aX
		y = n
		z = b5
		goto a
	}
	a0 = hp
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	W = aY
	aD = a0
	aE = B
	aF = F
	aG = ag
	aH = aX
	aI = n
	goto c
an:
	e = c + 12
	f = c + 8
	b6 = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(e)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if b7 != 46 {
		goto bF
	}
bG:
	hx = *(*int32)(unsafe.Add(a, uint32(f)))
	hy = 46
	*(*uint8)(unsafe.Add(a, uint32(hx))) = uint8(hy)
	hz = *(*int32)(unsafe.Add(a, uint32(e)))
	d4 = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = hz + d4
	hA = *(*int32)(unsafe.Add(a, uint32(f)))
	d5 = hA + d4
	*(*int32)(unsafe.Add(a, uint32(f))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if uint32((d7-58)&255) < 246 {
		a6 = d5
		goto f
	}
	ai = d7
	cc = d6
	cd = 1
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ai-58)&255) <= 245 {
		goto bI
	}
	hB = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(hB))) = uint8(ai)
	hC = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = hC + 1
	hD = *(*int32)(unsafe.Add(a, uint32(e)))
	d8 = hD
	d9 = 0
bJ:
	ce = d8 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	ai = hE
	cc = ce
	cd = d9
	goto bH
p:
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(es))) = uint8(et)
	al = cp
	I = et
	d = es
	a8 = e
	goto ao
g:
	cp = a7
	goto p
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = a6 - 1
	a7 = b6
	goto g
q:
	hY = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = hY
	goto f
r:
	if aj&223 != 69 {
		cl = aj
		goto s
	}
	hF = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(hF))) = uint8(aj)
	hG = *(*int32)(unsafe.Add(a, uint32(e)))
	eb = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = hG + eb
	hH = *(*int32)(unsafe.Add(a, uint32(f)))
	cf = hH + eb
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	ec = *(*int32)(unsafe.Add(a, uint32(e)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	switch cg - 43 {
	case 0, 2:
		goto bK
	default:
		ch = cg
		eg = ec
		eh = cf
	}
bL:
	if uint32((ch-58)&255) < 246 {
		a6 = eh
		goto f
	}
	ak = ch
	ci = eg
	cj = 1
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ak-58)&255) <= 245 {
		goto bN
	}
	hL = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(hL))) = uint8(ak)
	hM = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = hM + 1
	hN = *(*int32)(unsafe.Add(a, uint32(e)))
	ei = hN
	ej = 0
bO:
	ck = ei + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	ak = hO
	ci = ck
	cj = ej
	goto bM
bF:
	if uint32((b7-58)&255) < 246 {
		a7 = b6
		goto g
	}
	ah = b7
	b8 = d0
	b9 = 1
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ah-58)&255) <= 245 {
		goto bQ
	}
	ht = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(ht))) = uint8(ah)
	hu = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = hu + 1
	hv = *(*int32)(unsafe.Add(a, uint32(e)))
	d1 = hv
	d2 = 0
bR:
	ca = d1 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	ah = hw
	b8 = ca
	b9 = d2
	goto bP
D:
	if cb&255 != 46 {
		aj = cb
		goto r
	}
	goto bG
E:
	a1 = b8 - 1
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if d3 == 95 {
		a1 = a1 - 1
		goto bS
	}
	cb = d3
	goto D
bT:
	if b9 == 0 {
		cb = ah
		goto D
	}
	goto E
bQ:
	if ah&255 != 95 {
		goto bT
	}
	if b9 == 0 {
		d1 = b8
		d2 = 1
		goto bR
	}
	if l == 0 {
		goto E
	}
	a7 = b6
	goto g
F:
	a2 = cc - 1
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if ea == 95 {
		a2 = a2 - 1
		goto bU
	}
	aj = ea
	goto r
bV:
	if l != 0 {
		goto q
	}
	goto F
bW:
	if cd == 0 {
		aj = ai
		goto r
	}
	goto F
bI:
	if ai&255 != 95 {
		goto bW
	}
	if cd != 0 {
		goto bV
	}
	d8 = cc
	d9 = 1
	goto bJ
s:
	if cl&255 != 47 {
		goto bX
	}
	hP = *(*int32)(unsafe.Add(a, uint32(f)))
	hQ = 47
	*(*uint8)(unsafe.Add(a, uint32(hP))) = uint8(hQ)
	hR = *(*int32)(unsafe.Add(a, uint32(e)))
	el = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = hR + el
	hS = *(*int32)(unsafe.Add(a, uint32(f)))
	em = hS + el
	*(*int32)(unsafe.Add(a, uint32(f))) = em
	en = *(*int32)(unsafe.Add(a, uint32(e)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if uint32((eo-58)&255) < 246 {
		a6 = em
		goto f
	}
	cm = en
	a4 = eo
	cn = 1
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((a4-58)&255) <= 245 {
		goto bZ
	}
	hT = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(hT))) = uint8(a4)
	hU = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = hU + 1
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	ep = hV
	eq = 0
b0:
	co = ep + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	cm = co
	a4 = hW
	cn = eq
	goto bY
bK:
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(cg)
	hI = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = hI + ed
	hJ = *(*int32)(unsafe.Add(a, uint32(f)))
	ee = hJ + ed
	*(*int32)(unsafe.Add(a, uint32(f))) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	ch = hK
	eg = ef
	eh = ee
	goto bL
G:
	a3 = ci - 1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if ek == 95 {
		a3 = a3 - 1
		goto b1
	}
	cl = ek
	goto s
b2:
	if cj == 0 {
		cl = ak
		goto s
	}
	goto G
bN:
	if ak&255 != 95 {
		goto b2
	}
	if cj == 0 {
		ei = ci
		ej = 1
		goto bO
	}
	if l == 0 {
		goto G
	}
	goto q
bX:
	cp = 1
	goto p
H:
	a5 = cm - 1
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	er = 1
	if hX == 95 {
		a5 = a5 - er
		goto b3
	}
	a7 = er
	goto g
b4:
	if l != 0 {
		goto q
	}
	goto H
b5:
	if cn != 0 {
		goto H
	}
	cp = 1
	goto p
bZ:
	if a4&255 != 95 {
		goto b5
	}
	if cn != 0 {
		goto b4
	}
	ep = cm
	eq = 1
	goto b0
ap:
	m.StepsLeft = b - 1
	h0 = Fn3561(m, B)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		s = al
		t = I
		u = B
		v = F
		w = d
		x = a8
		y = n
		z = 2
		goto a
	}
	k = h0
	goto aq
ar:
	h3 = base.B2i32(al == 0)
	if al == 0 {
		X = h3
		K = I
		L = k
		Y = F
		Z = d
		aa = a8
		ab = n
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	S = eu
	J = ev
	C = ev - 43
	goto as
at:
	switch C {
	case 0, 2:
		cM = S
		at = I
		goto aA
	default:
		bA = S
		fQ = I
		bB = J
		bC = C
		bD = n
		goto aP
	case 21:
		bc = S
		am = I
		goto ay
	case 30, 31, 62, 63:
	}
	ew = S + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ew
	h5 = *(*int32)(unsafe.Add(a, _consts[38]))
	a9 = ew
	ba = h5
	goto au
av:
	ex = 1
	m.StepsLeft = b - 1
	h7 = Fn3491(m, ba, ex, k)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == ex {
		s = a9
		t = ba
		u = k
		v = J
		w = d
		x = C
		y = n
		z = 3
		goto a
	}
	bb = h7
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	W = a9
	aD = bb
	aE = k
	aF = J
	aG = d
	aH = C
	aI = n
	goto c
az:
	ey = bc + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ey
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	switch ez - 43 {
	case 0, 2:
		goto b6
	default:
	}
b7:
	g = c + 12
	h = c + 8
	cq = 0
	eA = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if cr != 46 {
		goto b8
	}
b9:
	ig = *(*int32)(unsafe.Add(a, uint32(h)))
	ih = 46
	*(*uint8)(unsafe.Add(a, uint32(ig))) = uint8(ih)
	ii = *(*int32)(unsafe.Add(a, uint32(g)))
	eE = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ii + eE
	ij = *(*int32)(unsafe.Add(a, uint32(h)))
	eF = ij + eE
	*(*int32)(unsafe.Add(a, uint32(h))) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(g)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if uint32((eH-58)&255) < 246 {
		bi = eF
		goto h
	}
	ao = eH
	cw = eG
	cx = 1
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ao-58)&255) <= 245 {
		goto cb
	}
	ik = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(ik))) = uint8(ao)
	il = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = il + 1
	im = *(*int32)(unsafe.Add(a, uint32(g)))
	eI = im
	eJ = 0
cc:
	cy = eI + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cy
	in = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	ao = in
	cw = cy
	cx = eJ
	goto ca
b6:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ez)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 1
	goto b7
t:
	iI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(iI))) = uint8(e2)
	if d&3 == e2 {
		T = d
		goto i
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if iJ == 0 {
		goto cd
	}
	bk = d + 1
	if bk&3 == 0 {
		T = bk
		goto i
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if iK == 0 {
		as = bk
		goto j
	}
	bl = d + 2
	if bl&3 == 0 {
		T = bl
		goto i
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if iL == 0 {
		as = bl
		goto j
	}
	e3 = 3
	bm = d + e3
	if bm&e3 == 0 {
		T = bm
		goto i
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if iM == 0 {
		as = bm
		goto j
	}
	cJ = d + 4
	if cJ&3 != 0 {
		as = cJ
		goto j
	}
	T = cJ
i:
	e4 = T - 5
	e5 = T - 4
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = 4
	e7 = e4 + e6
	cK = e5 + e6
	e8 = *(*int32)(unsafe.Add(a, uint32(cK)))
	e9 = -2139062144
	if (16843008-e8|e8)&e9 == e9 {
		e4 = e7
		e5 = cK
		goto ce
	}
	fa = e7
	cL = cK
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = 1
	fc = fa + fb
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if iN != 0 {
		fa = fc
		cL = cL + fb
		goto cf
	}
	as = fc
j:
	bn = as - d
cg:
	if bn == 0 {
		X = bn
		K = am
		L = k
		Y = ar
		Z = d
		aa = C
		ab = n
		goto b
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bn+d-1))))
	fe = base.B2i32(246 <= uint32((fd-58)&255))
	if 246 <= uint32((fd-58)&255) {
		c9 = fe
		bG = am
		aA = ar
		bH = C
		bI = n
		goto aV
	}
	X = fe
	K = am
	L = k
	Y = ar
	Z = d
	aa = C
	ab = n
	goto b
k:
	ar = bj
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = bi - 1
	bj = cq
	goto k
u:
	iH = *(*int32)(unsafe.Add(a, uint32(h)))
	bi = iH
	goto h
v:
	if ap&223 != 69 {
		cF = ap
		goto w
	}
	io = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(io))) = uint8(ap)
	ip = *(*int32)(unsafe.Add(a, uint32(g)))
	eL = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ip + eL
	iq = *(*int32)(unsafe.Add(a, uint32(h)))
	cz = iq + eL
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	eM = *(*int32)(unsafe.Add(a, uint32(g)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	switch cA - 43 {
	case 0, 2:
		goto ch
	default:
		cB = cA
		eQ = eM
		eR = cz
	}
ci:
	if uint32((cB-58)&255) < 246 {
		bi = eR
		goto h
	}
	aq = cB
	cC = eQ
	cD = 1
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aq-58)&255) <= 245 {
		goto ck
	}
	iu = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(iu))) = uint8(aq)
	iv = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = iv + 1
	iw = *(*int32)(unsafe.Add(a, uint32(g)))
	eS = iw
	eT = 0
cl:
	cE = eS + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cE
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	aq = ix
	cC = cE
	cD = eT
	goto cj
b8:
	if uint32((cr-58)&255) < 246 {
		bj = cq
		goto k
	}
	an = cr
	cs = eA
	ct = 1
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((an-58)&255) <= 245 {
		goto cn
	}
	ib = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(ib))) = uint8(an)
	ic = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ic + 1
	id = *(*int32)(unsafe.Add(a, uint32(g)))
	eB = id
	eC = 0
co:
	cu = eB + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cu
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	an = ie
	cs = cu
	ct = eC
	goto cm
I:
	if cv&255 != 46 {
		ap = cv
		goto v
	}
	goto b9
J:
	bd = cs - 1
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if eD == 95 {
		bd = bd - 1
		goto cp
	}
	cv = eD
	goto I
cq:
	if ct == 0 {
		cv = an
		goto I
	}
	goto J
cn:
	if an&255 != 95 {
		goto cq
	}
	if ct == 0 {
		eB = cs
		eC = 1
		goto co
	}
	if l == 0 {
		goto J
	}
	bj = cq
	goto k
K:
	be = cw - 1
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if eK == 95 {
		be = be - 1
		goto cr
	}
	ap = eK
	goto v
cs:
	if l != 0 {
		goto u
	}
	goto K
ct:
	if cx == 0 {
		ap = ao
		goto v
	}
	goto K
cb:
	if ao&255 != 95 {
		goto ct
	}
	if cx != 0 {
		goto cs
	}
	eI = cw
	eJ = 1
	goto cc
w:
	if cF&255 != 47 {
		goto cu
	}
	iy = *(*int32)(unsafe.Add(a, uint32(h)))
	iz = 47
	*(*uint8)(unsafe.Add(a, uint32(iy))) = uint8(iz)
	iA = *(*int32)(unsafe.Add(a, uint32(g)))
	eV = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = iA + eV
	iB = *(*int32)(unsafe.Add(a, uint32(h)))
	eW = iB + eV
	*(*int32)(unsafe.Add(a, uint32(h))) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(g)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	if uint32((eY-58)&255) < 246 {
		bi = eW
		goto h
	}
	cG = eX
	bg = eY
	cH = 1
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((bg-58)&255) <= 245 {
		goto cw
	}
	iC = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(iC))) = uint8(bg)
	iD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = iD + 1
	iE = *(*int32)(unsafe.Add(a, uint32(g)))
	eZ = iE
	e0 = 0
cx:
	cI = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	cG = cI
	bg = iF
	cH = e0
	goto cv
ch:
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(cA)
	ir = *(*int32)(unsafe.Add(a, uint32(g)))
	eN = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ir + eN
	is = *(*int32)(unsafe.Add(a, uint32(h)))
	eO = is + eN
	*(*int32)(unsafe.Add(a, uint32(h))) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(g)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	cB = it
	eQ = eP
	eR = eO
	goto ci
L:
	bf = cC - 1
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if eU == 95 {
		bf = bf - 1
		goto cy
	}
	cF = eU
	goto w
cz:
	if cD == 0 {
		cF = aq
		goto w
	}
	goto L
ck:
	if aq&255 != 95 {
		goto cz
	}
	if cD == 0 {
		eS = cC
		eT = 1
		goto cl
	}
	if l == 0 {
		goto L
	}
	goto u
cu:
	ar = 1
	goto t
M:
	bh = cG - 1
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	e1 = 1
	if iG == 95 {
		bh = bh - e1
		goto cA
	}
	bj = e1
	goto k
cB:
	if l != 0 {
		goto u
	}
	goto M
cC:
	if cH != 0 {
		goto M
	}
	ar = 1
	goto t
cw:
	if bg&255 != 95 {
		goto cC
	}
	if cH != 0 {
		goto cB
	}
	eZ = cG
	e0 = 1
	goto cx
cd:
	bn = 0
	goto cg
aB:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(J)
	ff = 1
	cN = cM + ff
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + ff
	if J == 45 {
		goto cD
	}
	fg = 3
cE:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	cO = cN
	au = fh
	E = fh - 73
	av = fg
	goto aC
cD:
	fg = -1
	goto cE
aD:
	switch E {
	case 0, 1, 32, 33:
		bw = cO
		U = au
		V = av
		goto aJ
	default:
	}
	i = c + 12
	j = c + 8
	cP = 0
	fi = *(*int32)(unsafe.Add(a, uint32(i)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if cQ != 46 {
		goto cF
	}
cG:
	iU = *(*int32)(unsafe.Add(a, uint32(j)))
	iV = 46
	*(*uint8)(unsafe.Add(a, uint32(iU))) = uint8(iV)
	iW = *(*int32)(unsafe.Add(a, uint32(i)))
	fm = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = iW + fm
	iX = *(*int32)(unsafe.Add(a, uint32(j)))
	fn = iX + fm
	*(*int32)(unsafe.Add(a, uint32(j))) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(i)))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if uint32((fp-58)&255) < 246 {
		bt = fn
		goto l
	}
	ax = fp
	cV = fo
	cW = 1
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ax-58)&255) <= 245 {
		goto cI
	}
	iY = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(iY))) = uint8(ax)
	iZ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = iZ + 1
	i0 = *(*int32)(unsafe.Add(a, uint32(i)))
	fq = i0
	fr = 0
cJ:
	cX = fq + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	ax = i1
	cV = cX
	cW = fr
	goto cH
x:
	jm = base.B2i32(bv == 0)
	if bv == 0 {
		X = jm
		K = at
		L = k
		Y = au
		Z = d
		aa = E
		ab = av
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jn = 0
	*(*uint8)(unsafe.Add(a, uint32(fK))) = uint8(jn)
	c8 = fK
	goto aE
m:
	bv = bu
	goto x
l:
	*(*int32)(unsafe.Add(a, uint32(j))) = bt - 1
	bu = cP
	goto m
y:
	jl = *(*int32)(unsafe.Add(a, uint32(j)))
	bt = jl
	goto l
z:
	if ay&223 != 69 {
		c4 = ay
		goto A
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(i2))) = uint8(ay)
	i3 = *(*int32)(unsafe.Add(a, uint32(i)))
	ft = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = i3 + ft
	i4 = *(*int32)(unsafe.Add(a, uint32(j)))
	cY = i4 + ft
	*(*int32)(unsafe.Add(a, uint32(j))) = cY
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	switch cZ - 43 {
	case 0, 2:
		goto cK
	default:
		c0 = cZ
		fy = fu
		fz = cY
	}
cL:
	if uint32((c0-58)&255) < 246 {
		bt = fz
		goto l
	}
	az = c0
	c1 = fy
	c2 = 1
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((az-58)&255) <= 245 {
		goto cN
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(i8))) = uint8(az)
	i9 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i9 + 1
	ja = *(*int32)(unsafe.Add(a, uint32(i)))
	fA = ja
	fB = 0
cO:
	c3 = fA + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = c3
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	az = jb
	c1 = c3
	c2 = fB
	goto cM
cF:
	if uint32((cQ-58)&255) < 246 {
		bu = cP
		goto m
	}
	aw = cQ
	cR = fi
	cS = 1
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aw-58)&255) <= 245 {
		goto cQ
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(iQ))) = uint8(aw)
	iR = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = iR + 1
	iS = *(*int32)(unsafe.Add(a, uint32(i)))
	fj = iS
	fk = 0
cR:
	cT = fj + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cT
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	aw = iT
	cR = cT
	cS = fk
	goto cP
N:
	if cU&255 != 46 {
		ay = cU
		goto z
	}
	goto cG
O:
	bo = cR - 1
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if fl == 95 {
		bo = bo - 1
		goto cS
	}
	cU = fl
	goto N
cT:
	if cS == 0 {
		cU = aw
		goto N
	}
	goto O
cQ:
	if aw&255 != 95 {
		goto cT
	}
	if cS == 0 {
		fj = cR
		fk = 1
		goto cR
	}
	if l == 0 {
		goto O
	}
	bu = cP
	goto m
P:
	bp = cV - 1
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if fs == 95 {
		bp = bp - 1
		goto cU
	}
	ay = fs
	goto z
cV:
	if l != 0 {
		goto y
	}
	goto P
cW:
	if cW == 0 {
		ay = ax
		goto z
	}
	goto P
cI:
	if ax&255 != 95 {
		goto cW
	}
	if cW != 0 {
		goto cV
	}
	fq = cV
	fr = 1
	goto cJ
A:
	if c4&255 != 47 {
		goto cX
	}
	jc = *(*int32)(unsafe.Add(a, uint32(j)))
	jd = 47
	*(*uint8)(unsafe.Add(a, uint32(jc))) = uint8(jd)
	je = *(*int32)(unsafe.Add(a, uint32(i)))
	fD = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = je + fD
	jf = *(*int32)(unsafe.Add(a, uint32(j)))
	fE = jf + fD
	*(*int32)(unsafe.Add(a, uint32(j))) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(i)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if uint32((fG-58)&255) < 246 {
		bt = fE
		goto l
	}
	c5 = fF
	br = fG
	c6 = 1
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((br-58)&255) <= 245 {
		goto cZ
	}
	jg = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(jg))) = uint8(br)
	jh = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = jh + 1
	ji = *(*int32)(unsafe.Add(a, uint32(i)))
	fH = ji
	fI = 0
c0:
	c7 = fH + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = c7
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	c5 = c7
	br = jj
	c6 = fI
	goto cY
cK:
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(cZ)
	i5 = *(*int32)(unsafe.Add(a, uint32(i)))
	fv = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = i5 + fv
	i6 = *(*int32)(unsafe.Add(a, uint32(j)))
	fw = i6 + fv
	*(*int32)(unsafe.Add(a, uint32(j))) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(i)))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	c0 = i7
	fy = fx
	fz = fw
	goto cL
Q:
	bq = c1 - 1
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if fC == 95 {
		bq = bq - 1
		goto c1
	}
	c4 = fC
	goto A
c2:
	if c2 == 0 {
		c4 = az
		goto A
	}
	goto Q
cN:
	if az&255 != 95 {
		goto c2
	}
	if c2 == 0 {
		fA = c1
		fB = 1
		goto cO
	}
	if l == 0 {
		goto Q
	}
	goto y
cX:
	bv = 1
	goto x
R:
	bs = c5 - 1
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	fJ = 1
	if jk == 95 {
		bs = bs - fJ
		goto c3
	}
	bu = fJ
	goto m
c4:
	if l != 0 {
		goto y
	}
	goto R
c5:
	if c6 != 0 {
		goto R
	}
	bv = 1
	goto x
cZ:
	if br&255 != 95 {
		goto c5
	}
	if c6 != 0 {
		goto c4
	}
	fH = c5
	fI = 1
	goto c0
aF:
	m.StepsLeft = b - 1
	jp = Fn3561(m, d)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		s = c8
		t = at
		u = k
		v = au
		w = d
		x = E
		y = av
		z = 4
		goto a
	}
	fL = jp
	goto aG
aH:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	fN = fM
	fO = js
	goto aI
aK:
	switch U&255 - 73 {
	case 0, 1, 32, 33:
	default:
		X = bw
		K = at
		L = k
		Y = U
		Z = d
		aa = E
		ab = V
		goto b
	}
	fP = bw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fP
	ju = *(*int32)(unsafe.Add(a, _consts[38]))
	bx = fP
	by = ju
	goto aL
aM:
	m.StepsLeft = b - 1
	jw = Fn3491(m, by, k, V)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		s = bx
		t = by
		u = k
		v = U
		w = d
		x = E
		y = V
		z = 5
		goto a
	}
	bz = jw
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	W = bx
	aD = bz
	aE = k
	aF = U
	aG = d
	aH = E
	aI = V
	goto c
aQ:
	jA = *(*int32)(unsafe.Add(a, _consts[38]))
	bE = jA
	goto aR
aS:
	fR = 1
	m.StepsLeft = b - 1
	jC = Fn3491(m, bE, k, fR)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == fR {
		s = bA
		t = bE
		u = k
		v = bB
		w = d
		x = bC
		y = bD
		z = 6
		goto a
	}
	bF = jC
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	W = bA
	aD = bF
	aE = k
	aF = bB
	aG = d
	aH = bC
	aI = bD
	goto c
aW:
	m.StepsLeft = b - 1
	jG = Fn3561(m, d)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		s = c9
		t = bG
		u = k
		v = aA
		w = d
		x = bH
		y = bI
		z = 7
		goto a
	}
	bJ = jG
	goto aX
aY:
	jJ = m.G1
	if jJ == 2 {
		goto c6
	}
	bK = k
	aB = bJ
	fS = q
c7:
	jR = m.G1
	if jR == 2 {
		goto c8
	}
	bL = q
c9:
	jY = m.G1
	if jY == 0 {
		goto da
	}
	db = fS
db:
	j0 = m.G1
	fT = 0
	if base.B2i32(j0 == fT)|base.B2i32(bL == fT) != 0 {
		goto dc
	}
	aC = bK
dd:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(bL == 1) != 0 {
		goto de
	}
	dc = aB
df:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(bL == 2) != 0 {
		goto dg
	}
	fV = aC
dh:
	j9 = m.G1
	if j9 == 0 {
		fW = fV
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	kj = m.G1
	if kj == 1 {
		s = bJ
		t = bG
		u = k
		v = aA
		w = d
		x = bH
		y = bI
		z = 8
		goto a
	}
	dh = fW
	goto aZ
c6:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 12
	jN = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = *(*int32)(unsafe.Add(a, uint32(da)))
	jP = *(*int32)(unsafe.Add(a, uint32(da)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(da)+4))
	bK = jO
	aB = jQ
	fS = jP
	goto c7
B:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = df
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dd
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = db
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 12
	fW = 0
	goto S
c8:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	bL = jX
	goto c9
da:
	jZ = *(*int32)(unsafe.Add(a, _consts[38]))
	db = jZ
	goto db
dc:
	m.StepsLeft = b - 1
	j1 = Fn3512(m, bK)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		dd = bK
		de = aB
		df = 0
		goto B
	}
	aC = j1
	goto dd
de:
	m.StepsLeft = b - 1
	j4 = Fn3512(m, aB)
	a = m.M
	b = m.StepsLeft
	fU = 1
	j5 = m.G1
	if j5 == fU {
		dd = aC
		de = aB
		df = fU
		goto B
	}
	dc = j4
	goto df
dg:
	m.StepsLeft = b - 1
	j7 = Fn3513(m, db, aC, dc)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		dd = aC
		de = dc
		df = 2
		goto B
	}
	fV = j7
	goto dh
a0:
	*(*int32)(unsafe.Add(a, uint32(D))) = dh
	if aA != 0 {
		kl = *(*int32)(unsafe.Add(a, uint32(c)+12))
		fX = kl
		goto a1
	}
	bN = 0
	goto n
a2:
	aJ = W
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if base.B2i32(5 <= uint32(fY-9))&base.B2i32(fY != 32) == 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ
	if l == 0 {
		goto dk
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bN = base.B2i32(kn == 0)
	goto n
dj:
	aJ = aJ + 1
	goto di
dk:
	bN = 1
	goto n
a3:
	kp = *(*int32)(unsafe.Add(a, _consts[38]))
	bM = kp
	goto a4
a5:
	fZ = 1
	m.StepsLeft = b - 1
	kr = Fn3491(m, bM, L, fZ)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == fZ {
		s = bM
		t = K
		u = L
		v = Y
		w = Z
		x = aa
		y = ab
		z = 9
		goto a
	}
	f0 = kr
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(D))) = f0
	goto a8
a9:
	di = c + 4
	kv = *(*int32)(unsafe.Add(a, uint32(di)))
	if kv == 0 {
		goto T
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(di)))
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(di))) = f2
	if f1 == f2 {
		goto T
	}
	f3 = f1 + 4
	kw = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int64)(unsafe.Add(a, uint32(f3))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, kw)
	a = m.M
	b = m.StepsLeft
T:
	m.G0 = c + 16
	m.StepsLeft = b
	return bN
}
func Fn3922(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c5, c6, c7, c8, c9, y, da, db, dc, dd, de, df, dg, dh, di int32
	var d, c, ch, B, C, D, t, ci, u, dj, dk, dl, dm, dn, do, dp int32
	var h, dq, dr, aF, e, ds, cj, dt, du, aY, dv, E, dw, dx, ck, cl int32
	var F, aG, aZ, dy, P, cm, a0, a1, a2, dz, cn, dA, dB, co, Q, dC int32
	var J, dD, R, dE, dF, cp, cq, aH, a3, g, aI, G, dG, S, cr, a4 int32
	var a5, a6, dH, dI, dJ, cs, T, dK, a7, ct, dL, cu, dM, aJ, f, U int32
	var dN, dO, dP, V, dQ, dR, cv, cw, a8, W, X, dS, Y, cx, a9, ba int32
	var bb, dT, dU, dV, cy, bc, dW, dX, bd, dY, dZ, cz, cA, be, aK, H int32
	var I, d0, aL, bf, bg, d1, d2, d3, cB, d4, cC, d5, cD, d6, aM, Z int32
	var d7, d8, d9, aa, ea, eb, cE, cF, bh, ab, ac, ec, ad, cG, bi, bj int32
	var bk, ed, ee, ef, cH, bl, eg, eh, bm, ei, ej, cI, cJ, bn, v, w int32
	var x, ek, aN, bo, bp, el, em, en, cK, eo, ep, cL, eq, aO, er, es int32
	var et, ae, eu, ev, cM, cN, bq, K, af, ew, aP, br, bs, ex, ey, ez int32
	var bt, eA, eB, bu, eC, eD, cO, cP, ag, bv, aQ, aR, eE, aS, bw, bx int32
	var eF, eG, eH, cQ, eI, eJ, cR, by, eK, cS, cT, cU, cV, ah, ai, aj int32
	var ak, al, am, an, L, ao, eL, N, ap, aq, ar, as, at, au, av, aw int32
	var eM, eN, eO, ax, O, ay, az, aA, aB, aC, aD, aE, eP, eQ, eR, aT int32
	var bz, bA, bB, bC, bD, bE, bF, bG, eS, eT, eU, bH, aU, bI, bJ, bK int32
	var bL, bM, bN, bO, eV, eW, eX, aV, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, eY, eZ, e0, bY, aW, bZ, b0, b1, b2, b3, b4, b5, b6, e1, e2 int32
	var e3, aX, b7, b8, b9, ca, cb, cc, cd, ce, cf, e4, e5, e6, cW, cg int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, e7, e8, e9, i, j, k, l, n int32
	var o, p, q, r, s, fa, fb, fc, fd, fe, ff, z, fg, fh, fi int32
	A = 0
	c5 = m.G1
	if c5 == 2 {
		goto e
	}
	d = l0
	c = l1
	ch = A
	B = A
	C = A
	D = A
	t = A
	ci = A
	u = A
f:
	dj = m.G1
	if dj == 2 {
		goto g
	}
	h = A
h:
	dq = m.G1
	if dq == 0 {
		goto i
	}
	aF = ch
	e = ci
j:
	ds = m.G1
	cj = 0
	if base.B2i32(ds == cj)|base.B2i32(h == cj) != 0 {
		goto k
	}
	aY = aF
l:
	dv = m.G1
	if dv != 0 {
		goto m
	}
	E = base.B2i32(aY&-3 == 0)
n:
	dw = m.G1
	if dw == 0 {
		goto o
	}
	F = E
	aG = B
	aZ = C
p:
	dy = m.G1
	if dy == 0 {
		goto q
	}
	a1 = aZ
	a2 = D
r:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	dB = m.G1
	if dB == 0 {
		goto u
	}
	co = a1
	Q = a2
v:
	dC = m.G1
	if dC == 0 {
		goto w
	}
	aH = F
	a3 = aG
	g = co
	aI = Q
	G = t
x:
	dG = m.G1
	if dG == 0 {
		goto y
	}
	a5 = a3
	a6 = u
z:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	dJ = m.G1
	if dJ == 0 {
		goto C
	}
	cs = a5
	T = a6
D:
	dK = m.G1
	if dK == 0 {
		goto E
	}
	aJ = aH
	f = cs
	U = aI
F:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	V = aJ
H:
	dQ = m.G1
	if dQ == 0 {
		goto I
	}
	a8 = V
	W = U
	X = G
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	ba = a8
	bb = T
L:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	dV = m.G1
	if dV == 0 {
		goto O
	}
	cy = ba
	bc = bb
P:
	dW = m.G1
	if dW == 0 {
		goto Q
	}
	be = cy
	aK = W
	H = X
	I = bc
R:
	d0 = m.G1
	if d0 == 0 {
		goto S
	}
	bg = be
T:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
V:
	d3 = m.G1
	if d3 == 0 {
		goto W
	}
	cB = bg
X:
	d4 = m.G1
	if d4 == 0 {
		goto Y
	}
	aM = cB
	Z = aK
Z:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
	aa = aM
ab:
	ea = m.G1
	if ea == 0 {
		goto ac
	}
	bh = aa
	ab = Z
	ac = H
ad:
	ec = m.G1
	if ec == 0 {
		goto ae
	}
	bj = bh
	bk = I
af:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(h == 7) != 0 {
		goto ag
	}
ah:
	ef = m.G1
	if ef == 0 {
		goto ai
	}
	cH = bj
	bl = bk
aj:
	eg = m.G1
	if eg == 0 {
		goto ak
	}
	bn = cH
	v = ab
	w = ac
	x = bl
al:
	ek = m.G1
	if ek == 0 {
		goto am
	}
	bp = bn
an:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(h == 8) != 0 {
		goto ao
	}
ap:
	en = m.G1
	if en == 0 {
		goto aq
	}
	cK = bp
ar:
	eo = m.G1
	if eo == 0 {
		goto as
	}
	aO = cK
at:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(h == 9) != 0 {
		goto au
	}
	ae = aO
av:
	eu = m.G1
	if eu == 0 {
		goto aw
	}
	bq = d
	K = ae
	af = e
ax:
	ew = m.G1
	if ew == 0 {
		goto ay
	}
	bs = bq
az:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(h == 10) != 0 {
		goto aA
	}
aB:
	ez = m.G1
	if ez == 0 {
		goto aC
	}
	bt = bs
aD:
	eA = m.G1
	if eA == 0 {
		goto aE
	}
	ag = bt
	bv = c
	aQ = g
	aR = af
aF:
	eE = m.G1
	if eE == 0 {
		goto aG
	}
	bx = bv
aH:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(h == 11) != 0 {
		goto aI
	}
aJ:
	eH = m.G1
	if eH == 0 {
		goto aK
	}
	cQ = bx
aL:
	eI = m.G1
	if eI == 0 {
		goto aM
	}
	cT = ag
	cU = cQ
	cV = aR
aN:
	ah = cT
	ai = cU
	aj = K
	ak = f
	al = aQ
	am = v
	an = w
	L = cV
	ao = x
b:
	eL = m.G1
	if eL == 0 {
		goto aO
	}
	N = ah
	ap = ai
	aq = aj
	ar = ak
	as = al
	at = am
	au = an
	av = L
	aw = ao
c:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(h == 12) != 0 {
		goto aP
	}
aQ:
	eO = m.G1
	if eO == 0 {
		goto aR
	}
	ax = N
	O = ap
	ay = aq
	az = ar
	aA = as
	aB = at
	aC = au
	aD = av
	aE = aw
d:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(h == 13) != 0 {
		goto aS
	}
aT:
	eR = m.G1
	if eR == 0 {
		goto aU
	}
	aT = ax
	bz = O
	bA = ay
	bB = az
	bC = aA
	bD = aB
	bE = aC
	bF = aD
	bG = aE
aV:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(h == 14) != 0 {
		goto aW
	}
aX:
	eU = m.G1
	if eU == 0 {
		goto aY
	}
	bH = aT
	aU = bz
	bI = bA
	bJ = bB
	bK = bC
	bL = bD
	bM = bE
	bN = bF
	bO = bG
aZ:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(h == 15) != 0 {
		goto a0
	}
a1:
	eX = m.G1
	if eX == 0 {
		goto a2
	}
	aV = bH
	bP = aU
	bQ = bI
	bR = h
	bS = bJ
	bT = bK
	bU = bL
	bV = bM
	bW = bN
	bX = bO
a3:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(bR == 16) != 0 {
		goto a4
	}
a5:
	e0 = m.G1
	if e0 == 0 {
		goto a6
	}
	bY = aV
	aW = bP
	bZ = bQ
	b0 = bR
	b1 = bS
	b2 = bT
	b3 = bU
	b4 = bV
	b5 = bW
	b6 = bX
a7:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(b0 == 17) != 0 {
		goto a8
	}
a9:
	e3 = m.G1
	if e3 == 0 {
		goto ba
	}
	aX = bY
	b7 = aW
	b8 = bZ
	b9 = b0
	ca = b1
	cb = b2
	cc = b3
	cd = b4
	ce = b5
	cf = b6
bb:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(b9 == 18) != 0 {
		goto bc
	}
bd:
	e6 = m.G1
	if e6 == 0 {
		goto be
	}
	cW = aX
	cg = b7
	cX = b8
	cY = b9
	cZ = ca
	c0 = cb
	c1 = cc
	c2 = cd
	c3 = ce
	c4 = cf
bf:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(cY == 19) != 0 {
		goto bg
	}
bh:
	e9 = m.G1
	if e9 == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 36
	c9 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(y)))
	db = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(y)+16))
	de = *(*int32)(unsafe.Add(a, uint32(y)+20))
	df = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(y)+32))
	di = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = da
	c = di
	ch = db
	B = dc
	C = dd
	D = de
	t = df
	ci = dg
	u = dh
	goto f
a:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = s
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = r
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 36
	m.StepsLeft = b
	return 0
g:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	h = dp
	goto h
i:
	dr = *(*int32)(unsafe.Add(a, _consts[39]))
	aF = dr
	e = 0
	goto j
k:
	m.StepsLeft = b - 1
	dt = Fn6075(m, c, aF)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		i = d
		j = c
		k = aF
		l = B
		n = C
		o = D
		p = t
		q = e
		r = u
		s = 0
		goto a
	}
	aY = dt
	goto l
m:
	E = aY
	goto n
o:
	if E != 0 {
		ah = d
		ai = c
		aj = E
		ak = B
		al = C
		am = D
		an = t
		L = e
		ao = u
		goto b
	}
	if d == 0 {
		N = d
		ap = c
		aq = E
		ar = B
		as = C
		at = D
		au = t
		av = e
		aw = u
		goto c
	}
	if d&3 != 0 {
		N = d
		ap = c
		aq = E
		ar = B
		as = C
		at = D
		au = t
		av = e
		aw = u
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if dx&31 != 12 {
		N = d
		ap = c
		aq = E
		ar = B
		as = C
		at = D
		au = t
		av = e
		aw = u
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cl = ck & -2
	F = ck
	aG = cl
	aZ = cl
	goto p
q:
	P = aZ
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = base.B2i32(P == 17966032)
	if P == 17966032 {
		co = P
		Q = cm
		goto v
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if a0 != 0 {
		P = a0
		goto bj
	}
	a1 = a0
	a2 = cm
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, aG, 17966032)
	a = m.M
	b = m.StepsLeft
	cn = 1
	dA = m.G1
	if dA == cn {
		i = d
		j = c
		k = F
		l = aG
		n = a1
		o = a2
		p = t
		q = e
		r = u
		s = cn
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	J = d + 20
	if F&1 == 0 {
		goto bk
	}
	R = J
bl:
	if c == 0 {
		ax = d
		O = c
		ay = F
		az = R
		aA = J
		aB = Q
		aC = t
		aD = e
		aE = u
		goto d
	}
	if c&3 != 0 {
		ax = d
		O = c
		ay = F
		az = R
		aA = J
		aB = Q
		aC = t
		aD = e
		aE = u
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if dE&31 != 12 {
		ax = d
		O = c
		ay = F
		az = R
		aA = J
		aB = Q
		aC = t
		aD = e
		aE = u
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(R+48)))
	cp = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cq = cp & -2
	aH = cq
	a3 = cq
	g = J
	aI = cp
	G = dF
	goto x
bk:
	dD = *(*int32)(unsafe.Add(a, uint32(J)))
	R = dD
	goto bl
y:
	S = a3
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = base.B2i32(S == 17966032)
	if S == 17966032 {
		cs = S
		T = cr
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if a4 != 0 {
		S = a4
		goto bm
	}
	a5 = a4
	a6 = cr
	goto z
A:
	m.StepsLeft = b - 1
	Fn4019(m, aH, 17966032)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		i = d
		j = c
		k = aH
		l = a5
		n = g
		o = aI
		p = G
		q = e
		r = a6
		s = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a7 = c + 20
	ct = aI & 1
	if ct != 0 {
		goto bn
	}
	dL = *(*int32)(unsafe.Add(a, uint32(a7)))
	cu = dL
bo:
	dM = *(*int32)(unsafe.Add(a, uint32(cu+48)))
	aJ = dM
	f = a7
	U = ct
	goto F
bn:
	cu = a7
	goto bo
G:
	m.StepsLeft = b - 1
	dO = Fn3123(m, G, aJ)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		i = d
		j = c
		k = aJ
		l = f
		n = g
		o = U
		p = G
		q = e
		r = T
		s = 3
		goto a
	}
	V = dO
	goto H
I:
	if V == 0 {
		ah = d
		ai = c
		aj = V
		ak = f
		al = g
		am = U
		an = G
		L = e
		ao = T
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if dR&31 != 12 {
		aT = d
		bz = c
		bA = V
		bB = f
		bC = g
		bD = U
		bE = G
		bF = e
		bG = T
		goto aV
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cw = cv & -2
	a8 = cw
	W = cw
	X = cv
	goto J
K:
	Y = a8
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = base.B2i32(Y == 17966032)
	if Y == 17966032 {
		cy = Y
		bc = cx
		goto P
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if a9 != 0 {
		Y = a9
		goto bp
	}
	ba = a9
	bb = cx
	goto L
M:
	m.StepsLeft = b - 1
	Fn4019(m, W, 17966032)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		i = d
		j = c
		k = ba
		l = f
		n = g
		o = W
		p = X
		q = e
		r = bb
		s = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if X&1 == 0 {
		goto bq
	}
	bd = g
br:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if dY&31 != 12 {
		bH = d
		aU = c
		bI = bd
		bJ = f
		bK = g
		bL = W
		bM = X
		bN = e
		bO = bc
		goto aZ
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bd+52)))
	cz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cA = cz & -2
	be = cA
	aK = cz
	H = dZ
	I = cA
	goto R
bq:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = dX
	goto br
S:
	aL = be
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 17966032 {
		cB = aL
		goto X
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aL+52)))
	if bf != 0 {
		aL = bf
		goto bs
	}
	bg = bf
	goto T
U:
	m.StepsLeft = b - 1
	Fn4019(m, I, 17966032)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		i = d
		j = c
		k = bg
		l = f
		n = g
		o = aK
		p = H
		q = e
		r = I
		s = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cC = aK & 1
	if cC != 0 {
		goto bt
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	cD = d5
bu:
	d6 = *(*int32)(unsafe.Add(a, uint32(cD+52)))
	aM = d6
	Z = cC
	goto Z
bt:
	cD = f
	goto bu
aa:
	m.StepsLeft = b - 1
	d8 = Fn3123(m, H, aM)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		i = d
		j = c
		k = aM
		l = f
		n = g
		o = Z
		p = H
		q = e
		r = I
		s = 6
		goto a
	}
	aa = d8
	goto ab
ac:
	if aa == 0 {
		ah = d
		ai = c
		aj = aa
		ak = f
		al = g
		am = Z
		an = H
		L = e
		ao = I
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	if eb&31 != 12 {
		aV = d
		bP = c
		bQ = aa
		bR = h
		bS = f
		bT = g
		bU = Z
		bV = H
		bW = e
		bX = I
		goto a3
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cF = cE & -2
	bh = cF
	ab = cF
	ac = cE
	goto ad
ae:
	ad = bh
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = base.B2i32(ad == 17966032)
	if ad == 17966032 {
		cH = ad
		bl = cG
		goto aj
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if bi != 0 {
		ad = bi
		goto bv
	}
	bj = bi
	bk = cG
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4019(m, ab, 17966032)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		i = d
		j = c
		k = bj
		l = f
		n = g
		o = ab
		p = ac
		q = e
		r = bk
		s = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if ac&1 == 0 {
		goto bw
	}
	bm = g
bx:
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if ei&31 != 12 {
		bY = d
		aW = c
		bZ = bm
		b0 = h
		b1 = f
		b2 = g
		b3 = ab
		b4 = ac
		b5 = e
		b6 = bl
		goto a7
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bm+56)))
	cI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cJ = cI & -2
	bn = cJ
	v = cI
	w = ej
	x = cJ
	goto al
bw:
	eh = *(*int32)(unsafe.Add(a, uint32(g)))
	bm = eh
	goto bx
am:
	aN = bn
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 17966032 {
		cK = aN
		goto ar
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aN+52)))
	if bo != 0 {
		aN = bo
		goto by
	}
	bp = bo
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4019(m, x, 17966032)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		i = d
		j = c
		k = bp
		l = f
		n = g
		o = v
		p = w
		q = e
		r = x
		s = 8
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if v&1 != 0 {
		goto bz
	}
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	cL = ep
bA:
	eq = *(*int32)(unsafe.Add(a, uint32(cL+56)))
	aO = eq
	goto at
bz:
	cL = f
	goto bA
au:
	m.StepsLeft = b - 1
	es = Fn3123(m, w, aO)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		i = d
		j = c
		k = aO
		l = f
		n = g
		o = v
		p = w
		q = e
		r = x
		s = 9
		goto a
	}
	ae = es
	goto av
aw:
	if ae == 0 {
		ah = d
		ai = c
		aj = ae
		ak = f
		al = g
		am = v
		an = w
		L = e
		ao = x
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d)))
	if ev&31 != 12 {
		aX = d
		b7 = c
		b8 = ae
		b9 = h
		ca = f
		cb = g
		cc = v
		cd = w
		ce = e
		cf = x
		goto bb
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cN = cM & -2
	bq = cN
	K = cN
	af = cM
	goto ax
ay:
	aP = bq
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 17966032 {
		bt = aP
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(aP+52)))
	if br != 0 {
		aP = br
		goto bB
	}
	bs = br
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4019(m, K, 17966032)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		i = bs
		j = c
		k = K
		l = f
		n = g
		o = v
		p = w
		q = af
		r = x
		s = 10
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if af&1 == 0 {
		goto bC
	}
	bu = g
bD:
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if eC&31 != 12 {
		cW = bt
		cg = c
		cX = K
		cY = h
		cZ = f
		c0 = bu
		c1 = v
		c2 = w
		c3 = af
		c4 = x
		goto bf
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bu+60))))
	cO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cP = cO & -2
	ag = eD
	bv = cP
	aQ = cO
	aR = cP
	goto aF
bC:
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	bu = eB
	goto bD
aG:
	aS = bv
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS == 17966032 {
		cQ = aS
		goto aL
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aS+52)))
	if bw != 0 {
		aS = bw
		goto bE
	}
	bx = bw
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4019(m, aR, 17966032)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		i = ag
		j = bx
		k = K
		l = f
		n = aQ
		o = v
		p = w
		q = aR
		r = x
		s = 11
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	if aQ&1 != 0 {
		goto bF
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	cR = eJ
bG:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cR+60))))
	eK = base.B2i32(by == ag&255)
	if by == ag&255 {
		goto bH
	}
	cS = 0
bI:
	cT = eK
	cU = by
	cV = cS
	goto aN
bF:
	cR = f
	goto bG
bH:
	cS = 6
	goto bI
aO:
	m.StepsLeft = b
	return L
aP:
	m.StepsLeft = b - 1
	Fn4020(m, N, 16823649)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		i = N
		j = ap
		k = aq
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = aw
		s = 12
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	m.StepsLeft = b - 1
	Fn4020(m, O, 16823649)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		i = ax
		j = O
		k = ay
		l = az
		n = aA
		o = aB
		p = aC
		q = aD
		r = aE
		s = 13
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	m.StepsLeft = b - 1
	Fn4020(m, aT, 16823649)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		i = aT
		j = bz
		k = bA
		l = bB
		n = bC
		o = bD
		p = bE
		q = bF
		r = bG
		s = 14
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.StepsLeft = b - 1
	Fn4020(m, aU, 16823649)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		i = bH
		j = aU
		k = bI
		l = bJ
		n = bK
		o = bL
		p = bM
		q = bN
		r = bO
		s = 15
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	m.StepsLeft = b - 1
	Fn4020(m, aV, 16823649)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		i = aV
		j = bP
		k = bQ
		l = bS
		n = bT
		o = bU
		p = bV
		q = bW
		r = bX
		s = 16
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	m.StepsLeft = b - 1
	Fn4020(m, aW, 16823649)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		i = bY
		j = aW
		k = bZ
		l = b1
		n = b2
		o = b3
		p = b4
		q = b5
		r = b6
		s = 17
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	m.StepsLeft = b - 1
	Fn4020(m, aX, 16823649)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		i = aX
		j = b7
		k = b8
		l = ca
		n = cb
		o = cc
		p = cd
		q = ce
		r = cf
		s = 18
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.StepsLeft = b - 1
	Fn4020(m, cg, 16823649)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		i = cW
		j = cg
		k = cX
		l = cZ
		n = c0
		o = c1
		p = c2
		q = c3
		r = c4
		s = 19
		goto a
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, f6, f7, f8, f9, ga, D, gb, gc, gd, ge, gf, gg, gh, gi, gj int32
	var gk, gl, N, z, dO, cu, dP, y, U, u, v, e, f, gm, gn, gp int32
	var gq, gr, gs, gt, d, gu, gv, a4, a5, c, gw, cv, cw, I, gx, dQ int32
	var gy, gz, ax, gA, dR, gB, dS, gC, gD, cx, gE, a6, gF, cy, gG, gH int32
	var gI, gJ, gK, ay, gL, gM, gN, gO, gP, a7, cz, cA, cB, cC, gQ, gR int32
	var gS, gT, gU, gV, gW, gX, dT, dU, gY, gZ, dV, g0, g1, g2, g3, g4 int32
	var g5, g6, az, g7, g8, g9, dW, dX, ha, cD, hb, a8, hc, cE, hd, he int32
	var hf, hg, hh, dY, hi, hj, a9, dZ, hk, hl, hm, hn, ho, hp, hq, d0 int32
	var hr, d1, V, d2, hs, ht, hu, d3, hv, hw, cF, hx, d4, hy, hz, hA int32
	var hB, hC, hD, hE, d5, hF, hG, hH, d6, hI, d7, hJ, hK, d8, cG, ba int32
	var hL, bb, hM, hN, hO, hP, hQ, bc, hR, hS, hT, hU, A, d9, ea, aA int32
	var hV, hW, hX, hY, hZ, h0, h1, ad, h2, h3, eb, ec, bd, cH, h4, ed int32
	var cI, h5, ee, h6, h7, J, h8, be, h9, bf, ef, eg, aB, cJ, ia, ib int32
	var eh, ic, aC, id, ie, ig, bg, bh, ih, ii, ij, ei, W, ae, af, ag int32
	var ik, il, im, bi, in, io, ip, ej, iq, aD, aE, aF, aG, aH, ir, is int32
	var it, iu, iv, iw, bj, ix, iy, iz, ek, iA, X, iB, el, iC, iD, em int32
	var en, bk, B, bl, iE, iF, bm, iG, bn, iH, iI, iJ, iK, iL, cK, iM int32
	var iN, iO, aI, eo, ep, iP, iQ, iR, iS, iT, iU, iV, aJ, iW, iX, eq int32
	var er, Y, es, aK, iY, iZ, i0, et, i1, i2, cL, i3, bo, i4, aL, i5 int32
	var i6, eu, i7, bp, i8, ev, i9, bq, ja, jb, jc, cM, jd, cN, je, jf int32
	var jg, br, bs, bt, jh, ji, jj, jk, jl, jm, cO, jn, jo, jp, ew, jq int32
	var ah, jr, cP, ex, ey, cQ, ai, js, ez, jt, ju, jv, jw, jx, eA, jy int32
	var jz, bu, cR, jA, jB, jC, jD, jE, jF, jG, eB, jH, jI, jJ, eC, eD int32
	var cS, eE, eF, cT, jK, eG, jL, jM, eH, jN, jO, jP, jQ, jR, jS, jT int32
	var jU, eI, jV, jW, jX, eJ, jY, aj, jZ, eK, j0, j1, cU, eL, eM, eN int32
	var eO, eP, j2, j3, eQ, eR, bv, ak, g, j4, bw, j5, j6, aM, j7, cV int32
	var j8, j9, ka, kb, kc, bx, kd, ke, kf, kg, aN, by, cW, bz, kh, ki int32
	var kj, kk, kl, km, kn, bA, ko, eS, kp, kq, bB, kr, ks, eT, kt, cX int32
	var ku, kv, kw, eU, kx, cY, cZ, c0, ky, kz, kA, kB, kC, kD, bC, kE int32
	var kF, kG, eV, kH, bD, kI, eW, eX, eY, kJ, eZ, kK, e0, e1, bE, bF int32
	var bG, kL, e2, kM, kN, kO, e3, bH, kP, e4, e5, kQ, kR, c1, e6, e7 int32
	var c2, aO, kS, kT, e8, c3, kU, c4, c5, kV, bI, kW, kX, kY, kZ, k0 int32
	var bJ, k1, k2, k3, k4, bK, c6, c7, e9, k5, k6, k7, k8, k9, la, lb int32
	var fa, lc, ld, le, c8, c9, lf, fb, lg, lh, fc, li, lj, lk, ll, lm int32
	var ln, lo, bL, lp, lq, lr, fd, ls, da, lt, fe, w, lu, lv, ff, bM int32
	var bN, al, lw, lx, ly, x, lz, db, fg, fh, lA, E, fi, lB, lC, fj int32
	var bO, F, lD, lE, Z, bP, am, lF, lG, lH, K, lI, lJ, O, P, lK int32
	var lL, lM, dc, lN, S, lO, lP, lQ, aP, aa, fk, fl, an, fm, bQ, lR int32
	var bR, lS, lT, lU, dd, lV, de, lW, bS, fn, fo, df, bT, lX, G, dg int32
	var C, Q, lY, fp, T, bU, lZ, l3, l4, aQ, l5, fq, fr, dh, ao, di int32
	var aR, fs, dj, ft, fu, bV, bW, fv, fw, l6, dk, fx, ap, ab, aq, ar int32
	var as, l7, fy, bX, bY, bZ, b0, b1, b2, b3, b4, l8, l9, fz, fA, fB int32
	var fC, fD, fE, fF, fG, fH, ma, fI, mb, fJ, fK, aS, b5, b6, b7, b8 int32
	var b9, ca, mc, dl, md, cb, me, at, mf, mg, mh, mi, mj, au, mk, ml int32
	var mm, mn, mo, mp, ac, fL, fM, fN, cc, dm, mq, mr, ms, mt, mu, mv int32
	var mw, aT, mx, my, dn, mz, fO, cd, ce, do, mA, fP, mB, mC, R, mD int32
	var fQ, dp, mE, mF, fR, mG, aU, mH, mI, mJ, fS, fT, cf, fU, fV, mK int32
	var mL, mM, fW, dq, mN, mO, mP, mQ, mR, cg, ch, ci, cj, mS, mT, mU int32
	var mV, mW, mX, av, mY, mZ, m0, fX, m1, dr, m2, ck, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, m3, fY, m4, m5, cl, cm, dB, aw, aV, aW, aX int32
	var aY, aZ, a0, m6, m7, m8, a1, a2, m9, na, nb, cn, nc, nd, ne, nf int32
	var co, dC, cp, a3, cq, dD, dE, dF, dG, dH, dI, ng, fZ, nh, ni, nj int32
	var nk, nl, cr, nm, nn, no, np, cs, dJ, dK, f0, nq, nr, ns, nt, nu int32
	var nv, nw, f1, nx, ny, dL, nz, f2, nA, nB, f3, nC, nD, nE, nF, nG int32
	var nH, nI, ct, nJ, nK, nL, f4, nM, f5, dM, dN, nN, h, i, j, k int32
	var l, n, o, p, q, r, s, t, nO, nP, nQ, nR, nS, nT, H, nU int32
	var nV, nW int32
	L = 0
	f6 = m.G1
	if f6 == 2 {
		goto A
	}
	N = l0
	z = l1
	dO = l2
	cu = L
	dP = L
	y = L
	U = L
	u = L
	v = L
	e = L
	f = L
B:
	gm = m.G1
	if gm == 2 {
		goto C
	}
	d = L
D:
	gu = m.G1
	if gu == 0 {
		goto E
	}
	a5 = dO
	c = dP
F:
	gw = m.G1
	if gw == 0 {
		goto G
	}
	cw = a5
	I = cu
H:
	gx = m.G1
	if gx == 0 {
		goto I
	}
	ax = cw
J:
	gA = m.G1
	if ax != 0 {
		goto K
	}
	dR = 1
L:
	if dR != 0 {
		goto M
	}
	a6 = ax
N:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(d == 1) != 0 {
		goto O
	}
	cD = a6
P:
	hb = m.G1
	if hb == 0 {
		goto Q
	}
	a8 = cD
R:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(d == 2) != 0 {
		goto S
	}
	d7 = a8
T:
	hJ = m.G1
	if hJ == 0 {
		goto U
	}
	d8 = I
V:
	cG = d7
	ba = d8
W:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(d == 3) != 0 {
		goto X
	}
	X = ba
Y:
	iB = m.G1
	if iB == 0 {
		goto Z
	}
	bk = N
	B = cG
	bl = U
aa:
	iE = m.G1
	if iE == 0 {
		goto ab
	}
	bm = bk
ac:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(d == 4) != 0 {
		goto ad
	}
	ah = bl
ae:
	jr = m.G1
	if jr == 0 {
		goto af
	}
	cQ = bm
	ai = X
ag:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(d == 5) != 0 {
		goto ah
	}
	aj = cQ
ai:
	jZ = m.G1
	if jZ == 0 {
		goto aj
	}
	eL = z
ak:
	eM = aj
	eN = eL
	eO = ai
	eP = ah
al:
	j2 = m.G1
	if j2 == 0 {
		goto am
	}
	eQ = eO
an:
	eR = eM
	bv = eN
	ak = eQ
	g = eP
ao:
	j4 = m.G1
	if j4 != 0 {
		goto ap
	}
	bw = base.B2i32(ak == 2)
aq:
	j5 = m.G1
	if j5 == 0 {
		goto ar
	}
	aM = bw
as:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(d == 6) != 0 {
		goto at
	}
	bD = ak
au:
	kI = m.G1
	if bD != 0 {
		goto av
	}
	eW = 1
aw:
	if eW == 0 {
		e7 = aM
		c2 = bv
		aO = bD
		goto ax
	}
	eX = aM
	eY = bD
ay:
	kJ = m.G1
	if kJ == 0 {
		goto az
	}
	bE = eX
	bF = bv
	bG = eY
aA:
	kL = m.G1
	if bF != 0 {
		goto aB
	}
	e2 = 1
aC:
	if e2 != 0 {
		goto aD
	}
	bH = bG
aE:
	kP = m.G1
	if kP == 0 {
		goto aF
	}
	e6 = bH
aG:
	e7 = bE
	c2 = bF
	aO = e6
ax:
	kS = m.G1
	if kS == 0 {
		goto aH
	}
	c3 = e7
aI:
	kU = m.G1
	if kU|c3 == 0 {
		goto aJ
	}
	c5 = c3
aK:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(d == 8) != 0 {
		goto aL
	}
	da = aO
aM:
	lt = m.G1
	if lt == 0 {
		dM = da
		dN = c
		goto j
	}
	fe = c5
	w = da
aN:
	lu = m.G1
	if lu == 0 {
		goto aO
	}
	bM = fe
	bN = c2
	al = y
aP:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(d == 9) != 0 {
		goto aQ
	}
	x = bM
aR:
	lz = m.G1
	if lz == 0 {
		goto aS
	}
	E = bN
	fi = B
aT:
	lB = m.G1
	if lB == 0 {
		goto aU
	}
	bO = fi
	F = al
aV:
	lD = m.G1
	if lD == 0 {
		goto aW
	}
	Z = bO
	bP = u
	am = v
aX:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(d == 10) != 0 {
		goto aY
	}
	K = bP
aZ:
	lI = m.G1
	if lI == 0 {
		goto a0
	}
	O = e
	P = f
a1:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(d == 11) != 0 {
		goto a2
	}
	dc = am
a3:
	lN = m.G1
	if lN != 0 {
		goto a4
	}
	S = base.B2i32(dc != 42)
a5:
	lO = m.G1
	if lO == 0 {
		goto a6
	}
	aa = E
	fk = Z
	fl = g
a7:
	an = fk
	fm = F
	bQ = fl
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lR = m.G1
	if lR != 0 {
		goto a9
	}
	bR = c + 28
ba:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(d == 12) != 0 {
		goto bb
	}
	dd = bR
bc:
	lV = m.G1
	if lV == 0 {
		goto bd
	}
	fo = an
	df = dd
	bT = bQ
be:
	lX = m.G1
	if lX == 0 {
		goto bf
	}
	G = aa
	dg = fo
	C = df
	Q = bT
k:
	lY = m.G1
	if lY == 0 {
		goto bg
	}
	T = dg
	bU = K
bh:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(d == 13) != 0 {
		goto bi
	}
	aQ = bU
bj:
	l5 = m.G1
	if l5 == 0 {
		goto bk
	}
	fx = T
bl:
	ap = G
	ab = fx
	aq = C
	ar = Q
	as = aQ
c:
	l7 = m.G1
	if ab != 0 {
		goto bm
	}
	fy = 1
bn:
	if fy == 0 {
		fA = ap
		fB = ab
		fC = aq
		fD = ar
		fE = as
		fF = S
		fG = O
		fH = P
		goto bo
	}
	bX = ap
	bY = ab
	bZ = aq
	b0 = ar
	b1 = as
	b2 = S
	b3 = O
	b4 = P
g:
	l8 = m.G1
	if l8 == 0 {
		goto bp
	}
	fz = bY
bq:
	fA = bX
	fB = fz
	fC = bZ
	fD = b0
	fE = b1
	fF = b2
	fG = b3
	fH = b4
bo:
	ma = m.G1
	if ma == 0 {
		goto br
	}
	fJ = fA
bs:
	fK = fJ
	aS = fB
	b5 = fC
	b6 = fD
	b7 = fE
	b8 = fF
	b9 = fG
	ca = fH
bt:
	mc = m.G1
	if mc == 0 {
		goto bu
	}
	cb = fK
bv:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(d == 14) != 0 {
		goto bw
	}
	dr = w
bx:
	m2 = m.G1
	if m2 == 0 {
		dM = dr
		dN = c
		goto j
	}
	ck = x
	ds = cb
	dt = aS
	du = dr
	dv = b5
	dw = b6
	dx = b7
	dy = b8
	dz = b9
	dA = ca
by:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(d == 15) != 0 {
		goto bz
	}
bA:
	m5 = m.G1
	if m5 == 0 {
		goto bB
	}
	cl = ck
	cm = ds
	dB = dt
	aw = du
	aV = dv
	aW = dw
	aX = dx
	aY = dy
	aZ = dz
	a0 = dA
l:
	m6 = m.G1
	if m6 == 0 {
		goto bC
	}
	a1 = cl
	a2 = dB
bD:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(d == 16) != 0 {
		goto bE
	}
	cn = cm
bF:
	nc = m.G1
	if nc == 0 {
		goto bG
	}
bH:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(d == 17) != 0 {
		goto bI
	}
bJ:
	nf = m.G1
	if nf == 0 {
		goto bK
	}
	co = a1
	dC = cn
	cp = a2
	a3 = aw
	cq = c
	dD = aV
	dE = aW
	dF = aX
	dG = aY
	dH = aZ
	dI = a0
m:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(d == 18) != 0 {
		goto bL
	}
	f5 = a3
bM:
	dM = f5
	dN = cq
j:
	nN = m.G1
	if nN == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 44
	ga = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(D)))
	gc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gg = *(*int32)(unsafe.Add(a, uint32(D)+24))
	gh = *(*int32)(unsafe.Add(a, uint32(D)+28))
	gi = *(*int32)(unsafe.Add(a, uint32(D)+32))
	gj = *(*int32)(unsafe.Add(a, uint32(D)+36))
	gk = *(*int32)(unsafe.Add(a, uint32(D)+40))
	gl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	N = gb
	z = gl
	dO = gc
	cu = ge
	dP = gd
	y = gf
	U = gg
	u = gh
	v = gi
	e = gj
	f = gk
	goto B
a:
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = t
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS + 4
	nT = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = s
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 44
	m.StepsLeft = b
	return 0
C:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	d = gt
	goto D
E:
	gv = m.G0
	a4 = gv - 32
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = 0
	a5 = base.B2i32(uint32(N-3) <= 4294967293)
	c = a4
	goto F
G:
	if a5 != 0 {
		ck = N
		ds = z
		dt = a5
		du = cu
		dv = y
		dw = U
		dx = u
		dy = v
		dz = e
		dA = f
		goto by
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cv
	cw = base.B2i32(cv == 0)
	I = cv
	goto H
I:
	if cw != 0 {
		goto n
	}
	if I&3 != 0 {
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	gy = base.B2i32(dQ&31 == 5)
	if dQ&31 == 5 {
		cG = gy
		ba = I
		goto W
	}
n:
	gz = *(*int32)(unsafe.Add(a, _consts[40]))
	ax = gz
	goto J
K:
	dR = gA
	goto L
M:
	gB = m.G1
	dS = 0
	if base.B2i32(gB == dS)|base.B2i32(d == dS) != 0 {
		goto bO
	}
	cx = ax
bP:
	gE = m.G1
	if gE == 0 {
		goto bQ
	}
bR:
	a6 = cx
	goto N
bO:
	m.StepsLeft = b - 1
	gC = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		h = N
		i = z
		j = ax
		k = I
		l = c
		n = y
		o = U
		p = u
		q = v
		r = e
		s = f
		t = 0
		goto a
	}
	cx = gC
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, _consts[40])) = cx
	goto bR
O:
	cy = 0
	gG = m.G1
	if gG == 2 {
		goto bS
	}
	a7 = I
	cz = a6
	cA = cy
	cB = cy
	cC = I
bT:
	gQ = m.G1
	gR = m.G1
	if gR == 2 {
		goto bU
	}
	dT = cy
bV:
	if base.B2i32(gQ == 0)|base.B2i32(dT == 0) != 0 {
		goto bW
	}
	dV = a7
bX:
	g0 = m.G1
	if g0 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dX = 1
	ha = m.G1
	if ha == dX {
		h = N
		i = z
		j = a6
		k = I
		l = c
		n = y
		o = U
		p = u
		q = v
		r = e
		s = f
		t = dX
		goto a
	}
	cD = dW
	goto P
bS:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 20
	gK = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(ay)))
	gM = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	a7 = gL
	cz = gM
	cA = gN
	cB = gO
	cC = gP
	goto bT
bZ:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = dU
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(az))) = a7
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = cC
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 20
	dW = 0
	goto o
bU:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	dT = gX
	goto bV
bW:
	dU = 0
	m.StepsLeft = b - 1
	gY = Fn8637(m, a7, cz, cA, cB, cC, dU)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto bZ
	}
	dV = gY
	goto bX
bY:
	dW = dV
	goto o
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cD
	a8 = c + 28
	goto R
S:
	cE = 0
	hd = m.G1
	if hd == 2 {
		goto b0
	}
	a9 = a8
	dZ = cE
b1:
	hk = m.G1
	if hk == 2 {
		goto b2
	}
	d0 = cE
b3:
	hr = m.G1
	if hr == 0 {
		goto b4
	}
	V = dZ
	d2 = cE
b5:
	hs = m.G1
	if hs == 0 {
		goto b6
	}
b7:
	hu = m.G1
	d3 = 0
	if base.B2i32(hu == d3)|base.B2i32(d0 == d3) != 0 {
		goto b8
	}
	cF = V
b9:
	hx = m.G1
	if hx == 0 {
		goto ca
	}
cb:
	d4 = cF
cc:
	hy = m.G1
	if hy == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hI = m.G1
	if hI == 1 {
		h = N
		i = z
		j = a8
		k = I
		l = c
		n = y
		o = U
		p = u
		q = v
		r = e
		s = f
		t = 2
		goto a
	}
	d7 = d6
	goto T
b0:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 8
	hh = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(dY)))
	hj = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	a9 = hi
	dZ = hj
	goto b1
ce:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = 0
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = a9
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = V
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 8
	d6 = 0
	goto p
b2:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	d0 = hq
	goto b3
b4:
	d1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	V = d1
	d2 = base.B2i32(d1 == 0)
	goto b5
b6:
	if d2 != 0 {
		goto q
	}
	if V&3 != 0 {
		goto q
	}
	ht = *(*int32)(unsafe.Add(a, uint32(V)))
	if ht&31 == 5 {
		d4 = V
		goto cc
	}
q:
	goto b7
b8:
	m.StepsLeft = b - 1
	hv = Fn6094(m, V, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		goto ce
	}
	cF = hv
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cF
	goto cb
cd:
	d6 = d4
	goto p
U:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d8 = hK
	goto V
X:
	bb = 0
	hM = m.G1
	if hM == 2 {
		goto cf
	}
	A = ba
	d9 = bb
	ea = bb
	aA = bb
cg:
	hV = m.G1
	if hV == 2 {
		goto ch
	}
	ad = bb
ci:
	h2 = m.G1
	if h2 == 0 {
		goto cj
	}
	bd = d9
	cH = ea
ck:
	h4 = m.G1
	if bd != 0 {
		goto cl
	}
	ed = 1
cm:
	cI = 0
	h5 = m.G1
	if base.B2i32(h5 == cI)|base.B2i32(ad == cI) != 0 {
		goto cn
	}
	ee = cI
co:
	if ee != 0 {
		goto cp
	}
	J = cH
cq:
	h8 = m.G1
	if h8 != 0 {
		goto cr
	}
	be = base.B2i32(J&-3 == 0)
cs:
	h9 = m.G1
	if h9 == 0 {
		goto ct
	}
	aB = be
	cJ = aA
cu:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(ad == 1) != 0 {
		goto cv
	}
	aC = cJ
cw:
	id = m.G1
	if id == 0 {
		goto cx
	}
	bg = aB
	bh = J
cy:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(ad == 2) != 0 {
		goto cz
	}
	ei = A
cA:
	W = ei
	ae = bg
	af = bh
	ag = aC
d:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(ad == 3) != 0 {
		goto cB
	}
	bi = W
cC:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(ad == 4) != 0 {
		goto cD
	}
	ej = bi
cE:
	iq = m.G1
	if iq == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iA = m.G1
	if iA == 1 {
		h = N
		i = z
		j = cG
		k = ba
		l = c
		n = y
		o = U
		p = u
		q = v
		r = e
		s = f
		t = 3
		goto a
	}
	X = ek
	goto Y
cf:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 16
	hQ = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(bc)))
	hS = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	A = hR
	d9 = hS
	ea = hU
	aA = hT
	goto cg
b:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = aH
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = aD
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = aG
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 16
	ek = 0
	goto r
ch:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	ad = h1
	goto ci
cj:
	h3 = *(*int32)(unsafe.Add(a, uint32(A)))
	eb = 127
	ec = int32(uint32(h3)>>22) & eb
	bd = base.B2i32(ec != eb)
	cH = ec
	goto ck
cl:
	ed = h4
	goto cm
cn:
	ee = ed
	goto co
cp:
	m.StepsLeft = b - 1
	h6 = Fn3568(m, A)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		aD = A
		aE = bd
		aF = cH
		aG = aA
		aH = 0
		goto b
	}
	J = h6
	goto cq
cr:
	be = bd
	goto cs
ct:
	if be != 0 {
		W = A
		ae = be
		af = J
		ag = aA
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, _consts[41]))
	if bf == J {
		W = A
		ae = bf
		af = J
		ag = aA
		goto d
	}
	m.StepsLeft = b - 1
	ef = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	eg = base.B2i32(ef == 0)
	if ef == 0 {
		W = A
		ae = bf
		af = J
		ag = eg
		goto d
	}
	aB = bf
	cJ = eg
	goto cu
cv:
	m.StepsLeft = b - 1
	ib = Fn7542(m, A)
	a = m.M
	b = m.StepsLeft
	eh = 1
	ic = m.G1
	if ic == eh {
		aD = A
		aE = aB
		aF = J
		aG = cJ
		aH = eh
		goto b
	}
	aC = ib
	goto cw
cx:
	if aC != 0 {
		W = A
		ae = aB
		af = J
		ag = aC
		goto d
	}
	m.StepsLeft = b - 1
	ie = Fn3575(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ig = Fn3575(m, aB)
	a = m.M
	b = m.StepsLeft
	bg = ig
	bh = ie
	goto cy
cz:
	m.StepsLeft = b - 1
	ii = Fn7566(m, A, bh, bg)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		aD = A
		aE = bg
		aF = bh
		aG = aC
		aH = 2
		goto b
	}
	ei = ii
	goto cA
cB:
	m.StepsLeft = b - 1
	il = Fn4284(m, W)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		aD = W
		aE = ae
		aF = af
		aG = ag
		aH = 3
		goto b
	}
	bi = il
	goto cC
cD:
	m.StepsLeft = b - 1
	io = Fn7572(m, bi)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		aD = bi
		aE = ae
		aF = af
		aG = ag
		aH = 4
		goto b
	}
	ej = io
	goto cE
cF:
	ek = ej
	goto r
Z:
	el = X + 16
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if iC&32 != 0 {
		goto cG
	}
	em = el
cH:
	en = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = en
	*(*int32)(unsafe.Add(a, uint32(en))) = X
	bk = base.B2i32(N != 2)
	B = em
	bl = 0
	goto aa
cG:
	iD = *(*int32)(unsafe.Add(a, uint32(el)))
	em = iD
	goto cH
ab:
	if bk != 0 {
		eM = bk
		eN = z
		eO = X
		eP = bl
		goto al
	}
	iF = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iF
	bm = c + 16
	goto ac
ad:
	bn = 0
	iH = m.G1
	if iH == 2 {
		goto cI
	}
	aI = bm
	eo = bn
	ep = bn
cJ:
	iP = m.G1
	if iP == 2 {
		goto cK
	}
	aJ = bn
cL:
	iW = m.G1
	if iW == 0 {
		goto cM
	}
	Y = eo
	es = bn
	aK = ep
cN:
	iY = m.G1
	if iY == 0 {
		goto cO
	}
cP:
	i0 = m.G1
	et = 0
	if base.B2i32(i0 == et)|base.B2i32(aJ == et) != 0 {
		goto cQ
	}
	cL = Y
cR:
	i3 = m.G1
	if i3 == 0 {
		goto cS
	}
cT:
	bo = cL
cU:
	i4 = m.G1
	if i4 != 0 {
		goto cV
	}
	aL = aK + 12
cW:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(aJ == 1) != 0 {
		goto cX
	}
	bp = bo
cY:
	i8 = m.G1
	if i8 == 0 {
		goto cZ
	}
	bq = bp
c0:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(aJ == 2) != 0 {
		goto c1
	}
c2:
	jc = m.G1
	if jc == 0 {
		goto c3
	}
	cM = bq
c4:
	jd = m.G1
	if jd == 0 {
		goto c5
	}
	cN = cM
c6:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(aJ == 3) != 0 {
		goto c7
	}
c8:
	jg = m.G1
	if jg == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jq = m.G1
	if jq == 1 {
		h = bm
		i = z
		j = B
		k = X
		l = c
		n = y
		o = bl
		p = u
		q = v
		r = e
		s = f
		t = 4
		goto a
	}
	ah = ew
	goto ae
cI:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 12
	iL = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(cK)))
	iN = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	aI = iM
	eo = iN
	ep = iO
	goto cJ
e:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = bt
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = br
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = aK
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 12
	ew = 0
	goto s
cK:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	aJ = iV
	goto cL
cM:
	iX = m.G0
	eq = iX - 16
	m.G0 = eq
	er = *(*int32)(unsafe.Add(a, uint32(aI)))
	Y = er
	es = base.B2i32(er == 0)
	aK = eq
	goto cN
cO:
	if es != 0 {
		goto t
	}
	if Y&3 != 0 {
		goto t
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if iZ&31 == 5 {
		bo = Y
		goto cU
	}
t:
	goto cP
cQ:
	m.StepsLeft = b - 1
	i1 = Fn6094(m, Y, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		br = aI
		bs = Y
		bt = 0
		goto e
	}
	cL = i1
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(aI))) = cL
	goto cT
cV:
	aL = aI
	goto cW
cX:
	m.StepsLeft = b - 1
	i6 = Fn7614(m, bo, aL)
	a = m.M
	b = m.StepsLeft
	eu = 1
	i7 = m.G1
	if i7 == eu {
		br = aL
		bs = bo
		bt = eu
		goto e
	}
	bp = i6
	goto cY
cZ:
	if bp != 0 {
		cM = bp
		goto c4
	}
	ev = *(*int32)(unsafe.Add(a, _consts[15]))
	i9 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if i9 != 0 {
		cN = ev
		goto c6
	}
	bq = ev
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn3993(m, bq, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		br = aL
		bs = bq
		bt = 2
		goto e
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	m.G0 = aK + 16
	ew = cM
	goto s
c7:
	m.StepsLeft = b - 1
	Fn3993(m, cN, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		br = aL
		bs = cN
		bt = 3
		goto e
	}
	goto c8
c9:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(cP)))
	ey = base.B2i32(uint32(ex&532676608) < 12582912)
	if uint32(ex&532676608) < 12582912 {
		eR = ey
		bv = z
		ak = cP
		g = ah
		goto ao
	}
	cQ = ey
	ai = cP
	goto ag
ah:
	ez = 0
	jt = m.G1
	if jt == 2 {
		goto da
	}
	bu = ai
	cR = ez
db:
	jA = m.G1
	if jA == 2 {
		goto dc
	}
	eB = ez
dd:
	jH = m.G1
	jI = m.G1
	if jI != 0 {
		goto de
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	eC = 127
	eD = int32(uint32(jJ)>>22) & eC
	cS = eD
	eE = base.B2i32(eD != eC)
df:
	if eE != 0 {
		goto dg
	}
	eF = 1
dh:
	cT = 0
	jK = m.G1
	if base.B2i32(jK == cT)|base.B2i32(eB == cT) != 0 {
		goto di
	}
	eG = cT
dj:
	if eG != 0 {
		goto dk
	}
	eH = cS
dl:
	jN = m.G1
	if jN == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jY = m.G1
	if jY == 1 {
		h = cQ
		i = z
		j = B
		k = ai
		l = c
		n = y
		o = ah
		p = u
		q = v
		r = e
		s = f
		t = 5
		goto a
	}
	aj = eJ
	goto ai
da:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 8
	jx = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(eA)))
	jz = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	bu = jy
	cR = jz
	goto db
dn:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = 0
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bu
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = cS
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 8
	eJ = 0
	goto u
dc:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	eB = jG
	goto dd
de:
	cS = cR
	eE = cR
	goto df
dg:
	eF = jH
	goto dh
di:
	eG = eF
	goto dj
dk:
	m.StepsLeft = b - 1
	jL = Fn3568(m, bu)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		goto dn
	}
	eH = jL
	goto dl
dm:
	m.StepsLeft = b - 1
	jO = Fn3575(m, eH)
	a = m.M
	b = m.StepsLeft
	eJ = jO
	goto u
aj:
	eK = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	j0 = base.B2i32(eK != 1)
	if eK != 1 {
		cl = aj
		cm = j0
		dB = B
		aw = ai
		aV = y
		aW = ah
		aX = u
		aY = v
		aZ = e
		a0 = f
		goto l
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+71))))
	cU = j1 & 1
	if cU != 0 {
		cl = aj
		cm = cU
		dB = B
		aw = ai
		aV = y
		aW = ah
		aX = u
		aY = v
		aZ = e
		a0 = f
		goto l
	}
	eL = cU
	goto ak
am:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eQ = j3
	goto an
ap:
	bw = eR
	goto aq
ar:
	if bw != 0 {
		eX = bw
		eY = ak
		goto ay
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = j6
	goto as
at:
	cV = 0
	j8 = m.G1
	if j8 == 2 {
		goto do
	}
	aN = aM
	by = ak
	cW = cV
	bz = cV
dp:
	kh = m.G1
	if kh == 2 {
		goto dq
	}
	bA = cV
dr:
	ko = m.G1
	eS = 0
	if base.B2i32(ko == eS)|base.B2i32(bA == eS) != 0 {
		goto ds
	}
	bB = cW
dt:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(bA == 1) != 0 {
		goto du
	}
	cX = bz
dv:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(bA == 2) != 0 {
		goto dw
	}
	eU = aN
dx:
	kx = m.G1
	if kx == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kH = m.G1
	if kH == 1 {
		h = aM
		i = bv
		j = B
		k = ak
		l = c
		n = y
		o = g
		p = u
		q = v
		r = e
		s = f
		t = 6
		goto a
	}
	bD = eV
	goto au
do:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 16
	kc = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(kc)))
	kd = *(*int32)(unsafe.Add(a, uint32(bx)))
	ke = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	kf = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	aN = kd
	by = kg
	cW = ke
	bz = kf
	goto dp
h:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = c0
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aN
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = cZ
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 16
	eV = 0
	goto v
dq:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 4
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	bA = kn
	goto dr
ds:
	m.StepsLeft = b - 1
	kp = Fn3568(m, aN)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		cY = cW
		cZ = bz
		c0 = 0
		goto h
	}
	bB = kp
	goto dt
du:
	m.StepsLeft = b - 1
	ks = Fn3568(m, by)
	a = m.M
	b = m.StepsLeft
	eT = 1
	kt = m.G1
	if kt == eT {
		cY = bB
		cZ = bz
		c0 = eT
		goto h
	}
	cX = ks
	goto dv
dw:
	m.StepsLeft = b - 1
	kv = Fn3601(m, aN, by, bB, cX)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		cY = bB
		cZ = cX
		c0 = 2
		goto h
	}
	eU = kv
	goto dx
dy:
	eV = eU
	goto v
av:
	eW = kI
	goto aw
az:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kK = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = 127
	e1 = int32(uint32(kK)>>22) & e0
	bE = eZ
	bF = base.B2i32(e1 != e0)
	bG = e1
	goto aA
aB:
	e2 = kL
	goto aC
aD:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(d == 7) != 0 {
		goto dz
	}
	e3 = bG
dA:
	bH = e3
	goto aE
dz:
	m.StepsLeft = b - 1
	kN = Fn3568(m, bE)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		h = bE
		i = bF
		j = B
		k = bG
		l = c
		n = y
		o = g
		p = u
		q = v
		r = e
		s = f
		t = 7
		goto a
	}
	e3 = kN
	goto dA
aF:
	e4 = 0
	if bH < e4 {
		c1 = e4
		goto w
	}
	e5 = bH & 16777215
	kQ = *(*int32)(unsafe.Add(a, _consts[22]))
	if kQ <= e5 {
		c1 = 0
		goto w
	}
	kR = *(*int32)(unsafe.Add(a, uint32(e5<<4)+uint32(_consts[23])))
	c1 = kR
w:
	e6 = c1
	goto aG
aH:
	kT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(kT+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e8
	c3 = base.B2i32(e8 <= 0)
	goto aI
aJ:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if c4 != 0 {
		fe = c4
		w = aO
		goto aN
	}
	c5 = c4
	goto aK
aL:
	bI = 0
	kW = m.G1
	if kW == 2 {
		goto dB
	}
	bK = bI
	c6 = bI
	c7 = aO
	e9 = bI
dC:
	k5 = m.G1
	if k5 == 2 {
		goto dD
	}
	fa = bI
dE:
	lc = m.G1
	if lc == 0 {
		goto dF
	}
	c8 = c7
	c9 = e9
dG:
	lf = m.G1
	fb = 0
	if base.B2i32(lf == fb)|base.B2i32(fa == fb) != 0 {
		goto dH
	}
	fc = bK
dI:
	li = m.G1
	if li == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ls = m.G1
	if ls == 1 {
		h = c5
		i = c2
		j = B
		k = aO
		l = c
		n = y
		o = g
		p = u
		q = v
		r = e
		s = f
		t = 8
		goto a
	}
	da = fd
	goto aM
dB:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 16
	k0 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	k2 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	k4 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = k1
	c6 = k2
	c7 = k3
	e9 = k4
	goto dC
dK:
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = 0
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 4
	lo = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = c9
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 16
	fd = 0
	goto x
dD:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 4
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	fa = lb
	goto dE
dF:
	ld = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	le = Fn3564(m, c7)
	a = m.M
	b = m.StepsLeft
	c8 = le
	c9 = ld
	goto dG
dH:
	m.StepsLeft = b - 1
	lg = Fn7552(m, c9, bK, c6, c8)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		goto dK
	}
	fc = lg
	goto dI
dJ:
	fd = fc
	goto x
aO:
	if w == 0 {
		goto dL
	}
	lv = *(*int32)(unsafe.Add(a, uint32(w+68)))
	ff = lv & 16777215
dM:
	bM = c + 12
	bN = c + 8
	al = base.B2i32(2 < uint32(ff))
	goto aP
dL:
	ff = 0
	goto dM
aQ:
	m.StepsLeft = b - 1
	lx = Fn4312(m, B, bM, bN, al, w)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		h = bM
		i = bN
		j = B
		k = w
		l = c
		n = al
		o = g
		p = u
		q = v
		r = e
		s = f
		t = 9
		goto a
	}
	x = lx
	goto aR
aS:
	db = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fg = 0
	fh = base.B2i32(fg <= db)
	if fh != fg {
		E = db
		fi = fh
		goto aT
	}
	lA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	co = x
	dC = db
	cp = lA
	a3 = w
	cq = c
	dD = al
	dE = g
	dF = u
	dG = v
	dH = e
	dI = f
	goto m
aU:
	if g != 0 {
		lC = *(*int32)(unsafe.Add(a, uint32(c)+16))
		fj = *(*int32)(unsafe.Add(a, uint32(lC+12)))
		bO = base.B2i32(fj == 0)
		F = fj
		goto aV
	}
	fK = E
	aS = E
	b5 = al
	b6 = g
	b7 = u
	b8 = v
	b9 = e
	ca = f
	goto bt
aW:
	if bO != 0 {
		bX = E
		bY = bO
		bZ = F
		b0 = g
		b1 = u
		b2 = v
		b3 = e
		b4 = f
		goto g
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = lE
	bP = c + 28
	am = F + g
	goto aX
aY:
	m.StepsLeft = b - 1
	lG = Fn3611(m, g, am, bP, w)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		h = x
		i = E
		j = Z
		k = w
		l = c
		n = F
		o = g
		p = bP
		q = am
		r = e
		s = f
		t = 10
		goto a
	}
	K = lG
	goto aZ
a0:
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = lJ + g
	P = c + 24
	goto a1
a2:
	m.StepsLeft = b - 1
	lL = Fn3610(m, O, am, P, w)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		h = x
		i = E
		j = Z
		k = w
		l = c
		n = F
		o = g
		p = K
		q = am
		r = O
		s = P
		t = 11
		goto a
	}
	dc = lL
	goto a3
a4:
	S = dc
	goto a5
a6:
	if S != 0 {
		G = E
		dg = Z
		C = F
		Q = g
		goto k
	}
	lP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if lP+lQ != F {
		G = E
		dg = Z
		C = F
		Q = g
		goto k
	}
	if K == 46 {
		ap = E
		ab = Z
		aq = F
		ar = g
		as = K
		goto c
	}
	aP = x + E
	if !(uint32(aP) <= uint32(x)) {
		aa = aP
		fk = x
		fl = aP
		goto a7
	}
	ap = aP
	ab = aP - x
	aq = F
	ar = g
	as = K
	goto c
a9:
	bR = fm
	goto ba
bb:
	m.StepsLeft = b - 1
	lT = Fn3611(m, an, aa, bR, w)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		h = x
		i = aa
		j = an
		k = w
		l = c
		n = bR
		o = bQ
		p = K
		q = S
		r = O
		s = P
		t = 12
		goto a
	}
	dd = lT
	goto bc
bd:
	if dd == K {
		goto dN
	}
	de = bQ
dO:
	lW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bS = lW + an
	fn = base.B2i32(uint32(bS) < uint32(aa))
	if uint32(bS) < uint32(aa) {
		an = bS
		fm = fn
		bQ = de
		goto a8
	}
	fo = bS
	df = fn
	bT = de
	goto be
dN:
	de = an
	goto dO
bf:
	ap = aa
	ab = bT - x
	aq = df
	ar = bT
	as = K
	goto c
bg:
	if !(G < C) {
		fp = x + G
		T = fp - C
		bU = fp
		goto bh
	}
	ap = G
	ab = G
	aq = C
	ar = Q
	as = K
	goto c
bi:
	m.StepsLeft = b - 1
	l3 = Fn7109(m, w, x, T, bU)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		h = x
		i = G
		j = T
		k = w
		l = c
		n = C
		o = Q
		p = bU
		q = S
		r = O
		s = P
		t = 13
		goto a
	}
	aQ = l3
	goto bj
bk:
	if T != aQ {
		bX = G
		bY = T
		bZ = C
		b0 = Q
		b1 = aQ
		b2 = S
		b3 = O
		b4 = P
		goto g
	}
	if C == 0 {
		goto dP
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if fq == 0 {
		goto dQ
	}
	fr = 1
	dh = T + fr
	ao = Q
	di = C - fr
	aR = fq
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if aR != fs {
		bV = ao
		bW = aR
		goto i
	}
	if fs == 0 {
		bV = ao
		bW = aR
		goto i
	}
	if di == 0 {
		bV = ao
		bW = aR
		goto i
	}
	dj = 1
	ft = ao + dj
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if fu != 0 {
		dh = dh + dj
		ao = ft
		di = di - dj
		aR = fu
		goto dR
	}
	bV = ft
	bW = 0
i:
	fv = bV
	fw = bW
dS:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	dk = fw - l6
dT:
	if dk != 0 {
		bX = G
		bY = dk
		bZ = C
		b0 = Q
		b1 = aQ
		b2 = S
		b3 = O
		b4 = P
		goto g
	}
	fx = G - C
	goto bl
dP:
	dk = 0
	goto dT
dQ:
	fv = Q
	fw = 0
	goto dS
bm:
	fy = l7
	goto bn
bp:
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fz = l9
	goto bq
br:
	fI = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fI
	mb = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = mb
	goto bs
bu:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	md = *(*int32)(unsafe.Add(a, uint32(dl+12)))
	if md != aS {
		co = x
		dC = dl
		cp = aS
		a3 = w
		cq = c
		dD = b5
		dE = b6
		dF = b7
		dG = b8
		dH = b9
		dI = ca
		goto m
	}
	cb = dl
	goto bv
bw:
	at = 0
	mf = m.G1
	if mf == 2 {
		goto dU
	}
	ac = cb
	fL = at
	fM = at
	fN = at
	cc = at
	dm = at
dV:
	mq = m.G1
	if mq == 2 {
		goto dW
	}
	aT = at
dX:
	mx = m.G1
	if mx == 0 {
		goto dY
	}
	cd = fL
	ce = fM
	do = fN
dZ:
	mA = m.G1
	fP = 0
	if base.B2i32(mA == fP)|base.B2i32(aT == fP) != 0 {
		goto d0
	}
	R = cd
d1:
	mD = m.G1
	if mD == 0 {
		goto d2
	}
	dp = ce
d3:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(aT == 1) != 0 {
		goto d4
	}
	aU = cc
d5:
	mH = m.G1
	mI = m.G1
	if mI != 0 {
		goto d6
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	fS = 127
	fT = int32(uint32(mJ)>>22) & fS
	cf = fT
	fU = base.B2i32(fT != fS)
d7:
	if fU != 0 {
		goto d8
	}
	fV = 1
d9:
	if fV != 0 {
		goto ea
	}
	dq = cf
eb:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(aT == 3) != 0 {
		goto ec
	}
ed:
	mP = m.G1
	if mP == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m1 = m.G1
	if m1 == 1 {
		h = x
		i = cb
		j = aS
		k = w
		l = c
		n = b5
		o = b6
		p = b7
		q = b8
		r = b9
		s = ca
		t = 14
		goto a
	}
	dr = fX
	goto bx
dU:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 24
	mj = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(mj)))
	mk = *(*int32)(unsafe.Add(a, uint32(au)))
	ml = *(*int32)(unsafe.Add(a, uint32(au)+8))
	mm = *(*int32)(unsafe.Add(a, uint32(au)+12))
	mn = *(*int32)(unsafe.Add(a, uint32(au)+16))
	mo = *(*int32)(unsafe.Add(a, uint32(au)+20))
	mp = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ac = mk
	fL = mp
	fM = ml
	fN = mm
	cc = mn
	dm = mo
	goto dV
f:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = cj
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ac
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = dm
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 24
	fX = 0
	goto y
dW:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 4
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	aT = mw
	goto dX
dY:
	my = m.G0
	dn = my - 16
	m.G0 = dn
	m.StepsLeft = b - 1
	mz = Fn6057(m, ac)
	a = m.M
	b = m.StepsLeft
	fO = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = fO
	cd = mz
	ce = fO
	do = dn
	goto dZ
d0:
	m.StepsLeft = b - 1
	mB = Fn4462(m, ce, cd, 8197, 24)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		cg = cd
		ch = ce
		ci = cc
		cj = 0
		goto f
	}
	R = mB
	goto d1
d2:
	*(*int32)(unsafe.Add(a, uint32(R+20))) = 0
	fQ = R + 12
	*(*int64)(unsafe.Add(a, uint32(fQ))) = 0
	dp = fQ
	goto d3
d4:
	m.StepsLeft = b - 1
	mF = Fn7530(m, R, ac)
	a = m.M
	b = m.StepsLeft
	fR = 1
	mG = m.G1
	if mG == fR {
		cg = R
		ch = dp
		ci = cc
		cj = fR
		goto f
	}
	aU = mF
	goto d5
d6:
	cf = dp
	fU = dm
	goto d7
d8:
	fV = mH
	goto d9
ea:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(aT == 2) != 0 {
		goto ef
	}
	fW = cf
eg:
	dq = fW
	goto eb
ef:
	m.StepsLeft = b - 1
	mL = Fn3568(m, ac)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		cg = R
		ch = cf
		ci = aU
		cj = 2
		goto f
	}
	fW = mL
	goto eg
ec:
	m.StepsLeft = b - 1
	Fn3595(m, aU, dq)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		cg = R
		ch = dq
		ci = aU
		cj = 3
		goto f
	}
	goto ed
ee:
	mQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	mR = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = mQ&3145728 | mR&-3145729
	m.G0 = do + 16
	fX = aU
	goto y
bz:
	fY = 1
	m.StepsLeft = b - 1
	Fn8601(m, ck, fY, 2)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == fY {
		h = ck
		i = ds
		j = dt
		k = du
		l = c
		n = dv
		o = dw
		p = dx
		q = dy
		r = dz
		s = dA
		t = 15
		goto a
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	m7 = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	m8 = *(*int32)(unsafe.Add(a, _consts[42]))
	a1 = m8
	a2 = m7
	goto bD
bE:
	m.StepsLeft = b - 1
	na = Fn7660(m, aw)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		h = a1
		i = cm
		j = a2
		k = aw
		l = c
		n = aV
		o = aW
		p = aX
		q = aY
		r = aZ
		s = a0
		t = 16
		goto a
	}
	cn = na
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn3993(m, a1, 16997357, c)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		h = a1
		i = cn
		j = a2
		k = aw
		l = c
		n = aV
		o = aW
		p = aX
		q = aY
		r = aZ
		s = a0
		t = 17
		goto a
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	fZ = 0
	nh = m.G1
	if nh == 2 {
		goto eh
	}
	cs = co
	dJ = cp
	dK = a3
	f0 = fZ
ei:
	nq = m.G1
	if nq == 2 {
		goto ej
	}
	f1 = fZ
ek:
	nx = m.G1
	if nx == 0 {
		goto el
	}
	dL = f0
em:
	nz = m.G1
	f2 = 0
	if base.B2i32(nz == f2)|base.B2i32(f1 == f2) != 0 {
		goto en
	}
	f3 = cs
eo:
	nC = m.G1
	if nC == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	nM = m.G1
	if nM == 1 {
		h = co
		i = dC
		j = cp
		k = a3
		l = cq
		n = dD
		o = dE
		p = dF
		q = dG
		r = dH
		s = dI
		t = 18
		goto a
	}
	f5 = f4
	goto bM
eh:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 16
	nl = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(nl)))
	nm = *(*int32)(unsafe.Add(a, uint32(cr)))
	nn = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	no = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	np = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = nm
	dJ = nn
	dK = no
	f0 = np
	goto ei
eq:
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = 0
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH + 4
	nI = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cs
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = dL
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 16
	f4 = 0
	goto z
ej:
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt - 4
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	f1 = nw
	goto ek
el:
	ny = *(*int32)(unsafe.Add(a, _consts[18]))
	dL = ny
	goto em
en:
	m.StepsLeft = b - 1
	nA = Fn7527(m, dL, cs, dJ, dK)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		goto eq
	}
	f3 = nA
	goto eo
ep:
	f4 = f3
	goto z
bN:
	m.G0 = dN + 32
	m.StepsLeft = b
	return dM
}
func Fn5463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bS, bT, bU, bV, bW, i, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, f, j, T, U, d, V, D, an, aV, ao int32
	var aW, aX, aY, aZ, a0, cc, cd, ce, cf, cg, ch, ci, h, cj, ck, a1 int32
	var cl, cm, cn, co, ap, cp, a2, W, a3, cq, cr, a4, X, aq, Y, g int32
	var u, v, w, cs, a5, ct, cu, e, cv, ar, cw, a6, a7, a8, as, cx int32
	var cy, cz, cA, at, Z, aa, au, av, cB, cC, a9, cD, c, cE, cF, ba int32
	var bb, bc, aw, cG, bd, ax, ay, az, cH, be, cI, cJ, E, cK, aA, bf int32
	var y, ab, cL, bg, cM, cN, F, cO, bh, ac, cP, bi, cQ, cR, z, cS int32
	var bj, aB, cT, K, G, cU, cV, cW, bk, cX, bl, cY, cZ, H, c0, aC int32
	var bm, ad, C, c1, bn, c2, c3, L, c4, bo, aD, c5, bp, aE, ae, c6 int32
	var bq, c7, c8, N, c9, aF, aG, br, aH, da, af, db, bs, dc, dd, ag int32
	var de, bt, aI, df, bu, bv, bw, A, I, J, dg, dh, ah, B, di, O int32
	var dj, aJ, dk, dl, bx, ai, dm, aK, by, dn, do, aL, bz, dp, dq, aM int32
	var bA, dr, ds, bB, aj, dt, aN, aO, P, du, bC, dv, dw, aP, dx, dy int32
	var ak, dz, bD, dA, bE, dB, dC, Q, dD, aQ, bF, bG, bH, bI, bJ, aR int32
	var aS, dE, al, dF, bK, dG, dH, R, dI, aT, aU, am, bL, dJ, bM, dK int32
	var dL, S, dM, bN, bO, bP, k, l, n, o, p, q, r, s, dN, dO int32
	var dP, dQ, dR, dS, t, dT, dU, dV int32
	var bQ, bR int64
	x = 0
	bS = m.G1
	if bS == 2 {
		goto f
	}
	f = l0
	j = l1
	T = l2
	U = l3
	d = l4
	V = l5
	D = l6
	an = x
	aV = x
	ao = x
	aW = x
	aX = x
	aY = x
	aZ = x
	a0 = x
g:
	cc = m.G1
	if cc == 2 {
		goto h
	}
	h = x
i:
	cj = m.G1
	if cj == 0 {
		goto j
	}
	X = U
	aq = aV
	Y = aW
	g = aX
	u = aY
	v = aZ
	w = a0
k:
	cs = m.G1
	a5 = 0
	if base.B2i32(cs == a5)|base.B2i32(h == a5) != 0 {
		goto l
	}
	e = X
m:
	cv = m.G1
	if cv == 0 {
		goto n
	}
	Z = an
	aa = aq
	au = ao
	av = Y
o:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	c = av
q:
	cE = m.G1
	if cE == 0 {
		goto r
	}
	ax = Z
	ay = aa
	az = au
s:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	E = az
u:
	cK = m.G1
	if cK == 0 {
		goto v
	}
	y = ax
	ab = ay
w:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
	F = E
y:
	cO = m.G1
	if cO == 0 {
		goto z
	}
	ac = ab
A:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 4) != 0 {
		goto B
	}
	z = F
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	K = y
	G = ac
E:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 5) != 0 {
		goto F
	}
G:
	cW = m.G1
	if V != 0 {
		goto H
	}
	bk = 1
I:
	if bk != 0 {
		goto J
	}
	aG = K
	br = G
	aH = z
K:
	da = m.G1
	if da == 0 {
		goto L
	}
	af = br
M:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 9) != 0 {
		goto N
	}
	ag = aG
O:
	de = m.G1
	if de == 0 {
		goto P
	}
	bv = af
	bw = aH
Q:
	A = ag
	I = bv
	J = bw
R:
	dg = m.G1
	if dg == 0 {
		goto S
	}
	ah = j
	B = e
T:
	di = m.G1
	if di == 0 {
		goto U
	}
	P = ah
V:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 10) != 0 {
		goto W
	}
X:
	dw = m.G1
	if dw == 0 {
		ak = P
		goto Y
	}
	aP = P
Z:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(h == 11) != 0 {
		goto aa
	}
ab:
	ak = aP
Y:
	dz = m.G1
	if V != 0 {
		goto ac
	}
	bD = 1
ad:
	if bD != 0 {
		goto ae
	}
	bJ = ak
	aR = B
	aS = A
af:
	dE = m.G1
	if dE == 0 {
		goto ag
	}
	al = bJ
ah:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(h == 13) != 0 {
		goto ai
	}
	R = aS
aj:
	dI = m.G1
	if dI == 0 {
		goto ak
	}
	am = aR
	bL = d
al:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(h == 14) != 0 {
		goto am
	}
	S = f
an:
	dM = m.G1
	if dM == 0 {
		goto ao
	}
ap:
	m.StepsLeft = b
	return
f:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 60
	bW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = bX
	j = cb
	T = bY
	U = bZ
	d = b0
	V = b1
	D = b2
	an = b3
	aV = b4
	ao = b5
	aW = b7
	aX = b6
	aY = b8
	aZ = b9
	a0 = ca
	goto g
a:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = s
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = w
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 60
	m.StepsLeft = b
	return
h:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	h = ci
	goto i
j:
	ck = m.G0
	a1 = ck - 96
	m.G0 = a1
	cl = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	cn = *(*int32)(unsafe.Add(a, uint32(D+84)))
	co = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(cn+co<<2-4)))
	if ap&1 != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	cp = Fn7945(m, ap)
	a = m.M
	b = m.StepsLeft
	a2 = cp
ar:
	W = 0
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cq = base.B2i32(a3&16 == W)
	if a3&16 == W {
		goto as
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f+8)))
	a4 = cr
at:
	X = a4 + 44
	aq = cq
	Y = W
	g = a1
	u = cl
	v = cm
	w = a2
	goto k
aq:
	a2 = ap<<8 | 14
	goto ar
as:
	a4 = W
	goto at
l:
	m.StepsLeft = b - 1
	ct = Fn5418(m, X, 36)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		k = j
		l = X
		n = d
		o = an
		p = aq
		q = ao
		r = Y
		s = 0
		goto a
	}
	e = ct
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	ar = f + 8
	cw = *(*int32)(unsafe.Add(a, uint32(ar)))
	a6 = cw + 68
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7 + 1
	bQ = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bQ
	a8 = 16
	*(*int64)(unsafe.Add(a, uint32(e+a8))) = bQ
	*(*int32)(unsafe.Add(a, uint32(e+12))) = a7
	as = e + 32
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	cy = cx & 192
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(cy)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if cz&a8 != 0 {
		goto au
	}
	at = Y
av:
	Z = ar
	aa = at + 44
	au = as
	av = at
	goto o
au:
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = cA
	goto av
p:
	m.StepsLeft = b - 1
	cC = Fn5418(m, aa, 36)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cD = m.G1
	if cD == a9 {
		k = j
		l = e
		n = d
		o = Z
		p = aa
		q = au
		r = av
		s = a9
		goto a
	}
	c = cC
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	cF = *(*int32)(unsafe.Add(a, uint32(Z)))
	ba = cF + 68
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc
	bR = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = bR
	*(*int64)(unsafe.Add(a, uint32(c+16))) = bR
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bb
	aw = c + 32
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bd = cG & 192
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bd)
	ax = aw
	ay = bd
	az = bc
	goto s
t:
	be = 0
	m.StepsLeft = b - 1
	cI = Fn5414(m, f, v, u, 14, be, be)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		k = j
		l = e
		n = d
		o = ax
		p = ay
		q = az
		r = c
		s = 2
		goto a
	}
	E = cI
	goto u
v:
	aA = d + 12
	bf = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = bf
	*(*int32)(unsafe.Add(a, uint32(aA))) = E
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = 6
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 13
	y = aA
	ab = g + 80
	goto w
x:
	bg = 3
	m.StepsLeft = b - 1
	cM = Fn5417(m, f, v, u, 62, bg, ab)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		k = j
		l = e
		n = d
		o = y
		p = ab
		q = E
		r = c
		s = bg
		goto a
	}
	F = cM
	goto y
z:
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = bh
	*(*int32)(unsafe.Add(a, uint32(y))) = F
	*(*int32)(unsafe.Add(a, uint32(bh+4))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = e
	ac = g - -64
	goto A
B:
	bi = 1
	m.StepsLeft = b - 1
	cQ = Fn5417(m, f, v, u, 15, bi, ac)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == bi {
		k = j
		l = e
		n = d
		o = y
		p = ac
		q = F
		r = c
		s = 4
		goto a
	}
	z = cQ
	goto C
D:
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = bj
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	*(*int32)(unsafe.Add(a, uint32(bj+4))) = z
	aB = e + 28
	cT = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cT + 1
	K = aB
	G = j + 20
	goto E
F:
	m.StepsLeft = b - 1
	Fn5461(m, f, w, G, u, d, D)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		k = j
		l = e
		n = d
		o = K
		p = G
		q = z
		r = c
		s = 5
		goto a
	}
	goto G
H:
	bk = cW
	goto I
J:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 6) != 0 {
		goto aw
	}
	H = K
ax:
	c0 = m.G1
	if c0 == 0 {
		goto ay
	}
	ad = G
	C = z
az:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(h == 7) != 0 {
		goto aA
	}
	L = H
aB:
	c4 = m.G1
	if c4 == 0 {
		goto aC
	}
	aE = L
	ae = ad
aD:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(h == 8) != 0 {
		goto aE
	}
	N = aE
aF:
	c9 = m.G1
	if c9 == 0 {
		goto aG
	}
	aG = N
	br = ae
	aH = C
	goto K
aw:
	bl = 0
	m.StepsLeft = b - 1
	cY = Fn5414(m, f, v, u, 18, bl, bl)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		k = j
		l = e
		n = d
		o = K
		p = G
		q = z
		r = c
		s = 6
		goto a
	}
	H = cY
	goto ax
ay:
	aC = d + 12
	bm = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = bm
	*(*int32)(unsafe.Add(a, uint32(aC))) = H
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c
	ad = g + 48
	C = aC
	goto az
aA:
	bn = 1
	m.StepsLeft = b - 1
	c2 = Fn5417(m, f, v, u, 21, bn, ad)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == bn {
		k = j
		l = e
		n = d
		o = H
		p = ad
		q = C
		r = c
		s = 7
		goto a
	}
	L = c2
	goto aB
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = bo
	*(*int32)(unsafe.Add(a, uint32(C))) = L
	*(*int32)(unsafe.Add(a, uint32(bo+4))) = L
	aD = c + 28
	c5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	bp = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bp
	aE = aD
	ae = bp
	goto aD
aE:
	bq = 0
	m.StepsLeft = b - 1
	c7 = Fn5414(m, f, v, u, 9, bq, bq)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		k = j
		l = e
		n = d
		o = aE
		p = ae
		q = C
		r = c
		s = 8
		goto a
	}
	N = c7
	goto aF
aG:
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = aF
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = N
	A = N
	I = ae
	J = aF
	goto R
L:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = c
	af = g + 32
	goto M
N:
	bs = 1
	m.StepsLeft = b - 1
	dc = Fn5417(m, f, v, u, 21, bs, af)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == bs {
		k = j
		l = e
		n = d
		o = aG
		p = af
		q = aH
		r = c
		s = 9
		goto a
	}
	ag = dc
	goto O
P:
	bt = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = bt
	*(*int32)(unsafe.Add(a, uint32(bt+4))) = ag
	aI = c + 28
	df = *(*int32)(unsafe.Add(a, uint32(aI)))
	bu = df + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bu
	bv = bu
	bw = aI
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(A+4))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = A
	*(*int32)(unsafe.Add(a, uint32(d+12))) = e
	dh = *(*int32)(unsafe.Add(a, uint32(j+36)))
	ah = base.B2i32(T == 0)
	B = dh
	goto T
U:
	if ah != 0 {
		aP = ah
		goto Z
	}
	O = 0
	dj = m.G0
	aJ = dj - 16
	if w == O {
		goto b
	}
	if w&3 != 0 {
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if dk&31 != 20 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(w+16)))
	aO = dl
c:
	P = aO
	goto V
b:
	if 44799 < uint32(w) {
		goto aH
	}
	bx = 8
aI:
	ai = int32(uint32(w) >> (uint(bx) % 32))
	if ai == 0 {
		aN = O
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(dm) <= uint32(ai) {
		aN = O
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = aK
	by = aK + 20
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aK+16))))
	if dn&1 == 0 {
		goto aJ
	}
	aL = by
aK:
	bz = int32(uint32(ai) >> 9)
	dp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(dp) <= uint32(bz) {
		aj = O
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(dq+bz<<2)))
	if aM == 0 {
		aj = O
		goto e
	}
	bA = aM + 20
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aM+16))))
	if dr&1 != 0 {
		goto aL
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = ds
aM:
	aj = bB + ai&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aJ + 12
	if aj == 0 {
		goto aN
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	aN = dt
d:
	aO = aN
	goto c
aH:
	bx = 12
	goto aI
aJ:
	do = *(*int32)(unsafe.Add(a, uint32(by)))
	aL = do
	goto aK
aL:
	bB = bA
	goto aM
aN:
	aO = 0
	goto c
W:
	bC = 1
	m.StepsLeft = b - 1
	Fn5604(m, f, B, T, P, d, D, bC)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == bC {
		k = P
		l = B
		n = d
		o = A
		p = I
		q = J
		r = c
		s = 10
		goto a
	}
	goto X
aa:
	m.StepsLeft = b - 1
	Fn5444(m, f, B, d, 0, D)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		k = aP
		l = B
		n = d
		o = A
		p = I
		q = J
		r = c
		s = 11
		goto a
	}
	goto ab
ac:
	bD = dz
	goto ad
ae:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(h == 12) != 0 {
		goto aO
	}
	Q = B
aP:
	dD = m.G1
	if dD == 0 {
		goto aQ
	}
	bH = ak
	bI = A
aR:
	bJ = bH
	aR = Q
	aS = bI
	goto af
aO:
	bE = 0
	m.StepsLeft = b - 1
	dB = Fn5414(m, f, v, u, 18, bE, bE)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		k = ak
		l = B
		n = d
		o = A
		p = I
		q = J
		r = c
		s = 12
		goto a
	}
	Q = dB
	goto aP
aQ:
	aQ = d + 12
	bF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = bF
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Q
	bG = bF + 4
	*(*int32)(unsafe.Add(a, uint32(bG))) = Q
	bH = bG
	bI = aQ
	goto aR
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 7
	al = g + 16
	goto ah
ai:
	bK = 1
	m.StepsLeft = b - 1
	dG = Fn5417(m, f, v, u, 16, bK, al)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == bK {
		k = al
		l = aR
		n = d
		o = aS
		p = I
		q = J
		r = c
		s = 13
		goto a
	}
	R = dG
	goto aj
ak:
	aT = d + 12
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = aU
	*(*int32)(unsafe.Add(a, uint32(aT))) = R
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = R
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	am = aT
	bL = aU
	goto al
am:
	bM = 1
	m.StepsLeft = b - 1
	dK = Fn5417(m, f, v, u, 38, bM, g)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == bM {
		k = al
		l = am
		n = bL
		o = R
		p = I
		q = J
		r = c
		s = 14
		goto a
	}
	S = dK
	goto an
ao:
	bN = 8
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(S+bN))) = bO
	bP = 4
	*(*int32)(unsafe.Add(a, uint32(bO+bP))) = S
	*(*int32)(unsafe.Add(a, uint32(am))) = c
	*(*int32)(unsafe.Add(a, uint32(c+bN))) = S
	*(*int32)(unsafe.Add(a, uint32(S+bP))) = c
	m.G0 = g + 96
	goto ap
}
func Fn6632(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ds, dt, du, dv, dw, A, dx, dy, dz, dA, dB, dC, dD, c, w int32
	var bF, bG, bH, bI, bJ, dE, dF, dG, dH, dI, dJ, dK, f, dL, dM, bK int32
	var bL, dN, dO, dP, bM, bN, aG, dQ, aH, bO, bP, dR, dS, bQ, dT, bR int32
	var dU, af, R, S, ag, T, dV, dW, dX, d, U, dY, V, dZ, bS, W int32
	var d0, d1, d2, d3, d4, ah, d5, d6, d7, d8, bT, bU, bV, bW, d9, ea int32
	var eb, ec, ed, ee, ef, bX, eg, eh, aI, bY, bZ, b0, b1, b2, ei, aJ int32
	var aK, aL, aM, aN, ej, b3, ek, el, em, en, eo, ep, eq, er, ai, es int32
	var et, eu, ev, ew, b4, b5, aj, ak, x, ex, b6, ey, aO, ez, eA, eB int32
	var eC, eD, b7, eE, eF, b8, b9, eG, eH, eI, eJ, eK, eL, eM, aP, eN int32
	var eO, ca, eP, al, G, eQ, am, eR, cb, eS, eT, cc, aQ, aR, cd, eU int32
	var ce, B, eV, eW, eX, H, eY, eZ, cf, aS, e0, cg, e1, e2, e3, ch int32
	var ci, e4, e5, e6, e7, e8, e9, cj, fa, fb, fc, ck, fd, fe, ff, cl int32
	var I, fg, aT, X, cm, cn, fh, fi, aU, fj, fk, aV, fl, co, fm, aW int32
	var cp, an, aX, aY, cq, fn, ao, fo, J, fp, K, cr, aZ, fq, fr, fs int32
	var ft, a0, cs, ct, Y, cu, C, fu, Z, cv, aa, cw, ap, aq, fv, fw int32
	var a1, fx, fy, ar, fz, a2, a3, fA, fB, fC, fD, fE, fF, as, fG, fH int32
	var fI, fJ, cx, cy, cz, cA, fK, fL, fM, fN, fO, fP, fQ, a4, fR, fS int32
	var D, a5, cB, a6, cC, fT, at, fU, au, fV, fW, cD, fX, fY, fZ, f0 int32
	var cE, f1, cF, f2, av, cG, f3, ab, g, aw, a7, f4, cH, f5, f6, f7 int32
	var cI, f8, cJ, a8, a9, f9, ba, ga, gb, gc, gd, ge, L, gf, gg, gh int32
	var gi, gj, gk, bb, bc, bd, be, cK, cL, gl, gm, gn, gp, gq, gr, gs int32
	var cM, gt, gu, bf, cN, bg, bh, gv, cO, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, N, gF, gG, gH, cP, gI, gJ, cQ, cR, cS, gK, gL, gM, gN int32
	var gO, gP, ax, gQ, gR, gS, gT, gU, gV, gW, ac, ad, gX, cT, gY, gZ int32
	var g0, bi, g1, ay, g2, cU, g3, g4, az, g5, g6, cV, cW, aA, h, aB int32
	var cX, cY, g7, bj, g8, g9, ha, hb, hc, cZ, hd, he, c0, c1, hf, hg int32
	var hh, hi, hj, hk, hl, bk, hm, hn, c2, ho, aC, O, hp, aD, hq, c3 int32
	var hr, hs, c4, bl, bm, c5, ht, c6, E, hu, hv, hw, P, hx, hy, c7 int32
	var bn, hz, c8, hA, hB, hC, c9, da, hD, hE, hF, hG, hH, hI, db, hJ int32
	var hK, hL, hM, hN, hO, dc, y, hP, bo, z, dd, de, hQ, hR, bp, hS int32
	var hT, bq, hU, df, hV, Q, dg, aE, br, bs, dh, hW, aF, hX, di, dj int32
	var dk, i, j, k, l, n, o, hY, bt, bu, bv, bw, bx, by, hZ, h0 int32
	var h1, bz, bA, bB, bC, bD, bE, h2, h3, h4, dl, dm, dn, do, dp, dq int32
	var h5, h6, h7, p, q, r, s, t, u, v, h8, h9, ia, ib, ic, id int32
	var F, ie, ig, ih int32
	var dr, ae int64
	_ = gw
	e = 0
	ds = m.G1
	if ds == 2 {
		goto s
	}
	c = l0
	w = l1
	bF = e
	bG = e
	bH = e
	bI = e
	bJ = e
t:
	dE = m.G1
	if dE == 2 {
		goto u
	}
	f = e
v:
	dL = m.G1
	if dL == 0 {
		goto w
	}
	af = bF
	R = bG
	S = bH
	ag = bI
	T = bJ
x:
	dV = m.G1
	if dV == 0 {
		goto y
	}
	d = w
	U = af
z:
	dY = m.G1
	if dY == 0 {
		goto A
	}
	V = ag
B:
	dZ = m.G1
	bS = 0
	if base.B2i32(dZ == bS)|base.B2i32(f == bS) != 0 {
		goto C
	}
D:
	ew = m.G1
	if ew == 0 {
		goto E
	}
	aj = U
	ak = R
	x = S
F:
	ex = m.G1
	if aj != 0 {
		goto G
	}
	b6 = 1
H:
	if b6 != 0 {
		goto I
	}
	I = ak
J:
	fg = m.G1
	if fg == 0 {
		goto K
	}
	ct = aj
	Y = I
	cu = x
	C = V
L:
	fu = m.G1
	if fu == 0 {
		goto M
	}
	a2 = ct
	a3 = cu
N:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(f == 2) != 0 {
		goto O
	}
P:
	gU = m.G1
	if gU == 0 {
		goto Q
	}
	ac = a2
	ad = a3
R:
	gX = m.G1
	if ac != 0 {
		goto S
	}
	cT = 1
T:
	if cT != 0 {
		goto U
	}
	ay = ac
V:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
	az = ay
X:
	g5 = m.G1
	g6 = m.G1
	if g6 != 0 {
		goto Y
	}
	cV = d + 24
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aA = cW
	h = cV
	aB = d + 8
	cX = base.B2i32(cW != 1)
Z:
	if cX != 0 {
		goto aa
	}
	cY = 1
ab:
	if cY != 0 {
		goto ac
	}
	y = aA
ad:
	hP = m.G1
	if hP == 0 {
		goto ae
	}
	di = d
	dj = az
	dk = aB
af:
	i = c
	j = di
	k = dj
	l = y
	n = h
	o = dk
b:
	hY = m.G1
	if hY == 0 {
		goto ag
	}
	bt = i
	bu = j
	bv = k
	bw = l
	bx = n
	by = o
ah:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
aj:
	h1 = m.G1
	if h1 == 0 {
		goto ak
	}
	bz = bt
	bA = bu
	bB = bv
	bC = bw
	bD = bx
	bE = by
al:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
an:
	h4 = m.G1
	if h4 == 0 {
		goto ao
	}
	dl = bz
	dm = bA
	dn = bB
	do = bC
	dp = bD
	dq = bE
ap:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
ar:
	h7 = m.G1
	if h7 == 0 {
		goto as
	}
	m.StepsLeft = b
	return
s:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 28
	dw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = dx
	w = dD
	bF = dy
	bG = dz
	bH = dA
	bI = dB
	bJ = dC
	goto t
a:
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = v
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 4
	id = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = T
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 28
	m.StepsLeft = b
	return
u:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	f = dK
	goto v
w:
	dM = m.G0
	bK = dM - 16
	m.G0 = bK
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	if bL != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(w))) = c + 160
	bM = c + 164
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(w+4))) = bN
	*(*int32)(unsafe.Add(a, uint32(bN))) = w
	*(*int32)(unsafe.Add(a, uint32(bM))) = w
	aG = c + 168
	dQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ + 1
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	bO = 0
	bP = base.B2i32(aH == bO)
	if bP == bO {
		goto av
	}
	bR = aH
aw:
	dU = *(*int32)(unsafe.Add(a, uint32(aG)))
	af = base.B2i32(dU != 1)
	R = bR
	S = c - -64
	ag = bP
	T = bK
	goto x
at:
	dN = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(dO+320))) = uint8(dP)
	goto au
av:
	dR = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR+12)))
	bQ = dS + 320
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(dT)
	bR = bQ
	goto aw
y:
	if af != 0 {
		i = c
		j = w
		k = af
		l = R
		n = S
		o = ag
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, _consts[45]))
	dX = *(*int32)(unsafe.Add(a, uint32(w+16)))
	d = dX
	U = dW
	goto z
A:
	if U != 0 {
		ct = U
		Y = R
		cu = S
		C = ag
		goto L
	}
	V = d + 8
	goto B
C:
	W = 0
	d0 = m.G1
	if d0 == 2 {
		goto ax
	}
	bT = W
	bU = W
	bV = W
	bW = W
ay:
	d9 = m.G1
	if d9 == 2 {
		goto az
	}
	bX = W
aA:
	eg = m.G1
	if eg == 0 {
		goto aB
	}
	aK = bT
	aL = bU
	aM = bV
	aN = bW
aC:
	ej = m.G1
	b3 = 0
	if base.B2i32(ej == b3)|base.B2i32(bX == b3) != 0 {
		goto aD
	}
aE:
	el = m.G1
	if el == 0 {
		goto aF
	}
f:
	ev = m.G1
	if ev == 1 {
		p = c
		q = d
		r = U
		s = R
		t = S
		u = V
		v = 0
		goto a
	}
	goto D
ax:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 16
	d4 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bT = d8
	bU = d5
	bV = d6
	bW = d7
	goto ay
aG:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = 0
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aK
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 16
	goto f
az:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bX = ef
	goto aA
aB:
	eh = m.G0
	aI = eh - 16
	m.G0 = aI
	bY = *(*int32)(unsafe.Add(a, _consts[46]))
	bZ = *(*int32)(unsafe.Add(a, _consts[45]))
	if bZ != 0 {
		aJ = bZ
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = b0
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	if b2 == b1 {
		aJ = b1
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	aJ = ei
g:
	aK = bY
	aL = bY + 48
	aM = aI
	aN = aJ
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn9086(m, aN, aK, aL)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aG
	}
	goto aE
aF:
	m.G0 = aM + 16
	goto f
E:
	b4 = d + 24
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aj = base.B2i32(b5 != 1)
	ak = b5
	x = b4
	goto F
G:
	b6 = ex
	goto H
I:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 1) != 0 {
		goto aH
	}
aI:
	fe = m.G1
	if fe != 0 {
		goto aJ
	}
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	cl = ff
aK:
	I = cl
	goto J
aH:
	aO = 0
	ez = m.G1
	if ez == 2 {
		goto aL
	}
	b8 = aO
	b9 = aO
aM:
	eG = m.G1
	if eG == 2 {
		goto aN
	}
	aP = aO
aO:
	eN = m.G1
	if eN == 0 {
		goto aP
	}
	al = b8
	G = b9
aQ:
	eQ = m.G1
	if eQ == 0 {
		goto aR
	}
	am = al
aS:
	eR = m.G1
	cb = 0
	if base.B2i32(eR == cb)|base.B2i32(aP == cb) != 0 {
		goto aT
	}
aU:
	eT = m.G1
	if eT == 0 {
		goto aV
	}
	ce = am
aW:
	B = ce
h:
	eV = m.G1
	if eV == 0 {
		goto aX
	}
	H = B
c:
	eY = m.G1
	if eY != 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	eZ = Fn4448(m, H)
	a = m.M
	b = m.StepsLeft
	cf = eZ
aZ:
	aS = cf
a0:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(aP == 1) != 0 {
		goto a1
	}
a2:
	e2 = m.G1
	if e2 == 0 {
		goto a3
	}
i:
	ck = 1
	fd = m.G1
	if fd == ck {
		p = c
		q = d
		r = aj
		s = ak
		t = x
		u = V
		v = ck
		goto a
	}
	goto aI
aL:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 8
	eD = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(b7)))
	eF = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b8 = eE
	b9 = eF
	goto aM
j:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = ci
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ch
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = G
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 8
	goto i
aN:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	aP = eM
	goto aO
aP:
	eO = m.G0
	ca = eO - 16
	m.G0 = ca
	eP = *(*int32)(unsafe.Add(a, _consts[45]))
	al = eP
	G = ca
	goto aQ
aR:
	if al != 0 {
		B = al
		goto h
	}
	am = G + 8
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn9085(m, am)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		ch = am
		ci = 0
		goto j
	}
	goto aU
aV:
	cc = *(*int32)(unsafe.Add(a, _consts[45]))
	if cc != 0 {
		B = cc
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aQ
	aR = 0
	if aQ == aR {
		H = aR
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if cd == 0 {
		H = aR
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(cd+12)))
	ce = eU
	goto aW
aX:
	if B == 0 {
		H = B
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, _consts[47]))
	if eW != 0 {
		H = B
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(B+328)))
	aS = eX
	goto a0
aY:
	cf = H
	goto aZ
a1:
	m.StepsLeft = b - 1
	Fn4497(m, aS)
	a = m.M
	b = m.StepsLeft
	cg = 1
	e1 = m.G1
	if e1 == cg {
		ch = aS
		ci = cg
		goto j
	}
	goto a2
a3:
	e3 = *(*int32)(unsafe.Add(a, _consts[45]))
	if e3 == 0 {
		goto a4
	}
a5:
	m.G0 = G + 16
	goto i
a4:
	m.StepsLeft = b - 1
	Fn9088(m, G+8)
	a = m.M
	b = m.StepsLeft
	goto a5
aJ:
	cl = ak
	goto aK
K:
	aT = c + 268
	*(*int32)(unsafe.Add(a, uint32(aT))) = V
	X = d + 12
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(c+272))) = cm
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(cm))) = aT
	*(*int32)(unsafe.Add(a, uint32(X))) = aT
	cn = c + 324
	fh = *(*int32)(unsafe.Add(a, uint32(cn)))
	if fh == 0 {
		goto a6
	}
a7:
	aV = c + 264
	fl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fl == 3 {
		bt = c
		bu = d
		bv = aV
		bw = I
		bx = x
		by = X
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 2
	co = d + 28
	fm = *(*int32)(unsafe.Add(a, uint32(co)))
	aW = fm + 1
	*(*int32)(unsafe.Add(a, uint32(co))) = aW
	cp = *(*int32)(unsafe.Add(a, _consts[45]))
	if cp == 0 {
		goto a8
	}
	cq = cp
a9:
	fn = *(*int32)(unsafe.Add(a, uint32(c+328)))
	ao = cq + 332
	fo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if fn != fo {
		J = ao
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	J = ao
d:
	fp = *(*int32)(unsafe.Add(a, _consts[45]))
	if fp != 0 {
		i = c
		j = J
		k = aW
		l = I
		n = x
		o = X
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[46]))
	cr = K + 48
	aZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	fq = *(*int32)(unsafe.Add(a, uint32(K+44)))
	fr = *(*int32)(unsafe.Add(a, uint32(K+184)))
	if fq != fr {
		a0 = aZ
		goto k
	}
	fs = *(*int32)(unsafe.Add(a, uint32(K+188)))
	if fs != aZ {
		a0 = aZ
		goto k
	}
	ft = *(*int32)(unsafe.Add(a, uint32(K+48)))
	a0 = ft
k:
	cs = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	if cs == 0 {
		goto ba
	}
bb:
	i = c
	j = J
	k = aW
	l = I
	n = x
	o = X
	goto b
a6:
	fi = m.G0
	aU = fi - 16
	m.G0 = aU
	fj = *(*int32)(unsafe.Add(a, _consts[45]))
	if fj == 0 {
		goto bc
	}
bd:
	m.G0 = aU + 16
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	goto a7
bc:
	fk = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = fk
	goto bd
a8:
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = an
	if an == 0 {
		J = an
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if aX == 0 {
		J = aX
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	if aY == 0 {
		J = aY
		goto d
	}
	cq = aY
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(K+44))) = 0
	goto bb
M:
	Z = d + 24
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cv != 0 {
		a2 = Z
		a3 = cv
		goto N
	}
	aa = c + 268
	*(*int32)(unsafe.Add(a, uint32(aa))) = d + 8
	cw = d + 12
	ap = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(c+272))) = ap
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aa
	*(*int32)(unsafe.Add(a, uint32(cw))) = aa
	aq = c + 324
	fv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if fv == 0 {
		goto be
	}
bf:
	ar = c + 264
	fz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if fz == 3 {
		bz = ar
		bA = aq
		bB = Z
		bC = ap
		bD = aa
		bE = C
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	i = ar
	j = aq
	k = Z
	l = ap
	n = aa
	o = C
	goto b
be:
	fw = m.G0
	a1 = fw - 16
	m.G0 = a1
	fx = *(*int32)(unsafe.Add(a, _consts[45]))
	if fx == 0 {
		goto bg
	}
bh:
	m.G0 = a1 + 16
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	goto bf
bg:
	fy = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = fy
	goto bh
O:
	fB = m.G1
	if fB == 2 {
		goto bi
	}
	cx = 0
	cy = e
	cz = e
	cA = e
bj:
	fK = m.G1
	if fK == 2 {
		goto bk
	}
	a4 = e
bl:
	fR = m.G1
	if fR == 0 {
		goto bm
	}
	ab = cx
	g = cy
	aw = cz
	a7 = cA
bn:
	f4 = m.G1
	cH = 0
	if base.B2i32(f4 == cH)|base.B2i32(a4 == cH) != 0 {
		goto bo
	}
bp:
	f6 = m.G1
	if f6 == 0 {
		goto bq
	}
	a8 = ab
	a9 = aw
br:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(a4 == 1) != 0 {
		goto bs
	}
bt:
	gJ = m.G1
	if gJ == 0 {
		goto bu
	}
l:
	gT = m.G1
	if gT == 1 {
		p = c
		q = d
		r = a2
		s = Y
		t = a3
		u = C
		v = 2
		goto a
	}
	goto P
bi:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 16
	fF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(as)))
	fH = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	cx = fI
	cy = fG
	cz = fH
	cA = fJ
	goto bj
m:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = cS
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = g
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a7
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 16
	goto l
bk:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	a4 = fQ
	goto bl
bm:
	fS = m.G0
	D = fS + -64
	m.G0 = D
	a5 = 0
	cB = *(*int32)(unsafe.Add(a, _consts[45]))
	if cB == a5 {
		goto bv
	}
	at = cB
bw:
	if at != 0 {
		goto bx
	}
by:
	au = at
n:
	fV = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if fV == 1 {
		goto bz
	}
bA:
	if au == 0 {
		goto bB
	}
	cE = au + 328
bC:
	f1 = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = f1
bD:
	av = cF
bE:
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = dr
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = dr
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 2529
	cG = av + 16
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	ab = cG
	g = D
	aw = av
	a7 = f3
	goto bn
bF:
	f2 = *(*int32)(unsafe.Add(a, uint32(at+328)))
	av = f2
	goto bE
bv:
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a6
	if a6 == 0 {
		au = a5
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(a6+28)))
	if cC == 0 {
		au = a5
		goto n
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	at = fT
	goto bw
bx:
	fU = *(*int32)(unsafe.Add(a, _consts[47]))
	if fU == 0 {
		goto bF
	}
	goto by
bz:
	fW = *(*int32)(unsafe.Add(a, _consts[46]))
	cD = fW + 616
	fX = *(*int32)(unsafe.Add(a, uint32(cD)))
	if fX != 0 {
		cE = cD
		goto bC
	}
	goto bA
bB:
	fY = *(*int32)(unsafe.Add(a, _consts[46]))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY+32)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ+328)))
	cF = f0
	goto bD
bo:
	m.StepsLeft = b - 1
	Fn4497(m, aw)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		cQ = ab
		cR = aw
		cS = 0
		goto m
	}
	goto bp
bq:
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	cI = 32
	f8 = f7 | cI
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(f8)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ae
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(base.B2i32(a7&cI == 0))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = ae
	cJ = g + 4
	a8 = cJ
	a9 = cJ
	goto br
bs:
	ba = 0
	ga = m.G1
	if ga == 2 {
		goto bG
	}
	bb = 2530
	bc = a9
	bd = 2531
	be = a8
	cK = ba
	cL = ba
bH:
	gl = m.G1
	if gl == 2 {
		goto bI
	}
	cM = ba
bJ:
	gt = m.G1
	if gt == 0 {
		goto bK
	}
	bg = cK
	bh = cL
bL:
	gv = m.G1
	cO = 0
	if base.B2i32(gv == cO)|base.B2i32(cM == cO) != 0 {
		goto bM
	}
bN:
	gy = m.G1
	if gy == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cP = 1
	gI = m.G1
	if gI == cP {
		cQ = a8
		cR = a9
		cS = cP
		goto m
	}
	goto bt
bG:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 24
	ge = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(L)))
	gg = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(L)+16))
	gk = *(*int32)(unsafe.Add(a, uint32(L)+20))
	bb = gf
	bc = gg
	bd = gh
	be = gi
	cK = gk
	cL = gj
	goto bH
bP:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bb
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = bg
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 24
	goto o
bI:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cM = gs
	goto bJ
bK:
	gu = m.G0
	bf = gu - 16
	m.G0 = bf
	cN = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = cN
	bg = cN
	bh = bf
	goto bL
bM:
	m.StepsLeft = b - 1
	gw = Fn4149(m, bg, bb, bc, bd, be)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto bP
	}
	goto bN
bO:
	m.G0 = bh + 16
	goto o
bu:
	m.G0 = g - -64
	goto l
Q:
	*(*int32)(unsafe.Add(a, _consts[45])) = 0
	gV = *(*int32)(unsafe.Add(a, _consts[49]))
	gW = *(*int32)(unsafe.Add(a, _consts[50]))
	ac = gW
	ad = gV
	goto R
S:
	cT = gX
	goto T
U:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(f == 3) != 0 {
		goto bQ
	}
	bi = ac
bR:
	g1 = m.G1
	if g1 == 0 {
		goto bS
	}
bT:
	ay = bi
	goto V
bQ:
	m.StepsLeft = b - 1
	gZ = Fn7939(m, 16898032, 10)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		p = c
		q = d
		r = ac
		s = Y
		t = ad
		u = C
		v = 3
		goto a
	}
	bi = gZ
	goto bR
bS:
	*(*int32)(unsafe.Add(a, _consts[50])) = bi
	goto bT
W:
	cU = 0
	m.StepsLeft = b - 1
	g3 = Fn8625(m, ad, ay, cU, cU)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		p = c
		q = d
		r = ay
		s = Y
		t = ad
		u = C
		v = 4
		goto a
	}
	az = g3
	goto X
Y:
	aA = Y
	h = ad
	aB = C
	cX = az
	goto Z
aa:
	cY = g5
	goto ab
ac:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 5) != 0 {
		goto bU
	}
bV:
	hN = m.G1
	if hN != 0 {
		goto bW
	}
	hO = *(*int32)(unsafe.Add(a, uint32(h)))
	dc = hO
bX:
	y = dc
	goto ad
bU:
	bj = 0
	g8 = m.G1
	if g8 == 2 {
		goto bY
	}
	c0 = bj
	c1 = bj
bZ:
	hf = m.G1
	if hf == 2 {
		goto b0
	}
	bk = bj
b1:
	hm = m.G1
	if hm == 0 {
		goto b2
	}
	aC = c0
	O = c1
b3:
	hp = m.G1
	if hp == 0 {
		goto b4
	}
	aD = aC
b5:
	hq = m.G1
	c3 = 0
	if base.B2i32(hq == c3)|base.B2i32(bk == c3) != 0 {
		goto b6
	}
b7:
	hs = m.G1
	if hs == 0 {
		goto b8
	}
	c6 = aD
b9:
	E = c6
p:
	hu = m.G1
	if hu == 0 {
		goto ca
	}
	P = E
e:
	hx = m.G1
	if hx != 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	hy = Fn4448(m, P)
	a = m.M
	b = m.StepsLeft
	c7 = hy
cc:
	bn = c7
cd:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(bk == 1) != 0 {
		goto ce
	}
cf:
	hB = m.G1
	if hB == 0 {
		goto cg
	}
q:
	hM = m.G1
	if hM == 1 {
		p = c
		q = d
		r = az
		s = aA
		t = h
		u = aB
		v = 5
		goto a
	}
	goto bV
bY:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 8
	hc = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(cZ)))
	he = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c0 = hd
	c1 = he
	goto bZ
r:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = da
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(db))) = c9
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = O
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 8
	goto q
b0:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	bk = hl
	goto b1
b2:
	hn = m.G0
	c2 = hn - 16
	m.G0 = c2
	ho = *(*int32)(unsafe.Add(a, _consts[45]))
	aC = ho
	O = c2
	goto b3
b4:
	if aC != 0 {
		E = aC
		goto p
	}
	aD = O + 8
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn9085(m, aD)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		c9 = aD
		da = 0
		goto r
	}
	goto b7
b8:
	c4 = *(*int32)(unsafe.Add(a, _consts[45]))
	if c4 != 0 {
		E = c4
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bl
	bm = 0
	if bl == bm {
		P = bm
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bl+28)))
	if c5 == 0 {
		P = bm
		goto e
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c5+12)))
	c6 = ht
	goto b9
ca:
	if E == 0 {
		P = E
		goto e
	}
	hv = *(*int32)(unsafe.Add(a, _consts[47]))
	if hv != 0 {
		P = E
		goto e
	}
	hw = *(*int32)(unsafe.Add(a, uint32(E+328)))
	bn = hw
	goto cd
cb:
	c7 = P
	goto cc
ce:
	m.StepsLeft = b - 1
	Fn4497(m, bn)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	hA = m.G1
	if hA == c8 {
		c9 = bn
		da = c8
		goto r
	}
	goto cf
cg:
	hC = *(*int32)(unsafe.Add(a, _consts[45]))
	if hC == 0 {
		goto ch
	}
ci:
	m.G0 = O + 16
	goto q
ch:
	m.StepsLeft = b - 1
	Fn9088(m, O+8)
	a = m.M
	b = m.StepsLeft
	goto ci
bW:
	dc = aA
	goto bX
ae:
	bo = c + 268
	*(*int32)(unsafe.Add(a, uint32(bo))) = aB
	z = d + 12
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c+272))) = dd
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(dd))) = bo
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	de = c + 324
	hQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if hQ == 0 {
		goto cj
	}
ck:
	bq = c + 264
	hU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if hU == 3 {
		dl = c
		dm = d
		dn = bq
		do = y
		dp = h
		dq = z
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = 2
	df = d + 28
	hV = *(*int32)(unsafe.Add(a, uint32(df)))
	Q = hV + 1
	*(*int32)(unsafe.Add(a, uint32(df))) = Q
	dg = *(*int32)(unsafe.Add(a, _consts[45]))
	if dg == 0 {
		goto cl
	}
	dh = dg
cm:
	hW = *(*int32)(unsafe.Add(a, uint32(c+328)))
	aF = dh + 332
	hX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if hW != hX {
		i = c
		j = aF
		k = Q
		l = y
		n = h
		o = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	di = aF
	dj = Q
	dk = z
	goto af
cj:
	hR = m.G0
	bp = hR - 16
	m.G0 = bp
	hS = *(*int32)(unsafe.Add(a, _consts[45]))
	if hS == 0 {
		goto cn
	}
co:
	m.G0 = bp + 16
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	goto ck
cn:
	hT = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = hT
	goto co
cl:
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aE
	if aE == 0 {
		i = c
		j = aE
		k = Q
		l = y
		n = h
		o = z
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	if br == 0 {
		i = c
		j = br
		k = Q
		l = y
		n = h
		o = z
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br+12)))
	if bs == 0 {
		i = c
		j = bs
		k = Q
		l = y
		n = h
		o = z
		goto b
	}
	dh = bs
	goto cm
ag:
	m.G0 = T + 16
	m.StepsLeft = b
	return
ai:
	m.StepsLeft = b - 1
	Fn4013(m, 16882714, 0)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		p = bt
		q = bu
		r = bv
		s = bw
		t = bx
		u = by
		v = 6
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn4013(m, 16882714, 0)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		p = bz
		q = bA
		r = bB
		s = bC
		t = bD
		u = bE
		v = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn4013(m, 16882714, 0)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		p = dl
		q = dm
		r = dn
		s = do
		t = dp
		u = dq
		v = 8
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6832(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, fv, fw, fx, fy, fz, I, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, aF, dg, b6, a8, aG, aH, J, i, x, dh, aI, fL, fM, fN int32
	var fO, fP, fQ, fR, j, fS, fT, b7, di, fU, b8, dj, fV, fW, a9, h int32
	var fX, fY, b9, dk, fZ, dl, f0, f1, ba, dm, dn, f2, do, aJ, bb, f3 int32
	var dp, bc, f4, f5, f6, f7, f8, aw, f9, ga, gb, gc, gd, ge, bd, ca int32
	var cb, cc, cd, dq, gf, gg, gh, gi, gj, gk, gl, dr, gm, gn, ce, gp int32
	var ds, gq, gr, dt, gs, gt, gu, gv, gw, gx, gy, ax, gz, gA, gB, du int32
	var gC, cf, gD, c, dv, dw, gE, cg, gF, be, ch, bf, dx, dy, dz, bg int32
	var K, ad, Y, C, e, gG, ci, cj, gH, dA, ck, gI, cl, gJ, gK, gL int32
	var gM, gN, bh, gO, gP, gQ, gR, ay, ao, dB, dC, gS, gT, gU, gV, gW int32
	var gX, gY, aK, gZ, g0, dD, L, bi, g1, dE, g2, dF, g3, g4, cm, g5 int32
	var Z, g6, aL, g7, g8, g9, ha, dG, hb, cn, hc, aM, hd, bj, bk, he int32
	var hf, hg, hh, hi, bl, hj, dH, hk, hl, dI, co, hm, bm, bn, bo, bp int32
	var hn, ho, hp, hq, hr, hs, bq, ht, hu, hv, dJ, dK, hw, dL, dM, aN int32
	var hx, dN, dO, hy, dP, dQ, aO, br, hz, cp, dR, dS, az, aP, bs, cq int32
	var hA, hB, hC, dT, hD, dU, bt, dV, cr, cs, ct, hE, dW, aA, aB, aa int32
	var hF, aQ, dX, hG, dY, dZ, d0, d1, d2, d3, cu, A, D, d, f, B int32
	var hH, d4, hI, d5, d6, d7, d8, bu, hJ, d9, hK, cv, hL, hM, hN, hO int32
	var hP, bv, hQ, hR, hS, hT, aC, ap, ea, eb, hU, hV, hW, hX, hY, hZ int32
	var h0, aR, h1, h2, ec, N, bw, h3, ed, h4, ee, h5, h6, cw, h7, ab int32
	var h8, aS, h9, ia, ib, ic, ef, id, cx, ie, aT, ig, bx, by, ih, ii int32
	var ij, ik, il, bz, im, eg, in, io, eh, cy, ip, bA, bB, bC, bD, iq int32
	var ir, is, it, iu, iv, bE, iw, ix, iy, ei, iz, ej, y, iA, g, iB int32
	var ek, iC, cz, iD, iE, cA, cB, cC, iF, cD, iG, iH, iI, iJ, iK, cE int32
	var iL, iM, iN, aU, el, em, iO, iP, iQ, iR, iS, iT, iU, en, iV, eo int32
	var iW, bF, bG, iX, ep, cF, iY, iZ, aq, i0, cG, eq, i1, er, es, i2 int32
	var i3, i4, i5, i6, i7, cH, i8, i9, ja, et, jb, eu, cI, ac, jc, jd int32
	var je, aV, jf, jg, ev, ar, aW, jh, ji, jj, jk, ew, bH, jl, jm, jn int32
	var aX, jo, jp, jq, bI, jr, aY, ae, as, js, cJ, jt, ju, cK, jv, ex int32
	var ey, ez, eA, aZ, bJ, bK, jw, cL, eB, eC, a0, bL, jx, jy, jz, jA int32
	var eD, cM, eE, eF, eG, eH, jB, eI, cN, cO, cP, cQ, jC, eJ, cR, cS int32
	var cT, cU, jD, jE, cV, cW, cX, cY, jF, cZ, jG, jH, jI, jJ, jK, c0 int32
	var jL, jM, jN, a1, eK, eL, jO, jP, jQ, jR, jS, jT, jU, eM, jV, eN int32
	var jW, bM, bN, jX, eO, c1, jY, jZ, at, j0, c2, eP, j1, eQ, eR, j2 int32
	var j3, j4, j5, j6, j7, c3, j8, j9, ka, eS, kb, eT, a2, af, E, F int32
	var G, kc, kd, c4, c5, ke, kf, kg, bO, kh, a3, au, ki, kj, kk, kl int32
	var eU, bP, km, kn, ko, aD, kp, kq, kr, a4, ks, kt, ag, ah, ai, aj int32
	var ak, al, am, an, ku, c6, kv, kw, kx, ky, kz, eV, kA, kB, bQ, c7 int32
	var kC, kD, kE, kF, kG, kH, kI, kJ, eW, eX, kK, kL, eY, kM, kN, kO int32
	var kP, kQ, kR, kS, eZ, kT, kU, kV, e0, kW, e1, H, O, P, Q, R int32
	var S, T, U, V, W, kX, c8, e2, bR, bS, bT, bU, bV, bW, bX, bY int32
	var aE, bZ, e3, kY, kZ, a5, k0, e4, b0, k1, k2, k3, k4, k5, b1, k6 int32
	var k7, k8, k9, av, e5, e6, e7, la, lb, lc, ld, le, lf, lg, e8, lh int32
	var li, c9, e9, a6, lj, lk, da, b2, db, dc, ll, fa, lm, ln, b3, lo int32
	var fb, lp, lq, dd, lr, ls, lt, lu, lv, lw, b4, lx, ly, lz, fc, lA int32
	var b5, lB, lC, lD, lE, fd, fe, de, ff, fg, fh, fi, fj, fk, fl, fm int32
	var fn, fo, lF, lG, lH, lI, lJ, lK, lL, lM, fp, lN, lO, lP, lQ, lR int32
	var lS, lT, df, a7, lU, fq, lV, lW, lX, lY, fr, lZ, fs, l1, ft, l2 int32
	var l3, l4, l5, l6, fu, l7, l8, l9, ma, mb, mc, md, k, l, n, o int32
	var p, q, r, s, t, u, v, w, me, mf, mg, mh, mi, mj, X, mk int32
	var ml, mm int32
	_, _, _, _ = ji, jy, kj, lV
	z = 0
	fv = m.G1
	if fv == 2 {
		goto x
	}
	aF = l0
	dg = z
	b6 = z
	a8 = z
	aG = z
	aH = z
	J = z
	i = z
	x = z
	dh = z
	aI = z
y:
	fL = m.G1
	if fL == 2 {
		goto z
	}
	j = z
A:
	fS = m.G1
	if fS == 0 {
		goto B
	}
	a9 = dg
	h = dh
C:
	fX = m.G1
	if fX == 0 {
		goto D
	}
	aJ = a9
	bb = b6
E:
	f3 = m.G1
	dp = 0
	if base.B2i32(f3 == dp)|base.B2i32(j == dp) != 0 {
		goto F
	}
	cf = aF
G:
	gD = m.G1
	if gD == 0 {
		H = cf
		O = aJ
		P = bb
		Q = a8
		R = aG
		S = aH
		T = J
		U = i
		V = x
		W = aI
		goto b
	}
	c = cf
	dv = aJ
	dw = bb
H:
	gE = m.G1
	if gE == 0 {
		goto I
	}
	bg = dv
	K = dw
	ad = a8
	Y = aG
	C = aH
	e = aI
J:
	gG = m.G1
	if gG == 0 {
		goto K
	}
	cj = bg
L:
	gH = m.G1
	if gH == 0 {
		goto M
	}
	ck = cj
N:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(j == 1) != 0 {
		goto O
	}
	dL = K
P:
	dM = ck
	aN = dL
Q:
	hx = m.G1
	if hx == 0 {
		goto R
	}
	dR = dM
	dS = aN
	az = ad
S:
	aP = dR
	bs = dS
	cq = Y
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(j == 2) != 0 {
		goto U
	}
	dT = cq
V:
	hD = m.G1
	if hD == 0 {
		goto W
	}
	cr = aP
	cs = bs
	ct = dT
X:
	hE = m.G1
	if hE == 0 {
		H = c
		O = cr
		P = cs
		Q = az
		R = ct
		S = C
		T = J
		U = i
		V = x
		W = e
		goto b
	}
	dW = cr
	aA = cs
	aB = az
	aa = ct
Y:
	hF = m.G1
	if hF == 0 {
		goto Z
	}
	d1 = dW
	d2 = C
	d3 = J
aa:
	cu = d1
	A = aA
	D = aB
	d = aa
	f = d2
	B = d3
j:
	hH = m.G1
	if hH == 0 {
		goto ab
	}
	bu = cu
ac:
	hJ = m.G1
	if D != 0 {
		goto ad
	}
	d9 = 1
ae:
	if d9 != 0 {
		goto af
	}
	y = A
ag:
	iA = m.G1
	if iA != 0 {
		goto ah
	}
	g = y & 1
ai:
	iB = m.G1
	if iB == 0 {
		goto aj
	}
	cz = bu
ak:
	iD = m.G1
	if iD|cz == 0 {
		goto al
	}
	cB = cz
	cC = i
am:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(j == 4) != 0 {
		goto an
	}
	eu = cC
ao:
	cI = cB
	ac = eu
ap:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(j == 5) != 0 {
		goto aq
	}
	aV = D
ar:
	jf = m.G1
	if jf == 0 {
		goto as
	}
	ev = cI
at:
	ar = ev
	aW = aV
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(j == 6) != 0 {
		goto av
	}
aw:
	jk = m.G1
	if jk == 0 {
		goto ax
	}
	bH = aW
ay:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(j == 7) != 0 {
		goto az
	}
	aX = ar
aA:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(j == 8) != 0 {
		goto aB
	}
	bI = bH
aC:
	jr = m.G1
	if base.B2i32(jr == 0)&base.B2i32(bI != 3) != 0 {
		ar = aX
		aW = bI
		goto au
	}
	aY = aX
	ae = bI
	as = ac
d:
	js = m.G1
	if js != 0 {
		goto aD
	}
	cJ = f | e
aE:
	jt = m.G1
	if jt == 0 {
		goto aF
	}
	aZ = cJ
	bJ = B
	bK = as
aG:
	jw = m.G1
	if jw == 0 {
		goto aH
	}
	eB = aZ
	eC = ae
aI:
	a0 = eB
	bL = eC
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(j == 9) != 0 {
		goto aK
	}
aL:
	jA = m.G1
	if jA == 0 {
		goto aM
	}
	eE = a0
	eF = bL
aN:
	eG = eE
	eH = eF
aO:
	jB = m.G1
	if jB != 0 {
		goto aP
	}
	eI = f
aQ:
	cN = eH
	cO = bJ
	cP = bK
	cQ = eI
aR:
	jC = m.G1
	if g != 0 {
		goto aS
	}
	eJ = 1
aT:
	if eJ == 0 {
		cV = cQ
		cW = cN
		cX = cO
		cY = cP
		goto aU
	}
	cR = cQ
	cS = cN
	cT = cO
	cU = cP
aV:
	jD = m.G1
	if jD == 0 {
		goto aW
	}
aX:
	cV = cR
	cW = cS
	cX = cT
	cY = cU
aU:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(j == 10) != 0 {
		goto aY
	}
	eT = y
aZ:
	a2 = cV
	af = eT
	E = cW
	F = cX
	G = cY
a0:
	kc = m.G1
	if kc == 0 {
		goto a1
	}
	c5 = a2
a2:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(j == 11) != 0 {
		goto a3
	}
	bO = c5
a4:
	kh = m.G1
	if base.B2i32(kh == 0)&base.B2i32(bO == 3) != 0 {
		H = c
		O = bO
		P = af
		Q = E
		R = d
		S = f
		T = F
		U = G
		V = g
		W = e
		goto b
	}
	a3 = bO
	au = af
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(j == 12) != 0 {
		goto a6
	}
a7:
	kl = m.G1
	if kl == 0 {
		goto a8
	}
	bP = a3
a9:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(j == 13) != 0 {
		goto ba
	}
	aD = au
bb:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(j == 14) != 0 {
		goto bc
	}
	a4 = bP
bd:
	ks = m.G1
	if base.B2i32(ks == 0)&base.B2i32(a4 != 3) != 0 {
		a3 = a4
		au = aD
		goto a5
	}
	kt = m.G1
	if kt == 0 {
		H = c
		O = a4
		P = aD
		Q = E
		R = d
		S = f
		T = F
		U = G
		V = g
		W = e
		goto b
	}
	ag = a4
	ah = aD
	ai = E
	aj = d
	ak = f
	al = F
	am = G
	an = g
c:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(j == 15) != 0 {
		goto be
	}
	e1 = c
bf:
	H = e1
	O = ag
	P = ah
	Q = ai
	R = aj
	S = ak
	T = al
	U = am
	V = an
	W = e
b:
	kX = m.G1
	if kX == 0 {
		goto bg
	}
	c8 = H
	e2 = O
	bR = P
	bS = j
	bT = Q
	bU = R
	bV = S
	bW = T
	bX = U
	bY = V
	aE = h
	bZ = W
	e3 = z
bh:
	kY = m.G1
	if kY == 0 {
		goto bi
	}
	a5 = e2
bj:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(bS == 16) != 0 {
		goto bk
	}
	b5 = c8
bl:
	lB = m.G1
	if lB == 0 {
		goto bm
	}
bn:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(bS == 17) != 0 {
		goto bo
	}
bp:
	lE = m.G1
	if lE == 0 {
		goto bq
	}
	fd = b5
	fe = a5
	de = bR
	ff = bS
	fg = bT
	fh = bU
	fi = bV
	fj = bW
	fk = bX
	fl = bY
	fm = aE
	fn = bZ
	fo = e3
br:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(ff == 18) != 0 {
		goto bs
	}
bt:
	md = m.G1
	if md == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 44
	fz = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(I)))
	fB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(I)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(I)+24))
	fF = *(*int32)(unsafe.Add(a, uint32(I)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(I)+32))
	fH = *(*int32)(unsafe.Add(a, uint32(I)+36))
	fI = *(*int32)(unsafe.Add(a, uint32(I)+40))
	fJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aF = fA
	dg = fJ
	b6 = fK
	a8 = fB
	aG = fC
	aH = fD
	J = fE
	i = fF
	x = fG
	dh = fH
	aI = fI
	goto y
a:
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = w
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 4
	mj = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(X))) = k
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = v
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 44
	m.StepsLeft = b
	return 0
z:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	j = fR
	goto A
B:
	fT = m.G0
	b7 = 16
	di = fT - b7
	m.G0 = di
	fU = m.G0
	b8 = fU - b7
	m.G0 = b8
	dj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = dj
	fV = *(*int32)(unsafe.Add(a, uint32(dj+8)))
	m.StepsLeft = b - 1
	fW = Fn8588(m, fV)
	a = m.M
	b = m.StepsLeft
	m.G0 = b8 + b7
	a9 = base.B2i32(fW != 0)
	h = di
	goto C
D:
	if a9 != 0 {
		c = aF
		dv = a9
		dw = b6
		goto H
	}
	fY = m.G0
	b9 = fY - 16
	m.G0 = b9
	dk = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = dk
	fZ = *(*int32)(unsafe.Add(a, uint32(dk+8)))
	m.StepsLeft = b - 1
	dl = Fn8605(m, fZ)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		goto bv
	}
	ba = 0
bw:
	m.G0 = b9 + 16
	dm = 0
	dn = base.B2i32(ba&1 == dm)
	if dn == dm {
		goto bx
	}
	m.StepsLeft = b - 1
	f2 = Fn7945(m, ba)
	a = m.M
	b = m.StepsLeft
	do = f2
by:
	aJ = do
	bb = dn
	goto E
bv:
	f0 = *(*int32)(unsafe.Add(a, uint32(dl+8)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0+32)))
	ba = f1
	goto bw
bx:
	do = ba<<8 | 14
	goto by
F:
	bc = 0
	f4 = m.G1
	if f4 == 2 {
		goto bz
	}
	bd = aF
	ca = aJ
	cb = bc
	cc = bc
	cd = 3863
	dq = bc
bA:
	gf = m.G1
	if gf == 2 {
		goto bB
	}
	dr = bc
bC:
	gm = m.G1
	if gm == 0 {
		goto bD
	}
	ce = dq
bE:
	gp = m.G1
	ds = 0
	if base.B2i32(gp == ds)|base.B2i32(dr == ds) != 0 {
		goto bF
	}
	dt = bd
bG:
	gs = m.G1
	if gs == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gC = m.G1
	if gC == 1 {
		k = aF
		l = aJ
		n = bb
		o = a8
		p = aG
		q = aH
		r = J
		s = i
		t = x
		u = h
		v = aI
		w = 0
		goto a
	}
	cf = du
	goto G
bz:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 24
	f8 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ga = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	bd = f9
	ca = ga
	cb = gb
	cc = gc
	cd = gd
	dq = ge
	goto bA
bI:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bd
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = ce
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 24
	du = 0
	goto k
bB:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	dr = gl
	goto bC
bD:
	m.StepsLeft = b - 1
	gn = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	ce = gn
	goto bE
bF:
	m.StepsLeft = b - 1
	gq = Fn3843(m, bd, ca, cb, cc, cd, ce)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto bI
	}
	dt = gq
	goto bG
bH:
	du = dt
	goto k
I:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg&1040384 != 0 {
		goto bJ
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c+20)))
	be = gF
bK:
	ch = *(*int32)(unsafe.Add(a, uint32(be+4)))
	if ch == 2 {
		c8 = c
		e2 = be
		bR = ch
		bS = j
		bT = cg
		bU = aG
		bV = aH
		bW = J
		bX = i
		bY = x
		aE = h
		bZ = aI
		e3 = z
		goto bh
	}
	bf = 0
	dx = 1
	dy = *(*int32)(unsafe.Add(a, uint32(be)))
	dz = dy & dx
	bg = base.B2i32(dz == bf)
	K = ch
	ad = base.B2i32(c == bf) | base.B2i32(c&3 != bf) | base.B2i32(bf <= cg)
	Y = dy
	C = dx
	e = dz
	goto J
bJ:
	be = c + 16
	goto bK
K:
	if bg != 0 {
		dW = bg
		aA = K
		aB = ad
		aa = Y
		goto Y
	}
	ci = K & 1
	if ci != 0 {
		cj = ci
		goto L
	}
	cu = ci
	A = K
	D = ad
	d = Y
	f = 0
	B = Y
	goto j
M:
	if ad != 0 {
		dM = cj
		aN = K
		goto Q
	}
	dA = base.B2i32(K == -2147483647)
	if K == -2147483647 {
		H = c
		O = dA
		P = K
		Q = ad
		R = Y
		S = C
		T = J
		U = i
		V = x
		W = e
		goto b
	}
	ck = dA
	goto N
O:
	cl = 0
	gJ = m.G1
	if gJ == 2 {
		goto bL
	}
	ay = K
	ao = 3
	dB = cl
	dC = cl
bM:
	gS = m.G1
	if gS == 2 {
		goto bN
	}
	aK = cl
bO:
	gZ = m.G1
	if gZ == 0 {
		goto bP
	}
	L = dB
	bi = dC
bQ:
	g1 = m.G1
	if bi != 0 {
		goto bR
	}
	dE = 1
bS:
	if dE != 0 {
		goto bT
	}
	Z = ay
bU:
	g6 = m.G1
	if g6 != 0 {
		goto bV
	}
	aL = base.B2i32(Z == 0)
bW:
	g7 = m.G1
	if g7 == 0 {
		goto bX
	}
bY:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(aK == 1) != 0 {
		goto bZ
	}
	cn = Z
b0:
	hc = m.G1
	if hc == 0 {
		co = cn
		goto l
	}
	aM = cn
h:
	hd = m.G1
	if hd == 0 {
		goto b1
	}
	bj = aM
	bk = ao
b2:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(aK == 2) != 0 {
		goto b3
	}
b4:
	hg = m.G1
	if hg == 0 {
		goto b5
	}
	bl = bj
b6:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(aK == 3) != 0 {
		goto b7
	}
	dI = bl
b8:
	co = dI
l:
	hm = m.G1
	if hm == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dK = 1
	hw = m.G1
	if hw == dK {
		k = c
		l = ck
		n = K
		o = ad
		p = Y
		q = C
		r = J
		s = i
		t = x
		u = h
		v = e
		w = dK
		goto a
	}
	dL = dJ
	goto P
bL:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 16
	gN = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bh)))
	gP = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ay = gO
	ao = gR
	dB = gP
	dC = gQ
	goto bM
e:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = bp
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bm
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = bo
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 16
	dJ = 0
	goto m
bN:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	aK = gY
	goto bO
bP:
	g0 = m.G0
	dD = g0 - 16
	m.G0 = dD
	L = dD
	bi = base.B2i32(ay&1 == 0)
	goto bQ
bR:
	dE = g1
	goto bS
bT:
	g2 = m.G1
	dF = 0
	if base.B2i32(g2 == dF)|base.B2i32(aK == dF) != 0 {
		goto ca
	}
	cm = ay
cb:
	g5 = m.G1
	if g5 == 0 {
		co = cm
		goto l
	}
	Z = cm
	goto bU
ca:
	m.StepsLeft = b - 1
	g3 = Fn5919(m, ay, ao)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		bm = ay
		bn = ao
		bo = bi
		bp = 0
		goto e
	}
	cm = g3
	goto cb
bV:
	aL = bi
	goto bW
bX:
	if aL != 0 {
		aM = Z
		goto h
	}
	if Z&2 != 0 {
		aM = Z
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if g8&31 != 10 {
		aM = Z
		goto h
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	ha = Fn3314(m, Z, ao)
	a = m.M
	b = m.StepsLeft
	dG = 1
	hb = m.G1
	if hb == dG {
		bm = Z
		bn = ao
		bo = aL
		bp = dG
		goto e
	}
	cn = ha
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	bj = L + 12
	bk = L + 8
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn5883(m, bj, bk)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		bm = bj
		bn = bk
		bo = aL
		bp = 2
		goto e
	}
	goto b4
b5:
	hh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bl = hi
	goto b6
b7:
	dH = 1
	m.StepsLeft = b - 1
	hk = Fn8625(m, bl, 45, dH, L)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == dH {
		bm = bl
		bn = bk
		bo = aL
		bp = 3
		goto e
	}
	dI = hk
	goto b8
b9:
	m.G0 = L + 16
	dJ = co
	goto m
R:
	if aN&1 != 0 {
		goto cc
	}
	dN = 2147483647
	dO = *(*int32)(unsafe.Add(a, uint32(aN)))
	hy = base.B2i32(int32(uint32(dO)>>13)&1 == 0)
	if int32(uint32(dO)>>13)&1 == 0 {
		H = c
		O = dN
		P = hy
		Q = ad
		R = Y
		S = C
		T = J
		U = i
		V = x
		W = e
		goto b
	}
	dP = dN
cd:
	dQ = 1
	aO = dP >> (uint(dQ) % 32)
	br = Y >> (uint(dQ) % 32)
	hz = base.B2i32(aO < br)
	if aO < br {
		H = c
		O = aO
		P = hz
		Q = br
		R = Y
		S = C
		T = J
		U = i
		V = x
		W = e
		goto b
	}
	cp = 1
	dR = aO<<(uint(cp)%32) | cp
	dS = aO + cp
	az = br
	goto S
cc:
	dP = aN
	goto cd
U:
	m.StepsLeft = b - 1
	hB = Fn8777(m, aP)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		k = c
		l = aP
		n = bs
		o = az
		p = cq
		q = C
		r = J
		s = i
		t = x
		u = h
		v = e
		w = 2
		goto a
	}
	dT = hB
	goto V
W:
	dU = aP - 2
	bt = bs - 1
	dV = base.B2i32(az < bt)
	if az < bt {
		aP = dU
		bs = bt
		cq = dV
		goto T
	}
	cr = dU
	cs = bt
	ct = dV
	goto X
Z:
	aQ = -2147483647
	dX = base.B2i32(aa != 2)
	if dX == 0 {
		goto ce
	}
	hG = base.B2i32(aa == 0)
	if aa == 0 {
		ag = hG
		ah = aA
		ai = aB
		aj = aa
		ak = C
		al = aQ
		am = i
		an = x
		goto c
	}
	dY = aa & 2
	if dY != 0 {
		ag = dY
		ah = aA
		ai = aB
		aj = aa
		ak = C
		al = aQ
		am = i
		an = x
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	d0 = base.B2i32(dZ&31 != 10)
	if dZ&31 != 10 {
		ag = d0
		ah = aA
		ai = aB
		aj = aa
		ak = C
		al = aQ
		am = i
		an = x
		goto c
	}
	d1 = d0
	d2 = 0
	d3 = aQ
	goto aa
ce:
	cu = dX
	A = aA
	D = aB
	d = 2
	f = C
	B = aQ
	goto j
ab:
	d4 = A & 1
	if d4 == 0 {
		goto cf
	}
	d8 = d4
cg:
	bu = d8
	goto ac
cf:
	hI = base.B2i32(A == 0)
	if A == 0 {
		ag = hI
		ah = A
		ai = D
		aj = d
		ak = f
		al = B
		am = i
		an = x
		goto c
	}
	d5 = A & 2
	if d5 != 0 {
		ag = d5
		ah = A
		ai = D
		aj = d
		ak = f
		al = B
		am = i
		an = x
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(A)))
	d7 = base.B2i32(d6&31 != 10)
	if d6&31 != 10 {
		ag = d7
		ah = A
		ai = D
		aj = d
		ak = f
		al = B
		am = i
		an = x
		goto c
	}
	d8 = d7
	goto cg
ad:
	d9 = hJ
	goto ae
af:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(j == 3) != 0 {
		goto ch
	}
	ej = A
ci:
	y = ej
	goto ag
ch:
	cv = 0
	hL = m.G1
	if hL == 2 {
		goto cj
	}
	aC = A
	ap = 3
	ea = cv
	eb = cv
ck:
	hU = m.G1
	if hU == 2 {
		goto cl
	}
	aR = cv
cm:
	h1 = m.G1
	if h1 == 0 {
		goto cn
	}
	N = ea
	bw = eb
co:
	h3 = m.G1
	if bw != 0 {
		goto cp
	}
	ed = 1
cq:
	if ed != 0 {
		goto cr
	}
	ab = aC
cs:
	h8 = m.G1
	if h8 != 0 {
		goto ct
	}
	aS = base.B2i32(ab == 0)
cu:
	h9 = m.G1
	if h9 == 0 {
		goto cv
	}
cw:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(aR == 1) != 0 {
		goto cx
	}
	cx = ab
cy:
	ie = m.G1
	if ie == 0 {
		cy = cx
		goto n
	}
	aT = cx
i:
	ig = m.G1
	if ig == 0 {
		goto cz
	}
	bx = aT
	by = ap
cA:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(aR == 2) != 0 {
		goto cB
	}
cC:
	ij = m.G1
	if ij == 0 {
		goto cD
	}
	bz = bx
cE:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(aR == 3) != 0 {
		goto cF
	}
	eh = bz
cG:
	cy = eh
n:
	ip = m.G1
	if ip == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iz = m.G1
	if iz == 1 {
		k = c
		l = bu
		n = A
		o = D
		p = d
		q = f
		r = B
		s = i
		t = x
		u = h
		v = e
		w = 3
		goto a
	}
	ej = ei
	goto ci
cj:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 16
	hP = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bv)))
	hR = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	aC = hQ
	ap = hT
	ea = hR
	eb = hS
	goto ck
f:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = bD
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bA
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = bC
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 16
	ei = 0
	goto o
cl:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	aR = h0
	goto cm
cn:
	h2 = m.G0
	ec = h2 - 16
	m.G0 = ec
	N = ec
	bw = base.B2i32(aC&1 == 0)
	goto co
cp:
	ed = h3
	goto cq
cr:
	h4 = m.G1
	ee = 0
	if base.B2i32(h4 == ee)|base.B2i32(aR == ee) != 0 {
		goto cI
	}
	cw = aC
cJ:
	h7 = m.G1
	if h7 == 0 {
		cy = cw
		goto n
	}
	ab = cw
	goto cs
cI:
	m.StepsLeft = b - 1
	h5 = Fn5919(m, aC, ap)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		bA = aC
		bB = ap
		bC = bw
		bD = 0
		goto f
	}
	cw = h5
	goto cJ
ct:
	aS = bw
	goto cu
cv:
	if aS != 0 {
		aT = ab
		goto i
	}
	if ab&2 != 0 {
		aT = ab
		goto i
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ia&31 != 10 {
		aT = ab
		goto i
	}
	goto cw
cx:
	m.StepsLeft = b - 1
	ic = Fn3314(m, ab, ap)
	a = m.M
	b = m.StepsLeft
	ef = 1
	id = m.G1
	if id == ef {
		bA = ab
		bB = ap
		bC = aS
		bD = ef
		goto f
	}
	cx = ic
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ap
	bx = N + 12
	by = N + 8
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn5883(m, bx, by)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		bA = bx
		bB = by
		bC = aS
		bD = 2
		goto f
	}
	goto cC
cD:
	ik = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = ik
	il = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bz = il
	goto cE
cF:
	eg = 1
	m.StepsLeft = b - 1
	in = Fn8625(m, bz, 45, eg, N)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == eg {
		bA = bz
		bB = by
		bC = aS
		bD = 3
		goto f
	}
	eh = in
	goto cG
cH:
	m.G0 = N + 16
	ei = cy
	goto o
ah:
	g = x
	goto ai
aj:
	if g != 0 {
		aY = bu
		ae = D
		as = i
		goto d
	}
	ek = *(*int32)(unsafe.Add(a, uint32(y)))
	iC = base.B2i32(int32(uint32(ek)>>13)&1 == 0)
	if int32(uint32(ek)>>13)&1 == 0 {
		aY = iC
		ae = D
		as = i
		goto d
	}
	cz = f | e
	goto ak
al:
	iE = *(*int32)(unsafe.Add(a, uint32(d)))
	cA = int32(uint32(iE)>>13) & 1
	if cA != 0 {
		cI = cA
		ac = d
		goto ap
	}
	cB = cA
	cC = d
	goto am
an:
	cD = 0
	iG = m.G1
	if iG == 2 {
		goto cK
	}
	aU = 1073741824
	el = cD
	em = cD
cL:
	iO = m.G1
	if iO == 2 {
		goto cM
	}
	en = cD
cN:
	iV = m.G1
	if iV == 0 {
		goto cO
	}
	bF = el
	bG = em
cP:
	iX = m.G1
	ep = 0
	if base.B2i32(iX == ep)|base.B2i32(en == ep) != 0 {
		goto cQ
	}
	aq = bF
cR:
	i0 = m.G1
	if i0 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jb = m.G1
	if jb == 1 {
		k = c
		l = cB
		n = y
		o = D
		p = d
		q = f
		r = B
		s = cC
		t = g
		u = h
		v = e
		w = 4
		goto a
	}
	eu = et
	goto ao
cK:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 12
	iK = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(cE)))
	iM = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	aU = iL
	el = iM
	em = iN
	goto cL
cT:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = 0
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aU
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = bG
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 12
	et = 0
	goto p
cM:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	en = iU
	goto cN
cO:
	eo = aU >> 31
	iW = *(*int32)(unsafe.Add(a, _consts[35]))
	bF = iW
	bG = eo ^ aU - eo
	goto cP
cQ:
	cF = 1
	m.StepsLeft = b - 1
	iY = Fn3252(m, bF, cF, cF)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == cF {
		goto cT
	}
	aq = iY
	goto cR
cS:
	cG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cG&16384 != 0 {
		goto cU
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = bG
	er = cG
	es = 1
cV:
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = es
	if aU < 0 {
		goto cW
	}
cX:
	et = aq
	goto p
cU:
	eq = cG&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aq))) = eq
	er = eq
	es = bG
	goto cV
cW:
	*(*int32)(unsafe.Add(a, uint32(aq))) = er & -8193
	goto cX
aq:
	m.StepsLeft = b - 1
	jd = Fn3303(m, ac, y)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		k = c
		l = cI
		n = y
		o = D
		p = d
		q = f
		r = B
		s = ac
		t = g
		u = h
		v = e
		w = 5
		goto a
	}
	aV = jd
	goto ar
as:
	jg = base.B2i32(aV == 3)
	if aV == 3 {
		aY = jg
		ae = aV
		as = ac
		goto d
	}
	ev = y
	goto at
av:
	m.StepsLeft = b - 1
	ji = Fn8777(m, ar)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		k = c
		l = ar
		n = y
		o = aW
		p = d
		q = f
		r = B
		s = ac
		t = g
		u = h
		v = e
		w = 6
		goto a
	}
	goto aw
ax:
	ew = base.B2i32(aW == 1)
	if aW == 1 {
		aY = ar
		ae = ew
		as = ac
		goto d
	}
	bH = ew
	goto ay
az:
	m.StepsLeft = b - 1
	jm = Fn3314(m, ar, 3)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		k = c
		l = ar
		n = y
		o = bH
		p = d
		q = f
		r = B
		s = ac
		t = g
		u = h
		v = e
		w = 7
		goto a
	}
	aX = jm
	goto aA
aB:
	m.StepsLeft = b - 1
	jp = Fn3303(m, ac, aX)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		k = c
		l = aX
		n = y
		o = bH
		p = d
		q = f
		r = B
		s = ac
		t = g
		u = h
		v = e
		w = 8
		goto a
	}
	bI = jp
	goto aC
aD:
	cJ = aY
	goto aE
aF:
	if cJ == 0 {
		goto cY
	}
	cK = B
cZ:
	if g != 0 {
		ex = y
		goto q
	}
	jv = *(*int32)(unsafe.Add(a, uint32(y)))
	if int32(uint32(jv)>>13)&1 != 0 {
		ex = 2147483647
		goto q
	}
	cR = f
	cS = ae
	cT = cK
	cU = as
	goto aV
cY:
	ju = *(*int32)(unsafe.Add(a, uint32(d)))
	if int32(uint32(ju)>>13)&1 != 0 {
		cN = ae
		cO = B
		cP = as
		cQ = 0
		goto aR
	}
	cK = -2147483647
	goto cZ
q:
	ey = 1
	ez = ex >> (uint(ey) % 32)
	eA = cK >> (uint(ey) % 32)
	aZ = ez
	bJ = base.B2i32(ez < eA)
	bK = eA
	goto aG
aH:
	if bJ != 0 {
		eG = aZ
		eH = ae
		goto aO
	}
	cL = 1
	eB = aZ<<(uint(cL)%32) | cL
	eC = aZ + cL
	goto aI
aK:
	m.StepsLeft = b - 1
	jy = Fn8777(m, a0)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		k = c
		l = a0
		n = y
		o = bL
		p = d
		q = f
		r = bJ
		s = bK
		t = g
		u = h
		v = e
		w = 9
		goto a
	}
	goto aL
aM:
	eD = a0 - 2
	cM = bL - 1
	if bK < cM {
		a0 = eD
		bL = cM
		goto aJ
	}
	eE = eD
	eF = cM
	goto aN
aP:
	eI = eG
	goto aQ
aS:
	eJ = jC
	goto aT
aW:
	jE = *(*int32)(unsafe.Add(a, uint32(y)))
	if int32(uint32(jE)>>13)&1 == 0 {
		a2 = cR
		af = y
		E = cS
		F = cT
		G = cU
		goto a0
	}
	goto aX
aY:
	cZ = 0
	jG = m.G1
	if jG == 2 {
		goto c0
	}
	a1 = -1073741825
	eK = cZ
	eL = cZ
c1:
	jO = m.G1
	if jO == 2 {
		goto c2
	}
	eM = cZ
c3:
	jV = m.G1
	if jV == 0 {
		goto c4
	}
	bM = eK
	bN = eL
c5:
	jX = m.G1
	eO = 0
	if base.B2i32(jX == eO)|base.B2i32(eM == eO) != 0 {
		goto c6
	}
	at = bM
c7:
	j0 = m.G1
	if j0 == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	kb = m.G1
	if kb == 1 {
		k = c
		l = cV
		n = y
		o = cW
		p = d
		q = f
		r = cX
		s = cY
		t = g
		u = h
		v = e
		w = 10
		goto a
	}
	eT = eS
	goto aZ
c0:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 12
	jK = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(c0)))
	jM = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	a1 = jL
	eK = jM
	eL = jN
	goto c1
c9:
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = 0
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 4
	j7 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = a1
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = bN
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 12
	eS = 0
	goto r
c2:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	eM = jU
	goto c3
c4:
	eN = a1 >> 31
	jW = *(*int32)(unsafe.Add(a, _consts[35]))
	bM = jW
	bN = eN ^ a1 - eN
	goto c5
c6:
	c1 = 1
	m.StepsLeft = b - 1
	jY = Fn3252(m, bM, c1, c1)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == c1 {
		goto c9
	}
	at = jY
	goto c7
c8:
	c2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if c2&16384 != 0 {
		goto da
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(at+16)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = bN
	eQ = c2
	eR = 1
db:
	*(*int32)(unsafe.Add(a, uint32(at+12))) = eR
	if a1 < 0 {
		goto dc
	}
dd:
	eS = at
	goto r
da:
	eP = c2&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(at))) = eP
	eQ = eP
	eR = bN
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(at))) = eQ & -8193
	goto dd
a1:
	if a2 != 0 {
		fd = c
		fe = a2
		de = af
		ff = j
		fg = E
		fh = d
		fi = f
		fj = F
		fk = G
		fl = g
		fm = h
		fn = e
		fo = z
		goto br
	}
	if e != 0 {
		H = c
		O = a2
		P = af
		Q = E
		R = d
		S = f
		T = F
		U = G
		V = g
		W = e
		goto b
	}
	kd = *(*int32)(unsafe.Add(a, uint32(d)))
	c4 = int32(uint32(kd)>>13) & 1
	if c4 != 0 {
		H = c
		O = c4
		P = af
		Q = E
		R = d
		S = f
		T = F
		U = G
		V = g
		W = e
		goto b
	}
	c5 = c4
	goto a2
a3:
	m.StepsLeft = b - 1
	kf = Fn3303(m, d, af)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		k = c
		l = c5
		n = af
		o = E
		p = d
		q = f
		r = F
		s = G
		t = g
		u = h
		v = e
		w = 11
		goto a
	}
	bO = kf
	goto a4
a6:
	m.StepsLeft = b - 1
	kj = Fn8777(m, au)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		k = c
		l = a3
		n = au
		o = E
		p = d
		q = f
		r = F
		s = G
		t = g
		u = h
		v = e
		w = 12
		goto a
	}
	goto a7
a8:
	eU = base.B2i32(a3 == 1)
	if a3 == 1 {
		H = c
		O = eU
		P = au
		Q = E
		R = d
		S = f
		T = F
		U = G
		V = g
		W = e
		goto b
	}
	bP = eU
	goto a9
ba:
	m.StepsLeft = b - 1
	kn = Fn3314(m, au, 3)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		k = c
		l = bP
		n = au
		o = E
		p = d
		q = f
		r = F
		s = G
		t = g
		u = h
		v = e
		w = 13
		goto a
	}
	aD = kn
	goto bb
bc:
	m.StepsLeft = b - 1
	kq = Fn3303(m, d, aD)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		k = c
		l = bP
		n = aD
		o = E
		p = d
		q = f
		r = F
		s = G
		t = g
		u = h
		v = e
		w = 14
		goto a
	}
	a4 = kq
	goto bd
be:
	c6 = 0
	kv = m.G1
	if kv == 2 {
		goto de
	}
	bQ = c6
	c7 = c6
df:
	kC = m.G1
	kD = m.G1
	if kD == 2 {
		goto dg
	}
	eW = c6
dh:
	if base.B2i32(kC == 0)|base.B2i32(eW == 0) != 0 {
		goto di
	}
	eY = bQ
dj:
	kM = m.G1
	if kM == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kW = m.G1
	if kW == 1 {
		k = c
		l = ag
		n = ah
		o = ai
		p = aj
		q = ak
		r = al
		s = am
		t = an
		u = h
		v = e
		w = 15
		goto a
	}
	e1 = e0
	goto bf
de:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 8
	kz = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = *(*int32)(unsafe.Add(a, uint32(eV)))
	kB = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	bQ = kA
	c7 = kB
	goto df
dl:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = eX
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bQ
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = c7
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 8
	e0 = 0
	goto s
dg:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	eW = kJ
	goto dh
di:
	eX = 0
	m.StepsLeft = b - 1
	kK = Fn8697(m, bQ, c7, eX)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		goto dl
	}
	eY = kK
	goto dj
dk:
	e0 = eY
	goto s
bg:
	m.G0 = h + 16
	m.StepsLeft = b
	return H
bi:
	kZ = *(*int32)(unsafe.Add(a, _consts[4]))
	a5 = kZ
	goto bj
bk:
	e4 = 2
	b0 = 0
	k1 = m.G1
	if k1 == e4 {
		goto dm
	}
	av = e4
	e5 = b0
	e6 = b0
	e7 = b0
dn:
	la = m.G1
	if la == 2 {
		goto do
	}
	e8 = b0
dp:
	lh = m.G1
	if lh == 0 {
		goto dq
	}
	da = av
	b2 = e5
	db = e6
	dc = e7
dr:
	ll = m.G1
	fa = 0
	if base.B2i32(ll == fa)|base.B2i32(e8 == fa) != 0 {
		goto ds
	}
	b3 = b2
dt:
	lo = m.G1
	if lo == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	lA = m.G1
	if lA == 1 {
		k = c8
		l = a5
		n = bR
		o = bT
		p = bU
		q = bV
		r = bW
		s = bX
		t = bY
		u = aE
		v = bZ
		w = 16
		goto a
	}
	b5 = fc
	goto bl
dm:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 16
	k5 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	k7 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	av = k6
	e5 = k7
	e6 = k9
	e7 = k8
	goto dn
dv:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = 0
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = da
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = db
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 16
	fc = 0
	goto t
do:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 4
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	e8 = lg
	goto dp
dq:
	li = m.G0
	c9 = li - 16
	m.G0 = c9
	if av == 0 {
		goto u
	}
	if av&3 != 0 {
		goto u
	}
	a6 = av + 4
g:
	lj = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.StepsLeft = b - 1
	lk = Fn6056(m, lj)
	a = m.M
	b = m.StepsLeft
	da = 0
	b2 = lk
	db = c9 + 15
	dc = c9
	goto dr
u:
	switch av {
	case 0:
		a6 = 18725124
		goto g
	default:
	case 2:
		goto dw
	case 6:
		goto dx
	}
	if av&1 != 0 {
		goto dy
	}
	e9 = 18726620
dz:
	a6 = e9
	goto g
dx:
	a6 = 18725120
	goto g
dw:
	a6 = 18725116
	goto g
dy:
	e9 = 18725052
	goto dz
ds:
	m.StepsLeft = b - 1
	lm = Fn8430(m, b2, db, 4644)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		goto dv
	}
	b3 = lm
	goto dt
du:
	if b3 == 2 {
		dd = da
		goto v
	}
	fb = b3 + 16
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+1)))
	if lp&32 == 0 {
		dd = fb
		goto v
	}
	lq = *(*int32)(unsafe.Add(a, uint32(fb)))
	dd = lq
v:
	m.G0 = dc + 16
	fc = dd
	goto t
bm:
	*(*int32)(unsafe.Add(a, uint32(aE))) = b5
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn3993(m, a5, 16814079, aE)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		k = b5
		l = a5
		n = bR
		o = bT
		p = bU
		q = bV
		r = bW
		s = bX
		t = bY
		u = aE
		v = bZ
		w = 17
		goto a
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	lG = m.G1
	if lG == 2 {
		goto dA
	}
	fp = de
dB:
	lN = m.G1
	if lN == 2 {
		goto dC
	}
	df = fo
dD:
	a7 = fp
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lU = m.G1
	fq = 0
	if base.B2i32(lU == fq)|base.B2i32(df == fq) != 0 {
		goto dF
	}
dG:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(df == 1) != 0 {
		goto dH
	}
	fs = a7
dI:
	l1 = m.G1
	if l1 == 0 {
		a7 = fs
		goto dE
	}
dJ:
	mc = m.G1
	if mc == 1 {
		k = fd
		l = fe
		n = de
		o = fg
		p = fh
		q = fi
		r = fj
		s = fk
		t = fl
		u = fm
		v = fn
		w = 18
		goto a
	}
	goto bt
dA:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	fp = lM
	goto dB
w:
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ft
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	fu = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + fu
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = a7
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + fu
	goto dJ
dC:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 4
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	df = lT
	goto dD
dF:
	m.StepsLeft = b - 1
	lV = Fn8777(m, a7)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		ft = 0
		goto w
	}
	goto dG
dH:
	m.StepsLeft = b - 1
	lY = Fn3314(m, a7, 3)
	a = m.M
	b = m.StepsLeft
	fr = 1
	lZ = m.G1
	if lZ == fr {
		ft = fr
		goto w
	}
	fs = lY
	goto dI
bu:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6884(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, gh, gi, gj, gk, gl, E, gm, gn, gp, gq, gr, gs, gt, gu, gv int32
	var c, v, dC, dD, dE, z, C, A, dF, gw, gx, gy, gz, gA, gB, gC int32
	var f, gD, gE, dG, dH, dI, dJ, dK, cn, w, bo, gF, gG, co, cp, dL int32
	var dM, dN, dO, ag, ay, gH, gI, dP, aQ, gJ, dQ, bp, bq, gK, dR, cq int32
	var gL, gM, gN, gO, gP, az, gQ, gR, gS, gT, gU, gV, cr, br, bs, bt int32
	var dS, dT, gW, gX, gY, gZ, g0, g1, g2, cs, g3, g4, ct, dU, g5, g6 int32
	var g7, bu, bv, cu, g8, dV, dW, g9, ha, Z, hb, hc, dX, bw, bx, cv int32
	var hd, dY, dZ, d0, he, d1, d2, d3, d4, hf, d5, hg, hh, d6, d7, d8 int32
	var d9, hi, hj, hk, hl, hm, hn, aA, ho, hp, hq, ea, hr, D, hs, eb int32
	var by, ht, ec, hu, ed, hv, hw, bz, hx, ee, hy, cw, cx, hz, hA, bA int32
	var hB, ef, B, eg, eh, hC, ei, bB, F, hD, ej, hE, ek, hF, bC, hG int32
	var cy, el, cz, aa, bD, U, g, hH, em, ab, hI, en, aR, aS, K, hJ int32
	var eo, hK, cA, hL, hM, hN, hO, hP, cB, hQ, hR, hS, aT, ep, eq, hT int32
	var hU, hV, hW, hX, hY, hZ, er, h0, es, h1, bE, bF, h2, et, cC, h3 int32
	var h4, ah, h5, cD, eu, h6, ev, ew, h7, h8, h9, ia, ib, ic, cE, id int32
	var ie, ig, ex, ih, aU, ii, cF, ij, ik, il, im, in, cG, io, ip, iq int32
	var aV, ey, ez, ir, is, it, iu, iv, iw, ix, eA, iy, eB, iz, bG, bH int32
	var iA, eC, cH, iB, iC, ai, iD, cI, eD, iE, eE, eF, iF, iG, iH, iI int32
	var iJ, iK, cJ, iL, iM, iN, eG, iO, aW, iP, iQ, iR, cK, iS, eH, eI int32
	var iT, cL, eJ, cM, eK, bI, cN, iU, cO, iV, iW, iX, iY, iZ, cP, i0 int32
	var i1, i2, aX, eL, eM, i3, i4, i5, i6, i7, i8, i9, eN, ja, eO, jb int32
	var bJ, bK, jc, eP, cQ, jd, je, aj, jf, cR, eQ, jg, eR, eS, jh, ji int32
	var jj, jk, jl, jm, cS, jn, jo, jp, eT, jq, eU, t, ak, u, jr, aB int32
	var ac, aC, al, eV, aD, aY, L, aE, V, js, eW, jt, cT, ju, jv, jw int32
	var jx, jy, cU, jz, jA, jB, aZ, eX, eY, jC, jD, jE, jF, jG, jH, jI int32
	var eZ, jJ, e0, jK, bL, bM, jL, e1, cV, jM, jN, am, jO, cW, e2, jP int32
	var e3, e4, jQ, jR, jS, jT, jU, jV, cX, jW, jX, jY, e5, jZ, aF, j0 int32
	var cY, j1, j2, j3, j4, j5, cZ, j6, j7, j8, a0, e6, e7, j9, ka, kb int32
	var kc, kd, ke, kf, e8, kg, e9, kh, bN, bO, ki, fa, c0, kj, kk, an int32
	var kl, c1, fb, km, fc, fd, kn, ko, kp, kq, kr, ks, c2, kt, ku, kv int32
	var fe, kw, a1, kx, ky, kz, c3, kA, c4, c5, c6, kB, bP, ff, fg, fh int32
	var fi, bQ, a2, kC, c7, kD, kE, kF, kG, kH, c8, kI, kJ, kK, a3, fj int32
	var fk, kL, kM, kN, kO, kP, kQ, kR, fl, kS, fm, kT, bR, bS, kU, fn int32
	var c9, kV, kW, ao, kX, da, fo, kY, fp, fq, kZ, k0, k1, k2, k3, k4 int32
	var db, k5, k6, k7, fr, k8, dc, k9, ap, ad, a4, ae, aq, ar, as, at int32
	var la, lb, bT, lc, ld, le, dd, lf, lg, lh, bU, bV, li, lj, lk, fs int32
	var W, N, G, O, H, P, Q, R, ll, de, lm, ln, lo, lp, lq, bW int32
	var lr, ls, lt, lu, aG, au, ft, fu, lv, lw, lx, ly, lz, lA, lB, a5 int32
	var lC, lD, fv, I, bX, lE, fw, lF, fx, lG, lH, df, lI, S, lJ, a6 int32
	var lK, lL, lM, lN, fy, lO, dg, lP, a7, lQ, bY, bZ, lR, lS, lT, lU int32
	var lV, b0, lW, fz, lX, lY, fA, dh, lZ, b1, b2, b3, b4, l2, l3, l4 int32
	var l5, l6, l7, b5, l8, l9, ma, fB, mb, b6, mc, fC, md, me, di, mf int32
	var af, aH, fD, fE, a8, a9, ba, bb, mg, fF, T, aI, mh, mi, X, mj int32
	var aJ, bc, mk, fG, ml, mm, mn, mo, mp, dj, mq, mr, x, fH, ms, mt int32
	var mu, mv, mw, mx, my, aK, mz, dk, mA, mB, fI, fJ, dl, mC, fK, mD int32
	var mE, fL, mF, mG, aL, mH, mI, fM, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, fN, mS, mT, fO, mU, bd, be, mV, mW, mX, mY, mZ, m0, dm, m1 int32
	var m2, m3, m4, m5, m6, bf, m7, fP, m8, m9, na, nb, nc, dn, nd, ne int32
	var y, fQ, nf, ng, nh, ni, nj, nk, nl, aM, nm, do, nn, no, fR, fS int32
	var dp, np, fT, nq, nr, fU, ns, nt, aN, nu, nv, fV, nw, nx, ny, nz int32
	var nA, nB, nC, nD, nE, fW, nF, nG, fX, nH, bg, bh, nI, nJ, nK, nL int32
	var nM, nN, dq, nO, nP, nQ, nR, nS, b7, bi, nT, nU, fY, fZ, nV, f0 int32
	var b8, bj, bk, b9, ca, cb, cc, cd, ce, nW, nX, nY, dr, nZ, ds, cf int32
	var f1, f2, f3, f4, f5, f6, n0, n1, dt, n2, n3, n4, f7, cg, n5, h int32
	var i, j, k, l, n, o, p, q, n6, n7, n8, n9, oa, ob, J, oc int32
	var od, oe int32
	var f8, of, og, e, d, oh, av, oi, oj, du, dv, ok, dw, dx, f9, ol float64
	var bl, aO, ch, om, aw, on, oo, dy, dz, op, dA, dB, ga, oq, bm, aP float64
	var ci, cj, ck, or, gb, gc, ax, bn, cl, cm, gd, ge, r, s float64
	var gf, gg int64
	Y = 0
	f8 = float64(0)
	gh = m.G1
	if gh == 2 {
		goto D
	}
	c = l0
	v = l1
	dC = Y
	dD = Y
	dE = Y
	z = Y
	C = Y
	A = Y
	dF = Y
	e = f8
	d = f8
E:
	gw = m.G1
	if gw == 2 {
		goto F
	}
	f = Y
G:
	gD = m.G1
	if gD == 0 {
		goto H
	}
	dK = dC
	cn = dD
	w = dE
	bo = dF
I:
	gF = m.G1
	if gF == 0 {
		goto J
	}
	ag = dK
	ay = cn
K:
	gH = m.G1
	if gH == 0 {
		goto L
	}
	bp = ag
	bq = ay
M:
	gK = m.G1
	dR = 0
	if base.B2i32(gK == dR)|base.B2i32(f == dR) != 0 {
		goto N
	}
	D = bp
O:
	hs = m.G1
	if hs == 0 {
		goto P
	}
	by = bq
Q:
	ht = m.G1
	if w != 0 {
		goto R
	}
	ec = 1
S:
	if ec != 0 {
		goto T
	}
U:
	hw = m.G1
	if hw == 0 {
		goto V
	}
	bz = v
W:
	hx = m.G1
	if hx == 0 {
		goto X
	}
	cx = bz
Y:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(f == 2) != 0 {
		goto Z
	}
aa:
	bA = cx
l:
	hB = m.G1
	if hB != 0 {
		goto ab
	}
	ef = D
ac:
	B = ef
	eg = D
	eh = by
ad:
	hC = m.G1
	if hC == 0 {
		goto ae
	}
	bB = eg
	F = eh
af:
	hD = m.G1
	if hD == 0 {
		goto ag
	}
	cz = bB
	aa = w
	bD = z
	U = C
	g = A
ah:
	hH = m.G1
	if hH == 0 {
		goto ai
	}
	aR = cz
	aS = F
	K = bD
aj:
	hJ = m.G1
	if aR != 0 {
		goto ak
	}
	eo = 1
al:
	if eo != 0 {
		goto am
	}
	eH = aR
	eI = aS
an:
	iT = m.G1
	if iT == 0 {
		goto ao
	}
	bI = eH
	cN = eI
ap:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(f == 6) != 0 {
		goto aq
	}
	eU = bI
ar:
	t = eU
	ak = cN
	u = K
c:
	jr = m.G1
	if jr == 0 {
		goto as
	}
	aD = c
	aY = B
	L = ak
	aE = aa
	V = U
at:
	js = m.G1
	if L != 0 {
		goto au
	}
	eW = 1
av:
	if eW != 0 {
		goto aw
	}
	c4 = aD
	c5 = aY
	c6 = aE
ax:
	kB = m.G1
	if kB == 0 {
		goto ay
	}
	bQ = c4
	a2 = c5
az:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(f == 10) != 0 {
		goto aA
	}
	dc = c6
aB:
	k9 = m.G1
	if k9 == 0 {
		W = bQ
		N = a2
		G = t
		O = L
		H = dc
		P = u
		Q = V
		R = g
		goto b
	}
	ap = bQ
	ad = a2
	a4 = t
	ae = L
	aq = dc
	ar = u
	as = V
	at = g
i:
	la = m.G1
	if la == 0 {
		goto aC
	}
	bT = a4
aD:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(f == 11) != 0 {
		goto aE
	}
	dd = bT
aF:
	lf = m.G1
	if lf == 0 {
		goto aG
	}
	bU = ap
	bV = ad
aH:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(f == 12) != 0 {
		goto aI
	}
	fs = aq
aJ:
	W = bU
	N = bV
	G = dd
	O = ae
	H = fs
	P = ar
	Q = as
	R = at
b:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(f == 13) != 0 {
		goto aK
	}
	b6 = W
aL:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(f == 14) != 0 {
		goto aM
	}
	di = N
aN:
	mf = m.G1
	if mf == 0 {
		cg = di
		goto m
	}
	af = b6
	aH = di
	fD = G
	fE = O
	a8 = H
	a9 = P
	ba = Q
	bb = R
aO:
	mg = m.G1
	if mg == 0 {
		goto aP
	}
	T = fD
	aI = fE
aQ:
	mh = m.G1
	if mh == 0 {
		goto aR
	}
	bc = a8
aS:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(f == 15) != 0 {
		goto aT
	}
	ch = e
aU:
	m5 = m.G1
	if m5 == 0 {
		goto aV
	}
	bf = af
aW:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(f == 16) != 0 {
		goto aX
	}
	ci = d
aY:
	nS = m.G1
	if nS == 0 {
		fY = bf
		fZ = bc
		gc = ci
		ax = base.F64_div(ch, ci)
		goto aZ
	}
	b7 = bf
	bi = bc
	cj = ch
	ck = ci
q:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(f == 17) != 0 {
		goto a0
	}
	gb = cj
a1:
	fY = b7
	fZ = bi
	gc = ck
	ax = gb
aZ:
	nV = m.G1
	if nV == 0 {
		goto a2
	}
	bj = fY
	bk = aH
	b9 = T
	ca = aI
	cb = fZ
	cc = a9
	cd = ba
	ce = bb
	cl = ax
	cm = gc
r:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(f == 18) != 0 {
		goto a3
	}
	dr = bk
a4:
	nZ = m.G1
	if nZ == 0 {
		cg = dr
		goto m
	}
	ds = bj
	cf = dr
	f1 = b9
	f2 = ca
	f3 = cb
	f4 = cc
	f5 = cd
	f6 = ce
	gd = cl
	ge = cm
a5:
	n0 = m.G1
	if n0 == 0 {
		goto a6
	}
	dt = ds
a7:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(f == 19) != 0 {
		goto a8
	}
	f7 = cf
a9:
	cg = f7
m:
	n5 = m.G1
	if n5 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 52
	gl = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(E)))
	gn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gr = *(*int32)(unsafe.Add(a, uint32(E)+20))
	gs = *(*int32)(unsafe.Add(a, uint32(E)+24))
	gt = *(*int32)(unsafe.Add(a, uint32(E)+28))
	of = *(*float64)(unsafe.Add(a, uint32(E)+32))
	gu = *(*int32)(unsafe.Add(a, uint32(E)+40))
	og = *(*float64)(unsafe.Add(a, uint32(E)+44))
	gv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = gm
	v = gv
	dC = gn
	dD = gp
	dE = gq
	z = gr
	C = gs
	A = gt
	dF = gu
	e = of
	d = og
	goto E
a:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = q
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = p
	*(*float64)(unsafe.Add(a, uint32(J)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = bo
	*(*float64)(unsafe.Add(a, uint32(J)+44)) = s
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 52
	m.StepsLeft = b
	return 0
F:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	f = gC
	goto G
H:
	gE = m.G0
	dG = gE - 16
	m.G0 = dG
	dH = 0
	dI = base.B2i32(v == dH)
	dJ = base.B2i32(v&3 != dH)
	dK = dI
	cn = dJ
	w = dI | dJ
	bo = dG
	goto I
J:
	if w == 0 {
		goto bb
	}
	co = base.I32_rotl(v, int32(31))
	cp = base.B2i32(5 < uint32(co))
	dL = 1
	if dL<<(uint(co)%32)&43 != 0 {
		goto bc
	}
	dM = dL
bd:
	if dM == 0 {
		bj = c
		bk = v
		b9 = co
		ca = cp
		cb = w
		cc = z
		cd = C
		ce = A
		cl = e
		cm = d
		goto r
	}
	dN = cp
	dO = v&1 | 20
be:
	ag = dO - 4
	ay = dN
	goto K
bb:
	gG = *(*int32)(unsafe.Add(a, uint32(v)))
	dN = cn
	dO = gG & 31
	goto be
bc:
	dM = cp
	goto bd
L:
	switch ag {
	case 0:
		af = c
		aH = v
		fD = ag
		fE = ay
		a8 = w
		a9 = z
		ba = C
		bb = A
		goto aO
	default:
		bj = c
		bk = v
		b9 = ag
		ca = ay
		cb = w
		cc = z
		cd = C
		ce = A
		cl = e
		cm = d
		goto r
	case 6, 17:
	case 11:
		B = v
		eg = ag
		eh = ay
		goto ad
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if gI == 3 {
		ds = c
		cf = v
		f1 = ag
		f2 = ay
		f3 = w
		f4 = z
		f5 = C
		f6 = A
		gd = e
		ge = d
		goto a5
	}
	if c == 0 {
		goto s
	}
	if c&3 != 0 {
		goto s
	}
	aQ = c + 4
j:
	gJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dQ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = dQ
	bp = gJ
	bq = dQ
	goto M
s:
	switch c {
	case 0:
		aQ = 18725124
		goto j
	default:
	case 2:
		goto bf
	case 6:
		goto bg
	}
	if c&1 != 0 {
		goto bh
	}
	dP = 18726620
bi:
	aQ = dP
	goto j
bg:
	aQ = 18725120
	goto j
bf:
	aQ = 18725116
	goto j
bh:
	dP = 18725052
	goto bi
N:
	cq = 0
	gL = m.G1
	if gL == 2 {
		goto bj
	}
	cr = bq
	br = bp
	bs = 15
	bt = 20
	dS = cq
	dT = cq
bk:
	gW = m.G1
	if gW == 2 {
		goto bl
	}
	cs = cq
bm:
	g3 = m.G1
	if g3 == 0 {
		goto bn
	}
	bu = cr
	bv = dS
	cu = dT
bo:
	g8 = m.G1
	dV = 0
	if base.B2i32(g8 == dV)|base.B2i32(cs == dV) != 0 {
		goto bp
	}
	Z = bu
bq:
	hb = m.G1
	hc = m.G1
	if hc != 0 {
		goto br
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if Z&3 != 0 {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bw&31 != 26 {
		goto n
	}
	if bw&127002 == 53274 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bw & -131078
	dZ = bw
	d0 = dX
bs:
	he = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	d1 = dZ
	d2 = d0
	d3 = base.B2i32(he&64 == 0)
bt:
	if d3 != 0 {
		goto bu
	}
	d4 = 1
bv:
	if d4 != 0 {
		goto bw
	}
bx:
	hh = m.G1
	if hh == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hr = m.G1
	if hr == 1 {
		h = c
		i = v
		j = bp
		k = bq
		l = w
		n = z
		o = C
		p = A
		r = e
		s = d
		q = 0
		goto a
	}
	D = ea
	goto O
bj:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 24
	gP = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(az)))
	gR = *(*int32)(unsafe.Add(a, uint32(az)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(az)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(az)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(az)+20))
	gV = *(*int32)(unsafe.Add(a, uint32(az)+4))
	cr = gQ
	br = gV
	bs = gR
	bt = gS
	dS = gT
	dT = gU
	goto bk
u:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = d9
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = d6
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = d8
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = cu
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 24
	ea = 0
	goto t
bl:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	cs = g2
	goto bm
bn:
	g4 = m.G0
	ct = g4 - 16
	m.G0 = ct
	dU = 12
	g5 = *(*int32)(unsafe.Add(a, uint32(cr+28)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5+dU)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+328)))
	bu = g7
	bv = ct
	cu = ct + dU
	goto bo
bp:
	dW = 1
	m.StepsLeft = b - 1
	g9 = Fn4460(m, bu, br, bs, dW, bt, cu)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == dW {
		d6 = bu
		d7 = bs
		d8 = bt
		d9 = 0
		goto u
	}
	Z = g9
	goto bq
br:
	d1 = bs
	d2 = bt
	d3 = br
	goto bt
n:
	bx = int32(uint32(dX-12) >> 2)
	cv = 127
	hd = base.B2i32(uint32(bx) < uint32(cv))
	if uint32(bx) < uint32(cv) {
		goto bz
	}
	dY = cv
bA:
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = dY<<19 | 1610612736
	dZ = hd
	d0 = bx
	goto bs
bz:
	dY = bx
	goto bA
bu:
	d4 = hb
	goto bv
bw:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(cs == 1) != 0 {
		goto bB
	}
bC:
	goto bx
bB:
	m.StepsLeft = b - 1
	Fn4461(m, Z)
	a = m.M
	b = m.StepsLeft
	d5 = 1
	hg = m.G1
	if hg == d5 {
		d6 = Z
		d7 = d1
		d8 = d2
		d9 = d5
		goto u
	}
	goto bC
by:
	m.G0 = bv + 16
	ea = Z
	goto t
P:
	eb = D + 12
	*(*int32)(unsafe.Add(a, uint32(eb))) = v
	by = eb
	goto Q
R:
	ec = ht
	goto S
T:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(f == 1) != 0 {
		goto bD
	}
bE:
	goto U
bD:
	m.StepsLeft = b - 1
	Fn4467(m, D, v)
	a = m.M
	b = m.StepsLeft
	ed = 1
	hv = m.G1
	if hv == ed {
		h = c
		i = v
		j = D
		k = by
		l = w
		n = z
		o = C
		p = A
		r = e
		s = d
		q = ed
		goto a
	}
	goto bE
V:
	*(*int32)(unsafe.Add(a, uint32(D+16))) = 3
	bz = base.B2i32(D == 0)
	goto W
X:
	if bz != 0 {
		bA = bz
		goto l
	}
	ee = D & 3
	if ee != 0 {
		bA = ee
		goto l
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	cw = hy & 8
	if cw != 0 {
		bA = cw
		goto l
	}
	cx = cw
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn8431(m, D)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		h = c
		i = cx
		j = D
		k = by
		l = w
		n = z
		o = C
		p = A
		r = e
		s = d
		q = 2
		goto a
	}
	goto aa
ab:
	ef = bA
	goto ac
ae:
	ei = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bB = base.B2i32(ei&1 == 0)
	F = ei
	goto af
ag:
	if bB != 0 {
		ap = c
		ad = B
		a4 = bB
		ae = F
		aq = w
		ar = z
		as = C
		at = A
		goto i
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	hE = base.B2i32(ej&1 == 0)
	if ej&1 == 0 {
		ap = c
		ad = B
		a4 = hE
		ae = F
		aq = w
		ar = z
		as = C
		at = A
		goto i
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(B+12))))
	hF = base.B2i32(ek&1 == 0)
	if ek&1 == 0 {
		ap = c
		ad = B
		a4 = hF
		ae = F
		aq = w
		ar = z
		as = C
		at = A
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B+16)))
	hG = base.B2i32(bC&1 == 0)
	if bC&1 == 0 {
		ap = c
		ad = B
		a4 = hG
		ae = F
		aq = w
		ar = z
		as = bC
		at = A
		goto i
	}
	cy = 1
	el = F >> (uint(cy) % 32)
	cz = cy
	aa = cy
	bD = base.B2i32(el == 0)
	U = bC
	g = el
	goto ah
ai:
	if bD != 0 {
		t = cz
		ak = F
		u = bD
		goto c
	}
	em = 1
	ab = U >> (uint(em) % 32)
	if ab == 0 {
		t = em
		ak = F
		u = ab
		goto c
	}
	if g == 1 {
		t = U
		ak = F
		u = ab
		goto c
	}
	hI = base.B2i32(ab == 1)
	if ab == 1 {
		t = F
		ak = hI
		u = ab
		goto c
	}
	gf = base.I64_extend_i32_s(g) * base.I64_extend_i32_s(ab)
	en = base.I32_wrap_i64(gf) >> 31
	aR = base.B2i32(base.I32_wrap_i64(int64(uint64(gf)>>32)) == en)
	aS = en
	K = ab
	goto aj
ak:
	eo = hJ
	goto al
am:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(f == 3) != 0 {
		goto bF
	}
	aU = aR
bG:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(f == 4) != 0 {
		goto bH
	}
	aW = aS
bI:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(f == 5) != 0 {
		goto bJ
	}
	cK = aU
bK:
	iS = m.G1
	if iS == 0 {
		t = cK
		ak = aW
		u = K
		goto c
	}
	eH = cK
	eI = aW
	goto an
bF:
	cA = 0
	hL = m.G1
	if hL == 2 {
		goto bL
	}
	aT = g
	ep = cA
	eq = cA
bM:
	hT = m.G1
	if hT == 2 {
		goto bN
	}
	er = cA
bO:
	h0 = m.G1
	if h0 == 0 {
		goto bP
	}
	bE = ep
	bF = eq
bQ:
	h2 = m.G1
	et = 0
	if base.B2i32(h2 == et)|base.B2i32(er == et) != 0 {
		goto bR
	}
	ah = bE
bS:
	h5 = m.G1
	if h5 == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ih = m.G1
	if ih == 1 {
		h = c
		i = B
		j = aR
		k = aS
		l = aa
		n = K
		o = U
		p = g
		r = e
		s = d
		q = 3
		goto a
	}
	aU = ex
	goto bG
bL:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 12
	hP = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cB)))
	hR = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	aT = hQ
	ep = hR
	eq = hS
	goto bM
bU:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = 0
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aT
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = bF
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 12
	ex = 0
	goto v
bN:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	er = hZ
	goto bO
bP:
	es = aT >> 31
	h1 = *(*int32)(unsafe.Add(a, _consts[35]))
	bE = h1
	bF = es ^ aT - es
	goto bQ
bR:
	cC = 1
	m.StepsLeft = b - 1
	h3 = Fn3252(m, bE, cC, cC)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == cC {
		goto bU
	}
	ah = h3
	goto bS
bT:
	cD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cD&16384 != 0 {
		goto bV
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = bF
	ev = cD
	ew = 1
bW:
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = ew
	if aT < 0 {
		goto bX
	}
bY:
	ex = ah
	goto v
bV:
	eu = cD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ah))) = eu
	ev = eu
	ew = bF
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ev & -8193
	goto bY
bH:
	cF = 0
	ij = m.G1
	if ij == 2 {
		goto bZ
	}
	aV = K
	ey = cF
	ez = cF
b0:
	ir = m.G1
	if ir == 2 {
		goto b1
	}
	eA = cF
b2:
	iy = m.G1
	if iy == 0 {
		goto b3
	}
	bG = ey
	bH = ez
b4:
	iA = m.G1
	eC = 0
	if base.B2i32(iA == eC)|base.B2i32(eA == eC) != 0 {
		goto b5
	}
	ai = bG
b6:
	iD = m.G1
	if iD == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iO = m.G1
	if iO == 1 {
		h = c
		i = B
		j = aU
		k = aS
		l = aa
		n = K
		o = U
		p = g
		r = e
		s = d
		q = 4
		goto a
	}
	aW = eG
	goto bI
bZ:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 12
	in = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(in)))
	io = *(*int32)(unsafe.Add(a, uint32(cG)))
	ip = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	aV = io
	ey = ip
	ez = iq
	goto b0
b8:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = 0
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aV
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = bH
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 12
	eG = 0
	goto w
b1:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	eA = ix
	goto b2
b3:
	eB = aV >> 31
	iz = *(*int32)(unsafe.Add(a, _consts[35]))
	bG = iz
	bH = eB ^ aV - eB
	goto b4
b5:
	cH = 1
	m.StepsLeft = b - 1
	iB = Fn3252(m, bG, cH, cH)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == cH {
		goto b8
	}
	ai = iB
	goto b6
b7:
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cI&16384 != 0 {
		goto b9
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = bH
	eE = cI
	eF = 1
ca:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = eF
	if aV < 0 {
		goto cb
	}
cc:
	eG = ai
	goto w
b9:
	eD = cI&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ai))) = eD
	eE = eD
	eF = bH
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(ai))) = eE & -8193
	goto cc
bJ:
	m.StepsLeft = b - 1
	iQ = Fn3315(m, aU, aW)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		h = c
		i = B
		j = aU
		k = aW
		l = aa
		n = K
		o = U
		p = g
		r = e
		s = d
		q = 5
		goto a
	}
	cK = iQ
	goto bK
ao:
	cL = K * g
	eJ = 0
	cM = base.B2i32(cL+1073741824 < eJ)
	if cM != eJ {
		bI = cL
		cN = cM
		goto ap
	}
	eK = 1
	t = cL<<(uint(eK)%32) | eK
	ak = cM
	u = K
	goto c
aq:
	cO = 0
	iV = m.G1
	if iV == 2 {
		goto cd
	}
	aX = bI
	eL = cO
	eM = cO
ce:
	i3 = m.G1
	if i3 == 2 {
		goto cf
	}
	eN = cO
cg:
	ja = m.G1
	if ja == 0 {
		goto ch
	}
	bJ = eL
	bK = eM
ci:
	jc = m.G1
	eP = 0
	if base.B2i32(jc == eP)|base.B2i32(eN == eP) != 0 {
		goto cj
	}
	aj = bJ
ck:
	jf = m.G1
	if jf == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jq = m.G1
	if jq == 1 {
		h = c
		i = B
		j = bI
		k = cN
		l = aa
		n = K
		o = U
		p = g
		r = e
		s = d
		q = 6
		goto a
	}
	eU = eT
	goto ar
cd:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 12
	iZ = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(cP)))
	i1 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	aX = i0
	eL = i1
	eM = i2
	goto ce
cm:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = 0
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aX
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = bK
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 12
	eT = 0
	goto x
cf:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	eN = i9
	goto cg
ch:
	eO = aX >> 31
	jb = *(*int32)(unsafe.Add(a, _consts[35]))
	bJ = jb
	bK = eO ^ aX - eO
	goto ci
cj:
	cQ = 1
	m.StepsLeft = b - 1
	jd = Fn3252(m, bJ, cQ, cQ)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == cQ {
		goto cm
	}
	aj = jd
	goto ck
cl:
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cR&16384 != 0 {
		goto cn
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = bK
	eR = cR
	eS = 1
co:
	*(*int32)(unsafe.Add(a, uint32(aj+12))) = eS
	if aX < 0 {
		goto cp
	}
cq:
	eT = aj
	goto x
cn:
	eQ = cR&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aj))) = eQ
	eR = eQ
	eS = bK
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(aj))) = eR & -8193
	goto cq
as:
	aB = *(*int32)(unsafe.Add(a, uint32(B+12)))
	ac = aB >> 1
	if ac == 0 {
		W = c
		N = ac
		G = t
		O = aB
		H = aa
		P = u
		Q = U
		R = g
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	al = aC >> 1
	if al == 0 {
		W = al
		N = ac
		G = t
		O = aB
		H = aa
		P = u
		Q = aC
		R = g
		goto b
	}
	eV = base.B2i32(ac != 1)
	if eV == 0 {
		goto cr
	}
	if al == 1 {
		goto cs
	}
	gg = base.I64_extend_i32_s(ac) * base.I64_extend_i32_s(al)
	aD = al
	aY = ac
	L = base.B2i32(base.I32_wrap_i64(int64(uint64(gg)>>32)) == base.I32_wrap_i64(gg)>>31)
	aE = eV
	V = aC
	goto at
cr:
	W = al
	N = ac
	G = t
	O = aB
	H = aC | 1
	P = u
	Q = aC
	R = g
	goto b
cs:
	W = al
	N = ac
	G = t
	O = aB
	H = aB | 1
	P = u
	Q = aC
	R = g
	goto b
au:
	eW = js
	goto av
aw:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(f == 7) != 0 {
		goto ct
	}
	aF = aY
cu:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(f == 8) != 0 {
		goto cv
	}
	a1 = aD
cw:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(f == 9) != 0 {
		goto cx
	}
	c3 = aE
cy:
	kA = m.G1
	if kA == 0 {
		W = a1
		N = aF
		G = t
		O = L
		H = c3
		P = u
		Q = V
		R = g
		goto b
	}
	c4 = a1
	c5 = aF
	c6 = c3
	goto ax
ct:
	cT = 0
	ju = m.G1
	if ju == 2 {
		goto cz
	}
	aZ = aY
	eX = cT
	eY = cT
cA:
	jC = m.G1
	if jC == 2 {
		goto cB
	}
	eZ = cT
cC:
	jJ = m.G1
	if jJ == 0 {
		goto cD
	}
	bL = eX
	bM = eY
cE:
	jL = m.G1
	e1 = 0
	if base.B2i32(jL == e1)|base.B2i32(eZ == e1) != 0 {
		goto cF
	}
	am = bL
cG:
	jO = m.G1
	if jO == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jZ = m.G1
	if jZ == 1 {
		h = aD
		i = aY
		j = t
		k = L
		l = aE
		n = u
		o = V
		p = g
		r = e
		s = d
		q = 7
		goto a
	}
	aF = e5
	goto cu
cz:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 12
	jy = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = *(*int32)(unsafe.Add(a, uint32(cU)))
	jA = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	aZ = jz
	eX = jA
	eY = jB
	goto cA
cI:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = 0
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aZ
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = bM
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 12
	e5 = 0
	goto y
cB:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 4
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	eZ = jI
	goto cC
cD:
	e0 = aZ >> 31
	jK = *(*int32)(unsafe.Add(a, _consts[35]))
	bL = jK
	bM = e0 ^ aZ - e0
	goto cE
cF:
	cV = 1
	m.StepsLeft = b - 1
	jM = Fn3252(m, bL, cV, cV)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == cV {
		goto cI
	}
	am = jM
	goto cG
cH:
	cW = *(*int32)(unsafe.Add(a, uint32(am)))
	if cW&16384 != 0 {
		goto cJ
	}
	jP = *(*int32)(unsafe.Add(a, uint32(am+16)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = bM
	e3 = cW
	e4 = 1
cK:
	*(*int32)(unsafe.Add(a, uint32(am+12))) = e4
	if aZ < 0 {
		goto cL
	}
cM:
	e5 = am
	goto y
cJ:
	e2 = cW&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(am))) = e2
	e3 = e2
	e4 = bM
	goto cK
cL:
	*(*int32)(unsafe.Add(a, uint32(am))) = e3 & -8193
	goto cM
cv:
	cY = 0
	j1 = m.G1
	if j1 == 2 {
		goto cN
	}
	a0 = aD
	e6 = cY
	e7 = cY
cO:
	j9 = m.G1
	if j9 == 2 {
		goto cP
	}
	e8 = cY
cQ:
	kg = m.G1
	if kg == 0 {
		goto cR
	}
	bN = e6
	bO = e7
cS:
	ki = m.G1
	fa = 0
	if base.B2i32(ki == fa)|base.B2i32(e8 == fa) != 0 {
		goto cT
	}
	an = bN
cU:
	kl = m.G1
	if kl == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kw = m.G1
	if kw == 1 {
		h = aD
		i = aF
		j = t
		k = L
		l = aE
		n = u
		o = V
		p = g
		r = e
		s = d
		q = 8
		goto a
	}
	a1 = fe
	goto cw
cN:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 12
	j5 = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(j5)))
	j6 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	j7 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	a0 = j6
	e6 = j7
	e7 = j8
	goto cO
cW:
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = 0
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 4
	ks = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = a0
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = bO
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 12
	fe = 0
	goto z
cP:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 4
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	e8 = kf
	goto cQ
cR:
	e9 = a0 >> 31
	kh = *(*int32)(unsafe.Add(a, _consts[35]))
	bN = kh
	bO = e9 ^ a0 - e9
	goto cS
cT:
	c0 = 1
	m.StepsLeft = b - 1
	kj = Fn3252(m, bN, c0, c0)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == c0 {
		goto cW
	}
	an = kj
	goto cU
cV:
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if c1&16384 != 0 {
		goto cX
	}
	km = *(*int32)(unsafe.Add(a, uint32(an+16)))
	*(*int32)(unsafe.Add(a, uint32(km))) = bO
	fc = c1
	fd = 1
cY:
	*(*int32)(unsafe.Add(a, uint32(an+12))) = fd
	if a0 < 0 {
		goto cZ
	}
c0:
	fe = an
	goto z
cX:
	fb = c1&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(an))) = fb
	fc = fb
	fd = bO
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(an))) = fc & -8193
	goto c0
cx:
	m.StepsLeft = b - 1
	ky = Fn3315(m, aF, a1)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		h = a1
		i = aF
		j = t
		k = L
		l = aE
		n = u
		o = V
		p = g
		r = e
		s = d
		q = 9
		goto a
	}
	c3 = ky
	goto cy
ay:
	bP = c4 * c5
	ff = 0
	fg = base.B2i32(bP+1073741824 < ff)
	if fg != ff {
		bQ = fg
		a2 = bP
		goto az
	}
	fh = 1
	fi = bP << (uint(fh) % 32)
	W = fi
	N = bP
	G = t
	O = L
	H = fi | fh
	P = u
	Q = V
	R = g
	goto b
aA:
	c7 = 0
	kD = m.G1
	if kD == 2 {
		goto c1
	}
	a3 = a2
	fj = c7
	fk = c7
c2:
	kL = m.G1
	if kL == 2 {
		goto c3
	}
	fl = c7
c4:
	kS = m.G1
	if kS == 0 {
		goto c5
	}
	bR = fj
	bS = fk
c6:
	kU = m.G1
	fn = 0
	if base.B2i32(kU == fn)|base.B2i32(fl == fn) != 0 {
		goto c7
	}
	ao = bR
c8:
	kX = m.G1
	if kX == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	k8 = m.G1
	if k8 == 1 {
		h = bQ
		i = a2
		j = t
		k = L
		l = c6
		n = u
		o = V
		p = g
		r = e
		s = d
		q = 10
		goto a
	}
	dc = fr
	goto aB
c1:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 12
	kH = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = *(*int32)(unsafe.Add(a, uint32(c8)))
	kJ = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	a3 = kI
	fj = kJ
	fk = kK
	goto c2
da:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = 0
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 4
	k4 = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(db))) = a3
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = bS
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 12
	fr = 0
	goto A
c3:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	fl = kR
	goto c4
c5:
	fm = a3 >> 31
	kT = *(*int32)(unsafe.Add(a, _consts[35]))
	bR = kT
	bS = fm ^ a3 - fm
	goto c6
c7:
	c9 = 1
	m.StepsLeft = b - 1
	kV = Fn3252(m, bR, c9, c9)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == c9 {
		goto da
	}
	ao = kV
	goto c8
c9:
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	if da&16384 != 0 {
		goto db
	}
	kY = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = bS
	fp = da
	fq = 1
dc:
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = fq
	if a3 < 0 {
		goto dd
	}
de:
	fr = ao
	goto A
db:
	fo = da&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ao))) = fo
	fp = fo
	fq = bS
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(ao))) = fp & -8193
	goto de
aC:
	lb = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	bT = lb
	goto aD
aE:
	m.StepsLeft = b - 1
	ld = Fn5913(m, ae, bT)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		h = ap
		i = ad
		j = bT
		k = ae
		l = aq
		n = ar
		o = as
		p = at
		r = e
		s = d
		q = 11
		goto a
	}
	dd = ld
	goto aF
aG:
	lg = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	lh = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	bU = lh
	bV = lg
	goto aH
aI:
	m.StepsLeft = b - 1
	lj = Fn5913(m, bV, bU)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		h = bU
		i = bV
		j = dd
		k = ae
		l = aq
		n = ar
		o = as
		p = at
		r = e
		s = d
		q = 12
		goto a
	}
	fs = lj
	goto aJ
aK:
	de = 0
	lm = m.G1
	if lm == 2 {
		goto df
	}
	aG = G
	au = H
	ft = de
	fu = de
dg:
	lv = m.G1
	if lv == 2 {
		goto dh
	}
	a5 = de
di:
	lC = m.G1
	if lC == 0 {
		goto dj
	}
	I = ft
	bX = fu
dk:
	lE = m.G1
	if bX != 0 {
		goto dl
	}
	fw = 1
dm:
	if fw != 0 {
		goto dn
	}
	S = aG
do:
	lJ = m.G1
	if lJ != 0 {
		goto dp
	}
	a6 = base.B2i32(S == 0)
dq:
	lK = m.G1
	if lK == 0 {
		goto dr
	}
ds:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(a5 == 1) != 0 {
		goto dt
	}
	dg = S
du:
	lP = m.G1
	if lP == 0 {
		dh = dg
		goto B
	}
	a7 = dg
o:
	lQ = m.G1
	if lQ == 0 {
		goto dv
	}
	bY = a7
	bZ = au
dw:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(a5 == 2) != 0 {
		goto dx
	}
dy:
	lT = m.G1
	if lT == 0 {
		goto dz
	}
	b0 = bY
dA:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(a5 == 3) != 0 {
		goto dB
	}
	fA = b0
dC:
	dh = fA
B:
	lZ = m.G1
	if lZ == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	mb = m.G1
	if mb == 1 {
		h = W
		i = N
		j = G
		k = O
		l = H
		n = P
		o = Q
		p = R
		r = e
		s = d
		q = 13
		goto a
	}
	b6 = fB
	goto aL
df:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 16
	lq = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(bW)))
	ls = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	lu = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	aG = lr
	au = lu
	ft = ls
	fu = lt
	goto dg
k:
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = b4
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + 4
	l7 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b1
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = b3
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 16
	fB = 0
	goto C
dh:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 4
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	a5 = lB
	goto di
dj:
	lD = m.G0
	fv = lD - 16
	m.G0 = fv
	I = fv
	bX = base.B2i32(aG&1 == 0)
	goto dk
dl:
	fw = lE
	goto dm
dn:
	lF = m.G1
	fx = 0
	if base.B2i32(lF == fx)|base.B2i32(a5 == fx) != 0 {
		goto dE
	}
	df = aG
dF:
	lI = m.G1
	if lI == 0 {
		dh = df
		goto B
	}
	S = df
	goto do
dE:
	m.StepsLeft = b - 1
	lG = Fn5919(m, aG, au)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		b1 = aG
		b2 = au
		b3 = bX
		b4 = 0
		goto k
	}
	df = lG
	goto dF
dp:
	a6 = bX
	goto dq
dr:
	if a6 != 0 {
		a7 = S
		goto o
	}
	if S&2 != 0 {
		a7 = S
		goto o
	}
	lL = *(*int32)(unsafe.Add(a, uint32(S)))
	if lL&31 != 10 {
		a7 = S
		goto o
	}
	goto ds
dt:
	m.StepsLeft = b - 1
	lN = Fn3314(m, S, au)
	a = m.M
	b = m.StepsLeft
	fy = 1
	lO = m.G1
	if lO == fy {
		b1 = S
		b2 = au
		b3 = a6
		b4 = fy
		goto k
	}
	dg = lN
	goto du
dv:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = au
	bY = I + 12
	bZ = I + 8
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn5883(m, bY, bZ)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		b1 = bY
		b2 = bZ
		b3 = a6
		b4 = 2
		goto k
	}
	goto dy
dz:
	lU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	b0 = lV
	goto dA
dB:
	fz = 1
	m.StepsLeft = b - 1
	lX = Fn8625(m, b0, 45, fz, I)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == fz {
		b1 = b0
		b2 = bZ
		b3 = a6
		b4 = 3
		goto k
	}
	fA = lX
	goto dC
dD:
	m.G0 = I + 16
	fB = dh
	goto C
aM:
	fC = 1
	m.StepsLeft = b - 1
	md = Fn5954(m, b6, fC)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == fC {
		h = b6
		i = N
		j = G
		k = O
		l = H
		n = P
		o = Q
		p = R
		r = e
		s = d
		q = 14
		goto a
	}
	di = md
	goto aN
aP:
	fF = *(*int32)(unsafe.Add(a, uint32(af+12)))
	T = fF
	aI = fF & 1
	goto aQ
aR:
	if aI == 0 {
		goto dG
	}
dH:
	X = *(*int32)(unsafe.Add(a, uint32(af+16)))
	if X&1 != 0 {
		b7 = af
		bi = X
		cj = e
		ck = d
		goto q
	}
	if X == 0 {
		aJ = X
		goto f
	}
	if X&2 != 0 {
		aJ = X
		goto f
	}
	mj = *(*int32)(unsafe.Add(a, uint32(X)))
	if mj&31 == 10 {
		b7 = af
		bi = X
		cj = e
		ck = d
		goto q
	}
	aJ = X
f:
	bc = aJ
	goto aS
dG:
	if T == 0 {
		aJ = a8
		goto f
	}
	if T&2 != 0 {
		aJ = a8
		goto f
	}
	mi = *(*int32)(unsafe.Add(a, uint32(T)))
	if mi&31 != 10 {
		aJ = a8
		goto f
	}
	goto dH
aT:
	fG = 0
	ml = m.G1
	if ml == 2 {
		goto dI
	}
	x = T
	fH = fG
	av = float64(0)
dJ:
	ms = m.G1
	if ms == 2 {
		goto dK
	}
	aK = fG
dL:
	mz = m.G1
	if mz != 0 {
		goto dM
	}
	dk = base.B2i32(x == 0)
dN:
	mA = m.G1
	if mA == 0 {
		goto dO
	}
	dl = dk
dP:
	mC = m.G1
	fK = 0
	if base.B2i32(mC == fK)|base.B2i32(aK == fK) != 0 {
		goto dQ
	}
dR:
	mE = m.G1
	if mE == 0 {
		goto dS
	}
	fL = dl
dT:
	mF = m.G1
	if mF == 0 {
		goto dU
	}
	aL = fL
dV:
	mH = m.G1
	if mH == 0 {
		goto dW
	}
dX:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(aK == 1) != 0 {
		goto dY
	}
	du = av
dZ:
	mK = m.G1
	if mK == 0 {
		goto d0
	}
	dv = du
d1:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(aK == 2) != 0 {
		goto d2
	}
	dw = dv
d3:
	mN = m.G1
	if mN == 0 {
		goto d4
	}
	dx = dw
d5:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(aK == 3) != 0 {
		goto d6
	}
d7:
	mQ = m.G1
	if mQ == 0 {
		goto d8
	}
	f9 = dx
d9:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(aK == 4) != 0 {
		goto ea
	}
	fO = x
eb:
	mU = m.G1
	if mU == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m4 = m.G1
	if m4 == 1 {
		h = af
		i = aH
		j = T
		k = aI
		l = bc
		n = a9
		o = ba
		p = bb
		r = e
		s = d
		q = 15
		goto a
	}
	ch = aO
	goto aU
dI:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 16
	mp = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = *(*int32)(unsafe.Add(a, uint32(dj)))
	mr = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	oh = *(*float64)(unsafe.Add(a, uint32(dj)+8))
	x = mq
	fH = mr
	av = oh
	goto dJ
g:
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = be
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 4
	m0 = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = x
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bd
	*(*float64)(unsafe.Add(a, uint32(dm)+8)) = bl
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 16
	aO = float64(0)
	goto d
dK:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 4
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	aK = my
	goto dL
dM:
	dk = fH
	goto dN
dO:
	if dk == 0 {
		goto ed
	}
ee:
	fI = 0
	fJ = base.B2i32(x&1 == fI)
	if fJ == fI {
		goto ef
	}
	dl = fJ
	goto dP
ed:
	mB = base.B2i32(x&3 == 0)
	if x&3 == 0 {
		fL = mB
		goto dT
	}
	goto ee
ef:
	aO = base.F64_convert_i32_s(x >> 1)
	goto d
dQ:
	m.StepsLeft = b - 1
	Fn4036(m, x, 16798879)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		bd = dl
		bl = av
		be = 0
		goto g
	}
	goto dR
dS:
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	mG = *(*int32)(unsafe.Add(a, uint32(x)))
	aL = mG&31 - 4
	goto dV
dW:
	switch aL {
	case 0:
		goto eg
	case 1:
		dx = av
		goto d5
	default:
		f9 = av
		goto d9
	case 6:
	case 11:
		dv = av
		goto d1
	}
	goto dX
eg:
	oi = *(*float64)(unsafe.Add(a, uint32(x+12)))
	aO = oi
	goto d
dY:
	m.StepsLeft = b - 1
	oj = Fn3300(m, x)
	a = m.M
	b = m.StepsLeft
	fM = 1
	mJ = m.G1
	if mJ == fM {
		bd = aL
		bl = av
		be = fM
		goto g
	}
	du = oj
	goto dZ
d0:
	aO = du
	goto d
d2:
	m.StepsLeft = b - 1
	ok = Fn6115(m, x)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		bd = aL
		bl = dv
		be = 2
		goto g
	}
	dw = ok
	goto d3
d4:
	aO = dw
	goto d
d6:
	m.StepsLeft = b - 1
	Fn4036(m, x, 16798879)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		bd = aL
		bl = dx
		be = 3
		goto g
	}
	goto d7
d8:
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	fN = 4
	m.StepsLeft = b - 1
	mS = Fn6094(m, x, fN, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		bd = aL
		bl = f9
		be = fN
		goto g
	}
	fO = mS
	goto eb
ec:
	ol = *(*float64)(unsafe.Add(a, uint32(fO+12)))
	aO = ol
	goto d
aV:
	m6 = *(*int32)(unsafe.Add(a, uint32(af+16)))
	bf = m6
	goto aW
aX:
	fP = 0
	m8 = m.G1
	if m8 == 2 {
		goto eh
	}
	y = bf
	fQ = fP
	aw = float64(0)
ei:
	nf = m.G1
	if nf == 2 {
		goto ej
	}
	aM = fP
ek:
	nm = m.G1
	if nm != 0 {
		goto el
	}
	do = base.B2i32(y == 0)
em:
	nn = m.G1
	if nn == 0 {
		goto en
	}
	dp = do
eo:
	np = m.G1
	fT = 0
	if base.B2i32(np == fT)|base.B2i32(aM == fT) != 0 {
		goto ep
	}
eq:
	nr = m.G1
	if nr == 0 {
		goto er
	}
	fU = dp
es:
	ns = m.G1
	if ns == 0 {
		goto et
	}
	aN = fU
eu:
	nu = m.G1
	if nu == 0 {
		goto ev
	}
ew:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(aM == 1) != 0 {
		goto ex
	}
	dy = aw
ey:
	nx = m.G1
	if nx == 0 {
		goto ez
	}
	dz = dy
eA:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(aM == 2) != 0 {
		goto eB
	}
	dA = dz
eC:
	nA = m.G1
	if nA == 0 {
		goto eD
	}
	dB = dA
eE:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(aM == 3) != 0 {
		goto eF
	}
eG:
	nD = m.G1
	if nD == 0 {
		goto eH
	}
	ga = dB
eI:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(aM == 4) != 0 {
		goto eJ
	}
	fX = y
eK:
	nH = m.G1
	if nH == 0 {
		goto eL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	nR = m.G1
	if nR == 1 {
		h = bf
		i = aH
		j = T
		k = aI
		l = bc
		n = a9
		o = ba
		p = bb
		r = ch
		s = d
		q = 16
		goto a
	}
	ci = aP
	goto aY
eh:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 16
	nc = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(dn)))
	ne = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	om = *(*float64)(unsafe.Add(a, uint32(dn)+8))
	y = nd
	fQ = ne
	aw = om
	goto ei
h:
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = bh
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 4
	nN = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = y
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = bg
	*(*float64)(unsafe.Add(a, uint32(dq)+8)) = bm
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 16
	aP = float64(0)
	goto e
ej:
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni - 4
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	aM = nl
	goto ek
el:
	do = fQ
	goto em
en:
	if do == 0 {
		goto eM
	}
eN:
	fR = 0
	fS = base.B2i32(y&1 == fR)
	if fS == fR {
		goto eO
	}
	dp = fS
	goto eo
eM:
	no = base.B2i32(y&3 == 0)
	if y&3 == 0 {
		fU = no
		goto es
	}
	goto eN
eO:
	aP = base.F64_convert_i32_s(y >> 1)
	goto e
ep:
	m.StepsLeft = b - 1
	Fn4036(m, y, 16798879)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		bg = dp
		bm = aw
		bh = 0
		goto h
	}
	goto eq
er:
	base.Wasm_trap_unreachable()
	for {
	}
et:
	nt = *(*int32)(unsafe.Add(a, uint32(y)))
	aN = nt&31 - 4
	goto eu
ev:
	switch aN {
	case 0:
		goto eP
	case 1:
		dB = aw
		goto eE
	default:
		ga = aw
		goto eI
	case 6:
	case 11:
		dz = aw
		goto eA
	}
	goto ew
eP:
	on = *(*float64)(unsafe.Add(a, uint32(y+12)))
	aP = on
	goto e
ex:
	m.StepsLeft = b - 1
	oo = Fn3300(m, y)
	a = m.M
	b = m.StepsLeft
	fV = 1
	nw = m.G1
	if nw == fV {
		bg = aN
		bm = aw
		bh = fV
		goto h
	}
	dy = oo
	goto ey
ez:
	aP = dy
	goto e
eB:
	m.StepsLeft = b - 1
	op = Fn6115(m, y)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		bg = aN
		bm = dz
		bh = 2
		goto h
	}
	dA = op
	goto eC
eD:
	aP = dA
	goto e
eF:
	m.StepsLeft = b - 1
	Fn4036(m, y, 16798879)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		bg = aN
		bm = dB
		bh = 3
		goto h
	}
	goto eG
eH:
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	fW = 4
	m.StepsLeft = b - 1
	nF = Fn6094(m, y, fW, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		bg = aN
		bm = ga
		bh = fW
		goto h
	}
	fX = nF
	goto eK
eL:
	oq = *(*float64)(unsafe.Add(a, uint32(fX+12)))
	aP = oq
	goto e
a0:
	m.StepsLeft = b - 1
	or = Fn5942(m, T, bi)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		h = b7
		i = aH
		j = T
		k = aI
		l = bi
		n = a9
		o = ba
		p = bb
		r = cj
		s = ck
		q = 17
		goto a
	}
	gb = or
	goto a1
a2:
	bn = *(*float64)(unsafe.Add(a, uint32(aH+12)))
	if base.F64_ne(ax, ax)|base.F64_ne(bn, bn) != 0 {
		goto eQ
	}
	if base.F64_eq(ax, bn) != 0 {
		goto eR
	}
	if base.F64_gt(ax, bn) != 0 {
		goto eS
	}
	if base.F64_lt(ax, bn) != 0 {
		goto eT
	}
	f0 = 2
eU:
	b8 = f0
p:
	cg = b8
	goto m
eQ:
	b8 = 2
	goto p
eR:
	b8 = 1
	goto p
eS:
	b8 = 3
	goto p
eT:
	f0 = -1
	goto eU
a3:
	m.StepsLeft = b - 1
	nX = Fn5885(m, bj, bk, 135)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		h = bj
		i = bk
		j = b9
		k = ca
		l = cb
		n = cc
		o = cd
		p = ce
		r = cl
		s = cm
		q = 18
		goto a
	}
	dr = nX
	goto a4
a6:
	n1 = *(*int32)(unsafe.Add(a, uint32(ds+12)))
	dt = n1
	goto a7
a8:
	m.StepsLeft = b - 1
	n3 = Fn5954(m, dt, cf)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		h = dt
		i = cf
		j = f1
		k = f2
		l = f3
		n = f4
		o = f5
		p = f6
		r = gd
		s = ge
		q = 19
		goto a
	}
	f7 = n3
	goto a9
ba:
	m.G0 = bo + 16
	m.StepsLeft = b
	return cg
}
func Fn6912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, fB, fC, fD, fE, fF, J, fG, fH, fI, fJ, fK, fL, fM, fN, an int32
	var E, q, r, c9, da, db, dc, fO, fP, fQ, fR, fS, fT, fU, u, fV int32
	var fW, T, aJ, dd, de, ab, df, dg, b9, aK, c, ac, v, K, fX, dh int32
	var fY, fZ, aL, f0, f1, di, aM, aN, f2, ca, f3, f4, f5, f6, f7, ad int32
	var f8, f9, ga, gb, gc, gd, cb, aO, aP, aQ, dj, dk, ge, gf, gg, gh int32
	var gi, gj, gk, cc, gl, gm, cd, dl, gn, gp, gq, aR, aS, ce, gr, dm int32
	var dn, gs, gt, L, gu, gv, do, aT, aU, cf, gw, dp, dq, dr, gx, ds int32
	var dt, du, dv, gy, dw, gz, gA, dx, dy, dz, dA, gB, gC, gD, gE, gF int32
	var gG, ae, gH, gI, gJ, dB, dC, gK, A, gL, gM, dD, cg, gN, gO, gP int32
	var dE, p, gQ, dF, af, ao, gR, gS, aV, U, F, gT, gU, gV, ch, gW int32
	var gX, aW, gY, aX, ap, gZ, ci, g0, cj, ck, cl, dG, dH, g1, aY, aZ int32
	var ag, g2, g3, dI, g4, g5, g6, g7, g8, g9, ha, dJ, hb, hc, hd, he int32
	var hf, hg, hh, dK, hi, hj, cm, hk, dL, dM, hl, hm, hn, ho, hp, hq int32
	var hr, dN, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, a0, a1, hC, cn int32
	var hD, hE, hF, hG, hH, a2, hI, hJ, hK, hL, ah, V, dO, dP, hM, hN int32
	var hO, hP, hQ, hR, hS, aq, hT, hU, dQ, B, a3, hV, dR, hW, dS, hX int32
	var hY, co, hZ, C, h0, ar, h1, h2, h3, h4, dT, h5, cp, h6, as, h7 int32
	var a4, a5, h8, h9, ia, ib, ic, a6, id, dU, ie, ig, dV, cq, ih, a7 int32
	var a8, a9, ba, ii, ij, ik, il, im, in, bb, io, ip, iq, dW, ir, bc int32
	var is, at, au, it, iu, iv, bd, be, av, bf, bg, iw, bh, W, bi, cr int32
	var bj, ix, iy, bk, aw, iz, cs, iA, dX, dY, dZ, ax, ai, bl, bm, bn int32
	var iB, iC, d0, d1, d2, d3, d4, iD, bo, bp, bq, br, ay, bs, bt, bu int32
	var bv, iE, iF, d5, G, d6, X, w, d, x, y, o, z, iG, az, iH int32
	var bw, iI, d7, bx, aA, d8, iJ, iK, ct, iL, iM, iN, iO, iP, cu, iQ int32
	var iR, iS, aB, d9, ea, iT, iU, iV, iW, iX, iY, iZ, eb, i0, ec, i1 int32
	var by, bz, i2, ed, cv, i3, i4, Y, i5, cw, ee, i6, ef, eg, i7, i8 int32
	var i9, ja, jb, jc, cx, jd, je, jf, eh, jg, ei, bA, jh, Z, ji, jj int32
	var jk, D, jl, jm, ej, ek, el, bB, em, jn, aj, jo, jp, jq, H, jr int32
	var js, en, eo, ep, eq, N, I, ak, jt, ju, aC, jv, jw, jx, cy, jy int32
	var bC, bD, jz, jA, er, es, aD, jB, jC, aa, bE, jD, aE, jE, et, jF int32
	var eu, jG, jH, jI, jJ, jK, ev, jL, jM, aF, ew, jN, jO, jP, jQ, jR int32
	var jS, jT, cz, jU, bF, jV, ex, ey, ez, eA, eB, cA, bG, jW, eC, jX int32
	var jY, cB, jZ, bH, eD, j0, j1, eE, j2, eF, j3, eG, eH, eI, j4, j5 int32
	var j6, j7, j8, j9, eJ, ka, kb, kc, bI, kd, cC, ke, al, kf, kg, eK int32
	var cD, kh, ki, kj, kk, kl, km, kn, ko, bJ, kp, kq, kr, ks, kt, ku int32
	var kv, kw, eL, kx, ky, eM, kz, kA, kB, kC, kD, kE, eN, kF, kG, kH int32
	var kI, kJ, eO, kK, eP, aG, cE, kL, kM, bK, kN, kO, kP, cF, kQ, cG int32
	var cH, cI, kR, eQ, eR, eS, eT, bL, bM, kS, kT, aH, eU, kU, bN, kV int32
	var kW, kX, kY, kZ, bO, k0, k1, k2, eV, eW, eX, k3, k4, k5, k6, k7 int32
	var k8, k9, cJ, la, lb, cK, eY, lc, bP, bQ, cL, ld, eZ, le, lf, O int32
	var lg, cM, lh, li, lj, e0, lk, ll, e1, e2, e3, lm, ln, lo, lp, lq int32
	var lr, bR, ls, lt, lu, e4, lv, cN, lw, cO, lx, bS, ly, lz, lA, lB int32
	var lC, bT, lD, lE, lF, e5, e6, e7, lG, lH, lI, lJ, lK, lL, lM, cP int32
	var lN, lO, cQ, e8, lP, bU, bV, cR, lQ, e9, lR, lS, P, lT, cS, lU int32
	var lV, lW, fa, lX, lY, fb, fc, fd, lZ, l4, l5, l6, l7, l8, bW, l9 int32
	var ma, mb, fe, mc, cT, md, cU, bX, bY, me, mf, aI, ff, mg, bZ, mh int32
	var mi, mj, mk, ml, b0, mm, mn, mo, fg, fh, fi, mp, mq, mr, ms, mt int32
	var mu, mv, cV, mw, mx, cW, fj, my, b1, b2, cX, mz, fk, mA, mB, Q int32
	var mC, cY, mD, mE, mF, fl, mG, mH, fm, fn, fo, mI, mJ, mK, mL, mM int32
	var mN, b3, mO, mP, mQ, fp, mR, cZ, mS, c0, mT, b4, mU, mV, mW, mX int32
	var mY, b5, mZ, m0, m1, fq, fr, fs, m2, m3, m4, m5, m6, m7, m8, c1 int32
	var m9, na, c2, ft, nb, b6, b7, c3, nc, fu, nd, ne, R, nf, c4, ng int32
	var nh, ni, fv, nj, nk, fw, fx, fy, nl, nm, nn, no, np, nq, b8, nr int32
	var ns, nt, fz, nu, fA, s, t, nv, e, f, g, h, i, j, k, l int32
	var n, nw, nx, ny, nz, nA, nB, S, nC, nD, nE int32
	var nF, c5, nG, c6, nH, c7, nI, c8 float64
	am = 0
	fB = m.G1
	if fB == 2 {
		goto I
	}
	an = l0
	E = l1
	q = l2
	r = l3
	c9 = am
	da = am
	db = am
	dc = am
J:
	fO = m.G1
	if fO == 2 {
		goto K
	}
	u = am
L:
	fV = m.G1
	if fV == 0 {
		goto M
	}
	aK = an
	c = c9
	ac = da
	v = db
	K = dc
N:
	fX = m.G1
	dh = 0
	if base.B2i32(fX == dh)|base.B2i32(u == dh) != 0 {
		goto O
	}
	aL = aK
P:
	f0 = m.G1
	if f0 == 0 {
		goto Q
	}
	aM = aL
	aN = E
R:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(u == 1) != 0 {
		goto S
	}
	A = aM
T:
	gL = m.G1
	if gL == 0 {
		goto U
	}
	cg = aN
V:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(u == 2) != 0 {
		goto W
	}
X:
	gP = m.G1
	if gP == 0 {
		s = A
		t = c
		goto b
	}
	dE = A
	p = cg
Y:
	gQ = m.G1
	if gQ == 0 {
		goto Z
	}
	af = dE
	ao = ac
aa:
	gR = m.G1
	if gR == 0 {
		goto ab
	}
	aV = af
	U = ao
	F = K
ac:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(u == 3) != 0 {
		goto ad
	}
	ch = aV
ae:
	gW = m.G1
	if gW == 0 {
		goto af
	}
	aY = ch
	aZ = q
	ag = U
ag:
	g2 = m.G1
	if g2 == 0 {
		goto ah
	}
ai:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(u == 4) != 0 {
		goto aj
	}
ak:
	hy = m.G1
	if hy == 0 {
		goto al
	}
am:
	hz = m.G1
	if hz == 0 {
		goto an
	}
	a0 = aY
	a1 = p
ao:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(u == 5) != 0 {
		goto ap
	}
	bc = a0
aq:
	is = m.G1
	if is == 0 {
		goto ar
	}
	at = a1
	au = aZ
as:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(u == 6) != 0 {
		goto at
	}
au:
	iv = m.G1
	if iv == 0 {
		G = bc
		d6 = at
		X = au
		w = r
		d = c
		x = u
		y = ag
		o = v
		z = F
		goto av
	}
	bd = bc
	be = at
	av = au
	bf = ag
	bg = F
aw:
	iw = m.G1
	if iw == 0 {
		goto ax
	}
	bh = bd
	W = be
	bi = av
	cr = bf
	bj = bg
ay:
	ix = m.G1
	if ix == 0 {
		goto az
	}
	dX = bh
	dY = bi
	dZ = cr
aA:
	ax = dX
	ai = W
	bl = dY
	bm = dZ
	bn = bj
m:
	iB = m.G1
	if iB == 0 {
		goto aB
	}
	d0 = ax
	d1 = ai
	d2 = bl
	d3 = bm
	d4 = bn
aC:
	iD = m.G1
	if iD == 0 {
		goto aD
	}
aE:
	bo = d0
	bp = d1
	bq = d2
	br = r
	ay = c
	bs = u
	bt = d3
	bu = v
	bv = d4
j:
	iE = m.G1
	if iE == 0 {
		goto aF
	}
	d5 = bo
aG:
	G = d5
	d6 = bp
	X = bq
	w = br
	d = ay
	x = bs
	y = bt
	o = bu
	z = bv
av:
	iG = m.G1
	if iG != 0 {
		goto aH
	}
	az = base.B2i32(G == 1)
aI:
	iH = m.G1
	if iH == 0 {
		goto aJ
	}
	bw = az
aK:
	iI = m.G1
	if iI == 0 {
		goto aL
	}
	bx = G
	aA = bw
aM:
	d8 = 1
	iJ = m.G1
	if iJ|bx == 0 {
		bA = aA<<(uint(d8)%32) | d8
		goto aN
	}
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(x == 7) != 0 {
		goto aO
	}
	ei = bx
aP:
	bA = ei
aN:
	jh = m.G1
	if jh != 0 {
		goto aQ
	}
	Z = d + 20
aR:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(x == 8) != 0 {
		goto aS
	}
	D = bA
aT:
	jl = m.G1
	if jl == 0 {
		goto aU
	}
	bB = D
	em = Z
aV:
	jn = m.G1
	if jn != 0 {
		goto aW
	}
	aj = d + 28
aX:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(x == 9) != 0 {
		goto aY
	}
	H = bB
aZ:
	jr = m.G1
	if jr == 0 {
		goto a0
	}
	eq = X
a1:
	N = H
	I = aj
	ak = eq
c:
	jt = m.G1
	if jt == 0 {
		goto a2
	}
	aC = ak
a3:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(x == 10) != 0 {
		goto a4
	}
	cy = N
a5:
	jy = m.G1
	if jy == 0 {
		goto a6
	}
	bC = cy
	bD = I
a7:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(x == 11) != 0 {
		goto a8
	}
a9:
	er = bC
	es = bD
	aD = aC
ba:
	jB = m.G1
	if jB == 0 {
		goto bb
	}
	aa = er
	bE = es
bc:
	jD = m.G1
	if jD == 0 {
		goto bd
	}
	aE = bE
be:
	jE = m.G1
	if aE != 0 {
		goto bf
	}
	et = 1
bg:
	if et != 0 {
		goto bh
	}
	al = aa
bi:
	kf = m.G1
	if kf == 0 {
		goto bj
	}
	cD = aE
bk:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(x == 13) != 0 {
		goto bl
	}
	eP = al
bm:
	aG = eP
	cE = cD
n:
	kL = m.G1
	if kL == 0 {
		goto bn
	}
	bK = cE
bo:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(x == 14) != 0 {
		goto bp
	}
	cF = aG
bq:
	kQ = m.G1
	if kQ == 0 {
		s = cF
		t = d
		goto b
	}
	cG = cF
	cH = bK
	cI = aD
br:
	kR = m.G1
	if kR == 0 {
		goto bs
	}
	eS = cG
bt:
	eT = eS
	bL = cH
	bM = cI
bu:
	kS = m.G1
	kT = m.G1
	if kT != 0 {
		goto bv
	}
	aH = base.B2i32(o == 0)
bw:
	if aH != 0 {
		goto bx
	}
	eU = 1
by:
	if eU != 0 {
		goto bz
	}
	cO = aH
bA:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(x == 16) != 0 {
		goto bB
	}
	cT = cO
bC:
	md = m.G1
	if md == 0 {
		s = cT
		t = d
		goto b
	}
	cU = cT
	bX = bL
	bY = bM
o:
	me = m.G1
	mf = m.G1
	if mf != 0 {
		goto bD
	}
	aI = base.B2i32(o == 0)
bE:
	if aI != 0 {
		goto bF
	}
	ff = 1
bG:
	if ff != 0 {
		goto bH
	}
	c0 = aI
bI:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(x == 18) != 0 {
		goto bJ
	}
	fA = c0
bK:
	s = fA
	t = d
b:
	nv = m.G1
	if nv == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 32
	fF = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(J)))
	fH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(J)+20))
	fL = *(*int32)(unsafe.Add(a, uint32(J)+24))
	fM = *(*int32)(unsafe.Add(a, uint32(J)+28))
	fN = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = fG
	E = fN
	q = fH
	r = fI
	c9 = fJ
	da = fK
	db = fL
	dc = fM
	goto J
a:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = n
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = l
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 32
	m.StepsLeft = b
	return 0
K:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	u = fU
	goto L
M:
	fW = m.G0
	T = fW - 32
	m.G0 = T
	if uint32(E) <= uint32(an) {
		ab = an
		goto p
	}
	aJ = an
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if base.B2i32(5 <= uint32(dd-9))&base.B2i32(dd != 32) != 0 {
		ab = aJ
		goto p
	}
	de = aJ + 1
	if E != de {
		aJ = de
		goto bM
	}
	ab = E
p:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = ab
	df = 0
	if uint32(E) <= uint32(ab) {
		b9 = df
		goto q
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	switch dg - 43 {
	case 0, 2:
		goto bN
	default:
		b9 = df
	}
q:
	aK = T + 24
	c = T
	ac = T + 20
	v = b9
	K = T + 16
	goto N
bN:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = ab + 1
	b9 = base.B2i32(dg == 45)
	goto q
O:
	m.StepsLeft = b - 1
	fY = Fn6913(m, aK, E, ac, K)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		e = aK
		f = E
		g = q
		h = r
		i = c
		j = ac
		k = v
		l = K
		n = 0
		goto a
	}
	aL = fY
	goto P
Q:
	if aL != 0 {
		dE = aL
		p = E
		goto Y
	}
	if q == 0 {
		f1 = *(*int32)(unsafe.Add(a, _consts[12]))
		di = *(*int32)(unsafe.Add(a, _consts[2]))
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = di
		aM = f1
		aN = di
		goto R
	}
	s = 2
	t = c
	goto b
S:
	ca = 0
	f3 = m.G1
	if f3 == 2 {
		goto bO
	}
	cb = aN
	aO = aM
	aP = 15
	aQ = 20
	dj = ca
	dk = ca
bP:
	ge = m.G1
	if ge == 2 {
		goto bQ
	}
	cc = ca
bR:
	gl = m.G1
	if gl == 0 {
		goto bS
	}
	aR = cb
	aS = dj
	ce = dk
bT:
	gr = m.G1
	dm = 0
	if base.B2i32(gr == dm)|base.B2i32(cc == dm) != 0 {
		goto bU
	}
	L = aR
bV:
	gu = m.G1
	gv = m.G1
	if gv != 0 {
		goto bW
	}
	do = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if L&3 != 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if aT&31 != 26 {
		goto k
	}
	if aT&127002 == 53274 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT & -131078
	dq = aT
	dr = do
bX:
	gx = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	ds = dq
	dt = dr
	du = base.B2i32(gx&64 == 0)
bY:
	if du != 0 {
		goto bZ
	}
	dv = 1
b0:
	if dv != 0 {
		goto b1
	}
b2:
	gA = m.G1
	if gA == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dC = 1
	gK = m.G1
	if gK == dC {
		e = aM
		f = aN
		g = q
		h = r
		i = c
		j = ac
		k = v
		l = K
		n = dC
		goto a
	}
	A = dB
	goto T
bO:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 24
	f7 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	f9 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	gd = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cb = f8
	aO = gd
	aP = f9
	aQ = ga
	dj = gb
	dk = gc
	goto bP
s:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = dA
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = ce
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 24
	dB = 0
	goto r
bQ:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cc = gk
	goto bR
bS:
	gm = m.G0
	cd = gm - 16
	m.G0 = cd
	dl = 12
	gn = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+dl)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp+328)))
	aR = gq
	aS = cd
	ce = cd + dl
	goto bT
bU:
	dn = 1
	m.StepsLeft = b - 1
	gs = Fn4460(m, aR, aO, aP, dn, aQ, ce)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == dn {
		dx = aR
		dy = aP
		dz = aQ
		dA = 0
		goto s
	}
	L = gs
	goto bV
bW:
	ds = aP
	dt = aQ
	du = aO
	goto bY
k:
	aU = int32(uint32(do-12) >> 2)
	cf = 127
	gw = base.B2i32(uint32(aU) < uint32(cf))
	if uint32(aU) < uint32(cf) {
		goto b4
	}
	dp = cf
b5:
	*(*int32)(unsafe.Add(a, uint32(L+8))) = dp<<19 | 1610612736
	dq = gw
	dr = aU
	goto bX
b4:
	dp = aU
	goto b5
bZ:
	dv = gu
	goto b0
b1:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(cc == 1) != 0 {
		goto b6
	}
b7:
	goto b2
b6:
	m.StepsLeft = b - 1
	Fn4461(m, L)
	a = m.M
	b = m.StepsLeft
	dw = 1
	gz = m.G1
	if gz == dw {
		dx = L
		dy = ds
		dz = dt
		dA = dw
		goto s
	}
	goto b7
b3:
	m.G0 = aS + 16
	dB = L
	goto r
U:
	*(*int64)(unsafe.Add(a, uint32(A+12))) = 12884901889
	if A == 0 {
		s = A
		t = c
		goto b
	}
	if A&3 != 0 {
		s = A
		t = c
		goto b
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	dD = gM & 8
	if dD != 0 {
		s = A
		t = c
		goto b
	}
	cg = dD
	goto V
W:
	m.StepsLeft = b - 1
	Fn8431(m, A)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		e = A
		f = cg
		g = q
		h = r
		i = c
		j = ac
		k = v
		l = K
		n = 2
		goto a
	}
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3
	dF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = dF
	ao = base.B2i32(uint32(p) <= uint32(dF))
	goto aa
ab:
	if ao != 0 {
		bd = af
		be = p
		av = q
		bf = ao
		bg = K
		goto aw
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if gS != 47 {
		bh = af
		W = p
		bi = q
		cr = ao
		bj = K
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af + 1
	aV = c + 24
	U = c + 28
	F = c + 12
	goto ac
ad:
	m.StepsLeft = b - 1
	gU = Fn6913(m, aV, p, U, F)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		e = aV
		f = p
		g = q
		h = r
		i = c
		j = U
		k = v
		l = F
		n = 3
		goto a
	}
	ch = gU
	goto ae
af:
	if ch == 0 {
		goto b8
	}
	if q == 0 {
		dG = q
		dH = U
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gY = base.B2i32(uint32(p) <= uint32(aW))
	if uint32(p) <= uint32(aW) {
		cj = aW
		ck = gY
		cl = U
		goto u
	}
	aX = aW
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if 5 <= uint32(ap-9) {
		goto ca
	}
cb:
	ci = aX + 1
	g0 = base.B2i32(p != ci)
	if p != ci {
		aX = ci
		goto b9
	}
	cj = p
	ck = g0
	cl = ap
u:
	if cj == p {
		dG = ck
		dH = cl
		goto t
	}
	s = 2
	t = c
	goto b
b8:
	gX = base.B2i32(q == 0)
	if q == 0 {
		d0 = gX
		d1 = p
		d2 = q
		d3 = U
		d4 = F
		goto aC
	}
	s = 2
	t = c
	goto b
t:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aY = base.B2i32(g1 != 1)
	aZ = dG
	ag = dH
	goto ag
ca:
	gZ = base.B2i32(ap != 32)
	if ap != 32 {
		cj = aX
		ck = gZ
		cl = ap
		goto u
	}
	goto cb
ah:
	if aY != 0 {
		goto am
	}
	if r != 0 {
		goto ai
	}
	s = 2
	t = c
	goto b
aj:
	dI = 0
	g4 = m.G1
	if g4 == 2 {
		goto cc
	}
	dJ = dI
cd:
	hb = m.G1
	if hb == 2 {
		goto ce
	}
	dK = dI
cf:
	hi = m.G1
	if hi == 0 {
		goto cg
	}
	cm = dJ
ch:
	hk = m.G1
	dL = 0
	if base.B2i32(hk == dL)|base.B2i32(dK == dL) != 0 {
		goto ci
	}
cj:
	hm = m.G1
	if hm == 0 {
		goto ck
	}
cl:
	hx = m.G1
	if hx == 1 {
		e = aY
		f = p
		g = aZ
		h = r
		i = c
		j = ag
		k = v
		l = F
		n = 4
		goto a
	}
	goto ak
cc:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	dJ = ha
	goto cd
cm:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = dM
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	dN = 4
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + dN
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = cm
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + dN
	goto cl
ce:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	dK = hh
	goto cf
cg:
	hj = *(*int32)(unsafe.Add(a, _consts[51]))
	cm = hj
	goto ch
ci:
	dM = 0
	m.StepsLeft = b - 1
	Fn3993(m, cm, 16951680, dM)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		goto cm
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	hA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = hB
	a1 = hA
	goto ao
ap:
	cn = 0
	hD = m.G1
	if hD == 2 {
		goto cn
	}
	ah = a0
	V = a1
	dO = cn
	dP = cn
co:
	hM = m.G1
	if hM == 2 {
		goto cp
	}
	aq = cn
cq:
	hT = m.G1
	if hT == 0 {
		goto cr
	}
	B = dO
	a3 = dP
cs:
	hV = m.G1
	if a3 != 0 {
		goto ct
	}
	dR = 1
cu:
	if dR != 0 {
		goto cv
	}
	C = ah
cw:
	h0 = m.G1
	if h0 != 0 {
		goto cx
	}
	ar = base.B2i32(C == 0)
cy:
	h1 = m.G1
	if h1 == 0 {
		goto cz
	}
cA:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(aq == 1) != 0 {
		goto cB
	}
	cp = C
cC:
	h6 = m.G1
	if h6 == 0 {
		cq = cp
		goto v
	}
	as = cp
l:
	h7 = m.G1
	if h7 == 0 {
		goto cD
	}
	a4 = as
	a5 = V
cE:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(aq == 2) != 0 {
		goto cF
	}
cG:
	ia = m.G1
	if ia == 0 {
		goto cH
	}
	a6 = a4
cI:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(aq == 3) != 0 {
		goto cJ
	}
	dV = a6
cK:
	cq = dV
v:
	ih = m.G1
	if ih == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ir = m.G1
	if ir == 1 {
		e = a0
		f = a1
		g = aZ
		h = r
		i = c
		j = ag
		k = v
		l = F
		n = 5
		goto a
	}
	bc = dW
	goto aq
cn:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 16
	hH = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(a2)))
	hJ = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	ah = hI
	V = hL
	dO = hJ
	dP = hK
	goto co
d:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = ba
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a7
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = a9
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 16
	dW = 0
	goto w
cp:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	aq = hS
	goto cq
cr:
	hU = m.G0
	dQ = hU - 16
	m.G0 = dQ
	B = dQ
	a3 = base.B2i32(ah&1 == 0)
	goto cs
ct:
	dR = hV
	goto cu
cv:
	hW = m.G1
	dS = 0
	if base.B2i32(hW == dS)|base.B2i32(aq == dS) != 0 {
		goto cM
	}
	co = ah
cN:
	hZ = m.G1
	if hZ == 0 {
		cq = co
		goto v
	}
	C = co
	goto cw
cM:
	m.StepsLeft = b - 1
	hX = Fn5919(m, ah, V)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		a7 = ah
		a8 = V
		a9 = a3
		ba = 0
		goto d
	}
	co = hX
	goto cN
cx:
	ar = a3
	goto cy
cz:
	if ar != 0 {
		as = C
		goto l
	}
	if C&2 != 0 {
		as = C
		goto l
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if h2&31 != 10 {
		as = C
		goto l
	}
	goto cA
cB:
	m.StepsLeft = b - 1
	h4 = Fn3314(m, C, V)
	a = m.M
	b = m.StepsLeft
	dT = 1
	h5 = m.G1
	if h5 == dT {
		a7 = C
		a8 = V
		a9 = ar
		ba = dT
		goto d
	}
	cp = h4
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = V
	a4 = B + 12
	a5 = B + 8
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn5883(m, a4, a5)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		a7 = a4
		a8 = a5
		a9 = ar
		ba = 2
		goto d
	}
	goto cG
cH:
	ib = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a6 = ic
	goto cI
cJ:
	dU = 1
	m.StepsLeft = b - 1
	ie = Fn8625(m, a6, 45, dU, B)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == dU {
		a7 = a6
		a8 = a5
		a9 = ar
		ba = 3
		goto d
	}
	dV = ie
	goto cK
cL:
	m.G0 = B + 16
	dW = cq
	goto w
ar:
	at = c + 20
	au = c + 28
	goto as
at:
	m.StepsLeft = b - 1
	Fn6904(m, at, au)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		e = bc
		f = at
		g = au
		h = r
		i = c
		j = ag
		k = v
		l = F
		n = 6
		goto a
	}
	goto au
ax:
	if av != 0 {
		ax = bd
		ai = be
		bl = av
		bm = bf
		bn = bg
		goto m
	}
	bo = bd
	bp = be
	bq = av
	br = r
	ay = c
	bs = u
	bt = bf
	bu = v
	bv = bg
	goto j
az:
	iy = base.B2i32(bi == 0)
	if bi == 0 {
		bo = bh
		bp = W
		bq = iy
		br = r
		ay = c
		bs = u
		bt = cr
		bu = v
		bv = bj
		goto j
	}
	bk = bh
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if 5 <= uint32(aw-9) {
		goto cP
	}
cQ:
	cs = bk + 1
	iA = base.B2i32(W != cs)
	if W != cs {
		bk = cs
		goto cO
	}
	dX = W
	dY = iA
	dZ = aw
	goto aA
cP:
	iz = base.B2i32(aw != 32)
	if aw != 32 {
		ax = bk
		ai = W
		bl = iz
		bm = aw
		bn = bj
		goto m
	}
	goto cQ
aB:
	iC = base.B2i32(ax == ai)
	if ax == ai {
		bo = iC
		bp = ai
		bq = bl
		br = r
		ay = c
		bs = u
		bt = bm
		bu = v
		bv = bn
		goto j
	}
	s = 2
	t = c
	goto b
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3
	goto aE
aF:
	iF = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	d5 = iF
	goto aG
aH:
	az = d6
	goto aI
aJ:
	if az != 0 {
		er = G
		es = az
		aD = X
		goto ba
	}
	if G&1 == 0 {
		cG = G
		cH = az
		cI = X
		goto br
	}
	bw = base.B2i32(0 <= G)
	goto aK
aL:
	if bw != 0 {
		bB = G
		em = bw
		goto aV
	}
	d7 = G >> 1
	bx = base.B2i32(uint32(d7) < 3221225473)
	aA = 0 - d7
	goto aM
aO:
	ct = 0
	iL = m.G1
	if iL == 2 {
		goto cR
	}
	aB = aA
	d9 = ct
	ea = ct
cS:
	iT = m.G1
	if iT == 2 {
		goto cT
	}
	eb = ct
cU:
	i0 = m.G1
	if i0 == 0 {
		goto cV
	}
	by = d9
	bz = ea
cW:
	i2 = m.G1
	ed = 0
	if base.B2i32(i2 == ed)|base.B2i32(eb == ed) != 0 {
		goto cX
	}
	Y = by
cY:
	i5 = m.G1
	if i5 == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jg = m.G1
	if jg == 1 {
		e = bx
		f = aA
		g = X
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 7
		goto a
	}
	ei = eh
	goto aP
cR:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 12
	iP = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	iR = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	aB = iQ
	d9 = iR
	ea = iS
	goto cS
c0:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = 0
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aB
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = bz
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 12
	eh = 0
	goto x
cT:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	eb = iZ
	goto cU
cV:
	ec = aB >> 31
	i1 = *(*int32)(unsafe.Add(a, _consts[35]))
	by = i1
	bz = ec ^ aB - ec
	goto cW
cX:
	cv = 1
	m.StepsLeft = b - 1
	i3 = Fn3252(m, by, cv, cv)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == cv {
		goto c0
	}
	Y = i3
	goto cY
cZ:
	cw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cw&16384 != 0 {
		goto c1
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = bz
	ef = cw
	eg = 1
c2:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = eg
	if aB < 0 {
		goto c3
	}
c4:
	eh = Y
	goto x
c1:
	ee = cw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(Y))) = ee
	ef = ee
	eg = bz
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(Y))) = ef & -8193
	goto c4
aQ:
	Z = aA
	goto aR
aS:
	m.StepsLeft = b - 1
	jj = Fn5950(m, 21, bA)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		e = bA
		f = Z
		g = X
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 8
		goto a
	}
	D = jj
	goto aT
aU:
	jm = base.B2i32(D == 0)
	if D == 0 {
		N = D
		I = Z
		ak = jm
		goto c
	}
	ej = D & 3
	if ej != 0 {
		N = D
		I = Z
		ak = ej
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(D)))
	el = base.B2i32(ek&31 != 4)
	if ek&31 != 4 {
		N = D
		I = Z
		ak = el
		goto c
	}
	cU = D
	bX = Z
	bY = el
	goto o
aW:
	aj = em
	goto aX
aY:
	m.StepsLeft = b - 1
	jp = Fn5950(m, 21, bB)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		e = bB
		f = aj
		g = X
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 9
		goto a
	}
	H = jp
	goto aZ
a0:
	js = base.B2i32(H == 0)
	if H == 0 {
		N = H
		I = aj
		ak = js
		goto c
	}
	en = H & 3
	if en != 0 {
		N = H
		I = aj
		ak = en
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(H)))
	ep = base.B2i32(eo&31 == 4)
	if eo&31 == 4 {
		eT = H
		bL = aj
		bM = ep
		goto bu
	}
	eq = ep
	goto a1
a2:
	ju = *(*int32)(unsafe.Add(a, uint32(I)))
	aC = ju
	goto a3
a4:
	m.StepsLeft = b - 1
	jw = Fn5913(m, aC, N)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		e = N
		f = I
		g = aC
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 10
		goto a
	}
	cy = jw
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(I))) = cy
	bC = d + 20
	bD = d + 28
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn6904(m, bC, bD)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		e = bC
		f = bD
		g = aC
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 11
		goto a
	}
	goto a9
bb:
	jC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = jC
	bE = base.B2i32(o == 0)
	goto bc
bd:
	if bE != 0 {
		aG = aa
		cE = bE
		goto n
	}
	aE = base.B2i32(aa&1 == 0)
	goto be
bf:
	et = jE
	goto bg
bh:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(x == 12) != 0 {
		goto c5
	}
	cC = aa
c6:
	ke = m.G1
	if ke == 0 {
		aG = cC
		cE = aE
		goto n
	}
	al = cC
	goto bi
c5:
	eu = 0
	jG = m.G1
	if jG == 2 {
		goto c7
	}
	aF = aa
	ew = eu
c8:
	jN = m.G1
	if jN == 2 {
		goto c9
	}
	cz = eu
da:
	jU = m.G1
	if jU != 0 {
		goto db
	}
	bF = base.B2i32(aF&1 == 0)
dc:
	jV = m.G1
	if jV == 0 {
		goto dd
	}
	cA = aF
	bG = bF
de:
	jW = m.G1
	eC = 0
	if base.B2i32(jW == eC)|base.B2i32(cz == eC) != 0 {
		goto df
	}
	cB = cA
dg:
	jZ = m.G1
	if jZ == 0 {
		goto dh
	}
	bH = cB
	eD = bG
di:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(cz == 1) != 0 {
		goto dj
	}
	eF = bH
dk:
	j3 = m.G1
	if j3 == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	kd = m.G1
	if kd == 1 {
		e = aa
		f = aE
		g = aD
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 12
		goto a
	}
	cC = bI
	goto c6
c7:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 8
	jK = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(ev)))
	jM = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	aF = jL
	ew = jM
	goto c8
y:
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = eI
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 4
	j9 = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eG
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = eH
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 8
	bI = 0
	goto e
c9:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	cz = jT
	goto da
db:
	bF = ew
	goto dc
dd:
	if bF != 0 {
		bH = aF
		eD = bF
		goto di
	}
	ex = 0
	ey = aF >> 1
	ez = ex - ey
	eA = base.B2i32(ey == -1073741824)
	if eA != ex {
		cA = eA
		bG = ez
		goto de
	}
	eB = 1
	bI = ez<<(uint(eB)%32) | eB
	goto e
df:
	m.StepsLeft = b - 1
	jX = Fn3269(m, bG)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		eG = cA
		eH = bG
		eI = 0
		goto y
	}
	cB = jX
	goto dg
dh:
	bI = cB
	goto e
dj:
	m.StepsLeft = b - 1
	j1 = Fn3308(m, bH)
	a = m.M
	b = m.StepsLeft
	eE = 1
	j2 = m.G1
	if j2 == eE {
		eG = bH
		eH = eD
		eI = eE
		goto y
	}
	eF = j1
	goto dk
dl:
	bI = eF
	goto e
bj:
	kg = *(*int32)(unsafe.Add(a, uint32(al)))
	eK = kg ^ 8192
	*(*int32)(unsafe.Add(a, uint32(al))) = eK
	cD = eK
	goto bk
bl:
	ki = m.G1
	if ki == 2 {
		goto dm
	}
	bJ = al
dn:
	kp = m.G1
	kq = m.G1
	if kq == 2 {
		goto do
	}
	eL = 0
dp:
	if base.B2i32(kp == 0)|base.B2i32(eL == 0) != 0 {
		goto dq
	}
	eM = bJ
dr:
	kz = m.G1
	if kz == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kK = m.G1
	if kK == 1 {
		e = al
		f = cD
		g = aD
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 13
		goto a
	}
	eP = eO
	goto bm
dm:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	bJ = ko
	goto dn
dt:
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = 0
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	eN = 4
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + eN
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = bJ
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + eN
	eO = 0
	goto z
do:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	eL = kw
	goto dp
dq:
	m.StepsLeft = b - 1
	kx = Fn3267(m, bJ)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		goto dt
	}
	eM = kx
	goto dr
ds:
	eO = eM
	goto z
bn:
	kM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bK = kM
	goto bo
bp:
	m.StepsLeft = b - 1
	kO = Fn6902(m, aG, bK)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		e = aG
		f = bK
		g = aD
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 14
		goto a
	}
	cF = kO
	goto bq
bs:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+1)))
	eR = base.B2i32(eQ&32 == 0)
	if eQ&32 == 0 {
		cU = eR
		bX = cH
		bY = cI
		goto o
	}
	eS = eR
	goto bt
bv:
	aH = eT
	goto bw
bx:
	eU = kS
	goto by
bz:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(x == 15) != 0 {
		goto du
	}
	cN = aH
dv:
	lw = m.G1
	if lw == 0 {
		s = cN
		t = d
		goto b
	}
	cO = cN
	goto bA
du:
	bN = 0
	kV = m.G1
	if kV == 2 {
		goto dw
	}
	c5 = math.Float64frombits(uint64(0x8000000000000000))
	eV = bN
	eW = bN
	eX = bN
dx:
	k3 = m.G1
	if k3 == 2 {
		goto dy
	}
	cJ = bN
dz:
	la = m.G1
	if la == 0 {
		goto dA
	}
	bP = eV
	bQ = eW
	cL = eX
dB:
	ld = m.G1
	eZ = 0
	if base.B2i32(ld == eZ)|base.B2i32(cJ == eZ) != 0 {
		goto dC
	}
	O = bP
dD:
	lg = m.G1
	if lg == 0 {
		goto dE
	}
	cM = bQ
dF:
	lh = m.G1
	if lh == 0 {
		goto dG
	}
dH:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(cJ == 1) != 0 {
		goto dI
	}
f:
	ll = m.G1
	if ll == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lv = m.G1
	if lv == 1 {
		e = aH
		f = bL
		g = bM
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 15
		goto a
	}
	cN = e4
	goto dv
dw:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 20
	kZ = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(kZ)))
	nF = *(*float64)(unsafe.Add(a, uint32(bO)))
	k0 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	k2 = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	c5 = nF
	eV = k2
	eW = k0
	eX = k1
	goto dx
B:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = e3
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*float64)(unsafe.Add(a, uint32(bR))) = c5
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = e1
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = e2
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = cL
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 20
	e4 = 0
	goto A
dy:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	cJ = k9
	goto dz
dA:
	lb = m.G0
	cK = lb - 16
	m.G0 = cK
	eY = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = eY
	lc = *(*int32)(unsafe.Add(a, _consts[52]))
	bP = eY
	bQ = lc
	cL = cK
	goto dB
dC:
	m.StepsLeft = b - 1
	le = Fn4462(m, bP, bQ, 4, 20)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		e1 = bP
		e2 = bQ
		e3 = 0
		goto B
	}
	O = le
	goto dD
dE:
	*(*float64)(unsafe.Add(a, uint32(O+12))) = c5
	cM = base.B2i32(O == 0)
	goto dF
dG:
	if cM != 0 {
		goto f
	}
	if O&3 != 0 {
		goto f
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if li&8 != 0 {
		goto f
	}
	goto dH
dI:
	m.StepsLeft = b - 1
	Fn8431(m, O)
	a = m.M
	b = m.StepsLeft
	e0 = 1
	lk = m.G1
	if lk == e0 {
		e1 = O
		e2 = cM
		e3 = e0
		goto B
	}
	goto f
dJ:
	m.G0 = cL + 16
	e4 = O
	goto A
bB:
	bS = 0
	ly = m.G1
	if ly == 2 {
		goto dK
	}
	c6 = float64(0)
	e5 = bS
	e6 = bS
	e7 = bS
dL:
	lG = m.G1
	if lG == 2 {
		goto dM
	}
	cP = bS
dN:
	lN = m.G1
	if lN == 0 {
		goto dO
	}
	bU = e5
	bV = e6
	cR = e7
dP:
	lQ = m.G1
	e9 = 0
	if base.B2i32(lQ == e9)|base.B2i32(cP == e9) != 0 {
		goto dQ
	}
	P = bU
dR:
	lT = m.G1
	if lT == 0 {
		goto dS
	}
	cS = bV
dT:
	lU = m.G1
	if lU == 0 {
		goto dU
	}
dV:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(cP == 1) != 0 {
		goto dW
	}
g:
	lY = m.G1
	if lY == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	mc = m.G1
	if mc == 1 {
		e = cO
		f = bL
		g = bM
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 16
		goto a
	}
	cT = fe
	goto bC
dK:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 20
	lC = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(lC)))
	nG = *(*float64)(unsafe.Add(a, uint32(bT)))
	lD = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	lF = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	c6 = nG
	e5 = lF
	e6 = lD
	e7 = lE
	goto dL
D:
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = fd
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 + 4
	l8 = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(bW))) = c6
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = fb
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = fc
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = cR
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 20
	fe = 0
	goto C
dM:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	cP = lM
	goto dN
dO:
	lO = m.G0
	cQ = lO - 16
	m.G0 = cQ
	e8 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = e8
	lP = *(*int32)(unsafe.Add(a, _consts[52]))
	bU = e8
	bV = lP
	cR = cQ
	goto dP
dQ:
	m.StepsLeft = b - 1
	lR = Fn4462(m, bU, bV, 4, 20)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		fb = bU
		fc = bV
		fd = 0
		goto D
	}
	P = lR
	goto dR
dS:
	*(*float64)(unsafe.Add(a, uint32(P+12))) = c6
	cS = base.B2i32(P == 0)
	goto dT
dU:
	if cS != 0 {
		goto g
	}
	if P&3 != 0 {
		goto g
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if lV&8 != 0 {
		goto g
	}
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn8431(m, P)
	a = m.M
	b = m.StepsLeft
	fa = 1
	lX = m.G1
	if lX == fa {
		fb = P
		fc = cS
		fd = fa
		goto D
	}
	goto g
dX:
	m.G0 = cR + 16
	fe = P
	goto C
bD:
	aI = cU
	goto bE
bF:
	ff = me
	goto bG
bH:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(x == 17) != 0 {
		goto dY
	}
	cZ = aI
dZ:
	mS = m.G1
	if mS == 0 {
		s = cZ
		t = d
		goto b
	}
	c0 = cZ
	goto bI
dY:
	bZ = 0
	mh = m.G1
	if mh == 2 {
		goto d0
	}
	c7 = math.Float64frombits(uint64(0xfff0000000000000))
	fg = bZ
	fh = bZ
	fi = bZ
d1:
	mp = m.G1
	if mp == 2 {
		goto d2
	}
	cV = bZ
d3:
	mw = m.G1
	if mw == 0 {
		goto d4
	}
	b1 = fg
	b2 = fh
	cX = fi
d5:
	mz = m.G1
	fk = 0
	if base.B2i32(mz == fk)|base.B2i32(cV == fk) != 0 {
		goto d6
	}
	Q = b1
d7:
	mC = m.G1
	if mC == 0 {
		goto d8
	}
	cY = b2
d9:
	mD = m.G1
	if mD == 0 {
		goto ea
	}
eb:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(cV == 1) != 0 {
		goto ec
	}
h:
	mH = m.G1
	if mH == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	mR = m.G1
	if mR == 1 {
		e = aI
		f = bX
		g = bY
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 17
		goto a
	}
	cZ = fp
	goto dZ
d0:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 20
	ml = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(ml)))
	nH = *(*float64)(unsafe.Add(a, uint32(b0)))
	mm = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	mn = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	mo = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	c7 = nH
	fg = mo
	fh = mm
	fi = mn
	goto d1
F:
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = fo
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 4
	mN = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*float64)(unsafe.Add(a, uint32(b3))) = c7
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = fn
	*(*int32)(unsafe.Add(a, uint32(b3)+16)) = cX
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 20
	fp = 0
	goto E
d2:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 4
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	cV = mv
	goto d3
d4:
	mx = m.G0
	cW = mx - 16
	m.G0 = cW
	fj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = fj
	my = *(*int32)(unsafe.Add(a, _consts[52]))
	b1 = fj
	b2 = my
	cX = cW
	goto d5
d6:
	m.StepsLeft = b - 1
	mA = Fn4462(m, b1, b2, 4, 20)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		fm = b1
		fn = b2
		fo = 0
		goto F
	}
	Q = mA
	goto d7
d8:
	*(*float64)(unsafe.Add(a, uint32(Q+12))) = c7
	cY = base.B2i32(Q == 0)
	goto d9
ea:
	if cY != 0 {
		goto h
	}
	if Q&3 != 0 {
		goto h
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if mE&8 != 0 {
		goto h
	}
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn8431(m, Q)
	a = m.M
	b = m.StepsLeft
	fl = 1
	mG = m.G1
	if mG == fl {
		fm = Q
		fn = cY
		fo = fl
		goto F
	}
	goto h
ed:
	m.G0 = cX + 16
	fp = Q
	goto E
bJ:
	b4 = 0
	mU = m.G1
	if mU == 2 {
		goto ee
	}
	c8 = math.Float64frombits(uint64(0x7ff0000000000000))
	fq = b4
	fr = b4
	fs = b4
ef:
	m2 = m.G1
	if m2 == 2 {
		goto eg
	}
	c1 = b4
eh:
	m9 = m.G1
	if m9 == 0 {
		goto ei
	}
	b6 = fq
	b7 = fr
	c3 = fs
ej:
	nc = m.G1
	fu = 0
	if base.B2i32(nc == fu)|base.B2i32(c1 == fu) != 0 {
		goto ek
	}
	R = b6
el:
	nf = m.G1
	if nf == 0 {
		goto em
	}
	c4 = b7
en:
	ng = m.G1
	if ng == 0 {
		goto eo
	}
ep:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(c1 == 1) != 0 {
		goto eq
	}
i:
	nk = m.G1
	if nk == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	nu = m.G1
	if nu == 1 {
		e = c0
		f = bX
		g = bY
		h = w
		i = d
		j = y
		k = o
		l = z
		n = 18
		goto a
	}
	fA = fz
	goto bK
ee:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 20
	mY = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(mY)))
	nI = *(*float64)(unsafe.Add(a, uint32(b5)))
	mZ = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	m0 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	m1 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	c8 = nI
	fq = m1
	fr = mZ
	fs = m0
	goto ef
H:
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = fy
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 4
	nq = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*float64)(unsafe.Add(a, uint32(b8))) = c8
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = fw
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = fx
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = c3
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt + 20
	fz = 0
	goto G
eg:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 4
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	c1 = m8
	goto eh
ei:
	na = m.G0
	c2 = na - 16
	m.G0 = c2
	ft = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = ft
	nb = *(*int32)(unsafe.Add(a, _consts[52]))
	b6 = ft
	b7 = nb
	c3 = c2
	goto ej
ek:
	m.StepsLeft = b - 1
	nd = Fn4462(m, b6, b7, 4, 20)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		fw = b6
		fx = b7
		fy = 0
		goto H
	}
	R = nd
	goto el
em:
	*(*float64)(unsafe.Add(a, uint32(R+12))) = c8
	c4 = base.B2i32(R == 0)
	goto en
eo:
	if c4 != 0 {
		goto i
	}
	if R&3 != 0 {
		goto i
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if nh&8 != 0 {
		goto i
	}
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn8431(m, R)
	a = m.M
	b = m.StepsLeft
	fv = 1
	nj = m.G1
	if nj == fv {
		fw = R
		fx = c4
		fy = fv
		goto H
	}
	goto i
er:
	m.G0 = c3 + 16
	fz = R
	goto G
bL:
	m.G0 = t + 32
	m.StepsLeft = b
	return s
}
func Fn7177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, b9, ca, cb, cc, cd, s, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, ag, d, z, aK, a1, a2, a3, a4, aL, a5, E, cp, cq, cr int32
	var cs, ct, cu, cv, g, cw, cx, a6, a7, aM, F, e, cy, a8, a9, ba int32
	var cz, aN, ah, c, cA, cB, cC, ai, cD, bb, cE, cF, bc, cG, cH, bd int32
	var G, T, cI, cJ, aj, cK, be, cL, cM, bf, cN, bg, aO, cO, bh, cP int32
	var I, h, J, cQ, cR, bi, bj, cS, bk, aP, U, ak, A, cT, cU, cV int32
	var al, cW, cX, cY, bl, cZ, c0, bm, V, am, c1, c2, c3, bn, bo, c4 int32
	var c5, c6, bp, aQ, c7, bq, br, c8, bs, aR, an, B, ao, c9, da, db int32
	var ap, dc, dd, de, bt, df, dg, bu, W, L, dh, di, X, dj, bv, dk int32
	var dl, dm, bw, aS, dn, do, dp, aq, dq, ar, as, dr, ds, dt, Y, du int32
	var dv, dw, bx, by, bz, bA, at, dx, C, aT, au, v, aU, N, dy, dz int32
	var bB, bC, dA, aV, av, aw, dB, dC, dD, ax, dE, dF, dG, bD, dH, dI int32
	var bE, ay, Z, dJ, dK, aa, dL, bF, dM, dN, dO, bG, az, dP, bH, aA int32
	var ab, ac, aB, aW, aC, dQ, bI, bJ, bK, w, bL, bM, x, bN, ad, dR int32
	var bO, dS, bP, aX, aD, K, dT, dU, dV, aE, dW, dX, dY, bQ, dZ, d0 int32
	var bR, ae, H, d1, d2, d3, bS, bT, d4, d5, d6, bU, aY, d7, d8, d9 int32
	var aF, ea, aG, aH, eb, ec, ed, af, ee, ef, eg, bV, bW, bX, bY, aI int32
	var eh, O, t, f, P, Q, R, ei, ej, aJ, ek, bZ, el, em, b0, en int32
	var eo, b1, b2, b3, b4, ep, aZ, b5, b6, a0, eq, er, S, es, b7, q int32
	var r, et, eu, b8, y, ev, i, j, k, l, n, o, p, ew, ex, ey int32
	var ez, eA, eB, u, eC, eD, eE int32
	D = 0
	b9 = m.G1
	if b9 == 2 {
		goto g
	}
	ag = l0
	d = l1
	z = l2
	aK = l3
	a1 = D
	a2 = D
	a3 = D
	a4 = D
	aL = D
	a5 = D
	E = D
h:
	cp = m.G1
	if cp == 2 {
		goto i
	}
	g = D
j:
	cw = m.G1
	if cw == 0 {
		goto k
	}
	aM = a1
	F = a2
	e = a5
l:
	cy = m.G1
	if cy == 0 {
		goto m
	}
	aN = aM
	ah = a3
	c = a4
n:
	cA = m.G1
	if cA == 0 {
		goto o
	}
	ai = aN
p:
	cD = m.G1
	bb = 0
	if base.B2i32(cD == bb)|base.B2i32(g == bb) != 0 {
		goto q
	}
	bc = ai
r:
	cG = m.G1
	if cG == 0 {
		goto s
	}
	bd = ah
t:
	G = bc
	T = bd
u:
	cI = m.G1
	if cI == 0 {
		goto v
	}
	aj = aL
w:
	cK = m.G1
	if aj != 0 {
		goto x
	}
	be = 1
y:
	if be != 0 {
		goto z
	}
	aO = T
A:
	cO = m.G1
	if cO == 0 {
		goto B
	}
	I = F
	h = aO
	J = aj
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	aP = G
	U = I
	ak = J
	A = E
E:
	cT = m.G1
	if cT == 0 {
		goto F
	}
	al = aP
G:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
	bl = ak
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	bm = al
K:
	V = bm
	am = bl
L:
	c1 = m.G1
	c2 = m.G1
	if c2 != 0 {
		goto M
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bn = base.B2i32(c3 == V)
N:
	if bn != 0 {
		goto O
	}
	bo = 1
P:
	if bo != 0 {
		goto Q
	}
	aQ = V
R:
	c7 = m.G1
	if c7 == 0 {
		goto S
	}
	aR = aQ
	an = U
	B = h
	ao = am
T:
	c9 = m.G1
	if c9 == 0 {
		goto U
	}
	ap = aR
V:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
	bt = an
X:
	df = m.G1
	if df == 0 {
		goto Y
	}
	bu = ap
Z:
	W = bu
	L = bt
aa:
	dh = m.G1
	if dh == 0 {
		goto ab
	}
	X = ao
ac:
	dj = m.G1
	if X != 0 {
		goto ad
	}
	bv = 1
ae:
	if bv != 0 {
		goto af
	}
	aS = W
ag:
	dn = m.G1
	if dn == 0 {
		goto ah
	}
	aq = aS
ai:
	dq = m.G1
	if dq == 0 {
		goto aj
	}
	ar = aq
	as = L
ak:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 6) != 0 {
		goto al
	}
	Y = as
am:
	du = m.G1
	if du == 0 {
		goto an
	}
	bx = d
	by = Y
ao:
	bz = bx
	bA = ar
	at = by
ap:
	dx = m.G1
	if dx == 0 {
		goto aq
	}
	C = bz
	aT = bA
	au = at
	v = B
	aU = X
	N = A
ar:
	dy = m.G1
	if dy == 0 {
		goto as
	}
	aV = aT
	av = au
	aw = aU
at:
	dB = m.G1
	if dB == 0 {
		goto au
	}
	ax = aV
av:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 7) != 0 {
		goto aw
	}
	bD = ax
ax:
	dH = m.G1
	if dH == 0 {
		goto ay
	}
	bE = av
az:
	ay = bD
	Z = bE
aA:
	dJ = m.G1
	if dJ == 0 {
		goto aB
	}
	aa = aw
aC:
	dL = m.G1
	if aa != 0 {
		goto aD
	}
	bF = 1
aE:
	if bF != 0 {
		goto aF
	}
	az = Z
aG:
	dP = m.G1
	if dP == 0 {
		goto aH
	}
	aA = C
	ab = ay
	ac = az
	aB = v
	aW = aa
	aC = N
aI:
	dQ = m.G1
	if dQ == 0 {
		goto aJ
	}
	bK = aW
aK:
	w = aA
	bL = ab
	bM = ac
	x = aB
	bN = bK
	ad = aC
aL:
	dR = m.G1
	if dR == 0 {
		goto aM
	}
	aX = bL
	aD = bM
	K = bN
aN:
	dT = m.G1
	if dT == 0 {
		goto aO
	}
	aE = aX
aP:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 9) != 0 {
		goto aQ
	}
	bQ = aD
aR:
	dZ = m.G1
	if dZ == 0 {
		goto aS
	}
	bR = aE
aT:
	ae = bR
	H = bQ
aU:
	d1 = m.G1
	d2 = m.G1
	if d2 != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	d3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bS = base.B2i32(d3 == ae)
aW:
	if bS != 0 {
		goto aX
	}
	bT = 1
aY:
	if bT != 0 {
		goto aZ
	}
	aY = ae
a0:
	d7 = m.G1
	if d7 == 0 {
		goto a1
	}
	aF = aY
a2:
	ea = m.G1
	if ea == 0 {
		goto a3
	}
	aG = aF
	aH = H
a4:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(g == 11) != 0 {
		goto a5
	}
	af = aH
a6:
	ee = m.G1
	if ee == 0 {
		goto a7
	}
	bV = w
	bW = af
a8:
	bX = bV
	bY = aG
	aI = bW
a9:
	eh = m.G1
	if eh == 0 {
		goto ba
	}
	O = bX
	t = bY
	f = aI
	P = x
	Q = K
	R = ad
d:
	ei = m.G1
	if ei == 0 {
		goto bb
	}
	aJ = O
bc:
	ek = m.G1
	if ek == 0 {
		goto bd
	}
	a0 = aJ
be:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(g == 12) != 0 {
		goto bf
	}
bg:
	S = a0
e:
	es = m.G1
	if es != 0 {
		goto bh
	}
	b7 = t
bi:
	q = b7
	r = f
b:
	et = m.G1
	if et == 0 {
		goto bj
	}
	b8 = r
bk:
	y = b8
c:
	ev = m.G1
	if ev == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 44
	cd = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(s)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(s)+40))
	co = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ag = ce
	d = co
	z = cf
	aK = cg
	a1 = ch
	a2 = ci
	a3 = cj
	a4 = ck
	aL = cl
	a5 = cm
	E = cn
	goto h
a:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = p
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = o
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 44
	m.StepsLeft = b
	return 0
i:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	g = cv
	goto j
k:
	cx = m.G0
	a6 = cx - 16
	m.G0 = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aM = base.B2i32(uint32(a7) < uint32(d))
	F = a7
	e = a6
	goto l
m:
	if aM != 0 {
		a8 = 1
		a9 = 8
		ba = *(*int32)(unsafe.Add(a, uint32(z+a9)))
		cz = *(*int32)(unsafe.Add(a, uint32(ba+a9)))
		aN = base.B2i32(cz != a8)
		ah = a8
		c = ba
		goto n
	}
	y = -104
	goto c
o:
	if aN != 0 {
		cC = *(*int32)(unsafe.Add(a, uint32(c+20)))
		ai = cC
		goto p
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = cB
	T = ah
	goto u
q:
	m.StepsLeft = b - 1
	cE = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, F, d, c)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		i = d
		j = ai
		k = F
		l = ah
		n = aL
		o = E
		p = 0
		goto a
	}
	bc = cE
	goto r
s:
	cH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bd = cH
	goto t
v:
	cJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aj = base.B2i32(T == cJ)
	goto w
x:
	be = cK
	goto y
z:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 1) != 0 {
		goto bm
	}
	bg = T
bn:
	aO = bg
	goto A
bm:
	m.StepsLeft = b - 1
	cM = Fn7102(m, F, d, c)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cN = m.G1
	if cN == bf {
		i = d
		j = G
		k = F
		l = T
		n = aj
		o = E
		p = bf
		goto a
	}
	bg = cM
	goto bn
B:
	bh = F + aO
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bh
	cP = *(*int32)(unsafe.Add(a, uint32(z+12)))
	I = cP
	h = bh
	J = G - 67
	goto C
D:
	switch J {
	case 0:
		C = d
		aT = G
		au = I
		v = h
		aU = J
		N = E
		goto ar
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		O = d
		t = G
		f = I
		P = h
		Q = J
		R = E
		goto d
	case 10:
	default:
		aA = d
		ab = G
		ac = I
		aB = h
		aW = J
		aC = E
		goto aI
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(I+5))))
	if cR&16 == 0 {
		O = d
		t = G
		f = I
		P = h
		Q = J
		R = E
		goto d
	}
	bi = -105
	if uint32(d) <= uint32(h) {
		y = bi
		goto c
	}
	bj = c + 8
	cS = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = 1
	aP = bk
	U = bi
	ak = base.B2i32(cS != bk)
	A = bj
	goto E
F:
	if ak != 0 {
		cV = *(*int32)(unsafe.Add(a, uint32(c+20)))
		al = cV
		goto G
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	V = aP
	am = cU
	goto L
H:
	m.StepsLeft = b - 1
	cX = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, h, d, c)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		i = d
		j = al
		k = U
		l = h
		n = ak
		o = A
		p = 2
		goto a
	}
	bl = cX
	goto I
J:
	c0 = *(*int32)(unsafe.Add(a, uint32(A)))
	bm = c0
	goto K
M:
	bn = A
	goto N
O:
	bo = c1
	goto P
Q:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 3) != 0 {
		goto bo
	}
	bp = V
bp:
	aQ = bp
	goto R
bo:
	m.StepsLeft = b - 1
	c5 = Fn7102(m, h, d, c)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		i = d
		j = V
		k = U
		l = h
		n = am
		o = A
		p = 3
		goto a
	}
	bp = c5
	goto bp
S:
	if am != 45 {
		goto bq
	}
	bq = aQ + h
	if uint32(d) <= uint32(bq) {
		y = U
		goto c
	}
	br = c + 8
	c8 = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = 1
	aR = bs
	an = base.B2i32(c8 != bs)
	B = bq
	ao = br
	goto T
bq:
	y = -108
	goto c
U:
	if an != 0 {
		db = *(*int32)(unsafe.Add(a, uint32(c+20)))
		ap = db
		goto V
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	W = aR
	L = da
	goto aa
W:
	m.StepsLeft = b - 1
	dd = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, B, d, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		i = d
		j = ap
		k = an
		l = B
		n = ao
		o = A
		p = 4
		goto a
	}
	bt = dd
	goto X
Y:
	dg = *(*int32)(unsafe.Add(a, uint32(ao)))
	bu = dg
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	di = *(*int32)(unsafe.Add(a, uint32(c+12)))
	X = base.B2i32(di == W)
	goto ac
ad:
	bv = dj
	goto ae
af:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 5) != 0 {
		goto br
	}
	bw = W
bs:
	aS = bw
	goto ag
br:
	m.StepsLeft = b - 1
	dl = Fn7102(m, B, d, c)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = d
		j = W
		k = L
		l = B
		n = X
		o = A
		p = 5
		goto a
	}
	bw = dl
	goto bs
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aS + B
	do = *(*int32)(unsafe.Add(a, uint32(z+12)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+16)))
	aq = base.B2i32(L != dp)
	goto ai
aj:
	if aq != 0 {
		bz = d
		bA = aq
		at = L
		goto ap
	}
	ar = e + 8
	as = e + 12
	goto ak
al:
	m.StepsLeft = b - 1
	ds = Fn7177(m, ar, d, z, as)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		i = d
		j = ar
		k = as
		l = B
		n = X
		o = A
		p = 6
		goto a
	}
	Y = ds
	goto am
an:
	dv = base.B2i32(Y < 0)
	if Y < 0 {
		y = Y
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = dv
	by = dw
	goto ao
aq:
	q = at&127 | 128
	r = at
	goto b
as:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(au+5))))
	if dz&8 == 0 {
		O = C
		t = aT
		f = au
		P = v
		Q = aU
		R = N
		goto d
	}
	if !(uint32(C) <= uint32(v)) {
		bB = 1
		bC = c + 8
		dA = *(*int32)(unsafe.Add(a, uint32(bC)))
		aV = base.B2i32(dA != bB)
		av = bB
		aw = bC
		goto at
	}
	y = -106
	goto c
au:
	if aV != 0 {
		dD = *(*int32)(unsafe.Add(a, uint32(c+20)))
		ax = dD
		goto av
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ay = dC
	Z = av
	goto aA
aw:
	m.StepsLeft = b - 1
	dF = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, v, C, c)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		i = C
		j = ax
		k = av
		l = v
		n = aw
		o = N
		p = 7
		goto a
	}
	bD = dF
	goto ax
ay:
	dI = *(*int32)(unsafe.Add(a, uint32(aw)))
	bE = dI
	goto az
aB:
	dK = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aa = base.B2i32(Z == dK)
	goto aC
aD:
	bF = dL
	goto aE
aF:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 8) != 0 {
		goto bt
	}
	bG = Z
bu:
	az = bG
	goto aG
bt:
	m.StepsLeft = b - 1
	dN = Fn7102(m, v, C, c)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		i = C
		j = ay
		k = Z
		l = v
		n = aa
		o = N
		p = 8
		goto a
	}
	bG = dN
	goto bu
aH:
	bH = base.B2i32(ay != 45)
	if bH != 0 {
		y = -109
		goto c
	}
	w = C
	bL = bH
	bM = az
	x = az + v
	bN = aa
	ad = N
	goto aL
aJ:
	if ab != 99 {
		O = aA
		t = ab
		f = ac
		P = aB
		Q = aW
		R = aC
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	bJ = base.B2i32(bI&8 == 0)
	if bI&8 == 0 {
		O = aA
		t = ab
		f = ac
		P = aB
		Q = bJ
		R = aC
		goto d
	}
	bK = bJ
	goto aK
aM:
	if !(uint32(w) <= uint32(x)) {
		bO = c + 8
		dS = *(*int32)(unsafe.Add(a, uint32(bO)))
		bP = 1
		aX = bP
		aD = base.B2i32(dS != bP)
		K = bO
		goto aN
	}
	y = -106
	goto c
aO:
	if aD != 0 {
		dV = *(*int32)(unsafe.Add(a, uint32(c+20)))
		aE = dV
		goto aP
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ae = aX
	H = dU
	goto aU
aQ:
	m.StepsLeft = b - 1
	dX = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, x, w, c)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		i = w
		j = aE
		k = aD
		l = x
		n = K
		o = ad
		p = 9
		goto a
	}
	bQ = dX
	goto aR
aS:
	d0 = *(*int32)(unsafe.Add(a, uint32(K)))
	bR = d0
	goto aT
aV:
	bS = K
	goto aW
aX:
	bT = d1
	goto aY
aZ:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 10) != 0 {
		goto bv
	}
	bU = ae
bw:
	aY = bU
	goto a0
bv:
	m.StepsLeft = b - 1
	d5 = Fn7102(m, x, w, c)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = w
		j = ae
		k = H
		l = x
		n = K
		o = ad
		p = 10
		goto a
	}
	bU = d5
	goto bw
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aY + x
	if H != 63 {
		d8 = *(*int32)(unsafe.Add(a, uint32(z+12)))
		d9 = *(*int32)(unsafe.Add(a, uint32(d8+16)))
		aF = base.B2i32(H != d9)
		goto a2
	}
	q = 127
	r = H
	goto b
a3:
	if aF != 0 {
		bX = w
		bY = aF
		aI = H
		goto a9
	}
	aG = e + 8
	aH = e + 12
	goto a4
a5:
	m.StepsLeft = b - 1
	ec = Fn7177(m, aG, w, z, aH)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		i = w
		j = aG
		k = aH
		l = x
		n = K
		o = ad
		p = 11
		goto a
	}
	af = ec
	goto a6
a7:
	ef = base.B2i32(af < 0)
	if af < 0 {
		y = af
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bV = ef
	bW = eg
	goto a8
ba:
	q = aI & 159
	r = aI
	goto b
bb:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	aJ = base.B2i32(ej&4 == 0)
	goto bc
bd:
	if aJ != 0 {
		S = aJ
		goto e
	}
	switch t - 97 {
	case 0:
		goto bx
	case 1:
		goto by
	default:
	case 4:
		goto bz
	case 5:
		goto bA
	case 13:
		q = 10
		r = f
		goto b
	case 17:
		goto bB
	case 19:
		goto bC
	case 21:
		goto bD
	}
	em = base.B2i32(uint32(t&-33-91) < 4294967270)
	if uint32(t&-33-91) < 4294967270 {
		S = em
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[53]))
	en = base.B2i32(b0 == 3999)
	if b0 == 3999 {
		S = en
		goto e
	}
	eo = m.G0
	b1 = *(*int32)(unsafe.Add(a, _consts[45]))
	if b1 != 0 {
		aZ = b1
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(eo-16)+12)) = b2
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(b2+28)))
	if b4 == b3 {
		aZ = b3
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	aZ = ep
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(aZ+312)))
	b6 = base.B2i32(b5&-3 == 0)
	if b5&-3 == 0 {
		S = b6
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	a0 = b6
	goto be
bD:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	el = base.B2i32(bZ&32 == 0)
	if bZ&32 == 0 {
		S = el
		goto e
	}
	q = 11
	r = f
	goto b
bz:
	q = 27
	r = f
	goto b
by:
	q = 8
	r = f
	goto b
bx:
	q = 7
	r = f
	goto b
bA:
	q = 12
	r = f
	goto b
bB:
	q = 13
	r = f
	goto b
bC:
	q = 9
	r = f
	goto b
bf:
	m.StepsLeft = b - 1
	Fn7175(m, z, 16899361, e)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		i = a0
		j = t
		k = f
		l = P
		n = Q
		o = R
		p = 12
		goto a
	}
	goto bg
bh:
	b7 = S
	goto bi
bj:
	eu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(ag))) = eu
	*(*int32)(unsafe.Add(a, uint32(aK))) = q
	b8 = 0
	goto bk
bl:
	m.G0 = e + 16
	m.StepsLeft = b
	return y
}
func Fn7195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dX, dY, dZ, d0, d1, d, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, g, y, s, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, ej, ek, el, em, en, eo, ep int32
	var P, eq, er, z, cy, es, cz, cA, cB, et, bh, ah, ai, aj, eu, ak int32
	var ev, ew, ex, ey, ez, eA, eB, cC, Q, cD, al, am, an, eC, ao, eD int32
	var eE, eF, eG, eH, eI, eJ, cE, bi, cF, eK, eL, ap, aq, cG, cH, eM int32
	var ar, eN, eO, cI, cJ, eP, eQ, eR, cK, cL, cM, eS, cN, cO, cP, bj int32
	var eT, eU, bk, as, R, S, eV, eW, eX, eY, bl, cQ, cR, cS, bm, at int32
	var cT, eZ, au, e0, cU, e1, e2, bn, e3, e4, bo, e5, e6, bp, cV, cW int32
	var cX, e7, bq, T, A, B, C, c, o, D, E, t, U, h, k, l int32
	var F, e8, av, e9, fa, cY, cZ, fb, br, aw, c0, bs, fc, c1, c2, V int32
	var ax, c3, W, ay, c4, bt, bu, bv, bw, bx, X, by, fd, az, fe, c5 int32
	var ff, fg, c6, c7, u, p, Y, v, c8, c9, bz, fh, aA, fi, da, Z int32
	var aa, aB, fj, db, dc, aC, aD, aE, fk, dd, de, fl, fm, aF, fn, df int32
	var bA, bB, bC, fo, dg, bD, dh, di, bE, aG, aH, aI, aJ, aK, aL, fp int32
	var aM, dj, dk, dl, fq, bF, ab, G, aN, H, w, aO, q, i, j, n int32
	var r, fr, aP, fs, ft, dm, fu, I, fv, bG, J, fw, bH, aQ, fx, dn int32
	var fy, do, dp, dq, dr, ds, K, aR, L, ac, dt, du, dv, fz, fA, fB int32
	var dw, ad, x, aS, fC, aT, fD, dx, fE, fF, aU, fG, dy, dz, aV, fH int32
	var bI, dA, dB, dC, bJ, bK, bL, bM, bN, fI, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, fJ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var aW, b9, ca, fK, dD, fL, dE, dF, dG, dH, dI, cb, cc, dJ, dK, cd int32
	var dL, dM, dN, dO, dP, fM, ce, fN, dQ, fO, fP, dR, cf, ae, fQ, fR int32
	var fS, aX, aY, aZ, a0, a1, fT, dS, cg, af, dT, dU, fU, ch, fV, ci int32
	var ag, a2, a3, fW, fX, dV, cj, dW, fY, fZ, N, O, f0, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, f1, f2, f3, f4, f5, f6 int32
	var e, f7, f8, f9 int32
	f = 0
	dX = m.G1
	if dX == 2 {
		goto j
	}
	g = l0
	y = l1
	s = l2
	ck = f
	cl = f
	cm = f
	cn = f
	co = f
	cp = f
	cq = f
	cr = f
	cs = f
	ct = f
	cu = f
	cv = f
	cw = f
	cx = f
k:
	ej = m.G1
	if ej == 2 {
		goto l
	}
	P = f
m:
	eq = m.G1
	if eq == 0 {
		goto n
	}
	bq = y
	T = ck
	A = cl
	B = cm
	C = cn
	c = co
	o = cp
	D = cq
	E = cr
	t = cs
	U = ct
	h = cu
	k = cv
	l = cw
	F = cx
o:
	e8 = m.G1
	if e8 == 0 {
		goto p
	}
	av = bq
q:
	e9 = m.G1
	if e9 == 0 {
		goto r
	}
	c1 = av
	c2 = T
	V = o
	ax = E
	c3 = t
	W = U
	ay = l
s:
	c4 = c1
	bt = c2
	bu = A
	bv = B
	bw = C
	bx = D
	X = c3
	by = F
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = m.G1
	if fd != 0 {
		goto u
	}
	az = base.B2i32(V == 0)
v:
	fe = m.G1
	if fe == 0 {
		goto w
	}
	c6 = az
	c7 = bt
	u = bu
	p = bw
x:
	Y = c6
	v = c7
	c8 = bv
	c9 = bx
	bz = by
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = m.G1
	if fh == 0 {
		goto z
	}
	Z = c8
	aa = c9
	aB = bz
A:
	fj = m.G1
	if fj == 0 {
		goto B
	}
	aC = Z
	aD = aa
	aE = aB
C:
	fk = m.G1
	dd = 0
	if base.B2i32(fk == dd)|base.B2i32(P == dd) != 0 {
		goto D
	}
	aF = aC
E:
	fn = m.G1
	if aF != 0 {
		goto F
	}
	df = 1
G:
	if df == 0 {
		dS = g
		cg = aF
		af = c
		dT = h
		dU = k
		goto H
	}
	bA = aF
	bB = aD
	bC = aE
I:
	fo = m.G1
	if fo == 0 {
		goto J
	}
	dh = Y
	di = v
K:
	bE = dh
	aG = di
	aH = u
	aI = bA
	aJ = p
	aK = bB
	aL = bC
c:
	fp = m.G1
	if fp == 0 {
		goto L
	}
	dk = bE
	dl = X
M:
	fq = m.G1
	if fq == 0 {
		ci = g
		ag = c
		a2 = h
		a3 = k
		goto d
	}
	bF = dk
	ab = aG
	G = aH
	aN = aI
	H = aJ
	w = V
	aO = aK
	q = ax
	i = dl
	j = W
	n = ay
	r = aL
e:
	fr = m.G1
	if fr != 0 {
		goto N
	}
	aP = c + 92
O:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(P == 1) != 0 {
		goto P
	}
	I = aN
Q:
	fv = m.G1
	if fv == 0 {
		goto R
	}
	dp = aP
	dq = ab
	dr = G
	ds = I
	K = aO
S:
	aR = dp
	L = dq
	ac = dr
	dt = ds
	du = H
	dv = w
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = m.G1
	if fz == 0 {
		goto U
	}
	ad = dt
	x = du
	aS = dv
V:
	fC = m.G1
	if fC == 0 {
		goto W
	}
	aT = aS
X:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(P == 2) != 0 {
		goto Y
	}
	aU = ad
Z:
	fG = m.G1
	if aU != 0 {
		goto aa
	}
	dy = 1
ab:
	if dy == 0 {
		cf = aU
		ae = K
		goto f
	}
	dz = aU
	aV = aT
ac:
	fH = m.G1
	if fH == 0 {
		goto ad
	}
	bK = aR
	bL = L
	bM = ac
	bN = dz
ae:
	fI = m.G1
	if fI == 0 {
		dH = bK
		dI = bL
		cb = bM
		cc = bN
		dJ = x
		dK = aV
		cd = K
		dL = q
		dM = i
		dN = j
		dO = n
		dP = r
		goto af
	}
	bO = bK
	bP = bL
	bQ = bM
	bR = bN
	bS = x
	bT = aV
	bU = K
	bV = q
	bW = i
	bX = j
	bY = n
	bZ = r
g:
	fJ = m.G1
	if fJ == 0 {
		goto ag
	}
	b0 = bO
	b1 = bP
	b2 = bQ
	b3 = bR
	b4 = bS
	b5 = bT
	b6 = bU
	b7 = bV
	b8 = bW
	aW = bX
	b9 = bY
	ca = bZ
h:
	fK = m.G1
	if fK == 0 {
		goto ah
	}
	dF = b0
	dG = b2
ai:
	dH = dF
	dI = b1
	cb = dG
	cc = b3
	dJ = b4
	dK = b5
	cd = b6
	dL = b7
	dM = b8
	dN = aW
	dO = b9
	dP = ca
af:
	fM = m.G1
	if fM != 0 {
		goto aj
	}
	ce = c + 12
ak:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(P == 3) != 0 {
		goto al
	}
	dR = cc
am:
	cf = dR
	ae = cd
f:
	fQ = m.G1
	if fQ == 0 {
		goto an
	}
ao:
	aX = g
	aY = cf
	aZ = c
	a0 = h
	a1 = k
i:
	fT = m.G1
	if fT|aY == 0 {
		ci = aX
		ag = aZ
		a2 = a0
		a3 = a1
		goto d
	}
	dS = aX
	cg = aY
	af = aZ
	dT = a0
	dU = a1
H:
	fU = m.G1
	if fU == 0 {
		goto ap
	}
	ci = dS
	ag = af
	a2 = dT
	a3 = dU
d:
	fW = m.G1
	if fW == 0 {
		goto aq
	}
ar:
	dV = ag
	cj = a2
	dW = a3
as:
	fY = m.G1
	if fY == 0 {
		goto at
	}
au:
	N = dV
	O = dW
a:
	f0 = m.G1
	if f0 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 68
	d1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ee = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+56))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+60))
	eh = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = d2
	y = ei
	s = d3
	ck = d4
	cl = d5
	cm = d7
	cn = d6
	co = d8
	cp = d9
	cq = ea
	cr = eb
	cs = ec
	ct = ed
	cu = ee
	cv = ef
	cw = eg
	cx = eh
	goto k
b:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = bg
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a8
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a7
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ba
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bb
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bc
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bd
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = be
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bf
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 68
	m.StepsLeft = b
	return 0
l:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	P = ep
	goto m
n:
	er = m.G0
	z = er - 96
	m.G0 = z
	cy = 4
	es = *(*int32)(unsafe.Add(a, uint32(y+cy)))
	cz = 1
	cA = es & cz
	cB = g + 8
	et = *(*int32)(unsafe.Add(a, uint32(g+cy)))
	bh = et & cz
	if bh != 0 {
		goto aw
	}
	Q = cB
ax:
	cD = 40
	if cA != 0 {
		goto ay
	}
	bi = y + 8
az:
	cF = *(*int32)(unsafe.Add(a, uint32(s+8)))
	eK = *(*int32)(unsafe.Add(a, uint32(y+cD)))
	eL = *(*int32)(unsafe.Add(a, uint32(g+cD)))
	ap = -32
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = ap + Q
	cG = 32
	cH = aq + cG
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	ar = ap + bi
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ar+cG))))
	eO = eN | eM
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(eO)
	cI = 33
	cJ = aq + cI
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar+cI))))
	eR = eP | eQ
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(eR)
	cK = 34
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ar+cK))))
	cM = aq + cK
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	cN = cL | eS
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(cN)
	cO = 35
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ar+cO))))
	bj = aq + cO
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	eU = cP | eT
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(eU)
	bk = ap + 4
	if bk != 0 {
		ap = bk
		goto aA
	}
	if Q != cB {
		goto aB
	}
	cQ = bk
	cR = cP
	cS = bj
aC:
	if bh != 0 {
		goto aD
	}
	cV = cQ
	cW = cR
	cX = cS
aE:
	e7 = *(*int32)(unsafe.Add(a, uint32(cF+8)))
	bq = base.B2i32(e7 == 1)
	T = cV
	A = cW
	B = Q
	C = cX
	c = z
	o = cA
	D = bi
	E = cN
	t = bh
	U = cF
	h = eL
	k = 0
	l = eK
	F = cL
	goto o
aw:
	ah = -32
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = z + 48 + ah
	aj = g + ah
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aj+40))))
	ak = -1
	ev = eu ^ ak
	*(*uint8)(unsafe.Add(a, uint32(ai+32))) = uint8(ev)
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aj+41))))
	ex = ew ^ ak
	*(*uint8)(unsafe.Add(a, uint32(ai+33))) = uint8(ex)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aj+42))))
	ez = ey ^ ak
	*(*uint8)(unsafe.Add(a, uint32(ai+34))) = uint8(ez)
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aj+43))))
	eB = eA ^ ak
	*(*uint8)(unsafe.Add(a, uint32(ai+35))) = uint8(eB)
	cC = ah + 4
	if cC != 0 {
		ah = cC
		goto aF
	}
	Q = z + 48
	goto ax
ay:
	al = -32
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = z + 16 + al
	an = y + al
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(an+40))))
	ao = -1
	eD = eC ^ ao
	*(*uint8)(unsafe.Add(a, uint32(am+32))) = uint8(eD)
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(an+41))))
	eF = eE ^ ao
	*(*uint8)(unsafe.Add(a, uint32(am+33))) = uint8(eF)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(an+42))))
	eH = eG ^ ao
	*(*uint8)(unsafe.Add(a, uint32(am+34))) = uint8(eH)
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(an+43))))
	eJ = eI ^ ao
	*(*uint8)(unsafe.Add(a, uint32(am+35))) = uint8(eJ)
	cE = al + 4
	if cE != 0 {
		al = cE
		goto aG
	}
	bi = z + 16
	goto az
aB:
	as = -32
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = g + as
	S = as + Q
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(S+32))))
	*(*uint8)(unsafe.Add(a, uint32(R+40))) = uint8(eV)
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(S+33))))
	*(*uint8)(unsafe.Add(a, uint32(R+41))) = uint8(eW)
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(S+34))))
	*(*uint8)(unsafe.Add(a, uint32(R+42))) = uint8(eX)
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(S+35))))
	*(*uint8)(unsafe.Add(a, uint32(R+43))) = uint8(eY)
	bl = as + 4
	if bl != 0 {
		as = bl
		goto aH
	}
	cQ = bl
	cR = S
	cS = R
	goto aC
aD:
	bm = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = g + bm
	cT = at + 8
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	au = -1
	e0 = eZ ^ au
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(e0)
	cU = at + 9
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	e2 = e1 ^ au
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(e2)
	bn = at + 10
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	e4 = e3 ^ au
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(e4)
	bo = at + 11
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	e6 = e5 ^ au
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(e6)
	bp = bm + 4
	if bp != 32 {
		bm = bp
		goto aI
	}
	cV = bo
	cW = bn
	cX = bp
	goto aE
p:
	if bq != 0 {
		N = c
		O = k
		goto a
	}
	av = base.B2i32(t == 0)
	goto q
r:
	if av != 0 {
		bF = av
		ab = T
		G = A
		aN = B
		H = C
		w = o
		aO = D
		q = E
		i = t
		j = U
		n = l
		r = F
		goto e
	}
	fa = base.B2i32(o == 0)
	if o == 0 {
		bF = fa
		ab = T
		G = A
		aN = B
		H = C
		w = o
		aO = D
		q = E
		i = t
		j = U
		n = l
		r = F
		goto e
	}
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cY
	if h == cY {
		goto aJ
	}
	fb = base.B2i32(l == 0)
	if l == 0 {
		bO = fb
		bP = T
		bQ = A
		bR = B
		bS = C
		bT = o
		bU = D
		bV = E
		bW = t
		bX = U
		bY = l
		bZ = F
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(br)))
	c0 = base.B2i32(aw == 0)
	if aw == 0 {
		bO = c0
		bP = br
		bQ = A
		bR = B
		bS = C
		bT = o
		bU = D
		bV = E
		bW = t
		bX = aw
		bY = l
		bZ = F
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	fc = *(*int32)(unsafe.Add(a, uint32(bs)))
	c1 = c0
	c2 = bs
	V = fc
	ax = br + 4
	c3 = 0
	W = aw
	ay = bs + 8
	goto s
aJ:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(g+40))) = cZ
	N = c
	O = cZ
	goto a
u:
	az = c4
	goto v
w:
	if az != 0 {
		bE = az
		aG = bt
		aH = bu
		aI = bv
		aJ = bw
		aK = bx
		aL = by
		goto c
	}
	c5 = ax + X<<3
	ff = *(*int32)(unsafe.Add(a, uint32(c5)))
	fg = *(*int32)(unsafe.Add(a, uint32(c5+4)))
	c6 = V
	c7 = ay
	u = ff
	p = fg
	goto x
z:
	aA = *(*int32)(unsafe.Add(a, uint32(v-4)))
	fi = base.B2i32(uint32(p) < uint32(aA))
	if uint32(p) < uint32(aA) {
		bE = Y
		aG = v
		aH = u
		aI = aA
		aJ = p
		aK = fi
		aL = bz
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = aA
	aa = da
	aB = base.B2i32(uint32(da) < uint32(u))
	goto A
B:
	if aB != 0 {
		bA = Z
		bB = aa
		bC = aB
		goto I
	}
	if uint32(p) < uint32(aa) {
		goto aK
	}
	db = aa
aL:
	if uint32(Z) < uint32(u) {
		goto aM
	}
	dc = Z
aN:
	aC = dc
	aD = db
	aE = c + 92
	goto C
aK:
	db = p
	goto aL
aM:
	dc = u
	goto aN
D:
	de = 1
	m.StepsLeft = b - 1
	fl = Fn7187(m, aE, s, aC, aD, de)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == de {
		a4 = Y
		a5 = v
		a6 = u
		a7 = aC
		a8 = p
		a9 = V
		ba = aD
		bb = ax
		bc = X
		bd = W
		be = ay
		bf = aE
		bg = 0
		goto b
	}
	aF = fl
	goto E
F:
	df = fn
	goto G
J:
	dg = v + 8
	bD = Y - 1
	if bD != 0 {
		Y = bD
		v = dg
		c8 = bA
		c9 = bB
		bz = bC
		goto y
	}
	dh = bD
	di = dg
	goto K
L:
	aM = X + 1
	dj = base.B2i32(W != aM)
	if W != aM {
		c4 = dj
		bt = aG
		bu = aH
		bv = aI
		bw = aJ
		bx = aK
		X = aM
		by = aL
		goto t
	}
	dk = dj
	dl = aM
	goto M
N:
	aP = bF
	goto O
P:
	m.StepsLeft = b - 1
	ft = Fn7199(m, j, h, i, n, w, aP, s)
	a = m.M
	b = m.StepsLeft
	dm = 1
	fu = m.G1
	if fu == dm {
		a4 = aP
		a5 = ab
		a6 = G
		a7 = aN
		a8 = H
		a9 = w
		ba = aO
		bb = q
		bc = i
		bd = j
		be = n
		bf = r
		bg = dm
		goto b
	}
	I = ft
	goto Q
R:
	if i == 0 {
		aX = g
		aY = I
		aZ = c
		a0 = h
		a1 = k
		goto i
	}
	if I != 0 {
		aX = g
		aY = I
		aZ = c
		a0 = h
		a1 = k
		goto i
	}
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bG
	J = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fw = base.B2i32(J == bG)
	if J == bG {
		b0 = fw
		b1 = ab
		b2 = G
		b3 = I
		b4 = H
		b5 = w
		b6 = J
		b7 = q
		b8 = i
		aW = j
		b9 = n
		ca = r
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	aQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	fx = base.B2i32(aQ <= 0)
	if aQ <= 0 {
		b0 = aQ
		b1 = bH
		b2 = G
		b3 = fx
		b4 = H
		b5 = w
		b6 = J
		b7 = q
		b8 = i
		aW = j
		b9 = n
		ca = r
		goto h
	}
	dn = *(*int32)(unsafe.Add(a, uint32(j+12)))
	fy = base.B2i32(1 < dn)
	if 1 < dn {
		goto aO
	}
	do = 128
aP:
	dp = aQ
	dq = bH + 8
	dr = do
	ds = fy
	K = J
	goto S
aO:
	do = 0
	goto aP
U:
	fA = *(*int32)(unsafe.Add(a, uint32(L)))
	fB = *(*int32)(unsafe.Add(a, uint32(L-4)))
	dw = fB - 1
	ad = dw
	x = fA
	aS = base.B2i32(uint32(dw) < uint32(ac))
	goto V
W:
	if aS != 0 {
		dz = ad
		aV = aS
		goto ac
	}
	aT = c + 12
	goto X
Y:
	dx = 1
	m.StepsLeft = b - 1
	fE = Fn7187(m, aT, s, ac, ad, dx)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == dx {
		a4 = aR
		a5 = L
		a6 = ac
		a7 = ad
		a8 = x
		a9 = aT
		ba = K
		bb = q
		bc = i
		bd = j
		be = n
		bf = r
		bg = 2
		goto b
	}
	aU = fE
	goto Z
aa:
	dy = fG
	goto ab
ad:
	bI = base.B2i32(x != -1)
	if bI == 0 {
		goto aQ
	}
	dA = L + 8
	dB = 1
	dC = x + dB
	bJ = aR - dB
	if bJ != 0 {
		aR = bJ
		L = dA
		ac = dC
		dt = bI
		du = x
		dv = aV
		goto T
	}
	bK = bJ
	bL = dA
	bM = dC
	bN = bI
	goto ae
aQ:
	cf = 0
	ae = K
	goto f
ag:
	*(*int32)(unsafe.Add(a, uint32(g+40))) = 0
	dV = c
	cj = h
	dW = k
	goto as
ah:
	dD = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	fL = base.B2i32(1 < dD)
	if 1 < dD {
		goto aR
	}
	dE = 128
aS:
	dF = fL
	dG = dE
	goto ai
aR:
	dE = 0
	goto aS
aj:
	ce = dH
	goto ak
al:
	dQ = 1
	m.StepsLeft = b - 1
	fO = Fn7187(m, ce, s, cb, -1, dQ)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == dQ {
		a4 = ce
		a5 = dI
		a6 = cb
		a7 = cc
		a8 = dJ
		a9 = dK
		ba = cd
		bb = dL
		bc = dM
		bd = dN
		be = dO
		bf = dP
		bg = 3
		goto b
	}
	dR = fO
	goto am
an:
	if ae != 0 {
		goto aT
	}
aU:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = fS
	goto ao
aT:
	fR = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	Fn9849(m, fR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, ae)
	a = m.M
	b = m.StepsLeft
	goto aU
ap:
	ch = *(*int32)(unsafe.Add(a, uint32(af)+92))
	if ch != 0 {
		fV = *(*int32)(unsafe.Add(a, uint32(ch)))
		m.StepsLeft = b - 1
		Fn9849(m, fV)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn9849(m, ch)
		a = m.M
		b = m.StepsLeft
		N = af
		O = cg
		goto a
	}
	N = af
	O = cg
	goto a
aq:
	fX = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	*(*int32)(unsafe.Add(a, uint32(ci+40))) = fX
	if a2 == 0 {
		N = ag
		O = a3
		goto a
	}
	goto ar
at:
	fZ = *(*int32)(unsafe.Add(a, uint32(cj)))
	m.StepsLeft = b - 1
	Fn9849(m, fZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, cj)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.G0 = N + 96
	m.StepsLeft = b
	return O
}
func Fn7321(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, fJ, fK, fL, fM, fN, B, fO, fP, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, fY, e, c, dn, bV, ac, bW, P, Q, do, bX, h, fZ, f0, f1 int32
	var f2, f3, f4, f5, g, f6, f7, dp, dq, ar, be, f8, dr, bY, f9, ds int32
	var dt, bf, f, ga, du, bZ, gb, gc, gd, ge, gf, as, gg, gh, gi, gj int32
	var gk, b0, b1, bg, dv, dw, gl, gm, gn, gp, gq, gr, gs, dx, gt, gu int32
	var b2, dy, gv, gw, gx, b3, b4, gy, dz, gz, gA, dA, gB, gC, gD, gE int32
	var gF, gG, gH, at, gI, gJ, gK, dB, gL, d, gM, b5, gN, dC, gO, dD int32
	var b6, R, w, gP, gQ, dE, gR, dF, gS, ad, gT, b7, dG, dH, bh, b8 int32
	var au, bi, gU, av, dI, b9, ca, cb, gV, gW, gX, dJ, bj, gY, cc, dK int32
	var gZ, dL, g0, aw, S, bk, g1, dM, g2, ax, g3, g4, g5, g6, g7, bl int32
	var g8, g9, ha, hb, y, dN, ay, bm, hc, hd, he, hf, hg, hh, hi, az int32
	var hj, ae, hk, cd, dO, dP, dQ, bn, af, ag, hl, ce, dR, hm, dS, hn int32
	var ho, hp, dT, hq, dU, hr, aA, hs, ht, hu, dV, hv, hw, aB, aC, aD int32
	var hx, hy, hz, dW, dX, dY, hA, hB, cf, hC, hD, hE, bo, bp, bq, br int32
	var bs, hF, hG, hH, hI, hJ, hK, bt, hL, hM, hN, dZ, hO, d0, hP, hQ int32
	var d1, cg, bu, hR, d2, d3, ch, T, U, hS, aE, d4, ci, cj, ck, hT int32
	var hU, hV, aF, aG, hW, hX, aH, hY, d5, d6, cl, z, G, H, hZ, aI int32
	var d7, cm, cn, co, h0, h1, h2, d8, V, h3, h4, d9, h5, bv, v, h6 int32
	var h7, h8, cp, h9, W, ia, ib, ea, eb, cq, bw, bx, ic, aJ, ec, cr int32
	var cs, ct, id, ie, ig, ed, ee, ih, ef, eg, ii, cu, ij, ik, cv, X int32
	var Y, Z, il, cw, im, in, io, ip, iq, cx, ir, is, it, E, cy, eh int32
	var iu, iv, iw, ix, iy, iz, iA, ei, iB, iC, ej, ah, iD, ek, el, iE int32
	var iF, I, iG, iH, iI, cz, em, cA, en, eo, ep, eq, er, ai, es, et int32
	var eu, ev, iJ, iK, iL, iM, iN, iO, cB, iP, iQ, iR, ew, iS, A, iT int32
	var iU, iV, iW, iX, ex, cC, cD, cE, iY, cF, ey, cG, ez, iZ, by, i0 int32
	var cH, i1, i2, eA, i3, eB, i4, aa, bz, bA, bB, bC, aK, i5, i6, i7 int32
	var cI, bD, aj, K, L, N, O, i8, cJ, i9, ja, jb, jc, jd, cK, je int32
	var jf, jg, F, cL, eC, jh, ji, jj, jk, jl, jm, jn, eD, jo, jp, eE int32
	var ak, jq, eF, eG, jr, js, J, jt, ju, jv, cM, eH, cN, eI, eJ, eK int32
	var eL, eM, al, eN, eO, eP, eQ, jw, jx, jy, jz, jA, jB, cO, jC, jD int32
	var jE, eR, jF, x, jG, jH, jI, jJ, eS, cP, jK, cQ, eT, cR, eU, jL int32
	var bE, jM, cS, jN, jO, eV, jP, eW, jQ, am, jR, bF, jS, cT, jT, jU int32
	var jV, jW, jX, bG, jY, jZ, j0, j1, cU, bH, eX, eY, j2, j3, j4, j5 int32
	var j6, j7, j8, eZ, j9, ka, cV, e0, cW, cX, kb, e1, e2, kc, kd, e3 int32
	var ke, kf, kg, kh, ki, kj, kk, bI, kl, km, kn, e4, ko, cY, kp, aL int32
	var kq, kr, bJ, ks, cZ, kt, ku, kv, kw, kx, bK, ky, kz, kA, kB, c0 int32
	var bL, e5, e6, kC, kD, kE, kF, kG, kH, kI, e7, kJ, kK, c1, e8, c2 int32
	var c3, kL, e9, fa, kM, kN, fb, kO, kP, kQ, kR, kS, kT, kU, bM, kV int32
	var kW, kX, fc, kY, bN, kZ, c4, bO, k0, bP, k1, k2, k3, k4, k5, an int32
	var k6, k7, k8, k9, la, lb, c5, bQ, c6, aM, c7, fd, lc, ld, le, lf int32
	var lg, lh, li, c8, lj, lk, ab, c9, bR, da, aN, ll, fe, db, lm, ff int32
	var fg, ln, lo, dc, lp, fh, dd, de, lq, lr, fi, ls, fj, lt, fk, fl int32
	var fm, fn, lu, lv, lw, lx, ly, lz, ao, lA, lB, lC, fo, lD, fp, fq int32
	var fr, fs, ft, fu, fv, fw, lE, ap, aO, aP, aQ, aR, aS, aT, aU, lF int32
	var lG, lH, bS, df, dg, dh, di, dj, dk, dl, lI, lJ, lK, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, lL, lM, lN, a3, aq, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, lO, lP, lQ, fx, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, fI, lR, lS, dm, lT, lU, lV, i, j, k, l, n, o, p int32
	var q, r, s, t, u, lW, lX, lY, lZ, l2, l3, C, l4, l5, l6 int32
	var bT, bU int64
	_ = hu
	D = 0
	fJ = m.G1
	if fJ == 2 {
		goto v
	}
	e = l0
	c = l1
	dn = D
	bV = D
	ac = D
	bW = D
	P = D
	Q = D
	do = D
	bX = D
	h = D
w:
	fZ = m.G1
	if fZ == 2 {
		goto x
	}
	g = D
y:
	f6 = m.G1
	if f6 == 0 {
		goto z
	}
	bf = dn
	f = do
A:
	ga = m.G1
	du = 0
	if base.B2i32(ga == du)|base.B2i32(g == du) != 0 {
		goto B
	}
	d = bW
C:
	gM = m.G1
	if gM == 0 {
		goto D
	}
	b6 = bf
	R = bV
	w = bX
E:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	dF = b6
G:
	gS = m.G1
	if gS != 0 {
		goto H
	}
	ad = base.B2i32(e == 0)
I:
	gT = m.G1
	if gT == 0 {
		goto J
	}
	bh = ad
	b8 = R
	au = ac
	bi = P
K:
	gU = m.G1
	if gU == 0 {
		goto L
	}
	ca = b8
	cb = Q
M:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
O:
	gX = m.G1
	if gX == 0 {
		goto P
	}
	dJ = ca
	bj = cb
Q:
	gY = m.G1
	if gY == 0 {
		goto R
	}
	aw = bh
	S = dJ
	bk = bi
S:
	g1 = m.G1
	if aw != 0 {
		goto T
	}
	dM = 1
U:
	if dM != 0 {
		goto V
	}
	cg = aw
	bu = au
W:
	hR = m.G1
	if hR == 0 {
		goto X
	}
	ch = cg
	T = bu
	U = bk
Y:
	hS = m.G1
	if hS == 0 {
		goto Z
	}
	cj = ch
	ck = bj
aa:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
ac:
	hV = m.G1
	if hV == 0 {
		goto ad
	}
	aF = cj
	aG = ck
ae:
	hW = m.G1
	if hW == 0 {
		goto af
	}
	cl = aF
	z = S
	G = T
	H = U
ag:
	hZ = m.G1
	if hZ == 0 {
		goto ah
	}
	cn = cl
	co = aG
ai:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(g == 5) != 0 {
		goto aj
	}
ak:
	h2 = m.G1
	if h2 == 0 {
		goto al
	}
	d8 = cn
	V = co
am:
	h3 = m.G1
	if h3 == 0 {
		goto an
	}
	bv = d8
	v = w
ao:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(g == 6) != 0 {
		goto ap
	}
	cp = bv
aq:
	h9 = m.G1
	if h9 != 0 {
		goto ar
	}
	W = base.B2i32(cp == 0)
as:
	ia = m.G1
	if ia == 0 {
		goto at
	}
	cq = W
	bw = G
	bx = H
au:
	ic = m.G1
	if ic == 0 {
		goto av
	}
	cs = cq
	ct = V
aw:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(g == 7) != 0 {
		goto ax
	}
ay:
	ig = m.G1
	if ig == 0 {
		goto az
	}
	ed = cs
	ee = ct
aA:
	ih = m.G1
	if ih == 0 {
		goto aB
	}
	cv = ed
	X = bw
	Y = bx
	Z = ee
aC:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(g == 8) != 0 {
		goto aD
	}
	A = cv
aE:
	iT = m.G1
	if iT == 0 {
		goto aF
	}
aG:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(g == 9) != 0 {
		goto aH
	}
aI:
	iW = m.G1
	if iW == 0 {
		goto aJ
	}
	bz = e
	bA = z
	bB = Y
	bC = Z
	aK = h
aK:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(g == 10) != 0 {
		goto aL
	}
aM:
	i7 = m.G1
	if i7 == 0 {
		fq = bz
		fr = A
		fs = bA
		ft = X
		fu = bB
		fv = bC
		fw = aK
		goto aN
	}
	cI = bz
	bD = A
	aj = bA
	K = X
	L = bB
	N = bC
	O = aK
aO:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 11) != 0 {
		goto aP
	}
	x = cI
aQ:
	jG = m.G1
	if jG == 0 {
		goto aR
	}
aS:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(g == 12) != 0 {
		goto aT
	}
aU:
	jJ = m.G1
	if jJ == 0 {
		goto aV
	}
	bF = bD
aW:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(g == 13) != 0 {
		goto aX
	}
	cY = bF
aY:
	kp = m.G1
	if kp != 0 {
		goto aZ
	}
	aL = base.B2i32(cY == 0)
a0:
	kq = m.G1
	if kq == 0 {
		goto a1
	}
	bJ = aj
a2:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(g == 14) != 0 {
		goto a3
	}
	bN = aL
a4:
	kZ = m.G1
	if kZ|bN == 0 {
		fx = x
		fy = c
		fz = bN
		fA = bJ
		fB = g
		fC = K
		fD = d
		fE = L
		fF = N
		fG = f
		fH = v
		fI = O
		goto a5
	}
	c4 = bN
	bO = bJ
a6:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(g == 15) != 0 {
		goto a7
	}
	fp = x
a8:
	fq = fp
	fr = c4
	fs = bO
	ft = K
	fu = L
	fv = N
	fw = O
aN:
	lE = m.G1
	if lE == 0 {
		goto a9
	}
	ap = fq
	aO = fr
	aP = fs
	aQ = ft
	aR = fu
	aS = fv
	aT = v
	aU = fw
d:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(g == 16) != 0 {
		goto ba
	}
bb:
	lH = m.G1
	if lH == 0 {
		goto bc
	}
	bS = ap
	df = aO
	dg = aP
	dh = aQ
	di = aR
	dj = aS
	dk = aT
	dl = aU
bd:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(g == 17) != 0 {
		goto be
	}
bf:
	lK = m.G1
	if lK == 0 {
		goto bg
	}
	aV = bS
	aW = df
	aX = dg
	aY = dh
	aZ = di
	a0 = dj
	a1 = dk
	a2 = dl
e:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(g == 18) != 0 {
		goto bh
	}
bi:
	lN = m.G1
	if lN == 0 {
		goto bj
	}
	a3 = aV
	aq = c
	a4 = aW
	a5 = aX
	a6 = g
	a7 = aY
	a8 = d
	a9 = aZ
	ba = a0
	bb = f
	bc = a1
	bd = a2
f:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(a6 == 19) != 0 {
		goto bk
	}
bl:
	lQ = m.G1
	if lQ == 0 {
		goto bm
	}
	fx = a3
	fy = aq
	fz = a4
	fA = a5
	fB = a6
	fC = a7
	fD = a8
	fE = a9
	fF = ba
	fG = bb
	fH = bc
	fI = bd
a5:
	lR = m.G1
	if lR == 0 {
		goto bn
	}
	dm = fx
bo:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(fB == 20) != 0 {
		goto bp
	}
bq:
	lV = m.G1
	if lV == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 44
	fN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(B)))
	fP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fS = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fT = *(*int32)(unsafe.Add(a, uint32(B)+24))
	fU = *(*int32)(unsafe.Add(a, uint32(B)+28))
	fV = *(*int32)(unsafe.Add(a, uint32(B)+32))
	fW = *(*int32)(unsafe.Add(a, uint32(B)+36))
	fX = *(*int32)(unsafe.Add(a, uint32(B)+40))
	fY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e = fO
	c = fY
	dn = fP
	bV = fQ
	ac = fR
	bW = fS
	P = fT
	Q = fU
	do = fV
	bX = fW
	h = fX
	goto w
a:
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = u
	lY = m.G2
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l2 + 4
	l3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = t
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + 44
	m.StepsLeft = b
	return 0
x:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	g = f5
	goto y
z:
	f7 = m.G0
	dp = f7 - 16
	m.G0 = dp
	if e == 0 {
		goto h
	}
	if e&3 != 0 {
		goto h
	}
	ar = e + 4
b:
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	if be == 0 {
		goto bs
	}
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if f8&8220 != 0 {
		goto bt
	}
	ds = be
bu:
	dt = ds
bv:
	bf = dt
	f = dp
	goto A
h:
	switch e {
	case 0:
		ar = 18725124
		goto b
	default:
	case 2:
		goto bw
	case 6:
		goto bx
	}
	if e&1 != 0 {
		goto by
	}
	dq = 18726620
bz:
	ar = dq
	goto b
bx:
	ar = 18725120
	goto b
bw:
	ar = 18725116
	goto b
by:
	dq = 18725052
	goto bz
bs:
	dt = 0
	goto bv
bt:
	dr = be
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(dr+20)))
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	if f9&8220 != 0 {
		dr = bY
		goto bA
	}
	ds = bY
	goto bu
B:
	bZ = 0
	gb = m.G1
	if gb == 2 {
		goto bB
	}
	b0 = bf
	b1 = 24
	bg = 18081180
	dv = bZ
	dw = bZ
bC:
	gl = m.G1
	if gl == 2 {
		goto bD
	}
	dx = bZ
bE:
	gt = m.G1
	if gt == 0 {
		goto bF
	}
	b3 = dv
	b4 = dw
bG:
	gy = m.G1
	dz = 0
	if base.B2i32(gy == dz)|base.B2i32(dx == dz) != 0 {
		goto bH
	}
	dA = bg
bI:
	gB = m.G1
	if gB == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gL = m.G1
	if gL == 1 {
		i = e
		j = c
		k = bf
		l = bV
		n = ac
		o = bW
		p = P
		q = Q
		r = f
		s = bX
		t = h
		u = 0
		goto a
	}
	d = dB
	goto C
bB:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 20
	gf = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(as)))
	gh = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(as)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(as)+16))
	b0 = gg
	b1 = gh
	bg = gi
	dv = gk
	dw = gj
	goto bC
bK:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(at))) = b0
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = b3
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 20
	dB = 0
	goto i
bD:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	dx = gs
	goto bE
bF:
	gu = m.G0
	b2 = gu - 16
	m.G0 = b2
	dy = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = dy
	gv = *(*int32)(unsafe.Add(a, uint32(dy+28)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv+12)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+328)))
	b3 = gx
	b4 = b2
	goto bG
bH:
	m.StepsLeft = b - 1
	gz = Fn4474(m, b3, b0, b1, bg)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto bK
	}
	dA = gz
	goto bI
bJ:
	m.G0 = b4 + 16
	dB = dA
	goto i
D:
	b5 = d + 20
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	dC = gN & 1
	if dC != 0 {
		goto bL
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b5)))
	dD = gO
bM:
	b6 = dC
	R = dD
	w = b5
	goto E
bL:
	dD = b5
	goto bM
F:
	m.StepsLeft = b - 1
	gQ = Fn7492(m, R, 18081252, 0)
	a = m.M
	b = m.StepsLeft
	dE = 1
	gR = m.G1
	if gR == dE {
		i = e
		j = c
		k = b6
		l = R
		n = ac
		o = d
		p = P
		q = Q
		r = f
		s = w
		t = h
		u = dE
		goto a
	}
	dF = gQ
	goto G
H:
	ad = dF
	goto I
J:
	if ad != 0 {
		ap = e
		aO = ad
		aP = R
		aQ = ac
		aR = P
		aS = Q
		aT = w
		aU = h
		goto d
	}
	if e&3 != 0 {
		ap = e
		aO = ad
		aP = R
		aQ = ac
		aR = P
		aS = Q
		aT = w
		aU = h
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b7&31 != 12 {
		ap = e
		aO = ad
		aP = R
		aQ = b7
		aR = P
		aS = Q
		aT = w
		aU = h
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e+16)))
	dH = dG & -2
	bh = dH
	b8 = dH
	au = b7
	bi = dG
	goto K
L:
	av = b8
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = base.B2i32(av == 18081180)
	if av == 18081180 {
		dJ = av
		bj = dI
		goto Q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(av+52)))
	if b9 != 0 {
		av = b9
		goto bN
	}
	ca = b9
	cb = dI
	goto M
N:
	m.StepsLeft = b - 1
	Fn4019(m, bh, 18081180)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		i = e
		j = c
		k = bh
		l = ca
		n = au
		o = d
		p = bi
		q = cb
		r = f
		s = w
		t = h
		u = 2
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cc = e + 20
	dK = bi & 1
	if dK != 0 {
		goto bO
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cc)))
	dL = gZ
bP:
	g0 = *(*int32)(unsafe.Add(a, uint32(dL+8)))
	aw = base.B2i32(g0 != 18081244)
	S = cc
	bk = dK
	goto S
bO:
	dL = cc
	goto bP
T:
	dM = g1
	goto U
V:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(g == 3) != 0 {
		goto bQ
	}
	d0 = aw
bR:
	hP = m.G1
	if hP != 0 {
		goto bS
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(e)))
	d1 = hQ
bT:
	cg = d0
	bu = d1
	goto W
bQ:
	ax = 0
	g3 = m.G1
	if g3 == 2 {
		goto bU
	}
	y = d
	dN = ax
	ay = ax
	bm = ax
bV:
	hc = m.G1
	if hc == 2 {
		goto bW
	}
	az = ax
bX:
	hj = m.G1
	if hj != 0 {
		goto bY
	}
	ae = base.B2i32(y == 0)
bZ:
	hk = m.G1
	if hk == 0 {
		goto b0
	}
	dQ = ax
	bn = ae
	af = ay
	ag = bm
b1:
	hl = m.G1
	if hl == 0 {
		goto b2
	}
b3:
	hm = m.G1
	dS = 0
	if base.B2i32(hm == dS)|base.B2i32(az == dS) != 0 {
		goto b4
	}
b5:
	ho = m.G1
	if ho == 0 {
		goto b6
	}
b7:
	hp = m.G1
	if hp == 0 {
		goto b8
	}
	aA = bn
b9:
	hs = m.G1
	if hs == 0 {
		goto ca
	}
cb:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(az == 1) != 0 {
		goto cc
	}
j:
	hw = m.G1
	if hw == 0 {
		goto cd
	}
	aB = aA
	aC = af
	aD = ag
g:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(az == 2) != 0 {
		goto ce
	}
cf:
	hz = m.G1
	if hz == 0 {
		goto cg
	}
	dW = aB
	dX = aC
	dY = aD
ch:
	hA = m.G1
	if hA == 0 {
		goto ci
	}
	cf = y
cj:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(az == 3) != 0 {
		goto ck
	}
cl:
	hE = m.G1
	if hE == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hO = m.G1
	if hO == 1 {
		i = e
		j = c
		k = aw
		l = S
		n = au
		o = d
		p = bk
		q = bj
		r = f
		s = w
		t = h
		u = 3
		goto a
	}
	d0 = dZ
	goto bR
bU:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 16
	g7 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	g9 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	y = g8
	dN = g9
	ay = hb
	bm = ha
	goto bV
c:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = bs
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bo
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = bq
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 16
	dZ = 0
	goto k
bW:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	az = hi
	goto bX
bY:
	ae = dN
	goto bZ
b0:
	if ae != 0 {
		aB = ae
		aC = ay
		aD = bm
		goto g
	}
	if y&3 != 0 {
		aB = ae
		aC = ay
		aD = bm
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if cd&31 != 12 {
		aB = ae
		aC = ay
		aD = cd
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y+16)))
	dP = dO & -2
	dQ = dP
	bn = dP
	af = dO
	ag = cd
	goto b1
b2:
	ce = dQ
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ce == 18081180 {
		goto b7
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ce+52)))
	if dR != 0 {
		ce = dR
		goto cn
	}
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn4019(m, bn, 18081180)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		bo = y
		bp = bn
		bq = af
		br = ag
		bs = 0
		goto c
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	dT = y + 20
	if af&1 != 0 {
		goto co
	}
	hq = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = hq
cp:
	hr = *(*int32)(unsafe.Add(a, uint32(dU+8)))
	aA = base.B2i32(hr == 18081244)
	goto b9
co:
	dU = dT
	goto cp
ca:
	if aA != 0 {
		goto j
	}
	if 33554432 <= uint32(ag) {
		dW = aA
		dX = af
		dY = ag
		goto ch
	}
	goto cb
cc:
	m.StepsLeft = b - 1
	hu = Fn7373(m, y, 18081244)
	a = m.M
	b = m.StepsLeft
	dV = 1
	hv = m.G1
	if hv == dV {
		bo = y
		bp = aA
		bq = af
		br = ag
		bs = dV
		goto c
	}
	goto j
cd:
	dZ = y
	goto k
ce:
	m.StepsLeft = b - 1
	Fn4020(m, y, 16796388)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		bo = y
		bp = aB
		bq = aC
		br = aD
		bs = 2
		goto c
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	hB = *(*int32)(unsafe.Add(a, _consts[16]))
	cf = hB
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn3993(m, cf, 16841481, 0)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		bo = cf
		bp = dW
		bq = dX
		br = dY
		bs = 3
		goto c
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	d1 = au
	goto bT
X:
	if bu&31 != 12 {
		bS = e
		df = cg
		dg = S
		dh = bu
		di = bk
		dj = bj
		dk = w
		dl = h
		goto bd
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	d3 = d2 & -2
	ch = d3
	T = d2
	U = d3
	goto Y
Z:
	aE = ch
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = base.B2i32(aE == 18081180)
	if aE == 18081180 {
		aF = aE
		aG = d4
		goto ae
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aE+52)))
	if ci != 0 {
		aE = ci
		goto cq
	}
	cj = ci
	ck = d4
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4019(m, U, 18081180)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		i = e
		j = c
		k = cj
		l = S
		n = T
		o = d
		p = U
		q = ck
		r = f
		s = w
		t = h
		u = 4
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if T&1 == 0 {
		goto cr
	}
	aH = S
cs:
	if d == 0 {
		aV = e
		aW = aF
		aX = aH
		aY = T
		aZ = U
		a0 = aG
		a1 = w
		a2 = h
		goto e
	}
	if d&3 != 0 {
		aV = e
		aW = aF
		aX = aH
		aY = T
		aZ = U
		a0 = aG
		a1 = w
		a2 = h
		goto e
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d)))
	if hY&31 != 12 {
		aV = e
		aW = aF
		aX = aH
		aY = T
		aZ = U
		a0 = aG
		a1 = w
		a2 = h
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	d6 = d5 & -2
	cl = d6
	z = aH
	G = d5
	H = d6
	goto ag
cr:
	hX = *(*int32)(unsafe.Add(a, uint32(S)))
	aH = hX
	goto cs
ah:
	aI = cl
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = base.B2i32(aI == 18081180)
	if aI == 18081180 {
		d8 = aI
		V = d7
		goto am
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aI+52)))
	if cm != 0 {
		aI = cm
		goto ct
	}
	cn = cm
	co = d7
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4019(m, H, 18081180)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		i = e
		j = c
		k = cn
		l = z
		n = G
		o = d
		p = H
		q = co
		r = f
		s = w
		t = h
		u = 5
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if G&1 == 0 {
		goto cu
	}
	d9 = w
cv:
	h5 = *(*int32)(unsafe.Add(a, _consts[54]))
	bv = h5
	v = d9
	goto ao
cu:
	h4 = *(*int32)(unsafe.Add(a, uint32(w)))
	d9 = h4
	goto cv
ap:
	m.StepsLeft = b - 1
	h7 = Fn6075(m, c, bv)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		i = e
		j = c
		k = bv
		l = z
		n = G
		o = d
		p = H
		q = V
		r = f
		s = v
		t = h
		u = 6
		goto a
	}
	cp = h7
	goto aq
ar:
	W = cp
	goto as
at:
	if W != 0 {
		cI = e
		bD = W
		aj = z
		K = G
		L = H
		N = V
		O = h
		goto aO
	}
	if c == 0 {
		a3 = e
		aq = c
		a4 = W
		a5 = z
		a6 = g
		a7 = G
		a8 = d
		a9 = H
		ba = V
		bb = f
		bc = v
		bd = h
		goto f
	}
	if c&3 != 0 {
		a3 = e
		aq = c
		a4 = W
		a5 = z
		a6 = g
		a7 = G
		a8 = d
		a9 = H
		ba = V
		bb = f
		bc = v
		bd = h
		goto f
	}
	ib = *(*int32)(unsafe.Add(a, uint32(c)))
	if ib&31 != 12 {
		a3 = e
		aq = c
		a4 = W
		a5 = z
		a6 = g
		a7 = G
		a8 = d
		a9 = H
		ba = V
		bb = f
		bc = v
		bd = h
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c+16)))
	eb = ea & -2
	cq = eb
	bw = eb
	bx = ea
	goto au
av:
	aJ = cq
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = base.B2i32(aJ == 18081180)
	if aJ == 18081180 {
		ed = aJ
		ee = ec
		goto aA
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aJ+52)))
	if cr != 0 {
		aJ = cr
		goto cw
	}
	cs = cr
	ct = ec
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4019(m, bw, 18081180)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		i = e
		j = c
		k = cs
		l = z
		n = bw
		o = d
		p = bx
		q = ct
		r = f
		s = v
		t = h
		u = 7
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	ef = c + 20
	eg = bx & 1
	if eg == 0 {
		goto cx
	}
	cu = ef
cy:
	ij = *(*int32)(unsafe.Add(a, uint32(z+12)))
	ik = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	cv = eg
	X = cu
	Y = ij
	Z = ik
	goto aC
cx:
	ii = *(*int32)(unsafe.Add(a, uint32(ef)))
	cu = ii
	goto cy
aD:
	cw = 0
	im = m.G1
	if im == 2 {
		goto cz
	}
	E = 5
	cy = cw
	eh = cw
cA:
	iu = m.G1
	if iu == 2 {
		goto cB
	}
	ei = cw
cC:
	iB = m.G1
	if iB == 0 {
		goto cD
	}
	ah = eh
cE:
	iD = m.G1
	ek = 0
	if base.B2i32(iD == ek)|base.B2i32(ei == ek) != 0 {
		goto cF
	}
	I = cy
cG:
	iG = m.G1
	if iG == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iS = m.G1
	if iS == 1 {
		i = e
		j = c
		k = cv
		l = z
		n = X
		o = d
		p = Y
		q = Z
		r = f
		s = v
		t = h
		u = 8
		goto a
	}
	A = ew
	goto aE
cz:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 12
	iq = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(cx)))
	is = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	it = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	E = ir
	cy = it
	eh = is
	goto cA
cI:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = el
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = E
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = ah
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 12
	ew = 0
	goto l
cB:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	ei = iA
	goto cC
cD:
	iC = m.G0
	ej = iC - 16
	m.G0 = ej
	ah = ej
	goto cE
cF:
	el = 0
	m.StepsLeft = b - 1
	iE = Fn3063(m, el, E)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		goto cI
	}
	I = iE
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = I
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if iH&32 != 0 {
		goto cJ
	}
	iI = *(*int32)(unsafe.Add(a, uint32(I+20)))
	cz = iI
cK:
	if E == 0 {
		goto m
	}
	em = E & 7
	if em == 0 {
		goto cL
	}
	cA = cz
	en = em
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = 2
	eo = cA + 4
	ep = en - 1
	if ep != 0 {
		cA = eo
		en = ep
		goto cM
	}
	eq = eo
	er = E & -8
cN:
	if uint32(E) < 8 {
		goto m
	}
	ai = eq
	es = er
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = 8589934594
	*(*int64)(unsafe.Add(a, uint32(ai))) = bT
	*(*int64)(unsafe.Add(a, uint32(ai+24))) = bT
	*(*int64)(unsafe.Add(a, uint32(ai+16))) = bT
	et = 8
	*(*int64)(unsafe.Add(a, uint32(ai+et))) = bT
	eu = es - et
	if eu != 0 {
		ai = ai + 32
		es = eu
		goto cO
	}
m:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ah + 12
	ev = *(*int32)(unsafe.Add(a, uint32(I)))
	if ev&8192 != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(I+12))) = E
cQ:
	m.G0 = ah + 16
	ew = I
	goto l
cJ:
	cz = I + 12
	goto cK
cL:
	eq = cz
	er = E
	goto cN
cP:
	*(*int32)(unsafe.Add(a, uint32(I))) = ev&-4161537 | E<<15
	goto cQ
aF:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3095(m, A, 3)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		i = e
		j = c
		k = A
		l = z
		n = X
		o = d
		p = Y
		q = Z
		r = f
		s = v
		t = h
		u = 9
		goto a
	}
	goto aI
aJ:
	iX = base.B2i32(uint32(Y) < uint32(Z))
	if uint32(Y) < uint32(Z) {
		goto cR
	}
	ex = c
cS:
	if uint32(Y) < uint32(Z) {
		goto cT
	}
	cC = z
cU:
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if cD&2048 != 0 {
		goto cV
	}
	cE = 0
	iY = m.G0
	cF = iY - 16
	m.G0 = cF
	ey = *(*int32)(unsafe.Add(a, _consts[45]))
	if ey == cE {
		goto cW
	}
	by = ey
cX:
	if by != 0 {
		goto cY
	}
cZ:
	cH = by
n:
	m.StepsLeft = b - 1
	i1 = Fn4448(m, cH)
	a = m.M
	b = m.StepsLeft
	eA = i1
c0:
	m.StepsLeft = b - 1
	Fn4543(m, eA, A)
	a = m.M
	b = m.StepsLeft
	m.G0 = cF + 16
	i3 = *(*int32)(unsafe.Add(a, uint32(A)))
	eB = i3
c1:
	if eB&8192 != 0 {
		goto c2
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(A+20)))
	aa = i4
c3:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cC
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	bz = aa
	bA = cC
	bB = iX
	bC = cD
	aK = ex
	goto aK
cR:
	ex = e
	goto cS
cT:
	cC = X
	goto cU
cV:
	eB = cD
	goto c1
c4:
	i2 = *(*int32)(unsafe.Add(a, uint32(by+328)))
	eA = i2
	goto c0
cW:
	cG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = cG
	if cG == 0 {
		cH = cE
		goto n
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cG+28)))
	if ez == 0 {
		cH = cE
		goto n
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(ez+12)))
	by = iZ
	goto cX
cY:
	i0 = *(*int32)(unsafe.Add(a, _consts[47]))
	if i0 == 0 {
		goto c4
	}
	goto cZ
c2:
	aa = A + 12
	goto c3
aL:
	m.StepsLeft = b - 1
	Fn7304(m, aK, 4106, A)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		i = bz
		j = c
		k = A
		l = bA
		n = X
		o = d
		p = bB
		q = bC
		r = f
		s = v
		t = aK
		u = 10
		goto a
	}
	goto aM
aP:
	cJ = 0
	i9 = m.G1
	if i9 == 2 {
		goto c5
	}
	F = 5
	cL = cJ
	eC = cJ
c6:
	jh = m.G1
	if jh == 2 {
		goto c7
	}
	eD = cJ
c8:
	jo = m.G1
	if jo == 0 {
		goto c9
	}
	ak = eC
da:
	jq = m.G1
	eF = 0
	if base.B2i32(jq == eF)|base.B2i32(eD == eF) != 0 {
		goto db
	}
	J = cL
dc:
	jt = m.G1
	if jt == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jF = m.G1
	if jF == 1 {
		i = cI
		j = c
		k = bD
		l = aj
		n = K
		o = d
		p = L
		q = N
		r = f
		s = v
		t = O
		u = 11
		goto a
	}
	x = eR
	goto aQ
c5:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 12
	jd = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(cK)))
	jf = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	F = je
	cL = jg
	eC = jf
	goto c6
de:
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = eG
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 4
	jB = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = F
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = ak
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 12
	eR = 0
	goto o
c7:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	eD = jn
	goto c8
c9:
	jp = m.G0
	eE = jp - 16
	m.G0 = eE
	ak = eE
	goto da
db:
	eG = 0
	m.StepsLeft = b - 1
	jr = Fn3063(m, eG, F)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		goto de
	}
	J = jr
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = J
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if ju&32 != 0 {
		goto df
	}
	jv = *(*int32)(unsafe.Add(a, uint32(J+20)))
	cM = jv
dg:
	if F == 0 {
		goto p
	}
	eH = F & 7
	if eH == 0 {
		goto dh
	}
	cN = cM
	eI = eH
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = 2
	eJ = cN + 4
	eK = eI - 1
	if eK != 0 {
		cN = eJ
		eI = eK
		goto di
	}
	eL = eJ
	eM = F & -8
dj:
	if uint32(F) < 8 {
		goto p
	}
	al = eL
	eN = eM
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = 8589934594
	*(*int64)(unsafe.Add(a, uint32(al))) = bU
	*(*int64)(unsafe.Add(a, uint32(al+24))) = bU
	*(*int64)(unsafe.Add(a, uint32(al+16))) = bU
	eO = 8
	*(*int64)(unsafe.Add(a, uint32(al+eO))) = bU
	eP = eN - eO
	if eP != 0 {
		al = al + 32
		eN = eP
		goto dk
	}
p:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ak + 12
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if eQ&8192 != 0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(J+12))) = F
dm:
	m.G0 = ak + 16
	eR = J
	goto o
df:
	cM = J + 12
	goto dg
dh:
	eL = cM
	eM = F
	goto dj
dl:
	*(*int32)(unsafe.Add(a, uint32(J))) = eQ&-4161537 | F<<15
	goto dm
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn3095(m, x, 3)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		i = x
		j = c
		k = bD
		l = aj
		n = K
		o = d
		p = L
		q = N
		r = f
		s = v
		t = O
		u = 12
		goto a
	}
	goto aU
aV:
	eS = *(*int32)(unsafe.Add(a, uint32(x)))
	if eS&2048 != 0 {
		goto dn
	}
	cP = 0
	jK = m.G0
	cQ = jK - 16
	m.G0 = cQ
	eT = *(*int32)(unsafe.Add(a, _consts[45]))
	if eT == cP {
		goto do
	}
	bE = eT
dp:
	if bE != 0 {
		goto dq
	}
dr:
	cS = bE
q:
	m.StepsLeft = b - 1
	jN = Fn4448(m, cS)
	a = m.M
	b = m.StepsLeft
	eV = jN
ds:
	m.StepsLeft = b - 1
	Fn4543(m, eV, x)
	a = m.M
	b = m.StepsLeft
	m.G0 = cQ + 16
	jP = *(*int32)(unsafe.Add(a, uint32(x)))
	eW = jP
dt:
	if eW&8192 != 0 {
		goto du
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(x+20)))
	am = jQ
dv:
	*(*int32)(unsafe.Add(a, uint32(am))) = d
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = c
	jR = *(*int32)(unsafe.Add(a, _consts[55]))
	bF = jR
	goto aW
dn:
	eW = eS
	goto dt
dw:
	jO = *(*int32)(unsafe.Add(a, uint32(bE+328)))
	eV = jO
	goto ds
do:
	cR = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = cR
	if cR == 0 {
		cS = cP
		goto q
	}
	eU = *(*int32)(unsafe.Add(a, uint32(cR+28)))
	if eU == 0 {
		cS = cP
		goto q
	}
	jL = *(*int32)(unsafe.Add(a, uint32(eU+12)))
	bE = jL
	goto dp
dq:
	jM = *(*int32)(unsafe.Add(a, _consts[47]))
	if jM == 0 {
		goto dw
	}
	goto dr
du:
	am = x + 12
	goto dv
aX:
	cT = 0
	jT = m.G1
	if jT == 2 {
		goto dx
	}
	cU = c
	bH = bF
	eX = cT
	eY = cT
dy:
	j2 = m.G1
	if j2 == 2 {
		goto dz
	}
	eZ = cT
dA:
	j9 = m.G1
	if j9 == 0 {
		goto dB
	}
	cW = eX
	cX = eY
dC:
	kb = m.G1
	e1 = 0
	if base.B2i32(kb == e1)|base.B2i32(eZ == e1) != 0 {
		goto dD
	}
	e3 = bH
dE:
	ke = m.G1
	if ke == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ko = m.G1
	if ko == 1 {
		i = x
		j = c
		k = bF
		l = aj
		n = K
		o = d
		p = L
		q = N
		r = f
		s = v
		t = O
		u = 13
		goto a
	}
	cY = e4
	goto aY
dx:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 16
	jX = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(bG)))
	jZ = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	cU = jY
	bH = jZ
	eX = j1
	eY = j0
	goto dy
dG:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = e2
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = cU
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = cW
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 16
	e4 = 0
	goto r
dz:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 4
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	eZ = j8
	goto dA
dB:
	ka = m.G0
	cV = ka - 16
	m.G0 = cV
	e0 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = e0
	cW = e0
	cX = cV
	goto dC
dD:
	e2 = 0
	m.StepsLeft = b - 1
	kc = Fn8635(m, cW, cU, bH, e2)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		goto dG
	}
	e3 = kc
	goto dE
dF:
	m.G0 = cX + 16
	e4 = e3
	goto r
aZ:
	aL = cY
	goto a0
a1:
	if aL != 0 {
		bJ = 3169
		goto a2
	}
	kr = *(*int32)(unsafe.Add(a, _consts[55]))
	c4 = aL
	bO = kr
	goto a6
a3:
	cZ = 0
	kt = m.G1
	if kt == 2 {
		goto dH
	}
	c0 = c
	bL = 3169
	e5 = cZ
	e6 = cZ
dI:
	kC = m.G1
	if kC == 2 {
		goto dJ
	}
	e7 = cZ
dK:
	kJ = m.G1
	if kJ == 0 {
		goto dL
	}
	c2 = e5
	c3 = e6
dM:
	kL = m.G1
	e9 = 0
	if base.B2i32(kL == e9)|base.B2i32(e7 == e9) != 0 {
		goto dN
	}
	fb = bL
dO:
	kO = m.G1
	if kO == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kY = m.G1
	if kY == 1 {
		i = x
		j = c
		k = aL
		l = bJ
		n = K
		o = d
		p = L
		q = N
		r = f
		s = v
		t = O
		u = 14
		goto a
	}
	bN = fc
	goto a4
dH:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 16
	kx = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(bK)))
	kz = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	kB = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	c0 = ky
	bL = kz
	e5 = kB
	e6 = kA
	goto dI
dQ:
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = fa
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 4
	kU = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = c0
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = c2
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 16
	fc = 0
	goto s
dJ:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	e7 = kI
	goto dK
dL:
	kK = m.G0
	c1 = kK - 16
	m.G0 = c1
	e8 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = e8
	c2 = e8
	c3 = c1
	goto dM
dN:
	fa = 0
	m.StepsLeft = b - 1
	kM = Fn8635(m, c2, c0, bL, fa)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		goto dQ
	}
	fb = kM
	goto dO
dP:
	m.G0 = c3 + 16
	fc = fb
	goto s
a7:
	bP = 0
	k1 = m.G1
	if k1 == 2 {
		goto dR
	}
	c5 = c
	bQ = bO
	c6 = bP
	aM = 4107
	c7 = x
	fd = bP
dS:
	lc = m.G1
	if lc == 2 {
		goto dT
	}
	c8 = bP
dU:
	lj = m.G1
	if lj == 0 {
		goto dV
	}
	bR = c5
	da = c6
	aN = fd
dW:
	ll = m.G1
	if bR != 0 {
		goto dX
	}
	fe = 1
dY:
	db = 0
	lm = m.G1
	if base.B2i32(lm == db)|base.B2i32(c8 == db) != 0 {
		goto dZ
	}
	ff = db
d0:
	if ff != 0 {
		goto d1
	}
	dc = da
d2:
	lp = m.G1
	if lp == 0 {
		goto d3
	}
	dd = bR
	de = bQ
d4:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(c8 == 1) != 0 {
		goto d5
	}
	fj = aM
d6:
	lt = m.G1
	if lt == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	lD = m.G1
	if lD == 1 {
		i = x
		j = c
		k = c4
		l = bO
		n = K
		o = d
		p = L
		q = N
		r = f
		s = v
		t = O
		u = 15
		goto a
	}
	fp = fo
	goto a8
dR:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 24
	k5 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(an)))
	k7 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	la = *(*int32)(unsafe.Add(a, uint32(an)+16))
	lb = *(*int32)(unsafe.Add(a, uint32(an)+20))
	c5 = k6
	bQ = k7
	c6 = k8
	aM = k9
	c7 = la
	fd = lb
	goto dS
u:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = fn
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = fk
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = c7
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = aN
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 24
	fo = 0
	goto t
dT:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 4
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	c8 = li
	goto dU
dV:
	lk = m.G0
	ab = lk - 32
	m.G0 = ab
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = c9
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = c6
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = c5
	bR = base.B2i32(aM == c9)
	da = c9
	aN = ab
	goto dW
dX:
	fe = ll
	goto dY
dZ:
	ff = fe
	goto d0
d1:
	fg = 0
	m.StepsLeft = b - 1
	ln = Fn6413(m, aM, c7, fg, -1)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		fk = bR
		fl = bQ
		fm = da
		fn = fg
		goto u
	}
	dc = ln
	goto d2
d3:
	fh = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aN)+28)) = fh
	dd = aN + 8
	de = fh
	goto d4
d5:
	m.StepsLeft = b - 1
	lr = Fn8784(m, 4743, dd, dc, de)
	a = m.M
	b = m.StepsLeft
	fi = 1
	ls = m.G1
	if ls == fi {
		fk = dd
		fl = de
		fm = dc
		fn = fi
		goto u
	}
	fj = lr
	goto d6
d7:
	m.G0 = aN + 32
	fo = fj
	goto t
a9:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	m.StepsLeft = b
	return d
ba:
	m.StepsLeft = b - 1
	Fn4020(m, ap, 16796388)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		i = ap
		j = c
		k = aO
		l = aP
		n = aQ
		o = d
		p = aR
		q = aS
		r = f
		s = aT
		t = aU
		u = 16
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	Fn4020(m, bS, 16796388)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		i = bS
		j = c
		k = df
		l = dg
		n = dh
		o = d
		p = di
		q = dj
		r = f
		s = dk
		t = dl
		u = 17
		goto a
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16796388)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		i = aV
		j = c
		k = aW
		l = aX
		n = aY
		o = d
		p = aZ
		q = a0
		r = f
		s = a1
		t = a2
		u = 18
		goto a
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.StepsLeft = b - 1
	Fn4020(m, aq, 16796388)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		i = a3
		j = aq
		k = a4
		l = a5
		n = a7
		o = a8
		p = a9
		q = ba
		r = bb
		s = bc
		t = bd
		u = 19
		goto a
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	lS = *(*int32)(unsafe.Add(a, _consts[15]))
	dm = lS
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn3993(m, dm, 16881286, 0)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		i = dm
		j = fy
		k = fz
		l = fA
		n = fC
		o = fD
		p = fE
		q = fF
		r = fG
		s = fH
		t = fI
		u = 20
		goto a
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, dJ, dK, dL, dM, dN, e, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, c, j, y, z, b3, b4 int32
	var bg, bh, bi, bj, bk, b5, bl, bm, bn, b6, bo, bp, bq, d7, d8, d9 int32
	var ea, eb, ec, ed, A, ee, ef, aR, b7, b8, eg, eh, br, aS, l, s int32
	var ei, b9, ej, ek, X, el, em, ca, cb, t, K, u, v, Y, bs, bt int32
	var aT, Z, aU, aa, ab, ac, en, eo, ep, aV, h, eq, cc, cd, aW, aX int32
	var w, er, ce, cf, es, cg, ch, ci, n, o, p, q, cj, k, ck, et int32
	var eu, bu, aY, ev, cl, bv, cm, cn, ew, ex, aZ, a0, ey, ez, co, eA int32
	var N, eB, bw, eC, eD, eE, cp, ad, cq, eF, ae, cr, a1, cs, ct, cu int32
	var cv, cw, cx, bx, cy, by, bz, bA, bB, eG, cz, bC, bD, O, P, a2 int32
	var a3, a4, eH, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, eI, cK, Q int32
	var i, R, B, C, D, E, eJ, bE, eK, cL, a5, eL, af, bF, bG, ag int32
	var ah, ai, aj, ak, eM, eN, eO, F, eP, a6, cM, eQ, cN, cO, cP, cQ int32
	var al, cR, eR, eS, eT, eU, eV, a7, cS, cT, cU, cV, cW, cX, cY, bH int32
	var cZ, am, bI, bJ, bK, bL, bM, bN, eW, c0, c1, bO, bP, bQ, c2, bR int32
	var bS, bT, bU, bV, bW, eX, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, eY, dn, do, d, S, T int32
	var U, V, a8, I, L, x, a9, G, r, an, ao, ap, aq, ar, as, at int32
	var au, eZ, ba, bb, e0, e1, e2, bX, e3, e4, W, e5, e6, bc, e7, e8 int32
	var e9, dp, bY, dq, dr, ds, fa, dt, bZ, du, J, dv, fb, dw, dx, dy int32
	var H, fc, fd, fe, ff, bd, dz, be, bf, fg, fh, av, dA, fi, dB, fj int32
	var aw, fk, fl, dC, dD, fm, fn, dE, b0, dF, fo, dG, dH, b1, b2, fp int32
	var dI, fq, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, fr, fs, ft, fu, fv, fw, f, fx, fy, fz int32
	g = 0
	dJ = m.G1
	if dJ == 2 {
		goto j
	}
	c = l0
	j = l1
	y = l2
	z = l3
	b3 = g
	b4 = g
	bg = g
	bh = g
	bi = g
	bj = g
	bk = g
	b5 = g
	bl = g
	bm = g
	bn = g
	b6 = g
	bo = g
	bp = g
	bq = g
k:
	d7 = m.G1
	if d7 == 2 {
		goto l
	}
	A = g
m:
	ee = m.G1
	if ee == 0 {
		goto n
	}
	br = b3
	aS = b4
	l = b5
	s = b6
o:
	ei = m.G1
	b9 = 0
	if base.B2i32(ei == b9)|base.B2i32(A == b9) != 0 {
		goto p
	}
	X = bg
q:
	el = m.G1
	if el == 0 {
		goto r
	}
	cb = aS
	t = X
	K = bk
	u = bl
	v = bm
s:
	Y = br
	bs = cb
	bt = bh
	aT = bi
	Z = bj
	aU = bn
	aa = bo
	ab = bp
	ac = bq
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = m.G1
	if en == 0 {
		goto t
	}
	aV = bs
	h = bt
u:
	eq = m.G1
	if eq == 0 {
		goto v
	}
	aW = aV
	aX = aT
	w = aU
w:
	er = m.G1
	if er == 0 {
		goto x
	}
	ch = Y
	ci = aW
	n = aa
	o = ab
	p = ac
y:
	q = ch
	cj = ci
	k = aX
	ck = Z
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = m.G1
	if et == 0 {
		goto A
	}
	bu = cj
	aY = ck
B:
	ev = m.G1
	if ev == 0 {
		goto C
	}
	aZ = bu
	a0 = aY
D:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(A == 1) != 0 {
		goto E
	}
	N = a0
F:
	eB = m.G1
	if eB == 0 {
		goto G
	}
	cp = aZ
H:
	ad = cp
	cq = N
I:
	eF = m.G1
	if eF == 0 {
		goto J
	}
	ct = q
	cu = ad
	cv = k
	cw = cq
K:
	cx = ct
	bx = cu
	cy = cv
	by = cw
	bz = n
	bA = o
	bB = p
L:
	eG = m.G1
	if eG == 0 {
		goto M
	}
	bC = cx
	bD = bx
	O = cy
	P = by
	a2 = bz
	a3 = bA
	a4 = bB
i:
	eH = m.G1
	if eH == 0 {
		goto N
	}
	cB = bC
	cC = bD
O:
	cD = cB
	cE = cC
	cF = O
	cG = P
	cH = a2
	cI = a3
	cJ = a4
P:
	eI = m.G1
	if eI != 0 {
		goto Q
	}
	cK = -2
R:
	Q = cD
	i = cK
	R = cF
	B = cG
	C = cH
	D = cI
	E = cJ
b:
	eJ = m.G1
	if eJ == 0 {
		goto S
	}
	af = Q
	bF = i
	bG = R
	ag = B
	ah = w
	ai = C
	aj = D
	ak = E
T:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(A == 2) != 0 {
		goto U
	}
	F = bG
V:
	eP = m.G1
	if eP == 0 {
		goto W
	}
	cM = bF
X:
	eQ = m.G1
	if eQ == 0 {
		goto Y
	}
	cU = j
	cV = af
	cW = cM
	cX = h
Z:
	cY = cU
	bH = cV
	cZ = cW
	am = cX
	bI = F
	bJ = ag
	bK = ah
	bL = ai
	bM = aj
	bN = ak
aa:
	eW = m.G1
	if eW == 0 {
		goto ab
	}
	bO = cY
	bP = bH
	bQ = cZ
	c2 = am
	bR = bI
	bS = bJ
	bT = bK
	bU = bL
	bV = bM
	bW = bN
ac:
	eX = m.G1
	if eX == 0 {
		goto ad
	}
	c4 = c
	c5 = bO
	c6 = y
	c7 = z
	c8 = bP
	c9 = bQ
	da = t
	db = c2
	dc = bR
	dd = bS
	de = l
	df = A
	dg = u
	dh = v
	di = bT
	dj = s
	dk = bU
	dl = bV
	dm = bW
ae:
	eY = m.G1
	if eY == 0 {
		goto af
	}
	dn = c8
	do = K
ag:
	d = c4
	S = c5
	T = c6
	U = c7
	V = dn
	a8 = c9
	I = da
	L = db
	x = dc
	a9 = dd
	G = do
	r = de
	an = df
	ao = dg
	ap = dh
	aq = di
	ar = dj
	as = dk
	at = dl
	au = dm
e:
	eZ = m.G1
	if eZ == 0 {
		goto ah
	}
	ba = a8
	bb = a9
ai:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(an == 3) != 0 {
		goto aj
	}
	bX = T
ak:
	e3 = m.G1
	if e3 == 0 {
		goto al
	}
	W = V
am:
	e5 = m.G1
	if e5 == 0 {
		goto an
	}
	bc = L
ao:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(an == 4) != 0 {
		goto ap
	}
aq:
	e9 = m.G1
	if e9 == 0 {
		goto ar
	}
	bf = bc
as:
	fg = m.G1
	if fg == 0 {
		goto at
	}
	av = W
	dA = bf
au:
	fi = m.G1
	if fi == 0 {
		goto av
	}
a:
	fq = m.G1
	if fq == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 76
	dN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dV = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dX = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = dO
	j = d6
	y = dP
	z = dQ
	b3 = dR
	b4 = dS
	bg = dT
	bh = dU
	bi = dV
	bj = dX
	bk = dW
	b5 = dY
	bl = dZ
	bm = d0
	bn = d1
	b6 = d2
	bo = d3
	bp = d4
	bq = d5
	goto k
c:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = aQ
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = aP
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 76
	m.StepsLeft = b
	return 0
l:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	A = ed
	goto m
n:
	ef = m.G0
	aR = ef - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = j
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = b7
	b8 = c + 8
	eg = *(*int32)(unsafe.Add(a, uint32(b8)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+4)))
	br = b7
	aS = eh
	l = aR
	s = b8
	goto o
p:
	m.StepsLeft = b - 1
	ej = m.T0[aS].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		ax = c
		ay = j
		az = y
		aA = z
		aB = br
		aC = aS
		aD = bg
		aE = bh
		aF = bi
		aG = bj
		aH = bk
		aI = l
		aJ = bl
		aK = bm
		aL = bn
		aM = s
		aN = bo
		aO = bp
		aP = bq
		aQ = 0
		goto c
	}
	X = ej
	goto q
r:
	em = base.B2i32(X == -1)
	if X == -1 {
		goto ax
	}
	ca = X
ay:
	cb = em
	t = ca
	K = c + 20
	u = c + 16
	v = c + 3
	goto s
ax:
	ca = 0
	goto ay
t:
	eo = *(*int32)(unsafe.Add(a, uint32(K)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aV = base.B2i32(4 < uint32(ep))
	h = eo
	goto u
v:
	if aV != 0 {
		af = Y
		bF = aV
		bG = aT
		ag = Z
		ah = aU
		ai = aa
		aj = ab
		ak = ac
		goto T
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	aW = base.B2i32(uint32(cd) <= uint32(cc))
	aX = cc
	w = cd
	goto w
x:
	if aW != 0 {
		cx = Y
		bx = aW
		cy = aX
		by = Z
		bz = aa
		bA = ab
		bB = ac
		goto L
	}
	ce = 12
	cf = c + ce
	es = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ch = h + aX*ce
	ci = cg
	n = cf
	o = es
	p = cg
	goto y
A:
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	bu = 0
	aY = base.B2i32(eu != t)
	goto B
C:
	if aY != 0 {
		ad = bu
		cq = aY
		goto I
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bv = base.B2i32(cl != j)
	if bv != 0 {
		ew = *(*int32)(unsafe.Add(a, uint32(s)))
		ex = *(*int32)(unsafe.Add(a, uint32(ew)))
		aZ = cl
		a0 = ex
		goto D
	}
	cm = *(*int32)(unsafe.Add(a, uint32(K)))
	cn = base.B2i32(h != cm)
	if h != cm {
		cD = cn
		cE = k
		cF = k
		cG = bv
		cH = n
		cI = o
		cJ = p
		goto P
	}
	Q = cn
	i = k
	R = k
	B = bv
	C = n
	D = o
	E = p
	goto b
E:
	m.StepsLeft = b - 1
	ez = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, j, aZ)
	a = m.M
	b = m.StepsLeft
	co = 1
	eA = m.G1
	if eA == co {
		ax = c
		ay = j
		az = y
		aA = z
		aB = q
		aC = aZ
		aD = t
		aE = h
		aF = k
		aG = a0
		aH = K
		aI = l
		aJ = u
		aK = v
		aL = w
		aM = s
		aN = n
		aO = o
		aP = p
		aQ = co
		goto c
	}
	N = ez
	goto F
G:
	bw = -2
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if p != eC {
		Q = q
		i = bw
		R = k
		B = N
		C = n
		D = o
		E = p
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if w != eD {
		Q = q
		i = bw
		R = k
		B = N
		C = n
		D = o
		E = p
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != eE {
		Q = q
		i = bw
		R = k
		B = N
		C = n
		D = o
		E = p
		goto b
	}
	cp = base.B2i32(N == 0)
	goto H
J:
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if ae != h {
		bC = q
		bD = ad
		O = k
		P = ae
		a2 = n
		a3 = o
		a4 = p
		goto i
	}
	if ad != 0 {
		bC = q
		bD = ad
		O = k
		P = ae
		a2 = n
		a3 = o
		a4 = p
		goto i
	}
	cr = q + 12
	a1 = k + 1
	cs = base.B2i32(w != a1)
	if w != a1 {
		q = cr
		cj = cs
		k = a1
		ck = ae
		goto z
	}
	ct = cr
	cu = cs
	cv = a1
	cw = ae
	goto K
M:
	cz = -1
	d = c
	S = j
	T = y
	U = z
	V = cz
	a8 = bx
	I = t
	L = h - 12
	x = cz
	a9 = by
	G = 0
	r = l
	an = A
	ao = u
	ap = v
	aq = w
	ar = s
	as = bz
	at = bA
	au = bB
	goto e
N:
	cA = base.B2i32(h == P)
	if h == P {
		Q = cA
		i = O
		R = O
		B = P
		C = a2
		D = a3
		E = a4
		goto b
	}
	cB = cA
	cC = O
	goto O
Q:
	cK = cE
	goto R
S:
	bE = -2
	eK = base.B2i32(i == bE)
	if i == bE {
		Y = bE
		bs = i
		bt = h
		aT = eK
		Z = B
		aU = w
		aa = C
		ab = D
		ac = E
		goto h
	}
	cL = h + i*12
	a5 = -1
	eL = base.B2i32(i == a5)
	if i == a5 {
		c4 = c
		c5 = j
		c6 = y
		c7 = z
		c8 = eL
		c9 = i
		da = t
		db = cL
		dc = a5
		dd = B
		de = l
		df = A
		dg = u
		dh = v
		di = w
		dj = s
		dk = C
		dl = D
		dm = E
		goto ae
	}
	cY = j
	bH = i
	cZ = i
	am = cL
	bI = a5
	bJ = B
	bK = w
	bL = C
	bM = D
	bN = E
	goto aa
U:
	m.StepsLeft = b - 1
	eN = Fn7476(m, c, t, j)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		ax = c
		ay = j
		az = y
		aA = z
		aB = af
		aC = bF
		aD = t
		aE = h
		aF = bG
		aG = ag
		aH = K
		aI = l
		aJ = u
		aK = v
		aL = ah
		aM = s
		aN = ai
		aO = aj
		aP = ak
		aQ = 2
		goto c
	}
	F = eN
	goto V
W:
	a6 = F + 2
	switch a6 {
	case 0:
		Y = af
		bs = a6
		bt = h
		aT = F
		Z = ag
		aU = ah
		aa = ai
		ab = aj
		ac = ak
		goto h
	case 1:
		bO = j
		bP = af
		bQ = a6
		c2 = h
		bR = F
		bS = ag
		bT = ah
		bU = ai
		bV = aj
		bW = ak
		goto ac
	default:
	}
	cM = a6
	goto X
Y:
	cN = 0
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cP = base.B2i32(uint32(cO) < 5)
	if cP == cN {
		goto az
	}
	al = cN
	cR = cP
aA:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	switch eR {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
	}
	eV = *(*int32)(unsafe.Add(a, uint32(al+F<<2)))
	a7 = eV
f:
	cS = a7 - 2
	cT = cS * 12
	cU = cT
	cV = cS
	cW = cR
	cX = h + cT
	goto Z
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	al = int32(int64(cQ) + int64(int32(12)<<(uint(cO)%32)))
	cR = cQ
	goto aA
aD:
	eU = *(*int32)(unsafe.Add(a, uint32(al+F<<2)))
	a7 = eU
	goto f
aC:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(al+F<<1))))
	a7 = eT
	goto f
aB:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(al+F))))
	a7 = eS
	goto f
ab:
	c0 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(am+8)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c1
	d = c
	S = c0
	T = y
	U = z
	V = bH
	a8 = c1
	I = t
	L = am
	x = bI
	a9 = bJ
	G = 1
	r = l
	an = A
	ao = u
	ap = v
	aq = bK
	ar = s
	as = bL
	at = bM
	au = bN
	goto e
ad:
	c3 = 0
	d = c
	S = bO
	T = y
	U = z
	V = bP
	a8 = bQ
	I = t
	L = c3
	x = bR
	a9 = bS
	G = c3
	r = l
	an = A
	ao = u
	ap = v
	aq = bT
	ar = s
	as = bU
	at = bV
	au = bW
	goto e
af:
	dn = -1
	do = 0
	goto ag
ah:
	ba = r + 12
	bb = r + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	e1 = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, ba, bb, U, G)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		ax = d
		ay = S
		az = T
		aA = U
		aB = V
		aC = ba
		aD = I
		aE = L
		aF = x
		aG = bb
		aH = G
		aI = r
		aJ = ao
		aK = ap
		aL = aq
		aM = ar
		aN = as
		aO = at
		aP = au
		aQ = 3
		goto c
	}
	bX = e1
	goto ak
al:
	switch bX {
	case 0:
	default:
		goto a
	case 2:
		av = V
		dA = L
		goto au
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	W = e4
	goto am
an:
	if G != 0 {
		bf = L
		goto as
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bc = e6
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn7468(m, d)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		ax = d
		ay = S
		az = bX
		aA = U
		aB = W
		aC = ba
		aD = I
		aE = bc
		aF = x
		aG = bb
		aH = G
		aI = r
		aJ = ao
		aK = ap
		aL = aq
		aM = ar
		aN = as
		aO = at
		aP = au
		aQ = 4
		goto c
	}
	goto aq
ar:
	dp = d + 16
	bY = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = 1
	*(*int32)(unsafe.Add(a, uint32(dp))) = bY + dq
	dr = 12
	ds = d + dr
	fa = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = fa + dq
	dt = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bZ = dt + bY*dr
	*(*int32)(unsafe.Add(a, uint32(bZ))) = I
	*(*int32)(unsafe.Add(a, uint32(bZ+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(bZ+4))) = W
	du = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(du) < 5 {
		goto a
	}
	J = int32(int64(dt) + int64(int32(12)<<(uint(du)%32)))
	dv = -1
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	dx = I
	dy = I
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = dx & int32(int64(dv<<(uint(fb)%32))^int64(dv))
	switch dw {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	default:
	}
	ff = *(*int32)(unsafe.Add(a, uint32(H<<2+J)))
	bd = ff
g:
	if 2 <= uint32(bd) {
		goto aI
	}
	be = bY + 2
	switch dw {
	case 0:
		goto aJ
	case 1:
		goto aK
	case 2:
		goto aL
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(J+H<<2))) = be
	goto a
aH:
	fe = *(*int32)(unsafe.Add(a, uint32(H<<2+J)))
	bd = fe
	goto g
aG:
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1+J))))
	bd = fd
	goto g
aF:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(H+J))))
	bd = fc
	goto g
aI:
	dz = int32(uint32(dy) >> 11)
	dx = dz + H*5 + 1
	dy = dz
	goto aE
aL:
	*(*int32)(unsafe.Add(a, uint32(J+H<<2))) = be
	goto a
aK:
	*(*uint16)(unsafe.Add(a, uint32(J+H<<1))) = uint16(be)
	goto a
aJ:
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(be)
	goto a
at:
	if S != W {
		goto aM
	}
aN:
	fh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(bf+8))) = fh
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = W
	goto aN
av:
	if G == 0 {
		goto a
	}
	if x == -1 {
		goto d
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 5 <= uint32(dB) {
		goto aO
	}
	aw = 0
aP:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	switch fk {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto aS
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aw+x<<2))) = 1
d:
	*(*int32)(unsafe.Add(a, uint32(dA))) = -1
	dD = d + 12
	fm = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = fm - 1
	fn = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if av != fn {
		goto a
	}
	dE = av + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if uint32(dE) < uint32(b0) {
		goto aT
	}
	dF = dE
aU:
	fo = *(*int32)(unsafe.Add(a, uint32(d+20)))
	dG = 12
	dH = av
	b1 = fo + av*dG + dG
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = dH + 1
	if uint32(b0) <= uint32(b2) {
		goto aW
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b1)))
	if fp == -1 {
		dH = b2
		b1 = b1 + 12
		goto aV
	}
	dI = b2
aX:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = dI
	goto a
aO:
	fj = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aw = int32(int64(fj) + int64(int32(12)<<(uint(dB)%32)))
	goto aP
aS:
	*(*int32)(unsafe.Add(a, uint32(aw+x<<2))) = 1
	goto d
aR:
	dC = 1
	*(*uint16)(unsafe.Add(a, uint32(aw+x<<(uint(dC)%32)))) = uint16(dC)
	goto d
aQ:
	fl = 1
	*(*uint8)(unsafe.Add(a, uint32(aw+x))) = uint8(fl)
	goto d
aT:
	dF = b0
	goto aU
aW:
	dI = dF
	goto aX
aw:
	m.G0 = r + 16
	m.StepsLeft = b
	return G
}
func Fn8436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, gA, gB, gC, gD, gE, s, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, cG, t, f, a9, ap, U, cH, d7, d8, d9, ea, gQ, gR, gS int32
	var gT, gU, gV, gW, g, gX, gY, eb, cI, d, gZ, ec, e, aq, cJ, ba int32
	var V, g0, bb, g1, g2, cK, g3, cL, ed, ee, cM, W, g4, ef, cN, g5 int32
	var g6, g7, g8, g9, eg, ha, hb, eh, ei, hc, hd, he, hf, hg, hh, hi int32
	var ej, hj, hk, ek, hl, bc, bd, hm, hn, el, be, ho, em, hp, hq, en int32
	var cO, hr, hs, ht, hu, hv, hw, hx, eo, hy, hz, hA, ep, hB, y, hC int32
	var hD, hE, hF, eq, X, bf, hG, bg, hH, hI, bh, ar, as, hJ, hK, er int32
	var hL, bi, hM, es, hN, et, eu, bj, Y, bk, bl, hO, ev, ew, ex, ey int32
	var bm, bn, bo, bp, hP, ez, eA, eB, eC, eD, at, h, hQ, hR, hS, eE int32
	var bq, c, hT, hU, hV, cP, hW, br, hX, cQ, hY, eF, hZ, cR, eG, bs int32
	var v, h0, eH, h1, h2, h3, h4, h5, bt, h6, h7, h8, h9, cS, C, bu int32
	var eI, ia, ib, ic, id, ie, ig, ih, Z, ii, ij, eJ, ik, cT, D, il int32
	var im, in, au, io, eK, ip, eL, iq, ir, bv, is, it, cU, iu, iv, cV int32
	var iw, ix, iy, bw, iz, iA, iB, cW, iC, cX, iD, eM, iE, iF, av, aw int32
	var ax, iG, iH, iI, iJ, iK, iL, bx, iM, iN, iO, iP, iQ, eN, cY, iR int32
	var eO, iS, iT, iU, iV, iW, cZ, iX, iY, iZ, by, bz, eP, i0, z, i1 int32
	var i2, i3, i4, i5, i6, i7, ay, i8, eQ, i9, ja, az, jb, c0, jc, jd int32
	var c1, je, c2, bA, jf, jg, eR, jh, N, ji, jj, bB, jk, jl, jm, O int32
	var jn, jo, bC, jp, bD, jq, c3, aA, jr, js, jt, eS, ju, jv, eT, bE int32
	var jw, eU, aa, jx, bF, bG, bH, bI, jy, jz, jA, jB, jC, jD, c4, jE int32
	var jF, jG, eV, jH, aB, jI, eW, jJ, jK, jL, eX, jM, bJ, jN, jO, jP int32
	var bK, jQ, jR, jS, eY, eZ, e0, c5, e1, jT, e2, c6, c7, jU, bL, e3 int32
	var e4, e5, ab, ac, jV, jW, e6, jX, c8, c9, e7, e8, e9, jY, fa, fb int32
	var ad, ae, jZ, j0, fc, j1, da, db, fd, fe, ff, j2, fg, fh, fi, bM int32
	var bN, j3, j4, dc, fj, fk, j5, j6, fl, fm, dd, fn, de, j7, bO, j8 int32
	var fo, j9, ka, kb, kc, kd, bP, ke, kf, kg, kh, df, E, bQ, fp, ki int32
	var kj, kk, kl, km, kn, ko, af, kp, kq, fq, kr, dg, F, ks, kt, ku int32
	var aC, kv, fr, kw, fs, kx, ky, bR, kz, kA, dh, kB, kC, di, kD, kE int32
	var kF, bS, kG, kH, kI, dj, kJ, dk, kK, ft, kL, kM, aD, aE, aF, kN int32
	var kO, kP, kQ, kR, kS, bT, kT, kU, kV, kW, bU, aG, bV, kX, kY, fu int32
	var w, bW, fv, dl, aH, kZ, k0, bX, k1, dm, dn, fw, fx, do, ag, k2 int32
	var dp, k3, k4, k5, k6, k7, fy, k8, k9, fz, fA, la, lb, lc, ld, le int32
	var lf, lg, fB, lh, li, fC, lj, bY, bZ, lk, ll, fD, b0, lm, fE, ln int32
	var lo, fF, dq, lp, lq, lr, ls, lt, lu, lv, fG, lw, lx, ly, fH, lz int32
	var A, lA, lB, fI, lC, fJ, ah, b1, lD, b2, lE, lF, b3, aI, aJ, lG int32
	var lH, lI, b4, lJ, fK, lK, fL, fM, b5, ai, b6, b7, fN, lL, fO, dr int32
	var ds, b8, b9, ca, lM, fP, dt, du, fQ, dv, fR, lN, fS, dw, dx, dy int32
	var dz, lO, lP, dA, fT, fU, lQ, lR, fV, fW, fX, fY, aK, aL, cb, cc int32
	var lS, fZ, lT, cd, aM, lU, lV, lW, ce, lX, f0, f1, cf, cg, aN, ch int32
	var ci, cj, lY, lZ, f2, dB, dC, ck, dD, dE, l6, l7, cl, l8, dF, l9 int32
	var ma, mb, mc, md, aO, me, mf, mg, mh, mi, cm, dG, dH, f3, f4, mj int32
	var mk, ml, mm, mn, mo, mp, dI, mq, mr, f5, ms, aP, dJ, mt, f6, mu int32
	var mv, dK, mw, mx, my, f7, mz, mA, f8, f9, mB, mC, mD, mE, mF, mG int32
	var aQ, mH, mI, mJ, mK, mL, dL, P, G, x, Q, R, mM, cn, mN, mO int32
	var mP, co, mQ, cp, mR, ga, mS, mT, mU, mV, mW, cq, mX, mY, mZ, m0 int32
	var dM, H, cr, gb, m1, m2, m3, m4, m5, m6, m7, aj, m8, m9, gc, na int32
	var dN, I, nb, nc, nd, aR, ne, gd, nf, ge, ng, nh, cs, ni, nj, dO int32
	var nk, nl, dP, nm, nn, no, ct, np, nq, nr, dQ, ns, dR, nt, gf, nu int32
	var nv, aS, aT, aU, nw, nx, ny, nz, nA, nB, cu, nC, nD, nE, nF, nG int32
	var nH, cv, nI, dS, nJ, nK, nL, nM, nN, aV, nO, nP, nQ, nR, nS, cw int32
	var dT, dU, gg, gh, nT, nU, nV, nW, nX, nY, nZ, dV, n0, n1, gi, n2 int32
	var aW, dW, n3, gj, n4, n5, dX, n6, n7, n8, gk, n9, oa, gl, gm, ob int32
	var oc, od, oe, of, og, aX, oh, oi, oj, ok, ol, aY, ak, B, J, aZ int32
	var a0, om, dY, on, gn, oo, op, oq, or, os, cx, ot, ou, ov, ow, dZ int32
	var K, cy, gp, ox, oy, oz, oA, oB, oC, oD, al, oE, oF, gq, oG, d0 int32
	var L, oH, oI, oJ, a1, oK, gr, oL, gs, oM, oN, cz, oO, oP, d1, oQ int32
	var oR, d2, oS, oT, oU, cA, oV, oW, oX, d3, oY, d4, oZ, gt, o0, o1 int32
	var a2, a3, a4, o2, o3, o4, o5, o6, o7, cB, o8, o9, pa, pb, pc, pd int32
	var a5, pe, gu, gv, pf, gw, cC, pg, i, j, k, l, n, o, p, ph int32
	var pi, pj, pk, pl, pm, u, pn, po, pp int32
	var pq, gx, r, pr, ps, am, an, ao, gy, d5, cD, a6, a7, gz, cE, cF int64
	var d6, S, a8, q int64
	T = 0
	gA = m.G1
	if gA == 2 {
		goto K
	}
	cG = l0
	t = l1
	f = l2
	a9 = l3
	ap = l4
	U = l5
	cH = T
	d7 = T
	d8 = T
	d9 = T
	ea = T
	gx = 0
L:
	gQ = m.G1
	if gQ == 2 {
		goto M
	}
	g = T
N:
	gX = m.G1
	if gX == 0 {
		goto O
	}
	cI = d7
	d = d8
P:
	gZ = m.G1
	if gZ == 0 {
		goto Q
	}
	ec = cI
R:
	e = cG
	aq = cH
	cJ = ec
	ba = d9
	V = ea
	r = gx
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = m.G1
	if g0 != 0 {
		goto T
	}
	bb = cJ & 1
U:
	g1 = m.G1
	if g1 == 0 {
		goto V
	}
	cK = bb
W:
	g3 = m.G1
	if g3 == 0 {
		goto X
	}
	cM = cK
	W = ba
Y:
	g4 = m.G1
	ef = 0
	if base.B2i32(g4 == ef)|base.B2i32(g == ef) != 0 {
		goto Z
	}
	y = aq
aa:
	hC = m.G1
	if hC == 0 {
		goto ab
	}
	X = cM
	bf = V
ac:
	hG = m.G1
	if hG == 0 {
		goto ad
	}
	bh = y
	ar = W
	as = bf
ae:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(g == 1) != 0 {
		goto af
	}
	bi = bh
ag:
	hM = m.G1
	if hM == 0 {
		goto ah
	}
	et = bi
	eu = X
ai:
	bj = et
	Y = eu
	bk = ar
	bl = as
n:
	hO = m.G1
	if hO != 0 {
		goto aj
	}
	ev = e + 16
	if Y != 0 {
		goto ak
	}
	ew = ev
al:
	ex = ev
	ey = ew
am:
	bm = ex
	bn = bk
	bo = bl
	bp = ey
t:
	hP = m.G1
	if hP == 0 {
		goto an
	}
	eB = bp
ao:
	eC = bm
	eD = eB
	at = bn
	h = bo
ap:
	hQ = m.G1
	if hQ == 0 {
		goto aq
	}
	bq = eC
	c = eD
ar:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(g == 2) != 0 {
		goto as
	}
	cP = bq
at:
	hW = m.G1
	if hW != 0 {
		goto au
	}
	br = base.B2i32(cP == 0)
av:
	hX = m.G1
	if hX == 0 {
		goto aw
	}
	cQ = br
ax:
	hY = m.G1
	if hY == 0 {
		goto ay
	}
	bs = cQ
	v = at
az:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(g == 3) != 0 {
		goto aA
	}
aB:
	iQ = m.G1
	if iQ == 0 {
		goto aC
	}
	cY = bs
aD:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(g == 4) != 0 {
		goto aE
	}
	aB = cY
aF:
	jI = m.G1
	if aB != 0 {
		goto aG
	}
	eW = 1
aH:
	if eW == 0 {
		ad = aB
		ae = v
		goto aI
	}
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(g == 5) != 0 {
		goto aJ
	}
	eX = aB
aK:
	jM = m.G1
	if jM != 0 {
		goto aL
	}
	bJ = d + 12
aM:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(g == 6) != 0 {
		goto aN
	}
	bK = bJ
aO:
	jQ = m.G1
	if jQ == 0 {
		goto aP
	}
	e0 = bK
aQ:
	c5 = e0
	e1 = v
aR:
	jT = m.G1
	if jT == 0 {
		goto aS
	}
	c6 = c5
	c7 = e1
u:
	jU = m.G1
	if jU == 0 {
		goto aT
	}
	e4 = c6
	e5 = c7
aU:
	ab = e4
	ac = e5
aV:
	jV = m.G1
	if jV == 0 {
		goto aW
	}
	ad = ab
	ae = ac
aI:
	jZ = m.G1
	if jZ == 0 {
		goto aX
	}
	fi = e
	bM = ad
	bN = ae
	ao = r
aY:
	j3 = m.G1
	if j3 == 0 {
		goto aZ
	}
	dd = fi
	fn = bM
	de = bN
	d5 = ao
a0:
	j7 = m.G1
	if j7 != 0 {
		goto a1
	}
	bO = d + 12
a2:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(g == 7) != 0 {
		goto a3
	}
a4:
	bU = dd
	aG = bO
	bV = de
	cD = d5
o:
	kX = m.G1
	if kX == 0 {
		goto a5
	}
	fu = c
a6:
	w = bU
	bW = aG
	fv = fu
	dl = bV
	aH = h
	a6 = cD
a7:
	kZ = m.G1
	if kZ == 0 {
		goto a8
	}
	bX = fv
a9:
	k1 = m.G1
	if k1 == 0 {
		goto ba
	}
	do = bX
	ag = dl
bb:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(g == 8) != 0 {
		goto bc
	}
	A = bW
bd:
	lA = m.G1
	if lA == 0 {
		goto be
	}
	ah = do
	b1 = aH
bf:
	lD = m.G1
	if lD == 0 {
		goto bg
	}
	b3 = A
	aI = ag
	aJ = b1
bh:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(g == 9) != 0 {
		goto bi
	}
	b4 = b3
bj:
	lJ = m.G1
	if lJ == 0 {
		goto bk
	}
	fL = b4
	fM = ah
bl:
	b5 = fL
	ai = fM
	b6 = aI
	b7 = aJ
p:
	if ai != 0 {
		goto bm
	}
	fN = w + 16
bn:
	lL = m.G1
	if lL != 0 {
		goto bo
	}
	fO = fN
bp:
	dr = b5
	ds = ai
	b8 = b6
	b9 = b7
	ca = fO
v:
	lM = m.G1
	if lM == 0 {
		goto bq
	}
	fQ = ca
	dv = dr
	fR = ds
br:
	lN = m.G1
	if lN == 0 {
		a5 = dv
		goto g
	}
	fS = fQ
	dw = dv
	dx = fR
	dy = b8
	dz = b9
	a7 = a6
bs:
	lO = m.G1
	if lO == 0 {
		goto bt
	}
	fX = fS
bu:
	fY = fX
	aK = dw
	aL = dx
	cb = dy
	cc = dz
	cE = a7
bv:
	lS = m.G1
	if lS == 0 {
		goto bw
	}
	cd = fY
	aM = f
bx:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(g == 10) != 0 {
		goto by
	}
	ce = cd
bz:
	lX = m.G1
	if lX == 0 {
		goto bA
	}
	f1 = ce
bB:
	cf = f1
	cg = aM
	aN = aK
	ch = aL
	ci = cb
	cj = cc
	cF = cE
q:
	lY = m.G1
	if lY == 0 {
		goto bC
	}
	f2 = cf
	dB = cg
	dC = aN
	ck = ch
	dD = ci
	dE = cj
	d6 = cF
bD:
	l6 = m.G1
	if l6 == 0 {
		goto bE
	}
	cl = f2
bF:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(g == 11) != 0 {
		goto bG
	}
bH:
	mL = m.G1
	if mL == 0 {
		goto bI
	}
	dL = cl
	P = dB
	G = dC
	x = ck
	Q = dD
	R = dE
	S = d6
w:
	mM = m.G1
	if mM == 0 {
		goto bJ
	}
	cn = dL
bK:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(g == 12) != 0 {
		goto bL
	}
	co = cn
bM:
	mQ = m.G1
	if mQ == 0 {
		goto bN
	}
	cp = co
bO:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(g == 13) != 0 {
		goto bP
	}
bQ:
	nG = m.G1
	if nG == 0 {
		goto bR
	}
	cv = cp
bS:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(g == 14) != 0 {
		goto bT
	}
bU:
	ol = m.G1
	if ol == 0 {
		goto bV
	}
	aY = cv
	ak = P
	B = G
	J = x
	aZ = Q
	a0 = R
	a8 = S
h:
	om = m.G1
	if om != 0 {
		goto bW
	}
	dY = d + 12
bX:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(g == 15) != 0 {
		goto bY
	}
bZ:
	pc = m.G1
	if pc == 0 {
		goto b0
	}
	a5 = B
g:
	pe = m.G1
	if pe == 0 {
		goto b1
	}
b2:
	gv = a5
b3:
	pf = m.G1
	if pf != 0 {
		goto b4
	}
	gw = 10
b5:
	cC = gw
r:
	pg = m.G1
	if pg == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 52
	gE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(s)))
	gG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	gK = *(*int32)(unsafe.Add(a, uint32(s)+24))
	gL = *(*int32)(unsafe.Add(a, uint32(s)+28))
	gM = *(*int32)(unsafe.Add(a, uint32(s)+32))
	gN = *(*int32)(unsafe.Add(a, uint32(s)+36))
	gO = *(*int32)(unsafe.Add(a, uint32(s)+40))
	pq = *(*int64)(unsafe.Add(a, uint32(s)+44))
	gP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cG = gF
	t = gP
	f = gG
	a9 = gH
	ap = gI
	U = gJ
	cH = gK
	d7 = gL
	d8 = gM
	d9 = gN
	ea = gO
	gx = pq
	goto L
a:
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = p
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 4
	pm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(u)+44)) = q
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 52
	m.StepsLeft = b
	return 0
M:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	g = gW
	goto N
O:
	gY = m.G0
	eb = gY - 32
	m.G0 = eb
	cI = base.B2i32(cG&-3 == 0)
	d = eb
	goto P
Q:
	if cI != 0 {
		a5 = cH
		goto g
	}
	ec = 1
	goto R
T:
	bb = cJ
	goto U
V:
	if bb != 0 {
		eC = aq
		eD = bb
		at = ba
		h = V
		goto ap
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	cK = base.B2i32(g2&1 == 0)
	goto W
X:
	if cK == 0 {
		goto b7
	}
	ee = ba
b8:
	bm = aq
	bn = ee
	bo = V
	bp = e + 16
	goto t
b9:
	cM = ed
	W = cL
	goto Y
b7:
	cL = e + 96
	ed = *(*int32)(unsafe.Add(a, uint32(cL)))
	if ed != 0 {
		goto b9
	}
	ee = cL
	goto b8
Z:
	cN = 0
	g5 = m.G1
	if g5 == 2 {
		goto ca
	}
	eh = cN
	ei = cN
cb:
	hc = m.G1
	if hc == 2 {
		goto cc
	}
	ej = cN
cd:
	hj = m.G1
	if hj == 0 {
		goto ce
	}
	bc = eh
	bd = ei
cf:
	hm = m.G1
	if hm == 0 {
		goto cg
	}
	be = bc
ch:
	ho = m.G1
	em = 0
	if base.B2i32(ho == em)|base.B2i32(ej == em) != 0 {
		goto ci
	}
	en = be
cj:
	cO = en
x:
	hr = m.G1
	if hr == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	hB = m.G1
	if hB == 1 {
		i = e
		j = f
		k = aq
		l = cM
		n = W
		o = V
		q = r
		p = 0
		goto a
	}
	y = ep
	goto aa
ca:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 8
	g9 = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(eg)))
	hb = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	eh = ha
	ei = hb
	goto cb
cl:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = 0
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 4
	hx = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = be
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = bd
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 8
	ep = 0
	goto y
cc:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	ej = hi
	goto cd
ce:
	hk = m.G0
	ek = hk - 16
	m.G0 = ek
	hl = *(*int32)(unsafe.Add(a, _consts[56]))
	bc = hl
	bd = ek
	goto cf
cg:
	if bc == 0 {
		goto cm
	}
	hn = *(*int32)(unsafe.Add(a, _consts[57]))
	if hn == 0 {
		cO = bc
		goto x
	}
	el = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = el
	be = el
	goto ch
cm:
	cO = 18709248
	goto x
ci:
	m.StepsLeft = b - 1
	hp = Fn8865(m, be)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		goto cl
	}
	en = hp
	goto cj
ck:
	m.G0 = bd + 16
	ep = cO
	goto y
ab:
	if y == 0 {
		goto z
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(y+72))))
	if hD != 0 {
		goto z
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(y+73))))
	if hE == 0 {
		bm = y
		bn = W
		bo = V
		bp = e + 16
		goto t
	}
z:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	eq = 0
	X = eq
	bf = base.B2i32(hF&1 == eq)
	goto ac
ad:
	if bf != 0 {
		bj = y
		Y = X
		bk = W
		bl = bf
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	hH = base.B2i32(bg == 0)
	if bg == 0 {
		bj = y
		Y = X
		bk = bg
		bl = hH
		goto n
	}
	hI = *(*int32)(unsafe.Add(a, uint32(y)))
	bh = hI
	ar = bg
	as = d + 28
	goto ae
af:
	m.StepsLeft = b - 1
	hK = Fn7464(m, ar, bh, as)
	a = m.M
	b = m.StepsLeft
	er = 1
	hL = m.G1
	if hL == er {
		i = e
		j = f
		k = bh
		l = X
		n = ar
		o = as
		q = r
		p = er
		goto a
	}
	bi = hK
	goto ag
ah:
	es = base.B2i32(bi == 0)
	if bi == 0 {
		bj = es
		Y = X
		bk = ar
		bl = as
		goto n
	}
	hN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	et = es
	eu = hN
	goto ai
aj:
	ex = bj
	ey = Y
	goto am
ak:
	ew = Y
	goto al
an:
	ez = *(*int32)(unsafe.Add(a, uint32(bp+44)))
	eA = base.B2i32(ez != e)
	if ez != e {
		w = e
		bW = bm
		fv = eA
		dl = bn
		aH = bo
		a6 = r
		goto a7
	}
	eB = eA
	goto ao
aq:
	hR = *(*int32)(unsafe.Add(a, uint32(e)))
	if hR&31 == 28 {
		goto cn
	}
	eE = e
co:
	bq = d + 12
	c = eE
	goto ar
cn:
	hS = *(*int32)(unsafe.Add(a, uint32(e+4)))
	eE = hS
	goto co
as:
	m.StepsLeft = b - 1
	hU = Fn8548(m, c, t, bq)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		i = e
		j = f
		k = bq
		l = c
		n = at
		o = h
		q = r
		p = 2
		goto a
	}
	cP = hU
	goto at
au:
	br = cP
	goto av
aw:
	if br != 0 {
		bU = e
		aG = br
		bV = at
		cD = r
		goto o
	}
	cQ = base.B2i32(ap == 0)
	goto ax
ay:
	if cQ == 0 {
		goto cp
	}
cq:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eG = base.B2i32(cR != 10)
	if cR != 10 {
		ab = cR
		ac = eG
		goto aV
	}
	bs = d + 12
	v = eG
	goto az
cp:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	hZ = base.B2i32(eF == 1)
	if eF == 1 {
		c5 = hZ
		e1 = at
		goto aR
	}
	goto cq
aA:
	eH = 0
	h1 = m.G1
	if h1 == 2 {
		goto cr
	}
	cS = bs
	C = c
	bu = t
	eI = eH
cs:
	ia = m.G1
	if ia == 2 {
		goto ct
	}
	Z = eH
cu:
	ii = m.G1
	if ii == 0 {
		goto cv
	}
	cT = cS
	D = eI
cw:
	il = m.G1
	if il == 0 {
		goto cx
	}
	au = cT
cy:
	io = m.G1
	if au != 0 {
		goto cz
	}
	eK = 1
cA:
	if eK != 0 {
		goto cB
	}
	cV = au
cC:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(Z == 2) != 0 {
		goto cD
	}
	bw = cV
cE:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(Z == 3) != 0 {
		goto cF
	}
	cW = C
cG:
	iC = m.G1
	if iC == 0 {
		goto cH
	}
	cX = bw
cI:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(Z == 4) != 0 {
		goto cJ
	}
i:
	iF = m.G1
	if iF == 0 {
		goto cK
	}
A:
	iP = m.G1
	if iP == 1 {
		i = e
		j = f
		k = bs
		l = c
		n = v
		o = h
		q = r
		p = 3
		goto a
	}
	goto aB
cr:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 16
	h5 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(h5)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	h7 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	cS = h6
	C = h9
	bu = h7
	eI = h8
	goto cs
b:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = ax
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = av
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = D
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 16
	goto A
ct:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 4
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	Z = ih
	goto cu
cv:
	ij = m.G0
	eJ = ij - 32
	m.G0 = eJ
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+1)))
	cT = base.B2i32(ik&1 == 0)
	D = eJ
	goto cw
cx:
	if cT != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	im = Fn3998(m, 1)
	a = m.M
	b = m.StepsLeft
	if im == 0 {
		goto i
	}
	in = *(*int32)(unsafe.Add(a, _consts[58]))
	au = base.B2i32(C != in)
	goto cy
cz:
	eK = io
	goto cA
cB:
	ip = m.G1
	eL = 0
	if base.B2i32(ip == eL)|base.B2i32(Z == eL) != 0 {
		goto cL
	}
	bv = au
cM:
	is = m.G1
	if is == 0 {
		goto cN
	}
cO:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(Z == 1) != 0 {
		goto cP
	}
cQ:
	iv = m.G1
	if iv == 0 {
		goto i
	}
	cV = bv
	goto cC
cL:
	m.StepsLeft = b - 1
	iq = Fn7674(m, bu)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		av = au
		aw = C
		ax = 0
		goto b
	}
	bv = iq
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	goto cO
cP:
	cU = 1
	m.StepsLeft = b - 1
	Fn4004(m, cU, 16898483, D)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == cU {
		av = bv
		aw = C
		ax = cU
		goto b
	}
	goto cQ
cD:
	m.StepsLeft = b - 1
	ix = Fn8438(m, C)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		av = cV
		aw = C
		ax = 2
		goto b
	}
	bw = ix
	goto cE
cF:
	m.StepsLeft = b - 1
	iA = Fn7674(m, bu)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		av = bw
		aw = C
		ax = 3
		goto b
	}
	cW = iA
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bw
	cX = D + 16
	goto cI
cJ:
	eM = 1
	m.StepsLeft = b - 1
	Fn4004(m, eM, 16898513, cX)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == eM {
		av = cX
		aw = cW
		ax = 4
		goto b
	}
	goto i
cK:
	m.G0 = D + 32
	goto A
aC:
	eN = base.B2i32(c == 0)
	if c == 0 {
		bU = e
		aG = eN
		bV = v
		cD = r
		goto o
	}
	cY = eN
	goto aD
aE:
	eO = 0
	iS = m.G1
	if iS == 2 {
		goto cR
	}
	by = c
	bz = t
	eP = eO
cS:
	i0 = m.G1
	if i0 != 0 {
		goto cT
	}
	z = 0
cU:
	i1 = m.G1
	if i1 == 2 {
		goto cV
	}
	ay = eO
cW:
	i8 = m.G1
	eQ = 0
	if base.B2i32(i8 == eQ)|base.B2i32(ay == eQ) != 0 {
		goto cX
	}
	az = bz
cY:
	jb = m.G1
	if jb != 0 {
		goto cZ
	}
	c0 = base.B2i32(az == 0)
c0:
	jc = m.G1
	if jc == 0 {
		goto c1
	}
	c2 = c0
	bA = az
c2:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(ay == 1) != 0 {
		goto c3
	}
	N = c2
c4:
	ji = m.G1
	if ji == 0 {
		goto c5
	}
	bB = bA
c6:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(ay == 2) != 0 {
		goto c7
	}
	O = bB
c8:
	jn = m.G1
	if jn == 0 {
		goto c9
	}
	bC = z
da:
	jp = m.G1
	if jp == 0 {
		goto db
	}
	c3 = O
	aA = bC
dc:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(ay == 3) != 0 {
		goto dd
	}
	eS = c3
de:
	ju = m.G1
	if ju == 0 {
		goto df
	}
	eT = aA
dg:
	bE = eT
s:
	jw = m.G1
	if jw != 0 {
		goto dh
	}
	eU = 0
di:
	aa = eU
c:
	jx = m.G1
	if jx == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	jH = m.G1
	if jH == 1 {
		i = e
		j = f
		k = cY
		l = c
		n = v
		o = h
		q = r
		p = 4
		goto a
	}
	aB = eV
	goto aF
cR:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 12
	iW = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	iY = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	by = iX
	bz = iZ
	eP = iY
	goto cS
j:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = bI
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bF
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = bH
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 12
	eV = 0
	goto B
cT:
	z = eP
	goto cU
cV:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	ay = i7
	goto cW
cX:
	m.StepsLeft = b - 1
	i9 = Fn8522(m, by, bz)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		bF = by
		bG = bz
		bH = z
		bI = 0
		goto j
	}
	az = i9
	goto cY
cZ:
	c0 = by
	goto c0
c1:
	if c0 != 0 {
		aa = z
		goto c
	}
	jd = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if jd != 10 {
		aa = z
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(az+12)))
	je = base.B2i32(c1 == 0)
	if c1 == 0 {
		aa = z
		goto c
	}
	c2 = je
	bA = c1
	goto c2
c3:
	m.StepsLeft = b - 1
	jg = Fn4021(m, bA, 18088648)
	a = m.M
	b = m.StepsLeft
	eR = 1
	jh = m.G1
	if jh == eR {
		bF = c2
		bG = bA
		bH = z
		bI = eR
		goto j
	}
	N = jg
	goto c4
c5:
	jj = *(*int32)(unsafe.Add(a, uint32(N+8)))
	bB = jj
	goto c6
c7:
	m.StepsLeft = b - 1
	jl = Fn4021(m, bB, 18088712)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		bF = N
		bG = bB
		bH = z
		bI = 2
		goto j
	}
	O = jl
	goto c8
c9:
	if O == 0 {
		aa = z
		goto c
	}
	pr = *(*int64)(unsafe.Add(a, uint32(O+8)))
	jo = *(*int32)(unsafe.Add(a, _consts[46]))
	ps = *(*int64)(unsafe.Add(a, uint32(jo+192)))
	bC = base.B2i32(pr == ps)
	goto da
db:
	if bC == 0 {
		goto dk
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O+4)))
	jq = base.B2i32(bD == 2)
	if bD == 2 {
		bE = bD
		goto s
	}
	c3 = jq
	aA = bD
	goto dc
dk:
	*(*int64)(unsafe.Add(a, uint32(O+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(O+4))) = 2
	bE = bC
	goto s
dd:
	m.StepsLeft = b - 1
	js = Fn8025(m, aA)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		bF = N
		bG = c3
		bH = aA
		bI = 3
		goto j
	}
	eS = js
	goto de
df:
	if eS == 0 {
		bE = aA
		goto s
	}
	jv = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if jv != 10 {
		aa = N
		goto c
	}
	eT = N
	goto dg
dh:
	eU = bE
	goto di
dj:
	eV = aa
	goto B
aG:
	eW = jI
	goto aH
aJ:
	m.StepsLeft = b - 1
	jK = Fn8528(m, c, t)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		i = e
		j = f
		k = aB
		l = c
		n = v
		o = h
		q = r
		p = 5
		goto a
	}
	eX = jK
	goto aK
aL:
	bJ = eX
	goto aM
aN:
	m.StepsLeft = b - 1
	jO = Fn8548(m, c, t, bJ)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		i = e
		j = f
		k = bJ
		l = c
		n = v
		o = h
		q = r
		p = 6
		goto a
	}
	bK = jO
	goto aO
aP:
	jR = base.B2i32(bK == 0)
	if bK == 0 {
		bU = e
		aG = jR
		bV = v
		cD = r
		goto o
	}
	jS = base.B2i32(ap == 0)
	if ap == 0 {
		c6 = jS
		c7 = v
		goto u
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	eZ = base.B2i32(eY != 1)
	if eY != 1 {
		c6 = eZ
		c7 = v
		goto u
	}
	e0 = eZ
	goto aQ
aS:
	e2 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e2
	*(*int32)(unsafe.Add(a, uint32(e2+88))) = c
	gv = c5
	goto b3
aT:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e3 = base.B2i32(bL == 10)
	if bL == 10 {
		dd = e
		fn = bL
		de = e3
		d5 = r
		goto a0
	}
	e4 = bL
	e5 = e3
	goto aU
aW:
	am = *(*int64)(unsafe.Add(a, uint32(c+80)))
	jW = base.B2i32(am != 0)
	if am != 0 {
		fi = jW
		bM = ab
		bN = ac
		ao = am
		goto aY
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[45]))
	if e6 != 0 {
		aY = e6
		ak = f
		B = ab
		J = c
		aZ = ac
		a0 = h
		a8 = am
		goto h
	}
	jX = m.G0
	c8 = 16
	c9 = jX - c8
	m.G0 = c9
	e7 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+28)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+12)))
	jY = *(*int32)(unsafe.Add(a, uint32(e8+c8)))
	fa = *(*int32)(unsafe.Add(a, uint32(jY+32)))
	m.G0 = c9 + c8
	fb = base.B2i32(fa == e9)
	if fa == e9 {
		aY = fb
		ak = f
		B = ab
		J = c
		aZ = ac
		a0 = h
		a8 = am
		goto h
	}
	dL = fb
	P = f
	G = ab
	x = c
	Q = ac
	R = h
	S = am
	goto w
aX:
	if U != 0 {
		goto dl
	}
dm:
	an = *(*int64)(unsafe.Add(a, uint32(c+80)))
	j0 = base.B2i32(an != 0)
	if an != 0 {
		fS = j0
		dw = ad
		dx = c
		dy = ae
		dz = h
		a7 = an
		goto bs
	}
	fc = *(*int32)(unsafe.Add(a, _consts[45]))
	if fc != 0 {
		cf = fc
		cg = f
		aN = ad
		ch = c
		ci = ae
		cj = h
		cF = an
		goto q
	}
	j1 = m.G0
	da = 16
	db = j1 - da
	m.G0 = db
	fd = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(fd+28)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe+12)))
	j2 = *(*int32)(unsafe.Add(a, uint32(fe+da)))
	fg = *(*int32)(unsafe.Add(a, uint32(j2+32)))
	m.G0 = db + da
	fh = base.B2i32(fg == ff)
	if fg == ff {
		cf = fh
		cg = f
		aN = ad
		ch = c
		ci = ae
		cj = h
		cF = an
		goto q
	}
	fY = fh
	aK = ad
	aL = c
	cb = ae
	cc = h
	cE = an
	goto bv
dl:
	*(*int32)(unsafe.Add(a, uint32(U))) = c
	goto dm
aZ:
	j4 = m.G0
	dc = j4 - 16
	m.G0 = dc
	fj = *(*int32)(unsafe.Add(a, _consts[45]))
	if fj != 0 {
		goto dn
	}
	fk = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = fk
	j5 = *(*int32)(unsafe.Add(a, uint32(fk+28)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5+12)))
	fl = j6
do:
	gy = *(*int64)(unsafe.Add(a, uint32(fl+8)))
	m.G0 = dc + 16
	fm = base.B2i32(base.B2i32(ao == gy) == 0)
	if base.B2i32(ao == gy) == 0 {
		dL = fm
		P = f
		G = bM
		x = c
		Q = bN
		R = h
		S = ao
		goto w
	}
	aY = fm
	ak = f
	B = bM
	J = c
	aZ = bN
	a0 = h
	a8 = ao
	goto h
dn:
	fl = fj
	goto do
a1:
	bO = fn
	goto a2
a3:
	fo = 0
	j9 = m.G1
	if j9 == 2 {
		goto dp
	}
	df = bO
	E = c
	bQ = t
	fp = fo
dq:
	ki = m.G1
	if ki == 2 {
		goto dr
	}
	af = fo
ds:
	kp = m.G1
	if kp == 0 {
		goto dt
	}
	dg = df
	F = fp
du:
	ks = m.G1
	if ks == 0 {
		goto dv
	}
	aC = dg
dw:
	kv = m.G1
	if aC != 0 {
		goto dx
	}
	fr = 1
dy:
	if fr != 0 {
		goto dz
	}
	di = aC
dA:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(af == 2) != 0 {
		goto dB
	}
	bS = di
dC:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(af == 3) != 0 {
		goto dD
	}
	dj = E
dE:
	kJ = m.G1
	if kJ == 0 {
		goto dF
	}
	dk = bS
dG:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(af == 4) != 0 {
		goto dH
	}
k:
	kM = m.G1
	if kM == 0 {
		goto dI
	}
C:
	kW = m.G1
	if kW == 1 {
		i = dd
		j = f
		k = bO
		l = c
		n = de
		o = h
		q = d5
		p = 7
		goto a
	}
	goto a4
dp:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 16
	kd = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(kd)))
	ke = *(*int32)(unsafe.Add(a, uint32(bP)))
	kf = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	df = ke
	E = kh
	bQ = kf
	fp = kg
	goto dq
d:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = aF
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aD
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = F
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 16
	goto C
dr:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	af = ko
	goto ds
dt:
	kq = m.G0
	fq = kq - 32
	m.G0 = fq
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(df)+1)))
	dg = base.B2i32(kr&1 == 0)
	F = fq
	goto du
dv:
	if dg != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	kt = Fn3998(m, 1)
	a = m.M
	b = m.StepsLeft
	if kt == 0 {
		goto k
	}
	ku = *(*int32)(unsafe.Add(a, _consts[58]))
	aC = base.B2i32(E != ku)
	goto dw
dx:
	fr = kv
	goto dy
dz:
	kw = m.G1
	fs = 0
	if base.B2i32(kw == fs)|base.B2i32(af == fs) != 0 {
		goto dJ
	}
	bR = aC
dK:
	kz = m.G1
	if kz == 0 {
		goto dL
	}
dM:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(af == 1) != 0 {
		goto dN
	}
dO:
	kC = m.G1
	if kC == 0 {
		goto k
	}
	di = bR
	goto dA
dJ:
	m.StepsLeft = b - 1
	kx = Fn7674(m, bQ)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		aD = aC
		aE = E
		aF = 0
		goto d
	}
	bR = kx
	goto dK
dL:
	*(*int32)(unsafe.Add(a, uint32(F))) = bR
	goto dM
dN:
	dh = 1
	m.StepsLeft = b - 1
	Fn4004(m, dh, 16898483, F)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == dh {
		aD = bR
		aE = E
		aF = dh
		goto d
	}
	goto dO
dB:
	m.StepsLeft = b - 1
	kE = Fn8438(m, E)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		aD = di
		aE = E
		aF = 2
		goto d
	}
	bS = kE
	goto dC
dD:
	m.StepsLeft = b - 1
	kH = Fn7674(m, bQ)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		aD = bS
		aE = E
		aF = 3
		goto d
	}
	dj = kH
	goto dE
dF:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = dj
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bS
	dk = F + 16
	goto dG
dH:
	ft = 1
	m.StepsLeft = b - 1
	Fn4004(m, ft, 16898513, dk)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == ft {
		aD = dk
		aE = dj
		aF = 4
		goto d
	}
	goto k
dI:
	m.G0 = F + 32
	goto C
a5:
	kY = base.B2i32(a9 == 0)
	if a9 == 0 {
		a5 = aG
		goto g
	}
	fu = kY
	goto a6
a8:
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	bX = base.B2i32(k0&1 == 0)
	goto a9
ba:
	if bX == 0 {
		goto dP
	}
	fw = bX
	fx = dl
dQ:
	dr = bW
	ds = fw
	b8 = fx
	b9 = aH
	ca = w + 16
	goto v
dR:
	do = dn
	ag = dm
	goto bb
dP:
	dm = w + 96
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if dn != 0 {
		goto dR
	}
	fw = dn
	fx = dm
	goto dQ
bc:
	dp = 0
	k3 = m.G1
	if k3 == 2 {
		goto dS
	}
	fz = dp
	fA = dp
dT:
	la = m.G1
	if la == 2 {
		goto dU
	}
	fB = dp
dV:
	lh = m.G1
	if lh == 0 {
		goto dW
	}
	bY = fz
	bZ = fA
dX:
	lk = m.G1
	if lk == 0 {
		goto dY
	}
	b0 = bY
dZ:
	lm = m.G1
	fE = 0
	if base.B2i32(lm == fE)|base.B2i32(fB == fE) != 0 {
		goto d0
	}
	fF = b0
d1:
	dq = fF
D:
	lp = m.G1
	if lp == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lz = m.G1
	if lz == 1 {
		i = w
		j = f
		k = bW
		l = do
		n = ag
		o = aH
		q = a6
		p = 8
		goto a
	}
	A = fH
	goto bd
dS:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 8
	k7 = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(fy)))
	k9 = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	fz = k8
	fA = k9
	goto dT
d3:
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = 0
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 4
	lv = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = b0
	*(*int32)(unsafe.Add(a, uint32(fG)+4)) = bZ
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 8
	fH = 0
	goto E
dU:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 4
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	fB = lg
	goto dV
dW:
	li = m.G0
	fC = li - 16
	m.G0 = fC
	lj = *(*int32)(unsafe.Add(a, _consts[56]))
	bY = lj
	bZ = fC
	goto dX
dY:
	if bY == 0 {
		goto d4
	}
	ll = *(*int32)(unsafe.Add(a, _consts[57]))
	if ll == 0 {
		dq = bY
		goto D
	}
	fD = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = fD
	b0 = fD
	goto dZ
d4:
	dq = 18709248
	goto D
d0:
	m.StepsLeft = b - 1
	ln = Fn8865(m, b0)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		goto d3
	}
	fF = ln
	goto d1
d2:
	m.G0 = bZ + 16
	fH = dq
	goto E
be:
	if A == 0 {
		goto F
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(A+72))))
	if lB != 0 {
		goto F
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(A+73))))
	if fI == 0 {
		dr = A
		ds = fI
		b8 = ag
		b9 = aH
		ca = w + 16
		goto v
	}
F:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	fJ = 0
	ah = fJ
	b1 = base.B2i32(lC&1 == fJ)
	goto bf
bg:
	if b1 != 0 {
		b5 = A
		ai = ah
		b6 = ag
		b7 = b1
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	lE = base.B2i32(b2 == 0)
	if b2 == 0 {
		b5 = A
		ai = ah
		b6 = b2
		b7 = lE
		goto p
	}
	lF = *(*int32)(unsafe.Add(a, uint32(A)))
	b3 = lF
	aI = b2
	aJ = d + 12
	goto bh
bi:
	m.StepsLeft = b - 1
	lH = Fn7464(m, aI, b3, aJ)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		i = w
		j = f
		k = b3
		l = ah
		n = aI
		o = aJ
		q = a6
		p = 9
		goto a
	}
	b4 = lH
	goto bj
bk:
	fK = base.B2i32(b4 == 0)
	if b4 == 0 {
		b5 = fK
		ai = ah
		b6 = aI
		b7 = aJ
		goto p
	}
	lK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fL = fK
	fM = lK
	goto bl
bm:
	fN = ai
	goto bn
bo:
	fO = w
	goto bp
bq:
	fP = 0
	dt = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	du = dt & -3
	if du != 0 {
		e = dt
		aq = du
		cJ = fP
		ba = b8
		V = b9
		r = a6
		goto S
	}
	fQ = dt
	dv = du
	fR = fP
	goto br
bt:
	lP = m.G0
	dA = lP - 16
	m.G0 = dA
	fT = *(*int32)(unsafe.Add(a, _consts[45]))
	if fT != 0 {
		goto d5
	}
	fU = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = fU
	lQ = *(*int32)(unsafe.Add(a, uint32(fU+28)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ+12)))
	fV = lR
d6:
	gz = *(*int64)(unsafe.Add(a, uint32(fV+8)))
	m.G0 = dA + 16
	fW = base.B2i32(a7 == gz)
	if a7 == gz {
		cf = fW
		cg = f
		aN = dw
		ch = dx
		ci = dy
		cj = dz
		cF = a7
		goto q
	}
	fX = fW
	goto bu
d5:
	fV = fT
	goto d6
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 2
	fZ = 28
	lT = *(*int32)(unsafe.Add(a, uint32(aK+fZ)))
	cd = lT
	aM = d + fZ
	goto bx
by:
	m.StepsLeft = b - 1
	lV = Fn6702(m, aL, cd, aM)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		i = cd
		j = aM
		k = aK
		l = aL
		n = cb
		o = cc
		q = cE
		p = 10
		goto a
	}
	ce = lV
	goto bz
bA:
	f0 = base.B2i32(ce == 0)
	if ce == 0 {
		f2 = f0
		dB = aM
		dC = aK
		ck = aL
		dD = cb
		dE = cc
		d6 = cE
		goto bD
	}
	f1 = f0
	goto bB
bC:
	lZ = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	cC = lZ
	goto r
bE:
	l7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cl = l7
	goto bF
bG:
	dF = 0
	l9 = m.G1
	if l9 == 2 {
		goto d7
	}
	cm = ck
	dG = t
	dH = cl
	f3 = dF
	f4 = dF
d8:
	mj = m.G1
	if mj == 2 {
		goto d9
	}
	dI = dF
ea:
	mq = m.G1
	if mq == 0 {
		goto eb
	}
	aP = f3
	dJ = f4
ec:
	mt = m.G1
	f6 = 0
	if base.B2i32(mt == f6)|base.B2i32(dI == f6) != 0 {
		goto ed
	}
	dK = cm
ee:
	mw = m.G1
	if mw == 0 {
		goto ef
	}
eg:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(dI == 1) != 0 {
		goto eh
	}
ei:
	mA = m.G1
	if mA == 0 {
		goto ej
	}
ek:
	mK = m.G1
	if mK == 1 {
		i = cl
		j = dB
		k = dC
		l = ck
		n = dD
		o = dE
		q = d6
		p = 11
		goto a
	}
	goto bH
d7:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 20
	md = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(md)))
	me = *(*int32)(unsafe.Add(a, uint32(aO)))
	mf = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	mg = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	mh = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	mi = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cm = me
	dG = mi
	dH = mf
	f3 = mg
	f4 = mh
	goto d8
G:
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = f9
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 4
	mG = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f8
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = dJ
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 20
	goto ek
d9:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 4
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	dI = mp
	goto ea
eb:
	mr = m.G0
	f5 = mr - 16
	m.G0 = f5
	ms = *(*int32)(unsafe.Add(a, _consts[59]))
	aP = f5
	dJ = ms
	goto ec
ed:
	m.StepsLeft = b - 1
	mu = Fn8428(m, cm)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		f8 = cm
		f9 = 0
		goto G
	}
	dK = mu
	goto ee
ef:
	m.StepsLeft = b - 1
	mx = Fn7930(m, dG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = mx
	*(*int32)(unsafe.Add(a, uint32(aP))) = dK
	goto eg
eh:
	m.StepsLeft = b - 1
	Fn6673(m, dJ, dH, 16954480, aP)
	a = m.M
	b = m.StepsLeft
	f7 = 1
	mz = m.G1
	if mz == f7 {
		f8 = dK
		f9 = f7
		goto G
	}
	goto ei
ej:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 2
	cn = d + 28
	goto bK
bL:
	m.StepsLeft = b - 1
	mO = Fn6702(m, x, G, cn)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		i = cn
		j = P
		k = G
		l = x
		n = Q
		o = R
		q = S
		p = 12
		goto a
	}
	co = mO
	goto bM
bN:
	if co != 0 {
		aY = co
		ak = P
		B = G
		J = x
		aZ = Q
		a0 = R
		a8 = S
		goto h
	}
	cp = d + 12
	goto bO
bP:
	ga = 0
	mS = m.G1
	if mS == 2 {
		goto el
	}
	dM = cp
	H = x
	cr = t
	gb = ga
em:
	m1 = m.G1
	if m1 == 2 {
		goto en
	}
	aj = ga
eo:
	m8 = m.G1
	if m8 == 0 {
		goto ep
	}
	dN = dM
	I = gb
eq:
	nb = m.G1
	if nb == 0 {
		goto er
	}
	aR = dN
es:
	ne = m.G1
	if aR != 0 {
		goto et
	}
	gd = 1
eu:
	if gd != 0 {
		goto ev
	}
	dP = aR
ew:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(aj == 2) != 0 {
		goto ex
	}
	ct = dP
ey:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(aj == 3) != 0 {
		goto ez
	}
	dQ = H
eA:
	ns = m.G1
	if ns == 0 {
		goto eB
	}
	dR = ct
eC:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(aj == 4) != 0 {
		goto eD
	}
l:
	nv = m.G1
	if nv == 0 {
		goto eE
	}
H:
	nF = m.G1
	if nF == 1 {
		i = cp
		j = P
		k = G
		l = x
		n = Q
		o = R
		q = S
		p = 13
		goto a
	}
	goto bQ
el:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 16
	mW = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(mW)))
	mX = *(*int32)(unsafe.Add(a, uint32(cq)))
	mY = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	mZ = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	m0 = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	dM = mX
	H = m0
	cr = mY
	gb = mZ
	goto em
e:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = aU
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aS
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = I
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 16
	goto H
en:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 4
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	aj = m7
	goto eo
ep:
	m9 = m.G0
	gc = m9 - 32
	m.G0 = gc
	na = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+1)))
	dN = base.B2i32(na&1 == 0)
	I = gc
	goto eq
er:
	if dN != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	nc = Fn3998(m, 1)
	a = m.M
	b = m.StepsLeft
	if nc == 0 {
		goto l
	}
	nd = *(*int32)(unsafe.Add(a, _consts[58]))
	aR = base.B2i32(H != nd)
	goto es
et:
	gd = ne
	goto eu
ev:
	nf = m.G1
	ge = 0
	if base.B2i32(nf == ge)|base.B2i32(aj == ge) != 0 {
		goto eF
	}
	cs = aR
eG:
	ni = m.G1
	if ni == 0 {
		goto eH
	}
eI:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(aj == 1) != 0 {
		goto eJ
	}
eK:
	nl = m.G1
	if nl == 0 {
		goto l
	}
	dP = cs
	goto ew
eF:
	m.StepsLeft = b - 1
	ng = Fn7674(m, cr)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		aS = aR
		aT = H
		aU = 0
		goto e
	}
	cs = ng
	goto eG
eH:
	*(*int32)(unsafe.Add(a, uint32(I))) = cs
	goto eI
eJ:
	dO = 1
	m.StepsLeft = b - 1
	Fn4004(m, dO, 16898483, I)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == dO {
		aS = cs
		aT = H
		aU = dO
		goto e
	}
	goto eK
ex:
	m.StepsLeft = b - 1
	nn = Fn8438(m, H)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		aS = dP
		aT = H
		aU = 2
		goto e
	}
	ct = nn
	goto ey
ez:
	m.StepsLeft = b - 1
	nq = Fn7674(m, cr)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		aS = ct
		aT = H
		aU = 3
		goto e
	}
	dQ = nq
	goto eA
eB:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = dQ
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ct
	dR = I + 16
	goto eC
eD:
	gf = 1
	m.StepsLeft = b - 1
	Fn4004(m, gf, 16898513, dR)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == gf {
		aS = dR
		aT = dQ
		aU = 4
		goto e
	}
	goto l
eE:
	m.G0 = I + 32
	goto H
bR:
	nH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cv = nH
	goto bS
bT:
	dS = 0
	nJ = m.G1
	if nJ == 2 {
		goto eL
	}
	cw = x
	dT = t
	dU = cv
	gg = dS
	gh = dS
eM:
	nT = m.G1
	if nT == 2 {
		goto eN
	}
	dV = dS
eO:
	n0 = m.G1
	if n0 == 0 {
		goto eP
	}
	aW = gg
	dW = gh
eQ:
	n3 = m.G1
	gj = 0
	if base.B2i32(n3 == gj)|base.B2i32(dV == gj) != 0 {
		goto eR
	}
	dX = cw
eS:
	n6 = m.G1
	if n6 == 0 {
		goto eT
	}
eU:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(dV == 1) != 0 {
		goto eV
	}
eW:
	oa = m.G1
	if oa == 0 {
		goto eX
	}
eY:
	ok = m.G1
	if ok == 1 {
		i = cv
		j = P
		k = G
		l = x
		n = Q
		o = R
		q = S
		p = 14
		goto a
	}
	goto bU
eL:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 20
	nN = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(aV)))
	nP = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	nQ = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	nR = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	nS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cw = nO
	dT = nS
	dU = nP
	gg = nQ
	gh = nR
	goto eM
I:
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = gm
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 4
	og = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = gl
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = dW
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 20
	goto eY
eN:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 4
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	dV = nZ
	goto eO
eP:
	n1 = m.G0
	gi = n1 - 16
	m.G0 = gi
	n2 = *(*int32)(unsafe.Add(a, _consts[59]))
	aW = gi
	dW = n2
	goto eQ
eR:
	m.StepsLeft = b - 1
	n4 = Fn8428(m, cw)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		gl = cw
		gm = 0
		goto I
	}
	dX = n4
	goto eS
eT:
	m.StepsLeft = b - 1
	n7 = Fn7930(m, dT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = n7
	*(*int32)(unsafe.Add(a, uint32(aW))) = dX
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn6673(m, dW, dU, 16954480, aW)
	a = m.M
	b = m.StepsLeft
	gk = 1
	n9 = m.G1
	if n9 == gk {
		gl = dX
		gm = gk
		goto I
	}
	goto eW
eX:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	dY = aY
	goto bX
bY:
	gn = 0
	oo = m.G1
	if oo == 2 {
		goto eZ
	}
	dZ = dY
	K = J
	cy = t
	gp = gn
e0:
	ox = m.G1
	if ox == 2 {
		goto e1
	}
	al = gn
e2:
	oE = m.G1
	if oE == 0 {
		goto e3
	}
	d0 = dZ
	L = gp
e4:
	oH = m.G1
	if oH == 0 {
		goto e5
	}
	a1 = d0
e6:
	oK = m.G1
	if a1 != 0 {
		goto e7
	}
	gr = 1
e8:
	if gr != 0 {
		goto e9
	}
	d2 = a1
fa:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(al == 2) != 0 {
		goto fb
	}
	cA = d2
fc:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(al == 3) != 0 {
		goto fd
	}
	d3 = K
fe:
	oY = m.G1
	if oY == 0 {
		goto ff
	}
	d4 = cA
fg:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(al == 4) != 0 {
		goto fh
	}
m:
	o1 = m.G1
	if o1 == 0 {
		goto fi
	}
J:
	pb = m.G1
	if pb == 1 {
		i = dY
		j = ak
		k = B
		l = J
		n = aZ
		o = a0
		q = a8
		p = 15
		goto a
	}
	goto bZ
eZ:
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or - 16
	os = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(os)))
	ot = *(*int32)(unsafe.Add(a, uint32(cx)))
	ou = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	ov = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	ow = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	dZ = ot
	K = ow
	cy = ou
	gp = ov
	goto e0
f:
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = a4
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 + 4
	o7 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = a2
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = L
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 16
	goto J
e1:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 4
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	al = oD
	goto e2
e3:
	oF = m.G0
	gq = oF - 32
	m.G0 = gq
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+1)))
	d0 = base.B2i32(oG&1 == 0)
	L = gq
	goto e4
e5:
	if d0 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	oI = Fn3998(m, 1)
	a = m.M
	b = m.StepsLeft
	if oI == 0 {
		goto m
	}
	oJ = *(*int32)(unsafe.Add(a, _consts[58]))
	a1 = base.B2i32(K != oJ)
	goto e6
e7:
	gr = oK
	goto e8
e9:
	oL = m.G1
	gs = 0
	if base.B2i32(oL == gs)|base.B2i32(al == gs) != 0 {
		goto fj
	}
	cz = a1
fk:
	oO = m.G1
	if oO == 0 {
		goto fl
	}
fm:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(al == 1) != 0 {
		goto fn
	}
fo:
	oR = m.G1
	if oR == 0 {
		goto m
	}
	d2 = cz
	goto fa
fj:
	m.StepsLeft = b - 1
	oM = Fn7674(m, cy)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		a2 = a1
		a3 = K
		a4 = 0
		goto f
	}
	cz = oM
	goto fk
fl:
	*(*int32)(unsafe.Add(a, uint32(L))) = cz
	goto fm
fn:
	d1 = 1
	m.StepsLeft = b - 1
	Fn4004(m, d1, 16898483, L)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == d1 {
		a2 = cz
		a3 = K
		a4 = d1
		goto f
	}
	goto fo
fb:
	m.StepsLeft = b - 1
	oT = Fn8438(m, K)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		a2 = d2
		a3 = K
		a4 = 2
		goto f
	}
	cA = oT
	goto fc
fd:
	m.StepsLeft = b - 1
	oW = Fn7674(m, cy)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		a2 = cA
		a3 = K
		a4 = 3
		goto f
	}
	d3 = oW
	goto fe
ff:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = d3
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = cA
	d4 = L + 16
	goto fg
fh:
	gt = 1
	m.StepsLeft = b - 1
	Fn4004(m, gt, 16898513, d4)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == gt {
		a2 = d4
		a3 = d3
		a4 = 4
		goto f
	}
	goto m
fi:
	m.G0 = L + 32
	goto J
b0:
	if ak != 0 {
		goto fp
	}
fq:
	if U == 0 {
		cC = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = J
	cC = B
	goto r
fp:
	pd = *(*int32)(unsafe.Add(a, _consts[58]))
	if J == pd {
		a5 = B
		goto g
	}
	goto fq
b1:
	gu = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = gu
	*(*int32)(unsafe.Add(a, uint32(gu+88))) = 0
	goto b2
b4:
	gw = gv
	goto b5
b6:
	m.G0 = d + 32
	m.StepsLeft = b
	return cC
}
func Fn8530(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, gW, gX, gY, gZ, g0, w, g1, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, c, d0, aR, d1, d2, A, d3, d4, x, B, hb, hc, hd, he, hf int32
	var hg, hh, e, hi, hj, d5, cC, hk, hl, aS, u, aT, f, C, hm, d6 int32
	var aU, hn, ho, hp, hq, hr, aV, hs, ht, hu, hv, H, Z, ap, d7, hw int32
	var hx, hy, hz, hA, hB, hC, cD, hD, aa, hE, hF, d8, d9, ea, aW, aX int32
	var hG, cE, eb, hH, ec, hI, hJ, hK, ed, hL, ee, aY, aZ, hM, hN, cF int32
	var hO, ef, hP, hQ, eg, eh, ei, ej, hR, hS, hT, hU, hV, hW, a0, hX int32
	var hY, hZ, ek, h0, cG, h1, el, h2, h3, a1, h4, h5, em, en, aq, a2 int32
	var h6, eo, cH, h7, ep, ar, eq, er, cI, N, I, h8, a3, h9, ia, ib int32
	var ic, id, a4, ie, ig, ih, ii, ab, es, et, O, ij, ik, il, im, in int32
	var io, ip, as, iq, eu, ev, ew, ir, at, a5, is, ex, it, ey, iu, iv int32
	var cJ, iw, P, ix, iy, ez, iz, D, iA, ac, iB, iC, eA, eB, cK, a6 int32
	var a7, iD, a8, cL, cM, iE, iF, iG, eC, iH, eD, iI, eE, a9, ba, bb int32
	var iJ, iK, iL, bc, bd, be, bf, bg, iM, iN, iO, iP, iQ, iR, bh, iS int32
	var iT, iU, cN, eF, iV, E, iW, iX, bi, eG, bj, ad, iY, iZ, i0, cO int32
	var i1, ae, Q, R, S, T, i2, eH, i3, i4, i5, i6, i7, i8, i9, cP int32
	var ja, jb, jc, jd, je, jf, jg, jh, eI, ji, jj, eJ, jk, jl, jm, jn int32
	var jo, jp, jq, eK, jr, js, jt, ju, jv, eL, jw, bk, jx, jy, jz, eM int32
	var eN, eO, r, cQ, eP, jA, eQ, jB, jC, bl, au, s, jD, jE, jF, d int32
	var jG, bm, jH, jI, jJ, jK, jL, av, bn, F, t, jM, jN, cR, aw, eR int32
	var ax, bo, jO, eS, cS, jP, eT, cT, eU, eV, jQ, bp, cU, jR, bq, jS int32
	var jT, jU, jV, jW, br, jX, jY, jZ, j0, af, eW, eX, U, j1, j2, j3 int32
	var j4, j5, j6, j7, ay, j8, eY, eZ, e0, j9, az, bs, ka, e1, kb, e2 int32
	var kc, kd, cV, ke, V, kf, kg, e3, kh, G, ki, ag, kj, kk, e4, e5 int32
	var cW, bt, bu, kl, bv, cX, cY, km, kn, ko, e6, kp, e7, kq, e8, bw int32
	var bx, by, kr, ks, kt, bz, bA, bB, bC, bD, ku, kv, kw, kx, ky, kz int32
	var bE, kA, kB, kC, cZ, kD, bF, kE, c0, e9, bG, bH, kF, c1, kG, kH int32
	var kI, kJ, kK, fa, kL, kM, fb, fc, kN, kO, kP, kQ, kR, kS, kT, fd int32
	var kU, kV, fe, kW, bI, bJ, kX, kY, ff, bK, kZ, fg, k0, k1, fh, c2 int32
	var k2, k3, k4, k5, k6, k7, k8, fi, k9, la, lb, fj, lc, aA, ld, fk int32
	var fl, J, bL, le, lf, fm, fn, fo, fp, aB, c3, aC, lg, fq, lh, c4 int32
	var fr, bM, bN, bO, li, c5, bP, fs, lj, lk, bQ, bR, ll, lm, ln, c6 int32
	var lo, lp, bS, ft, fu, fv, fw, fx, fy, ah, W, c7, lq, fz, bT, ai int32
	var lr, ls, bU, lt, bV, lu, aD, lv, lw, lx, ly, lz, bW, lA, lB, lC int32
	var lD, bX, fA, fB, fC, lE, lF, lG, lH, lI, lJ, lK, fD, lL, lM, c8 int32
	var fE, fF, fG, fH, fI, lN, bY, lO, fJ, bZ, fK, b0, lP, fL, lQ, fM int32
	var fN, fO, fP, fQ, lR, c9, da, lS, fR, lT, lU, lV, lW, lX, lY, lZ int32
	var l1, b1, l2, l3, l4, l5, fS, l6, db, dc, b2, fT, fU, fV, fW, fX int32
	var dd, fY, fZ, de, f0, f1, df, f2, f3, l7, aE, l8, b3, l9, ma, dg int32
	var mb, f4, mc, md, aj, me, b4, mf, mg, b5, b6, y, mh, b7, mi, aF int32
	var mj, mk, ml, mm, mn, b8, mo, mp, mq, mr, b9, f5, f6, f7, ms, mt int32
	var mu, mv, mw, mx, my, f8, mz, mA, dh, f9, ga, gb, gc, gd, mB, ca int32
	var mC, ge, cb, gf, cc, mD, gg, mE, gh, gi, gj, gk, gl, mF, di, dj int32
	var mG, gm, mH, mI, mJ, mK, mL, mM, mN, mO, cd, mP, mQ, mR, mS, mT int32
	var gn, mU, gp, gq, gr, X, mV, mW, mX, ce, cf, mY, dk, dl, mZ, m0 int32
	var dm, m1, m2, gs, dn, cg, ch, ak, m3, do, dp, m4, m5, dq, m6, dr int32
	var gt, m7, m8, ci, ds, m9, na, nb, nc, nd, ne, nf, ng, cj, nh, ni int32
	var nj, nk, nl, nm, nn, no, gu, np, nq, nr, ns, nt, nu, gv, nv, nw int32
	var nx, ny, nz, nA, nB, gw, gx, gy, ck, nC, nD, dt, nE, gz, nF, gA int32
	var gB, gC, aG, aH, al, aI, nG, gD, nH, gE, gF, gG, du, cl, cm, cn int32
	var nI, nJ, nK, co, aJ, nL, nM, nN, gH, nO, gI, nP, nQ, gJ, nR, dv int32
	var cp, am, Y, aK, nS, nT, dw, dx, nU, cq, nV, nW, nX, nY, nZ, aL int32
	var n0, n1, n2, n3, n4, aM, an, gK, gL, dy, n5, n6, n7, n8, n9, oa int32
	var ob, cr, oc, od, gM, oe, of, dz, K, og, cs, oh, gN, oi, oj, ct int32
	var ok, ol, cu, om, on, gO, oo, dA, op, oq, or, dB, dC, dD, os, gP int32
	var ot, ou, ov, dE, dF, dG, dH, dI, ow, ox, oy, oz, oA, oB, aN, oC int32
	var oD, oE, oF, oG, dJ, oH, oI, dK, cv, dL, oJ, cw, oK, oL, oM, oN int32
	var oO, aO, oP, oQ, oR, oS, oT, aP, ao, gQ, gR, dM, oU, oV, oW, oX int32
	var oY, oZ, o0, cx, o1, o2, gS, o3, o4, dN, L, o5, cy, o6, gT, o7 int32
	var o8, cz, o9, pa, cA, pb, pc, gU, pd, dO, pe, pf, pg, dP, dQ, dR int32
	var ph, gV, pi, pj, pk, dS, dT, dU, dV, dW, pl, pm, pn, po, pp, pq int32
	var aQ, pr, ps, pt, pu, pv, dX, dY, cB, pw, px, py, dZ, pz, g, h int32
	var i, j, k, l, n, o, p, q, pA, pB, pC, pD, pE, pF, z, pG int32
	var pH, pI int32
	_, _ = ot, pi
	v = 0
	gW = m.G1
	if gW == 2 {
		goto Q
	}
	c = l0
	d0 = v
	aR = v
	d1 = v
	d2 = v
	A = v
	d3 = v
	d4 = v
	x = v
	B = v
R:
	hb = m.G1
	if hb == 2 {
		goto S
	}
	e = v
T:
	hi = m.G1
	if hi == 0 {
		goto U
	}
	aS = d0
	u = d1
	aT = d2
	f = d3
	C = d4
V:
	hm = m.G1
	d6 = 0
	if base.B2i32(hm == d6)|base.B2i32(e == d6) != 0 {
		goto W
	}
	cG = aS
X:
	h1 = m.G1
	if h1 == 0 {
		goto Y
	}
	a1 = cG
Z:
	h4 = m.G1
	if h4 == 0 {
		goto aa
	}
	cI = a1
	N = aR
	I = aT
ab:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 1) != 0 {
		goto ac
	}
	E = u
ad:
	iW = m.G1
	if iW == 0 {
		goto ae
	}
	bj = cI
	ad = C
af:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(e == 2) != 0 {
		goto ag
	}
	cO = E
ah:
	i1 = m.G1
	if i1 == 0 {
		eN = bj
		eO = N
		r = cO
		cQ = I
		eP = ad
		goto ai
	}
	ae = bj
	Q = N
	R = cO
	S = I
	T = ad
b:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(e == 3) != 0 {
		goto aj
	}
	bk = ae
ak:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(e == 4) != 0 {
		goto al
	}
	eM = R
am:
	eN = bk
	eO = Q
	r = eM
	cQ = S
	eP = T
ai:
	jA = m.G1
	if jA == 0 {
		goto an
	}
	bl = eN
	au = eO
	s = eP
ao:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(e == 5) != 0 {
		goto ap
	}
	d = cQ
aq:
	jG = m.G1
	if jG != 0 {
		goto ar
	}
	bm = base.B2i32(d == 0)
as:
	jH = m.G1
	if jH == 0 {
		goto at
	}
	av = bm
	bn = au
	F = A
	t = B
au:
	jM = m.G1
	if jM == 0 {
		goto av
	}
	bp = bn
	cU = x
aw:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(e == 6) != 0 {
		goto ax
	}
	bF = bp
ay:
	kE = m.G1
	if kE == 0 {
		goto az
	}
	e9 = cU
aA:
	bG = bF
	bH = e9
o:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(e == 7) != 0 {
		goto aB
	}
	aA = bG
aC:
	ld = m.G1
	if ld == 0 {
		goto aD
	}
	fl = bH
aE:
	J = aA
	bL = fl
aF:
	le = m.G1
	if le == 0 {
		goto aG
	}
	fo = av
	fp = J
aH:
	aB = fo
	c3 = fp
	aC = bL
p:
	lg = m.G1
	if lg == 0 {
		goto aI
	}
	fr = c3
aJ:
	bM = aB
	bN = fr
	bO = aC
q:
	li = m.G1
	if li == 0 {
		fy = bM
		ah = bN
		W = bO
		c7 = F + 16
		goto aK
	}
	c5 = bM
	bP = bN
	fs = bO
aL:
	lj = m.G1
	if lj == 0 {
		goto aM
	}
	bQ = c5
	bR = fs
aN:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(e == 8) != 0 {
		goto aO
	}
	c6 = bP
aP:
	lo = m.G1
	if lo != 0 {
		goto aQ
	}
	lp = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if c6 != 0 {
		goto aR
	}
	bS = 0
aS:
	ft = F + 16
	if bS != 0 {
		goto aT
	}
	fu = ft
aU:
	fv = ft
	fw = bS
	fx = fu
aV:
	fy = fv
	ah = fw
	W = bR
	c7 = fx
aK:
	lq = m.G1
	if lq == 0 {
		goto aW
	}
	bT = fy
	ai = c7
aX:
	lr = m.G1
	if lr == 0 {
		goto aY
	}
	bU = bT
aZ:
	lt = m.G1
	if lt == 0 {
		goto a0
	}
	bV = bU
a1:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(e == 9) != 0 {
		goto a2
	}
a3:
	fS = bV
a4:
	l6 = m.G1
	if l6 == 0 {
		goto a5
	}
	b5 = fS
	b6 = ah
	y = ai
a6:
	mh = m.G1
	if mh == 0 {
		goto a7
	}
	b7 = b5
a8:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(e == 10) != 0 {
		goto a9
	}
ba:
	mT = m.G1
	if mT == 0 {
		goto bb
	}
	gp = b7
	gq = b6
bc:
	gr = gp
	X = gq
bd:
	mV = m.G1
	if mV == 0 {
		goto be
	}
	ce = gr
	cf = r
bf:
	mY = m.G1
	if mY == 0 {
		goto bg
	}
	dl = ce
bh:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(e == 11) != 0 {
		goto bi
	}
bj:
	dm = dl
r:
	m1 = m.G1
	if m1 == 0 {
		goto bk
	}
	cg = dm
	ch = X
	ak = cf
bl:
	m3 = m.G1
	if m3 == 0 {
		goto bm
	}
	dp = cg
bn:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(e == 12) != 0 {
		goto bo
	}
bp:
	dq = dp
s:
	m6 = m.G1
	if m6 == 0 {
		goto bq
	}
	ci = dq
	ds = ch
br:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(e == 13) != 0 {
		goto bs
	}
bt:
	nB = m.G1
	if nB == 0 {
		goto bu
	}
	gB = ci
	gC = ak
bv:
	aG = gB
	aH = ds
	al = gC
	aI = y
c:
	nG = m.G1
	if nG == 0 {
		goto bw
	}
	gE = aG
bx:
	gF = gE
	gG = aH
	du = al
	cl = aI
	cm = W
	cn = t
by:
	nI = m.G1
	if nI == 0 {
		goto bz
	}
	co = gF
	aJ = gG
bA:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(e == 14) != 0 {
		goto bB
	}
	gH = co
bC:
	nO = m.G1
	if nO == 0 {
		goto bD
	}
	dv = c
	cp = gH
	am = du
	Y = d
	aK = s
bE:
	nS = m.G1
	if nS == 0 {
		goto bF
	}
	dx = dv
bG:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(e == 15) != 0 {
		goto bH
	}
bI:
	oG = m.G1
	if oG == 0 {
		goto bJ
	}
	dJ = dx
bK:
	oH = m.G1
	if oH == 0 {
		goto bL
	}
	cv = dJ
	dL = Y
bM:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(e == 16) != 0 {
		goto bN
	}
bO:
	pv = m.G1
	if pv == 0 {
		goto bP
	}
	dX = cv
	dY = am
	cB = dL
t:
	pw = m.G1
	if pw == 0 {
		goto bQ
	}
bR:
	dZ = dY
u:
	pz = m.G1
	if pz == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 40
	g0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(w)))
	g2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	g6 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	g7 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	g8 = *(*int32)(unsafe.Add(a, uint32(w)+36))
	g9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = g1
	d0 = g9
	aR = ha
	d1 = g2
	d2 = g3
	A = g4
	d3 = g5
	d4 = g6
	x = g7
	B = g8
	goto R
a:
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = q
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE + 4
	pF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = p
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI + 40
	m.StepsLeft = b
	return 0
S:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	e = hh
	goto T
U:
	hj = m.G0
	d5 = hj - 48
	m.G0 = d5
	cC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	hk = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	hl = *(*int32)(unsafe.Add(a, uint32(cC+8)))
	aS = hl
	u = hk
	aT = cC
	f = d5
	C = c + 20
	goto V
W:
	aU = 0
	hn = m.G1
	if hn == 2 {
		goto bT
	}
	H = aS
	Z = 18088712
	ap = aU
	d7 = aU
bU:
	hw = m.G1
	if hw == 2 {
		goto bV
	}
	cD = aU
bW:
	hD = m.G1
	if hD != 0 {
		goto bX
	}
	aa = base.B2i32(H == 0)
bY:
	hE = m.G1
	if hE == 0 {
		goto bZ
	}
	ea = aU
	aW = ap
	aX = aa
b0:
	hG = m.G1
	if hG == 0 {
		goto b1
	}
b2:
	hH = m.G1
	ec = 0
	if base.B2i32(hH == ec)|base.B2i32(cD == ec) != 0 {
		goto b3
	}
b4:
	hJ = m.G1
	if hJ == 0 {
		goto b5
	}
b6:
	hK = m.G1
	if hK == 0 {
		goto b7
	}
	aY = aW
	aZ = aX
h:
	hM = m.G1
	if hM == 0 {
		goto b8
	}
	cF = Z
b9:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(cD == 1) != 0 {
		goto ca
	}
cb:
	hQ = m.G1
	if hQ == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	h0 = m.G1
	if h0 == 1 {
		g = c
		h = aS
		i = aR
		j = u
		k = aT
		l = A
		n = C
		o = x
		p = B
		q = 0
		goto a
	}
	cG = ek
	goto X
bT:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 16
	hr = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, uint32(aV)))
	ht = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	H = hs
	Z = ht
	ap = hv
	d7 = hu
	goto bU
w:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = ej
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = H
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = eh
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 16
	ek = 0
	goto v
bV:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	cD = hC
	goto bW
bX:
	aa = d7
	goto bY
bZ:
	if aa != 0 {
		aY = ap
		aZ = aa
		goto h
	}
	if H&3 != 0 {
		aY = ap
		aZ = aa
		goto h
	}
	hF = *(*int32)(unsafe.Add(a, uint32(H)))
	if hF&31 != 12 {
		aY = ap
		aZ = aa
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(H+16)))
	d9 = d8 & -2
	ea = d9
	aW = d8
	aX = d9
	goto b0
b1:
	cE = ea
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == cE {
		goto b6
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cE+52)))
	if eb != 0 {
		cE = eb
		goto cd
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn4019(m, aX, Z)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		eg = Z
		eh = aW
		ei = aX
		ej = 0
		goto w
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	ed = H + 20
	if aW&1 != 0 {
		goto ce
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = hL
cf:
	ek = ee
	goto v
ce:
	ee = ed
	goto cf
b8:
	hN = *(*int32)(unsafe.Add(a, uint32(Z)))
	cF = hN
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn4020(m, H, cF)
	a = m.M
	b = m.StepsLeft
	ef = 1
	hP = m.G1
	if hP == ef {
		eg = cF
		eh = aY
		ei = aZ
		ej = ef
		goto w
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(C))) = cG
	el = *(*int32)(unsafe.Add(a, _consts[46]))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(el)+uint32(_consts[60]))))
	if h2 == 1 {
		goto cg
	}
ch:
	h3 = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	a1 = base.B2i32(h3 != 1)
	goto Z
cg:
	base.MemoryFill(m, el+744, int32(0), int32(4093))
	goto ch
aa:
	if a1 != 0 {
		ae = a1
		Q = aR
		R = u
		S = aT
		T = C
		goto b
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(C)))
	em = *(*int32)(unsafe.Add(a, uint32(h5)))
	if u == 0 {
		goto x
	}
	if u&3 != 0 {
		goto x
	}
	aq = u + 4
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if a2 == 0 {
		goto ci
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if h6&8220 != 0 {
		goto cj
	}
	ep = a2
ck:
	ar = ep
cl:
	eq = *(*int32)(unsafe.Add(a, _consts[62]))
	er = base.B2i32(ar != eq)
	if ar != eq {
		ae = er
		Q = ar
		R = u
		S = em
		T = C
		goto b
	}
	cI = er
	N = ar
	I = em
	goto ab
x:
	switch u {
	case 0:
		aq = 18725124
		goto d
	default:
	case 2:
		goto cm
	case 6:
		goto cn
	}
	if u&1 != 0 {
		goto co
	}
	en = 18726620
cp:
	aq = en
	goto d
cn:
	aq = 18725120
	goto d
cm:
	aq = 18725116
	goto d
co:
	en = 18725052
	goto cp
ci:
	ar = 0
	goto cl
cj:
	eo = a2
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(eo+20)))
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(cH))))
	if h7&8220 != 0 {
		eo = cH
		goto cq
	}
	ep = cH
	goto ck
ac:
	a3 = 0
	h9 = m.G1
	if h9 == 2 {
		goto cr
	}
	ab = u
	es = a3
	et = a3
	O = a3
cs:
	ij = m.G1
	if ij == 2 {
		goto ct
	}
	as = a3
cu:
	iq = m.G1
	if iq == 0 {
		goto cv
	}
	at = es
	a5 = et
cw:
	is = m.G1
	if at != 0 {
		goto cx
	}
	ex = 1
cy:
	if ex != 0 {
		goto cz
	}
	P = at
cA:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(as == 1) != 0 {
		goto cB
	}
	D = ab
cC:
	iA = m.G1
	if iA != 0 {
		goto cD
	}
	ac = base.B2i32(D == 0)
cE:
	iB = m.G1
	if iB == 0 {
		goto cF
	}
	cK = P
	a6 = ac
	a7 = O
cG:
	iD = m.G1
	if iD == 0 {
		goto cH
	}
	cM = cK
cI:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(as == 2) != 0 {
		goto cJ
	}
cK:
	iG = m.G1
	if iG == 0 {
		goto cL
	}
	eC = cM
cM:
	iH = m.G1
	if iH == 0 {
		goto cN
	}
	a9 = eC
	ba = a6
	bb = a7
i:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(as == 3) != 0 {
		goto cO
	}
cP:
	iL = m.G1
	if iL == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eF = 1
	iV = m.G1
	if iV == eF {
		g = c
		h = cI
		i = N
		j = u
		k = I
		l = A
		n = C
		o = x
		p = B
		q = eF
		goto a
	}
	E = cN
	goto ad
cr:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 16
	id = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(a4)))
	ig = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ab = ie
	es = ii
	et = ig
	O = ih
	goto cs
e:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = bg
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bc
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = bf
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 16
	cN = 0
	goto j
ct:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	as = ip
	goto cu
cv:
	eu = base.B2i32(ab != 2)
	if eu != 0 {
		ir = *(*int32)(unsafe.Add(a, _consts[63]))
		at = ir
		a5 = eu
		goto cw
	}
	ev = *(*int32)(unsafe.Add(a, _consts[56]))
	if ev != 0 {
		goto cR
	}
	ew = 18709248
cS:
	cN = ew
	goto j
cR:
	ew = ev
	goto cS
cx:
	ex = is
	goto cy
cz:
	it = m.G1
	ey = 0
	if base.B2i32(it == ey)|base.B2i32(as == ey) != 0 {
		goto cT
	}
	cJ = at
cU:
	iw = m.G1
	if iw == 0 {
		goto cV
	}
cW:
	P = cJ
	goto cA
cT:
	m.StepsLeft = b - 1
	iu = Fn7939(m, 16912430, 13)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		bc = ab
		bd = at
		be = a5
		bf = O
		bg = 0
		goto e
	}
	cJ = iu
	goto cU
cV:
	*(*int32)(unsafe.Add(a, _consts[63])) = cJ
	goto cW
cB:
	m.StepsLeft = b - 1
	iy = Fn8487(m, ab, P)
	a = m.M
	b = m.StepsLeft
	ez = 1
	iz = m.G1
	if iz == ez {
		bc = ab
		bd = P
		be = a5
		bf = O
		bg = ez
		goto e
	}
	D = iy
	goto cC
cD:
	ac = a5
	goto cE
cF:
	if ac != 0 {
		a9 = P
		ba = ac
		bb = O
		goto i
	}
	if D&3 != 0 {
		a9 = P
		ba = ac
		bb = O
		goto i
	}
	iC = *(*int32)(unsafe.Add(a, uint32(D)))
	if iC&31 != 12 {
		a9 = P
		ba = ac
		bb = O
		goto i
	}
	eA = *(*int32)(unsafe.Add(a, uint32(D+16)))
	eB = eA & -2
	cK = eB
	a6 = eB
	a7 = eA
	goto cG
cH:
	a8 = cK
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 == 17965596 {
		eC = a8
		goto cM
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a8+52)))
	if cL != 0 {
		a8 = cL
		goto cX
	}
	cM = cL
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn4019(m, a6, 17965596)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		bc = D
		bd = cM
		be = a6
		bf = a7
		bg = 2
		goto e
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	eD = D + 20
	if a7&1 != 0 {
		goto cY
	}
	iI = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = iI
cZ:
	cN = eE
	goto j
cY:
	eE = eD
	goto cZ
cO:
	m.StepsLeft = b - 1
	Fn4020(m, D, 16778438)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		bc = D
		bd = a9
		be = ba
		bf = bb
		bg = 3
		goto e
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	iX = base.B2i32(E == 0)
	if E == 0 {
		ae = iX
		Q = N
		R = E
		S = I
		T = C
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E+8)))
	eG = base.B2i32(bi == 0)
	if bi == 0 {
		ae = eG
		Q = N
		R = E
		S = I
		T = bi
		goto b
	}
	bj = eG
	ad = bi
	goto af
ag:
	m.StepsLeft = b - 1
	iZ = Fn8863(m, ad, 4677, ad, c, I, E)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		g = c
		h = bj
		i = N
		j = E
		k = I
		l = A
		n = ad
		o = x
		p = B
		q = 2
		goto a
	}
	cO = iZ
	goto ah
aj:
	eH = 0
	i3 = m.G1
	if i3 == 2 {
		goto c0
	}
	cP = eH
c1:
	ja = m.G1
	jb = m.G1
	if jb == 2 {
		goto c2
	}
	eI = eH
c3:
	if base.B2i32(ja == 0)|base.B2i32(eI == 0) != 0 {
		goto c4
	}
	eJ = cP
c5:
	jk = m.G1
	if jk == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jw = m.G1
	if jw == 1 {
		g = c
		h = ae
		i = Q
		j = R
		k = S
		l = A
		n = T
		o = x
		p = B
		q = 3
		goto a
	}
	bk = eL
	goto ak
c0:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	cP = i9
	goto c1
c7:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = 0
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	eK = 4
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + eK
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = cP
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + eK
	eL = 0
	goto y
c2:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 4
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	eI = jh
	goto c3
c4:
	m.StepsLeft = b - 1
	ji = Fn3354(m)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		goto c7
	}
	eJ = ji
	goto c5
c6:
	jl = *(*int32)(unsafe.Add(a, uint32(eJ+8)))
	eL = jl
	goto y
al:
	m.StepsLeft = b - 1
	jy = Fn8532(m, bk, c)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		g = c
		h = bk
		i = Q
		j = R
		k = S
		l = A
		n = T
		o = x
		p = B
		q = 4
		goto a
	}
	eM = jy
	goto am
an:
	eQ = c + 4
	jB = *(*int32)(unsafe.Add(a, uint32(eQ)))
	jC = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = jB
	au = jC
	s = eQ
	goto ao
ap:
	m.StepsLeft = b - 1
	jE = Fn8522(m, au, bl)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		g = c
		h = bl
		i = au
		j = r
		k = cQ
		l = A
		n = s
		o = x
		p = B
		q = 5
		goto a
	}
	d = jE
	goto aq
ar:
	bm = bl
	goto as
at:
	if bm != 0 {
		gF = bm
		gG = au
		du = r
		cl = A
		cm = x
		cn = B
		goto by
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if jI != 10 {
		dX = c
		dY = r
		cB = d
		goto t
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jK = *(*int32)(unsafe.Add(a, uint32(c)))
	jL = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	av = 0
	bn = base.B2i32(jL != 1)
	F = jK
	t = jJ
	goto au
av:
	if bn != 0 {
		bG = bn
		bH = x
		goto o
	}
	jN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cR = jN + 12
	aw = *(*int32)(unsafe.Add(a, uint32(cR)))
	if aw == 0 {
		goto z
	}
	if aw&3 != 0 {
		goto z
	}
	ax = aw + 4
f:
	bo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bo == 0 {
		goto c8
	}
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if jO&8220 != 0 {
		goto c9
	}
	eT = bo
da:
	cT = eT
db:
	eU = *(*int32)(unsafe.Add(a, _consts[62]))
	eV = base.B2i32(cT != eU)
	if cT != eU {
		bG = cR
		bH = eV
		goto o
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cR)))
	bp = jQ
	cU = eV
	goto aw
z:
	switch aw {
	case 0:
		ax = 18725124
		goto f
	default:
	case 2:
		goto dc
	case 6:
		goto dd
	}
	if aw&1 != 0 {
		goto de
	}
	eR = 18726620
df:
	ax = eR
	goto f
dd:
	ax = 18725120
	goto f
dc:
	ax = 18725116
	goto f
de:
	eR = 18725052
	goto df
c8:
	cT = 0
	goto db
c9:
	eS = bo
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(eS+20)))
	jP = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	if jP&8220 != 0 {
		eS = cS
		goto dg
	}
	eT = cS
	goto da
ax:
	bq = 0
	jS = m.G1
	if jS == 2 {
		goto dh
	}
	af = bp
	eW = bq
	eX = bq
	U = bq
di:
	j1 = m.G1
	if j1 == 2 {
		goto dj
	}
	ay = bq
dk:
	j8 = m.G1
	if j8 == 0 {
		goto dl
	}
	az = eW
	bs = eX
dm:
	ka = m.G1
	if az != 0 {
		goto dn
	}
	e1 = 1
do:
	if e1 != 0 {
		goto dp
	}
	V = az
dq:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(ay == 1) != 0 {
		goto dr
	}
	G = af
ds:
	ki = m.G1
	if ki != 0 {
		goto dt
	}
	ag = base.B2i32(G == 0)
du:
	kj = m.G1
	if kj == 0 {
		goto dv
	}
	cW = V
	bt = ag
	bu = U
dw:
	kl = m.G1
	if kl == 0 {
		goto dx
	}
	cY = cW
dy:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(ay == 2) != 0 {
		goto dz
	}
dA:
	ko = m.G1
	if ko == 0 {
		goto dB
	}
	e6 = cY
dC:
	kp = m.G1
	if kp == 0 {
		goto dD
	}
	bw = e6
	bx = bt
	by = bu
k:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(ay == 3) != 0 {
		goto dE
	}
dF:
	kt = m.G1
	if kt == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	kD = m.G1
	if kD == 1 {
		g = c
		h = av
		i = bp
		j = r
		k = d
		l = F
		n = s
		o = cU
		p = t
		q = 6
		goto a
	}
	bF = cZ
	goto ay
dh:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 16
	jW = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = *(*int32)(unsafe.Add(a, uint32(br)))
	jY = *(*int32)(unsafe.Add(a, uint32(br)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(br)+12))
	j0 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	af = jX
	eW = j0
	eX = jY
	U = jZ
	goto di
g:
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = bD
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 4
	kz = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bz
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = bC
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 16
	cZ = 0
	goto l
dj:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	ay = j7
	goto dk
dl:
	eY = base.B2i32(af != 2)
	if eY != 0 {
		j9 = *(*int32)(unsafe.Add(a, _consts[63]))
		az = j9
		bs = eY
		goto dm
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[56]))
	if eZ != 0 {
		goto dH
	}
	e0 = 18709248
dI:
	cZ = e0
	goto l
dH:
	e0 = eZ
	goto dI
dn:
	e1 = ka
	goto do
dp:
	kb = m.G1
	e2 = 0
	if base.B2i32(kb == e2)|base.B2i32(ay == e2) != 0 {
		goto dJ
	}
	cV = az
dK:
	ke = m.G1
	if ke == 0 {
		goto dL
	}
dM:
	V = cV
	goto dq
dJ:
	m.StepsLeft = b - 1
	kc = Fn7939(m, 16912430, 13)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		bz = af
		bA = az
		bB = bs
		bC = U
		bD = 0
		goto g
	}
	cV = kc
	goto dK
dL:
	*(*int32)(unsafe.Add(a, _consts[63])) = cV
	goto dM
dr:
	m.StepsLeft = b - 1
	kg = Fn8487(m, af, V)
	a = m.M
	b = m.StepsLeft
	e3 = 1
	kh = m.G1
	if kh == e3 {
		bz = af
		bA = V
		bB = bs
		bC = U
		bD = e3
		goto g
	}
	G = kg
	goto ds
dt:
	ag = bs
	goto du
dv:
	if ag != 0 {
		bw = V
		bx = ag
		by = U
		goto k
	}
	if G&3 != 0 {
		bw = V
		bx = ag
		by = U
		goto k
	}
	kk = *(*int32)(unsafe.Add(a, uint32(G)))
	if kk&31 != 12 {
		bw = V
		bx = ag
		by = U
		goto k
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(G+16)))
	e5 = e4 & -2
	cW = e5
	bt = e5
	bu = e4
	goto dw
dx:
	bv = cW
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bv == 17965596 {
		e6 = bv
		goto dC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bv+52)))
	if cX != 0 {
		bv = cX
		goto dN
	}
	cY = cX
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn4019(m, bt, 17965596)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		bz = G
		bA = cY
		bB = bt
		bC = bu
		bD = 2
		goto g
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	e7 = G + 20
	if bu&1 != 0 {
		goto dO
	}
	kq = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = kq
dP:
	cZ = e8
	goto l
dO:
	e8 = e7
	goto dP
dE:
	m.StepsLeft = b - 1
	Fn4020(m, G, 16778438)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		bz = G
		bA = bw
		bB = bx
		bC = by
		bD = 3
		goto g
	}
	goto dF
dG:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	c0 = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	if c0 != 0 {
		J = bF
		bL = c0
		goto aF
	}
	e9 = c0
	goto aA
aB:
	c1 = 0
	kG = m.G1
	if kG == 2 {
		goto dQ
	}
	fb = c1
	fc = c1
dR:
	kN = m.G1
	if kN == 2 {
		goto dS
	}
	fd = c1
dT:
	kU = m.G1
	if kU == 0 {
		goto dU
	}
	bI = fb
	bJ = fc
dV:
	kX = m.G1
	if kX == 0 {
		goto dW
	}
	bK = bI
dX:
	kZ = m.G1
	fg = 0
	if base.B2i32(kZ == fg)|base.B2i32(fd == fg) != 0 {
		goto dY
	}
	fh = bK
dZ:
	c2 = fh
A:
	k2 = m.G1
	if k2 == 0 {
		goto d0
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lc = m.G1
	if lc == 1 {
		g = c
		h = av
		i = bG
		j = r
		k = d
		l = F
		n = s
		o = bH
		p = t
		q = 7
		goto a
	}
	aA = fj
	goto aC
dQ:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 8
	kK = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = *(*int32)(unsafe.Add(a, uint32(fa)))
	kM = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	fb = kL
	fc = kM
	goto dR
d1:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = 0
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = bK
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = bJ
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 8
	fj = 0
	goto B
dS:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	fd = kT
	goto dT
dU:
	kV = m.G0
	fe = kV - 16
	m.G0 = fe
	kW = *(*int32)(unsafe.Add(a, _consts[56]))
	bI = kW
	bJ = fe
	goto dV
dW:
	if bI == 0 {
		goto d2
	}
	kY = *(*int32)(unsafe.Add(a, _consts[57]))
	if kY == 0 {
		c2 = bI
		goto A
	}
	ff = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = ff
	bK = ff
	goto dX
d2:
	c2 = 18709248
	goto A
dY:
	m.StepsLeft = b - 1
	k0 = Fn8865(m, bK)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		goto d1
	}
	fh = k0
	goto dZ
d0:
	m.G0 = bJ + 16
	fj = c2
	goto B
aD:
	fk = base.B2i32(aA == 0)
	if aA == 0 {
		aB = av
		c3 = aA
		aC = fk
		goto p
	}
	fl = fk
	goto aE
aG:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(J+72))))
	if lf != 0 {
		goto d3
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(J+73))))
	fn = base.B2i32(fm == 0)
	if fm == 0 {
		bM = J
		bN = fn
		bO = bL
		goto q
	}
	fo = J
	fp = fn
	goto aH
d3:
	aB = J
	c3 = J
	aC = bL
	goto p
aI:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	lh = base.B2i32(fq&1 == 0)
	if fq&1 == 0 {
		bM = aB
		bN = lh
		bO = aC
		goto q
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(F+96)))
	if c4 != 0 {
		c5 = aB
		bP = c4
		fs = aC
		goto aL
	}
	fr = c4
	goto aJ
aM:
	lk = *(*int32)(unsafe.Add(a, uint32(c5)))
	bQ = f + 44
	bR = lk
	goto aN
aO:
	m.StepsLeft = b - 1
	lm = Fn7464(m, bP, bR, bQ)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		g = c
		h = bQ
		i = bP
		j = r
		k = d
		l = F
		n = s
		o = bR
		p = t
		q = 8
		goto a
	}
	c6 = lm
	goto aP
aQ:
	fv = bQ
	fw = c6
	fx = F
	goto aV
aR:
	bS = lp
	goto aS
aT:
	fu = bS
	goto aU
aW:
	fz = *(*int32)(unsafe.Add(a, uint32(c7+20)))
	bT = base.B2i32(fz == 0)
	ai = fz
	goto aX
aY:
	if bT != 0 {
		aG = bT
		aH = ah
		al = r
		aI = ai
		goto c
	}
	ls = *(*int32)(unsafe.Add(a, _consts[45]))
	bU = ls
	goto aZ
a0:
	if bU != 0 {
		fS = bU
		goto a4
	}
	bV = f + 40
	goto a1
a2:
	aD = 0
	lv = m.G1
	if lv == 2 {
		goto d4
	}
	bX = bV
	fA = aD
	fB = aD
	fC = aD
d5:
	lE = m.G1
	if lE == 2 {
		goto d6
	}
	fD = aD
d7:
	lL = m.G1
	if lL == 0 {
		goto d8
	}
	fJ = aD
	bZ = fA
	fK = fB
	b0 = fC
d9:
	lP = m.G1
	if lP == 0 {
		goto ea
	}
	da = fK
eb:
	lS = m.G1
	fR = 0
	if base.B2i32(lS == fR)|base.B2i32(fD == fR) != 0 {
		goto ec
	}
C:
	lU = m.G1
	if lU == 0 {
		goto ed
	}
D:
	l5 = m.G1
	if l5 == 1 {
		g = c
		h = bV
		i = ah
		j = r
		k = d
		l = ai
		n = s
		o = W
		p = t
		q = 9
		goto a
	}
	goto a3
d4:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 16
	lz = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(bW)))
	lB = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = lA
	fA = lD
	fB = lB
	fC = lC
	goto d5
ee:
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = 0
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 4
	l1 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = bX
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = bZ
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 + 16
	goto D
d6:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	fD = lK
	goto d7
d8:
	lM = m.G0
	c8 = lM - 16
	m.G0 = c8
	fE = *(*int32)(unsafe.Add(a, _consts[46]))
	fF = *(*int32)(unsafe.Add(a, _consts[45]))
	if fF != 0 {
		bY = fF
		goto E
	}
	fG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = fG
	fH = 0
	fI = *(*int32)(unsafe.Add(a, uint32(fG+28)))
	if fI == fH {
		bY = fH
		goto E
	}
	lN = *(*int32)(unsafe.Add(a, uint32(fI+12)))
	bY = lN
E:
	lO = *(*int32)(unsafe.Add(a, uint32(fE+44)))
	fJ = base.B2i32(bY != lO)
	bZ = c8
	fK = bY
	b0 = fE
	goto d9
ea:
	if fJ == 0 {
		goto ef
	}
	fN = *(*int32)(unsafe.Add(a, _consts[45]))
	if fN != 0 {
		c9 = fN
		goto F
	}
	fO = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = fO
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(fO+28)))
	if fQ == fP {
		c9 = fP
		goto F
	}
	lR = *(*int32)(unsafe.Add(a, uint32(fQ+12)))
	c9 = lR
F:
	da = c9
	goto eb
ef:
	fL = b0 + 48
	lQ = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = lQ + 1
	*(*int32)(unsafe.Add(a, uint32(fL))) = fM
	*(*int32)(unsafe.Add(a, uint32(bX))) = fM
	goto C
ec:
	m.StepsLeft = b - 1
	Fn9086(m, da, b0, bX)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		goto ee
	}
	goto C
ed:
	m.G0 = bZ + 16
	goto D
a5:
	db = 0
	dc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dc <= db {
		aE = db
		goto G
	}
	if 174 < uint32(t) {
		goto eg
	}
	b2 = t
eh:
	fT = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	fU = 2
	fV = fT + dc<<(uint(fU)%32)
	fW = 1
	fX = dc - fW
	dd = b2 & fX
	fY = *(*int32)(unsafe.Add(a, uint32(fV+dd<<(uint(fU)%32))))
	if b2 != int32(uint32(fY)>>(uint(fW)%32)) {
		goto ei
	}
	f3 = dd
ej:
	l7 = *(*int32)(unsafe.Add(a, uint32(fT+f3<<2)))
	*(*int32)(unsafe.Add(a, uint32(f+44))) = l7
	aE = 1
G:
	l8 = *(*int32)(unsafe.Add(a, _consts[45]))
	if l8 == 0 {
		goto ek
	}
el:
	md = base.B2i32(aE == 0)
	if aE == 0 {
		aG = md
		aH = ah
		al = r
		aI = aE
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+44))
	me = base.B2i32(aj == 0)
	if aj == 0 {
		aG = me
		aH = ah
		al = r
		aI = aj
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	mf = base.B2i32(b4 == 10)
	if b4 == 10 {
		aG = mf
		aH = b4
		al = r
		aI = aj
		goto c
	}
	mg = *(*int32)(unsafe.Add(a, _consts[45]))
	b5 = mg
	b6 = b4
	y = aj
	goto a6
eg:
	b2 = int32(uint32(t) >> 4)
	goto eh
ei:
	fZ = dd
	de = 1
	f0 = fY
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f0&1 == 0 {
		aE = db
		goto G
	}
	f1 = 1
	df = (fZ + de) & fX
	f2 = *(*int32)(unsafe.Add(a, uint32(fV+df<<2)))
	if b2 != int32(uint32(f2)>>(uint(f1)%32)) {
		fZ = df
		de = de + f1
		f0 = f2
		goto em
	}
	f3 = df
	goto ej
ek:
	b3 = *(*int32)(unsafe.Add(a, _consts[46]))
	l9 = *(*int32)(unsafe.Add(a, uint32(b3+184)))
	ma = *(*int32)(unsafe.Add(a, uint32(b3+44)))
	if l9 == ma {
	}
	dg = b3 + 48
	mb = *(*int32)(unsafe.Add(a, uint32(dg)))
	f4 = mb - 1
	*(*int32)(unsafe.Add(a, uint32(dg))) = f4
	*(*int32)(unsafe.Add(a, uint32(f+40))) = f4
	mc = *(*int32)(unsafe.Add(a, uint32(dg)))
	if mc == 0 {
		goto en
	}
eo:
	goto el
en:
	*(*int32)(unsafe.Add(a, uint32(b3+44))) = 0
	goto eo
a7:
	if b5 != 0 {
		gr = b5
		X = b6
		goto bd
	}
	b7 = f + 44
	goto a8
a9:
	aF = 0
	mj = m.G1
	if mj == 2 {
		goto ep
	}
	b9 = b7
	f5 = aF
	f6 = aF
	f7 = aF
eq:
	ms = m.G1
	if ms == 2 {
		goto er
	}
	f8 = aF
es:
	mz = m.G1
	if mz == 0 {
		goto et
	}
	ge = aF
	cb = f5
	gf = f6
	cc = f7
eu:
	mD = m.G1
	if mD == 0 {
		goto ev
	}
	dj = gf
ew:
	mG = m.G1
	gm = 0
	if base.B2i32(mG == gm)|base.B2i32(f8 == gm) != 0 {
		goto ex
	}
H:
	mI = m.G1
	if mI == 0 {
		goto ey
	}
I:
	mS = m.G1
	if mS == 1 {
		g = c
		h = b7
		i = b6
		j = r
		k = d
		l = y
		n = s
		o = W
		p = t
		q = 10
		goto a
	}
	goto ba
ep:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 16
	mn = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(mn)))
	mo = *(*int32)(unsafe.Add(a, uint32(b8)))
	mp = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	mq = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = mo
	f5 = mr
	f6 = mp
	f7 = mq
	goto eq
ez:
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = 0
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 4
	mO = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = b9
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = cb
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 16
	goto I
er:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 4
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	f8 = my
	goto es
et:
	mA = m.G0
	dh = mA - 16
	m.G0 = dh
	f9 = *(*int32)(unsafe.Add(a, _consts[46]))
	ga = *(*int32)(unsafe.Add(a, _consts[45]))
	if ga != 0 {
		ca = ga
		goto J
	}
	gb = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = gb
	gc = 0
	gd = *(*int32)(unsafe.Add(a, uint32(gb+28)))
	if gd == gc {
		ca = gc
		goto J
	}
	mB = *(*int32)(unsafe.Add(a, uint32(gd+12)))
	ca = mB
J:
	mC = *(*int32)(unsafe.Add(a, uint32(f9+44)))
	ge = base.B2i32(ca != mC)
	cb = dh
	gf = ca
	cc = f9
	goto eu
ev:
	if ge == 0 {
		goto eA
	}
	gi = *(*int32)(unsafe.Add(a, _consts[45]))
	if gi != 0 {
		di = gi
		goto K
	}
	gj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = gj
	gk = 0
	gl = *(*int32)(unsafe.Add(a, uint32(gj+28)))
	if gl == gk {
		di = gk
		goto K
	}
	mF = *(*int32)(unsafe.Add(a, uint32(gl+12)))
	di = mF
K:
	dj = di
	goto ew
eA:
	gg = cc + 48
	mE = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = mE + 1
	*(*int32)(unsafe.Add(a, uint32(gg))) = gh
	*(*int32)(unsafe.Add(a, uint32(b9))) = gh
	goto H
ex:
	m.StepsLeft = b - 1
	Fn9086(m, dj, cc, b9)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		goto ez
	}
	goto H
ey:
	m.G0 = cb + 16
	goto I
bb:
	gn = y + 8
	mU = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = gn
	gq = mU
	goto bc
be:
	mW = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d))) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = X
	ce = base.B2i32(X == 0)
	cf = mX
	goto bf
bg:
	if ce != 0 {
		dm = ce
		goto r
	}
	dk = X & 3
	if dk != 0 {
		dm = dk
		goto r
	}
	dl = dk
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn4467(m, cf, X)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		g = c
		h = dl
		i = X
		j = cf
		k = d
		l = y
		n = s
		o = W
		p = t
		q = 11
		goto a
	}
	goto bj
bk:
	m2 = *(*int32)(unsafe.Add(a, uint32(c)))
	gs = 12
	dn = *(*int32)(unsafe.Add(a, uint32(y+gs)))
	*(*int32)(unsafe.Add(a, uint32(d+gs))) = dn
	cg = base.B2i32(dn == 0)
	ch = m2
	ak = dn
	goto bl
bm:
	if cg != 0 {
		dq = cg
		goto s
	}
	do = ak & 3
	if do != 0 {
		dq = do
		goto s
	}
	dp = do
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn4467(m, ch, ak)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		g = c
		h = dp
		i = ch
		j = ak
		k = d
		l = y
		n = s
		o = W
		p = t
		q = 12
		goto a
	}
	goto bp
bq:
	dr = 4
	gt = d + dr
	m7 = *(*int32)(unsafe.Add(a, uint32(y+dr)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(c+dr)))
	ci = m8
	ds = gt
	goto br
bs:
	na = m.G1
	if na == 2 {
		goto eB
	}
	cj = ci
eC:
	nh = m.G1
	ni = m.G1
	if ni == 2 {
		goto eD
	}
	gu = 0
eE:
	if base.B2i32(nh == 0)|base.B2i32(gu == 0) != 0 {
		goto eF
	}
L:
	nA = m.G1
	if nA == 1 {
		g = c
		h = ci
		i = ds
		j = ak
		k = d
		l = y
		n = s
		o = W
		p = t
		q = 13
		goto a
	}
	goto bt
eB:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 4
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	cj = ng
	goto eC
eG:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = 0
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	gv = 4
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + gv
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = cj
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + gv
	goto L
eD:
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl - 4
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	gu = no
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn8660(m, cj, cj)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		goto eG
	}
	goto L
bu:
	gw = *(*int32)(unsafe.Add(a, _consts[45]))
	if gw == 0 {
		goto eH
	}
	gA = gw
eI:
	gB = gA
	gC = 6
	goto bv
eH:
	gx = 44
	gy = f + gx
	ck = *(*int32)(unsafe.Add(a, _consts[46]))
	nC = *(*int32)(unsafe.Add(a, uint32(ck+184)))
	nD = *(*int32)(unsafe.Add(a, uint32(ck+gx)))
	if nC == nD {
	}
	dt = ck + 48
	nE = *(*int32)(unsafe.Add(a, uint32(dt)))
	gz = nE - 1
	*(*int32)(unsafe.Add(a, uint32(dt))) = gz
	*(*int32)(unsafe.Add(a, uint32(gy))) = gz
	nF = *(*int32)(unsafe.Add(a, uint32(dt)))
	if nF == 0 {
		goto eJ
	}
eK:
	gA = gy
	goto eI
eJ:
	*(*int32)(unsafe.Add(a, uint32(ck+44))) = 0
	goto eK
bw:
	gD = *(*int32)(unsafe.Add(a, uint32(d+8)))
	nH = base.B2i32(gD != 10)
	if gD != 10 {
		dX = c
		dY = al
		cB = d
		goto t
	}
	gE = nH
	goto bx
bz:
	nJ = *(*int32)(unsafe.Add(a, uint32(s)))
	nK = *(*int32)(unsafe.Add(a, uint32(c)))
	co = nJ
	aJ = nK
	goto bA
bB:
	m.StepsLeft = b - 1
	nM = Fn8533(m, aJ, co)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		g = c
		h = co
		i = aJ
		j = du
		k = d
		l = cl
		n = s
		o = cm
		p = cn
		q = 14
		goto a
	}
	gH = nM
	goto bC
bD:
	gI = *(*int32)(unsafe.Add(a, uint32(s)))
	nP = *(*int32)(unsafe.Add(a, uint32(c+20)))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	nR = *(*int32)(unsafe.Add(a, _consts[58]))
	dv = gJ
	cp = base.B2i32(gJ != nR)
	am = gI & 1
	Y = gI
	aK = nQ
	goto bE
bF:
	if cp != 0 {
		dJ = dv
		goto bK
	}
	if am != 0 {
		goto eL
	}
	m.StepsLeft = b - 1
	nT = Fn7945(m, Y)
	a = m.M
	b = m.StepsLeft
	dw = nT
eM:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	dx = dw
	goto bG
eL:
	dw = Y<<8 | 14
	goto eM
bH:
	cq = 0
	nV = m.G1
	if nV == 2 {
		goto eN
	}
	aM = 16799744
	an = f
	gK = cq
	gL = cq
	dy = cq
eO:
	n5 = m.G1
	if n5 == 2 {
		goto eP
	}
	cr = cq
eQ:
	oc = m.G1
	if oc == 0 {
		goto eR
	}
	dz = gK
	K = gL
eS:
	og = m.G1
	if og == 0 {
		goto eT
	}
	cs = dz
eU:
	oh = m.G1
	gN = 0
	if base.B2i32(oh == gN)|base.B2i32(cr == gN) != 0 {
		goto eV
	}
	ct = cs
eW:
	ok = m.G1
	if ok == 0 {
		goto eX
	}
	cu = dy
eY:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(cr == 1) != 0 {
		goto eZ
	}
	dA = an
e0:
	op = m.G1
	if op == 0 {
		goto e1
	}
	dB = aM
	dC = dA
	dD = ct
e2:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(cr == 2) != 0 {
		goto e3
	}
M:
	ov = m.G1
	if ov == 0 {
		goto e4
	}
N:
	oF = m.G1
	if oF == 1 {
		g = dx
		h = cp
		i = aJ
		j = am
		k = Y
		l = cl
		n = aK
		o = cm
		p = cn
		q = 15
		goto a
	}
	goto bI
eN:
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY - 20
	nZ = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	n1 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	n2 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	n3 = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	n4 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = n0
	an = n4
	gK = n1
	gL = n2
	dy = n3
	goto eO
m:
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = dI
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA + 4
	oB = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = dE
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = dH
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE + 20
	goto N
eP:
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 - 4
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	cr = ob
	goto eQ
eR:
	od = m.G0
	gM = od - 16
	m.G0 = gM
	m.StepsLeft = b - 1
	oe = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	dz = base.B2i32(of&-3 == 0)
	K = gM
	goto eS
eT:
	if dz != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = an
	cs = K + 8
	goto eU
eV:
	m.StepsLeft = b - 1
	oi = Fn8830(m, cs)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		dE = aM
		dF = an
		dG = cs
		dH = dy
		dI = 0
		goto m
	}
	ct = oi
	goto eW
eX:
	ol = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cu = ol
	goto eY
eZ:
	m.StepsLeft = b - 1
	on = Fn4000(m, 0, ct, cu, aM, an)
	a = m.M
	b = m.StepsLeft
	gO = 1
	oo = m.G1
	if oo == gO {
		dE = aM
		dF = an
		dG = ct
		dH = cu
		dI = gO
		goto m
	}
	dA = on
	goto e0
e1:
	oq = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dA
	or = *(*int32)(unsafe.Add(a, _consts[6]))
	dB = oq
	dC = or
	dD = K + 12
	goto e2
e3:
	gP = 1
	m.StepsLeft = b - 1
	ot = Fn8712(m, dB, dC, gP, dD)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == gP {
		dE = dB
		dF = dC
		dG = dD
		dH = cu
		dI = 2
		goto m
	}
	goto M
e4:
	m.G0 = K + 16
	goto N
bJ:
	dZ = 0
	goto u
bL:
	if am != 0 {
		goto e5
	}
	m.StepsLeft = b - 1
	oI = Fn7945(m, Y)
	a = m.M
	b = m.StepsLeft
	dK = oI
e6:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = dK
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dJ
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aK
	cv = f + 16
	dL = dK
	goto bM
e5:
	dK = Y<<8 | 14
	goto e6
bN:
	cw = 0
	oK = m.G1
	if oK == 2 {
		goto e7
	}
	aP = 16799695
	ao = cv
	gQ = cw
	gR = cw
	dM = cw
e8:
	oU = m.G1
	if oU == 2 {
		goto e9
	}
	cx = cw
fa:
	o1 = m.G1
	if o1 == 0 {
		goto fb
	}
	dN = gQ
	L = gR
fc:
	o5 = m.G1
	if o5 == 0 {
		goto fd
	}
	cy = dN
fe:
	o6 = m.G1
	gT = 0
	if base.B2i32(o6 == gT)|base.B2i32(cx == gT) != 0 {
		goto ff
	}
	cz = cy
fg:
	o9 = m.G1
	if o9 == 0 {
		goto fh
	}
	cA = dM
fi:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(cx == 1) != 0 {
		goto fj
	}
	dO = ao
fk:
	pe = m.G1
	if pe == 0 {
		goto fl
	}
	dP = aP
	dQ = dO
	dR = cz
fm:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(cx == 2) != 0 {
		goto fn
	}
O:
	pk = m.G1
	if pk == 0 {
		goto fo
	}
P:
	pu = m.G1
	if pu == 1 {
		g = cv
		h = cp
		i = aJ
		j = am
		k = dL
		l = cl
		n = aK
		o = cm
		p = cn
		q = 16
		goto a
	}
	goto bO
e7:
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN - 20
	oO = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(oO)))
	oP = *(*int32)(unsafe.Add(a, uint32(aO)))
	oQ = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	oR = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	oS = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	oT = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = oP
	ao = oT
	gQ = oQ
	gR = oR
	dM = oS
	goto e8
n:
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = dW
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 4
	pq = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dS
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = dV
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 20
	goto P
e9:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 4
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	cx = o0
	goto fa
fb:
	o2 = m.G0
	gS = o2 - 16
	m.G0 = gS
	m.StepsLeft = b - 1
	o3 = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	dN = base.B2i32(o4&-3 == 0)
	L = gS
	goto fc
fd:
	if dN != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ao
	cy = L + 8
	goto fe
ff:
	m.StepsLeft = b - 1
	o7 = Fn8830(m, cy)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		dS = aP
		dT = ao
		dU = cy
		dV = dM
		dW = 0
		goto n
	}
	cz = o7
	goto fg
fh:
	pa = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cA = pa
	goto fi
fj:
	m.StepsLeft = b - 1
	pc = Fn4000(m, 0, cz, cA, aP, ao)
	a = m.M
	b = m.StepsLeft
	gU = 1
	pd = m.G1
	if pd == gU {
		dS = aP
		dT = ao
		dU = cz
		dV = cA
		dW = gU
		goto n
	}
	dO = pc
	goto fk
fl:
	pf = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = dO
	pg = *(*int32)(unsafe.Add(a, _consts[6]))
	dP = pf
	dQ = pg
	dR = L + 12
	goto fm
fn:
	gV = 1
	m.StepsLeft = b - 1
	pi = Fn8712(m, dP, dQ, gV, dR)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == gV {
		dS = dP
		dT = dQ
		dU = dR
		dV = cA
		dW = 2
		goto n
	}
	goto O
fo:
	m.G0 = L + 16
	goto P
bP:
	dZ = 0
	goto u
bQ:
	px = *(*int32)(unsafe.Add(a, uint32(dX+8)))
	py = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = px | py
	goto bR
bS:
	m.G0 = f + 48
	m.StepsLeft = b
	return dZ
}
func Fn8743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, fT, fU, fV, fW, fX, w, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, v, x, g, dK, a4, ay, ac, dL, I, y, f8, f9, ga, gb, gc int32
	var gd, ge, h, gf, gg, dM, gh, b3, s, gi, dN, b4, gj, dO, b5, gk int32
	var gl, gm, gn, gp, dP, gq, gr, dQ, dR, gs, gt, gu, gv, gw, gx, gy int32
	var dS, gz, gA, dT, gB, a5, a6, gC, gD, dU, a7, gE, dV, gF, gG, dW int32
	var b6, gH, gI, gJ, gK, gL, gM, gN, dX, gO, gP, gQ, dY, gR, C, gS int32
	var gT, gU, gV, dZ, ad, a8, gW, a9, gX, gY, ba, az, aA, gZ, g0, d0 int32
	var g1, bb, g2, d1, g3, d2, d3, ae, bc, bd, be, g4, d4, d5, d6, d7 int32
	var b7, af, D, J, g5, bf, g6, g7, d8, bg, b8, g8, aB, bh, bi, d int32
	var g9, d9, ha, hb, hc, hd, f, e, ea, b9, Y, z, u, he, hf, aC int32
	var hg, hh, hi, c, hj, bj, hk, hl, hm, aD, hn, ho, hp, bk, bl, hq int32
	var hr, hs, aE, ht, eb, ec, ca, cb, hu, E, hv, ag, cc, bm, hw, ed int32
	var ah, ai, bn, t, hx, ee, bo, hy, hz, ef, cd, eg, aj, bp, K, hA int32
	var eh, bq, hB, hC, hD, aF, hE, ei, hF, hG, hH, hI, hJ, ej, hK, hL int32
	var ce, cf, hM, hN, hO, hP, hQ, hR, hS, cg, hT, hU, ak, hV, ek, hW int32
	var hX, ch, hY, el, hZ, h0, em, h1, en, eo, h2, ep, eq, h3, h4, h5 int32
	var h6, h7, h8, er, h9, ia, ib, es, ic, ci, id, aG, ie, br, ig, ih int32
	var ii, ij, ik, aH, il, im, in, io, ip, aI, al, et, eu, cj, iq, ir int32
	var is, it, iu, iv, iw, bs, ix, iy, ev, iz, iA, ck, L, iB, bt, iC int32
	var ew, iD, iE, bu, iF, iG, bv, iH, iI, ex, iJ, cl, iK, iL, iM, cm int32
	var cn, co, iN, ey, iO, iP, iQ, cp, cq, cr, cs, ct, iR, iS, iT, iU int32
	var iV, iW, aJ, iX, iY, iZ, i0, i1, cu, ez, eA, i2, A, eB, eC, i3 int32
	var bw, i4, eD, cv, i5, i6, F, am, i7, i8, eE, cw, eF, an, bx, N int32
	var i9, eG, by, ja, jb, jc, aK, jd, eH, je, jf, jg, jh, ji, eI, jj int32
	var jk, cx, cy, jl, jm, jn, jo, jp, jq, jr, cz, js, jt, ao, ju, eJ int32
	var jv, jw, cA, jx, eK, jy, jz, eL, jA, eM, eN, jB, eO, eP, jC, jD int32
	var jE, jF, jG, jH, eQ, jI, jJ, jK, eR, jL, cB, jM, aL, jN, bz, jO int32
	var jP, jQ, jR, jS, aM, jT, jU, jV, jW, jX, aN, ap, eS, eT, cC, jY int32
	var jZ, j0, j1, j2, j3, j4, bA, j5, j6, eU, j7, j8, cD, O, j9, bB int32
	var ka, eV, kb, kc, bC, kd, ke, bD, kf, kg, eW, kh, cE, ki, kj, kk int32
	var cF, cG, cH, kl, eX, km, kn, ko, cI, cJ, cK, cL, cM, kp, kq, kr int32
	var ks, kt, ku, aO, kv, kw, kx, ky, kz, bE, aq, ar, kA, eY, kB, kC int32
	var kD, kE, kF, eZ, kG, kH, cN, cO, kI, kJ, kK, kL, kM, kN, kO, cP int32
	var kP, kQ, as, kR, e0, kS, kT, cQ, kU, e1, kV, kW, e2, kX, e3, e4 int32
	var kY, e5, e6, kZ, k0, k1, k2, k3, k4, e7, k5, k6, k7, e8, k8, aP int32
	var k9, la, bF, lb, lc, ld, le, lf, aQ, lg, lh, li, lj, lk, aR, at int32
	var e9, fa, cR, ll, lm, ln, lo, lp, lq, lr, bG, ls, lt, fb, lu, lv int32
	var cS, P, lw, bH, lx, fc, ly, lz, bI, lA, lB, bJ, lC, lD, fd, lE int32
	var cT, lF, lG, lH, cU, cV, cW, lI, fe, lJ, lK, lL, cX, cY, cZ, c0 int32
	var c1, lM, lN, lO, lP, lQ, lR, aS, lS, lT, lU, lV, lW, c2, bK, bL int32
	var lX, ff, lY, lZ, l3, l4, l5, fg, l6, l7, c3, c4, l8, l9, ma, mb int32
	var mc, md, me, c5, mf, mg, au, mh, fh, mi, mj, c6, mk, fi, ml, mm int32
	var fj, mn, fk, fl, mo, fm, fn, mp, mq, mr, ms, mt, mu, fo, mv, mw int32
	var mx, fp, my, c7, mz, bM, mA, bN, mB, mC, mD, mE, mF, aT, mG, mH int32
	var mI, mJ, mK, aU, av, fq, fr, c8, mL, mM, mN, mO, mP, mQ, mR, bO int32
	var mS, mT, fs, mU, mV, c9, Q, mW, bP, mX, ft, mY, mZ, bQ, m0, m1 int32
	var bR, m2, m3, fu, m4, da, m5, m6, m7, db, dc, dd, m8, fv, m9, na int32
	var nb, de, df, dg, dh, di, nc, nd, ne, nf, ng, nh, aV, ni, nj, nk int32
	var nl, Z, aa, ab, nm, fw, dj, fx, fy, nn, bS, dk, dl, dm, dn, do int32
	var dp, dq, no, fz, np, nq, aW, aX, aY, aZ, a0, a1, a2, a3, nr, ns int32
	var nt, fA, dr, ds, dt, du, dv, dw, dx, nu, nv, bT, nw, dy, nx, ny int32
	var nz, nA, nB, bU, nC, nD, nE, nF, aw, dz, fB, fC, nG, nH, nI, nJ int32
	var nK, nL, nM, dA, nN, nO, fD, fE, bV, dB, nP, fF, nQ, nR, dC, nS int32
	var fG, nT, nU, fH, fI, nV, nW, nX, nY, nZ, n0, bW, n1, n2, n3, n4 int32
	var n5, R, S, T, G, U, V, W, X, n6, dD, n7, n8, n9, oa, ob int32
	var bX, oc, od, oe, of, ax, bY, dE, fJ, og, oh, oi, oj, ok, ol, om int32
	var dF, on, dG, oo, bZ, b0, fK, op, fL, oq, b1, dH, or, fM, os, ot int32
	var dI, ou, ov, dJ, ow, fN, ox, oy, fO, fP, fQ, oz, oA, oB, oC, oD int32
	var oE, b2, oF, oG, oH, oI, oJ, i, j, k, l, n, o, p, q, r int32
	var oK, oL, oM, oN, oO, oP, B, oQ, oR, oS int32
	var fR, fS int64
	_, _, _, _ = iO, km, lJ, m9
	H = 0
	fT = m.G1
	if fT == 2 {
		goto K
	}
	v = l0
	x = l1
	g = l2
	dK = H
	a4 = H
	ay = H
	ac = H
	dL = H
	I = H
	y = H
L:
	f8 = m.G1
	if f8 == 2 {
		goto M
	}
	h = H
N:
	gf = m.G1
	if gf == 0 {
		goto O
	}
	b3 = dK
	s = dL
P:
	gi = m.G1
	if gi == 0 {
		goto Q
	}
	b4 = b3
R:
	gj = m.G1
	dO = 0
	if base.B2i32(gj == dO)|base.B2i32(h == dO) != 0 {
		goto S
	}
	C = a4
T:
	gS = m.G1
	if gS == 0 {
		goto U
	}
	ad = b4
	a8 = ay
V:
	gW = m.G1
	if gW == 0 {
		goto W
	}
	ba = C
	az = a8
	aA = ac
X:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(h == 1) != 0 {
		goto Y
	}
	bb = ba
Z:
	g2 = m.G1
	if g2 == 0 {
		goto aa
	}
	d2 = ad
	d3 = bb
ab:
	ae = d2
	bc = d3
	bd = az
	be = aA
e:
	g4 = m.G1
	if g4 != 0 {
		goto ac
	}
	d4 = g + 16
	if ae != 0 {
		goto ad
	}
	d5 = d4
ae:
	d6 = d4
	d7 = d5
af:
	b7 = d6
	af = bd
	D = be
	J = d7
l:
	g5 = m.G1
	if g5 != 0 {
		goto ag
	}
	bf = base.B2i32(v <= 0)
ah:
	g6 = m.G1
	if g6 == 0 {
		goto ai
	}
	aB = J
	bh = bf
	bi = af
	d = I
aj:
	g9 = m.G1
	if aB != 0 {
		goto ak
	}
	d9 = 1
al:
	if d9 != 0 {
		goto am
	}
an:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(h == 3) != 0 {
		goto ao
	}
ap:
	f = v
	e = x
	ea = aB
	b9 = bh
	Y = bi
	z = D
	u = y
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = m.G1
	if he == 0 {
		goto ar
	}
	aC = ea
as:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(h == 4) != 0 {
		goto at
	}
	c = b9
au:
	hj = m.G1
	if hj == 0 {
		goto av
	}
	bj = aC
aw:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(h == 5) != 0 {
		goto ax
	}
	aD = bj
ay:
	hn = m.G1
	if hn == 0 {
		goto az
	}
	bk = aD
	bl = Y
aA:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(h == 6) != 0 {
		goto aB
	}
	aE = bk
aC:
	ht = m.G1
	if ht == 0 {
		goto aD
	}
	ec = bl
aE:
	ca = aE
	cb = ec
aF:
	hu = m.G1
	if hu == 0 {
		goto aG
	}
	ah = ca
	ai = cb
	bn = z
	t = u
aH:
	hx = m.G1
	if hx|t == 0 {
		goto aI
	}
	bo = bn
aJ:
	hy = m.G1
	if hy == 0 {
		goto aK
	}
	aj = ah
	bp = ai
	K = bo
aL:
	hA = m.G1
	if hA == 0 {
		goto aM
	}
	bq = bp
aN:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(h == 7) != 0 {
		goto aO
	}
aP:
	hD = m.G1
	if hD == 0 {
		Z = aj
		aa = bq
		ab = K
		goto c
	}
	aF = bq
aQ:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(h == 8) != 0 {
		goto aR
	}
	ci = aj
aS:
	id = m.G1
	if id == 0 {
		goto aT
	}
	aG = ci
aU:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(h == 9) != 0 {
		goto aV
	}
aW:
	i1 = m.G1
	if i1 == 0 {
		Z = aG
		aa = aF
		ab = K
		goto c
	}
	cu = aG
	ez = aF
	eA = K
aX:
	i2 = m.G1
	if i2 == 0 {
		goto aY
	}
	an = cu
	bx = ez
	N = eA
aZ:
	i9 = m.G1
	if i9 == 0 {
		goto a0
	}
	by = bx
a1:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(h == 10) != 0 {
		goto a2
	}
a3:
	jc = m.G1
	if jc == 0 {
		Z = an
		aa = by
		ab = N
		goto c
	}
	aK = by
a4:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(h == 11) != 0 {
		goto a5
	}
	cB = an
a6:
	jM = m.G1
	if jM == 0 {
		goto a7
	}
	aL = cB
a8:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(h == 12) != 0 {
		goto a9
	}
ba:
	kz = m.G1
	if kz == 0 {
		Z = aL
		aa = aK
		ab = N
		goto c
	}
	bE = aL
	aq = aK
	ar = N
m:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(h == 13) != 0 {
		goto bb
	}
	aP = bE
bc:
	k9 = m.G1
	if k9 == 0 {
		goto bd
	}
be:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(h == 14) != 0 {
		goto bf
	}
bg:
	lW = m.G1
	if lW == 0 {
		Z = aP
		aa = aq
		ab = ar
		goto c
	}
	c2 = aP
	bK = aq
	bL = ar
bh:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(h == 15) != 0 {
		goto bi
	}
	c7 = c2
bj:
	mz = m.G1
	if mz == 0 {
		goto bk
	}
	bM = c7
bl:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(h == 16) != 0 {
		goto bm
	}
bn:
	Z = bM
	aa = bK
	ab = bL
c:
	nm = m.G1
	if nm == 0 {
		goto bo
	}
	fx = f
	fy = e
bp:
	nn = m.G1
	if nn == 0 {
		goto bq
	}
	bS = fx
	dk = fy
	dl = Z
	dm = c
	dn = aa
	do = ab
	dp = d
	dq = t
br:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(h == 17) != 0 {
		goto bs
	}
bt:
	nq = m.G1
	if nq == 0 {
		goto bu
	}
	aW = bS
	aX = dk
	aY = dl
	aZ = dm
	a0 = dn
	a1 = do
	a2 = dp
	a3 = dq
f:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(h == 18) != 0 {
		goto bv
	}
bw:
	nt = m.G1
	if nt == 0 {
		goto bx
	}
	fA = aW
	dr = aX
	ds = aY
	dt = aZ
	du = a0
	dv = a1
	dw = a2
	dx = a3
by:
	nu = m.G1
	if nu == 0 {
		goto bz
	}
	bT = fA
bA:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(h == 19) != 0 {
		goto bB
	}
bC:
	n5 = m.G1
	if n5 == 0 {
		goto bD
	}
	R = bT
	S = dr
	T = ds
	G = dt
	U = du
	V = dv
	W = dw
	X = dx
b:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(h == 20) != 0 {
		goto bE
	}
bF:
	oJ = m.G1
	if oJ == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 40
	fX = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(w)))
	fZ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	f3 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	f4 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	f5 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	f6 = *(*int32)(unsafe.Add(a, uint32(w)+36))
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	v = fY
	x = f7
	g = fZ
	dK = f0
	a4 = f1
	ay = f2
	ac = f3
	dL = f4
	I = f5
	y = f6
	goto L
a:
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = r
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 4
	oP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = q
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 40
	m.StepsLeft = b
	return 0
M:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	h = ge
	goto N
O:
	gg = m.G0
	dM = gg + -64
	m.G0 = dM
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	b3 = base.B2i32(gh&1 == 0)
	s = dM
	goto P
Q:
	if b3 == 0 {
		goto bH
	}
bI:
	b7 = a4
	af = ay
	D = ac
	J = g + 16
	goto l
bJ:
	b4 = dN
	goto R
bH:
	dN = *(*int32)(unsafe.Add(a, uint32(g+96)))
	if dN != 0 {
		goto bJ
	}
	goto bI
S:
	b5 = 0
	gk = m.G1
	if gk == 2 {
		goto bK
	}
	dQ = b5
	dR = b5
bL:
	gs = m.G1
	if gs == 2 {
		goto bM
	}
	dS = b5
bN:
	gz = m.G1
	if gz == 0 {
		goto bO
	}
	a5 = dQ
	a6 = dR
bP:
	gC = m.G1
	if gC == 0 {
		goto bQ
	}
	a7 = a5
bR:
	gE = m.G1
	dV = 0
	if base.B2i32(gE == dV)|base.B2i32(dS == dV) != 0 {
		goto bS
	}
	dW = a7
bT:
	b6 = dW
n:
	gH = m.G1
	if gH == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gR = m.G1
	if gR == 1 {
		i = v
		j = x
		k = b4
		l = a4
		n = ay
		o = ac
		p = I
		q = y
		r = 0
		goto a
	}
	C = dY
	goto T
bK:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 8
	gp = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(dP)))
	gr = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	dQ = gq
	dR = gr
	goto bL
bV:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = a7
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = a6
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 8
	dY = 0
	goto o
bM:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	dS = gy
	goto bN
bO:
	gA = m.G0
	dT = gA - 16
	m.G0 = dT
	gB = *(*int32)(unsafe.Add(a, _consts[56]))
	a5 = gB
	a6 = dT
	goto bP
bQ:
	if a5 == 0 {
		goto bW
	}
	gD = *(*int32)(unsafe.Add(a, _consts[57]))
	if gD == 0 {
		b6 = a5
		goto n
	}
	dU = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dU
	a7 = dU
	goto bR
bW:
	b6 = 18709248
	goto n
bS:
	m.StepsLeft = b - 1
	gF = Fn8865(m, a7)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bV
	}
	dW = gF
	goto bT
bU:
	m.G0 = a6 + 16
	dY = b6
	goto o
U:
	if C == 0 {
		goto p
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(C+72))))
	if gT != 0 {
		goto p
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(C+73))))
	if gU == 0 {
		b7 = C
		af = ay
		D = ac
		J = g + 16
		goto l
	}
p:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	dZ = 0
	ad = dZ
	a8 = base.B2i32(gV&1 == dZ)
	goto V
W:
	if a8 != 0 {
		ae = ad
		bc = C
		bd = a8
		be = ac
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g+96)))
	gX = base.B2i32(a9 == 0)
	if a9 == 0 {
		ae = ad
		bc = C
		bd = a9
		be = gX
		goto e
	}
	gY = *(*int32)(unsafe.Add(a, uint32(C)))
	ba = gY
	az = a9
	aA = s + 60
	goto X
Y:
	m.StepsLeft = b - 1
	g0 = Fn7464(m, az, ba, aA)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	g1 = m.G1
	if g1 == d0 {
		i = v
		j = x
		k = ad
		l = ba
		n = az
		o = aA
		p = I
		q = y
		r = d0
		goto a
	}
	bb = g0
	goto Z
aa:
	d1 = base.B2i32(bb == 0)
	if bb == 0 {
		ae = ad
		bc = d1
		bd = az
		be = aA
		goto e
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(s)+60))
	d2 = g3
	d3 = d1
	goto ab
ac:
	d6 = bc
	d7 = ae
	goto af
ad:
	d5 = ae
	goto ae
ag:
	bf = b7
	goto ah
ai:
	if bf != 0 {
		bS = v
		dk = x
		dl = J
		dm = bf
		dn = af
		do = D
		dp = I
		dq = y
		goto br
	}
	g7 = base.B2i32(g == 0)
	if g == 0 {
		aW = v
		aX = x
		aY = J
		aZ = g7
		a0 = af
		a1 = D
		a2 = I
		a3 = y
		goto f
	}
	d8 = g & 3
	if d8 != 0 {
		aW = v
		aX = x
		aY = J
		aZ = d8
		a0 = af
		a1 = D
		a2 = I
		a3 = y
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	b8 = bg & 2048
	if b8 != 0 {
		aW = v
		aX = x
		aY = J
		aZ = bg
		a0 = b8
		a1 = D
		a2 = I
		a3 = y
		goto f
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(J+44)))
	aB = base.B2i32(bg&16415 != 16389)
	bh = bg
	bi = b8
	d = g8
	goto aj
ak:
	d9 = g9
	goto al
am:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(h == 2) != 0 {
		goto bX
	}
bY:
	goto an
bX:
	m.StepsLeft = b - 1
	Fn7564(m, g)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		i = v
		j = x
		k = aB
		l = bh
		n = bi
		o = D
		p = d
		q = y
		r = 2
		goto a
	}
	goto bY
ao:
	m.StepsLeft = b - 1
	Fn3401(m, g)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		i = v
		j = x
		k = aB
		l = bh
		n = bi
		o = D
		p = d
		q = y
		r = 3
		goto a
	}
	goto ap
ar:
	hf = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(s)+60)) = hf
	aC = s + 60
	goto as
at:
	m.StepsLeft = b - 1
	hh = Fn7957(m, aC)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		i = f
		j = e
		k = aC
		l = b9
		n = Y
		o = z
		p = d
		q = u
		r = 4
		goto a
	}
	c = hh
	goto au
av:
	if c == 0 {
		fA = f
		dr = e
		ds = aC
		dt = c
		du = Y
		dv = z
		dw = d
		dx = u
		goto by
	}
	bj = s + 56
	goto aw
ax:
	m.StepsLeft = b - 1
	hl = Fn8669(m, d, c, bj, 0)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		i = f
		j = e
		k = bj
		l = c
		n = Y
		o = z
		p = d
		q = u
		r = 5
		goto a
	}
	aD = hl
	goto ay
az:
	if aD != 0 {
		ca = aD
		cb = Y
		goto aF
	}
	ho = *(*int32)(unsafe.Add(a, uint32(g)))
	if ho&31 != 3 {
		R = f
		S = e
		T = aD
		G = c
		U = Y
		V = z
		W = d
		X = u
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, _consts[58]))
	bk = hp
	bl = s + 56
	goto aA
aB:
	m.StepsLeft = b - 1
	hr = Fn8669(m, bk, c, bl, 0)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		i = f
		j = e
		k = bk
		l = c
		n = bl
		o = z
		p = d
		q = u
		r = 6
		goto a
	}
	aE = hr
	goto aC
aD:
	eb = base.B2i32(aE == 0)
	if aE == 0 {
		R = f
		S = e
		T = aE
		G = c
		U = eb
		V = z
		W = d
		X = u
		goto b
	}
	ec = eb
	goto aE
aG:
	E = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	if E == 0 {
		R = f
		S = e
		T = E
		G = c
		U = cb
		V = z
		W = d
		X = u
		goto b
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ag = hv & 15
	switch ag - 7 {
	case 0:
		R = f
		S = e
		T = E
		G = c
		U = ag
		V = z
		W = d
		X = u
		goto b
	default:
	case 4:
		goto bZ
	}
b0:
	ed = *(*int32)(unsafe.Add(a, uint32(s)+56))
	ah = E
	ai = ag
	bn = ed
	t = base.B2i32(ed == g)
	goto aH
bZ:
	cc = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if cc == 0 {
		R = f
		S = e
		T = E
		G = c
		U = ag
		V = cc
		W = d
		X = u
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(cc+8)))
	if bm == 0 {
		R = f
		S = e
		T = E
		G = c
		U = ag
		V = bm
		W = d
		X = u
		goto b
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if hw&15 == 7 {
		R = f
		S = e
		T = E
		G = c
		U = ag
		V = bm
		W = d
		X = u
		goto b
	}
	goto b0
aI:
	ee = base.B2i32(bn != d)
	if bn != d {
		c2 = ah
		bK = ai
		bL = ee
		goto bh
	}
	bo = ee
	goto aJ
aK:
	switch ai {
	case 0:
	default:
		bE = ah
		aq = ai
		ar = bo
		goto m
	case 4:
		cu = ah
		ez = ai
		eA = bo
		goto aX
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	ef = *(*int32)(unsafe.Add(a, uint32(hz+4)))
	fR = *(*int64)(unsafe.Add(a, uint32(ef+16)))
	if fR&1 == 0 {
		goto b1
	}
	cd = ef + 17
b2:
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	aj = cd
	bp = eg
	K = base.B2i32(eg&60 != 4)
	goto aL
b1:
	cd = base.I32_wrap_i64(fR)
	goto b2
aM:
	if K != 0 {
		aF = bp
		goto aQ
	}
	eh = bp | 512
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(eh)
	bq = eh
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn8663(m, g, c)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		i = f
		j = e
		k = aj
		l = c
		n = bq
		o = K
		p = d
		q = t
		r = 7
		goto a
	}
	goto aP
aR:
	ei = 0
	hF = m.G1
	if hF == 2 {
		goto b3
	}
	ce = c
	cf = ei
b4:
	hM = m.G1
	if hM == 2 {
		goto b5
	}
	cg = ei
b6:
	hT = m.G1
	if hT == 0 {
		goto b7
	}
	ak = ce
b8:
	hV = m.G1
	ek = 0
	if base.B2i32(hV == ek)|base.B2i32(cg == ek) != 0 {
		goto b9
	}
	ch = cf
ca:
	hY = m.G1
	if ch != 0 {
		goto cb
	}
	el = 1
cc:
	if el != 0 {
		goto cd
	}
	eo = ak
ce:
	h2 = m.G1
	if h2 == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ic = m.G1
	if ic == 1 {
		i = f
		j = e
		k = aj
		l = c
		n = aF
		o = K
		p = d
		q = t
		r = 8
		goto a
	}
	ci = es
	goto aS
b3:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 8
	hJ = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(ej)))
	hL = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	ce = hK
	cf = hL
	goto b4
r:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = eq
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(er))) = ak
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = ep
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 8
	es = 0
	goto q
b5:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	cg = hS
	goto b6
b7:
	m.StepsLeft = b - 1
	hU = Fn7930(m, ce)
	a = m.M
	b = m.StepsLeft
	ak = hU
	goto b8
b9:
	m.StepsLeft = b - 1
	hW = Fn7672(m, ak)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		ep = cf
		eq = 0
		goto r
	}
	ch = hW
	goto ca
cb:
	el = hY
	goto cc
cd:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(cg == 1) != 0 {
		goto cg
	}
	en = ak
ch:
	eo = en
	goto ce
cg:
	m.StepsLeft = b - 1
	h0 = Fn7659(m, ak)
	a = m.M
	b = m.StepsLeft
	em = 1
	h1 = m.G1
	if h1 == em {
		ep = ch
		eq = em
		goto r
	}
	en = h0
	goto ch
cf:
	es = eo
	goto q
aT:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ci
	aG = s + 16
	goto aU
aV:
	br = 0
	ig = m.G1
	if ig == 2 {
		goto ci
	}
	aI = 16960948
	al = aG
	et = br
	eu = br
	cj = br
cj:
	iq = m.G1
	if iq == 2 {
		goto ck
	}
	bs = br
cl:
	ix = m.G1
	if ix == 0 {
		goto cm
	}
	ck = et
	L = eu
cn:
	iB = m.G1
	if iB == 0 {
		goto co
	}
	bt = ck
cp:
	iC = m.G1
	ew = 0
	if base.B2i32(iC == ew)|base.B2i32(bs == ew) != 0 {
		goto cq
	}
	bu = bt
cr:
	iF = m.G1
	if iF == 0 {
		goto cs
	}
	bv = cj
ct:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(bs == 1) != 0 {
		goto cu
	}
	cl = al
cv:
	iK = m.G1
	if iK == 0 {
		goto cw
	}
	cm = aI
	cn = cl
	co = bu
cx:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(bs == 2) != 0 {
		goto cy
	}
s:
	iQ = m.G1
	if iQ == 0 {
		goto cz
	}
t:
	i0 = m.G1
	if i0 == 1 {
		i = f
		j = e
		k = aG
		l = c
		n = aF
		o = K
		p = d
		q = t
		r = 9
		goto a
	}
	goto aW
ci:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 20
	ik = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(aH)))
	im = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	in = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	io = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = il
	al = ip
	et = im
	eu = in
	cj = io
	goto cj
g:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = ct
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cp
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = cs
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 20
	goto t
ck:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	bs = iw
	goto cl
cm:
	iy = m.G0
	ev = iy - 16
	m.G0 = ev
	m.StepsLeft = b - 1
	iz = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	ck = base.B2i32(iA == 2)
	L = ev
	goto cn
co:
	if ck != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = al
	bt = L + 8
	goto cp
cq:
	m.StepsLeft = b - 1
	iD = Fn8830(m, bt)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		cp = aI
		cq = al
		cr = bt
		cs = cj
		ct = 0
		goto g
	}
	bu = iD
	goto cr
cs:
	iG = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bv = iG
	goto ct
cu:
	m.StepsLeft = b - 1
	iI = Fn4000(m, 0, bu, bv, aI, al)
	a = m.M
	b = m.StepsLeft
	ex = 1
	iJ = m.G1
	if iJ == ex {
		cp = aI
		cq = al
		cr = bu
		cs = bv
		ct = ex
		goto g
	}
	cl = iI
	goto cv
cw:
	iL = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cl
	iM = *(*int32)(unsafe.Add(a, _consts[6]))
	cm = iL
	cn = iM
	co = L + 12
	goto cx
cy:
	ey = 1
	m.StepsLeft = b - 1
	iO = Fn8712(m, cm, cn, ey, co)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == ey {
		cp = cm
		cq = cn
		cr = co
		cs = bv
		ct = 2
		goto g
	}
	goto s
cz:
	m.G0 = L + 16
	goto t
aY:
	A = *(*int32)(unsafe.Add(a, uint32(cu+8)))
	eB = A & 3
	eC = eB - 1
	switch eC {
	case 0, 2:
		F = A
		am = eC
		goto d
	default:
	}
	i3 = base.B2i32(A&255 == 14)
	if A&255 == 14 {
		F = A
		am = i3
		goto d
	}
	bw = base.B2i32(A == 0)
	if A == 0 {
		goto u
	}
	if eB != 0 {
		goto u
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if i4&31 == 20 {
		F = A
		am = bw
		goto d
	}
u:
	eD = *(*int32)(unsafe.Add(a, uint32(A+20)))
	cv = eD + 4
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	switch i5 - 1 {
	case 0:
		goto cA
	case 1, 2:
		goto cB
	default:
	}
	F = cv | 1
	am = bw
d:
	i7 = base.B2i32(F&3 != 1)
	if F&3 != 1 {
		bE = F
		aq = i7
		ar = am
		goto m
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(F&-4+8)))
	eE = *(*int32)(unsafe.Add(a, uint32(i8+4)))
	fS = *(*int64)(unsafe.Add(a, uint32(eE+16)))
	if fS&1 == 0 {
		goto cC
	}
	cw = eE + 17
cD:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
	an = cw
	bx = eF
	N = base.B2i32(eF&60 != 4)
	goto aZ
cB:
	i6 = *(*int32)(unsafe.Add(a, uint32(cv)))
	F = i6
	am = bw
	goto d
cA:
	F = cv | 3
	am = bw
	goto d
cC:
	cw = base.I32_wrap_i64(fS)
	goto cD
a0:
	if N != 0 {
		aK = bx
		goto a4
	}
	eG = bx | 512
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(eG)
	by = eG
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn8663(m, g, c)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		i = f
		j = e
		k = an
		l = c
		n = by
		o = N
		p = d
		q = t
		r = 10
		goto a
	}
	goto a3
a5:
	eH = 0
	je = m.G1
	if je == 2 {
		goto cE
	}
	cx = c
	cy = eH
cF:
	jl = m.G1
	if jl == 2 {
		goto cG
	}
	cz = eH
cH:
	js = m.G1
	if js == 0 {
		goto cI
	}
	ao = cx
cJ:
	ju = m.G1
	eJ = 0
	if base.B2i32(ju == eJ)|base.B2i32(cz == eJ) != 0 {
		goto cK
	}
	cA = cy
cL:
	jx = m.G1
	if cA != 0 {
		goto cM
	}
	eK = 1
cN:
	if eK != 0 {
		goto cO
	}
	eN = ao
cP:
	jB = m.G1
	if jB == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jL = m.G1
	if jL == 1 {
		i = f
		j = e
		k = an
		l = c
		n = aK
		o = N
		p = d
		q = t
		r = 11
		goto a
	}
	cB = eR
	goto a6
cE:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 8
	ji = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(ji)))
	jj = *(*int32)(unsafe.Add(a, uint32(eI)))
	jk = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	cx = jj
	cy = jk
	goto cF
w:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = eP
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 4
	jH = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = ao
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = eO
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 8
	eR = 0
	goto v
cG:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	cz = jr
	goto cH
cI:
	m.StepsLeft = b - 1
	jt = Fn7930(m, cx)
	a = m.M
	b = m.StepsLeft
	ao = jt
	goto cJ
cK:
	m.StepsLeft = b - 1
	jv = Fn7672(m, ao)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		eO = cy
		eP = 0
		goto w
	}
	cA = jv
	goto cL
cM:
	eK = jx
	goto cN
cO:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(cz == 1) != 0 {
		goto cR
	}
	eM = ao
cS:
	eN = eM
	goto cP
cR:
	m.StepsLeft = b - 1
	jz = Fn7659(m, ao)
	a = m.M
	b = m.StepsLeft
	eL = 1
	jA = m.G1
	if jA == eL {
		eO = cA
		eP = eL
		goto w
	}
	eM = jz
	goto cS
cQ:
	eR = eN
	goto v
a7:
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = cB
	aL = s + 32
	goto a8
a9:
	bz = 0
	jO = m.G1
	if jO == 2 {
		goto cT
	}
	aN = 16960948
	ap = aL
	eS = bz
	eT = bz
	cC = bz
cU:
	jY = m.G1
	if jY == 2 {
		goto cV
	}
	bA = bz
cW:
	j5 = m.G1
	if j5 == 0 {
		goto cX
	}
	cD = eS
	O = eT
cY:
	j9 = m.G1
	if j9 == 0 {
		goto cZ
	}
	bB = cD
c0:
	ka = m.G1
	eV = 0
	if base.B2i32(ka == eV)|base.B2i32(bA == eV) != 0 {
		goto c1
	}
	bC = bB
c2:
	kd = m.G1
	if kd == 0 {
		goto c3
	}
	bD = cC
c4:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(bA == 1) != 0 {
		goto c5
	}
	cE = ap
c6:
	ki = m.G1
	if ki == 0 {
		goto c7
	}
	cF = aN
	cG = cE
	cH = bC
c8:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(bA == 2) != 0 {
		goto c9
	}
x:
	ko = m.G1
	if ko == 0 {
		goto da
	}
y:
	ky = m.G1
	if ky == 1 {
		i = f
		j = e
		k = aL
		l = c
		n = aK
		o = N
		p = d
		q = t
		r = 12
		goto a
	}
	goto ba
cT:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 20
	jS = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(aM)))
	jU = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	jX = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = jT
	ap = jX
	eS = jU
	eT = jV
	cC = jW
	goto cU
h:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = cM
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 4
	ku = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = cI
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = cL
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 20
	goto y
cV:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	bA = j4
	goto cW
cX:
	j6 = m.G0
	eU = j6 - 16
	m.G0 = eU
	m.StepsLeft = b - 1
	j7 = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	cD = base.B2i32(j8 == 2)
	O = eU
	goto cY
cZ:
	if cD != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ap
	bB = O + 8
	goto c0
c1:
	m.StepsLeft = b - 1
	kb = Fn8830(m, bB)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		cI = aN
		cJ = ap
		cK = bB
		cL = cC
		cM = 0
		goto h
	}
	bC = kb
	goto c2
c3:
	ke = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bD = ke
	goto c4
c5:
	m.StepsLeft = b - 1
	kg = Fn4000(m, 0, bC, bD, aN, ap)
	a = m.M
	b = m.StepsLeft
	eW = 1
	kh = m.G1
	if kh == eW {
		cI = aN
		cJ = ap
		cK = bC
		cL = bD
		cM = eW
		goto h
	}
	cE = kg
	goto c6
c7:
	kj = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cE
	kk = *(*int32)(unsafe.Add(a, _consts[6]))
	cF = kj
	cG = kk
	cH = O + 12
	goto c8
c9:
	eX = 1
	m.StepsLeft = b - 1
	km = Fn8712(m, cF, cG, eX, cH)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == eX {
		cI = cF
		cJ = cG
		cK = cH
		cL = bD
		cM = 2
		goto h
	}
	goto x
da:
	m.G0 = O + 16
	goto y
bb:
	eY = 0
	kB = m.G1
	if kB == 2 {
		goto db
	}
	cN = c
	cO = eY
dc:
	kI = m.G1
	if kI == 2 {
		goto dd
	}
	cP = eY
de:
	kP = m.G1
	if kP == 0 {
		goto df
	}
	as = cN
dg:
	kR = m.G1
	e0 = 0
	if base.B2i32(kR == e0)|base.B2i32(cP == e0) != 0 {
		goto dh
	}
	cQ = cO
di:
	kU = m.G1
	if cQ != 0 {
		goto dj
	}
	e1 = 1
dk:
	if e1 != 0 {
		goto dl
	}
	e4 = as
dm:
	kY = m.G1
	if kY == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	k8 = m.G1
	if k8 == 1 {
		i = f
		j = e
		k = bE
		l = c
		n = aq
		o = ar
		p = d
		q = t
		r = 13
		goto a
	}
	aP = e8
	goto bc
db:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 8
	kF = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(kF)))
	kG = *(*int32)(unsafe.Add(a, uint32(eZ)))
	kH = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	cN = kG
	cO = kH
	goto dc
A:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = e6
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 4
	k4 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = as
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = e5
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 8
	e8 = 0
	goto z
dd:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	cP = kO
	goto de
df:
	m.StepsLeft = b - 1
	kQ = Fn7930(m, cN)
	a = m.M
	b = m.StepsLeft
	as = kQ
	goto dg
dh:
	m.StepsLeft = b - 1
	kS = Fn7672(m, as)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		e5 = cO
		e6 = 0
		goto A
	}
	cQ = kS
	goto di
dj:
	e1 = kU
	goto dk
dl:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(cP == 1) != 0 {
		goto do
	}
	e3 = as
dp:
	e4 = e3
	goto dm
do:
	m.StepsLeft = b - 1
	kW = Fn7659(m, as)
	a = m.M
	b = m.StepsLeft
	e2 = 1
	kX = m.G1
	if kX == e2 {
		e5 = cQ
		e6 = e2
		goto A
	}
	e3 = kW
	goto dp
dn:
	e8 = e4
	goto z
bd:
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	goto be
bf:
	bF = 0
	lb = m.G1
	if lb == 2 {
		goto dq
	}
	aR = 16958945
	at = s
	e9 = bF
	fa = bF
	cR = bF
dr:
	ll = m.G1
	if ll == 2 {
		goto ds
	}
	bG = bF
dt:
	ls = m.G1
	if ls == 0 {
		goto du
	}
	cS = e9
	P = fa
dv:
	lw = m.G1
	if lw == 0 {
		goto dw
	}
	bH = cS
dx:
	lx = m.G1
	fc = 0
	if base.B2i32(lx == fc)|base.B2i32(bG == fc) != 0 {
		goto dy
	}
	bI = bH
dz:
	lA = m.G1
	if lA == 0 {
		goto dA
	}
	bJ = cR
dB:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(bG == 1) != 0 {
		goto dC
	}
	cT = at
dD:
	lF = m.G1
	if lF == 0 {
		goto dE
	}
	cU = aR
	cV = cT
	cW = bI
dF:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(bG == 2) != 0 {
		goto dG
	}
B:
	lL = m.G1
	if lL == 0 {
		goto dH
	}
C:
	lV = m.G1
	if lV == 1 {
		i = f
		j = e
		k = aP
		l = c
		n = aq
		o = ar
		p = d
		q = t
		r = 14
		goto a
	}
	goto bg
dq:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 20
	lf = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(lf)))
	lg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	lh = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	li = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	lj = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	lk = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aR = lg
	at = lk
	e9 = lh
	fa = li
	cR = lj
	goto dr
i:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = c1
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cX
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = c0
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 20
	goto C
ds:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 4
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	bG = lr
	goto dt
du:
	lt = m.G0
	fb = lt - 16
	m.G0 = fb
	m.StepsLeft = b - 1
	lu = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	cS = base.B2i32(lv == 2)
	P = fb
	goto dv
dw:
	if cS != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = at
	bH = P + 8
	goto dx
dy:
	m.StepsLeft = b - 1
	ly = Fn8830(m, bH)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		cX = aR
		cY = at
		cZ = bH
		c0 = cR
		c1 = 0
		goto i
	}
	bI = ly
	goto dz
dA:
	lB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bJ = lB
	goto dB
dC:
	m.StepsLeft = b - 1
	lD = Fn4000(m, 0, bI, bJ, aR, at)
	a = m.M
	b = m.StepsLeft
	fd = 1
	lE = m.G1
	if lE == fd {
		cX = aR
		cY = at
		cZ = bI
		c0 = bJ
		c1 = fd
		goto i
	}
	cT = lD
	goto dD
dE:
	lG = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cT
	lH = *(*int32)(unsafe.Add(a, _consts[6]))
	cU = lG
	cV = lH
	cW = P + 12
	goto dF
dG:
	fe = 1
	m.StepsLeft = b - 1
	lJ = Fn8712(m, cU, cV, fe, cW)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == fe {
		cX = cU
		cY = cV
		cZ = cW
		c0 = bJ
		c1 = 2
		goto i
	}
	goto B
dH:
	m.G0 = P + 16
	goto C
bi:
	ff = 0
	lY = m.G1
	if lY == 2 {
		goto dI
	}
	c3 = c
	c4 = ff
dJ:
	l8 = m.G1
	if l8 == 2 {
		goto dK
	}
	c5 = ff
dL:
	mf = m.G1
	if mf == 0 {
		goto dM
	}
	au = c3
dN:
	mh = m.G1
	fh = 0
	if base.B2i32(mh == fh)|base.B2i32(c5 == fh) != 0 {
		goto dO
	}
	c6 = c4
dP:
	mk = m.G1
	if c6 != 0 {
		goto dQ
	}
	fi = 1
dR:
	if fi != 0 {
		goto dS
	}
	fl = au
dT:
	mo = m.G1
	if mo == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	my = m.G1
	if my == 1 {
		i = f
		j = e
		k = c2
		l = c
		n = bK
		o = bL
		p = d
		q = t
		r = 15
		goto a
	}
	c7 = fp
	goto bj
dI:
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 - 8
	l5 = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(l5)))
	l6 = *(*int32)(unsafe.Add(a, uint32(fg)))
	l7 = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	c3 = l6
	c4 = l7
	goto dJ
E:
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = fn
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 4
	mu = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = au
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = fm
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 8
	fp = 0
	goto D
dK:
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb - 4
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	c5 = me
	goto dL
dM:
	m.StepsLeft = b - 1
	mg = Fn7930(m, c3)
	a = m.M
	b = m.StepsLeft
	au = mg
	goto dN
dO:
	m.StepsLeft = b - 1
	mi = Fn7672(m, au)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		fm = c4
		fn = 0
		goto E
	}
	c6 = mi
	goto dP
dQ:
	fi = mk
	goto dR
dS:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(c5 == 1) != 0 {
		goto dV
	}
	fk = au
dW:
	fl = fk
	goto dT
dV:
	m.StepsLeft = b - 1
	mm = Fn7659(m, au)
	a = m.M
	b = m.StepsLeft
	fj = 1
	mn = m.G1
	if mn == fj {
		fm = c6
		fn = fj
		goto E
	}
	fk = mm
	goto dW
dU:
	fp = fl
	goto D
bk:
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = c7
	bM = s + 48
	goto bl
bm:
	bN = 0
	mB = m.G1
	if mB == 2 {
		goto dX
	}
	aU = 16967542
	av = bM
	fq = bN
	fr = bN
	c8 = bN
dY:
	mL = m.G1
	if mL == 2 {
		goto dZ
	}
	bO = bN
d0:
	mS = m.G1
	if mS == 0 {
		goto d1
	}
	c9 = fq
	Q = fr
d2:
	mW = m.G1
	if mW == 0 {
		goto d3
	}
	bP = c9
d4:
	mX = m.G1
	ft = 0
	if base.B2i32(mX == ft)|base.B2i32(bO == ft) != 0 {
		goto d5
	}
	bQ = bP
d6:
	m0 = m.G1
	if m0 == 0 {
		goto d7
	}
	bR = c8
d8:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(bO == 1) != 0 {
		goto d9
	}
	da = av
ea:
	m5 = m.G1
	if m5 == 0 {
		goto eb
	}
	db = aU
	dc = da
	dd = bQ
ec:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(bO == 2) != 0 {
		goto ed
	}
F:
	nb = m.G1
	if nb == 0 {
		goto ee
	}
G:
	nl = m.G1
	if nl == 1 {
		i = f
		j = e
		k = bM
		l = c
		n = bK
		o = bL
		p = d
		q = t
		r = 16
		goto a
	}
	goto bn
dX:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 20
	mF = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(aT)))
	mH = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	mI = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	mJ = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	mK = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = mG
	av = mK
	fq = mH
	fr = mI
	c8 = mJ
	goto dY
j:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = di
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = de
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = dh
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 20
	goto G
dZ:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 4
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	bO = mR
	goto d0
d1:
	mT = m.G0
	fs = mT - 16
	m.G0 = fs
	m.StepsLeft = b - 1
	mU = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	c9 = base.B2i32(mV == 2)
	Q = fs
	goto d2
d3:
	if c9 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = av
	bP = Q + 8
	goto d4
d5:
	m.StepsLeft = b - 1
	mY = Fn8830(m, bP)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		de = aU
		df = av
		dg = bP
		dh = c8
		di = 0
		goto j
	}
	bQ = mY
	goto d6
d7:
	m1 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bR = m1
	goto d8
d9:
	m.StepsLeft = b - 1
	m3 = Fn4000(m, 0, bQ, bR, aU, av)
	a = m.M
	b = m.StepsLeft
	fu = 1
	m4 = m.G1
	if m4 == fu {
		de = aU
		df = av
		dg = bQ
		dh = bR
		di = fu
		goto j
	}
	da = m3
	goto ea
eb:
	m6 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = da
	m7 = *(*int32)(unsafe.Add(a, _consts[6]))
	db = m6
	dc = m7
	dd = Q + 12
	goto ec
ed:
	fv = 1
	m.StepsLeft = b - 1
	m9 = Fn8712(m, db, dc, fv, dd)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == fv {
		de = db
		df = dc
		dg = dd
		dh = bR
		di = 2
		goto j
	}
	goto F
ee:
	m.G0 = Q + 16
	goto G
bo:
	fw = e + 4
	dj = f - 1
	if dj != 0 {
		f = dj
		e = fw
		ea = Z
		b9 = c
		Y = aa
		z = ab
		u = t
		goto aq
	}
	fx = dj
	fy = fw
	goto bp
bq:
	m.G0 = s - -64
	m.StepsLeft = b
	return 2
bs:
	fz = 1
	m.StepsLeft = b - 1
	Fn8601(m, bS, fz, -1)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == fz {
		i = bS
		j = dk
		k = dl
		l = dm
		n = dn
		o = do
		p = dp
		q = dq
		r = 17
		goto a
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	m.StepsLeft = b - 1
	Fn4103(m, g)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		i = aW
		j = aX
		k = aY
		l = aZ
		n = a0
		o = a1
		p = a2
		q = a3
		r = 18
		goto a
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	nv = *(*int32)(unsafe.Add(a, uint32(s)+60))
	bT = nv
	goto bA
bB:
	dy = 0
	nx = m.G1
	if nx == 2 {
		goto ef
	}
	aw = g
	dz = bT
	fB = dy
	fC = dy
eg:
	nG = m.G1
	if nG == 2 {
		goto eh
	}
	dA = dy
ei:
	nN = m.G1
	if nN == 0 {
		goto ej
	}
	bV = fB
	dB = fC
ek:
	nP = m.G1
	fF = 0
	if base.B2i32(nP == fF)|base.B2i32(dA == fF) != 0 {
		goto el
	}
	dC = bV
em:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(dA == 1) != 0 {
		goto en
	}
eo:
	nU = m.G1
	if nU == 0 {
		goto ep
	}
eq:
	n4 = m.G1
	if n4 == 1 {
		i = bT
		j = dr
		k = ds
		l = dt
		n = du
		o = dv
		p = dw
		q = dx
		r = 19
		goto a
	}
	goto bC
ef:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 16
	nB = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(bU)))
	nD = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	nE = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	nF = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	aw = nC
	dz = nF
	fB = nD
	fC = nE
	goto eg
H:
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = fI
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + 4
	n0 = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aw
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = fH
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = dB
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 16
	goto eq
eh:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 4
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	dA = nM
	goto ei
ej:
	if aw == 0 {
		goto k
	}
	if aw&3 != 0 {
		goto k
	}
	nO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if nO&31 != 3 {
		goto k
	}
	fD = 41
	fE = 16978003
er:
	bV = fE
	dB = fD
	goto ek
k:
	fD = 40
	fE = 16977815
	goto er
el:
	m.StepsLeft = b - 1
	nQ = Fn7536(m, bV, dB)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		fH = bV
		fI = 0
		goto H
	}
	dC = nQ
	goto em
en:
	m.StepsLeft = b - 1
	Fn4121(m, dC, aw, dz)
	a = m.M
	b = m.StepsLeft
	fG = 1
	nT = m.G1
	if nT == fG {
		fH = dC
		fI = fG
		goto H
	}
	goto eo
ep:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	dD = 0
	n7 = m.G1
	if n7 == 2 {
		goto es
	}
	ax = g
	bY = G
	dE = dD
	fJ = dD
et:
	og = m.G1
	if og == 2 {
		goto eu
	}
	dF = dD
ev:
	on = m.G1
	if on == 0 {
		goto ew
	}
	b1 = dE
	dH = fJ
ex:
	or = m.G1
	fM = 0
	if base.B2i32(or == fM)|base.B2i32(dF == fM) != 0 {
		goto ey
	}
	dI = b1
ez:
	ou = m.G1
	if ou == 0 {
		goto eA
	}
	dJ = bY
eB:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(dF == 1) != 0 {
		goto eC
	}
eD:
	oy = m.G1
	if oy == 0 {
		goto eE
	}
eF:
	oI = m.G1
	if oI == 1 {
		i = R
		j = S
		k = T
		l = G
		n = U
		o = V
		p = W
		q = X
		r = 20
		goto a
	}
	goto bF
es:
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa - 16
	ob = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(ob)))
	oc = *(*int32)(unsafe.Add(a, uint32(bX)))
	od = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	oe = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	of = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	ax = oc
	bY = of
	dE = od
	fJ = oe
	goto et
I:
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = fQ
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 4
	oE = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ax
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = fO
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = fP
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = dH
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 16
	goto eF
eu:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 4
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	dF = om
	goto ev
ew:
	dG = 0
	if ax == dG {
		bZ = dG
		goto J
	}
	if ax&3 != 0 {
		bZ = dG
		goto J
	}
	oo = *(*int32)(unsafe.Add(a, uint32(ax)))
	bZ = base.B2i32(oo&31 == 3)
J:
	b0 = dE << 2 & 12
	if bZ != 0 {
		goto eG
	}
	fK = b0 + 17967620
eH:
	op = *(*int32)(unsafe.Add(a, uint32(fK)))
	if bZ != 0 {
		goto eI
	}
	fL = b0 + 17967588
eJ:
	oq = *(*int32)(unsafe.Add(a, uint32(fL)))
	b1 = oq
	dH = op
	goto ex
eG:
	fK = b0 + 17967636
	goto eH
eI:
	fL = b0 + 17967604
	goto eJ
ey:
	m.StepsLeft = b - 1
	os = Fn7536(m, dH, b1)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		fO = bY
		fP = b1
		fQ = 0
		goto I
	}
	dI = os
	goto ez
eA:
	m.StepsLeft = b - 1
	ov = Fn4010(m, bY)
	a = m.M
	b = m.StepsLeft
	dJ = ov
	goto eB
eC:
	m.StepsLeft = b - 1
	Fn4121(m, dI, ax, dJ)
	a = m.M
	b = m.StepsLeft
	fN = 1
	ox = m.G1
	if ox == fN {
		fO = dJ
		fP = dI
		fQ = fN
		goto I
	}
	goto eD
eE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+176)))
	if uint32(b) <= uint32(l1) {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch e - 10 {
	case 0:
		d = 1
		goto b
	default:
	case 3:
		goto c
	}
a:
	d = 0
b:
	return d
c:
	c = l1 + 1
	if uint32(b) <= uint32(c) {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f != 10 {
		goto a
	}
	return 2
}
func Fn9646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	k := m.StepsLeft
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	a := m.M
	var w, b5, b6, b7, b8, b9, o, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, ak, B, C, D, aI, t, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, co, cp, cq, cr, cs, ct, cu, y, cv, bc, bd, W, be int32
	var al, cw, bf, bg, E, am, aJ, c, bh, an, j, aK, l, cx, cy, ao int32
	var cz, bi, cA, cB, O, cC, cD, cE, ap, aq, cF, cG, bj, cH, b, cI int32
	var bk, aL, r, cJ, cK, aM, bl, bm, bn, cL, cM, aN, bo, bp, bq, br int32
	var cN, X, cO, bs, aO, cP, Y, ar, cQ, cR, cS, aP, cT, bt, as, cU int32
	var bu, bv, bw, bx, n, cV, at, cW, Z, aQ, cX, by, aa, cY, P, cZ int32
	var bz, bA, ab, c0, Q, c1, x, au, bB, bC, bD, aR, bE, c2, ac, c3 int32
	var ad, c4, R, bF, c5, bG, bH, bI, ae, F, z, u, A, c6, c7, av int32
	var c8, c9, da, aw, db, dc, bJ, dd, de, ax, df, dg, dh, aS, di, dj int32
	var dk, ay, az, af, dl, dm, dn, aT, do, bK, dp, aU, bL, S, aV, aW int32
	var aX, dq, dr, bM, bN, bO, v, T, s, p, U, V, ds, aY, dt, aZ int32
	var du, aA, dv, aB, dw, ag, aC, dx, ah, bP, dy, a0, bQ, aD, bR, bS int32
	var dz, bT, bU, bV, bW, bX, d, h, f, e, i, g, dA, bY, bZ, dB int32
	var aE, ai, a1, dC, dD, dE, a2, dF, aj, a3, dG, b0, b1, b2, aF, aG int32
	var aH, dH, b3, b4, dI, G, H, I, J, K, L, N, dJ, dK, dL, dM int32
	var dN, dO, q, dP, dQ, dR int32
	w = 0
	b5 = m.G1
	if b5 == 2 {
		goto f
	}
	ak = l0
	B = l1
	C = l2
	D = l3
	aI = l4
	t = l5
	a4 = w
	a5 = w
	a6 = w
	a7 = w
	a8 = w
	a9 = w
	ba = w
	bb = w
g:
	co = m.G1
	if co == 2 {
		goto h
	}
	y = w
i:
	cv = m.G1
	if cv == 0 {
		goto j
	}
	W = a4
	be = a5
	al = a6
k:
	cw = m.G1
	if cw == 0 {
		goto l
	}
	bg = aI
	E = a9
	am = ba
	aJ = bb
m:
	c = bg
	bh = W
	an = be
	j = al
	aK = a7
	l = a8
n:
	k--
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	cx = m.G1
	if cx == 0 {
		goto o
	}
	ao = bh
p:
	cz = m.G1
	bi = 0
	if base.B2i32(cz == bi)|base.B2i32(y == bi) != 0 {
		goto q
	}
	O = ao
r:
	cC = m.G1
	if cC == 0 {
		goto s
	}
	ap = an
	aq = aK
t:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(y == 1) != 0 {
		goto u
	}
	b = ap
v:
	cI = m.G1
	if cI == 0 {
		goto w
	}
	aL = O
	r = aq
x:
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
	X = aL
z:
	cO = m.G1
	if cO == 0 {
		goto A
	}
	Y = X
	ar = j
B:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(y == 2) != 0 {
		goto C
	}
	aP = ar
D:
	cT = m.G1
	if cT == 0 {
		goto E
	}
	bt = Y
	as = aP
F:
	cU = m.G1
	if cU == 0 {
		goto G
	}
	bx = bt
	n = as
H:
	cV = m.G1
	if cV != 0 {
		goto I
	}
	at = base.B2i32(125217 < uint32(b))
J:
	cW = m.G1
	if cW == 0 {
		goto K
	}
	ae = at
	F = b
	z = n
	u = r
	A = l
L:
	c6 = m.G1
	if c6 == 0 {
		goto M
	}
	av = ae
N:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(y == 3) != 0 {
		goto O
	}
	aw = av
P:
	db = m.G1
	if db == 0 {
		goto Q
	}
	bJ = aw
R:
	dd = m.G1
	if dd == 0 {
		goto S
	}
	ax = bJ
T:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(y == 4) != 0 {
		goto U
	}
	aS = ax
V:
	di = m.G1
	if di == 0 {
		goto W
	}
	ay = c
	az = aS
	af = F
X:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(y == 5) != 0 {
		goto Y
	}
	aT = ay
Z:
	do = m.G1
	if do == 0 {
		goto aa
	}
	aU = aT
	bL = az
	S = af
	aV = z
	aW = u
	aX = A
ab:
	dq = m.G1
	if dq == 0 {
		goto ac
	}
	bM = bL
	bN = aW
	bO = aX
ad:
	v = aU
	T = bM
	s = S
	p = aV
	U = bN
	V = bO
c:
	ds = m.G1
	if ds == 0 {
		goto ae
	}
	bT = T
	bU = s
	bV = p
	bW = U
	bX = V
af:
	d = v
	h = bT
	f = bU
	e = bV
	i = bW
	g = bX
a:
	dA = m.G1
	if dA == 0 {
		goto ag
	}
	aE = h
	ai = e
	a1 = i
ah:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(y == 6) != 0 {
		goto ai
	}
	a2 = aE
aj:
	dF = m.G1
	if dF == 0 {
		goto ak
	}
	b1 = d
	b2 = a2
al:
	aF = b1
	aG = b2
	aH = ai
e:
	dH = m.G1
	if dH == 0 {
		goto am
	}
	b3 = aG
an:
	b4 = b3
ao:
	dI = m.G1
	if dI == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 56
	b9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+32))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+36))
	cj = *(*int32)(unsafe.Add(a, uint32(o)+40))
	ck = *(*int32)(unsafe.Add(a, uint32(o)+44))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+48))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+52))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ak = ca
	B = cn
	C = cb
	D = cc
	aI = cd
	t = ce
	a4 = cf
	a5 = cg
	a6 = ch
	a7 = ci
	a8 = cj
	a9 = ck
	ba = cl
	bb = cm
	goto g
b:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = N
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = aJ
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 56
	m.StepsLeft = k
	return 0
h:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	y = cu
	goto i
j:
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	W = base.B2i32(uint32(bd) < uint32(C))
	be = bd
	al = bc<<3&196608 | bc
	goto k
l:
	if W == 0 {
		goto aq
	}
	bf = aI - 12
	if uint32(bf) < uint32(D) {
		goto ar
	}
	bg = D
	E = t + 28
	am = bf
	aJ = t + 20
	goto m
aq:
	aF = D
	aG = W
	aH = al
	goto e
ar:
	aF = D
	aG = W
	aH = al
	goto e
o:
	cy = *(*int32)(unsafe.Add(a, uint32(t)))
	ao = cy
	goto p
q:
	m.StepsLeft = k - 1
	cA = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, an, C, t)
	a = m.M
	k = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		G = c
		H = ao
		I = an
		J = j
		K = aK
		L = l
		N = 0
		goto b
	}
	O = cA
	goto r
s:
	if O < 0 {
		b4 = O
		goto ao
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cE = *(*int32)(unsafe.Add(a, uint32(B)))
	ap = cE
	aq = cD
	goto t
u:
	m.StepsLeft = k - 1
	cG = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ap, C, t)
	a = m.M
	k = m.StepsLeft
	bj = 1
	cH = m.G1
	if cH == bj {
		G = c
		H = O
		I = ap
		J = j
		K = aq
		L = l
		N = bj
		goto b
	}
	b = cG
	goto v
w:
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bk + O
	aL = base.B2i32(122 < uint32(b))
	r = bk
	goto x
y:
	if aL == 0 {
		goto as
	}
	br = j & 4194304
	if br != 0 {
		d = c
		h = br
		f = b
		e = j
		i = r
		g = l
		goto a
	}
	cN = base.B2i32(uint32(b) < 181)
	if uint32(b) < 181 {
		d = c
		h = cN
		f = b
		e = j
		i = r
		g = l
		goto a
	}
	X = b - 304
	goto z
as:
	if 97 <= uint32(b) {
		goto at
	}
	cL = base.B2i32(uint32(b-91) < 4294967270)
	if uint32(b-91) < 4294967270 {
		d = c
		h = cL
		f = b
		e = j
		i = r
		g = l
		goto a
	}
	cM = base.B2i32(j&540672 == 0)
	if j&540672 == 0 {
		d = c
		h = cM
		f = b
		e = j
		i = r
		g = l
		goto a
	}
	aN = b | 32
	if b == 73 {
		goto au
	}
	bo = aN
av:
	bp = int32(uint32(j&1048576) >> 20)
	if bp != 0 {
		goto aw
	}
	bq = aN
ax:
	d = c
	h = aN
	f = bq
	e = j | 262144
	i = bp
	g = l
	goto a
at:
	cK = base.B2i32(j&8192 == 0)
	if j&8192 == 0 {
		d = c
		h = cK
		f = b
		e = j
		i = r
		g = l
		goto a
	}
	aM = b - 32
	if b == 105 {
		goto ay
	}
	bl = aM
az:
	bm = int32(uint32(j&1048576) >> 20)
	if bm != 0 {
		goto aA
	}
	bn = aM
aB:
	d = c
	h = aM
	f = bn
	e = j | 262144
	i = bm
	g = l
	goto a
ay:
	bl = 304
	goto az
aA:
	bn = bl
	goto aB
au:
	bo = 305
	goto av
aw:
	bq = bo
	goto ax
A:
	switch X {
	case 0:
	case 1:
		bt = X
		as = j
		goto F
	default:
		bx = X
		n = j
		goto H
	}
	bs = j & 540672
	if bs == 0 {
		goto aC
	}
	aO = j | 262144
	if j&1048576 != 0 {
		goto aD
	}
	cP = *(*int32)(unsafe.Add(a, uint32(E)))
	Y = aO
	ar = cP
	goto B
aC:
	d = c
	h = bs
	f = 304
	e = j
	i = r
	g = l
	goto a
aD:
	d = c
	h = aO
	f = 105
	e = aO
	i = r
	g = l
	goto a
C:
	m.StepsLeft = k - 1
	cR = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, 105, c, t)
	a = m.M
	k = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		G = c
		H = Y
		I = b
		J = ar
		K = r
		L = l
		N = 2
		goto b
	}
	aP = cR
	goto D
E:
	d = c + aP
	h = Y
	f = 775
	e = Y
	i = r
	g = l
	goto a
G:
	bu = as & 8192
	if bu != 0 {
		goto aE
	}
	bv = 305
aF:
	bw = bu << 5
	d = c
	h = bw
	f = bv
	e = as | bw
	i = r
	g = l
	goto a
aE:
	bv = 73
	goto aF
I:
	at = bx
	goto J
K:
	if at != 0 {
		aU = c
		bL = at
		S = b
		aV = n
		aW = r
		aX = l
		goto ab
	}
	Z = int32(uint32(b) >> 14)
	aQ = 1
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<(uint(aQ)%32))+uint32(_consts[64]))))
	by = 127
	aa = int32(uint32(b)>>7) & by
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<(uint(aQ)%32))+uint32(_consts[64]))))
	P = b & by
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(P<<(uint(aQ)%32))+uint32(_consts[65]))))
	bz = cX + (cY + cZ)
	if 3205 < uint32(bz) {
		v = c
		T = aa
		s = b
		p = n
		U = Z
		V = P
		goto c
	}
	bA = int32(*(*int16)(unsafe.Add(a, uint32(bz<<1)+uint32(_consts[66]))))
	if bA < 0 {
		v = c
		T = aa
		s = b
		p = n
		U = Z
		V = P
		goto c
	}
	ab = bA * 20
	if ab+18538996 == 0 {
		v = c
		T = aa
		s = b
		p = n
		U = Z
		V = P
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[67])))
	if c0 != b {
		v = c
		T = aa
		s = b
		p = n
		U = Z
		V = P
		goto c
	}
	Q = n & 32768
	if Q == 0 {
		goto aG
	}
	c1 = base.B2i32(47 < uint32(b-7312))
	if !(47 < uint32(b-7312)) {
		d = c
		h = Q
		f = b - 3008
		e = n | 262144
		i = c1
		g = P
		goto a
	}
aG:
	x = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[68])))
	au = x & 8388608
	if au != 0 {
		goto aH
	}
	bB = 0
aI:
	if bB != 0 {
		d = c
		h = Q
		f = b
		e = n
		i = au
		g = x
		goto a
	}
	bC = n & x
	if bC&-4194312 == 0 {
		d = c
		h = Q
		f = b
		e = n
		i = au
		g = x
		goto a
	}
	if bC&8617984 != 0 {
		goto aJ
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[69])))
	bG = c5
	bH = ab + 18539004
	bI = x & 7
aK:
	ae = bI - 1
	F = bG
	z = n | 262144
	u = bH
	A = x
	goto L
aH:
	bB = Q
	goto aI
aJ:
	bD = int32(uint32(x)>>1) & 4092
	aR = bD + 18143552
	if au != 0 {
		goto aL
	}
	ac = aR
aM:
	if x&32768 != 0 {
		goto aN
	}
	ad = ac
aO:
	if x&131072 == 0 {
		R = ad
		goto d
	}
	if n&131072 != 0 {
		R = ad
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	R = ad + int32(uint32(c4)>>23)&508
d:
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	bG = bF & 33554431
	bH = R + 4
	bI = int32(uint32(bF) >> 25)
	goto aK
aL:
	bE = 24576
	if n&bE == bE {
		R = aR
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[70])))
	ac = int32(uint32(c2)>>23)&508 + aR
	goto aM
aN:
	if Q != 0 {
		R = ac
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = ac + int32(uint32(c3)>>23)&508
	goto aO
M:
	switch ae {
	case 0:
		d = c
		h = ae
		f = F
		e = z
		i = u
		g = A
		goto a
	case 1:
	default:
		bJ = ae
		goto R
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(E)))
	av = c7
	goto N
O:
	m.StepsLeft = k - 1
	c9 = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, F, c, t)
	a = m.M
	k = m.StepsLeft
	da = m.G1
	if da == 1 {
		G = c
		H = av
		I = F
		J = z
		K = u
		L = A
		N = 3
		goto b
	}
	aw = c9
	goto P
Q:
	dc = *(*int32)(unsafe.Add(a, uint32(u)))
	d = c + aw
	h = aw
	f = dc
	e = z
	i = u
	g = A
	goto a
S:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	ax = de
	goto T
U:
	m.StepsLeft = k - 1
	dg = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, F, c, t)
	a = m.M
	k = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		G = c
		H = ax
		I = F
		J = z
		K = u
		L = A
		N = 4
		goto b
	}
	aS = dg
	goto V
W:
	dj = *(*int32)(unsafe.Add(a, uint32(E)))
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	ay = dk
	az = dj
	af = c + aS
	goto X
Y:
	m.StepsLeft = k - 1
	dm = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ay, af, t)
	a = m.M
	k = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		G = ay
		H = az
		I = af
		J = z
		K = u
		L = A
		N = 5
		goto b
	}
	aT = dm
	goto Z
aa:
	bK = u + 4
	dp = *(*int32)(unsafe.Add(a, uint32(bK)))
	d = aT + af
	h = bK
	f = dp
	e = z
	i = u
	g = A
	goto a
ac:
	dr = base.B2i32(125251 < uint32(S))
	if 125251 < uint32(S) {
		d = aU
		h = dr
		f = S
		e = aV
		i = aW
		g = aX
		goto a
	}
	bM = 82
	bN = 7
	bO = S & 127
	goto ad
ae:
	aY = 1
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(U<<(uint(aY)%32))+uint32(_consts[71]))))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(V<<(uint(aY)%32))+uint32(_consts[72]))))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(aY)%32))+uint32(_consts[73]))))
	aA = dt + (aZ + du)
	dv = base.B2i32(2901 < uint32(aA))
	if 2901 < uint32(aA) {
		d = v
		h = aA
		f = s
		e = p
		i = dv
		g = aZ
		goto a
	}
	aB = int32(*(*int16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[74]))))
	dw = base.B2i32(aB < 0)
	if aB < 0 {
		d = v
		h = aB
		f = s
		e = p
		i = dw
		g = aZ
		goto a
	}
	ag = aB * 20
	aC = ag + 18112308
	dx = base.B2i32(aC == 0)
	if aC == 0 {
		d = v
		h = ag
		f = s
		e = p
		i = dx
		g = aC
		goto a
	}
	ah = ag + 18112304
	bP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[75])))
	dy = base.B2i32(s != bP)
	if s != bP {
		d = v
		h = dy
		f = s
		e = p
		i = ah
		g = aC
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[76])))
	if p&32768 != 0 {
		goto aP
	}
aQ:
	aD = a0 & p
	bR = base.B2i32(aD&-4194312 == 0)
	if aD&-4194312 == 0 {
		d = v
		h = aD
		f = s
		e = p
		i = ah
		g = bR
		goto a
	}
	bS = ah + int32(uint32(aD)>>13)&4 + 8
	dz = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = bS
	bU = dz
	bV = p | 262144
	bW = ah
	bX = bR
	goto af
aP:
	bQ = a0 & 8388608
	if bQ != 0 {
		d = v
		h = a0
		f = s
		e = p
		i = ah
		g = bQ
		goto a
	}
	goto aQ
ag:
	bY = e & 32768
	if bY != 0 {
		goto aR
	}
	bZ = e
aS:
	dB = *(*int32)(unsafe.Add(a, uint32(E)))
	aE = dB
	ai = bZ
	a1 = bY
	goto ah
aR:
	bZ = e ^ 253952
	goto aS
ai:
	m.StepsLeft = k - 1
	dD = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, f, d, t)
	a = m.M
	k = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		G = d
		H = aE
		I = f
		J = ai
		K = a1
		L = g
		N = 6
		goto b
	}
	a2 = dD
	goto aj
ak:
	aj = d + a2
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	dG = base.B2i32(uint32(C) <= uint32(a3))
	if uint32(C) <= uint32(a3) {
		aF = aj
		aG = dG
		aH = ai
		goto e
	}
	b0 = base.B2i32(uint32(aj) <= uint32(am))
	if uint32(aj) <= uint32(am) {
		c = aj
		bh = b0
		an = a3
		j = ai
		aK = a1
		l = g
		goto n
	}
	b1 = aj
	b2 = b0
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aH
	b3 = aF - D
	goto an
ap:
	m.StepsLeft = k
	return b4
}
