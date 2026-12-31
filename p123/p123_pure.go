package p123

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p113"
	"math"
	"unsafe"
)

func Fn39(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, df, dg, dh, di, dj, E, dk, dl, dm, dn, L, F, aC, N, do int32
	var dp, dq, dr, ds, dt, du, ac, dv, t, c, ad, j, k, d, u, v int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, l, z, aW, aX, n, q, e, w, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, dw, dx, dy int32
	var o, r, f, x, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, dz, dA, dB, p, s, g, y, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, dC int32
	var dD, dE, dF, dG, G, O, H, bQ, bR, ae, af, P, Q, R, ag, h int32
	var ah, dH, bS, bT, dI, dJ, dK, dL, dM, bU, dN, dO, ai, bV, dP, dQ int32
	var dR, dS, dT, dU, dV, bW, dW, dX, aj, dY, bX, dZ, d0, d1, d2, d3 int32
	var d4, d5, bY, d6, d7, d8, d9, ea, bZ, eb, ak, ec, ed, ee, ef, al int32
	var am, an, eg, ao, eh, ei, ej, ek, el, I, em, en, eo, ep, eq, A int32
	var ap, B, b0, S, er, es, et, eu, ev, ew, ex, aq, ey, T, ez, U int32
	var eA, b1, V, W, eB, b2, eC, eD, X, eE, b3, ar, b4, b5, eF, b6 int32
	var b7, b8, b9, eG, ca, eH, eI, cb, cc, cd, ce, eJ, eK, eL, eM, eN int32
	var eO, J, eP, eQ, eR, cf, eS, eT, i, C, eU, cg, ch, eV, ci, cj int32
	var eW, Y, eX, D, eY, as, ck, cl, cm, cn, co, at, cp, cq, cr, au int32
	var cs, eZ, av, aw, ct, e0, e1, e2, ax, cu, e3, e4, cv, cw, cx, cy int32
	var e5, e6, e7, e8, e9, fa, K, fb, fc, fd int32
	var fe, cz, ay, Z, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, ff, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, az, aa, aA int64
	var fg, de, aB int64
	_ = eX
	ab = 0
	df = m.G1
	if df == 2 {
		goto q
	}
	L = l0
	F = l1
	aC = ab
	N = ab
	cz = 0
r:
	do = m.G1
	if do == 2 {
		goto s
	}
	ac = ab
t:
	dv = m.G1
	if dv == 0 {
		goto u
	}
	R = L
	ag = F
	h = aC
	ah = N
	aA = cz
v:
	dH = m.G1
	bS = 0
	if base.B2i32(dH == bS)|base.B2i32(ac == bS) != 0 {
		goto w
	}
x:
	ea = m.G1
	if ea == 0 {
		goto y
	}
	ak = R
z:
	ec = m.G1
	if ec == 0 {
		goto A
	}
	al = ak
	am = ag
	an = ah
B:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(ac == 1) != 0 {
		goto C
	}
h:
	eT = m.G1
	if eT == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 24
	dj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(E)))
	dl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fe = *(*int64)(unsafe.Add(a, uint32(E)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+20))
	L = dk
	F = dl
	aC = dm
	N = dn
	cz = fe
	goto r
i:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = cy
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(K))) = cv
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(K)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = cx
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 24
	m.StepsLeft = b
	return 0
s:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ac = du
	goto t
u:
	t = m.G0
	c = t + -64
	m.G0 = c
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = L + F
	if F <= 0 {
		P = F
		Q = N
		aa = ay
		goto f
	}
	ad = N
	Z = ay
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = t + -16
	k = t + -32
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(u) <= uint32(d) {
		l = 0
		goto d
	}
	v = 1
	aD = d + v
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	aE = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cA = base.I64_extend_i32_u(aE & 127)
	*(*int64)(unsafe.Add(a, uint32(k))) = cA
	if 0 <= aE {
		l = v
		goto d
	}
	if uint32(u) <= uint32(aD) {
		goto F
	}
	aF = d + 2
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	cB = base.I64_extend_i32_u(aG&127)<<7 | cA
	*(*int64)(unsafe.Add(a, uint32(k))) = cB
	if 0 <= aG {
		l = v
		goto d
	}
	if uint32(u) <= uint32(aF) {
		goto G
	}
	aH = d + 3
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	aI = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	cC = base.I64_extend_i32_u(aI&127)<<14 | cB
	*(*int64)(unsafe.Add(a, uint32(k))) = cC
	if 0 <= aI {
		l = v
		goto d
	}
	if uint32(u) <= uint32(aH) {
		goto H
	}
	aJ = d + 4
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	aK = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	cD = base.I64_extend_i32_u(aK&127)<<21 | cC
	*(*int64)(unsafe.Add(a, uint32(k))) = cD
	if 0 <= aK {
		l = v
		goto d
	}
	if uint32(u) <= uint32(aJ) {
		goto I
	}
	aL = d + 5
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	aM = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	cE = base.I64_extend_i32_u(aM&127)<<28 | cD
	*(*int64)(unsafe.Add(a, uint32(k))) = cE
	if 0 <= aM {
		l = v
		goto d
	}
	if uint32(u) <= uint32(aL) {
		goto J
	}
	aN = d + 6
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	aO = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	cF = base.I64_extend_i32_u(aO&127)<<35 | cE
	*(*int64)(unsafe.Add(a, uint32(k))) = cF
	if 0 <= aO {
		l = v
		goto d
	}
	if uint32(u) <= uint32(aN) {
		goto K
	}
	aP = d + 7
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	cG = base.I64_extend_i32_u(aQ&127)<<42 | cF
	*(*int64)(unsafe.Add(a, uint32(k))) = cG
	if 0 <= aQ {
		l = v
		goto d
	}
	if uint32(u) <= uint32(aP) {
		goto L
	}
	aR = d + 8
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	cH = base.I64_extend_i32_u(aS&127)<<49 | cG
	*(*int64)(unsafe.Add(a, uint32(k))) = cH
	if 0 <= aS {
		l = v
		goto d
	}
	if uint32(u) <= uint32(aR) {
		goto M
	}
	aT = d + 9
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	aU = int32(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	cI = base.I64_extend_i32_u(aU&127)<<56 | cH
	*(*int64)(unsafe.Add(a, uint32(k))) = cI
	if 0 <= aU {
		l = v
		goto d
	}
	if uint32(u) <= uint32(aT) {
		l = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d + 10
	aV = int32(*(*int8)(unsafe.Add(a, uint32(d)+9)))
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aV)<<63 | cI
	l = base.B2i32(0 <= aV)
d:
	z = l
e:
	if z == 0 {
		P = k
		Q = ad
		aa = Z
		goto f
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	aW = base.I32_wrap_i64(cJ) & 7
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aW
	aX = base.I32_wrap_i64(int64(uint64(cJ) >> 3))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aX
	if aX == 1 {
		goto N
	}
	switch aW {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	case 5:
		goto R
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	G = dG
g:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = G
	O = G
S:
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bQ = base.B2i32(uint32(O) <= uint32(H))
	if uint32(O) <= uint32(H) {
		bR = O
		ae = H
		af = bQ
		az = Z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = H
	P = H
	Q = bQ
	aa = Z
f:
	R = t + -32
	ag = P
	h = c
	ah = Q
	aA = aa
	goto v
T:
	P = ae
	Q = af
	aa = az
	goto f
F:
	z = 0
	goto e
G:
	z = 0
	goto e
H:
	z = 0
	goto e
I:
	z = 0
	goto e
J:
	z = 0
	goto e
K:
	z = 0
	goto e
L:
	z = 0
	goto e
M:
	z = 0
	goto e
j:
	if uint32(bR) < uint32(ae) {
		ad = af
		Z = az
		goto E
	}
	goto T
N:
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cK
	n = t + -16
	q = t + -32
	*(*int64)(unsafe.Add(a, uint32(q))) = cK
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(w) <= uint32(e) {
		goto a
	}
	aY = e + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	cL = base.I64_extend_i32_u(aZ & 127)
	*(*int64)(unsafe.Add(a, uint32(q))) = cL
	if 0 <= aZ {
		goto a
	}
	if uint32(w) <= uint32(aY) {
		goto a
	}
	a0 = e + 2
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	cM = base.I64_extend_i32_u(a1&127)<<7 | cL
	*(*int64)(unsafe.Add(a, uint32(q))) = cM
	if 0 <= a1 {
		goto a
	}
	if uint32(w) <= uint32(a0) {
		goto a
	}
	a2 = e + 3
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	cN = base.I64_extend_i32_u(a3&127)<<14 | cM
	*(*int64)(unsafe.Add(a, uint32(q))) = cN
	if 0 <= a3 {
		goto a
	}
	if uint32(w) <= uint32(a2) {
		goto a
	}
	a4 = e + 4
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	cO = base.I64_extend_i32_u(a5&127)<<21 | cN
	*(*int64)(unsafe.Add(a, uint32(q))) = cO
	if 0 <= a5 {
		goto a
	}
	if uint32(w) <= uint32(a4) {
		goto a
	}
	a6 = e + 5
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	cP = base.I64_extend_i32_u(a7&127)<<28 | cO
	*(*int64)(unsafe.Add(a, uint32(q))) = cP
	if 0 <= a7 {
		goto a
	}
	if uint32(w) <= uint32(a6) {
		goto a
	}
	a8 = e + 6
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	cQ = base.I64_extend_i32_u(a9&127)<<35 | cP
	*(*int64)(unsafe.Add(a, uint32(q))) = cQ
	if 0 <= a9 {
		goto a
	}
	if uint32(w) <= uint32(a8) {
		goto a
	}
	ba = e + 7
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	bb = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	cR = base.I64_extend_i32_u(bb&127)<<42 | cQ
	*(*int64)(unsafe.Add(a, uint32(q))) = cR
	if 0 <= bb {
		goto a
	}
	if uint32(w) <= uint32(ba) {
		goto a
	}
	bc = e + 8
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	bd = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	cS = base.I64_extend_i32_u(bd&127)<<49 | cR
	*(*int64)(unsafe.Add(a, uint32(q))) = cS
	if 0 <= bd {
		goto a
	}
	if uint32(w) <= uint32(bc) {
		goto a
	}
	be = e + 9
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	bf = int32(*(*int8)(unsafe.Add(a, uint32(e)+8)))
	cT = base.I64_extend_i32_u(bf&127)<<56 | cS
	*(*int64)(unsafe.Add(a, uint32(q))) = cT
	if 0 <= bf {
		goto a
	}
	if uint32(w) <= uint32(be) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e + 10
	dw = int32(*(*int8)(unsafe.Add(a, uint32(e)+9)))
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(dw)<<63 | cT
a:
	ff = *(*int64)(unsafe.Add(a, uint32(c)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bR = dy
	ae = dx
	af = ad
	az = ff
	goto j
R:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	G = dF + 4
	goto g
Q:
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = c4
	p = t + -16
	s = t + -32
	*(*int64)(unsafe.Add(a, uint32(s))) = c4
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(y) <= uint32(g) {
		goto b
	}
	by = g + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	bz = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	c5 = base.I64_extend_i32_u(bz & 127)
	*(*int64)(unsafe.Add(a, uint32(s))) = c5
	if 0 <= bz {
		goto b
	}
	if uint32(y) <= uint32(by) {
		goto b
	}
	bA = g + 2
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	bB = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	c6 = base.I64_extend_i32_u(bB&127)<<7 | c5
	*(*int64)(unsafe.Add(a, uint32(s))) = c6
	if 0 <= bB {
		goto b
	}
	if uint32(y) <= uint32(bA) {
		goto b
	}
	bC = g + 3
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	bD = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	c7 = base.I64_extend_i32_u(bD&127)<<14 | c6
	*(*int64)(unsafe.Add(a, uint32(s))) = c7
	if 0 <= bD {
		goto b
	}
	if uint32(y) <= uint32(bC) {
		goto b
	}
	bE = g + 4
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	bF = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	c8 = base.I64_extend_i32_u(bF&127)<<21 | c7
	*(*int64)(unsafe.Add(a, uint32(s))) = c8
	if 0 <= bF {
		goto b
	}
	if uint32(y) <= uint32(bE) {
		goto b
	}
	bG = g + 5
	*(*int32)(unsafe.Add(a, uint32(p))) = bG
	bH = int32(*(*int8)(unsafe.Add(a, uint32(g)+4)))
	c9 = base.I64_extend_i32_u(bH&127)<<28 | c8
	*(*int64)(unsafe.Add(a, uint32(s))) = c9
	if 0 <= bH {
		goto b
	}
	if uint32(y) <= uint32(bG) {
		goto b
	}
	bI = g + 6
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	da = base.I64_extend_i32_u(bJ&127)<<35 | c9
	*(*int64)(unsafe.Add(a, uint32(s))) = da
	if 0 <= bJ {
		goto b
	}
	if uint32(y) <= uint32(bI) {
		goto b
	}
	bK = g + 7
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	bL = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	db = base.I64_extend_i32_u(bL&127)<<42 | da
	*(*int64)(unsafe.Add(a, uint32(s))) = db
	if 0 <= bL {
		goto b
	}
	if uint32(y) <= uint32(bK) {
		goto b
	}
	bM = g + 8
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	bN = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	dc = base.I64_extend_i32_u(bN&127)<<49 | db
	*(*int64)(unsafe.Add(a, uint32(s))) = dc
	if 0 <= bN {
		goto b
	}
	if uint32(y) <= uint32(bM) {
		goto b
	}
	bO = g + 9
	*(*int32)(unsafe.Add(a, uint32(p))) = bO
	bP = int32(*(*int8)(unsafe.Add(a, uint32(g)+8)))
	dd = base.I64_extend_i32_u(bP&127)<<56 | dc
	*(*int64)(unsafe.Add(a, uint32(s))) = dd
	if 0 <= bP {
		goto b
	}
	if uint32(y) <= uint32(bO) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = g + 10
	dC = int32(*(*int8)(unsafe.Add(a, uint32(g)+9)))
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(dC)<<63 | dd
b:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = dD + dE
	goto g
P:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	G = dB + 8
	goto g
O:
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cU
	o = t + -16
	r = t + -32
	*(*int64)(unsafe.Add(a, uint32(r))) = cU
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	x = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(x) <= uint32(f) {
		goto c
	}
	bg = f + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	bh = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	cV = base.I64_extend_i32_u(bh & 127)
	*(*int64)(unsafe.Add(a, uint32(r))) = cV
	if 0 <= bh {
		goto c
	}
	if uint32(x) <= uint32(bg) {
		goto c
	}
	bi = f + 2
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	bj = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	cW = base.I64_extend_i32_u(bj&127)<<7 | cV
	*(*int64)(unsafe.Add(a, uint32(r))) = cW
	if 0 <= bj {
		goto c
	}
	if uint32(x) <= uint32(bi) {
		goto c
	}
	bk = f + 3
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	bl = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	cX = base.I64_extend_i32_u(bl&127)<<14 | cW
	*(*int64)(unsafe.Add(a, uint32(r))) = cX
	if 0 <= bl {
		goto c
	}
	if uint32(x) <= uint32(bk) {
		goto c
	}
	bm = f + 4
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	bn = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	cY = base.I64_extend_i32_u(bn&127)<<21 | cX
	*(*int64)(unsafe.Add(a, uint32(r))) = cY
	if 0 <= bn {
		goto c
	}
	if uint32(x) <= uint32(bm) {
		goto c
	}
	bo = f + 5
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	bp = int32(*(*int8)(unsafe.Add(a, uint32(f)+4)))
	cZ = base.I64_extend_i32_u(bp&127)<<28 | cY
	*(*int64)(unsafe.Add(a, uint32(r))) = cZ
	if 0 <= bp {
		goto c
	}
	if uint32(x) <= uint32(bo) {
		goto c
	}
	bq = f + 6
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	br = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	c0 = base.I64_extend_i32_u(br&127)<<35 | cZ
	*(*int64)(unsafe.Add(a, uint32(r))) = c0
	if 0 <= br {
		goto c
	}
	if uint32(x) <= uint32(bq) {
		goto c
	}
	bs = f + 7
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	bt = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	c1 = base.I64_extend_i32_u(bt&127)<<42 | c0
	*(*int64)(unsafe.Add(a, uint32(r))) = c1
	if 0 <= bt {
		goto c
	}
	if uint32(x) <= uint32(bs) {
		goto c
	}
	bu = f + 8
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	bv = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	c2 = base.I64_extend_i32_u(bv&127)<<49 | c1
	*(*int64)(unsafe.Add(a, uint32(r))) = c2
	if 0 <= bv {
		goto c
	}
	if uint32(x) <= uint32(bu) {
		goto c
	}
	bw = f + 9
	*(*int32)(unsafe.Add(a, uint32(o))) = bw
	bx = int32(*(*int8)(unsafe.Add(a, uint32(f)+8)))
	c3 = base.I64_extend_i32_u(bx&127)<<56 | c2
	*(*int64)(unsafe.Add(a, uint32(r))) = c3
	if 0 <= bx {
		goto c
	}
	if uint32(x) <= uint32(bw) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f + 10
	dz = int32(*(*int8)(unsafe.Add(a, uint32(f)+9)))
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(dz)<<63 | c3
c:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	O = dA
	goto S
w:
	bT = 0
	dI = m.G1
	if dI == 2 {
		goto U
	}
	ai = R
	bV = bT
V:
	dP = m.G1
	if dP == 2 {
		goto W
	}
	bW = bT
X:
	dW = m.G1
	if dW == 0 {
		goto Y
	}
	aj = bV
Z:
	dY = m.G1
	bX = 0
	if base.B2i32(dY == bX)|base.B2i32(bW == bX) != 0 {
		goto aa
	}
k:
	d9 = m.G1
	if d9 == 1 {
		cv = R
		cw = ag
		cx = ah
		cy = 0
		goto i
	}
	goto x
U:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 8
	dM = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(bU)))
	dO = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	ai = dN
	bV = dO
	goto V
ab:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ai
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = aj
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 8
	goto k
W:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bW = dV
	goto X
Y:
	m.StepsLeft = b - 1
	dX = Fn72(m, aA)
	a = m.M
	b = m.StepsLeft
	aj = dX
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn12434(m, ai, aj)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto ab
	}
	goto k
y:
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bZ
	eb = int32(*(*int8)(unsafe.Add(a, uint32(h)+43)))
	ak = base.B2i32(eb < bZ)
	goto z
A:
	if ak != 0 {
		ee = *(*int32)(unsafe.Add(a, uint32(h)+32))
		ef = *(*int32)(unsafe.Add(a, uint32(h)+36))
		al = h + 8
		am = ee
		an = ef
		goto B
	}
	ed = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ed
	fg = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fg
	goto h
C:
	ao = 0
	eh = m.G1
	if eh == 2 {
		goto ac
	}
	A = al
	ap = am
	B = an
	b0 = ao
	S = ao
ad:
	er = m.G1
	if er == 2 {
		goto ae
	}
	aq = ao
af:
	ey = m.G1
	if ey != 0 {
		goto ag
	}
	T = base.B2i32(2147483639 <= uint32(B))
ah:
	ez = m.G1
	if ez == 0 {
		goto ai
	}
	U = T
aj:
	eA = m.G1
	if eA == 0 {
		goto ak
	}
	V = U
	W = S
al:
	eB = m.G1
	b2 = 0
	if base.B2i32(eB == b2)|base.B2i32(aq == b2) != 0 {
		goto am
	}
	X = V
an:
	eE = m.G1
	if eE == 0 {
		goto ao
	}
	b3 = A
ap:
	ar = b3
	b4 = X
	b5 = W
aq:
	eF = m.G1
	if eF == 0 {
		goto ar
	}
	b7 = ar
	b8 = b4
	b9 = b5
as:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aq == 1) != 0 {
		goto at
	}
au:
	eI = m.G1
	if eI == 0 {
		goto av
	}
l:
	cf = 1
	eS = m.G1
	if eS == cf {
		cv = al
		cw = am
		cx = an
		cy = cf
		goto i
	}
	goto h
ac:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 20
	el = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(I)))
	en = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	A = em
	ap = eq
	B = en
	b0 = eo
	S = ep
	goto ad
m:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = ce
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cb
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = cd
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
	goto l
ae:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aq = ex
	goto af
ag:
	T = b0
	goto ah
ai:
	if T != 0 {
		b7 = A
		b8 = T
		b9 = S
		goto as
	}
	U = base.B2i32(10 < uint32(B))
	goto aj
ak:
	if U != 0 {
		b1 = B & 2147483640
		V = b1 + 8
		W = b1
		goto al
	}
	*(*uint8)(unsafe.Add(a, uint32(A)+11)) = uint8(B)
	ar = A
	b4 = U
	b5 = S
	goto aq
am:
	m.StepsLeft = b - 1
	eC = Fn12439(m, V)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		cb = A
		cc = V
		cd = W
		ce = 0
		goto m
	}
	X = eC
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = W - 2147483640
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(A))) = X
	b3 = X
	goto ap
ar:
	b6 = B + 1
	if b6 != 0 {
		goto aw
	}
ax:
	goto l
aw:
	base.MemoryCopy(m, ar, ap, b6)
	goto ax
at:
	m.StepsLeft = b - 1
	Fn44(m)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eH = m.G1
	if eH == ca {
		cb = b7
		cc = b8
		cd = b9
		ce = ca
		goto m
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	i = h + 20
	C = h + 8
	eU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cg = int32(*(*int8)(unsafe.Add(a, uint32(C)+11)))
	if cg < 0 {
		goto ay
	}
	ch = cg
az:
	if ch != 0 {
		goto aA
	}
aB:
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(h)+19)))
	if e1 < 0 {
		goto aC
	}
aD:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if cu == 0 {
		goto aE
	}
	aB = base.I64_extend_i32_u(cu) | base.I64_extend_i32_u(ax)<<32
n:
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+43)))
	if e3 < 0 {
		goto aF
	}
o:
	m.G0 = h - -64
	m.StepsLeft = b
	return aB
ay:
	ch = eU
	goto az
aA:
	m.StepsLeft = b - 1
	Fn42(m, i, base.I64_extend_i32_u(int32(1))<<3|2)
	a = m.M
	b = m.StepsLeft
	eV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(C)+11)))
	if ci < 0 {
		goto aG
	}
	cj = ci
aH:
	m.StepsLeft = b - 1
	Fn42(m, i, base.I64_extend_i32_u(cj))
	a = m.M
	b = m.StepsLeft
	eW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(C)+11)))
	eX = base.B2i32(Y < 0)
	if Y < 0 {
		goto aI
	}
	D = Y
aJ:
	eY = *(*int32)(unsafe.Add(a, uint32(C)))
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if as != 0 {
		goto aK
	}
	cr = 128
	if D <= cr {
		goto aL
	}
	au = D
aM:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = au
	m.StepsLeft = b - 1
	cs = Fn12724(m, au)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = cs
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = cs
	aw = eZ
p:
	if D != 0 {
		goto aN
	}
aO:
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e0 + D
	goto aB
aG:
	cj = eV
	goto aH
aI:
	D = eW
	goto aJ
aK:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cl+D <= ck {
		av = as
		aw = cl
		goto p
	}
	cm = ck
	cn = as
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = cm << 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = co
	m.StepsLeft = b - 1
	at = Fn12730(m, cn, co)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	cp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cp < cq+D {
		cm = cp
		cn = at
		goto aP
	}
	av = at
	aw = cq
	goto p
aL:
	au = cr
	goto aM
aN:
	if Y < 0 {
		goto aQ
	}
	ct = C
aR:
	base.MemoryCopy(m, av+aw, ct, D)
	goto aO
aQ:
	ct = eY
	goto aR
aC:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn12440(m, e2)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	de = 0
	if ax == 0 {
		aB = de
		goto n
	}
	m.StepsLeft = b - 1
	Fn12728(m, ax)
	a = m.M
	b = m.StepsLeft
	aB = de
	goto n
aF:
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	Fn12440(m, e4)
	a = m.M
	b = m.StepsLeft
	goto o
	goto o
}
func Fn102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aZ, a0, a1, a2, a3, t, a4, a5, a6, a7, a8, a9, d, e, c int32
	var J, aw, q, ba, bb, bc, bd, be, bf, bg, g, bh, u, bi, K, L int32
	var B, bj, ax, bk, ay, bl, bm, bn, az, N, bo, aA, aB, X, f, v int32
	var bp, O, Y, Z, bq, aC, br, bs, aD, bt, aE, bu, h, bv, bw, r int32
	var bx, C, D, by, aa, bz, bA, bB, bC, bD, aF, bE, bF, w, aG, bG int32
	var bH, bI, bJ, bK, bL, bM, ab, bN, aH, P, aI, bO, Q, bP, aJ, bQ int32
	var bR, aK, bS, R, aL, bT, bU, ac, bV, bW, aM, bX, bY, aN, aO, aP int32
	var bZ, b0, b1, b2, b3, b4, aQ, b5, b6, b7, b8, b9, ad, ca, E, F int32
	var G, cb, cc, cd, ae, af, ag, ce, cf, cg, ah, ai, aj, ch, ci, S int32
	var cj, ck, cl, T, ak, al, aR, cm, aS, aT, s, x, y, z, cn, am int32
	var co, cp, cq, cr, cs, an, ct, cu, cv, U, ao, ap, cw, cx, cy, cz int32
	var cA, cB, cC, aq, cD, aU, cE, cF, ar, cG, aV, cH, cI, aW, aX, cJ int32
	var cK, cL, cM, cN, cO, as, cP, cQ, cR, cS, cT, at, au, H, V, av int32
	var W, cU, aY, cV, cW, i, j, k, l, n, o, p, cX, cY, cZ, c0 int32
	var c1, c2, A, c3, c4, c5 int32
	_ = bW
	I = 0
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	d = l0
	e = l1
	c = l2
	J = I
	aw = I
	q = I
i:
	ba = m.G1
	if ba == 2 {
		goto j
	}
	g = I
k:
	bh = m.G1
	if bh != 0 {
		goto l
	}
	u = base.B2i32(c == 0)
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	L = J
	B = u
o:
	bj = m.G1
	if B != 0 {
		goto p
	}
	ax = 1
q:
	if ax != 0 {
		goto r
	}
	N = L
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	X = N
	f = B
	v = q
u:
	bp = m.G1
	if bp == 0 {
		goto v
	}
	Z = X
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	bs = m.G1
	if bs == 0 {
		goto z
	}
	aD = Z
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	C = aD
	D = v
C:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	E = C
	F = f
	G = D
c:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
H:
	cd = m.G1
	if cd == 0 {
		goto I
	}
	ae = E
	af = F
	ag = G
J:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	cg = m.G1
	if cg == 0 {
		goto M
	}
	ah = ae
	ai = af
	aj = ag
N:
	ch = m.G1
	if ch == 0 {
		goto O
	}
	S = d
P:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
R:
	cl = m.G1
	if cl == 0 {
		goto S
	}
	T = S
	ak = ah
	al = ai
	aR = aj
T:
	cm = m.G1
	if cm == 0 {
		goto U
	}
	aT = aR
V:
	s = T
	x = ak
	y = al
	z = aT
b:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 6) != 0 {
		goto W
	}
X:
	cT = m.G1
	if cT == 0 {
		goto Y
	}
	at = s
	au = e
	H = c
	V = x
	av = y
	W = z
e:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 7) != 0 {
		goto Z
	}
aa:
	cW = m.G1
	if cW == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	d = a4
	e = a5
	c = a6
	J = a7
	aw = a9
	q = a8
	goto i
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = p
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 24
	m.StepsLeft = b
	return 0
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	g = bg
	goto k
l:
	u = aw
	goto m
n:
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
	goto o
p:
	ax = bj
	goto q
r:
	bk = m.G1
	ay = 0
	if base.B2i32(bk == ay)|base.B2i32(g == ay) != 0 {
		goto ac
	}
ad:
	bm = m.G1
	if bm != 0 {
		goto ae
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	az = bn
af:
	N = az
	goto s
ac:
	m.StepsLeft = b - 1
	Fn9551(m, c)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		i = d
		j = e
		k = c
		l = L
		n = B
		o = q
		p = 0
		goto a
	}
	goto ad
ae:
	az = L
	goto af
t:
	if N&31 != 12 {
		ae = N
		af = B
		ag = q
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = aA & -2
	X = aB
	f = aB
	v = aA
	goto u
v:
	O = X
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 25589136 {
		aD = O
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if Y != 0 {
		O = Y
		goto ag
	}
	Z = Y
	goto w
x:
	m.StepsLeft = b - 1
	Fn5108(m, f, 25589136)
	a = m.M
	b = m.StepsLeft
	aC = 1
	br = m.G1
	if br == aC {
		i = d
		j = e
		k = c
		l = Z
		n = f
		o = v
		p = aC
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aE = c + 20
	if v&1 == 0 {
		goto ah
	}
	h = aE
ai:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+382)))
	if bv == 1 {
		ah = h
		ai = f
		aj = v
		goto N
	}
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+382)) = uint8(bw)
	if d <= 0 {
		T = d
		ak = h
		al = f
		aR = v
		goto T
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
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if bx&31 != 8 {
		s = d
		x = h
		y = f
		z = r
		goto b
	}
	C = h
	D = r
	goto C
ah:
	bu = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = bu
	goto ai
D:
	aa = 0
	bz = m.G1
	if bz == 2 {
		goto aj
	}
	w = D
	aG = aa
ak:
	bG = m.G1
	if bG == 2 {
		goto al
	}
	ab = aa
am:
	bN = m.G1
	if bN == 0 {
		goto an
	}
	P = aG
	aI = aa
ao:
	bO = m.G1
	if bO == 0 {
		goto ap
	}
	Q = P
aq:
	bP = m.G1
	aJ = 0
	if base.B2i32(bP == aJ)|base.B2i32(ab == aJ) != 0 {
		goto ar
	}
	aK = w
as:
	bS = m.G1
	if bS == 0 {
		goto d
	}
	R = aK
	aL = Q
at:
	bT = m.G1
	if bT == 0 {
		goto au
	}
	ac = aL
av:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(ab == 1) != 0 {
		goto aw
	}
ax:
	bY = m.G1
	if bY == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		i = d
		j = e
		k = c
		l = C
		n = f
		o = D
		p = 2
		goto a
	}
	goto E
aj:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(aF)))
	bF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	w = bE
	aG = bF
	goto ak
f:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aP
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	goto d
al:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ab = bM
	goto am
an:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	P = aH
	aI = aH & 32768
	goto ao
ap:
	if aI != 0 {
		R = w
		aL = P
		goto at
	}
	Q = int32(uint32(P)>>16) & 15
	goto aq
ar:
	m.StepsLeft = b - 1
	bQ = Fn5988(m, w, Q)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aN = w
		aO = Q
		aP = 0
		goto f
	}
	aK = bQ
	goto as
au:
	bU = *(*int32)(unsafe.Add(a, uint32(R+28)))
	ac = bU
	goto av
aw:
	m.StepsLeft = b - 1
	bW = Fn5988(m, R, ac)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bX = m.G1
	if bX == aM {
		aN = R
		aO = ac
		aP = aM
		goto f
	}
	goto ax
F:
	ad = d - 1
	if ad != 0 {
		s = ad
		x = C
		y = f
		z = D
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	at = ad
	au = e
	H = c
	V = C
	av = f
	W = ca
	goto e
G:
	m.StepsLeft = b - 1
	Fn5212(m, c)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		i = d
		j = e
		k = c
		l = E
		n = F
		o = G
		p = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn5109(m, c, 25217357)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		i = d
		j = e
		k = c
		l = ae
		n = af
		o = ag
		p = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	S = ci
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5068(m, S, 25217330, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		i = S
		j = e
		k = c
		l = ah
		n = ai
		o = aj
		p = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aS = 2
	if 0 <= T {
		at = T
		au = e
		H = c
		V = ak
		av = al
		W = aS
		goto e
	}
	aT = aS
	goto V
W:
	am = 0
	co = m.G1
	if co == 2 {
		goto ay
	}
	U = s
	ao = am
	ap = am
az:
	cw = m.G1
	if cw == 2 {
		goto aA
	}
	aq = am
aB:
	cD = m.G1
	aU = 0
	if base.B2i32(cD == aU)|base.B2i32(aq == aU) != 0 {
		goto aC
	}
	ar = U
aD:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(aq == 1) != 0 {
		goto aE
	}
aF:
	cI = m.G1
	if cI == 0 {
		goto aG
	}
aH:
	cS = m.G1
	if cS == 1 {
		i = s
		j = e
		k = c
		l = x
		n = y
		o = z
		p = 6
		goto a
	}
	goto X
ay:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 12
	cs = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	cu = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(an)+8))
	U = ct
	ao = cu
	ap = cv
	goto az
g:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aX
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aW
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ap
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
	goto aH
aA:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aq = cC
	goto aB
aC:
	m.StepsLeft = b - 1
	cE = Fn10834(m, U, ao, ap)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		aW = U
		aX = 0
		goto g
	}
	ar = cE
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5242(m, ar)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cH = m.G1
	if cH == aV {
		aW = ar
		aX = aV
		goto g
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	aY = 1
	m.StepsLeft = b - 1
	Fn113(m, V, W, H, aY)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == aY {
		i = at
		j = au
		k = H
		l = V
		n = av
		o = W
		p = 7
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return H
}
func Fn124(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aL = 25266747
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
	Fn137(m, aL, aM, aN, bH)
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
	a3 = 25370022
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
	Fn137(m, a3, a4, a5, co)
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
	a9 = 25203056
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
	Fn125(m, a9, aq, ba)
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
	be = 25203056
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
	Fn125(m, be, bf, cE)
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
func Fn126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bb, bc, bd, be, bf, c, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, e, Y, D, u, Z, aa, ab, ac, ad, ae, af, ag, bs int32
	var bt, bu, bv, bw, bx, by, E, bz, bA, n, v, ah, bB, ai, f, aj int32
	var ak, al, k, q, o, am, g, r, h, j, bC, w, bD, an, s, x int32
	var bE, ao, bF, bG, F, bH, ap, y, t, aq, bI, ar, as, at, au, av int32
	var G, H, aw, bJ, ax, ay, az, z, A, I, B, J, C, bK, p, l int32
	var aA, bL, K, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, L, aL, aM int32
	var N, aN, aO, bM, O, P, Q, R, S, T, U, V, bN, bO, bP, bQ int32
	var bR, bS, aP, bT, bU, W, X, bV, bW, bX, bY, bZ, b0, b1, b2, aQ int32
	var aR, b3, b4, b5, b6, b7, b8, b9, ca, aS, cb, cc, cd, aT, ce, cf int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, cg, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, ch, ci, cj, ck, cl, cm, d, cn, co, cp int32
	i = 0
	bb = m.G1
	if bb == 2 {
		goto c
	}
	e = l0
	Y = l1
	D = l2
	u = l3
	Z = l4
	aa = i
	ab = i
	ac = i
	ad = i
	ae = i
	af = i
	ag = i
d:
	bs = m.G1
	if bs == 2 {
		goto e
	}
	E = i
f:
	bz = m.G1
	if bz == 0 {
		goto g
	}
	ai = aa
	f = ab
	aj = ad
	ak = af
	al = ag
h:
	k = Y
	q = Z
	o = ai
	am = ac
	g = aj
	r = ae
	h = ak
	j = al
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if bC != 0 {
		goto j
	}
	w = base.B2i32(h == 92)
k:
	bD = m.G1
	if bD == 0 {
		goto l
	}
	s = q
	x = w
m:
	bE = m.G1
	ao = 0
	if base.B2i32(bE == ao)|base.B2i32(E == ao) != 0 {
		goto n
	}
	F = o
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	y = s
	t = F
	aq = x
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	G = y
	H = t
	aw = aq
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	az = aw
u:
	z = G
	A = H
	I = az
	B = g
	J = r
	C = j
a:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	aE = k
	aF = A
	aG = I
	aH = J
	aI = h
w:
	aJ = aE
	aK = z
	L = aF
	aL = aG
	aM = B
	N = aH
	aN = aI
	aO = C
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	O = aJ
	P = aK
	Q = L
	R = aL
	S = aM
	T = N
	U = aN
	V = aO
z:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(E == 1) != 0 {
		goto A
	}
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	aU = O
	aV = P
	aW = Q
	aX = R
	aY = S
	aZ = T
	a0 = U
	a1 = V
D:
	cg = m.G1
	if cg == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 48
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
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = bg
	Y = br
	D = bh
	u = bi
	Z = bj
	aa = bk
	ab = bl
	ac = bm
	ad = bn
	ae = bo
	af = bp
	ag = bq
	goto d
b:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ba
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a9
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 48
	m.StepsLeft = b
	return 0
e:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	E = by
	goto f
g:
	bA = m.G0
	n = bA - 80
	m.G0 = n
	v = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 16
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = ah
	f = n
	aj = v
	ak = bB
	al = v
	goto h
j:
	w = am
	goto k
l:
	if w != 0 {
		y = q
		t = o
		aq = w
		goto q
	}
	an = base.B2i32(h != 34)
	if h != 34 {
		G = q
		H = o
		aw = an
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	if q != 0 {
		goto F
	}
G:
	s = f + 4
	x = an
	goto m
F:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 16
	goto G
n:
	m.StepsLeft = b - 1
	bF = Fn144(m, e, k, u, o, D, s)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		a2 = k
		a3 = s
		a4 = o
		a5 = x
		a6 = g
		a7 = r
		a8 = h
		a9 = j
		ba = 0
		goto b
	}
	F = bF
	goto o
p:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = ap
	aK = s
	L = F
	aL = x
	aM = g
	N = ap + 1
	aN = h
	aO = j
	goto x
r:
	ar = base.B2i32(15 < uint32(g))
	if ar != 0 {
		av = 1
		z = y
		A = t + av
		I = ar
		B = g
		J = r
		C = j + av
		goto a
	}
	as = f + 16
	at = as + g<<2
	*(*int32)(unsafe.Add(a, uint32(at))) = t
	au = 1
	z = y
	A = t + au
	I = at
	B = g + au
	J = as
	C = j
	goto a
t:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	ay = base.B2i32(ax == 0)
	if ax == 0 {
		O = k
		P = G
		Q = H
		R = ay
		S = g
		T = r
		U = h
		V = j
		goto z
	}
	az = ay
	goto u
v:
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = A + 1
	aA = h
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	bL = base.B2i32(uint32(p) <= uint32(l))
	if uint32(p) <= uint32(l) {
		goto I
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aB = l + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[1]))))
	if aC == 0 {
		l = aB
		aA = K
		goto H
	}
	aU = k
	aV = z
	aW = aB
	aX = aC
	aY = B
	aZ = p
	a0 = K
	a1 = C
	goto D
I:
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = u - 1
	aD = p - base.B2i32(uint32(p) < uint32(l))
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = aD
	aE = aD
	aF = 10
	aG = bL
	aH = p
	aI = aA
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	m.G0 = f + 80
	m.StepsLeft = b
	return L
A:
	bO = m.G1
	if bO == 2 {
		goto J
	}
	W = 25205795
	X = e
K:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto L
	}
	aQ = 0
M:
	if base.B2i32(bV == 0)|base.B2i32(aQ == 0) != 0 {
		goto N
	}
O:
	b4 = m.G1
	if b4 == 0 {
		goto P
	}
Q:
	aT = 1
	ce = m.G1
	if ce == aT {
		a2 = O
		a3 = P
		a4 = Q
		a5 = R
		a6 = S
		a7 = T
		a8 = U
		a9 = V
		ba = aT
		goto b
	}
	goto B
J:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 8
	bS = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(aP)))
	bU = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	W = bT
	X = bU
	goto K
R:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aR
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = W
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = X
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	goto Q
L:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aQ = b2
	goto M
N:
	aR = 0
	m.StepsLeft = b - 1
	Fn125(m, W, X, aR)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto R
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	k = aU
	q = aV
	o = aW - 1
	am = aX
	g = aY
	r = aZ
	h = a0
	j = a1
	goto i
}
func Fn508(m *base.Module, l0 int32) int32 {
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
	s = float64(0)
	A = t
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
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cl = *(*float64)(unsafe.Add(a, uint32(p)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aJ
	X = aN
	z = aK
	Y = aL
	s = cl
	A = aM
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
		o = s
		l = A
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
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cm = *(*float64)(unsafe.Add(a, uint32(D)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = a5
	ac = a7
	ad = a6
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
	cn = Fn509(m, d)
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
	Fn507(m, Q, aB, g+12, g+8, g+ar)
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
	bH = Fn502(m, c)
	a = m.M
	b = m.StepsLeft
	as = 1
	bI = m.G1
	if bI == as {
		i = c
		j = e
		k = z
		o = s
		l = A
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
	co = Fn506(m, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		i = c
		j = e
		k = w
		o = s
		l = v
		n = 2
		goto a
	}
	U = co
	goto au
C:
	m.StepsLeft = b - 1
	cp = Fn509(m, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		i = c
		j = e
		k = w
		o = V
		l = v
		n = 3
		goto a
	}
	aC = cp
	goto D
F:
	m.StepsLeft = b - 1
	Fn510(m, v, y, f+12, f+8, f+4)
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
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bY = Fn10868(m, e, I, aw, f)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == aw {
		i = c
		j = e
		k = I
		o = y
		l = q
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
	b3 = Fn511(m, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = c
		j = e
		k = x
		o = y
		l = q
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
	Fn545(m, e, q, W, K)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		i = K
		j = e
		k = x
		o = W
		l = q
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
func Fn630(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bM, bN, bO, bP, bQ, w, bR, bS, bT, bU, bV, e, x, aK, aL int32
	var y, bW, bX, bY, bZ, b0, b1, b2, g, b3, b4, aM, c, q, b5, b6 int32
	var aN, aO, r, al, o, b7, L, am, an, b8, aP, b9, ca, aQ, cb, aR int32
	var cc, aS, N, aT, f, ao, cd, s, ce, cf, cg, ch, ci, z, cj, ck int32
	var cl, cm, cn, aU, aV, aW, ap, O, co, cp, cq, cr, cs, ct, cu, P int32
	var cv, cw, aX, cx, cy, A, Q, R, cz, aY, cA, aZ, cB, cC, aq, cD int32
	var S, cE, a0, T, cF, cG, a1, cH, B, cI, a2, a3, ar, as, cJ, cK int32
	var cL, a4, cM, a5, cN, at, au, av, aw, cO, cP, cQ, cR, cS, cT, C int32
	var cU, cV, cW, a6, a7, cX, h, cY, U, cZ, ax, c0, c1, c2, c3, c4 int32
	var D, c5, c6, c7, c8, E, d, a8, a9, c9, da, db, dc, dd, de, df int32
	var V, dg, dh, ba, di, W, t, dj, bb, bc, dk, dl, X, dm, dn, F int32
	var do, dp, bd, dq, Y, dr, be, bf, bg, ds, dt, bh, bi, du, ay, dv int32
	var dw, az, aA, aB, dx, dy, dz, dA, dB, dC, G, dD, dE, dF, dG, dH int32
	var Z, dI, bj, bk, bl, dJ, aa, ab, dK, dL, dM, dN, dO, ac, p, dP int32
	var aC, dQ, dR, dS, dT, dU, ad, dV, dW, dX, dY, ae, aD, bm, bn, dZ int32
	var d0, d1, d2, d3, d4, d5, bo, d6, d7, d8, aE, aF, d9, bp, ea, eb int32
	var bq, ec, ed, ee, ef, eg, eh, ei, af, ej, ek, el, br, em, ag, en int32
	var eo, ep, bs, eq, ah, er, es, et, eu, ev, ew, bt, ex, ey, ai, aj int32
	var ez, eA, eB, eC, eD, eE, eF, bu, eG, eH, eI, bv, eJ, eK, eL, eM int32
	var eN, eO, eP, bw, eQ, eR, eS, eT, eU, aG, bx, by, bz, eV, u, H int32
	var I, J, eW, eX, eY, bA, bB, bC, bD, eZ, bE, e0, e1, e2, e3, e4 int32
	var e5, e6, bF, e7, e8, e9, fa, fb, fc, fd, bG, fe, ff, aH, fg, bH int32
	var bI, fh, fi, fj, fk, fl, fm, fn, bJ, fo, fp, fq, fr, fs, ft, fu int32
	var i, j, k, l, n, fv, fw, fx, fy, fz, fA, K, fB, fC, fD int32
	var fE, aI, fF, fG, ak, fH, aJ, bK, fI, fJ, bL int64
	v = 0
	bM = m.G1
	if bM == 2 {
		goto i
	}
	e = l0
	x = v
	aK = v
	aL = v
	y = v
j:
	bW = m.G1
	if bW == 2 {
		goto k
	}
	g = v
l:
	b3 = m.G1
	if b3 == 0 {
		goto m
	}
	c = aK
	q = aL
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	r = x
	al = q
	o = y
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	an = al
r:
	b8 = m.G1
	aP = 0
	if base.B2i32(b8 == aP)|base.B2i32(g == aP) != 0 {
		goto s
	}
t:
	ca = m.G1
	if ca == 0 {
		goto u
	}
	aQ = an
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	f = e
	ao = aQ
x:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	h = ao
z:
	cY = m.G1
	if cY != 0 {
		goto A
	}
	U = c + 16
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
	Z = U
F:
	dI = m.G1
	if Z != 0 {
		goto G
	}
	bj = 1
H:
	if bj != 0 {
		goto I
	}
	by = Z
	bz = o
J:
	eV = m.G1
	if eV == 0 {
		goto K
	}
	u = f
	H = by
	I = h
	J = bz
c:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(g == 7) != 0 {
		goto L
	}
M:
	eY = m.G1
	if eY == 0 {
		goto N
	}
	bA = u
	bB = H
	bC = I
	bD = J
O:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(g == 8) != 0 {
		goto P
	}
Q:
	fu = m.G1
	if fu == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 20
	bQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = bR
	x = bV
	aK = bS
	aL = bT
	y = bU
	goto j
a:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = n
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = l
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 20
	m.StepsLeft = b
	return 0
k:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	g = b2
	goto l
m:
	b4 = m.G0
	aM = b4 - 32
	m.G0 = aM
	c = aM
	q = base.B2i32(e == 0)
	goto n
o:
	if q != 0 {
		u = e
		H = x
		I = q
		J = y
		goto c
	}
	if e&3 != 0 {
		u = e
		H = x
		I = q
		J = y
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b6&31 != 12 {
		u = e
		H = x
		I = q
		J = y
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = aN & -2
	r = aO
	al = aO
	o = aN
	goto p
q:
	L = al
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 25614836 {
		aQ = L
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if am != 0 {
		L = am
		goto S
	}
	an = am
	goto r
s:
	m.StepsLeft = b - 1
	Fn5108(m, r, 25614836)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = e
		j = r
		k = an
		l = o
		n = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aR = e + 20
	if o&1 != 0 {
		goto T
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cc
U:
	N = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = base.B2i32(N == 0)
	if N == 0 {
		bA = N
		bB = r
		bC = aT
		bD = o
		goto O
	}
	f = N
	ao = aT
	goto x
T:
	aS = aR
	goto U
y:
	s = 0
	ce = m.G1
	if ce == 2 {
		goto V
	}
	aU = s
	aV = s
	aW = s
	ap = s
	O = s
W:
	co = m.G1
	if co == 2 {
		goto X
	}
	P = s
Y:
	cv = m.G1
	if cv == 0 {
		goto Z
	}
	A = aU
	Q = aV
	R = aW
aa:
	cz = m.G1
	if Q != 0 {
		goto ab
	}
	aY = 1
ac:
	if aY != 0 {
		goto ad
	}
	S = A
ae:
	cE = m.G1
	if cE == 0 {
		goto af
	}
	T = Q
ag:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(P == 1) != 0 {
		goto ah
	}
	B = S
ai:
	cI = m.G1
	if cI == 0 {
		goto aj
	}
	ar = T
	as = O
ak:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(P == 2) != 0 {
		goto al
	}
	a4 = ap
am:
	cM = m.G1
	if cM == 0 {
		goto an
	}
ao:
	a5 = B
ap:
	cN = m.G1
	if cN == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = 1
	cX = m.G1
	if cX == a7 {
		i = f
		j = r
		k = ao
		l = o
		n = a7
		goto a
	}
	h = a6
	goto z
V:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aU = cj
	aV = cn
	aW = ck
	ap = cm
	O = cl
	goto W
d:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aw
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(C))) = at
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ap
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	a6 = 0
	goto g
X:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	P = cu
	goto Y
Z:
	cw = m.G0
	aX = cw - 16
	m.G0 = aX
	cx = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	cy = Fn5787(m, 24)
	a = m.M
	b = m.StepsLeft
	A = cx
	Q = base.B2i32(cy == 0)
	R = aX
	goto aa
ab:
	aY = cz
	goto ac
ad:
	cA = m.G1
	aZ = 0
	if base.B2i32(cA == aZ)|base.B2i32(P == aZ) != 0 {
		goto ar
	}
	aq = A
as:
	cD = m.G1
	if cD == 0 {
		a5 = aq
		goto ap
	}
	S = aq
	goto ae
ar:
	m.StepsLeft = b - 1
	cB = Fn5634(m, A, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		at = A
		au = Q
		av = O
		aw = 0
		goto d
	}
	aq = cB
	goto as
af:
	m.StepsLeft = b - 1
	a0 = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a0
	T = a0
	goto ag
ah:
	m.StepsLeft = b - 1
	cG = Fn5633(m, T, S, 7, 24)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cH = m.G1
	if cH == a1 {
		at = S
		au = T
		av = O
		aw = a1
		goto d
	}
	B = cG
	goto ai
aj:
	a2 = B + 20
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = B + 12
	*(*int64)(unsafe.Add(a, uint32(a3))) = 0
	ar = a2
	as = a3
	goto ak
al:
	m.StepsLeft = b - 1
	cK = Fn5731(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		at = B
		au = ar
		av = as
		aw = 2
		goto d
	}
	a4 = cK
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = a4
	goto ao
aq:
	m.G0 = R + 16
	a6 = a5
	goto g
A:
	U = r
	goto B
C:
	ax = 0
	c0 = m.G1
	if c0 == 2 {
		goto at
	}
	E = U
	d = f
	a8 = ax
	a9 = ax
	aI = 0
au:
	c9 = m.G1
	if c9 == 2 {
		goto av
	}
	V = ax
aw:
	dg = m.G1
	if dg == 0 {
		goto ax
	}
	W = a8
	t = a9
ay:
	dj = m.G1
	bb = 0
	if base.B2i32(dj == bb)|base.B2i32(V == bb) != 0 {
		goto az
	}
	ak = aI
aA:
	dl = m.G1
	if dl != 0 {
		goto aB
	}
	X = base.B2i32(ak < 0)
aC:
	dm = m.G1
	if dm == 0 {
		goto aD
	}
	F = X
aE:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(V == 1) != 0 {
		goto aF
	}
	Y = t
aG:
	dr = m.G1
	be = 0
	if base.B2i32(dr == be)&base.B2i32(be <= Y) != 0 {
		bh = F
		bi = Y
		goto aH
	}
	bf = F
	bg = Y
aI:
	ds = m.G1
	if ds == 0 {
		goto aJ
	}
	bh = bf
	bi = bg
aH:
	du = m.G1
	if du == 0 {
		goto aK
	}
aL:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(V == 2) != 0 {
		goto aM
	}
b:
	dG = m.G1
	if dG == 1 {
		i = f
		j = U
		k = h
		l = o
		n = 2
		goto a
	}
	goto D
at:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 24
	c4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)))
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fE = *(*int64)(unsafe.Add(a, uint32(D)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = c5
	d = c8
	a8 = c6
	a9 = c7
	aI = fE
	goto au
e:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = aB
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aA
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = aJ
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 24
	goto b
av:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	V = df
	goto aw
ax:
	if d != 0 {
		ba = d + 44
		base.MemoryFill(m, ba, int32(0), int32(1024))
		di = *(*int32)(unsafe.Add(a, uint32(d)+4))
		W = di
		t = ba
		goto ay
	}
	m.StepsLeft = b - 1
	dh = Fn5334(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dh))) = 28
	fF = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(E))) = fF
	goto b
az:
	bc = 0
	m.StepsLeft = b - 1
	fG = Fn12470(m, W, 0, bc)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		az = W
		aA = t
		aJ = aI
		aB = bc
		goto e
	}
	ak = fG
	goto aA
aB:
	X = W
	goto aC
aD:
	if X != 0 {
		bf = X
		bg = t
		goto aI
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = dn
	goto aE
aF:
	m.StepsLeft = b - 1
	dp = Fn12473(m, F, t, 1024)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dq = m.G1
	if dq == bd {
		az = F
		aA = t
		aJ = ak
		aB = bd
		goto e
	}
	Y = dp
	goto aG
aJ:
	fH = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(E))) = fH
	dt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dt | 2
	goto b
aK:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn260(m, E, d)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		az = bh
		aA = bi
		aJ = ak
		aB = 2
		goto e
	}
	goto b
E:
	bK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bK
	Z = base.B2i32(base.I32_wrap_i64(bK) == 0)
	goto F
G:
	bj = dI
	goto H
I:
	bk = Z
	bl = o
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = m.G1
	if dJ == 0 {
		goto aO
	}
	aa = bk
	ab = bl
aP:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 3) != 0 {
		goto aQ
	}
aR:
	dM = m.G1
	if dM == 0 {
		goto aS
	}
	ac = aa
	p = ab
aT:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 4) != 0 {
		goto aU
	}
	ag = ac
aV:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(g == 5) != 0 {
		goto aW
	}
	bs = ag
aX:
	eq = m.G1
	if eq != 0 {
		goto aY
	}
	ah = c + 16
aZ:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(g == 6) != 0 {
		goto a0
	}
a1:
	eU = m.G1
	if eU == 0 {
		goto a2
	}
	bx = ah
a3:
	by = bx
	bz = p
	goto J
aO:
	fI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fI
	aa = c + 16
	ab = c + 8
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn255(m, aa, f, ab)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		i = f
		j = aa
		k = h
		l = ab
		n = 3
		goto a
	}
	goto aR
aS:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = dO
	p = dN
	goto aT
aU:
	aC = 0
	dQ = m.G1
	if dQ == 2 {
		goto a4
	}
	ae = ac
	aD = p
	bm = aC
	bn = aC
a5:
	dZ = m.G1
	if dZ == 2 {
		goto a6
	}
	bo = aC
a7:
	d6 = m.G1
	if d6 == 0 {
		goto a8
	}
	aE = bm
	aF = bn
a9:
	d9 = m.G1
	bp = 0
	if base.B2i32(d9 == bp)|base.B2i32(bo == bp) != 0 {
		goto ba
	}
	bq = ae
bb:
	ec = m.G1
	if ec == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	em = m.G1
	if em == 1 {
		i = f
		j = ac
		k = h
		l = p
		n = 4
		goto a
	}
	ag = br
	goto aV
a4:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ad)))
	dW = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = dV
	aD = dW
	bm = dY
	bn = dX
	goto a5
bd:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aE
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	br = 0
	goto h
a6:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bo = d5
	goto a7
a8:
	d7 = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	d8 = Fn4611(m)
	a = m.M
	b = m.StepsLeft
	aE = d7
	aF = d8
	goto a9
ba:
	m.StepsLeft = b - 1
	ea = Fn9507(m, aE, ae, aD, aF)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto bd
	}
	bq = ea
	goto bb
bc:
	br = bq
	goto h
aW:
	m.StepsLeft = b - 1
	eo = Fn4016(m, h, ag)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		i = f
		j = ag
		k = h
		l = p
		n = 5
		goto a
	}
	bs = eo
	goto aX
aY:
	ah = bs
	goto aZ
a0:
	es = m.G1
	if es == 2 {
		goto be
	}
	ai = ah
	aj = f
bf:
	ez = m.G1
	if ez == 2 {
		goto bg
	}
	bu = 0
bh:
	eG = m.G1
	if eG|aj == 0 {
		goto bi
	}
	eI = m.G1
	bv = 0
	if base.B2i32(eI == bv)|base.B2i32(bu == bv) != 0 {
		goto bj
	}
f:
	eT = m.G1
	if eT == 1 {
		i = f
		j = ah
		k = h
		l = p
		n = 6
		goto a
	}
	goto a1
be:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 8
	ew = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(bt)))
	ey = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ai = ex
	aj = ey
	goto bf
bk:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ai
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aj
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 8
	goto f
bg:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bu = eF
	goto bh
bi:
	m.StepsLeft = b - 1
	eH = Fn5334(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eH))) = 28
	fJ = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(ai))) = fJ
	goto f
bj:
	m.StepsLeft = b - 1
	Fn260(m, ai, aj)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bk
	}
	goto f
a2:
	bL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bL
	aG = base.I32_wrap_i64(bL)
	if aG != 0 {
		bk = aG
		bl = p
		goto aN
	}
	bx = aG
	goto a3
K:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
L:
	m.StepsLeft = b - 1
	Fn5109(m, u, 25238042)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		i = u
		j = H
		k = I
		l = J
		n = 7
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bE = 0
	e0 = m.G1
	if e0 == 2 {
		goto bl
	}
	bF = bE
bm:
	e7 = m.G1
	if e7 == 2 {
		goto bn
	}
	bG = bE
bo:
	fe = m.G1
	if fe == 0 {
		goto bp
	}
	aH = bF
bq:
	fg = m.G1
	bH = 0
	if base.B2i32(fg == bH)|base.B2i32(bG == bH) != 0 {
		goto br
	}
bs:
	fi = m.G1
	if fi == 0 {
		goto bt
	}
bu:
	ft = m.G1
	if ft == 1 {
		i = bA
		j = bB
		k = bC
		l = bD
		n = 8
		goto a
	}
	goto Q
bl:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bF = e6
	goto bm
bv:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bI
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bJ = 4
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + bJ
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = aH
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + bJ
	goto bu
bn:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	bG = fd
	goto bo
bp:
	ff = *(*int32)(unsafe.Add(a, _consts[6]))
	aH = ff
	goto bq
br:
	bI = 0
	m.StepsLeft = b - 1
	Fn5068(m, aH, 25270018, bI)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bv
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn770(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	b := m.M
	var d, T, ap, a, x, c, U, y, V, z, n, W, A, o, X, B int32
	var p, Y, q, e, Z, aa, k, C, ab, D, ac, E, r, ad, F, s int32
	var ae, G, t, af, H, f, ag, ah, u, v, ai, aj, ak, I, J, w int32
	var K, l, aq, L, g, ar, N, h, as, O, i, at, P, Q, al, am int32
	var an, ao int32
	var R, S int64
	_, _, _, _ = aq, ar, as, at
	m.StepsLeft = j - 1
	d = Fn12725(m, 28)
	b = m.M
	j = m.StepsLeft
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = j
	return d
e:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(b, uint32(d)+4)) = 8589934593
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
	u = ag
	v = ah
a:
	ai = 1
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = ai
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = v
	w = u + 32
	K = ai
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
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = I
	if I != 0 {
		goto ac
	}
	J = 1
ad:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = J
	w = ak
	K = J
	goto F
c:
	*(*int32)(unsafe.Add(b, uint32(x))) = aj
	ak = 0
	I = a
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
	ak = k
	I = int32(uint32(a) >> (uint(k) % 32))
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
		u = 0
		v = a
		goto a
	}
	ab = 2
	if a&ab != 0 {
		goto aD
	}
	D = ab
aE:
	u = D
	v = int32(uint32(a) >> (uint(D) % 32))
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
	u = H
	v = f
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
func Fn789(m *base.Module, l0 int32, l1 int32) int32 {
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
	bs = *(*int32)(unsafe.Add(a, _consts[7]))
	A = bs
	d = ab
	r = 0
	goto r
s:
	m.StepsLeft = b - 1
	bu = Fn7630(m, k, A)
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
	bR = Fn7619(m, e, 2)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[8]))
	n = b6
	goto ad
ae:
	ao = 0
	m.StepsLeft = b - 1
	b8 = Fn10868(m, C, n, ao, ao)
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
	cu = Fn7619(m, f, 2)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[8]))
	u = cJ
	goto al
am:
	ay = 0
	m.StepsLeft = b - 1
	cL = Fn10868(m, F, u, ay, ay)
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
	cP = *(*int32)(unsafe.Add(a, _consts[9]))
	w = cP
	goto B
C:
	aA = 0
	m.StepsLeft = b - 1
	cR = Fn10868(m, H, w, aA, aA)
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
	dd = Fn7657(m, l, 5, 25250711, 3377)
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
	dN = Fn7654(m, o, 5, 25250711, 3377)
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
	el = Fn7654(m, p, 5, 25250711, 3377)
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
	eD = Fn9651(m, X, Q)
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
func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aD = Fn1773(m, b)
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
	aR = Fn1773(m, b)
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
func Fn1030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, be, bf, bg, bh, bi, i, bj, bk, bl, bm, bn, bo, bp, j, d int32
	var C, aw, ax, ay, D, bq, br, bs, bt, bu, bv, bw, k, bx, by, az int32
	var bz, aA, o, V, E, bA, bB, bC, aB, bD, aC, bE, bF, bG, aD, F int32
	var aE, bH, bI, bJ, aF, bK, aG, aH, bL, p, aI, W, aJ, X, c, e int32
	var bM, bN, aK, bO, aL, G, f, g, bP, H, bQ, aM, bR, bS, aN, bT int32
	var aO, Y, x, bU, I, bV, aP, bW, bX, bY, bZ, b0, Z, b1, b2, b3 int32
	var J, aa, ab, b4, b5, b6, b7, b8, b9, ca, cb, aQ, cc, cd, aR, ce int32
	var cf, cg, ch, ci, cj, ck, ac, cl, cm, cn, aS, aT, co, aU, cp, y int32
	var cq, ad, cr, aV, ae, af, aW, cs, z, ct, cu, K, cv, ag, cw, L int32
	var cx, cy, cz, aX, aY, cA, cB, aZ, a0, l, N, cC, a1, ah, h, cD int32
	var O, cE, cF, cG, a2, cH, a3, ai, P, cI, Q, cJ, a4, cK, cL, cM int32
	var cN, cO, aj, cP, cQ, cR, R, ak, al, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, a5, c0, c1, a6, c2, c3, c4, c5, c6, c7, c8, am, c9, da, db int32
	var a7, dc, a8, dd, S, de, an, df, a9, ao, ap, ba, dg, A, dh, di int32
	var T, dj, aq, dk, ar, dl, dm, dn, do, dp, as, dq, bb, at, au, bc int32
	var dr, B, ds, dt, U, du, bd, av, dv, q, r, s, t, u, v, dw int32
	var dx, dy, dz, dA, dB, n, dC, dD, dE int32
	var dF, dG int64
	_ = dm
	w = 0
	be = m.G1
	if be == 2 {
		goto n
	}
	j = l0
	d = l1
	C = l2
	aw = w
	ax = w
	ay = w
	D = w
o:
	bq = m.G1
	if bq == 2 {
		goto p
	}
	k = w
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	W = j
	aJ = C
	X = aw
	c = ax
	e = ay
s:
	bM = m.G1
	if bM == 0 {
		goto t
	}
	G = W
	f = aJ
	g = X
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	H = G
w:
	bQ = m.G1
	aM = 0
	if base.B2i32(bQ == aM)|base.B2i32(k == aM) != 0 {
		goto x
	}
	aN = H
y:
	bT = m.G1
	if bT == 0 {
		goto z
	}
	Y = aN
	x = D
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	I = Y
C:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	aU = I
E:
	cp = m.G1
	if cp == 0 {
		goto F
	}
	ag = aU
G:
	cw = m.G1
	if cw != 0 {
		goto H
	}
	L = ag - 1
I:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(k == 2) != 0 {
		goto J
	}
	aX = L
K:
	aY = aX
L:
	cA = m.G1
	if cA == 0 {
		goto M
	}
	aZ = f
N:
	a0 = aY
	l = aZ
	N = x
O:
	cC = m.G1
	if cC == 0 {
		goto P
	}
	ah = a0
	h = g
Q:
	cD = m.G1
	if cD == 0 {
		goto R
	}
	O = ah
S:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(k == 3) != 0 {
		goto T
	}
	a2 = O
U:
	cH = m.G1
	if cH == 0 {
		goto V
	}
	ai = a2
	P = e
W:
	cI = m.G1
	if cI == 0 {
		goto X
	}
	Q = ai
Y:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 4) != 0 {
		goto Z
	}
	a8 = Q
aa:
	dd = m.G1
	if dd == 0 {
		goto ab
	}
	aq = a8
ac:
	dk = m.G1
	if dk != 0 {
		goto ad
	}
	ar = aq - 1
ae:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(k == 5) != 0 {
		goto af
	}
f:
	do = m.G1
	if do == 0 {
		goto ag
	}
	bd = h
ah:
	av = bd
j:
	dv = m.G1
	if dv == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 28
	bi = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = bj
	d = bp
	C = bk
	aw = bl
	ax = bm
	ay = bn
	D = bo
	goto o
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = v
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 28
	m.StepsLeft = b
	return 0
p:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	k = bw
	goto q
r:
	by = m.G0
	az = by - 16
	m.G0 = az
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	aA = 0
	o = *(*int32)(unsafe.Add(a, uint32(C)+4))
	V = 1
	if j == aA {
		p = V
		goto b
	}
	if j&3 != 0 {
		p = V
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if bA == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E+36)))
	if bB == o {
		goto k
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if bC&128 == 0 {
		p = V
		goto b
	}
k:
	aB = 0
	dF = *(*int64)(unsafe.Add(a, uint32(E+8)))
	bD = *(*int32)(unsafe.Add(a, uint32(E+4)))
	aC = base.I32_wrap_i64(int64(uint64(dF*base.I64_extend_i32_u(j-bD)) >> 48))
	bE = *(*int32)(unsafe.Add(a, uint32(E+int32(uint32(aC)>>3)&8188+316)))
	if int32(uint32(bE)>>(uint(aC)%32))&1 == aB {
		p = aB
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(o+776))))
	if bF != 1 {
		goto aj
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bG&32 != 0 {
		p = 1
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o+780)))
	F = *(*int32)(unsafe.Add(a, uint32(aD&-65536)))
	aE = F + 28
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bI = bH | 2
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bI)
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(o+776))) = uint8(bJ)
	aF = 1
	dG = *(*int64)(unsafe.Add(a, uint32(F+8)))
	bK = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aG = base.I32_wrap_i64(int64(uint64(dG*base.I64_extend_i32_u(aD-bK)) >> 48))
	aH = F + int32(uint32(aG)>>3)&8188 + 1084
	bL = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = int32(int64(bL) | int64(aF<<(uint(aG)%32)))
	p = aF
b:
	aI = p
ak:
	W = aI
	aJ = o
	X = aA
	c = az
	e = bz
	goto s
aj:
	aI = 1
	goto ak
t:
	if W != 0 {
		av = X
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bN == 0 {
		bO = *(*int32)(unsafe.Add(a, uint32(e)+16))
		aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
		G = base.B2i32(aL == 0)
		f = bO
		g = aL
		goto u
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	av = aK
	goto j
v:
	if G != 0 {
		a0 = G
		l = f
		N = D
		goto O
	}
	H = c + 8
	goto w
x:
	m.StepsLeft = b - 1
	bR = Fn9417(m, f, g, H)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		q = H
		r = f
		s = g
		t = e
		u = D
		v = 0
		goto a
	}
	aN = bR
	goto y
z:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = aO
	x = base.B2i32(aO != 1)
	goto A
B:
	if x != 0 {
		ag = Y
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	I = c + 8
	goto C
D:
	aP = 0
	bW = m.G1
	if bW == 2 {
		goto al
	}
	J = f
	aa = I
	ab = aP
am:
	b4 = m.G1
	b5 = m.G1
	if b5 == 2 {
		goto an
	}
	aQ = aP
ao:
	if base.B2i32(b4 == 0)|base.B2i32(aQ == 0) != 0 {
		goto ap
	}
	aR = J
aq:
	ce = m.G1
	if ce == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aT = 1
	co = m.G1
	if co == aT {
		q = I
		r = f
		s = g
		t = e
		u = x
		v = aT
		goto a
	}
	aU = aS
	goto E
al:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	J = b1
	aa = b2
	ab = b3
	goto am
as:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = J
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	aS = 0
	goto l
an:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aQ = cb
	goto ao
ap:
	m.StepsLeft = b - 1
	cc = Fn9431(m, J, aa, ab)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto as
	}
	aR = cc
	goto aq
ar:
	aS = aR
	goto l
F:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = m.G0
	ad = cq - 16
	m.G0 = ad
	if y == 0 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, _consts[11]))
	if cr != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn12727(m, y)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = ad + 16
	aY = y
	goto L
at:
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	if aV == 0 {
		goto au
	}
	z = aV
av:
	if z == 0 {
		K = z
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, _consts[13]))
	if ct != 0 {
		K = z
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(z+328)))
	m.StepsLeft = b - 1
	Fn5732(m, cu, y)
	a = m.M
	b = m.StepsLeft
	goto g
c:
	m.StepsLeft = b - 1
	cv = Fn5614(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5732(m, cv, y)
	a = m.M
	b = m.StepsLeft
	goto g
au:
	m.StepsLeft = b - 1
	ae = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ae
	af = 0
	if ae == af {
		K = af
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	if aW == 0 {
		K = af
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	z = cs
	goto av
H:
	L = ag
	goto I
J:
	m.StepsLeft = b - 1
	cy = Fn9434(m, f, g, 735, L)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		q = L
		r = f
		s = g
		t = e
		u = x
		v = 2
		goto a
	}
	aX = cy
	goto K
M:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aZ = cB
	goto N
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ah = base.B2i32(a1 == 0)
	h = a1
	goto Q
R:
	if ah != 0 {
		goto f
	}
	O = c + 12
	goto S
T:
	m.StepsLeft = b - 1
	cF = Fn9417(m, l, h, O)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		q = O
		r = l
		s = h
		t = e
		u = N
		v = 3
		goto a
	}
	a2 = cF
	goto U
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = a3
	P = base.B2i32(a3 != 1)
	goto W
X:
	if P != 0 {
		aq = ai
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	Q = c + 12
	goto Y
Z:
	a4 = 0
	cK = m.G1
	if cK == 2 {
		goto aw
	}
	R = l
	ak = Q
	al = a4
ax:
	cS = m.G1
	cT = m.G1
	if cT == 2 {
		goto ay
	}
	a5 = a4
az:
	if base.B2i32(cS == 0)|base.B2i32(a5 == 0) != 0 {
		goto aA
	}
	a6 = R
aB:
	c2 = m.G1
	if c2 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dc = m.G1
	if dc == 1 {
		q = Q
		r = l
		s = h
		t = P
		u = N
		v = 4
		goto a
	}
	a8 = a7
	goto aa
aw:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	R = cP
	ak = cQ
	al = cR
	goto ax
aD:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(am))) = R
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = al
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	a7 = 0
	goto m
ay:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a5 = cZ
	goto az
aA:
	m.StepsLeft = b - 1
	c0 = Fn9431(m, R, ak, al)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aD
	}
	a6 = c0
	goto aB
aC:
	a7 = a6
	goto m
ab:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	de = m.G0
	an = de - 16
	m.G0 = an
	if S == 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, _consts[11]))
	if df != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn12727(m, S)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = an + 16
	goto f
aE:
	a9 = *(*int32)(unsafe.Add(a, _consts[12]))
	if a9 == 0 {
		goto aF
	}
	A = a9
aG:
	if A == 0 {
		T = A
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, _consts[13]))
	if dh != 0 {
		T = A
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(A+328)))
	m.StepsLeft = b - 1
	Fn5732(m, di, S)
	a = m.M
	b = m.StepsLeft
	goto h
d:
	m.StepsLeft = b - 1
	dj = Fn5614(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5732(m, dj, S)
	a = m.M
	b = m.StepsLeft
	goto h
aF:
	m.StepsLeft = b - 1
	ao = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ao
	ap = 0
	if ao == ap {
		T = ap
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	if ba == 0 {
		T = ap
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	A = dg
	goto aG
ad:
	ar = aq
	goto ae
af:
	m.StepsLeft = b - 1
	dm = Fn9434(m, l, h, 735, ar)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		q = ar
		r = l
		s = h
		t = P
		u = N
		v = 5
		goto a
	}
	goto f
ag:
	dp = m.G0
	as = dp - 16
	m.G0 = as
	if d == 0 {
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, _consts[11]))
	if dq != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn12727(m, d)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = as + 16
	bd = 2
	goto ah
aH:
	bb = *(*int32)(unsafe.Add(a, _consts[12]))
	if bb == 0 {
		goto aI
	}
	B = bb
aJ:
	if B == 0 {
		U = B
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, _consts[13]))
	if ds != 0 {
		U = B
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(B+328)))
	m.StepsLeft = b - 1
	Fn5732(m, dt, d)
	a = m.M
	b = m.StepsLeft
	goto i
e:
	m.StepsLeft = b - 1
	du = Fn5614(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5732(m, du, d)
	a = m.M
	b = m.StepsLeft
	goto i
aI:
	m.StepsLeft = b - 1
	at = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	au = 0
	if at == au {
		U = au
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if bc == 0 {
		U = au
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	B = dr
	goto aJ
ai:
	m.G0 = c + 16
	m.StepsLeft = b
	return av
}
func Fn1069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	bO = Fn7654(m, v, 11, 25313826, 3441)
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
	ck = *(*int32)(unsafe.Add(a, _consts[14]))
	z = ck
	goto at
au:
	ao = 0
	m.StepsLeft = b - 1
	Fn5068(m, z, 25238387, ao)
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
	cQ = Fn6309(m, t, t)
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
	Fn9551(m, h)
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
	Fn5212(m, h)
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
		dZ = *(*int32)(unsafe.Add(a, _consts[14]))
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
	Fn5068(m, D, 25238387, aN)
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
	Fn10180(m)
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
	d6 = *(*int32)(unsafe.Add(a, _consts[14]))
	U = d6
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5068(m, U, 27754448, 0)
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
	em = Fn6384(m, r)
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
	eI = Fn7465(m, H, aX)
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
	ff = Fn7465(m, J, a5)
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
func Fn1078(m *base.Module, l0 int32, l1 float64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bk, bl, bm, bn, bo, g, bp, bq, br, bs, bt, bu, bv, bw, c int32
	var aB, aC, aD, aE, aF, aG, l, bx, by, bz, bA, bB, bC, bD, r, bE int32
	var bF, P, ag, aH, Q, s, n, ah, z, o, bG, aI, ai, bH, bI, bJ int32
	var bK, bL, t, bM, bN, bO, bP, bQ, bR, p, R, aj, S, aJ, aK, bS int32
	var bT, bU, bV, bW, bX, bY, aL, bZ, b0, aM, T, d, b1, aN, aO, b2 int32
	var aP, ak, al, am, b3, aQ, b4, b5, an, b6, b7, b8, ao, b9, ca, cb int32
	var cc, cd, ce, cf, u, cg, ch, ci, aR, cj, f, ck, U, cl, aS, h int32
	var ap, cm, cn, aT, V, W, co, aU, cp, aq, cq, cr, k, cs, v, ct int32
	var A, aV, aW, B, cu, X, Y, aX, ar, as, Z, cv, cw, cx, aY, C int32
	var w, D, E, cy, aZ, F, at, au, cz, a0, a1, a2, G, a3, av, cA int32
	var aa, ab, cB, aw, cC, cD, cE, cF, cG, x, cH, cI, cJ, cK, cL, cM int32
	var q, ac, ax, ad, a4, a5, cN, cO, cP, cQ, cR, cS, cT, a6, cU, cV int32
	var a7, ae, e, cW, a8, cX, a9, ay, az, ba, cY, bb, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, y, db, dc, dd, de, bc, bd, be int32
	var bf, df, dg, bg, bh, bi, bj, dh, di, aA, dj, dk, dl, H, I, J int32
	var K, L, N, O, dm, dn, do, dp, dq, dr, i, ds, dt, du int32
	var dv, af float64
	_ = cZ
	j = 0
	bk = m.G1
	if bk == 2 {
		goto g
	}
	c = l0
	af = l1
	aB = j
	aC = j
	aD = j
	aE = j
	aF = j
	aG = j
	l = j
h:
	bx = m.G1
	if bx == 2 {
		goto i
	}
	r = j
j:
	bE = m.G1
	if bE == 0 {
		goto k
	}
	Q = aB
	s = aC
	n = aD
	ah = aE
	z = aF
	o = aG
l:
	bG = m.G1
	aI = 0
	if base.B2i32(bG == aI)|base.B2i32(r == aI) != 0 {
		goto m
	}
	f = ah
n:
	ck = m.G1
	if ck != 0 {
		goto o
	}
	U = base.B2i32(uint32(f) < uint32(s))
p:
	cl = m.G1
	if cl == 0 {
		goto q
	}
	h = U
	ap = s
r:
	cm = m.G1
	if cm|ap == 0 {
		goto s
	}
	cn = m.G1
	if cn == 0 {
		goto t
	}
	V = ap
	W = n
u:
	co = m.G1
	if W != 0 {
		goto v
	}
	aU = 1
w:
	if aU != 0 {
		goto x
	}
	B = h
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
	ar = V
	as = W
	Z = l
A:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(r == 2) != 0 {
		goto B
	}
	aY = B
C:
	C = aY
	w = ar
	D = as
	E = Z
b:
	cy = m.G1
	if cy == 0 {
		goto D
	}
E:
	aZ = C
	F = w
	at = D
	au = E
F:
	cz = m.G1
	if cz == 0 {
		goto G
	}
	a1 = aZ
H:
	a2 = a1
	G = F
	a3 = at
	av = au
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	aa = a2
	ab = a3
K:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(r == 3) != 0 {
		goto L
	}
M:
	bc = aa
	bd = G
	be = ab
	bf = av
N:
	df = m.G1
	if df == 0 {
		goto O
	}
	bg = bc
	bh = bd
	bi = be
	bj = bf
P:
	dh = m.G1
	if dh == 0 {
		goto Q
	}
	aA = c
R:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(r == 4) != 0 {
		goto S
	}
T:
	dl = m.G1
	if dl == 0 {
		goto U
	}
	m.StepsLeft = b
	return
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 40
	bo = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dv = *(*float64)(unsafe.Add(a, uint32(g)+4))
	c = bp
	af = dv
	aB = bq
	aC = br
	aD = bs
	aE = bt
	aF = bu
	aG = bv
	l = bw
	goto h
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = O
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*float64)(unsafe.Add(a, uint32(i)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = N
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 40
	m.StepsLeft = b
	return
i:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	r = bD
	goto j
k:
	bF = m.G0
	P = bF - 32
	m.G0 = P
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*float64)(unsafe.Add(a, uint32(P)+16)) = af
	aH = c + 56
	Q = P + 16
	s = 4096 - ag
	n = aH + ag
	ah = ag
	z = P
	o = aH
	goto l
m:
	ai = 0
	bH = m.G1
	if bH == 2 {
		goto V
	}
	p = n
	R = s
	aj = 25253096
	S = Q
	aJ = ai
	aK = ai
W:
	bS = m.G1
	if bS == 2 {
		goto X
	}
	aL = ai
Y:
	bZ = m.G1
	if bZ == 0 {
		goto Z
	}
	T = aJ
	d = aK
aa:
	b1 = m.G1
	if b1 == 0 {
		goto ab
	}
	al = R
	am = T
ac:
	b3 = m.G1
	aQ = 0
	if base.B2i32(b3 == aQ)|base.B2i32(aL == aQ) != 0 {
		goto ad
	}
	an = am
ae:
	b6 = m.G1
	if b6 == 0 {
		goto af
	}
ag:
	ao = an
d:
	b9 = m.G1
	if b9 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cj = m.G1
	if cj == 1 {
		H = c
		I = Q
		J = s
		K = n
		L = ah
		N = l
		O = 0
		goto a
	}
	f = aR
	goto n
V:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 24
	bL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+20))
	p = bM
	R = bN
	aj = bO
	S = bP
	aJ = bR
	aK = bQ
	goto W
ai:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = am
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	aR = 0
	goto e
X:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aL = bY
	goto Y
Z:
	b0 = m.G0
	aM = b0 - 32
	m.G0 = aM
	T = base.B2i32(p == 0)
	d = aM
	goto aa
ab:
	if T == 0 {
		goto aj
	}
	aO = T
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	b2 = 520
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(b2)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4452
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aP
	if p != 0 {
		goto al
	}
	ak = aP
am:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	al = d + 4
	am = aO
	goto ac
aj:
	aN = -1
	if R <= 0 {
		ao = aN
		goto d
	}
	aO = aN
	goto ak
al:
	ak = R - 1
	goto am
ad:
	m.StepsLeft = b - 1
	b4 = Fn9394(m, al, aj, S)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ai
	}
	an = b4
	goto ae
af:
	if p == 0 {
		ao = an
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(b8)
	goto ag
ah:
	m.G0 = d + 32
	aR = ao
	goto e
o:
	U = Q
	goto p
q:
	if U != 0 {
		bc = U
		bd = s
		be = n
		bf = l
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h = aS
	ap = base.B2i32(4096 <= uint32(f+aS))
	goto r
s:
	a2 = h
	G = h
	a3 = n
	av = l
	goto I
t:
	if h != 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
		V = aT
		W = base.B2i32(aT == 0)
		goto u
	}
	aZ = h
	F = 0
	at = n
	au = l
	goto F
v:
	aU = co
	goto w
x:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(r == 1) != 0 {
		goto an
	}
	k = h
ao:
	cs = m.G1
	if cs == 0 {
		goto ap
	}
	B = k
	goto y
an:
	aq = 1
	m.StepsLeft = b - 1
	cq = Fn12669(m, o, aq, h, V)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == aq {
		H = c
		I = h
		J = V
		K = W
		L = f
		N = l
		O = aq
		goto a
	}
	k = cq
	goto ao
ap:
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ct = base.B2i32(uint32(v) <= uint32(k))
	if uint32(v) <= uint32(k) {
		C = k
		w = 0
		D = ct
		E = v
		goto b
	}
	A = v - k
	aV = base.B2i32(A == 0)
	if A == 0 {
		C = k
		w = A
		D = aV
		E = v
		goto b
	}
	aW = k + o
	base.MemoryCopy(m, o, aW, A)
	C = aW
	w = A
	D = aV
	E = v
	goto b
z:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = base.B2i32(Y == X)
	if Y == X {
		C = B
		w = X
		D = aX
		E = Y
		goto b
	}
	ar = X
	as = aX
	Z = Y
	goto A
B:
	m.StepsLeft = b - 1
	cw = Fn9552(m, Z, o, B)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		H = c
		I = B
		J = ar
		K = as
		L = f
		N = Z
		O = 2
		goto a
	}
	aY = cw
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = w
	goto E
G:
	a0 = base.B2i32(4096 <= uint32(F+f))
	if 4096 <= uint32(F+f) {
		bg = a0
		bh = F
		bi = at
		bj = au
		goto P
	}
	a1 = a0
	goto H
J:
	*(*float64)(unsafe.Add(a, uint32(z))) = af
	aa = 4096 - G
	ab = G + o
	goto K
L:
	aw = 0
	cC = m.G1
	if cC == 2 {
		goto aq
	}
	q = ab
	ac = aa
	ax = 25253096
	ad = z
	a4 = aw
	a5 = aw
ar:
	cN = m.G1
	if cN == 2 {
		goto as
	}
	a6 = aw
at:
	cU = m.G1
	if cU == 0 {
		goto au
	}
	ae = a4
	e = a5
av:
	cW = m.G1
	if cW == 0 {
		goto aw
	}
	az = ac
	ba = ae
ax:
	cY = m.G1
	bb = 0
	if base.B2i32(cY == bb)|base.B2i32(a6 == bb) != 0 {
		goto ay
	}
az:
	c1 = m.G1
	if c1 == 0 {
		goto aA
	}
c:
	c4 = m.G1
	if c4 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	de = m.G1
	if de == 1 {
		H = c
		I = aa
		J = G
		K = ab
		L = f
		N = av
		O = 3
		goto a
	}
	goto M
aq:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 24
	cG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(x)))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(x)+20))
	q = cH
	ac = cI
	ax = cJ
	ad = cK
	a4 = cM
	a5 = cL
	goto ar
aC:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = ba
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 24
	goto f
as:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a6 = cT
	goto at
au:
	cV = m.G0
	a7 = cV - 32
	m.G0 = a7
	ae = base.B2i32(q == 0)
	e = a7
	goto av
aw:
	if ae == 0 {
		goto aD
	}
	a8 = ae
aE:
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	cX = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 4452
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a9
	if q != 0 {
		goto aF
	}
	ay = a9
aG:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ay
	az = e + 4
	ba = a8
	goto ax
aD:
	if ac <= 0 {
		goto c
	}
	a8 = -1
	goto aE
aF:
	ay = ac - 1
	goto aG
ay:
	m.StepsLeft = b - 1
	cZ = Fn9394(m, az, ax, ad)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aC
	}
	goto az
aA:
	if q == 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(c3)
	goto c
aB:
	m.G0 = e + 32
	goto f
O:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f + dg
	m.G0 = z + 32
	m.StepsLeft = b
	return
Q:
	di = *(*int32)(unsafe.Add(a, _consts[14]))
	aA = di
	goto R
S:
	m.StepsLeft = b - 1
	Fn5068(m, aA, 25218957, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		H = aA
		I = bg
		J = bh
		K = bi
		L = f
		N = bj
		O = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var C, Q, R, S, T, U, c, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, i, j, g, t, u, h, k, n, o, p, v, ag, ah, ai int32
	var aj, ak, al, am, q, an, D, ao, ap, l, aq, ar, as, E, at, r int32
	var au, av, F, aw, d, ax, w, ay, az, G, H, I, x, J, K, aA int32
	var aB, s, aC, aD, aE, b, aF, L, aG, aH, N, aI, y, z, A, B int32
	var aJ, aK, aL, aM, aN, aO, e, aP, aQ, aR int32
	var aS, aT, O, aU, aV, P, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	C = 0
	Q = m.G1
	if Q == 2 {
		goto b
	}
	i = l0
	j = l1
	g = l2
	t = l3
	u = l4
	h = l5
	k = l6
	n = l7
	o = l8
	p = l9
	v = C
c:
	ag = m.G1
	if ag == 2 {
		goto d
	}
	q = C
e:
	an = m.G1
	D = 0
	if base.B2i32(an == D)|base.B2i32(q == D) != 0 {
		goto f
	}
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	l = base.B2i32(g == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	r = g
k:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(q == 1) != 0 {
		goto l
	}
	d = r
m:
	ax = m.G1
	if ax == 0 {
		goto n
	}
	H = h
	I = l
o:
	x = d
	J = H
	K = I
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	s = J
r:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(q == 2) != 0 {
		goto s
	}
	b = s
t:
	aF = m.G1
	if aF == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 44
	U = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+40))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = V
	j = af
	g = W
	t = X
	u = Y
	h = Z
	k = aa
	n = ab
	o = ac
	p = ad
	v = ae
	goto c
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = B
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = A
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 44
	m.StepsLeft = f
	return 0
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	q = am
	goto e
f:
	m.StepsLeft = f - 1
	Fn1319(m, i, g)
	a = m.M
	f = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		y = g
		z = h
		A = v
		B = 0
		goto a
	}
	goto g
h:
	l = v
	goto i
j:
	if l != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(i)+204))
		r = at
		goto k
	}
	aS = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = aT
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	E = ar&32767 | as<<15
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	x = g
	J = E
	K = l
	goto p
l:
	m.StepsLeft = f - 1
	av = Fn7398(m, r, 44, 24, 4)
	a = m.M
	f = m.StepsLeft
	F = 1
	aw = m.G1
	if aw == F {
		y = r
		z = h
		A = l
		B = F
		goto a
	}
	d = av
	goto m
n:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = O
	*(*int64)(unsafe.Add(a, uint32(d+12))) = O
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11264
	aU = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aV
	w = *(*int32)(unsafe.Add(a, uint32(i)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = w + 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	G = ay&32767 | az<<15
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	H = G
	I = w
	goto o
q:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+204))
	s = aB
	goto r
s:
	m.StepsLeft = f - 1
	aD = Fn7398(m, s, 31, 104, 4)
	a = m.M
	f = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		y = x
		z = s
		A = K
		B = 2
		goto a
	}
	b = aD
	goto t
u:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = P
	*(*int64)(unsafe.Add(a, uint32(b+12))) = P
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 7936
	aW = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aX
	L = *(*int32)(unsafe.Add(a, uint32(i)+208))
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = L + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	N = aH & 32767
	*(*int32)(unsafe.Add(a, uint32(b))) = N | aG<<15
	a0 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	if j != 0 {
		goto v
	}
w:
	m.StepsLeft = f
	return b
v:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI&-32768 | N
	goto w
}
func Fn1228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = Fn7398(m, r, N, 36, 4)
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
	aE = Fn7398(m, s, 99, 44, 4)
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
	aM = Fn7398(m, v, 99, 44, 4)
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
func Fn1395(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, a9, ba, bb, bc, bd, d, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var b, x, ay, az, aA, Z, aB, j, k, bn, bo, bp, bq, br, bs, bt int32
	var l, bu, bv, aC, bw, bx, by, y, n, i, o, bz, aD, bA, bB, g int32
	var bC, z, bD, bE, aE, aa, bF, ab, bG, bH, bI, bJ, bK, p, bL, bM int32
	var bN, bO, bP, A, B, q, aF, ac, bQ, bR, bS, bT, bU, bV, bW, C int32
	var bX, bY, ad, r, bZ, aG, b0, b1, D, b2, b3, b4, s, E, b5, aH int32
	var b6, b7, aI, b8, ae, b9, af, ca, cb, aJ, cc, cd, ce, ag, ah, ai int32
	var aj, cf, cg, ch, ci, cj, ck, t, cl, cm, cn, aK, co, cp, h, cq int32
	var aL, cr, aM, cs, F, G, ct, aN, cu, H, I, cv, cw, cx, cy, cz int32
	var cA, ak, cB, cC, cD, J, al, am, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var aO, aP, cM, cN, aQ, cO, cP, cQ, cR, cS, cT, cU, an, cV, cW, cX int32
	var aR, cY, ao, cZ, aS, aT, c0, aU, ap, c1, aV, c2, aq, aW, K, u int32
	var v, ar, as, c3, aX, w, c4, c5, L, N, at, c6, c7, c8, c9, da int32
	var db, au, dc, dd, de, O, av, aw, df, dg, dh, di, dj, dk, dl, dm int32
	var aY, aZ, dn, do, a0, dp, dq, dr, ds, dt, du, dv, ax, dw, dx, dy int32
	var a1, dz, P, dA, dB, dC, a2, a3, a4, dD, dE, a5, a6, a7, a8, dF int32
	var Q, dG, R, S, T, U, V, W, X, Y, dH, dI, dJ, dK, dL, dM int32
	var e, dN, dO, dP int32
	_ = cc
	f = 0
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	b = l0
	x = l1
	ay = f
	az = f
	aA = f
	Z = f
	aB = f
	j = f
	k = f
h:
	bn = m.G1
	if bn == 2 {
		goto i
	}
	l = f
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	y = ay
	n = az
	i = aA
	o = aB
l:
	bz = m.G1
	aD = 0
	if base.B2i32(bz == aD)|base.B2i32(l == aD) != 0 {
		goto m
	}
	g = Z
n:
	bC = m.G1
	if bC != 0 {
		goto o
	}
	z = base.B2i32(0 < g)
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	aa = x
r:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	cp = m.G1
	if cp == 0 {
		goto u
	}
	h = aa
v:
	cq = m.G1
	if cq == 0 {
		goto w
	}
	F = z
	G = n
x:
	ct = m.G1
	if ct == 0 {
		goto y
	}
	H = F
	I = G
z:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	ao = H
B:
	cZ = m.G1
	if cZ == 0 {
		goto C
	}
D:
	aS = ao
	aT = I
E:
	c0 = m.G1
	if c0 == 0 {
		goto F
	}
	K = aS
	u = aT
	v = i
	ar = j
	as = k
G:
	c3 = m.G1
	if c3 == 0 {
		goto H
	}
	L = K
	N = v
	at = ar
I:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(l == 3) != 0 {
		goto J
	}
	P = L
K:
	dA = m.G1
	if dA == 0 {
		goto L
	}
	a2 = P
	a3 = N
	a4 = at
M:
	dD = m.G1
	if dD == 0 {
		goto N
	}
	a5 = a2
O:
	a6 = a5
	a7 = a3
	a8 = a4
P:
	dF = m.G1
	if dF == 0 {
		goto Q
	}
R:
	Q = h
b:
	dG = m.G1
	if dG == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 36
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
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = be
	x = bm
	ay = bf
	az = bg
	aA = bh
	Z = bi
	aB = bj
	j = bk
	k = bl
	goto h
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = Y
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = X
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 36
	m.StepsLeft = c
	return 0
i:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	l = bt
	goto j
k:
	bv = m.G0
	aC = bv - 16
	m.G0 = aC
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	by = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = by - 1
	n = bw
	i = bx
	o = aC
	goto l
m:
	m.StepsLeft = c - 1
	bA = Fn4637(m, y, n, i)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		R = x
		S = y
		T = n
		U = i
		V = Z
		W = j
		X = k
		Y = 0
		goto a
	}
	g = bA
	goto n
o:
	z = y
	goto p
q:
	if z != 0 {
		h = x
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aE = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	aa = aE
	goto r
s:
	ab = 0
	bG = m.G1
	if bG == 2 {
		goto T
	}
	A = b
	B = 25353139
	q = o
	aF = ab
	ac = ab
U:
	bQ = m.G1
	if bQ == 2 {
		goto V
	}
	C = ab
W:
	bX = m.G1
	if bX == 0 {
		goto X
	}
	r = aF
Y:
	bZ = m.G1
	aG = 0
	if base.B2i32(bZ == aG)|base.B2i32(C == aG) != 0 {
		goto Z
	}
	D = B
aa:
	b2 = m.G1
	if b2 == 0 {
		goto ab
	}
	s = q
	E = ac
ac:
	b5 = m.G1
	if s != 0 {
		goto ad
	}
	aH = 1
ae:
	if aH != 0 {
		goto af
	}
	af = s
ag:
	ca = m.G1
	if ca == 0 {
		goto ah
	}
ai:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(C == 2) != 0 {
		goto aj
	}
ak:
	ce = m.G1
	if ce == 0 {
		goto al
	}
d:
	aK = 1
	co = m.G1
	if co == aK {
		R = aa
		S = z
		T = n
		U = i
		V = g
		W = j
		X = k
		Y = aK
		goto a
	}
	goto t
T:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	bM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	A = bL
	B = bP
	q = bM
	aF = bN
	ac = bO
	goto U
c:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aj
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(t))) = A
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ai
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	goto d
V:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	C = bW
	goto W
X:
	bY = m.G0
	ad = bY - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = q
	r = ad
	goto Y
Z:
	m.StepsLeft = c - 1
	b0 = Fn9399(m, B, q)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		ag = B
		ah = q
		ai = ac
		aj = 0
		goto c
	}
	D = b0
	goto aa
ab:
	m.StepsLeft = c - 1
	b3 = Fn1367(m, A)
	a = m.M
	c = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, _consts[17]))
	s = b4
	E = b3
	goto ac
ad:
	aH = b5
	goto ae
af:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(C == 1) != 0 {
		goto am
	}
	ae = s
an:
	b9 = m.G1
	if b9 == 0 {
		goto ao
	}
ap:
	af = ae
	goto ag
am:
	m.StepsLeft = c - 1
	b7 = Fn9980(m, 25213198, 13)
	a = m.M
	c = m.StepsLeft
	aI = 1
	b8 = m.G1
	if b8 == aI {
		ag = D
		ah = s
		ai = E
		aj = aI
		goto c
	}
	ae = b7
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[17])) = ae
	goto ap
ah:
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	goto ai
aj:
	aJ = 1
	m.StepsLeft = c - 1
	cc = Fn10868(m, E, af, aJ, r)
	a = m.M
	c = m.StepsLeft
	cd = m.G1
	if cd == aJ {
		ag = D
		ah = af
		ai = E
		aj = 2
		goto c
	}
	goto ak
al:
	m.StepsLeft = c - 1
	Fn1318(m, A)
	a = m.M
	c = m.StepsLeft
	m.G0 = r + 16
	goto d
u:
	Q = -1
	goto b
w:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL + 1
	cr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*uint8)(unsafe.Add(a, uint32(cr+aL))) = uint8(h)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = aM
	G = base.B2i32(cs < aM)
	goto x
y:
	if G != 0 {
		aS = F
		aT = G
		goto E
	}
	aN = F << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	cu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	H = aN
	I = cu
	goto z
A:
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	J = I
	al = H
	am = 1
ar:
	cE = m.G1
	cF = m.G1
	if cF == 2 {
		goto as
	}
	aO = 0
at:
	if base.B2i32(cE == 0)|base.B2i32(aO == 0) != 0 {
		goto au
	}
	aQ = J
av:
	cO = m.G1
	if cO == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cY = m.G1
	if cY == 1 {
		R = h
		S = H
		T = I
		U = i
		V = g
		W = j
		X = k
		Y = 2
		goto a
	}
	ao = aR
	goto B
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	J = cB
	al = cC
	am = cD
	goto ar
ax:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aP
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(an))) = J
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
	aR = 0
	goto e
as:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aO = cL
	goto at
au:
	aP = 0
	m.StepsLeft = c - 1
	cM = Fn5830(m, J, al, am, aP)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto ax
	}
	aQ = cM
	goto av
aw:
	aR = aQ
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	goto D
F:
	aU = 1
	ap = g - aU
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aV = ap + c1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	if g == aU {
		Q = h
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = ap + c2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	K = aW
	u = ap
	v = aq
	ar = aV
	as = base.B2i32(aq < aW)
	goto G
H:
	if as != 0 {
		a2 = K
		a3 = v
		a4 = ar
		goto M
	}
	aX = K
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = aX << 1
	c4 = base.B2i32(w <= v)
	if w <= v {
		aX = w
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	L = w
	N = c5
	at = c4
	goto I
J:
	c7 = m.G1
	if c7 == 2 {
		goto az
	}
	O = N
	av = L
	aw = 1
aA:
	df = m.G1
	dg = m.G1
	if dg == 2 {
		goto aB
	}
	aY = 0
aC:
	if base.B2i32(df == 0)|base.B2i32(aY == 0) != 0 {
		goto aD
	}
	a0 = O
aE:
	dp = m.G1
	if dp == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dz = m.G1
	if dz == 1 {
		R = h
		S = L
		T = u
		U = N
		V = g
		W = at
		X = as
		Y = 3
		goto a
	}
	P = a1
	goto K
az:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 12
	db = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(au)))
	dd = *(*int32)(unsafe.Add(a, uint32(au)+4))
	de = *(*int32)(unsafe.Add(a, uint32(au)+8))
	O = dc
	av = dd
	aw = de
	goto aA
aG:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aZ
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = O
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	a1 = 0
	goto f
aB:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aY = dm
	goto aC
aD:
	aZ = 0
	m.StepsLeft = c - 1
	dn = Fn5830(m, O, av, aw, aZ)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aG
	}
	a0 = dn
	goto aE
aF:
	a1 = a0
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	dB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a6 = P
	a7 = dC
	a8 = dB
	goto P
N:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a5 = dE
	goto O
Q:
	if u == 0 {
		Q = h
		goto b
	}
	base.MemoryCopy(m, a6+(a7-u), a8-g+1, u)
	goto R
S:
	m.G0 = o + 16
	m.StepsLeft = c
	return Q
}
func Fn1455(m *base.Module, l0 int32, l1 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 25169237
		*(*int32)(unsafe.Add(a, uint32(l0))) = 3
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a2
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = as
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25369969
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
	az = Fn12724(m, z)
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
	ay = Fn12730(m, x, z)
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
	aM = Fn12724(m, D)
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
	aL = Fn12730(m, l, D)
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
func Fn1576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bk, bl, bm, bn, bo, j, bp, bq, br, bs, bt, bu, bv, e, u int32
	var y, at, X, Y, au, bw, bx, by, bz, bA, bB, bC, f, bD, bE, av int32
	var d, z, bF, aw, G, bG, bH, bI, bJ, bK, H, bL, bM, bN, bO, g int32
	var v, A, ax, bP, bQ, bR, bS, bT, bU, bV, Z, bW, w, bX, bY, ay int32
	var az, aA, I, J, bZ, aa, aB, b0, aC, b1, b2, b3, aD, b4, aE, K int32
	var L, b5, b6, ab, b7, aF, b8, b9, aG, aH, aI, aJ, ca, cb, cc, cd int32
	var ce, cf, N, cg, ch, ci, aK, cj, c, ck, O, cl, cm, cn, ac, B int32
	var aL, ad, h, C, co, aM, cp, cq, cr, cs, ct, cu, cv, i, cw, cx int32
	var cy, cz, cA, cB, cC, aN, cD, aO, cE, cF, cG, aP, cH, cI, aQ, aR int32
	var cJ, cK, cL, cM, cN, cO, aS, cP, cQ, cR, cS, cT, aT, aU, cU, k int32
	var cV, P, cW, cX, D, cY, aV, cZ, c0, c1, ae, c2, af, c3, Q, E int32
	var c4, aW, c5, c6, aX, c7, aY, aZ, a0, a1, a2, a3, c8, c9, a4, ag int32
	var R, da, S, db, ah, dc, dd, de, df, dg, a5, dh, di, T, a6, dj int32
	var dk, dl, dm, dn, do, dp, a7, dq, a8, l, a9, dr, ds, dt, ba, du int32
	var dv, ai, dw, bb, dx, dy, dz, dA, dB, dC, dD, bc, dE, dF, dG, bd int32
	var dH, be, dI, aj, F, U, dJ, dK, dL, dM, dN, V, ak, al, am, dO int32
	var bf, dP, dQ, dR, dS, dT, an, dU, dV, dW, W, ao, ap, dX, dY, dZ int32
	var d0, d1, d2, d3, aq, d4, bg, d5, d6, ar, d7, bh, d8, d9, bi, bj int32
	var ea, eb, ec, ed, ee, ef, as, eg, eh, ei, ej, ek, n, o, p, q int32
	var r, s, el, em, en, eo, ep, eq, t, er, es, et int32
	x = 0
	bk = m.G1
	if bk == 2 {
		goto l
	}
	e = l0
	u = l1
	y = l2
	at = x
	X = x
	Y = x
	au = x
m:
	bw = m.G1
	if bw == 2 {
		goto n
	}
	f = x
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	d = at
	z = au
q:
	bF = m.G1
	aw = 0
	if base.B2i32(bF == aw)|base.B2i32(f == aw) != 0 {
		goto r
	}
	c = X
s:
	ck = m.G1
	if ck != 0 {
		goto t
	}
	O = base.B2i32(e <= 0)
u:
	cl = m.G1
	if cl == 0 {
		goto v
	}
	ad = u
	h = O
	C = z
w:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	k = e
y:
	cV = m.G1
	if cV != 0 {
		goto z
	}
	P = base.B2i32(k == 2)
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	D = P
C:
	cY = m.G1
	if D != 0 {
		goto D
	}
	aV = 1
E:
	if aV != 0 {
		goto F
	}
	af = D
G:
	c3 = m.G1
	if c3 == 0 {
		goto H
	}
	Q = af
	E = C
I:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	aX = k
K:
	c7 = m.G1
	if c7 == 0 {
		goto L
	}
	a1 = aX
	a2 = Q
	a3 = E
M:
	c8 = m.G1
	if c8 == 0 {
		goto N
	}
O:
	a4 = a1
	ag = a2
	R = a3
P:
	da = m.G1
	if da != 0 {
		goto Q
	}
	S = d + 12
R:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	be = S
T:
	dI = m.G1
	if dI == 0 {
		goto U
	}
	F = be
	U = ag
V:
	dJ = m.G1
	if dJ == 0 {
		goto W
	}
X:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
b:
	dM = m.G1
	if dM == 0 {
		goto Z
	}
	V = F
	ak = U
	al = h
	am = R
d:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
ab:
	ek = m.G1
	if ek == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 28
	bo = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	br = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = bp
	u = bv
	y = bq
	at = br
	X = bs
	Y = bt
	au = bu
	goto m
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = s
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(t))) = n
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 28
	m.StepsLeft = b
	return 0
n:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	f = bC
	goto o
p:
	bE = m.G0
	av = bE - 16
	m.G0 = av
	d = av
	z = 1
	goto q
r:
	G = 0
	bG = m.G1
	if bG == 2 {
		goto ad
	}
	g = y
	v = 25746108
	A = G
	ax = G
ae:
	bP = m.G1
	if bP == 2 {
		goto af
	}
	Z = G
ag:
	bW = m.G1
	if bW != 0 {
		goto ah
	}
	w = base.B2i32(g == 0)
ai:
	bX = m.G1
	if bX == 0 {
		goto aj
	}
	aA = G
	I = A
	J = w
ak:
	bZ = m.G1
	if bZ == 0 {
		goto al
	}
am:
	b0 = m.G1
	aC = 0
	if base.B2i32(b0 == aC)|base.B2i32(Z == aC) != 0 {
		goto an
	}
ao:
	b2 = m.G1
	if b2 == 0 {
		goto ap
	}
aq:
	b3 = m.G1
	if b3 == 0 {
		goto ar
	}
	K = I
	L = J
c:
	b5 = m.G1
	if b5 == 0 {
		goto as
	}
	ab = v
at:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(Z == 1) != 0 {
		goto au
	}
av:
	b9 = m.G1
	if b9 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cj = m.G1
	if cj == 1 {
		n = e
		o = u
		p = X
		q = Y
		r = z
		s = 0
		goto a
	}
	c = aK
	goto s
ad:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	bM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(H)+12))
	g = bL
	v = bM
	A = bO
	ax = bN
	goto ae
f:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aJ
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aH
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	aK = 0
	goto e
af:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	Z = bV
	goto ag
ah:
	w = ax
	goto ai
aj:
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
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if bY&31 != 12 {
		K = A
		L = w
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+16)))
	az = ay & -2
	aA = az
	I = ay
	J = az
	goto ak
al:
	aa = aA
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == aa {
		goto aq
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aB != 0 {
		aa = aB
		goto ax
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn5108(m, J, v)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aG = v
		aH = I
		aI = J
		aJ = 0
		goto f
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	aD = g + 20
	if I&1 != 0 {
		goto ay
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = b4
az:
	aK = aE
	goto e
ay:
	aE = aD
	goto az
as:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	ab = b6
	goto at
au:
	m.StepsLeft = b - 1
	Fn5109(m, g, ab)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b8 = m.G1
	if b8 == aF {
		aG = ab
		aH = K
		aI = L
		aJ = aF
		goto f
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	O = Y
	goto u
v:
	if O != 0 {
		V = e
		ak = u
		al = O
		am = z
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cm
	if e != 1 {
		goto aA
	}
	ac = 2
	B = z
aB:
	aL = base.B2i32(B == 0)
	if B == 0 {
		V = e
		ak = aL
		al = ac
		am = B
		goto d
	}
	ad = aL
	h = ac
	C = B
	goto w
aA:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ac = cn
	B = base.B2i32(e == 2)
	goto aB
x:
	aM = 0
	cp = m.G1
	if cp == 2 {
		goto aC
	}
	i = h
aD:
	cw = m.G1
	if cw == 2 {
		goto aE
	}
	aN = aM
aF:
	cD = m.G1
	if cD != 0 {
		goto aG
	}
	aO = base.B2i32(i == 0)
aH:
	cE = m.G1
	if cE == 0 {
		goto aI
	}
aJ:
	cG = m.G1
	aP = 0
	if base.B2i32(cG == aP)|base.B2i32(aN == aP) != 0 {
		goto aK
	}
	aQ = i
aL:
	aR = aQ
aM:
	cJ = m.G1
	if cJ == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = 1
	cU = m.G1
	if cU == aU {
		n = e
		o = ad
		p = c
		q = h
		r = C
		s = aU
		goto a
	}
	k = aT
	goto y
aC:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	i = cv
	goto aD
aO:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + aS
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = i
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aS
	aT = 0
	goto g
aE:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aN = cC
	goto aF
aG:
	aO = aM
	goto aH
aI:
	if aO != 0 {
		goto h
	}
	if i&3 != 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if cF&31 == 8 {
		aR = i
		goto aM
	}
h:
	goto aJ
aK:
	m.StepsLeft = b - 1
	cH = Fn7657(m, i, 8, 25247638, 3409)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aO
	}
	aQ = cH
	goto aL
aN:
	aT = aR
	goto g
z:
	P = ad
	goto A
B:
	if P != 0 {
		a1 = k
		a2 = P
		a3 = C
		goto M
	}
	cX = *(*int32)(unsafe.Add(a, _consts[18]))
	D = cX
	goto C
D:
	aV = cY
	goto E
F:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 2) != 0 {
		goto aP
	}
	ae = D
aQ:
	c2 = m.G1
	if c2 == 0 {
		goto aR
	}
aS:
	af = ae
	goto G
aP:
	m.StepsLeft = b - 1
	c0 = Fn9980(m, 25214643, 12)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		n = k
		o = D
		p = c
		q = h
		r = C
		s = 2
		goto a
	}
	ae = c0
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, _consts[18])) = ae
	goto aS
H:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	Q = d + 4
	E = d + 8
	goto I
J:
	aW = 1
	m.StepsLeft = b - 1
	c5 = Fn4484(m, k, Q, 0, aW, E)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == aW {
		n = k
		o = Q
		p = c
		q = h
		r = E
		s = 3
		goto a
	}
	aX = c5
	goto K
L:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = base.B2i32(aY != 10)
	a0 = aZ & base.B2i32(aY&-3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(a0)
	a4 = a0
	ag = aZ
	R = E
	goto P
N:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(c9)
	goto O
Q:
	S = a4
	goto R
S:
	ah = 0
	dc = m.G1
	if dc == 2 {
		goto aT
	}
	T = S
	a6 = ah
aU:
	dj = m.G1
	if dj == 2 {
		goto aV
	}
	a7 = ah
aW:
	dq = m.G1
	if dq == 0 {
		goto aX
	}
	l = a6
	a9 = ah
aY:
	dr = m.G1
	if dr == 0 {
		goto aZ
	}
a0:
	dt = m.G1
	ba = 0
	if base.B2i32(dt == ba)|base.B2i32(a7 == ba) != 0 {
		goto a1
	}
	ai = l
a2:
	dw = m.G1
	if dw == 0 {
		goto a3
	}
a4:
	bb = ai
a5:
	dx = m.G1
	if dx == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		n = S
		o = ag
		p = c
		q = h
		r = R
		s = 4
		goto a
	}
	be = bd
	goto T
aT:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 8
	dg = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(a5)))
	di = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	T = dh
	a6 = di
	goto aU
a7:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = T
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = l
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 8
	bd = 0
	goto i
aV:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a7 = dp
	goto aW
aX:
	a8 = *(*int32)(unsafe.Add(a, uint32(T)))
	l = a8
	a9 = base.B2i32(a8 == 0)
	goto aY
aZ:
	if a9 != 0 {
		goto j
	}
	if l&3 != 0 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	if ds&31 == 5 {
		bb = l
		goto a5
	}
j:
	goto a0
a1:
	m.StepsLeft = b - 1
	du = Fn7654(m, l, 5, 25250711, 3377)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto a7
	}
	ai = du
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(T))) = ai
	goto a4
a6:
	bd = bb
	goto i
U:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	F = aj
	U = base.B2i32(aj == 0)
	goto V
W:
	if U != 0 {
		goto b
	}
	if F&3 != 0 {
		goto b
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5638(m, y, F)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		n = F
		o = U
		p = c
		q = h
		r = R
		s = 5
		goto a
	}
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dN & -2
	m.G0 = d + 16
	m.StepsLeft = b
	return y
aa:
	bf = 2
	dP = m.G1
	if dP == bf {
		goto a8
	}
	W = V
	ao = 1
	ap = bf
a9:
	dX = m.G1
	if dX == 2 {
		goto ba
	}
	aq = 0
bb:
	d4 = m.G1
	bg = 0
	if base.B2i32(d4 == bg)|base.B2i32(aq == bg) != 0 {
		goto bc
	}
	ar = W
bd:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(aq == 1) != 0 {
		goto be
	}
bf:
	d9 = m.G1
	if d9 == 0 {
		goto bg
	}
bh:
	ej = m.G1
	if ej == 1 {
		n = V
		o = ak
		p = c
		q = al
		r = am
		s = 6
		goto a
	}
	goto ab
a8:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 12
	dT = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(an)))
	dV = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(an)+8))
	W = dU
	ao = dV
	ap = dW
	goto a9
k:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = bj
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bi
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ap
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 12
	goto bh
ba:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aq = d3
	goto bb
bc:
	m.StepsLeft = b - 1
	d5 = Fn10834(m, W, ao, ap)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bi = W
		bj = 0
		goto k
	}
	ar = d5
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5242(m, ar)
	a = m.M
	b = m.StepsLeft
	bh = 1
	d8 = m.G1
	if d8 == bh {
		bi = ar
		bj = bh
		goto k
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
func Fn1625(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bz, bA, bB, bC, bD, f, bE, bF, bG, bH, bI, bJ, bK, bL, d int32
	var c, aP, aQ, aR, D, s, n, bM, bN, bO, bP, bQ, bR, bS, t, bT int32
	var bU, aS, bV, ai, u, o, bW, aj, bX, bY, aT, aU, aV, aW, v, bZ int32
	var ak, b0, b1, aX, E, b2, al, aY, b3, b4, am, aZ, b5, b6, an, a0 int32
	var b7, b8, a1, F, b9, ao, ap, w, a2, ca, cb, cc, cd, a3, G, e int32
	var p, j, ce, a4, a5, cf, cg, ch, ci, cj, a6, ck, cl, H, a7, cm int32
	var aq, cn, co, cp, cq, cr, cs, ct, cu, a8, cv, cw, ar, cx, a9, cy int32
	var cz, as, cA, cB, cC, cD, cE, cF, ba, cG, cH, cI, bb, cJ, x, cK int32
	var I, cL, J, K, L, cM, bc, cN, cO, cP, cQ, cR, y, cS, cT, cU int32
	var cV, cW, at, au, av, N, bd, cX, cY, cZ, c0, c1, c2, c3, be, c4 int32
	var c5, aw, c6, z, g, c7, ax, ay, c8, bf, c9, da, bg, db, O, q int32
	var dc, bh, bi, az, bj, bk, dd, de, df, bl, k, dg, dh, di, dj, dk int32
	var dl, dm, A, dn, do, dp, bm, bn, dq, P, dr, bo, aA, aB, aC, ds int32
	var dt, Q, du, dv, dw, dx, dy, dz, R, dA, dB, dC, dD, S, aD, aE int32
	var T, dE, dF, dG, dH, dI, dJ, dK, U, dL, dM, bp, dN, bq, dO, dP int32
	var V, dQ, dR, br, dS, aF, dT, dU, dV, aG, aH, dW, dX, dY, dZ, d0 int32
	var d1, W, d2, d3, d4, d5, d6, r, l, aI, aJ, aK, aL, aM, d7, X int32
	var d8, d9, ea, eb, bs, B, ec, aN, ed, bt, bu, bv, Y, C, aO, ee int32
	var ef, bw, eg, eh, bx, by, Z, ei, aa, ab, ac, ad, ae, af, ag, ah int32
	var ej, ek, el, em, en, eo, h, ep, eq, er int32
	i = 0
	bz = m.G1
	if bz == 2 {
		goto p
	}
	d = l0
	c = l1
	aP = i
	aQ = i
	aR = i
	D = i
	s = i
	n = i
q:
	bM = m.G1
	if bM == 2 {
		goto r
	}
	t = i
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	ai = aP
	u = aQ
	o = aR
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	aj = ai
w:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	G = c
	e = aj
	p = u
	j = D
y:
	ce = m.G1
	a4 = 0
	if base.B2i32(ce == a4)|base.B2i32(t == a4) != 0 {
		goto z
	}
	x = s
A:
	cK = m.G1
	if cK != 0 {
		goto B
	}
	I = base.B2i32(p&-3 == 0)
C:
	cL = m.G1
	if cL == 0 {
		goto D
	}
	J = I
	K = p
	L = n
E:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(t == 1) != 0 {
		goto F
	}
	P = J
G:
	dr = m.G1
	bo = 0
	if base.B2i32(dr == bo)&base.B2i32(bo < P) != 0 {
		Y = d
		C = P
		aO = e
		goto f
	}
	aA = P
	aB = K
	aC = L
H:
	ds = m.G1
	if ds == 0 {
		goto I
	}
	Q = d
J:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(t == 2) != 0 {
		goto K
	}
L:
	d6 = m.G1
	if d6 == 0 {
		goto M
	}
	r = Q
	l = aA
	aI = e
	aJ = aB
	aK = j
	aL = x
	aM = aC
g:
	d7 = m.G1
	if d7 != 0 {
		goto N
	}
	X = base.B2i32(l&1 == 0)
O:
	d8 = m.G1
	if X|d8 != 0 {
		goto P
	}
	B = l >> 1
Q:
	ec = m.G1
	if ec == 0 {
		goto R
	}
	bu = B
	bv = X
S:
	Y = r
	C = bu
	aO = bv
f:
	ee = m.G1
	if ee == 0 {
		goto T
	}
	by = aO
U:
	Z = by
c:
	ei = m.G1
	if ei == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 32
	bD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bE
	c = bL
	aP = bF
	aQ = bG
	aR = bH
	D = bI
	s = bJ
	n = bK
	goto q
b:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ah
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ag
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 32
	m.StepsLeft = b
	return 0
r:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	t = bS
	goto s
t:
	bU = m.G0
	aS = bU - 16
	m.G0 = aS
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ai = -1
	u = base.B2i32(bV&1 == 0)
	o = aS
	goto u
v:
	if u != 0 {
		Z = ai
		goto c
	}
	aj = base.B2i32(c == 0)
	goto w
x:
	if aj != 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = bY & 31
W:
	aW = aV - 5
	switch aW {
	case 0:
		w = c
	default:
		r = d
		l = c
		aI = aW
		aJ = u
		aK = D
		aL = s
		aM = n
		goto g
	case 15:
		goto X
	}
Y:
	a2 = w + 16
	ca = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if cc&32 != 0 {
		goto Z
	}
	a3 = a2
aa:
	G = w
	e = a3
	p = ca
	j = cb
	goto y
X:
	v = 0
	bZ = m.G0
	ak = bZ - 16
	if c == v {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0&31 != 20 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ap = b1
i:
	w = ap
	goto Y
h:
	aT = base.I32_rotl(c, int32(31))
	if uint32(aT) <= 5 {
		goto ab
	}
ac:
	aV = c&1 | 20
	goto W
ab:
	aU = int32(1) << (uint(aT) % 32) & 43
	if aU != 0 {
		r = d
		l = c
		aI = aU
		aJ = u
		aK = D
		aL = s
		aM = n
		goto g
	}
	goto ac
d:
	if 44799 < uint32(c) {
		goto ad
	}
	aX = 8
ae:
	E = int32(uint32(c) >> (uint(aX) % 32))
	if E == 0 {
		ao = v
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(b2) <= uint32(E) {
		ao = v
		goto j
	}
	al = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	aY = al + 20
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(al+16))))
	if b3&1 == 0 {
		goto af
	}
	am = aY
ag:
	aZ = int32(uint32(E) >> 9)
	b5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(b5) <= uint32(aZ) {
		F = v
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = *(*int32)(unsafe.Add(a, uint32(b6+aZ<<2)))
	if an == 0 {
		F = v
		goto k
	}
	a0 = an + 20
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(an+16))))
	if b7&1 == 0 {
		goto ah
	}
	a1 = a0
ai:
	F = a1 + E&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ak + 12
	if F == 0 {
		goto aj
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	ao = b9
j:
	ap = ao
	goto i
ad:
	aX = 12
	goto ae
af:
	b4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	am = b4
	goto ag
ah:
	b8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = b8
	goto ai
aj:
	ap = 0
	goto i
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cd
	goto aa
z:
	a5 = 0
	cf = m.G1
	if cf == 2 {
		goto ak
	}
	H = G
	a7 = a5
al:
	cm = m.G1
	if cm != 0 {
		goto am
	}
	aq = 0
an:
	cn = m.G1
	co = m.G1
	if co == 2 {
		goto ao
	}
	a8 = a5
ap:
	if base.B2i32(cn == 0)|base.B2i32(a8 == 0) != 0 {
		goto aq
	}
	ar = H
ar:
	cx = m.G1
	if cx == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cJ = m.G1
	if cJ == 1 {
		aa = d
		ab = G
		ac = e
		ad = p
		ae = j
		af = s
		ag = n
		ah = 0
		goto b
	}
	x = bb
	goto A
at:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = H
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = aq
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	bb = 0
	goto l
ak:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(a6)))
	cl = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	H = ck
	a7 = cl
	goto al
am:
	aq = a7
	goto an
ao:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	a8 = cu
	goto ap
aq:
	m.StepsLeft = b - 1
	cv = Fn4593(m, H)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto at
	}
	ar = cv
	goto ar
as:
	if ar < 0 {
		as = aq
		goto m
	}
	a9 = ar & 16777215
	cy = *(*int32)(unsafe.Add(a, _consts[21]))
	if cy <= a9 {
		as = 0
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a9<<4)+uint32(_consts[22])))
	as = cz
m:
	bb = as
	goto l
B:
	I = G
	goto C
D:
	if I != 0 {
		aA = I
		aB = p
		aC = n
		goto H
	}
	J = p + 20
	K = e + j
	L = d + 16
	goto E
F:
	bc = 0
	cN = m.G1
	if cN == 2 {
		goto au
	}
	at = J
	au = e
	av = K
	N = L
	bd = bc
av:
	cX = m.G1
	if cX == 2 {
		goto aw
	}
	be = bc
ax:
	c4 = m.G1
	if c4 == 0 {
		goto ay
	}
	z = at
	g = bd
az:
	c7 = m.G1
	if c7 == 0 {
		goto aA
	}
	ax = au
	ay = av
aB:
	c8 = m.G1
	bf = 0
	if base.B2i32(c8 == bf)|base.B2i32(be == bf) != 0 {
		goto aC
	}
	bg = z
aD:
	db = m.G1
	if db == 0 {
		goto aE
	}
	bl = bg
aF:
	k = bl
a:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bn = 1
	dq = m.G1
	if dq == bn {
		aa = d
		ab = J
		ac = e
		ad = K
		ae = j
		af = x
		ag = L
		ah = bn
		goto b
	}
	P = bm
	goto G
au:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 20
	cR = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	cT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	at = cS
	au = cW
	av = cT
	N = cU
	bd = cV
	goto av
aH:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = g
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
	bm = 0
	goto n
aw:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	be = c3
	goto ax
ay:
	c5 = m.G0
	aw = c5 - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(at+68)))
	z = c6
	g = aw
	goto az
aA:
	if z != 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = av
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = au
		ax = g + 8
		ay = g + 4
		goto aB
	}
	k = -217
	goto a
aC:
	m.StepsLeft = b - 1
	c9 = Fn9417(m, z, ax, ay)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aH
	}
	bg = c9
	goto aD
aE:
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if O == 0 {
		goto aI
	}
	q = *(*int32)(unsafe.Add(a, uint32(O+8)))
	switch q {
	case 0:
		k = -11
		goto a
	case 1:
		goto aJ
	default:
	}
	if q < 0 {
		goto aK
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O+20)))
	if N == 0 {
		goto o
	}
	bi = q + 1
	az = bh + q<<2 - 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = bi - 1
	if bj <= 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(az)))
	dd = *(*int32)(unsafe.Add(a, uint32(N+8)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+bk<<2)))
	if de == -1 {
		bi = bj
		az = az - 4
		goto aL
	}
	k = bk
	goto a
aI:
	k = -217
	goto a
aJ:
	dc = *(*int32)(unsafe.Add(a, uint32(O+16)))
	k = dc
	goto a
aK:
	k = q
	goto a
o:
	df = *(*int32)(unsafe.Add(a, uint32(bh+q<<2-4)))
	bl = df
	goto aF
aG:
	m.G0 = g + 16
	bm = k
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	dt = *(*int32)(unsafe.Add(a, _consts[23]))
	Q = dt
	goto J
K:
	dv = m.G1
	if dv == 2 {
		goto aM
	}
	S = x
	aD = Q
	aE = 25200641
	T = o
aN:
	dE = m.G1
	if dE == 2 {
		goto aO
	}
	U = 0
aP:
	dL = m.G1
	if dL == 0 {
		goto aQ
	}
aR:
	dN = m.G1
	bq = 0
	if base.B2i32(dN == bq)|base.B2i32(U == bq) != 0 {
		goto aS
	}
	V = S
aT:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(U == 1) != 0 {
		goto aU
	}
	aF = V
aV:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(U == 2) != 0 {
		goto aW
	}
aX:
	dV = m.G1
	if dV == 0 {
		goto aY
	}
aZ:
	d5 = m.G1
	if d5 == 1 {
		aa = Q
		ab = aA
		ac = e
		ad = aB
		ae = j
		af = x
		ag = aC
		ah = 2
		goto b
	}
	goto L
aM:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 16
	dz = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(R)))
	dB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = dA
	aD = dB
	aE = dC
	T = dD
	goto aN
e:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aH
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = T
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	goto aZ
aO:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	U = dK
	goto aP
aQ:
	dM = m.G0
	bp = dM - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = T
	goto aR
aS:
	m.StepsLeft = b - 1
	dO = Fn9390(m, S, aE, T)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		aG = S
		aH = 0
		goto e
	}
	V = dO
	goto aT
aU:
	m.StepsLeft = b - 1
	dR = Fn5072(m, aD, V)
	a = m.M
	b = m.StepsLeft
	br = 1
	dS = m.G1
	if dS == br {
		aG = V
		aH = br
		goto e
	}
	aF = dR
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5242(m, aF)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		aG = aF
		aH = 2
		goto e
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	X = aI
	goto O
P:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(t == 3) != 0 {
		goto a0
	}
	bs = l
a1:
	B = bs
	goto Q
a0:
	m.StepsLeft = b - 1
	ea = Fn7439(m, l)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		aa = r
		ab = l
		ac = X
		ad = aJ
		ae = aK
		af = aL
		ag = aM
		ah = 3
		goto b
	}
	bs = ea
	goto a1
R:
	aN = -1
	if 0 <= B {
		Y = r
		C = B
		aO = aN
		goto f
	}
	ed = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bt = ed + B
	if bt < 0 {
		Z = aN
		goto c
	}
	bu = bt
	bv = aN
	goto S
T:
	ef = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if ef <= C {
		Z = -1
		goto c
	}
	bw = -1
	eg = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+C<<2)))
	if eh == bw {
		goto a2
	}
	bx = C
a3:
	by = bx
	goto U
a2:
	bx = bw
	goto a3
V:
	m.G0 = o + 16
	m.StepsLeft = b
	return Z
}
func Fn1783(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, ao, ap, aq, ar, as, g, at, au, av, aw, ax, ay, b, R, S int32
	var T, U, V, az, aA, aB, aC, aD, aE, aF, h, aG, L, d, aH, aI int32
	var W, j, aJ, u, X, N, v, w, O, k, aK, aL, x, aM, Y, aN int32
	var aO, aP, aQ, Z, aa, y, l, aR, ab, z, A, aS, aT, B, aU, ac int32
	var aV, aW, aX, aY, ad, ae, C, n, aZ, af, D, E, a0, a1, F, a2 int32
	var a3, a4, a5, a6, ag, ah, G, o, a7, ai, H, I, a8, a9, J, ba int32
	var bb, bc, bd, be, aj, ak, P, Q, bf, bg, K, bh, bi, bj, al, am int32
	var an, e, bk, p, q, r, s, t, bl, bm, bn, bo, bp, bq, i, br int32
	var bs, bt int32
	f = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	b = l0
	R = f
	S = f
	T = f
	U = f
	V = f
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	h = f
g:
	aG = m.G1
	if aG == 0 {
		goto h
	}
	L = R
	d = S
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	N = L
	v = d
	w = T
	O = U
	k = V
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	x = N
m:
	aM = m.G1
	Y = 0
	if base.B2i32(aM == Y)|base.B2i32(h == Y) != 0 {
		goto n
	}
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	Z = x
	aa = k
q:
	y = Z
	l = aa
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	z = v
	A = w
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	B = y
v:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	ad = B
	ae = l
z:
	C = ad
	n = ae
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	D = z
	E = A
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	F = C
E:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	ag = F
	ah = n
I:
	G = ag
	o = ah
J:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
	H = D
	I = E
L:
	a8 = m.G1
	if a8 == 0 {
		goto M
	}
	J = G
N:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
P:
	bc = m.G1
	if bc == 0 {
		goto Q
	}
	aj = J
	ak = o
R:
	P = aj
	Q = ak
S:
	bf = m.G1
	if bf == 0 {
		goto T
	}
	K = H
U:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
W:
	bj = m.G1
	if bj == 0 {
		goto X
	}
	an = K
Y:
	e = an
a:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b = at
	R = au
	S = av
	T = aw
	U = ay
	V = ax
	goto e
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = t
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = O
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 24
	m.StepsLeft = c
	return 0
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = aF
	goto g
h:
	L = base.B2i32(b == 0)
	d = -2
	goto i
j:
	if L != 0 {
		e = d
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aI == 0 {
		e = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if W == 0 {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j == 0 {
		e = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aJ != b {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch u - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		e = d
		goto a
	default:
	}
	if u == 666 {
		goto c
	}
	if u != 42 {
		e = d
		goto a
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = j
	v = X
	w = base.B2i32(X == 0)
	O = u
	k = W
	goto k
l:
	if w != 0 {
		y = N
		l = k
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	x = aL
	goto m
n:
	m.StepsLeft = c - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, x, v)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		p = x
		q = v
		r = w
		s = k
		t = 0
		goto b
	}
	goto o
p:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = aQ
	aa = aP
	goto q
s:
	ab = *(*int32)(unsafe.Add(a, uint32(y)+68))
	z = ab
	A = base.B2i32(ab == 0)
	goto t
u:
	if A != 0 {
		C = y
		n = l
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = aT
	goto v
w:
	m.StepsLeft = c - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, B, z)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aV = m.G1
	if aV == ac {
		p = B
		q = z
		r = A
		s = l
		t = ac
		goto b
	}
	goto x
y:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ad = aY
	ae = aX
	goto z
B:
	af = *(*int32)(unsafe.Add(a, uint32(C)+64))
	D = af
	E = base.B2i32(af == 0)
	goto C
D:
	if E != 0 {
		G = C
		o = n
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F = a1
	goto E
F:
	m.StepsLeft = c - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, F, D)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		p = F
		q = D
		r = E
		s = n
		t = 2
		goto b
	}
	goto G
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ag = a6
	ah = a5
	goto I
K:
	ai = *(*int32)(unsafe.Add(a, uint32(G)+56))
	H = ai
	I = base.B2i32(ai == 0)
	goto L
M:
	if I != 0 {
		P = G
		Q = o
		goto S
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	J = a9
	goto N
O:
	m.StepsLeft = c - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, J, H)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		p = J
		q = H
		r = I
		s = o
		t = 3
		goto b
	}
	goto P
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	be = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = be
	ak = bd
	goto R
T:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = bg
	goto U
V:
	m.StepsLeft = c - 1
	m.T0[Q].(func(*base.Module, int32, int32))(m, K, P)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		p = P
		q = K
		r = I
		s = Q
		t = 4
		goto b
	}
	goto W
X:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	if O == 113 {
		goto aa
	}
	am = al
ab:
	an = am
	goto Y
aa:
	am = -3
	goto ab
Z:
	m.StepsLeft = c
	return e
}
func Fn1859(m *base.Module, l0 int32, l1 int32) int32 {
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
	if K == 27709624 {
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
	Fn5108(m, w, 27709624)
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
	bm = Fn7654(m, h, 5, 25250711, 3377)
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
	Fn1928(m, d, z, y)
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
	Fn1929(m, d, A)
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
	Fn1928(m, d, R, Q)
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
	Fn5109(m, c, 25238270)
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
	bW = *(*int32)(unsafe.Add(a, _consts[24]))
	Z = bW
	goto S
T:
	m.StepsLeft = b - 1
	Fn5068(m, Z, 25169620, 0)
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
func Fn1888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cn, co, cp, cq, cr, n, cs, ct, cu, cv, cw, cx, h, o, H int32
	var bb, ao, ap, cy, cz, cA, cB, cC, cD, cE, g, cF, cG, bc, d, cH int32
	var bd, I, cI, cJ, cK, cL, cM, aq, cN, cO, cP, f, v, be, cQ, cR int32
	var cS, cT, cU, cV, cW, w, cX, p, cY, cZ, bf, bg, bh, q, r, c0 int32
	var ar, bi, c1, bj, c2, c3, c4, bk, c5, x, bl, y, z, c6, bm, c7 int32
	var c8, bn, as, at, c9, da, J, db, dc, dd, bo, bp, bq, de, df, au int32
	var dg, dh, di, K, L, N, O, dj, dk, dl, dm, dn, do, av, dp, dq int32
	var dr, br, ds, c, dt, du, bs, bt, dv, bu, bv, P, dw, aw, bw, bx int32
	var dx, by, ax, bz, dy, dz, dA, bA, Q, ay, az, R, dB, aA, dC, dD int32
	var dE, dF, dG, s, dH, dI, dJ, dK, dL, dM, aB, aC, aD, S, bB, bC int32
	var dN, dO, dP, dQ, dR, dS, dT, bD, dU, dV, aE, bE, aF, aG, dW, bF int32
	var dX, dY, bG, dZ, d0, d1, d2, d3, d4, d5, t, d6, d7, d8, bH, bI int32
	var d9, bJ, ea, aH, bK, aI, aJ, eb, T, ec, ed, ee, ef, eg, U, eh int32
	var ei, ej, ek, e, bL, bM, bN, el, em, en, eo, ep, eq, er, A, es int32
	var et, bO, bP, aK, aL, B, eu, aM, bQ, ev, aN, aO, ew, bR, ex, ey int32
	var aP, ez, eA, eB, V, W, eC, aQ, eD, eE, bS, eF, eG, eH, eI, X int32
	var Y, eJ, eK, eL, aR, eM, eN, eO, aS, aT, eP, bT, eQ, eR, eS, Z int32
	var aa, ab, ac, eT, eU, eV, eW, eX, eY, ad, eZ, e0, e1, e2, e3, e4 int32
	var e5, ae, C, e6, aU, e7, e8, e9, fa, fb, af, fc, fd, fe, ff, aV int32
	var ag, bU, bV, fg, fh, fi, fj, fk, fl, fm, bW, fn, fo, aW, bX, aX int32
	var aY, fp, bY, bZ, fq, fr, b0, fs, ft, fu, fv, fw, fx, fy, ah, fz int32
	var fA, fB, b1, fC, aZ, fD, ai, fE, fF, fG, aj, ak, fH, b2, fI, fJ int32
	var b3, b4, b5, fK, D, al, fL, b6, fM, fN, fO, fP, fQ, a0, fR, fS int32
	var fT, am, a1, a2, fU, fV, fW, fX, fY, fZ, f0, a3, f1, b7, f2, f3 int32
	var a4, f4, b8, f5, f6, b9, ca, f7, f8, f9, ga, gb, gc, a5, gd, ge int32
	var gf, gg, gh, cb, a6, gi, gj, an, gk, gl, gm, a7, cc, gn, a8, gp int32
	var gq, gr, gs, gt, cd, gu, gv, E, ce, gw, gx, gy, gz, gA, gB, gC int32
	var a9, gD, gE, cf, F, cg, gF, gG, ch, gH, gI, gJ, gK, ba, gL, ci int32
	var gM, gN, cj, ck, gO, gP, gQ, gR, gS, gT, cl, gU, gV, gW, gX, gY int32
	var i, j, k, l, gZ, g0, g1, g2, g3, g4, u, g5, g6, g7 int32
	var cm int64
	_ = eQ
	G = 0
	cn = m.G1
	if cn == 2 {
		goto n
	}
	h = l0
	o = l1
	H = l2
	bb = G
	ao = G
	ap = G
o:
	cy = m.G1
	if cy == 2 {
		goto p
	}
	g = G
q:
	cF = m.G1
	if cF == 0 {
		goto r
	}
	d = bb
s:
	cH = m.G1
	bd = 0
	if base.B2i32(cH == bd)|base.B2i32(g == bd) != 0 {
		goto t
	}
	c = ao
u:
	dt = m.G1
	du = m.G1
	if du != 0 {
		goto v
	}
	bs = base.B2i32(h < 0)
w:
	if bs != 0 {
		goto x
	}
	bt = 1
y:
	if bt == 0 {
		D = h
		al = o
		goto f
	}
	dv = m.G1
	if dv == 0 {
		goto z
	}
	az = h
	R = o
A:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	bJ = az
C:
	ea = m.G1
	if ea == 0 {
		goto D
	}
	bK = bJ
E:
	aI = bK
	aJ = R
F:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
H:
	e3 = m.G1
	if e3 == 0 {
		goto I
	}
	ae = aI
	C = aJ
J:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	aZ = ae
L:
	fD = m.G1
	if fD != 0 {
		goto M
	}
	ai = base.B2i32(aZ == 0)
N:
	fE = m.G1
	if fE == 0 {
		goto O
	}
	aj = ai
	ak = C
P:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	b3 = aj
R:
	b4 = b3
	b5 = ak
S:
	fK = m.G1
	if fK == 0 {
		goto T
	}
	D = b4
	al = b5
f:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
V:
	gh = m.G1
	if gh == 0 {
		goto W
	}
	cb = D
	a6 = al
X:
	gi = m.G1
	if gi == 0 {
		goto Y
	}
	an = cb
Z:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
ab:
	gm = m.G1
	if gm == 0 {
		goto ac
	}
	a7 = an
	cc = a6
ad:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(g == 7) != 0 {
		goto ae
	}
af:
	gY = m.G1
	if gY == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 24
	cr = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	ct = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = cs
	o = cx
	H = ct
	bb = cu
	ao = cv
	ap = cw
	goto o
a:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = l
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ap
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 24
	m.StepsLeft = b
	return 0
p:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	g = cE
	goto q
r:
	cG = m.G0
	bc = cG - 32
	m.G0 = bc
	d = bc
	goto s
t:
	I = 0
	cI = m.G1
	if cI == 2 {
		goto ah
	}
	f = H
	v = I
	be = I
ai:
	cQ = m.G1
	if cQ == 2 {
		goto aj
	}
	w = I
ak:
	cX = m.G1
	if cX != 0 {
		goto al
	}
	p = base.B2i32(f == 0)
am:
	cY = m.G1
	if cY == 0 {
		goto an
	}
	bh = I
	q = v
	r = p
ao:
	c0 = m.G1
	if c0 == 0 {
		goto ap
	}
aq:
	c1 = m.G1
	bj = 0
	if base.B2i32(c1 == bj)|base.B2i32(w == bj) != 0 {
		goto ar
	}
as:
	c3 = m.G1
	if c3 == 0 {
		goto at
	}
au:
	c4 = m.G1
	if c4 == 0 {
		goto av
	}
	y = q
	z = r
e:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(w == 1) != 0 {
		goto aw
	}
ax:
	c8 = m.G1
	if c8 == 0 {
		goto ay
	}
	bn = f
	as = y
	at = z
az:
	c9 = m.G1
	if c9 == 0 {
		goto aA
	}
	J = bn
aB:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(w == 2) != 0 {
		goto aC
	}
aD:
	dd = m.G1
	if dd == 0 {
		goto aE
	}
	bo = J
	bp = as
	bq = at
aF:
	de = m.G1
	if de == 0 {
		goto aG
	}
	au = bo
aH:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(w == 3) != 0 {
		goto aI
	}
aJ:
	di = m.G1
	if di == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		i = h
		j = o
		k = ao
		l = 0
		goto a
	}
	c = br
	goto u
ah:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(aq)))
	cO = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	f = cN
	v = cP
	be = cO
	goto ai
c:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = O
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(av))) = K
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = L
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	br = 0
	goto g
aj:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	w = cW
	goto ak
al:
	p = be
	goto am
an:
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
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cZ&31 != 12 {
		y = v
		z = p
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bg = bf & -2
	bh = bg
	q = bf
	r = bg
	goto ao
ap:
	ar = bh
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 27709712 {
		goto au
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	if bi != 0 {
		ar = bi
		goto aL
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5108(m, r, 27709712)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		K = f
		L = q
		N = r
		O = 0
		goto c
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	bk = f + 20
	if q&1 == 0 {
		goto aM
	}
	x = bk
aN:
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if bl&1 == 0 {
		bn = x
		as = q
		at = r
		goto az
	}
	if bl&64 != 0 {
		bo = x
		bp = q
		bq = r
		goto aF
	}
	br = x
	goto g
aM:
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	x = c5
	goto aN
aw:
	m.StepsLeft = b - 1
	Fn5109(m, f, 25269381)
	a = m.M
	b = m.StepsLeft
	bm = 1
	c7 = m.G1
	if c7 == bm {
		K = f
		L = y
		N = z
		O = bm
		goto c
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	da = *(*int32)(unsafe.Add(a, _consts[25]))
	J = da
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5068(m, J, 25238327, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		K = J
		L = as
		N = at
		O = 2
		goto c
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	df = *(*int32)(unsafe.Add(a, _consts[26]))
	au = df
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5068(m, au, 25191701, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		K = au
		L = bp
		N = bq
		O = 3
		goto c
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bs = ap
	goto w
x:
	bt = dt
	goto y
z:
	if h == 0 {
		goto aO
	}
	if h != 1 {
		D = h
		al = o
		goto f
	}
	bu = 2
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if bv == bu {
		aw = bu
		goto h
	}
	P = bv >> 1
	dw = base.B2i32(P == 0)
	if P == 0 {
		aI = P
		aJ = dw
		goto F
	}
	aw = P
h:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25404479
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx&16 == bw {
		goto aP
	}
	bA = bw
	Q = bx
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bA
	ay = Q & 64
	if ay != 0 {
		cb = ay
		a6 = Q
		goto X
	}
	az = ay
	R = Q
	goto A
aO:
	aw = 2
	goto h
aP:
	dx = m.G0
	by = 16
	ax = dx - by
	m.G0 = ax
	m.StepsLeft = b - 1
	bz = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bz
	dy = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	m.StepsLeft = b - 1
	dz = Fn10815(m, dy)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + by
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = base.B2i32(base.B2i32(dz != 0) != 0)
	Q = dA
	goto aQ
B:
	aA = 0
	dC = m.G1
	if dC == 2 {
		goto aR
	}
	aB = 1213
	aC = d
	aD = 1214
	S = d
	bB = aA
	bC = aA
aS:
	dN = m.G1
	if dN == 2 {
		goto aT
	}
	bD = aA
aU:
	dU = m.G1
	if dU == 0 {
		goto aV
	}
	aF = bB
	aG = bC
aW:
	dW = m.G1
	bF = 0
	if base.B2i32(dW == bF)|base.B2i32(bD == bF) != 0 {
		goto aX
	}
	bG = S
aY:
	dZ = m.G1
	if dZ == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bI = 1
	d9 = m.G1
	if d9 == bI {
		i = az
		j = R
		k = c
		l = bI
		goto a
	}
	bJ = bH
	goto C
aR:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 24
	dG = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(s)))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aB = dH
	aC = dI
	aD = dJ
	S = dK
	bB = dM
	bC = dL
	goto aS
a0:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aF
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 24
	bH = 0
	goto i
aT:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bD = dT
	goto aU
aV:
	dV = m.G0
	aE = dV - 16
	m.G0 = aE
	m.StepsLeft = b - 1
	bE = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bE
	aF = bE
	aG = aE
	goto aW
aX:
	m.StepsLeft = b - 1
	dX = Fn5285(m, aF, aB, aC, aD, S)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto a0
	}
	bG = dX
	goto aY
aZ:
	m.G0 = aG + 16
	bH = bG
	goto i
D:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aH != 0 {
		a7 = aH
		cc = R
		goto ad
	}
	bK = aH
	goto E
G:
	T = 0
	ec = m.G1
	if ec == 2 {
		goto a1
	}
	e = c
	bL = T
	bM = T
	bN = T
a2:
	el = m.G1
	if el == 2 {
		goto a3
	}
	A = T
a4:
	es = m.G1
	if es == 0 {
		goto a5
	}
	aK = bL
	aL = bM
	B = bN
a6:
	eu = m.G1
	if eu == 0 {
		goto a7
	}
	aN = aK
	aO = aL
a8:
	ew = m.G1
	bR = 0
	if base.B2i32(ew == bR)|base.B2i32(A == bR) != 0 {
		goto a9
	}
	aP = aN
ba:
	ez = m.G1
	if ez == 0 {
		goto bb
	}
	V = aP
	W = aO
bc:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(A == 1) != 0 {
		goto bd
	}
	bS = V
be:
	eF = m.G1
	if eF == 0 {
		goto bf
	}
	X = bS
	Y = W
bg:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(A == 2) != 0 {
		goto bh
	}
	aR = X
bi:
	eM = m.G1
	if eM == 0 {
		goto bj
	}
	aS = e
	aT = aR
bk:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(A == 3) != 0 {
		goto bl
	}
b:
	eS = m.G1
	if eS == 0 {
		goto bm
	}
j:
	e2 = m.G1
	if e2 == 1 {
		i = aI
		j = aJ
		k = c
		l = 2
		goto a
	}
	goto H
a1:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 16
	eg = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(U)))
	ei = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(U)+4))
	e = eh
	bL = ek
	bM = ei
	bN = ej
	goto a2
d:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = ac
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = B
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 16
	goto j
a3:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	A = er
	goto a4
a5:
	et = m.G0
	bO = et - 16
	m.G0 = bO
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = bP
	aL = base.B2i32(bP == 2)
	B = bO
	goto a6
a7:
	if aL != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	ev = base.B2i32(bQ <= aM)
	if bQ <= aM {
		goto b
	}
	aN = ev
	aO = aM
	goto a8
a9:
	m.StepsLeft = b - 1
	ex = Fn1918(m, e)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		Z = e
		aa = aN
		ab = aO
		ac = 0
		goto d
	}
	aP = ex
	goto ba
bb:
	eA = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	eB = *(*int32)(unsafe.Add(a, _consts[27]))
	V = eB
	W = eA
	goto bc
bd:
	aQ = 1
	m.StepsLeft = b - 1
	eD = Fn10868(m, W, V, aQ, B)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == aQ {
		Z = e
		aa = V
		ab = W
		ac = aQ
		goto d
	}
	bS = eD
	goto be
bf:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if eG&128 == 0 {
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, _consts[28]))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+80))
	X = eI
	Y = eH
	goto bg
bh:
	m.StepsLeft = b - 1
	eK = Fn11016(m, X, Y)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		Z = e
		aa = X
		ab = Y
		ac = 2
		goto d
	}
	aR = eK
	goto bi
bj:
	if aR == 0 {
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, _consts[28]))
	eO = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aS = eO
	aT = eN
	goto bk
bl:
	bT = 0
	m.StepsLeft = b - 1
	eQ = Fn10868(m, aS, aT, bT, bT)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		Z = aS
		aa = aT
		ab = Y
		ac = 3
		goto d
	}
	goto b
bm:
	m.G0 = B + 16
	goto j
I:
	e4 = *(*int32)(unsafe.Add(a, _consts[28]))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ae = e5
	C = e4
	goto J
K:
	aU = 0
	e7 = m.G1
	if e7 == 2 {
		goto bn
	}
	aV = ae
	ag = C
	bU = aU
	bV = aU
bo:
	fg = m.G1
	if fg == 2 {
		goto bp
	}
	bW = aU
bq:
	fn = m.G1
	if fn == 0 {
		goto br
	}
	aX = bU
	aY = bV
bs:
	fp = m.G1
	bY = 0
	if base.B2i32(fp == bY)|base.B2i32(bW == bY) != 0 {
		goto bt
	}
	b0 = ag
bu:
	fs = m.G1
	if fs == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fC = m.G1
	if fC == 1 {
		i = ae
		j = C
		k = c
		l = 3
		goto a
	}
	aZ = b1
	goto L
bn:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 16
	fb = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(af)))
	fd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aV = fc
	ag = fd
	bU = ff
	bV = fe
	goto bo
bw:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = bZ
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aV
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aX
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 16
	b1 = 0
	goto k
bp:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	bW = fm
	goto bq
br:
	fo = m.G0
	aW = fo - 16
	m.G0 = aW
	bX = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bX
	aX = bX
	aY = aW
	goto bs
bt:
	bZ = 0
	m.StepsLeft = b - 1
	fq = Fn10881(m, aX, aV, ag, bZ)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto bw
	}
	b0 = fq
	goto bu
bv:
	m.G0 = aY + 16
	b1 = b0
	goto k
M:
	ai = aZ
	goto N
O:
	if ai != 0 {
		b4 = ai
		b5 = C
		goto S
	}
	fF = *(*int32)(unsafe.Add(a, _consts[28]))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aj = fG
	ak = fF
	goto P
Q:
	b2 = 0
	m.StepsLeft = b - 1
	fI = Fn10868(m, aj, ak, b2, b2)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = aj
		j = ak
		k = c
		l = 4
		goto a
	}
	b3 = fI
	goto R
T:
	m.G0 = d + 32
	m.StepsLeft = b
	return H
U:
	b6 = 0
	fM = m.G1
	if fM == 2 {
		goto bx
	}
	am = D
	a1 = b6
	a2 = 1
by:
	fU = m.G1
	if fU == 2 {
		goto bz
	}
	a3 = b6
bA:
	f1 = m.G1
	b7 = 0
	if base.B2i32(f1 == b7)|base.B2i32(a3 == b7) != 0 {
		goto bB
	}
	a4 = am
bC:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(a3 == 1) != 0 {
		goto bD
	}
bE:
	f6 = m.G1
	if f6 == 0 {
		goto bF
	}
bG:
	gg = m.G1
	if gg == 1 {
		i = D
		j = al
		k = c
		l = 5
		goto a
	}
	goto V
bx:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 12
	fQ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(a0)))
	fS = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	am = fR
	a1 = fS
	a2 = fT
	goto by
l:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ca
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = b9
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a2
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 12
	goto bG
bz:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	a3 = f0
	goto bA
bB:
	m.StepsLeft = b - 1
	f2 = Fn10834(m, am, a1, a2)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		b9 = am
		ca = 0
		goto l
	}
	a4 = f2
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn5242(m, a4)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	f5 = m.G1
	if f5 == b8 {
		b9 = a4
		ca = b8
		goto l
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	gj = *(*int32)(unsafe.Add(a, _consts[26]))
	an = gj
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5068(m, an, 25191701, 0)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		i = an
		j = a6
		k = c
		l = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	a8 = 0
	gp = m.G1
	if gp == 2 {
		goto bH
	}
	E = a7
	ce = a8
bI:
	gw = m.G1
	if gw == 2 {
		goto bJ
	}
	a9 = a8
bK:
	gD = m.G1
	if gD == 0 {
		goto bL
	}
	F = ce
	cg = a8
bM:
	gF = m.G1
	if gF == 0 {
		goto bN
	}
bO:
	gG = m.G1
	ch = 0
	if base.B2i32(gG == ch)|base.B2i32(a9 == ch) != 0 {
		goto bP
	}
bQ:
	gI = m.G1
	if gI == 0 {
		goto bR
	}
bS:
	gJ = m.G1
	if gJ == 0 {
		goto bT
	}
	ba = F
bU:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(a9 == 1) != 0 {
		goto bV
	}
bW:
	gN = m.G1
	if gN == 0 {
		goto bX
	}
bY:
	gX = m.G1
	if gX == 1 {
		i = a7
		j = cc
		k = c
		l = 7
		goto a
	}
	goto af
bH:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 8
	gt = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(cd)))
	gv = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	E = gu
	ce = gv
	goto bI
m:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = ck
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = E
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = cj
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 8
	goto bY
bJ:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	a9 = gC
	goto bK
bL:
	gE = m.G0
	cf = gE - 16
	m.G0 = cf
	F = cf
	cg = base.B2i32(4294967287 < uint32(E-9))
	goto bM
bN:
	if cg != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn5098(m, 25295674, F)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		cj = F
		ck = 0
		goto m
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	m.StepsLeft = b - 1
	gK = Fn5252(m)
	a = m.M
	b = m.StepsLeft
	ba = gK
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn5277(m, ba, E)
	a = m.M
	b = m.StepsLeft
	ci = 1
	gM = m.G1
	if gM == ci {
		cj = ba
		ck = ci
		goto m
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a0, a1, a2, a3, a4, r, a5, a6, a7, a8, a9, ba, c, e, f int32
	var u, an, v, bb, bc, bd, be, bf, bg, bh, g, bi, s, bj, bk, ao int32
	var ap, Q, w, h, bl, D, R, S, bm, aq, bn, bo, ar, bp, as, bq int32
	var E, br, d, q, bs, bt, at, bu, bv, bw, bx, by, T, bz, bA, bB int32
	var F, U, V, bC, bD, bE, bF, bG, bH, bI, W, bJ, au, bK, bL, X int32
	var bM, av, bN, bO, aw, ax, bP, bQ, bR, bS, bT, bU, Y, bV, bW, bX int32
	var ay, bY, bZ, b0, G, az, aA, aB, aC, H, b1, b2, aD, Z, aE, b3 int32
	var b4, aF, aa, b5, aG, b6, b7, b8, b9, ca, cb, cc, aH, cd, ce, cf int32
	var cg, ch, ci, cj, aI, ck, cl, I, cm, aJ, aK, cn, co, aL, cp, cq int32
	var cr, cs, ct, cu, aM, cv, cw, cx, cy, cz, aN, cA, aO, i, aP, cB int32
	var J, cC, ab, ac, cD, cE, ad, cF, aQ, aR, aS, ae, cG, K, af, cH int32
	var L, N, cI, cJ, cK, x, y, z, A, B, cL, cM, cN, ag, ah, ai int32
	var aj, ak, cO, cP, cQ, cR, cS, cT, cU, cV, O, cW, cX, cY, cZ, c0 int32
	var c1, c2, al, c3, aT, c4, c5, P, c6, c7, aU, c8, aV, c9, aW, aX int32
	var da, db, dc, dd, de, aY, df, dg, dh, di, dj, aZ, dk, am, dl, dm int32
	var dn, j, k, l, n, o, p, do, dp, dq, dr, ds, dt, t, du, dv int32
	var dw int32
	C = 0
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	c = l0
	e = l1
	f = l2
	u = C
	an = C
	v = C
i:
	bb = m.G1
	if bb == 2 {
		goto j
	}
	g = C
k:
	bi = m.G1
	if bi != 0 {
		goto l
	}
	s = base.B2i32(f == 0)
m:
	bj = m.G1
	if bj == 0 {
		goto n
	}
	Q = u
	w = s
	h = v
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	S = Q
q:
	bm = m.G1
	aq = 0
	if base.B2i32(bm == aq)|base.B2i32(g == aq) != 0 {
		goto r
	}
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	ar = S
u:
	bp = m.G1
	if bp == 0 {
		goto v
	}
	d = ar
	q = w
w:
	bs = m.G1
	if bs == 0 {
		goto x
	}
y:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
A:
	bZ = m.G1
	if bZ == 0 {
		goto B
	}
C:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	aA = c
	aB = e
E:
	aC = aA
	H = aB
F:
	b1 = m.G1
	if b1 == 0 {
		goto G
	}
	aa = aC
H:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	aO = aa
J:
	i = aO
	aP = H
K:
	cB = m.G1
	if cB == 0 {
		goto L
	}
	J = aP
M:
	cC = m.G1
	if cC == 0 {
		goto N
	}
	ac = J
O:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
Q:
	ad = ac
c:
	cF = m.G1
	if cF != 0 {
		goto R
	}
	if i != 2 {
		goto S
	}
	aQ = 0
T:
	aR = aQ
U:
	aS = ad
	ae = aR
V:
	cG = m.G1
	if cG == 0 {
		goto W
	}
	L = ae
	N = aS
X:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 4) != 0 {
		goto Y
	}
Z:
	cK = m.G1
	if cK == 0 {
		goto aa
	}
	x = L
	y = N
	z = d
	A = q
	B = h
b:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 5) != 0 {
		goto ab
	}
ac:
	cN = m.G1
	if cN == 0 {
		goto ad
	}
	ag = x
	ah = y
	ai = z
	aj = A
	ak = B
ae:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
	am = ag
ag:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 7) != 0 {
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
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = a5
	e = ba
	f = a6
	u = a7
	an = a8
	v = a9
	goto i
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = p
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = o
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
	m.StepsLeft = b
	return 0
j:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	g = bh
	goto k
l:
	s = an
	goto m
n:
	if s != 0 {
		x = c
		y = e
		z = u
		A = s
		B = v
		goto b
	}
	if f&3 != 0 {
		x = c
		y = e
		z = u
		A = s
		B = v
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if bk&31 != 12 {
		x = c
		y = e
		z = u
		A = s
		B = v
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ap = ao & -2
	Q = ap
	w = ap
	h = ao
	goto o
p:
	D = Q
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 27710292 {
		ar = D
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if R != 0 {
		D = R
		goto ak
	}
	S = R
	goto q
r:
	m.StepsLeft = b - 1
	Fn5108(m, w, 27710292)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		j = c
		k = e
		l = S
		n = w
		o = h
		p = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	as = f + 20
	if h&1 == 0 {
		goto al
	}
	E = as
am:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if br == 0 {
		ag = c
		ah = e
		ai = E
		aj = w
		ak = h
		goto ae
	}
	d = E
	q = base.B2i32(c < 0)
	goto w
al:
	bq = *(*int32)(unsafe.Add(a, uint32(as)))
	E = bq
	goto am
x:
	if q != 0 {
		goto an
	}
	switch c {
	case 0:
		aC = c
		H = e
		goto F
	case 1:
		goto C
	default:
	}
an:
	goto y
z:
	at = 0
	bu = m.G1
	if bu == 2 {
		goto ao
	}
	F = c
	U = at
	V = 1
ap:
	bC = m.G1
	if bC == 2 {
		goto aq
	}
	W = at
ar:
	bJ = m.G1
	au = 0
	if base.B2i32(bJ == au)|base.B2i32(W == au) != 0 {
		goto as
	}
	X = F
at:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(W == 1) != 0 {
		goto au
	}
av:
	bO = m.G1
	if bO == 0 {
		goto aw
	}
ax:
	ay = 1
	bY = m.G1
	if bY == ay {
		j = c
		k = e
		l = d
		n = q
		o = h
		p = ay
		goto a
	}
	goto A
ao:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 12
	by = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	bA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	F = bz
	U = bA
	V = bB
	goto ap
d:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ax
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = V
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	goto ax
aq:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	W = bI
	goto ar
as:
	m.StepsLeft = b - 1
	bK = Fn10834(m, F, U, V)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		aw = F
		ax = 0
		goto d
	}
	X = bK
	goto at
au:
	m.StepsLeft = b - 1
	Fn5242(m, X)
	a = m.M
	b = m.StepsLeft
	av = 1
	bN = m.G1
	if bN == av {
		aw = X
		ax = av
		goto d
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	az = base.B2i32(G != 2)
	if G != 2 {
		i = G
		aP = az
		goto K
	}
	aA = G
	aB = az
	goto E
G:
	b2 = m.G0
	aD = 16
	Z = b2 - aD
	m.G0 = Z
	m.StepsLeft = b - 1
	aE = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aE
	b3 = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	b4 = Fn10815(m, b3)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + aD
	aF = base.B2i32(b4 != 0)
	if aF != 0 {
		aa = aF
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	aS = H
	ae = 0
	goto V
I:
	aG = 0
	b6 = m.G1
	if b6 == 2 {
		goto ay
	}
	aH = aG
az:
	cd = m.G1
	if cd == 2 {
		goto aA
	}
	aI = aG
aB:
	ck = m.G1
	if ck == 0 {
		goto aC
	}
	I = aH
aD:
	cm = m.G1
	aJ = 0
	if base.B2i32(cm == aJ)|base.B2i32(aI == aJ) != 0 {
		goto aE
	}
	aL = I
aF:
	cp = m.G1
	if cp == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cA = m.G1
	if cA == 1 {
		j = aa
		k = H
		l = d
		n = q
		o = h
		p = 2
		goto a
	}
	aO = aN
	goto J
ay:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aH = cc
	goto az
aH:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aK
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + aM
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = I
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + aM
	aN = 0
	goto e
aA:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aI = cj
	goto aB
aC:
	cl = *(*int32)(unsafe.Add(a, _consts[30]))
	I = cl
	goto aD
aE:
	aK = 0
	m.StepsLeft = b - 1
	cn = Fn8085(m, I, aK)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto aH
	}
	aL = cn
	goto aF
aG:
	aN = aL
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	J = base.B2i32(i == 0)
	goto M
N:
	if J != 0 {
		ad = J
		goto c
	}
	ab = i & 3
	if ab != 0 {
		ad = ab
		goto c
	}
	ac = ab
	goto O
P:
	m.StepsLeft = b - 1
	Fn5638(m, f, i)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		j = i
		k = ac
		l = d
		n = q
		o = h
		p = 3
		goto a
	}
	goto Q
R:
	aR = i
	goto U
S:
	aQ = 1401
	goto T
W:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(K)+524)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+480)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(K)+472)) = ae
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	L = af
	N = cH
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2150(m, N, L)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = L
		k = N
		l = d
		n = q
		o = h
		p = 4
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return f
ab:
	m.StepsLeft = b - 1
	Fn5109(m, f, 25263857)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		j = x
		k = y
		l = z
		n = A
		o = B
		p = 5
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cP = m.G1
	if cP == 2 {
		goto aI
	}
	O = 25229163
aJ:
	cW = m.G1
	if cW == 2 {
		goto aK
	}
	al = 0
aL:
	c3 = m.G1
	aT = 0
	if base.B2i32(c3 == aT)|base.B2i32(al == aT) != 0 {
		goto aM
	}
	P = O
aN:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(al == 1) != 0 {
		goto aO
	}
	aV = P
aP:
	c9 = m.G1
	if c9 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dk = m.G1
	if dk == 1 {
		j = ag
		k = ah
		l = ai
		n = aj
		o = ak
		p = 6
		goto a
	}
	am = aZ
	goto ag
aI:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	O = cV
	goto aJ
g:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aX
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + aY
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aW
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + aY
	aZ = 0
	goto f
aK:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	al = c2
	goto aL
aM:
	m.StepsLeft = b - 1
	c4 = Fn9533(m, O)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		aW = O
		aX = 0
		goto g
	}
	P = c4
	goto aN
aO:
	m.StepsLeft = b - 1
	c7 = Fn10600(m, P)
	a = m.M
	b = m.StepsLeft
	aU = 1
	c8 = m.G1
	if c8 == aU {
		aW = P
		aX = aU
		goto g
	}
	aV = c7
	goto aP
aQ:
	aZ = aV
	goto f
ah:
	m.StepsLeft = b - 1
	Fn5068(m, am, 25263745, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		j = am
		k = ah
		l = ai
		n = aj
		o = ak
		p = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2360(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, V, W, X, Y, Z, p, aa, ab, ac, ad, f, q, I, g, ae int32
	var af, ag, ah, ai, aj, ak, e, al, am, r, J, an, K, ao, ap, B int32
	var aq, s, ar, as, t, at, au, u, av, aw, L, ax, h, ay, az, aA int32
	var v, w, aB, aC, aD, d, aE, aF, aG, x, C, aH, aI, aJ, D, aK int32
	var aL, aM, E, aN, aO, aP, F, aQ, G, N, O, aR, aS, H, aT, aU int32
	var aV, P, y, aW, Q, z, aX, c, aY, aZ, i, j, k, l, a0, a1 int32
	var a2, a3, a4, a5, A, a6, a7, a8 int32
	var R, S, T, U, n int64
	_, _ = aL, aO
	o = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	f = l0
	q = o
	I = o
	g = o
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	e = o
h:
	al = m.G1
	am = m.G1
	if am != 0 {
		goto i
	}
	r = base.B2i32(f == 0)
j:
	if r != 0 {
		goto k
	}
	J = 1
l:
	if J != 0 {
		goto m
	}
	s = q
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	t = r
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	u = t
r:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	h = u
t:
	ay = m.G1
	if ay == 0 {
		goto u
	}
	v = s
	w = g
v:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	d = h
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	x = v
	C = w
z:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	D = C
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	G = x
	N = d
	O = D
D:
	aR = m.G1
	if aR == 0 {
		goto E
	}
	H = N
F:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	P = G
H:
	y = P
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	Q = y
K:
	z = Q
c:
	aX = m.G1
	if aX == 0 {
		goto L
	}
	c = z
d:
	aY = m.G1
	if aY == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = aa
	q = ad
	I = ab
	g = ac
	goto f
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	m.StepsLeft = b
	return 0
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	e = ak
	goto h
i:
	r = I
	goto j
k:
	J = al
	goto l
m:
	an = m.G1
	K = 0
	if base.B2i32(an == K)|base.B2i32(e == K) != 0 {
		goto N
	}
	B = q
O:
	aq = m.G1
	if aq == 0 {
		y = B
		goto I
	}
	s = B
	goto n
N:
	m.StepsLeft = b - 1
	ao = Fn2299(m, f, 40)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		i = q
		j = r
		k = g
		l = 0
		goto a
	}
	B = ao
	goto O
o:
	as = *(*int32)(unsafe.Add(a, _consts[31]))
	t = base.B2i32(as == 0)
	goto p
q:
	if t != 0 {
		G = s
		N = t
		O = g
		goto D
	}
	au = *(*int32)(unsafe.Add(a, _consts[32]))
	u = au
	goto r
s:
	m.StepsLeft = b - 1
	aw = m.T0[u].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	L = 1
	ax = m.G1
	if ax == L {
		i = s
		j = u
		k = g
		l = L
		goto a
	}
	h = aw
	goto t
u:
	az = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(az) <= 39 {
		goto P
	}
Q:
	R = *(*int64)(unsafe.Add(a, _consts[34]))
	if R <= 0 {
		goto b
	}
	S = base.I64_extend_i32_s(h)
	T = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if R-S <= T {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 0
b:
	aA = *(*int32)(unsafe.Add(a, _consts[37]))
	v = 0
	w = aA
	goto v
P:
	*(*int32)(unsafe.Add(a, _consts[33])) = 40
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[36])) = 1
	U = *(*int64)(unsafe.Add(a, _consts[38]))
	if U == 0 {
		goto b
	}
	if T < U-S {
		goto b
	}
	z = 0
	goto c
w:
	m.StepsLeft = b - 1
	aC = m.T0[w].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		i = v
		j = h
		k = w
		l = 2
		goto a
	}
	d = aC
	goto x
y:
	aF = base.B2i32(d == 0)
	if d == 0 {
		z = v
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, _consts[39]))
	x = aG
	C = aF
	goto z
A:
	m.StepsLeft = b - 1
	aI = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		i = x
		j = d
		k = C
		l = 3
		goto a
	}
	D = aI
	goto B
C:
	aL = 28484600
	aM = *(*int32)(unsafe.Add(a, _consts[35]))
	E = D + aM
	*(*int32)(unsafe.Add(a, _consts[35])) = E
	aN = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(aN) < uint32(E) {
		goto S
	}
T:
	aO = 28484636
	aP = *(*int32)(unsafe.Add(a, _consts[41]))
	F = aP + 1
	*(*int32)(unsafe.Add(a, _consts[41])) = F
	aQ = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(aQ) < uint32(F) {
		goto U
	}
V:
	c = d
	goto d
S:
	*(*int32)(unsafe.Add(a, _consts[40])) = E
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[42])) = F
	goto V
E:
	aS = *(*int32)(unsafe.Add(a, _consts[37]))
	H = aS
	goto F
G:
	m.StepsLeft = b - 1
	aU = m.T0[H].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		i = G
		j = H
		k = O
		l = 4
		goto a
	}
	P = aU
	goto H
J:
	if y != 0 {
		c = y
		goto d
	}
	Q = 0
	goto K
L:
	m.StepsLeft = b
	return z
M:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aZ)
	m.StepsLeft = b
	return c
}
func Fn2363(m *base.Module, l0 int32) int32 {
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
	aJ = Fn2511(m, p, F, b, i, F, 542)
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
	Fn2343(m, t, 25167726, 0)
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
	a1 = Fn2367(m, w, x, ac, ac)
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
	Fn2343(m, L, 25167726, 0)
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
func Fn2372(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aM, aN, aO, aP, aQ, j, aR, aS, aT, aU, aV, c, p, Y, C int32
	var Z, aW, aX, aY, aZ, a0, a1, a2, q, a3, g, a4, D, aa, r, E int32
	var ab, s, a5, a6, a7, ac, F, t, ad, ae, a8, af, a9, ag, u, G int32
	var ah, H, I, ai, aj, h, ak, ba, bb, al, v, k, w, am, an, ao int32
	var J, x, K, L, ap, bc, aq, ar, l, y, as, z, at, bd, be, au int32
	var e, N, bf, bg, bh, av, aw, bi, ax, bj, bk, bl, bm, bn, bo, i int32
	var bp, ay, A, bq, az, aA, aB, aC, O, P, br, aD, Q, bs, aE, bt int32
	var aF, R, B, bu, n, aG, bv, bw, f, bx, aH, by, bz, aI, aJ, S int32
	var bA, bB, bC, aK, aL, bD, bE, T, U, V, W, X, bF, bG, bH, bI int32
	var bJ, bK, o, bL, bM, bN int32
	d = 0
	aM = m.G1
	if aM == 2 {
		goto e
	}
	c = l0
	p = d
	Y = d
	C = d
	Z = d
f:
	aW = m.G1
	if aW == 2 {
		goto g
	}
	q = d
h:
	a3 = m.G1
	if a3 == 0 {
		goto i
	}
	J = p
	x = Y
	K = C
	L = Z
	ap = d
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	aq = J
	ar = x
l:
	l = aq
	y = ar
	as = K
	z = L
	at = ap
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = m.G1
	if bd == 0 {
		goto n
	}
	e = as
	N = at
o:
	bf = m.G1
	bg = m.G1
	if bg != 0 {
		goto p
	}
	if N != 0 {
		i = z
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	av = bh
q:
	if av != 0 {
		goto r
	}
	aw = 1
s:
	if aw != 0 {
		goto t
	}
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
w:
	i = z
c:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	az = l
	aA = y
y:
	aB = az
	aC = aA
	O = e
	P = i
z:
	br = m.G1
	if br == 0 {
		goto A
	}
	R = aB
	B = aC
B:
	bu = m.G1
	if bu == 0 {
		goto C
	}
D:
	n = R
	aG = B
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = m.G1
	if bv == 0 {
		goto F
	}
	f = aG
G:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(q == 1) != 0 {
		goto H
	}
I:
	bz = m.G1
	if bz == 0 {
		goto J
	}
	aI = n
K:
	aJ = aI
	S = f
L:
	bA = m.G1
	bB = m.G1
	if bB != 0 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aK = bC
N:
	if aK != 0 {
		goto O
	}
	aL = 1
P:
	if aL != 0 {
		goto Q
	}
R:
	m.StepsLeft = b
	return
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = aR
	p = aV
	Y = aU
	C = aS
	Z = aT
	goto f
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = X
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = W
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	m.StepsLeft = b
	return
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	q = a2
	goto h
i:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if a4 == 0 {
		goto S
	}
	am = p
	an = C
	ao = d
T:
	J = am
	x = base.B2i32(g <= 0)
	K = an
	L = g
	ap = ao
	goto j
S:
	D = 1
	if g <= 0 {
		v = p
		k = D
		w = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g != 1 {
		goto U
	}
	I = D
	ai = d
	aj = d
V:
	h = *(*int32)(unsafe.Add(a, uint32(aa+aj<<4)+4))
	if h == 0 {
		v = h
		k = I
		w = ai
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bb != 0 {
		goto W
	}
	al = I
X:
	v = h
	k = al
	w = ak
b:
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(k)
	am = v
	an = k
	ao = w
	goto T
U:
	r = aa + 20
	E = D
	ab = d
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if s != 0 {
		goto Z
	}
	F = E
aa:
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = 0
	ae = base.B2i32(t == ad)
	if ae == ad {
		goto ab
	}
	u = F
	G = ae
ac:
	ah = r + 32
	H = ab + 2
	if g&2147483646 != H {
		r = ah
		E = u
		ab = H
		goto Y
	}
	if g&1 == 0 {
		v = ah
		k = u
		w = G
		goto b
	}
	I = u
	ai = G
	aj = H
	goto V
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if a7 != 0 {
		goto ad
	}
	ac = E
ae:
	F = ac
	goto aa
ad:
	ac = 0
	goto ae
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = af
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if a9 != 0 {
		goto af
	}
	ag = F
ag:
	u = ag
	G = af
	goto ac
af:
	ag = 0
	goto ag
W:
	al = 0
	goto X
k:
	if x != 0 {
		aB = J
		aC = x
		O = K
		P = L
		goto z
	}
	aq = 12
	ar = 0
	goto l
n:
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(be+l)))
	e = au
	N = base.B2i32(au == 0)
	goto o
p:
	av = N
	goto q
r:
	aw = bf
	goto s
t:
	bi = m.G1
	ax = 0
	if base.B2i32(bi == ax)|base.B2i32(q == ax) != 0 {
		goto ah
	}
ai:
	bk = m.G1
	if bk == 0 {
		goto aj
	}
	goto u
ah:
	m.StepsLeft = b - 1
	Fn2382(m, e)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		T = l
		U = y
		V = e
		W = z
		X = 0
		goto a
	}
	goto ai
aj:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = bl
	goto c
v:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(e)+78)))
	bo = bn | 8
	*(*uint16)(unsafe.Add(a, uint32(e)+78)) = uint16(bo)
	goto w
x:
	ay = l + 16
	A = y + 1
	bq = base.B2i32(A < i)
	if A < i {
		l = ay
		y = A
		as = e
		z = i
		at = bq
		goto m
	}
	az = ay
	aA = A
	goto y
A:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD != 0 {
		goto ak
	}
al:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bt & -18
	aF = *(*int32)(unsafe.Add(a, uint32(c)+436))
	R = aF
	B = base.B2i32(aF == 0)
	goto B
ak:
	Q = aD
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+152)) = uint8(bs)
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aE != 0 {
		Q = aE
		goto am
	}
	goto al
C:
	if B != 0 {
		aJ = R
		S = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 0
	goto D
F:
	bw = *(*int32)(unsafe.Add(a, uint32(n)+24))
	f = bw
	goto G
H:
	m.StepsLeft = b - 1
	Fn2383(m, n)
	a = m.M
	b = m.StepsLeft
	aH = 1
	by = m.G1
	if by == aH {
		T = n
		U = f
		V = O
		W = P
		X = aH
		goto a
	}
	goto I
J:
	if f != 0 {
		n = f
		aG = f
		goto E
	}
	aI = f
	goto K
M:
	aK = S
	goto N
O:
	aL = bA
	goto P
Q:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(q == 2) != 0 {
		goto an
	}
d:
	goto R
an:
	m.StepsLeft = b - 1
	Fn2384(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		T = aJ
		U = S
		V = O
		W = P
		X = 2
		goto a
	}
	goto d
	goto d
}
func Fn2432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, aF, aG, aH, aI, aJ, o, aK, aL, aM, aN, aO, e, g, H, p int32
	var f, aP, aQ, aR, aS, aT, aU, aV, h, aW, aX, c, Y, aY, aZ, Z int32
	var a0, a1, I, a2, J, a3, a4, aa, a5, K, a6, a7, ab, B, a8, a9 int32
	var ba, ac, u, q, bb, bc, C, bd, ad, be, bf, ae, bg, D, bh, af int32
	var bi, bj, bk, bl, bm, ag, bn, bo, r, L, bp, bq, br, bs, bt, bu int32
	var bv, N, bw, bx, ah, by, v, ai, aj, bz, ak, bA, bB, bC, bD, bE int32
	var O, bF, al, bG, d, P, bH, bI, bJ, bK, am, bL, an, Q, bM, ao int32
	var bN, bO, ap, aq, w, bP, ar, as, at, au, bQ, bR, bS, bT, bU, bV int32
	var av, bW, bX, bY, bZ, b0, s, b1, b2, aw, E, x, y, b3, F, ax int32
	var ay, R, G, b4, b5, b6, az, b7, b8, aA, S, z, T, b9, U, ca int32
	var V, cb, aB, cc, cd, ce, W, aC, cf, aD, cg, ch, i, j, k, l int32
	var n, ci, cj, ck, cl, cm, cn, t, co, cp, cq int32
	var cr, aE, A int64
	_ = cg
	X = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	e = l0
	g = l1
	H = l2
	p = l3
	f = l4
	aE = 0
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	h = X
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	c = H
	A = aE
	Y = X
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
n:
	aZ = m.G1
	Z = 0
	if base.B2i32(aZ == Z)|base.B2i32(h == Z) != 0 {
		goto o
	}
	I = p
p:
	a2 = m.G1
	if a2 == 0 {
		u = g
		q = I
		goto d
	}
	J = I
q:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	K = J
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	B = K
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	ac = B
w:
	u = g
	q = ac
d:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	C = e
y:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	ae = C
A:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	D = ae
C:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 4) != 0 {
		goto D
	}
E:
	b0 = m.G1
	if b0 == 0 {
		goto F
	}
	s = D
G:
	b1 = m.G1
	if b1 == 0 {
		goto H
	}
	E = u
	x = q
	y = f
I:
	b3 = m.G1
	if b3 == 0 {
		goto J
	}
	R = E
	G = y
K:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	az = R
M:
	b7 = m.G1
	if b7 == 0 {
		goto N
	}
	aA = x
O:
	S = az
	z = aA
	T = G
e:
	b9 = m.G1
	if b9 != 0 {
		goto P
	}
	U = base.B2i32(z&18 == 0)
Q:
	ca = m.G1
	if ca == 0 {
		goto R
	}
	W = s
	aC = T
S:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 6) != 0 {
		goto T
	}
c:
	m.StepsLeft = b
	return
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 28
	aJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cr = *(*int64)(unsafe.Add(a, uint32(o)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aK
	g = aO
	H = aL
	p = aM
	f = aN
	aE = cr
	goto h
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = n
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = A
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 28
	m.StepsLeft = b
	return
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	h = aV
	goto j
k:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	c = aX
	A = base.I64_extend_i32_s(H)
	Y = p - 1
	goto l
m:
	switch Y {
	case 0:
	default:
		B = p
		goto u
	case 15:
		J = p
		goto q
	}
	goto n
o:
	m.StepsLeft = b - 1
	a0 = Fn2433(m, c, g, A, f)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		i = e
		j = g
		k = p
		l = f
		n = 0
		goto a
	}
	I = a0
	goto p
r:
	m.StepsLeft = b - 1
	a4 = Fn2433(m, c, g, A, f)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a5 = m.G1
	if a5 == aa {
		i = e
		j = g
		k = J
		l = f
		n = aa
		goto a
	}
	K = a4
	goto s
t:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	ab = a7 | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ab)
	u = ab
	q = K
	goto d
v:
	m.StepsLeft = b - 1
	a9 = Fn2347(m, c, g, A, B, f)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		i = e
		j = g
		k = B
		l = f
		n = 2
		goto a
	}
	ac = a9
	goto w
x:
	switch q {
	case 0:
		s = e
		goto G
	default:
		D = e
		goto C
	case 18:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 18
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	C = bc
	goto y
z:
	ad = 1
	m.StepsLeft = b - 1
	be = Fn2347(m, C, 25252780, -1, ad, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == ad {
		i = C
		j = u
		k = q
		l = f
		n = 3
		goto a
	}
	ae = be
	goto A
B:
	m.StepsLeft = b
	return
D:
	af = 0
	bi = m.G1
	if bi == 2 {
		goto U
	}
	r = D
	L = af
V:
	bp = m.G1
	if bp == 2 {
		goto W
	}
	N = af
X:
	bw = m.G1
	bx = m.G1
	if bx != 0 {
		goto Y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	v = ah
	ai = base.B2i32(by&144 == 0)
Z:
	if ai != 0 {
		goto aa
	}
	aj = 1
ab:
	if aj != 0 {
		goto ac
	}
ad:
	bD = m.G1
	if bD == 0 {
		goto ae
	}
af:
	O = v
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
	d = r
	P = O
ai:
	bH = m.G1
	if bH == 0 {
		goto aj
	}
	Q = P
ak:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(N == 1) != 0 {
		goto al
	}
am:
	bO = m.G1
	if bO == 0 {
		goto an
	}
b:
	bZ = m.G1
	if bZ == 1 {
		i = D
		j = u
		k = q
		l = f
		n = 4
		goto a
	}
	goto E
U:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(ag)))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	r = bn
	L = bo
	goto V
f:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = au
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(av))) = as
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	goto b
W:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	N = bv
	goto X
Y:
	v = L
	ai = L
	goto Z
aa:
	aj = bw
	goto ab
ac:
	bz = m.G1
	ak = 0
	if base.B2i32(bz == ak)|base.B2i32(N == ak) != 0 {
		goto ao
	}
ap:
	bB = m.G1
	if bB == 0 {
		goto aq
	}
	goto ad
ao:
	m.StepsLeft = b - 1
	Fn2348(m, v)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		as = r
		at = v
		au = 0
		goto f
	}
	goto ap
aq:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	O = bC
	goto ag
ae:
	bE = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(bE)
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 7
	al = *(*int32)(unsafe.Add(a, uint32(O)+20))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(al)+83)))
	d = al
	P = bG
	goto ai
aj:
	if P != 0 {
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if bI != 0 {
		goto b
	}
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < bK {
		goto ar
	}
as:
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(am)
	bL = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = bL + 1
	an = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if an == am {
		goto b
	}
	Q = an
	goto ak
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto as
al:
	m.StepsLeft = b - 1
	Fn2343(m, Q, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bN = m.G1
	if bN == ao {
		as = d
		at = Q
		au = ao
		goto f
	}
	goto am
an:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 7
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+164))
	if aq == 0 {
		goto b
	}
	w = aq
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 7
	bP = *(*int32)(unsafe.Add(a, uint32(w)+40))
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = bP + 1
	ar = *(*int32)(unsafe.Add(a, uint32(w)+164))
	if ar != 0 {
		w = ar
		goto at
	}
	goto b
F:
	m.StepsLeft = b
	return
H:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	E = aw & 2
	x = aw
	y = b2
	goto I
J:
	if E == 0 {
		goto au
	}
	F = y & 255
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ay = base.B2i32(F == ax)
	if F == ax {
		S = ay
		z = x
		T = F
		goto e
	}
	R = ay
	G = F
	goto K
au:
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(y)
	S = E
	z = x
	T = y
	goto e
L:
	m.StepsLeft = b - 1
	b5 = Fn2435(m, c, G)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		i = s
		j = R
		k = x
		l = G
		n = 5
		goto a
	}
	az = b5
	goto M
N:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aA = b8
	goto O
P:
	U = S
	goto Q
R:
	if U != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z&1024 != 0 {
		goto av
	}
	aB = V
aw:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+128))
	if aB <= cd {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 18
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	W = ce
	aC = V
	goto S
av:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = V + cb
	goto aw
T:
	aD = 1
	m.StepsLeft = b - 1
	cg = Fn2347(m, W, 25252780, -1, aD, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == aD {
		i = W
		j = U
		k = z
		l = aC
		n = 6
		goto a
	}
	goto c
	goto c
}
func Fn2446(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	O = base.B2i32(d == 27712932)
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
	Fn2432(m, c, 25404479, F, 16, F)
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
	Fn2295(m, d)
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
	Fn2432(m, c, o, n, X, -1)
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
	Fn2432(m, c, o, n, 16, 1445)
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
	Fn2348(m, v)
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
	Fn2343(m, K, 25167726, 0)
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
	bV = Fn2347(m, A, 25252780, -1, aq, 0)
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
	Fn2295(m, d)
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
	b3 = *(*int32)(unsafe.Add(a, _consts[31]))
	C = base.B2i32(b3 == 0)
	goto P
Q:
	if C != 0 {
		au = C
		goto W
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[39]))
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
	ca = 28484600
	cb = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = cb - Q
	cc = 28484636
	cd = *(*int32)(unsafe.Add(a, _consts[41]))
	as = cd - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = as
	at = as
	goto V
X:
	cf = *(*int32)(unsafe.Add(a, _consts[43]))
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
func Fn2471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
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
	aV = Fn2470(m, d, w)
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
	a1 = Fn2433(m, c, f, A, k)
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
	a6 = Fn2347(m, c, f, A, v, E)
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
	bb = Fn2433(m, c, f, A, G)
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
	bi = Fn2435(m, c, H)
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
	Fn2351(m, y, g)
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
	Fn2351(m, e, 7)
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
func Fn2725(m *base.Module, l0 int32, l1 int32) {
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
	ar = *(*int32)(unsafe.Add(a, _consts[44]))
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
	aC = *(*int32)(unsafe.Add(a, _consts[46]))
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
	aJ = *(*int32)(unsafe.Add(a, _consts[45]))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = aH
	B = aK
	C = aI
	D = aJ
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
func Fn2918(m *base.Module, l0 int32) int32 {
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
	aq = Fn2337(m, j)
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
	au = *(*int32)(unsafe.Add(a, _consts[31]))
	l = base.B2i32(au == 0)
	goto m
n:
	if l != 0 {
		N = l
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, _consts[39]))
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
	aB = 28484600
	aC = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = aC - y
	aD = 28484636
	aE = *(*int32)(unsafe.Add(a, _consts[41]))
	K = aE - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = K
	L = K
	goto s
u:
	aG = *(*int32)(unsafe.Add(a, _consts[43]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[31]))
	q = base.B2i32(aL == 0)
	goto C
D:
	if q != 0 {
		T = q
		goto J
	}
	aN = *(*int32)(unsafe.Add(a, _consts[39]))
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
	aS = 28484600
	aT = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = aT - z
	aU = 28484636
	aV = *(*int32)(unsafe.Add(a, _consts[41]))
	R = aV - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = R
	S = R
	goto I
K:
	aX = *(*int32)(unsafe.Add(a, _consts[43]))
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
	a1 = *(*int32)(unsafe.Add(a, _consts[31]))
	t = base.B2i32(a1 == U)
	goto Q
R:
	if t != 0 {
		X = t
		goto X
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[39]))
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
	a8 = 28484600
	a9 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = a9 - B
	ba = 28484636
	bb = *(*int32)(unsafe.Add(a, _consts[41]))
	V = bb - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = V
	W = V
	goto W
Y:
	bd = *(*int32)(unsafe.Add(a, _consts[43]))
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
func Fn3099(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ao = Fn2361(m, b, u, l)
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
	ax = Fn2538(m, e, c)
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
	Fn2274(m, b, c)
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
	aM = *(*int32)(unsafe.Add(a, _consts[31]))
	v = base.B2i32(aM == 0)
	goto H
I:
	if v != 0 {
		O = v
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, _consts[39]))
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
	aT = 28484600
	aU = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = aU - z
	aV = 28484636
	aW = *(*int32)(unsafe.Add(a, _consts[41]))
	L = aW - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = L
	N = L
	goto N
P:
	aY = *(*int32)(unsafe.Add(a, _consts[43]))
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
func Fn3173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK, aL, aM, H int32
	var z, L, Z, aa, ab, ac, ad, aN, aO, aP, aQ, aR, aS, aT, ae, aU int32
	var af, ag, N, r, A, aV, aW, aX, aY, aZ, ah, ai, s, g, aj, ak int32
	var al, a0, am, an, B, I, C, a1, a2, O, ao, a3, ap, c, P, D int32
	var t, a4, aq, h, u, ar, a5, as, i, a6, e, a7, v, at, Q, au int32
	var av, w, x, y, E, R, aw, ax, a8, a9, j, k, l, n, o, S int32
	var T, F, J, U, ba, ay, az, bb, bc, G, bd, V, W, K, X, Y int32
	var be, p, bf, bg, bh, bi, bj, bk, bl, f, bm, bn, bo int32
	q = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	H = l0
	z = l1
	L = l2
	Z = q
	aa = q
	ab = q
	ac = q
	ad = q
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	ae = q
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	N = Z
	r = aa
	A = ad
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	ah = z
	ai = N
l:
	s = ah
	g = ai
	aj = r
	ak = ab
	al = ac
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	B = aj
	I = ak
	C = al
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	S = s
	T = g
	F = B
	J = I
	U = C
q:
	ba = m.G1
	ay = 0
	if base.B2i32(ba == ay)|base.B2i32(ae == ay) != 0 {
		goto r
	}
	G = S
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	V = G
	W = T
	K = F
	X = J
	Y = U
d:
	be = m.G1
	if be == 0 {
		goto u
	}
	p = K
b:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 32
	aE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = aF
	z = aM
	L = aG
	Z = aH
	aa = aI
	ab = aJ
	ac = aK
	ad = aL
	goto f
w:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = az
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 32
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
	ae = aT
	goto h
i:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(z)+20))
	N = base.B2i32(ag == af)
	r = af
	A = ag
	goto j
k:
	if N != 0 {
		p = r
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if aW != 1 {
		p = r
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z)+7)))
	if aX&1 != 0 {
		p = r
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(H)+122)))
	if aY&1 != 0 {
		p = r
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ah = 0
	ai = aZ
	goto l
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s+g))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[47]))))
	B = am
	I = an
	C = base.B2i32(am != an)
	goto o
p:
	if C == 0 {
		goto x
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[48]))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[48]))))
	a3 = base.B2i32(O == ao)
	if O == ao {
		V = s
		W = g
		K = a3
		X = O
		Y = C
		goto d
	}
	E = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(E+g))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[49]))))
	ax = base.B2i32(R != aw)
	if ax == 0 {
		goto z
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[48]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[48]))))
	if a8 != a9 {
		goto A
	}
B:
	E = E + 1
	goto y
a:
	S = j
	T = k
	F = l
	J = n
	U = o
	goto q
C:
	ap = A + 8
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(ap)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 2 <= uint32(P-173) {
		goto E
	}
	ap = c + 12
	goto D
x:
	a2 = base.B2i32(B == 0)
	if B == 0 {
		goto C
	}
	V = s
	W = g
	K = a2
	X = I
	Y = C
	goto d
E:
	D = 2
	t = 1
	if P == 176 {
		goto F
	}
	aq = P
G:
	h = aq & 255
	u = h - 154
	switch u {
	case 0, 1, 2:
		w = c
		x = h
		y = u
		goto c
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		j = c
		k = h
		l = t
		n = D
		o = u
		goto a
	case 14:
		goto H
	default:
	}
	ar = base.B2i32(h == 118)
	if h == 118 {
		w = ar
		x = h
		y = u
		goto c
	}
	j = ar
	k = h
	l = t
	n = D
	o = u
	goto a
c:
	j = w
	k = x
	l = t
	n = 0
	o = y
	goto a
H:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	as = a5 & 32
	if as != 0 {
		j = c
		k = as
		l = t
		n = D
		o = u
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a6 = base.B2i32(i == 0)
	if i == 0 {
		j = c
		k = i
		l = t
		n = D
		o = a6
		goto a
	}
	e = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	a7 = base.B2i32(e < 0)
	if e < 0 {
		w = e
		x = i
		y = a7
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if v == 0 {
		w = e
		x = i
		y = v
		goto c
	}
	at = int32(*(*int16)(unsafe.Add(a, uint32(i)+34)))
	Q = base.B2i32(at <= e)
	if at <= e {
		w = e
		x = Q
		y = v
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v+e*12)+4)))
	av = base.B2i32(au&15 == 0)
	if au&15 == 0 {
		j = av
		k = Q
		l = t
		n = D
		o = v
		goto a
	}
	w = av
	x = Q
	y = v
	goto c
F:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aq = a4
	goto G
A:
	p = 0
	goto b
z:
	if R != 0 {
		goto B
	}
	j = E
	k = g
	l = 2
	n = 1
	o = ax
	goto a
r:
	az = 0
	m.StepsLeft = b - 1
	bb = Fn3128(m, H, A, az)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto w
	}
	G = bb
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(L))) = G
	if G == 0 {
		p = F
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(J)
	m.StepsLeft = b
	return F
u:
	s = V + 1
	g = W
	aj = K
	ak = X
	al = Y
	goto m
v:
	m.StepsLeft = b
	return p
}
func Fn3499(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, a8, a9, ba, bb, bc, n, bd, be, bf, bg, v, ah, o, J, bh int32
	var bi, bj, bk, bl, bm, bn, K, bo, bp, w, bq, ai, p, br, bs, bt int32
	var bu, bv, q, bw, bx, by, bz, bA, c, aj, ak, L, x, bB, bC, bD int32
	var bE, bF, bG, bH, N, bI, al, e, y, bJ, bK, i, z, bL, O, bM int32
	var am, an, ao, A, B, bN, ap, aq, bO, bP, P, bQ, ar, bR, bS, bT int32
	var bU, as, bV, at, au, C, D, Q, R, bW, bX, bY, E, av, aw, S int32
	var bZ, ax, b0, b1, b2, T, b3, b4, ay, az, b5, aA, aB, aC, aD, aE int32
	var b6, b7, b8, b9, ca, cb, r, cc, cd, ce, j, cf, d, cg, f, U int32
	var ch, ci, aF, s, cj, ck, cl, cm, k, F, aG, V, G, aH, aI, W int32
	var g, aJ, aK, aL, aM, aN, aO, X, Y, cn, co, aP, cp, cq, aQ, cr int32
	var t, aR, aS, cs, aT, ct, cu, cv, cw, cx, aU, cy, l, cz, cA, cB int32
	var cC, cD, cE, cF, aV, cG, cH, cI, aW, aX, Z, cJ, aY, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, aZ, cT, cU, cV, a0, cW, cX, cY, cZ, a1 int32
	var a2, a3, a4, c0, c1, c2, c3, c4, c5, u, c6, c7, c8 int32
	var aa, c9, ab, da, db, h, a5, dc, dd, H, de, df, dg, dh, ac, a6 int64
	var ad, di, I, dj, ae, a7 int64
	var af float64
	_ = cm
	ag = 0
	aa = 0
	a8 = m.G1
	if a8 == 2 {
		goto i
	}
	v = l0
	ah = l1
	o = l2
	J = ag
	ab = aa
j:
	bh = m.G1
	if bh == 2 {
		goto k
	}
	K = ag
l:
	bo = m.G1
	if bo == 0 {
		goto m
	}
	w = ah
n:
	bq = m.G1
	ai = 0
	if base.B2i32(bq == ai)|base.B2i32(K == ai) != 0 {
		goto o
	}
	d = J
p:
	cg = m.G1
	if cg == 0 {
		goto q
	}
	X = w
	Y = o
	ad = ab
r:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto s
	}
	if X != 0 {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if uint64(ad) <= uint64(base.I64_extend_i32_s(Y)*(base.I64_extend_i32_u(aP)&255+1)) {
		goto c
	}
	cp = aP + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	di = *(*int64)(unsafe.Add(a, uint32(cq)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+17)))
	t = aQ
	I = base.I64_extend_i32_u(base.B2i32(di != 0))
	aR = base.B2i32(cr&144 == 0)
t:
	if aR != 0 {
		goto u
	}
	aS = 1
v:
	if aS != 0 {
		goto w
	}
x:
	cY = m.G1
	if cY == 0 {
		goto y
	}
c:
	m.StepsLeft = b
	return
i:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	be = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(n)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	v = bd
	ah = be
	o = bf
	J = bg
	ab = c9
	goto j
d:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = a4
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = a3
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 24
	m.StepsLeft = b
	return
k:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	K = bn
	goto l
m:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	w = bp
	goto n
o:
	p = 0
	br = m.G1
	if br == 2 {
		goto z
	}
	c = w
	aj = p
	ak = p
	L = p
	x = p
A:
	bB = m.G1
	if bB == 2 {
		goto B
	}
	N = p
C:
	bI = m.G1
	if bI == 0 {
		goto D
	}
	e = aj
	y = ak
E:
	bJ = m.G1
	if bJ == 0 {
		goto F
	}
	i = y
	z = L
G:
	bL = m.G1
	if bL == 0 {
		goto H
	}
	A = z
	B = x
I:
	bN = m.G1
	ap = 0
	if base.B2i32(bN == ap)|base.B2i32(N == ap) != 0 {
		goto J
	}
	P = e
K:
	bQ = m.G1
	if bQ == 0 {
		goto L
	}
	at = P
	au = i
M:
	C = at
	D = au
	Q = A
	R = B
e:
	bW = m.G1
	if bW == 0 {
		goto N
	}
	E = C
	av = D
	aw = Q
	S = R
O:
	bZ = m.G1
	if bZ == 0 {
		goto P
	}
Q:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(N == 1) != 0 {
		goto R
	}
	ay = S
S:
	az = ay
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cf = m.G1
	if cf == 1 {
		a1 = w
		a2 = o
		a3 = J
		a7 = ab
		a4 = 0
		goto d
	}
	d = j
	goto p
z:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	by = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bw
	aj = bA
	ak = bx
	L = by
	x = bz
	goto A
f:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aE
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aD
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	j = 0
	goto a
B:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	N = bH
	goto C
D:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	e = al
	y = base.B2i32(al&18 == 0)
	goto E
F:
	if y != 0 {
		E = e
		av = y
		aw = L
		S = x
		goto O
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = bK
	z = base.B2i32(e&1024 == 0)
	goto G
H:
	if z != 0 {
		C = e
		D = i
		Q = z
		R = x
		goto e
	}
	O = 0
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	am = bM + i
	if am <= O {
		goto V
	}
	ao = am
W:
	A = ao
	B = O
	goto I
V:
	an = 1
	if e&16 == 0 {
		C = e
		D = i
		Q = an
		R = O
		goto e
	}
	ao = an
	goto W
J:
	aq = 1
	m.StepsLeft = b - 1
	bO = Fn2344(m, c, A, aq)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == aq {
		aA = e
		aB = i
		aC = A
		aD = B
		aE = 0
		goto f
	}
	P = bO
	goto K
L:
	if P != 0 {
		az = B
		goto T
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar != 0 {
		goto X
	}
Y:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = bT + bU
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	at = bV & -1537
	au = as
	goto M
X:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, bR+bS, int32(0), ar)
	goto Y
N:
	bX = C | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bX)
	if D != 0 {
		bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
		j = bY
		goto a
	}
	j = 0
	goto a
P:
	ax = 514
	if E&ax != ax {
		goto Z
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if b0 == 1 {
		b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		j = b1
		goto a
	}
Z:
	if E&1 == 0 {
		goto Q
	}
	j = 0
	goto a
R:
	T = 1
	m.StepsLeft = b - 1
	b3 = Fn2292(m, c, T)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == T {
		aA = E
		aB = av
		aC = aw
		aD = S
		aE = T
		goto f
	}
	ay = b3
	goto S
U:
	j = az
	goto a
q:
	f = *(*int32)(unsafe.Add(a, uint32(o)+4))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if U&36 != 0 {
		goto aa
	}
	if U&8 != 0 {
		goto ab
	}
	if U&18 == 0 {
		h = aa
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ch == 0 {
		h = aa
		goto b
	}
	ci = m.G0
	aF = 16
	s = ci - aF
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	m.StepsLeft = b - 1
	cm = Fn2492(m, cj, s+8, ck, cl)
	a = m.M
	b = m.StepsLeft
	db = *(*int64)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + aF
	h = db
b:
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if a5 == 0 {
		goto ac
	}
	k = base.I32_wrap_i64(h)
	F = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if F <= k {
		ac = a5
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+40))
	V = (F - k) & 3
	if V != 0 {
		goto ad
	}
	W = k
ae:
	if uint32(k-F) <= 4294967292 {
		goto af
	}
ag:
	dh = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ac = dh
g:
	a6 = ac + 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a6
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	X = base.B2i32(aO == 0)
	Y = aO
	ad = a6
	goto r
aa:
	da = *(*int64)(unsafe.Add(a, uint32(f)))
	h = da
	goto b
ab:
	af = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(af, float64(-9.223372036854775e+18)) != 0 {
		goto ah
	}
	if base.F64_gt(af, float64(9.223372036854775e+18)) != 0 {
		goto ai
	}
	h = base.I64_trunc_sat_f64_s(af)
	goto b
ah:
	h = int64(-9223372036854775807 - 1)
	goto b
ai:
	h = 9223372036854775807
	goto b
ac:
	ac = 0
	goto g
ad:
	G = aG + k<<3
	aH = V
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(G))) = dc + 1
	aI = aH - 1
	if aI != 0 {
		G = G + 8
		aH = aI
		goto aj
	}
	W = k + V
	goto ae
af:
	g = aG + W<<3
	aJ = F - W
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int64)(unsafe.Add(a, uint32(g)))
	H = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = dd + H
	aK = g + 8
	de = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = de + H
	aL = g + 16
	df = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = df + H
	aM = g + 24
	dg = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = dg + H
	aN = aJ - 4
	if aN != 0 {
		g = g + 32
		aJ = aN
		goto ak
	}
	goto ag
s:
	t = Y
	I = ad
	aR = v
	goto t
u:
	aS = cn
	goto v
w:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(K == 1) != 0 {
		goto al
	}
am:
	cX = m.G1
	if cX == 0 {
		goto an
	}
	goto x
al:
	aT = 0
	ct = m.G1
	if ct == 2 {
		goto ao
	}
	l = t
	ae = I
ap:
	cz = m.G1
	if cz == 2 {
		goto aq
	}
	aV = aT
ar:
	cG = m.G1
	cH = m.G1
	if cH != 0 {
		goto as
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	aW = base.B2i32(cI&144 == 0)
at:
	if aW != 0 {
		goto au
	}
	aX = 1
av:
	Z = 0
	cJ = m.G1
	if base.B2i32(cJ == Z)|base.B2i32(aV == Z) != 0 {
		goto aw
	}
	aY = Z
ax:
	if aY != 0 {
		goto ay
	}
az:
	cL = m.G1
	if cL == 0 {
		goto aA
	}
h:
	a0 = 1
	cW = m.G1
	if cW == a0 {
		a1 = X
		a2 = t
		a3 = d
		a7 = I
		a4 = a0
		goto d
	}
	goto am
ao:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aU)))
	dj = *(*int64)(unsafe.Add(a, uint32(aU)+4))
	l = cy
	ae = dj
	goto ap
aB:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l
	*(*int64)(unsafe.Add(a, uint32(aZ)+4)) = ae
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 12
	goto h
aq:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aV = cF
	goto ar
as:
	aW = aT
	goto at
au:
	aX = cG
	goto av
aw:
	aY = aX
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2348(m, l)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aB
	}
	goto az
aA:
	cM = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(cM)
	*(*int64)(unsafe.Add(a, uint32(l))) = ae
	goto h
an:
	m.StepsLeft = b
	return
y:
	cZ = 4
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(cZ)
	*(*int64)(unsafe.Add(a, uint32(t))) = I
	goto c
}
func Fn3738(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aD, aE, aF, aG, aH, f, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var c, ag, ah, ai, aj, k, D, ak, al, aR, aS, aT, aU, aV, aW, aX int32
	var r, aY, aZ, am, a0, an, a1, h, s, i, l, t, a2, j, a3, u int32
	var a4, v, ao, w, a5, n, o, x, ap, aq, ar, a6, as, at, au, E int32
	var F, G, av, H, a7, I, J, K, L, y, N, O, P, Q, R, a8 int32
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
	k = e
	D = e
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
	Q = k
	R = D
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
	k = aM
	D = aP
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
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad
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
		L = k
		y = j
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
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[48]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[48]))))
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
	Q = L
	R = y
	goto p
f:
	H = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if H != 0 {
		S = h
		T = G
		d = H
		U = k
		V = av
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	I = h
	J = G
	K = H
	L = k
	y = a7
	goto b
I:
	I = at
	J = au
	K = F
	L = E
	y = j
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
	U = x
	V = j
	goto c
q:
	m.StepsLeft = b - 1
	Fn3746(m, c, 25205179, l)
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
	B = ay
	C = bf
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
	bh = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, B, A, p)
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
	if bl != 1576 {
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
	Fn3746(m, c, 25209765, 0)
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
func Fn3959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = Fn3960(m, l0, l1, l2, l3, 16)
	a = m.M
	c = m.StepsLeft
	bB = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+342)) = bE
	if I != 0 {
		goto f
	}
	h = 27744904
g:
	K = *(*int32)(unsafe.Add(a, _consts[54]))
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
	f = Fn3960(m, 25165824, b+320, L, 61, 1)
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
	i = 25337985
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
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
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
	p = 25337985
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
	bp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, _consts[54])) = K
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
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[56]))))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2&1<<2)+uint32(_consts[57])))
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
	*(*int32)(unsafe.Add(a, _consts[54])) = 28
	aV = 0
	goto D
a:
	*(*int32)(unsafe.Add(a, _consts[54])) = K
	goto e
}
func Fn4172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a5, a6, a7, a8, a9, c, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, f, K, au, av, aw, ax, ay, az, aA, aB, aC, bl, bm, bn int32
	var bo, bp, bq, br, u, bs, bt, aD, L, bu, N, aE, O, h, n, bv int32
	var aF, o, aG, P, p, aH, aI, q, v, aJ, bw, aK, bx, aL, aM, i int32
	var w, x, by, aN, aO, aP, Q, bz, aQ, R, bA, bB, bC, bD, bE, y int32
	var bF, bG, bH, bI, r, z, S, T, bJ, bK, bL, bM, bN, bO, bP, A int32
	var bQ, aR, bR, bS, j, bT, B, bU, aS, aT, U, bV, bW, aU, bX, V int32
	var bY, W, bZ, b0, b1, X, Y, Z, aa, b2, b3, b4, b5, b6, b7, C int32
	var b8, b9, ca, ab, cb, D, cc, cd, ac, ad, ce, E, cf, F, g, aV int32
	var ae, s, k, l, cg, ch, ci, cj, aW, aX, ck, G, af, cl, cm, cn int32
	var co, cp, cq, H, cr, cs, ct, cu, I, ag, ah, ai, cv, cw, cx, cy int32
	var cz, cA, cB, cC, aY, aZ, cD, cE, a0, cF, cG, cH, cI, cJ, cK, cL int32
	var J, cM, cN, cO, a1, a2, cP, aj, cQ, cR, ak, cS, cT, cU, al, cV int32
	var a3, cW, a4, cX, t, cY, am, an, ao, ap, aq, ar, as, at, cZ, c0 int32
	var c1, c2, c3, c4, d, c5, c6, c7 int32
	e = 0
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	f = l0
	K = l1
	au = e
	av = e
	aw = e
	ax = e
	ay = e
	az = e
	aA = e
	aB = e
	aC = e
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	u = e
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	aE = aw
	O = ax
	h = aA
	n = aB
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	aF = aE
	o = O
	aG = ay
	P = aC
n:
	p = K
	aH = au
	aI = av
	q = aF
	v = aG
	aJ = az
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto p
	}
	i = aH
	w = aI
	x = aJ
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	Q = w
s:
	bz = m.G1
	aQ = 0
	if base.B2i32(bz == aQ)|base.B2i32(u == aQ) != 0 {
		goto t
	}
	D = Q
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	E = D
b:
	cf = m.G1
	if cf != 0 {
		goto w
	}
	F = f + 20
x:
	g = p
	aV = i
	ae = E
	s = q
	k = v
	l = x
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg == 0 {
		goto z
	}
	G = aV
	af = ae
A:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(u == 1) != 0 {
		goto B
	}
	aj = af
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	ak = G
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(u == 2) != 0 {
		goto F
	}
	al = l
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
	t = g
a:
	cY = m.G1
	if cY == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 44
	a9 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = ba
	K = bk
	au = bb
	av = bc
	aw = bd
	ax = be
	ay = bf
	az = bh
	aA = bg
	aB = bi
	aC = bj
	goto h
c:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = at
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = P
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 44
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
	u = br
	goto j
k:
	bt = m.G0
	aD = bt - 16
	m.G0 = aD
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if L&8192 != 0 {
		goto J
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f+12)))
	N = bu
K:
	aE = L
	O = base.B2i32(N < 2)
	h = aD
	n = N
	goto l
J:
	N = int32(uint32(L)>>15) & 127
	goto K
m:
	if O != 0 {
		t = K
		goto a
	}
	aF = 4
	o = f + 12
	aG = 1
	P = f + 20
	goto n
p:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if aK&8192 != 0 {
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	aL = bx
M:
	aM = *(*int32)(unsafe.Add(a, uint32(aL+q)))
	i = aM
	w = base.B2i32(aM == 0)
	x = aK
	goto q
L:
	aL = o
	goto M
r:
	if w != 0 {
		E = w
		goto b
	}
	aN = i & 3
	if aN != 0 {
		E = aN
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = base.B2i32(aO&31 != 4)
	if aO&31 != 4 {
		E = aP
		goto b
	}
	Q = aP
	goto s
t:
	R = 0
	bA = m.G1
	if bA == 2 {
		goto N
	}
	r = p
	z = i
	S = R
	T = R
O:
	bJ = m.G1
	if bJ == 2 {
		goto P
	}
	A = R
Q:
	bQ = m.G1
	aR = 0
	if base.B2i32(bQ == aR)|base.B2i32(A == aR) != 0 {
		goto R
	}
	j = S
S:
	bT = m.G1
	if bT != 0 {
		goto T
	}
	B = base.B2i32(j == 2)
U:
	bU = m.G1
	if bU == 0 {
		goto V
	}
	U = r
W:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(A == 1) != 0 {
		goto X
	}
	V = U
Y:
	bY = m.G1
	if bY == 0 {
		goto Z
	}
	W = V
aa:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(A == 2) != 0 {
		goto ab
	}
ac:
	b1 = m.G1
	if b1 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		am = p
		an = i
		ao = Q
		ap = q
		aq = v
		ar = x
		as = n
		at = 0
		goto c
	}
	D = ab
	goto u
N:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	r = bF
	z = bI
	S = bG
	T = bH
	goto O
e:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aa
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Z
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	ab = 0
	goto d
P:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	A = bP
	goto Q
R:
	m.StepsLeft = b - 1
	bR = Fn7438(m, r, z)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		X = r
		Y = S
		Z = T
		aa = 0
		goto e
	}
	j = bR
	goto S
T:
	B = T
	goto U
V:
	if B != 0 {
		W = r
		goto aa
	}
	aS = 0
	aT = base.B2i32(j&1 == aS)
	if aT != aS {
		U = aT
		goto W
	}
	ab = j >> 1
	goto d
X:
	m.StepsLeft = b - 1
	bW = Fn7439(m, j)
	a = m.M
	b = m.StepsLeft
	aU = 1
	bX = m.G1
	if bX == aU {
		X = U
		Y = j
		Z = B
		aa = aU
		goto e
	}
	V = bW
	goto Y
Z:
	ab = V
	goto d
ab:
	m.StepsLeft = b - 1
	Fn4488(m, W, z, 25240162)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		X = W
		Y = j
		Z = B
		aa = 2
		goto e
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cd = base.B2i32(D < 0)
	if D < 0 {
		goto ae
	}
	ac = p
af:
	ad = v + 1
	ce = base.B2i32(n != ad)
	if n != ad {
		p = ac
		aH = ce
		aI = cd
		q = q + 4
		v = ad
		aJ = x
		goto o
	}
	t = ac
	goto a
ae:
	ac = i
	goto af
w:
	F = n
	goto x
z:
	if l&8192 == 0 {
		goto ag
	}
	cj = base.B2i32(uint32(int32(uint32(l)>>15)&127) <= uint32(k))
	if uint32(int32(uint32(l)>>15)&127) <= uint32(k) {
		t = g
		goto a
	}
	aW = o
	aX = cj
ah:
	ck = *(*int32)(unsafe.Add(a, uint32(aW+s)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ck
	G = h + 12
	af = aX
	goto A
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if ch <= k {
		t = g
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	aW = ci
	aX = ae
	goto ah
B:
	cm = m.G1
	if cm == 2 {
		goto ai
	}
	I = g
	ag = 135
	ah = 1
	ai = G
aj:
	cv = m.G1
	cw = m.G1
	if cw == 2 {
		goto ak
	}
	aY = 0
al:
	if base.B2i32(cv == 0)|base.B2i32(aY == 0) != 0 {
		goto am
	}
	a0 = I
an:
	cF = m.G1
	if cF == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a2 = 1
	cP = m.G1
	if cP == a2 {
		am = g
		an = G
		ao = af
		ap = s
		aq = k
		ar = l
		as = F
		at = a2
		goto c
	}
	aj = a1
	goto C
ai:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(H)))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = cr
	ag = cs
	ah = ct
	ai = cu
	goto aj
ap:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ai
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	a1 = 0
	goto f
ak:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aY = cC
	goto al
am:
	aZ = 1
	m.StepsLeft = b - 1
	cD = Fn10901(m, I, ag, ah, ai, aZ)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == aZ {
		goto ap
	}
	a0 = cD
	goto an
ao:
	a1 = a0
	goto f
D:
	cR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = cR
	goto E
F:
	m.StepsLeft = b - 1
	cT = Fn4221(m, aj, g, ak)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		am = g
		an = ak
		ao = aj
		ap = s
		aq = k
		ar = l
		as = F
		at = 2
		goto c
	}
	al = cT
	goto G
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cW = base.B2i32(al < 0)
	if al < 0 {
		goto aq
	}
	a4 = g
ar:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	g = a4
	aV = cW
	ae = a3
	s = s + 4
	k = k + 1
	l = cX
	goto y
aq:
	a4 = a3
	goto ar
I:
	m.G0 = h + 16
	m.StepsLeft = b
	return t
}
func Fn4175(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a5, a6, a7, a8, a9, c, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, f, K, au, av, aw, ax, ay, az, aA, aB, aC, bl, bm, bn int32
	var bo, bp, bq, br, u, bs, bt, aD, L, bu, N, aE, O, h, n, bv int32
	var aF, o, aG, P, p, aH, aI, q, v, aJ, bw, aK, bx, aL, aM, i int32
	var w, x, by, aN, aO, aP, Q, bz, aQ, R, bA, bB, bC, bD, bE, y int32
	var bF, bG, bH, bI, r, z, S, T, bJ, bK, bL, bM, bN, bO, bP, A int32
	var bQ, aR, bR, bS, j, bT, B, bU, aS, aT, U, bV, bW, aU, bX, V int32
	var bY, W, bZ, b0, b1, X, Y, Z, aa, b2, b3, b4, b5, b6, b7, C int32
	var b8, b9, ca, ab, cb, D, cc, cd, ac, ad, ce, E, cf, F, g, aV int32
	var ae, s, k, l, cg, ch, ci, cj, aW, aX, ck, G, af, cl, cm, cn int32
	var co, cp, cq, H, cr, cs, ct, cu, I, ag, ah, ai, cv, cw, cx, cy int32
	var cz, cA, cB, cC, aY, aZ, cD, cE, a0, cF, cG, cH, cI, cJ, cK, cL int32
	var J, cM, cN, cO, a1, a2, cP, aj, cQ, cR, ak, cS, cT, cU, al, cV int32
	var a3, cW, a4, cX, t, cY, am, an, ao, ap, aq, ar, as, at, cZ, c0 int32
	var c1, c2, c3, c4, d, c5, c6, c7 int32
	e = 0
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	f = l0
	K = l1
	au = e
	av = e
	aw = e
	ax = e
	ay = e
	az = e
	aA = e
	aB = e
	aC = e
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	u = e
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	aE = aw
	O = ax
	h = aA
	n = aB
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	aF = aE
	o = O
	aG = ay
	P = aC
n:
	p = K
	aH = au
	aI = av
	q = aF
	v = aG
	aJ = az
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto p
	}
	i = aH
	w = aI
	x = aJ
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	Q = w
s:
	bz = m.G1
	aQ = 0
	if base.B2i32(bz == aQ)|base.B2i32(u == aQ) != 0 {
		goto t
	}
	D = Q
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	E = D
b:
	cf = m.G1
	if cf != 0 {
		goto w
	}
	F = f + 20
x:
	g = p
	aV = i
	ae = E
	s = q
	k = v
	l = x
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg == 0 {
		goto z
	}
	G = aV
	af = ae
A:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(u == 1) != 0 {
		goto B
	}
	aj = af
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	ak = G
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(u == 2) != 0 {
		goto F
	}
	al = l
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
	t = g
a:
	cY = m.G1
	if cY == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 44
	a9 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = ba
	K = bk
	au = bb
	av = bc
	aw = bd
	ax = be
	ay = bf
	az = bh
	aA = bg
	aB = bi
	aC = bj
	goto h
c:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = at
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = P
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 44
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
	u = br
	goto j
k:
	bt = m.G0
	aD = bt - 16
	m.G0 = aD
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if L&8192 != 0 {
		goto J
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f+12)))
	N = bu
K:
	aE = L
	O = base.B2i32(N < 2)
	h = aD
	n = N
	goto l
J:
	N = int32(uint32(L)>>15) & 127
	goto K
m:
	if O != 0 {
		t = K
		goto a
	}
	aF = 4
	o = f + 12
	aG = 1
	P = f + 20
	goto n
p:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if aK&8192 != 0 {
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	aL = bx
M:
	aM = *(*int32)(unsafe.Add(a, uint32(aL+q)))
	i = aM
	w = base.B2i32(aM == 0)
	x = aK
	goto q
L:
	aL = o
	goto M
r:
	if w != 0 {
		E = w
		goto b
	}
	aN = i & 3
	if aN != 0 {
		E = aN
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = base.B2i32(aO&31 != 4)
	if aO&31 != 4 {
		E = aP
		goto b
	}
	Q = aP
	goto s
t:
	R = 0
	bA = m.G1
	if bA == 2 {
		goto N
	}
	r = p
	z = i
	S = R
	T = R
O:
	bJ = m.G1
	if bJ == 2 {
		goto P
	}
	A = R
Q:
	bQ = m.G1
	aR = 0
	if base.B2i32(bQ == aR)|base.B2i32(A == aR) != 0 {
		goto R
	}
	j = S
S:
	bT = m.G1
	if bT != 0 {
		goto T
	}
	B = base.B2i32(j == 2)
U:
	bU = m.G1
	if bU == 0 {
		goto V
	}
	U = r
W:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(A == 1) != 0 {
		goto X
	}
	V = U
Y:
	bY = m.G1
	if bY == 0 {
		goto Z
	}
	W = V
aa:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(A == 2) != 0 {
		goto ab
	}
ac:
	b1 = m.G1
	if b1 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		am = p
		an = i
		ao = Q
		ap = q
		aq = v
		ar = x
		as = n
		at = 0
		goto c
	}
	D = ab
	goto u
N:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	r = bF
	z = bI
	S = bG
	T = bH
	goto O
e:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aa
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Z
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	ab = 0
	goto d
P:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	A = bP
	goto Q
R:
	m.StepsLeft = b - 1
	bR = Fn7438(m, r, z)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		X = r
		Y = S
		Z = T
		aa = 0
		goto e
	}
	j = bR
	goto S
T:
	B = T
	goto U
V:
	if B != 0 {
		W = r
		goto aa
	}
	aS = 0
	aT = base.B2i32(j&1 == aS)
	if aT != aS {
		U = aT
		goto W
	}
	ab = j >> 1
	goto d
X:
	m.StepsLeft = b - 1
	bW = Fn7439(m, j)
	a = m.M
	b = m.StepsLeft
	aU = 1
	bX = m.G1
	if bX == aU {
		X = U
		Y = j
		Z = B
		aa = aU
		goto e
	}
	V = bW
	goto Y
Z:
	ab = V
	goto d
ab:
	m.StepsLeft = b - 1
	Fn4488(m, W, z, 25240162)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		X = W
		Y = j
		Z = B
		aa = 2
		goto e
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cd = base.B2i32(0 < D)
	if 0 < D {
		goto ae
	}
	ac = p
af:
	ad = v + 1
	ce = base.B2i32(n != ad)
	if n != ad {
		p = ac
		aH = ce
		aI = cd
		q = q + 4
		v = ad
		aJ = x
		goto o
	}
	t = ac
	goto a
ae:
	ac = i
	goto af
w:
	F = n
	goto x
z:
	if l&8192 == 0 {
		goto ag
	}
	cj = base.B2i32(uint32(int32(uint32(l)>>15)&127) <= uint32(k))
	if uint32(int32(uint32(l)>>15)&127) <= uint32(k) {
		t = g
		goto a
	}
	aW = o
	aX = cj
ah:
	ck = *(*int32)(unsafe.Add(a, uint32(aW+s)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ck
	G = h + 12
	af = aX
	goto A
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if ch <= k {
		t = g
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	aW = ci
	aX = ae
	goto ah
B:
	cm = m.G1
	if cm == 2 {
		goto ai
	}
	I = g
	ag = 135
	ah = 1
	ai = G
aj:
	cv = m.G1
	cw = m.G1
	if cw == 2 {
		goto ak
	}
	aY = 0
al:
	if base.B2i32(cv == 0)|base.B2i32(aY == 0) != 0 {
		goto am
	}
	a0 = I
an:
	cF = m.G1
	if cF == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a2 = 1
	cP = m.G1
	if cP == a2 {
		am = g
		an = G
		ao = af
		ap = s
		aq = k
		ar = l
		as = F
		at = a2
		goto c
	}
	aj = a1
	goto C
ai:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(H)))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = cr
	ag = cs
	ah = ct
	ai = cu
	goto aj
ap:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ai
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	a1 = 0
	goto f
ak:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aY = cC
	goto al
am:
	aZ = 1
	m.StepsLeft = b - 1
	cD = Fn10901(m, I, ag, ah, ai, aZ)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == aZ {
		goto ap
	}
	a0 = cD
	goto an
ao:
	a1 = a0
	goto f
D:
	cR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = cR
	goto E
F:
	m.StepsLeft = b - 1
	cT = Fn4221(m, aj, g, ak)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		am = g
		an = ak
		ao = aj
		ap = s
		aq = k
		ar = l
		as = F
		at = 2
		goto c
	}
	al = cT
	goto G
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cW = base.B2i32(0 < al)
	if 0 < al {
		goto aq
	}
	a4 = g
ar:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	g = a4
	aV = cW
	ae = a3
	s = s + 4
	k = k + 1
	l = cX
	goto y
aq:
	a4 = a3
	goto ar
I:
	m.G0 = h + 16
	m.StepsLeft = b
	return t
}
func Fn4273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = am
	L = T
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
	r = bk
	L = ay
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
	aM = Fn4268(m, f, e)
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
	aS = Fn4264(m, t)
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
	aV = Fn4225(m, E)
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
	aY = Fn4268(m, f, F)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[58])))
	G = a2
	goto B
C:
	m.StepsLeft = b - 1
	a4 = Fn7421(m, f, n, G)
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
func Fn4284(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bC, bD, bE, bF, bG, i, bH, bI, bJ, bK, bL, bM, bN, j, k int32
	var aq, L, ar, as, at, bO, bP, bQ, bR, bS, bT, bU, au, bV, av, bW int32
	var x, aw, bX, y, ax, bY, c, g, N, d, bZ, ay, az, b0, b1, l int32
	var b2, b3, b4, n, b5, b6, u, b7, b8, e, O, f, z, A, B, aA int32
	var P, Q, R, aB, S, aC, aD, aE, T, U, aF, aG, aH, aI, aJ, V int32
	var aK, W, aL, X, C, D, Y, aM, aN, aO, aP, aQ, Z, aa, ab, aR int32
	var aS, r, aT, aU, h, E, ac, aV, ad, ae, aW, b9, aX, aY, af, aZ int32
	var ag, a0, ah, F, G, ca, ai, cb, a1, cc, a2, cd, a3, a4, H, a5 int32
	var s, a6, v, w, aj, a7, a8, a9, ba, bb, I, bc, ce, ak, al, o int32
	var bd, cf, J, be, bf, cg, bg, ch, bh, ci, bi, cj, ck, cl, cm, cn int32
	var co, cp, p, cq, cr, cs int32
	var am, bj, ct, cu, bk, cv, cw, bl, bm, an, bn, cx, cy, bo, t, bp int64
	var cz, bq, br, ao, bs, cA, bt, K, cB, bu, cC, bv, cD, bw, bx, by int64
	var bz, cE, bA, bB, ap int64
	q = 0
	bC = m.G1
	if bC == 2 {
		goto f
	}
	j = l0
	k = l1
	aq = q
	L = q
	ar = q
	as = q
	at = q
g:
	bO = m.G1
	if bO == 2 {
		goto h
	}
	au = q
i:
	bV = m.G1
	if bV == 0 {
		goto j
	}
	c = aq
	g = ar
	N = as
	d = at
k:
	bZ = m.G1
	ay = 0
	if base.B2i32(bZ == ay)|base.B2i32(au == ay) != 0 {
		goto l
	}
	l = L
m:
	b2 = m.G1
	if b2 == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 28
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+24))
	j = bH
	k = bI
	aq = bJ
	L = bN
	ar = bK
	as = bL
	at = bM
	goto g
o:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = L
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 28
	m.StepsLeft = b
	return 0
h:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	au = bU
	goto i
j:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if av&16384 == 0 {
		goto p
	}
	x = int32(uint32(av)>>15) & 511
q:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if aw&16384 == 0 {
		goto r
	}
	y = int32(uint32(aw)>>15) & 511
s:
	if y < x {
		goto t
	}
	ax = y
u:
	bY = *(*int32)(unsafe.Add(a, _consts[59]))
	c = x
	g = y
	N = bY
	d = ax
	goto k
p:
	bW = *(*int32)(unsafe.Add(a, uint32(j+12)))
	x = bW
	goto q
r:
	bX = *(*int32)(unsafe.Add(a, uint32(k+12)))
	y = bX
	goto s
t:
	ax = x
	goto u
l:
	az = 1
	m.StepsLeft = b - 1
	b0 = Fn4206(m, N, d, az)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == az {
		goto o
	}
	l = b0
	goto m
n:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if b3&64 != 0 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	n = b4
w:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if b5&64 != 0 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	u = b6
y:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if b7&64 != 0 {
		goto z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	e = b8
A:
	O = 0
	am = base.I64_extend_i32_s(O)
	if uint32(c) < uint32(g) {
		goto B
	}
	f = g
C:
	if f == 0 {
		t = am
		goto c
	}
	if f != 1 {
		goto D
	}
	bn = am
	aB = O
E:
	S = aB << 2
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(n+S))))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(u+S))))
	bo = cx - cy + bn
	*(*uint32)(unsafe.Add(a, uint32(e+S))) = uint32(bo)
	t = bo >> 32
c:
	if uint32(c) < uint32(g) {
		goto F
	}
	if uint32(c) <= uint32(g) {
		ap = t
		r = f
		goto d
	}
	aQ = f << 2
	Z = n + aQ
	bz = t
	aa = f
	ab = e + aQ
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bz == 0 {
		h = aa
		goto e
	}
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(Z))))
	bA = cE - 1
	*(*uint32)(unsafe.Add(a, uint32(ab))) = uint32(bA)
	aR = 4
	bB = bA >> 32
	aS = aa + 1
	if c != aS {
		Z = Z + aR
		bz = bB
		aa = aS
		ab = ab + aR
		goto G
	}
	ap = bB
	r = c
d:
	if ap == 0 {
		h = r
		goto e
	}
	aT = 1
	if uint32(d) <= uint32(r) {
		s = aT
		goto a
	}
	aU = (d - r) << 2
	if aU == 0 {
		s = aT
		goto a
	}
	base.MemoryFill(m, e+r<<2, int32(255), aU)
	a6 = 1
H:
	if a6 != 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return l
v:
	n = j + 12
	goto w
x:
	u = k + 12
	goto y
z:
	e = l + 12
	goto A
B:
	f = c
	goto C
D:
	z = e
	bj = am
	A = u
	B = n
	aA = O
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bk = ct - cu + bj
	*(*uint32)(unsafe.Add(a, uint32(z))) = uint32(bk)
	P = 4
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(B+P))))
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(A+P))))
	bl = 32
	bm = cv - cw + bk>>(uint(bl)%64)
	*(*uint32)(unsafe.Add(a, uint32(z+P))) = uint32(bm)
	an = bm >> (uint(bl) % 64)
	Q = 8
	R = aA + 2
	if f&-2 != R {
		z = z + Q
		bj = an
		A = A + Q
		B = B + Q
		aA = R
		goto K
	}
	if f&1 == 0 {
		t = an
		goto c
	}
	bn = an
	aB = R
	goto E
a:
	a6 = s
	goto H
e:
	E = 0
	if base.B2i32(e == n)&base.B2i32(d == c) != 0 {
		s = E
		goto a
	}
	if uint32(h) < uint32(c) {
		goto L
	}
	H = h
M:
	if uint32(d) <= uint32(H) {
		s = E
		goto a
	}
	a5 = (d - H) << 2
	if a5 == 0 {
		s = E
		goto a
	}
	base.MemoryFill(m, e+H<<2, int32(0), a5)
	s = E
	goto a
F:
	aC = (g - f) & 3
	if aC == 0 {
		goto N
	}
	aD = f << 2
	aE = f
	bp = t
	T = u + aD
	U = e + aD
	aF = aC
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(T))))
	bq = bp - cz
	*(*uint32)(unsafe.Add(a, uint32(U))) = uint32(bq)
	aG = 4
	aH = 1
	aI = aE + aH
	br = bq >> 32
	aJ = aF - aH
	if aJ != 0 {
		aE = aI
		bp = br
		T = T + aG
		U = U + aG
		aF = aJ
		goto O
	}
	V = aI
	ao = br
P:
	if uint32(f-g) <= 4294967292 {
		goto Q
	}
	by = ao
R:
	ap = by
	r = g
	goto d
N:
	V = f
	ao = t
	goto P
Q:
	aK = V << 2
	W = u
	aL = V
	bs = ao
	X = e
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = aK + X
	D = W + aK
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	bt = bs - cA
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(bt)
	Y = 4
	K = 32
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(D+Y))))
	bu = bt>>(uint(K)%64) - cB
	*(*uint32)(unsafe.Add(a, uint32(C+Y))) = uint32(bu)
	aM = 8
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(D+aM))))
	bv = bu>>(uint(K)%64) - cC
	*(*uint32)(unsafe.Add(a, uint32(C+aM))) = uint32(bv)
	aN = 12
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(D+aN))))
	bw = bv>>(uint(K)%64) - cD
	*(*uint32)(unsafe.Add(a, uint32(C+aN))) = uint32(bw)
	bx = bw >> (uint(K) % 64)
	aO = 16
	aP = aL + Y
	if g != aP {
		W = W + aO
		aL = aP
		bs = bx
		X = X + aO
		goto S
	}
	by = bx
	goto R
L:
	ac = (c - h) & 3
	if ac != 0 {
		goto T
	}
	af = h
U:
	if uint32(h-c) <= 4294967292 {
		goto V
	}
W:
	H = c
	goto M
T:
	aV = h << 2
	ad = n + aV
	ae = e + aV
	aW = ac
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9
	aX = 4
	aY = aW - 1
	if aY != 0 {
		ad = ad + aX
		ae = ae + aX
		aW = aY
		goto X
	}
	af = h + ac
	goto U
V:
	aZ = af << 2
	ag = n
	a0 = af
	ah = e
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = ah + aZ
	G = ag + aZ
	ca = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	ai = 4
	cb = *(*int32)(unsafe.Add(a, uint32(G+ai)))
	*(*int32)(unsafe.Add(a, uint32(F+ai))) = cb
	a1 = 8
	cc = *(*int32)(unsafe.Add(a, uint32(G+a1)))
	*(*int32)(unsafe.Add(a, uint32(F+a1))) = cc
	a2 = 12
	cd = *(*int32)(unsafe.Add(a, uint32(G+a2)))
	*(*int32)(unsafe.Add(a, uint32(F+a2))) = cd
	a3 = 16
	a4 = a0 + ai
	if c != a4 {
		ag = ag + a3
		a0 = a4
		ah = ah + a3
		goto Y
	}
	goto W
I:
	if d == 0 {
		goto b
	}
	v = e
	w = 0
	aj = d + 3
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a7 != 0 {
		goto aa
	}
	a8 = w + 1
	if d != a8 {
		v = v + 4
		w = a8
		aj = aj + 3
		goto Z
	}
b:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cj & -8193
	goto J
aa:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - a7
	a9 = w + 1
	if uint32(d) <= uint32(a9) {
		goto b
	}
	ba = d - w
	if (ba-1)&3 != 0 {
		goto ab
	}
	al = a9
ac:
	if uint32(ba-2) < 3 {
		goto b
	}
	o = e + al<<2
	bd = d - al
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	J = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cf ^ J
	be = 4
	bf = o + be
	cg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cg ^ J
	bg = o + 8
	ch = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ch ^ J
	bh = o + 12
	ci = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ci ^ J
	bi = bd - be
	if bi != 0 {
		o = o + 16
		bd = bi
		goto ad
	}
	goto b
ab:
	bb = 0
	I = v + 4
	bc = bb
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ce ^ -1
	ak = bc - 1
	if ak != bb-aj&3 {
		I = I + 4
		bc = ak
		goto ae
	}
	al = w - ak + 1
	goto ac
}
func Fn4606(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a8, a9, ba, bb, bc, x, bd, be, bf, bg, c, an, y, ao, bh int32
	var bi, bj, bk, bl, bm, bn, g, bo, bp, ap, bq, z, d, br, A, bs int32
	var aq, n, bt, bu, bv, bw, bx, B, by, bz, bA, bB, C, ar, as, at int32
	var bC, bD, bE, bF, bG, bH, bI, au, bJ, bK, U, av, aw, ax, ay, az int32
	var bL, D, bM, aA, E, aB, F, bN, aC, bO, aD, aE, aF, aG, aH, bP int32
	var V, W, bQ, aI, X, bR, bS, bT, bU, bV, bW, bX, bY, G, bZ, b0 int32
	var b1, b2, aJ, b3, aK, H, b4, aL, o, I, b5, p, b6, b7, aM, b8 int32
	var J, b9, ca, K, aN, aO, aP, Y, Z, cb, cc, L, cd, N, ce, aQ int32
	var O, cf, aa, h, aR, aS, aT, aU, ab, aV, aW, aX, ac, aY, aZ, cg int32
	var q, ad, ch, ae, a0, r, af, s, ci, cj, ck, ag, cl, a1, a2, cm int32
	var a3, e, t, cn, co, f, cp, a4, cq, cr, ah, cs, a5, ct, u, cu int32
	var cv, P, cw, cx, cy, ai, cz, cA, Q, R, cB, cC, cD, aj, v, cE int32
	var a6, S, cF, cG, ak, al, a7, am, cH, cI, cJ, i, j, k, l, cK int32
	var cL, cM, cN, cO, cP, T, cQ, cR, cS int32
	w = 0
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	c = l0
	an = w
	y = w
	ao = w
m:
	bh = m.G1
	if bh == 2 {
		goto n
	}
	g = w
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	z = an
	d = ao
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	A = z
s:
	bs = m.G1
	aq = 0
	if base.B2i32(bs == aq)|base.B2i32(g == aq) != 0 {
		goto t
	}
u:
	aJ = A
v:
	b3 = m.G1
	if b3 == 0 {
		goto w
	}
	H = aJ
x:
	b4 = m.G1
	if b4 == 0 {
		goto y
	}
	o = H
	I = y
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	p = I
B:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	J = o
D:
	b9 = m.G1
	if b9 == 0 {
		goto E
	}
	aO = J
	aP = p
F:
	Y = aO
	Z = aP
e:
	cb = m.G1
	if cb == 0 {
		goto G
	}
	af = Y
	s = Z
H:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	ag = af
J:
	cl = m.G1
	if cl == 0 {
		e = ag
		t = s
		goto b
	}
	a1 = ag
	a2 = s
K:
	cm = m.G1
	if cm != 0 {
		goto L
	}
	a3 = -1
M:
	e = a3
	t = a2
b:
	cn = m.G1
	if cn == 0 {
		goto N
	}
	u = t
O:
	cu = m.G1
	if cu == 0 {
		goto P
	}
	P = c
Q:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
S:
	cy = m.G1
	if cy == 0 {
		goto T
	}
	ai = P
U:
	cz = m.G1
	if cz == 0 {
		goto V
	}
	Q = ai
	R = e
W:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
Y:
	cD = m.G1
	if cD == 0 {
		goto Z
	}
	aj = Q
	v = R
aa:
	cE = m.G1
	if cE == 0 {
		goto ab
	}
	a7 = v
	am = u
ac:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
ae:
	cJ = m.G1
	if cJ == 0 {
		goto af
	}
ag:
	m.StepsLeft = b
	return
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	be = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bd
	an = bg
	y = be
	ao = bf
	goto m
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = l
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(T))) = i
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = d
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	m.StepsLeft = b
	return
n:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	g = bn
	goto o
p:
	bp = m.G0
	ap = bp - 32
	m.G0 = ap
	bq = *(*int32)(unsafe.Add(a, _consts[12]))
	z = bq
	d = ap
	goto q
r:
	if z != 0 {
		aJ = z
		goto v
	}
	A = d + 24
	goto s
t:
	n = 0
	bt = m.G1
	if bt == 2 {
		goto ah
	}
	C = A
	ar = n
	as = n
	at = n
ai:
	bC = m.G1
	if bC == 2 {
		goto aj
	}
	au = n
ak:
	bJ = m.G1
	if bJ == 0 {
		goto al
	}
	aA = n
	E = ar
	aB = as
	F = at
am:
	bN = m.G1
	if bN == 0 {
		goto an
	}
	W = aB
ao:
	bQ = m.G1
	aI = 0
	if base.B2i32(bQ == aI)|base.B2i32(au == aI) != 0 {
		goto ap
	}
f:
	bS = m.G1
	if bS == 0 {
		goto aq
	}
g:
	b2 = m.G1
	if b2 == 1 {
		i = c
		j = A
		k = y
		l = 0
		goto a
	}
	goto u
ah:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = by
	ar = bB
	as = bz
	at = bA
	goto ai
ar:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = X
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	goto g
aj:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	au = bI
	goto ak
al:
	bK = m.G0
	U = bK - 16
	m.G0 = U
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
	if aw != 0 {
		D = aw
		goto h
	}
	m.StepsLeft = b - 1
	ax = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ax
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	if az == ay {
		D = ay
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(az+12)))
	D = bL
h:
	bM = *(*int32)(unsafe.Add(a, uint32(av+44)))
	aA = base.B2i32(D != bM)
	E = U
	aB = D
	F = av
	goto am
an:
	if aA == 0 {
		goto as
	}
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	if aE != 0 {
		V = aE
		goto i
	}
	m.StepsLeft = b - 1
	aF = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aF
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	if aH == aG {
		V = aG
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	V = bP
i:
	W = V
	goto ao
as:
	aC = F + 48
	bO = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bO + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	*(*int32)(unsafe.Add(a, uint32(C))) = aD
	goto f
ap:
	X = 0
	m.StepsLeft = b - 1
	Fn11471(m, W, F, X, X, C)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ar
	}
	goto f
aq:
	m.G0 = E + 16
	goto g
w:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aK
	H = base.B2i32(c == aK)
	goto x
y:
	if H != 0 {
		a1 = H
		a2 = y
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, _consts[61]))
	o = aL
	I = base.B2i32(aL == 0)
	goto z
A:
	if I != 0 {
		Y = o
		Z = I
		goto e
	}
	p = d + 28
	goto B
C:
	m.StepsLeft = b - 1
	b7 = Fn9417(m, o, c, p)
	a = m.M
	b = m.StepsLeft
	aM = 1
	b8 = m.G1
	if b8 == aM {
		i = c
		j = o
		k = p
		l = aM
		goto a
	}
	J = b7
	goto D
E:
	ca = base.B2i32(J == 0)
	if J == 0 {
		Y = ca
		Z = p
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aN = base.B2i32(0 <= K)
	if 0 <= K {
		e = K
		t = aN
		goto b
	}
	aO = K
	aP = aN
	goto F
G:
	if c&3 == 0 {
		h = c
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cc == 0 {
		goto at
	}
	L = c + 1
	if L&3 == 0 {
		h = L
		goto c
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cd == 0 {
		q = L
		goto d
	}
	N = c + 2
	if N&3 == 0 {
		h = N
		goto c
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ce == 0 {
		q = N
		goto d
	}
	aQ = 3
	O = c + aQ
	if O&aQ == 0 {
		h = O
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cf == 0 {
		q = O
		goto d
	}
	aa = c + 4
	if aa&3 != 0 {
		q = aa
		goto d
	}
	h = aa
c:
	aR = h - 5
	aS = h - 4
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = 4
	aU = aR + aT
	ab = aS + aT
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	aW = -2139062144
	if (16843008-aV|aV)&aW == aW {
		aR = aU
		aS = ab
		goto au
	}
	aX = aU
	ac = ab
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 1
	aZ = aX + aY
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cg != 0 {
		aX = aZ
		ac = ac + aY
		goto av
	}
	q = aZ
d:
	ad = q - c
aw:
	ch = base.B2i32(63 < uint32(ad))
	if 63 < uint32(ad) {
		e = -1
		t = ch
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[21]))
	a0 = ae + 1
	if 256 < a0 {
		goto ax
	}
	r = a0
ay:
	if r < 0 {
		e = r
		t = ae
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = r
	af = r
	s = ae
	goto H
at:
	ad = 0
	goto aw
ax:
	r = -2
	goto ay
I:
	m.StepsLeft = b - 1
	cj = Fn4602(m, 28498764, s, c, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		i = c
		j = af
		k = s
		l = 2
		goto a
	}
	ag = cj
	goto J
L:
	a3 = a1
	goto M
N:
	co = *(*int32)(unsafe.Add(a, _consts[12]))
	if co == 0 {
		goto az
	}
aA:
	u = e + 3
	goto O
az:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	cp = *(*int32)(unsafe.Add(a, uint32(f+184)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if cp != a4 {
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f+188)))
	cr = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if cq != cr {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10086(m, f, a4)
	a = m.M
	b = m.StepsLeft
j:
	ah = f + 48
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	a5 = cs - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = a5
	*(*int32)(unsafe.Add(a, uint32(d+24))) = a5
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ct == 0 {
		goto aB
	}
aC:
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	m.StepsLeft = b - 1
	Fn10068(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto aC
P:
	switch u {
	case 0:
		ai = c
		goto U
	case 1:
	default:
		aj = c
		v = e
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 256
	cv = *(*int32)(unsafe.Add(a, _consts[62]))
	P = cv
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5068(m, P, 25360705, d)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		i = P
		j = e
		k = u
		l = 3
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	cA = *(*int32)(unsafe.Add(a, _consts[60]))
	Q = cA
	R = d + 16
	goto W
X:
	m.StepsLeft = b - 1
	Fn5068(m, Q, 25289901, R)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		i = Q
		j = R
		k = u
		l = 4
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	a6 = 0
	if v < a6 {
		ak = v
		al = a6
		goto k
	}
	S = v & 16777215
	cF = *(*int32)(unsafe.Add(a, _consts[21]))
	if cF <= S {
		ak = S
		al = 0
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(S<<4)+uint32(_consts[22])))
	ak = S
	al = cG
k:
	a7 = ak
	am = al
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4603(m, aj, am)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		i = aj
		j = a7
		k = am
		l = 5
		goto a
	}
	goto ae
af:
	m.G0 = d + 32
	goto ag
}
func Fn4725(m *base.Module, l0 int32, l1 int32) int32 {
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
	bW = Fn7439(m, l)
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
	m.StepsLeft = b - 1
	aS = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aS
	b1 = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	b2 = Fn10815(m, b1)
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
	m.StepsLeft = b - 1
	aT = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aT
	b5 = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	m.StepsLeft = b - 1
	aU = Fn10839(m, b5)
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
	b8 = Fn9988(m, J)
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
	aj = 2318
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
	ct = Fn5279(m)
	a = m.M
	b = m.StepsLeft
	ak = ct
	goto aj
ak:
	m.StepsLeft = b - 1
	cv = Fn4902(m, K, ag, ah, ai, aj, ak)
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
	c1 = Fn10883(m, N, ao, ap, aq, 10, a4)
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
	dv = *(*int32)(unsafe.Add(a, _consts[3]))
	at = dv
	goto aF
aG:
	m.StepsLeft = b - 1
	dx = Fn3996(m, at, R)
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
	dL = Fn8097(m)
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
	d6 = Fn5634(m, bk, 20506, 16)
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
	X = 2319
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
	eG = Fn8082(m, X, aA, bp, -1)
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
	bq = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bq
	aG = C + 8
	aH = bq
	goto a5
a6:
	m.StepsLeft = b - 1
	eK = Fn11075(m, 5044, aG, aF, aH)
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
	e0 = Fn11067(m, ab)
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
	e4 = *(*int32)(unsafe.Add(a, _consts[60]))
	aM = e4
	goto U
V:
	m.StepsLeft = b - 1
	Fn5068(m, aM, 25254664, 0)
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
func Fn4817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, b4, b5, b6, b7, b8, c, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, f, t, r, bj, bk, bl, bm, bn, bo, bp, bq, ck, cl, cm int32
	var cn, co, cp, cq, u, cr, br, cs, ct, bs, bt, ao, h, ap, cu, aq int32
	var ar, v, bu, bv, as, at, cv, bw, i, s, E, cw, bx, by, bz, cx int32
	var j, w, k, F, cy, bA, au, G, cz, bB, av, cA, cB, cC, cD, cE int32
	var H, cF, cG, cH, cI, x, I, aw, ax, cJ, cK, cL, cM, cN, cO, cP int32
	var J, cQ, bC, cR, cS, l, cT, K, cU, bD, bE, ay, cV, cW, bF, cX int32
	var az, cY, aA, cZ, c0, c1, aB, aC, aD, aE, c2, c3, c4, c5, c6, c7 int32
	var L, c8, c9, da, aF, db, aG, bG, dc, N, aH, dd, aI, de, df, dg int32
	var dh, di, O, dj, dk, dl, dm, y, P, aJ, aK, dn, do, dp, dq, dr int32
	var ds, dt, Q, du, bH, dv, dw, n, dx, R, dy, bI, bJ, aL, dz, dA int32
	var bK, dB, aM, dC, aN, dD, dE, dF, aO, aP, aQ, aR, dG, dH, dI, dJ int32
	var dK, dL, S, dM, dN, dO, aS, bL, dP, aT, dQ, bM, aU, T, bN, dR int32
	var bO, o, bP, bQ, bR, U, dS, bS, dT, g, z, A, dU, bT, dV, aV int32
	var dW, dX, dY, dZ, d0, V, d1, d2, d3, d4, B, W, aW, aX, d5, d6 int32
	var d7, d8, d9, ea, eb, X, ec, bU, ed, ee, p, ef, Y, eg, bV, bW int32
	var aY, eh, ei, bX, ej, aZ, ek, a0, el, em, en, a1, a2, a3, a4, eo int32
	var ep, eq, er, es, et, Z, eu, ev, ew, a5, ex, a6, ey, aa, ab, ez int32
	var a7, eA, eB, eC, eD, eE, ac, eF, eG, eH, eI, C, ad, a8, a9, eJ int32
	var eK, eL, eM, eN, eO, eP, ae, eQ, bY, eR, eS, q, eT, af, eU, bZ int32
	var b0, ba, eV, eW, b1, eX, bb, eY, bc, eZ, e0, e1, bd, be, bf, bg int32
	var e2, e3, e4, e5, e6, e7, ag, e8, e9, fa, bh, fb, b2, fc, ah, fd int32
	var bi, fe, D, ff, b3, ai, aj, ak, al, am, an, fg, fh, fi, fj, fk int32
	var fl, d, fm, fn, fo int32
	var fp int64
	e = 0
	b4 = m.G1
	if b4 == 2 {
		goto m
	}
	f = l0
	t = l1
	r = l2
	bj = e
	bk = e
	bl = e
	bm = e
	bn = e
	bo = e
	bp = e
	bq = e
n:
	ck = m.G1
	if ck == 2 {
		goto o
	}
	u = e
p:
	cr = m.G1
	if cr == 0 {
		goto q
	}
	bt = bj
	ao = bk
	h = bn
	ap = bq
r:
	cu = m.G1
	if cu == 0 {
		goto s
	}
	aq = bo
t:
	ar = t
	v = bt
	bu = ao
	bv = bl
	as = bm
	at = bp
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto v
	}
	i = ar
	s = bu
	E = bv
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	j = v
	w = E
	k = as
	F = at
y:
	cy = m.G1
	if cy == 0 {
		goto z
	}
	G = F
A:
	cz = m.G1
	bB = 0
	if base.B2i32(cz == bB)|base.B2i32(u == bB) != 0 {
		goto B
	}
	aG = j
C:
	bG = 0
	dc = m.G1
	if dc == bG {
		aU = G
		T = base.B2i32(bG < aG)
		goto l
	}
	N = aG
	aH = G
D:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(u == 1) != 0 {
		goto E
	}
	aT = N
F:
	dQ = m.G1
	if dQ != 0 {
		goto G
	}
	bM = int32(uint32(aT) >> 31)
H:
	aU = aH
	T = bM
l:
	if T != 0 {
		goto I
	}
	bN = i
J:
	dR = m.G1
	if dR != 0 {
		goto K
	}
	bO = bN
L:
	o = bO
	bP = T
	bQ = w
	bR = k
	U = aU
M:
	dS = m.G1
	if dS == 0 {
		goto N
	}
	g = bP
	z = bQ
	A = bR
O:
	dU = m.G1
	if dU|A == 0 {
		goto P
	}
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(u == 2) != 0 {
		goto Q
	}
	a6 = g
R:
	ey = m.G1
	if ey == 0 {
		goto S
	}
	aa = a6
	ab = A
T:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(u == 3) != 0 {
		goto U
	}
	b2 = aa
V:
	fc = m.G1
	if fc == 0 {
		goto W
	}
	ah = ab
c:
	fd = m.G1
	if fd == 0 {
		goto X
	}
Y:
	D = o
a:
	ff = m.G1
	if ff == 0 {
		goto Z
	}
aa:
	m.StepsLeft = b
	return
m:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 44
	b8 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = b9
	t = cj
	r = ca
	bj = cb
	bk = cc
	bl = cd
	bm = ce
	bn = cf
	bo = cg
	bp = ch
	bq = ci
	goto n
b:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = an
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ap
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 44
	m.StepsLeft = b
	return
o:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	u = cq
	goto p
q:
	br = t<<3 + f
	cs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = t << 1
	bt = bs
	ao = base.B2i32(uint32(r) <= uint32(bs))
	h = ct
	ap = cs
	goto r
s:
	if ao != 0 {
		D = t
		goto a
	}
	aq = h & 1
	goto t
v:
	bw = v | 1
	i = bw
	s = ar
	E = base.B2i32(uint32(r) <= uint32(bw))
	goto w
x:
	if E != 0 {
		o = i
		bP = v
		bQ = E
		bR = as
		U = at
		goto M
	}
	bx = 3
	by = *(*int32)(unsafe.Add(a, uint32(i<<(uint(bx)%32)+f)))
	bz = v + 2
	cx = *(*int32)(unsafe.Add(a, uint32(bz<<(uint(bx)%32)+f)))
	j = cx
	w = bz
	k = by
	F = base.B2i32(by&1 == 0)
	goto y
z:
	if F != 0 {
		N = j
		aH = F
		goto D
	}
	bA = 0
	au = base.B2i32(j&1 == bA)
	if au == bA {
		aU = au
		T = base.B2i32(k < j)
		goto l
	}
	G = au
	goto A
B:
	av = 0
	cA = m.G1
	if cA == 2 {
		goto ab
	}
	x = j
	I = k
	aw = av
	ax = av
ac:
	cJ = m.G1
	if cJ == 2 {
		goto ad
	}
	J = av
ae:
	cQ = m.G1
	bC = 0
	if base.B2i32(cQ == bC)|base.B2i32(J == bC) != 0 {
		goto af
	}
	l = aw
ag:
	cT = m.G1
	if cT != 0 {
		goto ah
	}
	K = base.B2i32(l == 2)
ai:
	cU = m.G1
	if cU == 0 {
		goto aj
	}
	ay = x
ak:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(J == 1) != 0 {
		goto al
	}
	az = ay
am:
	cY = m.G1
	if cY == 0 {
		goto an
	}
	aA = az
ao:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(J == 2) != 0 {
		goto ap
	}
aq:
	c1 = m.G1
	if c1 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	db = m.G1
	if db == 1 {
		ai = i
		aj = j
		ak = w
		al = k
		am = G
		an = 0
		goto b
	}
	aG = aF
	goto C
ab:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 16
	cE = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	cG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	x = cF
	I = cI
	aw = cG
	ax = cH
	goto ac
e:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aE
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aB
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aD
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	aF = 0
	goto d
ad:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	J = cP
	goto ae
af:
	m.StepsLeft = b - 1
	cR = Fn7438(m, x, I)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aB = x
		aC = aw
		aD = ax
		aE = 0
		goto e
	}
	l = cR
	goto ag
ah:
	K = ax
	goto ai
aj:
	if K != 0 {
		aA = x
		goto ao
	}
	bD = 0
	bE = base.B2i32(l&1 == bD)
	if bE != bD {
		ay = bE
		goto ak
	}
	aF = l >> 1
	goto d
al:
	m.StepsLeft = b - 1
	cW = Fn7439(m, l)
	a = m.M
	b = m.StepsLeft
	bF = 1
	cX = m.G1
	if cX == bF {
		aB = ay
		aC = l
		aD = K
		aE = bF
		goto e
	}
	az = cW
	goto am
an:
	aF = az
	goto d
ap:
	m.StepsLeft = b - 1
	Fn4488(m, aA, I, 25240162)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		aB = aA
		aC = l
		aD = K
		aE = 2
		goto e
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aI = 0
	de = m.G1
	if de == 2 {
		goto as
	}
	y = k
	P = N
	aJ = aI
	aK = aI
at:
	dn = m.G1
	if dn == 2 {
		goto au
	}
	Q = aI
av:
	du = m.G1
	bH = 0
	if base.B2i32(du == bH)|base.B2i32(Q == bH) != 0 {
		goto aw
	}
	n = aJ
ax:
	dx = m.G1
	if dx != 0 {
		goto ay
	}
	R = base.B2i32(n == 2)
az:
	dy = m.G1
	if dy == 0 {
		goto aA
	}
	aL = y
aB:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(Q == 1) != 0 {
		goto aC
	}
	aM = aL
aD:
	dC = m.G1
	if dC == 0 {
		goto aE
	}
	aN = aM
aF:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(Q == 2) != 0 {
		goto aG
	}
aH:
	dF = m.G1
	if dF == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bL = 1
	dP = m.G1
	if dP == bL {
		ai = i
		aj = N
		ak = w
		al = k
		am = aH
		an = bL
		goto b
	}
	aT = aS
	goto F
as:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(O)))
	dk = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	y = dj
	P = dm
	aJ = dk
	aK = dl
	goto at
g:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aR
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aO
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aQ
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	aS = 0
	goto f
au:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	Q = dt
	goto av
aw:
	m.StepsLeft = b - 1
	dv = Fn7438(m, y, P)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		aO = y
		aP = aJ
		aQ = aK
		aR = 0
		goto g
	}
	n = dv
	goto ax
ay:
	R = aK
	goto az
aA:
	if R != 0 {
		aN = y
		goto aF
	}
	bI = 0
	bJ = base.B2i32(n&1 == bI)
	if bJ != bI {
		aL = bJ
		goto aB
	}
	aS = n >> 1
	goto f
aC:
	m.StepsLeft = b - 1
	dA = Fn7439(m, n)
	a = m.M
	b = m.StepsLeft
	bK = 1
	dB = m.G1
	if dB == bK {
		aO = aL
		aP = n
		aQ = R
		aR = bK
		goto g
	}
	aM = dA
	goto aD
aE:
	aS = aM
	goto f
aG:
	m.StepsLeft = b - 1
	Fn4488(m, aN, P, 25240162)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		aO = aN
		aP = n
		aQ = R
		aR = 2
		goto g
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bM = aT
	goto H
I:
	bN = w
	goto J
K:
	bO = i
	goto L
N:
	bS = o<<3 + f
	dT = *(*int32)(unsafe.Add(a, uint32(bS)))
	g = dT
	z = bS
	A = base.B2i32(aq == 0)
	goto O
P:
	bT = base.B2i32(g&1 == 0)
	if g&1 == 0 {
		aa = g
		ab = bT
		goto T
	}
	if h < g {
		ah = bT
		goto c
	}
	D = s
	goto a
Q:
	aV = 0
	dW = m.G1
	if dW == 2 {
		goto aJ
	}
	B = h
	W = g
	aW = aV
	aX = aV
aK:
	d5 = m.G1
	if d5 == 2 {
		goto aL
	}
	X = aV
aM:
	ec = m.G1
	bU = 0
	if base.B2i32(ec == bU)|base.B2i32(X == bU) != 0 {
		goto aN
	}
	p = aW
aO:
	ef = m.G1
	if ef != 0 {
		goto aP
	}
	Y = base.B2i32(p == 2)
aQ:
	eg = m.G1
	if eg == 0 {
		goto aR
	}
	aY = B
aS:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(X == 1) != 0 {
		goto aT
	}
	aZ = aY
aU:
	ek = m.G1
	if ek == 0 {
		goto aV
	}
	a0 = aZ
aW:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(X == 2) != 0 {
		goto aX
	}
aY:
	en = m.G1
	if en == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ex = m.G1
	if ex == 1 {
		ai = o
		aj = g
		ak = z
		al = A
		am = U
		an = 2
		goto b
	}
	a6 = a5
	goto R
aJ:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(V)))
	d2 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	B = d1
	W = d4
	aW = d2
	aX = d3
	goto aK
i:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = a4
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a1
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = a3
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 16
	a5 = 0
	goto h
aL:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	X = eb
	goto aM
aN:
	m.StepsLeft = b - 1
	ed = Fn7438(m, B, W)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		a1 = B
		a2 = aW
		a3 = aX
		a4 = 0
		goto i
	}
	p = ed
	goto aO
aP:
	Y = aX
	goto aQ
aR:
	if Y != 0 {
		a0 = B
		goto aW
	}
	bV = 0
	bW = base.B2i32(p&1 == bV)
	if bW != bV {
		aY = bW
		goto aS
	}
	a5 = p >> 1
	goto h
aT:
	m.StepsLeft = b - 1
	ei = Fn7439(m, p)
	a = m.M
	b = m.StepsLeft
	bX = 1
	ej = m.G1
	if ej == bX {
		a1 = aY
		a2 = p
		a3 = Y
		a4 = bX
		goto i
	}
	aZ = ei
	goto aU
aV:
	a5 = aZ
	goto h
aX:
	m.StepsLeft = b - 1
	Fn4488(m, a0, W, 25240162)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		a1 = a0
		a2 = p
		a3 = Y
		a4 = 2
		goto i
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if a6 < 0 {
		ah = A
		goto c
	}
	D = s
	goto a
U:
	a7 = 0
	eA = m.G1
	if eA == 2 {
		goto a0
	}
	C = aa
	ad = h
	a8 = a7
	a9 = a7
a1:
	eJ = m.G1
	if eJ == 2 {
		goto a2
	}
	ae = a7
a3:
	eQ = m.G1
	bY = 0
	if base.B2i32(eQ == bY)|base.B2i32(ae == bY) != 0 {
		goto a4
	}
	q = a8
a5:
	eT = m.G1
	if eT != 0 {
		goto a6
	}
	af = base.B2i32(q == 2)
a7:
	eU = m.G1
	if eU == 0 {
		goto a8
	}
	ba = C
a9:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(ae == 1) != 0 {
		goto ba
	}
	bb = ba
bb:
	eY = m.G1
	if eY == 0 {
		goto bc
	}
	bc = bb
bd:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(ae == 2) != 0 {
		goto be
	}
bf:
	e1 = m.G1
	if e1 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fb = m.G1
	if fb == 1 {
		ai = o
		aj = aa
		ak = z
		al = ab
		am = U
		an = 3
		goto b
	}
	b2 = bh
	goto V
a0:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 16
	eE = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(ac)))
	eG = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	C = eF
	ad = eI
	a8 = eG
	a9 = eH
	goto a1
k:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = bg
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bf
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 16
	bh = 0
	goto j
a2:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	ae = eP
	goto a3
a4:
	m.StepsLeft = b - 1
	eR = Fn7438(m, C, ad)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		bd = C
		be = a8
		bf = a9
		bg = 0
		goto k
	}
	q = eR
	goto a5
a6:
	af = a9
	goto a7
a8:
	if af != 0 {
		bc = C
		goto bd
	}
	bZ = 0
	b0 = base.B2i32(q&1 == bZ)
	if b0 != bZ {
		ba = b0
		goto a9
	}
	bh = q >> 1
	goto j
ba:
	m.StepsLeft = b - 1
	eW = Fn7439(m, q)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	eX = m.G1
	if eX == b1 {
		bd = ba
		be = q
		bf = af
		bg = b1
		goto k
	}
	bb = eW
	goto bb
bc:
	bh = bb
	goto j
be:
	m.StepsLeft = b - 1
	Fn4488(m, bc, ad, 25240162)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bd = bc
		be = q
		bf = af
		bg = 2
		goto k
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if 0 < b2 {
		ah = ab
		goto c
	}
	D = s
	goto a
X:
	fp = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(s<<3+f))) = fp
	bi = o << 1
	fe = base.B2i32(uint32(bi) < uint32(r))
	if uint32(bi) < uint32(r) {
		ar = o
		v = bi
		bu = fe
		bv = z
		as = ah
		at = U
		goto u
	}
	goto Y
Z:
	b3 = D<<3 + f
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b3))) = h
	goto aa
}
func Fn4830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	az = *(*int32)(unsafe.Add(a, _consts[12]))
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
	bw = Fn5614(m, aa)
	a = m.M
	b = m.StepsLeft
	aB = bw
ak:
	m.StepsLeft = b - 1
	Fn5739(m, aB, h)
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
	m.StepsLeft = b - 1
	Z = Fn11127(m)
	a = m.M
	b = m.StepsLeft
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
	bv = *(*int32)(unsafe.Add(a, _consts[13]))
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
	bU = *(*int32)(unsafe.Add(a, _consts[3]))
	C = bU
	goto av
aw:
	m.StepsLeft = b - 1
	bW = Fn3996(m, C, j)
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
	Fn4000(m, e, 0, j, B, e)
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
	cy = Fn10901(m, H, ag, ah, ai, aP)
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
	c6 = Fn10901(m, N, al, am, an, aV)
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
	dG = Fn10901(m, T, ap, aq, ar, a3)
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
	dW = Fn3998(m, a8, V)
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
	d3 = Fn3998(m, a9, c)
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
	d7 = Fn4016(m, au, w)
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
func Fn5013(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, a5, a6, a7, a8, a9, C, ba, bb, bc, bd, e, d, aC, aD, be int32
	var bf, bg, bh, bi, bj, bk, g, bl, bm, Z, v, D, bn, aE, aF, E int32
	var bo, aG, aH, bp, bq, br, bs, bt, aa, bu, bv, bw, q, w, aI, bx int32
	var by, bz, bA, bB, bC, bD, F, bE, aJ, bF, G, aK, bG, aL, bH, bI int32
	var ab, bJ, f, bK, H, bL, bM, bN, bO, aM, bP, ac, bQ, r, bR, bS int32
	var bT, aN, bU, ad, ae, af, bV, bW, bX, bY, bZ, b0, ag, b1, b2, b3 int32
	var I, b4, ah, b5, n, aO, b6, b7, h, b8, b9, ca, aP, cb, ai, cc int32
	var J, cd, ce, cf, aj, cg, s, x, ch, K, ci, cj, ck, cl, cm, cn int32
	var L, co, cp, cq, cr, N, ak, al, am, cs, ct, cu, cv, cw, cx, cy int32
	var cz, aQ, aR, cA, cB, aS, cC, cD, cE, cF, cG, cH, cI, O, cJ, cK int32
	var cL, aT, cM, aU, c, P, o, cN, an, cO, Q, cP, aV, cQ, cR, t int32
	var cS, cT, cU, cV, ao, cW, R, cX, ap, cY, cZ, c0, c1, c2, aq, c3 int32
	var c4, c5, y, S, ar, c6, c7, c8, c9, da, db, dc, T, dd, de, df int32
	var U, V, dg, aW, dh, di, as, dj, z, u, dk, dl, aX, dm, dn, aY int32
	var do, aZ, a0, at, dp, dq, dr, a1, ds, au, av, aw, dt, du, dv, dw int32
	var dx, dy, ax, dz, dA, dB, ay, dC, az, dD, p, W, dE, dF, A, dG int32
	var a2, dH, dI, dJ, aA, dK, aB, dL, a3, dM, dN, a4, B, dO, i, j int32
	var k, l, dP, dQ, dR, dS, dT, dU, X, dV, dW, dX int32
	Y = 0
	a5 = m.G1
	if a5 == 2 {
		goto l
	}
	e = l0
	d = l1
	aC = Y
	aD = Y
m:
	be = m.G1
	if be == 2 {
		goto n
	}
	g = Y
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	v = aC
	D = aD
q:
	bn = m.G1
	if bn|v == 0 {
		goto r
	}
	E = v
s:
	bo = m.G1
	aG = 0
	if base.B2i32(bo == aG)|base.B2i32(g == aG) != 0 {
		goto t
	}
	ah = e
u:
	b5 = m.G1
	if b5 == 0 {
		c = ah
		P = d
		o = E
		goto d
	}
	n = ah
	aO = E
v:
	b6 = m.G1
	if b6 == 0 {
		goto w
	}
	h = aO
x:
	b8 = m.G1
	if b8 == 0 {
		goto y
	}
z:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	ai = n
B:
	cc = m.G1
	if cc == 0 {
		c = ai
		P = d
		o = h
		goto d
	}
	J = ai
C:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	aj = J
E:
	cg = m.G1
	if cg == 0 {
		c = aj
		P = d
		o = h
		goto d
	}
	s = aj
	x = h
e:
	ch = m.G1
	if ch != 0 {
		goto F
	}
	K = D + 12
G:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
	aU = s
I:
	c = aU
	P = K
	o = x
d:
	cN = m.G1
	if cN != 0 {
		goto J
	}
	an = c & 1
K:
	cO = m.G1
	if cO == 0 {
		goto L
	}
	Q = an
M:
	cP = m.G1
	if cP == 0 {
		goto N
	}
	t = Q
O:
	cS = m.G1
	if cS == 0 {
		goto P
	}
Q:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	ao = c
S:
	cW = m.G1
	if cW == 0 {
		B = ao
		goto b
	}
	R = ao
T:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
	az = R
V:
	dD = m.G1
	if dD == 0 {
		B = az
		goto b
	}
	p = az
	W = t
f:
	dE = m.G1
	if dE == 0 {
		goto W
	}
	A = W
X:
	dG = m.G1
	if A != 0 {
		goto Y
	}
	a2 = 1
Z:
	if a2 != 0 {
		goto aa
	}
	aB = A
ab:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 7) != 0 {
		goto ac
	}
	a4 = p
ad:
	B = a4
b:
	dO = m.G1
	if dO == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 16
	a9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	bb = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = ba
	d = bd
	aC = bb
	aD = bc
	goto m
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = l
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(X))) = i
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = D
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	m.StepsLeft = b
	return 0
n:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	g = bk
	goto o
p:
	bm = m.G0
	Z = bm - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = d
	v = e & 1
	D = Z
	goto q
r:
	if e == 0 {
		s = e
		x = v
		goto e
	}
	if e&2 != 0 {
		s = e
		x = v
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = base.B2i32(aE&31 != 10)
	if aE&31 != 10 {
		n = e
		aO = aF
		goto v
	}
	E = aF
	goto s
t:
	aH = 0
	bp = m.G1
	if bp == 2 {
		goto af
	}
	q = e
	w = d
	aI = aH
ag:
	bx = m.G1
	if bx == 2 {
		goto ah
	}
	F = aH
ai:
	bE = m.G1
	aJ = 1
	bF = m.G1
	if bF != 0 {
		goto aj
	}
	G = base.B2i32(q&aJ == 0)
ak:
	if G != 0 {
		goto al
	}
	aK = aJ
am:
	if aK != 0 {
		goto an
	}
	f = q
ao:
	bK = m.G1
	if bK != 0 {
		goto ap
	}
	H = base.B2i32(f == 0)
aq:
	bL = m.G1
	if bL == 0 {
		goto ar
	}
as:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(F == 1) != 0 {
		goto at
	}
	ac = f
au:
	bQ = m.G1
	if bQ == 0 {
		goto av
	}
	r = ac
g:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(F == 2) != 0 {
		goto aw
	}
	aN = r
ax:
	bU = m.G1
	if bU == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		i = e
		j = d
		k = E
		l = 0
		goto a
	}
	ah = I
	goto u
af:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 12
	bt = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(aa)))
	bv = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	q = bu
	w = bw
	aI = bv
	goto ag
h:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = af
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ae
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	I = 0
	goto c
ah:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	F = bD
	goto ai
aj:
	G = aI
	goto ak
al:
	aK = bE
	goto am
an:
	bG = m.G1
	aL = 0
	if base.B2i32(bG == aL)|base.B2i32(F == aL) != 0 {
		goto az
	}
	ab = q
aA:
	bJ = m.G1
	if bJ == 0 {
		goto aB
	}
	f = ab
	goto ao
az:
	m.StepsLeft = b - 1
	bH = Fn7450(m, q, w, 3697)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		ad = q
		ae = G
		af = 0
		goto h
	}
	ab = bH
	goto aA
aB:
	I = ab
	goto c
ap:
	H = G
	goto aq
ar:
	if H != 0 {
		r = f
		goto g
	}
	if f&2 != 0 {
		r = f
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if bM&31 != 10 {
		r = f
		goto g
	}
	goto as
at:
	m.StepsLeft = b - 1
	bO = Fn4292(m, f, w)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bP = m.G1
	if bP == aM {
		ad = f
		ae = H
		af = aM
		goto h
	}
	ac = bO
	goto au
av:
	I = ac
	goto c
aw:
	m.StepsLeft = b - 1
	bS = Fn7483(m, r, w)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		ad = r
		ae = H
		af = 2
		goto h
	}
	aN = bS
	goto ax
ay:
	I = aN
	goto c
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	h = b7&31 - 4
	goto x
y:
	switch h {
	case 0:
	default:
		s = n
		x = h
		goto e
	case 11:
		J = n
		goto C
	}
	goto z
A:
	m.StepsLeft = b - 1
	ca = Fn7431(m, n, d)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cb = m.G1
	if cb == aP {
		i = n
		j = d
		k = h
		l = aP
		goto a
	}
	ai = ca
	goto B
D:
	m.StepsLeft = b - 1
	ce = Fn8661(m, J, d)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		i = J
		j = d
		k = h
		l = 2
		goto a
	}
	aj = ce
	goto E
F:
	K = d
	goto G
H:
	cj = m.G1
	if cj == 2 {
		goto aC
	}
	N = s
	ak = 3697
	al = 1
	am = K
aD:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto aE
	}
	aQ = 0
aF:
	if base.B2i32(cs == 0)|base.B2i32(aQ == 0) != 0 {
		goto aG
	}
	aS = N
aH:
	cC = m.G1
	if cC == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cM = m.G1
	if cM == 1 {
		i = s
		j = K
		k = x
		l = 3
		goto a
	}
	aU = aT
	goto I
aC:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 16
	cn = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	cp = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = co
	ak = cp
	al = cq
	am = cr
	goto aD
aJ:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = am
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	aT = 0
	goto k
aE:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aQ = cz
	goto aF
aG:
	aR = 1
	m.StepsLeft = b - 1
	cA = Fn10901(m, N, ak, al, am, aR)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == aR {
		goto aJ
	}
	aS = cA
	goto aH
aI:
	aT = aS
	goto k
J:
	an = P
	goto K
L:
	if an != 0 {
		B = c
		goto b
	}
	Q = base.B2i32(c == 0)
	goto M
N:
	if Q != 0 {
		p = c
		W = Q
		goto f
	}
	aV = c & 2
	if aV != 0 {
		p = c
		W = aV
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if cQ&31 == 10 {
		B = c
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	t = cR&31 - 4
	goto O
P:
	switch t {
	case 0:
	default:
		p = c
		W = t
		goto f
	case 11:
		R = c
		goto T
	}
	goto Q
R:
	m.StepsLeft = b - 1
	cU = Fn7445(m, c, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = c
		j = t
		k = o
		l = 4
		goto a
	}
	ao = cU
	goto S
U:
	ap = 0
	cY = m.G1
	if cY == 2 {
		goto aK
	}
	y = R
	S = ap
	ar = ap
aL:
	c6 = m.G1
	if c6 == 2 {
		goto aM
	}
	T = ap
aN:
	dd = m.G1
	if dd == 0 {
		goto aO
	}
	U = y
	V = S
aP:
	dg = m.G1
	aW = 0
	if base.B2i32(dg == aW)|base.B2i32(T == aW) != 0 {
		goto aQ
	}
	as = U
aR:
	dj = m.G1
	if dj == 0 {
		goto aS
	}
	z = as
	u = V
aT:
	dk = m.G1
	dl = m.G1
	if dl != 0 {
		goto aU
	}
	aX = base.B2i32(u+1073741824 < 0)
aV:
	if dk|aX != 0 {
		goto aW
	}
	a0 = 1
	at = u<<(uint(a0)%32) | a0
aX:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(T == 2) != 0 {
		goto aY
	}
	a1 = z
aZ:
	ds = m.G1
	if ds == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dC = m.G1
	if dC == 1 {
		i = R
		j = t
		k = o
		l = 5
		goto a
	}
	az = ay
	goto V
aK:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	y = c3
	S = c5
	ar = c4
	goto aL
j:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aw
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = au
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = ar
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 12
	ay = 0
	goto i
aM:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	T = dc
	goto aN
aO:
	if S != 0 {
		z = y
		u = S
		goto aT
	}
	de = *(*int32)(unsafe.Add(a, uint32(y+12)))
	df = *(*int32)(unsafe.Add(a, uint32(y+16)))
	U = df
	V = de
	goto aP
aQ:
	m.StepsLeft = b - 1
	dh = Fn7484(m, V, U)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		au = U
		av = V
		aw = 0
		goto j
	}
	as = dh
	goto aR
aS:
	ay = as
	goto i
aU:
	aX = ar
	goto aV
aW:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(T == 1) != 0 {
		goto a1
	}
	aZ = u
a2:
	at = aZ
	goto aX
a1:
	m.StepsLeft = b - 1
	dn = Fn4227(m, u)
	a = m.M
	b = m.StepsLeft
	aY = 1
	do = m.G1
	if do == aY {
		au = z
		av = u
		aw = aY
		goto j
	}
	aZ = dn
	goto a2
aY:
	m.StepsLeft = b - 1
	dq = Fn8670(m, z, at, 4164)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		au = z
		av = at
		aw = 2
		goto j
	}
	a1 = dq
	goto aZ
a0:
	ay = a1
	goto i
W:
	dF = *(*int32)(unsafe.Add(a, _consts[63]))
	A = dF
	goto X
Y:
	a2 = dG
	goto Z
aa:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 6) != 0 {
		goto a3
	}
	aA = A
a4:
	dK = m.G1
	if dK == 0 {
		goto a5
	}
a6:
	aB = aA
	goto ab
a3:
	m.StepsLeft = b - 1
	dI = Fn9980(m, 25214537, 5)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		i = p
		j = A
		k = o
		l = 6
		goto a
	}
	aA = dI
	goto a4
a5:
	*(*int32)(unsafe.Add(a, _consts[63])) = aA
	goto a6
ac:
	a3 = 0
	m.StepsLeft = b - 1
	dM = Fn10868(m, p, aB, a3, a3)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = p
		j = aB
		k = o
		l = 7
		goto a
	}
	a4 = dM
	goto ad
ae:
	m.G0 = D + 16
	m.StepsLeft = b
	return B
}
func Fn5150(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cq, cr, cs, ct, cu, F, cv, cw, cx, cy, j, a4, a5, a6, cz int32
	var cA, cB, cC, cD, cE, cF, e, cG, cH, a7, a8, p, cI, k, ak, t int32
	var cJ, a9, al, cK, cL, cM, cN, cO, am, cP, cQ, cR, l, ba, an, cS int32
	var cT, cU, cV, cW, cX, cY, ao, cZ, c0, bb, bc, c1, ap, aq, c2, bd int32
	var ar, c3, c4, o, c5, as, c6, c7, c8, c9, be, da, bf, bg, db, bh int32
	var bi, bj, dc, dd, de, df, dg, dh, at, di, dj, dk, au, dl, d, dm int32
	var dn, u, do, bk, dp, G, dq, dr, ds, dt, du, H, dv, dw, dx, dy int32
	var av, bl, bm, bn, dz, dA, dB, dC, dD, dE, dF, aw, dG, dH, ax, dI int32
	var I, J, ay, K, dJ, bo, dK, dL, L, dM, dN, bp, bq, dO, dP, br int32
	var dQ, bs, bt, dR, bu, bv, dS, dT, dU, dV, dW, dX, N, dY, dZ, d0 int32
	var bw, bx, d1, az, d2, aA, d3, by, v, d4, d5, d6, d7, d8, w, d9 int32
	var ea, eb, ec, ed, O, bz, bA, bB, bC, ee, ef, eg, eh, ei, ej, ek int32
	var P, el, em, bD, bE, bF, aB, en, eo, x, y, z, Q, ep, bG, R int32
	var eq, bH, er, es, A, et, bI, q, bJ, eu, bK, S, ev, ew, bL, ex int32
	var r, ey, aC, ez, T, eA, eB, aD, eC, eD, bM, eE, aE, aF, aG, aH int32
	var eF, eG, eH, eI, eJ, eK, B, eL, eM, eN, bN, eO, U, eP, eQ, eR int32
	var c, eS, V, eT, eU, eV, eW, eX, W, eY, eZ, e0, e1, aI, bO, bP int32
	var bQ, e2, e3, e4, e5, e6, e7, e8, aJ, e9, fa, aK, fb, X, Y, aL int32
	var Z, fc, bR, fd, fe, aa, ff, fg, bS, bT, fh, fi, bU, fj, bV, bW int32
	var fk, bX, bY, fl, fm, fn, fo, fp, fq, ab, fr, fs, ft, bZ, fu, ac int32
	var fv, fw, fx, aM, fy, b0, fz, fA, fB, fC, fD, aN, fE, fF, fG, ad int32
	var aO, b1, fH, fI, fJ, fK, fL, fM, fN, b2, fO, fP, aP, fQ, b3, b4 int32
	var fR, fS, b5, fT, fU, fV, fW, fX, fY, fZ, aQ, f0, f1, f2, b6, f3 int32
	var ae, f4, aR, f5, f6, f7, f8, f9, aS, ga, gb, gc, aT, n, b7, gd int32
	var ge, gf, gg, gh, gi, gj, aU, gk, gl, aV, b8, af, gm, gn, gp, b9 int32
	var gq, gr, aW, gs, ag, gt, ca, gu, cb, gv, cc, gw, cd, ce, cf, gx int32
	var gy, gz, gA, gB, gC, aX, gD, gE, gF, cg, gG, aY, gH, s, gI, gJ int32
	var ch, gK, gL, gM, gN, gO, ah, gP, gQ, gR, gS, aZ, a0, C, ci, gT int32
	var gU, gV, gW, gX, gY, gZ, cj, g0, g1, a1, a2, g2, ck, g3, g4, cl int32
	var g5, g6, g7, g8, g9, ha, hb, ai, hc, hd, he, cm, hf, a3, hg, D int32
	var hh, hi, hj, hk, hl, hm, cn, hn, co, ho, hp, cp, hq, f, g, h int32
	var i, hr, hs, ht, hu, hv, hw, aj, hx, hy, hz int32
	_, _, _ = hi, hl, ho
	E = 0
	cq = m.G1
	if cq == 2 {
		goto s
	}
	j = l0
	a4 = E
	a5 = E
	a6 = E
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
	k = a4
	ak = a5
	t = a6
x:
	cJ = m.G1
	a9 = 0
	if base.B2i32(cJ == a9)|base.B2i32(e == a9) != 0 {
		goto y
	}
	d = ak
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
	bk = 1
D:
	if bk != 0 {
		goto E
	}
	aA = u
F:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	U = aA
H:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	c = U
J:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	ac = k
L:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	aM = ac
N:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
	ae = aM
P:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 7) != 0 {
		goto Q
	}
	aY = ae
R:
	gH = m.G1
	if gH != 0 {
		goto S
	}
	s = base.B2i32(aY&-3 == 0)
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
	a3 = d
X:
	hg = m.G1
	if hg == 0 {
		cn = a3
		goto Y
	}
	D = a3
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
	a4 = cy
	a5 = cw
	a6 = cx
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
	aj = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = f
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = t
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
	a7 = cH - 16
	m.G0 = a7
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
	ak = p
	t = a7
	goto x
f:
	switch j {
	case 0:
		p = 28510356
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
	a8 = 28511836
al:
	p = a8
	goto b
aj:
	p = 28510352
	goto b
ai:
	p = 28510348
	goto b
ak:
	a8 = 28510284
	goto al
y:
	al = 0
	cK = m.G1
	if cK == 2 {
		goto am
	}
	l = j
	ba = al
	an = al
an:
	cS = m.G1
	if cS == 2 {
		goto ao
	}
	ao = al
ap:
	cZ = m.G1
	if cZ == 0 {
		goto aq
	}
	aq = ba
ar:
	c2 = m.G1
	bd = 0
	if base.B2i32(c2 == bd)|base.B2i32(ao == bd) != 0 {
		goto as
	}
	o = aq
at:
	c5 = m.G1
	if c5 != 0 {
		goto au
	}
	as = base.B2i32(o == 0)
av:
	c6 = m.G1
	if c6 == 0 {
		goto aw
	}
ax:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(ao == 1) != 0 {
		goto ay
	}
	bf = o
az:
	bg = bf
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
		h = ak
		i = 0
		goto a
	}
	d = au
	goto z
am:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(am)+4))
	l = cP
	ba = cR
	an = cQ
	goto an
g:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bj
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(at))) = l
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bi
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	au = 0
	goto c
ao:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	ao = cY
	goto ap
aq:
	c0 = base.B2i32(l == 0)
	if l == 0 {
		ap = c0
		goto d
	}
	bb = l & 3
	if bb != 0 {
		ap = bb
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	c1 = base.B2i32(bc&31 != 5)
	if bc&31 != 5 {
		ap = c1
		goto d
	}
	au = l
	goto c
d:
	aq = ap
	goto ar
as:
	ar = 0
	m.StepsLeft = b - 1
	c3 = Fn10868(m, l, 3473, ar, ar)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bh = aq
		bi = an
		bj = ar
		goto g
	}
	o = c3
	goto at
au:
	as = an
	goto av
aw:
	if as != 0 {
		goto h
	}
	if o&3 != 0 {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if c7&31 == 5 {
		bg = o
		goto aA
	}
h:
	goto ax
ay:
	m.StepsLeft = b - 1
	c9 = Fn7627(m, l)
	a = m.M
	b = m.StepsLeft
	be = 1
	da = m.G1
	if da == be {
		bh = o
		bi = as
		bj = be
		goto g
	}
	bf = c9
	goto az
aB:
	au = bg
	goto c
A:
	dn = *(*int32)(unsafe.Add(a, uint32(d+12)))
	u = dn
	goto B
C:
	bk = do
	goto D
E:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 1) != 0 {
		goto aC
	}
	az = u
aD:
	d2 = m.G1
	if d2 == 0 {
		cp = az
		goto ag
	}
	aA = az
	goto F
aC:
	G = 0
	dq = m.G1
	if dq == 2 {
		goto aE
	}
	av = k
	bl = G
	bm = G
	bn = G
aF:
	dz = m.G1
	if dz == 2 {
		goto aG
	}
	aw = G
aH:
	dG = m.G1
	if dG == 0 {
		goto aI
	}
	I = av
	J = bl
	ay = bm
	K = bn
aJ:
	dJ = m.G1
	bo = 0
	if base.B2i32(dJ == bo)|base.B2i32(aw == bo) != 0 {
		goto aK
	}
	L = I
aL:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto aM
	}
	bp = base.B2i32(L == 2)
aN:
	if bp != 0 {
		goto aO
	}
	bq = 1
aP:
	if bq != 0 {
		goto aQ
	}
	bt = J
aR:
	dR = m.G1
	if dR == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bx = 1
	d1 = m.G1
	if d1 == bx {
		f = u
		g = k
		h = d
		i = bx
		goto a
	}
	az = bw
	goto aD
aE:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(H)))
	dw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	av = dv
	bl = dx
	bm = dy
	bn = dw
	goto aF
j:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bv
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bw = 0
	goto i
aG:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aw = dF
	goto aH
aI:
	dH = m.G0
	ax = dH - 16
	m.G0 = ax
	m.StepsLeft = b - 1
	dI = Fn7610(m, av)
	a = m.M
	b = m.StepsLeft
	I = dI
	J = 2
	ay = ax
	K = ax + 15
	goto aJ
aK:
	m.StepsLeft = b - 1
	dK = Fn10593(m, I, K, 4945)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bu = I
		bv = 0
		goto j
	}
	L = dK
	goto aL
aM:
	bp = K
	goto aN
aO:
	bq = dM
	goto aP
aQ:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aw == 1) != 0 {
		goto aT
	}
	bs = J
aU:
	bt = bs
	goto aR
aT:
	m.StepsLeft = b - 1
	dP = Fn9547(m, L)
	a = m.M
	b = m.StepsLeft
	br = 1
	dQ = m.G1
	if dQ == br {
		bu = L
		bv = br
		goto j
	}
	bs = dP
	goto aU
aS:
	m.G0 = ay + 16
	bw = bt
	goto i
G:
	by = 2
	v = 0
	d4 = m.G1
	if d4 == by {
		goto aV
	}
	O = by
	bz = v
	bA = v
	bB = v
	bC = v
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
	x = bz
	y = bA
	z = bB
	Q = bC
a0:
	ep = m.G1
	if ep == 0 {
		goto a1
	}
	R = O
a2:
	eq = m.G1
	bH = 0
	if base.B2i32(eq == bH)|base.B2i32(P == bH) != 0 {
		goto a3
	}
	A = x
a4:
	et = m.G1
	if et == 0 {
		goto a5
	}
	q = R
	bJ = A
a6:
	eu = m.G1
	if eu == 0 {
		goto a7
	}
	S = bJ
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
	aC = y
bc:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(P == 2) != 0 {
		goto bd
	}
	aD = q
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
		f = aA
		g = k
		h = d
		i = 2
		goto a
	}
	U = bN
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
	bz = ed
	bA = ea
	bB = eb
	bC = ec
	goto aW
e:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = aH
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aG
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
	bD = em - 16
	m.G0 = bD
	bE = O + 17
	bF = 24
	if uint32(bF) < uint32(bE) {
		goto bj
	}
	aB = bF
bk:
	m.StepsLeft = b - 1
	en = Fn5787(m, aB)
	a = m.M
	b = m.StepsLeft
	eo = *(*int32)(unsafe.Add(a, _consts[5]))
	x = base.B2i32(en == 0)
	y = aB
	z = bD
	Q = eo
	goto a0
bj:
	aB = bE
	goto bk
a1:
	if x != 0 {
		q = O
		bJ = x
		goto a6
	}
	m.StepsLeft = b - 1
	bG = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bG
	R = bG
	goto a2
a3:
	m.StepsLeft = b - 1
	er = Fn5633(m, R, Q, 5, y)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		aE = R
		aF = x
		aG = y
		aH = 0
		goto e
	}
	A = er
	goto a4
a5:
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(A+16))) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(A+12))) = bI
	bM = A
	goto bh
a7:
	m.StepsLeft = b - 1
	bK = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bK
	S = bK
	goto a8
a9:
	m.StepsLeft = b - 1
	ew = Fn5633(m, S, Q, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bL = 1
	ex = m.G1
	if ex == bL {
		aE = q
		aF = S
		aG = y
		aH = bL
		goto e
	}
	r = ew
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(r+20))) = q
	*(*int64)(unsafe.Add(a, uint32(r+12))) = 0
	aC = r + 16
	goto bc
bd:
	T = 1
	m.StepsLeft = b - 1
	eA = Fn5835(m, T, q, T, T)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == T {
		aE = q
		aF = r
		aG = aC
		aH = 2
		goto e
	}
	aD = eA
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(eD)
	goto bg
bi:
	m.G0 = z + 16
	bN = bM
	goto k
I:
	m.StepsLeft = b - 1
	eQ = Fn9552(m, U, 25333363, 2)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		f = U
		g = k
		h = d
		i = 3
		goto a
	}
	c = eQ
	goto J
K:
	V = 0
	eT = m.G1
	if eT == 2 {
		goto bl
	}
	aI = k
	bO = V
	bP = V
	bQ = V
bm:
	e2 = m.G1
	if e2 == 2 {
		goto bn
	}
	aJ = V
bo:
	e9 = m.G1
	if e9 == 0 {
		goto bp
	}
	X = aI
	Y = bO
	aL = bP
	Z = bQ
bq:
	fc = m.G1
	bR = 0
	if base.B2i32(fc == bR)|base.B2i32(aJ == bR) != 0 {
		goto br
	}
	aa = X
bs:
	ff = m.G1
	fg = m.G1
	if fg != 0 {
		goto bt
	}
	bS = base.B2i32(aa == 2)
bu:
	if bS != 0 {
		goto bv
	}
	bT = 1
bw:
	if bT != 0 {
		goto bx
	}
	bW = Y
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
	ac = bZ
	goto L
bl:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 16
	eX = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(W)))
	eZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aI = eY
	bO = e0
	bP = e1
	bQ = eZ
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
	ab = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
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
	aJ = e8
	goto bo
bp:
	fa = m.G0
	aK = fa - 16
	m.G0 = aK
	m.StepsLeft = b - 1
	fb = Fn7610(m, aI)
	a = m.M
	b = m.StepsLeft
	X = fb
	Y = 2
	aL = aK
	Z = aK + 15
	goto bq
br:
	m.StepsLeft = b - 1
	fd = Fn10593(m, X, Z, 4945)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		bX = X
		bY = 0
		goto m
	}
	aa = fd
	goto bs
bt:
	bS = Z
	goto bu
bv:
	bT = ff
	goto bw
bx:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(aJ == 1) != 0 {
		goto bA
	}
	bV = Y
bB:
	bW = bV
	goto by
bA:
	m.StepsLeft = b - 1
	fi = Fn9547(m, aa)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fj = m.G1
	if fj == bU {
		bX = aa
		bY = bU
		goto m
	}
	bV = fi
	goto bB
bz:
	m.G0 = aL + 16
	bZ = bW
	goto l
M:
	m.StepsLeft = b - 1
	fw = Fn9641(m, c, ac)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		f = c
		g = ac
		h = d
		i = 5
		goto a
	}
	aM = fw
	goto N
O:
	b0 = 0
	fz = m.G1
	if fz == 2 {
		goto bC
	}
	ad = 25404476
	aO = 1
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
	aP = b1
bH:
	fQ = m.G1
	b3 = 0
	if base.B2i32(fQ == b3)|base.B2i32(b2 == b3) != 0 {
		goto bI
	}
	b5 = ad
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
		g = aM
		h = d
		i = 6
		goto a
	}
	ae = b6
	goto P
bC:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 12
	fD = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(aN)))
	fF = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ad = fE
	aO = fF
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
	aQ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ad
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aP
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
	fP = *(*int32)(unsafe.Add(a, _consts[5]))
	aP = fP
	goto bH
bI:
	b4 = 0
	m.StepsLeft = b - 1
	fR = Fn9538(m, aP, ad, aO, b4)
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
	aR = 0
	f5 = m.G1
	if f5 == 2 {
		goto bM
	}
	aT = d
	n = ae
	b7 = aR
bN:
	gd = m.G1
	if gd == 2 {
		goto bO
	}
	aU = aR
bP:
	gk = m.G1
	if gk == 0 {
		goto bQ
	}
	b8 = aR
	af = b7
bR:
	gm = m.G1
	if gm == 0 {
		goto bS
	}
bT:
	gp = m.G1
	b9 = 0
	if base.B2i32(gp == b9)|base.B2i32(aU == b9) != 0 {
		goto bU
	}
	aW = n
bV:
	gs = m.G1
	if gs == 0 {
		goto bW
	}
bX:
	ag = aW
bY:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aU == 1) != 0 {
		goto bZ
	}
	cc = ag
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
		g = ae
		h = d
		i = 7
		goto a
	}
	aY = cg
	goto R
bM:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 12
	f9 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(aS)))
	gb = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aT = ga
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
	aX = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aT
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = af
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
	aU = gj
	goto bP
bQ:
	gl = m.G0
	aV = gl - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = n
	b8 = base.B2i32(n == 0)
	af = aV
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
		ag = n
		goto bY
	}
q:
	goto bT
bU:
	m.StepsLeft = b - 1
	gq = Fn7654(m, n, 5, 25250711, 3377)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		ce = n
		cf = 0
		goto p
	}
	aW = gq
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aW
	goto bX
bZ:
	ca = 0
	m.StepsLeft = b - 1
	gu = Fn9671(m, aT, ag, ca, ca)
	a = m.M
	b = m.StepsLeft
	cb = 1
	gv = m.G1
	if gv == cb {
		ce = ag
		cf = cb
		goto p
	}
	cc = gu
	goto b0
b1:
	m.G0 = af + 16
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
	s = aY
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
	aZ = c
	a0 = 25384892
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
	a2 = ci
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
	a3 = cm
	goto X
b4:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 16
	gO = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(ah)))
	gQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aZ = gP
	a0 = gQ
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
	ai = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = a2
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
	a1 = g1 - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = C
	a2 = a1
	goto b9
ca:
	m.StepsLeft = b - 1
	g3 = Fn9391(m, aZ, a0, C)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto cd
	}
	cl = g3
	goto cb
cc:
	m.G0 = a2 + 16
	cm = cl
	goto r
aa:
	m.StepsLeft = b - 1
	hi = Fn9552(m, c, 25384523, 2)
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
	hl = Fn9641(m, c, D)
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
	ho = Fn9552(m, c, 25332496, co)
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
func Fn5328(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, bG, bH, bI, bJ, bK, C, bL, bM, bN, bO, bP, d, c, aL, q int32
	var r, bQ, bR, bS, bT, bU, bV, bW, e, bX, y, bY, bZ, b0, D, b1 int32
	var aM, b2, aN, s, b3, b4, b5, b6, b7, t, b8, b9, ca, cb, cc, cd int32
	var ce, u, aO, aP, aQ, aR, aS, aT, cf, cg, ch, ci, cj, ck, cl, aU int32
	var cm, cn, aV, co, aW, U, ah, ai, aj, ak, al, cp, aX, cq, cr, E int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, v, cB, cC, cD, aY, cE, g int32
	var cF, aZ, F, V, cG, w, cH, am, cI, cJ, cK, cL, cM, a0, cN, cO int32
	var z, a1, cP, cQ, cR, cS, cT, cU, cV, an, cW, a2, W, a3, cX, X int32
	var cY, a4, cZ, c0, ao, c1, G, a5, c2, c3, ap, c4, c5, a6, c6, a7 int32
	var c7, a8, a9, ba, c8, c9, da, db, dc, dd, bb, de, df, dg, aq, bc int32
	var dh, o, di, dj, dk, A, h, dl, dm, dn, H, f, p, I, do, dp int32
	var ar, as, dq, dr, J, ds, dt, du, dv, dw, dx, dy, dz, Y, dA, dB int32
	var dC, dD, dE, dF, dG, dH, bd, dI, dJ, dK, dL, dM, dN, dO, be, dP int32
	var dQ, dR, dS, dT, bf, dU, bg, dV, Z, dW, dX, dY, dZ, d0, B, bh int32
	var bi, aa, x, at, bj, ab, au, av, aw, d1, d2, K, L, N, O, d3 int32
	var ac, d4, d5, d6, d7, d8, ax, d9, ea, eb, bk, bl, bm, ec, ed, ee int32
	var ef, eg, eh, ei, bn, ej, ek, bo, el, em, ay, az, P, en, aA, eo int32
	var bp, ep, eq, bq, br, er, es, aB, aC, bs, et, aD, bt, bu, eu, bv int32
	var ev, ew, aE, bw, bx, ex, ey, ez, eA, eB, eC, eD, aF, eE, eF, eG int32
	var eH, eI, Q, ad, ae, af, eJ, by, eK, eL, eM, eN, eO, aG, eP, eQ int32
	var eR, R, aH, bz, eS, eT, eU, eV, eW, eX, eY, aI, eZ, e0, ag, bA int32
	var e1, bB, bC, e2, e3, e4, e5, aJ, e6, bD, e7, e8, bE, bF, e9, fa int32
	var fb, fc, fd, fe, aK, ff, fg, fh, fi, fj, i, j, k, l, n, fk int32
	var fl, fm, fn, fo, fp, S, fq, fr, fs int32
	T = 0
	bG = m.G1
	if bG == 2 {
		goto n
	}
	d = l0
	c = l1
	aL = T
	q = T
	r = T
o:
	bQ = m.G1
	if bQ == 2 {
		goto p
	}
	e = T
q:
	bX = m.G1
	if bX != 0 {
		goto r
	}
	y = base.B2i32(c == 0)
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	D = y
u:
	b1 = m.G1
	if D != 0 {
		goto v
	}
	aM = 1
w:
	if aM != 0 {
		goto x
	}
	ab = c
	au = D
	av = q
	aw = r
y:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(e == 7) != 0 {
		goto z
	}
A:
	K = ab
	L = au
	N = av
	O = aw
b:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 8) != 0 {
		goto B
	}
C:
	eI = m.G1
	if eI == 0 {
		goto D
	}
	Q = K
	ad = L
	ae = N
	af = O
c:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 9) != 0 {
		goto E
	}
F:
	fj = m.G1
	if fj == 0 {
		goto G
	}
	m.StepsLeft = b
	return
n:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	bM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d = bL
	c = bP
	aL = bM
	q = bN
	r = bO
	goto o
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = n
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = l
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 20
	m.StepsLeft = b
	return
p:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	e = bW
	goto q
r:
	y = aL
	goto s
t:
	if y != 0 {
		Q = c
		ad = y
		ae = q
		af = r
		goto c
	}
	if c&3 != 0 {
		Q = c
		ad = y
		ae = q
		af = r
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bZ&31 != 3 {
		Q = c
		ad = y
		ae = q
		af = r
		goto c
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	D = base.B2i32(b0&1 == 0)
	goto u
v:
	aM = b1
	goto w
x:
	b2 = m.G1
	aN = 0
	if base.B2i32(b2 == aN)|base.B2i32(e == aN) != 0 {
		goto H
	}
	g = D
I:
	cF = m.G1
	if cF == 0 {
		goto J
	}
	F = q
	V = r
K:
	cG = m.G1
	if cG == 0 {
		goto L
	}
	w = V
M:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 1) != 0 {
		goto N
	}
	o = F
O:
	di = m.G1
	if di == 0 {
		goto P
	}
Q:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
S:
	A = o
	h = w
d:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 3) != 0 {
		goto T
	}
U:
	dn = m.G1
	if dn == 0 {
		goto V
	}
	f = c
	p = g
	I = A
W:
	do = m.G1
	if do == 0 {
		goto X
	}
	as = I
Y:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 4) != 0 {
		goto Z
	}
aa:
	J = as
e:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	bg = J
ac:
	dV = m.G1
	if dV == 0 {
		goto ad
	}
	Z = bg
ae:
	dW = m.G1
	if dW == 0 {
		goto af
	}
ag:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
f:
	dZ = m.G1
	if dZ == 0 {
		goto ai
	}
	ab = f
	au = p
	av = Z
	aw = h
	goto y
H:
	s = 0
	b3 = m.G1
	if b3 == 2 {
		goto aj
	}
	u = d
	aO = s
	aP = s
	aQ = s
	aR = s
	aS = s
	aT = s
ak:
	cf = m.G1
	if cf == 2 {
		goto al
	}
	aU = s
am:
	cm = m.G1
	if cm == 0 {
		goto an
	}
	U = aO
	ah = aP
	ai = aQ
	aj = aR
	ak = aS
	al = aT
ao:
	cp = m.G1
	aX = 0
	if base.B2i32(cp == aX)|base.B2i32(aU == aX) != 0 {
		goto ap
	}
	E = U
aq:
	cs = m.G1
	if cs == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cE = m.G1
	if cE == 1 {
		i = c
		j = D
		k = q
		l = r
		n = 0
		goto a
	}
	g = aY
	goto I
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 28
	b7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+24))
	u = b8
	aO = b9
	aP = ce
	aQ = ca
	aR = cb
	aS = cc
	aT = cd
	goto ak
as:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = ah
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 28
	aY = 0
	goto h
al:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aU = cl
	goto am
an:
	cn = *(*int32)(unsafe.Add(a, uint32(u+8)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	co = *(*int32)(unsafe.Add(a, uint32(u+12)))
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	U = aW & 2097152
	ah = aW & 524288
	ai = cn
	aj = aV & 7
	ak = int32(uint32(aV)>>3) & 1
	al = co
	goto ao
ap:
	m.StepsLeft = b - 1
	cq = Fn10817(m, ai, aj, ak, al, ah, U)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto as
	}
	E = cq
	goto aq
ar:
	ct = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if ct != 2 {
		goto at
	}
au:
	aY = E
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 2
	cu = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cu & -1048577
	goto au
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	F = aZ
	V = base.B2i32(aZ == 2)
	goto K
L:
	if V != 0 {
		A = F
		h = V
		goto d
	}
	w = g + 4
	goto M
N:
	am = 0
	cI = m.G1
	if cI == 2 {
		goto av
	}
	z = F
	a1 = am
aw:
	cP = m.G1
	if cP == 2 {
		goto ax
	}
	an = am
ay:
	cW = m.G1
	if cW == 0 {
		goto az
	}
	W = a1
	a3 = am
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
	X = W
aC:
	cY = m.G1
	a4 = 0
	if base.B2i32(cY == a4)|base.B2i32(an == a4) != 0 {
		goto aD
	}
	ao = z
aE:
	c1 = m.G1
	if c1 == 0 {
		goto aF
	}
	G = ao
	a5 = X
aG:
	c2 = m.G1
	if c2 == 0 {
		goto aH
	}
	ap = a5
aI:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(an == 1) != 0 {
		goto aJ
	}
	a7 = G
aK:
	c7 = m.G1
	if c7 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bc = 1
	dh = m.G1
	if dh == bc {
		i = c
		j = g
		k = F
		l = w
		n = bc
		goto a
	}
	o = aq
	goto O
av:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(a0)))
	cO = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	z = cN
	a1 = cO
	goto aw
i:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ba
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	aq = 0
	goto g
ax:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	an = cV
	goto ay
az:
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	W = a2
	a3 = a2 & 32768
	goto aA
aB:
	if a3 != 0 {
		G = z
		a5 = W
		goto aG
	}
	X = int32(uint32(W)>>16) & 15
	goto aC
aD:
	m.StepsLeft = b - 1
	cZ = Fn5988(m, z, X)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		a8 = z
		a9 = X
		ba = 0
		goto i
	}
	ao = cZ
	goto aE
aF:
	aq = ao
	goto g
aH:
	c3 = *(*int32)(unsafe.Add(a, uint32(G+28)))
	ap = c3
	goto aI
aJ:
	m.StepsLeft = b - 1
	c5 = Fn5988(m, G, ap)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c6 = m.G1
	if c6 == a6 {
		a8 = G
		a9 = ap
		ba = a6
		goto i
	}
	a7 = c5
	goto aK
aL:
	aq = a7
	goto g
P:
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	if o == 0 {
		A = o
		h = w
		goto d
	}
	if o&3 != 0 {
		A = o
		h = w
		goto d
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5638(m, g, o)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		i = c
		j = g
		k = o
		l = w
		n = 2
		goto a
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn5290(m, g, c)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = c
		j = g
		k = A
		l = h
		n = 3
		goto a
	}
	goto U
V:
	H = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if H == 2 {
		K = H
		L = g
		N = A
		O = h
		goto b
	}
	f = H
	p = H & 3
	I = base.B2i32(H == 0)
	goto W
X:
	if I != 0 {
		J = I
		goto e
	}
	if p != 0 {
		J = I
		goto e
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	ar = dp & 8
	if ar != 0 {
		J = ar
		goto e
	}
	as = ar
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn10594(m, f)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		i = f
		j = p
		k = as
		l = h
		n = 4
		goto a
	}
	goto aa
ab:
	dt = m.G1
	if dt == 2 {
		goto aM
	}
	Y = f
aN:
	dA = m.G1
	dB = m.G1
	if dB == 2 {
		goto aO
	}
	bd = 0
aP:
	if base.B2i32(dA == 0)|base.B2i32(bd == 0) != 0 {
		goto aQ
	}
aR:
	dJ = m.G1
	if dJ == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dU = m.G1
	if dU == 1 {
		i = f
		j = p
		k = J
		l = h
		n = 5
		goto a
	}
	bg = bf
	goto ac
aM:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	Y = dz
	goto aN
aT:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + be
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = Y
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + be
	bf = 0
	goto j
aO:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bd = dH
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn8350(m, Y)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aT
	}
	goto aR
aS:
	bf = Y
	goto j
ad:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = f
	Z = base.B2i32(f == 0)
	goto ae
af:
	if Z != 0 {
		goto f
	}
	if p != 0 {
		goto f
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5638(m, d, f)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		i = f
		j = p
		k = Z
		l = h
		n = 6
		goto a
	}
	goto f
ai:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	B = d0
	bh = p
	bi = h
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = B | 1048576
	if aa == B {
		K = B
		L = bh
		N = aa
		O = bi
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	at = base.B2i32(x == B)
	if x == B {
		goto aV
	}
	bj = x
aW:
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if at == 0 {
		B = x
		bh = x
		bi = at
		goto aU
	}
	K = x
	L = x
	N = aa
	O = at
	goto b
aV:
	bj = aa
	goto aW
z:
	m.StepsLeft = b - 1
	Fn5290(m, d, ab)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		i = ab
		j = au
		k = av
		l = aw
		n = 7
		goto a
	}
	goto A
B:
	ac = 0
	d4 = m.G1
	if d4 == 2 {
		goto aX
	}
	bk = ac
	bl = ac
	bm = ac
aY:
	ec = m.G1
	if ec == 2 {
		goto aZ
	}
	bn = ac
a0:
	ej = m.G1
	if ej == 0 {
		goto a1
	}
	ay = bk
	az = bl
	P = bm
a2:
	en = m.G1
	if en == 0 {
		goto a3
	}
	aA = az
a4:
	eo = m.G1
	bp = 0
	if base.B2i32(eo == bp)|base.B2i32(bn == bp) != 0 {
		goto a5
	}
k:
	eq = m.G1
	if eq == 0 {
		goto a6
	}
l:
	eH = m.G1
	if eH == 1 {
		i = K
		j = L
		k = N
		l = O
		n = 8
		goto a
	}
	goto C
aX:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 12
	d8 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ea = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	bk = d9
	bl = ea
	bm = eb
	goto aY
a7:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = ay
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = P
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 12
	goto l
aZ:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bn = ei
	goto a0
a1:
	ek = m.G0
	bo = ek - 16
	m.G0 = bo
	el = *(*int32)(unsafe.Add(a, _consts[12]))
	em = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = em
	az = el
	P = bo
	goto a2
a3:
	if az != 0 {
		goto k
	}
	aA = P + 12
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn11470(m, aA)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto a7
	}
	goto k
a6:
	bq = *(*int32)(unsafe.Add(a, uint32(ay+716)))
	br = bq + 20
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bq+16))))
	if er&1 == 0 {
		goto a8
	}
	aB = br
a9:
	aC = aB + 4
	bs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bs != 0 {
		goto ba
	}
bb:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = bx
	ex = *(*int32)(unsafe.Add(a, _consts[12]))
	if ex == bx {
		goto bc
	}
bd:
	m.G0 = P + 16
	goto l
a8:
	es = *(*int32)(unsafe.Add(a, uint32(br)))
	aB = es
	goto a9
ba:
	et = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = et
	bt = 0
	bu = bs
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aD)))
	bv = eu + 4
	ev = *(*int32)(unsafe.Add(a, uint32(bv)))
	if ev != 10 {
		goto bf
	}
	aE = bu
bg:
	bw = bt + 1
	if uint32(bw) < uint32(aE) {
		aD = aD + 4
		bt = bw
		bu = aE
		goto be
	}
	goto bb
bf:
	*(*int32)(unsafe.Add(a, uint32(bv))) = 10
	ew = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = ew
	goto bg
bc:
	m.StepsLeft = b - 1
	Fn11474(m, P+12)
	a = m.M
	b = m.StepsLeft
	goto bd
D:
	m.StepsLeft = b
	return
E:
	by = 0
	eK = m.G1
	if eK == 2 {
		goto bh
	}
	R = Q
	aH = 3
	bz = by
bi:
	eS = m.G1
	if eS == 2 {
		goto bj
	}
	aI = by
bk:
	eZ = m.G1
	e0 = m.G1
	if e0 != 0 {
		goto bl
	}
	ag = base.B2i32(R != 10)
bm:
	if ag != 0 {
		goto bn
	}
	bA = 1
bo:
	if bA != 0 {
		goto bp
	}
bq:
	e4 = m.G1
	if e4 == 0 {
		goto br
	}
	aJ = ag
bs:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(aI == 1) != 0 {
		goto bt
	}
bu:
	e8 = m.G1
	if e8 == 0 {
		goto bv
	}
bw:
	fi = m.G1
	if fi == 1 {
		i = Q
		j = ad
		k = ae
		l = af
		n = 9
		goto a
	}
	goto F
bh:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 12
	eO = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(aG)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	R = eP
	aH = eQ
	bz = eR
	goto bi
m:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = bF
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = R
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bE
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 12
	goto bw
bj:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	aI = eY
	goto bk
bl:
	ag = bz
	goto bm
bn:
	bA = eZ
	goto bo
bp:
	e1 = m.G1
	bB = 0
	if base.B2i32(e1 == bB)|base.B2i32(aI == bB) != 0 {
		goto bx
	}
by:
	e3 = m.G1
	if e3 == 0 {
		goto bz
	}
	goto bq
bx:
	bC = 0
	m.StepsLeft = b - 1
	Fn5098(m, 25280938, bC)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		bE = ag
		bF = bC
		goto m
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	m.StepsLeft = b - 1
	e5 = Fn5112(m, R)
	a = m.M
	b = m.StepsLeft
	aJ = e5
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5111(m, R, aJ, aH)
	a = m.M
	b = m.StepsLeft
	bD = 1
	e7 = m.G1
	if e7 == bD {
		bE = aJ
		bF = bD
		goto m
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5802(m *base.Module) int32 {
	a := m.M
	var d, q, e, g, f, h, r, b, s, c, t, u, i, v, w, x int32
	var y, j, z, k, A, l, n, o, p, B int32
	d = 0
	q = m.G0
	e = q - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[12]))
	if g == d {
		goto b
	}
	b = g
c:
	if b != 0 {
		goto d
	}
e:
	c = b
a:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if t == 1 {
		goto f
	}
g:
	if c == 0 {
		goto h
	}
	j = c + 328
i:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	k = z
j:
	l = k
k:
	n = 16
	o = l + n
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	B = p | 8
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(B)
	m.G0 = e + n
	return p << 28 >> 31 & 6
l:
	A = *(*int32)(unsafe.Add(a, uint32(b+328)))
	l = A
	goto k
b:
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if h == 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b = r
	goto c
d:
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	if s == 0 {
		goto l
	}
	goto e
f:
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	i = u + 616
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v != 0 {
		j = i
		goto i
	}
	goto g
h:
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(w+32)))
	y = *(*int32)(unsafe.Add(a, uint32(x+328)))
	k = y
	goto j
}
func Fn6200(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a8, a9, ba, bb, bc, j, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var c, aP, aQ, D, E, F, G, H, I, bm, bn, bo, bp, bq, br, bs int32
	var o, bt, aR, p, q, bu, ag, aS, aT, aU, aV, e, f, J, d, r int32
	var aW, g, L, bv, bw, K, bx, by, aX, bz, N, l, n, bA, aY, bB int32
	var bC, h, bD, ah, O, bE, aZ, bF, a0, bG, bH, P, bI, ai, aj, bJ int32
	var bK, ak, bL, bM, a1, s, Q, a2, R, bN, a3, S, a4, al, am, an int32
	var bO, a5, ao, ap, aq, ar, as, at, au, bP, T, bQ, bR, bS, bT, bU int32
	var bV, U, bW, bX, bY, bZ, av, aw, ax, ay, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, a6, a7, b8, b9, ca, cb, cc, cd, ce, cf, cg, V, ch, ci int32
	var cj, ck, W, X, Y, Z, aa, ab, ac, ad, cl, az, aA, aB, aC, aD int32
	var aE, aF, aG, cm, cn, ae, co, cp, cq, af, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, cr, cs, ct, t, u, v, w, x, y, z, A, B, C, cu int32
	var cv, cw, cx, cy, cz, k, cA, cB, cC int32
	_ = b8
	i = 0
	a8 = m.G1
	if a8 == 2 {
		goto f
	}
	c = l0
	aP = i
	aQ = i
	D = i
	E = i
	F = i
	G = i
	H = i
	I = i
g:
	bm = m.G1
	if bm == 2 {
		goto h
	}
	o = i
i:
	bt = m.G1
	if bt == 0 {
		goto j
	}
	p = aP
	q = aQ
k:
	bu = m.G1
	if bu == 0 {
		goto l
	}
	aT = q
	aU = E
	aV = F
	e = G
	f = H
m:
	J = p
	d = aT
	r = D
	aW = aU
	g = aV
	L = I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = m.G1
	if bv == 0 {
		goto o
	}
	K = aW
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	N = J
	l = K
	n = L
r:
	bA = m.G1
	aY = 0
	if base.B2i32(bA == aY)|base.B2i32(o == aY) != 0 {
		goto s
	}
	h = N
t:
	bD = m.G1
	if bD == 0 {
		goto u
	}
	O = r
v:
	bE = m.G1
	if O != 0 {
		goto w
	}
	aZ = 1
x:
	if aZ != 0 {
		goto y
	}
z:
	bH = m.G1
	if bH != 0 {
		goto A
	}
	P = base.B2i32(h == 0)
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	aj = P
D:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(o == 2) != 0 {
		goto E
	}
F:
	ak = aj
c:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	a1 = h
H:
	s = a1
	Q = ak
	a2 = l
	R = n
I:
	bN = m.G1
	if bN == 0 {
		goto J
	}
	al = d
	am = a2
	an = g
K:
	bO = m.G1
	if bO == 0 {
		W = s
		X = al
		Y = Q
		Z = am
		aa = an
		ab = e
		ac = f
		ad = R
		goto b
	}
	a5 = s
	ao = al
	ap = Q
	aq = am
	ar = an
	as = e
	at = f
	au = R
L:
	bP = m.G1
	if bP != 0 {
		goto M
	}
	T = c + 16
N:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(o == 3) != 0 {
		goto O
	}
P:
	W = T
	X = ao
	Y = ap
	Z = aq
	aa = ar
	ab = as
	ac = at
	ad = au
b:
	cl = m.G1
	if cl == 0 {
		goto Q
	}
	az = W
	aA = X
	aB = Y
	aC = Z
	aD = aa
	aE = ab
	aF = ac
	aG = ad
R:
	cm = m.G1
	if cm == 0 {
		goto S
	}
	ae = c
T:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(o == 4) != 0 {
		goto U
	}
V:
	cq = m.G1
	if cq == 0 {
		goto W
	}
	af = ae
	aH = az
	aI = aA
	aJ = aB
	aK = aC
	aL = aD
	aM = aE
	aN = aF
	aO = aG
d:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(o == 5) != 0 {
		goto X
	}
Y:
	ct = m.G1
	if ct == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	be = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = bd
	aP = bl
	aQ = be
	D = bf
	E = bg
	F = bh
	G = bi
	H = bj
	I = bk
	goto g
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = C
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = B
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 36
	m.StepsLeft = b
	return 0
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	o = bs
	goto i
j:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	p = aR
	q = aR & 32768
	goto k
l:
	if q != 0 {
		a5 = p
		ao = q
		ap = D
		aq = E
		ar = F
		as = G
		at = H
		au = I
		goto L
	}
	if p&983040 == 0 {
		W = p
		X = q
		Y = D
		Z = E
		aa = F
		ab = G
		ac = H
		ad = I
		goto b
	}
	if p&15728640 == 0 {
		W = p
		X = q
		Y = D
		Z = E
		aa = F
		ab = G
		ac = H
		ad = I
		goto b
	}
	ag = 0
	aS = base.B2i32(c&3 == ag)
	aT = c + 20
	aU = aS
	aV = ag
	e = aS & base.B2i32(c != ag)
	f = c + 16
	goto m
o:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g+f))))
	K = base.B2i32(bw == 0)
	goto p
q:
	if K != 0 {
		s = J
		Q = r
		a2 = K
		R = L
		goto I
	}
	if J&32768 != 0 {
		az = J
		aA = d
		aB = r
		aC = K
		aD = g
		aE = e
		aF = f
		aG = L
		goto R
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = d + 4
	bz = *(*int32)(unsafe.Add(a, uint32(aX)))
	N = bz
	l = aX
	n = by
	goto r
s:
	m.StepsLeft = b - 1
	bB = Fn11067(m, N)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		t = c
		u = N
		v = d
		w = r
		x = l
		y = g
		z = e
		A = f
		B = n
		C = 0
		goto a
	}
	h = bB
	goto t
u:
	if e == 0 {
		af = c
		aH = h
		aI = d
		aJ = r
		aK = l
		aL = g
		aM = e
		aN = f
		aO = n
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&2048 != 0 {
		af = c
		aH = h
		aI = d
		aJ = ah
		aK = l
		aL = g
		aM = e
		aN = f
		aO = n
		goto d
	}
	O = base.B2i32(ah&16415 != 16389)
	goto v
w:
	aZ = bE
	goto x
y:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(o == 1) != 0 {
		goto aa
	}
ab:
	goto z
aa:
	m.StepsLeft = b - 1
	Fn9551(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bG = m.G1
	if bG == a0 {
		t = c
		u = h
		v = d
		w = O
		x = l
		y = g
		z = e
		A = f
		B = n
		C = a0
		goto a
	}
	goto ab
A:
	P = O
	goto B
C:
	if P != 0 {
		ak = P
		goto c
	}
	ai = h & 3
	if ai != 0 {
		ak = ai
		goto c
	}
	aj = ai
	goto D
E:
	m.StepsLeft = b - 1
	Fn5638(m, c, h)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		t = c
		u = h
		v = d
		w = aj
		x = l
		y = g
		z = e
		A = f
		B = n
		C = 2
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = bM
	goto H
J:
	a3 = d + 8
	S = g + 1
	a4 = base.B2i32(uint32(S) < uint32(int32(uint32(s)>>20)&15))
	if uint32(S) < uint32(int32(uint32(s)>>20)&15) {
		J = s
		d = a3
		r = Q
		aW = a4
		g = S
		L = R
		goto n
	}
	al = a3
	am = a4
	an = S
	goto K
M:
	T = a5
	goto N
O:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	av = T
	aw = 3076
	ax = 3077
	ay = c
ad:
	b0 = m.G1
	b1 = m.G1
	if b1 == 2 {
		goto ae
	}
	a6 = 0
af:
	if base.B2i32(b0 == 0)|base.B2i32(a6 == 0) != 0 {
		goto ag
	}
ah:
	ca = m.G1
	if ca == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ck = m.G1
	if ck == 1 {
		t = c
		u = T
		v = ao
		w = ap
		x = aq
		y = ar
		z = as
		A = at
		B = au
		C = 3
		goto a
	}
	goto P
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	bX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	av = bW
	aw = bX
	ax = bY
	ay = bZ
	goto ad
ai:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(V))) = av
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ay
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	goto e
ae:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	a6 = b7
	goto af
ag:
	a7 = 1
	m.StepsLeft = b - 1
	b8 = Fn9437(m, av, aw, ax, ay, a7)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == a7 {
		goto ai
	}
	goto ah
Q:
	m.StepsLeft = b
	return c
S:
	cn = *(*int32)(unsafe.Add(a, _consts[65]))
	ae = cn
	goto T
U:
	m.StepsLeft = b - 1
	Fn5068(m, ae, 25231762, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		t = ae
		u = az
		v = aA
		w = aB
		x = aC
		y = aD
		z = aE
		A = aF
		B = aG
		C = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	Fn5212(m, af)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		t = af
		u = aH
		v = aI
		w = aJ
		x = aK
		y = aL
		z = aM
		A = aN
		B = aO
		C = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aQ, aR, aS, aT, aU, j, aV, aW, aX, aY, aZ, a0, a1, w, Q int32
	var p, n, x, ao, q, a2, a3, a4, a5, a6, a7, a8, d, a9, ba, ap int32
	var e, bb, aq, bc, bd, c, be, y, bf, bg, bh, bi, bj, z, bk, bl int32
	var bm, bn, R, ar, as, at, bo, bp, bq, br, bs, bt, bu, S, bv, bw int32
	var T, U, bx, au, V, av, aw, ax, by, ay, r, W, s, A, X, B int32
	var bz, bA, az, bB, bC, bD, aA, aB, Y, C, Z, bE, D, aa, ab, bF int32
	var aC, bG, bH, aD, bI, aE, ac, bJ, ad, aF, bK, aG, E, bL, aH, aI int32
	var aJ, aK, bM, bN, bO, bP, bQ, bR, F, bS, bT, bU, t, aL, bV, G int32
	var bW, H, o, bX, bY, bZ, I, b0, J, b1, b2, b3, aM, b4, K, k int32
	var b5, b6, b7, L, b8, u, aN, b9, ca, ae, af, cb, cc, N, cd, ce int32
	var cf, aO, ag, ah, cg, ch, O, ci, cj, ck, aP, ai, aj, cl, cm, P int32
	var cn, co, cp, ak, al, am, cq, cr, an, cs, ct, cu, f, g, h, i int32
	var cv, cw, cx, cy, cz, cA, l, cB, cC, cD int32
	v = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	w = l0
	Q = l1
	p = l2
	n = l3
	x = v
	ao = v
	q = v
h:
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	d = v
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	e = ao
l:
	bb = m.G1
	aq = 0
	if base.B2i32(bb == aq)|base.B2i32(d == aq) != 0 {
		goto m
	}
	c = w
n:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	G = x
p:
	bW = m.G1
	if bW == 0 {
		goto q
	}
	H = G
	o = q
r:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
	I = H
t:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	J = I
v:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
	aM = J
x:
	b4 = m.G1
	if b4 == 0 {
		goto y
	}
	K = aM
	k = o
z:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(d == 4) != 0 {
		goto A
	}
	L = K
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	ae = L
	af = k
D:
	cb = m.G1
	if cb == 0 {
		goto E
	}
	N = c
F:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
H:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	aO = N
	ag = ae
	ah = af
J:
	cg = m.G1
	if cg == 0 {
		goto K
	}
	O = aO
L:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(d == 6) != 0 {
		goto M
	}
N:
	ck = m.G1
	if ck == 0 {
		goto O
	}
	aP = O
	ai = ag
	aj = ah
P:
	cl = m.G1
	if cl == 0 {
		goto Q
	}
	P = aP
R:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 7) != 0 {
		goto S
	}
T:
	cp = m.G1
	if cp == 0 {
		goto U
	}
	ak = P
	al = ai
	am = aj
d:
	cq = m.G1
	if cq == 0 {
		goto V
	}
	an = ak
W:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(d == 8) != 0 {
		goto X
	}
Y:
	cu = m.G1
	if cu == 0 {
		goto Z
	}
	m.StepsLeft = b
	return
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = aV
	Q = a1
	p = aW
	n = aX
	x = aY
	ao = aZ
	q = a0
	goto h
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = i
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = h
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 28
	m.StepsLeft = b
	return
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	d = a8
	goto j
k:
	ba = m.G0
	ap = ba - 16
	m.G0 = ap
	e = ap
	goto l
m:
	m.StepsLeft = b - 1
	bc = Fn6639(m, w)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		f = w
		g = x
		h = q
		i = 0
		goto a
	}
	c = bc
	goto n
o:
	y = 0
	bf = m.G1
	if bf == 2 {
		goto aa
	}
	R = c
	ar = y
	as = y
	at = y
ab:
	bo = m.G1
	if bo == 2 {
		goto ac
	}
	S = y
ad:
	bv = m.G1
	if bv == 0 {
		goto ae
	}
	T = ar
	U = at
af:
	bx = m.G1
	if U != 0 {
		goto ag
	}
	au = 1
ah:
	if au == 0 {
		E = T
		goto c
	}
	V = R
	av = T
	aw = as
	ax = U
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = m.G1
	if by == 0 {
		goto aj
	}
	s = V
	A = av
	X = aw
	B = ax
ak:
	bz = m.G1
	if bz == 0 {
		goto al
	}
am:
	bA = m.G1
	az = 0
	if base.B2i32(bA == az)|base.B2i32(S == az) != 0 {
		goto an
	}
ao:
	bC = m.G1
	if bC == 0 {
		goto ap
	}
aq:
	bD = m.G1
	if bD == 0 {
		goto ar
	}
	Y = A
	C = X
	Z = B
as:
	bE = m.G1
	if bE == 0 {
		goto at
	}
	ab = Y
au:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(S == 1) != 0 {
		goto av
	}
aw:
	bH = m.G1
	if bH == 0 {
		goto ax
	}
	aD = ab
ay:
	bI = m.G1
	if bI == 0 {
		goto az
	}
	aG = aD
aA:
	E = aG
c:
	bL = m.G1
	if bL == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aL = 1
	bV = m.G1
	if bV == aL {
		f = c
		g = x
		h = q
		i = aL
		goto a
	}
	G = t
	goto p
aa:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	bl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	R = bk
	ar = bl
	as = bn
	at = bm
	goto ab
e:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aK
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aI
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	t = 0
	goto b
ac:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	S = bu
	goto ad
ae:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(R+8))))
	T = 1
	U = bw & 128
	goto af
ag:
	au = bx
	goto ah
aj:
	ay = 0
	r = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if r == 2 {
		E = ay
		goto c
	}
	if r == 0 {
		goto aC
	}
	if r&3 != 0 {
		goto aD
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if W&2048 != 0 {
		goto aE
	}
	s = r
	A = ay
	X = W
	B = W&31 - 5
	goto ak
aC:
	t = 1
	goto b
aD:
	t = 1
	goto b
aE:
	t = 1
	goto b
al:
	switch B {
	case 0:
		E = A
		goto c
	default:
	case 7:
		goto aq
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn5109(m, s, 25218980)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aH = A
		aI = X
		aJ = B
		aK = 0
		goto e
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	aA = *(*int32)(unsafe.Add(a, uint32(s+16)))
	aB = aA & -2
	Y = aB
	C = aA
	Z = aB
	goto as
at:
	D = Y
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 27754672 {
		aD = D
		goto ay
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if aa != 0 {
		D = aa
		goto aF
	}
	ab = aa
	goto au
av:
	m.StepsLeft = b - 1
	Fn5108(m, Z, 27754672)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bG = m.G1
	if bG == aC {
		aH = ab
		aI = C
		aJ = Z
		aK = aC
		goto e
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	aE = s + 20
	ac = 1
	if C&ac == 0 {
		goto aG
	}
	ad = aE
aH:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ad+8))))
	bK = base.B2i32(aF&128 == 0)
	if aF&128 == 0 {
		V = ad
		av = ac
		aw = C
		ax = bK
		goto ai
	}
	aG = ac
	goto aA
aG:
	bJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	ad = bJ
	goto aH
aB:
	t = E
	goto b
q:
	if G != 0 {
		ae = G
		af = q
		goto D
	}
	H = e + 12
	o = e + 8
	goto r
s:
	m.StepsLeft = b - 1
	bY = Fn6629(m, c, H, o)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		f = c
		g = H
		h = o
		i = 2
		goto a
	}
	I = bY
	goto t
u:
	if I == 0 {
		aO = c
		ag = I
		ah = o
		goto J
	}
	J = e + 4
	goto v
w:
	m.StepsLeft = b - 1
	b2 = Fn6629(m, c, J, e)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		f = c
		g = J
		h = o
		i = 3
		goto a
	}
	aM = b2
	goto x
y:
	K = e + 12
	k = e + 8
	goto z
A:
	m.StepsLeft = b - 1
	b6 = Fn6629(m, c, K, k)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		f = c
		g = K
		h = k
		i = 4
		goto a
	}
	L = b6
	goto B
C:
	if L == 0 {
		aP = c
		ai = L
		aj = k
		goto P
	}
	u = p + n
	if uint32(u) < uint32(p) {
		ak = c
		al = u
		am = k
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b9 = base.B2i32(uint32(aN) < uint32(u))
	if uint32(aN) < uint32(u) {
		ak = b9
		al = u
		am = k
		goto d
	}
	if n == 0 {
		goto f
	}
	if n == 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryFill(m, p+ca, Q, n)
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return
E:
	cc = *(*int32)(unsafe.Add(a, _consts[66]))
	N = cc
	goto F
G:
	m.StepsLeft = b - 1
	Fn5068(m, N, 25376786, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		f = N
		g = ae
		h = af
		i = 5
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ch = *(*int32)(unsafe.Add(a, _consts[67]))
	O = ch
	goto L
M:
	m.StepsLeft = b - 1
	Fn5068(m, O, 25377082, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		f = O
		g = ag
		h = ah
		i = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cm = *(*int32)(unsafe.Add(a, _consts[67]))
	P = cm
	goto R
S:
	m.StepsLeft = b - 1
	Fn5068(m, P, 25377177, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		f = P
		g = ai
		h = aj
		i = 7
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cr = *(*int32)(unsafe.Add(a, _consts[60]))
	an = cr
	goto W
X:
	m.StepsLeft = b - 1
	Fn5068(m, an, 25376260, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		f = an
		g = al
		h = am
		i = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn5068(m, L, 25218787, an)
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
	b1 = Fn7465(m, z, ar)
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
	Fn5068(m, P, 25218787, aB)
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
	c4 = Fn7465(m, C, aG)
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
	dm = Fn6711(m, E)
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
	dr = *(*int32)(unsafe.Add(a, _consts[60]))
	H = dr
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5068(m, H, 25376443, 0)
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
	dw = *(*int32)(unsafe.Add(a, _consts[60]))
	I = dw
	goto W
X:
	m.StepsLeft = b - 1
	Fn5068(m, I, 25376418, 0)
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
	dB = *(*int32)(unsafe.Add(a, _consts[60]))
	af = dB
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5068(m, af, 25376211, 0)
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
func Fn6802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bb, bc, bd, be, bf, l, bg, bh, bi, bj, bk, bl, bm, bn, d int32
	var c, e, aA, aB, aC, aD, C, bo, bp, bq, br, bs, bt, bu, f, bv int32
	var bw, af, bx, aE, D, R, g, E, by, aF, aG, S, T, bz, aH, F int32
	var bA, bB, bC, bD, bE, v, bF, bG, bH, bI, bJ, bK, bL, ag, G, ah int32
	var aI, aJ, U, V, bM, bN, bO, bP, bQ, bR, bS, W, bT, bU, aK, X int32
	var Y, bV, bW, Z, bX, aL, aM, bY, bZ, H, b0, aN, aa, b1, aO, b2 int32
	var aP, b3, w, b4, aQ, b5, aR, ai, aj, b6, b7, b8, ak, b9, al, am int32
	var an, ao, ap, ca, cb, cc, cd, ce, cf, x, cg, ch, ci, aS, cj, aT int32
	var ab, ac, ck, aU, cl, cm, I, cn, aV, co, h, i, j, cp, cq, cr int32
	var y, cs, aW, J, ad, ct, aq, ar, cu, cv, as, cw, cx, z, A, cy int32
	var cz, cA, k, cB, cC, cD, K, L, N, O, P, Q, cE, cF, cG, at int32
	var cH, cI, aX, au, cJ, av, aY, cK, aZ, cL, a0, a1, a2, a3, aw, a4 int32
	var cM, a5, cN, cO, cP, cQ, cR, a6, cS, cT, ax, a7, cU, cV, cW, cX int32
	var cY, cZ, c0, a8, c1, c2, ae, c3, ay, az, c4, a9, c5, c6, c7, c8 int32
	var c9, da, db, dc, ba, dd, de, df, dg, dh, n, o, p, q, r, s int32
	var t, di, dj, dk, dl, dm, dn, u, do, dp, dq int32
	B = 0
	bb = m.G1
	if bb == 2 {
		goto g
	}
	d = l0
	c = l1
	e = l2
	aA = B
	aB = B
	aC = B
	aD = B
	C = B
h:
	bo = m.G1
	if bo == 2 {
		goto i
	}
	f = B
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	D = aA
	R = aB
	g = aC
	E = aD
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	S = D
	T = R
n:
	bz = m.G1
	aH = 0
	if base.B2i32(bz == aH)|base.B2i32(f == aH) != 0 {
		goto o
	}
	aT = S
p:
	ab = aT
	ac = T
q:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	cm = m.G1
	if cm != 0 {
		goto t
	}
	I = base.B2i32(c == 2)
u:
	cn = m.G1
	if cn == 0 {
		goto v
	}
	h = ac
	i = g
	j = C
w:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	y = I
y:
	cs = m.G1
	if cs == 0 {
		goto z
	}
	J = c
	ad = e
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	ar = ad
C:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	as = ar
d:
	cw = m.G1
	if cw == 0 {
		goto F
	}
	z = as
	A = y
G:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	k = J
I:
	cB = m.G1
	if cB == 0 {
		goto J
	}
K:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	K = k
	L = z
	N = A
	O = h
	P = i
	Q = j
b:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 6) != 0 {
		goto N
	}
	at = K
O:
	cH = m.G1
	if cH == 0 {
		goto P
	}
	a0 = at
	a1 = L
	a2 = N
	a3 = O
	aw = P
	a4 = Q
Q:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 32
	bf = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = bg
	c = bn
	e = bh
	aA = bi
	aB = bj
	aC = bk
	aD = bl
	C = bm
	goto h
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = t
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 32
	m.StepsLeft = b
	return 0
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	f = bu
	goto j
k:
	bw = m.G0
	af = bw - 16
	m.G0 = af
	bx = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	aE = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	D = af
	R = base.B2i32(255 < uint32(aE))
	g = aE
	E = af
	goto l
m:
	if R == 0 {
		goto U
	}
	if 1073741824 <= uint32(g) {
		a0 = c
		a1 = e
		a2 = D
		a3 = R
		aw = g
		a4 = C
		goto Q
	}
	S = g << 2
	T = E + 12
	goto n
U:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	aF = (g<<2 + 15) & -16
	aG = D - aF
	m.G0 = aG
	ab = aG
	ac = aF
	goto q
o:
	F = 0
	bA = m.G1
	if bA == 2 {
		goto V
	}
	ag = T
	G = S
	ah = 1
	aI = F
	aJ = F
	U = F
	V = F
W:
	bM = m.G1
	if bM == 2 {
		goto X
	}
	W = F
Y:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
	X = aI
	Y = aJ
aa:
	bV = m.G1
	if bV == 0 {
		goto ab
	}
	Z = ag
ac:
	bX = m.G1
	aL = 0
	if base.B2i32(bX == aL)|base.B2i32(W == aL) != 0 {
		goto ad
	}
ae:
	bZ = m.G1
	if bZ == 0 {
		goto af
	}
	H = Z
ag:
	b0 = m.G1
	if b0 == 0 {
		goto ah
	}
	aa = X
ai:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(W == 1) != 0 {
		goto aj
	}
	w = aa
ak:
	b4 = m.G1
	if b4 == 0 {
		goto al
	}
	ai = U
	aj = V
am:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(W == 2) != 0 {
		goto an
	}
	ak = H
ao:
	b9 = m.G1
	if b9 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cj = m.G1
	if cj == 1 {
		n = c
		o = e
		p = S
		q = T
		r = g
		s = C
		t = 0
		goto a
	}
	aT = aS
	goto p
V:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 28
	bE = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ag = bF
	G = bL
	ah = bG
	aI = bH
	aJ = bI
	U = bJ
	V = bK
	goto W
c:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ap
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(x))) = al
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = ao
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 28
	aS = 0
	goto e
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	W = bS
	goto Y
Z:
	bU = m.G0
	aK = bU - 16
	m.G0 = aK
	X = base.B2i32(0 <= G)
	Y = aK
	goto aa
ab:
	if X != 0 {
		H = ag
		goto ag
	}
	bW = *(*int32)(unsafe.Add(a, _consts[60]))
	Z = bW
	goto ac
ad:
	aM = 0
	m.StepsLeft = b - 1
	Fn5068(m, Z, 25357078, aM)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		al = Z
		am = X
		an = U
		ao = V
		ap = aM
		goto c
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	aN = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aN
	aa = aN
	goto ai
aj:
	aO = 0
	m.StepsLeft = b - 1
	b2 = Fn5630(m, aa, aO, 32794, 1610612736, aO, 16)
	a = m.M
	b = m.StepsLeft
	aP = 1
	b3 = m.G1
	if b3 == aP {
		al = H
		am = aa
		an = U
		ao = V
		ap = aP
		goto c
	}
	w = b2
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5640(m, w)
	a = m.M
	b = m.StepsLeft
	aQ = w + 12
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(b5)
	aR = w + 4
	*(*int64)(unsafe.Add(a, uint32(aR))) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = w
	ai = aQ
	aj = aR
	goto am
an:
	m.StepsLeft = b - 1
	b7 = Fn5807(m, G)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		al = H
		am = w
		an = ai
		ao = aj
		ap = 2
		goto c
	}
	ak = b7
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = G
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ah)
	m.G0 = Y + 16
	aS = ak
	goto e
r:
	m.StepsLeft = b - 1
	Fn6803(m, d, ab)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cl = m.G1
	if cl == aU {
		n = c
		o = e
		p = ab
		q = ac
		r = g
		s = C
		t = aU
		goto a
	}
	goto s
t:
	I = ab
	goto u
v:
	if I != 0 {
		K = c
		L = e
		N = I
		O = ac
		P = g
		Q = C
		goto b
	}
	aV = d + 32
	co = *(*int32)(unsafe.Add(a, uint32(aV)))
	h = d + 44
	i = aV
	j = co
	goto w
x:
	m.StepsLeft = b - 1
	cq = Fn9506(m, c)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		n = c
		o = e
		p = I
		q = h
		r = i
		s = j
		t = 2
		goto a
	}
	y = cq
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if e == 2 {
		goto aq
	}
	aW = e
ar:
	J = aW
	ad = base.B2i32(y == 0)
	goto A
aq:
	aW = c
	goto ar
B:
	if ad != 0 {
		as = ad
		goto d
	}
	aq = y & 3
	if aq != 0 {
		as = aq
		goto d
	}
	ar = aq
	goto C
D:
	m.StepsLeft = b - 1
	Fn5638(m, j, y)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		n = J
		o = ar
		p = y
		q = h
		r = i
		s = j
		t = 3
		goto a
	}
	goto E
F:
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	z = d + 48
	A = cx
	goto G
H:
	m.StepsLeft = b - 1
	cz = Fn9506(m, J)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		n = J
		o = z
		p = A
		q = h
		r = i
		s = j
		t = 4
		goto a
	}
	k = cz
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	if k == 0 {
		K = k
		L = z
		N = A
		O = h
		P = i
		Q = j
		goto b
	}
	if k&3 != 0 {
		K = k
		L = z
		N = A
		O = h
		P = i
		Q = j
		goto b
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn5638(m, A, k)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		n = k
		o = z
		p = A
		q = h
		r = i
		s = j
		t = 5
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	cF = Fn6796(m, d, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		n = K
		o = L
		p = N
		q = O
		r = P
		s = Q
		t = 6
		goto a
	}
	at = cF
	goto O
P:
	cI = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(cI+20))) = aX
	au = E + 12
	cJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if cJ == aX {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = aY
	if av == aY {
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(av+8)))
	aZ = av + 4
	cL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 0
	m.StepsLeft = b - 1
	Fn5832(m, cL, cK)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = E + 16
	m.StepsLeft = b
	return at
R:
	a5 = 0
	cN = m.G1
	if cN == 2 {
		goto as
	}
	ax = aw
	a7 = a5
at:
	cU = m.G1
	if cU == 2 {
		goto au
	}
	a8 = a5
av:
	c1 = m.G1
	if c1 == 0 {
		goto aw
	}
	ay = ax
	az = a7
ax:
	c4 = m.G1
	a9 = 0
	if base.B2i32(c4 == a9)|base.B2i32(a8 == a9) != 0 {
		goto ay
	}
az:
	c6 = m.G1
	if c6 == 0 {
		goto aA
	}
aB:
	dg = m.G1
	if dg == 1 {
		n = a0
		o = a1
		p = a2
		q = a3
		r = aw
		s = a4
		t = 7
		goto a
	}
	goto S
as:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(a6)))
	cT = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ax = cS
	a7 = cT
	goto at
aC:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ay
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = az
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	goto aB
au:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a8 = c0
	goto av
aw:
	c2 = m.G0
	ae = c2 - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 4
	c3 = *(*int32)(unsafe.Add(a, _consts[60]))
	ay = c3
	az = ae
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5068(m, ay, 25350251, az)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aC
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aJ, aK, aL, aM, aN, g, aO, aP, aQ, aR, aS, aT, aU, c, B int32
	var C, D, ab, ac, E, aV, aW, aX, aY, aZ, a0, a1, ad, a2, ae, r int32
	var s, k, a3, F, l, a4, af, t, a5, ag, ah, G, H, I, a6, a7 int32
	var J, K, L, N, a8, ai, h, a9, ba, bb, bc, bd, d, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, n, u, O, o, aj, ak, al, am, an, bn int32
	var bo, bp, bq, br, bs, bt, v, bu, bv, P, ao, bw, Q, bx, ap, R int32
	var S, w, T, U, by, aq, ar, bz, bA, f, bB, bC, x, bD, bE, as int32
	var bF, bG, bH, bI, bJ, bK, bL, V, W, X, bM, bN, bO, bP, bQ, bR int32
	var e, bS, bT, bU, bV, bW, bX, bY, at, i, au, av, bZ, aw, b0, b1 int32
	var ax, Y, ay, az, aA, aB, b2, b3, aC, b4, b5, Z, aD, y, p, b6 int32
	var b7, aE, aF, aG, b8, aH, b9, ca, aa, z, cb, cc, cd, ce, cf, cg int32
	var j, ch, ci, cj int32
	var A, aI int64
	q = 0
	aJ = m.G1
	if aJ == 2 {
		goto j
	}
	c = l0
	B = l1
	C = l2
	D = l3
	ab = q
	ac = q
	E = q
k:
	aV = m.G1
	if aV == 2 {
		goto l
	}
	ad = q
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	J = B
	K = ab
	L = ac
	N = E
o:
	a8 = m.G1
	ai = 0
	if base.B2i32(a8 == ai)|base.B2i32(ad == ai) != 0 {
		goto p
	}
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
	at = N
s:
	i = K
	au = L
	av = at
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aO
	B = aU
	C = aP
	D = aQ
	ab = aR
	ac = aS
	E = aT
	goto k
v:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = N
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 28
	m.StepsLeft = b
	return 0
l:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	ad = a1
	goto m
n:
	if c == 0 {
		goto w
	}
	ae = c
	r = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	k = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if k == 0 {
		t = -1
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s+24)))
	F = a3
	l = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a4 == B {
		goto z
	}
	af = l + 1
	if k != af {
		F = F + 4
		l = af
		goto y
	}
	t = -1
e:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+86))))
	if a5&32 == 0 {
		goto A
	}
	ag = r + 1
	ah = *(*int32)(unsafe.Add(a, uint32(s+104)))
	if ah != 0 {
		ae = ah
		r = ag
		goto x
	}
	G = ag
	H = t
	I = k
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6 - -64)))
	J = a7
	K = G
	L = H
	N = I
	goto o
w:
	G = 0
	H = -1
	I = E
	goto f
z:
	if 0 <= l {
		i = r
		au = l
		av = k
		goto t
	}
	t = l
	goto e
A:
	G = r + 1
	H = t
	I = k
	goto f
p:
	h = 0
	a9 = m.G1
	if a9 == 2 {
		goto B
	}
	n = c
	u = J
	O = 25340496
	o = h
	aj = h
	ak = h
	al = h
	am = h
	an = h
C:
	bn = m.G1
	if bn == 2 {
		goto D
	}
	v = h
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
	R = aj
	S = ak
	w = al
	T = am
	U = an
G:
	by = m.G1
	aq = 0
	if base.B2i32(by == aq)|base.B2i32(v == aq) != 0 {
		goto H
	}
	f = o
I:
	bB = m.G1
	if bB == 0 {
		goto J
	}
	x = u
K:
	bD = m.G1
	if bD == 0 {
		goto L
	}
M:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(v == 1) != 0 {
		goto N
	}
a:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(v == 2) != 0 {
		goto O
	}
P:
	bI = m.G1
	if bI == 0 {
		goto b
	}
Q:
	bJ = m.G1
	if bJ == 0 {
		goto R
	}
b:
	bL = m.G1
	if bL == 0 {
		goto S
	}
g:
	bV = m.G1
	if bV == 1 {
		goto v
	}
	goto q
B:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 36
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
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = be
	u = bm
	O = bf
	o = bg
	aj = bh
	ak = bi
	al = bj
	am = bk
	an = bl
	goto C
c:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = X
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = U
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 36
	goto g
D:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	v = bt
	goto E
F:
	bv = m.G0
	P = bv - 16
	m.G0 = P
	ao = n + 8
	bw = *(*int32)(unsafe.Add(a, uint32(ao)))
	Q = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.StepsLeft = b - 1
	bx = Fn7141(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = o
	if Q != 6 {
		goto T
	}
	ap = 0
U:
	R = Q
	S = P
	w = ao
	T = ap
	U = bx
	goto G
T:
	ap = Q
	goto U
H:
	ar = 0
	m.StepsLeft = b - 1
	bz = Fn5067(m, T, U, u, -1, ar, O, o)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		V = u
		W = o
		X = ar
		goto c
	}
	f = bz
	goto I
J:
	switch R {
	case 0:
		goto Q
	default:
		goto b
	case 2:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = f
	x = base.B2i32(f == 0)
	goto K
L:
	if x != 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn5638(m, n, f)
	a = m.M
	b = m.StepsLeft
	as = 1
	bF = m.G1
	if bF == as {
		V = x
		W = f
		X = as
		goto c
	}
	goto a
O:
	m.StepsLeft = b - 1
	Fn5300(m, f)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		V = x
		W = f
		X = 2
		goto c
	}
	goto P
R:
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 6
	goto b
S:
	m.G0 = S + 16
	goto g
r:
	bX = *(*int32)(unsafe.Add(a, 4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	at = bY
	goto s
u:
	if i == 0 {
		y = c
		goto h
	}
	if i&1 != 0 {
		goto V
	}
	Y = c
	ay = i
W:
	if i == 1 {
		y = Y
		goto h
	}
	az = Y
	aA = ay
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(az+aB)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+104)))
	aC = *(*int32)(unsafe.Add(a, uint32(b3+aB)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+86))))
	if b4&32 != 0 {
		goto Y
	}
	Z = 0
Z:
	aD = aA - 2
	if aD != 0 {
		az = Z
		aA = aD
		goto X
	}
	y = Z
h:
	p = *(*int32)(unsafe.Add(a, uint32(y+4)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+86))))
	if b6&32 != 0 {
		goto aa
	}
ab:
	aE = 0
	A = *(*int64)(unsafe.Add(a, uint32(p+16)))
	aF = base.I32_wrap_i64(A)
	aI = A & 1
	if aI == 0 {
		goto ac
	}
	aG = p + 17
ad:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if b8&64 == 0 {
		z = aE
		goto d
	}
	aH = av - au
	b9 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if aI == 0 {
		goto ae
	}
	if A&16384 == 0 {
		aa = 0
		goto i
	}
	aa = base.I32_wrap_i64(int64(uint64(A)>>40))&255 - 1
i:
	if aH != b9-aa {
		z = aE
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aH
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	z = 1
d:
	m.StepsLeft = b
	return z
V:
	aw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+86))))
	if b0&32 != 0 {
		goto af
	}
	ax = 0
ag:
	Y = ax
	ay = i - 1
	goto W
af:
	b1 = *(*int32)(unsafe.Add(a, uint32(aw+104)))
	ax = b1
	goto ag
Y:
	b5 = *(*int32)(unsafe.Add(a, uint32(aC+104)))
	Z = b5
	goto Z
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(p+108)))
	if b7 != y {
		z = 0
		goto d
	}
	goto ab
ac:
	aG = aF
	goto ad
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	aa = ca
	goto i
}
func Fn7036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aW = Fn6795(m, d, r)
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
	aZ = Fn8800(m, y, h, ar, ar)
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
	a5 = Fn7634(m, c)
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
	Fn8350(m, B)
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
	bC = *(*int32)(unsafe.Add(a, _consts[65]))
	C = bC
	goto A
B:
	m.StepsLeft = b - 1
	Fn5068(m, C, 25276012, 0)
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
	bH = *(*int32)(unsafe.Add(a, _consts[65]))
	T = bH
	goto F
G:
	m.StepsLeft = b - 1
	Fn5068(m, T, 25279427, 0)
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
func Fn7225(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bm, bn, bo, bp, bq, j, br, bs, bt, bu, bv, bw, d, aF, aG int32
	var aH, ag, e, bx, by, bz, bA, bB, bC, bD, f, bE, bF, aI, ah, ai int32
	var P, bG, bH, aJ, bI, bJ, aK, bK, bL, aL, Q, c, aj, bM, aM, R int32
	var k, y, bN, aN, aO, bO, bP, bQ, S, bR, T, bS, z, bT, bU, bV int32
	var bW, bX, U, bY, bZ, b0, b1, aP, aQ, V, aR, b2, b3, b4, b5, b6 int32
	var b7, b8, l, b9, aS, aT, ak, ca, W, n, al, cb, aU, cc, aV, cd int32
	var ce, A, cf, cg, aW, ch, am, ci, aX, cj, an, o, ck, aY, cl, cm int32
	var aZ, cn, ao, B, co, cp, cq, g, cr, cs, ct, cu, cv, cw, cx, ap int32
	var cy, C, D, E, cz, cA, cB, cC, cD, cE, X, cF, cG, cH, a0, a1 int32
	var cI, aq, cJ, a2, a3, cK, cL, a4, ar, as, cM, cN, Y, cO, a5, Z int32
	var aa, ab, cP, cQ, cR, F, a6, at, cS, a7, G, cT, H, cU, cV, cW int32
	var cX, cY, ac, cZ, c0, c1, c2, a8, a9, ad, ba, c3, c4, c5, c6, c7 int32
	var c8, c9, p, da, bb, bc, au, db, ae, q, av, dc, bd, dd, be, de int32
	var df, I, dg, dh, bf, di, aw, dj, bg, dk, ax, r, dl, bh, dm, dn int32
	var bi, do, ay, J, dp, dq, dr, h, ds, dt, du, dv, dw, dx, dy, az int32
	var dz, K, L, N, dA, dB, dC, dD, dE, dF, af, dG, dH, dI, bj, dJ int32
	var O, dK, dL, dM, aA, dN, bk, aB, aC, aD, aE, dO, dP, dQ, bl, s int32
	var t, u, v, w, dR, dS, dT, dU, dV, dW, x, dX, dY, dZ int32
	_, _, _, _ = cs, cv, dt, dw
	i = 0
	bm = m.G1
	if bm == 2 {
		goto l
	}
	d = l0
	aF = i
	aG = i
	aH = i
	ag = i
	e = i
m:
	bx = m.G1
	if bx == 2 {
		goto n
	}
	f = i
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	Q = aF
	c = aG
	aj = aH
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	R = Q
	k = aj
	y = ag
s:
	bN = m.G1
	aN = 0
	if base.B2i32(bN == aN)|base.B2i32(f == aN) != 0 {
		goto t
	}
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	S = R
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	T = S
y:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	aq = k
A:
	cJ = m.G1
	if cJ == 0 {
		goto B
	}
	a2 = T
	a3 = aq
C:
	cK = m.G1
	if cK == 0 {
		goto D
	}
	a4 = a2
	ar = a3
	as = y
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
	Y = a4
G:
	cO = m.G1
	if cO == 0 {
		goto H
	}
	Z = Y
	aa = ar
	ab = as
I:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
K:
	cR = m.G1
	if cR == 0 {
		goto a
	}
	F = Z
	a6 = aa
	at = ab
L:
	cS = m.G1
	if cS == 0 {
		goto M
	}
	G = a6
N:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	O = at
P:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	aA = F
R:
	dN = m.G1
	if dN == 0 {
		goto S
	}
	aB = aA
	aC = G
	aD = O
	aE = e
T:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
a:
	dQ = m.G1
	if dQ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = br
	aF = bv
	aG = bw
	aH = bs
	ag = bt
	e = bu
	goto m
b:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = w
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 24
	m.StepsLeft = b
	return 0
n:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	f = bD
	goto o
p:
	bF = m.G0
	aI = 16
	ah = bF - aI
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d+12)))
	P = *(*int32)(unsafe.Add(a, uint32(d+aI)))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if bG&12288 != 4096 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bH&12288 != 4096 {
		goto e
	}
	aJ = 16
	bI = *(*int32)(unsafe.Add(a, uint32(P+aJ)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ai+aJ)))
	if bI != bJ {
		goto e
	}
	aK = 12
	bK = *(*int32)(unsafe.Add(a, uint32(P+aK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ai+aK)))
	if bK == bL {
		aL = 6
		goto W
	}
e:
	aL = 0
W:
	Q = aL
	c = ah
	aj = P
	goto q
r:
	if Q != 0 {
		a4 = Q
		ar = aj
		as = ag
		goto E
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	R = c + 8
	k = c + 4
	y = c + 12
	goto s
t:
	aO = 0
	m.StepsLeft = b - 1
	Fn7274(m, d, aO, R, k, y)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		s = R
		t = k
		u = y
		v = e
		w = aO
		goto b
	}
	goto u
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = base.B2i32(bQ == 0)
	goto w
x:
	if S != 0 {
		a2 = S
		a3 = k
		goto C
	}
	T = d + 20
	goto y
z:
	z = 0
	bT = m.G1
	if bT == 2 {
		goto X
	}
	aP = z
	aQ = z
	V = z
	aR = z
Y:
	b2 = m.G1
	if b2 == 2 {
		goto Z
	}
	l = z
aa:
	b9 = m.G1
	if b9 == 0 {
		goto ab
	}
	W = aP
	n = aQ
	al = aR
ac:
	cb = m.G1
	if n != 0 {
		goto ad
	}
	aU = 1
ae:
	if aU != 0 {
		goto af
	}
	aX = W
ag:
	cj = m.G1
	if cj == 0 {
		goto ah
	}
	ao = aX
	B = V
ai:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(l == 2) != 0 {
		goto aj
	}
	g = ao
ak:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(l == 3) != 0 {
		goto al
	}
am:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 4) != 0 {
		goto an
	}
ao:
	cx = m.G1
	if cx == 0 {
		goto ap
	}
aq:
	ap = g
f:
	cy = m.G1
	if cy == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = 1
	cI = m.G1
	if cI == a1 {
		s = T
		t = k
		u = y
		v = e
		w = a1
		goto b
	}
	aq = a0
	goto A
X:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aP = bY
	aQ = b1
	V = bZ
	aR = b0
	goto Y
c:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = E
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(X))) = C
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = al
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	a0 = 0
	goto g
Z:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	l = b8
	goto aa
ab:
	aS = m.G0
	aT = 4096
	ak = aS - aT
	m.G0 = ak
	m.StepsLeft = b - 1
	ca = Fn12540(m, ak, aT)
	a = m.M
	b = m.StepsLeft
	W = aS
	n = ca
	al = ak
	goto ac
ad:
	aU = cb
	goto ae
af:
	cc = m.G1
	aV = 0
	if base.B2i32(cc == aV)|base.B2i32(l == aV) != 0 {
		goto as
	}
	A = W
at:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(l == 1) != 0 {
		goto au
	}
	am = A
av:
	ci = m.G1
	if ci == 0 {
		ap = am
		goto f
	}
	aX = am
	goto ag
as:
	m.StepsLeft = b - 1
	cd = Fn10569(m)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		C = W
		D = V
		E = 0
		goto c
	}
	A = cd
	goto at
au:
	m.StepsLeft = b - 1
	cg = Fn5286(m, 2617, A, 2618, A)
	a = m.M
	b = m.StepsLeft
	aW = 1
	ch = m.G1
	if ch == aW {
		C = A
		D = V
		E = aW
		goto c
	}
	am = cg
	goto av
ah:
	m.StepsLeft = b - 1
	an = Fn12711(m, n)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, _consts[68]))
	if o == 0 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if an != ck {
		goto h
	}
	aY = o + 16
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if cl&32 != 0 {
		goto aw
	}
	aZ = aY
ax:
	m.StepsLeft = b - 1
	cn = Fn12360(m, aZ, n, an)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		ap = o
		goto f
	}
h:
	ao = o
	B = an
	goto ai
aw:
	cm = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cm
	goto ax
aj:
	m.StepsLeft = b - 1
	cp = Fn9529(m, n, B)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		C = ao
		D = B
		E = 2
		goto c
	}
	g = cp
	goto ak
al:
	m.StepsLeft = b - 1
	cs = Fn9587(m, g)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		C = g
		D = B
		E = 3
		goto c
	}
	goto am
an:
	m.StepsLeft = b - 1
	cv = Fn8351(m, g)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		C = g
		D = B
		E = 4
		goto c
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, _consts[68])) = g
	goto aq
ar:
	m.G0 = al + 4096
	a0 = ap
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(T))) = aq
	goto a
D:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cL == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 6
	goto a
F:
	cN = *(*int32)(unsafe.Add(a, uint32(d+20)))
	Y = cN
	goto G
H:
	switch Y {
	case 0:
		goto a
	default:
		F = Y
		a6 = ar
		at = as
		goto L
	case 6:
	}
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a5
	Z = c + 8
	aa = c + 4
	ab = c + 12
	goto I
J:
	m.StepsLeft = b - 1
	Fn7274(m, d, 3, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		s = Z
		t = aa
		u = ab
		v = e
		w = 2
		goto b
	}
	goto K
M:
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7
	G = 2
	goto N
O:
	H = 0
	cU = m.G1
	if cU == 2 {
		goto ay
	}
	a8 = H
	a9 = H
	ad = H
	ba = H
az:
	c3 = m.G1
	if c3 == 2 {
		goto aA
	}
	p = H
aB:
	da = m.G1
	if da == 0 {
		goto aC
	}
	ae = a8
	q = a9
	av = ba
aD:
	dc = m.G1
	if q != 0 {
		goto aE
	}
	bd = 1
aF:
	if bd != 0 {
		goto aG
	}
	bg = ae
aH:
	dk = m.G1
	if dk == 0 {
		goto aI
	}
	ay = bg
	J = ad
aJ:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(p == 2) != 0 {
		goto aK
	}
	h = ay
aL:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(p == 3) != 0 {
		goto aM
	}
aN:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(p == 4) != 0 {
		goto aO
	}
aP:
	dy = m.G1
	if dy == 0 {
		goto aQ
	}
aR:
	az = h
i:
	dz = m.G1
	if dz == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dJ = m.G1
	if dJ == 1 {
		s = F
		t = G
		u = at
		v = e
		w = 3
		goto b
	}
	O = bj
	goto P
ay:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 16
	cY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	a8 = cZ
	a9 = c2
	ad = c0
	ba = c1
	goto az
d:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = N
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(af))) = K
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = av
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 16
	bj = 0
	goto j
aA:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	p = c9
	goto aB
aC:
	bb = m.G0
	bc = 4096
	au = bb - bc
	m.G0 = au
	m.StepsLeft = b - 1
	db = Fn12540(m, au, bc)
	a = m.M
	b = m.StepsLeft
	ae = bb
	q = db
	av = au
	goto aD
aE:
	bd = dc
	goto aF
aG:
	dd = m.G1
	be = 0
	if base.B2i32(dd == be)|base.B2i32(p == be) != 0 {
		goto aT
	}
	I = ae
aU:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(p == 1) != 0 {
		goto aV
	}
	aw = I
aW:
	dj = m.G1
	if dj == 0 {
		az = aw
		goto i
	}
	bg = aw
	goto aH
aT:
	m.StepsLeft = b - 1
	de = Fn10569(m)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		K = ae
		L = ad
		N = 0
		goto d
	}
	I = de
	goto aU
aV:
	m.StepsLeft = b - 1
	dh = Fn5286(m, 2617, I, 2618, I)
	a = m.M
	b = m.StepsLeft
	bf = 1
	di = m.G1
	if di == bf {
		K = I
		L = ad
		N = bf
		goto d
	}
	aw = dh
	goto aW
aI:
	m.StepsLeft = b - 1
	ax = Fn12711(m, q)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, _consts[68]))
	if r == 0 {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if ax != dl {
		goto k
	}
	bh = r + 16
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if dm&32 != 0 {
		goto aX
	}
	bi = bh
aY:
	m.StepsLeft = b - 1
	do = Fn12360(m, bi, q, ax)
	a = m.M
	b = m.StepsLeft
	if do == 0 {
		az = r
		goto i
	}
k:
	ay = r
	J = ax
	goto aJ
aX:
	dn = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = dn
	goto aY
aK:
	m.StepsLeft = b - 1
	dq = Fn9529(m, q, J)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		K = ay
		L = J
		N = 2
		goto d
	}
	h = dq
	goto aL
aM:
	m.StepsLeft = b - 1
	dt = Fn9587(m, h)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		K = h
		L = J
		N = 3
		goto d
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	dw = Fn8351(m, h)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		K = h
		L = J
		N = 4
		goto d
	}
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, _consts[68])) = h
	goto aR
aS:
	m.G0 = av + 4096
	bj = az
	goto j
Q:
	m.StepsLeft = b - 1
	dL = Fn9652(m, F, O)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		s = F
		t = G
		u = O
		v = e
		w = 4
		goto b
	}
	aA = dL
	goto R
S:
	if aA == 0 {
		goto aZ
	}
	bk = G
a0:
	aB = c + 8
	aC = bk
	aD = c + 4
	aE = c + 12
	goto T
aZ:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = O
	bk = 1
	goto a0
U:
	m.StepsLeft = b - 1
	Fn7274(m, d, aC, aB, aD, aE)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		s = aB
		t = aC
		u = aD
		v = aE
		w = 5
		goto b
	}
	goto a
V:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bl != 0 {
		goto a1
	}
a2:
	m.G0 = c + 16
	m.StepsLeft = b
	return 2
a1:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = bl
	goto a2
}
func Fn7379(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = float64(0)
	aN = as
	at = as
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
	g = eA
	aN = bV
	at = bW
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
	b9 = Fn4236(m, c, aT, aU)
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
	ct = *(*int32)(unsafe.Add(a, _consts[59]))
	T = ct
	goto ai
aj:
	av = 1
	m.StepsLeft = b - 1
	cv = Fn4206(m, T, av, av)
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
	c5 = Fn4307(m, o, bh, f)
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
	c8 = Fn4225(m, aa)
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
	dc = Fn7659(m, f)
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
	dh = Fn4300(m, ab, ad, ae, ac)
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
	dk = Fn4225(m, af)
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
	eB = Fn7679(m, L)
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
	dA = Fn4280(m, c, 3)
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
	eC = Fn7351(m, ah, s)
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
	eD = Fn12628(m, ap)
	a = m.M
	b = m.StepsLeft
	N = bq
	O = s
	x = base.F64_add(base.F64_mul(base.F64_convert_i32_u(bq), float64(0.6931471805599453)), eD)
	goto e
P:
	m.StepsLeft = b - 1
	eE = Fn7679(m, h)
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
	m.StepsLeft = b - 1
	bw = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bw
	d1 = *(*int32)(unsafe.Add(a, _consts[69]))
	al = bw
	am = d1
	aE = aD
	goto a5
a6:
	m.StepsLeft = b - 1
	d3 = Fn5633(m, al, am, 4, 20)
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
	Fn10594(m, n)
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
	en = *(*int32)(unsafe.Add(a, _consts[70]))
	aH = en
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5068(m, aH, 25223920, 0)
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
func Fn7475(m *base.Module, l0 int32, l1 int32) int32 {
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
	aW = Fn4640(m, l, n)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[71]))
	D = a1
	E = d + 16
	goto o
p:
	m.StepsLeft = b - 1
	Fn5068(m, D, 25202941, E)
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
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = bo
	goto W
X:
	m.StepsLeft = b - 1
	bq = Fn9507(m, Z, G, X, Y)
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
	bP = Fn4637(m, J, C, e)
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
	bT = *(*int32)(unsafe.Add(a, _consts[71]))
	R = bT
	S = d + 32
	goto H
I:
	m.StepsLeft = b - 1
	Fn5068(m, R, 25273989, S)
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
	bY = *(*int32)(unsafe.Add(a, _consts[71]))
	af = bY
	az = ay
	goto N
O:
	m.StepsLeft = b - 1
	Fn5068(m, af, 25202941, d)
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
func Fn7515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bo, bp, bq, br, bs, j, bt, bu, bv, bw, bx, by, bz, d, c int32
	var at, au, av, aw, ax, bA, bB, bC, bD, bE, bF, bG, D, bH, E, ay int32
	var az, bI, aA, P, bJ, Q, R, aB, bK, aC, S, bL, F, s, aD, G int32
	var T, f, H, bM, aE, bN, aF, aG, U, bO, aH, aI, bP, bQ, bR, bS int32
	var bT, bU, bV, aJ, bW, bX, bY, bZ, b0, b1, b2, aK, b3, n, t, V int32
	var aL, b4, aM, aN, b5, aO, b6, aP, W, b7, aQ, aR, b8, aS, o, X int32
	var b9, aT, ca, cb, cc, cd, ce, cf, cg, aU, ch, ci, cj, ck, cl, aV int32
	var cm, Y, cn, e, Z, co, cp, u, cq, aW, aX, cr, p, v, g, cs int32
	var ct, aY, aa, aZ, cu, ab, w, cv, cw, a0, cx, ac, cy, a1, cz, cA int32
	var ad, a2, cB, cC, ae, af, ag, a3, cD, cE, a4, ah, a5, a6, a7, a8 int32
	var ai, cF, cG, x, y, q, cH, I, cI, cJ, cK, cL, cM, z, cN, cO int32
	var cP, cQ, cR, r, J, a9, ba, bb, cS, cT, cU, cV, cW, cX, cY, aj int32
	var cZ, c0, k, bc, A, K, L, c1, bd, c2, c3, B, c4, ak, c5, al int32
	var N, c6, c7, be, O, bf, c8, am, c9, da, an, db, bg, bh, bi, dc int32
	var bj, bk, bl, dd, de, df, dg, dh, di, C, dj, dk, dl, bm, dm, bn int32
	var h, dn, ao, ap, aq, ar, as, do, dp, dq, dr, ds, dt, l, du, dv int32
	var dw int32
	i = 0
	bo = m.G1
	if bo == 2 {
		goto l
	}
	d = l0
	c = l1
	at = i
	au = i
	av = i
	aw = i
	ax = i
m:
	bA = m.G1
	if bA == 2 {
		goto n
	}
	D = i
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	s = at
	aD = i
	G = au
	T = av
	f = aw
	H = ax
q:
	bM = m.G1
	if G != 0 {
		goto r
	}
	aE = 1
s:
	if aE == 0 {
		h = f
		goto a
	}
	bN = m.G1
	if bN == 0 {
		goto t
	}
	U = G
u:
	bO = m.G1
	aH = 0
	if base.B2i32(bO == aH)|base.B2i32(D == aH) != 0 {
		goto v
	}
	Y = d
w:
	cn = m.G1
	if cn == 0 {
		goto x
	}
	e = Y
	Z = U
f:
	co = m.G1
	if co == 0 {
		goto y
	}
	u = Z
z:
	cq = m.G1
	if cq == 0 {
		goto A
	}
	p = s
	v = u
	g = f
B:
	cs = m.G1
	if cs == 0 {
		goto C
	}
	ab = p
	w = v
D:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(D == 1) != 0 {
		goto E
	}
	ac = ab
F:
	cy = m.G1
	if cy == 0 {
		goto G
	}
	a8 = ac
	ai = w
H:
	cF = m.G1
	if cF == 0 {
		goto I
	}
J:
	x = a8
	y = ai
	q = g
c:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(D == 2) != 0 {
		goto K
	}
	bn = q
L:
	h = bn
a:
	dn = m.G1
	if dn == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 28
	bs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	by = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+24))
	d = bt
	c = bu
	at = bv
	au = bw
	av = bz
	aw = bx
	ax = by
	goto m
e:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = as
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = T
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 28
	m.StepsLeft = b
	return 0
n:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	D = bG
	goto o
p:
	E = 0
	ay = d & 3
	az = base.B2i32(d == E) | base.B2i32(ay != E)
	if az == E {
		goto N
	}
	aA = 1
	P = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(P) <= 5)&(int32(base.Ui32(int32(43))>>(uint(P)%32))&aA) == 0 {
		Q = d&aA | 20
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[72])))
	Q = bJ
g:
	R = 0
	aB = base.B2i32(c == R) | base.B2i32(c&3 != R)
	if aB == R {
		goto O
	}
	aC = 1
	S = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(S) <= 5)&(int32(base.Ui32(int32(43))>>(uint(S)%32))&aC) == 0 {
		F = c&aC | 20
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[72])))
	F = bL
h:
	s = F
	aD = az
	G = base.B2i32(Q != F)
	T = ay
	f = E
	H = aB
	goto q
N:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = bI & 31
	goto g
O:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	F = bK & 31
	goto h
r:
	aE = bM
	goto s
t:
	if aD != 0 {
		e = d
		Z = G
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = base.B2i32(aF&31 != 10)
	if aF&31 != 10 {
		e = d
		Z = aG
		goto f
	}
	U = aG
	goto u
v:
	aI = 0
	bP = m.G1
	if bP == 2 {
		goto P
	}
	aJ = aI
Q:
	bW = m.G1
	if bW == 2 {
		goto R
	}
	aK = aI
S:
	b3 = m.G1
	if b3 == 0 {
		goto T
	}
	X = aJ
U:
	b9 = m.G1
	aT = 0
	if base.B2i32(b9 == aT)|base.B2i32(aK == aT) != 0 {
		goto V
	}
W:
	cb = m.G1
	if cb == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cm = m.G1
	if cm == 1 {
		ao = d
		ap = s
		aq = U
		ar = f
		as = 0
		goto e
	}
	Y = aV
	goto w
P:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aJ = bV
	goto Q
Y:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aU
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = X
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aU
	aV = 0
	goto i
R:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aK = b2
	goto S
T:
	n = 0
	if c == n {
		o = n
		goto b
	}
	if c&3 != 0 {
		o = n
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t&31 != 10 {
		o = n
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if (t^V)&8192 != 0 {
		o = n
		goto b
	}
	aL = V & 16384
	if aL == 0 {
		goto Z
	}
	aM = int32(uint32(V)>>15) & 511
aa:
	aN = t & 16384
	if aN == 0 {
		goto ab
	}
	aO = int32(uint32(t)>>15) & 511
ac:
	if aM != aO {
		o = n
		goto b
	}
	if aL != 0 {
		goto ad
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aP = b6
ae:
	if aN != 0 {
		goto af
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if 1073741824 <= uint32(W) {
		goto ag
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aQ = W
	aR = b7
ah:
	m.StepsLeft = b - 1
	b8 = Fn12360(m, aP, aR, aQ<<2)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto ai
	}
	aS = 6
aj:
	o = aS
b:
	aV = o
	goto i
ag:
	X = W
	goto U
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aM = b4
	goto aa
ab:
	b5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aO = b5
	goto ac
ad:
	aP = d + 12
	goto ae
af:
	aQ = int32(uint32(t)>>15) & 511
	aR = c + 12
	goto ah
ai:
	aS = 0
	goto aj
V:
	m.StepsLeft = b - 1
	Fn5742(m, 4, X)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto Y
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b
	return Y
y:
	if e != c {
		cp = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
		u = cp & 32
		goto z
	}
	m.StepsLeft = b
	return 6
A:
	if u != 0 {
		x = s
		y = u
		q = f
		goto c
	}
	if e == 0 {
		h = f
		goto a
	}
	if T == 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(e+4)))
		cr = *(*int32)(unsafe.Add(a, _consts[5]))
		p = base.B2i32(aX != cr)
		v = aX
		g = 0
		goto B
	}
	aW = 0
	if H|base.B2i32(e&1 == aW) == aW {
		x = s
		y = u
		q = f
		goto c
	}
	h = f
	goto a
C:
	if p != 0 {
		a8 = p
		ai = v
		goto H
	}
	if H != 0 {
		x = p
		y = v
		q = g
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if ct&31 != 5 {
		x = p
		y = v
		q = g
		goto c
	}
	aY = 12
	aa = *(*int32)(unsafe.Add(a, uint32(e+aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+aY)))
	cu = base.B2i32(aa != aZ)
	if aa != aZ {
		h = g
		goto a
	}
	ab = cu
	w = aa
	goto D
E:
	m.StepsLeft = b - 1
	cw = Fn9650(m, e, c)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cx = m.G1
	if cx == a0 {
		ao = e
		ap = ab
		aq = w
		ar = g
		as = a0
		goto e
	}
	ac = cw
	goto F
G:
	if ac == 0 {
		h = g
		goto a
	}
	a1 = e + 16
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cz&32 != 0 {
		goto ak
	}
	ad = a1
al:
	a2 = c + 16
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cB&32 != 0 {
		goto am
	}
	ae = a2
an:
	if ae == ad {
		h = 6
		goto a
	}
	if w != 0 {
		goto ao
	}
ap:
	a6 = 0
aq:
	if a6 != 0 {
		goto ar
	}
	a7 = 6
as:
	m.StepsLeft = b
	return a7
ak:
	cA = *(*int32)(unsafe.Add(a, uint32(a1)))
	ad = cA
	goto al
am:
	cC = *(*int32)(unsafe.Add(a, uint32(a2)))
	ae = cC
	goto an
ao:
	af = ad
	ag = ae
	a3 = w
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a4 = cD - cE
	if a4 != 0 {
		a6 = a4
		goto aq
	}
	ah = 1
	a5 = a3 - ah
	if a5 != 0 {
		af = af + ah
		ag = ag + ah
		a3 = a5
		goto at
	}
	goto ap
ar:
	a7 = 0
	goto as
I:
	cG = *(*int32)(unsafe.Add(a, _consts[74]))
	if cG == ai {
		h = g
		goto a
	}
	goto J
K:
	I = 0
	cI = m.G1
	if cI == 2 {
		goto au
	}
	r = e
	J = c
	a9 = I
	ba = I
	bb = I
av:
	cS = m.G1
	if cS == 2 {
		goto aw
	}
	aj = I
ax:
	cZ = m.G1
	if cZ == 0 {
		goto ay
	}
	A = a9
	K = ba
	L = bb
az:
	c1 = m.G1
	bd = 0
	if base.B2i32(c1 == bd)|base.B2i32(aj == bd) != 0 {
		goto aA
	}
	B = K
aB:
	c4 = m.G1
	if c4 != 0 {
		goto aC
	}
	ak = base.B2i32(B == 0)
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
	bf = B
aF:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(aj == 1) != 0 {
		goto aG
	}
	an = r
aH:
	db = m.G1
	if db != 0 {
		goto aI
	}
	if an&-3 != 0 {
		goto aJ
	}
	bg = 0
aK:
	bh = bg
aL:
	bi = bh
aM:
	dc = m.G1
	if dc == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dm = m.G1
	if dm == 1 {
		ao = e
		ap = x
		aq = y
		ar = q
		as = 2
		goto e
	}
	bn = bm
	goto L
au:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 20
	cM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(z)))
	cO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	r = cN
	J = cR
	a9 = cO
	ba = cP
	bb = cQ
	goto av
k:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bl
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(C))) = r
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bk
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	bm = 0
	goto j
aw:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aj = cY
	goto ax
ay:
	c0 = m.G0
	k = c0 - 32
	m.G0 = k
	bc = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = bc
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 303130
	A = k
	K = bc
	L = k + 8
	goto az
aA:
	m.StepsLeft = b - 1
	c2 = Fn10867(m, K, r, 140, L)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bj = K
		bk = L
		bl = 0
		goto k
	}
	B = c2
	goto aB
aC:
	ak = L
	goto aD
aE:
	if ak != 0 {
		O = B
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if al == 0 {
		O = al
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(al+8)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if c6&15 != 1 {
		O = N
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if c7 != 3703 {
		O = N
		goto d
	}
	if r == J {
		goto aO
	}
	be = 0
aP:
	bi = be
	goto aM
d:
	*(*int32)(unsafe.Add(a, uint32(A))) = J
	bf = O
	goto aF
aO:
	be = 6
	goto aP
aG:
	am = 1
	m.StepsLeft = b - 1
	c9 = Fn10868(m, r, 140, am, A)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == am {
		bj = bf
		bk = ak
		bl = am
		goto k
	}
	an = c9
	goto aH
aI:
	bh = an
	goto aL
aJ:
	bg = 6
	goto aK
aN:
	m.G0 = A + 32
	bm = bi
	goto j
M:
	m.StepsLeft = b
	return h
}
func Fn7903(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aG = Fn5807(m, 56)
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
func Fn7977(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aa, ab, ac, ad, ae, j, af, ag, ah, ai, aj, d, B, C, D int32
	var E, ak, al, am, an, ao, ap, aq, k, ar, as, at, F, G, H, I int32
	var e, c, l, i, J, K, au, L, av, aw, ax, N, ay, az, aA, o int32
	var aB, p, aC, O, aD, w, aE, x, aF, P, y, aG, Q, R, S, aH int32
	var q, z, f, aI, r, aJ, aK, T, aL, U, aM, aN, V, W, X, aO int32
	var A, Y, g, aP, aQ, aR, aS, Z, aT, s, t, u, v, aU, aV, aW int32
	var aX, aY, aZ, n, a0, a1, a2 int32
	h = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	d = l0
	B = h
	C = h
	D = h
	E = h
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	k = h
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
	i = G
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
	aG = m.G1
	if aG == 0 {
		goto w
	}
	q = e
	z = y
	f = i
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
	r = q
z:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
B:
	T = r
C:
	aL = m.G1
	if aL == 0 {
		goto D
	}
	A = T
	Y = z
	g = f
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
G:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
c:
	aS = m.G1
	if aS == 0 {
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
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = v
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 20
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
	i = E
	J = h
	goto i
j:
	K = ar
	goto k
l:
	m.StepsLeft = b - 1
	Fn7961(m, d, l)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		s = e
		t = l
		u = i
		v = 0
		goto a
	}
	goto m
n:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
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
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25222791
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 15712
	p = c + 32
	goto q
r:
	m.StepsLeft = b - 1
	Fn7787(m, d, 25401710, p)
	a = m.M
	b = m.StepsLeft
	O = 1
	aD = m.G1
	if aD == O {
		s = e
		t = p
		u = i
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
	Fn5832(m, e, 16)
	a = m.M
	b = m.StepsLeft
	P = x
	goto v
K:
	aF = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn5832(m, x, aF<<2)
	a = m.M
	b = m.StepsLeft
	goto L
w:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d+241))))
	q = base.B2i32(aH&1 == 0)
	z = S
	f = R
	goto x
y:
	if q != 0 {
		T = q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25222791
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 15701
	r = c + 16
	goto z
A:
	m.StepsLeft = b - 1
	Fn7787(m, d, 25401710, r)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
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
	aN = *(*int32)(unsafe.Add(a, uint32(d+128)))
	V = aN + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+241))))
	A = base.B2i32(aO&1 == 0)
	Y = X
	g = W
	goto E
M:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if U != 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn5832(m, f, 16)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	aM = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn5832(m, U, aM<<2)
	a = m.M
	b = m.StepsLeft
	goto P
F:
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25222791
	*(*int32)(unsafe.Add(a, uint32(c))) = 15701
	goto G
H:
	m.StepsLeft = b - 1
	Fn7787(m, d, 25401710, c)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		s = A
		t = Y
		u = g
		v = 3
		goto a
	}
	goto c
I:
	if 2 <= uint32(g) {
		goto Q
	}
R:
	m.G0 = c + 48
	goto J
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z != 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn5832(m, g, 16)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	aT = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn5832(m, Z, aT<<2)
	a = m.M
	b = m.StepsLeft
	goto T
}
func Fn8056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	L = 25266637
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
	cM = Fn11010(m)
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
	cQ = Fn5076(m, a4, J, K, L, q)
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
	cT = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aa
	cU = *(*int32)(unsafe.Add(a, _consts[76]))
	ab = cU
	ac = i + 12
	ad = cT
	goto S
T:
	ae = 1
	m.StepsLeft = b - 1
	cW = Fn10987(m, ad, ab, ae, ac)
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
	aq = 25241470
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
	al = 25266271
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
	aA = 25251183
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
	av = 25168184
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
	Q = 25205052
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
	dI = Fn11010(m)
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
	dM = Fn5076(m, bP, O, P, Q, C)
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
	dP = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aJ
	dQ = *(*int32)(unsafe.Add(a, _consts[76]))
	aK = dQ
	aL = j + 12
	aM = dP
	goto br
bs:
	aN = 1
	m.StepsLeft = b - 1
	dS = Fn10987(m, aM, aK, aN, aL)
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
func Fn8085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a7, a8, a9, ba, bb, x, bc, bd, be, bf, bg, bh, c, F, az int32
	var aA, aB, aC, bi, bj, bk, bl, bm, bn, bo, i, bp, bq, W, X, br int32
	var G, Y, aD, Z, aE, bs, aa, aF, aG, ab, bt, y, d, e, H, ac int32
	var bu, aH, aI, g, bv, I, bw, aJ, bx, by, aK, ad, bz, aL, ae, bA int32
	var bB, bC, bD, bE, af, bF, bG, bH, z, ag, ah, bI, bJ, bK, bL, bM int32
	var bN, bO, J, bP, aM, bQ, bR, B, bS, bT, aN, bU, K, bV, bW, aO int32
	var aP, bX, bY, bZ, ai, aj, ak, b0, b1, b2, b3, b4, b5, al, b6, b7 int32
	var b8, aQ, b9, j, ca, am, L, cb, aR, cc, cd, an, f, ce, cf, C int32
	var cg, aS, ch, ao, ci, cj, ck, cl, cm, D, cn, co, cp, cq, cr, ap int32
	var aq, N, aT, aU, cs, ct, cu, cv, cw, cx, cy, aV, cz, cA, ar, aW int32
	var cB, cC, cD, as, at, cE, aX, cF, cG, aY, cH, cI, cJ, cK, cL, cM int32
	var cN, E, cO, cP, cQ, aZ, cR, k, cS, a0, cT, cU, p, cV, cW, au int32
	var O, P, cX, cY, cZ, Q, av, R, c0, c1, c2, aw, c3, S, T, ax int32
	var U, c4, V, c5, c6, c7, a1, l, h, n, o, c8, a2, a3, a4, a5 int32
	var a6, c9, da, ay, db, dc, dd, q, r, s, t, u, v, de, df, dg int32
	var dh, di, dj, A, dk, dl, dm int32
	w = 0
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	c = l0
	F = l1
	az = w
	aA = w
	aB = w
	aC = w
i:
	bi = m.G1
	if bi == 2 {
		goto j
	}
	i = w
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	d = az
	e = aA
	H = aB
	ac = aC
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	aI = w
	g = H
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	I = F
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	ad = I
s:
	bz = m.G1
	aL = 0
	if base.B2i32(bz == aL)|base.B2i32(i == aL) != 0 {
		goto t
	}
	j = ad
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	L = d
w:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	cd = m.G1
	if cd == 0 {
		l = c
		h = j
		n = L
		o = e
		goto a
	}
	an = j
	f = L
e:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	C = an
A:
	cg = m.G1
	if C != 0 {
		goto B
	}
	aS = 1
C:
	if aS != 0 {
		goto D
	}
	Q = c
	av = C
	R = e
E:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(i == 4) != 0 {
		goto F
	}
	aw = av
G:
	c3 = m.G1
	if c3 == 0 {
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
	c4 = m.G1
	if c4 != 0 {
		goto I
	}
	V = ax & -4
J:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
	a1 = T
L:
	l = S
	h = a1
	n = V
	o = U
a:
	c8 = m.G1
	if c8 == 0 {
		goto M
	}
	a2 = l
	a3 = h
	a4 = n
	a5 = o
	a6 = g
N:
	c9 = m.G1
	if c9 == 0 {
		goto O
	}
	ay = a2
P:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(i == 6) != 0 {
		goto Q
	}
R:
	dd = m.G1
	if dd == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 24
	bb = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	bd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	be = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(x)+20))
	c = bc
	F = bd
	az = be
	aA = bh
	aB = bf
	aC = bg
	goto i
b:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = v
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	m.StepsLeft = b
	return 0
j:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	i = bo
	goto k
l:
	bq = m.G0
	W = bq - 16
	m.G0 = W
	X = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	br = *(*int32)(unsafe.Add(a, uint32(X+8)))
	G = 0
	Y = *(*int32)(unsafe.Add(a, uint32(br+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aD & 2147418113
	if Z == 858980353 {
		y = G
		goto c
	}
	if Z == 1145307137 {
		y = G
		goto c
	}
	if aD&2 == 0 {
		goto T
	}
	aG = Y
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
	bt = *(*int32)(unsafe.Add(a, uint32(aG-4)))
	y = bt
c:
	d = y
	e = X
	H = base.B2i32(y == 0)
	ac = W
	goto m
T:
	aE = Y
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aE-4)))
	aa = bs & -4
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aF&2 == 0 {
		aE = aa
		goto V
	}
	aG = aa
	ab = aF & 2147418113
	goto U
n:
	if H != 0 {
		a2 = c
		a3 = F
		a4 = d
		a5 = e
		a6 = H
		goto N
	}
	aH = d & 3
	aI = aH - 1
	g = aH
	goto o
p:
	switch aI {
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
	by = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aK = base.B2i32(by != c)
	if aK == 0 {
		goto Y
	}
	ad = aK
	goto s
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = base.B2i32(aJ&31 == 20)
	if aJ&31 == 20 {
		an = bx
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
	bA = m.G1
	if bA == 2 {
		goto Z
	}
	z = d
	ag = ae
	ah = ae
aa:
	bI = m.G1
	if bI == 2 {
		goto ab
	}
	J = ae
ac:
	bP = m.G1
	aM = 0
	if base.B2i32(bP == aM)|base.B2i32(J == aM) != 0 {
		goto ad
	}
	B = ag
ae:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(J == 1) != 0 {
		goto af
	}
	K = z
ag:
	bV = m.G1
	bW = m.G1
	if bW != 0 {
		goto ah
	}
	aO = base.B2i32(K == 2)
ai:
	if aO != 0 {
		goto aj
	}
	aP = 1
ak:
	if aP != 0 {
		goto al
	}
am:
	bZ = m.G1
	if bZ == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b9 = m.G1
	if b9 == 1 {
		q = c
		r = ad
		s = d
		t = e
		u = g
		v = 0
		goto b
	}
	j = aQ
	goto u
Z:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(af)))
	bG = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(af)+4))
	z = bF
	ag = bH
	ah = bG
	goto aa
d:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ak
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ah
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 12
	aQ = 0
	goto f
ab:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	J = bO
	goto ac
ad:
	m.StepsLeft = b - 1
	bQ = Fn11140(m, z)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ai = z
		aj = ag
		ak = 0
		goto d
	}
	B = bQ
	goto ae
af:
	m.StepsLeft = b - 1
	bT = Fn8066(m, z)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bU = m.G1
	if bU == aN {
		ai = z
		aj = B
		ak = aN
		goto d
	}
	K = bT
	goto ag
ah:
	aO = ah
	goto ai
aj:
	aP = bV
	goto ak
al:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(J == 2) != 0 {
		goto ao
	}
ap:
	goto am
ao:
	m.StepsLeft = b - 1
	Fn8067(m, B, K)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		ai = K
		aj = B
		ak = 2
		goto d
	}
	goto ap
an:
	aQ = B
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
	Fn5638(m, j, c)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cc = m.G1
	if cc == aR {
		q = c
		r = j
		s = L
		t = e
		u = g
		v = aR
		goto b
	}
	goto y
z:
	cf = *(*int32)(unsafe.Add(a, _consts[30]))
	C = base.B2i32(cf == c)
	goto A
B:
	aS = cg
	goto C
D:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(i == 2) != 0 {
		goto aq
	}
	k = C
ar:
	cS = m.G1
	if cS == 0 {
		goto as
	}
	O = c
	P = e
at:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(i == 3) != 0 {
		goto au
	}
av:
	cZ = m.G1
	if cZ == 0 {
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
	ci = m.G1
	if ci == 2 {
		goto aw
	}
	ap = c
	aq = 8
	N = 27859616
	aT = ao
	aU = ao
ax:
	cs = m.G1
	if cs == 2 {
		goto ay
	}
	aV = ao
az:
	cz = m.G1
	if cz == 0 {
		goto aA
	}
	as = aT
	at = aU
aB:
	cE = m.G1
	aX = 0
	if base.B2i32(cE == aX)|base.B2i32(aV == aX) != 0 {
		goto aC
	}
	aY = N
aD:
	cH = m.G1
	if cH == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cR = m.G1
	if cR == 1 {
		q = c
		r = C
		s = f
		t = e
		u = g
		v = 2
		goto b
	}
	k = aZ
	goto ar
aw:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(D)))
	co = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ap = cn
	aq = co
	N = cp
	aT = cr
	aU = cq
	goto ax
aF:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ap
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = as
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	aZ = 0
	goto g
ay:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aV = cy
	goto az
aA:
	cA = m.G0
	ar = cA - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	aW = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aW
	cB = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+12)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+328)))
	as = cD
	at = ar
	goto aB
aC:
	m.StepsLeft = b - 1
	cF = Fn5645(m, as, ap, aq, N)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aF
	}
	aY = cF
	goto aD
aE:
	m.G0 = at + 16
	aZ = aY
	goto g
as:
	a0 = k + 20
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if cT&1 == 0 {
		goto aG
	}
	p = a0
aH:
	cV = 2
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cV)
	*(*int32)(unsafe.Add(a, uint32(p+4))) = f
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	au = cW | 512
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
	cU = *(*int32)(unsafe.Add(a, uint32(a0)))
	p = cU
	goto aH
au:
	m.StepsLeft = b - 1
	Fn5638(m, k, f)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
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
	c1 = Fn8086(m, f)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		q = Q
		r = av
		s = f
		t = R
		u = g
		v = 4
		goto b
	}
	aw = c1
	goto G
I:
	V = ax
	goto J
K:
	m.StepsLeft = b - 1
	c6 = Fn10837(m, U, V, S, T)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		q = S
		r = T
		s = V
		t = U
		u = g
		v = 5
		goto b
	}
	a1 = c6
	goto L
M:
	m.G0 = ac + 16
	m.StepsLeft = b
	return h
O:
	da = *(*int32)(unsafe.Add(a, _consts[60]))
	ay = da
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5068(m, ay, 27859824, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		q = ay
		r = a3
		s = a4
		t = a5
		u = a6
		v = 6
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bi, bj, bk, bl, bm, j, bn, bo, bp, bq, br, bs, c, af, g int32
	var aI, ag, aJ, bt, bu, bv, bw, bx, by, bz, h, bA, aK, I, t, u int32
	var d, bB, aL, ah, bC, bD, bE, bF, bG, J, bH, bI, bJ, bK, K, v int32
	var ai, aj, bL, bM, bN, bO, bP, bQ, bR, w, bS, aM, bT, bU, e, bV int32
	var bW, ak, x, bX, bY, bZ, L, b0, aN, b1, b2, y, b3, b4, b5, al int32
	var b6, aO, b7, b8, b9, ca, N, O, P, Q, cb, cc, cd, ce, cf, cg int32
	var R, ch, ci, cj, aP, ck, k, cl, cm, cn, S, co, am, cp, cq, cr int32
	var cs, ct, an, cu, cv, cw, ao, aQ, ap, cx, cy, cz, cA, cB, cC, cD int32
	var z, cE, cF, A, T, aq, cG, aR, aS, cH, cI, B, cJ, C, cK, ar int32
	var as, cL, aT, cM, cN, i, cO, cP, cQ, cR, cS, D, cT, cU, cV, aU int32
	var cW, U, V, W, cX, cY, cZ, c0, c1, c2, at, c3, c4, c5, aV, aW int32
	var c6, au, c7, aX, l, c8, X, c9, aY, da, db, E, dc, aZ, dd, av int32
	var de, a0, df, a1, dg, Y, f, dh, a2, di, dj, Z, dk, F, dl, dm int32
	var aa, dn, a3, do, dp, a4, dq, dr, a5, ds, aw, dt, a6, du, a7, dv int32
	var a8, a9, ba, ab, ac, dw, ad, dx, ax, ay, dy, dz, az, dA, aA, bb int32
	var bc, G, dB, dC, bd, aB, dD, dE, dF, dG, dH, dI, aC, dJ, dK, dL int32
	var ae, aD, aE, dM, dN, dO, dP, dQ, dR, dS, aF, dT, be, dU, dV, aG int32
	var dW, bf, dX, dY, bg, bh, dZ, d0, d1, d2, d3, d4, aH, d5, d6, d7 int32
	var d8, d9, n, o, p, q, r, ea, eb, ec, ed, ee, ef, s, eg, eh int32
	var ei int32
	H = 0
	bi = m.G1
	if bi == 2 {
		goto k
	}
	c = l0
	af = l1
	g = l2
	aI = H
	ag = H
	aJ = H
l:
	bt = m.G1
	if bt == 2 {
		goto m
	}
	h = H
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	t = af
	u = aI
	d = aJ
p:
	bB = m.G1
	aL = 0
	if base.B2i32(bB == aL)|base.B2i32(h == aL) != 0 {
		goto q
	}
	k = ag
r:
	cl = m.G1
	if cl == 0 {
		goto s
	}
t:
	cm = m.G1
	if cm == 0 {
		goto u
	}
	S = t
v:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	au = k
x:
	c7 = m.G1
	if c7 == 0 {
		goto y
	}
z:
	aX = S
	l = au
A:
	c8 = m.G1
	if c8 != 0 {
		goto B
	}
	X = base.B2i32(4294967152 <= uint32(l-4048))
C:
	c9 = m.G1
	if c9 == 0 {
		goto D
	}
	Y = X
	f = u
E:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	Z = Y
G:
	dk = m.G1
	if dk != 0 {
		goto H
	}
	F = base.B2i32(Z == 0)
I:
	dl = m.G1
	if dl == 0 {
		goto J
	}
	aa = Z
K:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	a4 = aa
M:
	dq = m.G1
	if dq != 0 {
		goto N
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dr == 3 {
		goto O
	}
	a6 = f
P:
	du = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	a7 = du + 4
	dv = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = a7
	a9 = dv
Q:
	ba = a8
	ab = a4
	ac = a9
R:
	dw = m.G1
	if dw == 0 {
		goto S
	}
	ad = ba
T:
	dx = m.G1
	if dx == 0 {
		goto U
	}
	ay = ad
V:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 4) != 0 {
		goto W
	}
X:
	az = ay
d:
	dA = m.G1
	if dA == 0 {
		goto Y
	}
	aA = az
	bb = ab
	bc = ac
	G = F
Z:
	dB = m.G1
	if dB == 0 {
		goto aa
	}
	aB = bb
ab:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
ad:
	d9 = m.G1
	if d9 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 24
	bm = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	br = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = bn
	af = bs
	g = bo
	aI = bp
	ag = br
	aJ = bq
	goto l
a:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = r
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = q
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 24
	m.StepsLeft = b
	return 0
m:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	h = bz
	goto n
o:
	aK = m.G0
	I = aK - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = af
	t = I + 12
	u = aK
	d = I
	goto p
q:
	ah = 0
	bC = m.G1
	if bC == 2 {
		goto af
	}
	K = c
	v = t
	ai = ah
	aj = ah
ag:
	bL = m.G1
	if bL == 2 {
		goto ah
	}
	w = ah
ai:
	bS = m.G1
	aM = 0
	if base.B2i32(bS == aM)|base.B2i32(w == aM) != 0 {
		goto aj
	}
	e = ai
ak:
	bV = m.G1
	if bV == 0 {
		goto al
	}
	ak = v
	x = aj
am:
	bX = m.G1
	if bX == 0 {
		goto an
	}
	L = ak
ao:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(w == 1) != 0 {
		goto ap
	}
aq:
	b2 = m.G1
	if b2 == 0 {
		goto ar
	}
	y = L
as:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(w == 2) != 0 {
		goto at
	}
	al = x
au:
	b6 = m.G1
	if al != 0 {
		goto av
	}
	aO = 1
aw:
	if aO == 0 {
		goto e
	}
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(w == 3) != 0 {
		goto ax
	}
ay:
	b9 = m.G1
	if b9 == 0 {
		goto az
	}
e:
	ca = m.G1
	if ca == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ck = m.G1
	if ck == 1 {
		n = c
		o = t
		p = u
		q = ag
		r = 0
		goto a
	}
	k = aP
	goto r
af:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = bH
	v = bK
	ai = bI
	aj = bJ
	goto ag
b:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = Q
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(R))) = K
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = P
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	aP = 0
	goto f
ah:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	w = bR
	goto ai
aj:
	m.StepsLeft = b - 1
	bT = Fn10003(m, v)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		N = v
		O = ai
		P = aj
		Q = 0
		goto b
	}
	e = bT
	goto ak
al:
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	ak = bW
	x = base.B2i32(e == 0)
	goto am
an:
	if x != 0 {
		y = ak
		goto as
	}
	m.StepsLeft = b - 1
	bY = Fn10000(m, e)
	a = m.M
	b = m.StepsLeft
	if bY != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	bZ = Fn8106(m, e)
	a = m.M
	b = m.StepsLeft
	L = bZ
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn8120(m, 25209159, K, L)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b1 = m.G1
	if b1 == aN {
		N = L
		O = e
		P = x
		Q = aN
		goto b
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	b4 = Fn10015(m, y)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		N = y
		O = e
		P = x
		Q = 2
		goto b
	}
	al = b4
	goto au
av:
	aO = b6
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn8120(m, 25209159, K, y)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		N = y
		O = e
		P = al
		Q = 3
		goto b
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aP = e
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	goto t
u:
	if k != 0 {
		aX = t
		l = k
		goto A
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = cn
	goto v
w:
	am = 0
	cp = m.G1
	if cp == 2 {
		goto aB
	}
	ao = S
	aQ = am
	ap = am
aC:
	cx = m.G1
	if cx == 2 {
		goto aD
	}
	z = am
aE:
	cE = m.G1
	if cE == 0 {
		goto aF
	}
	T = ao
	aq = aQ
aG:
	cG = m.G1
	aR = 0
	if base.B2i32(cG == aR)|base.B2i32(z == aR) != 0 {
		goto aH
	}
	B = T
aI:
	cJ = m.G1
	if cJ != 0 {
		goto aJ
	}
	C = base.B2i32(B&1 == 0)
aK:
	cK = m.G1
	if cK == 0 {
		goto aL
	}
	as = B
aM:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(z == 1) != 0 {
		goto aN
	}
aO:
	cN = m.G1
	if cN == 0 {
		goto aP
	}
	i = as
aQ:
	cO = m.G1
	if cO == 0 {
		goto aR
	}
aS:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(z == 2) != 0 {
		goto aT
	}
aU:
	cS = m.G1
	if cS == 0 {
		goto aV
	}
	D = i
g:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(z == 3) != 0 {
		goto aW
	}
	aU = D
aX:
	cW = m.G1
	if cW == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aW = 1
	c6 = m.G1
	if c6 == aW {
		n = c
		o = S
		p = u
		q = k
		r = aW
		goto a
	}
	au = aV
	goto x
aB:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(an)))
	cv = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = cu
	aQ = cw
	ap = cv
	goto aC
c:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = W
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(at))) = U
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = V
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	aV = 0
	goto h
aD:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	z = cD
	goto aE
aF:
	cF = m.G0
	A = cF - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	T = A + 8 | 1
	aq = A
	goto aG
aH:
	aS = 0
	m.StepsLeft = b - 1
	cH = Fn9485(m, 28476824, T, aS)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		U = T
		V = ap
		W = aS
		goto c
	}
	B = cH
	goto aI
aJ:
	C = ap
	goto aK
aL:
	if C != 0 {
		i = B
		goto aQ
	}
	ar = *(*int32)(unsafe.Add(a, uint32(B&-2)))
	if ar&255 == 14 {
		D = ar
		goto g
	}
	as = ar
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5098(m, 25236998, 0)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cM = m.G1
	if cM == aT {
		U = as
		V = C
		W = aT
		goto c
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if i == 0 {
		goto i
	}
	if i&2 != 0 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if cP&31 == 20 {
		D = i
		goto g
	}
i:
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5098(m, 25236998, 0)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		U = i
		V = C
		W = 2
		goto c
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	m.StepsLeft = b - 1
	cU = Fn9970(m, D)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		U = D
		V = C
		W = 3
		goto c
	}
	aU = cU
	goto aX
aY:
	m.G0 = aq + 16
	aV = aU
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	goto z
B:
	X = aX
	goto C
D:
	if X != 0 {
		aA = c
		bb = X
		bc = u
		G = l
		goto Z
	}
	aY = c + 20
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if da&1 == 0 {
		goto aZ
	}
	E = aY
a0:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if dc == 3 {
		goto a1
	}
	a0 = E
a2:
	df = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	a1 = 4
	dg = *(*int32)(unsafe.Add(a, uint32(df+a1)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dg
	Y = d + a1
	f = E
	goto E
aZ:
	db = *(*int32)(unsafe.Add(a, uint32(aY)))
	E = db
	goto a0
a1:
	aZ = E
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	av = *(*int32)(unsafe.Add(a, uint32(dd+20)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if de == 3 {
		aZ = av
		goto a3
	}
	a0 = av
	goto a2
F:
	a2 = 1
	m.StepsLeft = b - 1
	di = Fn8212(m, Y, l, a2)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == a2 {
		n = c
		o = Y
		p = f
		q = l
		r = 2
		goto a
	}
	Z = di
	goto G
H:
	F = l
	goto I
J:
	if F != 0 {
		aa = d + 8
		goto K
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = c
	ab = Z
	ac = dm
	goto R
L:
	a3 = 1
	m.StepsLeft = b - 1
	do = Fn11147(m, c, f, a3, aa)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == a3 {
		n = c
		o = aa
		p = f
		q = F
		r = 3
		goto a
	}
	a4 = do
	goto M
N:
	a8 = c
	a9 = f
	goto Q
O:
	a5 = f
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(ds+20)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if dt == 3 {
		a5 = aw
		goto a4
	}
	a6 = aw
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(ab))) = g
	ad = base.B2i32(g == 0)
	goto T
U:
	if ad != 0 {
		az = ad
		goto d
	}
	ax = g & 3
	if ax != 0 {
		az = ax
		goto d
	}
	ay = ax
	goto V
W:
	m.StepsLeft = b - 1
	Fn5638(m, ac, g)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		n = ay
		o = ab
		p = ac
		q = F
		r = 4
		goto a
	}
	goto X
Y:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
aa:
	if G&1 != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	dC = Fn9988(m, G)
	a = m.M
	b = m.StepsLeft
	bd = dC
a6:
	aB = bd
	goto ab
a5:
	bd = G<<8 | 14
	goto a6
ac:
	dE = m.G1
	if dE == 2 {
		goto a7
	}
	ae = 25272081
	aD = aA
	aE = aB
a8:
	dM = m.G1
	if dM == 2 {
		goto a9
	}
	aF = 0
ba:
	dT = m.G1
	be = 0
	if base.B2i32(dT == be)|base.B2i32(aF == be) != 0 {
		goto bb
	}
	aG = ae
bc:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aF == 1) != 0 {
		goto bd
	}
be:
	dY = m.G1
	if dY == 0 {
		goto bf
	}
bg:
	d8 = m.G1
	if d8 == 1 {
		n = aA
		o = aB
		p = bc
		q = G
		r = 5
		goto a
	}
	goto ad
a7:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	dK = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ae = dJ
	aD = dK
	aE = dL
	goto a8
j:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bh
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bg
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aE
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 12
	goto bg
a9:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aF = dS
	goto ba
bb:
	m.StepsLeft = b - 1
	dU = Fn9523(m, ae)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		bg = ae
		bh = 0
		goto j
	}
	aG = dU
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn8111(m, aG, aD, aE)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dX = m.G1
	if dX == bf {
		bg = aG
		bh = bf
		goto j
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8324(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bH, bI, bJ, bK, bL, D, bM, bN, bO, bP, bQ, d, g, aK, aL int32
	var ac, bR, bS, bT, bU, bV, bW, bX, h, bY, bZ, aM, K, c, b0, j int32
	var b1, aN, E, aO, b2, b3, aP, b4, b5, aQ, x, b6, b7, k, b8, aR int32
	var ad, L, ae, b9, ca, cb, cc, cd, ce, cf, cg, N, ch, ci, cj, ck int32
	var cl, cm, cn, co, aS, aT, cp, cq, aU, cr, cs, ct, cu, cv, cw, aV int32
	var cx, cy, cz, cA, cB, aW, aX, cC, aY, F, y, l, e, cD, z, cE int32
	var cF, cG, f, cH, cI, G, aZ, cJ, O, cK, cL, cM, cN, cO, P, cP int32
	var cQ, cR, cS, i, A, H, a0, cT, cU, cV, cW, cX, cY, cZ, af, c0 int32
	var B, c1, c2, a1, a2, a3, Q, R, c3, ag, a4, c4, a5, c5, c6, c7 int32
	var a6, c8, a7, S, T, c9, da, ah, db, a8, dc, dd, a9, ba, bb, bc int32
	var de, df, dg, dh, di, dj, U, dk, dl, dm, bd, dn, n, do, o, be int32
	var dp, bf, dq, bg, ai, aj, dr, bh, ds, V, p, dt, bi, bj, ak, du int32
	var al, dv, dw, dx, dy, dz, am, dA, dB, dC, I, bk, bl, dD, dE, dF int32
	var dG, dH, dI, dJ, bm, dK, bn, dL, W, X, dM, bo, an, dN, dO, q int32
	var dP, ao, bp, dQ, bq, br, dR, dS, dT, dU, dV, dW, ap, dX, dY, dZ int32
	var bs, d0, bt, Y, aq, ar, d1, Z, as, at, au, d2, bu, bv, d3, d4 int32
	var d5, d6, d7, av, d8, d9, ea, aa, aw, ax, eb, ec, ed, ee, ef, eg int32
	var eh, ay, ei, bw, ej, ek, az, el, bx, em, en, by, bz, eo, ep, eq int32
	var er, es, et, aA, eu, ev, ew, ex, ey, aB, aC, aD, aE, aF, ez, eA int32
	var aG, eB, bA, eC, eD, eE, eF, eG, bB, eH, eI, ab, aH, eJ, eK, eL int32
	var eM, eN, eO, eP, aI, eQ, bC, eR, eS, aJ, eT, bD, eU, eV, bE, bF int32
	var eW, eX, eY, eZ, e0, e1, bG, e2, e3, e4, e5, e6, r, s, t, u int32
	var v, w, e7, e8, e9, fa, fb, fc, J, fd, fe, ff int32
	C = 0
	bH = m.G1
	if bH == 2 {
		goto l
	}
	d = l0
	g = l1
	aK = C
	aL = C
	ac = C
m:
	bR = m.G1
	if bR == 2 {
		goto n
	}
	h = C
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	K = aK
	c = aL
q:
	b0 = m.G1
	if b0 == 0 {
		goto r
	}
	j = ac
s:
	b1 = m.G1
	if b1 != 0 {
		goto t
	}
	if d == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	E = aN
	aO = base.B2i32(aN&1 == 0)
v:
	b2 = m.G1
	if aO|b2 == 0 {
		goto w
	}
	b3 = m.G1
	aP = 0
	if base.B2i32(b3 == aP)|base.B2i32(h == aP) != 0 {
		goto x
	}
	aQ = E
y:
	x = aQ
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	L = d
	ae = g
B:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	aY = j
D:
	F = L
	y = ae
	l = x
	e = aY
b:
	cD = m.G1
	if cD != 0 {
		goto E
	}
	z = 2
F:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	f = l
H:
	cH = m.G1
	cI = m.G1
	if cI != 0 {
		goto I
	}
	G = base.B2i32(f == 2)
J:
	if G != 0 {
		goto K
	}
	aZ = 1
L:
	if aZ != 0 {
		goto M
	}
	ai = G
	aj = e
N:
	dr = m.G1
	if dr == 0 {
		goto O
	}
	V = ai
	p = aj
P:
	dt = m.G1
	if dt == 0 {
		goto Q
	}
	ak = z
R:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
	bt = ak
T:
	Y = bt
	aq = V
	ar = p
d:
	d1 = m.G1
	if d1 == 0 {
		goto U
	}
	Z = Y
	as = aq
	at = f
	au = ar
V:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
X:
	ey = m.G1
	if ey == 0 {
		goto Y
	}
	aB = Z
	aC = as
	aD = at
	aE = c
	aF = au
e:
	ez = m.G1
	if ez == 0 {
		goto Z
	}
	aG = aB
aa:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(h == 6) != 0 {
		goto ab
	}
ac:
	e6 = m.G1
	if e6 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 20
	bL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	bN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	d = bM
	g = bN
	aK = bO
	aL = bQ
	ac = bP
	goto m
a:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = w
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = u
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 20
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
	h = bX
	goto o
p:
	bZ = m.G0
	aM = bZ - 16
	m.G0 = aM
	K = base.B2i32(3 <= uint32(d))
	c = aM
	goto q
r:
	if K != 0 {
		Z = d
		as = g
		at = K
		au = ac
		goto V
	}
	j = 0
	goto s
t:
	E = K
	aO = C
	goto v
u:
	F = d
	y = g
	l = -1
	e = j
	goto b
w:
	x = E >> 1
	goto z
x:
	m.StepsLeft = b - 1
	b4 = Fn7439(m, E)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		r = d
		s = g
		t = E
		u = c
		v = j
		w = 0
		goto a
	}
	aQ = b4
	goto y
A:
	b7 = base.B2i32(d != 2)
	if d != 2 {
		F = b7
		y = g
		l = x
		e = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+4)))
	b8 = base.B2i32(k == 2)
	if k == 2 {
		F = k
		y = b8
		l = x
		e = j
		goto b
	}
	aR = 0
	ad = base.B2i32(k&1 == aR)
	if ad != aR {
		L = k
		ae = ad
		goto B
	}
	F = k
	y = ad
	l = x
	e = k >> 1
	goto b
C:
	ca = m.G1
	if ca == 2 {
		goto ae
	}
	N = L
af:
	ch = m.G1
	ci = m.G1
	if ci == 2 {
		goto ag
	}
	aS = 0
ah:
	if base.B2i32(ch == 0)|base.B2i32(aS == 0) != 0 {
		goto ai
	}
	aU = N
aj:
	cr = m.G1
	if cr == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aX = 1
	cC = m.G1
	if cC == aX {
		r = L
		s = ae
		t = x
		u = c
		v = j
		w = aX
		goto a
	}
	aY = aW
	goto D
ae:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	N = cg
	goto af
al:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aT
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + aV
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = N
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + aV
	aW = 0
	goto f
ag:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aS = co
	goto ah
ai:
	aT = 0
	m.StepsLeft = b - 1
	cp = Fn7465(m, N, aT)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto al
	}
	aU = cp
	goto aj
ak:
	aW = aU
	goto f
E:
	z = F
	goto F
G:
	m.StepsLeft = b - 1
	cF = Fn8223(m, l, e)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		r = z
		s = y
		t = l
		u = c
		v = e
		w = 2
		goto a
	}
	f = cF
	goto H
I:
	G = y
	goto J
K:
	aZ = cH
	goto L
M:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 3) != 0 {
		goto am
	}
	n = G
an:
	do = m.G1
	if do == 0 {
		goto ao
	}
	bg = e
ap:
	ai = n
	aj = bg
	goto N
am:
	O = 0
	cK = m.G1
	if cK == 2 {
		goto aq
	}
	i = f
	A = 27859948
	H = O
	a0 = O
ar:
	cT = m.G1
	if cT == 2 {
		goto as
	}
	af = O
at:
	c0 = m.G1
	if c0 != 0 {
		goto au
	}
	B = base.B2i32(i == 0)
av:
	c1 = m.G1
	if c1 == 0 {
		goto aw
	}
	a3 = O
	Q = H
	R = B
ax:
	c3 = m.G1
	if c3 == 0 {
		goto ay
	}
az:
	c4 = m.G1
	a5 = 0
	if base.B2i32(c4 == a5)|base.B2i32(af == a5) != 0 {
		goto aA
	}
aB:
	c6 = m.G1
	if c6 == 0 {
		goto aC
	}
aD:
	c7 = m.G1
	if c7 == 0 {
		goto aE
	}
	S = Q
	T = R
c:
	c9 = m.G1
	if c9 == 0 {
		goto aF
	}
	ah = A
aG:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(af == 1) != 0 {
		goto aH
	}
aI:
	dd = m.G1
	if dd == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dn = m.G1
	if dn == 1 {
		r = z
		s = G
		t = f
		u = c
		v = e
		w = 3
		goto a
	}
	n = bd
	goto an
aq:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(P)))
	cQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+12))
	i = cP
	A = cQ
	H = cS
	a0 = cR
	goto ar
h:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bc
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(U))) = i
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ba
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	bd = 0
	goto g
as:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	af = cZ
	goto at
au:
	B = a0
	goto av
aw:
	if B != 0 {
		S = H
		T = B
		goto c
	}
	if i&3 != 0 {
		S = H
		T = B
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c2&31 != 12 {
		S = H
		T = B
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	a2 = a1 & -2
	a3 = a2
	Q = a1
	R = a2
	goto ax
ay:
	ag = a3
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == ag {
		goto aD
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ag+52)))
	if a4 != 0 {
		ag = a4
		goto aK
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5108(m, R, A)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		a9 = A
		ba = Q
		bb = R
		bc = 0
		goto h
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	a6 = i + 20
	if Q&1 != 0 {
		goto aL
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = c8
aM:
	bd = a7
	goto g
aL:
	a7 = a6
	goto aM
aF:
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	ah = da
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5109(m, i, ah)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dc = m.G1
	if dc == a8 {
		a9 = ah
		ba = S
		bb = T
		bc = a8
		goto h
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto aN
	}
	bf = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf
	dq = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	*(*int32)(unsafe.Add(a, uint32(dq+144))) = f
	if o < 0 {
		aB = z
		aC = n
		aD = f
		aE = c
		aF = o
		goto e
	}
	if o != 0 {
		V = n
		p = o
		goto P
	}
	bg = o
	goto ap
aN:
	be = *(*int32)(unsafe.Add(a, uint32(n+8)))
	dp = 28749428
	*(*int32)(unsafe.Add(a, _consts[54])) = be
	aB = dp
	aC = n
	aD = f
	aE = be
	aF = o
	goto e
O:
	bh = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bh
	ds = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	*(*int32)(unsafe.Add(a, uint32(ds+144))) = 2
	Y = z
	aq = ai
	ar = aj
	goto d
Q:
	bi = base.B2i32(1073741823 < uint32(p))
	if bi != 0 {
		ak = bi
		goto R
	}
	bj = 1
	Y = p<<(uint(bj)%32) | bj
	aq = V
	ar = p
	goto d
S:
	al = 0
	dv = m.G1
	if dv == 2 {
		goto aO
	}
	I = p
	bk = al
	bl = al
aP:
	dD = m.G1
	if dD == 2 {
		goto aQ
	}
	bm = al
aR:
	dK = m.G1
	if dK == 0 {
		goto aS
	}
	W = bk
	X = bl
aT:
	dM = m.G1
	bo = 0
	if base.B2i32(dM == bo)|base.B2i32(bm == bo) != 0 {
		goto aU
	}
	q = W
aV:
	dP = m.G1
	if dP == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d0 = m.G1
	if d0 == 1 {
		r = ak
		s = V
		t = f
		u = c
		v = p
		w = 4
		goto a
	}
	bt = bs
	goto T
aO:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(am)))
	dB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(am)+8))
	I = dA
	bk = dB
	bl = dC
	goto aP
aX:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = I
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = X
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	bs = 0
	goto i
aQ:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bm = dJ
	goto aR
aS:
	bn = I >> 31
	dL = *(*int32)(unsafe.Add(a, _consts[59]))
	W = dL
	X = bn ^ I - bn
	goto aT
aU:
	an = 1
	m.StepsLeft = b - 1
	dN = Fn4206(m, W, an, an)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == an {
		goto aX
	}
	q = dN
	goto aV
aW:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if ao&16384 != 0 {
		goto aY
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = X
	bq = ao
	br = 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = br
	if I < 0 {
		goto a0
	}
a1:
	bs = q
	goto i
aY:
	bp = ao&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	bq = bp
	br = X
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(q))) = bq & -8193
	goto a1
U:
	m.G0 = c + 16
	m.StepsLeft = b
	return Y
W:
	bu = 0
	bv = 2
	d3 = m.G1
	if d3 == bv {
		goto a2
	}
	aa = Z
	aw = bu
	ax = bv
a3:
	eb = m.G1
	if eb == 2 {
		goto a4
	}
	ay = bu
a5:
	ei = m.G1
	bw = 0
	if base.B2i32(ei == bw)|base.B2i32(ay == bw) != 0 {
		goto a6
	}
	az = aa
a7:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(ay == 1) != 0 {
		goto a8
	}
a9:
	en = m.G1
	if en == 0 {
		goto ba
	}
bb:
	ex = m.G1
	if ex == 1 {
		r = Z
		s = as
		t = at
		u = c
		v = au
		w = 5
		goto a
	}
	goto X
a2:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(av)))
	d9 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aa = d8
	aw = d9
	ax = ea
	goto a3
j:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bz
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = by
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ax
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 12
	goto bb
a4:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ay = eh
	goto a5
a6:
	m.StepsLeft = b - 1
	ej = Fn10834(m, aa, aw, ax)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		by = aa
		bz = 0
		goto j
	}
	az = ej
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5242(m, az)
	a = m.M
	b = m.StepsLeft
	bx = 1
	em = m.G1
	if em == bx {
		by = az
		bz = bx
		goto j
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	eA = *(*int32)(unsafe.Add(a, _consts[54]))
	aG = eA
	goto aa
ab:
	bA = 0
	eC = m.G1
	if eC == 2 {
		goto bc
	}
	ab = aG
	aH = bA
bd:
	eJ = m.G1
	if eJ == 2 {
		goto be
	}
	aI = bA
bf:
	eQ = m.G1
	bC = 0
	if base.B2i32(eQ == bC)|base.B2i32(aI == bC) != 0 {
		goto bg
	}
	aJ = ab
bh:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(aI == 1) != 0 {
		goto bi
	}
bj:
	eV = m.G1
	if eV == 0 {
		goto bk
	}
bl:
	e5 = m.G1
	if e5 == 1 {
		r = aG
		s = aC
		t = aD
		u = aE
		v = aF
		w = 6
		goto a
	}
	goto ac
bc:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 8
	eG = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(bB)))
	eI = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	ab = eH
	aH = eI
	goto bd
k:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = bF
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bE
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = aH
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 8
	goto bl
be:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	aI = eP
	goto bf
bg:
	m.StepsLeft = b - 1
	eR = Fn5194(m, ab, aH)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		bE = ab
		bF = 0
		goto k
	}
	aJ = eR
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5242(m, aJ)
	a = m.M
	b = m.StepsLeft
	bD = 1
	eU = m.G1
	if eU == bD {
		bE = aJ
		bF = bD
		goto k
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP, aQ, c, t int32
	var X, Y, Z, x, y, aR, aS, aT, aU, aV, aW, aX, f, aY, aZ, aa int32
	var ab, a0, J, a1, z, d, g, a2, a3, A, a4, ac, a5, a6, K, a7 int32
	var ad, a8, ae, af, L, B, C, a9, ba, D, bb, bc, ag, bd, N, be int32
	var ah, bf, ai, bg, aj, u, ak, v, w, bh, al, bi, am, bj, an, O int32
	var E, bk, bl, bm, ao, bn, ap, F, G, bo, P, bp, bq, br, bs, bt int32
	var k, bu, bv, bw, bx, by, bz, Q, R, S, H, aq, ar, bA, bB, bC int32
	var bD, bE, bF, bG, as, bH, bI, T, at, U, V, bJ, au, bK, bL, av int32
	var bM, bN, bO, bP, bQ, bR, bS, l, bT, bU, bV, aw, bW, ax, bX, ay int32
	var h, I, bY, bZ, b0, b1, az, b2, aA, aB, b3, b4, b5, aC, aD, b6 int32
	var aE, b7, b8, W, b9, ca, cb, n, o, p, q, r, s, cc, cd, ce int32
	var cf, cg, ch, i, ci, cj, ck int32
	j = 0
	aF = m.G1
	if aF == 2 {
		goto c
	}
	c = l0
	t = l1
	X = j
	Y = j
	Z = j
	x = j
	y = j
d:
	aR = m.G1
	if aR == 2 {
		goto e
	}
	f = j
f:
	aY = m.G1
	if aY == 0 {
		goto g
	}
	z = X
	d = Y
	g = Z
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	A = z
j:
	a4 = m.G1
	ac = 0
	if base.B2i32(a4 == ac)|base.B2i32(f == ac) != 0 {
		goto k
	}
	K = A
l:
	a7 = m.G1
	if a7 == 0 {
		u = K
		ak = d
		v = x
		w = y
		goto m
	}
	ad = K
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	L = ad
	B = x
	C = y
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	D = L
r:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	N = D
t:
	be = m.G1
	if be == 0 {
		goto u
	}
v:
	ah = N
w:
	bf = m.G1
	if bf == 0 {
		goto x
	}
	aj = d
y:
	u = ah
	ak = aj
	v = B
	w = C
m:
	bh = m.G1
	if bh == 0 {
		goto z
	}
	O = u
	E = ak
A:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	ao = O
C:
	bn = m.G1
	if bn == 0 {
		goto D
	}
	F = ao
	G = E
E:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	ax = F
G:
	bX = m.G1
	if bX == 0 {
		goto H
	}
	h = ax
	I = G
I:
	bY = m.G1
	bZ = m.G1
	if bZ != 0 {
		goto J
	}
	if I != 0 {
		aE = c
		goto K
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if b0&32 != 0 {
		goto L
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	az = b1
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = base.B2i32(b2 != 983310)
N:
	if aA != 0 {
		goto O
	}
	aB = 1
P:
	if aB != 0 {
		goto Q
	}
	aD = c
R:
	b6 = m.G1
	if b6 == 0 {
		goto S
	}
	aE = aD
K:
	b7 = m.G1
	if b7 == 0 {
		goto T
	}
	W = aE
U:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
W:
	cb = m.G1
	if cb == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 28
	aJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aK
	t = aQ
	X = aL
	Y = aM
	Z = aN
	x = aO
	y = aP
	goto d
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = s
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 28
	m.StepsLeft = b
	return 0
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	f = aX
	goto f
g:
	aZ = m.G0
	aa = aZ - 16
	m.G0 = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if ab != 0 {
		goto Y
	}
	J = 0
Z:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(J+96))))
	z = base.B2i32(a1 != 1)
	d = J
	g = aa
	goto h
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	J = a0
	goto Z
i:
	if z != 0 {
		ad = z
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[77]))
	A = a3
	goto j
k:
	m.StepsLeft = b - 1
	a5 = Fn8349(m, A, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		n = c
		o = A
		p = d
		q = x
		r = y
		s = 0
		goto a
	}
	K = a5
	goto l
o:
	ae = d + 92
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	L = af
	B = af & -3
	C = ae
	goto p
q:
	if B != 0 {
		ah = L
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, _consts[77]))
	D = ba
	goto r
s:
	m.StepsLeft = b - 1
	bc = Fn8349(m, D, d)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bd = m.G1
	if bd == ag {
		n = c
		o = D
		p = d
		q = B
		r = C
		s = ag
		goto a
	}
	N = bc
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(C))) = N
	goto v
x:
	ai = d + 96
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bg)
	aj = ai
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 10
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	al = u + 20
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	am = bi & 1
	if am != 0 {
		goto aa
	}
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	an = bj
ab:
	O = am
	E = an
	goto A
aa:
	an = al
	goto ab
B:
	m.StepsLeft = b - 1
	bl = Fn8491(m, t, E)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		n = c
		o = O
		p = E
		q = v
		r = w
		s = 2
		goto a
	}
	ao = bl
	goto C
D:
	ap = g + 8
	F = ap
	G = ap
	goto E
F:
	P = 0
	bp = m.G1
	if bp == 2 {
		goto ac
	}
	Q = 4044
	R = F
	S = 4045
	H = G
	aq = P
	ar = P
ad:
	bA = m.G1
	if bA == 2 {
		goto ae
	}
	as = P
af:
	bH = m.G1
	if bH == 0 {
		goto ag
	}
	U = aq
	V = ar
ah:
	bJ = m.G1
	au = 0
	if base.B2i32(bJ == au)|base.B2i32(as == au) != 0 {
		goto ai
	}
	av = H
aj:
	bM = m.G1
	if bM == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bW = m.G1
	if bW == 1 {
		n = c
		o = F
		p = G
		q = v
		r = w
		s = 3
		goto a
	}
	ax = aw
	goto G
ac:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	by = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Q = bu
	R = bv
	S = bw
	H = bx
	aq = bz
	ar = by
	goto ad
al:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = U
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 24
	aw = 0
	goto b
ae:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	as = bG
	goto af
ag:
	bI = m.G0
	T = bI - 16
	m.G0 = T
	m.StepsLeft = b - 1
	at = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = at
	U = at
	V = T
	goto ah
ai:
	m.StepsLeft = b - 1
	bK = Fn5285(m, U, Q, R, S, H)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto al
	}
	av = bK
	goto aj
ak:
	m.G0 = V + 16
	aw = av
	goto b
H:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = ay
	I = base.B2i32(ay == 10)
	goto I
J:
	aA = h
	goto N
L:
	az = h + 12
	goto M
O:
	aB = bY
	goto P
Q:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 4) != 0 {
		goto am
	}
	aC = c
an:
	aD = aC
	goto R
am:
	m.StepsLeft = b - 1
	b4 = Fn8494(m, c, t)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		n = c
		o = h
		p = I
		q = v
		r = w
		s = 4
		goto a
	}
	aC = b4
	goto an
S:
	m.G0 = g + 16
	m.StepsLeft = b
	return t
T:
	b8 = *(*int32)(unsafe.Add(a, _consts[78]))
	W = b8
	goto U
V:
	m.StepsLeft = b - 1
	Fn5068(m, W, 25288343, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		n = W
		o = h
		p = I
		q = v
		r = w
		s = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cB = Fn8399(m, U, C)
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
	cI = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(cI) <= uint32(K) {
		aA = X
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, _consts[20]))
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
	if cN&1 == 0 {
		goto ar
	}
	bf = be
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
	cO = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = cO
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
	c2 = *(*int32)(unsafe.Add(a, _consts[11]))
	bB = *(*int32)(unsafe.Add(a, _consts[12]))
	if bB != 0 {
		aG = bB
		goto r
	}
	m.StepsLeft = b - 1
	bC = Fn11127(m)
	a = m.M
	b = m.StepsLeft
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
	c7 = Fn9528(m, k)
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
	db = Fn9674(m, k)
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
		G = 28510356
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
	bO = 28511836
a1:
	G = bO
	goto d
aZ:
	G = 28510352
	goto d
aY:
	G = 28510348
	goto d
a0:
	bO = 28510284
	goto a1
aK:
	m.StepsLeft = b - 1
	dA = Fn10604(m, ai)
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
	dG = Fn12693(m, bR, 0, dF)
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
	dI = Fn11469(m)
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
	dL = Fn9528(m, c)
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
	dP = Fn9674(m, c)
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
	Fn8392(m, g, 25386475, am)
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
		H = 28510356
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
	b1 = 28511836
bt:
	H = b1
	goto e
br:
	H = 28510352
	goto e
bq:
	H = 28510348
	goto e
bs:
	b1 = 28510284
	goto bt
bc:
	m.StepsLeft = b - 1
	er = Fn10604(m, ar)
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
	ex = Fn12693(m, b4, 0, ew)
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
	ez = Fn11469(m)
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
	eC = Fn9528(m, d)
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
	eG = Fn9674(m, d)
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
	Fn8392(m, t, 25386511, o)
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
func Fn8538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a8, a9, ba, bb, bc, e, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var d, I, x, Z, aE, aa, ab, aF, ac, bm, bn, bo, bp, bq, br, bs int32
	var h, bt, bu, J, y, B, bv, aG, aH, bw, bx, f, by, ad, bz, aI int32
	var c, l, i, bA, bB, K, C, bC, D, bD, bE, bF, bG, bH, n, bI int32
	var bJ, bK, bL, bM, bN, bO, ae, E, af, aJ, aK, L, N, bP, bQ, bR int32
	var bS, bT, bU, bV, O, bW, bX, aL, P, Q, bY, bZ, R, b0, aM, aN int32
	var b1, b2, F, b3, aO, S, b4, aP, b5, aQ, b6, o, b7, aR, b8, aS int32
	var ag, ah, b9, ca, cb, ai, cc, aj, ak, al, am, an, cd, ce, cf, cg int32
	var ch, ci, p, cj, ck, cl, aT, aU, cm, G, cn, co, cp, ao, cq, aV int32
	var T, cr, aW, j, z, cs, ct, cu, ap, cv, cw, cx, U, V, cy, cz int32
	var cA, aq, ar, as, at, cB, aX, cC, cD, cE, cF, cG, aY, cH, cI, au int32
	var aZ, cJ, cK, cL, cM, cN, cO, cP, a0, cQ, cR, W, cS, av, aw, cT int32
	var a1, cU, cV, cW, cX, cY, cZ, c0, c1, a2, c2, c3, c4, c5, c6, X int32
	var A, H, ax, c7, ay, c8, a3, c9, az, Y, aA, da, db, dc, a4, a5 int32
	var aB, dd, aC, de, aD, a6, df, a7, dg, q, r, s, t, u, v, w int32
	var dh, di, dj, dk, dl, dm, g, dn, do, dp int32
	k = 0
	a8 = m.G1
	if a8 == 2 {
		goto f
	}
	d = l0
	I = l1
	x = l2
	Z = k
	aE = k
	aa = k
	ab = k
	aF = k
	ac = k
g:
	bm = m.G1
	if bm == 2 {
		goto h
	}
	h = k
i:
	bt = m.G1
	if bt == 0 {
		goto j
	}
	y = aE
	B = aF
k:
	bv = m.G1
	aG = 0
	if base.B2i32(bv == aG)|base.B2i32(h == aG) != 0 {
		goto l
	}
	f = Z
m:
	by = m.G1
	if by == 0 {
		goto n
	}
	c = aa
	l = ab
	i = ac
o:
	bA = m.G1
	if bA == 0 {
		goto p
	}
	K = f
	C = y
q:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	G = K
s:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	ao = C
u:
	cq = m.G1
	if cq == 0 {
		X = d
		A = G
		H = ao
		ax = l
		goto c
	}
	aV = G
	T = ao
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	j = aV
	z = l
x:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 3) != 0 {
		goto y
	}
	ap = T
z:
	cv = m.G1
	if cv == 0 {
		goto A
	}
	U = d
	V = ap
B:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 4) != 0 {
		goto C
	}
D:
	cA = m.G1
	if cA == 0 {
		a5 = j
		aB = z
		goto E
	}
	aq = U
	ar = j
	as = V
	at = z
F:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 5) != 0 {
		goto G
	}
H:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
	X = aq
	A = ar
	H = as
	ax = at
c:
	c7 = m.G1
	if c7 == 0 {
		goto J
	}
	az = X
	Y = c
	aA = ax
K:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(h == 6) != 0 {
		goto L
	}
M:
	dc = m.G1
	if dc != 0 {
		goto N
	}
	a4 = Y << 2
O:
	a5 = A
	aB = a4
E:
	dd = m.G1
	if dd == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bd
	I = bl
	x = be
	Z = bf
	aE = bg
	aa = bh
	ab = bi
	aF = bj
	ac = bk
	goto g
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = w
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 36
	m.StepsLeft = b
	return 0
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	h = bs
	goto i
j:
	bu = m.G0
	J = bu - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	y = J
	B = J
	goto k
l:
	aH = 0
	m.StepsLeft = b - 1
	bw = Fn4236(m, x, 32, aH)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		q = d
		r = Z
		s = y
		t = aa
		u = ab
		v = ac
		w = aH
		goto a
	}
	f = bw
	goto m
n:
	ad = 1
	bz = base.B2i32(uint32(ad) < uint32(f))
	if uint32(ad) < uint32(f) {
		goto Q
	}
	aI = ad
R:
	c = aI
	l = base.B2i32(uint32(f) < 256)
	i = bz
	goto o
Q:
	aI = f
	goto R
p:
	if l != 0 {
		aV = f
		T = y
		goto v
	}
	bB = base.B2i32(1073741824 <= uint32(f))
	if 1073741824 <= uint32(f) {
		aq = d
		ar = bB
		as = y
		at = l
		goto F
	}
	K = c << 2
	C = y + 12
	goto q
r:
	D = 0
	bD = m.G1
	if bD == 2 {
		goto S
	}
	ae = C
	E = K
	af = 1
	aJ = D
	aK = D
	L = D
	N = D
T:
	bP = m.G1
	if bP == 2 {
		goto U
	}
	O = D
V:
	bW = m.G1
	if bW == 0 {
		goto W
	}
	P = aJ
	Q = aK
X:
	bY = m.G1
	if bY == 0 {
		goto Y
	}
	R = ae
Z:
	b0 = m.G1
	aM = 0
	if base.B2i32(b0 == aM)|base.B2i32(O == aM) != 0 {
		goto aa
	}
ab:
	b2 = m.G1
	if b2 == 0 {
		goto ac
	}
	F = R
ad:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
	S = P
af:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(O == 1) != 0 {
		goto ag
	}
	o = S
ah:
	b7 = m.G1
	if b7 == 0 {
		goto ai
	}
	ag = L
	ah = N
aj:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(O == 2) != 0 {
		goto ak
	}
	ai = F
al:
	cc = m.G1
	if cc == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = 1
	cm = m.G1
	if cm == aU {
		q = d
		r = K
		s = C
		t = c
		u = l
		v = i
		w = aU
		goto a
	}
	G = aT
	goto s
S:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 28
	bH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = bI
	E = bO
	af = bJ
	aJ = bK
	aK = bL
	L = bM
	N = bN
	goto T
b:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = an
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = am
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 28
	aT = 0
	goto d
U:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	O = bV
	goto V
W:
	bX = m.G0
	aL = bX - 16
	m.G0 = aL
	P = base.B2i32(0 <= E)
	Q = aL
	goto X
Y:
	if P != 0 {
		F = ae
		goto ad
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[60]))
	R = bZ
	goto Z
aa:
	aN = 0
	m.StepsLeft = b - 1
	Fn5068(m, R, 25357078, aN)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aj = R
		ak = P
		al = L
		am = N
		an = aN
		goto b
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	aO = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aO
	S = aO
	goto af
ag:
	aP = 0
	m.StepsLeft = b - 1
	b5 = Fn5630(m, S, aP, 32794, 1610612736, aP, 16)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	b6 = m.G1
	if b6 == aQ {
		aj = F
		ak = S
		al = L
		am = N
		an = aQ
		goto b
	}
	o = b5
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5640(m, o)
	a = m.M
	b = m.StepsLeft
	aR = o + 12
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(b8)
	aS = o + 4
	*(*int64)(unsafe.Add(a, uint32(aS))) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	ag = aR
	ah = aS
	goto aj
ak:
	m.StepsLeft = b - 1
	ca = Fn5807(m, E)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aj = F
		ak = o
		al = ag
		am = ah
		an = 2
		goto b
	}
	ai = ca
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = E
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(af)
	m.G0 = Q + 16
	aT = ai
	goto d
t:
	m.StepsLeft = b - 1
	co = Fn4231(m, x, G, c, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		q = d
		r = G
		s = C
		t = c
		u = l
		v = i
		w = 2
		goto a
	}
	ao = co
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	aW = T - (c<<2+15)&-16
	m.G0 = aW
	j = aW
	z = 4
	goto x
y:
	m.StepsLeft = b - 1
	ct = Fn4231(m, x, j, c, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		q = d
		r = j
		s = T
		t = c
		u = z
		v = i
		w = 3
		goto a
	}
	ap = ct
	goto z
A:
	if i != 0 {
		X = d
		A = j
		H = ap
		ax = z
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	cx = *(*int32)(unsafe.Add(a, uint32(d+12)))
	U = cx
	V = cw
	goto B
C:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32, int32))(m, I, V)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		q = U
		r = j
		s = V
		t = c
		u = z
		v = i
		w = 4
		goto a
	}
	goto D
G:
	aX = 0
	cC = m.G1
	if cC == 2 {
		goto an
	}
	au = c
	aZ = aX
ao:
	cJ = m.G1
	if cJ == 2 {
		goto ap
	}
	a0 = aX
aq:
	cQ = m.G1
	if cQ == 0 {
		goto ar
	}
	av = au
	aw = aZ
as:
	cT = m.G1
	a1 = 0
	if base.B2i32(cT == a1)|base.B2i32(a0 == a1) != 0 {
		goto at
	}
au:
	cV = m.G1
	if cV == 0 {
		goto av
	}
aw:
	c5 = m.G1
	if c5 == 1 {
		q = aq
		r = ar
		s = as
		t = c
		u = at
		v = i
		w = 5
		goto a
	}
	goto H
an:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 8
	cG = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aY)))
	cI = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	au = cH
	aZ = cI
	goto ao
ax:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = av
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aw
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	goto aw
ap:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	a0 = cP
	goto aq
ar:
	cR = m.G0
	W = cR - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W))) = au
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 4
	cS = *(*int32)(unsafe.Add(a, _consts[60]))
	av = cS
	aw = W
	goto as
at:
	m.StepsLeft = b - 1
	Fn5068(m, av, 25350251, aw)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto ax
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ay = H >> 31
	if ay^H-ay != 2 {
		goto ay
	}
	a3 = c
az:
	c9 = *(*int32)(unsafe.Add(a, uint32(X+8)))
	az = c9
	Y = a3
	aA = ay
	goto K
ay:
	c8 = *(*int32)(unsafe.Add(a, uint32(A+c<<2-4)))
	a3 = c - base.B2i32(c8 == 1)
	goto az
L:
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32, int32, int32))(m, I, A, Y)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		q = az
		r = A
		s = H
		t = Y
		u = aA
		v = i
		w = 6
		goto a
	}
	goto M
N:
	a4 = aA
	goto O
P:
	if aB != 0 {
		goto aA
	}
aB:
	aC = B + 12
	de = *(*int32)(unsafe.Add(a, uint32(aC)))
	if de == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = a6
	if aD == a6 {
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	a7 = aD + 4
	dg = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = 0
	m.StepsLeft = b - 1
	Fn5832(m, dg, df)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = B + 16
	m.StepsLeft = b
	return x
aA:
	base.MemoryFill(m, a5, int32(0), aB)
	goto aB
}
func Fn8555(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a0, a1, a2, a3, a4, j, a5, a6, a7, a8, a9, ba, bb, c, k int32
	var an, H, ao, l, ap, bc, bd, be, bf, bg, bh, bi, h, bj, bk, aq int32
	var bl, y, ab, E, bm, I, bn, ar, bo, bp, ac, bq, as, n, br, at int32
	var au, bs, av, bt, z, J, aw, ax, K, ad, ay, az, ae, L, af, ag int32
	var bu, ah, bv, bw, bx, by, bz, N, bA, bB, bC, bD, o, O, aA, aB int32
	var bE, bF, bG, bH, bI, bJ, bK, F, bL, bM, aC, bN, P, i, bO, aD int32
	var bP, aE, bQ, bR, aF, bS, bT, aG, Q, bU, bV, aH, bW, R, bX, bY int32
	var bZ, b0, A, b1, b2, b3, b4, S, T, b5, b6, b7, b8, b9, ca, U int32
	var cb, cc, cd, aI, aJ, ce, aK, f, d, e, g, cf, cg, ch, B, aL int32
	var ci, G, cj, ck, cl, cm, aM, C, cn, V, co, cp, cq, cr, cs, W int32
	var ct, cu, cv, cw, X, ai, aN, aO, cx, cy, cz, cA, cB, cC, cD, aP int32
	var cE, cF, cG, aj, ak, cH, aQ, cI, cJ, aR, cK, cL, cM, cN, cO, cP int32
	var cQ, Y, cR, cS, cT, aS, cU, D, cV, aT, cW, cX, cY, aU, Z, aa int32
	var cZ, c0, c1, aV, aW, al, aX, aY, aZ, c2, c3, c4, am, c5, c6, c7 int32
	var p, q, r, s, t, u, v, c8, c9, da, db, dc, dd, w, de, df int32
	var dg int32
	x = 0
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	c = l0
	k = l1
	an = x
	H = x
	ao = x
	l = x
	ap = x
h:
	bc = m.G1
	if bc == 2 {
		goto i
	}
	h = x
j:
	bj = m.G1
	if bj == 0 {
		goto k
	}
	y = an
	ab = ao
	E = ap
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	I = ab
n:
	bn = m.G1
	ar = 0
	if base.B2i32(bn == ar)|base.B2i32(h == ar) != 0 {
		goto o
	}
	ac = H
p:
	bq = m.G1
	if bq == 0 {
		f = y
		d = ac
		e = I
		g = l
		goto b
	}
	as = ac
	n = I
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	ae = y
	L = as
	af = n
	ag = l
s:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	aK = L
u:
	f = ae
	d = aK
	e = af
	g = ag
b:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	B = c
w:
	aL = 1
	ci = m.G1
	if ci != 0 {
		goto x
	}
	G = base.B2i32(B&aL == 0)
y:
	cj = m.G1
	if G|cj == 0 {
		C = B >> (uint(aL) % 32)
		goto z
	}
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	aM = B
B:
	C = aM
z:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 4) != 0 {
		goto C
	}
	D = G
D:
	cV = m.G1
	if cV == 0 {
		goto E
	}
	Z = f
	aa = g
F:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 5) != 0 {
		goto G
	}
H:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	aV = C
	aW = D
	al = Z
	aX = d
	aY = e
	aZ = aa
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	am = aV
L:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 6) != 0 {
		goto M
	}
N:
	c7 = m.G1
	if c7 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 28
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = a5
	k = bb
	an = a6
	H = a7
	ao = a8
	l = a9
	ap = ba
	goto h
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = v
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = E
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 28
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
	h = bi
	goto j
k:
	bk = m.G0
	aq = bk - 16
	m.G0 = aq
	bl = *(*int32)(unsafe.Add(a, _consts[79]))
	y = base.B2i32(bl != c)
	ab = 0
	E = aq
	goto l
m:
	if y != 0 {
		as = H
		n = ab
		goto q
	}
	I = 27861220
	goto n
o:
	m.StepsLeft = b - 1
	bo = Fn8535(m)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		p = c
		q = k
		r = y
		s = H
		t = I
		u = l
		v = 0
		goto a
	}
	ac = bo
	goto p
r:
	if c == 0 {
		goto P
	}
	at = 0
	au = base.B2i32(c&3 == at)
	if au == at {
		goto Q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	av = base.B2i32(bs&31 == 12)
	if av == 0 {
		goto R
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+16)))
	z = bt & -2
	J = z
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.B2i32(J == 27861156)
	if J == 27861156 {
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if ax != 0 {
		J = ax
		goto S
	}
	f = z
	d = 0
	e = n
	g = aw
	goto b
P:
	f = y
	d = 0
	e = n
	g = l
	goto b
Q:
	f = au
	d = 0
	e = n
	g = l
	goto b
R:
	f = av
	d = 0
	e = n
	g = l
	goto b
T:
	K = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if K == 0 {
		aV = c
		aW = k
		al = z
		aX = K
		aY = n
		aZ = aw
		goto J
	}
	ad = z + 56
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	az = base.B2i32(z != 27861256)
	if z != 27861256 {
		f = az
		d = K
		e = ay
		g = ad
		goto b
	}
	ae = az
	L = K
	af = ay
	ag = ad
	goto s
t:
	ah = 0
	bv = m.G1
	if bv == 2 {
		goto U
	}
	o = L
	O = c
	aA = ah
	aB = ah
V:
	bE = m.G1
	if bE == 2 {
		goto W
	}
	F = ah
X:
	bL = m.G1
	if bL == 0 {
		goto Y
	}
	P = aA
	i = aB
Z:
	bO = m.G1
	if P != 0 {
		goto aa
	}
	aD = 1
ab:
	if aD == 0 {
		goto c
	}
	bP = m.G1
	aE = 0
	if base.B2i32(bP == aE)|base.B2i32(F == aE) != 0 {
		goto ac
	}
	aF = P
ad:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
	Q = aF
af:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(F == 1) != 0 {
		goto ag
	}
	R = Q
ah:
	bX = m.G1
	if bX == 0 {
		goto ai
	}
aj:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(F == 2) != 0 {
		goto ak
	}
	A = R
al:
	b1 = m.G1
	if b1 == 0 {
		goto am
	}
an:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(F == 3) != 0 {
		goto ao
	}
c:
	b4 = m.G1
	if b4 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = 1
	ce = m.G1
	if ce == aJ {
		p = c
		q = k
		r = ae
		s = L
		t = af
		u = ag
		v = aJ
		goto a
	}
	aK = aI
	goto u
U:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	bB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	o = bA
	O = bD
	aA = bB
	aB = bC
	goto V
d:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = T
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(U))) = o
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = i
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	aI = 0
	goto e
W:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	F = bK
	goto X
Y:
	bM = m.G0
	aC = bM - 32
	m.G0 = aC
	bN = *(*int32)(unsafe.Add(a, uint32(o+2500)))
	P = bN
	i = aC
	goto Z
aa:
	aD = bO
	goto ab
ac:
	m.StepsLeft = b - 1
	bQ = Fn8537(m, i, 16, o)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		S = P
		T = 0
		goto d
	}
	aF = bQ
	goto ad
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(bT) <= 1 {
		goto aq
	}
	aG = 4
ar:
	Q = aG
	goto af
aq:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	aG = 5
	goto ar
ag:
	m.StepsLeft = b - 1
	bV = Fn4232(m, i, Q, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bW = m.G1
	if bW == aH {
		S = Q
		T = aH
		goto d
	}
	R = bV
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn12692(m, i, 16)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	m.StepsLeft = b - 1
	bZ = Fn8538(m, 27861220, o, R)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		S = R
		T = 2
		goto d
	}
	A = bZ
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	if O == 0 {
		goto c
	}
	if A == 0 {
		goto c
	}
	if A&3 != 0 {
		goto c
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5638(m, O, A)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		S = A
		T = 3
		goto d
	}
	goto c
ap:
	m.G0 = i + 32
	aI = o
	goto e
v:
	m.StepsLeft = b - 1
	cg = Fn7659(m, k)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		p = c
		q = k
		r = f
		s = d
		t = e
		u = g
		v = 2
		goto a
	}
	B = cg
	goto w
x:
	G = k
	goto y
A:
	m.StepsLeft = b - 1
	cl = Fn7439(m, B)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		p = B
		q = G
		r = f
		s = d
		t = e
		u = g
		v = 3
		goto a
	}
	aM = cl
	goto B
C:
	V = 0
	co = m.G1
	if co == 2 {
		goto as
	}
	X = V
	ai = C
	aN = V
	aO = V
at:
	cx = m.G1
	if cx == 2 {
		goto au
	}
	aP = V
av:
	cE = m.G1
	if cE == 0 {
		goto aw
	}
	aj = aN
	ak = aO
ax:
	cH = m.G1
	aQ = 0
	if base.B2i32(cH == aQ)|base.B2i32(aP == aQ) != 0 {
		goto ay
	}
	aR = X
az:
	cK = m.G1
	if cK == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cU = m.G1
	if cU == 1 {
		p = C
		q = G
		r = f
		s = d
		t = e
		u = g
		v = 4
		goto a
	}
	D = aS
	goto D
as:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	cu = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = ct
	ai = cu
	aN = cw
	aO = cv
	goto at
aB:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aj
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	aS = 0
	goto f
au:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aP = cD
	goto av
aw:
	cF = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	cG = Fn4611(m)
	a = m.M
	b = m.StepsLeft
	aj = cF
	ak = cG
	goto ax
ay:
	m.StepsLeft = b - 1
	cI = Fn9507(m, aj, X, ai, ak)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aB
	}
	aR = cI
	goto az
aA:
	aS = aR
	goto f
E:
	aT = D + 16
	cW = *(*int32)(unsafe.Add(a, uint32(e+20)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if cX&32 != 0 {
		goto aC
	}
	aU = aT
aD:
	Z = aU
	aa = cW
	goto F
aC:
	cY = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cY
	goto aD
G:
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32, int32, int32))(m, d, Z, C)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		p = C
		q = D
		r = Z
		s = d
		t = e
		u = aa
		v = 5
		goto a
	}
	goto H
I:
	m.G0 = E + 16
	m.StepsLeft = b
	return D
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c3
	c4 = *(*int32)(unsafe.Add(a, _consts[60]))
	am = c4
	goto L
M:
	m.StepsLeft = b - 1
	Fn5068(m, am, 25205662, E)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		p = am
		q = aW
		r = al
		s = aX
		t = aY
		u = aZ
		v = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	a8 = Fn8588(m, g, y, s, r)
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
	bf = Fn7439(m, l)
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
	bl = Fn7439(m, e)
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
	br = *(*int32)(unsafe.Add(a, _consts[71]))
	af = br
	goto L
M:
	m.StepsLeft = b - 1
	Fn5068(m, af, 25274432, h)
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
func Fn8691(m *base.Module, l0 int32, l1 int32) int32 {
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
	bZ = Fn7659(m, f)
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
	b5 = Fn7659(m, d)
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
	cs = Fn4227(m, F)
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
	cw = Fn4278(m, G)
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
	c1 = Fn4227(m, J)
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
	c5 = Fn4278(m, K)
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
	dj = *(*int32)(unsafe.Add(a, _consts[80]))
	bj = *(*int32)(unsafe.Add(a, _consts[29]))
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
	dO = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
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
	dJ = Fn5631(m, S, P, Q, bo, R, ar)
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
	Fn5632(m, k)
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
	Fn5638(m, c, i)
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
	Fn5638(m, c, g)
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
	Fn10594(m, c)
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
func Fn8792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	d = af
r:
	cr = m.G1
	if cr == 0 {
		goto s
	}
	J = ae
	ak = ag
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
	af = bL
	ag = bK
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
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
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
	cc = Fn4593(m, I)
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
	cf = *(*int32)(unsafe.Add(a, _consts[21]))
	if cf <= aI {
		aj = 0
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aI<<4)+uint32(_consts[22])))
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
	K = *(*int32)(unsafe.Add(a, _consts[82]))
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
		r = d
		s = al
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
	cQ = Fn4593(m, i)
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
	cT = Fn4600(m, aq)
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
	cY = Fn9526(m, Q, as, ar)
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
	base.MemoryCopy(m, A, int32(25177054), int32(70))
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
	dj = Fn8795(m, x, j, l, g, v, A, ac, ad)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		n = c
		o = v
		p = j
		q = k
		r = d
		s = g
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
		r = d
		s = g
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
	dD = Fn4593(m, V)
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
	dG = *(*int32)(unsafe.Add(a, _consts[21]))
	if dG <= ba {
		aw = 0
		goto j
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[22])))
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
		r = d
		s = g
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
	ea = Fn7611(m, D)
	a = m.M
	b = m.StepsLeft
	ax = ea
	goto aY
aZ:
	m.StepsLeft = b - 1
	ec = Fn9544(m, ax, D)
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
		r = d
		s = g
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
	eG = Fn4625(m, E, bq)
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
	eM = Fn4625(m, X, aA)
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
	e1 = Fn9506(m, Y)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		n = Y
		o = Z
		p = j
		q = k
		r = d
		s = g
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
	Fn5638(m, x, z)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		n = z
		o = Z
		p = j
		q = aC
		r = d
		s = g
		t = l
		u = 7
		goto a
	}
	goto W
X:
	m.StepsLeft = b
	return ab
}
func Fn8860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, bs, bt, bu, bv, bw, r, bx, by, bz, bA, bB, C, o, c, av int32
	var aw, bC, bD, bE, bF, bG, bH, bI, e, bJ, bK, ax, ay, bL, s, f int32
	var bM, bN, D, bO, az, aA, bP, bQ, U, bR, aB, bS, bT, bU, bV, bW int32
	var bX, bY, aC, bZ, b0, b1, b2, b3, b4, b5, aD, b6, b7, E, b8, aE int32
	var b9, ca, V, cb, cc, cd, ce, cf, cg, aF, ch, ci, cj, ck, cl, aG int32
	var aH, cm, W, cn, g, co, F, cp, aI, cq, aJ, X, aK, cr, aL, aM int32
	var t, Y, cs, Z, ct, cu, cv, cw, cx, aN, cy, cz, p, aO, cA, cB int32
	var cC, cD, cE, cF, cG, aa, cH, aP, G, aQ, cI, H, cJ, aR, cK, cL int32
	var ab, cM, u, aS, cN, cO, ac, cP, cQ, aT, cR, aU, cS, aV, aW, aX int32
	var cT, cU, cV, cW, cX, cY, aY, cZ, c0, c1, ad, c2, d, c3, aZ, a0 int32
	var c4, c5, v, I, c6, a1, c7, c8, c9, ae, da, a2, db, J, dc, a3 int32
	var dd, de, a4, df, a5, a6, K, a7, af, dg, ag, a8, w, L, N, dh int32
	var ah, di, dj, dk, dl, dm, ai, dn, do, dp, O, aj, ak, dq, dr, ds int32
	var dt, du, dv, dw, al, dx, a9, dy, dz, am, dA, ba, dB, dC, bb, bc int32
	var dD, dE, dF, dG, dH, dI, an, dJ, dK, dL, dM, dN, x, q, y, dO int32
	var bd, dP, dQ, dR, dS, dT, dU, dV, be, dW, dX, dY, dZ, d0, d1, d2 int32
	var bf, d3, d4, P, d5, bg, d6, d7, ao, d8, d9, ea, eb, ec, ed, bh int32
	var ee, ef, eg, eh, ei, bi, ej, Q, ek, el, ap, aq, em, z, en, eo int32
	var ep, eq, er, R, es, et, eu, ev, A, bj, bk, bl, ew, ex, ey, ez int32
	var eA, eB, eC, bm, eD, eE, ar, as, bn, h, at, bo, bp, eF, eG, au int32
	var eH, bq, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, S, eS, eT, eU int32
	var eV, br, eW, i, j, k, l, n, eX, eY, eZ, e0, e1, e2, B, e3 int32
	var e4, e5 int32
	_ = eI
	T = 0
	bs = m.G1
	if bs == 2 {
		goto j
	}
	C = l0
	o = l1
	c = l2
	av = T
	aw = T
k:
	bC = m.G1
	if bC == 2 {
		goto l
	}
	e = T
m:
	bJ = m.G1
	if bJ == 0 {
		goto n
	}
	s = av
	f = aw
o:
	bM = m.G1
	if bM == 0 {
		goto p
	}
	D = C
q:
	bO = m.G1
	az = 0
	if base.B2i32(bO == az)|base.B2i32(e == az) != 0 {
		goto r
	}
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	U = D
u:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	W = U
w:
	cn = m.G1
	if cn == 0 {
		br = W
		goto x
	}
	g = W
y:
	co = m.G1
	if co != 0 {
		goto z
	}
	F = base.B2i32(g <= 0)
A:
	cp = m.G1
	if cp == 0 {
		goto B
	}
	t = o
	Y = F
C:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	d = Y
E:
	c3 = m.G1
	if c3 == 0 {
		goto F
	}
	v = g
	I = t
G:
	c6 = m.G1
	if v != 0 {
		goto H
	}
	a1 = 1
I:
	if a1 != 0 {
		goto J
	}
	a2 = v
K:
	db = m.G1
	if db != 0 {
		goto L
	}
	J = f + 4
M:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	a4 = J
O:
	df = m.G1
	if df == 0 {
		goto P
	}
	K = a4
	a7 = I
	af = d
Q:
	dg = m.G1
	if dg == 0 {
		goto R
	}
	a8 = a7
S:
	w = K
	L = a8
	N = af
d:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
U:
	dN = m.G1
	if dN == 0 {
		goto V
	}
	x = w
	q = L
	y = N
b:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
	Q = x
X:
	ek = m.G1
	if ek == 0 {
		goto Y
	}
	ap = q
	aq = c
Z:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
ab:
	br = Q
x:
	eW = m.G1
	if eW == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 20
	bw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	by = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	C = bx
	o = bB
	c = by
	av = bz
	aw = bA
	goto k
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = n
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = f
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 20
	m.StepsLeft = b
	return 0
l:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	e = bI
	goto m
n:
	bK = m.G0
	ax = 16
	ay = bK - ax
	m.G0 = ay
	bL = *(*int32)(unsafe.Add(a, uint32(c+ax)))
	s = bL
	f = ay
	goto o
p:
	switch s {
	case 0:
	default:
		g = C
		goto y
	case 2:
		U = C
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	D = bN
	goto q
r:
	aA = 0
	m.StepsLeft = b - 1
	Fn5068(m, D, 25300375, aA)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		i = D
		j = o
		k = c
		l = s
		n = aA
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aB = 0
	bS = m.G1
	if bS == 2 {
		goto ad
	}
	aC = aB
ae:
	bZ = m.G1
	if bZ == 2 {
		goto af
	}
	aD = aB
ag:
	b6 = m.G1
	if b6 == 0 {
		goto ah
	}
	E = aC
ai:
	b8 = m.G1
	aE = 0
	if base.B2i32(b8 == aE)|base.B2i32(aD == aE) != 0 {
		goto aj
	}
	V = E
ak:
	cb = m.G1
	if cb == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aH = 1
	cm = m.G1
	if cm == aH {
		i = U
		j = o
		k = c
		l = s
		n = aH
		goto a
	}
	W = aG
	goto w
ad:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aC = bY
	goto ae
am:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aF
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = E
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aF
	aG = 0
	goto e
af:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aD = b5
	goto ag
ah:
	b7 = *(*int32)(unsafe.Add(a, _consts[83]))
	E = b7
	goto ai
aj:
	m.StepsLeft = b - 1
	b9 = Fn5634(m, E, 8, 40)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto am
	}
	V = b9
	goto ak
al:
	*(*int64)(unsafe.Add(a, uint32(V+12))) = 2
	aG = V
	goto e
z:
	F = s
	goto A
B:
	if F != 0 {
		K = g
		a7 = o
		af = F
		goto Q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g<<2+o-4)))
	cq = m.G0
	aJ = 16
	X = cq - aJ
	m.G0 = X
	m.StepsLeft = b - 1
	aK = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aK
	cr = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	m.StepsLeft = b - 1
	aL = Fn10814(m, cr)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + aJ
	aM = base.B2i32(aL == 0)
	if aL == 0 {
		w = g
		L = aI
		N = aM
		goto d
	}
	t = aI
	Y = aM
	goto C
D:
	Z = 0
	ct = m.G1
	if ct == 2 {
		goto an
	}
	p = t
	aO = Z
ao:
	cA = m.G1
	if cA == 2 {
		goto ap
	}
	aa = Z
aq:
	cH = m.G1
	if cH == 0 {
		goto ar
	}
	G = aO
	aQ = Z
as:
	cI = m.G1
	if cI == 0 {
		goto at
	}
	H = G
au:
	cJ = m.G1
	aR = 0
	if base.B2i32(cJ == aR)|base.B2i32(aa == aR) != 0 {
		goto av
	}
	ab = p
aw:
	cM = m.G1
	if cM == 0 {
		goto ax
	}
	u = ab
	aS = H
ay:
	cN = m.G1
	if cN == 0 {
		goto az
	}
	ac = aS
aA:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(aa == 1) != 0 {
		goto aB
	}
	aU = u
aC:
	cS = m.G1
	if cS == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c2 = m.G1
	if c2 == 1 {
		i = g
		j = t
		k = c
		l = Y
		n = 2
		goto a
	}
	d = ad
	goto E
an:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aN)))
	cz = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	p = cy
	aO = cz
	goto ao
f:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aX
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aV
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aW
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 8
	ad = 0
	goto c
ap:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aa = cG
	goto aq
ar:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	G = aP
	aQ = aP & 32768
	goto as
at:
	if aQ != 0 {
		u = p
		aS = G
		goto ay
	}
	H = int32(uint32(G)>>16) & 15
	goto au
av:
	m.StepsLeft = b - 1
	cK = Fn5988(m, p, H)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aV = p
		aW = H
		aX = 0
		goto f
	}
	ab = cK
	goto aw
ax:
	ad = ab
	goto c
az:
	cO = *(*int32)(unsafe.Add(a, uint32(u+28)))
	ac = cO
	goto aA
aB:
	m.StepsLeft = b - 1
	cQ = Fn5988(m, u, ac)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cR = m.G1
	if cR == aT {
		aV = u
		aW = ac
		aX = aT
		goto f
	}
	aU = cQ
	goto aC
aD:
	ad = aU
	goto c
F:
	aZ = g - 1
	if aZ != 0 {
		w = aZ
		L = t
		N = d
		goto d
	}
	a0 = 0
	c4 = base.B2i32(d == 2)
	if d == 2 {
		x = c4
		q = a0
		y = d
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[84]))
	v = c5
	I = a0
	goto G
H:
	a1 = c6
	goto I
J:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 3) != 0 {
		goto aE
	}
	ae = v
aF:
	da = m.G1
	if da == 0 {
		goto aG
	}
aH:
	a2 = ae
	goto K
aE:
	m.StepsLeft = b - 1
	c8 = Fn9980(m, 25198269, 15)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		i = v
		j = I
		k = c
		l = d
		n = 3
		goto a
	}
	ae = c8
	goto aF
aG:
	*(*int32)(unsafe.Add(a, _consts[84])) = ae
	goto aH
L:
	J = a2
	goto M
N:
	a3 = 1
	m.StepsLeft = b - 1
	dd = Fn4484(m, d, 28511144, 0, a3, J)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == a3 {
		i = J
		j = I
		k = c
		l = d
		n = 4
		goto a
	}
	a4 = dd
	goto O
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = base.B2i32(a5&-3 != 0)
	x = a6
	q = base.B2i32(a5 != 10) & a6
	y = d
	goto b
R:
	ag = 0
	if ag <= K {
		x = K
		q = ag
		y = af
		goto b
	}
	a8 = ag
	goto S
T:
	ah = 0
	di = m.G1
	if di == 2 {
		goto aI
	}
	O = w
	aj = ah
	ak = ah
aJ:
	dq = m.G1
	if dq == 2 {
		goto aK
	}
	al = ah
aL:
	dx = m.G1
	a9 = 0
	if base.B2i32(dx == a9)|base.B2i32(al == a9) != 0 {
		goto aM
	}
	am = O
aN:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(al == 1) != 0 {
		goto aO
	}
aP:
	dC = m.G1
	if dC == 0 {
		goto aQ
	}
aR:
	dM = m.G1
	if dM == 1 {
		i = w
		j = L
		k = c
		l = N
		n = 5
		goto a
	}
	goto U
aI:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(ai)))
	do = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	O = dn
	aj = do
	ak = dp
	goto aJ
g:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bc
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bb
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ak
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	goto aR
aK:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	al = dw
	goto aL
aM:
	m.StepsLeft = b - 1
	dy = Fn10834(m, O, aj, ak)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		bb = O
		bc = 0
		goto g
	}
	am = dy
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5242(m, am)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dB = m.G1
	if dB == ba {
		bb = am
		bc = ba
		goto g
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bd = 0
	dP = m.G1
	if dP == 2 {
		goto aS
	}
	be = bd
aT:
	dW = m.G1
	if dW == 2 {
		goto aU
	}
	bf = bd
aV:
	d3 = m.G1
	if d3 == 0 {
		goto aW
	}
	P = be
aX:
	d5 = m.G1
	bg = 0
	if base.B2i32(d5 == bg)|base.B2i32(bf == bg) != 0 {
		goto aY
	}
	ao = P
aZ:
	d8 = m.G1
	if d8 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ej = m.G1
	if ej == 1 {
		i = x
		j = q
		k = c
		l = y
		n = 6
		goto a
	}
	Q = bi
	goto X
aS:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	be = dV
	goto aT
a1:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bh = 4
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + bh
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = P
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + bh
	bi = 0
	goto h
aU:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bf = d2
	goto aV
aW:
	d4 = *(*int32)(unsafe.Add(a, _consts[83]))
	P = d4
	goto aX
aY:
	m.StepsLeft = b - 1
	d6 = Fn5634(m, P, 8, 40)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto a1
	}
	ao = d6
	goto aZ
a0:
	*(*int64)(unsafe.Add(a, uint32(ao+12))) = 2
	bi = ao
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	el = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ap = el + 20
	aq = f + 4
	goto Z
aa:
	z = 0
	en = m.G1
	if en == 2 {
		goto a2
	}
	A = ap
	bj = z
	bk = z
	bl = z
a3:
	ew = m.G1
	if ew == 2 {
		goto a4
	}
	bm = z
a5:
	eD = m.G1
	if eD == 0 {
		goto a6
	}
	h = bj
	at = bk
	bo = bl
	bp = z
a7:
	eF = m.G1
	if eF == 0 {
		goto a8
	}
	au = A
a9:
	eH = m.G1
	bq = 0
	if base.B2i32(eH == bq)|base.B2i32(bm == bq) != 0 {
		goto ba
	}
bb:
	eK = m.G1
	if eK != 0 {
	}
bc:
	eL = m.G1
	if eL == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eV = m.G1
	if eV == 1 {
		i = Q
		j = ap
		k = aq
		l = y
		n = 7
		goto a
	}
	goto ab
a2:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 16
	er = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(R)))
	et = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(R)+12))
	A = es
	bj = et
	bk = ev
	bl = eu
	goto a3
be:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(S))) = au
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = at
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 16
	goto i
a4:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bm = eC
	goto a5
a6:
	eE = m.G0
	ar = eE - 32
	m.G0 = ar
	as = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = as
	bn = *(*int32)(unsafe.Add(a, uint32(A+68)))
	h = ar
	at = bn
	bo = as
	bp = base.B2i32(bn == as)
	goto a7
a8:
	if bp != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 4289
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	eG = *(*int32)(unsafe.Add(a, uint32(A+60)))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = eG
	au = h + 12
	goto a9
ba:
	m.StepsLeft = b - 1
	eI = Fn9438(m, at, 4294, au)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto be
	}
	goto bb
bd:
	m.G0 = h + 32
	goto i
ac:
	m.G0 = f + 16
	m.StepsLeft = b
	return br
}
func Fn8893(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a5, a6, a7, a8, a9, n, ba, bb, bc, bd, be, c, d, ai, aj int32
	var ak, bf, bg, bh, bi, bj, bk, bl, t, bm, al, F, i, bn, am, u int32
	var v, bo, bp, w, x, an, ao, ap, G, H, I, bq, J, y, aq, ar int32
	var K, L, as, br, bs, N, z, at, bt, o, O, bu, au, bv, av, j int32
	var bw, bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG, bH, P, g, aw int32
	var ax, ay, Q, R, bI, bJ, bK, bL, bM, bN, bO, S, bP, bQ, az, aA int32
	var T, e, A, bR, bS, B, p, bT, aB, bU, bV, k, bW, aC, aD, U int32
	var V, bX, bY, W, bZ, b0, aE, b1, b2, b3, b4, aF, b5, aG, X, b6 int32
	var aH, aI, aJ, aK, aL, b7, b8, b9, ca, cb, cc, h, cd, ce, cf, aM int32
	var cg, Y, ch, aN, aO, ci, aP, Z, q, r, C, cj, aQ, ck, cl, aR int32
	var cm, aa, cn, aS, co, aT, cp, cq, cr, cs, ct, aU, cu, cv, ab, ac int32
	var cw, cx, cy, cz, cA, cB, cC, aV, cD, cE, aW, aX, D, ad, aY, aZ int32
	var cF, a0, a1, cG, cH, cI, a2, cJ, cK, cL, cM, cN, cO, cP, a3, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, a4, E, c2, ae, af int32
	var ag, ah, c3, c4, c5, c6, c7, c8, s, c9, da, db int32
	_, _ = b0, cG
	l = 0
	a5 = m.G1
	if a5 == 2 {
		goto m
	}
	c = l0
	d = l1
	ai = l
	aj = l
	ak = l
n:
	bf = m.G1
	if bf == 2 {
		goto o
	}
	t = l
p:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	F = ai
	i = ak
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	u = F
	v = aj
t:
	bo = m.G1
	if bo == 0 {
		goto u
	}
	G = u
	H = v
	I = l
v:
	bq = m.G1
	if bq == 0 {
		goto w
	}
	K = G
	L = H
	as = I
x:
	br = m.G1
	if br == 0 {
		goto y
	}
	o = K
	O = L
z:
	bu = m.G1
	if o != 0 {
		goto A
	}
	au = 1
B:
	if au != 0 {
		goto C
	}
	aO = o
D:
	ci = m.G1
	if ci == 0 {
		goto E
	}
	q = d
	r = aO
	C = O
F:
	cj = m.G1
	if C != 0 {
		goto G
	}
	aQ = 1
H:
	if aQ != 0 {
		goto I
	}
	aS = r
J:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(t == 2) != 0 {
		goto K
	}
d:
	cU = m.G1
	if cU == 0 {
		goto L
	}
e:
	cW = m.G1
	if cW == 0 {
		goto M
	}
f:
	cY = m.G1
	if cY == 0 {
		goto N
	}
O:
	c0 = m.G1
	if c0 == 0 {
		goto P
	}
g:
	c1 = m.G1
	if c1 != 0 {
		goto Q
	}
	a4 = -5
R:
	E = a4
a:
	c2 = m.G1
	if c2 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+16))
	be = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = ba
	d = be
	ai = bb
	aj = bc
	ak = bd
	goto n
b:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = ah
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = i
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 20
	m.StepsLeft = b
	return 0
o:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	t = bl
	goto p
q:
	al = 0
	F = base.B2i32(d == al)
	i = al
	goto r
s:
	if F != 0 {
		E = i
		goto a
	}
	base.MemoryCopy(m, c, d, int32(400))
	am = *(*int32)(unsafe.Add(a, uint32(d+100)))
	u = am
	v = base.B2i32(am == 0)
	goto t
u:
	if v == 0 {
		goto T
	}
	ao = v
U:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	G = base.B2i32(ap == 0)
	H = ao
	I = ap
	goto v
T:
	bp = *(*int32)(unsafe.Add(a, uint32(d+104)))
	w = bp - u
	m.StepsLeft = b - 1
	x = Fn12725(m, w)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto O
	}
	if w != 0 {
		goto V
	}
W:
	an = w + x
	*(*int32)(unsafe.Add(a, uint32(c+104))) = an
	*(*int32)(unsafe.Add(a, uint32(c+100))) = x
	ao = an
	goto U
V:
	base.MemoryCopy(m, x, u, w)
	goto W
w:
	if G == 0 {
		goto X
	}
	aq = H
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(d+56)))
	K = base.B2i32(ar == 0)
	L = aq
	as = ar
	goto x
X:
	J = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	y = Fn12725(m, J)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto Z
	}
	if J != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	aq = y
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto f
aa:
	base.MemoryCopy(m, y, I, J)
	goto ab
y:
	if K == 0 {
		goto ac
	}
	at = L
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(d+68)))
	o = base.B2i32(bt == 0)
	O = at
	goto z
ac:
	bs = *(*int32)(unsafe.Add(a, uint32(d+48)))
	N = bs << 3
	m.StepsLeft = b - 1
	z = Fn12725(m, N)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto ae
	}
	if N != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = z
	at = z
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = 0
	goto e
af:
	base.MemoryCopy(m, z, as, N)
	goto ag
A:
	au = bu
	goto B
C:
	bv = m.G1
	av = 0
	if base.B2i32(bv == av)|base.B2i32(t == av) != 0 {
		goto ah
	}
	Y = o
ai:
	ch = m.G1
	if Y != 0 {
		goto aj
	}
	aN = 1
ak:
	if aN == 0 {
		goto d
	}
	aO = Y
	goto D
ah:
	j = 0
	bw = m.G1
	if bw == 2 {
		goto al
	}
	P = c
	g = d
	aw = j
	ax = j
	ay = j
	Q = j
	R = j
am:
	bI = m.G1
	if bI == 2 {
		goto an
	}
	S = j
ao:
	bP = m.G1
	if bP == 0 {
		goto ap
	}
	T = aw
	e = ax
	A = ay
aq:
	bR = m.G1
	if bR == 0 {
		goto ar
	}
	B = T
	p = A
as:
	bT = m.G1
	aB = 0
	if base.B2i32(bT == aB)|base.B2i32(S == aB) != 0 {
		goto at
	}
	k = B
au:
	bW = m.G1
	if bW == 0 {
		goto av
	}
	U = Q
	V = R
aw:
	bX = m.G1
	if bX == 0 {
		goto ax
	}
	W = g
ay:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(S == 1) != 0 {
		goto az
	}
aA:
	b2 = m.G1
	if b2 == 0 {
		goto aB
	}
h:
	b4 = m.G1
	if b4 == 0 {
		goto aC
	}
aD:
	aF = p
aE:
	b5 = m.G1
	if b5 != 0 {
		goto aF
	}
	aG = 0
aG:
	X = aG
i:
	b6 = m.G1
	if b6 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cg = m.G1
	if cg == 1 {
		ae = d
		af = o
		ag = O
		ah = 0
		goto b
	}
	Y = aM
	goto ai
al:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 28
	bA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = bB
	g = bH
	aw = bC
	ax = bD
	ay = bE
	Q = bF
	R = bG
	goto am
k:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aL
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aK
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 28
	aM = 0
	goto j
an:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	S = bO
	goto ao
ap:
	bQ = m.G0
	az = bQ - 32
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, uint32(g+68)))
	T = aA
	e = az
	A = base.B2i32(aA == 0)
	goto aq
ar:
	if A != 0 {
		aF = A
		goto aE
	}
	bS = *(*int32)(unsafe.Add(a, uint32(T+12)))
	B = bS
	p = -5
	goto as
at:
	m.StepsLeft = b - 1
	bU = Fn9403(m, 27864792, B)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		aH = g
		aI = B
		aJ = Q
		aK = R
		aL = 0
		goto k
	}
	k = bU
	goto au
av:
	if k == 0 {
		X = p
		goto i
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g+68)))
	U = base.B2i32(aD == aC)
	V = aD
	goto aw
ax:
	if U != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4293
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	bY = *(*int32)(unsafe.Add(a, uint32(g+60)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bY
	W = e + 12
	goto ay
az:
	m.StepsLeft = b - 1
	b0 = Fn9438(m, V, 4294, W)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b1 = m.G1
	if b1 == aE {
		aH = W
		aI = k
		aJ = U
		aK = V
		aL = aE
		goto k
	}
	goto aA
aB:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b3 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn9414(m, k)
	a = m.M
	b = m.StepsLeft
	X = p
	goto i
aC:
	*(*int32)(unsafe.Add(a, uint32(P+68))) = k
	goto aD
aF:
	aG = aF
	goto aG
aH:
	m.G0 = e + 32
	aM = X
	goto j
aj:
	aN = ch
	goto ak
E:
	aP = *(*int32)(unsafe.Add(a, uint32(d+392)))
	if aP == 0 {
		E = i
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn12725(m, 400)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+392))) = Z
	q = Z
	r = aP
	C = base.B2i32(Z == 0)
	goto F
G:
	aQ = cj
	goto H
I:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(t == 1) != 0 {
		goto aI
	}
	aa = r
aJ:
	cn = m.G1
	if cn == 0 {
		goto aK
	}
aL:
	aS = aa
	goto J
aI:
	m.StepsLeft = b - 1
	cl = Fn8893(m, q, r)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cm = m.G1
	if cm == aR {
		ae = q
		af = r
		ag = C
		ah = aR
		goto b
	}
	aa = cl
	goto aJ
aK:
	if aa == 0 {
		E = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn12728(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+392))) = 0
	goto aL
K:
	aT = 0
	cp = m.G1
	if cp == 2 {
		goto aM
	}
	ab = c
	ac = aT
aN:
	cw = m.G1
	if cw == 2 {
		goto aO
	}
	aV = aT
aP:
	cD = m.G1
	cE = m.G1
	if cE != 0 {
		goto aQ
	}
	aW = ab + 68
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	D = aW
	ad = aX
	aY = base.B2i32(aX == 0)
aR:
	if aY != 0 {
		goto aS
	}
	aZ = 1
aT:
	if aZ == 0 {
		goto c
	}
	cF = m.G1
	a0 = 0
	if base.B2i32(cF == a0)|base.B2i32(aV == a0) != 0 {
		goto aU
	}
aV:
	cI = m.G1
	if cI == 0 {
		goto aW
	}
c:
	cJ = m.G1
	if cJ == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cT = m.G1
	if cT == 1 {
		ae = q
		af = aS
		ag = C
		ah = 2
		goto b
	}
	goto d
aM:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(aU)))
	cv = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ab = cu
	ac = cv
	goto aN
aY:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = a1
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = D
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ad
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 8
	goto l
aO:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aV = cC
	goto aP
aQ:
	D = ab
	ad = ac
	aY = ac
	goto aR
aS:
	aZ = cD
	goto aT
aU:
	a1 = 0
	m.StepsLeft = b - 1
	cG = Fn9438(m, ad, 4292, a1)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aY
	}
	goto aV
aW:
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a2 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9414(m, a2)
	a = m.M
	b = m.StepsLeft
	goto c
aX:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	goto l
L:
	cV = *(*int32)(unsafe.Add(a, uint32(c+56)))
	m.StepsLeft = b - 1
	Fn12728(m, cV)
	a = m.M
	b = m.StepsLeft
	goto e
M:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12728(m, cX)
	a = m.M
	b = m.StepsLeft
	goto f
N:
	cZ = *(*int32)(unsafe.Add(a, uint32(c+100)))
	m.StepsLeft = b - 1
	Fn12728(m, cZ)
	a = m.M
	b = m.StepsLeft
	goto g
P:
	*(*int32)(unsafe.Add(a, uint32(c+100))) = 0
	goto g
Q:
	a4 = i
	goto R
S:
	m.StepsLeft = b
	return E
}
func Fn10153(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aN, aO, aP, aQ, aR, k, aS, aT, aU, aV, aW, aX, c, d, aj int32
	var r, s, t, aY, aZ, a0, a1, a2, a3, a4, u, a5, F, a6, ak, al int32
	var a7, am, an, X, f, g, a8, v, ao, Y, Z, aa, a9, ap, ba, bb int32
	var aq, n, bc, ar, bd, ab, e, ac, be, bf, h, bg, as, at, G, ad int32
	var w, x, bh, H, ae, af, bi, au, bj, bk, av, bl, aw, ax, bm, i int32
	var ay, az, ag, aA, aB, aC, aD, aE, aF, aG, ah, bn, aH, aI, ai, aJ int32
	var aK, aL, bo, y, o, z, A, B, C, bp, bq, br, I, J, D, K int32
	var L, N, bs, bt, bu, O, P, Q, R, S, T, U, bv, bw, bx, by int32
	var bz, bA, l, bB, bC, bD int32
	var bE, p, aM, bF, j, bG, E, V, W int64
	q = 0
	aN = m.G1
	if aN == 2 {
		goto d
	}
	c = l0
	d = l1
	aj = q
	r = q
	s = q
	t = q
	p = 0
e:
	aY = m.G1
	if aY == 2 {
		goto f
	}
	u = q
g:
	a5 = m.G1
	if a5 != 0 {
		goto h
	}
	F = base.B2i32(d == 0)
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	X = F
	f = r
	g = s
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	Z = X
	aa = t
m:
	a9 = m.G1
	ap = 0
	if base.B2i32(a9 == ap)|base.B2i32(u == ap) != 0 {
		goto n
	}
o:
	bb = m.G1
	if bb == 0 {
		goto p
	}
	aq = Z
	n = aa
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	e = d
	ac = aq
	j = p
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	G = ac
	ad = f
	w = g
	x = n
u:
	bh = m.G1
	if bh == 0 {
		goto v
	}
	af = ad
w:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(u == 1) != 0 {
		goto x
	}
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
	av = af
A:
	bl = m.G1
	if bl != 0 {
		goto B
	}
	aw = G + 20
	ax = 0
	if w&1 == ax {
		goto C
	}
	i = aw
D:
	bG = *(*int64)(unsafe.Add(a, uint32(i)))
	if bG != 0 {
		aI = c
		ai = ax
		aJ = i
		aK = w
		aL = x
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = j
	ay = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ay
	az = ay + 208
	ag = *(*int32)(unsafe.Add(a, uint32(az)))
	if ag != 0 {
		goto F
	}
G:
	*(*int64)(unsafe.Add(a, uint32(e+8))) = j
	*(*int32)(unsafe.Add(a, uint32(az))) = i
	aA = ag
	aB = i
	aC = 1
H:
	aD = aA
	aE = aB
	aF = w
	aG = x
	ah = aC
I:
	bn = m.G1
	if bn == 0 {
		goto J
	}
	aH = ah
K:
	aI = aD
	ai = aH
	aJ = aE
	aK = aF
	aL = aG
E:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	y = aI
	o = e
	z = ai
	A = aJ
	B = aK
	C = aL
	E = j
b:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(u == 2) != 0 {
		goto M
	}
N:
	br = m.G1
	if br == 0 {
		goto O
	}
	I = y
	J = o
	D = z
	K = A
	L = B
	N = C
	V = E
c:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(u == 3) != 0 {
		goto P
	}
Q:
	bu = m.G1
	if bu == 0 {
		goto R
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
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bE = *(*int64)(unsafe.Add(a, uint32(k)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aS
	d = aX
	aj = aT
	r = aU
	s = aV
	t = aW
	p = bE
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = U
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = T
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = W
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 32
	m.StepsLeft = b
	return 0
f:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	u = a4
	goto g
h:
	F = aj
	goto i
j:
	if F != 0 {
		y = c
		o = d
		z = F
		A = r
		B = s
		C = t
		E = p
		goto b
	}
	ak = d & 3
	if ak != 0 {
		y = c
		o = d
		z = ak
		A = r
		B = s
		C = t
		E = p
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = base.B2i32(al&31 != 12)
	if al&31 != 12 {
		y = c
		o = d
		z = a7
		A = r
		B = s
		C = t
		E = p
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16)))
	an = am & -2
	X = an
	f = am
	g = an
	goto k
l:
	v = X
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = base.B2i32(v == 27870528)
	if v == 27870528 {
		aq = v
		n = ao
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if Y != 0 {
		v = Y
		goto S
	}
	Z = Y
	aa = ao
	goto m
n:
	m.StepsLeft = b - 1
	Fn5108(m, g, 27870528)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		O = c
		P = d
		Q = Z
		R = f
		S = g
		T = aa
		W = p
		U = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ar = d + 20
	if f&1 == 0 {
		goto T
	}
	ab = ar
U:
	aM = *(*int64)(unsafe.Add(a, uint32(c+32)))
	bF = *(*int64)(unsafe.Add(a, uint32(ab+8)))
	e = ab
	ac = base.B2i32(aM != bF)
	j = aM
	goto s
T:
	bd = *(*int32)(unsafe.Add(a, uint32(ar)))
	ab = bd
	goto U
t:
	if ac == 0 {
		goto V
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if h == 0 {
		I = c
		J = e
		D = h
		K = f
		L = g
		N = n
		V = j
		goto c
	}
	if h&3 != 0 {
		I = c
		J = e
		D = h
		K = f
		L = g
		N = n
		V = j
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if bg&31 != 12 {
		I = c
		J = e
		D = h
		K = f
		L = g
		N = n
		V = j
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(h+16)))
	at = as & -2
	G = h
	ad = at
	w = as
	x = at
	goto u
V:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = c
	aE = f
	aF = g
	aG = n
	ah = bf + 1
	goto I
v:
	H = ad
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 27869632 {
		av = H
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ae != 0 {
		H = ae
		goto W
	}
	af = ae
	goto w
x:
	m.StepsLeft = b - 1
	Fn5108(m, x, 27869632)
	a = m.M
	b = m.StepsLeft
	au = 1
	bj = m.G1
	if bj == au {
		O = c
		P = e
		Q = G
		R = af
		S = w
		T = x
		W = j
		U = au
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aA = c
	aB = av
	aC = G
	goto H
C:
	bm = *(*int32)(unsafe.Add(a, uint32(aw)))
	i = bm
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ag
	goto G
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	aH = 6
	goto K
L:
	m.StepsLeft = b
	return ai
M:
	m.StepsLeft = b - 1
	Fn5109(m, o, 25209749)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		O = y
		P = o
		Q = z
		R = A
		S = B
		T = C
		W = E
		U = 2
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn5109(m, D, 25171224)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		O = I
		P = J
		Q = D
		R = K
		S = L
		T = N
		W = V
		U = 3
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cf, cg, ch, ci, cj, h, ck, cl, cm, cn, co, cp, cq, cr, e int32
	var d, L, am, bg, an, N, w, cs, ct, cu, cv, cw, cx, cy, i, cz int32
	var cA, bh, c, cB, bi, O, cC, cD, cE, cF, cG, P, cH, cI, cJ, cK int32
	var j, x, C, bj, cL, cM, cN, cO, cP, cQ, cR, ao, cS, y, cT, cU int32
	var bk, bl, bm, Q, R, cV, ap, bn, cW, bo, cX, cY, cZ, bp, c0, bq int32
	var S, T, c1, c2, aq, c3, br, c4, c5, bs, bt, bu, bv, c6, c7, c8 int32
	var c9, da, db, U, dc, dd, de, bw, df, k, dg, V, dh, di, dj, bx int32
	var ar, by, dk, dl, W, f, dm, bz, as, dn, D, do, dp, dq, dr, ds int32
	var E, dt, du, dv, dw, dx, F, z, bA, bB, at, dy, dz, dA, dB, dC int32
	var dD, dE, X, dF, dG, bC, dH, dI, au, l, dJ, Y, dK, bD, dL, dM int32
	var Z, dN, dO, aa, dP, dQ, bE, dR, av, dS, dT, dU, aw, ax, ay, dV int32
	var bF, dW, dX, dY, az, aA, aB, aC, aD, dZ, d0, d1, d2, d3, d4, G int32
	var d5, d6, d7, bG, d8, aE, d9, ab, ea, eb, ec, g, ed, H, ee, ef int32
	var eg, eh, ac, aF, aG, ad, bH, bI, bJ, bK, bL, aH, bM, bN, aI, bO int32
	var bP, aJ, bQ, bR, ei, aK, ej, A, ek, el, ae, em, en, eo, aL, ep int32
	var af, eq, er, es, bS, I, ag, et, ah, aM, aN, aO, aP, eu, bT, ev int32
	var ew, ex, ey, ez, aQ, eA, eB, eC, ai, aR, aS, eD, eE, eF, eG, eH int32
	var eI, eJ, aT, eK, bU, eL, eM, aU, eN, bV, eO, eP, bW, bX, eQ, eR int32
	var eS, eT, eU, eV, aV, eW, eX, eY, eZ, e0, bY, aW, aX, aY, aZ, e1 int32
	var bZ, a0, e2, aj, e3, e4, e5, e6, e7, J, e8, e9, fa, fb, fc, a1 int32
	var ak, b0, a2, b1, fd, fe, ff, fg, fh, fi, fj, a3, fk, b2, a4, a5 int32
	var a6, fl, b3, fm, fn, B, fo, b4, fp, fq, b5, a7, fr, b6, fs, ft int32
	var b7, b8, b9, fu, fv, fw, fx, fy, fz, K, fA, fB, fC, ca, fD, a8 int32
	var fE, fF, a9, fG, fH, fI, fJ, fK, fL, ba, fM, fN, fO, al, bb, bc int32
	var fP, fQ, fR, fS, fT, fU, fV, bd, fW, cb, fX, fY, be, fZ, cc, f0 int32
	var f1, cd, ce, f2, f3, f4, f5, f6, f7, bf, f8, f9, ga, gb, gc, o int32
	var p, q, r, s, t, u, gd, ge, gf, gg, gh, gi, n, gj, gk, gl int32
	_ = dW
	v = 0
	cf = m.G1
	if cf == 2 {
		goto p
	}
	e = l0
	d = l1
	L = l2
	am = v
	bg = v
	an = v
	N = v
	w = v
q:
	cs = m.G1
	if cs == 2 {
		goto r
	}
	i = v
s:
	cz = m.G1
	if cz == 0 {
		goto t
	}
	c = bg
u:
	cB = m.G1
	bi = 0
	if base.B2i32(cB == bi)|base.B2i32(i == bi) != 0 {
		goto v
	}
	k = an
w:
	dg = m.G1
	if dg != 0 {
		goto x
	}
	V = base.B2i32(uint32(e-3) <= 4294967293)
y:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	W = V
	f = N
A:
	dm = m.G1
	if dm == 0 {
		goto B
	}
	as = W
C:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
E:
	aE = as
e:
	d9 = m.G1
	if d9 != 0 {
		goto F
	}
	ab = c + 12
G:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	g = ab
I:
	ed = m.G1
	if ed != 0 {
		goto J
	}
	H = base.B2i32(g == 0)
K:
	ee = m.G1
	if ee == 0 {
		goto L
	}
	A = k
M:
	ek = m.G1
	if ek == 0 {
		goto N
	}
	ae = e
O:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(i == 3) != 0 {
		goto P
	}
	aL = ae
Q:
	ep = m.G1
	if ep == 0 {
		I = aL
		ag = A
		goto b
	}
	af = aL
R:
	eq = m.G1
	if eq == 0 {
		goto S
	}
	bS = af
T:
	I = bS
	ag = A
b:
	et = m.G1
	if et == 0 {
		goto U
	}
	ah = I
	aM = g
	aN = ag
	aO = f
	aP = H
V:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(i == 4) != 0 {
		goto W
	}
X:
	e0 = m.G1
	if e0 == 0 {
		goto Y
	}
	bY = ah
	aW = aM
	aX = aN
	aY = aO
	aZ = aP
Z:
	e1 = m.G1
	if e1 == 0 {
		goto aa
	}
	a0 = bY
ab:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(i == 5) != 0 {
		goto ac
	}
	a8 = a0
ad:
	fE = m.G1
	if fE == 0 {
		goto ae
	}
	a9 = d
af:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
ah:
	gc = m.G1
	if gc == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 32
	cj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	co = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = ck
	d = cr
	L = cl
	am = cm
	bg = cn
	an = co
	N = cp
	w = cq
	goto q
a:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = u
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = t
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 32
	m.StepsLeft = b
	return 0
r:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	i = cy
	goto s
t:
	cA = m.G0
	bh = cA - 16
	m.G0 = bh
	c = bh
	goto u
v:
	O = 0
	cC = m.G1
	if cC == 2 {
		goto aj
	}
	j = L
	x = 27874448
	C = O
	bj = O
ak:
	cL = m.G1
	if cL == 2 {
		goto al
	}
	ao = O
am:
	cS = m.G1
	if cS != 0 {
		goto an
	}
	y = base.B2i32(j == 0)
ao:
	cT = m.G1
	if cT == 0 {
		goto ap
	}
	bm = O
	Q = C
	R = y
aq:
	cV = m.G1
	if cV == 0 {
		goto ar
	}
as:
	cW = m.G1
	bo = 0
	if base.B2i32(cW == bo)|base.B2i32(ao == bo) != 0 {
		goto at
	}
au:
	cY = m.G1
	if cY == 0 {
		goto av
	}
aw:
	cZ = m.G1
	if cZ == 0 {
		goto ax
	}
	S = Q
	T = R
c:
	c1 = m.G1
	if c1 == 0 {
		goto ay
	}
	aq = x
az:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(ao == 1) != 0 {
		goto aA
	}
aB:
	c5 = m.G1
	if c5 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	df = m.G1
	if df == 1 {
		o = e
		p = d
		q = am
		r = an
		s = N
		t = w
		u = 0
		goto a
	}
	k = bw
	goto w
aj:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 16
	cG = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	cI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	j = cH
	x = cI
	C = cK
	bj = cJ
	goto ak
g:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bv
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(U))) = j
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bt
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 16
	bw = 0
	goto f
al:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ao = cR
	goto am
an:
	y = bj
	goto ao
ap:
	if y != 0 {
		S = C
		T = y
		goto c
	}
	if j&3 != 0 {
		S = C
		T = y
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if cU&31 != 12 {
		S = C
		T = y
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bl = bk & -2
	bm = bl
	Q = bk
	R = bl
	goto aq
ar:
	ap = bm
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == ap {
		goto aw
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if bn != 0 {
		ap = bn
		goto aD
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn5108(m, R, x)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		bs = x
		bt = Q
		bu = R
		bv = 0
		goto g
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bp = j + 20
	if Q&1 != 0 {
		goto aE
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = c0
aF:
	bw = bq
	goto f
aE:
	bq = bp
	goto aF
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = c2
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5109(m, j, aq)
	a = m.M
	b = m.StepsLeft
	br = 1
	c4 = m.G1
	if c4 == br {
		bs = aq
		bt = S
		bu = T
		bv = br
		goto g
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	V = am
	goto y
z:
	if V != 0 {
		ah = e
		aM = V
		aN = k
		aO = N
		aP = w
		goto V
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = di
	dj = m.G0
	bx = 16
	ar = dj - bx
	m.G0 = ar
	m.StepsLeft = b - 1
	by = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = by
	dk = *(*int32)(unsafe.Add(a, uint32(by+8)))
	m.StepsLeft = b - 1
	dl = Fn10815(m, dk)
	a = m.M
	b = m.StepsLeft
	m.G0 = ar + bx
	W = base.B2i32(e != 2)
	f = base.B2i32(dl != 0)
	goto A
B:
	if W != 0 {
		aE = W
		goto e
	}
	bz = base.B2i32(f == 0)
	if f == 0 {
		aE = bz
		goto e
	}
	as = bz
	goto C
D:
	D = 0
	do = m.G1
	if do == 2 {
		goto aG
	}
	F = 25179590
	z = D
	bA = D
	bB = D
	at = D
aH:
	dy = m.G1
	if dy == 2 {
		goto aI
	}
	X = D
aJ:
	dF = m.G1
	if dF == 0 {
		goto aK
	}
	au = bA
	l = bB
aL:
	dJ = m.G1
	if dJ == 0 {
		goto aM
	}
	Y = au
aN:
	dK = m.G1
	bD = 0
	if base.B2i32(dK == bD)|base.B2i32(X == bD) != 0 {
		goto aO
	}
	Z = Y
aP:
	dN = m.G1
	if dN == 0 {
		goto aQ
	}
	aa = at
aR:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(X == 1) != 0 {
		goto aS
	}
	av = z
aT:
	dS = m.G1
	if dS == 0 {
		goto aU
	}
	aw = F
	ax = av
	ay = Z
aV:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(X == 2) != 0 {
		goto aW
	}
h:
	dY = m.G1
	if dY == 0 {
		goto aX
	}
i:
	bG = 1
	d8 = m.G1
	if d8 == bG {
		o = e
		p = d
		q = as
		r = k
		s = f
		t = w
		u = bG
		goto a
	}
	goto E
aG:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 20
	ds = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(E)))
	du = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = dt
	z = dx
	bA = du
	bB = dv
	at = dw
	goto aH
d:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aD
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(G))) = az
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aC
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	goto i
aI:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	X = dE
	goto aJ
aK:
	dG = m.G0
	bC = dG - 16
	m.G0 = bC
	m.StepsLeft = b - 1
	dH = Fn11010(m)
	a = m.M
	b = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	au = base.B2i32(dI == 2)
	l = bC
	goto aL
aM:
	if au != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	Y = l + 8
	goto aN
aO:
	m.StepsLeft = b - 1
	dL = Fn11132(m, Y)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		az = F
		aA = z
		aB = Y
		aC = at
		aD = 0
		goto d
	}
	Z = dL
	goto aP
aQ:
	dO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = dO
	goto aR
aS:
	m.StepsLeft = b - 1
	dQ = Fn5076(m, 0, Z, aa, F, z)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dR = m.G1
	if dR == bE {
		az = F
		aA = z
		aB = Z
		aC = aa
		aD = bE
		goto d
	}
	av = dQ
	goto aT
aU:
	dT = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = av
	dU = *(*int32)(unsafe.Add(a, _consts[76]))
	aw = dT
	ax = dU
	ay = l + 12
	goto aV
aW:
	bF = 1
	m.StepsLeft = b - 1
	dW = Fn10987(m, aw, ax, bF, ay)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bF {
		az = aw
		aA = ax
		aB = ay
		aC = aa
		aD = 2
		goto d
	}
	goto h
aX:
	m.G0 = l + 16
	goto i
F:
	ab = aE
	goto G
H:
	m.StepsLeft = b - 1
	eb = Fn10003(m, ab)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		o = e
		p = d
		q = ab
		r = k
		s = f
		t = w
		u = 2
		goto a
	}
	g = eb
	goto I
J:
	H = w
	goto K
L:
	if H != 0 {
		goto j
	}
	if g == 3249 {
		goto aY
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k+24)))
	ac = *(*int32)(unsafe.Add(a, uint32(eh+48)))
	if ac == 0 {
		goto j
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aG <= aF {
		aK = aF
		goto k
	}
	if 174 < uint32(g) {
		goto aZ
	}
	ad = g
a0:
	bH = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	bI = 2
	bJ = bH + aG<<(uint(bI)%32)
	bK = 1
	bL = aG - bK
	aH = ad & bL
	bM = *(*int32)(unsafe.Add(a, uint32(bJ+aH<<(uint(bI)%32))))
	if ad != int32(uint32(bM)>>(uint(bK)%32)) {
		goto a1
	}
	bR = aH
a2:
	ei = *(*int32)(unsafe.Add(a, uint32(bH+bR<<2)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ei
	aK = 1
k:
	if aK != 0 {
		ej = *(*int32)(unsafe.Add(a, uint32(c)+8))
		I = ej
		ag = ac
		goto b
	}
j:
	A = base.B2i32(f == 0)
	goto M
aY:
	ef = *(*int32)(unsafe.Add(a, uint32(k+24)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef+52)))
	I = eg
	ag = k
	goto b
aZ:
	ad = int32(uint32(g) >> 4)
	goto a0
a1:
	bN = aH
	aI = 1
	bO = bM
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bO&1 == 0 {
		aK = aF
		goto k
	}
	bP = 1
	aJ = (bN + aI) & bL
	bQ = *(*int32)(unsafe.Add(a, uint32(bJ+aJ<<2)))
	if ad != int32(uint32(bQ)>>(uint(bP)%32)) {
		bN = aJ
		aI = aI + bP
		bO = bQ
		goto a3
	}
	bR = aJ
	goto a2
N:
	if A != 0 {
		af = e
		goto R
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = el
	goto O
P:
	m.StepsLeft = b - 1
	en = Fn11067(m, ae)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		o = ae
		p = d
		q = g
		r = A
		s = f
		t = H
		u = 3
		goto a
	}
	aL = en
	goto Q
S:
	er = base.B2i32(af == 1)
	if af == 1 {
		bY = er
		aW = g
		aX = A
		aY = f
		aZ = H
		goto Z
	}
	es = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bS = es
	goto T
U:
	m.G0 = c + 16
	m.StepsLeft = b
	return I
W:
	bT = 2
	ev = m.G1
	if ev == bT {
		goto a4
	}
	ai = ah
	aR = 1
	aS = bT
a5:
	eD = m.G1
	if eD == 2 {
		goto a6
	}
	aT = 0
a7:
	eK = m.G1
	bU = 0
	if base.B2i32(eK == bU)|base.B2i32(aT == bU) != 0 {
		goto a8
	}
	aU = ai
a9:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(aT == 1) != 0 {
		goto ba
	}
bb:
	eP = m.G1
	if eP == 0 {
		goto bc
	}
bd:
	eZ = m.G1
	if eZ == 1 {
		o = ah
		p = d
		q = aM
		r = aN
		s = aO
		t = aP
		u = 4
		goto a
	}
	goto X
a4:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 12
	ez = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	ai = eA
	aR = eB
	aS = eC
	goto a5
l:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bX
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bW
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aS
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 12
	goto bd
a6:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	aT = eJ
	goto a7
a8:
	m.StepsLeft = b - 1
	eL = Fn10834(m, ai, aR, aS)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		bW = ai
		bX = 0
		goto l
	}
	aU = eL
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5242(m, aU)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eO = m.G1
	if eO == bV {
		bW = aU
		bX = bV
		goto l
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	a0 = bZ
	goto ab
ac:
	aj = 0
	e3 = m.G1
	if e3 == 2 {
		goto be
	}
	a1 = 25385207
	ak = c
	b0 = aj
	a2 = aj
	b1 = aj
bf:
	fd = m.G1
	if fd == 2 {
		goto bg
	}
	a3 = aj
bh:
	fk = m.G1
	if fk == 0 {
		goto bi
	}
	a5 = b0
	a6 = b1
bj:
	fl = m.G1
	b3 = 0
	if base.B2i32(fl == b3)|base.B2i32(a3 == b3) != 0 {
		goto bk
	}
	B = a5
bl:
	fo = m.G1
	if fo == 0 {
		goto bm
	}
	a7 = a2
bn:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(a3 == 1) != 0 {
		goto bo
	}
bp:
	ft = m.G1
	if ft == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fD = m.G1
	if fD == 1 {
		o = a0
		p = d
		q = aW
		r = aX
		s = aY
		t = aZ
		u = 5
		goto a
	}
	a8 = ca
	goto ad
be:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 20
	e7 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	e9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a1 = e8
	ak = fc
	b0 = e9
	a2 = fa
	b1 = fb
	goto bf
n:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = b9
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = a6
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 20
	ca = 0
	goto m
bg:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	a3 = fj
	goto bh
bi:
	b2 = m.G0
	a4 = b2 - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = ak
	a5 = b2
	a6 = a4
	goto bj
bk:
	m.StepsLeft = b - 1
	fm = Fn9545(m, 120)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		b7 = a5
		b8 = a2
		b9 = 0
		goto n
	}
	B = fm
	goto bl
bm:
	b4 = B + 16
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if fp&32 != 0 {
		goto br
	}
	b5 = b4
bs:
	a7 = b5
	goto bn
br:
	fq = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = fq
	goto bs
bo:
	m.StepsLeft = b - 1
	Fn9396(m, B, a7, a1, ak)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	fs = m.G1
	if fs == b6 {
		b7 = B
		b8 = a7
		b9 = b6
		goto n
	}
	goto bp
bq:
	m.G0 = a6 + 16
	ca = B
	goto m
ae:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = fF
	goto af
ag:
	fH = m.G1
	if fH == 2 {
		goto bt
	}
	al = a8
	bb = L
	bc = a9
bu:
	fP = m.G1
	if fP == 2 {
		goto bv
	}
	bd = 0
bw:
	fW = m.G1
	cb = 0
	if base.B2i32(fW == cb)|base.B2i32(bd == cb) != 0 {
		goto bx
	}
	be = al
by:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(bd == 1) != 0 {
		goto bz
	}
bA:
	f1 = m.G1
	if f1 == 0 {
		goto bB
	}
bC:
	gb = m.G1
	if gb == 1 {
		o = a8
		p = a9
		q = aW
		r = aX
		s = aY
		t = aZ
		u = 6
		goto a
	}
	goto ah
bt:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(ba)))
	fN = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	al = fM
	bb = fN
	bc = fO
	goto bu
o:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = ce
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cd
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bc
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 12
	goto bC
bv:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	bd = fV
	goto bw
bx:
	m.StepsLeft = b - 1
	fX = Fn5136(m, al, bb, bc)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		cd = al
		ce = 0
		goto o
	}
	be = fX
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5242(m, be)
	a = m.M
	b = m.StepsLeft
	cc = 1
	f0 = m.G1
	if f0 == cc {
		cd = be
		ce = cc
		goto o
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bt, bu, bv, bw, bx, e, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, c, ao, ap, o, aG, aq, aH, p, g, ar, d, bJ, bK, bL int32
	var bM, bN, bO, bP, q, bQ, bR, aI, bS, T, l, bT, U, bU, aJ, A int32
	var bV, bW, bX, bY, bZ, V, b0, b1, b2, b3, W, aK, aL, aM, b4, b5 int32
	var b6, b7, b8, b9, ca, aN, cb, cc, as, aO, aP, aQ, aR, aS, cd, X int32
	var ce, aT, Y, aU, Z, cf, aV, cg, aW, aX, aY, aZ, a0, ch, at, au int32
	var ci, a1, av, cj, ck, cl, cm, cn, co, cp, cq, aa, cr, cs, ct, cu int32
	var a2, cv, aw, a3, B, ab, r, cw, ac, a4, ad, C, j, cx, a5, a6 int32
	var ae, cy, ax, cz, cA, cB, cC, cD, a7, cE, cF, a8, a9, cG, cH, cI int32
	var cJ, cK, cL, cM, ba, cN, cO, bb, cP, af, ag, cQ, cR, bc, ah, cS int32
	var bd, cT, cU, be, ay, cV, cW, cX, cY, cZ, c0, c1, bf, c2, c3, c4 int32
	var bg, bh, c5, h, c6, c7, c8, c9, bi, s, ai, da, az, db, aj, D int32
	var E, dc, dd, de, ak, df, dg, bj, t, al, am, an, bk, dh, bl, F int32
	var G, u, H, I, di, dj, dk, bm, n, v, w, x, y, z, dl, dm int32
	var dn, do, dp, dq, aA, dr, ds, dt, aB, J, aC, du, dv, dw, dx, dy int32
	var dz, dA, bn, dB, bo, aD, dC, bp, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var aE, dL, dM, dN, dO, dP, bq, dQ, dR, dS, dT, k, dU, br, dV, dW int32
	var aF, dX, bs, dY, K, L, N, O, P, Q, R, S, dZ, d0, d1, d2 int32
	var d3, d4, f, d5, d6, d7 int32
	i = 0
	bt = m.G1
	if bt == 2 {
		goto n
	}
	c = l0
	ao = l1
	ap = l2
	o = l3
	aG = i
	aq = i
	aH = i
	p = i
	g = i
	ar = i
	d = i
o:
	bJ = m.G1
	if bJ == 2 {
		goto p
	}
	q = i
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	T = aG
	l = aH
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	U = T
u:
	bU = m.G1
	aJ = 0
	if base.B2i32(bU == aJ)|base.B2i32(q == aJ) != 0 {
		goto v
	}
w:
	a2 = U
x:
	cv = m.G1
	if cv == 0 {
		goto y
	}
	B = a2
	ab = aq
	r = ar
z:
	cw = m.G1
	if cw == 0 {
		goto A
	}
	ad = B
	C = ab
	j = p
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	ae = ad
D:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
	h = C
F:
	c6 = m.G1
	if c6 == 0 {
		goto G
	}
	s = ae
	ai = g
H:
	da = m.G1
	if da == 0 {
		goto I
	}
	aj = h
	D = ai
	E = d
J:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(q == 2) != 0 {
		goto K
	}
	ak = aj
L:
	df = m.G1
	if df == 0 {
		goto M
	}
	bj = s
N:
	t = bj
	al = ak
	am = D
	an = E
c:
	if t != 0 {
		goto O
	}
	bk = j
P:
	dh = m.G1
	if dh != 0 {
		goto Q
	}
	bl = bk
R:
	F = t
	G = al
	u = bl
	H = am
	I = an
d:
	di = m.G1
	if di == 0 {
		goto S
	}
	bm = c
T:
	n = bm
	v = F
	w = G
	x = u
	y = H
	z = I
b:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(q == 3) != 0 {
		goto U
	}
V:
	dP = m.G1
	bq = 0
	if r&base.B2i32(dP == bq) == bq {
		goto W
	}
X:
	dS = m.G1
	if dS == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
n:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 44
	bx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = by
	ao = bI
	ap = bz
	o = bA
	aG = bB
	aq = bC
	aH = bD
	p = bE
	g = bF
	ar = bG
	d = bH
	goto o
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = S
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = R
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 44
	m.StepsLeft = b
	return
p:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	q = bP
	goto q
r:
	bR = m.G0
	aI = bR - 16
	m.G0 = aI
	bS = *(*int32)(unsafe.Add(a, _consts[12]))
	T = bS
	l = aI
	goto s
t:
	if T != 0 {
		a2 = T
		goto x
	}
	U = l + 8
	goto u
v:
	A = 0
	bV = m.G1
	if bV == 2 {
		goto aa
	}
	W = U
	aK = A
	aL = A
	aM = A
ab:
	b4 = m.G1
	if b4 == 2 {
		goto ac
	}
	aN = A
ad:
	cb = m.G1
	if cb == 0 {
		goto ae
	}
	aT = A
	Y = aK
	aU = aL
	Z = aM
af:
	cf = m.G1
	if cf == 0 {
		goto ag
	}
	au = aU
ah:
	ci = m.G1
	a1 = 0
	if base.B2i32(ci == a1)|base.B2i32(aN == a1) != 0 {
		goto ai
	}
e:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
f:
	cu = m.G1
	if cu == 1 {
		K = c
		L = U
		N = aq
		O = p
		P = g
		Q = ar
		R = d
		S = 0
		goto a
	}
	goto w
aa:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	b1 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = b0
	aK = b3
	aL = b1
	aM = b2
	goto ab
ak:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = av
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	goto f
ac:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aN = ca
	goto ad
ae:
	cc = m.G0
	as = cc - 16
	m.G0 = as
	aO = *(*int32)(unsafe.Add(a, _consts[11]))
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	if aP != 0 {
		X = aP
		goto g
	}
	m.StepsLeft = b - 1
	aQ = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if aS == aR {
		X = aR
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	X = cd
g:
	ce = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	aT = base.B2i32(X != ce)
	Y = as
	aU = X
	Z = aO
	goto af
ag:
	if aT == 0 {
		goto al
	}
	aX = *(*int32)(unsafe.Add(a, _consts[12]))
	if aX != 0 {
		at = aX
		goto h
	}
	m.StepsLeft = b - 1
	aY = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aY
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	if a0 == aZ {
		at = aZ
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	at = ch
h:
	au = at
	goto ah
al:
	aV = Z + 48
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cg + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	*(*int32)(unsafe.Add(a, uint32(W))) = aW
	goto e
ai:
	av = 0
	m.StepsLeft = b - 1
	Fn11471(m, au, Z, av, av, W)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto ak
	}
	goto e
aj:
	m.G0 = Y + 16
	goto f
y:
	aw = 0
	a3 = base.B2i32(o&3 != aw)
	B = base.B2i32(c == aw)
	ab = a3
	r = a3 | base.B2i32(o == aw)
	goto z
A:
	if B != 0 {
		n = c
		v = B
		w = ab
		x = p
		y = g
		z = d
		goto b
	}
	if c&3 != 0 {
		n = c
		v = B
		w = ab
		x = p
		y = g
		z = d
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = base.B2i32(ac&31 != 28)
	if ac&31 != 28 {
		n = c
		v = ac
		w = a4
		x = p
		y = g
		z = d
		goto b
	}
	ad = base.B2i32(ac&65536 == 0)
	C = a4
	j = c + 16
	goto B
C:
	if ad != 0 {
		F = ad
		G = C
		u = j
		H = g
		I = d
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	a6 = base.B2i32(a5 == 0)
	if a5 == 0 {
		F = a6
		G = C
		u = j
		H = g
		I = d
		goto d
	}
	ae = a6
	goto D
E:
	ax = 0
	cz = m.G1
	if cz == 2 {
		goto am
	}
	a8 = ax
	a9 = ax
an:
	cG = m.G1
	if cG == 2 {
		goto ao
	}
	ba = ax
ap:
	cN = m.G1
	if cN == 0 {
		goto aq
	}
	af = a8
	ag = a9
ar:
	cQ = m.G1
	if cQ == 0 {
		goto as
	}
	ah = af
at:
	cS = m.G1
	bd = 0
	if base.B2i32(cS == bd)|base.B2i32(ba == bd) != 0 {
		goto au
	}
	be = ah
av:
	ay = be
i:
	cV = m.G1
	if cV == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bh = 1
	c5 = m.G1
	if c5 == bh {
		K = c
		L = ae
		N = C
		O = j
		P = g
		Q = r
		R = d
		S = bh
		goto a
	}
	h = bg
	goto F
am:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(a7)))
	cF = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = cE
	a9 = cF
	goto an
ax:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ah
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ag
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	bg = 0
	goto j
ao:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ba = cM
	goto ap
aq:
	cO = m.G0
	bb = cO - 16
	m.G0 = bb
	cP = *(*int32)(unsafe.Add(a, _consts[85]))
	af = cP
	ag = bb
	goto ar
as:
	if af == 0 {
		goto ay
	}
	cR = *(*int32)(unsafe.Add(a, _consts[86]))
	if cR == 0 {
		ay = af
		goto i
	}
	m.StepsLeft = b - 1
	bc = Fn11127(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bc
	ah = bc
	goto at
ay:
	ay = 28494480
	goto i
au:
	m.StepsLeft = b - 1
	cT = Fn11181(m, ah)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto ax
	}
	be = cT
	goto av
aw:
	m.G0 = ag + 16
	bg = ay
	goto j
G:
	if h == 0 {
		goto k
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if c7 != 0 {
		goto k
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if c8 != 1 {
		F = ae
		G = h
		u = j
		H = g
		I = d
		goto d
	}
k:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bi = 0
	s = bi
	ai = base.B2i32(c9&1 == bi)
	goto H
I:
	if ai != 0 {
		t = s
		al = h
		am = ai
		an = d
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if az == 0 {
		t = s
		al = h
		am = az
		an = d
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = db
	D = az
	E = l + 12
	goto J
K:
	m.StepsLeft = b - 1
	dd = Fn9417(m, D, aj, E)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		K = c
		L = s
		N = aj
		O = j
		P = D
		Q = r
		R = E
		S = 2
		goto a
	}
	ak = dd
	goto L
M:
	if ak == 0 {
		t = s
		al = ak
		am = D
		an = E
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bj = dg
	goto N
O:
	bk = t
	goto P
Q:
	bl = j
	goto R
S:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(u+78))))
	if dj&12 == 4 {
		n = c
		v = F
		w = G
		x = u
		y = H
		z = I
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bm = dk
	goto T
U:
	dm = m.G1
	if dm == 2 {
		goto az
	}
	aB = ao
	J = ap
	aC = o
aA:
	du = m.G1
	if du == 2 {
		goto aB
	}
	bn = 0
aC:
	dB = m.G1
	if dB == 0 {
		goto aD
	}
	aD = J
aE:
	dC = m.G1
	bp = 0
	if base.B2i32(dC == bp)|base.B2i32(bn == bp) != 0 {
		goto aF
	}
aG:
	dE = m.G1
	if dE == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dO = m.G1
	if dO == 1 {
		K = n
		L = v
		N = w
		O = x
		P = y
		Q = r
		R = z
		S = 3
		goto a
	}
	goto V
az:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 12
	dq = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(aA)))
	ds = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = dr
	J = ds
	aC = dt
	goto aA
aH:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aC
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	goto l
aB:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bn = dA
	goto aC
aD:
	if 174 < uint32(J) {
		goto aI
	}
	bo = J
aJ:
	aD = bo
	goto aE
aI:
	bo = int32(uint32(J) >> 4)
	goto aJ
aF:
	m.StepsLeft = b - 1
	Fn10024(m, aB, aD, aC)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aH
	}
	goto aG
W:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(q == 4) != 0 {
		goto aK
	}
aL:
	goto X
aK:
	m.StepsLeft = b - 1
	Fn5638(m, n, o)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		K = n
		L = v
		N = w
		O = x
		P = y
		Q = r
		R = z
		S = 4
		goto a
	}
	goto aL
Y:
	dT = *(*int32)(unsafe.Add(a, _consts[12]))
	if dT == 0 {
		goto aM
	}
aN:
	m.G0 = l + 16
	goto Z
aM:
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	dU = *(*int32)(unsafe.Add(a, uint32(k+184)))
	br = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if dU != br {
		goto m
	}
	dV = *(*int32)(unsafe.Add(a, uint32(k+188)))
	dW = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if dV != dW {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10086(m, k, br)
	a = m.M
	b = m.StepsLeft
m:
	aF = k + 48
	dX = *(*int32)(unsafe.Add(a, uint32(aF)))
	bs = dX - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs
	*(*int32)(unsafe.Add(a, uint32(l+8))) = bs
	dY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dY == 0 {
		goto aO
	}
aP:
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(k+44))) = 0
	m.StepsLeft = b - 1
	Fn10068(m, k+40)
	a = m.M
	b = m.StepsLeft
	goto aP
}
func Fn11177(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a0, a1, a2, a3, a4, r, a5, a6, a7, a8, a9, ba, bb, g, an int32
	var ao, G, ap, s, aq, bc, bd, be, bf, bg, bh, bi, f, bj, bk, U int32
	var ar, bl, bm, z, A, w, V, bn, as, bo, at, bp, bq, W, br, H int32
	var bs, bt, bu, bv, bw, bx, au, by, bz, I, X, bA, bB, bC, bD, bE int32
	var bF, bG, bH, av, Y, aw, bI, bJ, ax, bK, bL, bM, bN, bO, bP, bQ int32
	var ay, bR, bS, bT, az, aA, bU, d, bV, aB, bW, bX, Z, e, t, bY int32
	var aC, bZ, b0, b1, b2, b3, J, b4, b5, K, L, b6, b7, b8, h, b9 int32
	var aa, i, u, ca, cb, cc, cd, aD, aE, B, N, ce, cf, C, D, E int32
	var F, cg, O, ch, ci, cj, ck, cl, P, cm, cn, co, cp, x, aF, aG int32
	var aH, cq, cr, cs, ct, cu, cv, cw, ab, cx, cy, y, aI, aJ, aK, cz int32
	var aL, aM, cA, cB, cC, ac, c, ad, Q, cD, aN, cE, cF, ae, cG, aO int32
	var aP, cH, af, ag, cI, aQ, cJ, cK, cL, cM, cN, aR, aS, aT, cO, cP int32
	var cQ, cR, cS, cT, R, cU, cV, cW, aU, cX, ah, cY, aV, aW, aX, aY int32
	var cZ, c0, c1, c2, c3, c4, S, c5, c6, c7, c8, ai, aj, ak, al, c9 int32
	var da, db, dc, dd, de, df, dg, aZ, am, dh, di, dj, dk, dl, dm, dn int32
	var do, T, dp, dq, dr, ds, dt, j, k, l, n, o, p, du, dv, dw int32
	var dx, dy, dz, v, dA, dB, dC int32
	q = 0
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	g = l0
	an = q
	ao = q
	G = q
	ap = q
	s = q
	aq = q
h:
	bc = m.G1
	if bc == 2 {
		goto i
	}
	f = q
j:
	bj = m.G1
	if bj == 0 {
		goto k
	}
	z = an
	A = ao
	w = ap
	V = aq
l:
	bn = m.G1
	if z != 0 {
		goto m
	}
	as = 1
n:
	if as != 0 {
		goto o
	}
	H = z
p:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	d = A
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	e = H
	t = G
t:
	bY = m.G1
	if t != 0 {
		goto u
	}
	aC = 1
v:
	if aC != 0 {
		goto w
	}
	aV = g
	aW = e
	aX = t
	aY = s
x:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 7) != 0 {
		goto y
	}
z:
	dt = m.G1
	if dt == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 28
	a4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = a5
	an = bb
	ao = a6
	G = a8
	ap = a7
	s = a9
	aq = ba
	goto h
a:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = p
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = V
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 28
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
	f = bi
	goto j
k:
	bk = m.G0
	U = bk - 16
	m.G0 = U
	ar = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ar
	bl = *(*int32)(unsafe.Add(a, _consts[87]))
	bm = *(*int32)(unsafe.Add(a, _consts[88]))
	z = bm
	A = bl
	w = ar
	V = U
	goto l
m:
	as = bn
	goto n
o:
	bo = m.G1
	at = 0
	if base.B2i32(bo == at)|base.B2i32(f == at) != 0 {
		goto B
	}
	W = z
C:
	br = m.G1
	if br == 0 {
		goto D
	}
E:
	H = W
	goto p
B:
	m.StepsLeft = b - 1
	bp = Fn9980(m, 25318462, 16)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		j = g
		k = z
		l = A
		n = G
		o = s
		p = 0
		goto a
	}
	W = bp
	goto C
D:
	*(*int32)(unsafe.Add(a, _consts[88])) = W
	goto E
q:
	bt = m.G1
	if bt == 2 {
		goto F
	}
	I = A
	X = H
G:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto H
	}
	av = 0
I:
	if base.B2i32(bA == 0)|base.B2i32(av == 0) != 0 {
		goto J
	}
	ax = I
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = 1
	bU = m.G1
	if bU == aA {
		j = g
		k = H
		l = A
		n = G
		o = s
		p = aA
		goto a
	}
	d = az
	goto r
F:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	bz = *(*int32)(unsafe.Add(a, uint32(au)+4))
	I = by
	X = bz
	goto G
M:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = Y
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = I
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = X
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	az = 0
	goto d
H:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	av = bH
	goto I
J:
	Y = 0
	aw = 1
	m.StepsLeft = b - 1
	bI = Fn10745(m, I, X, Y, aw, Y)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == aw {
		goto M
	}
	ax = bI
	goto K
L:
	az = ax
	goto d
s:
	aB = d + 20
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if bW&1 == 0 {
		goto N
	}
	Z = aB
O:
	e = Z
	t = base.B2i32(Z == 0)
	goto t
N:
	bX = *(*int32)(unsafe.Add(a, uint32(aB)))
	Z = bX
	goto O
u:
	aC = bY
	goto v
w:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
Q:
	b1 = m.G1
	if b1 == 0 {
		goto R
	}
	J = g
S:
	b4 = m.G1
	if b4 == 0 {
		goto T
	}
	K = J
	L = s
U:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	h = t
W:
	b9 = m.G1
	if b9 == 0 {
		goto X
	}
	i = K
	u = L
Y:
	ca = m.G1
	if ca == 0 {
		goto Z
	}
aa:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 4) != 0 {
		goto ab
	}
b:
	cd = m.G1
	if cd == 0 {
		goto ac
	}
	N = e
ad:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 5) != 0 {
		goto ae
	}
af:
	C = i
	D = N
	E = h
	F = u
c:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
	ah = D
ah:
	cY = m.G1
	if cY == 0 {
		goto ai
	}
	aV = C
	aW = ah
	aX = E
	aY = F
	goto x
P:
	m.StepsLeft = b - 1
	Fn11085(m, w, g, 0, e)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		j = g
		k = e
		l = d
		n = t
		o = s
		p = 2
		goto a
	}
	goto Q
R:
	b2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	J = base.B2i32(b3 == 0)
	goto S
T:
	if J != 0 {
		C = J
		D = e
		E = t
		F = s
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	K = b5
	L = e + 12
	goto U
V:
	m.StepsLeft = b - 1
	b7 = Fn11086(m, w, K, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		j = K
		k = e
		l = d
		n = t
		o = L
		p = 3
		goto a
	}
	h = b7
	goto W
X:
	aa = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aa
	i = aa
	u = base.B2i32(aa == 0)
	goto Y
Z:
	if u != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5638(m, d, i)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		j = i
		k = e
		l = d
		n = h
		o = u
		p = 4
		goto a
	}
	goto b
ac:
	aD = 8
	aE = *(*int32)(unsafe.Add(a, uint32(h+aD)))
	*(*int32)(unsafe.Add(a, uint32(e+aD))) = aE
	B = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if B == 0 {
		C = i
		D = B
		E = h
		F = u
		goto c
	}
	if B&3 != 0 {
		C = i
		D = B
		E = h
		F = u
		goto c
	}
	N = B
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5638(m, d, N)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		j = i
		k = N
		l = d
		n = h
		o = u
		p = 5
		goto a
	}
	goto af
ag:
	O = 0
	ch = m.G1
	if ch == 2 {
		goto aj
	}
	x = w
	aF = O
	aG = O
	aH = O
ak:
	cq = m.G1
	if cq == 2 {
		goto al
	}
	ab = O
am:
	cx = m.G1
	if cx == 0 {
		goto an
	}
	c = aF
	ad = aG
	Q = aH
ao:
	cD = m.G1
	aN = 0
	if base.B2i32(cD == aN)|base.B2i32(ab == aN) != 0 {
		goto ap
	}
	ae = ad
aq:
	cG = m.G1
	if cG == 0 {
		goto ar
	}
	af = x
	ag = ae
as:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(ab == 1) != 0 {
		goto at
	}
au:
	cK = m.G1
	if cK == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cX = m.G1
	if cX == 1 {
		j = C
		k = D
		l = d
		n = E
		o = F
		p = 6
		goto a
	}
	ah = aU
	goto ah
aj:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 16
	cl = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	cn = *(*int32)(unsafe.Add(a, uint32(P)+12))
	co = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(P)+4))
	x = cm
	aF = cp
	aG = co
	aH = cn
	goto ak
f:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aT
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aR
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	aU = 0
	goto e
al:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ab = cw
	goto am
an:
	cy = m.G0
	y = cy + -64
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = 10
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = aI
	aJ = 12
	aK = x + aJ
	cz = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = cz
	aL = *(*int32)(unsafe.Add(a, uint32(x+28)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+16)))
	cA = *(*int32)(unsafe.Add(a, uint32(aM+44)))
	cB = *(*int32)(unsafe.Add(a, uint32(aL+aJ)))
	if cA == cB {
		goto aw
	}
	ac = aI
ax:
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = ac
	c = y
	ad = ac
	Q = aK
	goto ao
aw:
	cC = *(*int32)(unsafe.Add(a, uint32(aM+48)))
	ac = cC
	goto ax
ap:
	m.StepsLeft = b - 1
	cE = Fn5807(m, 98328)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		aR = x
		aS = ad
		aT = 0
		goto f
	}
	ae = cE
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	aO = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aO
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO
	aP = c + 8
	m.StepsLeft = b - 1
	Fn12394(m, aP, 5003, 5004, c+28)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	af = aP
	ag = cH
	goto as
at:
	m.StepsLeft = b - 1
	Fn12395(m, af, ag)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cJ = m.G1
	if cJ == aQ {
		aR = af
		aS = ag
		aT = aQ
		goto f
	}
	goto au
av:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(Q))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5735(m, cN)
	a = m.M
	b = m.StepsLeft
	m.G0 = c - -64
	aU = cM
	goto e
ai:
	m.G0 = V + 16
	m.StepsLeft = b
	return ah
y:
	c0 = m.G1
	if c0 == 2 {
		goto ay
	}
	ai = 25299116
	aj = 1046
	ak = 25245063
	al = 25182896
az:
	c9 = m.G1
	da = m.G1
	if da == 2 {
		goto aA
	}
	aZ = 0
aB:
	if base.B2i32(c9 == 0)|base.B2i32(aZ == 0) != 0 {
		goto aC
	}
aD:
	di = m.G1
	if di == 0 {
		goto aE
	}
aF:
	ds = m.G1
	if ds == 1 {
		j = aV
		k = aW
		l = d
		n = aX
		o = aY
		p = 7
		goto a
	}
	goto z
ay:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 16
	c4 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ai = c5
	aj = c6
	ak = c7
	al = c8
	goto az
aG:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = am
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ai
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = al
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	goto aF
aA:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aZ = dg
	goto aB
aC:
	am = 0
	m.StepsLeft = b - 1
	Fn5105(m, ai, aj, ak, al, am, am)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12041(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var g, az, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, c, j, N, O, P, Q, R, S, T, U, aO, aP, aQ, aR, aS int32
	var aT, aU, A, aV, aW, b, V, aX, W, aY, o, p, q, r, s, t int32
	var u, v, aZ, X, k, a0, a1, i, a2, Y, B, a3, C, Z, aa, a4 int32
	var ab, ac, a5, ad, ae, a6, a7, af, ag, a8, l, D, n, E, ah, ai int32
	var a9, ba, bb, w, F, G, H, bc, bd, be, bf, bg, bh, x, bi, bj int32
	var bk, bl, y, I, J, K, bm, bn, bo, bp, bq, br, bs, bt, aj, ak int32
	var bu, bv, al, bw, bx, by, bz, bA, bB, bC, z, bD, bE, bF, am, an int32
	var bG, L, bH, ao, bI, ap, aq, ar, as, at, au, av, aw, ax, bJ, bK int32
	var bL, bM, bN, bO, f, bP, bQ, bR int32
	var d, ay int64
	g = 0
	az = m.G1
	if az == 2 {
		goto c
	}
	c = l0
	j = l1
	N = g
	O = g
	P = g
	Q = g
	R = g
	S = g
	T = g
	U = g
d:
	aO = m.G1
	if aO == 2 {
		goto e
	}
	A = g
f:
	aV = m.G1
	if aV == 0 {
		goto g
	}
	o = N
	p = O
	q = P
	r = Q
	s = R
	t = S
	u = T
	v = U
h:
	aZ = m.G1
	X = 0
	if base.B2i32(aZ == X)|base.B2i32(A == X) != 0 {
		goto i
	}
	i = q
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	l = j
	D = p
	n = r
	E = s
	ah = t
	ai = u
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	w = D
	F = ah
	G = ai
	H = v
n:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(A == 1) != 0 {
		goto o
	}
	L = w
p:
	bH = m.G1
	if bH == 0 {
		goto q
	}
r:
	ao = L
s:
	bI = m.G1
	if bI == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 40
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aE
	j = aN
	N = aF
	O = aG
	P = aH
	Q = aI
	R = aJ
	S = aK
	T = aL
	U = aM
	goto d
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ax
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aw
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 40
	m.StepsLeft = h
	return 0
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	A = aU
	goto f
g:
	aW = m.G0
	b = aW - 96
	m.G0 = b
	V = c + 28
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aX + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	o = b
	p = b + 40
	q = W
	r = aY
	s = b + 32
	t = b + 24
	u = b + 16
	v = b + 8
	goto h
i:
	k = 0
	m.StepsLeft = h - 1
	a0 = Fn11731(m, r, q, 32, p, k, s, k, t, u, k, v, o, k)
	a = m.M
	h = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		ap = j
		aq = p
		ar = q
		as = r
		at = s
		au = t
		av = u
		aw = v
		ax = k
		goto a
	}
	i = a0
	goto j
k:
	Y = 8
	B = j + Y
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	C = j + 4
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	ay = 32
	aa = c + 172
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(i+Y))) = base.I64_extend_i32_u(a3-Z)<<(uint(ay)%64) | base.I64_extend_i32_u(Z-a4)
	ab = 32
	ac = i + ab
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = a5 - ad
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(ae)<<(uint(ay)%64) | base.I64_extend_i32_u(ad-a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = c + ab
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	l = af
	D = base.B2i32(af != a8)
	n = a7
	E = ag
	ah = ac
	ai = ae
	goto l
m:
	if D != 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if n == ba {
		bb = *(*int32)(unsafe.Add(a, uint32(c+40)))
		ao = bb
		goto s
	}
u:
	w = c + 4
	F = c + 40
	G = c + 364
	H = n - l
	goto n
o:
	bd = m.G1
	if bd == 2 {
		goto v
	}
	y = w
	I = G
	J = l
	K = H
w:
	bm = m.G1
	bn = m.G1
	if bn == 2 {
		goto x
	}
	aj = 0
y:
	if base.B2i32(bm == 0)|base.B2i32(aj == 0) != 0 {
		goto z
	}
	al = y
A:
	bw = m.G1
	if bw == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	an = 1
	bG = m.G1
	if bG == an {
		ap = l
		aq = w
		ar = i
		as = n
		at = E
		au = F
		av = G
		aw = H
		ax = an
		goto a
	}
	L = am
	goto p
v:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	bj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bi
	I = bj
	J = bk
	K = bl
	goto w
C:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ak
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = K
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	am = 0
	goto b
x:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	aj = bt
	goto y
z:
	ak = 0
	m.StepsLeft = h - 1
	bu = Fn11653(m, y, I, J, K, ak)
	a = m.M
	h = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto C
	}
	al = bu
	goto A
B:
	am = al
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(F))) = L
	*(*int32)(unsafe.Add(a, uint32(c+36))) = n
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = ao
	m.G0 = o + 96
	m.StepsLeft = h
	return i
}
func Fn12134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aZ, a0, a1, a2, a3, d, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, f, h, i, n, as, V, W, X, Y, Z, u, bf, bg, bh int32
	var bi, bj, bk, bl, s, bm, bn, at, b, bo, au, av, bp, bq, aw, br int32
	var ax, bs, aa, bt, ay, bu, bv, o, v, t, p, w, bw, ab, bx, by int32
	var bz, bA, bB, x, bC, bD, bE, bF, y, z, ac, az, bG, bH, bI, bJ int32
	var bK, bL, bM, aA, bN, aB, j, aC, bO, bP, ad, aD, aE, A, bQ, aF int32
	var aG, bR, bS, aH, ae, bT, bU, bV, bW, bX, bY, bZ, B, b0, b1, b2 int32
	var aI, b3, b4, aJ, aK, C, D, E, F, b5, af, b6, b7, b8, b9, ca int32
	var q, cb, cc, cd, ce, cf, cg, G, ag, ah, ai, aj, aL, ch, ci, cj int32
	var ck, cl, cm, cn, aM, co, aN, k, aO, cp, cq, ak, aP, aQ, H, cr int32
	var aR, cs, ct, aS, l, cu, cv, cw, cx, cy, cz, cA, cB, r, cC, cD int32
	var cE, aT, cF, al, cG, cH, aU, am, cI, aV, cJ, aW, cK, cL, cM, I int32
	var an, ao, ap, aq, ar, cN, aX, cO, cP, aY, cQ, J, K, L, N, O int32
	var P, Q, R, S, T, cR, cS, cT, cU, cV, cW, e, cX, cY, cZ int32
	var c0, c1, c2, c3, U, c4, c5 int64
	g = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	f = l0
	h = l1
	i = l2
	n = l3
	as = g
	V = g
	W = g
	X = g
	Y = g
	Z = g
	u = g
g:
	bf = m.G1
	if bf == 2 {
		goto h
	}
	s = g
i:
	bm = m.G1
	if bm == 0 {
		goto j
	}
	b = as
k:
	bo = m.G1
	au = 0
	if base.B2i32(bo == au)|base.B2i32(s == au) != 0 {
		goto l
	}
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	o = V
	v = W
	t = X
	p = Y
	w = Z
o:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	C = h
	D = v
	E = w
	F = u
s:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(s == 2) != 0 {
		goto t
	}
	al = t
u:
	cG = m.G1
	if cG == 0 {
		goto v
	}
	I = f
	an = C
	ao = i
	ap = o
	aq = D
	ar = p
w:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(s == 3) != 0 {
		goto x
	}
	aY = I
y:
	cQ = m.G1
	if cQ == 0 {
		goto z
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
	f = a4
	h = be
	i = a5
	n = a6
	as = a7
	V = a8
	W = a9
	X = ba
	Y = bb
	Z = bc
	u = bd
	goto g
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = T
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = S
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 44
	m.StepsLeft = c
	return 0
h:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	s = bl
	goto i
j:
	bn = m.G0
	at = bn - 96
	m.G0 = at
	b = at
	goto k
l:
	av = 0
	m.StepsLeft = c - 1
	Fn12133(m, f, n, av)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		J = f
		K = h
		L = i
		N = V
		O = W
		P = X
		Q = Y
		R = Z
		S = u
		T = av
		goto a
	}
	goto m
n:
	aw = h + 2
	br = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	ax = 1
	bs = br | ax
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(bs)
	aa = f + 28
	bt = *(*int32)(unsafe.Add(a, uint32(aa)))
	ay = bt + ax
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	o = aa
	v = bv
	t = ay
	p = bu
	w = b + 88
	goto o
p:
	ab = 0
	bx = m.G1
	if bx == 2 {
		goto A
	}
	y = w
	z = p
	ac = h
	az = ab
B:
	bG = m.G1
	if bG == 2 {
		goto C
	}
	aA = ab
D:
	bN = m.G1
	if bN == 0 {
		goto E
	}
	j = az
	aC = ab
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
H:
	bQ = m.G1
	aF = 0
	if base.B2i32(bQ == aF)|base.B2i32(aA == aF) != 0 {
		goto I
	}
	aH = j
J:
	ae = aH
K:
	bT = m.G1
	if bT == 0 {
		goto L
	}
b:
	aI = 1
	b3 = m.G1
	if b3 == aI {
		J = f
		K = h
		L = i
		N = o
		O = v
		P = t
		Q = p
		R = w
		S = u
		T = aI
		goto a
	}
	goto q
A:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 16
	bB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = bC
	z = bF
	ac = bD
	az = bE
	goto B
M:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	goto b
C:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aA = bM
	goto D
E:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	j = aB
	aC = base.B2i32(aB == 0)
	goto F
G:
	if aC != 0 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aD = bP - ad
	aE = j + ad
	A = (-12 - aE) & 3
	if uint32(aD) < uint32(A) {
		goto c
	}
	if !(uint32(aD-A) < 4) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = A + ad + 4
		ae = A + (aE + 12)
		goto K
	}
c:
	goto H
I:
	aG = 4
	m.StepsLeft = c - 1
	bR = Fn11599(m, z, aG, aG)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto M
	}
	aH = bR
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac
	goto b
r:
	aJ = h + 8
	c0 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c1
	if v == 121 {
		goto N
	}
	aK = 0
O:
	C = aJ
	D = aK
	E = b + 48
	F = b + 40
	goto s
N:
	aK = 4
	goto O
t:
	af = 0
	b6 = m.G1
	if b6 == 2 {
		goto P
	}
	G = p
	ag = t
	ah = D
	ai = E
	aj = F
	aL = af
Q:
	ch = m.G1
	if ch == 2 {
		goto R
	}
	aM = af
S:
	co = m.G1
	if co == 0 {
		goto T
	}
	k = aL
	aO = af
U:
	cp = m.G1
	if cp == 0 {
		goto V
	}
W:
	cr = m.G1
	aR = 0
	if base.B2i32(cr == aR)|base.B2i32(aM == aR) != 0 {
		goto X
	}
	aS = k
Y:
	l = aS
Z:
	cu = m.G1
	if cu == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cF = m.G1
	if cF == 1 {
		J = f
		K = C
		L = i
		N = o
		O = D
		P = t
		Q = p
		R = E
		S = F
		T = 2
		goto a
	}
	al = aT
	goto u
P:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 24
	ca = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	G = cb
	ag = cg
	ah = cc
	ai = cd
	aj = ce
	aL = cf
	goto Q
ab:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = k
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 24
	aT = 0
	goto d
R:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aM = cn
	goto S
T:
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	k = aN
	aO = base.B2i32(aN == 0)
	goto U
V:
	if aO != 0 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aP = cq - ak
	aQ = k + ak
	H = (-12 - aQ) & 3
	if uint32(aP) < uint32(H) {
		goto e
	}
	if !(uint32(aP-H) < 24) {
		*(*int32)(unsafe.Add(a, uint32(k+8))) = H + ak + 24
		l = H + (aQ + 12)
		goto Z
	}
e:
	goto W
X:
	m.StepsLeft = c - 1
	cs = Fn11599(m, G, 24, 4)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto ab
	}
	aS = cs
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ag
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(ah)
	cv = 141
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(cv)
	c2 = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = c3
	aT = l
	goto d
v:
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = cH + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	am = 8
	cI = *(*int32)(unsafe.Add(a, uint32(i+am)))
	aV = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cI - aV
	cJ = *(*int32)(unsafe.Add(a, uint32(f+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV - cJ
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	cK = *(*int32)(unsafe.Add(a, uint32(n+12)))
	cL = *(*int32)(unsafe.Add(a, uint32(n+am)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cK + (cL - aW)
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	I = cM
	an = b + 32
	ao = b + 24
	ap = b + 16
	aq = aU
	ar = b + am
	goto w
x:
	aX = 1
	m.StepsLeft = c - 1
	cO = Fn11851(m, I, aq, aX, an, ao, n, ap, al, 0, ar)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == aX {
		J = I
		K = an
		L = ao
		N = ap
		O = aq
		P = al
		Q = ar
		R = E
		S = F
		T = 3
		goto a
	}
	aY = cO
	goto y
z:
	m.G0 = b + 96
	m.StepsLeft = c
	return aY
}
func Fn12135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aZ, a0, a1, a2, a3, d, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, f, h, i, n, as, V, W, X, Y, Z, u, bf, bg, bh int32
	var bi, bj, bk, bl, s, bm, bn, at, b, bo, au, av, bp, bq, aw, br int32
	var ax, bs, aa, bt, ay, bu, bv, o, v, t, p, w, bw, ab, bx, by int32
	var bz, bA, bB, x, bC, bD, bE, bF, y, z, ac, az, bG, bH, bI, bJ int32
	var bK, bL, bM, aA, bN, aB, j, aC, bO, bP, ad, aD, aE, A, bQ, aF int32
	var aG, bR, bS, aH, ae, bT, bU, bV, bW, bX, bY, bZ, B, b0, b1, b2 int32
	var aI, b3, b4, aJ, aK, C, D, E, F, b5, af, b6, b7, b8, b9, ca int32
	var q, cb, cc, cd, ce, cf, cg, G, ag, ah, ai, aj, aL, ch, ci, cj int32
	var ck, cl, cm, cn, aM, co, aN, k, aO, cp, cq, ak, aP, aQ, H, cr int32
	var aR, cs, ct, aS, l, cu, cv, cw, cx, cy, cz, cA, cB, r, cC, cD int32
	var cE, aT, cF, al, cG, cH, aU, am, cI, aV, cJ, aW, cK, cL, cM, I int32
	var an, ao, ap, aq, ar, cN, aX, cO, cP, aY, cQ, J, K, L, N, O int32
	var P, Q, R, S, T, cR, cS, cT, cU, cV, cW, e, cX, cY, cZ int32
	var c0, c1, c2, c3, U, c4, c5 int64
	g = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	f = l0
	h = l1
	i = l2
	n = l3
	as = g
	V = g
	W = g
	X = g
	Y = g
	Z = g
	u = g
g:
	bf = m.G1
	if bf == 2 {
		goto h
	}
	s = g
i:
	bm = m.G1
	if bm == 0 {
		goto j
	}
	b = as
k:
	bo = m.G1
	au = 0
	if base.B2i32(bo == au)|base.B2i32(s == au) != 0 {
		goto l
	}
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	o = V
	v = W
	t = X
	p = Y
	w = Z
o:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	C = h
	D = v
	E = w
	F = u
s:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(s == 2) != 0 {
		goto t
	}
	al = t
u:
	cG = m.G1
	if cG == 0 {
		goto v
	}
	I = f
	an = C
	ao = i
	ap = o
	aq = D
	ar = p
w:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(s == 3) != 0 {
		goto x
	}
	aY = I
y:
	cQ = m.G1
	if cQ == 0 {
		goto z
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
	f = a4
	h = be
	i = a5
	n = a6
	as = a7
	V = a8
	W = a9
	X = ba
	Y = bb
	Z = bc
	u = bd
	goto g
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = T
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = S
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 44
	m.StepsLeft = c
	return 0
h:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	s = bl
	goto i
j:
	bn = m.G0
	at = bn - 96
	m.G0 = at
	b = at
	goto k
l:
	av = 0
	m.StepsLeft = c - 1
	Fn12133(m, f, n, av)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		J = f
		K = h
		L = i
		N = V
		O = W
		P = X
		Q = Y
		R = Z
		S = u
		T = av
		goto a
	}
	goto m
n:
	aw = h + 2
	br = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	ax = 1
	bs = br | ax
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(bs)
	aa = f + 28
	bt = *(*int32)(unsafe.Add(a, uint32(aa)))
	ay = bt + ax
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	o = aa
	v = bv
	t = ay
	p = bu
	w = b + 88
	goto o
p:
	ab = 0
	bx = m.G1
	if bx == 2 {
		goto A
	}
	y = w
	z = p
	ac = h
	az = ab
B:
	bG = m.G1
	if bG == 2 {
		goto C
	}
	aA = ab
D:
	bN = m.G1
	if bN == 0 {
		goto E
	}
	j = az
	aC = ab
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
H:
	bQ = m.G1
	aF = 0
	if base.B2i32(bQ == aF)|base.B2i32(aA == aF) != 0 {
		goto I
	}
	aH = j
J:
	ae = aH
K:
	bT = m.G1
	if bT == 0 {
		goto L
	}
b:
	aI = 1
	b3 = m.G1
	if b3 == aI {
		J = f
		K = h
		L = i
		N = o
		O = v
		P = t
		Q = p
		R = w
		S = u
		T = aI
		goto a
	}
	goto q
A:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 16
	bB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = bC
	z = bF
	ac = bD
	az = bE
	goto B
M:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	goto b
C:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aA = bM
	goto D
E:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	j = aB
	aC = base.B2i32(aB == 0)
	goto F
G:
	if aC != 0 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aD = bP - ad
	aE = j + ad
	A = (-12 - aE) & 3
	if uint32(aD) < uint32(A) {
		goto c
	}
	if !(uint32(aD-A) < 4) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = A + ad + 4
		ae = A + (aE + 12)
		goto K
	}
c:
	goto H
I:
	aG = 4
	m.StepsLeft = c - 1
	bR = Fn11599(m, z, aG, aG)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto M
	}
	aH = bR
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac
	goto b
r:
	aJ = h + 8
	c0 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c1
	if v == 121 {
		goto N
	}
	aK = 0
O:
	C = aJ
	D = aK
	E = b + 48
	F = b + 40
	goto s
N:
	aK = 4
	goto O
t:
	af = 0
	b6 = m.G1
	if b6 == 2 {
		goto P
	}
	G = p
	ag = t
	ah = D
	ai = E
	aj = F
	aL = af
Q:
	ch = m.G1
	if ch == 2 {
		goto R
	}
	aM = af
S:
	co = m.G1
	if co == 0 {
		goto T
	}
	k = aL
	aO = af
U:
	cp = m.G1
	if cp == 0 {
		goto V
	}
W:
	cr = m.G1
	aR = 0
	if base.B2i32(cr == aR)|base.B2i32(aM == aR) != 0 {
		goto X
	}
	aS = k
Y:
	l = aS
Z:
	cu = m.G1
	if cu == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cF = m.G1
	if cF == 1 {
		J = f
		K = C
		L = i
		N = o
		O = D
		P = t
		Q = p
		R = E
		S = F
		T = 2
		goto a
	}
	al = aT
	goto u
P:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 24
	ca = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	G = cb
	ag = cg
	ah = cc
	ai = cd
	aj = ce
	aL = cf
	goto Q
ab:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = k
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 24
	aT = 0
	goto d
R:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aM = cn
	goto S
T:
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	k = aN
	aO = base.B2i32(aN == 0)
	goto U
V:
	if aO != 0 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aP = cq - ak
	aQ = k + ak
	H = (-12 - aQ) & 3
	if uint32(aP) < uint32(H) {
		goto e
	}
	if !(uint32(aP-H) < 24) {
		*(*int32)(unsafe.Add(a, uint32(k+8))) = H + ak + 24
		l = H + (aQ + 12)
		goto Z
	}
e:
	goto W
X:
	m.StepsLeft = c - 1
	cs = Fn11599(m, G, 24, 4)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto ab
	}
	aS = cs
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ag
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(ah)
	cv = 141
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(cv)
	c2 = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = c3
	aT = l
	goto d
v:
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = cH + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	am = 8
	cI = *(*int32)(unsafe.Add(a, uint32(i+am)))
	aV = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cI - aV
	cJ = *(*int32)(unsafe.Add(a, uint32(f+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV - cJ
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	cK = *(*int32)(unsafe.Add(a, uint32(n+12)))
	cL = *(*int32)(unsafe.Add(a, uint32(n+am)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cK + (cL - aW)
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	I = cM
	an = b + 32
	ao = b + 24
	ap = b + 16
	aq = aU
	ar = b + am
	goto w
x:
	aX = 1
	m.StepsLeft = c - 1
	cO = Fn11775(m, I, aq, aX, an, ao, n, ap, al, 0, ar)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == aX {
		J = I
		K = an
		L = ao
		N = ap
		O = aq
		P = al
		Q = ar
		R = E
		S = F
		T = 3
		goto a
	}
	aY = cO
	goto y
z:
	m.G0 = b + 96
	m.StepsLeft = c
	return aY
}
func Fn12153(m *base.Module, l0 int32, l1 int32) {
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
	Fn11970(m, c)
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
	bx = Fn11642(m, ap)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto b
	}
	aq = 2
	m.StepsLeft = b - 1
	ar = Fn11888(m, r, 0, aq)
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
	Fn11671(m, I, H, J, 2, 213, f)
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
	Fn11970(m, c)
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
	Fn11970(m, c)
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
	Fn12279(m, S, F)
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
	Fn11671(m, W, U, X, V, P, k)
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
func Fn12171(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, bq, br, bs, bt, bu, d, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, l, n, az, aA, T, U, V, W, X, Y, bF, bG, bH, bI, bJ int32
	var bK, bL, y, bM, bN, aB, bO, b, B, bP, C, aC, aD, aE, bQ, Z int32
	var aF, aG, aH, aa, bR, aI, z, D, o, p, q, r, s, t, u, bS int32
	var aJ, aK, ab, bT, bU, bV, bW, bX, h, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, E, ac, ad, ae, af, ag, ah, ai, aL, b7, b8, b9, ca, cb int32
	var cc, cd, aM, ce, aN, j, aO, cf, cg, aj, aP, aQ, F, ch, aR, ci int32
	var cj, aS, e, ck, cl, cm, cn, co, cp, cq, cr, i, cs, ct, cu, aT int32
	var cv, k, cw, v, cx, aU, cy, cz, cA, cB, cC, ak, cD, cE, cF, G int32
	var A, H, cG, cH, cI, cJ, cK, cL, cM, aV, cN, cO, aW, cP, aX, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, al, cZ, c0, c1, aY, c2, c3, aZ int32
	var c4, am, an, a0, a1, a2, a3, a4, c5, a5, c6, ao, ap, aq, ar, as int32
	var at, au, av, aw, c7, a6, c8, c9, da, db, dc, dd, de, a7, df, dg int32
	var dh, di, dj, dk, dl, a8, dm, dn, w, ax, do, a9, dp, dq, dr, ds int32
	var dt, du, dv, dw, ba, dx, dy, dz, dA, dB, dC, dD, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, dE, bk, dF, dG, dH, dI, dJ, dK, dL, bl, dM int32
	var dN, dO, dP, dQ, dR, dS, bm, dT, dU, x, ay, dV, bn, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, bo, d4, d5, d6, d7, d8, d9, ea, I, J, K int32
	var L, N, O, P, Q, R, S, eb, ec, ed, ee, ef, eg, f, eh, ei int32
	var ej int32
	var bp, ek, el, em, en, eo, ep, eq, er, es int64
	_, _ = dp, dW
	g = 0
	bq = m.G1
	if bq == 2 {
		goto e
	}
	l = l0
	n = l1
	az = g
	aA = g
	T = g
	U = g
	V = g
	W = g
	X = g
	Y = g
f:
	bF = m.G1
	if bF == 2 {
		goto g
	}
	y = g
h:
	bM = m.G1
	if bM == 0 {
		goto i
	}
	b = az
	B = aA
j:
	bP = m.G1
	if bP == 0 {
		goto k
	}
	z = l
	D = n
	o = B
	p = T
	q = U
	r = V
	s = W
	t = X
	u = Y
l:
	bS = m.G1
	aJ = 0
	if base.B2i32(bS == aJ)|base.B2i32(y == aJ) != 0 {
		goto m
	}
	k = D
n:
	cw = m.G1
	if cw == 0 {
		goto o
	}
	v = z
p:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(y == 1) != 0 {
		goto q
	}
r:
	c3 = m.G1
	if c3 == 0 {
		goto s
	}
	ao = v
	ap = k
	aq = o
	ar = p
	as = q
	at = r
	au = s
	av = t
	aw = u
t:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(y == 2) != 0 {
		goto u
	}
v:
	dD = m.G1
	if dD == 0 {
		goto w
	}
	bb = ao
	bc = ap
	bd = aq
	be = ar
	bf = as
	bg = at
	bh = au
	bi = av
	bj = aw
x:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(y == 3) != 0 {
		goto y
	}
z:
	ea = m.G1
	if ea == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 40
	bu = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = bv
	n = bE
	az = bw
	aA = bx
	T = by
	U = bz
	V = bA
	W = bB
	X = bC
	Y = bD
	goto f
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = S
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = R
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 40
	m.StepsLeft = c
	return 0
g:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	y = bL
	goto h
i:
	bN = m.G0
	aB = bN - 80
	m.G0 = aB
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	b = aB
	B = base.B2i32(bO != 116)
	goto j
k:
	if B != 0 {
		ao = l
		ap = n
		aq = B
		ar = T
		as = U
		at = V
		au = W
		av = X
		aw = Y
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aC = 8
	aD = *(*int32)(unsafe.Add(a, uint32(n+aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 27891848
	aE = l + 28
	bQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aF = bQ + Z
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD - C
	aG = *(*int32)(unsafe.Add(a, uint32(l+172)))
	aH = C - aG
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	aa = aD - Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa - aG
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	aI = aa - C
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	el = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = en
	z = aI
	D = bR
	o = aa
	p = C
	q = b + 32
	r = aF
	s = b + 24
	t = b + 16
	u = b + aC
	goto l
m:
	aK = 2
	ab = 0
	bT = m.G1
	if bT == aK {
		goto B
	}
	E = D
	ac = r
	ad = aK
	ae = q
	af = s
	ag = t
	ah = u
	ai = b
	aL = ab
C:
	b7 = m.G1
	if b7 == 2 {
		goto D
	}
	aM = ab
E:
	ce = m.G1
	if ce == 0 {
		goto F
	}
	j = aL
	aO = ab
G:
	cf = m.G1
	if cf == 0 {
		goto H
	}
I:
	ch = m.G1
	aR = 0
	if base.B2i32(ch == aR)|base.B2i32(aM == aR) != 0 {
		goto J
	}
	aS = j
K:
	e = aS
L:
	ck = m.G1
	if ck == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cv = m.G1
	if cv == 1 {
		I = z
		J = D
		K = o
		L = p
		N = q
		O = r
		P = s
		Q = t
		R = u
		S = 0
		goto a
	}
	k = aT
	goto n
B:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 36
	bX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = bY
	ac = b6
	ad = bZ
	ae = b0
	af = b1
	ag = b2
	ah = b3
	ai = b4
	aL = b5
	goto C
N:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = j
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 36
	aT = 0
	goto b
D:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aM = cd
	goto E
F:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	j = aN
	aO = base.B2i32(aN == 0)
	goto G
H:
	if aO != 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aP = cg - aj
	aQ = j + aj
	F = (-12 - aQ) & 3
	if uint32(aP) < uint32(F) {
		goto c
	}
	if !(uint32(aP-F) < 48) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = F + aj + 48
		e = F + (aQ + 12)
		goto L
	}
c:
	goto I
J:
	m.StepsLeft = c - 1
	ci = Fn11599(m, E, 48, 4)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto N
	}
	aS = ci
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(ad)
	cl = 144
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cl)
	eo = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = es
	aT = e
	goto b
o:
	if z < 0 {
		bb = z
		bc = k
		bd = o
		be = p
		bf = q
		bg = r
		bh = s
		bi = t
		bj = u
		goto x
	}
	v = k + 40
	goto p
q:
	aU = 0
	cy = m.G1
	if cy == 2 {
		goto O
	}
	G = v
	A = p
	H = o
P:
	cG = m.G1
	if cG == 2 {
		goto Q
	}
	aV = aU
R:
	cN = m.G1
	cO = m.G1
	if cO != 0 {
		goto S
	}
	aW = base.B2i32(uint32(A) <= uint32(H))
T:
	if base.B2i32(cN == 0)&aW == 0 {
		goto U
	}
V:
	cS = m.G1
	if cS == 0 {
		goto W
	}
d:
	aY = 1
	c2 = m.G1
	if c2 == aY {
		I = v
		J = k
		K = o
		L = p
		N = q
		O = r
		P = s
		Q = t
		R = u
		S = aY
		goto a
	}
	goto r
O:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	G = cD
	A = cE
	H = cF
	goto P
X:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(al))) = G
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = H
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	goto d
Q:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aV = cM
	goto R
S:
	aW = aU
	goto T
U:
	cP = m.G1
	aX = 0
	if base.B2i32(cP == aX)|base.B2i32(aV == aX) != 0 {
		goto Y
	}
Z:
	cR = m.G1
	if cR == 0 {
		goto aa
	}
	goto V
Y:
	m.StepsLeft = c - 1
	Fn12573(m, 25283404, 25298865, 10, 25183100)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto X
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(G))) = A
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = H - A
	goto d
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if aZ == 0 {
		goto ab
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(v)))
	am = c4
	an = aZ - 1
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	a1 = 0
	if a0 < a1 {
		goto ad
	}
	a2 = 1
	if an != 0 {
		am = am + a2
		an = an - a2
		goto ac
	}
ad:
	a3 = base.B2i32(a1 <= a0)
ae:
	a4 = k + 2
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if a3 != 0 {
		goto af
	}
	a5 = 0
ag:
	c6 = c5 | a5
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(c6)
	m.G0 = b + 80
	m.StepsLeft = c
	return k
ab:
	a3 = 1
	goto ae
af:
	a5 = 16
	goto ag
u:
	a6 = 0
	c8 = m.G1
	if c8 == 2 {
		goto ah
	}
	a7 = a6
ai:
	df = m.G1
	if df == 2 {
		goto aj
	}
	a8 = a6
ak:
	dm = m.G1
	if dm == 0 {
		goto al
	}
	ax = a7
am:
	do = m.G1
	a9 = 0
	if base.B2i32(do == a9)|base.B2i32(a8 == a9) != 0 {
		goto an
	}
ao:
	dr = m.G1
	if dr == 0 {
		goto ap
	}
aq:
	dC = m.G1
	if dC == 1 {
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = au
		Q = av
		R = aw
		S = 2
		goto a
	}
	goto v
ah:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a7 = de
	goto ai
ar:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ba = 4
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + ba
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = ax
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + ba
	goto aq
aj:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	a8 = dl
	goto ak
al:
	dn = m.G0
	w = dn - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 6862
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 25259226
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 25299136
	*(*int32)(unsafe.Add(a, uint32(w))) = 25316653
	ax = w
	goto am
an:
	m.StepsLeft = c - 1
	dp = Fn12663(m, 28479184, 25402502, ax)
	a = m.M
	c = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto ar
	}
	goto ao
ap:
	m.StepsLeft = c - 1
	Fn12516(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bk = 0
	dF = m.G1
	if dF == 2 {
		goto as
	}
	bl = bk
at:
	dM = m.G1
	if dM == 2 {
		goto au
	}
	bm = bk
av:
	dT = m.G1
	if dT == 0 {
		goto aw
	}
	ay = bl
ax:
	dV = m.G1
	bn = 0
	if base.B2i32(dV == bn)|base.B2i32(bm == bn) != 0 {
		goto ay
	}
az:
	dY = m.G1
	if dY == 0 {
		goto aA
	}
aB:
	d9 = m.G1
	if d9 == 1 {
		I = bb
		J = bc
		K = bd
		L = be
		N = bf
		O = bg
		P = bh
		Q = bi
		R = bj
		S = 3
		goto a
	}
	goto z
as:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bl = dL
	goto at
aC:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + bo
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = ay
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + bo
	goto aB
au:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bm = dS
	goto av
aw:
	dU = m.G0
	x = dU - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 6868
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 25259226
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 25299136
	*(*int32)(unsafe.Add(a, uint32(x))) = 25342518
	ay = x
	goto ax
ay:
	m.StepsLeft = c - 1
	dW = Fn12663(m, 28479184, 25402502, ay)
	a = m.M
	c = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto aC
	}
	goto az
aA:
	m.StepsLeft = c - 1
	Fn12516(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[89])))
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
	Fn11665(m, H, I, E, F, G)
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
	Fn11665(m, O, N, K, L, 214)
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
	Fn11665(m, ae, ad, ab, ac, 216)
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
func Fn12213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aP, aQ, aR, aS, aT, l, aU, aV, aW, aX, aY, aZ, a0, a1, n int32
	var d, E, R, S, T, U, V, a2, a3, a4, a5, a6, a7, a8, W, a9 int32
	var ba, X, Y, F, c, x, k, t, bb, Z, aa, ab, ac, ad, ae, af int32
	var G, e, ag, bc, ah, bd, h, v, y, ai, z, A, aj, ak, al, am int32
	var an, H, B, C, ao, w, ap, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, f, aq, bo, bp, I, bq, br, J, ar, K, D, L, bs, as, bt int32
	var bu, N, at, au, av, aw, bv, ax, ay, bw, az, aA, O, aB, o, i int32
	var aC, aD, aE, aF, aG, aH, aI, p, j, aJ, bx, aK, by, q, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, g, aL, P, aM, r, bL int32
	var aN, Q, bM, bN, bO, bP, bQ, bR, bS, s, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var aO, cc, cd, ce, cf, cg, ch int64
	u = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	n = l0
	d = l1
	E = l2
	R = u
	S = u
	T = u
	U = u
	V = u
i:
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	W = u
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	F = E
	c = R
	x = S
	k = T
	t = V
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	I = F
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	J = n
	ar = I
	K = U
q:
	D = ar
	L = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	as = 0
	if base.B2i32(bs == as)|base.B2i32(W == as) != 0 {
		goto s
	}
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	av = L
v:
	aw = av
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	aN = aw
y:
	Q = aN
f:
	bM = m.G1
	if bM == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 32
	aT = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = aU
	d = a1
	E = aV
	R = aW
	S = aX
	T = aY
	U = aZ
	V = a0
	goto i
A:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = t
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 32
	m.StepsLeft = b
	return 0
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	W = a8
	goto k
l:
	ba = m.G0
	X = ba - 16
	m.G0 = X
	Y = *(*int32)(unsafe.Add(a, uint32(n+72)))
	F = Y
	c = E - d
	x = base.B2i32(7 < uint32(Y))
	k = X
	t = n + 68
	goto m
n:
	if x != 0 {
		bp = *(*int32)(unsafe.Add(a, uint32(n+80)))
		I = bp
		goto o
	}
	if F == 0 {
		goto B
	}
	Z = 8
	aa = c - Z
	ab = 4
	ac = c - ab
	ad = 2
	ae = c - ad
	af = 0
	G = ab
	e = af
	ag = af
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	ah = G + bc
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if c != bd {
		f = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(ah-4)))
	if base.B2i32(uint32(c) < 17) == 0 {
		goto D
	}
	if base.B2i32(uint32(c) < uint32(Z)) == 0 {
		goto E
	}
	if 4 <= uint32(c) {
		goto F
	}
	if base.B2i32(uint32(c) < uint32(ad)) == 0 {
		goto G
	}
	if c != 1 {
		goto d
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bm != bn {
		f = e
		goto a
	}
d:
	f = e + 1
a:
	aq = ag + 1
	bo = *(*int32)(unsafe.Add(a, uint32(n+72)))
	if uint32(aq) < uint32(bo) {
		G = G + 8
		e = f
		ag = aq
		goto C
	}
	Q = f
	goto f
B:
	Q = 0
	goto f
D:
	v = 0
	if 32 <= uint32(c) {
		goto H
	}
	H = v
I:
	B = c - 8
	if uint32(B) <= uint32(H) {
		goto g
	}
	C = H
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(h+C)))
	b5 = *(*int64)(unsafe.Add(a, uint32(d+C)))
	if b4 == b5 {
		goto K
	}
	ap = 0
L:
	if ap != 0 {
		goto d
	}
	f = e
	goto a
e:
	ap = w
	goto L
H:
	y = v
	ai = c
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = d + y
	bW = *(*int64)(unsafe.Add(a, uint32(z)))
	A = h + y
	bX = *(*int64)(unsafe.Add(a, uint32(A)))
	if bW != bX {
		w = v
		goto e
	}
	aj = 8
	bY = *(*int64)(unsafe.Add(a, uint32(z+aj)))
	bZ = *(*int64)(unsafe.Add(a, uint32(A+aj)))
	if bY != bZ {
		w = v
		goto e
	}
	ak = 16
	b0 = *(*int64)(unsafe.Add(a, uint32(z+ak)))
	b1 = *(*int64)(unsafe.Add(a, uint32(A+ak)))
	if b0 != b1 {
		w = v
		goto e
	}
	al = 24
	b2 = *(*int64)(unsafe.Add(a, uint32(z+al)))
	b3 = *(*int64)(unsafe.Add(a, uint32(A+al)))
	if b2 != b3 {
		w = v
		goto e
	}
	am = 32
	an = ai - am
	if 31 < uint32(an) {
		y = y + am
		ai = an
		goto M
	}
	H = c & -32
	goto I
g:
	b6 = *(*int64)(unsafe.Add(a, uint32(h+B)))
	b7 = *(*int64)(unsafe.Add(a, uint32(d+B)))
	w = base.B2i32(b6 == b7)
	goto e
K:
	ao = C + 8
	if uint32(ao) < uint32(B) {
		C = ao
		goto J
	}
	goto g
E:
	b8 = *(*int64)(unsafe.Add(a, uint32(h)))
	b9 = *(*int64)(unsafe.Add(a, uint32(d)))
	if b8 != b9 {
		f = e
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(h+aa)))
	cb = *(*int64)(unsafe.Add(a, uint32(aa+d)))
	if ca == cb {
		goto d
	}
	f = e
	goto a
F:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if be != bf {
		f = e
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h+ac)))
	bh = *(*int32)(unsafe.Add(a, uint32(ac+d)))
	if bg == bh {
		goto d
	}
	f = e
	goto a
G:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bi != bj {
		f = e
		goto a
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(h+ae))))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(ae+d))))
	if bk == bl {
		goto d
	}
	f = e
	goto a
p:
	if I != 0 {
		aw = x
		goto w
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	J = n + 72
	ar = 0
	K = br + 16
	goto q
s:
	m.StepsLeft = b - 1
	Fn12242(m, K, t, D)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto A
	}
	goto t
u:
	N = D + 1
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	au = base.B2i32(uint32(N) < uint32(at))
	if uint32(N) < uint32(at) {
		D = N
		L = au
		goto r
	}
	av = au
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	m.StepsLeft = b - 1
	aO = Fn12280(m, d, c)
	a = m.M
	b = m.StepsLeft
	cc = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = cc
	ax = t + 12
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	bw = *(*int32)(unsafe.Add(a, uint32(t+20)))
	az = bw - 1
	aA = az & base.I32_wrap_i64(aO)
	O = ay + aA<<4
	aB = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if aB == 0 {
		r = O
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	i = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = 8
	aD = i - aC
	aE = 4
	aF = i - aE
	aG = 2
	aH = i - aG
	aI = aB
	p = O
	j = ay
	aJ = aA
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int64)(unsafe.Add(a, uint32(p)))
	if cd != aO {
		g = j
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = bx + aI<<3
	by = *(*int32)(unsafe.Add(a, uint32(aK-4)))
	if by != i {
		g = j
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(aK-8)))
	if base.B2i32(uint32(i) < 17) == 0 {
		goto O
	}
	if base.B2i32(uint32(i) < uint32(aC)) == 0 {
		goto P
	}
	if base.B2i32(uint32(i) < uint32(aE)) == 0 {
		goto Q
	}
	if base.B2i32(uint32(i) < uint32(aG)) == 0 {
		goto R
	}
	if i != 1 {
		r = p
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bJ == bK {
		r = p
		goto c
	}
	g = j
b:
	aL = (aJ + 1) & az
	P = g + aL<<4
	aM = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if aM != 0 {
		aI = aM
		p = P
		j = g
		aJ = aL
		goto N
	}
	r = P
c:
	bL = *(*int32)(unsafe.Add(a, uint32(r+12)))
	aN = bL
	goto y
O:
	m.StepsLeft = b - 1
	bz = Fn11700(m, q, o, i)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		r = p
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	g = bA
	goto b
P:
	ce = *(*int64)(unsafe.Add(a, uint32(q)))
	cf = *(*int64)(unsafe.Add(a, uint32(o)))
	if ce != cf {
		g = j
		goto b
	}
	cg = *(*int64)(unsafe.Add(a, uint32(q+aD)))
	ch = *(*int64)(unsafe.Add(a, uint32(o+aD)))
	if cg != ch {
		g = j
		goto b
	}
	r = p
	goto c
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if bB != bC {
		g = j
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q+aF)))
	bE = *(*int32)(unsafe.Add(a, uint32(o+aF)))
	if bD != bE {
		g = j
		goto b
	}
	r = p
	goto c
R:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if bF != bG {
		g = j
		goto b
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(q+aH))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(o+aH))))
	if bH != bI {
		g = j
		goto b
	}
	r = p
	goto c
z:
	m.G0 = k + 16
	m.StepsLeft = b
	return Q
}
func Fn12323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bi, bj, bk, bl, bm, r, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var C, z, D, d, s, u, v, w, W, bw, bx, by, bz, bA, bB, bC int32
	var f, bD, ap, aq, bE, bF, bG, bH, bI, bJ, bK, X, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, ar, as, bT, bU, at, bV, bW, bX, bY, bZ, b0, au int32
	var b1, b2, b3, b4, b5, av, b6, e, b7, aw, b8, b9, ca, cb, cc, E int32
	var cd, ce, cf, cg, ch, Y, Z, aa, ab, ac, ci, cj, ck, cl, cm, cn int32
	var co, ad, cp, ax, cq, cr, H, cs, ay, ct, cu, az, aA, cv, cw, cx int32
	var cy, cz, cA, F, cB, cC, cD, aB, aC, cE, c, cF, cG, cH, ae, cI int32
	var cJ, cK, cL, af, cM, cN, cO, I, cP, aD, cQ, cR, cS, cT, cU, aE int32
	var cV, cW, J, aF, cX, ag, cY, cZ, c0, c1, c2, c3, c4, c5, aG, c6 int32
	var c7, ah, c8, aH, aI, aJ, c9, da, aK, db, dc, dd, de, df, dg, aL int32
	var dh, di, dj, aM, dk, x, dl, dm, K, dn, aN, do, dp, dq, dr, ds int32
	var aO, dt, du, L, aP, dv, dw, dx, dy, dz, dA, dB, aQ, dC, dD, ai int32
	var dE, aR, dF, dG, aS, dH, dI, dJ, dK, dL, dM, dN, aT, dO, dP, dQ int32
	var aU, dR, q, dS, aj, dT, dU, aV, G, N, ak, dV, aW, dW, dX, dY int32
	var dZ, d0, aX, d1, d2, O, aY, d3, d4, d5, d6, d7, d8, d9, aZ, ea int32
	var eb, al, ec, a0, ed, ee, a1, ef, eg, eh, ei, ej, ek, el, a2, em int32
	var en, eo, a3, ep, y, eq, a4, a5, P, am, er, a6, es, et, eu, ev int32
	var ew, a7, ex, ey, Q, a8, ez, eA, eB, eC, eD, eE, eF, a9, eG, eH int32
	var an, eI, ba, eJ, eK, bb, eL, eM, eN, eO, eP, eQ, eR, bc, eS, eT int32
	var eU, bd, eV, A, eW, eX, R, eY, eZ, e0, S, e1, e2, T, e3, e4 int32
	var e5, e6, ao, e7, e8, e9, fa, be, U, bf, fb, bg, V, bh, fc, g int32
	var h, i, j, k, l, n, o, p, fd, fe, ff, fg, fh, fi, t, fj int32
	var fk, fl int32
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
	W = B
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
	e = W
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
	ae = z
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
	af = ae
x:
	cM = m.G1
	if cM == 0 {
		goto y
	}
	I = af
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
	ak = v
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
	am = ak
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
	R = am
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
	ao = d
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
	W = bu
	goto l
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = p
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = o
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 36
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
	X = aq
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
	at = X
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
		o = W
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
	X = bK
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
	*(*int32)(unsafe.Add(a, uint32(b2))) = X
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
	bT = Fn5646(m, as, 12)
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
	Y = e
	Z = z
	aa = D
	ab = d
	ac = aw
am:
	ci = m.G1
	if ci == 2 {
		goto an
	}
	ad = aw
ao:
	cp = m.G1
	ax = 0
	if base.B2i32(cp == ax)|base.B2i32(ad == ax) != 0 {
		goto ap
	}
	H = ac
aq:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ad == 1) != 0 {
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
	Y = cd
	Z = ce
	aa = cf
	ab = cg
	ac = ch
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
	*(*int32)(unsafe.Add(a, uint32(F))) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ab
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
	ad = co
	goto ao
ap:
	m.StepsLeft = b - 1
	cq = Fn5807(m, 576)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		az = ac
		aA = 0
		goto e
	}
	H = cq
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn11961(m, Y, H, Z, aa, ab)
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
	cG = Fn11969(m, c)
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
	ae = cG
	goto t
u:
	m.StepsLeft = b - 1
	Fn12316(m, C, c, d, s)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = ae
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
	af = cL
	goto x
y:
	if af != 0 {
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
	ag = 0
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
	ah = J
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
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ag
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
	ag = aF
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
	c6 = Fn4594(m, J)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aD
	}
	ah = c6
	goto aB
aC:
	aH = 0
	if aH < ah {
		goto aE
	}
	aI = aH
aF:
	aJ = aI & 16777215
	c9 = *(*int32)(unsafe.Add(a, _consts[21]))
	if aJ < c9 {
		goto aG
	}
	aK = ag
aH:
	aM = aK
	goto f
aE:
	aI = ah
	goto aF
aG:
	da = *(*int32)(unsafe.Add(a, uint32(aJ<<4)+uint32(_consts[22])))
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
	ai = aP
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
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ai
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
	dD = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = dD
	goto aN
aO:
	m.StepsLeft = b - 1
	dF = Fn3996(m, ai, L)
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
	aj = *(*int32)(unsafe.Add(a, uint32(c+240)))
	dT = base.B2i32(aj == 0)
	if aj == 0 {
		goto aS
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c+216)))
	aV = dU
aT:
	G = aj
	N = aV
	ak = dT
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
	al = aY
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
		l = ak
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
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = al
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
	eb = *(*int32)(unsafe.Add(a, _consts[3]))
	al = eb
	goto aZ
a0:
	m.StepsLeft = b - 1
	ed = Fn3996(m, al, O)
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
	am = a4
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
	an = a8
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
		l = am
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
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = an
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
	eH = *(*int32)(unsafe.Add(a, _consts[3]))
	an = eH
	goto bb
bc:
	m.StepsLeft = b - 1
	eJ = Fn3996(m, an, Q)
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
	eZ = Fn12282(m, c, x, q, y, A, R)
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
	Fn12320(m, c, q, S, T)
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
	ao = e6
	goto X
Y:
	m.StepsLeft = b - 1
	Fn12321(m, c, q, y, A, ao)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		g = q
		h = c
		i = ao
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
	Fn11628(m, c+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11601(m, c+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11601(m, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5832(m, c, 576)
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
	Fn5832(m, e, 12)
	a = m.M
	b = m.StepsLeft
	goto ac
bg:
	U = be
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(U)))
	fb = *(*int32)(unsafe.Add(a, uint32(U+4)))
	m.StepsLeft = b - 1
	Fn5832(m, U, fb+12)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		U = bf
		goto bj
	}
	goto bh
bi:
	V = bg
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(V)))
	fc = *(*int32)(unsafe.Add(a, uint32(V+4)))
	m.StepsLeft = b - 1
	Fn5832(m, V, fc+12)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		V = bh
		goto bk
	}
	goto j
	goto j
}
