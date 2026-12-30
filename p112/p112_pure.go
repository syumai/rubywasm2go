package p112

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p102"
	"math"
	"unsafe"
)

func Fn352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aK, aL, aM, aN, aO, t, aP, aQ, aR, aS, aT, aU, c, e, ak int32
	var O, g, h, aV, aW, aX, aY, aZ, a0, a1, i, a2, x, a3, U, V int32
	var P, y, a4, al, W, a5, am, a6, a7, z, a8, a9, an, ao, X, j int32
	var k, ba, A, ap, Y, Z, aa, bb, aq, bc, bd, ar, B, be, as, bf int32
	var C, bg, at, au, d, ab, D, Q, bh, R, ac, ad, bi, bj, bk, av int32
	var bl, aw, bm, S, bn, f, T, bo, bp, bq, br, bs, ax, ay, az, aA int32
	var aB, aC, aD, aE, bt, E, F, G, H, I, bu, bv, bw, ae, af, ag int32
	var ah, ai, bx, by, bz, u, J, K, L, N, bA, bB, bC, aF, aG, aH int32
	var aI, aJ, bD, bE, aj, bF, bG, bH, l, n, o, p, q, r, s, bI int32
	var bJ, bK, bL, bM, bN, v, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX int64
	var bY float32
	w = 0
	aK = m.G1
	if aK == 2 {
		goto d
	}
	c = l0
	e = l1
	ak = w
	O = w
	g = w
	h = w
e:
	aV = m.G1
	if aV == 2 {
		goto f
	}
	i = w
g:
	a2 = m.G1
	if a2 != 0 {
		goto h
	}
	x = base.B2i32(c == 0)
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	P = x
	y = O
k:
	a4 = m.G1
	if P != 0 {
		goto l
	}
	al = 1
m:
	W = 0
	a5 = m.G1
	if base.B2i32(a5 == W)|base.B2i32(i == W) != 0 {
		goto n
	}
	am = W
o:
	if am != 0 {
		goto p
	}
q:
	a7 = m.G1
	if a7 != 0 {
		goto r
	}
	z = base.B2i32(c == e)
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	X = z
	j = y
	k = h
u:
	ba = m.G1
	if ba == 0 {
		goto v
	}
	Z = X
	aa = g
w:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	bd = m.G1
	if bd == 0 {
		goto z
	}
	ar = Z
	B = aa
A:
	be = m.G1
	if be == 0 {
		goto B
	}
	d = ar
	ab = j
	D = B
	Q = k
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
	ad = ab
E:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
G:
	bk = m.G1
	if bk == 0 {
		goto H
	}
	av = ad
I:
	bl = m.G1
	if bl == 0 {
		goto J
	}
	ax = e
	ay = av
	az = Q
K:
	aA = ax
	aB = d
	aC = ay
	aD = D
	aE = az
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	E = aA
	F = aB
	G = aC
	H = aD
	I = aE
b:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
O:
	bw = m.G1
	if bw == 0 {
		goto P
	}
	ae = E
	af = F
	ag = G
	ah = H
	ai = I
Q:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
	u = ae
	J = af
	K = ag
	L = ah
	N = ai
c:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
V:
	bC = m.G1
	if bC == 0 {
		goto W
	}
	aF = u
	aG = J
	aH = K
	aI = L
	aJ = N
X:
	bD = m.G1
	if bD == 0 {
		goto Y
	}
	aj = c
Z:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
ab:
	bH = m.G1
	if bH == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+20))
	c = aP
	e = aQ
	ak = aR
	O = aS
	g = aU
	h = aT
	goto e
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = s
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	m.StepsLeft = b
	return 0
f:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	i = a1
	goto g
h:
	x = ak
	goto i
j:
	if x != 0 {
		E = e
		F = x
		G = O
		H = g
		I = h
		goto b
	}
	if c&3 != 0 {
		E = e
		F = x
		G = O
		H = g
		I = h
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = U & 2048
	if V != 0 {
		E = e
		F = U
		G = V
		H = g
		I = h
		goto b
	}
	P = base.B2i32(U&16415 != 16389)
	y = V
	goto k
l:
	al = a4
	goto m
n:
	am = al
	goto o
p:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		l = c
		n = e
		o = P
		p = y
		q = g
		r = h
		s = 0
		goto a
	}
	goto q
r:
	z = P
	goto s
t:
	if z != 0 {
		aA = e
		aB = z
		aC = y
		aD = g
		aE = h
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&31 != 12 {
		ae = e
		af = z
		ag = y
		ah = g
		ai = h
		goto Q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = an & -2
	X = ao
	j = an
	k = ao
	goto u
v:
	A = X
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = base.B2i32(A == 25599972)
	if A == 25599972 {
		ar = A
		B = ap
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if Y != 0 {
		A = Y
		goto ad
	}
	Z = Y
	aa = ap
	goto w
x:
	m.StepsLeft = b - 1
	Fn5019(m, k, 25599972)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bc = m.G1
	if bc == aq {
		l = c
		n = e
		o = Z
		p = j
		q = aa
		r = k
		s = aq
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	as = c + 20
	if j&1 == 0 {
		goto ae
	}
	C = as
af:
	if e == 0 {
		u = e
		J = C
		K = j
		L = B
		N = k
		goto c
	}
	if e&3 != 0 {
		u = e
		J = C
		K = j
		L = B
		N = k
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg&31 != 12 {
		u = e
		J = C
		K = j
		L = B
		N = k
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = at & -2
	d = C
	ab = au
	D = au
	Q = at
	goto C
ae:
	bf = *(*int32)(unsafe.Add(a, uint32(as)))
	C = bf
	goto af
D:
	R = ab
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 25599972 {
		av = R
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(R)+52))
	if ac != 0 {
		R = ac
		goto ag
	}
	ad = ac
	goto E
F:
	m.StepsLeft = b - 1
	Fn5019(m, D, 25599972)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = c
		n = e
		o = d
		p = ad
		q = D
		r = Q
		s = 2
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aw = e + 20
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bm & 128
	if Q&1 == 0 {
		goto ah
	}
	f = aw
ai:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T&128 == 0 {
		goto aj
	}
	if S == 0 {
		aF = f
		aG = d
		aH = S
		aI = D
		aJ = T
		goto X
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bs
	bU = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bX
	ax = f
	ay = S
	az = T
	goto K
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(aw)))
	f = bn
	goto ai
aj:
	if S != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = T | 128
		bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = bo
		bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = bp
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
		bY = *(*float32)(unsafe.Add(a, uint32(f)+12))
		*(*float32)(unsafe.Add(a, uint32(d)+12)) = bY
		bq = *(*int32)(unsafe.Add(a, uint32(f)+16))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = bq
		br = *(*int32)(unsafe.Add(a, uint32(f)+20))
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = br
		m.StepsLeft = b
		return c
	}
	bR = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bT
	m.StepsLeft = b
	return c
M:
	m.StepsLeft = b
	return c
N:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		l = c
		n = E
		o = F
		p = G
		q = H
		r = I
		s = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn5020(m, c, 25261108)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		l = c
		n = ae
		o = af
		p = ag
		q = ah
		r = ai
		s = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn5020(m, u, 25261108)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		l = c
		n = u
		o = J
		p = K
		q = L
		r = N
		s = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = bE
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4979(m, aj, 25268786, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		l = aj
		n = aF
		o = aG
		p = aH
		q = aI
		r = aJ
		s = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn673(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bA, ei, ej, ek, el, em, bB, en, eo, ep, bC, J, cP, eq, er, es int32
	var et, eu, ev, ew, d, ex, ey, cQ, ez, w, c, eA, eB, cR, bD, cS int32
	var eC, eD, eE, ap, aq, eF, cT, cU, eG, eH, eI, eJ, eK, bE, eL, eM int32
	var eN, ar, as, cV, eO, eP, eQ, eR, eS, eT, eU, cW, eV, eW, cX, K int32
	var eX, cY, eY, eZ, bF, e0, e1, e2, e3, cZ, e4, e5, c0, bG, e6, e7 int32
	var e8, e9, fa, fb, bH, fc, fd, fe, c1, ff, at, fg, au, fh, fi, c2 int32
	var bI, c3, fj, fk, fl, av, L, fm, bJ, fn, fo, fp, fq, fr, N, fs int32
	var ft, fu, fv, fw, i, O, l, c4, x, fx, fy, fz, fA, fB, fC, fD int32
	var P, fE, Q, fF, fG, bK, bL, fH, c5, fI, fJ, y, fK, c6, fL, n int32
	var R, fM, fN, fO, c7, fP, fQ, c8, fR, bM, fS, fT, aw, fU, fV, fW int32
	var c9, da, fX, S, ax, ay, fY, fZ, f0, az, aA, aB, aC, f1, f2, f3 int32
	var f4, f5, f6, T, f7, f8, f9, aD, db, ga, bN, gb, aE, bO, gc, bP int32
	var gd, ge, gf, gg, gh, bQ, gi, gj, gk, aF, dc, dd, gl, gm, gn, gp int32
	var gq, gr, gs, aG, gt, gu, bR, o, aH, gv, de, gw, gx, z, gy, gz int32
	var aI, gA, gB, aJ, aK, gC, df, gD, gE, U, A, gF, gG, aL, gH, gI int32
	var gJ, bS, bT, gK, bU, bV, bW, bX, gL, gM, gN, gO, gP, gQ, bY, gR int32
	var gS, gT, dg, gU, dh, di, bZ, gV, gW, aM, gX, gY, gZ, dj, dk, g0 int32
	var g1, dl, b0, dm, g2, g3, g4, aN, aO, g5, dn, g6, g7, g8, g9, ha int32
	var b1, hb, hc, hd, aP, aQ, do, he, hf, hg, hh, hi, hj, hk, dp, hl int32
	var hm, dq, V, hn, dr, ho, hp, b2, hq, hr, hs, ht, ds, hu, hv, dt int32
	var b3, hw, hx, hy, hz, hA, hB, b4, hC, hD, hE, du, hF, aR, hG, aS int32
	var hH, hI, dv, b5, dw, hJ, hK, hL, aT, W, hM, b6, hN, hO, hP, hQ int32
	var hR, X, hS, hT, hU, hV, hW, j, Y, p, dx, B, hX, hY, hZ, h0 int32
	var h1, h2, h3, Z, h4, aa, h5, h6, b7, b8, h7, dy, h8, h9, C, ia int32
	var dz, ib, q, ab, ic, id, ie, dA, ig, ih, dB, ii, b9, ij, ik, aU int32
	var il, im, in, dC, dD, io, ac, aV, aW, ip, iq, ir, aX, aY, aZ, a0 int32
	var is, it, iu, iv, iw, ix, ad, iy, iz, iA, a1, iB, ca, iC, a2, cb int32
	var iD, cc, iE, iF, iG, iH, iI, cd, iJ, iK, iL, a3, dE, dF, iM, iN int32
	var iO, iP, iQ, iR, iS, a4, iT, iU, ce, r, a5, iV, dG, iW, iX, D int32
	var iY, iZ, a6, i0, i1, a7, a8, i2, dH, i3, i4, ae, E, i5, i6, a9 int32
	var i7, i8, i9, cf, cg, ja, ch, ci, cj, ck, jb, jc, jd, je, jf, jg int32
	var cl, jh, ji, jj, dI, jk, dJ, dK, cm, jl, jm, ba, bb, jn, jo, jp int32
	var bc, cn, co, jq, dL, dM, dN, dO, cp, jr, dP, dQ, v, js, jt, dR int32
	var cq, dS, ju, jv, jw, bd, be, jx, dT, jy, jz, jA, jB, jC, cr, jD int32
	var jE, jF, bf, bg, dU, jG, jH, jI, jJ, jK, jL, jM, dV, jN, jO, dW int32
	var af, jP, dX, jQ, jR, cs, jS, jT, jU, jV, dY, jW, jX, dZ, ct, jY int32
	var jZ, j0, j1, j2, j3, cu, j4, j5, j6, d0, j7, bh, j8, bi, j9, ka int32
	var d1, cv, d2, kb, kc, kd, bj, ag, ke, cw, kf, kg, kh, ki, kj, ah int32
	var kk, kl, km, kn, ko, k, ai, s, d3, F, kp, kq, kr, ks, kt, ku int32
	var kv, aj, kw, ak, kx, ky, cx, cy, kz, d4, kA, kB, G, kC, d5, kD int32
	var t, al, kE, kF, kG, d6, kH, kI, d7, kJ, cz, kK, kL, bk, kM, kN int32
	var kO, d8, d9, kP, am, bl, bm, kQ, kR, kS, bn, bo, bp, bq, kT, kU int32
	var kV, kW, kX, kY, an, kZ, k0, k1, br, k2, cA, k3, bs, cB, k4, cC int32
	var k5, k6, k7, k8, k9, cD, la, lb, lc, bt, ea, eb, ld, le, lf, lg int32
	var lh, li, lj, bu, lk, ll, cE, u, bv, lm, ec, ln, lo, H, lp, lq int32
	var bw, lr, ls, bx, by, lt, ed, lu, lv, ao, I, lw, lx, bz, ly, lz int32
	var lA, cF, cG, lB, cH, cI, cJ, cK, lC, lD, lE, lF, lG, lH, cL, lI int32
	var lJ, lK, ee, lL, ef, eg, eh, lM, lN, cM, cN, lO, lP, lQ, e, f int32
	var g, h, lR, lS, lT, lU, lV, lW, cO, lX, lY, lZ int32
	_, _, _ = fN, id, kF
	bA = 0
	ei = m.G1
	if ei == 2 {
		goto z
	}
	bC = l0
	J = bA
	cP = bA
A:
	eq = m.G1
	if eq == 2 {
		goto B
	}
	d = bA
C:
	ex = m.G1
	if ex == 0 {
		goto D
	}
	w = bC
	c = cP
E:
	eA = m.G1
	if eA == 0 {
		goto F
	}
	ap = w
	aq = J
G:
	eF = m.G1
	cT = 0
	if base.B2i32(eF == cT)|base.B2i32(d == cT) != 0 {
		goto H
	}
	at = ap
I:
	fg = m.G1
	if fg != 0 {
		goto J
	}
	au = base.B2i32(at != 2)
K:
	fh = m.G1
	if fh == 0 {
		goto L
	}
	av = at
	L = au
M:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(d == 1) != 0 {
		goto N
	}
	bN = av
O:
	gb = m.G1
	if gb == 0 {
		di = bN
		bZ = L
		goto P
	}
	aE = bN
	bO = L
Q:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(d == 2) != 0 {
		goto R
	}
	dh = aE
S:
	di = dh
	bZ = bO
P:
	gV = m.G1
	if gV == 0 {
		goto T
	}
	aM = di
U:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
W:
	gZ = m.G1
	if gZ == 0 {
		goto X
	}
	dj = aM
	dk = bZ
Y:
	g0 = m.G1
	if g0 == 0 {
		goto Z
	}
	aN = dj
	aO = dk
aa:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(d == 4) != 0 {
		goto ab
	}
	aR = aN
ac:
	hG = m.G1
	if hG != 0 {
		goto ad
	}
	aS = base.B2i32(aR != 2)
ae:
	hH = m.G1
	if hH == 0 {
		goto af
	}
	aT = aR
	W = aS
ag:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 5) != 0 {
		goto ah
	}
	ca = aT
ai:
	iC = m.G1
	if iC == 0 {
		dK = ca
		cm = W
		goto aj
	}
	a2 = ca
	cb = W
ak:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(d == 6) != 0 {
		goto al
	}
	dJ = a2
am:
	dK = dJ
	cm = cb
aj:
	jl = m.G1
	if jl == 0 {
		goto an
	}
	ba = dK
	bb = c
ao:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(d == 7) != 0 {
		goto ap
	}
aq:
	jp = m.G1
	if jp == 0 {
		goto ar
	}
	bc = ba
	cn = cm
	co = bb
as:
	jq = m.G1
	if jq == 0 {
		goto at
	}
	dM = bc
au:
	dN = dM
	dO = cn
	cp = co
av:
	jr = m.G1
	if jr == 0 {
		goto aw
	}
	dP = dN
	dQ = dO
	v = cp
ax:
	js = m.G1
	if js == 0 {
		goto ay
	}
	bd = dP
	be = dQ
az:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	bh = bd
aB:
	j8 = m.G1
	if j8 != 0 {
		goto aC
	}
	bi = base.B2i32(bh != 2)
aD:
	j9 = m.G1
	if j9 == 0 {
		goto aE
	}
	bj = bh
	ag = bi
aF:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(d == 9) != 0 {
		goto aG
	}
	cA = bj
aH:
	k3 = m.G1
	if k3 == 0 {
		eg = cA
		eh = ag
		goto aI
	}
	bs = cA
	cB = ag
aJ:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(d == 10) != 0 {
		goto aK
	}
	ef = bs
aL:
	eg = ef
	eh = cB
aI:
	lM = m.G1
	if lM == 0 {
		goto aM
	}
	cM = eg
	cN = v
aN:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(d == 11) != 0 {
		goto aO
	}
aP:
	lQ = m.G1
	if lQ == 0 {
		goto aQ
	}
	m.StepsLeft = b
	return
z:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 12
	em = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(bB)))
	eo = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = en
	J = ep
	cP = eo
	goto A
a:
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = h
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 4
	lW = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = e
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = g
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 12
	m.StepsLeft = b
	return
B:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	d = ew
	goto C
D:
	ey = m.G0
	cQ = ey - 48
	m.G0 = cQ
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+12)))
	w = ez
	c = cQ
	goto E
F:
	switch w {
	case 0:
	case 1, 2:
		dN = w
		dO = J
		cp = c
		goto av
	case 3:
		dj = w
		dk = J
		goto Y
	default:
		bc = w
		cn = J
		co = c
		goto as
	}
	eB = m.G0
	cR = 16
	bD = eB - cR
	m.G0 = bD
	m.StepsLeft = b - 1
	cS = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = cS
	eC = *(*int32)(unsafe.Add(a, uint32(cS+28)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC+8)))
	m.G0 = bD + cR
	eE = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = eD
	aq = eE
	goto G
H:
	cU = 0
	eG = m.G1
	if eG == 2 {
		goto aR
	}
	ar = ap
	as = aq
	cV = cU
aS:
	eO = m.G1
	if eO == 2 {
		goto aT
	}
	cW = cU
aU:
	eV = m.G1
	if eV == 0 {
		goto aV
	}
	K = cV
aW:
	eX = m.G1
	cY = 0
	if base.B2i32(eX == cY)|base.B2i32(cW == cY) != 0 {
		goto aX
	}
	bF = ar
aY:
	e0 = m.G1
	if e0 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ff = m.G1
	if ff == 1 {
		e = ap
		f = aq
		g = c
		h = 0
		goto a
	}
	at = c1
	goto I
aR:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 12
	eK = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bE)))
	eM = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	ar = eL
	as = eM
	cV = eN
	goto aS
a0:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ar
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = K
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 12
	c1 = 0
	goto n
aT:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	cW = eU
	goto aU
aV:
	eW = m.G0
	cX = eW - 16
	m.G0 = cX
	K = cX
	goto aW
aX:
	m.StepsLeft = b - 1
	eY = Fn5024(m, ar, 27869648)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto a0
	}
	bF = eY
	goto aY
aZ:
	if as == 3249 {
		goto a1
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bF+24)))
	cZ = *(*int32)(unsafe.Add(a, uint32(e3+48)))
	if cZ == 0 {
		bG = 2
		goto o
	}
	m.StepsLeft = b - 1
	e4 = Fn9926(m, cZ, as, K+12)
	a = m.M
	b = m.StepsLeft
	e5 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if e4 != 0 {
		goto a2
	}
	c0 = 2
a3:
	bG = c0
o:
	m.G0 = K + 16
	c1 = bG
	goto n
a1:
	e1 = *(*int32)(unsafe.Add(a, uint32(bF+24)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+52)))
	bG = e2
	goto o
a2:
	c0 = e5
	goto a3
J:
	au = aq
	goto K
L:
	if au != 0 {
		aE = at
		bO = au
		goto Q
	}
	fi = m.G0
	c2 = 16
	bI = fi - c2
	m.G0 = bI
	m.StepsLeft = b - 1
	c3 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = c3
	fj = *(*int32)(unsafe.Add(a, uint32(c3+28)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+8)))
	m.G0 = bI + c2
	fl = *(*int32)(unsafe.Add(a, _consts[1]))
	av = fk
	L = fl
	goto M
N:
	bJ = 0
	fn = m.G1
	if fn == 2 {
		goto a4
	}
	i = av
	O = L
	l = 1
	c4 = bJ
	x = bJ
a5:
	fx = m.G1
	if fx == 2 {
		goto a6
	}
	P = bJ
a7:
	fE = m.G1
	if fE != 0 {
		goto a8
	}
	Q = base.B2i32(i == 0)
a9:
	fF = m.G1
	if fF == 0 {
		goto ba
	}
	bL = Q
bb:
	fH = m.G1
	c5 = 0
	if base.B2i32(fH == c5)|base.B2i32(P == c5) != 0 {
		goto bc
	}
	y = bL
bd:
	fK = m.G1
	if fK == 0 {
		goto be
	}
	n = i
	R = x
bf:
	fM = m.G1
	if fM|R == 0 {
		goto bg
	}
	fO = m.G1
	if n != 0 {
		goto bh
	}
	c7 = 1
bi:
	if c7 != 0 {
		goto bj
	}
	aw = n
bk:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(P == 2) != 0 {
		goto bl
	}
	c9 = aw
bm:
	da = c9
bn:
	fX = m.G1
	if fX == 0 {
		goto bo
	}
	S = da
	ax = y
	ay = R
h:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(P == 3) != 0 {
		goto bp
	}
bq:
	f0 = m.G1
	if f0 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	db = 1
	ga = m.G1
	if ga == db {
		e = av
		f = L
		g = c
		h = db
		goto a
	}
	bN = aD
	goto O
a4:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 20
	fr = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(N)))
	ft = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	i = fs
	O = fw
	l = ft
	c4 = fu
	x = fv
	goto a5
c:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = aC
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(T))) = az
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aB
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 20
	aD = 0
	goto b
a6:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	P = fD
	goto a7
a8:
	Q = c4
	goto a9
ba:
	if Q != 0 {
		S = i
		ax = Q
		ay = x
		goto h
	}
	if i&3 != 0 {
		S = i
		ax = Q
		ay = x
		goto h
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bK = fG & 8
	if bK != 0 {
		S = i
		ax = bK
		ay = x
		goto h
	}
	bL = bK
	goto bb
bc:
	m.StepsLeft = b - 1
	fI = Fn5024(m, i, 27869648)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		az = i
		aA = bL
		aB = x
		aC = 0
		goto c
	}
	y = fI
	goto bd
be:
	c6 = *(*int32)(unsafe.Add(a, uint32(y+24)))
	if O != 3249 {
		fL = *(*int32)(unsafe.Add(a, uint32(c6+48)))
		n = fL
		R = base.B2i32(l != 2)
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c6+52))) = l
	aD = l
	goto b
bg:
	if n == 0 {
		da = n
		goto bn
	}
	m.StepsLeft = b - 1
	fN = Fn9929(m, n, O)
	a = m.M
	b = m.StepsLeft
	aD = l
	goto b
bh:
	c7 = fO
	goto bi
bj:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(P == 1) != 0 {
		goto bs
	}
	bM = n
bt:
	fS = m.G1
	if fS == 0 {
		goto bu
	}
bv:
	aw = bM
	goto bk
bs:
	m.StepsLeft = b - 1
	fQ = Fn9921(m, 0)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	fR = m.G1
	if fR == c8 {
		az = n
		aA = y
		aB = R
		aC = c8
		goto c
	}
	bM = fQ
	goto bt
bu:
	fT = *(*int32)(unsafe.Add(a, uint32(y+24)))
	*(*int32)(unsafe.Add(a, uint32(fT+48))) = bM
	goto bv
bl:
	m.StepsLeft = b - 1
	fV = Fn9927(m, aw, O, l)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		az = aw
		aA = y
		aB = R
		aC = 2
		goto c
	}
	c9 = fV
	goto bm
bo:
	aD = l
	goto b
bp:
	m.StepsLeft = b - 1
	Fn5119(m, S, 25196311, 0)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		az = S
		aA = ax
		aB = ay
		aC = 3
		goto c
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bP = 0
	gd = m.G1
	if gd == 2 {
		goto bw
	}
	aF = aE
	dc = bP
	dd = bP
bx:
	gl = m.G1
	if gl == 2 {
		goto by
	}
	aG = bP
bz:
	gt = m.G1
	if gt == 0 {
		goto bA
	}
	o = dc
	aH = dd
bB:
	gv = m.G1
	de = 0
	if base.B2i32(gv == de)|base.B2i32(aG == de) != 0 {
		goto bC
	}
	z = aF
bD:
	gy = m.G1
	if gy == 0 {
		goto bE
	}
	aI = aH
bF:
	gA = m.G1
	if gA == 0 {
		goto bG
	}
	aJ = z
	aK = o
bH:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(aG == 1) != 0 {
		goto bI
	}
bJ:
	gE = m.G1
	if gE == 0 {
		goto bK
	}
	U = aJ
	A = aK
bL:
	gF = m.G1
	if gF == 0 {
		goto bM
	}
	aL = U
bN:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(aG == 2) != 0 {
		goto bO
	}
bP:
	gJ = m.G1
	if gJ == 0 {
		goto bQ
	}
	bS = aL
	bT = A
p:
	gK = m.G1
	if gK == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gU = m.G1
	if gU == 1 {
		e = aE
		f = bO
		g = c
		h = 2
		goto a
	}
	dh = dg
	goto S
bw:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 12
	gh = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(bQ)))
	gj = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	aF = gi
	dc = gk
	dd = gj
	goto bx
i:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = bX
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bU
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bW
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 12
	dg = 0
	goto q
by:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	aG = gs
	goto bz
bA:
	gu = m.G0
	bR = gu - 32
	m.G0 = bR
	o = bR
	aH = bR + 28
	goto bB
bC:
	m.StepsLeft = b - 1
	gw = Fn7372(m, aF, aH)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		bU = aF
		bV = o
		bW = aH
		bX = 0
		goto i
	}
	z = gw
	goto bD
bE:
	gz = *(*int32)(unsafe.Add(a, uint32(o)+28))
	aI = base.B2i32(gz == 0)
	goto bF
bG:
	if aI != 0 {
		U = z
		A = o
		goto bL
	}
	if 4294934527 < uint32(z) {
		bS = z
		bT = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = z
	gB = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = gB
	aK = o + 16
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4979(m, aJ, 25366984, aK)
	a = m.M
	b = m.StepsLeft
	df = 1
	gD = m.G1
	if gD == df {
		bU = aJ
		bV = aK
		bW = aI
		bX = df
		goto i
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	if uint32(U) < 65536 {
		bS = U
		bT = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	gG = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = gG
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn4979(m, aL, 25367037, A)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		bU = aL
		bV = A
		bW = aI
		bX = 2
		goto i
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.G0 = bT + 32
	dg = bS & 65535
	goto q
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25353599
	gW = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = gW
	goto U
V:
	m.StepsLeft = b - 1
	Fn4979(m, aM, 25208518, c)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		e = aM
		f = bZ
		g = c
		h = 3
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	g1 = m.G0
	dl = 16
	b0 = g1 - dl
	m.G0 = b0
	m.StepsLeft = b - 1
	dm = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = dm
	g2 = *(*int32)(unsafe.Add(a, uint32(dm+28)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2+8)))
	m.G0 = b0 + dl
	g4 = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = g3
	aO = g4
	goto aa
ab:
	dn = 0
	g6 = m.G1
	if g6 == 2 {
		goto bS
	}
	aP = aN
	aQ = aO
	do = dn
bT:
	he = m.G1
	if he == 2 {
		goto bU
	}
	dp = dn
bV:
	hl = m.G1
	if hl == 0 {
		goto bW
	}
	V = do
bX:
	hn = m.G1
	dr = 0
	if base.B2i32(hn == dr)|base.B2i32(dp == dr) != 0 {
		goto bY
	}
	b2 = aP
bZ:
	hq = m.G1
	if hq == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hF = m.G1
	if hF == 1 {
		e = aN
		f = aO
		g = c
		h = 4
		goto a
	}
	aR = du
	goto ac
bS:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 12
	ha = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(b1)))
	hc = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	aP = hb
	aQ = hc
	do = hd
	goto bT
b1:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aP
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = V
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 12
	du = 0
	goto r
bU:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	dp = hk
	goto bV
bW:
	hm = m.G0
	dq = hm - 16
	m.G0 = dq
	V = dq
	goto bX
bY:
	m.StepsLeft = b - 1
	ho = Fn5024(m, aP, 27869648)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		goto b1
	}
	b2 = ho
	goto bZ
b0:
	if aQ == 3249 {
		goto b2
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b2+24)))
	ds = *(*int32)(unsafe.Add(a, uint32(ht+48)))
	if ds == 0 {
		b3 = 2
		goto s
	}
	m.StepsLeft = b - 1
	hu = Fn9926(m, ds, aQ, V+12)
	a = m.M
	b = m.StepsLeft
	hv = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if hu != 0 {
		goto b3
	}
	dt = 2
b4:
	b3 = dt
s:
	m.G0 = V + 16
	du = b3
	goto r
b2:
	hr = *(*int32)(unsafe.Add(a, uint32(b2+24)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr+52)))
	b3 = hs
	goto s
b3:
	dt = hv
	goto b4
ad:
	aS = aO
	goto ae
af:
	if aS != 0 {
		a2 = aR
		cb = aS
		goto ak
	}
	hI = m.G0
	dv = 16
	b5 = hI - dv
	m.G0 = b5
	m.StepsLeft = b - 1
	dw = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = dw
	hJ = *(*int32)(unsafe.Add(a, uint32(dw+28)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ+8)))
	m.G0 = b5 + dv
	hL = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = hK
	W = hL
	goto ag
ah:
	b6 = 0
	hN = m.G1
	if hN == 2 {
		goto b5
	}
	j = aT
	Y = W
	p = 1
	dx = b6
	B = b6
b6:
	hX = m.G1
	if hX == 2 {
		goto b7
	}
	Z = b6
b8:
	h4 = m.G1
	if h4 != 0 {
		goto b9
	}
	aa = base.B2i32(j == 0)
ca:
	h5 = m.G1
	if h5 == 0 {
		goto cb
	}
	b8 = aa
cc:
	h7 = m.G1
	dy = 0
	if base.B2i32(h7 == dy)|base.B2i32(Z == dy) != 0 {
		goto cd
	}
	C = b8
ce:
	ia = m.G1
	if ia == 0 {
		goto cf
	}
	q = j
	ab = B
cg:
	ic = m.G1
	if ic|ab == 0 {
		goto ch
	}
	ie = m.G1
	if q != 0 {
		goto ci
	}
	dA = 1
cj:
	if dA != 0 {
		goto ck
	}
	aU = q
cl:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(Z == 2) != 0 {
		goto cm
	}
	dC = aU
cn:
	dD = dC
co:
	io = m.G1
	if io == 0 {
		goto cp
	}
	ac = dD
	aV = C
	aW = ab
j:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(Z == 3) != 0 {
		goto cq
	}
cr:
	ir = m.G1
	if ir == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	iB = m.G1
	if iB == 1 {
		e = aT
		f = W
		g = c
		h = 5
		goto a
	}
	ca = a1
	goto ai
b5:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 20
	hR = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(X)))
	hT = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(X)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(X)+16))
	hW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	j = hS
	Y = hW
	p = hT
	dx = hU
	B = hV
	goto b6
e:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = a0
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aZ
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 20
	a1 = 0
	goto d
b7:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	Z = h3
	goto b8
b9:
	aa = dx
	goto ca
cb:
	if aa != 0 {
		ac = j
		aV = aa
		aW = B
		goto j
	}
	if j&3 != 0 {
		ac = j
		aV = aa
		aW = B
		goto j
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	b7 = h6 & 8
	if b7 != 0 {
		ac = j
		aV = b7
		aW = B
		goto j
	}
	b8 = b7
	goto cc
cd:
	m.StepsLeft = b - 1
	h8 = Fn5024(m, j, 27869648)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		aX = j
		aY = b8
		aZ = B
		a0 = 0
		goto e
	}
	C = h8
	goto ce
cf:
	dz = *(*int32)(unsafe.Add(a, uint32(C+24)))
	if Y != 3249 {
		ib = *(*int32)(unsafe.Add(a, uint32(dz+48)))
		q = ib
		ab = base.B2i32(p != 2)
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dz+52))) = p
	a1 = p
	goto d
ch:
	if q == 0 {
		dD = q
		goto co
	}
	m.StepsLeft = b - 1
	id = Fn9929(m, q, Y)
	a = m.M
	b = m.StepsLeft
	a1 = p
	goto d
ci:
	dA = ie
	goto cj
ck:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(Z == 1) != 0 {
		goto ct
	}
	b9 = q
cu:
	ij = m.G1
	if ij == 0 {
		goto cv
	}
cw:
	aU = b9
	goto cl
ct:
	m.StepsLeft = b - 1
	ih = Fn9921(m, 0)
	a = m.M
	b = m.StepsLeft
	dB = 1
	ii = m.G1
	if ii == dB {
		aX = q
		aY = C
		aZ = ab
		a0 = dB
		goto e
	}
	b9 = ih
	goto cu
cv:
	ik = *(*int32)(unsafe.Add(a, uint32(C+24)))
	*(*int32)(unsafe.Add(a, uint32(ik+48))) = b9
	goto cw
cm:
	m.StepsLeft = b - 1
	im = Fn9927(m, aU, Y, p)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		aX = aU
		aY = C
		aZ = ab
		a0 = 2
		goto e
	}
	dC = im
	goto cn
cp:
	a1 = p
	goto d
cq:
	m.StepsLeft = b - 1
	Fn5119(m, ac, 25196311, 0)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		aX = ac
		aY = aV
		aZ = aW
		a0 = 3
		goto e
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cc = 0
	iE = m.G1
	if iE == 2 {
		goto cx
	}
	a3 = a2
	dE = cc
	dF = cc
cy:
	iM = m.G1
	if iM == 2 {
		goto cz
	}
	a4 = cc
cA:
	iT = m.G1
	if iT == 0 {
		goto cB
	}
	r = dE
	a5 = dF
cC:
	iV = m.G1
	dG = 0
	if base.B2i32(iV == dG)|base.B2i32(a4 == dG) != 0 {
		goto cD
	}
	D = a3
cE:
	iY = m.G1
	if iY == 0 {
		goto cF
	}
	a6 = a5
cG:
	i0 = m.G1
	if i0 == 0 {
		goto cH
	}
	a7 = D
	a8 = r
cI:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(a4 == 1) != 0 {
		goto cJ
	}
cK:
	i4 = m.G1
	if i4 == 0 {
		goto cL
	}
	ae = a7
	E = a8
cM:
	i5 = m.G1
	if i5 == 0 {
		goto cN
	}
	a9 = ae
cO:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(a4 == 2) != 0 {
		goto cP
	}
cQ:
	i9 = m.G1
	if i9 == 0 {
		goto cR
	}
	cf = a9
	cg = E
t:
	ja = m.G1
	if ja == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jk = m.G1
	if jk == 1 {
		e = a2
		f = cb
		g = c
		h = 6
		goto a
	}
	dJ = dI
	goto am
cx:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 12
	iI = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	iK = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	a3 = iJ
	dE = iL
	dF = iK
	goto cy
k:
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = ck
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 4
	jg = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ch
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = cj
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 12
	dI = 0
	goto u
cz:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	a4 = iS
	goto cA
cB:
	iU = m.G0
	ce = iU - 32
	m.G0 = ce
	r = ce
	a5 = ce + 28
	goto cC
cD:
	m.StepsLeft = b - 1
	iW = Fn7372(m, a3, a5)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		ch = a3
		ci = r
		cj = a5
		ck = 0
		goto k
	}
	D = iW
	goto cE
cF:
	iZ = *(*int32)(unsafe.Add(a, uint32(r)+28))
	a6 = base.B2i32(iZ == 0)
	goto cG
cH:
	if a6 != 0 {
		ae = D
		E = r
		goto cM
	}
	if 4294934527 < uint32(D) {
		cf = D
		cg = r
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = D
	i1 = *(*int32)(unsafe.Add(a, _consts[2]))
	a7 = i1
	a8 = r + 16
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn4979(m, a7, 25366984, a8)
	a = m.M
	b = m.StepsLeft
	dH = 1
	i3 = m.G1
	if i3 == dH {
		ch = a7
		ci = a8
		cj = a6
		ck = dH
		goto k
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	if uint32(ae) < 65536 {
		cf = ae
		cg = E
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae
	i6 = *(*int32)(unsafe.Add(a, _consts[2]))
	a9 = i6
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn4979(m, a9, 25367037, E)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		ch = a9
		ci = E
		cj = a6
		ck = 2
		goto k
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	m.G0 = cg + 32
	dI = cf & 65535
	goto u
an:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25366809
	jm = *(*int32)(unsafe.Add(a, _consts[3]))
	ba = jm
	bb = c + 16
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4979(m, ba, 25208518, bb)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		e = ba
		f = cm
		g = bb
		h = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	dL = base.B2i32(bc == 65533)
	if bc == 65533 {
		dP = dL
		dQ = cn
		v = co
		goto ax
	}
	dM = dL
	goto au
aw:
	m.G0 = cp + 48
	m.StepsLeft = b
	return
ay:
	jt = m.G0
	dR = 16
	cq = jt - dR
	m.G0 = cq
	m.StepsLeft = b - 1
	dS = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = dS
	ju = *(*int32)(unsafe.Add(a, uint32(dS+28)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju+8)))
	m.G0 = cq + dR
	jw = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = jv
	be = jw
	goto az
aA:
	dT = 0
	jy = m.G1
	if jy == 2 {
		goto cT
	}
	bf = bd
	bg = be
	dU = dT
cU:
	jG = m.G1
	if jG == 2 {
		goto cV
	}
	dV = dT
cW:
	jN = m.G1
	if jN == 0 {
		goto cX
	}
	af = dU
cY:
	jP = m.G1
	dX = 0
	if base.B2i32(jP == dX)|base.B2i32(dV == dX) != 0 {
		goto cZ
	}
	cs = bf
c0:
	jS = m.G1
	if jS == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j7 = m.G1
	if j7 == 1 {
		e = bd
		f = be
		g = v
		h = 8
		goto a
	}
	bh = d0
	goto aB
cT:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 12
	jC = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = *(*int32)(unsafe.Add(a, uint32(cr)))
	jE = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	bf = jD
	bg = jE
	dU = jF
	goto cU
c2:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = 0
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = bf
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = af
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 12
	d0 = 0
	goto v
cV:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	dV = jM
	goto cW
cX:
	jO = m.G0
	dW = jO - 16
	m.G0 = dW
	af = dW
	goto cY
cZ:
	m.StepsLeft = b - 1
	jQ = Fn5024(m, bf, 27869648)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		goto c2
	}
	cs = jQ
	goto c0
c1:
	if bg == 3249 {
		goto c3
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cs+24)))
	dY = *(*int32)(unsafe.Add(a, uint32(jV+48)))
	if dY == 0 {
		ct = 2
		goto w
	}
	m.StepsLeft = b - 1
	jW = Fn9926(m, dY, bg, af+12)
	a = m.M
	b = m.StepsLeft
	jX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if jW != 0 {
		goto c4
	}
	dZ = 2
c5:
	ct = dZ
w:
	m.G0 = af + 16
	d0 = ct
	goto v
c3:
	jT = *(*int32)(unsafe.Add(a, uint32(cs+24)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT+52)))
	ct = jU
	goto w
c4:
	dZ = jX
	goto c5
aC:
	bi = be
	goto aD
aE:
	if bi != 0 {
		bs = bh
		cB = bi
		goto aJ
	}
	ka = m.G0
	d1 = 16
	cv = ka - d1
	m.G0 = cv
	m.StepsLeft = b - 1
	d2 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = d2
	kb = *(*int32)(unsafe.Add(a, uint32(d2+28)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb+8)))
	m.G0 = cv + d1
	kd = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = kc
	ag = kd
	goto aF
aG:
	cw = 0
	kf = m.G1
	if kf == 2 {
		goto c6
	}
	k = bj
	ai = ag
	s = 1
	d3 = cw
	F = cw
c7:
	kp = m.G1
	if kp == 2 {
		goto c8
	}
	aj = cw
c9:
	kw = m.G1
	if kw != 0 {
		goto da
	}
	ak = base.B2i32(k == 0)
db:
	kx = m.G1
	if kx == 0 {
		goto dc
	}
	cy = ak
dd:
	kz = m.G1
	d4 = 0
	if base.B2i32(kz == d4)|base.B2i32(aj == d4) != 0 {
		goto de
	}
	G = cy
df:
	kC = m.G1
	if kC == 0 {
		goto dg
	}
	t = k
	al = F
dh:
	kE = m.G1
	if kE|al == 0 {
		goto di
	}
	kG = m.G1
	if t != 0 {
		goto dj
	}
	d6 = 1
dk:
	if d6 != 0 {
		goto dl
	}
	bk = t
dm:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(aj == 2) != 0 {
		goto dn
	}
	d8 = bk
do:
	d9 = d8
dp:
	kP = m.G1
	if kP == 0 {
		goto dq
	}
	am = d9
	bl = G
	bm = al
l:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(aj == 3) != 0 {
		goto dr
	}
ds:
	kS = m.G1
	if kS == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k2 = m.G1
	if k2 == 1 {
		e = bj
		f = ag
		g = v
		h = 9
		goto a
	}
	cA = br
	goto aH
c6:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 20
	kj = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(ah)))
	kl = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	km = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	ko = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	k = kk
	ai = ko
	s = kl
	d3 = km
	F = kn
	goto c7
g:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = bq
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bn
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bp
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 20
	br = 0
	goto f
c8:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 4
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	aj = kv
	goto c9
da:
	ak = d3
	goto db
dc:
	if ak != 0 {
		am = k
		bl = ak
		bm = F
		goto l
	}
	if k&3 != 0 {
		am = k
		bl = ak
		bm = F
		goto l
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	cx = ky & 8
	if cx != 0 {
		am = k
		bl = cx
		bm = F
		goto l
	}
	cy = cx
	goto dd
de:
	m.StepsLeft = b - 1
	kA = Fn5024(m, k, 27869648)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		bn = k
		bo = cy
		bp = F
		bq = 0
		goto g
	}
	G = kA
	goto df
dg:
	d5 = *(*int32)(unsafe.Add(a, uint32(G+24)))
	if ai != 3249 {
		kD = *(*int32)(unsafe.Add(a, uint32(d5+48)))
		t = kD
		al = base.B2i32(s != 2)
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(d5+52))) = s
	br = s
	goto f
di:
	if t == 0 {
		d9 = t
		goto dp
	}
	m.StepsLeft = b - 1
	kF = Fn9929(m, t, ai)
	a = m.M
	b = m.StepsLeft
	br = s
	goto f
dj:
	d6 = kG
	goto dk
dl:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(aj == 1) != 0 {
		goto du
	}
	cz = t
dv:
	kK = m.G1
	if kK == 0 {
		goto dw
	}
dx:
	bk = cz
	goto dm
du:
	m.StepsLeft = b - 1
	kI = Fn9921(m, 0)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	kJ = m.G1
	if kJ == d7 {
		bn = t
		bo = G
		bp = al
		bq = d7
		goto g
	}
	cz = kI
	goto dv
dw:
	kL = *(*int32)(unsafe.Add(a, uint32(G+24)))
	*(*int32)(unsafe.Add(a, uint32(kL+48))) = cz
	goto dx
dn:
	m.StepsLeft = b - 1
	kN = Fn9927(m, bk, ai, s)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		bn = bk
		bo = G
		bp = al
		bq = 2
		goto g
	}
	d8 = kN
	goto do
dq:
	br = s
	goto f
dr:
	m.StepsLeft = b - 1
	Fn5119(m, am, 25196311, 0)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		bn = am
		bo = bl
		bp = bm
		bq = 3
		goto g
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	cC = 0
	k5 = m.G1
	if k5 == 2 {
		goto dy
	}
	bt = bs
	ea = cC
	eb = cC
dz:
	ld = m.G1
	if ld == 2 {
		goto dA
	}
	bu = cC
dB:
	lk = m.G1
	if lk == 0 {
		goto dC
	}
	u = ea
	bv = eb
dD:
	lm = m.G1
	ec = 0
	if base.B2i32(lm == ec)|base.B2i32(bu == ec) != 0 {
		goto dE
	}
	H = bt
dF:
	lp = m.G1
	if lp == 0 {
		goto dG
	}
	bw = bv
dH:
	lr = m.G1
	if lr == 0 {
		goto dI
	}
	bx = H
	by = u
dJ:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(bu == 1) != 0 {
		goto dK
	}
dL:
	lv = m.G1
	if lv == 0 {
		goto dM
	}
	ao = bx
	I = by
dN:
	lw = m.G1
	if lw == 0 {
		goto dO
	}
	bz = ao
dP:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(bu == 2) != 0 {
		goto dQ
	}
dR:
	lA = m.G1
	if lA == 0 {
		goto dS
	}
	cF = bz
	cG = I
x:
	lB = m.G1
	if lB == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lL = m.G1
	if lL == 1 {
		e = bs
		f = cB
		g = v
		h = 10
		goto a
	}
	ef = ee
	goto aL
dy:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 12
	k9 = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(cD)))
	lb = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	bt = la
	ea = lc
	eb = lb
	goto dz
m:
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = cK
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 4
	lH = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cH
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = cJ
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK + 12
	ee = 0
	goto y
dA:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	bu = lj
	goto dB
dC:
	ll = m.G0
	cE = ll - 32
	m.G0 = cE
	u = cE
	bv = cE + 28
	goto dD
dE:
	m.StepsLeft = b - 1
	ln = Fn7372(m, bt, bv)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		cH = bt
		cI = u
		cJ = bv
		cK = 0
		goto m
	}
	H = ln
	goto dF
dG:
	lq = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bw = base.B2i32(lq == 0)
	goto dH
dI:
	if bw != 0 {
		ao = H
		I = u
		goto dN
	}
	if 4294934527 < uint32(H) {
		cF = H
		cG = u
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = H
	ls = *(*int32)(unsafe.Add(a, _consts[2]))
	bx = ls
	by = u + 16
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn4979(m, bx, 25366984, by)
	a = m.M
	b = m.StepsLeft
	ed = 1
	lu = m.G1
	if lu == ed {
		cH = bx
		cI = by
		cJ = bw
		cK = ed
		goto m
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	if uint32(ao) < 65536 {
		cF = ao
		cG = I
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ao
	lx = *(*int32)(unsafe.Add(a, _consts[2]))
	bz = lx
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn4979(m, bz, 25367037, I)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		cH = bz
		cI = I
		cJ = bw
		cK = 2
		goto m
	}
	goto dR
dS:
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	m.G0 = cG + 32
	ee = cF & 65535
	goto y
aM:
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = 25366740
	lN = *(*int32)(unsafe.Add(a, _consts[3]))
	cM = lN
	cN = v + 32
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4979(m, cM, 25208518, cN)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		e = cM
		f = eh
		g = cN
		h = 11
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bp, bq, br, bs, bt, u, bu, bv, bw, bx, by, bz, bA, l, p int32
	var n, aD, A, B, C, bB, bC, bD, bE, bF, bG, bH, d, bI, x, bJ int32
	var bK, aE, aF, I, ai, D, bL, E, aG, aj, ak, al, bM, aH, bN, bO int32
	var aI, y, bP, aJ, bQ, aK, J, c, bR, am, K, aL, aM, an, ao, bS int32
	var aN, bT, bU, bV, bW, bX, ap, bY, bZ, b0, L, aq, ar, b1, b2, b3 int32
	var b4, b5, b6, b7, as, b8, aO, b9, ca, at, cb, aP, cc, cd, aQ, aR int32
	var ce, cf, cg, ch, ci, cj, au, ck, cl, cm, aS, cn, co, av, q, cp int32
	var cq, cr, s, N, cs, aT, ct, cu, t, cv, cw, O, cx, aU, cy, cz int32
	var o, cA, cB, r, cC, aV, cD, cE, v, cF, cG, aW, cH, cI, cJ, aX int32
	var P, cK, cL, cM, cN, cO, cP, aY, cQ, cR, Q, R, cS, cT, cU, cV int32
	var cW, cX, cY, aZ, cZ, a0, c0, a1, c1, c2, c3, a2, c4, c5, c6, c7 int32
	var c8, c9, a3, da, db, dc, dd, de, S, df, dg, dh, di, a4, F, dj int32
	var dk, dl, dm, dn, do, a5, dp, dq, T, U, dr, ds, dt, du, dv, dw int32
	var dx, a6, dy, a7, dz, a8, dA, dB, dC, a9, ba, dD, dE, dF, dG, dH int32
	var dI, bb, dJ, dK, dL, dM, dN, V, dO, dP, dQ, dR, dS, dT, bc, dU int32
	var dV, W, aw, dW, dX, dY, dZ, d0, d1, d2, bd, d3, be, d4, bf, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, bg, ee, ef, eg, eh, bh, X, Y int32
	var Z, G, ei, ej, H, ek, el, em, en, eo, ep, ax, eq, er, es, aa int32
	var ay, az, et, eu, ev, ew, ex, ey, ez, aA, eA, bi, eB, eC, eD, bj int32
	var eE, eF, bk, eG, eH, eI, eJ, eK, eL, aB, eM, eN, eO, eP, eQ, bl int32
	var eR, eS, eT, eU, eV, eW, eX, ab, eY, eZ, bm, e0, e1, bn, e2, e3 int32
	var e4, bo, e5, e6, e7, e8, e9, aC, fa, fb, fc, fd, fe, ff, fg, ac int32
	var ad, ae, af, ag, ah, fh, fi, fj, e, f, g, h, i, j, k, fk int32
	var fl, fm, fn, fo, fp, w, fq, fr, fs int32
	_ = eD
	z = 0
	bp = m.G1
	if bp == 2 {
		goto k
	}
	l = l0
	p = l1
	n = l2
	aD = z
	A = z
	B = z
	C = z
l:
	bB = m.G1
	if bB == 2 {
		goto m
	}
	d = z
n:
	bI = m.G1
	if bI != 0 {
		goto o
	}
	x = base.B2i32(n == 0)
p:
	bJ = m.G1
	if bJ == 0 {
		goto q
	}
	I = x
	ai = A
	D = C
r:
	bL = m.G1
	if bL == 0 {
		goto s
	}
	ak = ai
	al = B
t:
	bM = m.G1
	aH = 0
	if base.B2i32(bM == aH)|base.B2i32(d == aH) != 0 {
		goto u
	}
v:
	bO = m.G1
	if bO == 0 {
		goto w
	}
	aI = ak
	y = al
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	J = I
	c = aI
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	an = J
	ao = D
B:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
D:
	co = m.G1
	if co == 0 {
		goto E
	}
	av = an
	q = ao
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	s = l
	N = p
H:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(d == 2) != 0 {
		goto I
	}
	t = N
J:
	cv = m.G1
	if cv == 0 {
		goto K
	}
	O = av
L:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
	o = O
N:
	cA = m.G1
	if cA == 0 {
		goto O
	}
	r = y
P:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	v = s
R:
	cF = m.G1
	cG = m.G1
	if cG != 0 {
		goto S
	}
	aW = base.B2i32(t&1 == 0)
T:
	if cF|aW != 0 {
		goto U
	}
	P = t >> 1
V:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
X:
	de = m.G1
	if de != 0 {
		goto Y
	}
	S = base.B2i32(o&1 == 0)
Z:
	df = m.G1
	if S|df != 0 {
		goto aa
	}
	F = o >> 1
ab:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(d == 8) != 0 {
		goto ac
	}
ad:
	dN = m.G1
	if dN != 0 {
		goto ae
	}
	V = base.B2i32(v == 6)
af:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(d == 9) != 0 {
		goto ag
	}
ah:
	bh = V
	X = F
	Y = o
	Z = r
	G = q
ai:
	ei = m.G1
	if ei == 0 {
		goto aj
	}
	H = bh
ak:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(d == 10) != 0 {
		goto al
	}
am:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(d == 11) != 0 {
		goto an
	}
ao:
	fg = m.G1
	if fg == 0 {
		goto ap
	}
	ac = H
	ad = X
	ae = Y
	af = c
	ag = Z
	ah = G
b:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 12) != 0 {
		goto aq
	}
ar:
	fj = m.G1
	if fj == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 28
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	by = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	l = bu
	p = bA
	n = bv
	aD = bw
	A = bx
	B = by
	C = bz
	goto l
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = k
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = j
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 28
	m.StepsLeft = b
	return 0
m:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	d = bH
	goto n
o:
	x = aD
	goto p
q:
	if x != 0 {
		ac = l
		ad = p
		ae = x
		af = A
		ag = B
		ah = C
		goto b
	}
	if n&3 != 0 {
		ac = l
		ad = p
		ae = x
		af = A
		ag = B
		ah = C
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if bK&31 != 12 {
		ac = l
		ad = p
		ae = x
		af = A
		ag = B
		ah = C
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aF = aE & -2
	I = aF
	ai = aF
	D = aE
	goto r
s:
	E = ai
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = base.B2i32(E == 25643800)
	if E == 25643800 {
		aI = E
		y = aG
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if aj != 0 {
		E = aj
		goto at
	}
	ak = aj
	al = aG
	goto t
u:
	m.StepsLeft = b - 1
	Fn5019(m, I, 25643800)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		e = l
		f = p
		g = I
		h = ak
		i = al
		j = D
		k = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aJ = n + 20
	if D&1 == 0 {
		goto au
	}
	aK = aJ
av:
	J = base.B2i32(l <= 0)
	c = aK
	goto z
au:
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bQ
	goto av
A:
	if J != 0 {
		aL = J
		aM = D
		goto aw
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	K = l - 1
	switch K {
	case 0:
		bh = l
		X = p
		Y = K
		Z = y
		G = am
		goto ai
	case 1:
		av = K
		q = am
		goto F
	default:
		aL = K
		aM = am
	}
aw:
	an = aL
	ao = aM
	goto B
C:
	aN = 2
	bT = m.G1
	if bT == aN {
		goto ax
	}
	L = l
	aq = 1
	ar = aN
ay:
	b1 = m.G1
	if b1 == 2 {
		goto az
	}
	as = 0
aA:
	b8 = m.G1
	aO = 0
	if base.B2i32(b8 == aO)|base.B2i32(as == aO) != 0 {
		goto aB
	}
	at = L
aC:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(as == 1) != 0 {
		goto aD
	}
aE:
	cd = m.G1
	if cd == 0 {
		goto aF
	}
aG:
	aS = 1
	cn = m.G1
	if cn == aS {
		e = l
		f = p
		g = an
		h = c
		i = y
		j = ao
		k = aS
		goto a
	}
	goto D
ax:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ap)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	L = bY
	aq = bZ
	ar = b0
	goto ay
d:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aR
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aQ
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ar
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	goto aG
az:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	as = b7
	goto aA
aB:
	m.StepsLeft = b - 1
	b9 = Fn10738(m, L, aq, ar)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aQ = L
		aR = 0
		goto d
	}
	at = b9
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5150(m, at)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cc = m.G1
	if cc == aP {
		aQ = at
		aR = aP
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cr = *(*int32)(unsafe.Add(a, _consts[4]))
	s = cq
	N = cr
	goto H
I:
	aT = 0
	m.StepsLeft = b - 1
	ct = Fn10772(m, s, N, aT, aT)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		e = s
		f = N
		g = av
		h = c
		i = y
		j = q
		k = 2
		goto a
	}
	t = ct
	goto J
K:
	cw = *(*int32)(unsafe.Add(a, _consts[5]))
	O = cw
	goto L
M:
	aU = 0
	m.StepsLeft = b - 1
	cy = Fn10772(m, s, O, aU, aU)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		e = s
		f = t
		g = O
		h = c
		i = y
		j = q
		k = 3
		goto a
	}
	o = cy
	goto N
O:
	cB = *(*int32)(unsafe.Add(a, _consts[6]))
	r = cB
	goto P
Q:
	aV = 0
	m.StepsLeft = b - 1
	cD = Fn10772(m, s, r, aV, aV)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		e = s
		f = t
		g = o
		h = c
		i = r
		j = q
		k = 4
		goto a
	}
	v = cD
	goto R
S:
	aW = r
	goto T
U:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 5) != 0 {
		goto aH
	}
	aX = t
aI:
	P = aX
	goto V
aH:
	m.StepsLeft = b - 1
	cI = Fn7346(m, t)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		e = v
		f = t
		g = o
		h = c
		i = r
		j = q
		k = 5
		goto a
	}
	aX = cI
	goto aI
W:
	cL = m.G1
	if cL == 2 {
		goto aJ
	}
	Q = c
	R = P
aK:
	cS = m.G1
	if cS == 2 {
		goto aL
	}
	aZ = 0
aM:
	cZ = m.G1
	if Q != 0 {
		goto aN
	}
	a0 = 1
aO:
	if a0 != 0 {
		goto aP
	}
aQ:
	c3 = m.G1
	if c3 == 0 {
		goto aR
	}
e:
	dd = m.G1
	if dd == 1 {
		e = v
		f = P
		g = o
		h = c
		i = r
		j = q
		k = 6
		goto a
	}
	goto X
aJ:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 8
	cP = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	cR = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	Q = cQ
	R = cR
	goto aK
aS:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = Q
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = R
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 8
	goto e
aL:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aZ = cY
	goto aM
aN:
	a0 = cZ
	goto aO
aP:
	c0 = m.G1
	a1 = 0
	if base.B2i32(c0 == a1)|base.B2i32(aZ == a1) != 0 {
		goto aT
	}
aU:
	c2 = m.G1
	if c2 == 0 {
		goto aV
	}
	goto aQ
aT:
	m.StepsLeft = b - 1
	Fn12479(m, 25214930, 25298554, 550, 25245870)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aS
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if R < 0 {
		goto aW
	}
	a2 = R
aX:
	*(*int32)(unsafe.Add(a, uint32(Q)+72)) = a2
	goto e
aW:
	a2 = -1
	goto aX
Y:
	S = P
	goto Z
aa:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 7) != 0 {
		goto aY
	}
	a4 = S
aZ:
	F = a4
	goto ab
aY:
	m.StepsLeft = b - 1
	dh = Fn7346(m, o)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		e = v
		f = S
		g = o
		h = c
		i = r
		j = q
		k = 7
		goto a
	}
	a4 = dh
	goto aZ
ac:
	dk = m.G1
	if dk == 2 {
		goto a0
	}
	T = c
	U = F
a1:
	dr = m.G1
	if dr == 2 {
		goto a2
	}
	a6 = 0
a3:
	dy = m.G1
	if T != 0 {
		goto a4
	}
	a7 = 1
a5:
	if a7 != 0 {
		goto a6
	}
a7:
	dC = m.G1
	if dC == 0 {
		goto a8
	}
f:
	dM = m.G1
	if dM == 1 {
		e = v
		f = F
		g = o
		h = c
		i = r
		j = q
		k = 8
		goto a
	}
	goto ad
a0:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 8
	do = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(a5)))
	dq = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	T = dp
	U = dq
	goto a1
a9:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = T
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = U
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 8
	goto f
a2:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	a6 = dx
	goto a3
a4:
	a7 = dy
	goto a5
a6:
	dz = m.G1
	a8 = 0
	if base.B2i32(dz == a8)|base.B2i32(a6 == a8) != 0 {
		goto ba
	}
bb:
	dB = m.G1
	if dB == 0 {
		goto bc
	}
	goto a7
ba:
	m.StepsLeft = b - 1
	Fn12479(m, 25214930, 25298554, 538, 25182034)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto a9
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	a9 = 2
	if 8 <= uint32(U-a9) {
		goto bd
	}
	ba = U
be:
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = ba
	goto f
bd:
	ba = a9
	goto be
ae:
	V = v
	goto af
ag:
	dP = m.G1
	if dP == 2 {
		goto bf
	}
	W = c
	aw = V
bg:
	dW = m.G1
	if dW == 2 {
		goto bh
	}
	bd = 0
bi:
	d3 = m.G1
	if W != 0 {
		goto bj
	}
	be = 1
bk:
	if be != 0 {
		goto bl
	}
bm:
	d7 = m.G1
	if d7 == 0 {
		goto bn
	}
g:
	eh = m.G1
	if eh == 1 {
		e = V
		f = F
		g = o
		h = c
		i = r
		j = q
		k = 9
		goto a
	}
	goto ah
bf:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 8
	dT = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(bc)))
	dV = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	W = dU
	aw = dV
	goto bg
bo:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = W
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aw
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	goto g
bh:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bd = d2
	goto bi
bj:
	be = d3
	goto bk
bl:
	d4 = m.G1
	bf = 0
	if base.B2i32(d4 == bf)|base.B2i32(bd == bf) != 0 {
		goto bp
	}
bq:
	d6 = m.G1
	if d6 == 0 {
		goto br
	}
	goto bm
bp:
	m.StepsLeft = b - 1
	Fn12479(m, 25214930, 25298554, 526, 25241856)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto bo
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = base.B2i32(aw != 0)
	goto g
aj:
	ej = *(*int32)(unsafe.Add(a, _consts[7]))
	H = ej
	goto ak
al:
	el = m.G1
	if el == 2 {
		goto bs
	}
	aa = n
	ay = H
	az = G
bt:
	et = m.G1
	if et == 2 {
		goto bu
	}
	aA = 0
bv:
	eA = m.G1
	bi = 0
	if base.B2i32(eA == bi)|base.B2i32(aA == bi) != 0 {
		goto bw
	}
bx:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(aA == 1) != 0 {
		goto by
	}
bz:
	eF = m.G1
	if eF == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eP = m.G1
	if eP == 1 {
		e = H
		f = X
		g = Y
		h = c
		i = Z
		j = G
		k = 10
		goto a
	}
	goto am
bs:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 12
	ep = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ax)))
	er = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aa = eq
	ay = er
	az = es
	goto bt
i:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bk
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aa
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = az
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	goto h
bu:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	aA = ez
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn10596(m, aa)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bk = 0
		goto i
	}
	goto bx
by:
	m.StepsLeft = b - 1
	eD = Fn10600(m, aa, ay, az)
	a = m.M
	b = m.StepsLeft
	bj = 1
	eE = m.G1
	if eE == bj {
		bk = bj
		goto i
	}
	goto bz
an:
	bl = 0
	eR = m.G1
	if eR == 2 {
		goto bA
	}
	ab = bl
bB:
	eY = m.G1
	eZ = m.G1
	if eZ != 0 {
		goto bC
	}
	bm = base.B2i32(c == 0)
bD:
	if eY|bm == 0 {
		goto bE
	}
	e1 = m.G1
	bn = 0
	if base.B2i32(e1 == bn)|base.B2i32(ab == bn) != 0 {
		goto bF
	}
bG:
	e3 = m.G1
	if e3 == 0 {
		goto bH
	}
bI:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(ab == 1) != 0 {
		goto bJ
	}
bK:
	e6 = m.G1
	if e6 == 0 {
		goto bL
	}
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(ab == 2) != 0 {
		goto bM
	}
bN:
	e9 = m.G1
	if e9 == 0 {
		goto bO
	}
j:
	ff = m.G1
	if ff == 1 {
		e = H
		f = X
		g = Y
		h = c
		i = Z
		j = G
		k = 11
		goto a
	}
	goto ao
c:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = aC
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	goto j
bA:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	ab = eX
	goto bB
bC:
	bm = bl
	goto bD
bE:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e0 != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 735
	goto j
bF:
	m.StepsLeft = b - 1
	Fn12479(m, 25214930, 25298554, 498, 25174357)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		aC = 0
		goto c
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	m.StepsLeft = b - 1
	Fn12479(m, 25217492, 25298554, 499, 25174357)
	a = m.M
	b = m.StepsLeft
	bo = 1
	e5 = m.G1
	if e5 == bo {
		aC = bo
		goto c
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	m.StepsLeft = b - 1
	Fn12479(m, 25217542, 25298554, 500, 25174357)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		aC = 2
		goto c
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = b
	return n
aq:
	m.StepsLeft = b - 1
	Fn5020(m, n, 25214924)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		e = ac
		f = ad
		g = ae
		h = af
		i = ag
		j = ah
		k = 12
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1240(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, bi, bj, bk, bl, bm, u, bn, bo, bp, bq, br, bs, h, T, aJ int32
	var aK, aq, ar, bt, bu, bv, bw, bx, by, bz, F, bA, aL, as, U, bB int32
	var aM, e, d, aN, aO, aP, bC, aQ, aR, g, b, f, bD, aS, q, bE int32
	var bF, bG, aT, at, v, G, au, V, H, W, X, bH, aU, bI, bJ, av int32
	var Y, aV, aw, bK, r, w, aW, aX, bL, aY, x, bM, bN, ax, I, Z int32
	var aa, bO, aZ, bP, bQ, ay, ab, a0, az, bR, ac, l, a1, aA, bS, bT int32
	var aB, bU, a2, y, ad, bV, aC, ae, aD, aE, aF, bW, bX, af, s, J int32
	var K, bY, bZ, a3, aG, a4, a5, a6, b0, a7, a8, a9, n, o, i, k int32
	var p, b1, ag, b2, ba, bb, z, t, A, B, C, b3, bc, L, N, O int32
	var P, Q, R, b4, S, ah, aH, bd, be, bf, b5, b6, aI, b7, b8, b9 int32
	var j, ca, cb, bg, ai, cc, aj, ak, al, am, an, ao, ap, cd, ce, cf int32
	var cg, ch, ci, D, cj, ck, cl int32
	var bh, cm, cn int64
	E = 0
	bi = m.G1
	if bi == 2 {
		goto h
	}
	h = l0
	T = l1
	aJ = E
	aK = E
	aq = E
	ar = E
i:
	bt = m.G1
	if bt == 2 {
		goto j
	}
	F = E
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	as = aJ
	U = aK
m:
	bB = m.G1
	if U != 0 {
		goto n
	}
	aM = 1
o:
	if aM != 0 {
		goto p
	}
	S = h
	ah = T
	aH = as
	bd = U
	be = aq
	bf = ar
q:
	b5 = m.G1
	if b5 == 0 {
		goto r
	}
	aI = bd
s:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(F == 3) != 0 {
		goto t
	}
	j = aH
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	ai = ah
e:
	cc = m.G1
	if cc == 0 {
		goto w
	}
x:
	m.StepsLeft = c
	return
h:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 24
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+20))
	h = bn
	T = bo
	aJ = bp
	aK = bq
	aq = bs
	ar = br
	goto i
b:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ap
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aj
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = an
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 24
	m.StepsLeft = c
	return
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	F = bz
	goto k
l:
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	as = aL
	U = base.B2i32(aL == 0)
	goto m
n:
	aM = bB
	goto o
p:
	e = T
	d = as
	aN = U
	aO = aq
	aP = ar
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bC = m.G1
	if bC == 0 {
		goto z
	}
	g = aN
	b = aO
	f = aP
A:
	bD = m.G1
	if bD == 0 {
		goto B
	}
	V = e
	H = d
	W = g
	X = f
C:
	bH = m.G1
	aU = 0
	if base.B2i32(bH == aU)|base.B2i32(F == aU) != 0 {
		goto D
	}
E:
	bJ = m.G1
	if bJ == 0 {
		n = V
		o = H
		i = W
		k = b
		p = X
		goto a
	}
	av = V
	Y = H
	aV = W
	aw = X
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
	r = av
	w = Y
	aW = aV
	aX = aw
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
	I = w
	Z = aW
	aa = aX
J:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(F == 1) != 0 {
		goto K
	}
L:
	bQ = m.G1
	if bQ == 0 {
		n = r
		o = I
		i = Z
		k = b
		p = aa
		goto a
	}
	ay = r
	ab = I
	a0 = Z
	az = aa
M:
	bR = m.G1
	if bR == 0 {
		goto N
	}
	ac = ay
	l = ab
	a1 = a0
	aA = az
O:
	bS = m.G1
	if bS == 0 {
		goto P
	}
	aB = a1
Q:
	bU = m.G1
	if bU == 0 {
		goto R
	}
	ae = l
	aD = aB
	aE = b
	aF = aA
S:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(F == 2) != 0 {
		goto T
	}
U:
	af = ae
	s = aD
	J = aE
	K = aF
f:
	bY = m.G1
	if bY == 0 {
		goto V
	}
	a3 = ac
	aG = af
	a4 = s
	a5 = J
	a6 = K
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
	a8 = a3
	a9 = a4
Y:
	n = a8
	o = aG
	i = a9
	k = a5
	p = a6
a:
	b1 = m.G1
	if b1 == 0 {
		goto Z
	}
	ba = n
	bb = o
aa:
	z = ba
	t = bb
	A = i
	B = k
	C = p
c:
	b3 = m.G1
	if t != 0 {
		goto ab
	}
	bc = 1
ac:
	if bc == 0 {
		e = z
		d = t
		aN = A
		aO = B
		aP = C
		goto y
	}
	L = h
	N = z
	O = t
	P = A
	Q = B
	R = C
d:
	b4 = m.G1
	if b4 == 0 {
		goto ad
	}
	S = L
	ah = N
	aH = O
	bd = P
	be = Q
	bf = R
	goto q
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = int32(uint32(aQ)>>8) & 127
	g = aR
	b = aQ & 128
	f = aR - 1
	goto A
B:
	switch f {
	case 0:
		a3 = e
		aG = d
		a4 = g
		a5 = b
		a6 = f
		goto W
	case 1, 2:
		goto ae
	case 3:
		av = e
		Y = d
		aV = g
		aw = f
		goto F
	case 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 19:
		L = h
		N = e
		O = d
		P = g
		Q = b
		R = f
		goto d
	case 6:
		r = e
		w = d
		aW = g
		aX = f
		goto H
	case 17:
		goto af
	case 18:
		ac = e
		l = d
		a1 = g
		aA = f
		goto O
	case 20:
		ay = e
		ab = d
		a0 = g
		az = f
		goto M
	default:
	}
	aS = base.B2i32(g != 95)
	if g != 95 {
		L = aS
		N = e
		O = d
		P = g
		Q = b
		R = f
		goto d
	}
	if b != 0 {
		L = aS
		N = e
		O = d
		P = g
		Q = b
		R = f
		goto d
	}
	ai = e
	goto e
ae:
	at = d + 32
	v = *(*int32)(unsafe.Add(a, uint32(d)+32))
	G = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if G == 0 {
		goto ag
	}
	au = d + 28
	if v == 0 {
		goto ah
	}
	V = v
	H = au
	W = at
	X = G
	goto C
af:
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	bE = base.B2i32(b == 0)
	if b == 0 {
		z = e
		t = q
		A = bE
		B = b
		C = f
		goto c
	}
	bF = base.B2i32(q == 0)
	if q == 0 {
		z = e
		t = q
		A = bF
		B = b
		C = f
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	aT = bG | 128
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	z = e
	t = q
	A = aT
	B = b
	C = f
	goto c
ag:
	if v != 0 {
		n = v
		o = d
		i = at
		k = b
		p = G
		goto a
	}
	L = h
	N = v
	O = d
	P = at
	Q = b
	R = G
	goto d
ah:
	n = v
	o = au
	i = au
	k = b
	p = G
	goto a
D:
	m.StepsLeft = c - 1
	Fn1240(m, h, H)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		aj = h
		ak = V
		al = H
		am = W
		an = b
		ao = X
		ap = 0
		goto b
	}
	goto E
G:
	n = av
	o = Y
	i = Y + 28
	k = b
	p = aw
	goto a
I:
	aY = w + 32
	x = *(*int32)(unsafe.Add(a, uint32(w)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if bM == 0 {
		goto ai
	}
	ax = w + 28
	if x == 0 {
		goto aj
	}
	I = ax
	Z = aY
	aa = x
	goto J
ai:
	bN = base.B2i32(x == 0)
	if x == 0 {
		ai = r
		goto e
	}
	n = r
	o = bN
	i = aY
	k = b
	p = x
	goto a
aj:
	n = r
	o = ax
	i = ax
	k = b
	p = x
	goto a
K:
	m.StepsLeft = c - 1
	Fn1240(m, h, I)
	a = m.M
	c = m.StepsLeft
	aZ = 1
	bP = m.G1
	if bP == aZ {
		aj = h
		ak = r
		al = I
		am = Z
		an = b
		ao = aa
		ap = aZ
		goto b
	}
	goto L
N:
	n = ay
	o = ab
	i = ab + 24
	k = b
	p = az
	goto a
P:
	bT = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aB = base.B2i32(bT == 0)
	goto Q
R:
	if aB == 0 {
		goto ak
	}
	a2 = l + 28
	y = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ad == 0 {
		goto al
	}
	aC = l + 24
	if y == 0 {
		goto am
	}
	ae = aC
	aD = a2
	aE = y
	aF = ad
	goto S
ak:
	af = l
	s = l + 28
	J = b
	K = aA
	goto f
al:
	bV = base.B2i32(y == 0)
	if y == 0 {
		ai = ac
		goto e
	}
	af = bV
	s = a2
	J = y
	K = ad
	goto f
am:
	af = aC
	s = aC
	J = y
	K = ad
	goto f
T:
	m.StepsLeft = c - 1
	Fn1240(m, h, ae)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aj = h
		ak = ac
		al = ae
		am = aD
		an = aE
		ao = aF
		ap = 2
		goto b
	}
	goto U
V:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	z = s
	t = bZ
	A = s
	B = J
	C = K
	goto c
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	a8 = a7
	a9 = a7 + 24
	goto Y
Z:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto g
	}
	if ag == 0 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = b2 | 128
g:
	ba = i
	bb = ag
	goto aa
ab:
	bc = b3
	goto ac
ad:
	m.StepsLeft = c
	return
r:
	b6 = *(*int32)(unsafe.Add(a, uint32(S)+204))
	aI = b6
	goto s
t:
	m.StepsLeft = c - 1
	b8 = Fn7305(m, aI, 95, 24, 4)
	a = m.M
	c = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aj = S
		ak = ah
		al = aH
		am = aI
		an = be
		ao = bf
		ap = 3
		goto b
	}
	j = b8
	goto u
v:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = bh
	*(*int64)(unsafe.Add(a, uint32(j+12))) = bh
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 24320
	cm = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = cm
	cn = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = cn
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cb & 32767
	*(*int32)(unsafe.Add(a, uint32(ah))) = j
	bg = *(*int32)(unsafe.Add(a, uint32(S)+208))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(S)+208)) = bg + 1
	m.StepsLeft = c
	return
w:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	goto x
}
func Fn1902(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bg, bh, bi, bj, bk, o, bl, bm, bn, bo, bp, bq, br, bs, c int32
	var al, am, an, ao, ap, aq, ar, bt, bu, bv, bw, bx, by, bz, f, bA int32
	var bB, as, bC, bD, at, bE, t, d, e, p, T, C, D, bF, q, bG int32
	var bH, au, av, bI, bJ, bK, bL, bM, aw, bN, bO, E, ax, bP, bQ, bR int32
	var bS, bT, bU, bV, ay, bW, bX, F, bY, az, U, bZ, b0, v, b1, aA int32
	var b2, aB, b3, b4, b5, b6, b7, b8, aC, b9, ca, cb, aD, cc, aE, aF int32
	var G, cd, ce, V, cf, cg, y, ch, aG, W, ci, X, cj, ck, cl, cm int32
	var cn, aH, co, cp, H, aI, cq, cr, cs, ct, cu, cv, cw, aJ, cx, aK int32
	var u, aL, cy, cz, cA, aM, cB, cC, Y, cD, aN, cE, cF, cG, cH, cI int32
	var cJ, cK, aO, cL, cM, cN, aP, cO, Z, cP, w, I, cQ, cR, aQ, aR int32
	var cS, aS, cT, cU, cV, cW, cX, aT, cY, cZ, J, aU, c0, c1, c2, c3 int32
	var c4, c5, c6, aV, c7, c8, K, c9, aW, aa, da, db, x, dc, aX, dd int32
	var aY, de, df, dg, dh, di, dj, aZ, dk, dl, dm, a0, dn, a1, do, dp int32
	var a2, ab, z, dq, L, dr, ds, dt, N, du, a3, a4, a5, A, dv, O int32
	var P, a6, dw, dx, a7, dy, a8, Q, r, B, a9, dz, dA, dB, dC, dD int32
	var ac, ad, ae, af, dE, dF, R, dG, dH, dI, ba, ag, ah, ai, aj, dJ int32
	var dK, S, dL, dM, dN, bb, bc, bd, be, bf, dO, dP, ak, dQ, dR, dS int32
	var g, h, i, j, k, l, dT, dU, dV, dW, dX, dY, s, dZ, d0, d1 int32
	n = 0
	bg = m.G1
	if bg == 2 {
		goto g
	}
	c = l0
	al = n
	am = n
	an = n
	ao = n
	ap = n
	aq = n
	ar = n
h:
	bt = m.G1
	if bt == 2 {
		goto i
	}
	f = n
j:
	bA = m.G1
	if bA == 0 {
		goto k
	}
	t = al
	d = am
	e = an
	p = ao
	T = ap
	C = aq
	D = ar
l:
	bF = m.G1
	if bF == 0 {
		goto m
	}
	q = T
n:
	bG = m.G1
	if bG|q != 0 {
		goto o
	}
	aF = 1
	G = t<<(uint(aF)%32) | aF
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
r:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	y = G
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	W = y
v:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	Z = W
x:
	cP = m.G1
	if cP == 0 {
		a5 = Z
		A = q
		goto y
	}
	w = Z
	I = q
z:
	cQ = m.G1
	cR = m.G1
	if cR != 0 {
		goto A
	}
	aQ = base.B2i32(1073741823 < uint32(w))
B:
	if cQ|aQ == 0 {
		goto C
	}
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	a1 = w
E:
	do = m.G1
	if do == 0 {
		goto F
	}
	a2 = I
G:
	ab = a1
	z = a2
H:
	dq = m.G1
	if dq == 0 {
		goto I
	}
	L = ab
J:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
	N = L
L:
	du = m.G1
	if du == 0 {
		goto M
	}
	a4 = N
N:
	a5 = a4
	A = z
y:
	dv = m.G1
	if dv != 0 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == 0 {
		bb = c
		bc = O
		bd = P
		be = e
		bf = A
		goto P
	}
	a6 = O + 16
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if dw&32 != 0 {
		goto Q
	}
	a7 = a6
R:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = a8
	r = P
	B = a7
	a9 = base.B2i32(uint32(dy-a8) < uint32(P))
S:
	dz = m.G1
	if a9|dz == 0 {
		goto T
	}
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
b:
	dD = m.G1
	if dD == 0 {
		goto V
	}
	ac = Q
	ad = r
	ae = B
	af = A
W:
	dE = m.G1
	if dE == 0 {
		goto X
	}
	R = c
Y:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	dI = m.G1
	if dI == 0 {
		goto ab
	}
	ba = R
	ag = ac
	ah = ad
	ai = ae
	aj = af
ac:
	dJ = m.G1
	if dJ == 0 {
		goto ad
	}
	S = ba
ae:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
ag:
	dN = m.G1
	if dN == 0 {
		goto ah
	}
	bb = S
	bc = ag
	bd = ah
	be = ai
	bf = aj
P:
	dO = m.G1
	if dO == 0 {
		goto ai
	}
	ak = bb
aj:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
al:
	dS = m.G1
	if dS == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 32
	bk = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+24))
	br = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = bl
	al = bs
	am = bm
	an = bn
	ao = bo
	ap = bp
	aq = bq
	ar = br
	goto h
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = l
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = D
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 32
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
	f = bz
	goto j
k:
	bB = m.G0
	as = bB - 32
	m.G0 = as
	bC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	t = bE
	d = c + 56
	e = bC
	p = as
	T = at
	C = bD
	D = base.B2i32(at != 2)
	goto l
m:
	if D != 0 {
		w = t
		I = T
		goto z
	}
	q = base.B2i32(1073741823 < uint32(t))
	goto n
o:
	bH = m.G1
	au = 0
	if base.B2i32(bH == au)|base.B2i32(f == au) != 0 {
		goto an
	}
	aE = t
ao:
	G = aE
	goto p
an:
	av = 0
	bI = m.G1
	if bI == 2 {
		goto ap
	}
	E = t
	ax = av
aq:
	bP = m.G1
	if bP == 2 {
		goto ar
	}
	ay = av
as:
	bW = m.G1
	if bW == 0 {
		goto at
	}
	F = ax
au:
	bY = m.G1
	az = 0
	if base.B2i32(bY == az)|base.B2i32(ay == az) != 0 {
		goto av
	}
	v = F
aw:
	b1 = m.G1
	if b1 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		g = c
		h = t
		i = d
		j = e
		k = q
		l = 0
		goto a
	}
	aE = aD
	goto ao
ap:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	bO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	E = bN
	ax = bO
	goto aq
ay:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = E
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = F
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	aD = 0
	goto c
ar:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ay = bV
	goto as
at:
	bX = *(*int32)(unsafe.Add(a, _consts[11]))
	F = bX
	goto au
av:
	U = 1
	m.StepsLeft = b - 1
	bZ = Fn4117(m, F, U, U)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == U {
		goto ay
	}
	v = bZ
	goto aw
ax:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if aA&16384 != 0 {
		goto az
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = E
	aB = 1
aA:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = aB
	aD = v
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(v))) = aA&-16744449 | 32768
	aB = E
	goto aA
q:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	goto r
s:
	V = 1
	m.StepsLeft = b - 1
	cf = Fn10772(m, C, e, V, p)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == V {
		g = c
		h = G
		i = d
		j = e
		k = q
		l = V
		goto a
	}
	y = cf
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	aG = base.B2i32(y == 2)
	if y == 2 {
		ac = aG
		ad = d
		ae = e
		af = q
		goto W
	}
	W = aG
	goto v
w:
	X = 0
	cj = m.G1
	if cj == 2 {
		goto aB
	}
	H = d
	aI = X
aC:
	cq = m.G1
	if cq == 2 {
		goto aD
	}
	aJ = X
aE:
	cx = m.G1
	if cx == 0 {
		goto aF
	}
	u = aI
	aL = X
aG:
	cy = m.G1
	if cy == 0 {
		goto aH
	}
aI:
	cA = m.G1
	aM = 0
	if base.B2i32(cA == aM)|base.B2i32(aJ == aM) != 0 {
		goto aJ
	}
	Y = u
aK:
	cD = m.G1
	if cD == 0 {
		goto aL
	}
aM:
	aN = Y
aN:
	cE = m.G1
	if cE == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cO = m.G1
	if cO == 1 {
		g = c
		h = W
		i = d
		j = e
		k = q
		l = 2
		goto a
	}
	Z = aP
	goto x
aB:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aH)))
	cp = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	H = co
	aI = cp
	goto aC
aP:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = H
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = u
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aP = 0
	goto d
aD:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aJ = cw
	goto aE
aF:
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	u = aK
	aL = base.B2i32(aK == 0)
	goto aG
aH:
	if aL != 0 {
		goto e
	}
	if u&3 != 0 {
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(u)))
	if cz&31 == 5 {
		aN = u
		goto aN
	}
e:
	goto aI
aJ:
	m.StepsLeft = b - 1
	cB = Fn7561(m, u, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aP
	}
	Y = cB
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(H))) = Y
	goto aM
aO:
	aP = aN
	goto d
A:
	aQ = D
	goto B
C:
	aR = 1
	ab = w<<(uint(aR)%32) | aR
	z = I
	goto H
D:
	aS = 0
	cT = m.G1
	if cT == 2 {
		goto aQ
	}
	J = w
	aU = aS
aR:
	c0 = m.G1
	if c0 == 2 {
		goto aS
	}
	aV = aS
aT:
	c7 = m.G1
	if c7 == 0 {
		goto aU
	}
	K = aU
aV:
	c9 = m.G1
	aW = 0
	if base.B2i32(c9 == aW)|base.B2i32(aV == aW) != 0 {
		goto aW
	}
	x = K
aX:
	dc = m.G1
	if dc == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dn = m.G1
	if dn == 1 {
		g = c
		h = w
		i = d
		j = e
		k = I
		l = 3
		goto a
	}
	a1 = a0
	goto E
aQ:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aT)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	J = cY
	aU = cZ
	goto aR
aZ:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = J
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = K
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	a0 = 0
	goto f
aS:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aV = c6
	goto aT
aU:
	c8 = *(*int32)(unsafe.Add(a, _consts[11]))
	K = c8
	goto aV
aW:
	aa = 1
	m.StepsLeft = b - 1
	da = Fn4117(m, K, aa, aa)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == aa {
		goto aZ
	}
	x = da
	goto aX
aY:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if aX&16384 != 0 {
		goto a0
	}
	dd = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = J
	aY = 1
a1:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = aY
	a0 = x
	goto f
a0:
	*(*int32)(unsafe.Add(a, uint32(x))) = aX&-16744449 | 32768
	aY = J
	goto a1
F:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = dp
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ab
	L = p + 16
	goto J
K:
	m.StepsLeft = b - 1
	ds = Fn10772(m, C, e, 2, L)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = c
		h = L
		i = d
		j = e
		k = z
		l = 4
		goto a
	}
	N = ds
	goto L
M:
	a3 = base.B2i32(N == 2)
	if N == 2 {
		ba = c
		ag = a3
		ah = d
		ai = e
		aj = z
		goto ac
	}
	a4 = a3
	goto N
O:
	Q = a5
	r = d
	B = e
	a9 = A
	goto S
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = dx
	goto R
T:
	if r != 0 {
		goto a2
	}
a3:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + dA
	goto b
a2:
	base.MemoryCopy(m, Q, B, r)
	goto a3
U:
	m.StepsLeft = b - 1
	Fn1905(m, c, B, r, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		g = c
		h = Q
		i = r
		j = B
		k = A
		l = 5
		goto a
	}
	goto b
V:
	m.G0 = p + 32
	m.StepsLeft = b
	return r
X:
	dF = *(*int32)(unsafe.Add(a, _consts[10]))
	R = dF
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4979(m, R, 25269518, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		g = R
		h = ac
		i = ad
		j = ae
		k = af
		l = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dK = *(*int32)(unsafe.Add(a, _consts[10]))
	S = dK
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4979(m, S, 25269518, 0)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		g = S
		h = ag
		i = ah
		j = ai
		k = aj
		l = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dP = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = dP
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4979(m, ak, 25269518, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		g = ak
		h = bc
		i = bd
		j = be
		k = bf
		l = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bj, bk, bl, bm, bn, l, bo, bp, bq, br, bs, bt, bu, bv, G int32
	var f, h, aC, aD, aE, i, j, bw, bx, by, bz, bA, bB, bC, k, bD int32
	var bE, aF, aG, S, H, x, bF, I, g, ai, aH, aI, B, bG, aJ, aK int32
	var aL, aj, bH, ak, J, T, K, bI, aM, U, bJ, bK, bL, bM, bN, V int32
	var bO, bP, bQ, bR, y, aN, aO, aP, bS, bT, bU, bV, bW, bX, bY, aQ int32
	var bZ, b0, al, aR, L, b1, b2, am, W, an, ao, b3, aS, b4, b5, X int32
	var b6, aT, b7, b8, ap, b9, ca, cb, cc, cd, ce, Y, cf, cg, ch, aU int32
	var ci, aq, cj, Z, ck, aV, cl, cm, ar, as, at, au, cn, co, aa, cp int32
	var cq, cr, N, aW, aX, aY, aZ, cs, ct, ab, cu, a0, a1, a2, a3, a4 int32
	var C, z, c, d, e, cv, cw, ac, cx, cy, cz, cA, cB, cC, a5, cD int32
	var cE, ad, av, cF, cG, cH, cI, cJ, cK, cL, cM, a6, cN, cO, a7, cP int32
	var cQ, cR, cS, cT, cU, cV, a8, cW, cX, cY, a9, cZ, aw, c0, ba, n int32
	var D, c1, c2, bb, bc, ax, E, F, c3, ae, ay, az, c4, c5, c6, af int32
	var c7, bd, aA, be, ag, c8, c9, da, O, P, Q, R, db, dc, ah, dd int32
	var de, df, bf, bg, bh, bi, dg, dh, aB, di, dj, dk, o, p, q, r int32
	var s, t, u, v, dl, dm, dn, do, dp, dq, w, dr, ds, dt int32
	_ = cu
	A = 0
	bj = m.G1
	if bj == 2 {
		goto j
	}
	G = l0
	f = l1
	h = l2
	aC = A
	aD = A
	aE = A
	i = A
	j = A
k:
	bw = m.G1
	if bw == 2 {
		goto l
	}
	k = A
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	S = aC
	H = aD
	x = aE
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	ak = G
	J = h
	T = S
	K = H
q:
	bI = m.G1
	aM = 0
	if base.B2i32(bI == aM)|base.B2i32(k == aM) != 0 {
		goto r
	}
	aq = ak
s:
	cj = m.G1
	if cj == 0 {
		goto t
	}
	Z = aq
u:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
w:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	ar = Z
	as = J
	at = T
	au = K
y:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	aa = ar
A:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
C:
	cr = m.G1
	if cr == 0 {
		goto D
	}
	N = aa
	aW = f
	aX = as
	aY = at
	aZ = au
E:
	cs = m.G1
	if cs == 0 {
		goto F
	}
	a2 = aW
	a3 = aY
	a4 = aZ
G:
	C = N
	z = a2
	c = aX
	d = a3
	e = a4
b:
	cv = m.G1
	if cv == 0 {
		goto H
	}
	ac = C
I:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(k == 3) != 0 {
		goto J
	}
	aw = ac
K:
	c0 = m.G1
	if c0 == 0 {
		goto L
	}
	n = aw
	D = z
M:
	c1 = m.G1
	if c1 == 0 {
		goto N
	}
	ax = D
	E = i
	F = j
O:
	c3 = m.G1
	if c3 == 0 {
		goto P
	}
	az = ax
Q:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(k == 4) != 0 {
		goto R
	}
S:
	c6 = m.G1
	if c6 == 0 {
		goto T
	}
	af = az
U:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	ag = n
W:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(k == 5) != 0 {
		goto X
	}
Y:
	da = m.G1
	if da == 0 {
		goto Z
	}
	O = ag
	P = af
	Q = E
	R = F
d:
	db = m.G1
	if db == 0 {
		goto aa
	}
	ah = O
ab:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(k == 6) != 0 {
		goto ac
	}
ad:
	df = m.G1
	if df == 0 {
		goto ae
	}
	bf = ah
	bg = P
	bh = Q
	bi = R
af:
	dg = m.G1
	if dg == 0 {
		goto ag
	}
	aB = bf
ah:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(k == 7) != 0 {
		goto ai
	}
aj:
	dk = m.G1
	if dk == 0 {
		goto ak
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
	l = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	G = bo
	f = bv
	h = bp
	aC = bq
	aD = br
	aE = bs
	i = bt
	j = bu
	goto k
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = v
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 32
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
	k = bC
	goto m
n:
	bE = m.G0
	aF = bE - 32
	m.G0 = aF
	aG = 2
	S = aG
	H = aG
	x = aF
	goto o
p:
	switch G {
	case 0:
		C = G
		z = f
		c = h
		d = S
		e = H
		goto b
	case 1:
		goto al
	case 2:
	default:
		ar = G
		as = h
		at = S
		au = H
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bG = base.B2i32(B == 0)
	if B == 0 {
		aj = bG
		goto e
	}
	aJ = B & 3
	if aJ != 0 {
		aj = aJ
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	aL = base.B2i32(aK&31 == 8)
	if aK&31 == 8 {
		C = aL
		z = f
		c = h
		d = B
		e = aI
		goto b
	}
	aj = aL
e:
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = aj
	J = bH
	T = B
	K = aI
	goto q
al:
	I = 2
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = base.B2i32(g != I)
	if ai == 0 {
		goto am
	}
	if g == 0 {
		goto an
	}
	aH = base.B2i32(g&3 == 0)
	if g&3 == 0 {
		N = g
		aW = aH
		aX = h
		aY = I
		aZ = H
		goto E
	}
	C = g
	z = aH
	c = h
	d = I
	e = g
	goto b
am:
	C = g
	z = ai
	c = h
	d = I
	e = 2
	goto b
an:
	C = g
	z = ai
	c = h
	d = I
	e = g
	goto b
r:
	U = 0
	bJ = m.G1
	if bJ == 2 {
		goto ao
	}
	y = K
	aN = U
	aO = U
	aP = U
ap:
	bS = m.G1
	if bS == 2 {
		goto aq
	}
	aQ = U
ar:
	bZ = m.G1
	if bZ == 0 {
		goto as
	}
	am = y
	W = aN
	an = aO
	ao = aP
at:
	b3 = m.G1
	aS = 0
	if base.B2i32(b3 == aS)|base.B2i32(aQ == aS) != 0 {
		goto au
	}
	X = W
av:
	b6 = m.G1
	if b6 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ci = m.G1
	if ci == 1 {
		o = ak
		p = f
		q = J
		r = T
		s = K
		t = i
		u = j
		v = 0
		goto a
	}
	aq = aU
	goto s
ao:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	bP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = bO
	aN = bP
	aO = bR
	aP = bQ
	goto ap
ax:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = am
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = an
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	aU = 0
	goto f
aq:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aQ = bY
	goto ar
as:
	b0 = m.G0
	al = b0 - 16
	m.G0 = al
	if y == 0 {
		goto g
	}
	if y&3 != 0 {
		goto g
	}
	L = y + 4
c:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	b2 = Fn7517(m, b1)
	a = m.M
	b = m.StepsLeft
	am = 0
	W = b2
	an = al + 15
	ao = al
	goto at
g:
	switch y {
	case 0:
		L = 28505444
		goto c
	default:
	case 2:
		goto ay
	case 6:
		goto az
	}
	if y&1 != 0 {
		goto aA
	}
	aR = 28506972
aB:
	L = aR
	goto c
az:
	L = 28505440
	goto c
ay:
	L = 28505436
	goto c
aA:
	aR = 28505372
	goto aB
au:
	m.StepsLeft = b - 1
	b4 = Fn10497(m, W, an, 4875)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ax
	}
	X = b4
	goto av
aw:
	if X == 2 {
		ap = am
		goto h
	}
	aT = X + 16
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if b7&32 == 0 {
		ap = aT
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	ap = b8
h:
	m.G0 = ao + 16
	aU = ap
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aq
	Z = x + 16
	goto u
v:
	m.StepsLeft = b - 1
	Fn4979(m, J, 25344144, Z)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cl = m.G1
	if cl == aV {
		o = Z
		p = f
		q = J
		r = T
		s = K
		t = i
		u = j
		v = aV
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = co
	goto A
B:
	m.StepsLeft = b - 1
	Fn4979(m, aa, 25361808, x)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		o = aa
		p = f
		q = as
		r = at
		s = au
		t = i
		u = j
		v = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	ab = ct & 31
	cu = base.B2i32(ab == 8)
	if ab == 8 {
		goto aC
	}
	a0 = N
aD:
	if ab == 8 {
		goto aE
	}
	a1 = 2
aF:
	a2 = ab
	a3 = a1
	a4 = a0
	goto G
aC:
	a0 = 2
	goto aD
aE:
	a1 = N
	goto aF
H:
	cw = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = cw
	goto I
J:
	cy = m.G1
	if cy == 2 {
		goto aG
	}
	ad = c
	av = ac
aH:
	cF = m.G1
	cG = m.G1
	if cG == 2 {
		goto aI
	}
	a6 = 0
aJ:
	if base.B2i32(cF == 0)|base.B2i32(a6 == 0) != 0 {
		goto aK
	}
	a7 = ad
aL:
	cP = m.G1
	if cP == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cZ = m.G1
	if cZ == 1 {
		o = ac
		p = z
		q = c
		r = d
		s = e
		t = i
		u = j
		v = 3
		goto a
	}
	aw = a9
	goto K
aG:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(a5)))
	cE = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ad = cD
	av = cE
	goto aH
aN:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ad
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = av
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	a9 = 0
	goto i
aI:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	a6 = cM
	goto aJ
aK:
	m.StepsLeft = b - 1
	cN = Fn10580(m, ad, av, 2)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aN
	}
	a7 = cN
	goto aL
aM:
	a9 = a7
	goto i
L:
	if aw&-3 != 0 {
		goto aO
	}
	ba = 27705108
aP:
	n = ba
	D = base.B2i32(c == 0)
	goto M
aO:
	ba = 27705044
	goto aP
N:
	if D != 0 {
		O = n
		P = D
		Q = i
		R = j
		goto d
	}
	if c&3 != 0 {
		O = n
		P = D
		Q = i
		R = j
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c2&31 != 12 {
		O = n
		P = D
		Q = i
		R = j
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bc = bb & -2
	ax = bc
	E = bb
	F = bc
	goto O
P:
	ae = ax
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == ae {
		af = ae
		goto U
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	if ay != 0 {
		ae = ay
		goto aQ
	}
	az = ay
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5019(m, F, n)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		o = n
		p = az
		q = c
		r = d
		s = e
		t = E
		u = F
		v = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bd = c + 20
	if E&1 == 0 {
		goto aR
	}
	be = bd
aS:
	ag = be
	goto W
aR:
	aA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if aA == 0 {
		bf = aA
		bg = af
		bh = E
		bi = F
		goto af
	}
	be = aA
	goto aS
X:
	m.StepsLeft = b - 1
	Fn1911(m, ag, e, d)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		o = ag
		p = af
		q = c
		r = d
		s = e
		t = E
		u = F
		v = 5
		goto a
	}
	goto Y
Z:
	m.G0 = x + 32
	m.StepsLeft = b
	return c
aa:
	dc = *(*int32)(unsafe.Add(a, uint32(O)))
	ah = dc
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5020(m, c, ah)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		o = ah
		p = P
		q = c
		r = d
		s = e
		t = Q
		u = R
		v = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	dh = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = dh
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4979(m, aB, 25186644, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		o = aB
		p = bg
		q = c
		r = d
		s = e
		t = bh
		u = bi
		v = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1921(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bJ, bK, bL, bM, bN, v, bO, bP, bQ, bR, bS, bT, bU, e, g int32
	var aJ, ai, aK, z, A, bV, bW, bX, bY, bZ, b0, b1, h, b2, b3, aL int32
	var b4, T, d, b5, aM, b6, b7, b8, b9, ca, aN, cb, cc, U, aj, cd int32
	var ce, cf, cg, ch, ci, cj, ck, aO, cl, cm, aP, cn, co, cp, cq, cr int32
	var cs, ct, aQ, cu, cv, cw, aR, cx, ak, cy, aS, B, i, cz, cA, aT int32
	var aU, al, V, j, cB, W, am, an, cC, aV, cD, cE, aW, cF, aX, ao int32
	var aY, X, aZ, a0, a1, a2, C, Y, J, k, w, cG, cH, Z, cI, a3 int32
	var cJ, a4, aa, K, cK, a5, cL, cM, cN, cO, cP, D, cQ, cR, cS, cT int32
	var cU, cV, ap, aq, ar, as, L, a6, cW, cX, cY, cZ, c0, c1, c2, a7 int32
	var c3, c4, at, au, c5, a8, c6, c7, a9, c8, c9, da, db, dc, dd, de int32
	var E, df, dg, dh, ba, di, av, dj, dk, f, bb, dl, dm, dn, bc, bd int32
	var N, n, be, bf, do, dp, dq, aw, dr, O, ds, ax, bg, ay, dt, bh int32
	var du, dv, dw, dx, dy, bi, dz, dA, c, bj, dB, dC, dD, dE, dF, dG int32
	var dH, bk, dI, dJ, bl, az, dK, bm, dL, dM, ab, aA, aB, bn, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, bo, dV, dW, dX, aC, dY, bp, ac, F, P int32
	var l, dZ, bq, br, bs, aD, d0, bt, d1, d2, d3, d4, d5, bu, d6, d7 int32
	var ad, bv, d8, d9, ea, eb, ec, ed, ee, bw, ef, eg, ae, eh, bx, aE int32
	var ei, ej, G, ek, by, el, bz, em, en, eo, ep, eq, er, bA, es, et int32
	var eu, bB, ev, bC, aF, aG, af, aH, ew, H, ag, Q, I, R, S, ex int32
	var ey, ah, ez, eA, eB, bD, bE, bF, bG, bH, bI, eC, eD, aI, eE, eF int32
	var eG, o, p, q, r, s, t, u, eH, eI, eJ, eK, eL, eM, x, eN int32
	var eO, eP int32
	y = 0
	bJ = m.G1
	if bJ == 2 {
		goto i
	}
	e = l0
	g = l1
	aJ = y
	ai = y
	aK = y
	z = y
	A = y
j:
	bV = m.G1
	if bV == 2 {
		goto k
	}
	h = y
l:
	b2 = m.G1
	if b2 == 0 {
		goto m
	}
	T = aJ
	d = aK
n:
	b5 = m.G1
	aM = 0
	if base.B2i32(b5 == aM)|base.B2i32(h == aM) != 0 {
		goto o
	}
	ak = T
p:
	cy = m.G1
	if cy == 0 {
		goto q
	}
	B = ak
	i = ai
r:
	cz = m.G1
	if cz == 0 {
		goto s
	}
	al = B
	V = z
	j = A
t:
	cB = m.G1
	if cB == 0 {
		goto u
	}
	an = al
v:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	aW = an
z:
	cF = m.G1
	if cF == 0 {
		goto A
	}
	C = e
	Y = g
	J = aW
	k = i
	w = V
B:
	cG = m.G1
	if cG == 0 {
		goto C
	}
	Z = Y
D:
	cI = m.G1
	if cI == 0 {
		goto E
	}
	aa = C
	K = Z
F:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	av = aa
H:
	dj = m.G1
	if dj == 0 {
		goto I
	}
	f = av
	bb = K
J:
	dl = m.G1
	dm = m.G1
	if dm != 0 {
		goto K
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	N = bd
	n = bc
	be = base.B2i32(uint32(k) <= uint32(bc-bd))
L:
	if be != 0 {
		goto M
	}
	bf = 1
N:
	if bf != 0 {
		goto O
	}
	O = k
P:
	ds = m.G1
	if ds == 0 {
		goto Q
	}
	ay = N
R:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
	bp = f
T:
	ac = bp
	F = ay
	P = n
	l = O
b:
	dZ = m.G1
	if dZ == 0 {
		goto U
	}
	aD = ac
V:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
	bC = P
X:
	aF = aD
	aG = F
	af = bC
	aH = l
e:
	ew = m.G1
	if ew == 0 {
		goto Y
	}
	H = aF
	ag = aG
	Q = af
	I = aH
	R = w
	S = j
c:
	ex = m.G1
	if ex == 0 {
		goto Z
	}
	ah = ag
aa:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(h == 6) != 0 {
		goto ab
	}
ac:
	eB = m.G1
	if eB == 0 {
		goto ad
	}
	bD = H
	bE = ah
	bF = Q
	bG = I
	bH = R
	bI = S
ae:
	eC = m.G1
	if eC == 0 {
		goto af
	}
	aI = bD
ag:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(h == 7) != 0 {
		goto ah
	}
ai:
	eG = m.G1
	if eG == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 28
	bN = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = bO
	g = bU
	aJ = bP
	ai = bR
	aK = bQ
	z = bS
	A = bT
	goto j
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = u
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = t
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 28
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
	aL = b3 - 48
	m.G0 = aL
	b4 = *(*int32)(unsafe.Add(a, _consts[12]))
	T = b4
	d = aL
	goto n
o:
	b6 = m.G1
	if b6 == 2 {
		goto ak
	}
	U = e
	aj = T
al:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto am
	}
	aO = 0
an:
	if base.B2i32(cd == 0)|base.B2i32(aO == 0) != 0 {
		goto ao
	}
	aP = U
ap:
	cn = m.G1
	if cn == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cx = m.G1
	if cx == 1 {
		o = e
		p = g
		q = T
		r = ai
		s = z
		t = A
		u = 0
		goto a
	}
	ak = aR
	goto p
ak:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aN)))
	cc = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	U = cb
	aj = cc
	goto al
ar:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = U
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aj
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	aR = 0
	goto f
am:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aO = ck
	goto an
ao:
	m.StepsLeft = b - 1
	cl = Fn10580(m, U, aj, 2)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto ar
	}
	aP = cl
	goto ap
aq:
	aR = aP
	goto f
q:
	if ak&-3 != 0 {
		goto as
	}
	aS = 27705108
at:
	B = base.B2i32(e == 0)
	i = aS
	goto r
as:
	aS = 27705044
	goto at
s:
	if B != 0 {
		H = e
		ag = g
		Q = B
		I = i
		R = z
		S = A
		goto c
	}
	if e&3 != 0 {
		H = e
		ag = g
		Q = B
		I = i
		R = z
		S = A
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if cA&31 != 12 {
		H = e
		ag = g
		Q = B
		I = i
		R = z
		S = A
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aU = aT & -2
	al = aU
	V = aU
	j = aT
	goto t
u:
	W = al
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == i {
		aW = W
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(W)+52))
	if am != 0 {
		W = am
		goto au
	}
	an = am
	goto v
w:
	m.StepsLeft = b - 1
	Fn5019(m, V, i)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cD = m.G1
	if cD == aV {
		o = e
		p = g
		q = an
		r = i
		s = V
		t = j
		u = aV
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aX = e + 20
	ao = 1
	aY = j & ao
	if aY == 0 {
		goto av
	}
	a0 = aX
	a1 = aY
aw:
	a2 = g >> 1
	C = a0
	Y = base.B2i32(a2 == 0)
	J = ao
	k = a2
	w = a1
	goto B
av:
	X = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = base.B2i32(X == 0)
	if X == 0 {
		bD = X
		bE = g
		bF = ao
		bG = i
		bH = aZ
		bI = j
		goto ae
	}
	a0 = X
	a1 = aZ
	goto aw
C:
	if Y != 0 {
		aF = C
		aG = Y
		af = J
		aH = k
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C)+52))
	Z = base.B2i32(cH == 2)
	goto D
E:
	if Z != 0 {
		f = C
		bb = Z
		goto J
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a3
	cJ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 44
	a4 = d + 16
	aa = a4
	K = a4
	goto F
G:
	a5 = 0
	cL = m.G1
	if cL == 2 {
		goto ax
	}
	ap = 1203
	aq = aa
	ar = 1204
	as = K
	L = d
	a6 = a5
ay:
	cW = m.G1
	if cW == 2 {
		goto az
	}
	a7 = a5
aA:
	c3 = m.G1
	if c3 == 0 {
		goto aB
	}
	au = a6
aC:
	c5 = m.G1
	a8 = 0
	if base.B2i32(c5 == a8)|base.B2i32(a7 == a8) != 0 {
		goto aD
	}
	a9 = L
aE:
	c8 = m.G1
	if c8 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	di = m.G1
	if di == 1 {
		o = aa
		p = K
		q = J
		r = k
		s = w
		t = j
		u = 2
		goto a
	}
	av = ba
	goto H
ax:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 24
	cP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	cR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ap = cQ
	aq = cR
	ar = cS
	as = cT
	L = cU
	a6 = cV
	goto ay
aG:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ap
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = au
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 24
	ba = 0
	goto g
az:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a7 = c2
	goto aA
aB:
	c4 = m.G0
	at = c4 - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = L
	au = at
	goto aC
aD:
	m.StepsLeft = b - 1
	c6 = Fn5190(m, ap, aq, ar, as, L)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aG
	}
	a9 = c6
	goto aE
aF:
	m.G0 = au + 16
	ba = a9
	goto g
I:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ac = av
	F = K
	P = J
	l = dk
	goto b
K:
	N = bb
	n = J
	be = w
	goto L
M:
	bf = dl
	goto N
O:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 3) != 0 {
		goto aH
	}
	aw = k
aI:
	dr = m.G1
	if dr == 0 {
		ac = f
		F = N
		P = n
		l = aw
		goto b
	}
	O = aw
	goto P
aH:
	m.StepsLeft = b - 1
	dp = Fn1899(m, f, 0, k)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		o = f
		p = N
		q = n
		r = k
		s = w
		t = j
		u = 3
		goto a
	}
	aw = dp
	goto aI
Q:
	ax = N + O
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	bg = base.B2i32(uint32(ax) < uint32(n))
	if uint32(ax) < uint32(n) {
		ac = f
		F = bg
		P = n
		l = O
		goto b
	}
	ay = bg
	goto R
S:
	bh = 0
	du = m.G1
	if du == 2 {
		goto aJ
	}
	c = f
	bj = bh
aK:
	dB = m.G1
	if dB == 2 {
		goto aL
	}
	bk = bh
aM:
	dI = m.G1
	if dI == 0 {
		goto aN
	}
	az = bj
aO:
	dK = m.G1
	bm = 0
	if base.B2i32(dK == bm)|base.B2i32(bk == bm) != 0 {
		goto aP
	}
aQ:
	dM = m.G1
	if dM == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dY = m.G1
	if dY == 1 {
		o = f
		p = ay
		q = n
		r = O
		s = w
		t = j
		u = 4
		goto a
	}
	bp = aC
	goto T
aJ:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bi)))
	dA = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	c = dz
	bj = dA
	goto aK
aS:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = c
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = az
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 8
	aC = 0
	goto d
aL:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bk = dH
	goto aM
aN:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if dJ == bl+8 {
		goto aT
	}
aU:
	az = bl
	goto aO
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto aU
aP:
	m.StepsLeft = b - 1
	Fn1893(m, az)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto aS
	}
	goto aQ
aR:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = base.B2i32(ab != c+8)
	if aA != 0 {
		bn = *(*int32)(unsafe.Add(a, uint32(ab)+12))
		dN = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(ab)+12)) = dN
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = bn
		dO = *(*int32)(unsafe.Add(a, uint32(bn)))
		*(*int32)(unsafe.Add(a, uint32(c))) = dO
		aC = aA
		goto d
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = aA
	goto d
U:
	bq = base.B2i32(1073741823 < uint32(l))
	if bq != 0 {
		aD = bq
		goto V
	}
	br = 1
	bs = l << (uint(br) % 32)
	aF = bs
	aG = F
	af = bs | br
	aH = l
	goto e
W:
	bt = 0
	d1 = m.G1
	if d1 == 2 {
		goto aV
	}
	ad = l
	bv = bt
aW:
	d8 = m.G1
	if d8 == 2 {
		goto aX
	}
	bw = bt
aY:
	ef = m.G1
	if ef == 0 {
		goto aZ
	}
	ae = bv
a0:
	eh = m.G1
	bx = 0
	if base.B2i32(eh == bx)|base.B2i32(bw == bx) != 0 {
		goto a1
	}
	G = ae
a2:
	ek = m.G1
	if ek == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ev = m.G1
	if ev == 1 {
		o = aD
		p = F
		q = P
		r = l
		s = w
		t = j
		u = 5
		goto a
	}
	bC = bB
	goto X
aV:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	ad = d6
	bv = d7
	goto aW
a4:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = 0
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ad
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = ae
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 8
	bB = 0
	goto h
aX:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bw = ee
	goto aY
aZ:
	eg = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = eg
	goto a0
a1:
	aE = 1
	m.StepsLeft = b - 1
	ei = Fn4117(m, ae, aE, aE)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == aE {
		goto a4
	}
	G = ei
	goto a2
a3:
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if by&16384 != 0 {
		goto a5
	}
	el = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(el))) = ad
	bz = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = bz
	bB = G
	goto h
a5:
	*(*int32)(unsafe.Add(a, uint32(G))) = by&-16744449 | 32768
	bz = ad
	goto a6
Y:
	m.G0 = d + 48
	m.StepsLeft = b
	return af
Z:
	ey = *(*int32)(unsafe.Add(a, uint32(I)))
	ah = ey
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5020(m, H, ah)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		o = H
		p = ah
		q = Q
		r = I
		s = R
		t = S
		u = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	eD = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = eD
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4979(m, aI, 25186644, 0)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		o = aI
		p = bE
		q = bF
		r = bG
		s = bH
		t = bI
		u = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2071(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ck, cl, cm, cn, co, i, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var c, a9, av, ba, B, A, j, k, l, cy, cz, cA, cB, cC, cD, cE int32
	var e, cF, bb, aw, U, z, cG, bc, bd, cH, cI, cJ, cK, cL, ax, cM int32
	var cN, cO, F, ay, az, cP, cQ, cR, cS, cT, cU, cV, be, cW, cX, bf int32
	var cY, aA, bg, bh, cZ, bi, c0, c1, bj, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, aB, db, dc, dd, aC, de, n, df, dg, bk, dh, bl, di, dj int32
	var dk, dl, dm, bm, dn, do, C, aD, dp, dq, dr, ds, dt, du, dv, aE int32
	var dw, dx, bn, dy, G, bo, bp, dz, bq, dA, dB, dC, dD, dE, aF, dF int32
	var br, dG, d, aG, dH, dI, dJ, dK, bs, dL, bt, aH, dM, bu, dN, dO int32
	var bv, bw, H, dP, bx, by, bz, bA, dQ, dR, dS, dT, dU, dV, bB, dW int32
	var dX, dY, bC, dZ, d0, d1, d2, V, d3, W, d4, d5, d6, bD, d7, aI int32
	var bE, bF, bG, bH, aJ, aK, d8, d9, ea, eb, ec, ed, aL, ee, ef, X int32
	var aM, eg, eh, ei, ej, ek, el, em, bI, en, eo, aN, ep, bJ, bK, eq int32
	var er, es, et, eu, ev, ew, ex, aO, ey, ez, eA, eB, eC, eD, bL, bM int32
	var f, eE, eF, eG, eH, Y, I, J, eI, eJ, eK, eL, eM, eN, bN, eO int32
	var eP, Z, aP, eQ, eR, eS, eT, eU, eV, eW, eX, bO, eY, eZ, bP, e0 int32
	var e1, e2, e3, e4, e5, e6, bQ, e7, e8, e9, bR, fa, o, fb, fc, D int32
	var fd, fe, aa, ff, fg, fh, fi, fj, aQ, fk, fl, fm, ab, aR, bS, fn int32
	var fo, fp, fq, fr, fs, ft, K, fu, fv, bT, fw, bU, aS, fx, fy, L int32
	var fz, bV, bW, fA, fB, bX, fC, ac, N, fD, fE, fF, bY, fG, ad, fH int32
	var fI, ae, fJ, fK, fL, aT, fM, fN, fO, af, ag, ah, fP, fQ, fR, fS int32
	var fT, fU, aU, fV, fW, fX, fY, fZ, f0, f1, ai, f2, bZ, f3, f4, f5 int32
	var f6, f7, aV, f8, f9, ga, aj, aW, ak, gb, gc, gd, ge, gf, gg, gh int32
	var aX, gi, b0, gj, gk, gl, b1, gm, gn, b2, gp, gq, gr, gs, gt, gu int32
	var aY, gv, gw, gx, b3, gy, b4, gz, b5, b6, O, P, al, g, b7, E int32
	var gA, am, gB, gC, gD, b8, b9, gE, aZ, Q, gF, ca, gG, gH, gI, cb int32
	var gJ, a0, gK, an, gL, gM, gN, gO, gP, a1, gQ, gR, gS, ao, a2, cc int32
	var gT, gU, gV, gW, gX, gY, gZ, R, g0, g1, cd, g2, ce, a3, g3, g4 int32
	var S, g5, cf, cg, g6, g7, ch, g8, ap, T, g9, ha, hb, ci, hc, aq int32
	var hd, he, ar, hf, hg, hh, a4, hi, hj, hk, as, at, au, hl, hm, hn int32
	var ho, hp, hq, a5, hr, hs, ht, hu, hv, a6, a7, hw, hx, p, q, r int32
	var s, t, u, v, w, x, hy, hz, hA, hB, hC, hD, y, hE, hF, hG int32
	var hH, cj, a8 int64
	_, _ = eq, gl
	h = 0
	ck = m.G1
	if ck == 2 {
		goto n
	}
	c = l0
	a9 = h
	av = h
	ba = h
	B = h
	A = h
	j = h
	k = h
	l = h
o:
	cy = m.G1
	if cy == 2 {
		goto p
	}
	e = h
q:
	cF = m.G1
	if cF == 0 {
		goto r
	}
	U = a9
	z = ba
s:
	cG = m.G1
	bc = 0
	if base.B2i32(cG == bc)|base.B2i32(e == bc) != 0 {
		goto t
	}
	n = av
u:
	df = m.G1
	if df == 0 {
		goto v
	}
w:
	dg = m.G1
	if n != 0 {
		goto x
	}
	bk = 1
y:
	if bk != 0 {
		goto z
	}
A:
	d1 = m.G1
	if d1 == 0 {
		goto B
	}
	V = U
C:
	d3 = m.G1
	if d3 == 0 {
		goto D
	}
	W = V
E:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	bD = W
G:
	d7 = m.G1
	if d7 == 0 {
		goto H
	}
	bG = bD
	bH = B
I:
	aJ = bG
	aK = bH
J:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	eC = m.G1
	if eC == 0 {
		goto M
	}
	bL = aK
N:
	bM = aJ
	f = bL
O:
	eE = m.G1
	if eE == 0 {
		goto P
	}
	Y = c
	I = bM
	J = n
Q:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
	o = A
S:
	fb = m.G1
	if fb == 0 {
		goto T
	}
	D = Y
U:
	fd = m.G1
	if fd == 0 {
		goto V
	}
W:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
Y:
	fZ = m.G1
	if fZ == 0 {
		goto Z
	}
aa:
	f0 = m.G1
	if f0 == 0 {
		goto ab
	}
	ai = I
ac:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(e == 6) != 0 {
		goto ad
	}
	b4 = D
ae:
	gz = m.G1
	if gz == 0 {
		goto af
	}
	b6 = b4
	O = j
	P = k
	al = l
ag:
	g = b6
	b7 = ai
	E = J
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = m.G1
	if gA == 0 {
		goto ai
	}
	Q = b7
aj:
	gF = m.G1
	if Q != 0 {
		goto ak
	}
	ca = 1
al:
	if ca != 0 {
		goto am
	}
	a0 = g
an:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(e == 8) != 0 {
		goto ao
	}
ap:
	hv = m.G1
	if hv == 0 {
		goto aq
	}
	a6 = a0
	a7 = Q
g:
	hw = m.G1
	if hw == 0 {
		goto ar
	}
e:
	hx = m.G1
	if hx == 0 {
		goto as
	}
at:
	m.StepsLeft = b
	return
n:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 36
	co = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = cp
	a9 = cx
	av = cq
	ba = cr
	B = cs
	A = ct
	j = cu
	k = cv
	l = cw
	goto o
a:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = x
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = w
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 36
	m.StepsLeft = b
	return
p:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	e = cE
	goto q
r:
	bb = m.G0
	aw = bb - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw))) = c
	U = bb
	z = aw
	goto s
t:
	bd = 0
	cH = m.G1
	if cH == 2 {
		goto au
	}
	F = c
	ay = 8
	az = bd
av:
	cP = m.G1
	if cP == 2 {
		goto aw
	}
	be = bd
ax:
	cW = m.G1
	cX = m.G1
	if cX != 0 {
		goto ay
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cY = int32(*(*int16)(unsafe.Add(a, uint32(bf)+16)))
	aA = bf
	bg = base.B2i32(cY < 0)
az:
	if bg != 0 {
		goto aA
	}
	bh = 1
aB:
	if bh != 0 {
		goto aC
	}
aD:
	c3 = m.G1
	if c3 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	de = m.G1
	if de == 1 {
		p = c
		q = U
		r = av
		s = B
		t = A
		u = j
		v = k
		w = l
		x = 0
		goto a
	}
	n = aC
	goto u
au:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 12
	cL = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(ax)))
	cN = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	F = cM
	ay = cN
	az = cO
	goto av
aF:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = F
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	aC = 0
	goto f
aw:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	be = cV
	goto ax
ay:
	aA = az
	bg = az
	goto az
aA:
	bh = cW
	goto aB
aC:
	cZ = m.G1
	bi = 0
	if base.B2i32(cZ == bi)|base.B2i32(be == bi) != 0 {
		goto aG
	}
	bj = F
aH:
	c2 = m.G1
	if c2 == 0 {
		goto aI
	}
	goto aD
aG:
	m.StepsLeft = b - 1
	c0 = Fn2368(m, F, ay)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aF
	}
	bj = c0
	goto aH
aI:
	aC = bj
	goto f
aE:
	c4 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aC = c4
	goto f
v:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	goto w
x:
	bk = dg
	goto y
z:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 1) != 0 {
		goto aJ
	}
aK:
	d0 = m.G1
	if d0 == 0 {
		goto e
	}
	goto A
aJ:
	bl = 0
	di = m.G1
	if di == 2 {
		goto aL
	}
	C = c
	aD = bl
aM:
	dp = m.G1
	if dp == 2 {
		goto aN
	}
	aE = bl
aO:
	dw = m.G1
	dx = m.G1
	if dx != 0 {
		goto aP
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+17)))
	G = bn
	bo = base.B2i32(dy&144 == 0)
aQ:
	if bo != 0 {
		goto aR
	}
	bp = 1
aS:
	if bp != 0 {
		goto aT
	}
aU:
	dD = m.G1
	if dD == 0 {
		goto aV
	}
aW:
	aF = G
aX:
	dF = m.G1
	if dF == 0 {
		goto aY
	}
	d = C
	aG = aF
aZ:
	dH = m.G1
	if dH == 0 {
		goto a0
	}
	aH = aG
a1:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aE == 1) != 0 {
		goto a2
	}
a3:
	dO = m.G1
	if dO == 0 {
		goto a4
	}
b:
	bC = 1
	dZ = m.G1
	if dZ == bC {
		p = c
		q = U
		r = n
		s = B
		t = A
		u = j
		v = k
		w = l
		x = bC
		goto a
	}
	goto aK
aL:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 8
	dm = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(bm)))
	do = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	C = dn
	aD = do
	goto aM
h:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bA
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = by
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = bz
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	goto b
aN:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	aE = dv
	goto aO
aP:
	G = aD
	bo = aD
	goto aQ
aR:
	bp = dw
	goto aS
aT:
	dz = m.G1
	bq = 0
	if base.B2i32(dz == bq)|base.B2i32(aE == bq) != 0 {
		goto a5
	}
a6:
	dB = m.G1
	if dB == 0 {
		goto a7
	}
	goto aU
a5:
	m.StepsLeft = b - 1
	Fn2259(m, G)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		by = C
		bz = G
		bA = 0
		goto h
	}
	goto a6
a7:
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = dC
	goto aX
aV:
	dE = 1
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(dE)
	goto aW
aY:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = 7
	br = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(br)+83)))
	d = br
	aG = dG
	goto aZ
a0:
	if aG != 0 {
		goto b
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if dI != 0 {
		goto b
	}
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(dJ)
	dK = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < dK {
		goto a8
	}
a9:
	bs = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(bs)
	dL = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = dL + 1
	bt = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if bt == bs {
		goto b
	}
	aH = bt
	goto a1
a8:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto a9
a2:
	m.StepsLeft = b - 1
	Fn2254(m, aH, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dN = m.G1
	if dN == bu {
		by = d
		bz = aH
		bA = bu
		goto h
	}
	goto a3
a4:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = 7
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+164))
	if bw == 0 {
		goto b
	}
	H = bw
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 7
	dP = *(*int32)(unsafe.Add(a, uint32(H)+40))
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = dP + 1
	bx = *(*int32)(unsafe.Add(a, uint32(H)+164))
	if bx != 0 {
		H = bx
		goto ba
	}
	goto b
B:
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = d2
	goto C
D:
	if V != 0 {
		aJ = V
		aK = B
		goto J
	}
	W = n + 4
	goto E
F:
	m.StepsLeft = b - 1
	d5 = Fn2066(m, 1286, z, W)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		p = c
		q = W
		r = n
		s = B
		t = A
		u = j
		v = k
		w = l
		x = 2
		goto a
	}
	bD = d5
	goto G
H:
	aI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bF = base.B2i32(bE == 0)
	if bE == 0 {
		bM = bF
		f = aI
		goto O
	}
	bG = bF
	bH = aI
	goto I
K:
	d9 = m.G1
	if d9 == 2 {
		goto bb
	}
	X = c
	aM = 25288625
	cj = 0
bc:
	eg = m.G1
	if eg == 2 {
		goto bd
	}
	bI = 0
be:
	en = m.G1
	if en == 0 {
		goto bf
	}
	aN = X
	a8 = cj
bg:
	ep = m.G1
	bJ = 0
	if base.B2i32(ep == bJ)|base.B2i32(bI == bJ) != 0 {
		goto bh
	}
i:
	eB = m.G1
	if eB == 1 {
		p = c
		q = aJ
		r = n
		s = aK
		t = A
		u = j
		v = k
		w = l
		x = 3
		goto a
	}
	goto L
bb:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(aL)))
	hH = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	X = ee
	aM = ef
	cj = hH
	goto bc
bi:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = a8
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 16
	goto i
bd:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bI = em
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = 1
	eo = *(*int32)(unsafe.Add(a, uint32(X)))
	aN = eo
	a8 = base.I64_extend_i32_s(int32(-1))
	goto bg
bh:
	bK = 1
	m.StepsLeft = b - 1
	eq = Fn2258(m, aN, aM, a8, bK, -1)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == bK {
		goto bi
	}
	goto i
M:
	eD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bL = eD
	goto N
P:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	eH = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = eG
	I = eH
	J = 0
	goto Q
R:
	eJ = m.G1
	if eJ == 2 {
		goto bj
	}
	Z = Y
	aP = I
bk:
	eQ = m.G1
	eR = m.G1
	if eR == 2 {
		goto bl
	}
	bO = 0
bm:
	if base.B2i32(eQ == 0)|base.B2i32(bO == 0) != 0 {
		goto bn
	}
	bP = Z
bo:
	e0 = m.G1
	if e0 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fa = m.G1
	if fa == 1 {
		p = Y
		q = I
		r = J
		s = f
		t = A
		u = j
		v = k
		w = l
		x = 4
		goto a
	}
	o = bR
	goto S
bj:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 8
	eN = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(bN)))
	eP = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	Z = eO
	aP = eP
	goto bk
bq:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Z
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aP
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 8
	bR = 0
	goto j
bl:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	bO = eX
	goto bm
bn:
	m.StepsLeft = b - 1
	eY = Fn10580(m, Z, aP, 2)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto bq
	}
	bP = eY
	goto bo
bp:
	bR = bP
	goto j
T:
	fc = *(*int32)(unsafe.Add(a, uint32(f)))
	D = fc
	goto U
V:
	switch D {
	case 0:
		goto e
	default:
		goto aa
	case 2:
	}
	goto W
X:
	aa = 0
	ff = m.G1
	if ff == 2 {
		goto br
	}
	ab = 25279792
	aR = aa
	bS = aa
bs:
	fn = m.G1
	if fn == 2 {
		goto bt
	}
	K = aa
bu:
	fu = m.G1
	if fu == 0 {
		goto bv
	}
	bU = aa
	aS = bS
bw:
	fx = m.G1
	if fx == 0 {
		goto bx
	}
	L = aR
by:
	fz = m.G1
	bV = 0
	if base.B2i32(fz == bV)|base.B2i32(K == bV) != 0 {
		goto bz
	}
	bX = ab
bA:
	fC = m.G1
	if fC == 0 {
		goto bB
	}
	ac = bX
	N = L
bC:
	fD = m.G1
	if fD == 0 {
		goto bD
	}
bE:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(K == 1) != 0 {
		goto bF
	}
	ad = N
bG:
	fH = m.G1
	if fH == 0 {
		goto bH
	}
	ae = ac
bI:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(K == 2) != 0 {
		goto bJ
	}
	aT = ae
bK:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(K == 3) != 0 {
		goto bL
	}
bM:
	fO = m.G1
	if fO == 0 {
		goto bN
	}
bO:
	fY = m.G1
	if fY == 1 {
		p = D
		q = I
		r = J
		s = f
		t = o
		u = j
		v = k
		w = l
		x = 5
		goto a
	}
	goto Y
br:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 12
	fj = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	fl = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	ab = fk
	aR = fl
	bS = fm
	goto bs
c:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = ah
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = af
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aS
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 12
	goto bO
bt:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	K = ft
	goto bu
bv:
	fv = m.G0
	bT = fv - 16
	m.G0 = bT
	m.StepsLeft = b - 1
	fw = Fn10104(m)
	a = m.M
	b = m.StepsLeft
	bU = fw
	aS = bT
	goto bw
bx:
	if bU != 0 {
		ac = ab
		N = aR
		goto bC
	}
	fy = *(*int32)(unsafe.Add(a, _consts[14]))
	L = fy
	goto by
bz:
	bW = 1
	m.StepsLeft = b - 1
	fA = Fn12575(m, 25398073, 34, bW, L)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == bW {
		af = ab
		ag = L
		ah = 0
		goto c
	}
	bX = fA
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn11370(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = N
	goto bE
bF:
	m.StepsLeft = b - 1
	fF = Fn9304(m, ac, N)
	a = m.M
	b = m.StepsLeft
	bY = 1
	fG = m.G1
	if fG == bY {
		af = ac
		ag = N
		ah = bY
		goto c
	}
	ad = fF
	goto bG
bH:
	fI = *(*int32)(unsafe.Add(a, _consts[15]))
	ae = fI
	goto bI
bJ:
	m.StepsLeft = b - 1
	fK = Fn4983(m, ae, ad)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		af = ae
		ag = ad
		ah = 2
		goto c
	}
	aT = fK
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5176(m, aT)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		af = aT
		ag = ad
		ah = 3
		goto c
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	f1 = *(*int32)(unsafe.Add(a, _consts[16]))
	ai = f1
	goto ac
ad:
	bZ = 2
	f3 = m.G1
	if f3 == bZ {
		goto bP
	}
	aj = D
	aW = ai
	ak = bZ
bQ:
	gb = m.G1
	if gb == 2 {
		goto bR
	}
	aX = 0
bS:
	gi = m.G1
	b0 = 0
	if base.B2i32(gi == b0)|base.B2i32(aX == b0) != 0 {
		goto bT
	}
bU:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(aX == 1) != 0 {
		goto bV
	}
bW:
	gn = m.G1
	if gn == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gy = m.G1
	if gy == 1 {
		p = D
		q = ai
		r = J
		s = f
		t = o
		u = j
		v = k
		w = l
		x = 6
		goto a
	}
	b4 = b3
	goto ae
bP:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 12
	f7 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	f9 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aj = f8
	aW = f9
	ak = ga
	goto bQ
l:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = b2
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aj
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = ak
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 12
	b3 = 0
	goto k
bR:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	aX = gh
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn10596(m, aj)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		b2 = 0
		goto l
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	gl = Fn10600(m, aj, aW, ak)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	gm = m.G1
	if gm == b1 {
		b2 = b1
		goto l
	}
	goto bW
bX:
	b3 = ak
	goto k
af:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	b6 = 0
	O = o + 12
	P = int32(uint32(b5)>>15) & 127
	al = b5 & 8192
	goto ag
ai:
	if al == 0 {
		goto bY
	}
	if uint32(g) < uint32(P) {
		goto bZ
	}
b0:
	aZ = P
m:
	Q = base.B2i32(g == aZ)
	goto aj
bY:
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if am <= g {
		aZ = am
		goto m
	}
	gB = *(*int32)(unsafe.Add(a, uint32(o)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(E+gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(f)))
	if gC == gD {
		aZ = am
		goto m
	}
	a6 = g
	a7 = am
	goto g
bZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(E+O)))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	gE = base.B2i32(b8 != b9)
	if b8 != b9 {
		a6 = g
		a7 = gE
		goto g
	}
	goto b0
ak:
	ca = gF
	goto al
am:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(e == 7) != 0 {
		goto b1
	}
	cb = g
b2:
	gJ = m.G1
	if gJ == 0 {
		goto b3
	}
	a0 = cb
	goto an
b1:
	m.StepsLeft = b - 1
	gH = Fn3975(m, o, g)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		p = g
		q = Q
		r = E
		s = f
		t = o
		u = O
		v = P
		w = al
		x = 7
		goto a
	}
	cb = gH
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	goto e
ao:
	an = 0
	gL = m.G1
	if gL == 2 {
		goto b4
	}
	ao = 25177791
	a2 = an
	cc = an
b5:
	gT = m.G1
	if gT == 2 {
		goto b6
	}
	R = an
b7:
	g0 = m.G1
	if g0 == 0 {
		goto b8
	}
	ce = an
	a3 = cc
b9:
	g3 = m.G1
	if g3 == 0 {
		goto ca
	}
	S = a2
cb:
	g5 = m.G1
	cf = 0
	if base.B2i32(g5 == cf)|base.B2i32(R == cf) != 0 {
		goto cc
	}
	ch = ao
cd:
	g8 = m.G1
	if g8 == 0 {
		goto ce
	}
	ap = ch
	T = S
cf:
	g9 = m.G1
	if g9 == 0 {
		goto cg
	}
ch:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(R == 1) != 0 {
		goto ci
	}
	aq = T
cj:
	hd = m.G1
	if hd == 0 {
		goto ck
	}
	ar = ap
cl:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(R == 2) != 0 {
		goto cm
	}
	a4 = ar
cn:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(R == 3) != 0 {
		goto co
	}
cp:
	hk = m.G1
	if hk == 0 {
		goto cq
	}
cr:
	hu = m.G1
	if hu == 1 {
		p = a0
		q = Q
		r = E
		s = f
		t = o
		u = O
		v = P
		w = al
		x = 8
		goto a
	}
	goto ap
b4:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 12
	gP = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	gR = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	ao = gQ
	a2 = gR
	cc = gS
	goto b5
d:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = au
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = as
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a3
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 12
	goto cr
b6:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	R = gZ
	goto b7
b8:
	g1 = m.G0
	cd = g1 - 16
	m.G0 = cd
	m.StepsLeft = b - 1
	g2 = Fn10104(m)
	a = m.M
	b = m.StepsLeft
	ce = g2
	a3 = cd
	goto b9
ca:
	if ce != 0 {
		ap = ao
		T = a2
		goto cf
	}
	g4 = *(*int32)(unsafe.Add(a, _consts[14]))
	S = g4
	goto cb
cc:
	cg = 1
	m.StepsLeft = b - 1
	g6 = Fn12575(m, 25398073, 34, cg, S)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == cg {
		as = ao
		at = S
		au = 0
		goto d
	}
	ch = g6
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn11370(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = T
	goto ch
ci:
	m.StepsLeft = b - 1
	hb = Fn9304(m, ap, T)
	a = m.M
	b = m.StepsLeft
	ci = 1
	hc = m.G1
	if hc == ci {
		as = ap
		at = T
		au = ci
		goto d
	}
	aq = hb
	goto cj
ck:
	he = *(*int32)(unsafe.Add(a, _consts[15]))
	ar = he
	goto cl
cm:
	m.StepsLeft = b - 1
	hg = Fn4983(m, ar, aq)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		as = ar
		at = aq
		au = 2
		goto d
	}
	a4 = hg
	goto cn
co:
	m.StepsLeft = b - 1
	Fn5176(m, a4)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		as = a4
		at = aq
		au = 3
		goto d
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	g = a6 + 1
	b7 = a7
	E = E + 4
	goto ah
as:
	m.G0 = z + 16
	goto at
}
func Fn2097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, bG, bH, bI, bJ, bK, r, bL, bM, bN, bO, bP, bQ, bR, c, ay int32
	var n, o, aY, z, aZ, bS, bT, bU, bV, bW, bX, bY, e, bZ, a0, V int32
	var x, A, s, b0, b1, a1, a2, az, B, y, b2, W, aA, aB, b3, a3 int32
	var b4, b5, a4, b6, a5, b7, X, b8, d, Y, b9, ca, cb, a6, cc, a7 int32
	var p, cd, Z, C, ce, aa, cf, cg, ch, ci, cj, aC, ck, cl, cm, D int32
	var a8, a9, cn, co, cp, cq, cr, cs, ct, E, cu, cv, ba, bb, t, bc int32
	var F, cw, cx, cy, bd, cz, cA, aD, cB, ab, cC, G, cD, cE, be, cF int32
	var ac, cG, bf, cH, ad, cI, cJ, cK, aE, cL, aF, cM, cN, cO, ae, af int32
	var ag, cP, cQ, cR, cS, cT, cU, aG, cV, cW, cX, bg, cY, H, cZ, ah int32
	var c0, ai, c1, aj, c2, c3, c4, c5, c6, aH, c7, c8, c9, I, bh, bi int32
	var da, db, dc, dd, de, df, dg, J, dh, di, bj, bk, u, bl, K, dj int32
	var dk, dl, bm, dm, dn, aI, do, ak, dp, L, dq, dr, bn, ds, al, dt int32
	var bo, du, am, dv, dw, dx, aJ, dy, aK, dz, dA, dB, an, ao, ap, dC int32
	var dD, dE, dF, dG, dH, aL, dI, dJ, dK, bp, dL, bq, aM, v, dM, dN int32
	var dO, dP, dQ, dR, aq, dS, dT, dU, dV, ar, aN, aO, aP, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, br, d4, d5, bs, d6, d7, d8, d9, ea, eb, ec int32
	var as, ed, ee, ef, bt, eg, q, eh, at, ei, ej, au, ek, el, em, av int32
	var en, eo, ep, eq, N, er, es, O, et, eu, ev, ew, ex, ey, ez, eA int32
	var aQ, eB, eC, eD, eE, eF, eG, eH, eI, bu, bv, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, bw, eR, eS, eT, eU, eV, eW, eX, eY, eZ, bx, by, e0 int32
	var e1, P, Q, R, S, T, e2, e3, e4, aR, aS, aT, aU, aV, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, aw, fd, fe, ff, fg, fh, fi, fj, aW, fk int32
	var bz, fl, fm, ax, fn, fo, bA, fp, bB, fq, bC, bD, fr, fs, ft, fu int32
	var fv, bE, fw, fx, fy, fz, fA, bF, fB, aX, fC, fD, fE, f, g, h int32
	var i, j, k, l, fF, fG, fH, fI, fJ, fK, w, fL, fM, fN int32
	_ = eJ
	U = 0
	bG = m.G1
	if bG == 2 {
		goto m
	}
	c = l0
	ay = l1
	n = l2
	o = l3
	aY = U
	z = U
	aZ = U
n:
	bS = m.G1
	if bS == 2 {
		goto o
	}
	e = U
p:
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	x = ay
	A = aY
	s = aZ
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	az = x
	B = A
	y = z
t:
	b2 = m.G1
	if b2 == 0 {
		goto u
	}
	aB = az
v:
	b3 = m.G1
	a3 = 0
	if base.B2i32(b3 == a3)|base.B2i32(e == a3) != 0 {
		goto w
	}
x:
	b5 = m.G1
	if b5 == 0 {
		goto y
	}
	a4 = aB
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	d = a4
	Y = B
B:
	b9 = m.G1
	if b9|Y != 0 {
		goto C
	}
	p = n >> 1
D:
	cd = m.G1
	if cd == 0 {
		goto E
	}
	Z = Y
	C = y
F:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	H = Z
H:
	cZ = m.G1
	if cZ != 0 {
		goto I
	}
	ah = base.B2i32(o == 2)
J:
	c0 = m.G1
	if c0 == 0 {
		goto K
	}
	ai = ah
L:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	bq = C
N:
	aM = ai
	v = bq
O:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	q = aM
Q:
	eh = m.G1
	if eh != 0 {
		goto R
	}
	at = base.B2i32(q == 0)
S:
	ei = m.G1
	if ei == 0 {
		goto T
	}
	au = at
U:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	av = au
W:
	en = m.G1
	if en == 0 {
		goto X
	}
Y:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	N = v
aa:
	er = m.G1
	if er == 0 {
		goto ab
	}
	O = av
ac:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	eX = m.G1
	if eX == 0 {
		goto af
	}
ag:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
ai:
	bx = O
	by = N
aj:
	e0 = m.G1
	if e0 == 0 {
		goto ak
	}
	P = d
	Q = p
	R = q
	S = bx
	T = by
d:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
am:
	e4 = m.G1
	if e4 == 0 {
		goto an
	}
	aR = P
	aS = Q
	aT = R
	aU = S
	aV = T
ao:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(e == 10) != 0 {
		goto ap
	}
	aX = c
aq:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 11) != 0 {
		goto ar
	}
as:
	fE = m.G1
	if fE == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 28
	bK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bL
	ay = bR
	n = bM
	o = bN
	aY = bO
	z = bQ
	aZ = bP
	goto n
a:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = l
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = k
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 28
	m.StepsLeft = b
	return 0
o:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	e = bY
	goto p
q:
	a0 = m.G0
	V = a0 - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ay
	x = base.B2i32(c == 0)
	A = a0
	s = V
	goto r
s:
	if x != 0 {
		P = x
		Q = n
		R = o
		S = A
		T = z
		goto d
	}
	if c&3 != 0 {
		P = x
		Q = n
		R = o
		S = A
		T = z
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1&31 != 12 {
		P = x
		Q = n
		R = o
		S = A
		T = z
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = a1 & -2
	az = a2
	B = a2
	y = a1
	goto t
u:
	W = az
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 27705492 {
		a4 = W
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(W)+52))
	if aA != 0 {
		W = aA
		goto au
	}
	aB = aA
	goto v
w:
	m.StepsLeft = b - 1
	Fn5019(m, B, 27705492)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		f = c
		g = aB
		h = n
		i = o
		j = B
		k = y
		l = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a5 = c + 20
	if y&1 == 0 {
		goto av
	}
	X = a5
aw:
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b8 != 0 {
		aR = X
		aS = n
		aT = o
		aU = B
		aV = y
		goto ao
	}
	d = X
	Y = base.B2i32(n&1 == 0)
	goto B
av:
	b7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	X = b7
	goto aw
C:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 1) != 0 {
		goto ax
	}
	a7 = n
ay:
	p = a7
	goto D
ax:
	m.StepsLeft = b - 1
	cb = Fn7346(m, n)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cc = m.G1
	if cc == a6 {
		f = c
		g = d
		h = n
		i = o
		j = Y
		k = y
		l = a6
		goto a
	}
	a7 = cb
	goto ay
E:
	Z = s + 12
	C = 0
	goto F
G:
	aa = 0
	cf = m.G1
	if cf == 2 {
		goto az
	}
	D = Z
	a8 = aa
	a9 = aa
aA:
	cn = m.G1
	if cn == 2 {
		goto aB
	}
	E = aa
aC:
	cu = m.G1
	if cu == 0 {
		goto aD
	}
	t = a8
	bc = aa
	F = a9
aE:
	cw = m.G1
	if cw == 0 {
		goto aF
	}
aG:
	cy = m.G1
	bd = 0
	if base.B2i32(cy == bd)|base.B2i32(E == bd) != 0 {
		goto aH
	}
	aD = t
aI:
	cB = m.G1
	if cB == 0 {
		goto aJ
	}
aK:
	ab = aD
aL:
	cC = m.G1
	if cC != 0 {
		goto aM
	}
	G = F + 12
aN:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(E == 1) != 0 {
		goto aO
	}
	ac = ab
aP:
	cG = m.G1
	if cG == 0 {
		goto aQ
	}
	ad = ac
aR:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(E == 2) != 0 {
		goto aS
	}
aT:
	cK = m.G1
	if cK == 0 {
		goto aU
	}
	aE = ad
aV:
	cL = m.G1
	if cL == 0 {
		goto aW
	}
	aF = aE
aX:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(E == 3) != 0 {
		goto aY
	}
aZ:
	cO = m.G1
	if cO == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cY = m.G1
	if cY == 1 {
		f = c
		g = d
		h = p
		i = o
		j = Z
		k = C
		l = 2
		goto a
	}
	H = bg
	goto H
az:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 12
	cj = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aC)))
	cl = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	D = ck
	a8 = cl
	a9 = cm
	goto aA
b:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ag
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = ae
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = F
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
	bg = 0
	goto e
aB:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	E = ct
	goto aC
aD:
	cv = m.G0
	ba = cv - 16
	m.G0 = ba
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	t = bb
	bc = base.B2i32(bb == 0)
	F = ba
	goto aE
aF:
	if bc != 0 {
		goto f
	}
	if t&3 != 0 {
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if cx&31 == 5 {
		ab = t
		goto aL
	}
f:
	goto aG
aH:
	m.StepsLeft = b - 1
	cz = Fn7561(m, t, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		ae = D
		af = t
		ag = 0
		goto b
	}
	aD = cz
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(D))) = aD
	goto aK
aM:
	G = D
	goto aN
aO:
	m.StepsLeft = b - 1
	cE = Fn9516(m, ab, G)
	a = m.M
	b = m.StepsLeft
	be = 1
	cF = m.G1
	if cF == be {
		ae = G
		af = ab
		ag = be
		goto b
	}
	ac = cE
	goto aP
aQ:
	if ac != 0 {
		aE = ac
		goto aV
	}
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cH != 0 {
		aF = bf
		goto aX
	}
	ad = bf
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4979(m, ad, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		ae = G
		af = ad
		ag = 2
		goto b
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	m.G0 = F + 16
	bg = aE
	goto e
aY:
	m.StepsLeft = b - 1
	Fn4979(m, aF, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		ae = G
		af = aF
		ag = 3
		goto b
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ah = o
	goto J
K:
	if ah != 0 {
		aM = ah
		v = C
		goto O
	}
	ai = s + 8
	goto L
M:
	aj = 0
	c2 = m.G1
	if c2 == 2 {
		goto a1
	}
	I = ai
	bh = aj
	bi = aj
a2:
	da = m.G1
	if da == 2 {
		goto a3
	}
	J = aj
a4:
	dh = m.G1
	if dh == 0 {
		goto a5
	}
	u = bh
	bl = aj
	K = bi
a6:
	dj = m.G1
	if dj == 0 {
		goto a7
	}
a8:
	dl = m.G1
	bm = 0
	if base.B2i32(dl == bm)|base.B2i32(J == bm) != 0 {
		goto a9
	}
	aI = u
ba:
	do = m.G1
	if do == 0 {
		goto bb
	}
bc:
	ak = aI
bd:
	dp = m.G1
	if dp != 0 {
		goto be
	}
	L = K + 12
bf:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(J == 1) != 0 {
		goto bg
	}
	al = ak
bh:
	dt = m.G1
	if dt == 0 {
		goto bi
	}
	am = al
bj:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(J == 2) != 0 {
		goto bk
	}
bl:
	dx = m.G1
	if dx == 0 {
		goto bm
	}
	aJ = am
bn:
	dy = m.G1
	if dy == 0 {
		goto bo
	}
	aK = aJ
bp:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(J == 3) != 0 {
		goto bq
	}
br:
	dB = m.G1
	if dB == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dL = m.G1
	if dL == 1 {
		f = c
		g = d
		h = p
		i = ai
		j = H
		k = C
		l = 3
		goto a
	}
	bq = bp
	goto N
a1:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 12
	c6 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	I = c7
	bh = c8
	bi = c9
	goto a2
c:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = ap
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = an
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = K
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	bp = 0
	goto g
a3:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	J = dg
	goto a4
a5:
	di = m.G0
	bj = di - 16
	m.G0 = bj
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	u = bk
	bl = base.B2i32(bk == 0)
	K = bj
	goto a6
a7:
	if bl != 0 {
		goto h
	}
	if u&3 != 0 {
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if dk&31 == 5 {
		ak = u
		goto bd
	}
h:
	goto a8
a9:
	m.StepsLeft = b - 1
	dm = Fn7561(m, u, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		an = I
		ao = u
		ap = 0
		goto c
	}
	aI = dm
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(I))) = aI
	goto bc
be:
	L = I
	goto bf
bg:
	m.StepsLeft = b - 1
	dr = Fn9516(m, ak, L)
	a = m.M
	b = m.StepsLeft
	bn = 1
	ds = m.G1
	if ds == bn {
		an = L
		ao = ak
		ap = bn
		goto c
	}
	al = dr
	goto bh
bi:
	if al != 0 {
		aJ = al
		goto bn
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	du = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if du != 0 {
		aK = bo
		goto bp
	}
	am = bo
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn4979(m, am, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		an = L
		ao = am
		ap = 2
		goto c
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	m.G0 = K + 16
	bp = aJ
	goto g
bq:
	m.StepsLeft = b - 1
	Fn4979(m, aK, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		an = L
		ao = aK
		ap = 3
		goto c
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dN = m.G1
	if dN == 2 {
		goto bt
	}
	ar = H
	aN = d
	aO = p
	aP = v
bu:
	dW = m.G1
	dX = m.G1
	if dX == 2 {
		goto bv
	}
	br = 0
bw:
	if base.B2i32(dW == 0)|base.B2i32(br == 0) != 0 {
		goto bx
	}
	bs = ar
by:
	d6 = m.G1
	if d6 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eg = m.G1
	if eg == 1 {
		f = c
		g = d
		h = p
		i = aM
		j = H
		k = v
		l = 4
		goto a
	}
	q = bt
	goto Q
bt:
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
	ar = dS
	aN = dT
	aO = dU
	aP = dV
	goto bu
bA:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aP
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	bt = 0
	goto i
bv:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	br = d3
	goto bw
bx:
	m.StepsLeft = b - 1
	d4 = Fn2494(m, ar, aN, aO, aP)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto bA
	}
	bs = d4
	goto by
bz:
	bt = bs
	goto i
R:
	at = H
	goto S
T:
	if at != 0 {
		bx = at
		by = v
		goto aj
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	au = ej
	goto U
V:
	m.StepsLeft = b - 1
	el = Fn2265(m, au)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		f = c
		g = d
		h = p
		i = q
		j = au
		k = v
		l = 5
		goto a
	}
	av = el
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	goto Y
Z:
	m.StepsLeft = b - 1
	ep = Fn2215(m, 25208518, s)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		f = c
		g = d
		h = p
		i = q
		j = av
		k = v
		l = 6
		goto a
	}
	N = ep
	goto aa
ab:
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	O = es
	goto ac
ad:
	eu = m.G1
	if eu == 2 {
		goto bB
	}
	aQ = O
bC:
	eB = m.G1
	eC = m.G1
	if eC == 2 {
		goto bD
	}
	bu = 0
bE:
	if base.B2i32(eB == 0)|base.B2i32(bu == 0) != 0 {
		goto bF
	}
bG:
	eL = m.G1
	if eL == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eW = m.G1
	if eW == 1 {
		f = c
		g = d
		h = p
		i = q
		j = O
		k = N
		l = 7
		goto a
	}
	goto ae
bB:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aQ = eA
	goto bC
bH:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	bw = 4
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + bw
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = aQ
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + bw
	goto j
bD:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bu = eI
	goto bE
bF:
	bv = 1
	m.StepsLeft = b - 1
	eJ = Fn2474(m, aQ, bv)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bv {
		goto bH
	}
	goto bG
af:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2062(m, 0, q, N)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		f = c
		g = d
		h = p
		i = q
		j = O
		k = N
		l = 8
		goto a
	}
	goto ai
ak:
	if p&1 != 0 {
		goto bI
	}
bJ:
	m.G0 = s + 16
	m.StepsLeft = b
	return c
bI:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e1 | 1
	goto bJ
al:
	m.StepsLeft = b - 1
	Fn5020(m, c, 25263425)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		f = c
		g = P
		h = Q
		i = R
		j = S
		k = T
		l = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	e6 = m.G1
	if e6 == 2 {
		goto bK
	}
	aw = 25228797
bL:
	fd = m.G1
	if fd == 2 {
		goto bM
	}
	aW = 0
bN:
	fk = m.G1
	bz = 0
	if base.B2i32(fk == bz)|base.B2i32(aW == bz) != 0 {
		goto bO
	}
	ax = aw
bP:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(aW == 1) != 0 {
		goto bQ
	}
	bB = ax
bR:
	fq = m.G1
	if fq == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fB = m.G1
	if fB == 1 {
		f = c
		g = aR
		h = aS
		i = aT
		j = aU
		k = aV
		l = 10
		goto a
	}
	aX = bF
	goto aq
bK:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aw = fc
	goto bL
l:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = bD
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + bE
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = bC
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + bE
	bF = 0
	goto k
bM:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	aW = fj
	goto bN
bO:
	m.StepsLeft = b - 1
	fl = Fn9438(m, aw)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bC = aw
		bD = 0
		goto l
	}
	ax = fl
	goto bP
bQ:
	m.StepsLeft = b - 1
	fo = Fn10504(m, ax)
	a = m.M
	b = m.StepsLeft
	bA = 1
	fp = m.G1
	if fp == bA {
		bC = ax
		bD = bA
		goto l
	}
	bB = fo
	goto bR
bS:
	bF = bB
	goto k
ar:
	m.StepsLeft = b - 1
	Fn4979(m, aX, 25236039, 0)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		f = aX
		g = aR
		h = aS
		i = aT
		j = aU
		k = aV
		l = 11
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, b9, ca, cb, cc, cd, s, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var c, at, d, a6, E, F, a7, q, au, cn, co, cp, cq, cr, cs, ct int32
	var e, cu, a8, av, C, G, T, cv, cw, a9, ba, aw, U, D, cx, H int32
	var bb, ax, ay, az, cy, bc, cz, cA, bd, V, cB, be, cC, W, bf, bg int32
	var f, aA, cD, bh, cE, cF, cG, cH, cI, cJ, cK, bi, cL, cM, cN, cO int32
	var cP, cQ, cR, bj, cS, cT, X, cU, bk, bl, cV, cW, bm, cX, cY, cZ int32
	var c0, c1, c2, bn, c3, c4, c5, c6, c7, bo, bp, c8, g, c9, da, z int32
	var Y, db, aB, dc, dd, de, df, dg, aC, dh, di, dj, Z, bq, br, dk int32
	var dl, dm, dn, do, dp, dq, bs, dr, bt, aa, A, ds, bu, aD, aE, aF int32
	var dt, bv, du, dv, ab, dw, dx, bw, bx, by, dy, bz, dz, bA, dA, dB int32
	var dC, dD, dE, dF, aG, dG, dH, dI, bB, dJ, r, dK, aH, dL, dM, dN int32
	var dO, dP, aI, dQ, dR, dS, ac, bC, bD, dT, dU, dV, dW, dX, dY, dZ int32
	var bE, d0, d1, bF, aJ, bG, d2, d3, bH, ad, ae, af, d4, bI, d5, d6 int32
	var I, d7, bJ, d8, aK, d9, ea, eb, ec, ed, ee, aL, ef, eg, eh, bK int32
	var ei, t, ej, ek, bL, el, em, en, bM, ag, eo, ah, ep, eq, er, es int32
	var et, u, eu, ev, ew, ex, ey, ez, eA, eB, eC, J, aM, aN, aO, aP int32
	var aQ, aR, ai, bN, eD, aj, eE, eF, eG, eH, eI, eJ, eK, aS, eL, bO int32
	var ak, eM, eN, al, eO, eP, eQ, eR, bP, eS, bQ, bR, eT, bS, bT, eU int32
	var eV, eW, eX, eY, eZ, v, e0, e1, e2, bU, e3, K, e4, e5, B, e6 int32
	var e7, e8, aT, e9, fa, fb, fc, fd, am, fe, ff, fg, fh, an, L, bV int32
	var bW, fi, fj, fk, fl, fm, fn, fo, aU, fp, fq, fr, aV, aW, fs, bX int32
	var ft, fu, ao, fv, fw, fx, bY, fy, bZ, fz, b0, b1, fA, fB, fC, fD int32
	var fE, fF, ap, fG, fH, fI, aX, fJ, w, fK, fL, fM, fN, aq, fO, fP int32
	var fQ, fR, N, O, P, Q, R, S, fS, fT, fU, aY, aZ, a0, a1, a2 int32
	var a3, fV, fW, fX, fY, fZ, f0, f1, f2, ar, f3, f4, f5, f6, f7, f8 int32
	var f9, a4, ga, b2, gb, gc, as, gd, ge, b3, gf, b4, gg, b5, b6, gh int32
	var gi, gj, gk, gl, b7, gm, gn, gp, gq, gr, b8, gs, a5, gt, gu, gv int32
	var h, i, j, k, l, n, o, p, gw, gx, gy, gz, gA, gB, x, gC int32
	var gD, gE int32
	_ = fL
	y = 0
	b9 = m.G1
	if b9 == 2 {
		goto o
	}
	c = l0
	at = l1
	d = l2
	a6 = y
	E = y
	F = y
	a7 = y
	q = y
	au = y
p:
	cn = m.G1
	if cn == 2 {
		goto q
	}
	e = y
r:
	cu = m.G1
	if cu == 0 {
		goto s
	}
	C = at
	G = a6
	T = a7
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
	aw = C
	U = G
	D = E
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	ay = aw
	az = F
x:
	cy = m.G1
	bc = 0
	if base.B2i32(cy == bc)|base.B2i32(e == bc) != 0 {
		goto y
	}
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	bd = ay
	V = az
B:
	cB = m.G1
	if cB == 0 {
		goto C
	}
	f = bd
	aA = U
D:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
	g = D
F:
	c9 = m.G1
	if c9 == 0 {
		goto G
	}
	z = aA
	Y = V
H:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	r = Y
J:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	t = q
L:
	ej = m.G1
	ek = m.G1
	if ek != 0 {
		goto M
	}
	bL = base.B2i32(d&1 == 0)
N:
	if ej|bL != 0 {
		goto O
	}
	ag = d >> 1
P:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
	K = ag
R:
	e4 = m.G1
	if e4 == 0 {
		goto S
	}
	B = z
T:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
	w = K
X:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 8) != 0 {
		goto Y
	}
Z:
	fN = m.G1
	if fN == 0 {
		goto aa
	}
	aq = f
ab:
	fO = m.G1
	if fO == 0 {
		goto ac
	}
ad:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
b:
	fR = m.G1
	if fR == 0 {
		goto af
	}
	N = aq
	O = w
	P = B
	Q = g
	R = r
	S = t
c:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 10) != 0 {
		goto ag
	}
ah:
	fU = m.G1
	if fU == 0 {
		goto ai
	}
	aY = N
	aZ = O
	a0 = P
	a1 = Q
	a2 = R
	a3 = S
aj:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 11) != 0 {
		goto ak
	}
	a5 = c
al:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(e == 12) != 0 {
		goto am
	}
an:
	gv = m.G1
	if gv == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 36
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
	cm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = ce
	at = cm
	d = cf
	a6 = cg
	E = ch
	F = ci
	a7 = cj
	q = ck
	au = cl
	goto p
a:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = p
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = au
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 36
	m.StepsLeft = b
	return 0
q:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	e = ct
	goto r
s:
	a8 = m.G0
	av = a8 - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = at
	C = base.B2i32(c == 0)
	G = a8
	T = av
	goto t
u:
	if C != 0 {
		N = C
		O = d
		P = G
		Q = E
		R = F
		S = q
		goto c
	}
	if c&3 != 0 {
		N = C
		O = d
		P = G
		Q = E
		R = F
		S = q
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if cw&31 != 12 {
		N = C
		O = d
		P = G
		Q = E
		R = F
		S = q
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ba = a9 & -2
	aw = ba
	U = ba
	D = a9
	goto v
w:
	H = aw
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = base.B2i32(H == 27705492)
	if H == 27705492 {
		bd = H
		V = bb
		goto B
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if ax != 0 {
		H = ax
		goto ap
	}
	ay = ax
	az = bb
	goto x
y:
	m.StepsLeft = b - 1
	Fn5019(m, U, 27705492)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		h = c
		i = ay
		j = d
		k = U
		l = D
		n = az
		o = q
		p = 0
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	be = c + 20
	if D&1 == 0 {
		goto aq
	}
	W = be
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	bg = base.B2i32(bf == 0)
	if bf == 0 {
		aY = W
		aZ = d
		a0 = bg
		a1 = D
		a2 = V
		a3 = q
		goto aj
	}
	f = W
	aA = bg
	goto D
aq:
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	W = cC
	goto ar
E:
	bh = 0
	cE = m.G1
	if cE == 2 {
		goto as
	}
	bi = bh
at:
	cL = m.G1
	if cL == 2 {
		goto au
	}
	bj = bh
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	X = bi
ax:
	cU = m.G1
	bk = 0
	if base.B2i32(cU == bk)|base.B2i32(bj == bk) != 0 {
		goto ay
	}
	bm = X
az:
	cX = m.G1
	if cX == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = 1
	c8 = m.G1
	if c8 == bp {
		h = c
		i = f
		j = d
		k = aA
		l = D
		n = V
		o = q
		p = bp
		goto a
	}
	g = bo
	goto F
as:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bi = cK
	goto at
aB:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bl
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + bn
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = X
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + bn
	bo = 0
	goto e
au:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	bj = cR
	goto av
aw:
	cT = *(*int32)(unsafe.Add(a, _consts[17]))
	X = cT
	goto ax
ay:
	bl = 0
	m.StepsLeft = b - 1
	cV = Fn7992(m, X, bl)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aB
	}
	bm = cV
	goto az
aA:
	bo = bm
	goto e
G:
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	z = da
	Y = T + 12
	goto H
I:
	aB = 0
	dc = m.G1
	if dc == 2 {
		goto aC
	}
	Z = Y
	bq = aB
	br = aB
aD:
	dk = m.G1
	if dk == 2 {
		goto aE
	}
	bs = aB
aF:
	dr = m.G1
	if dr == 0 {
		goto aG
	}
	aa = bq
	A = br
aH:
	ds = m.G1
	if ds == 0 {
		goto aI
	}
	aF = aa
aJ:
	dt = m.G1
	bv = 0
	if base.B2i32(dt == bv)|base.B2i32(bs == bv) != 0 {
		goto aK
	}
	ab = A
aL:
	dw = m.G1
	if dw == 0 {
		goto aM
	}
	bw = aF
aN:
	bx = bw
	by = ab
aO:
	dy = m.G1
	if dy == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dJ = m.G1
	if dJ == 1 {
		h = c
		i = f
		j = d
		k = z
		l = g
		n = Y
		o = q
		p = 2
		goto a
	}
	r = bB
	goto J
aC:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aC)))
	di = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Z = dh
	bq = dj
	br = di
	goto aD
aQ:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = Z
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	bB = 0
	goto f
aE:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bs = dq
	goto aF
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = base.B2i32(bt == 0)
	A = bt
	goto aH
aI:
	if aa != 0 {
		aE = aa
		goto g
	}
	bu = A & 3
	if bu != 0 {
		aE = bu
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD&31 == 5 {
		bx = aD
		by = A
		goto aO
	}
	aE = aD
g:
	aF = aE
	goto aJ
aK:
	m.StepsLeft = b - 1
	du = Fn7561(m, A, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aQ
	}
	ab = du
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab
	dx = *(*int32)(unsafe.Add(a, uint32(ab)))
	bw = dx
	goto aN
aP:
	bz = by + 16
	if bx&8192 != 0 {
		goto aR
	}
	bA = bz
aS:
	bB = bA
	goto f
aR:
	dz = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = dz
	goto aS
K:
	aH = 0
	dL = m.G1
	if dL == 2 {
		goto aT
	}
	ac = g
	bC = aH
	bD = aH
aU:
	dT = m.G1
	if dT == 2 {
		goto aV
	}
	bE = aH
aW:
	d0 = m.G1
	if d0 == 0 {
		goto aX
	}
	ad = ac
	ae = bC
	af = bD
aY:
	d4 = m.G1
	bI = 0
	if base.B2i32(d4 == bI)|base.B2i32(bE == bI) != 0 {
		goto aZ
	}
	I = ad
a0:
	d7 = m.G1
	if d7 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ei = m.G1
	if ei == 1 {
		h = c
		i = f
		j = d
		k = z
		l = g
		n = r
		o = q
		p = 3
		goto a
	}
	t = bK
	goto L
aT:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	dR = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ac = dQ
	bC = dS
	bD = dR
	goto aU
a2:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ad
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ae
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	bK = 0
	goto h
aV:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bE = dZ
	goto aW
aX:
	d1 = m.G0
	bF = 16
	aJ = d1 - bF
	m.G0 = aJ
	bG = ac + 20
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+bF))))
	if d2&1 == 0 {
		goto a3
	}
	bH = bG
a4:
	ad = aJ + 12
	ae = aJ
	af = bH
	goto aY
a3:
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = d3
	goto a4
aZ:
	m.StepsLeft = b - 1
	d5 = Fn8000(m, af, ad)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto a2
	}
	I = d5
	goto a0
a1:
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if d8&2 != 0 {
		goto a5
	}
	if bJ != -1 {
		aK = I
		goto i
	}
a6:
	aK = I ^ -1
i:
	m.G0 = ae + 16
	bK = aK
	goto h
a5:
	if I != bJ {
		goto a6
	}
	aK = I
	goto i
M:
	bL = au
	goto N
O:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 4) != 0 {
		goto a7
	}
	bM = d
a8:
	ag = bM
	goto P
a7:
	m.StepsLeft = b - 1
	em = Fn7346(m, d)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		h = c
		i = f
		j = d
		k = z
		l = g
		n = r
		o = t
		p = 4
		goto a
	}
	bM = em
	goto a8
Q:
	ah = 0
	ep = m.G1
	if ep == 2 {
		goto a9
	}
	J = z
	aM = r
	aN = t
	aO = ag
	aP = g
	aQ = 1329
	aR = ah
	ai = ah
	bN = ah
ba:
	eD = m.G1
	if eD != 0 {
		goto bb
	}
	aj = 0
bc:
	eE = m.G1
	if eE == 2 {
		goto bd
	}
	aS = ah
be:
	eL = m.G1
	bO = 0
	if base.B2i32(eL == bO)|base.B2i32(aS == bO) != 0 {
		goto bf
	}
	al = ai
bg:
	eO = m.G1
	if eO|al == 0 {
		goto bh
	}
bi:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(aS == 1) != 0 {
		goto bj
	}
	bQ = aj
bk:
	bR = bQ
bl:
	eT = m.G1
	if eT == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e3 = m.G1
	if e3 == 1 {
		h = c
		i = f
		j = ag
		k = z
		l = g
		n = r
		o = t
		p = 5
		goto a
	}
	K = bU
	goto R
a9:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 36
	et = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	ev = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(u)+24))
	eA = *(*int32)(unsafe.Add(a, uint32(u)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(u)+32))
	eC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	J = eu
	aM = eC
	aN = ev
	aO = ew
	aP = ex
	aQ = ey
	aR = ez
	ai = eA
	bN = eB
	goto ba
k:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = bT
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = bS
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = aj
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 36
	bU = 0
	goto j
bb:
	aj = bN
	goto bc
bd:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aS = eK
	goto be
bf:
	ak = 0
	m.StepsLeft = b - 1
	eM = Fn2483(m, J, aM, aN, aO, aP, aQ, aR, ai, ak, ak, ak)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		bS = ai
		bT = ak
		goto k
	}
	al = eM
	goto bg
bh:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+83)))
	if eP == 0 {
		bR = aj
		goto bl
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	eR = Fn2253(m, J, al)
	a = m.M
	b = m.StepsLeft
	bP = 1
	eS = m.G1
	if eS == bP {
		bS = al
		bT = bP
		goto k
	}
	bQ = eR
	goto bk
bm:
	bU = bR
	goto j
S:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)))
	B = e5
	goto T
U:
	m.StepsLeft = b - 1
	Fn2061(m, B, K)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		h = c
		i = f
		j = K
		k = B
		l = g
		n = r
		o = t
		p = 6
		goto a
	}
	goto V
W:
	aT = 0
	e9 = m.G1
	if e9 == 2 {
		goto bn
	}
	an = c
	L = 25194691
	bV = aT
	bW = aT
bo:
	fi = m.G1
	if fi == 2 {
		goto bp
	}
	aU = aT
bq:
	fp = m.G1
	if fp == 0 {
		goto br
	}
	aV = bV
	aW = bW
bs:
	fs = m.G1
	bX = 0
	if base.B2i32(fs == bX)|base.B2i32(aU == bX) != 0 {
		goto bt
	}
	ao = L
bu:
	fv = m.G1
	if fv|ao == 0 {
		goto bv
	}
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(aU == 1) != 0 {
		goto bw
	}
	bZ = an
bx:
	fz = m.G1
	if fz == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fJ = m.G1
	if fJ == 1 {
		h = c
		i = f
		j = K
		k = B
		l = g
		n = r
		o = t
		p = 7
		goto a
	}
	w = aX
	goto X
bn:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 16
	fd = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(am)))
	ff = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(am)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = fe
	L = fh
	bV = ff
	bW = fg
	goto bo
l:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = b1
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aW
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	aX = 0
	goto d
bp:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	aU = fo
	goto bq
br:
	m.StepsLeft = b - 1
	fq = Fn12614(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fr = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	aV = fr
	aW = fq
	goto bs
bt:
	m.StepsLeft = b - 1
	ft = Fn9910(m, L, aW, aV)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		b0 = L
		b1 = 0
		goto l
	}
	ao = ft
	goto bu
bv:
	aX = 2
	goto d
bw:
	m.StepsLeft = b - 1
	fx = Fn10580(m, an, ao, 2)
	a = m.M
	b = m.StepsLeft
	bY = 1
	fy = m.G1
	if fy == bY {
		b0 = ao
		b1 = bY
		goto l
	}
	bZ = fx
	goto bx
by:
	aX = bZ
	goto d
Y:
	m.StepsLeft = b - 1
	fL = Fn3927(m, w, g)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		h = c
		i = f
		j = w
		k = B
		l = g
		n = r
		o = t
		p = 8
		goto a
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	aq = base.B2i32(w == 0)
	goto ab
ac:
	if aq != 0 {
		goto b
	}
	if w&3 != 0 {
		goto b
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5546(m, c, w)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		h = c
		i = aq
		j = w
		k = B
		l = g
		n = r
		o = t
		p = 9
		goto a
	}
	goto b
af:
	m.G0 = T + 16
	m.StepsLeft = b
	return c
ag:
	m.StepsLeft = b - 1
	Fn5020(m, c, 25263425)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		h = c
		i = N
		j = O
		k = P
		l = Q
		n = R
		o = S
		p = 10
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fW = m.G1
	if fW == 2 {
		goto bz
	}
	ar = 25228797
bA:
	f3 = m.G1
	if f3 == 2 {
		goto bB
	}
	a4 = 0
bC:
	ga = m.G1
	b2 = 0
	if base.B2i32(ga == b2)|base.B2i32(a4 == b2) != 0 {
		goto bD
	}
	as = ar
bE:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(a4 == 1) != 0 {
		goto bF
	}
	b4 = as
bG:
	gg = m.G1
	if gg == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gs = m.G1
	if gs == 1 {
		h = c
		i = aY
		j = aZ
		k = a0
		l = a1
		n = a2
		o = a3
		p = 11
		goto a
	}
	a5 = b8
	goto al
bz:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	ar = f2
	goto bA
n:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = b6
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	b7 = 4
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + b7
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = b5
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + b7
	b8 = 0
	goto m
bB:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	a4 = f9
	goto bC
bD:
	m.StepsLeft = b - 1
	gb = Fn9438(m, ar)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		b5 = ar
		b6 = 0
		goto n
	}
	as = gb
	goto bE
bF:
	m.StepsLeft = b - 1
	ge = Fn10504(m, as)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	gf = m.G1
	if gf == b3 {
		b5 = as
		b6 = b3
		goto n
	}
	b4 = ge
	goto bG
bH:
	b8 = b4
	goto m
am:
	m.StepsLeft = b - 1
	Fn4979(m, a5, 25263313, 0)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		h = a5
		i = aY
		j = aZ
		k = a0
		l = a1
		n = a2
		o = a3
		p = 12
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2221(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bp, bq, br, bs, bt, f, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, U, E, aB, aC, aD, aE, y, aF, z, A, bE, bF, bG, bH, bI int32
	var bJ, bK, k, bL, bM, aG, aH, d, aI, l, aJ, i, F, bN, j, bO int32
	var bP, aK, G, bQ, bR, bS, bT, bU, bV, bW, o, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, aL, b5, b6, aM, aj, b7, ak, aN, al, am, b8, aO, b9 int32
	var aP, H, ca, cb, cc, cd, ce, aQ, cf, cg, ch, ci, cj, an, ck, ao int32
	var cl, ap, cm, I, cn, co, cp, cq, cr, cs, ct, p, cu, cv, cw, cx int32
	var cy, cz, cA, cB, aR, cC, cD, aS, aq, cE, ar, aT, as, at, cF, aU int32
	var cG, aV, J, cH, cI, cJ, cK, cL, aW, cM, cN, cO, cP, cQ, au, aX int32
	var cR, av, cS, aY, cT, aZ, cU, a0, cV, a1, cW, cX, a2, B, cY, a3 int32
	var a4, K, c, cZ, c0, V, n, c1, c2, c3, W, c4, a5, c5, c6, X int32
	var c7, a6, c8, c9, Y, da, a7, a8, L, Z, N, db, aa, a9, ba, bb int32
	var dc, bc, O, bd, be, dd, bf, C, P, bg, D, ab, ac, de, Q, df int32
	var dg, dh, bh, di, aw, dj, dk, dl, dm, dn, R, do, dp, dq, dr, ds int32
	var ad, S, ax, ae, bi, dt, du, dv, dw, dx, dy, dz, bj, dA, dB, bk int32
	var e, bl, dC, bm, ay, dD, bn, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, T, dP, dQ, dR, bo, dS, af, dT, dU, dV, ag, az, ah, dW int32
	var dX, dY, aA, dZ, d0, ai, d1, q, r, s, t, u, v, w, x, d2 int32
	var d3, d4, d5, d6, d7, g, d8, d9, ea int32
	var eb int64
	h = 0
	bp = m.G1
	if bp == 2 {
		goto l
	}
	U = l0
	E = l1
	aB = h
	aC = h
	aD = h
	aE = h
	y = h
	aF = h
	z = h
	A = h
m:
	bE = m.G1
	if bE == 2 {
		goto n
	}
	k = h
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	d = aD
	aI = aE
q:
	l = aB
	aJ = aC
	i = aI
	F = aF
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = m.G1
	if bN != 0 {
		goto s
	}
	j = 25222525
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
v:
	bP = m.G1
	aK = 0
	if base.B2i32(bP == aK)|base.B2i32(k == aK) != 0 {
		goto w
	}
	ao = j
x:
	cl = m.G1
	if cl == 0 {
		B = ao
		goto i
	}
	ap = ao
y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	av = ap
A:
	cS = m.G1
	if cS == 0 {
		B = av
		goto i
	}
	aY = av
B:
	cT = m.G1
	if cT == 0 {
		goto C
	}
	aZ = aY
D:
	cU = m.G1
	if cU == 0 {
		goto E
	}
	a0 = aZ
F:
	cV = m.G1
	if cV == 0 {
		goto G
	}
	a1 = a0
H:
	cW = m.G1
	if cW == 0 {
		goto I
	}
	a2 = a1
J:
	B = a2
i:
	cY = m.G1
	if cY == 0 {
		goto K
	}
	a4 = l
L:
	K = a4
	c = B
b:
	cZ = m.G1
	if cZ == 0 {
		goto M
	}
	V = K
	n = F
N:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(k == 2) != 0 {
		goto O
	}
	W = V
P:
	c4 = m.G1
	if c4 == 0 {
		goto Q
	}
	X = W
R:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
	Y = X
T:
	da = m.G1
	if da == 0 {
		goto U
	}
	a8 = Y
V:
	L = a8
	Z = c
	N = n
e:
	db = m.G1
	if db == 0 {
		goto W
	}
	ba = Z
	bb = i
X:
	dc = m.G1
	if dc == 0 {
		goto Y
	}
	bc = L
	O = ba
	bd = bb
	be = N
Z:
	dd = m.G1
	if dd == 0 {
		goto aa
	}
	bf = bd
	C = be
	P = z
ab:
	bg = bc
	D = bf
	ab = y
	ac = A
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de != 0 {
		goto ad
	}
	Q = d + 32
ae:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(k == 4) != 0 {
		goto af
	}
ag:
	dh = m.G1
	if dh == 0 {
		goto ah
	}
ai:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(k == 5) != 0 {
		goto aj
	}
	af = ab
ak:
	dT = m.G1
	if dT == 0 {
		goto al
	}
	ag = Q
	az = D
	ah = ac
am:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(k == 6) != 0 {
		goto an
	}
	aA = af
ao:
	dZ = m.G1
	if dZ == 0 {
		goto ap
	}
aq:
	ai = ag
f:
	d1 = m.G1
	if d1 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 40
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	by = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = bu
	E = bD
	aB = bv
	aC = bw
	aD = bx
	aE = by
	y = bA
	aF = bz
	z = bB
	A = bC
	goto m
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = x
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = w
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 40
	m.StepsLeft = b
	return 0
n:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	k = bK
	goto o
p:
	bM = m.G0
	aG = bM - 176
	m.G0 = aG
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aH)
	d = aG
	aI = aH
	goto q
s:
	j = aJ
	goto t
u:
	switch i {
	case 0:
		a1 = j
		goto H
	case 1:
	case 2:
		ap = j
		goto y
	case 3:
		K = l
		c = j
		goto b
	case 4:
		aY = j
		goto B
	case 5:
		aZ = j
		goto D
	default:
		a0 = j
		goto F
	}
	goto v
w:
	G = 0
	bQ = m.G1
	if bQ == 2 {
		goto as
	}
	o = 25310807
at:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto au
	}
	aL = G
av:
	if base.B2i32(bX == 0)|base.B2i32(aL == 0) != 0 {
		goto aw
	}
ax:
	b6 = m.G1
	if b6 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ck = m.G1
	if ck == 1 {
		q = l
		r = j
		s = i
		t = y
		u = F
		v = z
		w = A
		x = 0
		goto a
	}
	ao = an
	goto x
as:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	o = bW
	goto at
az:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + aQ
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = o
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aQ
	an = 0
	goto g
au:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aL = b4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn12443(m)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto az
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	aM = Fn12606(m, o, 61)
	a = m.M
	b = m.StepsLeft
	if o == aM {
		goto aA
	}
	aj = aM - o
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+o))))
	if b7 != 0 {
		H = G
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[18]))
	if ak == 0 {
		H = G
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aN == 0 {
		H = G
		goto c
	}
	al = aN
	am = ak + 4
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	b8 = Fn12616(m, o, al, aj)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		goto aC
	}
aD:
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if aP != 0 {
		al = aP
		am = am + 4
		goto aB
	}
	H = G
c:
	an = H
	goto g
aA:
	an = 0
	goto g
aE:
	H = aO + 1
	goto c
aC:
	aO = al + aj
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if b9 == 61 {
		goto aE
	}
	goto aD
z:
	I = 0
	cn = m.G1
	if cn == 2 {
		goto aF
	}
	p = 25310814
aG:
	cu = m.G1
	cv = m.G1
	if cv == 2 {
		goto aH
	}
	aR = I
aI:
	if base.B2i32(cu == 0)|base.B2i32(aR == 0) != 0 {
		goto aJ
	}
aK:
	cD = m.G1
	if cD == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = 1
	cR = m.G1
	if cR == aX {
		q = l
		r = ap
		s = i
		t = y
		u = F
		v = z
		w = A
		x = aX
		goto a
	}
	av = au
	goto A
aF:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	p = ct
	goto aG
aM:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aW
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = p
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + aW
	au = 0
	goto h
aH:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aR = cB
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn12443(m)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aM
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	aS = Fn12606(m, p, 61)
	a = m.M
	b = m.StepsLeft
	if p == aS {
		goto aN
	}
	aq = aS - p
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aq+p))))
	if cE != 0 {
		J = I
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, _consts[18]))
	if ar == 0 {
		J = I
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if aT == 0 {
		J = I
		goto d
	}
	as = aT
	at = ar + 4
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cF = Fn12616(m, p, as, aq)
	a = m.M
	b = m.StepsLeft
	if cF == 0 {
		goto aP
	}
aQ:
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if aV != 0 {
		as = aV
		at = at + 4
		goto aO
	}
	J = I
d:
	au = J
	goto h
aN:
	au = 0
	goto h
aR:
	J = aU + 1
	goto d
aP:
	aU = as + aq
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if cG == 61 {
		goto aR
	}
	goto aQ
C:
	K = l
	c = 25222516
	goto b
E:
	K = l
	c = 25222529
	goto b
G:
	K = l
	c = 25348264
	goto b
I:
	cX = *(*int32)(unsafe.Add(a, _consts[19]))
	a2 = cX
	goto J
K:
	a3 = base.B2i32(B == 0)
	if B == 0 {
		L = a3
		Z = B
		N = F
		goto e
	}
	a4 = a3
	goto L
M:
	c0 = *(*int32)(unsafe.Add(a, _consts[20]))
	V = d + 32
	n = c0
	goto N
O:
	m.StepsLeft = b - 1
	c2 = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		q = V
		r = c
		s = i
		t = y
		u = n
		v = z
		w = A
		x = 2
		goto a
	}
	W = c2
	goto P
Q:
	if W != 0 {
		L = W
		Z = c
		N = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	c5 = base.B2i32(a5&61440 != 16384)
	if a5&61440 != 16384 {
		L = c5
		Z = c
		N = n
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[21]))
	X = c6
	goto R
S:
	a6 = 3
	m.StepsLeft = b - 1
	c8 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		q = X
		r = c
		s = i
		t = y
		u = n
		v = z
		w = A
		x = a6
		goto a
	}
	Y = c8
	goto T
U:
	a7 = base.B2i32(Y == 0)
	if Y == 0 {
		bc = a7
		O = c
		bd = i
		be = n
		goto Z
	}
	a8 = a7
	goto V
W:
	aa = i + 1
	a9 = base.B2i32(aa != 7)
	if aa != 7 {
		l = L
		aJ = a9
		i = aa
		F = N
		goto r
	}
	ba = a9
	bb = aa
	goto X
Y:
	ai = 6410
	goto f
aa:
	bf = 0
	C = U + E - 2
	P = d + 16
	goto ab
ad:
	Q = bg
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2217(m, 8, Q)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		q = Q
		r = O
		s = D
		t = ab
		u = C
		v = P
		w = ac
		x = 4
		goto a
	}
	goto ag
ah:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(P))) = bh
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	eb = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eb
	goto ai
aj:
	aw = 0
	dj = m.G1
	if dj == 2 {
		goto aS
	}
	ad = U
	S = E
	ax = 25298669
	ae = d
	bi = aw
aT:
	dt = m.G1
	if dt == 2 {
		goto aU
	}
	bj = aw
aV:
	dA = m.G1
	if dA == 0 {
		goto aW
	}
	e = bi
	bl = aw
aX:
	dC = m.G1
	if dC == 0 {
		goto aY
	}
	ay = ad
aZ:
	dD = m.G1
	bn = 0
	if base.B2i32(dD == bn)|base.B2i32(bj == bn) != 0 {
		goto a0
	}
a1:
	dF = m.G1
	if dF == 0 {
		goto a2
	}
j:
	dI = m.G1
	if dI == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dS = m.G1
	if dS == 1 {
		q = Q
		r = O
		s = D
		t = ab
		u = C
		v = P
		w = ac
		x = 5
		goto a
	}
	af = bo
	goto ak
aS:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 20
	dn = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(R)))
	dp = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ad = do
	S = dp
	ax = dq
	ae = dr
	bi = ds
	goto aT
a4:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ay
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = e
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 20
	bo = 0
	goto k
aU:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bj = dz
	goto aV
aW:
	dB = m.G0
	bk = dB - 32
	m.G0 = bk
	e = bk
	bl = base.B2i32(ad <= 0)
	goto aX
aY:
	if bl != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ad
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bm
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	ay = e + 8
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn2199(m, ay, ax, ae)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a4
	}
	goto a1
a2:
	dG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(S+dG))) = uint8(dH)
	goto j
a3:
	m.G0 = e + 32
	bo = S
	goto k
al:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if dU != 0 {
		goto a5
	}
	if 10 < uint32(D) {
		goto a6
	}
	dV = *(*int32)(unsafe.Add(a, _consts[21]))
	ag = 0
	az = D + 1
	ah = dV
	goto am
a5:
	ai = 1
	goto f
a6:
	ai = 1
	goto f
an:
	m.StepsLeft = b - 1
	dX = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, af, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		q = ag
		r = O
		s = az
		t = af
		u = C
		v = P
		w = ah
		x = 6
		goto a
	}
	aA = dX
	goto ao
ap:
	d0 = base.B2i32(aA == 0)
	if aA == 0 {
		bg = ag
		D = az
		ab = d0
		ac = ah
		goto ac
	}
	goto aq
ar:
	m.G0 = d + 176
	m.StepsLeft = b
	return ai
}
func Fn2519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, an, ao, d, t, J, ap, aq, ar, as, at, au, av, aw, bH, ax int32
	var ay, az, aA, aB, u, K, bI, aC, aD, aE, L, q, N, aF, v, O int32
	var aG, aH, w, aI, aJ, aK, P, aL, e, c, f, j, k, aM, Q, aN int32
	var aO, aP, R, S, T, x, aQ, U, aR, bJ, bK, bL, aS, aT, aU, l int32
	var aV, y, bM, n, bN, aW, aX, bO, aY, aZ, a0, V, bP, a1, a2, z int32
	var A, bQ, B, a3, a4, a5, W, X, Y, a6, bR, a7, C, a8, bS, Z int32
	var a9, ba, bT, aa int32
	var g, ab, D, bb, bc, h, i, E, ac, ad, ae, bd, be, F, G, bf int64
	var af, bg, ag, bh, bi, r, bj, bU, bk, o, bl, bm, H, ah, bn, ai int64
	var bo, bp, aj, ak, bq, br, bs, bt, bu, bv, bw, I, bx, by, al, bz int64
	var bA, bB, bC, bD int64
	var bE, bF, s, am, bG float64
	p = 0
	g = 0
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	ao = an - 48
	if 10 <= uint32(ao) {
		goto j
	}
	aD = l0
	aE = ao
k:
	L = aD
	q = p
	N = aE
c:
	aF = 1
	v = L + aF
	ab = base.I64_extend_i32_u(N)
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = 0
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	aH = aG - 48
	if 9 < uint32(aH) {
		e = aG
		c = v
		f = aF
		h = ab
		i = g
		j = O
		k = q
		goto a
	}
	w = v + 1
	D = base.I64_extend_i32_u(aH) + ab*10
	if uint64(D) < 1844674407370955160 {
		v = w
		ab = D
		goto l
	}
	aI = 9
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if uint32((aJ-58)&255) < 246 {
		e = aJ
		c = w
		f = aI
		h = D
		i = g
		j = O
		k = q
		goto a
	}
	aK = w
	bb = g
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = bb + 1
	P = aK + 1
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if 246 <= uint32((aL-58)&255) {
		aK = P
		bb = bc
		goto m
	}
	e = aL
	c = P
	f = aI
	h = D
	i = bc
	j = O
	k = q
a:
	if e&255 == 46 {
		goto n
	}
	if j == 0 {
		goto o
	}
	x = 0
	aQ = e
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = aQ & 255
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[22]))))
	if U == aR {
		goto q
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(U)+uint32(_consts[23]))))
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(aR)+uint32(_consts[23]))))
	if bJ != bK {
		goto r
	}
s:
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(x+(c+1)))))
	x = x + 1
	aQ = bL
	goto p
j:
	d = l0
	t = an
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch t&255 - 43 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	aw = 1
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(t)+uint32(_consts[24]))))
	if bH&aw != 0 {
		goto w
	}
	ax = t
	ay = d
	az = aw
x:
	e = ax
	c = ay
	f = p
	h = g
	i = g
	j = az
	k = p
	goto a
y:
	aD = u
	aE = aC
	goto k
w:
	aA = d
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = 1
	u = aA + aB
	K = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(K)+uint32(_consts[24]))))
	if bI&aB != 0 {
		aA = u
		goto z
	}
	aC = K - 48
	if 9 < uint32(aC) {
		d = u
		t = K
		goto t
	}
	goto y
A:
	e = aq
	c = ap
	f = p
	h = g
	i = g
	j = 1
	k = J
	goto a
u:
	as = 1
	at = d + as
	au = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	av = au - 48
	if uint32(av) < 10 {
		goto B
	}
	ax = au
	ay = at
	az = as
	goto x
v:
	J = 1
	ap = d + J
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	ar = aq - 48
	if 10 <= uint32(ar) {
		goto A
	}
	L = ap
	q = J
	N = ar
	goto c
B:
	L = at
	q = p
	N = av
	goto c
d:
	if (aV|32)&255 != 101 {
		z = l
		A = y
		r = G
		goto e
	}
	bf = 1
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(l)+1)))
	switch bM - 43 {
	case 0:
		goto C
	default:
		n = l + 1
		af = bf
	case 2:
		goto D
	}
f:
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	aW = bN - 48
	if uint32(aW) <= 9 {
		goto E
	}
	z = n - 1
	A = y
	r = G
e:
	if F == 0 {
		goto F
	}
	bF = float64(0)
	bQ = m.G0
	B = bQ - 16
	m.G0 = B
	if r < -348 {
		s = bF
		goto b
	}
	if 347 < r {
		goto G
	}
	bj = base.I64_clz(F)
	a3 = base.I32_wrap_i64(bj)
	a4 = base.I32_wrap_i64(r)
	a5 = a4 * 108853 >> 15
	W = a3 - a5 - 11
	if 1075 <= W {
		goto H
	}
	X = W
I:
	m.StepsLeft = a - 1
	bU = Fn2207(m, a4, B+12)
	b = m.M
	a = m.StepsLeft
	Y = *(*int32)(unsafe.Add(b, uint32(B)+12))
	bk = bU + base.I64_extend_i32_u(base.B2i32(Y != 0))
	o = 32
	bl = int64(uint64(bk) >> (uint(o) % 64))
	bm = F << (uint(bj) % 64)
	H = 4294967295
	ah = bm & H
	bn = bl * ah
	ai = int64(uint64(bm) >> (uint(o) % 64))
	bo = bk & H
	bp = bo * ai
	aj = bn&H + int64(uint64(ah*bo)>>(uint(o)%64)) + bp&H
	ak = int64(uint64(bn)>>(uint(o)%64)) + bl*ai + int64(uint64(bp)>>(uint(o)%64)) + int64(uint64(aj)>>(uint(o)%64))
	bq = -1
	br = base.I64_extend_i32_u(a3 - (X + a5) - 3)
	if ak&(bq<<(uint(br)%64)^bq) != 0 {
		goto J
	}
	if Y != 0 {
		goto K
	}
	a6 = 0
L:
	bs = base.I64_extend_i32_u(a6)
	bt = 32
	bu = int64(uint64(int64(uint64(ah*bs)>>(uint(bt)%64))+ai*bs) >> (uint(bt) % 64))
	bv = ak - base.I64_extend_i32_u(base.B2i32(uint64(aj&4294967295) < uint64(bu)))
	bw = base.I64_extend_i32_u(base.B2i32(1 < uint32(base.I32_wrap_i64(aj)-base.I32_wrap_i64(bu))))
M:
	I = int64(uint64(bv) >> (uint(br) % 64))
	bR = base.B2i32(36028797018963965 < uint64(I))
	a7 = X - bR
	if a7 < -971 {
		s = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	bx = bw | I
	by = 1
	if 36028797018963965 < uint64(I) {
		goto N
	}
	al = bx
O:
	bz = 2
	bA = 1
	bB = al + int64(uint64(al)>>(uint(bz)%64))&bA + bA
	bC = int64(uint64(bB) >> (uint(bz) % 64))
	if bB&18014398509481984 != 0 {
		goto P
	}
	bD = bC
Q:
	s = base.F64_reinterpret_i64(bD)
b:
	m.G0 = B + 16
	C = A
	am = s
R:
	if k != 0 {
		goto S
	}
	bG = am
T:
	*(*float64)(unsafe.Add(b, uint32(l1))) = bG
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if a8 == 0 {
		aa = C
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(a8)+uint32(_consts[24]))))
	if bS&1 != 0 {
		goto U
	}
h:
	aa = C | -16
g:
	m.StepsLeft = a
	return aa
i:
	l = aS
	aV = aT
	y = aU | 2
	F = bd
	G = be
	goto d
n:
	aM = c + 1
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if 246 <= uint32((Q-58)&255) {
		goto V
	}
	if j == 0 {
		aS = aM
		aT = Q
		aU = f
		bd = h
		be = i
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a
	return 0
V:
	aN = aM
	aO = Q
	aP = f | 1
	E = h
	ac = i
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 1844674407370955159 < uint64(E) {
		goto X
	}
	R = aP
	ad = E*10 + base.I64_extend_i32_u(aO)&255 - 48
	ae = ac - 1
Y:
	S = aN + 1
	T = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if 246 <= uint32((T-58)&255) {
		aN = S
		aO = T
		aP = R
		E = ad
		ac = ae
		goto W
	}
	aS = S
	aT = T
	aU = R
	bd = ad
	be = ae
	goto i
X:
	R = 11
	ad = E
	ae = ac
	goto Y
o:
	l = c
	aV = e
	y = f
	F = h
	G = i
	goto d
r:
	*(*int64)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a
	return 0
q:
	if U != 0 {
		goto s
	}
	if k != 0 {
		goto Z
	}
	bE = math.Float64frombits(uint64(0x7ff0000000000000))
aa:
	*(*float64)(unsafe.Add(b, uint32(l1))) = bE
	m.StepsLeft = a
	return 19
Z:
	bE = math.Float64frombits(uint64(0xfff0000000000000))
	goto aa
C:
	n = l + 2
	af = bf
	goto f
D:
	n = l + 2
	af = -1
	goto f
E:
	aX = n + 1
	bg = base.I64_extend_i32_u(aW)
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(n)+1)))
	aY = bO - 48
	if uint32(aY) <= 9 {
		goto ab
	}
	a2 = aX
	bi = bg
ac:
	z = a2
	A = y | 2
	r = bi&281474976710655*af + G
	goto e
ab:
	aZ = aX
	a0 = aY
	ag = bg
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = base.I64_extend_i32_u(a0) + (ag*10 + ag&1095216660480)
	V = aZ + 1
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	a1 = bP - 48
	if uint32(a1) < 10 {
		aZ = V
		a0 = a1
		ag = bh
		goto ad
	}
	a2 = V
	bi = bh
	goto ac
F:
	C = A | 4
	am = float64(0)
	goto R
G:
	s = math.Float64frombits(uint64(0x7ff0000000000000))
	goto b
H:
	if 1129 < uint32(W) {
		s = bF
		goto b
	}
	X = 1074
	goto I
J:
	bv = ak
	bw = 1
	goto M
K:
	a6 = Y ^ -1
	goto L
N:
	al = bx&by | int64(uint64(I)>>(uint(by)%64))
	goto O
P:
	bD = bC&4607182418800017407 | base.I64_extend_i32_u(1075-a7)<<52
	goto Q
S:
	bG = base.F64_neg(am)
	goto T
U:
	Z = z + 1
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	ba = 1
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(a9)+uint32(_consts[24]))))
	if bT&ba != 0 {
		Z = Z + ba
		goto ae
	}
	if a9 == 0 {
		aa = C
		goto g
	}
	goto h
	goto h
}
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, aV, aW, aX, aY, aZ, b, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, s, t, u, R, i int32
	var v, j, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, bk int32
	var bl, bm, bn, bo, bp, bq, G, br, bs, af, ag, H, g, w, bt, bu int32
	var bv, ah, I, ai, aj, bw, J, ak, al, bx, am, an, ao, ap, aq, ar int32
	var k, as, at, K, L, N, x, au, av, h, l, n, o, y, z, A int32
	var by, bz, bA, bB, O, f, bC, aw, bD, B, bE, ax, bF, bG, C, bH int32
	var ay, az, bI, bJ, aA, aB, aC, p, q, bK, bL, r, P, bM, aD, bN int32
	var aE, aF, aG, bO, D, E, F, bP, aH, aI, aJ, bQ, bR, aK, aL, aM int32
	var bS, aN, aO, aP, aQ, bT, Q, bU, aR, aS, aT, aU, bV, bW, bX, bY int32
	var bZ, b0, c, b1, b2, b3 int32
	e = 0
	aV = m.G1
	if aV == 2 {
		goto d
	}
	s = l0
	t = l1
	u = l2
	R = l3
	i = l4
	v = l5
	j = l6
	S = e
	T = e
	U = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
e:
	bk = m.G1
	if bk == 2 {
		goto f
	}
	G = e
g:
	br = m.G1
	if br == 0 {
		goto h
	}
	H = S
	g = T
	w = aa
i:
	bt = m.G1
	if bt == 0 {
		goto j
	}
	am = i
	an = v
	ao = H
	ap = U
	aq = V
	ar = W
	k = X
	as = Y
	at = Z
	K = ac
	L = ad
	N = ae
k:
	x = R
	au = am
	av = an
	h = ao
	l = ap
	n = aq
	o = ar
	y = as
	z = at
	A = ab
l:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	by = m.G1
	if by == 0 {
		goto m
	}
	O = au
	f = av
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	B = O
p:
	bE = m.G1
	ax = 0
	if base.B2i32(bE == ax)|base.B2i32(G == ax) != 0 {
		goto q
	}
	C = B
r:
	bH = m.G1
	if C != 0 {
		goto s
	}
	ay = 1
t:
	if ay == 0 {
		p = C
		q = h
		goto u
	}
	az = C
v:
	bI = m.G1
	if bI == 0 {
		goto w
	}
	aB = az
	aC = h
x:
	p = aB
	q = aC
u:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	P = A
z:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(G == 1) != 0 {
		goto A
	}
B:
	aE = p
	aF = q
	aG = P
C:
	bO = m.G1
	if bO == 0 {
		goto D
	}
	D = aE
	E = aF
	F = aG
a:
	bP = m.G1
	if bP == 0 {
		goto E
	}
F:
	bT = m.G1
	if bT == 0 {
		goto G
	}
H:
	Q = w
b:
	bU = m.G1
	if bU == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 80
	aZ = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	be = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = a0
	t = bj
	u = a1
	R = a2
	i = a3
	v = a4
	j = a5
	S = a6
	T = a7
	U = a8
	V = a9
	W = ba
	X = bb
	Y = bc
	Z = bd
	aa = be
	ab = bf
	ac = bg
	ad = bh
	ae = bi
	goto e
c:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aU
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = N
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 80
	m.StepsLeft = d
	return 0
f:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	G = bq
	goto g
h:
	bs = m.G0
	af = bs - 16
	m.G0 = af
	ag = 0
	H = base.B2i32(v <= ag)
	g = af
	w = ag
	goto i
j:
	if H != 0 {
		Q = w
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+56))
	ah = j + 40
	I = ah
	ai = -1
J:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aj = ai + 1
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	J = I + 4
	if bw <= i {
		I = J
		ai = aj
		goto J
	}
	ak = 1
	al = J - 28
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	am = al
	an = J
	ao = bu
	ap = i + ak
	aq = aj
	ar = bx
	k = bv
	as = i << (uint(ak) % 32)
	at = i << 2
	K = i + v
	L = ah
	N = j + 16
	goto k
m:
	bz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(y+bz))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	O = bB
	f = bA
	goto n
o:
	if O == 0 {
		goto K
	}
L:
	B = g + 12
	goto p
K:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	bD = base.B2i32(aw == 0)
	if aw == 0 {
		az = bD
		goto v
	}
	goto L
q:
	m.StepsLeft = d - 1
	bF = Fn2754(m, s, f, B)
	a = m.M
	d = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		aR = B
		aS = h
		aT = A
		aU = 0
		goto c
	}
	C = bF
	goto r
s:
	ay = bH
	goto t
w:
	bJ = base.B2i32(h-t < f)
	if h-t < f {
		aE = bJ
		aF = h
		aG = A
		goto C
	}
	aA = h - f
	aB = aA
	aC = aA
	goto x
y:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	r = *(*int32)(unsafe.Add(a, uint32(z+bL)))
	if uint32(o) <= uint32(r) {
		D = p
		E = q
		F = r
		goto a
	}
	if uint32(f+r) <= uint32(o) {
		D = p
		E = q
		F = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 81955
	*(*int32)(unsafe.Add(a, uint32(g))) = 25227700
	P = r
	goto z
A:
	m.StepsLeft = d - 1
	Fn2179(m, 11, 25302729, g)
	a = m.M
	d = m.StepsLeft
	aD = 1
	bN = m.G1
	if bN == aD {
		aR = p
		aS = q
		aT = P
		aU = aD
		goto c
	}
	goto B
D:
	Q = 1
	goto b
E:
	if f != 0 {
		goto M
	}
N:
	aH = D - k
	aI = 8
	aJ = int32(uint32(aH&65280) >> (uint(aI) % 32))
	bQ = aH<<(uint(aI)%32) | aJ
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bQ)
	if l < K {
		goto O
	}
	goto F
M:
	base.MemoryCopy(m, D, F, f)
	goto N
O:
	bR = *(*int32)(unsafe.Add(a, uint32(L+n<<2)))
	aK = base.B2i32(l < bR)
	if aK == 0 {
		goto P
	}
	aN = aK
	aO = n
	aP = o
Q:
	aQ = 2
	x = x + aQ
	au = aN
	av = aJ
	h = E
	l = l + 1
	n = aO
	o = aP
	y = y + aQ
	z = z + 4
	A = F
	goto l
P:
	aL = n + 1
	aM = N + aL<<2
	bS = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = aM
	aO = aL
	aP = bS
	goto Q
G:
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	goto H
I:
	m.G0 = g + 16
	m.StepsLeft = d
	return Q
}
func Fn2872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var k, aH, aI, aJ, aK, aL, e, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var c, n, b, P, Q, R, S, T, U, aV, aW, aX, aY, aZ, a0, a1 int32
	var V, a2, a3, x, y, a4, z, W, X, Y, Z, a5, A, B, a6, aa int32
	var a7, ab, C, D, E, ac, s, F, G, f, i, ad, H, a8, ae, l int32
	var I, a9, af, q, J, ba, ag, ah, bb, j, ai, bc, bd, be, bf, aj int32
	var bg, bh, t, bi, bj, bk, ak, al, K, L, u, bl, am, N, an, bm int32
	var O, ao, ap, r, aq, bn, ar, as, v, bo, d, bp, bq, w, br, bs int32
	var bt, bu, bv, bw, bx, at, au, av, aw, by, ax, bz, bA, bB, bC, bD int32
	var bE, bF, bG, g, bH, bI, bJ int32
	var ay, bK, bL, az, aA, aB, aC, o, aD, aE, aF, aG, p, bM int64
	k = 0
	ay = 0
	aH = m.G1
	if aH == 2 {
		goto f
	}
	c = l0
	n = l1
	b = l2
	P = k
	Q = k
	R = k
	S = k
	T = k
	az = ay
	aA = ay
	U = k
g:
	aV = m.G1
	if aV == 2 {
		goto h
	}
	V = k
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	x = P
	y = S
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	s = x
	F = Q
	G = R
	f = y
	i = T
	ad = k
	H = U
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	l = G
	aC = az
	I = ad
	o = aA
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	q = s
	aE = aC
	J = I
q:
	ba = m.G1
	if ba == 0 {
		goto r
	}
	j = q
	p = aE
	ai = J
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
u:
	bf = m.G1
	aj = 0
	if base.B2i32(bf == aj)|base.B2i32(V == aj) != 0 {
		goto v
	}
	t = i
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	ak = j
	al = l
y:
	K = ak
	L = al
	u = t
c:
	bl = m.G1
	if bl == 0 {
		goto z
	}
A:
	am = K
	N = L
	an = u
B:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	r = am
	aq = N
D:
	bn = m.G1
	if bn == 0 {
		goto E
	}
F:
	v = r
a:
	bo = m.G1
	if bo == 0 {
		goto G
	}
H:
	d = v
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	au = c
K:
	av = au
	aw = f
L:
	by = m.G1
	if by == 0 {
		goto M
	}
	ax = av
N:
	bz = m.G1
	if bz == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 52
	aL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bK = *(*int64)(unsafe.Add(a, uint32(e)+28))
	bL = *(*int64)(unsafe.Add(a, uint32(e)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+48))
	c = aM
	n = aN
	b = aO
	P = aP
	Q = aU
	R = aQ
	S = aR
	T = aS
	az = bK
	aA = bL
	U = aT
	goto g
P:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 52
	m.StepsLeft = h
	return 0
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	V = a1
	goto i
j:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	x = a3
	y = 0
	goto k
l:
	if x != 0 {
		av = c
		aw = y
		goto L
	}
	z = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = W + n
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if uint32(Y) < 192 {
		A = z
		goto d
	}
	Z = int32(uint32(Y)>>4) - 12
	if 2 < uint32(Z) {
		A = -8
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[25])))
	A = a5
d:
	B = 0
	a6 = base.B2i32(uint32(b) < 12)
	if uint32(b) < 12 {
		C = B
		D = z
		E = B
		goto e
	}
	if uint32(b) < 256 {
		goto Q
	}
	a7 = base.B2i32(uint32(b) < 65536)
	if uint32(b) < 65536 {
		goto R
	}
	ab = 4
S:
	C = a7
	D = z
	E = ab
e:
	ac = E + A
	s = X
	F = C
	G = base.B2i32(ac == 0)
	f = ac
	i = W
	ad = a6
	H = D
	goto m
Q:
	aa = 1
	C = B
	D = aa
	E = aa
	goto e
R:
	ab = 2
	goto S
n:
	if G != 0 {
		d = s
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = base.I64_extend_i32_u(ae)
	l = ae
	aC = aB
	I = base.B2i32(f <= 0)
	o = aB + base.I64_extend_i32_s(f)
	goto o
p:
	if I != 0 {
		r = s
		aq = l
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = base.I64_extend_i32_u(af)
	q = af
	aE = aD
	J = base.B2i32(uint64(o) <= uint64(aD))
	goto q
r:
	if J != 0 {
		am = q
		N = l
		an = i
		goto B
	}
	if q != 0 {
		goto T
	}
	ag = 100
U:
	aF = base.I64_extend_i32_u(ag)
	if uint64(aF) < uint64(o) {
		goto V
	}
	aG = aF
W:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)+380))
	j = ah
	p = aG
	ai = base.B2i32(uint32(bb) <= uint32(i))
	goto s
T:
	ag = q << 1
	goto U
V:
	aG = o + 100
	goto W
t:
	if ai != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+372))
	if uint32(bd) <= uint32(i) {
		goto X
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)+376))
	if uint32(i) < uint32(be) {
		goto b
	}
	bM = int64(*(*uint16)(unsafe.Add(a, uint32(j)+334)))
	if uint64(p) <= uint64(bM) {
		K = j
		L = l
		u = i
		goto c
	}
b:
	goto u
X:
	if 129 <= uint64(p) {
		goto b
	}
	K = j
	L = l
	u = i
	goto c
v:
	m.StepsLeft = h - 1
	bg = Fn2211(m, j, i, p)
	a = m.M
	h = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto P
	}
	t = bg
	goto w
x:
	bj = base.B2i32(t == 0)
	if t == 0 {
		ax = c
		goto N
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = bj
	al = bk
	goto y
z:
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(p)
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	goto A
C:
	O = n + an
	ao = N + (n ^ -1)
	if ao == 0 {
		v = O
		goto a
	}
	ap = O + 1
	base.MemoryCopy(m, f+ap, ap, ao)
	v = O
	goto a
E:
	ar = aq + (f + (n ^ -1))
	if ar == 0 {
		v = r
		goto a
	}
	as = 1
	base.MemoryCopy(m, r+as, r-f+as, ar)
	goto F
G:
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(o)
	goto H
J:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	w = bq & 15
	if uint32(b) <= 11 {
		goto Y
	}
	if H != 0 {
		goto Z
	}
	if F != 0 {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(b)
	bv = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bv)
	bw = int32(uint32(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bw)
	bx = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bx)
	at = w | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(at)
	au = at
	goto K
Y:
	br = b<<4 | w
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(br)
	m.StepsLeft = h
	return f
Z:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(b)
	bs = w | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bs)
	m.StepsLeft = h
	return f
aa:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(b)
	bt = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bt)
	bu = w | 208
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bu)
	m.StepsLeft = h
	return f
M:
	m.StepsLeft = h
	return aw
O:
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+35)) = uint8(bA)
	m.StepsLeft = h
	return 0
}
func Fn2961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, az, aA, aB, aC, aD, p, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, d, S, t, u, q, r, w, T, ak, al, aO, aP, aQ, aR, aS int32
	var aT, aU, e, aV, aW, am, aX, v, I, aY, an, aZ, a0, c, a1, U int32
	var a2, a3, J, a4, ae, a5, af, a6, a7, K, a8, a9, ba, ao, bb, bc int32
	var ap, V, bd, be, aq, bf, bg, ar, as, x, y, z, A, bh, bi, bj int32
	var W, bk, L, D, bl, E, bm, bn, X, bo, Y, bp, bq, Z, br, at int32
	var ag, aa, bs, au, av, F, N, O, bt, bu, bv, ab, ah, ac, bw, bx int32
	var by, ai, bz, aj, P, G, B, C, Q, R, bA, bB, H, aw, bC, bD int32
	var bE, bF, ax, ay, bG, bH, bI, bJ, bK, f, g, h, i, j, k, l int32
	var n, o, bL, bM, bN, bO, bP, bQ, s, bR, bS, bT int32
	ad = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	d = l0
	S = l1
	t = l2
	u = l3
	q = l4
	r = l5
	w = l6
	T = l7
	ak = ad
	al = ad
e:
	aO = m.G1
	if aO == 2 {
		goto f
	}
	e = ad
g:
	aV = m.G1
	if aV == 0 {
		goto h
	}
	v = ak
	I = al
i:
	aY = m.G1
	an = 0
	if base.B2i32(aY == an)|base.B2i32(e == an) != 0 {
		goto j
	}
	c = T
k:
	a1 = m.G1
	if a1 != 0 {
		goto l
	}
	U = base.B2i32(c == 0)
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	J = U
o:
	a4 = m.G1
	if a4|J == 0 {
		goto p
	}
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	K = J
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
t:
	a9 = m.G1
	if a9|q != 0 {
		goto u
	}
	V = 0
v:
	bd = m.G1
	if bd == 0 {
		goto w
	}
x:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	ar = V
z:
	as = K
	x = t
	y = u
	z = q
	A = ar
A:
	bh = m.G1
	if bh == 0 {
		goto B
	}
C:
	bi = m.G1
	if bi == 0 {
		goto D
	}
	W = as
E:
	bk = m.G1
	if bk == 0 {
		goto F
	}
	L = W
	D = r
G:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	X = A
I:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	Z = X
K:
	br = m.G1
	if br|Z == 0 {
		F = L
		N = D
		O = Z
		goto b
	}
	at = L
	ag = D
	aa = Z
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
	av = at
N:
	F = av
	N = ag
	O = aa
b:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
P:
	bv = m.G1
	if bv == 0 {
		aj = d
		P = F
		G = x
		B = y
		C = z
		Q = N
		R = O
		goto c
	}
	ab = F
	ah = N
	ac = O
Q:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 7) != 0 {
		goto R
	}
	ai = d
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
U:
	aj = ai
	P = ab
	G = x
	B = y
	C = z
	Q = ah
	R = ac
c:
	bA = m.G1
	bB = m.G1
	if bB != 0 {
		goto V
	}
	H = base.B2i32(B == 0)
W:
	if H != 0 {
		goto X
	}
	aw = 1
Y:
	if aw != 0 {
		goto Z
	}
aa:
	bE = m.G1
	bF = m.G1
	if bF != 0 {
		goto ab
	}
	ax = base.B2i32(C == 0)
ac:
	if ax != 0 {
		goto ad
	}
	ay = 1
ae:
	if ay != 0 {
		goto af
	}
ag:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 10) != 0 {
		goto ah
	}
ai:
	bK = m.G1
	if bK == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 40
	aD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = aE
	S = aN
	t = aF
	u = aG
	q = aH
	r = aI
	w = aJ
	T = aK
	ak = aL
	al = aM
	goto e
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = o
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = I
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 40
	m.StepsLeft = b
	return 0
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	e = aU
	goto g
h:
	aW = m.G0
	am = aW - 16
	m.G0 = am
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	v = aX
	I = am
	goto i
j:
	m.StepsLeft = b - 1
	aZ = Fn3185(m, d, 130, S, w, T)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		f = d
		g = S
		h = t
		i = u
		j = q
		k = r
		l = w
		n = T
		o = 0
		goto a
	}
	c = aZ
	goto k
l:
	U = S
	goto m
n:
	if U != 0 {
		aj = d
		P = U
		G = t
		B = u
		C = q
		Q = r
		R = w
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+242)))
	J = base.B2i32(uint32(a3) < 2)
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	ae = 0
	as = J
	x = ae
	y = ae
	z = ae
	A = t
	goto A
q:
	af = 1
	m.StepsLeft = b - 1
	a6 = Fn3039(m, v, u, af)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == af {
		f = d
		g = J
		h = t
		i = u
		j = q
		k = r
		l = w
		n = c
		o = af
		goto a
	}
	K = a6
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	goto t
u:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 2) != 0 {
		goto ak
	}
	ap = w
al:
	V = ap
	goto v
ak:
	ao = 1
	m.StepsLeft = b - 1
	bb = Fn3013(m, v, q, ao, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == ao {
		f = d
		g = K
		h = t
		i = u
		j = q
		k = r
		l = w
		n = c
		o = 2
		goto a
	}
	ap = bb
	goto al
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	goto x
y:
	aq = 1
	m.StepsLeft = b - 1
	bf = Fn3186(m, v, t, aq)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == aq {
		f = d
		g = K
		h = t
		i = u
		j = q
		k = r
		l = V
		n = c
		o = 3
		goto a
	}
	ar = bf
	goto z
B:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(r)
	goto C
D:
	if A != 0 {
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+242)))
		W = base.B2i32(1 < uint32(bj))
		goto E
	}
	F = 0
	N = r
	O = A
	goto b
F:
	if W != 0 {
		at = W
		ag = r
		aa = A
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	L = 0
	D = I + 8
	goto G
H:
	E = 0
	m.StepsLeft = b - 1
	bm = Fn2916(m, d, E, A, E, E, E, E, 2048, E)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		f = d
		g = L
		h = x
		i = y
		j = z
		k = D
		l = A
		n = c
		o = 4
		goto a
	}
	X = bm
	goto I
J:
	Y = 0
	m.StepsLeft = b - 1
	bp = Fn2915(m, d, Y, Y, Y, D, X, Y)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		f = d
		g = L
		h = x
		i = y
		j = z
		k = D
		l = X
		n = c
		o = 5
		goto a
	}
	Z = bp
	goto K
M:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au != 0 {
		ab = au
		ah = ag
		ac = aa
		goto Q
	}
	av = aa
	goto N
O:
	m.StepsLeft = b - 1
	Fn2774(m, v, F)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		f = d
		g = F
		h = x
		i = y
		j = z
		k = N
		l = O
		n = c
		o = 6
		goto a
	}
	goto P
R:
	m.StepsLeft = b - 1
	bx = Fn2932(m, d, ab, ac)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		f = d
		g = ab
		h = x
		i = y
		j = z
		k = ah
		l = ac
		n = c
		o = 7
		goto a
	}
	ai = bx
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	goto U
V:
	H = aj
	goto W
X:
	aw = bA
	goto Y
Z:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 8) != 0 {
		goto am
	}
an:
	goto aa
am:
	m.StepsLeft = b - 1
	Fn2431(m, v, B)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		f = H
		g = P
		h = G
		i = B
		j = C
		k = Q
		l = R
		n = c
		o = 8
		goto a
	}
	goto an
ab:
	ax = H
	goto ac
ad:
	ay = bE
	goto ae
af:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
ap:
	goto ag
ao:
	m.StepsLeft = b - 1
	Fn2186(m, v, C)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		f = H
		g = P
		h = G
		i = B
		j = C
		k = Q
		l = R
		n = c
		o = 9
		goto a
	}
	goto ap
ah:
	m.StepsLeft = b - 1
	Fn2774(m, v, G)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		f = H
		g = P
		h = G
		i = B
		j = C
		k = Q
		l = R
		n = c
		o = 10
		goto a
	}
	goto ai
aj:
	m.G0 = I + 16
	m.StepsLeft = b
	return c
}
func Fn3015(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a7, a8, a9, ba, bb, e, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, r, n, an, ao, x, y, ap, aq, L, z, bm, bn, bo, bp, bq int32
	var br, bs, N, bt, O, bu, bv, s, P, Q, ar, R, as, bw, S, bx int32
	var A, by, T, at, t, U, bz, V, W, au, B, C, D, u, X, bA int32
	var E, av, aw, ax, ay, F, az, aA, aB, v, i, bB, Y, Z, bC, G int32
	var bD, aC, bE, bF, d, aa, o, bG, aD, ab, bH, aE, bI, bJ, ac, bK int32
	var bL, c, bM, p, ad, aF, aG, ae, aH, aI, bN, H, bO, aJ, aK, aL int32
	var I, aM, aN, aO, q, af, bP, aP, aQ, bQ, J, w, aR, aS, ag, aT int32
	var aU, aV, j, l, k, f, bR, K, aW, aX, aY, ah, ai, aj, ak, al int32
	var am, bS, aZ, bT, bU, a0, a1, a2, a3, a4, a5, a6, bV, bW, bX, bY int32
	var bZ, b0, g, b1, b2, b3 int32
	h = 0
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	r = l0
	n = l1
	an = h
	ao = h
	x = h
	y = h
	ap = h
	aq = h
	L = h
	z = h
i:
	bm = m.G1
	if bm == 2 {
		goto j
	}
	N = h
k:
	bt = m.G1
	if bt == 0 {
		goto l
	}
	B = an
	C = ao
	D = x
	u = ap
	X = aq
m:
	bA = m.G1
	if bA == 0 {
		goto n
	}
	aw = C
	ax = y
	ay = L
	F = z
o:
	az = B
	aA = aw
	aB = D
	v = ax
	i = ay
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = m.G1
	if bB == 0 {
		goto q
	}
	d = az
	aa = aA
	o = aB
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	ab = aa
t:
	bH = m.G1
	aE = 0
	if base.B2i32(bH == aE)|base.B2i32(N == aE) != 0 {
		goto u
	}
	ac = ab
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	c = ac
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	aT = d
	aU = c
	aV = o
z:
	j = aT
	l = aU
	k = aV
	f = i
a:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	aX = l
	aY = v
B:
	ah = j
	ai = aX
	aj = k
	ak = aY
	al = f
	am = F
d:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(N == 1) != 0 {
		goto C
	}
D:
	bU = m.G1
	if bU == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 40
	bb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = bc
	n = bl
	an = bd
	ao = be
	x = bf
	y = bh
	ap = bg
	aq = bi
	L = bj
	z = bk
	goto i
e:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = a6
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = a5
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 40
	m.StepsLeft = b
	return 0
j:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	N = bs
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	bu = *(*int32)(unsafe.Add(a, uint32(O)+40))
	if bu != 0 {
		goto F
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if bv&1056 != 0 {
		goto G
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if s == 0 {
		V = s
		W = x
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P <= 0 {
		V = s
		W = x
		goto f
	}
	Q = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = s + 8 + Q<<4
	R = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = base.B2i32(R == 0)
	if R == 0 {
		t = as
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+9)))
	if bw&3 != 0 {
		t = as
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(O)+300))
	bx = base.B2i32(S == 0)
	if S == 0 {
		t = bx
		goto b
	}
	A = S
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	T = base.B2i32(R != by)
	if T == 0 {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if at != 0 {
		A = at
		goto I
	}
	t = T
b:
	U = Q + 1
	bz = base.B2i32(P != U)
	if P != U {
		Q = U
		goto H
	}
	V = bz
	W = t
f:
	au = *(*int32)(unsafe.Add(a, uint32(n)+24))
	B = V
	C = base.B2i32(au == 0)
	D = W
	u = au
	X = O
	goto m
F:
	m.StepsLeft = b
	return 2
G:
	m.StepsLeft = b
	return 1
J:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	t = T
	goto b
n:
	if C != 0 {
		ah = B
		ai = C
		aj = D
		ak = y
		al = L
		am = z
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	av = base.B2i32(E <= 0)
	if E <= 0 {
		ah = B
		ai = av
		aj = D
		ak = y
		al = E
		am = z
		goto d
	}
	aw = av
	ax = 0
	ay = E
	F = u + 8
	goto o
q:
	Y = F + v*48
	Z = *(*int32)(unsafe.Add(a, uint32(X)+300))
	if Z == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Y)))
	G = Z
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if bD == bC {
		goto L
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aC != 0 {
		G = aC
		goto K
	}
g:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+14)))
	bF = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	d = bF
	aa = Z
	o = bE & 8
	goto r
L:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	goto g
s:
	if o != 0 {
		c = aa
		goto x
	}
	aD = base.B2i32(d == 0)
	if d == 0 {
		j = d
		l = aD
		k = o
		f = i
		goto a
	}
	ab = aD
	goto t
u:
	m.StepsLeft = b - 1
	bI = Fn2409(m, r, d)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		a0 = d
		a1 = ab
		a2 = o
		a3 = v
		a4 = i
		a5 = F
		a6 = 0
		goto e
	}
	ac = bI
	goto v
w:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	j = d
	l = ac
	k = o
	f = bL
	goto a
y:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = base.B2i32(p <= 0)
	if p <= 0 {
		j = d
		l = c
		k = ad
		f = i
		goto a
	}
	aF = d + 4
	aG = 0
	if p != 1 {
		goto M
	}
	aP = aG
	aQ = ad
N:
	bQ = base.B2i32(c == 0)
	if c == 0 {
		j = bQ
		l = c
		k = aQ
		f = i
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(aF+aP<<2)))
	w = c
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	aS = base.B2i32(aR == J)
	if aR == J {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ag != 0 {
		w = ag
		goto O
	}
	j = J
	l = ag
	k = aS
	f = i
	goto a
M:
	ae = aG
	aH = ad
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		q = aH
		goto c
	}
	aI = aF + ae<<2
	bN = *(*int32)(unsafe.Add(a, uint32(aI)))
	H = c
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	aJ = base.B2i32(bN != bO)
	if aJ == 0 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aK != 0 {
		H = aK
		goto R
	}
T:
	if c == 0 {
		q = aJ
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	I = c
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	aN = base.B2i32(aL == aM)
	if aL == aM {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if aO != 0 {
		I = aO
		goto U
	}
	q = aN
c:
	af = ae + 2
	if p&2147483646 != af {
		ae = af
		aH = q
		goto Q
	}
	bP = base.B2i32(p&1 == 0)
	if p&1 == 0 {
		j = bP
		l = c
		k = q
		f = i
		goto a
	}
	aP = af
	aQ = q
	goto N
S:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	q = aN
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	aT = J
	aU = w
	aV = aS
	goto z
A:
	K = v + 1
	aW = base.B2i32(K < f)
	if K < f {
		az = j
		aA = aW
		aB = k
		v = K
		i = f
		goto p
	}
	aX = aW
	aY = K
	goto B
C:
	m.StepsLeft = b - 1
	Fn3282(m, r, n)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	bT = m.G1
	if bT == aZ {
		a0 = ah
		a1 = ai
		a2 = aj
		a3 = ak
		a4 = al
		a5 = am
		a6 = aZ
		goto e
	}
	goto D
E:
	m.StepsLeft = b
	return 0
}
func Fn3473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aE, aF, aG, aH, aI, j, aJ, aK, aL, aM, aN, aO, aP, aQ, o int32
	var B, k, f, g, aa, ab, ac, aR, aS, aT, aU, aV, aW, aX, l, aY int32
	var aZ, ad, L, ae, w, h, N, a0, af, ag, a1, a2, ah, O, a3, ai int32
	var aj, a4, a5, ak, e, a6, C, a7, z, al, a8, a9, P, ba, Q, bb int32
	var bc, am, D, i, bd, be, an, bf, ao, x, E, bg, ap, bh, bi, bj int32
	var bk, bl, F, bm, bn, bo, bp, R, S, A, aq, bq, br, bs, bt, bu int32
	var bv, bw, ar, bx, by, T, U, bz, as, bA, bB, at, bC, bD, bE, bF int32
	var bG, bH, bI, G, bJ, bK, bL, au, bM, c, bN, bO, H, bP, av, bQ int32
	var bR, aw, bS, V, bT, ax, I, d, bU, bV, bW, bX, bY, bZ, ay, az int32
	var W, b0, b1, b2, X, b3, b4, J, b5, b6, K, b7, b8, b9, Y, ca int32
	var cb, cc, cd, ce, aA, aB, aC, aD, cf, cg, Z, ch, ci, cj, p, q int32
	var r, s, t, u, v, ck, cl, cm, cn, co, cp, n, cq, cr, cs int32
	_, _ = cb, cd
	y = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	o = l0
	B = l1
	k = l2
	f = l3
	g = l4
	aa = y
	ab = y
	ac = y
h:
	aR = m.G1
	if aR == 2 {
		goto i
	}
	l = y
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	ae = y
	w = aa
	h = ab
	N = ac
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	O = N
n:
	a3 = m.G1
	ai = 0
	if base.B2i32(a3 == ai)|base.B2i32(l == ai) != 0 {
		goto o
	}
	ak = O
p:
	e = ak
c:
	a6 = m.G1
	if a6 != 0 {
		goto q
	}
	C = base.B2i32(f == 0)
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	P = C
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	am = w
v:
	D = P
	i = am
d:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	x = D
	E = f
x:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	c = E
z:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	H = o
B:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
	aw = H
D:
	bS = m.G1
	if bS != 0 {
		goto E
	}
	V = base.B2i32(c == 0)
F:
	bT = m.G1
	if bT == 0 {
		goto G
	}
	I = V
	d = g
H:
	bU = m.G1
	if bU == 0 {
		goto I
	}
	W = I
J:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
L:
	b2 = m.G1
	if b2 == 0 {
		goto b
	}
	X = W
e:
	b3 = m.G1
	if b3 == 0 {
		goto M
	}
	J = X
N:
	b5 = m.G1
	if b5 == 0 {
		goto O
	}
	K = J
P:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(l == 5) != 0 {
		goto Q
	}
	Y = d
R:
	ca = m.G1
	if ca == 0 {
		goto S
	}
	aB = K
T:
	aC = aB
	aD = Y
U:
	cf = m.G1
	if cf == 0 {
		goto V
	}
	Z = aC
W:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 6) != 0 {
		goto X
	}
b:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 32
	aI = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	o = aJ
	B = aK
	k = aL
	f = aM
	g = aN
	aa = aQ
	ab = aO
	ac = aP
	goto h
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = v
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = t
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 32
	m.StepsLeft = b
	return
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	l = aX
	goto j
k:
	aZ = m.G0
	ad = aZ - 32
	m.G0 = ad
	L = 0
	ae = base.B2i32(k == L)
	w = L
	h = ad
	N = L
	goto l
m:
	if ae != 0 {
		e = N
		goto c
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	ag = 514
	if af&ag != ag {
		goto aa
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if a1 == 1 {
		a2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
		e = a2
		goto c
	}
aa:
	ah = 0
	if af&1 != 0 {
		e = ah
		goto c
	}
	O = ah
	goto n
o:
	aj = 1
	m.StepsLeft = b - 1
	a4 = Fn2203(m, k, aj)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == aj {
		p = o
		q = k
		r = f
		s = g
		t = w
		u = O
		v = 0
		goto a
	}
	ak = a4
	goto p
q:
	C = k
	goto r
s:
	if C != 0 {
		D = C
		i = w
		goto d
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	al = 514
	if z&al != al {
		goto ab
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if a8 == 1 {
		a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
		D = z
		i = a9
		goto d
	}
ab:
	if z&1 != 0 {
		D = z
		i = w
		goto d
	}
	P = z
	goto t
u:
	Q = 1
	m.StepsLeft = b - 1
	bb = Fn2203(m, f, Q)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == Q {
		p = o
		q = P
		r = f
		s = g
		t = w
		u = e
		v = Q
		goto a
	}
	am = bb
	goto v
w:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bf
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	if an != 0 {
		goto ac
	}
	ao = 25403579
ad:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ao
	x = an
	E = be
	goto x
ac:
	ao = 25383933
	goto ad
y:
	ap = 0
	bh = m.G1
	if bh == 2 {
		goto ae
	}
	R = E
	S = 25204649
	A = h
	aq = ap
af:
	bq = m.G1
	if bq == 2 {
		goto ag
	}
	ar = ap
ah:
	bx = m.G1
	if bx == 0 {
		goto ai
	}
	U = aq
aj:
	bz = m.G1
	as = 0
	if base.B2i32(bz == as)|base.B2i32(ar == as) != 0 {
		goto ak
	}
	at = A
al:
	bC = m.G1
	if bC == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bM = m.G1
	if bM == 1 {
		p = o
		q = x
		r = E
		s = g
		t = i
		u = e
		v = 2
		goto a
	}
	c = au
	goto z
ae:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	bn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(F)+12))
	R = bm
	S = bn
	A = bo
	aq = bp
	goto af
an:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(G))) = R
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = U
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	au = 0
	goto f
ag:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ar = bw
	goto ah
ai:
	by = m.G0
	T = by - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = A
	U = T
	goto aj
ak:
	m.StepsLeft = b - 1
	bA = Fn2272(m, R, S, A)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto an
	}
	at = bA
	goto al
am:
	m.G0 = U + 16
	au = at
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 1
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	H = bO
	goto B
C:
	av = 1
	m.StepsLeft = b - 1
	bQ = Fn2258(m, H, c, -1, av, -1)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == av {
		p = H
		q = x
		r = c
		s = g
		t = i
		u = e
		v = 3
		goto a
	}
	aw = bQ
	goto D
E:
	V = aw
	goto F
G:
	if V != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	I = base.B2i32(ax == 0)
	d = ax
	goto H
I:
	if I != 0 {
		X = I
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(bV) <= uint32(c) {
		goto ao
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(bW) <= uint32(c) {
		goto ap
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(bY)) {
		bZ = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = bZ
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		goto b
	}
ao:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+552))
	az = base.B2i32(ay == 0)
	if ay == 0 {
		X = az
		goto e
	}
	W = az
	goto J
ap:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	goto b
K:
	m.StepsLeft = b - 1
	Fn2185(m, d, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		p = W
		q = x
		r = c
		s = d
		t = i
		u = e
		v = 4
		goto a
	}
	goto L
M:
	b4 = *(*int32)(unsafe.Add(a, _consts[26]))
	J = base.B2i32(b4 == 0)
	goto N
O:
	if J != 0 {
		aC = J
		aD = d
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[27]))
	K = b6
	goto P
Q:
	m.StepsLeft = b - 1
	b8 = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		p = K
		q = x
		r = c
		s = d
		t = i
		u = e
		v = 5
		goto a
	}
	Y = b8
	goto R
S:
	cb = 28479688
	cc = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = cc - Y
	cd = 28479724
	ce = *(*int32)(unsafe.Add(a, _consts[29]))
	aA = ce - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = aA
	aB = aA
	goto T
V:
	cg = *(*int32)(unsafe.Add(a, _consts[30]))
	Z = cg
	goto W
X:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		p = Z
		q = x
		r = c
		s = aD
		t = i
		u = e
		v = 6
		goto a
	}
	goto b
Y:
	m.G0 = h + 32
	goto Z
}
func Fn3530(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var r, a0, a1, a2, a3, a4, j, a5, a6, a7, a8, a9, ba, c, u, W int32
	var X, Y, Z, bb, bc, bd, be, bf, bg, bh, G, bi, bj, g, bk, bl int32
	var v, H, bm, bn, aa, bo, bp, h, w, x, ab, bq, br, bs, ac, ad int32
	var bt, ae, af, bu, ag, bv, bw, bx, by, bz, ah, ai, bA, b, I, bB int32
	var bC, bD, bE, bF, aj, bG, ak, al, bH, am, J, an, ao, ap, aq, ar int32
	var bI, bJ, bK, bL, bM, K, bN, as, at, bO, bP, au, bQ, av, bR, bS int32
	var y, L, bT, bU, aw, bV, bW, i, z, A, ax, bX, bY, bZ, ay, az int32
	var b0, aA, aB, b1, aC, b2, b3, b4, b5, b6, aD, aE, b7, aF, b8, b9 int32
	var N, s, O, ca, P, B, t, cb, aG, cc, cd, C, ce, D, aH, cf int32
	var aI, Q, R, cg, aJ, ch, E, F, ci, S, cj, ck, aK, cl, d, f int32
	var cm, cn, co, cp, cq, cr, T, cs, ct, aL, U, cu, aM, aN, aO, aP int32
	var cv, cw, cx, cy, cz, cA, k, cB, cC, cD int32
	var l, n, aQ, aR, aS, V, o, cE, cF, cG, cH, cI, cJ, aT, p, aU int64
	var cK, cL, q, aV, aW, cM, cN, cO, aX, cP, cQ, cR, cS, aY, aZ, cT int64
	var cU int64
	var cV, cW float64
	r = 0
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	c = l0
	u = l1
	W = r
	X = r
	Y = r
	Z = r
k:
	bb = m.G1
	if bb == 2 {
		goto l
	}
	G = r
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	b = W
	I = X
	V = 0
o:
	bB = m.G1
	if bB == 0 {
		goto p
	}
	N = I
	s = Y
	O = Z
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	B = N
	t = s
s:
	cb = m.G1
	aG = 0
	if base.B2i32(cb == aG)|base.B2i32(G == aG) != 0 {
		goto t
	}
	C = B
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	D = C
	aH = t
w:
	cf = m.G1
	if D != 0 {
		goto x
	}
	aI = 1
y:
	if aI == 0 {
		d = c
		f = D
		goto e
	}
	Q = D
	R = aH
f:
	cg = m.G1
	if cg == 0 {
		goto z
	}
	E = c
	F = Q
A:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(G == 1) != 0 {
		goto B
	}
	aK = E
C:
	cl = m.G1
	if cl == 0 {
		U = F
		goto g
	}
	d = aK
	f = F
e:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	aL = f
E:
	U = aL
g:
	cu = m.G1
	if cu == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = a5
	u = ba
	W = a6
	X = a7
	Y = a8
	Z = a9
	goto k
h:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aP
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = O
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 24
	m.StepsLeft = e
	return 0
l:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	G = bh
	goto m
n:
	bj = m.G0
	g = bj - 96
	m.G0 = g
	l = 0
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = l
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if bk != 0 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if bl == 0 {
		goto G
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aa-10000) < 4294952583 {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = bo
	w = aa
	x = bp
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if ab&1 == 0 {
		goto I
	}
H:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	bq = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(bq)
J:
	aS = *(*int64)(unsafe.Add(a, uint32(c)))
	b = g
	I = base.B2i32(uint64(aS) < 464269060800000)
	V = aS
	goto o
a:
	goto J
I:
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(br)
	bs = base.B2i32(h < 3)
	if h < 3 {
		goto K
	}
	ac = h
L:
	ad = 306001
	bt = base.I32_div_s(ac*ad+ad, int32(10000))
	ae = w - bs
	af = 100
	bu = base.I32_div_u_s(ae*36525+172251900, af)
	ag = (ae + 4800) & 65535
	bv = base.I32_div_u_s(ag, af)
	bw = base.I32_div_u_s(ag, int32(400))
	aQ = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(x+bt+bu-bv+bw+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aQ
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if bx == 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cV = *(*float64)(unsafe.Add(a, uint32(c)+32))
	aR = base.I64_extend_i32_s(by*60000+bz*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(cV, float64(1000)), float64(0.5))) + aQ)
	*(*int64)(unsafe.Add(a, uint32(c))) = aR
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ah == 0 {
		goto a
	}
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	bA = ab&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(bA)
	*(*int64)(unsafe.Add(a, uint32(c))) = aR - base.I64_extend_i32_s(ah*60000)
	goto a
G:
	v = 1
	H = 2000
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if bm == 0 {
		h = v
		w = H
		x = v
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bn != 24 {
		h = v
		w = H
		x = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	h = v
	w = H
	x = 2
	goto c
K:
	ac = h + 12
	goto L
p:
	if I == 0 {
		goto M
	}
	if uint64(V-213014145600001) <= 18446741926323951614 {
		goto N
	}
	cO = base.I64_div_u_s(V, int64(1000))
	aF = 1900
	aX = cO
O:
	*(*int64)(unsafe.Add(a, uint32(b))) = aX - 210866760000
	m.StepsLeft = e - 1
	b8 = Fn12491(m, b, 28744780)
	a = m.M
	e = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, _consts[31]))
	N = b8
	s = base.B2i32(b9 == 0)
	O = aF
	goto q
M:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	bC = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(bC)
	U = 0
	goto g
N:
	cE = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cJ
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if bD != 0 {
		goto i
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bE == 0 {
		goto P
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)))
	if 464269060800000 <= uint64(aT) {
		goto Q
	}
	aU = base.I64_div_u_s(aT+43200000, int64(86400000))
	aj = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(aU), float64(32044.75)), float64(36524.25)))
	bG = base.I32_div_s(aj+48, int32(-4))
	ak = base.I32_wrap_i64(aU) + aj + bG + 1498
	al = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(ak), float64(-122.1)), float64(365.25)))
	bH = base.I32_div_u_s(al&32767*36525, int32(100))
	am = ak - bH
	J = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(am), float64(30.6001)))
	if J < 14 {
		goto R
	}
	an = -13
S:
	ao = an + J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(J), float64(30.6001)))
	if 2 < ao {
		goto T
	}
	ap = -4715
U:
	aq = ap + al
	ar = 8
V:
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(b+ar))) = aq
i:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if bJ == 0 {
		goto W
	}
X:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bP)
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = base.I32_rem_s(au, int32(4))
	av = bQ + 2000
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bR != 0 {
		goto b
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if bS == 0 {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aw-10000) < 4294952583 {
		goto Z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = bV
	z = aw
	A = bW
d:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ax&1 == 0 {
		goto aa
	}
Z:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	bX = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bX)
ab:
	cM = *(*int64)(unsafe.Add(a, uint32(b)))
	cN = base.I64_div_s(cM, int64(1000))
	aF = au - av + 1900
	aX = cN
	goto O
P:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294969296
	aq = 1
	ar = 16
	goto V
Q:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	bF = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bF)
	goto i
R:
	an = -1
	goto S
T:
	ap = -4716
	goto U
W:
	m.StepsLeft = e - 1
	Fn3516(m, b)
	a = m.M
	e = m.StepsLeft
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(bK)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	bM = bL & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bM)
	cK = *(*int64)(unsafe.Add(a, uint32(b)))
	cL = base.I64_rem_s(cK+43200000, int64(86400000))
	K = base.I32_wrap_i64(cL)
	bN = base.I32_div_s(K, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bN
	as = 60000
	at = base.I32_div_s(K, as)
	bO = base.I32_rem_s(base.I32_extend16_s(at), int32(60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_div(base.F64_convert_i32_s(K-at*as), float64(1000))
	goto X
b:
	goto ab
aa:
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bY)
	bZ = base.B2i32(i < 3)
	if i < 3 {
		goto ac
	}
	ay = i
ad:
	az = 306001
	b0 = base.I32_div_s(ay*az+az, int32(10000))
	aA = z - bZ
	aB = 100
	b1 = base.I32_div_u_s(aA*36525+172251900, aB)
	aC = (aA + 4800) & 65535
	b2 = base.I32_div_u_s(aC, aB)
	b3 = base.I32_div_u_s(aC, int32(400))
	aV = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(A+b0+b1-b2+b3+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if b4 == 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cW = *(*float64)(unsafe.Add(a, uint32(b)+32))
	aW = base.I64_extend_i32_s(b5*60000+b6*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(cW, float64(1000)), float64(0.5))) + aV)
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto b
	}
	aE = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+41)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aE
	b7 = ax&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(b7)
	*(*int64)(unsafe.Add(a, uint32(b))) = aW - base.I64_extend_i32_s(aD*60000)
	goto b
Y:
	y = 1
	L = 2000
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if bT == 0 {
		i = y
		z = L
		A = y
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bU != 24 {
		i = y
		z = L
		A = 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	i = y
	z = L
	A = 2
	goto d
ac:
	ay = i + 12
	goto ad
r:
	if s != 0 {
		D = N
		aH = s
		goto w
	}
	P = *(*int32)(unsafe.Add(a, _consts[32]))
	if P == 0 {
		Q = P
		R = s
		goto f
	}
	B = P
	t = b + 48
	goto s
t:
	m.StepsLeft = e - 1
	cc = m.T0[B].(func(*base.Module, int32, int32) int32)(m, b, t)
	a = m.M
	e = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aM = c
		aN = B
		aO = t
		aP = 0
		goto h
	}
	C = cc
	goto u
v:
	if C != 0 {
		Q = C
		R = t
		goto f
	}
	d = c
	f = b + 48
	goto e
x:
	aI = cf
	goto y
z:
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aJ
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	E = ch
	F = aJ
	goto A
B:
	S = 1
	m.StepsLeft = e - 1
	cj = Fn2258(m, E, 25271083, -1, S, -1)
	a = m.M
	e = m.StepsLeft
	ck = m.G1
	if ck == S {
		aM = E
		aN = F
		aO = R
		aP = S
		goto h
	}
	aK = cj
	goto C
D:
	cP = *(*int64)(unsafe.Add(a, uint32(f)))
	cQ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	cR = *(*int64)(unsafe.Add(a, uint32(f)+32))
	cS = *(*int64)(unsafe.Add(a, uint32(f)+40))
	aY = *(*int64)(unsafe.Add(a, uint32(f)+16))
	aZ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*uint32)(unsafe.Add(a, uint32(d)+20)) = uint32(aZ)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_wrap_i64(aY) + 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	cn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	co = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O + co
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cP
	cp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cp
	cT = *(*int64)(unsafe.Add(a, uint32(d)))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cr = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+41)) = uint16(cr)
	cU = base.I64_rem_s(cT, int64(1000))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_add(base.F64_mul(base.F64_convert_i64_s(cU), float64(0.001)), base.F64_convert_i32_s(cq))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(T)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = T
	ct = cs & 252
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(ct)
	aL = T
	goto E
F:
	m.G0 = b + 96
	m.StepsLeft = e
	return U
}
func Fn3657(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aZ, a0, a1, a2, a3, p, a4, a5, a6, a7, a8, a9, e, q, h int32
	var am, an, r, ba, bb, bc, bd, be, bf, bg, f, bh, bi, V, bj, c int32
	var w, bk, ao, bl, ap, bm, bn, C, bo, aq, ar, bp, W, s, bq, as int32
	var br, bs, at, D, E, bt, bu, X, au, bv, bw, av, F, bx, Y, by int32
	var bz, bA, bB, bC, G, bD, bE, bF, d, aw, ax, bG, bH, bI, bJ, bK int32
	var bL, bM, H, bN, ay, x, I, bO, az, bP, aA, bQ, bR, Z, bS, aa int32
	var bT, bU, aB, bV, aC, g, bW, bX, bY, aD, bZ, b0, b1, b2, b3, aE int32
	var aF, b4, b5, b6, ab, ac, b7, b8, b9, ca, cb, cc, J, cd, ce, cf int32
	var ad, cg, ae, ch, K, ci, cj, aG, L, ck, af, aH, aI, aJ, cl, aK int32
	var aL, aM, aN, y, N, z, cm, aO, t, A, cn, co, O, cp, cq, P int32
	var cr, cs, ct, ag, cu, cv, cw, cx, cy, aP, aQ, aR, cz, cA, Q, cB int32
	var cC, cD, cE, aS, ah, cF, aT, u, R, ai, aj, cG, cH, S, cI, cJ int32
	var T, cK, cL, cM, ak, cN, cO, cP, cQ, cR, aU, aV, aW, aX, cS, cT int32
	var al, cU, cV, cW, i, j, k, l, n, o, cX, cY, cZ, c0, c1, c2 int32
	var v, c3, c4, c5 int32
	var c6, aY, c7, U int64
	_, _, _, _ = cv, cx, cO, cQ
	B = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	e = l0
	q = l1
	h = l2
	am = B
	an = B
	r = B
g:
	ba = m.G1
	if ba == 2 {
		goto h
	}
	f = B
i:
	bh = m.G1
	if bh == 0 {
		goto j
	}
	c = am
	w = an
k:
	bk = m.G1
	if w != 0 {
		goto l
	}
	ao = 1
m:
	if ao != 0 {
		goto n
	}
	ar = w
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	s = ar
q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	D = q
	E = h
u:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	F = D
w:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	ae = F
y:
	ch = m.G1
	if ch == 0 {
		L = ae
		goto z
	}
	K = ae
c:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	aG = K
B:
	L = aG
z:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	aH = L
	aI = E
	aJ = s
D:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	aL = aH
	aM = aI
	aN = aJ
F:
	y = aL
	N = aM
	z = aN
G:
	cm = m.G1
	if cm == 0 {
		goto H
	}
	t = e
	A = r
I:
	cn = m.G1
	if cn == 0 {
		goto J
	}
	O = N
K:
	cp = m.G1
	if cp == 0 {
		goto L
	}
	P = O
M:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
	ag = P
O:
	cu = m.G1
	if cu == 0 {
		goto P
	}
	aQ = ag
Q:
	aR = aQ
R:
	cz = m.G1
	if cz == 0 {
		goto S
	}
	Q = aR
T:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
V:
	cD = m.G1
	if cD == 0 {
		goto W
	}
	aS = Q
X:
	ah = aS
Y:
	cF = m.G1
	if cF == 0 {
		goto Z
	}
	aT = t
	u = y
	R = ah
	ai = z
	aj = A
aa:
	cG = m.G1
	if cG == 0 {
		goto ab
	}
	S = aT
ac:
	cI = m.G1
	if cI == 0 {
		goto ad
	}
	T = S
ae:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
	ak = R
ag:
	cN = m.G1
	if cN == 0 {
		goto ah
	}
	aV = T
ai:
	aW = aV
	aX = ak
aj:
	cS = m.G1
	if cS == 0 {
		goto ak
	}
	al = aW
al:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 6) != 0 {
		goto am
	}
b:
	cW = m.G1
	if cW == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = a4
	q = a9
	h = a5
	am = a6
	an = a7
	r = a8
	goto g
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = o
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 24
	m.StepsLeft = b
	return
h:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	f = bg
	goto i
j:
	bi = m.G0
	V = bi - 112
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = h
	bj = *(*int32)(unsafe.Add(a, _consts[33]))
	c = V
	w = bj
	goto k
l:
	ao = bk
	goto m
n:
	bl = m.G1
	ap = 0
	if base.B2i32(bl == ap)|base.B2i32(f == ap) != 0 {
		goto ap
	}
	C = w
aq:
	bo = m.G1
	if C != 0 {
		goto ar
	}
	aq = 1
as:
	if aq == 0 {
		aH = q
		aI = h
		aJ = C
		goto D
	}
	ar = C
	goto o
ap:
	m.StepsLeft = b - 1
	bm = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		i = e
		j = q
		k = h
		l = w
		n = r
		o = 0
		goto a
	}
	C = bm
	goto aq
ar:
	aq = bo
	goto as
p:
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	s = c + 8
	goto q
r:
	m.StepsLeft = b - 1
	Fn2199(m, s, q, h)
	a = m.M
	b = m.StepsLeft
	as = 1
	br = m.G1
	if br == as {
		i = e
		j = q
		k = h
		l = s
		n = r
		o = as
		goto a
	}
	goto s
t:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = base.B2i32(at == 0)
	E = at
	goto u
v:
	if D != 0 {
		K = D
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(E+bu))) = uint8(X)
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bv = base.B2i32(au == X)
	if au == X {
		K = bv
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	av = bw & 4
	if av != 0 {
		K = av
		goto c
	}
	F = c + 8
	goto w
x:
	Y = 0
	by = m.G1
	if by == 2 {
		goto at
	}
	d = F
	aw = Y
	ax = Y
	aY = 0
au:
	bG = m.G1
	if bG == 2 {
		goto av
	}
	H = Y
aw:
	bN = m.G1
	if bN == 0 {
		goto ax
	}
	x = aw
	I = ax
	U = aY
ay:
	bO = m.G1
	if I != 0 {
		goto az
	}
	az = 1
aA:
	if az != 0 {
		goto aB
	}
	aa = x
aC:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(H == 1) != 0 {
		goto aD
	}
	aC = aa
aE:
	g = aC
aF:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto aG
	}
	if g != 0 {
		goto aH
	}
	b2 = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(b2)
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = base.B2i32(b3 == 0)
aI:
	if aE != 0 {
		goto aJ
	}
	aF = 1
aK:
	if aF != 0 {
		goto aL
	}
aM:
	b6 = m.G1
	if b6 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cg = m.G1
	if cg == 1 {
		i = e
		j = F
		k = E
		l = s
		n = r
		o = 2
		goto a
	}
	ae = ad
	goto y
at:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c6 = *(*int64)(unsafe.Add(a, uint32(G)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = bD
	aw = bF
	ax = bE
	aY = c6
	goto au
e:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ac
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(J)+12)) = U
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	ad = 0
	goto d
av:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	H = bM
	goto aw
ax:
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	x = ay
	I = base.B2i32(ay == 0)
	U = c7 + 1
	goto ay
az:
	az = bO
	goto aA
aB:
	bP = m.G1
	aA = 0
	if base.B2i32(bP == aA)|base.B2i32(H == aA) != 0 {
		goto aO
	}
	Z = x
aP:
	bS = m.G1
	if bS == 0 {
		g = Z
		goto aF
	}
	aa = Z
	goto aC
aO:
	m.StepsLeft = b - 1
	bQ = Fn2210(m, x, U)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ab = x
		ac = 0
		goto e
	}
	Z = bQ
	goto aP
aD:
	m.StepsLeft = b - 1
	bU = Fn2194(m, U)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bV = m.G1
	if bV == aB {
		ab = aa
		ac = aB
		goto e
	}
	aC = bU
	goto aE
aG:
	aE = I
	goto aI
aH:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = bY + 1
	if aD != 0 {
		goto aQ
	}
aR:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	b1 = b0 | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	ad = g
	goto d
aQ:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, g, bZ, aD)
	goto aR
aJ:
	aF = bW
	goto aK
aL:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(H == 2) != 0 {
		goto aS
	}
aT:
	goto aM
aS:
	m.StepsLeft = b - 1
	Fn2206(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		ab = g
		ac = 2
		goto e
	}
	goto aT
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	ad = g
	goto d
A:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = cj
	goto B
C:
	af = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if af == 0 {
		aT = e
		u = L
		R = af
		ai = s
		aj = r
		goto aa
	}
	y = L
	N = af
	z = e + 164
	goto G
E:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if aK == 0 {
		goto b
	}
	aL = 0
	aM = aK
	aN = e + 164
	goto F
H:
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	t = aO
	A = base.B2i32(aO == 0)
	goto I
J:
	if A != 0 {
		ah = N
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, _consts[26]))
	O = base.B2i32(co == 0)
	goto K
L:
	if O != 0 {
		aR = O
		goto R
	}
	cq = *(*int32)(unsafe.Add(a, _consts[27]))
	P = cq
	goto M
N:
	m.StepsLeft = b - 1
	cs = m.T0[P].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		i = t
		j = y
		k = P
		l = z
		n = A
		o = 3
		goto a
	}
	ag = cs
	goto O
P:
	cv = 28479688
	cw = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = cw - ag
	cx = 28479724
	cy = *(*int32)(unsafe.Add(a, _consts[29]))
	aP = cy - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = aP
	aQ = aP
	goto Q
S:
	cA = *(*int32)(unsafe.Add(a, _consts[30]))
	Q = cA
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		i = t
		j = y
		k = Q
		l = z
		n = A
		o = 4
		goto a
	}
	goto V
W:
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	aS = cE
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(ah))) = y
	goto b
ab:
	if u == 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, _consts[26]))
	S = base.B2i32(cH == 0)
	goto ac
ad:
	if S != 0 {
		aW = S
		aX = R
		goto aj
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[27]))
	T = cJ
	goto ae
af:
	m.StepsLeft = b - 1
	cL = m.T0[T].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = T
		j = u
		k = R
		l = ai
		n = aj
		o = 5
		goto a
	}
	ak = cL
	goto ag
ah:
	cO = 28479688
	cP = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = cP - ak
	cQ = 28479724
	cR = *(*int32)(unsafe.Add(a, _consts[29]))
	aU = cR - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = aU
	aV = aU
	goto ai
ak:
	cT = *(*int32)(unsafe.Add(a, _consts[30]))
	al = cT
	goto al
am:
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = al
		j = u
		k = aX
		l = ai
		n = aj
		o = 6
		goto a
	}
	goto b
an:
	m.G0 = c + 112
	goto ao
}
func Fn3696(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aE, aF, aG, aH, aI, s, aJ, aK, aL, aM, N, j, k, l, aN int32
	var aO, aP, aQ, aR, aS, aT, d, aU, n, aV, aW, t, aX, W, aY, aZ int32
	var X, a0, Y, a1, o, u, a2, a3, v, a4, a5, Z, a6, O, a7, a8 int32
	var aa, a9, ba, ab, ac, ad, ae, P, bb, bc, w, bd, be, bf, af, x int32
	var ag, bg, Q, bh, y, c, bi, ah, ai, r, z, aj, bj, bk, A, bl int32
	var bm, bn, ak, B, al, am, an, ao, ap, aq, ar, p, bo, as, q, C int32
	var bp, bq, D, br, bs, E, bt, bu, bv, R, bw, bx, by, bz, bA, at int32
	var au, av, bB, bC, F, bD, bE, G, bF, bG, H, bH, bI, I, bJ, bK int32
	var bL, S, bM, bN, aw, bO, bP, ax, ay, az, aA, T, bQ, bR, J, bS int32
	var bT, bU, aB, U, aC, aD, bV, bW, V, bX, bY, e, f, g, h, i int32
	var bZ, b0, b1, b2, b3, b4, K, b5, b6, b7 int32
	_, _, _, _, _, _ = a8, a9, bx, bz, bN, bO
	L = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	N = l0
	j = l1
	k = L
	l = L
d:
	aN = m.G1
	if aN == 2 {
		goto e
	}
	d = L
f:
	aU = m.G1
	if aU != 0 {
		goto g
	}
	n = N - 17
h:
	aV = m.G1
	if aV == 0 {
		goto i
	}
	t = n
j:
	aX = m.G1
	W = 0
	if base.B2i32(aX == W)|base.B2i32(d == W) != 0 {
		goto k
	}
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	X = t
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	o = X
	u = j
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	v = u
r:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	O = v
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	ac = O
	ad = k
v:
	ae = ac
	P = ad
w:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	w = ae
y:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
A:
	bf = m.G1
	if bf == 0 {
		goto B
	}
	af = o
	x = w
	ag = P
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
	y = af
	c = ag
E:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	ah = y
	ai = x
G:
	r = ah
	z = ai
	aj = l
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto I
	}
	A = aj
J:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
L:
	bn = m.G1
	if bn == 0 {
		goto M
	}
	an = r
	ao = z
	ap = A
N:
	aq = an
	ar = ao
	p = ap
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	q = aq
	C = ar
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	D = C
S:
	br = m.G1
	if br == 0 {
		goto T
	}
	E = D
U:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	R = E
W:
	bw = m.G1
	if bw == 0 {
		goto X
	}
	au = R
Y:
	av = au
Z:
	bB = m.G1
	if bB == 0 {
		goto aa
	}
	F = av
ab:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 5) != 0 {
		goto ac
	}
ad:
	G = F
ae:
	bF = m.G1
	if bF == 0 {
		goto af
	}
	H = q
ag:
	bH = m.G1
	if bH == 0 {
		goto ah
	}
	I = H
ai:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(d == 6) != 0 {
		goto aj
	}
	S = I
ak:
	bM = m.G1
	if bM == 0 {
		goto al
	}
	ay = S
	az = G
am:
	aA = ay
	T = az
an:
	bQ = m.G1
	if bQ == 0 {
		goto ao
	}
	J = aA
ap:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 7) != 0 {
		goto aq
	}
ar:
	bU = m.G1
	if bU == 0 {
		goto as
	}
	aB = J
	U = T
	aC = c
	aD = p
at:
	bV = m.G1
	if bV == 0 {
		goto au
	}
	V = aB
av:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 8) != 0 {
		goto aw
	}
b:
	m.StepsLeft = b
	return
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	N = aJ
	j = aM
	k = aK
	l = aL
	goto d
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = i
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = h
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	m.StepsLeft = b
	return
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	d = aT
	goto f
g:
	n = N
	goto h
i:
	switch n {
	case 0, 1, 2:
	case 3, 4:
		X = n
		goto n
	case 5, 6:
		af = n
		x = j
		ag = k
		goto C
	case 7:
		aB = n
		U = j
		aC = k
		aD = l
		goto at
	default:
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	t = aW
	goto j
k:
	m.StepsLeft = b - 1
	Fn3624(m, t)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		e = t
		f = j
		g = k
		h = l
		i = 0
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return
o:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[26]))
	o = Y
	u = base.B2i32(a1 == 0)
	goto p
q:
	if u != 0 {
		ae = u
		P = k
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[27]))
	v = a3
	goto r
s:
	m.StepsLeft = b - 1
	a5 = m.T0[v].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	Z = 1
	a6 = m.G1
	if a6 == Z {
		e = o
		f = v
		g = k
		h = l
		i = Z
		goto a
	}
	O = a5
	goto t
u:
	a8 = 28479688
	aa = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aa - O
	a9 = 28479724
	ba = *(*int32)(unsafe.Add(a, _consts[29]))
	ab = ba - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = ab
	ac = ab
	ad = aa
	goto v
x:
	bc = *(*int32)(unsafe.Add(a, _consts[30]))
	w = bc
	goto y
z:
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		e = o
		f = w
		g = P
		h = l
		i = 2
		goto a
	}
	goto A
B:
	m.StepsLeft = b
	return
D:
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	y = base.B2i32(bh <= 0)
	c = Q
	goto E
F:
	if y != 0 {
		aq = y
		ar = x
		p = l
		goto O
	}
	ah = c + 12
	ai = 0
	goto G
I:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	A = bk
	goto J
K:
	m.StepsLeft = b - 1
	Fn3691(m, A)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		e = r
		f = z
		g = c
		h = A
		i = 3
		goto a
	}
	goto L
M:
	ak = r + 4
	B = z + 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = base.B2i32(B < al)
	if B < al {
		r = ak
		z = B
		aj = am
		goto H
	}
	an = ak
	ao = B
	ap = am
	goto N
P:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = as
	C = base.B2i32(as == 0)
	goto Q
R:
	if C != 0 {
		G = C
		goto ae
	}
	bq = *(*int32)(unsafe.Add(a, _consts[26]))
	D = base.B2i32(bq == 0)
	goto S
T:
	if D != 0 {
		av = D
		goto Z
	}
	bs = *(*int32)(unsafe.Add(a, _consts[27]))
	E = bs
	goto U
V:
	m.StepsLeft = b - 1
	bu = m.T0[E].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		e = q
		f = E
		g = c
		h = p
		i = 4
		goto a
	}
	R = bu
	goto W
X:
	bx = 28479688
	by = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = by - R
	bz = 28479724
	bA = *(*int32)(unsafe.Add(a, _consts[29]))
	at = bA - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = at
	au = at
	goto Y
aa:
	bC = *(*int32)(unsafe.Add(a, _consts[30]))
	F = bC
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		e = q
		f = F
		g = c
		h = p
		i = 5
		goto a
	}
	goto ad
af:
	bG = *(*int32)(unsafe.Add(a, _consts[26]))
	H = base.B2i32(bG == 0)
	goto ag
ah:
	if H != 0 {
		aA = H
		T = G
		goto an
	}
	bI = *(*int32)(unsafe.Add(a, _consts[27]))
	I = bI
	goto ai
aj:
	m.StepsLeft = b - 1
	bK = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		e = I
		f = G
		g = c
		h = p
		i = 6
		goto a
	}
	S = bK
	goto ak
al:
	bN = 28479688
	aw = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aw - S
	bO = 28479724
	bP = *(*int32)(unsafe.Add(a, _consts[29]))
	ax = bP - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = ax
	ay = ax
	az = aw
	goto am
ao:
	bR = *(*int32)(unsafe.Add(a, _consts[30]))
	J = bR
	goto ap
aq:
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		e = J
		f = T
		g = c
		h = p
		i = 7
		goto a
	}
	goto ar
as:
	m.StepsLeft = b
	return
au:
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bW
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3691(m, V)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		e = V
		f = U
		g = aC
		h = aD
		i = 8
		goto a
	}
	goto b
	goto b
}
func Fn3803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, ay, az, aA, aB, aC, t, aD, aE, aF, aG, aH, c, e, d, ad int32
	var ae, aI, aJ, aK, aL, aM, aN, aO, h, aP, af, V, y, aQ, W, z int32
	var aR, ag, ah, aS, u, q, aT, ai, aU, aj, aV, aW, A, aX, ak, al int32
	var aY, am, aZ, a0, B, a1, a2, an, a3, i, a4, a5, a6, a7, a8, ao int32
	var k, ap, a9, aq, ba, C, D, bb, bc, bd, ar, as, at, be, f, r int32
	var E, bf, bg, v, bh, bi, bj, j, bk, bl, F, bm, bn, bo, X, bp int32
	var bq, br, Y, bs, bt, bu, Z, bv, G, au, aa, bw, bx, H, by, bz int32
	var bA, I, bB, av, J, w, K, bC, bD, L, aw, bE, bF, bG, s, N int32
	var O, g, bH, bI, bJ, ab, ac, P, bK, l, n, o, p, bL, bM, bN int32
	var bO, bP, bQ, x, bR, bS, bT int32
	var Q, R, S, T, ax int64
	_, _ = bq, bt
	U = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	c = l0
	e = l1
	d = l2
	ad = U
	ae = U
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	h = U
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	V = ad
	y = ae
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	u = V
	q = y
m:
	aT = m.G1
	if u != 0 {
		goto n
	}
	ai = 1
o:
	if ai != 0 {
		goto p
	}
	al = u
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
	B = al
s:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	i = B
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	k = i
	ap = q
w:
	a9 = m.G1
	if a9 == 0 {
		goto x
	}
	C = c
	D = ap
y:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
A:
	bd = m.G1
	if bd == 0 {
		ab = e
		ac = d
		P = k
		goto e
	}
	ar = C
	as = k
	at = D
B:
	be = m.G1
	if be == 0 {
		goto C
	}
D:
	f = ar
	r = as
	E = at
b:
	bf = m.G1
	if bf == 0 {
		goto E
	}
	v = E
F:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	j = r
H:
	bk = m.G1
	if bk == 0 {
		goto I
	}
	F = v
J:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	X = F
L:
	bp = m.G1
	if bp == 0 {
		goto M
	}
	G = f
	au = j
	aa = X
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	H = au
P:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
	I = H
R:
	bB = m.G1
	if I != 0 {
		goto S
	}
	av = 1
T:
	if av == 0 {
		s = G
		N = e
		O = d
		g = I
		goto c
	}
	J = G
	w = I
	K = aa
d:
	bC = m.G1
	bD = m.G1
	if bD != 0 {
		goto U
	}
	L = base.B2i32(d == 0)
V:
	if L != 0 {
		goto W
	}
	aw = 1
X:
	if aw != 0 {
		goto Y
	}
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	s = L
	N = e
	O = d
	g = w
c:
	bH = m.G1
	if bH == 0 {
		goto ab
	}
ac:
	ab = N
	ac = O
	P = g
e:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aD
	e = aH
	d = aE
	ad = aF
	ae = aG
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = p
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = o
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	m.StepsLeft = b
	return 0
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	h = aO
	goto i
j:
	af = *(*int32)(unsafe.Add(a, uint32(c)+100))
	V = af
	y = base.B2i32(af == 0)
	goto k
l:
	if y == 0 {
		goto ae
	}
	ah = y
af:
	aS = *(*int32)(unsafe.Add(a, _consts[33]))
	u = aS
	q = ah
	goto m
ae:
	W = *(*int32)(unsafe.Add(a, uint32(c)+96))
	z = V
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if aR == W {
		k = z
		ap = W
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ag != 0 {
		z = ag
		goto ag
	}
	ah = W
	goto af
n:
	ai = aT
	goto o
p:
	aU = m.G1
	aj = 0
	if base.B2i32(aU == aj)|base.B2i32(h == aj) != 0 {
		goto ah
	}
	A = u
ai:
	aX = m.G1
	if A != 0 {
		goto aj
	}
	ak = 1
ak:
	if ak == 0 {
		J = c
		w = A
		K = q
		goto d
	}
	al = A
	goto q
ah:
	m.StepsLeft = b - 1
	aV = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		l = c
		n = u
		o = q
		p = 0
		goto a
	}
	A = aV
	goto ai
aj:
	ak = aX
	goto ak
r:
	am = *(*int32)(unsafe.Add(a, _consts[26]))
	aZ = base.B2i32(am == 0)
	if am == 0 {
		G = c
		au = aZ
		aa = q
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[34]))
	B = a0
	goto s
t:
	m.StepsLeft = b - 1
	a2 = m.T0[B].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	an = 1
	a3 = m.G1
	if a3 == an {
		l = c
		n = B
		o = q
		p = an
		goto a
	}
	i = a2
	goto u
v:
	a5 = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(a5) <= 15 {
		goto al
	}
am:
	Q = *(*int64)(unsafe.Add(a, _consts[36]))
	a6 = base.B2i32(Q <= 0)
	if Q <= 0 {
		f = c
		r = i
		E = a6
		goto b
	}
	R = base.I64_extend_i32_s(i)
	S = int64(*(*uint32)(unsafe.Add(a, _consts[28])))
	a7 = base.B2i32(S < Q-R)
	if S < Q-R {
		ar = c
		as = i
		at = a7
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 1
	T = *(*int64)(unsafe.Add(a, _consts[38]))
	a8 = base.B2i32(T == 0)
	if T == 0 {
		f = c
		r = i
		E = a8
		goto b
	}
	ao = base.B2i32(S < T-R)
	if S < T-R {
		f = c
		r = i
		E = ao
		goto b
	}
	J = c
	w = i
	K = ao
	goto d
al:
	*(*int32)(unsafe.Add(a, _consts[35])) = 16
	goto am
x:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aq == 0 {
		ab = e
		ac = d
		P = k
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	C = ba
	D = aq
	goto y
z:
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		l = C
		n = k
		o = D
		p = 2
		goto a
	}
	goto A
C:
	*(*int32)(unsafe.Add(a, _consts[37])) = 0
	goto D
E:
	bg = *(*int32)(unsafe.Add(a, _consts[39]))
	v = bg
	goto F
G:
	m.StepsLeft = b - 1
	bi = m.T0[v].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = f
		n = r
		o = v
		p = 3
		goto a
	}
	j = bi
	goto H
I:
	if j == 0 {
		J = f
		w = j
		K = v
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, _consts[27]))
	F = bl
	goto J
K:
	m.StepsLeft = b - 1
	bn = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		l = f
		n = j
		o = F
		p = 4
		goto a
	}
	X = bn
	goto L
M:
	bq = 28479688
	br = *(*int32)(unsafe.Add(a, _consts[28]))
	Y = br + X
	*(*int32)(unsafe.Add(a, _consts[28])) = Y
	bs = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(bs) < uint32(Y) {
		goto an
	}
ao:
	bt = 28479724
	bu = *(*int32)(unsafe.Add(a, _consts[29]))
	Z = bu + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = Z
	bv = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(Z) <= uint32(bv) {
		s = f
		N = e
		O = d
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = Z
	s = f
	N = e
	O = d
	g = j
	goto c
an:
	*(*int32)(unsafe.Add(a, _consts[40])) = Y
	goto ao
O:
	bx = *(*int32)(unsafe.Add(a, _consts[39]))
	H = bx
	goto P
Q:
	m.StepsLeft = b - 1
	bz = m.T0[H].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		l = G
		n = H
		o = aa
		p = 5
		goto a
	}
	I = bz
	goto R
S:
	av = bB
	goto T
U:
	L = J
	goto V
W:
	aw = bC
	goto X
Y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 6) != 0 {
		goto ap
	}
aq:
	goto Z
ap:
	m.StepsLeft = b - 1
	m.T0[d].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		l = L
		n = w
		o = K
		p = 6
		goto a
	}
	goto aq
aa:
	m.StepsLeft = b
	return 7
ab:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(g))) = ax
	bI = *(*int32)(unsafe.Add(a, uint32(s)+96))
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+100))
	*(*int32)(unsafe.Add(a, uint32(s)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bJ
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ac
	m.StepsLeft = b
	return 0
}
func Fn4065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bD, bE, bF, bG, bH, d, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var l, j, c, ai, aQ, aj, aR, aS, n, bR, bS, bT, bU, bV, bW, bX int32
	var o, bY, bZ, aT, aU, b0, aV, i, C, p, b1, D, b2, b3, aW, ak int32
	var aX, b4, b5, E, F, q, G, b6, H, b7, aY, al, b8, aZ, r, b9 int32
	var ca, cb, cc, cd, s, ce, cf, cg, ch, ci, t, k, a0, a1, am, cj int32
	var ck, cl, cm, cn, co, cp, I, cq, cr, a2, cs, ct, an, f, cu, J int32
	var cv, a3, cw, cx, K, cy, cz, L, cA, cB, a4, cC, ao, cD, cE, cF int32
	var ap, aq, ar, cG, a5, cH, cI, cJ, as, at, au, av, aw, cK, cL, cM int32
	var cN, cO, cP, u, cQ, cR, cS, cT, cU, a6, a7, a8, v, N, a9, O int32
	var w, ba, cV, bb, cW, cX, bc, cY, bd, ax, x, P, y, cZ, ay, c0 int32
	var c1, Q, c2, be, bf, c3, bg, az, aA, R, bh, aB, c4, c5, bi, bj int32
	var z, bk, bl, S, bm, T, A, bn, c6, aC, c7, c8, bo, c9, U, B int32
	var V, W, da, db, dc, X, dd, bp, bq, de, aD, br, aE, aF, bs, bt int32
	var bu, df, bv, dg, dh, di, dj, dk, aG, dl, dm, dn, Y, aH, aI, do int32
	var dp, dq, dr, ds, dt, du, aJ, dv, bw, dw, dx, aK, dy, bx, dz, dA int32
	var by, bz, dB, dC, dD, dE, dF, dG, aL, dH, dI, dJ, dK, dL, aM, aN int32
	var dM, dN, aO, bA, dO, aP, dP, bB, Z, dQ, bC, g, dR, aa, ab, ac int32
	var ad, ae, af, ag, ah, dS, dT, dU, dV, dW, dX, e, dY, dZ, d0 int32
	_ = cH
	h = 0
	bD = m.G1
	if bD == 2 {
		goto j
	}
	l = l0
	j = l1
	c = l2
	ai = h
	aQ = h
	aj = h
	aR = h
	aS = h
	n = h
k:
	bR = m.G1
	if bR == 2 {
		goto l
	}
	o = h
m:
	bY = m.G1
	if bY == 0 {
		goto n
	}
	i = aQ
	C = aR
	p = aS
o:
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	E = l
	F = ai
	q = aj
	G = C
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	H = E
s:
	b7 = m.G1
	if H != 0 {
		goto t
	}
	aY = 1
u:
	al = 0
	b8 = m.G1
	if base.B2i32(b8 == al)|base.B2i32(o == al) != 0 {
		goto v
	}
	aZ = al
w:
	if aZ != 0 {
		goto x
	}
y:
	cU = m.G1
	if cU == 0 {
		goto z
	}
	a7 = F
	a8 = i
	v = G
	N = n
A:
	a9 = H
	O = a7
	w = a8
	ba = q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto C
	}
	ax = a9
	x = O
	P = w
	y = ba
D:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(o == 1) != 0 {
		goto E
	}
	Q = ax
F:
	c2 = m.G1
	if c2 == 0 {
		goto G
	}
	bf = Q
H:
	c3 = m.G1
	if c3 == 0 {
		Z = x
		goto c
	}
	bg = bf
	az = x
	aA = P
	R = y
	bh = v
	aB = N
I:
	c4 = m.G1
	if c4 == 0 {
		goto J
	}
	bj = bg
	z = j
	bk = az
	bl = aA
	S = bh
K:
	bm = bj
	T = bk
	A = bl
	bn = R
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = m.G1
	if c6 == 0 {
		goto M
	}
	U = bm
	B = T
	V = A
	W = bn
N:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(o == 2) != 0 {
		goto O
	}
	X = U
P:
	dd = m.G1
	if dd == 0 {
		goto Q
	}
	bq = X
R:
	de = m.G1
	if de == 0 {
		Z = B
		goto c
	}
	aD = bq
	br = z
	aE = B
	aF = V
	bs = W
	bt = S
	bu = aB
S:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(o == 3) != 0 {
		goto T
	}
U:
	dL = m.G1
	if dL == 0 {
		goto V
	}
	aM = aE
	aN = aF
W:
	dM = m.G1
	if dM == 0 {
		goto X
	}
	Z = aM
c:
	dQ = m.G1
	if dQ != 0 {
		goto Y
	}
	bC = 6
Z:
	g = bC
a:
	dR = m.G1
	if dR == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 36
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
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = bI
	j = bQ
	c = bJ
	ai = bK
	aQ = bL
	aj = bM
	aR = bN
	aS = bO
	n = bP
	goto k
b:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = ah
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ag
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 36
	m.StepsLeft = b
	return 0
l:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	o = bX
	goto m
n:
	bZ = m.G0
	aT = bZ - 16
	m.G0 = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&8192 != 0 {
		goto ab
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aV = b0
ac:
	i = aV
	C = base.B2i32(2 <= uint32(l))
	p = aT
	goto o
ab:
	aV = int32(uint32(aU)>>15) & 127
	goto ac
p:
	if C != 0 {
		aD = l
		br = j
		aE = ai
		aF = i
		bs = aj
		bt = C
		bu = n
		goto S
	}
	D = 0
	b2 = base.B2i32(i == D)
	if i == D {
		g = D
		goto a
	}
	b3 = m.G0
	aW = 16
	ak = b3 - aW
	m.G0 = ak
	m.StepsLeft = b - 1
	aX = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aX
	b4 = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	m.StepsLeft = b - 1
	b5 = Fn10719(m, b4)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + aW
	E = base.B2i32(l == 0)
	F = D
	q = base.B2i32(b5 != 0)
	G = b2
	goto q
r:
	if E != 0 {
		bg = E
		az = F
		aA = i
		R = q
		bh = G
		aB = n
		goto I
	}
	H = base.B2i32(q == 0)
	goto s
t:
	aY = b7
	goto u
v:
	aZ = aY
	goto w
x:
	r = 0
	b9 = m.G1
	if b9 == 2 {
		goto ad
	}
	t = 25288400
	k = r
	a0 = r
	a1 = r
	am = r
ae:
	cj = m.G1
	if cj == 2 {
		goto af
	}
	I = r
ag:
	cq = m.G1
	if cq == 0 {
		goto ah
	}
	an = a0
	f = a1
ai:
	cu = m.G1
	if cu == 0 {
		goto aj
	}
	J = an
ak:
	cv = m.G1
	a3 = 0
	if base.B2i32(cv == a3)|base.B2i32(I == a3) != 0 {
		goto al
	}
	K = J
am:
	cy = m.G1
	if cy == 0 {
		goto an
	}
	L = am
ao:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(I == 1) != 0 {
		goto ap
	}
	ao = k
aq:
	cD = m.G1
	if cD == 0 {
		goto ar
	}
	ap = t
	aq = ao
	ar = K
as:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(I == 2) != 0 {
		goto at
	}
e:
	cJ = m.G1
	if cJ == 0 {
		goto au
	}
f:
	cT = m.G1
	if cT == 1 {
		aa = H
		ab = j
		ac = F
		ad = i
		ae = q
		af = G
		ag = n
		ah = 0
		goto b
	}
	goto y
ad:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 20
	cd = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = ce
	k = ci
	a0 = cf
	a1 = cg
	am = ch
	goto ae
d:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aw
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = av
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
	goto f
af:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	I = cp
	goto ag
ah:
	cr = m.G0
	a2 = cr - 16
	m.G0 = a2
	m.StepsLeft = b - 1
	cs = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	an = base.B2i32(ct == 2)
	f = a2
	goto ai
aj:
	if an != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	J = f + 8
	goto ak
al:
	m.StepsLeft = b - 1
	cw = Fn11036(m, J)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		as = t
		at = k
		au = J
		av = am
		aw = 0
		goto d
	}
	K = cw
	goto am
an:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = cz
	goto ao
ap:
	m.StepsLeft = b - 1
	cB = Fn4987(m, 0, K, L, t, k)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cC = m.G1
	if cC == a4 {
		as = t
		at = k
		au = K
		av = L
		aw = a4
		goto d
	}
	ao = cB
	goto aq
ar:
	cE = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao
	cF = *(*int32)(unsafe.Add(a, _consts[43]))
	ap = cE
	aq = cF
	ar = f + 12
	goto as
at:
	a5 = 1
	m.StepsLeft = b - 1
	cH = Fn10891(m, ap, aq, a5, ar)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == a5 {
		as = ap
		at = aq
		au = ar
		av = L
		aw = 2
		goto d
	}
	goto e
au:
	m.G0 = f + 16
	goto f
z:
	a6 = 0
	a7 = a6
	a8 = a6
	v = c + 12
	N = c + 20
	goto A
C:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&8192 == 0 {
		goto av
	}
	if uint32(w) < uint32(int32(uint32(bb)>>15)&127) {
		bc = v
		goto g
	}
	g = 0
	goto a
g:
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+O)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	ax = bd
	x = O + 4
	P = w + 1
	y = cY
	goto D
aw:
	cX = *(*int32)(unsafe.Add(a, uint32(N)))
	bc = cX
	goto g
av:
	cW = *(*int32)(unsafe.Add(a, uint32(v)))
	if w < cW {
		goto aw
	}
	g = 0
	goto a
E:
	ay = 1
	m.StepsLeft = b - 1
	c0 = Fn10772(m, y, 141, ay, p)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == ay {
		aa = ax
		ab = j
		ac = x
		ad = P
		ae = y
		af = v
		ag = N
		ah = ay
		goto b
	}
	Q = c0
	goto F
G:
	be = base.B2i32(Q&-3 == 0)
	if Q&-3 == 0 {
		a9 = be
		O = x
		w = P
		ba = y
		goto B
	}
	bf = be
	goto H
J:
	c5 = base.B2i32(R == 0)
	if R == 0 {
		aM = az
		aN = aA
		goto W
	}
	bi = 0
	bj = c5
	z = c + 12
	bk = bi
	bl = bi
	S = c + 20
	goto K
M:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&8192 == 0 {
		goto ax
	}
	if uint32(A) < uint32(int32(uint32(aC)>>15)&127) {
		bo = z
		goto h
	}
	g = 0
	goto a
h:
	c9 = *(*int32)(unsafe.Add(a, uint32(bo+T)))
	U = c9
	B = T + 4
	V = A + 1
	W = aC
	goto N
ay:
	c8 = *(*int32)(unsafe.Add(a, uint32(S)))
	bo = c8
	goto h
ax:
	c7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if A < c7 {
		goto ay
	}
	g = 0
	goto a
O:
	m.StepsLeft = b - 1
	db = Fn10971(m, U)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aa = U
		ab = z
		ac = B
		ad = V
		ae = W
		af = S
		ag = aB
		ah = 2
		goto b
	}
	X = db
	goto P
Q:
	bp = base.B2i32(X&-3 == 0)
	if X&-3 == 0 {
		bm = bp
		T = B
		A = V
		bn = W
		goto L
	}
	bq = bp
	goto R
T:
	bv = 0
	dg = m.G1
	if dg == 2 {
		goto az
	}
	Y = aD
	aH = bv
	aI = 1
aA:
	do = m.G1
	if do == 2 {
		goto aB
	}
	aJ = bv
aC:
	dv = m.G1
	bw = 0
	if base.B2i32(dv == bw)|base.B2i32(aJ == bw) != 0 {
		goto aD
	}
	aK = Y
aE:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(aJ == 1) != 0 {
		goto aF
	}
aG:
	dA = m.G1
	if dA == 0 {
		goto aH
	}
aI:
	dK = m.G1
	if dK == 1 {
		aa = aD
		ab = br
		ac = aE
		ad = aF
		ae = bs
		af = bt
		ag = bu
		ah = 3
		goto b
	}
	goto U
az:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aG)))
	dm = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	Y = dl
	aH = dm
	aI = dn
	goto aA
i:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bz
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = by
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aI
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	goto aI
aB:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	aJ = du
	goto aC
aD:
	m.StepsLeft = b - 1
	dw = Fn10738(m, Y, aH, aI)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		by = Y
		bz = 0
		goto i
	}
	aK = dw
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5150(m, aK)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dz = m.G1
	if dz == bx {
		by = aK
		bz = bx
		goto i
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if aN <= 0 {
		g = aM
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = 0
	bA = aN
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dN&8192 == 0 {
		goto aK
	}
	aP = c + 12
aL:
	dP = *(*int32)(unsafe.Add(a, uint32(aO+aP)))
	if dP&-3 != 0 {
		Z = aP
		goto c
	}
	bB = bA - 1
	if bB != 0 {
		aO = aO + 4
		bA = bB
		goto aJ
	}
	g = 0
	goto a
aK:
	dO = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aP = dO
	goto aL
Y:
	bC = Z
	goto Z
aa:
	m.G0 = p + 16
	m.StepsLeft = b
	return g
}
func Fn5076(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aU, aV, aW, aX, aY, p, aZ, a0, a1, a2, a3, a4, a5, c, d int32
	var at, q, r, au, s, a6, a7, a8, a9, ba, bb, bc, f, bd, be, av int32
	var B, C, bf, aw, bg, ax, bh, bi, D, bj, bk, ay, az, aA, aB, t int32
	var ae, u, bl, E, bm, aC, af, ag, ah, bn, aD, bo, bp, F, aE, bq int32
	var aF, br, G, bs, aG, aH, H, ai, e, g, bt, U, aj, ak, bu, bv int32
	var bw, al, bx, aI, by, V, bz, am, y, W, I, bA, an, ao, bB, bC int32
	var ap, bD, aJ, aq, v, o, bE, bF, bG, bH, aK, z, X, bI, bJ, Y int32
	var Z, aa, ab, ac, bK, J, K, L, N, O, bL, bM, bN, A, P, Q int32
	var R, S, bO, bP, bQ, aL, aM, aN, aO, aP, bR, bS, aQ, T, ad, bT int32
	var aR, ar, bU, aS, aT, as, bV, bW, bX, h, i, j, k, l, n, bY int32
	var bZ, b0, b1, b2, b3, w, b4, b5, b6 int32
	x = 0
	aU = m.G1
	if aU == 2 {
		goto i
	}
	c = l0
	d = l1
	at = x
	q = x
	r = x
	au = x
	s = x
j:
	a6 = m.G1
	if a6 == 2 {
		goto k
	}
	f = x
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	B = at
	C = au
n:
	bf = m.G1
	if B != 0 {
		goto o
	}
	aw = 1
p:
	if aw == 0 {
		Y = d
		Z = B
		aa = q
		ab = r
		ac = s
		goto c
	}
	bg = m.G1
	ax = 0
	if base.B2i32(bg == ax)|base.B2i32(f == ax) != 0 {
		goto q
	}
	D = B
r:
	bj = m.G1
	if bj == 0 {
		goto s
	}
	aB = D
	t = q
	ae = r
	u = s
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	ag = aB
	ah = ae
v:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	F = ag
	aE = ah
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	H = F
	ai = t
	e = aE
	g = u
B:
	bt = m.G1
	if bt == 0 {
		goto C
	}
	ak = ai
D:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	bw = m.G1
	if bw == 0 {
		goto G
	}
	al = ak
H:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	y = d
	W = H
	I = al
J:
	bA = m.G1
	if bA == 0 {
		goto K
	}
	ao = W
L:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	ap = ao
g:
	bD = m.G1
	if bD == 0 {
		goto O
	}
	v = ap
	o = I
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
R:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
d:
	bH = m.G1
	if bH == 0 {
		goto T
	}
	X = y
U:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
W:
	Y = X
	Z = v
	aa = o
	ab = e
	ac = g
c:
	bK = m.G1
	if bK == 0 {
		goto X
	}
	J = Y
	K = Z
	L = aa
	N = ab
	O = ac
e:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 6) != 0 {
		goto Y
	}
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	A = J
	P = K
	Q = L
	R = N
	S = O
f:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 7) != 0 {
		goto ab
	}
ac:
	bQ = m.G1
	if bQ == 0 {
		goto ad
	}
	aL = A
	aM = P
	aN = Q
	aO = R
	aP = S
ae:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	as = aL
ag:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 8) != 0 {
		goto ah
	}
ai:
	bX = m.G1
	if bX == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 28
	aY = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aZ
	d = a5
	at = a0
	q = a1
	r = a2
	au = a3
	s = a4
	goto j
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = n
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 28
	m.StepsLeft = b
	return 0
k:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	f = bc
	goto l
m:
	be = m.G0
	av = be - 16
	m.G0 = av
	B = base.B2i32(c == d)
	C = av
	goto n
o:
	aw = bf
	goto p
q:
	m.StepsLeft = b - 1
	bh = Fn7532(m, c, d)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		h = d
		i = B
		j = q
		k = r
		l = s
		n = 0
		goto a
	}
	D = bh
	goto r
s:
	if c == 0 {
		J = d
		K = D
		L = q
		N = r
		O = s
		goto e
	}
	if c&3 != 0 {
		J = d
		K = D
		L = q
		N = r
		O = s
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk&31 != 12 {
		J = d
		K = D
		L = q
		N = r
		O = s
		goto e
	}
	ay = c + 16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = az & -2
	aB = ay
	t = az
	ae = aA
	u = aA
	goto t
u:
	E = ae
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = base.B2i32(E == 27747696)
	if E == 27747696 {
		F = bm
		aE = E
		goto z
	}
	aC = E + 52
	af = *(*int32)(unsafe.Add(a, uint32(aC)))
	if af != 0 {
		E = af
		goto ak
	}
	ag = aC
	ah = af
	goto v
w:
	m.StepsLeft = b - 1
	Fn5019(m, u, 27747696)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bo = m.G1
	if bo == aD {
		h = d
		i = ag
		j = t
		k = ah
		l = u
		n = aD
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aF = c + 20
	if t&1 == 0 {
		goto al
	}
	G = aF
am:
	if d == 0 {
		A = d
		P = F
		Q = t
		R = G
		S = u
		goto f
	}
	if d&3 != 0 {
		A = d
		P = F
		Q = t
		R = G
		S = u
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&31 != 12 {
		A = d
		P = F
		Q = t
		R = G
		S = u
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	H = aH
	ai = aH
	e = G
	g = aG
	goto B
al:
	br = *(*int32)(unsafe.Add(a, uint32(aF)))
	G = br
	goto am
C:
	U = ai
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 27747696 {
		al = U
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aj != 0 {
		U = aj
		goto an
	}
	ak = aj
	goto D
E:
	m.StepsLeft = b - 1
	Fn5019(m, H, 27747696)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		h = d
		i = H
		j = ak
		k = e
		l = g
		n = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aI = d + 20
	if g&1 == 0 {
		goto ao
	}
	V = aI
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if bz != 2 {
		aL = V
		aM = H
		aN = al
		aO = e
		aP = g
		goto ae
	}
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	y = V
	W = base.B2i32(am == 0)
	I = am
	goto J
ao:
	by = *(*int32)(unsafe.Add(a, uint32(aI)))
	V = by
	goto ap
K:
	if W != 0 {
		ap = W
		goto g
	}
	an = I & 3
	if an != 0 {
		ap = an
		goto g
	}
	ao = an
	goto L
M:
	m.StepsLeft = b - 1
	Fn5546(m, c, I)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = y
		i = ao
		j = I
		k = e
		l = g
		n = 3
		goto a
	}
	goto N
O:
	aJ = 4
	aq = *(*int32)(unsafe.Add(a, uint32(y+aJ)))
	*(*int32)(unsafe.Add(a, uint32(e+aJ))) = aq
	v = base.B2i32(aq == 0)
	o = aq
	goto P
Q:
	if v != 0 {
		goto d
	}
	if o&3 != 0 {
		goto d
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5546(m, c, o)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		h = y
		i = v
		j = o
		k = e
		l = g
		n = 4
		goto a
	}
	goto d
T:
	aK = 8
	z = *(*int32)(unsafe.Add(a, uint32(y+aK)))
	*(*int32)(unsafe.Add(a, uint32(e+aK))) = z
	if z == 0 {
		Y = z
		Z = v
		aa = o
		ab = e
		ac = g
		goto c
	}
	if z&3 != 0 {
		Y = z
		Z = v
		aa = o
		ab = e
		ac = g
		goto c
	}
	X = z
	goto U
V:
	m.StepsLeft = b - 1
	Fn5546(m, c, X)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		h = X
		i = v
		j = o
		k = e
		l = g
		n = 5
		goto a
	}
	goto W
X:
	m.G0 = C + 16
	m.StepsLeft = b
	return c
Y:
	m.StepsLeft = b - 1
	Fn5020(m, c, 25247898)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		h = J
		i = K
		j = L
		k = N
		l = O
		n = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn5020(m, A, 25247898)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		h = A
		i = P
		j = Q
		k = R
		l = S
		n = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bS = *(*int32)(unsafe.Add(a, _consts[44]))
	if c == 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	T = c + 4
b:
	ad = *(*int32)(unsafe.Add(a, uint32(T)))
	if ad == 0 {
		goto aq
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if bT&8220 != 0 {
		goto ar
	}
	aS = ad
as:
	aT = aS
at:
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	as = bS
	goto ag
h:
	switch c {
	case 0:
		T = 28505444
		goto b
	default:
	case 2:
		goto au
	case 6:
		goto av
	}
	if c&1 != 0 {
		goto aw
	}
	aQ = 28506972
ax:
	T = aQ
	goto b
av:
	T = 28505440
	goto b
au:
	T = 28505436
	goto b
aw:
	aQ = 28505372
	goto ax
aq:
	aT = 0
	goto at
ar:
	aR = ad
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aR+20)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if bU&8220 != 0 {
		aR = ar
		goto ay
	}
	aS = ar
	goto as
ah:
	m.StepsLeft = b - 1
	Fn4979(m, as, 25385898, C)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		h = as
		i = aM
		j = aN
		k = aO
		l = aP
		n = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bj, bk, bl, bm, bn, e, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var i, c, d, ay, K, az, y, aA, X, bx, by, bz, bA, bB, bC, bD int32
	var f, bE, aB, Y, bF, L, z, C, bG, aC, bH, aD, bI, bJ, Z, bK int32
	var g, bL, bM, D, bN, aE, bO, bP, aF, bQ, aa, bR, j, bS, aG, E int32
	var F, bT, aH, aI, N, A, G, aJ, aK, bU, aL, B, O, bV, aM, ab int32
	var ac, ad, bW, aN, bX, bY, bZ, b0, b1, ae, b2, b3, b4, H, af, aO int32
	var b5, b6, b7, b8, b9, ca, cb, ag, cc, cd, P, aP, ce, aQ, aR, cf int32
	var cg, ch, ci, ah, cj, aS, ck, cl, aT, aU, cm, cn, co, cp, cq, cr int32
	var ai, cs, ct, cu, cv, cw, v, cx, w, cy, cz, Q, cA, cB, cC, R int32
	var cD, aV, aj, aW, aX, cE, aY, aZ, a0, I, a1, x, a2, cF, cG, S int32
	var T, cH, a3, cI, cJ, a4, cK, cL, U, J, cM, a5, cN, cO, ak, cP int32
	var a6, al, a7, a8, cQ, cR, a9, am, an, ao, ap, aq, cS, cT, V, cU int32
	var cV, cW, ar, ba, bb, bc, bd, be, cX, cY, cZ, c0, c1, c2, as, c3 int32
	var c4, c5, W, at, au, c6, c7, c8, c9, da, db, dc, av, dd, bf, de int32
	var df, aw, dg, bg, dh, di, bh, bi, dj, dk, dl, dm, dn, do, ax, dp int32
	var dq, dr, ds, dt, k, l, n, o, p, q, r, s, t, du, dv, dw int32
	var dx, dy, dz, h, dA, dB, dC int32
	u = 0
	bj = m.G1
	if bj == 2 {
		goto f
	}
	i = l0
	c = l1
	d = l2
	ay = u
	K = u
	az = u
	y = u
	aA = u
	X = u
g:
	bx = m.G1
	if bx == 2 {
		goto h
	}
	f = u
i:
	bE = m.G1
	if bE == 0 {
		goto j
	}
	L = ay
	z = az
	C = aA
k:
	bG = m.G1
	if C != 0 {
		goto l
	}
	aC = 1
m:
	if aC != 0 {
		goto n
	}
	g = C
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	D = X
q:
	bN = m.G1
	if D != 0 {
		goto r
	}
	aE = 1
s:
	if aE != 0 {
		goto t
	}
	j = D
u:
	bS = m.G1
	if bS == 0 {
		goto v
	}
	E = L
	F = K
w:
	bT = m.G1
	if bT == 0 {
		goto x
	}
	aH = d
	aI = E
y:
	N = i
	A = aH
	G = aI
	aJ = F
	aK = y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto A
	}
	B = aJ
	O = aK
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	ad = O
D:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	cw = m.G1
	if cw == 0 {
		goto G
	}
	v = ad
H:
	cx = m.G1
	if cx != 0 {
		goto I
	}
	w = base.B2i32(v&8192 == 0)
J:
	cy = m.G1
	if cy == 0 {
		goto K
	}
	Q = N
L:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	cC = m.G1
	if cC == 0 {
		goto O
	}
	R = Q
P:
	cD = m.G1
	if cD == 0 {
		goto Q
	}
	aW = A
	aX = G
R:
	cE = m.G1
	if cE == 0 {
		goto S
	}
	aZ = c
	a0 = aW
T:
	I = R
	a1 = aZ
	x = a0
	a2 = aX
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF == 0 {
		goto V
	}
	S = a1
	T = a2
W:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	a4 = S
Y:
	cK = m.G1
	if cK == 0 {
		goto Z
	}
	U = a4
	J = T
aa:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	ak = U
ac:
	cP = m.G1
	if cP == 0 {
		goto ad
	}
	a7 = I
	a8 = x
ae:
	cQ = m.G1
	if cQ == 0 {
		goto af
	}
	a9 = a7
	am = ak
	an = a8
	ao = J
	ap = w
	aq = v
ag:
	cS = m.G1
	if cS == 0 {
		goto ah
	}
	V = a9
ai:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
ak:
	cW = m.G1
	if cW == 0 {
		goto al
	}
	ar = V
	ba = am
	bb = an
	bc = ao
	bd = ap
	be = aq
am:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
ao:
	dt = m.G1
	if dt == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 36
	bn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = bo
	c = bw
	d = bp
	ay = bq
	K = br
	az = bs
	y = bt
	aA = bu
	X = bv
	goto g
a:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = t
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = s
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 36
	m.StepsLeft = b
	return 0
h:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	f = bD
	goto i
j:
	aB = m.G0
	Y = aB - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = d
	bF = *(*int32)(unsafe.Add(a, _consts[45]))
	L = aB
	z = Y
	C = bF
	goto k
l:
	aC = bG
	goto m
n:
	bH = m.G1
	aD = 0
	if base.B2i32(bH == aD)|base.B2i32(f == aD) != 0 {
		goto aq
	}
	Z = C
ar:
	bK = m.G1
	if bK == 0 {
		goto as
	}
at:
	g = Z
	goto o
aq:
	m.StepsLeft = b - 1
	bI = Fn9884(m, 25197763, 15)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		k = i
		l = c
		n = d
		o = L
		p = K
		q = y
		r = C
		s = X
		t = 0
		goto a
	}
	Z = bI
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[45])) = Z
	goto at
p:
	bM = *(*int32)(unsafe.Add(a, _consts[46]))
	D = bM
	goto q
r:
	aE = bN
	goto s
t:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 1) != 0 {
		goto au
	}
	aa = D
av:
	bR = m.G1
	if bR == 0 {
		goto aw
	}
ax:
	j = aa
	goto u
au:
	m.StepsLeft = b - 1
	bP = Fn9884(m, 25292458, 8)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bQ = m.G1
	if bQ == aF {
		k = i
		l = c
		n = d
		o = L
		p = K
		q = y
		r = g
		s = D
		t = aF
		goto a
	}
	aa = bP
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[46])) = aa
	goto ax
v:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	E = base.B2i32(aG&31 != 3)
	F = aG
	goto w
x:
	if E != 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	if F&8192 != 0 {
		a9 = i
		am = c
		an = d
		ao = E
		ap = F
		aq = y
		goto ag
	}
b:
	if i <= 0 {
		ar = i
		ba = c
		bb = d
		bc = E
		bd = F
		be = y
		goto am
	}
	aH = c
	aI = i
	goto y
A:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aL
	O = base.B2i32(aL == 0)
	goto B
C:
	if O != 0 {
		ac = O
		goto c
	}
	aM = B & 3
	if aM != 0 {
		ac = aM
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if ab&31 == 3 {
		v = ab
		goto H
	}
	ac = ab
c:
	ad = ac
	goto D
E:
	aN = 0
	bX = m.G1
	if bX == 2 {
		goto ay
	}
	H = B
	af = 3
	aO = aN
az:
	b5 = m.G1
	if b5 == 2 {
		goto aA
	}
	ag = aN
aB:
	cc = m.G1
	cd = m.G1
	if cd != 0 {
		goto aC
	}
	P = base.B2i32(H != 10)
aD:
	if P != 0 {
		goto aE
	}
	aP = 1
aF:
	if aP != 0 {
		goto aG
	}
aH:
	ch = m.G1
	if ch == 0 {
		goto aI
	}
	ah = P
aJ:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(ag == 1) != 0 {
		goto aK
	}
aL:
	cl = m.G1
	if cl == 0 {
		goto aM
	}
aN:
	cv = m.G1
	if cv == 1 {
		k = N
		l = c
		n = A
		o = G
		p = B
		q = ad
		r = g
		s = j
		t = 2
		goto a
	}
	goto F
ay:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 12
	b1 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	H = b2
	af = b3
	aO = b4
	goto az
d:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aU
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = H
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aT
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 12
	goto aN
aA:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ag = cb
	goto aB
aC:
	P = aO
	goto aD
aE:
	aP = cc
	goto aF
aG:
	ce = m.G1
	aQ = 0
	if base.B2i32(ce == aQ)|base.B2i32(ag == aQ) != 0 {
		goto aO
	}
aP:
	cg = m.G1
	if cg == 0 {
		goto aQ
	}
	goto aH
aO:
	aR = 0
	m.StepsLeft = b - 1
	Fn5009(m, 25280444, aR)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aT = P
		aU = aR
		goto d
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	ci = Fn5023(m, H)
	a = m.M
	b = m.StepsLeft
	ah = ci
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5022(m, H, ah, af)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ck = m.G1
	if ck == aS {
		aT = ah
		aU = aS
		goto d
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	w = B
	goto J
K:
	if w != 0 {
		R = N
		goto P
	}
	cz = *(*int32)(unsafe.Add(a, _consts[44]))
	Q = cz
	goto L
M:
	m.StepsLeft = b - 1
	Fn4979(m, Q, 25181805, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		k = Q
		l = c
		n = A
		o = G
		p = w
		q = v
		r = g
		s = j
		t = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aV = A + 4
	aj = G - 1
	if aj != 0 {
		N = R
		A = aV
		G = aj
		aJ = w
		aK = v
		goto z
	}
	aW = aV
	aX = aj
	goto R
S:
	aY = R<<2 + c
	aZ = aY
	a0 = aY - 4
	goto T
V:
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	S = cG
	T = z + 12
	goto W
X:
	a3 = 1
	m.StepsLeft = b - 1
	cI = Fn10856(m, S, g, a3, T)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == a3 {
		k = I
		l = S
		n = x
		o = T
		p = w
		q = v
		r = g
		s = j
		t = 4
		goto a
	}
	a4 = cI
	goto Y
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	U = cL
	J = z + 12
	goto aa
ab:
	a5 = 1
	m.StepsLeft = b - 1
	cN = Fn10856(m, U, j, a5, J)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == a5 {
		k = I
		l = U
		n = x
		o = J
		p = w
		q = v
		r = g
		s = j
		t = 5
		goto a
	}
	ak = cN
	goto ac
ad:
	a6 = x - 4
	al = I - 1
	if al != 0 {
		I = al
		a1 = ak
		x = a6
		a2 = J
		goto U
	}
	a7 = al
	a8 = a6
	goto ae
af:
	cR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.G0 = z + 16
	m.StepsLeft = b
	return cR
ah:
	cT = *(*int32)(unsafe.Add(a, _consts[44]))
	V = cT
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4979(m, V, 25286355, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		k = V
		l = am
		n = an
		o = ao
		p = ap
		q = aq
		r = g
		s = j
		t = 6
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	cY = m.G1
	if cY == 2 {
		goto aR
	}
	W = ar
	at = 1
	au = -1
aS:
	c6 = m.G1
	if c6 == 2 {
		goto aT
	}
	av = 0
aU:
	dd = m.G1
	bf = 0
	if base.B2i32(dd == bf)|base.B2i32(av == bf) != 0 {
		goto aV
	}
	aw = W
aW:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(av == 1) != 0 {
		goto aX
	}
aY:
	di = m.G1
	if di == 0 {
		goto aZ
	}
a0:
	ds = m.G1
	if ds == 1 {
		k = ar
		l = ba
		n = bb
		o = bc
		p = bd
		q = be
		r = g
		s = j
		t = 7
		goto a
	}
	goto ao
aR:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(as)))
	c4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	W = c3
	at = c4
	au = c5
	goto aS
e:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bi
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bh
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = au
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	goto a0
aT:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	av = dc
	goto aU
aV:
	m.StepsLeft = b - 1
	de = Fn10738(m, W, at, au)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		bh = W
		bi = 0
		goto e
	}
	aw = de
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5150(m, aw)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dh = m.G1
	if dh == bg {
		bh = aw
		bi = bg
		goto e
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bN, c9, da, db, dc, dd, a6, de, df, dg, bO, l, ak, dh, di, dj int32
	var dk, dl, dm, dn, d, do, dp, al, c, bP, dq, dr, ds, D, dt, bQ int32
	var du, bR, dv, dw, a7, dx, E, dy, a8, dz, dA, dB, dC, dD, F, dE int32
	var dF, dG, dH, dI, am, a9, ba, bb, bc, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, bS, bT, dR, dS, bU, dT, dU, dV, dW, dX, dY, dZ, G, d0, d1 int32
	var d2, bV, bW, d3, bd, d4, an, d5, be, d6, d7, d8, d9, ea, bX, eb int32
	var ec, ao, bY, ed, ee, ef, eg, eh, ei, ej, bZ, ek, b0, p, b1, el int32
	var em, en, b2, eo, ep, bf, eq, b3, er, es, et, eu, ev, ew, ex, b4 int32
	var ey, ez, eA, b5, eB, b6, eC, eD, eE, b7, b8, ap, g, eF, aq, eG int32
	var eH, eI, eJ, eK, ar, eL, eM, eN, eO, e, b9, ca, H, eP, eQ, eR int32
	var eS, eT, eU, eV, v, eW, eX, cb, cc, as, bg, eY, cd, bh, eZ, ce int32
	var e0, e1, n, e2, at, e3, au, cf, cg, I, bi, e4, e5, ch, e6, J int32
	var e7, e8, e9, av, aw, fa, fb, fc, ci, q, w, x, y, fd, fe, ff int32
	var ax, fg, fh, fi, cj, fj, K, L, N, O, P, fk, fl, fm, fn, fo int32
	var fp, ay, fq, fr, fs, ck, ft, bj, fu, cl, bk, fv, cm, fw, fx, Q int32
	var fy, cn, fz, fA, fB, bl, fC, az, fD, bm, fE, fF, fG, fH, fI, R int32
	var fJ, fK, fL, fM, fN, aA, bn, bo, bp, bq, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, co, cp, fW, fX, cq, fY, fZ, f0, f1, f2, f3, f4, S, f5 int32
	var f6, f7, cr, f8, br, f9, aB, ga, bs, gb, gc, gd, ge, gf, cs, gg int32
	var gh, aC, ct, gi, gj, gk, gl, gm, gn, gp, cu, gq, cv, r, cw, gr int32
	var gs, gt, cx, gu, gv, bt, gw, cy, gx, gy, gz, gA, gB, gC, gD, cz int32
	var gE, gF, gG, cA, gH, cB, gI, gJ, cC, bu, aD, gK, aE, gL, gM, gN int32
	var gO, gP, aF, gQ, gR, gS, gT, f, cD, cE, T, gU, gV, gW, gX, gY int32
	var gZ, g0, z, g1, g2, cF, cG, aG, bv, g3, cH, bw, g4, cI, g5, g6 int32
	var o, g7, aH, g8, aI, cJ, cK, U, bx, g9, ha, cL, hb, V, hc, hd int32
	var he, aJ, aK, hf, hg, hh, cM, s, A, B, C, hi, hj, hk, aL, hl int32
	var hm, hn, cN, ho, W, X, Y, Z, aa, hp, hq, hr, hs, ht, hu, aM int32
	var hv, hw, hx, cO, hy, aN, hz, cP, aO, hA, aP, hB, hC, hD, hE, hF int32
	var by, hG, hH, hI, ab, cQ, cR, hJ, hK, hL, hM, hN, hO, hP, ac, hQ int32
	var hR, cS, cT, t, cU, ad, hS, hT, hU, cV, hV, hW, bz, hX, aQ, hY int32
	var ae, hZ, h0, cW, h1, aR, h2, cX, h3, aS, h4, h5, h6, bA, h7, bB int32
	var h8, h9, ia, aT, aU, aV, ib, ic, id, ie, ig, ih, bC, ii, ij, ik int32
	var cY, il, af, im, aW, in, aX, io, ip, iq, ir, is, bD, it, iu, iv int32
	var ag, cZ, c0, iw, ix, iy, iz, iA, iB, iC, ah, iD, iE, c1, c2, u int32
	var c3, ai, iF, iG, iH, c4, iI, iJ, bE, iK, aY, iL, aj, iM, iN, c5 int32
	var iO, aZ, iP, c6, iQ, a0, iR, iS, iT, bF, iU, bG, iV, iW, iX, a1 int32
	var a2, a3, iY, iZ, i0, i1, i2, i3, bH, i4, i5, i6, c7, i7, a4, i8 int32
	var i9, ja, bI, jb, bJ, jc, jd, je, jf, a5, bK, bL, jg, jh, ji, c8 int32
	var jj, h, i, j, k, jk, jl, jm, jn, jo, jp, bM, jq, jr, js int32
	bN = 0
	c9 = m.G1
	if c9 == 2 {
		goto v
	}
	bO = l0
	l = l1
	ak = l2
w:
	dh = m.G1
	if dh == 2 {
		goto x
	}
	d = bN
y:
	do = m.G1
	if do == 0 {
		goto z
	}
	c = bO
	bP = bN
A:
	dq = m.G1
	if dq == 0 {
		goto B
	}
	D = ak
C:
	dt = m.G1
	if D != 0 {
		goto D
	}
	bQ = 1
E:
	if bQ != 0 {
		goto F
	}
	E = D
G:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	bd = l
I:
	d4 = m.G1
	if d4 == 0 {
		goto J
	}
	an = bd
K:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	b6 = an
M:
	eC = m.G1
	if eC == 0 {
		goto N
	}
	b7 = b6
	b8 = E
O:
	ap = b7
	g = b8
P:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 3) != 0 {
		goto Q
	}
	bj = ap
R:
	fu = m.G1
	if fu == 0 {
		goto S
	}
	bk = bj
T:
	fv = m.G1
	if fv == 0 {
		goto U
	}
	Q = bk
V:
	fy = m.G1
	if Q != 0 {
		goto W
	}
	cn = 1
X:
	if cn != 0 {
		goto Y
	}
	az = Q
Z:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	br = az
ab:
	f9 = m.G1
	if f9 == 0 {
		goto ac
	}
	aB = br
ad:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	cB = aB
af:
	gI = m.G1
	if gI == 0 {
		goto ag
	}
	cC = g
ah:
	bu = cB
	aD = cC
ai:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
	aN = aD
ak:
	hz = m.G1
	if hz == 0 {
		goto al
	}
	aO = bu
am:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	af = aO
ao:
	im = m.G1
	if im != 0 {
		goto ap
	}
	aW = c + 4
aq:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(d == 9) != 0 {
		goto ar
	}
	a4 = aW
as:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(d == 10) != 0 {
		goto at
	}
	bI = af
au:
	jb = m.G1
	if jb != 0 {
		goto av
	}
	bJ = base.B2i32(0 <= bI)
aw:
	jc = m.G1
	if jc == 0 {
		goto ax
	}
	a5 = c
	bK = bJ
	bL = a4
ay:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(d == 11) != 0 {
		goto az
	}
aA:
	ji = m.G1
	if ji == 0 {
		goto aB
	}
	c8 = a5
aC:
	jj = m.G1
	if jj == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(a6)))
	df = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	bO = de
	l = df
	ak = dg
	goto w
a:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = k
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = h
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = j
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 12
	m.StepsLeft = b
	return 0
x:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	d = dn
	goto y
z:
	dp = m.G0
	al = dp - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = l
	c = al
	bP = base.B2i32(l == 0)
	goto A
B:
	if bP != 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l)))
	if dr&31 == 5 {
		ap = l
		g = ak
		goto P
	}
h:
	ds = *(*int32)(unsafe.Add(a, _consts[47]))
	D = ds
	goto C
D:
	bQ = dt
	goto E
F:
	du = m.G1
	bR = 0
	if base.B2i32(du == bR)|base.B2i32(d == bR) != 0 {
		goto aE
	}
	a7 = D
aF:
	dx = m.G1
	if dx == 0 {
		goto aG
	}
aH:
	E = a7
	goto G
aE:
	m.StepsLeft = b - 1
	dv = Fn9884(m, 25246150, 7)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		h = c
		i = l
		j = D
		k = 0
		goto a
	}
	a7 = dv
	goto aF
aG:
	*(*int32)(unsafe.Add(a, _consts[47])) = a7
	goto aH
H:
	a8 = 0
	dz = m.G1
	if dz == 2 {
		goto aI
	}
	am = l
	a9 = E
	ba = a8
	bb = a8
	bc = l
aJ:
	dJ = m.G1
	dK = m.G1
	if dK == 2 {
		goto aK
	}
	bS = a8
aL:
	if base.B2i32(dJ == 0)|base.B2i32(bS == 0) != 0 {
		goto aM
	}
	bU = am
aN:
	dT = m.G1
	if dT == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bW = 1
	d3 = m.G1
	if d3 == bW {
		h = c
		i = l
		j = E
		k = bW
		goto a
	}
	bd = bV
	goto I
aI:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 20
	dD = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	dF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(F)+16))
	am = dE
	a9 = dF
	ba = dG
	bb = dH
	bc = dI
	goto aJ
aP:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bT
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = am
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bc
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 20
	bV = 0
	goto i
aK:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bS = dQ
	goto aL
aM:
	bT = 0
	m.StepsLeft = b - 1
	dR = Fn10787(m, am, a9, ba, bb, bc, bT)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aP
	}
	bU = dR
	goto aN
aO:
	bV = bU
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd
	an = c + 12
	goto K
L:
	be = 0
	d6 = m.G1
	if d6 == 2 {
		goto aQ
	}
	ao = an
	bY = be
aR:
	ed = m.G1
	if ed == 2 {
		goto aS
	}
	bZ = be
aT:
	ek = m.G1
	if ek == 0 {
		goto aU
	}
	p = bY
	b1 = be
aV:
	el = m.G1
	if el == 0 {
		goto aW
	}
aX:
	en = m.G1
	b2 = 0
	if base.B2i32(en == b2)|base.B2i32(bZ == b2) != 0 {
		goto aY
	}
	bf = p
aZ:
	eq = m.G1
	if eq == 0 {
		goto a0
	}
a1:
	b3 = bf
a2:
	er = m.G1
	if er == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eB = m.G1
	if eB == 1 {
		h = c
		i = an
		j = E
		k = 2
		goto a
	}
	b6 = b5
	goto M
aQ:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 8
	ea = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(bX)))
	ec = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	ao = eb
	bY = ec
	goto aR
a4:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ao
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = p
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 8
	b5 = 0
	goto j
aS:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bZ = ej
	goto aT
aU:
	b0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	p = b0
	b1 = base.B2i32(b0 == 0)
	goto aV
aW:
	if b1 != 0 {
		goto k
	}
	if p&3 != 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(p)))
	if em&31 == 5 {
		b3 = p
		goto a2
	}
k:
	goto aX
aY:
	m.StepsLeft = b - 1
	eo = Fn7561(m, p, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto a4
	}
	bf = eo
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bf
	goto a1
a3:
	b5 = b3
	goto j
N:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b7 = eE
	b8 = eD
	goto O
Q:
	aq = 0
	eG = m.G1
	if eG == 2 {
		goto a5
	}
	e = ap
	b9 = aq
	ca = aq
	H = aq
a6:
	eP = m.G1
	if eP == 2 {
		goto a7
	}
	v = aq
a8:
	eW = m.G1
	if eW == 0 {
		goto a9
	}
	as = b9
	bg = ca
ba:
	eY = m.G1
	if as != 0 {
		goto bb
	}
	cd = 1
bc:
	bh = 0
	eZ = m.G1
	if base.B2i32(eZ == bh)|base.B2i32(v == bh) != 0 {
		goto bd
	}
	ce = bh
be:
	if ce != 0 {
		goto bf
	}
	n = bg
bg:
	e2 = m.G1
	if e2 != 0 {
		goto bh
	}
	at = base.B2i32(n&-3 == 0)
bi:
	e3 = m.G1
	if e3 == 0 {
		goto bj
	}
	I = at
	bi = H
bk:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(v == 1) != 0 {
		goto bl
	}
	J = bi
bm:
	e7 = m.G1
	if e7 == 0 {
		goto bn
	}
	av = I
	aw = n
bo:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(v == 2) != 0 {
		goto bp
	}
	ci = e
bq:
	q = ci
	w = av
	x = aw
	y = J
d:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(v == 3) != 0 {
		goto br
	}
	ax = q
bs:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(v == 4) != 0 {
		goto bt
	}
	cj = ax
bu:
	fj = m.G1
	if fj == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ft = m.G1
	if ft == 1 {
		h = c
		i = ap
		j = g
		k = 3
		goto a
	}
	bj = ck
	goto R
a5:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 16
	eK = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(ar)))
	eM = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e = eL
	b9 = eO
	ca = eN
	H = eM
	goto a6
b:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = P
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = K
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = O
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 16
	ck = 0
	goto l
a7:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	v = eV
	goto a8
a9:
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = 127
	cc = int32(uint32(eX)>>22) & cb
	as = base.B2i32(cc != cb)
	bg = cc
	goto ba
bb:
	cd = eY
	goto bc
bd:
	ce = cd
	goto be
bf:
	m.StepsLeft = b - 1
	e0 = Fn4504(m, e)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		K = e
		L = as
		N = bg
		O = H
		P = 0
		goto b
	}
	n = e0
	goto bg
bh:
	at = as
	goto bi
bj:
	if at != 0 {
		q = e
		w = at
		x = n
		y = H
		goto d
	}
	m.StepsLeft = b - 1
	au = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	if au == n {
		q = e
		w = au
		x = n
		y = H
		goto d
	}
	m.StepsLeft = b - 1
	cf = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	cg = base.B2i32(cf == 0)
	if cf == 0 {
		q = e
		w = au
		x = n
		y = cg
		goto d
	}
	I = au
	bi = cg
	goto bk
bl:
	m.StepsLeft = b - 1
	e5 = Fn9433(m, e)
	a = m.M
	b = m.StepsLeft
	ch = 1
	e6 = m.G1
	if e6 == ch {
		K = e
		L = I
		N = n
		O = bi
		P = ch
		goto b
	}
	J = e5
	goto bm
bn:
	if J != 0 {
		q = e
		w = I
		x = n
		y = J
		goto d
	}
	m.StepsLeft = b - 1
	e8 = Fn4511(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e9 = Fn4511(m, I)
	a = m.M
	b = m.StepsLeft
	av = e9
	aw = e8
	goto bo
bp:
	m.StepsLeft = b - 1
	fb = Fn9458(m, e, aw, av)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		K = e
		L = av
		N = aw
		O = J
		P = 2
		goto b
	}
	ci = fb
	goto bq
br:
	m.StepsLeft = b - 1
	fe = Fn5338(m, q)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		K = q
		L = w
		N = x
		O = y
		P = 3
		goto b
	}
	ax = fe
	goto bs
bt:
	m.StepsLeft = b - 1
	fh = Fn9465(m, ax)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		K = ax
		L = w
		N = x
		O = y
		P = 4
		goto b
	}
	cj = fh
	goto bu
bv:
	ck = cj
	goto l
S:
	cl = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(cl))) = bj
	bk = base.B2i32(g == 0)
	goto T
U:
	if bk != 0 {
		goto m
	}
	if g&3 != 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	fw = base.B2i32(cm&31 == 5)
	if cm&31 == 5 {
		bu = fw
		aD = g
		goto ai
	}
m:
	fx = *(*int32)(unsafe.Add(a, _consts[47]))
	Q = fx
	goto V
W:
	cn = fy
	goto X
Y:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 4) != 0 {
		goto bw
	}
	bl = Q
bx:
	fC = m.G1
	if fC == 0 {
		goto by
	}
bz:
	az = bl
	goto Z
bw:
	m.StepsLeft = b - 1
	fA = Fn9884(m, 25246150, 7)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		h = c
		i = Q
		j = g
		k = 4
		goto a
	}
	bl = fA
	goto bx
by:
	*(*int32)(unsafe.Add(a, _consts[47])) = bl
	goto bz
aa:
	bm = 0
	fE = m.G1
	if fE == 2 {
		goto bA
	}
	aA = g
	bn = az
	bo = bm
	bp = bm
	bq = g
bB:
	fO = m.G1
	fP = m.G1
	if fP == 2 {
		goto bC
	}
	co = bm
bD:
	if base.B2i32(fO == 0)|base.B2i32(co == 0) != 0 {
		goto bE
	}
	cq = aA
bF:
	fY = m.G1
	if fY == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f8 = m.G1
	if f8 == 1 {
		h = c
		i = az
		j = g
		k = 5
		goto a
	}
	br = cr
	goto ab
bA:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 20
	fI = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(R)))
	fK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aA = fJ
	bn = fK
	bo = fL
	bp = fM
	bq = fN
	goto bB
bH:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = cp
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aA
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = bq
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 20
	cr = 0
	goto n
bC:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	co = fV
	goto bD
bE:
	cp = 0
	m.StepsLeft = b - 1
	fW = Fn10787(m, aA, bn, bo, bp, bq, cp)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		goto bH
	}
	cq = fW
	goto bF
bG:
	cr = cq
	goto n
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	aB = c + 12
	goto ad
ae:
	bs = 0
	gb = m.G1
	if gb == 2 {
		goto bI
	}
	aC = aB
	ct = bs
bJ:
	gi = m.G1
	if gi == 2 {
		goto bK
	}
	cu = bs
bL:
	gq = m.G1
	if gq == 0 {
		goto bM
	}
	r = ct
	cw = bs
bN:
	gr = m.G1
	if gr == 0 {
		goto bO
	}
bP:
	gt = m.G1
	cx = 0
	if base.B2i32(gt == cx)|base.B2i32(cu == cx) != 0 {
		goto bQ
	}
	bt = r
bR:
	gw = m.G1
	if gw == 0 {
		goto bS
	}
bT:
	cy = bt
bU:
	gx = m.G1
	if gx == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gH = m.G1
	if gH == 1 {
		h = c
		i = aB
		j = g
		k = 6
		goto a
	}
	cB = cA
	goto af
bI:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 8
	gf = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(cs)))
	gh = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	aC = gg
	ct = gh
	goto bJ
bW:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aC
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = r
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	cA = 0
	goto o
bK:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cu = gp
	goto bL
bM:
	cv = *(*int32)(unsafe.Add(a, uint32(aC)))
	r = cv
	cw = base.B2i32(cv == 0)
	goto bN
bO:
	if cw != 0 {
		goto p
	}
	if r&3 != 0 {
		goto p
	}
	gs = *(*int32)(unsafe.Add(a, uint32(r)))
	if gs&31 == 5 {
		cy = r
		goto bU
	}
p:
	goto bP
bQ:
	m.StepsLeft = b - 1
	gu = Fn7561(m, r, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		goto bW
	}
	bt = gu
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bt
	goto bT
bV:
	cA = cy
	goto o
ag:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cC = gJ
	goto ah
aj:
	aE = 0
	gL = m.G1
	if gL == 2 {
		goto bX
	}
	f = aD
	cD = aE
	cE = aE
	T = aE
bY:
	gU = m.G1
	if gU == 2 {
		goto bZ
	}
	z = aE
b0:
	g1 = m.G1
	if g1 == 0 {
		goto b1
	}
	aG = cD
	bv = cE
b2:
	g3 = m.G1
	if aG != 0 {
		goto b3
	}
	cH = 1
b4:
	bw = 0
	g4 = m.G1
	if base.B2i32(g4 == bw)|base.B2i32(z == bw) != 0 {
		goto b5
	}
	cI = bw
b6:
	if cI != 0 {
		goto b7
	}
	o = bv
b8:
	g7 = m.G1
	if g7 != 0 {
		goto b9
	}
	aH = base.B2i32(o&-3 == 0)
ca:
	g8 = m.G1
	if g8 == 0 {
		goto cb
	}
	U = aH
	bx = T
cc:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(z == 1) != 0 {
		goto cd
	}
	V = bx
ce:
	hc = m.G1
	if hc == 0 {
		goto cf
	}
	aJ = U
	aK = o
cg:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(z == 2) != 0 {
		goto ch
	}
	cM = f
ci:
	s = cM
	A = aJ
	B = aK
	C = V
e:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(z == 3) != 0 {
		goto cj
	}
	aL = s
ck:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(z == 4) != 0 {
		goto cl
	}
	cN = aL
cm:
	ho = m.G1
	if ho == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hy = m.G1
	if hy == 1 {
		h = c
		i = bu
		j = aD
		k = 7
		goto a
	}
	aN = cO
	goto ak
bX:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 16
	gP = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	gR = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	f = gQ
	cD = gT
	cE = gS
	T = gR
	goto bY
c:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = aa
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = W
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = Z
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 16
	cO = 0
	goto q
bZ:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	z = g0
	goto b0
b1:
	g2 = *(*int32)(unsafe.Add(a, uint32(f)))
	cF = 127
	cG = int32(uint32(g2)>>22) & cF
	aG = base.B2i32(cG != cF)
	bv = cG
	goto b2
b3:
	cH = g3
	goto b4
b5:
	cI = cH
	goto b6
b7:
	m.StepsLeft = b - 1
	g5 = Fn4504(m, f)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		W = f
		X = aG
		Y = bv
		Z = T
		aa = 0
		goto c
	}
	o = g5
	goto b8
b9:
	aH = aG
	goto ca
cb:
	if aH != 0 {
		s = f
		A = aH
		B = o
		C = T
		goto e
	}
	m.StepsLeft = b - 1
	aI = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	if aI == o {
		s = f
		A = aI
		B = o
		C = T
		goto e
	}
	m.StepsLeft = b - 1
	cJ = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	cK = base.B2i32(cJ == 0)
	if cJ == 0 {
		s = f
		A = aI
		B = o
		C = cK
		goto e
	}
	U = aI
	bx = cK
	goto cc
cd:
	m.StepsLeft = b - 1
	ha = Fn9433(m, f)
	a = m.M
	b = m.StepsLeft
	cL = 1
	hb = m.G1
	if hb == cL {
		W = f
		X = U
		Y = o
		Z = bx
		aa = cL
		goto c
	}
	V = ha
	goto ce
cf:
	if V != 0 {
		s = f
		A = U
		B = o
		C = V
		goto e
	}
	m.StepsLeft = b - 1
	hd = Fn4511(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	he = Fn4511(m, U)
	a = m.M
	b = m.StepsLeft
	aJ = he
	aK = hd
	goto cg
ch:
	m.StepsLeft = b - 1
	hg = Fn9458(m, f, aK, aJ)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		W = f
		X = aJ
		Y = aK
		Z = V
		aa = 2
		goto c
	}
	cM = hg
	goto ci
cj:
	m.StepsLeft = b - 1
	hj = Fn5338(m, s)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		W = s
		X = A
		Y = B
		Z = C
		aa = 3
		goto c
	}
	aL = hj
	goto ck
cl:
	m.StepsLeft = b - 1
	hm = Fn9465(m, aL)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		W = aL
		X = A
		Y = B
		Z = C
		aa = 4
		goto c
	}
	cN = hm
	goto cm
cn:
	cO = cN
	goto q
al:
	cP = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(cP))) = aN
	aO = c + 8
	goto am
an:
	aP = 0
	hB = m.G1
	if hB == 2 {
		goto co
	}
	ab = aO
	cQ = aP
	cR = aP
cp:
	hJ = m.G1
	if hJ == 2 {
		goto cq
	}
	ac = aP
cr:
	hQ = m.G1
	if hQ == 0 {
		goto cs
	}
	t = cQ
	cU = aP
	ad = cR
ct:
	hS = m.G1
	if hS == 0 {
		goto cu
	}
cv:
	hU = m.G1
	cV = 0
	if base.B2i32(hU == cV)|base.B2i32(ac == cV) != 0 {
		goto cw
	}
	bz = t
cx:
	hX = m.G1
	if hX == 0 {
		goto cy
	}
cz:
	aQ = bz
cA:
	hY = m.G1
	if hY != 0 {
		goto cB
	}
	ae = ad + 12
cC:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(ac == 1) != 0 {
		goto cD
	}
	aR = aQ
cE:
	h2 = m.G1
	if h2 == 0 {
		goto cF
	}
	aS = aR
cG:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(ac == 2) != 0 {
		goto cH
	}
cI:
	h6 = m.G1
	if h6 == 0 {
		goto cJ
	}
	bA = aS
cK:
	h7 = m.G1
	if h7 == 0 {
		goto cL
	}
	bB = bA
cM:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(ac == 3) != 0 {
		goto cN
	}
cO:
	ia = m.G1
	if ia == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	il = m.G1
	if il == 1 {
		h = c
		i = aO
		j = aN
		k = 8
		goto a
	}
	af = cY
	goto ao
co:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 12
	hF = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(by)))
	hH = *(*int32)(unsafe.Add(a, uint32(by)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(by)+8))
	ab = hG
	cQ = hH
	cR = hI
	goto cp
f:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = aV
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aT
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = ad
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 12
	cY = 0
	goto r
cq:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	ac = hP
	goto cr
cs:
	hR = m.G0
	cS = hR - 16
	m.G0 = cS
	cT = *(*int32)(unsafe.Add(a, uint32(ab)))
	t = cT
	cU = base.B2i32(cT == 0)
	ad = cS
	goto ct
cu:
	if cU != 0 {
		goto s
	}
	if t&3 != 0 {
		goto s
	}
	hT = *(*int32)(unsafe.Add(a, uint32(t)))
	if hT&31 == 5 {
		aQ = t
		goto cA
	}
s:
	goto cv
cw:
	m.StepsLeft = b - 1
	hV = Fn7561(m, t, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		aT = ab
		aU = t
		aV = 0
		goto f
	}
	bz = hV
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bz
	goto cz
cB:
	ae = ab
	goto cC
cD:
	m.StepsLeft = b - 1
	h0 = Fn9516(m, aQ, ae)
	a = m.M
	b = m.StepsLeft
	cW = 1
	h1 = m.G1
	if h1 == cW {
		aT = ae
		aU = aQ
		aV = cW
		goto f
	}
	aR = h0
	goto cE
cF:
	if aR != 0 {
		bA = aR
		goto cK
	}
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	h3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if h3 != 0 {
		bB = cX
		goto cM
	}
	aS = cX
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn4979(m, aS, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		aT = ae
		aU = aS
		aV = 2
		goto f
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	m.G0 = ad + 16
	cY = bA
	goto r
cN:
	m.StepsLeft = b - 1
	Fn4979(m, bB, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		aT = ae
		aU = bB
		aV = 3
		goto f
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	aW = aN
	goto aq
ar:
	aX = 0
	io = m.G1
	if io == 2 {
		goto cQ
	}
	ag = aW
	cZ = aX
	c0 = aX
cR:
	iw = m.G1
	if iw == 2 {
		goto cS
	}
	ah = aX
cT:
	iD = m.G1
	if iD == 0 {
		goto cU
	}
	u = cZ
	c3 = aX
	ai = c0
cV:
	iF = m.G1
	if iF == 0 {
		goto cW
	}
cX:
	iH = m.G1
	c4 = 0
	if base.B2i32(iH == c4)|base.B2i32(ah == c4) != 0 {
		goto cY
	}
	bE = u
cZ:
	iK = m.G1
	if iK == 0 {
		goto c0
	}
c1:
	aY = bE
c2:
	iL = m.G1
	if iL != 0 {
		goto c3
	}
	aj = ai + 12
c4:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(ah == 1) != 0 {
		goto c5
	}
	aZ = aY
c6:
	iP = m.G1
	if iP == 0 {
		goto c7
	}
	a0 = aZ
c8:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(ah == 2) != 0 {
		goto c9
	}
da:
	iT = m.G1
	if iT == 0 {
		goto db
	}
	bF = a0
dc:
	iU = m.G1
	if iU == 0 {
		goto dd
	}
	bG = bF
de:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(ah == 3) != 0 {
		goto df
	}
dg:
	iX = m.G1
	if iX == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i7 = m.G1
	if i7 == 1 {
		h = c
		i = af
		j = aW
		k = 9
		goto a
	}
	a4 = c7
	goto as
cQ:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 12
	is = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(bD)))
	iu = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ag = it
	cZ = iu
	c0 = iv
	goto cR
g:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = a3
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = a1
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = ai
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	c7 = 0
	goto t
cS:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	ah = iC
	goto cT
cU:
	iE = m.G0
	c1 = iE - 16
	m.G0 = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = c2
	c3 = base.B2i32(c2 == 0)
	ai = c1
	goto cV
cW:
	if c3 != 0 {
		goto u
	}
	if u&3 != 0 {
		goto u
	}
	iG = *(*int32)(unsafe.Add(a, uint32(u)))
	if iG&31 == 5 {
		aY = u
		goto c2
	}
u:
	goto cX
cY:
	m.StepsLeft = b - 1
	iI = Fn7561(m, u, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		a1 = ag
		a2 = u
		a3 = 0
		goto g
	}
	bE = iI
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bE
	goto c1
c3:
	aj = ag
	goto c4
c5:
	m.StepsLeft = b - 1
	iN = Fn9516(m, aY, aj)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	iO = m.G1
	if iO == c5 {
		a1 = aj
		a2 = aY
		a3 = c5
		goto g
	}
	aZ = iN
	goto c6
c7:
	if aZ != 0 {
		bF = aZ
		goto dc
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	iQ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if iQ != 0 {
		bG = c6
		goto de
	}
	a0 = c6
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn4979(m, a0, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		a1 = aj
		a2 = a0
		a3 = 2
		goto g
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	m.G0 = ai + 16
	c7 = bF
	goto t
df:
	m.StepsLeft = b - 1
	Fn4979(m, bG, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		a1 = aj
		a2 = bG
		a3 = 3
		goto g
	}
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	i9 = Fn12461(m, af, a4)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		h = c
		i = af
		j = a4
		k = 10
		goto a
	}
	bI = i9
	goto au
av:
	bJ = bI
	goto aw
ax:
	if bJ != 0 {
		c8 = c
		goto aC
	}
	jd = *(*int32)(unsafe.Add(a, _consts[48]))
	je = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = jf
	bK = jd
	bL = je
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5499(m, 25242286, bK, bL, a5)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		h = a5
		i = bK
		j = bL
		k = 11
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.G0 = c8 + 16
	m.StepsLeft = b
	return 1
}
func Fn5419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b9, dJ, dK, dL, dM, dN, bk, dO, dP, dQ, ca, l, ap, dR, dS, dT int32
	var dU, dV, dW, dX, d, dY, dZ, aq, c, cb, d0, d1, d2, D, d3, cc int32
	var d4, cd, d5, d6, bl, d7, E, d8, bm, d9, ea, eb, ec, ed, F, ee int32
	var ef, eg, eh, ei, ar, bn, bo, bp, bq, ej, ek, el, em, en, eo, ep int32
	var eq, ce, cf, er, es, cg, et, eu, ev, ew, ex, ey, ez, G, eA, eB int32
	var eC, ch, ci, eD, br, eE, as, eF, bs, eG, eH, eI, eJ, eK, cj, eL int32
	var eM, at, ck, eN, eO, eP, eQ, eR, eS, eT, cl, eU, cm, p, cn, eV int32
	var eW, eX, co, eY, eZ, bt, e0, cp, e1, e2, e3, e4, e5, e6, e7, cq int32
	var e8, e9, fa, cr, fb, cs, fc, fd, fe, ct, cu, au, g, ff, av, fg int32
	var fh, fi, fj, fk, aw, fl, fm, fn, fo, e, cv, cw, H, fp, fq, fr int32
	var fs, ft, fu, fv, v, fw, fx, cx, cy, ax, bu, fy, cz, bv, fz, cA int32
	var fA, fB, n, fC, ay, fD, az, cB, cC, I, bw, fE, fF, cD, fG, J int32
	var fH, fI, fJ, aA, aB, fK, fL, fM, cE, q, w, x, y, fN, fO, fP int32
	var aC, fQ, fR, fS, cF, fT, K, L, N, O, P, fU, fV, fW, fX, fY int32
	var fZ, aD, f0, f1, f2, cG, f3, bx, f4, cH, by, f5, cI, f6, f7, Q int32
	var f8, cJ, f9, ga, gb, bz, gc, aE, gd, bA, ge, gf, gg, gh, gi, R int32
	var gj, gk, gl, gm, gn, aF, bB, bC, bD, bE, gp, gq, gr, gs, gt, gu int32
	var gv, gw, cK, cL, gx, gy, cM, gz, gA, gB, gC, gD, gE, gF, S, gG int32
	var gH, gI, cN, gJ, bF, gK, aG, gL, bG, gM, gN, gO, gP, gQ, cO, gR int32
	var gS, aH, cP, gT, gU, gV, gW, gX, gY, gZ, cQ, g0, cR, r, cS, g1 int32
	var g2, g3, cT, g4, g5, bH, g6, cU, g7, g8, g9, ha, hb, hc, hd, cV int32
	var he, hf, hg, cW, hh, cX, hi, hj, cY, bI, aI, hk, aJ, hl, hm, hn int32
	var ho, hp, aK, hq, hr, hs, ht, f, cZ, c0, T, hu, hv, hw, hx, hy int32
	var hz, hA, z, hB, hC, c1, c2, aL, bJ, hD, c3, bK, hE, c4, hF, hG int32
	var o, hH, aM, hI, aN, c5, c6, U, bL, hJ, hK, c7, hL, V, hM, hN int32
	var hO, aO, aP, hP, hQ, hR, c8, s, A, B, C, hS, hT, hU, aQ, hV int32
	var hW, hX, c9, hY, W, X, Y, Z, aa, hZ, h0, h1, h2, h3, h4, aR int32
	var h5, h6, h7, da, h8, aS, h9, db, aT, ia, aU, ib, ic, id, ie, ig int32
	var bM, ih, ii, ij, ab, dc, dd, ik, il, im, in, io, ip, iq, ac, ir int32
	var is, de, df, t, dg, ad, it, iu, iv, dh, iw, ix, bN, iy, aV, iz int32
	var ae, iA, iB, di, iC, aW, iD, dj, iE, aX, iF, iG, iH, bO, iI, bP int32
	var iJ, iK, iL, aY, aZ, a0, iM, iN, iO, iP, iQ, iR, bQ, iS, iT, iU int32
	var dk, iV, af, iW, a1, iX, a2, iY, iZ, i0, i1, i2, bR, i3, i4, i5 int32
	var ag, dl, dm, i6, i7, i8, i9, ja, jb, jc, ah, jd, je, dn, do, u int32
	var dp, ai, jf, jg, jh, dq, ji, jj, bS, jk, a3, jl, aj, jm, jn, dr int32
	var jo, a4, jp, ds, jq, a5, jr, js, jt, bT, ju, bU, jv, jw, jx, a6 int32
	var a7, a8, jy, jz, jA, jB, jC, jD, bV, jE, jF, jG, dt, jH, a9, jI int32
	var ba, jJ, jK, jL, jM, jN, ak, jO, jP, jQ, jR, jS, bW, al, du, dv int32
	var bb, jT, jU, jV, jW, jX, jY, jZ, bc, j0, j1, dw, bd, am, j2, an int32
	var j3, dx, dy, j4, j5, bX, j6, be, dz, j7, j8, bf, bg, j9, ka, dA int32
	var kb, dB, bh, dC, dD, kc, dE, bY, bZ, kd, ke, bi, kf, kg, kh, dF int32
	var dG, ki, b0, b1, b2, b3, kj, kk, kl, km, kn, ko, ao, kp, kq, kr int32
	var dH, ks, b4, kt, b5, ku, kv, kw, kx, bj, b6, b7, ky, kz, kA, dI int32
	var kB, h, i, j, k, kC, kD, kE, kF, kG, kH, b8, kI, kJ, kK int32
	b9 = 0
	dJ = m.G1
	if dJ == 2 {
		goto x
	}
	ca = l0
	l = l1
	ap = l2
y:
	dR = m.G1
	if dR == 2 {
		goto z
	}
	d = b9
A:
	dY = m.G1
	if dY == 0 {
		goto B
	}
	c = ca
	cb = b9
C:
	d0 = m.G1
	if d0 == 0 {
		goto D
	}
	D = ap
E:
	d3 = m.G1
	if D != 0 {
		goto F
	}
	cc = 1
G:
	if cc != 0 {
		goto H
	}
	E = D
I:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
	br = l
K:
	eE = m.G1
	if eE == 0 {
		goto L
	}
	as = br
M:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 2) != 0 {
		goto N
	}
	cs = as
O:
	fc = m.G1
	if fc == 0 {
		goto P
	}
	ct = cs
	cu = E
Q:
	au = ct
	g = cu
R:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
	bx = au
T:
	f4 = m.G1
	if f4 == 0 {
		goto U
	}
	by = bx
V:
	f5 = m.G1
	if f5 == 0 {
		goto W
	}
	Q = by
X:
	f8 = m.G1
	if Q != 0 {
		goto Y
	}
	cJ = 1
Z:
	if cJ != 0 {
		goto aa
	}
	aE = Q
ab:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(d == 5) != 0 {
		goto ac
	}
	bF = aE
ad:
	gK = m.G1
	if gK == 0 {
		goto ae
	}
	aG = bF
af:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
	cX = aG
ah:
	hi = m.G1
	if hi == 0 {
		goto ai
	}
	cY = g
aj:
	bI = cX
	aI = cY
ak:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(d == 7) != 0 {
		goto al
	}
	aS = aI
am:
	h9 = m.G1
	if h9 == 0 {
		goto an
	}
	aT = bI
ao:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(d == 8) != 0 {
		goto ap
	}
	af = aT
aq:
	iW = m.G1
	if iW != 0 {
		goto ar
	}
	a1 = c + 4
as:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(d == 9) != 0 {
		goto at
	}
	a9 = a1
au:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(d == 10) != 0 {
		goto av
	}
	b4 = af
aw:
	kt = m.G1
	if kt != 0 {
		goto ax
	}
	b5 = base.B2i32(0 <= b4)
ay:
	ku = m.G1
	if ku == 0 {
		goto az
	}
	bj = c
	b6 = b5
	b7 = a9
aA:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(d == 11) != 0 {
		goto aB
	}
aC:
	kA = m.G1
	if kA == 0 {
		goto aD
	}
	dI = bj
aE:
	kB = m.G1
	if kB == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(bk)))
	dP = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ca = dO
	l = dP
	ap = dQ
	goto y
a:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = k
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = h
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = j
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 12
	m.StepsLeft = b
	return 0
z:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	d = dX
	goto A
B:
	dZ = m.G0
	aq = dZ - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = l
	c = aq
	cb = base.B2i32(l == 0)
	goto C
D:
	if cb != 0 {
		goto i
	}
	if l&3 != 0 {
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if d1&31 == 5 {
		au = l
		g = ap
		goto R
	}
i:
	d2 = *(*int32)(unsafe.Add(a, _consts[47]))
	D = d2
	goto E
F:
	cc = d3
	goto G
H:
	d4 = m.G1
	cd = 0
	if base.B2i32(d4 == cd)|base.B2i32(d == cd) != 0 {
		goto aG
	}
	bl = D
aH:
	d7 = m.G1
	if d7 == 0 {
		goto aI
	}
aJ:
	E = bl
	goto I
aG:
	m.StepsLeft = b - 1
	d5 = Fn9884(m, 25246150, 7)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		h = c
		i = l
		j = D
		k = 0
		goto a
	}
	bl = d5
	goto aH
aI:
	*(*int32)(unsafe.Add(a, _consts[47])) = bl
	goto aJ
J:
	bm = 0
	d9 = m.G1
	if d9 == 2 {
		goto aK
	}
	ar = l
	bn = E
	bo = bm
	bp = bm
	bq = l
aL:
	ej = m.G1
	ek = m.G1
	if ek == 2 {
		goto aM
	}
	ce = bm
aN:
	if base.B2i32(ej == 0)|base.B2i32(ce == 0) != 0 {
		goto aO
	}
	cg = ar
aP:
	et = m.G1
	if et == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ci = 1
	eD = m.G1
	if eD == ci {
		h = c
		i = l
		j = E
		k = ci
		goto a
	}
	br = ch
	goto K
aK:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 20
	ed = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(F)))
	ef = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ar = ee
	bn = ef
	bo = eg
	bp = eh
	bq = ei
	goto aL
aR:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = cf
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ar
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bq
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 20
	ch = 0
	goto j
aM:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	ce = eq
	goto aN
aO:
	cf = 0
	m.StepsLeft = b - 1
	er = Fn10787(m, ar, bn, bo, bp, bq, cf)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto aR
	}
	cg = er
	goto aP
aQ:
	ch = cg
	goto j
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	as = c + 12
	goto M
N:
	bs = 0
	eG = m.G1
	if eG == 2 {
		goto aS
	}
	at = as
	ck = bs
aT:
	eN = m.G1
	if eN == 2 {
		goto aU
	}
	cl = bs
aV:
	eU = m.G1
	if eU == 0 {
		goto aW
	}
	p = ck
	cn = bs
aX:
	eV = m.G1
	if eV == 0 {
		goto aY
	}
aZ:
	eX = m.G1
	co = 0
	if base.B2i32(eX == co)|base.B2i32(cl == co) != 0 {
		goto a0
	}
	bt = p
a1:
	e0 = m.G1
	if e0 == 0 {
		goto a2
	}
a3:
	cp = bt
a4:
	e1 = m.G1
	if e1 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fb = m.G1
	if fb == 1 {
		h = c
		i = as
		j = E
		k = 2
		goto a
	}
	cs = cr
	goto O
aS:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 8
	eK = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(cj)))
	eM = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	at = eL
	ck = eM
	goto aT
a6:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = at
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = p
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 8
	cr = 0
	goto k
aU:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	cl = eT
	goto aV
aW:
	cm = *(*int32)(unsafe.Add(a, uint32(at)))
	p = cm
	cn = base.B2i32(cm == 0)
	goto aX
aY:
	if cn != 0 {
		goto l
	}
	if p&3 != 0 {
		goto l
	}
	eW = *(*int32)(unsafe.Add(a, uint32(p)))
	if eW&31 == 5 {
		cp = p
		goto a4
	}
l:
	goto aZ
a0:
	m.StepsLeft = b - 1
	eY = Fn7561(m, p, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto a6
	}
	bt = eY
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(at))) = bt
	goto a3
a5:
	cr = cp
	goto k
P:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ct = fe
	cu = fd
	goto Q
S:
	av = 0
	fg = m.G1
	if fg == 2 {
		goto a7
	}
	e = au
	cv = av
	cw = av
	H = av
a8:
	fp = m.G1
	if fp == 2 {
		goto a9
	}
	v = av
ba:
	fw = m.G1
	if fw == 0 {
		goto bb
	}
	ax = cv
	bu = cw
bc:
	fy = m.G1
	if ax != 0 {
		goto bd
	}
	cz = 1
be:
	bv = 0
	fz = m.G1
	if base.B2i32(fz == bv)|base.B2i32(v == bv) != 0 {
		goto bf
	}
	cA = bv
bg:
	if cA != 0 {
		goto bh
	}
	n = bu
bi:
	fC = m.G1
	if fC != 0 {
		goto bj
	}
	ay = base.B2i32(n&-3 == 0)
bk:
	fD = m.G1
	if fD == 0 {
		goto bl
	}
	I = ay
	bw = H
bm:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(v == 1) != 0 {
		goto bn
	}
	J = bw
bo:
	fH = m.G1
	if fH == 0 {
		goto bp
	}
	aA = I
	aB = n
bq:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(v == 2) != 0 {
		goto br
	}
	cE = e
bs:
	q = cE
	w = aA
	x = aB
	y = J
d:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(v == 3) != 0 {
		goto bt
	}
	aC = q
bu:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(v == 4) != 0 {
		goto bv
	}
	cF = aC
bw:
	fT = m.G1
	if fT == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f3 = m.G1
	if f3 == 1 {
		h = c
		i = au
		j = g
		k = 3
		goto a
	}
	bx = cG
	goto T
a7:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 16
	fk = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(aw)))
	fm = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	e = fl
	cv = fo
	cw = fn
	H = fm
	goto a8
b:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = P
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = K
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = O
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 16
	cG = 0
	goto m
a9:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	v = fv
	goto ba
bb:
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	cx = 127
	cy = int32(uint32(fx)>>22) & cx
	ax = base.B2i32(cy != cx)
	bu = cy
	goto bc
bd:
	cz = fy
	goto be
bf:
	cA = cz
	goto bg
bh:
	m.StepsLeft = b - 1
	fA = Fn4504(m, e)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		K = e
		L = ax
		N = bu
		O = H
		P = 0
		goto b
	}
	n = fA
	goto bi
bj:
	ay = ax
	goto bk
bl:
	if ay != 0 {
		q = e
		w = ay
		x = n
		y = H
		goto d
	}
	m.StepsLeft = b - 1
	az = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	if az == n {
		q = e
		w = az
		x = n
		y = H
		goto d
	}
	m.StepsLeft = b - 1
	cB = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	cC = base.B2i32(cB == 0)
	if cB == 0 {
		q = e
		w = az
		x = n
		y = cC
		goto d
	}
	I = az
	bw = cC
	goto bm
bn:
	m.StepsLeft = b - 1
	fF = Fn9433(m, e)
	a = m.M
	b = m.StepsLeft
	cD = 1
	fG = m.G1
	if fG == cD {
		K = e
		L = I
		N = n
		O = bw
		P = cD
		goto b
	}
	J = fF
	goto bo
bp:
	if J != 0 {
		q = e
		w = I
		x = n
		y = J
		goto d
	}
	m.StepsLeft = b - 1
	fI = Fn4511(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fJ = Fn4511(m, I)
	a = m.M
	b = m.StepsLeft
	aA = fJ
	aB = fI
	goto bq
br:
	m.StepsLeft = b - 1
	fL = Fn9458(m, e, aB, aA)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		K = e
		L = aA
		N = aB
		O = J
		P = 2
		goto b
	}
	cE = fL
	goto bs
bt:
	m.StepsLeft = b - 1
	fO = Fn5338(m, q)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		K = q
		L = w
		N = x
		O = y
		P = 3
		goto b
	}
	aC = fO
	goto bu
bv:
	m.StepsLeft = b - 1
	fR = Fn9465(m, aC)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		K = aC
		L = w
		N = x
		O = y
		P = 4
		goto b
	}
	cF = fR
	goto bw
bx:
	cG = cF
	goto m
U:
	cH = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(cH))) = bx
	by = base.B2i32(g == 0)
	goto V
W:
	if by != 0 {
		goto n
	}
	if g&3 != 0 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	f6 = base.B2i32(cI&31 == 5)
	if cI&31 == 5 {
		bI = f6
		aI = g
		goto ak
	}
n:
	f7 = *(*int32)(unsafe.Add(a, _consts[47]))
	Q = f7
	goto X
Y:
	cJ = f8
	goto Z
aa:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(d == 4) != 0 {
		goto by
	}
	bz = Q
bz:
	gc = m.G1
	if gc == 0 {
		goto bA
	}
bB:
	aE = bz
	goto ab
by:
	m.StepsLeft = b - 1
	ga = Fn9884(m, 25246150, 7)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		h = c
		i = Q
		j = g
		k = 4
		goto a
	}
	bz = ga
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[47])) = bz
	goto bB
ac:
	bA = 0
	ge = m.G1
	if ge == 2 {
		goto bC
	}
	aF = g
	bB = aE
	bC = bA
	bD = bA
	bE = g
bD:
	gp = m.G1
	gq = m.G1
	if gq == 2 {
		goto bE
	}
	cK = bA
bF:
	if base.B2i32(gp == 0)|base.B2i32(cK == 0) != 0 {
		goto bG
	}
	cM = aF
bH:
	gz = m.G1
	if gz == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gJ = m.G1
	if gJ == 1 {
		h = c
		i = aE
		j = g
		k = 5
		goto a
	}
	bF = cN
	goto ad
bC:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 20
	gi = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(R)))
	gk = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aF = gj
	bB = gk
	bC = gl
	bD = gm
	bE = gn
	goto bD
bJ:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = cL
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aF
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = bE
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 20
	cN = 0
	goto o
bE:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	cK = gw
	goto bF
bG:
	cL = 0
	m.StepsLeft = b - 1
	gx = Fn10787(m, aF, bB, bC, bD, bE, cL)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		goto bJ
	}
	cM = gx
	goto bH
bI:
	cN = cM
	goto o
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bF
	aG = c + 12
	goto af
ag:
	bG = 0
	gM = m.G1
	if gM == 2 {
		goto bK
	}
	aH = aG
	cP = bG
bL:
	gT = m.G1
	if gT == 2 {
		goto bM
	}
	cQ = bG
bN:
	g0 = m.G1
	if g0 == 0 {
		goto bO
	}
	r = cP
	cS = bG
bP:
	g1 = m.G1
	if g1 == 0 {
		goto bQ
	}
bR:
	g3 = m.G1
	cT = 0
	if base.B2i32(g3 == cT)|base.B2i32(cQ == cT) != 0 {
		goto bS
	}
	bH = r
bT:
	g6 = m.G1
	if g6 == 0 {
		goto bU
	}
bV:
	cU = bH
bW:
	g7 = m.G1
	if g7 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hh = m.G1
	if hh == 1 {
		h = c
		i = aG
		j = g
		k = 6
		goto a
	}
	cX = cW
	goto ah
bK:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 8
	gQ = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(cO)))
	gS = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	aH = gR
	cP = gS
	goto bL
bY:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = 0
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aH
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = r
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 8
	cW = 0
	goto p
bM:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	cQ = gZ
	goto bN
bO:
	cR = *(*int32)(unsafe.Add(a, uint32(aH)))
	r = cR
	cS = base.B2i32(cR == 0)
	goto bP
bQ:
	if cS != 0 {
		goto q
	}
	if r&3 != 0 {
		goto q
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if g2&31 == 5 {
		cU = r
		goto bW
	}
q:
	goto bR
bS:
	m.StepsLeft = b - 1
	g4 = Fn7561(m, r, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		goto bY
	}
	bH = g4
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bH
	goto bV
bX:
	cW = cU
	goto p
ai:
	hj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cY = hj
	goto aj
al:
	aJ = 0
	hl = m.G1
	if hl == 2 {
		goto bZ
	}
	f = aI
	cZ = aJ
	c0 = aJ
	T = aJ
b0:
	hu = m.G1
	if hu == 2 {
		goto b1
	}
	z = aJ
b2:
	hB = m.G1
	if hB == 0 {
		goto b3
	}
	aL = cZ
	bJ = c0
b4:
	hD = m.G1
	if aL != 0 {
		goto b5
	}
	c3 = 1
b6:
	bK = 0
	hE = m.G1
	if base.B2i32(hE == bK)|base.B2i32(z == bK) != 0 {
		goto b7
	}
	c4 = bK
b8:
	if c4 != 0 {
		goto b9
	}
	o = bJ
ca:
	hH = m.G1
	if hH != 0 {
		goto cb
	}
	aM = base.B2i32(o&-3 == 0)
cc:
	hI = m.G1
	if hI == 0 {
		goto cd
	}
	U = aM
	bL = T
ce:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(z == 1) != 0 {
		goto cf
	}
	V = bL
cg:
	hM = m.G1
	if hM == 0 {
		goto ch
	}
	aO = U
	aP = o
ci:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(z == 2) != 0 {
		goto cj
	}
	c8 = f
ck:
	s = c8
	A = aO
	B = aP
	C = V
e:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(z == 3) != 0 {
		goto cl
	}
	aQ = s
cm:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(z == 4) != 0 {
		goto cn
	}
	c9 = aQ
co:
	hY = m.G1
	if hY == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	h8 = m.G1
	if h8 == 1 {
		h = c
		i = bI
		j = aI
		k = 7
		goto a
	}
	aS = da
	goto am
bZ:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 16
	hp = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(aK)))
	hr = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	f = hq
	cZ = ht
	c0 = hs
	T = hr
	goto b0
c:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = aa
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = W
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = Z
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 16
	da = 0
	goto r
b1:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	z = hA
	goto b2
b3:
	hC = *(*int32)(unsafe.Add(a, uint32(f)))
	c1 = 127
	c2 = int32(uint32(hC)>>22) & c1
	aL = base.B2i32(c2 != c1)
	bJ = c2
	goto b4
b5:
	c3 = hD
	goto b6
b7:
	c4 = c3
	goto b8
b9:
	m.StepsLeft = b - 1
	hF = Fn4504(m, f)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		W = f
		X = aL
		Y = bJ
		Z = T
		aa = 0
		goto c
	}
	o = hF
	goto ca
cb:
	aM = aL
	goto cc
cd:
	if aM != 0 {
		s = f
		A = aM
		B = o
		C = T
		goto e
	}
	m.StepsLeft = b - 1
	aN = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	if aN == o {
		s = f
		A = aN
		B = o
		C = T
		goto e
	}
	m.StepsLeft = b - 1
	c5 = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	c6 = base.B2i32(c5 == 0)
	if c5 == 0 {
		s = f
		A = aN
		B = o
		C = c6
		goto e
	}
	U = aN
	bL = c6
	goto ce
cf:
	m.StepsLeft = b - 1
	hK = Fn9433(m, f)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	hL = m.G1
	if hL == c7 {
		W = f
		X = U
		Y = o
		Z = bL
		aa = c7
		goto c
	}
	V = hK
	goto cg
ch:
	if V != 0 {
		s = f
		A = U
		B = o
		C = V
		goto e
	}
	m.StepsLeft = b - 1
	hN = Fn4511(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hO = Fn4511(m, U)
	a = m.M
	b = m.StepsLeft
	aO = hO
	aP = hN
	goto ci
cj:
	m.StepsLeft = b - 1
	hQ = Fn9458(m, f, aP, aO)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		W = f
		X = aO
		Y = aP
		Z = V
		aa = 2
		goto c
	}
	c8 = hQ
	goto ck
cl:
	m.StepsLeft = b - 1
	hT = Fn5338(m, s)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		W = s
		X = A
		Y = B
		Z = C
		aa = 3
		goto c
	}
	aQ = hT
	goto cm
cn:
	m.StepsLeft = b - 1
	hW = Fn9465(m, aQ)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		W = aQ
		X = A
		Y = B
		Z = C
		aa = 4
		goto c
	}
	c9 = hW
	goto co
cp:
	da = c9
	goto r
an:
	db = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(db))) = aS
	aT = c + 8
	goto ao
ap:
	aU = 0
	ib = m.G1
	if ib == 2 {
		goto cq
	}
	ab = aT
	dc = aU
	dd = aU
cr:
	ik = m.G1
	if ik == 2 {
		goto cs
	}
	ac = aU
ct:
	ir = m.G1
	if ir == 0 {
		goto cu
	}
	t = dc
	dg = aU
	ad = dd
cv:
	it = m.G1
	if it == 0 {
		goto cw
	}
cx:
	iv = m.G1
	dh = 0
	if base.B2i32(iv == dh)|base.B2i32(ac == dh) != 0 {
		goto cy
	}
	bN = t
cz:
	iy = m.G1
	if iy == 0 {
		goto cA
	}
cB:
	aV = bN
cC:
	iz = m.G1
	if iz != 0 {
		goto cD
	}
	ae = ad + 12
cE:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(ac == 1) != 0 {
		goto cF
	}
	aW = aV
cG:
	iD = m.G1
	if iD == 0 {
		goto cH
	}
	aX = aW
cI:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(ac == 2) != 0 {
		goto cJ
	}
cK:
	iH = m.G1
	if iH == 0 {
		goto cL
	}
	bO = aX
cM:
	iI = m.G1
	if iI == 0 {
		goto cN
	}
	bP = bO
cO:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(ac == 3) != 0 {
		goto cP
	}
cQ:
	iL = m.G1
	if iL == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iV = m.G1
	if iV == 1 {
		h = c
		i = aT
		j = aS
		k = 8
		goto a
	}
	af = dk
	goto aq
cq:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 12
	ig = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(bM)))
	ii = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	ab = ih
	dc = ii
	dd = ij
	goto cr
f:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = a0
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aY
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = ad
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 12
	dk = 0
	goto s
cs:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ac = iq
	goto ct
cu:
	is = m.G0
	de = is - 16
	m.G0 = de
	df = *(*int32)(unsafe.Add(a, uint32(ab)))
	t = df
	dg = base.B2i32(df == 0)
	ad = de
	goto cv
cw:
	if dg != 0 {
		goto t
	}
	if t&3 != 0 {
		goto t
	}
	iu = *(*int32)(unsafe.Add(a, uint32(t)))
	if iu&31 == 5 {
		aV = t
		goto cC
	}
t:
	goto cx
cy:
	m.StepsLeft = b - 1
	iw = Fn7561(m, t, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		aY = ab
		aZ = t
		a0 = 0
		goto f
	}
	bN = iw
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN
	goto cB
cD:
	ae = ab
	goto cE
cF:
	m.StepsLeft = b - 1
	iB = Fn9516(m, aV, ae)
	a = m.M
	b = m.StepsLeft
	di = 1
	iC = m.G1
	if iC == di {
		aY = ae
		aZ = aV
		a0 = di
		goto f
	}
	aW = iB
	goto cG
cH:
	if aW != 0 {
		bO = aW
		goto cM
	}
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	iE = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if iE != 0 {
		bP = dj
		goto cO
	}
	aX = dj
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn4979(m, aX, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		aY = ae
		aZ = aX
		a0 = 2
		goto f
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.G0 = ad + 16
	dk = bO
	goto s
cP:
	m.StepsLeft = b - 1
	Fn4979(m, bP, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		aY = ae
		aZ = bP
		a0 = 3
		goto f
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	a1 = aS
	goto as
at:
	a2 = 0
	iY = m.G1
	if iY == 2 {
		goto cS
	}
	ag = a1
	dl = a2
	dm = a2
cT:
	i6 = m.G1
	if i6 == 2 {
		goto cU
	}
	ah = a2
cV:
	jd = m.G1
	if jd == 0 {
		goto cW
	}
	u = dl
	dp = a2
	ai = dm
cX:
	jf = m.G1
	if jf == 0 {
		goto cY
	}
cZ:
	jh = m.G1
	dq = 0
	if base.B2i32(jh == dq)|base.B2i32(ah == dq) != 0 {
		goto c0
	}
	bS = u
c1:
	jk = m.G1
	if jk == 0 {
		goto c2
	}
c3:
	a3 = bS
c4:
	jl = m.G1
	if jl != 0 {
		goto c5
	}
	aj = ai + 12
c6:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(ah == 1) != 0 {
		goto c7
	}
	a4 = a3
c8:
	jp = m.G1
	if jp == 0 {
		goto c9
	}
	a5 = a4
da:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(ah == 2) != 0 {
		goto db
	}
dc:
	jt = m.G1
	if jt == 0 {
		goto dd
	}
	bT = a5
de:
	ju = m.G1
	if ju == 0 {
		goto df
	}
	bU = bT
dg:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(ah == 3) != 0 {
		goto dh
	}
di:
	jx = m.G1
	if jx == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jH = m.G1
	if jH == 1 {
		h = c
		i = af
		j = a1
		k = 9
		goto a
	}
	a9 = dt
	goto au
cS:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 12
	i2 = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(bR)))
	i4 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	ag = i3
	dl = i4
	dm = i5
	goto cT
g:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = a8
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = a6
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = ai
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 12
	dt = 0
	goto u
cU:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	ah = jc
	goto cV
cW:
	je = m.G0
	dn = je - 16
	m.G0 = dn
	do = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = do
	dp = base.B2i32(do == 0)
	ai = dn
	goto cX
cY:
	if dp != 0 {
		goto v
	}
	if u&3 != 0 {
		goto v
	}
	jg = *(*int32)(unsafe.Add(a, uint32(u)))
	if jg&31 == 5 {
		a3 = u
		goto c4
	}
v:
	goto cZ
c0:
	m.StepsLeft = b - 1
	ji = Fn7561(m, u, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		a6 = ag
		a7 = u
		a8 = 0
		goto g
	}
	bS = ji
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bS
	goto c3
c5:
	aj = ag
	goto c6
c7:
	m.StepsLeft = b - 1
	jn = Fn9516(m, a3, aj)
	a = m.M
	b = m.StepsLeft
	dr = 1
	jo = m.G1
	if jo == dr {
		a6 = aj
		a7 = a3
		a8 = dr
		goto g
	}
	a4 = jn
	goto c8
c9:
	if a4 != 0 {
		bT = a4
		goto de
	}
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	jq = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if jq != 0 {
		bU = ds
		goto dg
	}
	a5 = ds
	goto da
db:
	m.StepsLeft = b - 1
	Fn4979(m, a5, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		a6 = aj
		a7 = a5
		a8 = 2
		goto g
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	m.G0 = ai + 16
	dt = bT
	goto u
dh:
	m.StepsLeft = b - 1
	Fn4979(m, bU, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		a6 = aj
		a7 = bU
		a8 = 3
		goto g
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ba = 0
	jJ = m.G1
	if jJ == 2 {
		goto dk
	}
	bW = af
	al = a9
	du = ba
	dv = ba
	bb = ba
dl:
	jT = m.G1
	if jT == 2 {
		goto dm
	}
	bc = ba
dn:
	j0 = m.G1
	if j0 == 0 {
		goto do
	}
	bd = du
	am = dv
dp:
	j2 = m.G1
	if j2 == 0 {
		goto dq
	}
	an = bd
dr:
	j3 = m.G1
	dx = 0
	if base.B2i32(j3 == dx)|base.B2i32(bc == dx) != 0 {
		goto ds
	}
	bX = al
dt:
	j6 = m.G1
	if j6 == 0 {
		bh = bX
		dC = an
		dD = bb
		goto du
	}
	be = bX
	dz = an
dv:
	j7 = m.G1
	if j7 == 0 {
		goto dw
	}
	bf = dz
	bg = bb
dx:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(bc == 1) != 0 {
		goto dy
	}
	dB = be
dz:
	bh = dB
	dC = bf
	dD = bg
du:
	kc = m.G1
	if kc == 0 {
		goto dA
	}
	bY = dC
	bZ = dD
dB:
	kd = m.G1
	if kd == 0 {
		goto dC
	}
	bi = bY
dD:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(bc == 2) != 0 {
		goto dE
	}
	dF = bi
dF:
	dG = dF
dG:
	ki = m.G1
	if ki == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ks = m.G1
	if ks == 1 {
		h = c
		i = af
		j = a9
		k = 10
		goto a
	}
	b4 = dH
	goto aw
dk:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 20
	jN = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = *(*int32)(unsafe.Add(a, uint32(ak)))
	jP = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	jS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bW = jO
	al = jS
	du = jP
	dv = jQ
	bb = jR
	goto dl
h:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = b3
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bW
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = b2
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 20
	dH = 0
	goto w
dm:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 4
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	bc = jZ
	goto dn
do:
	j1 = m.G0
	dw = j1 - 16
	m.G0 = dw
	bd = 0
	am = dw
	goto dp
dq:
	if bd != 0 {
		be = al
		dz = bd
		goto dv
	}
	an = am + 12
	goto dr
ds:
	dy = 1
	m.StepsLeft = b - 1
	j4 = Fn12442(m, al, an, 28744596, 28744600, dy)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == dy {
		b0 = al
		b1 = an
		b2 = bb
		b3 = 0
		goto h
	}
	bX = j4
	goto dt
dw:
	j8 = *(*int32)(unsafe.Add(a, _consts[49]))
	bf = am + 12
	bg = j8
	goto dx
dy:
	m.StepsLeft = b - 1
	ka = Fn12469(m, be, bf, 28744596, bg)
	a = m.M
	b = m.StepsLeft
	dA = 1
	kb = m.G1
	if kb == dA {
		b0 = be
		b1 = bf
		b2 = bg
		b3 = dA
		goto h
	}
	dB = ka
	goto dz
dA:
	dE = -1
	bY = dE
	bZ = base.B2i32(bh != dE)
	goto dB
dC:
	if bZ != 0 {
		ke = *(*int32)(unsafe.Add(a, _consts[50]))
		bi = ke
		goto dD
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = 44
	dG = bY
	goto dG
dE:
	m.StepsLeft = b - 1
	kg = Fn12424(m, bW, bh, bi)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		b0 = bh
		b1 = bi
		b2 = bZ
		b3 = 2
		goto h
	}
	dF = kg
	goto dF
dH:
	m.G0 = am + 16
	dH = dG
	goto w
ax:
	b5 = b4
	goto ay
az:
	if b5 != 0 {
		dI = c
		goto aE
	}
	kv = *(*int32)(unsafe.Add(a, _consts[48]))
	kw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = kx
	b6 = kv
	b7 = kw
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5499(m, 25242256, b6, b7, bj)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		h = bj
		i = b6
		j = b7
		k = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.G0 = dI + 16
	m.StepsLeft = b
	return 1
}
func Fn5625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aR, aS, aT, aU, aV, j, aW, aX, aY, aZ, a0, a1, a2, c, f int32
	var g, aw, F, y, i, a3, a4, a5, a6, a7, a8, a9, z, ba, G, bb int32
	var ax, ay, bc, ad, H, bd, ae, d, be, bf, az, aA, bg, I, af, bh int32
	var ag, bi, bj, bk, l, bl, aB, ah, ai, aC, aD, aj, bm, aE, n, o int32
	var p, J, A, K, L, bn, aF, bo, bp, B, q, aG, aH, bq, br, bs int32
	var N, O, bt, aI, bu, bv, C, P, h, D, bw, ak, bx, aJ, by, Q int32
	var r, bz, al, e, bA, bB, aK, aL, bC, R, am, bD, an, bE, bF, bG int32
	var s, bH, aM, ao, S, T, ap, bI, aN, t, u, v, w, U, aq, ar int32
	var as, at, bJ, bK, bL, E, aO, aP, V, aQ, bM, bN, bO, au, av, bP int32
	var bQ, bR, bS, W, X, Y, Z, aa, ab, ac, bT, bU, bV, bW, bX, bY int32
	var k, bZ, b0, b1 int32
	var b2, b3 int64
	x = 0
	aR = m.G1
	if aR == 2 {
		goto f
	}
	c = l0
	f = l1
	g = l2
	aw = x
	F = x
	y = x
	i = x
g:
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	z = x
i:
	ba = m.G1
	if ba != 0 {
		goto j
	}
	G = base.B2i32(c == 0)
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	ad = G
	H = F
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	J = ad
	A = H
	K = y
	L = i
o:
	bn = m.G1
	aF = 0
	if base.B2i32(bn == aF)|base.B2i32(z == aF) != 0 {
		goto p
	}
q:
	bp = m.G1
	if bp == 0 {
		C = J
		P = A
		h = K
		D = L
		goto d
	}
	B = J
	q = A
	aG = K
	aH = L
r:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	N = aG
	O = aH
t:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(z == 1) != 0 {
		goto u
	}
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
x:
	C = B
	P = q
	h = N
	D = O
d:
	bw = m.G1
	if bw != 0 {
		goto y
	}
	ak = base.B2i32(f == 0)
z:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	Q = ak
	r = P
B:
	bz = m.G1
	if bz == 0 {
		goto C
	}
	U = Q
	aq = g
	ar = C
	as = r
	at = h
D:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(z == 2) != 0 {
		goto E
	}
F:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	E = U
	aO = aq
	aP = ar
	V = as
	aQ = at
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	au = aO
	av = aP
J:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(z == 3) != 0 {
		goto K
	}
L:
	bR = m.G1
	if bR == 0 {
		goto M
	}
e:
	bS = m.G1
	if bS == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 28
	aV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	c = aW
	f = aX
	g = aY
	aw = aZ
	F = a0
	y = a1
	i = a2
	goto g
c:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ac
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ab
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 28
	m.StepsLeft = b
	return 0
h:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	z = a9
	goto i
j:
	G = aw
	goto k
l:
	if G != 0 {
		C = G
		P = F
		h = y
		D = i
		goto d
	}
	ax = c & 3
	if ax != 0 {
		C = ax
		P = F
		h = y
		D = i
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(ay)))
	ad = ay
	H = bc
	goto m
n:
	if H != 0 {
		B = ad
		q = H
		aG = y
		aH = i
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(ae+16))))
	be = base.B2i32(d&256 == 0)
	if d&256 == 0 {
		n = d
		o = be
		p = i
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	az = 0
	aA = base.B2i32(bf == az)
	if aA == az {
		goto O
	}
	bj = base.B2i32(d&64 == 0)
	if d&64 == 0 {
		n = bj
		o = aA
		p = i
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	l = bk
P:
	b2 = *(*int64)(unsafe.Add(a, uint32(l+8)))
	bl = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aB = base.I32_wrap_i64(int64(uint64(b2*base.I64_extend_i32_u(c-bl)) >> 48))
	ah = int32(1) << (uint(aB) % 32)
	ai = int32(uint32(aB)>>3)&8188 + l + 1852
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah&aC != 0 {
		n = l
		o = ai
		p = ah
		goto a
	}
	aD = int32(int64(ah) | int64(aC))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD
	aj = l + 24
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	aE = bm + 1
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(aE)
	n = aj
	o = aE
	p = aD
a:
	J = n
	A = ae
	K = o
	L = p
	goto o
O:
	bg = base.B2i32(d&64 == 0)
	if d&64 == 0 {
		n = d
		o = bg
		p = i
		goto a
	}
	I = 0
	af = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bh = *(*int32)(unsafe.Add(a, uint32(af+36)))
	ag = base.B2i32(bh != ae)
	bi = base.B2i32(base.B2i32(d&128 == I)&ag == I)
	if base.B2i32(d&128 == I)&ag == I {
		l = af
		goto P
	}
	n = af
	o = bi
	p = ag
	goto a
p:
	m.StepsLeft = b - 1
	Fn5606(m, A, c)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		W = c
		X = g
		Y = J
		Z = A
		aa = K
		ab = L
		ac = 0
		goto c
	}
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	br = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	N = bs
	O = br
	goto t
u:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, c, N)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bu = m.G1
	if bu == aI {
		W = c
		X = g
		Y = B
		Z = q
		aa = N
		ab = O
		ac = aI
		goto c
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	goto x
y:
	ak = c
	goto z
A:
	if ak != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	by = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Q = by
	r = aJ
	goto B
C:
	if Q != 0 {
		E = Q
		aO = g
		aP = C
		V = r
		aQ = h
		goto H
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(al+16))))
	bA = base.B2i32(e&256 == 0)
	if e&256 == 0 {
		t = e
		u = bA
		v = r
		w = h
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	aK = 0
	aL = base.B2i32(bB == aK)
	if aL == aK {
		goto Q
	}
	bF = base.B2i32(e&64 == 0)
	if e&64 == 0 {
		t = bF
		u = aL
		v = r
		w = h
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	s = bG
R:
	b3 = *(*int64)(unsafe.Add(a, uint32(s+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aM = base.I32_wrap_i64(int64(uint64(b3*base.I64_extend_i32_u(f-bH)) >> 48))
	ao = int32(1) << (uint(aM) % 32)
	S = int32(uint32(aM)>>3)&8188 + s + 1852
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if ao&T != 0 {
		t = s
		u = ao
		v = S
		w = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = int32(int64(ao) | int64(T))
	ap = s + 24
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	aN = bI + 1
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(aN)
	t = ap
	u = aN
	v = S
	w = T
b:
	U = al
	aq = t
	ar = u
	as = v
	at = w
	goto D
Q:
	bC = base.B2i32(e&64 == 0)
	if e&64 == 0 {
		t = e
		u = bC
		v = r
		w = h
		goto b
	}
	R = 0
	am = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	bD = *(*int32)(unsafe.Add(a, uint32(am+36)))
	an = base.B2i32(bD != al)
	bE = base.B2i32(base.B2i32(e&128 == R)&an == R)
	if base.B2i32(e&128 == R)&an == R {
		s = am
		goto R
	}
	t = am
	u = bE
	v = an
	w = h
	goto b
E:
	m.StepsLeft = b - 1
	Fn5606(m, U, f)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		W = U
		X = aq
		Y = ar
		Z = as
		aa = at
		ab = D
		ac = 2
		goto c
	}
	goto F
G:
	m.StepsLeft = b
	return 0
I:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	au = bO
	av = bN
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32, int32))(m, f, au)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		W = E
		X = au
		Y = av
		Z = V
		aa = aQ
		ab = D
		ac = 3
		goto c
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(V))) = E
	goto e
N:
	m.StepsLeft = b
	return 0
}
func Fn5824(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bG, bH, bI, bJ, bK, d, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, E, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, b2, b3, b4, b5, b6, b7, b8 int32
	var aQ, b9, aR, aS, aT, f, aU, aV, F, aW, G, H, I, t, J, aX int32
	var K, L, N, O, P, Q, ca, R, aY, S, T, n, cb, aZ, a0, U int32
	var g, a1, V, W, X, a2, Y, Z, aa, ab, ac, cc, a3, a4, ad, o int32
	var h, cd, ae, a5, a6, a7, ce, a8, a9, ba, u, v, w, x, y, bb int32
	var af, bc, ag, k, p, cf, cg, bd, be, bf, ah, ai, ch, bg, q, bh int32
	var r, aj, ci, z, cj, ck, bi, ak, bj, bk, cl, l, s, cm, bl, cn int32
	var co, bm, A, B, cp, bn, bo, cq, i, j, cr, al, bp, am, an, ao int32
	var cs, bq, C, ct, br, bs, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var cu, D, cv, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var cw, az, cx, cy, cz, cA, cB, cC, cD, cE, e, cF, cG, cH int32
	c = 0
	bG = m.G1
	if bG == 2 {
		goto b
	}
	E = l0
	aA = c
	aB = c
	aC = c
	aD = c
	aE = c
	aF = c
	aG = c
	aH = c
	aI = c
	aJ = c
	aK = c
	aL = c
	aM = c
	aN = c
	aO = c
	aP = c
c:
	b2 = m.G1
	if b2 == 2 {
		goto d
	}
	aQ = c
e:
	b9 = m.G1
	if b9 == 0 {
		goto f
	}
	aT = aA
	f = aB
	aU = aH
g:
	aV = aT
	F = aC
	aW = aD
	G = aE
	H = aF
	I = aG
	t = aU
	J = aI
	aX = aJ
	K = aK
	L = aL
	N = aM
	O = aN
	P = aO
	Q = aP
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = m.G1
	if ca == 0 {
		goto i
	}
	S = aV
	T = aW
	n = aX
j:
	cb = m.G1
	if S != 0 {
		goto k
	}
	aZ = 1
l:
	if aZ != 0 {
		goto m
	}
	bu = F
	bv = T
	bw = G
	bx = H
	by = I
	bz = J
	bA = K
	bB = L
	bC = N
	bD = O
	bE = P
	bF = Q
n:
	cw = m.G1
	if cw == 0 {
		goto o
	}
p:
	cy = m.G1
	if cy == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
b:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 68
	bK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = bL
	aA = b1
	aB = bM
	aC = bN
	aD = bO
	aE = bP
	aF = bQ
	aG = bS
	aH = bR
	aI = b0
	aJ = bT
	aK = bU
	aL = bV
	aM = bW
	aN = bX
	aO = bY
	aP = bZ
	goto c
s:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = bo
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = y
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 68
	m.StepsLeft = b
	return
d:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aQ = b8
	goto e
f:
	aR = m.G0
	aS = aR - 48
	m.G0 = aS
	aT = aR
	f = aS
	aU = 0
	goto g
i:
	R = t*88 + E + 80
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	S = base.B2i32(aY == R)
	T = aY
	n = R
	goto j
k:
	aZ = cb
	goto l
m:
	a0 = S
	U = F
	g = T
	a1 = G
	V = H
	W = I
	X = J
	a2 = K
	Y = L
	Z = N
	aa = O
	ab = P
	ac = Q
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = m.G1
	if cc == 0 {
		goto u
	}
	ad = a0
	o = a1
	h = a2
v:
	cd = m.G1
	if cd == 0 {
		goto w
	}
	a8 = ad
	a9 = W
	ba = X
	u = Y
	v = Z
	w = aa
	x = ab
	y = ac
x:
	bb = a8
	af = U
	bc = o
	ag = V
	k = a9
	p = ba
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = m.G1
	if cf == 0 {
		goto z
	}
	ah = bb
	ai = bc
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	bg = ah
C:
	q = bg
	bh = af
	r = ai
	aj = ag
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = m.G1
	if ci != 0 {
		goto E
	}
	z = base.B2i32(r&1 == 0)
F:
	cj = m.G1
	if cj == 0 {
		goto G
	}
	A = z
	B = aj
H:
	cp = m.G1
	bn = 0
	if base.B2i32(cp == bn)|base.B2i32(aQ == bn) != 0 {
		goto I
	}
J:
	i = A
	j = B
a:
	cr = m.G1
	if cr == 0 {
		goto K
	}
	bp = r
L:
	am = i
	an = bp
	ao = j
M:
	cs = m.G1
	if cs == 0 {
		goto N
	}
	br = k
	bs = p
O:
	ap = am
	aq = an
	ar = ao
	as = br
	at = bs
	au = u
	av = v
	aw = w
	ax = x
	ay = y
P:
	cu = m.G1
	if cu == 0 {
		goto Q
	}
	bt = g
R:
	bu = ap
	bv = bt
	bw = aq
	bx = ar
	by = as
	bz = at
	bA = h
	bB = au
	bC = av
	bD = aw
	bE = ax
	bF = ay
	goto n
u:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(g-34))))
	a4 = int32(uint32(a3+31) >> 5)
	ad = base.B2i32(a4 == 0)
	o = a3
	h = a4
	goto v
w:
	if ad != 0 {
		ap = U
		aq = o
		ar = V
		as = W
		at = X
		au = Y
		av = Z
		aw = aa
		ax = ab
		ay = ac
		goto P
	}
	ae = -1
	if o&31 != 0 {
		goto S
	}
	a5 = ae
T:
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(g-36))))
	a7 = g - 48
	ce = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = a7
	a9 = 0
	ba = ce
	u = g + 264
	v = a5
	w = h - 1
	x = a6
	y = a6 << 5
	goto x
S:
	a5 = int32(int64(ae<<(uint(o)%32)) ^ int64(ae))
	goto T
z:
	cg = *(*int32)(unsafe.Add(a, uint32(u+k<<2)))
	bd = -1
	if k != w {
		goto U
	}
	be = v
V:
	bf = (cg ^ bd) & be
	ah = base.B2i32(bf == 0)
	ai = bf
	goto A
U:
	be = bd
	goto V
B:
	if ah != 0 {
		am = af
		an = ai
		ao = ag
		goto M
	}
	bg = p
	goto C
E:
	z = bh
	goto F
G:
	if z != 0 {
		i = z
		j = aj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	bi = ck & 31
	ak = base.B2i32(30 < uint32(bi))
	if ak == 0 {
		goto W
	}
X:
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	cl = base.B2i32(bk&128 == 0)
	if bk&128 == 0 {
		i = cl
		j = ak
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	s = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if s == 0 {
		i = l
		j = s
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l+28)))
	bl = *(*int32)(unsafe.Add(a, uint32(cm+16)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bl+526))))
	if cn&128 == 0 {
		i = l
		j = s
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bm
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8388608
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bm
	A = f + 4
	B = bl + 520
	goto H
W:
	bj = int32(1) << (uint(bi) % 32) & 1610612737
	if bj != 0 {
		i = bj
		j = ak
		goto a
	}
	goto X
I:
	bo = 0
	m.StepsLeft = b - 1
	Fn11396(m, A, B, bo)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto s
	}
	goto J
K:
	al = int32(uint32(r) >> 1)
	if al != 0 {
		q = q + x
		bh = i
		r = al
		aj = j
		goto D
	}
	bp = al
	goto L
N:
	bq = p + y
	C = k + 1
	ct = base.B2i32(h != C)
	if h != C {
		bb = ct
		af = am
		bc = an
		ag = ao
		k = C
		p = bq
		goto y
	}
	br = C
	bs = bq
	goto O
Q:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	cv = base.B2i32(n != D)
	if n != D {
		a0 = cv
		U = ap
		g = D
		a1 = aq
		V = ar
		W = as
		X = at
		a2 = h
		Y = au
		Z = av
		aa = aw
		ab = ax
		ac = ay
		goto t
	}
	bt = D
	goto R
o:
	az = t + 1
	cx = base.B2i32(az != 5)
	if az != 5 {
		aV = cx
		F = bu
		aW = bv
		G = bw
		H = bx
		I = by
		t = az
		J = bz
		aX = n
		K = bA
		L = bB
		N = bC
		O = bD
		P = bE
		Q = bF
		goto h
	}
	goto p
q:
	m.G0 = f + 48
	goto r
}
func Fn5949(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, br, bs, bt, bu, bv, o, bw, bx, by, bz, bA, bB, c, ar, as int32
	var H, d, at, bC, bD, bE, bF, bG, bH, bI, j, bJ, bK, au, av, h int32
	var p, k, bL, Y, C, I, bM, aw, bN, ax, bO, bP, bQ, ay, l, bR int32
	var q, bS, Z, J, aa, az, aA, bT, bU, bV, ab, aB, aC, ac, aD, aE int32
	var aF, ad, aG, ae, af, e, bW, D, bX, bY, bZ, b0, b1, r, b2, b3 int32
	var b4, b5, b6, b7, s, K, L, aH, aI, aJ, b8, b9, ca, cb, cc, cd int32
	var ce, ag, cf, cg, N, aK, aL, ch, ci, cj, O, E, ah, ck, aM, aN int32
	var cl, cm, i, cn, co, aO, t, ai, P, aj, cp, aP, aQ, aR, aS, cq int32
	var aT, aU, aV, aW, aX, cr, aY, cs, ct, aZ, a0, a1, a2, a3, cu, cv int32
	var cw, cx, cy, cz, u, cA, cB, cC, a4, a5, cD, f, cE, cF, a6, cG int32
	var a7, g, F, cH, cI, cJ, cK, cL, cM, cN, cO, ak, cP, al, cQ, a8 int32
	var cR, a9, ba, Q, R, S, T, cS, cT, cU, am, cV, cW, bb, bc, bd int32
	var be, cX, U, V, W, X, cY, cZ, c0, bf, bg, bh, bi, c1, c2, an int32
	var c3, c4, c5, v, w, x, y, z, A, c6, c7, c8, c9, da, db, B int32
	var dc, dd, de int32
	var ao, bj, G, bk, bl, ap, bm, bn, bo, bp, bq, df, dg, dh, di, dj int64
	var aq int64
	_ = cI
	n = 0
	br = m.G1
	if br == 2 {
		goto g
	}
	c = l0
	ar = n
	as = n
	H = n
	d = n
	at = n
h:
	bC = m.G1
	if bC == 2 {
		goto i
	}
	j = n
j:
	bJ = m.G1
	if bJ == 0 {
		goto k
	}
	h = ar
	p = as
	k = at
l:
	bL = m.G1
	if bL == 0 {
		goto m
	}
	C = p
	I = H
n:
	bM = m.G1
	if C != 0 {
		goto o
	}
	aw = 1
p:
	if aw != 0 {
		goto q
	}
	l = h
r:
	bR = m.G1
	if bR == 0 {
		goto s
	}
	q = C
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	af = l
	e = I
v:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	f = q
x:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	g = af
	F = d
z:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
B:
	cK = m.G1
	if cK == 0 {
		goto C
	}
D:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	cO = m.G1
	if cO == 0 {
		goto G
	}
	ba = f
H:
	Q = g
	R = ba
	S = e
	T = F
b:
	cS = m.G1
	if cS == 0 {
		goto I
	}
J:
	bb = Q
	bc = R
	bd = S
	be = T
K:
	cX = m.G1
	if cX == 0 {
		goto L
	}
	U = bb
	V = bc
	W = bd
	X = be
d:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
N:
	c0 = m.G1
	if c0 == 0 {
		goto O
	}
	bf = U
	bg = V
	bh = W
	bi = X
P:
	c1 = m.G1
	if c1 == 0 {
		goto Q
	}
	an = c
R:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
T:
	c5 = m.G1
	if c5 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	by = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = bw
	ar = bB
	as = bA
	H = bx
	d = by
	at = bz
	goto h
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = A
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(B))) = v
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	m.StepsLeft = b
	return 0
i:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	j = bI
	goto j
k:
	bK = m.G0
	au = bK - 16
	m.G0 = au
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	h = av
	p = av & 16777216
	k = au
	goto l
m:
	if p != 0 {
		bb = h
		bc = p
		bd = H
		be = d
		goto K
	}
	if c == 0 {
		U = h
		V = p
		W = H
		X = d
		goto d
	}
	Y = c & 3
	if Y|h&2048 != 0 {
		U = h
		V = p
		W = Y
		X = d
		goto d
	}
	C = base.B2i32(h&16415 != 16389)
	I = Y
	goto n
o:
	aw = bM
	goto p
q:
	bN = m.G1
	ax = 0
	if base.B2i32(bN == ax)|base.B2i32(j == ax) != 0 {
		goto V
	}
W:
	bP = m.G1
	if bP != 0 {
		goto X
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = bQ
Y:
	l = ay
	goto r
V:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		v = c
		w = h
		x = C
		y = I
		z = d
		A = 0
		goto a
	}
	goto W
X:
	ay = h
	goto Y
s:
	if 33554432 <= uint32(l) {
		bf = l
		bg = C
		bh = I
		bi = d
		goto P
	}
	q = l & 32768
	goto t
u:
	if q == 0 {
		goto Z
	}
	aG = c + 16
	ae = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if ae == 0 {
		goto aa
	}
	af = ae
	e = aG
	goto v
Z:
	Z = int32(uint32(l)>>20) & 15
	if Z == 0 {
		Q = l
		R = q
		S = Z
		T = d
		goto b
	}
	J = c + 16
	aa = c + 20
	az = Z
	aA = d
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bT != 0 {
		goto ac
	}
	ac = aA
ad:
	aD = 1
	aE = J + aD
	aF = aa + 8
	ad = az - aD
	if ad != 0 {
		J = aE
		aa = aF
		az = ad
		aA = ac
		goto ab
	}
	Q = aE
	R = aF
	S = ad
	T = ac
	goto b
ac:
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	bV = *(*int32)(unsafe.Add(a, _consts[55]))
	ao = base.I64_extend_i32_u(bV+bU) + 2198850233
	bj = 0
	G = 32
	bk = 772520036
	bl = int64(uint64(ao) >> (uint(G) % 64))
	ap = 4294967295
	bm = 3924458997
	bn = ao & ap
	bo = bm * bn
	bp = int64(uint64(bo)>>(uint(G)%64)) + bm*bl
	bq = bn*bk + bp&ap
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ao*bj + bj + bk*bl + int64(uint64(bp)>>(uint(G)%64)) + int64(uint64(bq)>>(uint(G)%64))
	*(*int64)(unsafe.Add(a, uint32(k))) = bo&ap | bq<<(uint(G)%64)
	df = *(*int64)(unsafe.Add(a, uint32(k)+8))
	dg = *(*int64)(unsafe.Add(a, uint32(k)))
	ab = base.I32_wrap_i64(df^dg) & 255
	aB = 1
	if uint32(aB) < uint32(ab) {
		goto ae
	}
	aC = aB
af:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aC)
	ac = ab
	goto ad
ae:
	aC = ab
	goto af
aa:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 27748912
	Q = ae
	R = q
	S = aG
	T = d
	goto b
w:
	D = 0
	bX = m.G1
	if bX == 2 {
		goto ag
	}
	s = D
	K = 8
	L = 40
	aH = D
	aI = D
	aJ = D
ah:
	b8 = m.G1
	if b8 == 2 {
		goto ai
	}
	ag = D
aj:
	cf = m.G1
	if cf == 0 {
		goto ak
	}
	O = aH
	E = aI
	ah = aJ
al:
	ck = m.G1
	aM = 0
	if base.B2i32(ck == aM)|base.B2i32(ag == aM) != 0 {
		goto am
	}
	i = L
an:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto ao
	}
	aO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if i&3 != 0 {
		ai = s
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t&31 != 26 {
		ai = t
		goto c
	}
	if t&127002 == 53274 {
		ai = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t & -131078
	aQ = t
	aR = aO
	aS = E
ap:
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	aT = aQ
	aU = aR
	aV = aS
	aW = base.B2i32(cq&64 == 0)
aq:
	if aW != 0 {
		goto ar
	}
	aX = 1
as:
	if aX != 0 {
		goto at
	}
au:
	ct = m.G1
	if ct == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = 1
	cD = m.G1
	if cD == a5 {
		v = c
		w = af
		x = q
		y = e
		z = d
		A = a5
		goto a
	}
	f = a4
	goto x
ag:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 24
	b1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = b2
	K = b7
	L = b3
	aH = b4
	aI = b5
	aJ = b6
	goto ah
f:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = a3
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ah
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 24
	a4 = 0
	goto e
ai:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ag = ce
	goto aj
ak:
	cg = m.G0
	N = cg - 16
	m.G0 = N
	m.StepsLeft = b - 1
	aK = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aK
	aL = 12
	ch = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+aL)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+328)))
	O = N
	E = cj
	ah = N + aL
	goto al
am:
	aN = 1
	m.StepsLeft = b - 1
	cl = Fn5539(m, E, s, K, aN, L, ah)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == aN {
		aZ = s
		a0 = K
		a1 = L
		a2 = E
		a3 = 0
		goto f
	}
	i = cl
	goto an
ao:
	aT = s
	aU = K
	aV = E
	aW = s
	goto aq
c:
	P = int32(uint32(aO-12) >> 2)
	aj = 127
	cp = base.B2i32(uint32(P) < uint32(aj))
	if uint32(P) < uint32(aj) {
		goto aw
	}
	aP = aj
ax:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aP<<19 | 1610612736
	aQ = ai
	aR = P
	aS = cp
	goto ap
aw:
	aP = P
	goto ax
ar:
	aX = cn
	goto as
at:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(ag == 1) != 0 {
		goto ay
	}
az:
	goto au
ay:
	m.StepsLeft = b - 1
	Fn5540(m, i)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cs = m.G1
	if cs == aY {
		aZ = aT
		a0 = aU
		a1 = i
		a2 = aV
		a3 = aY
		goto f
	}
	goto az
av:
	m.G0 = O + 16
	a4 = i
	goto e
y:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 2
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cF | 16777216
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&32768 == 0 {
		goto aA
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a7 = cG
aB:
	g = f + 16
	F = a7
	goto z
aA:
	a7 = int32(uint32(a6)>>16) & 15
	goto aB
A:
	m.StepsLeft = b - 1
	cI = Fn9306(m, g, 27748912, F)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		v = c
		w = g
		x = f
		y = e
		z = F
		A = 2
		goto a
	}
	goto B
C:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cL | 32768
	goto D
E:
	m.StepsLeft = b - 1
	Fn5884(m, c, 2847, f)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		v = c
		w = g
		x = f
		y = e
		z = F
		A = 3
		goto a
	}
	goto F
G:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&32768 != 0 {
		goto aC
	}
	a9 = ak
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 | 32768
	dh = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dj
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = aq
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aq
	ba = ak
	goto H
aC:
	cP = *(*int32)(unsafe.Add(a, uint32(e+20)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 5 <= uint32(al) {
		goto aE
	}
	a8 = 0
aF:
	m.StepsLeft = b - 1
	Fn5740(m, cP, int32(int64(a8)+int64(int32(12)<<(uint(al)%32))))
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = cR
	goto aD
aE:
	cQ = *(*int32)(unsafe.Add(a, uint32(al<<3)+uint32(_consts[56])))
	a8 = cQ << 2
	goto aF
I:
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cT | 16777216
	cU = m.G0
	am = cU - 16
	m.G0 = am
	cV = *(*int32)(unsafe.Add(a, _consts[57]))
	if cV == 0 {
		goto aG
	}
aH:
	m.G0 = am + 16
	goto J
aG:
	m.StepsLeft = b - 1
	cW = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cW
	goto aH
L:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
M:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		v = c
		w = U
		x = V
		y = W
		z = X
		A = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	c2 = *(*int32)(unsafe.Add(a, _consts[54]))
	an = c2
	goto R
S:
	m.StepsLeft = b - 1
	Fn4979(m, an, 25231000, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		v = an
		w = bf
		x = bg
		y = bh
		z = bi
		A = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5964(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cv, cw, cx, cy, cz, f, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var d, a3, G, H, A, P, a4, a5, j, cJ, cK, cL, cM, cN, cO, cP int32
	var g, cQ, a6, a7, Q, k, as, cR, a8, at, cS, a9, au, cT, cU, cV int32
	var cW, cX, ba, cY, cZ, av, bb, c0, aw, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, bc, c9, da, ax, db, bd, dc, dd, ay, de, df, dg, dh, di, dj int32
	var be, dk, dl, dm, bf, dn, h, do, B, dp, dq, dr, ds, dt, I, du int32
	var dv, dw, dx, dy, bg, bh, bi, az, R, dz, dA, dB, dC, dD, dE, dF int32
	var S, dG, dH, bj, dI, dJ, J, T, U, dK, bk, dL, bl, dM, dN, aA int32
	var dO, V, dP, bm, W, dQ, dR, bn, dS, K, dT, bo, bp, aB, aC, dU int32
	var dV, dW, bq, dX, br, dY, aD, aE, aF, aG, dZ, d0, d1, d2, d3, d4 int32
	var L, d5, d6, d7, bs, bt, d8, c, d9, ea, X, eb, Y, ec, N, ed int32
	var ee, ef, eg, eh, Z, ei, ej, ek, el, aa, bu, bv, bw, em, en, eo int32
	var ep, eq, er, es, bx, et, eu, aH, by, bz, bA, bB, bC, ev, ab, ew int32
	var bD, ac, bE, ad, ex, bF, ey, bG, bH, bI, bJ, bK, ez, aI, aJ, eA int32
	var bL, aK, eB, eC, eD, eE, eF, eG, eH, eI, ae, eJ, eK, eL, eM, bM int32
	var eN, bN, bO, af, aL, ag, eO, bP, bQ, l, x, bR, eP, bS, bT, eQ int32
	var aM, ah, ai, eR, C, y, eS, bU, eT, aN, eU, eV, eW, eX, eY, aj int32
	var eZ, e0, e1, e2, ak, aO, bV, bW, e3, e4, e5, e6, e7, e8, e9, bX int32
	var fa, fb, fc, aP, aQ, fd, bY, fe, ff, bZ, fg, fh, fi, fj, fk, fl int32
	var fm, al, fn, fo, fp, b0, fq, aR, fr, am, fs, aS, ft, fu, fv, fw int32
	var fx, an, fy, fz, fA, fB, ao, aT, b1, b2, fC, fD, fE, fF, fG, fH int32
	var fI, b3, fJ, fK, fL, aU, aV, fM, b4, fN, fO, b5, fP, fQ, fR, fS int32
	var fT, fU, fV, ap, fW, fX, fY, b6, fZ, b7, aq, f0, f1, f2, b8, aW int32
	var b9, aX, f3, aY, ca, cb, cc, cd, ce, cf, cg, f4, ch, ci, n, f5 int32
	var cj, f6, f7, aZ, f8, ck, f9, cl, cm, ga, cn, D, co, cp, O, cq int32
	var cr, E, F, gb, cs, gc, gd, a0, ge, ar, a1, gf, gg, gh, z, gi int32
	var gj, gk, ct, a2, gl, gm, gn, gp, cu, gq, gr, o, p, q, r, s int32
	var t, u, v, w, gs, gt, gu, gv, gw, gx, i, gy, gz, gA int32
	e = 0
	cv = m.G1
	if cv == 2 {
		goto o
	}
	d = l0
	a3 = e
	G = e
	H = e
	A = e
	P = e
	a4 = e
	a5 = e
	j = e
p:
	cJ = m.G1
	if cJ == 2 {
		goto q
	}
	g = e
r:
	cQ = m.G1
	if cQ == 0 {
		goto s
	}
	Q = a3
	k = a4
	as = a5
t:
	cR = m.G1
	if d != 0 {
		goto u
	}
	a8 = 1
v:
	at = 0
	cS = m.G1
	if base.B2i32(cS == at)|base.B2i32(g == at) != 0 {
		goto w
	}
	a9 = at
x:
	if a9 != 0 {
		goto y
	}
	h = as
z:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	c = P
B:
	d9 = m.G1
	if d9 == 0 {
		goto C
	}
	X = Q
D:
	eb = m.G1
	if eb == 0 {
		goto E
	}
	Y = X
F:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
H:
	bM = Y
I:
	eN = m.G1
	if eN == 0 {
		goto J
	}
	af = bM
	aL = G
	ag = H
K:
	eO = m.G1
	if eO == 0 {
		goto L
	}
	bP = ag
M:
	bQ = af
	l = aL
	x = bP
	bR = A
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = m.G1
	if eP == 0 {
		goto O
	}
	ah = bQ
	ai = bR
P:
	eR = m.G1
	if eR == 0 {
		goto Q
	}
	C = ah
	y = ai
R:
	eS = m.G1
	if C != 0 {
		goto S
	}
	bU = 1
T:
	if bU != 0 {
		goto U
	}
	am = l
V:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
	b7 = am
X:
	aq = b7
Y:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	b8 = C
aa:
	aW = b8
	b9 = aq
	aX = y
ab:
	f3 = m.G1
	if f3 == 0 {
		goto ac
	}
	cb = b9
	cc = x
ad:
	cd = aW
	ce = cb
	cf = cc
	cg = aX
ae:
	f4 = m.G1
	if f4 == 0 {
		goto af
	}
	cm = cd
ag:
	ga = m.G1
	if ga == 0 {
		goto ah
	}
	D = cm
	co = cf
	cp = cg
	O = j
ai:
	cq = d
	cr = ce
	E = co
	F = cp
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = m.G1
	if gb == 0 {
		goto ak
	}
	ar = cq
	a1 = cr
al:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(g == 6) != 0 {
		goto am
	}
	z = a1
an:
	gi = m.G1
	if gi == 0 {
		goto ao
	}
	a2 = ar
ap:
	gl = m.G1
	if gl == 0 {
		goto aq
	}
ar:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(g == 7) != 0 {
		goto as
	}
b:
	gp = m.G1
	if gp == 0 {
		goto at
	}
c:
	gr = m.G1
	if gr == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 36
	cz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = cA
	a3 = cI
	G = cH
	H = cB
	A = cC
	P = cD
	a4 = cE
	a5 = cF
	j = cG
	goto p
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = w
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = v
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 36
	m.StepsLeft = b
	return 0
q:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	g = cP
	goto r
s:
	a6 = m.G0
	a7 = a6 - 16
	m.G0 = a7
	Q = a6
	k = a7
	as = 0
	goto t
u:
	a8 = cR
	goto v
w:
	a9 = a8
	goto x
y:
	au = 0
	cT = m.G1
	if cT == 2 {
		goto av
	}
	av = au
	bb = au
aw:
	c0 = m.G1
	if c0 != 0 {
		goto ax
	}
	aw = 0
ay:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto az
	}
	bc = au
aA:
	if base.B2i32(c1 == 0)|base.B2i32(bc == 0) != 0 {
		goto aB
	}
	ax = av
aC:
	db = m.G1
	if db == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dn = m.G1
	if dn == 1 {
		o = d
		p = Q
		q = G
		r = H
		s = A
		t = P
		u = as
		v = j
		w = 0
		goto a
	}
	h = bf
	goto z
av:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(ba)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	av = cZ
	bb = cY
	goto aw
aE:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aw
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = av
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	bf = 0
	goto e
ax:
	aw = bb
	goto ay
az:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bc = c8
	goto aA
aB:
	m.StepsLeft = b - 1
	c9 = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aE
	}
	ax = c9
	goto aC
aD:
	if ax < 0 {
		ay = aw
		goto f
	}
	bd = ax & 16777215
	dc = *(*int32)(unsafe.Add(a, _consts[58]))
	if dc <= bd {
		ay = 0
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bd<<4)+uint32(_consts[59])))
	ay = dd
f:
	bf = ay
	goto e
A:
	B = 0
	dp = m.G1
	if dp == 2 {
		goto aF
	}
	bg = B
	bh = B
	bi = B
	az = B
	R = B
aG:
	dz = m.G1
	if dz == 2 {
		goto aH
	}
	S = B
aI:
	dG = m.G1
	if dG == 0 {
		goto aJ
	}
	J = bg
	T = bh
	U = bi
aK:
	dK = m.G1
	if T != 0 {
		goto aL
	}
	bk = 1
aM:
	if bk != 0 {
		goto aN
	}
	V = J
aO:
	dP = m.G1
	if dP == 0 {
		goto aP
	}
	W = T
aQ:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(S == 1) != 0 {
		goto aR
	}
	K = V
aS:
	dT = m.G1
	if dT == 0 {
		goto aT
	}
	aB = W
	aC = R
aU:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(S == 2) != 0 {
		goto aV
	}
	bq = az
aW:
	dX = m.G1
	if dX == 0 {
		goto aX
	}
aY:
	br = K
aZ:
	dY = m.G1
	if dY == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bt = 1
	d8 = m.G1
	if d8 == bt {
		o = d
		p = Q
		q = G
		r = H
		s = A
		t = P
		u = h
		v = j
		w = bt
		goto a
	}
	c = bs
	goto B
aF:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 20
	dt = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(I)))
	dv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bg = du
	bh = dy
	bi = dv
	az = dx
	R = dw
	goto aG
d:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aG
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aD
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = az
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	bs = 0
	goto g
aH:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	S = dF
	goto aI
aJ:
	dH = m.G0
	bj = dH - 16
	m.G0 = bj
	dI = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	dJ = Fn5695(m, 24)
	a = m.M
	b = m.StepsLeft
	J = dI
	T = base.B2i32(dJ == 0)
	U = bj
	goto aK
aL:
	bk = dK
	goto aM
aN:
	dL = m.G1
	bl = 0
	if base.B2i32(dL == bl)|base.B2i32(S == bl) != 0 {
		goto a1
	}
	aA = J
a2:
	dO = m.G1
	if dO == 0 {
		br = aA
		goto aZ
	}
	V = aA
	goto aO
a1:
	m.StepsLeft = b - 1
	dM = Fn5542(m, J, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		aD = J
		aE = T
		aF = R
		aG = 0
		goto d
	}
	aA = dM
	goto a2
aP:
	m.StepsLeft = b - 1
	bm = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bm
	W = bm
	goto aQ
aR:
	m.StepsLeft = b - 1
	dR = Fn5541(m, W, V, 7, 24)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dS = m.G1
	if dS == bn {
		aD = V
		aE = W
		aF = R
		aG = bn
		goto d
	}
	K = dR
	goto aS
aT:
	bo = K + 20
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = K + 12
	*(*int64)(unsafe.Add(a, uint32(bp))) = 0
	aB = bo
	aC = bp
	goto aU
aV:
	m.StepsLeft = b - 1
	dV = Fn5639(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		aD = K
		aE = aB
		aF = aC
		aG = 2
		goto d
	}
	bq = dV
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = bq
	goto aY
a0:
	m.G0 = U + 16
	bs = br
	goto g
C:
	ea = *(*int32)(unsafe.Add(a, _consts[57]))
	X = ea
	goto D
E:
	if X != 0 {
		bM = X
		goto I
	}
	Y = k + 4
	goto F
G:
	N = 0
	ed = m.G1
	if ed == 2 {
		goto a3
	}
	aa = Y
	bu = N
	bv = N
	bw = N
a4:
	em = m.G1
	if em == 2 {
		goto a5
	}
	bx = N
a6:
	et = m.G1
	if et == 0 {
		goto a7
	}
	bD = N
	ac = bu
	bE = bv
	ad = bw
a8:
	ex = m.G1
	if ex == 0 {
		goto a9
	}
	aJ = bE
ba:
	eA = m.G1
	bL = 0
	if base.B2i32(eA == bL)|base.B2i32(bx == bL) != 0 {
		goto bb
	}
h:
	eC = m.G1
	if eC == 0 {
		goto bc
	}
i:
	eM = m.G1
	if eM == 1 {
		o = d
		p = Y
		q = G
		r = H
		s = A
		t = c
		u = h
		v = j
		w = 2
		goto a
	}
	goto H
a3:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 16
	eh = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(Z)))
	ej = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	el = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = ei
	bu = el
	bv = ej
	bw = ek
	goto a4
bd:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aK
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ac
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 16
	goto i
a5:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bx = es
	goto a6
a7:
	eu = m.G0
	aH = eu - 16
	m.G0 = aH
	by = *(*int32)(unsafe.Add(a, _consts[61]))
	bz = *(*int32)(unsafe.Add(a, _consts[57]))
	if bz != 0 {
		ab = bz
		goto j
	}
	m.StepsLeft = b - 1
	bA = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bA
	bB = 0
	bC = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	if bC == bB {
		ab = bB
		goto j
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	ab = ev
j:
	ew = *(*int32)(unsafe.Add(a, uint32(by+44)))
	bD = base.B2i32(ab != ew)
	ac = aH
	bE = ab
	ad = by
	goto a8
a9:
	if bD == 0 {
		goto be
	}
	bH = *(*int32)(unsafe.Add(a, _consts[57]))
	if bH != 0 {
		aI = bH
		goto k
	}
	m.StepsLeft = b - 1
	bI = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bI
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(bI+28)))
	if bK == bJ {
		aI = bJ
		goto k
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	aI = ez
k:
	aJ = aI
	goto ba
be:
	bF = ad + 48
	ey = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = ey + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	*(*int32)(unsafe.Add(a, uint32(aa))) = bG
	goto h
bb:
	aK = 0
	m.StepsLeft = b - 1
	Fn11375(m, aJ, ad, aK, aK, aa)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto bd
	}
	goto h
bc:
	m.G0 = ac + 16
	goto i
J:
	bN = *(*int32)(unsafe.Add(a, _consts[18]))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	af = base.B2i32(bO == 0)
	aL = bO
	ag = bN
	goto K
L:
	if af != 0 {
		cd = af
		ce = aL
		cf = ag
		cg = A
		goto ae
	}
	bP = ag + 4
	goto M
O:
	bS = 61
	m.StepsLeft = b - 1
	bT = Fn12606(m, l, bS)
	a = m.M
	b = m.StepsLeft
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if eQ == bS {
		goto bf
	}
	aM = 0
bg:
	ah = base.B2i32(aM == 0)
	ai = aM
	goto P
bf:
	aM = bT
	goto bg
Q:
	if ah != 0 {
		aW = ah
		b9 = l
		aX = ai
		goto ab
	}
	C = base.B2i32(d == 0)
	y = ai - l
	goto R
S:
	bU = eS
	goto T
U:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(g == 3) != 0 {
		goto bh
	}
	aR = l
bi:
	fr = m.G1
	if fr == 0 {
		aq = aR
		goto Y
	}
	am = aR
	goto V
bh:
	aN = 0
	eU = m.G1
	if eU == 2 {
		goto bj
	}
	ak = l
	aO = y
	bV = aN
	bW = aN
bk:
	e3 = m.G1
	if e3 == 2 {
		goto bl
	}
	bX = aN
bm:
	fa = m.G1
	if fa == 0 {
		goto bn
	}
	aP = bV
	aQ = bW
bo:
	fd = m.G1
	bY = 0
	if base.B2i32(fd == bY)|base.B2i32(bX == bY) != 0 {
		goto bp
	}
	bZ = ak
bq:
	fg = m.G1
	if fg == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fq = m.G1
	if fq == 1 {
		o = d
		p = C
		q = l
		r = x
		s = y
		t = c
		u = h
		v = j
		w = 3
		goto a
	}
	aR = b0
	goto bi
bj:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 16
	eY = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = eZ
	aO = e0
	bV = e2
	bW = e1
	goto bk
bs:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aP
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 16
	b0 = 0
	goto l
bl:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	bX = e9
	goto bm
bn:
	fb = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	fc = Fn4554(m)
	a = m.M
	b = m.StepsLeft
	aP = fb
	aQ = fc
	goto bo
bp:
	m.StepsLeft = b - 1
	fe = Fn9412(m, aP, ak, aO, aQ)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		goto bs
	}
	bZ = fe
	goto bq
br:
	b0 = bZ
	goto l
W:
	aS = 0
	ft = m.G1
	if ft == 2 {
		goto bt
	}
	ao = am
	aT = y
	b1 = aS
	b2 = aS
bu:
	fC = m.G1
	if fC == 2 {
		goto bv
	}
	b3 = aS
bw:
	fJ = m.G1
	if fJ == 0 {
		goto bx
	}
	aU = b1
	aV = b2
by:
	fM = m.G1
	b4 = 0
	if base.B2i32(fM == b4)|base.B2i32(b3 == b4) != 0 {
		goto bz
	}
	b5 = ao
bA:
	fP = m.G1
	if fP == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fZ = m.G1
	if fZ == 1 {
		o = d
		p = C
		q = am
		r = x
		s = y
		t = c
		u = h
		v = j
		w = 4
		goto a
	}
	b7 = b6
	goto X
bt:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 16
	fx = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(an)))
	fz = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = fy
	aT = fz
	b1 = fB
	b2 = fA
	goto bu
bC:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aU
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 16
	b6 = 0
	goto m
bv:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	b3 = fI
	goto bw
bx:
	fK = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	fL = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	aU = fK
	aV = fL
	goto by
bz:
	m.StepsLeft = b - 1
	fN = Fn9412(m, aU, ao, aT, aV)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		goto bC
	}
	b5 = fN
	goto bA
bB:
	b6 = b5
	goto m
Z:
	m.StepsLeft = b - 1
	f1 = Fn3927(m, c, aq)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		o = d
		p = C
		q = aq
		r = x
		s = y
		t = c
		u = h
		v = j
		w = 5
		goto a
	}
	b8 = f1
	goto aa
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	ca = x + 4
	if aY != 0 {
		bQ = aW
		l = aY
		x = ca
		bR = aX
		goto N
	}
	cb = aY
	cc = ca
	goto ad
af:
	ch = *(*int32)(unsafe.Add(a, _consts[57]))
	if ch == 0 {
		goto bD
	}
	cl = ch
bE:
	cm = cl
	goto ag
bD:
	ci = k + 4
	n = *(*int32)(unsafe.Add(a, _consts[61]))
	f5 = *(*int32)(unsafe.Add(a, uint32(n+184)))
	cj = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if f5 != cj {
		goto n
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(n+188)))
	f7 = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if f6 != f7 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn9990(m, n, cj)
	a = m.M
	b = m.StepsLeft
n:
	aZ = n + 48
	f8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ck = f8 - 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ck
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck
	f9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if f9 == 0 {
		goto bF
	}
bG:
	cl = ci
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(n+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, n+40)
	a = m.M
	b = m.StepsLeft
	goto bG
ah:
	if d != 0 {
		goto c
	}
	cn = 0
	D = c + 12
	co = cn
	cp = cn
	O = c + 20
	goto ai
ak:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if cs&8192 == 0 {
		goto bH
	}
	if uint32(int32(uint32(cs)>>15)&127) <= uint32(F) {
		goto c
	}
	a0 = D
bI:
	ge = *(*int32)(unsafe.Add(a, uint32(a0+E)))
	ar = ge
	a1 = a0
	goto al
bH:
	gc = *(*int32)(unsafe.Add(a, uint32(D)))
	if gc <= F {
		goto c
	}
	gd = *(*int32)(unsafe.Add(a, uint32(O)))
	a0 = gd
	goto bI
am:
	m.StepsLeft = b - 1
	gg = Fn5965(m, ar, h)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		o = ar
		p = D
		q = a1
		r = E
		s = F
		t = c
		u = h
		v = O
		w = 6
		goto a
	}
	z = gg
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gj&32 != 0 {
		goto bJ
	}
	gk = *(*int32)(unsafe.Add(a, uint32(O)))
	ct = gk
bK:
	*(*int32)(unsafe.Add(a, uint32(ct+E))) = z
	a2 = base.B2i32(z == 0)
	goto ap
bJ:
	ct = D
	goto bK
aq:
	if a2 != 0 {
		goto b
	}
	if z&3 != 0 {
		goto b
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5546(m, c, z)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		o = a2
		p = D
		q = z
		r = E
		s = F
		t = c
		u = h
		v = O
		w = 7
		goto a
	}
	goto b
at:
	cu = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cu
	gq = *(*int32)(unsafe.Add(a, uint32(cu)))
	cq = gq
	cr = z
	E = E + 4
	F = F + 1
	goto aj
au:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
}
func Fn5988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bK, bL, bM, bN, bO, p, bP, bQ, bR, bS, bT, bU, bV, E, t int32
	var e, aM, q, aN, f, bW, bX, bY, bZ, b0, b1, b2, g, b3, b4, L int32
	var r, F, b5, N, b6, b7, O, b8, aO, b9, ca, G, cb, cc, aP, ao int32
	var aQ, cd, ce, aR, aS, cf, aT, cg, aU, ap, aV, ch, aW, ci, cj, aq int32
	var aX, ck, aY, cl, cm, P, aZ, a0, cn, a1, Q, R, S, co, T, cp int32
	var cq, cr, cs, ct, u, cu, cv, cw, cx, cy, cz, U, ar, as, at, au int32
	var a2, cA, cB, cC, cD, cE, cF, cG, a3, cH, cI, av, cJ, a4, cK, cL int32
	var a5, cM, cN, cO, cP, cQ, cR, cS, v, cT, cU, cV, a6, a7, cW, aw int32
	var cX, V, ax, ay, cY, a8, cZ, c0, c1, c2, c3, az, c4, c5, c6, W int32
	var aA, aB, c7, c8, c9, da, db, dc, dd, aC, de, a9, df, dg, aD, dh int32
	var ba, di, dj, bb, bc, dk, dl, dm, dn, do, dp, aE, dq, dr, ds, dt int32
	var du, aF, aG, d, dv, bd, X, dw, H, dx, be, Y, w, Z, dy, aa int32
	var dz, dA, dB, dC, dD, x, dE, dF, dG, dH, dI, dJ, y, ab, ac, bf int32
	var bg, bh, dK, dL, dM, dN, dO, dP, dQ, aH, dR, dS, ad, bi, bj, dT int32
	var dU, dV, ae, I, aI, dW, bk, bl, dX, dY, h, dZ, d0, bm, z, aJ int32
	var af, aK, d1, bn, bo, bp, bq, d2, br, bs, bt, bu, bv, d3, bw, d4 int32
	var d5, bx, by, bz, bA, bB, d6, d7, d8, d9, ea, eb, A, ec, ed, ee int32
	var bC, ef, c, eg, ag, eh, ei, bD, ah, ai, ej, ek, el, em, en, B int32
	var C, eo, aj, ep, bE, J, eq, er, es, et, eu, ev, K, ak, al, am int32
	var an, ew, bF, bG, bH, bI, bJ, ex, ey, aL, ez, eA, eB, i, j, k int32
	var l, n, o, eC, eD, eE, eF, eG, eH, s, eI, eJ, eK int32
	_ = ek
	D = 0
	bK = m.G1
	if bK == 2 {
		goto j
	}
	E = l0
	t = l1
	e = l2
	aM = D
	q = D
	aN = D
	f = D
k:
	bW = m.G1
	if bW == 2 {
		goto l
	}
	g = D
m:
	b3 = m.G1
	if b3 == 0 {
		goto n
	}
	r = aM
	F = aN
o:
	b5 = m.G1
	if b5 == 0 {
		goto p
	}
	N = E
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	O = N
s:
	b8 = m.G1
	aO = 0
	if base.B2i32(b8 == aO)|base.B2i32(g == aO) != 0 {
		goto t
	}
	G = O
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	aS = G
w:
	cf = m.G1
	if cf == 0 {
		goto x
	}
	Q = aS
	R = t
	S = F
y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	aw = Q
A:
	cX = m.G1
	if cX == 0 {
		K = aw
		ak = R
		al = q
		am = S
		an = f
		goto b
	}
	V = aw
	ax = R
	ay = S
B:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	du = m.G1
	if du == 0 {
		goto E
	}
	aF = V
	aG = ax
	d = ay
d:
	dv = m.G1
	if dv == 0 {
		goto F
	}
	Y = aF
	w = aG
	Z = q
G:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
	c = Y
I:
	eg = m.G1
	if eg == 0 {
		goto J
	}
	ag = Z
K:
	eh = m.G1
	if eh == 0 {
		goto L
	}
	ah = ag
	ai = f
M:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
O:
	em = m.G1
	if em == 0 {
		goto P
	}
Q:
	B = ah
	C = ai
R:
	eo = m.G1
	if eo == 0 {
		goto S
	}
	J = w
T:
	eq = m.G1
	if eq == 0 {
		goto U
	}
V:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	et = m.G1
	if et == 0 {
		K = c
		ak = J
		al = B
		am = d
		an = C
		goto b
	}
Y:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
aa:
	K = c
	ak = J
	al = B
	am = d
	an = C
b:
	ew = m.G1
	if ew == 0 {
		goto ab
	}
	bF = K
	bG = ak
	bH = al
	bI = am
	bJ = an
ac:
	ex = m.G1
	if ex == 0 {
		goto ad
	}
	aL = bF
ae:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(g == 7) != 0 {
		goto af
	}
ag:
	eB = m.G1
	if eB == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 28
	bO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = bP
	t = bV
	e = bQ
	aM = bR
	q = bS
	aN = bT
	f = bU
	goto k
a:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = o
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = n
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 28
	m.StepsLeft = b
	return 0
l:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	g = b2
	goto m
n:
	b4 = m.G0
	L = b4 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	r = L
	F = base.B2i32(2 <= uint32(E))
	goto o
p:
	if F != 0 {
		V = E
		ax = t
		ay = F
		goto B
	}
	N = base.B2i32(E == 0)
	goto q
r:
	if N != 0 {
		aS = N
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	O = b7
	goto s
t:
	m.StepsLeft = b - 1
	b9 = Fn7561(m, O, 8, 25247211, 3409)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		i = O
		j = t
		k = q
		l = F
		n = f
		o = 0
		goto a
	}
	G = b9
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	cc = m.G0
	aP = 16
	ao = cc - aP
	m.G0 = ao
	m.StepsLeft = b - 1
	aQ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aQ
	cd = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	ce = Fn10719(m, cd)
	a = m.M
	b = m.StepsLeft
	m.G0 = ao + aP
	aR = base.B2i32(ce != 0)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aR
	aF = G
	aG = aR
	d = base.B2i32(G == 0)
	goto d
x:
	aT = 1
	cg = m.G0
	aU = 16
	ap = cg - aU
	m.G0 = ap
	m.StepsLeft = b - 1
	aV = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aV
	ch = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	m.StepsLeft = b - 1
	aW = Fn10719(m, ch)
	a = m.M
	b = m.StepsLeft
	m.G0 = ap + aU
	ci = base.B2i32(aW != 0)
	if aW != 0 {
		aF = ci
		aG = t
		d = aT
		goto d
	}
	cj = m.G0
	aq = cj - 16
	m.G0 = aq
	m.StepsLeft = b - 1
	aX = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aX
	ck = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	m.StepsLeft = b - 1
	aY = Fn10743(m, ck)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto ai
	}
	P = 0
aj:
	m.G0 = aq + 16
	aZ = 0
	a0 = base.B2i32(P&1 == aZ)
	if a0 == aZ {
		goto ak
	}
	m.StepsLeft = b - 1
	cn = Fn9892(m, P)
	a = m.M
	b = m.StepsLeft
	a1 = cn
al:
	Q = a1
	R = a0
	S = aT
	goto y
ai:
	cl = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+32)))
	P = cm
	goto aj
ak:
	a1 = P<<8 | 14
	goto al
z:
	T = 0
	cp = m.G1
	if cp == 2 {
		goto am
	}
	U = e
	ar = Q
	as = T
	at = T
	au = 2848
	a2 = T
an:
	cA = m.G1
	if cA == 2 {
		goto ao
	}
	a3 = T
ap:
	cH = m.G1
	if cH == 0 {
		goto aq
	}
	av = a2
ar:
	cJ = m.G1
	a4 = 0
	if base.B2i32(cJ == a4)|base.B2i32(a3 == a4) != 0 {
		goto as
	}
	a5 = U
at:
	cM = m.G1
	if cM == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = 1
	cW = m.G1
	if cW == a7 {
		i = Q
		j = R
		k = q
		l = S
		n = f
		o = a7
		goto a
	}
	aw = a6
	goto A
am:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 24
	ct = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	cv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+20))
	U = cu
	ar = cv
	as = cw
	at = cx
	au = cy
	a2 = cz
	goto an
av:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = av
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 24
	a6 = 0
	goto e
ao:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	a3 = cG
	goto ap
aq:
	m.StepsLeft = b - 1
	cI = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	av = cI
	goto ar
as:
	m.StepsLeft = b - 1
	cK = Fn4813(m, U, ar, as, at, au, av)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto av
	}
	a5 = cK
	goto at
au:
	a6 = a5
	goto e
C:
	a8 = 0
	cZ = m.G1
	if cZ == 2 {
		goto aw
	}
	W = V
	aA = a8
	aB = 1
ax:
	c7 = m.G1
	if c7 == 2 {
		goto ay
	}
	aC = a8
az:
	de = m.G1
	a9 = 0
	if base.B2i32(de == a9)|base.B2i32(aC == a9) != 0 {
		goto aA
	}
	aD = W
aB:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(aC == 1) != 0 {
		goto aC
	}
aD:
	dj = m.G1
	if dj == 0 {
		goto aE
	}
aF:
	dt = m.G1
	if dt == 1 {
		i = V
		j = ax
		k = q
		l = ay
		n = f
		o = 2
		goto a
	}
	goto D
aw:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 12
	c3 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(az)))
	c5 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	W = c4
	aA = c5
	aB = c6
	goto ax
f:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bc
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bb
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aB
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	goto aF
ay:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aC = dd
	goto az
aA:
	m.StepsLeft = b - 1
	df = Fn10738(m, W, aA, aB)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		bb = W
		bc = 0
		goto f
	}
	aD = df
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5150(m, aD)
	a = m.M
	b = m.StepsLeft
	ba = 1
	di = m.G1
	if di == ba {
		bb = aD
		bc = ba
		goto f
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if bd&32768 == 0 {
		goto aG
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+28)))
	dw = base.B2i32(X < 0)
	if X < 0 {
		bF = dw
		bG = X
		bH = q
		bI = d
		bJ = f
		goto ac
	}
	H = X
aH:
	dx = *(*int32)(unsafe.Add(a, _consts[63]))
	if 4 < uint32(H) {
		goto g
	}
	if uint32(H) <= 2 {
		goto g
	}
	be = H<<3 + 20
aI:
	Y = be
	w = H
	Z = dx
	goto G
aG:
	H = int32(uint32(bd)>>16) & 15
	goto aH
g:
	be = 40
	goto aI
H:
	aa = 0
	dz = m.G1
	if dz == 2 {
		goto aJ
	}
	y = Z
	ab = 8
	ac = Y
	bf = aa
	bg = aa
	bh = aa
aK:
	dK = m.G1
	if dK == 2 {
		goto aL
	}
	aH = aa
aM:
	dR = m.G1
	if dR == 0 {
		goto aN
	}
	ae = bf
	I = bg
	aI = bh
aO:
	dW = m.G1
	bk = 0
	if base.B2i32(dW == bk)|base.B2i32(aH == bk) != 0 {
		goto aP
	}
	h = ac
aQ:
	dZ = m.G1
	d0 = m.G1
	if d0 != 0 {
		goto aR
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if h&3 != 0 {
		aJ = y
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z&31 != 26 {
		aJ = z
		goto c
	}
	if z&127002 == 53274 {
		aJ = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z & -131078
	bo = z
	bp = bm
	bq = I
aS:
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	br = bo
	bs = bp
	bt = bq
	bu = base.B2i32(d2&64 == 0)
aT:
	if bu != 0 {
		goto aU
	}
	bv = 1
aV:
	if bv != 0 {
		goto aW
	}
aX:
	d5 = m.G1
	if d5 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ef = m.G1
	if ef == 1 {
		i = Y
		j = w
		k = Z
		l = d
		n = f
		o = 3
		goto a
	}
	c = bC
	goto I
aJ:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 24
	dD = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(x)))
	dF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = dE
	ab = dJ
	ac = dF
	bf = dG
	bg = dH
	bh = dI
	goto aK
i:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bB
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bx
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aI
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 24
	bC = 0
	goto h
aL:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aH = dQ
	goto aM
aN:
	dS = m.G0
	ad = dS - 16
	m.G0 = ad
	m.StepsLeft = b - 1
	bi = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bi
	bj = 12
	dT = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT+bj)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU+328)))
	ae = ad
	I = dV
	aI = ad + bj
	goto aO
aP:
	bl = 1
	m.StepsLeft = b - 1
	dX = Fn5539(m, I, y, ab, bl, ac, aI)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bl {
		bx = y
		by = ab
		bz = ac
		bA = I
		bB = 0
		goto i
	}
	h = dX
	goto aQ
aR:
	br = y
	bs = ab
	bt = I
	bu = y
	goto aT
c:
	af = int32(uint32(bm-12) >> 2)
	aK = 127
	d1 = base.B2i32(uint32(af) < uint32(aK))
	if uint32(af) < uint32(aK) {
		goto aZ
	}
	bn = aK
a0:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = bn<<19 | 1610612736
	bo = aJ
	bp = af
	bq = d1
	goto aS
aZ:
	bn = af
	goto a0
aU:
	bv = dZ
	goto aV
aW:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(aH == 1) != 0 {
		goto a1
	}
a2:
	goto aX
a1:
	m.StepsLeft = b - 1
	Fn5540(m, h)
	a = m.M
	b = m.StepsLeft
	bw = 1
	d4 = m.G1
	if d4 == bw {
		bx = br
		by = bs
		bz = h
		bA = bt
		bB = bw
		goto i
	}
	goto a2
aY:
	m.G0 = ae + 16
	bC = h
	goto h
J:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 2
	ag = base.B2i32(uint32(w) < 5)
	goto K
L:
	if ag != 0 {
		B = ag
		C = f
		goto R
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if ei&16777216 != 0 {
		goto a3
	}
	bD = 27749024
a4:
	ah = c + 16
	ai = bD
	goto M
a3:
	bD = 27748912
	goto a4
N:
	m.StepsLeft = b - 1
	ek = Fn9306(m, ah, ai, w)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		i = c
		j = w
		k = ah
		l = d
		n = ai
		o = 4
		goto a
	}
	goto O
P:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = en | 32768
	goto Q
S:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj&32768 == 0 {
		goto a5
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bE = ep
a6:
	if bE == 0 {
		K = c
		ak = aj
		al = B
		am = d
		an = C
		goto b
	}
	J = aj
	goto T
a5:
	bE = int32(uint32(aj)>>16) & 15
	goto a6
U:
	if d != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	goto V
W:
	m.StepsLeft = b - 1
	Fn5884(m, e, 2978, r)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		i = c
		j = J
		k = B
		l = d
		n = C
		o = 5
		goto a
	}
	goto X
Z:
	m.StepsLeft = b - 1
	Fn5884(m, e, 2979, c)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		i = c
		j = J
		k = B
		l = d
		n = C
		o = 6
		goto a
	}
	goto aa
ab:
	m.G0 = r + 16
	m.StepsLeft = b
	return K
ad:
	ey = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = ey
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4979(m, aL, 25356262, 0)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		i = aL
		j = bG
		k = bH
		l = bI
		n = bJ
		o = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bU, bV, bW, bX, bY, e, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var r, ar, G, a0, as, a1, at, au, av, b8, b9, ca, cb, cc, cd, ce int32
	var l, cf, cg, a2, R, c, ch, ci, a3, h, d, a4, a5, s, H, t int32
	var cj, a6, n, S, ck, a7, a8, a9, aw, I, cl, ba, bb, cm, cn, co int32
	var cp, cq, T, cr, cs, ct, cu, U, ax, ay, bc, cv, cw, cx, cy, cz int32
	var cA, cB, bd, cC, cD, az, cE, be, aA, cF, cG, bf, cH, cI, cJ, cK int32
	var cL, cM, cN, V, cO, cP, cQ, bg, cR, W, cS, cT, X, cU, aB, cV int32
	var cW, cX, cY, cZ, aC, c0, c1, c2, f, bh, aD, c3, c4, c5, c6, c7 int32
	var c8, c9, aE, da, db, bi, bj, dc, aF, aG, dd, bk, aH, de, df, o int32
	var dg, aI, dh, di, dj, dk, bl, dl, bm, bn, dm, bo, bp, bq, dn, do int32
	var dp, dq, dr, ds, aJ, dt, du, dv, aK, br, dw, bs, i, bt, dx, bu int32
	var dy, Y, Z, dz, dA, bv, dB, bw, dC, bx, by, bz, aa, p, j, J int32
	var dD, bA, dE, dF, dG, bB, ab, dH, bC, bD, dI, dJ, aL, q, ac, dK int32
	var aM, ad, ae, dL, aN, dM, u, v, w, K, dN, dO, dP, af, dQ, dR int32
	var bE, ag, L, N, ah, dS, bF, dT, ai, aj, ak, al, am, dU, dV, bG int32
	var an, O, P, Q, x, dW, ao, dX, dY, dZ, bH, aO, aP, aQ, aR, aS int32
	var d0, bI, aT, bJ, bK, d1, bL, bM, bN, bO, bP, bQ, bR, d2, d3, d4 int32
	var aU, aV, d5, d6, d7, d8, d9, ea, ap, eb, ec, ed, ee, aW, aX, aY int32
	var aZ, ef, eg, eh, ei, ej, ek, el, em, bS, bT, en, eo, ep, eq, er int32
	var es, et, eu, ev, aq, ew, ex, ey, ez, eA, y, z, A, B, C, D int32
	var E, F, eB, eC, eD, eE, eF, eG, g, eH, eI, eJ int32
	_ = en
	k = 0
	bU = m.G1
	if bU == 2 {
		goto m
	}
	r = l0
	ar = l1
	G = l2
	a0 = k
	as = k
	a1 = k
	at = k
	au = k
	av = k
n:
	b8 = m.G1
	if b8 == 2 {
		goto o
	}
	l = k
p:
	cf = m.G1
	if cf == 0 {
		goto q
	}
	R = a0
	c = a1
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	a3 = R
t:
	h = r
	d = ar
	a4 = a3
	a5 = as
	s = at
	H = au
	t = av
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto v
	}
	n = a4
	S = a5
w:
	ck = m.G1
	if ck == 0 {
		goto x
	}
	I = S
y:
	cl = m.G1
	ba = 0
	if base.B2i32(cl == ba)|base.B2i32(l == ba) != 0 {
		goto z
	}
	W = n
A:
	cS = m.G1
	if cS == 0 {
		goto B
	}
	X = W
C:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	bs = X
E:
	i = bs
	bt = I
F:
	dx = m.G1
	if dx == 0 {
		goto G
	}
	Y = bt
	Z = H
H:
	dz = m.G1
	if dz == 0 {
		goto I
	}
	aa = Y
	p = s
	j = Z
	J = t
J:
	dD = m.G1
	if J != 0 {
		goto K
	}
	bA = 1
L:
	if bA != 0 {
		goto M
	}
	ab = aa
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	q = i
	ac = ab
P:
	dK = m.G1
	if dK == 0 {
		goto Q
	}
	ad = ac
	ae = J
R:
	dL = m.G1
	if dL == 0 {
		goto S
	}
	u = ad
	v = p
	w = j
	K = ae
T:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(l == 3) != 0 {
		goto U
	}
	af = q
V:
	dQ = m.G1
	if dQ == 0 {
		goto W
	}
	bE = af
	ag = u
	L = v
	N = w
	ah = K
X:
	dS = m.G1
	if dS == 0 {
		goto Y
	}
	ai = bE
	aj = ag
	ak = L
	al = N
	am = ah
b:
	dU = m.G1
	if dU != 0 {
		goto Z
	}
	dV = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dV
	bG = 2
aa:
	an = aj
	O = ak
	P = al
	Q = am
	x = bG
c:
	dW = m.G1
	if dW != 0 {
		goto ab
	}
	ao = c + 4
ac:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(l == 4) != 0 {
		goto ad
	}
	bH = x
ae:
	aO = bH
	aP = ao
	aQ = O
	aR = P
	aS = Q
af:
	d0 = m.G1
	if d0 == 0 {
		goto ag
	}
	bJ = h
	bK = d
ah:
	d1 = m.G1
	if d1 == 0 {
		goto d
	}
	bL = bJ
	bM = bK
	bN = aO
	bO = aP
	bP = aQ
	bQ = aR
	bR = aS
ai:
	d2 = m.G1
	if d2 == 0 {
		goto aj
	}
	aU = bL
	aV = bM
ak:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(l == 5) != 0 {
		goto al
	}
d:
	eA = m.G1
	if eA == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 36
	bY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = bZ
	ar = b7
	G = b0
	a0 = b1
	as = b2
	a1 = b3
	at = b4
	au = b5
	av = b6
	goto n
a:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = F
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 36
	m.StepsLeft = b
	return 0
o:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	l = ce
	goto p
q:
	cg = m.G0
	a2 = cg - 16
	m.G0 = a2
	R = base.B2i32(r == 0)
	c = a2
	goto r
s:
	if R != 0 {
		bL = r
		bM = ar
		bN = R
		bO = as
		bP = at
		bQ = au
		bR = av
		goto ai
	}
	ci = base.B2i32(r <= 0)
	if r <= 0 {
		goto d
	}
	a3 = ci
	goto t
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	n = a6
	S = base.B2i32(a6 == 0)
	goto w
x:
	if S != 0 {
		aw = S
		goto g
	}
	a7 = n & 3
	if a7 != 0 {
		aw = a7
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = base.B2i32(a8&31 == 5)
	if a8&31 == 5 {
		i = n
		bt = a9
		goto F
	}
	aw = a9
g:
	I = aw
	goto y
z:
	bb = 0
	cm = m.G1
	if cm == 2 {
		goto an
	}
	U = 3055
	ax = n
	ay = G
	bc = bb
ao:
	cv = m.G1
	if cv == 2 {
		goto ap
	}
	bd = bb
aq:
	cC = m.G1
	if cC == 0 {
		goto ar
	}
	az = bc
as:
	cE = m.G1
	be = 0
	if base.B2i32(cE == be)|base.B2i32(bd == be) != 0 {
		goto at
	}
	bf = U
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cR = m.G1
	if cR == 1 {
		y = h
		z = d
		A = n
		B = I
		C = s
		D = H
		E = t
		F = 0
		goto a
	}
	W = bg
	goto A
an:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	cs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = cr
	ax = cs
	ay = ct
	bc = cu
	goto ao
aw:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aA
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = az
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	bg = 0
	goto h
ap:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	bd = cB
	goto aq
ar:
	m.StepsLeft = b - 1
	cD = Fn5197(m)
	a = m.M
	b = m.StepsLeft
	az = cD
	goto as
at:
	aA = 0
	m.StepsLeft = b - 1
	cF = Fn10144(m, U, ax, aA, ay, aA, az)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aw
	}
	bf = cF
	goto au
av:
	bg = bf
	goto h
B:
	if W != 0 {
		aO = W
		aP = I
		aQ = s
		aR = H
		aS = t
		goto af
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	X = cT
	goto C
D:
	aB = 0
	cV = m.G1
	if cV == 2 {
		goto ax
	}
	f = X
	bh = aB
	aD = aB
ay:
	c3 = m.G1
	if c3 == 2 {
		goto az
	}
	aE = aB
aA:
	da = m.G1
	if da == 0 {
		goto aB
	}
	aG = bh
aC:
	dd = m.G1
	bk = 0
	if base.B2i32(dd == bk)|base.B2i32(aE == bk) != 0 {
		goto aD
	}
	o = aG
aE:
	dg = m.G1
	if dg != 0 {
		goto aF
	}
	aI = base.B2i32(o == 0)
aG:
	dh = m.G1
	if dh == 0 {
		goto aH
	}
aI:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(aE == 1) != 0 {
		goto aJ
	}
	bm = o
aK:
	bn = bm
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = 1
	dw = m.G1
	if dw == br {
		y = h
		z = d
		A = X
		B = I
		C = s
		D = H
		E = t
		F = br
		goto a
	}
	bs = aK
	goto E
ax:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	f = c0
	bh = c2
	aD = c1
	goto ay
i:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bq
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bp
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	aK = 0
	goto e
az:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aE = c9
	goto aA
aB:
	db = base.B2i32(f == 0)
	if f == 0 {
		aF = db
		goto f
	}
	bi = f & 3
	if bi != 0 {
		aF = bi
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	dc = base.B2i32(bj&31 != 5)
	if bj&31 != 5 {
		aF = dc
		goto f
	}
	aK = f
	goto e
f:
	aG = aF
	goto aC
aD:
	aH = 0
	m.StepsLeft = b - 1
	de = Fn10772(m, f, 3473, aH, aH)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		bo = aG
		bp = aD
		bq = aH
		goto i
	}
	o = de
	goto aE
aF:
	aI = aD
	goto aG
aH:
	if aI != 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(o)))
	if di&31 == 5 {
		bn = o
		goto aL
	}
j:
	goto aI
aJ:
	m.StepsLeft = b - 1
	dk = Fn7534(m, f)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dl = m.G1
	if dl == bl {
		bo = o
		bp = aI
		bq = bl
		goto i
	}
	bm = dk
	goto aK
aM:
	aK = bn
	goto e
G:
	bu = i + 12
	dy = *(*int32)(unsafe.Add(a, uint32(bu)))
	Y = dy
	Z = bu
	goto H
I:
	if Y == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	bv = i + 16
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if bw&8192 != 0 {
		goto aO
	}
	bx = bv
aP:
	by = 127
	bz = int32(uint32(bw)>>22) & by
	aa = bz
	p = bx
	j = dB
	J = base.B2i32(bz != by)
	goto J
aN:
	dA = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dA
	an = Y
	O = s
	P = Z
	Q = t
	x = 1
	goto c
aO:
	dC = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = dC
	goto aP
K:
	bA = dD
	goto L
M:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(l == 2) != 0 {
		goto aQ
	}
	bB = aa
aR:
	ab = bB
	goto N
aQ:
	m.StepsLeft = b - 1
	dF = Fn4504(m, i)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		y = h
		z = d
		A = i
		B = aa
		C = p
		D = j
		E = J
		F = 2
		goto a
	}
	bB = dF
	goto aR
O:
	bC = 0
	if ab < bC {
		aL = bC
		goto k
	}
	bD = ab & 16777215
	dI = *(*int32)(unsafe.Add(a, _consts[58]))
	if dI <= bD {
		aL = 0
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bD<<4)+uint32(_consts[59])))
	aL = dJ
k:
	q = aL
	ac = base.B2i32(j == 0)
	goto P
Q:
	if ac != 0 {
		ai = q
		aj = ac
		ak = p
		al = j
		am = J
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	ad = aM
	ae = base.B2i32(aM == 1)
	goto R
S:
	if ae != 0 {
		bE = q
		ag = ad
		L = p
		N = j
		ah = ae
		goto X
	}
	aN = j - 1
	dM = base.I32_rem_s(aN, ad)
	u = p + (aN - dM)
	v = c + 12
	w = p + j
	K = aN
	goto T
U:
	m.StepsLeft = b - 1
	dO = Fn4549(m, u, w, v, q)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		y = h
		z = d
		A = q
		B = u
		C = v
		D = w
		E = K
		F = 3
		goto a
	}
	af = dO
	goto V
W:
	dR = base.B2i32(af != 10)
	if af != 10 {
		ai = dR
		aj = u
		ak = v
		al = w
		am = K
		goto b
	}
	an = u
	O = v
	P = w
	Q = K
	x = 1
	goto c
Y:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(L+N-1))))
	dT = base.B2i32(bF != 10)
	if bF != 10 {
		ai = dT
		aj = ag
		ak = L
		al = N
		am = ah
		goto b
	}
	an = ag
	O = L
	P = N
	Q = ah
	x = 1
	goto c
Z:
	bG = ai
	goto aa
ab:
	ao = an
	goto ac
ad:
	m.StepsLeft = b - 1
	dY = Fn6275(m, G, x, ao)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		y = h
		z = d
		A = x
		B = ao
		C = O
		D = P
		E = Q
		F = 4
		goto a
	}
	bH = dY
	goto ae
ag:
	bI = d + 4
	aT = h - 1
	if aT != 0 {
		h = aT
		d = bI
		a4 = aO
		a5 = aP
		s = aQ
		H = aR
		t = aS
		goto u
	}
	bJ = aT
	bK = bI
	goto ah
aj:
	d3 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d3
	d4 = *(*int32)(unsafe.Add(a, _consts[65]))
	aU = d4
	aV = c + 4
	goto ak
al:
	d6 = m.G1
	if d6 == 2 {
		goto aS
	}
	aW = G
	aX = aU
	aY = 1
	aZ = aV
aT:
	ef = m.G1
	eg = m.G1
	if eg == 2 {
		goto aU
	}
	bS = 0
aV:
	if base.B2i32(ef == 0)|base.B2i32(bS == 0) != 0 {
		goto aW
	}
aX:
	ep = m.G1
	if ep == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ez = m.G1
	if ez == 1 {
		y = aU
		z = aV
		A = bN
		B = bO
		C = bP
		D = bQ
		E = bR
		F = 5
		goto a
	}
	goto d
aS:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 16
	ea = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(ap)))
	ec = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aW = eb
	aX = ec
	aY = ed
	aZ = ee
	goto aT
aY:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aZ
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	goto l
aU:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bS = em
	goto aV
aW:
	bT = 1
	m.StepsLeft = b - 1
	en = Fn10805(m, aW, aX, aY, aZ, bT)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == bT {
		goto aY
	}
	goto aX
am:
	m.G0 = c + 16
	m.StepsLeft = b
	return 2
}
func Fn6320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cI, cJ, cK, cL, cM, x, cN, cO, cP, cQ, cR, cS, cT, r, s int32
	var c, a6, a7, Q, a8, cU, cV, cW, cX, cY, cZ, c0, d, c1, a9, al int32
	var z, c2, ba, bb, c3, R, S, c4, bc, bd, c5, c6, c7, c8, c9, da int32
	var db, v, dc, dd, de, df, dg, dh, di, be, dj, bf, dk, dl, dm, bg int32
	var dn, do, bh, bi, dp, dq, dr, ds, dt, du, bj, dv, dw, dx, dy, dz int32
	var bk, dA, A, dB, bl, am, bm, bn, dC, G, T, an, dD, bo, dE, dF int32
	var dG, dH, dI, dJ, dK, w, dL, dM, dN, dO, dP, dQ, dR, bp, dS, bq int32
	var dT, dU, dV, br, dW, dX, bs, bt, dY, dZ, d0, d1, d2, d3, bu, d4 int32
	var d5, d6, d7, d8, bv, bw, d9, ao, ea, ap, bx, by, bz, B, C, H int32
	var I, aq, eb, U, bA, ec, bB, bC, bD, ar, J, e, f, as, g, ed int32
	var ee, V, h, ef, eg, eh, W, ei, t, ej, ek, bE, at, bF, el, bG int32
	var bH, au, em, en, eo, av, ep, X, eq, er, es, et, eu, aw, ev, ew int32
	var ex, bI, bJ, bK, ey, ez, eA, eB, eC, eD, eE, bL, eF, eG, bM, eH int32
	var Y, ax, K, eI, bN, bO, eJ, eK, eL, bP, bQ, eM, eN, bR, ay, bS int32
	var Z, az, eO, bT, eP, eQ, bU, eR, aa, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, aA, e0, e1, e2, bV, e3, ab, e4, e5, e6, e7, e8, e9, fa, fb int32
	var L, fc, fd, fe, ff, fg, fh, fi, fj, bW, fk, fl, bX, fm, fn, fo int32
	var fp, fq, fr, bY, fs, ft, fu, fv, fw, bZ, fx, aB, fy, ac, fz, fA int32
	var fB, fC, fD, aC, fE, fF, fG, b0, b1, b2, fH, fI, fJ, fK, fL, fM int32
	var fN, b3, fO, fP, b4, fQ, ad, aD, N, fR, b5, b6, fS, fT, fU, b7 int32
	var b8, fV, fW, b9, aE, ca, ae, aF, fX, cb, fY, fZ, cc, f0, af, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, aG, f9, ga, gb, cd, gc, ag, gd, ge int32
	var gf, gg, gh, gi, gj, gk, O, gl, gm, gn, gp, gq, gr, gs, gt, ce int32
	var gu, gv, cf, gw, gx, gy, gz, gA, gB, cg, gC, gD, gE, gF, gG, ch int32
	var gH, aH, gI, ci, gJ, gK, gL, gM, gN, gO, gP, aI, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, cj, gY, gZ, g0, g1, g2, g3, g4, ck, g5, g6, g7 int32
	var g8, g9, ha, hb, u, hc, ah, hd, aJ, aK, he, hf, aL, hg, hh, cl int32
	var aM, cm, hi, hj, cn, aN, hk, aO, hl, hm, hn, ho, hp, D, hq, hr int32
	var hs, ht, hu, hv, aP, aQ, aR, ai, co, cp, hw, hx, hy, hz, hA, hB int32
	var hC, cq, hD, hE, aS, cr, aT, aU, hF, cs, hG, hH, ct, hI, hJ, hK int32
	var hL, hM, hN, hO, E, hP, hQ, hR, cu, hS, cv, cw, cx, aV, hT, aW int32
	var cy, cz, P, cA, cB, hU, aj, hV, cC, cD, aX, aY, aZ, hW, hX, hY int32
	var hZ, h0, h1, a0, h2, h3, h4, ak, a1, a2, h5, h6, h7, h8, h9, ia int32
	var ib, a3, ic, cE, id, ie, a4, ig, cF, ih, ii, cG, cH, ij, ik, il int32
	var im, in, io, a5, ip, iq, ir, is, it, i, j, k, l, n, o, p int32
	var q, iu, iv, iw, ix, iy, iz, y, iA, iB, iC int32
	F = 0
	cI = m.G1
	if cI == 2 {
		goto q
	}
	r = l0
	s = l1
	c = l2
	a6 = F
	a7 = F
	Q = F
	a8 = F
r:
	cU = m.G1
	if cU == 2 {
		goto s
	}
	d = F
t:
	c1 = m.G1
	if c1 == 0 {
		goto u
	}
	al = a6
	z = a8
v:
	c2 = m.G1
	if c2 == 0 {
		goto w
	}
	R = al
	S = a7
x:
	c4 = m.G1
	bc = 0
	if base.B2i32(c4 == bc)|base.B2i32(d == bc) != 0 {
		goto y
	}
	A = S
z:
	dB = m.G1
	if dB == 0 {
		goto A
	}
	G = r
	T = R
	an = Q
B:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
	ao = T
D:
	ea = m.G1
	if ea == 0 {
		goto E
	}
	bx = G
	by = s
	bz = an
F:
	B = bx
	C = by
	H = ao
	I = A
	aq = bz
d:
	eb = m.G1
	if eb == 0 {
		goto G
	}
	bB = B
	bC = aq
	bD = z
H:
	ar = bB
	J = C
	e = H
	f = I
	as = bC
	g = bD
e:
	ed = m.G1
	if ed == 0 {
		goto I
	}
	V = ar
	h = as
J:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	W = V
L:
	ei = m.G1
	if ei != 0 {
		goto M
	}
	t = base.B2i32(W != 2)
N:
	ej = m.G1
	if ej == 0 {
		goto O
	}
	au = W
P:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(d == 3) != 0 {
		goto Q
	}
	av = au
R:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	ab = av
T:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	aB = ab
V:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
	ag = aB
X:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
	aH = ag
Z:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(d == 8) != 0 {
		goto aa
	}
ab:
	hb = m.G1
	if hb == 0 {
		goto ac
	}
	u = aH
ad:
	hc = m.G1
	if hc == 0 {
		goto ae
	}
	ah = t
af:
	hd = m.G1
	if hd == 0 {
		goto ag
	}
	aK = ah
ah:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(d == 9) != 0 {
		goto ai
	}
aj:
	aL = aK
f:
	hg = m.G1
	if hg == 0 {
		goto ak
	}
	aN = aL
al:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(d == 10) != 0 {
		goto am
	}
	cv = h
an:
	cw = u
	cx = aN
	aV = cv
ao:
	hT = m.G1
	if hT == 0 {
		goto ap
	}
	aW = cw
	cy = cx
	cz = e
	P = f
	cA = aV
	cB = g
aq:
	hU = m.G1
	if hU == 0 {
		goto ar
	}
	aX = aW
	aY = cy
	aZ = c
as:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(d == 11) != 0 {
		goto at
	}
au:
	it = m.G1
	if it == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 28
	cM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(x)))
	cO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	r = cN
	s = cT
	c = cO
	a6 = cP
	a7 = cQ
	Q = cR
	a8 = cS
	goto r
a:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = q
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = p
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 28
	m.StepsLeft = b
	return 0
s:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	d = c0
	goto t
u:
	a9 = 2
	al = base.B2i32(a9 <= r)
	z = a9
	goto v
w:
	if al != 0 {
		bb = 2
		c3 = *(*int32)(unsafe.Add(a, uint32(r<<(uint(bb)%32)+s-4)))
		R = bb
		S = c3
		goto x
	}
	ba = 2
	B = r
	C = s
	H = ba
	I = ba
	aq = Q
	goto d
y:
	bd = 0
	c5 = m.G1
	if c5 == 2 {
		goto aw
	}
	v = S
ax:
	dc = m.G1
	if dc == 2 {
		goto ay
	}
	be = bd
az:
	dj = m.G1
	if dj != 0 {
		goto aA
	}
	bf = base.B2i32(v == 0)
aB:
	dk = m.G1
	if dk == 0 {
		goto aC
	}
aD:
	dm = m.G1
	bg = 0
	if base.B2i32(dm == bg)|base.B2i32(be == bg) != 0 {
		goto aE
	}
	bh = v
aF:
	bi = bh
aG:
	dp = m.G1
	if dp == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dA = m.G1
	if dA == 1 {
		i = r
		j = s
		k = c
		l = R
		n = S
		o = Q
		p = z
		q = 0
		goto a
	}
	A = bk
	goto z
aw:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	v = db
	goto ax
aI:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bj
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = v
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bj
	bk = 0
	goto g
ay:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	be = di
	goto az
aA:
	bf = bd
	goto aB
aC:
	if bf != 0 {
		goto h
	}
	if v&3 != 0 {
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(v)))
	if dl&31 == 8 {
		bi = v
		goto aG
	}
h:
	goto aD
aE:
	m.StepsLeft = b - 1
	dn = Fn7564(m, v, 8, 25247211, 3409)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aI
	}
	bh = dn
	goto aF
aH:
	bk = bi
	goto g
A:
	bl = base.B2i32(A == 2)
	if bl == 0 {
		goto aJ
	}
	bm = r
	bn = bl
aK:
	dC = *(*int32)(unsafe.Add(a, uint32(s)))
	G = bm
	T = dC
	an = bn
	goto B
aJ:
	am = base.B2i32(r != 2)
	if am != 0 {
		bm = r - 1
		bn = am
		goto aK
	}
	ar = r
	J = s
	e = R
	f = A
	as = am
	g = 2
	goto e
C:
	bo = 0
	dE = m.G1
	if dE == 2 {
		goto aL
	}
	w = T
aM:
	dL = m.G1
	if dL == 2 {
		goto aN
	}
	bp = bo
aO:
	dS = m.G1
	if dS != 0 {
		goto aP
	}
	bq = base.B2i32(w == 0)
aQ:
	dT = m.G1
	if dT == 0 {
		goto aR
	}
aS:
	dV = m.G1
	br = 0
	if base.B2i32(dV == br)|base.B2i32(bp == br) != 0 {
		goto aT
	}
	bs = w
aU:
	bt = bs
aV:
	dY = m.G1
	if dY == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bw = 1
	d9 = m.G1
	if d9 == bw {
		i = G
		j = s
		k = c
		l = T
		n = A
		o = an
		p = z
		q = bw
		goto a
	}
	ao = bv
	goto D
aL:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	w = dK
	goto aM
aX:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bu = 4
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + bu
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = w
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + bu
	bv = 0
	goto i
aN:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bp = dR
	goto aO
aP:
	bq = bo
	goto aQ
aR:
	if bq != 0 {
		goto j
	}
	if w&3 != 0 {
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(w)))
	if dU&31 == 8 {
		bt = w
		goto aV
	}
j:
	goto aS
aT:
	m.StepsLeft = b - 1
	dW = Fn7564(m, w, 8, 25247211, 3409)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto aX
	}
	bs = dW
	goto aU
aW:
	bv = bt
	goto i
E:
	ap = base.B2i32(ao != 2)
	if ap != 0 {
		bx = G - 1
		by = s + 4
		bz = ap
		goto F
	}
	B = G
	C = s
	H = 2
	I = A
	aq = ap
	goto d
G:
	U = B - 1
	switch U {
	case 0:
		ar = B
		J = C
		e = H
		f = I
		as = U
		g = z
		goto e
	case 1:
	default:
		aW = B
		cy = C
		cz = H
		P = I
		cA = U
		cB = z
		goto aq
	}
	bA = C + 4
	ec = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = bA
	bC = U
	bD = ec
	goto H
I:
	ee = *(*int32)(unsafe.Add(a, uint32(J)))
	V = ee
	h = 2
	goto J
K:
	m.StepsLeft = b - 1
	eg = Fn6265(m, V, g, e, f)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		i = V
		j = J
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 2
		goto a
	}
	W = eg
	goto L
M:
	t = J
	goto N
O:
	if t != 0 {
		u = W
		goto ad
	}
	ek = m.G0
	bE = 16
	at = ek - bE
	m.G0 = at
	m.StepsLeft = b - 1
	bF = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bF
	el = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	m.StepsLeft = b - 1
	bG = Fn10719(m, el)
	a = m.M
	b = m.StepsLeft
	m.G0 = at + bE
	bH = base.B2i32(base.B2i32(bG != 0) == 0)
	if base.B2i32(bG != 0) == 0 {
		cw = bH
		cx = t
		aV = h
		goto ao
	}
	au = bH
	goto P
Q:
	m.StepsLeft = b - 1
	en = Fn5192(m, 482, 2, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = au
		j = t
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 3
		goto a
	}
	av = en
	goto R
S:
	X = 0
	eq = m.G1
	if eq == 2 {
		goto aY
	}
	bI = X
	bJ = X
	bK = X
aZ:
	ey = m.G1
	if ey == 2 {
		goto a0
	}
	bL = X
a1:
	eF = m.G1
	if eF == 0 {
		goto a2
	}
	Y = bI
	ax = bJ
	K = bK
a3:
	eI = m.G1
	if eI == 0 {
		goto a4
	}
	Z = Y
	az = ax
a5:
	eO = m.G1
	bT = 0
	if base.B2i32(eO == bT)|base.B2i32(bL == bT) != 0 {
		goto a6
	}
	bU = az
a7:
	eR = m.G1
	if eR == 0 {
		goto a8
	}
a9:
	aa = Z
b:
	eS = m.G1
	if eS == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e3 = m.G1
	if e3 == 1 {
		i = av
		j = t
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 4
		goto a
	}
	ab = bV
	goto T
aY:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 12
	eu = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aw)))
	ew = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bI = ev
	bJ = ex
	bK = ew
	goto aZ
bb:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = Z
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = K
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 12
	bV = 0
	goto k
a0:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bL = eE
	goto a1
a2:
	eG = m.G0
	bM = eG - 16
	m.G0 = bM
	eH = *(*int32)(unsafe.Add(a, _consts[57]))
	Y = 28501984
	ax = eH
	K = bM
	goto a3
a4:
	if ax != 0 {
		aa = Y
		goto b
	}
	m.StepsLeft = b - 1
	bN = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bO+12)))
	eK = *(*int32)(unsafe.Add(a, uint32(bO+16)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+32)))
	if eJ == eL {
		aa = Y
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, _consts[57]))
	if bP != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	bQ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bQ
	eM = *(*int32)(unsafe.Add(a, uint32(bQ+28)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+12)))
	bR = eN
bd:
	ay = bR + 304
	bS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bS != 0 {
		aa = ay
		goto b
	}
	Z = ay
	az = bS
	goto a5
bc:
	bR = bP
	goto bd
a6:
	m.StepsLeft = b - 1
	eP = Fn6289(m)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		goto bb
	}
	bU = eP
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(Z))) = bU
	goto a9
ba:
	eT = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.G0 = K + 16
	bV = eT
	goto k
U:
	e5 = m.G1
	if e5 == 2 {
		goto be
	}
	L = ab
bf:
	fc = m.G1
	fd = m.G1
	if fd == 2 {
		goto bg
	}
	bW = 0
bh:
	if base.B2i32(fc == 0)|base.B2i32(bW == 0) != 0 {
		goto bi
	}
	bX = L
bj:
	fm = m.G1
	if fm == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fx = m.G1
	if fx == 1 {
		i = ab
		j = t
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 5
		goto a
	}
	aB = bZ
	goto V
be:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	L = fb
	goto bf
bl:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bY = 4
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + bY
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = L
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + bY
	bZ = 0
	goto l
bg:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	bW = fj
	goto bh
bi:
	m.StepsLeft = b - 1
	fk = Fn6217(m, L, L)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bl
	}
	bX = fk
	goto bj
bk:
	bZ = bX
	goto l
W:
	ac = 0
	fz = m.G1
	if fz == 2 {
		goto bm
	}
	b0 = ac
	b1 = ac
	b2 = ac
bn:
	fH = m.G1
	if fH == 2 {
		goto bo
	}
	b3 = ac
bp:
	fO = m.G1
	if fO == 0 {
		goto bq
	}
	ad = b0
	aD = b1
	N = b2
br:
	fR = m.G1
	if fR == 0 {
		goto bs
	}
	ae = ad
	aF = aD
bt:
	fX = m.G1
	cb = 0
	if base.B2i32(fX == cb)|base.B2i32(b3 == cb) != 0 {
		goto bu
	}
	cc = aF
bv:
	f0 = m.G1
	if f0 == 0 {
		goto bw
	}
bx:
	af = ae
c:
	f1 = m.G1
	if f1 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gc = m.G1
	if gc == 1 {
		i = aB
		j = t
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 6
		goto a
	}
	ag = cd
	goto X
bm:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 12
	fD = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(aC)))
	fF = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	b0 = fE
	b1 = fG
	b2 = fF
	goto bn
bz:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = ae
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = N
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 12
	cd = 0
	goto m
bo:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	b3 = fN
	goto bp
bq:
	fP = m.G0
	b4 = fP - 16
	m.G0 = b4
	fQ = *(*int32)(unsafe.Add(a, _consts[57]))
	ad = 28501988
	aD = fQ
	N = b4
	goto br
bs:
	if aD != 0 {
		af = ad
		goto c
	}
	m.StepsLeft = b - 1
	b5 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+28)))
	fS = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	fT = *(*int32)(unsafe.Add(a, uint32(b6+16)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT+32)))
	if fS == fU {
		af = ad
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[57]))
	if b7 != 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	b8 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = b8
	fV = *(*int32)(unsafe.Add(a, uint32(b8+28)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV+12)))
	b9 = fW
bB:
	aE = b9 + 308
	ca = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ca != 0 {
		af = aE
		goto c
	}
	ae = aE
	aF = ca
	goto bt
bA:
	b9 = b7
	goto bB
bu:
	m.StepsLeft = b - 1
	fY = Fn6290(m)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		goto bz
	}
	cc = fY
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(ae))) = cc
	goto bx
by:
	f2 = *(*int32)(unsafe.Add(a, uint32(af)))
	m.G0 = N + 16
	cd = f2
	goto m
Y:
	ge = m.G1
	if ge == 2 {
		goto bC
	}
	O = ag
bD:
	gl = m.G1
	gm = m.G1
	if gm == 2 {
		goto bE
	}
	ce = 0
bF:
	if base.B2i32(gl == 0)|base.B2i32(ce == 0) != 0 {
		goto bG
	}
	cf = O
bH:
	gw = m.G1
	if gw == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gH = m.G1
	if gH == 1 {
		i = ag
		j = t
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 7
		goto a
	}
	aH = ch
	goto Z
bC:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	O = gk
	goto bD
bJ:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	cg = 4
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + cg
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = O
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + cg
	ch = 0
	goto n
bE:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	ce = gt
	goto bF
bG:
	m.StepsLeft = b - 1
	gu = Fn6217(m, O, O)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		goto bJ
	}
	cf = gu
	goto bH
bI:
	ch = cf
	goto n
aa:
	ci = 0
	gJ = m.G1
	if gJ == 2 {
		goto bK
	}
	aI = ci
bL:
	gQ = m.G1
	gR = m.G1
	if gR == 2 {
		goto bM
	}
	cj = ci
bN:
	if base.B2i32(gQ == 0)|base.B2i32(cj == 0) != 0 {
		goto bO
	}
bP:
	gZ = m.G1
	if gZ == 0 {
		goto bQ
	}
bR:
	ha = m.G1
	if ha == 1 {
		i = aH
		j = t
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 8
		goto a
	}
	goto ab
bK:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	aI = gP
	goto bL
bS:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = 0
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	ck = 4
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + ck
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = aI
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + ck
	goto bR
bM:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	cj = gX
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn12419(m, aI)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		goto bS
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(u+4))) = c
	ah = base.B2i32(c == 0)
	goto af
ag:
	if ah != 0 {
		aL = ah
		goto f
	}
	aJ = c & 3
	if aJ != 0 {
		aL = aJ
		goto f
	}
	aK = aJ
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5546(m, u, c)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		i = u
		j = aK
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 9
		goto a
	}
	goto aj
ak:
	hh = m.G0
	cl = 16
	aM = hh - cl
	m.G0 = aM
	m.StepsLeft = b - 1
	cm = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = cm
	hi = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	m.StepsLeft = b - 1
	hj = Fn10719(m, hi)
	a = m.M
	b = m.StepsLeft
	m.G0 = aM + cl
	cn = base.B2i32(hj != 0)
	if cn != 0 {
		aN = cn
		goto al
	}
	m.StepsLeft = b
	return u
am:
	aO = 0
	hl = m.G1
	if hl == 2 {
		goto bT
	}
	aP = 482
	aQ = u
	aR = 3216
	ai = u
	co = aO
	cp = aO
bU:
	hw = m.G1
	if hw == 2 {
		goto bV
	}
	cq = aO
bW:
	hD = m.G1
	if hD == 0 {
		goto bX
	}
	aT = co
	aU = cp
bY:
	hF = m.G1
	cs = 0
	if base.B2i32(hF == cs)|base.B2i32(cq == cs) != 0 {
		goto bZ
	}
	ct = ai
b0:
	hI = m.G1
	if hI == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hS = m.G1
	if hS == 1 {
		i = u
		j = aN
		k = c
		l = e
		n = f
		o = h
		p = g
		q = 10
		goto a
	}
	cv = cu
	goto an
bT:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 24
	hp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(D)))
	hr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(D)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(D)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aP = hq
	aQ = hr
	aR = hs
	ai = ht
	co = hv
	cp = hu
	goto bU
b2:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aT
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 24
	cu = 0
	goto o
bV:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	cq = hC
	goto bW
bX:
	hE = m.G0
	aS = hE - 16
	m.G0 = aS
	m.StepsLeft = b - 1
	cr = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = cr
	aT = cr
	aU = aS
	goto bY
bZ:
	m.StepsLeft = b - 1
	hG = Fn5193(m, aT, aP, aQ, aR, ai)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto b2
	}
	ct = hG
	goto b0
b1:
	m.G0 = aU + 16
	cu = ct
	goto o
ap:
	m.StepsLeft = b
	return aV
ar:
	aj = 2
	hV = base.B2i32(P != aj)
	if P != aj {
		goto b3
	}
	cC = 1
b4:
	if P != aj {
		goto b5
	}
	cD = 2
b6:
	aX = hV + aW
	aY = cD
	aZ = cC
	goto as
b3:
	cC = aj
	goto b4
b5:
	cD = 3
	goto b6
at:
	hX = m.G1
	if hX == 2 {
		goto b7
	}
	ak = aX
	a1 = aZ
	a2 = aY
b8:
	h5 = m.G1
	if h5 == 2 {
		goto b9
	}
	a3 = 0
ca:
	ic = m.G1
	cE = 0
	if base.B2i32(ic == cE)|base.B2i32(a3 == cE) != 0 {
		goto cb
	}
	a4 = ak
cc:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(a3 == 1) != 0 {
		goto cd
	}
ce:
	ii = m.G1
	if ii == 0 {
		goto cf
	}
cg:
	is = m.G1
	if is == 1 {
		i = aX
		j = aY
		k = aZ
		l = cz
		n = P
		o = cA
		p = cB
		q = 11
		goto a
	}
	goto au
b7:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 12
	h1 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	h3 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	ak = h2
	a1 = h3
	a2 = h4
	goto b8
p:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = cH
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cG
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a2
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 12
	goto cg
b9:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 4
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	a3 = ib
	goto ca
cb:
	m.StepsLeft = b - 1
	id = Fn10738(m, ak, a1, a2)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		cG = ak
		cH = 0
		goto p
	}
	a4 = id
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5150(m, a4)
	a = m.M
	b = m.StepsLeft
	cF = 1
	ih = m.G1
	if ih == cF {
		cG = a4
		cH = cF
		goto p
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6339(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bA, bB, bC, bD, bE, q, bF, bG, bH, bI, bJ, r, aM, S, k int32
	var T, bK, bL, bM, bN, bO, bP, bQ, e, bR, bS, aN, U, aO, bT, bU int32
	var A, bV, bW, V, aP, bX, aQ, bY, bZ, B, aR, aS, b0, aT, C, W int32
	var b1, aU, s, b2, b3, b4, b5, b6, n, b7, b8, b9, ca, cb, cc, D int32
	var X, Y, Z, aa, aV, cd, ce, cf, cg, ch, ci, cj, aW, ck, cl, ab int32
	var cm, aX, cn, co, aY, cp, cq, cr, cs, ct, cu, cv, o, cw, cx, cy int32
	var aZ, cz, ac, cA, c, a0, E, cB, t, cC, ad, ae, u, af, cD, a1 int32
	var cE, a2, cF, cG, v, a3, a4, ag, d, cH, cI, cJ, a5, cK, ah, F int32
	var cL, ai, aj, ak, al, cM, am, cN, cO, cP, cQ, cR, a6, cS, cT, a7 int32
	var a8, cU, cV, cW, cX, cY, cZ, c0, a9, c1, c2, G, c3, an, ba, c4 int32
	var c5, ao, ap, H, c6, bb, c7, c8, aq, c9, bc, da, db, bd, I, dc int32
	var dd, de, df, dg, dh, di, be, dj, dk, dl, ar, dm, bf, as, l, dn int32
	var bg, bh, bi, bj, at, do, dp, dq, J, dr, ds, bk, K, dt, du, dv int32
	var au, dw, dx, dy, L, dz, bl, dA, w, x, y, dB, dC, dD, av, aw int32
	var ax, dE, dF, N, dG, dH, dI, ay, O, P, Q, dJ, az, dK, dL, dM int32
	var dN, dO, bm, dP, dQ, bn, bo, dR, dS, dT, dU, dV, dW, dX, bp, dY int32
	var dZ, aA, bq, aB, aC, d0, br, d1, d2, d3, d4, d5, d6, d7, d8, bs int32
	var d9, ea, eb, ec, ed, ee, R, ef, eg, eh, aD, aE, aF, aG, ei, aH int32
	var ej, ek, el, em, en, bt, eo, ep, bu, bv, eq, er, es, et, eu, ev int32
	var ew, bw, ex, ey, aI, bx, aJ, aK, ez, by, eA, eB, eC, eD, eE, eF int32
	var eG, eH, bz, eI, eJ, eK, eL, eM, eN, aL, eO, eP, eQ, f, g, h int32
	var i, j, eR, eS, eT, eU, eV, eW, z, eX, eY, eZ int32
	p = 0
	bA = m.G1
	if bA == 2 {
		goto i
	}
	r = l0
	aM = p
	S = p
	k = p
	T = p
j:
	bK = m.G1
	if bK == 2 {
		goto k
	}
	e = p
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	A = aM
n:
	bV = m.G1
	if bV == 0 {
		goto o
	}
	C = A
	W = S
p:
	b1 = m.G1
	aU = 0
	if base.B2i32(b1 == aU)|base.B2i32(e == aU) != 0 {
		goto q
	}
	ac = r
r:
	cA = m.G1
	if cA == 0 {
		goto s
	}
	c = ac
	a0 = C
	E = W
t:
	cB = m.G1
	if cB != 0 {
		goto u
	}
	t = base.B2i32(c == 0)
v:
	cC = m.G1
	if cC == 0 {
		goto w
	}
	u = t
	af = E
x:
	cD = m.G1
	if u != 0 {
		goto y
	}
	a1 = 1
z:
	if a1 != 0 {
		goto A
	}
B:
	cG = m.G1
	if cG == 0 {
		goto C
	}
	ag = u
	d = af
D:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	cJ = m.G1
	if cJ == 0 {
		goto G
	}
	ah = ag
	F = k
H:
	cL = m.G1
	if cL == 0 {
		goto I
	}
	ak = ah
	al = F
J:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	bf = al
L:
	as = ak
	l = bf
e:
	dn = m.G1
	if dn == 0 {
		goto M
	}
	at = as
N:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
	J = at
P:
	dr = m.G1
	ds = m.G1
	if ds != 0 {
		goto Q
	}
	bk = base.B2i32(J == 2)
R:
	if base.B2i32(dr == 0)&bk == 0 {
		goto S
	}
	bl = J
T:
	dA = m.G1
	if dA == 0 {
		goto U
	}
	w = bl
	x = d
	y = l
b:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
W:
	dD = m.G1
	if dD == 0 {
		goto X
	}
	av = w
	aw = x
	ax = y
Y:
	dE = m.G1
	if dE == 0 {
		goto Z
	}
	N = c
aa:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
ac:
	dI = m.G1
	if dI == 0 {
		goto ad
	}
	ay = N
	O = av
	P = aw
	Q = ax
ae:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 9) != 0 {
		goto af
	}
ag:
	ed = m.G1
	if ed == 0 {
		goto ah
	}
	R = ay
ai:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 10) != 0 {
		goto aj
	}
ak:
	eh = m.G1
	if eh == 0 {
		goto al
	}
	aD = R
	aE = O
	aF = P
	aG = Q
am:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 11) != 0 {
		goto an
	}
ao:
	eM = m.G1
	if eM == 0 {
		goto ap
	}
	aL = aD
aq:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 12) != 0 {
		goto ar
	}
as:
	eQ = m.G1
	if eQ == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 20
	bE = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = bF
	aM = bJ
	S = bG
	k = bH
	T = bI
	goto j
a:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = j
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = T
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 20
	m.StepsLeft = b
	return 0
k:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	e = bQ
	goto l
m:
	bS = m.G0
	aN = 16
	U = bS - aN
	m.G0 = U
	m.StepsLeft = b - 1
	aO = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aO
	bT = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	m.StepsLeft = b - 1
	bU = Fn10719(m, bT)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + aN
	A = base.B2i32(bU != 0)
	goto n
o:
	if A != 0 {
		c = r
		a0 = A
		E = S
		goto t
	}
	bW = m.G0
	V = bW - 16
	m.G0 = V
	m.StepsLeft = b - 1
	aP = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aP
	bX = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	m.StepsLeft = b - 1
	aQ = Fn10743(m, bX)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto au
	}
	B = 0
av:
	m.G0 = V + 16
	aR = 0
	aS = base.B2i32(B&1 == aR)
	if aS == aR {
		goto aw
	}
	m.StepsLeft = b - 1
	b0 = Fn9892(m, B)
	a = m.M
	b = m.StepsLeft
	aT = b0
ax:
	C = aT
	W = aS
	goto p
au:
	bY = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+32)))
	B = bZ
	goto av
aw:
	aT = B<<8 | 14
	goto ax
q:
	s = 0
	b2 = m.G1
	if b2 == 2 {
		goto ay
	}
	D = r
	X = C
	Y = s
	Z = s
	aa = s
	aV = s
az:
	cd = m.G1
	if cd == 2 {
		goto aA
	}
	aW = s
aB:
	ck = m.G1
	if ck == 0 {
		goto aC
	}
	ab = aV
aD:
	cm = m.G1
	aX = 0
	if base.B2i32(cm == aX)|base.B2i32(aW == aX) != 0 {
		goto aE
	}
	aY = D
aF:
	cp = m.G1
	if cp == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cz = m.G1
	if cz == 1 {
		f = r
		g = C
		h = W
		i = k
		j = 0
		goto a
	}
	ac = aZ
	goto r
ay:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(n)+20))
	D = b7
	X = b8
	Y = b9
	Z = ca
	aa = cb
	aV = cc
	goto az
aH:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ab
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 24
	aZ = 0
	goto f
aA:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aW = cj
	goto aB
aC:
	m.StepsLeft = b - 1
	cl = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	ab = cl
	goto aD
aE:
	m.StepsLeft = b - 1
	cn = Fn4813(m, D, X, Y, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto aH
	}
	aY = cn
	goto aF
aG:
	aZ = aY
	goto f
s:
	m.StepsLeft = b
	return ac
u:
	t = a0
	goto v
w:
	if t != 0 {
		w = t
		x = E
		y = k
		goto b
	}
	if c&3 != 0 {
		w = t
		x = E
		y = k
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = ad & 2048
	if ae != 0 {
		w = ad
		x = ae
		y = k
		goto b
	}
	u = base.B2i32(ad&16415 != 16389)
	af = ae
	goto x
y:
	a1 = cD
	goto z
A:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 1) != 0 {
		goto aI
	}
aJ:
	goto B
aI:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cF = m.G1
	if cF == a2 {
		f = c
		g = u
		h = af
		i = k
		j = a2
		goto a
	}
	goto aJ
C:
	v = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if v == 0 {
		av = u
		aw = v
		ax = k
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	a4 = base.B2i32(a3 < 0)
	if a3 < 0 {
		ay = c
		O = a4
		P = v
		Q = k
		goto ae
	}
	ag = a4
	d = v
	goto D
E:
	m.StepsLeft = b - 1
	Fn6201(m, d)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		f = c
		g = ag
		h = d
		i = k
		j = 2
		goto a
	}
	goto F
G:
	a5 = d + 72
	cK = *(*int32)(unsafe.Add(a, uint32(a5)))
	ah = a5
	F = cK
	goto H
I:
	if F != 0 {
		as = ah
		l = F
		goto e
	}
	ai = d + 68
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 0 {
		as = ai
		l = aj
		goto e
	}
	ak = ai
	al = aj
	goto J
K:
	am = 0
	cN = m.G1
	if cN == 2 {
		goto aK
	}
	a7 = am
	a8 = am
aL:
	cU = m.G1
	if cU == 2 {
		goto aM
	}
	a9 = am
aN:
	c1 = m.G1
	if c1 == 0 {
		goto aO
	}
	G = a8
aP:
	c3 = m.G1
	if c3 == 0 {
		goto aQ
	}
	ap = a7
	H = G
aR:
	c6 = m.G1
	bb = 0
	if base.B2i32(c6 == bb)|base.B2i32(a9 == bb) != 0 {
		goto aS
	}
	aq = ap
aT:
	c9 = m.G1
	if c9 == 0 {
		goto aU
	}
	bd = H
aV:
	I = bd
c:
	dc = m.G1
	if dc == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dm = m.G1
	if dm == 1 {
		f = c
		g = ak
		h = d
		i = al
		j = 3
		goto a
	}
	bf = ar
	goto L
aK:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(a6)))
	cT = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = cT
	a8 = cS
	goto aL
aX:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(be))) = H
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ap
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	ar = 0
	goto d
aM:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a9 = c0
	goto aN
aO:
	c2 = *(*int32)(unsafe.Add(a, _consts[66]))
	G = c2
	goto aP
aQ:
	if G != 0 {
		I = G
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[67]))
	if !(0 <= an) {
		ap = an
		H = 0
		goto aR
	}
	ba = an & 16777215
	c4 = *(*int32)(unsafe.Add(a, _consts[58]))
	if ba < c4 {
		goto aY
	}
	ao = 0
aZ:
	*(*int32)(unsafe.Add(a, _consts[66])) = ao
	ar = ao
	goto d
aY:
	c5 = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[59])))
	ao = c5
	goto aZ
aS:
	m.StepsLeft = b - 1
	c7 = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aX
	}
	aq = c7
	goto aT
aU:
	if aq < 0 {
		I = H
		goto c
	}
	bc = aq & 16777215
	da = *(*int32)(unsafe.Add(a, _consts[58]))
	if da <= bc {
		I = 0
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(bc<<4)+uint32(_consts[59])))
	bd = db
	goto aV
aW:
	ar = I
	goto d
M:
	bg = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bg == 0 {
		goto a0
	}
	bj = bg
a1:
	at = bj
	goto N
a0:
	bh = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bi = base.B2i32(bh < 0)
	if bh < 0 {
		aD = c
		aE = bi
		aF = d
		aG = l
		goto am
	}
	bj = bi
	goto a1
O:
	m.StepsLeft = b - 1
	dp = Fn6462(m, d, l)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		f = c
		g = at
		h = d
		i = l
		j = 4
		goto a
	}
	J = dp
	goto P
Q:
	bk = T
	goto R
S:
	K = J
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 5) != 0 {
		goto a3
	}
	au = K
a4:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 6) != 0 {
		goto a5
	}
	L = au
a6:
	dz = m.G1
	if base.B2i32(dz == 0)&base.B2i32(L != 2) != 0 {
		K = L
		goto a2
	}
	bl = L
	goto T
a3:
	m.StepsLeft = b - 1
	du = Fn10971(m, K)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		f = c
		g = K
		h = d
		i = l
		j = 5
		goto a
	}
	au = du
	goto a4
a5:
	m.StepsLeft = b - 1
	dx = Fn6462(m, d, l)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		f = c
		g = au
		h = d
		i = l
		j = 6
		goto a
	}
	L = dx
	goto a6
U:
	m.StepsLeft = b
	return c
V:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		f = c
		g = w
		h = x
		i = y
		j = 7
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dF = *(*int32)(unsafe.Add(a, _consts[68]))
	N = dF
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4979(m, N, 25238017, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		f = N
		g = av
		h = aw
		i = ax
		j = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	az = 0
	dK = m.G1
	if dK == 2 {
		goto a7
	}
	bn = az
	bo = az
a8:
	dR = m.G1
	if dR == 2 {
		goto a9
	}
	bp = az
ba:
	dY = m.G1
	if dY == 0 {
		goto bb
	}
	aB = bn
	aC = bo
bc:
	d0 = m.G1
	br = 0
	if base.B2i32(d0 == br)|base.B2i32(bp == br) != 0 {
		goto bd
	}
be:
	d2 = m.G1
	if d2 == 0 {
		goto bf
	}
g:
	ec = m.G1
	if ec == 1 {
		f = ay
		g = O
		h = P
		i = Q
		j = 9
		goto a
	}
	goto ag
a7:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bm)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bn = dQ
	bo = dP
	goto a8
bg:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aC
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = aB
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 8
	goto g
a9:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bp = dX
	goto ba
bb:
	dZ = m.G0
	aA = dZ - 16
	m.G0 = aA
	m.StepsLeft = b - 1
	bq = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bq
	aB = bq
	aC = aA
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn10083(m, aB)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto bg
	}
	goto be
bf:
	m.G0 = aC + 16
	goto g
ah:
	ee = *(*int32)(unsafe.Add(a, _consts[68]))
	R = ee
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4979(m, R, 27749648, 0)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		f = R
		g = O
		h = P
		i = Q
		j = 10
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aH = 0
	ej = m.G1
	if ej == 2 {
		goto bh
	}
	bu = aH
	bv = aH
bi:
	eq = m.G1
	if eq == 2 {
		goto bj
	}
	bw = aH
bk:
	ex = m.G1
	if ex == 0 {
		goto bl
	}
	aJ = bu
	aK = bv
bm:
	ez = m.G1
	by = 0
	if base.B2i32(ez == by)|base.B2i32(bw == by) != 0 {
		goto bn
	}
bo:
	eB = m.G1
	if eB == 0 {
		goto bp
	}
h:
	eL = m.G1
	if eL == 1 {
		f = aD
		g = aE
		h = aF
		i = aG
		j = 11
		goto a
	}
	goto ao
bh:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 8
	en = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(bt)))
	ep = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = ep
	bv = eo
	goto bi
bq:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aK
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = aJ
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 8
	goto h
bj:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bw = ew
	goto bk
bl:
	ey = m.G0
	aI = ey - 16
	m.G0 = aI
	m.StepsLeft = b - 1
	bx = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bx
	aJ = bx
	aK = aI
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn10083(m, aJ)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto bq
	}
	goto bo
bp:
	m.G0 = aK + 16
	goto h
ap:
	eN = *(*int32)(unsafe.Add(a, _consts[68]))
	aL = eN
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4979(m, aL, 27749648, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = aL
		g = aE
		h = aF
		i = aG
		j = 12
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, be, bf, bg, bh, bi, g, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var z, A, w, aS, aT, K, h, L, i, bs, bt, bu, bv, bw, bx, by int32
	var f, bz, bA, aU, N, j, bB, O, bC, aV, bD, bE, x, bF, bG, bH int32
	var P, B, c, d, bI, bJ, aW, bK, Q, bL, y, am, aX, bM, bN, R int32
	var an, ao, bO, ap, bP, bQ, bR, bS, bT, C, bU, bV, bW, bX, bY, aq int32
	var ar, S, aY, aZ, bZ, b0, b1, b2, b3, b4, b5, a0, b6, b7, as, a1 int32
	var b8, b9, ca, at, au, cb, a2, cc, cd, a3, ce, cf, cg, ch, ci, cj int32
	var ck, D, cl, cm, cn, a4, co, e, cp, k, E, F, cq, a5, cr, a6 int32
	var G, av, H, I, cs, T, aw, ax, ct, cu, cv, ay, cw, cx, U, V int32
	var cy, cz, cA, cB, W, az, aA, aB, aC, aD, aE, cC, a7, a8, cD, cE int32
	var cF, cG, cH, aF, cI, cJ, cK, X, aG, aH, cL, cM, cN, cO, cP, cQ int32
	var cR, aI, cS, a9, cT, cU, aJ, cV, ba, cW, cX, bb, bc, cY, cZ, c0 int32
	var c1, c2, c3, aK, c4, c5, c6, c7, c8, bd, aL, aM, aN, aO, aP, aQ int32
	var c9, da, Y, db, dc, dd, aR, Z, aa, ab, ac, ad, ae, de, df, af int32
	var dg, dh, di, J, ag, ah, ai, aj, ak, al, dj, dk, dl, l, n, o int32
	var p, q, r, s, t, dm, dn, do, dp, dq, dr, u, ds, dt, du int32
	v = 0
	be = m.G1
	if be == 2 {
		goto g
	}
	z = l0
	A = l1
	w = l2
	aS = v
	aT = v
	K = v
	h = v
	L = v
	i = v
h:
	bs = m.G1
	if bs == 2 {
		goto i
	}
	f = v
j:
	bz = m.G1
	if bz == 0 {
		goto k
	}
	N = aS
	j = aT
l:
	bB = m.G1
	if bB == 0 {
		goto m
	}
	O = N
n:
	bC = m.G1
	aV = 0
	if base.B2i32(bC == aV)|base.B2i32(f == aV) != 0 {
		goto o
	}
	x = z
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	P = A
	B = O
	c = K
	d = L
r:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	Q = P
t:
	bL = m.G1
	if bL == 0 {
		goto u
	}
	R = x
	an = Q
	ao = B
v:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	e = R
x:
	cp = m.G1
	if cp == 0 {
		goto y
	}
	G = an
	av = ao
	H = h
	I = i
z:
	cs = m.G1
	if cs == 0 {
		goto A
	}
	ax = av
B:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	cv = m.G1
	if cv == 0 {
		goto E
	}
	ay = ax
F:
	cw = m.G1
	if cw == 0 {
		goto G
	}
	V = G
H:
	cy = m.G1
	if cy == 0 {
		goto I
	}
J:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
b:
	cB = m.G1
	if cB == 0 {
		goto L
	}
	W = e
	az = V
	aA = ay
	aB = c
	aC = H
	aD = d
	aE = I
M:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
O:
	c8 = m.G1
	if c8 == 0 {
		goto P
	}
	bd = W
	aL = az
	aM = aA
	aN = aB
	aO = aC
	aP = aD
	aQ = aE
Q:
	c9 = m.G1
	if c9 == 0 {
		goto R
	}
	Y = bd
S:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
U:
	dd = m.G1
	if dd == 0 {
		goto V
	}
	aR = Y
	Z = aL
	aa = aM
	ab = aN
	ac = aO
	ad = aP
	ae = aQ
d:
	de = m.G1
	if de == 0 {
		goto W
	}
	af = aR
X:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	di = m.G1
	if di == 0 {
		goto aa
	}
	J = af
	ag = Z
	ah = aa
	ai = ab
	aj = ac
	ak = ad
	al = ae
c:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
ac:
	dl = m.G1
	if dl == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 36
	bi = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+32))
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = bj
	A = br
	w = bk
	aS = bl
	aT = bm
	K = bn
	h = bo
	L = bp
	i = bq
	goto h
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = t
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 36
	m.StepsLeft = b
	return 0
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	f = by
	goto j
k:
	bA = m.G0
	aU = bA - 16
	m.G0 = aU
	N = base.B2i32(3 <= uint32(z))
	j = aU
	goto l
m:
	if N != 0 {
		W = z
		az = A
		aA = N
		aB = K
		aC = h
		aD = L
		aE = i
		goto M
	}
	O = j + 4
	goto n
o:
	m.StepsLeft = b - 1
	bD = Fn6616(m, w, z, A, O, j)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		l = z
		n = A
		o = O
		p = K
		q = h
		r = L
		s = i
		t = 0
		goto a
	}
	x = bD
	goto p
q:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = j + 12
	B = j + 8
	c = bH
	d = bG
	goto r
s:
	m.StepsLeft = b - 1
	bJ = Fn6536(m, x, P, B)
	a = m.M
	b = m.StepsLeft
	aW = 1
	bK = m.G1
	if bK == aW {
		l = x
		n = P
		o = B
		p = c
		q = h
		r = d
		s = i
		t = aW
		goto a
	}
	Q = bJ
	goto t
u:
	if Q == 0 {
		bd = x
		aL = Q
		aM = B
		aN = c
		aO = h
		aP = d
		aQ = i
		goto Q
	}
	y = c + d
	am = base.B2i32(uint32(y) < uint32(c))
	if uint32(y) < uint32(c) {
		aR = x
		Z = y
		aa = am
		ab = c
		ac = h
		ad = d
		ae = i
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bM = base.B2i32(uint32(aX) < uint32(y))
	if uint32(aX) < uint32(y) {
		aR = bM
		Z = y
		aa = am
		ab = c
		ac = h
		ad = d
		ae = i
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, _consts[69]))
	R = bN
	an = y
	ao = am
	goto v
w:
	ap = 0
	bP = m.G1
	if bP == 2 {
		goto ae
	}
	aq = R
	ar = 16
	S = 27749872
	aY = ap
	aZ = ap
af:
	bZ = m.G1
	if bZ == 2 {
		goto ag
	}
	a0 = ap
ah:
	b6 = m.G1
	if b6 == 0 {
		goto ai
	}
	at = aY
	au = aZ
aj:
	cb = m.G1
	a2 = 0
	if base.B2i32(cb == a2)|base.B2i32(a0 == a2) != 0 {
		goto ak
	}
	a3 = S
al:
	ce = m.G1
	if ce == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	co = m.G1
	if co == 1 {
		l = R
		n = an
		o = ao
		p = c
		q = h
		r = d
		s = i
		t = 2
		goto a
	}
	e = a4
	goto x
ae:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 20
	bT = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	bV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aq = bU
	ar = bV
	S = bW
	aY = bY
	aZ = bX
	goto af
an:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aq
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = at
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	a4 = 0
	goto e
ag:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	a0 = b5
	goto ah
ai:
	b7 = m.G0
	as = b7 - 16
	m.G0 = as
	m.StepsLeft = b - 1
	a1 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = a1
	b8 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+328)))
	at = ca
	au = as
	goto aj
ak:
	m.StepsLeft = b - 1
	cc = Fn5553(m, at, aq, ar, S)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto an
	}
	a3 = cc
	goto al
am:
	m.G0 = au + 16
	a4 = a3
	goto e
y:
	k = e + 20
	E = *(*int32)(unsafe.Add(a, uint32(e+16)))
	F = E & 1
	if F != 0 {
		goto ao
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = cq
ap:
	*(*int64)(unsafe.Add(a, uint32(a5+8))) = 8589935104
	if e == 0 {
		J = e
		ag = k
		ah = k
		ai = c
		aj = E
		ak = d
		al = F
		goto c
	}
	if e&3 != 0 {
		J = e
		ag = k
		ah = k
		ai = c
		aj = E
		ak = d
		al = F
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if cr&31 != 12 {
		J = e
		ag = k
		ah = k
		ai = c
		aj = E
		ak = d
		al = F
		goto c
	}
	a6 = E & -2
	G = k
	av = a6
	H = a6
	I = F
	goto z
ao:
	a5 = k
	goto ap
A:
	T = av
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 27749872 {
		ay = T
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if aw != 0 {
		T = aw
		goto aq
	}
	ax = aw
	goto B
C:
	m.StepsLeft = b - 1
	Fn5019(m, H, 27749872)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		l = e
		n = G
		o = ax
		p = c
		q = H
		r = d
		s = I
		t = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if I == 0 {
		goto ar
	}
	U = G
as:
	*(*int32)(unsafe.Add(a, uint32(U))) = c
	*(*int32)(unsafe.Add(a, uint32(U+12))) = w
	*(*int32)(unsafe.Add(a, uint32(U+4))) = d
	V = base.B2i32(w == 0)
	goto H
ar:
	cx = *(*int32)(unsafe.Add(a, uint32(G)))
	U = cx
	goto as
I:
	if V != 0 {
		goto b
	}
	if w&3 != 0 {
		goto b
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn5546(m, e, w)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		l = e
		n = V
		o = ay
		p = c
		q = H
		r = d
		s = I
		t = 4
		goto a
	}
	goto b
L:
	m.G0 = j + 16
	m.StepsLeft = b
	return e
N:
	a7 = 0
	a8 = 2
	cD = m.G1
	if cD == a8 {
		goto at
	}
	X = W
	aG = a7
	aH = a8
au:
	cL = m.G1
	if cL == 2 {
		goto av
	}
	aI = a7
aw:
	cS = m.G1
	a9 = 0
	if base.B2i32(cS == a9)|base.B2i32(aI == a9) != 0 {
		goto ax
	}
	aJ = X
ay:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(aI == 1) != 0 {
		goto az
	}
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
aC:
	c7 = m.G1
	if c7 == 1 {
		l = W
		n = az
		o = aA
		p = aB
		q = aC
		r = aD
		s = aE
		t = 5
		goto a
	}
	goto O
at:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 12
	cH = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(aF)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	X = cI
	aG = cJ
	aH = cK
	goto au
f:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bc
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bb
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aH
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	goto aC
av:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aI = cR
	goto aw
ax:
	m.StepsLeft = b - 1
	cT = Fn10738(m, X, aG, aH)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		bb = X
		bc = 0
		goto f
	}
	aJ = cT
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5150(m, aJ)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cW = m.G1
	if cW == ba {
		bb = aJ
		bc = ba
		goto f
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	da = *(*int32)(unsafe.Add(a, _consts[70]))
	Y = da
	goto S
T:
	m.StepsLeft = b - 1
	Fn4979(m, Y, 25376322, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		l = Y
		n = aL
		o = aM
		p = aN
		q = aO
		r = aP
		s = aQ
		t = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	af = df
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4979(m, af, 25375405, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		l = af
		n = Z
		o = aa
		p = ab
		q = ac
		r = ad
		s = ae
		t = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn5020(m, J, 25218719)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		l = J
		n = ag
		o = ah
		p = ai
		q = aj
		r = ak
		s = al
		t = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, cA, cB, cC, cD, cE, h, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var c, e, d, bv, G, H, bw, I, i, cO, cP, cQ, cR, cS, cT, cU int32
	var k, cV, cW, bx, y, l, cX, cY, by, bz, ab, aP, ac, cZ, J, bA int32
	var aQ, aR, aS, c0, bB, c1, c2, bC, bD, c3, bE, c4, bF, aT, ad, f int32
	var z, p, c5, c6, bG, c7, aU, c8, ae, c9, aV, bH, A, K, n, da int32
	var bI, db, af, dc, dd, de, df, dg, ag, dh, di, dj, dk, aW, bJ, bK int32
	var bL, dl, dm, dn, do, dp, dq, dr, aX, ds, dt, aY, aZ, du, bM, a0 int32
	var bN, bO, bP, dv, bQ, L, a1, N, ah, a2, ai, dw, dx, bR, dy, dz int32
	var dA, bS, bT, a3, aj, a4, dB, ak, a5, a6, dC, bU, dD, dE, bV, dF int32
	var bW, a7, dG, a8, bX, dH, bY, al, dI, bZ, b0, b1, b2, dJ, dK, dL int32
	var dM, dN, dO, am, dP, dQ, dR, O, dS, an, dT, b3, P, dU, b4, b5 int32
	var ao, Q, dV, b6, b7, b8, ap, R, aq, dW, dX, dY, B, dZ, d0, a9 int32
	var b9, ca, ba, ar, as, d1, at, d2, d3, d4, d5, d6, au, d7, d8, d9 int32
	var ea, av, bb, cb, bc, eb, ec, ed, ee, ef, eg, eh, aw, ei, ej, ax int32
	var ek, cc, bd, C, D, E, el, g, em, cd, ce, ay, S, az, be, en int32
	var aA, bf, bg, eo, cf, ep, eq, bh, er, cg, es, aB, et, bi, ch, ci int32
	var bj, cj, ck, cl, eu, cm, bk, bl, bm, ev, ew, aC, ex, cn, ey, ez int32
	var T, aD, aE, aF, eA, eB, eC, bn, bo, bp, bq, br, eD, eE, eF, eG int32
	var eH, eI, aG, eJ, eK, eL, co, eM, bs, eN, aH, aI, cp, cq, cr, cs int32
	var aJ, aK, aL, aM, aN, U, aO, eO, F, V, W, X, Y, Z, aa, eP int32
	var eQ, eR, ct, cu, cv, cw, cx, cy, cz, eS, eT, bt, eU, eV, eW, q int32
	var r, s, t, u, v, w, x, eX, eY, eZ, e0, e1, e2, j, e3, e4 int32
	var e5 int32
	var bu int64
	o = 0
	cA = m.G1
	if cA == 2 {
		goto j
	}
	c = l0
	e = l1
	d = l2
	bv = o
	G = o
	H = o
	bw = o
	I = o
	i = o
k:
	cO = m.G1
	if cO == 2 {
		goto l
	}
	k = o
m:
	cV = m.G1
	if cV == 0 {
		goto n
	}
	y = bv
	l = bw
o:
	cX = m.G1
	if cX == 0 {
		goto p
	}
	ab = y
	aP = G
	ac = I
q:
	cZ = m.G1
	if cZ == 0 {
		goto r
	}
	aR = aP
	aS = H
s:
	c0 = m.G1
	bB = 0
	if base.B2i32(c0 == bB)|base.B2i32(k == bB) != 0 {
		goto t
	}
u:
	c2 = m.G1
	if c2 == 0 {
		goto v
	}
	bC = aR
	bD = aS
w:
	c3 = m.G1
	if c3 == 0 {
		goto x
	}
	ad = ab
	f = bC
	z = bD
	p = ac
y:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	aU = ad
A:
	c8 = m.G1
	if c8 != 0 {
		goto B
	}
	ae = base.B2i32(aU == 0)
C:
	c9 = m.G1
	if c9 == 0 {
		goto D
	}
	A = ae
	K = z
	n = i
E:
	da = m.G1
	if K != 0 {
		goto F
	}
	bI = 1
G:
	if bI != 0 {
		goto H
	}
	P = K
I:
	dU = m.G1
	if dU == 0 {
		goto J
	}
	ao = c
	Q = p
K:
	dV = m.G1
	if dV == 0 {
		goto L
	}
	ap = ao
	R = d
	aq = A
M:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(k == 3) != 0 {
		goto N
	}
	B = ap
O:
	dZ = m.G1
	if dZ == 0 {
		goto P
	}
	ca = R
Q:
	ba = B
	ar = ca
	as = aq
R:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(k == 4) != 0 {
		goto S
	}
	bs = ba
T:
	eN = m.G1
	if eN == 0 {
		goto U
	}
	cq = bs
	cr = f
	cs = Q
V:
	aJ = cq
	aK = ar
	aL = as
	aM = cr
	aN = P
	U = cs
	aO = n
c:
	eO = m.G1
	if eO == 0 {
		goto W
	}
	F = aJ
	V = aK
	W = aL
	X = aM
	Y = aN
	Z = U
	aa = aO
d:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(k == 5) != 0 {
		goto X
	}
Y:
	eR = m.G1
	if eR == 0 {
		goto Z
	}
	ct = F
	cu = V
	cv = W
	cw = X
	cx = Y
	cy = Z
	cz = aa
aa:
	eS = m.G1
	if eS == 0 {
		goto ab
	}
	bt = ct
ac:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(k == 6) != 0 {
		goto ad
	}
ae:
	eW = m.G1
	if eW == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 36
	cE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = cF
	e = cN
	d = cG
	bv = cH
	G = cI
	H = cL
	bw = cJ
	I = cK
	i = cM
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
	j = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = w
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 36
	m.StepsLeft = b
	return 0
l:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	k = cU
	goto m
n:
	cW = m.G0
	bx = cW - 16
	m.G0 = bx
	y = base.B2i32(c == 0)
	l = bx
	goto o
p:
	if y != 0 {
		F = c
		V = d
		W = y
		X = G
		Y = H
		Z = I
		aa = i
		goto d
	}
	if c&3 != 0 {
		F = c
		V = d
		W = y
		X = G
		Y = H
		Z = I
		aa = i
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if cY&31 != 12 {
		F = c
		V = d
		W = y
		X = G
		Y = H
		Z = I
		aa = i
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bz = by & -2
	ab = bz
	aP = bz
	ac = by
	goto q
r:
	J = aP
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = base.B2i32(J == 27749872)
	if J == 27749872 {
		bC = J
		bD = bA
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if aQ != 0 {
		J = aQ
		goto ag
	}
	aR = aQ
	aS = bA
	goto s
t:
	m.StepsLeft = b - 1
	Fn5019(m, ab, 27749872)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		q = c
		r = d
		s = ab
		t = aR
		u = aS
		v = ac
		w = i
		x = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bE = c + 20
	if ac&1 == 0 {
		goto ah
	}
	bF = bE
ai:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aT
	ad = l + 8
	f = bF
	z = l + 12
	p = aT
	goto y
ah:
	c4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = c4
	goto ai
z:
	m.StepsLeft = b - 1
	c6 = Fn6536(m, f, z, ad)
	a = m.M
	b = m.StepsLeft
	bG = 1
	c7 = m.G1
	if c7 == bG {
		q = c
		r = d
		s = ad
		t = f
		u = z
		v = p
		w = i
		x = bG
		goto a
	}
	aU = c6
	goto A
B:
	ae = aU
	goto C
D:
	if ae != 0 {
		aJ = c
		aK = d
		aL = ae
		aM = f
		aN = z
		U = p
		aO = i
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aV == 0 {
		aJ = c
		aK = d
		aL = aV
		aM = f
		aN = z
		U = p
		aO = i
		goto c
	}
	bH = d & 1
	A = aV
	K = base.B2i32(bH == 0)
	n = bH
	goto E
F:
	bI = da
	goto G
H:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(k == 2) != 0 {
		goto aj
	}
	an = K
ak:
	dT = m.G1
	if an != 0 {
		goto al
	}
	b3 = 1
am:
	if b3 == 0 {
		aJ = c
		aK = d
		aL = A
		aM = f
		aN = an
		U = p
		aO = n
		goto c
	}
	P = an
	goto I
aj:
	af = 0
	dc = m.G1
	if dc == 2 {
		goto an
	}
	aW = f
	bJ = af
	bK = af
	bL = af
ao:
	dl = m.G1
	if dl == 2 {
		goto ap
	}
	aX = af
aq:
	ds = m.G1
	if ds == 0 {
		goto ar
	}
	aY = bJ
	aZ = bL
as:
	du = m.G1
	if aZ != 0 {
		goto at
	}
	bM = 1
au:
	if bM == 0 {
		al = aY
		goto e
	}
	a0 = aW
	bN = aY
	bO = bK
	bP = aZ
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = m.G1
	if dv == 0 {
		goto aw
	}
	N = a0
	ah = bN
	a2 = bO
	ai = bP
ax:
	dw = m.G1
	if dw == 0 {
		goto ay
	}
az:
	dx = m.G1
	bR = 0
	if base.B2i32(dx == bR)|base.B2i32(aX == bR) != 0 {
		goto aA
	}
aB:
	dz = m.G1
	if dz == 0 {
		goto aC
	}
aD:
	dA = m.G1
	if dA == 0 {
		goto aE
	}
	a3 = ah
	aj = a2
	a4 = ai
aF:
	dB = m.G1
	if dB == 0 {
		goto aG
	}
	a6 = a3
aH:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aX == 1) != 0 {
		goto aI
	}
aJ:
	dE = m.G1
	if dE == 0 {
		goto aK
	}
	bV = a6
aL:
	dF = m.G1
	if dF == 0 {
		goto aM
	}
	bY = bV
aN:
	al = bY
e:
	dI = m.G1
	if dI == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dS = m.G1
	if dS == 1 {
		q = c
		r = d
		s = A
		t = f
		u = K
		v = p
		w = n
		x = 2
		goto a
	}
	an = O
	goto ak
an:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 16
	dg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ag)))
	di = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aW = dh
	bJ = di
	bK = dk
	bL = dj
	goto ao
h:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = b2
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(am))) = N
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = b0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 16
	O = 0
	goto b
ap:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aX = dr
	goto aq
ar:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aW+8))))
	aY = 1
	aZ = dt & 128
	goto as
at:
	bM = du
	goto au
aw:
	bQ = 0
	L = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	if L == 2 {
		al = bQ
		goto e
	}
	if L == 0 {
		goto aP
	}
	if L&3 != 0 {
		goto aQ
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a1&2048 != 0 {
		goto aR
	}
	N = L
	ah = bQ
	a2 = a1
	ai = a1&31 - 5
	goto ax
aP:
	O = 1
	goto b
aQ:
	O = 1
	goto b
aR:
	O = 1
	goto b
ay:
	switch ai {
	case 0:
		al = ah
		goto e
	default:
	case 7:
		goto aD
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5020(m, N, 25218719)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bZ = ah
		b0 = a2
		b1 = ai
		b2 = 0
		goto h
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(N+16)))
	bT = bS & -2
	a3 = bT
	aj = bS
	a4 = bT
	goto aF
aG:
	ak = a3
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 27749872 {
		bV = ak
		goto aL
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if a5 != 0 {
		ak = a5
		goto aS
	}
	a6 = a5
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5019(m, a4, 27749872)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dD = m.G1
	if dD == bU {
		bZ = a6
		b0 = aj
		b1 = a4
		b2 = bU
		goto h
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bW = N + 20
	a7 = 1
	if aj&a7 == 0 {
		goto aT
	}
	a8 = bW
aU:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a8+8))))
	dH = base.B2i32(bX&128 == 0)
	if bX&128 == 0 {
		a0 = a8
		bN = a7
		bO = aj
		bP = dH
		goto av
	}
	bY = a7
	goto aN
aT:
	dG = *(*int32)(unsafe.Add(a, uint32(bW)))
	a8 = dG
	goto aU
aO:
	O = al
	goto b
al:
	b3 = dT
	goto am
J:
	b4 = 4
	b5 = *(*int32)(unsafe.Add(a, uint32(f+b4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(e+36))) = bu
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 1
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bu
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(e+12))) = uint8(base.B2i32(n == 0))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = b5
	*(*int32)(unsafe.Add(a, uint32(e+b4))) = A
	*(*int64)(unsafe.Add(a, uint32(e+44))) = bu
	if d&2 != 0 {
		goto aV
	}
aW:
	ao = base.B2i32(d&4 == 0)
	Q = b5
	goto K
aV:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 25327480
	goto aW
L:
	if ao != 0 {
		ba = ao
		ar = d
		as = A
		goto R
	}
	b6 = 12
	b7 = d & b6
	if b7 == b6 {
		goto aX
	}
	b8 = 1
aY:
	ap = b8
	R = b7
	aq = e + 36
	goto M
aX:
	b8 = 2
	goto aY
N:
	m.StepsLeft = b - 1
	dX = Fn5639(m, ap, 4)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		q = ap
		r = R
		s = aq
		t = f
		u = P
		v = Q
		w = n
		x = 3
		goto a
	}
	B = dX
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(aq))) = B
	d0 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d0
	if R == 12 {
		goto aZ
	}
	b9 = R
a0:
	*(*int32)(unsafe.Add(a, uint32(e+48))) = B
	ca = b9
	goto Q
aZ:
	a9 = B + 4
	*(*int32)(unsafe.Add(a, uint32(e+40))) = a9
	*(*int32)(unsafe.Add(a, uint32(a9))) = 1
	b9 = a9
	goto a0
S:
	at = 0
	d2 = m.G1
	if d2 == 2 {
		goto a1
	}
	av = f
	bb = at
	cb = at
	bc = at
a2:
	eb = m.G1
	if eb == 2 {
		goto a3
	}
	aw = at
a4:
	ei = m.G1
	if ei == 0 {
		goto a5
	}
	ax = cb
a6:
	ek = m.G1
	if ax != 0 {
		goto a7
	}
	cc = 1
a8:
	if cc != 0 {
		goto a9
	}
	bj = av
	cj = bb
	ck = ax
	cl = bc
ba:
	eu = m.G1
	if eu == 0 {
		goto bb
	}
	cm = bj
	bk = cj
	bl = ck
	bm = cl
bc:
	ev = m.G1
	if ev == 0 {
		goto bd
	}
	aC = cm
be:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(aw == 1) != 0 {
		goto bf
	}
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	T = aC
	aD = bk
	aE = bl
	aF = bm
f:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aw == 2) != 0 {
		goto bi
	}
bj:
	eC = m.G1
	if eC == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eM = m.G1
	if eM == 1 {
		q = ba
		r = ar
		s = as
		t = f
		u = P
		v = Q
		w = n
		x = 4
		goto a
	}
	bs = co
	goto T
a1:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 16
	d6 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(au)))
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = d7
	bb = ea
	cb = d8
	bc = d9
	goto a2
g:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = br
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bn
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bo
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 16
	co = 0
	goto i
a3:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	aw = eh
	goto a4
a5:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(av+9))))
	ax = base.B2i32(ej&2 == 0)
	goto a6
a7:
	cc = ek
	goto a8
a9:
	bd = av
	C = bb
	D = ax
	E = bc
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = m.G1
	if el == 0 {
		goto bm
	}
	ay = bd
	S = C
	az = D
	be = E
bn:
	en = m.G1
	if en == 0 {
		goto bo
	}
	bg = be
bp:
	eo = m.G1
	cf = 0
	if base.B2i32(eo == cf)|base.B2i32(aw == cf) != 0 {
		goto bq
	}
br:
	eq = m.G1
	if eq == 0 {
		goto bs
	}
	bh = bg
bt:
	er = m.G1
	if er == 0 {
		goto bu
	}
	ch = ay
	ci = az
bv:
	bj = ch
	cj = S
	ck = ci
	cl = bh
	goto ba
bm:
	g = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	if g == 2 {
		cm = g
		bk = C
		bl = D
		bm = E
		goto bc
	}
	if g == 0 {
		T = g
		aD = C
		aE = D
		aF = E
		goto f
	}
	if g&3 != 0 {
		T = g
		aD = C
		aE = D
		aF = E
		goto f
	}
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	if em&31 != 12 {
		T = g
		aD = C
		aE = D
		aF = E
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ce = cd & -2
	ay = g
	S = cd
	az = ce
	be = ce
	goto bn
bo:
	aA = be
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 27749872 {
		bh = aA
		goto bt
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aA+52)))
	if bf != 0 {
		aA = bf
		goto bw
	}
	bg = bf
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5019(m, az, 27749872)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		bn = ay
		bo = S
		bp = az
		bq = bg
		br = 0
		goto g
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	cg = ay + 20
	if S&1 == 0 {
		goto bx
	}
	aB = cg
by:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aB+9))))
	bi = et & 2
	if bi != 0 {
		bd = aB
		C = S
		D = bi
		E = bh
		goto bl
	}
	ch = aB
	ci = bi
	goto bv
bx:
	es = *(*int32)(unsafe.Add(a, uint32(cg)))
	aB = es
	goto by
bb:
	co = bj
	goto i
bd:
	ew = *(*int32)(unsafe.Add(a, _consts[70]))
	aC = ew
	goto be
bf:
	m.StepsLeft = b - 1
	Fn4979(m, aC, 25376133, 0)
	a = m.M
	b = m.StepsLeft
	cn = 1
	ey = m.G1
	if ey == cn {
		bn = aC
		bo = bk
		bp = bl
		bq = bm
		br = cn
		goto g
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	m.StepsLeft = b - 1
	Fn5020(m, T, 25218719)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bn = T
		bo = aD
		bp = aE
		bq = aF
		br = 2
		goto g
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aH = bs + 16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == -1 {
		ct = aH
		cu = ar
		cv = as
		cw = aI
		cx = P
		cy = Q
		cz = n
		goto aa
	}
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI + cp
	cq = aH
	cr = aI
	cs = cp
	goto V
W:
	m.G0 = l + 16
	m.StepsLeft = b
	return U
X:
	m.StepsLeft = b - 1
	Fn5020(m, F, 25218719)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		q = F
		r = V
		s = W
		t = X
		u = Y
		v = Z
		w = aa
		x = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	eT = *(*int32)(unsafe.Add(a, _consts[71]))
	bt = eT
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4979(m, bt, 25375041, 0)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		q = bt
		r = cu
		s = cv
		t = cw
		u = cx
		v = cy
		w = cz
		x = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, aS, aT, aU, aV, aW, e, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, d, i, j, g, k, ai, aj, ak, p, q, a7, a8, a9, ba, bb int32
	var bc, bd, l, be, bf, n, T, al, b, r, s, bg, bh, am, an, bi int32
	var ao, bj, ap, aq, U, I, bk, ar, V, bl, bm, D, bn, as, at, au int32
	var av, bo, J, K, L, N, bp, W, bq, br, X, bs, aw, ax, ay, bt int32
	var bu, t, u, E, az, aA, bv, F, G, H, bw, bx, by, Y, bz, bA int32
	var O, bB, P, Q, bC, bD, bE, aB, aC, bF, aD, aE, aF, aG, bG, bH int32
	var Z, R, aa, ab, ac, ad, ae, bI, bJ, bK, bL, bM, bN, bO, aH, bP int32
	var bQ, af, S, bR, bS, bT, bU, bV, bW, bX, aI, bY, bZ, aJ, b0, aK int32
	var b1, b2, b3, b4, b5, b6, b7, b8, aL, b9, ca, cb, cc, cd, ag, aM int32
	var aN, ah, aO, aP, aQ, ce, cf, cg, aR, h, ch, v, w, x, y, z int32
	var A, B, C, ci, cj, ck, cl, cm, cn, f, co, cp, cq int32
	o = 0
	aS = m.G1
	if aS == 2 {
		goto c
	}
	d = l0
	i = l1
	j = l2
	g = l3
	k = l4
	ai = o
	aj = o
	ak = o
	p = o
	q = o
d:
	a7 = m.G1
	if a7 == 2 {
		goto e
	}
	l = o
f:
	be = m.G1
	if be == 0 {
		goto g
	}
	b = ai
	r = aj
	s = ak
h:
	bg = m.G1
	if bg == 0 {
		goto i
	}
	U = j
	I = r
j:
	bk = m.G1
	ar = 0
	if base.B2i32(bk == ar)|base.B2i32(l == ar) != 0 {
		goto k
	}
	D = I
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	au = U
	av = D
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	J = au
	K = av
	L = s
	N = p
p:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	X = d
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	t = X
	u = J
	E = K
	az = L
	aA = N
t:
	bv = m.G1
	if bv == 0 {
		goto u
	}
	F = az
	G = aA
	H = q
v:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	Y = g
x:
	bz = m.G1
	if bz == 0 {
		goto y
	}
	O = Y
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	P = u
	Q = O
B:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
D:
	bE = m.G1
	if bE == 0 {
		goto E
	}
	aB = P
	aC = Q
F:
	bF = m.G1
	if bF == 0 {
		goto G
	}
	Z = t
	R = aB
	aa = aC
	ab = E
	ac = F
	ad = G
	ae = H
H:
	bI = m.G1
	if bI == 0 {
		goto I
	}
J:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
L:
	cd = m.G1
	if cd == 0 {
		goto M
	}
	ag = Z
	aM = R
	aN = aa
	ah = ab
	aO = ac
	aP = ad
	aQ = ae
N:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(l == 5) != 0 {
		goto O
	}
	aR = ah
P:
	h = aR
a:
	ch = m.G1
	if ch == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 40
	aW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aX
	i = a6
	j = aY
	g = aZ
	k = a0
	ai = a1
	aj = a2
	ak = a3
	p = a4
	q = a5
	goto d
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = C
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 40
	m.StepsLeft = c
	return 0
e:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	l = bd
	goto f
g:
	bf = m.G0
	n = bf - 48
	m.G0 = n
	T = 0
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	al = n + 16
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = al
	b = n
	r = T
	s = al
	goto h
i:
	switch j {
	case 0:
	case 1:
		au = j
		av = r
		goto n
	case 2, 3:
		t = d
		u = j
		E = r
		az = s
		aA = p
		goto t
	default:
		Z = d
		R = j
		aa = g
		ab = r
		ac = s
		ad = p
		ae = q
		goto H
	}
	if k != 0 {
		ag = d
		aM = j
		aN = g
		ah = r
		aO = s
		aP = p
		aQ = q
		goto N
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+8)))
	am = bh - -64
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an != 0 {
		goto R
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ao = bi + 36
	bj = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = ao
	aq = bj
S:
	U = ap
	I = aq
	goto j
R:
	ap = am
	aq = an
	goto S
k:
	V = 0
	m.StepsLeft = c - 1
	bl = Fn6672(m, d, I, -1, 14, V, V)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		v = d
		w = U
		x = g
		y = I
		z = s
		A = p
		B = q
		C = V
		goto b
	}
	D = bl
	goto l
m:
	as = i + 12
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = at
	*(*int32)(unsafe.Add(a, uint32(as))) = D
	*(*int32)(unsafe.Add(a, uint32(at+4))) = D
	h = 1
	goto a
o:
	J = b + 16
	K = 0
	L = b + 40
	N = b + 44
	goto p
q:
	W = 1
	m.StepsLeft = c - 1
	bq = Fn6879(m, d, J, W, g, k, 0, L, N)
	a = m.M
	c = m.StepsLeft
	br = m.G1
	if br == W {
		v = d
		w = J
		x = g
		y = K
		z = L
		A = N
		B = q
		C = W
		goto b
	}
	X = bq
	goto r
s:
	if X == 0 {
		h = K
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aw != 0 {
		ax = i + 12
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		*(*int32)(unsafe.Add(a, uint32(ay+4))) = aw
		bt = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(ax))) = bt
		bu = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(bu+8))) = ay
		h = 1
		goto a
	}
	h = 1
	goto a
u:
	F = b + 16
	G = b + 40
	H = b + 44
	goto v
w:
	m.StepsLeft = c - 1
	bx = Fn6879(m, t, F, u, g, k, 0, G, H)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		v = t
		w = u
		x = g
		y = E
		z = F
		A = G
		B = H
		C = 2
		goto b
	}
	Y = bx
	goto x
y:
	if Y == 0 {
		h = E
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = bA
	goto z
A:
	if O != 0 {
		aB = u
		aC = O
		goto F
	}
	P = base.B2i32(u == 2)
	Q = b + 16
	goto B
C:
	m.StepsLeft = c - 1
	Fn6880(m, t, i, Q, k, P)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		v = t
		w = P
		x = Q
		y = E
		z = F
		A = G
		B = H
		C = 3
		goto b
	}
	goto D
E:
	h = 1
	goto a
G:
	aD = 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aE == 0 {
		h = aD
		goto a
	}
	aF = i + 12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = aE
	bG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bH+8))) = aG
	h = aD
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	goto J
K:
	bK = m.G1
	if bK == 2 {
		goto T
	}
	af = 25295991
	S = b
U:
	bR = m.G1
	if bR == 2 {
		goto V
	}
	aI = 0
W:
	bY = m.G1
	if bY == 0 {
		goto X
	}
Y:
	b0 = m.G1
	aK = 0
	if base.B2i32(b0 == aK)|base.B2i32(aI == aK) != 0 {
		goto Z
	}
aa:
	b2 = m.G1
	if b2 == 0 {
		goto ab
	}
ac:
	cc = m.G1
	if cc == 1 {
		v = Z
		w = R
		x = aa
		y = ab
		z = ac
		A = ad
		B = ae
		C = 4
		goto b
	}
	goto L
T:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(aH)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	af = bP
	S = bQ
	goto U
ad:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = af
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = S
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	goto ac
V:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aI = bX
	goto W
X:
	bZ = m.G0
	aJ = bZ - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = S
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn5007(m, af, S)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ad
	}
	goto aa
ab:
	m.StepsLeft = c - 1
	Fn5010(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = c - 1
	cf = Fn6682(m, ag, i, k, 0)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		v = ag
		w = aM
		x = aN
		y = ah
		z = aO
		A = aP
		B = aQ
		C = 5
		goto b
	}
	aR = cf
	goto P
Q:
	m.G0 = b + 48
	m.StepsLeft = c
	return h
}
func Fn6929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, ay, az, aA, aB, aC, k, aD, aE, aF, aG, aH, aI, aJ, l, g int32
	var f, aa, ab, ac, A, aK, aL, aM, aN, aO, aP, aQ, n, aR, aS, L int32
	var aT, aU, B, o, b, aV, ad, aW, aX, N, aY, O, aZ, P, ae, af int32
	var a0, C, Q, a1, a2, ag, a3, ah, ai, d, D, a4, a5, a6, h, E int32
	var a7, a8, a9, R, ba, S, bb, T, aj, ak, bc, F, U, bd, be, bf int32
	var al, am, e, an, bg, ao, ap, aq, z, i, ar, V, bh, as, bi, bj int32
	var G, H, I, J, K, bk, bl, bm, at, bn, au, av, aw, j, q, W int32
	var bo, bp, bq, X, Y, Z, ax, br, bs, bt, bu, r, s, t, u, v int32
	var w, x, bv, bw, bx, by, bz, bA, p, bB, bC, bD int32
	_ = bs
	y = 0
	ay = m.G1
	if ay == 2 {
		goto d
	}
	l = l0
	g = l1
	f = l2
	aa = y
	ab = y
	ac = y
	A = y
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	n = y
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	B = aa
	o = ab
	b = ac
i:
	aV = m.G1
	ad = 0
	if base.B2i32(aV == ad)|base.B2i32(n == ad) != 0 {
		goto j
	}
	N = B
k:
	aY = m.G1
	if aY != 0 {
		goto l
	}
	O = base.B2i32(N == 0)
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	C = O
	Q = A
o:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	ah = l
q:
	ai = ah
	d = C
	D = Q
r:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
	h = ai
	E = o
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	R = E
v:
	ba = m.G1
	if ba != 0 {
		goto w
	}
	S = base.B2i32(R == 0)
x:
	bb = m.G1
	if bb == 0 {
		goto y
	}
	F = S
	U = D
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
	al = h
B:
	am = al
	e = F
	an = U
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
	G = am
	H = g
	I = f
	J = d
	K = an
E:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(n == 4) != 0 {
		goto F
	}
	at = H
G:
	bn = m.G1
	if bn == 0 {
		goto H
	}
	X = G
	Y = at
	Z = I
	ax = J
I:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(n == 5) != 0 {
		goto J
	}
K:
	bu = m.G1
	if bu == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = aD
	g = aJ
	f = aE
	aa = aF
	ab = aG
	ac = aH
	A = aI
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = x
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = w
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 28
	m.StepsLeft = c
	return 0
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	n = aQ
	goto g
h:
	aS = m.G0
	L = aS - 16
	m.G0 = L
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	B = L + 8
	o = aU
	b = L
	goto i
j:
	m.StepsLeft = c - 1
	aW = Fn9322(m, o, l, B)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		r = l
		s = g
		t = f
		u = B
		v = o
		w = A
		x = 0
		goto a
	}
	N = aW
	goto k
l:
	O = N
	goto m
n:
	if O == 0 {
		goto M
	}
	af = A
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	C = a0
	Q = af
	goto o
M:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = base.B2i32(0 <= P)
	if 0 <= P {
		ai = l
		d = P
		D = ae
		goto r
	}
	af = ae
	goto N
p:
	m.StepsLeft = c - 1
	a2 = Fn9325(m, o, l, C)
	a = m.M
	c = m.StepsLeft
	ag = 1
	a3 = m.G1
	if a3 == ag {
		r = l
		s = g
		t = f
		u = C
		v = o
		w = Q
		x = ag
		goto a
	}
	ah = a2
	goto q
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	h = a6
	E = b + 8
	goto t
u:
	m.StepsLeft = c - 1
	a8 = Fn9322(m, h, g, E)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		r = h
		s = g
		t = f
		u = d
		v = E
		w = D
		x = 2
		goto a
	}
	R = a8
	goto v
w:
	S = R
	goto x
y:
	if S == 0 {
		goto O
	}
	ak = D
P:
	bc = *(*int32)(unsafe.Add(a, uint32(h+12)))
	F = bc
	U = ak
	goto z
O:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = base.B2i32(0 <= T)
	if 0 <= T {
		am = h
		e = T
		an = aj
		goto C
	}
	ak = aj
	goto P
A:
	m.StepsLeft = c - 1
	be = Fn9325(m, h, g, F)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		r = h
		s = g
		t = f
		u = d
		v = F
		w = U
		x = 3
		goto a
	}
	al = be
	goto B
D:
	if uint32(d) < 128 {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	ao = int32(uint32(d) >> 8)
	if uint32(d) < 16384 {
		z = ao
		i = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ao)
	ap = int32(uint32(d) >> 16)
	if uint32(d) < 2097152 {
		z = ap
		i = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(ap)
	aq = int32(uint32(d) >> 24)
	if uint32(d) < 268435456 {
		z = aq
		i = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aq)
	z = 0
	i = 4
b:
	ar = 12
	V = 1
	bh = (z<<(uint(V)%32) | V) << (uint(i) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-i+ar))) = uint8(bh)
	as = f + ar
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	G = 0
	H = bj
	I = as
	J = i + V
	K = b + (i ^ -1) + 13
	goto E
Q:
	z = d
	i = 0
	goto b
F:
	m.StepsLeft = c - 1
	bl = Fn9457(m, H, K, J)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		r = G
		s = H
		t = I
		u = J
		v = e
		w = K
		x = 4
		goto a
	}
	at = bl
	goto G
H:
	if uint32(e) < 128 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(e)
	au = int32(uint32(e) >> 8)
	if uint32(e) < 16384 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(au)
	av = int32(uint32(e) >> 16)
	if uint32(e) < 2097152 {
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(av)
	aw = int32(uint32(e) >> 24)
	if uint32(e) < 268435456 {
		goto U
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aw)
	j = 4
	q = 0
c:
	W = 1
	bo = (q<<(uint(W)%32) | W) << (uint(j) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-j+12))) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	X = j + W
	Y = bq
	Z = b + (j ^ -1) + 13
	ax = q
	goto I
R:
	j = G
	q = e
	goto c
S:
	j = 1
	q = au
	goto c
T:
	j = 2
	q = av
	goto c
U:
	j = 3
	q = aw
	goto c
J:
	m.StepsLeft = c - 1
	bs = Fn9457(m, Y, Z, X)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		r = X
		s = Y
		t = Z
		u = ax
		v = e
		w = K
		x = 5
		goto a
	}
	goto K
L:
	m.G0 = b + 16
	m.StepsLeft = c
	return 0
}
func Fn6930(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aW, aX, aY, aZ, a0, r, a1, a2, a3, a4, a5, a6, d, p, ao int32
	var ap, y, z, a7, a8, a9, ba, bb, bc, bd, e, be, bf, aq, bg, A int32
	var c, bh, ar, bi, bj, Y, bk, B, bl, C, D, f, bm, bn, as, bo int32
	var at, bp, bq, br, bs, E, n, s, bt, bu, bv, Z, bw, aa, bx, au int32
	var by, F, bz, bA, bB, av, ab, aw, bC, bD, bE, bF, G, o, t, bG int32
	var bH, bI, ac, bJ, ad, bK, ax, bL, H, bM, bN, bO, ay, ae, az, bP int32
	var aA, aB, bQ, aC, bR, aD, w, I, J, x, bS, K, bT, bU, bV, aE int32
	var bW, bX, bY, aF, L, af, bZ, N, b0, b1, b2, aG, b3, aH, q, ag int32
	var ah, ai, b4, b5, b6, b7, b8, aI, aJ, b9, O, P, Q, ca, R, cb int32
	var cc, cd, ce, cf, S, cg, ch, ci, cj, aj, aK, aL, aM, ck, cl, cm int32
	var cn, co, cp, cq, ak, cr, cs, al, ct, T, U, am, V, cu, aN, cv int32
	var cw, W, cx, cy, aO, aP, cz, cA, aQ, cB, aR, aS, cC, aT, aU, cD int32
	var cE, cF, cG, cH, cI, X, cJ, cK, cL, aV, cM, an, cN, cO, cP, cQ int32
	var g, h, i, j, k, l, cR, cS, cT, cU, cV, cW, u, cX, cY, cZ int32
	v = 0
	aW = m.G1
	if aW == 2 {
		goto f
	}
	d = l0
	p = l1
	ao = v
	ap = v
	y = v
	z = v
g:
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	e = v
i:
	be = m.G1
	if be == 0 {
		goto j
	}
	A = ao
	c = ap
k:
	bh = m.G1
	ar = 0
	if base.B2i32(bh == ar)|base.B2i32(e == ar) != 0 {
		goto l
	}
	Y = A
m:
	bk = m.G1
	if bk != 0 {
		goto n
	}
	B = base.B2i32(Y == 0)
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	C = B
	D = y
	f = z
q:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	at = p
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	E = at
	n = C
	s = D
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
	Z = E
w:
	bw = m.G1
	if bw != 0 {
		goto x
	}
	aa = base.B2i32(Z == 0)
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	F = aa
A:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	av = n
C:
	ab = F
	aw = av
D:
	bC = m.G1
	if bC == 0 {
		goto E
	}
	G = ab
	o = aw
	t = s
F:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	ac = G
H:
	bJ = m.G1
	if bJ != 0 {
		goto I
	}
	ad = base.B2i32(ac == 0)
J:
	bK = m.G1
	if bK == 0 {
		goto K
	}
	H = ad
L:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	ay = o
N:
	ae = H
	az = ay
O:
	bP = m.G1
	if bP == 0 {
		goto P
	}
	w = d
	I = ae
	J = az
	x = t
Q:
	bS = m.G1
	if bS == 0 {
		goto R
	}
	K = J
S:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
	aE = w
U:
	bW = m.G1
	if bW == 0 {
		goto V
	}
	aF = aE
W:
	L = aF
	af = K
X:
	bZ = m.G1
	if bZ != 0 {
		goto Y
	}
	N = c + 24
Z:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
	aG = L
ab:
	b3 = m.G1
	if b3 == 0 {
		goto ac
	}
	aH = aG
	q = N
	ag = af
	ah = x
	ai = f
ad:
	b4 = m.G1
	if b4 == 0 {
		goto ae
	}
	P = aH
	Q = q
af:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
	an = Q
ah:
	cN = m.G1
	if cN == 0 {
		goto ai
	}
aj:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 9) != 0 {
		goto ak
	}
al:
	cQ = m.G1
	if cQ == 0 {
		goto am
	}
	m.StepsLeft = b
	return
f:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = a1
	p = a6
	ao = a2
	ap = a3
	y = a4
	z = a5
	goto g
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = l
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
	m.StepsLeft = b
	return
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	e = bd
	goto i
j:
	bf = m.G0
	aq = bf - 48
	m.G0 = aq
	bg = *(*int32)(unsafe.Add(a, _consts[72]))
	A = bg
	c = aq
	goto k
l:
	m.StepsLeft = b - 1
	bi = Fn7537(m, p, A)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		g = d
		h = p
		i = A
		j = y
		k = z
		l = 0
		goto a
	}
	Y = bi
	goto m
n:
	B = Y
	goto o
p:
	if B != 0 {
		aH = d
		q = p
		ag = B
		ah = y
		ai = z
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 12884901888
	C = c + 20
	D = c + 16
	f = c + 40
	goto q
r:
	m.StepsLeft = b - 1
	bn = Fn8493(m, p, C, D, f)
	a = m.M
	b = m.StepsLeft
	as = 1
	bo = m.G1
	if bo == as {
		g = d
		h = p
		i = C
		j = D
		k = f
		l = as
		goto a
	}
	at = bn
	goto s
t:
	bq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = c + 44
	n = br
	s = bs
	goto u
v:
	m.StepsLeft = b - 1
	bu = Fn9322(m, n, s, E)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		g = d
		h = E
		i = n
		j = s
		k = f
		l = 2
		goto a
	}
	Z = bu
	goto w
x:
	aa = Z
	goto y
z:
	if aa == 0 {
		goto an
	}
ao:
	by = *(*int32)(unsafe.Add(a, uint32(n+12)))
	F = by
	goto A
an:
	au = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 <= au {
		ab = au
		aw = n
		goto D
	}
	goto ao
B:
	m.StepsLeft = b - 1
	bA = Fn9325(m, n, s, F)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = d
		h = F
		i = n
		j = s
		k = f
		l = 3
		goto a
	}
	av = bA
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab
	bD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = c + 44
	o = bE
	t = bF
	goto F
G:
	m.StepsLeft = b - 1
	bH = Fn9322(m, o, t, G)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = d
		h = G
		i = o
		j = t
		k = f
		l = 4
		goto a
	}
	ac = bH
	goto H
I:
	ad = ac
	goto J
K:
	if ad == 0 {
		goto ap
	}
aq:
	bL = *(*int32)(unsafe.Add(a, uint32(o+12)))
	H = bL
	goto L
ap:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 <= ax {
		ae = ax
		az = o
		goto O
	}
	goto aq
M:
	m.StepsLeft = b - 1
	bN = Fn9325(m, o, t, H)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = d
		h = H
		i = o
		j = t
		k = f
		l = 5
		goto a
	}
	ay = bN
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae
	aA = 12
	aB = d + aA
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(aC+aA)))
	aD = bR & 3
	w = aC
	I = aB
	J = aD
	x = base.B2i32(aD == 0)
	goto Q
R:
	if x != 0 {
		L = w
		af = J
		goto X
	}
	K = 4 - J
	goto S
T:
	m.StepsLeft = b - 1
	bU = Fn9457(m, w, 27750327, K)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = w
		h = I
		i = K
		j = x
		k = f
		l = 6
		goto a
	}
	aE = bU
	goto U
V:
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aF = bY
	goto W
Y:
	N = I
	goto Z
aa:
	m.StepsLeft = b - 1
	b1 = Fn9457(m, L, N, 20)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = L
		h = N
		i = af
		j = x
		k = f
		l = 7
		goto a
	}
	aG = b1
	goto ab
ac:
	m.G0 = c + 48
	m.StepsLeft = b
	return
ae:
	b5 = *(*int32)(unsafe.Add(a, _consts[73]))
	if q == 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	O = b6
b:
	P = b5
	Q = O
	goto af
c:
	switch q {
	case 0:
		aJ = 28505444
		goto ar
	default:
	case 2:
		goto as
	case 6:
		goto at
	}
	if q&1 != 0 {
		goto au
	}
	aI = 28506972
av:
	aJ = aI
ar:
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = b9
	goto b
at:
	b8 = *(*int32)(unsafe.Add(a, _consts[74]))
	O = b8
	goto b
as:
	b7 = *(*int32)(unsafe.Add(a, _consts[75]))
	O = b7
	goto b
au:
	aI = 28505372
	goto av
ag:
	R = 0
	cb = m.G1
	if cb == 2 {
		goto aw
	}
	aj = Q
	aK = R
	aL = R
	aM = R
ax:
	ck = m.G1
	if ck == 2 {
		goto ay
	}
	ak = R
az:
	cr = m.G1
	if cr == 0 {
		goto aA
	}
	T = aj
	U = aK
	am = aL
	V = aM
aB:
	cu = m.G1
	aN = 0
	if base.B2i32(cu == aN)|base.B2i32(ak == aN) != 0 {
		goto aC
	}
	W = T
aD:
	cx = m.G1
	cy = m.G1
	if cy != 0 {
		goto aE
	}
	aO = base.B2i32(W == 2)
aF:
	if aO != 0 {
		goto aG
	}
	aP = 1
aH:
	if aP != 0 {
		goto aI
	}
	aS = U
aJ:
	cC = m.G1
	if cC == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cM = m.G1
	if cM == 1 {
		g = P
		h = Q
		i = ag
		j = ah
		k = ai
		l = 8
		goto a
	}
	an = aV
	goto ah
aw:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 16
	cf = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(S)))
	ch = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aj = cg
	aK = ci
	aL = cj
	aM = ch
	goto ax
e:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aU
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aT
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	aV = 0
	goto d
ay:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ak = cq
	goto az
aA:
	cs = m.G0
	al = cs - 16
	m.G0 = al
	m.StepsLeft = b - 1
	ct = Fn7517(m, aj)
	a = m.M
	b = m.StepsLeft
	T = ct
	U = 2
	am = al
	V = al + 15
	goto aB
aC:
	m.StepsLeft = b - 1
	cv = Fn10497(m, T, V, 4875)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aT = T
		aU = 0
		goto e
	}
	W = cv
	goto aD
aE:
	aO = V
	goto aF
aG:
	aP = cx
	goto aH
aI:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(ak == 1) != 0 {
		goto aL
	}
	aR = U
aM:
	aS = aR
	goto aJ
aL:
	m.StepsLeft = b - 1
	cA = Fn9452(m, W)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cB = m.G1
	if cB == aQ {
		aT = W
		aU = aQ
		goto e
	}
	aR = cA
	goto aM
aK:
	m.G0 = am + 16
	aV = aS
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4979(m, P, 25385167, c)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		g = P
		h = an
		i = ag
		j = ah
		k = ai
		l = 9
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bW, bX, bY, bZ, b0, p, b1, b2, b3, b4, b5, b6, b7, c, U int32
	var d, az, aA, aB, aC, b8, b9, ca, cb, cc, cd, ce, f, cf, cg, F int32
	var V, ch, ci, aD, w, G, cj, aE, W, ck, aF, aG, aH, x, e, H int32
	var r, cl, aI, cm, aJ, cn, co, X, cp, Y, Z, aa, s, cq, aK, cr int32
	var cs, ct, cu, cv, cw, cx, ab, cy, cz, cA, cB, cC, cD, cE, cF, aL int32
	var cG, cH, aM, cI, cJ, cK, cL, cM, cN, cO, aN, cP, cQ, cR, cS, cT int32
	var aO, aP, cU, I, cV, aQ, cW, cX, cY, cZ, c0, c1, c2, g, c3, c4 int32
	var c5, c6, c7, c8, c9, aR, da, aS, db, dc, aT, aU, dd, aV, de, df int32
	var aW, J, dg, dh, di, dj, dk, dl, aX, dm, dn, do, dp, dq, aY, dr int32
	var K, ds, ac, L, dt, aZ, du, dv, dw, dx, dy, dz, dA, ad, dB, dC int32
	var dD, dE, dF, dG, dH, dI, a0, dJ, dK, a1, dL, dM, dN, dO, dP, dQ int32
	var dR, a2, dS, dT, dU, dV, dW, a3, dX, N, dY, a4, dZ, d0, d1, d2 int32
	var d3, d4, d5, h, d6, d7, d8, d9, ea, eb, ec, a5, ed, a6, ee, ef int32
	var a7, a8, eg, a9, eh, ei, ba, O, ej, ek, el, em, en, eo, bb, ep int32
	var eq, er, es, et, bc, eu, bd, t, ae, ev, be, af, ew, ex, ey, ez int32
	var eA, eB, bf, eC, eD, ag, ah, eE, eF, eG, eH, eI, eJ, eK, eL, bg int32
	var bh, eM, eN, eO, eP, eQ, eR, eS, eT, bi, eU, eV, eW, eX, eY, ai int32
	var bj, bk, bl, bm, eZ, e0, bn, e1, aj, ak, u, P, e2, e3, e4, o int32
	var e5, e6, bo, e7, e8, e9, fa, fb, bp, fc, fd, Q, bq, fe, ff, al int32
	var fg, fh, fi, fj, fk, fl, fm, fn, br, fo, fp, bs, fq, fr, fs, ft int32
	var fu, fv, fw, bt, fx, fy, fz, bu, fA, am, fB, y, fC, fD, z, fE int32
	var A, fF, fG, fH, fI, fJ, R, fK, fL, fM, fN, B, bv, bw, bx, fO int32
	var fP, fQ, fR, fS, fT, fU, by, fV, fW, bz, bA, bB, bC, fX, bD, bE int32
	var bF, fY, fZ, f0, an, bG, ao, ap, aq, bH, bI, ar, f1, bJ, f2, f3 int32
	var f4, f5, f6, f7, f8, f9, S, ga, gb, gc, bK, gd, as, ge, C, at int32
	var gf, bL, bM, bN, au, av, gg, gh, gi, gj, gk, bO, bP, bQ, bR, D int32
	var bS, bT, gl, gm, aw, gn, bU, ax, ay, bV, gp, E, gq, gr, T, gs int32
	var gt, gu, i, j, k, l, n, gv, gw, gx, gy, gz, gA, q, gB, gC int32
	var gD int32
	_ = eM
	v = 0
	bW = m.G1
	if bW == 2 {
		goto p
	}
	c = l0
	U = l1
	d = l2
	az = v
	aA = v
	aB = v
	aC = v
q:
	b8 = m.G1
	if b8 == 2 {
		goto r
	}
	f = v
s:
	cf = m.G1
	if cf == 0 {
		goto t
	}
	x = az
	e = aA
	H = aB
	r = aC
u:
	cl = m.G1
	if x != 0 {
		goto v
	}
	aI = 1
w:
	if aI != 0 {
		goto x
	}
	ac = x
	L = H
y:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	N = ac
A:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 4) != 0 {
		goto B
	}
	bd = N
C:
	t = bd
	ae = L
g:
	ev = m.G1
	if ev == 0 {
		goto D
	}
	af = ae
E:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 5) != 0 {
		goto F
	}
G:
	eY = m.G1
	if eY == 0 {
		goto H
	}
	ak = d
	u = t
	P = af
I:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 6) != 0 {
		goto J
	}
	o = ak
K:
	e5 = m.G1
	if e5 == 0 {
		goto L
	}
M:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 7) != 0 {
		goto N
	}
	am = P
O:
	fB = m.G1
	if fB != 0 {
		goto P
	}
	y = base.B2i32(am == 0)
Q:
	fC = m.G1
	if fC == 0 {
		goto R
	}
	z = c
S:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 8) != 0 {
		goto T
	}
	as = y
U:
	ge = m.G1
	if ge == 0 {
		bR = z
		D = o
		bS = u
		bT = as
		goto V
	}
	C = z
	at = as
W:
	gf = m.G1
	if gf == 0 {
		goto X
	}
	au = o
	av = u
Y:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 9) != 0 {
		goto Z
	}
aa:
	gi = m.G1
	if gi == 0 {
		goto ab
	}
	bO = au
	bP = av
	bQ = at
ac:
	bR = C
	D = bO
	bS = bP
	bT = bQ
V:
	gl = m.G1
	if gl == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 28
	b0 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = b1
	U = b7
	d = b2
	az = b3
	aA = b4
	aB = b5
	aC = b6
	goto q
a:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = n
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = r
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 28
	m.StepsLeft = b
	return 0
r:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	f = ce
	goto s
t:
	cg = m.G0
	F = cg - 48
	m.G0 = F
	V = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ch = *(*int32)(unsafe.Add(a, uint32(V+156)))
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = ch
	*(*int32)(unsafe.Add(a, uint32(c+76))) = 2
	ci = *(*int32)(unsafe.Add(a, uint32(V+152)))
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = ci
	if d == 0 {
		goto h
	}
	if d&3 != 0 {
		goto h
	}
	w = d + 4
b:
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if G == 0 {
		goto ae
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if cj&8220 != 0 {
		goto af
	}
	aF = G
ag:
	aG = aF
ah:
	aH = *(*int32)(unsafe.Add(a, _consts[76]))
	x = base.B2i32(aG != aH)
	e = F
	H = aH
	r = V
	goto u
h:
	switch d {
	case 0:
		w = 28505444
		goto b
	default:
	case 2:
		goto ai
	case 6:
		goto aj
	}
	if d&1 != 0 {
		goto ak
	}
	aD = 28506972
al:
	w = aD
	goto b
aj:
	w = 28505440
	goto b
ai:
	w = 28505436
	goto b
ak:
	aD = 28505372
	goto al
ae:
	aG = 0
	goto ah
af:
	aE = G
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(aE+20)))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if ck&8220 != 0 {
		aE = W
		goto am
	}
	aF = W
	goto ag
v:
	aI = cl
	goto w
x:
	cm = m.G1
	aJ = 0
	if base.B2i32(cm == aJ)|base.B2i32(f == aJ) != 0 {
		goto an
	}
	X = x
ao:
	cp = m.G1
	if cp == 0 {
		goto ap
	}
	aa = X
	s = H
aq:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 1) != 0 {
		goto ar
	}
	I = aa
as:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 2) != 0 {
		goto at
	}
	K = I
au:
	ds = m.G1
	if ds == 0 {
		goto av
	}
	ac = K
	L = s
	goto y
an:
	m.StepsLeft = b - 1
	cn = Fn4251(m, d)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		i = c
		j = d
		k = x
		l = H
		n = 0
		goto a
	}
	X = cn
	goto ao
ap:
	Y = X + 8
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		t = Z
		ae = Y
		goto g
	}
	aa = Z
	s = Y
	goto aq
ar:
	aK = 0
	cr = m.G1
	if cr == 2 {
		goto aw
	}
	ab = aK
ax:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto ay
	}
	aL = aK
az:
	if base.B2i32(cy == 0)|base.B2i32(aL == 0) != 0 {
		goto aA
	}
	aM = ab
aB:
	cI = m.G1
	if cI == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aP = 1
	cU = m.G1
	if cU == aP {
		i = c
		j = d
		k = aa
		l = s
		n = aP
		goto a
	}
	I = aO
	goto as
aw:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ab = cx
	goto ax
aD:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + aN
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ab
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aN
	aO = 0
	goto i
ay:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aL = cF
	goto az
aA:
	m.StepsLeft = b - 1
	cG = Fn4244(m)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aD
	}
	aM = cG
	goto aB
aC:
	cJ = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	aO = cJ
	goto i
at:
	aQ = 0
	cW = m.G1
	if cW == 2 {
		goto aE
	}
	g = I
aF:
	c3 = m.G1
	if c3 == 2 {
		goto aG
	}
	aR = aQ
aH:
	da = m.G1
	if da != 0 {
		goto aI
	}
	aS = base.B2i32(g == 0)
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
aL:
	dd = m.G1
	aV = 0
	if base.B2i32(dd == aV)|base.B2i32(aR == aV) != 0 {
		goto aM
	}
	aW = g
aN:
	J = aW
d:
	dg = m.G1
	if dg == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dr = m.G1
	if dr == 1 {
		i = c
		j = d
		k = I
		l = s
		n = 2
		goto a
	}
	K = aY
	goto au
aE:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	g = c2
	goto aF
aP:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + aX
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = g
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + aX
	aY = 0
	goto j
aG:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aR = c9
	goto aH
aI:
	aS = aQ
	goto aJ
aK:
	if aS != 0 {
		J = g
		goto d
	}
	if g&3 != 0 {
		J = g
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = dc & 31
	if int32(1)<<(uint(aT)%32)&1098768 != 0 {
		goto aQ
	}
	aU = 0
aR:
	if aU != 0 {
		J = g
		goto d
	}
	goto aL
aQ:
	aU = base.B2i32(uint32(aT) <= 20)
	goto aR
aM:
	m.StepsLeft = b - 1
	de = Fn7526(m, g, 2)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aP
	}
	aW = de
	goto aN
aO:
	aY = J
	goto j
av:
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	t = K
	ae = s
	goto g
z:
	aZ = 0
	du = m.G1
	if du == 2 {
		goto aS
	}
	ad = aZ
aT:
	dB = m.G1
	dC = m.G1
	if dC == 2 {
		goto aU
	}
	a0 = aZ
aV:
	if base.B2i32(dB == 0)|base.B2i32(a0 == 0) != 0 {
		goto aW
	}
	a1 = ad
aX:
	dL = m.G1
	if dL == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dX = m.G1
	if dX == 1 {
		i = c
		j = d
		k = ac
		l = L
		n = 3
		goto a
	}
	N = a3
	goto A
aS:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	ad = dA
	goto aT
aZ:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + a2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = ad
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + a2
	a3 = 0
	goto k
aU:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	a0 = dI
	goto aV
aW:
	m.StepsLeft = b - 1
	dJ = Fn4244(m)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto aZ
	}
	a1 = dJ
	goto aX
aY:
	dM = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	a3 = dM
	goto k
B:
	a4 = 0
	dZ = m.G1
	if dZ == 2 {
		goto a0
	}
	h = N
a1:
	d6 = m.G1
	if d6 == 2 {
		goto a2
	}
	a5 = a4
a3:
	ed = m.G1
	if ed != 0 {
		goto a4
	}
	a6 = base.B2i32(h == 0)
a5:
	ee = m.G1
	if ee == 0 {
		goto a6
	}
a7:
	eg = m.G1
	a9 = 0
	if base.B2i32(eg == a9)|base.B2i32(a5 == a9) != 0 {
		goto a8
	}
	ba = h
a9:
	O = ba
e:
	ej = m.G1
	if ej == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eu = m.G1
	if eu == 1 {
		i = c
		j = d
		k = N
		l = L
		n = 4
		goto a
	}
	bd = bc
	goto C
a0:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	h = d5
	goto a1
bb:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + bb
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = h
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + bb
	bc = 0
	goto l
a2:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	a5 = ec
	goto a3
a4:
	a6 = a4
	goto a5
a6:
	if a6 != 0 {
		O = h
		goto e
	}
	if h&3 != 0 {
		O = h
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = ef & 31
	if int32(1)<<(uint(a7)%32)&1098768 != 0 {
		goto bc
	}
	a8 = 0
bd:
	if a8 != 0 {
		O = h
		goto e
	}
	goto a7
bc:
	a8 = base.B2i32(uint32(a7) <= 20)
	goto bd
a8:
	m.StepsLeft = b - 1
	eh = Fn7526(m, h, 2)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto bb
	}
	ba = eh
	goto a9
ba:
	bc = O
	goto l
D:
	*(*int32)(unsafe.Add(a, uint32(r+156))) = d
	be = r + 152
	*(*int32)(unsafe.Add(a, uint32(be))) = t
	af = be
	goto E
F:
	ex = m.G1
	if ex == 2 {
		goto be
	}
	ag = t
	ah = d
bf:
	eE = m.G1
	eF = m.G1
	if eF == 2 {
		goto bg
	}
	bg = 0
bh:
	if base.B2i32(eE == 0)|base.B2i32(bg == 0) != 0 {
		goto bi
	}
m:
	eX = m.G1
	if eX == 1 {
		i = c
		j = d
		k = t
		l = af
		n = 5
		goto a
	}
	goto G
be:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 8
	eB = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(bf)))
	eD = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	ag = eC
	ah = eD
	goto bf
bj:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ag
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = ah
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 8
	goto m
bg:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bg = eL
	goto bh
bi:
	bh = 1
	m.StepsLeft = b - 1
	eM = Fn4345(m, ag, bh, ah)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == bh {
		goto bj
	}
	goto m
H:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 10
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ai
	bj = 12
	bk = *(*int32)(unsafe.Add(a, uint32(c+bj)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+16)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bm+44)))
	e0 = *(*int32)(unsafe.Add(a, uint32(bl+bj)))
	bn = base.B2i32(eZ != e0)
	if bn == ai {
		goto bk
	}
	aj = ai
bl:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aj
	ak = aj
	u = bk
	P = bn
	goto I
bk:
	e1 = *(*int32)(unsafe.Add(a, uint32(bm+48)))
	aj = e1
	goto bl
J:
	m.StepsLeft = b - 1
	e3 = Fn5715(m, 98328)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		i = c
		j = ak
		k = u
		l = P
		n = 6
		goto a
	}
	o = e3
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77]))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	goto M
N:
	bo = 0
	e7 = m.G1
	if e7 == 2 {
		goto bm
	}
	Q = o
	bq = bo
bn:
	fe = m.G0
	ff = m.G1
	if ff != 0 {
		goto bo
	}
	al = fe
bp:
	fg = m.G1
	fh = m.G1
	if fh == 2 {
		goto bq
	}
	br = bo
br:
	if base.B2i32(fg == 0)|base.B2i32(br == 0) != 0 {
		goto bs
	}
	bs = Q
bt:
	fq = m.G1
	if fq == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fA = m.G1
	if fA == 1 {
		i = c
		j = o
		k = u
		l = P
		n = 7
		goto a
	}
	am = bu
	goto O
bv:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = Q
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = al
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 8
	bu = 0
	goto n
bm:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 8
	fb = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(bp)))
	fd = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	Q = fc
	bq = fd
	goto bn
bo:
	al = bq
	goto bp
bq:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	br = fn
	goto br
bs:
	m.StepsLeft = b - 1
	fo = Fn12298(m, Q)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bv
	}
	bs = fo
	goto bt
bu:
	m.G0 = al
	bu = bs
	goto n
P:
	y = am
	goto Q
R:
	if y != 0 {
		C = c
		at = y
		goto W
	}
	fD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	z = fD
	goto S
T:
	A = 0
	fF = m.G1
	if fF == 2 {
		goto bw
	}
	B = z
	bv = A
	bw = A
	bx = A
bx:
	fO = m.G1
	if fO == 2 {
		goto by
	}
	by = A
bz:
	fV = m.G1
	fW = m.G1
	if fW != 0 {
		goto bA
	}
	bz = 12
	bA = *(*int32)(unsafe.Add(a, uint32(B+bz)))
	bB = 16
	bC = bA + bB
	fX = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(B+28)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+bB)))
	fY = *(*int32)(unsafe.Add(a, uint32(bF+44)))
	fZ = *(*int32)(unsafe.Add(a, uint32(bE+bz)))
	if fY == fZ {
		goto bB
	}
	an = bD
bC:
	bG = *(*int32)(unsafe.Add(a, uint32(bA+20)))
	ao = fX
	ap = bG
	aq = an
	bH = base.B2i32(an == bG)
bD:
	if bH != 0 {
		goto bE
	}
	bI = 1
bF:
	ar = 0
	f1 = m.G1
	if base.B2i32(f1 == ar)|base.B2i32(by == ar) != 0 {
		goto bG
	}
	bJ = ar
bH:
	if bJ != 0 {
		goto bI
	}
bJ:
	f3 = m.G1
	if f3 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gd = m.G1
	if gd == 1 {
		i = z
		j = o
		k = u
		l = y
		n = 8
		goto a
	}
	as = bK
	goto U
bw:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 16
	fJ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(R)))
	fL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(R)+12))
	B = fK
	bv = fN
	bw = fL
	bx = fM
	goto bx
bL:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(S))) = B
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ao
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	bK = 0
	goto o
by:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	by = fU
	goto bz
bA:
	ao = bv
	ap = bw
	aq = bx
	bH = A
	goto bD
bB:
	f0 = *(*int32)(unsafe.Add(a, uint32(bF+48)))
	an = f0
	goto bC
bE:
	bI = fV
	goto bF
bG:
	bJ = bI
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn11382(m, B, ap, aq)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bL
	}
	goto bJ
bK:
	bK = ao
	goto o
X:
	bL = 12
	bM = C + bL
	bN = e + bL
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	au = bM
	av = bN
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn7148(m, C, U)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		i = C
		j = au
		k = av
		l = at
		n = 9
		goto a
	}
	goto aa
ab:
	gj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	gk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bO = gk
	bP = gj
	bQ = 0
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(bR+12))) = bS
	gm = m.G0
	aw = gm - 16
	m.G0 = aw
	if D == 0 {
		goto f
	}
	gn = *(*int32)(unsafe.Add(a, _consts[61]))
	if gn != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	Fn12630(m, D)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = aw + 16
	gt = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(r+152))) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(r+156))) = gu
	m.G0 = e + 48
	m.StepsLeft = b
	return bT
bM:
	bU = *(*int32)(unsafe.Add(a, _consts[57]))
	if bU == 0 {
		goto bN
	}
	E = bU
bO:
	if E == 0 {
		T = E
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, _consts[78]))
	if gq != 0 {
		T = E
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(E+328)))
	m.StepsLeft = b - 1
	Fn5640(m, gr, D)
	a = m.M
	b = m.StepsLeft
	goto f
c:
	m.StepsLeft = b - 1
	gs = Fn5522(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, gs, D)
	a = m.M
	b = m.StepsLeft
	goto f
bN:
	m.StepsLeft = b - 1
	ax = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = ax
	ay = 0
	if ax == ay {
		T = ay
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	if bV == 0 {
		T = ay
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	E = gp
	goto bO
}
func Fn7334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, cC, cD, cE, cF, cG, w, cH, cI, cJ, cK, S, x, a7, a8, cL int32
	var cM, cN, cO, cP, cQ, cR, i, cS, cT, a9, c, T, cU, ba, cV, U int32
	var V, cW, bb, aC, cX, cY, cZ, c0, c1, y, c2, c3, c4, c5, c6, c7 int32
	var aD, W, X, Y, bc, bd, c8, c9, da, db, dc, dd, de, aE, df, dg int32
	var aF, be, dh, di, dj, Z, aa, aG, dk, bf, bg, dl, dm, r, dn, do int32
	var bh, ab, ac, aH, dp, bi, bj, bk, dq, bl, bm, bn, bo, dr, bp, ds int32
	var dt, bq, br, bs, bt, du, dv, dw, dx, dy, dz, z, dA, dB, dC, bu int32
	var dD, e, dE, bv, dF, bw, aI, aJ, dG, bx, dH, dI, u, h, by, dJ int32
	var H, dK, dL, j, dM, bz, aK, dN, dO, dP, dQ, dR, dS, bA, dT, ad int32
	var dU, dV, dW, dX, dY, dZ, d0, aL, d1, bB, d2, d3, d4, bC, bD, d5 int32
	var bE, d6, d7, d8, bF, d9, ea, eb, ec, ed, ee, bG, ef, eg, eh, ei int32
	var ej, bH, ek, ae, af, el, aM, em, en, eo, ep, eq, A, er, es, et int32
	var eu, ev, ew, aN, ag, ah, ai, bI, bJ, ex, ey, ez, eA, eB, eC, eD int32
	var aO, eE, eF, aP, bK, eG, eH, eI, aj, ak, aQ, eJ, bL, bM, eK, eL int32
	var s, eM, eN, bN, al, am, aR, eO, bO, bP, bQ, eP, bR, bS, bT, bU int32
	var eQ, bV, eR, eS, bW, bX, bY, bZ, eT, eU, eV, eW, eX, eY, B, eZ int32
	var e0, e1, b0, e2, f, e3, e4, b1, aS, e5, e6, e7, aT, aU, e8, b2 int32
	var b3, e9, an, ao, fa, aV, fb, fc, fd, fe, ff, C, fg, fh, fi, fj int32
	var fk, fl, aW, ap, aq, ar, b4, b5, fm, fn, fo, fp, fq, fr, fs, aX int32
	var ft, fu, aY, b6, fv, fw, fx, as, at, aZ, fy, b7, b8, fz, fA, t int32
	var fB, fC, b9, au, av, a0, fD, ca, cb, cc, fE, cd, ce, cf, cg, fF int32
	var ch, fG, fH, ci, cj, ck, cl, fI, fJ, fK, fL, fM, fN, D, fO, fP int32
	var fQ, cm, fR, g, fS, fT, cn, a1, fU, fV, fW, I, J, K, fX, aw int32
	var ax, fY, co, fZ, f0, f1, f2, ay, f3, cp, f4, f5, cq, d, f6, k int32
	var l, n, o, f7, f8, f9, ga, gb, gc, E, gd, ge, gf int32
	var cr, gg, gh, a2, az, gi, aA, cs, ct, a3, a4, F, v, gj, L, gk float64
	var a5, gl, G, cu, cv, cw, cx, cy, N, cz, a6, cA, cB, gm, gn, O float64
	var P, Q, R, p, q float64
	aB = 0
	cr = float64(0)
	cC = m.G1
	if cC == 2 {
		goto o
	}
	S = l0
	x = l1
	a7 = aB
	a8 = aB
	a2 = cr
	az = cr
p:
	cL = m.G1
	if cL == 2 {
		goto q
	}
	i = aB
r:
	cS = m.G1
	if cS == 0 {
		goto s
	}
	c = a7
	T = a8
t:
	cU = m.G1
	if cU == 0 {
		goto u
	}
	U = S
	V = T
	aA = a2
v:
	cW = m.G1
	bb = 0
	if base.B2i32(cW == bb)|base.B2i32(i == bb) != 0 {
		goto w
	}
	e = U
x:
	dE = m.G1
	if dE == 0 {
		goto y
	}
	aI = x
	aJ = V
	a3 = aA
	a4 = az
z:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	dI = m.G1
	if dI == 0 {
		d = e
		goto a
	}
	u = e
	h = aI
	by = aJ
	F = a3
	v = a4
C:
	dJ = m.G1
	if dJ != 0 {
		goto D
	}
	H = base.B2i32(h == 0)
E:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	j = H
G:
	dM = m.G1
	if dM == 0 {
		goto H
	}
	aK = u
	L = F
I:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	N = v
K:
	ej = m.G1
	if ej == 0 {
		goto L
	}
	ae = aK
	af = h
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	f = ae
O:
	e3 = m.G1
	if e3 == 0 {
		goto P
	}
	aS = af
	a6 = L
Q:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
S:
	e7 = m.G1
	if e7 == 0 {
		d = f
		goto a
	}
	aT = f
	aU = aS
	cA = a6
	cB = N
T:
	e8 = m.G1
	if e8 == 0 {
		goto U
	}
	an = aT
	ao = aU
	O = cA
	P = cB
V:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
	g = an
X:
	fS = m.G1
	if fS == 0 {
		goto Y
	}
	a1 = ao
Z:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
ab:
	fW = m.G1
	if fW == 0 {
		d = g
		goto a
	}
	I = g
	J = a1
	K = j
	Q = O
	R = P
c:
	fX = m.G1
	if fX == 0 {
		goto ac
	}
	aw = I
	ax = J
ad:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(i == 7) != 0 {
		goto ae
	}
af:
	f0 = m.G1
	if f0 == 0 {
		goto ag
	}
	ay = aw
ah:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(i == 8) != 0 {
		goto ai
	}
	cq = ay
aj:
	d = cq
a:
	f6 = m.G1
	if f6 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 32
	cG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gg = *(*float64)(unsafe.Add(a, uint32(w)+16))
	gh = *(*float64)(unsafe.Add(a, uint32(w)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	S = cH
	x = cK
	a7 = cI
	a8 = cJ
	a2 = gg
	az = gh
	goto p
b:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = o
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = p
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = q
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 32
	m.StepsLeft = b
	return 0
q:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	i = cR
	goto r
s:
	cT = m.G0
	a9 = cT - 16
	m.G0 = a9
	c = a9
	T = base.B2i32(x&1 == 0)
	goto t
u:
	if T != 0 {
		u = S
		h = x
		by = T
		F = a2
		v = az
		goto C
	}
	gi = *(*float64)(unsafe.Add(a, uint32(S+12)))
	ba = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	cV = *(*int32)(unsafe.Add(a, _consts[79]))
	U = ba
	V = cV
	aA = gi
	goto v
w:
	aC = 0
	cX = m.G1
	if cX == 2 {
		goto al
	}
	aD = U
	W = V
	X = 4
	Y = 20
	bc = aC
	bd = aC
am:
	c8 = m.G1
	if c8 == 2 {
		goto an
	}
	aE = aC
ao:
	df = m.G1
	if df == 0 {
		goto ap
	}
	Z = aD
	aa = bc
	aG = bd
aq:
	dk = m.G1
	bf = 0
	if base.B2i32(dk == bf)|base.B2i32(aE == bf) != 0 {
		goto ar
	}
	r = Z
as:
	dn = m.G1
	do = m.G1
	if do != 0 {
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if r&3 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if ab&31 != 26 {
		goto d
	}
	if ab&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ab & -131078
	bj = ab
	bk = bh
au:
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bl = bj
	bm = bk
	bn = base.B2i32(dq&64 == 0)
av:
	if bn != 0 {
		goto aw
	}
	bo = 1
ax:
	if bo != 0 {
		goto ay
	}
az:
	dt = m.G1
	if dt == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dD = m.G1
	if dD == 1 {
		k = U
		l = x
		n = V
		p = aA
		q = az
		o = 0
		goto b
	}
	e = bu
	goto x
al:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 24
	c1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aD = c2
	W = c7
	X = c3
	Y = c4
	bc = c5
	bd = c6
	goto am
h:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bt
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aG
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 24
	bu = 0
	goto g
an:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aE = de
	goto ao
ap:
	dg = m.G0
	aF = dg - 16
	m.G0 = aF
	be = 12
	dh = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+be)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+328)))
	Z = dj
	aa = aF
	aG = aF + be
	goto aq
ar:
	bg = 1
	m.StepsLeft = b - 1
	dl = Fn5539(m, Z, W, X, bg, Y, aG)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == bg {
		bq = Z
		br = X
		bs = Y
		bt = 0
		goto h
	}
	r = dl
	goto as
at:
	bl = X
	bm = Y
	bn = W
	goto av
d:
	ac = int32(uint32(bh-12) >> 2)
	aH = 127
	dp = base.B2i32(uint32(ac) < uint32(aH))
	if uint32(ac) < uint32(aH) {
		goto aB
	}
	bi = aH
aC:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = bi<<19 | 1610612736
	bj = dp
	bk = ac
	goto au
aB:
	bi = ac
	goto aC
aw:
	bo = dn
	goto ax
ay:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(aE == 1) != 0 {
		goto aD
	}
aE:
	goto az
aD:
	m.StepsLeft = b - 1
	Fn5540(m, r)
	a = m.M
	b = m.StepsLeft
	bp = 1
	ds = m.G1
	if ds == bp {
		bq = r
		br = bl
		bs = bm
		bt = bp
		goto h
	}
	goto aE
aA:
	m.G0 = aa + 16
	bu = r
	goto g
y:
	bv = e + 12
	cs = base.F64_convert_i32_s(x >> 1)
	ct = base.F64_add(aA, cs)
	*(*float64)(unsafe.Add(a, uint32(bv))) = ct
	if e == 0 {
		d = e
		goto a
	}
	if e&3 != 0 {
		d = e
		goto a
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bw = dF & 8
	if bw != 0 {
		d = e
		goto a
	}
	aI = bw
	aJ = bv
	a3 = ct
	a4 = cs
	goto z
A:
	m.StepsLeft = b - 1
	Fn10498(m, e)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dH = m.G1
	if dH == bx {
		k = e
		l = aI
		n = aJ
		p = a3
		q = a4
		o = bx
		goto b
	}
	goto B
D:
	H = by
	goto E
F:
	if H != 0 {
		I = u
		J = h
		K = H
		Q = F
		R = v
		goto c
	}
	if h&2 != 0 {
		I = u
		J = h
		K = H
		Q = F
		R = v
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	j = dL&31 - 4
	goto G
H:
	switch j {
	case 0:
		aT = u
		aU = h
		cA = F
		cB = v
		goto T
	default:
		I = u
		J = h
		K = j
		Q = F
		R = v
		goto c
	case 6:
	}
	bz = u + 12
	gj = *(*float64)(unsafe.Add(a, uint32(bz)))
	aK = bz
	L = gj
	goto I
J:
	dO = m.G1
	if dO == 2 {
		goto aF
	}
	ad = h
	a5 = float64(0)
aG:
	dU = m.G1
	if dU == 2 {
		goto aH
	}
	aL = 0
aI:
	d1 = m.G1
	bB = 0
	if base.B2i32(d1 == bB)|base.B2i32(aL == bB) != 0 {
		goto aJ
	}
	G = a5
aK:
	d3 = m.G1
	d4 = m.G1
	if d4 != 0 {
		goto aL
	}
	bC = base.F64_ne(base.F64_abs(G), math.Float64frombits(uint64(0x7ff0000000000000)))
aM:
	if bC != 0 {
		goto aN
	}
	bD = 1
aO:
	if bD != 0 {
		goto aP
	}
	cw = G
aQ:
	d8 = m.G1
	if d8 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ei = m.G1
	if ei == 1 {
		k = aK
		l = h
		n = j
		p = L
		q = v
		o = 2
		goto b
	}
	N = cy
	goto K
aF:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 12
	dS = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(bA)))
	gk = *(*float64)(unsafe.Add(a, uint32(bA)+4))
	ad = dT
	a5 = gk
	goto aG
j:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bF
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ad
	*(*float64)(unsafe.Add(a, uint32(bG)+4)) = cx
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	cy = float64(0)
	goto i
aH:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aL = d0
	goto aI
aJ:
	m.StepsLeft = b - 1
	gl = Fn4177(m, ad)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		cx = a5
		bF = 0
		goto j
	}
	G = gl
	goto aK
aL:
	bC = ad
	goto aM
aN:
	bD = d3
	goto aO
aP:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aL == 1) != 0 {
		goto aS
	}
aT:
	d7 = m.G1
	if d7 != 0 {
		goto aU
	}
	if base.F64_lt(G, float64(0)) != 0 {
		goto aV
	}
	cu = math.Float64frombits(uint64(0x7ff0000000000000))
aW:
	cv = cu
aX:
	cw = cv
	goto aQ
aS:
	m.StepsLeft = b - 1
	Fn4997(m, 25273197, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d6 = m.G1
	if d6 == bE {
		cx = G
		bF = bE
		goto j
	}
	goto aT
aU:
	cv = G
	goto aX
aV:
	cu = math.Float64frombits(uint64(0xfff0000000000000))
	goto aW
aR:
	cy = cw
	goto i
L:
	bH = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bH
	ek = *(*int32)(unsafe.Add(a, _consts[79]))
	ae = bH
	af = ek
	goto M
N:
	aM = 0
	em = m.G1
	if em == 2 {
		goto aY
	}
	aN = ae
	ag = af
	ah = 4
	ai = 20
	bI = aM
	bJ = aM
aZ:
	ex = m.G1
	if ex == 2 {
		goto a0
	}
	aO = aM
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
	aj = aN
	ak = bI
	aQ = bJ
a3:
	eJ = m.G1
	bL = 0
	if base.B2i32(eJ == bL)|base.B2i32(aO == bL) != 0 {
		goto a4
	}
	s = aj
a5:
	eM = m.G1
	eN = m.G1
	if eN != 0 {
		goto a6
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if s&3 != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al&31 != 26 {
		goto e
	}
	if al&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al & -131078
	bP = al
	bQ = bN
a7:
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bR = bP
	bS = bQ
	bT = base.B2i32(eP&64 == 0)
a8:
	if bT != 0 {
		goto a9
	}
	bU = 1
ba:
	if bU != 0 {
		goto bb
	}
bc:
	eS = m.G1
	if eS == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e2 = m.G1
	if e2 == 1 {
		k = ae
		l = af
		n = j
		p = L
		q = N
		o = 3
		goto b
	}
	f = b0
	goto O
aY:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 24
	eq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	es = *(*int32)(unsafe.Add(a, uint32(A)+8))
	et = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aN = er
	ag = ew
	ah = es
	ai = et
	bI = eu
	bJ = ev
	goto aZ
l:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = bZ
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aQ
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 24
	b0 = 0
	goto k
a0:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	aO = eD
	goto a1
a2:
	eF = m.G0
	aP = eF - 16
	m.G0 = aP
	bK = 12
	eG = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+bK)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH+328)))
	aj = eI
	ak = aP
	aQ = aP + bK
	goto a3
a4:
	bM = 1
	m.StepsLeft = b - 1
	eK = Fn5539(m, aj, ag, ah, bM, ai, aQ)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == bM {
		bW = aj
		bX = ah
		bY = ai
		bZ = 0
		goto l
	}
	s = eK
	goto a5
a6:
	bR = ah
	bS = ai
	bT = ag
	goto a8
e:
	am = int32(uint32(bN-12) >> 2)
	aR = 127
	eO = base.B2i32(uint32(am) < uint32(aR))
	if uint32(am) < uint32(aR) {
		goto be
	}
	bO = aR
bf:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = bO<<19 | 1610612736
	bP = eO
	bQ = am
	goto a7
be:
	bO = am
	goto bf
a9:
	bU = eM
	goto ba
bb:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(aO == 1) != 0 {
		goto bg
	}
bh:
	goto bc
bg:
	m.StepsLeft = b - 1
	Fn5540(m, s)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eR = m.G1
	if eR == bV {
		bW = s
		bX = bR
		bY = bS
		bZ = bV
		goto l
	}
	goto bh
bd:
	m.G0 = ak + 16
	b0 = s
	goto k
P:
	cz = base.F64_add(L, N)
	*(*float64)(unsafe.Add(a, uint32(f+12))) = cz
	if f == 0 {
		d = f
		goto a
	}
	if f&3 != 0 {
		d = f
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	b1 = e4 & 8
	if b1 != 0 {
		d = f
		goto a
	}
	aS = b1
	a6 = cz
	goto Q
R:
	m.StepsLeft = b - 1
	Fn10498(m, f)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		k = f
		l = aS
		n = j
		p = a6
		q = N
		o = 4
		goto b
	}
	goto S
U:
	b2 = 12
	gm = *(*float64)(unsafe.Add(a, uint32(aU+b2)))
	gn = *(*float64)(unsafe.Add(a, uint32(aT+b2)))
	b3 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b3
	e9 = *(*int32)(unsafe.Add(a, _consts[79]))
	an = b3
	ao = e9
	O = gm
	P = gn
	goto V
W:
	aV = 0
	fb = m.G1
	if fb == 2 {
		goto bi
	}
	aW = an
	ap = ao
	aq = 4
	ar = 20
	b4 = aV
	b5 = aV
bj:
	fm = m.G1
	if fm == 2 {
		goto bk
	}
	aX = aV
bl:
	ft = m.G1
	if ft == 0 {
		goto bm
	}
	as = aW
	at = b4
	aZ = b5
bn:
	fy = m.G1
	b7 = 0
	if base.B2i32(fy == b7)|base.B2i32(aX == b7) != 0 {
		goto bo
	}
	t = as
bp:
	fB = m.G1
	fC = m.G1
	if fC != 0 {
		goto bq
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if t&3 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if au&31 != 26 {
		goto f
	}
	if au&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au & -131078
	cb = au
	cc = b9
br:
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	cd = cb
	ce = cc
	cf = base.B2i32(fE&64 == 0)
bs:
	if cf != 0 {
		goto bt
	}
	cg = 1
bu:
	if cg != 0 {
		goto bv
	}
bw:
	fH = m.G1
	if fH == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fR = m.G1
	if fR == 1 {
		k = an
		l = ao
		n = j
		p = O
		q = P
		o = 5
		goto b
	}
	g = cm
	goto X
bi:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 24
	ff = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(C)))
	fh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aW = fg
	ap = fl
	aq = fh
	ar = fi
	b4 = fj
	b5 = fk
	goto bj
n:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = cl
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ci
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aZ
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 24
	cm = 0
	goto m
bk:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	aX = fs
	goto bl
bm:
	fu = m.G0
	aY = fu - 16
	m.G0 = aY
	b6 = 12
	fv = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+b6)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw+328)))
	as = fx
	at = aY
	aZ = aY + b6
	goto bn
bo:
	b8 = 1
	m.StepsLeft = b - 1
	fz = Fn5539(m, as, ap, aq, b8, ar, aZ)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == b8 {
		ci = as
		cj = aq
		ck = ar
		cl = 0
		goto n
	}
	t = fz
	goto bp
bq:
	cd = aq
	ce = ar
	cf = ap
	goto bs
f:
	av = int32(uint32(b9-12) >> 2)
	a0 = 127
	fD = base.B2i32(uint32(av) < uint32(a0))
	if uint32(av) < uint32(a0) {
		goto by
	}
	ca = a0
bz:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = ca<<19 | 1610612736
	cb = fD
	cc = av
	goto br
by:
	ca = av
	goto bz
bt:
	cg = fB
	goto bu
bv:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(aX == 1) != 0 {
		goto bA
	}
bB:
	goto bw
bA:
	m.StepsLeft = b - 1
	Fn5540(m, t)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fG = m.G1
	if fG == ch {
		ci = t
		cj = cd
		ck = ce
		cl = ch
		goto n
	}
	goto bB
bx:
	m.G0 = at + 16
	cm = t
	goto m
Y:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = base.F64_add(P, O)
	if g == 0 {
		d = g
		goto a
	}
	if g&3 != 0 {
		d = g
		goto a
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cn = fT & 8
	if cn != 0 {
		d = g
		goto a
	}
	a1 = cn
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn10498(m, g)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		k = g
		l = a1
		n = j
		p = O
		q = P
		o = 6
		goto b
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	aw = c + 12
	ax = c + 8
	goto ad
ae:
	co = 1
	m.StepsLeft = b - 1
	Fn7325(m, aw, ax, co)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == co {
		k = aw
		l = ax
		n = K
		p = Q
		q = R
		o = 7
		goto b
	}
	goto af
ag:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = f2
	goto ah
ai:
	cp = 1
	m.StepsLeft = b - 1
	f4 = Fn10772(m, ay, 43, cp, c)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == cp {
		k = ay
		l = ax
		n = K
		p = Q
		q = R
		o = 8
		goto b
	}
	cq = f4
	goto aj
ak:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
}
func Fn7335(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, cC, cD, cE, cF, cG, w, cH, cI, cJ, cK, S, x, a7, a8, cL int32
	var cM, cN, cO, cP, cQ, cR, i, cS, cT, a9, c, T, cU, ba, cV, U int32
	var V, cW, bb, aC, cX, cY, cZ, c0, c1, y, c2, c3, c4, c5, c6, c7 int32
	var aD, W, X, Y, bc, bd, c8, c9, da, db, dc, dd, de, aE, df, dg int32
	var aF, be, dh, di, dj, Z, aa, aG, dk, bf, bg, dl, dm, r, dn, do int32
	var bh, ab, ac, aH, dp, bi, bj, bk, dq, bl, bm, bn, bo, dr, bp, ds int32
	var dt, bq, br, bs, bt, du, dv, dw, dx, dy, dz, z, dA, dB, dC, bu int32
	var dD, e, dE, bv, dF, bw, aI, aJ, dG, bx, dH, dI, u, h, by, dJ int32
	var H, dK, dL, j, dM, bz, aK, dN, dO, dP, dQ, dR, dS, bA, dT, ad int32
	var dU, dV, dW, dX, dY, dZ, d0, aL, d1, bB, d2, d3, d4, bC, bD, d5 int32
	var bE, d6, d7, d8, bF, d9, ea, eb, ec, ed, ee, bG, ef, eg, eh, ei int32
	var ej, bH, ek, ae, af, el, aM, em, en, eo, ep, eq, A, er, es, et int32
	var eu, ev, ew, aN, ag, ah, ai, bI, bJ, ex, ey, ez, eA, eB, eC, eD int32
	var aO, eE, eF, aP, bK, eG, eH, eI, aj, ak, aQ, eJ, bL, bM, eK, eL int32
	var s, eM, eN, bN, al, am, aR, eO, bO, bP, bQ, eP, bR, bS, bT, bU int32
	var eQ, bV, eR, eS, bW, bX, bY, bZ, eT, eU, eV, eW, eX, eY, B, eZ int32
	var e0, e1, b0, e2, f, e3, e4, b1, aS, e5, e6, e7, aT, aU, e8, b2 int32
	var b3, e9, an, ao, fa, aV, fb, fc, fd, fe, ff, C, fg, fh, fi, fj int32
	var fk, fl, aW, ap, aq, ar, b4, b5, fm, fn, fo, fp, fq, fr, fs, aX int32
	var ft, fu, aY, b6, fv, fw, fx, as, at, aZ, fy, b7, b8, fz, fA, t int32
	var fB, fC, b9, au, av, a0, fD, ca, cb, cc, fE, cd, ce, cf, cg, fF int32
	var ch, fG, fH, ci, cj, ck, cl, fI, fJ, fK, fL, fM, fN, D, fO, fP int32
	var fQ, cm, fR, g, fS, fT, cn, a1, fU, fV, fW, I, J, K, fX, aw int32
	var ax, fY, co, fZ, f0, f1, f2, ay, f3, cp, f4, f5, cq, d, f6, k int32
	var l, n, o, f7, f8, f9, ga, gb, gc, E, gd, ge, gf int32
	var cr, gg, gh, a2, az, gi, aA, cs, ct, a3, a4, F, v, gj, L, gk float64
	var a5, gl, G, cu, cv, cw, cx, cy, N, cz, a6, cA, cB, gm, gn, O float64
	var P, Q, R, p, q float64
	aB = 0
	cr = float64(0)
	cC = m.G1
	if cC == 2 {
		goto o
	}
	S = l0
	x = l1
	a7 = aB
	a8 = aB
	a2 = cr
	az = cr
p:
	cL = m.G1
	if cL == 2 {
		goto q
	}
	i = aB
r:
	cS = m.G1
	if cS == 0 {
		goto s
	}
	c = a7
	T = a8
t:
	cU = m.G1
	if cU == 0 {
		goto u
	}
	U = S
	V = T
	aA = a2
v:
	cW = m.G1
	bb = 0
	if base.B2i32(cW == bb)|base.B2i32(i == bb) != 0 {
		goto w
	}
	e = U
x:
	dE = m.G1
	if dE == 0 {
		goto y
	}
	aI = x
	aJ = V
	a3 = aA
	a4 = az
z:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	dI = m.G1
	if dI == 0 {
		d = e
		goto a
	}
	u = e
	h = aI
	by = aJ
	F = a3
	v = a4
C:
	dJ = m.G1
	if dJ != 0 {
		goto D
	}
	H = base.B2i32(h == 0)
E:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	j = H
G:
	dM = m.G1
	if dM == 0 {
		goto H
	}
	aK = u
	L = F
I:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	N = v
K:
	ej = m.G1
	if ej == 0 {
		goto L
	}
	ae = aK
	af = h
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	f = ae
O:
	e3 = m.G1
	if e3 == 0 {
		goto P
	}
	aS = af
	a6 = L
Q:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
S:
	e7 = m.G1
	if e7 == 0 {
		d = f
		goto a
	}
	aT = f
	aU = aS
	cA = a6
	cB = N
T:
	e8 = m.G1
	if e8 == 0 {
		goto U
	}
	an = aT
	ao = aU
	O = cA
	P = cB
V:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
	g = an
X:
	fS = m.G1
	if fS == 0 {
		goto Y
	}
	a1 = ao
Z:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
ab:
	fW = m.G1
	if fW == 0 {
		d = g
		goto a
	}
	I = g
	J = a1
	K = j
	Q = O
	R = P
c:
	fX = m.G1
	if fX == 0 {
		goto ac
	}
	aw = I
	ax = J
ad:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(i == 7) != 0 {
		goto ae
	}
af:
	f0 = m.G1
	if f0 == 0 {
		goto ag
	}
	ay = aw
ah:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(i == 8) != 0 {
		goto ai
	}
	cq = ay
aj:
	d = cq
a:
	f6 = m.G1
	if f6 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 32
	cG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gg = *(*float64)(unsafe.Add(a, uint32(w)+16))
	gh = *(*float64)(unsafe.Add(a, uint32(w)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	S = cH
	x = cK
	a7 = cI
	a8 = cJ
	a2 = gg
	az = gh
	goto p
b:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = o
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = p
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = q
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 32
	m.StepsLeft = b
	return 0
q:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	i = cR
	goto r
s:
	cT = m.G0
	a9 = cT - 16
	m.G0 = a9
	c = a9
	T = base.B2i32(x&1 == 0)
	goto t
u:
	if T != 0 {
		u = S
		h = x
		by = T
		F = a2
		v = az
		goto C
	}
	gi = *(*float64)(unsafe.Add(a, uint32(S+12)))
	ba = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	cV = *(*int32)(unsafe.Add(a, _consts[79]))
	U = ba
	V = cV
	aA = gi
	goto v
w:
	aC = 0
	cX = m.G1
	if cX == 2 {
		goto al
	}
	aD = U
	W = V
	X = 4
	Y = 20
	bc = aC
	bd = aC
am:
	c8 = m.G1
	if c8 == 2 {
		goto an
	}
	aE = aC
ao:
	df = m.G1
	if df == 0 {
		goto ap
	}
	Z = aD
	aa = bc
	aG = bd
aq:
	dk = m.G1
	bf = 0
	if base.B2i32(dk == bf)|base.B2i32(aE == bf) != 0 {
		goto ar
	}
	r = Z
as:
	dn = m.G1
	do = m.G1
	if do != 0 {
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if r&3 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if ab&31 != 26 {
		goto d
	}
	if ab&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ab & -131078
	bj = ab
	bk = bh
au:
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bl = bj
	bm = bk
	bn = base.B2i32(dq&64 == 0)
av:
	if bn != 0 {
		goto aw
	}
	bo = 1
ax:
	if bo != 0 {
		goto ay
	}
az:
	dt = m.G1
	if dt == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dD = m.G1
	if dD == 1 {
		k = U
		l = x
		n = V
		p = aA
		q = az
		o = 0
		goto b
	}
	e = bu
	goto x
al:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 24
	c1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aD = c2
	W = c7
	X = c3
	Y = c4
	bc = c5
	bd = c6
	goto am
h:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bt
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aG
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 24
	bu = 0
	goto g
an:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aE = de
	goto ao
ap:
	dg = m.G0
	aF = dg - 16
	m.G0 = aF
	be = 12
	dh = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+be)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+328)))
	Z = dj
	aa = aF
	aG = aF + be
	goto aq
ar:
	bg = 1
	m.StepsLeft = b - 1
	dl = Fn5539(m, Z, W, X, bg, Y, aG)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == bg {
		bq = Z
		br = X
		bs = Y
		bt = 0
		goto h
	}
	r = dl
	goto as
at:
	bl = X
	bm = Y
	bn = W
	goto av
d:
	ac = int32(uint32(bh-12) >> 2)
	aH = 127
	dp = base.B2i32(uint32(ac) < uint32(aH))
	if uint32(ac) < uint32(aH) {
		goto aB
	}
	bi = aH
aC:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = bi<<19 | 1610612736
	bj = dp
	bk = ac
	goto au
aB:
	bi = ac
	goto aC
aw:
	bo = dn
	goto ax
ay:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(aE == 1) != 0 {
		goto aD
	}
aE:
	goto az
aD:
	m.StepsLeft = b - 1
	Fn5540(m, r)
	a = m.M
	b = m.StepsLeft
	bp = 1
	ds = m.G1
	if ds == bp {
		bq = r
		br = bl
		bs = bm
		bt = bp
		goto h
	}
	goto aE
aA:
	m.G0 = aa + 16
	bu = r
	goto g
y:
	bv = e + 12
	cs = base.F64_convert_i32_s(x >> 1)
	ct = base.F64_sub(aA, cs)
	*(*float64)(unsafe.Add(a, uint32(bv))) = ct
	if e == 0 {
		d = e
		goto a
	}
	if e&3 != 0 {
		d = e
		goto a
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bw = dF & 8
	if bw != 0 {
		d = e
		goto a
	}
	aI = bw
	aJ = bv
	a3 = ct
	a4 = cs
	goto z
A:
	m.StepsLeft = b - 1
	Fn10498(m, e)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dH = m.G1
	if dH == bx {
		k = e
		l = aI
		n = aJ
		p = a3
		q = a4
		o = bx
		goto b
	}
	goto B
D:
	H = by
	goto E
F:
	if H != 0 {
		I = u
		J = h
		K = H
		Q = F
		R = v
		goto c
	}
	if h&2 != 0 {
		I = u
		J = h
		K = H
		Q = F
		R = v
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	j = dL&31 - 4
	goto G
H:
	switch j {
	case 0:
		aT = u
		aU = h
		cA = F
		cB = v
		goto T
	default:
		I = u
		J = h
		K = j
		Q = F
		R = v
		goto c
	case 6:
	}
	bz = u + 12
	gj = *(*float64)(unsafe.Add(a, uint32(bz)))
	aK = bz
	L = gj
	goto I
J:
	dO = m.G1
	if dO == 2 {
		goto aF
	}
	ad = h
	a5 = float64(0)
aG:
	dU = m.G1
	if dU == 2 {
		goto aH
	}
	aL = 0
aI:
	d1 = m.G1
	bB = 0
	if base.B2i32(d1 == bB)|base.B2i32(aL == bB) != 0 {
		goto aJ
	}
	G = a5
aK:
	d3 = m.G1
	d4 = m.G1
	if d4 != 0 {
		goto aL
	}
	bC = base.F64_ne(base.F64_abs(G), math.Float64frombits(uint64(0x7ff0000000000000)))
aM:
	if bC != 0 {
		goto aN
	}
	bD = 1
aO:
	if bD != 0 {
		goto aP
	}
	cw = G
aQ:
	d8 = m.G1
	if d8 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ei = m.G1
	if ei == 1 {
		k = aK
		l = h
		n = j
		p = L
		q = v
		o = 2
		goto b
	}
	N = cy
	goto K
aF:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 12
	dS = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(bA)))
	gk = *(*float64)(unsafe.Add(a, uint32(bA)+4))
	ad = dT
	a5 = gk
	goto aG
j:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bF
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ad
	*(*float64)(unsafe.Add(a, uint32(bG)+4)) = cx
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	cy = float64(0)
	goto i
aH:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aL = d0
	goto aI
aJ:
	m.StepsLeft = b - 1
	gl = Fn4177(m, ad)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		cx = a5
		bF = 0
		goto j
	}
	G = gl
	goto aK
aL:
	bC = ad
	goto aM
aN:
	bD = d3
	goto aO
aP:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aL == 1) != 0 {
		goto aS
	}
aT:
	d7 = m.G1
	if d7 != 0 {
		goto aU
	}
	if base.F64_lt(G, float64(0)) != 0 {
		goto aV
	}
	cu = math.Float64frombits(uint64(0x7ff0000000000000))
aW:
	cv = cu
aX:
	cw = cv
	goto aQ
aS:
	m.StepsLeft = b - 1
	Fn4997(m, 25273197, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d6 = m.G1
	if d6 == bE {
		cx = G
		bF = bE
		goto j
	}
	goto aT
aU:
	cv = G
	goto aX
aV:
	cu = math.Float64frombits(uint64(0xfff0000000000000))
	goto aW
aR:
	cy = cw
	goto i
L:
	bH = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bH
	ek = *(*int32)(unsafe.Add(a, _consts[79]))
	ae = bH
	af = ek
	goto M
N:
	aM = 0
	em = m.G1
	if em == 2 {
		goto aY
	}
	aN = ae
	ag = af
	ah = 4
	ai = 20
	bI = aM
	bJ = aM
aZ:
	ex = m.G1
	if ex == 2 {
		goto a0
	}
	aO = aM
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
	aj = aN
	ak = bI
	aQ = bJ
a3:
	eJ = m.G1
	bL = 0
	if base.B2i32(eJ == bL)|base.B2i32(aO == bL) != 0 {
		goto a4
	}
	s = aj
a5:
	eM = m.G1
	eN = m.G1
	if eN != 0 {
		goto a6
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if s&3 != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al&31 != 26 {
		goto e
	}
	if al&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al & -131078
	bP = al
	bQ = bN
a7:
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bR = bP
	bS = bQ
	bT = base.B2i32(eP&64 == 0)
a8:
	if bT != 0 {
		goto a9
	}
	bU = 1
ba:
	if bU != 0 {
		goto bb
	}
bc:
	eS = m.G1
	if eS == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e2 = m.G1
	if e2 == 1 {
		k = ae
		l = af
		n = j
		p = L
		q = N
		o = 3
		goto b
	}
	f = b0
	goto O
aY:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 24
	eq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	es = *(*int32)(unsafe.Add(a, uint32(A)+8))
	et = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aN = er
	ag = ew
	ah = es
	ai = et
	bI = eu
	bJ = ev
	goto aZ
l:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = bZ
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aQ
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 24
	b0 = 0
	goto k
a0:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	aO = eD
	goto a1
a2:
	eF = m.G0
	aP = eF - 16
	m.G0 = aP
	bK = 12
	eG = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+bK)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH+328)))
	aj = eI
	ak = aP
	aQ = aP + bK
	goto a3
a4:
	bM = 1
	m.StepsLeft = b - 1
	eK = Fn5539(m, aj, ag, ah, bM, ai, aQ)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == bM {
		bW = aj
		bX = ah
		bY = ai
		bZ = 0
		goto l
	}
	s = eK
	goto a5
a6:
	bR = ah
	bS = ai
	bT = ag
	goto a8
e:
	am = int32(uint32(bN-12) >> 2)
	aR = 127
	eO = base.B2i32(uint32(am) < uint32(aR))
	if uint32(am) < uint32(aR) {
		goto be
	}
	bO = aR
bf:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = bO<<19 | 1610612736
	bP = eO
	bQ = am
	goto a7
be:
	bO = am
	goto bf
a9:
	bU = eM
	goto ba
bb:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(aO == 1) != 0 {
		goto bg
	}
bh:
	goto bc
bg:
	m.StepsLeft = b - 1
	Fn5540(m, s)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eR = m.G1
	if eR == bV {
		bW = s
		bX = bR
		bY = bS
		bZ = bV
		goto l
	}
	goto bh
bd:
	m.G0 = ak + 16
	b0 = s
	goto k
P:
	cz = base.F64_sub(L, N)
	*(*float64)(unsafe.Add(a, uint32(f+12))) = cz
	if f == 0 {
		d = f
		goto a
	}
	if f&3 != 0 {
		d = f
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	b1 = e4 & 8
	if b1 != 0 {
		d = f
		goto a
	}
	aS = b1
	a6 = cz
	goto Q
R:
	m.StepsLeft = b - 1
	Fn10498(m, f)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		k = f
		l = aS
		n = j
		p = a6
		q = N
		o = 4
		goto b
	}
	goto S
U:
	b2 = 12
	gm = *(*float64)(unsafe.Add(a, uint32(aU+b2)))
	gn = *(*float64)(unsafe.Add(a, uint32(aT+b2)))
	b3 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b3
	e9 = *(*int32)(unsafe.Add(a, _consts[79]))
	an = b3
	ao = e9
	O = gm
	P = gn
	goto V
W:
	aV = 0
	fb = m.G1
	if fb == 2 {
		goto bi
	}
	aW = an
	ap = ao
	aq = 4
	ar = 20
	b4 = aV
	b5 = aV
bj:
	fm = m.G1
	if fm == 2 {
		goto bk
	}
	aX = aV
bl:
	ft = m.G1
	if ft == 0 {
		goto bm
	}
	as = aW
	at = b4
	aZ = b5
bn:
	fy = m.G1
	b7 = 0
	if base.B2i32(fy == b7)|base.B2i32(aX == b7) != 0 {
		goto bo
	}
	t = as
bp:
	fB = m.G1
	fC = m.G1
	if fC != 0 {
		goto bq
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if t&3 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if au&31 != 26 {
		goto f
	}
	if au&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au & -131078
	cb = au
	cc = b9
br:
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	cd = cb
	ce = cc
	cf = base.B2i32(fE&64 == 0)
bs:
	if cf != 0 {
		goto bt
	}
	cg = 1
bu:
	if cg != 0 {
		goto bv
	}
bw:
	fH = m.G1
	if fH == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fR = m.G1
	if fR == 1 {
		k = an
		l = ao
		n = j
		p = O
		q = P
		o = 5
		goto b
	}
	g = cm
	goto X
bi:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 24
	ff = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(C)))
	fh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aW = fg
	ap = fl
	aq = fh
	ar = fi
	b4 = fj
	b5 = fk
	goto bj
n:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = cl
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ci
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aZ
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 24
	cm = 0
	goto m
bk:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	aX = fs
	goto bl
bm:
	fu = m.G0
	aY = fu - 16
	m.G0 = aY
	b6 = 12
	fv = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+b6)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw+328)))
	as = fx
	at = aY
	aZ = aY + b6
	goto bn
bo:
	b8 = 1
	m.StepsLeft = b - 1
	fz = Fn5539(m, as, ap, aq, b8, ar, aZ)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == b8 {
		ci = as
		cj = aq
		ck = ar
		cl = 0
		goto n
	}
	t = fz
	goto bp
bq:
	cd = aq
	ce = ar
	cf = ap
	goto bs
f:
	av = int32(uint32(b9-12) >> 2)
	a0 = 127
	fD = base.B2i32(uint32(av) < uint32(a0))
	if uint32(av) < uint32(a0) {
		goto by
	}
	ca = a0
bz:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = ca<<19 | 1610612736
	cb = fD
	cc = av
	goto br
by:
	ca = av
	goto bz
bt:
	cg = fB
	goto bu
bv:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(aX == 1) != 0 {
		goto bA
	}
bB:
	goto bw
bA:
	m.StepsLeft = b - 1
	Fn5540(m, t)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fG = m.G1
	if fG == ch {
		ci = t
		cj = cd
		ck = ce
		cl = ch
		goto n
	}
	goto bB
bx:
	m.G0 = at + 16
	cm = t
	goto m
Y:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = base.F64_sub(P, O)
	if g == 0 {
		d = g
		goto a
	}
	if g&3 != 0 {
		d = g
		goto a
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cn = fT & 8
	if cn != 0 {
		d = g
		goto a
	}
	a1 = cn
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn10498(m, g)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		k = g
		l = a1
		n = j
		p = O
		q = P
		o = 6
		goto b
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	aw = c + 12
	ax = c + 8
	goto ad
ae:
	co = 1
	m.StepsLeft = b - 1
	Fn7325(m, aw, ax, co)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == co {
		k = aw
		l = ax
		n = K
		p = Q
		q = R
		o = 7
		goto b
	}
	goto af
ag:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = f2
	goto ah
ai:
	cp = 1
	m.StepsLeft = b - 1
	f4 = Fn10772(m, ay, 45, cp, c)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == cp {
		k = ay
		l = ax
		n = K
		p = Q
		q = R
		o = 8
		goto b
	}
	cq = f4
	goto aj
ak:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
}
func Fn7336(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, cC, cD, cE, cF, cG, w, cH, cI, cJ, cK, S, x, a7, a8, cL int32
	var cM, cN, cO, cP, cQ, cR, i, cS, cT, a9, c, T, cU, ba, cV, U int32
	var V, cW, bb, aC, cX, cY, cZ, c0, c1, y, c2, c3, c4, c5, c6, c7 int32
	var aD, W, X, Y, bc, bd, c8, c9, da, db, dc, dd, de, aE, df, dg int32
	var aF, be, dh, di, dj, Z, aa, aG, dk, bf, bg, dl, dm, r, dn, do int32
	var bh, ab, ac, aH, dp, bi, bj, bk, dq, bl, bm, bn, bo, dr, bp, ds int32
	var dt, bq, br, bs, bt, du, dv, dw, dx, dy, dz, z, dA, dB, dC, bu int32
	var dD, e, dE, bv, dF, bw, aI, aJ, dG, bx, dH, dI, u, h, by, dJ int32
	var H, dK, dL, j, dM, bz, aK, dN, dO, dP, dQ, dR, dS, bA, dT, ad int32
	var dU, dV, dW, dX, dY, dZ, d0, aL, d1, bB, d2, d3, d4, bC, bD, d5 int32
	var bE, d6, d7, d8, bF, d9, ea, eb, ec, ed, ee, bG, ef, eg, eh, ei int32
	var ej, bH, ek, ae, af, el, aM, em, en, eo, ep, eq, A, er, es, et int32
	var eu, ev, ew, aN, ag, ah, ai, bI, bJ, ex, ey, ez, eA, eB, eC, eD int32
	var aO, eE, eF, aP, bK, eG, eH, eI, aj, ak, aQ, eJ, bL, bM, eK, eL int32
	var s, eM, eN, bN, al, am, aR, eO, bO, bP, bQ, eP, bR, bS, bT, bU int32
	var eQ, bV, eR, eS, bW, bX, bY, bZ, eT, eU, eV, eW, eX, eY, B, eZ int32
	var e0, e1, b0, e2, f, e3, e4, b1, aS, e5, e6, e7, aT, aU, e8, b2 int32
	var b3, e9, an, ao, fa, aV, fb, fc, fd, fe, ff, C, fg, fh, fi, fj int32
	var fk, fl, aW, ap, aq, ar, b4, b5, fm, fn, fo, fp, fq, fr, fs, aX int32
	var ft, fu, aY, b6, fv, fw, fx, as, at, aZ, fy, b7, b8, fz, fA, t int32
	var fB, fC, b9, au, av, a0, fD, ca, cb, cc, fE, cd, ce, cf, cg, fF int32
	var ch, fG, fH, ci, cj, ck, cl, fI, fJ, fK, fL, fM, fN, D, fO, fP int32
	var fQ, cm, fR, g, fS, fT, cn, a1, fU, fV, fW, I, J, K, fX, aw int32
	var ax, fY, co, fZ, f0, f1, f2, ay, f3, cp, f4, f5, cq, d, f6, k int32
	var l, n, o, f7, f8, f9, ga, gb, gc, E, gd, ge, gf int32
	var cr, gg, gh, a2, az, gi, aA, cs, ct, a3, a4, F, v, gj, L, gk float64
	var a5, gl, G, cu, cv, cw, cx, cy, N, cz, a6, cA, cB, gm, gn, O float64
	var P, Q, R, p, q float64
	aB = 0
	cr = float64(0)
	cC = m.G1
	if cC == 2 {
		goto o
	}
	S = l0
	x = l1
	a7 = aB
	a8 = aB
	a2 = cr
	az = cr
p:
	cL = m.G1
	if cL == 2 {
		goto q
	}
	i = aB
r:
	cS = m.G1
	if cS == 0 {
		goto s
	}
	c = a7
	T = a8
t:
	cU = m.G1
	if cU == 0 {
		goto u
	}
	U = S
	V = T
	aA = a2
v:
	cW = m.G1
	bb = 0
	if base.B2i32(cW == bb)|base.B2i32(i == bb) != 0 {
		goto w
	}
	e = U
x:
	dE = m.G1
	if dE == 0 {
		goto y
	}
	aI = x
	aJ = V
	a3 = aA
	a4 = az
z:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	dI = m.G1
	if dI == 0 {
		d = e
		goto a
	}
	u = e
	h = aI
	by = aJ
	F = a3
	v = a4
C:
	dJ = m.G1
	if dJ != 0 {
		goto D
	}
	H = base.B2i32(h == 0)
E:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	j = H
G:
	dM = m.G1
	if dM == 0 {
		goto H
	}
	aK = u
	L = F
I:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	N = v
K:
	ej = m.G1
	if ej == 0 {
		goto L
	}
	ae = aK
	af = h
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	f = ae
O:
	e3 = m.G1
	if e3 == 0 {
		goto P
	}
	aS = af
	a6 = L
Q:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
S:
	e7 = m.G1
	if e7 == 0 {
		d = f
		goto a
	}
	aT = f
	aU = aS
	cA = a6
	cB = N
T:
	e8 = m.G1
	if e8 == 0 {
		goto U
	}
	an = aT
	ao = aU
	O = cA
	P = cB
V:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
	g = an
X:
	fS = m.G1
	if fS == 0 {
		goto Y
	}
	a1 = ao
Z:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
ab:
	fW = m.G1
	if fW == 0 {
		d = g
		goto a
	}
	I = g
	J = a1
	K = j
	Q = O
	R = P
c:
	fX = m.G1
	if fX == 0 {
		goto ac
	}
	aw = I
	ax = J
ad:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(i == 7) != 0 {
		goto ae
	}
af:
	f0 = m.G1
	if f0 == 0 {
		goto ag
	}
	ay = aw
ah:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(i == 8) != 0 {
		goto ai
	}
	cq = ay
aj:
	d = cq
a:
	f6 = m.G1
	if f6 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 32
	cG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gg = *(*float64)(unsafe.Add(a, uint32(w)+16))
	gh = *(*float64)(unsafe.Add(a, uint32(w)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	S = cH
	x = cK
	a7 = cI
	a8 = cJ
	a2 = gg
	az = gh
	goto p
b:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = o
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = p
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = q
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 32
	m.StepsLeft = b
	return 0
q:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	i = cR
	goto r
s:
	cT = m.G0
	a9 = cT - 16
	m.G0 = a9
	c = a9
	T = base.B2i32(x&1 == 0)
	goto t
u:
	if T != 0 {
		u = S
		h = x
		by = T
		F = a2
		v = az
		goto C
	}
	gi = *(*float64)(unsafe.Add(a, uint32(S+12)))
	ba = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	cV = *(*int32)(unsafe.Add(a, _consts[79]))
	U = ba
	V = cV
	aA = gi
	goto v
w:
	aC = 0
	cX = m.G1
	if cX == 2 {
		goto al
	}
	aD = U
	W = V
	X = 4
	Y = 20
	bc = aC
	bd = aC
am:
	c8 = m.G1
	if c8 == 2 {
		goto an
	}
	aE = aC
ao:
	df = m.G1
	if df == 0 {
		goto ap
	}
	Z = aD
	aa = bc
	aG = bd
aq:
	dk = m.G1
	bf = 0
	if base.B2i32(dk == bf)|base.B2i32(aE == bf) != 0 {
		goto ar
	}
	r = Z
as:
	dn = m.G1
	do = m.G1
	if do != 0 {
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if r&3 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if ab&31 != 26 {
		goto d
	}
	if ab&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ab & -131078
	bj = ab
	bk = bh
au:
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bl = bj
	bm = bk
	bn = base.B2i32(dq&64 == 0)
av:
	if bn != 0 {
		goto aw
	}
	bo = 1
ax:
	if bo != 0 {
		goto ay
	}
az:
	dt = m.G1
	if dt == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dD = m.G1
	if dD == 1 {
		k = U
		l = x
		n = V
		p = aA
		q = az
		o = 0
		goto b
	}
	e = bu
	goto x
al:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 24
	c1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aD = c2
	W = c7
	X = c3
	Y = c4
	bc = c5
	bd = c6
	goto am
h:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bt
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aG
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 24
	bu = 0
	goto g
an:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aE = de
	goto ao
ap:
	dg = m.G0
	aF = dg - 16
	m.G0 = aF
	be = 12
	dh = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+be)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+328)))
	Z = dj
	aa = aF
	aG = aF + be
	goto aq
ar:
	bg = 1
	m.StepsLeft = b - 1
	dl = Fn5539(m, Z, W, X, bg, Y, aG)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == bg {
		bq = Z
		br = X
		bs = Y
		bt = 0
		goto h
	}
	r = dl
	goto as
at:
	bl = X
	bm = Y
	bn = W
	goto av
d:
	ac = int32(uint32(bh-12) >> 2)
	aH = 127
	dp = base.B2i32(uint32(ac) < uint32(aH))
	if uint32(ac) < uint32(aH) {
		goto aB
	}
	bi = aH
aC:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = bi<<19 | 1610612736
	bj = dp
	bk = ac
	goto au
aB:
	bi = ac
	goto aC
aw:
	bo = dn
	goto ax
ay:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(aE == 1) != 0 {
		goto aD
	}
aE:
	goto az
aD:
	m.StepsLeft = b - 1
	Fn5540(m, r)
	a = m.M
	b = m.StepsLeft
	bp = 1
	ds = m.G1
	if ds == bp {
		bq = r
		br = bl
		bs = bm
		bt = bp
		goto h
	}
	goto aE
aA:
	m.G0 = aa + 16
	bu = r
	goto g
y:
	bv = e + 12
	cs = base.F64_convert_i32_s(x >> 1)
	ct = base.F64_mul(aA, cs)
	*(*float64)(unsafe.Add(a, uint32(bv))) = ct
	if e == 0 {
		d = e
		goto a
	}
	if e&3 != 0 {
		d = e
		goto a
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bw = dF & 8
	if bw != 0 {
		d = e
		goto a
	}
	aI = bw
	aJ = bv
	a3 = ct
	a4 = cs
	goto z
A:
	m.StepsLeft = b - 1
	Fn10498(m, e)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dH = m.G1
	if dH == bx {
		k = e
		l = aI
		n = aJ
		p = a3
		q = a4
		o = bx
		goto b
	}
	goto B
D:
	H = by
	goto E
F:
	if H != 0 {
		I = u
		J = h
		K = H
		Q = F
		R = v
		goto c
	}
	if h&2 != 0 {
		I = u
		J = h
		K = H
		Q = F
		R = v
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	j = dL&31 - 4
	goto G
H:
	switch j {
	case 0:
		aT = u
		aU = h
		cA = F
		cB = v
		goto T
	default:
		I = u
		J = h
		K = j
		Q = F
		R = v
		goto c
	case 6:
	}
	bz = u + 12
	gj = *(*float64)(unsafe.Add(a, uint32(bz)))
	aK = bz
	L = gj
	goto I
J:
	dO = m.G1
	if dO == 2 {
		goto aF
	}
	ad = h
	a5 = float64(0)
aG:
	dU = m.G1
	if dU == 2 {
		goto aH
	}
	aL = 0
aI:
	d1 = m.G1
	bB = 0
	if base.B2i32(d1 == bB)|base.B2i32(aL == bB) != 0 {
		goto aJ
	}
	G = a5
aK:
	d3 = m.G1
	d4 = m.G1
	if d4 != 0 {
		goto aL
	}
	bC = base.F64_ne(base.F64_abs(G), math.Float64frombits(uint64(0x7ff0000000000000)))
aM:
	if bC != 0 {
		goto aN
	}
	bD = 1
aO:
	if bD != 0 {
		goto aP
	}
	cw = G
aQ:
	d8 = m.G1
	if d8 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ei = m.G1
	if ei == 1 {
		k = aK
		l = h
		n = j
		p = L
		q = v
		o = 2
		goto b
	}
	N = cy
	goto K
aF:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 12
	dS = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(bA)))
	gk = *(*float64)(unsafe.Add(a, uint32(bA)+4))
	ad = dT
	a5 = gk
	goto aG
j:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bF
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ad
	*(*float64)(unsafe.Add(a, uint32(bG)+4)) = cx
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	cy = float64(0)
	goto i
aH:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aL = d0
	goto aI
aJ:
	m.StepsLeft = b - 1
	gl = Fn4177(m, ad)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		cx = a5
		bF = 0
		goto j
	}
	G = gl
	goto aK
aL:
	bC = ad
	goto aM
aN:
	bD = d3
	goto aO
aP:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aL == 1) != 0 {
		goto aS
	}
aT:
	d7 = m.G1
	if d7 != 0 {
		goto aU
	}
	if base.F64_lt(G, float64(0)) != 0 {
		goto aV
	}
	cu = math.Float64frombits(uint64(0x7ff0000000000000))
aW:
	cv = cu
aX:
	cw = cv
	goto aQ
aS:
	m.StepsLeft = b - 1
	Fn4997(m, 25273197, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d6 = m.G1
	if d6 == bE {
		cx = G
		bF = bE
		goto j
	}
	goto aT
aU:
	cv = G
	goto aX
aV:
	cu = math.Float64frombits(uint64(0xfff0000000000000))
	goto aW
aR:
	cy = cw
	goto i
L:
	bH = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bH
	ek = *(*int32)(unsafe.Add(a, _consts[79]))
	ae = bH
	af = ek
	goto M
N:
	aM = 0
	em = m.G1
	if em == 2 {
		goto aY
	}
	aN = ae
	ag = af
	ah = 4
	ai = 20
	bI = aM
	bJ = aM
aZ:
	ex = m.G1
	if ex == 2 {
		goto a0
	}
	aO = aM
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
	aj = aN
	ak = bI
	aQ = bJ
a3:
	eJ = m.G1
	bL = 0
	if base.B2i32(eJ == bL)|base.B2i32(aO == bL) != 0 {
		goto a4
	}
	s = aj
a5:
	eM = m.G1
	eN = m.G1
	if eN != 0 {
		goto a6
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if s&3 != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al&31 != 26 {
		goto e
	}
	if al&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al & -131078
	bP = al
	bQ = bN
a7:
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bR = bP
	bS = bQ
	bT = base.B2i32(eP&64 == 0)
a8:
	if bT != 0 {
		goto a9
	}
	bU = 1
ba:
	if bU != 0 {
		goto bb
	}
bc:
	eS = m.G1
	if eS == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e2 = m.G1
	if e2 == 1 {
		k = ae
		l = af
		n = j
		p = L
		q = N
		o = 3
		goto b
	}
	f = b0
	goto O
aY:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 24
	eq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	es = *(*int32)(unsafe.Add(a, uint32(A)+8))
	et = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aN = er
	ag = ew
	ah = es
	ai = et
	bI = eu
	bJ = ev
	goto aZ
l:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = bZ
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aQ
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 24
	b0 = 0
	goto k
a0:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	aO = eD
	goto a1
a2:
	eF = m.G0
	aP = eF - 16
	m.G0 = aP
	bK = 12
	eG = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+bK)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH+328)))
	aj = eI
	ak = aP
	aQ = aP + bK
	goto a3
a4:
	bM = 1
	m.StepsLeft = b - 1
	eK = Fn5539(m, aj, ag, ah, bM, ai, aQ)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == bM {
		bW = aj
		bX = ah
		bY = ai
		bZ = 0
		goto l
	}
	s = eK
	goto a5
a6:
	bR = ah
	bS = ai
	bT = ag
	goto a8
e:
	am = int32(uint32(bN-12) >> 2)
	aR = 127
	eO = base.B2i32(uint32(am) < uint32(aR))
	if uint32(am) < uint32(aR) {
		goto be
	}
	bO = aR
bf:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = bO<<19 | 1610612736
	bP = eO
	bQ = am
	goto a7
be:
	bO = am
	goto bf
a9:
	bU = eM
	goto ba
bb:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(aO == 1) != 0 {
		goto bg
	}
bh:
	goto bc
bg:
	m.StepsLeft = b - 1
	Fn5540(m, s)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eR = m.G1
	if eR == bV {
		bW = s
		bX = bR
		bY = bS
		bZ = bV
		goto l
	}
	goto bh
bd:
	m.G0 = ak + 16
	b0 = s
	goto k
P:
	cz = base.F64_mul(L, N)
	*(*float64)(unsafe.Add(a, uint32(f+12))) = cz
	if f == 0 {
		d = f
		goto a
	}
	if f&3 != 0 {
		d = f
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	b1 = e4 & 8
	if b1 != 0 {
		d = f
		goto a
	}
	aS = b1
	a6 = cz
	goto Q
R:
	m.StepsLeft = b - 1
	Fn10498(m, f)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		k = f
		l = aS
		n = j
		p = a6
		q = N
		o = 4
		goto b
	}
	goto S
U:
	b2 = 12
	gm = *(*float64)(unsafe.Add(a, uint32(aU+b2)))
	gn = *(*float64)(unsafe.Add(a, uint32(aT+b2)))
	b3 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b3
	e9 = *(*int32)(unsafe.Add(a, _consts[79]))
	an = b3
	ao = e9
	O = gm
	P = gn
	goto V
W:
	aV = 0
	fb = m.G1
	if fb == 2 {
		goto bi
	}
	aW = an
	ap = ao
	aq = 4
	ar = 20
	b4 = aV
	b5 = aV
bj:
	fm = m.G1
	if fm == 2 {
		goto bk
	}
	aX = aV
bl:
	ft = m.G1
	if ft == 0 {
		goto bm
	}
	as = aW
	at = b4
	aZ = b5
bn:
	fy = m.G1
	b7 = 0
	if base.B2i32(fy == b7)|base.B2i32(aX == b7) != 0 {
		goto bo
	}
	t = as
bp:
	fB = m.G1
	fC = m.G1
	if fC != 0 {
		goto bq
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if t&3 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if au&31 != 26 {
		goto f
	}
	if au&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au & -131078
	cb = au
	cc = b9
br:
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	cd = cb
	ce = cc
	cf = base.B2i32(fE&64 == 0)
bs:
	if cf != 0 {
		goto bt
	}
	cg = 1
bu:
	if cg != 0 {
		goto bv
	}
bw:
	fH = m.G1
	if fH == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fR = m.G1
	if fR == 1 {
		k = an
		l = ao
		n = j
		p = O
		q = P
		o = 5
		goto b
	}
	g = cm
	goto X
bi:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 24
	ff = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(C)))
	fh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aW = fg
	ap = fl
	aq = fh
	ar = fi
	b4 = fj
	b5 = fk
	goto bj
n:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = cl
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ci
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aZ
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 24
	cm = 0
	goto m
bk:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	aX = fs
	goto bl
bm:
	fu = m.G0
	aY = fu - 16
	m.G0 = aY
	b6 = 12
	fv = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+b6)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw+328)))
	as = fx
	at = aY
	aZ = aY + b6
	goto bn
bo:
	b8 = 1
	m.StepsLeft = b - 1
	fz = Fn5539(m, as, ap, aq, b8, ar, aZ)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == b8 {
		ci = as
		cj = aq
		ck = ar
		cl = 0
		goto n
	}
	t = fz
	goto bp
bq:
	cd = aq
	ce = ar
	cf = ap
	goto bs
f:
	av = int32(uint32(b9-12) >> 2)
	a0 = 127
	fD = base.B2i32(uint32(av) < uint32(a0))
	if uint32(av) < uint32(a0) {
		goto by
	}
	ca = a0
bz:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = ca<<19 | 1610612736
	cb = fD
	cc = av
	goto br
by:
	ca = av
	goto bz
bt:
	cg = fB
	goto bu
bv:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(aX == 1) != 0 {
		goto bA
	}
bB:
	goto bw
bA:
	m.StepsLeft = b - 1
	Fn5540(m, t)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fG = m.G1
	if fG == ch {
		ci = t
		cj = cd
		ck = ce
		cl = ch
		goto n
	}
	goto bB
bx:
	m.G0 = at + 16
	cm = t
	goto m
Y:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = base.F64_mul(P, O)
	if g == 0 {
		d = g
		goto a
	}
	if g&3 != 0 {
		d = g
		goto a
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cn = fT & 8
	if cn != 0 {
		d = g
		goto a
	}
	a1 = cn
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn10498(m, g)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		k = g
		l = a1
		n = j
		p = O
		q = P
		o = 6
		goto b
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	aw = c + 12
	ax = c + 8
	goto ad
ae:
	co = 1
	m.StepsLeft = b - 1
	Fn7325(m, aw, ax, co)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == co {
		k = aw
		l = ax
		n = K
		p = Q
		q = R
		o = 7
		goto b
	}
	goto af
ag:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = f2
	goto ah
ai:
	cp = 1
	m.StepsLeft = b - 1
	f4 = Fn10772(m, ay, 42, cp, c)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == cp {
		k = ay
		l = ax
		n = K
		p = Q
		q = R
		o = 8
		goto b
	}
	cq = f4
	goto aj
ak:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
}
func Fn7361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, cy, cz, cA, cB, cC, E, cD, cE, cF, cG, cH, d, u, bu, bv int32
	var bw, cI, cJ, cK, cL, cM, cN, cO, f, cP, bx, aT, t, F, cQ, ac int32
	var cR, by, bz, bA, aU, cS, bB, cT, cU, aV, cV, G, cW, bC, cX, bD int32
	var cY, A, cZ, c0, c1, c2, bE, H, c3, I, c4, ad, c5, c6, c7, v int32
	var c8, ae, c9, da, bF, aW, bG, bH, bI, db, aX, bJ, dc, af, bK, bL int32
	var bM, ag, aY, aZ, a0, dd, a1, de, df, dg, dh, di, a2, dj, dk, dl int32
	var J, bN, bO, dm, dn, do, dp, dq, dr, ds, bP, dt, bQ, du, ah, ai int32
	var dv, bR, a3, dw, dx, w, dy, a4, bS, dz, bT, bU, dA, dB, dC, dD int32
	var dE, dF, a5, dG, dH, dI, bV, dJ, a6, dK, c, e, a7, K, dL, dM int32
	var bW, bX, bY, bZ, a8, a9, ba, L, dN, dO, dP, j, dQ, b0, bb, bc int32
	var b1, aj, dR, bd, dS, dT, dU, dV, dW, ak, dX, dY, dZ, d0, B, x int32
	var b2, b3, d1, d2, d3, d4, d5, d6, d7, N, d8, d9, b4, g, al, ea int32
	var b5, eb, b6, ec, ed, be, ee, k, ef, O, eg, eh, ei, ej, b7, ek int32
	var bf, el, P, em, am, an, en, b8, eo, ep, eq, er, ao, es, b9, et int32
	var eu, ca, bg, ev, ap, aq, ar, as, ew, ex, ey, ez, eA, eB, at, eC int32
	var eD, eE, cb, eF, au, eG, bh, eH, eI, eJ, eK, eL, av, eM, eN, eO int32
	var eP, C, y, cc, cd, eQ, eR, eS, eT, eU, eV, eW, Q, eX, eY, ce int32
	var h, aw, eZ, cf, e0, cg, e1, e2, bi, e3, l, e4, R, e5, e6, e7 int32
	var e8, ch, e9, bj, fa, S, fb, ax, ay, fc, ci, fd, fe, ff, fg, az int32
	var fh, cj, fi, fj, ck, bk, fk, aA, aB, aC, aD, fl, fm, fn, fo, fp int32
	var fq, aE, fr, fs, ft, cl, fu, cm, bl, bm, bn, aF, fv, aG, T, U int32
	var V, fw, fx, aH, fy, fz, fA, W, bo, aI, bp, fB, bq, fC, fD, fE int32
	var fF, fG, aJ, fH, fI, fJ, fK, D, z, cn, co, fL, fM, fN, fO, fP int32
	var fQ, fR, X, fS, fT, cp, i, aK, fU, cq, fV, cr, fW, fX, br, fY int32
	var n, fZ, Y, f0, f1, f2, f3, cs, f4, bs, f5, Z, f6, aL, aM, f7 int32
	var ct, f8, f9, ga, gb, aN, gc, cu, gd, ge, cv, bt, gf, aO, aP, aQ int32
	var aR, gg, gh, gi, gj, gk, gl, aS, gm, gn, gp, cw, gq, cx, gr, o int32
	var p, q, r, s, gs, gt, gu, gv, gw, gx, aa, gy, gz, gA int32
	ab = 0
	cy = m.G1
	if cy == 2 {
		goto v
	}
	d = l0
	u = l1
	bu = ab
	bv = ab
	bw = ab
w:
	cI = m.G1
	if cI == 2 {
		goto x
	}
	f = ab
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	aT = bu
	t = bv
	F = bw
A:
	cQ = m.G1
	if cQ == 0 {
		goto B
	}
	ac = aT
C:
	cR = m.G1
	if cR == 0 {
		goto D
	}
	aU = ac
E:
	cS = m.G1
	bB = 0
	if base.B2i32(cS == bB)|base.B2i32(f == bB) != 0 {
		goto F
	}
	aV = aU
G:
	cV = m.G1
	if cV == 0 {
		H = aV
		goto e
	}
	G = aV
f:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
	A = G
I:
	cZ = m.G1
	if base.B2i32(cZ == 0)&(A&1) != 0 {
		goto J
	}
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	bE = A
L:
	H = bE
e:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	I = H
N:
	c4 = m.G1
	if c4 == 0 {
		goto O
	}
	ad = u
P:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
	v = ad
R:
	c8 = m.G1
	if c8 != 0 {
		goto S
	}
	ae = base.B2i32(F == 0)
T:
	c9 = m.G1
	if c9 == 0 {
		goto U
	}
	ag = d
	aY = v
	aZ = ae
	a0 = t
V:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
	a6 = ag
X:
	dK = m.G1
	if dK == 0 {
		goto Y
	}
	c = a6
	e = aY
	a7 = aZ
	K = a0
k:
	dL = m.G1
	if dL == 0 {
		goto Z
	}
	ba = a7
	L = K
aa:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	j = ba
ac:
	dQ = m.G1
	if dQ == 0 {
		goto ad
	}
	aj = L
ae:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	au = e
ag:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
	cm = aj
ai:
	bl = c
	bm = au
	bn = j
	aF = cm
l:
	fv = m.G1
	if fv == 0 {
		goto aj
	}
	aG = bl
	T = bm
	U = bn
	V = aF
g:
	fw = m.G1
	if fw == 0 {
		goto ak
	}
	aH = aG
al:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(f == 8) != 0 {
		goto am
	}
an:
	fA = m.G1
	if fA == 0 {
		goto ao
	}
	W = aH
	bo = T
	aI = U
	bp = V
m:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(f == 9) != 0 {
		goto ap
	}
	cx = W
aq:
	gr = m.G1
	if gr == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 20
	cC = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	cE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = cD
	u = cH
	bu = cE
	bv = cF
	bw = cG
	goto w
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = s
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = o
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = F
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 20
	m.StepsLeft = b
	return 0
x:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	f = cO
	goto y
z:
	bx = 1
	aT = 4
	t = bx
	F = d & bx
	goto A
B:
	if F != 0 {
		H = aT
		goto e
	}
	ac = base.B2i32(d == 0)
	goto C
D:
	if ac != 0 {
		G = ac
		goto f
	}
	by = d & 2
	if by != 0 {
		G = by
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = base.B2i32(bz&31 != 10)
	if bz&31 != 10 {
		G = bA
		goto f
	}
	aU = bA
	goto E
F:
	m.StepsLeft = b - 1
	cT = Fn4225(m, d)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		o = d
		p = u
		q = aU
		r = t
		s = 0
		goto a
	}
	aV = cT
	goto G
H:
	bC = 0
	m.StepsLeft = b - 1
	cX = Fn10772(m, d, 3121, bC, bC)
	a = m.M
	b = m.StepsLeft
	bD = 1
	cY = m.G1
	if cY == bD {
		o = d
		p = u
		q = G
		r = t
		s = bD
		goto a
	}
	A = cX
	goto I
J:
	H = A >> 1
	goto e
K:
	m.StepsLeft = b - 1
	c1 = Fn7346(m, A)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		o = d
		p = u
		q = A
		r = t
		s = 2
		goto a
	}
	bE = c1
	goto L
M:
	I = base.F64_lt(base.F64_convert_i32_s(H), base.F64_add(base.F64_mul(base.F64_convert_i32_s(u), float64(-0.415241)), float64(-0.125)))
	goto N
O:
	if I != 0 {
		bl = d
		bm = u
		bn = I
		aF = t
		goto l
	}
	ad = 0 - u
	goto P
Q:
	m.StepsLeft = b - 1
	c6 = Fn7354(m, 10, ad)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		o = d
		p = ad
		q = I
		r = t
		s = 3
		goto a
	}
	v = c6
	goto R
S:
	ae = I
	goto T
U:
	if ae != 0 {
		c = d
		e = v
		a7 = ae
		K = t
		goto k
	}
	da = base.B2i32(v&1 == 0)
	if v&1 == 0 {
		c = d
		e = v
		a7 = da
		K = t
		goto k
	}
	bF = 1
	aW = d >> (uint(bF) % 32)
	bG = d >> 31
	bH = aW ^ bG
	bI = bH - bG
	db = base.I32_rem_s(bI, v>>(uint(bF)%32))
	aX = 0
	bJ = bI - db
	dc = base.B2i32(aW < aX)
	if aW < aX {
		goto as
	}
	af = bJ
at:
	bK = 0
	bL = base.B2i32(af+1073741824 < bK)
	if bL == bK {
		goto au
	}
	ag = af
	aY = bL
	aZ = dc
	a0 = bH
	goto V
as:
	af = aX - bJ
	goto at
au:
	bM = 1
	m.StepsLeft = b
	return af<<(uint(bM)%32) | bM
W:
	a1 = 0
	de = m.G1
	if de == 2 {
		goto av
	}
	J = ag
	bN = a1
	bO = a1
aw:
	dm = m.G1
	if dm == 2 {
		goto ax
	}
	bP = a1
ay:
	dt = m.G1
	if dt == 0 {
		goto az
	}
	ah = bN
	ai = bO
aA:
	dv = m.G1
	bR = 0
	if base.B2i32(dv == bR)|base.B2i32(bP == bR) != 0 {
		goto aB
	}
	w = ah
aC:
	dy = m.G1
	if dy == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dJ = m.G1
	if dJ == 1 {
		o = ag
		p = aY
		q = aZ
		r = a0
		s = 4
		goto a
	}
	a6 = bV
	goto X
av:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 12
	di = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(a2)))
	dk = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	J = dj
	bN = dk
	bO = dl
	goto aw
aE:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = J
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = ai
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	bV = 0
	goto n
ax:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bP = ds
	goto ay
az:
	bQ = J >> 31
	du = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = du
	ai = bQ ^ J - bQ
	goto aA
aB:
	a3 = 1
	m.StepsLeft = b - 1
	dw = Fn4117(m, ah, a3, a3)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == a3 {
		goto aE
	}
	w = dw
	goto aC
aD:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a4&16384 != 0 {
		goto aF
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = ai
	bT = a4
	bU = 1
aG:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = bU
	if J < 0 {
		goto aH
	}
aI:
	bV = w
	goto n
aF:
	bS = a4&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	bT = bS
	bU = ai
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(w))) = bT & -8193
	goto aI
Y:
	m.StepsLeft = b
	return a6
Z:
	dM = base.B2i32(e == 0)
	if e == 0 {
		a8 = dM
		a9 = K
		goto o
	}
	bW = e & 3
	if bW != 0 {
		a8 = bW
		a9 = K
		goto o
	}
	bX = 1
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = base.B2i32(bY&31 == 4)
	if bY&31 == 4 {
		bl = c
		bm = e
		bn = bZ
		aF = bX
		goto l
	}
	a8 = bZ
	a9 = bX
o:
	ba = a8
	L = a9
	goto aa
ab:
	m.StepsLeft = b - 1
	dO = Fn7362(m, c, e)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		o = c
		p = e
		q = ba
		r = L
		s = 5
		goto a
	}
	j = dO
	goto ac
ad:
	if F != 0 {
		goto aJ
	}
	if c == 0 {
		aG = c
		T = e
		U = j
		V = L
		goto g
	}
	if c&2 != 0 {
		aG = c
		T = e
		U = j
		V = L
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&31 != 10 {
		aG = c
		T = e
		U = j
		V = bb
		goto g
	}
	bc = bb & 8192
	if bc != 0 {
		W = c
		bo = e
		aI = j
		bp = bc
		goto m
	}
	b1 = bc
aK:
	aj = b1
	goto ae
aJ:
	b0 = base.B2i32(c < 0)
	if c < 0 {
		b1 = b0
		goto aK
	}
	W = c
	bo = e
	aI = j
	bp = b0
	goto m
af:
	bd = 0
	dS = m.G1
	if dS == 2 {
		goto aL
	}
	B = e
	x = j
	b2 = bd
	b3 = bd
aM:
	d1 = m.G1
	if d1 == 2 {
		goto aN
	}
	N = bd
aO:
	d8 = m.G1
	if d8 == 0 {
		goto aP
	}
	g = b2
	al = b3
aQ:
	ea = m.G1
	if al != 0 {
		goto aR
	}
	b5 = 1
aS:
	if b5 != 0 {
		goto aT
	}
	k = B
aU:
	ef = m.G1
	if ef != 0 {
		goto aV
	}
	O = base.B2i32(k == 0)
aW:
	eg = m.G1
	if eg == 0 {
		goto aX
	}
aY:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(N == 1) != 0 {
		goto aZ
	}
	bf = k
a0:
	el = m.G1
	if el == 0 {
		bg = bf
		goto p
	}
	P = bf
h:
	em = m.G1
	if em == 0 {
		goto a1
	}
	am = P
	an = x
a2:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(N == 2) != 0 {
		goto a3
	}
a4:
	ep = m.G1
	if ep == 0 {
		goto a5
	}
	ao = am
a6:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(N == 3) != 0 {
		goto a7
	}
	ca = ao
a8:
	bg = ca
p:
	ev = m.G1
	if ev == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eF = m.G1
	if eF == 1 {
		o = c
		p = e
		q = j
		r = aj
		s = 6
		goto a
	}
	au = cb
	goto ag
aL:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 16
	dW = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ak)))
	dY = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	B = dX
	x = d0
	b2 = dY
	b3 = dZ
	goto aM
b:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = as
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	cb = 0
	goto q
aN:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	N = d7
	goto aO
aP:
	d9 = m.G0
	b4 = d9 - 16
	m.G0 = b4
	g = b4
	al = base.B2i32(B&1 == 0)
	goto aQ
aR:
	b5 = ea
	goto aS
aT:
	eb = m.G1
	b6 = 0
	if base.B2i32(eb == b6)|base.B2i32(N == b6) != 0 {
		goto ba
	}
	be = B
bb:
	ee = m.G1
	if ee == 0 {
		bg = be
		goto p
	}
	k = be
	goto aU
ba:
	m.StepsLeft = b - 1
	ec = Fn7365(m, B, x)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		ap = B
		aq = x
		ar = al
		as = 0
		goto b
	}
	be = ec
	goto bb
aV:
	O = al
	goto aW
aX:
	if O != 0 {
		P = k
		goto h
	}
	if k&2 != 0 {
		P = k
		goto h
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if eh&31 != 10 {
		P = k
		goto h
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	ej = Fn4196(m, k, x)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	ek = m.G1
	if ek == b7 {
		ap = k
		aq = x
		ar = O
		as = b7
		goto b
	}
	bf = ej
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	am = g + 12
	an = g + 8
	goto a2
a3:
	b8 = 1
	m.StepsLeft = b - 1
	Fn7325(m, am, an, b8)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == b8 {
		ap = am
		aq = an
		ar = O
		as = 2
		goto b
	}
	goto a4
a5:
	eq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = er
	goto a6
a7:
	b9 = 1
	m.StepsLeft = b - 1
	et = Fn10772(m, ao, 45, b9, g)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == b9 {
		ap = ao
		aq = an
		ar = O
		as = 3
		goto b
	}
	ca = et
	goto a8
a9:
	m.G0 = g + 16
	cb = bg
	goto q
ah:
	bh = 0
	eH = m.G1
	if eH == 2 {
		goto bc
	}
	C = c
	y = au
	cc = bh
	cd = bh
bd:
	eQ = m.G1
	if eQ == 2 {
		goto be
	}
	Q = bh
bf:
	eX = m.G1
	if eX == 0 {
		goto bg
	}
	h = cc
	aw = cd
bh:
	eZ = m.G1
	if aw != 0 {
		goto bi
	}
	cf = 1
bj:
	if cf != 0 {
		goto bk
	}
	l = C
bl:
	e4 = m.G1
	if e4 != 0 {
		goto bm
	}
	R = base.B2i32(l == 0)
bn:
	e5 = m.G1
	if e5 == 0 {
		goto bo
	}
bp:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(Q == 1) != 0 {
		goto bq
	}
	bj = l
br:
	fa = m.G1
	if fa == 0 {
		bk = bj
		goto r
	}
	S = bj
i:
	fb = m.G1
	if fb == 0 {
		goto bs
	}
	ax = S
	ay = y
bt:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(Q == 2) != 0 {
		goto bu
	}
bv:
	fe = m.G1
	if fe == 0 {
		goto bw
	}
	az = ax
bx:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(Q == 3) != 0 {
		goto by
	}
	ck = az
bz:
	bk = ck
r:
	fk = m.G1
	if fk == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fu = m.G1
	if fu == 1 {
		o = c
		p = au
		q = j
		r = aj
		s = 7
		goto a
	}
	cm = cl
	goto ai
bc:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(av)))
	eN = *(*int32)(unsafe.Add(a, uint32(av)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(av)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(av)+4))
	C = eM
	y = eP
	cc = eN
	cd = eO
	goto bd
c:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = aD
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aC
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	cl = 0
	goto s
be:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	Q = eW
	goto bf
bg:
	eY = m.G0
	ce = eY - 16
	m.G0 = ce
	h = ce
	aw = base.B2i32(C&1 == 0)
	goto bh
bi:
	cf = eZ
	goto bj
bk:
	e0 = m.G1
	cg = 0
	if base.B2i32(e0 == cg)|base.B2i32(Q == cg) != 0 {
		goto bB
	}
	bi = C
bC:
	e3 = m.G1
	if e3 == 0 {
		bk = bi
		goto r
	}
	l = bi
	goto bl
bB:
	m.StepsLeft = b - 1
	e1 = Fn7364(m, C, y)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		aA = C
		aB = y
		aC = aw
		aD = 0
		goto c
	}
	bi = e1
	goto bC
bm:
	R = aw
	goto bn
bo:
	if R != 0 {
		S = l
		goto i
	}
	if l&2 != 0 {
		S = l
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if e6&31 != 10 {
		S = l
		goto i
	}
	goto bp
bq:
	m.StepsLeft = b - 1
	e8 = Fn4191(m, l, y)
	a = m.M
	b = m.StepsLeft
	ch = 1
	e9 = m.G1
	if e9 == ch {
		aA = l
		aB = y
		aC = R
		aD = ch
		goto c
	}
	bj = e8
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	ax = h + 12
	ay = h + 8
	goto bt
bu:
	ci = 1
	m.StepsLeft = b - 1
	Fn7325(m, ax, ay, ci)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == ci {
		aA = ax
		aB = ay
		aC = R
		aD = 2
		goto c
	}
	goto bv
bw:
	ff = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	az = fg
	goto bx
by:
	cj = 1
	m.StepsLeft = b - 1
	fi = Fn10772(m, az, 43, cj, h)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == cj {
		aA = az
		aB = ay
		aC = R
		aD = 3
		goto c
	}
	ck = fi
	goto bz
bA:
	m.G0 = h + 16
	cl = bk
	goto s
aj:
	m.StepsLeft = b
	return aF
ak:
	fx = *(*int32)(unsafe.Add(a, _consts[44]))
	aH = fx
	goto al
am:
	m.StepsLeft = b - 1
	Fn4979(m, aH, 25218526, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		o = aH
		p = T
		q = U
		r = V
		s = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bq = 0
	fC = m.G1
	if fC == 2 {
		goto bD
	}
	D = W
	z = aI
	cn = bq
	co = bq
bE:
	fL = m.G1
	if fL == 2 {
		goto bF
	}
	X = bq
bG:
	fS = m.G1
	if fS == 0 {
		goto bH
	}
	i = cn
	aK = co
bI:
	fU = m.G1
	if aK != 0 {
		goto bJ
	}
	cq = 1
bK:
	if cq != 0 {
		goto bL
	}
	n = D
bM:
	fZ = m.G1
	if fZ != 0 {
		goto bN
	}
	Y = base.B2i32(n == 0)
bO:
	f0 = m.G1
	if f0 == 0 {
		goto bP
	}
bQ:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(X == 1) != 0 {
		goto bR
	}
	bs = n
bS:
	f5 = m.G1
	if f5 == 0 {
		bt = bs
		goto t
	}
	Z = bs
j:
	f6 = m.G1
	if f6 == 0 {
		goto bT
	}
	aL = Z
	aM = z
bU:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(X == 2) != 0 {
		goto bV
	}
bW:
	f9 = m.G1
	if f9 == 0 {
		goto bX
	}
	aN = aL
bY:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(X == 3) != 0 {
		goto bZ
	}
	cv = aN
b0:
	bt = cv
t:
	gf = m.G1
	if gf == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gq = m.G1
	if gq == 1 {
		o = W
		p = bo
		q = aI
		r = bp
		s = 9
		goto a
	}
	cx = cw
	goto aq
bD:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 16
	fG = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fI = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	D = fH
	z = fK
	cn = fI
	co = fJ
	goto bE
d:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = aR
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aQ
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 16
	cw = 0
	goto u
bF:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	X = fR
	goto bG
bH:
	fT = m.G0
	cp = fT - 16
	m.G0 = cp
	i = cp
	aK = base.B2i32(D&1 == 0)
	goto bI
bJ:
	cq = fU
	goto bK
bL:
	fV = m.G1
	cr = 0
	if base.B2i32(fV == cr)|base.B2i32(X == cr) != 0 {
		goto b2
	}
	br = D
b3:
	fY = m.G1
	if fY == 0 {
		bt = br
		goto t
	}
	n = br
	goto bM
b2:
	m.StepsLeft = b - 1
	fW = Fn7365(m, D, z)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		aO = D
		aP = z
		aQ = aK
		aR = 0
		goto d
	}
	br = fW
	goto b3
bN:
	Y = aK
	goto bO
bP:
	if Y != 0 {
		Z = n
		goto j
	}
	if n&2 != 0 {
		Z = n
		goto j
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if f1&31 != 10 {
		Z = n
		goto j
	}
	goto bQ
bR:
	m.StepsLeft = b - 1
	f3 = Fn4196(m, n, z)
	a = m.M
	b = m.StepsLeft
	cs = 1
	f4 = m.G1
	if f4 == cs {
		aO = n
		aP = z
		aQ = Y
		aR = cs
		goto d
	}
	bs = f3
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	aL = i + 12
	aM = i + 8
	goto bU
bV:
	ct = 1
	m.StepsLeft = b - 1
	Fn7325(m, aL, aM, ct)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == ct {
		aO = aL
		aP = aM
		aQ = Y
		aR = 2
		goto d
	}
	goto bW
bX:
	ga = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = gb
	goto bY
bZ:
	cu = 1
	m.StepsLeft = b - 1
	gd = Fn10772(m, aN, 45, cu, i)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == cu {
		aO = aN
		aP = aM
		aQ = Y
		aR = 3
		goto d
	}
	cv = gd
	goto b0
b1:
	m.G0 = i + 16
	cw = bt
	goto u
ar:
	m.StepsLeft = b
	return cx
}
func Fn7590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, cE, cF, cG, cH, cI, h, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, av, aU, aV, aW, aX, bp, aY, aZ, a0, a1, a2, a3, cV int32
	var cW, cX, cY, cZ, c0, c1, q, c2, aw, c3, a4, a5, bq, br, bs, bt int32
	var bu, bv, ac, c, d, t, bw, e, i, n, f, j, o, c4, c5, bx int32
	var c6, V, g, c7, by, ad, u, c8, c9, ax, da, bz, bA, db, dc, dd int32
	var de, df, a6, dg, dh, di, ae, a7, bB, dj, dk, dl, dm, dn, do, dp int32
	var bC, dq, af, dr, bD, bE, ds, dt, ay, du, bF, dv, dw, az, dx, dy int32
	var dz, dA, dB, dC, a8, dD, dE, dF, a9, dG, bG, dH, bH, ag, v, dI int32
	var dJ, dK, ah, dL, dM, bI, dN, ba, dO, bJ, w, bK, W, X, dP, bL int32
	var ai, x, dQ, dR, aA, dS, bM, dT, dU, dV, dW, dX, bb, dY, dZ, d0 int32
	var aj, bc, bN, d1, d2, d3, d4, d5, d6, d7, bO, d8, ak, d9, bP, bQ int32
	var ea, eb, aB, ec, bR, ed, ee, aC, ef, eg, eh, ei, ej, ek, bd, el int32
	var em, en, be, eo, bS, ep, bT, al, y, eq, er, es, am, et, bU, eu int32
	var ev, ew, ex, ey, bV, ez, eA, Y, Z, eB, eC, eD, eE, eF, eG, eH int32
	var bW, eI, eJ, bX, eK, bY, eL, eM, bZ, an, eN, b0, eO, eP, b1, aD int32
	var bf, b2, b3, eQ, aE, eR, eS, eT, eU, eV, eW, b4, eX, eY, eZ, b5 int32
	var e0, bg, e1, b6, z, b7, ao, ap, aq, ar, e2, b8, as, aa, e3, e4 int32
	var aF, e5, b9, e6, e7, e8, e9, fa, bh, fb, fc, fd, at, bi, ca, fe int32
	var ff, fg, fh, fi, fj, fk, cb, fl, au, fm, cc, cd, fn, fo, aG, fp int32
	var ce, fq, fr, aH, fs, ft, fu, fv, fw, fx, bj, fy, fz, fA, bk, fB int32
	var cf, fC, cg, aI, ab, fD, fE, fF, aJ, fG, fH, fI, fJ, fK, fL, ch int32
	var fM, fN, aK, bl, fO, fP, fQ, fR, fS, fT, fU, fV, ci, fW, fX, cj int32
	var fY, fZ, f0, f1, f2, f3, f4, ck, f5, f6, f7, cl, f8, cm, bm, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, f9, bn, cn, co, cp, cq, cr, cs, ct int32
	var cu, bo, cv, cw, cx, cy, cz, cA, cB, cC, ga, A, r, p, B, s int32
	var C, D, E, F, G, H, gb, gc, aT, gd, ge, gf, cD, gg, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, gh, gi, gj, gk, gl, gm int32
	var k, gn, gp, gq int32
	l = 0
	cE = m.G1
	if cE == 2 {
		goto m
	}
	av = l0
	aU = l1
	aV = l2
	aW = l3
	aX = l
	bp = l
	aY = l
	aZ = l
	a0 = l
	a1 = l
	a2 = l
	a3 = l
n:
	cV = m.G1
	if cV == 2 {
		goto o
	}
	q = l
p:
	c2 = m.G1
	if c2 != 0 {
		goto q
	}
	aw = base.B2i32(av <= 0)
r:
	c3 = m.G1
	if c3 == 0 {
		goto s
	}
	bq = aY
	br = aZ
	bs = a0
	bt = a1
	bu = a2
	bv = a3
t:
	ac = av
	c = aU
	d = aV
	t = aX
	bw = aw
	e = bq
	i = br
	n = bs
	f = bt
	j = bu
	o = bv
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = m.G1
	if c4 == 0 {
		goto v
	}
	V = ac
	g = bw
w:
	c7 = m.G1
	if c7 == 0 {
		goto x
	}
	ad = V
	u = t
y:
	c8 = m.G1
	if c8 == 0 {
		goto z
	}
	ax = n
A:
	da = m.G1
	bz = 0
	if base.B2i32(da == bz)|base.B2i32(q == bz) != 0 {
		goto B
	}
	bG = o
C:
	dH = m.G1
	if dH != 0 {
		goto D
	}
	bH = ad
E:
	ag = bH
	v = bG
F:
	dI = m.G1
	if dI == 0 {
		goto G
	}
	ah = ad
H:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
	ba = d
J:
	dO = m.G1
	if dO == 0 {
		bm = ah
		aL = ba
		aM = u
		aN = e
		aO = i
		aP = ag
		aQ = f
		aR = j
		aS = v
		goto j
	}
	bJ = ah
	w = ba
	bK = u
	W = ag
	X = v
K:
	dP = m.G1
	if dP == 0 {
		goto L
	}
	ai = bJ
	x = bK
M:
	dQ = m.G1
	if dQ == 0 {
		goto N
	}
	aA = i
O:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(q == 2) != 0 {
		goto P
	}
	bS = j
Q:
	ep = m.G1
	if ep != 0 {
		goto R
	}
	bT = ai
S:
	al = bT
	y = bS
T:
	eq = m.G1
	if eq == 0 {
		goto U
	}
	am = ai
V:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(q == 3) != 0 {
		goto W
	}
	bg = w
X:
	e1 = m.G1
	if e1 == 0 {
		bm = am
		aL = bg
		aM = x
		aN = e
		aO = al
		aP = W
		aQ = f
		aR = y
		aS = X
		goto j
	}
	b6 = am
	z = bg
	b7 = x
	ao = al
	ap = W
	aq = y
	ar = X
Y:
	e2 = m.G1
	if e2 == 0 {
		goto Z
	}
	as = b6
	aa = b7
aa:
	e3 = m.G1
	if e3 == 0 {
		goto ab
	}
	aF = e
ac:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(q == 4) != 0 {
		goto ad
	}
	cf = f
ae:
	fC = m.G1
	if fC != 0 {
		goto af
	}
	cg = as
ag:
	aI = cg
	ab = cf
ah:
	fD = m.G1
	if fD == 0 {
		goto ai
	}
	aJ = as
aj:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(q == 5) != 0 {
		goto ak
	}
	cm = z
al:
	bm = aJ
	aL = cm
	aM = aa
	aN = aI
	aO = ao
	aP = ap
	aQ = ab
	aR = aq
	aS = ar
j:
	f9 = m.G1
	if f9 == 0 {
		goto am
	}
	cq = bm
	cr = c
	cs = g
an:
	ct = cq
	cu = cr
	bo = aL
	cv = aM
	cw = cs
	cx = aN
	cy = aO
	cz = aP
	cA = aQ
	cB = aR
	cC = aS
ao:
	ga = m.G1
	if ga == 0 {
		goto ap
	}
	A = ct
	r = cu
	p = bo
	B = cv
	s = cw
	C = cx
	D = cy
	E = cz
	F = cA
	G = cB
	H = cC
b:
	gb = m.G1
	if gb == 0 {
		goto aq
	}
	aT = A
ar:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(q == 6) != 0 {
		goto as
	}
	cD = aT
at:
	gg = m.G1
	if gg == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 48
	cI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+44))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = cJ
	aU = cU
	aV = cK
	aW = cL
	aX = cM
	bp = cN
	aY = cO
	aZ = cP
	a0 = cQ
	a1 = cR
	a2 = cS
	a3 = cT
	goto n
a:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = U
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = T
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 48
	m.StepsLeft = b
	return 0
o:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	q = c1
	goto p
q:
	aw = bp
	goto r
s:
	if aw != 0 {
		ct = av
		cu = aU
		bo = aV
		cv = aX
		cw = aw
		cx = aY
		cy = aZ
		cz = a0
		cA = a1
		cB = a2
		cC = a3
		goto ao
	}
	a4 = 2
	a5 = 0
	bq = a4
	br = a4
	bs = a4
	bt = a5
	bu = a5
	bv = a5
	goto t
v:
	if d == 2 {
		goto av
	}
	c5 = base.B2i32(d == 0)
	if d == 0 {
		A = c5
		r = c
		p = d
		B = t
		s = ac
		C = e
		D = i
		E = n
		F = f
		G = j
		H = o
		goto b
	}
	bx = d & 3
	if bx != 0 {
		A = bx
		r = c
		p = d
		B = t
		s = ac
		C = e
		D = i
		E = n
		F = f
		G = j
		H = o
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	V = c6&31 - 7
	g = ac
	goto w
av:
	m.StepsLeft = b
	return aW
x:
	switch V {
	case 0:
		bJ = V
		w = d
		bK = t
		W = n
		X = o
		goto K
	case 1:
	case 2:
		b6 = V
		z = d
		b7 = t
		ao = i
		ap = n
		aq = j
		ar = o
		goto Y
	default:
		A = V
		r = c
		p = d
		B = t
		s = g
		C = e
		D = i
		E = n
		F = f
		G = j
		H = o
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ad = by
	u = base.B2i32(n == by)
	goto y
z:
	if u != 0 {
		ag = n
		v = o
		goto F
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[80]))
	ax = c9
	goto A
B:
	bA = 0
	db = m.G1
	if db == 2 {
		goto aw
	}
	ae = ad
	a7 = ax
	bB = bA
ax:
	dj = m.G1
	if dj == 2 {
		goto ay
	}
	bC = bA
az:
	dq = m.G1
	if dq == 0 {
		goto aA
	}
	af = bB
aB:
	dr = m.G1
	bD = 0
	if base.B2i32(dr == bD)|base.B2i32(bC == bD) != 0 {
		goto aC
	}
	ay = ae
aD:
	du = m.G1
	if du == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dG = m.G1
	if dG == 1 {
		I = ad
		J = c
		K = d
		L = u
		N = g
		O = e
		P = i
		Q = ax
		R = f
		S = j
		T = o
		U = 0
		goto a
	}
	bG = a9
	goto C
aw:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 12
	df = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(a6)))
	dh = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	di = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	ae = dg
	a7 = dh
	bB = di
	goto ax
aF:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bE
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ae
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = af
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	a9 = 0
	goto c
ay:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bC = dp
	goto az
aA:
	if ae != 0 {
		af = 0
		goto aB
	}
	a9 = 1
	goto c
aC:
	bE = 0
	m.StepsLeft = b - 1
	ds = Fn10763(m, ae, a7, bE)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aF
	}
	ay = ds
	goto aD
aE:
	if ay == 0 {
		az = af
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if bF == 0 {
		az = af
		goto d
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if dv&15 == 7 {
		az = af
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = int32(uint32(dw)>>20) & 1
d:
	a9 = az
	goto c
D:
	bH = ax
	goto E
G:
	dJ = base.B2i32(v == 0)
	if v == 0 {
		A = dJ
		r = c
		p = d
		B = u
		s = g
		C = e
		D = i
		E = ag
		F = f
		G = j
		H = v
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = dK
	goto H
I:
	m.StepsLeft = b - 1
	dM = Fn5914(m, d, ah)
	a = m.M
	b = m.StepsLeft
	bI = 1
	dN = m.G1
	if dN == bI {
		I = ah
		J = c
		K = d
		L = u
		N = g
		O = e
		P = i
		Q = ag
		R = f
		S = j
		T = v
		U = bI
		goto a
	}
	ba = dM
	goto J
L:
	bL = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ai = bL
	x = base.B2i32(i == bL)
	goto M
N:
	if x != 0 {
		al = i
		y = j
		goto T
	}
	dR = *(*int32)(unsafe.Add(a, _consts[80]))
	aA = dR
	goto O
P:
	bM = 0
	dT = m.G1
	if dT == 2 {
		goto aG
	}
	aj = ai
	bc = aA
	bN = bM
aH:
	d1 = m.G1
	if d1 == 2 {
		goto aI
	}
	bO = bM
aJ:
	d8 = m.G1
	if d8 == 0 {
		goto aK
	}
	ak = bN
aL:
	d9 = m.G1
	bP = 0
	if base.B2i32(d9 == bP)|base.B2i32(bO == bP) != 0 {
		goto aM
	}
	aB = aj
aN:
	ec = m.G1
	if ec == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eo = m.G1
	if eo == 1 {
		I = ai
		J = c
		K = w
		L = x
		N = g
		O = e
		P = aA
		Q = W
		R = f
		S = j
		T = X
		U = 2
		goto a
	}
	bS = be
	goto Q
aG:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 12
	dX = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(bb)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	aj = dY
	bc = dZ
	bN = d0
	goto aH
aP:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bQ
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = aj
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ak
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	be = 0
	goto e
aI:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bO = d7
	goto aJ
aK:
	if aj != 0 {
		ak = 0
		goto aL
	}
	be = 1
	goto e
aM:
	bQ = 0
	m.StepsLeft = b - 1
	ea = Fn10763(m, aj, bc, bQ)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto aP
	}
	aB = ea
	goto aN
aO:
	if aB == 0 {
		aC = ak
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	if bR == 0 {
		aC = ak
		goto f
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if ed&15 == 7 {
		aC = ak
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = int32(uint32(ee)>>20) & 1
f:
	be = aC
	goto e
R:
	bT = aA
	goto S
U:
	er = base.B2i32(y == 0)
	if y == 0 {
		A = er
		r = c
		p = w
		B = x
		s = g
		C = e
		D = al
		E = W
		F = f
		G = y
		H = X
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)))
	am = es
	goto V
W:
	bU = 0
	eu = m.G1
	if eu == 2 {
		goto aQ
	}
	Y = w
	Z = am
aR:
	eB = m.G1
	if eB == 2 {
		goto aS
	}
	bW = bU
aT:
	eI = m.G1
	eJ = m.G1
	if eJ != 0 {
		goto aU
	}
	bX = base.B2i32(Z&1 == 0)
aV:
	if eI|bX != 0 {
		goto aW
	}
	an = Z >> 1
aX:
	eN = m.G1
	if eN == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e0 = m.G1
	if e0 == 1 {
		I = am
		J = c
		K = w
		L = x
		N = g
		O = e
		P = al
		Q = W
		R = f
		S = y
		T = X
		U = 3
		goto a
	}
	bg = b5
	goto X
aQ:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 8
	ey = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(bV)))
	eA = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	Y = ez
	Z = eA
	goto aR
aZ:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = Y
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = Z
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 8
	b5 = 0
	goto k
aS:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bW = eH
	goto aT
aU:
	bX = bU
	goto aV
aW:
	eK = m.G1
	bY = 0
	if base.B2i32(eK == bY)|base.B2i32(bW == bY) != 0 {
		goto a0
	}
	bZ = Z
a1:
	an = bZ
	goto aX
a0:
	m.StepsLeft = b - 1
	eL = Fn7346(m, Z)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto aZ
	}
	bZ = eL
	goto a1
aY:
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b0&8192 != 0 {
		goto a2
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	eP = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	b1 = eO
	aD = eP
a3:
	bf = 2
	if aD == 0 {
		aE = bf
		goto g
	}
	if an < 0 {
		goto a4
	}
	if aD <= an {
		aE = bf
		goto g
	}
	b3 = an
a5:
	eQ = *(*int32)(unsafe.Add(a, uint32(b1+b3<<2)))
	aE = eQ
g:
	b5 = aE
	goto k
a2:
	b1 = Y + 12
	aD = int32(uint32(b0)>>15) & 127
	goto a3
a4:
	b2 = aD + an
	if 0 <= b2 {
		b3 = b2
		goto a5
	}
	aE = bf
	goto g
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	as = b8
	aa = base.B2i32(e == b8)
	goto aa
ab:
	if aa != 0 {
		aI = e
		ab = f
		goto ah
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[80]))
	aF = e4
	goto ac
ad:
	b9 = 0
	e6 = m.G1
	if e6 == 2 {
		goto a6
	}
	at = as
	bi = aF
	ca = b9
a7:
	fe = m.G1
	if fe == 2 {
		goto a8
	}
	cb = b9
a9:
	fl = m.G1
	if fl == 0 {
		goto ba
	}
	au = ca
bb:
	fm = m.G1
	cc = 0
	if base.B2i32(fm == cc)|base.B2i32(cb == cc) != 0 {
		goto bc
	}
	aG = at
bd:
	fp = m.G1
	if fp == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fB = m.G1
	if fB == 1 {
		I = as
		J = c
		K = z
		L = aa
		N = g
		O = aF
		P = ao
		Q = ap
		R = f
		S = aq
		T = ar
		U = 4
		goto a
	}
	cf = bk
	goto ae
a6:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 12
	fa = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(bh)))
	fc = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	at = fb
	bi = fc
	ca = fd
	goto a7
bf:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = cd
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = at
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = au
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 12
	bk = 0
	goto h
a8:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	cb = fk
	goto a9
ba:
	if at != 0 {
		au = 0
		goto bb
	}
	bk = 1
	goto h
bc:
	cd = 0
	m.StepsLeft = b - 1
	fn = Fn10763(m, at, bi, cd)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		goto bf
	}
	aG = fn
	goto bd
be:
	if aG == 0 {
		aH = au
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if ce == 0 {
		aH = au
		goto i
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if fq&15 == 7 {
		aH = au
		goto i
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = int32(uint32(fr)>>20) & 1
i:
	bk = aH
	goto h
af:
	cg = aF
	goto ag
ai:
	fE = base.B2i32(ab == 0)
	if ab == 0 {
		A = fE
		r = c
		p = z
		B = aa
		s = g
		C = aI
		D = ao
		E = ap
		F = ab
		G = aq
		H = ar
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = fF
	goto aj
ak:
	fH = m.G1
	if fH == 2 {
		goto bg
	}
	aK = z
	bl = aJ
bh:
	fO = m.G1
	fP = m.G1
	if fP == 2 {
		goto bi
	}
	ci = 0
bj:
	if base.B2i32(fO == 0)|base.B2i32(ci == 0) != 0 {
		goto bk
	}
	cj = aK
bl:
	fY = m.G1
	if fY == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f8 = m.G1
	if f8 == 1 {
		I = aJ
		J = c
		K = z
		L = aa
		N = g
		O = aI
		P = ao
		Q = ap
		R = ab
		S = aq
		T = ar
		U = 5
		goto a
	}
	cm = cl
	goto al
bg:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 8
	fL = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(ch)))
	fN = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	aK = fM
	bl = fN
	goto bh
bn:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = 0
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aK
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = bl
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 8
	cl = 0
	goto l
bi:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	ci = fV
	goto bj
bk:
	m.StepsLeft = b - 1
	fW = Fn9831(m, aK, bl)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		goto bn
	}
	cj = fW
	goto bl
bm:
	cl = cj
	goto l
am:
	bn = 1
	cn = g - bn
	co = c + 4
	cp = base.B2i32(bn < g)
	if bn < g {
		ac = cn
		c = co
		d = aL
		t = aM
		bw = cp
		e = aN
		i = aO
		n = aP
		f = aQ
		j = aR
		o = aS
		goto u
	}
	cq = cn
	cr = co
	cs = cp
	goto an
ap:
	m.StepsLeft = b
	return bo
aq:
	gc = *(*int32)(unsafe.Add(a, _consts[80]))
	aT = gc
	goto ar
as:
	m.StepsLeft = b - 1
	ge = Fn10954(m, p, aT, s, r, 3631, p, 0)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		I = aT
		J = r
		K = p
		L = B
		N = s
		O = C
		P = D
		Q = E
		R = F
		S = G
		T = H
		U = 6
		goto a
	}
	cD = ge
	goto at
au:
	m.StepsLeft = b
	return cD
}
func Fn7844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, as, at, au, av, aw, r, ax, ay, az, aA, aB, h, x, i, y int32
	var s, aC, aD, aE, aF, aG, aH, aI, j, aJ, aK, z, aL, X, A, aM int32
	var aN, aO, aP, aQ, B, aR, aS, aT, aU, C, N, O, Y, aV, aW, aX int32
	var aY, aZ, a0, a1, Z, a2, a3, a4, P, Q, a5, aa, a6, a7, ab, a8 int32
	var a9, ba, bb, bc, bd, be, D, bf, bg, bh, ac, bi, t, bj, bk, E int32
	var bl, bm, ad, bn, c, bo, ae, af, ag, bp, ah, bq, F, R, S, br int32
	var bs, bt, T, bu, u, e, f, ai, U, bv, bw, G, bx, by, bz, bA int32
	var bB, bC, bD, V, bE, v, bF, aj, bG, H, I, bH, ak, bI, bJ, d int32
	var bK, W, al, am, bL, bM, bN, J, K, bO, bP, bQ, g, bR, an, ao int32
	var bS, bT, k, l, n, o, p, q, bU, bV, bW, bX, bY, bZ, w, b0 int32
	var b1, b2 int32
	var ap, b3, b4, b5, b6, aq, b7, b8, ar, b9, ca int64
	L = 0
	as = m.G1
	if as == 2 {
		goto c
	}
	h = l0
	x = l1
	i = l2
	y = L
	s = L
d:
	aC = m.G1
	if aC == 2 {
		goto e
	}
	j = L
f:
	aJ = m.G1
	if aJ == 0 {
		goto g
	}
	z = x
h:
	aL = m.G1
	X = 0
	if base.B2i32(aL == X)|base.B2i32(j == X) != 0 {
		goto i
	}
	t = y
j:
	bj = m.G1
	if bj == 0 {
		goto k
	}
	E = z
l:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	c = E
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	F = h
	R = i
	S = s
p:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(j == 2) != 0 {
		goto q
	}
	T = R
r:
	bu = m.G1
	if bu == 0 {
		goto s
	}
	u = F
	e = c
	f = T
	ai = t
	U = S
t:
	bv = m.G1
	if bv == 0 {
		goto u
	}
	G = ai
v:
	bx = m.G1
	if bx == 0 {
		goto w
	}
x:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
	V = u
z:
	bE = m.G1
	if bE == 0 {
		goto A
	}
	v = V
B:
	bF = m.G1
	if bF == 0 {
		goto C
	}
	H = G
	I = U
D:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 4) != 0 {
		goto E
	}
	d = H
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
	J = v
	K = e
H:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(j == 5) != 0 {
		goto I
	}
	g = K
J:
	bR = m.G1
	if bR == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+8))
	az = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = ax
	x = aB
	i = ay
	y = az
	s = aA
	goto d
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = q
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = p
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	m.StepsLeft = b
	return 0
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	j = aI
	goto f
g:
	if x != 0 {
		u = h
		e = x
		f = i
		ai = y
		U = s
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+156)))
	z = aK
	goto h
i:
	A = 0
	aM = m.G1
	if aM == 2 {
		goto L
	}
	C = A
	N = A
	O = z
	Y = A
M:
	aV = m.G1
	if aV == 2 {
		goto N
	}
	Z = A
O:
	a2 = m.G1
	if a2 == 0 {
		goto P
	}
	P = O
	Q = Y
Q:
	a5 = m.G1
	aa = 0
	if base.B2i32(a5 == aa)|base.B2i32(Z == aa) != 0 {
		goto R
	}
	ab = C
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bi = m.G1
	if bi == 1 {
		k = h
		l = z
		n = i
		o = y
		p = s
		q = 0
		goto a
	}
	t = ac
	goto j
L:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = aR
	N = aS
	O = aT
	Y = aU
	goto M
U:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Q
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	ac = 0
	goto b
N:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	Z = a1
	goto O
P:
	a3 = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	a4 = Fn4500(m, O)
	a = m.M
	b = m.StepsLeft
	P = a4
	Q = a3
	goto Q
R:
	m.StepsLeft = b - 1
	a6 = Fn9443(m, Q, C, N, P)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto U
	}
	ab = a6
	goto S
T:
	ac = ab
	goto b
k:
	bk = *(*int32)(unsafe.Add(a, uint32(h+204)))
	E = bk
	goto l
m:
	m.StepsLeft = b - 1
	bm = Fn7305(m, E, 101, 28, 4)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bn = m.G1
	if bn == ad {
		k = h
		l = E
		n = i
		o = t
		p = s
		q = ad
		goto a
	}
	c = bm
	goto n
o:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = ap
	*(*int64)(unsafe.Add(a, uint32(c+12))) = ap
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 25856
	b3 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = b4
	ae = h + 208
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = af
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = bp << 15
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah | bq&32767
	F = c + 24
	R = ah
	S = ag
	goto p
q:
	m.StepsLeft = b - 1
	bs = Fn7690(m, c, t)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		k = F
		l = c
		n = R
		o = t
		p = S
		q = 2
		goto a
	}
	T = bs
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(F))) = T
	m.StepsLeft = b
	return c
u:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	G = int32(uint32(bw)>>8)&127 - 63
	goto v
w:
	switch G {
	case 0:
	case 1:
		goto V
	default:
		v = u
		goto B
	}
	goto x
V:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = by&-32513 | 26112
	b5 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = b6
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bz&32767 | bA<<15
	m.StepsLeft = b
	return e
y:
	m.StepsLeft = b - 1
	bC = Fn7885(m, u, e, f)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		k = u
		l = e
		n = f
		o = G
		p = U
		q = 3
		goto a
	}
	V = bC
	goto z
A:
	m.StepsLeft = b
	return V
C:
	aj = v + 204
	bG = *(*int32)(unsafe.Add(a, uint32(aj)))
	H = bG
	I = aj
	goto D
E:
	ak = 4
	m.StepsLeft = b - 1
	bI = Fn7305(m, H, 43, 36, ak)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		k = v
		l = e
		n = f
		o = H
		p = I
		q = ak
		goto a
	}
	d = bI
	goto F
G:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aq
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aq
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	b7 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = b8
	W = v + 208
	al = *(*int32)(unsafe.Add(a, uint32(W)))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = al + am
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d+28))) = am
	*(*int32)(unsafe.Add(a, uint32(d+24))) = e
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = al
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bM&32767 | bL<<15
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	J = W
	K = bN
	goto H
I:
	m.StepsLeft = b - 1
	bP = Fn7305(m, K, 102, 36, 4)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		k = J
		l = K
		n = f
		o = d
		p = I
		q = 5
		goto a
	}
	g = bP
	goto J
K:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = ar
	*(*int64)(unsafe.Add(a, uint32(g+12))) = ar
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 26112
	b9 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = ca
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = an + ao
	*(*int32)(unsafe.Add(a, uint32(g+32))) = d
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = an
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bS&32767 | bT<<15
	*(*int32)(unsafe.Add(a, uint32(g+28))) = ao
	m.StepsLeft = b
	return g
}
func Fn7872(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, bj, bk, bl, bm, bn, u, bo, bp, bq, br, bs, bt, h, S, aL int32
	var aM, au, av, bu, bv, bw, bx, by, bz, bA, F, bB, aN, aw, T, bC int32
	var aO, d, e, aP, aQ, aR, bD, aS, aT, g, b, f, bE, aU, p, bF int32
	var bG, bH, aV, U, v, w, G, V, H, W, X, bI, aW, bJ, bK, ax int32
	var Y, aX, ay, bL, q, Z, aY, aZ, bM, az, x, aa, bN, bO, I, ab int32
	var ac, bP, a0, bQ, bR, aA, ad, a1, aB, bS, ae, r, a2, aC, bT, bU int32
	var aD, bV, aE, y, af, ag, bW, ah, aF, aG, aH, bX, bY, ai, s, J int32
	var K, bZ, b0, a3, aI, a4, a5, a6, b1, a7, a8, a9, l, n, i, k int32
	var o, b2, aj, b3, ba, bb, z, t, A, B, C, b4, bc, L, N, O int32
	var P, Q, R, b5, ak, al, aJ, bd, be, bf, b6, b7, aK, b8, b9, ca int32
	var j, cb, cc, bg, bh, am, cd, an, ao, ap, aq, ar, as, at, ce, cf int32
	var cg, ch, ci, cj, D, ck, cl, cm int32
	var bi, cn, co int64
	E = 0
	bj = m.G1
	if bj == 2 {
		goto h
	}
	h = l0
	S = l1
	aL = E
	aM = E
	au = E
	av = E
i:
	bu = m.G1
	if bu == 2 {
		goto j
	}
	F = E
k:
	bB = m.G1
	if bB == 0 {
		goto l
	}
	aw = aL
	T = aM
m:
	bC = m.G1
	if T != 0 {
		goto n
	}
	aO = 1
o:
	if aO != 0 {
		goto p
	}
	ak = h
	al = S
	aJ = aw
	bd = T
	be = au
	bf = av
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	aK = bd
s:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(F == 3) != 0 {
		goto t
	}
	j = aJ
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	am = al
e:
	cd = m.G1
	if cd == 0 {
		goto w
	}
x:
	m.StepsLeft = c
	return
h:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	br = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+20))
	h = bo
	S = bp
	aL = bq
	aM = br
	au = bt
	av = bs
	goto i
b:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = at
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(D))) = an
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ar
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
	m.StepsLeft = c
	return
j:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	F = bA
	goto k
l:
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	aw = aN
	T = base.B2i32(aN == 0)
	goto m
n:
	aO = bC
	goto o
p:
	d = S
	e = aw
	aP = T
	aQ = au
	aR = av
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bD = m.G1
	if bD == 0 {
		goto z
	}
	g = aP
	b = aQ
	f = aR
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	V = d
	H = e
	W = g
	X = f
C:
	bI = m.G1
	aW = 0
	if base.B2i32(bI == aW)|base.B2i32(F == aW) != 0 {
		goto D
	}
E:
	bK = m.G1
	if bK == 0 {
		l = V
		n = H
		i = W
		k = b
		o = X
		goto a
	}
	ax = V
	Y = H
	aX = W
	ay = X
F:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	q = ax
	Z = Y
	aY = aX
	aZ = ay
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	I = Z
	ab = aY
	ac = aZ
J:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(F == 1) != 0 {
		goto K
	}
L:
	bR = m.G1
	if bR == 0 {
		l = q
		n = I
		i = ab
		k = b
		o = ac
		goto a
	}
	aA = q
	ad = I
	a1 = ab
	aB = ac
M:
	bS = m.G1
	if bS == 0 {
		goto N
	}
	ae = aA
	r = ad
	a2 = a1
	aC = aB
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	aD = a2
Q:
	bV = m.G1
	if bV == 0 {
		goto R
	}
	ah = r
	aF = aD
	aG = b
	aH = aC
S:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(F == 2) != 0 {
		goto T
	}
U:
	ai = ah
	s = aF
	J = aG
	K = aH
f:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	a3 = ae
	aI = ai
	a4 = s
	a5 = J
	a6 = K
W:
	b1 = m.G1
	if b1 == 0 {
		goto X
	}
	a8 = a3
	a9 = a4
Y:
	l = a8
	n = aI
	i = a9
	k = a5
	o = a6
a:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	ba = l
	bb = n
aa:
	z = ba
	t = bb
	A = i
	B = k
	C = o
c:
	b4 = m.G1
	if t != 0 {
		goto ab
	}
	bc = 1
ac:
	if bc == 0 {
		d = z
		e = t
		aP = A
		aQ = B
		aR = C
		goto y
	}
	L = h
	N = z
	O = t
	P = A
	Q = B
	R = C
d:
	b5 = m.G1
	if b5 == 0 {
		goto ad
	}
	ak = L
	al = N
	aJ = O
	bd = P
	be = Q
	bf = R
	goto q
z:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = int32(uint32(aS)>>8) & 127
	g = aT
	b = aS & 128
	f = aT - 1
	goto A
B:
	switch f {
	case 0:
		a3 = d
		aI = e
		a4 = g
		a5 = b
		a6 = f
		goto W
	case 1, 2:
		goto ae
	case 3:
		ax = d
		Y = e
		aX = g
		ay = f
		goto F
	case 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 19:
		L = h
		N = d
		O = e
		P = g
		Q = b
		R = f
		goto d
	case 6:
		q = d
		Z = e
		aY = g
		aZ = f
		goto H
	case 17:
		goto af
	case 18:
		ae = d
		r = e
		a2 = g
		aC = f
		goto O
	case 20:
		aA = d
		ad = e
		a1 = g
		aB = f
		goto M
	default:
	}
	aU = base.B2i32(g != 95)
	if g != 95 {
		L = aU
		N = d
		O = e
		P = g
		Q = b
		R = f
		goto d
	}
	if b != 0 {
		L = aU
		N = d
		O = e
		P = g
		Q = b
		R = f
		goto d
	}
	am = d
	goto e
ae:
	U = e + 32
	v = *(*int32)(unsafe.Add(a, uint32(U)))
	w = e + 28
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if G == 0 {
		goto ag
	}
	if v == 0 {
		goto ah
	}
	V = v
	H = w
	W = U
	X = G
	goto C
af:
	p = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	bF = base.B2i32(b == 0)
	if b == 0 {
		z = d
		t = p
		A = bF
		B = b
		C = f
		goto c
	}
	bG = base.B2i32(p == 0)
	if p == 0 {
		z = d
		t = p
		A = bG
		B = b
		C = f
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = bH | 128
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	z = d
	t = p
	A = aV
	B = b
	C = f
	goto c
ag:
	if v != 0 {
		l = v
		n = w
		i = U
		k = b
		o = G
		goto a
	}
	L = h
	N = v
	O = w
	P = U
	Q = b
	R = G
	goto d
ah:
	l = v
	n = w
	i = w
	k = b
	o = G
	goto a
D:
	m.StepsLeft = c - 1
	Fn7872(m, h, H)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		an = h
		ao = V
		ap = H
		aq = W
		ar = b
		as = X
		at = 0
		goto b
	}
	goto E
G:
	l = ax
	n = Y
	i = Y + 28
	k = b
	o = ay
	goto a
I:
	az = Z + 32
	x = *(*int32)(unsafe.Add(a, uint32(az)))
	aa = Z + 28
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bN == 0 {
		goto ai
	}
	if x == 0 {
		goto aj
	}
	I = aa
	ab = az
	ac = x
	goto J
ai:
	bO = base.B2i32(x == 0)
	if x == 0 {
		am = q
		goto e
	}
	l = q
	n = bO
	i = az
	k = b
	o = x
	goto a
aj:
	l = q
	n = aa
	i = aa
	k = b
	o = x
	goto a
K:
	m.StepsLeft = c - 1
	Fn7872(m, h, I)
	a = m.M
	c = m.StepsLeft
	a0 = 1
	bQ = m.G1
	if bQ == a0 {
		an = h
		ao = q
		ap = I
		aq = ab
		ar = b
		as = ac
		at = a0
		goto b
	}
	goto L
N:
	l = aA
	n = ad
	i = ad + 24
	k = b
	o = aB
	goto a
P:
	bU = *(*int32)(unsafe.Add(a, uint32(r+32)))
	aD = base.B2i32(bU == 0)
	goto Q
R:
	if aD == 0 {
		goto ak
	}
	aE = r + 28
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	af = r + 24
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 0 {
		goto al
	}
	if y == 0 {
		goto am
	}
	ah = af
	aF = aE
	aG = y
	aH = ag
	goto S
ak:
	ai = r
	s = r + 28
	J = b
	K = aC
	goto f
al:
	bW = base.B2i32(y == 0)
	if y == 0 {
		am = ae
		goto e
	}
	ai = bW
	s = aE
	J = y
	K = ag
	goto f
am:
	ai = af
	s = af
	J = y
	K = ag
	goto f
T:
	m.StepsLeft = c - 1
	Fn7872(m, h, ah)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		an = h
		ao = ae
		ap = ah
		aq = aF
		ar = aG
		as = aH
		at = 2
		goto b
	}
	goto U
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	z = s
	t = b0
	A = s
	B = J
	C = K
	goto c
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	a8 = a7
	a9 = a7 + 24
	goto Y
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto g
	}
	if aj == 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = b3 | 128
g:
	ba = i
	bb = aj
	goto aa
ab:
	bc = b4
	goto ac
ad:
	m.StepsLeft = c
	return
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(ak+204)))
	aK = b7
	goto s
t:
	m.StepsLeft = c - 1
	b9 = Fn7305(m, aK, 95, 24, 4)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		an = ak
		ao = al
		ap = aJ
		aq = aK
		ar = be
		as = bf
		at = 3
		goto b
	}
	j = b9
	goto u
v:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = bi
	*(*int64)(unsafe.Add(a, uint32(j+12))) = bi
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 24320
	cn = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(j+12))) = cn
	co = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(j+4))) = co
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cc & 32767
	*(*int32)(unsafe.Add(a, uint32(al))) = j
	bg = ak + 208
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = bh
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh + 1
	m.StepsLeft = c
	return
w:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	goto x
}
func Fn8014(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bv, bw, bx, by, bz, j, bA, bB, bC, bD, bE, bF, bG, c, g int32
	var W, X, l, Y, Z, bH, bI, bJ, bK, bL, bM, bN, n, bO, bP, aa int32
	var ab, F, ac, ad, bQ, G, bR, ae, h, o, d, r, af, bS, bT, ag int32
	var bU, bV, ah, bW, s, t, bX, bY, u, bZ, ai, b0, b1, b2, b3, b4 int32
	var aj, b5, b6, v, H, b7, b8, b9, ca, cb, cc, cd, ce, ak, cf, cg int32
	var al, ch, ci, cj, ck, cl, cm, cn, am, co, cp, cq, an, cr, ao, ap int32
	var i, cs, aq, ar, ct, cu, I, J, cv, as, at, K, cw, p, cx, au int32
	var av, aw, cy, ax, ay, az, cz, aA, aB, aC, cA, aD, aE, L, aF, N int32
	var O, aG, cB, aH, cC, aI, aJ, aK, aL, aM, aN, cD, cE, q, cF, aO int32
	var aP, aQ, cG, aR, aS, aT, cH, aU, aV, aW, cI, aX, aY, P, Q, cJ int32
	var cK, w, cL, cM, cN, cO, cP, cQ, cR, cS, x, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, aZ, c1, c2, a0, c3, c4, c5, c6, c7, c8, a1, c9, da int32
	var db, dc, dd, a2, a3, de, R, df, a4, a5, a6, S, T, dg, dh, y int32
	var di, dj, dk, dl, dm, dn, do, dp, z, dq, dr, ds, dt, du, dv, dw int32
	var dx, a7, dy, dz, a8, dA, dB, dC, dD, dE, dF, a9, dG, dH, dI, dJ int32
	var dK, ba, dL, U, dM, bb, bc, bd, be, bf, dN, dO, dP, dQ, dR, dS int32
	var dT, bg, dU, dV, V, A, dW, dX, dY, dZ, d0, d1, d2, bh, d3, d4 int32
	var bi, d5, bj, d6, d7, d8, d9, ea, eb, ec, ed, bk, ee, ef, eg, eh int32
	var ei, ej, bl, ek, bm, bn, bo, el, bp, bq, br, e, em, en, eo, bs int32
	var bt, bu, B, C, D, E, ep, eq, er, es, et, eu, k, ev, ew, ex int32
	f = 0
	bv = m.G1
	if bv == 2 {
		goto f
	}
	c = l0
	g = l1
	W = f
	X = f
	l = f
	Y = f
	Z = f
g:
	bH = m.G1
	if bH == 2 {
		goto h
	}
	n = f
i:
	bO = m.G1
	if bO == 0 {
		goto j
	}
	ae = f
	h = W
	o = X
	d = Y
	r = Z
	af = f
k:
	bS = m.G1
	if bS == 0 {
		goto l
	}
	ag = ae
m:
	bU = m.G1
	if bU == 0 {
		goto n
	}
	s = h
	t = l
o:
	bX = m.G1
	if bX == 0 {
		goto p
	}
	u = s
q:
	bZ = m.G1
	ai = 0
	if base.B2i32(bZ == ai)|base.B2i32(n == ai) != 0 {
		goto r
	}
	ao = t
s:
	ap = u
	i = ao
t:
	cs = m.G1
	if cs == 0 {
		goto u
	}
	aM = ap
	aN = i
v:
	cD = m.G1
	if cD == 0 {
		goto w
	}
	P = aM
	Q = aN
x:
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
	w = g
z:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(n == 1) != 0 {
		goto A
	}
	R = w
B:
	df = m.G1
	if df == 0 {
		goto C
	}
	a6 = R
	S = P
	T = Q
D:
	dg = m.G1
	if dg == 0 {
		goto E
	}
	y = a6
F:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(n == 2) != 0 {
		goto G
	}
	U = y
H:
	dM = m.G1
	if dM == 0 {
		goto I
	}
	bd = U
	be = S
	bf = T
J:
	dN = m.G1
	if dN == 0 {
		goto K
	}
L:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(n == 3) != 0 {
		goto M
	}
N:
	ei = m.G1
	if ei == 0 {
		goto O
	}
P:
	ej = m.G1
	if ej == 0 {
		goto Q
	}
	br = c
R:
	e = br
a:
	em = m.G1
	if em == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 28
	bz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+24))
	c = bA
	g = bB
	W = bC
	X = bG
	l = bE
	Y = bD
	Z = bF
	goto g
b:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = E
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 28
	m.StepsLeft = b
	return 0
h:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	n = bN
	goto i
j:
	bP = m.G0
	aa = 16
	ab = bP - aa
	m.G0 = ab
	F = g + 20
	ac = *(*int32)(unsafe.Add(a, uint32(g+aa)))
	ad = ac & 1
	if ad == 0 {
		goto T
	}
	G = F
U:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ae = ac
	h = F
	o = ab
	d = G
	r = bR
	af = ad
	goto k
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	G = bQ
	goto U
l:
	switch r {
	case 0:
	case 1:
		goto P
	case 2:
		P = h
		Q = l
		goto x
	case 3:
		a6 = g
		S = h
		T = l
		goto D
	default:
		bd = g
		be = h
		bf = l
		goto J
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ag = base.B2i32(bT&8 == 0)
	goto m
n:
	if ag != 0 {
		aM = h
		aN = l
		goto v
	}
	if af != 0 {
		goto V
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = bV
W:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	s = base.B2i32(bW&8 == 0)
	t = 2
	goto o
V:
	ah = h
	goto W
p:
	if s != 0 {
		ap = s
		i = t
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, _consts[83]))
	u = bY
	goto q
r:
	b0 = m.G1
	if b0 == 2 {
		goto X
	}
	v = g
	H = u
Y:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto Z
	}
	ak = 0
aa:
	if base.B2i32(b7 == 0)|base.B2i32(ak == 0) != 0 {
		goto ab
	}
	al = v
ac:
	ch = m.G1
	if ch == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cr = m.G1
	if cr == 1 {
		B = g
		C = u
		D = t
		E = 0
		goto b
	}
	ao = an
	goto s
X:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	v = b5
	H = b6
	goto Y
ae:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(am))) = v
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = H
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	an = 0
	goto c
Z:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ak = ce
	goto aa
ab:
	m.StepsLeft = b - 1
	cf = Fn10580(m, v, H, 2)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto ae
	}
	al = cf
	goto ac
ad:
	an = al
	goto c
u:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = aq & 8192
	if ar != 0 {
		goto af
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i+12)))
	cu = *(*int32)(unsafe.Add(a, uint32(i+20)))
	I = ct
	J = cu
ag:
	cv = *(*int32)(unsafe.Add(a, uint32(J)))
	as = c + cv
	at = int32(uint32(as*-862048943)>>15) | as*1520566272 ^ c
	K = int32(uint32(at*461845907)>>21) | at*967612416
	cw = *(*int32)(unsafe.Add(a, uint32(J+8)))
	p = *(*int32)(unsafe.Add(a, uint32(cw+4)))
	if p != 0 {
		goto ah
	}
	L = K
ai:
	if I < 4 {
		e = L
		goto a
	}
	aF = 12
	N = L
	O = aF
	aG = I - 3
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar != 0 {
		goto ak
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aH = cB
al:
	cC = *(*int32)(unsafe.Add(a, uint32(aH+O)))
	aI = N + cC
	aJ = int32(uint32(aI*-862048943)>>15) | aI*1520566272 ^ N
	aK = int32(uint32(aJ*461845907)>>21) | aJ*967612416
	aL = aG - 1
	if aL != 0 {
		N = aK
		O = O + 4
		aG = aL
		goto aj
	}
	e = aK
	goto a
af:
	I = int32(uint32(aq)>>15) & 127
	J = i + 12
	goto ag
ah:
	cx = *(*int32)(unsafe.Add(a, uint32(p+44)))
	au = K + cx
	av = int32(uint32(au*-862048943)>>15) | au*1520566272 ^ K
	aw = int32(uint32(av*461845907)>>21) | av*967612416
	cy = *(*int32)(unsafe.Add(a, uint32(p+48)))
	ax = aw + cy
	ay = int32(uint32(ax*-862048943)>>15) | ax*1520566272 ^ aw
	az = int32(uint32(ay*461845907)>>21) | ay*967612416
	cz = *(*int32)(unsafe.Add(a, uint32(p+52)))
	aA = az + cz
	aB = int32(uint32(aA*-862048943)>>15) | aA*1520566272 ^ az
	aC = int32(uint32(aB*461845907)>>21) | aB*967612416
	cA = *(*int32)(unsafe.Add(a, uint32(p+56)))
	aD = aC + cA
	aE = int32(uint32(aD*-862048943)>>15) | aD*1520566272 ^ aC
	L = int32(uint32(aE*461845907)>>21) | aE*967612416
	goto ai
ak:
	aH = i + aF
	goto al
w:
	cE = *(*int32)(unsafe.Add(a, uint32(d+12)))
	q = *(*int32)(unsafe.Add(a, uint32(cE+4)))
	if q == 0 {
		e = c
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(q+44)))
	aO = c + cF
	aP = int32(uint32(aO*-862048943)>>15) | aO*1520566272 ^ c
	aQ = int32(uint32(aP*461845907)>>21) | aP*967612416
	cG = *(*int32)(unsafe.Add(a, uint32(q+48)))
	aR = aQ + cG
	aS = int32(uint32(aR*-862048943)>>15) | aR*1520566272 ^ aQ
	aT = int32(uint32(aS*461845907)>>21) | aS*967612416
	cH = *(*int32)(unsafe.Add(a, uint32(q+52)))
	aU = aT + cH
	aV = int32(uint32(aU*-862048943)>>15) | aU*1520566272 ^ aT
	aW = int32(uint32(aV*461845907)>>21) | aV*967612416
	cI = *(*int32)(unsafe.Add(a, uint32(q+56)))
	aX = aW + cI
	aY = int32(uint32(aX*-862048943)>>15) | aX*1520566272 ^ aW
	e = int32(uint32(aY*461845907)>>21) | aY*967612416
	goto a
y:
	cK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	w = cK
	goto z
A:
	cM = m.G1
	if cM == 2 {
		goto am
	}
	x = w
an:
	cT = m.G1
	cU = m.G1
	if cU == 2 {
		goto ao
	}
	aZ = 0
ap:
	if base.B2i32(cT == 0)|base.B2i32(aZ == 0) != 0 {
		goto aq
	}
	a0 = x
ar:
	c3 = m.G1
	if c3 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a3 = 1
	de = m.G1
	if de == a3 {
		B = w
		C = P
		D = Q
		E = a3
		goto b
	}
	R = a2
	goto B
am:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	x = cS
	goto an
at:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + a1
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = x
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + a1
	a2 = 0
	goto d
ao:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aZ = c0
	goto ap
aq:
	m.StepsLeft = b - 1
	c1 = Fn5874(m, x, 2838)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto at
	}
	a0 = c1
	goto ar
as:
	a2 = a0
	goto d
C:
	a4 = c + R
	a5 = int32(uint32(a4*-862048943)>>15) | a4*1520566272 ^ c
	e = int32(uint32(a5*461845907)>>21) | a5*967612416
	goto a
E:
	dh = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = dh
	goto F
G:
	dj = m.G1
	if dj == 2 {
		goto au
	}
	z = y
av:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto aw
	}
	a7 = 0
ax:
	if base.B2i32(dq == 0)|base.B2i32(a7 == 0) != 0 {
		goto ay
	}
	a8 = z
az:
	dA = m.G1
	if dA == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dL = m.G1
	if dL == 1 {
		B = y
		C = S
		D = T
		E = 2
		goto b
	}
	U = ba
	goto H
au:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	z = dp
	goto av
aB:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	a9 = 4
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + a9
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = z
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + a9
	ba = 0
	goto e
aw:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	a7 = dx
	goto ax
ay:
	m.StepsLeft = b - 1
	dy = Fn5874(m, z, 2838)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aB
	}
	a8 = dy
	goto az
aA:
	ba = a8
	goto e
I:
	bb = c + U
	bc = int32(uint32(bb*-862048943)>>15) | bb*1520566272 ^ c
	e = int32(uint32(bc*461845907)>>21) | bc*967612416
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	goto L
M:
	dP = m.G1
	if dP == 2 {
		goto aC
	}
	V = 25295335
	A = o
aD:
	dW = m.G1
	if dW == 2 {
		goto aE
	}
	bh = 0
aF:
	d3 = m.G1
	if d3 == 0 {
		goto aG
	}
aH:
	d5 = m.G1
	bj = 0
	if base.B2i32(d5 == bj)|base.B2i32(bh == bj) != 0 {
		goto aI
	}
aJ:
	d7 = m.G1
	if d7 == 0 {
		goto aK
	}
aL:
	eh = m.G1
	if eh == 1 {
		B = bd
		C = be
		D = bf
		E = 3
		goto b
	}
	goto N
aC:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 8
	dT = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(bg)))
	dV = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	V = dU
	A = dV
	goto aD
aM:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = V
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = A
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	goto aL
aE:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bh = d2
	goto aF
aG:
	d4 = m.G0
	bi = d4 - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = A
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5007(m, V, A)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto aM
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ek = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	bm = c + ek
	bn = int32(uint32(bm*-862048943)>>15) | bm*1520566272 ^ c
	bo = int32(uint32(bn*461845907)>>21) | bn*967612416
	el = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	bp = bo + el
	bq = int32(uint32(bp*-862048943)>>15) | bp*1520566272 ^ bo
	br = int32(uint32(bq*461845907)>>21) | bq*967612416
	goto R
S:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if en == 0 {
		goto aN
	}
	bu = e
aO:
	m.G0 = o + 16
	m.StepsLeft = b
	return bu
aN:
	eo = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bs = e + eo
	bt = int32(uint32(bs*-862048943)>>15) | bs*1520566272 ^ e
	bu = int32(uint32(bt*461845907)>>21) | bt*967612416
	goto aO
}
func Fn8088(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY, aZ, a0, a1, e, d int32
	var ax, w, ay, x, y, a2, a3, a4, a5, a6, a7, a8, h, a9, ba, az int32
	var v, f, bb, bc, aA, aB, K, Y, g, bd, z, aC, Z, aa, ab, be int32
	var aD, bf, bg, aE, aF, bh, aG, bi, aH, L, A, B, i, bj, ac, bk int32
	var bl, bm, N, bn, ad, bo, bp, bq, br, bs, C, bt, bu, bv, bw, bx int32
	var ae, af, O, aI, aJ, by, bz, bA, bB, bC, bD, bE, aK, bF, bG, ag int32
	var aL, bH, bI, bJ, ah, ai, bK, aM, bL, bM, aN, bN, bO, bP, bQ, bR int32
	var bS, bT, D, bU, bV, bW, aO, bX, c, bY, aP, bZ, b0, aj, j, P int32
	var b1, ak, al, b2, b3, am, b4, an, E, Q, b5, ao, ap, b6, b7, aq int32
	var b8, ar, F, R, b9, as, at, ca, cb, au, cc, av, G, H, cd, ce int32
	var cf, cg, aw, I, S, ch, ci, cj, ck, J, T, U, V, W, X, cl int32
	var cm, cn, k, l, n, o, p, q, r, co, cp, cq, cr, cs, ct, t int32
	var cu, cv, cw int32
	u = 0
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	e = l0
	d = l1
	ax = u
	w = u
	ay = u
	x = u
	y = u
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	h = u
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	v = ax
	f = ay
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	K = v
	Y = w
	g = y
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	aa = Y
	ab = x
r:
	be = m.G1
	aD = 0
	if base.B2i32(be == aD)|base.B2i32(h == aD) != 0 {
		goto s
	}
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	aE = aa
	aF = ab
v:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	L = e
	A = K
	B = aE
	i = aF
x:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	N = L
B:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	c = B
D:
	bY = m.G1
	if bY == 0 {
		goto E
	}
	j = N
	P = A
F:
	b1 = m.G1
	if b1 == 0 {
		goto G
	}
	al = P
H:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	am = al
e:
	b4 = m.G1
	if b4 == 0 {
		goto K
	}
	E = d
	Q = am
L:
	b5 = m.G1
	if b5 == 0 {
		goto M
	}
	ap = Q
N:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	aq = ap
f:
	b8 = m.G1
	if b8 == 0 {
		goto Q
	}
	F = E
	R = aq
R:
	b9 = m.G1
	if b9 == 0 {
		goto S
	}
	at = R
T:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
V:
	au = at
g:
	cc = m.G1
	if cc == 0 {
		goto W
	}
	G = F
	H = au
X:
	cd = m.G1
	if cd == 0 {
		goto Y
	}
Z:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
b:
	cg = m.G1
	if cg == 0 {
		goto ab
	}
	I = j
	S = G
ac:
	ch = m.G1
	if ch == 0 {
		goto ad
	}
ae:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
c:
	ck = m.G1
	if ck == 0 {
		goto ag
	}
	J = I
	T = S
	U = H
	V = c
	W = i
	X = g
d:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 8) != 0 {
		goto ah
	}
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = aV
	d = a1
	ax = aW
	w = aX
	ay = aY
	x = aZ
	y = a0
	goto j
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = r
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 28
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
	h = a8
	goto l
m:
	ba = m.G0
	az = ba - 16
	m.G0 = az
	v = base.B2i32(e == 0)
	f = az
	goto n
o:
	if v != 0 {
		J = e
		T = d
		U = v
		V = w
		W = x
		X = y
		goto d
	}
	if e&3 != 0 {
		J = e
		T = d
		U = v
		V = w
		W = x
		X = y
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if bc&31 != 12 {
		J = e
		T = d
		U = v
		V = w
		W = x
		X = y
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aB = aA & -2
	K = aB
	Y = aB
	g = aA
	goto p
q:
	z = Y
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(z == 27854944)
	if z == 27854944 {
		aE = z
		aF = aC
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if Z != 0 {
		z = Z
		goto ak
	}
	aa = Z
	ab = aC
	goto r
s:
	m.StepsLeft = b - 1
	Fn5019(m, K, 27854944)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		k = e
		l = d
		n = K
		o = aa
		p = ab
		q = g
		r = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aG = e + 20
	if g&1 != 0 {
		goto al
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = bi
am:
	L = aH
	A = f + 4
	B = f + 8
	i = f + 12
	goto x
al:
	aH = aG
	goto am
y:
	ac = 1
	m.StepsLeft = b - 1
	Fn8101(m, L, d, i, B, A, f, ac)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == ac {
		k = L
		l = d
		n = A
		o = B
		p = i
		q = g
		r = ac
		goto a
	}
	goto z
A:
	bm = *(*int32)(unsafe.Add(a, _consts[84]))
	N = bm
	goto B
C:
	ad = 0
	bo = m.G1
	if bo == 2 {
		goto an
	}
	ae = N
	af = 20
	O = 27854944
	aI = ad
	aJ = ad
ao:
	by = m.G1
	if by == 2 {
		goto ap
	}
	aK = ad
aq:
	bF = m.G1
	if bF == 0 {
		goto ar
	}
	ah = aI
	ai = aJ
as:
	bK = m.G1
	aM = 0
	if base.B2i32(bK == aM)|base.B2i32(aK == aM) != 0 {
		goto at
	}
	aN = O
au:
	bN = m.G1
	if bN == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bX = m.G1
	if bX == 1 {
		k = N
		l = d
		n = A
		o = B
		p = i
		q = g
		r = 2
		goto a
	}
	c = aO
	goto D
an:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	bu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ae = bt
	af = bu
	O = bv
	aI = bx
	aJ = bw
	goto ao
aw:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ah
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	aO = 0
	goto h
ap:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aK = bE
	goto aq
ar:
	bG = m.G0
	ag = bG - 16
	m.G0 = ag
	m.StepsLeft = b - 1
	aL = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aL
	bH = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+328)))
	ah = bJ
	ai = ag
	goto as
at:
	m.StepsLeft = b - 1
	bL = Fn5553(m, ah, ae, af, O)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto aw
	}
	aN = bL
	goto au
av:
	m.G0 = ai + 16
	aO = aN
	goto h
E:
	aP = c + 20
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bZ&1 == 0 {
		goto ax
	}
	aj = aP
ay:
	*(*int32)(unsafe.Add(a, uint32(aj))) = d
	j = aj
	P = base.B2i32(d == 0)
	goto F
ax:
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	aj = b0
	goto ay
G:
	if P != 0 {
		am = P
		goto e
	}
	ak = d & 3
	if ak != 0 {
		am = ak
		goto e
	}
	al = ak
	goto H
I:
	m.StepsLeft = b - 1
	Fn5546(m, c, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		k = j
		l = d
		n = al
		o = c
		p = i
		q = g
		r = 3
		goto a
	}
	goto J
K:
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j+4))) = an
	E = an
	Q = base.B2i32(an == 0)
	goto L
M:
	if Q != 0 {
		aq = Q
		goto f
	}
	ao = E & 3
	if ao != 0 {
		aq = ao
		goto f
	}
	ap = ao
	goto N
O:
	m.StepsLeft = b - 1
	Fn5546(m, c, E)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		k = j
		l = E
		n = ap
		o = c
		p = i
		q = g
		r = 4
		goto a
	}
	goto P
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ar
	F = ar
	R = base.B2i32(ar == 0)
	goto R
S:
	if R != 0 {
		au = R
		goto g
	}
	as = F & 3
	if as != 0 {
		au = as
		goto g
	}
	at = as
	goto T
U:
	m.StepsLeft = b - 1
	Fn5546(m, c, F)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		k = j
		l = F
		n = at
		o = c
		p = i
		q = g
		r = 5
		goto a
	}
	goto V
W:
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = av
	G = av
	H = base.B2i32(av == 0)
	goto X
Y:
	if H != 0 {
		goto b
	}
	if G&3 != 0 {
		goto b
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5546(m, c, G)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		k = j
		l = G
		n = H
		o = c
		p = i
		q = g
		r = 6
		goto a
	}
	goto b
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = aw
	I = aw
	S = base.B2i32(aw == 0)
	goto ac
ad:
	if S != 0 {
		goto c
	}
	if I&3 != 0 {
		goto c
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5546(m, c, I)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		k = I
		l = S
		n = H
		o = c
		p = i
		q = g
		r = 7
		goto a
	}
	goto c
ag:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
ah:
	m.StepsLeft = b - 1
	Fn5020(m, J, 25281876)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		k = J
		l = T
		n = U
		o = V
		p = W
		q = X
		r = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8262(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ay, az, aA, aB, aC, d, aD, aE, aF, aG, aH, aI, aJ, e, c int32
	var C, W, X, Y, Z, aK, aL, aM, aN, aO, aP, aQ, o, aR, aS, aa int32
	var ab, aT, aU, aV, ac, ad, D, p, i, j, aW, aX, q, g, aY, ae int32
	var aZ, a0, k, a1, l, a2, a3, n, af, r, E, ag, ah, ai, aj, a4 int32
	var s, t, ak, al, am, an, ao, ap, u, aq, ar, as, at, au, av, a5 int32
	var a6, a7, v, w, x, a8, aw, a9, ba, bb, y, F, G, H, bc, z int32
	var I, J, K, bd, L, N, A, B, be, ax, bf, bg, O, P, bh, bi int32
	var Q, bj, bk, bl, bm, R, S, T, U, V, bn, bo, bp, bq, br, bs int32
	var f, bt, bu, bv int32
	h = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	e = l0
	c = l1
	C = l2
	W = h
	X = h
	Y = h
	Z = h
g:
	aK = m.G1
	if aK == 2 {
		goto h
	}
	o = h
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	D = W
	p = X
	i = Y
	j = Z
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	q = D
	g = p
m:
	aY = m.G1
	ae = 0
	if base.B2i32(aY == ae)|base.B2i32(o == ae) != 0 {
		goto n
	}
	k = i
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	v = q
	w = g
	x = k
b:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	z = e
	I = v
	J = w
	K = x
r:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	A = z
	B = I
t:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
x:
	O = A
	P = B
d:
	bh = m.G1
	if bh == 0 {
		goto y
	}
	Q = O
z:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
B:
	bl = m.G1
	if bl == 0 {
		goto C
	}
e:
	bm = m.G1
	if bm == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aD
	c = aJ
	C = aE
	W = aF
	X = aG
	Y = aH
	Z = aI
	goto g
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = V
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = j
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 28
	m.StepsLeft = b
	return
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	o = aQ
	goto i
j:
	aS = m.G0
	aa = aS - 16
	m.G0 = aa
	ab = *(*int32)(unsafe.Add(a, _consts[53]))
	if ab != 0 {
		goto F
	}
G:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+84)))
	D = ac
	p = base.B2i32(ad == 0)
	i = ad
	j = aa
	goto k
F:
	aT = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+320))) = uint8(aV)
	goto G
l:
	if p != 0 {
		v = D
		w = p
		x = i
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e+4)))
	q = aX
	g = j + 12
	goto m
n:
	m.StepsLeft = b - 1
	aZ = Fn9322(m, i, q, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		R = e
		S = q
		T = g
		U = i
		V = 0
		goto c
	}
	k = aZ
	goto o
p:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		v = l
		w = g
		x = k
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+8))))
	if a3 != 0 {
		v = l
		w = g
		x = k
		goto b
	}
	n = c + 12
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	r = 4
	E = c + 16
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(af+r))) = ag
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	ah = *(*int32)(unsafe.Add(a, uint32(l+68)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	ai = ah + r
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	*(*int32)(unsafe.Add(a, uint32(aj))) = n
	a4 = *(*int32)(unsafe.Add(a, uint32(e+r)))
	*(*int32)(unsafe.Add(a, uint32(c+r))) = a4
	*(*int32)(unsafe.Add(a, uint32(ai))) = n
	s = l + 72
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == s {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	al = 4
	am = *(*int32)(unsafe.Add(a, uint32(t+al)))
	*(*int32)(unsafe.Add(a, uint32(ak+al))) = am
	*(*int32)(unsafe.Add(a, uint32(am))) = ak
	an = t - 8
	if an == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	ao = l + 72
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if s == ap {
		goto a
	}
	u = ap
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = 4
	as = *(*int32)(unsafe.Add(a, uint32(u+ar)))
	*(*int32)(unsafe.Add(a, uint32(aq+ar))) = as
	*(*int32)(unsafe.Add(a, uint32(as))) = aq
	at = u - 8
	if at == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 1
	au = *(*int32)(unsafe.Add(a, uint32(ao)))
	if s != au {
		u = au
		goto H
	}
a:
	av = *(*int32)(unsafe.Add(a, _consts[53]))
	if av != 0 {
		goto I
	}
J:
	goto e
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(av+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+320))) = uint8(a7)
	goto J
q:
	aw = *(*int32)(unsafe.Add(a, _consts[53]))
	if aw != 0 {
		goto K
	}
L:
	y = c + 12
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	G = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F+4))) = H
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = y
	*(*int32)(unsafe.Add(a, uint32(y))) = y
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	z = base.B2i32(bc != 1)
	I = F
	J = H
	K = G
	goto r
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(ba+320))) = uint8(bb)
	goto L
s:
	if z != 0 {
		O = z
		P = I
		goto d
	}
	L = c + 8
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		O = L
		P = N
		goto d
	}
	A = L
	B = N
	goto t
u:
	m.StepsLeft = b - 1
	Fn8252(m, B)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bf = m.G1
	if bf == ax {
		R = A
		S = B
		T = J
		U = K
		V = ax
		goto c
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	goto x
y:
	m.StepsLeft = b - 1
	Fn5740(m, c, 24)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, _consts[85]))
	Q = bi
	goto z
A:
	m.StepsLeft = b - 1
	Fn4979(m, Q, 25288497, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		R = Q
		S = P
		T = J
		U = K
		V = 2
		goto c
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = j + 16
	goto E
}
func Fn8264(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bA, bB, bC, bD, bE, r, bF, bG, bH, bI, bJ, bK, bL, d, h int32
	var ai, H, aU, aV, I, bM, bN, bO, bP, bQ, bR, bS, f, bT, bU, y int32
	var J, bV, aW, aX, bW, bX, e, bY, K, bZ, g, aY, aZ, aj, a0, a1 int32
	var a2, a3, ak, al, b0, L, c, s, t, b1, b2, b3, am, b4, b5, b6 int32
	var an, N, ao, b7, a4, b8, b9, ap, a5, a6, ca, cb, a7, cc, a8, a9 int32
	var ba, C, z, aq, A, cd, O, ce, bb, cf, cg, ch, P, ci, bc, cj int32
	var D, bd, ar, as, ck, Q, at, au, av, cl, aw, ax, R, S, cm, cn int32
	var co, ay, az, cp, be, bf, aA, bg, bh, cq, bi, aB, aC, aD, aE, aF int32
	var aG, cr, cs, T, ct, cu, cv, bj, U, V, W, B, X, Y, cw, cx int32
	var E, cy, aH, cz, cA, cB, cC, cD, Z, cE, cF, cG, cH, aI, aJ, bk int32
	var aK, cI, cJ, cK, cL, cM, cN, cO, F, cP, cQ, aa, cR, bl, cS, cT int32
	var u, cU, cV, G, cW, bm, cX, cY, bn, cZ, aL, c0, ab, c1, c2, c3 int32
	var c4, c5, c6, ac, ad, ae, c7, c8, c9, da, db, dc, af, dd, de, df int32
	var bo, dg, ag, dh, aM, di, dj, dk, dl, dm, aN, dn, do, dp, v, bp int32
	var bq, dq, dr, ds, dt, du, dv, dw, br, dx, ah, aO, bs, bt, dy, aP int32
	var bu, dz, bv, bw, aQ, aR, dA, bx, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, aS, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, aT, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, by, d4, d5, d6, d7, d8, d9, ea, bz int32
	var eb, ec, ed, ee, ef, eg, eh, i, j, k, l, n, o, p, q, ei int32
	var ej, ek, el, em, en, w, eo, ep, eq int32
	_ = c2
	x = 0
	bA = m.G1
	if bA == 2 {
		goto i
	}
	d = l0
	h = l1
	ai = x
	H = x
	aU = x
	aV = x
	I = x
j:
	bM = m.G1
	if bM == 2 {
		goto k
	}
	f = x
l:
	bT = m.G1
	if bT == 0 {
		goto m
	}
	y = aU
	J = aV
n:
	bV = m.G1
	aW = 0
	if base.B2i32(bV == aW)|base.B2i32(f == aW) != 0 {
		goto o
	}
	e = ai
p:
	bY = m.G1
	if bY != 0 {
		goto q
	}
	K = base.B2i32(e == 0)
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	L = H
	c = y
	s = K
	t = I
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	an = h
	N = e
	ao = L
v:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
	a9 = d
	ba = N
z:
	C = a9
	z = an
	aq = ba
	A = ao
d:
	cd = m.G1
	if cd != 0 {
		goto A
	}
	O = 10
B:
	ce = m.G1
	if t != 0 {
		goto C
	}
	bb = 1
D:
	if bb != 0 {
		goto E
	}
	be = C
	bf = z
	aA = O
	bg = A
	bh = t
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	bi = be
	aB = bf
	aC = aA
	aD = bg
	aE = c
	aF = s
	aG = bh
H:
	cr = m.G1
	if cr == 0 {
		goto I
	}
	T = bi
J:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
L:
	cv = m.G1
	if cv == 0 {
		goto M
	}
	bj = T
	U = aB
	V = aC
	W = aD
	B = aE
	X = aF
	Y = aG
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	E = bj
P:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
	ag = V
R:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 7) != 0 {
		goto U
	}
V:
	eh = m.G1
	if eh == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 28
	bE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = bF
	h = bL
	ai = bG
	H = bH
	aU = bI
	aV = bJ
	I = bK
	goto j
a:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = q
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 28
	m.StepsLeft = b
	return 0
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	f = bS
	goto l
m:
	bU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	y = 0
	J = bU
	goto n
o:
	aX = 0
	m.StepsLeft = b - 1
	bW = Fn8424(m, d, J, aX)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		i = d
		j = h
		k = ai
		l = H
		n = y
		o = J
		p = I
		q = aX
		goto a
	}
	e = bW
	goto p
q:
	K = J
	goto r
s:
	if K != 0 {
		bi = d
		aB = h
		aC = e
		aD = H
		aE = y
		aF = K
		aG = I
		goto H
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == e {
		ak = y
		al = 1
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = 4
	aj = g + aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aY+aZ))) = a0
	*(*int32)(unsafe.Add(a, uint32(a0))) = aY
	a1 = g - 12
	if a1 == 0 {
		ak = y
		al = 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = d + 100
	a2 = d + 104
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a3
	*(*int32)(unsafe.Add(a, uint32(a3))) = g
	*(*int32)(unsafe.Add(a, uint32(a2))) = g
	ak = a1
	al = 0
e:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	L = g
	c = ak
	s = base.B2i32(b0 != 1)
	t = al
	goto t
u:
	if s != 0 {
		C = d
		z = h
		aq = e
		A = L
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if e != b2 {
		C = d
		z = h
		aq = e
		A = L
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	am = *(*int32)(unsafe.Add(a, _consts[53]))
	if am != 0 {
		goto X
	}
Y:
	an = am
	N = b3
	ao = d - -64
	goto v
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(am+28)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b5+320))) = uint8(b6)
	goto Y
w:
	m.StepsLeft = b - 1
	Fn8425(m, d, N)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	b8 = m.G1
	if b8 == a4 {
		i = d
		j = an
		k = N
		l = ao
		n = c
		o = s
		p = t
		q = a4
		goto a
	}
	goto x
y:
	ap = *(*int32)(unsafe.Add(a, _consts[53]))
	a5 = 0
	a6 = base.B2i32(ap == a5)
	if a6 == a5 {
		goto Z
	}
	a8 = a6
aa:
	a9 = a8
	ba = ap
	goto z
Z:
	ca = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	a7 = cb + 320
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(cc)
	a8 = a7
	goto aa
A:
	O = aq
	goto B
C:
	bb = ce
	goto D
E:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 2) != 0 {
		goto ab
	}
	P = O
ac:
	ci = m.G1
	if ci == 0 {
		goto ad
	}
	Q = C
	at = z
	au = A
	av = t
ae:
	cl = m.G1
	if cl == 0 {
		goto af
	}
	R = Q
	S = au
ag:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 3) != 0 {
		goto ah
	}
ai:
	co = m.G1
	if co == 0 {
		goto aj
	}
ak:
	ay = R
	az = S
f:
	cp = m.G1
	if cp == 0 {
		goto al
	}
am:
	be = ay
	bf = at
	aA = P
	bg = az
	bh = av
	goto F
ab:
	m.StepsLeft = b - 1
	cg = Fn8313(m, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		i = C
		j = z
		k = O
		l = A
		n = c
		o = s
		p = t
		q = 2
		goto a
	}
	P = cg
	goto ac
ad:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	cj = base.B2i32(bc == 1)
	if bc == 1 {
		bj = cj
		U = z
		V = P
		W = A
		B = c
		X = s
		Y = t
		goto N
	}
	D = c + 12
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = c + 16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = as
	*(*int32)(unsafe.Add(a, uint32(as))) = bd
	*(*int32)(unsafe.Add(a, uint32(ar))) = D
	*(*int32)(unsafe.Add(a, uint32(D))) = D
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	Q = base.B2i32(ck != 1)
	at = as
	au = D
	av = ar
	goto ae
af:
	if Q != 0 {
		ay = Q
		az = au
		goto f
	}
	aw = c + 8
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		ay = ax
		az = aw
		goto f
	}
	R = ax
	S = aw
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn8252(m, R)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		i = R
		j = at
		k = P
		l = S
		n = c
		o = s
		p = av
		q = 3
		goto a
	}
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5740(m, c, 24)
	a = m.M
	b = m.StepsLeft
	goto am
G:
	m.StepsLeft = b
	return aA
I:
	cs = *(*int32)(unsafe.Add(a, _consts[85]))
	T = cs
	goto J
K:
	m.StepsLeft = b - 1
	Fn4979(m, T, 25288497, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		i = T
		j = aB
		k = aC
		l = aD
		n = aE
		o = aF
		p = aG
		q = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cx = *(*int32)(unsafe.Add(a, uint32(B)))
	E = cx
	goto P
Q:
	aH = 0
	cz = m.G1
	if cz == 2 {
		goto an
	}
	aI = V
	aJ = E
	bk = aH
	aK = aH
ao:
	cI = m.G1
	if cI == 2 {
		goto ap
	}
	F = aH
aq:
	cP = m.G1
	if cP == 0 {
		goto ar
	}
	aa = bk
as:
	cR = m.G1
	bl = 0
	if base.B2i32(cR == bl)|base.B2i32(F == bl) != 0 {
		goto at
	}
	u = aK
au:
	cU = m.G1
	if cU == 0 {
		goto av
	}
	G = aa
aw:
	cW = m.G1
	if G != 0 {
		goto ax
	}
	bm = 1
ay:
	if bm != 0 {
		goto az
	}
	ab = G
aA:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(F == 2) != 0 {
		goto aB
	}
aC:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(F == 3) != 0 {
		goto aD
	}
aE:
	c6 = m.G1
	if c6 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dg = m.G1
	if dg == 1 {
		i = E
		j = U
		k = V
		l = W
		n = B
		o = X
		p = Y
		q = 5
		goto a
	}
	ag = bo
	goto R
an:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 16
	cD = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	cF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aI = cE
	aJ = cH
	bk = cF
	aK = cG
	goto ao
b:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = ae
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aI
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ad
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	bo = 0
	goto g
ap:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	F = cO
	goto aq
ar:
	cQ = *(*int32)(unsafe.Add(a, _consts[86]))
	aa = cQ
	goto as
at:
	m.StepsLeft = b - 1
	cS = Fn5025(m, aa, 25344288, 24)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		ac = aa
		ad = aK
		ae = 0
		goto b
	}
	u = cS
	goto au
av:
	cV = *(*int32)(unsafe.Add(a, _consts[87]))
	G = cV
	goto aw
ax:
	bm = cW
	goto ay
az:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(F == 1) != 0 {
		goto aG
	}
	aL = G
aH:
	c0 = m.G1
	if c0 == 0 {
		goto aI
	}
aJ:
	ab = aL
	goto aA
aG:
	m.StepsLeft = b - 1
	cY = Fn9884(m, 25209565, 7)
	a = m.M
	b = m.StepsLeft
	bn = 1
	cZ = m.G1
	if cZ == bn {
		ac = G
		ad = u
		ae = bn
		goto b
	}
	aL = cY
	goto aH
aI:
	*(*int32)(unsafe.Add(a, _consts[87])) = aL
	goto aJ
aB:
	m.StepsLeft = b - 1
	c2 = Fn10599(m, u, ab, aJ)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		ac = ab
		ad = u
		ae = 2
		goto b
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5172(m, 0, u, aI)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		ac = ab
		ad = u
		ae = 3
		goto b
	}
	goto aE
aF:
	bo = u
	goto g
S:
	aM = 0
	di = m.G1
	if di == 2 {
		goto aK
	}
	v = B
	bp = aM
	bq = aM
aL:
	dq = m.G1
	if dq == 2 {
		goto aM
	}
	br = aM
aN:
	dx = m.G1
	if dx == 0 {
		goto aO
	}
	aP = bp
	bu = bq
aP:
	dz = m.G1
	if dz == 0 {
		goto aQ
	}
	aQ = aP
	aR = bu
aR:
	dA = m.G1
	bx = 0
	if base.B2i32(dA == bx)|base.B2i32(br == bx) != 0 {
		goto aS
	}
aT:
	dC = m.G1
	if dC == 0 {
		goto aU
	}
c:
	dD = m.G1
	if dD == 0 {
		goto aV
	}
h:
	dN = m.G1
	if dN == 1 {
		i = E
		j = U
		k = ag
		l = W
		n = B
		o = X
		p = Y
		q = 6
		goto a
	}
	goto T
aK:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(aN)))
	do = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	v = dn
	bp = do
	bq = dp
	goto aL
aW:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = v
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 12
	goto h
aM:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	br = dw
	goto aN
aO:
	ah = v + 12
	aO = *(*int32)(unsafe.Add(a, uint32(ah)))
	bs = v + 16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = bt
	*(*int32)(unsafe.Add(a, uint32(bt))) = aO
	*(*int32)(unsafe.Add(a, uint32(bs))) = ah
	*(*int32)(unsafe.Add(a, uint32(ah))) = ah
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(v+21))))
	aP = base.B2i32(dy != 1)
	bu = aO
	goto aP
aQ:
	if aP != 0 {
		goto c
	}
	bv = v + 8
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw == 0 {
		goto c
	}
	aQ = bv
	aR = bw
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn8252(m, aR)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aW
	}
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	goto c
aV:
	m.StepsLeft = b - 1
	Fn5740(m, v, 24)
	a = m.M
	b = m.StepsLeft
	goto h
U:
	dP = m.G1
	if dP == 2 {
		goto aX
	}
	aT = ag
aY:
	dW = m.G1
	dX = m.G1
	if dX == 2 {
		goto aZ
	}
	by = 0
a0:
	if base.B2i32(dW == 0)|base.B2i32(by == 0) != 0 {
		goto a1
	}
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
a4:
	eg = m.G1
	if eg == 1 {
		i = E
		j = U
		k = ag
		l = W
		n = B
		o = X
		p = Y
		q = 7
		goto a
	}
	goto V
aX:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	aT = dV
	goto aY
a5:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + bz
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aT
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + bz
	goto a4
aZ:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	by = d3
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5174(m, aT, 6, 10)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto a5
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8609(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bx, by, bz, bA, bB, u, bC, bD, bE, bF, bG, bH, c, f, aL int32
	var v, aM, J, bI, bJ, bK, bL, bM, bN, bO, g, bP, bQ, aN, al, h int32
	var bR, bS, aO, aP, aQ, K, bT, aR, am, bU, bV, bW, bX, bY, an, bZ int32
	var b0, b1, w, aS, ao, b2, b3, b4, b5, b6, b7, b8, ap, b9, L, ca int32
	var aT, aq, aU, aV, ar, as, cb, aW, cc, cd, at, ce, x, aX, cf, y int32
	var au, cg, ch, ci, cj, aY, ck, aZ, N, cl, a0, a1, a2, a3, cm, cn int32
	var co, cp, cq, cr, av, cs, ct, cu, O, cv, aw, cw, P, D, cx, cy int32
	var Q, cz, a4, cA, a5, cB, a6, a7, j, cC, E, ax, k, cD, R, cE int32
	var a8, cF, cG, z, cH, ay, cI, cJ, a9, ba, bb, az, cK, aA, cL, cM int32
	var cN, cO, cP, S, cQ, cR, cS, cT, A, t, bc, bd, cU, cV, cW, cX int32
	var cY, cZ, c0, F, c1, c2, be, i, T, c3, bf, c4, bg, c5, c6, aB int32
	var c7, l, c8, G, c9, da, db, dc, bh, dd, aC, de, H, df, U, V int32
	var dg, bi, dh, di, dj, dk, W, dl, bj, dm, dn, bk, aD, do, X, Y int32
	var Z, aa, dp, dq, dr, ds, dt, du, ab, dv, dw, dx, bl, dy, aE, dz int32
	var I, dA, dB, bm, dC, dD, bn, d, e, dE, aF, dF, dG, bo, dH, bp int32
	var bq, br, aG, aH, dI, dJ, dK, ac, dL, bs, ad, dM, dN, dO, ae, dP int32
	var bt, bu, af, dQ, dR, dS, aI, dT, ag, ah, dU, ai, aj, dV, dW, dX int32
	var dY, dZ, d0, ak, aJ, aK, d1, d2, d3, bv, bw, d4, n, o, p, q int32
	var r, s, d5, d6, d7, d8, d9, ea, B, eb, ec, ed int32
	C = 0
	bx = m.G1
	if bx == 2 {
		goto p
	}
	c = l0
	f = l1
	aL = C
	v = C
	aM = C
	J = C
q:
	bI = m.G1
	if bI == 2 {
		goto r
	}
	g = C
s:
	bP = m.G1
	if bP == 0 {
		goto t
	}
	al = aL
	h = aM
u:
	bR = m.G1
	if bR|al == 0 {
		goto v
	}
	K = al
w:
	bT = m.G1
	aR = 0
	if base.B2i32(bT == aR)|base.B2i32(g == aR) != 0 {
		goto x
	}
	aw = v
y:
	cw = m.G1
	if cw == 0 {
		a7 = K
		j = aw
		goto z
	}
	P = K
	D = aw
d:
	cx = m.G1
	if cx == 0 {
		goto A
	}
	Q = P
B:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	a6 = D
D:
	a7 = Q
	j = a6
z:
	cC = m.G1
	if cC == 0 {
		goto E
	}
	E = f
	ax = a7
	k = J
F:
	cD = m.G1
	if cD == 0 {
		goto G
	}
	R = ax
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	z = E
J:
	cH = m.G1
	if cH == 0 {
		goto K
	}
	ay = R
L:
	cI = m.G1
	if cI|ay == 0 {
		goto M
	}
	az = ay
N:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	aE = az
P:
	dz = m.G1
	if dz == 0 {
		d = z
		e = aE
		goto e
	}
	I = aE
f:
	dA = m.G1
	if dA == 0 {
		goto Q
	}
R:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	bn = I
T:
	d = z
	e = bn
e:
	dE = m.G1
	if dE != 0 {
		goto U
	}
	aF = base.B2i32(d&1 == 0)
V:
	dF = m.G1
	if dF == 0 {
		goto W
	}
	aH = aF
X:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
	ac = aH
Z:
	dL = m.G1
	if dL == 0 {
		goto aa
	}
	ad = ac
j:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
	ae = ad
ac:
	dP = m.G1
	if dP == 0 {
		goto ad
	}
	bu = ae
ae:
	af = bu
k:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(g == 7) != 0 {
		goto af
	}
	aI = c
ag:
	dT = m.G1
	if dT == 0 {
		bw = aI
		goto ah
	}
	ag = aI
	ah = af
g:
	dU = m.G1
	if dU == 0 {
		goto ai
	}
	ai = ag
	aj = ah
aj:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(g == 8) != 0 {
		goto ak
	}
al:
	dX = m.G1
	if dX == 0 {
		goto am
	}
	ak = ai
	aJ = d
	aK = e
an:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(g == 9) != 0 {
		goto ao
	}
	bv = ak
ap:
	bw = bv
ah:
	d4 = m.G1
	if d4 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 24
	bB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bC
	f = bH
	aL = bD
	v = bE
	aM = bF
	J = bG
	goto q
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = s
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = r
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 24
	m.StepsLeft = b
	return 0
r:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	g = bO
	goto s
t:
	bQ = m.G0
	aN = bQ - 32
	m.G0 = aN
	al = f & 1
	h = aN
	goto u
v:
	bS = base.B2i32(f == 0)
	if f == 0 {
		P = bS
		D = v
		goto d
	}
	aO = f & 2
	if aO != 0 {
		P = aO
		D = v
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = base.B2i32(aP&31 != 10)
	if aP&31 != 10 {
		P = aQ
		D = v
		goto d
	}
	K = aQ
	goto w
x:
	am = 0
	bU = m.G1
	if bU == 2 {
		goto ar
	}
	w = f
	aS = am
	ao = am
as:
	b2 = m.G1
	if b2 == 2 {
		goto at
	}
	ap = am
au:
	b9 = m.G1
	if b9 != 0 {
		goto av
	}
	L = base.B2i32(w&1 == 0)
aw:
	ca = m.G1
	if ca == 0 {
		goto ax
	}
	ar = w
	as = L
ay:
	cb = m.G1
	aW = 0
	if base.B2i32(cb == aW)|base.B2i32(ap == aW) != 0 {
		goto az
	}
	at = ar
aA:
	ce = m.G1
	if ce == 0 {
		goto aB
	}
	x = at
	aX = as
aC:
	cf = m.G1
	if cf == 0 {
		goto aD
	}
	y = aX
	au = ao
aE:
	cg = m.G1
	if cg == 0 {
		goto aF
	}
aG:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(ap == 1) != 0 {
		goto aH
	}
	aZ = y
aI:
	N = aZ
h:
	cl = m.G1
	if cl == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cv = m.G1
	if cv == 1 {
		n = c
		o = f
		p = K
		q = v
		r = J
		s = 0
		goto a
	}
	aw = O
	goto y
ar:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 12
	bY = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(an)))
	b0 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	w = bZ
	aS = b1
	ao = b0
	goto as
l:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = a3
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a0
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a2
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 12
	O = 0
	goto b
at:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	ap = b8
	goto au
av:
	L = aS
	goto aw
ax:
	if L != 0 {
		x = w
		aX = L
		goto aC
	}
	aT = w >> 31
	aq = w>>1 ^ aT - aT
	aU = base.B2i32(1073741823 < uint32(aq))
	if aU != 0 {
		ar = aq
		as = aU
		goto ay
	}
	aV = 1
	O = aq<<(uint(aV)%32) | aV
	goto b
az:
	m.StepsLeft = b - 1
	cc = Fn4138(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		a0 = ar
		a1 = as
		a2 = ao
		a3 = 0
		goto l
	}
	at = cc
	goto aA
aB:
	O = at
	goto b
aD:
	y = 2
	au = base.B2i32(x == 0)
	goto aE
aF:
	if au != 0 {
		N = y
		goto h
	}
	if x&2 != 0 {
		N = y
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(x)))
	if ch&31 != 10 {
		N = y
		goto h
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	cj = Fn4223(m, x)
	a = m.M
	b = m.StepsLeft
	aY = 1
	ck = m.G1
	if ck == aY {
		a0 = x
		a1 = y
		a2 = au
		a3 = aY
		goto l
	}
	aZ = cj
	goto aI
aJ:
	O = N
	goto b
A:
	cy = *(*int32)(unsafe.Add(a, _consts[88]))
	Q = cy
	goto B
C:
	a4 = 0
	m.StepsLeft = b - 1
	cA = Fn10772(m, f, Q, a4, a4)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cB = m.G1
	if cB == a5 {
		n = c
		o = f
		p = Q
		q = D
		r = J
		s = a5
		goto a
	}
	a6 = cA
	goto D
E:
	E = c
	ax = c
	k = base.B2i32(j == 1)
	goto F
G:
	if k != 0 {
		d = E
		e = ax
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j
	R = h + 16
	goto H
I:
	a8 = 1
	m.StepsLeft = b - 1
	cF = Fn10772(m, E, 45, a8, R)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == a8 {
		n = c
		o = E
		p = R
		q = j
		r = k
		s = 2
		goto a
	}
	z = cF
	goto J
K:
	if c != 1 {
		ay = c & 1
		goto L
	}
	d = z
	e = j
	goto e
M:
	cJ = base.B2i32(c == 0)
	if c == 0 {
		I = cJ
		goto f
	}
	a9 = c & 2
	if a9 != 0 {
		I = a9
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = base.B2i32(ba&31 != 10)
	if ba&31 != 10 {
		I = bb
		goto f
	}
	az = bb
	goto N
O:
	aA = 0
	cL = m.G1
	if cL == 2 {
		goto aK
	}
	A = c
	t = j
	bc = aA
	bd = aA
aL:
	cU = m.G1
	if cU == 2 {
		goto aM
	}
	F = aA
aN:
	c1 = m.G1
	if c1 == 0 {
		goto aO
	}
	i = bc
	T = bd
aP:
	c3 = m.G1
	if T != 0 {
		goto aQ
	}
	bf = 1
aR:
	if bf != 0 {
		goto aS
	}
	l = A
aT:
	c8 = m.G1
	if c8 != 0 {
		goto aU
	}
	G = base.B2i32(l == 0)
aV:
	c9 = m.G1
	if c9 == 0 {
		goto aW
	}
aX:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(F == 1) != 0 {
		goto aY
	}
	aC = l
aZ:
	de = m.G1
	if de == 0 {
		aD = aC
		goto m
	}
	H = aC
i:
	df = m.G1
	if df == 0 {
		goto a0
	}
	U = H
	V = t
a1:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(F == 2) != 0 {
		goto a2
	}
a3:
	di = m.G1
	if di == 0 {
		goto a4
	}
	W = U
a5:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(F == 3) != 0 {
		goto a6
	}
	bk = W
a7:
	aD = bk
m:
	do = m.G1
	if do == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dy = m.G1
	if dy == 1 {
		n = c
		o = z
		p = az
		q = j
		r = k
		s = 3
		goto a
	}
	aE = bl
	goto P
aK:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	cR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	A = cQ
	t = cT
	bc = cR
	bd = cS
	goto aL
c:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aa
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = X
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 16
	bl = 0
	goto n
aM:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	F = c0
	goto aN
aO:
	c2 = m.G0
	be = c2 - 16
	m.G0 = be
	i = be
	T = base.B2i32(A&1 == 0)
	goto aP
aQ:
	bf = c3
	goto aR
aS:
	c4 = m.G1
	bg = 0
	if base.B2i32(c4 == bg)|base.B2i32(F == bg) != 0 {
		goto a9
	}
	aB = A
ba:
	c7 = m.G1
	if c7 == 0 {
		aD = aB
		goto m
	}
	l = aB
	goto aT
a9:
	m.StepsLeft = b - 1
	c5 = Fn7364(m, A, t)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		X = A
		Y = t
		Z = T
		aa = 0
		goto c
	}
	aB = c5
	goto ba
aU:
	G = T
	goto aV
aW:
	if G != 0 {
		H = l
		goto i
	}
	if l&2 != 0 {
		H = l
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if da&31 != 10 {
		H = l
		goto i
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	dc = Fn4191(m, l, t)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dd = m.G1
	if dd == bh {
		X = l
		Y = t
		Z = G
		aa = bh
		goto c
	}
	aC = dc
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	U = i + 12
	V = i + 8
	goto a1
a2:
	bi = 1
	m.StepsLeft = b - 1
	Fn7325(m, U, V, bi)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == bi {
		X = U
		Y = V
		Z = G
		aa = 2
		goto c
	}
	goto a3
a4:
	dj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W = dk
	goto a5
a6:
	bj = 1
	m.StepsLeft = b - 1
	dm = Fn10772(m, W, 43, bj, i)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == bj {
		X = W
		Y = V
		Z = G
		aa = 3
		goto c
	}
	bk = dm
	goto a7
a8:
	m.G0 = i + 16
	bl = aD
	goto n
Q:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	goto R
S:
	bm = 1
	m.StepsLeft = b - 1
	dC = Fn10772(m, c, 43, bm, h)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == bm {
		n = c
		o = z
		p = I
		q = j
		r = k
		s = 4
		goto a
	}
	bn = dC
	goto T
U:
	aF = j
	goto V
W:
	if aF == 0 {
		goto bb
	}
	dH = base.B2i32(d == 0)
	if d == 0 {
		aG = dH
		goto o
	}
	bp = d & 2
	if bp != 0 {
		aG = bp
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = base.B2i32(bq&31 == 10)
	if bq&31 == 10 {
		ad = br
		goto j
	}
	aG = br
o:
	aH = aG
	goto X
bb:
	dG = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		ad = dG
		goto j
	}
	bo = base.B2i32(d == e)
	if d == e {
		af = bo
		goto k
	}
	ag = c
	ah = bo
	goto g
Y:
	m.StepsLeft = b - 1
	dJ = Fn8610(m, d, e)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		n = c
		o = d
		p = e
		q = aH
		r = k
		s = 5
		goto a
	}
	ac = dJ
	goto Z
aa:
	bs = base.B2i32(ac == 0)
	if ac == 0 {
		ag = c
		ah = bs
		goto g
	}
	af = bs
	goto k
ab:
	m.StepsLeft = b - 1
	dN = Fn7400(m, d, e)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		n = c
		o = d
		p = e
		q = ad
		r = k
		s = 6
		goto a
	}
	ae = dN
	goto ac
ad:
	bt = base.B2i32(ae&-3 == 0)
	if ae&-3 == 0 {
		ag = c
		ah = bt
		goto g
	}
	bu = bt
	goto ae
af:
	m.StepsLeft = b - 1
	dR = Fn8577(m, c)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		n = c
		o = d
		p = e
		q = af
		r = k
		s = 7
		goto a
	}
	aI = dR
	goto ag
ai:
	ai = h + 28
	aj = h + 24
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn8611(m, d, e, ai, aj)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		n = ai
		o = d
		p = e
		q = aj
		r = k
		s = 8
		goto a
	}
	goto al
am:
	dY = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	d0 = *(*int32)(unsafe.Add(a, _consts[89]))
	ak = d0
	aJ = dY
	aK = dZ
	goto an
ao:
	m.StepsLeft = b - 1
	d2 = Fn8556(m, ak, aJ, aK)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		n = ak
		o = aJ
		p = aK
		q = aj
		r = k
		s = 9
		goto a
	}
	bv = d2
	goto ap
aq:
	m.G0 = h + 32
	m.StepsLeft = b
	return bw
}
func Fn8884(m *base.Module, l0 int32) int32 {
	var a int32
	if 0 <= l0 {
		goto a
	}
	switch l0 + 403 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	case 177:
		goto f
	case 178:
		goto g
	case 179:
		goto h
	case 180:
		goto i
	case 182:
		goto j
	case 183:
		goto k
	case 184:
		goto l
	case 185:
		goto m
	case 186:
		goto n
	case 187:
		goto o
	case 188:
		goto p
	case 189:
		goto q
	case 191:
		goto r
	case 192:
		goto s
	case 193:
		goto t
	case 194:
		goto u
	case 195:
		goto v
	case 197:
		goto w
	case 198:
		goto x
	case 200:
		goto y
	case 201:
		goto z
	case 202:
		goto A
	case 203:
		goto B
	case 279:
		goto C
	case 280:
		goto D
	case 281:
		goto E
	case 282:
		goto F
	case 284:
		goto G
	case 285:
		goto H
	case 286:
		goto I
	case 287:
		goto J
	case 289:
		goto K
	case 290:
		goto L
	case 291:
		goto M
	case 293:
		goto N
	case 294:
		goto O
	case 295:
		goto P
	case 297:
		goto Q
	case 298:
		goto R
	case 299:
		goto S
	case 300:
		goto T
	case 301:
		goto U
	case 303:
		goto V
	case 373:
		goto W
	case 382:
		goto X
	case 387:
		goto Y
	case 388:
		goto Z
	case 389:
		goto aa
	case 390:
		goto ab
	case 391:
		goto ac
	case 392:
		goto ad
	case 397:
		goto ae
	case 398:
		goto af
	case 401:
		goto ag
	case 402:
		a = 25247485
		goto ah
	}
	a = 25275549
ah:
	return a
a:
	return 0
b:
	return 25194589
c:
	return 25231598
d:
	return 25257032
e:
	return 25256841
t:
	return 25291801
f:
	return 25237751
g:
	return 25244531
h:
	return 25188135
i:
	return 25165887
j:
	return 25233086
k:
	return 25239260
l:
	return 25330890
m:
	return 25279431
n:
	return 25279462
o:
	return 25330834
p:
	return 25330866
q:
	return 25166243
r:
	return 25257007
s:
	return 25190701
u:
	return 25357138
v:
	return 25267316
w:
	return 25249830
x:
	return 25291884
y:
	return 25192350
z:
	return 25273256
A:
	return 25273224
B:
	return 25219541
C:
	return 25227140
D:
	return 25165852
E:
	return 25282270
F:
	return 25264840
G:
	return 25227845
H:
	return 25221459
I:
	return 25196535
J:
	return 25196507
K:
	return 25284722
L:
	return 25291514
M:
	return 25192113
N:
	return 25273957
O:
	return 25171560
P:
	return 25171588
Q:
	return 25238250
R:
	return 25299559
S:
	return 25265355
T:
	return 25192153
U:
	return 25192096
V:
	return 25280379
W:
	return 25179661
X:
	return 25184711
Y:
	return 25214736
Z:
	return 25214713
aa:
	return 25355839
ab:
	return 25355865
ac:
	return 25355800
ad:
	return 25355772
ae:
	return 25355818
af:
	return 25167778
ag:
	return 25230879
}
func Fn9093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bU, bV, bW, bX, bY, e, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, h, z, A, aO, aP, aQ, aR, aS, aT, aU, b9, ca, cb, cc, cd int32
	var ce, cf, i, cg, ch, d, ci, aj, ak, cj, ck, E, cl, al, aV, aW int32
	var aX, am, cm, cn, aY, co, an, c, k, ao, O, F, l, ap, cp, aZ int32
	var cq, cr, n, cs, ct, a0, cu, cv, cw, cx, cy, a1, cz, cA, P, a2 int32
	var cB, cC, aq, cD, cE, cF, cG, cH, cI, cJ, cK, a3, cL, cM, a4, cN int32
	var cO, cP, cQ, cR, cS, cT, a5, cU, cV, cW, a6, a7, cX, j, cY, a8 int32
	var a9, cZ, Q, R, ar, as, c0, ba, c1, c2, at, c3, c4, c5, au, S int32
	var T, U, c6, c7, G, c8, H, c9, da, db, dc, dd, V, de, df, dg int32
	var dh, I, bb, bc, bd, di, dj, dk, dl, dm, dn, do, be, dp, dq, bf int32
	var bg, bh, bi, dr, bj, bk, bl, ds, dt, du, av, bm, aw, ax, ay, bn int32
	var bo, az, dv, bp, dw, dx, dy, dz, dA, dB, dC, dD, W, dE, dF, dG int32
	var bq, dH, aA, dI, dJ, dK, X, Y, dL, J, dM, dN, dO, dP, dQ, B int32
	var dR, dS, dT, dU, dV, dW, C, K, br, bs, bt, bu, dX, dY, dZ, d0 int32
	var d1, d2, d3, aB, d4, bv, bw, aC, bx, Z, by, L, d5, d6, d7, aa int32
	var d8, d9, ea, ab, eb, ec, ac, ed, bz, bA, ee, ef, bB, eg, bC, bD int32
	var eh, bE, ei, ej, ek, bF, ad, el, em, bG, bH, en, eo, ep, eq, er int32
	var es, D, et, eu, ev, ew, bI, aD, ae, aE, o, af, aF, ex, ey, aG int32
	var ez, bJ, aH, aI, bK, eA, N, eB, eC, ag, eD, eE, bL, eF, eG, aJ int32
	var p, eH, eI, bM, eJ, ah, aK, eK, eL, ai, eM, eN, eO, bN, eP, bO int32
	var aL, eQ, eR, eS, eT, eU, eV, eW, eX, aM, eY, eZ, e0, e1, e2, e3 int32
	var e4, bP, e5, bQ, e6, aN, e7, bR, bS, e8, e9, fa, fb, fc, fd, fe int32
	var bT, ff, fg, fh, fi, fj, fk, fl, q, r, s, t, u, v, w, x int32
	var y, fm, fn, fo, fp, fq, fr, f, fs, ft, fu int32
	_, _ = ee, eN
	g = 0
	bU = m.G1
	if bU == 2 {
		goto h
	}
	h = l0
	z = l1
	A = l2
	aO = g
	aP = g
	aQ = g
	aR = g
	aS = g
	aT = g
	aU = g
i:
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	i = g
k:
	cg = m.G1
	if cg == 0 {
		goto l
	}
	c = aO
	k = aP
	ao = aQ
	O = aR
	F = aS
	l = aT
	ap = aU
m:
	cp = m.G1
	aZ = 0
	if base.B2i32(cp == aZ)|base.B2i32(i == aZ) != 0 {
		goto n
	}
	n = ao
o:
	cs = m.G1
	if cs == 0 {
		goto p
	}
q:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	j = O
s:
	cY = m.G1
	if cY == 0 {
		goto t
	}
	Q = z
	R = A
	ar = n
	as = F
u:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	at = R
w:
	c3 = m.G1
	if c3 == 0 {
		goto x
	}
	au = Q
	S = at
	T = ar
	U = as
y:
	c6 = m.G1
	if c6 == 0 {
		goto z
	}
	G = k
A:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	aA = au
C:
	dI = m.G1
	if dI == 0 {
		goto D
	}
	X = h
	Y = l
E:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(i == 4) != 0 {
		goto F
	}
G:
	bI = X
	aD = aA
	ae = S
	aE = G
	o = T
	af = U
	aF = Y
H:
	ex = m.G1
	if ex == 0 {
		goto I
	}
	aJ = bI
	p = aE
J:
	eH = m.G1
	if eH == 0 {
		goto K
	}
	ah = aJ
	aK = aD
L:
	eK = m.G1
	if eK == 0 {
		goto M
	}
	ai = ah
N:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(i == 5) != 0 {
		goto O
	}
P:
	bN = ai
Q:
	eP = m.G1
	if eP == 0 {
		goto R
	}
	bO = bN
	aL = aK
S:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(i == 6) != 0 {
		goto T
	}
U:
	fl = m.G1
	if fl == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 40
	bY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = bZ
	z = b8
	A = b0
	aO = b1
	aP = b2
	aQ = b3
	aR = b4
	aS = b5
	aT = b6
	aU = b7
	goto i
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = y
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ap
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 40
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
	i = cf
	goto k
l:
	ch = m.G0
	d = ch - 48
	m.G0 = d
	ci = *(*int32)(unsafe.Add(a, _consts[48]))
	aj = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aj
	ak = aj + 20
	cj = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ck | 2
	E = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cl = *(*int32)(unsafe.Add(a, uint32(E+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cl
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10
	al = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = al
	aV = 12
	aW = *(*int32)(unsafe.Add(a, uint32(E+aV)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(E+28)))
	am = *(*int32)(unsafe.Add(a, uint32(aX+16)))
	cm = *(*int32)(unsafe.Add(a, uint32(am+44)))
	cn = *(*int32)(unsafe.Add(a, uint32(aX+aV)))
	aY = base.B2i32(cm != cn)
	if aY == al {
		goto W
	}
	an = al
X:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = an
	c = d
	k = E
	ao = an
	O = aY
	F = aW
	l = am
	ap = ci
	goto m
W:
	co = *(*int32)(unsafe.Add(a, uint32(am+48)))
	an = co
	goto X
n:
	m.StepsLeft = b - 1
	cq = Fn5715(m, 98328)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		q = h
		r = z
		s = A
		t = k
		u = ao
		v = O
		w = F
		x = l
		y = 0
		goto a
	}
	n = cq
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	goto q
r:
	a0 = 0
	cu = m.G1
	if cu == 2 {
		goto Y
	}
	P = n
	a2 = a0
Z:
	cB = m.G0
	cC = m.G1
	if cC != 0 {
		goto aa
	}
	aq = cB
ab:
	cD = m.G1
	cE = m.G1
	if cE == 2 {
		goto ac
	}
	a3 = a0
ad:
	if base.B2i32(cD == 0)|base.B2i32(a3 == 0) != 0 {
		goto ae
	}
	a4 = P
af:
	cN = m.G1
	if cN == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = 1
	cX = m.G1
	if cX == a7 {
		q = h
		r = z
		s = A
		t = k
		u = n
		v = O
		w = F
		x = l
		y = a7
		goto a
	}
	j = a6
	goto s
ah:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = P
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = aq
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 8
	a6 = 0
	goto e
Y:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(a1)))
	cA = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	P = cz
	a2 = cA
	goto Z
aa:
	aq = a2
	goto ab
ac:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a3 = cK
	goto ad
ae:
	m.StepsLeft = b - 1
	cL = Fn12298(m, P)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto ah
	}
	a4 = cL
	goto af
ag:
	m.G0 = aq
	a6 = a4
	goto e
t:
	if j != 0 {
		au = z
		S = A
		T = n
		U = F
		goto y
	}
	a8 = k + 12
	a9 = c + 8
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	cZ = *(*int32)(unsafe.Add(a, _consts[90]))
	Q = 0
	R = cZ
	ar = a8
	as = a9
	goto u
v:
	ba = 2
	m.StepsLeft = b - 1
	c1 = Fn10772(m, h, R, ba, c)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		q = h
		r = Q
		s = R
		t = k
		u = ar
		v = j
		w = as
		x = l
		y = ba
		goto a
	}
	at = c1
	goto w
x:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = h
	aD = Q
	ae = at
	aE = k
	o = c4
	af = c5
	aF = l
	goto H
z:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = c7
	goto A
B:
	H = 0
	c9 = m.G1
	if c9 == 2 {
		goto ai
	}
	I = G
	bb = H
	bc = H
	bd = H
aj:
	di = m.G1
	if di == 2 {
		goto ak
	}
	be = H
al:
	dp = m.G1
	dq = m.G1
	if dq != 0 {
		goto am
	}
	bf = 12
	bg = *(*int32)(unsafe.Add(a, uint32(I+bf)))
	bh = 16
	bi = bg + bh
	dr = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(I+28)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+bh)))
	ds = *(*int32)(unsafe.Add(a, uint32(bl+44)))
	dt = *(*int32)(unsafe.Add(a, uint32(bk+bf)))
	if ds == dt {
		goto an
	}
	av = bj
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(bg+20)))
	aw = dr
	ax = bm
	ay = av
	bn = base.B2i32(av == bm)
ap:
	if bn != 0 {
		goto aq
	}
	bo = 1
ar:
	az = 0
	dv = m.G1
	if base.B2i32(dv == az)|base.B2i32(be == az) != 0 {
		goto as
	}
	bp = az
at:
	if bp != 0 {
		goto au
	}
av:
	dx = m.G1
	if dx == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dH = m.G1
	if dH == 1 {
		q = h
		r = au
		s = S
		t = G
		u = T
		v = j
		w = U
		x = l
		y = 3
		goto a
	}
	aA = bq
	goto C
ai:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	df = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	I = de
	bb = dh
	bc = df
	bd = dg
	goto aj
ax:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(W))) = I
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aw
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	bq = 0
	goto f
ak:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	be = do
	goto al
am:
	aw = bb
	ax = bc
	ay = bd
	bn = H
	goto ap
an:
	du = *(*int32)(unsafe.Add(a, uint32(bl+48)))
	av = du
	goto ao
aq:
	bo = dp
	goto ar
as:
	bp = bo
	goto at
au:
	m.StepsLeft = b - 1
	Fn11382(m, I, ax, ay)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto ax
	}
	goto av
aw:
	bq = aw
	goto f
D:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	X = dK
	Y = dJ
	goto E
F:
	J = 0
	dM = m.G1
	if dM == 2 {
		goto ay
	}
	C = X
	K = Y
	br = J
	bs = J
	bt = J
	bu = J
az:
	dX = m.G1
	if dX == 2 {
		goto aA
	}
	aB = J
aB:
	d4 = m.G1
	if d4 == 0 {
		goto aC
	}
	aC = br
	bx = bt
	Z = bu
aD:
	by = bs
	L = bx
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = m.G1
	if d5 == 0 {
		goto aF
	}
	aa = by
aG:
	d8 = m.G1
	if d8 == 0 {
		goto aH
	}
	ab = aa
aI:
	eb = m.G1
	if eb == 0 {
		goto aJ
	}
	ac = ab
aK:
	ed = m.G1
	bz = 0
	if base.B2i32(ed == bz)|base.B2i32(aB == bz) != 0 {
		goto aL
	}
aM:
	bB = ac
aN:
	eg = m.G1
	if eg == 0 {
		goto aO
	}
	bD = bB
aP:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(aB == 1) != 0 {
		goto aQ
	}
aR:
	ej = m.G1
	if ej == 0 {
		goto aS
	}
	bF = L
aT:
	ad = bF
aU:
	el = m.G1
	if el == 0 {
		goto aV
	}
c:
	ew = m.G1
	if ew == 1 {
		q = X
		r = aA
		s = S
		t = G
		u = T
		v = j
		w = U
		x = Y
		y = 4
		goto a
	}
	goto G
ay:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 24
	dQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(B)))
	dS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(B)+20))
	C = dR
	K = dS
	br = dW
	bs = dT
	bt = dU
	bu = dV
	goto az
g:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bH
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aC
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 24
	goto c
aA:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aB = d3
	goto aB
aC:
	bv = C + 8
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw == K {
		goto c
	}
	aC = C + 20
	bx = bw
	Z = bv
	goto aD
aF:
	d6 = *(*int32)(unsafe.Add(a, uint32(L+16)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	aa = base.B2i32(d7&2147418113 == 1431633921)
	goto aG
aH:
	if aa != 0 {
		bD = aa
		goto aP
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(C+16)))
	ea = *(*int32)(unsafe.Add(a, uint32(aC)))
	ab = base.B2i32(d9&(ea^-1) == 0)
	goto aI
aJ:
	if ab != 0 {
		bB = ab
		goto aN
	}
	ec = *(*int32)(unsafe.Add(a, uint32(C+28)))
	ac = ec
	goto aK
aL:
	bA = 0
	m.StepsLeft = b - 1
	ee = Fn9968(m, ac, bA)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bG = ac
		bH = bA
		goto g
	}
	goto aM
aO:
	bC = L + 28
	*(*int32)(unsafe.Add(a, uint32(Z))) = bC
	ad = bC
	goto aU
aQ:
	m.StepsLeft = b - 1
	Fn10982(m)
	a = m.M
	b = m.StepsLeft
	bE = 1
	ei = m.G1
	if ei == bE {
		bG = bD
		bH = bE
		goto g
	}
	goto aR
aS:
	ek = *(*int32)(unsafe.Add(a, uint32(Z)))
	bF = ek
	goto aT
aV:
	em = base.B2i32(K != ad)
	if K != ad {
		by = em
		L = ad
		goto aE
	}
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(aE+12))) = af
	ey = m.G0
	aG = ey - 16
	m.G0 = aG
	if o == 0 {
		goto d
	}
	ez = *(*int32)(unsafe.Add(a, _consts[61]))
	if ez != 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn12630(m, o)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = aG + 16
	eE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bL = eE + 20
	eF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bL))) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aJ = bL
	p = eG
	goto J
aW:
	bJ = *(*int32)(unsafe.Add(a, _consts[57]))
	if bJ == 0 {
		goto aX
	}
	N = bJ
aY:
	if N == 0 {
		ag = N
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, _consts[78]))
	if eB != 0 {
		ag = N
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(N+328)))
	m.StepsLeft = b - 1
	Fn5640(m, eC, o)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	eD = Fn5522(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, eD, o)
	a = m.M
	b = m.StepsLeft
	goto d
aX:
	m.StepsLeft = b - 1
	aH = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aH
	aI = 0
	if aH == aI {
		ag = aI
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	if bK == 0 {
		ag = aI
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	N = eA
	goto aY
K:
	if j != 0 {
		bO = aJ
		aL = aD
		goto S
	}
	eI = *(*int32)(unsafe.Add(a, uint32(p+20)))
	bM = eI ^ -1
	eJ = *(*int32)(unsafe.Add(a, uint32(p+16)))
	ah = base.B2i32(bM&eJ == 0)
	aK = bM
	goto L
M:
	if ah != 0 {
		bN = ah
		goto Q
	}
	eL = *(*int32)(unsafe.Add(a, uint32(p+28)))
	ai = eL
	goto N
O:
	m.StepsLeft = b - 1
	eN = Fn9968(m, ai, 0)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		q = ai
		r = aK
		s = ae
		t = p
		u = o
		v = j
		w = af
		x = aF
		y = 5
		goto a
	}
	goto P
R:
	*(*int32)(unsafe.Add(a, _consts[48])) = ap
	m.G0 = c + 48
	m.StepsLeft = b
	return ae
T:
	eR = m.G1
	if eR == 2 {
		goto aZ
	}
	aM = p
a0:
	eY = m.G1
	if eY == 2 {
		goto a1
	}
	bP = 0
a2:
	e5 = m.G1
	if e5 == 0 {
		goto a3
	}
	aN = aM
a4:
	e7 = m.G1
	bR = 0
	if base.B2i32(e7 == bR)|base.B2i32(bP == bR) != 0 {
		goto a5
	}
a6:
	e9 = m.G1
	if e9 == 0 {
		goto a7
	}
a8:
	fk = m.G1
	if fk == 1 {
		q = bO
		r = aL
		s = ae
		t = p
		u = o
		v = j
		w = af
		x = aF
		y = 6
		goto a
	}
	goto U
aZ:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aM = eX
	goto a0
a9:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + bT
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = aN
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + bT
	goto a8
a1:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bP = e4
	goto a2
a3:
	bQ = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	*(*int32)(unsafe.Add(a, uint32(bQ+16))) = aL
	e6 = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	aN = e6
	goto a4
a5:
	bS = 1
	m.StepsLeft = b - 1
	Fn12299(m, aN, bS)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == bS {
		goto a9
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9148(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bk, bl, bm, bn, bo, r, bp, bq, br, bs, bt, bu, bv, c, d int32
	var P, aM, aN, g, h, bw, bx, by, bz, bA, bB, bC, e, bD, bE, ah int32
	var y, i, bF, Q, R, S, bG, aO, ai, bH, aP, bI, bJ, z, bK, T int32
	var aQ, aR, aS, aj, aT, s, t, bL, C, bM, aU, ak, al, am, bN, aV int32
	var bO, bP, aW, D, bQ, aX, bR, E, bS, aY, aZ, f, U, an, A, bT int32
	var V, ao, ap, bU, bV, bW, W, bX, a0, bY, a1, X, F, bZ, Y, b0 int32
	var b1, b2, b3, b4, G, b5, b6, b7, b8, b9, Z, u, aq, ar, as, ca int32
	var cb, cc, cd, ce, cf, cg, at, ch, a2, au, ci, a3, cj, ck, v, cl int32
	var av, cm, aw, B, ax, ay, cn, co, a4, cp, az, cq, cr, a5, a6, a7 int32
	var a8, a9, cs, ct, cu, cv, cw, cx, H, cy, cz, cA, ba, cB, bb, cC int32
	var aA, bc, cD, bd, cE, be, cF, aB, cG, cH, bf, bg, bh, bi, bj, cI int32
	var I, J, K, L, N, cJ, cK, cL, aC, aD, aE, aF, aG, cM, cN, aa int32
	var cO, cP, cQ, ab, aH, aI, aJ, aK, aL, cR, cS, cT, ac, O, ad, ae int32
	var af, ag, cU, cV, cW, j, k, l, n, o, p, q, cX, cY, cZ, c0 int32
	var c1, c2, w, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db int64
	x = 0
	bk = m.G1
	if bk == 2 {
		goto g
	}
	c = l0
	d = l1
	P = x
	aM = x
	aN = x
	g = x
	h = x
h:
	bw = m.G1
	if bw == 2 {
		goto i
	}
	e = x
j:
	bD = m.G1
	if bD == 0 {
		goto k
	}
	y = aM
	i = aN
l:
	bF = m.G1
	if bF == 0 {
		goto m
	}
	R = P
	S = y
n:
	bG = m.G1
	if S != 0 {
		goto o
	}
	aO = 1
p:
	ai = 0
	bH = m.G1
	if base.B2i32(bH == ai)|base.B2i32(e == ai) != 0 {
		goto q
	}
	aP = ai
r:
	if aP != 0 {
		goto s
	}
t:
	bJ = m.G1
	if bJ != 0 {
		goto u
	}
	z = base.B2i32(c == d)
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	aj = R
	aT = z
	s = g
	t = h
x:
	bL = m.G1
	if bL == 0 {
		goto y
	}
	al = aj
	am = aT
z:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
B:
	bP = m.G1
	if bP == 0 {
		goto C
	}
	aW = al
	D = am
D:
	bQ = m.G1
	if bQ == 0 {
		goto E
	}
	f = aW
	U = D
	an = s
	A = t
F:
	bT = m.G1
	if bT == 0 {
		goto G
	}
	ap = an
H:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
J:
	bW = m.G1
	if bW == 0 {
		goto K
	}
	W = ap
L:
	bX = m.G1
	if bX == 0 {
		goto M
	}
	X = d
	F = U
N:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
	bb = X
P:
	cC = m.G1
	if cC == 0 {
		goto Q
	}
	aB = bb
R:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
T:
	bf = aB
	bg = f
	bh = F
	bi = W
	bj = A
U:
	cI = m.G1
	if cI == 0 {
		goto V
	}
	I = bf
	J = bg
	K = bh
	L = bi
	N = bj
b:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
X:
	cL = m.G1
	if cL == 0 {
		goto Y
	}
	aC = I
	aD = J
	aE = K
	aF = L
	aG = N
Z:
	cM = m.G1
	if cM == 0 {
		goto aa
	}
	aa = c
ab:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
ad:
	cQ = m.G1
	if cQ == 0 {
		goto ae
	}
	ab = aa
	aH = aC
	aI = aD
	aJ = aE
	aK = aF
	aL = aG
af:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
ah:
	cT = m.G1
	if cT == 0 {
		goto ai
	}
	ac = ab
	O = aH
	ad = aI
	ae = aJ
	af = aK
	ag = aL
c:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
ak:
	cW = m.G1
	if cW == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 28
	bo = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	br = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bp
	d = bv
	P = bq
	aM = br
	aN = bs
	g = bt
	h = bu
	goto h
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = q
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 28
	m.StepsLeft = b
	return 0
i:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	e = bC
	goto j
k:
	bE = m.G0
	ah = bE - 32
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = d
	y = base.B2i32(c == 0)
	i = ah
	goto l
m:
	if y != 0 {
		I = d
		J = P
		K = y
		L = g
		N = h
		goto b
	}
	if c&3 != 0 {
		I = d
		J = P
		K = y
		L = g
		N = h
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&2048 != 0 {
		I = d
		J = Q
		K = y
		L = g
		N = h
		goto b
	}
	R = Q
	S = base.B2i32(Q&16415 != 16389)
	goto n
o:
	aO = bG
	goto p
q:
	aP = aO
	goto r
s:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = c
		k = d
		l = R
		n = S
		o = g
		p = h
		q = 0
		goto a
	}
	goto t
u:
	z = S
	goto v
w:
	if z != 0 {
		bf = d
		bg = R
		bh = z
		bi = g
		bj = h
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33554432 <= uint32(T) {
		aC = d
		aD = T
		aE = z
		aF = g
		aG = h
		goto Z
	}
	if T&31 != 12 {
		ab = c
		aH = d
		aI = T
		aJ = z
		aK = g
		aL = h
		goto af
	}
	aQ = c + 16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = aR & -2
	aj = aS
	aT = aQ
	s = aR
	t = aS
	goto x
y:
	C = aj
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = base.B2i32(C == 27861500)
	if C == 27861500 {
		aW = C
		D = bM
		goto D
	}
	aU = C + 52
	ak = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ak != 0 {
		C = ak
		goto am
	}
	al = ak
	am = aU
	goto z
A:
	m.StepsLeft = b - 1
	Fn5019(m, t, 27861500)
	a = m.M
	b = m.StepsLeft
	aV = 1
	bO = m.G1
	if bO == aV {
		j = c
		k = d
		l = al
		n = am
		o = s
		p = t
		q = aV
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aX = c + 20
	if s&1 == 0 {
		goto an
	}
	E = aX
ao:
	if d == 0 {
		ac = c
		O = d
		ad = E
		ae = D
		af = s
		ag = t
		goto c
	}
	if d&3 != 0 {
		ac = c
		O = d
		ad = E
		ae = D
		af = s
		ag = t
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if bS&31 != 12 {
		ac = c
		O = d
		ad = E
		ae = D
		af = s
		ag = t
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aZ = aY & -2
	f = E
	U = aZ
	an = aZ
	A = aY
	goto F
an:
	bR = *(*int32)(unsafe.Add(a, uint32(aX)))
	E = bR
	goto ao
G:
	V = an
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 27861500 {
		W = V
		goto L
	}
	ao = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if ao != 0 {
		V = ao
		goto ap
	}
	ap = ao
	goto H
I:
	m.StepsLeft = b - 1
	Fn5019(m, U, 27861500)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		j = c
		k = d
		l = f
		n = U
		o = ap
		p = A
		q = 2
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	a0 = d + 20
	if A&1 != 0 {
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = bY
ar:
	X = a1
	F = i + 4
	goto N
aq:
	a1 = a0
	goto ar
O:
	Y = 0
	b0 = m.G1
	if b0 == 2 {
		goto as
	}
	Z = F
	u = X
	aq = Y
	ar = Y
	as = Y
at:
	ca = m.G1
	if ca == 2 {
		goto au
	}
	at = Y
av:
	ch = m.G1
	if Z != 0 {
		goto aw
	}
	a2 = 1
ax:
	au = 0
	ci = m.G1
	if base.B2i32(ci == au)|base.B2i32(at == au) != 0 {
		goto ay
	}
	a3 = au
az:
	if a3 != 0 {
		goto aA
	}
	v = Z
aB:
	cl = m.G1
	if cl == 0 {
		goto aC
	}
	B = aq
	ax = ar
	ay = as
aD:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(at == 1) != 0 {
		goto aE
	}
	az = ax
aF:
	cq = m.G1
	if cq == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cB = m.G1
	if cB == 1 {
		j = c
		k = X
		l = f
		n = F
		o = W
		p = A
		q = 3
		goto a
	}
	bb = ba
	goto P
as:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 20
	b4 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)))
	b6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Z = b5
	u = b9
	aq = b6
	ar = b7
	as = b8
	goto at
e:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = a9
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = a8
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	ba = 0
	goto d
au:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	at = cg
	goto av
aw:
	a2 = ch
	goto ax
ay:
	a3 = a2
	goto az
aA:
	m.StepsLeft = b - 1
	cj = Fn5715(m, 24)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		a5 = Z
		a6 = aq
		a7 = ar
		a8 = as
		a9 = 0
		goto e
	}
	v = cj
	goto aB
aC:
	c6 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(v))) = c8
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 5 <= uint32(av) {
		goto aH
	}
	aw = 0
aI:
	B = int32(int64(int32(8)<<(uint(av)%32)) + int64(aw))
	ax = aw
	ay = v + 20
	goto aD
aH:
	cm = *(*int32)(unsafe.Add(a, uint32(av<<3)+uint32(_consts[56])))
	aw = cm << 2
	goto aI
aE:
	m.StepsLeft = b - 1
	co = Fn5715(m, B)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cp = m.G1
	if cp == a4 {
		a5 = v
		a6 = B
		a7 = ax
		a8 = ay
		a9 = a4
		goto e
	}
	az = co
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if B == 0 {
		goto f
	}
	if B == 0 {
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(u+20)))
	base.MemoryCopy(m, az, cr, B)
f:
	ba = v
	goto d
Q:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bc = int32(8) << (uint(aA) % 32)
	if 5 <= uint32(aA) {
		goto aJ
	}
	bd = bc
aK:
	cE = *(*int32)(unsafe.Add(a, uint32(f+20)))
	m.StepsLeft = b - 1
	Fn5740(m, cE, bd)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int64)(unsafe.Add(a, uint32(i)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = db
	be = i + 28
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	cF = *(*int32)(unsafe.Add(a, uint32(be)))
	aB = cF
	goto R
aJ:
	cD = *(*int32)(unsafe.Add(a, uint32(aA<<3)+uint32(_consts[56])))
	bd = int32(int64(cD<<2) + int64(bc))
	goto aK
S:
	m.StepsLeft = b - 1
	Fn5648(m, c)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		j = c
		k = aB
		l = f
		n = F
		o = W
		p = A
		q = 4
		goto a
	}
	goto T
V:
	m.G0 = i + 32
	m.StepsLeft = b
	return c
W:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		j = c
		k = I
		l = J
		n = K
		o = L
		p = N
		q = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cN = *(*int32)(unsafe.Add(a, _consts[54]))
	aa = cN
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4979(m, aa, 25231142, 0)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		j = aa
		k = aC
		l = aD
		n = aE
		o = aF
		p = aG
		q = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn5020(m, ab, 25185173)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = ab
		k = aH
		l = aI
		n = aJ
		o = aK
		p = aL
		q = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn5020(m, O, 25185173)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		j = ac
		k = O
		l = ad
		n = ae
		o = af
		p = ag
		q = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var c, d, f, ar, W, X, Y, Z, aa, aY, aZ, a0, a1, a2, a3, a4 int32
	var q, a5, a6, L, a7, e, I, J, ab, ac, ad, a8, as, g, h, D int32
	var i, E, j, a9, N, at, ae, ba, au, af, ag, r, bb, av, bc, bd int32
	var k, be, O, aw, bf, bg, ah, ai, bh, ax, s, bi, P, bj, bk, ay int32
	var bl, Q, bm, bn, aj, az, aA, aB, aC, bo, aD, ak, u, bp, al, aE int32
	var R, bq, aF, aG, aH, am, S, F, G, br, n, o, bs, bt, bu, an int32
	var bv, ao, bw, bx, T, by, bz, bA, ap, bB, bC, H, U, bD, bE, bF int32
	var K, bG, bH, V, bI, bJ, bK, bL, bM, bN, aI, bO, aJ, aq, bP, v int32
	var w, x, y, z, A, B, C, bQ, bR, bS, bT, bU, bV, p, bW, bX int32
	var bY int32
	_ = bJ
	t = 0
	aK = m.G1
	if aK == 2 {
		goto f
	}
	c = l0
	d = l1
	f = l2
	ar = t
	W = t
	X = t
	Y = t
	Z = t
	aa = t
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	q = t
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	L = ar
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	e = X
	I = Z
	J = aa
m:
	ab = L
	ac = W
	ad = Y
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = m.G1
	if a8 != 0 {
		goto n
	}
	as = e
o:
	h = as
	i = ac
	j = ad
	g = h
	D = i
	E = j
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	af = g
	ag = D
	r = E
q:
	bb = m.G1
	av = 0
	if base.B2i32(bb == av)|base.B2i32(q == av) != 0 {
		goto r
	}
	k = ag
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	ah = af
	ai = k
u:
	bh = m.G1
	if J&base.B2i32(bh == 0) != 0 {
		ak = ah
		u = ai
		goto d
	}
	ax = ah
	s = ai
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi != 0 {
		goto w
	}
	P = c + s
x:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(q == 1) != 0 {
		goto y
	}
	Q = P
z:
	bm = m.G1
	if bm == 0 {
		goto A
	}
	aB = Q
	aC = s
B:
	bo = m.G1
	if bo != 0 {
		goto C
	}
	aD = 0
D:
	ak = aB
	u = aD
d:
	bp = m.G1
	if bp == 0 {
		goto E
	}
	aE = ak
	R = r
F:
	bq = m.G1
	if bq == 0 {
		goto G
	}
	aG = aE
	aH = u
	am = e
	S = R
	F = I
	G = J
H:
	br = m.G1
	if br == 0 {
		goto I
	}
	n = aG
	o = aH
J:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(q == 2) != 0 {
		goto K
	}
	an = am
L:
	bv = m.G1
	if bv != 0 {
		goto M
	}
	ao = base.B2i32(an <= 0)
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	T = ao
P:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(q == 3) != 0 {
		goto Q
	}
	ap = T
R:
	bB = m.G1
	if bB == 0 {
		goto S
	}
	H = ap
	U = S
T:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(q == 4) != 0 {
		goto U
	}
	K = U
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
	V = d
X:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(q == 5) != 0 {
		goto Y
	}
Z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(q == 6) != 0 {
		goto aa
	}
	aI = c
ab:
	bO = m.G1
	if bO != 0 {
		goto ac
	}
	aJ = base.B2i32(0 < aI)
ad:
	aq = aJ
e:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 36
	aO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aP
	d = aX
	f = aQ
	ar = aR
	W = aS
	X = aT
	Y = aU
	Z = aV
	aa = aW
	goto g
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = C
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = B
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 36
	m.StepsLeft = b
	return 0
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	q = a4
	goto i
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	L = base.B2i32(1 < a6)
	goto k
l:
	if L != 0 {
		aG = L
		aH = W
		am = X
		S = Y
		F = Z
		G = aa
		goto H
	}
	e = d - 1
	I = c + d
	J = base.B2i32(uint32(d) < 2)
	goto m
n:
	as = ab
	goto o
p:
	N = c + g
	at = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if at != 255 {
		au = at + 1
		*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(au)
		af = au
		ag = N
		r = g
		goto q
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ae)
	ba = base.B2i32(ae < g)
	if ae < g {
		h = g - 1
		i = ba
		j = g
		g = h
		D = i
		E = j
		goto b
	}
	m.StepsLeft = b
	return 2
r:
	m.StepsLeft = b - 1
	bc = Fn4548(m, c, I, f)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		v = d
		w = af
		x = ag
		y = e
		z = r
		A = I
		B = J
		C = 0
		goto a
	}
	k = bc
	goto s
t:
	if 0 < k {
		goto af
	}
	bf = base.B2i32(k != -1)
	if k != -1 {
		h = e
		i = bf
		j = r
		g = h
		D = i
		E = j
		goto b
	}
	bg = base.B2i32(e <= r)
	if e <= r {
		h = e
		i = bg
		j = r
		g = h
		D = i
		E = j
		goto b
	}
	ah = e
	ai = e
	goto u
af:
	if d == k {
		goto ag
	}
	O = d - k
	if O == 0 {
		h = e
		i = k
		j = O
		g = h
		D = i
		E = j
		goto b
	}
	aw = c + k
	base.MemoryFill(m, aw, int32(255), O)
	ab = aw
	ac = k
	ad = O
	goto c
ag:
	m.StepsLeft = b
	return 1
w:
	P = ax
	goto x
y:
	m.StepsLeft = b - 1
	bk = Fn4548(m, c, P, f)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bl = m.G1
	if bl == ay {
		v = d
		w = P
		x = s
		y = e
		z = r
		A = I
		B = J
		C = ay
		goto a
	}
	Q = bk
	goto z
A:
	bn = base.B2i32(Q != -1)
	if Q != -1 {
		ak = bn
		u = s
		goto d
	}
	aj = 1
	az = base.B2i32(aj < s)
	aA = s - aj
	if aj < s {
		ax = az
		s = aA
		goto v
	}
	aB = az
	aC = aA
	goto B
C:
	aD = aC
	goto D
E:
	al = u ^ -1 + d
	if al == 0 {
		h = e
		i = u
		j = al
		g = h
		D = i
		E = j
		goto b
	}
	aE = e
	R = al
	goto F
G:
	aF = c + u + 1
	base.MemoryFill(m, aF, int32(255), R)
	ab = aF
	ac = u
	ad = R
	goto c
I:
	n = c + d
	o = 0
	goto J
K:
	m.StepsLeft = b - 1
	bt = Fn4548(m, c, n, f)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		v = d
		w = n
		x = o
		y = am
		z = S
		A = F
		B = G
		C = 2
		goto a
	}
	an = bt
	goto L
M:
	ao = an
	goto N
O:
	if ao != 0 {
		aq = o
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f+20)))
	T = bx
	goto P
Q:
	m.StepsLeft = b - 1
	bz = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, n, f)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		v = d
		w = n
		x = o
		y = T
		z = S
		A = F
		B = G
		C = 3
		goto a
	}
	ap = bz
	goto R
S:
	bC = *(*int32)(unsafe.Add(a, uint32(f+24)))
	H = ap + 1
	U = bC
	goto T
U:
	m.StepsLeft = b - 1
	bE = m.T0[U].(func(*base.Module, int32, int32) int32)(m, H, f)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		v = d
		w = n
		x = o
		y = H
		z = U
		A = F
		B = G
		C = 4
		goto a
	}
	K = bE
	goto V
W:
	if K == 0 {
		aq = o
		goto e
	}
	if d == K {
		bH = *(*int32)(unsafe.Add(a, uint32(f+28)))
		V = bH
		goto X
	}
	m.StepsLeft = b
	return 2
Y:
	m.StepsLeft = b - 1
	bJ = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, H, c, f)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		v = V
		w = n
		x = o
		y = H
		z = K
		A = F
		B = G
		C = 5
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	bM = Fn4548(m, c, n, f)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		v = V
		w = n
		x = o
		y = H
		z = K
		A = F
		B = G
		C = 6
		goto a
	}
	aI = bM
	goto ab
ac:
	aJ = o
	goto ad
ae:
	m.StepsLeft = b
	return aq
}
func Fn9594(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bP, bQ, bR, bS, bT, t, bU, bV, bW, bX, bY, bZ, b0, b1, c int32
	var G, B, aT, x, y, z, g, b2, b3, b4, b5, b6, b7, b8, h, b9 int32
	var H, ca, aU, aV, ax, aW, aX, cb, cc, ay, az, O, aA, cd, aY, aB int32
	var ce, aZ, aC, cf, cg, ch, ci, cj, a0, ck, cl, a1, a2, cm, cn, co int32
	var cp, cq, cr, cs, a3, ct, cu, P, cv, aD, a4, cw, cx, aE, aF, Q int32
	var cy, a5, cz, cA, aG, cB, a6, cC, cD, a7, R, cE, cF, cG, cH, cI int32
	var cJ, cK, a8, cL, cM, cN, aH, cO, S, cP, cQ, a9, ba, T, U, cR int32
	var bb, cS, cT, bc, cU, bd, V, cV, be, bf, cW, cX, W, aI, bg, cY int32
	var bh, cZ, X, A, C, D, d, E, c0, Y, c1, bi, bj, Z, aa, c2 int32
	var bk, c3, c4, c5, bl, ab, c6, bm, bn, c7, c8, aJ, c9, da, db, bo int32
	var ac, ad, ae, dc, dd, de, aK, df, dg, bp, bq, I, br, aL, dh, bs int32
	var bt, bu, bv, bw, di, e, u, v, bx, f, J, dj, by, aM, dk, dl int32
	var dm, F, dn, do, af, dp, dq, dr, K, ds, dt, ag, ah, du, dv, dw int32
	var ai, dx, bz, aj, ak, al, am, an, ao, dy, dz, dA, bA, aN, bB, bC int32
	var bD, bE, bF, bG, dB, L, ap, aq, ar, as, at, au, av, dC, bH, dD int32
	var dE, dF, dG, dH, aO, dI, dJ, dK, N, aP, bI, dL, dM, dN, dO, dP int32
	var dQ, dR, aQ, dS, dT, aw, bJ, dU, bK, bL, dV, dW, dX, dY, aR, dZ int32
	var bM, d0, d1, bN, bO, d2, d3, d4, d5, d6, d7, aS, d8, d9, ea, eb int32
	var ec, i, j, k, l, n, o, p, q, r, ed, ee, ef, eg, eh, ei int32
	var w, ej, ek, el int32
	s = 0
	bP = m.G1
	if bP == 2 {
		goto j
	}
	c = l0
	G = s
	B = s
	aT = s
	x = s
	y = s
	z = s
	g = s
k:
	b2 = m.G1
	if b2 == 2 {
		goto l
	}
	h = s
m:
	b9 = m.G1
	if b9 != 0 {
		goto n
	}
	H = base.B2i32(c == 0)
o:
	ca = m.G1
	if ca == 0 {
		goto p
	}
	O = G
	aA = H
q:
	cd = m.G1
	if O != 0 {
		goto r
	}
	aY = 1
s:
	aB = 0
	ce = m.G1
	if base.B2i32(ce == aB)|base.B2i32(h == aB) != 0 {
		goto t
	}
	aZ = aB
u:
	if aZ != 0 {
		goto v
	}
	S = O
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	T = B
	U = aA
y:
	cR = m.G1
	if T != 0 {
		goto z
	}
	bb = 1
A:
	if bb != 0 {
		goto B
	}
	V = U
C:
	cV = m.G1
	if cV == 0 {
		goto D
	}
	X = S
	A = T
	C = V
	D = x
	d = y
	E = z
E:
	c0 = m.G1
	if c0 == 0 {
		goto F
	}
	Y = X
G:
	c1 = m.G1
	if c1 == 0 {
		goto H
	}
	Z = Y
	aa = D
I:
	c2 = m.G1
	if aa != 0 {
		goto J
	}
	bk = 1
K:
	if bk != 0 {
		goto L
	}
	ab = Z
M:
	c6 = m.G1
	if c6 == 0 {
		goto N
	}
	ac = ab
	ad = A
	ae = aa
O:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
	aK = ac
Q:
	df = m.G1
	if df == 0 {
		goto R
	}
	bq = ad
S:
	I = aK
	br = bq
	aL = ae
T:
	dh = m.G1
	if dh == 0 {
		goto U
	}
	bt = br
V:
	bu = I
	bv = bt
	bw = aL
W:
	di = m.G1
	if di == 0 {
		goto X
	}
	e = bu
	u = E
	v = g
Y:
	bx = bv
	f = C
	J = bw
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if dj == 0 {
		goto aa
	}
	aM = bx
ab:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 4) != 0 {
		goto ac
	}
	F = aM
ad:
	dn = m.G1
	if dn == 0 {
		goto ae
	}
	af = J
af:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 5) != 0 {
		goto ag
	}
	K = af
ah:
	ds = m.G1
	if ds == 0 {
		goto ai
	}
	ag = F
	ah = f
aj:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 6) != 0 {
		goto ak
	}
	ai = ag
al:
	dx = m.G1
	if ai != 0 {
		goto am
	}
	bz = 1
an:
	if bz == 0 {
		bx = ai
		f = ah
		J = K
		goto Z
	}
	aj = e
	ak = ai
	al = ah
	am = K
	an = u
	ao = v
e:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 7) != 0 {
		goto ao
	}
	bA = c
ap:
	aN = bA
	bB = aj
	bC = ak
	bD = al
	bE = am
	bF = an
	bG = ao
aq:
	dB = m.G1
	if dB == 0 {
		goto ar
	}
	L = aN
	ap = bB
	aq = bC
	ar = bD
	as = bE
	at = d
	au = bF
	av = bG
b:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(h == 8) != 0 {
		goto as
	}
at:
	ec = m.G1
	if ec == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 32
	bT = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	bV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bU
	G = b1
	B = bV
	aT = bW
	x = bX
	y = bY
	z = bZ
	g = b0
	goto k
a:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = r
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 32
	m.StepsLeft = b
	return 0
l:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	h = b8
	goto m
n:
	H = aT
	goto o
p:
	if H != 0 {
		L = c
		ap = G
		aq = B
		ar = H
		as = x
		at = y
		au = z
		av = g
		goto b
	}
	if c&3 != 0 {
		L = c
		ap = G
		aq = B
		ar = H
		as = x
		at = y
		au = z
		av = g
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = base.B2i32(aU&31 != 5)
	if aU&31 != 5 {
		L = c
		ap = G
		aq = B
		ar = aV
		as = x
		at = y
		au = z
		av = g
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[91]))
	if ax != 0 {
		az = ax
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, _consts[92]))
	if aW < 0 {
		az = ax
		goto f
	}
	aX = aW & 16777215
	cb = *(*int32)(unsafe.Add(a, _consts[58]))
	if aX < cb {
		goto av
	}
	ay = 0
aw:
	*(*int32)(unsafe.Add(a, _consts[91])) = ay
	az = ay
f:
	O = az
	aA = aV
	goto q
av:
	cc = *(*int32)(unsafe.Add(a, uint32(aX<<4)+uint32(_consts[59])))
	ay = cc
	goto aw
r:
	aY = cd
	goto s
t:
	aZ = aY
	goto u
v:
	aC = 0
	cf = m.G1
	if cf == 2 {
		goto ax
	}
	a1 = aC
	a2 = aC
ay:
	cm = m.G1
	if cm == 2 {
		goto az
	}
	a3 = aC
aA:
	ct = m.G1
	if ct == 0 {
		goto aB
	}
	P = a2
aC:
	cv = m.G1
	if cv == 0 {
		goto aD
	}
	aF = a1
	Q = P
aE:
	cy = m.G1
	a5 = 0
	if base.B2i32(cy == a5)|base.B2i32(a3 == a5) != 0 {
		goto aF
	}
	aG = aF
aG:
	cB = m.G1
	if cB == 0 {
		goto aH
	}
	a7 = Q
aI:
	R = a7
c:
	cE = m.G1
	if cE == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cO = m.G1
	if cO == 1 {
		i = c
		j = O
		k = B
		l = aA
		n = x
		o = y
		p = z
		q = g
		r = 0
		goto a
	}
	S = aH
	goto w
ax:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(a0)))
	cl = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a1 = cl
	a2 = ck
	goto ay
aK:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = Q
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = aF
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aH = 0
	goto d
az:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	a3 = cs
	goto aA
aB:
	cu = *(*int32)(unsafe.Add(a, _consts[66]))
	P = cu
	goto aC
aD:
	if P != 0 {
		R = P
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, _consts[67]))
	if !(0 <= aD) {
		aF = aD
		Q = 0
		goto aE
	}
	a4 = aD & 16777215
	cw = *(*int32)(unsafe.Add(a, _consts[58]))
	if a4 < cw {
		goto aL
	}
	aE = 0
aM:
	*(*int32)(unsafe.Add(a, _consts[66])) = aE
	aH = aE
	goto d
aL:
	cx = *(*int32)(unsafe.Add(a, uint32(a4<<4)+uint32(_consts[59])))
	aE = cx
	goto aM
aF:
	m.StepsLeft = b - 1
	cz = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aK
	}
	aG = cz
	goto aG
aH:
	if aG < 0 {
		R = Q
		goto c
	}
	a6 = aG & 16777215
	cC = *(*int32)(unsafe.Add(a, _consts[58]))
	if cC <= a6 {
		R = 0
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(a6<<4)+uint32(_consts[59])))
	a7 = cD
	goto aI
aJ:
	aH = R
	goto d
x:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = 127
	ba = int32(uint32(cQ)>>22) & a9
	T = base.B2i32(ba != a9)
	U = ba
	goto y
z:
	bb = cR
	goto A
B:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 1) != 0 {
		goto aN
	}
	bd = U
aO:
	V = bd
	goto C
aN:
	m.StepsLeft = b - 1
	cT = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cU = m.G1
	if cU == bc {
		i = c
		j = S
		k = T
		l = U
		n = x
		o = y
		p = z
		q = g
		r = bc
		goto a
	}
	bd = cT
	goto aO
D:
	be = 0
	if V < be {
		W = be
		goto g
	}
	bf = V & 16777215
	cW = *(*int32)(unsafe.Add(a, _consts[58]))
	if cW <= bf {
		W = 0
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bf<<4)+uint32(_consts[59])))
	W = cX
g:
	aI = c + 16
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg&8192 != 0 {
		goto aP
	}
	bh = aI
aQ:
	cZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	X = base.B2i32(S == W)
	A = aI
	C = bh
	D = bg
	d = W
	E = cZ
	goto E
aP:
	cY = *(*int32)(unsafe.Add(a, uint32(aI)))
	bh = cY
	goto aQ
F:
	if X != 0 {
		bu = X
		bv = A
		bw = D
		goto W
	}
	Y = D & 3145728
	goto G
H:
	if Y != 0 {
		I = Y
		br = A
		aL = D
		goto T
	}
	bi = 127
	bj = int32(uint32(D)>>22) & bi
	Z = bj
	aa = base.B2i32(bj != bi)
	goto I
J:
	bk = c2
	goto K
L:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 2) != 0 {
		goto aR
	}
	bl = Z
aS:
	ab = bl
	goto M
aR:
	m.StepsLeft = b - 1
	c4 = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = c
		j = Z
		k = A
		l = C
		n = aa
		o = d
		p = E
		q = g
		r = 2
		goto a
	}
	bl = c4
	goto aS
N:
	bm = 0
	if ab < bm {
		aJ = bm
		goto h
	}
	bn = ab & 16777215
	c7 = *(*int32)(unsafe.Add(a, _consts[58]))
	if c7 <= bn {
		aJ = 0
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bn<<4)+uint32(_consts[59])))
	aJ = c8
h:
	c9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if da&32 != 0 {
		goto aT
	}
	bo = A
aU:
	ac = aJ
	ad = bo
	ae = c9
	goto O
aT:
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	bo = db
	goto aU
P:
	m.StepsLeft = b - 1
	dd = Fn9431(m, ad, ae, ac)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		i = c
		j = ac
		k = ad
		l = C
		n = ae
		o = d
		p = E
		q = g
		r = 3
		goto a
	}
	aK = dd
	goto Q
R:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = aK | dg&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	bq = bp
	goto S
U:
	bs = base.B2i32(I != 1048576)
	if I != 1048576 {
		aj = I
		ak = bs
		al = C
		am = aL
		an = E
		ao = g
		goto e
	}
	bt = bs
	goto V
X:
	e = C + E
	u = d + 48
	v = d + 20
	goto Y
aa:
	by = base.B2i32(uint32(e) <= uint32(f))
	if uint32(e) <= uint32(f) {
		aN = c
		bB = e
		bC = by
		bD = f
		bE = J
		bF = u
		bG = v
		goto aq
	}
	aM = by
	goto ab
ac:
	m.StepsLeft = b - 1
	dl = Fn4548(m, f, e, d)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = c
		j = e
		k = aM
		l = f
		n = J
		o = d
		p = u
		q = v
		r = 4
		goto a
	}
	F = dl
	goto ad
ae:
	if F <= 0 {
		aj = e
		ak = F
		al = f
		am = J
		an = u
		ao = v
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	af = do
	goto af
ag:
	m.StepsLeft = b - 1
	dq = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, f, e, d)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		i = c
		j = e
		k = F
		l = f
		n = af
		o = d
		p = u
		q = v
		r = 5
		goto a
	}
	K = dq
	goto ah
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	ag = dt
	ah = F + f
	goto aj
ak:
	m.StepsLeft = b - 1
	dv = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, K, 7, d)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		i = c
		j = e
		k = ag
		l = ah
		n = K
		o = d
		p = u
		q = v
		r = 6
		goto a
	}
	ai = dv
	goto al
am:
	bz = dx
	goto an
ao:
	m.StepsLeft = b - 1
	dz = Fn9578(m, c)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		i = c
		j = aj
		k = ak
		l = al
		n = am
		o = d
		p = an
		q = ao
		r = 7
		goto a
	}
	bA = dz
	goto ap
ar:
	m.StepsLeft = b
	return aN
as:
	bH = 0
	dD = m.G1
	if dD == 2 {
		goto aV
	}
	N = L
	aP = 5
	bI = bH
aW:
	dL = m.G1
	if dL == 2 {
		goto aX
	}
	aQ = bH
aY:
	dS = m.G1
	dT = m.G1
	if dT != 0 {
		goto aZ
	}
	aw = base.B2i32(N != 10)
a0:
	if aw != 0 {
		goto a1
	}
	bJ = 1
a2:
	if bJ != 0 {
		goto a3
	}
a4:
	dX = m.G1
	if dX == 0 {
		goto a5
	}
	aR = aw
a6:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aQ == 1) != 0 {
		goto a7
	}
a8:
	d1 = m.G1
	if d1 == 0 {
		goto a9
	}
ba:
	eb = m.G1
	if eb == 1 {
		i = L
		j = ap
		k = aq
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = 8
		goto a
	}
	goto at
aV:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 12
	dH = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aO)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	N = dI
	aP = dJ
	bI = dK
	goto aW
i:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bO
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = N
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = bN
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	goto ba
aX:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aQ = dR
	goto aY
aZ:
	aw = bI
	goto a0
a1:
	bJ = dS
	goto a2
a3:
	dU = m.G1
	bK = 0
	if base.B2i32(dU == bK)|base.B2i32(aQ == bK) != 0 {
		goto bb
	}
bc:
	dW = m.G1
	if dW == 0 {
		goto bd
	}
	goto a4
bb:
	bL = 0
	m.StepsLeft = b - 1
	Fn5009(m, 25280444, bL)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		bN = aw
		bO = bL
		goto i
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.StepsLeft = b - 1
	dY = Fn5023(m, N)
	a = m.M
	b = m.StepsLeft
	aR = dY
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5022(m, N, aR, aP)
	a = m.M
	b = m.StepsLeft
	bM = 1
	d0 = m.G1
	if d0 == bM {
		bN = aR
		bO = bM
		goto i
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10116(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, a6, a7, a8, a9, ba, d, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, f, U, ao, ap, aq, ar, as, at, au, av, aw, ax, bn int32
	var bo, bp, bq, br, bs, bt, o, bu, bv, ay, az, bw, bx, by, bz, bA int32
	var V, aA, W, aB, aC, aD, aE, g, k, p, u, aF, X, Y, aG, aH int32
	var Z, aa, v, w, bB, aI, q, ab, bC, aJ, ac, i, bD, aK, aL, bE int32
	var ad, j, x, bF, aM, ae, af, l, n, bG, bH, bI, y, bJ, aN, ag int32
	var bK, bL, bM, bN, bO, z, bP, bQ, bR, bS, ah, ai, aj, aO, bT, bU int32
	var bV, bW, bX, bY, bZ, aP, b0, b1, ak, b2, aQ, b3, b4, A, b5, aR int32
	var b6, b7, B, b8, b9, ca, cb, cc, cd, ce, C, cf, cg, ch, aS, ci int32
	var D, cj, ck, aT, E, cl, cm, r, cn, co, aU, cp, aV, cq, h, aW int32
	var s, t, cr, cs, F, ct, cu, cv, aX, cw, aY, cx, cy, cz, aZ, cA int32
	var G, a0, cB, al, H, am, cC, cD, I, J, K, L, cE, cF, a1, cG int32
	var N, O, P, Q, R, S, cH, cI, cJ, cK, cL, cM, e, cN, cO, cP int32
	var a2, T, cQ, a3, a4, a5, an, cR, cS int64
	c = 0
	a2 = 0
	a6 = m.G1
	if a6 == 2 {
		goto d
	}
	f = l0
	U = c
	ao = c
	ap = c
	aq = c
	ar = c
	as = c
	at = c
	au = c
	av = c
	aw = c
	ax = c
e:
	bn = m.G1
	if bn == 2 {
		goto f
	}
	o = c
g:
	bu = m.G1
	if bu == 0 {
		goto h
	}
	aD = f
	aE = U
	g = ap
	k = aq
	p = at
	u = au
	aF = av
	a3 = a2
	X = ax
	a4 = a2
i:
	Y = aD
	aG = aE
	aH = ao
	Z = ar
	aa = as
	v = aF
	w = aw
	a5 = a3
	an = a4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = m.G1
	if bB == 0 {
		goto k
	}
	q = Y
	ab = aG
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	ac = ab
	i = aH
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	ad = ac
	j = Z
	x = aa
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	af = ad
	l = x
	n = w
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	y = af
t:
	bJ = m.G1
	aN = 0
	if base.B2i32(bJ == aN)|base.B2i32(o == aN) != 0 {
		goto u
	}
	D = y
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	aT = D
x:
	E = aT
y:
	cl = m.G1
	if cl == 0 {
		goto z
	}
	r = i
A:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
	aV = E
C:
	cq = m.G1
	if cq == 0 {
		goto D
	}
	h = aV
	aW = r
	s = l
	t = n
E:
	cr = m.G1
	if cr == 0 {
		goto F
	}
	F = aW
G:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(o == 2) != 0 {
		goto H
	}
	aX = F
I:
	cw = m.G1
	if cw == 0 {
		goto J
	}
	al = h
	H = aX
	am = j
K:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(o == 3) != 0 {
		goto L
	}
M:
	I = H
	J = am
	K = s
	L = t
b:
	cE = m.G1
	if cE == 0 {
		goto N
	}
O:
	cG = m.G1
	if cG == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 48
	ba = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = bb
	U = bm
	ao = bc
	ap = bd
	aq = be
	ar = bf
	as = bg
	at = bh
	au = bi
	av = bj
	aw = bk
	ax = bl
	goto e
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = S
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = X
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 48
	m.StepsLeft = b
	return 0
f:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	o = bt
	goto g
h:
	bv = m.G0
	ay = 16
	az = bv - ay
	m.G0 = az
	bw = *(*int32)(unsafe.Add(a, uint32(f+140)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+28)))
	by = *(*int32)(unsafe.Add(a, uint32(bx+ay)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+220)))
	bA = *(*int32)(unsafe.Add(a, _consts[61]))
	T = *(*int64)(unsafe.Add(a, uint32(bA+192)))
	V = f + 152
	cQ = *(*int64)(unsafe.Add(a, uint32(V)))
	if T != cQ {
		goto Q
	}
	aB = U
R:
	aC = f + 132
	aD = aC
	aE = aB
	g = az
	k = aC
	p = bz
	u = V
	aF = 0
	a3 = T
	X = f + 136
	a4 = T
	goto i
Q:
	*(*int64)(unsafe.Add(a, uint32(V))) = T
	aA = f + 136
	W = f + 132
	*(*int32)(unsafe.Add(a, uint32(aA))) = W
	*(*int32)(unsafe.Add(a, uint32(W))) = W
	aB = aA
	goto R
k:
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a5 != an {
		goto S
	}
T:
	q = aI
	ab = base.B2i32(aI == k)
	goto l
S:
	*(*int64)(unsafe.Add(a, uint32(u))) = an
	*(*int32)(unsafe.Add(a, uint32(X))) = k
	*(*int32)(unsafe.Add(a, uint32(k))) = k
	goto T
m:
	if ab != 0 {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q+8)))
	ac = base.B2i32(aJ == 0)
	i = aJ
	goto n
o:
	if ac != 0 {
		I = i
		J = Z
		K = aa
		L = w
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+28)))
	aL = aK + 244
	bE = *(*int32)(unsafe.Add(a, uint32(aL)))
	ad = aK
	j = aL
	x = base.B2i32(bE == 2)
	goto p
q:
	if x != 0 {
		h = ad
		aW = i
		s = x
		t = w
		goto E
	}
	aM = q + 12
	ae = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	af = ae
	l = aM
	n = base.B2i32(ae != 2)
	goto r
s:
	if n != 0 {
		E = af
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i+24)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	y = bI
	goto t
u:
	ag = 0
	bK = m.G1
	if bK == 2 {
		goto U
	}
	ah = y
	ai = p
	aj = ag
	aO = ag
V:
	bT = m.G1
	if bT == 2 {
		goto W
	}
	aP = ag
X:
	b0 = m.G1
	if b0 == 0 {
		goto Y
	}
	ak = aO
Z:
	b2 = m.G1
	aQ = 0
	if base.B2i32(b2 == aQ)|base.B2i32(aP == aQ) != 0 {
		goto aa
	}
	A = aj
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ci = m.G1
	if ci == 1 {
		N = y
		O = i
		P = j
		Q = l
		R = n
		S = 0
		goto a
	}
	D = aS
	goto v
U:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ah = bP
	ai = bQ
	aj = bS
	aO = bR
	goto V
ad:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aj
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	aS = 0
	goto c
W:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aP = bZ
	goto X
Y:
	b1 = *(*int32)(unsafe.Add(a, _consts[93]))
	ak = b1
	goto Z
aa:
	m.StepsLeft = b - 1
	b3 = Fn5552(m, ak, 12, 27861372)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ad
	}
	A = b3
	goto ab
ac:
	aR = A + 20
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if b6&1 == 0 {
		goto ae
	}
	B = aR
af:
	*(*int32)(unsafe.Add(a, uint32(B))) = ah
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(B+8))) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(B+4))) = ai
	aS = A
	goto c
ae:
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	B = b7
	goto af
w:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	ck = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = ck
	goto x
z:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	r = cm
	goto A
B:
	m.StepsLeft = b - 1
	co = Fn9117(m, r, E, p)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cp = m.G1
	if cp == aU {
		N = E
		O = r
		P = j
		Q = l
		R = n
		S = aU
		goto a
	}
	aV = co
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	I = r
	J = j
	K = l
	L = n
	goto b
F:
	cs = *(*int32)(unsafe.Add(a, uint32(h+180)))
	F = cs
	goto G
H:
	m.StepsLeft = b - 1
	cu = Fn3927(m, F, p)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		N = h
		O = F
		P = j
		Q = s
		R = t
		S = 2
		goto a
	}
	aX = cu
	goto I
J:
	aY = h + 160
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	cy = cx & 127
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(h+24)))
	aZ = cz + 16
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cA | 2
	G = *(*int32)(unsafe.Add(a, uint32(h+192)))
	a0 = base.B2i32(G == 0)
	if G == 0 {
		I = G
		J = a0
		K = s
		L = t
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h+196)))
	al = cB
	H = G
	am = a0
	goto K
L:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		N = al
		O = H
		P = am
		Q = s
		R = t
		S = 3
		goto a
	}
	goto M
N:
	cR = *(*int64)(unsafe.Add(a, uint32(u)))
	cF = *(*int32)(unsafe.Add(a, _consts[61]))
	a1 = cF + 192
	cS = *(*int64)(unsafe.Add(a, uint32(a1)))
	Y = q
	aG = a1
	aH = I
	Z = J
	aa = K
	v = v + 1
	w = L
	a5 = cR
	an = cS
	goto j
P:
	m.G0 = g + 16
	m.StepsLeft = b
	return v
}
func Fn10333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bi, bj, bk, bl, bm, s, bn, bo, bp, bq, br, t, o, d, aN int32
	var aO, bs, bt, bu, bv, bw, bx, by, e, bz, bA, aP, P, k, bB, aQ int32
	var aR, Q, l, bC, aS, bD, bE, u, bF, aT, bG, bH, ai, aj, y, R int32
	var bI, aU, bJ, bK, bL, z, bM, bN, bO, bP, bQ, A, bR, bS, bT, bU int32
	var bV, n, B, C, aV, aW, bW, bX, bY, bZ, b0, b1, b2, S, b3, b4 int32
	var aX, v, D, b5, b6, aY, aZ, ak, E, F, b7, T, al, am, b8, a0 int32
	var b9, ca, a1, cb, a2, cc, U, cd, G, H, I, ce, a3, cf, cg, a4 int32
	var a5, a6, ch, ci, cj, an, ck, cl, cm, ao, ap, aq, ar, cn, co, cp int32
	var cq, cr, cs, J, ct, cu, cv, a7, cw, c, cx, a8, q, V, cy, cz int32
	var as, at, cA, cB, W, cC, a9, K, X, cD, au, av, cE, cF, aw, cG int32
	var ba, L, Y, cH, ax, ay, cI, cJ, az, cK, bb, N, Z, cL, aA, aB int32
	var cM, cN, aC, cO, bc, O, aa, cP, cQ, cR, cS, bd, cT, cU, ab, aD int32
	var aE, cV, cW, cX, cY, cZ, c0, aF, c1, c2, c3, ac, aG, aH, c4, c5 int32
	var c6, c7, c8, c9, da, aI, db, be, dc, dd, aJ, de, bf, df, dg, bg int32
	var bh, dh, di, dj, dk, dl, dm, aK, dn, do, dp, dq, dr, ad, ae, af int32
	var ds, dt, du, f, g, h, i, dv, dw, dx, dy, dz, dA, w, dB, dC int32
	var dD int32
	var dE, p, dF, r, dG, dH, aL, x, aM, ag, j int64
	ah = 0
	bi = m.G1
	if bi == 2 {
		goto l
	}
	t = l0
	o = l1
	d = l2
	aN = ah
	aO = ah
	p = 0
m:
	bs = m.G1
	if bs == 2 {
		goto n
	}
	e = ah
o:
	bz = m.G1
	if bz == 0 {
		goto p
	}
	P = aN
	k = aO
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	Q = t
	l = P
s:
	bC = m.G1
	aS = 0
	if base.B2i32(bC == aS)|base.B2i32(e == aS) != 0 {
		goto t
	}
u:
	bE = m.G1
	if bE != 0 {
		goto v
	}
	u = k + 8
w:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	y = u
	R = o
	r = p
A:
	bI = m.G1
	if y != 0 {
		goto B
	}
	aU = 1
C:
	if aU != 0 {
		goto D
	}
E:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	c = y
G:
	cx = m.G1
	if cx == 0 {
		goto H
	}
	q = R
	V = l
I:
	cy = m.G1
	if cy == 0 {
		goto J
	}
	at = V
K:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	W = at
b:
	cC = m.G1
	if cC == 0 {
		goto N
	}
	K = q
	X = W
	x = r
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	av = X
Q:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	aw = av
g:
	cG = m.G1
	if cG == 0 {
		goto T
	}
	L = K
	Y = aw
U:
	cH = m.G1
	if cH == 0 {
		goto V
	}
	ay = Y
W:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	az = ay
h:
	cK = m.G1
	if cK == 0 {
		goto Z
	}
	N = L
	Z = az
aa:
	cL = m.G1
	if cL == 0 {
		goto ab
	}
	aB = Z
ac:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	aC = aB
i:
	cO = m.G1
	if cO == 0 {
		goto af
	}
	O = N
	aa = aC
ag:
	cP = m.G1
	if cP == 0 {
		goto ah
	}
ai:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
c:
	cS = m.G1
	if cS == 0 {
		goto ak
	}
	ab = c
	aD = O
	aE = aa
	aM = x
al:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 9) != 0 {
		goto am
	}
an:
	dr = m.G1
	if dr == 0 {
		goto ao
	}
	ad = ab
	ae = aD
	af = aE
	ag = aM
d:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 10) != 0 {
		goto ap
	}
aq:
	du = m.G1
	if du == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 28
	bm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dE = *(*int64)(unsafe.Add(a, uint32(s)+20))
	br = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = bn
	o = br
	d = bo
	aN = bp
	aO = bq
	p = dE
	goto m
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = i
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(w)+20)) = j
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 28
	m.StepsLeft = b
	return 0
n:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	e = by
	goto o
p:
	bA = m.G0
	aP = bA - 32
	m.G0 = aP
	P = base.B2i32(uint32(t-8) <= 4294967288)
	k = aP
	goto q
r:
	if P != 0 {
		ab = t
		aD = o
		aE = P
		aM = p
		goto al
	}
	aQ = 6
	if uint32(aQ) <= uint32(t) {
		goto as
	}
	aR = t
at:
	Q = aR
	l = k + 8
	goto s
as:
	aR = aQ
	goto at
t:
	m.StepsLeft = b - 1
	Fn10335(m, Q, o, l)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		f = Q
		g = o
		h = l
		j = p
		i = 0
		goto a
	}
	goto u
v:
	u = Q
	goto w
x:
	m.StepsLeft = b - 1
	Fn10336(m, k, u)
	a = m.M
	b = m.StepsLeft
	aT = 1
	bG = m.G1
	if bG == aT {
		f = u
		g = o
		h = l
		j = p
		i = aT
		goto a
	}
	goto y
z:
	if d == 0 {
		ad = u
		ae = o
		af = l
		ag = p
		goto d
	}
	if d&3 != 0 {
		ad = u
		ae = o
		af = l
		ag = p
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = ai & 2048
	if aj != 0 {
		ad = ai
		ae = aj
		af = l
		ag = p
		goto d
	}
	dF = *(*int64)(unsafe.Add(a, uint32(k)))
	y = base.B2i32(ai&16415 != 16389)
	R = aj
	r = dF
	goto A
B:
	aU = bI
	goto C
D:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 2) != 0 {
		goto au
	}
av:
	goto E
au:
	m.StepsLeft = b - 1
	Fn9456(m, d)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		f = y
		g = R
		h = l
		j = r
		i = 2
		goto a
	}
	goto av
F:
	z = 0
	bM = m.G1
	if bM == 2 {
		goto aw
	}
	n = d
	B = z
	C = z
	aV = z
	aW = z
ax:
	bW = m.G1
	if bW == 2 {
		goto ay
	}
	S = z
az:
	b3 = m.G1
	if b3 == 0 {
		goto aA
	}
	v = aV
	D = aW
aB:
	b5 = m.G1
	if b5 == 0 {
		goto aC
	}
	ak = B
	E = C
	F = v
aD:
	b7 = m.G1
	if b7 == 0 {
		goto aE
	}
	am = ak
aF:
	b8 = m.G1
	a0 = 0
	if base.B2i32(b8 == a0)|base.B2i32(S == a0) != 0 {
		goto aG
	}
aH:
	ca = m.G1
	if ca == 0 {
		goto aI
	}
	a1 = am
aJ:
	cb = m.G1
	if cb == 0 {
		goto aK
	}
	G = a1
	H = E
	I = F
e:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(S == 1) != 0 {
		goto aL
	}
aM:
	cg = m.G1
	if cg == 0 {
		goto aN
	}
	a4 = G
	a5 = H
	a6 = I
aO:
	ch = m.G1
	if ch == 0 {
		goto aP
	}
	an = a4
aQ:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(S == 2) != 0 {
		goto aR
	}
aS:
	cm = m.G1
	if cm == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cw = m.G1
	if cw == 1 {
		f = y
		g = R
		h = l
		j = r
		i = 3
		goto a
	}
	c = a7
	goto G
aw:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 20
	bQ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	bS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(A)+16))
	n = bR
	B = bS
	C = bV
	aV = bT
	aW = bU
	goto ax
f:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ar
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(J))) = n
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ap
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 20
	a7 = 0
	goto j
ay:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	S = b2
	goto az
aA:
	b4 = m.G0
	aX = b4 - 16
	m.G0 = aX
	v = base.B2i32(n == 0)
	D = aX
	goto aB
aC:
	if v != 0 {
		G = B
		H = C
		I = v
		goto e
	}
	if n&3 != 0 {
		G = B
		H = C
		I = v
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b6&31 != 12 {
		G = B
		H = C
		I = v
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n+16)))
	aZ = aY & -2
	ak = aZ
	E = aY
	F = aZ
	goto aD
aE:
	T = ak
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 27866096 {
		a1 = T
		goto aJ
	}
	al = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if al != 0 {
		T = al
		goto aU
	}
	am = al
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5019(m, F, 27866096)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		ao = am
		ap = E
		aq = F
		ar = 0
		goto f
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	a2 = n + 20
	if E&1 == 0 {
		goto aV
	}
	U = a2
aW:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(U+28))))
	if cd&14336 != 6144 {
		a4 = U
		a5 = E
		a6 = F
		goto aO
	}
	m.G0 = D + 16
	a7 = U
	goto j
aV:
	cc = *(*int32)(unsafe.Add(a, uint32(a2)))
	U = cc
	goto aW
aL:
	m.StepsLeft = b - 1
	Fn5020(m, n, 25266916)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cf = m.G1
	if cf == a3 {
		ao = G
		ap = H
		aq = I
		ar = a3
		goto f
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	ci = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	cj = Fn7518(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D))) = cj
	an = ci
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4979(m, an, 25385898, D)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		ao = an
		ap = a5
		aq = a6
		ar = 2
		goto f
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	a8 = base.I32_wrap_i64(r)
	q = a8
	V = a8 & 1
	goto I
J:
	if V != 0 {
		W = V
		goto b
	}
	cz = base.B2i32(q == 0)
	if q == 0 {
		W = cz
		goto b
	}
	as = q & 2
	if as != 0 {
		W = as
		goto b
	}
	at = as
	goto K
L:
	m.StepsLeft = b - 1
	Fn5546(m, d, q)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		f = c
		g = q
		h = at
		j = r
		i = 4
		goto a
	}
	goto M
N:
	dG = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = dH
	aL = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c+8))) = aL
	a9 = base.I32_wrap_i64(aL)
	K = a9
	X = base.B2i32(a9 == 0)
	x = aL
	goto O
P:
	if X != 0 {
		aw = X
		goto g
	}
	au = K & 3
	if au != 0 {
		aw = au
		goto g
	}
	av = au
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5546(m, d, K)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		f = c
		g = K
		h = av
		j = x
		i = 5
		goto a
	}
	goto S
T:
	ba = *(*int32)(unsafe.Add(a, uint32(c+12)))
	L = ba
	Y = base.B2i32(ba == 0)
	goto U
V:
	if Y != 0 {
		az = Y
		goto h
	}
	ax = L & 3
	if ax != 0 {
		az = ax
		goto h
	}
	ay = ax
	goto W
X:
	m.StepsLeft = b - 1
	Fn5546(m, d, L)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		f = c
		g = L
		h = ay
		j = x
		i = 6
		goto a
	}
	goto Y
Z:
	bb = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = bb
	Z = base.B2i32(bb == 0)
	goto aa
ab:
	if Z != 0 {
		aC = Z
		goto i
	}
	aA = N & 3
	if aA != 0 {
		aC = aA
		goto i
	}
	aB = aA
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5546(m, d, N)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		f = c
		g = N
		h = aB
		j = x
		i = 7
		goto a
	}
	goto ae
af:
	bc = *(*int32)(unsafe.Add(a, uint32(c+20)))
	O = bc
	aa = base.B2i32(bc == 0)
	goto ag
ah:
	if aa != 0 {
		goto c
	}
	if O&3 != 0 {
		goto c
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5546(m, d, O)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		f = c
		g = O
		h = aa
		j = x
		i = 8
		goto a
	}
	goto c
ak:
	bd = c + 28
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	cU = cT&51199 | 2048
	*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(cU)
	m.G0 = k + 32
	m.StepsLeft = b
	return d
am:
	cW = m.G1
	if cW == 2 {
		goto aX
	}
	ac = ab
	aG = 1
	aH = 7
aY:
	c4 = m.G1
	if c4 == 2 {
		goto aZ
	}
	aI = 0
a0:
	db = m.G1
	be = 0
	if base.B2i32(db == be)|base.B2i32(aI == be) != 0 {
		goto a1
	}
	aJ = ac
a2:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(aI == 1) != 0 {
		goto a3
	}
a4:
	dg = m.G1
	if dg == 0 {
		goto a5
	}
a6:
	dq = m.G1
	if dq == 1 {
		f = ab
		g = aD
		h = aE
		j = aM
		i = 9
		goto a
	}
	goto an
aX:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	ac = c1
	aG = c2
	aH = c3
	goto aY
k:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bh
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bg
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aH
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 12
	goto a6
aZ:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aI = da
	goto a0
a1:
	m.StepsLeft = b - 1
	dc = Fn10738(m, ac, aG, aH)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		bg = ac
		bh = 0
		goto k
	}
	aJ = dc
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5150(m, aJ)
	a = m.M
	b = m.StepsLeft
	bf = 1
	df = m.G1
	if df == bf {
		bg = aJ
		bh = bf
		goto k
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = b - 1
	Fn5120(m, d)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		f = ad
		g = ae
		h = af
		j = ag
		i = 10
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bk, bl, bm, bn, bo, r, bp, bq, br, bs, bt, bu, c, X, ax int32
	var ay, A, B, bv, bw, bx, by, bz, bA, bB, d, bC, az, Y, s, C int32
	var e, bD, bE, aA, aB, Z, p, t, bF, D, aC, aa, ab, ac, bG, aD int32
	var bH, bI, ad, u, bJ, aE, bK, L, f, N, bL, ae, bM, bN, bO, bP int32
	var bQ, aF, bR, bS, O, aG, bT, bU, bV, bW, bX, bY, bZ, aH, b0, aI int32
	var q, aJ, b1, b2, b3, aK, b4, b5, af, b6, aL, b7, b8, b9, ca, cb int32
	var cc, cd, aM, ce, cf, cg, aN, aO, ch, aP, ci, aQ, ag, cj, ah, ck int32
	var cl, ai, aj, cm, o, ak, g, cn, aR, co, cp, cq, cr, cs, aS, ct int32
	var cu, P, aT, cv, al, cw, cx, cy, cz, cA, cB, cC, cD, aU, cE, cF int32
	var am, cG, aV, aW, aX, cH, cI, aY, cJ, cK, cL, cM, cN, cO, aZ, cP int32
	var cQ, cR, a0, cS, Q, cT, a1, cU, cV, cW, cX, cY, a2, cZ, c0, R int32
	var a3, c1, c2, c3, c4, c5, c6, c7, a4, c8, c9, a5, E, da, db, an int32
	var a6, dc, ao, a7, ap, dd, a8, de, df, aq, dg, dh, di, dj, dk, dl int32
	var dm, a9, dn, do, dp, ba, dq, ar, dr, S, T, ds, bb, dt, du, U int32
	var dv, dw, v, dx, dy, dz, w, dA, bc, dB, dC, bd, dD, F, G, dE int32
	var dF, dG, V, dH, dI, x, H, I, J, K, dJ, dK, dL, be, as, at int32
	var au, av, dM, dN, W, dO, dP, dQ, bf, bg, bh, bi, bj, dR, dS, aw int32
	var dT, dU, dV, h, i, j, k, l, n, dW, dX, dY, dZ, d0, d1, y int32
	var d2, d3, d4 int32
	z = 0
	bk = m.G1
	if bk == 2 {
		goto i
	}
	c = l0
	X = l1
	ax = z
	ay = z
	A = z
	B = z
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	d = z
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	s = X
	C = ax
	e = ay
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	Z = s
	p = C
	t = B
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	ab = Z
	ac = A
r:
	bG = m.G1
	aD = 0
	if base.B2i32(bG == aD)|base.B2i32(d == aD) != 0 {
		goto s
	}
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	ad = ab
	u = ac
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	f = c
	N = ad
x:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	aP = N
z:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	o = aP
	ak = p
	g = t
B:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	Q = ak
D:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	ar = Q
F:
	dr = m.G1
	if dr == 0 {
		goto G
	}
	S = ar
	T = u
H:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
	U = S
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	v = T
L:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
	w = o
N:
	dA = m.G1
	if dA == 0 {
		goto O
	}
	F = w
	G = U
P:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
	V = f
R:
	dH = m.G1
	if dH == 0 {
		goto S
	}
	x = V
	H = F
	I = G
	J = v
	K = g
b:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 7) != 0 {
		goto T
	}
U:
	dL = m.G1
	if dL == 0 {
		goto V
	}
	be = x
	as = H
	at = I
	au = J
	av = K
W:
	dM = m.G1
	if dM == 0 {
		goto X
	}
	W = be
Y:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(d == 8) != 0 {
		goto Z
	}
aa:
	dQ = m.G1
	if dQ == 0 {
		goto ab
	}
	bf = W
	bg = as
	bh = at
	bi = au
	bj = av
ac:
	dR = m.G1
	if dR == 0 {
		goto ad
	}
	aw = bf
ae:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 9) != 0 {
		goto af
	}
ag:
	dV = m.G1
	if dV == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	br = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bp
	X = bu
	ax = bq
	ay = br
	A = bs
	B = bt
	goto j
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = n
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = l
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 24
	m.StepsLeft = b
	return 0
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	d = bB
	goto l
m:
	az = m.G0
	Y = az - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = X
	s = base.B2i32(c == 0)
	C = az
	e = Y
	goto n
o:
	if s != 0 {
		x = c
		H = s
		I = C
		J = A
		K = B
		goto b
	}
	if c&3 != 0 {
		x = c
		H = s
		I = C
		J = A
		K = B
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&31 != 12 {
		x = c
		H = s
		I = C
		J = A
		K = B
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = aA & -2
	Z = aB
	p = aB
	t = aA
	goto p
q:
	D = Z
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(D == 27868272)
	if D == 27868272 {
		ad = D
		u = aC
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if aa != 0 {
		D = aa
		goto ai
	}
	ab = aa
	ac = aC
	goto r
s:
	m.StepsLeft = b - 1
	Fn5019(m, p, 27868272)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		h = c
		i = ab
		j = p
		k = ac
		l = t
		n = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aE = c + 20
	if t&1 == 0 {
		goto aj
	}
	L = aE
ak:
	if L == 0 {
		be = L
		as = ad
		at = p
		au = u
		av = t
		goto W
	}
	f = L
	N = e + 4
	goto x
aj:
	bK = *(*int32)(unsafe.Add(a, uint32(aE)))
	L = bK
	goto ak
y:
	ae = 0
	bM = m.G1
	if bM == 2 {
		goto al
	}
	O = N
	aG = ae
am:
	bT = m.G1
	if bT == 2 {
		goto an
	}
	aH = ae
ao:
	b0 = m.G1
	if b0 == 0 {
		goto ap
	}
	q = aG
	aJ = ae
aq:
	b1 = m.G1
	if b1 == 0 {
		goto ar
	}
as:
	b3 = m.G1
	aK = 0
	if base.B2i32(b3 == aK)|base.B2i32(aH == aK) != 0 {
		goto at
	}
	af = q
au:
	b6 = m.G1
	if b6 == 0 {
		goto av
	}
aw:
	aL = af
ax:
	b7 = m.G1
	if b7 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = 1
	ch = m.G1
	if ch == aO {
		h = f
		i = N
		j = p
		k = u
		l = t
		n = aO
		goto a
	}
	aP = aN
	goto z
al:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(aF)))
	bS = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	O = bR
	aG = bS
	goto am
az:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = O
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = q
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	aN = 0
	goto c
an:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aH = bZ
	goto ao
ap:
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	q = aI
	aJ = base.B2i32(aI == 0)
	goto aq
ar:
	if aJ != 0 {
		goto d
	}
	if q&3 != 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b2&31 == 5 {
		aL = q
		goto ax
	}
d:
	goto as
at:
	m.StepsLeft = b - 1
	b4 = Fn7561(m, q, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto az
	}
	af = b4
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(O))) = af
	goto aw
ay:
	aN = aL
	goto c
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+68)))
	if aQ == 0 {
		ai = p
		aj = 25403579
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cj = *(*int32)(unsafe.Add(a, uint32(ag+44)))
	ah = base.B2i32(cj != 2)
	if ah == 0 {
		goto aA
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ai = ah
	aj = cl
e:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = cm
	ak = ai
	g = aj
	goto B
aA:
	ck = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = ah
	aj = ck
	goto e
C:
	aR = 0
	co = m.G1
	if co == 2 {
		goto aB
	}
	P = g
	aT = aR
aC:
	cv = m.G1
	if cv != 0 {
		goto aD
	}
	al = 0
aE:
	cw = m.G1
	cx = m.G1
	if cx == 2 {
		goto aF
	}
	aU = aR
aG:
	if base.B2i32(cw == 0)|base.B2i32(aU == 0) != 0 {
		goto aH
	}
	am = P
aI:
	cG = m.G1
	if cG == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cS = m.G1
	if cS == 1 {
		h = f
		i = o
		j = ak
		k = u
		l = g
		n = 2
		goto a
	}
	Q = a0
	goto D
aK:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = P
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = al
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	a0 = 0
	goto f
aB:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aS)))
	cu = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	P = ct
	aT = cu
	goto aC
aD:
	al = aT
	goto aE
aF:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aU = cD
	goto aG
aH:
	m.StepsLeft = b - 1
	cE = Fn4505(m, P)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto aK
	}
	am = cE
	goto aI
aJ:
	aV = 0
	if aV < am {
		goto aL
	}
	aW = aV
aM:
	aX = aW & 16777215
	cH = *(*int32)(unsafe.Add(a, _consts[58]))
	if aX < cH {
		goto aN
	}
	aY = al
aO:
	a0 = aY
	goto f
aL:
	aW = am
	goto aM
aN:
	cI = *(*int32)(unsafe.Add(a, uint32(aX<<4)+uint32(_consts[59])))
	aY = cI
	goto aO
E:
	a1 = 0
	cU = m.G1
	if cU == 2 {
		goto aP
	}
	R = Q
	a3 = a1
aQ:
	c1 = m.G1
	if c1 == 2 {
		goto aR
	}
	a4 = a1
aS:
	c8 = m.G1
	if c8 == 0 {
		goto aT
	}
	E = a3
aU:
	da = m.G1
	if da == 0 {
		goto aV
	}
	ap = R
aW:
	dd = m.G1
	a8 = 0
	if base.B2i32(dd == a8)|base.B2i32(a4 == a8) != 0 {
		goto aX
	}
aY:
	df = m.G1
	if df == 0 {
		goto aZ
	}
	aq = ap
g:
	dg = m.G1
	if dg == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dq = m.G1
	if dq == 1 {
		h = f
		i = o
		j = Q
		k = u
		l = g
		n = 3
		goto a
	}
	ar = ba
	goto F
aP:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 8
	cY = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	R = cZ
	a3 = c0
	goto aQ
a1:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ap
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = E
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	ba = 0
	goto h
aR:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a4 = c7
	goto aS
aT:
	c9 = m.G0
	a5 = c9 - 16
	m.G0 = a5
	E = a5
	goto aU
aV:
	if R == 0 {
		goto a2
	}
	db = *(*int32)(unsafe.Add(a, uint32(R+68)))
	an = db & 16777215
	a6 = base.B2i32(255 < uint32(an))
	if a6 == 0 {
		goto a3
	}
	a7 = a6
a4:
	*(*int32)(unsafe.Add(a, uint32(E))) = an
	ap = a7
	goto aW
a2:
	aq = 2
	goto g
a3:
	dc = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	ao = Fn3937(m, dc, an)
	a = m.M
	b = m.StepsLeft
	if ao != 2 {
		aq = ao
		goto g
	}
	a7 = ao
	goto a4
aX:
	m.StepsLeft = b - 1
	Fn5009(m, 25183922, E)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto a1
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.G0 = E + 16
	ba = aq
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	S = e + 12
	T = e + 8
	goto H
I:
	bb = 1
	m.StepsLeft = b - 1
	dt = Fn10420(m, bb, S, T, 0, 2)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == bb {
		h = f
		i = o
		j = S
		k = T
		l = g
		n = 4
		goto a
	}
	U = dt
	goto J
K:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = dw
	goto L
M:
	m.StepsLeft = b - 1
	dy = Fn10421(m, v, o, U)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = f
		i = o
		j = U
		k = v
		l = g
		n = 5
		goto a
	}
	w = dy
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	bc = w + 16
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if dB&32 != 0 {
		goto a5
	}
	bd = bc
a6:
	dD = *(*int32)(unsafe.Add(a, uint32(w+12)))
	F = dD
	G = bd
	goto P
a5:
	dC = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = dC
	goto a6
Q:
	m.StepsLeft = b - 1
	dF = Fn10399(m, f, G, F, g)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		h = f
		i = F
		j = G
		k = v
		l = g
		n = 6
		goto a
	}
	V = dF
	goto R
S:
	dI = base.B2i32(V == -1)
	if V == -1 {
		bf = dI
		bg = F
		bh = G
		bi = v
		bj = g
		goto ac
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return 2
T:
	m.StepsLeft = b - 1
	Fn5020(m, x, 25172565)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		h = x
		i = H
		j = I
		k = J
		l = K
		n = 7
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dN = *(*int32)(unsafe.Add(a, _consts[44]))
	W = dN
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4979(m, W, 25215095, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		h = W
		i = as
		j = at
		k = au
		l = av
		n = 8
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = dS
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4979(m, aw, 25249478, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		h = aw
		i = bg
		j = bh
		k = bi
		l = bj
		n = 9
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, d6, d7, d8, d9, ea, J, eb, ec, ed, ee, ef, n, c, o, cc int32
	var A, eg, eh, ei, ej, ek, el, em, p, en, aO, eo, ep, B, aP, eq int32
	var cd, aQ, er, es, et, eu, ev, K, ew, ex, ey, ez, eA, aR, L, v int32
	var ce, cf, eB, eC, eD, eE, eF, eG, eH, aS, eI, cg, N, ch, ci, cj int32
	var eJ, O, aT, aU, eK, eL, eM, aV, eN, eO, aW, aX, ao, aY, eP, ck int32
	var eQ, eR, f, eS, eT, eU, cl, eV, C, eW, eX, cm, cn, eY, eZ, e0 int32
	var e1, e2, e3, P, e4, e5, e6, co, e7, cp, e8, aZ, cq, e9, fa, a0 int32
	var fb, cr, cs, fc, ct, cu, cv, ap, cw, g, fd, e, fe, a1, ff, fg int32
	var fh, fi, fj, Q, fk, fl, fm, fn, fo, a2, R, w, cx, cy, fp, fq int32
	var fr, fs, ft, fu, fv, a3, fw, cz, S, cA, cB, cC, fx, T, a4, a5 int32
	var fy, fz, fA, a6, fB, fC, a7, a8, aq, a9, fD, cD, fE, fF, h, fG int32
	var fH, fI, cE, fJ, D, fK, fL, cF, cG, fM, fN, fO, fP, fQ, fR, U int32
	var fS, fT, fU, cH, cI, fV, i, fW, V, fX, W, fY, ba, fZ, f0, cJ int32
	var ar, f1, bb, cK, f2, f3, bc, cL, f4, f5, bd, cM, f6, f7, cN, as int32
	var f8, be, bf, bg, f9, cO, ga, bh, at, gb, bi, gc, gd, ge, gf, gg int32
	var bj, gh, gi, gj, au, cP, cQ, gk, gl, gm, gn, gp, gq, gr, cR, gs int32
	var gt, bk, bl, bm, gu, cS, gv, gw, cT, gx, gy, gz, gA, gB, gC, gD int32
	var bn, gE, gF, gG, cU, gH, E, gI, gJ, bo, gK, gL, gM, bp, gN, av int32
	var aw, bq, br, gO, bs, gP, gQ, gR, gS, gT, X, gU, gV, gW, gX, gY int32
	var bt, Y, x, cV, cW, gZ, g0, g1, g2, g3, g4, g5, bu, g6, cX, Z int32
	var cY, cZ, c0, g7, aa, bv, bw, g8, g9, ha, bx, hb, hc, by, bz, ax int32
	var bA, hd, c1, he, hf, j, hg, hh, hi, c2, hj, F, hk, hl, c3, c4 int32
	var hm, hn, ho, hp, hq, hr, ab, hs, ht, hu, c5, hv, c6, c7, ay, c8 int32
	var c9, hw, bB, da, hx, hy, hz, az, aA, bC, bD, hA, bE, hB, hC, hD int32
	var hE, hF, ac, hG, hH, hI, hJ, hK, bF, ad, y, db, dc, hL, hM, hN int32
	var hO, hP, hQ, hR, bG, hS, dd, ae, de, df, dg, hT, af, bH, bI, hU int32
	var hV, hW, bJ, hX, hY, bK, bL, aB, bM, hZ, dh, h0, h1, k, h2, h3 int32
	var h4, di, h5, G, h6, h7, dj, dk, h8, h9, ia, ib, ic, id, ag, ie int32
	var ig, ih, dl, ii, dm, dn, aC, do, dp, ij, bN, dq, ik, il, im, aD int32
	var aE, bO, bP, in, bQ, io, ip, iq, ir, is, ah, it, iu, iv, iw, ix int32
	var bR, ai, z, dr, ds, iy, iz, iA, iB, iC, iD, iE, bS, iF, dt, aj int32
	var du, dv, dw, iG, ak, bT, bU, iH, iI, iJ, bV, iK, iL, bW, bX, aF int32
	var bY, iM, dx, iN, iO, l, iP, iQ, iR, dy, iS, H, iT, iU, dz, dA int32
	var iV, iW, iX, iY, iZ, i0, al, i1, i2, i3, dB, i4, dC, dD, aG, dE int32
	var dF, i5, bZ, dG, i6, i7, i8, dH, aH, I, dI, i9, b0, ja, jb, dJ int32
	var jc, aI, jd, je, jf, jg, jh, b1, ji, jj, jk, b2, dK, dL, jl, jm int32
	var jn, jo, jp, jq, jr, dM, js, dN, dO, dP, b3, am, dQ, aJ, jt, ju int32
	var dR, dS, b4, dT, b5, jv, b6, dU, dV, jw, jx, dW, dX, b7, dY, jy int32
	var b8, aK, b9, jz, dZ, jA, jB, d0, d1, jC, jD, jE, jF, jG, jH, jI int32
	var ca, jJ, jK, jL, d2, jM, d3, d, jN, q, r, s, t, u, jO, jP int32
	var jQ, jR, jS, jT, an, jU, jV, jW int32
	var d4, aL, d5, cb, aM int64
	aN = 0
	d6 = m.G1
	if d6 == 2 {
		goto H
	}
	n = l0
	c = l1
	o = l2
	cc = aN
	A = aN
I:
	eg = m.G1
	if eg == 2 {
		goto J
	}
	p = aN
K:
	en = m.G1
	if en != 0 {
		goto L
	}
	aO = base.B2i32(c == 0)
M:
	eo = m.G1
	if eo == 0 {
		goto N
	}
	aP = aO
O:
	eq = m.G1
	cd = 0
	if base.B2i32(eq == cd)|base.B2i32(p == cd) != 0 {
		goto P
	}
	cp = n
Q:
	e8 = m.G1
	if e8 == 0 {
		goto R
	}
	aZ = cp
	cq = aP
S:
	e9 = m.G1
	if e9 == 0 {
		goto T
	}
	cr = aZ
	cs = cq
U:
	fc = m.G1
	if fc == 0 {
		goto V
	}
	cu = cs
	cv = A
W:
	ap = cr
	cw = cu
	g = cv
X:
	fd = m.G1
	if fd != 0 {
		goto Y
	}
	e = 10
Z:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(p == 1) != 0 {
		goto aa
	}
	i = o
ab:
	fW = m.G1
	if fW == 0 {
		goto ac
	}
	bh = ap
	at = i
ad:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(p == 2) != 0 {
		goto ae
	}
	E = e
af:
	gI = m.G1
	if gI == 0 {
		goto ag
	}
	bo = bh
ah:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(p == 3) != 0 {
		goto ai
	}
	bp = bo
aj:
	gN = m.G1
	if gN == 0 {
		goto ak
	}
	av = bp
	aw = at
	bq = E
	br = g
al:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(p == 4) != 0 {
		goto am
	}
	c6 = aw
an:
	c7 = av
	ay = c6
	c8 = bq
	c9 = br
ao:
	hw = m.G1
	if hw == 0 {
		goto ap
	}
	az = c7
	aA = ay
	bC = c8
	bD = c9
aq:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(p == 5) != 0 {
		goto ar
	}
	dm = aA
as:
	dn = az
	aC = dm
	do = bC
	dp = bD
at:
	ij = m.G1
	if ij == 0 {
		goto au
	}
	aD = dn
	aE = aC
	bO = do
	bP = dp
av:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(p == 6) != 0 {
		goto aw
	}
	dC = aE
ax:
	dD = aD
	aG = dC
	dE = bO
	dF = bP
ay:
	i5 = m.G1
	if i5 == 0 {
		goto az
	}
	dH = dD
	aH = aG
	I = dE
	dI = dF
aA:
	i9 = m.G1
	if i9 == 0 {
		goto aB
	}
	dJ = aH
aC:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(p == 7) != 0 {
		goto aD
	}
	d3 = I
aE:
	d = d3
a:
	jN = m.G1
	if jN == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 20
	ea = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(J)))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(J)+4))
	n = eb
	c = ef
	o = ec
	cc = ed
	A = ee
	goto I
b:
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = u
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 4
	jT = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(an))) = q
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = t
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 20
	m.StepsLeft = b
	return 0
J:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	p = em
	goto K
L:
	aO = cc
	goto M
N:
	if aO == 0 {
		goto aG
	}
aH:
	B = base.I32_rotl(c, int32(31))
	switch B {
	case 0:
		aD = n
		aE = o
		bO = B
		bP = A
		goto av
	case 1:
		av = n
		aw = o
		bq = B
		br = A
		goto al
	default:
		cr = n
		cs = B
		goto U
	case 3:
		az = n
		aA = o
		bC = B
		bD = A
		goto aq
	case 5:
		goto aI
	}
aG:
	ep = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		aZ = n
		cq = ep
		goto S
	}
	goto aH
aI:
	aP = B
	goto O
P:
	aQ = 0
	er = m.G1
	if er == 2 {
		goto aJ
	}
	aR = n
	L = o
	v = c
	ce = aQ
	cf = aQ
aK:
	eB = m.G1
	if eB == 2 {
		goto aL
	}
	aS = aQ
aM:
	eI = m.G1
	if eI == 0 {
		goto aN
	}
	O = v
	aT = ce
	aU = cf
aO:
	eK = m.G1
	if eK == 0 {
		goto aP
	}
	aW = aR
	aX = L
	ao = O
	aY = aT
aQ:
	eP = m.G1
	ck = 0
	if base.B2i32(eP == ck)|base.B2i32(aS == ck) != 0 {
		goto aR
	}
	f = aY
aS:
	eS = m.G1
	if eS == 0 {
		goto aT
	}
aU:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aS == 1) != 0 {
		goto aV
	}
aW:
	C = f
c:
	eW = m.G1
	if eW == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e7 = m.G1
	if e7 == 1 {
		q = n
		r = o
		s = aP
		t = A
		u = 0
		goto b
	}
	cp = co
	goto Q
aJ:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 20
	ev = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(K)))
	ex = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(K)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aR = ew
	L = eA
	v = ex
	ce = ey
	cf = ez
	goto aK
o:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = cn
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aW
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aU
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 20
	co = 0
	goto n
aL:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aS = eH
	goto aM
aN:
	if v == 0 {
		goto p
	}
	if v&3 != 0 {
		goto p
	}
	N = v + 4
h:
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	ci = 4
	cj = *(*int32)(unsafe.Add(a, uint32(L+ci)))
	eJ = *(*int32)(unsafe.Add(a, uint32(cj+ci)))
	O = cj
	aT = base.B2i32(ch != eJ)
	aU = ch
	goto aO
p:
	switch v {
	case 0:
		N = 28505444
		goto h
	default:
	case 2:
		goto aY
	case 6:
		goto aZ
	}
	if v&1 != 0 {
		goto a0
	}
	cg = 28506972
a1:
	N = cg
	goto h
aZ:
	N = 28505440
	goto h
aY:
	N = 28505436
	goto h
a0:
	cg = 28505372
	goto a1
aP:
	if aT != 0 {
		goto a2
	}
	eL = *(*int32)(unsafe.Add(a, uint32(O+8)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+2)))
	if eM&128 == 0 {
		C = O
		goto c
	}
a2:
	aV = 27869536
	if O == aV {
		C = aV
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	eO = *(*int32)(unsafe.Add(a, uint32(L)))
	aW = L + 4
	aX = eO
	ao = eN
	aY = aV
	goto aQ
aR:
	m.StepsLeft = b - 1
	eQ = Fn10761(m, aX, aU)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		cm = aY
		cn = 0
		goto o
	}
	f = eQ
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(aW))) = f
	if ao == 0 {
		C = f
		goto c
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if eT&64 != 0 {
		C = f
		goto c
	}
	if f&3 != 0 {
		C = f
		goto c
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5546(m, ao, f)
	a = m.M
	b = m.StepsLeft
	cl = 1
	eV = m.G1
	if eV == cl {
		cm = f
		cn = cl
		goto o
	}
	goto aW
aX:
	eX = *(*int32)(unsafe.Add(a, uint32(C+8)))
	co = eX
	goto n
R:
	m.StepsLeft = b
	return 10
T:
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = fa & 31
	fb = base.B2i32(a0 != 5)
	if a0 != 5 {
		ap = aZ
		cw = fb
		g = a0
		goto X
	}
	m.StepsLeft = b
	return c
V:
	ct = c & 1
	cu = ct
	cv = ct | 20
	goto W
Y:
	e = cw
	goto Z
aa:
	a1 = 0
	ff = m.G1
	if ff == 2 {
		goto a3
	}
	a2 = ap
	R = o
	w = c
	cx = a1
	cy = a1
a4:
	fp = m.G1
	if fp == 2 {
		goto a5
	}
	a3 = a1
a6:
	fw = m.G1
	if fw == 0 {
		goto a7
	}
	T = w
	a4 = cx
	a5 = cy
a8:
	fy = m.G1
	if fy == 0 {
		goto a9
	}
	a7 = a2
	a8 = R
	aq = T
	a9 = a4
ba:
	fD = m.G1
	cD = 0
	if base.B2i32(fD == cD)|base.B2i32(a3 == cD) != 0 {
		goto bb
	}
	h = a9
bc:
	fG = m.G1
	if fG == 0 {
		goto bd
	}
be:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(a3 == 1) != 0 {
		goto bf
	}
bg:
	D = h
d:
	fK = m.G1
	if fK == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cI = 1
	fV = m.G1
	if fV == cI {
		q = ap
		r = o
		s = e
		t = g
		u = cI
		goto b
	}
	i = cH
	goto ab
a3:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 20
	fj = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(Q)))
	fl = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a2 = fk
	R = fo
	w = fl
	cx = fm
	cy = fn
	goto a4
r:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = cG
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a7
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cF
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = a5
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 20
	cH = 0
	goto q
a5:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	a3 = fv
	goto a6
a7:
	if w == 0 {
		goto s
	}
	if w&3 != 0 {
		goto s
	}
	S = w + 4
i:
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	cB = 4
	cC = *(*int32)(unsafe.Add(a, uint32(R+cB)))
	fx = *(*int32)(unsafe.Add(a, uint32(cC+cB)))
	T = cC
	a4 = base.B2i32(cA != fx)
	a5 = cA
	goto a8
s:
	switch w {
	case 0:
		S = 28505444
		goto i
	default:
	case 2:
		goto bi
	case 6:
		goto bj
	}
	if w&1 != 0 {
		goto bk
	}
	cz = 28506972
bl:
	S = cz
	goto i
bj:
	S = 28505440
	goto i
bi:
	S = 28505436
	goto i
bk:
	cz = 28505372
	goto bl
a9:
	if a4 != 0 {
		goto bm
	}
	fz = *(*int32)(unsafe.Add(a, uint32(T+8)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+2)))
	if fA&128 == 0 {
		D = T
		goto d
	}
bm:
	a6 = 27869536
	if T == a6 {
		D = a6
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	fC = *(*int32)(unsafe.Add(a, uint32(R)))
	a7 = R + 4
	a8 = fC
	aq = fB
	a9 = a6
	goto ba
bb:
	m.StepsLeft = b - 1
	fE = Fn10761(m, a8, a5)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		cF = a9
		cG = 0
		goto r
	}
	h = fE
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(a7))) = h
	if aq == 0 {
		D = h
		goto d
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if fH&64 != 0 {
		D = h
		goto d
	}
	if h&3 != 0 {
		D = h
		goto d
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5546(m, aq, h)
	a = m.M
	b = m.StepsLeft
	cE = 1
	fJ = m.G1
	if fJ == cE {
		cF = h
		cG = cE
		goto r
	}
	goto bg
bh:
	fL = *(*int32)(unsafe.Add(a, uint32(D+8)))
	cH = fL
	goto q
ac:
	V = g - 2
	switch V {
	case 0, 1:
	default:
		d = e
		goto a
	case 15:
		c7 = V
		ay = i
		c8 = e
		c9 = g
		goto ao
	case 16:
		dn = V
		aC = i
		do = e
		dp = g
		goto at
	case 17:
		dD = V
		aG = i
		dE = e
		dF = g
		goto ay
	case 18:
		goto bn
	case 19:
		dH = V
		aH = i
		I = e
		dI = g
		goto aA
	}
	if i == 0 {
		d = e
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+8)))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if f9&15 != 1 {
		d = e
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	ga = base.B2i32(cO != 3682)
	if cO != 3682 {
		d = e
		goto a
	}
	bh = ga
	at = bg
	goto ad
bn:
	if i == 0 {
		d = e
		goto a
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if fX&16 == 0 {
		d = e
		goto a
	}
	W = 0
	fY = m.G0
	ba = fY - 16
	if c == W {
		goto m
	}
	if c&3 != 0 {
		goto m
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if fZ&31 != 20 {
		goto m
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bf = f0
t:
	m.StepsLeft = b
	return bf
m:
	if 44799 < uint32(c) {
		goto bo
	}
	cJ = 8
bp:
	ar = int32(uint32(c) >> (uint(cJ) % 32))
	if ar == 0 {
		be = W
		goto u
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(f1) <= uint32(ar) {
		be = W
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = bb
	cK = bb + 20
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bb+16))))
	if f2&1 == 0 {
		goto bq
	}
	bc = cK
br:
	cL = int32(uint32(ar) >> 9)
	f4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(f4) <= uint32(cL) {
		as = W
		goto v
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(f5+cL<<2)))
	if bd == 0 {
		as = W
		goto v
	}
	cM = bd + 20
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(bd+16))))
	if f6&1 == 0 {
		goto bs
	}
	cN = cM
bt:
	as = cN + ar&511<<3 + 8
v:
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = ba + 12
	if as == 0 {
		goto bu
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(as+4)))
	be = f8
u:
	bf = be
	goto t
bo:
	cJ = 12
	goto bp
bq:
	f3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	bc = f3
	goto br
bs:
	f7 = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = f7
	goto bt
bu:
	bf = 0
	goto t
ae:
	bi = 0
	gc = m.G1
	if gc == 2 {
		goto bv
	}
	au = c
	cP = bi
	cQ = bi
bw:
	gk = m.G1
	if gk == 2 {
		goto bx
	}
	cR = bi
by:
	gs = m.G1
	if gs == 0 {
		goto bz
	}
	bl = cP
	bm = cQ
bA:
	gu = m.G1
	cS = 0
	if base.B2i32(gu == cS)|base.B2i32(cR == cS) != 0 {
		goto bB
	}
	cT = au
bC:
	gx = m.G1
	if gx == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gH = m.G1
	if gH == 1 {
		q = bh
		r = at
		s = e
		t = g
		u = 2
		goto b
	}
	E = cU
	goto af
bv:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 12
	gg = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(bj)))
	gi = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	au = gh
	cP = gj
	cQ = gi
	goto bw
bE:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = au
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bl
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 12
	cU = 0
	goto w
bx:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cR = gr
	goto by
bz:
	gt = m.G0
	bk = gt - 16
	m.G0 = bk
	bl = bk + 15
	bm = bk
	goto bA
bB:
	m.StepsLeft = b - 1
	gv = Fn10491(m, au, bl)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto bE
	}
	cT = gv
	goto bC
bD:
	m.G0 = bm + 16
	cU = cT
	goto w
ag:
	gJ = base.B2i32(E != 2)
	if E != 2 {
		d = E
		goto a
	}
	bo = gJ
	goto ah
ai:
	m.StepsLeft = b - 1
	gL = Fn7547(m, c)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		q = bo
		r = at
		s = E
		t = g
		u = 3
		goto b
	}
	bp = gL
	goto aj
ak:
	m.StepsLeft = b
	return bp
am:
	bs = 0
	gP = m.G1
	if gP == 2 {
		goto bF
	}
	bt = av
	Y = aw
	x = c
	cV = bs
	cW = bs
bG:
	gZ = m.G1
	if gZ == 2 {
		goto bH
	}
	bu = bs
bI:
	g6 = m.G1
	if g6 == 0 {
		goto bJ
	}
	aa = x
	bv = cV
	bw = cW
bK:
	g8 = m.G1
	if g8 == 0 {
		goto bL
	}
	by = bt
	bz = Y
	ax = aa
	bA = bv
bM:
	hd = m.G1
	c1 = 0
	if base.B2i32(hd == c1)|base.B2i32(bu == c1) != 0 {
		goto bN
	}
	j = bA
bO:
	hg = m.G1
	if hg == 0 {
		goto bP
	}
bQ:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(bu == 1) != 0 {
		goto bR
	}
bS:
	F = j
e:
	hk = m.G1
	if hk == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hv = m.G1
	if hv == 1 {
		q = av
		r = aw
		s = bq
		t = br
		u = 4
		goto b
	}
	c6 = c5
	goto an
bF:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 20
	gT = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(X)))
	gV = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(X)+16))
	gY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bt = gU
	Y = gY
	x = gV
	cV = gW
	cW = gX
	goto bG
y:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = c4
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = by
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bw
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 20
	c5 = 0
	goto x
bH:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	bu = g5
	goto bI
bJ:
	if x == 0 {
		goto z
	}
	if x&3 != 0 {
		goto z
	}
	Z = x + 4
j:
	cY = *(*int32)(unsafe.Add(a, uint32(Z)))
	cZ = 4
	c0 = *(*int32)(unsafe.Add(a, uint32(Y+cZ)))
	g7 = *(*int32)(unsafe.Add(a, uint32(c0+cZ)))
	aa = c0
	bv = base.B2i32(cY != g7)
	bw = cY
	goto bK
z:
	switch x {
	case 0:
		Z = 28505444
		goto j
	default:
	case 2:
		goto bU
	case 6:
		goto bV
	}
	if x&1 != 0 {
		goto bW
	}
	cX = 28506972
bX:
	Z = cX
	goto j
bV:
	Z = 28505440
	goto j
bU:
	Z = 28505436
	goto j
bW:
	cX = 28505372
	goto bX
bL:
	if bv != 0 {
		goto bY
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+2)))
	if ha&128 == 0 {
		F = aa
		goto e
	}
bY:
	bx = 27869536
	if aa == bx {
		F = bx
		goto e
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	hc = *(*int32)(unsafe.Add(a, uint32(Y)))
	by = Y + 4
	bz = hc
	ax = hb
	bA = bx
	goto bM
bN:
	m.StepsLeft = b - 1
	he = Fn10761(m, bz, bw)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		c3 = bA
		c4 = 0
		goto y
	}
	j = he
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(by))) = j
	if ax == 0 {
		F = j
		goto e
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if hh&64 != 0 {
		F = j
		goto e
	}
	if j&3 != 0 {
		F = j
		goto e
	}
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn5546(m, ax, j)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	hj = m.G1
	if hj == c2 {
		c3 = j
		c4 = c2
		goto y
	}
	goto bS
bT:
	hl = *(*int32)(unsafe.Add(a, uint32(F+8)))
	c5 = hl
	goto x
ap:
	bB = 10
	if ay == 0 {
		d = bB
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if hx&15 != 1 {
		d = bB
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(da+8)))
	if hy != 3667 {
		d = bB
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b
	return hz
ar:
	bE = 0
	hB = m.G1
	if hB == 2 {
		goto bZ
	}
	bF = az
	ad = aA
	y = c
	db = bE
	dc = bE
b0:
	hL = m.G1
	if hL == 2 {
		goto b1
	}
	bG = bE
b2:
	hS = m.G1
	if hS == 0 {
		goto b3
	}
	af = y
	bH = db
	bI = dc
b4:
	hU = m.G1
	if hU == 0 {
		goto b5
	}
	bK = bF
	bL = ad
	aB = af
	bM = bH
b6:
	hZ = m.G1
	dh = 0
	if base.B2i32(hZ == dh)|base.B2i32(bG == dh) != 0 {
		goto b7
	}
	k = bM
b8:
	h2 = m.G1
	if h2 == 0 {
		goto b9
	}
ca:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(bG == 1) != 0 {
		goto cb
	}
cc:
	G = k
f:
	h6 = m.G1
	if h6 == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ii = m.G1
	if ii == 1 {
		q = az
		r = aA
		s = bC
		t = bD
		u = 5
		goto b
	}
	dm = dl
	goto as
bZ:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 20
	hF = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(ac)))
	hH = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	hK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bF = hG
	ad = hK
	y = hH
	db = hI
	dc = hJ
	goto b0
B:
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = dk
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 4
	id = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bK
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bI
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 20
	dl = 0
	goto A
b1:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	bG = hR
	goto b2
b3:
	if y == 0 {
		goto C
	}
	if y&3 != 0 {
		goto C
	}
	ae = y + 4
k:
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	df = 4
	dg = *(*int32)(unsafe.Add(a, uint32(ad+df)))
	hT = *(*int32)(unsafe.Add(a, uint32(dg+df)))
	af = dg
	bH = base.B2i32(de != hT)
	bI = de
	goto b4
C:
	switch y {
	case 0:
		ae = 28505444
		goto k
	default:
	case 2:
		goto ce
	case 6:
		goto cf
	}
	if y&1 != 0 {
		goto cg
	}
	dd = 28506972
ch:
	ae = dd
	goto k
cf:
	ae = 28505440
	goto k
ce:
	ae = 28505436
	goto k
cg:
	dd = 28505372
	goto ch
b5:
	if bH != 0 {
		goto ci
	}
	hV = *(*int32)(unsafe.Add(a, uint32(af+8)))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(hV)+2)))
	if hW&128 == 0 {
		G = af
		goto f
	}
ci:
	bJ = 27869536
	if af == bJ {
		G = bJ
		goto f
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	hY = *(*int32)(unsafe.Add(a, uint32(ad)))
	bK = ad + 4
	bL = hY
	aB = hX
	bM = bJ
	goto b6
b7:
	m.StepsLeft = b - 1
	h0 = Fn10761(m, bL, bI)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		dj = bM
		dk = 0
		goto B
	}
	k = h0
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(bK))) = k
	if aB == 0 {
		G = k
		goto f
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if h3&64 != 0 {
		G = k
		goto f
	}
	if k&3 != 0 {
		G = k
		goto f
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5546(m, aB, k)
	a = m.M
	b = m.StepsLeft
	di = 1
	h5 = m.G1
	if h5 == di {
		dj = k
		dk = di
		goto B
	}
	goto cc
cd:
	h7 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	dl = h7
	goto A
au:
	bN = 10
	if aC == 0 {
		d = bN
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if ik&15 != 1 {
		d = bN
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(dq+8)))
	if il != 3725 {
		d = bN
		goto a
	}
	im = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b
	return im
aw:
	bQ = 0
	io = m.G1
	if io == 2 {
		goto cj
	}
	bR = aD
	ai = aE
	z = c
	dr = bQ
	ds = bQ
ck:
	iy = m.G1
	if iy == 2 {
		goto cl
	}
	bS = bQ
cm:
	iF = m.G1
	if iF == 0 {
		goto cn
	}
	ak = z
	bT = dr
	bU = ds
co:
	iH = m.G1
	if iH == 0 {
		goto cp
	}
	bW = bR
	bX = ai
	aF = ak
	bY = bT
cq:
	iM = m.G1
	dx = 0
	if base.B2i32(iM == dx)|base.B2i32(bS == dx) != 0 {
		goto cr
	}
	l = bY
cs:
	iP = m.G1
	if iP == 0 {
		goto ct
	}
cu:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(bS == 1) != 0 {
		goto cv
	}
cw:
	H = l
g:
	iT = m.G1
	if iT == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	i4 = m.G1
	if i4 == 1 {
		q = aD
		r = aE
		s = bO
		t = bP
		u = 6
		goto b
	}
	dC = dB
	goto ax
cj:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 20
	is = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(ah)))
	iu = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	iw = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	ix = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bR = it
	ai = ix
	z = iu
	dr = iv
	ds = iw
	goto ck
E:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = dA
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bW
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bU
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 20
	dB = 0
	goto D
cl:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	bS = iE
	goto cm
cn:
	if z == 0 {
		goto F
	}
	if z&3 != 0 {
		goto F
	}
	aj = z + 4
l:
	du = *(*int32)(unsafe.Add(a, uint32(aj)))
	dv = 4
	dw = *(*int32)(unsafe.Add(a, uint32(ai+dv)))
	iG = *(*int32)(unsafe.Add(a, uint32(dw+dv)))
	ak = dw
	bT = base.B2i32(du != iG)
	bU = du
	goto co
F:
	switch z {
	case 0:
		aj = 28505444
		goto l
	default:
	case 2:
		goto cy
	case 6:
		goto cz
	}
	if z&1 != 0 {
		goto cA
	}
	dt = 28506972
cB:
	aj = dt
	goto l
cz:
	aj = 28505440
	goto l
cy:
	aj = 28505436
	goto l
cA:
	dt = 28505372
	goto cB
cp:
	if bT != 0 {
		goto cC
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+2)))
	if iJ&128 == 0 {
		H = ak
		goto g
	}
cC:
	bV = 27869536
	if ak == bV {
		H = bV
		goto g
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	iL = *(*int32)(unsafe.Add(a, uint32(ai)))
	bW = ai + 4
	bX = iL
	aF = iK
	bY = bV
	goto cq
cr:
	m.StepsLeft = b - 1
	iN = Fn10761(m, bX, bU)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		dz = bY
		dA = 0
		goto E
	}
	l = iN
	goto cs
ct:
	*(*int32)(unsafe.Add(a, uint32(bW))) = l
	if aF == 0 {
		H = l
		goto g
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if iQ&64 != 0 {
		H = l
		goto g
	}
	if l&3 != 0 {
		H = l
		goto g
	}
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn5546(m, aF, l)
	a = m.M
	b = m.StepsLeft
	dy = 1
	iS = m.G1
	if iS == dy {
		dz = l
		dA = dy
		goto E
	}
	goto cw
cx:
	iU = *(*int32)(unsafe.Add(a, uint32(H+8)))
	dB = iU
	goto D
az:
	bZ = 10
	if aG == 0 {
		d = bZ
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if i6&15 != 1 {
		d = bZ
		goto a
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(dG+8)))
	if i7 != 3728 {
		d = bZ
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, _consts[99]))
	m.StepsLeft = b
	return i8
aB:
	if aH == 0 {
		d = I
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if ja&15 != 1 {
		d = I
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	if jb != 3538 {
		d = I
		goto a
	}
	dJ = b0
	goto aC
aD:
	aI = 0
	jd = m.G1
	if jd == 2 {
		goto cD
	}
	b2 = c
	dK = aI
	dL = aI
cE:
	jl = m.G1
	if jl == 2 {
		goto cF
	}
	dM = aI
cG:
	js = m.G1
	if js == 0 {
		goto cH
	}
	b3 = b2
	am = aI
	dQ = dK
	aJ = dL
cI:
	jt = m.G1
	if jt == 0 {
		goto cJ
	}
	aK = b3
	b9 = dQ
cK:
	jz = m.G1
	dZ = 0
	if base.B2i32(jz == dZ)|base.B2i32(dM == dZ) != 0 {
		goto cL
	}
	d0 = aK
cM:
	d1 = d0
cN:
	jC = m.G1
	if jC == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	jM = m.G1
	if jM == 1 {
		q = dH
		r = dJ
		s = I
		t = dI
		u = 7
		goto b
	}
	d3 = d2
	goto aE
cD:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 12
	jh = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(b1)))
	jj = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	b2 = ji
	dK = jj
	dL = jk
	goto cE
cP:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = 0
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aK
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = aJ
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 12
	d2 = 0
	goto G
cF:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	dM = jr
	goto cG
cH:
	dN = m.G0
	dO = dN - 48
	m.G0 = dO
	dP = b2 >> 1
	b3 = base.B2i32(9 < uint32(dP))
	am = dP
	dQ = dN
	aJ = dO
	goto cI
cJ:
	if b3 == 0 {
		goto cQ
	}
	dR = am >> 31
	dS = am ^ dR - dR
	d4 = base.I64_extend_i32_u(dS)
	b4 = aJ + 33
	if uint32(dS) < 100 {
		goto cR
	}
	dT = b4
	aL = d4
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = dT - 2
	d5 = 100
	cb = base.I64_div_u_s(aL, d5)
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(aL-cb*d5)<<1)+uint32(_consts[100]))))
	*(*uint16)(unsafe.Add(a, uint32(b5))) = uint16(jv)
	if 9999 < uint64(aL) {
		dT = b5
		aL = cb
		goto cS
	}
	b6 = b5
	aM = cb
cT:
	if 10 <= uint64(aM) {
		goto cU
	}
	dW = -1
	dX = base.I32_wrap_i64(aM) | 48
cV:
	b7 = b6 + dW
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(dX)
	if am < 0 {
		goto cW
	}
	b8 = b7
cX:
	aK = b8
	b9 = b4 - b8
	goto cK
cQ:
	ju = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[101])))
	d1 = ju
	goto cN
cR:
	b6 = b4
	aM = d4
	goto cT
cU:
	dU = 1
	dV = base.I32_wrap_i64(aM) << (uint(dU) % 32)
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[102]))))
	*(*uint8)(unsafe.Add(a, uint32(b6-dU))) = uint8(jw)
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[100]))))
	dW = -2
	dX = jx
	goto cV
cW:
	dY = b7 - 1
	jy = 45
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(jy)
	b8 = dY
	goto cX
cL:
	m.StepsLeft = b - 1
	jA = Fn9435(m, aK, b9)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		goto cP
	}
	d0 = jA
	goto cM
cO:
	m.G0 = aJ + 48
	d2 = d1
	goto G
aF:
	m.StepsLeft = b
	return d
}
func Fn10835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, b0, b1, b2, b3, b4, d, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, am, r, C, an, aO, aP, aQ, aR, aS, aT, cf, cg, ch, ci, cj int32
	var ck, cl, s, cm, aU, aV, aW, f, cn, aX, c, aY, ao, t, ap, j int32
	var co, cp, D, cq, aq, ar, aZ, a0, as, k, cr, a1, at, cs, ct, cu int32
	var cv, cw, a2, cx, cy, a3, a4, cz, cA, cB, cC, cD, cE, cF, a5, cG int32
	var cH, a6, cI, E, F, cJ, cK, a7, G, cL, a8, cM, cN, a9, au, cO int32
	var cP, cQ, cR, cS, cT, cU, ba, cV, cW, cX, bb, cY, g, cZ, c0, c1 int32
	var c2, bc, l, H, c3, I, c4, c5, J, u, v, c6, c7, bd, c8, K int32
	var c9, be, da, bf, bg, L, n, N, O, db, bh, bi, bj, bk, av, P int32
	var aw, Q, dc, bl, ax, ay, R, bm, bn, bo, bp, bq, az, br, bs, aA int32
	var bt, bu, aB, bv, bw, dd, aC, w, aD, bx, by, bz, bA, de, bB, bC int32
	var bD, df, S, T, aE, x, dg, aF, aG, bE, bF, aH, o, dh, aI, di int32
	var dj, dk, dl, dm, bG, dn, do, bH, bI, dp, dq, dr, ds, dt, du, dv int32
	var bJ, dw, dx, bK, dy, U, V, dz, dA, bL, W, dB, bM, dC, dD, bN int32
	var aJ, dE, dF, dG, dH, dI, dJ, dK, bO, dL, dM, dN, bP, dO, h, dP int32
	var dQ, bQ, dR, bR, p, X, dS, Y, dT, dU, Z, y, z, dV, dW, dX int32
	var aa, dY, bS, dZ, bT, bU, ab, q, ac, ad, bV, d0, bW, ae, aK, aL int32
	var aM, af, d1, aN, bX, d2, bY, bZ, A, B, d3, ag, ah, ai, aj, ak int32
	var al, d4, d5, d6, d7, d8, d9, e, ea, eb, ec int32
	i = 0
	b0 = m.G1
	if b0 == 2 {
		goto n
	}
	am = l0
	r = l1
	C = l2
	an = l3
	aO = i
	aP = i
	aQ = i
	aR = i
	aS = i
	aT = i
o:
	cf = m.G1
	if cf == 2 {
		goto p
	}
	s = i
q:
	cm = m.G1
	if cm == 0 {
		goto r
	}
	aW = aO
	f = aR
s:
	cn = m.G1
	if cn|am == 0 {
		goto t
	}
	c = am
	aY = aW
	ao = aP
	t = aQ
	ap = aS
	j = aT
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto v
	}
	D = aY
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	as = D
	k = ap
y:
	cr = m.G1
	a1 = 0
	if base.B2i32(cr == a1)|base.B2i32(s == a1) != 0 {
		goto z
	}
	g = as
A:
	cZ = m.G1
	if cZ == 0 {
		goto B
	}
	l = ao
	H = t
C:
	c3 = m.G1
	if c3 == 0 {
		goto D
	}
	J = g
	u = H
	v = k
E:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(s == 1) != 0 {
		goto F
	}
	K = J
G:
	c9 = m.G1
	if c9 == 0 {
		goto H
	}
	bf = K
	bg = l
I:
	L = bf
	n = bg
	N = u
	O = v
c:
	db = m.G1
	if db != 0 {
		goto J
	}
	bh = c + 16
	if n != 0 {
		goto K
	}
	bi = bh
L:
	bj = bh
	bk = bi
M:
	av = bj
	P = N
	aw = O
	Q = bk
e:
	dc = m.G1
	if dc == 0 {
		goto N
	}
	S = av
	T = Q
	aE = P
	x = aw
O:
	dg = m.G1
	if dg == 0 {
		goto P
	}
	aH = S
	o = aE
Q:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(s == 2) != 0 {
		goto R
	}
	h = aH
S:
	dP = m.G1
	if dP == 0 {
		goto T
	}
	p = T
	X = j
U:
	dS = m.G1
	if dS == 0 {
		goto V
	}
	Z = h
	y = o
	z = X
W:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(s == 3) != 0 {
		goto X
	}
	aa = Z
Y:
	dY = m.G1
	if dY == 0 {
		goto Z
	}
	bT = aa
	bU = p
aa:
	ab = bT
	q = bU
	ac = y
	ad = z
d:
	if q != 0 {
		goto ab
	}
	bV = c + 16
ac:
	d0 = m.G1
	if d0 != 0 {
		goto ad
	}
	bW = bV
ae:
	ae = ab
	aK = q
	aL = ac
	aM = ad
	af = bW
f:
	d1 = m.G1
	if d1 == 0 {
		goto af
	}
	bX = af
ag:
	d2 = m.G1
	if d2 == 0 {
		goto ah
	}
	bY = bX
	bZ = ae
ai:
	A = bY
	B = bZ
a:
	d3 = m.G1
	if d3 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 40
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
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = b5
	r = ce
	C = b6
	an = b7
	aO = b8
	aP = b9
	aQ = ca
	aR = cb
	aS = cc
	aT = cd
	goto o
b:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = al
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ak
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 40
	m.StepsLeft = b
	return 0
p:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	s = cl
	goto q
r:
	aU = m.G0
	aV = aU - 16
	m.G0 = aV
	aW = aU
	f = aV
	goto s
t:
	aX = 0
	A = aX
	B = aX
	goto a
v:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	D = base.B2i32(cp&1 == 0)
	goto w
x:
	if D == 0 {
		goto ak
	}
	aZ = D
	a0 = ap
al:
	av = aZ
	P = t
	aw = a0
	Q = c + 16
	goto e
am:
	as = ar
	k = aq
	goto y
ak:
	aq = c + 96
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != 0 {
		goto am
	}
	aZ = ar
	a0 = aq
	goto al
z:
	at = 0
	cs = m.G1
	if cs == 2 {
		goto an
	}
	a3 = at
	a4 = at
ao:
	cz = m.G1
	if cz == 2 {
		goto ap
	}
	a5 = at
aq:
	cG = m.G1
	if cG == 0 {
		goto ar
	}
	E = a3
	F = a4
as:
	cJ = m.G1
	if cJ == 0 {
		goto at
	}
	G = E
au:
	cL = m.G1
	a8 = 0
	if base.B2i32(cL == a8)|base.B2i32(a5 == a8) != 0 {
		goto av
	}
	a9 = G
aw:
	au = a9
g:
	cO = m.G1
	if cO == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cY = m.G1
	if cY == 1 {
		ag = as
		ah = ao
		ai = t
		aj = k
		ak = j
		al = 0
		goto b
	}
	g = bb
	goto A
an:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(a2)))
	cy = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = cx
	a4 = cy
	goto ao
ay:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = G
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = F
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	bb = 0
	goto h
ap:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a5 = cF
	goto aq
ar:
	cH = m.G0
	a6 = cH - 16
	m.G0 = a6
	cI = *(*int32)(unsafe.Add(a, _consts[103]))
	E = cI
	F = a6
	goto as
at:
	if E == 0 {
		goto az
	}
	cK = *(*int32)(unsafe.Add(a, _consts[104]))
	if cK == 0 {
		au = E
		goto g
	}
	m.StepsLeft = b - 1
	a7 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a7
	G = a7
	goto au
az:
	au = 28489568
	goto g
av:
	m.StepsLeft = b - 1
	cM = Fn11085(m, G)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto ay
	}
	a9 = cM
	goto aw
ax:
	m.G0 = F + 16
	bb = au
	goto h
B:
	if g == 0 {
		goto i
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if c0 != 0 {
		goto i
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if c1 == 0 {
		av = g
		P = t
		aw = k
		Q = c + 16
		goto e
	}
i:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bc = 0
	l = bc
	H = base.B2i32(c2&1 == bc)
	goto C
D:
	if H != 0 {
		L = g
		n = l
		N = H
		O = k
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	c4 = base.B2i32(I == 0)
	if I == 0 {
		L = g
		n = l
		N = c4
		O = I
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	J = c5
	u = f + 8
	v = I
	goto E
F:
	m.StepsLeft = b - 1
	c7 = Fn9322(m, v, J, u)
	a = m.M
	b = m.StepsLeft
	bd = 1
	c8 = m.G1
	if c8 == bd {
		ag = J
		ah = l
		ai = u
		aj = v
		ak = j
		al = bd
		goto b
	}
	K = c7
	goto G
H:
	be = base.B2i32(K == 0)
	if K == 0 {
		L = be
		n = l
		N = u
		O = v
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = be
	bg = da
	goto I
J:
	bj = L
	bk = n
	goto M
K:
	bi = n
	goto L
N:
	bl = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(bl)))
	if ay <= ax {
		aC = ax
		goto j
	}
	if 174 < uint32(r) {
		goto aA
	}
	R = r
aB:
	bm = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	bn = 2
	bo = bm + ay<<(uint(bn)%32)
	bp = 1
	bq = ay - bp
	az = R & bq
	br = *(*int32)(unsafe.Add(a, uint32(bo+az<<(uint(bn)%32))))
	if R != int32(uint32(br)>>(uint(bp)%32)) {
		goto aC
	}
	bw = az
aD:
	dd = *(*int32)(unsafe.Add(a, uint32(bm+bw<<2)))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = dd
	aC = 1
j:
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aC != 0 {
		goto aE
	}
	aD = 0
aF:
	bx = 0
	by = base.B2i32(aD == bx)
	if by == bx {
		goto aG
	}
	bC = by
	bD = P
aH:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	S = base.B2i32(df&1 == 0)
	T = bC
	aE = bD
	x = aD
	goto O
aA:
	R = int32(uint32(r) >> 4)
	goto aB
aC:
	bs = az
	aA = 1
	bt = br
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bt&1 == 0 {
		aC = ax
		goto j
	}
	bu = 1
	aB = (bs + aA) & bq
	bv = *(*int32)(unsafe.Add(a, uint32(bo+aB<<2)))
	if R != int32(uint32(bv)>>(uint(bu)%32)) {
		bs = aB
		aA = aA + bu
		bt = bv
		goto aI
	}
	bw = aB
	goto aD
aE:
	aD = w
	goto aF
aG:
	if an == 0 {
		A = c
		B = w
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w+8)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	de = base.B2i32(bA&15 != 11)
	if bA&15 != 11 {
		A = c
		B = w
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	if bB != 0 {
		A = c
		B = w
		goto a
	}
	bC = bB
	bD = de
	goto aH
P:
	if S == 0 {
		goto aJ
	}
	bE = S
	bF = aE
aK:
	ae = bE
	aK = T
	aL = bF
	aM = j
	af = c + 16
	goto f
aL:
	aH = aG
	o = aF
	goto Q
aJ:
	aF = c + 96
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG != 0 {
		goto aL
	}
	bE = aG
	bF = aF
	goto aK
R:
	aI = 0
	di = m.G1
	if di == 2 {
		goto aM
	}
	bH = aI
	bI = aI
aN:
	dp = m.G1
	if dp == 2 {
		goto aO
	}
	bJ = aI
aP:
	dw = m.G1
	if dw == 0 {
		goto aQ
	}
	U = bH
	V = bI
aR:
	dz = m.G1
	if dz == 0 {
		goto aS
	}
	W = U
aT:
	dB = m.G1
	bM = 0
	if base.B2i32(dB == bM)|base.B2i32(bJ == bM) != 0 {
		goto aU
	}
	bN = W
aV:
	aJ = bN
k:
	dE = m.G1
	if dE == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dO = m.G1
	if dO == 1 {
		ag = aH
		ah = T
		ai = o
		aj = x
		ak = j
		al = 2
		goto b
	}
	h = bP
	goto S
aM:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 8
	dm = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(bG)))
	do = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = dn
	bI = do
	goto aN
aX:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = W
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = V
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 8
	bP = 0
	goto l
aO:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bJ = dv
	goto aP
aQ:
	dx = m.G0
	bK = dx - 16
	m.G0 = bK
	dy = *(*int32)(unsafe.Add(a, _consts[103]))
	U = dy
	V = bK
	goto aR
aS:
	if U == 0 {
		goto aY
	}
	dA = *(*int32)(unsafe.Add(a, _consts[104]))
	if dA == 0 {
		aJ = U
		goto k
	}
	m.StepsLeft = b - 1
	bL = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bL
	W = bL
	goto aT
aY:
	aJ = 28489568
	goto k
aU:
	m.StepsLeft = b - 1
	dC = Fn11085(m, W)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aX
	}
	bN = dC
	goto aV
aW:
	m.G0 = V + 16
	bP = aJ
	goto l
T:
	if h == 0 {
		goto m
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if dQ != 0 {
		goto m
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if bQ == 0 {
		ae = h
		aK = bQ
		aL = o
		aM = j
		af = c + 16
		goto f
	}
m:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bR = 0
	p = bR
	X = base.B2i32(dR&1 == bR)
	goto U
V:
	if X != 0 {
		ab = h
		q = p
		ac = o
		ad = X
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	dT = base.B2i32(Y == 0)
	if Y == 0 {
		ab = h
		q = p
		ac = Y
		ad = dT
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = dU
	y = Y
	z = f + 12
	goto W
X:
	m.StepsLeft = b - 1
	dW = Fn9322(m, y, Z, z)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		ag = Z
		ah = p
		ai = y
		aj = x
		ak = z
		al = 3
		goto b
	}
	aa = dW
	goto Y
Z:
	bS = base.B2i32(aa == 0)
	if aa == 0 {
		ab = bS
		q = p
		ac = y
		ad = z
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bT = bS
	bU = dZ
	goto aa
ab:
	bV = q
	goto ac
ad:
	bW = c
	goto ae
af:
	aN = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if aN != 0 {
		c = aN
		aY = ae
		ao = aK
		t = aL
		ap = x
		j = aM
		goto u
	}
	bX = aN
	goto ag
ah:
	bY = 0
	bZ = x
	goto ai
aj:
	if C != 0 {
		goto aZ
	}
a0:
	m.G0 = f + 16
	m.StepsLeft = b
	return B
aZ:
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	goto a0
}
func Fn10923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bn, bo, bp, bq, br, f, bs, bt, bu, bv, bw, bx, by, bz, i int32
	var B, c, aG, aH, aI, ac, aJ, bA, bB, bC, bD, bE, bF, bG, j, bH int32
	var bI, ad, aK, I, o, J, K, bJ, bK, ae, bL, af, C, aL, L, N int32
	var g, p, k, bM, aM, bN, bO, O, bP, aN, D, bQ, bR, E, P, bS int32
	var ag, bT, bU, bV, bW, bX, ah, bY, bZ, b0, d, aO, aP, b1, b2, b3 int32
	var b4, b5, b6, b7, Q, b8, b9, aQ, R, F, ca, S, cb, ai, cc, aR int32
	var cd, aj, ak, ce, aS, cf, cg, T, ch, U, ci, cj, aT, ck, aU, V int32
	var al, cl, am, aV, cm, cn, an, co, cp, cq, ao, ap, aq, cr, cs, ct int32
	var cu, cv, cw, ar, cx, cy, cz, aW, aX, cA, G, cB, cC, cD, H, cE int32
	var cF, aY, l, aZ, e, cG, a0, q, cH, as, r, s, cI, a1, cJ, cK int32
	var t, cL, W, cM, cN, a2, cO, cP, a3, a4, cQ, a5, X, Y, cR, cS int32
	var cT, Z, cU, a6, a7, a8, a9, ba, at, bb, cV, bc, bd, be, bf, bg int32
	var bh, au, cW, aa, av, aw, ax, ay, az, cX, bi, cY, cZ, c0, c1, c2 int32
	var aA, c3, c4, c5, ab, aB, aC, c6, c7, c8, c9, da, db, dc, aD, dd int32
	var bj, de, df, aE, dg, bk, dh, di, bl, bm, dj, dk, dl, dm, dn, do int32
	var aF, dp, dq, dr, ds, dt, u, v, w, x, y, z, A, du, dv, dw int32
	var dx, dy, dz, h, dA, dB, dC int32
	n = 0
	bn = m.G1
	if bn == 2 {
		goto m
	}
	i = l0
	B = l1
	c = l2
	aG = n
	aH = n
	aI = n
	ac = n
	aJ = n
n:
	bA = m.G1
	if bA == 2 {
		goto o
	}
	j = n
p:
	bH = m.G1
	if bH == 0 {
		goto q
	}
	I = aG
	o = aH
	J = aI
	K = aJ
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	L = i
	N = B
	g = I
	p = J
	k = ac
t:
	bM = m.G1
	aM = 0
	if base.B2i32(bM == aM)|base.B2i32(j == aM) != 0 {
		goto u
	}
	O = L
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	E = O
	P = N
x:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	G = P
z:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	H = c
B:
	cE = m.G1
	if cE == 0 {
		goto C
	}
	l = E
	aZ = G
	e = H
D:
	cG = m.G1
	if cG == 0 {
		goto E
	}
	as = aZ
	r = g
	s = p
F:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(j == 3) != 0 {
		goto G
	}
	t = as
H:
	cL = m.G1
	if cL != 0 {
		goto I
	}
	W = base.B2i32(t == 0)
J:
	cM = m.G1
	if cM == 0 {
		goto K
	}
	X = l
	Y = t
L:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
	Z = e
N:
	cU = m.G1
	if cU != 0 {
		goto O
	}
	a6 = base.B2i32(Z != 10)
	a7 = a6
	a8 = a6 & base.B2i32(Z&-3 != 0)
P:
	a9 = a7
	ba = Y
	at = a8
Q:
	if at != 0 {
		goto R
	}
	bb = 0
S:
	cV = m.G1
	if cV != 0 {
		goto T
	}
	bc = bb
U:
	bd = a9
	be = ba
	bf = r
	bg = s
	bh = W
	au = bc
V:
	cW = m.G1
	if cW == 0 {
		goto W
	}
	aa = bd
	av = be
	aw = au
	ax = bf
	ay = bg
	az = bh
f:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(j == 5) != 0 {
		goto X
	}
Y:
	dt = m.G1
	if dt == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 32
	br = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+24))
	by = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = bs
	B = bz
	c = bt
	aG = bu
	aH = bv
	aI = bw
	ac = bx
	aJ = by
	goto n
a:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = A
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = K
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 32
	m.StepsLeft = b
	return 0
o:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	j = bG
	goto p
q:
	bI = m.G0
	ad = bI - 16
	m.G0 = ad
	aK = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aK
	I = base.B2i32(i <= 0)
	o = ad
	J = 1
	K = aK
	goto r
s:
	if I != 0 {
		aa = i
		av = B
		aw = c
		ax = I
		ay = J
		az = ac
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bK
	ae = base.B2i32(i == 1)
	if ae == 0 {
		goto aa
	}
	af = 2
	C = J
ab:
	aL = base.B2i32(C == 0)
	if C == 0 {
		aa = i
		av = aL
		aw = c
		ax = af
		ay = C
		az = ae
		goto f
	}
	L = o + 8
	N = aL
	g = af
	p = C
	k = ae
	goto t
aa:
	bL = *(*int32)(unsafe.Add(a, uint32(B+4)))
	af = bL
	C = base.B2i32(i == 2)
	goto ab
u:
	m.StepsLeft = b - 1
	bN = Fn9907(m, L)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		u = L
		v = N
		w = c
		x = g
		y = p
		z = k
		A = 0
		goto a
	}
	O = bN
	goto v
w:
	if O != 0 {
		l = O
		aZ = N
		e = c
		goto D
	}
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	D = c + 4
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	E = bR
	P = bQ
	goto x
g:
	switch c {
	case 0:
		D = 28505444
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
	aN = 28506972
af:
	D = aN
	goto b
ad:
	D = 28505440
	goto b
ac:
	D = 28505436
	goto b
ae:
	aN = 28505372
	goto af
y:
	ag = 0
	bT = m.G1
	if bT == 2 {
		goto ag
	}
	d = P
	aO = ag
	aP = ag
ah:
	b1 = m.G1
	if b1 == 2 {
		goto ai
	}
	Q = ag
aj:
	b8 = m.G1
	if b8 == 0 {
		goto ak
	}
	R = aO
	F = aP
al:
	ca = m.G1
	if ca == 0 {
		goto am
	}
	S = R
an:
	cb = m.G1
	if cb == 0 {
		goto ao
	}
	ak = S
ap:
	ce = m.G1
	aS = 0
	if base.B2i32(ce == aS)|base.B2i32(Q == aS) != 0 {
		goto aq
	}
	T = ak
ar:
	ch = m.G1
	if base.B2i32(ch == 0)&base.B2i32(T == 2) != 0 {
		am = d
		aV = T
		goto as
	}
	U = T
at:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(Q == 1) != 0 {
		goto au
	}
	aU = d
av:
	V = aU
	al = U
h:
	cl = m.G1
	if cl == 0 {
		goto aw
	}
	am = V
	aV = al
as:
	cm = m.G1
	if cm == 0 {
		goto ax
	}
	an = am
ay:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(Q == 2) != 0 {
		goto az
	}
aA:
	cq = m.G1
	if cq == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aX = 1
	cA = m.G1
	if cA == aX {
		u = E
		v = P
		w = c
		x = g
		y = p
		z = k
		A = aX
		goto a
	}
	G = aW
	goto z
ag:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ah)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d = bY
	aO = b0
	aP = bZ
	goto ah
d:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aq
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = F
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 12
	aW = 0
	goto i
ai:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	Q = b7
	goto aj
ak:
	b9 = m.G0
	aQ = b9 - 16
	m.G0 = aQ
	R = base.B2i32(d&255 == 14)
	F = aQ
	goto al
am:
	if R != 0 {
		V = d
		al = R
		goto h
	}
	S = base.B2i32(d == 0)
	goto an
ao:
	if S != 0 {
		aj = S
		goto e
	}
	ai = d & 3
	if ai != 0 {
		aj = ai
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if cc&31 == 20 {
		V = d
		al = ai
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = base.B2i32(aR&31 != 5)
	if aR&31 != 5 {
		aj = cd
		goto e
	}
	U = d
	goto at
e:
	ak = aj
	goto ap
aq:
	m.StepsLeft = b - 1
	cf = Fn7564(m, d, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		ao = d
		ap = ak
		aq = 0
		goto d
	}
	T = cf
	goto ar
au:
	m.StepsLeft = b - 1
	cj = Fn9891(m, U)
	a = m.M
	b = m.StepsLeft
	aT = 1
	ck = m.G1
	if ck == aT {
		ao = d
		ap = U
		aq = aT
		goto d
	}
	aU = cj
	goto av
aw:
	m.G0 = F + 16
	aW = V
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(F))) = am
	cn = *(*int32)(unsafe.Add(a, _consts[44]))
	an = cn
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4979(m, an, 25250227, F)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		ao = an
		ap = aV
		aq = 2
		goto d
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	cC = Fn10919(m, K, E, c, G, g)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		u = E
		v = G
		w = c
		x = g
		y = p
		z = k
		A = 2
		goto a
	}
	H = cC
	goto B
C:
	cF = base.B2i32(H == 10)
	if H == 10 {
		goto aC
	}
	aY = H
aD:
	bd = cF
	be = G
	bf = g
	bg = p
	bh = k
	au = aY
	goto V
aC:
	aY = 0
	goto aD
E:
	if e == 0 {
		goto j
	}
	if e&3 != 0 {
		goto j
	}
	q = e + 4
c:
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	as = q
	r = cH
	s = g & -3
	goto F
j:
	switch e {
	case 0:
		q = 28505444
		goto c
	default:
	case 2:
		goto aE
	case 6:
		goto aF
	}
	if e&1 != 0 {
		goto aG
	}
	a0 = 28506972
aH:
	q = a0
	goto c
aF:
	q = 28505440
	goto c
aE:
	q = 28505436
	goto c
aG:
	a0 = 28505372
	goto aH
G:
	a1 = 1
	m.StepsLeft = b - 1
	cJ = Fn10786(m, r, l, 0, a1)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == a1 {
		u = l
		v = as
		w = e
		x = r
		y = s
		z = k
		A = 3
		goto a
	}
	t = cJ
	goto H
I:
	W = k
	goto J
K:
	if W != 0 {
		goto k
	}
	if s == 0 {
		goto aI
	}
aJ:
	a2 = 8
	cO = *(*int32)(unsafe.Add(a, uint32(t+a2)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	a3 = cP & 15
	a9 = a3
	ba = t
	at = base.B2i32(a3 != a2)
	goto Q
k:
	if s != 0 {
		goto aK
	}
	a4 = 0
aL:
	if l&1 != 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	cQ = Fn9892(m, l)
	a = m.M
	b = m.StepsLeft
	a5 = cQ
aN:
	X = a5
	Y = a4
	goto L
aI:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if cN&8 != 0 {
		goto k
	}
	goto aJ
aK:
	a4 = 6
	goto aL
aM:
	a5 = l<<8 | 14
	goto aN
M:
	m.StepsLeft = b - 1
	cS = Fn10919(m, K, r, e, X, Y)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		u = X
		v = Y
		w = e
		x = r
		y = s
		z = W
		A = 4
		goto a
	}
	Z = cS
	goto N
O:
	a7 = X
	a8 = Z
	goto P
R:
	bb = 6
	goto S
T:
	bc = at
	goto U
W:
	m.G0 = o + 16
	m.StepsLeft = b
	return au
X:
	bi = 2
	cY = m.G1
	if cY == bi {
		goto aO
	}
	ab = aa
	aB = 1
	aC = bi
aP:
	c6 = m.G1
	if c6 == 2 {
		goto aQ
	}
	aD = 0
aR:
	dd = m.G1
	bj = 0
	if base.B2i32(dd == bj)|base.B2i32(aD == bj) != 0 {
		goto aS
	}
	aE = ab
aT:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(aD == 1) != 0 {
		goto aU
	}
aV:
	di = m.G1
	if di == 0 {
		goto aW
	}
aX:
	ds = m.G1
	if ds == 1 {
		u = aa
		v = av
		w = aw
		x = ax
		y = ay
		z = az
		A = 5
		goto a
	}
	goto Y
aO:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ab = c3
	aB = c4
	aC = c5
	goto aP
l:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bm
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bl
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aC
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	goto aX
aQ:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aD = dc
	goto aR
aS:
	m.StepsLeft = b - 1
	de = Fn10738(m, ab, aB, aC)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		bl = ab
		bm = 0
		goto l
	}
	aE = de
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5150(m, aE)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dh = m.G1
	if dh == bk {
		bl = aE
		bm = bk
		goto l
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11075(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, a7, a8, a9, ba, bb, i, bc, bd, be, bf, bg, bh, bi, b, at int32
	var F, t, l, au, e, bj, bk, bl, bm, bn, bo, bp, n, bq, br, av int32
	var bs, ae, j, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, af int32
	var bF, aw, ag, bG, ax, ah, bH, bI, bJ, bK, bL, ay, bM, bN, az, aA int32
	var bO, bP, bQ, bR, bS, bT, bU, aB, bV, bW, aC, bX, G, H, bY, bZ int32
	var aD, I, b0, aE, b1, b2, aF, ai, b3, b4, b5, b6, b7, b8, b9, aG int32
	var ca, cb, cc, aH, cd, f, ce, cf, cg, ch, aI, o, J, ci, K, cj int32
	var ck, L, u, v, cl, cm, aJ, cn, N, co, aK, cp, aL, aM, p, O int32
	var P, Q, cq, aN, aO, aP, aQ, aj, w, q, R, cr, aR, cs, d, S int32
	var ct, ak, aS, T, cu, al, cv, cw, cx, cy, cz, aT, cA, cB, aU, aV int32
	var cC, cD, cE, cF, cG, cH, cI, aW, cJ, cK, aX, cL, U, V, cM, cN int32
	var aY, W, cO, aZ, cP, cQ, a0, am, cR, cS, cT, cU, cV, cW, cX, a1 int32
	var cY, cZ, c0, a2, c1, g, c2, c3, c4, c5, a3, r, X, c6, an, c7 int32
	var Y, x, y, c8, c9, da, Z, db, dc, a4, s, aa, ab, ac, a5, dd int32
	var a6, ao, ap, aq, ar, ad, de, df, as, dg, dh, di, z, A, B, C int32
	var D, E, dj, dk, dl, dm, dn, do, k, dp, dq, dr int32
	h = 0
	a7 = m.G1
	if a7 == 2 {
		goto n
	}
	b = l0
	at = h
	F = h
	t = h
	l = h
	au = h
	e = h
o:
	bj = m.G1
	if bj == 2 {
		goto p
	}
	n = h
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	ae = at
	j = au
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	af = ae
u:
	bF = m.G1
	if bF == 0 {
		goto v
	}
	ag = af
w:
	bG = m.G1
	ax = 0
	if base.B2i32(bG == ax)|base.B2i32(n == ax) != 0 {
		goto x
	}
	f = F
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	o = ag
	J = t
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	L = f
	u = J
	v = l
C:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(n == 1) != 0 {
		goto D
	}
	N = L
E:
	co = m.G1
	if co == 0 {
		goto F
	}
	aL = o
	aM = N
G:
	p = aL
	O = aM
	P = u
	Q = v
c:
	cq = m.G1
	if cq != 0 {
		goto H
	}
	aN = b + 16
	if p != 0 {
		goto I
	}
	aO = aN
J:
	aP = aN
	aQ = aO
K:
	aj = aP
	w = P
	q = Q
	R = aQ
e:
	cr = m.G1
	if cr == 0 {
		goto L
	}
	d = R
	S = aj
M:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	T = S
O:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 2) != 0 {
		goto P
	}
	g = w
Q:
	c2 = m.G1
	if c2 == 0 {
		goto R
	}
	r = T
	X = q
S:
	c6 = m.G1
	if c6 == 0 {
		goto T
	}
	Y = g
	x = X
	y = e
U:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(n == 3) != 0 {
		goto V
	}
	Z = Y
W:
	db = m.G1
	if db == 0 {
		goto X
	}
	a4 = r
Y:
	s = a4
	aa = Z
	ab = x
	ac = y
d:
	if s != 0 {
		goto Z
	}
	a5 = d + 16
aa:
	dd = m.G1
	if dd != 0 {
		goto ab
	}
	a6 = a5
ac:
	ao = s
	ap = aa
	aq = ab
	ar = ac
	ad = a6
f:
	de = m.G1
	if de == 0 {
		goto ad
	}
	as = ad
ae:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(n == 4) != 0 {
		goto af
	}
g:
	di = m.G1
	if di == 0 {
		goto ag
	}
ah:
	m.StepsLeft = c
	return
n:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 28
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	be = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = bc
	at = bi
	F = bh
	t = bd
	l = be
	au = bf
	e = bg
	goto o
b:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = E
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = D
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 28
	m.StepsLeft = c
	return
p:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	n = bp
	goto q
r:
	br = m.G0
	av = br - 16
	m.G0 = av
	bs = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = base.B2i32(bs == b)
	j = av
	goto s
t:
	if ae != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, _consts[79]))
	if bu == b {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, _consts[62]))
	if bv == b {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[60]))
	if bw == b {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[63]))
	if bx == b {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[105]))
	if by == b {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[106]))
	if bz == b {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[75]))
	if bA == b {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, _consts[74]))
	if bB == b {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[107]))
	if bC == b {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[17]))
	if bD != b {
		goto g
	}
a:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	af = base.B2i32(bE&1 == 0)
	goto u
v:
	if af == 0 {
		goto ai
	}
aj:
	aj = F
	w = t
	q = l
	R = b + 16
	goto e
ak:
	ag = aw
	goto w
ai:
	aw = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if aw != 0 {
		goto ak
	}
	goto aj
x:
	ah = 0
	bH = m.G1
	if bH == 2 {
		goto al
	}
	az = ah
	aA = ah
am:
	bO = m.G1
	if bO == 2 {
		goto an
	}
	aB = ah
ao:
	bV = m.G1
	if bV == 0 {
		goto ap
	}
	G = az
	H = aA
aq:
	bY = m.G1
	if bY == 0 {
		goto ar
	}
	I = G
as:
	b0 = m.G1
	aE = 0
	if base.B2i32(b0 == aE)|base.B2i32(aB == aE) != 0 {
		goto at
	}
	aF = I
au:
	ai = aF
h:
	b3 = m.G1
	if b3 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cd = m.G1
	if cd == 1 {
		z = ag
		A = F
		B = t
		C = l
		D = e
		E = 0
		goto b
	}
	f = aH
	goto y
al:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(ay)))
	bN = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = bM
	aA = bN
	goto am
aw:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = I
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = H
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	aH = 0
	goto i
an:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aB = bU
	goto ao
ap:
	bW = m.G0
	aC = bW - 16
	m.G0 = aC
	bX = *(*int32)(unsafe.Add(a, _consts[103]))
	G = bX
	H = aC
	goto aq
ar:
	if G == 0 {
		goto ax
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[104]))
	if bZ == 0 {
		ai = G
		goto h
	}
	m.StepsLeft = c - 1
	aD = Fn11031(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aD
	I = aD
	goto as
ax:
	ai = 28489568
	goto h
at:
	m.StepsLeft = c - 1
	b1 = Fn11085(m, I)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto aw
	}
	aF = b1
	goto au
av:
	m.G0 = H + 16
	aH = ai
	goto i
z:
	if f == 0 {
		goto j
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if cf != 0 {
		goto j
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if cg == 0 {
		aj = f
		w = t
		q = l
		R = b + 16
		goto e
	}
j:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aI = 0
	o = aI
	J = base.B2i32(ch&1 == aI)
	goto A
B:
	if J != 0 {
		p = o
		O = f
		P = J
		Q = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+96)))
	cj = base.B2i32(K == 0)
	if K == 0 {
		p = o
		O = f
		P = K
		Q = cj
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	L = ck
	u = K
	v = j + 8
	goto C
D:
	m.StepsLeft = c - 1
	cm = Fn9322(m, u, L, v)
	a = m.M
	c = m.StepsLeft
	aJ = 1
	cn = m.G1
	if cn == aJ {
		z = o
		A = L
		B = u
		C = v
		D = e
		E = aJ
		goto b
	}
	N = cm
	goto E
F:
	aK = base.B2i32(N == 0)
	if N == 0 {
		p = o
		O = aK
		P = u
		Q = v
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aL = cp
	aM = aK
	goto G
H:
	aP = O
	aQ = p
	goto K
I:
	aO = p
	goto J
L:
	aR = *(*int32)(unsafe.Add(a, uint32(R+44)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+2)))
	d = aR
	S = base.B2i32(cs&1 == 0)
	goto M
N:
	if S == 0 {
		goto ay
	}
	aS = S
az:
	ao = aS
	ap = w
	aq = q
	ar = e
	ad = d + 16
	goto f
aA:
	T = ak
	goto O
ay:
	ak = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if ak != 0 {
		goto aA
	}
	aS = ak
	goto az
P:
	al = 0
	cv = m.G1
	if cv == 2 {
		goto aB
	}
	aU = al
	aV = al
aC:
	cC = m.G1
	if cC == 2 {
		goto aD
	}
	aW = al
aE:
	cJ = m.G1
	if cJ == 0 {
		goto aF
	}
	U = aU
	V = aV
aG:
	cM = m.G1
	if cM == 0 {
		goto aH
	}
	W = U
aI:
	cO = m.G1
	aZ = 0
	if base.B2i32(cO == aZ)|base.B2i32(aW == aZ) != 0 {
		goto aJ
	}
	a0 = W
aK:
	am = a0
k:
	cR = m.G1
	if cR == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c1 = m.G1
	if c1 == 1 {
		z = d
		A = T
		B = w
		C = q
		D = e
		E = 2
		goto b
	}
	g = a2
	goto Q
aB:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aT)))
	cB = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = cA
	aV = cB
	goto aC
aM:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = W
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = V
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	a2 = 0
	goto l
aD:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aW = cI
	goto aE
aF:
	cK = m.G0
	aX = cK - 16
	m.G0 = aX
	cL = *(*int32)(unsafe.Add(a, _consts[103]))
	U = cL
	V = aX
	goto aG
aH:
	if U == 0 {
		goto aN
	}
	cN = *(*int32)(unsafe.Add(a, _consts[104]))
	if cN == 0 {
		am = U
		goto k
	}
	m.StepsLeft = c - 1
	aY = Fn11031(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aY
	W = aY
	goto aI
aN:
	am = 28489568
	goto k
aJ:
	m.StepsLeft = c - 1
	cP = Fn11085(m, W)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aM
	}
	a0 = cP
	goto aK
aL:
	m.G0 = V + 16
	a2 = am
	goto l
R:
	if g == 0 {
		goto m
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if c3 != 0 {
		goto m
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if c4 == 0 {
		ao = T
		ap = g
		aq = q
		ar = e
		ad = d + 16
		goto f
	}
m:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	a3 = 0
	r = a3
	X = base.B2i32(c5&1 == a3)
	goto S
T:
	if X != 0 {
		s = r
		aa = g
		ab = X
		ac = e
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if an == 0 {
		s = r
		aa = g
		ab = an
		ac = e
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = c7
	x = an
	y = j + 12
	goto U
V:
	m.StepsLeft = c - 1
	c9 = Fn9322(m, x, Y, y)
	a = m.M
	c = m.StepsLeft
	da = m.G1
	if da == 1 {
		z = d
		A = r
		B = Y
		C = x
		D = y
		E = 3
		goto b
	}
	Z = c9
	goto W
X:
	if Z == 0 {
		s = r
		aa = Z
		ab = x
		ac = y
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a4 = dc
	goto Y
Z:
	a5 = s
	goto aa
ab:
	a6 = d
	goto ac
ad:
	df = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	as = df
	goto ae
af:
	m.StepsLeft = c - 1
	Fn9930(m, as, 4995, b)
	a = m.M
	c = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		z = as
		A = ao
		B = ap
		C = aq
		D = ar
		E = 4
		goto b
	}
	goto g
ag:
	m.G0 = j + 16
	goto ah
}
func Fn11320(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, by, bz, bA, bB, bC, u, bD, bE, bF, bG, bH, bI, d, D, p int32
	var aJ, E, F, bJ, bK, bL, bM, bN, bO, bP, f, bQ, v, bR, bS, aK int32
	var aL, ai, aa, g, bT, G, aM, aj, ak, al, bU, aN, bV, bW, aO, w int32
	var bX, aP, bY, bZ, am, b0, aQ, e, q, r, b1, an, b2, b3, b4, b5 int32
	var b6, H, b7, b8, b9, ca, cb, ao, ap, ab, aR, aS, cc, cd, ce, cf int32
	var cg, ch, ci, aT, cj, ck, aq, aU, cl, cm, cn, ar, as, co, aV, cp int32
	var cq, aW, cr, cs, ct, cu, cv, cw, cx, I, cy, cz, cA, aX, aY, cB int32
	var c, cC, cD, aZ, a0, at, ac, J, cE, K, a1, au, av, aw, cF, cG int32
	var cH, a2, ax, cI, a3, cJ, L, N, x, cK, cL, a4, a5, ay, ad, az int32
	var y, aA, aB, cM, a6, a7, s, O, a8, a9, cN, ba, P, ae, cO, aC int32
	var aD, cP, cQ, aE, cR, bb, z, af, cS, cT, cU, cV, bc, ag, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, cW, A, Q, R, S, T, U, cX, cY int32
	var cZ, V, W, B, X, Y, Z, c0, c1, c2, bm, aF, bn, bo, bp, bq int32
	var c3, br, c4, c5, c6, c7, c8, bs, c9, da, aG, bt, db, dc, dd, de int32
	var df, dg, dh, bu, di, dj, ah, dk, aH, aI, dl, bv, dm, dn, do, dp int32
	var dq, dr, ds, dt, bw, du, dv, dw, dx, dy, h, i, j, k, l, n int32
	var o, dz, dA, dB, dC, dD, dE, C, dF, dG, dH int32
	var bx int64
	t = 0
	by = m.G1
	if by == 2 {
		goto h
	}
	d = l0
	D = t
	p = t
	aJ = t
	E = t
	F = t
i:
	bJ = m.G1
	if bJ == 2 {
		goto j
	}
	f = t
k:
	bQ = m.G1
	if bQ != 0 {
		goto l
	}
	v = base.B2i32(d == 0)
m:
	bR = m.G1
	if bR == 0 {
		goto n
	}
	ai = D
	aa = v
	g = E
o:
	bT = m.G1
	if bT == 0 {
		goto p
	}
	ak = ai
	al = F
q:
	bU = m.G1
	aN = 0
	if base.B2i32(bU == aN)|base.B2i32(f == aN) != 0 {
		goto r
	}
s:
	bW = m.G1
	if bW == 0 {
		goto t
	}
	aO = ak
	w = al
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	e = d
	q = aO
	r = aa
w:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	c = p
y:
	cC = m.G1
	if cC == 0 {
		goto z
	}
	at = q
	ac = r
	J = g
A:
	cE = m.G1
	if cE == 0 {
		goto B
	}
	av = at
	aw = w
C:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	cH = m.G1
	if cH == 0 {
		goto F
	}
	a2 = av
	ax = aw
G:
	cI = m.G1
	if cI == 0 {
		goto H
	}
	ad = e
	az = a2
	y = ac
	aA = J
	aB = ax
I:
	cM = m.G1
	if cM == 0 {
		goto J
	}
	a6 = ad
	a7 = az
K:
	s = a6
	O = a7
	a8 = aA
	a9 = aB
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = m.G1
	if cN == 0 {
		goto M
	}
	P = a8
	ae = a9
N:
	cO = m.G1
	if cO == 0 {
		goto O
	}
	aD = ae
P:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
R:
	aE = aD
e:
	cR = m.G1
	if cR == 0 {
		goto S
	}
	z = P
	af = aE
T:
	cS = m.G1
	if cS == 0 {
		goto U
	}
V:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
b:
	cV = m.G1
	if cV == 0 {
		goto X
	}
	bf = s
	bg = O
	bh = af
Y:
	bi = bf
	bj = bg
	bk = z
	bl = bh
Z:
	cW = m.G1
	if cW == 0 {
		goto aa
	}
	A = bi
	Q = bj
	R = c
	S = y
	T = bk
	U = bl
c:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
ac:
	cZ = m.G1
	if cZ == 0 {
		goto ad
	}
	V = A
	W = Q
	B = R
	X = S
	Y = T
	Z = U
d:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
af:
	c2 = m.G1
	if c2 == 0 {
		goto ag
	}
	bm = V
	aF = W
	bn = B
	bo = X
	bp = Y
	bq = Z
ah:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
aj:
	dy = m.G1
	if dy == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 24
	bC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+20))
	d = bD
	D = bE
	p = bI
	aJ = bF
	E = bG
	F = bH
	goto i
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = o
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = j
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 24
	m.StepsLeft = b
	return 0
j:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	f = bP
	goto k
l:
	v = aJ
	goto m
n:
	if v != 0 {
		A = d
		Q = D
		R = p
		S = v
		T = E
		U = F
		goto c
	}
	if d&3 != 0 {
		A = d
		Q = D
		R = p
		S = v
		T = E
		U = F
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if bS&31 != 12 {
		A = d
		Q = D
		R = p
		S = v
		T = E
		U = F
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aL = aK & -2
	ai = aL
	aa = aL
	g = aK
	goto o
p:
	G = ai
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = base.B2i32(G == 27871352)
	if G == 27871352 {
		aO = G
		w = aM
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if aj != 0 {
		G = aj
		goto al
	}
	ak = aj
	al = aM
	goto q
r:
	m.StepsLeft = b - 1
	Fn5019(m, aa, 27871352)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		h = d
		i = ak
		j = p
		k = aa
		l = g
		n = al
		o = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aP = d + 20
	bY = *(*int32)(unsafe.Add(a, _consts[108]))
	if g&1 == 0 {
		goto am
	}
	am = aP
an:
	b0 = *(*int32)(unsafe.Add(a, uint32(am)))
	aQ = 12
	e = am
	q = bY
	r = b0*aQ + aQ
	goto w
am:
	bZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	am = bZ
	goto an
x:
	an = 0
	b2 = m.G1
	if b2 == 2 {
		goto ao
	}
	ao = q
	ap = r
	ab = 27871352
	aR = an
	aS = an
ap:
	cc = m.G1
	if cc == 2 {
		goto aq
	}
	aT = an
ar:
	cj = m.G1
	if cj == 0 {
		goto as
	}
	ar = aR
	as = aS
at:
	co = m.G1
	aV = 0
	if base.B2i32(co == aV)|base.B2i32(aT == aV) != 0 {
		goto au
	}
	aW = ab
av:
	cr = m.G1
	if cr == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aY = 1
	cB = m.G1
	if cB == aY {
		h = e
		i = q
		j = p
		k = r
		l = g
		n = w
		o = aY
		goto a
	}
	c = aX
	goto y
ao:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ao = b7
	ap = b8
	ab = b9
	aR = cb
	aS = ca
	goto ap
ax:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ar
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	aX = 0
	goto f
aq:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aT = ci
	goto ar
as:
	ck = m.G0
	aq = ck - 16
	m.G0 = aq
	m.StepsLeft = b - 1
	aU = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aU
	cl = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+328)))
	ar = cn
	as = aq
	goto at
au:
	m.StepsLeft = b - 1
	cp = Fn5553(m, ar, ao, ap, ab)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ax
	}
	aW = cp
	goto av
aw:
	m.G0 = as + 16
	aX = aW
	goto f
z:
	if c == 0 {
		V = e
		W = q
		B = c
		X = r
		Y = g
		Z = w
		goto d
	}
	if c&3 != 0 {
		V = e
		W = q
		B = c
		X = r
		Y = g
		Z = w
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if cD&31 != 12 {
		V = e
		W = q
		B = c
		X = r
		Y = g
		Z = w
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a0 = aZ & -2
	at = a0
	ac = a0
	J = aZ
	goto A
B:
	K = at
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = base.B2i32(K == 27871352)
	if K == 27871352 {
		a2 = K
		ax = a1
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if au != 0 {
		K = au
		goto ay
	}
	av = au
	aw = a1
	goto C
D:
	m.StepsLeft = b - 1
	Fn5019(m, ac, 27871352)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		h = e
		i = av
		j = c
		k = ac
		l = J
		n = aw
		o = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	a3 = c + 20
	if J&1 == 0 {
		goto az
	}
	L = a3
aA:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	bx = base.I64_extend_i32_u(N) * 12
	if base.I32_wrap_i64(int64(uint64(bx)>>32)) != 0 {
		bm = e
		aF = N
		bn = c
		bo = L
		bp = J
		bq = ax
		goto ah
	}
	x = base.I32_wrap_i64(bx)
	cK = base.B2i32(x == 0)
	if x == 0 {
		ay = cK
		goto g
	}
	cL = base.B2i32(x == 0)
	if x == 0 {
		ay = cL
		goto g
	}
	a4 = 12
	a5 = L + a4
	base.MemoryCopy(m, a5, e+a4, x)
	ay = a5
g:
	ad = base.B2i32(N == 0)
	az = N
	y = L
	aA = x
	aB = ay
	goto I
az:
	cJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	L = cJ
	goto aA
J:
	if ad != 0 {
		bi = ad
		bj = az
		bk = aA
		bl = aB
		goto Z
	}
	a6 = y + 16
	a7 = 0
	goto K
M:
	ba = *(*int32)(unsafe.Add(a, uint32(s-4)))
	P = ba
	ae = base.B2i32(ba == 0)
	goto N
O:
	if ae != 0 {
		aE = ae
		goto e
	}
	aC = P & 3
	if aC != 0 {
		aE = aC
		goto e
	}
	aD = aC
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5546(m, c, P)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		h = s
		i = O
		j = c
		k = y
		l = P
		n = aD
		o = 3
		goto a
	}
	goto R
S:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	z = bb
	af = base.B2i32(bb == 0)
	goto T
U:
	if af != 0 {
		goto b
	}
	if z&3 != 0 {
		goto b
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn5546(m, c, z)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		h = s
		i = O
		j = c
		k = y
		l = z
		n = af
		o = 4
		goto a
	}
	goto b
X:
	bc = s + 12
	ag = O + 1
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	be = base.B2i32(ag < bd)
	if ag < bd {
		s = bc
		O = ag
		a8 = z
		a9 = be
		goto L
	}
	bf = bc
	bg = ag
	bh = be
	goto Y
aa:
	m.StepsLeft = b
	return c
ab:
	m.StepsLeft = b - 1
	Fn5020(m, A, 25280249)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		h = A
		i = Q
		j = R
		k = S
		l = T
		n = U
		o = 5
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5020(m, B, 25280249)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		h = V
		i = W
		j = B
		k = X
		l = Y
		n = Z
		o = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	br = 0
	c4 = m.G1
	if c4 == 2 {
		goto aB
	}
	aG = 12
	bt = br
aC:
	db = m.G1
	if db == 2 {
		goto aD
	}
	bu = br
aE:
	di = m.G1
	if di == 0 {
		goto aF
	}
	aH = aG
	aI = bt
aG:
	dl = m.G1
	bv = 0
	if base.B2i32(dl == bv)|base.B2i32(bu == bv) != 0 {
		goto aH
	}
aI:
	dn = m.G1
	if dn == 0 {
		goto aJ
	}
aK:
	dx = m.G1
	if dx == 1 {
		h = bm
		i = aF
		j = bn
		k = bo
		l = bp
		n = bq
		o = 7
		goto a
	}
	goto aj
aB:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 8
	c8 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	da = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	aG = c9
	bt = da
	goto aC
aL:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aH
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aI
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 8
	goto aK
aD:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bu = dh
	goto aE
aF:
	dj = m.G0
	ah = dj - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aF
	dk = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = dk
	aI = ah
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4979(m, aH, 25349411, aI)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aL
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	o := m.StepsLeft
	if o < 0 {
		o = base.StepsOut(m, o)
	}
	a := m.M
	var p, as, at, au, av, aw, j, ax, ay, az, aA, aB, aC, aD, k, b int32
	var d, J, K, L, N, aE, aF, aG, aH, aI, aJ, aK, O, aL, aM, e int32
	var P, aN, Q, aO, R, aP, aQ, aR, aS, aT, aU, v, q, S, aV, T int32
	var aW, U, aX, V, W, r, X, f, Y, aY, Z, aa, w, aZ, a0, c int32
	var ab, a1, ac, ad, a2, a3, ae, a4, af, ag, x, y, z, A, s, a5 int32
	var ah, B, a6, a7, a8, a9, ba, h, bb, bc, bd, be, bf, bg, bh, bi int32
	var t, C, D, E, F, G, H, ai, bj, bk, bl, bm, bn, bo, bp, aj int32
	var bq, ak, l, al, br, bs, I, am, an, u, bt, ao, bu, bv, ap, g int32
	var bw, bx, by, bz, bA, bB, bC, bD, i, bE, bF, bG, aq, bH, ar, bI int32
	var bJ, bK, bL, bM, bN, bO, n, bP, bQ, bR int32
	var bS, bT, bU, bV int64
	p = 0
	as = m.G1
	if as == 2 {
		goto h
	}
	k = l0
	b = l1
	d = l3
	J = p
	K = p
	L = p
	N = p
i:
	aE = m.G1
	if aE == 2 {
		goto j
	}
	O = p
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	x = k
	y = J
	z = K
	A = L
	s = N
m:
	a5 = m.G1
	ah = 0
	if base.B2i32(a5 == ah)|base.B2i32(O == ah) != 0 {
		goto n
	}
	ar = b
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 28
	aw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+24))
	k = ax
	b = ay
	d = az
	J = aA
	K = aB
	L = aD
	N = aC
	goto i
q:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = A
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 28
	m.StepsLeft = o
	return 0
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = aK
	goto k
l:
	aM = m.G0
	e = aM - 32
	m.G0 = e
	if d != 0 {
		goto r
	}
s:
	if l2 != 0 {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+12)))
	v = aT + aU
c:
	q = 0
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	switch S - 54 {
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
	switch S - 6 {
	case 0, 2:
		c = q
		goto a
	default:
	}
u:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	r = aV
b:
	X = r & 2
z:
	f = 0
	if d == f {
		c = f
		goto a
	}
	if X == 0 {
		c = f
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch Y - 54 {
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
	switch Y - 6 {
	case 0, 2:
		c = f
		goto a
	default:
	}
A:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	w = aY
d:
	if w&2 != 0 {
		goto e
	}
	c = f
a:
	ab = k + 28
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = v - ad
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if l2 != 0 {
		goto E
	}
	af = 0
	ag = p
F:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	bS = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bT
	x = e + 8
	y = ac
	z = c
	A = a2
	s = e
	goto m
r:
	P = 8
	aN = *(*int32)(unsafe.Add(a, uint32(d+P)))
	Q = 12
	aO = *(*int32)(unsafe.Add(a, uint32(d+Q)))
	R = aN + aO
	aP = *(*int32)(unsafe.Add(a, uint32(b+P)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+Q)))
	if uint32(aP+aQ) < uint32(R) {
		v = R
		goto c
	}
	goto s
t:
	aR = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(k+172)))
	v = aR - aS
	goto c
v:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	if W&8192 != 0 {
		c = q
		goto a
	}
	r = W
	goto b
x:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	if V&4 == 0 {
		r = V
		goto b
	}
	c = q
	goto a
w:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	X = aX & 16
	goto z
y:
	T = b + 2
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	U = aW | 18
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(U)
	r = U
	goto b
e:
	c = 2
	goto a
C:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aZ&16 == 0 {
		c = f
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+477))))
	if a0 != 1 {
		c = f
		goto a
	}
	goto e
B:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if aa&8192 != 0 {
		c = f
		goto a
	}
	w = aa
	goto d
D:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if Z&4 == 0 {
		w = Z
		goto d
	}
	c = f
	goto a
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(k+172)))
	af = a3 - ae
	ag = ae - a4
	goto F
n:
	B = 0
	a6 = m.G1
	if a6 == 2 {
		goto G
	}
	t = A
	C = y
	D = z
	E = x
	F = b
	G = d
	H = s
	ai = B
H:
	bj = m.G1
	if bj == 2 {
		goto I
	}
	aj = B
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	l = ai
	al = B
L:
	br = m.G1
	if br == 0 {
		goto M
	}
N:
	bt = m.G1
	ao = 0
	if base.B2i32(bt == ao)|base.B2i32(aj == ao) != 0 {
		goto O
	}
	ap = l
P:
	g = ap
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bH = m.G1
	if bH == 1 {
		goto q
	}
	ar = aq
	goto o
G:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 32
	ba = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	be = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = bb
	C = bi
	D = bc
	E = bd
	F = be
	G = bf
	H = bg
	ai = bh
	goto H
S:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = l
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 32
	aq = 0
	goto f
I:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aj = bp
	goto J
K:
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	l = ak
	al = base.B2i32(ak == 0)
	goto L
M:
	if al != 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l+4)))
	I = *(*int32)(unsafe.Add(a, uint32(l+8)))
	am = bs - I
	an = l + I
	u = (-12 - an) & 3
	if uint32(am) < uint32(u) {
		goto g
	}
	if !(uint32(am-u) < 32) {
		*(*int32)(unsafe.Add(a, uint32(l+8))) = u + I + 32
		g = u + (an + 12)
		goto Q
	}
g:
	goto N
O:
	m.StepsLeft = o - 1
	bu = Fn11503(m, t, 32, 4)
	a = m.M
	o = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto S
	}
	ap = bu
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(D)
	bx = 8
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bx)
	bU = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bV
	aq = g
	goto f
p:
	m.G0 = s + 32
	m.StepsLeft = o
	return ar
}
func Fn12025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bU, bV, bW, bX, bY, h, bZ, b0, b1, b2, b3, b4, b5, b6, d int32
	var c, n, aI, aJ, aK, aL, aM, b7, b8, b9, ca, cb, cc, cd, o, ce int32
	var ae, g, cf, aN, aO, cg, q, e, P, i, ch, aP, ci, E, af, cj int32
	var aQ, ck, cl, ag, cm, F, aR, cn, aS, aT, r, aU, co, aV, cp, ah int32
	var ai, cq, cr, cs, ct, cu, cv, cw, cx, aW, cy, aX, aY, cz, cA, aZ int32
	var cB, cC, a0, cD, cE, a1, a2, cF, cG, cH, aj, cI, a3, cJ, cK, cL int32
	var cM, cN, cO, cP, G, a4, cQ, a5, ak, s, cR, al, a6, am, cS, a7 int32
	var a8, a9, Q, cT, cU, cV, H, I, cW, cX, cY, R, cZ, an, j, S int32
	var T, c0, c1, U, c2, ao, c3, c4, c5, c6, c7, ba, c8, c9, ap, V int32
	var da, db, dc, dd, de, df, dg, bb, dh, bc, di, bd, be, bf, aq, ar int32
	var bg, bh, as, bi, W, bj, bk, bl, dj, bm, dk, dl, J, dm, bn, dn int32
	var do, bo, bp, dp, dq, dr, ds, dt, du, bq, dv, dw, dx, X, dy, at int32
	var dz, br, bs, bt, au, av, dA, bu, bv, aw, ax, ay, dB, Y, Z, bw int32
	var f, bx, t, dC, dD, dE, u, aa, dF, by, dG, ab, ac, dH, dI, dJ int32
	var az, dK, K, bz, aA, dL, bA, bB, L, bC, bD, dM, bE, dN, bF, bG int32
	var aB, k, dO, dP, dQ, dR, dS, dT, dU, dV, bH, dW, bI, bJ, dX, dY int32
	var bK, dZ, d0, bL, d1, d2, bM, bN, d3, d4, d5, aC, d6, bO, d7, d8 int32
	var d9, ea, eb, ec, ed, N, ee, bP, aD, O, ef, bQ, aE, eg, aF, ad int32
	var eh, bR, bS, aG, aH, ei, bT, v, ej, w, x, y, z, A, B, C int32
	var D, ek, el, em, en, eo, ep, l, eq, er, es int32
	p = 0
	bU = m.G1
	if bU == 2 {
		goto o
	}
	d = l0
	c = l1
	n = l2
	aI = p
	aJ = p
	aK = p
	aL = p
	aM = p
p:
	b7 = m.G1
	if b7 == 2 {
		goto q
	}
	o = p
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	ae = aJ
	g = aL
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	q = aI
	e = ae
	P = aK
	i = aM
v:
	ch = m.G1
	if ch == 0 {
		goto w
	}
	E = q
	af = P
x:
	cj = m.G1
	aQ = 0
	if base.B2i32(cj == aQ)|base.B2i32(o == aQ) != 0 {
		goto y
	}
	ag = af
z:
	cm = m.G1
	if cm == 0 {
		ak = E
		s = ag
		goto h
	}
	F = E
	aR = ag
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	aT = aR
C:
	r = F
	aU = aT
D:
	co = m.G1
	if co == 0 {
		goto E
	}
	ah = r
	ai = aU
F:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(o == 1) != 0 {
		goto G
	}
	a5 = ai
H:
	ak = ah
	s = a5
h:
	cR = m.G1
	if cR == 0 {
		goto I
	}
	a6 = ak
	am = s
J:
	cS = m.G1
	if cS == 0 {
		goto K
	}
	a8 = a6
L:
	a9 = a8
	Q = am
M:
	cT = m.G1
	if cT == 0 {
		goto N
	}
	H = a9
	I = i
O:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(o == 2) != 0 {
		goto P
	}
	R = e
Q:
	cZ = m.G1
	if cZ == 0 {
		goto R
	}
	an = H
	j = R
	S = Q
	T = I
i:
	c0 = m.G1
	if c0 == 0 {
		goto S
	}
	U = an
T:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(o == 3) != 0 {
		goto U
	}
	at = j
V:
	dz = m.G1
	if at != 0 {
		goto W
	}
	br = 1
X:
	if br == 0 {
		v = g
		goto b
	}
	bs = U
	bt = at
	au = S
	av = T
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	aw = c
	ax = bt
	ay = g
aa:
	dB = m.G1
	if dB == 0 {
		goto ab
	}
	Y = bs
	Z = ax
ac:
	bw = d
	f = aw
	bx = au
	t = ay
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = m.G1
	if dC == 0 {
		goto ae
	}
	u = bw
	aa = bx
af:
	dF = m.G1
	if dF == 0 {
		goto ag
	}
	ab = u
	ac = aa
ah:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(o == 4) != 0 {
		goto ai
	}
	az = t
aj:
	dK = m.G1
	if dK == 0 {
		aD = ac
		O = az
		goto j
	}
	K = ab
	bz = ac
	aA = az
ak:
	dL = m.G1
	if dL == 0 {
		goto al
	}
	bB = bz
am:
	L = K
	bC = bB
	bD = aA
an:
	dM = m.G1
	if dM == 0 {
		goto ao
	}
	bG = L
	aB = bC
	k = bD
ap:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(o == 5) != 0 {
		goto aq
	}
	bP = k
ar:
	aD = aB
	O = bP
j:
	ef = m.G1
	if ef|O == 0 {
		aG = f
		aH = O
		goto k
	}
	bQ = aD
	aE = O
as:
	eg = m.G1
	if eg == 0 {
		goto at
	}
	bR = f
	bS = aE
au:
	aG = bR
	aH = bS
k:
	ei = m.G1
	if ei != 0 {
		goto av
	}
	bT = base.B2i32(aG == n)
aw:
	v = bT
b:
	ej = m.G1
	if ej == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 32
	bY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bZ
	c = b6
	n = b0
	aI = b1
	aJ = b2
	aK = b3
	aL = b4
	aM = b5
	goto p
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = D
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = C
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 32
	m.StepsLeft = b
	return 0
q:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	o = cd
	goto r
s:
	ae = base.B2i32(c == n)
	g = 0
	goto t
u:
	if ae != 0 {
		v = g
		goto b
	}
	aN = n - c
	if aN <= 0 {
		v = g
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+486))))
	cg = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	q = cg
	e = aN
	P = base.B2i32(aO != 1)
	i = aO
	goto v
w:
	if P != 0 {
		F = q
		aR = P
		goto A
	}
	aP = base.B2i32(0 <= q)
	if 0 <= q {
		r = q
		aU = aP
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d+336)))
	E = ci
	af = aP
	goto x
y:
	m.StepsLeft = b - 1
	ck = Fn11585(m, E, c, e)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		w = d
		x = c
		y = E
		z = e
		A = af
		B = g
		C = i
		D = 0
		goto a
	}
	ag = ck
	goto z
B:
	aS = base.B2i32(F < 0)
	if F < 0 {
		ah = F
		ai = aS
		goto F
	}
	aT = aS
	goto C
E:
	aV = 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[109]))))
	if cp&aV != 0 {
		a6 = r
		am = aV
		goto J
	}
	ak = r
	s = base.B2i32(r == 95)
	goto h
G:
	cr = m.G1
	if cr == 2 {
		goto ay
	}
	aW = 0
az:
	cy = m.G1
	aX = 0
	if base.B2i32(cy == aX)&base.B2i32(aX <= e) != 0 {
		goto aA
	}
	cI = m.G1
	a3 = 0
	if base.B2i32(cI == a3)|base.B2i32(aW == a3) != 0 {
		goto aB
	}
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = 1
	cQ = m.G1
	if cQ == a4 {
		w = d
		x = c
		y = ah
		z = e
		A = ai
		B = g
		C = i
		D = a4
		goto a
	}
	a5 = G
	goto H
aE:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	G = 0
	goto c
ay:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aW = cx
	goto az
aA:
	aY = 0
	if e == aY {
		aj = aY
		goto l
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[110]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[111]))))
	if aZ == 0 {
		goto aF
	}
	if e == 1 {
		goto f
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[110]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cC+aZ<<4)+uint32(_consts[111]))))
	if a0 == 0 {
		goto aG
	}
	if e == 2 {
		goto f
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[110]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(cE+a0<<4)+uint32(_consts[111]))))
	if a1 == 0 {
		goto aH
	}
	if e == 3 {
		goto f
	}
	a2 = 4
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[110]))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+a1<<(uint(a2)%32))+uint32(_consts[111]))))
	if cH == 0 {
		aj = a2
		goto l
	}
f:
	aj = 0
l:
	G = aj
	goto c
aF:
	G = 1
	goto c
aG:
	G = 2
	goto c
aH:
	G = 3
	goto c
aB:
	m.StepsLeft = b - 1
	Fn12479(m, 25341692, 25298587, 365, 25245916)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aE
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if s == 0 {
		v = g
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+486))))
	if al != 0 {
		a9 = al
		Q = s
		goto M
	}
	an = al
	j = e
	S = s
	T = i
	goto i
K:
	a7 = base.B2i32(i == 0)
	if i == 0 {
		an = a7
		j = e
		S = am
		T = i
		goto i
	}
	a8 = a7
	goto L
N:
	cU = *(*int32)(unsafe.Add(a, uint32(d+472)))
	cV = *(*int32)(unsafe.Add(a, uint32(d+336)))
	H = cV
	I = cU
	goto O
P:
	m.StepsLeft = b - 1
	cX = Fn11588(m, H, c, e, I)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		w = d
		x = c
		y = H
		z = e
		A = Q
		B = g
		C = I
		D = 2
		goto a
	}
	R = cX
	goto Q
R:
	if R != 0 {
		v = g
		goto b
	}
	bs = H
	bt = R
	au = Q
	av = I
	goto Y
S:
	c1 = *(*int32)(unsafe.Add(a, uint32(d+472)))
	U = c1
	goto T
U:
	ao = 0
	c3 = m.G1
	if c3 == 2 {
		goto aI
	}
	ap = U
	V = ao
aJ:
	da = m.G1
	if da == 2 {
		goto aK
	}
	bb = ao
aL:
	dh = m.G1
	if dh != 0 {
		goto aM
	}
	bc = base.B2i32(j == 0)
aN:
	di = m.G1
	if di == 0 {
		goto aO
	}
aP:
	dj = m.G1
	bm = 0
	if base.B2i32(dj == bm)|base.B2i32(bb == bm) != 0 {
		goto aQ
	}
aR:
	dl = m.G1
	if dl == 0 {
		goto aS
	}
	J = V
m:
	dm = m.G1
	if dm == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dy = m.G1
	if dy == 1 {
		w = d
		x = c
		y = U
		z = j
		A = S
		B = g
		C = T
		D = 3
		goto a
	}
	at = X
	goto V
aI:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 8
	c7 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ap = c8
	V = c9
	goto aJ
aU:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ap
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = V
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 8
	X = 0
	goto e
aK:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bb = dg
	goto aL
aM:
	bc = ao
	goto aN
aO:
	if bc == 0 {
		goto aV
	}
aW:
	X = 0
	goto e
aV:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= bd {
		goto aX
	}
	if j < 0 {
		goto aP
	}
	be = 4
	if uint32(be) <= uint32(j) {
		goto aY
	}
	bf = j
aZ:
	aq = c
	ar = 0
	bg = V
	bh = bf
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[110]))))
	if ar != 0 {
		goto a1
	}
	W = as & int32(base.Ui32(int32(255))>>(uint(bi)%32))
a2:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+ar<<4)+uint32(_consts[111]))))
	if bj == 0 {
		goto a3
	}
	bk = 1
	bl = bh - bk
	if bl != 0 {
		aq = aq + bk
		ar = bj
		bg = W
		bh = bl
		goto a0
	}
	J = 0
	goto m
aX:
	X = base.B2i32(uint32((bd-65)&255) < 26)
	goto e
aY:
	bf = be
	goto aZ
a3:
	if uint32(W) <= 130047 {
		J = W
		goto m
	}
	goto aW
a1:
	W = as&63 | bg<<6
	goto a2
aQ:
	m.StepsLeft = b - 1
	Fn12479(m, 25341692, 25298587, 335, 25177723)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aU
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bn = 3
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>8))+uint32(_consts[112]))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(bn)%32))&31|dn<<5)+uint32(_consts[113]))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(J&7|do<<(uint(bn)%32))+uint32(_consts[114]))))
	bp = 4
	X = base.B2i32(uint32(int32(uint32(bo&240)>>(uint(bp)%32))) <= uint32(ap)) & int32(uint32(bo&bp)>>2)
	goto e
W:
	br = dz
	goto X
Z:
	bu = c + au
	bv = n - bu
	aw = bu
	ax = base.B2i32(bv <= 0)
	ay = bv
	goto aa
ab:
	if ax != 0 {
		aG = aw
		aH = ay
		goto k
	}
	Y = d + 486
	Z = d + 336
	goto ac
ae:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	dE = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	u = dE
	aa = base.B2i32(dD != 1)
	goto af
ag:
	if aa != 0 {
		K = u
		bz = aa
		aA = t
		goto ak
	}
	by = base.B2i32(0 <= u)
	if 0 <= u {
		L = u
		bC = by
		bD = t
		goto an
	}
	dG = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = dG
	ac = by
	goto ah
ai:
	m.StepsLeft = b - 1
	dI = Fn11585(m, ab, f, t)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		w = ab
		x = f
		y = Y
		z = Z
		A = ac
		B = t
		C = av
		D = 4
		goto a
	}
	az = dI
	goto aj
al:
	bA = base.B2i32(K < 0)
	if K < 0 {
		bG = K
		aB = bA
		k = aA
		goto ap
	}
	bB = bA
	goto am
ao:
	bE = base.B2i32(L == 95)
	if L == 95 {
		bQ = bE
		aE = 1
		goto as
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[109]))))
	bF = 1
	aD = bE
	O = int32(uint32(dN)>>(uint(bF)%32)) & bF
	goto j
aq:
	dP = m.G1
	if dP == 2 {
		goto a4
	}
	bH = 0
a5:
	dW = m.G1
	bI = 0
	if base.B2i32(dW == bI)&base.B2i32(bI <= k) != 0 {
		goto a6
	}
	d6 = m.G1
	bO = 0
	if base.B2i32(d6 == bO)|base.B2i32(bH == bO) != 0 {
		goto a7
	}
a8:
	d8 = m.G1
	if d8 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ee = m.G1
	if ee == 1 {
		w = bG
		x = f
		y = Y
		z = Z
		A = aB
		B = k
		C = av
		D = 5
		goto a
	}
	bP = N
	goto ar
ba:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	N = 0
	goto d
a4:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bH = dV
	goto a5
a6:
	bJ = 0
	if k == bJ {
		aC = bJ
		goto n
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+uint32(_consts[110]))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+uint32(_consts[111]))))
	if bK == 0 {
		goto bb
	}
	if k == 1 {
		goto g
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[110]))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d0+bK<<4)+uint32(_consts[111]))))
	if bL == 0 {
		goto bc
	}
	if k == 2 {
		goto g
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[110]))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d2+bL<<4)+uint32(_consts[111]))))
	if bM == 0 {
		goto bd
	}
	if k == 3 {
		goto g
	}
	bN = 4
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[110]))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+bM<<(uint(bN)%32))+uint32(_consts[111]))))
	if d5 == 0 {
		aC = bN
		goto n
	}
g:
	aC = 0
n:
	N = aC
	goto d
bb:
	N = 1
	goto d
bc:
	N = 2
	goto d
bd:
	N = 3
	goto d
a7:
	m.StepsLeft = b - 1
	Fn12479(m, 25341692, 25298587, 365, 25245916)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto ba
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aF = f + aE
	ad = n - aF
	eh = base.B2i32(0 < ad)
	if 0 < ad {
		bw = eh
		f = aF
		bx = bQ
		t = ad
		goto ad
	}
	bR = aF
	bS = ad
	goto au
av:
	bT = aH
	goto aw
ax:
	m.StepsLeft = b
	return v
}
func Fn12056(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, B, C, D, E, F, n, G, H, I, c, r, s, J, K, L int32
	var N, O, P, Q, o, R, S, f, d, T, U, g, V, h, W, t int32
	var X, Y, i, Z, u, j, e, aa, k, ab, ac, v, ad, p, ae, w int32
	var af, ag, x, ah, y, z, A, ai, aj, ak, al, am, an, q, ao, ap int32
	var aq int32
	l = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	r = l
	s = l
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	o = l
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	f = r
	d = s
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	h = f
j:
	W = m.G1
	t = 0
	if base.B2i32(W == t)|base.B2i32(o == t) != 0 {
		goto k
	}
	i = h
l:
	Z = m.G1
	if Z == 0 {
		goto m
	}
	u = d
n:
	j = i
	e = u
a:
	aa = m.G1
	if aa != 0 {
		goto o
	}
	k = c + 184
p:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	p = k
r:
	ae = m.G1
	if ae == 0 {
		goto s
	}
t:
	x = p
u:
	ah = m.G1
	if ah == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 12
	F = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = G
	r = I
	s = H
	goto d
b:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = A
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = z
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 12
	m.StepsLeft = b
	return 0
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	o = Q
	goto f
g:
	S = *(*int32)(unsafe.Add(a, uint32(c+196)))
	f = base.B2i32(S == 129)
	d = 0
	goto h
i:
	if f != 0 {
		j = f
		e = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+192)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(U-1))))
	if g == 33 {
		j = g
		e = d
		goto a
	}
	V = base.B2i32(g == 63)
	if g == 63 {
		j = V
		e = d
		goto a
	}
	h = c + 184
	goto j
k:
	m.StepsLeft = b - 1
	X = Fn11944(m, c, h)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		y = h
		z = d
		A = 0
		goto b
	}
	i = X
	goto l
m:
	if i != 0 {
		x = i
		goto u
	}
	u = 8
	goto n
o:
	k = j
	goto p
q:
	m.StepsLeft = b - 1
	ac = Fn11945(m, c, k)
	a = m.M
	b = m.StepsLeft
	v = 1
	ad = m.G1
	if ad == v {
		y = k
		z = e
		A = v
		goto b
	}
	p = ac
	goto r
s:
	w = p + 2
	af = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	ag = af | e
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(ag)
	goto t
v:
	m.StepsLeft = b
	return x
}
