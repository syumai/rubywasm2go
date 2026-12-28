package p67

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p57"
	"unsafe"
)

func Fn1652(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, aq, ar, as, at, au, p, av, aw, ax, ay, b, d, J, R, az int32
	var aA, aB, aC, aD, aE, aF, g, aG, aH, aI, q, aJ, S, aK, aL, T int32
	var r, e, aM, s, aN, aO, aP, U, aQ, V, W, X, t, aR, Y, aS int32
	var aT, K, aU, aV, u, aW, aX, v, aY, aZ, a0, L, a1, a2, a3, a4 int32
	var a5, Z, aa, ab, a6, a7, w, a8, a9, n, ba, ac, x, f, bb, y int32
	var bc, bd, be, ad, bf, ae, af, ag, z, bg, bh, bi, N, bj, bk, A int32
	var bl, bm, B, bn, bo, bp, O, bq, br, bs, bt, bu, ah, ai, aj, bv int32
	var bw, C, bx, by, l, bz, bA, ak, D, al, am, bB, bC, bD, bE, E int32
	var bF, bG, bH, o, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var F, bU, bV, G, bW, bX, bY, P, bZ, b0, b1, b2, b3, an, ao, ap int32
	var b4, b5, Q, b6, b7, h, i, j, k, b8, b9, ca, cb, cc, cd, H int32
	var ce, cf, cg int32
	_, _, _, _, _, _ = a2, a4, br, bt, b0, b2
	I = 0
	aq = m.G1
	if aq == 2 {
		goto h
	}
	b = l0
	d = l1
	J = I
	R = I
i:
	az = m.G1
	if az == 2 {
		goto j
	}
	g = I
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	q = R
m:
	aJ = m.G1
	S = 0
	if base.B2i32(aJ == S)|base.B2i32(g == S) != 0 {
		goto n
	}
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	r = J
	e = q
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	s = r
s:
	aN = m.G1
	if aN == 0 {
		goto t
	}
	t = s
u:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		n = t
		goto b
	}
	K = t
e:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	u = K
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	v = u
A:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	L = v
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
	aa = L
E:
	ab = aa
F:
	a6 = m.G1
	if a6 == 0 {
		goto G
	}
	w = ab
H:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	n = w
b:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	x = n
	f = e
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	y = x
N:
	bc = m.G1
	if bc == 0 {
		goto O
	}
	z = y
P:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
R:
	bi = m.G1
	if bi == 0 {
		l = z
		goto c
	}
	N = z
f:
	bj = m.G1
	if bj == 0 {
		goto S
	}
	A = N
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
	B = A
V:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
	O = B
X:
	bq = m.G1
	if bq == 0 {
		goto Y
	}
	ai = O
Z:
	aj = ai
aa:
	bv = m.G1
	if bv == 0 {
		goto ab
	}
	C = aj
ac:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 6) != 0 {
		goto ad
	}
ae:
	l = C
c:
	bz = m.G1
	bA = m.G1
	if bA != 0 {
		goto af
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = ak
	al = base.B2i32(ak == 0)
ag:
	if al != 0 {
		goto ah
	}
	am = 1
ai:
	if am != 0 {
		goto aj
	}
ak:
	bD = m.G1
	if bD == 0 {
		goto al
	}
	E = D
am:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 8) != 0 {
		goto an
	}
ao:
	bH = m.G1
	if bH != 0 {
		goto ap
	}
	o = base.B2i32(b == 0)
aq:
	bI = m.G1
	if bI == 0 {
		goto ar
	}
as:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 9) != 0 {
		goto at
	}
au:
	bR = m.G1
	if bR == 0 {
		goto av
	}
g:
	bS = m.G1
	if bS == 0 {
		goto aw
	}
	F = b
ax:
	bU = m.G1
	if bU == 0 {
		goto ay
	}
	G = F
az:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(g == 10) != 0 {
		goto aA
	}
	P = G
aB:
	bZ = m.G1
	if bZ == 0 {
		goto aC
	}
	ao = P
aD:
	ap = ao
aE:
	b4 = m.G1
	if b4 == 0 {
		goto aF
	}
	Q = ap
aG:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 11) != 0 {
		goto aH
	}
d:
	m.StepsLeft = c
	return
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = av
	d = ay
	J = aw
	R = ax
	goto i
a:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = k
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	m.StepsLeft = c
	return
j:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	g = aF
	goto k
l:
	if d == 0 {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aH != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	q = aI
	goto m
n:
	m.StepsLeft = c - 1
	Fn1655(m, b, q)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		h = b
		i = J
		j = q
		k = 0
		goto a
	}
	goto o
p:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	r = base.B2i32(T == 0)
	e = T
	goto q
r:
	if r != 0 {
		n = r
		goto b
	}
	s = base.B2i32(b == 0)
	goto s
t:
	if s != 0 {
		K = s
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aO) <= uint32(e) {
		goto aI
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aP) <= uint32(e) {
		goto aJ
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(e) < uint32(aQ)) {
		V = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = V
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
		n = V
		goto b
	}
aI:
	W = *(*int32)(unsafe.Add(a, uint32(b)+552))
	X = base.B2i32(W == 0)
	if W == 0 {
		K = X
		goto e
	}
	t = X
	goto u
aJ:
	U = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	n = U
	goto b
v:
	m.StepsLeft = c - 1
	Fn1656(m, b, e)
	a = m.M
	c = m.StepsLeft
	Y = 1
	aS = m.G1
	if aS == Y {
		h = b
		i = t
		j = e
		k = Y
		goto a
	}
	goto w
x:
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	u = base.B2i32(aV == 0)
	goto y
z:
	if u != 0 {
		ab = u
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	v = aX
	goto A
B:
	m.StepsLeft = c - 1
	aZ = m.T0[v].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		h = b
		i = v
		j = e
		k = 2
		goto a
	}
	L = aZ
	goto C
D:
	a2 = 18697960
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = a3 - L
	a4 = 18697996
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = a5 - 1
	*(*int32)(unsafe.Add(a, _consts[3])) = Z
	aa = Z
	goto E
G:
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	w = a7
	goto H
I:
	m.StepsLeft = c - 1
	m.T0[w].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		h = b
		i = w
		j = e
		k = 3
		goto a
	}
	goto J
K:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = base.B2i32(ac == 0)
	f = ac
	goto L
M:
	if x != 0 {
		l = x
		goto c
	}
	y = base.B2i32(b == 0)
	goto N
O:
	if y != 0 {
		N = y
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bd) <= uint32(f) {
		goto aK
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(be) <= uint32(f) {
		goto aL
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(f) < uint32(bf)) {
		ae = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = ae
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
		l = ae
		goto c
	}
aK:
	af = *(*int32)(unsafe.Add(a, uint32(b)+552))
	ag = base.B2i32(af == 0)
	if af == 0 {
		N = ag
		goto f
	}
	z = ag
	goto P
aL:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f
	l = ad
	goto c
Q:
	m.StepsLeft = c - 1
	Fn1656(m, b, f)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		h = b
		i = z
		j = f
		k = 4
		goto a
	}
	goto R
S:
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	A = base.B2i32(bk == 0)
	goto T
U:
	if A != 0 {
		aj = A
		goto aa
	}
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	B = bm
	goto V
W:
	m.StepsLeft = c - 1
	bo = m.T0[B].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		h = b
		i = B
		j = f
		k = 5
		goto a
	}
	O = bo
	goto X
Y:
	br = 18697960
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = bs - O
	bt = 18697996
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = bu - 1
	*(*int32)(unsafe.Add(a, _consts[3])) = ah
	ai = ah
	goto Z
ab:
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	C = bw
	goto ac
ad:
	m.StepsLeft = c - 1
	m.T0[C].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		h = b
		i = C
		j = f
		k = 6
		goto a
	}
	goto ae
af:
	D = f
	al = l
	goto ag
ah:
	am = bz
	goto ai
aj:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 7) != 0 {
		goto aM
	}
aN:
	goto ak
aM:
	m.StepsLeft = c - 1
	Fn1657(m, b, D)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = b
		i = l
		j = D
		k = 7
		goto a
	}
	goto aN
al:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = bE
	goto am
an:
	m.StepsLeft = c - 1
	Fn1658(m, b, E)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		h = b
		i = l
		j = E
		k = 8
		goto a
	}
	goto ao
ap:
	o = E
	goto aq
ar:
	if o != 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bJ) <= uint32(d) {
		goto aO
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bK) <= uint32(d) {
		goto aP
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(bM)) {
		bN = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = bN
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		m.StepsLeft = c
		return
	}
aO:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if bO == 0 {
		goto g
	}
	goto as
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	m.StepsLeft = c
	return
at:
	m.StepsLeft = c - 1
	Fn1656(m, b, d)
	a = m.M
	c = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = b
		i = l
		j = o
		k = 9
		goto a
	}
	goto au
av:
	m.StepsLeft = c
	return
aw:
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	F = base.B2i32(bT == 0)
	goto ax
ay:
	if F != 0 {
		ap = F
		goto aE
	}
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	G = bV
	goto az
aA:
	m.StepsLeft = c - 1
	bX = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		h = G
		i = l
		j = o
		k = 10
		goto a
	}
	P = bX
	goto aB
aC:
	b0 = 18697960
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b1 - P
	b2 = 18697996
	b3 = *(*int32)(unsafe.Add(a, _consts[3]))
	an = b3 - 1
	*(*int32)(unsafe.Add(a, _consts[3])) = an
	ao = an
	goto aD
aF:
	b5 = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = b5
	goto aG
aH:
	m.StepsLeft = c - 1
	m.T0[Q].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		h = Q
		i = l
		j = o
		k = 11
		goto a
	}
	goto d
	goto d
}
func Fn1710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ir, is, it, iu, iv, E, iw, ix, iy, iz, iA, iB, iC, iD, iE int32
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, cw, bI, cx, cy, cz, fM, fN int32
	var cA, cB, fO, cC, cD, cE, eg, cF, cG, cH, cI, iO, iP, iQ, iR, iS int32
	var iT, iU, cJ, iV, fP, eh, ei, ah, iW, ej, b4, cK, dj, dk, dl, cL int32
	var cM, dm, dn, iX, fQ, iY, iZ, i0, fR, i1, i2, bJ, ek, fS, el, i3 int32
	var fT, i4, do, i5, fU, i6, i7, i8, i9, fV, ja, fW, c, fX, b5, A int32
	var B, bK, em, b6, C, en, d, b7, b8, b9, ca, cb, cc, cd, ce, jb int32
	var fY, cN, cf, jc, jd, je, cO, jf, fZ, dp, eo, jg, dq, f0, f1, f2 int32
	var f3, aB, Z, e, ep, aC, eq, ar, ai, be, as, aj, ak, al, am, jh int32
	var ji, jj, I, jk, dr, jl, cP, jm, ds, jn, f4, f5, jo, er, f6, es int32
	var cQ, aD, jp, jq, jr, bf, js, jt, dt, ju, f7, f8, cR, cS, et, jv int32
	var jw, jx, eu, jy, f9, du, ga, gb, gc, gd, ge, ev, ew, jz, gf, gg int32
	var gh, ex, an, ey, J, jA, dv, aa, jB, gi, gj, gk, gl, gm, at, ay int32
	var ab, bg, ez, eA, ac, cg, ch, ci, jC, jD, jE, cj, jF, cT, jG, gn int32
	var dw, eB, jH, gp, gq, gr, gs, eC, dx, jI, jJ, jK, gt, gu, eD, jL int32
	var gv, jM, jN, gw, ao, ap, au, jO, dy, gx, gy, eE, eF, jP, eG, jQ int32
	var jR, jS, jT, jU, gz, jV, jW, ad, dz, jX, jY, jZ, j0, j1, j2, j3 int32
	var gA, j4, j5, dA, gB, j6, j7, gC, dB, j8, gD, j9, eH, eI, eJ, ka int32
	var gE, kb, kc, gF, kd, ke, kf, kg, kh, ki, kj, kk, gG, kl, km, kn int32
	var eK, ko, gH, gI, az, kp, cU, dC, gJ, gK, kq, kr, eL, ks, dD, gL int32
	var dE, eM, cV, cW, kt, ku, kv, gM, dF, kw, cX, kx, gN, eN, cY, cZ int32
	var c0, dG, c1, c2, c3, c4, ky, gO, gP, dH, gQ, gR, gS, gT, gU, kz int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, eO, kA, g6, g7, g8 int32
	var aE, eP, eQ, aF, ck, bh, bi, aG, aH, bj, bk, bl, bm, kB, dI, kC int32
	var kD, kE, dJ, kF, eR, g9, kG, c5, bn, cl, kH, ha, kI, kJ, kK, hb int32
	var c6, kL, kM, kN, hc, dK, kO, kP, kQ, dL, dM, dN, eS, dO, cm, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, kR, hd, he, dX, N, aI, ae, D, c7 int32
	var O, P, Q, R, S, T, U, V, kS, kT, c8, kU, kV, kW, kX, hf int32
	var av, kY, kZ, k0, k1, hg, hh, cn, k2, k3, k4, k5, k6, hi, k7, hj int32
	var k8, c9, bL, k9, hk, la, lb, lc, ld, le, dY, lf, lg, dZ, lh, li int32
	var lj, eT, lk, ll, hl, lm, ln, hm, hn, ho, hp, d0, lo, lp, da, lq int32
	var lr, ls, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var lt, lu, hE, hF, co, bM, bN, bO, bP, aJ, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, lv, hG, hH, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, d1 int32
	var e4, e5, e6, e7, e8, e9, fa, fb, lw, lx, hI, fc, hJ, fd, fe, ff int32
	var db, fg, hK, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, ly, d2 int32
	var hL, hM, hN, aK, cp, aL, aM, aN, aq, aO, aw, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, lz, lA, dc, lB, hO, lC, lD, lE, hP, fs int32
	var lF, lG, lH, hQ, hR, H, hS, bo, bp, bq, br, bs, G, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, lI, lJ, lK, hT, lL, hU, lM, dd int32
	var lN, hV, lO, lP, lQ, lR, lS, d3, lT, lU, d4, lV, lW, lX, ft, lY int32
	var lZ, l5, l6, l7, hW, hX, hY, fu, l8, l9, d5, ma, mb, W, bY, bE int32
	var a0, K, bZ, a1, a2, a3, ax, X, a4, a5, aA, a6, a7, a8, a9, ba int32
	var mc, hZ, h0, h1, fv, md, fw, me, mf, mg, mh, mi, h2, mj, mk, af int32
	var d6, ml, mm, mn, mo, mp, mq, mr, h3, ms, mt, d7, h4, mu, mv, h5 int32
	var d8, mw, h6, mx, fx, fy, fz, my, h7, mz, mA, h8, mB, mC, mD, mE int32
	var mF, mG, mH, mI, h9, mJ, mK, mL, fA, mM, bb, mN, fB, mO, mP, fC int32
	var mQ, mR, mS, ag, mT, d9, mU, mV, ea, mW, eb, mX, ia, ec, mY, fD int32
	var cq, ib, ic, id, ie, fE, ig, ih, ii, fF, ij, ik, mZ, de, il, im int32
	var cr, m0, m1, m2, cs, m3, fG, fH, m4, in, ed, m5, m6, m7, ee, m8 int32
	var io, m9, ct, cu, na, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, nb, nc, nd, ne, nf, ng, F, nh int32
	var ni, nj int32
	var nk, df, cv, bF, b0, fI, b1, b2, dg, dh, ip, bG, ef, Y, iq, b3 int64
	var fJ, fK, bc, bH, bd, di, fL, z int64
	_, _, _, _ = ll, lm, lZ, l6
	L = 0
	ir = m.G1
	if ir == 2 {
		goto v
	}
	cw = l0
	bI = l1
	cx = l2
	cy = l3
	cz = l4
	fM = L
	fN = L
	cA = L
	cB = L
	fO = L
	cC = L
	cD = L
	cE = L
	eg = L
	cF = L
	cG = L
	cH = L
	cI = L
	df = 0
w:
	iO = m.G1
	if iO == 2 {
		goto x
	}
	cJ = L
y:
	iV = m.G1
	if iV == 0 {
		goto z
	}
	ei = fN
	ah = fO
A:
	iW = m.G1
	if iW == 0 {
		goto B
	}
	cL = cw
	cM = fM
	dm = ei
	dn = eg
C:
	iX = m.G1
	fQ = 0
	if base.B2i32(iX == fQ)|base.B2i32(cJ == fQ) != 0 {
		goto D
	}
E:
	iZ = m.G1
	if iZ == 0 {
		goto F
	}
G:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(cJ == 1) != 0 {
		goto H
	}
I:
	i2 = m.G1
	if i2 == 0 {
		ct = cM
		cu = ah
		goto b
	}
	bJ = cL
	ek = cM
	fS = dm
	el = dn
J:
	i3 = m.G1
	if i3 == 0 {
		goto K
	}
	do = fS
L:
	i5 = m.G1
	if do != 0 {
		goto M
	}
	fU = 1
N:
	if fU != 0 {
		goto O
	}
P:
	i9 = m.G1
	if i9 == 0 {
		goto Q
	}
m:
	if bI != 0 {
		goto R
	}
	fV = 17012653
S:
	ja = m.G1
	if ja != 0 {
		goto T
	}
	fW = fV
U:
	c = bJ
	fX = bI
	b5 = cx
	A = cy
	B = cz
	bK = fW
	em = do
	b6 = cA
	C = cJ
	en = cB
	d = ah
	b7 = cC
	b8 = cD
	b9 = cE
	ca = el
	cb = cF
	cc = cG
	cd = cH
	ce = cI
	cv = df
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = m.G1
	if jb == 0 {
		goto W
	}
	cN = fX
	cf = em
X:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(C == 3) != 0 {
		goto Y
	}
	cO = en
Z:
	jf = m.G1
	if jf == 0 {
		goto aa
	}
	dp = cN
	eo = bK
ab:
	jg = m.G1
	if jg == 0 {
		goto ac
	}
	f0 = dp
	f1 = b6
	f2 = b9
	f3 = ca
ad:
	aB = f0
	Z = b5
	e = eo
	ep = cf
	aC = f1
	eq = cO
	ar = b7
	ai = b8
	be = f2
	as = f3
	aj = cb
	ak = cc
	al = cd
	am = ce
	bF = cv
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(C == 4) != 0 {
		goto af
	}
	I = eq
ag:
	jk = m.G1
	if jk != 0 {
		goto ah
	}
	dr = base.B2i32(Z == 0)
ai:
	jl = m.G1
	if jl == 0 {
		goto aj
	}
	cP = dr
ak:
	jm = m.G1
	if jm == 0 {
		goto al
	}
	es = aB
	cQ = cP
	aD = be
	b0 = bF
am:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(C == 5) != 0 {
		goto an
	}
	bf = aC
ao:
	js = m.G1
	if js == 0 {
		goto ap
	}
	dt = es
aq:
	ju = m.G1
	if ju == 0 {
		goto ar
	}
	f7 = dt
	f8 = cQ
as:
	cR = f7
	cS = f8
	et = ar
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(C == 6) != 0 {
		goto au
	}
	eu = et
av:
	jy = m.G1
	if jy == 0 {
		goto aw
	}
	gb = cR
	gc = cS
	gd = eu
ax:
	ge = gb
	ev = gc
	ew = gd
ay:
	jz = m.G1
	if jz == 0 {
		goto az
	}
	gg = ge
aA:
	gh = gg
	ex = ev
	an = bf
	ey = ew
	J = aD
	fI = b0
aB:
	jA = m.G1
	if jA == 0 {
		goto aC
	}
	dv = gh
	aa = as
aD:
	jB = m.G1
	if jB == 0 {
		goto aE
	}
	gk = dv
	gl = ex
	gm = aj
aF:
	at = gk
	ay = Z
	ab = gl
	bg = I
	ez = ey
	eA = ai
	ac = gm
	cg = ak
	ch = al
	ci = am
	b1 = fI
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(C == 7) != 0 {
		goto aH
	}
	cj = eA
aI:
	jF = m.G1
	if jF == 0 {
		goto aJ
	}
	cT = ez
aK:
	jG = m.G1
	if jG == 0 {
		goto aL
	}
	dw = cT
	eB = cj
aM:
	jH = m.G1
	if jH == 0 {
		goto aN
	}
	eC = dw
	dx = eB
aO:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(C == 8) != 0 {
		goto aP
	}
aQ:
	jK = m.G1
	if jK != 0 {
		goto aR
	}
	gt = 17928904
aS:
	gu = eC
	eD = gt
aT:
	jL = m.G1
	if jL == 0 {
		goto aU
	}
	gw = gu
	ao = eD
	ap = ch
	au = ci
aV:
	jO = m.G1
	if jO|ap == 0 {
		goto aW
	}
	eE = gw
	eF = cg
aX:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(C == 9) != 0 {
		goto aY
	}
	gH = eF
aZ:
	gI = eE
	az = gH
a0:
	kp = m.G1
	if kp == 0 {
		goto a1
	}
	dE = at
	eM = ay
	cV = bg
	cW = gI
	dg = b1
a2:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(C == 10) != 0 {
		goto a3
	}
a4:
	kv = m.G1
	if kv == 0 {
		goto a5
	}
	cY = dE
	cZ = eM
	c0 = cV
	dG = cW
	c1 = ao
	c2 = az
	c3 = ap
	c4 = au
	dh = dg
h:
	ky = m.G1
	if ky == 0 {
		goto a6
	}
	gR = cY
	gS = ab
	gT = dG
	gU = ac
a7:
	kz = m.G1
	if kz != 0 {
		goto a8
	}
	gV = J
a9:
	gW = gR
	gX = cZ
	gY = gS
	gZ = c0
	g0 = gT
	g1 = c1
	g2 = gU
	g3 = c2
	g4 = c3
	g5 = c4
	ip = dh
	eO = gV
ba:
	kA = m.G1
	if kA == 0 {
		goto bb
	}
	g7 = gW
bc:
	g8 = g7
	aE = gX
	eP = eO
	eQ = gY
	aF = an
	ck = gZ
	bh = g0
	bi = g1
	aG = J
	aH = aa
	bj = g2
	bk = g3
	bl = g4
	bm = g5
	bG = ip
bd:
	kB = m.G1
	if kB != 0 {
		goto be
	}
	dI = 1
bf:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(C == 11) != 0 {
		goto bg
	}
	dJ = eQ
bh:
	kF = m.G1
	if kF == 0 {
		goto bi
	}
	c5 = dI
	bn = eP
	cl = dJ
bj:
	kH = m.G1
	if c5 != 0 {
		goto bk
	}
	ha = 1
bl:
	if ha != 0 {
		goto bm
	}
	c6 = c5
bn:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(C == 13) != 0 {
		goto bo
	}
bp:
	kN = m.G1
	if kN == 0 {
		goto bq
	}
	dK = ck
br:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(C == 14) != 0 {
		goto bs
	}
bt:
	kQ = m.G1
	if kQ == 0 {
		H = c
		hS = c6
		bo = aE
		bp = A
		bq = B
		br = bn
		bs = cl
		G = aF
		bt = C
		bu = dK
		bv = d
		bw = bh
		bx = bi
		by = aG
		bz = aH
		bA = bj
		bB = bk
		bC = bl
		bD = bm
		bH = bG
		goto bu
	}
	dL = c6
	dM = aE
	dN = bn
	eS = cl
	dO = aF
	cm = dK
	dP = bh
	dQ = bi
	dR = aG
	dS = aH
	dT = bj
	dU = bk
	dV = bl
	dW = bm
	ef = bG
n:
	kR = m.G1
	if kR == 0 {
		goto bv
	}
	he = eS
bw:
	dX = dL
	N = dM
	aI = dN
	ae = he
	D = dO
	c7 = cm
	O = dP
	P = dQ
	Q = dR
	R = dS
	S = dT
	T = dU
	U = dV
	V = dW
	Y = ef
i:
	kS = m.G1
	if kS == 0 {
		goto bx
	}
	c8 = dX
by:
	kU = m.G1
	if kU|c8 != 0 {
		goto bz
	}
	av = 0
bA:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(C == 16) != 0 {
		goto bB
	}
bC:
	k0 = m.G1
	if k0 == 0 {
		goto bD
	}
	c9 = c8
	bL = aI
bE:
	k9 = m.G1
	if c9 != 0 {
		goto bF
	}
	hk = 1
bG:
	if hk != 0 {
		goto bH
	}
bI:
	ld = m.G1
	if ld == 0 {
		goto bJ
	}
	dY = c9
bK:
	lf = m.G1
	if lf == 0 {
		goto bL
	}
	dZ = dY
bM:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(C == 18) != 0 {
		goto bN
	}
	eT = dZ
bO:
	lk = m.G1
	if lk == 0 {
		goto bP
	}
	hn = eT
	ho = ae
bQ:
	hp = hn
	d0 = ho
bR:
	lo = m.G1
	if lo == 0 {
		goto bS
	}
	da = hp
bT:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(C == 19) != 0 {
		goto bU
	}
bV:
	ls = m.G1
	if ls == 0 {
		co = da
		bM = N
		bN = bL
		bO = d0
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		b3 = Y
		goto c
	}
	hq = da
	hr = N
	hs = bL
	ht = d0
	hu = D
	hv = av
	hw = O
	hx = P
	hy = Q
	hz = R
	hA = S
	hB = T
	hC = U
	hD = V
	iq = Y
bW:
	lt = m.G1
	if lt == 0 {
		goto bX
	}
	hE = hs
	hF = hv
bY:
	co = hq
	bM = hr
	bN = hE
	bO = ht
	bP = hu
	aJ = hF
	bQ = hw
	bR = hx
	bS = hy
	bT = hz
	bU = hA
	bV = hB
	bW = hC
	bX = hD
	b3 = iq
c:
	lv = m.G1
	if lv == 0 {
		goto bZ
	}
	hH = co
b0:
	eU = c
	eV = hH
	eW = bM
	eX = A
	eY = B
	eZ = bN
	e0 = bO
	e1 = bP
	e2 = C
	e3 = aJ
	d1 = d
	e4 = bQ
	e5 = bR
	e6 = bS
	e7 = bT
	e8 = bU
	e9 = bV
	fa = bW
	fb = bX
	fJ = b3
o:
	lw = m.G1
	if lw == 0 {
		goto b1
	}
	hI = eZ
b2:
	fc = eU
	hJ = eV
	fd = eW
	fe = eX
	ff = eY
	db = hI
	fg = e0
	hK = e1
	fh = e2
	fi = e3
	fj = d1
	fk = e4
	fl = e5
	fm = e6
	fn = e7
	fo = e8
	fp = e9
	fq = fa
	fr = fb
	fK = fJ
b3:
	ly = m.G1
	if ly == 0 {
		goto b4
	}
	hM = hJ
	hN = hK
b5:
	aK = fc
	cp = hM
	aL = fd
	aM = fe
	aN = ff
	aq = db
	aO = fg
	aw = hN
	aP = fh
	aQ = fi
	aR = fj
	aS = fk
	aT = fl
	aU = fm
	aV = fn
	aW = fo
	aX = fp
	aY = fq
	aZ = fr
	bc = fK
d:
	lz = m.G1
	if lz == 0 {
		goto b6
	}
	dc = cp
b7:
	lB = m.G1
	if dc != 0 {
		goto b8
	}
	hO = 1
b9:
	if hO != 0 {
		goto ca
	}
	fs = dc
cb:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(aP == 21) != 0 {
		goto cc
	}
cd:
	lH = m.G1
	if lH == 0 {
		goto ce
	}
	hR = fs
cf:
	H = aK
	hS = hR
	bo = aL
	bp = aM
	bq = aN
	br = aq
	bs = aO
	G = aw
	bt = aP
	bu = aQ
	bv = aR
	bw = aS
	bx = aT
	by = aU
	bz = aV
	bA = aW
	bB = aX
	bC = aY
	bD = aZ
	bH = bc
bu:
	lI = m.G1
	if lI == 0 {
		goto cg
	}
	dd = hS
ch:
	lN = m.G1
	if dd != 0 {
		goto ci
	}
	hV = 1
cj:
	if hV != 0 {
		goto ck
	}
cl:
	lR = m.G1
	if lR == 0 {
		goto cm
	}
	d3 = dd
cn:
	lT = m.G1
	if lT == 0 {
		goto co
	}
	d4 = d3
cp:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(bt == 23) != 0 {
		goto cq
	}
	ft = br
cr:
	lY = m.G1
	if lY == 0 {
		goto cs
	}
	hX = d4
ct:
	hY = hX
	fu = ft
cu:
	l8 = m.G1
	if l8 == 0 {
		goto cv
	}
	d5 = hY
cw:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(bt == 24) != 0 {
		goto cx
	}
cy:
	W = H
	bY = d5
	bE = bo
	a0 = bp
	K = bq
	bZ = fu
	a1 = bs
	a2 = G
	a3 = bt
	ax = bu
	X = bv
	a4 = bw
	a5 = bx
	aA = by
	a6 = bz
	a7 = bA
	a8 = bB
	a9 = bC
	ba = bD
	bd = bH
e:
	mc = m.G1
	if mc == 0 {
		goto cz
	}
	fv = bY
cA:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(a3 == 25) != 0 {
		goto cB
	}
	bb = bZ
cC:
	mN = m.G1
	if mN != 0 {
		goto cD
	}
	fB = base.B2i32(K == 0)
cE:
	mO = m.G1
	if mO == 0 {
		goto cF
	}
	fC = fB
cG:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(a3 == 26) != 0 {
		goto cH
	}
	ag = fC
cI:
	mT = m.G1
	if mT != 0 {
		goto cJ
	}
	d9 = base.B2i32(ag == 0)
cK:
	mU = m.G1
	if mU == 0 {
		goto cL
	}
	cr = a1
	di = bd
cM:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(a3 == 27) != 0 {
		goto cN
	}
	cs = aA
cO:
	m3 = m.G1
	if m3 == 0 {
		goto cP
	}
	fG = cr
	fH = cs
	fL = di
p:
	m4 = m.G1
	if m4 == 0 {
		goto cQ
	}
	ed = bb
cR:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(a3 == 28) != 0 {
		goto cS
	}
cT:
	m7 = m.G1
	if m7 == 0 {
		ct = ed
		cu = X
		goto b
	}
	ee = ed
q:
	m8 = m.G1
	if m8|K == 0 {
		ct = ee
		cu = X
		goto b
	}
	io = ee
cU:
	m9 = m.G1
	if m9 == 0 {
		goto cV
	}
cW:
	ct = io
	cu = X
b:
	na = m.G1
	if na == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 80
	iv = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(E)))
	ix = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iA = *(*int32)(unsafe.Add(a, uint32(E)+20))
	iB = *(*int32)(unsafe.Add(a, uint32(E)+24))
	iC = *(*int32)(unsafe.Add(a, uint32(E)+28))
	iD = *(*int32)(unsafe.Add(a, uint32(E)+32))
	iE = *(*int32)(unsafe.Add(a, uint32(E)+36))
	iF = *(*int32)(unsafe.Add(a, uint32(E)+40))
	iG = *(*int32)(unsafe.Add(a, uint32(E)+44))
	iH = *(*int32)(unsafe.Add(a, uint32(E)+48))
	nk = *(*int64)(unsafe.Add(a, uint32(E)+52))
	iI = *(*int32)(unsafe.Add(a, uint32(E)+60))
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+64))
	iK = *(*int32)(unsafe.Add(a, uint32(E)+68))
	iL = *(*int32)(unsafe.Add(a, uint32(E)+72))
	iM = *(*int32)(unsafe.Add(a, uint32(E)+76))
	iN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cw = iw
	bI = iN
	cx = ix
	cy = iy
	cz = iz
	fM = iA
	fN = iB
	cA = iC
	cB = iE
	fO = iD
	cC = iF
	cD = iH
	cE = iG
	eg = iI
	cF = iJ
	cG = iL
	cH = iK
	cI = iM
	df = nk
	goto w
a:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = y
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(F)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = x
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 80
	m.StepsLeft = b
	return 0
x:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	cJ = iU
	goto y
z:
	fP = m.G0
	eh = fP - 32
	m.G0 = eh
	*(*int32)(unsafe.Add(a, uint32(eh)+24)) = 0
	ei = fP
	ah = eh
	goto A
B:
	if cw == 0 {
		goto cY
	}
	ej = 16894853
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+93)))
	cK = b4 - 109
	switch cK {
	case 0:
		goto cZ
	case 1, 2, 3, 4, 5, 6, 7, 8:
		dj = ej
		dk = b4
		dl = cK
		goto j
	case 9:
		bJ = cw
		ek = ej
		fS = b4
		el = cK
		goto J
	default:
	}
	if b4 != 186 {
		dj = ej
		dk = b4
		dl = cK
		goto j
	}
cZ:
	dj = 16900589
	dk = b4
	dl = cK
j:
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = dj
	cL = ah + 16
	cM = 21
	dm = dk
	dn = dl
	goto C
cY:
	dj = 16924743
	dk = ei
	dl = eg
	goto j
D:
	m.StepsLeft = b - 1
	Fn1651(m, 21, 16826169, cL)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		f = cL
		g = bI
		h = cx
		i = cy
		j = cz
		k = cM
		l = dm
		n = cA
		o = cB
		p = ah
		q = cC
		r = cD
		s = cE
		t = dn
		u = cF
		v = cG
		w = cH
		x = cI
		z = df
		y = 0
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 145953
	*(*int32)(unsafe.Add(a, uint32(ah))) = 16871287
	goto G
H:
	m.StepsLeft = b - 1
	Fn1651(m, 21, 16912702, ah)
	a = m.M
	b = m.StepsLeft
	fR = 1
	i1 = m.G1
	if i1 == fR {
		f = cL
		g = bI
		h = cx
		i = cy
		j = cz
		k = cM
		l = dm
		n = cA
		o = cB
		p = ah
		q = cC
		r = cD
		s = cE
		t = dn
		u = cF
		v = cG
		w = cH
		x = cI
		z = df
		y = fR
		goto a
	}
	goto I
K:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(bJ)+64)) = fT
	i4 = *(*int32)(unsafe.Add(a, uint32(bJ)+312))
	do = base.B2i32(i4 == fT)
	goto L
M:
	fU = i5
	goto N
O:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(cJ == 2) != 0 {
		goto c0
	}
c1:
	i8 = m.G1
	if i8 == 0 {
		goto m
	}
	goto P
c0:
	m.StepsLeft = b - 1
	Fn1725(m, bJ, 0)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		f = bJ
		g = bI
		h = cx
		i = cy
		j = cz
		k = ek
		l = do
		n = cA
		o = cB
		p = ah
		q = cC
		r = cD
		s = cE
		t = el
		u = cF
		v = cG
		w = cH
		x = cI
		z = df
		y = 2
		goto a
	}
	goto c1
Q:
	*(*int32)(unsafe.Add(a, uint32(bJ)+68)) = -1
	goto m
R:
	fV = bI
	goto S
T:
	fW = ek
	goto U
W:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if fY != 0 {
		cN = d + 28
		cf = d + 24
		goto X
	}
	eU = c
	eV = fY
	eW = b5
	eX = A
	eY = B
	eZ = bK
	e0 = em
	e1 = b6
	e2 = C
	e3 = 0
	d1 = d
	e4 = b7
	e5 = b8
	e6 = b9
	e7 = ca
	e8 = cb
	e9 = cc
	fa = cd
	fb = ce
	fJ = cv
	goto o
Y:
	m.StepsLeft = b - 1
	jd = Fn1706(m, c, bK, -1, 128, 0, cf, cN)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		f = c
		g = cN
		h = b5
		i = A
		j = B
		k = bK
		l = cf
		n = b6
		o = en
		p = d
		q = b7
		r = b8
		s = b9
		t = ca
		u = cb
		v = cc
		w = cd
		x = ce
		z = cv
		y = 3
		goto a
	}
	cO = jd
	goto Z
aa:
	if cO != 0 {
		eU = c
		eV = cN
		eW = b5
		eX = A
		eY = B
		eZ = bK
		e0 = cf
		e1 = b6
		e2 = C
		e3 = cO
		d1 = d
		e4 = b7
		e5 = b8
		e6 = b9
		e7 = ca
		e8 = cb
		e9 = cc
		fa = cd
		fb = ce
		fJ = cv
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dp = base.B2i32(fZ == 0)
	eo = fZ
	goto ab
ac:
	if dp != 0 {
		hq = dp
		hr = b5
		hs = eo
		ht = cf
		hu = b6
		hv = cO
		hw = b7
		hx = b8
		hy = b9
		hz = ca
		hA = cb
		hB = cc
		hC = cd
		hD = ce
		iq = cv
		goto bW
	}
	dq = 0
	f0 = dq
	f1 = dq
	f2 = dq
	f3 = dq
	goto ad
af:
	m.StepsLeft = b - 1
	ji = Fn1707(m, e)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		f = c
		g = aB
		h = Z
		i = A
		j = B
		k = e
		l = ep
		n = aC
		o = eq
		p = d
		q = ar
		r = ai
		s = be
		t = as
		u = aj
		v = ak
		w = al
		x = am
		z = bF
		y = 4
		goto a
	}
	I = ji
	goto ag
ah:
	dr = ep
	goto ai
aj:
	if dr != 0 {
		dL = aB
		dM = Z
		dN = e
		eS = dr
		dO = aC
		cm = I
		dP = ar
		dQ = ai
		dR = be
		dS = as
		dT = aj
		dU = ak
		dV = al
		dW = am
		ef = bF
		goto n
	}
	cP = base.B2i32(I == 100)
	goto ak
al:
	if cP == 0 {
		goto c2
	}
	if aB != 0 {
		gh = aB
		ex = cP
		an = aC
		ey = ar
		J = be
		fI = bF
		goto aB
	}
	f5 = cP
c3:
	if e != 0 {
		goto c4
	}
	er = 0
c5:
	f6 = er<<3 | 4
	es = f6
	cQ = f5
	aD = er
	b0 = base.I64_extend_i32_u(f6)
	goto am
c2:
	ds = base.B2i32(I != 101)
	if I != 101 {
		dX = aB
		N = Z
		aI = e
		ae = ds
		D = aC
		c7 = I
		O = ar
		P = ai
		Q = be
		R = as
		S = aj
		T = ak
		U = al
		V = am
		Y = bF
		goto i
	}
	if aB != 0 {
		dX = aB
		N = Z
		aI = e
		ae = ds
		D = aC
		c7 = I
		O = ar
		P = ai
		Q = be
		R = as
		S = aj
		T = ak
		U = al
		V = am
		Y = bF
		goto i
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	f4 = jn & 1
	if f4 != 0 {
		f5 = ds
		goto c3
	}
	dX = f4
	N = Z
	aI = e
	ae = ds
	D = aC
	c7 = I
	O = ar
	P = ai
	Q = be
	R = as
	S = aj
	T = ak
	U = al
	V = am
	Y = bF
	goto i
c4:
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	er = jo
	goto c5
an:
	m.StepsLeft = b - 1
	jq = Fn1677(m, c, b0)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		f = c
		g = es
		h = Z
		i = A
		j = B
		k = e
		l = cQ
		n = aC
		o = I
		p = d
		q = ar
		r = ai
		s = aD
		t = as
		u = aj
		v = ak
		w = al
		x = am
		z = b0
		y = 5
		goto a
	}
	bf = jq
	goto ao
ap:
	jt = base.B2i32(bf == 0)
	if bf == 0 {
		fc = c
		hJ = jt
		fd = Z
		fe = A
		ff = B
		db = e
		fg = cQ
		hK = bf
		fh = C
		fi = I
		fj = d
		fk = ar
		fl = ai
		fm = aD
		fn = as
		fo = aj
		fp = ak
		fq = al
		fr = am
		fK = b0
		goto b3
	}
	dt = base.B2i32(aD == 0)
	goto aq
ar:
	if dt != 0 {
		ge = dt
		ev = cQ
		ew = ar
		goto ay
	}
	f7 = 0
	f8 = bf
	goto as
au:
	m.StepsLeft = b - 1
	jw = Fn1726(m, e, cR)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		f = c
		g = cR
		h = Z
		i = A
		j = B
		k = e
		l = cS
		n = bf
		o = I
		p = d
		q = et
		r = ai
		s = aD
		t = as
		u = aj
		v = ak
		w = al
		x = am
		z = b0
		y = 6
		goto a
	}
	eu = jw
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(cS))) = eu
	f9 = cS + 4
	du = cR + 1
	ga = base.B2i32(aD != du)
	if aD != du {
		cR = du
		cS = f9
		et = ga
		goto at
	}
	gb = du
	gc = f9
	gd = ga
	goto ax
az:
	gf = base.B2i32(I != 100)
	if I != 100 {
		g8 = gf
		aE = Z
		eP = e
		eQ = ev
		aF = bf
		ck = I
		bh = ew
		bi = ai
		aG = aD
		aH = as
		bj = aj
		bk = ak
		bl = al
		bm = am
		bG = b0
		goto bd
	}
	gg = gf
	goto aA
aC:
	dv = base.B2i32(0 < J)
	aa = an + J<<2
	goto aD
aE:
	gi = 0
	if dv == gi {
		gW = dv
		gX = Z
		gY = ex
		gZ = I
		g0 = ey
		g1 = ai
		g2 = aj
		g3 = ak
		g4 = al
		g5 = am
		ip = fI
		eO = gi
		goto ba
	}
	gj = 0
	gk = gj
	gl = aa
	gm = gj
	goto aF
aH:
	m.StepsLeft = b - 1
	jD = Fn1727(m, e, at)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		f = c
		g = at
		h = ay
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = bg
		p = d
		q = ez
		r = eA
		s = J
		t = aa
		u = ac
		v = cg
		w = ch
		x = ci
		z = b1
		y = 7
		goto a
	}
	cj = jD
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(ab))) = cj
	cT = base.B2i32(e == 0)
	goto aK
aL:
	if cT != 0 {
		cY = at
		cZ = ay
		c0 = bg
		dG = cT
		c1 = cj
		c2 = cg
		c3 = ch
		c4 = ci
		dh = b1
		goto h
	}
	if cj != 0 {
		cY = at
		cZ = ay
		c0 = bg
		dG = cT
		c1 = cj
		c2 = cg
		c3 = ch
		c4 = ci
		dh = b1
		goto h
	}
	gn = *(*int32)(unsafe.Add(a, uint32(e)+120))
	dw = base.B2i32(gn == 0)
	eB = gn
	goto aM
aN:
	if dw != 0 {
		gr = dw
		goto r
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	gq = base.B2i32(uint32(gp) <= uint32(at))
	if uint32(gp) <= uint32(at) {
		gr = gq
		goto r
	}
	gu = gq
	eD = eB + ac
	goto aT
r:
	gs = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(gs)+64)) = 25
	eC = gr
	dx = gs
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1725(m, dx, 25)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		f = c
		g = at
		h = ay
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = bg
		p = d
		q = eC
		r = dx
		s = J
		t = aa
		u = ac
		v = cg
		w = ch
		x = ci
		z = b1
		y = 8
		goto a
	}
	goto aQ
aR:
	gt = dx
	goto aS
aU:
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(eD)+16)))
	jM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	jN = *(*int32)(unsafe.Add(a, uint32(e)))
	gw = gv
	ao = jN
	ap = jM
	au = gv & 63
	goto aV
aW:
	dy = 0
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+83)))
	gy = base.B2i32(gx == dy)
	if gx == dy {
		gI = gy
		az = dy
		goto a0
	}
	eE = gy
	eF = dy
	goto aX
aY:
	eG = 0
	jQ = m.G1
	if jQ == 2 {
		goto c6
	}
	ad = ao
	dz = ap
c7:
	jX = m.G1
	if jX == 2 {
		goto c8
	}
	gA = eG
c9:
	j4 = m.G1
	if j4 == 0 {
		goto da
	}
	dA = eG
	gB = eG
db:
	j6 = m.G1
	if j6 == 0 {
		goto dc
	}
	eJ = dz
dd:
	ka = m.G1
	gE = 0
	if base.B2i32(ka == gE)|base.B2i32(gA == gE) != 0 {
		goto de
	}
df:
	kc = m.G1
	if kc == 0 {
		goto dg
	}
	gF = eJ
dh:
	kd = m.G1
	if kd == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ko = m.G1
	if ko == 1 {
		f = c
		g = at
		h = ay
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = bg
		p = d
		q = eE
		r = ao
		s = J
		t = aa
		u = ac
		v = eF
		w = ap
		x = au
		z = b1
		y = 9
		goto a
	}
	gH = eK
	goto aZ
c6:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 8
	jU = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(gz)))
	jW = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	ad = jV
	dz = jW
	goto c7
dj:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = 0
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = ad
	*(*int32)(unsafe.Add(a, uint32(gG)+4)) = eJ
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 8
	eK = 0
	goto k
c8:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	gA = j3
	goto c9
da:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+83)))
	dA = j5
	gB = base.B2i32(dz == 3082)
	goto db
dc:
	if gB|dA&255 == 0 {
		gF = dz
		goto dh
	}
	j7 = base.B2i32(dA&255 == 0)
	if dA&255 == 0 {
		eI = j7
		goto s
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ad)+220))
	if gC != 0 {
		eI = gC
		goto s
	}
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+320)) = dB
	*(*uint8)(unsafe.Add(a, uint32(ad)+83)) = uint8(dB)
	j8 = *(*int32)(unsafe.Add(a, uint32(ad)+328))
	gD = j8 - 1
	*(*int32)(unsafe.Add(a, uint32(ad)+328)) = gD
	if gD == dB {
		goto dk
	}
	eH = dB
dl:
	*(*uint16)(unsafe.Add(a, uint32(ad)+332)) = uint16(eH)
	eI = eH
s:
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = 7
	eJ = eI
	goto dd
dk:
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+334)))
	eH = j9
	goto dl
de:
	m.StepsLeft = b - 1
	Fn1725(m, ad, 7)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		goto dj
	}
	goto df
dg:
	eK = 7
	goto k
di:
	ke = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	eK = gF & ke
	goto k
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = az
	b2 = int64(1) << (uint(base.I64_extend_i32_u(au)) % 64) & -6148914691236517206
	cU = base.B2i32(b2 != 0)
	if b2 != 0 {
		cY = at
		cZ = ay
		c0 = bg
		dG = cU
		c1 = ao
		c2 = az
		c3 = ap
		c4 = au
		dh = b2
		goto h
	}
	dC = 100
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if gJ != 0 {
		aK = c
		cp = gJ
		aL = ay
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = dC
		aR = d
		aS = cU
		aT = ao
		aU = J
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		bc = b2
		goto d
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if gK != 0 {
		aK = c
		cp = gK
		aL = ay
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = dC
		aR = d
		aS = cU
		aT = ao
		aU = J
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		bc = b2
		goto d
	}
	kq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(kq)
	kr = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < kr {
		goto dm
	}
dn:
	eL = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(eL)
	ks = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = ks + 1
	dD = *(*int32)(unsafe.Add(a, uint32(c)+288))
	gL = base.B2i32(dD == eL)
	if dD == eL {
		aK = c
		cp = dD
		aL = gL
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = dC
		aR = d
		aS = cU
		aT = ao
		aU = J
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		bc = b2
		goto d
	}
	dE = dD
	eM = gL
	cV = dC
	cW = cU
	dg = b2
	goto a2
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto dn
a3:
	m.StepsLeft = b - 1
	Fn1718(m, dE, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		f = c
		g = dE
		h = eM
		i = A
		j = B
		k = e
		l = ab
		n = an
		o = cV
		p = d
		q = cW
		r = ao
		s = J
		t = aa
		u = ac
		v = az
		w = ap
		x = au
		z = dg
		y = 10
		goto a
	}
	goto a4
a5:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(gM)+12)) = 7
	dF = *(*int32)(unsafe.Add(a, uint32(gM)+164))
	kw = base.B2i32(dF == 0)
	if dF == 0 {
		aK = c
		cp = dF
		aL = kw
		aM = A
		aN = B
		aq = e
		aO = ab
		aw = an
		aP = C
		aQ = cV
		aR = d
		aS = cW
		aT = ao
		aU = J
		aV = aa
		aW = ac
		aX = az
		aY = ap
		aZ = au
		bc = dg
		goto d
	}
	cX = dF
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = 7
	kx = *(*int32)(unsafe.Add(a, uint32(cX)+40))
	gN = kx + 1
	*(*int32)(unsafe.Add(a, uint32(cX)+40)) = gN
	eN = *(*int32)(unsafe.Add(a, uint32(cX)+164))
	if eN != 0 {
		cX = eN
		goto do
	}
	aK = c
	cp = eN
	aL = gN
	aM = A
	aN = B
	aq = e
	aO = ab
	aw = an
	aP = C
	aQ = cV
	aR = d
	aS = cW
	aT = ao
	aU = J
	aV = aa
	aW = ac
	aX = az
	aY = ap
	aZ = au
	bc = dg
	goto d
a6:
	gO = ab + 4
	gP = ac + 40
	dH = cY + 1
	gQ = base.B2i32(J != dH)
	if J != dH {
		at = dH
		ay = cZ
		ab = gO
		bg = c0
		ez = gQ
		eA = c1
		ac = gP
		cg = c2
		ch = c3
		ci = c4
		b1 = dh
		goto aG
	}
	gR = dH
	gS = gO
	gT = gQ
	gU = gP
	goto a7
a8:
	gV = e
	goto a9
bb:
	g6 = aa + eO<<2
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = g6
	goto bc
be:
	dI = g8
	goto bf
bg:
	m.StepsLeft = b - 1
	kD = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, aG, aH, aF)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		f = c
		g = dI
		h = aE
		i = A
		j = B
		k = eP
		l = eQ
		n = aF
		o = ck
		p = d
		q = bh
		r = bi
		s = aG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		z = bG
		y = 11
		goto a
	}
	dJ = kD
	goto bh
bi:
	eR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g9 = base.B2i32(dJ == 0)
	if dJ == 0 {
		dL = dI
		dM = aE
		dN = eR
		eS = g9
		dO = aF
		cm = ck
		dP = bh
		dQ = bi
		dR = aG
		dS = aH
		dT = bj
		dU = bk
		dV = bl
		dW = bm
		ef = bG
		goto n
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+151)))
	c5 = base.B2i32(kG == 0)
	bn = eR
	cl = g9
	goto bj
bk:
	ha = kH
	goto bl
bm:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(C == 12) != 0 {
		goto dp
	}
	hb = c5
dq:
	c6 = hb
	goto bn
dp:
	m.StepsLeft = b - 1
	kJ = Fn1716(m, bn)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		f = c
		g = c5
		h = aE
		i = A
		j = B
		k = bn
		l = cl
		n = aF
		o = ck
		p = d
		q = bh
		r = bi
		s = aG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		z = bG
		y = 12
		goto a
	}
	hb = kJ
	goto dq
bo:
	m.StepsLeft = b - 1
	Fn1654(m, bn)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		f = c
		g = c6
		h = aE
		i = A
		j = B
		k = bn
		l = cl
		n = aF
		o = ck
		p = d
		q = bh
		r = bi
		s = aG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		z = bG
		y = 13
		goto a
	}
	goto bp
bq:
	hc = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hc
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	dK = hc
	goto br
bs:
	m.StepsLeft = b - 1
	Fn1725(m, c, 4)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		f = c
		g = c6
		h = aE
		i = A
		j = B
		k = bn
		l = cl
		n = aF
		o = dK
		p = d
		q = bh
		r = bi
		s = aG
		t = aH
		u = bj
		v = bk
		w = bl
		x = bm
		z = bG
		y = 14
		goto a
	}
	goto bt
bv:
	hd = base.B2i32(cm == 100)
	if cm == 100 {
		aB = dL
		Z = dM
		e = dN
		ep = hd
		aC = dO
		eq = cm
		ar = dP
		ai = dQ
		be = dR
		as = dS
		aj = dT
		ak = dU
		al = dV
		am = dW
		bF = ef
		goto ae
	}
	he = hd
	goto bw
bx:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+151)))
	c8 = kT
	goto by
bz:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(C == 15) != 0 {
		goto dr
	}
	hf = c7
ds:
	av = hf
	goto bA
dr:
	m.StepsLeft = b - 1
	kW = Fn1716(m, aI)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		f = c
		g = c8
		h = N
		i = A
		j = B
		k = aI
		l = ae
		n = D
		o = c7
		p = d
		q = O
		r = P
		s = Q
		t = R
		u = S
		v = T
		w = U
		x = V
		z = Y
		y = 15
		goto a
	}
	hf = kW
	goto ds
bB:
	m.StepsLeft = b - 1
	Fn1654(m, aI)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		f = c
		g = c8
		h = N
		i = A
		j = B
		k = aI
		l = ae
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		t = R
		u = S
		v = T
		w = U
		x = V
		z = Y
		y = 16
		goto a
	}
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hg = k1 - 1
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = 1
	cn = hg + hh
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(k2)+uint32(_consts[5]))))
	if k3&hh != 0 {
		hg = cn
		goto dt
	}
	k4 = base.B2i32(D == 0)
	if D == 0 {
		co = k4
		bM = N
		bN = cn
		bO = ae
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		b3 = Y
		goto c
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(k5) <= uint32(D) {
		goto du
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(k6) <= uint32(D) {
		goto dv
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(D) < uint32(k7)) {
		hj = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(D))) = hj
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = D
		co = hj
		bM = N
		bN = cn
		bO = ae
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		b3 = Y
		goto c
	}
du:
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	c9 = base.B2i32(k8 == 0)
	bL = cn
	goto bE
dv:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(D))) = hi
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = D
	co = hi
	bM = N
	bN = cn
	bO = ae
	bP = D
	aJ = av
	bQ = O
	bR = P
	bS = Q
	bT = R
	bU = S
	bV = T
	bW = U
	bX = V
	b3 = Y
	goto c
bF:
	hk = k9
	goto bG
bH:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(C == 17) != 0 {
		goto dw
	}
dx:
	lc = m.G1
	if lc == 0 {
		co = c9
		bM = N
		bN = bL
		bO = ae
		bP = D
		aJ = av
		bQ = O
		bR = P
		bS = Q
		bT = R
		bU = S
		bV = T
		bW = U
		bX = V
		b3 = Y
		goto c
	}
	goto bI
dw:
	m.StepsLeft = b - 1
	Fn1656(m, c, D)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		f = c
		g = c9
		h = N
		i = A
		j = B
		k = bL
		l = ae
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		t = R
		u = S
		v = T
		w = U
		x = V
		z = Y
		y = 17
		goto a
	}
	goto dx
bJ:
	le = *(*int32)(unsafe.Add(a, _consts[0]))
	dY = base.B2i32(le == 0)
	goto bK
bL:
	if dY != 0 {
		hp = dY
		d0 = ae
		goto bR
	}
	lg = *(*int32)(unsafe.Add(a, _consts[1]))
	dZ = lg
	goto bM
bN:
	m.StepsLeft = b - 1
	li = m.T0[dZ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		f = c
		g = dZ
		h = N
		i = A
		j = B
		k = bL
		l = ae
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		t = R
		u = S
		v = T
		w = U
		x = V
		z = Y
		y = 18
		goto a
	}
	eT = li
	goto bO
bP:
	ll = 18697960
	hl = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = hl - eT
	lm = 18697996
	ln = *(*int32)(unsafe.Add(a, _consts[3]))
	hm = ln - 1
	*(*int32)(unsafe.Add(a, _consts[3])) = hm
	hn = hm
	ho = hl
	goto bQ
bS:
	lp = *(*int32)(unsafe.Add(a, _consts[4]))
	da = lp
	goto bT
bU:
	m.StepsLeft = b - 1
	m.T0[da].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		f = c
		g = da
		h = N
		i = A
		j = B
		k = bL
		l = d0
		n = D
		o = av
		p = d
		q = O
		r = P
		s = Q
		t = R
		u = S
		v = T
		w = U
		x = V
		z = Y
		y = 19
		goto a
	}
	goto bV
bX:
	lu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hE = lu
	hF = 0
	goto bY
bZ:
	hG = base.B2i32(aJ == 0)
	if aJ == 0 {
		fX = hG
		b5 = bM
		bK = bN
		em = bO
		b6 = bP
		en = aJ
		b7 = bQ
		b8 = bR
		b9 = bS
		ca = bT
		cb = bU
		cc = bV
		cd = bW
		ce = bX
		cv = b3
		goto V
	}
	hH = hG
	goto b0
b1:
	lx = *(*int32)(unsafe.Add(a, uint32(d1)+24))
	hI = lx
	goto b2
b4:
	d2 = 0
	hL = base.B2i32(db == d2)
	if db == d2 {
		W = fc
		bY = hL
		bE = fd
		a0 = fe
		K = ff
		bZ = db
		a1 = fg
		a2 = d2
		a3 = fh
		ax = fi
		X = fj
		a4 = fk
		a5 = fl
		aA = fm
		a6 = fn
		a7 = fo
		a8 = fp
		a9 = fq
		ba = fr
		bd = fK
		goto e
	}
	hM = hL
	hN = d2
	goto b5
b6:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+151)))
	dc = base.B2i32(lA == 0)
	goto b7
b8:
	hO = lB
	goto b9
ca:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(aP == 20) != 0 {
		goto dy
	}
	hP = dc
dz:
	fs = hP
	goto cb
dy:
	m.StepsLeft = b - 1
	lD = Fn1716(m, aq)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		f = aK
		g = dc
		h = aL
		i = aM
		j = aN
		k = aq
		l = aO
		n = aw
		o = aQ
		p = aR
		q = aS
		r = aT
		s = aU
		t = aV
		u = aW
		v = aX
		w = aY
		x = aZ
		z = bc
		y = 20
		goto a
	}
	hP = lD
	goto dz
cc:
	m.StepsLeft = b - 1
	Fn1654(m, aq)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		f = aK
		g = fs
		h = aL
		i = aM
		j = aN
		k = aq
		l = aO
		n = aw
		o = aQ
		p = aR
		q = aS
		r = aT
		s = aU
		t = aV
		u = aW
		v = aX
		w = aY
		x = aZ
		z = bc
		y = 21
		goto a
	}
	goto cd
ce:
	hQ = base.B2i32(aw == 0)
	if aw == 0 {
		W = aK
		bY = hQ
		bE = aL
		a0 = aM
		K = aN
		bZ = aq
		a1 = aO
		a2 = aw
		a3 = aP
		ax = aQ
		X = aR
		a4 = aS
		a5 = aT
		aA = aU
		a6 = aV
		a7 = aW
		a8 = aX
		a9 = aY
		ba = aZ
		bd = bc
		goto e
	}
	hR = hQ
	goto cf
cg:
	lJ = *(*int32)(unsafe.Add(a, uint32(H)+380))
	if uint32(lJ) <= uint32(G) {
		goto dA
	}
	lK = *(*int32)(unsafe.Add(a, uint32(H)+372))
	if uint32(lK) <= uint32(G) {
		goto dB
	}
	lL = *(*int32)(unsafe.Add(a, uint32(H)+376))
	if !(uint32(G) < uint32(lL)) {
		hU = *(*int32)(unsafe.Add(a, uint32(H)+360))
		*(*int32)(unsafe.Add(a, uint32(G))) = hU
		*(*int32)(unsafe.Add(a, uint32(H)+360)) = G
		W = H
		bY = hU
		bE = bo
		a0 = bp
		K = bq
		bZ = br
		a1 = bs
		a2 = G
		a3 = bt
		ax = bu
		X = bv
		a4 = bw
		a5 = bx
		aA = by
		a6 = bz
		a7 = bA
		a8 = bB
		a9 = bC
		ba = bD
		bd = bH
		goto e
	}
dA:
	lM = *(*int32)(unsafe.Add(a, uint32(H)+552))
	dd = base.B2i32(lM == 0)
	goto ch
dB:
	hT = *(*int32)(unsafe.Add(a, uint32(H)+368))
	*(*int32)(unsafe.Add(a, uint32(G))) = hT
	*(*int32)(unsafe.Add(a, uint32(H)+368)) = G
	W = H
	bY = hT
	bE = bo
	a0 = bp
	K = bq
	bZ = br
	a1 = bs
	a2 = G
	a3 = bt
	ax = bu
	X = bv
	a4 = bw
	a5 = bx
	aA = by
	a6 = bz
	a7 = bA
	a8 = bB
	a9 = bC
	ba = bD
	bd = bH
	goto e
ci:
	hV = lN
	goto cj
ck:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(bt == 22) != 0 {
		goto dC
	}
dD:
	lQ = m.G1
	if lQ == 0 {
		W = H
		bY = dd
		bE = bo
		a0 = bp
		K = bq
		bZ = br
		a1 = bs
		a2 = G
		a3 = bt
		ax = bu
		X = bv
		a4 = bw
		a5 = bx
		aA = by
		a6 = bz
		a7 = bA
		a8 = bB
		a9 = bC
		ba = bD
		bd = bH
		goto e
	}
	goto cl
dC:
	m.StepsLeft = b - 1
	Fn1656(m, H, G)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		f = H
		g = dd
		h = bo
		i = bp
		j = bq
		k = br
		l = bs
		n = G
		o = bu
		p = bv
		q = bw
		r = bx
		s = by
		t = bz
		u = bA
		v = bB
		w = bC
		x = bD
		z = bH
		y = 22
		goto a
	}
	goto dD
cm:
	lS = *(*int32)(unsafe.Add(a, _consts[0]))
	d3 = base.B2i32(lS == 0)
	goto cn
co:
	if d3 != 0 {
		hY = d3
		fu = br
		goto cu
	}
	lU = *(*int32)(unsafe.Add(a, _consts[1]))
	d4 = lU
	goto cp
cq:
	m.StepsLeft = b - 1
	lW = m.T0[d4].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		f = H
		g = d4
		h = bo
		i = bp
		j = bq
		k = br
		l = bs
		n = G
		o = bu
		p = bv
		q = bw
		r = bx
		s = by
		t = bz
		u = bA
		v = bB
		w = bC
		x = bD
		z = bH
		y = 23
		goto a
	}
	ft = lW
	goto cr
cs:
	lZ = 18697960
	l5 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = l5 - ft
	l6 = 18697996
	l7 = *(*int32)(unsafe.Add(a, _consts[3]))
	hW = l7 - 1
	*(*int32)(unsafe.Add(a, _consts[3])) = hW
	hX = hW
	goto ct
cv:
	l9 = *(*int32)(unsafe.Add(a, _consts[4]))
	d5 = l9
	goto cw
cx:
	m.StepsLeft = b - 1
	m.T0[d5].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		f = H
		g = d5
		h = bo
		i = bp
		j = bq
		k = fu
		l = bs
		n = G
		o = bu
		p = bv
		q = bw
		r = bx
		s = by
		t = bz
		u = bA
		v = bB
		w = bC
		x = bD
		z = bH
		y = 24
		goto a
	}
	goto cy
cz:
	if ax != 0 {
		h1 = bY
		goto t
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+83)))
	if hZ != 0 {
		h1 = hZ
		goto t
	}
	h0 = 0
	if K != 0 {
		io = h0
		goto cU
	}
	ct = h0
	cu = X
	goto b
t:
	fv = h1
	goto cA
cB:
	fw = 0
	me = m.G1
	if me == 2 {
		goto dE
	}
	af = W
	d6 = ax
dF:
	ml = m.G1
	if ml == 2 {
		goto dG
	}
	h3 = fw
dH:
	ms = m.G1
	if ms == 0 {
		goto dI
	}
	d7 = fw
	h4 = fw
dJ:
	mu = m.G1
	if mu == 0 {
		goto dK
	}
	fz = d6
dL:
	my = m.G1
	h7 = 0
	if base.B2i32(my == h7)|base.B2i32(h3 == h7) != 0 {
		goto dM
	}
dN:
	mA = m.G1
	if mA == 0 {
		goto dO
	}
	h8 = fz
dP:
	mB = m.G1
	if mB == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	mM = m.G1
	if mM == 1 {
		f = W
		g = fv
		h = bE
		i = a0
		j = K
		k = bZ
		l = a1
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = aA
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		z = bd
		y = 25
		goto a
	}
	bb = fA
	goto cC
dE:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 8
	mi = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(mi)))
	mj = *(*int32)(unsafe.Add(a, uint32(h2)))
	mk = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	af = mj
	d6 = mk
	goto dF
dR:
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = 0
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 4
	mI = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = af
	*(*int32)(unsafe.Add(a, uint32(h9)+4)) = fz
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 8
	fA = 0
	goto l
dG:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 4
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	h3 = mr
	goto dH
dI:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(af)+83)))
	d7 = mt
	h4 = base.B2i32(d6 == 3082)
	goto dJ
dK:
	if h4|d7&255 == 0 {
		h8 = d6
		goto dP
	}
	mv = base.B2i32(d7&255 == 0)
	if d7&255 == 0 {
		fy = mv
		goto u
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(af)+220))
	if h5 != 0 {
		fy = h5
		goto u
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(af)+320)) = d8
	*(*uint8)(unsafe.Add(a, uint32(af)+83)) = uint8(d8)
	mw = *(*int32)(unsafe.Add(a, uint32(af)+328))
	h6 = mw - 1
	*(*int32)(unsafe.Add(a, uint32(af)+328)) = h6
	if h6 == d8 {
		goto dS
	}
	fx = d8
dT:
	*(*uint16)(unsafe.Add(a, uint32(af)+332)) = uint16(fx)
	fy = fx
u:
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = 7
	fz = fy
	goto dL
dS:
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(af)+334)))
	fx = mx
	goto dT
dM:
	m.StepsLeft = b - 1
	Fn1725(m, af, 7)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		goto dR
	}
	goto dN
dO:
	fA = 7
	goto l
dQ:
	mC = *(*int32)(unsafe.Add(a, uint32(af)+72))
	fA = h8 & mC
	goto l
cD:
	fB = fv
	goto cE
cF:
	if fB != 0 {
		ee = bb
		goto q
	}
	mP = base.B2i32(bb == 0)
	if bb == 0 {
		ee = bb
		goto q
	}
	fC = mP
	goto cG
cH:
	m.StepsLeft = b - 1
	mR = Fn1728(m, W)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		f = W
		g = fC
		h = bE
		i = a0
		j = K
		k = bb
		l = a1
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = aA
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		z = bd
		y = 26
		goto a
	}
	ag = mR
	goto cI
cJ:
	d9 = bE
	goto cK
cL:
	if d9 != 0 {
		fG = a1
		fH = aA
		fL = bd
		goto p
	}
	if ag&3 == 0 {
		cq = ag
		goto f
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if mV == 0 {
		goto dU
	}
	ea = ag + 1
	if ea&3 == 0 {
		cq = ea
		goto f
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if mW == 0 {
		de = ea
		goto g
	}
	eb = ag + 2
	if eb&3 == 0 {
		cq = eb
		goto f
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if mX == 0 {
		de = eb
		goto g
	}
	ia = 3
	ec = ag + ia
	if ec&ia == 0 {
		cq = ec
		goto f
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if mY == 0 {
		de = ec
		goto g
	}
	fD = ag + 4
	if fD&3 != 0 {
		de = fD
		goto g
	}
	cq = fD
f:
	ib = cq - 5
	ic = cq - 4
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = 4
	ie = ib + id
	fE = ic + id
	ig = *(*int32)(unsafe.Add(a, uint32(fE)))
	ih = -2139062144
	if (16843008-ig|ig)&ih == ih {
		ib = ie
		ic = fE
		goto dV
	}
	ii = ie
	fF = fE
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = 1
	ik = ii + ij
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if mZ != 0 {
		ii = ik
		fF = fF + ij
		goto dW
	}
	de = ik
g:
	il = de - ag
dX:
	im = il + 1
	cr = im
	di = base.I64_extend_i32_u(im)
	goto cM
dU:
	il = 0
	goto dX
cN:
	m.StepsLeft = b - 1
	m1 = Fn1662(m, di)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		f = W
		g = ag
		h = d9
		i = a0
		j = K
		k = bb
		l = cr
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = aA
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		z = di
		y = 27
		goto a
	}
	cs = m1
	goto cO
cP:
	if cs == 0 {
		fG = cr
		fH = cs
		fL = di
		goto p
	}
	if cr != 0 {
		goto dY
	}
dZ:
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	ct = bb
	cu = X
	goto b
dY:
	base.MemoryCopy(m, cs, ag, cr)
	goto dZ
cQ:
	in = 7
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = in
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	ed = in
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn1725(m, W, 7)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		f = W
		g = ag
		h = d9
		i = a0
		j = K
		k = ed
		l = fG
		n = a2
		o = ax
		p = X
		q = a4
		r = a5
		s = fH
		t = a6
		u = a7
		v = a8
		w = a9
		x = ba
		z = fL
		y = 28
		goto a
	}
	goto cT
cV:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto cW
cX:
	m.G0 = cu + 32
	m.StepsLeft = b
	return ct
}
func Fn1749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, fR, fS, fT, fU, fV, ai, fW, fX, fY, fZ, f0, f1, c, aL, ao int32
	var da, db, dc, f2, f3, f4, f5, f6, f7, f8, i, f9, ga, dd, gb, aM int32
	var e, gc, de, aN, ap, gd, aO, ge, df, gf, gg, bL, gh, dg, dh, bM int32
	var gi, gj, aP, gk, gl, bN, gm, gn, gp, aQ, bO, gq, gr, aR, di, dj int32
	var dk, bP, bQ, bR, dl, gs, aS, K, gt, dm, gu, f, bS, bT, bU, aT int32
	var dn, do, bV, bW, bX, dp, L, bY, dq, bZ, dr, b0, gv, b1, b2, B int32
	var b3, gw, ds, dt, du, dv, dw, dx, gx, N, b4, dy, b5, dz, b6, gy int32
	var b7, b8, C, b9, gz, dA, dB, dC, dD, gA, gB, dE, dF, aU, ca, cb int32
	var O, cc, dG, cd, dH, ce, gC, cf, cg, D, ch, gD, dI, dJ, dK, dL int32
	var gE, aV, dM, ci, aq, gF, gG, aW, aX, gH, cj, gI, gJ, dN, gK, dO int32
	var dP, dQ, ck, aY, gL, gM, aZ, gN, dR, gO, gP, P, gQ, dS, x, a0 int32
	var gR, gS, dT, dU, ar, dV, gT, dW, cl, gU, gV, cm, a1, a2, gW, gX int32
	var a3, gY, gZ, g0, u, y, cn, Q, g1, g2, g3, g4, g5, g6, as, g7 int32
	var g8, g9, ha, hb, dX, dY, R, a4, dZ, hc, hd, he, hf, hg, hh, hi int32
	var aj, hj, hk, d0, hl, a5, co, ak, hm, hn, ho, a6, a7, hp, d1, d2 int32
	var d3, hq, hr, a8, hs, ht, h, hu, hv, hw, a9, j, hx, d4, d5, hy int32
	var d6, d7, cp, hz, hA, d8, hB, cq, hC, cr, hD, d9, hE, hF, at, hG int32
	var ea, hH, hI, hJ, cs, hK, ct, hL, hM, hN, eb, S, hO, cu, cv, T int32
	var hP, hQ, ec, ba, ed, ee, ef, eg, hR, eh, hS, ei, ej, ek, el, em int32
	var en, hT, hU, eo, bb, bc, cw, hV, bd, U, ep, hW, hX, be, hY, hZ int32
	var h0, h1, au, h2, av, aw, ax, ay, h3, h4, h5, h6, h7, h8, az, h9 int32
	var ia, ib, eq, ic, aA, id, er, ie, bf, ig, ih, ii, ij, ik, v, il int32
	var im, in, io, ip, iq, ir, is, es, et, d, E, eu, ev, ew, ex, it int32
	var iu, iv, iw, ix, iy, iz, F, iA, iB, ey, ez, al, cx, t, iC, iD int32
	var iE, eA, eB, iF, eC, eD, eE, eF, cy, eG, eH, eI, eJ, eK, eL, iG int32
	var eM, eN, eO, iH, bg, k, bh, G, cz, iI, eP, iJ, iK, bi, iL, eQ int32
	var iM, iN, bj, bk, iO, iP, eR, iQ, bl, iR, eS, eT, eU, iS, iT, bm int32
	var bn, bo, iU, iV, iW, bp, iX, eV, eW, eX, iY, iZ, bq, br, aB, i0 int32
	var i1, i2, aC, i3, eY, i4, i5, bs, aD, i6, i7, i8, aE, i9, eZ, ja int32
	var jb, bt, bu, bv, jc, jd, je, bw, jf, e0, e1, jg, jh, cA, cB, cC int32
	var ji, jj, jk, e2, l, jl, V, W, X, Y, Z, aa, ab, jm, jn, jo int32
	var jp, jq, jr, w, js, jt, ju, e3, jv, aF, jw, e4, jx, jy, jz, bx int32
	var jA, jB, jC, g, cD, cE, cF, by, e5, e6, cG, cH, cI, e7, ac, cJ int32
	var e8, cK, e9, cL, jD, cM, cN, H, cO, jE, fa, fb, fc, fd, fe, ff int32
	var jF, ad, cP, fg, cQ, fh, cR, jG, cS, cT, I, cU, jH, fi, fj, fk int32
	var fl, jI, jJ, fm, fn, bz, cV, cW, ae, cX, fo, cY, fp, cZ, jK, c0 int32
	var c1, J, c2, jL, fq, fr, fs, ft, jM, bA, fu, bB, jN, jO, jP, bC int32
	var jQ, jR, bD, jS, jT, jU, fv, jV, aG, bE, jW, jX, bF, jY, jZ, j0 int32
	var bG, j1, fw, bH, j2, fx, j3, j4, j5, fy, aH, j6, fz, aI, j7, j8 int32
	var j9, c3, c4, ka, fA, z, A, kb, n, o, p, q, r, kc, kd, ke int32
	var kf, kg, kh, am, ki, kj, kk int32
	var fB, fC, fD, fE, fF, fG, kl, km, kn, fH, bI, c5, fI, fJ, ko, fK int64
	var fL, c6, fM, fN, aJ, bJ, aK, fO, af, c7, an, bK, kp, fP, c8, fQ int64
	var kq, c9, ag, ah int64
	s = 0
	fR = m.G1
	if fR == 2 {
		goto u
	}
	c = l0
	aL = l1
	ao = l2
	da = s
	db = s
	dc = s
v:
	f2 = m.G1
	if f2 == 2 {
		goto w
	}
	i = s
x:
	f9 = m.G1
	if f9 == 0 {
		goto y
	}
	aM = da
	e = dc
z:
	gc = m.G1
	if gc == 0 {
		goto A
	}
	aN = aM
	ap = db
B:
	gd = m.G1
	if gd == 0 {
		goto C
	}
	aO = aN
D:
	ge = m.G1
	df = 0
	if base.B2i32(ge == df)|base.B2i32(i == df) != 0 {
		goto E
	}
	bL = ap
F:
	gh = m.G1
	if bL != 0 {
		goto G
	}
	dg = 1
H:
	if dg == 0 {
		z = aO
		A = e
		goto c
	}
	dh = aO
	bM = bL
I:
	gi = m.G1
	if gi == 0 {
		goto J
	}
	aP = dh
K:
	gk = m.G1
	if gk == 0 {
		goto L
	}
	bN = aP
M:
	gm = m.G1
	if gm == 0 {
		goto N
	}
	aS = bN
	K = bM
O:
	gt = m.G1
	if gt == 0 {
		goto P
	}
	ci = aL
	aq = aS
Q:
	gF = m.G1
	if gF == 0 {
		goto R
	}
	aW = ci
	aX = ao
S:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(i == 1) != 0 {
		goto T
	}
	dN = aW
U:
	gK = m.G1
	if gK == 0 {
		goto V
	}
	dP = aq
W:
	dQ = dN
	ck = aX
	aY = dP
X:
	gL = m.G1
	if gL == 0 {
		goto Y
	}
	aZ = dQ
Z:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(i == 2) != 0 {
		goto aa
	}
	P = aY
ab:
	gQ = m.G1
	if gQ == 0 {
		goto ac
	}
	x = aZ
	a0 = ck
ad:
	gR = m.G1
	if gR == 0 {
		goto ae
	}
	cl = a0
af:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(i == 3) != 0 {
		goto ag
	}
ah:
	cm = x
	a1 = cl
	a2 = K
h:
	gW = m.G1
	if gW == 0 {
		goto ai
	}
	a3 = cm
aj:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(i == 4) != 0 {
		goto ak
	}
al:
	g0 = m.G1
	if g0 == 0 {
		aH = P
		goto i
	}
	u = a3
	y = a1
	cn = P
	Q = a2
am:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 5) != 0 {
		goto an
	}
	aA = cn
ao:
	id = m.G1
	if aA != 0 {
		goto ap
	}
	er = 1
aq:
	if er == 0 {
		z = aA
		A = e
		goto c
	}
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(i == 6) != 0 {
		goto ar
	}
	aF = aA
as:
	jw = m.G1
	if aF != 0 {
		goto at
	}
	e4 = 1
au:
	if e4 == 0 {
		z = aF
		A = e
		goto c
	}
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(i == 7) != 0 {
		goto av
	}
	bx = aF
aw:
	jA = m.G1
	if jA == 0 {
		goto ax
	}
	bB = bx
ay:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(i == 8) != 0 {
		goto az
	}
	bC = bB
aA:
	jQ = m.G1
	if jQ == 0 {
		goto aB
	}
	bD = bC
aC:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(i == 9) != 0 {
		goto aD
	}
aE:
	jU = m.G1
	if jU == 0 {
		goto aF
	}
	aG = bD
	bE = Q
aG:
	jW = m.G1
	if jW == 0 {
		goto aH
	}
	bF = aG
aI:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(i == 10) != 0 {
		goto aJ
	}
	bG = bF
aK:
	j1 = m.G1
	if bG != 0 {
		goto aL
	}
	fw = 1
aM:
	if fw == 0 {
		z = bG
		A = e
		goto c
	}
	bH = bG
aN:
	j2 = m.G1
	if y != 0 {
		goto aO
	}
	fx = 1
aP:
	if fx == 0 {
		aI = bH
		goto g
	}
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(i == 11) != 0 {
		goto aQ
	}
	fy = bH
aR:
	aH = fy
i:
	j6 = m.G1
	if aH != 0 {
		goto aS
	}
	fz = 1
aT:
	if fz == 0 {
		z = aH
		A = e
		goto c
	}
	aI = aH
g:
	j7 = m.G1
	if j7 == 0 {
		goto aU
	}
aV:
	c3 = aI
	c4 = e
j:
	ka = m.G1
	if ka != 0 {
		goto aW
	}
	fA = 0
aX:
	z = fA
	A = c4
c:
	kb = m.G1
	if kb == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 24
	fV = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(ai)))
	fX = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	f0 = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	c = fW
	aL = f1
	ao = fX
	da = fY
	db = fZ
	dc = f0
	goto v
a:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = r
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(am))) = c
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = e
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 24
	m.StepsLeft = b
	return 0
w:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	i = f8
	goto x
y:
	ga = m.G0
	dd = ga - 16
	m.G0 = dd
	gb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aM = gb
	e = dd
	goto z
A:
	if aM != 0 {
		z = aM
		A = e
		goto c
	}
	de = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = base.B2i32(de == 0)
	ap = de
	goto B
C:
	if aN != 0 {
		dh = aN
		bM = ap
		goto I
	}
	aO = 10
	goto D
E:
	m.StepsLeft = b - 1
	gf = m.T0[ap].(func(*base.Module, int32) int32)(m, 400)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		n = aL
		o = ao
		p = aO
		q = ap
		r = 0
		goto a
	}
	bL = gf
	goto F
G:
	dg = gh
	goto H
J:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	aP = base.B2i32(uint32(gj) < 3)
	goto K
L:
	if aP != 0 {
		c3 = aP
		c4 = e
		goto j
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	bN = base.B2i32(gl == 0)
	goto M
N:
	if bN != 0 {
		dl = bM
		goto k
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	if gp == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+228))
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	if bO < 0 {
		goto aZ
	}
	aR = bO
a0:
	di = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if di == 0 {
		goto a1
	}
	dj = di
	fE = 0
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = fE + 100
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+40))
	if dk != 0 {
		dj = dk
		fE = fF
		goto a2
	}
	fG = fF
a3:
	if aR == 0 {
		goto l
	}
	kl = base.I64_div_s(fG, base.I64_extend_i32_s(aR))
	if 24 < base.I32_wrap_i64(kl) {
		dl = aR
		goto k
	}
l:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if bP == 0 {
		aI = bP
		goto g
	}
	bQ = bP
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = 1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+48))
	if bR != 0 {
		bQ = bR
		goto a4
	}
	aI = bR
	goto g
k:
	gs = *(*int32)(unsafe.Add(a, uint32(c)+232))
	aS = base.B2i32(gs == 0)
	K = dl
	goto O
aZ:
	gq = *(*int32)(unsafe.Add(a, uint32(aQ)+36))
	gr = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	fB = base.I64_div_s(0-base.I64_extend_i32_s(bO)<<10, base.I64_extend_i32_s(gq+gr))
	fC = 1000000000
	if fB < fC {
		goto a5
	}
	fD = fC
a6:
	aR = base.I32_wrap_i64(fD)
	goto a0
a5:
	fD = fB
	goto a6
a1:
	fG = 0
	goto a3
P:
	if aS != 0 {
		u = aL
		y = ao
		cn = aS
		Q = K
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(c)+228))
	gu = m.G0
	f = gu - 176
	m.G0 = f
	bS = *(*int32)(unsafe.Add(a, uint32(dm)))
	if bS != 0 {
		goto a7
	}
	dE = 0
	base.MemoryFill(m, f, dE, int32(128))
	dF = dE
a8:
	aU = dF
	ca = 1
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f+ca<<2)))
	if cb == 0 {
		aV = aU
		goto m
	}
	if aU == 0 {
		goto ba
	}
	cc = aU
	cd = f + 128
	ce = cb
	O = cc
	dG = cd
	dH = ce
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(O)+24))
	cg = dG
	ch = dH
	cf = cg
	D = ch
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if uint32(gC) < uint32(gD) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = D
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dJ != 0 {
		cg = D
		ch = dJ
		cf = cg
		D = ch
		goto bc
	}
	dK = O
	dL = D
be:
	*(*int32)(unsafe.Add(a, uint32(dL)+16)) = dK
	gE = *(*int32)(unsafe.Add(a, uint32(f)+144))
	aV = gE
m:
	dM = ca + 1
	if dM != 32 {
		aU = aV
		ca = dM
		goto a9
	}
	m.G0 = f + 176
	ci = dm
	aq = aV
	goto Q
a7:
	bT = bS
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+40))
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = bU
	if bU != 0 {
		bT = bU
		goto bf
	}
	base.MemoryFill(m, f, int32(0), int32(128))
	aT = bS
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	do = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = do
	bV = aT
	bW = do
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = f + bW<<2
	dp = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dp == 0 {
		goto bi
	}
	bY = dp
	bZ = f + 128
	b0 = bV
	L = bY
	dq = bZ
	dr = b0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = *(*int32)(unsafe.Add(a, uint32(L)+24))
	b2 = dq
	b3 = dr
	b1 = b2
	B = b3
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if uint32(gv) < uint32(gw) {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = B
	dt = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if dt != 0 {
		b2 = B
		b3 = dt
		b1 = b2
		B = b3
		goto bk
	}
	du = L
	dv = B
bm:
	*(*int32)(unsafe.Add(a, uint32(dv)+16)) = du
	dw = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	dx = bW + 1
	if dx != 31 {
		bV = dw
		bW = dx
		goto bh
	}
	gx = *(*int32)(unsafe.Add(a, uint32(f)+124))
	b4 = gx
	b5 = f + 128
	b6 = dw
	N = b4
	dy = b5
	dz = b6
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = *(*int32)(unsafe.Add(a, uint32(N)+24))
	b8 = dy
	b9 = dz
	b7 = b8
	C = b9
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if uint32(gy) < uint32(gz) {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = C
	dB = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if dB != 0 {
		b8 = C
		b9 = dB
		b7 = b8
		C = b9
		goto bo
	}
	dC = N
	dD = C
bq:
	*(*int32)(unsafe.Add(a, uint32(dD)+16)) = dC
	gA = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = gA
br:
	if dn != 0 {
		aT = dn
		goto bg
	}
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	dF = gB
	goto a8
bi:
	*(*int32)(unsafe.Add(a, uint32(bX))) = bV
	goto br
bl:
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = L
	ds = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if ds != 0 {
		bY = ds
		bZ = L
		b0 = B
		L = bY
		dq = bZ
		dr = b0
		goto bj
	}
	du = B
	dv = L
	goto bm
bp:
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = N
	dA = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if dA != 0 {
		b4 = dA
		b5 = N
		b6 = C
		N = b4
		dy = b5
		dz = b6
		goto bn
	}
	dC = C
	dD = N
	goto bq
ba:
	aV = cb
	goto m
bd:
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = O
	dI = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if dI != 0 {
		cc = dI
		cd = O
		ce = D
		O = cc
		dG = cd
		dH = ce
		goto bb
	}
	dK = D
	dL = O
	goto be
R:
	if aq != 0 {
		dQ = ci
		ck = ao
		aY = aq
		goto X
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)+220))
	aW = e + 12
	aX = gG
	goto S
T:
	cj = 1
	m.StepsLeft = b - 1
	gI = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, cj, aW, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == cj {
		n = aW
		o = aX
		p = aq
		q = K
		r = cj
		goto a
	}
	dN = gI
	goto U
V:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dO)+16)) = 0
	dP = dO
	goto W
Y:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aZ = gM
	goto Z
aa:
	dR = 1
	m.StepsLeft = b - 1
	gO = Fn1758(m, c, aY, aZ, dR)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == dR {
		n = aZ
		o = ck
		p = aY
		q = K
		r = 2
		goto a
	}
	P = gO
	goto ab
ac:
	dS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = dS
	a0 = base.B2i32(dS == 0)
	goto ad
ae:
	if a0 != 0 {
		cm = x
		a1 = a0
		a2 = K
		goto h
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(x)+28)))
	dT = 0
	dU = base.B2i32(gS&32 == dT)
	if dU != dT {
		cl = dU
		goto af
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(ar)+144))
	*(*int32)(unsafe.Add(a, uint32(ar)+144)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dV
	gT = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	dW = gT - 1
	*(*int32)(unsafe.Add(a, uint32(ar)+128)) = dW
	cm = dW
	a1 = ar
	a2 = dV
	goto h
ag:
	m.StepsLeft = b - 1
	Fn1712(m, x)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		n = x
		o = cl
		p = P
		q = K
		r = 3
		goto a
	}
	goto ah
ai:
	if P != 0 {
		aH = P
		goto i
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)+228))
	a3 = gX
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1759(m, a3)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		n = a3
		o = a1
		p = P
		q = a2
		r = 4
		goto a
	}
	goto al
an:
	g2 = m.G1
	if g2 == 2 {
		goto bs
	}
	dX = 0
	dY = s
	R = c
	a4 = s
	dZ = s
bt:
	hc = m.G1
	if hc == 2 {
		goto bu
	}
	aj = s
bv:
	hj = m.G1
	if hj == 0 {
		goto bw
	}
	a5 = dX
	co = dY
	ak = dZ
bx:
	hm = m.G1
	if hm == 0 {
		goto by
	}
	a6 = a5
	a7 = co
bz:
	hp = m.G1
	d1 = 0
	if base.B2i32(hp == d1)|base.B2i32(aj == d1) != 0 {
		goto bA
	}
	a8 = a6
bB:
	hs = m.G1
	if hs == 0 {
		goto bC
	}
	h = a7
bD:
	hu = m.G1
	if hu == 0 {
		goto bE
	}
	a9 = a8
	j = a4
bF:
	hx = m.G1
	if hx == 0 {
		goto bG
	}
	cp = a9
bH:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(aj == 1) != 0 {
		goto bI
	}
	cq = cp
bJ:
	hC = m.G1
	if hC == 0 {
		S = cq
		goto n
	}
	cr = cq
o:
	hD = m.G1
	if hD == 0 {
		goto bK
	}
	at = cr
bL:
	hG = m.G1
	if at != 0 {
		goto bM
	}
	ea = 1
bN:
	if ea != 0 {
		goto bO
	}
	ct = at
bP:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(aj == 3) != 0 {
		goto bQ
	}
	eb = ct
bR:
	S = eb
n:
	hO = m.G1
	if hO == 0 {
		goto bS
	}
	cv = S
	T = h
p:
	hP = m.G1
	if hP == 0 {
		goto bT
	}
	ej = cv
	ek = j
bU:
	el = ej
	em = T
	en = ek
bV:
	hT = m.G1
	if hT == 0 {
		goto bW
	}
	eo = el
bX:
	bb = eo
	bc = em
	cw = en
q:
	hV = m.G1
	if hV|bc == 0 {
		au = bb
		goto f
	}
	bd = bb
	U = bc
	ep = cw
bY:
	hW = m.G1
	if hW == 0 {
		goto bZ
	}
b0:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(aj == 4) != 0 {
		goto b1
	}
b2:
	au = bd
f:
	h2 = m.G1
	if h2 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ic = m.G1
	if ic == 1 {
		n = u
		o = y
		p = cn
		q = Q
		r = 5
		goto a
	}
	aA = eq
	goto ao
bs:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 20
	g6 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(as)))
	g8 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(as)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dX = hb
	dY = g8
	R = g7
	a4 = g9
	dZ = ha
	goto bt
e:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = ay
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(az))) = R
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = ak
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 20
	eq = 0
	goto r
bu:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	aj = hi
	goto bv
bw:
	hk = m.G0
	d0 = hk - 16
	m.G0 = d0
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(R)+19)))
	a5 = 0
	co = hl
	ak = d0
	goto bx
by:
	if co != 0 {
		au = a5
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if hn == 0 {
		au = a5
		goto f
	}
	ho = *(*int32)(unsafe.Add(a, uint32(R)+220))
	a6 = ak + 12
	a7 = ho
	goto bz
bA:
	d2 = 1
	d3 = 0
	m.StepsLeft = b - 1
	hq = m.T0[a7].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, d2, a6, d3)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == d2 {
		av = a6
		aw = a7
		ax = a4
		ay = d3
		goto e
	}
	a8 = hq
	goto bB
bC:
	ht = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	h = ht
	goto bD
bE:
	if a8 != 0 {
		bb = a8
		bc = h
		cw = a4
		goto q
	}
	hv = *(*int32)(unsafe.Add(a, uint32(h)+20))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	a9 = base.B2i32(hw&4 == 0)
	j = hv
	goto bF
bG:
	if a9 != 0 {
		cr = a9
		goto o
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	hy = base.B2i32(uint32(d4) < uint32(d5))
	if uint32(d4) < uint32(d5) {
		cr = hy
		goto o
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+104))
	d7 = base.B2i32(d6 == 0)
	if d6 == 0 {
		cv = d7
		T = h
		goto p
	}
	cp = d7
	goto bH
bI:
	m.StepsLeft = b - 1
	hA = Fn1746(m, h)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	hB = m.G1
	if hB == d8 {
		av = cp
		aw = h
		ax = j
		ay = d8
		goto e
	}
	cq = hA
	goto bJ
bK:
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if d9 != 0 {
		bd = d9
		U = h
		ep = j
		goto bY
	}
	hE = *(*int32)(unsafe.Add(a, uint32(j)+156))
	hF = *(*int32)(unsafe.Add(a, uint32(j)+168))
	at = base.B2i32(uint32(hE) <= uint32(hF))
	goto bL
bM:
	ea = hG
	goto bN
bO:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(aj == 2) != 0 {
		goto b4
	}
	cs = at
b5:
	hK = m.G1
	if hK == 0 {
		S = cs
		goto n
	}
	ct = cs
	goto bP
b4:
	m.StepsLeft = b - 1
	hI = Fn1747(m, h)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		av = at
		aw = h
		ax = j
		ay = 2
		goto e
	}
	cs = hI
	goto b5
bQ:
	m.StepsLeft = b - 1
	hM = Fn1748(m, h)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		av = ct
		aw = h
		ax = j
		ay = 3
		goto e
	}
	eb = hM
	goto bR
bS:
	cu = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if S != 0 {
		bb = S
		bc = cu
		cw = j
		goto q
	}
	if cu != 0 {
		cv = S
		T = cu
		goto p
	}
	el = S
	em = 0
	en = j
	goto bV
bT:
	hQ = *(*int32)(unsafe.Add(a, uint32(T)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(hQ)+112))
	ba = 16711935
	ed = 8
	ee = 24
	ef = base.I32_rotr(ec&ba, ed) | base.I32_rotr(ec, ee)&ba + 1
	eg = base.I32_rotr(ef&ba, ed)
	hR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eh = eg | base.I32_rotr(ef, ee)&ba
	*(*int32)(unsafe.Add(a, uint32(hR)+24)) = eh
	hS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(hS)+92)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(ei)+96)) = -1734529536
	ej = ei
	ek = eg
	goto bU
bW:
	hU = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+19)) = uint8(hU)
	eo = 0
	goto bX
bZ:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(U)+28)))
	if hX&32 == 0 {
		goto b0
	}
	be = *(*int32)(unsafe.Add(a, uint32(U)+20))
	hY = *(*int32)(unsafe.Add(a, uint32(be)+144))
	*(*int32)(unsafe.Add(a, uint32(be)+144)) = U
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(be)+128))
	*(*int32)(unsafe.Add(a, uint32(be)+128)) = hZ - 1
	au = bd
	goto f
b1:
	m.StepsLeft = b - 1
	Fn1712(m, U)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		av = bd
		aw = U
		ax = ep
		ay = 4
		goto e
	}
	goto b2
b3:
	m.G0 = ak + 16
	eq = au
	goto r
ap:
	er = id
	goto aq
ar:
	bf = 0
	ig = m.G1
	if ig == 2 {
		goto b6
	}
	es = bf
	et = bf
	d = c
	E = u
	eu = bf
	ev = bf
	ew = s
	ex = s
	fH = 0
	bI = 0
b7:
	it = m.G1
	if it == 2 {
		goto b8
	}
	F = s
b9:
	iA = m.G1
	if iA == 0 {
		goto ca
	}
	al = es
	cx = et
	t = ev
cb:
	iC = m.G1
	if iC == 0 {
		goto cc
	}
	bg = al
	k = cx
	bh = eu
	G = ew
	cz = ex
	aJ = fH
	bJ = bI
cd:
	iI = m.G1
	eP = 0
	if base.B2i32(iI == eP)|base.B2i32(F == eP) != 0 {
		goto ce
	}
	bi = bg
cf:
	iL = m.G1
	if iL == 0 {
		goto cg
	}
	bj = bi
	bk = bh
	aK = aJ
ch:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(F == 1) != 0 {
		goto ci
	}
	bl = bj
cj:
	iR = m.G1
	if iR == 0 {
		goto ck
	}
	bm = bl
	bn = E
	bo = bk
	af = aK
	c7 = bJ
cl:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(F == 2) != 0 {
		goto cm
	}
	bp = bm
cn:
	iX = m.G1
	if iX == 0 {
		goto co
	}
	bq = bp
	br = bn
	aB = bo
	an = c7
cp:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(F == 3) != 0 {
		goto cq
	}
	aC = bq
cr:
	i3 = m.G1
	if i3 == 0 {
		goto cs
	}
	bs = br
	aD = G
	bK = af
ct:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(F == 4) != 0 {
		goto cu
	}
	aE = aC
cv:
	i9 = m.G1
	if i9 == 0 {
		goto cw
	}
	bt = k
	bu = bs
	bv = aB
	c8 = bK
cx:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(F == 5) != 0 {
		goto cy
	}
	bw = aE
cz:
	jf = m.G1
	if jf == 0 {
		goto cA
	}
	cA = bw
	cB = bt
	cC = d
	c9 = c8
cB:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(F == 6) != 0 {
		goto cC
	}
	e2 = cA
cD:
	l = e2
b:
	jl = m.G1
	if jl == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jv = m.G1
	if jv == 1 {
		n = u
		o = y
		p = aA
		q = Q
		r = 6
		goto a
	}
	aF = e3
	goto as
b6:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 48
	ik = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(v)))
	km = *(*int64)(unsafe.Add(a, uint32(v)+12))
	im = *(*int32)(unsafe.Add(a, uint32(v)+20))
	in = *(*int32)(unsafe.Add(a, uint32(v)+24))
	io = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ip = *(*int32)(unsafe.Add(a, uint32(v)+32))
	kn = *(*int64)(unsafe.Add(a, uint32(v)+36))
	iq = *(*int32)(unsafe.Add(a, uint32(v)+44))
	ir = *(*int32)(unsafe.Add(a, uint32(v)+4))
	is = *(*int32)(unsafe.Add(a, uint32(v)+8))
	es = is
	et = im
	d = il
	E = ir
	eu = in
	ev = io
	ew = ip
	ex = iq
	fH = km
	bI = kn
	goto b7
d:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = ab
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(w)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = cz
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 48
	e3 = 0
	goto s
b8:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	F = iz
	goto b9
ca:
	iB = m.G0
	ey = iB - 16
	m.G0 = ey
	ez = 0
	al = ez
	cx = base.B2i32(E == ez)
	t = ey
	goto cb
cc:
	if cx != 0 {
		l = al
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if iD == 0 {
		l = al
		goto b
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if iE == 4 {
		l = al
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(d)+68))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if eB == 0 {
		l = al
		goto b
	}
	iF = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(iF)
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if eC == 0 {
		goto cF
	}
	eE = 0
	eF = eC
	cy = eE
	eG = eE
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = cy + 1
	eI = eG + base.I32_extend8_s(eF)
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(E+1+cy))))
	if eJ != 0 {
		eF = eJ
		cy = eH
		eG = eI
		goto cG
	}
	eK = eH
	eL = eI
cH:
	c5 = *(*int64)(unsafe.Add(a, uint32(d)+80))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if iG != 0 {
		goto cI
	}
	fM = c5
	fN = bI
cJ:
	eM = *(*int32)(unsafe.Add(a, uint32(d)+164))
	eN = 16711935
	eO = 8
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = base.I32_rotr(eM&eN, eO) | base.I32_rotr(eM, int32(24))&eN
	iH = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	bg = iH
	k = eK
	bh = t + eO
	G = eL
	cz = eA
	aJ = fM
	bJ = fN
	goto cd
cF:
	eD = 0
	eK = eD
	eL = eD
	goto cH
cI:
	if c5 == 0 {
		goto cK
	}
	fI = 1
	fJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+156)))
	ko = base.I64_div_s(c5-fI, fJ)
	fK = ko + fI
	fL = fK
	c6 = fJ * fK
cL:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = c6
	fM = c6
	fN = fL
	goto cJ
cK:
	fL = bI
	c6 = 0
	goto cL
ce:
	m.StepsLeft = b - 1
	iJ = m.T0[bg].(func(*base.Module, int32, int32, int32, int64) int32)(m, cz, bh, 4, aJ)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		V = bg
		W = k
		X = d
		Y = E
		Z = bh
		aa = G
		ag = aJ
		ah = bJ
		ab = 0
		goto d
	}
	bi = iJ
	goto cf
cg:
	if bi != 0 {
		l = bi
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	iM = *(*int32)(unsafe.Add(a, uint32(eQ)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+12))
	bj = eQ
	bk = iN
	aK = aJ + 4
	goto ch
ci:
	m.StepsLeft = b - 1
	iP = m.T0[bk].(func(*base.Module, int32, int32, int32, int64) int32)(m, bj, E, k, aK)
	a = m.M
	b = m.StepsLeft
	eR = 1
	iQ = m.G1
	if iQ == eR {
		V = bj
		W = k
		X = d
		Y = E
		Z = bk
		aa = G
		ag = aK
		ah = bJ
		ab = eR
		goto d
	}
	bl = iP
	goto cj
ck:
	if bl != 0 {
		l = bl
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)+68))
	eT = 16711935
	eU = 8
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = base.I32_rotr(k, int32(24))&eT | base.I32_rotr(k&eT, eU)
	fO = base.I64_extend_i32_u(k)
	iS = *(*int32)(unsafe.Add(a, uint32(eS)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+12))
	bm = eS
	bn = t + eU
	bo = iT
	af = fO + aK
	c7 = fO
	goto cl
cm:
	m.StepsLeft = b - 1
	iV = m.T0[bo].(func(*base.Module, int32, int32, int32, int64) int32)(m, bm, bn, 4, af)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		V = bm
		W = k
		X = d
		Y = bn
		Z = bo
		aa = G
		ag = af
		ah = c7
		ab = 2
		goto d
	}
	bp = iV
	goto cn
co:
	if bp != 0 {
		l = bp
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+68))
	eW = 16711935
	eX = 8
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = base.I32_rotr(G, int32(24))&eW | base.I32_rotr(G&eW, eX)
	iY = *(*int32)(unsafe.Add(a, uint32(eV)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+12))
	bq = eV
	br = t + eX
	aB = iZ
	an = af + 4
	goto cp
cq:
	m.StepsLeft = b - 1
	i1 = m.T0[aB].(func(*base.Module, int32, int32, int32, int64) int32)(m, bq, br, 4, an)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		V = bq
		W = k
		X = d
		Y = br
		Z = aB
		aa = G
		ag = af
		ah = an
		ab = 3
		goto d
	}
	aC = i1
	goto cr
cs:
	if aC != 0 {
		l = aC
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)+68))
	i4 = *(*int32)(unsafe.Add(a, uint32(eY)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	bs = i5
	aD = eY
	bK = af + 8
	goto ct
cu:
	m.StepsLeft = b - 1
	i7 = m.T0[bs].(func(*base.Module, int32, int32, int32, int64) int32)(m, aD, 17927616, 8, bK)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		V = aC
		W = k
		X = d
		Y = bs
		Z = aB
		aa = aD
		ag = bK
		ah = an
		ab = 4
		goto d
	}
	aE = i7
	goto cv
cw:
	if aE != 0 {
		l = aE
		goto b
	}
	kp = *(*int64)(unsafe.Add(a, uint32(d)+80))
	fP = kp + base.I64_extend_i32_u(k+20)
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = fP
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ja = *(*int32)(unsafe.Add(a, uint32(eZ)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+24))
	bt = eZ
	bu = t + 8
	bv = jb
	c8 = fP
	goto cx
cy:
	m.StepsLeft = b - 1
	jd = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, bt, bu)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		V = aE
		W = bt
		X = d
		Y = bu
		Z = bv
		aa = aD
		ag = c8
		ah = an
		ab = 5
		goto d
	}
	bw = jd
	goto cz
cA:
	if bw != 0 {
		l = bw
		goto b
	}
	e0 = 0
	fQ = *(*int64)(unsafe.Add(a, uint32(d)+80))
	kq = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if kq <= fQ {
		l = e0
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	jg = *(*int32)(unsafe.Add(a, uint32(e1)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+16))
	cA = e0
	cB = e1
	cC = jh
	c9 = fQ
	goto cB
cC:
	m.StepsLeft = b - 1
	jj = m.T0[cC].(func(*base.Module, int32, int64) int32)(m, cB, c9)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		V = cA
		W = cB
		X = cC
		Y = bu
		Z = bv
		aa = aD
		ag = c9
		ah = an
		ab = 6
		goto d
	}
	e2 = jj
	goto cD
cE:
	m.G0 = t + 16
	e3 = l
	goto s
at:
	e4 = jw
	goto au
av:
	m.StepsLeft = b - 1
	jy = Fn1760(m, c, 0)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		n = u
		o = y
		p = aF
		q = Q
		r = 7
		goto a
	}
	bx = jy
	goto aw
ax:
	if bx != 0 {
		z = bx
		A = e
		goto c
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c)+228))
	jC = m.G0
	g = jC - 176
	m.G0 = g
	cD = *(*int32)(unsafe.Add(a, uint32(jB)))
	if cD != 0 {
		goto cM
	}
	fm = 0
	base.MemoryFill(m, g, fm, int32(128))
	fn = fm
cN:
	bz = fn
	cV = 1
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g+cV<<2)))
	if cW == 0 {
		bA = bz
		goto t
	}
	if bz == 0 {
		goto cP
	}
	cX = bz
	cY = g + 128
	cZ = cW
	ae = cX
	fo = cY
	fp = cZ
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	c1 = fo
	c2 = fp
	c0 = c1
	J = c2
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if uint32(jK) < uint32(jL) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c0)+16)) = J
	fr = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if fr != 0 {
		c1 = J
		c2 = fr
		c0 = c1
		J = c2
		goto cR
	}
	fs = ae
	ft = J
cT:
	*(*int32)(unsafe.Add(a, uint32(ft)+16)) = fs
	jM = *(*int32)(unsafe.Add(a, uint32(g)+144))
	bA = jM
t:
	fu = cV + 1
	if fu != 32 {
		bz = bA
		cV = fu
		goto cO
	}
	m.G0 = g + 176
	bB = bA
	goto ay
cM:
	cE = cD
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+40))
	*(*int32)(unsafe.Add(a, uint32(cE)+16)) = cF
	if cF != 0 {
		cE = cF
		goto cU
	}
	base.MemoryFill(m, g, int32(0), int32(128))
	by = cD
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(by)+16))
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = e6
	cG = by
	cH = e6
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = g + cH<<2
	e7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if e7 == 0 {
		goto cX
	}
	cJ = e7
	cK = g + 128
	cL = cG
	ac = cJ
	e8 = cK
	e9 = cL
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	cN = e8
	cO = e9
	cM = cN
	H = cO
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if uint32(jD) < uint32(jE) {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = H
	fb = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if fb != 0 {
		cN = H
		cO = fb
		cM = cN
		H = cO
		goto cZ
	}
	fc = ac
	fd = H
c1:
	*(*int32)(unsafe.Add(a, uint32(fd)+16)) = fc
	fe = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	ff = cH + 1
	if ff != 31 {
		cG = fe
		cH = ff
		goto cW
	}
	jF = *(*int32)(unsafe.Add(a, uint32(g)+124))
	cP = jF
	cQ = g + 128
	cR = fe
	ad = cP
	fg = cQ
	fh = cR
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	cT = fg
	cU = fh
	cS = cT
	I = cU
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if uint32(jG) < uint32(jH) {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cS)+16)) = I
	fj = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if fj != 0 {
		cT = I
		cU = fj
		cS = cT
		I = cU
		goto c3
	}
	fk = ad
	fl = I
c5:
	*(*int32)(unsafe.Add(a, uint32(fl)+16)) = fk
	jI = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = jI
c6:
	if e5 != 0 {
		by = e5
		goto cV
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(g)))
	fn = jJ
	goto cN
cX:
	*(*int32)(unsafe.Add(a, uint32(cI))) = cG
	goto c6
c0:
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = ac
	fa = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if fa != 0 {
		cJ = fa
		cK = ac
		cL = H
		ac = cJ
		e8 = cK
		e9 = cL
		goto cY
	}
	fc = H
	fd = ac
	goto c1
c4:
	*(*int32)(unsafe.Add(a, uint32(cS)+16)) = ad
	fi = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if fi != 0 {
		cP = fi
		cQ = ad
		cR = I
		ad = cP
		fg = cQ
		fh = cR
		goto c2
	}
	fk = I
	fl = ad
	goto c5
cP:
	bA = cW
	goto t
cS:
	*(*int32)(unsafe.Add(a, uint32(c0)+16)) = ae
	fq = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if fq != 0 {
		cX = fq
		cY = ae
		cZ = J
		ae = cX
		fo = cY
		fp = cZ
		goto cQ
	}
	fs = J
	ft = ae
	goto cT
az:
	m.StepsLeft = b - 1
	jO = Fn1761(m, c, bB)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		n = u
		o = y
		p = bB
		q = Q
		r = 8
		goto a
	}
	bC = jO
	goto aA
aB:
	if bC != 0 {
		z = bC
		A = e
		goto c
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)+228))
	bD = jR
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1759(m, bD)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		n = u
		o = y
		p = bD
		q = Q
		r = 9
		goto a
	}
	goto aE
aF:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aG = fv
	bE = base.B2i32(uint32(fv) <= uint32(jV))
	goto aG
aH:
	if bE != 0 {
		bH = aG
		goto aN
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c)+164))
	bF = aG - base.B2i32(jX == aG)
	goto aI
aJ:
	m.StepsLeft = b - 1
	jZ = Fn1762(m, c, bF)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		n = u
		o = y
		p = bF
		q = bE
		r = 10
		goto a
	}
	bG = jZ
	goto aK
aL:
	fw = j1
	goto aM
aO:
	fx = j2
	goto aP
aQ:
	m.StepsLeft = b - 1
	j4 = Fn1750(m, c, u)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		n = u
		o = y
		p = bH
		q = bE
		r = 11
		goto a
	}
	fy = j4
	goto aR
aS:
	fz = j6
	goto aT
aU:
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if j8 != 0 {
		c3 = aI
		c4 = e
		goto j
	}
	j9 = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j9)
	goto aV
aW:
	fA = c3
	goto aX
aY:
	m.G0 = A + 16
	m.StepsLeft = b
	return z
}
func Fn1763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, fi, fj, fk, fl, fm, B, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var c, H, d, dg, co, ab, cp, f, dh, fw, fx, fy, fz, fA, fB, fC int32
	var g, fD, fE, di, fF, cq, aA, fG, dj, fH, dk, fI, aZ, cr, fJ, dl int32
	var dm, aB, a0, dn, fK, fL, fM, a1, fN, do, fO, fP, dp, a2, dq, dr int32
	var ds, dt, du, dv, dw, dx, fQ, fR, dy, fS, I, aC, cs, fT, a3, fU int32
	var fV, ct, fW, a4, cu, fX, fY, dz, fZ, dA, f0, cv, ac, f1, dB, ad int32
	var a5, f2, f3, a6, f4, f5, a7, f6, f7, f8, cw, f9, ga, dC, gb, gc int32
	var dD, dE, dF, dG, cx, gd, ge, a8, gf, gg, dH, dI, gh, cy, dJ, dK int32
	var aD, a9, aE, e, gi, aF, gj, dL, ba, cz, gk, dM, dN, U, dO, bb int32
	var gl, gm, gn, bc, J, gp, gq, bd, gr, gs, gt, cA, gu, gv, dP, gw int32
	var gx, dQ, dR, dS, dT, be, gy, gz, aG, gA, gB, gC, dU, cB, cC, cD int32
	var dV, gD, dW, bf, D, dX, dY, gE, dZ, E, ae, gF, bg, gG, gH, aH int32
	var gI, gJ, gK, bh, gL, d0, bi, bj, gM, d1, gN, gO, bk, bl, bm, cE int32
	var gP, gQ, gR, d2, af, ag, ah, ai, gS, bn, bo, bp, bq, gT, gU, d3 int32
	var d4, d5, cF, F, d6, br, gV, gW, d7, bs, K, gX, bt, gY, gZ, aI int32
	var g0, g1, g2, cG, g3, d8, cH, g4, g5, bu, g6, g7, g8, d9, cI, bv int32
	var g9, ha, bw, bx, hb, ea, hc, hd, he, by, bz, bA, hf, hg, hh, eb int32
	var cJ, bB, bC, aj, hi, hj, ec, hk, hl, aJ, ak, V, hm, hn, ho, bD int32
	var hp, ed, hq, ee, hr, hs, bE, bF, cK, ht, hu, hv, ef, L, N, O int32
	var P, hw, cL, al, cM, bG, hx, hy, hz, bH, aK, hA, hB, hC, cN, hD int32
	var bI, cO, bJ, hE, hF, hG, bK, bL, bM, cP, bN, hH, hI, hJ, eg, W int32
	var x, u, r, t, hK, hL, aL, hM, hN, hO, eh, hP, hQ, cQ, hR, hS int32
	var hT, hU, ei, hV, ej, hW, bO, cR, hX, hY, X, cS, ek, cT, cU, hZ int32
	var h0, bP, cV, bQ, el, em, en, eo, bR, ep, y, eq, er, h1, am, Y int32
	var h2, aM, h3, h4, h5, an, bS, aN, h6, es, h7, h8, h9, ia, bT, bU int32
	var bV, ib, ic, aO, cW, aP, id, cX, cY, ie, ig, ao, ap, aq, ar, as int32
	var ih, bW, cZ, bX, ii, ij, c0, et, eu, ev, ew, ex, c1, bY, bZ, b0 int32
	var aQ, ik, il, b1, im, in, ey, ez, aR, at, au, io, eA, b2, w, ip int32
	var eB, iq, ir, b3, is, eC, it, iu, b4, b5, iv, eD, iw, ix, eE, c2 int32
	var c3, iy, c4, eF, av, iz, eG, eH, b6, eI, eJ, c5, b7, c6, iA, iB int32
	var iC, eK, aw, Q, R, A, iD, aS, iE, eL, eM, b8, aT, aU, iF, iG int32
	var b9, iH, iI, iJ, aV, iK, eN, eO, eP, eQ, iL, eR, ca, cb, cc, Z int32
	var iM, iN, c7, cd, iO, eS, ce, G, iP, c8, iQ, iR, eT, iS, iT, iU int32
	var cf, cg, aW, ch, iV, eU, iW, iX, c9, iY, iZ, eV, eW, eX, eY, eZ int32
	var e0, i0, e1, i1, ci, da, i2, i3, db, cj, i4, i5, dc, i6, e2, i7 int32
	var i8, e3, dd, i9, ja, jb, de, jc, jd, ax, je, jf, jg, e4, e5, e6 int32
	var jh, h, i, j, k, l, n, o, p, ji, jj, jk, jl, jm, jn, C int32
	var jo, jp, jq int32
	var jr, z, e7, aX, ck, e8, e9, df, fa, s, fb, S, aa, v, fc, fd int64
	var fe, ff, fg, aY, fh, cl, cm, js, ay, cn, az, q int64
	_, _, _, _ = ga, gb, gv, gw
	T = 0
	fi = m.G1
	if fi == 2 {
		goto q
	}
	c = l0
	H = l1
	d = l2
	dg = T
	co = T
	ab = T
	cp = T
	f = T
	dh = T
	z = 0
r:
	fw = m.G1
	if fw == 2 {
		goto s
	}
	g = T
t:
	fD = m.G1
	if fD == 0 {
		goto u
	}
	cq = dg
	aA = dh
v:
	fG = m.G1
	if fG == 0 {
		goto w
	}
	aZ = cq
	cr = co
x:
	fJ = m.G1
	if fJ == 0 {
		goto y
	}
	dl = aZ
	dm = cr
z:
	aB = dl
	a0 = dm
	dn = cp
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = m.G1
	if fK == 0 {
		goto B
	}
	a1 = dn
C:
	fN = m.G1
	do = 0
	if base.B2i32(fN == do)|base.B2i32(g == do) != 0 {
		goto D
	}
E:
	fP = m.G1
	if fP == 0 {
		goto F
	}
	ds = aB
	dt = a0
	du = a1
G:
	dv = ds
	dw = dt
	dx = du
H:
	fQ = m.G1
	if fQ == 0 {
		goto I
	}
	I = dv
	aC = dw
	cs = dx
J:
	fT = m.G1
	if fT == 0 {
		goto K
	}
	a4 = I
	cu = cs
L:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
	dA = a4
N:
	f0 = m.G1
	if f0 == 0 {
		goto O
	}
P:
	cv = dA
	ac = cu
i:
	f1 = m.G1
	if f1 == 0 {
		goto Q
	}
	ad = cv
	a5 = aC
R:
	f2 = m.G1
	if f2 == 0 {
		goto S
	}
	a6 = a5
T:
	f4 = m.G1
	if f4 == 0 {
		goto U
	}
	a7 = a6
V:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(g == 2) != 0 {
		goto W
	}
	cw = a7
X:
	f9 = m.G1
	if f9 == 0 {
		goto Y
	}
	dE = cw
	dF = ac
Z:
	dG = dE
	cx = dF
aa:
	gd = m.G1
	if gd == 0 {
		goto ab
	}
	a8 = dG
ac:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(g == 3) != 0 {
		goto ad
	}
ae:
	dH = a8
	dI = cx
af:
	gh = m.G1
	if gh == 0 {
		goto ag
	}
	aD = ad
	a9 = dH
	aE = ab
	e = dI
ah:
	gi = m.G1
	if gi == 0 {
		goto ai
	}
	aF = a9
aj:
	gj = m.G1
	if gj == 0 {
		goto ak
	}
	ba = H
	cz = aD
al:
	gk = m.G1
	if ba != 0 {
		goto am
	}
	dM = 1
an:
	if dM != 0 {
		goto ao
	}
	cB = ba
	cC = cz
	cD = aF
	dV = aE
ap:
	gD = m.G1
	if gD == 0 {
		goto aq
	}
	bf = cB
	D = cC
	dX = cD
	dY = dV
ar:
	gE = m.G1
	if gE == 0 {
		goto as
	}
	E = dX
	ae = dY
at:
	gF = m.G1
	if gF == 0 {
		goto au
	}
	bg = bf
	aX = z
av:
	gG = m.G1
	if gG == 0 {
		goto aw
	}
	aH = bg
ax:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(g == 6) != 0 {
		goto ay
	}
	bh = ae
az:
	gL = m.G1
	if gL == 0 {
		goto aA
	}
	bk = aH
	bl = D
	bm = E
	cE = bh
aB:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(g == 7) != 0 {
		goto aC
	}
	d2 = cE
aD:
	af = bk
	ag = bl
	ah = bm
	ai = d2
f:
	gS = m.G1
	if gS == 0 {
		goto aE
	}
	bn = af
	bo = ag
	bp = ah
	bq = ai
	ck = aX
aF:
	gT = m.G1
	if gT == 0 {
		goto aG
	}
	d5 = bp
aH:
	cF = bn
	F = bo
	d6 = d5
	br = bq
	e8 = ck
aI:
	gV = m.G1
	if gV == 0 {
		goto aJ
	}
	bs = cF
	K = d6
	df = e8
aK:
	gX = m.G1
	if gX == 0 {
		goto aL
	}
	bt = bs
	s = df
aM:
	gY = m.G1
	if gY == 0 {
		goto aN
	}
	aI = bt
aO:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(g == 8) != 0 {
		goto aP
	}
	cG = br
aQ:
	g3 = m.G1
	if g3 == 0 {
		cI = aI
		bv = cG
		goto aR
	}
	d8 = aI
	cH = cG
aS:
	g4 = m.G1
	if g4 == 0 {
		goto aT
	}
	bu = d8
aU:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(g == 9) != 0 {
		goto aV
	}
	d9 = cH
aW:
	cI = bu
	bv = d9
aR:
	g9 = m.G1
	if g9 == 0 {
		goto aX
	}
	bw = cI
	bx = bv
aY:
	hb = m.G1
	if hb == 0 {
		goto aZ
	}
	by = bw
	bz = F
	bA = K
a0:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(g == 10) != 0 {
		goto a1
	}
	eb = bx
a2:
	cJ = by
	bB = bz
	bC = bA
	aj = eb
a3:
	hi = m.G1
	if hi == 0 {
		goto a4
	}
	aJ = cJ
	ak = bB
	V = bC
a5:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(g == 11) != 0 {
		goto a6
	}
	bD = aj
a7:
	hp = m.G1
	if hp == 0 {
		goto a8
	}
	bE = aJ
	bF = ak
	cK = bD
a9:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(g == 12) != 0 {
		goto ba
	}
	ef = cK
bb:
	L = bE
	N = bF
	O = V
	P = ef
	S = s
b:
	hw = m.G1
	if hw == 0 {
		goto bc
	}
	cL = L
	al = N
	cM = O
	bG = P
	aa = S
j:
	hx = m.G1
	if hx == 0 {
		goto bd
	}
	bH = cL
	aK = cM
be:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(g == 13) != 0 {
		goto bf
	}
	cN = bH
bg:
	hD = m.G1
	if hD == 0 {
		goto bh
	}
	bK = cN
	bL = al
	bM = aK
	cP = bG
	bN = e
bi:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(g == 14) != 0 {
		goto bj
	}
	eg = cP
bk:
	W = bK
	x = bL
	u = bM
	r = eg
	t = bN
	v = aa
c:
	hK = m.G1
	if hK == 0 {
		goto bl
	}
	aL = W
bm:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(g == 15) != 0 {
		goto bn
	}
bo:
	hO = m.G1
	if hO == 0 {
		goto bp
	}
bq:
	hP = m.G1
	if hP == 0 {
		goto br
	}
	cQ = aL
bs:
	hR = m.G1
	if hR == 0 {
		goto bt
	}
	em = cQ
	en = x
	eo = u
	bR = f
	cm = v
bu:
	ep = em
	y = en
	eq = eo
	er = t
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = m.G1
	if h1 == 0 {
		goto bw
	}
	an = ep
	bS = eq
	aN = er
bx:
	h6 = m.G1
	if h6 == 0 {
		goto by
	}
	bT = an
	bU = y
	bV = bS
bz:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(g == 16) != 0 {
		goto bA
	}
bB:
	aO = bT
	cW = bU
	aP = bV
k:
	id = m.G1
	if id == 0 {
		goto bC
	}
	cY = cW
bD:
	ie = m.G1
	if ie == 0 {
		goto bE
	}
	ao = aO
	ap = cY
	aq = aP
	ar = aN
	as = bR
	ay = cm
d:
	ih = m.G1
	if ih == 0 {
		goto bF
	}
	ev = ao
	ew = ap
	ex = as
bG:
	c1 = ev
	bY = ew
	bZ = aq
	b0 = ar
	aQ = ex
	cn = ay
l:
	ik = m.G1
	if ik == 0 {
		goto bH
	}
	b1 = c1
bI:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(g == 17) != 0 {
		goto bJ
	}
bK:
	ey = b1
	ez = bY
	aR = bZ
	at = b0
	au = aQ
	az = cn
bL:
	io = m.G1
	if io == 0 {
		goto bM
	}
	b2 = ey
	w = ez
bN:
	ip = m.G1
	if ip == 0 {
		goto bO
	}
	b3 = b2
bP:
	is = m.G1
	if is == 0 {
		goto bQ
	}
	b4 = b3
	b5 = aR
bR:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(g == 18) != 0 {
		goto bS
	}
	eE = b4
bT:
	c2 = eE
	c3 = b5
bU:
	iy = m.G1
	if iy == 0 {
		goto bV
	}
	eF = c2
	av = c3
bW:
	iz = m.G1
	if iz == 0 {
		goto bX
	}
	c5 = eF
	b7 = w
	c6 = r
bY:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(g == 19) != 0 {
		goto bZ
	}
	eK = c6
b0:
	aw = c5
	Q = b7
	R = av
	A = eK
e:
	iD = m.G1
	if iD != 0 {
		goto b1
	}
	aS = base.B2i32(d == 0)
b2:
	iE = m.G1
	if iE == 0 {
		goto b3
	}
	b8 = aS
	aT = Q
	aU = R
b4:
	iF = m.G1
	if iF == 0 {
		goto b5
	}
	b9 = b8
b6:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(g == 20) != 0 {
		goto b7
	}
	aV = A
b8:
	iK = m.G1
	if iK == 0 {
		goto b9
	}
	eO = b9
ca:
	eP = eO
	eQ = aV
cb:
	iL = m.G1
	if iL != 0 {
		goto cc
	}
	eR = 0
cd:
	ca = eP
	cb = aT
	cc = aU
	Z = eR
h:
	iM = m.G1
	if iM == 0 {
		goto ce
	}
	c7 = ca
	cd = cb
cf:
	iO = m.G1
	if iO == 0 {
		goto cg
	}
	ce = c7
	G = cc
ch:
	iP = m.G1
	if iP == 0 {
		goto ci
	}
	cf = ce
	cg = d
	aW = cd
	ch = at
cj:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(g == 21) != 0 {
		goto ck
	}
	c9 = cf
cl:
	iY = m.G1
	if iY == 0 {
		goto cm
	}
	eW = c9
cn:
	eX = eW
	eY = cg
	eZ = aW
	e0 = ch
co:
	i0 = m.G1
	if i0 == 0 {
		goto cp
	}
	ci = eX
	da = G
cq:
	i2 = m.G1
	if i2 == 0 {
		goto cr
	}
	db = eY
	cj = eZ
cs:
	i4 = m.G1
	if i4 == 0 {
		goto ct
	}
	dc = ci
cu:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(g == 22) != 0 {
		goto cv
	}
	e3 = cj
cw:
	dd = e3
cx:
	i9 = m.G1
	if i9 == 0 {
		goto cy
	}
cz:
	de = dd
m:
	jc = m.G1
	if jc == 0 {
		goto cA
	}
cB:
	ax = de
g:
	je = m.G1
	if je != 0 {
		goto cC
	}
	jf = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(jf)
	jg = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(jg)
	if Z != 0 {
		goto cD
	}
	e4 = ax
cE:
	e5 = e4
cF:
	e6 = e5
cG:
	jh = m.G1
	if jh == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 44
	fm = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(B)))
	fo = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(B)+24))
	jr = *(*int64)(unsafe.Add(a, uint32(B)+28))
	ft = *(*int32)(unsafe.Add(a, uint32(B)+36))
	fu = *(*int32)(unsafe.Add(a, uint32(B)+40))
	fv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = fn
	H = fv
	d = fo
	dg = fp
	co = fq
	ab = fr
	cp = fs
	f = ft
	dh = fu
	z = jr
	goto r
a:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = p
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(C)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = aA
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 44
	m.StepsLeft = b
	return 0
s:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	g = fC
	goto t
u:
	fE = m.G0
	di = fE - 16
	m.G0 = di
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	cq = base.B2i32(1 < uint32(fF))
	aA = di
	goto v
w:
	if cq == 0 {
		goto cI
	}
	dk = co
cJ:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aZ = base.B2i32(fI <= 0)
	cr = dk
	goto x
cI:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	fH = base.B2i32(uint32(dj) < 2)
	if uint32(dj) < 2 {
		e6 = 0
		goto cG
	}
	dk = fH
	goto cJ
y:
	if aZ != 0 {
		dv = aZ
		dw = cr
		dx = cp
		goto H
	}
	dl = 16
	dm = 0
	goto z
B:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+100))
	fM = *(*int32)(unsafe.Add(a, uint32(fL+aB)))
	a1 = fM
	goto C
D:
	m.StepsLeft = b - 1
	Fn1766(m, a1)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = H
		i = d
		j = aB
		k = a0
		l = ab
		n = a1
		o = f
		q = z
		p = 0
		goto a
	}
	goto E
F:
	dp = aB + 48
	a2 = a0 + 1
	dq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dr = base.B2i32(a2 < dq)
	if a2 < dq {
		aB = dp
		a0 = a2
		dn = dr
		goto A
	}
	ds = dp
	dt = a2
	du = dr
	goto G
I:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fS = *(*int32)(unsafe.Add(a, uint32(dy)))
	I = fS
	aC = dy
	cs = base.B2i32(fR == 0)
	goto J
K:
	if cs == 0 {
		goto cK
	}
	fV = base.B2i32(I == 0)
	if I == 0 {
		cv = fV
		ac = I
		goto i
	}
	ct = I
cL:
	fW = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	a4 = fW
	cu = ct
	goto L
cK:
	a3 = 17927624
	fU = base.B2i32(I == a3)
	if I == a3 {
		ct = a3
		goto cL
	}
	cv = fU
	ac = a3
	goto i
M:
	m.StepsLeft = b - 1
	fY = m.T0[a4].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	b = m.StepsLeft
	dz = 1
	fZ = m.G1
	if fZ == dz {
		h = H
		i = d
		j = a4
		k = aC
		l = ab
		n = cu
		o = f
		q = z
		p = dz
		goto a
	}
	dA = fY
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	goto P
Q:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ad = dB
	a5 = base.B2i32(dB == 0)
	goto R
S:
	if a5 != 0 {
		dH = a5
		dI = ac
		goto af
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = base.B2i32(f3 == 0)
	goto T
U:
	if a6 != 0 {
		dG = a6
		cx = ac
		goto aa
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = f5
	goto V
W:
	m.StepsLeft = b - 1
	f7 = m.T0[a7].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		h = H
		i = d
		j = ad
		k = a7
		l = ab
		n = ac
		o = f
		q = z
		p = 2
		goto a
	}
	cw = f7
	goto X
Y:
	ga = 18697960
	dC = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = dC - cw
	gb = 18697996
	gc = *(*int32)(unsafe.Add(a, _consts[3]))
	dD = gc - 1
	*(*int32)(unsafe.Add(a, _consts[3])) = dD
	dE = dD
	dF = dC
	goto Z
ab:
	ge = *(*int32)(unsafe.Add(a, _consts[4]))
	a8 = ge
	goto ac
ad:
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		h = H
		i = d
		j = ad
		k = a8
		l = ab
		n = cx
		o = f
		q = z
		p = 3
		goto a
	}
	goto ae
ag:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cy
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aD = dK
	a9 = base.B2i32(dK == cy)
	aE = cy
	e = dJ
	goto ah
ai:
	if a9 != 0 {
		W = H
		x = aD
		u = a9
		r = aE
		t = e
		v = z
		goto c
	}
	aF = base.B2i32(aD != 17927624)
	goto aj
ak:
	if aF != 0 {
		bf = H
		D = aD
		dX = aF
		dY = aE
		goto ar
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = base.B2i32(dL == 0)
	cz = dL
	goto al
am:
	dM = gk
	goto an
ao:
	dN = ba
	U = cz
	dO = aF
	bb = aE
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = m.G1
	if gl == 0 {
		goto cN
	}
	bc = dN
	J = dO
cO:
	gp = m.G1
	if gp == 0 {
		goto cP
	}
	bd = bc
cQ:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(g == 4) != 0 {
		goto cR
	}
	cA = bd
cS:
	gu = m.G1
	if gu == 0 {
		goto cT
	}
	dR = cA
	dS = bb
cU:
	dT = dR
	be = dS
cV:
	gy = m.G1
	if gy == 0 {
		goto cW
	}
	aG = dT
cX:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(g == 5) != 0 {
		goto cY
	}
cZ:
	gC = m.G1
	if gC == 0 {
		goto c0
	}
	dU = U
c1:
	cB = aG
	cC = dU
	cD = J
	dV = be
	goto ap
cN:
	gm = *(*int32)(unsafe.Add(a, uint32(U)))
	gn = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = base.B2i32(gn == 0)
	J = gm
	goto cO
cP:
	if bc != 0 {
		dT = bc
		be = bb
		goto cV
	}
	gq = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = gq
	goto cQ
cR:
	m.StepsLeft = b - 1
	gs = m.T0[bd].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		h = bd
		i = d
		j = U
		k = J
		l = bb
		n = e
		o = f
		q = z
		p = 4
		goto a
	}
	cA = gs
	goto cS
cT:
	gv = 18697960
	dP = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = dP - cA
	gw = 18697996
	gx = *(*int32)(unsafe.Add(a, _consts[3]))
	dQ = gx - 1
	*(*int32)(unsafe.Add(a, _consts[3])) = dQ
	dR = dQ
	dS = dP
	goto cU
cW:
	gz = *(*int32)(unsafe.Add(a, _consts[4]))
	aG = gz
	goto cX
cY:
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		h = aG
		i = d
		j = U
		k = J
		l = be
		n = e
		o = f
		q = z
		p = 5
		goto a
	}
	goto cZ
c0:
	if J != 0 {
		dN = aG
		U = J
		dO = J
		bb = be
		goto cM
	}
	dU = J
	goto c1
aq:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = dW
	W = cB
	x = cC
	u = cD
	r = dW
	t = e
	v = z
	goto c
as:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	E = dZ
	ae = dZ - 1
	goto at
au:
	switch ae {
	case 0:
		cF = bf
		F = D
		d6 = E
		br = ae
		e8 = z
		goto aI
	default:
		bn = bf
		bo = D
		bp = E
		bq = ae
		ck = z
		goto aF
	case 2:
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	bg = base.B2i32(e7 != 0)
	aX = e7
	goto av
aw:
	if bg != 0 {
		gH = *(*int32)(unsafe.Add(a, uint32(D)+16))
		aH = gH
		goto ax
	}
	af = bg
	ag = D
	ah = E
	ai = 0
	goto f
ay:
	m.StepsLeft = b - 1
	gJ = m.T0[aH].(func(*base.Module, int32, int64) int32)(m, e, 0)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		h = aH
		i = d
		j = D
		k = E
		l = ae
		n = e
		o = f
		q = aX
		p = 6
		goto a
	}
	bh = gJ
	goto az
aA:
	if bh != 0 {
		af = aH
		ag = D
		ah = E
		ai = bh
		goto f
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d0 == 0 {
		goto c2
	}
	bi = 0
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	gM = base.B2i32(bj == bi)
	if bj == bi {
		af = gM
		ag = bj
		ah = E
		ai = bi
		goto f
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gN = *(*int32)(unsafe.Add(a, uint32(d1)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+20))
	bk = gO
	bl = bj
	bm = d1
	cE = bi
	goto aB
c2:
	af = d0
	ag = D
	ah = E
	ai = 0
	goto f
aC:
	m.StepsLeft = b - 1
	gQ = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, bm, bl)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		h = bk
		i = d
		j = bl
		k = bm
		l = cE
		n = e
		o = f
		q = aX
		p = 7
		goto a
	}
	d2 = gQ
	goto aD
aE:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	W = af
	x = ag
	u = ah
	r = ai
	t = e
	v = aX
	goto c
aG:
	gU = base.B2i32(4 < uint32(bp))
	if 4 < uint32(bp) {
		cL = bn
		al = bo
		cM = gU
		bG = bq
		aa = ck
		goto j
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	d4 = base.B2i32(d3 == 0)
	if d3 == 0 {
		cL = bn
		al = bo
		cM = d4
		bG = bq
		aa = ck
		goto j
	}
	d5 = d4
	goto aH
aJ:
	if cF == 0 {
		goto c3
	}
	d7 = 1
c4:
	e9 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	bs = base.B2i32(e9 != 0)
	K = d7
	df = e9
	goto aK
c3:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	d7 = base.B2i32(gW != 0)
	goto c4
aL:
	if bs != 0 {
		fa = *(*int64)(unsafe.Add(a, uint32(c)+176))
		bt = base.B2i32(K|base.B2i32(fa == 0) != 1)
		s = fa
		goto aM
	}
	L = bs
	N = F
	O = K
	P = 0
	S = df
	goto b
aN:
	if bt != 0 {
		d8 = bt
		cH = br
		goto aS
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aI = gZ
	goto aO
aP:
	m.StepsLeft = b - 1
	g1 = m.T0[aI].(func(*base.Module, int32, int64) int32)(m, e, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		h = aI
		i = d
		j = F
		k = K
		l = br
		n = e
		o = f
		q = s
		p = 8
		goto a
	}
	cG = g1
	goto aQ
aT:
	g5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bu = g5
	goto aU
aV:
	m.StepsLeft = b - 1
	g7 = m.T0[bu].(func(*base.Module, int32, int32, int32, int64) int32)(m, e, 17927712, 28, 0)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		h = bu
		i = d
		j = F
		k = K
		l = cH
		n = e
		o = f
		q = s
		p = 9
		goto a
	}
	d9 = g7
	goto aW
aX:
	if bv != 0 {
		L = cI
		N = F
		O = K
		P = bv
		S = s
		goto b
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bw = ha
	bx = 0
	goto aY
aZ:
	if bw != 0 {
		cJ = bw
		bB = F
		bC = K
		aj = bx
		goto a3
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hc = *(*int32)(unsafe.Add(a, uint32(ea)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+20))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	by = he | 16
	bz = ea
	bA = hd
	goto a0
a1:
	m.StepsLeft = b - 1
	hg = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, bz, by)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		h = by
		i = d
		j = bz
		k = bA
		l = bx
		n = e
		o = f
		q = s
		p = 10
		goto a
	}
	eb = hg
	goto a2
a4:
	if aj != 0 {
		L = cJ
		N = bB
		O = bC
		P = aj
		S = s
		goto b
	}
	hj = base.B2i32(s <= 0)
	if s <= 0 {
		L = hj
		N = bB
		O = bC
		P = aj
		S = s
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hk = *(*int32)(unsafe.Add(a, uint32(ec)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+24))
	aJ = aA + 8
	ak = ec
	V = hl
	goto a5
a6:
	m.StepsLeft = b - 1
	hn = m.T0[V].(func(*base.Module, int32, int32) int32)(m, ak, aJ)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		h = aJ
		i = d
		j = ak
		k = V
		l = aj
		n = e
		o = f
		q = s
		p = 11
		goto a
	}
	bD = hn
	goto a7
a8:
	if bD != 0 {
		L = aJ
		N = ak
		O = V
		P = bD
		S = s
		goto b
	}
	ed = 0
	fb = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	hq = base.B2i32(fb <= s)
	if fb <= s {
		L = hq
		N = ak
		O = V
		P = ed
		S = s
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hr = *(*int32)(unsafe.Add(a, uint32(ee)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+16))
	bE = hs
	bF = ee
	cK = ed
	goto a9
ba:
	m.StepsLeft = b - 1
	hu = m.T0[bE].(func(*base.Module, int32, int64) int32)(m, bF, s)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		h = bE
		i = d
		j = bF
		k = V
		l = cK
		n = e
		o = f
		q = s
		p = 12
		goto a
	}
	ef = hu
	goto bb
bc:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	W = L
	x = N
	u = O
	r = P
	t = e
	v = S
	goto c
bd:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	hz = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bH = hz
	aK = hy
	goto be
bf:
	m.StepsLeft = b - 1
	hB = m.T0[bH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		h = bH
		i = d
		j = al
		k = aK
		l = bG
		n = e
		o = f
		q = aa
		p = 13
		goto a
	}
	cN = hB
	goto bg
bh:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if aK != 0 {
		W = cN
		x = al
		u = aK
		r = bI
		t = e
		v = aa
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = *(*int32)(unsafe.Add(a, uint32(cO)+28))
	hE = base.B2i32(bJ == 0)
	if bJ == 0 {
		W = hE
		x = cO
		u = bJ
		r = bI
		t = e
		v = aa
		goto c
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bK = hG
	bL = cO
	bM = bJ
	cP = bI
	bN = hF
	goto bi
bj:
	m.StepsLeft = b - 1
	hI = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, bL, bK, bN)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		h = bK
		i = d
		j = bL
		k = bM
		l = cP
		n = bN
		o = f
		q = aa
		p = 14
		goto a
	}
	eg = hI
	goto bk
bl:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aL = hL
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn1766(m, aL)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		h = aL
		i = d
		j = x
		k = u
		l = r
		n = t
		o = f
		q = v
		p = 15
		goto a
	}
	goto bo
bp:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eh
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eh
	goto bq
br:
	if r != 0 {
		ey = aL
		ez = x
		aR = u
		at = t
		au = f
		az = v
		goto bL
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	cQ = hQ
	goto bs
bt:
	if cQ != 0 {
		bP = u
		cl = v
		goto n
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if hS == 0 {
		bP = u
		cl = v
		goto n
	}
	hT = base.B2i32(d == 0)
	if d == 0 {
		ao = hT
		ap = x
		aq = u
		ar = t
		as = f
		ay = v
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ei = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = base.B2i32(ei == 0)
	if ei == 0 {
		ao = hV
		ap = x
		aq = u
		ar = t
		as = f
		ay = v
		goto d
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	hW = base.B2i32(uint32(ej) < 3)
	if uint32(ej) < 3 {
		ao = hW
		ap = x
		aq = u
		ar = t
		as = f
		ay = v
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cR = *(*int32)(unsafe.Add(a, uint32(bO)+24))
	if cR < 0 {
		goto c5
	}
	X = cR
c6:
	cS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if cS == 0 {
		goto c7
	}
	ek = cS
	ff = 0
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = ff + 100
	cT = *(*int32)(unsafe.Add(a, uint32(ek)+40))
	if cT != 0 {
		ek = cT
		ff = fg
		goto c8
	}
	cU = cT
	aY = fg
c9:
	hZ = base.B2i32(X == 0)
	if X == 0 {
		ao = hZ
		ap = cU
		aq = X
		ar = t
		as = f
		ay = aY
		goto d
	}
	fh = base.I64_div_s(aY, base.I64_extend_i32_s(X))
	h0 = base.B2i32(base.I32_wrap_i64(fh) < 25)
	if base.I32_wrap_i64(fh) < 25 {
		ao = h0
		ap = cU
		aq = X
		ar = t
		as = f
		ay = aY
		goto d
	}
	bP = X
	cl = aY
n:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+228))
	bQ = *(*int32)(unsafe.Add(a, uint32(cV)))
	el = base.B2i32(bQ == 0)
	if bQ == 0 {
		c1 = el
		bY = bQ
		bZ = bP
		b0 = t
		aQ = cV
		cn = cl
		goto l
	}
	em = el
	en = bQ
	eo = bP
	bR = cV
	cm = cl
	goto bu
c5:
	hX = *(*int32)(unsafe.Add(a, uint32(bO)+36))
	hY = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	fc = base.I64_div_s(0-base.I64_extend_i32_s(cR)<<10, base.I64_extend_i32_s(hX+hY))
	fd = 1000000000
	if fc < fd {
		goto da
	}
	fe = fd
db:
	X = base.I32_wrap_i64(fe)
	goto c6
da:
	fe = fc
	goto db
c7:
	cU = cS
	aY = 0
	goto c9
bw:
	am = *(*int32)(unsafe.Add(a, uint32(y)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if y == h2 {
		goto dc
	}
dd:
	aM = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if aM == 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+44)) = am
	if am != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aM
p:
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+28)))
	h5 = h4&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(y)+28)) = uint16(h5)
	js = *(*int64)(unsafe.Add(a, uint32(y)+32))
	an = Y
	bS = base.B2i32(js != 0)
	aN = aM
	goto bx
dc:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = am
	goto dd
o:
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = aM
	goto p
df:
	h3 = 2
	*(*uint8)(unsafe.Add(a, uint32(Y)+41)) = uint8(h3)
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	goto p
de:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = am
	if am == 0 {
		goto df
	}
	goto o
by:
	if bS != 0 {
		aO = an
		cW = y
		aP = bS
		goto k
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(an)+40)))
	h7 = base.B2i32(es == 0)
	if es == 0 {
		aO = an
		cW = y
		aP = h7
		goto k
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(y)))
	h9 = *(*int32)(unsafe.Add(a, _consts[7]))
	ia = *(*int32)(unsafe.Add(a, uint32(an)+52))
	bT = ia
	bU = h8
	bV = h9
	goto bz
bA:
	m.StepsLeft = b - 1
	m.T0[bV].(func(*base.Module, int32, int32, int32))(m, bT, bU, 0)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		h = bT
		i = d
		j = bU
		k = bV
		l = r
		n = aN
		o = bR
		q = cm
		p = 16
		goto a
	}
	goto bB
bC:
	cX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if cX != 0 {
		ep = aO
		y = cX
		eq = aP
		er = aN
		goto bv
	}
	cY = cX
	goto bD
bE:
	ig = *(*int32)(unsafe.Add(a, uint32(c)+228))
	c1 = aO
	bY = cY
	bZ = aP
	b0 = aN
	aQ = ig
	cn = cm
	goto l
bF:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if cZ != 0 {
		goto dg
	}
	et = cZ
dh:
	eu = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = eu
	ev = eu
	ew = et
	ex = bW
	goto bG
dg:
	bX = cZ
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(bX)+28)))
	ij = ii & 65523
	*(*uint16)(unsafe.Add(a, uint32(bX)+28)) = uint16(ij)
	c0 = *(*int32)(unsafe.Add(a, uint32(bX)+40))
	if c0 != 0 {
		bX = c0
		goto di
	}
	et = c0
	goto dh
bH:
	il = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b1 = il
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1909(m, aQ, b1)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		h = b1
		i = d
		j = bY
		k = bZ
		l = r
		n = b0
		o = aQ
		q = cn
		p = 17
		goto a
	}
	goto bK
bM:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+232))
	b2 = base.B2i32(eA == 0)
	w = eA
	goto bN
bO:
	if b2 != 0 {
		eF = b2
		av = aR
		goto bW
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+44)))
	iq = base.B2i32(eB == 0)
	if eB == 0 {
		aw = iq
		Q = w
		R = aR
		A = r
		goto e
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(w)+43)))
	b3 = ir
	goto bP
bQ:
	if b3 != 0 {
		c2 = b3
		c3 = aR
		goto bU
	}
	eC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	it = *(*int32)(unsafe.Add(a, uint32(eC)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+56))
	b4 = iu
	b5 = eC
	goto bR
bS:
	eD = 1
	m.StepsLeft = b - 1
	iw = m.T0[b4].(func(*base.Module, int32, int32, int32, int32) int32)(m, b5, 0, eD, 9)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == eD {
		h = b4
		i = d
		j = w
		k = b5
		l = r
		n = at
		o = au
		q = az
		p = 18
		goto a
	}
	eE = iw
	goto bT
bV:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+104)) = c4
	*(*uint8)(unsafe.Add(a, uint32(w)+44)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(w)+47)) = uint8(c4)
	aw = c2
	Q = w
	R = c3
	A = r
	goto e
bX:
	eG = base.B2i32(d == 0)
	if d == 0 {
		aw = eG
		Q = w
		R = av
		A = r
		goto e
	}
	if r != 0 {
		aw = eG
		Q = w
		R = av
		A = r
		goto e
	}
	eH = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eJ = base.B2i32(uint32(eI) <= uint32(b6))
	if uint32(eI) <= uint32(b6) {
		aw = eJ
		Q = b6
		R = av
		A = eH
		goto e
	}
	c5 = eJ
	b7 = b6
	c6 = eH
	goto bY
bZ:
	m.StepsLeft = b - 1
	iB = Fn1762(m, c, b7)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		h = c5
		i = d
		j = b7
		k = av
		l = c6
		n = at
		o = au
		q = az
		p = 19
		goto a
	}
	eK = iB
	goto b0
b1:
	aS = aw
	goto b2
b3:
	if aS != 0 {
		ca = aS
		cb = Q
		cc = R
		Z = A
		goto h
	}
	if A != 0 {
		ca = aS
		cb = Q
		cc = R
		Z = A
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	b8 = base.B2i32(eM == 0)
	aT = eL
	aU = eM
	goto b4
b5:
	if b8 != 0 {
		eP = b8
		eQ = A
		goto cb
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aU)+40))
	b9 = iG
	goto b6
b7:
	m.StepsLeft = b - 1
	iI = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, aT, 22, 0)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		h = b9
		i = d
		j = aT
		k = aU
		l = A
		n = at
		o = au
		q = az
		p = 20
		goto a
	}
	aV = iI
	goto b8
b9:
	eN = base.B2i32(aV != 12)
	if aV != 12 {
		ca = eN
		cb = aT
		cc = aU
		Z = aV
		goto h
	}
	eO = eN
	goto ca
cc:
	eR = eQ
	goto cd
ce:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	c7 = iN
	cd = 0
	goto cf
cg:
	if c7 != 0 {
		ax = cd
		goto g
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+232))
	ce = base.B2i32(eS == 0)
	G = eS
	goto ch
ci:
	if ce != 0 {
		eX = ce
		eY = d
		eZ = cd
		e0 = at
		goto co
	}
	c8 = 0
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+43)))
	if iQ == c8 {
		ax = c8
		goto g
	}
	iR = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+43)) = uint8(iR)
	eT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(eT)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+56))
	iU = int32(*(*int16)(unsafe.Add(a, uint32(G)+40)))
	cf = eT
	cg = iU + 3
	aW = c8
	ch = iT
	goto cj
ck:
	eU = 1
	m.StepsLeft = b - 1
	iW = m.T0[ch].(func(*base.Module, int32, int32, int32, int32) int32)(m, cf, cg, eU, 6)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == eU {
		h = cf
		i = cg
		j = aW
		k = G
		l = Z
		n = ch
		o = au
		q = az
		p = 21
		goto a
	}
	c9 = iW
	goto cl
cm:
	if c9 != 0 {
		goto dj
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+43)))
	if eV != 0 {
		ax = aW
		goto g
	}
	eW = eV
	goto cn
dj:
	iZ = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+43)) = uint8(iZ)
	ax = aW
	goto g
cp:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	i1 = *(*int32)(unsafe.Add(a, uint32(e1)))
	ci = i1
	da = e1
	goto cq
cr:
	if ci != 0 {
		i3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
		db = i3
		cj = 0
		goto cs
	}
	de = 0
	goto m
ct:
	if db != 0 {
		dd = cj
		goto cx
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ci)+32))
	dc = i5
	goto cu
cv:
	e2 = 1
	m.StepsLeft = b - 1
	i7 = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, da, e2)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == e2 {
		h = dc
		i = db
		j = cj
		k = da
		l = Z
		n = e0
		o = au
		q = az
		p = 22
		goto a
	}
	e3 = i7
	goto cw
cy:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if ja == 5 {
		de = dd
		goto m
	}
	jb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(jb)
	goto cz
cA:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(jd)
	goto cB
cC:
	e5 = ax
	goto cF
cD:
	e4 = Z
	goto cE
cH:
	m.G0 = aA + 16
	m.StepsLeft = b
	return e6
}
func Fn2549(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, y, D, a0, q, d, ab, E, a1, F, a2, ac, ad, G, a3 int64
	var h, ae, c, H, af, ag, I, a4, i, ah, J, ai, aj, K, a5, j int64
	var ak, L, N, a6, k, O int64
	var a7, al, a8, am, P, an, a9, ao, r, ap, ba, aq, bb, ar, Q, as int32
	var bc, at, s, au, bd, av, be, aw, R, ax, bf, ay, az, bg, z, aA int32
	var S, l, t, aB, bh, aC, bi, aD, T, aE, bj, aF, bk, e, aG, bl int32
	var bm, U, A, aH, V, n, u, aI, bn, aJ, bo, aK, W, aL, bp, aM int32
	var bq, f, aN, br, v, B, aO, X, o, w, aP, bs, aQ, bt, aR, Y int32
	var aS, bu, aT, bv, g, aU, bw, Z, x, aV, bx, aW, by, aX, aa, aY int32
	var bz, aZ int32
	p = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a7 != 179 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al == a8 {
		y = 1
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if am < 2 {
		goto g
	}
	P = l0 + 12
	an = am - 1
	C = 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if al == a9 {
		y = int64(1) << (uint(C) % 64)
		goto h
	}
	ao = an - 1
	if ao != 0 {
		P = P + 4
		an = ao
		C = C + 1
		goto s
	}
g:
	y = 0
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto t
	}
	d = y
u:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s != 0 {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if az&4096 != 0 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z == 0 {
		c = d
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if aA <= 0 {
		c = d
		goto a
	}
	S = 0
	l = aA
	ac = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(z+8+S<<4)))
	if t == 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bh != 168 {
		goto i
	}
	if aB&32 != 0 {
		goto i
	}
	ad = 1
	aC = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aC == bi {
		e = l
		h = ad
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aD < 2 {
		goto z
	}
	T = l0 + 12
	aE = aD - 1
	G = ad
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	if aC == bj {
		goto B
	}
	aF = aE - 1
	if aF != 0 {
		T = T + 4
		aE = aF
		G = G + 1
		goto A
	}
	e = l
	h = 0
b:
	ae = h | ac
	aG = S + 1
	if aG < e {
		S = aG
		l = e
		ac = ae
		goto x
	}
	c = ae | d
a:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bl - 169 {
	case 0, 3:
		goto C
	default:
		O = c
	}
j:
	m.StepsLeft = b
	return O
t:
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ba != 168 {
		goto k
	}
	if ap&32 != 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aq == bb {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ar < 2 {
		q = p
		goto f
	}
	Q = l0 + 12
	as = ar - 1
	D = 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aq == bc {
		goto F
	}
	at = as - 1
	if at != 0 {
		Q = Q + 4
		as = at
		D = D + 1
		goto E
	}
	q = p
f:
	d = q | y
	goto u
k:
	if ap&8454144 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	a0 = Fn2549(m, l0, r)
	a = m.M
	b = m.StepsLeft
	q = a0
	goto f
D:
	q = 1
	goto f
F:
	q = int64(1) << (uint(D) % 64)
	goto f
G:
	q = p
	goto f
v:
	au = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bd != 168 {
		goto l
	}
	if au&32 != 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)+28))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av == be {
		goto H
	}
	ab = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aw < 2 {
		F = ab
		goto m
	}
	R = l0 + 12
	ax = aw - 1
	E = 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	if av == bf {
		goto J
	}
	ay = ax - 1
	if ay != 0 {
		R = R + 4
		ax = ay
		E = E + 1
		goto I
	}
	F = ab
m:
	c = F | d
	goto a
l:
	if au&8454144 != 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	a1 = Fn2549(m, l0, s)
	a = m.M
	b = m.StepsLeft
	F = a1
	goto m
H:
	c = d | 1
	goto a
J:
	c = int64(1)<<(uint(E)%64) | d
	goto a
w:
	if az&64 != 0 {
		goto K
	}
L:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	a2 = Fn2563(m, l0, bg)
	a = m.M
	b = m.StepsLeft
	c = a2 | d
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto L
y:
	e = l
	h = 0
	goto b
i:
	if aB&8454144 != 0 {
		e = l
		h = 0
		goto b
	}
	m.StepsLeft = b - 1
	a3 = Fn2549(m, l0, t)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	e = bk
	h = a3
	goto b
z:
	e = l
	h = 0
	goto b
B:
	e = l
	h = int64(1) << (uint(G) % 64)
	goto b
C:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if bm&1 == 0 {
		O = c
		goto j
	}
	H = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	A = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if A == 0 {
		goto M
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if aH <= 0 {
		v = U
		J = p
		goto n
	}
	V = 0
	n = aH
	af = p
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(A+8+V<<4)))
	if u == 0 {
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bn != 168 {
		goto o
	}
	if aI&32 != 0 {
		goto o
	}
	ag = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aJ == bo {
		f = n
		i = ag
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aK < 2 {
		goto P
	}
	W = l0 + 12
	aL = aK - 1
	I = ag
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if aJ == bp {
		goto R
	}
	aM = aL - 1
	if aM != 0 {
		W = W + 4
		aL = aM
		I = I + 1
		goto Q
	}
	f = n
	i = 0
c:
	ah = i | af
	aN = V + 1
	if aN < f {
		V = aN
		n = f
		af = ah
		goto N
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	v = br
	J = ah
n:
	B = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if B == 0 {
		Z = v
		L = H
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if aO <= 0 {
		Z = v
		L = H
		goto p
	}
	X = 0
	o = aO
	ai = H
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(B+8+X<<4)))
	if w == 0 {
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bs != 168 {
		goto q
	}
	if aP&32 != 0 {
		goto q
	}
	aj = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aQ == bt {
		g = o
		j = aj
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aR < 2 {
		goto U
	}
	Y = l0 + 12
	aS = aR - 1
	K = aj
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aQ == bu {
		goto W
	}
	aT = aS - 1
	if aT != 0 {
		Y = Y + 4
		aS = aT
		K = K + 1
		goto V
	}
	g = o
	j = 0
d:
	ak = j | ai
	aU = X + 1
	if aU < g {
		X = aU
		o = g
		ai = ak
		goto S
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Z = bw
	L = ak
p:
	x = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if x == 0 {
		k = 0
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bx != 168 {
		goto r
	}
	if aV&32 != 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)+28))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aW == by {
		k = 1
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aX < 2 {
		k = 0
		goto e
	}
	aa = l0 + 12
	aY = aX - 1
	N = 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aW == bz {
		k = int64(1) << (uint(N) % 64)
		goto e
	}
	aZ = aY - 1
	if aZ != 0 {
		aa = aa + 4
		aY = aZ
		N = N + 1
		goto X
	}
	k = 0
e:
	O = k | (L | J) | c
	goto j
M:
	v = U
	J = p
	goto n
O:
	f = n
	i = 0
	goto c
o:
	if aI&8454144 != 0 {
		f = n
		i = 0
		goto c
	}
	m.StepsLeft = b - 1
	a4 = Fn2549(m, l0, u)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	f = bq
	i = a4
	goto c
P:
	f = n
	i = 0
	goto c
R:
	f = n
	i = int64(1) << (uint(I) % 64)
	goto c
T:
	g = o
	j = 0
	goto d
q:
	if aP&8454144 != 0 {
		g = o
		j = 0
		goto d
	}
	m.StepsLeft = b - 1
	a5 = Fn2549(m, l0, w)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	g = bv
	j = a5
	goto d
U:
	g = o
	j = 0
	goto d
W:
	g = o
	j = int64(1) << (uint(K) % 64)
	goto d
r:
	if aV&8454144 != 0 {
		k = 0
		goto e
	}
	m.StepsLeft = b - 1
	a6 = Fn2549(m, l0, x)
	a = m.M
	b = m.StepsLeft
	k = a6
	goto e
}
func Fn2563(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, H, I, ap, Q, j, y, aq, bm, ar, bn, as, R, at, bo int32
	var au, bp, e, av, J, aw, S, k, z, ax, bq, ay, br, az, T, aA int32
	var bs, aB, bt, f, aC, K, aD, U, l, A, aE, bu, aF, bv, aG, V int32
	var aH, bw, aI, bx, g, aJ, B, aK, by, aL, bz, aM, W, aN, bA, aO int32
	var C, aP, bB, aQ, bC, aR, X, aS, bD, aT, bE, Y, w, aU, bF, bG int32
	var bH, c, D, aV, bI, aW, bJ, aX, Z, aY, bK, aZ, bL, n, a0, L int32
	var a1, aa, o, E, a2, bM, a3, bN, a4, ab, a5, bO, a6, bP, h, a7 int32
	var a8, bQ, a9 int32
	var N, ba, bb, ac, bR, p, bc, ad, x, bd, be, ae, bS, q, bf, af int64
	var bg, bh, ag, bT, r, bi, ah, ai, bU, s, aj, bV, t, ak, al, bW int64
	var am, O, an, bX, u, F, bj, bk, ao, bY, v, bl, G, P int64
	if l1 == 0 {
		goto t
	}
	i = l0 + 12
	d = l1
	N = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == 0 {
		ad = N
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if ap <= 0 {
		ad = N
		goto i
	}
	Q = 0
	j = ap
	ba = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(I+8+Q<<4)))
	if y == 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bm != 168 {
		goto j
	}
	if aq&32 != 0 {
		goto j
	}
	bb = 1
	ar = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar == bn {
		e = j
		p = bb
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as < 2 {
		goto x
	}
	R = i
	at = as - 1
	ac = bb
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if ar == bo {
		goto z
	}
	au = at - 1
	if au != 0 {
		R = R + 4
		at = au
		ac = ac + 1
		goto y
	}
	e = j
	p = 0
a:
	bc = p | ba
	av = Q + 1
	if av < e {
		Q = av
		j = e
		ba = bc
		goto v
	}
	ad = bc | N
i:
	x = 0
	J = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if J == 0 {
		af = x
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if aw <= 0 {
		af = x
		goto k
	}
	S = 0
	k = aw
	bd = x
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(J+8+S<<4)))
	if z == 0 {
		goto B
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bq != 168 {
		goto l
	}
	if ax&32 != 0 {
		goto l
	}
	be = 1
	ay = *(*int32)(unsafe.Add(a, uint32(z)+28))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ay == br {
		f = k
		q = be
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if az < 2 {
		goto C
	}
	T = i
	aA = az - 1
	ae = be
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if ay == bs {
		goto E
	}
	aB = aA - 1
	if aB != 0 {
		T = T + 4
		aA = aB
		ae = ae + 1
		goto D
	}
	f = k
	q = 0
b:
	bf = q | bd
	aC = S + 1
	if aC < f {
		S = aC
		k = f
		bd = bf
		goto A
	}
	af = bf
k:
	K = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if K == 0 {
		ah = x
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	if aD <= 0 {
		ah = x
		goto m
	}
	U = 0
	l = aD
	bg = x
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(K+8+U<<4)))
	if A == 0 {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bu != 168 {
		goto n
	}
	if aE&32 != 0 {
		goto n
	}
	bh = 1
	aF = *(*int32)(unsafe.Add(a, uint32(A)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aF == bv {
		g = l
		r = bh
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aG < 2 {
		goto H
	}
	V = i
	aH = aG - 1
	ag = bh
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if aF == bw {
		goto J
	}
	aI = aH - 1
	if aI != 0 {
		V = V + 4
		aH = aI
		ag = ag + 1
		goto I
	}
	g = l
	r = 0
c:
	bi = r | bg
	aJ = U + 1
	if aJ < g {
		U = aJ
		l = g
		bg = bi
		goto F
	}
	ah = bi
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if B == 0 {
		s = 0
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if by != 168 {
		goto o
	}
	if aK&32 != 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aL == bz {
		s = 1
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aM < 2 {
		s = 0
		goto d
	}
	W = i
	aN = aM - 1
	ai = 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W)))
	if aL == bA {
		s = int64(1) << (uint(ai) % 64)
		goto d
	}
	aO = aN - 1
	if aO != 0 {
		W = W + 4
		aN = aO
		ai = ai + 1
		goto K
	}
	s = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if C == 0 {
		t = 0
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bB != 168 {
		goto p
	}
	if aP&32 != 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aQ == bC {
		t = 1
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aR < 2 {
		t = 0
		goto e
	}
	X = i
	aS = aR - 1
	aj = 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	if aQ == bD {
		t = int64(1) << (uint(aj) % 64)
		goto e
	}
	aT = aS - 1
	if aT != 0 {
		X = X + 4
		aS = aT
		aj = aj + 1
		goto L
	}
	t = 0
e:
	ak = t | (af | ad | ah | s)
	if H == 0 {
		P = ak
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if bE <= 0 {
		P = ak
		goto q
	}
	Y = 0
	al = ak
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = H + 8 + Y*48
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(w)+13)))
	if aU&4 != 0 {
		goto N
	}
	c = aU
	am = al
O:
	if c&2048 == 0 {
		goto P
	}
	a0 = c
	F = am
Q:
	if a0&8 == 0 {
		G = F
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if L == 0 {
		G = F
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a1 <= 0 {
		G = F
		goto h
	}
	aa = 0
	o = a1
	bj = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(L+8+aa<<4)))
	if E == 0 {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bM != 168 {
		goto r
	}
	if a2&32 != 0 {
		goto r
	}
	bk = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a3 == bN {
		h = o
		v = bk
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a4 < 2 {
		goto T
	}
	ab = i
	a5 = a4 - 1
	ao = bk
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a3 == bO {
		goto V
	}
	a6 = a5 - 1
	if a6 != 0 {
		ab = ab + 4
		a5 = a6
		ao = ao + 1
		goto U
	}
	h = o
	v = 0
f:
	bl = v | bj
	a7 = aa + 1
	if a7 < h {
		aa = a7
		o = h
		bj = bl
		goto R
	}
	G = bl | F
h:
	a8 = Y + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if a8 < bQ {
		Y = a8
		al = G
		goto M
	}
	P = G
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if a9 != 0 {
		d = a9
		N = P
		goto u
	}
	m.StepsLeft = b
	return P
t:
	m.StepsLeft = b
	return 0
w:
	e = j
	p = 0
	goto a
j:
	if aq&8454144 != 0 {
		e = j
		p = 0
		goto a
	}
	m.StepsLeft = b - 1
	bR = Fn2549(m, l0, y)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	e = bp
	p = bR
	goto a
x:
	e = j
	p = 0
	goto a
z:
	e = j
	p = int64(1) << (uint(ac) % 64)
	goto a
B:
	f = k
	q = 0
	goto b
l:
	if ax&8454144 != 0 {
		f = k
		q = 0
		goto b
	}
	m.StepsLeft = b - 1
	bS = Fn2549(m, l0, z)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	f = bt
	q = bS
	goto b
C:
	f = k
	q = 0
	goto b
E:
	f = k
	q = int64(1) << (uint(ae) % 64)
	goto b
G:
	g = l
	r = 0
	goto c
n:
	if aE&8454144 != 0 {
		g = l
		r = 0
		goto c
	}
	m.StepsLeft = b - 1
	bT = Fn2549(m, l0, A)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	g = bx
	r = bT
	goto c
H:
	g = l
	r = 0
	goto c
J:
	g = l
	r = int64(1) << (uint(ag) % 64)
	goto c
o:
	if aK&8454144 != 0 {
		s = 0
		goto d
	}
	m.StepsLeft = b - 1
	bU = Fn2549(m, l0, B)
	a = m.M
	b = m.StepsLeft
	s = bU
	goto d
p:
	if aP&8454144 != 0 {
		t = 0
		goto e
	}
	m.StepsLeft = b - 1
	bV = Fn2549(m, l0, C)
	a = m.M
	b = m.StepsLeft
	t = bV
	goto e
N:
	bF = *(*int32)(unsafe.Add(a, uint32(w)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.StepsLeft = b - 1
	bW = Fn2563(m, l0, bG)
	a = m.M
	b = m.StepsLeft
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(w)+13)))
	c = bH
	am = bW | al
	goto O
P:
	O = 0
	D = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if D == 0 {
		n = c
		u = O
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bI != 168 {
		goto s
	}
	if aV&32 != 0 {
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aW == bJ {
		goto W
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aX < 2 {
		n = c
		u = O
		goto g
	}
	Z = i
	aY = aX - 1
	an = 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aW == bK {
		goto Y
	}
	aZ = aY - 1
	if aZ != 0 {
		Z = Z + 4
		aY = aZ
		an = an + 1
		goto X
	}
	n = c
	u = O
g:
	a0 = n
	F = u | am
	goto Q
s:
	if aV&8454144 != 0 {
		n = c
		u = O
		goto g
	}
	m.StepsLeft = b - 1
	bX = Fn2549(m, l0, D)
	a = m.M
	b = m.StepsLeft
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(w)+13)))
	n = bL
	u = bX
	goto g
W:
	n = c
	u = 1
	goto g
Y:
	n = c
	u = int64(1) << (uint(an) % 64)
	goto g
S:
	h = o
	v = 0
	goto f
r:
	if a2&8454144 != 0 {
		h = o
		v = 0
		goto f
	}
	m.StepsLeft = b - 1
	bY = Fn2549(m, l0, E)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	h = bP
	v = bY
	goto f
T:
	h = o
	v = 0
	goto f
V:
	h = o
	v = int64(1) << (uint(ao) % 64)
	goto f
}
func Fn2842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, iF, iG, iH, iI, iJ, E, iK, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var fc, b1, fd, dZ, fe, d0, ff, fg, fh, iT, iU, iV, iW, iX, iY, iZ int32
	var fi, i0, i1, fj, d1, d2, i2, fk, aO, af, aP, aQ, fl, Q, fm, fn int32
	var aR, aS, i3, fo, fp, aT, aU, ag, i4, fq, b2, fr, fs, ft, fu, fv int32
	var aV, ah, aW, aX, fw, R, fx, fy, aY, aZ, i5, fz, fA, a0, a1, ai int32
	var i6, fB, b3, fC, fD, fE, fF, fG, a2, aj, a3, a4, fH, S, fI, fJ int32
	var a5, a6, i7, fK, fL, a7, a8, ak, i8, fM, b4, fN, fO, fP, fQ, fR int32
	var a9, al, ba, bb, fS, T, fT, fU, bc, bd, i9, fV, fW, be, bf, am int32
	var ja, fX, b5, fY, fZ, f0, f1, f2, bg, an, bh, bi, f3, U, f4, f5 int32
	var bj, bk, jb, f6, f7, bl, bm, ao, jc, f8, b6, f9, ga, gb, gc, gd int32
	var i, ap, bn, h, ge, V, gf, gg, k, g, jd, gh, gi, bo, bp, aq int32
	var je, gj, b7, gk, gl, gm, gn, gp, ar, bq, gq, W, gr, gs, jf, gt int32
	var gu, br, bs, as, jg, gv, b8, gw, gx, gy, gz, gA, at, j, gB, X int32
	var gC, gD, jh, gE, gF, bt, bu, au, ji, gG, b9, gH, gI, gJ, gK, gL int32
	var bv, gM, N, gN, gO, jj, gP, gQ, av, aw, ax, jk, bw, jl, gR, jm int32
	var jn, jo, jp, jq, jr, js, bx, jt, ju, jv, jw, jx, jy, jz, gS, jA int32
	var jB, jC, gT, gU, jD, jE, jF, jG, jH, jI, jJ, jK, jL, gV, jM, jN int32
	var jO, jP, jQ, d3, jR, ca, jS, jT, gW, d4, jU, ay, gX, d5, d6, jV int32
	var d7, gY, jW, gZ, g0, d8, d9, ea, jX, g1, eb, cb, az, aA, jY, by int32
	var jZ, j0, j1, j2, j3, j4, j5, j6, bz, j7, j8, j9, ka, kb, kc, kd int32
	var g2, ke, kf, kg, g3, g4, kh, ki, kj, kk, kl, km, kn, ko, kp, g5 int32
	var kq, kr, ks, kt, ku, ec, g6, kv, cc, kw, kx, g7, ed, ky, O, kz int32
	var cd, ee, bA, ce, kA, kB, g8, kC, cf, kD, kE, kF, cg, kG, g9, ha int32
	var ch, ci, cj, ck, cl, cm, kH, hb, P, hc, hd, aB, aC, kI, ef, aD int32
	var cn, eg, kJ, eh, he, kK, kL, hf, ei, ej, ek, kM, hg, kN, kO, hh int32
	var co, aE, kP, aF, aG, kQ, kR, kS, Y, kT, kU, cp, kV, kW, kX, kY int32
	var cq, kZ, k0, k1, k2, k3, hi, cr, cs, ct, cu, cv, cw, k4, hj, D int32
	var el, em, en, eo, k5, cx, k6, hk, k7, k8, k9, la, ep, lb, Z, hl int32
	var hm, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, lc, cI, hn, y, aa int32
	var ho, eq, er, es, et, ab, ld, hp, cJ, cK, le, hq, lf, lg, lh, hr int32
	var hs, bB, li, cL, eu, lj, lk, ht, bC, ll, lm, ln, lo, cM, hu, hv int32
	var hw, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, lp, cX, hx, z, G int32
	var hy, ev, ew, ex, ey, H, lq, hz, cY, cZ, lr, hA, ls, lt, lu, hB int32
	var hC, bD, lv, aH, bE, lw, lx, hD, bF, ly, lz, lA, lB, hE, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, lC, bG, hF, A, ac, hG, ez, eA int32
	var da, db, ad, lD, hH, dc, dd, lE, hI, lF, lG, lH, hJ, hK, aI, lI int32
	var de, eB, hL, hM, eC, lJ, lK, hN, bH, lL, lM, lN, lO, eD, hO, df int32
	var bI, aJ, bJ, aK, bK, bL, bM, bN, bO, aL, lP, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, lQ, dq, hP, B, I, hQ, eE, eF, eG, eH, J int32
	var lR, hR, dr, ds, lS, hS, lT, lU, lV, hT, hU, bP, lW, aM, bQ, lX int32
	var lY, hV, bR, lZ, l4, l5, l6, hW, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, l7, dD, hX, C, K, hY, eI, eJ, eK, eL, L, l8, hZ, dE int32
	var dF, l9, h0, ma, mb, mc, h1, h2, bS, md, aN, bT, me, mf, h3, bU int32
	var mg, mh, mi, mj, h4, eM, dG, eN, dH, eO, dI, eP, eQ, eR, dJ, mk int32
	var dK, dL, dM, dN, ml, h5, h6, f, c, d, e, mm, h7, h8, h9, ia int32
	var mn, ib, ic, mo, n, o, p, q, r, s, t, u, v, w, mp, mq int32
	var mr, ms, mt, mu, F, mv, mw, mx int32
	var my, id, bV, bW, bX, bY, bZ, l, ie, ig, mz, mA, eS, ih, ii, mB int64
	var mC, eT, mD, ij, dO, mE, ik, eU, il, mF, mG, eV, dP, im, in, dQ int64
	var io, eW, mH, mI, eX, dR, ip, iq, dS, ir, eY, mJ, mK, eZ, dT, is int64
	var it, dU, iu, e0, iv, mL, mM, e1, b0, dV, iw, ix, dW, iy, e2, mN int64
	var mO, e3, dX, iz, iA, dY, iB, e4, mP, mQ, e5, e6, x int64
	var e7, e8, e9, fa, iC, fb, iD, iE float64
	_, _, _, _, _ = lo, lB, lO, l6, mj
	ae = 0
	iF = m.G1
	if iF == 2 {
		goto D
	}
	fc = l0
	b1 = l1
	fd = l2
	dZ = l3
	fe = ae
	d0 = ae
	ff = ae
	fg = ae
	fh = ae
	id = 0
E:
	iT = m.G1
	if iT == 2 {
		goto F
	}
	fi = ae
G:
	i0 = m.G1
	if i0 == 0 {
		goto H
	}
	d1 = fe
	d2 = fh
I:
	i2 = m.G1
	if i2 == 0 {
		goto J
	}
	fk = d0
K:
	aO = fc
	af = b1
	aP = fd
	aQ = dZ
	fl = d1
	Q = fk
	fm = ff
	fn = fg
	aR = fi
	aS = d2
	bV = id
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = m.G1
	if i3 == 0 {
		goto M
	}
	aT = fl
	aU = fm
	ag = fn
N:
	i4 = m.G1
	if i4 == 0 {
		goto O
	}
	ft = aT
	fu = Q
	fv = aU
P:
	aV = aO
	ah = af
	aW = aP
	aX = aQ
	fw = ft
	R = fu
	fx = fv
	fy = ag
	aY = aR
	aZ = aS
	bW = bV
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = m.G1
	if i5 == 0 {
		goto R
	}
	a0 = fw
	a1 = fx
	ai = fy
S:
	i6 = m.G1
	if i6 == 0 {
		goto T
	}
	fE = a0
	fF = R
	fG = a1
U:
	a2 = aV
	aj = ah
	a3 = aW
	a4 = aX
	fH = fE
	S = fF
	fI = fG
	fJ = ai
	a5 = aY
	a6 = aZ
	bX = bW
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = m.G1
	if i7 == 0 {
		goto W
	}
	a7 = fH
	a8 = fI
	ak = fJ
X:
	i8 = m.G1
	if i8 == 0 {
		goto Y
	}
	fP = a7
	fQ = S
	fR = a8
Z:
	a9 = a2
	al = aj
	ba = a3
	bb = a4
	fS = fP
	T = fQ
	fT = fR
	fU = ak
	bc = a5
	bd = a6
	bY = bX
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = m.G1
	if i9 == 0 {
		goto ab
	}
	be = fS
	bf = fT
	am = fU
ac:
	ja = m.G1
	if ja == 0 {
		goto ad
	}
	f0 = be
	f1 = T
	f2 = bf
ae:
	bg = a9
	an = al
	bh = ba
	bi = bb
	f3 = f0
	U = f1
	f4 = f2
	f5 = am
	bj = bc
	bk = bd
	bZ = bY
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = m.G1
	if jb == 0 {
		goto ag
	}
	bl = f3
	bm = f4
	ao = f5
ah:
	jc = m.G1
	if jc == 0 {
		goto ai
	}
	gb = bl
	gc = U
	gd = bm
aj:
	i = bg
	ap = an
	bn = bh
	h = bi
	ge = gb
	V = gc
	gf = gd
	gg = ao
	k = bj
	g = bk
	l = bZ
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = m.G1
	if jd == 0 {
		goto al
	}
	bo = ge
	bp = gf
	aq = gg
am:
	je = m.G1
	if je == 0 {
		goto an
	}
	gm = bo
	gn = V
	gp = bp
ao:
	ar = ap
	bq = bn
	gq = gm
	W = gn
	gr = gp
	gs = aq
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = m.G1
	if jf == 0 {
		goto aq
	}
	br = gq
	bs = gr
	as = gs
ar:
	jg = m.G1
	if jg == 0 {
		goto as
	}
	gy = br
	gz = W
	gA = bs
at:
	at = ar
	j = bq
	gB = gy
	X = gz
	gC = gA
	gD = as
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = m.G1
	if jh == 0 {
		goto av
	}
	bt = gB
	bu = gC
	au = gD
aw:
	ji = m.G1
	if ji == 0 {
		goto ax
	}
	gJ = bt
	gK = X
	gL = bu
ay:
	bv = at
	gM = gJ
	N = gK
	gN = gL
	gO = au
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = m.G1
	if jj == 0 {
		goto aA
	}
	av = gM
	aw = gN
	ax = gO
aB:
	jk = m.G1
	if jk == 0 {
		goto aC
	}
	bw = bv
aD:
	jl = m.G1
	gR = 0
	if base.B2i32(jl == gR)|base.B2i32(k == gR) != 0 {
		goto aE
	}
	ca = av
aF:
	jS = m.G1
	if jS == 0 {
		goto aG
	}
	d5 = bw
	d6 = ca
aH:
	jV = m.G1
	if jV == 0 {
		goto aI
	}
	gZ = d6
	g0 = aw
aJ:
	d8 = d5
	d9 = gZ
	ea = g0
aK:
	jX = m.G1
	if jX == 0 {
		goto aL
	}
	g1 = d8
	eb = d9
	cb = N
	az = ea
	aA = ax
aM:
	jY = m.G1
	if jY != 0 {
		goto aN
	}
	by = 1
aO:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(k == 1) != 0 {
		goto aP
	}
	cc = eb
aQ:
	kw = m.G1
	if kw == 0 {
		goto aR
	}
	cd = by
	ee = j
	bA = cc
	ce = cb
aS:
	kA = m.G1
	if kA == 0 {
		goto aT
	}
	cf = cd
aU:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(k == 2) != 0 {
		goto aV
	}
aW:
	kF = m.G1
	if kF == 0 {
		goto aX
	}
	cg = cf
h:
	kG = m.G1
	if kG == 0 {
		goto aY
	}
	ch = cg
	ci = ee
	cj = bA
	ck = ce
	cl = az
	cm = aA
n:
	kH = m.G1
	if kH == 0 {
		goto aZ
	}
	hb = ch
	P = ci
	hc = cj
	hd = ck
	aB = cl
	aC = cm
a0:
	kI = m.G1
	if kI == 0 {
		goto a1
	}
	aD = hb
	cn = hc
	eg = hd
a2:
	kJ = m.G1
	if kJ == 0 {
		goto a3
	}
	ej = cn
	ek = eg
a4:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(k == 3) != 0 {
		goto a5
	}
	hh = ek
a6:
	co = ej
	aE = hh
i:
	kP = m.G1
	if kP == 0 {
		goto a7
	}
	aF = P
	aG = co
a8:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(k == 4) != 0 {
		goto a9
	}
	Y = aE
ba:
	kT = m.G1
	if kT == 0 {
		goto bb
	}
	cp = aD
bc:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(k == 5) != 0 {
		goto bd
	}
be:
	kX = m.G1
	if kX == 0 {
		goto bf
	}
	cq = cp
bg:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(k == 6) != 0 {
		goto bh
	}
bi:
	k1 = m.G1
	if k1 == 0 {
		goto bj
	}
	cr = cq
	cs = aF
	ct = aG
	cu = Y
	cv = aB
	cw = aC
o:
	k4 = m.G1
	if k4 == 0 {
		goto bk
	}
	hj = cr
	D = cs
	el = ct
	em = cu
	en = cv
	eo = cw
bl:
	k5 = m.G1
	if k5 == 0 {
		goto bm
	}
	cx = hj
	dO = l
bn:
	k6 = m.G1
	if cx != 0 {
		goto bo
	}
	hk = 1
bp:
	if hk != 0 {
		goto bq
	}
	eU = dO
br:
	la = m.G1
	if la == 0 {
		goto bs
	}
	cy = i
	cz = cx
	cA = D
	cB = h
	cC = el
	cD = em
	cE = en
	cF = eo
	cG = k
	cH = g
	dP = eU
p:
	lc = m.G1
	if lc == 0 {
		goto bt
	}
	cI = cy
	hn = cz
	y = cA
	aa = cB
	ho = cC
	eq = cD
	er = cE
	es = cF
	et = cG
	ab = cH
	im = dP
bu:
	ld = m.G1
	if ld == 0 {
		goto bv
	}
	cJ = hn
	cK = ho
	dQ = im
bw:
	le = m.G1
	if cJ != 0 {
		goto bx
	}
	hq = 1
by:
	if hq != 0 {
		goto bz
	}
	bB = cK
	eW = dQ
bA:
	li = m.G1
	if li == 0 {
		goto bB
	}
	cN = cI
	cO = cJ
	cP = y
	cQ = aa
	cR = bB
	cS = eq
	cT = er
	cU = es
	cV = et
	cW = ab
	dR = eW
q:
	lp = m.G1
	if lp == 0 {
		goto bC
	}
	cX = cN
	hx = cO
	z = cP
	G = cQ
	hy = cR
	ev = cS
	ew = cT
	ex = cU
	ey = cV
	H = cW
	ip = dR
bD:
	lq = m.G1
	if lq == 0 {
		goto bE
	}
	cY = hx
	cZ = hy
	dS = ip
bF:
	lr = m.G1
	if cY != 0 {
		goto bG
	}
	hA = 1
bH:
	if hA != 0 {
		goto bI
	}
	bD = cZ
	eY = dS
bJ:
	lv = m.G1
	if lv == 0 {
		goto bK
	}
	c0 = cX
	c1 = cY
	c2 = z
	c3 = G
	c4 = bD
	c5 = ev
	c6 = ew
	c7 = ex
	c8 = ey
	c9 = H
	dT = eY
r:
	lC = m.G1
	if lC == 0 {
		goto bL
	}
	bG = c0
	hF = c1
	A = c2
	ac = c3
	hG = c4
	ez = c5
	eA = c6
	da = c7
	db = c8
	ad = c9
	is = dT
bM:
	lD = m.G1
	if lD == 0 {
		goto bN
	}
	dc = hF
	dd = hG
	dU = is
bO:
	lE = m.G1
	if dc != 0 {
		goto bP
	}
	hI = 1
bQ:
	if hI != 0 {
		goto bR
	}
	aI = dd
	e0 = dU
bS:
	lI = m.G1
	if lI == 0 {
		goto bT
	}
	bI = bG
	aJ = dc
	bJ = A
	aK = ac
	bK = aI
	bL = ez
	bM = eA
	bN = da
	bO = db
	aL = ad
	b0 = e0
c:
	lP = m.G1
	if lP == 0 {
		goto bU
	}
	dg = bI
	dh = aJ
	di = bJ
	dj = aK
	dk = bK
	dl = bL
	dm = bM
	dn = bN
	do = bO
	dp = aL
	dV = b0
s:
	lQ = m.G1
	if lQ == 0 {
		goto bV
	}
	dq = dg
	hP = dh
	B = di
	I = dj
	hQ = dk
	eE = dl
	eF = dm
	eG = dn
	eH = do
	J = dp
	iw = dV
bW:
	lR = m.G1
	if lR == 0 {
		goto bX
	}
	dr = hP
	ds = hQ
	dW = iw
bY:
	lS = m.G1
	if dr != 0 {
		goto bZ
	}
	hS = 1
b0:
	if hS != 0 {
		goto b1
	}
	bP = ds
	e2 = dW
b2:
	lW = m.G1
	if lW == 0 {
		goto b3
	}
	dt = dq
	du = dr
	dv = B
	dw = I
	dx = bP
	dy = eE
	dz = eF
	dA = eG
	dB = eH
	dC = J
	dX = e2
t:
	l7 = m.G1
	if l7 == 0 {
		goto b4
	}
	dD = dt
	hX = du
	C = dv
	K = dw
	hY = dx
	eI = dy
	eJ = dz
	eK = dA
	eL = dB
	L = dC
	iz = dX
b5:
	l8 = m.G1
	if l8 == 0 {
		goto b6
	}
	dE = hX
	dF = hY
	dY = iz
b7:
	l9 = m.G1
	if dE != 0 {
		goto b8
	}
	h0 = 1
b9:
	if h0 != 0 {
		goto ca
	}
	bS = dF
	e4 = dY
cb:
	md = m.G1
	if md == 0 {
		goto cc
	}
	eM = dD
	dG = dE
	eN = C
	dH = K
	eO = bS
	dI = eI
	eP = eJ
	eQ = eK
	eR = eL
	dJ = L
	e6 = e4
u:
	mk = m.G1
	if mk == 0 {
		goto cd
	}
	dK = dG
	dL = dH
	dM = dI
	dN = dJ
j:
	ml = m.G1
	if ml == 0 {
		goto ce
	}
	h5 = dK
	h6 = dM
cf:
	f = h5
	c = dL
	d = h6
	e = dN
a:
	mm = m.G1
	if mm|c == 0 {
		ib = d
		ic = e
		goto cg
	}
	h7 = f
	h8 = c
	h9 = d
	ia = e
ch:
	mn = m.G1
	if mn == 0 {
		goto ci
	}
cj:
	ib = h9
	ic = ia
cg:
	mo = m.G1
	if mo == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 44
	iJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(E)))
	iL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(E)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(E)+20))
	my = *(*int64)(unsafe.Add(a, uint32(E)+24))
	iP = *(*int32)(unsafe.Add(a, uint32(E)+32))
	iQ = *(*int32)(unsafe.Add(a, uint32(E)+36))
	iR = *(*int32)(unsafe.Add(a, uint32(E)+40))
	iS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fc = iK
	b1 = iS
	fd = iL
	dZ = iM
	fe = iN
	d0 = iO
	ff = iP
	fg = iQ
	fh = iR
	id = my
	goto E
b:
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = w
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 4
	mu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = v
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 44
	m.StepsLeft = b
	return 0
F:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	fi = iZ
	goto G
H:
	i1 = m.G0
	fj = i1 - 16
	m.G0 = fj
	d1 = base.B2i32(b1 == 0)
	d2 = fj
	goto I
J:
	if d1 != 0 {
		dK = b1
		dL = dZ
		dM = d0
		dN = d2
		goto j
	}
	fk = 0
	goto K
M:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(af+Q))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[8]))))
	aT = fo
	aU = fp
	ag = base.B2i32(fo != fp)
	goto N
O:
	if ag == 0 {
		goto cl
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[9]))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[9]))))
	fs = base.B2i32(b2 == fr)
	if b2 == fr {
		eM = aO
		dG = af
		eN = aP
		dH = aQ
		eO = fs
		dI = Q
		eP = b2
		eQ = ag
		eR = aR
		dJ = aS
		e6 = bV
		goto u
	}
	ft = fs
	fu = 0
	fv = b2
	goto P
cl:
	fq = base.B2i32(aT == 0)
	if aT == 0 {
		dD = aO
		hX = af
		C = aP
		K = aQ
		hY = fq
		eI = Q
		eJ = aU
		eK = ag
		eL = aR
		L = aS
		iz = bV
		goto b5
	}
	eM = aO
	dG = af
	eN = aP
	dH = aQ
	eO = fq
	dI = Q
	eP = aU
	eQ = ag
	eR = aR
	dJ = aS
	e6 = bV
	goto u
R:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(ah+R))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[10]))))
	a0 = fz
	a1 = fA
	ai = base.B2i32(fz != fA)
	goto S
T:
	if ai == 0 {
		goto cm
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[9]))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[9]))))
	fD = base.B2i32(b3 == fC)
	if b3 == fC {
		dt = aV
		du = ah
		dv = aW
		dw = aX
		dx = fD
		dy = R
		dz = b3
		dA = ai
		dB = aY
		dC = aZ
		dX = bW
		goto t
	}
	fE = fD
	fF = 0
	fG = b3
	goto U
cm:
	fB = base.B2i32(a0 == 0)
	if a0 == 0 {
		dq = aV
		hP = ah
		B = aW
		I = aX
		hQ = fB
		eE = R
		eF = a1
		eG = ai
		eH = aY
		J = aZ
		iw = bW
		goto bW
	}
	dt = aV
	du = ah
	dv = aW
	dw = aX
	dx = fB
	dy = R
	dz = a1
	dA = ai
	dB = aY
	dC = aZ
	dX = bW
	goto t
W:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(aj+S))))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[11]))))
	a7 = fK
	a8 = fL
	ak = base.B2i32(fK != fL)
	goto X
Y:
	if ak == 0 {
		goto cn
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[9]))))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[9]))))
	fO = base.B2i32(b4 == fN)
	if b4 == fN {
		dg = a2
		dh = aj
		di = a3
		dj = a4
		dk = fO
		dl = S
		dm = b4
		dn = ak
		do = a5
		dp = a6
		dV = bX
		goto s
	}
	fP = fO
	fQ = 0
	fR = b4
	goto Z
cn:
	fM = base.B2i32(a7 == 0)
	if a7 == 0 {
		bG = a2
		hF = aj
		A = a3
		ac = a4
		hG = fM
		ez = S
		eA = a8
		da = ak
		db = a5
		ad = a6
		is = bX
		goto bM
	}
	dg = a2
	dh = aj
	di = a3
	dj = a4
	dk = fM
	dl = S
	dm = a8
	dn = ak
	do = a5
	dp = a6
	dV = bX
	goto s
ab:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(al+T))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[12]))))
	be = fV
	bf = fW
	am = base.B2i32(fV != fW)
	goto ac
ad:
	if am == 0 {
		goto co
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[9]))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[9]))))
	fZ = base.B2i32(b5 == fY)
	if b5 == fY {
		c0 = a9
		c1 = al
		c2 = ba
		c3 = bb
		c4 = fZ
		c5 = T
		c6 = b5
		c7 = am
		c8 = bc
		c9 = bd
		dT = bY
		goto r
	}
	f0 = fZ
	f1 = 0
	f2 = b5
	goto ae
co:
	fX = base.B2i32(be == 0)
	if be == 0 {
		cX = a9
		hx = al
		z = ba
		G = bb
		hy = fX
		ev = T
		ew = bf
		ex = am
		ey = bc
		H = bd
		ip = bY
		goto bD
	}
	c0 = a9
	c1 = al
	c2 = ba
	c3 = bb
	c4 = fX
	c5 = T
	c6 = bf
	c7 = am
	c8 = bc
	c9 = bd
	dT = bY
	goto r
ag:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(an+U))))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[13]))))
	bl = f6
	bm = f7
	ao = base.B2i32(f6 != f7)
	goto ah
ai:
	if ao == 0 {
		goto cp
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[9]))))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[9]))))
	ga = base.B2i32(b6 == f9)
	if b6 == f9 {
		cN = bg
		cO = an
		cP = bh
		cQ = bi
		cR = ga
		cS = U
		cT = b6
		cU = ao
		cV = bj
		cW = bk
		dR = bZ
		goto q
	}
	gb = ga
	gc = 0
	gd = b6
	goto aj
cp:
	f8 = base.B2i32(bl == 0)
	if bl == 0 {
		cI = bg
		hn = an
		y = bh
		aa = bi
		ho = f8
		eq = U
		er = bm
		es = ao
		et = bj
		ab = bk
		im = bZ
		goto bu
	}
	cN = bg
	cO = an
	cP = bh
	cQ = bi
	cR = f8
	cS = U
	cT = bm
	cU = ao
	cV = bj
	cW = bk
	dR = bZ
	goto q
al:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ap+V))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[14]))))
	bo = gh
	bp = gi
	aq = base.B2i32(gh != gi)
	goto am
an:
	if aq == 0 {
		goto cq
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[9]))))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[9]))))
	gl = base.B2i32(b7 == gk)
	if b7 == gk {
		cy = i
		cz = ap
		cA = bn
		cB = h
		cC = gl
		cD = V
		cE = b7
		cF = aq
		cG = k
		cH = g
		dP = l
		goto p
	}
	gm = gl
	gn = 0
	gp = b7
	goto ao
cq:
	gj = base.B2i32(bo == 0)
	if bo == 0 {
		hj = ap
		D = bn
		el = gj
		em = V
		en = bp
		eo = aq
		goto bl
	}
	cy = i
	cz = ap
	cA = bn
	cB = h
	cC = gj
	cD = V
	cE = bp
	cF = aq
	cG = k
	cH = g
	dP = l
	goto p
aq:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(ar+W))))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[15]))))
	br = gt
	bs = gu
	as = base.B2i32(gt != gu)
	goto ar
as:
	if as == 0 {
		goto cr
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[9]))))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[9]))))
	gx = base.B2i32(b8 == gw)
	if b8 == gw {
		cr = ar
		cs = bq
		ct = gx
		cu = W
		cv = b8
		cw = as
		goto o
	}
	gy = gx
	gz = 0
	gA = b8
	goto at
cr:
	gv = base.B2i32(br == 0)
	if br == 0 {
		hb = ar
		P = bq
		hc = gv
		hd = W
		aB = bs
		aC = as
		goto a0
	}
	cr = ar
	cs = bq
	ct = gv
	cu = W
	cv = bs
	cw = as
	goto o
av:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(at+X))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[16]))))
	bt = gE
	bu = gF
	au = base.B2i32(gE != gF)
	goto aw
ax:
	if au == 0 {
		goto cs
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[9]))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[9]))))
	gI = base.B2i32(b9 == gH)
	if b9 == gH {
		ch = at
		ci = j
		cj = gI
		ck = X
		cl = b9
		cm = au
		goto n
	}
	gJ = gI
	gK = 0
	gL = b9
	goto ay
cs:
	gG = base.B2i32(bt == 0)
	if bt == 0 {
		g1 = at
		eb = gG
		cb = X
		az = bu
		aA = au
		goto aM
	}
	ch = at
	ci = j
	cj = gG
	ck = X
	cl = bu
	cm = au
	goto n
aA:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bv+N))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[17]))))
	av = gP
	aw = gQ
	ax = base.B2i32(gP != gQ)
	goto aB
aC:
	if ax != 0 {
		d5 = bv
		d6 = av
		goto aH
	}
	if av != 0 {
		d8 = bv
		d9 = av
		ea = aw
		goto aK
	}
	bw = 1
	goto aD
aE:
	jm = m.G1
	if jm == 2 {
		goto ct
	}
	bx = j
cu:
	jt = m.G1
	if jt == 2 {
		goto cv
	}
	gS = 0
cw:
	jA = m.G1
	if jA == 0 {
		goto cx
	}
cy:
	jC = m.G1
	gT = 0
	if base.B2i32(jC == gT)|base.B2i32(gS == gT) != 0 {
		goto cz
	}
cA:
	jE = m.G1
	if jE == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	jR = m.G1
	if jR == 1 {
		n = i
		o = bw
		p = j
		q = h
		r = av
		s = N
		t = aw
		u = ax
		v = g
		x = l
		w = 0
		goto b
	}
	ca = d3
	goto aF
ct:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	bx = js
	goto cu
cC:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = gU
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	gV = 4
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + gV
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = bx
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + gV
	d3 = 0
	goto k
cv:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	gS = jz
	goto cw
cx:
	ie = int64(*(*uint16)(unsafe.Add(a, uint32(bx)+16)))
	if int64(1)<<(uint(ie)%64)&1125899907104772 != 0 {
		goto cy
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ie&63))+uint32(_consts[18]))))
	d3 = jB
	goto k
cz:
	gU = 0
	m.StepsLeft = b - 1
	Fn1829(m, bx, gU)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		goto cC
	}
	goto cA
cB:
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+16)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(jF&63)+uint32(_consts[18]))))
	d3 = jG
	goto k
aG:
	jT = base.B2i32(ca != 1)
	if ca != 1 {
		bI = i
		aJ = bw
		bJ = j
		aK = h
		bK = jT
		bL = N
		bM = aw
		bN = ax
		bO = k
		aL = g
		b0 = l
		goto c
	}
	gW = 0
	ig = 0
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if d4&36 != 0 {
		goto cD
	}
	if d4&8 != 0 {
		goto cE
	}
	if d4&18 == 0 {
		eS = ig
		goto v
	}
	jU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if jU == 0 {
		eS = ig
		goto v
	}
	m.StepsLeft = b - 1
	mA = Fn1668(m, j)
	a = m.M
	b = m.StepsLeft
	eS = mA
v:
	ay = base.I32_wrap_i64(eS)
d:
	if ay < 0 {
		f = bw
		c = h
		d = gW
		e = g
		goto a
	}
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = base.B2i32(ay != gX)
	f = gX
	c = h
	d = gW
	e = g
	goto a
cD:
	mz = *(*int64)(unsafe.Add(a, uint32(j)))
	ay = base.I32_wrap_i64(mz)
	goto d
cE:
	e7 = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(e7, float64(-9.223372036854775e+18)) != 0 {
		goto cF
	}
	if base.F64_gt(e7, float64(9.223372036854775e+18)) != 0 {
		goto cG
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e7))
	goto d
cF:
	ay = 0
	goto d
cG:
	ay = -1
	goto d
aI:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[9]))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[9]))))
	jW = base.B2i32(d7 != gY)
	if d7 != gY {
		dK = d5
		dL = h
		dM = N
		dN = g
		goto j
	}
	gZ = jW
	g0 = d7
	goto aJ
aL:
	bv = d8
	gM = d9
	N = N + 1
	gN = ea
	gO = ax
	goto az
aN:
	by = g1
	goto aO
aP:
	j0 = m.G1
	if j0 == 2 {
		goto cH
	}
	bz = j
cI:
	j7 = m.G1
	if j7 == 2 {
		goto cJ
	}
	g2 = 0
cK:
	ke = m.G1
	if ke == 0 {
		goto cL
	}
cM:
	kg = m.G1
	g3 = 0
	if base.B2i32(kg == g3)|base.B2i32(g2 == g3) != 0 {
		goto cN
	}
cO:
	ki = m.G1
	if ki == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g6 = 1
	kv = m.G1
	if kv == g6 {
		n = i
		o = by
		p = j
		q = h
		r = eb
		s = cb
		t = az
		u = aA
		v = g
		x = l
		w = g6
		goto b
	}
	cc = ec
	goto aQ
cH:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	bz = j6
	goto cI
cQ:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = g4
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	g5 = 4
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + g5
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = bz
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + g5
	ec = 0
	goto l
cJ:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	g2 = kd
	goto cK
cL:
	ih = int64(*(*uint16)(unsafe.Add(a, uint32(bz)+16)))
	if int64(1)<<(uint(ih)%64)&1125899907104772 != 0 {
		goto cM
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ih&63))+uint32(_consts[18]))))
	ec = kf
	goto l
cN:
	g4 = 0
	m.StepsLeft = b - 1
	Fn1829(m, bz, g4)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		goto cQ
	}
	goto cO
cP:
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+16)))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj&63)+uint32(_consts[18]))))
	ec = kk
	goto l
aR:
	kx = base.B2i32(cc != 1)
	if cc != 1 {
		bI = i
		aJ = by
		bJ = j
		aK = h
		bK = kx
		bL = cb
		bM = az
		bN = aA
		bO = k
		aL = g
		b0 = l
		goto c
	}
	g7 = 0
	ii = 0
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if ed&36 != 0 {
		goto cR
	}
	if ed&8 != 0 {
		goto cS
	}
	if ed&18 == 0 {
		eT = ii
		goto w
	}
	ky = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ky == 0 {
		eT = ii
		goto w
	}
	m.StepsLeft = b - 1
	mC = Fn1668(m, j)
	a = m.M
	b = m.StepsLeft
	eT = mC
w:
	O = base.I32_wrap_i64(eT)
e:
	kz = base.B2i32(O < 0)
	if O < 0 {
		f = by
		c = h
		d = g7
		e = g
		goto a
	}
	cd = base.B2i32(O == 0)
	ee = kz
	bA = O
	ce = g7
	goto aS
cR:
	mB = *(*int64)(unsafe.Add(a, uint32(j)))
	O = base.I32_wrap_i64(mB)
	goto e
cS:
	e8 = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(e8, float64(-9.223372036854775e+18)) != 0 {
		goto cT
	}
	if base.F64_gt(e8, float64(9.223372036854775e+18)) != 0 {
		goto cU
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e8))
	goto e
cT:
	O = 0
	goto e
cU:
	O = -1
	goto e
aT:
	if cd != 0 {
		cg = cd
		goto h
	}
	kB = base.B2i32(h == 0)
	if h == 0 {
		cg = kB
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	kC = base.B2i32(g8 == 0)
	if g8 == 0 {
		cg = kC
		goto h
	}
	cf = 0
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2841(m, i, 16880814, 0)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		n = i
		o = cf
		p = ee
		q = h
		r = bA
		s = ce
		t = az
		u = aA
		v = g
		x = l
		w = 2
		goto b
	}
	goto aW
aX:
	h7 = cf
	h8 = h
	h9 = 1
	ia = g
	goto ch
aY:
	g9 = 0
	ha = base.B2i32(bA != g9)
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = ha
	bI = i
	aJ = g9
	bJ = ha
	aK = h
	bK = bA
	bL = ce
	bM = az
	bN = aA
	bO = k
	aL = g
	b0 = l
	goto c
aZ:
	at = ch
	j = ci
	gB = cj
	X = ck + 1
	gC = cl
	gD = cm
	goto au
a1:
	ef = 0
	aD = ef
	cn = base.B2i32(P == ef)
	eg = ef
	goto a2
a3:
	if cn != 0 {
		co = cn
		aE = eg
		goto i
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(P)+16)))
	he = 514
	if eh&he != he {
		goto cV
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(P)+18)))
	if kK == 1 {
		kL = *(*int32)(unsafe.Add(a, uint32(P)+8))
		co = eh
		aE = kL
		goto i
	}
cV:
	hf = 0
	ei = eh & 1
	if ei != 0 {
		co = ei
		aE = hf
		goto i
	}
	ej = ei
	ek = hf
	goto a4
a5:
	hg = 1
	m.StepsLeft = b - 1
	kN = Fn1670(m, P, hg)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == hg {
		n = i
		o = aD
		p = P
		q = h
		r = ej
		s = ek
		t = aB
		u = aC
		v = g
		x = l
		w = 3
		goto b
	}
	hh = kN
	goto a6
a7:
	aF = g + 12
	aG = g + 8
	goto a8
a9:
	m.StepsLeft = b - 1
	kR = Fn2806(m, aE, aF, aG)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		n = i
		o = aD
		p = aF
		q = h
		r = aG
		s = aE
		t = aB
		u = aC
		v = g
		x = l
		w = 4
		goto b
	}
	Y = kR
	goto ba
bb:
	switch Y {
	case 0:
	case 1:
		dK = aD
		dL = h
		dM = Y
		dN = g
		goto j
	default:
		f = aD
		c = h
		d = Y
		e = g
		goto a
	}
	kU = *(*int32)(unsafe.Add(a, uint32(i)+144))
	cp = kU
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn1664(m, cp)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		n = i
		o = cp
		p = aF
		q = h
		r = aG
		s = Y
		t = aB
		u = aC
		v = g
		x = l
		w = 5
		goto b
	}
	goto be
bf:
	kY = *(*int32)(unsafe.Add(a, uint32(i)+148))
	cq = kY
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn1664(m, cq)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		n = i
		o = cq
		p = aF
		q = h
		r = aG
		s = Y
		t = aB
		u = aC
		v = g
		x = l
		w = 6
		goto b
	}
	goto bi
bj:
	k2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = k3
	hi = 0
	f = hi
	c = h
	d = hi
	e = g
	goto a
bk:
	ar = cr
	bq = cs
	gq = ct
	W = cu + 1
	gr = cv
	gs = cw
	goto ap
bm:
	mD = int64(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	ij = int64(1) << (uint(mD) % 64)
	cx = base.B2i32(ij&1125899907104772 == 0)
	dO = ij
	goto bn
bo:
	hk = k6
	goto bp
bq:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(k == 7) != 0 {
		goto cW
	}
cX:
	k9 = m.G1
	if k9 != 0 {
		goto cY
	}
	mE = int64(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	ik = int64(1) << (uint(mE) % 64)
cZ:
	eU = ik
	goto br
cW:
	m.StepsLeft = b - 1
	Fn1829(m, D, 0)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		n = i
		o = cx
		p = D
		q = h
		r = el
		s = em
		t = en
		u = eo
		v = g
		x = dO
		w = 7
		goto b
	}
	goto cX
cY:
	ik = dO
	goto cZ
bs:
	if eU&1347440720 == 0 {
		goto c0
	}
	il = 0
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	if ep&36 != 0 {
		goto c1
	}
	if ep&8 != 0 {
		goto c2
	}
	if ep&18 == 0 {
		eV = il
		goto x
	}
	lb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if lb == 0 {
		eV = il
		goto x
	}
	m.StepsLeft = b - 1
	mG = Fn1668(m, D)
	a = m.M
	b = m.StepsLeft
	eV = mG
x:
	Z = base.I32_wrap_i64(eV)
f:
	if 0 <= Z {
		goto c3
	}
	hm = 10
c4:
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = hm
	f = 0
	c = h
	d = 0
	e = g
	goto a
c0:
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = 10
	f = 1
	c = h
	d = 0
	e = g
	goto a
c1:
	mF = *(*int64)(unsafe.Add(a, uint32(D)))
	Z = base.I32_wrap_i64(mF)
	goto f
c2:
	e9 = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(e9, float64(-9.223372036854775e+18)) != 0 {
		goto c5
	}
	if base.F64_gt(e9, float64(9.223372036854775e+18)) != 0 {
		goto c6
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e9))
	goto f
c5:
	Z = 0
	goto f
c6:
	Z = -1
	goto f
c3:
	if uint32(Z) <= 100 {
		goto c7
	}
	hl = 0
c8:
	hm = hl
	goto c4
c7:
	hl = Z
	goto c8
bt:
	i = cy
	ap = cz
	bn = cA
	h = cB
	ge = cC
	V = cD + 1
	gf = cE
	gg = cF
	k = cG
	g = cH
	l = dP
	goto ak
bv:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	in = int64(1) << (uint(base.I64_extend_i32_u(hp)) % 64)
	cJ = base.B2i32(in&1125899907104772 == 0)
	cK = hp
	dQ = in
	goto bw
bx:
	hq = le
	goto by
bz:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(et == 8) != 0 {
		goto c9
	}
da:
	lh = m.G1
	if lh != 0 {
		goto db
	}
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	hs = hr
	io = int64(1) << (uint(base.I64_extend_i32_u(hr)) % 64)
dc:
	bB = hs
	eW = io
	goto bA
c9:
	m.StepsLeft = b - 1
	Fn1829(m, y, 0)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		n = cI
		o = cJ
		p = y
		q = aa
		r = cK
		s = eq
		t = er
		u = es
		v = ab
		x = dQ
		w = 8
		goto b
	}
	goto da
db:
	hs = cK
	io = dQ
	goto dc
bB:
	cL = 0
	eu = 1
	if eW&1347440720 == 0 {
		f = eu
		c = aa
		d = cL
		e = ab
		goto a
	}
	if bB&36 != 0 {
		goto dd
	}
	if bB&8 != 0 {
		goto de
	}
	if bB&18 == 0 {
		goto g
	}
	lj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if lj == 0 {
		goto g
	}
	lk = m.G0
	ht = 16
	bC = lk - ht
	m.G0 = bC
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 0
	ll = *(*int32)(unsafe.Add(a, uint32(y)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	m.StepsLeft = b - 1
	lo = Fn1831(m, ll, bC+8, lm, ln)
	a = m.M
	b = m.StepsLeft
	mI = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	m.G0 = bC + ht
	eX = mI
y:
	cM = base.I32_wrap_i64(eX)
	if cM < 0 {
		f = eu
		c = aa
		d = cL
		e = ab
		goto a
	}
	if uint32(cM) <= 1 {
		goto g
	}
	hu = 1999
	if uint32(hu) <= uint32(cM) {
		goto df
	}
	hv = cM
dg:
	hw = hv
dh:
	*(*int32)(unsafe.Add(a, uint32(cI)+132)) = hw
	f = 0
	c = aa
	d = cL
	e = ab
	goto a
g:
	hw = 16
	goto dh
dd:
	mH = *(*int64)(unsafe.Add(a, uint32(y)))
	eX = mH
	goto y
de:
	fa = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(fa, float64(-9.223372036854775e+18)) != 0 {
		goto g
	}
	if base.F64_gt(fa, float64(9.223372036854775e+18)) != 0 {
		f = eu
		c = aa
		d = cL
		e = ab
		goto a
	}
	eX = base.I64_trunc_sat_f64_s(fa)
	goto y
df:
	hv = hu
	goto dg
bC:
	bg = cN
	an = cO
	bh = cP
	bi = cQ
	f3 = cR
	U = cS + 1
	f4 = cT
	f5 = cU
	bj = cV
	bk = cW
	bZ = dR
	goto af
bE:
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	iq = int64(1) << (uint(base.I64_extend_i32_u(hz)) % 64)
	cY = base.B2i32(iq&1125899907104772 == 0)
	cZ = hz
	dS = iq
	goto bF
bG:
	hA = lr
	goto bH
bI:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(ey == 9) != 0 {
		goto di
	}
dj:
	lu = m.G1
	if lu != 0 {
		goto dk
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	hC = hB
	ir = int64(1) << (uint(base.I64_extend_i32_u(hB)) % 64)
dl:
	bD = hC
	eY = ir
	goto bJ
di:
	m.StepsLeft = b - 1
	Fn1829(m, z, 0)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		n = cX
		o = cY
		p = z
		q = G
		r = cZ
		s = ev
		t = ew
		u = ex
		v = H
		x = dS
		w = 9
		goto b
	}
	goto dj
dk:
	hC = cZ
	ir = dS
	goto dl
bK:
	aH = 0
	bE = 1
	if eY&1347440720 == 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	if bD&36 != 0 {
		goto dm
	}
	if bD&8 != 0 {
		goto dn
	}
	if bD&18 == 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if lw == 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	lx = m.G0
	hD = 16
	bF = lx - hD
	m.G0 = bF
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 0
	ly = *(*int32)(unsafe.Add(a, uint32(z)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(z)+18)))
	m.StepsLeft = b - 1
	lB = Fn1831(m, ly, bF+8, lz, lA)
	a = m.M
	b = m.StepsLeft
	mK = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	m.G0 = bF + hD
	eZ = mK
z:
	hE = base.I32_wrap_i64(eZ)
	if uint32(hE-17) < 4294967281 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+136)) = hE
	f = 0
	c = G
	d = aH
	e = H
	goto a
dm:
	mJ = *(*int64)(unsafe.Add(a, uint32(z)))
	eZ = mJ
	goto z
dn:
	iC = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_gt(base.F64_abs(iC), float64(9.223372036854775e+18)) != 0 {
		f = bE
		c = G
		d = aH
		e = H
		goto a
	}
	eZ = base.I64_trunc_sat_f64_s(iC)
	goto z
bL:
	a9 = c0
	al = c1
	ba = c2
	bb = c3
	fS = c4
	T = c5 + 1
	fT = c6
	fU = c7
	bc = c8
	bd = c9
	bY = dT
	goto aa
bN:
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	it = int64(1) << (uint(base.I64_extend_i32_u(hH)) % 64)
	dc = base.B2i32(it&1125899907104772 == 0)
	dd = hH
	dU = it
	goto bO
bP:
	hI = lE
	goto bQ
bR:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(db == 10) != 0 {
		goto do
	}
dp:
	lH = m.G1
	if lH != 0 {
		goto dq
	}
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	hK = hJ
	iu = int64(1) << (uint(base.I64_extend_i32_u(hJ)) % 64)
dr:
	aI = hK
	e0 = iu
	goto bS
do:
	m.StepsLeft = b - 1
	Fn1829(m, A, 0)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		n = bG
		o = dc
		p = A
		q = ac
		r = dd
		s = ez
		t = eA
		u = da
		v = ad
		x = dU
		w = 10
		goto b
	}
	goto dp
dq:
	hK = dd
	iu = dU
	goto dr
bT:
	de = 0
	eB = 1
	iv = e0 & 1347440720
	if iv == 0 {
		f = eB
		c = ac
		d = de
		e = ad
		goto a
	}
	if aI&36 != 0 {
		goto ds
	}
	if aI&8 != 0 {
		goto dt
	}
	eC = 0
	if aI&18 == eC {
		df = eC
		goto m
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if lJ == 0 {
		df = eC
		goto m
	}
	lK = m.G0
	hN = 16
	bH = lK - hN
	m.G0 = bH
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = 0
	lL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	m.StepsLeft = b - 1
	lO = Fn1831(m, lL, bH+8, lM, lN)
	a = m.M
	b = m.StepsLeft
	mM = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	m.G0 = bH + hN
	e1 = mM
A:
	eD = base.I32_wrap_i64(e1)
	if 64 < uint32(eD) {
		f = eB
		c = ac
		d = de
		e = ad
		goto a
	}
	if eD == 1 {
		goto du
	}
	hO = eD
dv:
	df = hO
m:
	*(*int32)(unsafe.Add(a, uint32(bG)+128)) = df
	f = 0
	c = ac
	d = de
	e = ad
	goto a
ds:
	mL = *(*int64)(unsafe.Add(a, uint32(A)))
	e1 = mL
	goto A
dt:
	hL = 0
	fb = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(fb, float64(-9.223372036854775e+18)) != 0 {
		df = hL
		goto m
	}
	hM = base.F64_gt(fb, float64(9.223372036854775e+18))
	if hM != 0 {
		bI = bG
		aJ = eB
		bJ = hM
		aK = ac
		bK = aI
		bL = de
		bM = hL
		bN = da
		bO = db
		aL = ad
		b0 = iv
		goto c
	}
	e1 = base.I64_trunc_sat_f64_s(fb)
	goto A
du:
	hO = 4
	goto dv
bU:
	f = aJ
	c = aK
	d = 0
	e = aL
	goto a
bV:
	a2 = dg
	aj = dh
	a3 = di
	a4 = dj
	fH = dk
	S = dl + 1
	fI = dm
	fJ = dn
	a5 = do
	a6 = dp
	bX = dV
	goto V
bX:
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	ix = int64(1) << (uint(base.I64_extend_i32_u(hR)) % 64)
	dr = base.B2i32(ix&1125899907104772 == 0)
	ds = hR
	dW = ix
	goto bY
bZ:
	hS = lS
	goto b0
b1:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(eH == 11) != 0 {
		goto dw
	}
dx:
	lV = m.G1
	if lV != 0 {
		goto dy
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	hU = hT
	iy = int64(1) << (uint(base.I64_extend_i32_u(hT)) % 64)
dz:
	bP = hU
	e2 = iy
	goto b2
dw:
	m.StepsLeft = b - 1
	Fn1829(m, B, 0)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		n = dq
		o = dr
		p = B
		q = I
		r = ds
		s = eE
		t = eF
		u = eG
		v = J
		x = dW
		w = 11
		goto b
	}
	goto dx
dy:
	hU = ds
	iy = dW
	goto dz
b3:
	aM = 0
	bQ = 1
	if e2&1347440720 == 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	if bP&36 != 0 {
		goto dA
	}
	if bP&8 != 0 {
		goto dB
	}
	if bP&18 == 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	lX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if lX == 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	lY = m.G0
	hV = 16
	bR = lY - hV
	m.G0 = bR
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = 0
	lZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+18)))
	m.StepsLeft = b - 1
	l6 = Fn1831(m, lZ, bR+8, l4, l5)
	a = m.M
	b = m.StepsLeft
	mO = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	m.G0 = bR + hV
	e3 = mO
B:
	hW = base.I32_wrap_i64(e3)
	if hW <= 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dq)+140)) = hW
	f = 0
	c = I
	d = aM
	e = J
	goto a
dA:
	mN = *(*int64)(unsafe.Add(a, uint32(B)))
	e3 = mN
	goto B
dB:
	iD = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_gt(base.F64_abs(iD), float64(9.223372036854775e+18)) != 0 {
		f = bQ
		c = I
		d = aM
		e = J
		goto a
	}
	e3 = base.I64_trunc_sat_f64_s(iD)
	goto B
b4:
	aV = dt
	ah = du
	aW = dv
	aX = dw
	fw = dx
	R = dy + 1
	fx = dz
	fy = dA
	aY = dB
	aZ = dC
	bW = dX
	goto Q
b6:
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	iA = int64(1) << (uint(base.I64_extend_i32_u(hZ)) % 64)
	dE = base.B2i32(iA&1125899907104772 == 0)
	dF = hZ
	dY = iA
	goto b7
b8:
	h0 = l9
	goto b9
ca:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(eL == 12) != 0 {
		goto dC
	}
dD:
	mc = m.G1
	if mc != 0 {
		goto dE
	}
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	h2 = h1
	iB = int64(1) << (uint(base.I64_extend_i32_u(h1)) % 64)
dF:
	bS = h2
	e4 = iB
	goto cb
dC:
	m.StepsLeft = b - 1
	Fn1829(m, C, 0)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		n = dD
		o = dE
		p = C
		q = K
		r = dF
		s = eI
		t = eJ
		u = eK
		v = L
		x = dY
		w = 12
		goto b
	}
	goto dD
dE:
	h2 = dF
	iB = dY
	goto dF
cc:
	aN = 0
	bT = 1
	if e4&1347440720 == 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	if bS&36 != 0 {
		goto dG
	}
	if bS&8 != 0 {
		goto dH
	}
	if bS&18 == 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if me == 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	mf = m.G0
	h3 = 16
	bU = mf - h3
	m.G0 = bU
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = 0
	mg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(C)+18)))
	m.StepsLeft = b - 1
	mj = Fn1831(m, mg, bU+8, mh, mi)
	a = m.M
	b = m.StepsLeft
	mQ = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	m.G0 = bU + h3
	e5 = mQ
C:
	h4 = base.I32_wrap_i64(e5)
	if uint32(h4-65537) < 4294901791 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dD)+124)) = h4
	f = 0
	c = K
	d = aN
	e = L
	goto a
dG:
	mP = *(*int64)(unsafe.Add(a, uint32(C)))
	e5 = mP
	goto C
dH:
	iE = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_gt(base.F64_abs(iE), float64(9.223372036854775e+18)) != 0 {
		f = bT
		c = K
		d = aN
		e = L
		goto a
	}
	e5 = base.I64_trunc_sat_f64_s(iE)
	goto C
cd:
	aO = eM
	af = dG
	aP = eN
	aQ = dH
	fl = eO
	Q = dI + 1
	fm = eP
	fn = eQ
	aR = eR
	aS = dJ
	bV = e6
	goto L
ce:
	h5 = 1
	h6 = 0
	goto cf
ci:
	*(*int32)(unsafe.Add(a, uint32(h8))) = h7
	goto cj
ck:
	m.G0 = ic + 16
	m.StepsLeft = b
	return ib
}
func Fn3795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, gu, gv, gw, gx, gy, A, gz, gA, gB, gC, gD, gE, gF, gG, gH int32
	var gI, ax, x, v, bH, y, z, dA, B, dB, dC, gJ, gK, gL, gM, gN int32
	var gO, gP, h, gQ, gR, bI, dD, dE, dF, gS, gT, F, K, w, gU, dG int32
	var ay, gV, bJ, az, gW, dH, bK, gX, gY, gZ, g0, g1, aA, g2, g3, g4 int32
	var g5, N, aB, dI, bL, g6, g7, g8, g9, ha, hb, hc, bM, hd, he, aC int32
	var hf, dJ, hg, hh, G, hi, bN, hj, hk, dK, hl, hm, dL, hn, dM, dN int32
	var dO, ho, hp, hq, hr, hs, ht, aD, hu, hv, hw, bO, hx, bP, hy, aa int32
	var O, hz, hA, dP, hB, hC, hD, dQ, P, hE, hF, aE, hG, dR, hH, hI int32
	var hJ, hK, hL, aF, hM, hN, hO, hP, bQ, aG, aH, dS, hQ, hR, hS, hT int32
	var hU, hV, hW, bR, hX, hY, dT, ak, hZ, dU, h0, h1, bS, h2, bT, h3 int32
	var bU, h4, h5, dV, h6, dW, dX, h7, h8, h9, ia, ib, ic, aI, id, ie int32
	var ig, dY, dZ, ih, aJ, ii, d0, ij, bV, ik, d1, bW, d2, d3, bX, bY int32
	var aK, aL, il, im, in, e, ab, d, f, io, ip, iq, aM, ir, is, it int32
	var d4, d5, d6, d7, d8, d9, ea, eb, iu, ec, ed, al, aN, am, aO, an int32
	var iv, iw, ix, bZ, iy, iz, iA, iB, iC, aP, iD, iE, iF, iG, Q, aQ int32
	var ee, b0, iH, iI, iJ, iK, iL, iM, iN, b1, iO, iP, aR, iQ, ef, iR int32
	var iS, H, iT, b2, iU, iV, eg, iW, iX, eh, iY, ei, ej, ek, iZ, i0 int32
	var i1, i2, i3, i4, aS, i5, i6, i7, b3, i8, el, ao, i9, ja, em, jb int32
	var jc, C, aT, jd, b4, en, je, eo, ep, i, b5, aU, R, jf, ac, eq int32
	var b6, er, aV, aW, b7, es, b8, b9, aX, aY, S, I, jg, jh, ji, ca int32
	var jj, et, eu, cb, ev, ew, ex, cc, cd, jk, ce, jl, jm, jn, jo, jp int32
	var ey, jq, jr, ez, eA, js, jt, ju, jv, jw, jx, jy, eB, jz, jA, eC int32
	var jB, cf, aZ, jC, eD, cg, ch, eE, jD, ap, jE, jF, a0, jG, eF, ci int32
	var jH, eG, aq, eH, jI, jJ, jK, jL, jM, jN, jO, jP, eI, jQ, jR, jS int32
	var jT, jU, eJ, eK, ad, eL, cj, eM, ar, ck, cl, eN, cm, cn, a1, a2 int32
	var as, ae, jV, jW, jX, co, jY, eO, cp, cq, eP, jZ, eQ, j0, eR, j1 int32
	var eS, a3, cr, cs, ct, j2, j3, j4, cu, cv, cw, a4, cx, a5, cy, j5 int32
	var eT, eU, c, a6, cz, D, cA, cB, cC, j6, eV, j7, j8, eW, j9, a7 int32
	var ka, cD, eX, eY, eZ, e0, cE, a8, e1, kb, a9, kc, ba, cF, cG, kd int32
	var bb, ke, cH, kf, kg, bc, cI, cJ, cK, cL, e2, e3, e4, e5, kh, e6 int32
	var ki, kj, bd, kk, cM, kl, km, e7, at, cN, kn, be, e8, e9, ko, kp int32
	var fa, fb, bf, bg, bh, cO, cP, cQ, kq, kr, ks, kt, ku, kv, bi, kw int32
	var kx, ky, kz, au, L, fc, bj, kA, kB, kC, kD, kE, kF, kG, fd, kH int32
	var kI, fe, cR, ff, fg, T, cS, bk, fh, fi, kJ, fj, fk, kK, kL, kM int32
	var kN, kO, kP, kQ, fl, kR, kS, kT, kU, kV, kW, kX, fm, kY, kZ, fn int32
	var fo, cT, k0, fp, fq, k1, k2, k3, k4, k5, k6, k7, fr, k8, k9, la int32
	var lb, lc, ld, le, lf, fs, ft, fu, fv, lg, lh, li, lj, lk, ll, bl int32
	var lm, ln, lo, lp, lq, fw, fx, g, af, fy, U, fz, V, W, X, lr int32
	var fA, ls, lt, fB, cU, ag, lu, lv, lw, lx, fC, ly, Y, fD, lz, lA int32
	var lB, lC, fE, cV, lD, fF, lE, fG, fH, fI, fJ, J, lF, cW, lG, lH int32
	var lI, cX, bm, fK, cY, fL, cZ, fM, fN, lJ, fO, lK, c0, lL, fP, fQ int32
	var lM, fR, fS, lN, fT, lO, lP, lQ, lR, lS, lT, lU, lV, fU, lW, c1 int32
	var lX, fV, bn, bo, c2, lY, lZ, bp, l6, l7, l8, fW, l9, ma, fX, ah int32
	var mb, mc, fY, md, bq, ai, me, fZ, f0, mf, br, bs, c3, mg, mh, mi int32
	var mj, f1, c4, bt, bu, mk, aj, ml, f2, f3, mm, f4, f5, av, bv, bw int32
	var bx, by, bz, aw, bA, bB, bC, mn, f6, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, mo, mp, bD, mq, mr, ms, bE, de, df, dg, dh, di, dj, dk int32
	var dl, dm, mt, mu, mv, mw, mx, my, mz, mA, dn, mB, mC, mD, mE, mF int32
	var mG, mH, mI, f7, mJ, mK, mL, mM, mN, mO, mP, f8, mQ, mR, mS, mT int32
	var mU, mV, mW, f9, do, dp, dq, dr, ds, dt, du, dv, bF, mX, ga, mY int32
	var gb, bG, mZ, m0, m1, m2, m3, m4, m5, m6, dw, m7, m8, m9, na, nb int32
	var nc, nd, gc, ne, gd, ge, nf, dx, ng, gf, nh, ni, nj, nk, nl, nm int32
	var nn, gg, no, np, nq, nr, ns, nt, nu, dy, gh, gi, gj, gk, gl, gm int32
	var gn, gp, gq, nv, nw, nx, ny, nz, nA, nB, nC, dz, nD, nE, nF, nG int32
	var nH, nI, nJ, nK, gr, nL, nM, nN, nO, nP, nQ, nR, gs, nS, nT, nU int32
	var nV, nW, nX, nY, j, k, l, n, o, p, q, r, s, t, u, nZ int32
	var n0, n1, n2, n3, n4, E, n5, n6, n7 int32
	var n8, n9, oa, gt, ob, oc, od int64
	_, _ = lJ, lS
	Z = 0
	gu = m.G1
	if gu == 2 {
		goto w
	}
	ax = l0
	x = l1
	v = l2
	bH = l3
	y = l4
	z = l5
	dA = Z
	B = Z
	dB = Z
	dC = Z
x:
	gJ = m.G1
	if gJ == 2 {
		goto y
	}
	h = Z
z:
	gQ = m.G1
	if gQ == 0 {
		goto A
	}
	F = dA
	K = dB
	w = dC
B:
	gU = m.G1
	if gU == 0 {
		goto C
	}
	bJ = ax
	az = bH
D:
	gW = m.G1
	dH = 0
	if base.B2i32(gW == dH)|base.B2i32(h == dH) != 0 {
		goto E
	}
	bP = bJ
F:
	hy = m.G1
	if hy == 0 {
		av = bP
		bv = x
		bw = v
		bx = az
		by = y
		bz = z
		aw = F
		bA = B
		bB = K
		bC = w
		goto c
	}
	aa = bP
	O = az
G:
	hz = m.G1
	if hz == 0 {
		goto H
	}
	P = K
I:
	hE = m.G1
	if hE == 0 {
		goto J
	}
	aE = aa
K:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
	aJ = aE
M:
	ii = m.G1
	if ii == 0 {
		goto N
	}
	bX = aJ
	bY = x
	aK = F
	aL = w
O:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(h == 2) != 0 {
		goto P
	}
Q:
	in = m.G1
	if in == 0 {
		goto R
	}
	e = bX
	ab = bY
	d = aK
	f = aL
S:
	io = m.G1
	if io == 0 {
		goto T
	}
	al = O
	aN = y
	am = z
	aO = B
	an = P
U:
	iv = m.G1
	if iv == 0 {
		goto V
	}
W:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(h == 3) != 0 {
		goto X
	}
	el = aN
Y:
	ao = el
h:
	i9 = m.G1
	if i9 == 0 {
		goto Z
	}
	C = ab
	aT = v
aa:
	jd = m.G1
	if jd == 0 {
		goto ab
	}
	i = aT
	b5 = al
	aU = ao
	R = aO
ac:
	jf = m.G1
	if jf == 0 {
		goto ad
	}
	aX = b5
	aY = aU
	S = am
	I = an
ae:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(h == 4) != 0 {
		goto af
	}
	ca = aX
ag:
	jj = m.G1
	if jj == 0 {
		goto ah
	}
	cc = ca
	cd = aY
ai:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(h == 5) != 0 {
		goto aj
	}
ak:
	jU = m.G1
	if jU == 0 {
		goto al
	}
	a1 = cc
	a2 = cd
	as = S
	ae = R
am:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(h == 6) != 0 {
		goto an
	}
	co = a1
ao:
	jY = m.G1
	if jY == 0 {
		goto ap
	}
	a3 = e
	cr = C
	cs = co
	ct = a2
aq:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(h == 7) != 0 {
		goto ar
	}
as:
	j4 = m.G1
	if j4 == 0 {
		goto at
	}
	cu = a3
	cv = cr
	cw = cs
	a4 = ct
	cx = as
	a5 = ae
	cy = I
i:
	j5 = m.G1
	if j5 == 0 {
		goto au
	}
	eU = cw
av:
	c = cu
	a6 = cv
	cz = eU
	D = a4
	cA = cx
	cB = a5
	cC = cy
j:
	j6 = m.G1
	if j6 == 0 {
		goto aw
	}
	bf = i
	bg = cz
	bh = D
	cO = cA
	cP = cB
	cQ = cC
ax:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(h == 8) != 0 {
		goto ay
	}
az:
	lq = m.G1
	if lq == 0 {
		goto aA
	}
	fx = bf
aB:
	g = c
	af = a6
	fy = fx
	U = bg
	fz = bh
	V = cO
	W = cP
	X = cQ
aC:
	lr = m.G1
	if lr == 0 {
		goto aD
	}
	cU = fy
	ag = fz
aE:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(h == 9) != 0 {
		goto aF
	}
aG:
	lw = m.G1
	if lw == 0 {
		goto aH
	}
	bn = g
	bo = af
	c2 = cU
aI:
	lY = m.G1
	if lY == 0 {
		goto aJ
	}
	bp = bn
aK:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(h == 10) != 0 {
		goto aL
	}
	fW = bp
aM:
	l9 = m.G1
	if l9 == 0 {
		goto aN
	}
	fX = fW
aO:
	ah = fX
aP:
	mb = m.G1
	if mb == 0 {
		goto aQ
	}
	bq = bo
	ai = c2
aR:
	me = m.G1
	if me == 0 {
		goto aS
	}
	br = ah
	bs = bq
	c3 = ag
aT:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(h == 11) != 0 {
		goto aU
	}
aV:
	mi = m.G1
	if mi == 0 {
		goto aW
	}
	f1 = br
aX:
	c4 = f1
	bt = bs
	bu = c3
aY:
	mk = m.G1
	if mk == 0 {
		goto aZ
	}
	f4 = c4
	f5 = f
a0:
	av = f4
	bv = bt
	bw = ai
	bx = U
	by = bu
	bz = V
	aw = d
	bA = W
	bB = X
	bC = f5
c:
	mn = m.G1
	if mn == 0 {
		goto a1
	}
	f6 = av
	c5 = bv
	c6 = bw
	c7 = bx
	c8 = by
	c9 = bz
	da = aw
	db = bA
	dc = bB
	dd = bC
a2:
	mo = m.G1
	if mo == 0 {
		goto a3
	}
	bD = f6
a4:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(h == 12) != 0 {
		goto a5
	}
a6:
	ms = m.G1
	if ms == 0 {
		goto a7
	}
	bE = bD
	de = c5
	df = c6
	dg = c7
	dh = c8
	di = c9
	dj = da
	dk = db
	dl = dc
	dm = dd
a8:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(h == 13) != 0 {
		goto a9
	}
ba:
	mW = m.G1
	if mW == 0 {
		goto bb
	}
	f9 = bE
	do = de
	dp = df
	dq = dg
	dr = dh
	ds = di
	dt = dj
	du = dk
	dv = dl
	bF = dm
bc:
	mX = m.G1
	if mX == 0 {
		goto bd
	}
	bG = f9
be:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(h == 14) != 0 {
		goto bf
	}
bg:
	nu = m.G1
	if nu == 0 {
		goto bh
	}
	dy = bG
	gh = do
	gi = dp
	gj = dq
	gk = dr
	gl = ds
	gm = dt
	gn = du
	gp = dv
	gq = bF
bi:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(h == 15) != 0 {
		goto bj
	}
bk:
	nY = m.G1
	if nY == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 40
	gy = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(A)))
	gA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gD = *(*int32)(unsafe.Add(a, uint32(A)+20))
	gE = *(*int32)(unsafe.Add(a, uint32(A)+24))
	gF = *(*int32)(unsafe.Add(a, uint32(A)+28))
	gG = *(*int32)(unsafe.Add(a, uint32(A)+32))
	gH = *(*int32)(unsafe.Add(a, uint32(A)+36))
	gI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ax = gz
	x = gI
	v = gA
	bH = gB
	y = gC
	z = gD
	dA = gE
	B = gF
	dB = gG
	dC = gH
	goto x
a:
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = u
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + 4
	n4 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = t
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 40
	m.StepsLeft = b
	return 0
y:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	h = gP
	goto z
A:
	gR = m.G0
	bI = gR + -64
	m.G0 = bI
	dD = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(dD+28)))
	dF = 24
	gS = *(*int32)(unsafe.Add(a, uint32(dE+dF)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS+dF)))
	F = bI
	K = base.B2i32(gT != ax)
	w = dE
	goto B
C:
	if K != 0 {
		aa = ax
		O = bH
		goto G
	}
	dG = 2
	ay = x + 1
	switch ay {
	case 0, 2:
		goto bm
	case 1:
		av = dG
		bv = x
		bw = v
		bx = ay
		by = y
		bz = z
		aw = F
		bA = B
		bB = K
		bC = w
		goto c
	default:
	}
	bJ = dG
	az = ay
	goto D
bm:
	gV = *(*int32)(unsafe.Add(a, uint32(v)))
	av = gV
	bv = x
	bw = v
	bx = ay
	by = y
	bz = z
	aw = F
	bA = B
	bB = K
	bC = w
	goto c
E:
	bK = 0
	gX = m.G1
	if gX == 2 {
		goto bn
	}
	N = x
	aB = v
	dI = bK
	bL = bK
bo:
	g6 = m.G1
	if g6 == 2 {
		goto bp
	}
	bM = bK
bq:
	hd = m.G1
	if hd == 0 {
		goto br
	}
	aC = dI
bs:
	hf = m.G1
	dJ = 0
	if base.B2i32(hf == dJ)|base.B2i32(bM == dJ) != 0 {
		goto bt
	}
	G = aC
bu:
	hi = m.G1
	if hi != 0 {
		goto bv
	}
	bN = base.B2i32(N <= 0)
bw:
	hj = m.G1
	if hj == 0 {
		goto bx
	}
by:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(bM == 1) != 0 {
		goto bz
	}
bA:
	hm = m.G1
	if hm == 0 {
		goto bB
	}
d:
	hn = m.G1
	if hn == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hx = m.G1
	if hx == 1 {
		j = bJ
		k = x
		l = v
		n = az
		o = y
		p = z
		q = F
		r = B
		s = K
		t = w
		u = 0
		goto a
	}
	bP = bO
	goto F
bn:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 16
	g1 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	g3 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	N = g2
	aB = g5
	dI = g3
	bL = g4
	goto bo
k:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = dO
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = N
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = dN
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 16
	bO = 0
	goto e
bp:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	bM = hc
	goto bq
br:
	he = *(*int32)(unsafe.Add(a, _consts[21]))
	aC = he
	goto bs
bt:
	m.StepsLeft = b - 1
	hg = Fn3056(m, aC, N)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		dM = aC
		dN = bL
		dO = 0
		goto k
	}
	G = hg
	goto bu
bv:
	bN = bL
	goto bw
bx:
	if bN != 0 {
		goto d
	}
	if aB == 0 {
		goto d
	}
	goto by
bz:
	m.StepsLeft = b - 1
	Fn3060(m, G, 0, N, aB, G)
	a = m.M
	b = m.StepsLeft
	dK = 1
	hl = m.G1
	if hl == dK {
		dM = G
		dN = bN
		dO = dK
		goto k
	}
	goto bA
bB:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if dL&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(G+12))) = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dL&-4161537 | N<<15
	bO = G
	goto e
bC:
	bO = G
	goto e
H:
	hA = *(*int32)(unsafe.Add(a, uint32(aa+76)))
	dP = 8
	hB = *(*int32)(unsafe.Add(a, uint32(hA+dP)))
	hC = *(*int32)(unsafe.Add(a, uint32(w+dP)))
	if hB != hC {
		f6 = aa
		c5 = x
		c6 = v
		c7 = O
		c8 = y
		c9 = z
		da = F
		db = B
		dc = K
		dd = w
		goto a2
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[22]))))
	dQ = 3
	P = base.B2i32(hD&dQ != dQ)
	goto I
J:
	if P != 0 {
		e = aa
		ab = x
		d = F
		f = w
		goto S
	}
	hF = *(*int32)(unsafe.Add(a, _consts[20]))
	aE = hF
	goto K
L:
	dR = 0
	hH = m.G1
	if hH == 2 {
		goto bD
	}
	bQ = aE
	aG = 16900696
	aH = 17
	dS = dR
bE:
	hQ = m.G1
	if hQ == 2 {
		goto bF
	}
	bR = dR
bG:
	hX = m.G1
	if hX == 0 {
		goto bH
	}
	ak = dS
bI:
	hZ = m.G1
	dU = 0
	if base.B2i32(hZ == dU)|base.B2i32(bR == dU) != 0 {
		goto bJ
	}
	bS = aG
bK:
	h2 = m.G1
	if h2 == 0 {
		goto bL
	}
	bT = bS
bM:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(bR == 1) != 0 {
		goto bN
	}
	dV = aH
bO:
	h6 = m.G1
	if h6 == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dZ = 1
	ih = m.G1
	if ih == dZ {
		j = aE
		k = x
		l = v
		n = O
		o = y
		p = z
		q = F
		r = B
		s = P
		t = w
		u = dZ
		goto a
	}
	aJ = dY
	goto M
bD:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 16
	hL = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(aF)))
	hN = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bQ = hM
	aG = hP
	aH = hN
	dS = hO
	goto bE
m:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = dX
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bQ
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ak
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 16
	dY = 0
	goto l
bF:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	bR = hW
	goto bG
bH:
	hY = m.G0
	dT = hY - 16
	m.G0 = dT
	ak = dT
	goto bI
bJ:
	m.StepsLeft = b - 1
	h0 = Fn7536(m, aG, aH)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		dW = aG
		dX = 0
		goto m
	}
	bS = h0
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bS
	bT = ak + 12
	goto bM
bN:
	bU = 1
	m.StepsLeft = b - 1
	h4 = Fn6080(m, bU, bT, bQ)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == bU {
		dW = bT
		dX = bU
		goto m
	}
	dV = h4
	goto bO
bP:
	m.G0 = ak + 16
	dY = dV
	goto l
N:
	d0 = 24
	ij = *(*int32)(unsafe.Add(a, uint32(w+d0)))
	bV = *(*int32)(unsafe.Add(a, uint32(ij+d0)))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[22]))))
	d1 = 3
	if ik&d1 != d1 {
		bE = aJ
		de = x
		df = v
		dg = O
		dh = y
		di = z
		dj = bV
		dk = B
		dl = P
		dm = w
		goto a8
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w+240)))
	d2 = bW + 16
	*(*int32)(unsafe.Add(a, uint32(d2))) = aJ
	d3 = bW + 4
	*(*int32)(unsafe.Add(a, uint32(d3))) = -1
	bX = d3
	bY = d2
	aK = bV
	aL = bW
	goto O
P:
	m.StepsLeft = b - 1
	Fn3798(m, aL, aK)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		j = bX
		k = bY
		l = v
		n = O
		o = y
		p = z
		q = aK
		r = B
		s = P
		t = aL
		u = 2
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ip = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ip
	iq = *(*int32)(unsafe.Add(a, _consts[19]))
	aM = *(*int32)(unsafe.Add(a, uint32(iq+24)))
	if y != 0 {
		goto bQ
	}
	d5 = P
bR:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[22]))))
	d7 = 0
	d8 = base.B2i32(z == d7)
	if d8 == d7 {
		goto bS
	}
	ea = d6
bT:
	if ea&8 != 0 {
		goto bU
	}
	ed = d8
bV:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = O
	*(*int32)(unsafe.Add(a, uint32(e+4))) = ab
	al = ab + 1
	aN = 2
	am = ed
	aO = aM + 49380
	an = d5
	goto U
bQ:
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[23]))) = y
	ir = *(*int32)(unsafe.Add(a, _consts[19]))
	is = *(*int32)(unsafe.Add(a, uint32(ir+24)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))) = is
	it = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))))
	d4 = it & 251
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))) = uint8(d4)
	d5 = d4
	goto bR
bS:
	d9 = d6 | 4
	*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[22]))) = uint8(d9)
	ea = d9
	goto bT
bU:
	eb = f + 248
	iu = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = iu - 1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	ed = ec
	goto bV
V:
	switch al {
	case 0, 2:
		goto bW
	case 1:
		ao = aN
		goto h
	default:
	}
	goto W
bW:
	iw = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = iw
	goto h
X:
	bZ = 0
	iy = m.G1
	if iy == 2 {
		goto bX
	}
	Q = ab
	aQ = v
	ee = bZ
	b0 = bZ
bY:
	iH = m.G1
	if iH == 2 {
		goto bZ
	}
	b1 = bZ
b0:
	iO = m.G1
	if iO == 0 {
		goto b1
	}
	aR = ee
b2:
	iQ = m.G1
	ef = 0
	if base.B2i32(iQ == ef)|base.B2i32(b1 == ef) != 0 {
		goto b3
	}
	H = aR
b4:
	iT = m.G1
	if iT != 0 {
		goto b5
	}
	b2 = base.B2i32(Q <= 0)
b6:
	iU = m.G1
	if iU == 0 {
		goto b7
	}
b8:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(b1 == 1) != 0 {
		goto b9
	}
ca:
	iX = m.G1
	if iX == 0 {
		goto cb
	}
f:
	iY = m.G1
	if iY == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i8 = m.G1
	if i8 == 1 {
		j = e
		k = ab
		l = v
		n = al
		o = aN
		p = am
		q = d
		r = aO
		s = an
		t = f
		u = 3
		goto a
	}
	el = b3
	goto Y
bX:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 16
	iC = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(aP)))
	iE = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	iG = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	Q = iD
	aQ = iG
	ee = iE
	b0 = iF
	goto bY
n:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = ek
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 4
	i4 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = Q
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = ej
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 16
	b3 = 0
	goto g
bZ:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	b1 = iN
	goto b0
b1:
	iP = *(*int32)(unsafe.Add(a, _consts[21]))
	aR = iP
	goto b2
b3:
	m.StepsLeft = b - 1
	iR = Fn3056(m, aR, Q)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		ei = aR
		ej = b0
		ek = 0
		goto n
	}
	H = iR
	goto b4
b5:
	b2 = b0
	goto b6
b7:
	if b2 != 0 {
		goto f
	}
	if aQ == 0 {
		goto f
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn3060(m, H, 0, Q, aQ, H)
	a = m.M
	b = m.StepsLeft
	eg = 1
	iW = m.G1
	if iW == eg {
		ei = H
		ej = b2
		ek = eg
		goto n
	}
	goto ca
cb:
	eh = *(*int32)(unsafe.Add(a, uint32(H)))
	if eh&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(H+12))) = Q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eh&-4161537 | Q<<15
	b3 = H
	goto g
cc:
	b3 = H
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ao
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))))
	em = 24
	jb = *(*int32)(unsafe.Add(a, uint32(f+em)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb+em)))
	C = jc
	aT = ja & 3
	goto aa
ab:
	if aT != 0 {
		g = e
		af = C
		fy = aT
		U = al
		fz = ao
		V = am
		W = aO
		X = an
		goto aC
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	en = b4 + 4
	je = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, _consts[26]))
	if eo != 0 {
		goto cd
	}
	ep = b4 + 36
ce:
	i = b4
	b5 = ep
	aU = je
	R = en
	goto ac
cd:
	ep = eo
	goto ce
ad:
	if aU != 0 {
		cu = e
		cv = C
		cw = b5
		a4 = aU
		cx = am
		a5 = R
		cy = an
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i+12)))
	eq = 32
	if uint32(eq) < uint32(ac) {
		goto cf
	}
	b6 = eq
cg:
	er = 1024
	if uint32(b6) < uint32(er) {
		goto ch
	}
	aV = er
ci:
	aW = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if aW == 0 {
		b8 = ac
		b9 = aV
		goto o
	}
	if uint32(aW) <= uint32(ac) {
		b8 = ac
		b9 = 0
		goto o
	}
	b7 = aW - ac
	if uint32(aV) < uint32(b7) {
		goto cj
	}
	es = b7
ck:
	b8 = b7
	b9 = es
o:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	aX = d + 20
	aY = b8
	S = b9
	I = aW
	goto ae
cf:
	b6 = ac
	goto cg
ch:
	aV = b6
	goto ci
cj:
	es = aV
	goto ck
af:
	m.StepsLeft = b - 1
	jh = Fn3799(m, i, S, 0, aX)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		j = e
		k = C
		l = i
		n = aX
		o = aY
		p = S
		q = d
		r = R
		s = I
		t = f
		u = 4
		goto a
	}
	ca = jh
	goto ag
ah:
	et = 0
	eu = base.B2i32(ca == et)
	if eu == et {
		goto cl
	}
	ev = aY
cm:
	ew = *(*int32)(unsafe.Add(a, _consts[26]))
	if ew != 0 {
		goto cn
	}
	ex = i + 36
co:
	cc = ex
	cd = ev
	goto ai
cl:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cb != 0 {
		c = e
		a6 = C
		cz = eu
		D = cb
		cA = S
		cB = R
		cC = I
		goto j
	}
	ev = cb
	goto cm
cn:
	ex = ew
	goto co
aj:
	ce = 0
	jl = m.G1
	if jl == 2 {
		goto cp
	}
	ez = ce
	eA = ce
cq:
	js = m.G1
	if js == 2 {
		goto cr
	}
	eB = ce
cs:
	jz = m.G1
	if jz == 0 {
		goto ct
	}
	cf = ez
	aZ = eA
cu:
	jC = m.G1
	if jC == 0 {
		goto cv
	}
	ci = cf
cw:
	jH = m.G1
	eG = 0
	if base.B2i32(jH == eG)|base.B2i32(eB == eG) != 0 {
		goto cx
	}
p:
	jJ = m.G1
	if jJ == 0 {
		goto cy
	}
q:
	jT = m.G1
	if jT == 1 {
		j = e
		k = C
		l = i
		n = cc
		o = cd
		p = S
		q = d
		r = R
		s = I
		t = f
		u = 5
		goto a
	}
	goto ak
cp:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 8
	jp = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = *(*int32)(unsafe.Add(a, uint32(ey)))
	jr = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	ez = jq
	eA = jr
	goto cq
cz:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = eH
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	jP = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = ci
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = aZ
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 8
	goto q
cr:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	eB = jy
	goto cs
ct:
	jA = m.G0
	eC = jA - 16
	m.G0 = eC
	jB = *(*int32)(unsafe.Add(a, _consts[27]))
	cf = base.B2i32(jB == 0)
	aZ = eC
	goto cu
cv:
	if cf != 0 {
		goto p
	}
	eD = *(*int32)(unsafe.Add(a, _consts[26]))
	if eD == 0 {
		goto cA
	}
	ap = eD
cB:
	if ap == 0 {
		a0 = ap
		goto b
	}
	jE = *(*int32)(unsafe.Add(a, _consts[28]))
	if jE != 0 {
		a0 = ap
		goto b
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ap+328)))
	eF = jF
cC:
	ci = eF
	goto cw
b:
	m.StepsLeft = b - 1
	jG = Fn4441(m, a0)
	a = m.M
	b = m.StepsLeft
	eF = jG
	goto cC
cA:
	cg = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = cg
	ch = 0
	if cg == ch {
		a0 = ch
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	if eE == 0 {
		a0 = ch
		goto b
	}
	jD = *(*int32)(unsafe.Add(a, uint32(eE+12)))
	ap = jD
	goto cB
cx:
	aq = 1
	eH = 0
	m.StepsLeft = b - 1
	Fn4570(m, ci, aq, aq, aq, eH, aq)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == aq {
		goto cz
	}
	goto p
cy:
	m.G0 = aZ + 16
	goto q
al:
	eJ = i + 4
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if eK != 0 {
		cu = e
		cv = C
		cw = eJ
		a4 = eK
		cx = S
		a5 = R
		cy = I
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i+12)))
	eL = 32
	if uint32(eL) < uint32(ad) {
		goto cD
	}
	cj = eL
cE:
	eM = 1024
	if uint32(cj) < uint32(eM) {
		goto cF
	}
	ar = eM
cG:
	ck = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if ck == 0 {
		cm = ad
		cn = ar
		goto r
	}
	if uint32(ck) <= uint32(ad) {
		cm = ad
		cn = 0
		goto r
	}
	cl = ck - ad
	if uint32(ar) < uint32(cl) {
		goto cH
	}
	eN = cl
cI:
	cm = cl
	cn = eN
r:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	a1 = d + 20
	a2 = cm
	as = ar
	ae = cn
	goto am
cD:
	cj = ad
	goto cE
cF:
	ar = cj
	goto cG
cH:
	eN = ar
	goto cI
an:
	m.StepsLeft = b - 1
	jW = Fn3799(m, i, ae, 0, a1)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		j = e
		k = C
		l = i
		n = a1
		o = a2
		p = as
		q = d
		r = ae
		s = I
		t = f
		u = 6
		goto a
	}
	co = jW
	goto ao
ap:
	eO = 0
	cp = base.B2i32(co == eO)
	if cp == eO {
		goto cJ
	}
	eP = a2
cK:
	jZ = *(*int32)(unsafe.Add(a, _consts[20]))
	eQ = *(*int32)(unsafe.Add(a, _consts[29]))
	j0 = *(*int32)(unsafe.Add(a, _consts[30]))
	if j0 != 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 18889156
cL:
	if uint32(eQ) <= 76 {
		goto cM
	}
	eR = 0
cN:
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(eR<<1)+uint32(_consts[31]))))
	eS = j1 + 18663584
	*(*int32)(unsafe.Add(a, uint32(d))) = eS
	a3 = jZ
	cr = eS
	cs = cp
	ct = eP
	goto aq
cJ:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cq != 0 {
		c = e
		a6 = C
		cz = cp
		D = cq
		cA = as
		cB = ae
		cC = I
		goto j
	}
	eP = cq
	goto cK
cM:
	eR = eQ
	goto cN
ar:
	m.StepsLeft = b - 1
	Fn3986(m, a3, 16816482, d)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		j = a3
		k = cr
		l = i
		n = cs
		o = ct
		p = as
		q = d
		r = ae
		s = I
		t = f
		u = 7
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	eT = *(*int32)(unsafe.Add(a, uint32(a4+24)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = eT
	eU = eT
	goto av
aw:
	eV = i + 28
	j7 = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = j7 + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(D)))
	eW = *(*int32)(unsafe.Add(a, _consts[32]))
	if eW == 0 {
		goto cO
	}
	eX = eW
cP:
	eY = *(*int32)(unsafe.Add(a, uint32(D+8)))
	*(*int32)(unsafe.Add(a, uint32(D+12))) = eY
	eZ = 0
	if eX <= eZ {
		goto cQ
	}
	e0 = eZ
cR:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = e0 + j8
	n8 = *(*int64)(unsafe.Add(a, uint32(D)))
	n9 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	oa = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = oa
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = n9
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = n8
	cE = *(*int32)(unsafe.Add(a, uint32(i+32)))
	a8 = *(*int32)(unsafe.Add(a, _consts[32]))
	if a8 != 0 {
		goto cS
	}
	kb = m.G0
	a9 = kb - 16
	m.G0 = a9
	m.StepsLeft = b - 1
	Fn8084(m, a9+12)
	a = m.M
	b = m.StepsLeft
	kc = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if uint32(d+20) < uint32(kc) {
		goto cT
	}
	ba = -1
cU:
	*(*int32)(unsafe.Add(a, _consts[32])) = ba
	m.G0 = a9 + 16
	cF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	cG = *(*int32)(unsafe.Add(a, _consts[32]))
	if cG != 0 {
		goto cV
	}
	kd = m.G0
	bb = kd - 16
	m.G0 = bb
	m.StepsLeft = b - 1
	Fn8084(m, bb+12)
	a = m.M
	b = m.StepsLeft
	ke = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if uint32(d+20) < uint32(ke) {
		goto cW
	}
	cH = -1
cX:
	*(*int32)(unsafe.Add(a, _consts[32])) = cH
	m.G0 = bb + 16
	kf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	kg = *(*int32)(unsafe.Add(a, _consts[32]))
	bc = kg
	cI = kf
	cJ = cF
	cK = cH
	cL = ba
s:
	e2 = 0
	e3 = e2 - cE
	if e2 < cK {
		goto cY
	}
	e4 = e3
cZ:
	e5 = e4 + cI
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = e5
	kh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	e6 = kh - cE
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = e6
	ki = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if bc == 0 {
		goto c0
	}
	e7 = bc
	at = e6
	cN = e5
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = 2048
	kn = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = uint16(kn)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = c + 114940
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = c + 49404
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = c + 49384
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = 2049
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = at
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = c
	be = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = be
	if e7 <= be {
		goto c2
	}
	e8 = be
c3:
	e9 = cN + e8
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = e9
	ko = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c+148))) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c+156))) = kp
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = (e9 + at) & -16
	fa = 0
	if cL <= fa {
		goto c4
	}
	fb = fa
c5:
	bf = int32(uint32(ki) >> 2)
	bg = c + 48
	bh = cJ + fb
	cO = c + 114976
	cP = at
	cQ = cN
	goto ax
cO:
	j9 = m.G0
	a7 = j9 - 16
	m.G0 = a7
	m.StepsLeft = b - 1
	Fn8084(m, a7+12)
	a = m.M
	b = m.StepsLeft
	ka = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if uint32(d+20) < uint32(ka) {
		goto c6
	}
	cD = -1
c7:
	*(*int32)(unsafe.Add(a, _consts[32])) = cD
	m.G0 = a7 + 16
	eX = cD
	goto cP
c6:
	cD = 1
	goto c7
cQ:
	e0 = eY
	goto cR
cS:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	bc = a8
	cI = e1
	cJ = e1
	cK = a8
	cL = a8
	goto s
cT:
	ba = 1
	goto cU
cV:
	bc = cG
	cI = cF
	cJ = cF
	cK = cG
	cL = ba
	goto s
cW:
	cH = 1
	goto cX
cY:
	e4 = cE
	goto cZ
c0:
	kj = m.G0
	bd = kj - 16
	m.G0 = bd
	m.StepsLeft = b - 1
	Fn8084(m, bd+12)
	a = m.M
	b = m.StepsLeft
	kk = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if uint32(d+20) < uint32(kk) {
		goto c8
	}
	cM = -1
c9:
	*(*int32)(unsafe.Add(a, _consts[32])) = cM
	m.G0 = bd + 16
	kl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	km = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	e7 = cM
	at = kl
	cN = km
	goto c1
c8:
	cM = 1
	goto c9
c2:
	e8 = be - at
	goto c3
c4:
	fb = e3
	goto c5
ay:
	kr = m.G1
	if kr == 2 {
		goto da
	}
	au = bg
	L = bh
	fc = 0
	bj = bf
db:
	kA = m.G1
	if kA == 2 {
		goto dc
	}
	fd = Z
dd:
	kH = m.G1
	kI = m.G1
	if kI != 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = L
	*(*int32)(unsafe.Add(a, uint32(au+4))) = bj
	fe = au + 8
	cR = L + bj<<2
	*(*int32)(unsafe.Add(a, uint32(fe))) = cR
	ff = 28
	fg = cR - ff
	T = cR
	cS = fe
	bk = fg
	fh = base.B2i32(uint32(L+ff) < uint32(fg))
df:
	if fh != 0 {
		goto dg
	}
	fi = 1
dh:
	if fi != 0 {
		goto di
	}
dj:
	lf = m.G1
	if lf == 0 {
		goto dk
	}
t:
	lp = m.G1
	if lp == 1 {
		j = c
		k = a6
		l = bf
		n = bg
		o = bh
		p = cO
		q = d
		r = cP
		s = cQ
		t = f
		u = 8
		goto a
	}
	goto az
da:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 16
	kv = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(bi)))
	kx = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	au = kw
	L = kx
	fc = kz
	bj = ky
	goto db
dl:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = 0
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = T
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = cS
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 16
	goto t
dc:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	fd = kG
	goto dd
de:
	T = au
	cS = fc
	bk = bj
	fh = 0
	goto df
dg:
	fi = kH
	goto dh
di:
	kJ = m.G1
	fj = 0
	if base.B2i32(kJ == fj)|base.B2i32(fd == fj) != 0 {
		goto dm
	}
dn:
	le = m.G1
	if le == 0 {
		goto do
	}
	goto dj
dm:
	fk = 0
	kK = m.G1
	if kK == 2 {
		goto dp
	}
	fl = fk
dq:
	kR = m.G1
	if kR == 2 {
		goto dr
	}
	fm = fk
ds:
	kY = m.G1
	if kY == 0 {
		goto dt
	}
	cT = fl
du:
	k0 = m.G1
	fp = 0
	if base.B2i32(k0 == fp)|base.B2i32(fm == fp) != 0 {
		goto dv
	}
dw:
	k2 = m.G1
	if k2 == 0 {
		goto dx
	}
dy:
	ld = m.G1
	if ld == 1 {
		goto dl
	}
	goto dn
dp:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 4
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	fl = kQ
	goto dq
dz:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = 0
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	fr = 4
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + fr
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = cT
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + fr
	goto dy
dr:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 4
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	fm = kX
	goto ds
dt:
	kZ = m.G0
	fn = kZ - 16
	m.G0 = fn
	fo = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(fn)+12)) = fo
	cT = fo
	goto du
dv:
	fq = 1
	m.StepsLeft = b - 1
	Fn8590(m, cT, fq)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == fq {
		goto dz
	}
	goto dw
dx:
	base.Wasm_trap_unreachable()
	for {
	}
do:
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	gt = 0
	*(*int64)(unsafe.Add(a, uint32(L))) = gt
	fs = 8
	ft = L + fs
	*(*int32)(unsafe.Add(a, uint32(ft))) = 2040070307
	*(*int64)(unsafe.Add(a, uint32(T-fs))) = gt
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = fu
	fv = 12
	*(*int32)(unsafe.Add(a, uint32(T-fv))) = ft
	*(*int32)(unsafe.Add(a, uint32(T-20))) = fu
	*(*int32)(unsafe.Add(a, uint32(T-24))) = L + fv
	*(*int32)(unsafe.Add(a, uint32(T-16))) = 2
	*(*int32)(unsafe.Add(a, uint32(cS))) = bk
	goto t
aA:
	*(*int32)(unsafe.Add(a, uint32(c+104))) = 2
	*(*int64)(unsafe.Add(a, uint32(c+96))) = 8589934592
	fw = c + 60
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	fx = fw
	goto aB
aD:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[22]))))
	if fA&3 == 1 {
		goto dA
	}
dB:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))))
	fB = lt&252 | 1
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))) = uint8(fB)
	cU = fB
	ag = g + 49380
	goto aE
dA:
	ls = fA&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[22]))) = uint8(ls)
	goto dB
aF:
	m.StepsLeft = b - 1
	Fn3798(m, g, af)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		j = g
		k = af
		l = cU
		n = U
		o = ag
		p = V
		q = d
		r = W
		s = X
		t = f
		u = 9
		goto a
	}
	goto aG
aH:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	fC = 3
	if lx&fC == fC {
		goto dC
	}
dD:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 16
	lT = *(*int32)(unsafe.Add(a, _consts[19]))
	lU = *(*int32)(unsafe.Add(a, uint32(lT+24)))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(lU)+uint32(_consts[22]))))
	if lV&8 != 0 {
		goto dE
	}
dF:
	c1 = *(*int32)(unsafe.Add(a, uint32(f+24)))
	lX = *(*int32)(unsafe.Add(a, uint32(c1+20)))
	fV = *(*int32)(unsafe.Add(a, uint32(c1+16)))
	bn = c1
	bo = base.B2i32((lX^-1)&fV == 0)
	c2 = fV
	goto aI
dC:
	ly = m.G0
	Y = ly - 16
	m.G0 = Y
	fD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	if fD != 0 {
		goto dG
	}
dH:
	m.StepsLeft = b - 1
	Fn8873(m, g+48)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + 16
	goto dD
dG:
	lz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	lA = *(*int32)(unsafe.Add(a, _consts[26]))
	if lA == 0 {
		goto dI
	}
	fE = fD
	cV = lz
dJ:
	lD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	fF = *(*int32)(unsafe.Add(a, _consts[32]))
	if fF == 0 {
		goto dK
	}
	fG = fF
dL:
	fH = *(*int32)(unsafe.Add(a, _consts[47]))
	fI = 0
	if fG <= fI {
		goto dM
	}
	fJ = fI
dN:
	J = fE + fJ
	ob = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(J))) = od
	lF = *(*int32)(unsafe.Add(a, uint32(J)))
	cW = *(*int32)(unsafe.Add(a, _consts[32]))
	if cW == 0 {
		goto dO
	}
	cX = cW
	bm = fH
	fK = cW
dP:
	cY = J + 12
	fL = *(*int32)(unsafe.Add(a, uint32(J+8)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = fL
	cZ = J + 4
	fM = 0
	if fK <= fM {
		goto dQ
	}
	fN = fM
dR:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lF + fN
	if cX != 0 {
		c0 = cX
		goto u
	}
	m.StepsLeft = b - 1
	lJ = Fn4499(m, Y+12)
	a = m.M
	b = m.StepsLeft
	fO = *(*int32)(unsafe.Add(a, _consts[32]))
	if fO != 0 {
		c0 = fO
		goto u
	}
	m.StepsLeft = b - 1
	lK = Fn4499(m, Y+12)
	a = m.M
	b = m.StepsLeft
	c0 = lK
u:
	lL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	fP = 0
	if fP < c0 {
		goto dS
	}
	fQ = fP - bm
dT:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lL + fQ
	lM = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = lM - bm
	fR = 24
	fS = cV + 4
	lN = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(J+fR))) = lN
	*(*int32)(unsafe.Add(a, uint32(fS))) = J
	fT = cV + 28
	lO = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = lO - 1
	lP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP+fR)))
	if lQ == 0 {
		goto v
	}
	lR = *(*int32)(unsafe.Add(a, _consts[32]))
	if lR != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	lS = Fn4499(m, Y+12)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))) = 0
	goto dH
dI:
	lB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	lC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	fE = lC
	cV = lB
	goto dJ
dK:
	m.StepsLeft = b - 1
	lE = Fn4499(m, Y+12)
	a = m.M
	b = m.StepsLeft
	fG = lE
	goto dL
dM:
	fJ = lD - fH
	goto dN
dO:
	m.StepsLeft = b - 1
	lG = Fn4499(m, Y+12)
	a = m.M
	b = m.StepsLeft
	lH = *(*int32)(unsafe.Add(a, _consts[47]))
	lI = *(*int32)(unsafe.Add(a, _consts[32]))
	cX = lI
	bm = lH
	fK = lG
	goto dP
dQ:
	fN = fL
	goto dR
dS:
	fQ = bm
	goto dT
dE:
	fU = f + 248
	lW = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = lW + 1
	goto dF
aJ:
	if bo != 0 {
		ah = bn
		goto aP
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	bp = lZ
	goto aK
aL:
	m.StepsLeft = b - 1
	l7 = Fn8006(m, bp, 0)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		j = bp
		k = bo
		l = c2
		n = U
		o = ag
		p = V
		q = d
		r = W
		s = X
		t = f
		u = 10
		goto a
	}
	fW = l7
	goto aM
aN:
	ma = *(*int32)(unsafe.Add(a, uint32(f+24)))
	fX = ma
	goto aO
aQ:
	mc = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	fY = *(*int32)(unsafe.Add(a, uint32(mc+12)))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(fY+22))))
	bq = fY
	ai = base.B2i32(md&8 == 0)
	goto aR
aS:
	if ai != 0 {
		c4 = ah
		bt = bq
		bu = ag
		goto aY
	}
	fZ = 8
	f0 = *(*int32)(unsafe.Add(a, uint32(f+fZ)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 524288
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 10
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ah
	mf = *(*int32)(unsafe.Add(a, uint32(ah+fZ)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = mf
	br = d + 20
	bs = bq + 16
	c3 = f0
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn9094(m, br, bs, 0)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		j = br
		k = bs
		l = ai
		n = U
		o = c3
		p = V
		q = d
		r = W
		s = X
		t = f
		u = 11
		goto a
	}
	goto aV
aW:
	mj = *(*int32)(unsafe.Add(a, uint32(f+24)))
	f1 = mj
	goto aX
aZ:
	aj = *(*int32)(unsafe.Add(a, uint32(c4+24)))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[22]))))
	f2 = ml & 16
	if f2 != 0 {
		f9 = f2
		do = bt
		dp = ai
		dq = U
		dr = bu
		ds = V
		dt = d
		du = W
		dv = X
		bF = aj
		goto bc
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	mm = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if mm == -1 {
		dy = f3
		gh = bt
		gi = ai
		gj = U
		gk = bu
		gl = V
		gm = d
		gn = W
		gp = X
		gq = aj
		goto bi
	}
	f4 = f3
	f5 = aj
	goto a0
a1:
	m.G0 = aw - -64
	m.StepsLeft = b
	return av
a3:
	mp = *(*int32)(unsafe.Add(a, _consts[20]))
	bD = mp
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn3986(m, bD, 16810801, 0)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		j = bD
		k = c5
		l = c6
		n = c7
		o = c8
		p = c9
		q = da
		r = db
		s = dc
		t = dd
		u = 12
		goto a
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	mu = m.G1
	if mu == 2 {
		goto dU
	}
	dn = bE
dV:
	mB = m.G1
	mC = m.G1
	if mC == 2 {
		goto dW
	}
	f7 = 0
dX:
	if base.B2i32(mB == 0)|base.B2i32(f7 == 0) != 0 {
		goto dY
	}
dZ:
	mK = m.G1
	if mK == 0 {
		goto d0
	}
d1:
	mV = m.G1
	if mV == 1 {
		j = bE
		k = de
		l = df
		n = dg
		o = dh
		p = di
		q = dj
		r = dk
		s = dl
		t = dm
		u = 13
		goto a
	}
	goto ba
dU:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 4
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	dn = mA
	goto dV
d2:
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = 0
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	f8 = 4
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + f8
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = dn
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + f8
	goto d1
dW:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 4
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	f7 = mI
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn4127(m, dn, 6, 10)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		goto d2
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	ga = 76
	mY = *(*int32)(unsafe.Add(a, uint32(bF+ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(mY+24)))
	*(*int32)(unsafe.Add(a, uint32(gb+ga))) = 5
	bG = gb
	goto be
bf:
	m0 = m.G1
	if m0 == 2 {
		goto d3
	}
	dw = bG
d4:
	m7 = m.G1
	if m7 == 2 {
		goto d5
	}
	gc = 0
d6:
	ne = m.G1
	if ne == 0 {
		goto d7
	}
	dx = dw
d8:
	ng = m.G1
	gf = 0
	if base.B2i32(ng == gf)|base.B2i32(gc == gf) != 0 {
		goto d9
	}
ea:
	ni = m.G1
	if ni == 0 {
		goto eb
	}
ec:
	nt = m.G1
	if nt == 1 {
		j = bG
		k = do
		l = dp
		n = dq
		o = dr
		p = ds
		q = dt
		r = du
		s = dv
		t = bF
		u = 14
		goto a
	}
	goto bg
d3:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 4
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	dw = m6
	goto d4
ed:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = 0
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	gg = 4
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + gg
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = dx
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + gg
	goto ec
d5:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	gc = nd
	goto d6
d7:
	gd = *(*int32)(unsafe.Add(a, uint32(dw+12)))
	ge = 8
	*(*int32)(unsafe.Add(a, uint32(gd+16))) = ge
	nf = *(*int32)(unsafe.Add(a, uint32(gd+ge)))
	dx = nf
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn9654(m, dx)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		goto ed
	}
	goto ea
eb:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	nw = m.G1
	if nw == 2 {
		goto ee
	}
	dz = dy
ef:
	nD = m.G1
	nE = m.G1
	if nE == 2 {
		goto eg
	}
	gr = 0
eh:
	if base.B2i32(nD == 0)|base.B2i32(gr == 0) != 0 {
		goto ei
	}
ej:
	nM = m.G1
	if nM == 0 {
		goto ek
	}
el:
	nX = m.G1
	if nX == 1 {
		j = dy
		k = gh
		l = gi
		n = gj
		o = gk
		p = gl
		q = gm
		r = gn
		s = gp
		t = gq
		u = 15
		goto a
	}
	goto bk
ee:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 4
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	dz = nC
	goto ef
em:
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = 0
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	gs = 4
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + gs
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = dz
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + gs
	goto el
eg:
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH - 4
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	gr = nK
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn4127(m, dz, 6, 10)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == 1 {
		goto em
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ii, ij, ik, il, im, J, in, io, ip, iq, ir, is, it, iu, iv int32
	var aC, K, R, S, ea, a0, eb, a1, a2, iw, ix, iy, iz, iA, iB, iC int32
	var T, iD, iE, ec, aD, z, iF, ed, iG, ee, ef, iH, iI, b1, iJ, U int32
	var iK, eg, iL, iM, iN, iO, iP, eh, iQ, iR, ad, ei, iS, iT, iU, iV int32
	var iW, iX, iY, ej, iZ, i0, b2, i1, i2, b3, i3, ek, el, i4, i5, em int32
	var en, i6, i7, i8, i9, ja, jb, jc, eo, jd, je, jf, ep, eq, jg, V int32
	var jh, er, ji, es, jj, et, a3, aE, ar, jk, eu, ev, a4, b4, jl, ew int32
	var jm, jn, a5, jo, ex, ey, ez, as, b5, at, jp, eA, jq, eB, aF, jr int32
	var js, jt, ju, jv, jw, A, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, jI, jJ, ae, eC, eD, eE, eF, eG, eH, eI, au, eJ, b6, eK, eL int32
	var jK, jL, jM, jN, jO, jP, jQ, eM, jR, eN, eO, eP, c, jS, eQ, eR int32
	var a6, a7, b7, jT, eS, b8, eT, eU, eV, eW, a8, eX, eY, eZ, e0, e1 int32
	var e2, b9, e3, a9, B, ba, h, aG, W, F, X, bb, af, jU, e4, jV int32
	var u, ca, jW, cb, e5, jX, e6, e7, e8, jY, cc, cd, e9, aH, fa, aI int32
	var fb, fc, aJ, fd, ag, ce, fe, cf, ff, fg, fh, cg, ch, fi, ci, fj int32
	var bc, fk, Y, cj, fl, L, bd, jZ, j0, fm, j1, j2, j3, fn, fo, j4 int32
	var be, ah, fp, ck, j5, cl, v, G, E, av, j6, fq, j7, j8, fr, bf int32
	var j9, bg, bh, ai, ka, fs, kb, kc, aj, kd, ft, ke, fu, fv, fw, aK int32
	var kf, aw, kg, cm, fx, fy, cn, fz, co, kh, cp, fA, fB, cq, ki, fC int32
	var fD, kj, N, bi, kk, cr, kl, cs, ct, km, fE, fF, cu, kn, cv, fG int32
	var fH, fI, fJ, cw, fK, ko, fL, kp, fM, cx, fN, kq, kr, fO, cy, cz int32
	var ks, cA, kt, cB, ku, cC, kv, cD, ax, fP, fQ, fR, fS, cE, fT, fU int32
	var fV, cF, fW, fX, kw, aL, cG, bj, cH, fY, bk, kx, fZ, f0, f1, f2 int32
	var f3, f4, cI, f5, f6, aM, bl, cJ, f7, ky, kz, ay, cK, f8, cL, f9 int32
	var kA, cM, cN, cO, cP, cQ, cR, cS, cT, kB, ga, gb, gc, ak, al, am int32
	var an, ao, ap, Z, aq, kC, cU, cV, gd, kD, bm, bn, kE, ge, cW, cX int32
	var kF, gf, I, kG, kH, kI, kJ, kK, kL, kM, C, kN, kO, kP, cY, cZ int32
	var c0, c1, c2, gg, gh, c3, c4, c5, gi, kQ, aa, az, f, i, ab, bo int32
	var w, d, x, y, kR, kS, bp, kT, gj, kU, gk, kV, bq, kW, kX, kY int32
	var br, kZ, gl, gm, bs, k0, k1, k2, c6, k3, c7, bt, k4, k5, k6, bu int32
	var c8, k7, k8, k9, la, lb, lc, c9, ld, le, lf, bv, da, db, lg, lh int32
	var li, lj, lk, ll, lm, dc, ln, gn, lo, lp, dd, lq, gp, lr, ls, gq int32
	var gr, lt, lu, lv, lw, lx, ly, de, lz, lA, lB, lC, lD, gs, gt, e int32
	var lE, lF, bw, lG, bx, lH, gu, by, lI, df, aA, gv, gw, gx, gy, dg int32
	var gz, gA, gB, dh, gC, gD, lJ, aN, gE, gF, gG, gH, lK, lL, di, bz int32
	var bA, lM, gI, lN, lO, lP, lQ, lR, bB, lS, lT, lU, lV, bC, dj, dk int32
	var gJ, lW, lX, lY, lZ, l4, l5, l6, gK, l7, l8, dl, l9, gL, ma, mb int32
	var gM, mc, md, me, mf, mg, mh, mi, bD, mj, mk, ml, gN, mm, aB, mn int32
	var gO, mo, mp, dm, bE, ac, mq, mr, ms, dn, mt, bF, mu, mv, mw, bG int32
	var bH, mx, my, mz, mA, mB, mC, do, mD, mE, mF, bI, dp, dq, mG, mH int32
	var mI, mJ, mK, mL, mM, dr, mN, gP, mO, mP, ds, mQ, gQ, mR, mS, gR int32
	var gS, mT, mU, mV, mW, mX, mY, dt, mZ, m0, m1, m2, m3, H, gT, m4 int32
	var m5, aO, gU, m6, gV, m7, m8, m9, na, nb, gW, nc, nd, bJ, gX, ne int32
	var du, nf, ng, nh, ni, nj, nk, nl, nm, gY, nn, no, dv, np, gZ, nq int32
	var nr, dw, ns, nt, nu, nv, nw, nx, g0, ny, nz, nA, g1, nB, bK, nC int32
	var g2, dx, nD, nE, nF, aP, nG, g3, nH, g4, nI, nJ, nK, nL, nM, dy int32
	var nN, nO, nP, bL, dz, dA, nQ, nR, nS, nT, nU, nV, nW, nX, g5, g6 int32
	var nY, nZ, g7, n0, n1, n2, n3, n4, n5, n6, dB, n7, n8, n9, g8, oa int32
	var g9, bM, ob, oc, od, oe, of, og, ha, oh, oi, aQ, aR, oj, ok, ol int32
	var om, on, oo, op, dC, oq, hb, or, hc, hd, os, ot, dD, ou, bN, ov int32
	var ow, dE, ox, oy, he, oz, hf, oA, hg, hh, hi, oB, oC, oD, oE, oF int32
	var oG, hj, oH, oI, oJ, dF, oK, hk, D, dG, oL, hl, dH, aS, oM, hm int32
	var oN, bO, oO, oP, oQ, oR, oS, bP, oT, oU, oV, oW, O, hn, ho, dI int32
	var oX, oY, oZ, o0, o1, o2, o3, dJ, o4, o5, hp, hq, bQ, dK, o6, hr int32
	var dL, o7, hs, o8, o9, dM, pa, ht, pb, pc, pd, pe, hu, bR, dN, dO int32
	var pf, pg, hv, ph, dP, pi, pj, hw, hx, hy, hz, pk, pl, pm, pn, po int32
	var pp, bS, pq, pr, ps, hA, pt, hB, bT, pu, dQ, pv, hC, hD, hE, pw int32
	var px, dR, bU, py, pz, pA, pB, pC, pD, hF, pE, pF, aT, aU, pG, pH int32
	var pI, pJ, pK, pL, pM, dS, pN, hG, pO, hH, hI, pP, pQ, dT, pR, bV int32
	var pS, pT, dU, pU, pV, hJ, pW, hK, pX, hL, hM, hN, pY, pZ, p0, p1 int32
	var p2, p3, hO, p4, p5, p6, dV, p7, hP, p8, hQ, dW, aV, p9, hR, qa int32
	var bW, qb, qc, qd, qe, qf, bX, qg, qh, qi, qj, P, hS, hT, dX, qk int32
	var ql, qm, qn, qo, qp, qq, dY, qr, qs, hU, hV, bY, dZ, qt, hW, d0 int32
	var qu, hX, qv, qw, d1, qx, hY, qy, qz, qA, qB, hZ, bZ, d2, d3, qC int32
	var qD, h0, qE, d4, qF, qG, h1, h2, h3, h4, qH, qI, qJ, qK, qL, qM int32
	var b0, qN, qO, qP, h5, qQ, h6, d5, qR, qS, d6, qT, qU, qV, qW, qX int32
	var qY, h7, qZ, q0, aW, aX, q1, q2, q3, q4, q5, q6, q7, d7, q8, h8 int32
	var q9, h9, ia, ra, rb, ib, rc, d8, rd, re, d9, rf, rg, ic, rh, ri int32
	var id, ie, ig, rj, rk, rl, rm, rn, ro, ih, rp, rq, rr, rs, rt, aY int32
	var aZ, ru, j, k, l, n, o, p, q, r, s, t, rv, rw, rx, ry int32
	var rz, rA, Q, rB, rC, rD int32
	_ = rg
	g = 0
	ii = m.G1
	if ii == 2 {
		goto W
	}
	aC = l0
	K = l1
	R = l2
	S = l3
	ea = g
	a0 = g
	eb = g
	a1 = g
	a2 = g
X:
	iw = m.G1
	if iw == 2 {
		goto Y
	}
	T = g
Z:
	iD = m.G1
	if iD == 0 {
		goto aa
	}
	aD = ea
	z = eb
ab:
	iF = m.G1
	if aD != 0 {
		goto ac
	}
	ed = 1
ad:
	if ed != 0 {
		goto ae
	}
	U = aC
af:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(T == 1) != 0 {
		goto ag
	}
	V = aD
ah:
	jh = m.G1
	if jh == 0 {
		goto ai
	}
	a3 = a0
	aE = a1
	ar = a2
aj:
	jk = m.G1
	if jk == 0 {
		goto ak
	}
	a4 = V
	b4 = a3
al:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(T == 2) != 0 {
		goto am
	}
	a5 = a4
an:
	jo = m.G1
	if jo == 0 {
		goto ao
	}
	ey = b4
	ez = aE
ap:
	as = a5
	b5 = ey
	at = ez
r:
	jp = m.G1
	if jp == 0 {
		goto aq
	}
	aF = b5
ar:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(T == 3) != 0 {
		goto as
	}
	aa = U
	az = K
	f = R
	i = S
	ab = as
	bo = aF
	w = T
	d = z
	x = at
	y = ar
at:
	kR = m.G1
	if kR == 0 {
		goto au
	}
	bp = bo
av:
	kT = m.G1
	if kT == 0 {
		goto aw
	}
	bq = bp
ax:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(w == 4) != 0 {
		goto ay
	}
	br = bq
az:
	kZ = m.G1
	if kZ == 0 {
		goto aA
	}
	gm = br
aB:
	bs = gm
s:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(w == 5) != 0 {
		goto aC
	}
	c6 = aa
aD:
	k3 = m.G1
	if k3 == 0 {
		aY = c6
		aZ = d
		goto f
	}
	c7 = c6
	bt = bs
t:
	k4 = m.G1
	if k4 == 0 {
		goto aE
	}
	bu = c7
	c8 = az
aF:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(w == 6) != 0 {
		goto aG
	}
aH:
	lD = m.G1
	if lD == 0 {
		goto aI
	}
	gs = bu
	gt = c8
	e = bt
aJ:
	lE = m.G1
	if lE == 0 {
		goto aK
	}
	bz = gs
	bA = gt
aL:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(w == 7) != 0 {
		goto aM
	}
	aB = bz
aN:
	mn = m.G1
	if mn == 0 {
		goto aO
	}
	bE = bA
	ac = ab
aP:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(w == 8) != 0 {
		goto aQ
	}
	dn = bE
aR:
	mt = m.G1
	if mt != 0 {
		goto aS
	}
	bF = base.B2i32(0 <= dn)
aT:
	mu = m.G1
	if mu == 0 {
		goto aU
	}
	bG = aB
	bH = bF
aV:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(w == 9) != 0 {
		goto aW
	}
aX:
	m3 = m.G1
	if m3 == 0 {
		goto aY
	}
	H = bG
	gT = bH
aZ:
	m4 = m.G1
	m5 = m.G1
	if m5 != 0 {
		goto a0
	}
	aO = base.B2i32(f == 0)
a1:
	if aO != 0 {
		goto a2
	}
	gU = 1
a3:
	if gU == 0 {
		D = H
		dG = aO
		goto u
	}
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(w == 10) != 0 {
		goto a4
	}
	bK = aO
a5:
	nC = m.G1
	if nC == 0 {
		goto a6
	}
	dx = bK
a7:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(w == 11) != 0 {
		goto a8
	}
	aP = dx
a9:
	nG = m.G1
	if aP != 0 {
		goto ba
	}
	g3 = 1
bb:
	if g3 != 0 {
		goto bc
	}
	bM = H
bd:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(w == 13) != 0 {
		goto be
	}
	hk = aP
bf:
	D = bM
	dG = hk
u:
	oL = m.G1
	if oL == 0 {
		goto bg
	}
	dH = dG
	aS = ac
bh:
	oM = m.G1
	if aS != 0 {
		goto bi
	}
	hm = 1
bj:
	if hm != 0 {
		goto bk
	}
	bT = aS
bl:
	pu = m.G1
	if pu != 0 {
		goto bm
	}
	dQ = base.B2i32(bT != 3145728)
bn:
	pv = m.G1
	if pv == 0 {
		goto bo
	}
	bU = dQ
bp:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(w == 15) != 0 {
		goto bq
	}
	hP = bU
br:
	p8 = m.G1
	if p8 == 0 {
		goto bs
	}
	dW = hP
	aV = bT
bt:
	p9 = m.G1
	if aV != 0 {
		goto bu
	}
	hR = 1
bv:
	if hR != 0 {
		goto bw
	}
	d5 = aV
bx:
	qR = m.G1
	if qR == 0 {
		goto by
	}
	d6 = dW
bz:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(w == 17) != 0 {
		goto bA
	}
k:
	rt = m.G1
	if rt == 0 {
		goto bB
	}
bC:
	aY = D
	aZ = d
f:
	ru = m.G1
	if ru == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 36
	im = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(J)))
	io = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(J)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(J)+20))
	is = *(*int32)(unsafe.Add(a, uint32(J)+24))
	it = *(*int32)(unsafe.Add(a, uint32(J)+28))
	iu = *(*int32)(unsafe.Add(a, uint32(J)+32))
	iv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aC = in
	K = iv
	R = io
	S = ip
	ea = ir
	a0 = iq
	eb = is
	a1 = it
	a2 = iu
	goto X
a:
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = t
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 4
	rA = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = s
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD + 36
	m.StepsLeft = b
	return 0
Y:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	T = iC
	goto Z
aa:
	iE = m.G0
	ec = iE - 160
	m.G0 = ec
	aD = base.B2i32(S != 1)
	z = ec
	goto ab
ac:
	ed = iF
	goto ad
ae:
	iG = m.G1
	ee = 0
	if base.B2i32(iG == ee)|base.B2i32(T == ee) != 0 {
		goto bE
	}
	b1 = aC
bF:
	iJ = m.G1
	if iJ == 0 {
		aY = b1
		aZ = z
		goto f
	}
	U = b1
	goto af
bE:
	ef = 1
	m.StepsLeft = b - 1
	iH = Fn4301(m, aC, K, R, ef)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == ef {
		j = aC
		k = K
		l = R
		n = S
		o = aD
		p = a0
		q = z
		r = a1
		s = a2
		t = 0
		goto a
	}
	b1 = iH
	goto bF
ag:
	eg = 0
	iL = m.G1
	if iL == 2 {
		goto bG
	}
	ad = K
	ei = eg
bH:
	iS = m.G1
	if iS == 2 {
		goto bI
	}
	ej = eg
bJ:
	iZ = m.G1
	if iZ == 0 {
		goto bK
	}
	b2 = ei
bL:
	i1 = m.G1
	if i1 == 0 {
		goto bM
	}
	b3 = b2
bN:
	i3 = m.G1
	ek = 0
	if base.B2i32(i3 == ek)|base.B2i32(ej == ek) != 0 {
		goto bO
	}
	em = ad
bP:
	en = em
bQ:
	i6 = m.G1
	if i6 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eq = 1
	jg = m.G1
	if jg == eq {
		j = U
		k = K
		l = R
		n = S
		o = aD
		p = a0
		q = z
		r = a1
		s = a2
		t = eq
		goto a
	}
	V = ep
	goto ah
bG:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 8
	iP = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(eh)))
	iR = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	ad = iQ
	ei = iR
	goto bH
bS:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = 0
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = ad
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = b3
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 8
	ep = 0
	goto v
bI:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	ej = iY
	goto bJ
bK:
	i0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	b2 = base.B2i32(i0&18432 == 2048)
	goto bL
bM:
	if b2 != 0 {
		en = ad
		goto bQ
	}
	m.StepsLeft = b - 1
	i2 = Fn6050(m, ad)
	a = m.M
	b = m.StepsLeft
	b3 = i2
	goto bN
bO:
	el = 1
	m.StepsLeft = b - 1
	i4 = Fn7525(m, b3, ad, el)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == el {
		goto bS
	}
	em = i4
	goto bP
bR:
	ep = en
	goto v
ai:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = V
	er = V + 16
	ji = *(*int32)(unsafe.Add(a, uint32(V)))
	es = ji & 8192
	if es != 0 {
		goto bT
	}
	et = er
bU:
	a3 = et
	aE = es
	ar = base.B2i32(U == 2)
	goto aj
bT:
	jj = *(*int32)(unsafe.Add(a, uint32(er)))
	et = jj
	goto bU
ak:
	if ar != 0 {
		as = V
		b5 = a3
		at = aE
		goto r
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	ev = base.B2i32(eu == 47)
	if eu == 47 {
		as = V
		b5 = ev
		at = aE
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = U
	a4 = z + 8
	b4 = ev
	goto al
am:
	ew = 2
	m.StepsLeft = b - 1
	jm = Fn4302(m, ew, a4)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		j = U
		k = K
		l = R
		n = S
		o = a4
		p = b4
		q = z
		r = aE
		s = ar
		t = ew
		goto a
	}
	a5 = jm
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a5
	ex = *(*int32)(unsafe.Add(a, uint32(a5)))
	ey = ex
	ez = ex & 8192
	goto ap
aq:
	eA = as + 16
	if at != 0 {
		goto bV
	}
	eB = eA
bW:
	aF = eB
	goto ar
bV:
	jq = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = jq
	goto bW
as:
	js = m.G1
	if js == 2 {
		goto bX
	}
	ae = aF
	eC = g
	eD = g
	eE = g
	eF = g
	eG = g
	eH = g
	eI = g
	au = g
	eJ = g
	b6 = g
	eK = g
	eL = g
bY:
	jK = m.G1
	if jK == 2 {
		goto bZ
	}
	eM = g
b0:
	jR = m.G1
	if jR == 0 {
		goto b1
	}
	eP = eD
	c = eE
b2:
	jS = m.G1
	if jS == 0 {
		goto b3
	}
	a7 = eP
	b7 = eG
b4:
	jT = m.G1
	if jT == 0 {
		goto b5
	}
	eX = eC
	eY = a7
	eZ = eF
	e0 = b7
	e1 = eH
	e2 = eI
	b9 = eJ
	e3 = eK
b6:
	a9 = ae
	B = eX
	ba = eY
	h = eZ
	aG = e0
	W = e1
	F = e2
	X = b6
	bb = e3
	af = eL
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = m.G1
	if jU == 0 {
		goto b7
	}
	u = a9
	ca = ba
b8:
	jW = m.G1
	if jW == 0 {
		goto b9
	}
	L = ca
	bd = aG
ca:
	jZ = m.G1
	if jZ == 0 {
		goto cb
	}
	cl = u
	v = B
	G = bd
	E = X
	av = af
cc:
	j6 = m.G1
	if j6 == 0 {
		goto cd
	}
	bh = cl
	ai = av
ce:
	ka = m.G1
	fs = 0
	if base.B2i32(ka == fs)|base.B2i32(eM == fs) != 0 {
		goto cf
	}
	aj = bh
cg:
	kd = m.G1
	if kd == 0 {
		goto ch
	}
	fv = aj
ci:
	fw = fv
	aK = ai
cj:
	kf = m.G1
	if kf == 0 {
		goto ck
	}
	fB = fw
	cq = aK
cl:
	ki = m.G1
	if ki == 0 {
		goto cm
	}
	N = fB
	bi = cq
cn:
	kk = m.G1
	if kk == 0 {
		goto co
	}
	fH = N
	fI = v
	fJ = G
	cw = E
	fK = bi
cp:
	ko = m.G1
	if ko == 0 {
		goto cq
	}
	cO = fH
	cP = fI
	cQ = h
	cR = fJ
	cS = cw
	cT = fK
w:
	kB = m.G1
	if kB == 0 {
		goto cr
	}
	gb = cQ
	gc = W
cs:
	ak = cO
	al = cP
	am = gb
	an = cR
	ao = gc
	ap = F
	Z = cS
	aq = cT
d:
	kC = m.G1
	if kC == 0 {
		goto ct
	}
	bm = ak
	bn = Z
m:
	kE = m.G1
	if kE != 0 {
		goto cu
	}
	ge = 18889076
cv:
	cW = bm
	cX = ge
x:
	kF = m.G1
	if kF == 0 {
		goto cw
	}
	gf = cW
cx:
	I = gf
b:
	kG = m.G1
	if kG == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kQ = m.G1
	if kQ == 1 {
		j = cY
		k = cZ
		l = c0
		n = c1
		o = c2
		p = gg
		q = c3
		r = c4
		s = c5
		t = 3
		goto a
	}
	aa = cY
	az = cZ
	f = c0
	i = c1
	ab = c2
	bo = gi
	w = gh
	d = c3
	x = c4
	y = c5
	goto at
bX:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 52
	jw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(jw)))
	jx = *(*int32)(unsafe.Add(a, uint32(A)))
	jy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(A)+20))
	jC = *(*int32)(unsafe.Add(a, uint32(A)+24))
	jD = *(*int32)(unsafe.Add(a, uint32(A)+28))
	jE = *(*int32)(unsafe.Add(a, uint32(A)+32))
	jF = *(*int32)(unsafe.Add(a, uint32(A)+36))
	jG = *(*int32)(unsafe.Add(a, uint32(A)+40))
	jH = *(*int32)(unsafe.Add(a, uint32(A)+44))
	jI = *(*int32)(unsafe.Add(a, uint32(A)+48))
	jJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ae = jx
	eC = jy
	eD = jz
	eE = jA
	eF = jB
	eG = jC
	eH = jD
	eI = jE
	au = jJ
	eJ = jF
	b6 = jG
	eK = jH
	eL = jI
	goto bY
cz:
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = 0
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + 4
	kM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = b9
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = bb
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = ai
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 52
	cY = U
	cZ = K
	c0 = R
	c1 = S
	c2 = as
	gg = aF
	gh = T
	c3 = z
	c4 = at
	c5 = ar
	gi = 0
	goto y
bZ:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	eM = jQ
	goto b0
b1:
	eN = m.G0
	eO = eN - 8208
	m.G0 = eO
	eP = eN
	c = eO
	goto b2
b3:
	if ae == 0 {
		goto cA
	}
	eQ = 4097
	m.StepsLeft = b - 1
	eR = Fn9823(m, ae, 0, eQ)
	a = m.M
	b = m.StepsLeft
	if eR != 0 {
		goto cB
	}
	a6 = eQ
cC:
	if a6 == 0 {
		goto cD
	}
	a7 = a6
	b7 = base.B2i32(4096 <= uint32(a6))
	goto b4
cA:
	*(*int32)(unsafe.Add(a, _consts[29])) = 28
	I = 0
	goto b
cB:
	a6 = eR - ae
	goto cC
cD:
	*(*int32)(unsafe.Add(a, _consts[29])) = 44
	I = 0
	goto b
b5:
	if b7 != 0 {
		bm = ae
		bn = b6
		goto m
	}
	eS = 4096 - a7
	b8 = a7 + 1
	eT = 0
	eU = base.B2i32(b8 == eT)
	if eU == eT {
		goto cE
	}
	eW = eU
cF:
	a8 = 0
	eX = eS
	eY = b8
	eZ = a8
	e0 = eW
	e1 = a8
	e2 = a8
	b9 = c - 1
	e3 = a8
	goto b6
cE:
	eV = eS + (c + 4096)
	base.MemoryCopy(m, eV, ae, b8)
	eW = eV
	goto cF
b7:
	e4 = B + (c + 4096)
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	u = e4
	ca = base.B2i32(jV != 47)
	goto b8
b9:
	if ca == 0 {
		goto cG
	}
	if u&3 == 0 {
		ag = u
		goto e
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if e9 == 0 {
		goto cH
	}
	if e9 != 47 {
		goto cI
	}
	cj = u
z:
	fl = cj - u
	L = fl
	bd = base.B2i32(W|fl == 0)
	goto ca
cG:
	cb = 1
	e5 = B + cb
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(e5+(c+4096)))))
	e6 = 47
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e6)
	if jX != e6 {
		cc = u
		cd = cb
		goto A
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	e8 = base.B2i32(e7 == 47)
	if e7 == 47 {
		cc = e8
		cd = cb
		goto A
	}
	jY = 47
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(jY)
	cc = e8
	cd = 2
A:
	ak = cc
	al = e5
	am = cd
	an = aG
	ao = 0
	ap = 0
	Z = X
	aq = af
	goto d
c:
	cj = Y
	goto z
e:
	ce = *(*int32)(unsafe.Add(a, uint32(ag)))
	fe = -2139062144
	if (16843008-ce|ce)&fe != fe {
		ci = ag
		goto B
	}
	cf = ag
	ff = ce
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = ff ^ 791621423
	fh = -2139062144
	if (16843008-fg|fg)&fh != fh {
		ci = cf
		goto B
	}
	cg = cf + 4
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	fi = -2139062144
	if (16843008-ch|ch)&fi == fi {
		cf = cg
		ff = ch
		goto cJ
	}
	ci = cg
B:
	fj = ci - 1
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = fj + 1
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if fk == 0 {
		Y = bc
		goto c
	}
	if fk != 47 {
		fj = bc
		goto cK
	}
	Y = bc
	goto c
cI:
	aH = u + 1
	if aH&3 == 0 {
		goto cL
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if fa == 0 {
		Y = aH
		goto c
	}
	if fa == 47 {
		Y = aH
		goto c
	}
	aI = u + 2
	if aI&3 == 0 {
		goto cM
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if fb == 0 {
		Y = aI
		goto c
	}
	if fb == 47 {
		Y = aI
		goto c
	}
	fc = 3
	aJ = u + fc
	if aJ&fc == 0 {
		goto cN
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if fd == 0 {
		Y = aJ
		goto c
	}
	if fd == 47 {
		Y = aJ
		goto c
	}
	ag = u + 4
	goto e
cH:
	cj = u
	goto z
cL:
	ag = aH
	goto e
cM:
	ag = aI
	goto e
cN:
	ag = aJ
	goto e
cb:
	if bd != 0 {
		fH = u
		fI = B
		fJ = bd
		cw = X
		fK = af
		goto cp
	}
	j0 = base.B2i32(L != 1)
	if L != 1 {
		goto cO
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	j1 = base.B2i32(fm != 46)
	if fm == 46 {
		ak = j1
		al = B + 1
		am = h
		an = j0
		ao = W
		ap = F
		Z = X
		aq = af
		goto d
	}
cO:
	if h == 0 {
		be = B
		ah = L
		goto C
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+h-1))))
	if j2 == 47 {
		be = B
		ah = L
		goto C
	}
	j3 = base.B2i32(B == 0)
	if B == 0 {
		bm = j3
		bn = X
		goto m
	}
	fn = 1
	fo = B - fn
	j4 = 47
	*(*uint8)(unsafe.Add(a, uint32(fo+(c+4096)))) = uint8(j4)
	be = fo
	ah = L + fn
C:
	fp = 18889076
	ck = ah + h
	if 4095 < uint32(ck) {
		cW = ah
		cX = fp
		goto x
	}
	if ah != 0 {
		goto cP
	}
cQ:
	j5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c+ck))) = uint8(j5)
	cl = base.B2i32(L != 2)
	v = ah + be
	G = ck
	E = fp
	av = 1
	goto cc
cP:
	base.MemoryCopy(m, c+h, c+4096+be, ah)
	goto cQ
cd:
	if cl != 0 {
		bg = av
		goto n
	}
	fq = v + (c + 4096)
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(fq-2))))
	if j7 != 46 {
		bg = av
		goto n
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(fq-1))))
	if j8 != 46 {
		bg = av
		goto n
	}
	fr = base.B2i32(uint32(F*3) < uint32(h))
	if fr == 0 {
		goto cR
	}
	bf = 0
	j9 = base.B2i32(W == bf)
	if W == bf {
		fw = j9
		aK = bf
		goto cj
	}
	bg = bf
n:
	bh = c + 4096
	ai = bg
	goto ce
cR:
	ak = fr
	al = v
	am = G
	an = G
	ao = W
	ap = F + 1
	Z = E
	aq = av
	goto d
cf:
	m.StepsLeft = b - 1
	kb = Fn9730(m, c, bh, v)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		goto cz
	}
	aj = kb
	goto cg
ch:
	if aj == v {
		cW = aj
		cX = E
		goto x
	}
	if aj == 0 {
		goto cS
	}
	if 0 <= aj {
		N = aj
		bi = ai
		goto cn
	}
	ft = 0
	ke = *(*int32)(unsafe.Add(a, _consts[29]))
	if ke != 28 {
		I = ft
		goto b
	}
	if ai != 0 {
		fB = ft
		cq = ai
		goto cl
	}
	fu = base.B2i32(h == 0)
	if h == 0 {
		cO = fu
		cP = v
		cQ = h
		cR = G
		cS = E
		cT = ai
		goto w
	}
	fv = fu
	goto ci
cS:
	*(*int32)(unsafe.Add(a, _consts[29])) = 44
	I = 0
	goto b
ck:
	aw = h
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(aw+b9))))
	if kg != 47 {
		goto cU
	}
	cn = 0
	fz = base.B2i32(aw != 1)
	if fz == cn {
		goto cV
	}
	co = aw - 1
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if kh == 47 {
		goto cW
	}
	cp = co
cX:
	if aw != 2 {
		goto cY
	}
	fA = cp
cZ:
	ak = co
	al = v
	am = fA
	an = cp
	ao = cn
	ap = F
	Z = E
	aq = aK
	goto d
cU:
	cm = aw - 1
	fx = 0
	fy = base.B2i32(cm == fx)
	if fy == fx {
		aw = cm
		goto cT
	}
	cO = fy
	cP = v
	cQ = cm
	cR = G
	cS = E
	cT = aK
	goto w
cV:
	ak = fz
	al = v
	am = 1
	an = G
	ao = cn
	ap = F
	Z = E
	aq = aK
	goto d
cW:
	cp = 2
	goto cX
cY:
	fA = co
	goto cZ
cm:
	if L != 0 {
		goto c0
	}
	fC = h
c1:
	fD = v + (c + 4096)
	kj = int32(*(*int8)(unsafe.Add(a, uint32(fD))))
	ak = fD
	al = v
	am = fC
	an = G
	ao = kj
	ap = F
	Z = E
	aq = cq
	goto d
c0:
	fC = G
	goto c1
co:
	cr = bb + 1
	if cr == 40 {
		goto c2
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(N+c+4095))))
	if kl == 47 {
		goto c3
	}
	fE = G
	fF = v
c4:
	cu = fF - N
	kn = base.B2i32(N == 0)
	if N == 0 {
		a9 = N
		B = cu
		ba = kn
		aG = fE
		X = E
		bb = cr
		af = bi
		goto l
	}
	cv = c + 4096
	fG = cu + cv
	base.MemoryCopy(m, fG, cv, N)
	a9 = N
	B = cu
	ba = cv
	aG = fG
	X = E
	bb = cr
	af = bi
	goto l
c2:
	*(*int32)(unsafe.Add(a, _consts[29])) = 32
	I = 0
	goto b
c3:
	cs = v
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = cs + 1
	km = int32(*(*uint8)(unsafe.Add(a, uint32(cs+(c+4096)))))
	if km == 47 {
		cs = ct
		goto c5
	}
	fE = ct
	fF = ct - 1
	goto c4
cq:
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(fL)
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if kp == 47 {
		cL = h
		goto D
	}
	fM = c + 4096
	cx = *(*int32)(unsafe.Add(a, _consts[48]))
	if fM == 0 {
		goto c6
	}
	m.StepsLeft = b - 1
	kq = Fn9833(m, cx)
	a = m.M
	b = m.StepsLeft
	if 4097 < uint32(kq+1) {
		goto c7
	}
	m.StepsLeft = b - 1
	kr = Fn9829(m, fM, cx)
	a = m.M
	b = m.StepsLeft
	fO = kr
c8:
	cy = fO
E:
	if cy == 0 {
		I = fL
		goto b
	}
	cz = c + 4096
	if cz&3 == 0 {
		ax = cz
		goto g
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))))
	if ks == 0 {
		goto c9
	}
	cA = c + 4097
	if cA&3 == 0 {
		ax = cA
		goto g
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	if kt == 0 {
		aL = cA
		goto h
	}
	cB = c + 4098
	if cB&3 == 0 {
		ax = cB
		goto g
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))))
	if ku == 0 {
		aL = cB
		goto h
	}
	cC = c + 4099
	if cC&3 == 0 {
		ax = cC
		goto g
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	if kv == 0 {
		aL = cC
		goto h
	}
	cD = c + 4100
	if cD&3 != 0 {
		aL = cD
		goto h
	}
	ax = cD
g:
	fP = ax - 5
	fQ = ax - 4
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = 4
	fS = fP + fR
	cE = fQ + fR
	fT = *(*int32)(unsafe.Add(a, uint32(cE)))
	fU = -2139062144
	if (16843008-fT|fT)&fU == fU {
		fP = fS
		fQ = cE
		goto da
	}
	fV = fS
	cF = cE
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = 1
	fX = fV + fW
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if kw != 0 {
		fV = fX
		cF = cF + fW
		goto db
	}
	aL = fX
h:
	cG = aL - cz
dc:
	if F == 0 {
		goto dd
	}
	bj = cG
	cH = 0
	fY = F
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(bj) {
		goto df
	}
	f1 = bj
dg:
	f2 = f1
	f3 = 0
dh:
	f4 = cH + 2
	if uint32(f4) < uint32(h) {
		goto di
	}
	cI = f4
dj:
	f5 = f2 + f3
	f6 = fY - 1
	if f6 != 0 {
		bj = f5
		cH = cI
		fY = f6
		goto de
	}
	aM = f5
	bl = cI
dk:
	cJ = h - bl
	if bl == h {
		ay = aM
		goto F
	}
	f7 = aM + (c + 4096)
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(f7-1))))
	if ky == 47 {
		ay = aM
		goto F
	}
	kz = 47
	*(*uint8)(unsafe.Add(a, uint32(f7))) = uint8(kz)
	ay = aM + 1
F:
	cK = cJ + ay
	if uint32(cK-4095) < 4294963200 {
		bm = cJ
		bn = cw
		goto m
	}
	f8 = cJ + 1
	if f8 != 0 {
		goto dl
	}
dm:
	if ay == 0 {
		cL = cK
		goto D
	}
	base.MemoryCopy(m, c, c+4096, ay)
	cL = cK
D:
	if au != 0 {
		goto dn
	}
	m.StepsLeft = b - 1
	kA = Fn9833(m, c)
	a = m.M
	b = m.StepsLeft
	cM = kA + 1
	m.StepsLeft = b - 1
	cN = Fn9841(m, cM)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		goto G
	}
	if cM == 0 {
		goto G
	}
	base.MemoryCopy(m, cN, c, cM)
G:
	I = cN
	goto b
c6:
	m.StepsLeft = b - 1
	fN = Fn9831(m, cx)
	a = m.M
	b = m.StepsLeft
	if fN != 0 {
		fO = fN
		goto c8
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 48
	cy = 0
	goto E
c7:
	*(*int32)(unsafe.Add(a, _consts[29])) = 68
	cy = 0
	goto E
c9:
	cG = 0
	goto dc
dd:
	aM = cG
	bl = 0
	goto dk
df:
	bk = bj
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(c+4095+bk))))
	if kx == 47 {
		f2 = bk
		f3 = -1
		goto dh
	}
	fZ = 1
	f0 = bk - fZ
	if uint32(fZ) < uint32(f0) {
		bk = f0
		goto do
	}
	f1 = 1
	goto dg
di:
	cI = cH + 3
	goto dj
dl:
	base.MemoryCopy(m, ay+c, bl+c, f8)
	goto dm
dn:
	f9 = cL + 1
	if f9 != 0 {
		base.MemoryCopy(m, au, c, f9)
		I = au
		goto b
	}
	I = au
	goto b
cr:
	ga = 0
	gb = ga
	gc = ga
	goto cs
ct:
	cU = al
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = cU + 1
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(cU+(c+4096)))))
	kD = base.B2i32(gd == 47)
	if gd == 47 {
		cU = cV
		goto dp
	}
	a9 = kD
	B = cV - 1
	ba = cV
	h = am
	aG = an
	W = ao
	F = ap
	X = Z
	af = aq
	goto l
cu:
	ge = bn
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(cX))) = 37
	gf = 0
	goto cx
cy:
	m.G0 = c + 8208
	cY = U
	cZ = K
	c0 = R
	c1 = S
	c2 = as
	gg = aF
	gh = T
	c3 = z
	c4 = at
	c5 = ar
	gi = I
	goto y
au:
	if bo != 0 {
		gs = aa
		gt = az
		e = bo
		goto aJ
	}
	kS = *(*int32)(unsafe.Add(a, _consts[29]))
	bp = base.B2i32(kS == 58)
	goto av
aw:
	if bp != 0 {
		bs = bp
		goto s
	}
	gj = *(*int32)(unsafe.Add(a, _consts[29]))
	kU = base.B2i32(gj == 54)
	if gj == 54 {
		bs = kU
		goto s
	}
	gk = *(*int32)(unsafe.Add(a, _consts[29]))
	kV = base.B2i32(gk != 44)
	if gk != 44 {
		c7 = aa
		bt = kV
		goto t
	}
	bq = d + 8
	goto ax
ay:
	m.StepsLeft = b - 1
	kX = Fn4282(m, ab, bq)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		j = aa
		k = az
		l = f
		n = i
		o = ab
		p = bq
		q = d
		r = x
		s = y
		t = 4
		goto a
	}
	br = kX
	goto az
aA:
	gl = base.B2i32(br < 0)
	if br < 0 {
		c7 = aa
		bt = gl
		goto t
	}
	gm = gl
	goto aB
aC:
	m.StepsLeft = b - 1
	k1 = Fn4301(m, aa, az, f, i)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		j = aa
		k = az
		l = f
		n = i
		o = ab
		p = bs
		q = d
		r = x
		s = y
		t = 5
		goto a
	}
	c6 = k1
	goto aD
aE:
	k5 = base.B2i32(i == 0)
	if i == 0 {
		aY = 2
		aZ = d
		goto f
	}
	k6 = *(*int32)(unsafe.Add(a, _consts[29]))
	bu = k6
	c8 = k5
	goto aF
aG:
	k8 = m.G1
	if k8 == 2 {
		goto dq
	}
	bv = 16851495
	da = bu
	db = ab
dr:
	lg = m.G1
	if lg == 2 {
		goto ds
	}
	dc = 0
dt:
	ln = m.G1
	gn = 0
	if base.B2i32(ln == gn)|base.B2i32(dc == gn) != 0 {
		goto du
	}
	dd = bv
dv:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(dc == 1) != 0 {
		goto dw
	}
dx:
	ls = m.G1
	if ls == 0 {
		goto dy
	}
dz:
	lC = m.G1
	if lC == 1 {
		j = bu
		k = c8
		l = f
		n = i
		o = ab
		p = bt
		q = d
		r = x
		s = y
		t = 6
		goto a
	}
	goto aH
dq:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 12
	lc = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(c9)))
	le = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	bv = ld
	da = le
	db = lf
	goto dr
H:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = gr
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 4
	ly = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(de))) = gq
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = db
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 12
	goto dz
ds:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	dc = lm
	goto dt
du:
	m.StepsLeft = b - 1
	lo = Fn4092(m, bv, da, db)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		gq = bv
		gr = 0
		goto H
	}
	dd = lo
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn4115(m, dd)
	a = m.M
	b = m.StepsLeft
	gp = 1
	lr = m.G1
	if lr == gp {
		gq = dd
		gr = gp
		goto H
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	if e&3 == 0 {
		aA = e
		goto i
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if lF == 0 {
		goto dA
	}
	bw = e + 1
	if bw&3 == 0 {
		aA = bw
		goto i
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if lG == 0 {
		aN = bw
		goto j
	}
	bx = e + 2
	if bx&3 == 0 {
		aA = bx
		goto i
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if lH == 0 {
		aN = bx
		goto j
	}
	gu = 3
	by = e + gu
	if by&gu == 0 {
		aA = by
		goto i
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if lI == 0 {
		aN = by
		goto j
	}
	df = e + 4
	if df&3 != 0 {
		aN = df
		goto j
	}
	aA = df
i:
	gv = aA - 5
	gw = aA - 4
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = 4
	gy = gv + gx
	dg = gw + gx
	gz = *(*int32)(unsafe.Add(a, uint32(dg)))
	gA = -2139062144
	if (16843008-gz|gz)&gA == gA {
		gv = gy
		gw = dg
		goto dB
	}
	gB = gy
	dh = dg
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = 1
	gD = gB + gC
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if lJ != 0 {
		gB = gD
		dh = dh + gC
		goto dC
	}
	aN = gD
j:
	gE = aN - e
dD:
	gF = 0
	gG = *(*int32)(unsafe.Add(a, _consts[53]))
	if gG < gF {
		di = gF
		goto I
	}
	gH = gG & 16777215
	lK = *(*int32)(unsafe.Add(a, _consts[54]))
	if lK <= gH {
		di = 0
		goto I
	}
	lL = *(*int32)(unsafe.Add(a, uint32(gH<<4)+uint32(_consts[55])))
	di = lL
I:
	bz = gE
	bA = di
	goto aL
dA:
	gE = 0
	goto dD
aM:
	gI = 0
	lN = m.G1
	if lN == 2 {
		goto dE
	}
	bC = e
	dj = bz
	dk = bA
	gJ = gI
dF:
	lW = m.G1
	if lW == 2 {
		goto dG
	}
	gK = gI
dH:
	l7 = m.G1
	if l7 == 0 {
		goto dI
	}
	dl = gJ
dJ:
	l9 = m.G1
	gL = 0
	if base.B2i32(l9 == gL)|base.B2i32(gK == gL) != 0 {
		goto dK
	}
	gM = bC
dL:
	mc = m.G1
	if mc == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	mm = m.G1
	if mm == 1 {
		j = bz
		k = bA
		l = f
		n = i
		o = ab
		p = e
		q = d
		r = x
		s = y
		t = 7
		goto a
	}
	aB = gN
	goto aN
dE:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 16
	lR = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(bB)))
	lT = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = lS
	dj = lT
	dk = lU
	gJ = lV
	goto dF
dN:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = 0
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = dl
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 16
	gN = 0
	goto J
dG:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 4
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	gK = l6
	goto dH
dI:
	l8 = *(*int32)(unsafe.Add(a, _consts[56]))
	dl = l8
	goto dJ
dK:
	m.StepsLeft = b - 1
	ma = Fn7520(m, dl, bC, dj, dk)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		goto dN
	}
	gM = ma
	goto dL
dM:
	gN = gM
	goto J
aO:
	m.StepsLeft = b - 1
	Fn9842(m, e)
	a = m.M
	b = m.StepsLeft
	gO = aB + 16
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if mo&32 != 0 {
		goto dO
	}
	dm = gO
dP:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = dm
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = d + 8
	bE = d + 152
	ac = dm
	goto aP
dO:
	mp = *(*int32)(unsafe.Add(a, uint32(gO)))
	dm = mp
	goto dP
aQ:
	m.StepsLeft = b - 1
	mr = Fn8085(m, 2386, bE, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		j = aB
		k = bE
		l = f
		n = i
		o = ac
		p = e
		q = d
		r = x
		s = y
		t = 8
		goto a
	}
	dn = mr
	goto aR
aS:
	bF = dn
	goto aT
aU:
	if bF != 0 {
		H = aB
		gT = bF
		goto aZ
	}
	if i == 0 {
		aY = 2
		aZ = d
		goto f
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mw = *(*int32)(unsafe.Add(a, _consts[29]))
	bG = mw
	bH = mv
	goto aV
aW:
	my = m.G1
	if my == 2 {
		goto dQ
	}
	bI = 16851495
	dp = bG
	dq = bH
dR:
	mG = m.G1
	if mG == 2 {
		goto dS
	}
	dr = 0
dT:
	mN = m.G1
	gP = 0
	if base.B2i32(mN == gP)|base.B2i32(dr == gP) != 0 {
		goto dU
	}
	ds = bI
dV:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(dr == 1) != 0 {
		goto dW
	}
dX:
	mS = m.G1
	if mS == 0 {
		goto dY
	}
dZ:
	m2 = m.G1
	if m2 == 1 {
		j = bG
		k = bH
		l = f
		n = i
		o = ac
		p = e
		q = d
		r = x
		s = y
		t = 9
		goto a
	}
	goto aX
dQ:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 12
	mC = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(do)))
	mE = *(*int32)(unsafe.Add(a, uint32(do)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(do)+8))
	bI = mD
	dp = mE
	dq = mF
	goto dR
K:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = gS
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = gR
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = dq
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 12
	goto dZ
dS:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	dr = mM
	goto dT
dU:
	m.StepsLeft = b - 1
	mO = Fn4092(m, bI, dp, dq)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		gR = bI
		gS = 0
		goto K
	}
	ds = mO
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn4115(m, ds)
	a = m.M
	b = m.StepsLeft
	gQ = 1
	mR = m.G1
	if mR == gQ {
		gR = ds
		gS = gQ
		goto K
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	aO = gT
	goto a1
a2:
	gU = m4
	goto a3
a4:
	gV = 0
	m7 = m.G1
	if m7 == 2 {
		goto d0
	}
	bJ = H
	gX = gV
d1:
	ne = m.G1
	if ne != 0 {
		goto d2
	}
	du = 0
d3:
	nf = m.G1
	ng = m.G1
	if ng == 2 {
		goto d4
	}
	gY = gV
d5:
	if base.B2i32(nf == 0)|base.B2i32(gY == 0) != 0 {
		goto d6
	}
	dv = bJ
d7:
	np = m.G1
	if np == 0 {
		goto d8
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	nB = m.G1
	if nB == 1 {
		j = H
		k = aO
		l = f
		n = i
		o = ac
		p = e
		q = d
		r = x
		s = y
		t = 10
		goto a
	}
	bK = g1
	goto a5
d9:
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = 0
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 4
	nx = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = bJ
	*(*int32)(unsafe.Add(a, uint32(g0)+4)) = du
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 8
	g1 = 0
	goto L
d0:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 8
	nb = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(nb)))
	nc = *(*int32)(unsafe.Add(a, uint32(gW)))
	nd = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	bJ = nc
	gX = nd
	goto d1
d2:
	du = gX
	goto d3
d4:
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj - 4
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	gY = nm
	goto d5
d6:
	m.StepsLeft = b - 1
	nn = Fn3561(m, bJ)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		goto d9
	}
	dv = nn
	goto d7
d8:
	if dv < 0 {
		dw = du
		goto M
	}
	gZ = dv & 16777215
	nq = *(*int32)(unsafe.Add(a, _consts[54]))
	if nq <= gZ {
		dw = 0
		goto M
	}
	nr = *(*int32)(unsafe.Add(a, uint32(gZ<<4)+uint32(_consts[55])))
	dw = nr
M:
	g1 = dw
	goto L
a6:
	g2 = base.B2i32(bK == f)
	if bK == f {
		D = H
		dG = g2
		goto u
	}
	dx = g2
	goto a7
a8:
	m.StepsLeft = b - 1
	nE = Fn7535(m, H)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		j = H
		k = dx
		l = f
		n = i
		o = ac
		p = e
		q = d
		r = x
		s = y
		t = 11
		goto a
	}
	aP = nE
	goto a9
ba:
	g3 = nG
	goto bb
bc:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(w == 12) != 0 {
		goto ea
	}
	g9 = H
eb:
	bM = g9
	goto bd
ea:
	g4 = 0
	nI = m.G1
	if nI == 2 {
		goto ec
	}
	bL = H
	dz = g4
	dA = f
ed:
	nQ = m.G1
	nR = m.G1
	if nR == 2 {
		goto ee
	}
	g5 = g4
ef:
	if base.B2i32(nQ == 0)|base.B2i32(g5 == 0) != 0 {
		goto eg
	}
	g7 = bL
eh:
	n0 = m.G1
	if n0 == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	oa = m.G1
	if oa == 1 {
		j = H
		k = aP
		l = f
		n = i
		o = ac
		p = e
		q = d
		r = x
		s = y
		t = 12
		goto a
	}
	g9 = g8
	goto eb
ec:
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL - 12
	nM = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(nM)))
	nN = *(*int32)(unsafe.Add(a, uint32(dy)))
	nO = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	bL = nN
	dz = nO
	dA = nP
	goto ed
ej:
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = g6
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 4
	n6 = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bL
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = dA
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 12
	g8 = 0
	goto N
ee:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 4
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	g5 = nX
	goto ef
eg:
	g6 = 0
	m.StepsLeft = b - 1
	nY = Fn7549(m, bL, dz, dA, g6, 2)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		goto ej
	}
	g7 = nY
	goto eh
ei:
	g8 = g7
	goto N
be:
	oc = m.G1
	if oc == 2 {
		goto ek
	}
	aQ = bM
	aR = f
el:
	oj = m.G1
	if oj == 2 {
		goto em
	}
	dC = 0
en:
	oq = m.G1
	if aR != 0 {
		goto eo
	}
	hb = 1
ep:
	if hb != 0 {
		goto eq
	}
	bN = aQ
er:
	ov = m.G1
	if ov == 0 {
		goto es
	}
	dE = aR
et:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(dC == 1) != 0 {
		goto eu
	}
	hf = bN
ev:
	oA = m.G1
	if oA == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	oK = m.G1
	if oK == 1 {
		j = bM
		k = aP
		l = f
		n = i
		o = ac
		p = e
		q = d
		r = x
		s = y
		t = 13
		goto a
	}
	hk = dF
	goto bf
ek:
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of - 8
	og = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(og)))
	oh = *(*int32)(unsafe.Add(a, uint32(ha)))
	oi = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	aQ = oh
	aR = oi
	goto el
O:
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = hi
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + 4
	oG = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hg
	*(*int32)(unsafe.Add(a, uint32(hj)+4)) = hh
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 8
	dF = 0
	goto o
em:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 4
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	dC = op
	goto en
eo:
	hb = oq
	goto ep
eq:
	or = m.G1
	hc = 0
	if base.B2i32(or == hc)|base.B2i32(dC == hc) != 0 {
		goto ex
	}
	dD = aQ
ey:
	ou = m.G1
	if ou == 0 {
		goto ez
	}
	bN = dD
	goto er
ex:
	hd = 0
	m.StepsLeft = b - 1
	os = Fn3590(m, aQ, hd)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		hg = aQ
		hh = aR
		hi = hd
		goto O
	}
	dD = os
	goto ey
ez:
	dF = dD
	goto o
es:
	ow = *(*int32)(unsafe.Add(a, uint32(aR+68)))
	dE = ow & 16777215
	goto et
eu:
	m.StepsLeft = b - 1
	oy = Fn3590(m, bN, dE)
	a = m.M
	b = m.StepsLeft
	he = 1
	oz = m.G1
	if oz == he {
		hg = bN
		hh = dE
		hi = he
		goto O
	}
	hf = oy
	goto ev
ew:
	dF = hf
	goto o
bg:
	hl = *(*int32)(unsafe.Add(a, uint32(D)))
	dH = hl
	aS = hl & 3145728
	goto bh
bi:
	hm = oM
	goto bj
bk:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(w == 14) != 0 {
		goto eA
	}
	hB = aS
eB:
	bT = hB
	goto bl
eA:
	bO = 0
	oO = m.G1
	if oO == 2 {
		goto eC
	}
	O = D
	hn = bO
	ho = bO
	dI = bO
eD:
	oX = m.G1
	if oX == 2 {
		goto eE
	}
	dJ = bO
eF:
	o4 = m.G1
	if o4 == 0 {
		goto eG
	}
	bQ = hn
	dK = ho
eH:
	o6 = m.G1
	if bQ != 0 {
		goto eI
	}
	hr = 1
eJ:
	dL = 0
	o7 = m.G1
	if base.B2i32(o7 == dL)|base.B2i32(dJ == dL) != 0 {
		goto eK
	}
	hs = dL
eL:
	if hs != 0 {
		goto eM
	}
	dM = dK
eN:
	pa = m.G1
	if pa == 0 {
		goto eO
	}
	bR = bQ
	dN = dM
	dO = dI
eP:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(dJ == 1) != 0 {
		goto eQ
	}
	dP = bR
eR:
	pi = m.G1
	if pi == 0 {
		goto eS
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	pt = m.G1
	if pt == 1 {
		j = D
		k = dH
		l = f
		n = i
		o = aS
		p = e
		q = d
		r = x
		s = y
		t = 14
		goto a
	}
	hB = hA
	goto eB
eC:
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR - 16
	oS = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(oS)))
	oT = *(*int32)(unsafe.Add(a, uint32(bP)))
	oU = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	oV = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	oW = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	O = oT
	hn = oW
	ho = oU
	dI = oV
	goto eD
Q:
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = hz
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + 4
	pp = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = O
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = hw
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = hx
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = hy
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + 16
	hA = 0
	goto P
eE:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 4
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	dJ = o3
	goto eF
eG:
	o5 = *(*int32)(unsafe.Add(a, uint32(O)))
	hp = 127
	hq = int32(uint32(o5)>>22) & hp
	bQ = base.B2i32(hq != hp)
	dK = hq
	goto eH
eI:
	hr = o6
	goto eJ
eK:
	hs = hr
	goto eL
eM:
	m.StepsLeft = b - 1
	o8 = Fn3561(m, O)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		hw = bQ
		hx = dK
		hy = dI
		hz = 0
		goto Q
	}
	dM = o8
	goto eN
eO:
	ht = O + 16
	m.StepsLeft = b - 1
	pb = Fn3568(m, dM)
	a = m.M
	b = m.StepsLeft
	pc = *(*int32)(unsafe.Add(a, uint32(O+12)))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if pd&32 != 0 {
		goto eT
	}
	hu = ht
eU:
	bR = hu
	dN = pb
	dO = pc
	goto eP
eT:
	pe = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = pe
	goto eU
eQ:
	m.StepsLeft = b - 1
	pg = Fn7533(m, bR, dO, dN)
	a = m.M
	b = m.StepsLeft
	hv = 1
	ph = m.G1
	if ph == hv {
		hw = bR
		hx = dN
		hy = dO
		hz = hv
		goto Q
	}
	dP = pg
	goto eR
eS:
	pj = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = pj&-3145729 | dP
	hA = dP
	goto P
bm:
	dQ = dH
	goto bn
bo:
	if dQ != 0 {
		goto k
	}
	hC = 0
	hD = *(*int32)(unsafe.Add(a, _consts[53]))
	if hD < hC {
		dR = hC
		goto R
	}
	hE = hD & 16777215
	pw = *(*int32)(unsafe.Add(a, _consts[54]))
	if pw <= hE {
		dR = 0
		goto R
	}
	px = *(*int32)(unsafe.Add(a, uint32(hE<<4)+uint32(_consts[55])))
	dR = px
R:
	bU = dR
	goto bp
bq:
	pz = m.G1
	if pz == 2 {
		goto eV
	}
	aT = D
	aU = bU
eW:
	pG = m.G1
	if pG == 2 {
		goto eX
	}
	dS = 0
eY:
	pN = m.G1
	if aU != 0 {
		goto eZ
	}
	hG = 1
e0:
	if hG != 0 {
		goto e1
	}
	bV = aT
e2:
	pS = m.G1
	if pS == 0 {
		goto e3
	}
	dU = aU
e4:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(dS == 1) != 0 {
		goto e5
	}
	hK = bV
e6:
	pX = m.G1
	if pX == 0 {
		goto e7
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p7 = m.G1
	if p7 == 1 {
		j = D
		k = bU
		l = f
		n = i
		o = bT
		p = e
		q = d
		r = x
		s = y
		t = 15
		goto a
	}
	hP = dV
	goto br
eV:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 8
	pD = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(hF)))
	pF = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	aT = pE
	aU = pF
	goto eW
S:
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = hN
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 4
	p3 = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hL
	*(*int32)(unsafe.Add(a, uint32(hO)+4)) = hM
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 + 8
	dV = 0
	goto p
eX:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 4
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	dS = pM
	goto eY
eZ:
	hG = pN
	goto e0
e1:
	pO = m.G1
	hH = 0
	if base.B2i32(pO == hH)|base.B2i32(dS == hH) != 0 {
		goto e8
	}
	dT = aT
e9:
	pR = m.G1
	if pR == 0 {
		goto fa
	}
	bV = dT
	goto e2
e8:
	hI = 0
	m.StepsLeft = b - 1
	pP = Fn3590(m, aT, hI)
	a = m.M
	b = m.StepsLeft
	pQ = m.G1
	if pQ == 1 {
		hL = aT
		hM = aU
		hN = hI
		goto S
	}
	dT = pP
	goto e9
fa:
	dV = dT
	goto p
e3:
	pT = *(*int32)(unsafe.Add(a, uint32(aU+68)))
	dU = pT & 16777215
	goto e4
e5:
	m.StepsLeft = b - 1
	pV = Fn3590(m, bV, dU)
	a = m.M
	b = m.StepsLeft
	hJ = 1
	pW = m.G1
	if pW == hJ {
		hL = bV
		hM = dU
		hN = hJ
		goto S
	}
	hK = pV
	goto e6
e7:
	dV = hK
	goto p
bs:
	hQ = *(*int32)(unsafe.Add(a, uint32(D)))
	dW = hQ
	aV = hQ & 3145728
	goto bt
bu:
	hR = p9
	goto bv
bw:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(w == 16) != 0 {
		goto fb
	}
	h6 = aV
fc:
	d5 = h6
	goto bx
fb:
	bW = 0
	qb = m.G1
	if qb == 2 {
		goto fd
	}
	P = D
	hS = bW
	hT = bW
	dX = bW
fe:
	qk = m.G1
	if qk == 2 {
		goto ff
	}
	dY = bW
fg:
	qr = m.G1
	if qr == 0 {
		goto fh
	}
	bY = hS
	dZ = hT
fi:
	qt = m.G1
	if bY != 0 {
		goto fj
	}
	hW = 1
fk:
	d0 = 0
	qu = m.G1
	if base.B2i32(qu == d0)|base.B2i32(dY == d0) != 0 {
		goto fl
	}
	hX = d0
fm:
	if hX != 0 {
		goto fn
	}
	d1 = dZ
fo:
	qx = m.G1
	if qx == 0 {
		goto fp
	}
	bZ = bY
	d2 = d1
	d3 = dX
fq:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(dY == 1) != 0 {
		goto fr
	}
	d4 = bZ
fs:
	qF = m.G1
	if qF == 0 {
		goto ft
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	qQ = m.G1
	if qQ == 1 {
		j = D
		k = dW
		l = f
		n = i
		o = aV
		p = e
		q = d
		r = x
		s = y
		t = 16
		goto a
	}
	h6 = h5
	goto fc
fd:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 16
	qf = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(qf)))
	qg = *(*int32)(unsafe.Add(a, uint32(bX)))
	qh = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	qi = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	qj = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	P = qg
	hS = qj
	hT = qh
	dX = qi
	goto fe
U:
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = h4
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 4
	qM = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = P
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = h1
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = h2
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = h3
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP + 16
	h5 = 0
	goto T
ff:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	dY = qq
	goto fg
fh:
	qs = *(*int32)(unsafe.Add(a, uint32(P)))
	hU = 127
	hV = int32(uint32(qs)>>22) & hU
	bY = base.B2i32(hV != hU)
	dZ = hV
	goto fi
fj:
	hW = qt
	goto fk
fl:
	hX = hW
	goto fm
fn:
	m.StepsLeft = b - 1
	qv = Fn3561(m, P)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		h1 = bY
		h2 = dZ
		h3 = dX
		h4 = 0
		goto U
	}
	d1 = qv
	goto fo
fp:
	hY = P + 16
	m.StepsLeft = b - 1
	qy = Fn3568(m, d1)
	a = m.M
	b = m.StepsLeft
	qz = *(*int32)(unsafe.Add(a, uint32(P+12)))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if qA&32 != 0 {
		goto fu
	}
	hZ = hY
fv:
	bZ = hZ
	d2 = qy
	d3 = qz
	goto fq
fu:
	qB = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = qB
	goto fv
fr:
	m.StepsLeft = b - 1
	qD = Fn7533(m, bZ, d3, d2)
	a = m.M
	b = m.StepsLeft
	h0 = 1
	qE = m.G1
	if qE == h0 {
		h1 = bZ
		h2 = d2
		h3 = d3
		h4 = h0
		goto U
	}
	d4 = qD
	goto fs
ft:
	qG = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = qG&-3145729 | d4
	h5 = d4
	goto T
by:
	if d5 != 3145728 {
		goto k
	}
	qS = *(*int32)(unsafe.Add(a, _consts[57]))
	d6 = qS
	goto bz
bA:
	qU = m.G1
	if qU == 2 {
		goto fw
	}
	aW = D
	aX = d6
fx:
	q1 = m.G1
	if q1 == 2 {
		goto fy
	}
	d7 = 0
fz:
	q8 = m.G1
	if aX != 0 {
		goto fA
	}
	h8 = 1
fB:
	if h8 != 0 {
		goto fC
	}
	d8 = aW
fD:
	rd = m.G1
	if rd == 0 {
		goto fE
	}
	d9 = aX
fF:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(d7 == 1) != 0 {
		goto fG
	}
fH:
	ri = m.G1
	if ri == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	rs = m.G1
	if rs == 1 {
		j = D
		k = d6
		l = f
		n = i
		o = d5
		p = e
		q = d
		r = x
		s = y
		t = 17
		goto a
	}
	goto k
fw:
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX - 8
	qY = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(qY)))
	qZ = *(*int32)(unsafe.Add(a, uint32(h7)))
	q0 = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	aW = qZ
	aX = q0
	goto fx
V:
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = ig
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn + 4
	ro = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = id
	*(*int32)(unsafe.Add(a, uint32(ih)+4)) = ie
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr + 8
	goto q
fy:
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 - 4
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	d7 = q7
	goto fz
fA:
	h8 = q8
	goto fB
fC:
	q9 = m.G1
	h9 = 0
	if base.B2i32(q9 == h9)|base.B2i32(d7 == h9) != 0 {
		goto fI
	}
	ib = aW
fJ:
	rc = m.G1
	if rc == 0 {
		goto q
	}
	d8 = ib
	goto fD
fI:
	ia = 0
	m.StepsLeft = b - 1
	ra = Fn3590(m, aW, ia)
	a = m.M
	b = m.StepsLeft
	rb = m.G1
	if rb == 1 {
		id = aW
		ie = aX
		ig = ia
		goto V
	}
	ib = ra
	goto fJ
fE:
	re = *(*int32)(unsafe.Add(a, uint32(aX+68)))
	d9 = re & 16777215
	goto fF
fG:
	m.StepsLeft = b - 1
	rg = Fn3590(m, d8, d9)
	a = m.M
	b = m.StepsLeft
	ic = 1
	rh = m.G1
	if rh == ic {
		id = d8
		ie = d9
		ig = ic
		goto V
	}
	goto fH
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = d + 4
	goto bC
bD:
	m.G0 = aZ + 160
	m.StepsLeft = b
	return aY
}
func Fn4433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, h3, h4, h5, h6, h7, Z, h8, h9, ia, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var bT, bg, ae, bh, bU, bi, bj, eM, bV, bW, bX, bY, eN, bZ, b0, eO int32
	var dl, dm, b1, b2, b3, b4, b5, b6, b7, iy, iz, iA, iB, iC, iD, iE int32
	var b8, iF, iG, eP, iH, b9, iI, ca, iJ, eQ, cb, iK, dn, aR, eR, eS int32
	var eT, eU, do, eV, eW, eX, dp, eY, eZ, iL, bk, e0, iM, bl, cc, bm int32
	var iN, e1, e2, iO, iP, iQ, iR, iS, e3, iT, iU, cd, e4, iV, dq, iW int32
	var iX, iY, iZ, i0, i1, i2, i3, e5, i4, i5, dr, i6, e6, i7, i8, ds int32
	var i9, ja, jb, jc, jd, je, e7, jf, jg, jh, e8, ji, dt, jj, jk, bn int32
	var jl, e9, jm, jn, fa, jo, du, jp, ce, jq, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, i, e, bo, o, j, k, fk, fl, fm, cf, X, ao, dv int32
	var c, au, av, f, p, g, fn, h, q, r, l, U, s, jr, fo, js int32
	var dw, fp, fq, af, cg, n, fr, aE, jt, fs, ju, ch, jv, ft, jw, jx int32
	var jy, fu, dx, jz, ci, fv, fw, fx, fy, ai, jA, fz, cj, fA, fB, fC int32
	var fD, fE, dy, dz, V, ck, ap, aw, jB, fF, fG, fH, jC, fI, jD, bp int32
	var cl, bq, jE, fJ, jF, dA, jG, fK, fL, jH, dB, cm, dC, aS, ag, dD int32
	var aF, aG, jI, aT, br, fM, jJ, fN, fO, fP, dE, fQ, aU, jK, jL, bs int32
	var aH, jM, dF, fR, jN, jO, cn, jP, jQ, jR, jS, jT, aI, jU, jV, jW int32
	var jX, jY, jZ, j0, dG, aJ, dH, fS, fT, fU, dI, j1, j2, j3, j4, j5 int32
	var j6, j7, fV, j8, dJ, dK, j9, fW, ax, fX, co, fY, ka, kb, dL, kc int32
	var cp, fZ, f0, kd, dM, cq, ke, f1, dN, kf, f2, kg, kh, f3, ki, f4 int32
	var dO, f5, cr, kj, kk, dP, kl, km, kn, ko, kp, kq, kr, aK, ks, kt int32
	var ku, f6, kv, f7, kw, kx, ky, f8, f9, bt, bu, aL, aq, aM, ay, az int32
	var kz, ga, cs, ct, kA, kB, kC, gb, kD, al, ar, bv, aV, aW, am, W int32
	var Y, kE, kF, cu, kG, gc, kH, kI, kJ, kK, kL, gd, kM, kN, bw, ge int32
	var kO, kP, kQ, kR, kS, kT, kU, gf, kV, kW, dQ, kX, gg, kY, kZ, gh int32
	var k0, k1, k2, k3, k4, k5, k6, gi, k7, k8, k9, gj, la, d, lb, gk int32
	var lc, bx, ab, ld, gl, le, gm, lf, lg, gn, ac, lh, li, lj, dR, lk int32
	var ll, lm, aA, ln, aX, lo, lp, gp, by, lq, lr, ls, lt, lu, lv, lw int32
	var dS, lx, ly, lz, cv, dT, dU, lA, lB, lC, lD, lE, lF, lG, dV, lH int32
	var gq, lI, lJ, dW, lK, gr, lL, lM, gs, gt, lN, lO, lP, lQ, lR, lS int32
	var dX, lT, lU, lV, lW, lX, lY, gu, lZ, l7, l8, l9, ma, gv, mb, mc int32
	var bz, gw, md, me, mf, mg, mh, mi, mj, gx, mk, ml, dY, mm, gy, mn int32
	var mo, gz, mp, mq, mr, ms, mt, mu, mv, gA, mw, mx, my, gB, mz, cw int32
	var mA, aB, mB, gC, gD, mC, mD, gE, cx, cy, mE, mF, mG, dZ, mH, cz int32
	var mI, gF, d0, bA, mJ, cA, mK, gG, mL, mM, gH, cB, aY, mN, mO, mP int32
	var bB, mQ, mR, cC, mS, mT, mU, gI, mV, bC, cD, bD, mW, gJ, cE, cF int32
	var mX, gK, d1, mY, mZ, m0, m1, m2, m3, d2, m4, m5, m6, cG, d3, d4 int32
	var m7, m8, m9, na, nb, nc, nd, d5, ne, gL, nf, ng, d6, nh, gM, ni int32
	var nj, gN, gO, nk, nl, nm, nn, no, np, d7, nq, nr, ns, nt, nu, cH int32
	var cI, bE, nv, gP, ah, gQ, bF, nw, nx, cJ, ny, nz, gR, cK, nA, nB int32
	var nC, d8, nD, nE, nF, aC, nG, gS, nH, nI, nJ, gT, aj, bG, nK, gU int32
	var nL, nM, nN, nO, nP, gV, nQ, nR, cL, gW, nS, d9, nT, nU, nV, nW int32
	var nX, nY, nZ, n0, gX, n1, n2, ea, n3, gY, n4, n5, eb, n6, n7, n8 int32
	var n9, oa, ob, gZ, oc, od, oe, g0, of, g1, og, ec, oh, cM, g2, g3 int32
	var g4, g5, g6, cN, ed, g7, ak, cO, an, cP, oi, oj, aZ, ok, g8, ol int32
	var om, on, oo, op, g9, oq, or, cQ, ha, os, ee, ot, ou, ov, ow, ox int32
	var oy, oz, oA, hb, oB, oC, ef, oD, hc, oE, oF, eg, oG, oH, oI, oJ int32
	var oK, oL, hd, oM, oN, oO, he, oP, as, oQ, hf, cR, oR, hg, oS, oT int32
	var oU, oV, oW, eh, oX, oY, oZ, cS, ei, cT, o0, o1, o2, o3, o4, o5 int32
	var o6, ej, o7, hh, o8, o9, cU, pa, hi, pb, pc, hj, hk, pd, pe, pf int32
	var pg, ph, pi, ek, pj, pk, pl, hl, pm, aD, pn, po, aN, pp, pq, pr int32
	var a0, ps, pt, hm, a1, pu, hn, pv, pw, px, bH, py, pz, cV, ho, pA int32
	var pB, pC, hp, cW, pD, hq, hr, pE, pF, el, hs, bI, ht, pG, pH, bJ int32
	var cX, pI, hu, pJ, pK, pL, pM, pN, pO, em, pP, pQ, pR, cY, en, eo int32
	var pS, pT, pU, pV, pW, pX, pY, pZ, hv, hw, p0, p1, hx, p2, p3, p4 int32
	var p5, p6, p7, p8, ep, p9, qa, qb, hy, qc, eq, qd, er, qe, a2, a3 int32
	var a4, a5, a6, qf, qg, cZ, a7, qh, qi, qj, a8, qk, ql, c0, qm, hz int32
	var qn, qo, qp, qq, qr, hA, qs, qt, aO, hB, qu, qv, qw, qx, qy, qz int32
	var qA, hC, qB, qC, es, qD, qE, et, qF, hD, hE, qG, qH, hF, hG, qI int32
	var qJ, qK, qL, qM, qN, qO, hH, qP, qQ, qR, hI, qS, c1, qT, qU, qV int32
	var qW, hJ, hK, c2, qX, eu, c3, c4, c5, c6, c7, c8, c9, qY, hL, qZ int32
	var q0, q1, q2, q3, hM, q4, q5, aP, hN, q6, q7, q8, q9, ra, rb, rc int32
	var hO, rd, re, ev, rf, rg, ew, rh, hP, hQ, ri, rj, hR, hS, rk, rl int32
	var rm, rn, ro, rp, rq, hT, rr, rs, rt, hU, ru, bK, rv, rw, rx, hV int32
	var ry, da, db, bL, bM, bN, bO, bP, bQ, bR, rz, dc, ex, bS, dd, de int32
	var df, dg, dh, di, rA, rB, rC, rD, rE, rF, ey, rG, rH, rI, dj, ez int32
	var eA, rJ, rK, rL, rM, rN, rO, rP, eB, rQ, hW, rR, rS, eC, rT, hX int32
	var rU, rV, hY, hZ, rW, rX, rY, rZ, r0, r1, eD, r2, r3, r4, r5, r6 int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, r7, h0, h1, at, a9, ba, bb, bc int32
	var bd, be, aQ, bf, r8, r9, sa, h2, dk, sb, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, sc, sd, se, sf, sg, sh, aa, si, sj, sk int32
	_ = qU
	ad = 0
	h3 = m.G1
	if h3 == 2 {
		goto G
	}
	bT = l0
	bg = l1
	ae = l2
	bh = l3
	bU = l4
	bi = l5
	bj = l6
	eM = ad
	bV = ad
	bW = ad
	bX = ad
	bY = ad
	eN = ad
	bZ = ad
	b0 = ad
	eO = ad
	dl = ad
	dm = ad
	b1 = ad
	b2 = ad
	b3 = ad
	b4 = ad
	b5 = ad
	b6 = ad
	b7 = ad
H:
	iy = m.G1
	if iy == 2 {
		goto I
	}
	b8 = ad
J:
	iF = m.G1
	if iF == 0 {
		goto K
	}
	bl = eM
	cc = eN
	bm = eO
L:
	iN = m.G1
	e1 = 0
	if base.B2i32(iN == e1)|base.B2i32(b8 == e1) != 0 {
		goto M
	}
	dt = dm
N:
	jj = m.G1
	if jj == 0 {
		goto O
	}
	bn = dl
P:
	jl = m.G1
	if bn != 0 {
		goto Q
	}
	e9 = 1
R:
	if e9 != 0 {
		goto S
	}
	ce = bn
T:
	jq = m.G1
	if jq == 0 {
		goto U
	}
	fd = bj
	fe = bl
	ff = bm
	fg = b3
	fh = b4
	fi = b6
	fj = b7
V:
	i = bT
	e = bg
	bo = ae
	o = bh
	j = bU
	k = bi
	fk = fd
	fl = fe
	fm = bV
	cf = bW
	X = b8
	ao = bX
	dv = bY
	c = cc
	au = bZ
	av = b0
	f = ff
	p = ce
	g = dt
	fn = b1
	h = b2
	q = fg
	r = fh
	l = b5
	U = fi
	s = fj
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = m.G1
	if jr == 0 {
		goto X
	}
	fp = bo
	fq = fk
	af = fl
	cg = fm
	n = fn
Y:
	fr = fp
	aE = fq
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = m.G1
	if jt == 0 {
		goto aa
	}
	ch = fr
ab:
	jv = m.G1
	if cg != 0 {
		goto ac
	}
	ft = 1
ad:
	if ft != 0 {
		goto ae
	}
	dx = ch
af:
	jz = m.G1
	if jz == 0 {
		goto ag
	}
	fw = dx
	fx = aE
ah:
	fy = fw
	ai = fx
ai:
	jA = m.G1
	if jA == 0 {
		goto aj
	}
	V = fy
	ck = cg
	ap = cf
	aw = dv
ak:
	jB = m.G1
	if jB == 0 {
		goto al
	}
	cm = ai
	dC = af
	aS = ck
	ag = ao
	dD = aw
	aF = au
	aG = av
am:
	jI = m.G1
	if jI|cm == 0 {
		goto an
	}
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(X == 3) != 0 {
		goto ao
	}
	f7 = ap
ap:
	kw = m.G1
	if kw == 0 {
		goto aq
	}
	f8 = aF
	f9 = aG
ar:
	bt = cm
	bu = dC
	aL = aS
	aq = f7
	aM = dD
	ay = f8
	az = f9
c:
	kz = m.G1
	if kz == 0 {
		goto as
	}
	cs = bt
	ct = bu
at:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(X == 4) != 0 {
		goto au
	}
	gb = ct
av:
	kD = m.G1
	if kD == 0 {
		at = cs
		a9 = aL
		ba = aq
		bb = ag
		bc = aM
		bd = ay
		be = az
		aQ = h
		bf = l
		goto b
	}
	al = cs
	ar = gb
	bv = aL
	aV = aq
	aW = ag
	am = aM
	W = ay
	Y = az
d:
	kE = m.G1
	if kE == 0 {
		goto aw
	}
	cu = bv
ax:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(X == 5) != 0 {
		goto ay
	}
	d = cu
az:
	lb = m.G1
	if lb == 0 {
		goto aA
	}
	bx = aV
	ab = aW
aB:
	ld = m.G1
	if bx != 0 {
		goto aC
	}
	gl = 1
aD:
	if gl != 0 {
		goto aE
	}
	ac = bx
aF:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(X == 7) != 0 {
		goto aG
	}
	dR = ar
aH:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(X == 8) != 0 {
		goto aI
	}
	aA = dR
aJ:
	ln = m.G1
	if ln != 0 {
		goto aK
	}
	aX = base.B2i32(aA == 2)
aL:
	lo = m.G1
	if lo == 0 {
		goto aM
	}
	by = al
aN:
	lq = m.G1
	if lq == 0 {
		goto aO
	}
aP:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(X == 9) != 0 {
		goto aQ
	}
aR:
	lX = m.G1
	if lX == 0 {
		goto aS
	}
aT:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(X == 10) != 0 {
		goto aU
	}
	cw = by
aV:
	mA = m.G1
	if mA == 0 {
		goto aW
	}
	aB = cw
aX:
	mB = m.G1
	if mB == 0 {
		goto aY
	}
	cx = aA
	cy = aX
aZ:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(X == 11) != 0 {
		goto a0
	}
	dZ = cx
a1:
	mH = m.G1
	if mH != 0 {
		goto a2
	}
	cz = base.B2i32(dZ != -1)
a3:
	mI = m.G1
	if mI == 0 {
		goto a4
	}
	d0 = cz
	bA = cy
a5:
	mJ = m.G1
	if mJ == 0 {
		goto a6
	}
	cA = d0
a7:
	mK = m.G1
	if mK == 0 {
		goto a8
	}
	cB = cA
	aY = bA
a9:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(X == 12) != 0 {
		goto ba
	}
	bB = cB
bb:
	mQ = m.G1
	if mQ == 0 {
		goto bc
	}
	cC = aB
bd:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(X == 13) != 0 {
		goto be
	}
	gI = cC
bf:
	mV = m.G1
	if mV == 0 {
		goto bg
	}
	bC = gI
	cD = bB
	bD = aY
i:
	mW = m.G1
	if mW == 0 {
		goto bh
	}
	gJ = bC
	cE = cD
	cF = bD
bi:
	mX = m.G1
	if mX == 0 {
		goto bj
	}
	d1 = gJ
bk:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(X == 14) != 0 {
		goto bl
	}
bm:
	nu = m.G1
	if nu == 0 {
		goto bn
	}
	cH = d1
	cI = cE
	bE = cF
bo:
	nv = m.G1
	if nv == 0 {
		goto bp
	}
	ah = cH
	gQ = cI
	bF = bE
bq:
	nw = m.G1
	if nw == 0 {
		goto br
	}
	cJ = gQ
bs:
	ny = m.G1
	if ny == 0 {
		goto bt
	}
	cK = cJ
bu:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(X == 15) != 0 {
		goto bv
	}
	d8 = cK
bw:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(X == 16) != 0 {
		goto bx
	}
	aC = d8
by:
	nG = m.G1
	if nG == 0 {
		goto bz
	}
	aj = ab
	bG = bF
bA:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(X == 17) != 0 {
		goto bB
	}
	g1 = aC
bC:
	og = m.G1
	if og == 0 {
		goto bD
	}
	ak = g1
	cO = ac
	an = bG
	cP = Y
bE:
	oi = m.G1
	if oi == 0 {
		goto bF
	}
	aZ = cO
bG:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(X == 18) != 0 {
		goto bH
	}
	as = cP
bI:
	oQ = m.G1
	if oQ == 0 {
		goto bJ
	}
	cR = aj
bK:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(X == 19) != 0 {
		goto bL
	}
	aD = cR
bM:
	pn = m.G1
	if pn == 0 {
		goto bN
	}
	aN = W
bO:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(X == 20) != 0 {
		goto bP
	}
	a0 = aZ
bQ:
	ps = m.G1
	if ps == 0 {
		goto bR
	}
	a1 = l
bS:
	pu = m.G1
	hn = 0
	if a1&base.B2i32(pu == hn) == hn {
		goto bT
	}
	bI = a0
	ht = aN
bU:
	pG = m.G1
	if pG == 0 {
		goto bV
	}
	bJ = aD
	cX = ht
bW:
	pI = m.G1
	if cX != 0 {
		goto bX
	}
	hu = 1
bY:
	if hu != 0 {
		goto bZ
	}
	er = bJ
b0:
	qe = m.G1
	if qe == 0 {
		goto b1
	}
b2:
	a2 = bI
	a3 = er
	a4 = cX
	a5 = as
	a6 = a1
b3:
	qf = m.G1
	if qf == 0 {
		goto b4
	}
	cZ = ah
	a7 = an
b5:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(X == 24) != 0 {
		goto b6
	}
	a8 = cZ
b7:
	qk = m.G1
	if qk == 0 {
		goto b8
	}
	c0 = ak
b9:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(X == 25) != 0 {
		goto ca
	}
	c1 = c0
cb:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(X == 26) != 0 {
		goto cc
	}
cd:
	qW = m.G1
	if qW != 0 {
		goto ce
	}
	hJ = h
cf:
	hK = c1
	c2 = hJ
cg:
	qX = m.G1
	if qX == 0 {
		goto ch
	}
	eu = a8
	c3 = hK
	c4 = a2
	c5 = a3
	c6 = c2
	c7 = a4
	c8 = a5
	c9 = a6
ci:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(X == 27) != 0 {
		goto cj
	}
	bK = eu
ck:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(X == 28) != 0 {
		goto cl
	}
	hV = bK
cm:
	ry = m.G1
	if ry == 0 {
		goto cn
	}
co:
	da = hV
	db = c3
	bL = d
	bM = c4
	bN = c5
	bO = c6
	bP = c7
	bQ = c8
	bR = c9
g:
	rz = m.G1
	if rz == 0 {
		goto cp
	}
	dc = da
	ex = db
	bS = bL
	dd = bM
	de = bN
	df = bO
	dg = bP
	dh = bQ
	di = bR
j:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(X == 29) != 0 {
		goto cq
	}
cr:
	r6 = m.G1
	if r6 == 0 {
		goto cs
	}
	eE = dc
	eF = bS
	eG = dd
	eH = de
	eI = df
	eJ = dg
	eK = dh
	eL = di
k:
	r7 = m.G1
	if r7 == 0 {
		goto ct
	}
	h0 = eE
	h1 = h
cu:
	at = h0
	a9 = eF
	ba = eG
	bb = eH
	bc = eI
	bd = eJ
	be = eK
	aQ = h1
	bf = eL
b:
	r8 = m.G1
	if r8 == 0 {
		goto cv
	}
cw:
	sa = m.G1
	if sa == 0 {
		goto cx
	}
	h2 = n
cy:
	dk = h2
h:
	sb = m.G1
	if sb == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 100
	h7 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	h9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	id = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ie = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	ig = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	ih = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	ii = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ij = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	ik = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	il = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	im = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	in = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	io = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	ip = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	iq = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	ir = *(*int32)(unsafe.Add(a, uint32(Z)+76))
	is = *(*int32)(unsafe.Add(a, uint32(Z)+80))
	it = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	iu = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	iv = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	iw = *(*int32)(unsafe.Add(a, uint32(Z)+96))
	ix = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bT = h8
	bg = ix
	ae = h9
	bh = ia
	bU = ib
	bi = ic
	bj = id
	eM = ie
	bV = ig
	bW = ih
	bX = ik
	bY = ii
	eN = ij
	bZ = il
	b0 = im
	eO = in
	dl = io
	dm = ip
	b1 = iq
	b2 = ir
	b3 = is
	b4 = it
	b5 = iu
	b6 = iv
	b7 = iw
	goto H
a:
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = T
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + 4
	sh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = t
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(aa)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(aa)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(aa)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(aa)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(aa)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(aa)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(aa)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(aa)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(aa)+80)) = O
	*(*int32)(unsafe.Add(a, uint32(aa)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = Q
	*(*int32)(unsafe.Add(a, uint32(aa)+92)) = R
	*(*int32)(unsafe.Add(a, uint32(aa)+96)) = S
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk + 100
	m.StepsLeft = b
	return 0
I:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	b8 = iE
	goto J
K:
	iG = m.G0
	eP = iG - 160
	m.G0 = eP
	if ae&3 == 0 {
		aR = ae
		goto e
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if iH == 0 {
		goto cA
	}
	b9 = ae + 1
	if b9&3 == 0 {
		aR = b9
		goto e
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if iI == 0 {
		bk = b9
		goto f
	}
	ca = ae + 2
	if ca&3 == 0 {
		aR = ca
		goto e
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if iJ == 0 {
		bk = ca
		goto f
	}
	eQ = 3
	cb = ae + eQ
	if cb&eQ == 0 {
		aR = cb
		goto e
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if iK == 0 {
		bk = cb
		goto f
	}
	dn = ae + 4
	if dn&3 != 0 {
		bk = dn
		goto f
	}
	aR = dn
e:
	eR = aR - 5
	eS = aR - 4
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = 4
	eU = eR + eT
	do = eS + eT
	eV = *(*int32)(unsafe.Add(a, uint32(do)))
	eW = -2139062144
	if (16843008-eV|eV)&eW == eW {
		eR = eU
		eS = do
		goto cB
	}
	eX = eU
	dp = do
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = 1
	eZ = eX + eY
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if iL != 0 {
		eX = eZ
		dp = dp + eY
		goto cC
	}
	bk = eZ
f:
	e0 = bk - ae
cD:
	iM = *(*int32)(unsafe.Add(a, uint32(bg)))
	bl = iM
	cc = eP
	bm = e0
	goto L
cA:
	e0 = 0
	goto cD
M:
	e2 = 0
	iO = m.G1
	if iO == 2 {
		goto cE
	}
	cd = bl
	e4 = e2
cF:
	iV = m.G1
	if iV != 0 {
		goto cG
	}
	dq = 0
cH:
	iW = m.G1
	iX = m.G1
	if iX == 2 {
		goto cI
	}
	e5 = e2
cJ:
	if base.B2i32(iW == 0)|base.B2i32(e5 == 0) != 0 {
		goto cK
	}
	dr = cd
cL:
	i6 = m.G1
	if i6 == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ji = m.G1
	if ji == 1 {
		t = bT
		u = bg
		v = ae
		w = bh
		x = bU
		y = bi
		z = bj
		A = bl
		B = bV
		C = bW
		D = bX
		E = bY
		F = cc
		G = bZ
		H = b0
		I = bm
		J = dl
		K = dm
		L = b1
		N = b2
		O = b3
		P = b4
		Q = b5
		R = b6
		S = b7
		T = 0
		goto a
	}
	dt = e8
	goto N
cN:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = cd
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = dq
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 8
	e8 = 0
	goto l
cE:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 8
	iS = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(e3)))
	iU = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	cd = iT
	e4 = iU
	goto cF
cG:
	dq = e4
	goto cH
cI:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	e5 = i3
	goto cJ
cK:
	m.StepsLeft = b - 1
	i4 = Fn3561(m, cd)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		goto cN
	}
	dr = i4
	goto cL
cM:
	if dr < 0 {
		ds = dq
		goto m
	}
	e6 = dr & 16777215
	i7 = *(*int32)(unsafe.Add(a, _consts[54]))
	if i7 <= e6 {
		ds = 0
		goto m
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(e6<<4)+uint32(_consts[55])))
	ds = i8
m:
	e8 = ds
	goto l
O:
	jk = *(*int32)(unsafe.Add(a, _consts[58]))
	bn = jk
	goto P
Q:
	e9 = jl
	goto R
S:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(b8 == 1) != 0 {
		goto cO
	}
	du = bn
cP:
	jp = m.G1
	if jp == 0 {
		goto cQ
	}
cR:
	ce = du
	goto T
cO:
	m.StepsLeft = b - 1
	jn = Fn7932(m, 16858802, 9)
	a = m.M
	b = m.StepsLeft
	fa = 1
	jo = m.G1
	if jo == fa {
		t = bT
		u = bg
		v = ae
		w = bh
		x = bU
		y = bi
		z = bj
		A = bl
		B = bV
		C = bW
		D = bX
		E = bY
		F = cc
		G = bZ
		H = b0
		I = bm
		J = bn
		K = dt
		L = b1
		N = b2
		O = b3
		P = b4
		Q = b5
		R = b6
		S = b7
		T = fa
		goto a
	}
	du = jn
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, _consts[58])) = du
	goto cR
U:
	fb = base.B2i32(bi != 2)
	fc = ce << 8
	fd = fc
	fe = fb
	ff = ae + bm
	fg = fc | 14
	fh = ce & 1
	fi = fb & base.B2i32(bj != 0)
	fj = bh + 16
	goto V
X:
	fo = 0
	if uint32(f) <= uint32(bo) {
		dk = fo
		goto h
	}
	if g == 0 {
		goto cS
	}
	js = *(*int32)(unsafe.Add(a, uint32(g+68)))
	dw = js & 16777215
cT:
	fp = dw
	fq = bo
	af = bo
	cg = base.B2i32(uint32(dw) < 3)
	n = fo
	goto Y
cS:
	dw = 0
	goto cT
aa:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	ju = base.B2i32(fs == 47)
	if fs == 47 {
		fy = ju
		ai = aE
		goto ai
	}
	ch = 1
	goto ab
ac:
	ft = jv
	goto ad
ae:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(X == 2) != 0 {
		goto cU
	}
	fu = ch
cV:
	dx = fu
	goto af
cU:
	m.StepsLeft = b - 1
	jx = Fn3601(m, aE, f, g)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		t = i
		u = e
		v = ch
		w = o
		x = j
		y = k
		z = aE
		A = af
		B = cg
		C = cf
		D = ao
		E = dv
		F = c
		G = au
		H = av
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 2
		goto a
	}
	fu = jx
	goto cV
ag:
	ci = dx + aE
	fv = base.B2i32(uint32(ci) < uint32(f))
	if uint32(ci) < uint32(f) {
		fr = fv
		aE = ci
		goto Z
	}
	fw = fv
	fx = ci
	goto ah
aj:
	fz = ai - af
	if uint32(f) <= uint32(ai) {
		dy = ai
		dz = cf
		goto n
	}
	cj = ai
	fA = f - ai
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	fC = base.B2i32(fB != 47)
	if fB != 47 {
		dy = cj
		dz = fC
		goto n
	}
	fD = 1
	fE = fA - fD
	if fE != 0 {
		cj = cj + fD
		fA = fE
		goto cW
	}
	dy = f
	dz = fC
n:
	V = dy
	ck = fz - 1
	ap = dz
	aw = fz
	goto ak
al:
	switch ck {
	case 0:
		goto cX
	case 1:
	default:
		al = ai
		ar = af
		bv = ck
		aV = ap
		aW = ao
		am = aw
		W = au
		Y = av
		goto d
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	jC = base.B2i32(fH != 46)
	if fH != 46 {
		al = ai
		ar = af
		bv = jC
		aV = ap
		aW = ao
		am = aw
		W = au
		Y = av
		goto d
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	jD = base.B2i32(fI != 46)
	if fI != 46 {
		al = ai
		ar = af
		bv = jD
		aV = ap
		aW = ao
		am = aw
		W = au
		Y = av
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	jE = base.B2i32(cl <= bq)
	if cl <= bq {
		da = jE
		db = af
		bL = cl
		bM = ap
		bN = ao
		bO = aw
		bP = bq
		bQ = bp
		bR = l
		goto g
	}
	fJ = bp + 16
	if g == 0 {
		goto cY
	}
	jF = *(*int32)(unsafe.Add(a, uint32(g+68)))
	dA = jF & 16777215
cZ:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+1)))
	fK = 0
	fL = base.B2i32(jG&32 == fK)
	if fL == fK {
		goto c0
	}
	dB = fJ
c1:
	cm = base.B2i32(2 < uint32(dA))
	dC = dA
	aS = dB + cl
	ag = dB + bq
	dD = fL
	aF = bq
	aG = bp
	goto am
cX:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	fG = base.B2i32(fF == 46)
	if fF == 46 {
		da = ai
		db = af
		bL = fG
		bM = ap
		bN = ao
		bO = aw
		bP = au
		bQ = av
		bR = l
		goto g
	}
	al = ai
	ar = af
	bv = fG
	aV = ap
	aW = ao
	am = aw
	W = au
	Y = av
	goto d
cY:
	dA = 0
	goto cZ
c0:
	jH = *(*int32)(unsafe.Add(a, uint32(fJ)))
	dB = jH
	goto c1
an:
	aT = aS - 1
	br = aS - 2
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = 0
	jJ = base.B2i32(uint32(aT) < uint32(ag))
	if uint32(aT) < uint32(ag) {
		bt = aT
		bu = br
		aL = br
		aq = fM
		aM = jJ
		ay = aF
		az = aG
		goto c
	}
	fN = 1
	fO = br - fN
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	dE = base.B2i32(fP == 47)
	if fP == 47 {
		aT = aT - fN
		br = fO
		goto c2
	}
	fQ = fO
	aU = br
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = base.B2i32(uint32(aU) < uint32(ag))
	if uint32(aU) < uint32(ag) {
		bt = jK
		bu = fQ
		aL = aU
		aq = fM
		aM = dE
		ay = aF
		az = aG
		goto c
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	bs = aU - 1
	if jL != 47 {
		fQ = bs
		aU = bs
		goto c3
	}
	aH = bs + 1
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jM = base.B2i32(uint32(aH) <= uint32(ag))
	if uint32(aH) <= uint32(ag) {
		bt = aH
		bu = jM
		aL = bs
		aq = aH
		aM = dE
		ay = aF
		az = aG
		goto c
	}
	dF = aH - 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	jN = base.B2i32(fR == 47)
	if fR == 47 {
		aH = dF
		goto c4
	}
	bt = dF
	bu = jN
	aL = bs
	aq = aH
	aM = dE
	ay = aF
	az = aG
	goto c
ao:
	cn = 0
	jP = m.G1
	if jP == 2 {
		goto c5
	}
	dG = ag
	aJ = aS
	dH = g
	fS = cn
	fT = cn
	fU = cn
	dI = 1
c6:
	j1 = m.G1
	if j1 == 2 {
		goto c7
	}
	fV = cn
c8:
	j8 = m.G1
	if j8 == 0 {
		goto c9
	}
	dJ = fS
	dK = fT
da:
	j9 = m.G1
	if j9 == 0 {
		goto db
	}
	fW = dK
dc:
	ax = dG
	fX = dJ
	co = fW
	fY = fU
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = m.G1
	if ka == 0 {
		goto de
	}
	dL = fX
df:
	kc = m.G1
	if kc == 0 {
		goto dg
	}
	dM = dL
	cq = fY
dh:
	ke = m.G1
	if cq != 0 {
		goto di
	}
	f1 = 1
dj:
	dN = 0
	kf = m.G1
	if base.B2i32(kf == dN)|base.B2i32(fV == dN) != 0 {
		goto dk
	}
	f2 = dN
dl:
	if f2 != 0 {
		goto dm
	}
	f3 = dM
dn:
	ki = m.G1
	if ki != 0 {
		goto do
	}
	f4 = f3 + ax
dp:
	dO = co
	f5 = cq
	cr = f4
dq:
	kj = m.G1
	if kj == 0 {
		goto dr
	}
ds:
	dP = dO
o:
	kl = m.G1
	if kl == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kv = m.G1
	if kv == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cm
		A = dC
		B = aS
		C = ap
		D = ag
		E = dD
		F = c
		G = aF
		H = aG
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 3
		goto a
	}
	f7 = f6
	goto ap
c5:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 28
	jT = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(aI)))
	jV = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	jY = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	jZ = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	j0 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dG = jU
	aJ = j0
	dH = jW
	fS = jX
	fT = jY
	fU = jZ
	dI = jV
	goto c6
du:
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = 0
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 4
	kr = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ax
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = dM
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = cq
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 28
	f6 = 0
	goto p
c7:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	fV = j7
	goto c8
c9:
	dJ = base.B2i32(uint32(aJ) <= uint32(dG))
	dK = 0
	goto da
db:
	if dJ != 0 {
		dP = dK
		goto o
	}
	fW = 0
	goto dc
de:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	dL = base.B2i32(kb != 47)
	goto df
dg:
	if dL != 0 {
		dM = 1
		cq = base.B2i32(dI == 0)
		goto dh
	}
	cp = ax + 1
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aJ) <= uint32(cp) {
		dP = co
		goto o
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	f0 = cp + 1
	kd = base.B2i32(fZ == 47)
	if fZ == 47 {
		cp = f0
		goto dv
	}
	dO = ax
	f5 = kd
	cr = f0 - 1
	goto dq
di:
	f1 = ke
	goto dj
dk:
	f2 = f1
	goto dl
dm:
	m.StepsLeft = b - 1
	kg = Fn3601(m, ax, aJ, dH)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		goto du
	}
	f3 = kg
	goto dn
do:
	f4 = ax
	goto dp
dr:
	kk = base.B2i32(uint32(cr) < uint32(aJ))
	if uint32(cr) < uint32(aJ) {
		ax = cr
		fX = kk
		co = dO
		fY = f5
		goto dd
	}
	goto ds
dt:
	f6 = dP
	goto p
aq:
	kx = *(*int32)(unsafe.Add(a, uint32(i)))
	ky = *(*int32)(unsafe.Add(a, uint32(e)))
	f8 = kx
	f9 = ky
	goto ar
as:
	if aq != 0 {
		goto dw
	}
	ga = 0
dx:
	cs = 0
	ct = ay + ga
	goto at
dw:
	ga = aq - ag
	goto dx
au:
	m.StepsLeft = b - 1
	kB = Fn7521(m, az, ct)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cs
		A = ct
		B = aL
		C = aq
		D = ag
		E = aM
		F = c
		G = ay
		H = az
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 4
		goto a
	}
	gb = kB
	goto av
aw:
	kF = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = kF
	goto ax
ay:
	gc = 0
	kH = m.G1
	if kH == 2 {
		goto dy
	}
	bw = cu
	ge = gc
dz:
	kO = m.G1
	if kO == 2 {
		goto dA
	}
	gf = gc
dB:
	kV = m.G1
	if kV == 0 {
		goto dC
	}
	dQ = ge
dD:
	kX = m.G1
	gg = 0
	if base.B2i32(kX == gg)|base.B2i32(gf == gg) != 0 {
		goto dE
	}
	gh = bw
dF:
	k0 = m.G1
	if k0 == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	la = m.G1
	if la == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = ar
		B = cu
		C = aV
		D = aW
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 5
		goto a
	}
	d = gj
	goto az
dy:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 8
	kL = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(kL)))
	kM = *(*int32)(unsafe.Add(a, uint32(gd)))
	kN = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	bw = kM
	ge = kN
	goto dz
dH:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = 0
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 4
	k6 = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bw
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = dQ
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 8
	gj = 0
	goto q
dA:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	gf = kU
	goto dB
dC:
	m.StepsLeft = b - 1
	kW = Fn6050(m, bw)
	a = m.M
	b = m.StepsLeft
	dQ = kW
	goto dD
dE:
	m.StepsLeft = b - 1
	kY = Fn7550(m, dQ, bw)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		goto dH
	}
	gh = kY
	goto dF
dG:
	gj = gh
	goto q
aA:
	gk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	lc = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = base.B2i32(gk <= lc)
	ab = gk
	goto aB
aC:
	gl = ld
	goto aD
aE:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(X == 6) != 0 {
		goto dI
	}
	gn = bx
dJ:
	ac = gn
	goto aF
dI:
	gm = 1
	m.StepsLeft = b - 1
	lf = Fn7558(m, d, 16951779, gm)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == gm {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = ar
		B = d
		C = bx
		D = ab
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 6
		goto a
	}
	gn = lf
	goto dJ
aG:
	m.StepsLeft = b - 1
	li = Fn7558(m, d, ar, am)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = ar
		B = d
		C = ac
		D = ab
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 7
		goto a
	}
	dR = li
	goto aH
aI:
	m.StepsLeft = b - 1
	ll = Fn4753(m, j, d)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = al
		A = dR
		B = d
		C = ac
		D = ab
		E = am
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 8
		goto a
	}
	aA = ll
	goto aJ
aK:
	aX = am
	goto aL
aM:
	if aX != 0 {
		aB = al
		goto aX
	}
	if r != 0 {
		goto dK
	}
	m.StepsLeft = b - 1
	lp = Fn7938(m, p)
	a = m.M
	b = m.StepsLeft
	gp = lp
dL:
	by = base.B2i32(gp != aA)
	goto aN
dK:
	gp = q
	goto dL
aO:
	if by != 0 {
		goto aT
	}
	if k != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 32
	dk = -1
	goto h
aQ:
	ls = m.G1
	if ls == 2 {
		goto dM
	}
	cv = 16908059
	dT = 32
	dU = d
dN:
	lA = m.G1
	if lA == 2 {
		goto dO
	}
	dV = 0
dP:
	lH = m.G1
	gq = 0
	if base.B2i32(lH == gq)|base.B2i32(dV == gq) != 0 {
		goto dQ
	}
	dW = cv
dR:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(dV == 1) != 0 {
		goto dS
	}
dT:
	lM = m.G1
	if lM == 0 {
		goto dU
	}
dV:
	lW = m.G1
	if lW == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = by
		A = aA
		B = d
		C = ac
		D = ab
		E = aX
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 9
		goto a
	}
	goto aR
dM:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 12
	lw = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(dS)))
	ly = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	cv = lx
	dT = ly
	dU = lz
	goto dN
r:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = gt
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = gs
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = dU
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 12
	goto dV
dO:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	dV = lG
	goto dP
dQ:
	m.StepsLeft = b - 1
	lI = Fn4092(m, cv, dT, dU)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		gs = cv
		gt = 0
		goto r
	}
	dW = lI
	goto dR
dS:
	m.StepsLeft = b - 1
	Fn4115(m, dW)
	a = m.M
	b = m.StepsLeft
	gr = 1
	lL = m.G1
	if lL == gr {
		gs = dW
		gt = gr
		goto r
	}
	goto dT
dU:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gu = 0
	lZ = m.G1
	if lZ == 2 {
		goto dW
	}
	bz = aA
	gw = gu
dX:
	md = m.G1
	if md == 2 {
		goto dY
	}
	gx = gu
dZ:
	mk = m.G1
	if mk == 0 {
		goto d0
	}
	dY = gw
d1:
	mm = m.G1
	gy = 0
	if base.B2i32(mm == gy)|base.B2i32(gx == gy) != 0 {
		goto d2
	}
	gz = bz
d3:
	mp = m.G1
	if mp == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mz = m.G1
	if mz == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = by
		A = aA
		B = d
		C = ac
		D = ab
		E = aX
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 10
		goto a
	}
	cw = gB
	goto aV
dW:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 8
	ma = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(gv)))
	mc = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	bz = mb
	gw = mc
	goto dX
d5:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = 0
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bz
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = dY
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 8
	gB = 0
	goto s
dY:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 4
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	gx = mj
	goto dZ
d0:
	m.StepsLeft = b - 1
	ml = Fn6050(m, bz)
	a = m.M
	b = m.StepsLeft
	dY = ml
	goto d1
d2:
	m.StepsLeft = b - 1
	mn = Fn7550(m, dY, bz)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		goto d5
	}
	gz = mn
	goto d3
d4:
	gB = gz
	goto s
aW:
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	da = cw
	db = aA
	bL = d
	bM = ac
	bN = ab
	bO = aX
	bP = W
	bQ = Y
	bR = l
	goto g
aY:
	gC = d + 16
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	mC = base.B2i32(gD&32 == 0)
	if gD&32 == 0 {
		goto d6
	}
	mD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = mD
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gE
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c + 8
	cx = c + 152
	cy = mC
	goto aZ
d6:
	gE = gC
	goto d7
a0:
	m.StepsLeft = b - 1
	mF = Fn8085(m, 2497, cx, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = aB
		A = cx
		B = d
		C = ac
		D = ab
		E = cy
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 11
		goto a
	}
	dZ = mF
	goto a1
a2:
	cz = dZ
	goto a3
a4:
	if cz != 0 {
		ah = aB
		gQ = cz
		bF = cy
		goto bq
	}
	gF = *(*int32)(unsafe.Add(a, _consts[29]))
	d0 = gF
	bA = base.B2i32(gF != 44)
	goto a5
a6:
	if bA != 0 {
		gJ = aB
		cE = d0
		cF = bA
		goto bi
	}
	cA = base.B2i32(o == 2)
	goto a7
a8:
	if cA != 0 {
		bC = aB
		cD = cA
		bD = bA
		goto i
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	mL = base.B2i32(gG&32 == 0)
	if gG&32 == 0 {
		goto d8
	}
	mM = *(*int32)(unsafe.Add(a, uint32(s)))
	gH = mM
d9:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gH
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c + 8
	cB = c + 152
	aY = mL
	goto a9
d8:
	gH = s
	goto d9
ba:
	m.StepsLeft = b - 1
	mO = Fn8085(m, 2386, cB, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = aB
		A = cB
		B = d
		C = ac
		D = ab
		E = aY
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 12
		goto a
	}
	bB = mO
	goto bb
bc:
	if bB != 0 {
		bC = aB
		cD = bB
		bD = aY
		goto i
	}
	mR = *(*int32)(unsafe.Add(a, uint32(e)))
	cC = mR
	goto bd
be:
	m.StepsLeft = b - 1
	mT = Fn7591(m, cC, o)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cC
		A = bB
		B = d
		C = ac
		D = ab
		E = aY
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 13
		goto a
	}
	gI = mT
	goto bf
bg:
	at = 1
	a9 = d
	ba = ac
	bb = ab
	bc = aY
	bd = W
	be = Y
	aQ = 0
	bf = l
	goto b
bh:
	if k != 0 {
		cH = bC
		cI = cD
		bE = bD
		goto bo
	}
	eE = bC
	eF = d
	eG = ac
	eH = ab
	eI = bD
	eJ = W
	eK = Y
	eL = l
	goto k
bj:
	gK = base.B2i32(k == 0)
	if k == 0 {
		eE = gK
		eF = d
		eG = ac
		eH = ab
		eI = cF
		eJ = W
		eK = Y
		eL = l
		goto k
	}
	d1 = gK
	goto bk
bl:
	mZ = m.G1
	if mZ == 2 {
		goto ea
	}
	cG = 16908059
	d3 = cE
	d4 = d
eb:
	m7 = m.G1
	if m7 == 2 {
		goto ec
	}
	d5 = 0
ed:
	ne = m.G1
	gL = 0
	if base.B2i32(ne == gL)|base.B2i32(d5 == gL) != 0 {
		goto ee
	}
	d6 = cG
ef:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(d5 == 1) != 0 {
		goto eg
	}
eh:
	nj = m.G1
	if nj == 0 {
		goto ei
	}
ej:
	nt = m.G1
	if nt == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = d1
		A = cE
		B = d
		C = ac
		D = ab
		E = cF
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 14
		goto a
	}
	goto bm
ea:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 12
	m3 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m5 = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	cG = m4
	d3 = m5
	d4 = m6
	goto eb
t:
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = gO
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 4
	np = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = gN
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(d7)+8)) = d4
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 12
	goto ej
ec:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	d5 = nd
	goto ed
ee:
	m.StepsLeft = b - 1
	nf = Fn4092(m, cG, d3, d4)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		gN = cG
		gO = 0
		goto t
	}
	d6 = nf
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn4115(m, d6)
	a = m.M
	b = m.StepsLeft
	gM = 1
	ni = m.G1
	if ni == gM {
		gN = d6
		gO = gM
		goto t
	}
	goto eh
ei:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	if U == 0 {
		dc = cH
		ex = cI
		bS = d
		dd = ac
		de = ab
		df = bE
		dg = W
		dh = Y
		di = l
		goto j
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if gP != 0 {
		dc = gP
		ex = cI
		bS = d
		dd = ac
		de = ab
		df = bE
		dg = W
		dh = Y
		di = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	at = 5
	a9 = d
	ba = ac
	bb = ab
	bc = bE
	bd = W
	be = Y
	aQ = h
	bf = l
	goto b
br:
	nx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cJ = base.B2i32(nx&61440 != 40960)
	goto bs
bt:
	if cJ != 0 {
		eu = ah
		c3 = cJ
		c4 = ac
		c5 = ab
		c6 = bF
		c7 = W
		c8 = Y
		c9 = l
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	if r != 0 {
		goto ek
	}
	m.StepsLeft = b - 1
	nz = Fn7938(m, p)
	a = m.M
	b = m.StepsLeft
	gR = nz
el:
	cK = gR
	goto bu
ek:
	gR = q
	goto el
bv:
	m.StepsLeft = b - 1
	nB = Fn4768(m, j, d, cK)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = cK
		B = d
		C = ac
		D = ab
		E = bF
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 15
		goto a
	}
	d8 = nB
	goto bw
bx:
	m.StepsLeft = b - 1
	nE = Fn4286(m, d, g)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = d8
		B = d
		C = ac
		D = ab
		E = bF
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 16
		goto a
	}
	aC = nE
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aC
	gS = aC + 16
	nH = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if nI&32 != 0 {
		goto em
	}
	gT = gS
en:
	aj = gT
	bG = nH
	goto bA
em:
	nJ = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = nJ
	goto en
bB:
	gU = 0
	nL = m.G1
	if nL == 2 {
		goto eo
	}
	cL = aC
	gW = gU
ep:
	nS = m.G1
	if nS != 0 {
		goto eq
	}
	d9 = 0
er:
	nT = m.G1
	nU = m.G1
	if nU == 2 {
		goto es
	}
	gX = gU
et:
	if base.B2i32(nT == 0)|base.B2i32(gX == 0) != 0 {
		goto eu
	}
	ea = cL
ev:
	n3 = m.G1
	if n3 == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	of = m.G1
	if of == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = aC
		B = d
		C = ac
		D = aj
		E = bG
		F = c
		G = W
		H = Y
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 17
		goto a
	}
	g1 = g0
	goto bC
ex:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = 0
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cL
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = d9
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 8
	g0 = 0
	goto u
eo:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 8
	nP = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(nP)))
	nQ = *(*int32)(unsafe.Add(a, uint32(gV)))
	nR = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	cL = nQ
	gW = nR
	goto ep
eq:
	d9 = gW
	goto er
es:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 4
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	gX = n0
	goto et
eu:
	m.StepsLeft = b - 1
	n1 = Fn3561(m, cL)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		goto ex
	}
	ea = n1
	goto ev
ew:
	if ea < 0 {
		eb = d9
		goto v
	}
	gY = ea & 16777215
	n4 = *(*int32)(unsafe.Add(a, _consts[54]))
	if n4 <= gY {
		eb = 0
		goto v
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(gY<<4)+uint32(_consts[55])))
	eb = n5
v:
	g0 = eb
	goto u
bD:
	ec = bG + aj
	oh = base.B2i32(uint32(ec) <= uint32(aj))
	if uint32(ec) <= uint32(aj) {
		cN = aj
		ed = oh
		goto w
	}
	cM = aj
	g2 = bG
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	g4 = base.B2i32(g3 != 47)
	if g3 != 47 {
		cN = cM
		ed = g4
		goto w
	}
	g5 = 1
	g6 = g2 - g5
	if g6 != 0 {
		cM = cM + g5
		g2 = g6
		goto ey
	}
	cN = ec
	ed = g4
w:
	g7 = cN - aj
	ak = cN
	cO = base.B2i32(g7 <= 0)
	an = g7
	cP = ed
	goto bE
bF:
	if cO != 0 {
		a2 = cO
		a3 = aj
		a4 = W
		a5 = cP
		a6 = l
		goto b3
	}
	oj = *(*int32)(unsafe.Add(a, uint32(c)+152))
	aZ = oj
	goto bG
bH:
	g8 = 0
	ol = m.G1
	if ol == 2 {
		goto ez
	}
	cQ = aZ
	ha = g8
eA:
	os = m.G1
	if os != 0 {
		goto eB
	}
	ee = 0
eC:
	ot = m.G1
	ou = m.G1
	if ou == 2 {
		goto eD
	}
	hb = g8
eE:
	if base.B2i32(ot == 0)|base.B2i32(hb == 0) != 0 {
		goto eF
	}
	ef = cQ
eG:
	oD = m.G1
	if oD == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	oP = m.G1
	if oP == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = aZ
		D = aj
		E = an
		F = c
		G = W
		H = cP
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 18
		goto a
	}
	as = he
	goto bI
eI:
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = 0
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 4
	oL = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = cQ
	*(*int32)(unsafe.Add(a, uint32(hd)+4)) = ee
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 8
	he = 0
	goto x
ez:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 8
	op = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(op)))
	oq = *(*int32)(unsafe.Add(a, uint32(g9)))
	or = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	cQ = oq
	ha = or
	goto eA
eB:
	ee = ha
	goto eC
eD:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 4
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	hb = oA
	goto eE
eF:
	m.StepsLeft = b - 1
	oB = Fn3561(m, cQ)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		goto eI
	}
	ef = oB
	goto eG
eH:
	if ef < 0 {
		eg = ee
		goto y
	}
	hc = ef & 16777215
	oE = *(*int32)(unsafe.Add(a, _consts[54]))
	if oE <= hc {
		eg = 0
		goto y
	}
	oF = *(*int32)(unsafe.Add(a, uint32(hc<<4)+uint32(_consts[55])))
	eg = oF
y:
	he = eg
	goto x
bJ:
	hf = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hf
	cR = hf
	goto bK
bL:
	hg = 0
	oS = m.G1
	if oS == 2 {
		goto eJ
	}
	cS = cR
	ei = hg
	cT = an
eK:
	o0 = m.G1
	if o0 == 2 {
		goto eL
	}
	ej = hg
eM:
	o7 = m.G1
	hh = 0
	if base.B2i32(o7 == hh)|base.B2i32(ej == hh) != 0 {
		goto eN
	}
	cU = cT
eO:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(ej == 1) != 0 {
		goto eP
	}
eQ:
	pc = m.G1
	if pc == 0 {
		goto eR
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	pm = m.G1
	if pm == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = aZ
		D = cR
		E = an
		F = c
		G = W
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 19
		goto a
	}
	aD = hl
	goto bM
eJ:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 12
	oW = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(oW)))
	oX = *(*int32)(unsafe.Add(a, uint32(eh)))
	oY = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	cS = oX
	ei = oY
	cT = oZ
	goto eK
A:
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = hk
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 4
	pi = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = cS
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(ek)+8)) = hj
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 12
	hl = 0
	goto z
eL:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 4
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	ej = o6
	goto eM
eN:
	m.StepsLeft = b - 1
	o8 = Fn7615(m, cS, ei, cT)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		hj = cT
		hk = 0
		goto A
	}
	cU = o8
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn7601(m, cU, cS)
	a = m.M
	b = m.StepsLeft
	hi = 1
	pb = m.G1
	if pb == hi {
		hj = cU
		hk = hi
		goto A
	}
	goto eQ
eR:
	hl = cU
	goto z
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aD
	po = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = po
	goto bO
bP:
	m.StepsLeft = b - 1
	pq = Fn3593(m, aN, aD)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = aZ
		D = aD
		E = an
		F = c
		G = aN
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = l
		R = U
		S = s
		T = 20
		goto a
	}
	a0 = pq
	goto bQ
bR:
	if a0 == 0 {
		goto eS
	}
	pt = *(*int32)(unsafe.Add(a, uint32(a0+68)))
	hm = pt & 16777215
eT:
	a1 = base.B2i32(hm != 2)
	goto bS
eS:
	hm = 0
	goto eT
bT:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(X == 21) != 0 {
		goto eU
	}
	bH = a0
eV:
	py = m.G1
	pz = m.G1
	if pz != 0 {
		goto eW
	}
	cV = base.B2i32(bH != 2)
eX:
	if cV != 0 {
		goto eY
	}
	ho = 1
eZ:
	if ho != 0 {
		goto e0
	}
	cW = bH
e1:
	pD = m.G1
	if pD != 0 {
		goto e2
	}
	hq = 0
	if cW < hq {
		el = hq
		goto B
	}
	hr = cW & 16777215
	pE = *(*int32)(unsafe.Add(a, _consts[54]))
	if pE <= hr {
		el = 0
		goto B
	}
	pF = *(*int32)(unsafe.Add(a, uint32(hr<<4)+uint32(_consts[55])))
	el = pF
B:
	hs = el
e3:
	bI = hs
	ht = cV
	goto bU
eU:
	m.StepsLeft = b - 1
	pw = Fn3561(m, aN)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = a0
		D = aD
		E = an
		F = c
		G = aN
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a1
		R = U
		S = s
		T = 21
		goto a
	}
	bH = pw
	goto eV
eW:
	cV = aN
	goto eX
eY:
	ho = py
	goto eZ
e0:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(X == 22) != 0 {
		goto e4
	}
	hp = bH
e5:
	cW = hp
	goto e1
e4:
	m.StepsLeft = b - 1
	pB = Fn3561(m, aD)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = bH
		D = aD
		E = an
		F = c
		G = cV
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a1
		R = U
		S = s
		T = 22
		goto a
	}
	hp = pB
	goto e5
e2:
	hs = cW
	goto e3
bV:
	pH = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bJ = pH
	cX = base.B2i32(bI == as)
	goto bW
bX:
	hu = pI
	goto bY
bZ:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(X == 23) != 0 {
		goto e6
	}
	eq = bJ
e7:
	qd = m.G1
	if qd == 0 {
		goto e8
	}
e9:
	er = eq
	goto b0
e6:
	pK = m.G1
	if pK == 2 {
		goto fa
	}
	cY = bJ
	en = as
	eo = bI
fb:
	pS = m.G1
	pT = m.G1
	if pT == 2 {
		goto fc
	}
	hv = 0
fd:
	if base.B2i32(pS == 0)|base.B2i32(hv == 0) != 0 {
		goto fe
	}
	hx = cY
ff:
	p2 = m.G1
	if p2 == 0 {
		goto fg
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	qc = m.G1
	if qc == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = ah
		A = ak
		B = d
		C = bI
		D = bJ
		E = an
		F = c
		G = cX
		H = as
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a1
		R = U
		S = s
		T = 23
		goto a
	}
	eq = hy
	goto e7
fa:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 12
	pO = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = *(*int32)(unsafe.Add(a, uint32(em)))
	pQ = *(*int32)(unsafe.Add(a, uint32(em)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(em)+8))
	cY = pP
	en = pQ
	eo = pR
	goto fb
fh:
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = hw
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 4
	p8 = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = cY
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = eo
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 12
	hy = 0
	goto C
fc:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 4
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	hv = pZ
	goto fd
fe:
	hw = 0
	m.StepsLeft = b - 1
	p0 = Fn7549(m, cY, en, eo, hw, 2)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		goto fh
	}
	hx = p0
	goto ff
fg:
	hy = hx
	goto C
e8:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = eq
	goto e9
b1:
	*(*int32)(unsafe.Add(a, uint32(e))) = er
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	goto b2
b4:
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cZ = base.B2i32(qg == 0)
	a7 = -1
	goto b5
b6:
	m.StepsLeft = b - 1
	qi = Fn4433(m, i, e, ak, d, j, k, cZ)
	a = m.M
	b = m.StepsLeft
	qj = m.G1
	if qj == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = cZ
		A = ak
		B = d
		C = a2
		D = a3
		E = a7
		F = c
		G = a4
		H = a5
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a6
		R = U
		S = s
		T = 24
		goto a
	}
	a8 = qi
	goto b7
b8:
	if a8 != 0 {
		hK = ak
		c2 = a7
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 152
	ql = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = ql
	goto b9
ca:
	hz = 0
	qn = m.G1
	if qn == 2 {
		goto fi
	}
	aO = c0
	hB = hz
fj:
	qu = m.G1
	if qu == 2 {
		goto fk
	}
	hC = hz
fl:
	qB = m.G1
	if qB == 0 {
		goto fm
	}
	es = hB
fn:
	qD = m.G1
	if qD == 0 {
		goto fo
	}
	et = es
fp:
	qF = m.G1
	hD = 0
	if base.B2i32(qF == hD)|base.B2i32(hC == hD) != 0 {
		goto fq
	}
	hF = aO
fr:
	hG = hF
fs:
	qI = m.G1
	if qI == 0 {
		goto ft
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	qS = m.G1
	if qS == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = a8
		A = c0
		B = d
		C = a2
		D = a3
		E = a7
		F = c
		G = a4
		H = a5
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a6
		R = U
		S = s
		T = 25
		goto a
	}
	c1 = hI
	goto cb
fi:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 8
	qr = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(qr)))
	qs = *(*int32)(unsafe.Add(a, uint32(hA)))
	qt = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	aO = qs
	hB = qt
	goto fj
fu:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = 0
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = aO
	*(*int32)(unsafe.Add(a, uint32(hH)+4)) = et
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 8
	hI = 0
	goto D
fk:
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 4
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	hC = qA
	goto fl
fm:
	qC = *(*int32)(unsafe.Add(a, uint32(aO)))
	es = base.B2i32(qC&18432 == 2048)
	goto fn
fo:
	if es != 0 {
		hG = aO
		goto fs
	}
	m.StepsLeft = b - 1
	qE = Fn6050(m, aO)
	a = m.M
	b = m.StepsLeft
	et = qE
	goto fp
fq:
	hE = 1
	m.StepsLeft = b - 1
	qG = Fn7525(m, et, aO, hE)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == hE {
		goto fu
	}
	hF = qG
	goto fr
ft:
	hI = hG
	goto D
cc:
	m.StepsLeft = b - 1
	qU = Fn4768(m, j, d, c1)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = a8
		A = c1
		B = d
		C = a2
		D = a3
		E = a7
		F = c
		G = a4
		H = a5
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = a6
		R = U
		S = s
		T = 26
		goto a
	}
	goto cd
ce:
	hJ = a7
	goto cf
ch:
	at = base.B2i32(a8 != 0)
	a9 = d
	ba = a2
	bb = a3
	bc = c2
	bd = a4
	be = a5
	aQ = c2
	bf = a6
	goto b
cj:
	hL = 0
	qZ = m.G1
	if qZ == 2 {
		goto fv
	}
	aP = d
	hN = hL
fw:
	q6 = m.G1
	if q6 == 2 {
		goto fx
	}
	hO = hL
fy:
	rd = m.G1
	if rd == 0 {
		goto fz
	}
	ev = hN
fA:
	rf = m.G1
	if rf == 0 {
		goto fB
	}
	ew = ev
fC:
	rh = m.G1
	hP = 0
	if base.B2i32(rh == hP)|base.B2i32(hO == hP) != 0 {
		goto fD
	}
	hR = aP
fE:
	hS = hR
fF:
	rk = m.G1
	if rk == 0 {
		goto fG
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ru = m.G1
	if ru == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = eu
		A = c3
		B = d
		C = c4
		D = c5
		E = c6
		F = c
		G = c7
		H = c8
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = c9
		R = U
		S = s
		T = 27
		goto a
	}
	bK = hU
	goto ck
fv:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 8
	q3 = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(q3)))
	q4 = *(*int32)(unsafe.Add(a, uint32(hM)))
	q5 = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	aP = q4
	hN = q5
	goto fw
fH:
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = 0
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 4
	rq = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = aP
	*(*int32)(unsafe.Add(a, uint32(hT)+4)) = ew
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 8
	hU = 0
	goto E
fx:
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 - 4
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	hO = rc
	goto fy
fz:
	re = *(*int32)(unsafe.Add(a, uint32(aP)))
	ev = base.B2i32(re&18432 == 2048)
	goto fA
fB:
	if ev != 0 {
		hS = aP
		goto fF
	}
	m.StepsLeft = b - 1
	rg = Fn6050(m, aP)
	a = m.M
	b = m.StepsLeft
	ew = rg
	goto fC
fD:
	hQ = 1
	m.StepsLeft = b - 1
	ri = Fn7525(m, ew, aP, hQ)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == hQ {
		goto fH
	}
	hR = ri
	goto fE
fG:
	hU = hS
	goto E
cl:
	m.StepsLeft = b - 1
	rw = Fn4768(m, j, bK, bK)
	a = m.M
	b = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = bK
		A = c3
		B = d
		C = c4
		D = c5
		E = c6
		F = c
		G = c7
		H = c8
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = c9
		R = U
		S = s
		T = 28
		goto a
	}
	hV = rw
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto co
cp:
	at = 0
	a9 = bL
	ba = bM
	bb = bN
	bc = bO
	bd = bP
	be = bQ
	aQ = h
	bf = bR
	goto b
cq:
	rB = m.G1
	if rB == 2 {
		goto fI
	}
	dj = 16908059
	ez = 44
	eA = bS
fJ:
	rJ = m.G1
	if rJ == 2 {
		goto fK
	}
	eB = 0
fL:
	rQ = m.G1
	hW = 0
	if base.B2i32(rQ == hW)|base.B2i32(eB == hW) != 0 {
		goto fM
	}
	eC = dj
fN:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(eB == 1) != 0 {
		goto fO
	}
fP:
	rV = m.G1
	if rV == 0 {
		goto fQ
	}
fR:
	r5 = m.G1
	if r5 == 1 {
		t = i
		u = e
		v = V
		w = o
		x = j
		y = k
		z = dc
		A = ex
		B = bS
		C = dd
		D = de
		E = df
		F = c
		G = dg
		H = dh
		I = f
		J = p
		K = g
		L = n
		N = h
		O = q
		P = r
		Q = di
		R = U
		S = s
		T = 29
		goto a
	}
	goto cr
fI:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 12
	rF = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(rF)))
	rG = *(*int32)(unsafe.Add(a, uint32(ey)))
	rH = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	rI = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	dj = rG
	ez = rH
	eA = rI
	goto fJ
F:
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = hZ
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 + 4
	r1 = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = hY
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(eD)+8)) = eA
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + 12
	goto fR
fK:
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM - 4
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	eB = rP
	goto fL
fM:
	m.StepsLeft = b - 1
	rR = Fn4092(m, dj, ez, eA)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		hY = dj
		hZ = 0
		goto F
	}
	eC = rR
	goto fN
fO:
	m.StepsLeft = b - 1
	Fn4115(m, eC)
	a = m.M
	b = m.StepsLeft
	hX = 1
	rU = m.G1
	if rU == hX {
		hY = eC
		hZ = hX
		goto F
	}
	goto fP
fQ:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	h0 = 1
	h1 = -1
	goto cu
cv:
	r9 = base.B2i32(at == 0)
	if at == 0 {
		bo = V
		fk = at
		fl = r9
		fm = a9
		cf = ba
		ao = bb
		dv = bc
		au = bd
		av = be
		fn = n
		h = aQ
		l = bf
		goto W
	}
	goto cw
cx:
	if at == 5 {
		dk = n
		goto h
	}
	h2 = aQ
	goto cy
cz:
	m.G0 = c + 160
	m.StepsLeft = b
	return dk
}
func Fn4626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, kw, kx, ky, kz, kA, s, kB, kC, kD, kE, kF, kG, kH, cx, a2 int32
	var n, c, ex, ey, a3, kI, kJ, kK, kL, kM, kN, kO, d, kP, ez, a4 int32
	var o, kQ, cy, eA, eB, eC, cz, a5, kR, eD, eE, kS, kT, kU, kV, kW int32
	var eF, kX, kY, a6, eG, kZ, k0, k1, k2, k3, k4, k5, eH, k6, k7, a7 int32
	var k8, eI, cA, k9, la, v, lb, eJ, lc, eK, ld, le, lf, lg, lh, li int32
	var eL, lj, lk, ll, eM, lm, cB, ln, q, l, lo, a8, lp, eN, aw, w int32
	var eO, lq, lr, eP, ls, lt, lu, lv, lw, eQ, lx, ly, a9, eR, lz, lA int32
	var lB, lC, lD, lE, lF, eS, lG, lH, ba, lI, eT, cC, lJ, lK, x, lL int32
	var eU, lM, eV, lN, lO, lP, lQ, lR, lS, eW, lT, lU, lV, eX, eY, lW int32
	var eZ, bb, lX, lY, lZ, cD, l4, bc, l5, l6, l7, bd, e0, e1, cE, p int32
	var l8, l9, e2, ma, e3, mb, e4, mc, e5, md, e6, t, e7, me, e8, mf int32
	var e9, mg, fa, mh, fb, fc, be, cF, cG, mi, fd, mj, mk, ml, mm, mn int32
	var fe, mo, mp, bf, ff, mq, mr, ms, mt, mu, mv, mw, fg, mx, my, bg int32
	var mz, fh, cH, mA, mB, y, mC, fi, mD, fj, mE, mF, mG, mH, mI, mJ int32
	var fk, mK, mL, mM, fl, mN, fm, bh, bi, bj, mO, mP, mQ, fn, mR, bk int32
	var fo, fp, fq, cI, cJ, cK, mS, mT, mU, fr, cL, fs, ft, cM, bl, cN int32
	var mV, fu, mW, mX, mY, mZ, m0, fv, m1, m2, bm, fw, m3, m4, m5, m6 int32
	var m7, m8, m9, fx, na, nb, bn, nc, fy, cO, nd, ne, z, nf, fz, ng int32
	var fA, nh, ni, nj, nk, nl, nm, fB, nn, no, np, fC, nq, cP, nr, ax int32
	var r, A, fD, ay, fE, ns, nt, nu, nv, fF, az, B, fG, nw, nx, fH int32
	var ny, nz, nA, nB, nC, fI, nD, nE, bo, fJ, nF, nG, nH, nI, nJ, nK int32
	var nL, fK, nM, nN, bp, nO, fL, cQ, nP, nQ, C, nR, fM, nS, fN, nT int32
	var nU, nV, nW, nX, nY, fO, nZ, n0, n1, fP, n2, fQ, bq, n3, n4, n5 int32
	var fR, n6, br, fS, fT, fU, fV, cR, cS, cT, cU, cV, n7, cW, fW, fX int32
	var cX, bs, n8, fY, n9, oa, ob, oc, od, fZ, oe, of, bt, f0, og, oh int32
	var oi, oj, ok, ol, om, f1, on, oo, bu, op, f2, cY, oq, or, D, os int32
	var f3, ot, f4, ou, ov, ow, ox, oy, oz, f5, oA, oB, oC, f6, oD, cZ int32
	var oE, aA, E, F, f7, aB, f8, oF, f9, aC, G, ga, oG, oH, gb, oI int32
	var oJ, oK, oL, oM, gc, oN, oO, bv, gd, oP, oQ, oR, oS, oT, oU, oV int32
	var ge, oW, oX, bw, oY, gf, c0, oZ, o0, H, o1, gg, o2, gh, o3, o4 int32
	var o5, o6, o7, o8, gi, o9, pa, pb, gj, pc, gk, bx, pd, pe, pf, gl int32
	var pg, by, gm, gn, gp, gq, c1, c2, c3, c4, c5, ph, c6, gr, gs, c7 int32
	var bz, pi, gt, pj, pk, pl, pm, pn, gu, po, pp, bA, gv, pq, pr, ps int32
	var pt, pu, pv, pw, gw, px, py, bB, pz, gx, c8, pA, pB, I, pC, gy int32
	var pD, gz, pE, pF, pG, pH, pI, pJ, gA, pK, pL, pM, gB, pN, c9, pO int32
	var aD, J, K, gC, aE, gD, pP, gE, aF, L, gF, pQ, pR, gG, pS, pT int32
	var pU, pV, pW, gH, pX, pY, bC, gI, pZ, p0, p1, p2, p3, p4, p5, gJ int32
	var p6, p7, bD, p8, gK, da, p9, qa, N, qb, gL, qc, gM, qd, qe, qf int32
	var qg, qh, qi, gN, qj, qk, ql, gO, qm, gP, bE, qn, qo, qp, gQ, qq int32
	var bF, gR, gS, gT, gU, db, dc, dd, de, df, qr, dg, gV, gW, dh, bG int32
	var qs, gX, qt, qu, qv, qw, qx, gY, qy, qz, bH, gZ, qA, qB, qC, qD int32
	var qE, qF, qG, g0, qH, qI, bI, qJ, g1, di, qK, qL, O, qM, g2, qN int32
	var g3, qO, qP, qQ, qR, qS, qT, g4, qU, qV, qW, g5, qX, dj, qY, aG int32
	var P, Q, g6, aH, R, qZ, g7, aI, g8, q0, g9, q1, ha, q2, q3, q4 int32
	var q5, q6, hb, q7, q8, bJ, hc, q9, ra, rb, rc, rd, re, rf, hd, rg int32
	var rh, bK, ri, he, dk, rj, rk, S, rl, hf, rm, hg, rn, ro, rp, rq int32
	var rr, rs, hh, rt, ru, rv, hi, rw, hj, bL, rx, ry, rz, hk, rA, bM int32
	var hl, hm, hn, dl, dm, dn, do, dp, dq, rB, rC, rD, dr, ho, hp, ds int32
	var bN, rE, hq, rF, rG, rH, rI, rJ, hr, rK, rL, bO, hs, rM, rN, rO int32
	var rP, rQ, rR, rS, ht, rT, rU, bP, rV, hu, dt, rW, rX, T, rY, hv int32
	var rZ, hw, r0, r1, r2, r3, r4, r5, hx, r6, r7, r8, hy, r9, du, sa int32
	var dv, U, V, hz, aJ, aK, sb, sc, sd, hA, aL, W, hB, se, sf, hC int32
	var sg, sh, si, sj, sk, hD, sl, sm, bQ, hE, sn, so, sp, sq, sr, ss int32
	var st, hF, su, sv, bR, sw, hG, dw, sx, sy, X, sz, hH, sA, hI, sB int32
	var sC, sD, sE, sF, sG, hJ, sH, sI, sJ, hK, sK, hL, bS, sL, sM, sN int32
	var hM, sO, bT, hN, hO, hP, hQ, dx, dy, dz, dA, dB, sP, dC, hR, hS int32
	var dD, bU, sQ, hT, sR, sS, sT, sU, sV, hU, sW, sX, bV, hV, sY, sZ int32
	var s0, s1, s2, s3, s4, hW, s5, s6, bW, s7, hX, dE, s8, s9, Y, ta int32
	var hY, tb, hZ, tc, td, te, tf, tg, th, h0, ti, tj, tk, h1, tl, dF int32
	var tm, h2, Z, aa, h3, aM, aN, tn, h4, aO, ab, h5, to, tp, h6, tq int32
	var tr, ts, tt, tu, h7, tv, tw, bX, h8, tx, ty, tz, tA, tB, tC, tD int32
	var h9, tE, tF, bY, tG, ia, dG, tH, tI, ac, tJ, ib, tK, ic, tL, tM int32
	var tN, tO, tP, tQ, id, tR, tS, tT, ie, tU, ig, bZ, tV, tW, tX, ih int32
	var tY, b0, ii, ij, ik, il, dH, dI, dJ, dK, dL, tZ, dM, im, in, dN int32
	var b1, t0, io, t1, t2, t3, t4, t5, ip, t6, t7, b2, iq, t8, t9, ua int32
	var ub, uc, ud, ue, ir, uf, ug, b3, uh, is, dO, ui, uj, ad, uk, it int32
	var ul, iu, um, un, uo, up, uq, ur, iv, us, ut, uu, iw, uv, dP, uw int32
	var ix, ae, af, iy, aP, aQ, ux, iz, aR, ag, iA, uy, uz, iB, uA, uB int32
	var uC, uD, uE, iC, uF, uG, b4, iD, uH, uI, uJ, uK, uL, uM, uN, iE int32
	var uO, uP, b5, uQ, iF, dQ, uR, uS, ah, uT, iG, uU, iH, uV, uW, uX int32
	var uY, uZ, u0, iI, u1, u2, u3, iJ, u4, iK, b6, u5, u6, u7, iL, u8 int32
	var b7, iM, iN, iO, iP, dR, dS, dT, dU, dV, u9, dW, iQ, iR, dX, b8 int32
	var va, iS, vb, vc, vd, ve, vf, iT, vg, vh, b9, iU, vi, vj, vk, vl int32
	var vm, vn, vo, iV, vp, vq, ca, vr, iW, dY, vs, vt, ai, vu, iX, vv int32
	var iY, vw, vx, vy, vz, vA, vB, iZ, vC, vD, vE, i0, vF, dZ, vG, i1 int32
	var aj, ak, i2, aS, aT, vH, i3, aU, al, i4, vI, vJ, i5, vK, vL, vM int32
	var vN, vO, i6, vP, vQ, cb, i7, vR, vS, vT, vU, vV, vW, vX, i8, vY int32
	var vZ, cc, v0, i9, d0, v1, v2, am, v3, ja, v4, jb, v5, v6, v7, v8 int32
	var v9, wa, jc, wb, wc, wd, jd, we, je, cd, wf, wg, wh, jf, wi, ce int32
	var jg, jh, ji, jj, d1, d2, d3, d4, d5, wj, d6, jk, jl, d7, cf, wk int32
	var jm, wl, wm, wn, wo, wp, jn, wq, wr, cg, jo, ws, wt, wu, wv, ww int32
	var wx, wy, jp, wz, wA, ch, wB, jq, d8, wC, wD, an, wE, jr, wF, js int32
	var wG, wH, wI, wJ, wK, wL, jt, wM, wN, wO, ju, wP, d9, wQ, jv, ao int32
	var ap, aq, aV, aW, wR, jw, aX, jx, wS, jy, wT, jz, wU, wV, wW, wX int32
	var wY, jA, wZ, w0, ci, jB, w1, w2, w3, w4, w5, w6, w7, jC, w8, w9 int32
	var cj, xa, jD, ea, xb, xc, ar, xd, jE, xe, jF, xf, xg, xh, xi, xj int32
	var xk, jG, xl, xm, xn, jH, xo, jI, ck, xp, xq, xr, jJ, xs, cl, jK int32
	var jL, jM, jN, eb, ec, ed, ee, ef, xt, eg, jO, jP, eh, cm, xu, jQ int32
	var xv, xw, xx, xy, xz, jR, xA, xB, cn, jS, xC, xD, xE, xF, xG, xH int32
	var xI, jT, xJ, xK, co, xL, jU, ei, xM, xN, as, xO, jV, xP, jW, xQ int32
	var xR, xS, xT, xU, xV, jX, xW, xX, xY, jY, xZ, ej, x0, jZ, ek, aY int32
	var cp, aZ, cq, x1, j0, cr, a0, x2, j1, j2, x3, j3, x4, x5, x6, x7 int32
	var x8, j4, x9, ya, cs, j5, yb, yc, yd, ye, yf, yg, yh, j6, yi, yj int32
	var ct, yk, j7, el, yl, ym, at, yn, j8, yo, j9, yp, yq, yr, ys, yt int32
	var yu, ka, yv, yw, yx, kb, yy, kc, em, cu, yz, yA, yB, kd, ke, kf int32
	var en, kg, kh, ki, yC, kj, eo, au, ep, eq, er, es, yD, yE, yF, yG int32
	var et, kk, kl, eu, ev, yH, km, yI, yJ, yK, yL, yM, kn, yN, yO, cv int32
	var ko, yP, yQ, yR, yS, yT, yU, yV, kp, yW, yX, cw, yY, kq, ew, yZ int32
	var y0, av, y1, kr, y2, ks, y3, y4, y5, y6, y7, y8, kt, y9, za, zb int32
	var ku, zc, kv, zd, e, f, g, h, i, j, k, ze, zf, zg, zh, zi int32
	var zj, u, zk, zl, zm int32
	a1 = 0
	kw = m.G1
	if kw == 2 {
		goto A
	}
	cx = l0
	a2 = l1
	n = l2
	c = l3
	ex = a1
	ey = a1
	a3 = a1
B:
	kI = m.G1
	if kI == 2 {
		goto C
	}
	d = a1
D:
	kP = m.G1
	if kP == 0 {
		goto E
	}
	a4 = ex
	o = ey
F:
	kQ = m.G1
	if kQ == 0 {
		goto G
	}
	cz = cx
	a5 = a2
H:
	kR = m.G1
	eD = 0
	if base.B2i32(kR == eD)|base.B2i32(d == eD) != 0 {
		goto I
	}
	cB = cz
J:
	ln = m.G1
	if ln == 0 {
		goto K
	}
	q = cB
	l = a5
L:
	lo = m.G1
	if lo != 0 {
		goto M
	}
	a8 = base.B2i32(n == 2)
N:
	lp = m.G1
	if lp == 0 {
		goto O
	}
	aw = a8
	w = a3
P:
	eO = 1
	lq = m.G1
	if lq|w == 0 {
		bb = aw<<(uint(eO)%32) | eO
		goto Q
	}
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(d == 1) != 0 {
		goto R
	}
	eZ = aw
S:
	bb = eZ
Q:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(d == 2) != 0 {
		goto T
	}
	cD = bb
U:
	l4 = m.G1
	if l4 == 0 {
		goto V
	}
	cE = cD
	p = w
W:
	l8 = m.G1
	if l8 == 0 {
		goto X
	}
	be = cE
	cF = o
	cG = p
Y:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(d == 3) != 0 {
		goto Z
	}
	fm = be
aa:
	bh = cF
	bi = cG
	bj = fm
ab:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(d == 4) != 0 {
		goto ac
	}
	fn = bj
ad:
	mR = m.G1
	if mR == 0 {
		goto ae
	}
	fp = fn
	fq = bh
af:
	cI = fp
	cJ = fq
	cK = bi
ag:
	mS = m.G1
	if mS == 0 {
		goto ah
	}
	cM = q
	bl = l
	cN = n
ai:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	cP = cM
ak:
	nr = m.G1
	if nr == 0 {
		goto al
	}
	ax = cP
	r = bl
	A = cN
	fD = cI
	ay = cJ
	fE = cK
am:
	ns = m.G1
	if ns == 0 {
		goto an
	}
	az = fD
	B = fE
ao:
	fG = 1
	nw = m.G1
	if nw|B == 0 {
		bq = az<<(uint(fG)%32) | fG
		goto ap
	}
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(d == 6) != 0 {
		goto aq
	}
	fQ = az
ar:
	bq = fQ
ap:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(d == 7) != 0 {
		goto as
	}
	fR = bq
at:
	n6 = m.G1
	if n6 == 0 {
		goto au
	}
	fT = fR
	fU = ay
av:
	fV = ax
	cR = r
	cS = A
	cT = fT
	cU = fU
	cV = B
aw:
	n7 = m.G1
	if n7 == 0 {
		goto ax
	}
	cX = fV
	bs = cR
ay:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(d == 8) != 0 {
		goto az
	}
	cZ = cX
aA:
	oE = m.G1
	if oE == 0 {
		goto aB
	}
	aA = cZ
	E = bs
	F = cS
	f7 = cT
	aB = cU
	f8 = cV
aC:
	oF = m.G1
	if oF == 0 {
		goto aD
	}
	aC = f7
	G = f8
aE:
	ga = 1
	oG = m.G1
	if oG|G == 0 {
		bx = aC<<(uint(ga)%32) | ga
		goto aF
	}
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(d == 9) != 0 {
		goto aG
	}
	gk = aC
aH:
	bx = gk
aF:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(d == 10) != 0 {
		goto aI
	}
	gl = bx
aJ:
	pg = m.G1
	if pg == 0 {
		goto aK
	}
	gn = gl
	gp = aB
aL:
	gq = aA
	c1 = E
	c2 = F
	c3 = gn
	c4 = gp
	c5 = G
aM:
	ph = m.G1
	if ph == 0 {
		goto aN
	}
	c7 = gq
	bz = c1
aO:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(d == 11) != 0 {
		goto aP
	}
	c9 = c7
aQ:
	pO = m.G1
	if pO == 0 {
		goto aR
	}
	aD = c9
	J = bz
	K = c2
	gC = c3
	aE = c4
	gD = c5
aS:
	pP = m.G1
	if pP == 0 {
		goto aT
	}
	aF = gC
	L = gD
aU:
	gF = 1
	pQ = m.G1
	if pQ|L == 0 {
		bE = aF<<(uint(gF)%32) | gF
		goto aV
	}
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(d == 12) != 0 {
		goto aW
	}
	gP = aF
aX:
	bE = gP
aV:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(d == 13) != 0 {
		goto aY
	}
	gQ = bE
aZ:
	qq = m.G1
	if qq == 0 {
		goto a0
	}
	gS = gQ
	gT = aE
a1:
	gU = aD
	db = J
	dc = K
	dd = gS
	de = gT
	df = L
a2:
	qr = m.G1
	if qr == 0 {
		goto a3
	}
	dh = gU
	bG = db
a4:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(d == 14) != 0 {
		goto a5
	}
	dj = dh
a6:
	qY = m.G1
	if qY == 0 {
		goto a7
	}
	aG = dj
	P = bG
	Q = dc
	g6 = dd
	aH = de
	R = df
a8:
	qZ = m.G1
	if qZ != 0 {
		goto a9
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(P+84)))
	aI = g7
	g8 = base.B2i32(1073741823 < uint32(g7))
ba:
	q0 = m.G1
	if g8|q0 == 0 {
		goto bb
	}
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(d == 15) != 0 {
		goto bc
	}
	hj = aI
bd:
	bL = hj
be:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(d == 16) != 0 {
		goto bf
	}
	hk = bL
bg:
	rA = m.G1
	if rA == 0 {
		goto bh
	}
	hm = hk
	hn = aH
bi:
	dl = aG
	dm = P
	dn = Q
	do = hm
	dp = hn
	dq = R
bj:
	rB = m.G1
	if rB == 0 {
		goto bk
	}
	ds = dl
	bN = dm
bl:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(d == 17) != 0 {
		goto bm
	}
	du = ds
bn:
	sa = m.G1
	if sa == 0 {
		goto bo
	}
	dv = du
	U = bN
	V = dn
	hz = do
	aJ = dp
	aK = dq
bp:
	sb = m.G1
	if sb == 0 {
		goto bq
	}
	aL = dv
	W = hz
br:
	hB = 1
	se = m.G1
	if se|W == 0 {
		bS = aL<<(uint(hB)%32) | hB
		goto bs
	}
	sf = m.G1
	if base.B2i32(sf == 0)|base.B2i32(d == 18) != 0 {
		goto bt
	}
	hL = aL
bu:
	bS = hL
bs:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(d == 19) != 0 {
		goto bv
	}
	hM = bS
bw:
	sO = m.G1
	if sO == 0 {
		goto bx
	}
	hO = hM
	hP = aJ
by:
	hQ = hO
	dx = U
	dy = V
	dz = W
	dA = hP
	dB = aK
bz:
	sP = m.G1
	if sP == 0 {
		goto bA
	}
	dD = hQ
	bU = dx
bB:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(d == 20) != 0 {
		goto bC
	}
	dF = dD
bD:
	tm = m.G1
	if tm == 0 {
		goto bE
	}
	h2 = dF
	Z = bU
	aa = dy
	h3 = dz
	aM = dA
	aN = dB
bF:
	tn = m.G1
	if tn == 0 {
		goto bG
	}
	aO = h2
	ab = h3
bH:
	h5 = 1
	to = m.G1
	if to|ab == 0 {
		bZ = aO<<(uint(h5)%32) | h5
		goto bI
	}
	tp = m.G1
	if base.B2i32(tp == 0)|base.B2i32(d == 21) != 0 {
		goto bJ
	}
	ig = aO
bK:
	bZ = ig
bI:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(d == 22) != 0 {
		goto bL
	}
	ih = bZ
bM:
	tY = m.G1
	if tY == 0 {
		goto bN
	}
	ij = ih
	ik = aM
bO:
	il = ij
	dH = Z
	dI = aa
	dJ = ab
	dK = ik
	dL = aN
bP:
	tZ = m.G1
	if tZ == 0 {
		goto bQ
	}
	dN = il
	b1 = dH
bR:
	t0 = m.G1
	if base.B2i32(t0 == 0)|base.B2i32(d == 23) != 0 {
		goto bS
	}
	dP = dN
bT:
	uw = m.G1
	if uw == 0 {
		goto bU
	}
	ix = dP
	ae = b1
	af = dI
	iy = dJ
	aP = dK
	aQ = dL
bV:
	ux = m.G1
	if ux == 0 {
		goto bW
	}
	aR = ix
	ag = iy
bX:
	iA = 1
	uy = m.G1
	if uy|ag == 0 {
		b6 = aR<<(uint(iA)%32) | iA
		goto bY
	}
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(d == 24) != 0 {
		goto bZ
	}
	iK = aR
b0:
	b6 = iK
bY:
	u5 = m.G1
	if base.B2i32(u5 == 0)|base.B2i32(d == 25) != 0 {
		goto b1
	}
	iL = b6
b2:
	u8 = m.G1
	if u8 == 0 {
		goto b3
	}
	iN = iL
	iO = aP
b4:
	iP = iN
	dR = ae
	dS = af
	dT = ag
	dU = iO
	dV = aQ
b5:
	u9 = m.G1
	if u9 == 0 {
		goto b6
	}
	dX = iP
	b8 = dR
b7:
	va = m.G1
	if base.B2i32(va == 0)|base.B2i32(d == 26) != 0 {
		goto b8
	}
	dZ = dX
b9:
	vG = m.G1
	if vG == 0 {
		goto ca
	}
	i1 = dZ
	aj = b8
	ak = dS
	i2 = dT
	aS = dU
	aT = dV
cb:
	vH = m.G1
	if vH == 0 {
		goto cc
	}
	aU = i1
	al = i2
cd:
	i4 = 1
	vI = m.G1
	if vI|al == 0 {
		cd = aU<<(uint(i4)%32) | i4
		goto ce
	}
	vJ = m.G1
	if base.B2i32(vJ == 0)|base.B2i32(d == 27) != 0 {
		goto cf
	}
	je = aU
cg:
	cd = je
ce:
	wf = m.G1
	if base.B2i32(wf == 0)|base.B2i32(d == 28) != 0 {
		goto ch
	}
	jf = cd
ci:
	wi = m.G1
	if wi == 0 {
		goto cj
	}
	jh = jf
	ji = aS
ck:
	jj = jh
	d1 = aj
	d2 = ak
	d3 = al
	d4 = ji
	d5 = aT
cl:
	wj = m.G1
	if wj == 0 {
		goto cm
	}
	d7 = jj
	cf = d1
cn:
	wk = m.G1
	if base.B2i32(wk == 0)|base.B2i32(d == 29) != 0 {
		goto co
	}
	d9 = d7
cp:
	wQ = m.G1
	if wQ == 0 {
		goto cq
	}
	jv = d9
	ao = cf
	ap = d2
	aq = d3
	aV = d4
	aW = d5
cr:
	wR = m.G1
	if wR != 0 {
		goto cs
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	aX = jw
	jx = base.B2i32(1073741823 < uint32(jw))
ct:
	wS = m.G1
	if jx|wS == 0 {
		goto cu
	}
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(d == 30) != 0 {
		goto cv
	}
	jI = aX
cw:
	ck = jI
cx:
	xp = m.G1
	if base.B2i32(xp == 0)|base.B2i32(d == 31) != 0 {
		goto cy
	}
	jJ = ck
cz:
	xs = m.G1
	if xs == 0 {
		goto cA
	}
	jL = jJ
	jM = aV
cB:
	jN = jL
	eb = ao
	ec = ap
	ed = aq
	ee = jM
	ef = aW
cC:
	xt = m.G1
	if xt == 0 {
		goto cD
	}
	eh = jN
	cm = eb
cE:
	xu = m.G1
	if base.B2i32(xu == 0)|base.B2i32(d == 32) != 0 {
		goto cF
	}
	ej = eh
cG:
	x0 = m.G1
	if x0 == 0 {
		goto cH
	}
	jZ = ej
	ek = cm
	aY = ec
	cp = ed
	aZ = ee
	cq = ef
cI:
	x1 = m.G1
	if x1 == 0 {
		goto cJ
	}
	cr = jZ
	a0 = ek
cK:
	x2 = m.G1
	if x2|cr == 0 {
		goto cL
	}
	x3 = m.G1
	if base.B2i32(x3 == 0)|base.B2i32(d == 33) != 0 {
		goto cM
	}
	kc = a0
cN:
	em = cr
	cu = kc
cO:
	yz = m.G1
	if base.B2i32(yz == 0)|base.B2i32(d == 34) != 0 {
		goto cP
	}
	kd = em
cQ:
	ke = kd
	kf = cu
	en = aY
	kg = cp
	kh = aZ
	ki = cq
cR:
	yC = m.G1
	if yC == 0 {
		goto cS
	}
	eo = ke
	au = kf
	ep = en
	eq = kg
	er = kh
	es = ki
b:
	yD = m.G1
	if yD == 0 {
		goto cT
	}
	eu = eo
	ev = au
cU:
	yH = m.G1
	if base.B2i32(yH == 0)|base.B2i32(d == 35) != 0 {
		goto cV
	}
	kv = eu
cW:
	zd = m.G1
	if zd == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 28
	kA = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(s)))
	kC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	kE = *(*int32)(unsafe.Add(a, uint32(s)+16))
	kF = *(*int32)(unsafe.Add(a, uint32(s)+20))
	kG = *(*int32)(unsafe.Add(a, uint32(s)+24))
	kH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cx = kB
	a2 = kH
	n = kC
	c = kD
	ex = kE
	ey = kF
	a3 = kG
	goto B
a:
	ze = m.G2
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	*(*int32)(unsafe.Add(a, uint32(zf))) = k
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi + 4
	zj = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(zj)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	zk = m.G2
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zk))) = zm + 28
	m.StepsLeft = b
	return 0
C:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	d = kO
	goto D
E:
	ez = *(*int32)(unsafe.Add(a, _consts[59]))
	a4 = base.B2i32(ez != c)
	o = ez
	goto F
G:
	if a4 != 0 {
		q = cx
		l = a2
		goto L
	}
	cy = int32(*(*int16)(unsafe.Add(a, uint32(a2))))
	eA = 0
	eB = base.B2i32(cy < eA)
	if eB != eA {
		cz = eB
		a5 = cy
		goto H
	}
	eC = 1
	m.StepsLeft = b
	return cy<<(uint(eC)%32) | eC
I:
	eE = 0
	kS = m.G1
	if kS == 2 {
		goto cY
	}
	a6 = a5
	eG = eE
cZ:
	kZ = m.G1
	if kZ == 2 {
		goto c0
	}
	eH = eE
c1:
	k6 = m.G1
	if k6 == 0 {
		goto c2
	}
	a7 = eG
c3:
	k8 = m.G1
	eI = 0
	if base.B2i32(k8 == eI)|base.B2i32(eH == eI) != 0 {
		goto c4
	}
	v = a7
c5:
	lb = m.G1
	if lb == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	lm = m.G1
	if lm == 1 {
		e = cz
		f = a5
		g = n
		h = a4
		i = o
		j = a3
		k = 0
		goto a
	}
	cB = eM
	goto J
cY:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 8
	kW = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(kW)))
	kX = *(*int32)(unsafe.Add(a, uint32(eF)))
	kY = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	a6 = kX
	eG = kY
	goto cZ
c7:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = 0
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = a6
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = a7
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 8
	eM = 0
	goto c
c0:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	eH = k5
	goto c1
c2:
	k7 = *(*int32)(unsafe.Add(a, _consts[61]))
	a7 = k7
	goto c3
c4:
	cA = 1
	m.StepsLeft = b - 1
	k9 = Fn3245(m, a7, cA, cA)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == cA {
		goto c7
	}
	v = k9
	goto c5
c6:
	eJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if eJ&16384 != 0 {
		goto c8
	}
	lc = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = a6
	eK = 1
c9:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = eK
	eM = v
	goto c
c8:
	*(*int32)(unsafe.Add(a, uint32(v))) = eJ&-16744449 | 32768
	eK = a6
	goto c9
K:
	m.StepsLeft = b
	return cB
M:
	a8 = a4
	goto N
O:
	if a8 != 0 {
		cE = a8
		p = a3
		goto W
	}
	eN = int32(*(*int16)(unsafe.Add(a, uint32(l))))
	aw = eN
	w = base.B2i32(eN < 0)
	goto P
R:
	eP = 0
	ls = m.G1
	if ls == 2 {
		goto da
	}
	a9 = aw
	eR = eP
db:
	lz = m.G1
	if lz == 2 {
		goto dc
	}
	eS = eP
dd:
	lG = m.G1
	if lG == 0 {
		goto de
	}
	ba = eR
df:
	lI = m.G1
	eT = 0
	if base.B2i32(lI == eT)|base.B2i32(eS == eT) != 0 {
		goto dg
	}
	x = ba
dh:
	lL = m.G1
	if lL == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eY = 1
	lW = m.G1
	if lW == eY {
		e = q
		f = l
		g = n
		h = aw
		i = o
		j = w
		k = eY
		goto a
	}
	eZ = eX
	goto S
da:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 8
	lw = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(eQ)))
	ly = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	a9 = lx
	eR = ly
	goto db
dj:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = 0
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = a9
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = ba
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 8
	eX = 0
	goto d
dc:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	eS = lF
	goto dd
de:
	lH = *(*int32)(unsafe.Add(a, _consts[61]))
	ba = lH
	goto df
dg:
	cC = 1
	m.StepsLeft = b - 1
	lJ = Fn3245(m, ba, cC, cC)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == cC {
		goto dj
	}
	x = lJ
	goto dh
di:
	eU = *(*int32)(unsafe.Add(a, uint32(x)))
	if eU&16384 != 0 {
		goto dk
	}
	lM = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = a9
	eV = 1
dl:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = eV
	eX = x
	goto d
dk:
	*(*int32)(unsafe.Add(a, uint32(x))) = eU&-16744449 | 32768
	eV = a9
	goto dl
T:
	m.StepsLeft = b - 1
	lY = Fn4768(m, n, o, bb)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		e = q
		f = l
		g = n
		h = bb
		i = o
		j = w
		k = 2
		goto a
	}
	cD = lY
	goto U
V:
	bc = *(*int32)(unsafe.Add(a, _consts[60]))
	if bc == c {
		eo = q
		au = l
		ep = n
		eq = cD
		er = bc
		es = w
		goto b
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l+20)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bd = l5 - (l6 + l7)
	e0 = base.B2i32(1073741823 < uint32(bd))
	if 1073741823 < uint32(bd) {
		be = bd
		cF = bc
		cG = e0
		goto Y
	}
	e1 = 1
	bh = bc
	bi = e0
	bj = bd<<(uint(e1)%32) | e1
	goto ab
X:
	l9 = *(*int32)(unsafe.Add(a, _consts[60]))
	if l9 == c {
		eo = q
		au = l
		ep = n
		eq = cE
		er = o
		es = p
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[62]))
	ma = base.B2i32(e2 == c)
	if e2 == c {
		cI = ma
		cJ = o
		cK = p
		goto ag
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[63]))
	mb = base.B2i32(e3 == c)
	if e3 == c {
		fV = q
		cR = l
		cS = n
		cT = mb
		cU = o
		cV = p
		goto aw
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[64]))
	mc = base.B2i32(e4 == c)
	if e4 == c {
		gq = q
		c1 = l
		c2 = n
		c3 = mc
		c4 = o
		c5 = p
		goto aM
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[65]))
	md = base.B2i32(e5 == c)
	if e5 == c {
		gU = q
		db = l
		dc = n
		dd = md
		de = o
		df = p
		goto a2
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[66]))
	t = base.B2i32(e6 == c)
	if e6 == c {
		dl = q
		dm = l
		dn = n
		do = t
		dp = o
		dq = p
		goto bj
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[67]))
	me = base.B2i32(c == e7)
	if c == e7 {
		hQ = me
		dx = l
		dy = n
		dz = t
		dA = o
		dB = p
		goto bz
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[68]))
	mf = base.B2i32(c == e8)
	if c == e8 {
		il = mf
		dH = l
		dI = n
		dJ = t
		dK = o
		dL = p
		goto bP
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[69]))
	mg = base.B2i32(c == e9)
	if c == e9 {
		iP = mg
		dR = l
		dS = n
		dT = t
		dU = o
		dV = p
		goto b5
	}
	fa = *(*int32)(unsafe.Add(a, _consts[70]))
	mh = base.B2i32(c == fa)
	if c == fa {
		jj = mh
		d1 = l
		d2 = n
		d3 = t
		d4 = o
		d5 = p
		goto cl
	}
	fb = *(*int32)(unsafe.Add(a, _consts[71]))
	fc = base.B2i32(c == fb)
	if c == fb {
		jN = fc
		eb = l
		ec = n
		ed = t
		ee = o
		ef = p
		goto cC
	}
	ke = fc
	kf = l
	en = n
	kg = t
	kh = o
	ki = p
	goto cR
Z:
	fd = 0
	mj = m.G1
	if mj == 2 {
		goto dm
	}
	bf = be
	ff = fd
dn:
	mq = m.G1
	if mq == 2 {
		goto do
	}
	fg = fd
dp:
	mx = m.G1
	if mx == 0 {
		goto dq
	}
	bg = ff
dr:
	mz = m.G1
	fh = 0
	if base.B2i32(mz == fh)|base.B2i32(fg == fh) != 0 {
		goto ds
	}
	y = bg
dt:
	mC = m.G1
	if mC == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	mN = m.G1
	if mN == 1 {
		e = q
		f = l
		g = n
		h = be
		i = cF
		j = cG
		k = 3
		goto a
	}
	fm = fl
	goto aa
dm:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 8
	mn = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(mn)))
	mo = *(*int32)(unsafe.Add(a, uint32(fe)))
	mp = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	bf = mo
	ff = mp
	goto dn
dv:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = 0
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bf
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = bg
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 8
	fl = 0
	goto e
do:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 4
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	fg = mw
	goto dp
dq:
	my = *(*int32)(unsafe.Add(a, _consts[61]))
	bg = my
	goto dr
ds:
	cH = 1
	m.StepsLeft = b - 1
	mA = Fn3245(m, bg, cH, cH)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == cH {
		goto dv
	}
	y = mA
	goto dt
du:
	fi = *(*int32)(unsafe.Add(a, uint32(y)))
	if fi&16384 != 0 {
		goto dw
	}
	mD = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = bf
	fj = 1
dx:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = fj
	fl = y
	goto e
dw:
	*(*int32)(unsafe.Add(a, uint32(y))) = fi&-16744449 | 32768
	fj = bf
	goto dx
ac:
	m.StepsLeft = b - 1
	mP = Fn4768(m, n, bh, bj)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		e = q
		f = l
		g = n
		h = bj
		i = bh
		j = bi
		k = 4
		goto a
	}
	fn = mP
	goto ad
ae:
	bk = *(*int32)(unsafe.Add(a, _consts[62]))
	fo = base.B2i32(bk != c)
	if bk != c {
		ax = q
		r = l
		A = n
		fD = fo
		ay = bk
		fE = bi
		goto am
	}
	fp = fo
	fq = bk
	goto af
ah:
	mT = *(*int32)(unsafe.Add(a, uint32(l+84)))
	mU = *(*int32)(unsafe.Add(a, uint32(l+20)))
	fr = *(*int32)(unsafe.Add(a, uint32(l+16)))
	cL = mT + (mU - fr)
	fs = base.B2i32(1073741823 < uint32(cL))
	if fs != 0 {
		cM = fs
		bl = cL
		cN = fr
		goto ai
	}
	ft = 1
	m.StepsLeft = b
	return cL<<(uint(ft)%32) | ft
aj:
	fu = 0
	mW = m.G1
	if mW == 2 {
		goto dy
	}
	bm = bl
	fw = fu
dz:
	m3 = m.G1
	if m3 == 2 {
		goto dA
	}
	fx = fu
dB:
	na = m.G1
	if na == 0 {
		goto dC
	}
	bn = fw
dD:
	nc = m.G1
	fy = 0
	if base.B2i32(nc == fy)|base.B2i32(fx == fy) != 0 {
		goto dE
	}
	z = bn
dF:
	nf = m.G1
	if nf == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	nq = m.G1
	if nq == 1 {
		e = cM
		f = bl
		g = cN
		h = cI
		i = cJ
		j = cK
		k = 5
		goto a
	}
	cP = fC
	goto ak
dy:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 8
	m0 = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = *(*int32)(unsafe.Add(a, uint32(fv)))
	m2 = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	bm = m1
	fw = m2
	goto dz
dH:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = 0
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	nm = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = bm
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = bn
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 8
	fC = 0
	goto f
dA:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 4
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	fx = m9
	goto dB
dC:
	nb = *(*int32)(unsafe.Add(a, _consts[61]))
	bn = nb
	goto dD
dE:
	cO = 1
	m.StepsLeft = b - 1
	nd = Fn3245(m, bn, cO, cO)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == cO {
		goto dH
	}
	z = nd
	goto dF
dG:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if fz&16384 != 0 {
		goto dI
	}
	ng = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = bm
	fA = 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = fA
	fC = z
	goto f
dI:
	*(*int32)(unsafe.Add(a, uint32(z))) = fz&-16744449 | 32768
	fA = bm
	goto dJ
al:
	m.StepsLeft = b
	return cP
an:
	nt = *(*int32)(unsafe.Add(a, uint32(r+84)))
	nu = *(*int32)(unsafe.Add(a, uint32(r+20)))
	nv = *(*int32)(unsafe.Add(a, uint32(r+16)))
	fF = nt + (nu - nv)
	az = fF
	B = base.B2i32(1073741823 < uint32(fF))
	goto ao
aq:
	fH = 0
	ny = m.G1
	if ny == 2 {
		goto dK
	}
	bo = az
	fJ = fH
dL:
	nF = m.G1
	if nF == 2 {
		goto dM
	}
	fK = fH
dN:
	nM = m.G1
	if nM == 0 {
		goto dO
	}
	bp = fJ
dP:
	nO = m.G1
	fL = 0
	if base.B2i32(nO == fL)|base.B2i32(fK == fL) != 0 {
		goto dQ
	}
	C = bp
dR:
	nR = m.G1
	if nR == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n2 = m.G1
	if n2 == 1 {
		e = ax
		f = r
		g = A
		h = az
		i = ay
		j = B
		k = 6
		goto a
	}
	fQ = fP
	goto ar
dK:
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB - 8
	nC = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(nC)))
	nD = *(*int32)(unsafe.Add(a, uint32(fI)))
	nE = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	bo = nD
	fJ = nE
	goto dL
dT:
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = 0
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 4
	nY = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = bo
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = bp
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 8
	fP = 0
	goto g
dM:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 4
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	fK = nL
	goto dN
dO:
	nN = *(*int32)(unsafe.Add(a, _consts[61]))
	bp = nN
	goto dP
dQ:
	cQ = 1
	m.StepsLeft = b - 1
	nP = Fn3245(m, bp, cQ, cQ)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == cQ {
		goto dT
	}
	C = nP
	goto dR
dS:
	fM = *(*int32)(unsafe.Add(a, uint32(C)))
	if fM&16384 != 0 {
		goto dU
	}
	nS = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = bo
	fN = 1
dV:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = fN
	fP = C
	goto g
dU:
	*(*int32)(unsafe.Add(a, uint32(C))) = fM&-16744449 | 32768
	fN = bo
	goto dV
as:
	m.StepsLeft = b - 1
	n4 = Fn4768(m, A, ay, bq)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		e = ax
		f = r
		g = A
		h = bq
		i = ay
		j = B
		k = 7
		goto a
	}
	fR = n4
	goto at
au:
	br = *(*int32)(unsafe.Add(a, _consts[63]))
	fS = base.B2i32(br != c)
	if br != c {
		aA = ax
		E = r
		F = A
		f7 = fS
		aB = br
		f8 = B
		goto aC
	}
	fT = fS
	fU = br
	goto av
ax:
	cW = *(*int32)(unsafe.Add(a, uint32(cR+24)))
	fW = base.B2i32(1073741823 < uint32(cW))
	if fW != 0 {
		cX = fW
		bs = cW
		goto ay
	}
	fX = 1
	m.StepsLeft = b
	return cW<<(uint(fX)%32) | fX
az:
	fY = 0
	n9 = m.G1
	if n9 == 2 {
		goto dW
	}
	bt = bs
	f0 = fY
dX:
	og = m.G1
	if og == 2 {
		goto dY
	}
	f1 = fY
dZ:
	on = m.G1
	if on == 0 {
		goto d0
	}
	bu = f0
d1:
	op = m.G1
	f2 = 0
	if base.B2i32(op == f2)|base.B2i32(f1 == f2) != 0 {
		goto d2
	}
	D = bu
d3:
	os = m.G1
	if os == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	oD = m.G1
	if oD == 1 {
		e = cX
		f = bs
		g = cS
		h = cT
		i = cU
		j = cV
		k = 8
		goto a
	}
	cZ = f6
	goto aA
dW:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 8
	od = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(od)))
	oe = *(*int32)(unsafe.Add(a, uint32(fZ)))
	of = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	bt = oe
	f0 = of
	goto dX
d5:
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = 0
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 4
	oz = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = bt
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = bu
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 8
	f6 = 0
	goto h
dY:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 4
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	f1 = om
	goto dZ
d0:
	oo = *(*int32)(unsafe.Add(a, _consts[61]))
	bu = oo
	goto d1
d2:
	cY = 1
	m.StepsLeft = b - 1
	oq = Fn3245(m, bu, cY, cY)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == cY {
		goto d5
	}
	D = oq
	goto d3
d4:
	f3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if f3&16384 != 0 {
		goto d6
	}
	ot = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = bt
	f4 = 1
d7:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = f4
	f6 = D
	goto h
d6:
	*(*int32)(unsafe.Add(a, uint32(D))) = f3&-16744449 | 32768
	f4 = bt
	goto d7
aB:
	m.StepsLeft = b
	return cZ
aD:
	f9 = *(*int32)(unsafe.Add(a, uint32(E+24)))
	aC = f9
	G = base.B2i32(1073741823 < uint32(f9))
	goto aE
aG:
	gb = 0
	oI = m.G1
	if oI == 2 {
		goto d8
	}
	bv = aC
	gd = gb
d9:
	oP = m.G1
	if oP == 2 {
		goto ea
	}
	ge = gb
eb:
	oW = m.G1
	if oW == 0 {
		goto ec
	}
	bw = gd
ed:
	oY = m.G1
	gf = 0
	if base.B2i32(oY == gf)|base.B2i32(ge == gf) != 0 {
		goto ee
	}
	H = bw
ef:
	o1 = m.G1
	if o1 == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	pc = m.G1
	if pc == 1 {
		e = aA
		f = E
		g = F
		h = aC
		i = aB
		j = G
		k = 9
		goto a
	}
	gk = gj
	goto aH
d8:
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL - 8
	oM = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(oM)))
	oN = *(*int32)(unsafe.Add(a, uint32(gc)))
	oO = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	bv = oN
	gd = oO
	goto d9
eh:
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = 0
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 4
	o8 = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bv
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = bw
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 8
	gj = 0
	goto i
ea:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 4
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	ge = oV
	goto eb
ec:
	oX = *(*int32)(unsafe.Add(a, _consts[61]))
	bw = oX
	goto ed
ee:
	c0 = 1
	m.StepsLeft = b - 1
	oZ = Fn3245(m, bw, c0, c0)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == c0 {
		goto eh
	}
	H = oZ
	goto ef
eg:
	gg = *(*int32)(unsafe.Add(a, uint32(H)))
	if gg&16384 != 0 {
		goto ei
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = bv
	gh = 1
ej:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = gh
	gj = H
	goto i
ei:
	*(*int32)(unsafe.Add(a, uint32(H))) = gg&-16744449 | 32768
	gh = bv
	goto ej
aI:
	m.StepsLeft = b - 1
	pe = Fn4768(m, F, aB, bx)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		e = aA
		f = E
		g = F
		h = bx
		i = aB
		j = G
		k = 10
		goto a
	}
	gl = pe
	goto aJ
aK:
	by = *(*int32)(unsafe.Add(a, _consts[64]))
	gm = base.B2i32(by != c)
	if by != c {
		aD = aA
		J = E
		K = F
		gC = gm
		aE = by
		gD = G
		goto aS
	}
	gn = gm
	gp = by
	goto aL
aN:
	c6 = *(*int32)(unsafe.Add(a, uint32(c1+80)))
	gr = base.B2i32(1073741823 < uint32(c6))
	if gr != 0 {
		c7 = gr
		bz = c6
		goto aO
	}
	gs = 1
	m.StepsLeft = b
	return c6<<(uint(gs)%32) | gs
aP:
	gt = 0
	pj = m.G1
	if pj == 2 {
		goto ek
	}
	bA = bz
	gv = gt
el:
	pq = m.G1
	if pq == 2 {
		goto em
	}
	gw = gt
en:
	px = m.G1
	if px == 0 {
		goto eo
	}
	bB = gv
ep:
	pz = m.G1
	gx = 0
	if base.B2i32(pz == gx)|base.B2i32(gw == gx) != 0 {
		goto eq
	}
	I = bB
er:
	pC = m.G1
	if pC == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	pN = m.G1
	if pN == 1 {
		e = c7
		f = bz
		g = c2
		h = c3
		i = c4
		j = c5
		k = 11
		goto a
	}
	c9 = gB
	goto aQ
ek:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 8
	pn = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(pn)))
	po = *(*int32)(unsafe.Add(a, uint32(gu)))
	pp = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	bA = po
	gv = pp
	goto el
et:
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = 0
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI + 4
	pJ = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bA
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = bB
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + 8
	gB = 0
	goto j
em:
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt - 4
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	gw = pw
	goto en
eo:
	py = *(*int32)(unsafe.Add(a, _consts[61]))
	bB = py
	goto ep
eq:
	c8 = 1
	m.StepsLeft = b - 1
	pA = Fn3245(m, bB, c8, c8)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == c8 {
		goto et
	}
	I = pA
	goto er
es:
	gy = *(*int32)(unsafe.Add(a, uint32(I)))
	if gy&16384 != 0 {
		goto eu
	}
	pD = *(*int32)(unsafe.Add(a, uint32(I+16)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = bA
	gz = 1
ev:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = gz
	gB = I
	goto j
eu:
	*(*int32)(unsafe.Add(a, uint32(I))) = gy&-16744449 | 32768
	gz = bA
	goto ev
aR:
	m.StepsLeft = b
	return c9
aT:
	gE = *(*int32)(unsafe.Add(a, uint32(J+80)))
	aF = gE
	L = base.B2i32(1073741823 < uint32(gE))
	goto aU
aW:
	gG = 0
	pS = m.G1
	if pS == 2 {
		goto ew
	}
	bC = aF
	gI = gG
ex:
	pZ = m.G1
	if pZ == 2 {
		goto ey
	}
	gJ = gG
ez:
	p6 = m.G1
	if p6 == 0 {
		goto eA
	}
	bD = gI
eB:
	p8 = m.G1
	gK = 0
	if base.B2i32(p8 == gK)|base.B2i32(gJ == gK) != 0 {
		goto eC
	}
	N = bD
eD:
	qb = m.G1
	if qb == 0 {
		goto eE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	qm = m.G1
	if qm == 1 {
		e = aD
		f = J
		g = K
		h = aF
		i = aE
		j = L
		k = 12
		goto a
	}
	gP = gO
	goto aX
ew:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 8
	pW = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(pW)))
	pX = *(*int32)(unsafe.Add(a, uint32(gH)))
	pY = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	bC = pX
	gI = pY
	goto ex
eF:
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = 0
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 4
	qi = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = bC
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = bD
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql + 8
	gO = 0
	goto k
ey:
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 - 4
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	gJ = p5
	goto ez
eA:
	p7 = *(*int32)(unsafe.Add(a, _consts[61]))
	bD = p7
	goto eB
eC:
	da = 1
	m.StepsLeft = b - 1
	p9 = Fn3245(m, bD, da, da)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == da {
		goto eF
	}
	N = p9
	goto eD
eE:
	gL = *(*int32)(unsafe.Add(a, uint32(N)))
	if gL&16384 != 0 {
		goto eG
	}
	qc = *(*int32)(unsafe.Add(a, uint32(N+16)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = bC
	gM = 1
eH:
	*(*int32)(unsafe.Add(a, uint32(N+12))) = gM
	gO = N
	goto k
eG:
	*(*int32)(unsafe.Add(a, uint32(N))) = gL&-16744449 | 32768
	gM = bC
	goto eH
aY:
	m.StepsLeft = b - 1
	qo = Fn4768(m, K, aE, bE)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		e = aD
		f = J
		g = K
		h = bE
		i = aE
		j = L
		k = 13
		goto a
	}
	gQ = qo
	goto aZ
a0:
	bF = *(*int32)(unsafe.Add(a, _consts[65]))
	gR = base.B2i32(bF != c)
	if bF != c {
		aG = aD
		P = J
		Q = K
		g6 = gR
		aH = bF
		R = L
		goto a8
	}
	gS = gR
	gT = bF
	goto a1
a3:
	dg = *(*int32)(unsafe.Add(a, uint32(db+84)))
	gV = base.B2i32(1073741823 < uint32(dg))
	if gV != 0 {
		dh = gV
		bG = dg
		goto a4
	}
	gW = 1
	m.StepsLeft = b
	return dg<<(uint(gW)%32) | gW
a5:
	gX = 0
	qt = m.G1
	if qt == 2 {
		goto eI
	}
	bH = bG
	gZ = gX
eJ:
	qA = m.G1
	if qA == 2 {
		goto eK
	}
	g0 = gX
eL:
	qH = m.G1
	if qH == 0 {
		goto eM
	}
	bI = gZ
eN:
	qJ = m.G1
	g1 = 0
	if base.B2i32(qJ == g1)|base.B2i32(g0 == g1) != 0 {
		goto eO
	}
	O = bI
eP:
	qM = m.G1
	if qM == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	qX = m.G1
	if qX == 1 {
		e = dh
		f = bG
		g = dc
		h = dd
		i = de
		j = df
		k = 14
		goto a
	}
	dj = g5
	goto a6
eI:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 8
	qx = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(qx)))
	qy = *(*int32)(unsafe.Add(a, uint32(gY)))
	qz = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	bH = qy
	gZ = qz
	goto eJ
eR:
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = 0
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 4
	qT = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = bH
	*(*int32)(unsafe.Add(a, uint32(g4)+4)) = bI
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW + 8
	g5 = 0
	goto l
eK:
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD - 4
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	g0 = qG
	goto eL
eM:
	qI = *(*int32)(unsafe.Add(a, _consts[61]))
	bI = qI
	goto eN
eO:
	di = 1
	m.StepsLeft = b - 1
	qK = Fn3245(m, bI, di, di)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == di {
		goto eR
	}
	O = qK
	goto eP
eQ:
	g2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if g2&16384 != 0 {
		goto eS
	}
	qN = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = bH
	g3 = 1
eT:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = g3
	g5 = O
	goto l
eS:
	*(*int32)(unsafe.Add(a, uint32(O))) = g2&-16744449 | 32768
	g3 = bH
	goto eT
a7:
	m.StepsLeft = b
	return dj
a9:
	aI = g6
	g8 = R
	goto ba
bb:
	g9 = 1
	bL = aI<<(uint(g9)%32) | g9
	goto be
bc:
	ha = 0
	q2 = m.G1
	if q2 == 2 {
		goto eU
	}
	bJ = aI
	hc = ha
eV:
	q9 = m.G1
	if q9 == 2 {
		goto eW
	}
	hd = ha
eX:
	rg = m.G1
	if rg == 0 {
		goto eY
	}
	bK = hc
eZ:
	ri = m.G1
	he = 0
	if base.B2i32(ri == he)|base.B2i32(hd == he) != 0 {
		goto e0
	}
	S = bK
e1:
	rl = m.G1
	if rl == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	rw = m.G1
	if rw == 1 {
		e = aG
		f = P
		g = Q
		h = aI
		i = aH
		j = R
		k = 15
		goto a
	}
	hj = hi
	goto bd
eU:
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 - 8
	q6 = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(q6)))
	q7 = *(*int32)(unsafe.Add(a, uint32(hb)))
	q8 = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	bJ = q7
	hc = q8
	goto eV
e3:
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = 0
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr + 4
	rs = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = bJ
	*(*int32)(unsafe.Add(a, uint32(hh)+4)) = bK
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 8
	hi = 0
	goto m
eW:
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc - 4
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	hd = rf
	goto eX
eY:
	rh = *(*int32)(unsafe.Add(a, _consts[61]))
	bK = rh
	goto eZ
e0:
	dk = 1
	m.StepsLeft = b - 1
	rj = Fn3245(m, bK, dk, dk)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == dk {
		goto e3
	}
	S = rj
	goto e1
e2:
	hf = *(*int32)(unsafe.Add(a, uint32(S)))
	if hf&16384 != 0 {
		goto e4
	}
	rm = *(*int32)(unsafe.Add(a, uint32(S+16)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = bJ
	hg = 1
e5:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = hg
	hi = S
	goto m
e4:
	*(*int32)(unsafe.Add(a, uint32(S))) = hf&-16744449 | 32768
	hg = bJ
	goto e5
bf:
	m.StepsLeft = b - 1
	ry = Fn4768(m, Q, aH, bL)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		e = aG
		f = P
		g = Q
		h = bL
		i = aH
		j = R
		k = 16
		goto a
	}
	hk = ry
	goto bg
bh:
	bM = *(*int32)(unsafe.Add(a, _consts[66]))
	hl = base.B2i32(bM != c)
	if bM != c {
		dv = aG
		U = P
		V = Q
		hz = hl
		aJ = bM
		aK = R
		goto bp
	}
	hm = hl
	hn = bM
	goto bi
bk:
	rC = *(*int32)(unsafe.Add(a, uint32(dl+548)))
	rD = int32(*(*int16)(unsafe.Add(a, uint32(dm))))
	dr = base.I32_div_u_s(rC, rD)
	ho = base.B2i32(1073741823 < uint32(dr))
	if ho != 0 {
		ds = ho
		bN = dr
		goto bl
	}
	hp = 1
	m.StepsLeft = b
	return dr<<(uint(hp)%32) | hp
bm:
	hq = 0
	rF = m.G1
	if rF == 2 {
		goto e6
	}
	bO = bN
	hs = hq
e7:
	rM = m.G1
	if rM == 2 {
		goto e8
	}
	ht = hq
e9:
	rT = m.G1
	if rT == 0 {
		goto fa
	}
	bP = hs
fb:
	rV = m.G1
	hu = 0
	if base.B2i32(rV == hu)|base.B2i32(ht == hu) != 0 {
		goto fc
	}
	T = bP
fd:
	rY = m.G1
	if rY == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r9 = m.G1
	if r9 == 1 {
		e = ds
		f = bN
		g = dn
		h = do
		i = dp
		j = dq
		k = 17
		goto a
	}
	du = hy
	goto bn
e6:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 8
	rJ = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rK = *(*int32)(unsafe.Add(a, uint32(hr)))
	rL = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	bO = rK
	hs = rL
	goto e7
ff:
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = 0
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + 4
	r5 = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = bO
	*(*int32)(unsafe.Add(a, uint32(hx)+4)) = bP
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + 8
	hy = 0
	goto n
e8:
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP - 4
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	ht = rS
	goto e9
fa:
	rU = *(*int32)(unsafe.Add(a, _consts[61]))
	bP = rU
	goto fb
fc:
	dt = 1
	m.StepsLeft = b - 1
	rW = Fn3245(m, bP, dt, dt)
	a = m.M
	b = m.StepsLeft
	rX = m.G1
	if rX == dt {
		goto ff
	}
	T = rW
	goto fd
fe:
	hv = *(*int32)(unsafe.Add(a, uint32(T)))
	if hv&16384 != 0 {
		goto fg
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = bO
	hw = 1
fh:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = hw
	hy = T
	goto n
fg:
	*(*int32)(unsafe.Add(a, uint32(T))) = hv&-16744449 | 32768
	hw = bO
	goto fh
bo:
	m.StepsLeft = b
	return du
bq:
	sc = *(*int32)(unsafe.Add(a, uint32(dv+548)))
	sd = int32(*(*int16)(unsafe.Add(a, uint32(U))))
	hA = base.I32_div_u_s(sc, sd)
	aL = hA
	W = base.B2i32(1073741823 < uint32(hA))
	goto br
bt:
	hC = 0
	sg = m.G1
	if sg == 2 {
		goto fi
	}
	bQ = aL
	hE = hC
fj:
	sn = m.G1
	if sn == 2 {
		goto fk
	}
	hF = hC
fl:
	su = m.G1
	if su == 0 {
		goto fm
	}
	bR = hE
fn:
	sw = m.G1
	hG = 0
	if base.B2i32(sw == hG)|base.B2i32(hF == hG) != 0 {
		goto fo
	}
	X = bR
fp:
	sz = m.G1
	if sz == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	sK = m.G1
	if sK == 1 {
		e = aL
		f = U
		g = V
		h = W
		i = aJ
		j = aK
		k = 18
		goto a
	}
	hL = hK
	goto bu
fi:
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj - 8
	sk = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(sk)))
	sl = *(*int32)(unsafe.Add(a, uint32(hD)))
	sm = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	bQ = sl
	hE = sm
	goto fj
fr:
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = 0
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF + 4
	sG = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = bQ
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = bR
	sH = m.G2
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = sJ + 8
	hK = 0
	goto o
fk:
	so = m.G2
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(so))) = sq - 4
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	hF = st
	goto fl
fm:
	sv = *(*int32)(unsafe.Add(a, _consts[61]))
	bR = sv
	goto fn
fo:
	dw = 1
	m.StepsLeft = b - 1
	sx = Fn3245(m, bR, dw, dw)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == dw {
		goto fr
	}
	X = sx
	goto fp
fq:
	hH = *(*int32)(unsafe.Add(a, uint32(X)))
	if hH&16384 != 0 {
		goto fs
	}
	sA = *(*int32)(unsafe.Add(a, uint32(X+16)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = bQ
	hI = 1
ft:
	*(*int32)(unsafe.Add(a, uint32(X+12))) = hI
	hK = X
	goto o
fs:
	*(*int32)(unsafe.Add(a, uint32(X))) = hH&-16744449 | 32768
	hI = bQ
	goto ft
bv:
	m.StepsLeft = b - 1
	sM = Fn4768(m, V, aJ, bS)
	a = m.M
	b = m.StepsLeft
	sN = m.G1
	if sN == 1 {
		e = bS
		f = U
		g = V
		h = W
		i = aJ
		j = aK
		k = 19
		goto a
	}
	hM = sM
	goto bw
bx:
	bT = *(*int32)(unsafe.Add(a, _consts[67]))
	hN = base.B2i32(bT != c)
	if bT != c {
		h2 = hN
		Z = U
		aa = V
		h3 = W
		aM = bT
		aN = aK
		goto bF
	}
	hO = hN
	hP = bT
	goto by
bA:
	dC = *(*int32)(unsafe.Add(a, uint32(dx+4)))
	hR = base.B2i32(1073741823 < uint32(dC))
	if hR != 0 {
		dD = hR
		bU = dC
		goto bB
	}
	hS = 1
	m.StepsLeft = b
	return dC<<(uint(hS)%32) | hS
bC:
	hT = 0
	sR = m.G1
	if sR == 2 {
		goto fu
	}
	bV = bU
	hV = hT
fv:
	sY = m.G1
	if sY == 2 {
		goto fw
	}
	hW = hT
fx:
	s5 = m.G1
	if s5 == 0 {
		goto fy
	}
	bW = hV
fz:
	s7 = m.G1
	hX = 0
	if base.B2i32(s7 == hX)|base.B2i32(hW == hX) != 0 {
		goto fA
	}
	Y = bW
fB:
	ta = m.G1
	if ta == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	tl = m.G1
	if tl == 1 {
		e = dD
		f = bU
		g = dy
		h = dz
		i = dA
		j = dB
		k = 20
		goto a
	}
	dF = h1
	goto bD
fu:
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU - 8
	sV = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(sV)))
	sW = *(*int32)(unsafe.Add(a, uint32(hU)))
	sX = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	bV = sW
	hV = sX
	goto fv
fD:
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(td))) = 0
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg + 4
	th = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = bV
	*(*int32)(unsafe.Add(a, uint32(h0)+4)) = bW
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk + 8
	h1 = 0
	goto p
fw:
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 - 4
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	hW = s4
	goto fx
fy:
	s6 = *(*int32)(unsafe.Add(a, _consts[61]))
	bW = s6
	goto fz
fA:
	dE = 1
	m.StepsLeft = b - 1
	s8 = Fn3245(m, bW, dE, dE)
	a = m.M
	b = m.StepsLeft
	s9 = m.G1
	if s9 == dE {
		goto fD
	}
	Y = s8
	goto fB
fC:
	hY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if hY&16384 != 0 {
		goto fE
	}
	tb = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = bV
	hZ = 1
fF:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = hZ
	h1 = Y
	goto p
fE:
	*(*int32)(unsafe.Add(a, uint32(Y))) = hY&-16744449 | 32768
	hZ = bV
	goto fF
bE:
	m.StepsLeft = b
	return dF
bG:
	h4 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aO = h4
	ab = base.B2i32(1073741823 < uint32(h4))
	goto bH
bJ:
	h6 = 0
	tq = m.G1
	if tq == 2 {
		goto fG
	}
	bX = aO
	h8 = h6
fH:
	tx = m.G1
	if tx == 2 {
		goto fI
	}
	h9 = h6
fJ:
	tE = m.G1
	if tE == 0 {
		goto fK
	}
	bY = h8
fL:
	tG = m.G1
	ia = 0
	if base.B2i32(tG == ia)|base.B2i32(h9 == ia) != 0 {
		goto fM
	}
	ac = bY
fN:
	tJ = m.G1
	if tJ == 0 {
		goto fO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	tU = m.G1
	if tU == 1 {
		e = aO
		f = Z
		g = aa
		h = ab
		i = aM
		j = aN
		k = 21
		goto a
	}
	ig = ie
	goto bK
fG:
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt - 8
	tu = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(tu)))
	tv = *(*int32)(unsafe.Add(a, uint32(h7)))
	tw = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	bX = tv
	h8 = tw
	goto fH
fP:
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = 0
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP + 4
	tQ = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(id))) = bX
	*(*int32)(unsafe.Add(a, uint32(id)+4)) = bY
	tR = m.G2
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tR))) = tT + 8
	ie = 0
	goto q
fI:
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA - 4
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	h9 = tD
	goto fJ
fK:
	tF = *(*int32)(unsafe.Add(a, _consts[61]))
	bY = tF
	goto fL
fM:
	dG = 1
	m.StepsLeft = b - 1
	tH = Fn3245(m, bY, dG, dG)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == dG {
		goto fP
	}
	ac = tH
	goto fN
fO:
	ib = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ib&16384 != 0 {
		goto fQ
	}
	tK = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = bX
	ic = 1
fR:
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = ic
	ie = ac
	goto q
fQ:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ib&-16744449 | 32768
	ic = bX
	goto fR
bL:
	m.StepsLeft = b - 1
	tW = Fn4768(m, aa, aM, bZ)
	a = m.M
	b = m.StepsLeft
	tX = m.G1
	if tX == 1 {
		e = bZ
		f = Z
		g = aa
		h = ab
		i = aM
		j = aN
		k = 22
		goto a
	}
	ih = tW
	goto bM
bN:
	b0 = *(*int32)(unsafe.Add(a, _consts[68]))
	ii = base.B2i32(b0 != c)
	if b0 != c {
		ix = ii
		ae = Z
		af = aa
		iy = ab
		aP = b0
		aQ = aN
		goto bV
	}
	ij = ii
	ik = b0
	goto bO
bQ:
	dM = *(*int32)(unsafe.Add(a, uint32(dH+8)))
	im = base.B2i32(1073741823 < uint32(dM))
	if im != 0 {
		dN = im
		b1 = dM
		goto bR
	}
	in = 1
	m.StepsLeft = b
	return dM<<(uint(in)%32) | in
bS:
	io = 0
	t1 = m.G1
	if t1 == 2 {
		goto fS
	}
	b2 = b1
	iq = io
fT:
	t8 = m.G1
	if t8 == 2 {
		goto fU
	}
	ir = io
fV:
	uf = m.G1
	if uf == 0 {
		goto fW
	}
	b3 = iq
fX:
	uh = m.G1
	is = 0
	if base.B2i32(uh == is)|base.B2i32(ir == is) != 0 {
		goto fY
	}
	ad = b3
fZ:
	uk = m.G1
	if uk == 0 {
		goto f0
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	uv = m.G1
	if uv == 1 {
		e = dN
		f = b1
		g = dI
		h = dJ
		i = dK
		j = dL
		k = 23
		goto a
	}
	dP = iw
	goto bT
fS:
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 - 8
	t5 = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(t5)))
	t6 = *(*int32)(unsafe.Add(a, uint32(ip)))
	t7 = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	b2 = t6
	iq = t7
	goto fT
f1:
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(un))) = 0
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq + 4
	ur = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = b2
	*(*int32)(unsafe.Add(a, uint32(iv)+4)) = b3
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu + 8
	iw = 0
	goto r
fU:
	t9 = m.G2
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ub - 4
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	ir = ue
	goto fV
fW:
	ug = *(*int32)(unsafe.Add(a, _consts[61]))
	b3 = ug
	goto fX
fY:
	dO = 1
	m.StepsLeft = b - 1
	ui = Fn3245(m, b3, dO, dO)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == dO {
		goto f1
	}
	ad = ui
	goto fZ
f0:
	it = *(*int32)(unsafe.Add(a, uint32(ad)))
	if it&16384 != 0 {
		goto f2
	}
	ul = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = b2
	iu = 1
f3:
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = iu
	iw = ad
	goto r
f2:
	*(*int32)(unsafe.Add(a, uint32(ad))) = it&-16744449 | 32768
	iu = b2
	goto f3
bU:
	m.StepsLeft = b
	return dP
bW:
	iz = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	aR = iz
	ag = base.B2i32(1073741823 < uint32(iz))
	goto bX
bZ:
	iB = 0
	uA = m.G1
	if uA == 2 {
		goto f4
	}
	b4 = aR
	iD = iB
f5:
	uH = m.G1
	if uH == 2 {
		goto f6
	}
	iE = iB
f7:
	uO = m.G1
	if uO == 0 {
		goto f8
	}
	b5 = iD
f9:
	uQ = m.G1
	iF = 0
	if base.B2i32(uQ == iF)|base.B2i32(iE == iF) != 0 {
		goto ga
	}
	ah = b5
gb:
	uT = m.G1
	if uT == 0 {
		goto gc
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	u4 = m.G1
	if u4 == 1 {
		e = aR
		f = ae
		g = af
		h = ag
		i = aP
		j = aQ
		k = 24
		goto a
	}
	iK = iJ
	goto b0
f4:
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD - 8
	uE = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(uE)))
	uF = *(*int32)(unsafe.Add(a, uint32(iC)))
	uG = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	b4 = uF
	iD = uG
	goto f5
gd:
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = 0
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ + 4
	u0 = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = b4
	*(*int32)(unsafe.Add(a, uint32(iI)+4)) = b5
	u1 = m.G2
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = u3 + 8
	iJ = 0
	goto s
f6:
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK - 4
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	iE = uN
	goto f7
f8:
	uP = *(*int32)(unsafe.Add(a, _consts[61]))
	b5 = uP
	goto f9
ga:
	dQ = 1
	m.StepsLeft = b - 1
	uR = Fn3245(m, b5, dQ, dQ)
	a = m.M
	b = m.StepsLeft
	uS = m.G1
	if uS == dQ {
		goto gd
	}
	ah = uR
	goto gb
gc:
	iG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if iG&16384 != 0 {
		goto ge
	}
	uU = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = b4
	iH = 1
gf:
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = iH
	iJ = ah
	goto s
ge:
	*(*int32)(unsafe.Add(a, uint32(ah))) = iG&-16744449 | 32768
	iH = b4
	goto gf
b1:
	m.StepsLeft = b - 1
	u6 = Fn4768(m, af, aP, b6)
	a = m.M
	b = m.StepsLeft
	u7 = m.G1
	if u7 == 1 {
		e = b6
		f = ae
		g = af
		h = ag
		i = aP
		j = aQ
		k = 25
		goto a
	}
	iL = u6
	goto b2
b3:
	b7 = *(*int32)(unsafe.Add(a, _consts[69]))
	iM = base.B2i32(b7 != c)
	if b7 != c {
		i1 = iM
		aj = ae
		ak = af
		i2 = ag
		aS = b7
		aT = aQ
		goto cb
	}
	iN = iM
	iO = b7
	goto b4
b6:
	dW = *(*int32)(unsafe.Add(a, uint32(dR+12)))
	iQ = base.B2i32(1073741823 < uint32(dW))
	if iQ != 0 {
		dX = iQ
		b8 = dW
		goto b7
	}
	iR = 1
	m.StepsLeft = b
	return dW<<(uint(iR)%32) | iR
b8:
	iS = 0
	vb = m.G1
	if vb == 2 {
		goto gg
	}
	b9 = b8
	iU = iS
gh:
	vi = m.G1
	if vi == 2 {
		goto gi
	}
	iV = iS
gj:
	vp = m.G1
	if vp == 0 {
		goto gk
	}
	ca = iU
gl:
	vr = m.G1
	iW = 0
	if base.B2i32(vr == iW)|base.B2i32(iV == iW) != 0 {
		goto gm
	}
	ai = ca
gn:
	vu = m.G1
	if vu == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	vF = m.G1
	if vF == 1 {
		e = dX
		f = b8
		g = dS
		h = dT
		i = dU
		j = dV
		k = 26
		goto a
	}
	dZ = i0
	goto b9
gg:
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve - 8
	vf = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(vf)))
	vg = *(*int32)(unsafe.Add(a, uint32(iT)))
	vh = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	b9 = vg
	iU = vh
	goto gh
gq:
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = 0
	vy = m.G2
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = vA + 4
	vB = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = b9
	*(*int32)(unsafe.Add(a, uint32(iZ)+4)) = ca
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE + 8
	i0 = 0
	goto t
gi:
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl - 4
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	iV = vo
	goto gj
gk:
	vq = *(*int32)(unsafe.Add(a, _consts[61]))
	ca = vq
	goto gl
gm:
	dY = 1
	m.StepsLeft = b - 1
	vs = Fn3245(m, ca, dY, dY)
	a = m.M
	b = m.StepsLeft
	vt = m.G1
	if vt == dY {
		goto gq
	}
	ai = vs
	goto gn
gp:
	iX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if iX&16384 != 0 {
		goto gr
	}
	vv = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = b9
	iY = 1
gs:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = iY
	i0 = ai
	goto t
gr:
	*(*int32)(unsafe.Add(a, uint32(ai))) = iX&-16744449 | 32768
	iY = b9
	goto gs
ca:
	m.StepsLeft = b
	return dZ
cc:
	i3 = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	aU = i3
	al = base.B2i32(1073741823 < uint32(i3))
	goto cd
cf:
	i5 = 0
	vK = m.G1
	if vK == 2 {
		goto gt
	}
	cb = aU
	i7 = i5
gu:
	vR = m.G1
	if vR == 2 {
		goto gv
	}
	i8 = i5
gw:
	vY = m.G1
	if vY == 0 {
		goto gx
	}
	cc = i7
gy:
	v0 = m.G1
	i9 = 0
	if base.B2i32(v0 == i9)|base.B2i32(i8 == i9) != 0 {
		goto gz
	}
	am = cc
gA:
	v3 = m.G1
	if v3 == 0 {
		goto gB
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	we = m.G1
	if we == 1 {
		e = aU
		f = aj
		g = ak
		h = al
		i = aS
		j = aT
		k = 27
		goto a
	}
	je = jd
	goto cg
gt:
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN - 8
	vO = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(vO)))
	vP = *(*int32)(unsafe.Add(a, uint32(i6)))
	vQ = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	cb = vP
	i7 = vQ
	goto gu
gC:
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = 0
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 4
	wa = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = cb
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = cc
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 8
	jd = 0
	goto u
gv:
	vS = m.G2
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vS))) = vU - 4
	vV = m.G2
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	i8 = vX
	goto gw
gx:
	vZ = *(*int32)(unsafe.Add(a, _consts[61]))
	cc = vZ
	goto gy
gz:
	d0 = 1
	m.StepsLeft = b - 1
	v1 = Fn3245(m, cc, d0, d0)
	a = m.M
	b = m.StepsLeft
	v2 = m.G1
	if v2 == d0 {
		goto gC
	}
	am = v1
	goto gA
gB:
	ja = *(*int32)(unsafe.Add(a, uint32(am)))
	if ja&16384 != 0 {
		goto gD
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(am+16)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = cb
	jb = 1
gE:
	*(*int32)(unsafe.Add(a, uint32(am+12))) = jb
	jd = am
	goto u
gD:
	*(*int32)(unsafe.Add(a, uint32(am))) = ja&-16744449 | 32768
	jb = cb
	goto gE
ch:
	m.StepsLeft = b - 1
	wg = Fn4768(m, ak, aS, cd)
	a = m.M
	b = m.StepsLeft
	wh = m.G1
	if wh == 1 {
		e = cd
		f = aj
		g = ak
		h = al
		i = aS
		j = aT
		k = 28
		goto a
	}
	jf = wg
	goto ci
cj:
	ce = *(*int32)(unsafe.Add(a, _consts[70]))
	jg = base.B2i32(ce != c)
	if ce != c {
		jv = jg
		ao = aj
		ap = ak
		aq = al
		aV = ce
		aW = aT
		goto cr
	}
	jh = jg
	ji = ce
	goto ck
cm:
	d6 = *(*int32)(unsafe.Add(a, uint32(d1+16)))
	jk = base.B2i32(1073741823 < uint32(d6))
	if jk != 0 {
		d7 = jk
		cf = d6
		goto cn
	}
	jl = 1
	m.StepsLeft = b
	return d6<<(uint(jl)%32) | jl
co:
	jm = 0
	wl = m.G1
	if wl == 2 {
		goto gF
	}
	cg = cf
	jo = jm
gG:
	ws = m.G1
	if ws == 2 {
		goto gH
	}
	jp = jm
gI:
	wz = m.G1
	if wz == 0 {
		goto gJ
	}
	ch = jo
gK:
	wB = m.G1
	jq = 0
	if base.B2i32(wB == jq)|base.B2i32(jp == jq) != 0 {
		goto gL
	}
	an = ch
gM:
	wE = m.G1
	if wE == 0 {
		goto gN
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	wP = m.G1
	if wP == 1 {
		e = d7
		f = cf
		g = d2
		h = d3
		i = d4
		j = d5
		k = 29
		goto a
	}
	d9 = ju
	goto cp
gF:
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo - 8
	wp = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(wp)))
	wq = *(*int32)(unsafe.Add(a, uint32(jn)))
	wr = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	cg = wq
	jo = wr
	goto gG
gO:
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = 0
	wI = m.G2
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK + 4
	wL = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = cg
	*(*int32)(unsafe.Add(a, uint32(jt)+4)) = ch
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO + 8
	ju = 0
	goto v
gH:
	wt = m.G2
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = wv - 4
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	jp = wy
	goto gI
gJ:
	wA = *(*int32)(unsafe.Add(a, _consts[61]))
	ch = wA
	goto gK
gL:
	d8 = 1
	m.StepsLeft = b - 1
	wC = Fn3245(m, ch, d8, d8)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == d8 {
		goto gO
	}
	an = wC
	goto gM
gN:
	jr = *(*int32)(unsafe.Add(a, uint32(an)))
	if jr&16384 != 0 {
		goto gP
	}
	wF = *(*int32)(unsafe.Add(a, uint32(an+16)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = cg
	js = 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(an+12))) = js
	ju = an
	goto v
gP:
	*(*int32)(unsafe.Add(a, uint32(an))) = jr&-16744449 | 32768
	js = cg
	goto gQ
cq:
	m.StepsLeft = b
	return d9
cs:
	aX = jv
	jx = aq
	goto ct
cu:
	jy = 1
	ck = aX<<(uint(jy)%32) | jy
	goto cx
cv:
	jz = 0
	wU = m.G1
	if wU == 2 {
		goto gR
	}
	ci = aX
	jB = jz
gS:
	w1 = m.G1
	if w1 == 2 {
		goto gT
	}
	jC = jz
gU:
	w8 = m.G1
	if w8 == 0 {
		goto gV
	}
	cj = jB
gW:
	xa = m.G1
	jD = 0
	if base.B2i32(xa == jD)|base.B2i32(jC == jD) != 0 {
		goto gX
	}
	ar = cj
gY:
	xd = m.G1
	if xd == 0 {
		goto gZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	xo = m.G1
	if xo == 1 {
		e = aX
		f = ao
		g = ap
		h = aq
		i = aV
		j = aW
		k = 30
		goto a
	}
	jI = jH
	goto cw
gR:
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX - 8
	wY = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(wY)))
	wZ = *(*int32)(unsafe.Add(a, uint32(jA)))
	w0 = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	ci = wZ
	jB = w0
	goto gS
g0:
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(xg))) = 0
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj + 4
	xk = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = ci
	*(*int32)(unsafe.Add(a, uint32(jG)+4)) = cj
	xl = m.G2
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xn + 8
	jH = 0
	goto w
gT:
	w2 = m.G2
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = w4 - 4
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	jC = w7
	goto gU
gV:
	w9 = *(*int32)(unsafe.Add(a, _consts[61]))
	cj = w9
	goto gW
gX:
	ea = 1
	m.StepsLeft = b - 1
	xb = Fn3245(m, cj, ea, ea)
	a = m.M
	b = m.StepsLeft
	xc = m.G1
	if xc == ea {
		goto g0
	}
	ar = xb
	goto gY
gZ:
	jE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if jE&16384 != 0 {
		goto g1
	}
	xe = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	*(*int32)(unsafe.Add(a, uint32(xe))) = ci
	jF = 1
g2:
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = jF
	jH = ar
	goto w
g1:
	*(*int32)(unsafe.Add(a, uint32(ar))) = jE&-16744449 | 32768
	jF = ci
	goto g2
cy:
	m.StepsLeft = b - 1
	xq = Fn4768(m, ap, aV, ck)
	a = m.M
	b = m.StepsLeft
	xr = m.G1
	if xr == 1 {
		e = ck
		f = ao
		g = ap
		h = aq
		i = aV
		j = aW
		k = 31
		goto a
	}
	jJ = xq
	goto cz
cA:
	cl = *(*int32)(unsafe.Add(a, _consts[71]))
	jK = base.B2i32(cl != c)
	if cl != c {
		jZ = jK
		ek = ao
		aY = ap
		cp = aq
		aZ = cl
		cq = aW
		goto cI
	}
	jL = jK
	jM = cl
	goto cB
cD:
	eg = *(*int32)(unsafe.Add(a, uint32(eb+20)))
	jO = base.B2i32(1073741823 < uint32(eg))
	if jO != 0 {
		eh = jO
		cm = eg
		goto cE
	}
	jP = 1
	m.StepsLeft = b
	return eg<<(uint(jP)%32) | jP
cF:
	jQ = 0
	xv = m.G1
	if xv == 2 {
		goto g3
	}
	cn = cm
	jS = jQ
g4:
	xC = m.G1
	if xC == 2 {
		goto g5
	}
	jT = jQ
g6:
	xJ = m.G1
	if xJ == 0 {
		goto g7
	}
	co = jS
g8:
	xL = m.G1
	jU = 0
	if base.B2i32(xL == jU)|base.B2i32(jT == jU) != 0 {
		goto g9
	}
	as = co
ha:
	xO = m.G1
	if xO == 0 {
		goto hb
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	xZ = m.G1
	if xZ == 1 {
		e = eh
		f = cm
		g = ec
		h = ed
		i = ee
		j = ef
		k = 32
		goto a
	}
	ej = jY
	goto cG
g3:
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy - 8
	xz = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(xz)))
	xA = *(*int32)(unsafe.Add(a, uint32(jR)))
	xB = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	cn = xA
	jS = xB
	goto g4
hc:
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = 0
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU + 4
	xV = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = cn
	*(*int32)(unsafe.Add(a, uint32(jX)+4)) = co
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY + 8
	jY = 0
	goto x
g5:
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF - 4
	xG = m.G2
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	jT = xI
	goto g6
g7:
	xK = *(*int32)(unsafe.Add(a, _consts[61]))
	co = xK
	goto g8
g9:
	ei = 1
	m.StepsLeft = b - 1
	xM = Fn3245(m, co, ei, ei)
	a = m.M
	b = m.StepsLeft
	xN = m.G1
	if xN == ei {
		goto hc
	}
	as = xM
	goto ha
hb:
	jV = *(*int32)(unsafe.Add(a, uint32(as)))
	if jV&16384 != 0 {
		goto hd
	}
	xP = *(*int32)(unsafe.Add(a, uint32(as+16)))
	*(*int32)(unsafe.Add(a, uint32(xP))) = cn
	jW = 1
he:
	*(*int32)(unsafe.Add(a, uint32(as+12))) = jW
	jY = as
	goto x
hd:
	*(*int32)(unsafe.Add(a, uint32(as))) = jV&-16744449 | 32768
	jW = cn
	goto he
cH:
	m.StepsLeft = b
	return ej
cJ:
	j0 = *(*int32)(unsafe.Add(a, uint32(ek+20)))
	cr = base.B2i32(1073741823 < uint32(j0))
	a0 = j0
	goto cK
cL:
	j1 = 1
	j2 = a0 << (uint(j1) % 32)
	em = j2
	cu = j2 | j1
	goto cO
cM:
	j3 = 0
	x4 = m.G1
	if x4 == 2 {
		goto hf
	}
	cs = a0
	j5 = j3
hg:
	yb = m.G1
	if yb == 2 {
		goto hh
	}
	j6 = j3
hi:
	yi = m.G1
	if yi == 0 {
		goto hj
	}
	ct = j5
hk:
	yk = m.G1
	j7 = 0
	if base.B2i32(yk == j7)|base.B2i32(j6 == j7) != 0 {
		goto hl
	}
	at = ct
hm:
	yn = m.G1
	if yn == 0 {
		goto hn
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	yy = m.G1
	if yy == 1 {
		e = cr
		f = a0
		g = aY
		h = cp
		i = aZ
		j = cq
		k = 33
		goto a
	}
	kc = kb
	goto cN
hf:
	x5 = m.G2
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(x5))) = x7 - 8
	x8 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(x8)))
	x9 = *(*int32)(unsafe.Add(a, uint32(j4)))
	ya = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	cs = x9
	j5 = ya
	goto hg
ho:
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yq))) = 0
	yr = m.G2
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = yt + 4
	yu = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(yu)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = cs
	*(*int32)(unsafe.Add(a, uint32(ka)+4)) = ct
	yv = m.G2
	yw = m.G2
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	*(*int32)(unsafe.Add(a, uint32(yv))) = yx + 8
	kb = 0
	goto y
hh:
	yc = m.G2
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	*(*int32)(unsafe.Add(a, uint32(yc))) = ye - 4
	yf = m.G2
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	j6 = yh
	goto hi
hj:
	yj = *(*int32)(unsafe.Add(a, _consts[61]))
	ct = yj
	goto hk
hl:
	el = 1
	m.StepsLeft = b - 1
	yl = Fn3245(m, ct, el, el)
	a = m.M
	b = m.StepsLeft
	ym = m.G1
	if ym == el {
		goto ho
	}
	at = yl
	goto hm
hn:
	j8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if j8&16384 != 0 {
		goto hp
	}
	yo = *(*int32)(unsafe.Add(a, uint32(at+16)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = cs
	j9 = 1
hq:
	*(*int32)(unsafe.Add(a, uint32(at+12))) = j9
	kb = at
	goto y
hp:
	*(*int32)(unsafe.Add(a, uint32(at))) = j8&-16744449 | 32768
	j9 = cs
	goto hq
cP:
	m.StepsLeft = b - 1
	yA = Fn4768(m, aY, aZ, cu)
	a = m.M
	b = m.StepsLeft
	yB = m.G1
	if yB == 1 {
		e = em
		f = cu
		g = aY
		h = cp
		i = aZ
		j = cq
		k = 34
		goto a
	}
	kd = yA
	goto cQ
cS:
	if c != 2 {
		goto hr
	}
	kj = en
hs:
	m.StepsLeft = b
	return kj
hr:
	kj = 10
	goto hs
cT:
	yE = *(*int32)(unsafe.Add(a, uint32(au+16)))
	yF = *(*int32)(unsafe.Add(a, uint32(au+24)))
	yG = *(*int32)(unsafe.Add(a, uint32(au+20)))
	et = yE - (yF + yG)
	kk = base.B2i32(1073741823 < uint32(et))
	if kk != 0 {
		eu = kk
		ev = et
		goto cU
	}
	kl = 1
	m.StepsLeft = b
	return et<<(uint(kl)%32) | kl
cV:
	km = 0
	yI = m.G1
	if yI == 2 {
		goto ht
	}
	cv = ev
	ko = km
hu:
	yP = m.G1
	if yP == 2 {
		goto hv
	}
	kp = km
hw:
	yW = m.G1
	if yW == 0 {
		goto hx
	}
	cw = ko
hy:
	yY = m.G1
	kq = 0
	if base.B2i32(yY == kq)|base.B2i32(kp == kq) != 0 {
		goto hz
	}
	av = cw
hA:
	y1 = m.G1
	if y1 == 0 {
		goto hB
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	zc = m.G1
	if zc == 1 {
		e = eu
		f = ev
		g = ep
		h = eq
		i = er
		j = es
		k = 35
		goto a
	}
	kv = ku
	goto cW
ht:
	yJ = m.G2
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yL - 8
	yM = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(yM)))
	yN = *(*int32)(unsafe.Add(a, uint32(kn)))
	yO = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	cv = yN
	ko = yO
	goto hu
hC:
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y4))) = 0
	y5 = m.G2
	y6 = m.G2
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = y7 + 4
	y8 = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = cv
	*(*int32)(unsafe.Add(a, uint32(kt)+4)) = cw
	y9 = m.G2
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(y9))) = zb + 8
	ku = 0
	goto z
hv:
	yQ = m.G2
	yR = m.G2
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = yS - 4
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	kp = yV
	goto hw
hx:
	yX = *(*int32)(unsafe.Add(a, _consts[61]))
	cw = yX
	goto hy
hz:
	ew = 1
	m.StepsLeft = b - 1
	yZ = Fn3245(m, cw, ew, ew)
	a = m.M
	b = m.StepsLeft
	y0 = m.G1
	if y0 == ew {
		goto hC
	}
	av = yZ
	goto hA
hB:
	kr = *(*int32)(unsafe.Add(a, uint32(av)))
	if kr&16384 != 0 {
		goto hD
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(av+16)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = cv
	ks = 1
hE:
	*(*int32)(unsafe.Add(a, uint32(av+12))) = ks
	ku = av
	goto z
hD:
	*(*int32)(unsafe.Add(a, uint32(av))) = kr&-16744449 | 32768
	ks = cv
	goto hE
cX:
	m.StepsLeft = b
	return kv
}
func Fn4637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, h8, h9, ia, ib, ic, c3, id, ie, ig, S, Z, eS, ih, ii, ij int32
	var ik, il, im, in, ai, io, bG, ip, c4, iq, eT, c5, ir, eU, eV, is int32
	var it, c6, iu, eW, iv, iw, ix, iy, iz, iA, iB, eX, iC, iD, iE, iF int32
	var iG, iH, iI, eY, iJ, iK, bH, iL, eZ, e0, iM, iN, e1, iO, iP, iQ int32
	var iR, iS, iT, e2, iU, iV, iW, iX, iY, e3, e4, iZ, e5, bI, aN, i0 int32
	var i1, i2, i3, i4, i5, aj, i6, i7, i8, i9, ja, jb, v, aO, e6, ak int32
	var e7, al, jc, jd, je, jf, jg, jh, ji, aP, jj, aa, T, jk, jl, jm int32
	var bJ, e8, e9, fa, fb, am, aQ, bK, fc, jn, bL, jo, aR, fd, c7, c8 int32
	var c9, jp, fe, jq, jr, da, bM, js, db, dc, jt, ff, fg, ju, fh, jv int32
	var dd, jw, fi, fj, aS, aT, aU, aV, an, aW, jx, bN, de, bO, bP, bQ int32
	var bR, jy, jz, fk, jA, bS, jB, jC, aX, jD, fl, jE, jF, jG, df, jH int32
	var bT, jI, fm, jJ, jK, fn, jL, bU, bV, bW, bX, bY, bZ, b0, jM, jN int32
	var jO, jP, jQ, jR, ao, jS, jT, jU, dg, jV, ap, aq, ar, jW, jX, fo int32
	var fp, jY, aY, jZ, j0, j1, j2, j3, aZ, j4, j5, j6, j7, j8, a0, as int32
	var fq, fr, dh, j9, ka, kb, kc, kd, ke, kf, b1, kg, kh, fs, ki, kj int32
	var di, U, kk, b2, kl, ft, km, kn, b3, ko, kp, b4, kq, kr, fu, ks int32
	var dj, kt, ku, kv, dk, dl, dm, kw, fv, kx, ky, kz, dn, do, dp, dq int32
	var dr, kA, kB, kC, kD, kE, kF, a1, kG, kH, kI, kJ, kK, at, kL, kM int32
	var kN, kO, kP, C, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int32
	var k2, fw, w, H, fx, b5, K, L, d, x, E, y, z, A, k3, k4 int32
	var k5, k6, k7, k8, k9, e, la, lb, fy, b6, c, lc, fz, ds, dt, a2 int32
	var a3, ld, fA, du, le, fB, lf, lg, dv, lh, li, lj, lk, ll, a4, lm int32
	var ln, lo, lp, lq, dw, dx, b7, fC, fD, lr, ls, lt, lu, lv, lw, lx int32
	var fE, ly, lz, dy, fF, dz, dA, lA, fG, lB, lC, fH, lD, lE, lF, lG int32
	var lH, lI, lJ, a5, lK, lL, lM, fI, fJ, lN, b8, lO, lP, dB, fK, b9 int32
	var ca, lQ, lR, a6, fL, fM, lS, dC, a7, lT, lU, fN, lV, lW, lX, lY int32
	var fO, lZ, fP, dD, a8, l3, l4, a9, l5, cb, l6, l7, l8, l9, ma, cc int32
	var mb, mc, md, me, ab, fQ, fR, fS, mf, mg, mh, mi, mj, mk, ml, fT int32
	var mm, mn, dE, fU, ba, mo, mp, dF, cd, dG, dH, mq, fV, mr, ms, ce int32
	var mt, fW, mu, mv, dI, mw, mx, my, mz, mA, mB, cf, mC, mD, mE, fX int32
	var mF, dJ, mG, cg, mH, mI, mJ, dK, ch, dL, mK, mL, mM, fY, fZ, dM int32
	var mN, mO, f0, bb, ci, mP, f1, dN, mQ, f2, dO, cj, dP, mR, mS, mT int32
	var dQ, f3, f4, f5, mU, f6, mV, f7, f8, f9, F, dR, au, mW, mX, mY int32
	var ck, mZ, m0, av, ga, dS, bc, cl, m1, gb, gc, gd, m2, dT, dU, cm int32
	var aw, m3, cn, m4, bd, m5, m6, m7, m8, m9, co, na, nb, nc, nd, cp int32
	var ge, gf, gg, ne, nf, ng, nh, ni, nj, nk, gh, nl, nm, dV, gi, gj int32
	var gk, gl, gm, nn, cq, no, gn, cr, gp, cs, np, gq, nq, gr, gs, gt int32
	var gu, gv, nr, dW, dX, ns, gw, nt, nu, nv, nw, nx, ny, nz, nA, ct int32
	var nB, nC, nD, nE, nF, nG, gx, ax, nH, gy, nI, ac, ay, cu, nJ, nK int32
	var nL, dY, nM, az, nN, nO, t, nP, dZ, nQ, nR, nS, nT, nU, d0, nV int32
	var nW, nX, V, gz, gA, nY, nZ, n0, n1, n2, n3, n4, d1, n5, gB, n6 int32
	var gC, n7, cv, aA, n8, gD, n9, oa, N, ob, oc, od, gE, d2, oe, gF int32
	var of, og, gG, gH, gI, gJ, oh, oi, oj, ok, ol, om, d3, on, oo, op int32
	var d4, oq, u, or, os, cw, ot, ou, d5, ov, gK, ow, gL, ox, d6, cx int32
	var d7, oy, d8, gM, gN, gO, O, I, G, P, gP, Q, d9, J, ad, oz int32
	var oA, oB, gQ, ea, oC, f, cy, oD, oE, cz, gR, gS, oF, be, bf, oG int32
	var gT, oH, gU, cA, gV, gW, eb, R, oI, oJ, oK, cB, oL, oM, gX, oN int32
	var oO, ec, oP, oQ, cC, ed, ee, gY, oR, oS, gZ, ef, g0, cD, g1, bg int32
	var oT, g2, g3, g4, aB, ae, oU, cE, oV, oW, oX, oY, oZ, bh, o0, o1 int32
	var o2, o3, o4, aC, cF, g5, g6, g7, o5, o6, o7, o8, o9, pa, pb, eg int32
	var pc, pd, af, g8, bi, cG, cH, pe, g9, pf, pg, bj, ph, eh, pi, ei int32
	var cI, pj, pk, ha, cJ, hb, pl, ej, pm, pn, ek, po, hc, hd, he, pp int32
	var hf, hg, hh, pq, pr, ps, pt, pu, pv, bk, pw, px, py, hi, pz, cK int32
	var pA, hj, W, X, pB, hk, el, hl, hm, hn, ho, bl, bm, bn, bo, bp int32
	var bq, br, pC, hp, pD, cL, cM, pE, cN, pF, bs, pG, pH, pI, pJ, pK int32
	var cO, pL, pM, pN, pO, cP, hq, hr, hs, pP, pQ, pR, pS, pT, pU, pV int32
	var ht, pW, pX, em, hu, hv, hw, hx, hy, pY, cQ, pZ, hz, cR, hA, cS int32
	var p0, hB, p1, hC, hD, hE, hF, hG, p2, en, eo, p3, hH, p4, p5, p6 int32
	var p7, p8, p9, qa, qb, cT, qc, qd, qe, qf, qg, qh, hI, cU, hJ, qi int32
	var hK, qj, ep, qk, ql, qm, eq, qn, bt, ag, bu, bv, er, es, bw, bx int32
	var by, bz, bA, qo, qp, qq, cV, qr, bB, qs, qt, qu, ah, qv, qw, cW int32
	var qx, qy, cX, hL, et, eu, ev, ew, ex, ey, ez, eA, eB, qz, hM, hN int32
	var cY, qA, qB, eC, qC, hO, qD, hP, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, qE, hQ, aD, cZ, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var qF, c0, qG, qH, qI, Y, qJ, c1, qK, hR, qL, eO, eP, qM, qN, c2 int32
	var qO, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, qP, qQ, eQ, qR int32
	var qS, qT, g, h, i, j, k, l, n, o, p, q, r, s, qU, qV int32
	var qW, qX, qY, qZ, D, q0, q1, q2, h3, h4, h5, h6, q3, h7, q4, bC int32
	var bD, bE, bF, q5, q6, q7, q8, q9, ra, eR, rb, rc, rd int32
	_ = kx
	B = 0
	h8 = m.G1
	if h8 == 2 {
		goto N
	}
	S = l0
	Z = l1
	eS = l2
O:
	ih = m.G1
	if ih == 2 {
		goto P
	}
	ai = B
Q:
	io = m.G1
	if io != 0 {
		goto R
	}
	bG = base.B2i32(S <= 0)
S:
	ip = m.G1
	if ip == 0 {
		goto T
	}
	c5 = bG
U:
	ir = m.G1
	eU = 0
	if base.B2i32(ir == eU)|base.B2i32(ai == eU) != 0 {
		goto V
	}
W:
	it = m.G1
	if it == 0 {
		goto X
	}
	c6 = c5
Y:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(ai == 1) != 0 {
		goto Z
	}
	e5 = S
aa:
	bI = c6
	aN = e5
ab:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(ai == 2) != 0 {
		goto ac
	}
	ap = aN
	aq = Z
	ar = bI
ad:
	jW = m.G1
	jX = m.G1
	if jX != 0 {
		goto ae
	}
	fo = base.B2i32(aq != ar)
af:
	if fo != 0 {
		goto ag
	}
	fp = 1
ah:
	if fp != 0 {
		goto ai
	}
aj:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(ai == 4) != 0 {
		goto ak
	}
	h7 = ap
al:
	q4 = m.G1
	if q4 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 12
	ic = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(c3)))
	ie = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	S = id
	Z = ie
	eS = ig
	goto O
c:
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = bF
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 4
	ra = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bC
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = bE
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd + 12
	m.StepsLeft = b
	return 0
P:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	ai = in
	goto Q
R:
	bG = eS
	goto S
T:
	if bG != 0 {
		eT = bG
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if S == 1 {
		c6 = c4
		goto Y
	}
	if S != 2 {
		eT = c4
		goto o
	}
	iq = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	bI = c4
	aN = iq
	goto ab
o:
	c5 = eT
	goto U
V:
	eV = 1
	m.StepsLeft = b - 1
	Fn8594(m, S, eV, 2)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == eV {
		bC = S
		bD = Z
		bE = c5
		bF = 0
		goto c
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	eW = 0
	iv = m.G1
	if iv == 2 {
		goto an
	}
	eX = eW
ao:
	iC = m.G1
	if iC == 2 {
		goto ap
	}
	eY = eW
aq:
	iJ = m.G1
	if iJ == 0 {
		goto ar
	}
	bH = eX
as:
	iL = m.G1
	eZ = 0
	if base.B2i32(iL == eZ)|base.B2i32(eY == eZ) != 0 {
		goto at
	}
	e1 = bH
au:
	iO = m.G1
	if iO == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e4 = 1
	iZ = m.G1
	if iZ == e4 {
		bC = S
		bD = Z
		bE = c6
		bF = e4
		goto c
	}
	e5 = e3
	goto aa
an:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	eX = iB
	goto ao
aw:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = e0
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	e2 = 4
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + e2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = bH
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + e2
	e3 = 0
	goto p
ap:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	eY = iI
	goto aq
ar:
	iK = *(*int32)(unsafe.Add(a, _consts[72]))
	bH = iK
	goto as
at:
	e0 = 0
	m.StepsLeft = b - 1
	iM = Fn6409(m, bH, e0)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		goto aw
	}
	e1 = iM
	goto au
av:
	e3 = e1
	goto p
ac:
	i1 = m.G1
	if i1 == 2 {
		goto ax
	}
	v = aN
	aO = B
	e6 = B
	ak = B
	e7 = B
	al = B
ay:
	jc = m.G1
	if jc == 2 {
		goto az
	}
	aP = B
aA:
	jj = m.G1
	if jj == 0 {
		goto aB
	}
	aa = e6
	T = e7
aC:
	jk = m.G1
	if jk == 0 {
		goto aD
	}
	fb = aO
	am = aa
	aQ = al
aE:
	bK = fb
	fc = ak
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = m.G1
	if jn != 0 {
		goto aG
	}
	bL = base.B2i32(bK != 18073328)
aH:
	jo = m.G1
	if jo == 0 {
		goto aI
	}
	c8 = bK
	c9 = bL
aJ:
	jp = m.G1
	fe = 0
	if base.B2i32(jp == fe)|base.B2i32(aP == fe) != 0 {
		goto aK
	}
aL:
	jr = m.G1
	if jr == 0 {
		goto aM
	}
	da = c8
	bM = c9
aN:
	js = m.G1
	if js == 0 {
		goto aO
	}
	dc = da
aP:
	jt = m.G1
	if jt == 0 {
		aS = v
		aT = dc
		aU = am
		aV = bM
		an = T
		aW = aQ
		goto d
	}
	ff = dc
	fg = bM
aQ:
	ju = m.G1
	if ju == 0 {
		goto aR
	}
	fi = v
	fj = T
aS:
	aS = fi
	aT = ff
	aU = am
	aV = fg
	an = fj
	aW = aQ
d:
	jx = m.G1
	if jx == 0 {
		dg = an
		goto j
	}
	bN = aS
	de = aT
	bO = aU
	bP = aV
	bQ = an
	bR = aW
aT:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(aP == 1) != 0 {
		goto aU
	}
	bS = de
aV:
	jB = m.G1
	if jB == 0 {
		goto aW
	}
	aX = bN
aX:
	jD = m.G1
	if aX != 0 {
		goto aY
	}
	fl = 1
aZ:
	if fl != 0 {
		goto a0
	}
	bT = aX
a1:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(aP == 3) != 0 {
		goto a2
	}
	fn = bT
a3:
	jL = m.G1
	if jL == 0 {
		dg = fn
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jV = m.G1
	if jV == 1 {
		bC = aN
		bD = Z
		bE = bI
		bF = 2
		goto c
	}
	ap = aN
	aq = dg
	ar = bI
	goto ad
ax:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 24
	i5 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	i7 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ja = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	jb = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	v = i6
	aO = jb
	e6 = i7
	ak = i9
	e7 = i8
	al = ja
	goto ay
e:
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = b0
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 4
	jR = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bU
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = bZ
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 24
	dg = 0
	goto j
az:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	aP = ji
	goto aA
aB:
	aa = base.B2i32(v == 0)
	T = 10
	goto aC
aD:
	if aa != 0 {
		aS = v
		aT = aO
		aU = aa
		aV = ak
		an = T
		aW = al
		goto d
	}
	if v&3 != 0 {
		aS = v
		aT = aO
		aU = aa
		aV = ak
		an = T
		aW = al
		goto d
	}
	jl = *(*int32)(unsafe.Add(a, uint32(v)))
	if jl&31 != 12 {
		aS = v
		aT = aO
		aU = aa
		aV = ak
		an = T
		aW = al
		goto d
	}
	jm = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bJ = jm & -2
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bJ == 18073200 {
		bN = v
		de = bJ
		bO = aa
		bP = ak
		bQ = T
		bR = al
		goto aT
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bJ+52)))
	if e8 != 0 {
		bJ = e8
		goto a4
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	fa = e9 & -2
	fb = fa
	am = fa
	aQ = e9
	goto aE
aG:
	bL = fc
	goto aH
aI:
	if bL != 0 {
		da = bK
		bM = bL
		goto aN
	}
	aR = am
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = base.B2i32(aR == 18073328)
	if aR == 18073328 {
		ff = aR
		fg = fd
		goto aQ
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aR+52)))
	if c7 != 0 {
		aR = c7
		goto a5
	}
	c8 = c7
	c9 = fd
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4012(m, am, 18073328)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		bU = v
		bV = c8
		bW = am
		bX = c9
		bY = T
		bZ = aQ
		b0 = 0
		goto e
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	db = *(*int32)(unsafe.Add(a, uint32(da+52)))
	if db != 0 {
		bK = db
		fc = bM
		goto aF
	}
	dc = db
	goto aP
aR:
	fh = v + 20
	if aQ&1 == 0 {
		goto a6
	}
	dd = fh
a7:
	jw = *(*int32)(unsafe.Add(a, uint32(dd)))
	fi = dd
	fj = jw
	goto aS
a6:
	jv = *(*int32)(unsafe.Add(a, uint32(fh)))
	dd = jv
	goto a7
aU:
	m.StepsLeft = b - 1
	jz = Fn6440(m, bN)
	a = m.M
	b = m.StepsLeft
	fk = 1
	jA = m.G1
	if jA == fk {
		bU = bN
		bV = de
		bW = bO
		bX = bP
		bY = bQ
		bZ = bR
		b0 = fk
		goto e
	}
	bS = jz
	goto aV
aW:
	jC = *(*int32)(unsafe.Add(a, _consts[73]))
	aX = jC
	goto aX
aY:
	fl = jD
	goto aZ
a0:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(aP == 2) != 0 {
		goto a8
	}
	df = aX
a9:
	jH = m.G1
	if jH == 0 {
		goto ba
	}
bb:
	bT = df
	goto a1
a8:
	m.StepsLeft = b - 1
	jF = Fn7932(m, 16825847, 8)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		bU = aX
		bV = bS
		bW = bO
		bX = bP
		bY = bQ
		bZ = bR
		b0 = 2
		goto e
	}
	df = jF
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[73])) = df
	goto bb
a2:
	fm = 0
	m.StepsLeft = b - 1
	jJ = Fn8618(m, bS, bT, fm, fm)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		bU = bT
		bV = bS
		bW = bO
		bX = bP
		bY = bQ
		bZ = bR
		b0 = 3
		goto e
	}
	fn = jJ
	goto a3
ae:
	fo = aq
	goto af
ag:
	fp = jW
	goto ah
ai:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(ai == 3) != 0 {
		goto bc
	}
bd:
	goto aj
bc:
	aY = 0
	jZ = m.G1
	if jZ == 2 {
		goto be
	}
	a0 = 16895516
	as = aY
	fq = aY
	fr = aY
	dh = aY
bf:
	j9 = m.G1
	if j9 == 2 {
		goto bg
	}
	b1 = aY
bh:
	kg = m.G1
	if kg == 0 {
		goto bi
	}
	di = fq
	U = fr
bj:
	kk = m.G1
	if kk == 0 {
		goto bk
	}
	b2 = di
bl:
	kl = m.G1
	ft = 0
	if base.B2i32(kl == ft)|base.B2i32(b1 == ft) != 0 {
		goto bm
	}
	b3 = b2
bn:
	ko = m.G1
	if ko == 0 {
		goto bo
	}
	b4 = dh
bp:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(b1 == 1) != 0 {
		goto bq
	}
	dj = as
br:
	kt = m.G1
	if kt == 0 {
		goto bs
	}
	dk = a0
	dl = dj
	dm = b3
bt:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(b1 == 2) != 0 {
		goto bu
	}
q:
	kz = m.G1
	if kz == 0 {
		goto bv
	}
r:
	kJ = m.G1
	if kJ == 1 {
		bC = ap
		bD = aq
		bE = ar
		bF = 3
		goto c
	}
	goto bd
be:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 20
	j3 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(j3)))
	j4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	j5 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	j8 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = j4
	as = j8
	fq = j5
	fr = j6
	dh = j7
	goto bf
k:
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = dr
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 4
	kF = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = dn
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = dq
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 20
	goto r
bg:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 4
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	b1 = kf
	goto bh
bi:
	kh = m.G0
	fs = kh - 16
	m.G0 = fs
	m.StepsLeft = b - 1
	ki = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	di = base.B2i32(kj == 2)
	U = fs
	goto bj
bk:
	if di != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = as
	b2 = U + 8
	goto bl
bm:
	m.StepsLeft = b - 1
	km = Fn8823(m, b2)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		dn = a0
		do = as
		dp = b2
		dq = dh
		dr = 0
		goto k
	}
	b3 = km
	goto bn
bo:
	kp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b4 = kp
	goto bp
bq:
	m.StepsLeft = b - 1
	kr = Fn3993(m, 0, b3, b4, a0, as)
	a = m.M
	b = m.StepsLeft
	fu = 1
	ks = m.G1
	if ks == fu {
		dn = a0
		do = as
		dp = b3
		dq = b4
		dr = fu
		goto k
	}
	dj = kr
	goto br
bs:
	ku = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = dj
	kv = *(*int32)(unsafe.Add(a, _consts[75]))
	dk = ku
	dl = kv
	dm = U + 12
	goto bt
bu:
	fv = 1
	m.StepsLeft = b - 1
	kx = Fn8705(m, dk, dl, fv, dm)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == fv {
		dn = dk
		do = dl
		dp = dm
		dq = b4
		dr = 2
		goto k
	}
	goto q
bv:
	m.G0 = U + 16
	goto r
ak:
	at = 0
	kL = m.G1
	if kL == 2 {
		goto bw
	}
	fw = at
	w = ar
	H = at
	fx = B
	b5 = at
	K = at
	L = at
	d = ap
	x = at
	E = B
	y = B
	z = B
	A = B
bx:
	k3 = m.G1
	if k3 == 2 {
		goto by
	}
	e = B
bz:
	la = m.G1
	if la == 0 {
		goto bA
	}
	b6 = fw
	c = fx
bB:
	lc = m.G1
	if lc == 0 {
		goto bC
	}
	a2 = b6
	a3 = b5
bD:
	ld = m.G1
	if a2 != 0 {
		goto bE
	}
	fA = 1
bF:
	du = 0
	le = m.G1
	if base.B2i32(le == du)|base.B2i32(e == du) != 0 {
		goto bG
	}
	fB = du
bH:
	if fB != 0 {
		goto bI
	}
bJ:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(e == 1) != 0 {
		goto bK
	}
	b8 = a2
bL:
	lO = m.G1
	if lO == 0 {
		goto bM
	}
	dD = b8
	a8 = a3
s:
	l3 = m.G1
	if l3 == 0 {
		goto bN
	}
	a9 = dD
bO:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(e == 2) != 0 {
		goto bP
	}
	dJ = w
bQ:
	mG = m.G1
	if mG == 0 {
		goto bR
	}
	cg = dJ
bS:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(e == 3) != 0 {
		goto bT
	}
bU:
	mJ = m.G1
	if mJ == 0 {
		goto bV
	}
	dK = a9
	ch = cg
	dL = a8
bW:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(e == 4) != 0 {
		goto bX
	}
bY:
	mM = m.G1
	if mM == 0 {
		goto bZ
	}
	fY = dK
	fZ = ch
	dM = dL
b0:
	mN = m.G1
	if mN == 0 {
		goto b1
	}
	cj = fY
	dP = fZ
b2:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(e == 5) != 0 {
		goto b3
	}
b4:
	mT = m.G1
	if mT == 0 {
		goto b5
	}
	dQ = cj
	f3 = dP
	f4 = dM
	f5 = L
b6:
	mU = m.G1
	if mU != 0 {
		goto b7
	}
	f6 = dQ + 328
	mV = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = f6
	f8 = mV
b8:
	f9 = f7
	F = f3
	dR = f4
	au = f8
b9:
	mW = m.G1
	if mW == 0 {
		goto ca
	}
	ck = f9
cb:
	mZ = m.G1
	if mZ == 0 {
		goto cc
	}
	dT = ck
	dU = H
	cm = dR
	aw = K
cd:
	m3 = m.G1
	if m3 == 0 {
		goto ce
	}
	cn = dT
cf:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(e == 6) != 0 {
		goto cg
	}
ch:
	nF = m.G1
	if nF == 0 {
		goto ci
	}
	gx = cn
cj:
	ax = gx
ck:
	nH = m.G1
	if nH == 0 {
		goto cl
	}
	ac = dU
	ay = cm
	cu = au
cm:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(e == 7) != 0 {
		goto cn
	}
	dY = cu
co:
	nM = m.G1
	if nM != 0 {
		goto cp
	}
	az = base.B2i32(dY == 0)
cq:
	nN = m.G1
	if nN == 0 {
		goto cr
	}
	t = E
cs:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(e == 8) != 0 {
		goto ct
	}
	u = aw
cu:
	or = m.G1
	if or == 0 {
		goto cv
	}
	cx = ax
	d7 = F
cw:
	oy = m.G1
	if oy == 0 {
		goto cx
	}
	gN = cx
	gO = ay
	O = az
	I = x
	G = z
	P = A
cy:
	gP = gN
	Q = d7
	d9 = ac
	J = gO
	ad = y
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oz = m.G1
	if oz == 0 {
		goto cA
	}
	f = gP
	cy = d9
cB:
	oD = m.G1
	if oD == 0 {
		goto cC
	}
	be = cy
	bf = ad
cD:
	oG = m.G1
	if oG == 0 {
		goto cE
	}
	eb = be
	R = bf
cF:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(e == 9) != 0 {
		goto cG
	}
	cB = eb
cH:
	oL = m.G1
	if oL == 0 {
		goto cI
	}
	g1 = cB
	bg = R
cJ:
	oT = m.G1
	if oT == 0 {
		goto cK
	}
	g4 = g1
cL:
	aB = g4
	ae = bg
f:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(e == 10) != 0 {
		goto cM
	}
	cK = aB
cN:
	pA = m.G1
	if cK != 0 {
		goto cO
	}
	hj = 1
cP:
	if hj == 0 {
		aD = f
		cZ = Q
		aE = cK
		aF = J
		aG = u
		aH = O
		aI = I
		aJ = t
		aK = ae
		aL = G
		aM = P
		goto l
	}
	W = cK
	X = ae
b:
	pB = m.G1
	if pB == 0 {
		goto cQ
	}
	hl = Q
	hm = J
cR:
	hn = f
	ho = hl
	bl = W
	bm = hm
	bn = O
	bo = I
	bp = X
	bq = G
	br = P
cS:
	pC = m.G1
	if pC == 0 {
		goto cT
	}
	cL = hn
	cM = ho
cU:
	pE = m.G1
	if pE == 0 {
		goto cV
	}
	cN = cM
cW:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(e == 11) != 0 {
		goto cX
	}
cY:
	qg = m.G1
	if qg == 0 {
		goto cZ
	}
	hI = cL
c0:
	cU = hI
	hJ = cN
c1:
	qi = m.G1
	if qi == 0 {
		goto c2
	}
	ep = hJ
c3:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(e == 12) != 0 {
		goto c4
	}
	eq = ep
c5:
	qn = m.G1
	if qn == 0 {
		cX = cU
		hL = eq
		et = bl
		eu = bm
		ev = u
		ew = bn
		ex = bo
		ey = t
		ez = bp
		eA = bq
		eB = br
		goto c6
	}
	bt = cU
	ag = eq
	bu = bl
	bv = bm
	er = u
	es = bn
	bw = bo
	bx = t
	by = bp
	bz = bq
	bA = br
c7:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(e == 13) != 0 {
		goto c8
	}
	cV = er
c9:
	qr = m.G1
	if qr == 0 {
		goto da
	}
	bB = es
db:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(e == 14) != 0 {
		goto dc
	}
	ah = cV
dd:
	qv = m.G1
	if qv == 0 {
		goto de
	}
	cW = bv
df:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(e == 15) != 0 {
		goto dg
	}
dh:
	cX = bt
	hL = ag
	et = bu
	eu = cW
	ev = ah
	ew = bB
	ex = bw
	ey = bx
	ez = by
	eA = bz
	eB = bA
c6:
	qz = m.G1
	if qz == 0 {
		goto di
	}
	hP = hL
dj:
	eD = cX
	eE = hP
	eF = et
	eG = eu
	eH = ev
	eI = ew
	eJ = ex
	eK = ey
	eL = ez
	eM = eA
	eN = eB
t:
	qE = m.G1
	if qE != 0 {
		goto dk
	}
	hQ = d
dl:
	aD = hQ
	cZ = eE
	aE = eF
	aF = eG
	aG = eH
	aH = eI
	aI = eJ
	aJ = eK
	aK = eL
	aL = eM
	aM = eN
l:
	qF = m.G1
	if qF == 0 {
		goto dm
	}
	c0 = cZ
dn:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(e == 16) != 0 {
		goto do
	}
	Y = aD
dp:
	qJ = m.G1
	if qJ != 0 {
		goto dq
	}
	c1 = base.B2i32(Y == 0)
dr:
	qK = m.G1
	if qK == 0 {
		goto ds
	}
	eP = c1
dt:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(e == 17) != 0 {
		goto du
	}
dv:
	c2 = eP
m:
	qO = m.G1
	if qO == 0 {
		goto dw
	}
	hS = Y
	hT = c2
	hU = aE
	hV = aF
	hW = aG
	hX = aH
	hY = aI
	hZ = aJ
	h0 = aK
	h1 = aL
	h2 = aM
dx:
	qP = m.G1
	if qP == 0 {
		goto dy
	}
	eQ = hT
dz:
	qR = m.G1
	if base.B2i32(qR == 0)|base.B2i32(e == 18) != 0 {
		goto dA
	}
dB:
	qT = m.G1
	if qT == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	q3 = m.G1
	if q3 == 1 {
		bC = h3
		bD = h4
		bE = h5
		bF = 4
		goto c
	}
	h7 = h6
	goto al
bw:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 52
	kP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(C)))
	kR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	kS = *(*int32)(unsafe.Add(a, uint32(C)+16))
	kT = *(*int32)(unsafe.Add(a, uint32(C)+20))
	kU = *(*int32)(unsafe.Add(a, uint32(C)+24))
	kV = *(*int32)(unsafe.Add(a, uint32(C)+28))
	kW = *(*int32)(unsafe.Add(a, uint32(C)+32))
	kX = *(*int32)(unsafe.Add(a, uint32(C)+36))
	kY = *(*int32)(unsafe.Add(a, uint32(C)+40))
	kZ = *(*int32)(unsafe.Add(a, uint32(C)+44))
	k0 = *(*int32)(unsafe.Add(a, uint32(C)+48))
	k1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fw = k2
	w = kQ
	H = kS
	fx = kR
	b5 = kT
	K = kV
	L = kU
	d = k1
	x = kZ
	E = kW
	y = kX
	z = kY
	A = k0
	goto bx
a:
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = s
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 4
	qZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = r
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 + 52
	h3 = ap
	h4 = aq
	h5 = ar
	h6 = 0
	goto u
by:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	e = k9
	goto bz
bA:
	lb = m.G0
	fy = lb + -64
	m.G0 = fy
	b6 = base.B2i32(w == 0)
	c = fy
	goto bB
bC:
	if b6 != 0 {
		dD = b6
		a8 = b5
		goto s
	}
	fz = w & 3
	if fz != 0 {
		dD = fz
		a8 = b5
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(w)))
	dt = ds & 2048
	if dt != 0 {
		dK = ds
		ch = w
		dL = dt
		goto bW
	}
	a2 = base.B2i32(ds&16415 != 16389)
	a3 = dt
	goto bD
bE:
	fA = ld
	goto bF
bG:
	fB = fA
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn7557(m, w)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		g = a2
		h = w
		i = H
		j = a3
		k = K
		l = L
		n = x
		o = E
		p = y
		q = z
		r = A
		s = 0
		goto a
	}
	goto bJ
bK:
	dv = 0
	lh = m.G1
	if lh == 2 {
		goto dD
	}
	dw = d
	dx = 3569
	b7 = 1
	fC = dv
	fD = dv
dE:
	lr = m.G1
	if lr == 2 {
		goto dF
	}
	fE = dv
dG:
	ly = m.G1
	if ly == 0 {
		goto dH
	}
	dz = fC
	dA = fD
dI:
	lA = m.G1
	fG = 0
	if base.B2i32(lA == fG)|base.B2i32(fE == fG) != 0 {
		goto dJ
	}
	fH = b7
dK:
	lD = m.G1
	if lD == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	fJ = 1
	lN = m.G1
	if lN == fJ {
		g = a2
		h = w
		i = H
		j = a3
		k = K
		l = L
		n = x
		o = E
		p = y
		q = z
		r = A
		s = fJ
		goto a
	}
	b8 = fI
	goto bL
dD:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 20
	ll = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = *(*int32)(unsafe.Add(a, uint32(a4)))
	ln = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	lq = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	dw = lm
	dx = ln
	b7 = lo
	fC = lq
	fD = lp
	goto dE
dM:
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = 0
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 4
	lJ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = dw
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = dz
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 20
	fI = 0
	goto v
dF:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	fE = lx
	goto dG
dH:
	lz = m.G0
	dy = lz - 16
	m.G0 = dy
	fF = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = fF
	dz = fF
	dA = dy
	goto dI
dJ:
	m.StepsLeft = b - 1
	lB = Fn8628(m, dz, dw, dx, b7)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		goto dM
	}
	fH = lB
	goto dK
dL:
	m.G0 = dA + 16
	fI = fH
	goto v
bM:
	lP = base.B2i32(b8 == 0)
	if b8 == 0 {
		fY = lP
		fZ = w
		dM = a3
		goto b0
	}
	dB = 0
	fK = *(*int32)(unsafe.Add(a, _consts[26]))
	if fK == dB {
		goto dN
	}
	a6 = fK
	fL = L
dO:
	if a6 != 0 {
		goto dP
	}
dQ:
	dC = a6
	a7 = a6
w:
	lT = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if lT == 1 {
		goto dR
	}
dS:
	if a7 == 0 {
		goto dT
	}
	fO = a7 + 328
dU:
	lZ = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = lZ
dV:
	f9 = dC
	F = w
	dR = a7
	au = fP
	goto b9
dN:
	b9 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b9
	if b9 == 0 {
		dC = b9
		a7 = dB
		goto w
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9+28)))
	lQ = base.B2i32(ca == 0)
	if ca == 0 {
		dC = ca
		a7 = dB
		goto w
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	a6 = lR
	fL = lQ
	goto dO
dP:
	fM = *(*int32)(unsafe.Add(a, _consts[28]))
	lS = base.B2i32(fM == 0)
	if fM == 0 {
		dQ = a6
		f3 = w
		f4 = lS
		f5 = fL
		goto b6
	}
	goto dQ
dR:
	lU = *(*int32)(unsafe.Add(a, _consts[27]))
	fN = lU + 616
	lV = *(*int32)(unsafe.Add(a, uint32(fN)))
	if lV != 0 {
		fO = fN
		goto dU
	}
	goto dS
dT:
	lW = *(*int32)(unsafe.Add(a, _consts[27]))
	lX = *(*int32)(unsafe.Add(a, uint32(lW+32)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX+328)))
	fP = lY
	goto dV
bN:
	l4 = *(*int32)(unsafe.Add(a, _consts[77]))
	a9 = l4
	goto bO
bP:
	cb = 0
	l6 = m.G1
	if l6 == 2 {
		goto dW
	}
	ab = w
	fQ = cb
	fR = cb
	fS = cb
dX:
	mf = m.G1
	if mf == 2 {
		goto dY
	}
	fT = cb
dZ:
	mm = m.G1
	if mm == 0 {
		goto d0
	}
	dF = ab
	cd = fQ
	dG = fR
	dH = fS
d1:
	mq = m.G1
	fV = 0
	if base.B2i32(mq == fV)|base.B2i32(fT == fV) != 0 {
		goto d2
	}
	ce = cd
d3:
	mt = m.G1
	if mt == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mF = m.G1
	if mF == 1 {
		g = a9
		h = w
		i = H
		j = a8
		k = K
		l = L
		n = x
		o = E
		p = y
		q = z
		r = A
		s = 2
		goto a
	}
	dJ = fX
	goto bQ
dW:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 16
	ma = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(cc)))
	mc = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	md = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	me = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ab = mb
	fQ = mc
	fR = me
	fS = md
	goto dX
d5:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = 0
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 4
	mB = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = dF
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = dG
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 16
	fX = 0
	goto x
dY:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 4
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	fT = ml
	goto dZ
d0:
	mn = m.G0
	dE = mn - 16
	m.G0 = dE
	if ab == 0 {
		goto y
	}
	if ab&3 != 0 {
		goto y
	}
	ba = ab + 4
g:
	mo = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.StepsLeft = b - 1
	mp = Fn6049(m, mo)
	a = m.M
	b = m.StepsLeft
	dF = 0
	cd = mp
	dG = dE + 15
	dH = dE
	goto d1
y:
	switch ab {
	case 0:
		ba = 18723716
		goto g
	default:
	case 2:
		goto d6
	case 6:
		goto d7
	}
	if ab&1 != 0 {
		goto d8
	}
	fU = 18725212
d9:
	ba = fU
	goto g
d7:
	ba = 18723712
	goto g
d6:
	ba = 18723708
	goto g
d8:
	fU = 18723644
	goto d9
d2:
	m.StepsLeft = b - 1
	mr = Fn8423(m, cd, dG, 4637)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		goto d5
	}
	ce = mr
	goto d3
d4:
	if ce == 2 {
		dI = dF
		goto z
	}
	fW = ce + 16
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+1)))
	if mu&32 == 0 {
		dI = fW
		goto z
	}
	mv = *(*int32)(unsafe.Add(a, uint32(fW)))
	dI = mv
z:
	m.G0 = dH + 16
	fX = dI
	goto x
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dJ
	cg = c + 48
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn3986(m, a9, 16813026, cg)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		g = a9
		h = cg
		i = H
		j = a8
		k = K
		l = L
		n = x
		o = E
		p = y
		q = z
		r = A
		s = 3
		goto a
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.StepsLeft = b - 1
	Fn4096(m, ch)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		g = dK
		h = ch
		i = H
		j = dL
		k = K
		l = L
		n = x
		o = E
		p = y
		q = z
		r = A
		s = 4
		goto a
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	mO = *(*int32)(unsafe.Add(a, _consts[77]))
	if d == 0 {
		goto A
	}
	if d&3 != 0 {
		goto A
	}
	bb = d + 4
h:
	ci = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ci == 0 {
		goto ea
	}
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if mP&8220 != 0 {
		goto eb
	}
	f2 = ci
ec:
	dO = f2
ed:
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	cj = mO
	dP = dO
	goto b2
A:
	switch d {
	case 0:
		bb = 18723716
		goto h
	default:
	case 2:
		goto ee
	case 6:
		goto ef
	}
	if d&1 != 0 {
		goto eg
	}
	f0 = 18725212
eh:
	bb = f0
	goto h
ef:
	bb = 18723712
	goto h
ee:
	bb = 18723708
	goto h
eg:
	f0 = 18723644
	goto eh
ea:
	dO = 0
	goto ed
eb:
	f1 = ci
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f1+20)))
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(dN))))
	if mQ&8220 != 0 {
		f1 = dN
		goto ei
	}
	f2 = dN
	goto ec
b3:
	m.StepsLeft = b - 1
	Fn3986(m, cj, 16966538, c)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		g = cj
		h = dP
		i = H
		j = dM
		k = K
		l = L
		n = x
		o = E
		p = y
		q = z
		r = A
		s = 5
		goto a
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	f7 = dQ
	f8 = f5
	goto b8
ca:
	mX = *(*int32)(unsafe.Add(a, uint32(F&-65536)))
	mY = *(*int32)(unsafe.Add(a, uint32(mX+36)))
	ck = base.B2i32(au != mY)
	goto cb
cc:
	if ck != 0 {
		hS = ck
		hT = F
		hU = H
		hV = dR
		hW = K
		hX = au
		hY = x
		hZ = E
		h0 = y
		h1 = z
		h2 = A
		goto dx
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(F)))
	av = m0
	ga = H
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = av | 128
	if av != dS {
		goto ek
	}
	gb = ga
	gc = dS
el:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gd
	m2 = *(*int32)(unsafe.Add(a, _consts[26]))
	dT = gd
	dU = gb
	cm = m2
	aw = gc
	goto cd
ek:
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if bc == av {
		goto em
	}
	cl = bc
en:
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	m1 = base.B2i32(av != bc)
	if av != bc {
		av = bc
		ga = cl
		goto ej
	}
	gb = cl
	gc = m1
	goto el
em:
	cl = dS
	goto en
ce:
	if cm != 0 {
		ax = dT
		goto ck
	}
	cn = c + 60
	goto cf
cg:
	bd = 0
	m5 = m.G1
	if m5 == 2 {
		goto eo
	}
	cp = cn
	ge = bd
	gf = bd
	gg = bd
ep:
	ne = m.G1
	if ne == 2 {
		goto eq
	}
	gh = bd
er:
	nl = m.G1
	if nl == 0 {
		goto es
	}
	gn = bd
	cr = ge
	gp = gf
	cs = gg
et:
	np = m.G1
	if np == 0 {
		goto eu
	}
	dX = gp
ev:
	ns = m.G1
	gw = 0
	if base.B2i32(ns == gw)|base.B2i32(gh == gw) != 0 {
		goto ew
	}
B:
	nu = m.G1
	if nu == 0 {
		goto ex
	}
C:
	nE = m.G1
	if nE == 1 {
		g = cn
		h = F
		i = dU
		j = cm
		k = aw
		l = au
		n = x
		o = E
		p = y
		q = z
		r = A
		s = 6
		goto a
	}
	goto ch
eo:
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 - 16
	m9 = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(m9)))
	na = *(*int32)(unsafe.Add(a, uint32(co)))
	nb = *(*int32)(unsafe.Add(a, uint32(co)+4))
	nc = *(*int32)(unsafe.Add(a, uint32(co)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = na
	ge = nd
	gf = nb
	gg = nc
	goto ep
ey:
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = 0
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 4
	nA = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cp
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = cr
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 16
	goto C
eq:
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh - 4
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	gh = nk
	goto er
es:
	nm = m.G0
	dV = nm - 16
	m.G0 = dV
	gi = *(*int32)(unsafe.Add(a, _consts[27]))
	gj = *(*int32)(unsafe.Add(a, _consts[26]))
	if gj != 0 {
		cq = gj
		goto D
	}
	gk = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(dV)+8)) = gk
	gl = 0
	gm = *(*int32)(unsafe.Add(a, uint32(gk+28)))
	if gm == gl {
		cq = gl
		goto D
	}
	nn = *(*int32)(unsafe.Add(a, uint32(gm+12)))
	cq = nn
D:
	no = *(*int32)(unsafe.Add(a, uint32(gi+44)))
	gn = base.B2i32(cq != no)
	cr = dV
	gp = cq
	cs = gi
	goto et
eu:
	if gn == 0 {
		goto ez
	}
	gs = *(*int32)(unsafe.Add(a, _consts[26]))
	if gs != 0 {
		dW = gs
		goto E
	}
	gt = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = gt
	gu = 0
	gv = *(*int32)(unsafe.Add(a, uint32(gt+28)))
	if gv == gu {
		dW = gu
		goto E
	}
	nr = *(*int32)(unsafe.Add(a, uint32(gv+12)))
	dW = nr
E:
	dX = dW
	goto ev
ez:
	gq = cs + 48
	nq = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = nq + 1
	*(*int32)(unsafe.Add(a, uint32(gq))) = gr
	*(*int32)(unsafe.Add(a, uint32(cp))) = gr
	goto B
ew:
	m.StepsLeft = b - 1
	Fn9079(m, dX, cs, cp)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		goto ey
	}
	goto B
ex:
	m.G0 = cr + 16
	goto C
ci:
	nG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gx = nG
	goto cj
cl:
	gy = au + 556
	nI = *(*int32)(unsafe.Add(a, uint32(gy)))
	ac = c + 56
	ay = gy
	cu = nI
	goto cm
cn:
	m.StepsLeft = b - 1
	nK = Fn7457(m, cu, F, ac)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == 1 {
		g = ax
		h = F
		i = ac
		j = ay
		k = aw
		l = cu
		n = x
		o = E
		p = y
		q = z
		r = A
		s = 7
		goto a
	}
	dY = nK
	goto co
cp:
	az = dY
	goto cq
cr:
	if az != 0 {
		bt = ax
		ag = F
		bu = ac
		bv = ay
		er = aw
		es = az
		bw = x
		bx = E
		by = y
		bz = z
		bA = A
		goto c7
	}
	nO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	t = nO
	goto cs
ct:
	dZ = 0
	nQ = m.G1
	if nQ == 2 {
		goto eA
	}
	V = t
	gz = dZ
	gA = dZ
eB:
	nY = m.G1
	if nY == 2 {
		goto eC
	}
	d1 = dZ
eD:
	n5 = m.G1
	if n5 == 0 {
		goto eE
	}
	cv = gz
	aA = gA
eF:
	n8 = m.G1
	gD = 0
	if base.B2i32(n8 == gD)|base.B2i32(d1 == gD) != 0 {
		goto eG
	}
	N = cv
eH:
	ob = m.G1
	if ob == 0 {
		goto eI
	}
	d2 = V
eJ:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(d1 == 1) != 0 {
		goto eK
	}
eL:
	og = m.G1
	if og == 0 {
		goto eM
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	oq = m.G1
	if oq == 1 {
		g = ax
		h = F
		i = ac
		j = ay
		k = aw
		l = az
		n = x
		o = t
		p = y
		q = z
		r = A
		s = 8
		goto a
	}
	u = d4
	goto cu
eA:
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT - 12
	nU = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(nU)))
	nV = *(*int32)(unsafe.Add(a, uint32(d0)))
	nW = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	nX = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	V = nV
	gz = nX
	gA = nW
	goto eB
F:
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = gJ
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + 4
	om = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = gH
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = gI
	*(*int32)(unsafe.Add(a, uint32(d3)+8)) = aA
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + 12
	d4 = 0
	goto n
eC:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	d1 = n4
	goto eD
eE:
	gB = *(*int32)(unsafe.Add(a, uint32(V)))
	if gB&8192 != 0 {
		goto eN
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	gC = n6
eO:
	n7 = *(*int32)(unsafe.Add(a, _consts[21]))
	cv = n7
	aA = gC
	goto eF
eN:
	gC = int32(uint32(gB)>>15) & 127
	goto eO
eG:
	m.StepsLeft = b - 1
	n9 = Fn3056(m, cv, aA)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		gH = V
		gI = cv
		gJ = 0
		goto F
	}
	N = n9
	goto eH
eI:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if oc&32 != 0 {
		goto eP
	}
	od = *(*int32)(unsafe.Add(a, uint32(V+20)))
	gE = od
eQ:
	d2 = gE
	goto eJ
eP:
	gE = V + 12
	goto eQ
eK:
	m.StepsLeft = b - 1
	Fn3060(m, N, 0, aA, d2, N)
	a = m.M
	b = m.StepsLeft
	gF = 1
	of = m.G1
	if of == gF {
		gH = d2
		gI = N
		gJ = gF
		goto F
	}
	goto eL
eM:
	gG = *(*int32)(unsafe.Add(a, uint32(N)))
	if gG&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(N+12))) = aA
		d4 = N
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gG&-4161537 | aA<<15
	d4 = N
	goto n
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ax
	os = *(*int32)(unsafe.Add(a, _consts[26]))
	if os == 0 {
		goto eR
	}
eS:
	gL = *(*int32)(unsafe.Add(a, uint32(t)))
	if gL&8192 != 0 {
		goto eT
	}
	ox = *(*int32)(unsafe.Add(a, uint32(t+12)))
	d6 = ox
eU:
	cx = base.B2i32(d6 <= 0)
	d7 = d6
	goto cw
eR:
	cw = *(*int32)(unsafe.Add(a, _consts[27]))
	ot = *(*int32)(unsafe.Add(a, uint32(cw+184)))
	ou = *(*int32)(unsafe.Add(a, uint32(cw+44)))
	if ot == ou {
	}
	d5 = cw + 48
	ov = *(*int32)(unsafe.Add(a, uint32(d5)))
	gK = ov - 1
	*(*int32)(unsafe.Add(a, uint32(d5))) = gK
	*(*int32)(unsafe.Add(a, uint32(c+60))) = gK
	ow = *(*int32)(unsafe.Add(a, uint32(d5)))
	if ow == 0 {
		goto eV
	}
eW:
	goto eS
eV:
	*(*int32)(unsafe.Add(a, uint32(cw+44))) = 0
	goto eW
eT:
	d6 = int32(uint32(gL)>>15) & 127
	goto eU
cx:
	if cx != 0 {
		hn = cx
		ho = d7
		bl = ac
		bm = ay
		bn = az
		bo = x
		bp = y
		bq = z
		br = A
		goto cS
	}
	d8 = 0
	gM = base.B2i32(d == d8)
	gN = gM
	gO = d8
	O = u + 12
	I = d + 16
	G = gM | base.B2i32(d&3 != d8)
	P = u + 20
	goto cy
cA:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if oA&32 != 0 {
		goto eX
	}
	oB = *(*int32)(unsafe.Add(a, uint32(P)))
	gQ = oB
eY:
	ea = *(*int32)(unsafe.Add(a, uint32(gQ+J)))
	if ea == d {
		eD = ea
		eE = Q
		eF = d9
		eG = J
		eH = u
		eI = O
		eJ = I
		eK = t
		eL = ad
		eM = G
		eN = P
		goto t
	}
	oC = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	f = ea
	cy = oC & 32
	goto cB
eX:
	gQ = O
	goto eY
cC:
	if cy != 0 {
		aB = cy
		ae = ad
		goto f
	}
	oE = base.B2i32(f == 0)
	if f == 0 {
		W = oE
		X = ad
		goto b
	}
	if f&3 == 0 {
		gS = *(*int32)(unsafe.Add(a, uint32(f+4)))
		oF = *(*int32)(unsafe.Add(a, _consts[56]))
		be = base.B2i32(gS != oF)
		bf = gS
		goto cD
	}
	cz = 0
	gR = base.B2i32(G|base.B2i32(f&1 == cz) == cz)
	if G|base.B2i32(f&1 == cz) == cz {
		aB = gR
		ae = ad
		goto f
	}
	W = gR
	X = ad
	goto b
cE:
	if be != 0 {
		g1 = be
		bg = bf
		goto cJ
	}
	if G != 0 {
		aB = be
		ae = bf
		goto f
	}
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	oH = base.B2i32(gT&31 != 5)
	if gT&31 != 5 {
		aB = oH
		ae = bf
		goto f
	}
	gU = 12
	cA = *(*int32)(unsafe.Add(a, uint32(f+gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(d+gU)))
	gW = base.B2i32(cA != gV)
	if cA != gV {
		W = gW
		X = cA
		goto b
	}
	eb = gW
	R = cA
	goto cF
cG:
	m.StepsLeft = b - 1
	oJ = Fn7632(m, f, d)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		g = f
		h = Q
		i = eb
		j = J
		k = u
		l = O
		n = I
		o = t
		p = R
		q = G
		r = P
		s = 9
		goto a
	}
	cB = oJ
	goto cH
cI:
	oM = base.B2i32(cB == 0)
	if cB == 0 {
		W = oM
		X = R
		goto b
	}
	gX = f + 16
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if oN&32 != 0 {
		goto eZ
	}
	ec = gX
e0:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if oP&32 != 0 {
		goto e1
	}
	cC = I
e2:
	if ec == cC {
		aD = f
		cZ = Q
		aE = cC
		aF = J
		aG = u
		aH = O
		aI = I
		aJ = t
		aK = R
		aL = G
		aM = P
		goto l
	}
	if R != 0 {
		goto e3
	}
e4:
	cD = 0
e5:
	if cD != 0 {
		W = cD
		X = R
		goto b
	}
	aD = f
	cZ = Q
	aE = cD
	aF = J
	aG = u
	aH = O
	aI = I
	aJ = t
	aK = R
	aL = G
	aM = P
	goto l
eZ:
	oO = *(*int32)(unsafe.Add(a, uint32(gX)))
	ec = oO
	goto e0
e1:
	oQ = *(*int32)(unsafe.Add(a, uint32(I)))
	cC = oQ
	goto e2
e3:
	ed = ec
	ee = cC
	gY = R
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	gZ = oR - oS
	if gZ != 0 {
		cD = gZ
		goto e5
	}
	ef = 1
	g0 = gY - ef
	if g0 != 0 {
		ed = ed + ef
		ee = ee + ef
		gY = g0
		goto e6
	}
	goto e4
cK:
	g2 = *(*int32)(unsafe.Add(a, _consts[79]))
	g3 = base.B2i32(bg == g2)
	if bg == g2 {
		W = g3
		X = bg
		goto b
	}
	g4 = g3
	goto cL
cM:
	cE = 0
	oV = m.G1
	if oV == 2 {
		goto e7
	}
	aC = f
	cF = d
	g5 = cE
	g6 = cE
	g7 = cE
e8:
	o5 = m.G1
	if o5 == 2 {
		goto e9
	}
	eg = cE
fa:
	pc = m.G1
	if pc == 0 {
		goto fb
	}
	bi = g5
	cG = g6
	cH = g7
fc:
	pe = m.G1
	g9 = 0
	if base.B2i32(pe == g9)|base.B2i32(eg == g9) != 0 {
		goto fd
	}
	bj = cG
fe:
	ph = m.G1
	if ph != 0 {
		goto ff
	}
	eh = base.B2i32(bj == 0)
fg:
	pi = m.G1
	if pi == 0 {
		goto fh
	}
	hb = bj
fi:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(eg == 1) != 0 {
		goto fj
	}
	ek = aC
fk:
	po = m.G1
	if po != 0 {
		goto fl
	}
	if ek&-3 != 0 {
		goto fm
	}
	hc = 0
fn:
	hd = hc
fo:
	he = hd
fp:
	pp = m.G1
	if pp == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	pz = m.G1
	if pz == 1 {
		g = f
		h = Q
		i = aB
		j = J
		k = u
		l = O
		n = I
		o = t
		p = ae
		q = G
		r = P
		s = 10
		goto a
	}
	cK = hi
	goto cN
e7:
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY - 20
	oZ = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	o1 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	o2 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	o3 = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	o4 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	aC = o0
	cF = o4
	g5 = o1
	g6 = o2
	g7 = o3
	goto e8
H:
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = hh
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 4
	pv = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aC
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = hf
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = hg
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py + 20
	hi = 0
	goto G
e9:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 4
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	eg = pb
	goto fa
fb:
	pd = m.G0
	af = pd - 32
	m.G0 = af
	g8 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = g8
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 303130
	bi = af
	cG = g8
	cH = af + 8
	goto fc
fd:
	m.StepsLeft = b - 1
	pf = Fn8617(m, cG, aC, 140, cH)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		hf = cG
		hg = cH
		hh = 0
		goto H
	}
	bj = pf
	goto fe
ff:
	eh = cH
	goto fg
fh:
	if eh != 0 {
		cJ = bj
		goto i
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	if ei == 0 {
		cJ = ei
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ei+8)))
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if pj&15 != 1 {
		cJ = cI
		goto i
	}
	pk = *(*int32)(unsafe.Add(a, uint32(cI+8)))
	if pk != 3399 {
		cJ = cI
		goto i
	}
	if aC == cF {
		goto fr
	}
	ha = 0
fs:
	he = ha
	goto fp
i:
	*(*int32)(unsafe.Add(a, uint32(bi))) = cF
	hb = cJ
	goto fi
fr:
	ha = 6
	goto fs
fj:
	ej = 1
	m.StepsLeft = b - 1
	pm = Fn8618(m, aC, 140, ej, bi)
	a = m.M
	b = m.StepsLeft
	pn = m.G1
	if pn == ej {
		hf = hb
		hg = eh
		hh = ej
		goto H
	}
	ek = pm
	goto fk
fl:
	hd = ek
	goto fo
fm:
	hc = 6
	goto fn
fq:
	m.G0 = bi + 32
	hi = he
	goto G
cO:
	hj = pA
	goto cP
cQ:
	hk = J + 4
	el = Q - 1
	if el != 0 {
		gP = f
		Q = el
		d9 = W
		J = hk
		ad = X
		goto cz
	}
	hl = el
	hm = hk
	goto cR
cT:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hp
	pD = *(*int32)(unsafe.Add(a, _consts[26]))
	cL = hp
	cM = pD
	goto cU
cV:
	if cM != 0 {
		cU = cL
		hJ = cM
		goto c1
	}
	cN = c + 60
	goto cW
cX:
	bs = 0
	pG = m.G1
	if pG == 2 {
		goto ft
	}
	cP = cN
	hq = bs
	hr = bs
	hs = bs
fu:
	pP = m.G1
	if pP == 2 {
		goto fv
	}
	ht = bs
fw:
	pW = m.G1
	if pW == 0 {
		goto fx
	}
	hz = bs
	cR = hq
	hA = hr
	cS = hs
fy:
	p0 = m.G1
	if p0 == 0 {
		goto fz
	}
	eo = hA
fA:
	p3 = m.G1
	hH = 0
	if base.B2i32(p3 == hH)|base.B2i32(ht == hH) != 0 {
		goto fB
	}
I:
	p5 = m.G1
	if p5 == 0 {
		goto fC
	}
J:
	qf = m.G1
	if qf == 1 {
		g = cL
		h = cN
		i = bl
		j = bm
		k = u
		l = bn
		n = bo
		o = t
		p = bp
		q = bq
		r = br
		s = 11
		goto a
	}
	goto cY
ft:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 16
	pK = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(pK)))
	pL = *(*int32)(unsafe.Add(a, uint32(cO)))
	pM = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	pO = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cP = pL
	hq = pO
	hr = pM
	hs = pN
	goto fu
fD:
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = 0
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 4
	qb = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cP
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = cR
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + 16
	goto J
fv:
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS - 4
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	ht = pV
	goto fw
fx:
	pX = m.G0
	em = pX - 16
	m.G0 = em
	hu = *(*int32)(unsafe.Add(a, _consts[27]))
	hv = *(*int32)(unsafe.Add(a, _consts[26]))
	if hv != 0 {
		cQ = hv
		goto K
	}
	hw = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(em)+8)) = hw
	hx = 0
	hy = *(*int32)(unsafe.Add(a, uint32(hw+28)))
	if hy == hx {
		cQ = hx
		goto K
	}
	pY = *(*int32)(unsafe.Add(a, uint32(hy+12)))
	cQ = pY
K:
	pZ = *(*int32)(unsafe.Add(a, uint32(hu+44)))
	hz = base.B2i32(cQ != pZ)
	cR = em
	hA = cQ
	cS = hu
	goto fy
fz:
	if hz == 0 {
		goto fE
	}
	hD = *(*int32)(unsafe.Add(a, _consts[26]))
	if hD != 0 {
		en = hD
		goto L
	}
	hE = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = hE
	hF = 0
	hG = *(*int32)(unsafe.Add(a, uint32(hE+28)))
	if hG == hF {
		en = hF
		goto L
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(hG+12)))
	en = p2
L:
	eo = en
	goto fA
fE:
	hB = cS + 48
	p1 = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = p1 + 1
	*(*int32)(unsafe.Add(a, uint32(hB))) = hC
	*(*int32)(unsafe.Add(a, uint32(cP))) = hC
	goto I
fB:
	m.StepsLeft = b - 1
	Fn9079(m, eo, cS, cP)
	a = m.M
	b = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		goto fD
	}
	goto I
fC:
	m.G0 = cR + 16
	goto J
cZ:
	qh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	hI = qh
	goto c0
c2:
	hK = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hK
	qj = *(*int32)(unsafe.Add(a, uint32(hK)))
	ep = qj
	goto c3
c4:
	m.StepsLeft = b - 1
	ql = Fn3070(m, t, d)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		g = cU
		h = ep
		i = bl
		j = bm
		k = u
		l = bn
		n = bo
		o = t
		p = bp
		q = bq
		r = br
		s = 12
		goto a
	}
	eq = ql
	goto c5
c8:
	m.StepsLeft = b - 1
	qp = Fn4474(m, ag)
	a = m.M
	b = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		g = bt
		h = ag
		i = bu
		j = bv
		k = er
		l = es
		n = bw
		o = bx
		p = by
		q = bz
		r = bA
		s = 13
		goto a
	}
	cV = qp
	goto c9
da:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cV
	bB = c + 32
	goto db
dc:
	m.StepsLeft = b - 1
	qt = Fn3058(m, 2, bB)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == 1 {
		g = bt
		h = ag
		i = bu
		j = bv
		k = cV
		l = bB
		n = bw
		o = bx
		p = by
		q = bz
		r = bA
		s = 14
		goto a
	}
	ah = qt
	goto dd
de:
	if ah == 0 {
		goto M
	}
	if ah&3 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = 0
M:
	qw = *(*int32)(unsafe.Add(a, uint32(bv)))
	cW = qw
	goto df
dg:
	m.StepsLeft = b - 1
	Fn7464(m, cW, ag, ah)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		g = bt
		h = ag
		i = bu
		j = cW
		k = ah
		l = bB
		n = bw
		o = bx
		p = by
		q = bz
		r = bA
		s = 15
		goto a
	}
	goto dh
di:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cX
	hM = *(*int32)(unsafe.Add(a, _consts[26]))
	if hM != 0 {
		eD = cX
		eE = hM
		eF = et
		eG = eu
		eH = ev
		eI = ew
		eJ = ex
		eK = ey
		eL = ez
		eM = eA
		eN = eB
		goto t
	}
	hN = c + 60
	cY = *(*int32)(unsafe.Add(a, _consts[27]))
	qA = *(*int32)(unsafe.Add(a, uint32(cY+184)))
	qB = *(*int32)(unsafe.Add(a, uint32(cY+44)))
	if qA == qB {
	}
	eC = cY + 48
	qC = *(*int32)(unsafe.Add(a, uint32(eC)))
	hO = qC - 1
	*(*int32)(unsafe.Add(a, uint32(eC))) = hO
	*(*int32)(unsafe.Add(a, uint32(hN))) = hO
	qD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if qD == 0 {
		goto fF
	}
fG:
	hP = hN
	goto dj
fF:
	*(*int32)(unsafe.Add(a, uint32(cY+44))) = 0
	goto fG
dk:
	hQ = eD
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	c0 = c + 16
	goto dn
do:
	m.StepsLeft = b - 1
	qH = Fn3058(m, 2, c0)
	a = m.M
	b = m.StepsLeft
	qI = m.G1
	if qI == 1 {
		g = aD
		h = c0
		i = aE
		j = aF
		k = aG
		l = aH
		n = aI
		o = aJ
		p = aK
		q = aL
		r = aM
		s = 16
		goto a
	}
	Y = qH
	goto dp
dq:
	c1 = c0
	goto dr
ds:
	if c1 != 0 {
		c2 = c1
		goto m
	}
	hR = Y & 3
	if hR != 0 {
		c2 = hR
		goto m
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	eO = qL & 8
	if eO != 0 {
		c2 = eO
		goto m
	}
	eP = eO
	goto dt
du:
	m.StepsLeft = b - 1
	Fn8424(m, Y)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		g = Y
		h = eP
		i = aE
		j = aF
		k = aG
		l = aH
		n = aI
		o = aJ
		p = aK
		q = aL
		r = aM
		s = 17
		goto a
	}
	goto dv
dw:
	m.G0 = c - -64
	h3 = ap
	h4 = aq
	h5 = ar
	h6 = Y
	goto u
dy:
	qQ = *(*int32)(unsafe.Add(a, _consts[80]))
	eQ = qQ
	goto dz
dA:
	m.StepsLeft = b - 1
	Fn3986(m, eQ, 16821346, 0)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		g = hS
		h = eQ
		i = hU
		j = hV
		k = hW
		l = hX
		n = hY
		o = hZ
		p = h0
		q = h1
		r = h2
		s = 18
		goto a
	}
	goto dB
dC:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b
	return h7
}
func Fn5464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, dD, dE, dF, dG, dH, i, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, d, ar, R, D, h, H, j, F int32
	var g, n, b7, b8, b9, ca, a7, cb, cc, dZ, d0, d1, d2, d3, d4, d5 int32
	var o, d6, d7, cd, as, d8, d9, ea, ce, cf, eb, cg, a8, at, au, b int32
	var a9, ba, k, av, ec, ch, ed, ee, e, ef, bb, eg, ci, cj, ck, cl int32
	var eh, cm, ei, ej, bc, aw, bd, be, ax, ek, el, cn, em, f, en, eo int32
	var co, cp, bf, ep, eq, cq, cr, bg, ay, az, er, es, et, bh, cs, ct int32
	var eu, ev, cu, cv, ew, bi, aA, ex, cw, ey, L, bj, ez, aa, eA, bk int32
	var ab, eB, eC, bl, eD, cx, eE, cy, aB, ac, S, bm, eF, eG, eH, aC int32
	var eI, bn, T, U, p, q, eJ, bo, cz, cA, aD, ad, eK, ae, eL, eM int32
	var eN, bp, eO, eP, cB, cC, eQ, cD, eR, cE, cF, bq, aE, eS, cG, eT int32
	var eU, af, eV, cH, cI, cJ, br, bs, eW, eX, aF, eY, eZ, cK, aG, aH int32
	var e0, V, e1, e2, e3, ag, cL, e4, N, cM, e5, e6, r, aI, ah, I int32
	var cN, cO, bt, bu, e7, cP, bv, bw, ai, aj, cQ, e8, cR, cS, cT, aJ int32
	var bx, by, bz, cU, bA, cV, aK, e9, cW, aL, bB, aM, aN, fa, aO, bC int32
	var cX, fb, cY, fc, O, ak, W, bD, bE, fd, cZ, aP, aQ, aR, bF, bG int32
	var fe, ff, aS, al, am, aT, K, fg, fh, fi, bH, aU, bI, fj, fk, fl int32
	var E, fm, fn, c0, c1, c2, bJ, fo, c3, bK, bL, bM, fp, c4, fq, fr int32
	var P, fs, c5, aV, ft, bN, bO, bP, fu, c6, c7, fv, fw, an, fx, bQ int32
	var c8, c9, da, bR, bS, aW, aX, aY, fy, ao, fz, bT, bU, fA, fB, db int32
	var dc, dd, de, df, aZ, a0, a1, G, X, Q, Y, fC, fD, bV, fE, bW int32
	var bX, dg, dh, a2, Z, a3, a4, fF, ap, fG, fH, fI, bY, fJ, fK, di int32
	var fL, fM, dj, a5, fN, dk, fO, fP, aq, fQ, bZ, dl, dm, dn, b0, b1 int32
	var b2, fR, fS, b3, fT, fU, do, a6, fV, fW, dp, fX, fY, dq, dr, fZ int32
	var ds, b4, b5, b6, f0, dt, f1, f2, du, dv, dw, f3, f4, f5, dx, dy int32
	var s, t, u, v, w, x, y, z, A, B, C, f6, f7, f8, f9, ga int32
	var gb, l, gc, gd, ge int32
	var dz, dA, dB, gf, gg, dC, gh, gi int64
	_ = fa
	J = 0
	dD = m.G1
	if dD == 2 {
		goto n
	}
	d = l0
	ar = l1
	R = l2
	D = l3
	h = l4
	H = l5
	j = l6
	F = l7
	g = l8
	n = l9
	b7 = J
	b8 = J
	b9 = J
	ca = J
	a7 = J
	cb = J
	cc = J
o:
	dZ = m.G1
	if dZ == 2 {
		goto p
	}
	o = J
q:
	d6 = m.G1
	if d6 == 0 {
		goto r
	}
	at = ar
	au = b7
	b = b8
	a9 = b9
	ba = ca
	k = cb
	av = cc
s:
	ec = m.G1
	ch = 0
	if base.B2i32(ec == ch)|base.B2i32(o == ch) != 0 {
		goto t
	}
	e = ba
u:
	ef = m.G1
	if ef == 0 {
		goto v
	}
	aw = at
	bd = au
	be = a9
	ax = a7
w:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	f = aw
y:
	en = m.G1
	if en == 0 {
		goto z
	}
	bg = bd
	ay = be
	az = ax
A:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
C:
	et = m.G1
	if et == 0 {
		goto D
	}
	bi = bg
	aA = ay
E:
	ex = m.G1
	if ex == 0 {
		goto F
	}
	L = aA
	bj = az
G:
	ez = m.G1
	if ez == 0 {
		goto H
	}
	aB = D
	ac = bi
	S = L
	bm = bj
I:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	aC = bm
K:
	eI = m.G1
	if eI == 0 {
		goto L
	}
	T = aB
	U = ac
	p = S
	q = aC
b:
	eJ = m.G1
	if eJ == 0 {
		goto M
	}
	aD = T
	ad = U
N:
	eK = m.G1
	if eK == 0 {
		goto O
	}
	ae = aD
P:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(o == 4) != 0 {
		goto Q
	}
R:
	eN = m.G1
	if eN == 0 {
		br = ae
		bs = ad
		goto i
	}
	bp = ae
S:
	eO = m.G1
	if eO == 0 {
		goto T
	}
	bq = bp
	aE = ad
U:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(o == 5) != 0 {
		goto V
	}
	af = aE
W:
	eV = m.G1
	if eV == 0 {
		goto X
	}
	cJ = bq
Y:
	br = cJ
	bs = af
i:
	eW = m.G1
	if eW == 0 {
		goto Z
	}
	aF = br
aa:
	eY = m.G1
	if eY == 0 {
		goto ab
	}
	aG = aF
	aH = bs
ac:
	e0 = m.G1
	if e0 == 0 {
		goto ad
	}
	aP = aG
	aQ = h
	aR = j
	bF = aH
	bG = p
ae:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(o == 6) != 0 {
		goto af
	}
ag:
	aS = aP
	al = aQ
	am = aR
	aT = bF
	K = bG
e:
	fg = m.G1
	if fg == 0 {
		goto ah
	}
	aU = aS
	bI = aT
ai:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(o == 7) != 0 {
		goto aj
	}
	E = bI
ak:
	fm = m.G1
	if fm == 0 {
		goto al
	}
	bK = aU
	bL = al
	bM = am
am:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(o == 8) != 0 {
		goto an
	}
	P = bL
ao:
	fs = m.G1
	if fs == 0 {
		goto ap
	}
	bO = bK
	bP = bM
aq:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(o == 9) != 0 {
		goto ar
	}
	an = P
as:
	fx = m.G1
	if fx == 0 {
		goto at
	}
	c9 = bO
	da = bP
au:
	bR = c9
	bS = an
	aW = da
	aX = E
	aY = K
j:
	fy = m.G1
	if fy == 0 {
		goto av
	}
	dc = bR
	dd = bS
	de = aW
	df = k
aw:
	aZ = dc
	a0 = dd
	a1 = de
	G = aX
	X = aY
	Q = q
	Y = df
f:
	fC = m.G1
	if fC == 0 {
		goto ax
	}
	bV = aZ
ay:
	fE = m.G1
	if fE == 0 {
		goto az
	}
	a2 = f
	Z = bV
	a3 = a0
	a4 = a1
aA:
	fF = m.G1
	if fF == 0 {
		goto aB
	}
	ap = a2
aC:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(o == 10) != 0 {
		goto aD
	}
aE:
	fI = m.G1
	if fI == 0 {
		b0 = ap
		b1 = Z
		b2 = g
		goto k
	}
	bY = ap
aF:
	fJ = m.G1
	if fJ == 0 {
		goto aG
	}
	a5 = bY
aH:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(o == 11) != 0 {
		goto aI
	}
	aq = a5
aJ:
	fQ = m.G1
	if fQ == 0 {
		goto aK
	}
	dm = Z
	dn = g
aL:
	b0 = aq
	b1 = dm
	b2 = dn
k:
	fR = m.G1
	if fR == 0 {
		goto aM
	}
	b3 = b0
aN:
	fT = m.G1
	if fT == 0 {
		goto aO
	}
	b4 = b3
	b5 = b1
	b6 = a3
aP:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(o == 12) != 0 {
		goto aQ
	}
c:
	f2 = m.G1
	if f2 == 0 {
		goto aR
	}
g:
	f5 = m.G1
	if f5 == 0 {
		goto aS
	}
aT:
	m.StepsLeft = c
	return
n:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 68
	dH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(i)))
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	dR = *(*int32)(unsafe.Add(a, uint32(i)+40))
	dS = *(*int32)(unsafe.Add(a, uint32(i)+44))
	dT = *(*int32)(unsafe.Add(a, uint32(i)+48))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+52))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+56))
	dW = *(*int32)(unsafe.Add(a, uint32(i)+60))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+64))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = dI
	ar = dY
	R = dJ
	D = dK
	h = dL
	H = dM
	j = dN
	F = dO
	g = dP
	n = dQ
	b7 = dR
	b8 = dS
	b9 = dT
	ca = dU
	a7 = dV
	cb = dW
	cc = dX
	goto o
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = C
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = av
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 68
	m.StepsLeft = c
	return
p:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	o = d5
	goto q
r:
	d7 = m.G0
	cd = d7 - 80
	m.G0 = cd
	as = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ce = base.B2i32(ea&16 == as)
	if ce == as {
		goto aU
	}
	cg = ce
	a8 = as
aV:
	at = a8 + 44
	au = as
	b = cd
	a9 = cg
	ba = a8
	k = d8
	av = d9
	goto s
aU:
	cf = d + 8
	eb = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = cf
	a8 = eb
	goto aV
t:
	m.StepsLeft = c - 1
	ed = Fn5411(m, at, 36)
	a = m.M
	c = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		s = at
		t = D
		u = h
		v = j
		w = g
		x = au
		y = a9
		z = ba
		A = a7
		B = k
		C = 0
		goto a
	}
	e = ed
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	bb = d + 8
	eg = *(*int32)(unsafe.Add(a, uint32(bb)))
	ci = eg + 68
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj + 1
	dz = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = dz
	ck = 16
	*(*int64)(unsafe.Add(a, uint32(e+ck))) = dz
	*(*int32)(unsafe.Add(a, uint32(e+12))) = cj
	cl = e + 32
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	cm = eh & 192
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(cm)
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ei&ck != 0 {
		goto aW
	}
	bc = au
aX:
	aw = bc + 44
	bd = bc
	be = cm
	ax = bb
	goto w
aW:
	ej = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = ej
	goto aX
x:
	m.StepsLeft = c - 1
	el = Fn5411(m, aw, 36)
	a = m.M
	c = m.StepsLeft
	cn = 1
	em = m.G1
	if em == cn {
		s = aw
		t = D
		u = h
		v = j
		w = g
		x = bd
		y = be
		z = e
		A = ax
		B = k
		C = cn
		goto a
	}
	f = el
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	eo = *(*int32)(unsafe.Add(a, uint32(ax)))
	co = eo + 68
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp + 1
	dA = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+24))) = dA
	*(*int64)(unsafe.Add(a, uint32(f+16))) = dA
	*(*int32)(unsafe.Add(a, uint32(f+12))) = cp
	bf = f + 32
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	eq = ep & 192
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(eq)
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cr = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cr
	bg = bf
	ay = cr
	az = cq
	goto A
B:
	m.StepsLeft = c - 1
	Fn5594(m, d, ay, j, e, f, n)
	a = m.M
	c = m.StepsLeft
	es = m.G1
	if es == 1 {
		s = f
		t = D
		u = h
		v = j
		w = g
		x = bg
		y = ay
		z = e
		A = az
		B = k
		C = 2
		goto a
	}
	goto C
D:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bh != 0 {
		goto aY
	}
	cv = bh
aZ:
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dB
	ew = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bi = cv
	aA = ew
	goto E
aY:
	cs = F + 12
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct+4))) = bh
	eu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(cs))) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cu = ev + 8
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct
	cv = cu
	goto aZ
F:
	if aA != 0 {
		cw = 0
		ey = *(*int32)(unsafe.Add(a, uint32(f+28)))
		L = base.B2i32(ey == cw)
		bj = cw
		goto G
	}
	aZ = D
	a0 = h
	a1 = j
	G = 0
	X = aA
	Q = az
	Y = k
	goto f
H:
	if L != 0 {
		T = D
		U = bi
		p = L
		q = bj
		goto b
	}
	aa = 0
	eA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(eA+80)))
	if bk == aa {
		T = D
		U = bk
		p = L
		q = aa
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	if ab == 0 {
		T = D
		U = ab
		p = L
		q = aa
		goto b
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if eB&32 != 0 {
		goto a0
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	bl = eC
a1:
	eD = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if eD == 0 {
		T = D
		U = bl
		p = L
		q = aa
		goto b
	}
	cx = b + 48
	m.StepsLeft = c - 1
	Fn5489(m, cx, n, D)
	a = m.M
	c = m.StepsLeft
	eE = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if R == 68 {
		goto a2
	}
	cy = 16802626
a3:
	aB = cy
	ac = eE
	S = cx
	bm = aa
	goto I
a0:
	bl = ab + 12
	goto a1
a2:
	cy = 16863313
	goto a3
J:
	m.StepsLeft = c - 1
	eG = Fn5517(m, d, ac, S, aB)
	a = m.M
	c = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		s = f
		t = aB
		u = h
		v = j
		w = g
		x = ac
		y = S
		z = e
		A = bm
		B = k
		C = 3
		goto a
	}
	aC = eG
	goto K
L:
	bn = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if bn != 0 {
		T = bn
		U = ac
		p = S
		q = aC
		goto b
	}
	aZ = bn
	a0 = h
	a1 = j
	G = 0
	X = S
	Q = aC
	Y = k
	goto f
M:
	bo = F + 12
	cz = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = cz
	*(*int32)(unsafe.Add(a, uint32(bo))) = e
	*(*int32)(unsafe.Add(a, uint32(cz+4))) = e
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	aD = base.B2i32(h == cA)
	ad = bo
	goto N
O:
	if aD != 0 {
		bp = aD
		goto S
	}
	ae = b + 32
	goto P
Q:
	m.StepsLeft = c - 1
	Fn5437(m, d, h, ae, g, n)
	a = m.M
	c = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		s = f
		t = ae
		u = h
		v = j
		w = g
		x = ad
		y = p
		z = e
		A = q
		B = k
		C = 4
		goto a
	}
	goto R
T:
	if g != 0 {
		br = bp
		bs = ad
		goto i
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cB = eP - -64
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if cC != 0 {
		goto a4
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cD = eQ + 36
	eR = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = cD
	cF = eR
a5:
	bq = cE
	aE = cF
	goto U
a4:
	cE = cB
	cF = cC
	goto a5
V:
	cG = 0
	m.StepsLeft = c - 1
	eT = Fn5407(m, d, aE, -1, 14, cG, cG)
	a = m.M
	c = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		s = f
		t = bq
		u = h
		v = j
		w = g
		x = aE
		y = p
		z = e
		A = q
		B = k
		C = 5
		goto a
	}
	af = eT
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(af+8))) = cH
	cI = cH + 4
	*(*int32)(unsafe.Add(a, uint32(cI))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	cJ = cI
	goto Y
Z:
	eX = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aF = eX
	goto aa
ab:
	if aF != 0 {
		eZ = *(*int32)(unsafe.Add(a, uint32(d+4)))
		cK = *(*int32)(unsafe.Add(a, uint32(eZ+80)))
		aG = base.B2i32(cK == 0)
		aH = cK
		goto ac
	}
	bR = aF
	bS = h
	aW = j
	aX = 0
	aY = p
	goto j
ad:
	if aG != 0 {
		aS = aG
		al = h
		am = j
		aT = aH
		K = p
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	e1 = base.B2i32(V == 0)
	if V == 0 {
		aS = e1
		al = h
		am = j
		aT = V
		K = p
		goto e
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if e2&32 != 0 {
		goto a6
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(V+20)))
	ag = e3
a7:
	cL = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	e4 = base.B2i32(cL == 0)
	if cL == 0 {
		aS = e4
		al = h
		am = j
		aT = ag
		K = p
		goto e
	}
	if h != 0 {
		goto a8
	}
	if R == 68 {
		goto a9
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gg
	bD = ag
	bE = p
l:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if R == 68 {
		goto ba
	}
	cZ = 16872444
bb:
	aP = cZ
	aQ = fd
	aR = b + 16
	bF = bD
	bG = bE
	goto ae
a6:
	ag = V + 12
	goto a7
a8:
	m.StepsLeft = c - 1
	Fn5489(m, b+16, n, h)
	a = m.M
	c = m.StepsLeft
	bD = ag
	bE = p
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	bD = O
	bE = ak
	goto l
h:
	cV = 8
	aK = b + cV
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	cW = *(*int32)(unsafe.Add(a, uint32(aI+cV)))
	aL = 0
	bB = e9 - 1
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = int32(uint32(bB-aL)>>1) + aL
	aN = *(*int32)(unsafe.Add(a, uint32(cW+aM<<2)))
	if r == aN {
		goto bd
	}
	fa = base.B2i32(uint32(aN) < uint32(r))
	if uint32(aN) < uint32(r) {
		goto be
	}
	aO = aL
bf:
	if uint32(aN) < uint32(r) {
		goto bg
	}
	bC = aM - 1
bh:
	if uint32(aO) <= uint32(bC) {
		aL = aO
		bB = bC
		goto bc
	}
	cX = aO - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cX + N
	fb = *(*int32)(unsafe.Add(a, uint32(cW+cX<<2)))
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = r - fb
bi:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(n+112))) = cY - N
	fc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = cY
	ak = bA
	W = fc
	goto d
bj:
	cT = I - 8
	if uint32(I) < uint32(cT) {
		goto bk
	}
	aJ = cT
bl:
	bx = cN - 4
	by = I
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(by) <= uint32(aJ) {
		bA = aJ
		goto h
	}
	bz = by - 1
	cU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(r) < uint32(cU) {
		bx = bx - 4
		by = bz
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(n+112))) = bz
	O = N + bz
	ak = aJ
	W = r - cU
	goto d
a9:
	N = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	cM = 8
	e5 = *(*int32)(unsafe.Add(a, uint32(j+cM)))
	e6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	r = e5 + e6
	aI = *(*int32)(unsafe.Add(a, uint32(n+60)))
	ah = *(*int32)(unsafe.Add(a, uint32(aI+cM)))
	I = *(*int32)(unsafe.Add(a, uint32(n+112)))
	cN = ah + I<<2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if uint32(r) < uint32(cO) {
		goto bj
	}
	bt = I + 1
	bu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(bt) < uint32(bu) {
		goto bn
	}
bo:
	O = N + I
	ak = ah
	W = r - cO
	goto d
bp:
	cP = I + 9
	if uint32(cP) < uint32(bu) {
		goto bq
	}
	bv = bu
br:
	if uint32(bv) <= uint32(bt) {
		bA = ah
		goto h
	}
	bw = ah + I<<2
	ai = I
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aj = bw + 4
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(r) < uint32(cQ) {
		goto bt
	}
	if cQ == r {
		goto bu
	}
	cS = ai + 1
	if bv-1 != cS {
		bw = aj
		ai = cS
		goto bs
	}
	bA = aj
	goto h
bn:
	e7 = *(*int32)(unsafe.Add(a, uint32(bt<<2+ah)))
	if uint32(e7) <= uint32(r) {
		goto bp
	}
	goto bo
bq:
	bv = cP
	goto br
bt:
	*(*int32)(unsafe.Add(a, uint32(n+112))) = ai
	e8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	O = N + ai
	ak = aj
	W = r - e8
	goto d
bu:
	cR = ai + 1
	*(*int32)(unsafe.Add(a, uint32(n+112))) = cR
	O = N + cR
	ak = aj
	W = 0
	goto d
bk:
	aJ = 0
	goto bl
bd:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = N + aM
	goto bi
be:
	aO = aM + 1
	goto bf
bg:
	bC = bB
	goto bh
ba:
	cZ = 16846696
	goto bb
af:
	m.StepsLeft = c - 1
	Fn5518(m, d, F, aR, aQ, 0, aP, q)
	a = m.M
	c = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		s = f
		t = aP
		u = aQ
		v = aR
		w = g
		x = bF
		y = bG
		z = e
		A = q
		B = k
		C = 6
		goto a
	}
	goto ag
ah:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if fh&16 != 0 {
		goto bv
	}
	bH = 0
bw:
	aU = bH + 44
	bI = bH
	goto ai
bv:
	fi = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bH = fi
	goto bw
aj:
	m.StepsLeft = c - 1
	fk = Fn5411(m, aU, 36)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		s = f
		t = aU
		u = al
		v = am
		w = g
		x = bI
		y = K
		z = e
		A = q
		B = k
		C = 7
		goto a
	}
	E = fk
	goto ak
al:
	*(*int64)(unsafe.Add(a, uint32(E))) = 1
	fn = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c0 = fn + 68
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2
	dC = 4294967295
	*(*int64)(unsafe.Add(a, uint32(E+24))) = dC
	*(*int64)(unsafe.Add(a, uint32(E+16))) = dC
	*(*int32)(unsafe.Add(a, uint32(E+12))) = c1
	bJ = E + 32
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	c3 = fo & 192
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	bK = c3
	bL = bJ
	bM = c2
	goto am
an:
	c4 = 1
	m.StepsLeft = c - 1
	fq = Fn5410(m, d, av, k, 23, c4, b)
	a = m.M
	c = m.StepsLeft
	fr = m.G1
	if fr == c4 {
		s = f
		t = bK
		u = bL
		v = bM
		w = g
		x = E
		y = K
		z = e
		A = q
		B = k
		C = 8
		goto a
	}
	P = fq
	goto ao
ap:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = c5
	*(*int32)(unsafe.Add(a, uint32(c5+4))) = P
	aV = E + 28
	ft = *(*int32)(unsafe.Add(a, uint32(aV)))
	bN = ft + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	if g != 0 {
		bR = bN
		bS = P
		aW = aV
		aX = E
		aY = K
		goto j
	}
	bO = bN
	bP = aV
	goto aq
ar:
	c6 = 9
	c7 = 0
	m.StepsLeft = c - 1
	fv = Fn5407(m, d, av, k, c6, c7, c7)
	a = m.M
	c = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		s = f
		t = bO
		u = P
		v = bP
		w = g
		x = E
		y = K
		z = e
		A = q
		B = k
		C = c6
		goto a
	}
	an = fv
	goto as
at:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(an+8))) = bQ
	c8 = bQ + 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	c9 = c8
	da = bQ
	goto au
av:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fz = base.B2i32(ao == 0)
	if ao == 0 {
		aZ = fz
		a0 = ao
		a1 = aW
		G = aX
		X = aY
		Q = q
		Y = k
		goto f
	}
	bT = F + 12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU+4))) = ao
	fA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bT))) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	db = fB + 8
	*(*int32)(unsafe.Add(a, uint32(db))) = bU
	dc = db
	dd = ao
	de = bT
	df = bU
	goto aw
ax:
	fD = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bV = base.B2i32(fD == 0)
	goto ay
az:
	if bV != 0 {
		goto g
	}
	bW = F + 12
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bX
	*(*int32)(unsafe.Add(a, uint32(bW))) = f
	dg = bX + 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = f
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	a2 = base.B2i32(H == dh)
	Z = dg
	a3 = bW
	a4 = bX
	goto aA
aB:
	if a2 != 0 {
		bY = a2
		goto aF
	}
	ap = b + 32
	goto aC
aD:
	m.StepsLeft = c - 1
	Fn5437(m, d, H, ap, g, n)
	a = m.M
	c = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		s = ap
		t = Z
		u = a3
		v = a4
		w = g
		x = G
		y = X
		z = e
		A = Q
		B = Y
		C = 10
		goto a
	}
	goto aE
aG:
	if g != 0 {
		b0 = bY
		b1 = Z
		b2 = g
		goto k
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	di = *(*int32)(unsafe.Add(a, uint32(fK - -64)))
	if di != 0 {
		goto bx
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL+36)))
	dj = fM
by:
	a5 = dj
	goto aH
bx:
	dj = di
	goto by
aI:
	dk = 0
	m.StepsLeft = c - 1
	fO = Fn5407(m, d, a5, -1, 14, dk, dk)
	a = m.M
	c = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		s = a5
		t = Z
		u = a3
		v = a4
		w = g
		x = G
		y = X
		z = e
		A = Q
		B = Y
		C = 11
		goto a
	}
	aq = fO
	goto aJ
aK:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = bZ
	dl = bZ + 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	dm = dl
	dn = bZ
	goto aL
aM:
	fS = *(*int32)(unsafe.Add(a, uint32(e+28)))
	b3 = base.B2i32(fS == 0)
	goto aN
aO:
	if b3 != 0 {
		goto c
	}
	fU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	do = *(*int32)(unsafe.Add(a, uint32(fU+80)))
	if do == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(do+8)))
	if a6 == 0 {
		goto c
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	if fV&32 != 0 {
		goto bz
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	dp = fW
bA:
	fX = *(*int32)(unsafe.Add(a, uint32(dp+4)))
	if fX == 0 {
		goto c
	}
	if H == 0 {
		goto bB
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if fY == 47 {
		goto bC
	}
	m.StepsLeft = c - 1
	Fn5489(m, b+16, n, H)
	a = m.M
	c = m.StepsLeft
m:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if R == 68 {
		goto bD
	}
	ds = 16846696
bE:
	b4 = ds
	b5 = fZ
	b6 = b + 16
	goto aP
bz:
	dp = a6 + 12
	goto bA
bB:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gi
	goto m
bC:
	dq = *(*int32)(unsafe.Add(a, uint32(H+24)))
	if dq != 0 {
		goto bF
	}
	dr = H
bG:
	m.StepsLeft = c - 1
	Fn5489(m, b+16, n, dr)
	a = m.M
	c = m.StepsLeft
	goto m
bF:
	dr = dq
	goto bG
bD:
	ds = 16872444
	goto bE
aQ:
	dt = 1
	m.StepsLeft = c - 1
	Fn5518(m, d, F, b6, b5, dt, b4, Q)
	a = m.M
	c = m.StepsLeft
	f1 = m.G1
	if f1 == dt {
		s = b4
		t = b5
		u = b6
		v = a4
		w = b2
		x = G
		y = X
		z = e
		A = Q
		B = Y
		C = 12
		goto a
	}
	goto c
aR:
	du = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if du == 0 {
		goto g
	}
	dv = F + 12
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw+4))) = du
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dv))) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(f4+8))) = dw
	goto g
aS:
	if G != 0 {
		goto bH
	}
bI:
	m.G0 = b + 80
	goto aT
bH:
	dx = F + 12
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = dy
	*(*int32)(unsafe.Add(a, uint32(dx))) = G
	*(*int32)(unsafe.Add(a, uint32(dy+4))) = G
	goto bI
}
func Fn5484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ji, jj, jk, jl, jm, E, jn, jo, jp, jq, jr, js, jt, ju, jv int32
	var jw, jx, jy, w, aX, F, eO, eP, eQ, eR, eS, eT, eU, ac, P, jz int32
	var jA, jB, jC, jD, jE, jF, c, jG, jH, eV, eW, jI, eX, jJ, jK, t int32
	var av, Q, L, aw, C, N, jL, eY, eZ, jM, jN, jO, jP, ax, jQ, e0 int32
	var jR, jS, jT, jU, jV, e1, jW, jX, aY, e2, jY, cp, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, e3, j7, j8, cq, j9, e4, e5, e6, ka, kb, e7, kc int32
	var kd, ke, kf, kg, kh, e8, ki, kj, kk, e9, fa, kl, x, km, V, kn int32
	var aZ, ko, fb, kp, a0, R, kq, fc, kr, ks, kt, ku, kv, fd, kw, kx int32
	var a1, fe, ky, kz, kA, kB, kC, kD, kE, ff, kF, kG, cr, kH, fg, kI int32
	var kJ, fh, kK, kL, kM, kN, kO, kP, kQ, fi, kR, kS, kT, fj, kU, cs int32
	var kV, fk, a2, ct, kW, fl, fm, ay, ad, cu, fn, ae, fo, kX, kY, fp int32
	var cv, kZ, k0, k1, fq, k2, k3, a3, az, af, k4, fr, k5, k6, k7, k8 int32
	var k9, a4, la, lb, lc, ld, a5, cw, cx, fs, le, lf, lg, lh, li, lj int32
	var lk, ft, ll, lm, cy, ln, fu, lo, lp, fv, lq, lr, ls, lt, lu, lv int32
	var lw, a6, lx, ly, lz, fw, lA, a7, lB, lC, lD, fx, lE, fy, a8, a9 int32
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, lF, fK, fL, fM, cz int32
	var cA, cB, fN, r, s, lG, lH, fO, cC, ba, q, lI, fP, S, fQ, fR int32
	var fS, fT, lJ, bb, aA, fU, lK, fV, bc, cD, bd, be, lL, bf, cE, fW int32
	var lM, lN, fX, lO, fY, lP, bg, W, aB, X, lQ, aC, lR, cF, lS, lT int32
	var lU, lV, lW, ag, lX, lY, lZ, l3, l4, l5, aD, fZ, bh, bi, bj, cG int32
	var l6, l7, l8, l9, ma, mb, mc, cH, md, me, f0, f1, mf, f2, f3, f4 int32
	var f5, mg, cI, mh, ah, f6, mi, mj, f7, mk, ml, cJ, mm, mn, mo, cK int32
	var cL, cM, mp, mq, mr, ms, mt, mu, bk, mv, mw, mx, my, cN, cO, cP int32
	var cQ, mz, mA, mB, mC, mD, mE, mF, mG, f8, f9, mH, mI, mJ, mK, mL int32
	var mM, mN, mO, mP, bl, mQ, mR, mS, ga, mT, mU, gb, gc, gd, ge, gf int32
	var mV, mW, mX, mY, mZ, m0, ai, m1, m2, m3, m4, m5, gg, m6, bm, m7 int32
	var cR, m8, m9, na, nb, nc, aj, nd, ne, nf, ng, nh, ni, aE, gh, bn int32
	var bo, bp, cS, nj, nk, nl, nm, nn, no, np, cT, nq, nr, gi, gj, ns int32
	var gk, gl, gm, gn, nt, cU, nu, ak, gp, nv, nw, gq, nx, ny, cV, nz int32
	var nA, nB, cW, cX, cY, nC, nD, nE, nF, nG, nH, bq, nI, nJ, nK, nL int32
	var cZ, c0, c1, c2, nM, nN, nO, nP, nQ, nR, nS, nT, gr, gs, nU, nV int32
	var nW, nX, nY, nZ, n0, n1, n2, br, n3, n4, n5, gt, n6, n7, gu, gv int32
	var gw, gx, gy, n8, n9, oa, ob, oc, od, al, oe, of, og, oh, c3, oi int32
	var c4, gz, gA, am, J, u, v, oj, ok, bs, ol, gB, om, c5, K, on int32
	var c6, oo, op, oq, or, os, gC, ot, ou, c7, c8, ov, ow, ox, oy, oz int32
	var oA, oB, c9, oC, gD, oD, oE, aF, oF, oG, oH, gE, oI, gF, oJ, gG int32
	var gH, oK, oL, oM, oN, oO, oP, gI, oQ, oR, oS, gJ, oT, aG, oU, oV int32
	var bt, oW, gK, oX, oY, oZ, o0, o1, bu, o2, o3, o4, o5, da, bv, bw int32
	var gL, o6, o7, o8, o9, pa, pb, pc, db, pd, pe, gM, aH, pf, gN, pg int32
	var ph, dc, pi, dd, pj, de, pk, pl, gO, pm, gP, gQ, pn, po, pp, pq int32
	var pr, ps, bx, pt, pu, pv, gR, pw, df, px, z, D, py, by, pz, pA int32
	var pB, pC, pD, dg, pE, pF, pG, gS, dh, di, pH, bz, pI, pJ, pK, pL int32
	var pM, pN, pO, dj, pP, gT, pQ, pR, dk, pS, gU, dl, dm, pT, pU, pV int32
	var pW, pX, bA, pY, pZ, gV, p0, gW, gX, p1, gY, gZ, g0, g1, p2, p3 int32
	var p4, p5, p6, p7, dn, p8, p9, qa, g2, qb, an, qc, qd, aI, qe, qf int32
	var qg, qh, qi, qj, qk, Y, ql, qm, qn, qo, qp, qq, qr, qs, g3, qt int32
	var qu, g4, do, qv, dp, g5, dq, dr, qw, g6, qx, g7, aJ, qy, qz, qA int32
	var qB, qC, g8, qD, qE, qF, qG, qH, ds, qI, bB, qJ, g9, ha, hb, hc int32
	var bC, aK, qK, qL, qM, G, qN, qO, aL, hd, qP, dt, qQ, qR, qS, qT int32
	var qU, he, qV, qW, du, hf, qX, dv, qY, qZ, q0, q1, q2, q3, q4, q5 int32
	var hg, q6, q7, dw, q8, hh, q9, ra, dx, rb, rc, rd, re, rf, rg, hi int32
	var rh, ri, rj, hj, rk, dy, rl, bD, rm, rn, ro, bE, rp, hk, rq, rr int32
	var rs, rt, ru, hl, rv, rw, bF, hm, rx, dz, ry, rz, rA, rB, rC, rD int32
	var rE, rF, hn, rG, rH, dA, rI, ho, hp, hq, rJ, rK, hr, rL, rM, rN int32
	var rO, rP, rQ, hs, rR, rS, rT, ht, rU, hu, hv, bG, rV, rW, rX, O int32
	var A, rY, hw, rZ, r0, r1, r2, r3, bH, r4, r5, r6, r7, bI, dB, dC int32
	var hx, r8, r9, sa, sb, sc, sd, se, hy, sf, sg, dD, sh, hz, si, sj int32
	var hA, sk, sl, sm, sn, so, sp, sq, bJ, sr, ss, st, hB, su, T, sv int32
	var sw, Z, sx, sy, bK, sz, hC, sA, sB, sC, sD, sE, dE, sF, sG, sH int32
	var dF, dG, hD, sI, sJ, sK, sL, sM, sN, sO, dH, sP, sQ, aM, sR, bL int32
	var bM, sS, hE, sT, sU, hF, sV, bN, sW, dI, sX, sY, hG, sZ, hH, hI int32
	var s0, s1, s2, s3, s4, s5, dJ, s6, s7, s8, hJ, s9, aa, ta, hK, hL int32
	var hM, tb, hN, tc, td, aN, ao, dK, ap, te, hO, tf, tg, th, ti, tj int32
	var bO, tk, tl, tm, tn, bP, dL, dM, hP, to, tp, tq, tr, ts, tt, tu int32
	var hQ, tv, tw, dN, tx, hR, ty, tz, hS, tA, tB, tC, tD, tE, tF, tG int32
	var bQ, tH, tI, tJ, hT, tK, aO, tL, tM, tN, bR, tO, tP, tQ, tR, tS int32
	var tT, dO, tU, tV, tW, bS, dP, bT, tX, tY, tZ, t0, t1, t2, t3, dQ int32
	var t4, hU, t5, t6, t7, hV, t8, t9, hW, ua, ub, uc, ud, ue, uf, dR int32
	var ug, uh, ui, hX, uj, hY, uk, hZ, dS, aP, aq, aQ, ul, um, aR, un int32
	var h0, uo, up, uq, ur, us, dT, ut, uu, uv, dU, dV, h1, uw, ux, uy int32
	var uz, uA, uB, uC, dW, uD, uE, aS, uF, bU, bV, uG, h2, uH, uI, h3 int32
	var uJ, bW, uK, dX, uL, uM, h4, uN, h5, h6, uO, uP, uQ, uR, uS, uT int32
	var dY, uU, uV, uW, h7, uX, ar, uY, uZ, u0, bX, u1, h8, u2, u3, u4 int32
	var u5, u6, dZ, u7, u8, u9, bY, d0, bZ, va, vb, vc, vd, ve, vf, vg int32
	var d1, vh, h9, vi, vj, vk, ia, vl, vm, ib, vn, vo, vp, vq, vr, vs int32
	var d2, vt, vu, vv, ic, vw, id, vx, ie, d3, d4, b0, d5, vy, vz, b1 int32
	var vA, ig, vB, vC, vD, vE, vF, d6, vG, vH, vI, d7, d8, ih, vJ, vK int32
	var vL, vM, vN, vO, vP, d9, vQ, vR, aT, vS, b2, b3, vT, ii, vU, vV int32
	var ij, vW, b4, vX, ea, vY, vZ, ik, v0, il, im, v1, v2, v3, v4, v5 int32
	var v6, eb, v7, v8, v9, in, wa, ec, wb, io, ed, ee, b5, ef, wc, wd int32
	var b6, we, ip, wf, wg, wh, wi, wj, eg, wk, wl, wm, eh, ei, iq, wn int32
	var wo, wp, wq, wr, ws, wt, ej, wu, wv, aU, ww, b7, b8, wx, ir, wy int32
	var wz, is, wA, b9, wB, ek, wC, wD, it, wE, iu, iv, wF, wG, wH, wI int32
	var wJ, wK, el, wL, wM, wN, iw, wO, em, wP, y, ix, iy, B, as, iz int32
	var wQ, wR, en, ca, iA, iB, iC, iD, wS, wT, eo, iE, cb, cc, ab, wU int32
	var wV, wW, ep, wX, iF, at, eq, er, au, wY, iG, wZ, w0, w1, w2, w3 int32
	var iH, w4, w5, cd, ce, w6, w7, w8, w9, xa, xb, xc, iI, xd, xe, xf int32
	var iJ, iK, xg, iL, xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, iM, xr int32
	var xs, xt, iN, xu, cf, xv, xw, xx, cg, aV, xy, xz, xA, xB, xC, xD int32
	var es, xE, xF, xG, ch, et, eu, xH, xI, xJ, xK, xL, xM, xN, xO, iO int32
	var iP, xP, xQ, iQ, xR, xS, xT, xU, xV, xW, xX, ev, xY, xZ, x0, iR int32
	var x1, ew, x2, iS, ci, iT, ex, iU, iV, x3, iW, ey, ez, cj, eA, eB int32
	var eC, eD, x4, x5, ck, x6, iX, x7, x8, x9, ya, yb, eE, yc, yd, ye int32
	var eF, eG, iY, yf, yg, yh, yi, yj, yk, yl, eH, ym, yn, aW, yo, cl int32
	var cm, yp, iZ, yq, yr, i0, ys, cn, yt, eI, yu, yv, i1, yw, i2, i3 int32
	var yx, yy, yz, yA, yB, yC, eJ, yD, yE, yF, i4, yG, eK, yH, eL, co int32
	var i5, i6, i7, i8, i9, ja, jb, jc, jd, yI, yJ, yK, yL, eM, eN, yM int32
	var yN, je, U, yO, d, e, f, g, h, i, j, k, l, n, o, p int32
	var yP, yQ, yR, yS, yT, yU, H, yV, yW, yX int32
	var yY, jf, jg, jh int64
	_, _, _, _, _ = lL, mH, nU, t7, vk
	I = 0
	ji = m.G1
	if ji == 2 {
		goto U
	}
	w = l0
	aX = l1
	F = l2
	eO = I
	eP = I
	eQ = I
	eR = I
	eS = I
	eT = I
	eU = I
	ac = I
	P = I
V:
	jz = m.G1
	if jz == 2 {
		goto W
	}
	c = I
X:
	jG = m.G1
	if jG == 0 {
		goto Y
	}
	t = eO
	av = eP
	Q = eQ
	L = eR
	aw = eS
	C = eT
	N = eU
Z:
	jL = m.G1
	eY = 0
	if base.B2i32(jL == eY)|base.B2i32(c == eY) != 0 {
		goto aa
	}
ab:
	jN = m.G1
	if jN == 0 {
		goto ac
	}
	ax = aX
ad:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(c == 1) != 0 {
		goto ae
	}
	x = av
af:
	km = m.G1
	if km != 0 {
		goto ag
	}
	V = base.B2i32(x == 0)
ah:
	kn = m.G1
	if kn == 0 {
		goto ai
	}
	aZ = ax
aj:
	ko = m.G1
	if ko == 0 {
		goto ak
	}
	a0 = aZ
	R = ac
al:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(c == 2) != 0 {
		goto am
	}
	cs = a0
an:
	kV = m.G1
	if kV == 0 {
		goto ao
	}
	a2 = cs
	ct = Q
ap:
	kW = m.G1
	if kW == 0 {
		goto aq
	}
	fl = a2
	fm = V
	ay = P
ar:
	ad = fl
	cu = ct
	fn = L
	ae = fm
	fo = N
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = m.G1
	if kX == 0 {
		goto at
	}
	a3 = cu
	az = fn
	af = fo
au:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(c == 3) != 0 {
		goto av
	}
	a7 = a3
aw:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(c == 4) != 0 {
		goto ax
	}
	fx = a7
ay:
	lE = m.G1
	if lE == 0 {
		goto az
	}
	fA = ad
	fB = fx
	fC = az
	fD = ae
aA:
	fE = fA
	fF = fB
	fG = fC
	fH = fD
	fI = af
	fJ = ay
aB:
	lF = m.G1
	if lF == 0 {
		goto aC
	}
	fL = fE
aD:
	fM = fL
	cz = fF
	cA = fG
	cB = fH
	fN = fI
	r = R
	s = fJ
aE:
	lG = m.G1
	if lG == 0 {
		goto aF
	}
	cC = fM
	ba = F
	q = fN
aG:
	lI = m.G1
	if ba != 0 {
		goto aH
	}
	fP = 1
aI:
	if fP != 0 {
		goto aJ
	}
	gA = cC
	am = ba
	J = cz
	u = cA
	v = cB
aK:
	oj = m.G1
	if oj == 0 {
		goto aL
	}
	bs = gA
aM:
	ol = m.G1
	if ol == 0 {
		goto aN
	}
	c5 = bs
	K = t
aO:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(c == 7) != 0 {
		goto aP
	}
	aG = c5
aQ:
	oU = m.G1
	if oU == 0 {
		goto aR
	}
	bt = w
aS:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(c == 8) != 0 {
		goto aT
	}
	df = aG
aU:
	px = m.G1
	if px == 0 {
		U = df
		goto b
	}
	z = bt
	D = df
aV:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(c == 9) != 0 {
		goto aW
	}
	an = am
aX:
	qc = m.G1
	if qc|an == 0 {
		bC = an
		aK = 1
		goto e
	}
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(c == 10) != 0 {
		goto aY
	}
	bB = x
aZ:
	qJ = m.G1
	if qJ != 0 {
		goto a0
	}
	if bB == 0 {
		bC = an
		aK = 3
		goto e
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if g9 != 0 {
		goto a1
	}
	ha = 3
a2:
	hb = g9
	hc = ha
a3:
	bC = hb
	aK = hc
e:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(c == 11) != 0 {
		goto a4
	}
	G = aK
a5:
	qN = m.G1
	qO = m.G1
	if qO != 0 {
		goto a6
	}
	aL = base.B2i32(G != 2)
a7:
	if aL != 0 {
		goto a8
	}
	hd = 1
a9:
	if hd != 0 {
		goto ba
	}
	bD = K
bb:
	rm = m.G1
	if rm == 0 {
		goto bc
	}
	bE = aL
bd:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(c == 13) != 0 {
		goto be
	}
	hu = bD
bf:
	hv = bE
	bG = hu
bg:
	rV = m.G1
	if rV == 0 {
		goto bh
	}
	O = hv
	A = J
bi:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(c == 14) != 0 {
		goto bj
	}
	T = bG
bk:
	sv = m.G1
	if sv == 0 {
		goto bl
	}
	Z = D
bm:
	sx = m.G1
	if sx == 0 {
		goto bn
	}
	bK = Z
bo:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(c == 15) != 0 {
		goto bp
	}
	aa = bK
bq:
	ta = m.G1
	if ta == 0 {
		goto br
	}
	aN = z
	ao = O
	dK = T
	ap = G
bs:
	te = m.G1
	if base.B2i32(te == 0)|base.B2i32(c == 16) != 0 {
		goto bt
	}
	aO = dK
bu:
	tL = m.G1
	if base.B2i32(tL == 0)|base.B2i32(c == 17) != 0 {
		goto bv
	}
	bR = aN
bw:
	tO = m.G1
	if base.B2i32(tO == 0)|base.B2i32(c == 18) != 0 {
		goto bx
	}
	hY = bR
by:
	uk = m.G1
	if uk == 0 {
		U = aa
		goto b
	}
	hZ = hY
	dS = aa
	aP = ao
	aq = aO
	aQ = ap
bz:
	ul = m.G1
	if ul == 0 {
		goto bA
	}
	aR = hZ
bB:
	un = m.G1
	if base.B2i32(un == 0)|base.B2i32(c == 19) != 0 {
		goto bC
	}
	ar = dS
bD:
	uY = m.G1
	if base.B2i32(uY == 0)|base.B2i32(c == 20) != 0 {
		goto bE
	}
	bX = aR
bF:
	u1 = m.G1
	if base.B2i32(u1 == 0)|base.B2i32(c == 21) != 0 {
		goto bG
	}
	id = bX
bH:
	vx = m.G1
	if vx == 0 {
		U = ar
		goto b
	}
	ie = id
	d3 = ar
	d4 = aP
	b0 = aq
	d5 = aQ
bI:
	vy = m.G1
	if vy == 0 {
		goto bJ
	}
	b1 = ie
bK:
	vA = m.G1
	if base.B2i32(vA == 0)|base.B2i32(c == 22) != 0 {
		goto bL
	}
	ec = d3
bM:
	wb = m.G1
	if wb == 0 {
		U = ec
		goto b
	}
	io = b1
	ed = ec
	ee = d4
	b5 = b0
	ef = d5
bN:
	wc = m.G1
	if wc == 0 {
		goto bO
	}
	b6 = io
bP:
	we = m.G1
	if base.B2i32(we == 0)|base.B2i32(c == 23) != 0 {
		goto bQ
	}
	em = ed
bR:
	wP = m.G1
	if wP == 0 {
		U = em
		goto b
	}
	y = b6
	ix = em
	iy = ee
	B = b5
	as = ef
	iz = A
bS:
	wQ = m.G1
	if wQ == 0 {
		goto bT
	}
	cb = ix
	cc = iy
	ab = iz
bU:
	wU = m.G1
	if base.B2i32(wU == 0)|base.B2i32(c == 24) != 0 {
		goto bV
	}
	ep = cb
bW:
	wX = m.G1
	if wX == 0 {
		goto bX
	}
	iF = v
bY:
	at = ep
	eq = cc
	er = u
	au = iF
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wY = m.G1
	if base.B2i32(wY == 0)|base.B2i32(c == 25) != 0 {
		goto b0
	}
	cf = er
b1:
	xv = m.G1
	if xv == 0 {
		goto b2
	}
	cg = eq
	aV = cf
b3:
	xy = m.G1
	if base.B2i32(xy == 0)|base.B2i32(c == 26) != 0 {
		goto b4
	}
	ew = cg
b5:
	x2 = m.G1
	if x2 == 0 {
		goto b6
	}
	ex = at
	iU = ew
	iV = au
b7:
	x3 = m.G1
	if x3 == 0 {
		eM = y
		eN = ex
		goto f
	}
	iW = y
	ey = ex
	ez = iU
	cj = B
	eA = as
	eB = ab
	eC = aV
	eD = iV
b8:
	x4 = m.G1
	if x4 == 0 {
		goto b9
	}
	ck = iW
ca:
	x6 = m.G1
	if base.B2i32(x6 == 0)|base.B2i32(c == 27) != 0 {
		goto cb
	}
	eK = ey
cc:
	yH = m.G1
	if yH == 0 {
		U = eK
		goto b
	}
	eL = ck
	co = eK
	i5 = ez
	i6 = cj
	i7 = eA
	i8 = eB
	i9 = eC
	ja = eD
	jb = q
	jc = r
	jd = s
cd:
	yI = m.G1
	if yI == 0 {
		goto ce
	}
cf:
	yJ = m.G1
	if base.B2i32(yJ == 0)|base.B2i32(c == 28) != 0 {
		goto cg
	}
ch:
	yL = m.G1
	if yL == 0 {
		goto ci
	}
	eM = eL
	eN = co
f:
	yM = m.G1
	if yM == 0 {
		goto cj
	}
	je = eN
ck:
	U = je
b:
	yO = m.G1
	if yO == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 48
	jm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = *(*int32)(unsafe.Add(a, uint32(E)))
	jo = *(*int32)(unsafe.Add(a, uint32(E)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(E)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(E)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(E)+20))
	js = *(*int32)(unsafe.Add(a, uint32(E)+24))
	jt = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ju = *(*int32)(unsafe.Add(a, uint32(E)+32))
	jv = *(*int32)(unsafe.Add(a, uint32(E)+36))
	jw = *(*int32)(unsafe.Add(a, uint32(E)+40))
	jx = *(*int32)(unsafe.Add(a, uint32(E)+44))
	jy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	w = jn
	aX = jy
	F = jo
	eO = jp
	eP = jq
	eQ = jr
	eR = js
	eS = jt
	eT = ju
	eU = jv
	ac = jw
	P = jx
	goto V
a:
	yP = m.G2
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = p
	yR = m.G2
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yR))) = yT + 4
	yU = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(yU)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = o
	yV = m.G2
	yW = m.G2
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	*(*int32)(unsafe.Add(a, uint32(yV))) = yX + 48
	m.StepsLeft = b
	return 0
W:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	c = jF
	goto X
Y:
	jH = m.G0
	eV = jH + -64
	m.G0 = eV
	eW = w + 132
	jI = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = w + 108
	jJ = *(*int32)(unsafe.Add(a, uint32(eX)))
	jK = *(*int32)(unsafe.Add(a, uint32(w+4)))
	t = jK
	av = eX
	Q = jI
	L = eW
	aw = jJ
	C = eV
	N = w + 32
	goto Z
aa:
	eZ = 0
	m.StepsLeft = b - 1
	Fn5436(m, aX, N, eZ)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		d = w
		e = aX
		f = F
		g = t
		h = av
		i = Q
		j = L
		k = aw
		l = N
		n = ac
		o = P
		p = eZ
		goto a
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	jO = *(*int32)(unsafe.Add(a, uint32(t+336)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	ax = jP
	goto ad
ae:
	e0 = 0
	jR = m.G1
	if jR == 2 {
		goto cm
	}
	aY = ax
	e2 = e0
cn:
	jY = m.G1
	if jY != 0 {
		goto co
	}
	cp = 0
cp:
	jZ = m.G1
	j0 = m.G1
	if j0 == 2 {
		goto cq
	}
	e3 = e0
cr:
	if base.B2i32(jZ == 0)|base.B2i32(e3 == 0) != 0 {
		goto cs
	}
	cq = aY
ct:
	j9 = m.G1
	if j9 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fa = 1
	kl = m.G1
	if kl == fa {
		d = w
		e = ax
		f = F
		g = t
		h = av
		i = Q
		j = L
		k = aw
		l = N
		n = ac
		o = P
		p = fa
		goto a
	}
	x = e9
	goto af
cv:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = 0
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = aY
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = cp
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 8
	e9 = 0
	goto g
cm:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 8
	jV = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(e1)))
	jX = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	aY = jW
	e2 = jX
	goto cn
co:
	cp = e2
	goto cp
cq:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	e3 = j6
	goto cr
cs:
	m.StepsLeft = b - 1
	j7 = Fn3562(m, aY)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		goto cv
	}
	cq = j7
	goto ct
cu:
	e4 = 0
	if e4 < cq {
		goto cw
	}
	e5 = e4
cx:
	e6 = e5 & 16777215
	ka = *(*int32)(unsafe.Add(a, _consts[54]))
	if e6 < ka {
		goto cy
	}
	e7 = cp
cz:
	e9 = e7
	goto g
cw:
	e5 = cq
	goto cx
cy:
	kb = *(*int32)(unsafe.Add(a, uint32(e6<<4)+uint32(_consts[55])))
	e7 = kb
	goto cz
ag:
	V = aw
	goto ah
ai:
	if V != 0 {
		eL = w
		co = ax
		i5 = F
		i6 = t
		i7 = x
		i8 = Q
		i9 = L
		ja = V
		jb = N
		jc = ac
		jd = P
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Q
	*(*int32)(unsafe.Add(a, uint32(w+100))) = x
	aZ = base.B2i32(F == 0)
	goto aj
ak:
	if aZ != 0 {
		fM = aZ
		cz = Q
		cA = L
		cB = V
		fN = N
		r = ac
		s = P
		goto aE
	}
	fb = t + 380
	kp = *(*int32)(unsafe.Add(a, uint32(fb)))
	a0 = kp
	R = fb
	goto al
am:
	fc = 0
	kr = m.G1
	if kr == 2 {
		goto cA
	}
	a1 = a0
	fe = fc
cB:
	ky = m.G1
	if ky == 2 {
		goto cC
	}
	ff = fc
cD:
	kF = m.G1
	if kF == 0 {
		goto cE
	}
	cr = fe
cF:
	kH = m.G1
	fg = 0
	if base.B2i32(kH == fg)|base.B2i32(ff == fg) != 0 {
		goto cG
	}
	fh = a1
cH:
	kK = m.G1
	if kK == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	kU = m.G1
	if kU == 1 {
		d = w
		e = a0
		f = F
		g = t
		h = x
		i = Q
		j = L
		k = V
		l = N
		n = R
		o = P
		p = 2
		goto a
	}
	cs = fj
	goto an
cA:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 8
	kv = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(fd)))
	kx = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	a1 = kw
	fe = kx
	goto cB
cJ:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = 0
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 4
	kQ = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = a1
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = cr
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 8
	fj = 0
	goto h
cC:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 4
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	ff = kE
	goto cD
cE:
	kG = *(*int32)(unsafe.Add(a, _consts[21]))
	cr = kG
	goto cF
cG:
	m.StepsLeft = b - 1
	kI = Fn3056(m, cr, a1)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		goto cJ
	}
	fh = kI
	goto cH
cI:
	fj = fh
	goto h
ao:
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	fk = *(*int32)(unsafe.Add(a, uint32(R)))
	a2 = base.B2i32(fk == 0)
	ct = fk
	goto ap
aq:
	if a2 != 0 {
		fE = a2
		fF = ct
		fG = L
		fH = V
		fI = N
		fJ = P
		goto aB
	}
	fl = 0
	fm = 4
	ay = R + 8
	goto ar
at:
	kY = *(*int32)(unsafe.Add(a, uint32(ay)))
	fp = ae + kY
	cv = *(*int32)(unsafe.Add(a, uint32(fp-4)))
	if ad == cu-1 {
		goto cK
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = k1 - cv
cL:
	k2 = *(*int32)(unsafe.Add(a, uint32(F)))
	k3 = *(*int32)(unsafe.Add(a, uint32(t+172)))
	a3 = fq
	az = k3 + cv
	af = k2
	goto au
cK:
	kZ = *(*int32)(unsafe.Add(a, uint32(t+176)))
	k0 = *(*int32)(unsafe.Add(a, uint32(t+172)))
	fq = kZ - (k0 + cv)
	goto cL
av:
	fr = 0
	k5 = m.G1
	if k5 == 2 {
		goto cM
	}
	a5 = az
	cw = a3
	cx = x
	fs = fr
cN:
	le = m.G1
	if le == 2 {
		goto cO
	}
	ft = fr
cP:
	ll = m.G1
	if ll == 0 {
		goto cQ
	}
	cy = fs
cR:
	ln = m.G1
	fu = 0
	if base.B2i32(ln == fu)|base.B2i32(ft == fu) != 0 {
		goto cS
	}
	fv = a5
cT:
	lq = m.G1
	if lq == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	lA = m.G1
	if lA == 1 {
		d = w
		e = ad
		f = F
		g = t
		h = x
		i = a3
		j = az
		k = ae
		l = af
		n = R
		o = ay
		p = 3
		goto a
	}
	a7 = fw
	goto aw
cM:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 16
	k9 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(a4)))
	lb = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ld = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = la
	cw = lb
	cx = lc
	fs = ld
	goto cN
cV:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = 0
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = cy
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 16
	fw = 0
	goto i
cO:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 4
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ft = lk
	goto cP
cQ:
	lm = *(*int32)(unsafe.Add(a, _consts[56]))
	cy = lm
	goto cR
cS:
	m.StepsLeft = b - 1
	lo = Fn7520(m, cy, a5, cw, cx)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		goto cV
	}
	fv = lo
	goto cT
cU:
	fw = fv
	goto i
ax:
	m.StepsLeft = b - 1
	lC = Fn3070(m, af, a7)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		d = w
		e = ad
		f = F
		g = t
		h = x
		i = a7
		j = az
		k = ae
		l = af
		n = R
		o = ay
		p = 4
		goto a
	}
	fx = lC
	goto ay
az:
	fy = ae + 4
	a8 = ad + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	fz = base.B2i32(uint32(a8) < uint32(a9))
	if uint32(a8) < uint32(a9) {
		ad = a8
		cu = a9
		fn = fz
		ae = fy
		fo = af
		goto as
	}
	fA = a8
	fB = a9
	fC = fz
	fD = fy
	goto aA
aC:
	fK = w + 104
	*(*int32)(unsafe.Add(a, uint32(fK))) = F
	fL = fK
	goto aD
aF:
	lH = *(*int32)(unsafe.Add(a, uint32(t+356)))
	fO = *(*int32)(unsafe.Add(a, uint32(t+268)))
	cC = fO
	ba = base.B2i32(fO == 0)
	q = lH
	goto aG
aH:
	fP = lI
	goto aI
aJ:
	S = cC
	fQ = ba
	fR = cz
	fS = cA
	fT = cB
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = m.G1
	if lJ == 0 {
		goto cX
	}
	bg = fQ
	W = fR
	aB = fS
	X = fT
cY:
	lQ = m.G1
	if lQ == 0 {
		goto cZ
	}
	aC = bg
c0:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(c == 5) != 0 {
		goto c1
	}
c2:
	m5 = m.G1
	if m5 == 0 {
		c3 = aC
		goto c3
	}
	gg = aC
c4:
	m6 = m.G1
	if m6 == 0 {
		goto c5
	}
	bm = gg
c6:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(c == 6) != 0 {
		goto c7
	}
c8:
	c3 = bm
c3:
	oi = m.G1
	if oi == 0 {
		goto c9
	}
	gz = S
da:
	gA = gz
	am = c3
	J = W
	u = aB
	v = X
	goto aK
cX:
	yY = *(*int64)(unsafe.Add(a, uint32(S+4)))
	*(*int64)(unsafe.Add(a, uint32(C+48))) = yY
	bb = C + 56
	aA = *(*int32)(unsafe.Add(a, uint32(C)+48))
	fU = *(*int32)(unsafe.Add(a, uint32(t+452)))
	lK = *(*int32)(unsafe.Add(a, uint32(t+380)))
	fV = *(*int32)(unsafe.Add(a, uint32(t+388)))
	bc = 0
	cD = lK - 1
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(uint32(cD-bc)>>1) + bc
	be = *(*int32)(unsafe.Add(a, uint32(fV+bd<<2)))
	if aA == be {
		goto dc
	}
	lL = base.B2i32(uint32(be) < uint32(aA))
	if uint32(be) < uint32(aA) {
		goto dd
	}
	bf = bc
de:
	if uint32(be) < uint32(aA) {
		goto df
	}
	cE = bd - 1
dg:
	if uint32(bf) <= uint32(cE) {
		bc = bf
		cD = cE
		goto db
	}
	fW = bf - 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fW + fU
	lM = *(*int32)(unsafe.Add(a, uint32(fV+fW<<2)))
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = aA - lM
dh:
	lN = *(*int32)(unsafe.Add(a, uint32(C)+56))
	fX = 12
	lO = *(*int32)(unsafe.Add(a, uint32(S+fX)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(lO*fX)+uint32(_consts[81]))))
	lP = *(*int32)(unsafe.Add(a, uint32(S+16)))
	bg = base.B2i32(fY != 1)
	W = lP
	aB = fY
	X = lN
	goto cY
dc:
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = fU + bd
	goto dh
dd:
	bf = bd + 1
	goto de
df:
	cE = cD
	goto dg
cZ:
	if bg != 0 {
		gg = bg
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = W
	aC = C + 16
	goto c0
c1:
	cF = 0
	lS = m.G1
	if lS == 2 {
		goto di
	}
	aD = aC
	fZ = cF
	bh = q
	bi = x
	bj = 16819530
	cG = X
dj:
	l6 = m.G1
	if l6 == 2 {
		goto dk
	}
	cH = cF
dl:
	md = m.G1
	if md == 0 {
		goto dm
	}
	ah = fZ
	f6 = cF
dn:
	mi = m.G1
	if mi == 0 {
		goto do
	}
dp:
	mj = m.G1
	f7 = 0
	if base.B2i32(mj == f7)|base.B2i32(cH == f7) != 0 {
		goto dq
	}
	cJ = aD
dr:
	mm = m.G1
	if mm == 0 {
		goto ds
	}
	cK = bh
	cL = bi
	cM = bj
dt:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(cH == 1) != 0 {
		goto du
	}
j:
	mU = m.G1
	if mU == 0 {
		goto dv
	}
k:
	m4 = m.G1
	if m4 == 1 {
		d = w
		e = S
		f = aC
		g = t
		h = x
		i = W
		j = aB
		k = X
		l = q
		n = r
		o = s
		p = 5
		goto a
	}
	goto c2
di:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 24
	lW = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(ag)))
	lY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	l3 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	l4 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	l5 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	aD = l4
	fZ = l5
	bh = lY
	bi = lX
	bj = l3
	cG = lZ
	goto dj
l:
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = gf
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 4
	m0 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = gd
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = gc
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ge
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = gb
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = ah
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 24
	goto k
dk:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	cH = mc
	goto dl
dm:
	me = m.G0
	f0 = 16
	f1 = me - f0
	m.G0 = f1
	mf = m.G0
	f2 = *(*int32)(unsafe.Add(a, _consts[26]))
	if f2 != 0 {
		cI = f2
		goto m
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(mf-f0)+12)) = f3
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(f3+28)))
	if f5 == f4 {
		cI = f4
		goto m
	}
	mg = *(*int32)(unsafe.Add(a, uint32(f5+12)))
	cI = mg
m:
	mh = *(*int32)(unsafe.Add(a, uint32(cI+312)))
	ah = f1
	f6 = base.B2i32(mh&-3 == 0)
	goto dn
do:
	if f6 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aD
	goto dp
dq:
	m.StepsLeft = b - 1
	mk = Fn3993(m, bi, bh, cG, bj, aD)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		gb = aD
		gc = bh
		gd = bi
		ge = bj
		gf = 0
		goto l
	}
	cJ = mk
	goto dr
ds:
	mn = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cJ
	mo = *(*int32)(unsafe.Add(a, _consts[75]))
	cK = ah + 12
	cL = mo
	cM = mn
	goto dt
du:
	mq = m.G1
	if mq == 2 {
		goto dw
	}
	cN = cM
	cO = cL
	cP = 1
	cQ = cK
dx:
	mz = m.G1
	mA = m.G1
	if mA == 2 {
		goto dy
	}
	f8 = 0
dz:
	if base.B2i32(mz == 0)|base.B2i32(f8 == 0) != 0 {
		goto dA
	}
dB:
	mJ = m.G1
	if mJ == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ga = 1
	mT = m.G1
	if mT == ga {
		gb = cJ
		gc = cK
		gd = cL
		ge = cM
		gf = ga
		goto l
	}
	goto j
dw:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 16
	mu = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(mu)))
	mv = *(*int32)(unsafe.Add(a, uint32(bk)))
	mw = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	my = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	cN = mv
	cO = mw
	cP = mx
	cQ = my
	goto dx
dC:
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = 0
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 4
	mP = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cN
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = cQ
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 16
	goto n
dy:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 4
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	f8 = mG
	goto dz
dA:
	f9 = 1
	m.StepsLeft = b - 1
	mH = Fn8642(m, cN, cO, cP, cQ, f9)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == f9 {
		goto dC
	}
	goto dB
dv:
	m.G0 = ah + 16
	goto k
c5:
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = W
	bm = C + 32
	goto c6
c7:
	cR = 0
	m8 = m.G1
	if m8 == 2 {
		goto dD
	}
	aE = bm
	gh = cR
	bn = q
	bo = x
	bp = 16819530
	cS = X
dE:
	nj = m.G1
	if nj == 2 {
		goto dF
	}
	cT = cR
dG:
	nq = m.G1
	if nq == 0 {
		goto dH
	}
	ak = gh
	gp = cR
dI:
	nv = m.G1
	if nv == 0 {
		goto dJ
	}
dK:
	nw = m.G1
	gq = 0
	if base.B2i32(nw == gq)|base.B2i32(cT == gq) != 0 {
		goto dL
	}
	cV = aE
dM:
	nz = m.G1
	if nz == 0 {
		goto dN
	}
	cW = bn
	cX = bo
	cY = bp
dO:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(cT == 1) != 0 {
		goto dP
	}
o:
	n7 = m.G1
	if n7 == 0 {
		goto dQ
	}
p:
	oh = m.G1
	if oh == 1 {
		d = w
		e = S
		f = bm
		g = t
		h = x
		i = W
		j = aB
		k = X
		l = q
		n = r
		o = s
		p = 6
		goto a
	}
	goto c8
dD:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 24
	nc = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(aj)))
	ne = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ng = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	nh = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ni = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	aE = nh
	gh = ni
	bn = ne
	bo = nd
	bp = ng
	cS = nf
	goto dE
q:
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = gy
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 4
	od = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(al))) = gw
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = gu
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = ak
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 24
	goto p
dF:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 4
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	cT = np
	goto dG
dH:
	nr = m.G0
	gi = 16
	gj = nr - gi
	m.G0 = gj
	ns = m.G0
	gk = *(*int32)(unsafe.Add(a, _consts[26]))
	if gk != 0 {
		cU = gk
		goto r
	}
	gl = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ns-gi)+12)) = gl
	gm = 0
	gn = *(*int32)(unsafe.Add(a, uint32(gl+28)))
	if gn == gm {
		cU = gm
		goto r
	}
	nt = *(*int32)(unsafe.Add(a, uint32(gn+12)))
	cU = nt
r:
	nu = *(*int32)(unsafe.Add(a, uint32(cU+312)))
	ak = gj
	gp = base.B2i32(nu == 2)
	goto dI
dJ:
	if gp != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aE
	goto dK
dL:
	m.StepsLeft = b - 1
	nx = Fn3993(m, bo, bn, cS, bp, aE)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		gu = aE
		gv = bn
		gw = bo
		gx = bp
		gy = 0
		goto q
	}
	cV = nx
	goto dM
dN:
	nA = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cV
	nB = *(*int32)(unsafe.Add(a, _consts[75]))
	cW = ak + 12
	cX = nB
	cY = nA
	goto dO
dP:
	nD = m.G1
	if nD == 2 {
		goto dR
	}
	cZ = cY
	c0 = cX
	c1 = 1
	c2 = cW
dS:
	nM = m.G1
	nN = m.G1
	if nN == 2 {
		goto dT
	}
	gr = 0
dU:
	if base.B2i32(nM == 0)|base.B2i32(gr == 0) != 0 {
		goto dV
	}
dW:
	nW = m.G1
	if nW == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gt = 1
	n6 = m.G1
	if n6 == gt {
		gu = cV
		gv = cW
		gw = cX
		gx = cY
		gy = gt
		goto q
	}
	goto o
dR:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 16
	nH = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = *(*int32)(unsafe.Add(a, uint32(bq)))
	nJ = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	cZ = nI
	c0 = nJ
	c1 = nK
	c2 = nL
	goto dS
dX:
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = 0
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 4
	n2 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(br))) = cZ
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = c2
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 16
	goto s
dT:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 4
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	gr = nT
	goto dU
dV:
	gs = 1
	m.StepsLeft = b - 1
	nU = Fn8642(m, cZ, c0, c1, c2, gs)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == gs {
		goto dX
	}
	goto dW
dQ:
	m.G0 = ak + 16
	goto p
c9:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if c4 != 0 {
		S = c4
		fQ = c3
		fR = W
		fS = aB
		fT = X
		goto cW
	}
	gz = c4
	goto da
aL:
	ok = *(*int32)(unsafe.Add(a, uint32(t+276)))
	bs = base.B2i32(ok == 0)
	goto aM
aN:
	if bs != 0 {
		y = w
		ix = bs
		iy = am
		B = t
		as = x
		iz = J
		goto bS
	}
	gB = w + 4
	om = *(*int32)(unsafe.Add(a, uint32(gB)))
	c5 = gB
	K = om
	goto aO
aP:
	c6 = 0
	oo = m.G1
	if oo == 2 {
		goto dY
	}
	c7 = c6
	c8 = c6
dZ:
	ov = m.G1
	if ov == 2 {
		goto d0
	}
	c9 = c6
d1:
	oC = m.G1
	gD = 0
	if base.B2i32(oC == gD)|base.B2i32(c9 == gD) != 0 {
		goto d2
	}
	aF = c7
d3:
	oF = m.G1
	if oF == 0 {
		goto d4
	}
d5:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(c9 == 1) != 0 {
		goto d6
	}
	gF = c8
d7:
	oJ = m.G1
	if oJ == 0 {
		goto d8
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	oT = m.G1
	if oT == 1 {
		d = w
		e = c5
		f = am
		g = K
		h = x
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 7
		goto a
	}
	aG = gJ
	goto aQ
dY:
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or - 8
	os = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(os)))
	ot = *(*int32)(unsafe.Add(a, uint32(gC)))
	ou = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	c7 = ot
	c8 = ou
	goto dZ
u:
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = gH
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 4
	oP = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gG
	*(*int32)(unsafe.Add(a, uint32(gI)+4)) = c8
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 8
	gJ = 0
	goto t
d0:
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy - 4
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	c9 = oB
	goto d1
d2:
	m.StepsLeft = b - 1
	oD = Fn4585(m, 12)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		gG = c7
		gH = 0
		goto u
	}
	aF = oD
	goto d3
d4:
	*(*int64)(unsafe.Add(a, uint32(aF))) = 4398046511104
	goto d5
d6:
	m.StepsLeft = b - 1
	oH = Fn4585(m, 1024)
	a = m.M
	b = m.StepsLeft
	gE = 1
	oI = m.G1
	if oI == gE {
		gG = aF
		gH = gE
		goto u
	}
	gF = oH
	goto d7
d8:
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = gF
	gJ = aF
	goto t
aR:
	if aG != 0 {
		z = w
		D = aG
		goto aV
	}
	oV = *(*int32)(unsafe.Add(a, _consts[82]))
	bt = oV
	goto aS
aT:
	gK = 0
	oX = m.G1
	if oX == 2 {
		goto d9
	}
	da = bt
	bv = 16779170
	bw = 25
	gL = gK
ea:
	o6 = m.G1
	if o6 == 2 {
		goto eb
	}
	db = gK
ec:
	pd = m.G1
	if pd == 0 {
		goto ed
	}
	aH = gL
ee:
	pf = m.G1
	gN = 0
	if base.B2i32(pf == gN)|base.B2i32(db == gN) != 0 {
		goto ef
	}
	dc = bv
eg:
	pi = m.G1
	if pi == 0 {
		goto eh
	}
	dd = dc
ei:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(db == 1) != 0 {
		goto ej
	}
	gO = bw
ek:
	pm = m.G1
	if pm == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	pw = m.G1
	if pw == 1 {
		d = bt
		e = aG
		f = am
		g = K
		h = x
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 8
		goto a
	}
	df = gR
	goto aU
d9:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 16
	o1 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	o3 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	o4 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	o5 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	da = o2
	bv = o5
	bw = o3
	gL = o4
	goto ea
w:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = gQ
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 4
	ps = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = da
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = gP
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = aH
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 16
	gR = 0
	goto v
eb:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 4
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	db = pc
	goto ec
ed:
	pe = m.G0
	gM = pe - 16
	m.G0 = gM
	aH = gM
	goto ee
ef:
	m.StepsLeft = b - 1
	pg = Fn7536(m, bv, bw)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		gP = bv
		gQ = 0
		goto w
	}
	dc = pg
	goto eg
eh:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = dc
	dd = aH + 12
	goto ei
ej:
	de = 1
	m.StepsLeft = b - 1
	pk = Fn6080(m, de, dd, da)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == de {
		gP = dd
		gQ = de
		goto w
	}
	gO = pk
	goto ek
el:
	m.G0 = aH + 16
	gR = gO
	goto v
aW:
	by = 0
	pz = m.G1
	if pz == 2 {
		goto em
	}
	gS = by
	dh = by
	di = by
en:
	pH = m.G1
	if pH != 0 {
		goto eo
	}
	bz = 0
ep:
	pI = m.G1
	if pI == 2 {
		goto eq
	}
	dj = by
er:
	pP = m.G1
	gT = 0
	if base.B2i32(pP == gT)|base.B2i32(dj == gT) != 0 {
		goto es
	}
	dk = dh
et:
	pS = m.G1
	if pS == 0 {
		goto eu
	}
	dl = dk
	dm = di
ev:
	pT = m.G1
	if pT == 0 {
		goto ew
	}
	bA = bz
ex:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(dj == 1) != 0 {
		goto ey
	}
	gW = bA
ez:
	gX = gW
eA:
	p1 = m.G1
	if p1 == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	qb = m.G1
	if qb == 1 {
		d = z
		e = D
		f = am
		g = K
		h = x
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 9
		goto a
	}
	an = g2
	goto aX
em:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 12
	pD = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(dg)))
	pF = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	pG = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	gS = pE
	dh = pG
	di = pF
	goto en
y:
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = g1
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 + 4
	p7 = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = gY
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = gZ
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = g0
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 12
	g2 = 0
	goto x
eo:
	bz = gS
	goto ep
eq:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 4
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	dj = pO
	goto er
es:
	m.StepsLeft = b - 1
	pQ = Fn6641(m)
	a = m.M
	b = m.StepsLeft
	pR = m.G1
	if pR == 1 {
		gY = bz
		gZ = dh
		g0 = di
		g1 = 0
		goto y
	}
	dk = pQ
	goto et
eu:
	gU = *(*int32)(unsafe.Add(a, _consts[83]))
	dl = base.B2i32(dk == gU)
	dm = gU
	goto ev
ew:
	if dl == 0 {
		goto eC
	}
eD:
	pW = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	pX = Fn9799(m, pW)
	a = m.M
	b = m.StepsLeft
	bA = pX
	goto ex
eC:
	pU = *(*int32)(unsafe.Add(a, uint32(dm+12)))
	pV = *(*int32)(unsafe.Add(a, uint32(pU+8)))
	if 0 <= pV {
		gX = bz
		goto eA
	}
	goto eD
ey:
	m.StepsLeft = b - 1
	pZ = Fn9726(m, bA)
	a = m.M
	b = m.StepsLeft
	gV = 1
	p0 = m.G1
	if p0 == gV {
		gY = bA
		gZ = dl
		g0 = dm
		g1 = gV
		goto y
	}
	gW = pZ
	goto ez
eB:
	g2 = gX
	goto x
aY:
	aI = 0
	qe = m.G1
	if qe == 2 {
		goto eE
	}
	Y = 16920356
eF:
	ql = m.G1
	qm = m.G1
	if qm == 2 {
		goto eG
	}
	g3 = aI
eH:
	if base.B2i32(ql == 0)|base.B2i32(g3 == 0) != 0 {
		goto eI
	}
eJ:
	qu = m.G1
	if qu == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	qI = m.G1
	if qI == 1 {
		d = z
		e = D
		f = an
		g = K
		h = x
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 10
		goto a
	}
	bB = ds
	goto aZ
eE:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 4
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	Y = qk
	goto eF
eL:
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = 0
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	g8 = 4
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + g8
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = Y
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + g8
	ds = 0
	goto d
eG:
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp - 4
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	g3 = qs
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn9723(m)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		goto eL
	}
	goto eJ
eK:
	m.StepsLeft = b - 1
	g4 = Fn9827(m, Y, 61)
	a = m.M
	b = m.StepsLeft
	if Y == g4 {
		goto eM
	}
	do = g4 - Y
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(do+Y))))
	if qv != 0 {
		aJ = aI
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, _consts[85]))
	if dp == 0 {
		aJ = aI
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if g5 == 0 {
		aJ = aI
		goto c
	}
	dq = g5
	dr = dp + 4
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qw = Fn9835(m, Y, dq, do)
	a = m.M
	b = m.StepsLeft
	if qw == 0 {
		goto eO
	}
eP:
	g7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if g7 != 0 {
		dq = g7
		dr = dr + 4
		goto eN
	}
	aJ = aI
c:
	ds = aJ
	goto d
eM:
	ds = 0
	goto d
eQ:
	aJ = g6 + 1
	goto c
eO:
	g6 = dq + do
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	if qx == 61 {
		goto eQ
	}
	goto eP
a0:
	hb = an
	hc = bB
	goto a3
a1:
	ha = 2
	goto a2
a4:
	m.StepsLeft = b - 1
	qL = Fn9235(m, K, D, aK)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		d = z
		e = D
		f = bC
		g = K
		h = aK
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 11
		goto a
	}
	G = qL
	goto a5
a6:
	aL = bC
	goto a7
a8:
	hd = qN
	goto a9
ba:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(c == 12) != 0 {
		goto eR
	}
	dy = K
eS:
	rl = m.G1
	if rl == 0 {
		hv = aL
		bG = dy
		goto bg
	}
	bD = dy
	goto bb
eR:
	dt = 0
	qQ = m.G1
	if qQ == 2 {
		goto eT
	}
	du = dt
	hf = dt
eU:
	qX = m.G1
	if qX != 0 {
		goto eV
	}
	dv = 0
eW:
	qY = m.G1
	qZ = m.G1
	if qZ == 2 {
		goto eX
	}
	hg = dt
eY:
	if base.B2i32(qY == 0)|base.B2i32(hg == 0) != 0 {
		goto eZ
	}
	dw = du
e0:
	q8 = m.G1
	if q8 == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	rk = m.G1
	if rk == 1 {
		d = z
		e = D
		f = aL
		g = K
		h = G
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 12
		goto a
	}
	dy = hj
	goto eS
eT:
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT - 8
	qU = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(qU)))
	qV = *(*int32)(unsafe.Add(a, uint32(he)))
	qW = *(*int32)(unsafe.Add(a, uint32(he)+4))
	du = qW
	hf = qV
	goto eU
e2:
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = 0
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf + 4
	rg = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = dv
	*(*int32)(unsafe.Add(a, uint32(hi)+4)) = du
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj + 8
	hj = 0
	goto z
eV:
	dv = hf
	goto eW
eX:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 4
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	hg = q5
	goto eY
eZ:
	m.StepsLeft = b - 1
	q6 = Fn3607(m)
	a = m.M
	b = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		goto e2
	}
	dw = q6
	goto e0
e1:
	if dw < 0 {
		dx = dv
		goto A
	}
	hh = dw & 16777215
	q9 = *(*int32)(unsafe.Add(a, _consts[54]))
	if q9 <= hh {
		dx = 0
		goto A
	}
	ra = *(*int32)(unsafe.Add(a, uint32(hh<<4)+uint32(_consts[55])))
	dx = ra
A:
	hj = dx
	goto z
bc:
	rn = *(*int32)(unsafe.Add(a, uint32(bD+336)))
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	bE = ro
	goto bd
be:
	hk = 0
	rq = m.G1
	if rq == 2 {
		goto e3
	}
	bF = bE
	hm = hk
e4:
	rx = m.G1
	if rx != 0 {
		goto e5
	}
	dz = 0
e6:
	ry = m.G1
	rz = m.G1
	if rz == 2 {
		goto e7
	}
	hn = hk
e8:
	if base.B2i32(ry == 0)|base.B2i32(hn == 0) != 0 {
		goto e9
	}
	dA = bF
fa:
	rI = m.G1
	if rI == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	rU = m.G1
	if rU == 1 {
		d = z
		e = D
		f = bE
		g = bD
		h = G
		i = J
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 13
		goto a
	}
	hu = ht
	goto bf
fc:
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = 0
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP + 4
	rQ = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = bF
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = dz
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 8
	ht = 0
	goto B
e3:
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt - 8
	ru = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(ru)))
	rv = *(*int32)(unsafe.Add(a, uint32(hl)))
	rw = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	bF = rv
	hm = rw
	goto e4
e5:
	dz = hm
	goto e6
e7:
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC - 4
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	hn = rF
	goto e8
e9:
	m.StepsLeft = b - 1
	rG = Fn3562(m, bF)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == 1 {
		goto fc
	}
	dA = rG
	goto fa
fb:
	ho = 0
	if ho < dA {
		goto fd
	}
	hp = ho
fe:
	hq = hp & 16777215
	rJ = *(*int32)(unsafe.Add(a, _consts[54]))
	if hq < rJ {
		goto ff
	}
	hr = dz
fg:
	ht = hr
	goto B
fd:
	hp = dA
	goto fe
ff:
	rK = *(*int32)(unsafe.Add(a, uint32(hq<<4)+uint32(_consts[55])))
	hr = rK
	goto fg
bh:
	rW = *(*int32)(unsafe.Add(a, uint32(D+8)))
	rX = *(*int32)(unsafe.Add(a, uint32(D)))
	O = rW
	A = rX
	goto bi
bj:
	hw = 0
	rZ = m.G1
	if rZ == 2 {
		goto fh
	}
	bI = O
	dB = A
	dC = bG
	hx = hw
fi:
	r8 = m.G1
	if r8 == 2 {
		goto fj
	}
	hy = hw
fk:
	sf = m.G1
	if sf == 0 {
		goto fl
	}
	dD = hx
fm:
	sh = m.G1
	hz = 0
	if base.B2i32(sh == hz)|base.B2i32(hy == hz) != 0 {
		goto fn
	}
	hA = bI
fo:
	sk = m.G1
	if sk == 0 {
		goto fp
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	su = m.G1
	if su == 1 {
		d = z
		e = D
		f = O
		g = bG
		h = G
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 14
		goto a
	}
	T = hB
	goto bk
fh:
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 - 16
	r3 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(r3)))
	r4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	r5 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	r6 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	r7 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = r4
	dB = r5
	dC = r6
	hx = r7
	goto fi
fq:
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = 0
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp + 4
	sq = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = dD
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st + 16
	hB = 0
	goto C
fj:
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb - 4
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	hy = se
	goto fk
fl:
	sg = *(*int32)(unsafe.Add(a, _consts[56]))
	dD = sg
	goto fm
fn:
	m.StepsLeft = b - 1
	si = Fn7520(m, dD, bI, dB, dC)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		goto fq
	}
	hA = si
	goto fo
fp:
	hB = hA
	goto C
bl:
	sw = *(*int32)(unsafe.Add(a, uint32(D+8)))
	m.StepsLeft = b - 1
	Fn4608(m, sw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4608(m, D)
	a = m.M
	b = m.StepsLeft
	Z = 2
	goto bm
bn:
	switch G {
	case 0:
	case 1:
		iW = z
		ey = Z
		ez = O
		cj = T
		eA = G
		eB = A
		eC = u
		eD = v
		goto b8
	case 2:
		hZ = z
		dS = Z
		aP = O
		aq = T
		aQ = G
		goto bz
	case 3:
		ie = z
		d3 = Z
		d4 = O
		b0 = T
		d5 = G
		goto bI
	case 4:
		io = z
		ed = Z
		ee = O
		b5 = T
		ef = G
		goto bN
	default:
		U = Z
		goto b
	}
	sy = *(*int32)(unsafe.Add(a, _consts[86]))
	bK = sy
	goto bo
bp:
	hC = 0
	sA = m.G1
	if sA == 2 {
		goto fr
	}
	dF = bK
	dG = T
	hD = hC
fs:
	sI = m.G1
	if sI == 2 {
		goto ft
	}
	dH = hC
fu:
	sP = m.G1
	if sP == 0 {
		goto fv
	}
	bL = dG
	bM = hD
fw:
	sS = m.G1
	hE = 0
	if base.B2i32(sS == hE)|base.B2i32(dH == hE) != 0 {
		goto fx
	}
	hF = bL
fy:
	sV = m.G1
	if sV != 0 {
		goto fz
	}
	bN = bM + 8
fA:
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(dH == 1) != 0 {
		goto fB
	}
	hG = bN
fC:
	sZ = m.G1
	if sZ == 0 {
		goto fD
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	s9 = m.G1
	if s9 == 1 {
		d = z
		e = bK
		f = O
		g = T
		h = G
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 15
		goto a
	}
	aa = hJ
	goto bq
fr:
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD - 12
	sE = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(sE)))
	sF = *(*int32)(unsafe.Add(a, uint32(dE)))
	sG = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	sH = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = sF
	dG = sH
	hD = sG
	goto fs
E:
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = hI
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 + 4
	s5 = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dF
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = hH
	*(*int32)(unsafe.Add(a, uint32(dJ)+8)) = bM
	s6 = m.G2
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = s8 + 12
	hJ = 0
	goto D
ft:
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL - 4
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	dH = sO
	goto fu
fv:
	sQ = m.G0
	aM = sQ - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = dG
	sR = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = sR
	bL = aM + 8
	bM = aM
	goto fw
fx:
	m.StepsLeft = b - 1
	sT = Fn7599(m, bL)
	a = m.M
	b = m.StepsLeft
	sU = m.G1
	if sU == 1 {
		hH = bL
		hI = 0
		goto E
	}
	hF = sT
	goto fy
fz:
	bN = hF
	goto fA
fB:
	dI = 1
	m.StepsLeft = b - 1
	sX = Fn6080(m, dI, bN, dF)
	a = m.M
	b = m.StepsLeft
	sY = m.G1
	if sY == dI {
		hH = bN
		hI = dI
		goto E
	}
	hG = sX
	goto fC
fD:
	m.G0 = bM + 16
	hJ = hG
	goto D
br:
	hK = *(*int32)(unsafe.Add(a, uint32(z+4)))
	hL = hK + 356
	hM = *(*int32)(unsafe.Add(a, uint32(z+108)))
	if hM == 0 {
		goto fE
	}
	hN = hM
fF:
	tc = *(*int32)(unsafe.Add(a, uint32(hL)))
	td = *(*int32)(unsafe.Add(a, uint32(hK+360)))
	aN = tc
	ao = td
	dK = hL
	ap = hN
	goto bs
fE:
	tb = *(*int32)(unsafe.Add(a, _consts[87]))
	hN = tb
	goto fF
bt:
	hO = 0
	tf = m.G1
	if tf == 2 {
		goto fG
	}
	bP = aN
	dL = ao
	dM = ap
	hP = hO
fH:
	to = m.G1
	if to == 2 {
		goto fI
	}
	hQ = hO
fJ:
	tv = m.G1
	if tv == 0 {
		goto fK
	}
	dN = hP
fL:
	tx = m.G1
	hR = 0
	if base.B2i32(tx == hR)|base.B2i32(hQ == hR) != 0 {
		goto fM
	}
	hS = bP
fN:
	tA = m.G1
	if tA == 0 {
		goto fO
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	tK = m.G1
	if tK == 1 {
		d = aN
		e = aa
		f = ao
		g = dK
		h = ap
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 16
		goto a
	}
	aO = hT
	goto bu
fG:
	tg = m.G2
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = ti - 16
	tj = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(tj)))
	tk = *(*int32)(unsafe.Add(a, uint32(bO)))
	tl = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	tm = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	tn = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = tk
	dL = tl
	dM = tm
	hP = tn
	goto fH
fP:
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = 0
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF + 4
	tG = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bP
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = dN
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ + 16
	hT = 0
	goto F
fI:
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr - 4
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	hQ = tu
	goto fJ
fK:
	tw = *(*int32)(unsafe.Add(a, _consts[56]))
	dN = tw
	goto fL
fM:
	m.StepsLeft = b - 1
	ty = Fn7520(m, dN, bP, dL, dM)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == 1 {
		goto fP
	}
	hS = ty
	goto fN
fO:
	hT = hS
	goto F
bv:
	m.StepsLeft = b - 1
	tM = Fn7932(m, 16856488, 5)
	a = m.M
	b = m.StepsLeft
	tN = m.G1
	if tN == 1 {
		d = aN
		e = aa
		f = ao
		g = aO
		h = ap
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 17
		goto a
	}
	bR = tM
	goto bw
bx:
	tP = m.G1
	if tP == 2 {
		goto fQ
	}
	bS = aa
	dP = bR
	bT = aO
fR:
	tX = m.G1
	if tX == 2 {
		goto fS
	}
	dQ = 0
fT:
	t4 = m.G1
	hU = 0
	if base.B2i32(t4 == hU)|base.B2i32(dQ == hU) != 0 {
		goto fU
	}
fV:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(dQ == 1) != 0 {
		goto fW
	}
fX:
	t9 = m.G1
	if t9 == 0 {
		goto fY
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	uj = m.G1
	if uj == 1 {
		d = bR
		e = aa
		f = ao
		g = aO
		h = ap
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 18
		goto a
	}
	hY = hX
	goto by
fQ:
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS - 12
	tT = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(tT)))
	tU = *(*int32)(unsafe.Add(a, uint32(dO)))
	tV = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	tW = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	bS = tU
	dP = tV
	bT = tW
	goto fR
H:
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = hW
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue + 4
	uf = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bS
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = bT
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui + 12
	hX = 0
	goto G
fS:
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 - 4
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	dQ = t3
	goto fT
fU:
	m.StepsLeft = b - 1
	Fn8491(m, bS)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		hW = 0
		goto H
	}
	goto fV
fW:
	m.StepsLeft = b - 1
	t7 = Fn8494(m, bS, dP, bT)
	a = m.M
	b = m.StepsLeft
	hV = 1
	t8 = m.G1
	if t8 == hV {
		hW = hV
		goto H
	}
	goto fX
fY:
	hX = bT
	goto G
bA:
	um = *(*int32)(unsafe.Add(a, _consts[88]))
	aR = um
	goto bB
bC:
	h0 = 0
	uo = m.G1
	if uo == 2 {
		goto fZ
	}
	dU = aR
	dV = aq
	h1 = h0
f0:
	uw = m.G1
	if uw == 2 {
		goto f1
	}
	dW = h0
f2:
	uD = m.G1
	if uD == 0 {
		goto f3
	}
	bU = dV
	bV = h1
f4:
	uG = m.G1
	h2 = 0
	if base.B2i32(uG == h2)|base.B2i32(dW == h2) != 0 {
		goto f5
	}
	h3 = bU
f6:
	uJ = m.G1
	if uJ != 0 {
		goto f7
	}
	bW = bV + 8
f8:
	uK = m.G1
	if base.B2i32(uK == 0)|base.B2i32(dW == 1) != 0 {
		goto f9
	}
	h4 = bW
ga:
	uN = m.G1
	if uN == 0 {
		goto gb
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	uX = m.G1
	if uX == 1 {
		d = aR
		e = dS
		f = aP
		g = aq
		h = aQ
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 19
		goto a
	}
	ar = h7
	goto bD
fZ:
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(up))) = ur - 12
	us = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(us)))
	ut = *(*int32)(unsafe.Add(a, uint32(dT)))
	uu = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	uv = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	dU = ut
	dV = uv
	h1 = uu
	goto f0
J:
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = h6
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS + 4
	uT = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dU
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = h5
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = bV
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW + 12
	h7 = 0
	goto I
f1:
	ux = m.G2
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(ux))) = uz - 4
	uA = m.G2
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	dW = uC
	goto f2
f3:
	uE = m.G0
	aS = uE - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = dV
	uF = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = uF
	bU = aS + 8
	bV = aS
	goto f4
f5:
	m.StepsLeft = b - 1
	uH = Fn7599(m, bU)
	a = m.M
	b = m.StepsLeft
	uI = m.G1
	if uI == 1 {
		h5 = bU
		h6 = 0
		goto J
	}
	h3 = uH
	goto f6
f7:
	bW = h3
	goto f8
f9:
	dX = 1
	m.StepsLeft = b - 1
	uL = Fn6080(m, dX, bW, dU)
	a = m.M
	b = m.StepsLeft
	uM = m.G1
	if uM == dX {
		h5 = bW
		h6 = dX
		goto J
	}
	h4 = uL
	goto ga
gb:
	m.G0 = bV + 16
	h7 = h4
	goto I
bE:
	m.StepsLeft = b - 1
	uZ = Fn7932(m, 16856488, 5)
	a = m.M
	b = m.StepsLeft
	u0 = m.G1
	if u0 == 1 {
		d = aR
		e = ar
		f = aP
		g = aq
		h = aQ
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 20
		goto a
	}
	bX = uZ
	goto bF
bG:
	h8 = 2
	u2 = m.G1
	if u2 == h8 {
		goto gc
	}
	bY = ar
	d0 = bX
	bZ = h8
gd:
	va = m.G1
	if va == 2 {
		goto ge
	}
	d1 = 0
gf:
	vh = m.G1
	h9 = 0
	if base.B2i32(vh == h9)|base.B2i32(d1 == h9) != 0 {
		goto gg
	}
gh:
	vj = m.G1
	if base.B2i32(vj == 0)|base.B2i32(d1 == 1) != 0 {
		goto gi
	}
gj:
	vm = m.G1
	if vm == 0 {
		goto gk
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	vw = m.G1
	if vw == 1 {
		d = bX
		e = ar
		f = aP
		g = aq
		h = aQ
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 21
		goto a
	}
	id = ic
	goto bH
gc:
	u3 = m.G2
	u4 = m.G2
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = u5 - 12
	u6 = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(u6)))
	u7 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	u8 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	u9 = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	bY = u7
	d0 = u8
	bZ = u9
	goto gd
L:
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = ib
	vp = m.G2
	vq = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	*(*int32)(unsafe.Add(a, uint32(vp))) = vr + 4
	vs = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bY
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = bZ
	vt = m.G2
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vt))) = vv + 12
	ic = 0
	goto K
ge:
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd - 4
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	d1 = vg
	goto gf
gg:
	m.StepsLeft = b - 1
	Fn8491(m, bY)
	a = m.M
	b = m.StepsLeft
	vi = m.G1
	if vi == 1 {
		ib = 0
		goto L
	}
	goto gh
gi:
	m.StepsLeft = b - 1
	vk = Fn8494(m, bY, d0, bZ)
	a = m.M
	b = m.StepsLeft
	ia = 1
	vl = m.G1
	if vl == ia {
		ib = ia
		goto L
	}
	goto gj
gk:
	ic = bZ
	goto K
bJ:
	vz = *(*int32)(unsafe.Add(a, _consts[89]))
	b1 = vz
	goto bK
bL:
	ig = 0
	vB = m.G1
	if vB == 2 {
		goto gl
	}
	d7 = b1
	d8 = b0
	ih = ig
gm:
	vJ = m.G1
	if vJ == 2 {
		goto gn
	}
	d9 = ig
gp:
	vQ = m.G1
	if vQ == 0 {
		goto gq
	}
	b2 = d8
	b3 = ih
gr:
	vT = m.G1
	ii = 0
	if base.B2i32(vT == ii)|base.B2i32(d9 == ii) != 0 {
		goto gs
	}
	ij = b2
gt:
	vW = m.G1
	if vW != 0 {
		goto gu
	}
	b4 = b3 + 8
gv:
	vX = m.G1
	if base.B2i32(vX == 0)|base.B2i32(d9 == 1) != 0 {
		goto gw
	}
	ik = b4
gx:
	v0 = m.G1
	if v0 == 0 {
		goto gy
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	wa = m.G1
	if wa == 1 {
		d = b1
		e = d3
		f = d4
		g = b0
		h = d5
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 22
		goto a
	}
	ec = in
	goto bM
gl:
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE - 12
	vF = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(vF)))
	vG = *(*int32)(unsafe.Add(a, uint32(d6)))
	vH = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	vI = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	d7 = vG
	d8 = vI
	ih = vH
	goto gm
N:
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = im
	v3 = m.G2
	v4 = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	*(*int32)(unsafe.Add(a, uint32(v3))) = v5 + 4
	v6 = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = d7
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = il
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = b3
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + 12
	in = 0
	goto M
gn:
	vK = m.G2
	vL = m.G2
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	*(*int32)(unsafe.Add(a, uint32(vK))) = vM - 4
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	d9 = vP
	goto gp
gq:
	vR = m.G0
	aT = vR - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = d8
	vS = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = vS
	b2 = aT + 8
	b3 = aT
	goto gr
gs:
	m.StepsLeft = b - 1
	vU = Fn7599(m, b2)
	a = m.M
	b = m.StepsLeft
	vV = m.G1
	if vV == 1 {
		il = b2
		im = 0
		goto N
	}
	ij = vU
	goto gt
gu:
	b4 = ij
	goto gv
gw:
	ea = 1
	m.StepsLeft = b - 1
	vY = Fn6080(m, ea, b4, d7)
	a = m.M
	b = m.StepsLeft
	vZ = m.G1
	if vZ == ea {
		il = b4
		im = ea
		goto N
	}
	ik = vY
	goto gx
gy:
	m.G0 = b3 + 16
	in = ik
	goto M
bO:
	wd = *(*int32)(unsafe.Add(a, _consts[90]))
	b6 = wd
	goto bP
bQ:
	ip = 0
	wf = m.G1
	if wf == 2 {
		goto gz
	}
	eh = b6
	ei = b5
	iq = ip
gA:
	wn = m.G1
	if wn == 2 {
		goto gB
	}
	ej = ip
gC:
	wu = m.G1
	if wu == 0 {
		goto gD
	}
	b7 = ei
	b8 = iq
gE:
	wx = m.G1
	ir = 0
	if base.B2i32(wx == ir)|base.B2i32(ej == ir) != 0 {
		goto gF
	}
	is = b7
gG:
	wA = m.G1
	if wA != 0 {
		goto gH
	}
	b9 = b8 + 8
gI:
	wB = m.G1
	if base.B2i32(wB == 0)|base.B2i32(ej == 1) != 0 {
		goto gJ
	}
	it = b9
gK:
	wE = m.G1
	if wE == 0 {
		goto gL
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	wO = m.G1
	if wO == 1 {
		d = b6
		e = ed
		f = ee
		g = b5
		h = ef
		i = A
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 23
		goto a
	}
	em = iw
	goto bR
gz:
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi - 12
	wj = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(wj)))
	wk = *(*int32)(unsafe.Add(a, uint32(eg)))
	wl = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	wm = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	eh = wk
	ei = wm
	iq = wl
	goto gA
P:
	wF = m.G2
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = iv
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ + 4
	wK = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(el))) = eh
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = iu
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = b8
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + 12
	iw = 0
	goto O
gB:
	wo = m.G2
	wp = m.G2
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(wo))) = wq - 4
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	ej = wt
	goto gC
gD:
	wv = m.G0
	aU = wv - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ei
	ww = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = ww
	b7 = aU + 8
	b8 = aU
	goto gE
gF:
	m.StepsLeft = b - 1
	wy = Fn7599(m, b7)
	a = m.M
	b = m.StepsLeft
	wz = m.G1
	if wz == 1 {
		iu = b7
		iv = 0
		goto P
	}
	is = wy
	goto gG
gH:
	b9 = is
	goto gI
gJ:
	ek = 1
	m.StepsLeft = b - 1
	wC = Fn6080(m, ek, b9, eh)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == ek {
		iu = b9
		iv = ek
		goto P
	}
	it = wC
	goto gK
gL:
	m.G0 = b8 + 16
	iw = it
	goto O
bT:
	*(*int32)(unsafe.Add(a, uint32(y+72))) = B
	wR = int32(*(*int8)(unsafe.Add(a, uint32(B+477))))
	*(*uint8)(unsafe.Add(a, uint32(y+136))) = uint8(wR)
	en = *(*int32)(unsafe.Add(a, uint32(B+180)))
	ca = *(*int32)(unsafe.Add(a, uint32(B+176)))
	if en != ca {
		goto gM
	}
	iC = ca
gN:
	iD = *(*int32)(unsafe.Add(a, uint32(B+172)))
	m.StepsLeft = b - 1
	jf = Fn9585(m, iD, iC-iD)
	a = m.M
	b = m.StepsLeft
	wS = *(*int32)(unsafe.Add(a, uint32(y+8)))
	*(*int32)(unsafe.Add(a, uint32(y+88))) = wS
	jg = 1
	if uint64(jf) <= uint64(jg) {
		goto gO
	}
	jh = jf
gP:
	*(*int64)(unsafe.Add(a, uint32(y+80))) = jh
	*(*int32)(unsafe.Add(a, uint32(y+92))) = B + 380
	wT = *(*int32)(unsafe.Add(a, uint32(B+452)))
	*(*int32)(unsafe.Add(a, uint32(y+96))) = wT
	eo = *(*int32)(unsafe.Add(a, uint32(B+372)))
	if eo == 0 {
		goto gQ
	}
	cb = eo << 2
	cc = y + 116
	ab = eo
	goto bU
gM:
	m.StepsLeft = b - 1
	iA = Fn9315(m, en, 10, ca-en)
	a = m.M
	b = m.StepsLeft
	if iA != 0 {
		goto gR
	}
	iB = ca
gS:
	iC = iB
	goto gN
gR:
	iB = iA + 1
	goto gS
gO:
	jh = jg
	goto gP
gQ:
	iE = y + 116
	*(*int32)(unsafe.Add(a, uint32(iE))) = 0
	eM = y
	eN = iE
	goto f
bV:
	m.StepsLeft = b - 1
	wV = Fn4585(m, cb)
	a = m.M
	b = m.StepsLeft
	wW = m.G1
	if wW == 1 {
		d = y
		e = cb
		f = cc
		g = B
		h = as
		i = ab
		j = u
		k = v
		l = q
		n = r
		o = s
		p = 24
		goto a
	}
	ep = wV
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(cc))) = ep
	iF = 0
	goto bY
b0:
	iG = 0
	wZ = m.G1
	if wZ == 2 {
		goto gT
	}
	cd = B
	ce = au
gU:
	w6 = m.G1
	if w6 == 2 {
		goto gV
	}
	iI = iG
gW:
	xd = m.G1
	xe = m.G1
	if xe != 0 {
		goto gX
	}
	xf = *(*int32)(unsafe.Add(a, uint32(cd+372)))
	iJ = base.B2i32(uint32(ce) < uint32(xf))
gY:
	if iJ != 0 {
		goto gZ
	}
	iK = 1
g0:
	if iK != 0 {
		goto g1
	}
g2:
	xj = m.G1
	if xj == 0 {
		goto g3
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	xu = m.G1
	if xu == 1 {
		d = y
		e = at
		f = eq
		g = B
		h = as
		i = ab
		j = er
		k = au
		l = q
		n = r
		o = s
		p = 25
		goto a
	}
	cf = iN
	goto b1
gT:
	w0 = m.G2
	w1 = m.G2
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = w2 - 8
	w3 = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(w3)))
	w4 = *(*int32)(unsafe.Add(a, uint32(iH)))
	w5 = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	cd = w4
	ce = w5
	goto gU
g4:
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xm))) = 0
	xn = m.G2
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(xn))) = xp + 4
	xq = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(xq)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = cd
	*(*int32)(unsafe.Add(a, uint32(iM)+4)) = ce
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt + 8
	iN = 0
	goto Q
gV:
	w7 = m.G2
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	*(*int32)(unsafe.Add(a, uint32(w7))) = w9 - 4
	xa = m.G2
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	iI = xc
	goto gW
gX:
	iJ = iG
	goto gY
gZ:
	iK = xd
	goto g0
g1:
	xg = m.G1
	iL = 0
	if base.B2i32(xg == iL)|base.B2i32(iI == iL) != 0 {
		goto g5
	}
g6:
	xi = m.G1
	if xi == 0 {
		goto g7
	}
	goto g2
g5:
	m.StepsLeft = b - 1
	Fn9746(m, 16864136, 16908338, 375, 16799482)
	a = m.M
	b = m.StepsLeft
	xh = m.G1
	if xh == 1 {
		goto g4
	}
	goto g6
g7:
	base.Wasm_trap_unreachable()
	for {
	}
g3:
	xk = *(*int32)(unsafe.Add(a, uint32(cd+368)))
	iN = xk + ce<<3
	goto Q
b2:
	xw = *(*int32)(unsafe.Add(a, uint32(cf)))
	xx = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	cg = xw
	aV = xx
	goto b3
b4:
	xz = m.G1
	if xz == 2 {
		goto g8
	}
	ch = cg
	et = aV
	eu = as
g9:
	xH = m.G1
	xI = m.G1
	if xI == 2 {
		goto ha
	}
	iO = 0
hb:
	if base.B2i32(xH == 0)|base.B2i32(iO == 0) != 0 {
		goto hc
	}
	iQ = ch
hd:
	xR = m.G1
	if xR == 0 {
		goto he
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	x1 = m.G1
	if x1 == 1 {
		d = y
		e = at
		f = cg
		g = B
		h = as
		i = ab
		j = aV
		k = au
		l = q
		n = r
		o = s
		p = 26
		goto a
	}
	ew = iR
	goto b5
g8:
	xA = m.G2
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xC - 12
	xD = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(xD)))
	xE = *(*int32)(unsafe.Add(a, uint32(es)))
	xF = *(*int32)(unsafe.Add(a, uint32(es)+4))
	xG = *(*int32)(unsafe.Add(a, uint32(es)+8))
	ch = xE
	et = xF
	eu = xG
	goto g9
hf:
	xS = m.G2
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	*(*int32)(unsafe.Add(a, uint32(xT))) = iP
	xU = m.G2
	xV = m.G2
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(xU))) = xW + 4
	xX = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ch
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = eu
	xY = m.G2
	xZ = m.G2
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	*(*int32)(unsafe.Add(a, uint32(xY))) = x0 + 12
	iR = 0
	goto R
ha:
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL - 4
	xM = m.G2
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	iO = xO
	goto hb
hc:
	iP = 0
	m.StepsLeft = b - 1
	xP = Fn7931(m, ch, et, eu, iP)
	a = m.M
	b = m.StepsLeft
	xQ = m.G1
	if xQ == 1 {
		goto hf
	}
	iQ = xP
	goto hd
he:
	iR = iQ
	goto R
b6:
	*(*int32)(unsafe.Add(a, uint32(at))) = ew
	iS = at + 4
	ci = au + 1
	iT = base.B2i32(ci != ab)
	if ci != ab {
		at = iS
		eq = iT
		er = aV
		au = ci
		goto bZ
	}
	ex = iS
	iU = iT
	iV = ci
	goto b7
b9:
	x5 = *(*int32)(unsafe.Add(a, _consts[77]))
	ck = x5
	goto ca
cb:
	iX = 0
	x7 = m.G1
	if x7 == 2 {
		goto hg
	}
	eF = ck
	eG = cj
	iY = iX
hh:
	yf = m.G1
	if yf == 2 {
		goto hi
	}
	eH = iX
hj:
	ym = m.G1
	if ym == 0 {
		goto hk
	}
	cl = eG
	cm = iY
hl:
	yp = m.G1
	iZ = 0
	if base.B2i32(yp == iZ)|base.B2i32(eH == iZ) != 0 {
		goto hm
	}
	i0 = cl
hn:
	ys = m.G1
	if ys != 0 {
		goto ho
	}
	cn = cm + 8
hp:
	yt = m.G1
	if base.B2i32(yt == 0)|base.B2i32(eH == 1) != 0 {
		goto hq
	}
	i1 = cn
hr:
	yw = m.G1
	if yw == 0 {
		goto hs
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	yG = m.G1
	if yG == 1 {
		d = ck
		e = ey
		f = ez
		g = cj
		h = eA
		i = eB
		j = eC
		k = eD
		l = q
		n = r
		o = s
		p = 27
		goto a
	}
	eK = i4
	goto cc
hg:
	x8 = m.G2
	x9 = m.G2
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = ya - 12
	yb = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(yb)))
	yc = *(*int32)(unsafe.Add(a, uint32(eE)))
	yd = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	ye = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	eF = yc
	eG = ye
	iY = yd
	goto hh
T:
	yx = m.G2
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	*(*int32)(unsafe.Add(a, uint32(yy))) = i3
	yz = m.G2
	yA = m.G2
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	*(*int32)(unsafe.Add(a, uint32(yz))) = yB + 4
	yC = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(yC)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eF
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = i2
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = cm
	yD = m.G2
	yE = m.G2
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	*(*int32)(unsafe.Add(a, uint32(yD))) = yF + 12
	i4 = 0
	goto S
hi:
	yg = m.G2
	yh = m.G2
	yi = *(*int32)(unsafe.Add(a, uint32(yh)))
	*(*int32)(unsafe.Add(a, uint32(yg))) = yi - 4
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	yl = *(*int32)(unsafe.Add(a, uint32(yk)))
	eH = yl
	goto hj
hk:
	yn = m.G0
	aW = yn - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = eG
	yo = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = yo
	cl = aW + 8
	cm = aW
	goto hl
hm:
	m.StepsLeft = b - 1
	yq = Fn7599(m, cl)
	a = m.M
	b = m.StepsLeft
	yr = m.G1
	if yr == 1 {
		i2 = cl
		i3 = 0
		goto T
	}
	i0 = yq
	goto hn
ho:
	cn = i0
	goto hp
hq:
	eI = 1
	m.StepsLeft = b - 1
	yu = Fn6080(m, eI, cn, eF)
	a = m.M
	b = m.StepsLeft
	yv = m.G1
	if yv == eI {
		i2 = cn
		i3 = eI
		goto T
	}
	i1 = yu
	goto hr
hs:
	m.G0 = cm + 16
	i4 = i1
	goto S
ce:
	*(*int32)(unsafe.Add(a, uint32(C))) = co
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn4006(m, 16983514, C)
	a = m.M
	b = m.StepsLeft
	yK = m.G1
	if yK == 1 {
		d = eL
		e = co
		f = i5
		g = i6
		h = i7
		i = i8
		j = i9
		k = ja
		l = jb
		n = jc
		o = jd
		p = 28
		goto a
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	yN = 1
	*(*uint8)(unsafe.Add(a, uint32(eM+152))) = uint8(yN)
	je = 2
	goto ck
cl:
	m.G0 = C - -64
	m.StepsLeft = b
	return U
}
func Fn5540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, gv, gw, gx, gy, gz, C, gA, gB, gC, gD, gE, gF, gG, gH, gI int32
	var gJ, gK, gL, c, s, d, W, al, z, aa, dU, v, dV, t, u, gM int32
	var gN, gO, gP, gQ, gR, gS, e, gT, gU, dW, A, w, gV, gW, gX, aZ int32
	var gY, gZ, J, D, g0, g1, dX, co, g2, g3, g4, g5, g6, cp, g7, g8 int32
	var g9, am, dY, dZ, ha, hb, hc, hd, he, hf, hg, cq, hh, hi, hj, a0 int32
	var cr, hk, d0, hl, hm, aC, hn, ho, hp, d1, d2, hq, hr, d3, hs, d4 int32
	var d5, ht, d6, d7, hu, hv, hw, hx, hy, hz, cs, hA, hB, hC, d8, hD int32
	var ct, hE, cu, hF, hG, hH, hI, hJ, hK, d9, hL, a1, hM, hN, hO, hP int32
	var hQ, hR, hS, ea, hT, hU, eb, cv, hV, ec, hW, hX, ed, hY, hZ, h0 int32
	var h1, h2, h3, h4, ee, h5, h6, h7, ef, eg, h8, a2, h9, a3, cw, eh int32
	var a4, ia, ib, ei, ej, cx, a5, ic, ek, id, ie, ig, ih, ii, el, ij int32
	var cy, ik, il, im, in, io, ip, iq, cz, ir, em, is, it, a6, iu, iv int32
	var en, iw, eo, ix, ep, eq, iy, iz, iA, iB, iC, iD, er, iE, iF, iG int32
	var es, iH, cA, iI, et, cB, iJ, cC, a7, iK, cD, iL, iM, iN, iO, iP int32
	var cE, iQ, iR, iS, cF, eu, ev, iT, iU, iV, iW, iX, iY, iZ, ew, i0 int32
	var cG, i1, i2, i3, a8, cH, cI, i4, ex, i5, i6, a9, i7, i8, i9, ja int32
	var jb, jc, jd, je, cJ, jf, jg, jh, cK, ji, cL, jj, cM, ba, jk, jl int32
	var jm, jn, jo, jp, jq, jr, cN, js, jt, ju, jv, jw, jx, jy, ey, jz int32
	var cO, ez, bb, jA, eA, jB, jC, eB, jD, jE, jF, jG, jH, jI, eC, jJ int32
	var jK, jL, jM, jN, cP, jO, cQ, jP, cR, cS, jQ, cT, jR, jS, jT, jU int32
	var jV, cU, jW, jX, jY, cV, eD, eE, jZ, j0, j1, j2, j3, j4, j5, cW int32
	var j6, cX, j7, j8, j9, bc, bd, cY, ka, eF, kb, kc, aD, kd, ke, kf int32
	var eG, eH, kg, kh, eI, ki, kj, eJ, eK, kk, kl, km, kn, ko, kp, cZ int32
	var kq, kr, ks, eL, kt, eM, P, an, ku, eN, eO, c0, c1, kv, eP, eQ int32
	var kw, eR, x, aE, kx, eS, ab, Q, be, ky, kz, kA, X, kB, eT, kC int32
	var kD, kE, eU, kF, kG, c2, c3, kH, kI, ao, R, S, T, kJ, kK, aF int32
	var kL, eV, kM, c4, kN, kO, kP, kQ, kR, c5, kS, kT, kU, c6, eW, eX int32
	var kV, kW, kX, kY, kZ, k0, k1, c7, k2, c8, k3, k4, k5, bf, bg, c9 int32
	var k6, eY, k7, k8, aG, k9, la, lb, eZ, e0, lc, ld, e1, le, lf, e2 int32
	var e3, lg, lh, li, lj, lk, ll, da, lm, ln, lo, e4, lp, bh, lq, lr int32
	var ls, lt, lu, lv, lw, lx, bi, ly, lz, lA, lB, lC, lD, lE, lF, e5 int32
	var lG, lH, lI, lJ, lK, lL, lM, e6, lN, lO, lP, lQ, lR, e7, lS, G int32
	var lT, lU, lV, bj, bk, bl, lW, e8, lX, lY, aH, lZ, bm, e9, aI, bn int32
	var l7, db, bo, bp, bq, br, l8, l9, ma, dc, fa, dd, de, df, mb, bs int32
	var mc, md, me, bt, mf, mg, fb, bu, bv, bw, bx, by, mh, fc, mi, mj int32
	var ap, aq, bz, bA, bB, mk, fd, ml, mm, aJ, mn, fe, dg, ff, mo, mp int32
	var Y, bC, bD, dh, mq, fg, mr, ms, aK, mt, fh, fi, fj, mu, mv, bE int32
	var bF, bG, di, dj, mw, fk, mx, my, aL, mz, fl, fm, mA, K, E, ac int32
	var dk, ad, fn, fo, mB, mC, fp, mD, bH, bI, bJ, mE, fq, mF, mG, aM int32
	var mH, fr, fs, dl, ft, mI, ar, bK, bL, as, mJ, mK, fu, mL, mM, fv int32
	var bM, mN, fw, mO, mP, at, mQ, fx, fy, dm, fz, bN, mR, mS, mT, bO int32
	var mU, mV, fA, fB, fC, fD, dn, mW, mX, mY, bP, bQ, bR, mZ, fE, m0 int32
	var m1, au, m2, fF, fG, do, fH, L, H, dp, dq, bS, bT, bU, aN, aO int32
	var m3, bV, fI, m4, m5, fJ, bW, aP, dr, m6, m7, m8, I, m9, na, fK int32
	var fL, fM, ds, nb, fN, dt, du, dv, nc, nd, ne, dw, nf, fO, fP, ae int32
	var aQ, fQ, aR, fR, fS, ng, nh, fT, ni, av, bX, bY, nj, fU, nk, nl int32
	var aw, nm, fV, fW, dx, fX, bZ, b0, b1, nn, no, np, b2, nq, N, U int32
	var V, ax, fY, ay, b3, aS, aT, aU, nr, b4, ns, fZ, nt, nu, nv, f0 int32
	var nw, nx, f1, b5, b6, ny, f2, nz, nA, az, nB, f3, f4, dy, b7, dz int32
	var nC, nD, nE, b8, nF, nG, f5, dA, dB, b9, dC, dD, dE, dF, dG, dH int32
	var dI, nH, f6, f7, f8, f9, aV, ca, aW, dJ, ga, cb, cc, cd, gb, gc int32
	var nI, gd, nJ, ge, gf, ce, cf, cg, ch, nK, gg, nL, nM, aX, nN, dK int32
	var dL, nO, gh, nP, ci, cj, dM, gi, nQ, gj, nR, nS, ck, nT, gk, gl int32
	var nU, Z, nV, f, g, h, i, j, k, l, n, o, p, q, nW, nX int32
	var nY, nZ, n0, n1, F, n2, n3, n4 int32
	var n5, y, n6, gm, gn, gp, dN, aA, gq, cl, af, aY, n7, dO, dP, cm float64
	var cn, dQ, ag, dR, gr, O, B, ah, ai, aB, dS, dT, r float64
	var aj, gs, gt, gu int64
	_, _ = kh, ld
	ak = 0
	gv = m.G1
	if gv == 2 {
		goto v
	}
	c = l0
	s = l1
	d = l2
	W = l3
	al = l4
	z = l5
	aa = l6
	dU = ak
	v = ak
	dV = ak
	t = ak
	u = ak
	y = float64(0)
w:
	gM = m.G1
	if gM == 2 {
		goto x
	}
	e = ak
y:
	gT = m.G1
	if gT == 0 {
		goto z
	}
	A = dU
	w = dV
A:
	gV = m.G1
	if gV == 0 {
		goto B
	}
C:
	gW = m.G1
	if gW == 0 {
		goto D
	}
	aZ = al
E:
	gY = m.G1
	if gY == 0 {
		goto F
	}
	J = aZ
	D = aa
G:
	g0 = m.G1
	if g0 == 0 {
		goto H
	}
I:
	g1 = m.G1
	dX = 0
	if base.B2i32(g1 == dX)|base.B2i32(e == dX) != 0 {
		goto J
	}
	ct = J
K:
	hE = m.G1
	if hE == 0 {
		P = ct
		an = D
		ag = y
		goto c
	}
	cu = ct
L:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(e == 1) != 0 {
		goto M
	}
	a2 = cu
N:
	h9 = m.G1
	if h9 == 0 {
		goto O
	}
	cx = a2
	a5 = D
	aY = y
P:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(e == 2) != 0 {
		goto Q
	}
	cA = cx
R:
	iI = m.G1
	if iI == 0 {
		P = cA
		an = a5
		ag = aY
		goto c
	}
	et = cA
	cB = a5
	dP = aY
S:
	iJ = m.G1
	if iJ == 0 {
		goto T
	}
	cC = et
	a7 = cB
	cm = dP
U:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
	cL = cC
W:
	jj = m.G1
	if jj == 0 {
		P = cL
		an = a7
		ag = cm
		goto c
	}
	cM = cL
	ba = a7
	cn = cm
X:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	cQ = cM
Z:
	jP = m.G1
	if jP == 0 {
		P = cQ
		an = ba
		ag = cn
		goto c
	}
	cR = cQ
	cS = ba
	dQ = cn
aa:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	eM = cR
ac:
	P = eM
	an = cS
	ag = dQ
c:
	ku = m.G1
	if ku == 0 {
		goto ad
	}
	eO = an
ae:
	c0 = P
	c1 = eO
	dR = ag
af:
	kv = m.G1
	if kv == 0 {
		goto ag
	}
	eP = c0
	eQ = c1
	gr = dR
ah:
	kw = m.G1
	if kw != 0 {
		goto ai
	}
	eR = 6
aj:
	x = eR
	aE = eQ
	O = gr
e:
	kx = m.G1
	if kx == 0 {
		goto ak
	}
	ab = z
	Q = aE
	be = A
al:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(e == 6) != 0 {
		goto am
	}
	X = be
an:
	kB = m.G1
	if X != 0 {
		goto ao
	}
	eT = 1
ap:
	if eT == 0 {
		ao = x
		R = ab
		S = Q
		T = X
		B = O
		goto d
	}
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	eU = ab
ar:
	kF = m.G1
	if kF == 0 {
		goto as
	}
	c3 = eU
at:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(e == 8) != 0 {
		goto au
	}
av:
	ao = x
	R = c3
	S = Q
	T = X
	B = O
d:
	kJ = m.G1
	if kJ == 0 {
		goto aw
	}
	aF = ao
ax:
	kL = m.G1
	if aF != 0 {
		goto ay
	}
	eV = 1
az:
	if eV != 0 {
		goto aA
	}
	dc = aF
	fa = R
	dd = S
	de = T
	df = v
aB:
	mb = m.G1
	if mb != 0 {
		goto aC
	}
	bs = 0
aD:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(e == 13) != 0 {
		goto aE
	}
	bt = dc
aF:
	mf = m.G1
	if mf == 0 {
		goto aG
	}
	fb = bt
aH:
	bu = fb
	bv = bs
	bw = dd
	bx = de
	by = df
f:
	mh = m.G1
	if mh == 0 {
		goto aI
	}
	ap = bu
	aq = bv
	bz = bw
	bA = bx
	bB = by
aJ:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(e == 14) != 0 {
		goto aK
	}
	aJ = bz
aL:
	mn = m.G1
	if mn == 0 {
		goto aM
	}
	Y = s
	bC = aJ
	bD = bA
	dh = bB
aN:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(e == 15) != 0 {
		goto aO
	}
	aK = bC
aP:
	mt = m.G1
	if mt == 0 {
		goto aQ
	}
	bE = d
	bF = ap
	bG = aK
	di = bD
	dj = dh
aR:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(e == 16) != 0 {
		goto aS
	}
	aL = bE
aT:
	mz = m.G1
	if mz == 0 {
		goto aU
	}
	K = Y
	E = aL
	ac = bF
	dk = aq
	ad = bG
	fn = di
	fo = dj
	ah = B
aV:
	mB = m.G1
	if mB == 0 {
		goto aW
	}
	bH = dk
	bI = fn
	bJ = fo
aX:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(e == 17) != 0 {
		goto aY
	}
	aM = bI
aZ:
	mH = m.G1
	if mH == 0 {
		goto a0
	}
	ar = aM
	bK = bJ
	bL = t
	as = u
a1:
	mJ = m.G1
	if mJ == 0 {
		goto a2
	}
	bM = bH
a3:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(e == 18) != 0 {
		goto a4
	}
	at = bM
a5:
	mQ = m.G1
	if mQ == 0 {
		goto a6
	}
	bN = at
a7:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(e == 19) != 0 {
		goto a8
	}
	bO = ar
a9:
	mU = m.G1
	if mU == 0 {
		goto ba
	}
	fA = bO
bb:
	fB = bN
	fC = fA
	fD = bK
	dn = bL
bc:
	mW = m.G1
	if mW == 0 {
		goto bd
	}
	bP = fB
	bQ = fC
	bR = fD
be:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(e == 20) != 0 {
		goto bf
	}
	au = bP
bg:
	m2 = m.G1
	if m2 == 0 {
		goto bh
	}
	L = K
	H = E
	dp = ac
	dq = au
	bS = ad
	bT = bQ
	bU = bR
	aN = dn
	aO = as
	ai = ah
bi:
	m3 = m.G1
	if m3 == 0 {
		goto bj
	}
	bW = dp
	aP = dq
	dr = bS
bk:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(e == 21) != 0 {
		goto bl
	}
	I = bW
bm:
	m9 = m.G1
	if m9 == 0 {
		goto bn
	}
	dt = dr
	du = bT
	dv = bU
bo:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(e == 22) != 0 {
		goto bp
	}
	dw = c
bq:
	nf = m.G1
	if nf == 0 {
		goto br
	}
	ae = dw
	aQ = I
	fQ = aP
	aR = dt
	fR = du
	fS = dv
bs:
	ng = m.G1
	if ng == 0 {
		goto bt
	}
	av = fQ
	bX = fR
	bY = fS
bu:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(e == 23) != 0 {
		goto bv
	}
	aw = bX
bw:
	nm = m.G1
	if nm == 0 {
		goto bx
	}
	bZ = bY
	b0 = aN
	b1 = aO
by:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(e == 24) != 0 {
		goto bz
	}
	b2 = aw
bA:
	nq = m.G1
	if nq == 0 {
		goto bB
	}
	N = ae
	U = L
	V = H
	ax = aQ
	fY = av
	ay = aR
	b3 = b2
	aS = bZ
	aT = b0
	aU = b1
	aB = ai
bC:
	nr = m.G1
	if nr != 0 {
		goto bD
	}
	b4 = 0
bE:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(e == 25) != 0 {
		goto bF
	}
bG:
	nu = m.G1
	if nu == 0 {
		goto bH
	}
	b5 = b4
	b6 = b3
bI:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(e == 26) != 0 {
		goto bJ
	}
	az = b5
bK:
	nB = m.G1
	if nB == 0 {
		goto bL
	}
	b7 = az
	dz = b6
bM:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(e == 27) != 0 {
		goto bN
	}
	b8 = dz
bO:
	nF = m.G1
	if nF == 0 {
		goto bP
	}
	f5 = b8
bQ:
	dA = N
	dB = U
	b9 = V
	dC = ax
	dD = b7
	dE = ay
	dF = f5
	dG = aS
	dH = aT
	dI = aU
	dS = aB
j:
	nH = m.G1
	if nH == 0 {
		goto bR
	}
	f7 = dD
	f8 = dF
	f9 = dG
bS:
	aV = dA
	ca = dB
	aW = b9
	dJ = dC
	ga = f7
	cb = dE
	cc = f8
	cd = f9
	gb = dH
	gc = dI
	dT = dS
bT:
	nI = m.G1
	if nI == 0 {
		goto bU
	}
	ce = dJ
	cf = ga
	cg = gb
	ch = gc
bV:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(e == 28) != 0 {
		goto bW
	}
	aX = ce
bX:
	nN = m.G1
	if nN == 0 {
		goto bY
	}
	ci = ca
	cj = aW
	dM = aX
	gi = cb
bZ:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(e == 29) != 0 {
		goto b0
	}
	ck = cj
b1:
	nT = m.G1
	if nT == 0 {
		goto b2
	}
b3:
	Z = cf
b:
	nV = m.G1
	if nV == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 56
	gz = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(C)))
	gB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gE = *(*int32)(unsafe.Add(a, uint32(C)+20))
	gF = *(*int32)(unsafe.Add(a, uint32(C)+24))
	gG = *(*int32)(unsafe.Add(a, uint32(C)+28))
	gH = *(*int32)(unsafe.Add(a, uint32(C)+32))
	gI = *(*int32)(unsafe.Add(a, uint32(C)+36))
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+40))
	gK = *(*int32)(unsafe.Add(a, uint32(C)+44))
	n5 = *(*float64)(unsafe.Add(a, uint32(C)+48))
	gL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = gA
	s = gL
	d = gB
	W = gC
	al = gD
	z = gE
	aa = gF
	dU = gG
	v = gH
	dV = gI
	t = gJ
	u = gK
	y = n5
	goto w
a:
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = q
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 4
	n1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = p
	*(*float64)(unsafe.Add(a, uint32(F)+48)) = r
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 56
	m.StepsLeft = b
	return 0
x:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	e = gS
	goto y
z:
	gU = m.G0
	dW = gU - 112
	m.G0 = dW
	A = al - 1
	w = dW
	goto A
B:
	switch A - 1 {
	case 0:
	case 1:
		N = c
		U = s
		V = d
		ax = al
		fY = z
		ay = aa
		b3 = A
		aS = v
		aT = t
		aU = u
		aB = y
		goto bC
	default:
		L = s
		H = d
		dp = al
		dq = z
		bS = aa
		bT = A
		bU = v
		aN = t
		aO = u
		ai = y
		goto bi
	}
	goto C
D:
	if aa != 0 {
		K = s
		E = d
		ac = al
		dk = z
		ad = aa
		fn = A
		fo = v
		ah = y
		goto aV
	}
	gX = *(*int32)(unsafe.Add(a, uint32(z)))
	aZ = base.B2i32(gX == 10)
	goto E
F:
	if aZ != 0 {
		ao = aZ
		R = z
		S = aa
		T = A
		B = y
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	J = 2
	D = int32(uint32(gZ)>>8)&127 - 59
	goto G
H:
	switch D {
	case 0:
	case 1:
		cu = J
		goto L
	default:
		c0 = J
		c1 = D
		dR = y
		goto af
	case 4:
		cR = J
		cS = D
		dQ = y
		goto aa
	case 36:
		x = J
		aE = D
		O = y
		goto e
	case 37:
		eP = J
		eQ = D
		gr = y
		goto ah
	case 38:
		et = J
		cB = D
		dP = y
		goto S
	case 42:
		cC = J
		a7 = D
		cm = y
		goto U
	case 50:
		cM = J
		ba = D
		cn = y
		goto X
	}
	goto I
J:
	co = 0
	g2 = m.G1
	if g2 == 2 {
		goto b5
	}
	am = d
	dY = co
	dZ = co
b6:
	ha = m.G1
	if ha == 2 {
		goto b7
	}
	cq = co
b8:
	hh = m.G1
	if hh == 0 {
		goto b9
	}
	a0 = dY
	cr = dZ
ca:
	hk = m.G1
	d0 = 0
	if base.B2i32(hk == d0)|base.B2i32(cq == d0) != 0 {
		goto cb
	}
	aC = a0
cc:
	hn = m.G1
	ho = m.G1
	if ho != 0 {
		goto cd
	}
	hp = *(*int32)(unsafe.Add(a, uint32(am+28)))
	d1 = base.B2i32(hp == 0)
ce:
	if d1 != 0 {
		goto cf
	}
	d2 = 1
cg:
	if d2 != 0 {
		goto ch
	}
	d5 = aC
ci:
	ht = m.G1
	if ht == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hD = m.G1
	if hD == 1 {
		f = c
		g = s
		h = d
		i = J
		j = z
		k = D
		l = A
		n = v
		o = t
		p = u
		r = y
		q = 0
		goto a
	}
	ct = d8
	goto K
b5:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 12
	g6 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(cp)))
	g8 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	am = g7
	dY = g9
	dZ = g8
	goto b6
l:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = d7
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = am
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = cr
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 12
	d8 = 0
	goto k
b7:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	cq = hg
	goto b8
b9:
	hi = *(*int32)(unsafe.Add(a, uint32(am+32)))
	hj = *(*int32)(unsafe.Add(a, uint32(am+24)))
	a0 = hj
	cr = hi
	goto ca
cb:
	m.StepsLeft = b - 1
	hl = Fn3273(m, a0, cr)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		d6 = a0
		d7 = 0
		goto l
	}
	aC = hl
	goto cc
cd:
	d1 = am
	goto ce
cf:
	d2 = hn
	goto cg
ch:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(cq == 1) != 0 {
		goto ck
	}
	d4 = aC
cl:
	d5 = d4
	goto ci
ck:
	m.StepsLeft = b - 1
	hr = Fn7243(m, aC)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	hs = m.G1
	if hs == d3 {
		d6 = aC
		d7 = d3
		goto l
	}
	d4 = hr
	goto cl
cj:
	d8 = d5
	goto k
M:
	hG = m.G1
	if hG == 2 {
		goto cm
	}
	a1 = d
	gm = float64(0)
cn:
	hM = m.G1
	if hM == 2 {
		goto co
	}
	ea = 0
cp:
	hT = m.G1
	if hT == 0 {
		goto cq
	}
	cv = a1
	dN = gm
cr:
	hV = m.G1
	ec = 0
	if base.B2i32(hV == ec)|base.B2i32(ea == ec) != 0 {
		goto cs
	}
	ed = cv
ct:
	hY = m.G1
	if hY == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eg = 1
	h8 = m.G1
	if h8 == eg {
		f = c
		g = s
		h = d
		i = cu
		j = z
		k = D
		l = A
		n = v
		o = t
		p = u
		r = y
		q = eg
		goto a
	}
	a2 = ef
	goto N
cm:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 12
	hK = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(d9)))
	n6 = *(*float64)(unsafe.Add(a, uint32(d9)+4))
	a1 = hL
	gm = n6
	goto cn
cv:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = 0
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = cv
	*(*float64)(unsafe.Add(a, uint32(ee)+4)) = dN
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 12
	ef = 0
	goto m
co:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	ea = hS
	goto cp
cq:
	hU = *(*int32)(unsafe.Add(a, uint32(a1+24)))
	m.StepsLeft = b - 1
	gn = Fn8406(m, hU, 0)
	a = m.M
	b = m.StepsLeft
	eb = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if eb != 0 {
		goto cw
	}
	gp = gn
cx:
	cv = eb
	dN = gp
	goto cr
cw:
	gp = base.F64_neg(gn)
	goto cx
cs:
	m.StepsLeft = b - 1
	hW = Fn5881(m, dN)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		goto cv
	}
	ed = hW
	goto ct
cu:
	ef = ed
	goto m
O:
	aA = *(*float64)(unsafe.Add(a, uint32(a2+12)))
	a3 = w + 96
	aj = base.I64_reinterpret_f64(aA)
	cw = base.I32_wrap_i64(int64(uint64(aj)>>52)) & 2047
	eh = cw - 1023
	if 1075 <= uint32(cw) {
		goto cy
	}
	if uint32(cw) <= 1022 {
		goto cz
	}
	gs = base.I64_extend_i32_u(eh)
	if aj<<(uint(gs)%64)&4503599627370495 == 0 {
		goto cA
	}
	gt = int64(-4503599627370496) >> (uint(gs) % 64) & aj
	*(*int64)(unsafe.Add(a, uint32(a3))) = gt
	gq = base.F64_sub(aA, base.F64_reinterpret_i64(gt))
cB:
	cl = gq
g:
	a4 = base.F64_ne(cl, float64(0))
	if a4 != 0 {
		P = a2
		an = a4
		ag = y
		goto c
	}
	af = *(*float64)(unsafe.Add(a, uint32(w)+96))
	ia = base.B2i32(base.F64_lt(af, float64(1.073741824e+09)) == 0)
	if base.F64_lt(af, float64(1.073741824e+09)) == 0 {
		ej = ia
		goto n
	}
	ib = base.B2i32(base.F64_ge(af, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(af, float64(-1.073741824e+09)) == 0 {
		ej = ib
		goto n
	}
	ei = 1
	x = base.I32_trunc_sat_f64_s(af)<<(uint(ei)%32) | ei
	aE = a4
	O = af
	goto e
cy:
	*(*float64)(unsafe.Add(a, uint32(a3))) = aA
	if base.B2i32(eh == 1024)&base.B2i32(aj&4503599627370495 != 0) != 0 {
		gq = aA
		goto cB
	}
	cl = base.F64_reinterpret_i64(aj & int64(-9223372036854775807-1))
	goto g
cz:
	*(*int64)(unsafe.Add(a, uint32(a3))) = aj & int64(-9223372036854775807-1)
	cl = aA
	goto g
cA:
	*(*float64)(unsafe.Add(a, uint32(a3))) = aA
	cl = base.F64_reinterpret_i64(aj & int64(-9223372036854775807-1))
	goto g
n:
	cx = ej
	a5 = a4
	aY = af
	goto P
Q:
	ek = 0
	id = m.G1
	if id == 2 {
		goto cC
	}
	dO = aY
	cy = ek
cD:
	ik = m.G1
	if ik == 2 {
		goto cE
	}
	cz = ek
cF:
	ir = m.G1
	em = 0
	if base.B2i32(ir == em)|base.B2i32(cz == em) != 0 {
		goto cG
	}
	a6 = cy
cH:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(cz == 1) != 0 {
		goto cI
	}
	eo = a6
cJ:
	ix = m.G1
	if ix == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iH = m.G1
	if iH == 1 {
		f = c
		g = s
		h = d
		i = cx
		j = z
		k = a5
		l = A
		n = v
		o = t
		p = u
		r = aY
		q = 2
		goto a
	}
	cA = es
	goto R
cC:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 12
	ii = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ii)))
	n7 = *(*float64)(unsafe.Add(a, uint32(el)))
	ij = *(*int32)(unsafe.Add(a, uint32(el)+8))
	dO = n7
	cy = ij
	goto cD
p:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = eq
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*float64)(unsafe.Add(a, uint32(er))) = dO
	*(*int32)(unsafe.Add(a, uint32(er)+8)) = ep
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 12
	es = 0
	goto o
cE:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	cz = iq
	goto cF
cG:
	m.StepsLeft = b - 1
	is = Fn3292(m, dO)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		ep = cy
		eq = 0
		goto p
	}
	a6 = is
	goto cH
cI:
	m.StepsLeft = b - 1
	iv = Fn3260(m, a6)
	a = m.M
	b = m.StepsLeft
	en = 1
	iw = m.G1
	if iw == en {
		ep = a6
		eq = en
		goto p
	}
	eo = iv
	goto cJ
cK:
	es = eo
	goto o
T:
	x = 0
	aE = cB
	O = dP
	goto e
V:
	cD = 0
	iL = m.G1
	if iL == 2 {
		goto cL
	}
	cF = d
	eu = cD
	ev = cD
cM:
	iT = m.G1
	if iT == 2 {
		goto cN
	}
	ew = cD
cO:
	i0 = m.G1
	if i0 == 0 {
		goto cP
	}
	a8 = cF
	cH = eu
	cI = ev
cQ:
	i4 = m.G1
	ex = 0
	if base.B2i32(i4 == ex)|base.B2i32(ew == ex) != 0 {
		goto cR
	}
	a9 = a8
cS:
	i7 = m.G1
	if i7 == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ji = m.G1
	if ji == 1 {
		f = c
		g = s
		h = d
		i = cC
		j = z
		k = a7
		l = A
		n = v
		o = t
		p = u
		r = cm
		q = 3
		goto a
	}
	cL = cK
	goto W
cL:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 12
	iP = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(cE)))
	iR = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	cF = iQ
	eu = iS
	ev = iR
	goto cM
cU:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a8
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = cH
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 12
	cK = 0
	goto h
cN:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	ew = iZ
	goto cO
cP:
	cG = *(*int32)(unsafe.Add(a, uint32(cF+24)))
	i1 = *(*int32)(unsafe.Add(a, uint32(cG+12)))
	i2 = *(*int32)(unsafe.Add(a, uint32(cG+8)))
	i3 = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	a8 = i3
	cH = i2
	cI = i1
	goto cQ
cR:
	m.StepsLeft = b - 1
	i5 = Fn7930(m, cI, cH, a8)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		goto cU
	}
	a9 = i5
	goto cS
cT:
	if a9&1 == 0 {
		m.StepsLeft = b - 1
		i8 = Fn7938(m, a9)
		a = m.M
		b = m.StepsLeft
		cK = i8
		goto h
	}
	cK = a9<<8 | 14
	goto h
Y:
	jl = m.G1
	if jl == 2 {
		goto cV
	}
	cN = d
cW:
	js = m.G1
	if js == 2 {
		goto cX
	}
	ey = 0
cY:
	jz = m.G1
	if jz == 0 {
		goto cZ
	}
	bb = cN
c0:
	jA = m.G1
	eA = 0
	if base.B2i32(jA == eA)|base.B2i32(ey == eA) != 0 {
		goto c1
	}
	eB = bb
c2:
	jD = m.G1
	if jD == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	jO = m.G1
	if jO == 1 {
		f = c
		g = s
		h = d
		i = cM
		j = z
		k = ba
		l = A
		n = v
		o = t
		p = u
		r = cn
		q = 4
		goto a
	}
	cQ = cP
	goto Z
cV:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	cN = jr
	goto cW
c4:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = 0
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	eC = 4
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + eC
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = bb
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + eC
	cP = 0
	goto i
cX:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	ey = jy
	goto cY
cZ:
	cO = *(*int32)(unsafe.Add(a, uint32(cN+4)))
	if !(0 <= cO+1073741824) {
		bb = cO
		goto c0
	}
	ez = 1
	cP = cO<<(uint(ez)%32) | ez
	goto i
c1:
	m.StepsLeft = b - 1
	jB = Fn3262(m, bb)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		goto c4
	}
	eB = jB
	goto c2
c3:
	cP = eB
	goto i
ab:
	cT = 0
	jR = m.G1
	if jR == 2 {
		goto c5
	}
	cV = d
	eD = cT
	eE = cT
c6:
	jZ = m.G1
	if jZ == 2 {
		goto c7
	}
	cW = cT
c8:
	j6 = m.G1
	if j6 == 0 {
		goto c9
	}
	bc = cV
	bd = eD
	cY = eE
da:
	ka = m.G1
	eF = 0
	if base.B2i32(ka == eF)|base.B2i32(cW == eF) != 0 {
		goto db
	}
	aD = bc
dc:
	kd = m.G1
	ke = m.G1
	if ke != 0 {
		goto dd
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+2)))
	eG = kf & 48
de:
	if eG != 0 {
		goto df
	}
	eH = 1
dg:
	if eH != 0 {
		goto dh
	}
di:
	kj = m.G1
	if kj == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kt = m.G1
	if kt == 1 {
		f = c
		g = s
		h = d
		i = cR
		j = z
		k = cS
		l = A
		n = v
		o = t
		p = u
		r = dQ
		q = 5
		goto a
	}
	eM = eL
	goto ac
c5:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 12
	jV = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(cU)))
	jX = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = jW
	eD = jY
	eE = jX
	goto c6
r:
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = eK
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 4
	kp = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = eJ
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = cY
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 12
	eL = 0
	goto q
c7:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 4
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	cW = j5
	goto c8
c9:
	cX = *(*int32)(unsafe.Add(a, uint32(cV+24)))
	j7 = *(*int32)(unsafe.Add(a, uint32(cX+12)))
	j8 = *(*int32)(unsafe.Add(a, uint32(cX+8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(cX+4)))
	bc = j9
	bd = j7
	cY = j8
	goto da
db:
	m.StepsLeft = b - 1
	kb = Fn7675(m, bd, cY, bc)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		eJ = bc
		eK = 0
		goto r
	}
	aD = kb
	goto dc
dd:
	eG = bd
	goto de
df:
	eH = kd
	goto dg
dh:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(cW == 1) != 0 {
		goto dk
	}
dl:
	goto di
dk:
	m.StepsLeft = b - 1
	kh = Fn7534(m, aD)
	a = m.M
	b = m.StepsLeft
	eI = 1
	ki = m.G1
	if ki == eI {
		eJ = aD
		eK = eI
		goto r
	}
	goto dl
dj:
	eL = aD
	goto q
ad:
	eN = base.B2i32(P != 10)
	if P != 10 {
		x = P
		aE = eN
		O = ag
		goto e
	}
	eO = eN
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(z))) = 10
	ao = c0
	R = z
	S = c1
	T = A
	B = dR
	goto d
ai:
	eR = eP
	goto aj
ak:
	eS = *(*int32)(unsafe.Add(a, uint32(z)))
	ab = eS + 4
	Q = eS
	be = w + 108
	goto al
am:
	m.StepsLeft = b - 1
	kz = Fn7457(m, ab, x, be)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		f = c
		g = s
		h = d
		i = x
		j = ab
		k = Q
		l = be
		n = v
		o = t
		p = u
		r = O
		q = 6
		goto a
	}
	X = kz
	goto an
ao:
	eT = kB
	goto ap
aq:
	m.StepsLeft = b - 1
	kD = Fn7460(m, ab, x, W)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		f = c
		g = s
		h = d
		i = x
		j = ab
		k = Q
		l = X
		n = v
		o = t
		p = u
		r = O
		q = 7
		goto a
	}
	eU = kD
	goto ar
as:
	kG = base.B2i32(x == 0)
	if x == 0 {
		ao = x
		R = kG
		S = Q
		T = X
		B = O
		goto d
	}
	c2 = x & 3
	if c2 != 0 {
		ao = x
		R = c2
		S = Q
		T = X
		B = O
		goto d
	}
	c3 = c2
	goto at
au:
	m.StepsLeft = b - 1
	Fn4460(m, Q, x)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		f = c
		g = s
		h = d
		i = x
		j = c3
		k = Q
		l = X
		n = v
		o = t
		p = u
		r = O
		q = 8
		goto a
	}
	goto av
aw:
	kK = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = base.B2i32(kK&32512 != 16128)
	goto ax
ay:
	eV = kL
	goto az
aA:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(e == 9) != 0 {
		goto dm
	}
	bh = aF
dn:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(e == 10) != 0 {
		goto do
	}
	G = R
dp:
	lT = m.G1
	if lT == 0 {
		goto dq
	}
	bj = bh
	bk = S
	bl = T
dr:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(e == 11) != 0 {
		goto ds
	}
	aH = bj
dt:
	lZ = m.G1
	if lZ == 0 {
		goto du
	}
	bo = aH
	bp = bk
	bq = bl
	br = v
dv:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(e == 12) != 0 {
		goto dw
	}
dx:
	ma = m.G1
	if ma == 0 {
		bu = bo
		bv = G
		bw = bp
		bx = bq
		by = br
		goto f
	}
	dc = bo
	fa = G
	dd = bp
	de = bq
	df = br
	goto aB
dm:
	c4 = 0
	kN = m.G1
	if kN == 2 {
		goto dy
	}
	c6 = d
	eW = c4
	eX = c4
dz:
	kV = m.G1
	if kV == 2 {
		goto dA
	}
	c7 = c4
dB:
	k2 = m.G1
	if k2 == 0 {
		goto dC
	}
	bf = c6
	bg = eW
	c9 = eX
dD:
	k6 = m.G1
	eY = 0
	if base.B2i32(k6 == eY)|base.B2i32(c7 == eY) != 0 {
		goto dE
	}
	aG = bf
dF:
	k9 = m.G1
	la = m.G1
	if la != 0 {
		goto dG
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	eZ = lb & 48
dH:
	if eZ != 0 {
		goto dI
	}
	e0 = 1
dJ:
	if e0 != 0 {
		goto dK
	}
dL:
	lf = m.G1
	if lf == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lp = m.G1
	if lp == 1 {
		f = c
		g = s
		h = d
		i = aF
		j = R
		k = S
		l = T
		n = v
		o = t
		p = u
		r = B
		q = 9
		goto a
	}
	bh = e4
	goto dn
dy:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 12
	kR = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(kR)))
	kS = *(*int32)(unsafe.Add(a, uint32(c5)))
	kT = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	kU = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = kS
	eW = kU
	eX = kT
	goto dz
t:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = e3
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(da))) = e2
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = c9
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 12
	e4 = 0
	goto s
dA:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	c7 = k1
	goto dB
dC:
	c8 = *(*int32)(unsafe.Add(a, uint32(c6+24)))
	k3 = *(*int32)(unsafe.Add(a, uint32(c8+12)))
	k4 = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	k5 = *(*int32)(unsafe.Add(a, uint32(c8+4)))
	bf = k5
	bg = k3
	c9 = k4
	goto dD
dE:
	m.StepsLeft = b - 1
	k7 = Fn7675(m, bg, c9, bf)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		e2 = bf
		e3 = 0
		goto t
	}
	aG = k7
	goto dF
dG:
	eZ = bg
	goto dH
dI:
	e0 = k9
	goto dJ
dK:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(c7 == 1) != 0 {
		goto dN
	}
dO:
	goto dL
dN:
	m.StepsLeft = b - 1
	ld = Fn7534(m, aG)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	le = m.G1
	if le == e1 {
		e2 = aG
		e3 = e1
		goto t
	}
	goto dO
dM:
	e4 = aG
	goto s
do:
	lr = m.G1
	if lr == 2 {
		goto dP
	}
	bi = bh
dQ:
	ly = m.G1
	lz = m.G1
	if lz == 2 {
		goto dR
	}
	e5 = 0
dS:
	if base.B2i32(ly == 0)|base.B2i32(e5 == 0) != 0 {
		goto dT
	}
dU:
	lH = m.G1
	if lH == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lS = m.G1
	if lS == 1 {
		f = c
		g = s
		h = d
		i = bh
		j = R
		k = S
		l = T
		n = v
		o = t
		p = u
		r = B
		q = 10
		goto a
	}
	G = e7
	goto dp
dP:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	bi = lx
	goto dQ
dW:
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = 0
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	e6 = 4
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + e6
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = bi
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + e6
	e7 = 0
	goto u
dR:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	e5 = lF
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn6623(m, bi)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		goto dW
	}
	goto dU
dV:
	e7 = bi
	goto u
dq:
	lU = *(*int32)(unsafe.Add(a, uint32(d+20)))
	lV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = G
	bj = lU
	bk = lV >> 15
	bl = w + 80
	goto dr
ds:
	e8 = 1
	m.StepsLeft = b - 1
	lX = Fn5410(m, c, bk, bj, 7, e8, bl)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == e8 {
		f = c
		g = s
		h = d
		i = bj
		j = G
		k = bk
		l = bl
		n = v
		o = t
		p = u
		r = B
		q = 11
		goto a
	}
	aH = lX
	goto dt
du:
	bm = aH + 8
	e9 = s + 12
	aI = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aI
	*(*int32)(unsafe.Add(a, uint32(e9))) = aH
	bn = aI + 4
	*(*int32)(unsafe.Add(a, uint32(bn))) = aH
	l7 = base.B2i32(G == 0)
	if G == 0 {
		bu = l7
		bv = G
		bw = bn
		bx = aI
		by = bm
		goto f
	}
	db = G & 3
	if db != 0 {
		bu = db
		bv = G
		bw = bn
		bx = aI
		by = bm
		goto f
	}
	bo = db
	bp = bn
	bq = aI
	br = bm
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn4460(m, c, G)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		f = c
		g = s
		h = d
		i = bo
		j = G
		k = bp
		l = bq
		n = br
		o = t
		p = u
		r = B
		q = 12
		goto a
	}
	goto dx
aC:
	bs = fa
	goto aD
aE:
	m.StepsLeft = b - 1
	md = Fn5414(m, c, s, d, 0)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		f = c
		g = s
		h = d
		i = dc
		j = bs
		k = dd
		l = de
		n = df
		o = t
		p = u
		r = B
		q = 13
		goto a
	}
	bt = md
	goto aF
aG:
	mg = base.B2i32(bt == 0)
	if bt == 0 {
		Z = bs
		goto b
	}
	fb = mg
	goto aH
aI:
	fc = d + 20
	mi = *(*int32)(unsafe.Add(a, uint32(fc)))
	mj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = 3
	ap = fc
	aq = 1
	bz = mi
	bA = mj >> 15
	bB = w - -64
	goto aJ
aK:
	fd = 1
	m.StepsLeft = b - 1
	ml = Fn5410(m, c, bA, bz, 59, fd, bB)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == fd {
		f = c
		g = s
		h = d
		i = ap
		j = aq
		k = bz
		l = bA
		n = bB
		o = t
		p = u
		r = B
		q = 14
		goto a
	}
	aJ = ml
	goto aL
aM:
	fe = aJ + 8
	dg = s + 12
	ff = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	*(*int32)(unsafe.Add(a, uint32(dg))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ff+4))) = aJ
	mo = *(*int32)(unsafe.Add(a, uint32(ap)))
	mp = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = dg
	bC = mp >> 15
	bD = mo
	dh = fe
	goto aN
aO:
	fg = 0
	m.StepsLeft = b - 1
	mr = Fn5448(m, c, bC, bD, 141, 3, fg, 9, fg)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		f = c
		g = Y
		h = d
		i = ap
		j = aq
		k = bC
		l = bD
		n = dh
		o = t
		p = u
		r = B
		q = 15
		goto a
	}
	aK = mr
	goto aP
aQ:
	fh = aK + 8
	fi = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fi
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK
	fj = fi + 4
	*(*int32)(unsafe.Add(a, uint32(fj))) = aK
	mu = *(*int32)(unsafe.Add(a, uint32(d)))
	mv = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = W
	bE = mu >> 15
	bF = mv
	bG = w + 48
	di = fj
	dj = fh
	goto aR
aS:
	fk = 1
	m.StepsLeft = b - 1
	mx = Fn5410(m, c, bE, bF, 21, fk, bG)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == fk {
		f = c
		g = Y
		h = bE
		i = bF
		j = aq
		k = bG
		l = di
		n = dj
		o = t
		p = u
		r = B
		q = 16
		goto a
	}
	aL = mx
	goto aT
aU:
	fl = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = fl
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL
	*(*int32)(unsafe.Add(a, uint32(fl+4))) = aL
	fm = W + 28
	mA = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = mA + 1
	Z = aq
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(dk))) = 10
	if E != 0 {
		goto dX
	}
	fp = -1
dY:
	mD = *(*int32)(unsafe.Add(a, uint32(E+20)))
	bH = 0
	bI = fp
	bJ = mD
	goto aX
dX:
	mC = *(*int32)(unsafe.Add(a, uint32(E)))
	fp = mC >> 15
	goto dY
aY:
	fq = 0
	m.StepsLeft = b - 1
	mF = Fn5407(m, c, bI, bJ, 18, fq, fq)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		f = c
		g = K
		h = E
		i = ac
		j = bH
		k = ad
		l = bI
		n = bJ
		o = t
		p = u
		r = ah
		q = 17
		goto a
	}
	aM = mF
	goto aZ
a0:
	fr = aM + 8
	fs = K + 12
	dl = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = dl
	*(*int32)(unsafe.Add(a, uint32(fs))) = aM
	ft = dl + 4
	*(*int32)(unsafe.Add(a, uint32(ft))) = aM
	mI = *(*int32)(unsafe.Add(a, uint32(E+24)))
	ar = mI
	bK = ft
	bL = dl
	as = fr
	goto a1
a2:
	if ar != 0 {
		bN = bH
		goto a7
	}
	mK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fu = *(*int32)(unsafe.Add(a, uint32(mK - -64)))
	if fu != 0 {
		goto dZ
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c+4)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL+36)))
	fv = mM
d0:
	bM = fv
	goto a3
dZ:
	fv = fu
	goto d0
a4:
	fw = 0
	m.StepsLeft = b - 1
	mO = Fn5407(m, c, bM, -1, 14, fw, fw)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		f = c
		g = K
		h = E
		i = ac
		j = bM
		k = ad
		l = ar
		n = bK
		o = bL
		p = as
		r = ah
		q = 18
		goto a
	}
	at = mO
	goto a5
a6:
	fx = at + 8
	fy = K + 12
	dm = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = dm
	*(*int32)(unsafe.Add(a, uint32(fy))) = at
	fz = dm + 4
	*(*int32)(unsafe.Add(a, uint32(fz))) = at
	fB = at
	fC = fz
	fD = dm
	dn = fx
	goto bc
a8:
	m.StepsLeft = b - 1
	mS = Fn5414(m, c, K, ar, 0)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		f = c
		g = K
		h = E
		i = ac
		j = bN
		k = ad
		l = ar
		n = bK
		o = bL
		p = as
		r = ah
		q = 19
		goto a
	}
	bO = mS
	goto a9
ba:
	mV = base.B2i32(bO == 0)
	if bO == 0 {
		Z = bN
		goto b
	}
	fA = mV
	goto bb
bd:
	mX = *(*int32)(unsafe.Add(a, uint32(E+20)))
	mY = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = 0
	bP = mX
	bQ = mY >> 15
	bR = w + 32
	goto be
bf:
	fE = 1
	m.StepsLeft = b - 1
	m0 = Fn5410(m, c, bQ, bP, 53, fE, bR)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == fE {
		f = c
		g = K
		h = E
		i = ac
		j = bP
		k = ad
		l = bQ
		n = bR
		o = dn
		p = as
		r = ah
		q = 20
		goto a
	}
	au = m0
	goto bg
bh:
	fF = au + 8
	fG = K + 12
	do = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = do
	*(*int32)(unsafe.Add(a, uint32(fG))) = au
	fH = do + 4
	*(*int32)(unsafe.Add(a, uint32(fH))) = au
	dA = c
	dB = K
	b9 = E
	dC = ac
	dD = au
	dE = ad
	dF = fH
	dG = do
	dH = fF
	dI = as
	dS = ah
	goto j
bj:
	if bS != 0 {
		ae = c
		aQ = dp
		fQ = dq
		aR = bS
		fR = bT
		fS = bU
		goto bs
	}
	bV = 0
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m4 = base.B2i32(fI&16 == bV)
	if fI&16 == bV {
		goto d1
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fJ = m5
d2:
	bW = fJ + 44
	aP = bV
	dr = m4
	goto bk
d1:
	fJ = bV
	goto d2
bl:
	m.StepsLeft = b - 1
	m7 = Fn5411(m, bW, 36)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		f = c
		g = L
		h = H
		i = bW
		j = aP
		k = dr
		l = bT
		n = bU
		o = aN
		p = aO
		r = ai
		q = 21
		goto a
	}
	I = m7
	goto bm
bn:
	*(*int64)(unsafe.Add(a, uint32(I))) = 1
	na = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fK = na + 68
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = fL + 1
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM
	gu = 4294967295
	*(*int64)(unsafe.Add(a, uint32(I+24))) = gu
	*(*int64)(unsafe.Add(a, uint32(I+16))) = gu
	*(*int32)(unsafe.Add(a, uint32(I+12))) = fL
	ds = I + 32
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	fN = nb & 192
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(fN)
	dt = ds
	du = fN
	dv = fM
	goto bo
bp:
	m.StepsLeft = b - 1
	nd = Fn5516(m, c, L, H, W, I)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		f = c
		g = L
		h = H
		i = I
		j = aP
		k = dt
		l = du
		n = dv
		o = aN
		p = aO
		r = ai
		q = 22
		goto a
	}
	dw = nd
	goto bq
br:
	if dw == 0 {
		Z = aP
		goto b
	}
	fO = L + 12
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = fP
	*(*int32)(unsafe.Add(a, uint32(fO))) = I
	*(*int32)(unsafe.Add(a, uint32(fP+4))) = I
	Z = 1
	goto b
bt:
	if H != 0 {
		goto d3
	}
	fT = -1
d4:
	ni = *(*int32)(unsafe.Add(a, uint32(H+20)))
	av = 0
	bX = fT
	bY = ni
	goto bu
d3:
	nh = *(*int32)(unsafe.Add(a, uint32(H)))
	fT = nh >> 15
	goto d4
bv:
	fU = 0
	m.StepsLeft = b - 1
	nk = Fn5407(m, ae, bX, bY, 14, fU, fU)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		f = ae
		g = L
		h = H
		i = aQ
		j = av
		k = aR
		l = bX
		n = bY
		o = aN
		p = aO
		r = ai
		q = 23
		goto a
	}
	aw = nk
	goto bw
bx:
	fV = aw + 8
	fW = L + 12
	dx = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = dx
	*(*int32)(unsafe.Add(a, uint32(fW))) = aw
	fX = dx + 4
	*(*int32)(unsafe.Add(a, uint32(fX))) = aw
	bZ = fX
	b0 = dx
	b1 = fV
	goto by
bz:
	m.StepsLeft = b - 1
	no = Fn5414(m, ae, L, H, 0)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		f = ae
		g = L
		h = H
		i = aQ
		j = av
		k = aR
		l = aw
		n = bZ
		o = b0
		p = b1
		r = ai
		q = 24
		goto a
	}
	b2 = no
	goto bA
bB:
	if b2 != 0 {
		dA = ae
		dB = L
		b9 = H
		dC = aQ
		dD = av
		dE = aR
		dF = b2
		dG = bZ
		dH = b0
		dI = b1
		dS = ai
		goto j
	}
	Z = av
	goto b
bD:
	b4 = fY
	goto bE
bF:
	fZ = 1
	m.StepsLeft = b - 1
	Fn5416(m, N, U, V, fZ, 0)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == fZ {
		f = N
		g = U
		h = V
		i = ax
		j = b4
		k = ay
		l = b3
		n = aS
		o = aT
		p = aU
		r = aB
		q = 25
		goto a
	}
	goto bG
bH:
	if V != 0 {
		b7 = b4
		dz = b3
		goto bM
	}
	nv = *(*int32)(unsafe.Add(a, uint32(N+8)))
	f0 = *(*int32)(unsafe.Add(a, uint32(nv - -64)))
	if f0 != 0 {
		goto d5
	}
	nw = *(*int32)(unsafe.Add(a, uint32(N+4)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw+36)))
	f1 = nx
d6:
	b5 = f1
	b6 = -1
	goto bI
d5:
	f1 = f0
	goto d6
bJ:
	f2 = 0
	m.StepsLeft = b - 1
	nz = Fn5407(m, N, b5, -1, 14, f2, f2)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		f = N
		g = U
		h = V
		i = ax
		j = b5
		k = ay
		l = b6
		n = aS
		o = aT
		p = aU
		r = aB
		q = 26
		goto a
	}
	az = nz
	goto bK
bL:
	f3 = az + 8
	f4 = U + 12
	dy = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = dy
	*(*int32)(unsafe.Add(a, uint32(f4))) = az
	*(*int32)(unsafe.Add(a, uint32(dy+4))) = az
	aV = N
	ca = U
	aW = V
	dJ = ax
	ga = az
	cb = ay
	cc = b6
	cd = 1
	gb = dy
	gc = f3
	dT = aB
	goto bT
bN:
	m.StepsLeft = b - 1
	nD = Fn5414(m, N, U, V, 0)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		f = N
		g = U
		h = V
		i = ax
		j = b7
		k = ay
		l = dz
		n = aS
		o = aT
		p = aU
		r = aB
		q = 27
		goto a
	}
	b8 = nD
	goto bO
bP:
	nG = base.B2i32(b8 == 0)
	if b8 == 0 {
		Z = b7
		goto b
	}
	f5 = nG
	goto bQ
bR:
	f6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	f7 = f6
	f8 = f6 >> 15
	f9 = 0
	goto bS
bU:
	gd = aW + 20
	nJ = *(*int32)(unsafe.Add(a, uint32(gd)))
	if cb != 0 {
		goto d7
	}
	ge = 0
d8:
	gf = 1
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = (ge|dJ)<<(uint(gf)%32) | gf
	ce = w + 16
	cf = 1
	cg = gd
	ch = nJ
	goto bV
d7:
	ge = 4
	goto d8
bW:
	gg = 1
	m.StepsLeft = b - 1
	nL = Fn5410(m, aV, cc, ch, 64, gg, ce)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == gg {
		f = aV
		g = ca
		h = aW
		i = ce
		j = cf
		k = cb
		l = cc
		n = cd
		o = cg
		p = ch
		r = dT
		q = 28
		goto a
	}
	aX = nL
	goto bX
bY:
	dK = ca + 12
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(aX+8))) = dL
	*(*int32)(unsafe.Add(a, uint32(dK))) = aX
	*(*int32)(unsafe.Add(a, uint32(dL+4))) = aX
	if cd == 0 {
		goto d9
	}
	gh = -1
ea:
	nP = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(w))) = W
	ci = dK
	cj = nP
	dM = gh
	gi = dL
	goto bZ
d9:
	nO = *(*int32)(unsafe.Add(a, uint32(aW)))
	gh = nO >> 15
	goto ea
b0:
	gj = 1
	m.StepsLeft = b - 1
	nR = Fn5410(m, aV, dM, cj, 21, gj, w)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == gj {
		f = aV
		g = ci
		h = cj
		i = dM
		j = cf
		k = gi
		l = cc
		n = cd
		o = cg
		p = ch
		r = dT
		q = 29
		goto a
	}
	ck = nR
	goto b1
b2:
	gk = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ck+8))) = gk
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck
	*(*int32)(unsafe.Add(a, uint32(gk+4))) = ck
	gl = W + 28
	nU = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = nU + 1
	goto b3
b4:
	m.G0 = w + 112
	m.StepsLeft = b
	return Z
}
func Fn6374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, i3, i4, i5, i6, i7, ab, i8, i9, ja, jb, jc, jd, je, jf, jg int32
	var c, S, j, e4, e5, bH, bI, e6, bJ, jh, ji, jj, jk, jl, jm, jn int32
	var p, jo, jp, e7, e8, jq, bK, bL, q, jr, js, e9, fa, fb, dq, bM int32
	var jt, fc, fd, ju, jv, bN, jw, jx, fe, D, ff, jy, fg, fh, fi, T int32
	var K, U, e, jz, fj, jA, jB, fk, jC, jD, jE, jF, dr, jG, a2, ds int32
	var fl, dt, aE, aF, jH, du, fm, bO, dv, fn, dw, dx, jI, fo, jJ, bP int32
	var jK, jL, fp, jM, dy, jN, jO, fq, fr, jP, fs, jQ, Q, jR, jS, jT int32
	var bQ, jU, jV, ft, fu, fv, dz, dA, jW, fw, jX, jY, bR, jZ, fx, j0 int32
	var fy, fz, fA, B, j1, ac, am, aG, j2, fB, j3, fC, j4, fD, fE, dB int32
	var dC, ad, j5, dD, j6, j7, j8, j9, ka, bS, kb, kc, kd, ke, V, fF int32
	var fG, bT, kf, kg, kh, ki, kj, kk, kl, fH, km, fI, kn, bU, dE, ko int32
	var kp, fJ, kq, bV, kr, fK, ks, kt, fL, ku, kv, fM, bW, fN, kw, dF int32
	var fO, kx, ky, fP, bX, kz, kA, kB, kC, kD, kE, kF, bY, kG, kH, kI int32
	var dG, kJ, an, kK, kL, bZ, kM, fQ, kN, b0, aH, kO, fR, fS, b1, kP int32
	var dH, kQ, kR, kS, kT, kU, b2, kV, kW, kX, kY, W, fT, fU, b3, kZ int32
	var k0, k1, k2, k3, k4, k5, fV, k6, fW, k7, b4, dI, k8, k9, fX, la int32
	var b5, lb, fY, lc, ld, fZ, le, lf, f0, b6, f1, lg, dJ, f2, lh, li int32
	var f3, b7, lj, lk, ll, lm, ln, lo, lp, b8, lq, lr, ls, dK, lt, dL int32
	var lu, b9, ca, lv, cb, lw, lx, ly, dM, lz, ag, aI, G, f4, lA, lB int32
	var a3, f5, lC, ao, lD, lE, lF, lG, lH, ap, lI, lJ, lK, lL, lM, lN int32
	var lO, aJ, f6, f7, f8, f9, ga, gb, lP, lQ, lR, lS, lT, lU, lV, dN int32
	var lW, lX, gc, lY, gd, lZ, ge, l3, cc, cd, a4, ce, dO, dP, l4, gf int32
	var l5, l6, cf, l7, dQ, l8, l9, gg, dR, ma, gh, mb, mc, dS, md, me int32
	var mf, gi, gj, gk, gl, mg, mh, mi, mj, mk, ml, aq, mm, mn, mo, mp int32
	var mq, mr, gm, ar, cg, ch, ms, mt, mu, gn, dT, dU, gp, a5, a6, ci int32
	var cj, a7, mv, dV, mw, mx, my, mz, mA, a8, mB, mC, mD, mE, mF, ck int32
	var cl, cm, a9, gq, mG, mH, mI, mJ, mK, mL, mM, dW, mN, mO, gr, mP int32
	var mQ, aK, gs, mR, mS, gt, gu, mT, mU, dX, mV, mW, mX, dY, dZ, d0 int32
	var mY, d1, mZ, m0, m1, gv, gw, gx, gy, gz, m2, m3, m4, m5, m6, m7 int32
	var ba, m8, m9, na, nb, nc, cn, gA, co, cp, cq, nd, ne, gB, gC, gD int32
	var gE, gF, gG, gH, nf, C, ah, aa, gI, cr, aL, cs, ng, nh, ct, ni int32
	var nj, gJ, gK, gL, d2, d3, nk, gM, nl, nm, cu, nn, gN, no, gO, gP int32
	var gQ, X, np, ae, as, cv, gR, nq, gS, nr, gT, gU, cw, gV, d4, cx int32
	var d5, gW, gX, bb, d6, ns, d7, gY, gZ, g, Y, H, bc, g0, cy, cz int32
	var nt, nu, cA, nv, nw, g1, g2, g3, d8, cB, nx, g4, ny, nz, cC, nA int32
	var nB, g5, ai, g6, nC, g7, d9, I, E, aM, nD, bd, cD, g8, nE, g9 int32
	var nF, ha, hb, nG, cE, nH, hc, hd, cF, nI, ea, nJ, nK, nL, nM, nN int32
	var cG, nO, nP, nQ, nR, Z, he, hf, cH, nS, nT, nU, nV, nW, nX, nY int32
	var hg, nZ, hh, n0, cI, eb, n1, n2, hi, n3, cJ, n4, hj, n5, n6, hk int32
	var n7, n8, hl, cK, hm, n9, ec, hn, oa, ob, ho, cL, oc, od, oe, of int32
	var og, oh, oi, cM, oj, ok, ol, ed, om, ee, on, cN, be, oo, bf, op int32
	var oq, or, ef, os, bg, hp, hq, bh, ot, hr, cO, cP, ou, at, ov, ow int32
	var ox, oy, oz, au, oA, oB, oC, oD, oE, oF, oG, aN, hs, ht, hu, hv int32
	var hw, hx, oH, oI, oJ, oK, oL, oM, oN, eg, oO, oP, hy, oQ, hz, oR int32
	var hA, oS, cQ, cR, bi, cS, eh, ei, oT, hB, oU, oV, cT, oW, ej, oX int32
	var oY, hC, ek, oZ, hD, o0, o1, el, o2, o3, o4, hE, hF, hG, hH, o5 int32
	var o6, o7, o8, o9, pa, av, pb, pc, pd, pe, pf, bj, hI, cU, cV, aw int32
	var cW, cX, cY, pg, ph, cZ, pi, ax, pj, pk, pl, pm, pn, ay, po, pp int32
	var pq, pr, ps, pt, pu, aO, hJ, hK, hL, hM, hN, hO, pv, pw, px, py int32
	var pz, pA, pB, em, pC, pD, hP, pE, hQ, pF, hR, pG, c0, c1, bk, c2 int32
	var en, eo, pH, hS, pI, pJ, c3, pK, ep, pL, pM, hT, eq, pN, hU, pO int32
	var pP, er, pQ, pR, pS, hV, hW, hX, hY, pT, pU, pV, pW, pX, pY, az int32
	var pZ, p0, p1, p2, p3, hZ, h0, h1, h2, h3, h4, h5, h6, p4, aj, ak int32
	var aP, bl, bm, bn, F, L, p5, h7, aA, N, J, R, p6, p7, p8, O int32
	var P, p9, c4, qa, bo, qb, es, qc, qd, qe, qf, qg, bp, qh, qi, qj int32
	var qk, ql, c5, c6, c7, bq, h8, qm, qn, qo, qp, qq, qr, qs, et, qt int32
	var qu, h9, qv, qw, aQ, ia, qx, qy, ib, ic, qz, qA, eu, qB, qC, qD int32
	var ev, ew, ex, qE, ey, qF, qG, qH, id, ie, ig, ih, ii, qI, qJ, qK int32
	var qL, qM, qN, br, qO, qP, qQ, qR, qS, ij, qT, bs, qU, ez, qV, qW int32
	var qX, qY, qZ, bt, q0, q1, q2, q3, q4, c8, c9, da, bu, ik, q5, q6 int32
	var q7, q8, q9, ra, rb, eA, rc, rd, il, re, rf, aR, im, rg, rh, in int32
	var io, ri, rj, eB, rk, rl, rm, eC, eD, eE, rn, eF, ro, rp, rq, ip int32
	var iq, ir, is, it, rr, rs, rt, ru, rv, rw, bv, rx, ry, rz, rA, rB int32
	var eG, rC, db, rD, bw, rE, eH, rF, rG, rH, rI, rJ, bx, rK, rL, rM int32
	var rN, rO, dc, dd, de, by, iu, rP, rQ, rR, rS, rT, rU, rV, eI, rW int32
	var rX, iv, rY, rZ, aS, iw, r0, r1, ix, iy, r2, r3, eJ, r4, r5, r6 int32
	var eK, eL, eM, r7, eN, r8, r9, sa, iz, iA, iB, iC, iD, sb, sc, sd int32
	var se, sf, sg, bz, sh, si, sj, sk, sl, iE, sm, bA, sn, eO, so, sp int32
	var sq, sr, ss, bB, st, su, sv, sw, sx, df, dg, dh, bC, iF, sy, sz int32
	var sA, sB, sC, sD, sE, eP, sF, sG, iG, sH, sI, aT, iH, sJ, sK, iI int32
	var iJ, sL, sM, eQ, sN, sO, sP, eR, eS, eT, sQ, eU, sR, sS, sT, iK int32
	var iL, iM, iN, iO, sU, sV, sW, sX, sY, sZ, bD, s0, s1, s2, s3, s4 int32
	var eV, iP, eW, s5, iQ, iR, aU, aV, aW, aX, aY, aZ, aB, a0, s6, d int32
	var k, f, l, n, h, o, i, s7, eX, s8, iS, di, aC, a1, aD, s9 int32
	var iT, iU, iV, bE, bF, bG, dj, ta, tb, dk, tc, iW, td, te, tf, tg int32
	var th, iX, iY, eY, eZ, ti, tj, tk, iZ, i0, e0, dl, dm, dn, tl, tm int32
	var tn, to, e1, i1, e2, tp, do, e3, dp, tq, tr, ts, tt, tu, i2, A int32
	var tv, r, s, t, u, v, w, x, y, z, tw, tx, ty, tz, tA, tB int32
	var af, tC, tD, tE int32
	_, _, _, _, _ = mZ, qF, ro, r8, sR
	al = 0
	i3 = m.G1
	if i3 == 2 {
		goto Y
	}
	c = l0
	S = l1
	j = l2
	e4 = al
	e5 = al
	bH = al
	bI = al
	e6 = al
	bJ = al
Z:
	jh = m.G1
	if jh == 2 {
		goto aa
	}
	p = al
ab:
	jo = m.G1
	if jo == 0 {
		goto ac
	}
	bK = e4
	bL = e5
	q = e6
ad:
	jr = m.G1
	if jr == 0 {
		goto ae
	}
	bM = bL
af:
	jt = m.G1
	fc = 0
	if base.B2i32(jt == fc)|base.B2i32(p == fc) != 0 {
		goto ag
	}
	bN = bK
ah:
	jw = m.G1
	if jw == 0 {
		goto ai
	}
	fe = bN
aj:
	D = fe
	ff = bM
ak:
	jy = m.G1
	if jy == 0 {
		goto al
	}
	T = ff
	K = bH
	U = bI
	e = bJ
am:
	jz = m.G1
	if jz == 0 {
		goto an
	}
	bP = S
ao:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(p == 1) != 0 {
		goto ap
	}
	dy = bP
aq:
	jN = m.G1
	if jN == 0 {
		goto ar
	}
	fr = dy
as:
	jP = m.G1
	if jP == 0 {
		goto at
	}
	fs = fr
au:
	jQ = m.G1
	if jQ == 0 {
		goto av
	}
	Q = fs
aw:
	jR = m.G1
	if jR == 0 {
		goto ax
	}
	bQ = D
ay:
	jU = m.G1
	if jU == 0 {
		goto az
	}
	dA = bQ
aA:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(p == 2) != 0 {
		goto aB
	}
	bR = dA
aC:
	jZ = m.G1
	if jZ == 0 {
		goto aD
	}
	fy = bR
	fz = K
aE:
	fA = fy
	B = fz
aF:
	j1 = m.G1
	if j1 == 0 {
		goto aG
	}
	dB = fA
	dC = T
	ad = U
aH:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(p == 3) != 0 {
		goto aI
	}
	an = dB
aJ:
	kK = m.G1
	if kK == 0 {
		goto aK
	}
	bZ = dC
aL:
	kM = m.G1
	if kM == 0 {
		goto aM
	}
	b0 = an
	aH = bZ
aN:
	kO = m.G1
	if kO == 0 {
		goto aO
	}
	b1 = b0
aP:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(p == 4) != 0 {
		goto aQ
	}
	dL = Q
aR:
	lu = m.G1
	if lu == 0 {
		d = c
		k = dL
		f = j
		l = b1
		n = aH
		h = B
		o = ad
		i = e
		goto a
	}
	b9 = dL
	ca = b1
o:
	lv = m.G1
	if lv != 0 {
		goto aS
	}
	cb = b9 | 2
aT:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(p == 5) != 0 {
		goto aU
	}
	dM = c
aV:
	lz = m.G1
	if lz == 0 {
		goto aW
	}
	ag = dM
	aI = cb
	G = ca
	f4 = aH
aX:
	lA = m.G1
	lB = m.G1
	if lB != 0 {
		goto aY
	}
	a3 = base.B2i32(uint32(G) < 128)
aZ:
	if a3 != 0 {
		goto a0
	}
	f5 = 1
a1:
	if f5 != 0 {
		goto a2
	}
a3:
	mr = m.G1
	if mr == 0 {
		goto a4
	}
	cg = a3
	ch = ad
a5:
	ms = m.G1
	if ms == 0 {
		goto a6
	}
	a5 = ag
	a6 = aI
	ci = j
	cj = cg
	a7 = ch
a7:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(p == 7) != 0 {
		goto a8
	}
a9:
	nc = m.G1
	if nc == 0 {
		gD = a5
		gE = a6
		gF = ci
		gG = cj
		gH = a7
		goto ba
	}
	cn = a5
	gA = a6
	co = ci
	cp = cj
	cq = a7
bb:
	nd = m.G1
	if nd == 0 {
		goto bc
	}
	gC = gA
bd:
	gD = cn
	gE = gC
	gF = co
	gG = cp
	gH = cq
ba:
	nf = m.G1
	if nf == 0 {
		goto be
	}
	C = gD
	ah = gE
	aa = gF
	gI = G
	cr = gG
	aL = B
	cs = gH
bf:
	ng = m.G1
	if ng == 0 {
		goto bg
	}
	ct = gI
bh:
	ni = m.G1
	if ni == 0 {
		goto bi
	}
	d3 = ct
bj:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(p == 8) != 0 {
		goto bk
	}
	cu = d3
bl:
	nn = m.G1
	if nn == 0 {
		goto bm
	}
	gO = cu
	gP = aL
bn:
	gQ = gO
	X = gP
bo:
	np = m.G1
	if np == 0 {
		goto bp
	}
	d4 = C
	cx = ah
	d5 = aa
	gW = gQ
	gX = cr
	bb = X
	d6 = cs
bq:
	ns = m.G1
	if ns == 0 {
		goto br
	}
	gY = gW
	gZ = gX
bs:
	g = d4
	Y = cx
	H = d5
	bc = gY
	g0 = gZ
	cy = bb
	cz = d6
bt:
	nt = m.G1
	if nt == 0 {
		goto bu
	}
	cA = g0
bv:
	nv = m.G1
	if nv == 0 {
		goto bw
	}
	cB = cA
bx:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(p == 9) != 0 {
		goto by
	}
	cC = bc
bz:
	nA = m.G1
	if nA == 0 {
		goto bA
	}
	g5 = cC
bB:
	ai = g5
	g6 = cB
bC:
	nC = m.G1
	if nC == 0 {
		goto bD
	}
	I = g6
	E = cy
	aM = cz
bE:
	nD = m.G1
	if nD == 0 {
		goto bF
	}
	cE = ai
bG:
	nH = m.G1
	if nH == 0 {
		goto bH
	}
	cF = cE
bI:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(p == 10) != 0 {
		goto bJ
	}
	ee = Y
bK:
	on = m.G1
	if on == 0 {
		d = g
		k = ee
		f = H
		l = cF
		n = I
		h = E
		o = aM
		i = e
		goto a
	}
	cN = ee
	be = cF
p:
	oo = m.G1
	if oo != 0 {
		goto bL
	}
	bf = cN | 1
bM:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(p == 11) != 0 {
		goto bN
	}
	ef = aM
bO:
	os = m.G1
	if os == 0 {
		aU = g
		aV = bf
		aW = H
		aX = be
		aY = I
		aZ = E
		aB = ef
		a0 = e
		goto d
	}
	bg = bf
	hp = be
	hq = ef
	bh = e
bP:
	ot = m.G1
	if ot == 0 {
		goto bQ
	}
	cO = hp
	cP = hq
bR:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(p == 12) != 0 {
		goto bS
	}
bT:
	pf = m.G1
	if pf == 0 {
		d = g
		k = bg
		f = H
		l = cO
		n = I
		h = E
		o = cP
		i = bh
		goto a
	}
	bj = g
	hI = bg
	cU = H
	cV = cO
	aw = I
	cW = E
	cX = cP
	cY = bh
bU:
	pg = m.G1
	if pg == 0 {
		goto bV
	}
	cZ = hI
bW:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(p == 13) != 0 {
		goto bX
	}
bY:
	p3 = m.G1
	if p3 == 0 {
		d = bj
		k = cZ
		f = cU
		l = cV
		n = aw
		h = cW
		o = cX
		i = cY
		goto a
	}
	hZ = bj
	h0 = cZ
	h1 = cU
	h2 = cV
	h3 = aw
	h4 = cW
	h5 = cX
	h6 = cY
bZ:
	p4 = m.G1
	if p4 == 0 {
		goto b0
	}
	aj = hZ
	ak = h0
	aP = h1
	bl = h2
	bm = h3
	bn = h4
	F = h5
	L = h6
g:
	p5 = m.G1
	if p5 == 0 {
		goto b1
	}
	N = bl
	J = bm
	R = bn
b2:
	p6 = m.G1
	if p6 == 0 {
		goto b3
	}
	O = aj
	P = aP
b4:
	p9 = m.G1
	if p9 == 0 {
		goto b5
	}
	c4 = ak
b6:
	qa = m.G1
	if qa == 0 {
		goto b7
	}
	bo = c4
b8:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(p == 14) != 0 {
		goto b9
	}
ca:
	qS = m.G1
	if qS == 0 {
		aU = O
		aV = bo
		aW = P
		aX = N
		aY = J
		aZ = R
		aB = F
		a0 = L
		goto d
	}
	ij = bo
cb:
	qT = m.G1
	if qT == 0 {
		goto cc
	}
	bs = ij
cd:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(p == 15) != 0 {
		goto ce
	}
cf:
	rB = m.G1
	if rB == 0 {
		aU = O
		aV = bs
		aW = P
		aX = N
		aY = J
		aZ = R
		aB = F
		a0 = L
		goto d
	}
	eG = bs
cg:
	rC = m.G1
	if rC != 0 {
		goto ch
	}
	db = base.B2i32(eG == 0)
ci:
	rD = m.G1
	if rD == 0 {
		goto cj
	}
	bw = db
ck:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(p == 16) != 0 {
		goto cl
	}
cm:
	sl = m.G1
	if sl == 0 {
		aU = O
		aV = bw
		aW = P
		aX = N
		aY = J
		aZ = R
		aB = F
		a0 = L
		goto d
	}
	iE = bw
cn:
	sm = m.G1
	if sm == 0 {
		goto co
	}
	bA = iE
cp:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(p == 17) != 0 {
		goto cq
	}
cr:
	s4 = m.G1
	if s4 == 0 {
		aU = O
		aV = bA
		aW = P
		aX = N
		aY = J
		aZ = R
		aB = F
		a0 = L
		goto d
	}
	eV = O
	iP = bA
	eW = P
cs:
	s5 = m.G1
	if s5 == 0 {
		goto ct
	}
	iR = iP
cu:
	aU = eV
	aV = iR
	aW = eW
	aX = N
	aY = J
	aZ = R
	aB = F
	a0 = L
d:
	s6 = m.G1
	if s6 == 0 {
		goto cv
	}
	d = aU
	k = aV
	f = aW
	l = aX
	n = aY
	h = aZ
	o = aB
	i = a0
a:
	s7 = m.G1
	if s7 == 0 {
		goto cw
	}
	di = k
	aC = l
	a1 = n
	aD = o
cx:
	s9 = m.G1
	if s9 == 0 {
		goto cy
	}
	bE = di
	bF = f
	bG = h
	dj = i
cz:
	ta = m.G1
	if ta == 0 {
		goto cA
	}
	dk = dj
cB:
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(p == 18) != 0 {
		goto cC
	}
cD:
	te = m.G1
	if te == 0 {
		goto cE
	}
	iY = bE
cF:
	eY = iY
	eZ = dk
cG:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(p == 19) != 0 {
		goto cH
	}
cI:
	tk = m.G1
	if tk == 0 {
		goto cJ
	}
	i0 = eY
cK:
	e0 = i0
	dl = bF
	dm = bG
	dn = eZ
cL:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(p == 20) != 0 {
		goto cM
	}
cN:
	tn = m.G1
	if tn == 0 {
		goto cO
	}
	do = e0
	e3 = aC
	dp = a1
cP:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(p == 21) != 0 {
		goto cQ
	}
cR:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(p == 22) != 0 {
		goto cS
	}
cT:
	tu = m.G1
	if tu != 0 {
		goto cU
	}
	i2 = 0
cV:
	A = i2
c:
	tv = m.G1
	if tv == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 36
	i7 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	i9 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	jd = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	je = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	jf = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	jg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c = i8
	S = jg
	j = i9
	e4 = ja
	e5 = jb
	bH = jc
	bI = jd
	e6 = je
	bJ = jf
	goto Z
b:
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tx))) = z
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA + 4
	tB = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(af))) = r
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(af)+32)) = y
	tC = m.G2
	tD = m.G2
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = tE + 36
	m.StepsLeft = b
	return 0
aa:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	p = jn
	goto ab
ac:
	jp = m.G0
	e7 = jp - 96
	m.G0 = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	jq = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bK = e8
	bL = base.B2i32(uint32(jq) <= uint32(e8))
	q = e7
	goto ad
ae:
	if bL != 0 {
		dq = bL
		goto q
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(c+240))))
	e9 = js & 64
	if e9 != 0 {
		dq = e9
		goto q
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c+32)))
	fb = base.B2i32(uint32(fa) < 2)
	if uint32(fa) < 2 {
		D = bK
		ff = fb
		goto ak
	}
	dq = fb
q:
	bM = dq
	goto af
ag:
	fd = 1
	m.StepsLeft = b - 1
	ju = Fn6358(m, c, fd)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == fd {
		r = c
		s = S
		t = j
		u = bK
		v = bM
		w = bH
		x = bI
		y = bJ
		z = 0
		goto b
	}
	bN = ju
	goto ah
ai:
	if bN != 0 {
		d = c
		k = S
		f = j
		l = bN
		n = bM
		h = bH
		o = bI
		i = bJ
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(c+40)))
	fe = jx
	goto aj
al:
	fg = c + 40
	fh = D + 1
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	T = fi
	K = fh
	U = fg
	e = fi - 13
	goto am
an:
	switch e {
	case 0:
		goto cX
	default:
		bj = c
		hI = S
		cU = j
		cV = D
		aw = T
		cW = K
		cX = U
		cY = e
		goto bU
	case 35, 36, 37, 38, 39, 40, 41, 42:
		goto cY
	case 54:
		C = c
		ah = S
		aa = j
		gI = D
		cr = T
		aL = K
		cs = U
		goto bf
	case 64:
		Q = S
		goto aw
	case 79:
		A = T
		goto c
	case 84:
		goto cZ
	case 85:
		fr = S
		goto as
	case 86:
		d4 = c
		cx = S
		d5 = j
		gW = D
		gX = T
		bb = K
		d6 = U
		goto bq
	case 88:
		goto c0
	case 89:
		goto c1
	case 97:
		goto r
	case 101:
		goto c2
	case 102:
		fs = S
		goto au
	case 103:
		hZ = c
		h0 = S
		h1 = j
		h2 = D
		h3 = T
		h4 = K
		h5 = U
		h6 = e
		goto bZ
	case 105:
		goto c3
	case 107:
	}
	bP = q + 80
	goto ao
cY:
	*(*int32)(unsafe.Add(a, uint32(U))) = D
	fk = c + 240
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	jD = jC & 65471
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(jD)
	jE = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if uint32(D) <= uint32(jE) {
		a2 = D
		goto h
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if jF != 10 {
		a2 = D
		goto h
	}
	dr = D - 1
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if jG != 13 {
		a2 = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = dr
	a2 = dr
h:
	ds = 8
	fl = q + 76
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	dt = 3
	aE = 0
	aF = a2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	du = int32(*(*int8)(unsafe.Add(a, uint32(jH)+uint32(_consts[91]))))
	if du == -1 {
		goto c4
	}
	if ds <= du {
		goto c5
	}
	fm = ds * aE
	bO = fm + du
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(ds)*base.I64_extend_i32_u(aE))>>32) == 0)&base.B2i32(uint32(fm) <= uint32(bO)) == 0 {
		goto c6
	}
c7:
	dv = aF + 1
	if dt < 0 {
		aE = bO
		aF = dv
		goto s
	}
	fn = dt - 1
	if fn != 0 {
		dt = fn
		aE = bO
		aF = dv
		goto s
	}
	dw = bO
	dx = dv
t:
	*(*int32)(unsafe.Add(a, uint32(q+80))) = dx - a2
	jI = *(*int32)(unsafe.Add(a, uint32(q)+80))
	fo = c + 40
	jJ = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = jI + jJ
	A = dw
	goto c
c0:
	A = 27
	goto c
cZ:
	A = 7
	goto c
c3:
	A = 11
	goto c
c1:
	A = 12
	goto c
c2:
	A = 13
	goto c
r:
	A = 10
	goto c
cX:
	fj = 13
	jA = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if uint32(jA) <= uint32(K) {
		A = fj
		goto c
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if jB != 10 {
		A = fj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = D + 2
	goto r
c4:
	dw = aE
	dx = aF
	goto t
c5:
	dw = aE
	dx = aF
	goto t
c6:
	*(*int32)(unsafe.Add(a, uint32(fl))) = 1
	goto c7
ap:
	m.StepsLeft = b - 1
	jL = Fn6380(m, c, bP)
	a = m.M
	b = m.StepsLeft
	fp = 1
	jM = m.G1
	if jM == fp {
		r = c
		s = bP
		t = j
		u = D
		v = T
		w = K
		x = U
		y = e
		z = fp
		goto b
	}
	dy = jL
	goto aq
ar:
	jO = *(*int32)(unsafe.Add(a, uint32(q)+80))
	if jO != 0 {
		goto c8
	}
	fq = 0
c9:
	A = fq
	goto c
c8:
	fq = dy
	goto c9
at:
	A = 8
	goto c
av:
	A = 32
	goto c
ax:
	jS = base.B2i32(1 < uint32(Q))
	if 1 < uint32(Q) {
		d = c
		k = Q
		f = j
		l = jS
		n = T
		h = K
		o = U
		i = e
		goto a
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bQ = base.B2i32(uint32(jT) <= uint32(K))
	goto ay
az:
	if bQ != 0 {
		dz = bQ
		goto u
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(c+240))))
	ft = jV & 64
	if ft != 0 {
		dz = ft
		goto u
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c+32)))
	fv = base.B2i32(uint32(fu) < 2)
	if uint32(fu) < 2 {
		fA = fv
		B = K
		goto aF
	}
	dz = fv
u:
	dA = dz
	goto aA
aB:
	fw = 1
	m.StepsLeft = b - 1
	jX = Fn6358(m, c, fw)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == fw {
		r = c
		s = Q
		t = j
		u = dA
		v = T
		w = K
		x = U
		y = e
		z = 2
		goto b
	}
	bR = jX
	goto aC
aD:
	if bR != 0 {
		d = c
		k = Q
		f = j
		l = bR
		n = T
		h = K
		o = U
		i = e
		goto a
	}
	fx = c + 40
	j0 = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = fx
	fz = j0
	goto aE
aG:
	ac = B + 1
	*(*int32)(unsafe.Add(a, uint32(c+40))) = ac
	am = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aG = base.B2i32(am == 45)
	if aG != 0 {
		dB = am
		dC = ac
		ad = aG
		goto aH
	}
	j2 = base.B2i32(am != 13)
	if am != 13 {
		d = c
		k = j2
		f = j
		l = am
		n = ac
		h = B
		o = aG
		i = e
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c+44)))
	j3 = base.B2i32(uint32(fB) <= uint32(ac))
	if uint32(fB) <= uint32(ac) {
		d = c
		k = j3
		f = j
		l = am
		n = ac
		h = B
		o = aG
		i = e
		goto a
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	j4 = base.B2i32(fC != 10)
	if fC != 10 {
		d = c
		k = j4
		f = j
		l = am
		n = ac
		h = B
		o = aG
		i = e
		goto a
	}
	fD = c + 40
	fE = B + 2
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	d = c
	k = fE
	f = j
	l = fD
	n = ac
	h = B
	o = aG
	i = e
	goto a
aI:
	dD = 0
	j6 = m.G1
	if j6 == 2 {
		goto da
	}
	V = c
	fF = dD
	fG = dD
	bT = 1
db:
	kf = m.G1
	if kf == 2 {
		goto dc
	}
	fH = dD
dd:
	km = m.G1
	if km == 0 {
		goto de
	}
	bU = fF
	dE = fG
df:
	ko = m.G1
	if ko == 0 {
		goto dg
	}
	bV = dE
dh:
	kr = m.G1
	fK = 0
	if base.B2i32(kr == fK)|base.B2i32(fH == fK) != 0 {
		goto di
	}
	fL = bT
dj:
	ku = m.G1
	if ku == 0 {
		goto dk
	}
	fM = bU
dl:
	bW = fM
	fN = bV
dm:
	kw = m.G1
	if kw == 0 {
		goto dn
	}
	fP = fN
do:
	bX = fP
i:
	kz = m.G1
	if kz == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	kJ = m.G1
	if kJ == 1 {
		r = c
		s = Q
		t = j
		u = dB
		v = dC
		w = B
		x = ad
		y = e
		z = 3
		goto b
	}
	an = dG
	goto aJ
da:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 16
	ka = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(bS)))
	kc = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	V = kb
	fF = ke
	fG = kd
	bT = kc
	goto db
dq:
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = 0
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 4
	kF = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = V
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bU
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 16
	dG = 0
	goto j
dc:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 4
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	fH = kl
	goto dd
de:
	fI = *(*int32)(unsafe.Add(a, uint32(V+40)))
	kn = *(*int32)(unsafe.Add(a, uint32(V+44)))
	bU = fI
	dE = base.B2i32(uint32(kn) <= uint32(fI))
	goto df
dg:
	if dE != 0 {
		goto v
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(V+240))))
	if kp&64 != 0 {
		goto v
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(V+32)))
	kq = base.B2i32(uint32(fJ) < 2)
	if uint32(fJ) < 2 {
		bW = bU
		fN = kq
		goto dm
	}
v:
	bV = -1
	goto dh
di:
	m.StepsLeft = b - 1
	ks = Fn6358(m, V, bT)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		goto dq
	}
	fL = ks
	goto dj
dk:
	if fL != 0 {
		bX = bV
		goto i
	}
	kv = *(*int32)(unsafe.Add(a, uint32(V+40)))
	fM = kv
	goto dl
dn:
	dF = bW + 1
	*(*int32)(unsafe.Add(a, uint32(V+40))) = dF
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if fO != 13 {
		bX = fO
		goto i
	}
	kx = *(*int32)(unsafe.Add(a, uint32(V+44)))
	if uint32(kx) <= uint32(dF) {
		goto dr
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if ky != 10 {
		bX = 13
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(V+40))) = bW + 2
	fP = 10
	goto do
dr:
	dG = 13
	goto j
dp:
	dG = bX
	goto j
aK:
	kL = base.B2i32(an == -1)
	if an == -1 {
		d = c
		k = Q
		f = j
		l = an
		n = kL
		h = B
		o = ad
		i = e
		goto a
	}
	bZ = base.B2i32(an != 92)
	goto aL
aM:
	if bZ != 0 {
		ag = c
		aI = Q
		G = an
		f4 = bZ
		goto aX
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c+40)))
	kN = *(*int32)(unsafe.Add(a, uint32(c+44)))
	b0 = fQ
	aH = base.B2i32(uint32(kN) <= uint32(fQ))
	goto aN
aO:
	if aH != 0 {
		b9 = Q
		ca = b0
		goto o
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	fS = base.B2i32(fR|32 != 117)
	if fR|32 != 117 {
		b9 = Q
		ca = fS
		goto o
	}
	b1 = fS
	goto aP
aQ:
	dH = 0
	kQ = m.G1
	if kQ == 2 {
		goto ds
	}
	W = c
	fT = dH
	fU = dH
	b3 = 1
dt:
	kZ = m.G1
	if kZ == 2 {
		goto du
	}
	fV = dH
dv:
	k6 = m.G1
	if k6 == 0 {
		goto dw
	}
	b4 = fT
	dI = fU
dx:
	k8 = m.G1
	if k8 == 0 {
		goto dy
	}
	b5 = dI
dz:
	lb = m.G1
	fY = 0
	if base.B2i32(lb == fY)|base.B2i32(fV == fY) != 0 {
		goto dA
	}
	fZ = b3
dB:
	le = m.G1
	if le == 0 {
		goto dC
	}
	f0 = b4
dD:
	b6 = f0
	f1 = b5
dE:
	lg = m.G1
	if lg == 0 {
		goto dF
	}
	f3 = f1
dG:
	b7 = f3
k:
	lj = m.G1
	if lj == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	lt = m.G1
	if lt == 1 {
		r = c
		s = Q
		t = j
		u = b1
		v = aH
		w = B
		x = ad
		y = e
		z = 4
		goto b
	}
	dL = dK
	goto aR
ds:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 16
	kU = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(b2)))
	kW = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	W = kV
	fT = kY
	fU = kX
	b3 = kW
	goto dt
dI:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = 0
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = W
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = b4
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 16
	dK = 0
	goto l
du:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	fV = k5
	goto dv
dw:
	fW = *(*int32)(unsafe.Add(a, uint32(W+40)))
	k7 = *(*int32)(unsafe.Add(a, uint32(W+44)))
	b4 = fW
	dI = base.B2i32(uint32(k7) <= uint32(fW))
	goto dx
dy:
	if dI != 0 {
		goto w
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(W+240))))
	if k9&64 != 0 {
		goto w
	}
	fX = *(*int32)(unsafe.Add(a, uint32(W+32)))
	la = base.B2i32(uint32(fX) < 2)
	if uint32(fX) < 2 {
		b6 = b4
		f1 = la
		goto dE
	}
w:
	b5 = -1
	goto dz
dA:
	m.StepsLeft = b - 1
	lc = Fn6358(m, W, b3)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		goto dI
	}
	fZ = lc
	goto dB
dC:
	if fZ != 0 {
		b7 = b5
		goto k
	}
	lf = *(*int32)(unsafe.Add(a, uint32(W+40)))
	f0 = lf
	goto dD
dF:
	dJ = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(W+40))) = dJ
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if f2 != 13 {
		b7 = f2
		goto k
	}
	lh = *(*int32)(unsafe.Add(a, uint32(W+44)))
	if uint32(lh) <= uint32(dJ) {
		goto dJ
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if li != 10 {
		b7 = 13
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(W+40))) = b6 + 2
	f3 = 10
	goto dG
dJ:
	dK = 13
	goto l
dH:
	dK = b7
	goto l
aS:
	cb = b9
	goto aT
aU:
	m.StepsLeft = b - 1
	lx = Fn6374(m, c, cb, j)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		r = c
		s = cb
		t = j
		u = ca
		v = aH
		w = B
		x = ad
		y = e
		z = 5
		goto b
	}
	dM = lx
	goto aV
aW:
	A = dM | 128
	goto c
aY:
	a3 = f4
	goto aZ
a0:
	f5 = lA
	goto a1
a2:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(p == 6) != 0 {
		goto dK
	}
dL:
	mq = m.G1
	if mq == 0 {
		d = ag
		k = aI
		f = j
		l = G
		n = a3
		h = B
		o = ad
		i = e
		goto a
	}
	goto a3
dK:
	ao = 0
	lD = m.G1
	if lD == 2 {
		goto dM
	}
	aJ = ag
	f6 = ao
	f7 = ao
	f8 = ao
	f9 = ao
	ga = ao
	gb = ao
dN:
	lP = m.G1
	if lP == 2 {
		goto dO
	}
	dN = ao
dP:
	lW = m.G1
	if lW == 0 {
		goto dQ
	}
	cc = f6
	cd = f7
	a4 = f8
	ce = f9
	dO = ga
	dP = gb
dR:
	l4 = m.G1
	gf = 0
	if base.B2i32(l4 == gf)|base.B2i32(dN == gf) != 0 {
		goto dS
	}
	cf = cc
dT:
	l7 = m.G1
	if l7 != 0 {
		goto dU
	}
	dQ = base.B2i32(0 < cf)
dV:
	l8 = m.G1
	if l8 == 0 {
		goto dW
	}
	dR = ce
dX:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(dN == 1) != 0 {
		goto dY
	}
dZ:
	mc = m.G1
	if mc == 0 {
		goto x
	}
	dS = dR
d0:
	md = m.G1
	if md == 0 {
		goto d1
	}
x:
	mf = m.G1
	if mf == 0 {
		goto d2
	}
y:
	mp = m.G1
	if mp == 1 {
		r = ag
		s = aI
		t = j
		u = G
		v = a3
		w = B
		x = ad
		y = e
		z = 6
		goto b
	}
	goto dL
dM:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 28
	lH = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(lH)))
	lI = *(*int32)(unsafe.Add(a, uint32(ap)))
	lJ = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	lK = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	lL = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	lM = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	lN = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	lO = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aJ = lI
	f6 = lO
	f7 = lJ
	f8 = lK
	f9 = lL
	ga = lM
	gb = lN
	goto dN
z:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = gl
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = gk
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = dO
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = dP
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 28
	goto y
dO:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 4
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	dN = lV
	goto dP
dQ:
	lX = m.G0
	gc = lX - 16
	m.G0 = gc
	lY = *(*int32)(unsafe.Add(a, uint32(aJ+44)))
	gd = aJ + 156
	lZ = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = aJ + 40
	l3 = *(*int32)(unsafe.Add(a, uint32(ge)))
	cc = l3 - 1
	cd = lY
	a4 = gc
	ce = ge
	dO = gd
	dP = lZ
	goto dR
dS:
	m.StepsLeft = b - 1
	l5 = Fn3602(m, cc, cd, dP)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		gi = cc
		gj = cd
		gk = ce
		gl = 0
		goto z
	}
	cf = l5
	goto dT
dU:
	dQ = cd
	goto dV
dW:
	if dQ != 0 {
		dS = ce
		goto d0
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(dO)))
	gg = *(*int32)(unsafe.Add(a, uint32(l9+4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = gg
	dR = gg
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn6231(m, aJ, 0, 16961373, a4)
	a = m.M
	b = m.StepsLeft
	gh = 1
	mb = m.G1
	if mb == gh {
		gi = cf
		gj = dQ
		gk = dR
		gl = gh
		goto z
	}
	goto dZ
d1:
	me = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = cf + me - 1
	goto x
d2:
	m.G0 = a4 + 16
	goto y
a4:
	switch G - 9 {
	case 0:
		goto d3
	case 1:
		goto d4
	case 2:
		goto d5
	case 3:
		goto d6
	case 4:
		goto d7
	default:
		gm = 0
	case 23:
		goto d8
	}
d9:
	ar = gm
e:
	cg = ar
	ch = base.B2i32(ar == 0)
	goto a5
d6:
	gm = 102
	goto d9
d7:
	ar = 114
	goto e
d5:
	ar = 118
	goto e
d3:
	ar = 116
	goto e
d4:
	ar = 110
	goto e
d8:
	ar = 115
	goto e
a6:
	if ch != 0 {
		cn = ag
		gA = aI
		co = j
		cp = cg
		cq = ch
		goto bb
	}
	mt = *(*int32)(unsafe.Add(a, uint32(ag+144)))
	mu = *(*int32)(unsafe.Add(a, uint32(ag+148)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	gn = 16908734
	if G == 127 {
		goto ea
	}
	dT = 16908694
eb:
	if uint32(G) < 32 {
		goto ec
	}
	dU = dT
ed:
	if aI != 0 {
		goto ee
	}
	gp = 16908734
ef:
	a5 = mu
	a6 = gp
	ci = dU
	cj = dT
	a7 = mt
	goto a7
ea:
	dT = gn
	goto eb
ec:
	dU = gn
	goto ed
ee:
	gp = dU
	goto ef
a8:
	dV = 0
	mw = m.G1
	if mw == 2 {
		goto eg
	}
	ck = a5
	cl = a7
	cm = a6
	a9 = q
	gq = dV
eh:
	mG = m.G1
	if mG == 2 {
		goto ei
	}
	dW = dV
ej:
	mN = m.G1
	if mN == 0 {
		goto ek
	}
	aK = gq
	gs = dV
el:
	mR = m.G1
	if mR == 0 {
		goto em
	}
en:
	mS = m.G1
	gt = 0
	if base.B2i32(mS == gt)|base.B2i32(dW == gt) != 0 {
		goto eo
	}
	dX = a9
ep:
	mV = m.G1
	if mV == 0 {
		goto eq
	}
	dY = ck
	dZ = cl
	d0 = cm
er:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(dW == 1) != 0 {
		goto es
	}
A:
	m1 = m.G1
	if m1 == 0 {
		goto et
	}
B:
	nb = m.G1
	if nb == 1 {
		r = a5
		s = a6
		t = ci
		u = G
		v = cj
		w = B
		x = a7
		y = e
		z = 7
		goto b
	}
	goto a9
eg:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 20
	mA = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(mA)))
	mB = *(*int32)(unsafe.Add(a, uint32(a8)))
	mC = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	mE = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	mF = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	ck = mB
	cl = mC
	cm = mD
	a9 = mE
	gq = mF
	goto eh
C:
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = gz
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 4
	m7 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = gv
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = aK
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 20
	goto B
ei:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	dW = mM
	goto ej
ek:
	mO = m.G0
	gr = mO - 16
	m.G0 = gr
	m.StepsLeft = b - 1
	mP = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	aK = gr
	gs = base.B2i32(mQ == 2)
	goto el
em:
	if gs != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = a9
	goto en
eo:
	gu = 0
	m.StepsLeft = b - 1
	mT = Fn3993(m, gu, ck, cl, cm, a9)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		gv = ck
		gw = cl
		gx = cm
		gy = a9
		gz = gu
		goto C
	}
	dX = mT
	goto ep
eq:
	mW = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = dX
	mX = *(*int32)(unsafe.Add(a, _consts[75]))
	dY = mX
	dZ = aK + 12
	d0 = mW
	goto er
es:
	d1 = 1
	m.StepsLeft = b - 1
	mZ = Fn8705(m, d0, dY, d1, dZ)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == d1 {
		gv = dY
		gw = dZ
		gx = d0
		gy = dX
		gz = d1
		goto C
	}
	goto A
et:
	m.G0 = aK + 16
	goto B
bc:
	ne = base.B2i32(uint32(G) < 32)
	if uint32(G) < 32 {
		d = cn
		k = ne
		f = co
		l = G
		n = cp
		h = B
		o = cq
		i = e
		goto a
	}
	gB = base.B2i32(G == 127)
	if G == 127 {
		d = cn
		k = gB
		f = co
		l = G
		n = cp
		h = B
		o = cq
		i = e
		goto a
	}
	gC = gB
	goto bd
be:
	A = G | 128
	goto c
bg:
	nh = *(*int32)(unsafe.Add(a, uint32(C+44)))
	ct = base.B2i32(uint32(nh) <= uint32(aL))
	goto bh
bi:
	if ct != 0 {
		d2 = ct
		goto D
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(C+240))))
	gJ = nj & 64
	if gJ != 0 {
		d2 = gJ
		goto D
	}
	gK = *(*int32)(unsafe.Add(a, uint32(C+32)))
	gL = base.B2i32(uint32(gK) < 2)
	if uint32(gK) < 2 {
		gQ = gL
		X = aL
		goto bo
	}
	d2 = gL
D:
	d3 = d2
	goto bj
bk:
	gM = 1
	m.StepsLeft = b - 1
	nl = Fn6358(m, C, gM)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == gM {
		r = C
		s = ah
		t = aa
		u = d3
		v = cr
		w = aL
		x = cs
		y = e
		z = 8
		goto b
	}
	cu = nl
	goto bl
bm:
	if cu != 0 {
		d = C
		k = ah
		f = aa
		l = cu
		n = cr
		h = aL
		o = cs
		i = e
		goto a
	}
	gN = C + 40
	no = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = gN
	gP = no
	goto bn
bp:
	ae = X + 1
	*(*int32)(unsafe.Add(a, uint32(C+40))) = ae
	as = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	cv = base.B2i32(as != 13)
	if cv == 0 {
		goto eu
	}
	cw = ah & 1
	if cw != 0 {
		d = C
		k = ah
		f = aa
		l = ae
		n = as
		h = X
		o = cw
		i = e
		goto a
	}
	gV = base.B2i32(as == 45)
	if as == 45 {
		g = C
		Y = ah
		H = aa
		bc = ae
		g0 = gV
		cy = X
		cz = cw
		goto bt
	}
	d = C
	k = ah
	f = aa
	l = ae
	n = gV
	h = X
	o = cw
	i = e
	goto a
eu:
	gR = *(*int32)(unsafe.Add(a, uint32(C+44)))
	nq = base.B2i32(uint32(gR) <= uint32(ae))
	if uint32(gR) <= uint32(ae) {
		d = C
		k = nq
		f = aa
		l = ae
		n = as
		h = X
		o = cv
		i = e
		goto a
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	nr = base.B2i32(gS != 10)
	if gS != 10 {
		d = C
		k = nr
		f = aa
		l = ae
		n = as
		h = X
		o = cv
		i = e
		goto a
	}
	gT = C + 40
	gU = X + 2
	*(*int32)(unsafe.Add(a, uint32(gT))) = gU
	d = C
	k = gU
	f = aa
	l = gT
	n = as
	h = X
	o = cv
	i = e
	goto a
br:
	d7 = cx & 1
	if d7 != 0 {
		d = d4
		k = cx
		f = d5
		l = bb
		n = d7
		h = bb
		o = d6
		i = e
		goto a
	}
	gY = bb
	gZ = d7
	goto bs
bu:
	nu = *(*int32)(unsafe.Add(a, uint32(g+44)))
	cA = base.B2i32(uint32(nu) <= uint32(bc))
	goto bv
bw:
	if cA != 0 {
		d8 = cA
		goto E
	}
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(g+240))))
	g1 = nw & 64
	if g1 != 0 {
		d8 = g1
		goto E
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	g3 = base.B2i32(uint32(g2) < 2)
	if uint32(g2) < 2 {
		ai = bc
		g6 = g3
		goto bC
	}
	d8 = g3
E:
	cB = d8
	goto bx
by:
	g4 = 1
	m.StepsLeft = b - 1
	ny = Fn6358(m, g, g4)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == g4 {
		r = g
		s = Y
		t = H
		u = bc
		v = cB
		w = cy
		x = cz
		y = e
		z = 9
		goto b
	}
	cC = ny
	goto bz
bA:
	if cC != 0 {
		d = g
		k = Y
		f = H
		l = cC
		n = cB
		h = cy
		o = cz
		i = e
		goto a
	}
	nB = *(*int32)(unsafe.Add(a, uint32(g+40)))
	g5 = nB
	goto bB
bD:
	g7 = ai + 1
	*(*int32)(unsafe.Add(a, uint32(g+40))) = g7
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if d9 != 63 {
		I = d9
		E = g7
		aM = base.B2i32(d9 == 92)
		goto bE
	}
	A = 127
	goto c
bF:
	if aM != 0 {
		nG = *(*int32)(unsafe.Add(a, uint32(g+44)))
		cE = base.B2i32(uint32(nG) <= uint32(E))
		goto bG
	}
	bd = 13
	cD = base.B2i32(I != bd)
	if I != bd {
		bg = Y
		hp = ai
		hq = bd
		bh = cD
		goto bP
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(g+44)))
	nE = base.B2i32(uint32(g8) <= uint32(E))
	if uint32(g8) <= uint32(E) {
		aj = g
		ak = Y
		aP = H
		bl = ai
		bm = nE
		bn = E
		F = bd
		L = cD
		goto g
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	nF = base.B2i32(g9 != 10)
	if g9 != 10 {
		aj = g
		ak = Y
		aP = H
		bl = ai
		bm = nF
		bn = E
		F = bd
		L = cD
		goto g
	}
	ha = g + 40
	hb = ai + 2
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb
	aj = g
	ak = Y
	aP = H
	bl = hb
	bm = ha
	bn = E
	F = 10
	L = cD
	goto g
bH:
	if cE != 0 {
		cN = Y
		be = cE
		goto p
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	hd = base.B2i32(hc|32 != 117)
	if hc|32 != 117 {
		cN = Y
		be = hd
		goto p
	}
	cF = hd
	goto bI
bJ:
	ea = 0
	nJ = m.G1
	if nJ == 2 {
		goto ev
	}
	Z = g
	he = ea
	hf = ea
	cH = 1
ew:
	nS = m.G1
	if nS == 2 {
		goto ex
	}
	hg = ea
ey:
	nZ = m.G1
	if nZ == 0 {
		goto ez
	}
	cI = he
	eb = hf
eA:
	n1 = m.G1
	if n1 == 0 {
		goto eB
	}
	cJ = eb
eC:
	n4 = m.G1
	hj = 0
	if base.B2i32(n4 == hj)|base.B2i32(hg == hj) != 0 {
		goto eD
	}
	hk = cH
eE:
	n7 = m.G1
	if n7 == 0 {
		goto eF
	}
	hl = cI
eG:
	cK = hl
	hm = cJ
eH:
	n9 = m.G1
	if n9 == 0 {
		goto eI
	}
	ho = hm
eJ:
	cL = ho
m:
	oc = m.G1
	if oc == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	om = m.G1
	if om == 1 {
		r = g
		s = Y
		t = H
		u = cF
		v = I
		w = E
		x = aM
		y = e
		z = 10
		goto b
	}
	ee = ed
	goto bK
ev:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 16
	nN = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(cG)))
	nP = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	Z = nO
	he = nR
	hf = nQ
	cH = nP
	goto ew
eL:
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = 0
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 4
	oi = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = Z
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = cI
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + 16
	ed = 0
	goto n
ex:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 4
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	hg = nY
	goto ey
ez:
	hh = *(*int32)(unsafe.Add(a, uint32(Z+40)))
	n0 = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	cI = hh
	eb = base.B2i32(uint32(n0) <= uint32(hh))
	goto eA
eB:
	if eb != 0 {
		goto F
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+240))))
	if n2&64 != 0 {
		goto F
	}
	hi = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	n3 = base.B2i32(uint32(hi) < 2)
	if uint32(hi) < 2 {
		cK = cI
		hm = n3
		goto eH
	}
F:
	cJ = -1
	goto eC
eD:
	m.StepsLeft = b - 1
	n5 = Fn6358(m, Z, cH)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		goto eL
	}
	hk = n5
	goto eE
eF:
	if hk != 0 {
		cL = cJ
		goto m
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(Z+40)))
	hl = n8
	goto eG
eI:
	ec = cK + 1
	*(*int32)(unsafe.Add(a, uint32(Z+40))) = ec
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if hn != 13 {
		cL = hn
		goto m
	}
	oa = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	if uint32(oa) <= uint32(ec) {
		goto eM
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if ob != 10 {
		cL = 13
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(Z+40))) = cK + 2
	ho = 10
	goto eJ
eM:
	ed = 13
	goto n
eK:
	ed = cL
	goto n
bL:
	bf = cN
	goto bM
bN:
	m.StepsLeft = b - 1
	oq = Fn6374(m, g, bf, H)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		r = g
		s = bf
		t = H
		u = be
		v = I
		w = E
		x = aM
		y = e
		z = 11
		goto b
	}
	ef = oq
	goto bO
bQ:
	hr = base.B2i32(0 <= base.I32_extend8_s(I))
	if 0 <= base.I32_extend8_s(I) {
		aj = g
		ak = bg
		aP = H
		bl = hr
		bm = I
		bn = E
		F = I
		L = bh
		goto g
	}
	cO = hr
	cP = I
	goto bR
bS:
	at = 0
	ov = m.G1
	if ov == 2 {
		goto eN
	}
	aN = g
	hs = at
	ht = at
	hu = at
	hv = at
	hw = at
	hx = at
eO:
	oH = m.G1
	if oH == 2 {
		goto eP
	}
	eg = at
eQ:
	oO = m.G1
	if oO == 0 {
		goto eR
	}
	cQ = hs
	cR = ht
	bi = hu
	cS = hv
	eh = hw
	ei = hx
eS:
	oT = m.G1
	hB = 0
	if base.B2i32(oT == hB)|base.B2i32(eg == hB) != 0 {
		goto eT
	}
	cT = cQ
eU:
	oW = m.G1
	if oW != 0 {
		goto eV
	}
	ej = base.B2i32(0 < cT)
eW:
	oX = m.G1
	if oX == 0 {
		goto eX
	}
	ek = cS
eY:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(eg == 1) != 0 {
		goto eZ
	}
e0:
	o1 = m.G1
	if o1 == 0 {
		goto G
	}
	el = ek
e1:
	o2 = m.G1
	if o2 == 0 {
		goto e2
	}
G:
	o4 = m.G1
	if o4 == 0 {
		goto e3
	}
H:
	pe = m.G1
	if pe == 1 {
		r = g
		s = bg
		t = H
		u = cO
		v = I
		w = E
		x = cP
		y = bh
		z = 12
		goto b
	}
	goto bT
eN:
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy - 28
	oz = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(oz)))
	oA = *(*int32)(unsafe.Add(a, uint32(au)))
	oB = *(*int32)(unsafe.Add(a, uint32(au)+8))
	oC = *(*int32)(unsafe.Add(a, uint32(au)+12))
	oD = *(*int32)(unsafe.Add(a, uint32(au)+16))
	oE = *(*int32)(unsafe.Add(a, uint32(au)+20))
	oF = *(*int32)(unsafe.Add(a, uint32(au)+24))
	oG = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aN = oA
	hs = oG
	ht = oB
	hu = oC
	hv = oD
	hw = oE
	hx = oF
	goto eO
I:
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = hH
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 + 4
	pa = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aN
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = hE
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = hF
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = hG
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = eh
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = ei
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd + 28
	goto H
eP:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 4
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	eg = oN
	goto eQ
eR:
	oP = m.G0
	hy = oP - 16
	m.G0 = hy
	oQ = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	hz = aN + 156
	oR = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = aN + 40
	oS = *(*int32)(unsafe.Add(a, uint32(hA)))
	cQ = oS - 1
	cR = oQ
	bi = hy
	cS = hA
	eh = hz
	ei = oR
	goto eS
eT:
	m.StepsLeft = b - 1
	oU = Fn3602(m, cQ, cR, ei)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		hE = cQ
		hF = cR
		hG = cS
		hH = 0
		goto I
	}
	cT = oU
	goto eU
eV:
	ej = cR
	goto eW
eX:
	if ej != 0 {
		el = cS
		goto e1
	}
	oY = *(*int32)(unsafe.Add(a, uint32(eh)))
	hC = *(*int32)(unsafe.Add(a, uint32(oY+4)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = hC
	ek = hC
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn6231(m, aN, 0, 16961373, bi)
	a = m.M
	b = m.StepsLeft
	hD = 1
	o0 = m.G1
	if o0 == hD {
		hE = cT
		hF = ej
		hG = ek
		hH = hD
		goto I
	}
	goto e0
e2:
	o3 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = cT + o3 - 1
	goto G
e3:
	m.G0 = bi + 16
	goto H
bV:
	ph = base.B2i32(0 <= base.I32_extend8_s(aw))
	if 0 <= base.I32_extend8_s(aw) {
		A = aw
		goto c
	}
	cZ = ph
	goto bW
bX:
	ax = 0
	pj = m.G1
	if pj == 2 {
		goto e4
	}
	aO = bj
	hJ = ax
	hK = ax
	hL = ax
	hM = ax
	hN = ax
	hO = ax
e5:
	pv = m.G1
	if pv == 2 {
		goto e6
	}
	em = ax
e7:
	pC = m.G1
	if pC == 0 {
		goto e8
	}
	c0 = hJ
	c1 = hK
	bk = hL
	c2 = hM
	en = hN
	eo = hO
e9:
	pH = m.G1
	hS = 0
	if base.B2i32(pH == hS)|base.B2i32(em == hS) != 0 {
		goto fa
	}
	c3 = c0
fb:
	pK = m.G1
	if pK != 0 {
		goto fc
	}
	ep = base.B2i32(0 < c3)
fd:
	pL = m.G1
	if pL == 0 {
		goto fe
	}
	eq = c2
ff:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(em == 1) != 0 {
		goto fg
	}
fh:
	pP = m.G1
	if pP == 0 {
		goto J
	}
	er = eq
fi:
	pQ = m.G1
	if pQ == 0 {
		goto fj
	}
J:
	pS = m.G1
	if pS == 0 {
		goto fk
	}
K:
	p2 = m.G1
	if p2 == 1 {
		r = bj
		s = cZ
		t = cU
		u = cV
		v = aw
		w = cW
		x = cX
		y = cY
		z = 13
		goto b
	}
	goto bY
e4:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 28
	pn = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(pn)))
	po = *(*int32)(unsafe.Add(a, uint32(ay)))
	pp = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	pq = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	pr = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	ps = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	pt = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	pu = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	aO = po
	hJ = pu
	hK = pp
	hL = pq
	hM = pr
	hN = ps
	hO = pt
	goto e5
L:
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = hY
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 4
	pY = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aO
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = hV
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = hW
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = hX
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = en
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = eo
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 + 28
	goto K
e6:
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py - 4
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	em = pB
	goto e7
e8:
	pD = m.G0
	hP = pD - 16
	m.G0 = hP
	pE = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	hQ = aO + 156
	pF = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = aO + 40
	pG = *(*int32)(unsafe.Add(a, uint32(hR)))
	c0 = pG - 1
	c1 = pE
	bk = hP
	c2 = hR
	en = hQ
	eo = pF
	goto e9
fa:
	m.StepsLeft = b - 1
	pI = Fn3602(m, c0, c1, eo)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		hV = c0
		hW = c1
		hX = c2
		hY = 0
		goto L
	}
	c3 = pI
	goto fb
fc:
	ep = c1
	goto fd
fe:
	if ep != 0 {
		er = c2
		goto fi
	}
	pM = *(*int32)(unsafe.Add(a, uint32(en)))
	hT = *(*int32)(unsafe.Add(a, uint32(pM+4)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = hT
	eq = hT
	goto ff
fg:
	m.StepsLeft = b - 1
	Fn6231(m, aO, 0, 16961373, bk)
	a = m.M
	b = m.StepsLeft
	hU = 1
	pO = m.G1
	if pO == hU {
		hV = c3
		hW = ep
		hX = eq
		hY = hU
		goto L
	}
	goto fh
fj:
	pR = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = c3 + pR - 1
	goto J
fk:
	m.G0 = bk + 16
	goto K
b0:
	A = 9
	goto c
b1:
	switch F - 9 {
	case 0:
		goto fl
	case 1:
		goto fm
	case 2:
		goto fn
	case 3:
		goto fo
	case 4:
		goto fp
	default:
		h7 = 0
	case 23:
		goto fq
	}
fr:
	aA = h7
f:
	N = base.B2i32(F != 127) & base.B2i32(31 < uint32(F))
	J = aA
	R = base.B2i32(aA == 0)
	goto b2
fo:
	h7 = 102
	goto fr
fp:
	aA = 114
	goto f
fn:
	aA = 118
	goto f
fl:
	aA = 116
	goto f
fm:
	aA = 110
	goto f
fq:
	aA = 115
	goto f
b3:
	if R != 0 {
		eV = aj
		iP = ak
		eW = aP
		goto cs
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(aj+144)))
	p8 = *(*int32)(unsafe.Add(a, uint32(aj+148)))
	O = p8
	P = p7
	goto b4
b5:
	if N != 0 {
		eG = ak
		goto cg
	}
	c4 = base.B2i32(ak == 0)
	goto b6
b7:
	if c4 != 0 {
		ij = c4
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = J
	bo = q - -64
	goto b8
b9:
	es = 0
	qc = m.G1
	if qc == 2 {
		goto fs
	}
	c5 = O
	c6 = P
	c7 = 16908734
	bq = bo
	h8 = es
ft:
	qm = m.G1
	if qm == 2 {
		goto fu
	}
	et = es
fv:
	qt = m.G1
	if qt == 0 {
		goto fw
	}
	aQ = h8
	ia = es
fx:
	qx = m.G1
	if qx == 0 {
		goto fy
	}
fz:
	qy = m.G1
	ib = 0
	if base.B2i32(qy == ib)|base.B2i32(et == ib) != 0 {
		goto fA
	}
	eu = bq
fB:
	qB = m.G1
	if qB == 0 {
		goto fC
	}
	ev = c5
	ew = c6
	ex = c7
fD:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(et == 1) != 0 {
		goto fE
	}
M:
	qH = m.G1
	if qH == 0 {
		goto fF
	}
N:
	qR = m.G1
	if qR == 1 {
		r = O
		s = bo
		t = P
		u = N
		v = J
		w = R
		x = F
		y = L
		z = 14
		goto b
	}
	goto ca
fs:
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf - 20
	qg = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(qg)))
	qh = *(*int32)(unsafe.Add(a, uint32(bp)))
	qi = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	qj = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	qk = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ql = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	c5 = qh
	c6 = qi
	c7 = qj
	bq = qk
	h8 = ql
	goto ft
O:
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = ii
	qK = m.G2
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = qM + 4
	qN = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(br))) = id
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = ie
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = ig
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ih
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = aQ
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ + 20
	goto N
fu:
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp - 4
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	et = qs
	goto fv
fw:
	qu = m.G0
	h9 = qu - 16
	m.G0 = h9
	m.StepsLeft = b - 1
	qv = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	aQ = h9
	ia = base.B2i32(qw == 2)
	goto fx
fy:
	if ia != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bq
	goto fz
fA:
	ic = 0
	m.StepsLeft = b - 1
	qz = Fn3993(m, ic, c5, c6, c7, bq)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		id = c5
		ie = c6
		ig = c7
		ih = bq
		ii = ic
		goto O
	}
	eu = qz
	goto fB
fC:
	qC = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = eu
	qD = *(*int32)(unsafe.Add(a, _consts[75]))
	ev = qD
	ew = aQ + 12
	ex = qC
	goto fD
fE:
	ey = 1
	m.StepsLeft = b - 1
	qF = Fn8705(m, ex, ev, ey, ew)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == ey {
		id = ev
		ie = ew
		ig = ex
		ih = eu
		ii = ey
		goto O
	}
	goto M
fF:
	m.G0 = aQ + 16
	goto N
cc:
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = J
	bs = q + 48
	goto cd
ce:
	ez = 0
	qV = m.G1
	if qV == 2 {
		goto fG
	}
	c8 = O
	c9 = P
	da = 16908877
	bu = bs
	ik = ez
fH:
	q5 = m.G1
	if q5 == 2 {
		goto fI
	}
	eA = ez
fJ:
	rc = m.G1
	if rc == 0 {
		goto fK
	}
	aR = ik
	im = ez
fL:
	rg = m.G1
	if rg == 0 {
		goto fM
	}
fN:
	rh = m.G1
	in = 0
	if base.B2i32(rh == in)|base.B2i32(eA == in) != 0 {
		goto fO
	}
	eB = bu
fP:
	rk = m.G1
	if rk == 0 {
		goto fQ
	}
	eC = c8
	eD = c9
	eE = da
fR:
	rn = m.G1
	if base.B2i32(rn == 0)|base.B2i32(eA == 1) != 0 {
		goto fS
	}
P:
	rq = m.G1
	if rq == 0 {
		goto fT
	}
Q:
	rA = m.G1
	if rA == 1 {
		r = O
		s = bs
		t = P
		u = N
		v = J
		w = R
		x = F
		y = L
		z = 15
		goto b
	}
	goto cf
fG:
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY - 20
	qZ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	q1 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	q2 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	q3 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	q4 = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	c8 = q0
	c9 = q1
	da = q2
	bu = q3
	ik = q4
	goto fH
R:
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = it
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 4
	rw = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ip
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = iq
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = ir
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = is
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = aR
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 20
	goto Q
fI:
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 - 4
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	eA = rb
	goto fJ
fK:
	rd = m.G0
	il = rd - 16
	m.G0 = il
	m.StepsLeft = b - 1
	re = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	aR = il
	im = base.B2i32(rf == 2)
	goto fL
fM:
	if im != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bu
	goto fN
fO:
	io = 0
	m.StepsLeft = b - 1
	ri = Fn3993(m, io, c8, c9, da, bu)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		ip = c8
		iq = c9
		ir = da
		is = bu
		it = io
		goto R
	}
	eB = ri
	goto fP
fQ:
	rl = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = eB
	rm = *(*int32)(unsafe.Add(a, _consts[75]))
	eC = rm
	eD = aR + 12
	eE = rl
	goto fR
fS:
	eF = 1
	m.StepsLeft = b - 1
	ro = Fn8705(m, eE, eC, eF, eD)
	a = m.M
	b = m.StepsLeft
	rp = m.G1
	if rp == eF {
		ip = eC
		iq = eD
		ir = eE
		is = eB
		it = eF
		goto R
	}
	goto P
fT:
	m.G0 = aR + 16
	goto Q
ch:
	db = eG
	goto ci
cj:
	if db != 0 {
		iE = db
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = J
	bw = q + 32
	goto ck
cl:
	eH = 0
	rF = m.G1
	if rF == 2 {
		goto fU
	}
	dc = O
	dd = P
	de = 16908771
	by = bw
	iu = eH
fV:
	rP = m.G1
	if rP == 2 {
		goto fW
	}
	eI = eH
fX:
	rW = m.G1
	if rW == 0 {
		goto fY
	}
	aS = iu
	iw = eH
fZ:
	r0 = m.G1
	if r0 == 0 {
		goto f0
	}
f1:
	r1 = m.G1
	ix = 0
	if base.B2i32(r1 == ix)|base.B2i32(eI == ix) != 0 {
		goto f2
	}
	eJ = by
f3:
	r4 = m.G1
	if r4 == 0 {
		goto f4
	}
	eK = dc
	eL = dd
	eM = de
f5:
	r7 = m.G1
	if base.B2i32(r7 == 0)|base.B2i32(eI == 1) != 0 {
		goto f6
	}
S:
	sa = m.G1
	if sa == 0 {
		goto f7
	}
T:
	sk = m.G1
	if sk == 1 {
		r = O
		s = bw
		t = P
		u = N
		v = J
		w = R
		x = F
		y = L
		z = 16
		goto b
	}
	goto cm
fU:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 20
	rJ = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rK = *(*int32)(unsafe.Add(a, uint32(bx)))
	rL = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	rM = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	rN = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	rO = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	dc = rK
	dd = rL
	de = rM
	by = rN
	iu = rO
	goto fV
U:
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = iD
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf + 4
	sg = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = iz
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = iA
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = iB
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = iC
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = aS
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj + 20
	goto T
fW:
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS - 4
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	eI = rV
	goto fX
fY:
	rX = m.G0
	iv = rX - 16
	m.G0 = iv
	m.StepsLeft = b - 1
	rY = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	aS = iv
	iw = base.B2i32(rZ == 2)
	goto fZ
f0:
	if iw != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = by
	goto f1
f2:
	iy = 0
	m.StepsLeft = b - 1
	r2 = Fn3993(m, iy, dc, dd, de, by)
	a = m.M
	b = m.StepsLeft
	r3 = m.G1
	if r3 == 1 {
		iz = dc
		iA = dd
		iB = de
		iC = by
		iD = iy
		goto U
	}
	eJ = r2
	goto f3
f4:
	r5 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = eJ
	r6 = *(*int32)(unsafe.Add(a, _consts[75]))
	eK = r6
	eL = aS + 12
	eM = r5
	goto f5
f6:
	eN = 1
	m.StepsLeft = b - 1
	r8 = Fn8705(m, eM, eK, eN, eL)
	a = m.M
	b = m.StepsLeft
	r9 = m.G1
	if r9 == eN {
		iz = eK
		iA = eL
		iB = eM
		iC = eJ
		iD = eN
		goto U
	}
	goto S
f7:
	m.G0 = aS + 16
	goto T
co:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = J
	bA = q + 16
	goto cp
cq:
	eO = 0
	so = m.G1
	if so == 2 {
		goto f8
	}
	df = O
	dg = P
	dh = 16908811
	bC = bA
	iF = eO
f9:
	sy = m.G1
	if sy == 2 {
		goto ga
	}
	eP = eO
gb:
	sF = m.G1
	if sF == 0 {
		goto gc
	}
	aT = iF
	iH = eO
gd:
	sJ = m.G1
	if sJ == 0 {
		goto ge
	}
gf:
	sK = m.G1
	iI = 0
	if base.B2i32(sK == iI)|base.B2i32(eP == iI) != 0 {
		goto gg
	}
	eQ = bC
gh:
	sN = m.G1
	if sN == 0 {
		goto gi
	}
	eR = df
	eS = dg
	eT = dh
gj:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(eP == 1) != 0 {
		goto gk
	}
V:
	sT = m.G1
	if sT == 0 {
		goto gl
	}
W:
	s3 = m.G1
	if s3 == 1 {
		r = O
		s = bA
		t = P
		u = N
		v = J
		w = R
		x = F
		y = L
		z = 17
		goto b
	}
	goto cr
f8:
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 20
	ss = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ss)))
	st = *(*int32)(unsafe.Add(a, uint32(bB)))
	su = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	sv = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	sw = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	sx = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	df = st
	dg = su
	dh = sv
	bC = sw
	iF = sx
	goto f9
X:
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = iO
	sW = m.G2
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sW))) = sY + 4
	sZ = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = iK
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = iL
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = iM
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = iN
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = aT
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 + 20
	goto W
ga:
	sz = m.G2
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sB - 4
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	eP = sE
	goto gb
gc:
	sG = m.G0
	iG = sG - 16
	m.G0 = iG
	m.StepsLeft = b - 1
	sH = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	aT = iG
	iH = base.B2i32(sI == 2)
	goto gd
ge:
	if iH != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bC
	goto gf
gg:
	iJ = 0
	m.StepsLeft = b - 1
	sL = Fn3993(m, iJ, df, dg, dh, bC)
	a = m.M
	b = m.StepsLeft
	sM = m.G1
	if sM == 1 {
		iK = df
		iL = dg
		iM = dh
		iN = bC
		iO = iJ
		goto X
	}
	eQ = sL
	goto gh
gi:
	sO = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = eQ
	sP = *(*int32)(unsafe.Add(a, _consts[75]))
	eR = sP
	eS = aT + 12
	eT = sO
	goto gj
gk:
	eU = 1
	m.StepsLeft = b - 1
	sR = Fn8705(m, eT, eR, eU, eS)
	a = m.M
	b = m.StepsLeft
	sS = m.G1
	if sS == eU {
		iK = eR
		iL = eS
		iM = eT
		iN = eQ
		iO = eU
		goto X
	}
	goto V
gl:
	m.G0 = aT + 16
	goto W
ct:
	iQ = base.B2i32(N == 0)
	if N == 0 {
		d = eV
		k = iQ
		f = eW
		l = N
		n = J
		h = R
		o = F
		i = L
		goto a
	}
	iR = iQ
	goto cu
cv:
	A = aB & 159
	goto c
cw:
	eX = d + 40
	s8 = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = f
	iS = *(*int32)(unsafe.Add(a, uint32(d+184)))
	di = base.B2i32(iS == 0)
	aC = eX
	a1 = s8 - f
	aD = iS
	goto cx
cy:
	if di != 0 {
		e0 = di
		dl = f
		dm = h
		dn = i
		goto cL
	}
	iT = d + 48
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = f - iU
	bE = iU
	bF = iV
	bG = iT
	dj = base.B2i32(iV <= 0)
	goto cz
cA:
	if dj != 0 {
		eY = bE
		eZ = dj
		goto cG
	}
	tb = *(*int32)(unsafe.Add(a, uint32(d+156)))
	dk = tb
	goto cB
cC:
	iW = 0
	m.StepsLeft = b - 1
	Fn6363(m, d, aD, bE, bF, dk, iW, iW)
	a = m.M
	b = m.StepsLeft
	td = m.G1
	if td == 1 {
		r = d
		s = bE
		t = bF
		u = aC
		v = a1
		w = bG
		x = aD
		y = dk
		z = 18
		goto b
	}
	goto cD
cE:
	tf = *(*int32)(unsafe.Add(a, uint32(d+144)))
	*(*int32)(unsafe.Add(a, uint32(d+196))) = tf
	tg = *(*int32)(unsafe.Add(a, uint32(d+40)))
	th = *(*int32)(unsafe.Add(a, uint32(d+36)))
	iX = tg - th
	*(*int32)(unsafe.Add(a, uint32(d+200))) = iX
	iY = iX
	goto cF
cH:
	m.StepsLeft = b - 1
	Fn6199(m, d, 321, 8863)
	a = m.M
	b = m.StepsLeft
	tj = m.G1
	if tj == 1 {
		r = d
		s = eY
		t = bF
		u = aC
		v = a1
		w = bG
		x = aD
		y = eZ
		z = 19
		goto b
	}
	goto cI
cJ:
	iZ = *(*int32)(unsafe.Add(a, uint32(d+40)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = iZ
	i0 = iZ
	goto cK
cM:
	m.StepsLeft = b - 1
	Fn6200(m, d, 321, 8866)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		r = d
		s = e0
		t = dl
		u = aC
		v = a1
		w = dm
		x = aD
		y = dn
		z = 20
		goto b
	}
	goto cN
cO:
	to = *(*int32)(unsafe.Add(a, uint32(aC)))
	e1 = a1 + to
	*(*int32)(unsafe.Add(a, uint32(aC))) = e1
	i1 = *(*int32)(unsafe.Add(a, uint32(d+144)))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = i1
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = i1
	e2 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	*(*int32)(unsafe.Add(a, uint32(q)+92)) = e1 - e2
	tp = *(*int32)(unsafe.Add(a, uint32(d+48)))
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = tp - e2
	do = q + 80
	e3 = e2
	dp = e1
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn6212(m, d, do, 16782867)
	a = m.M
	b = m.StepsLeft
	tr = m.G1
	if tr == 1 {
		r = d
		s = do
		t = dl
		u = e3
		v = dp
		w = dm
		x = aD
		y = dn
		z = 21
		goto b
	}
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn6200(m, d, 321, 8457)
	a = m.M
	b = m.StepsLeft
	tt = m.G1
	if tt == 1 {
		r = d
		s = do
		t = dl
		u = e3
		v = dp
		w = dm
		x = aD
		y = dn
		z = 22
		goto b
	}
	goto cT
cU:
	i2 = dp
	goto cV
cW:
	m.G0 = q + 96
	m.StepsLeft = b
	return A
}
func Fn6459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, gZ, g0, g1, g2, g3, J, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, c, f, d, dp, ao, dq, dr, ap, ds int32
	var aq, U, ar, dt, Z, aa, ab, hk, hl, hm, hn, ho, hp, hq, h, hr int32
	var hs, du, dv, b9, ht, dw, hu, dx, as, H, V, ac, ag, hv, hw, hx int32
	var aZ, hy, dy, dz, dA, ax, a0, dB, hz, dC, ah, a1, hA, dD, dE, dF int32
	var ca, cb, hB, dG, hC, hD, cc, hE, dH, cd, dI, dJ, dK, dL, W, L int32
	var hF, dM, hG, hH, ce, hI, a2, ay, P, g, hJ, hK, a3, hL, hM, hN int32
	var hO, hP, hQ, dN, hR, hS, a4, cf, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var dO, h1, h2, dP, h3, h4, h5, h6, h7, h8, h9, dQ, ia, ib, ic, dR int32
	var dS, id, az, ie, dT, dU, dV, dW, ig, ih, aA, a5, a6, ii, ij, ik int32
	var il, im, in, io, ip, cg, iq, ir, is, it, iu, iv, iw, dX, ix, iy int32
	var a7, iz, dY, iA, dZ, d0, iB, iC, iD, iE, iF, iG, iH, iI, d1, iJ int32
	var iK, iL, iM, iN, d2, iO, a8, iP, d3, at, d4, d5, iQ, iR, d6, ch int32
	var ci, iS, iT, d7, d8, d9, ea, eb, ec, aB, e, C, i, A, iU, iV int32
	var ed, aC, B, iW, ee, iX, ef, iY, iZ, i0, i1, a9, i2, ba, i3, aD int32
	var i4, i5, i6, i7, i8, bb, i9, ja, jb, jc, bc, eg, eh, ei, jd, je int32
	var jf, jg, jh, ji, jj, ej, jk, jl, cj, ek, el, em, en, eo, jm, bd int32
	var jn, ep, be, eq, bf, jo, er, jp, es, et, eu, ev, ew, jq, ck, cl int32
	var jr, ex, js, jt, ju, jv, jw, jx, jy, jz, bg, jA, jB, jC, jD, cm int32
	var jE, jF, aE, jG, jH, cn, jI, jJ, jK, jL, jM, bh, jN, jO, jP, jQ int32
	var co, bi, ey, ez, jR, jS, jT, jU, jV, jW, jX, eA, jY, jZ, cp, cq int32
	var bj, j0, eB, j1, j2, eC, j3, j4, eD, j5, j6, j7, j8, j9, ka, bk int32
	var kb, kc, kd, eE, ke, eF, ad, kf, kg, bl, kh, ki, cr, kj, eG, kk int32
	var kl, km, kn, eH, I, eI, ko, eJ, au, cs, Q, kp, eK, eL, kq, eM int32
	var ct, kr, eN, aF, ks, cu, kt, aG, cv, ku, eO, bm, kv, eP, eQ, kw int32
	var eR, cw, eS, eT, eU, eV, bn, bo, cx, kx, eW, eX, eY, eZ, e0, e1 int32
	var cy, cz, cA, cB, e2, e3, e4, e5, e6, e7, e8, ae, R, N, af, S int32
	var D, ky, kz, kA, E, kB, kC, bp, kD, bq, kE, aH, kF, kG, kH, kI int32
	var kJ, br, kK, kL, kM, kN, bs, e9, fa, fb, kO, kP, kQ, kR, kS, kT int32
	var kU, fc, kV, kW, cC, fd, fe, ff, fg, fh, kX, bt, kY, fi, bu, fj int32
	var bv, kZ, fk, k0, fl, fm, fn, fo, fp, k1, cD, cE, k2, fq, k3, k4 int32
	var k5, k6, k7, k8, k9, la, bw, lb, lc, ld, le, fr, lf, bx, lg, fs int32
	var ft, by, aI, fu, lh, li, aJ, lj, lk, ll, fv, cF, fw, fx, fy, fz int32
	var bz, lm, ln, bA, lo, lp, cG, lq, fA, lr, fB, bB, X, ls, bC, lt int32
	var fC, lu, cH, cI, lv, lw, aK, lx, ly, lz, lA, lB, lC, lD, lE, bD int32
	var lF, lG, lH, lI, lJ, lK, lL, lM, fD, lN, lO, lP, lQ, lR, lS, lT int32
	var fE, lU, lV, lW, lX, lY, fF, lZ, fG, fH, l3, l4, ai, cJ, av, fI int32
	var l5, fJ, fK, l6, fL, fM, fN, fO, l7, fP, cK, fQ, fR, fS, bE, Y int32
	var aL, O, l8, l9, ma, mb, mc, aM, md, me, mf, mg, mh, mi, mj, mk int32
	var bF, ml, mm, mn, mo, mp, mq, mr, ms, fT, fU, mt, mu, fV, mv, mw int32
	var mx, my, mz, mA, fW, mB, mC, mD, mE, mF, fX, mG, G, mH, mI, mJ int32
	var cL, mK, mL, mM, cM, mN, mO, mP, fY, mQ, bG, mR, fZ, f0, bH, bI int32
	var f1, aN, bJ, mS, mT, mU, f2, mV, bK, mW, mX, mY, cN, mZ, f3, cO int32
	var f4, f5, f6, aO, aP, aQ, aR, m0, m1, bL, f7, bM, aS, f8, m2, m3 int32
	var bN, m4, m5, m6, cP, m7, f9, cQ, ga, gb, gc, bO, bP, m8, bQ, m9 int32
	var gd, na, cR, cS, nb, nc, aT, nd, ne, nf, ng, nh, ni, nj, nk, bR int32
	var nl, nm, nn, no, np, nq, nr, ns, ge, nt, nu, nv, nw, nx, ny, nz int32
	var gf, nA, nB, nC, nD, nE, gg, nF, gh, gi, bS, bT, bU, aU, bV, bW int32
	var bX, bY, nG, nH, aV, gj, nI, nJ, nK, gk, bZ, nL, nM, nN, nO, nP int32
	var nQ, aj, nR, nS, nT, nU, nV, nW, nX, T, gl, gm, cT, cU, gn, cV int32
	var nY, nZ, n0, n1, n2, n3, n4, b0, n5, n6, ak, gp, n7, n8, aW, n9 int32
	var gq, aX, b1, oa, gr, cW, ob, gs, gt, oc, od, b2, cX, aw, cY, b3 int32
	var oe, gu, of, og, oh, oi, oj, gv, ok, ol, b4, cZ, om, on, oo, op int32
	var oq, or, os, gw, ot, gx, c0, ou, gy, ov, ow, gz, ox, oy, oz, oA int32
	var oB, oC, oD, gA, oE, oF, oG, gB, oH, al, oI, oJ, am, b5, oK, gC int32
	var oL, oM, oN, oO, oP, c1, oQ, oR, oS, oT, oU, b6, oV, oW, oX, oY int32
	var aY, c2, gD, gE, oZ, o0, o1, o2, o3, o4, o5, gF, o6, gG, o7, o8 int32
	var o9, gH, c3, b7, pa, gI, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk int32
	var pl, b8, pm, pn, po, pp, pq, c4, c5, c6, c7, pr, ps, pt, pu, pv int32
	var pw, an, px, py, pz, gJ, pA, gK, gL, gM, c8, gN, gO, gP, gQ, gR int32
	var gS, gT, gU, gV, gW, gX, gY, pB, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, pC, pD, do, pE, pF, pG, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, pH, pI, pJ int32
	var pK, pL, pM, K, pN, pO, pP int32
	var pQ int64
	_ = pb
	F = 0
	gZ = m.G1
	if gZ == 2 {
		goto A
	}
	c = l0
	f = l1
	d = l2
	dp = F
	ao = F
	dq = F
	dr = F
	ap = F
	ds = F
	aq = F
	U = F
	ar = F
	dt = F
	Z = F
	aa = F
	ab = F
B:
	hk = m.G1
	if hk == 2 {
		goto C
	}
	h = F
D:
	hr = m.G1
	if hr == 0 {
		goto E
	}
	as = dp
	H = dq
	V = dr
	ac = ds
	ag = dt
F:
	hv = m.G1
	if hv == 0 {
		goto G
	}
	aZ = as
H:
	hy = m.G1
	if hy == 0 {
		goto I
	}
	dy = ao
	dz = ap
J:
	dA = aZ
	ax = dy
	a0 = dz
	dB = aq
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = m.G1
	if hz == 0 {
		goto L
	}
	ah = dA
	a1 = dB
M:
	hA = m.G1
	if hA == 0 {
		goto N
	}
	cb = a1
O:
	hB = m.G1
	dG = 0
	if base.B2i32(hB == dG)|base.B2i32(h == dG) != 0 {
		goto P
	}
Q:
	hD = m.G1
	if hD == 0 {
		goto R
	}
	cc = cb
S:
	hE = m.G1
	if hE == 0 {
		goto T
	}
	dI = ax
	dJ = a0
U:
	dK = ah
	dL = dI
	W = dJ
	L = cc
V:
	hF = m.G1
	if hF == 0 {
		goto W
	}
	a2 = dK
	ay = dL
	P = ac
	g = ar
X:
	hJ = m.G1
	if hJ == 0 {
		goto Y
	}
	a3 = a2
Z:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(h == 1) != 0 {
		goto aa
	}
	az = V
ab:
	ie = m.G1
	if ie == 0 {
		goto ac
	}
	dU = a3
ad:
	dV = dU
	dW = az
ae:
	ig = m.G1
	if ig == 0 {
		goto af
	}
	aA = dV
	a5 = dW
	a6 = Z
ag:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(h == 2) != 0 {
		goto ah
	}
	a8 = U
ai:
	iP = m.G1
	if iP == 0 {
		goto aj
	}
	d3 = aA
	at = a5
	d4 = a8
	d5 = a6
ak:
	iQ = m.G1
	if iQ == 0 {
		goto al
	}
	d7 = d3
	d8 = ay
	d9 = d4
	ea = d5
	eb = aa
am:
	ec = d7
	aB = d8
	e = at
	C = d9
	i = ea
	A = eb
an:
	iU = m.G1
	if iU == 0 {
		goto ao
	}
	aC = ec
	B = ab
ap:
	iW = m.G1
	if aC != 0 {
		goto aq
	}
	ee = 1
ar:
	if ee != 0 {
		goto as
	}
at:
	i0 = m.G1
	if i0 == 0 {
		goto au
	}
	a9 = aC
av:
	i2 = m.G1
	if i2 == 0 {
		goto aw
	}
	ba = a9
ax:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(h == 4) != 0 {
		goto ay
	}
az:
	cm = ba
aA:
	jE = m.G1
	if jE == 0 {
		goto aB
	}
	aE = aB
aC:
	jG = m.G1
	if jG|aE != 0 {
		goto aD
	}
	ad = 2
aE:
	kf = m.G1
	if kf == 0 {
		goto aF
	}
	e3 = cm
	e4 = ad
	e5 = H
	e6 = W
	e7 = P
	e8 = L
aG:
	ae = e3
	R = e4
	N = e5
	af = e6
	S = e7
	D = e8
b:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(h == 6) != 0 {
		goto aH
	}
	E = af
aI:
	kB = m.G1
	if kB == 0 {
		goto aJ
	}
	bp = ae
aK:
	kD = m.G1
	if kD == 0 {
		goto aL
	}
	bq = bp
aM:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(h == 7) != 0 {
		goto aN
	}
aO:
	fr = bq
aP:
	lf = m.G1
	if lf != 0 {
		goto aQ
	}
	bx = base.B2i32(c <= 0)
aR:
	lg = m.G1
	if lg == 0 {
		goto aS
	}
	fs = bx
	ft = R
aT:
	by = fs
	aI = ft
	fu = S
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = m.G1
	if lh == 0 {
		goto aV
	}
	aJ = fu
aW:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(h == 8) != 0 {
		goto aX
	}
aY:
	ll = m.G1
	if ll == 0 {
		goto aZ
	}
	fw = by
	fx = aI
a0:
	fy = fw
	fz = fx
	bz = aJ
a1:
	lm = m.G1
	if lm == 0 {
		goto a2
	}
	bB = fy
	X = fz
a3:
	ls = m.G1
	if ls == 0 {
		goto a4
	}
	bC = bB
a5:
	lt = m.G1
	if lt == 0 {
		goto a6
	}
	cI = bC
a7:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(h == 9) != 0 {
		goto a8
	}
a9:
	aK = cI
d:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(h == 10) != 0 {
		goto ba
	}
	fG = aK
bb:
	fH = fG
bc:
	l3 = m.G1
	if l3 == 0 {
		goto bd
	}
	bE = fH
	Y = X
	aL = N
	O = bz
be:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(h == 11) != 0 {
		goto bf
	}
bg:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(h == 12) != 0 {
		goto bh
	}
bi:
	mc = m.G1
	if mc != 0 {
		goto bj
	}
	aM = c + O + 3
bk:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(h == 13) != 0 {
		goto bl
	}
	G = aL
bm:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(h == 14) != 0 {
		goto bn
	}
	cL = aM
bo:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(h == 15) != 0 {
		goto bp
	}
	cM = cL
bq:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(h == 16) != 0 {
		goto br
	}
	fY = cM
bs:
	mQ = m.G1
	if mQ != 0 {
		goto bt
	}
	bG = base.B2i32(O <= 0)
bu:
	mR = m.G1
	if mR == 0 {
		goto bv
	}
	f0 = Y
	bH = E
	bI = C
bw:
	f1 = bG
	aN = f0
	bJ = O
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mS = m.G1
	if mS == 0 {
		goto by
	}
	bK = f1
bz:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(h == 17) != 0 {
		goto bA
	}
	cN = bK
bB:
	mZ = m.G1
	if mZ == 0 {
		goto bC
	}
	f4 = aN
	f5 = bJ
bD:
	f6 = cN
	aO = f4
	aP = bH
	aQ = f5
	aR = bI
bE:
	m0 = m.G1
	m1 = m.G1
	if m1 != 0 {
		goto bF
	}
	bL = base.B2i32(c <= 0)
bG:
	if bL != 0 {
		goto bH
	}
	f7 = 1
bI:
	if f7 != 0 {
		goto bJ
	}
	gc = c
	bO = f
	bP = bL
bK:
	m8 = m.G1
	if m8 != 0 {
		goto bL
	}
	bQ = base.B2i32(G == 0)
bM:
	m9 = m.G1
	if m9 == 0 {
		goto bN
	}
	cS = bQ
bO:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(h == 19) != 0 {
		goto bP
	}
bQ:
	aT = cS
e:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(h == 20) != 0 {
		goto bR
	}
	gh = aT
bS:
	gi = gh
	bS = bO
	bT = bP
	bU = aO
	aU = G
	bV = aP
	bW = aQ
	bX = D
	bY = aR
bT:
	nG = m.G1
	nH = m.G1
	if nH != 0 {
		goto bU
	}
	aV = base.B2i32(B == 0)
bV:
	if aV != 0 {
		goto bW
	}
	gj = 1
bX:
	if gj != 0 {
		goto bY
	}
	bZ = g
bZ:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(h == 22) != 0 {
		goto b0
	}
	gK = d
b1:
	gL = aV
	gM = bS
	c8 = gK
	gN = bT
	gO = bU
	gP = aU
	gQ = e
	gR = bV
	gS = bW
	gT = bX
	gU = bY
	gV = bZ
	gW = i
	gX = A
	gY = B
b2:
	pB = m.G1
	if pB == 0 {
		goto b3
	}
	c9 = gL
	da = gM
	db = c8
	dc = gN
	dd = gO
	de = gP
	df = gQ
	dg = gR
	dh = gS
	di = gT
	dj = gU
	dk = gV
	dl = gW
	dm = gX
	dn = gY
g:
	pC = m.G1
	if pC == 0 {
		goto b4
	}
	do = c9
b5:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(h == 23) != 0 {
		goto b6
	}
b7:
	pG = m.G1
	if pG == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + -64
	g3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(J)))
	g5 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	g9 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	ha = *(*int32)(unsafe.Add(a, uint32(J)+28))
	hb = *(*int32)(unsafe.Add(a, uint32(J)+32))
	hc = *(*int32)(unsafe.Add(a, uint32(J)+36))
	hd = *(*int32)(unsafe.Add(a, uint32(J)+40))
	he = *(*int32)(unsafe.Add(a, uint32(J)+44))
	hf = *(*int32)(unsafe.Add(a, uint32(J)+48))
	hg = *(*int32)(unsafe.Add(a, uint32(J)+52))
	hh = *(*int32)(unsafe.Add(a, uint32(J)+56))
	hi = *(*int32)(unsafe.Add(a, uint32(J)+60))
	hj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c = g4
	f = hj
	d = g5
	dp = g6
	ao = g7
	dq = g8
	dr = ha
	ap = hb
	ds = g9
	aq = hc
	U = hd
	ar = he
	dt = hf
	Z = hg
	aa = hh
	ab = hi
	goto B
a:
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = z
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 4
	pM = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(K))) = j
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(K)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = y
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP - -64
	m.StepsLeft = b
	return 0
C:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	h = hq
	goto D
E:
	hs = m.G0
	du = 16
	dv = hs - du
	m.G0 = dv
	b9 = d + 20
	ht = *(*int32)(unsafe.Add(a, uint32(d+du)))
	dw = ht & 1
	if dw == 0 {
		goto b9
	}
	dx = b9
ca:
	as = base.B2i32(c == 0)
	H = dx
	V = dw
	ac = b9
	ag = dv
	goto F
b9:
	hu = *(*int32)(unsafe.Add(a, uint32(b9)))
	dx = hu
	goto ca
G:
	if as != 0 {
		gL = c
		gM = f
		c8 = d
		gN = as
		gO = ao
		gP = H
		gQ = V
		gR = ap
		gS = ac
		gT = aq
		gU = U
		gV = ar
		gW = Z
		gX = aa
		gY = ab
		goto b2
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if hw != 0 {
		c9 = c
		da = f
		db = d
		dc = as
		dd = ao
		de = H
		df = V
		dg = ap
		dh = ac
		di = aq
		dj = U
		dk = ar
		dl = Z
		dm = aa
		dn = ab
		goto g
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if hx&1 != 0 {
		c9 = c
		da = f
		db = d
		dc = as
		dd = ao
		de = H
		df = V
		dg = ap
		dh = ac
		di = aq
		dj = U
		dk = ar
		dl = Z
		dm = aa
		dn = ab
		goto g
	}
	aZ = base.B2i32(c <= 0)
	goto H
I:
	if aZ != 0 {
		dK = aZ
		dL = ao
		W = ap
		L = aq
		goto V
	}
	dy = f
	dz = c
	goto J
L:
	dC = *(*int32)(unsafe.Add(a, uint32(ax)))
	ah = dC
	a1 = base.B2i32(dC == 0)
	goto M
N:
	if a1 != 0 {
		ca = a1
		goto h
	}
	dD = ah & 3
	if dD != 0 {
		ca = dD
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ah)))
	dF = base.B2i32(dE&31 == 3)
	if dE&31 == 3 {
		cc = dF
		goto S
	}
	ca = dF
h:
	cb = ca
	goto O
P:
	m.StepsLeft = b - 1
	Fn3989(m, ah, 3)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		j = c
		k = f
		l = d
		n = ah
		o = ax
		p = H
		q = V
		r = a0
		s = ac
		t = cb
		u = U
		v = ar
		w = Z
		x = aa
		y = ab
		z = 0
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dH = ax + 4
	cd = a0 - 1
	if cd != 0 {
		dA = ah
		ax = dH
		a0 = cd
		dB = cc
		goto K
	}
	dI = dH
	dJ = cd
	goto U
W:
	dM = H + 12
	hG = *(*int32)(unsafe.Add(a, uint32(dM)))
	if V == 0 {
		goto cb
	}
	ce = ac
cc:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+1)))
	a2 = base.B2i32(hI&8 == 0)
	ay = dM
	P = ce
	g = hG
	goto X
cb:
	hH = *(*int32)(unsafe.Add(a, uint32(ac)))
	ce = hH
	goto cc
Y:
	if a2 != 0 {
		dV = a2
		dW = V
		goto ae
	}
	hK = *(*int32)(unsafe.Add(a, _consts[92]))
	a3 = hK
	goto Z
aa:
	hM = m.G1
	if hM == 2 {
		goto cd
	}
	a4 = d
	cf = a3
ce:
	hT = m.G1
	hU = m.G1
	if hU == 2 {
		goto cf
	}
	dO = 0
cg:
	if base.B2i32(hT == 0)|base.B2i32(dO == 0) != 0 {
		goto ch
	}
	dP = a4
ci:
	h3 = m.G1
	if h3 == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dS = 1
	id = m.G1
	if id == dS {
		j = c
		k = f
		l = d
		n = a3
		o = ay
		p = H
		q = V
		r = W
		s = P
		t = L
		u = U
		v = g
		w = Z
		x = aa
		y = ab
		z = dS
		goto a
	}
	az = dR
	goto ab
cd:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 8
	hQ = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(dN)))
	hS = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	a4 = hR
	cf = hS
	goto ce
ck:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = 0
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a4
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = cf
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 8
	dR = 0
	goto i
cf:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dO = h0
	goto cg
ch:
	m.StepsLeft = b - 1
	h1 = Fn8478(m, a4, cf, 2)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto ck
	}
	dP = h1
	goto ci
cj:
	dR = dP
	goto i
ac:
	dT = base.B2i32(az != 2)
	if az != 2 {
		d3 = dT
		at = az
		d4 = U
		d5 = Z
		goto ak
	}
	dU = dT
	goto ad
af:
	ih = *(*int32)(unsafe.Add(a, uint32(H+8)))
	aA = ih
	a5 = 2
	a6 = 1
	goto ag
ah:
	ij = m.G1
	if ij == 2 {
		goto cl
	}
	cg = aA
cm:
	iq = m.G1
	if iq == 2 {
		goto cn
	}
	dX = 0
co:
	ix = m.G1
	if ix == 0 {
		goto cp
	}
	a7 = cg
cq:
	iz = m.G1
	if a7 != 0 {
		goto cr
	}
	dY = 1
cs:
	if dY != 0 {
		goto ct
	}
cu:
	iD = m.G1
	if iD == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	iO = m.G1
	if iO == 1 {
		j = c
		k = f
		l = d
		n = aA
		o = ay
		p = H
		q = a5
		r = W
		s = P
		t = L
		u = U
		v = g
		w = a6
		x = aa
		y = ab
		z = 2
		goto a
	}
	a8 = d2
	goto ai
cl:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	cg = ip
	goto cm
cw:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = d0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	d1 = 4
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + d1
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = a7
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + d1
	d2 = 0
	goto j
cn:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	dX = iw
	goto co
cp:
	m.StepsLeft = b - 1
	iy = Fn8600(m, cg)
	a = m.M
	b = m.StepsLeft
	a7 = iy
	goto cq
cr:
	dY = iz
	goto cs
ct:
	iA = m.G1
	dZ = 0
	if base.B2i32(iA == dZ)|base.B2i32(dX == dZ) != 0 {
		goto cx
	}
cy:
	iC = m.G1
	if iC == 0 {
		goto cz
	}
	goto cu
cx:
	d0 = 0
	m.StepsLeft = b - 1
	Fn4006(m, 16882294, d0)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		goto cw
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	d2 = a7
	goto j
aj:
	ec = aA
	aB = ay
	e = a5
	C = a8
	i = a6
	A = a8
	goto an
al:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if iR&32 != 0 {
		goto cA
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(at+20)))
	ch = d6
	ci = d6 + 4
cB:
	iS = *(*int32)(unsafe.Add(a, uint32(ci)))
	iT = *(*int32)(unsafe.Add(a, uint32(ch)))
	d7 = ci
	d8 = ch
	d9 = iT
	ea = 0
	eb = iS
	goto am
cA:
	ch = at + 12
	ci = at + 16
	goto cB
ao:
	iV = *(*int32)(unsafe.Add(a, uint32(g)))
	ed = iV & 4194304
	aC = base.B2i32(ed == 0)
	B = ed
	goto ap
aq:
	ee = iW
	goto ar
as:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(h == 3) != 0 {
		goto cC
	}
cD:
	iZ = m.G1
	if iZ == 0 {
		ae = aC
		R = aB
		N = H
		af = W
		S = P
		D = L
		goto b
	}
	goto at
cC:
	ef = 3
	m.StepsLeft = b - 1
	Fn3997(m, ef, 16895319, 0)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		j = c
		k = f
		l = d
		n = aC
		o = aB
		p = H
		q = e
		r = W
		s = P
		t = L
		u = C
		v = g
		w = i
		x = A
		y = B
		z = ef
		goto a
	}
	goto cD
au:
	i1 = *(*int32)(unsafe.Add(a, _consts[26]))
	a9 = i1
	goto av
aw:
	if a9 != 0 {
		cm = a9
		goto aA
	}
	ba = ag + 12
	goto ax
ay:
	aD = 0
	i4 = m.G1
	if i4 == 2 {
		goto cE
	}
	bc = ba
	eg = aD
	eh = aD
	ei = aD
cF:
	jd = m.G1
	if jd == 2 {
		goto cG
	}
	ej = aD
cH:
	jk = m.G1
	if jk == 0 {
		goto cI
	}
	ep = aD
	be = eg
	eq = eh
	bf = ei
cJ:
	jo = m.G1
	if jo == 0 {
		goto cK
	}
	cl = eq
cL:
	jr = m.G1
	ex = 0
	if base.B2i32(jr == ex)|base.B2i32(ej == ex) != 0 {
		goto cM
	}
k:
	jt = m.G1
	if jt == 0 {
		goto cN
	}
l:
	jD = m.G1
	if jD == 1 {
		j = c
		k = f
		l = d
		n = ba
		o = aB
		p = H
		q = e
		r = W
		s = P
		t = L
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 4
		goto a
	}
	goto az
cE:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 16
	i8 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	ja = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = i9
	eg = jc
	eh = ja
	ei = jb
	goto cF
cO:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = 0
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 4
	jz = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bc
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = be
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 16
	goto l
cG:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	ej = jj
	goto cH
cI:
	jl = m.G0
	cj = jl - 16
	m.G0 = cj
	ek = *(*int32)(unsafe.Add(a, _consts[27]))
	el = *(*int32)(unsafe.Add(a, _consts[26]))
	if el != 0 {
		bd = el
		goto m
	}
	em = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = em
	en = 0
	eo = *(*int32)(unsafe.Add(a, uint32(em+28)))
	if eo == en {
		bd = en
		goto m
	}
	jm = *(*int32)(unsafe.Add(a, uint32(eo+12)))
	bd = jm
m:
	jn = *(*int32)(unsafe.Add(a, uint32(ek+44)))
	ep = base.B2i32(bd != jn)
	be = cj
	eq = bd
	bf = ek
	goto cJ
cK:
	if ep == 0 {
		goto cP
	}
	et = *(*int32)(unsafe.Add(a, _consts[26]))
	if et != 0 {
		ck = et
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = eu
	ev = 0
	ew = *(*int32)(unsafe.Add(a, uint32(eu+28)))
	if ew == ev {
		ck = ev
		goto n
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ew+12)))
	ck = jq
n:
	cl = ck
	goto cL
cP:
	er = bf + 48
	jp = *(*int32)(unsafe.Add(a, uint32(er)))
	es = jp + 1
	*(*int32)(unsafe.Add(a, uint32(er))) = es
	*(*int32)(unsafe.Add(a, uint32(bc))) = es
	goto k
cM:
	m.StepsLeft = b - 1
	Fn9079(m, cl, bf, bc)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		goto cO
	}
	goto k
cN:
	m.G0 = be + 16
	goto l
aB:
	jF = *(*int32)(unsafe.Add(a, _consts[93]))
	aE = jF
	goto aC
aD:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(h == 5) != 0 {
		goto cQ
	}
	eF = aE
cR:
	ad = eF
	goto aE
cQ:
	cn = 0
	jI = m.G1
	if jI == 2 {
		goto cS
	}
	co = aE
	bi = g
	ey = cn
	ez = cn
cT:
	jR = m.G1
	if jR == 2 {
		goto cU
	}
	eA = cn
cV:
	jY = m.G1
	if jY == 0 {
		goto cW
	}
	cq = ey
	bj = ez
cX:
	j0 = m.G1
	eB = 0
	if base.B2i32(j0 == eB)|base.B2i32(eA == eB) != 0 {
		goto cY
	}
	eC = bi
cZ:
	j3 = m.G1
	if j3 == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ke = m.G1
	if ke == 1 {
		j = c
		k = f
		l = d
		n = cm
		o = aE
		p = H
		q = e
		r = W
		s = P
		t = L
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 5
		goto a
	}
	eF = eE
	goto cR
cS:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 16
	jM = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(jM)))
	jN = *(*int32)(unsafe.Add(a, uint32(bh)))
	jO = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	co = jN
	bi = jO
	ey = jQ
	ez = jP
	goto cT
c1:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = 0
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = co
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = cq
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 16
	eE = 0
	goto o
cU:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	eA = jX
	goto cV
cW:
	jZ = m.G0
	cp = jZ - 16
	m.G0 = cp
	cq = cp + 12
	bj = cp
	goto cX
cY:
	m.StepsLeft = b - 1
	j1 = Fn4752(m, co, bi, cq)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		goto c1
	}
	eC = j1
	goto cZ
c0:
	j4 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	m.G0 = bj + 16
	if eC != 0 {
		goto c2
	}
	eD = 2
c3:
	eE = eD
	goto o
c2:
	eD = j4
	goto c3
aF:
	kg = *(*int32)(unsafe.Add(a, _consts[26]))
	if kg == 0 {
		goto c4
	}
c5:
	kl = base.B2i32(ad == 2)
	if ad == 2 {
		ae = kl
		R = ad
		N = H
		af = W
		S = P
		D = L
		goto b
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if km&32 != 0 {
		goto c6
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ad+20)))
	eH = kn
c7:
	I = *(*int32)(unsafe.Add(a, uint32(eH)))
	if i == 0 {
		goto c8
	}
	au = F
c9:
	cs = *(*int32)(unsafe.Add(a, uint32(I)))
	Q = cs & 8192
	if Q != 0 {
		goto da
	}
	kp = *(*int32)(unsafe.Add(a, uint32(I+20)))
	eK = kp
db:
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	kq = base.B2i32(C != eL)
	if C != eL {
		ae = cs
		R = kq
		N = I
		af = Q
		S = P
		D = L
		goto b
	}
	eM = 0
	ct = base.B2i32(I == 2)
	if ct == eM {
		goto dc
	}
	aF = eM
dd:
	ks = base.B2i32(aF != c+au)
	if aF != c+au {
		ae = ks
		R = aF
		N = I
		af = Q
		S = ct
		D = L
		goto b
	}
	if 0 < au {
		goto de
	}
	eS = aF
	eT = ct
	eU = L
df:
	if 0 < c {
		goto dg
	}
	cz = eS
	cA = eT
	cB = eU
dh:
	e2 = base.B2i32(I != 2)
	if I != 2 {
		gi = c
		bS = f
		bT = e2
		bU = cz
		aU = I
		bV = Q
		bW = cA
		bX = cB
		bY = C
		goto bT
	}
	e3 = e2
	e4 = cz
	e5 = I
	e6 = Q
	e7 = cA
	e8 = cB
	goto aG
c4:
	bl = *(*int32)(unsafe.Add(a, _consts[27]))
	kh = *(*int32)(unsafe.Add(a, uint32(bl+184)))
	ki = *(*int32)(unsafe.Add(a, uint32(bl+44)))
	if kh == ki {
	}
	cr = bl + 48
	kj = *(*int32)(unsafe.Add(a, uint32(cr)))
	eG = kj - 1
	*(*int32)(unsafe.Add(a, uint32(cr))) = eG
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = eG
	kk = *(*int32)(unsafe.Add(a, uint32(cr)))
	if kk == 0 {
		goto di
	}
dj:
	goto c5
di:
	*(*int32)(unsafe.Add(a, uint32(bl+44))) = 0
	goto dj
c6:
	eH = ad + 12
	goto c7
c8:
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	if eI&8192 != 0 {
		goto dk
	}
	ko = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eJ = ko
dl:
	au = eJ - 3
	goto c9
dk:
	eJ = int32(uint32(eI)>>15) & 127
	goto dl
da:
	eK = I + 12
	goto db
dc:
	if Q != 0 {
		goto dm
	}
	kr = *(*int32)(unsafe.Add(a, uint32(I+12)))
	eN = kr
dn:
	aF = eN - 3
	goto dd
dm:
	eN = int32(uint32(cs)>>15) & 127
	goto dn
de:
	cu = 12
	kt = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = cu
	cv = au
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 0 {
		goto dp
	}
	ku = *(*int32)(unsafe.Add(a, uint32(I+20)))
	eO = ku
dq:
	bm = *(*int32)(unsafe.Add(a, uint32(eO+aG)))
	if kt&8192 != 0 {
		goto dr
	}
	kv = *(*int32)(unsafe.Add(a, uint32(e+20)))
	eP = kv
ds:
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+aG)))
	kw = base.B2i32(bm != eQ)
	if bm != eQ {
		ae = kw
		R = aG
		N = I
		af = Q
		S = bm
		D = cv
		goto b
	}
	eR = aG + 4
	cw = cv - 1
	if cw != 0 {
		aG = eR
		cv = cw
		goto do
	}
	eS = eR
	eT = bm
	eU = cw
	goto df
dp:
	eO = I + cu
	goto dq
dr:
	eP = e + cu
	goto ds
dg:
	eV = 12
	bn = f
	bo = au<<2 + eV
	cx = c
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 0 {
		goto du
	}
	kx = *(*int32)(unsafe.Add(a, uint32(I+20)))
	eW = kx
dv:
	eX = *(*int32)(unsafe.Add(a, uint32(eW+bo)))
	eY = *(*int32)(unsafe.Add(a, uint32(bn)))
	eZ = base.B2i32(eX != eY)
	if eX != eY {
		ae = bn
		R = bo
		N = I
		af = Q
		S = eZ
		D = cx
		goto b
	}
	e0 = 4
	e1 = bo + e0
	cy = cx - 1
	if cy != 0 {
		bn = bn + e0
		bo = e1
		cx = cy
		goto dt
	}
	cz = e1
	cA = eZ
	cB = cy
	goto dh
du:
	eW = I + eV
	goto dv
aH:
	m.StepsLeft = b - 1
	kz = Fn8582(m, A)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		j = c
		k = f
		l = d
		n = ae
		o = R
		p = N
		q = e
		r = af
		s = S
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 6
		goto a
	}
	E = kz
	goto aI
aJ:
	kC = *(*int32)(unsafe.Add(a, _consts[26]))
	bp = kC
	goto aK
aL:
	if bp != 0 {
		fr = bp
		goto aP
	}
	bq = ag + 8
	goto aM
aN:
	aH = 0
	kF = m.G1
	if kF == 2 {
		goto dw
	}
	bs = bq
	e9 = aH
	fa = aH
	fb = aH
dx:
	kO = m.G1
	if kO == 2 {
		goto dy
	}
	fc = aH
dz:
	kV = m.G1
	if kV == 0 {
		goto dA
	}
	fi = aH
	bu = e9
	fj = fa
	bv = fb
dB:
	kZ = m.G1
	if kZ == 0 {
		goto dC
	}
	cE = fj
dD:
	k2 = m.G1
	fq = 0
	if base.B2i32(k2 == fq)|base.B2i32(fc == fq) != 0 {
		goto dE
	}
p:
	k4 = m.G1
	if k4 == 0 {
		goto dF
	}
q:
	le = m.G1
	if le == 1 {
		j = c
		k = f
		l = d
		n = bq
		o = R
		p = N
		q = e
		r = E
		s = S
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 7
		goto a
	}
	goto aO
dw:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 16
	kJ = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kK = *(*int32)(unsafe.Add(a, uint32(br)))
	kL = *(*int32)(unsafe.Add(a, uint32(br)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(br)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = kK
	e9 = kN
	fa = kL
	fb = kM
	goto dx
dG:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = 0
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bs
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = bu
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 16
	goto q
dy:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	fc = kU
	goto dz
dA:
	kW = m.G0
	cC = kW - 16
	m.G0 = cC
	fd = *(*int32)(unsafe.Add(a, _consts[27]))
	fe = *(*int32)(unsafe.Add(a, _consts[26]))
	if fe != 0 {
		bt = fe
		goto r
	}
	ff = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = ff
	fg = 0
	fh = *(*int32)(unsafe.Add(a, uint32(ff+28)))
	if fh == fg {
		bt = fg
		goto r
	}
	kX = *(*int32)(unsafe.Add(a, uint32(fh+12)))
	bt = kX
r:
	kY = *(*int32)(unsafe.Add(a, uint32(fd+44)))
	fi = base.B2i32(bt != kY)
	bu = cC
	fj = bt
	bv = fd
	goto dB
dC:
	if fi == 0 {
		goto dH
	}
	fm = *(*int32)(unsafe.Add(a, _consts[26]))
	if fm != 0 {
		cD = fm
		goto s
	}
	fn = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = fn
	fo = 0
	fp = *(*int32)(unsafe.Add(a, uint32(fn+28)))
	if fp == fo {
		cD = fo
		goto s
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(fp+12)))
	cD = k1
s:
	cE = cD
	goto dD
dH:
	fk = bv + 48
	k0 = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = k0 + 1
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl
	*(*int32)(unsafe.Add(a, uint32(bs))) = fl
	goto p
dE:
	m.StepsLeft = b - 1
	Fn9079(m, cE, bv, bs)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		goto dG
	}
	goto p
dF:
	m.G0 = bu + 16
	goto q
aQ:
	bx = fr
	goto aR
aS:
	if bx != 0 {
		fy = bx
		fz = R
		bz = S
		goto a1
	}
	fs = c
	ft = f
	goto aT
aV:
	li = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = li
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4147(m, E, aJ)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		j = c
		k = f
		l = d
		n = by
		o = aI
		p = N
		q = e
		r = E
		s = aJ
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 8
		goto a
	}
	goto aY
aZ:
	fv = aI + 4
	cF = by - 1
	if cF != 0 {
		by = cF
		aI = fv
		fu = aJ
		goto aU
	}
	fw = cF
	fx = fv
	goto a0
a2:
	ln = *(*int32)(unsafe.Add(a, _consts[26]))
	if ln == 0 {
		goto dI
	}
dJ:
	fB = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bB = base.B2i32(fB == 2)
	X = fB
	goto a3
dI:
	bA = *(*int32)(unsafe.Add(a, _consts[27]))
	lo = *(*int32)(unsafe.Add(a, uint32(bA+184)))
	lp = *(*int32)(unsafe.Add(a, uint32(bA+44)))
	if lo == lp {
	}
	cG = bA + 48
	lq = *(*int32)(unsafe.Add(a, uint32(cG)))
	fA = lq - 1
	*(*int32)(unsafe.Add(a, uint32(cG))) = fA
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = fA
	lr = *(*int32)(unsafe.Add(a, uint32(cG)))
	if lr == 0 {
		goto dK
	}
dL:
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(bA+44))) = 0
	goto dL
a4:
	if bB != 0 {
		fH = bB
		goto bc
	}
	bC = base.B2i32(X == 0)
	goto a5
a6:
	if bC != 0 {
		aK = bC
		goto d
	}
	fC = X & 3
	if fC != 0 {
		aK = fC
		goto d
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	cH = lu & 8
	if cH != 0 {
		aK = cH
		goto d
	}
	cI = cH
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn8424(m, X)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		j = c
		k = f
		l = d
		n = cI
		o = X
		p = N
		q = e
		r = E
		s = bz
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 9
		goto a
	}
	goto a9
ba:
	ly = m.G1
	if ly == 2 {
		goto dM
	}
	bD = X
dN:
	lF = m.G1
	lG = m.G1
	if lG == 2 {
		goto dO
	}
	fD = 0
dP:
	if base.B2i32(lF == 0)|base.B2i32(fD == 0) != 0 {
		goto dQ
	}
dR:
	lO = m.G1
	if lO == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	lZ = m.G1
	if lZ == 1 {
		j = c
		k = f
		l = d
		n = aK
		o = X
		p = N
		q = e
		r = E
		s = bz
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 10
		goto a
	}
	fG = fF
	goto bb
dM:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	bD = lE
	goto dN
dT:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = 0
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	fE = 4
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + fE
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = bD
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + fE
	fF = 0
	goto t
dO:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	fD = lM
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn6623(m, bD)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		goto dT
	}
	goto dR
dS:
	fF = bD
	goto t
bd:
	l4 = *(*int32)(unsafe.Add(a, uint32(E)))
	ai = l4
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = ai | 1048576
	if ai != cJ {
		goto dV
	}
	fJ = ai
	fK = cJ
dW:
	l6 = *(*int32)(unsafe.Add(a, uint32(E)))
	fL = l6 | 8388608
	*(*int32)(unsafe.Add(a, uint32(E))) = fL
	if i != 0 {
		goto dX
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	if fM&8192 != 0 {
		goto dY
	}
	fO = e + 12
	l7 = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = fO
	cK = l7
dZ:
	fQ = fP
	fR = cK
	fS = cK - 3
d0:
	bE = fQ
	Y = fR
	aL = fK
	O = fS
	goto be
dV:
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if ai == av {
		goto d1
	}
	fI = av
d2:
	*(*int32)(unsafe.Add(a, uint32(E))) = fI
	l5 = base.B2i32(av != ai)
	if av != ai {
		ai = av
		goto dU
	}
	fJ = av
	fK = l5
	goto dW
d1:
	fI = cJ
	goto d2
dX:
	fQ = fL
	fR = fJ
	fS = 0
	goto d0
dY:
	fN = int32(uint32(fM) >> 15)
	fP = fN
	cK = fN & 127
	goto dZ
bf:
	m.StepsLeft = b - 1
	Fn8586(m, C)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		j = c
		k = f
		l = d
		n = bE
		o = Y
		p = aL
		q = e
		r = E
		s = O
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 11
		goto a
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn8586(m, E)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		j = c
		k = f
		l = d
		n = bE
		o = Y
		p = aL
		q = e
		r = E
		s = O
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 12
		goto a
	}
	goto bi
bj:
	aM = bE
	goto bk
bl:
	me = m.G1
	if me == 2 {
		goto d3
	}
	bF = aM
d4:
	ml = m.G1
	mm = m.G1
	if mm == 2 {
		goto d5
	}
	fT = 0
d6:
	if base.B2i32(ml == 0)|base.B2i32(fT == 0) != 0 {
		goto d7
	}
	fV = bF
d8:
	mv = m.G1
	if mv == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	mG = m.G1
	if mG == 1 {
		j = c
		k = f
		l = d
		n = aM
		o = Y
		p = aL
		q = e
		r = E
		s = O
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 13
		goto a
	}
	G = fX
	goto bm
d3:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 4
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	bF = mk
	goto d4
ea:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = fU
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	fW = 4
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + fW
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = bF
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + fW
	fX = 0
	goto u
d5:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	fT = ms
	goto d6
d7:
	fU = 0
	m.StepsLeft = b - 1
	mt = Fn3056(m, fU, bF)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		goto ea
	}
	fV = mt
	goto d8
d9:
	fX = fV
	goto u
bn:
	m.StepsLeft = b - 1
	mI = Fn3070(m, G, C)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		j = c
		k = f
		l = d
		n = aM
		o = Y
		p = G
		q = e
		r = E
		s = O
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 14
		goto a
	}
	cL = mI
	goto bo
bp:
	m.StepsLeft = b - 1
	mL = Fn3070(m, G, E)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		j = c
		k = f
		l = d
		n = cL
		o = Y
		p = G
		q = e
		r = E
		s = O
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 15
		goto a
	}
	cM = mL
	goto bq
br:
	m.StepsLeft = b - 1
	mO = Fn3070(m, G, g)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		j = c
		k = f
		l = d
		n = cM
		o = Y
		p = G
		q = e
		r = E
		s = O
		t = D
		u = C
		v = g
		w = i
		x = A
		y = B
		z = 16
		goto a
	}
	fY = mO
	goto bs
bt:
	bG = fY
	goto bu
bv:
	if bG != 0 {
		f6 = bG
		aO = Y
		aP = E
		aQ = O
		aR = C
		goto bE
	}
	fZ = 12
	f0 = fZ
	bH = e + fZ
	bI = e + 20
	goto bw
by:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if mT&32 != 0 {
		goto eb
	}
	mU = *(*int32)(unsafe.Add(a, uint32(bI)))
	f2 = mU
ec:
	mV = *(*int32)(unsafe.Add(a, uint32(f2+aN)))
	bK = mV
	goto bz
eb:
	f2 = bH
	goto ec
bA:
	m.StepsLeft = b - 1
	mX = Fn3070(m, G, bK)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		j = c
		k = f
		l = d
		n = bK
		o = aN
		p = G
		q = e
		r = bH
		s = bJ
		t = D
		u = bI
		v = g
		w = i
		x = A
		y = B
		z = 17
		goto a
	}
	cN = mX
	goto bB
bC:
	f3 = aN + 4
	cO = bJ - 1
	if cO != 0 {
		f1 = cN
		aN = f3
		bJ = cO
		goto bx
	}
	f4 = f3
	f5 = cO
	goto bD
bF:
	bL = f6
	goto bG
bH:
	f7 = m0
	goto bI
bJ:
	bM = c
	aS = f
	f8 = bL
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m2 = m.G1
	if m2 == 0 {
		goto ee
	}
	bN = f8
ef:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(h == 18) != 0 {
		goto eg
	}
	cP = bN
eh:
	m7 = m.G1
	if m7 == 0 {
		goto ei
	}
	ga = bM
	gb = aS
ej:
	gc = ga
	bO = gb
	bP = cP
	goto bK
ee:
	m3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	bN = m3
	goto ef
eg:
	m.StepsLeft = b - 1
	m5 = Fn3070(m, G, bN)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		j = bM
		k = aS
		l = d
		n = bN
		o = aO
		p = G
		q = e
		r = aP
		s = aQ
		t = D
		u = aR
		v = g
		w = i
		x = A
		y = B
		z = 18
		goto a
	}
	cP = m5
	goto eh
ei:
	f9 = aS + 4
	cQ = bM - 1
	if cQ != 0 {
		bM = cQ
		aS = f9
		f8 = cP
		goto ed
	}
	ga = cQ
	gb = f9
	goto ej
bL:
	bQ = gc
	goto bM
bN:
	if bQ != 0 {
		aT = bQ
		goto e
	}
	gd = G & 3
	if gd != 0 {
		aT = gd
		goto e
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	cR = na & 8
	if cR != 0 {
		aT = cR
		goto e
	}
	cS = cR
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn8424(m, G)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		j = cS
		k = bO
		l = d
		n = bP
		o = aO
		p = G
		q = e
		r = aP
		s = aQ
		t = D
		u = aR
		v = g
		w = i
		x = A
		y = B
		z = 19
		goto a
	}
	goto bQ
bR:
	ne = m.G1
	if ne == 2 {
		goto ek
	}
	bR = G
el:
	nl = m.G1
	nm = m.G1
	if nm == 2 {
		goto em
	}
	ge = 0
en:
	if base.B2i32(nl == 0)|base.B2i32(ge == 0) != 0 {
		goto eo
	}
ep:
	nu = m.G1
	if nu == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	nF = m.G1
	if nF == 1 {
		j = aT
		k = bO
		l = d
		n = bP
		o = aO
		p = G
		q = e
		r = aP
		s = aQ
		t = D
		u = aR
		v = g
		w = i
		x = A
		y = B
		z = 20
		goto a
	}
	gh = gg
	goto bS
ek:
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh - 4
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	bR = nk
	goto el
er:
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = 0
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	gf = 4
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + gf
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = bR
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + gf
	gg = 0
	goto v
em:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 4
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	ge = ns
	goto en
eo:
	m.StepsLeft = b - 1
	Fn6623(m, bR)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		goto er
	}
	goto ep
eq:
	gg = bR
	goto v
bU:
	aV = gi
	goto bV
bW:
	gj = nG
	goto bX
bY:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(h == 21) != 0 {
		goto es
	}
	gk = g
et:
	bZ = gk
	goto bZ
es:
	m.StepsLeft = b - 1
	nJ = Fn5432(m, g)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		j = aV
		k = bS
		l = d
		n = bT
		o = bU
		p = aU
		q = e
		r = bV
		s = bW
		t = bX
		u = bY
		v = g
		w = i
		x = A
		y = B
		z = 21
		goto a
	}
	gk = nJ
	goto et
b0:
	nM = m.G1
	if nM == 2 {
		goto eu
	}
	T = d
	gl = 0
	gm = F
	cT = bZ
	cU = aU
	gn = F
	cV = F
ev:
	nY = m.G1
	if nY == 2 {
		goto ew
	}
	b0 = F
ex:
	n5 = m.G1
	if n5 == 0 {
		goto ey
	}
	b2 = T
	cX = gl
	aw = gm
	cY = cT
	b3 = gn
ez:
	oe = m.G1
	gu = 0
	if base.B2i32(oe == gu)|base.B2i32(b0 == gu) != 0 {
		goto eA
	}
	al = b2
eB:
	oI = m.G1
	if oI == 0 {
		goto eC
	}
	am = cX
	b5 = cV
eD:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(b0 == 1) != 0 {
		goto eE
	}
eF:
	oM = m.G1
	if oM == 0 {
		goto eG
	}
eH:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(b0 == 2) != 0 {
		goto eI
	}
eJ:
	pq = m.G1
	if pq == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	pA = m.G1
	if pA == 1 {
		j = aV
		k = bS
		l = d
		n = bT
		o = bU
		p = aU
		q = e
		r = bV
		s = bW
		t = bX
		u = bY
		v = bZ
		w = i
		x = A
		y = B
		z = 22
		goto a
	}
	gK = gJ
	goto b1
eu:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 28
	nQ = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = *(*int32)(unsafe.Add(a, uint32(aj)))
	nS = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	nU = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	nV = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	nW = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	nX = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	T = nR
	gl = nT
	gm = nU
	cT = nX
	cU = nS
	gn = nV
	cV = nW
	goto ev
f:
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = c7
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 4
	pw = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = b3
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = c6
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz + 28
	gJ = 0
	goto w
ew:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 4
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	b0 = n4
	goto ex
ey:
	n6 = m.G0
	ak = n6 - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = T
	gp = T + 20
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(T+16))))
	if n7&1 == 0 {
		goto eL
	}
	aW = gp
eM:
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = cT
	n9 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = n9
	pQ = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = pQ
	if T == 0 {
		goto x
	}
	if T&3 != 0 {
		goto x
	}
	aX = T + 4
c:
	b1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if b1 == 0 {
		goto eN
	}
	oa = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	if oa&8220 != 0 {
		goto eO
	}
	gs = b1
eP:
	gt = gs
eQ:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	od = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	b2 = gt
	cX = aW
	aw = ak
	cY = od
	b3 = oc
	goto ez
eL:
	n8 = *(*int32)(unsafe.Add(a, uint32(gp)))
	aW = n8
	goto eM
x:
	switch T {
	case 0:
		aX = 18723716
		goto c
	default:
	case 2:
		goto eR
	case 6:
		goto eS
	}
	if T&1 != 0 {
		goto eT
	}
	gq = 18725212
eU:
	aX = gq
	goto c
eS:
	aX = 18723712
	goto c
eR:
	aX = 18723708
	goto c
eT:
	gq = 18723644
	goto eU
eN:
	gt = 0
	goto eQ
eO:
	gr = b1
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(gr+20)))
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(cW))))
	if ob&8220 != 0 {
		gr = cW
		goto eV
	}
	gs = cW
	goto eP
eA:
	of = m.G1
	if of == 2 {
		goto eW
	}
	b4 = b2
	cZ = b3
eX:
	om = m.G1
	if om == 2 {
		goto eY
	}
	gw = 0
eZ:
	ot = m.G1
	if ot == 0 {
		goto e0
	}
	c0 = cZ
e1:
	ou = m.G1
	gy = 0
	if base.B2i32(ou == gy)|base.B2i32(gw == gy) != 0 {
		goto e2
	}
	gz = b4
e3:
	ox = m.G1
	if ox == 0 {
		goto e4
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	oH = m.G1
	if oH == 1 {
		c4 = b2
		c5 = cX
		c6 = cV
		c7 = 0
		goto f
	}
	al = gB
	goto eB
eW:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 8
	oj = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(oj)))
	ok = *(*int32)(unsafe.Add(a, uint32(gv)))
	ol = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	b4 = ok
	cZ = ol
	goto eX
e5:
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = 0
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 4
	oD = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = b4
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = c0
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 8
	gB = 0
	goto y
eY:
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op - 4
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	gw = os
	goto eZ
e0:
	if cZ&-2 == 2 {
		goto e6
	}
	gx = 16
e7:
	c0 = gx
	goto e1
e6:
	gx = 8
	goto e7
e2:
	m.StepsLeft = b - 1
	ov = Fn4466(m, b4, c0, 18073200)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		goto e5
	}
	gz = ov
	goto e3
e4:
	gB = gz
	goto y
eC:
	oJ = *(*int32)(unsafe.Add(a, uint32(al+20)))
	am = oJ
	b5 = aw + 8
	goto eD
eE:
	m.StepsLeft = b - 1
	Fn8826(m, al, am, b5)
	a = m.M
	b = m.StepsLeft
	gC = 1
	oL = m.G1
	if oL == gC {
		c4 = al
		c5 = am
		c6 = b5
		c7 = gC
		goto f
	}
	goto eF
eG:
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(b3)
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	oO = cY&768 | oN&64767
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(oO)
	goto eH
eI:
	c1 = 0
	oQ = m.G1
	if oQ == 2 {
		goto e8
	}
	aY = al
	c2 = cU
	gD = c1
	gE = c1
e9:
	oZ = m.G1
	if oZ == 2 {
		goto fa
	}
	gF = c1
fb:
	o6 = m.G1
	if o6 == 0 {
		goto fc
	}
	c3 = gD
	b7 = gE
fd:
	pa = m.G1
	gI = 0
	if base.B2i32(pa == gI)|base.B2i32(gF == gI) != 0 {
		goto fe
	}
ff:
	pd = m.G1
	if pd == 0 {
		goto fg
	}
z:
	pp = m.G1
	if pp == 1 {
		c4 = al
		c5 = am
		c6 = b5
		c7 = 2
		goto f
	}
	goto eJ
e8:
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT - 16
	oU = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(oU)))
	oV = *(*int32)(unsafe.Add(a, uint32(b6)))
	oW = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	oY = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aY = oV
	c2 = oW
	gD = oY
	gE = oX
	goto e9
fh:
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = 0
	pi = m.G2
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pk + 4
	pl = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aY
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = c3
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + 16
	goto z
fa:
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 - 4
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	gF = o5
	goto fb
fc:
	gG = aY + 20
	o7 = *(*int32)(unsafe.Add(a, _consts[92]))
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+16))))
	if o8&1 != 0 {
		goto fi
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = o9
fj:
	c3 = o7
	b7 = gH
	goto fd
fi:
	gH = gG
	goto fj
fe:
	m.StepsLeft = b - 1
	pb = Fn8493(m, aY, c3, c2)
	a = m.M
	b = m.StepsLeft
	pc = m.G1
	if pc == 1 {
		goto fh
	}
	goto ff
fg:
	pe = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	pf = pe | 2048
	*(*uint16)(unsafe.Add(a, uint32(b7))) = uint16(pf)
	goto z
eK:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = aw + 28
	m.G0 = aw + 32
	gJ = al
	goto w
b3:
	m.G0 = ag + 16
	m.StepsLeft = b
	return c8
b4:
	pD = *(*int32)(unsafe.Add(a, _consts[77]))
	do = pD
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn3986(m, do, 16853294, 0)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		j = do
		k = da
		l = db
		n = dc
		o = dd
		p = de
		q = df
		r = dg
		s = dh
		t = di
		u = dj
		v = dk
		w = dl
		x = dm
		y = dn
		z = 23
		goto a
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, hl, hm, hn, ho, hp, G, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, hC, eo, ep, cX, cY, eq, er, es, et, eu, ev, ew, ex int32
	var ey, hD, hE, hF, hG, hH, hI, hJ, g, hK, hL, ez, eA, eB, eC, r int32
	var eD, eE, eF, f, cZ, e, c0, eG, c1, eH, c2, aL, c3, w, c4, t int32
	var c5, u, c6, s, c7, I, c8, hM, bi, J, hN, bj, hO, eI, hP, bk int32
	var bl, hQ, eJ, eK, hR, hS, c9, hT, ao, bm, hU, hV, aM, hW, eL, hX int32
	var hY, eM, hZ, da, h0, bn, h1, eN, h2, h3, eO, bo, v, h4, eP, ab int32
	var db, h5, dc, h6, h7, eQ, eR, eS, eT, dd, h8, h9, ia, ah, ib, eU int32
	var aN, ic, id, ie, ig, ih, ii, ij, ik, ai, il, im, in, io, ip, iq int32
	var ir, eV, is, eW, it, de, iu, eX, eY, iv, iw, ix, iy, iz, iA, iB int32
	var eZ, iC, iD, iE, iF, iG, df, iH, bp, iI, e0, aO, aj, iJ, bq, iK int32
	var e1, iL, iM, dg, iN, dh, e2, di, br, F, iO, bs, iP, e3, iQ, iR int32
	var c, iS, bt, dj, iT, dk, e4, e5, iU, bu, ac, iV, ap, e6, iW, e7 int32
	var e8, e9, fa, iX, fb, fc, fd, aP, aQ, bv, dl, iY, iZ, i0, dm, i1 int32
	var bw, aR, i2, bx, i3, fe, i4, i5, ff, ad, x, i6, by, i7, fg, dn int32
	var i8, i9, fh, fi, fj, bz, ja, do, jb, jc, jd, je, jf, bA, jg, jh int32
	var ji, jj, aq, ak, fk, fl, jk, jl, jm, jn, jo, jp, jq, aS, jr, js int32
	var fm, K, bB, jt, fn, ju, fo, jv, jw, dp, jx, T, jy, aT, jz, jA int32
	var jB, jC, fp, jD, dq, jE, aU, jF, bC, bD, jG, jH, jI, jJ, jK, bE int32
	var jL, fq, jM, jN, fr, dr, jO, bF, bG, bH, bI, jP, jQ, jR, jS, jT int32
	var jU, bJ, jV, jW, jX, fs, jY, ds, jZ, bK, ar, j0, bL, j1, ft, j2 int32
	var j3, fu, bM, C, j4, dt, bN, j5, du, fv, fw, j6, dv, X, j7, as int32
	var fx, j8, fy, fz, fA, fB, j9, fC, fD, fE, aV, aW, dw, bO, ka, kb int32
	var kc, dx, kd, bP, aX, ke, bQ, kf, fF, kg, kh, fG, y, ae, ki, bR int32
	var kj, fH, dy, kk, kl, fI, fJ, fK, bS, km, dz, kn, ko, kp, kq, kr int32
	var bT, ks, kt, ku, kv, at, al, fL, fM, kw, kx, ky, kz, kA, kB, kC int32
	var aY, kD, kE, fN, L, bU, kF, fO, kG, fP, kH, kI, dA, kJ, U, kK int32
	var aZ, kL, kM, kN, kO, fQ, kP, dB, kQ, a0, kR, bV, bW, kS, kT, kU int32
	var kV, kW, bX, kX, fR, kY, kZ, fS, dC, k0, bY, bZ, b0, b1, k1, k2 int32
	var k3, k4, k5, k6, b2, k7, k8, k9, fT, la, dD, lb, au, a1, lc, b3 int32
	var ld, fU, le, lf, fV, N, Y, b4, lg, fW, lh, a2, fX, li, dE, lj int32
	var lk, ll, lm, ln, b5, lo, lp, lq, lr, av, b6, fY, dF, ls, lt, lu int32
	var lv, lw, lx, ly, dG, lz, fZ, lA, b7, f0, lB, f1, lC, lD, dH, lE int32
	var aw, lF, ax, dI, lG, lH, lI, lJ, f2, lK, f3, b8, lL, f4, f5, f6 int32
	var f7, lM, lN, lO, lP, lQ, lR, b9, lS, lT, lU, dJ, lV, dK, lW, ca int32
	var lX, ay, lY, f8, lZ, l4, a3, l5, dL, l6, l7, l8, l9, ma, cb, mb int32
	var mc, md, me, az, cc, f9, dM, mf, mg, mh, mi, mj, mk, ml, dN, mm int32
	var ga, mn, cd, gb, mo, gc, mp, mq, dO, mr, aA, ms, aB, dP, mt, mu int32
	var mv, mw, gd, mx, ge, ce, my, gf, gg, gh, gi, mz, mA, mB, mC, mD int32
	var mE, cf, mF, mG, mH, dQ, mI, dR, mJ, mK, gj, mL, mM, gk, cg, dS int32
	var dT, a4, mN, dU, mO, mP, mQ, mR, mS, ch, mT, mU, mV, mW, aC, ci int32
	var gl, dV, mX, mY, mZ, m0, m1, m2, m3, dW, m4, gm, m5, cj, gn, m6 int32
	var gp, m7, m8, dX, m9, aD, na, aE, dY, nb, nc, nd, ne, gq, nf, gr int32
	var ck, ng, gs, gt, gu, gv, nh, ni, nj, nk, nl, nm, cl, nn, no, np int32
	var dZ, nq, d0, nr, cm, cn, B, d, O, D, E, P, ns, d1, co, nt int32
	var gw, nu, gx, nv, d2, Z, nw, aF, gy, nx, gz, gA, gB, ny, nz, gC int32
	var gD, gE, a5, a6, d3, cp, nA, nB, nC, d4, nD, cq, a7, nE, cr, nF int32
	var gF, nG, nH, gG, z, af, nI, cs, nJ, gH, d5, nK, nL, gI, gJ, gK int32
	var ct, nM, d6, nN, nO, nP, nQ, nR, cu, nS, nT, nU, nV, aG, am, gL int32
	var gM, nW, nX, nY, nZ, n0, n1, n2, a8, n3, n4, gN, Q, cv, n5, gO int32
	var n6, gP, n7, n8, d7, n9, V, oa, a9, ob, oc, od, oe, gQ, of, d8 int32
	var og, ba, oh, cw, cx, oi, oj, ok, ol, om, cy, on, gR, oo, op, gS int32
	var d9, oq, cz, cA, cB, cC, or, os, ot, ou, ov, ow, cD, ox, oy, oz int32
	var gT, oA, ea, oB, aH, cE, oC, cF, oD, gU, oE, oF, gV, bb, cG, oG int32
	var eb, cH, oH, gW, oI, gX, oJ, ec, aa, oK, aI, gY, oL, gZ, g0, g1 int32
	var oM, oN, g2, g3, g4, bc, bd, ed, cI, oO, oP, oQ, ee, oR, cJ, be int32
	var oS, cK, oT, g5, oU, oV, g6, A, ag, oW, ef, oX, eg, oY, oZ, g7 int32
	var g8, g9, eh, o0, ei, o1, o2, o3, o4, o5, cL, o6, o7, o8, o9, aJ int32
	var an, ha, hb, pa, pb, pc, pd, pe, pf, pg, bf, ph, pi, hc, R, cM int32
	var pj, hd, pk, he, pl, pm, ej, pn, W, po, bg, pp, pq, pr, ps, hf int32
	var pt, ek, pu, bh, pv, cN, cO, pw, px, py, pz, pA, cP, pB, hg, pC int32
	var pD, hh, el, pE, cQ, cR, cS, cT, pF, pG, pH, pI, pJ, pK, cU, pL int32
	var pM, pN, hi, pO, em, pP, aK, cV, pQ, en, pR, hj, pS, pT, hk, cW int32
	var pU, h, i, j, k, l, n, o, p, q, pV, pW, pX, pY, pZ, p0 int32
	var H, p1, p2, p3 int32
	S = 0
	hl = m.G1
	if hl == 2 {
		goto af
	}
	eo = l0
	ep = l1
	cX = l2
	cY = l3
	eq = S
	er = S
	es = S
	et = S
	eu = S
	ev = S
	ew = S
	ex = S
	ey = S
ag:
	hD = m.G1
	if hD == 2 {
		goto ah
	}
	g = S
ai:
	hK = m.G1
	if hK == 0 {
		goto aj
	}
	eC = et
	r = eu
	eD = ev
	eE = ew
	eF = ex
ak:
	cZ = eo
	c0 = ep
	c1 = eq
	c2 = er
	c3 = es
	c4 = eC
	c5 = eD
	c6 = eE
	c7 = eF
	c8 = ey
	f = cZ
	e = c0
	eG = c1
	eH = c2
	aL = c3
	w = c4
	t = c5
	u = c6
	s = c7
	I = c8
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = m.G1
	if hM == 0 {
		goto am
	}
	bi = eG
	J = eH
an:
	hN = m.G1
	if hN == 0 {
		goto ao
	}
	bj = bi
ap:
	hO = m.G1
	if hO == 0 {
		goto aq
	}
	bl = bj
ar:
	hQ = m.G1
	eJ = 0
	if base.B2i32(hQ == eJ)|base.B2i32(g == eJ) != 0 {
		goto as
	}
	c9 = J
at:
	hT = m.G1
	if hT == 0 {
		bo = bl
		v = c9
		goto o
	}
	ao = bl
	bm = c9
p:
	hU = m.G1
	if hU == 0 {
		goto au
	}
	aM = bm
av:
	hW = m.G1
	if aM != 0 {
		goto aw
	}
	eL = 1
ax:
	if eL != 0 {
		goto ay
	}
	bn = aM
az:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(g == 2) != 0 {
		goto aA
	}
	eO = bn
aB:
	bo = ao
	v = eO
o:
	h4 = m.G1
	if h4 == 0 {
		goto aC
	}
	ab = bo
	db = aL
aD:
	h5 = m.G1
	if h5 == 0 {
		goto aE
	}
	dd = db
aF:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(g == 3) != 0 {
		goto aG
	}
	ah = dd
aH:
	ib = m.G1
	if ib == 0 {
		goto aI
	}
	aN = I
aJ:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(g == 4) != 0 {
		goto aK
	}
	bp = ah
aL:
	iI = m.G1
	if iI == 0 {
		goto aM
	}
	aO = bp
	aj = aN
f:
	iJ = m.G1
	if iJ == 0 {
		goto aN
	}
	bq = aO
aO:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(g == 5) != 0 {
		goto aP
	}
	dg = bq
aQ:
	iN = m.G1
	if iN == 0 {
		goto aR
	}
	e2 = dg
aS:
	di = ab
	br = e2
	F = aj
T:
	iO = m.G1
	if iO == 0 {
		goto aT
	}
	bs = di
aU:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(g == 6) != 0 {
		goto aV
	}
	c = v
aW:
	iS = m.G1
	if iS == 0 {
		goto aX
	}
	bt = bs
	dj = br
aY:
	iT = m.G1
	if iT == 0 {
		goto aZ
	}
	bu = bt
	ac = dj
a0:
	iV = m.G1
	if iV == 0 {
		goto a1
	}
	bv = bu
	dl = ac
a2:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(g == 7) != 0 {
		goto a3
	}
	dm = dl
a4:
	i1 = m.G1
	if i1 == 0 {
		ad = bv
		x = dm
		goto b
	}
	bw = bv
	aR = dm
q:
	i2 = m.G1
	if i2 == 0 {
		goto a5
	}
	bx = bw
a6:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(g == 8) != 0 {
		goto a7
	}
	ff = aR
a8:
	ad = bx
	x = ff
b:
	i6 = m.G1
	if i6 != 0 {
		goto a9
	}
	by = base.B2i32(w == 1)
ba:
	i7 = m.G1
	if i7 == 0 {
		goto bb
	}
	dn = by
bc:
	i8 = m.G1
	if i8|dn == 0 {
		goto bd
	}
	bz = dn
be:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(g == 9) != 0 {
		goto bf
	}
	ds = x
bg:
	jZ = m.G1
	if jZ == 0 {
		bM = bz
		C = ds
		goto r
	}
	bK = bz
	ar = ds
s:
	j0 = m.G1
	if j0 == 0 {
		goto bh
	}
	bL = bK
bi:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(g == 10) != 0 {
		goto bj
	}
	fu = ar
bk:
	bM = bL
	C = fu
r:
	j4 = m.G1
	if j4 == 0 {
		goto bl
	}
	dt = bM
	bN = w
bm:
	j5 = m.G1
	if j5 == 0 {
		goto bn
	}
	dv = dt
	X = bN
bo:
	j7 = m.G1
	if j7 == 0 {
		goto bp
	}
	dw = dv
	bO = X
bq:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(g == 11) != 0 {
		goto br
	}
	dx = dw
bs:
	kd = m.G1
	if kd == 0 {
		y = dx
		ae = bO
		goto c
	}
	bP = dx
	aX = bO
t:
	ke = m.G1
	if ke == 0 {
		goto bt
	}
	bQ = bP
bu:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(g == 12) != 0 {
		goto bv
	}
	fG = bQ
bw:
	y = fG
	ae = aX
c:
	ki = m.G1
	if ki != 0 {
		goto bx
	}
	bR = base.B2i32(s == 1)
by:
	kj = m.G1
	if kj == 0 {
		goto bz
	}
	dy = bR
bA:
	kk = m.G1
	if kk|dy == 0 {
		goto bB
	}
	bS = dy
bC:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(g == 13) != 0 {
		goto bD
	}
	dD = y
bE:
	lb = m.G1
	if lb == 0 {
		N = dD
		Y = bS
		b4 = s
		goto u
	}
	au = dD
	a1 = bS
v:
	lc = m.G1
	if lc == 0 {
		goto bF
	}
	b3 = s
bG:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(g == 14) != 0 {
		goto bH
	}
	fV = au
bI:
	N = fV
	Y = a1
	b4 = b3
u:
	lg = m.G1
	fW = 1
	lh = m.G1
	if lh != 0 {
		goto bJ
	}
	a2 = base.B2i32(c != fW)
bK:
	if a2 != 0 {
		goto bL
	}
	fX = fW
bM:
	if fX != 0 {
		goto bN
	}
	ca = F
bO:
	lX = m.G1
	if lX == 0 {
		goto bP
	}
	ay = a2
bQ:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(g == 16) != 0 {
		goto bR
	}
	a3 = e
bS:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(g == 17) != 0 {
		goto bT
	}
	dR = ca
bU:
	mJ = m.G1
	if mJ == 0 {
		goto bV
	}
bW:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(g == 18) != 0 {
		goto bX
	}
	gk = f
bY:
	cg = gk
	dS = a3
	dT = ay
	a4 = dR
bZ:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(g == 19) != 0 {
		goto b0
	}
	d0 = dS
b1:
	nr = m.G1
	if nr == 0 {
		goto b2
	}
	cm = cg
	cn = d0
	B = N
	d = c
	O = C
	D = Y
	E = dT
	P = a4
w:
	ns = m.G1
	if ns == 0 {
		goto b3
	}
	d1 = cm
	co = cn
b4:
	nt = m.G1
	if nt == 0 {
		goto b5
	}
	d2 = d1
	Z = co
b6:
	nw = m.G1
	if nw == 0 {
		goto b7
	}
	d3 = d2
	cp = Z
b8:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(g == 20) != 0 {
		goto b9
	}
	d4 = d3
ca:
	nD = m.G1
	if nD == 0 {
		z = d4
		af = cp
		goto d
	}
	cq = d4
	a7 = cp
x:
	nE = m.G1
	if nE == 0 {
		goto cb
	}
	cr = cq
cc:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(g == 21) != 0 {
		goto cd
	}
	gG = cr
ce:
	z = gG
	af = a7
d:
	nI = m.G1
	if nI != 0 {
		goto cf
	}
	cs = base.B2i32(D == 1)
cg:
	nJ = m.G1
	if nJ == 0 {
		goto ch
	}
	d5 = cs
ci:
	nK = m.G1
	if nK|d5 == 0 {
		goto cj
	}
	ct = d5
ck:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(g == 22) != 0 {
		goto cl
	}
	ea = z
cm:
	oB = m.G1
	if oB == 0 {
		bb = ea
		cG = ct
		goto y
	}
	aH = ea
	cE = ct
z:
	oC = m.G1
	if oC == 0 {
		goto cn
	}
	cF = cE
co:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(g == 23) != 0 {
		goto cp
	}
	gV = aH
cq:
	bb = gV
	cG = cF
y:
	oG = m.G1
	if oG == 0 {
		goto cr
	}
	eb = bb
	cH = cG
cs:
	oH = m.G1
	if oH == 0 {
		goto ct
	}
	ec = eb
	aa = cH
cu:
	oK = m.G1
	if oK == 0 {
		goto cv
	}
	ed = ec
	cI = aa
cw:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(g == 24) != 0 {
		goto cx
	}
	ee = ed
cy:
	oR = m.G1
	if oR == 0 {
		A = ee
		ag = cI
		goto e
	}
	cJ = ee
	be = cI
A:
	oS = m.G1
	if oS == 0 {
		goto cz
	}
	cK = cJ
cA:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(g == 25) != 0 {
		goto cB
	}
	g6 = cK
cC:
	A = g6
	ag = be
e:
	oW = m.G1
	if oW != 0 {
		goto cD
	}
	ef = base.B2i32(E == 1)
cE:
	oX = m.G1
	if oX == 0 {
		goto cF
	}
	eg = ef
cG:
	oY = m.G1
	if oY|eg == 0 {
		goto cH
	}
	eh = eg
cI:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(g == 26) != 0 {
		goto cJ
	}
	em = A
cK:
	pP = m.G1
	if pP == 0 {
		cW = em
		goto B
	}
	aK = em
	cV = eh
C:
	pQ = m.G1
	if pQ == 0 {
		goto cL
	}
	en = cV
cM:
	pR = m.G1
	if base.B2i32(pR == 0)|base.B2i32(g == 27) != 0 {
		goto cN
	}
	hk = aK
cO:
	cW = hk
B:
	pU = m.G1
	if pU == 0 {
		goto cP
	}
cQ:
	m.StepsLeft = b
	return
af:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 52
	hp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(G)))
	hr = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(G)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(G)+20))
	hv = *(*int32)(unsafe.Add(a, uint32(G)+24))
	hw = *(*int32)(unsafe.Add(a, uint32(G)+28))
	hx = *(*int32)(unsafe.Add(a, uint32(G)+32))
	hy = *(*int32)(unsafe.Add(a, uint32(G)+36))
	hz = *(*int32)(unsafe.Add(a, uint32(G)+40))
	hA = *(*int32)(unsafe.Add(a, uint32(G)+44))
	hB = *(*int32)(unsafe.Add(a, uint32(G)+48))
	hC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eo = hq
	ep = hC
	cX = hr
	cY = hs
	eq = ht
	er = hu
	es = hv
	et = hw
	eu = hx
	ev = hy
	ew = hz
	ex = hA
	ey = hB
	goto ag
a:
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = q
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 4
	p0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = p
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 52
	m.StepsLeft = b
	return
ah:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	g = hJ
	goto ai
aj:
	hL = m.G0
	ez = hL - 192
	m.G0 = ez
	eA = 1
	eB = 3
	eC = eA
	r = ez
	eD = eB
	eE = eA
	eF = eB
	goto ak
am:
	bi = f & 1
	J = f
	goto an
ao:
	if bi != 0 {
		bo = bi
		v = J
		goto o
	}
	bj = base.B2i32(J == 0)
	goto ap
aq:
	if bj != 0 {
		ao = bj
		bm = J
		goto p
	}
	eI = J & 2
	if eI != 0 {
		ao = eI
		bm = J
		goto p
	}
	hP = *(*int32)(unsafe.Add(a, uint32(J)))
	bk = hP&31 - 4
	switch bk {
	case 0:
	default:
		ao = bk
		bm = J
		goto p
	case 6:
		bo = bk
		v = J
		goto o
	}
	bl = bk
	goto ar
as:
	eK = 0
	m.StepsLeft = b - 1
	hR = Fn5907(m, f, eK)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		h = f
		i = e
		j = bl
		k = J
		l = aL
		n = w
		o = s
		p = I
		q = eK
		goto a
	}
	c9 = hR
	goto at
au:
	hV = *(*int32)(unsafe.Add(a, _consts[94]))
	aM = hV
	goto av
aw:
	eL = hW
	goto ax
ay:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(g == 1) != 0 {
		goto cR
	}
	da = aM
cS:
	h0 = m.G1
	if h0 == 0 {
		goto cT
	}
cU:
	bn = da
	goto az
cR:
	m.StepsLeft = b - 1
	hY = Fn7932(m, 16850029, 4)
	a = m.M
	b = m.StepsLeft
	eM = 1
	hZ = m.G1
	if hZ == eM {
		h = f
		i = e
		j = ao
		k = aM
		l = aL
		n = w
		o = s
		p = I
		q = eM
		goto a
	}
	da = hY
	goto cS
cT:
	*(*int32)(unsafe.Add(a, _consts[94])) = da
	goto cU
aA:
	eN = 0
	m.StepsLeft = b - 1
	h2 = Fn8618(m, f, bn, eN, eN)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		h = f
		i = e
		j = ao
		k = bn
		l = aL
		n = w
		o = s
		p = I
		q = 2
		goto a
	}
	eO = h2
	goto aB
aC:
	eP = base.B2i32(v&1 == 0)
	ab = eP
	db = eP
	goto aD
aE:
	if db == 0 {
		goto cV
	}
	h7 = base.B2i32(v == 0)
	if v == 0 {
		aO = h7
		aj = I
		goto f
	}
	eQ = v & 2
	if eQ != 0 {
		aO = eQ
		aj = I
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(v)))
	eS = base.B2i32(eR&31 != 10)
	if eR&31 != 10 {
		aO = eS
		aj = I
		goto f
	}
	eT = eS
cW:
	dd = eT
	goto aF
cV:
	dc = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		eT = dc
		goto cW
	}
	h6 = base.B2i32(e <= v)
	if e <= v {
		di = h6
		br = dc
		F = I
		goto T
	}
	cm = f
	cn = e
	B = 0
	d = v
	O = dc
	D = w
	E = s
	P = I
	goto w
aG:
	m.StepsLeft = b - 1
	h9 = Fn5947(m, v, e)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		h = f
		i = e
		j = ab
		k = v
		l = dd
		n = w
		o = s
		p = I
		q = 3
		goto a
	}
	ah = h9
	goto aH
aI:
	eU = base.B2i32(ah == 2)
	if ah == 2 {
		aO = ah
		aj = eU
		goto f
	}
	aN = eU
	goto aJ
aK:
	id = m.G1
	if id == 2 {
		goto cX
	}
	ai = ah
cY:
	il = m.G1
	if il == 2 {
		goto cZ
	}
	eV = 0
c0:
	is = m.G1
	if is == 0 {
		goto c1
	}
	de = ai
c2:
	iu = m.G1
	eX = 0
	if base.B2i32(iu == eX)|base.B2i32(eV == eX) != 0 {
		goto c3
	}
c4:
	iw = m.G1
	if iw == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	iH = m.G1
	if iH == 1 {
		h = f
		i = e
		j = ab
		k = v
		l = ah
		n = w
		o = s
		p = aN
		q = 4
		goto a
	}
	bp = df
	goto aL
cX:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	ai = ik
	goto cY
c6:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = eY
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	eZ = 4
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + eZ
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = de
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + eZ
	df = 0
	goto D
cZ:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	eV = ir
	goto c0
c1:
	if ai&1 != 0 {
		goto c7
	}
	if ai == 0 {
		goto E
	}
	if ai&2 != 0 {
		goto E
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if eW&31 != 10 {
		goto E
	}
	df = base.B2i32(eW&8192 == 0)
	goto D
c7:
	df = int32(uint32(ai) >> 31)
	goto D
E:
	it = *(*int32)(unsafe.Add(a, _consts[95]))
	de = it
	goto c2
c3:
	eY = 0
	m.StepsLeft = b - 1
	Fn3986(m, de, 16829538, eY)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		goto c6
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	e0 = base.B2i32(bp == 0)
	if bp == 0 {
		di = ab
		br = e0
		F = aN
		goto T
	}
	cm = f
	cn = e
	B = ab
	d = v
	O = e0
	D = w
	E = s
	P = aN
	goto w
aN:
	*(*int32)(unsafe.Add(a, uint32(r)+176)) = e
	bq = r + 176
	goto aO
aP:
	e1 = 1
	m.StepsLeft = b - 1
	iL = Fn8618(m, v, 60, e1, bq)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == e1 {
		h = f
		i = e
		j = ab
		k = v
		l = bq
		n = w
		o = s
		p = aj
		q = 5
		goto a
	}
	dg = iL
	goto aQ
aR:
	dh = dg & -3
	if dh != 0 {
		cm = f
		cn = e
		B = ab
		d = v
		O = dh
		D = w
		E = s
		P = aj
		goto w
	}
	e2 = dh
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(r)+96)) = 3
	bs = r + 96
	goto aU
aV:
	e3 = 1
	m.StepsLeft = b - 1
	iQ = Fn8618(m, v, 45, e3, bs)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == e3 {
		h = f
		i = e
		j = bs
		k = v
		l = br
		n = w
		o = s
		p = F
		q = 6
		goto a
	}
	c = iQ
	goto aW
aX:
	bt = t - 1
	dj = c
	goto aY
aZ:
	switch bt {
	case 0:
		goto c8
	default:
	case 2:
		ad = bt
		x = dj
		goto b
	}
F:
	bu = c - 1
	ac = t
	goto a0
c8:
	dk = 1
	e4 = c & dk
	if e4 != 0 {
		ad = e4
		x = dk
		goto b
	}
	if c == 0 {
		goto F
	}
	if c&2 != 0 {
		goto F
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	iU = base.B2i32(e5&31 == 10)
	if e5&31 == 10 {
		ad = iU
		x = dk
		goto b
	}
	goto F
a1:
	switch bu {
	case 0:
		goto c9
	default:
	case 2:
		ad = bu
		x = ac
		goto b
	}
	fa = c & 1
	if fa != 0 {
		aP = fa
		aQ = ac
		goto g
	}
	iX = base.B2i32(c == 0)
	if c == 0 {
		bw = iX
		aR = ac
		goto q
	}
	fb = c & 2
	if fb != 0 {
		bw = fb
		aR = ac
		goto q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	fd = base.B2i32(fc&31 != 10)
	if fc&31 != 10 {
		bw = fd
		aR = ac
		goto q
	}
	aP = fd
	aQ = ac
g:
	bv = aP
	dl = aQ
	goto a2
c9:
	ap = 1
	e6 = t & ap
	if e6 != 0 {
		ad = e6
		x = ap
		goto b
	}
	iW = base.B2i32(t == 0)
	if t == 0 {
		aP = iW
		aQ = ap
		goto g
	}
	e7 = t & 2
	if e7 != 0 {
		aP = e7
		aQ = ap
		goto g
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(t)))
	e9 = base.B2i32(e8&31 != 10)
	if e8&31 != 10 {
		aP = e9
		aQ = ap
		goto g
	}
	ad = e9
	x = ap
	goto b
a3:
	m.StepsLeft = b - 1
	iZ = Fn5906(m, c, t)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		h = f
		i = e
		j = bv
		k = c
		l = dl
		n = w
		o = s
		p = F
		q = 7
		goto a
	}
	dm = iZ
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = t
	bx = r + 80
	goto a6
a7:
	fe = 1
	m.StepsLeft = b - 1
	i4 = Fn8618(m, c, 42, fe, bx)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == fe {
		h = f
		i = e
		j = bx
		k = c
		l = aR
		n = w
		o = s
		p = F
		q = 8
		goto a
	}
	ff = i4
	goto a8
a9:
	by = ad
	goto ba
bb:
	if by != 0 {
		bM = by
		C = x
		goto r
	}
	fg = base.B2i32(x != 1)
	if fg != 0 {
		dn = x & 1
		goto bc
	}
	bM = fg
	C = w
	goto r
bd:
	i9 = base.B2i32(x == 0)
	if x == 0 {
		bK = i9
		ar = x
		goto s
	}
	fh = x & 2
	if fh != 0 {
		bK = fh
		ar = x
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(x)))
	fj = base.B2i32(fi&31 != 10)
	if fi&31 != 10 {
		bK = fj
		ar = x
		goto s
	}
	bz = fj
	goto be
bf:
	do = 0
	jb = m.G1
	if jb == 2 {
		goto da
	}
	aq = x
	ak = w
	fk = do
	fl = do
db:
	jk = m.G1
	if jk == 2 {
		goto dc
	}
	aS = do
dd:
	jr = m.G1
	if jr == 0 {
		goto de
	}
	K = fk
	bB = fl
df:
	jt = m.G1
	if bB != 0 {
		goto dg
	}
	fn = 1
dh:
	if fn != 0 {
		goto di
	}
	T = aq
dj:
	jy = m.G1
	if jy != 0 {
		goto dk
	}
	aT = base.B2i32(T == 0)
dl:
	jz = m.G1
	if jz == 0 {
		goto dm
	}
dn:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(aS == 1) != 0 {
		goto do
	}
	dq = T
dp:
	jE = m.G1
	if jE == 0 {
		dr = dq
		goto U
	}
	aU = dq
G:
	jF = m.G1
	if jF == 0 {
		goto dq
	}
	bC = aU
	bD = ak
dr:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(aS == 2) != 0 {
		goto ds
	}
dt:
	jI = m.G1
	if jI == 0 {
		goto du
	}
	bE = bC
dv:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(aS == 3) != 0 {
		goto dw
	}
	fr = bE
dx:
	dr = fr
U:
	jO = m.G1
	if jO == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	jY = m.G1
	if jY == 1 {
		h = f
		i = e
		j = bz
		k = c
		l = x
		n = w
		o = s
		p = F
		q = 9
		goto a
	}
	ds = fs
	goto bg
da:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 16
	jf = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = *(*int32)(unsafe.Add(a, uint32(bA)))
	jh = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aq = jg
	ak = jj
	fk = jh
	fl = ji
	goto db
h:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = bI
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bF
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = bH
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 16
	fs = 0
	goto V
dc:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	aS = jq
	goto dd
de:
	js = m.G0
	fm = js - 16
	m.G0 = fm
	K = fm
	bB = base.B2i32(aq&1 == 0)
	goto df
dg:
	fn = jt
	goto dh
di:
	ju = m.G1
	fo = 0
	if base.B2i32(ju == fo)|base.B2i32(aS == fo) != 0 {
		goto dz
	}
	dp = aq
dA:
	jx = m.G1
	if jx == 0 {
		dr = dp
		goto U
	}
	T = dp
	goto dj
dz:
	m.StepsLeft = b - 1
	jv = Fn5911(m, aq, ak)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		bF = aq
		bG = ak
		bH = bB
		bI = 0
		goto h
	}
	dp = jv
	goto dA
dk:
	aT = bB
	goto dl
dm:
	if aT != 0 {
		aU = T
		goto G
	}
	if T&2 != 0 {
		aU = T
		goto G
	}
	jA = *(*int32)(unsafe.Add(a, uint32(T)))
	if jA&31 != 10 {
		aU = T
		goto G
	}
	goto dn
do:
	m.StepsLeft = b - 1
	jC = Fn3302(m, T, ak)
	a = m.M
	b = m.StepsLeft
	fp = 1
	jD = m.G1
	if jD == fp {
		bF = T
		bG = ak
		bH = aT
		bI = fp
		goto h
	}
	dq = jC
	goto dp
dq:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ak
	bC = K + 12
	bD = K + 8
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn5876(m, bC, bD)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		bF = bC
		bG = bD
		bH = aT
		bI = 2
		goto h
	}
	goto dt
du:
	jJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bE = jK
	goto dv
dw:
	fq = 1
	m.StepsLeft = b - 1
	jM = Fn8618(m, bE, 43, fq, K)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == fq {
		bF = bE
		bG = bD
		bH = aT
		bI = 3
		goto h
	}
	fr = jM
	goto dx
dy:
	m.G0 = K + 16
	fs = dr
	goto V
bh:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = w
	bL = r - -64
	goto bi
bj:
	ft = 1
	m.StepsLeft = b - 1
	j2 = Fn8618(m, ar, 43, ft, bL)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == ft {
		h = f
		i = e
		j = bL
		k = c
		l = ar
		n = w
		o = s
		p = F
		q = 10
		goto a
	}
	fu = j2
	goto bk
bl:
	dt = c
	bN = u - 1
	goto bm
bn:
	switch bN {
	case 0:
		goto dB
	default:
	case 2:
		y = dt
		ae = bN
		goto c
	}
H:
	dv = u
	X = c - 1
	goto bo
dB:
	du = 1
	fv = c & du
	if fv != 0 {
		y = du
		ae = fv
		goto c
	}
	if c == 0 {
		goto H
	}
	if c&2 != 0 {
		goto H
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	j6 = base.B2i32(fw&31 == 10)
	if fw&31 == 10 {
		y = du
		ae = j6
		goto c
	}
	goto H
bp:
	switch X {
	case 0:
		goto dC
	default:
	case 2:
		y = dv
		ae = X
		goto c
	}
	fB = c & 1
	if fB != 0 {
		aV = fB
		aW = X
		goto i
	}
	j9 = base.B2i32(c == 0)
	if c == 0 {
		bP = j9
		aX = X
		goto t
	}
	fC = c & 2
	if fC != 0 {
		bP = fC
		aX = X
		goto t
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	fE = base.B2i32(fD&31 != 10)
	if fD&31 != 10 {
		bP = fE
		aX = X
		goto t
	}
	aV = fE
	aW = X
i:
	dw = aV
	bO = aW
	goto bq
dC:
	as = 1
	fx = u & as
	if fx != 0 {
		y = as
		ae = fx
		goto c
	}
	j8 = base.B2i32(u == 0)
	if u == 0 {
		aV = as
		aW = j8
		goto i
	}
	fy = u & 2
	if fy != 0 {
		aV = as
		aW = fy
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(u)))
	fA = base.B2i32(fz&31 != 10)
	if fz&31 != 10 {
		aV = as
		aW = fA
		goto i
	}
	y = as
	ae = fA
	goto c
br:
	m.StepsLeft = b - 1
	kb = Fn5906(m, c, u)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		h = f
		i = e
		j = dw
		k = c
		l = C
		n = bO
		o = s
		p = F
		q = 11
		goto a
	}
	dx = kb
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = u
	bQ = r + 48
	goto bu
bv:
	fF = 1
	m.StepsLeft = b - 1
	kg = Fn8618(m, c, 42, fF, bQ)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == fF {
		h = f
		i = e
		j = bQ
		k = c
		l = C
		n = aX
		o = s
		p = F
		q = 12
		goto a
	}
	fG = kg
	goto bw
bx:
	bR = ae
	goto by
bz:
	if bR != 0 {
		N = y
		Y = bR
		b4 = s
		goto u
	}
	fH = base.B2i32(y != 1)
	if fH != 0 {
		dy = y & 1
		goto bA
	}
	N = s
	Y = fH
	b4 = s
	goto u
bB:
	kl = base.B2i32(y == 0)
	if y == 0 {
		au = y
		a1 = kl
		goto v
	}
	fI = y & 2
	if fI != 0 {
		au = y
		a1 = fI
		goto v
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(y)))
	fK = base.B2i32(fJ&31 != 10)
	if fJ&31 != 10 {
		au = y
		a1 = fK
		goto v
	}
	bS = fK
	goto bC
bD:
	dz = 0
	kn = m.G1
	if kn == 2 {
		goto dD
	}
	at = y
	al = s
	fL = dz
	fM = dz
dE:
	kw = m.G1
	if kw == 2 {
		goto dF
	}
	aY = dz
dG:
	kD = m.G1
	if kD == 0 {
		goto dH
	}
	L = fL
	bU = fM
dI:
	kF = m.G1
	if bU != 0 {
		goto dJ
	}
	fO = 1
dK:
	if fO != 0 {
		goto dL
	}
	U = at
dM:
	kK = m.G1
	if kK != 0 {
		goto dN
	}
	aZ = base.B2i32(U == 0)
dO:
	kL = m.G1
	if kL == 0 {
		goto dP
	}
dQ:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(aY == 1) != 0 {
		goto dR
	}
	dB = U
dS:
	kQ = m.G1
	if kQ == 0 {
		dC = dB
		goto W
	}
	a0 = dB
I:
	kR = m.G1
	if kR == 0 {
		goto dT
	}
	bV = a0
	bW = al
dU:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(aY == 2) != 0 {
		goto dV
	}
dW:
	kU = m.G1
	if kU == 0 {
		goto dX
	}
	bX = bV
dY:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(aY == 3) != 0 {
		goto dZ
	}
	fS = bX
d0:
	dC = fS
W:
	k0 = m.G1
	if k0 == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	la = m.G1
	if la == 1 {
		h = f
		i = e
		j = y
		k = c
		l = C
		n = bS
		o = s
		p = F
		q = 13
		goto a
	}
	dD = fT
	goto bE
dD:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 16
	kr = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(bT)))
	kt = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	at = ks
	al = kv
	fL = kt
	fM = ku
	goto dE
j:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = b1
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 4
	k6 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bY
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = b0
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 16
	fT = 0
	goto X
dF:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	aY = kC
	goto dG
dH:
	kE = m.G0
	fN = kE - 16
	m.G0 = fN
	L = fN
	bU = base.B2i32(at&1 == 0)
	goto dI
dJ:
	fO = kF
	goto dK
dL:
	kG = m.G1
	fP = 0
	if base.B2i32(kG == fP)|base.B2i32(aY == fP) != 0 {
		goto d2
	}
	dA = at
d3:
	kJ = m.G1
	if kJ == 0 {
		dC = dA
		goto W
	}
	U = dA
	goto dM
d2:
	m.StepsLeft = b - 1
	kH = Fn5911(m, at, al)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		bY = at
		bZ = al
		b0 = bU
		b1 = 0
		goto j
	}
	dA = kH
	goto d3
dN:
	aZ = bU
	goto dO
dP:
	if aZ != 0 {
		a0 = U
		goto I
	}
	if U&2 != 0 {
		a0 = U
		goto I
	}
	kM = *(*int32)(unsafe.Add(a, uint32(U)))
	if kM&31 != 10 {
		a0 = U
		goto I
	}
	goto dQ
dR:
	m.StepsLeft = b - 1
	kO = Fn3302(m, U, al)
	a = m.M
	b = m.StepsLeft
	fQ = 1
	kP = m.G1
	if kP == fQ {
		bY = U
		bZ = al
		b0 = aZ
		b1 = fQ
		goto j
	}
	dB = kO
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = al
	bV = L + 12
	bW = L + 8
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn5876(m, bV, bW)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		bY = bV
		bZ = bW
		b0 = aZ
		b1 = 2
		goto j
	}
	goto dW
dX:
	kV = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bX = kW
	goto dY
dZ:
	fR = 1
	m.StepsLeft = b - 1
	kY = Fn8618(m, bX, 43, fR, L)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == fR {
		bY = bX
		bZ = bW
		b0 = aZ
		b1 = 3
		goto j
	}
	fS = kY
	goto d0
d1:
	m.G0 = L + 16
	fT = dC
	goto X
bF:
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = s
	b3 = r + 32
	goto bG
bH:
	fU = 1
	m.StepsLeft = b - 1
	le = Fn8618(m, au, 43, fU, b3)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == fU {
		h = f
		i = e
		j = au
		k = c
		l = C
		n = a1
		o = b3
		p = F
		q = 14
		goto a
	}
	fV = le
	goto bI
bJ:
	a2 = b4
	goto bK
bL:
	fX = lg
	goto bM
bN:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(g == 15) != 0 {
		goto d4
	}
	dK = F
d5:
	lW = m.G1
	if lW == 0 {
		cg = f
		dS = e
		dT = a2
		a4 = dK
		goto bZ
	}
	ca = dK
	goto bO
d4:
	dE = 0
	lj = m.G1
	if lj == 2 {
		goto d6
	}
	av = 3
	b6 = e
	fY = dE
	dF = dE
d7:
	ls = m.G1
	if ls == 2 {
		goto d8
	}
	dG = dE
d9:
	lz = m.G1
	fZ = 1
	lA = m.G1
	if lA != 0 {
		goto ea
	}
	b7 = base.B2i32(av&fZ == 0)
eb:
	if b7 != 0 {
		goto ec
	}
	f0 = fZ
ed:
	if f0 != 0 {
		goto ee
	}
	aw = av
ef:
	lF = m.G1
	if lF == 0 {
		goto eg
	}
	ax = b7
	dI = dF
eh:
	lG = m.G1
	if lG == 0 {
		goto ei
	}
ej:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(dG == 1) != 0 {
		goto ek
	}
	f3 = ax
el:
	b8 = f3
J:
	lL = m.G1
	if lL == 0 {
		goto em
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	lV = m.G1
	if lV == 1 {
		h = f
		i = e
		j = N
		k = c
		l = C
		n = Y
		o = a2
		p = F
		q = 15
		goto a
	}
	dK = dJ
	goto d5
d6:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 16
	ln = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ln)))
	lo = *(*int32)(unsafe.Add(a, uint32(b5)))
	lp = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	lr = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	av = lo
	b6 = lr
	fY = lp
	dF = lq
	goto d7
Y:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = f7
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = f4
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = f5
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = f6
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 16
	dJ = 0
	goto K
d8:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	dG = ly
	goto d9
ea:
	b7 = fY
	goto eb
ec:
	f0 = lz
	goto ed
ee:
	lB = m.G1
	f1 = 0
	if base.B2i32(lB == f1)|base.B2i32(dG == f1) != 0 {
		goto en
	}
	dH = av
eo:
	lE = m.G1
	if lE == 0 {
		goto ep
	}
	aw = dH
	goto ef
en:
	m.StepsLeft = b - 1
	lC = Fn5905(m, av, b6, 47)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		f4 = av
		f5 = b7
		f6 = dF
		f7 = 0
		goto Y
	}
	dH = lC
	goto eo
ep:
	dJ = dH
	goto K
eg:
	ax = 2
	dI = base.B2i32(aw == 0)
	goto eh
ei:
	if dI != 0 {
		b8 = ax
		goto J
	}
	if aw&2 != 0 {
		b8 = ax
		goto J
	}
	lH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if lH&31 != 10 {
		b8 = ax
		goto J
	}
	goto ej
ek:
	m.StepsLeft = b - 1
	lJ = Fn3311(m, aw, b6)
	a = m.M
	b = m.StepsLeft
	f2 = 1
	lK = m.G1
	if lK == f2 {
		f4 = aw
		f5 = ax
		f6 = dI
		f7 = f2
		goto Y
	}
	f3 = lJ
	goto el
em:
	dJ = b8
	goto K
bP:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	ay = r + 16
	goto bQ
bR:
	f8 = 1
	m.StepsLeft = b - 1
	lZ = Fn8618(m, e, 45, f8, ay)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == f8 {
		h = f
		i = e
		j = N
		k = c
		l = C
		n = Y
		o = ay
		p = ca
		q = 16
		goto a
	}
	a3 = lZ
	goto bS
bT:
	dL = 0
	l6 = m.G1
	if l6 == 2 {
		goto eq
	}
	az = 3
	cc = a3
	f9 = dL
	dM = dL
er:
	mf = m.G1
	if mf == 2 {
		goto es
	}
	dN = dL
et:
	mm = m.G1
	ga = 1
	mn = m.G1
	if mn != 0 {
		goto eu
	}
	cd = base.B2i32(az&ga == 0)
ev:
	if cd != 0 {
		goto ew
	}
	gb = ga
ex:
	if gb != 0 {
		goto ey
	}
	aA = az
ez:
	ms = m.G1
	if ms == 0 {
		goto eA
	}
	aB = cd
	dP = dM
eB:
	mt = m.G1
	if mt == 0 {
		goto eC
	}
eD:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(dN == 1) != 0 {
		goto eE
	}
	ge = aB
eF:
	ce = ge
L:
	my = m.G1
	if my == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	mI = m.G1
	if mI == 1 {
		h = f
		i = a3
		j = N
		k = c
		l = C
		n = Y
		o = ay
		p = ca
		q = 17
		goto a
	}
	dR = dQ
	goto bU
eq:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 16
	ma = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(cb)))
	mc = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	md = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	me = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	az = mb
	cc = me
	f9 = mc
	dM = md
	goto er
Z:
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = gi
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + 4
	mE = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = gf
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = gh
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 16
	dQ = 0
	goto M
es:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 4
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	dN = ml
	goto et
eu:
	cd = f9
	goto ev
ew:
	gb = mm
	goto ex
ey:
	mo = m.G1
	gc = 0
	if base.B2i32(mo == gc)|base.B2i32(dN == gc) != 0 {
		goto eH
	}
	dO = az
eI:
	mr = m.G1
	if mr == 0 {
		goto eJ
	}
	aA = dO
	goto ez
eH:
	m.StepsLeft = b - 1
	mp = Fn5905(m, az, cc, 47)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		gf = az
		gg = cd
		gh = dM
		gi = 0
		goto Z
	}
	dO = mp
	goto eI
eJ:
	dQ = dO
	goto M
eA:
	aB = 2
	dP = base.B2i32(aA == 0)
	goto eB
eC:
	if dP != 0 {
		ce = aB
		goto L
	}
	if aA&2 != 0 {
		ce = aB
		goto L
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if mu&31 != 10 {
		ce = aB
		goto L
	}
	goto eD
eE:
	m.StepsLeft = b - 1
	mw = Fn3311(m, aA, cc)
	a = m.M
	b = m.StepsLeft
	gd = 1
	mx = m.G1
	if mx == gd {
		gf = aA
		gg = aB
		gh = dP
		gi = gd
		goto Z
	}
	ge = mw
	goto eF
eG:
	dQ = ce
	goto M
bV:
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	goto bW
bX:
	gj = 1
	m.StepsLeft = b - 1
	mL = Fn8618(m, f, 45, gj, r)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == gj {
		h = f
		i = a3
		j = N
		k = c
		l = C
		n = Y
		o = ay
		p = dR
		q = 18
		goto a
	}
	gk = mL
	goto bY
b0:
	dU = 0
	mO = m.G1
	if mO == 2 {
		goto eK
	}
	aC = 3
	ci = cg
	gl = dU
	dV = dU
eL:
	mX = m.G1
	if mX == 2 {
		goto eM
	}
	dW = dU
eN:
	m4 = m.G1
	gm = 1
	m5 = m.G1
	if m5 != 0 {
		goto eO
	}
	cj = base.B2i32(aC&gm == 0)
eP:
	if cj != 0 {
		goto eQ
	}
	gn = gm
eR:
	if gn != 0 {
		goto eS
	}
	aD = aC
eT:
	na = m.G1
	if na == 0 {
		goto eU
	}
	aE = cj
	dY = dV
eV:
	nb = m.G1
	if nb == 0 {
		goto eW
	}
eX:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(dW == 1) != 0 {
		goto eY
	}
	gr = aE
eZ:
	ck = gr
N:
	ng = m.G1
	if ng == 0 {
		goto e0
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	nq = m.G1
	if nq == 1 {
		h = cg
		i = dS
		j = N
		k = c
		l = C
		n = Y
		o = dT
		p = a4
		q = 19
		goto a
	}
	d0 = dZ
	goto b1
eK:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 16
	mS = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(mS)))
	mT = *(*int32)(unsafe.Add(a, uint32(ch)))
	mU = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	mV = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	mW = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	aC = mT
	ci = mW
	gl = mU
	dV = mV
	goto eL
aa:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = gv
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	nm = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = gs
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = gt
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = gu
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 16
	dZ = 0
	goto O
eM:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 4
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	dW = m3
	goto eN
eO:
	cj = gl
	goto eP
eQ:
	gn = m4
	goto eR
eS:
	m6 = m.G1
	gp = 0
	if base.B2i32(m6 == gp)|base.B2i32(dW == gp) != 0 {
		goto e1
	}
	dX = aC
e2:
	m9 = m.G1
	if m9 == 0 {
		goto e3
	}
	aD = dX
	goto eT
e1:
	m.StepsLeft = b - 1
	m7 = Fn5905(m, aC, ci, 47)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		gs = aC
		gt = cj
		gu = dV
		gv = 0
		goto aa
	}
	dX = m7
	goto e2
e3:
	dZ = dX
	goto O
eU:
	aE = 2
	dY = base.B2i32(aD == 0)
	goto eV
eW:
	if dY != 0 {
		ck = aE
		goto N
	}
	if aD&2 != 0 {
		ck = aE
		goto N
	}
	nc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if nc&31 != 10 {
		ck = aE
		goto N
	}
	goto eX
eY:
	m.StepsLeft = b - 1
	ne = Fn3311(m, aD, ci)
	a = m.M
	b = m.StepsLeft
	gq = 1
	nf = m.G1
	if nf == gq {
		gs = aD
		gt = aE
		gu = dY
		gv = gq
		goto aa
	}
	gr = ne
	goto eZ
e0:
	dZ = ck
	goto O
b2:
	cZ = a4
	c0 = d0
	c1 = N
	c2 = c
	c3 = C
	c4 = t
	c5 = C
	c6 = N
	c7 = u
	c8 = a4
	f = cZ
	e = c0
	eG = c1
	eH = c2
	aL = c3
	w = c4
	t = c5
	u = c6
	s = c7
	I = c8
	goto al
b3:
	d1 = d
	co = t - 1
	goto b4
b5:
	switch co {
	case 0:
		goto e4
	default:
	case 2:
		z = d1
		af = co
		goto d
	}
P:
	d2 = t
	Z = d - 1
	goto b6
e4:
	gw = 1
	nu = base.B2i32(B == 0)
	if B == 0 {
		z = gw
		af = nu
		goto d
	}
	if d == 0 {
		goto P
	}
	if d&2 != 0 {
		goto P
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)))
	nv = base.B2i32(gx&31 == 10)
	if gx&31 == 10 {
		z = gw
		af = nv
		goto d
	}
	goto P
b7:
	switch Z {
	case 0:
		goto e5
	default:
	case 2:
		z = d2
		af = Z
		goto d
	}
	ny = base.B2i32(B == 0)
	if B == 0 {
		a5 = ny
		a6 = Z
		goto k
	}
	nz = base.B2i32(d == 0)
	if d == 0 {
		cq = nz
		a7 = Z
		goto x
	}
	gC = d & 2
	if gC != 0 {
		cq = gC
		a7 = Z
		goto x
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)))
	gE = base.B2i32(gD&31 != 10)
	if gD&31 != 10 {
		cq = gE
		a7 = Z
		goto x
	}
	a5 = gE
	a6 = Z
k:
	d3 = a5
	cp = a6
	goto b8
e5:
	aF = 1
	gy = t & aF
	if gy != 0 {
		z = aF
		af = gy
		goto d
	}
	nx = base.B2i32(t == 0)
	if t == 0 {
		a5 = aF
		a6 = nx
		goto k
	}
	gz = t & 2
	if gz != 0 {
		a5 = aF
		a6 = gz
		goto k
	}
	gA = *(*int32)(unsafe.Add(a, uint32(t)))
	gB = base.B2i32(gA&31 != 10)
	if gA&31 != 10 {
		a5 = aF
		a6 = gB
		goto k
	}
	z = aF
	af = gB
	goto d
b9:
	m.StepsLeft = b - 1
	nB = Fn5906(m, d, t)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		h = d3
		i = cp
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 20
		goto a
	}
	d4 = nB
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(r)+160)) = t
	cr = r + 160
	goto cc
cd:
	gF = 1
	m.StepsLeft = b - 1
	nG = Fn8618(m, d, 42, gF, cr)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == gF {
		h = cr
		i = a7
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 21
		goto a
	}
	gG = nG
	goto ce
cf:
	cs = af
	goto cg
ch:
	if cs != 0 {
		bb = z
		cG = cs
		goto y
	}
	gH = base.B2i32(z != 1)
	if gH != 0 {
		d5 = z & 1
		goto ci
	}
	bb = D
	cG = gH
	goto y
cj:
	nL = base.B2i32(z == 0)
	if z == 0 {
		aH = z
		cE = nL
		goto z
	}
	gI = z & 2
	if gI != 0 {
		aH = z
		cE = gI
		goto z
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(z)))
	gK = base.B2i32(gJ&31 != 10)
	if gJ&31 != 10 {
		aH = z
		cE = gK
		goto z
	}
	ct = gK
	goto ck
cl:
	d6 = 0
	nN = m.G1
	if nN == 2 {
		goto e6
	}
	aG = z
	am = D
	gL = d6
	gM = d6
e7:
	nW = m.G1
	if nW == 2 {
		goto e8
	}
	a8 = d6
e9:
	n3 = m.G1
	if n3 == 0 {
		goto fa
	}
	Q = gL
	cv = gM
fb:
	n5 = m.G1
	if cv != 0 {
		goto fc
	}
	gO = 1
fd:
	if gO != 0 {
		goto fe
	}
	V = aG
ff:
	oa = m.G1
	if oa != 0 {
		goto fg
	}
	a9 = base.B2i32(V == 0)
fh:
	ob = m.G1
	if ob == 0 {
		goto fi
	}
fj:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(a8 == 1) != 0 {
		goto fk
	}
	d8 = V
fl:
	og = m.G1
	if og == 0 {
		d9 = d8
		goto ab
	}
	ba = d8
Q:
	oh = m.G1
	if oh == 0 {
		goto fm
	}
	cw = ba
	cx = am
fn:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(a8 == 2) != 0 {
		goto fo
	}
fp:
	ok = m.G1
	if ok == 0 {
		goto fq
	}
	cy = cw
fr:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(a8 == 3) != 0 {
		goto fs
	}
	gS = cy
ft:
	d9 = gS
ab:
	oq = m.G1
	if oq == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	oA = m.G1
	if oA == 1 {
		h = z
		i = ct
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 22
		goto a
	}
	ea = gT
	goto cm
e6:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 16
	nR = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(nR)))
	nS = *(*int32)(unsafe.Add(a, uint32(cu)))
	nT = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	nU = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	nV = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	aG = nS
	am = nV
	gL = nT
	gM = nU
	goto e7
l:
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(os))) = cC
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 4
	ow = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cz
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = cB
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 16
	gT = 0
	goto ac
e8:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 4
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	a8 = n2
	goto e9
fa:
	n4 = m.G0
	gN = n4 - 16
	m.G0 = gN
	Q = gN
	cv = base.B2i32(aG&1 == 0)
	goto fb
fc:
	gO = n5
	goto fd
fe:
	n6 = m.G1
	gP = 0
	if base.B2i32(n6 == gP)|base.B2i32(a8 == gP) != 0 {
		goto fv
	}
	d7 = aG
fw:
	n9 = m.G1
	if n9 == 0 {
		d9 = d7
		goto ab
	}
	V = d7
	goto ff
fv:
	m.StepsLeft = b - 1
	n7 = Fn5911(m, aG, am)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		cz = aG
		cA = am
		cB = cv
		cC = 0
		goto l
	}
	d7 = n7
	goto fw
fg:
	a9 = cv
	goto fh
fi:
	if a9 != 0 {
		ba = V
		goto Q
	}
	if V&2 != 0 {
		ba = V
		goto Q
	}
	oc = *(*int32)(unsafe.Add(a, uint32(V)))
	if oc&31 != 10 {
		ba = V
		goto Q
	}
	goto fj
fk:
	m.StepsLeft = b - 1
	oe = Fn3302(m, V, am)
	a = m.M
	b = m.StepsLeft
	gQ = 1
	of = m.G1
	if of == gQ {
		cz = V
		cA = am
		cB = a9
		cC = gQ
		goto l
	}
	d8 = oe
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = am
	cw = Q + 12
	cx = Q + 8
	goto fn
fo:
	m.StepsLeft = b - 1
	Fn5876(m, cw, cx)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		cz = cw
		cA = cx
		cB = a9
		cC = 2
		goto l
	}
	goto fp
fq:
	ol = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ol
	om = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cy = om
	goto fr
fs:
	gR = 1
	m.StepsLeft = b - 1
	oo = Fn8618(m, cy, 43, gR, Q)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == gR {
		cz = cy
		cA = cx
		cB = a9
		cC = 3
		goto l
	}
	gS = oo
	goto ft
fu:
	m.G0 = Q + 16
	gT = d9
	goto ac
cn:
	*(*int32)(unsafe.Add(a, uint32(r)+144)) = D
	cF = r + 144
	goto co
cp:
	gU = 1
	m.StepsLeft = b - 1
	oE = Fn8618(m, aH, 43, gU, cF)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == gU {
		h = aH
		i = cF
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 23
		goto a
	}
	gV = oE
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(cX))) = bb
	eb = d
	cH = u - 1
	goto cs
ct:
	switch cH {
	case 0:
		goto fx
	default:
	case 2:
		A = eb
		ag = cH
		goto e
	}
R:
	ec = u
	aa = d - 1
	goto cu
fx:
	gW = 1
	oI = base.B2i32(B == 0)
	if B == 0 {
		A = gW
		ag = oI
		goto e
	}
	if d == 0 {
		goto R
	}
	if d&2 != 0 {
		goto R
	}
	gX = *(*int32)(unsafe.Add(a, uint32(d)))
	oJ = base.B2i32(gX&31 == 10)
	if gX&31 == 10 {
		A = gW
		ag = oJ
		goto e
	}
	goto R
cv:
	switch aa {
	case 0:
		goto fy
	default:
	case 2:
		A = ec
		ag = aa
		goto e
	}
	oM = base.B2i32(B == 0)
	if B == 0 {
		bc = oM
		bd = aa
		goto m
	}
	oN = base.B2i32(d == 0)
	if d == 0 {
		cJ = oN
		be = aa
		goto A
	}
	g2 = d & 2
	if g2 != 0 {
		cJ = g2
		be = aa
		goto A
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(d)))
	g4 = base.B2i32(g3&31 != 10)
	if g3&31 != 10 {
		cJ = g4
		be = aa
		goto A
	}
	bc = g4
	bd = aa
m:
	ed = bc
	cI = bd
	goto cw
fy:
	aI = 1
	gY = u & aI
	if gY != 0 {
		A = aI
		ag = gY
		goto e
	}
	oL = base.B2i32(u == 0)
	if u == 0 {
		bc = aI
		bd = oL
		goto m
	}
	gZ = u & 2
	if gZ != 0 {
		bc = aI
		bd = gZ
		goto m
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(u)))
	g1 = base.B2i32(g0&31 != 10)
	if g0&31 != 10 {
		bc = aI
		bd = g1
		goto m
	}
	A = aI
	ag = g1
	goto e
cx:
	m.StepsLeft = b - 1
	oP = Fn5906(m, d, u)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		h = ed
		i = cI
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 24
		goto a
	}
	ee = oP
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(r)+128)) = u
	cK = r + 128
	goto cA
cB:
	g5 = 1
	m.StepsLeft = b - 1
	oU = Fn8618(m, d, 42, g5, cK)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == g5 {
		h = cK
		i = be
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 25
		goto a
	}
	g6 = oU
	goto cC
cD:
	ef = ag
	goto cE
cF:
	if ef != 0 {
		cW = A
		goto B
	}
	if A != 1 {
		eg = A & 1
		goto cG
	}
	cW = E
	goto B
cH:
	oZ = base.B2i32(A == 0)
	if A == 0 {
		aK = A
		cV = oZ
		goto C
	}
	g7 = A & 2
	if g7 != 0 {
		aK = A
		cV = g7
		goto C
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(A)))
	g9 = base.B2i32(g8&31 != 10)
	if g8&31 != 10 {
		aK = A
		cV = g9
		goto C
	}
	eh = g9
	goto cI
cJ:
	ei = 0
	o1 = m.G1
	if o1 == 2 {
		goto fz
	}
	aJ = A
	an = E
	ha = ei
	hb = ei
fA:
	pa = m.G1
	if pa == 2 {
		goto fB
	}
	bf = ei
fC:
	ph = m.G1
	if ph == 0 {
		goto fD
	}
	R = ha
	cM = hb
fE:
	pj = m.G1
	if cM != 0 {
		goto fF
	}
	hd = 1
fG:
	if hd != 0 {
		goto fH
	}
	W = aJ
fI:
	po = m.G1
	if po != 0 {
		goto fJ
	}
	bg = base.B2i32(W == 0)
fK:
	pp = m.G1
	if pp == 0 {
		goto fL
	}
fM:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(bf == 1) != 0 {
		goto fN
	}
	ek = W
fO:
	pu = m.G1
	if pu == 0 {
		el = ek
		goto ad
	}
	bh = ek
S:
	pv = m.G1
	if pv == 0 {
		goto fP
	}
	cN = bh
	cO = an
fQ:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(bf == 2) != 0 {
		goto fR
	}
fS:
	py = m.G1
	if py == 0 {
		goto fT
	}
	cP = cN
fU:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(bf == 3) != 0 {
		goto fV
	}
	hh = cP
fW:
	el = hh
ad:
	pE = m.G1
	if pE == 0 {
		goto fX
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	pO = m.G1
	if pO == 1 {
		h = A
		i = eh
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 26
		goto a
	}
	em = hi
	goto cK
fz:
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 - 16
	o5 = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(o5)))
	o6 = *(*int32)(unsafe.Add(a, uint32(cL)))
	o7 = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	o8 = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	o9 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	aJ = o6
	an = o9
	ha = o7
	hb = o8
	goto fA
n:
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = cT
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ + 4
	pK = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cQ
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = cS
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 16
	hi = 0
	goto ae
fB:
	pb = m.G2
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = pd - 4
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	bf = pg
	goto fC
fD:
	pi = m.G0
	hc = pi - 16
	m.G0 = hc
	R = hc
	cM = base.B2i32(aJ&1 == 0)
	goto fE
fF:
	hd = pj
	goto fG
fH:
	pk = m.G1
	he = 0
	if base.B2i32(pk == he)|base.B2i32(bf == he) != 0 {
		goto fY
	}
	ej = aJ
fZ:
	pn = m.G1
	if pn == 0 {
		el = ej
		goto ad
	}
	W = ej
	goto fI
fY:
	m.StepsLeft = b - 1
	pl = Fn5911(m, aJ, an)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		cQ = aJ
		cR = an
		cS = cM
		cT = 0
		goto n
	}
	ej = pl
	goto fZ
fJ:
	bg = cM
	goto fK
fL:
	if bg != 0 {
		bh = W
		goto S
	}
	if W&2 != 0 {
		bh = W
		goto S
	}
	pq = *(*int32)(unsafe.Add(a, uint32(W)))
	if pq&31 != 10 {
		bh = W
		goto S
	}
	goto fM
fN:
	m.StepsLeft = b - 1
	ps = Fn3302(m, W, an)
	a = m.M
	b = m.StepsLeft
	hf = 1
	pt = m.G1
	if pt == hf {
		cQ = W
		cR = an
		cS = bg
		cT = hf
		goto n
	}
	ek = ps
	goto fO
fP:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = an
	cN = R + 12
	cO = R + 8
	goto fQ
fR:
	m.StepsLeft = b - 1
	Fn5876(m, cN, cO)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		cQ = cN
		cR = cO
		cS = bg
		cT = 2
		goto n
	}
	goto fS
fT:
	pz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cP = pA
	goto fU
fV:
	hg = 1
	m.StepsLeft = b - 1
	pC = Fn8618(m, cP, 43, hg, R)
	a = m.M
	b = m.StepsLeft
	pD = m.G1
	if pD == hg {
		cQ = cP
		cR = cO
		cS = bg
		cT = 3
		goto n
	}
	hh = pC
	goto fW
fX:
	m.G0 = R + 16
	hi = el
	goto ae
cL:
	*(*int32)(unsafe.Add(a, uint32(r)+112)) = E
	en = r + 112
	goto cM
cN:
	hj = 1
	m.StepsLeft = b - 1
	pS = Fn8618(m, aK, 43, hj, en)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == hj {
		h = aK
		i = en
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 27
		goto a
	}
	hk = pS
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(cY))) = cW
	m.G0 = r + 192
	goto cQ
}
func Fn7215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, j6, j7, j8, j9, ka, l, kb, kc, kd, ke, kf, kg, kh, ki, kj int32
	var kk, kl, km, aR, bN, c, dI, hK, dJ, al, hL, am, an, hM, dK, kn int32
	var ko, kp, kq, kr, ks, kt, i, ku, kv, hN, hO, bO, aS, d, kw, hP int32
	var kx, bP, bQ, bR, bS, ky, hQ, kz, kA, dL, kB, e, f, dM, hR, kC int32
	var hS, bT, V, W, kD, hT, kE, hU, aT, hV, hW, aU, kF, hX, aV, hY int32
	var hZ, aW, kG, dN, aX, h0, h1, aY, kH, h2, h3, o, p, Q, kI, bU int32
	var dO, kJ, h4, h5, h6, h7, dP, dQ, bV, ao, ap, bW, h8, kK, h9, ia int32
	var bX, dR, aZ, G, bY, kL, ib, dS, bZ, dT, b0, ic, id, ie, dU, dV int32
	var a0, kM, dW, ig, dX, b1, dY, ih, dZ, kN, b2, d0, a1, a2, ii, kO int32
	var b3, X, d1, d2, ij, kP, a3, ik, il, im, d3, d4, d5, d6, d7, d8 int32
	var kQ, b4, b5, d9, b6, ea, eb, ec, ed, kR, kS, in, kT, ee, kU, H int32
	var N, a4, h, aq, ar, as, at, kV, io, ip, ef, eg, eh, ei, kW, iq int32
	var ej, b7, ek, a5, el, em, ir, is, it, iu, en, eo, a6, kX, ep, iv int32
	var eq, b8, er, b9, es, kY, ca, iw, et, a7, a8, ix, kZ, cb, Y, eu int32
	var iy, ev, cc, k0, a9, iz, iA, iB, ew, ex, ey, ez, eA, eB, eC, k1 int32
	var cd, ce, eD, cf, eE, eF, eG, eH, eI, eJ, k2, k3, k4, eK, k5, R int32
	var Z, eL, I, cg, ch, ci, cj, ck, cl, k6, cm, k7, eM, eN, eO, eP int32
	var k8, iC, eQ, cn, eR, ba, eS, eT, iD, iE, iF, iG, eU, eV, bb, k9 int32
	var eW, iH, eX, co, eY, cp, eZ, la, cq, iI, e0, bc, bd, iJ, lb, cr int32
	var aa, e1, iK, e2, cs, lc, be, iL, iM, iN, e3, e4, e5, e6, e7, e8 int32
	var e9, ld, ct, cu, fa, cv, fb, fc, fd, fe, ff, fg, le, lf, lg, fh int32
	var lh, S, ab, fi, q, fj, cw, cx, cy, cz, fk, li, fl, lj, iO, fm int32
	var cA, fn, bf, fo, fp, iP, iQ, iR, iS, fq, fr, bg, lk, fs, iT, ft int32
	var cB, fu, cC, fv, ll, cD, iU, fw, bh, bi, iV, lm, cE, ac, fx, iW int32
	var fy, cF, ln, bj, iX, iY, iZ, fz, fA, fB, fC, fD, fE, fF, lo, cG int32
	var cH, fG, cI, fH, fI, fJ, fK, fL, fM, lp, lq, lr, fN, ls, bk, bl int32
	var cJ, J, cK, bm, bn, bo, bp, cL, lt, i0, i1, i2, i3, i4, au, bq int32
	var i5, i6, ad, i7, i8, i9, ja, fO, lu, fP, fQ, fR, fS, lv, cM, fT int32
	var cN, fU, br, jb, jc, fV, fW, cO, fX, jd, fY, bs, fZ, lw, je, bt int32
	var f0, bu, bv, lx, cP, ae, f1, jf, av, ly, cQ, jg, jh, f2, f3, f4 int32
	var f5, f6, f7, lz, cR, cS, f8, cT, f9, ga, gb, gc, lA, lB, lC, gd int32
	var lD, ge, gf, gg, gh, gi, gj, gk, gl, lE, ji, af, aw, jj, O, gm int32
	var gn, gp, gq, gr, gs, lF, cU, lG, cV, gt, cW, gu, bw, jk, jl, jm int32
	var jn, gv, gw, cX, gx, jo, gy, bx, gz, jp, gA, lH, cY, gB, by, bz int32
	var jq, cZ, ag, gC, jr, bA, c0, c1, js, jt, gD, gE, gF, gG, gH, gI int32
	var gJ, lI, c2, c3, gK, c4, gL, gM, gN, gO, gP, lJ, lK, lL, gQ, lM int32
	var c5, c6, c7, bB, c8, c9, da, db, dc, lN, ju, ah, ax, j, ay, dd int32
	var g, az, aA, aB, aC, P, r, K, lO, lP, lQ, gR, de, gS, jv, df int32
	var jw, jx, jy, gT, jz, gU, jA, gV, lR, gW, dg, jB, jC, jD, jE, gX int32
	var dh, di, gY, jF, jG, jH, jI, jJ, gZ, dj, dk, lS, lT, dl, dm, dn int32
	var lU, lV, lW, g0, lX, ai, aD, g1, lY, jK, do, g2, dp, g3, bC, jL int32
	var jM, jN, g4, g5, dq, g6, jO, g7, bD, jP, g8, lZ, jQ, dr, g9, ha int32
	var bE, bF, ds, aj, hb, jR, bG, dt, jS, jT, hc, hd, he, hf, hg, hh int32
	var l3, du, dv, hi, dw, hj, hk, hl, hm, l4, l5, l6, hn, l7, aE, ak int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, k, aO, l8, dx, l9, dy, ma int32
	var mb, mc, md, me, bH, mf, mg, mh, mi, mj, bI, aP, jU, jV, ho, mk int32
	var ml, mm, mn, mo, mp, mq, dz, mr, ms, jW, mt, mu, hp, T, mv, dA int32
	var mw, jX, mx, my, dB, mz, mA, dC, mB, mC, jY, mD, hq, mE, mF, mG int32
	var hr, hs, ht, mH, jZ, mI, mJ, mK, hu, hv, hw, hx, hy, mL, mM, mN int32
	var mO, mP, mQ, bJ, mR, mS, mT, mU, mV, mW, dD, mX, mY, mZ, m0, m1 int32
	var bK, m2, m3, m4, m5, m6, bL, aQ, j0, j1, hz, m7, m8, m9, na, nb int32
	var nc, nd, dE, ne, nf, j2, ng, nh, hA, U, ni, dF, nj, j3, nk, nl int32
	var dG, nm, nn, dH, no, np, j4, nq, hB, nr, ns, nt, hC, hD, hE, nu int32
	var j5, nv, nw, nx, hF, hG, hH, hI, hJ, ny, nz, nA, nB, nC, nD, bM int32
	var nE, nF, nG, nH, L, nI, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, nJ, nK, nL, nM, nN, nO, n, nP, nQ, nR int32
	_, _ = mI, nv
	F = 0
	j6 = m.G1
	if j6 == 2 {
		goto N
	}
	aR = l0
	bN = l1
	c = l2
	dI = F
	hK = F
	dJ = F
	al = F
	hL = F
	am = F
	an = F
	hM = F
	dK = F
O:
	kn = m.G1
	if kn == 2 {
		goto P
	}
	i = F
Q:
	ku = m.G1
	if ku == 0 {
		goto R
	}
	bO = hK
	aS = hL
	d = hM
S:
	kw = m.G1
	if kw == 0 {
		goto T
	}
	bP = aR
	bQ = bN
	bR = dI
	bS = bO
U:
	ky = m.G1
	hQ = 0
	if base.B2i32(ky == hQ)|base.B2i32(i == hQ) != 0 {
		goto V
	}
	dL = bP
W:
	kB = m.G1
	if kB == 0 {
		goto X
	}
	e = dL
	f = bQ
	dM = bR
	hR = bS
Y:
	kC = m.G1
	if kC == 0 {
		goto Z
	}
	bT = hR
	V = dJ
	W = dK
aa:
	kD = m.G1
	if kD == 0 {
		goto ab
	}
	aZ = dM
	G = bT
	bY = aS
ac:
	kL = m.G1
	if kL == 0 {
		goto ad
	}
	b4 = e
	b5 = f
	d9 = aZ
	b6 = G
	ea = al
	eb = bY
	ec = am
	ed = an
ae:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(i == 1) != 0 {
		goto af
	}
	ee = b4
ag:
	kU = m.G1
	if kU == 0 {
		goto ah
	}
	H = ee
	N = b5
	a4 = d9
	h = b6
	aq = ea
	ar = eb
	as = ec
	at = ed
f:
	kV = m.G1
	if kV == 0 {
		goto ai
	}
	ip = a4
	ef = aq
	eg = ar
	eh = as
	ei = at
aj:
	kW = m.G1
	if kW == 0 {
		goto ak
	}
	cd = H
	ce = N
	eD = ip
	cf = h
	eE = V
	eF = ef
	eG = eg
	eH = eh
	eI = ei
	eJ = W
al:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(i == 2) != 0 {
		goto am
	}
	eK = cd
an:
	k5 = m.G1
	if k5 == 0 {
		goto ao
	}
	R = eK
	Z = ce
	eL = eD
	I = cf
	cg = eE
	ch = eF
	ci = eG
	cj = eH
	ck = eI
	cl = eJ
n:
	k6 = m.G1
	if k6 != 0 {
		goto ap
	}
	cm = base.B2i32(6 < I)
aq:
	k7 = m.G1
	if k7 == 0 {
		goto ar
	}
	eM = ch
	eN = ci
	eO = cj
	eP = ck
as:
	k8 = m.G1
	if k8 == 0 {
		goto at
	}
	ct = R
	cu = Z
	fa = cm
	cv = I
	fb = cg
	fc = eM
	fd = eN
	fe = eO
	ff = eP
	fg = cl
au:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(i == 3) != 0 {
		goto av
	}
	fh = ct
aw:
	lh = m.G1
	if lh == 0 {
		goto ax
	}
	S = fh
	ab = cu
	fi = fa
	q = cv
	fj = fb
	cw = fc
	cx = fd
	cy = fe
	cz = ff
	fk = fg
o:
	li = m.G1
	if li == 0 {
		goto ay
	}
	cG = S
	cH = ab
	fG = fi
	cI = q
	fH = fj
	fI = cw
	fJ = cx
	fK = cy
	fL = cz
	fM = fk
az:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(i == 4) != 0 {
		goto aA
	}
	fN = cG
aB:
	ls = m.G1
	if ls == 0 {
		goto aC
	}
	bk = fN
	bl = cH
	cJ = fG
	J = cI
	cK = fH
	bm = fI
	bn = fJ
	bo = fK
	bp = fL
	cL = fM
g:
	lt = m.G1
	if lt == 0 {
		goto aD
	}
	i2 = cJ
	i3 = cK
	i4 = cL
aE:
	au = bk
	bq = bl
	i5 = i2
	i6 = J
	ad = i3
	i7 = bm
	i8 = bn
	i9 = bo
	ja = bp
	fO = i4
aF:
	lu = m.G1
	if lu == 0 {
		goto aG
	}
	fP = i7
	fQ = i8
	fR = i9
	fS = ja
aH:
	lv = m.G1
	if lv == 0 {
		goto aI
	}
	cR = au
	cS = bq
	f8 = i5
	cT = i6
	f9 = fP
	ga = fQ
	gb = fR
	gc = fS
aJ:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(i == 5) != 0 {
		goto aK
	}
	gd = cR
aL:
	lD = m.G1
	if lD == 0 {
		goto aM
	}
	ge = gd
	gf = cS
	gg = f8
	gh = cT
	gi = f9
	gj = ga
	gk = gb
	gl = gc
p:
	lE = m.G1
	if lE != 0 {
		goto aN
	}
	ji = ad
aO:
	af = ge
	aw = gf
	jj = gg
	O = ji
	gm = ad
	gn = gi
	gp = gj
	gq = gk
	gr = gl
	gs = fO
aP:
	lF = m.G1
	if lF != 0 {
		goto aQ
	}
	cU = base.B2i32(7 < O)
aR:
	lG = m.G1
	if lG == 0 {
		goto aS
	}
	c2 = af
	c3 = aw
	gK = cU
	c4 = O
	gL = gm
	gM = gn
	gN = gp
	gO = gq
	gP = gr
aT:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(i == 6) != 0 {
		goto aU
	}
	gQ = c2
aV:
	lM = m.G1
	if lM == 0 {
		goto aW
	}
	c5 = gQ
	c6 = c3
	c7 = gK
	bB = c4
	c8 = gL
	c9 = gM
	da = gN
	db = gO
	dc = gP
h:
	lN = m.G1
	if lN != 0 {
		goto aX
	}
	ju = bB
aY:
	ah = c5
	ax = c6
	j = c
	ay = c7
	dd = bB
	g = ju
	az = c9
	aA = da
	aB = db
	aC = dc
	P = i
	r = d
	K = gs
i:
	lO = m.G1
	if lO == 0 {
		goto aZ
	}
	dk = dd
a0:
	lS = m.G1
	if lS == 0 {
		goto a1
	}
	dl = ah
	dm = ax
	dn = dk
a2:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(P == 7) != 0 {
		goto a3
	}
	g0 = dl
a4:
	lX = m.G1
	if lX == 0 {
		goto a5
	}
	ai = g0
	aD = dm
	g1 = dn
a6:
	lY = m.G1
	if lY == 0 {
		goto a7
	}
	du = ai
	dv = aD
	hi = ay
	dw = g1
	hj = az
	hk = aA
	hl = aB
	hm = aC
a8:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(P == 8) != 0 {
		goto a9
	}
	hn = du
ba:
	l7 = m.G1
	if l7 == 0 {
		goto bb
	}
	aE = hn
	ak = dv
	aF = j
	aG = hi
	aH = dw
	aI = g
	aJ = hj
	aK = hk
	aL = hl
	aM = hm
	aN = P
	k = r
	aO = K
e:
	l8 = m.G1
	if l8 == 0 {
		goto bc
	}
	dx = aE
bd:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(aN == 9) != 0 {
		goto be
	}
bf:
	mV = m.G1
	if mV == 0 {
		goto bg
	}
bh:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(aN == 10) != 0 {
		goto bi
	}
bj:
	L = k
b:
	nI = m.G1
	if nI == 0 {
		goto bk
	}
bl:
	m.StepsLeft = b
	return
N:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 48
	ka = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(l)))
	kc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ke = *(*int32)(unsafe.Add(a, uint32(l)+16))
	kf = *(*int32)(unsafe.Add(a, uint32(l)+20))
	kg = *(*int32)(unsafe.Add(a, uint32(l)+24))
	kh = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ki = *(*int32)(unsafe.Add(a, uint32(l)+32))
	kj = *(*int32)(unsafe.Add(a, uint32(l)+36))
	kk = *(*int32)(unsafe.Add(a, uint32(l)+40))
	kl = *(*int32)(unsafe.Add(a, uint32(l)+44))
	km = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aR = kb
	bN = km
	c = kc
	dI = kd
	hK = ke
	dJ = kf
	al = kg
	hL = kh
	am = kj
	an = ki
	hM = kk
	dK = kl
	goto O
a:
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = E
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 4
	nO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = D
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 48
	m.StepsLeft = b
	return
P:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	i = kt
	goto Q
R:
	kv = m.G0
	hN = kv - 32
	m.G0 = hN
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	bO = hO - 43
	aS = hO
	d = hN
	goto S
T:
	switch bO {
	case 0, 2:
	default:
		e = aR
		f = bN
		dM = dI
		hR = bO
		goto Y
	}
	hP = 1
	kx = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = aR + hP
	bQ = bN - hP
	bR = base.B2i32(aS == 43)
	bS = kx
	goto U
V:
	m.StepsLeft = b - 1
	kz = Fn7221(m, bP, bQ, bS, bR)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		s = bP
		t = bQ
		u = c
		v = bR
		w = bS
		x = dJ
		y = al
		z = aS
		A = am
		B = an
		C = d
		D = dK
		E = 0
		goto a
	}
	dL = kz
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = dL
	L = d
	goto b
Z:
	hS = 0
	bT = base.B2i32(f <= hS)
	V = hS
	W = 1
	goto aa
ab:
	if bT != 0 {
		ah = e
		ax = f
		j = c
		ay = dM
		dd = bT
		g = V
		az = al
		aA = aS
		aB = am
		aC = an
		P = i
		r = d
		K = W
		goto i
	}
	hT = 0
	if e&3 == hT {
		goto q
	}
	if f == 0 {
		goto q
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if kE == 43 {
		goto bm
	}
	hU = 1
	aT = f - hU
	hV = 0
	hW = base.B2i32(aT != hV)
	aU = e + hU
	if aU&3 == hV {
		o = aU
		p = aT
		Q = hW
		goto c
	}
	if aT == 0 {
		o = aU
		p = aT
		Q = hW
		goto c
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if kF == 43 {
		ao = aU
		ap = aT
		goto d
	}
	hX = 2
	aV = f - hX
	hY = 0
	hZ = base.B2i32(aV != hY)
	aW = e + hX
	if aW&3 == hY {
		o = aW
		p = aV
		Q = hZ
		goto c
	}
	if aV == 0 {
		o = aW
		p = aV
		Q = hZ
		goto c
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if kG == 43 {
		ao = aW
		ap = aV
		goto d
	}
	dN = 3
	aX = f - dN
	h0 = 0
	h1 = base.B2i32(aX != h0)
	aY = e + dN
	if aY&dN == h0 {
		o = aY
		p = aX
		Q = h1
		goto c
	}
	if aX == 0 {
		o = aY
		p = aX
		Q = h1
		goto c
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if kH == 43 {
		ao = aY
		ap = aX
		goto d
	}
	h2 = 4
	h3 = f - h2
	o = e + h2
	p = h3
	Q = base.B2i32(h3 != 0)
c:
	if Q == 0 {
		goto r
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if kI == 43 {
		dQ = o
		bV = p
		goto s
	}
	if uint32(p) < 4 {
		dQ = o
		bV = p
		goto s
	}
	bU = o
	dO = p
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	h4 = kJ ^ 724249387
	h5 = -2139062144
	if (16843008-h4|h4)&h5 != h5 {
		ao = bU
		ap = dO
		goto d
	}
	h6 = 4
	h7 = bU + h6
	dP = dO - h6
	if 3 < uint32(dP) {
		bU = h7
		dO = dP
		goto bn
	}
	dQ = h7
	bV = dP
s:
	if bV == 0 {
		goto r
	}
	ao = dQ
	ap = bV
d:
	bW = ao
	h8 = ap
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if 43 == kK {
		goto bp
	}
	h9 = 1
	ia = h8 - h9
	if ia != 0 {
		bW = bW + h9
		h8 = ia
		goto bo
	}
r:
	bX = 0
bq:
	if bX != 0 {
		goto br
	}
	dR = f
bs:
	aZ = base.B2i32(8 < dR)
	G = dR
	bY = bX
	goto ac
q:
	o = e
	p = f
	Q = base.B2i32(f != hT)
	goto c
bm:
	ao = e
	ap = f
	goto d
bp:
	bX = bW
	goto bq
br:
	dR = bX - e
	goto bs
ad:
	if aZ != 0 {
		H = e
		N = f
		a4 = aZ
		h = G
		aq = al
		ar = bY
		as = am
		at = an
		goto f
	}
	if G == 0 {
		ah = e
		ax = f
		j = c
		ay = aZ
		dd = G
		g = V
		az = al
		aA = bY
		aB = am
		aC = an
		P = i
		r = d
		K = W
		goto i
	}
	ib = 118
	dS = 16957378
	bZ = e
	dT = G
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	if uint32(b0-91) < 4294967270 {
		goto bu
	}
	ic = b0 | 32
bv:
	id = base.B2i32(base.I32_extend8_s(ib) != ic)
	if id == 0 {
		goto bw
	}
	b2 = b0
	d0 = dS
	a1 = bZ
	a2 = dT
bx:
	ii = base.B2i32(b2 == 95)
	if ii == 0 {
		goto by
	}
bz:
	b3 = d0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = b3 + 1
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	if 4294967269 < uint32(d1&-33-91) {
		b3 = X
		goto t
	}
	if 4294967285 < uint32(d1-58) {
		b3 = X
		goto t
	}
	d2 = d1 & 255
	ij = base.B2i32(d2 == 95)
	if ij == 0 {
		goto bA
	}
bB:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ik = base.B2i32(a3 == 0)
	if a3 == 0 {
		d4 = ik
		d5 = a3
		d6 = X
		d7 = a1
		d8 = a2
		goto u
	}
	il = 1
	im = a1 + il
	d3 = a2 - il
	if d3 != 0 {
		ib = a3
		dS = X
		bZ = im
		dT = d3
		goto bt
	}
	d4 = ik
	d5 = a3
	d6 = X
	d7 = im
	d8 = d3
u:
	kQ = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = e + G
	b5 = f - G
	d9 = d4
	b6 = kQ | 16
	ea = d5
	eb = d6
	ec = d7
	ed = d8
	goto ae
bu:
	ic = b0
	goto bv
bw:
	ie = id
	dU = dS
	dV = bZ
	a0 = dT
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = base.B2i32(a0 == 1)
	if a0 == 1 {
		d4 = kM
		d5 = ie
		d6 = dU
		d7 = dV
		d8 = a0
		goto u
	}
	dW = 1
	ig = a0 - dW
	dX = dV + dW
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	dY = dU + dW
	ih = int32(*(*int8)(unsafe.Add(a, uint32(dY))))
	if uint32(b1-91) < 4294967270 {
		goto bD
	}
	dZ = b1 | 32
bE:
	kN = base.B2i32(ih == dZ)
	if ih == dZ {
		ie = kN
		dU = dY
		dV = dX
		a0 = ig
		goto bC
	}
	b2 = b1
	d0 = dY
	a1 = dX
	a2 = ig
	goto bx
bD:
	dZ = b1
	goto bE
by:
	kO = base.B2i32(b2&255 != 45)
	if b2&255 != 45 {
		H = e
		N = f
		a4 = kO
		h = G
		aq = ii
		ar = d0
		as = a1
		at = a2
		goto f
	}
	goto bz
bA:
	kP = base.B2i32(d2 != 45)
	if d2 != 45 {
		H = e
		N = f
		a4 = kP
		h = G
		aq = ij
		ar = X
		as = a1
		at = a2
		goto f
	}
	goto bB
af:
	m.StepsLeft = b - 1
	kS = Fn7222(m, b4, b5, b6)
	a = m.M
	b = m.StepsLeft
	in = 1
	kT = m.G1
	if kT == in {
		s = b4
		t = b5
		u = c
		v = d9
		w = b6
		x = V
		y = ea
		z = eb
		A = ec
		B = ed
		C = d
		D = W
		E = in
		goto a
	}
	ee = kS
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = ee
	L = d
	goto b
ai:
	if 10 < h {
		aE = H
		ak = N
		aF = c
		aG = a4
		aH = h
		aI = V
		aJ = aq
		aK = ar
		aL = as
		aM = at
		aN = i
		k = d
		aO = W
		goto e
	}
	io = base.B2i32(h == 0)
	if h == 0 {
		ah = H
		ax = N
		j = c
		ay = io
		dd = h
		g = V
		az = aq
		aA = ar
		aB = as
		aC = at
		P = i
		r = d
		K = W
		goto i
	}
	ip = io
	ef = 99
	eg = 16957354
	eh = H
	ei = h
	goto aj
ak:
	iq = ef
	ej = eg
	b7 = eh
	ek = ei
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	el = base.I32_extend8_s(iq)
	em = base.B2i32(uint32(a5-91) < 4294967270)
	if uint32(a5-91) < 4294967270 {
		goto bG
	}
	ir = a5 | 32
bH:
	is = base.B2i32(el != ir)
	if is == 0 {
		goto bI
	}
	ca = a5
	iw = el
	et = ej
	a7 = b7
	a8 = ek
bJ:
	ix = base.B2i32(ca == 95)
	if ix == 0 {
		goto bK
	}
bL:
	cb = et
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = cb + 1
	eu = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	iy = eu - 58
	if 4294967269 < uint32(eu&-33-91) {
		cb = Y
		goto v
	}
	if 4294967285 < uint32(iy) {
		cb = Y
		goto v
	}
	ev = eu & 255
	cc = base.B2i32(ev == 95)
	if cc == 0 {
		goto bM
	}
bN:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	iz = base.B2i32(a9 == 0)
	if a9 == 0 {
		ex = iz
		ey = cc
		ez = a9
		eA = Y
		eB = a7
		eC = a8
		goto w
	}
	iA = 1
	iB = a7 + iA
	ew = a8 - iA
	if ew != 0 {
		iq = a9
		ej = Y
		b7 = iB
		ek = ew
		goto bF
	}
	ex = iz
	ey = cc
	ez = a9
	eA = Y
	eB = iB
	eC = ew
w:
	k1 = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = H + h
	ce = N - h
	eD = ex
	cf = k1 | 32
	eE = ey
	eF = ez
	eG = eA
	eH = eB
	eI = eC
	eJ = em
	goto al
bG:
	ir = a5
	goto bH
bI:
	it = is
	iu = el
	en = ej
	eo = b7
	a6 = ek
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = base.B2i32(a6 == 1)
	if a6 == 1 {
		ex = kX
		ey = it
		ez = iu
		eA = en
		eB = eo
		eC = a6
		goto w
	}
	ep = 1
	iv = a6 - ep
	eq = eo + ep
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(eq))))
	er = en + ep
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(er))))
	if uint32(b8-91) < 4294967270 {
		goto bP
	}
	es = b8 | 32
bQ:
	kY = base.B2i32(b9 == es)
	if b9 == es {
		it = kY
		iu = b9
		en = er
		eo = eq
		a6 = iv
		goto bO
	}
	ca = b8
	iw = b9
	et = er
	a7 = eq
	a8 = iv
	goto bJ
bP:
	es = b8
	goto bQ
bK:
	kZ = base.B2i32(ca&255 != 45)
	if ca&255 != 45 {
		R = H
		Z = N
		eL = kZ
		I = h
		cg = ix
		ch = iw
		ci = et
		cj = a7
		ck = a8
		cl = em
		goto n
	}
	goto bL
bM:
	k0 = base.B2i32(ev != 45)
	if ev != 45 {
		R = H
		Z = N
		eL = k0
		I = h
		cg = cc
		ch = iy
		ci = Y
		cj = a7
		ck = a8
		cl = em
		goto n
	}
	goto bN
am:
	m.StepsLeft = b - 1
	k3 = Fn7222(m, cd, ce, cf)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		s = cd
		t = ce
		u = c
		v = eD
		w = cf
		x = eE
		y = eF
		z = eG
		A = eH
		B = eI
		C = d
		D = eJ
		E = 2
		goto a
	}
	eK = k3
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(c))) = eK
	L = d
	goto b
ap:
	cm = eL
	goto aq
ar:
	if cm != 0 {
		bk = R
		bl = Z
		cJ = cm
		J = I
		cK = cg
		bm = ch
		bn = ci
		bo = cj
		bp = ck
		cL = cl
		goto g
	}
	eM = 117
	eN = 16957396
	eO = R
	eP = I
	goto as
at:
	iC = eM
	eQ = eN
	cn = eO
	eR = eP
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	eS = base.I32_extend8_s(iC)
	eT = base.B2i32(uint32(ba-91) < 4294967270)
	if uint32(ba-91) < 4294967270 {
		goto bS
	}
	iD = ba | 32
bT:
	iE = base.B2i32(eS != iD)
	if iE == 0 {
		goto bU
	}
	cq = ba
	iI = eS
	e0 = eQ
	bc = cn
	bd = eR
bV:
	iJ = base.B2i32(cq == 95)
	if iJ == 0 {
		goto bW
	}
bX:
	cr = e0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = cr + 1
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	iK = e1 - 58
	if 4294967269 < uint32(e1&-33-91) {
		cr = aa
		goto x
	}
	if 4294967285 < uint32(iK) {
		cr = aa
		goto x
	}
	e2 = e1 & 255
	cs = base.B2i32(e2 == 95)
	if cs == 0 {
		goto bY
	}
bZ:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	iL = base.B2i32(be == 0)
	if be == 0 {
		e4 = iL
		e5 = cs
		e6 = be
		e7 = aa
		e8 = bc
		e9 = bd
		goto y
	}
	iM = 1
	iN = bc + iM
	e3 = bd - iM
	if e3 != 0 {
		iC = be
		eQ = aa
		cn = iN
		eR = e3
		goto bR
	}
	e4 = iL
	e5 = cs
	e6 = be
	e7 = aa
	e8 = iN
	e9 = e3
y:
	ld = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = R + I
	cu = Z - I
	fa = e4
	cv = ld | 64
	fb = e5
	fc = e6
	fd = e7
	fe = e8
	ff = e9
	fg = eT
	goto au
bS:
	iD = ba
	goto bT
bU:
	iF = iE
	iG = eS
	eU = eQ
	eV = cn
	bb = eR
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = base.B2i32(bb == 1)
	if bb == 1 {
		e4 = k9
		e5 = iF
		e6 = iG
		e7 = eU
		e8 = eV
		e9 = bb
		goto y
	}
	eW = 1
	iH = bb - eW
	eX = eV + eW
	co = int32(*(*int8)(unsafe.Add(a, uint32(eX))))
	eY = eU + eW
	cp = int32(*(*int8)(unsafe.Add(a, uint32(eY))))
	if uint32(co-91) < 4294967270 {
		goto b1
	}
	eZ = co | 32
b2:
	la = base.B2i32(cp == eZ)
	if cp == eZ {
		iF = la
		iG = cp
		eU = eY
		eV = eX
		bb = iH
		goto b0
	}
	cq = co
	iI = cp
	e0 = eY
	bc = eX
	bd = iH
	goto bV
b1:
	eZ = co
	goto b2
bW:
	lb = base.B2i32(cq&255 != 45)
	if cq&255 != 45 {
		S = R
		ab = Z
		fi = lb
		q = I
		fj = iJ
		cw = iI
		cx = e0
		cy = bc
		cz = bd
		fk = eT
		goto o
	}
	goto bX
bY:
	lc = base.B2i32(e2 != 45)
	if e2 != 45 {
		S = R
		ab = Z
		fi = lc
		q = I
		fj = cs
		cw = iK
		cx = aa
		cy = bc
		cz = bd
		fk = eT
		goto o
	}
	goto bZ
av:
	m.StepsLeft = b - 1
	lf = Fn7222(m, ct, cu, cv)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		s = ct
		t = cu
		u = c
		v = fa
		w = cv
		x = fb
		y = fc
		z = fd
		A = fe
		B = ff
		C = d
		D = fg
		E = 3
		goto a
	}
	fh = lf
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = fh
	L = d
	goto b
ay:
	fl = 6
	lj = base.B2i32(q == fl)
	if q == fl {
		au = S
		bq = ab
		i5 = lj
		i6 = q
		ad = fl
		i7 = cw
		i8 = cx
		i9 = cy
		ja = cz
		fO = 1
		goto aF
	}
	iO = 104
	fm = 16957372
	cA = S
	fn = q
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	fo = base.I32_extend8_s(iO)
	fp = base.B2i32(uint32(bf-91) < 4294967270)
	if uint32(bf-91) < 4294967270 {
		goto b4
	}
	iP = bf | 32
b5:
	iQ = base.B2i32(fo != iP)
	if iQ == 0 {
		goto b6
	}
	cD = bf
	iU = fo
	fw = fm
	bh = cA
	bi = fn
b7:
	iV = base.B2i32(cD == 95)
	if iV == 0 {
		goto b8
	}
b9:
	cE = fw
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = cE + 1
	fx = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	iW = fx - 58
	if 4294967269 < uint32(fx&-33-91) {
		cE = ac
		goto z
	}
	if 4294967285 < uint32(iW) {
		cE = ac
		goto z
	}
	fy = fx & 255
	cF = base.B2i32(fy == 95)
	if cF == 0 {
		goto ca
	}
cb:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	iX = base.B2i32(bj == 0)
	if bj == 0 {
		fA = iX
		fB = cF
		fC = bj
		fD = ac
		fE = bh
		fF = bi
		goto A
	}
	iY = 1
	iZ = bh + iY
	fz = bi - iY
	if fz != 0 {
		iO = bj
		fm = ac
		cA = iZ
		fn = fz
		goto b3
	}
	fA = iX
	fB = cF
	fC = bj
	fD = ac
	fE = iZ
	fF = fz
A:
	lo = *(*int32)(unsafe.Add(a, uint32(c)))
	cG = S + q
	cH = ab - q
	fG = fA
	cI = lo | 128
	fH = fB
	fI = fC
	fJ = fD
	fK = fE
	fL = fF
	fM = fp
	goto az
b4:
	iP = bf
	goto b5
b6:
	iR = iQ
	iS = fo
	fq = fm
	fr = cA
	bg = fn
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = base.B2i32(bg == 1)
	if bg == 1 {
		fA = lk
		fB = iR
		fC = iS
		fD = fq
		fE = fr
		fF = bg
		goto A
	}
	fs = 1
	iT = bg - fs
	ft = fr + fs
	cB = int32(*(*int8)(unsafe.Add(a, uint32(ft))))
	fu = fq + fs
	cC = int32(*(*int8)(unsafe.Add(a, uint32(fu))))
	if uint32(cB-91) < 4294967270 {
		goto cd
	}
	fv = cB | 32
ce:
	ll = base.B2i32(cC == fv)
	if cC == fv {
		iR = ll
		iS = cC
		fq = fu
		fr = ft
		bg = iT
		goto cc
	}
	cD = cB
	iU = cC
	fw = fu
	bh = ft
	bi = iT
	goto b7
cd:
	fv = cB
	goto ce
b8:
	lm = base.B2i32(cD&255 != 45)
	if cD&255 != 45 {
		bk = S
		bl = ab
		cJ = lm
		J = q
		cK = iV
		bm = iU
		bn = fw
		bo = bh
		bp = bi
		cL = fp
		goto g
	}
	goto b9
ca:
	ln = base.B2i32(fy != 45)
	if fy != 45 {
		bk = S
		bl = ab
		cJ = ln
		J = q
		cK = cF
		bm = iW
		bn = ac
		bo = bh
		bp = bi
		cL = fp
		goto g
	}
	goto cb
aA:
	m.StepsLeft = b - 1
	lq = Fn7222(m, cG, cH, cI)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		s = cG
		t = cH
		u = c
		v = fG
		w = cI
		x = fH
		y = fI
		z = fJ
		A = fK
		B = fL
		C = d
		D = fM
		E = 4
		goto a
	}
	fN = lq
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = fN
	L = d
	goto b
aD:
	i0 = base.B2i32(J < 7)
	i1 = base.B2i32(8 < J)
	if 8 < J {
		af = bk
		aw = bl
		jj = i1
		O = J
		gm = J
		gn = bm
		gp = bn
		gq = bo
		gr = bp
		gs = i0
		goto aP
	}
	i2 = i1
	i3 = J
	i4 = i0
	goto aE
aG:
	fP = 121
	fQ = 16957387
	fR = au
	fS = ad
	goto aH
aI:
	cM = fP
	fT = fQ
	cN = fR
	fU = fS
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(cN))))
	if uint32(br-91) < 4294967270 {
		goto cg
	}
	jb = br | 32
ch:
	if base.I32_extend8_s(cM) == jb {
		goto ci
	}
	bt = br
	f0 = fT
	bu = cN
	bv = fU
cj:
	if bt != 95 {
		goto ck
	}
cl:
	cP = f0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = cP + 1
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(cP))))
	jf = f1 - 58
	if 4294967269 < uint32(f1&-33-91) {
		cP = ae
		goto B
	}
	if 4294967285 < uint32(jf) {
		cP = ae
		goto B
	}
	av = f1 & 255
	if av != 95 {
		goto cm
	}
cn:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cQ == 0 {
		f3 = av
		f4 = cQ
		f5 = ae
		f6 = bu
		f7 = bv
		goto C
	}
	jg = 1
	jh = bu + jg
	f2 = bv - jg
	if f2 != 0 {
		cM = cQ
		fT = ae
		cN = jh
		fU = f2
		goto cf
	}
	f3 = av
	f4 = cQ
	f5 = ae
	f6 = jh
	f7 = f2
C:
	lz = *(*int32)(unsafe.Add(a, uint32(c)))
	cR = au + ad
	cS = bq - ad
	f8 = f3
	cT = lz | 256
	f9 = f4
	ga = f5
	gb = f6
	gc = f7
	goto aJ
cg:
	jb = br
	goto ch
ci:
	jc = br
	fV = fT
	fW = cN
	cO = fU
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO == 1 {
		f3 = jc
		f4 = cM
		f5 = fV
		f6 = fW
		f7 = cO
		goto C
	}
	fX = 1
	jd = cO - fX
	fY = fW + fX
	bs = int32(*(*int8)(unsafe.Add(a, uint32(fY))))
	fZ = fV + fX
	lw = int32(*(*int8)(unsafe.Add(a, uint32(fZ))))
	if uint32(bs-91) < 4294967270 {
		goto cp
	}
	je = bs | 32
cq:
	if lw == je {
		jc = bs
		fV = fZ
		fW = fY
		cO = jd
		goto co
	}
	bt = bs
	f0 = fZ
	bu = fY
	bv = jd
	goto cj
cp:
	je = bs
	goto cq
ck:
	lx = base.B2i32(bt&255 != 45)
	if bt&255 != 45 {
		ge = au
		gf = bq
		gg = bt
		gh = lx
		gi = cM
		gj = f0
		gk = bu
		gl = bv
		goto p
	}
	goto cl
cm:
	ly = base.B2i32(av != 45)
	if av != 45 {
		ge = au
		gf = bq
		gg = av
		gh = ly
		gi = jf
		gj = ae
		gk = bu
		gl = bv
		goto p
	}
	goto cn
aK:
	m.StepsLeft = b - 1
	lB = Fn7222(m, cR, cS, cT)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		s = cR
		t = cS
		u = c
		v = f8
		w = cT
		x = ad
		y = f9
		z = ga
		A = gb
		B = gc
		C = d
		D = fO
		E = 5
		goto a
	}
	gd = lB
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(c))) = gd
	L = d
	goto b
aN:
	ji = gh
	goto aO
aQ:
	cU = jj
	goto aR
aS:
	if cU != 0 {
		c5 = af
		c6 = aw
		c7 = cU
		bB = O
		c8 = gm
		c9 = gn
		da = gp
		db = gq
		dc = gr
		goto h
	}
	cV = 115
	gt = 16957346
	cW = af
	gu = O
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(cW))))
	if uint32(bw-91) < 4294967270 {
		goto cs
	}
	jk = bw | 32
ct:
	jl = base.B2i32(base.I32_extend8_s(cV) != jk)
	if jl == 0 {
		goto cu
	}
	cY = bw
	gB = gt
	by = cW
	bz = gu
cv:
	jq = base.B2i32(cY == 95)
	if base.B2i32(jq == 0)&base.B2i32(cY&255 != 45) != 0 {
		c5 = af
		c6 = aw
		c7 = cY
		bB = O
		c8 = jq
		c9 = cV
		da = gB
		db = by
		dc = bz
		goto h
	}
	cZ = gB
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = cZ + 1
	gC = int32(*(*int8)(unsafe.Add(a, uint32(cZ))))
	jr = gC - 58
	if 4294967269 < uint32(gC&-33-91) {
		cZ = ag
		goto D
	}
	if 4294967285 < uint32(jr) {
		cZ = ag
		goto D
	}
	bA = gC & 255
	c0 = base.B2i32(bA == 95)
	if base.B2i32(c0 == 0)&base.B2i32(bA != 45) != 0 {
		c5 = af
		c6 = aw
		c7 = bA
		bB = O
		c8 = c0
		c9 = jr
		da = ag
		db = by
		dc = bz
		goto h
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if c1 == 0 {
		gE = bA
		gF = c0
		gG = c1
		gH = ag
		gI = by
		gJ = bz
		goto E
	}
	js = 1
	jt = by + js
	gD = bz - js
	if gD != 0 {
		cV = c1
		gt = ag
		cW = jt
		gu = gD
		goto cr
	}
	gE = bA
	gF = c0
	gG = c1
	gH = ag
	gI = jt
	gJ = gD
E:
	lI = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = af + O
	c3 = aw - O
	gK = gE
	c4 = lI | 512
	gL = gF
	gM = gG
	gN = gH
	gO = gI
	gP = gJ
	goto aT
cs:
	jk = bw
	goto ct
cu:
	jm = bw
	jn = jl
	gv = gt
	gw = cW
	cX = gu
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cX == 1 {
		gE = jm
		gF = jn
		gG = cV
		gH = gv
		gI = gw
		gJ = cX
		goto E
	}
	gx = 1
	jo = cX - gx
	gy = gw + gx
	bx = int32(*(*int8)(unsafe.Add(a, uint32(gy))))
	gz = gv + gx
	jp = int32(*(*int8)(unsafe.Add(a, uint32(gz))))
	if uint32(bx-91) < 4294967270 {
		goto cx
	}
	gA = bx | 32
cy:
	lH = base.B2i32(jp == gA)
	if jp == gA {
		jm = bx
		jn = lH
		gv = gz
		gw = gy
		cX = jo
		goto cw
	}
	cY = bx
	gB = gz
	by = gy
	bz = jo
	goto cv
cx:
	gA = bx
	goto cy
aU:
	m.StepsLeft = b - 1
	lK = Fn7222(m, c2, c3, c4)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		s = c2
		t = c3
		u = c
		v = gK
		w = c4
		x = gL
		y = gM
		z = gN
		A = gO
		B = gP
		C = d
		D = gs
		E = 6
		goto a
	}
	gQ = lK
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(c))) = gQ
	L = d
	goto b
aX:
	ju = c8
	goto aY
aZ:
	lP = 16957403
	if g == 0 {
		goto cz
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	gR = lP
	de = ah
	gS = g
	jv = lQ
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(de))))
	if uint32(df-91) < 4294967270 {
		goto cB
	}
	jw = df | 32
cC:
	if base.I32_extend8_s(jv) == jw {
		goto cD
	}
	jC = gR
	jD = de
	jE = gS
	gX = df
cE:
	if gX == 95 {
		goto F
	}
	if gX&255 == 45 {
		goto F
	}
	dj = 0
j:
	dk = base.B2i32(dj == 0)
	goto a0
cz:
	dj = 0
	goto j
cF:
	dj = gZ
	goto j
k:
	goto cF
cB:
	jw = df
	goto cC
cD:
	jx = gR
	jy = de
	gT = gS
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jz = 1
	if gT == jz {
		gZ = jz
		goto k
	}
	gU = 1
	jA = gT - gU
	gV = jx + gU
	lR = int32(*(*int8)(unsafe.Add(a, uint32(gV))))
	gW = jy + gU
	dg = int32(*(*int8)(unsafe.Add(a, uint32(gW))))
	if uint32(dg-91) < 4294967270 {
		goto cH
	}
	jB = dg | 32
cI:
	if lR == jB {
		jx = gV
		jy = gW
		gT = jA
		goto cG
	}
	jC = gV
	jD = gW
	jE = jA
	gX = dg
	goto cE
cH:
	jB = dg
	goto cI
F:
	dh = jC
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = dh + 1
	gY = int32(*(*int8)(unsafe.Add(a, uint32(dh))))
	if 4294967269 < uint32(gY&-33-91) {
		dh = di
		goto G
	}
	if 4294967285 < uint32(gY-58) {
		dh = di
		goto G
	}
	jF = gY & 255
	if jF == 95 {
		goto cJ
	}
	if jF != 45 {
		dj = 0
		goto j
	}
cJ:
	jG = 1
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if jH == 0 {
		gZ = jG
		goto k
	}
	jI = 1
	jJ = jE - jI
	if jJ != 0 {
		gR = di
		de = jD + jI
		gS = jJ
		jv = jH
		goto cA
	}
	gZ = jG
	goto k
a1:
	if dk != 0 {
		ai = ah
		aD = ax
		g1 = dk
		goto a6
	}
	lT = *(*int32)(unsafe.Add(a, uint32(j)))
	dl = ah + g
	dm = ax - g
	dn = lT | 1024
	goto a2
a3:
	m.StepsLeft = b - 1
	lV = Fn7222(m, dl, dm, dn)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		s = dl
		t = dm
		u = j
		v = ay
		w = dn
		x = g
		y = az
		z = aA
		A = aB
		B = aC
		C = r
		D = K
		E = 7
		goto a
	}
	g0 = lV
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(j))) = g0
	L = r
	goto b
a7:
	jK = 0
	if base.B2i32(g == jK)|base.B2i32(K == jK) != 0 {
		aE = ai
		ak = aD
		aF = j
		aG = ay
		aH = g1
		aI = g
		aJ = az
		aK = aA
		aL = aB
		aM = aC
		aN = P
		k = r
		aO = K
		goto e
	}
	do = 105
	g2 = 16957365
	dp = ai
	g3 = g
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	jL = bC | 32
	if uint32(bC-91) < 4294967270 {
		goto cL
	}
	jM = jL
cM:
	if base.I32_extend8_s(do) == jM {
		goto cN
	}
	dr = bC
	g9 = jL
	ha = g2
	bE = dp
	bF = g3
cO:
	if base.B2i32(dr != 95)&base.B2i32(dr&255 != 45) != 0 {
		aE = ai
		ak = aD
		aF = j
		aG = dr
		aH = g9
		aI = g
		aJ = do
		aK = ha
		aL = bE
		aM = bF
		aN = P
		k = r
		aO = K
		goto e
	}
	ds = ha
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = ds + 1
	hb = int32(*(*int8)(unsafe.Add(a, uint32(ds))))
	jR = hb - 58
	if 4294967269 < uint32(hb&-33-91) {
		ds = aj
		goto H
	}
	if 4294967285 < uint32(jR) {
		ds = aj
		goto H
	}
	bG = hb & 255
	if base.B2i32(bG != 95)&base.B2i32(bG != 45) != 0 {
		aE = ai
		ak = aD
		aF = j
		aG = bG
		aH = g9
		aI = g
		aJ = jR
		aK = aj
		aL = bE
		aM = bF
		aN = P
		k = r
		aO = K
		goto e
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dt == 0 {
		hd = bG
		he = dt
		hf = aj
		hg = bE
		hh = bF
		goto I
	}
	jS = 1
	jT = bE + jS
	hc = bF - jS
	if hc != 0 {
		do = dt
		g2 = aj
		dp = jT
		g3 = hc
		goto cK
	}
	hd = bG
	he = dt
	hf = aj
	hg = jT
	hh = hc
I:
	l3 = *(*int32)(unsafe.Add(a, uint32(j)))
	du = ai + g
	dv = aD - g
	hi = hd
	dw = l3 | 2048
	hj = he
	hk = hf
	hl = hg
	hm = hh
	goto a8
cL:
	jM = bC
	goto cM
cN:
	jN = bC
	g4 = g2
	g5 = dp
	dq = g3
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dq == 1 {
		hd = jN
		he = do
		hf = g4
		hg = g5
		hh = dq
		goto I
	}
	g6 = 1
	jO = dq - g6
	g7 = g5 + g6
	bD = int32(*(*int8)(unsafe.Add(a, uint32(g7))))
	jP = bD | 32
	g8 = g4 + g6
	lZ = int32(*(*int8)(unsafe.Add(a, uint32(g8))))
	if uint32(bD-91) < 4294967270 {
		goto cQ
	}
	jQ = jP
cR:
	if lZ == jQ {
		jN = bD
		g4 = g8
		g5 = g7
		dq = jO
		goto cP
	}
	dr = bD
	g9 = jP
	ha = g8
	bE = g7
	bF = jO
	goto cO
cQ:
	jQ = bD
	goto cR
a9:
	m.StepsLeft = b - 1
	l5 = Fn7222(m, du, dv, dw)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		s = du
		t = dv
		u = j
		v = hi
		w = dw
		x = g
		y = hj
		z = hk
		A = hl
		B = hm
		C = r
		D = K
		E = 8
		goto a
	}
	hn = l5
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(j))) = hn
	L = r
	goto b
bc:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ak
	dx = k + 16
	goto bd
be:
	dy = 0
	ma = m.G1
	if ma == 2 {
		goto cS
	}
	bI = 16957461
	aP = dx
	jU = dy
	jV = dy
	ho = dy
cT:
	mk = m.G1
	if mk == 2 {
		goto cU
	}
	dz = dy
cV:
	mr = m.G1
	if mr == 0 {
		goto cW
	}
	hp = jU
	T = jV
cX:
	mv = m.G1
	if mv == 0 {
		goto cY
	}
	dA = hp
cZ:
	mw = m.G1
	jX = 0
	if base.B2i32(mw == jX)|base.B2i32(dz == jX) != 0 {
		goto c0
	}
	dB = dA
c1:
	mz = m.G1
	if mz == 0 {
		goto c2
	}
	dC = ho
c3:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(dz == 1) != 0 {
		goto c4
	}
	hq = aP
c5:
	mE = m.G1
	if mE == 0 {
		goto c6
	}
	hr = bI
	hs = hq
	ht = dB
c7:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(dz == 2) != 0 {
		goto c8
	}
J:
	mK = m.G1
	if mK == 0 {
		goto c9
	}
K:
	mU = m.G1
	if mU == 1 {
		s = dx
		t = ak
		u = aF
		v = aG
		w = aH
		x = aI
		y = aJ
		z = aK
		A = aL
		B = aM
		C = k
		D = aO
		E = 9
		goto a
	}
	goto bf
cS:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 20
	me = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = *(*int32)(unsafe.Add(a, uint32(bH)))
	mg = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	mi = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	mj = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	bI = mf
	aP = mj
	jU = mg
	jV = mh
	ho = mi
	goto cT
l:
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = hy
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 4
	mQ = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hu
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = hw
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = hx
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT + 20
	goto K
cU:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	dz = mq
	goto cV
cW:
	ms = m.G0
	jW = ms - 16
	m.G0 = jW
	m.StepsLeft = b - 1
	mt = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	hp = base.B2i32(mu == 2)
	T = jW
	goto cX
cY:
	if hp != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aP
	dA = T + 8
	goto cZ
c0:
	m.StepsLeft = b - 1
	mx = Fn8823(m, dA)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		hu = bI
		hv = aP
		hw = dA
		hx = ho
		hy = 0
		goto l
	}
	dB = mx
	goto c1
c2:
	mA = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dC = mA
	goto c3
c4:
	m.StepsLeft = b - 1
	mC = Fn3993(m, 0, dB, dC, bI, aP)
	a = m.M
	b = m.StepsLeft
	jY = 1
	mD = m.G1
	if mD == jY {
		hu = bI
		hv = aP
		hw = dB
		hx = dC
		hy = jY
		goto l
	}
	hq = mC
	goto c5
c6:
	mF = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = hq
	mG = *(*int32)(unsafe.Add(a, _consts[75]))
	hr = mF
	hs = mG
	ht = T + 12
	goto c7
c8:
	jZ = 1
	m.StepsLeft = b - 1
	mI = Fn8705(m, hr, hs, jZ, ht)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == jZ {
		hu = hr
		hv = hs
		hw = ht
		hx = dC
		hy = 2
		goto l
	}
	goto J
c9:
	m.G0 = T + 16
	goto K
bg:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 18079232
	*(*int32)(unsafe.Add(a, uint32(k))) = 66
	goto bh
bi:
	dD = 0
	mX = m.G1
	if mX == 2 {
		goto da
	}
	bL = 16956086
	aQ = k
	j0 = dD
	j1 = dD
	hz = dD
db:
	m7 = m.G1
	if m7 == 2 {
		goto dc
	}
	dE = dD
dd:
	ne = m.G1
	if ne == 0 {
		goto de
	}
	hA = j0
	U = j1
df:
	ni = m.G1
	if ni == 0 {
		goto dg
	}
	dF = hA
dh:
	nj = m.G1
	j3 = 0
	if base.B2i32(nj == j3)|base.B2i32(dE == j3) != 0 {
		goto di
	}
	dG = dF
dj:
	nm = m.G1
	if nm == 0 {
		goto dk
	}
	dH = hz
dl:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(dE == 1) != 0 {
		goto dm
	}
	hB = aQ
dn:
	nr = m.G1
	if nr == 0 {
		goto do
	}
	hC = bL
	hD = hB
	hE = dG
dp:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(dE == 2) != 0 {
		goto dq
	}
L:
	nx = m.G1
	if nx == 0 {
		goto dr
	}
M:
	nH = m.G1
	if nH == 1 {
		s = dx
		t = ak
		u = aF
		v = aG
		w = aH
		x = aI
		y = aJ
		z = aK
		A = aL
		B = aM
		C = k
		D = aO
		E = 10
		goto a
	}
	goto bj
da:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 20
	m1 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	m3 = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	m5 = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	m6 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	bL = m2
	aQ = m6
	j0 = m3
	j1 = m4
	hz = m5
	goto db
m:
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = hJ
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 4
	nD = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = hF
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = hG
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = hH
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = hI
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 20
	goto M
dc:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	dE = nd
	goto dd
de:
	nf = m.G0
	j2 = nf - 16
	m.G0 = j2
	m.StepsLeft = b - 1
	ng = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	hA = base.B2i32(nh == 2)
	U = j2
	goto df
dg:
	if hA != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aQ
	dF = U + 8
	goto dh
di:
	m.StepsLeft = b - 1
	nk = Fn8823(m, dF)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		hF = bL
		hG = aQ
		hH = dF
		hI = hz
		hJ = 0
		goto m
	}
	dG = nk
	goto dj
dk:
	nn = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dH = nn
	goto dl
dm:
	m.StepsLeft = b - 1
	np = Fn3993(m, 0, dG, dH, bL, aQ)
	a = m.M
	b = m.StepsLeft
	j4 = 1
	nq = m.G1
	if nq == j4 {
		hF = bL
		hG = aQ
		hH = dG
		hI = dH
		hJ = j4
		goto m
	}
	hB = np
	goto dn
do:
	ns = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = hB
	nt = *(*int32)(unsafe.Add(a, _consts[75]))
	hC = ns
	hD = nt
	hE = U + 12
	goto dp
dq:
	j5 = 1
	m.StepsLeft = b - 1
	nv = Fn8705(m, hC, hD, j5, hE)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == j5 {
		hF = hC
		hG = hD
		hH = hE
		hI = dH
		hJ = 2
		goto m
	}
	goto L
dr:
	m.G0 = U + 16
	goto M
bk:
	m.G0 = L + 32
	goto bl
}
func Fn8209(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, jR, jS, jT, jU, jV, Z, jW, jX, jY, jZ, j0, j1, j2, j3, f int32
	var e, fK, fL, fM, fN, fO, fP, j4, j5, j6, j7, j8, j9, ka, h, kb int32
	var kc, T, fQ, kd, ke, da, bP, bQ, d, bk, g, u, kf, fR, kg, kh int32
	var ki, bl, bR, kj, kk, fS, kl, db, km, kn, bS, bT, ko, kp, kq, kr int32
	var ks, kt, bU, ku, kv, kw, kx, bV, dc, dd, de, ky, kz, kA, kB, kC int32
	var kD, kE, kF, fT, fU, kG, kH, fV, kI, kJ, kK, kL, kM, kN, kO, bW int32
	var kP, kQ, kR, fW, kS, E, kT, bm, kU, bX, kV, fX, kW, fY, bn, N int32
	var kX, fZ, bY, kY, f0, kZ, k0, k1, k2, k3, df, k4, k5, k6, aN, dg int32
	var f1, k7, k8, k9, la, lb, lc, ld, dh, le, lf, bZ, b0, b1, lg, f2 int32
	var f3, lh, li, b2, lj, lk, ll, f4, lm, ln, di, lo, f5, lp, lq, f6 int32
	var f7, lr, ls, lt, lu, lv, lw, dj, lx, ly, lz, f8, lA, b3, lB, lC int32
	var lD, lE, lF, lG, lH, lI, b4, lJ, lK, lL, lM, lN, lO, lP, lQ, f9 int32
	var ga, gb, lR, lS, gc, lT, lU, lV, lW, lX, lY, gd, lZ, l2, l3, l4 int32
	var l5, ge, l6, F, l7, l8, gf, gg, l9, gh, gi, gj, b5, ma, dk, b6 int32
	var dl, gk, gl, aZ, a0, aa, mb, dm, mc, md, me, mf, mg, b7, mh, mi int32
	var mj, mk, b8, dn, do, dp, ml, mm, mn, mo, mp, mq, mr, ms, gm, gn int32
	var mt, mu, gp, mv, mw, mx, my, mz, mA, mB, b9, mC, mD, mE, gq, mF int32
	var ca, mG, mH, mI, mJ, mK, mL, mM, mN, cb, mO, mP, mQ, mR, mS, mT int32
	var mU, mV, gr, gs, gt, mW, mX, gu, mY, mZ, m0, m1, m2, m3, gv, m4 int32
	var m5, m6, m7, m8, gw, m9, O, na, nb, gx, nc, nd, aw, gy, gz, bo int32
	var dq, ne, gA, gB, nf, gC, bp, bq, ng, nh, ni, gD, nj, cc, nk, gE int32
	var gF, dr, nl, gG, nm, nn, no, np, nq, ds, nr, gH, ns, nt, nu, nv int32
	var nw, nx, ny, gI, nz, gJ, nA, cd, nB, gK, gL, nC, nD, ab, nE, gM int32
	var gN, gO, nF, gP, nG, nH, nI, nJ, nK, nL, nM, dt, nN, nO, nP, du int32
	var nQ, dv, nR, gQ, nS, gR, aO, nT, ce, nU, dw, gS, cf, cg, gT, gU int32
	var gV, gW, gX, dx, dy, dz, nV, dA, nW, nX, nY, nZ, n0, ch, n1, n2 int32
	var n3, n4, P, ax, gY, gZ, n5, n6, n7, n8, n9, oa, ob, br, oc, od int32
	var dB, ci, cj, oe, g0, g1, g2, dC, of, g3, og, oh, dD, oi, U, ck int32
	var oj, bs, ok, ol, cl, om, dE, on, oo, dF, op, aP, oq, or, os, dG int32
	var ot, ou, ov, g4, dH, ow, cm, cn, co, cp, ox, oy, oz, oA, oB, oC int32
	var cq, oD, oE, oF, g5, oG, g6, g7, V, bt, Q, oH, dI, oI, oJ, g8 int32
	var oK, oL, C, g9, ha, oM, hb, hc, hd, dJ, G, oN, dK, oO, oP, oQ int32
	var oR, oS, dL, oT, oU, oV, cr, a1, he, oW, oX, oY, oZ, o0, o1, o2 int32
	var hf, o3, o4, hg, a2, o5, hh, o6, o7, ay, o8, hi, hj, o9, pa, dM int32
	var hk, cs, dN, bu, dO, hl, hm, pb, dP, pc, hn, dQ, pd, pe, pf, pg int32
	var ph, pi, dR, pj, pk, pl, ho, pm, ct, pn, po, cu, pp, bv, pq, pr int32
	var ps, pt, pu, ac, pv, pw, px, py, pz, pA, pB, pC, pD, bw, dS, dT int32
	var dU, dV, dW, hp, dX, dY, pE, pF, pG, pH, pI, pJ, pK, dZ, pL, pM int32
	var d0, az, pN, hq, pO, pP, d1, pQ, hr, hs, aQ, ht, d2, d3, d4, pR int32
	var pS, d5, d6, d7, cv, d8, d9, pT, pU, hu, pV, hv, pW, hw, hx, hy int32
	var hz, pX, pY, pZ, p0, p1, p2, ad, p3, p4, p5, hA, p6, a3, p7, aR int32
	var hB, p8, hC, ae, W, af, p9, a4, bx, a5, qa, hD, qb, hE, ea, hF int32
	var hG, qc, qd, hH, cw, y, R, S, qe, hI, hJ, cx, qf, hK, hL, hM int32
	var eb, qg, ec, qh, qi, qj, qk, ql, ed, qm, qn, qo, cy, a6, hN, qp int32
	var qq, qr, qs, qt, qu, qv, hO, qw, qx, hP, a7, qy, hQ, qz, qA, aA int32
	var qB, hR, hS, qC, qD, ee, hT, cz, ef, by, eg, hU, hV, qE, eh, qF int32
	var hW, ei, qG, qH, qI, qJ, qK, qL, ej, qM, qN, qO, hX, qP, cA, qQ int32
	var qR, cB, qS, bz, qT, qU, qV, qW, qX, ag, qY, qZ, q0, q1, q2, q3 int32
	var q4, q5, q6, bA, ek, el, em, en, eo, hY, ep, eq, q7, q8, q9, ra int32
	var rb, rc, rd, er, re, rf, es, aB, rg, hZ, rh, ri, et, rj, h0, h1 int32
	var aS, h2, eu, ev, ew, rk, rl, ex, ey, ez, cC, eA, eB, rm, rn, h3 int32
	var ro, h4, rp, h5, h6, h7, h8, rq, rr, rs, rt, ru, rv, ah, rw, rx int32
	var ry, h9, rz, a8, rA, aT, ia, rB, ib, ai, aj, rC, ic, w, aC, D int32
	var rD, rE, id, ie, ig, eC, rF, eD, rG, rH, rI, rJ, rK, eE, rL, rM int32
	var rN, cD, a9, ih, rO, rP, rQ, rR, rS, rT, rU, ii, rV, rW, ij, ba int32
	var rX, ik, rY, rZ, aD, r0, il, im, r1, r2, eF, in, cE, eG, bB, eH int32
	var io, ip, r3, eI, r4, iq, eJ, r5, r6, r7, r8, r9, sa, eK, sb, sc int32
	var sd, ir, se, cF, sf, sg, cG, sh, bC, si, sj, sk, sl, sm, ak, sn int32
	var so, sp, sq, sr, ss, st, su, sv, bD, eL, eM, eN, eO, eP, is, eQ int32
	var eR, sw, sx, sy, sz, sA, sB, sC, eS, sD, sE, eT, aE, sF, it, sG int32
	var sH, eU, sI, iu, iv, aU, iw, eV, eW, eX, sJ, sK, eY, eZ, e0, cH int32
	var e1, e2, sL, sM, ix, sN, iy, sO, iz, iA, iB, iC, sP, sQ, sR, sS int32
	var sT, sU, al, sV, sW, sX, iD, sY, bb, sZ, aV, iE, s0, iF, am, X int32
	var an, ao, s1, v, x, K, L, c, H, t, z, s2, cI, cJ, s3, s4 int32
	var s5, cK, cL, ap, s6, s7, s8, iG, cM, I, s9, e3, ta, tb, tc, iH int32
	var td, aF, iI, iJ, cN, J, te, iK, iL, iM, e4, tf, e5, tg, th, ti int32
	var tj, tk, e6, tl, tm, tn, cO, bc, iN, to, tp, tq, tr, ts, tt, tu int32
	var iO, tv, tw, iP, bd, tx, iQ, ty, tz, aG, tA, iR, iS, tB, tC, e7 int32
	var iT, cP, e8, bE, e9, iU, iV, tD, fa, tE, iW, fb, tF, tG, tH, tI int32
	var tJ, tK, fc, tL, tM, tN, iX, tO, cQ, tP, tQ, cR, tR, bF, tS, tT int32
	var tU, tV, tW, aq, tX, tY, tZ, t0, t1, t2, t3, t4, t5, bG, fd, fe int32
	var ff, fg, fh, iY, fi, fj, t6, t7, t8, t9, ua, ub, uc, fk, ud, ue int32
	var fl, aH, uf, iZ, ug, uh, fm, ui, i0, i1, aW, i2, fn, fo, fp, uj int32
	var uk, fq, fr, fs, cS, ft, fu, ul, um, i3, un, i4, uo, i5, i6, i7 int32
	var i8, up, uq, ur, us, ut, uu, ar, uv, uw, ux, i9, uy, be, uz, ja int32
	var uA, jb, fv, jc, bH, uB, bf, bg, uC, cT, cU, uD, uE, uF, jd, je int32
	var uG, jf, cV, aI, uH, uI, fw, fx, uJ, uK, bI, uL, uM, uN, bJ, uO int32
	var jg, uP, uQ, uR, fy, uS, cW, uT, fz, fA, cX, uU, uV, uW, uX, uY int32
	var uZ, cY, u0, u1, u2, u3, cZ, fB, fC, fD, u4, u5, u6, u7, u8, u9 int32
	var va, vb, jh, ji, vc, vd, jj, ve, vf, vg, vh, vi, vj, vk, c0, vl int32
	var vm, vn, jk, vo, fE, vp, vq, jl, jm, vr, jn, jo, vs, i, j, k int32
	var l, n, o, p, q, r, vt, vu, vv, vw, vx, vy, as, vz, vA, vB int32
	var vC, jp, jq, jr, B, js, c1, c2, bK, vD, vE, aX, jt, ju, aJ, fF int64
	var Y, bL, c3, jv, c4, jw, at, jx, bh, jy, au, bM, c5, jz, c6, jA int64
	var aK, aY, bN, c7, jB, c8, jC, av, jD, A, vF, jE, jF, aL, jG, jH int64
	var c9, fG, jI, jJ, fH, jK, jL, fI, bO, jM, jN, bi, vG, jO, fJ, jP int64
	var jQ, bj, s int64
	aM = 0
	jR = m.G1
	if jR == 2 {
		goto Z
	}
	f = l0
	e = l1
	fK = aM
	fL = aM
	fM = aM
	fN = aM
	fO = aM
	fP = aM
	jp = 0
aa:
	j4 = m.G1
	if j4 == 2 {
		goto ab
	}
	h = aM
ac:
	kb = m.G1
	if kb == 0 {
		goto ad
	}
	bP = fK
	bQ = fL
	d = fM
	bk = fN
	g = fO
	u = fP
	B = jp
ae:
	kf = m.G1
	fR = 0
	if base.B2i32(kf == fR)|base.B2i32(h == fR) != 0 {
		goto af
	}
ag:
	kh = m.G1
	if kh == 0 {
		goto ah
	}
	bl = bP
	bR = bQ
ai:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(h == 1) != 0 {
		goto aj
	}
	db = bR
ak:
	km = m.G1
	if km == 0 {
		goto al
	}
	bS = db
	bT = bk
am:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(h == 2) != 0 {
		goto an
	}
	E = bS
ao:
	kT = m.G1
	if kT != 0 {
		goto ap
	}
	bm = base.B2i32(E == 10)
aq:
	kU = m.G1
	if kU == 0 {
		goto ar
	}
	bX = bl
as:
	kV = m.G1
	if kV == 0 {
		goto at
	}
	bn = bX
	N = bm
au:
	kX = m.G1
	if kX == 0 {
		goto av
	}
	bY = bn
aw:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(h == 3) != 0 {
		goto ax
	}
	b3 = E
ay:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(h == 4) != 0 {
		goto az
	}
	F = b3
aA:
	l7 = m.G1
	if l7 == 0 {
		goto aB
	}
	gj = bY
	b5 = F
aC:
	ma = m.G1
	if ma == 0 {
		goto aD
	}
	gk = gj
	gl = N
aE:
	aZ = gk
	a0 = b5
	aa = gl
j:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(h == 5) != 0 {
		goto aF
	}
	ca = a0
aG:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(h == 6) != 0 {
		goto aH
	}
	O = ca
aI:
	na = m.G1
	if na == 0 {
		goto aJ
	}
	gz = aZ
	bo = O
	dq = aa
aK:
	ne = m.G1
	if ne == 0 {
		goto aL
	}
	bp = gz
	bq = dq
aM:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(h == 7) != 0 {
		goto aN
	}
	gD = bo
aO:
	nj = m.G1
	if nj == 0 {
		goto aP
	}
	cc = gD
	c1 = B
aQ:
	nk = m.G1
	if nk == 0 {
		goto aR
	}
	dr = cc
	bK = c1
aS:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(h == 8) != 0 {
		goto aT
	}
	dv = dr
aU:
	nR = m.G1
	if nR == 0 {
		aO = dv
		Y = bK
		goto t
	}
	gQ = dv
	fF = bK
aV:
	nS = m.G1
	if nS != 0 {
		goto aW
	}
	gR = base.I32_wrap_i64(fF)
aX:
	aO = gR
	Y = fF
t:
	nT = m.G1
	if nT != 0 {
		goto aY
	}
	ce = base.B2i32(aO&1 == 0)
aZ:
	nU = m.G1
	if nU == 0 {
		goto a0
	}
	dx = ce
	dy = bq
	dz = u
a1:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(h == 9) != 0 {
		goto a2
	}
	g6 = aO
a3:
	g7 = dx
	V = dy
	bt = dz
	Q = g6
a4:
	oH = m.G1
	if oH != 0 {
		goto a5
	}
	dI = base.B2i32(Q == 0)
a6:
	oI = m.G1
	if oI == 0 {
		goto a7
	}
	dJ = dI
	G = Q
a8:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(h == 10) != 0 {
		goto a9
	}
	ct = dJ
ba:
	pn = m.G1
	if pn == 0 {
		goto bb
	}
	cu = ct
	bL = Y
bc:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(h == 11) != 0 {
		goto bd
	}
	a3 = cu
be:
	p7 = m.G1
	if p7 == 0 {
		goto bf
	}
	ae = a3
	W = G
	af = V
	at = bL
c:
	p9 = m.G1
	if p9 != 0 {
		goto bg
	}
	jx = base.I64_extend_i32_u(W)
bh:
	a4 = ae
	bx = W
	a5 = af
	bh = jx
g:
	qa = m.G1
	if qa == 0 {
		goto bi
	}
	hE = a4
	ea = bx
	hF = a5
	hG = bt
	jy = bh
bj:
	qc = m.G1
	if qc == 0 {
		goto bk
	}
	hH = ea
bl:
	cw = hE
	y = hH
	R = hF
	S = hG
	au = jy
k:
	qe = m.G1
	if qe == 0 {
		goto bm
	}
	cx = cw
bn:
	qf = m.G1
	if qf == 0 {
		goto bo
	}
	eb = cx
bp:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(h == 12) != 0 {
		goto bq
	}
	cA = eb
br:
	qQ = m.G1
	if qQ == 0 {
		goto bs
	}
	cB = cA
	bM = au
bt:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(h == 13) != 0 {
		goto bu
	}
	a8 = cB
bv:
	rA = m.G1
	if rA == 0 {
		goto bw
	}
	ai = a8
	aj = R
	aK = bM
e:
	rC = m.G1
	if rC == 0 {
		goto bx
	}
	ic = ai
	w = y
	aC = aj
	D = S
	aY = aK
by:
	rD = m.G1
	if rD == 0 {
		goto bz
	}
	eC = ic
bA:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(h == 14) != 0 {
		goto bB
	}
	cF = eC
bC:
	sf = m.G1
	if sf == 0 {
		goto bD
	}
	cG = cF
	bN = aY
bE:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(h == 15) != 0 {
		goto bF
	}
	bb = cG
bG:
	sZ = m.G1
	if sZ == 0 {
		goto bH
	}
	am = bb
	X = w
	an = aC
	ao = D
	av = bN
d:
	s1 = m.G1
	if s1 != 0 {
		goto bI
	}
	jD = base.I64_extend_i32_u(X)
bJ:
	v = f
	x = e
	K = am
	L = X
	c = d
	H = an
	t = g
	z = ao
	A = jD
b:
	s2 = m.G1
	if s2 == 0 {
		goto bK
	}
	cI = K
	cJ = L
bL:
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(h == 16) != 0 {
		goto bM
	}
bN:
	s5 = m.G1
	if s5 == 0 {
		goto bO
	}
	cK = cI
	cL = cJ
	ap = H
bP:
	s6 = m.G1
	if base.B2i32(s6 == 0)|base.B2i32(h == 17) != 0 {
		goto bQ
	}
bR:
	s8 = m.G1
	if s8 == 0 {
		goto bS
	}
	cM = cK
	I = cL
	aL = A
bT:
	s9 = m.G1
	if s9 == 0 {
		goto bU
	}
	e3 = cM
bV:
	ta = m.G1
	if ta == 0 {
		goto bW
	}
	cN = e3
	J = I
bX:
	te = m.G1
	if te == 0 {
		goto bY
	}
	e4 = cN
bZ:
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(h == 18) != 0 {
		goto b0
	}
	cQ = e4
b1:
	tP = m.G1
	if tP == 0 {
		goto b2
	}
	cR = cQ
	c9 = aL
b3:
	tR = m.G1
	if base.B2i32(tR == 0)|base.B2i32(h == 19) != 0 {
		goto b4
	}
	be = cR
b5:
	uz = m.G1
	if uz == 0 {
		goto b6
	}
	bH = be
	bO = c9
h:
	uB = m.G1
	if uB == 0 {
		goto b7
	}
	jN = bO
b8:
	bf = bH
	bg = J
	bi = jN
f:
	uC = m.G1
	if uC == 0 {
		goto b9
	}
	cT = bf
	cU = bg
	fJ = bi
ca:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(h == 20) != 0 {
		goto cb
	}
cc:
	uF = m.G1
	if uF == 0 {
		goto cd
	}
	jQ = fJ
ce:
	jd = cT
	je = cU
	bj = jQ
cf:
	uG = m.G1
	if uG == 0 {
		goto cg
	}
	cV = jd
	aI = je
ch:
	uH = m.G1
	if uH == 0 {
		goto ci
	}
	fx = cV
cj:
	uJ = m.G1
	if base.B2i32(uJ == 0)|base.B2i32(h == 21) != 0 {
		goto ck
	}
cl:
	bI = fx
l:
	uL = m.G1
	if uL == 0 {
		goto cm
	}
	bJ = x
cn:
	uO = m.G1
	if bJ != 0 {
		goto co
	}
	jg = 1
cp:
	if jg != 0 {
		goto cq
	}
	cW = bJ
cr:
	uT = m.G1
	if uT == 0 {
		goto cs
	}
	fz = bI
	fA = aI
	cX = t
ct:
	uU = m.G1
	if base.B2i32(uU == 0)|base.B2i32(h == 23) != 0 {
		goto cu
	}
	fE = cW
cv:
	vp = m.G1
	if vp == 0 {
		goto cw
	}
cx:
	jn = fz
	jo = c
cy:
	vs = m.G1
	if vs == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 40
	jV = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(Z)))
	jX = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	vC = *(*int64)(unsafe.Add(a, uint32(Z)+20))
	j0 = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	j1 = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	j2 = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	j3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f = jW
	e = j3
	fK = jX
	fL = jY
	fM = jZ
	fN = j0
	fO = j1
	fP = j2
	jp = vC
	goto aa
a:
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	*(*int32)(unsafe.Add(a, uint32(vu))) = r
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx + 4
	vy = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(as))) = i
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(as)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(as)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(as)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(as)+36)) = q
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB + 40
	m.StepsLeft = b
	return 0
ab:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 4
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	h = ka
	goto ac
ad:
	kc = m.G0
	T = kc - 128
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+108)) = e
	fQ = e + 20
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if kd&1 == 0 {
		goto cA
	}
	da = fQ
cB:
	jq = 2000000001
	*(*int64)(unsafe.Add(a, uint32(T)+80)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(T)+56)) = jr
	*(*int64)(unsafe.Add(a, uint32(T)+48)) = jq
	bP = T + 48
	bQ = T + 56
	d = T
	bk = T + 96
	g = da
	u = T + 88
	B = jr
	goto ae
cA:
	ke = *(*int32)(unsafe.Add(a, uint32(fQ)))
	da = ke
	goto cB
af:
	m.StepsLeft = b - 1
	Fn8216(m, bQ, bP, bk, u)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		i = f
		j = e
		k = bP
		l = bQ
		n = d
		o = bk
		p = g
		q = u
		s = B
		r = 0
		goto a
	}
	goto ag
ah:
	ki = *(*int32)(unsafe.Add(a, _consts[97]))
	bl = 0
	bR = ki
	goto ai
aj:
	m.StepsLeft = b - 1
	kk = Fn8217(m, bR, e)
	a = m.M
	b = m.StepsLeft
	fS = 1
	kl = m.G1
	if kl == fS {
		i = f
		j = e
		k = bl
		l = bR
		n = d
		o = bk
		p = g
		q = u
		s = B
		r = fS
		goto a
	}
	db = kk
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = db
	kn = *(*int32)(unsafe.Add(a, _consts[98]))
	bS = kn
	bT = d + 104
	goto am
an:
	kp = m.G1
	if kp == 2 {
		goto cC
	}
	bV = f
	dc = bS
	dd = 1
	de = bT
cD:
	ky = m.G1
	kz = m.G1
	if kz == 2 {
		goto cE
	}
	fT = 0
cF:
	if base.B2i32(ky == 0)|base.B2i32(fT == 0) != 0 {
		goto cG
	}
	fV = bV
cH:
	kI = m.G1
	if kI == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kS = m.G1
	if kS == 1 {
		i = f
		j = e
		k = bl
		l = bS
		n = d
		o = bT
		p = g
		q = u
		s = B
		r = 2
		goto a
	}
	E = fW
	goto ao
cC:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 16
	kt = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(kt)))
	ku = *(*int32)(unsafe.Add(a, uint32(bU)))
	kv = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bV = ku
	dc = kv
	dd = kw
	de = kx
	goto cD
cJ:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = fU
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = de
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 16
	fW = 0
	goto u
cE:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 4
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	fT = kF
	goto cF
cG:
	fU = 0
	m.StepsLeft = b - 1
	kG = Fn8630(m, bV, dc, dd, de, 10, fU)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		goto cJ
	}
	fV = kG
	goto cH
cI:
	fW = fV
	goto u
ap:
	bm = bT
	goto aq
ar:
	if bm != 0 {
		jn = bl
		jo = d
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = E
	bX = base.B2i32(E == 0)
	goto as
at:
	if bX != 0 {
		aZ = bX
		a0 = E
		aa = bm
		goto j
	}
	fX = E & 3
	if fX != 0 {
		aZ = fX
		a0 = E
		aa = bm
		goto j
	}
	kW = *(*int32)(unsafe.Add(a, uint32(E)))
	fY = kW & 31
	bn = fY
	N = base.B2i32(fY == 12)
	goto au
av:
	if N != 0 {
		gj = bn
		b5 = E
		goto aC
	}
	fZ = base.B2i32(bn != 9)
	if bn != 9 {
		aZ = fZ
		a0 = E
		aa = N
		goto j
	}
	bY = fZ
	goto aw
ax:
	f0 = 0
	kZ = m.G1
	if kZ == 2 {
		goto cK
	}
	aN = E
	dg = 893198
	f1 = f0
cL:
	k7 = m.G1
	if k7 == 2 {
		goto cM
	}
	dh = f0
cN:
	le = m.G1
	if le == 0 {
		goto cO
	}
	b0 = dg
	b1 = f1
cP:
	lg = m.G1
	f2 = 0
	if base.B2i32(lg == f2)|base.B2i32(dh == f2) != 0 {
		goto cQ
	}
	b2 = b0
cR:
	lj = m.G1
	if lj == 0 {
		goto cS
	}
	di = b2
cT:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(dh == 1) != 0 {
		goto cU
	}
cV:
	lq = m.G1
	if lq == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lA = m.G1
	if lA == 1 {
		i = f
		j = e
		k = bY
		l = E
		n = d
		o = N
		p = g
		q = u
		s = B
		r = 3
		goto a
	}
	b3 = f8
	goto ay
cK:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 12
	k3 = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(k3)))
	k4 = *(*int32)(unsafe.Add(a, uint32(df)))
	k5 = *(*int32)(unsafe.Add(a, uint32(df)+8))
	k6 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	aN = k4
	dg = k6
	f1 = k5
	goto cL
w:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = f7
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aN
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = f6
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = b1
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 12
	f8 = 0
	goto v
cM:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 4
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	dh = ld
	goto cN
cO:
	lf = m.G0
	bZ = lf - 16
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = dg
	b0 = bZ + 12
	b1 = bZ
	goto cP
cQ:
	f3 = 0
	m.StepsLeft = b - 1
	lh = Fn7885(m, aN, b0, f3)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == 1 {
		f6 = b0
		f7 = f3
		goto w
	}
	b2 = lh
	goto cR
cS:
	if !(0 <= b2) {
		ln = *(*int32)(unsafe.Add(a, uint32(b1)+12))
		di = ln
		goto cT
	}
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+1)))
	if lk&4064 != 0 {
		goto cX
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	f4 = ll
cY:
	lm = *(*int32)(unsafe.Add(a, uint32(f4+b2<<2)))
	m.G0 = b1 + 16
	f8 = lm
	goto v
cX:
	f4 = aN + 16
	goto cY
cU:
	m.StepsLeft = b - 1
	Fn7886(m, aN, di)
	a = m.M
	b = m.StepsLeft
	f5 = 1
	lp = m.G1
	if lp == f5 {
		f6 = di
		f7 = f5
		goto w
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	lC = m.G1
	if lC == 2 {
		goto cZ
	}
	b4 = b3
c0:
	lJ = m.G1
	lK = m.G1
	if lK == 2 {
		goto c1
	}
	f9 = 0
c2:
	if base.B2i32(lJ == 0)|base.B2i32(f9 == 0) != 0 {
		goto c3
	}
	gc = b4
c4:
	lT = m.G1
	if lT == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	l6 = m.G1
	if l6 == 1 {
		i = f
		j = e
		k = bY
		l = b3
		n = d
		o = N
		p = g
		q = u
		s = B
		r = 4
		goto a
	}
	F = ge
	goto aA
cZ:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	b4 = lI
	goto c0
c6:
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = ga
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	gd = 4
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + gd
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b4
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + gd
	ge = 0
	goto x
c1:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 4
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	f9 = lQ
	goto c2
c3:
	ga = 0
	gb = 1
	m.StepsLeft = b - 1
	lR = Fn6094(m, b4, ga, gb)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == gb {
		goto c6
	}
	gc = lR
	goto c4
c5:
	ge = gc
	goto x
aB:
	l8 = base.B2i32(F == 0)
	if F == 0 {
		cw = l8
		y = F
		R = N
		S = u
		au = B
		goto k
	}
	gf = F & 3
	if gf != 0 {
		cw = gf
		y = F
		R = N
		S = u
		au = B
		goto k
	}
	gg = *(*int32)(unsafe.Add(a, uint32(F)))
	l9 = base.B2i32(gg&31 != 15)
	if gg&31 != 15 {
		cw = l9
		y = F
		R = N
		S = u
		au = B
		goto k
	}
	gh = *(*int32)(unsafe.Add(a, uint32(F+16)))
	gi = base.B2i32(gh == 3)
	if gh == 3 {
		hE = gi
		ea = F
		hF = N
		hG = u
		jy = B
		goto bj
	}
	v = f
	x = e
	K = gi
	L = F
	c = d
	H = N
	t = g
	z = u
	A = base.I64_extend_i32_u(F)
	goto b
aD:
	dk = *(*int32)(unsafe.Add(a, uint32(b5+16)))
	b6 = dk & -2
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b6 == 18084480 {
		gz = b6
		bo = b5
		dq = dk
		goto aK
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b6+52)))
	if dl != 0 {
		b6 = dl
		goto c7
	}
	gk = dl
	gl = dk
	goto aE
aF:
	dm = 0
	mc = m.G1
	if mc == 2 {
		goto c8
	}
	b8 = a0
	dn = 3489
	do = dm
	dp = dm
c9:
	ml = m.G1
	mm = m.G1
	if mm == 2 {
		goto da
	}
	gm = dm
db:
	if base.B2i32(ml == 0)|base.B2i32(gm == 0) != 0 {
		goto dc
	}
	gp = b8
dd:
	mv = m.G1
	if mv == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mF = m.G1
	if mF == 1 {
		i = f
		j = e
		k = aZ
		l = a0
		n = d
		o = aa
		p = g
		q = u
		s = B
		r = 5
		goto a
	}
	ca = gq
	goto aG
c8:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 16
	mg = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(mg)))
	mh = *(*int32)(unsafe.Add(a, uint32(b7)))
	mi = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = mh
	dn = mi
	do = mj
	dp = mk
	goto c9
df:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = 0
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 4
	mB = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = dp
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 16
	gq = 0
	goto y
da:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	gm = ms
	goto db
dc:
	gn = 1
	m.StepsLeft = b - 1
	mt = Fn8642(m, b8, dn, do, dp, gn)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == gn {
		goto df
	}
	gp = mt
	goto dd
de:
	gq = gp
	goto y
aH:
	mH = m.G1
	if mH == 2 {
		goto dg
	}
	cb = ca
dh:
	mO = m.G1
	mP = m.G1
	if mP == 2 {
		goto di
	}
	gr = 0
dj:
	if base.B2i32(mO == 0)|base.B2i32(gr == 0) != 0 {
		goto dk
	}
	gu = cb
dl:
	mY = m.G1
	if mY == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m9 = m.G1
	if m9 == 1 {
		i = f
		j = e
		k = aZ
		l = ca
		n = d
		o = aa
		p = g
		q = u
		s = B
		r = 6
		goto a
	}
	O = gw
	goto aI
dg:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	cb = mN
	goto dh
dn:
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = gs
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	gv = 4
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + gv
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = cb
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + gv
	gw = 0
	goto z
di:
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS - 4
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	gr = mV
	goto dj
dk:
	gs = 0
	gt = 1
	m.StepsLeft = b - 1
	mW = Fn6094(m, cb, gs, gt)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == gt {
		goto dn
	}
	gu = mW
	goto dl
dm:
	gw = gu
	goto z
aJ:
	if O == 0 {
		aw = O
		goto m
	}
	if O&3 != 0 {
		aw = O
		goto m
	}
	nb = *(*int32)(unsafe.Add(a, uint32(O)))
	if nb&31 != 15 {
		aw = O
		goto m
	}
	gx = *(*int32)(unsafe.Add(a, uint32(O+16)))
	nc = base.B2i32(gx != 3)
	if gx != 3 {
		am = nc
		X = O
		an = aa
		ao = u
		av = B
		goto d
	}
	nd = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aw = nd
m:
	gy = base.B2i32(aw&1 == 0)
	if aw&1 == 0 {
		ic = gy
		w = aw
		aC = aa
		D = u
		aY = B
		goto by
	}
	v = f
	x = e
	K = gy
	L = aw
	c = d
	H = aa
	t = g
	z = u
	A = base.I64_extend_i32_s(aw)
	goto b
aL:
	gA = bo + 20
	gB = dq & 1
	if gB != 0 {
		goto do
	}
	nf = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = nf
dp:
	bp = gC
	bq = gB
	goto aM
do:
	gC = gA
	goto dp
aN:
	m.StepsLeft = b - 1
	nh = Fn8208(m, bo)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		i = f
		j = e
		k = bp
		l = bo
		n = d
		o = bq
		p = g
		q = u
		s = B
		r = 7
		goto a
	}
	gD = nh
	goto aO
aP:
	js = *(*int64)(unsafe.Add(a, uint32(bp)))
	cc = base.B2i32(js&1 == 0)
	c1 = js
	goto aQ
aR:
	if cc != 0 {
		gQ = cc
		fF = c1
		goto aV
	}
	c2 = c1 >> 1
	gE = base.B2i32(2147483647 < uint64(c2+1073741824))
	if gE != 0 {
		dr = gE
		bK = c2
		goto aS
	}
	gF = 1
	aO = base.I32_wrap_i64(c2)<<(uint(gF)%32) | gF
	Y = c2
	goto t
aT:
	gG = 0
	nm = m.G1
	if nm == 2 {
		goto dq
	}
	aX = bK
	gH = gG
	jt = 0
dr:
	ns = m.G1
	if ns == 2 {
		goto ds
	}
	gI = gG
dt:
	nz = m.G1
	if nz == 0 {
		goto du
	}
	cd = gH
	aJ = jt
dv:
	nB = m.G1
	gK = 0
	if base.B2i32(nB == gK)|base.B2i32(gI == gK) != 0 {
		goto dw
	}
	ab = cd
dx:
	nE = m.G1
	if nE == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	nQ = m.G1
	if nQ == 1 {
		i = f
		j = e
		k = bp
		l = dr
		n = d
		o = bq
		p = g
		q = u
		s = bK
		r = 8
		goto a
	}
	dv = du
	goto aU
dq:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 20
	nq = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(nq)))
	vD = *(*int64)(unsafe.Add(a, uint32(ds)))
	vE = *(*int64)(unsafe.Add(a, uint32(ds)+12))
	nr = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	aX = vD
	gH = nr
	jt = vE
	goto dr
dz:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = 0
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 4
	nM = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int64)(unsafe.Add(a, uint32(dt))) = aX
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(dt)+12)) = aJ
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 20
	du = 0
	goto n
ds:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 4
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	gI = ny
	goto dt
du:
	if !(uint64(aX+1073741824) <= 2147483647) {
		ju = aX >> 63
		nA = *(*int32)(unsafe.Add(a, _consts[61]))
		cd = nA
		aJ = ju ^ aX - ju
		goto dv
	}
	gJ = 1
	du = base.I32_wrap_i64(aX)<<(uint(gJ)%32) | gJ
	goto n
dw:
	gL = 1
	m.StepsLeft = b - 1
	nC = Fn3245(m, cd, 2, gL)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == gL {
		goto dz
	}
	ab = nC
	goto dx
dy:
	gM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gM&16384 != 0 {
		goto dA
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	*(*int64)(unsafe.Add(a, uint32(nF))) = aJ
	if 4294967296 <= uint64(aJ) {
		goto dB
	}
	gP = base.B2i32(base.I32_wrap_i64(aJ) != 0)
dC:
	*(*int32)(unsafe.Add(a, uint32(ab+12))) = gP
dD:
	if aX < 0 {
		goto dE
	}
dF:
	du = ab
	goto n
dA:
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = aJ
	if base.I32_wrap_i64(aJ) != 0 {
		goto dG
	}
	gN = 0
dH:
	if 4294967296 <= uint64(aJ) {
		goto dI
	}
	gO = gN
dJ:
	*(*int32)(unsafe.Add(a, uint32(ab))) = gM&-16744449 | gO
	goto dD
dG:
	gN = 32768
	goto dH
dI:
	gO = 65536
	goto dJ
dB:
	gP = 2
	goto dC
dE:
	nG = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = nG & -8193
	goto dF
aW:
	gR = gQ
	goto aX
aY:
	ce = bp
	goto aZ
a0:
	if ce != 0 {
		gV = ce
		gW = bq
		gX = u
		goto A
	}
	dw = aO >> 1
	gS = 1000000000
	cf = base.I32_div_s(dw, gS)
	cg = cf * gS
	gT = base.B2i32(dw != cg)
	if dw != cg {
		gV = gT
		gW = cf
		gX = cg
		goto A
	}
	gU = 1
	g7 = gT
	V = cf
	bt = cg
	Q = cf<<(uint(gU)%32) | gU
	goto a4
A:
	dx = gV
	dy = gW
	dz = gX
	goto a1
a2:
	dA = 0
	nW = m.G1
	if nW == 2 {
		goto dK
	}
	P = aO
	ax = 2000000001
	gY = dA
	gZ = dA
dL:
	n5 = m.G1
	if n5 == 2 {
		goto dM
	}
	br = dA
dN:
	oc = m.G1
	if oc == 0 {
		goto dO
	}
	ci = gY
	cj = gZ
dP:
	oe = m.G1
	if oe == 0 {
		goto dQ
	}
	dC = ci
dR:
	of = m.G1
	g3 = 0
	if base.B2i32(of == g3)|base.B2i32(br == g3) != 0 {
		goto dS
	}
	dD = ax
dT:
	oi = m.G1
	if oi == 0 {
		dH = dD
		goto B
	}
	U = dD
	ck = dC
o:
	oj = m.G1
	if oj != 0 {
		goto dU
	}
	bs = base.B2i32(U == 0)
dV:
	ok = m.G1
	if ok == 0 {
		goto dW
	}
	cl = U
dX:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(br == 1) != 0 {
		goto dY
	}
	dF = cl
dZ:
	op = m.G1
	if op == 0 {
		dH = dF
		goto B
	}
	aP = dF
p:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(br == 2) != 0 {
		goto d0
	}
	dG = P
d1:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(br == 3) != 0 {
		goto d2
	}
	g4 = aP
d3:
	dH = g4
B:
	ow = m.G1
	if ow == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	oG = m.G1
	if oG == 1 {
		i = f
		j = e
		k = dx
		l = aO
		n = d
		o = dy
		p = g
		q = dz
		s = Y
		r = 9
		goto a
	}
	g6 = g5
	goto a3
dK:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 16
	n0 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(n0)))
	n1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	n2 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	n3 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	n4 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	P = n1
	ax = n4
	gY = n2
	gZ = n3
	goto dL
i:
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = cp
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + 4
	oC = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cm
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = cj
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + 16
	g5 = 0
	goto C
dM:
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 - 4
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	br = ob
	goto dN
dO:
	od = m.G0
	dB = od - 16
	m.G0 = dB
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = ax
	ci = base.B2i32(P == 0)
	cj = dB
	goto dP
dQ:
	if ci != 0 {
		U = ax
		ck = ci
		goto o
	}
	g0 = P & 3
	if g0 != 0 {
		U = ax
		ck = g0
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(P)))
	g2 = base.B2i32(g1&31 != 14)
	if g1&31 != 14 {
		U = ax
		ck = g2
		goto o
	}
	dC = g2
	goto dR
dS:
	m.StepsLeft = b - 1
	og = Fn3498(m, P, ax)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		cm = P
		cn = ax
		co = dC
		cp = 0
		goto i
	}
	dD = og
	goto dT
dU:
	bs = ck
	goto dV
dW:
	if bs != 0 {
		aP = U
		goto p
	}
	if U&3 != 0 {
		aP = U
		goto p
	}
	ol = *(*int32)(unsafe.Add(a, uint32(U)))
	if ol&31 != 4 {
		aP = U
		goto p
	}
	cl = cj + 12
	goto dX
dY:
	dE = 1
	m.StepsLeft = b - 1
	on = Fn8705(m, P, 3729, dE, cl)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == dE {
		cm = P
		cn = cl
		co = bs
		cp = dE
		goto i
	}
	dF = on
	goto dZ
d0:
	m.StepsLeft = b - 1
	or = Fn6085(m, P, 15, 16851656, 16831903)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		cm = P
		cn = aP
		co = bs
		cp = 2
		goto i
	}
	dG = or
	goto d1
d2:
	m.StepsLeft = b - 1
	ou = Fn6872(m, dG, aP)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		cm = dG
		cn = aP
		co = bs
		cp = 3
		goto i
	}
	g4 = ou
	goto d3
d4:
	m.G0 = cj + 16
	g5 = dH
	goto C
a5:
	dI = g7
	goto a6
a7:
	if dI != 0 {
		C = Q
		goto q
	}
	if Q&3 != 0 {
		C = Q
		goto q
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if oJ&31 != 15 {
		C = Q
		goto q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	oK = base.B2i32(g8 != 3)
	if g8 != 3 {
		ae = oK
		W = Q
		af = V
		at = Y
		goto c
	}
	oL = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	C = oL
q:
	g9 = 0
	ha = base.B2i32(C&1 == g9)
	if ha == g9 {
		goto d5
	}
	oM = base.B2i32(C == 0)
	if C == 0 {
		ae = oM
		W = C
		af = V
		at = Y
		goto c
	}
	hb = C & 2
	if hb != 0 {
		ae = hb
		W = C
		af = V
		at = Y
		goto c
	}
	hc = *(*int32)(unsafe.Add(a, uint32(C)))
	hd = base.B2i32(hc&31 != 10)
	if hc&31 != 10 {
		ae = hd
		W = C
		af = V
		at = Y
		goto c
	}
	dJ = hd
	G = C
	goto a8
d5:
	a4 = ha
	bx = C
	a5 = V
	bh = base.I64_extend_i32_s(C)
	goto g
a9:
	dK = 0
	oO = m.G1
	if oO == 2 {
		goto d6
	}
	cr = G
	a1 = dK
	he = dK
d7:
	oW = m.G1
	if oW == 2 {
		goto d8
	}
	hf = dK
d9:
	o3 = m.G1
	if o3 == 0 {
		goto ea
	}
	a2 = he
eb:
	o5 = m.G1
	hh = 0
	if base.B2i32(o5 == hh)|base.B2i32(hf == hh) != 0 {
		goto ec
	}
	ay = cr
ed:
	o8 = m.G1
	if o8 == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	pm = m.G1
	if pm == 1 {
		i = f
		j = e
		k = dJ
		l = G
		n = d
		o = V
		p = g
		q = bt
		s = Y
		r = 10
		goto a
	}
	ct = ho
	goto ba
d6:
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR - 12
	oS = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(oS)))
	oT = *(*int32)(unsafe.Add(a, uint32(dL)))
	oU = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	oV = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	cr = oT
	a1 = oV
	he = oU
	goto d7
ef:
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = 0
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 4
	pi = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = cr
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = a2
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 12
	ho = 0
	goto D
d8:
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ - 4
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	hf = o2
	goto d9
ea:
	o4 = m.G0
	hg = o4 - 16
	m.G0 = hg
	a2 = hg
	goto eb
ec:
	m.StepsLeft = b - 1
	o6 = Fn6091(m, cr)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		goto ef
	}
	ay = o6
	goto ed
ee:
	if ay&1 != 0 {
		goto eg
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if hj&16384 == 0 {
		goto eh
	}
	dM = ay + 12
	hk = int32(uint32(hj)>>15) & 511
ei:
	cs = dM
	dN = hk<<2 + dM
ej:
	bu = dN
	dO = cs - dN
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bu) <= uint32(cs) {
		goto el
	}
	hl = 4
	hm = bu - hl
	pb = *(*int32)(unsafe.Add(a, uint32(hm)))
	if pb == 0 {
		bu = hm
		dO = dO + hl
		goto ek
	}
el:
	if bu == cs {
		goto em
	}
	pc = *(*int32)(unsafe.Add(a, uint32(bu-4)))
	hn = base.I32_clz(pc)
	if a1 != 0 {
		goto en
	}
eo:
	dQ = 0 - (dO + int32(uint32(hn)>>3))
E:
	m.G0 = a2 + 16
	ho = dQ
	goto D
eg:
	hi = ay >> 31
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = ay>>1 ^ hi - hi
	cs = a2 + 12
	dN = a2 + 16
	goto ej
eh:
	o9 = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	pa = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	dM = o9
	hk = pa
	goto ei
em:
	dP = 0
	if a1 == dP {
		dQ = dP
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	dQ = dP
	goto E
en:
	*(*int32)(unsafe.Add(a, uint32(a1))) = hn & 7
	goto eo
bb:
	po = base.B2i32(8 < uint32(ct))
	if 8 < uint32(ct) {
		ae = po
		W = G
		af = V
		at = Y
		goto c
	}
	cu = d + 120
	bL = 1
	goto bc
bd:
	bv = 0
	pq = m.G1
	if pq == 2 {
		goto ep
	}
	bw = G
	dS = cu
	dT = 1
	dU = 8
	dV = bv
	dW = 64
	hp = bv
	dX = bv
	dY = bv
eq:
	pE = m.G1
	if pE == 2 {
		goto er
	}
	dZ = bv
es:
	pL = m.G1
	if pL == 0 {
		goto et
	}
	az = hp
eu:
	pN = m.G1
	hq = 0
	if base.B2i32(pN == hq)|base.B2i32(dZ == hq) != 0 {
		goto ev
	}
	d1 = bw
ew:
	pQ = m.G1
	if pQ == 0 {
		goto ex
	}
	cv = d1
	d8 = dX
	d9 = dY
ey:
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(dZ == 1) != 0 {
		goto ez
	}
	hv = cv
eA:
	pW = m.G1
	if pW == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	p6 = m.G1
	if p6 == 1 {
		i = f
		j = e
		k = cu
		l = G
		n = d
		o = V
		p = g
		q = bt
		s = bL
		r = 11
		goto a
	}
	a3 = hA
	goto be
ep:
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt - 36
	pu = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(pu)))
	pv = *(*int32)(unsafe.Add(a, uint32(ac)))
	pw = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	px = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	py = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	pz = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	pA = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	pB = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	pC = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	pD = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bw = pv
	dS = pD
	dT = pw
	dU = px
	dV = py
	dW = pz
	hp = pA
	dX = pB
	dY = pC
	goto eq
G:
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = hz
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 + 4
	p2 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = hw
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = dW
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = hx
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = hy
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 + 36
	hA = 0
	goto F
er:
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH - 4
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	dZ = pK
	goto es
et:
	pM = m.G0
	d0 = pM - 16
	m.G0 = d0
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = bw
	az = d0
	goto eu
ev:
	m.StepsLeft = b - 1
	pO = Fn6091(m, bw)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		hw = bw
		hx = dX
		hy = dY
		hz = 0
		goto G
	}
	d1 = pO
	goto ew
ex:
	hr = az + 12
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = hr
	*(*int32)(unsafe.Add(a, uint32(hr))) = d1
	hs = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if aQ&hs != 0 {
		goto eC
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if d3&8192 != 0 {
		goto eD
	}
	d4 = -1
eE:
	if d3&16384 == 0 {
		goto eF
	}
	d5 = int32(uint32(d3)>>15) & 511
	d6 = d4
	d7 = aQ + 12
H:
	cv = d7
	d8 = d5
	d9 = d6
	goto ey
eC:
	ht = 1
	d2 = aQ >> 31
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aQ>>(uint(ht)%32) ^ d2 - d2
	d5 = hs
	d6 = d2 | ht
	d7 = az + 8
	goto H
eD:
	d4 = 1
	goto eE
eF:
	pR = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	pS = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	d5 = pR
	d6 = d4
	d7 = pS
	goto H
ez:
	m.StepsLeft = b - 1
	pU = Fn3265(m, d9, cv, d8, dS, dT, dU, dV, dW)
	a = m.M
	b = m.StepsLeft
	hu = 1
	pV = m.G1
	if pV == hu {
		hw = cv
		hx = d8
		hy = d9
		hz = hu
		goto G
	}
	hv = pU
	goto eA
eB:
	m.G0 = az + 16
	hA = hv
	goto F
bf:
	aR = a3 + 1
	switch aR {
	case 0:
		goto eG
	case 1:
		a4 = a3
		bx = G
		a5 = aR
		bh = bL
		goto g
	default:
	}
	p8 = base.B2i32(a3 != 1)
	if a3 != 1 {
		ae = p8
		W = G
		af = aR
		at = bL
		goto c
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	hC = base.B2i32(4611686018427387903 < uint64(c4))
	if 4611686018427387903 < uint64(c4) {
		ae = hC
		W = G
		af = aR
		at = c4
		goto c
	}
	jw = 1
	a4 = hC
	bx = G
	a5 = aR
	bh = c4<<(uint(jw)%64) | jw
	goto g
eG:
	c3 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	hB = base.B2i32(4611686018427387904 < uint64(c3))
	if 4611686018427387904 < uint64(c3) {
		ae = hB
		W = G
		af = aR
		at = c3
		goto c
	}
	jv = 1
	a4 = hB
	bx = G
	a5 = aR
	bh = jv - c3<<(uint(jv)%64)
	goto g
bg:
	jx = at
	goto bh
bi:
	hD = d + 112
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = hD
	qb = *(*int32)(unsafe.Add(a, uint32(hD)))
	v = f
	x = e
	K = a4
	L = qb
	c = d
	H = a5
	t = g
	z = bt
	A = bh
	goto b
bk:
	qd = *(*int32)(unsafe.Add(a, uint32(ea+12)))
	hH = qd
	goto bl
bm:
	hI = 0
	hJ = base.B2i32(y&1 == hI)
	if hJ != hI {
		cx = base.B2i32(y == 0)
		goto bn
	}
	v = f
	x = e
	K = hJ
	L = y
	c = d
	H = R
	t = g
	z = S
	A = base.I64_extend_i32_s(y)
	goto b
bo:
	if cx != 0 {
		ai = cx
		aj = R
		aK = au
		goto e
	}
	hK = y & 2
	if hK != 0 {
		ai = hK
		aj = R
		aK = au
		goto e
	}
	hL = *(*int32)(unsafe.Add(a, uint32(y)))
	hM = base.B2i32(hL&31 != 10)
	if hL&31 != 10 {
		ai = hM
		aj = R
		aK = au
		goto e
	}
	eb = hM
	goto bp
bq:
	ec = 0
	qh = m.G1
	if qh == 2 {
		goto eH
	}
	cy = y
	a6 = ec
	hN = ec
eI:
	qp = m.G1
	if qp == 2 {
		goto eJ
	}
	hO = ec
eK:
	qw = m.G1
	if qw == 0 {
		goto eL
	}
	a7 = hN
eM:
	qy = m.G1
	hQ = 0
	if base.B2i32(qy == hQ)|base.B2i32(hO == hQ) != 0 {
		goto eN
	}
	aA = cy
eO:
	qB = m.G1
	if qB == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	qP = m.G1
	if qP == 1 {
		i = f
		j = e
		k = eb
		l = y
		n = d
		o = R
		p = g
		q = S
		s = au
		r = 12
		goto a
	}
	cA = hX
	goto br
eH:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 12
	ql = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ql)))
	qm = *(*int32)(unsafe.Add(a, uint32(ed)))
	qn = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	cy = qm
	a6 = qo
	hN = qn
	goto eI
eQ:
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = 0
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK + 4
	qL = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = cy
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = a7
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO + 12
	hX = 0
	goto I
eJ:
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs - 4
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	hO = qv
	goto eK
eL:
	qx = m.G0
	hP = qx - 16
	m.G0 = hP
	a7 = hP
	goto eM
eN:
	m.StepsLeft = b - 1
	qz = Fn6091(m, cy)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == 1 {
		goto eQ
	}
	aA = qz
	goto eO
eP:
	if aA&1 != 0 {
		goto eR
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if hS&16384 == 0 {
		goto eS
	}
	ee = aA + 12
	hT = int32(uint32(hS)>>15) & 511
eT:
	cz = ee
	ef = hT<<2 + ee
eU:
	by = ef
	eg = cz - ef
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(by) <= uint32(cz) {
		goto eW
	}
	hU = 4
	hV = by - hU
	qE = *(*int32)(unsafe.Add(a, uint32(hV)))
	if qE == 0 {
		by = hV
		eg = eg + hU
		goto eV
	}
eW:
	if by == cz {
		goto eX
	}
	qF = *(*int32)(unsafe.Add(a, uint32(by-4)))
	hW = base.I32_clz(qF)
	if a6 != 0 {
		goto eY
	}
eZ:
	ei = 0 - (eg + int32(uint32(hW)>>3))
J:
	m.G0 = a7 + 16
	hX = ei
	goto I
eR:
	hR = aA >> 31
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = aA>>1 ^ hR - hR
	cz = a7 + 12
	ef = a7 + 16
	goto eU
eS:
	qC = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	qD = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	ee = qC
	hT = qD
	goto eT
eX:
	eh = 0
	if a6 == eh {
		ei = eh
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	ei = eh
	goto J
eY:
	*(*int32)(unsafe.Add(a, uint32(a6))) = hW & 7
	goto eZ
bs:
	qR = base.B2i32(8 < uint32(cA))
	if 8 < uint32(cA) {
		ai = qR
		aj = R
		aK = au
		goto e
	}
	cB = d + 120
	bM = 1
	goto bt
bu:
	bz = 0
	qT = m.G1
	if qT == 2 {
		goto e0
	}
	bA = y
	ek = cB
	el = 1
	em = 8
	en = bz
	eo = 64
	hY = bz
	ep = bz
	eq = bz
e1:
	q7 = m.G1
	if q7 == 2 {
		goto e2
	}
	er = bz
e3:
	re = m.G1
	if re == 0 {
		goto e4
	}
	aB = hY
e5:
	rg = m.G1
	hZ = 0
	if base.B2i32(rg == hZ)|base.B2i32(er == hZ) != 0 {
		goto e6
	}
	et = bA
e7:
	rj = m.G1
	if rj == 0 {
		goto e8
	}
	cC = et
	eA = ep
	eB = eq
e9:
	rm = m.G1
	if base.B2i32(rm == 0)|base.B2i32(er == 1) != 0 {
		goto fa
	}
	h4 = cC
fb:
	rp = m.G1
	if rp == 0 {
		goto fc
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	rz = m.G1
	if rz == 1 {
		i = f
		j = e
		k = cB
		l = y
		n = d
		o = R
		p = g
		q = S
		s = bM
		r = 13
		goto a
	}
	a8 = h9
	goto bv
e0:
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - 36
	qX = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(qX)))
	qY = *(*int32)(unsafe.Add(a, uint32(ag)))
	qZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	q0 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	q1 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	q2 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	q3 = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	q4 = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	q5 = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	q6 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bA = qY
	ek = q6
	el = qZ
	em = q0
	en = q1
	eo = q2
	hY = q3
	ep = q4
	eq = q5
	goto e1
L:
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = h8
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru + 4
	rv = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = h5
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = el
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = em
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = en
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = eo
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = h6
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = h7
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry + 36
	h9 = 0
	goto K
e2:
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra - 4
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	er = rd
	goto e3
e4:
	rf = m.G0
	es = rf - 16
	m.G0 = es
	*(*int32)(unsafe.Add(a, uint32(es)+12)) = bA
	aB = es
	goto e5
e6:
	m.StepsLeft = b - 1
	rh = Fn6091(m, bA)
	a = m.M
	b = m.StepsLeft
	ri = m.G1
	if ri == 1 {
		h5 = bA
		h6 = ep
		h7 = eq
		h8 = 0
		goto L
	}
	et = rh
	goto e7
e8:
	h0 = aB + 12
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = h0
	*(*int32)(unsafe.Add(a, uint32(h0))) = et
	h1 = 1
	aS = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if aS&h1 != 0 {
		goto fd
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ev&8192 != 0 {
		goto fe
	}
	ew = -1
ff:
	if ev&16384 == 0 {
		goto fg
	}
	ex = int32(uint32(ev)>>15) & 511
	ey = ew
	ez = aS + 12
M:
	cC = ez
	eA = ex
	eB = ey
	goto e9
fd:
	h2 = 1
	eu = aS >> 31
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aS>>(uint(h2)%32) ^ eu - eu
	ex = h1
	ey = eu | h2
	ez = aB + 8
	goto M
fe:
	ew = 1
	goto ff
fg:
	rk = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	rl = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	ex = rk
	ey = ew
	ez = rl
	goto M
fa:
	m.StepsLeft = b - 1
	rn = Fn3265(m, eB, cC, eA, ek, el, em, en, eo)
	a = m.M
	b = m.StepsLeft
	h3 = 1
	ro = m.G1
	if ro == h3 {
		h5 = cC
		h6 = eA
		h7 = eB
		h8 = h3
		goto L
	}
	h4 = rn
	goto fb
fc:
	m.G0 = aB + 16
	h9 = h4
	goto K
bw:
	aT = a8 + 1
	switch aT {
	case 0:
		goto fh
	case 1:
		v = f
		x = e
		K = a8
		L = y
		c = d
		H = aT
		t = g
		z = S
		A = bM
		goto b
	default:
	}
	rB = base.B2i32(a8 != 1)
	if a8 != 1 {
		ai = rB
		aj = aT
		aK = bM
		goto e
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	ib = base.B2i32(4611686018427387903 < uint64(c6))
	if 4611686018427387903 < uint64(c6) {
		ai = ib
		aj = aT
		aK = c6
		goto e
	}
	jA = 1
	v = f
	x = e
	K = ib
	L = y
	c = d
	H = aT
	t = g
	z = S
	A = c6<<(uint(jA)%64) | jA
	goto b
fh:
	c5 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	ia = base.B2i32(4611686018427387904 < uint64(c5))
	if 4611686018427387904 < uint64(c5) {
		ai = ia
		aj = aT
		aK = c5
		goto e
	}
	jz = 1
	v = f
	x = e
	K = ia
	L = y
	c = d
	H = aT
	t = g
	z = S
	A = jz - c5<<(uint(jz)%64)
	goto b
bx:
	v = f
	x = e
	K = ai
	L = y
	c = d
	H = aj
	t = g
	z = S
	A = base.I64_extend_i32_u(y)
	goto b
bz:
	rE = base.B2i32(w == 0)
	if w == 0 {
		am = rE
		X = w
		an = aC
		ao = D
		av = aY
		goto d
	}
	id = w & 2
	if id != 0 {
		am = id
		X = w
		an = aC
		ao = D
		av = aY
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(w)))
	ig = base.B2i32(ie&31 != 10)
	if ie&31 != 10 {
		am = ig
		X = w
		an = aC
		ao = D
		av = aY
		goto d
	}
	eC = ig
	goto bA
bB:
	eD = 0
	rG = m.G1
	if rG == 2 {
		goto fi
	}
	cD = w
	a9 = eD
	ih = eD
fj:
	rO = m.G1
	if rO == 2 {
		goto fk
	}
	ii = eD
fl:
	rV = m.G1
	if rV == 0 {
		goto fm
	}
	ba = ih
fn:
	rX = m.G1
	ik = 0
	if base.B2i32(rX == ik)|base.B2i32(ii == ik) != 0 {
		goto fo
	}
	aD = cD
fp:
	r0 = m.G1
	if r0 == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	se = m.G1
	if se == 1 {
		i = f
		j = e
		k = eC
		l = w
		n = d
		o = aC
		p = g
		q = D
		s = aY
		r = 14
		goto a
	}
	cF = ir
	goto bC
fi:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 12
	rK = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(rK)))
	rL = *(*int32)(unsafe.Add(a, uint32(eE)))
	rM = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	rN = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	cD = rL
	a9 = rN
	ih = rM
	goto fj
fr:
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = 0
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + 4
	sa = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = cD
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(eK)+8)) = ba
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd + 12
	ir = 0
	goto N
fk:
	rP = m.G2
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = rR - 4
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	ii = rU
	goto fl
fm:
	rW = m.G0
	ij = rW - 16
	m.G0 = ij
	ba = ij
	goto fn
fo:
	m.StepsLeft = b - 1
	rY = Fn6091(m, cD)
	a = m.M
	b = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		goto fr
	}
	aD = rY
	goto fp
fq:
	if aD&1 != 0 {
		goto fs
	}
	im = *(*int32)(unsafe.Add(a, uint32(aD)))
	if im&16384 == 0 {
		goto ft
	}
	eF = aD + 12
	in = int32(uint32(im)>>15) & 511
fu:
	cE = eF
	eG = in<<2 + eF
fv:
	bB = eG
	eH = cE - eG
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bB) <= uint32(cE) {
		goto fx
	}
	io = 4
	ip = bB - io
	r3 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if r3 == 0 {
		bB = ip
		eH = eH + io
		goto fw
	}
fx:
	if bB == cE {
		goto fy
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(bB-4)))
	iq = base.I32_clz(r4)
	if a9 != 0 {
		goto fz
	}
fA:
	eJ = 0 - (eH + int32(uint32(iq)>>3))
O:
	m.G0 = ba + 16
	ir = eJ
	goto N
fs:
	il = aD >> 31
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = aD>>1 ^ il - il
	cE = ba + 12
	eG = ba + 16
	goto fv
ft:
	r1 = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	r2 = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	eF = r1
	in = r2
	goto fu
fy:
	eI = 0
	if a9 == eI {
		eJ = eI
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	eJ = eI
	goto O
fz:
	*(*int32)(unsafe.Add(a, uint32(a9))) = iq & 7
	goto fA
bD:
	sg = base.B2i32(8 < uint32(cF))
	if 8 < uint32(cF) {
		am = sg
		X = w
		an = aC
		ao = D
		av = aY
		goto d
	}
	cG = d + 120
	bN = 1
	goto bE
bF:
	bC = 0
	si = m.G1
	if si == 2 {
		goto fB
	}
	bD = w
	eL = cG
	eM = 1
	eN = 8
	eO = bC
	eP = 64
	is = bC
	eQ = bC
	eR = bC
fC:
	sw = m.G1
	if sw == 2 {
		goto fD
	}
	eS = bC
fE:
	sD = m.G1
	if sD == 0 {
		goto fF
	}
	aE = is
fG:
	sF = m.G1
	it = 0
	if base.B2i32(sF == it)|base.B2i32(eS == it) != 0 {
		goto fH
	}
	eU = bD
fI:
	sI = m.G1
	if sI == 0 {
		goto fJ
	}
	cH = eU
	e1 = eQ
	e2 = eR
fK:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(eS == 1) != 0 {
		goto fL
	}
	iy = cH
fM:
	sO = m.G1
	if sO == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	sY = m.G1
	if sY == 1 {
		i = f
		j = e
		k = cG
		l = w
		n = d
		o = aC
		p = g
		q = D
		s = bN
		r = 15
		goto a
	}
	bb = iD
	goto bG
fB:
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl - 36
	sm = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(sm)))
	sn = *(*int32)(unsafe.Add(a, uint32(ak)))
	so = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	sp = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	sq = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	sr = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	ss = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	st = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	su = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	sv = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bD = sn
	eL = sv
	eM = so
	eN = sp
	eO = sq
	eP = sr
	is = ss
	eQ = st
	eR = su
	goto fC
Q:
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = iC
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT + 4
	sU = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(al))) = iz
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = eN
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = eO
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = eP
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = iA
	*(*int32)(unsafe.Add(a, uint32(al)+32)) = iB
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX + 36
	iD = 0
	goto P
fD:
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz - 4
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	eS = sC
	goto fE
fF:
	sE = m.G0
	eT = sE - 16
	m.G0 = eT
	*(*int32)(unsafe.Add(a, uint32(eT)+12)) = bD
	aE = eT
	goto fG
fH:
	m.StepsLeft = b - 1
	sG = Fn6091(m, bD)
	a = m.M
	b = m.StepsLeft
	sH = m.G1
	if sH == 1 {
		iz = bD
		iA = eQ
		iB = eR
		iC = 0
		goto Q
	}
	eU = sG
	goto fI
fJ:
	iu = aE + 12
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = iu
	*(*int32)(unsafe.Add(a, uint32(iu))) = eU
	iv = 1
	aU = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aU&iv != 0 {
		goto fO
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eW&8192 != 0 {
		goto fP
	}
	eX = -1
fQ:
	if eW&16384 == 0 {
		goto fR
	}
	eY = int32(uint32(eW)>>15) & 511
	eZ = eX
	e0 = aU + 12
R:
	cH = e0
	e1 = eY
	e2 = eZ
	goto fK
fO:
	iw = 1
	eV = aU >> 31
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aU>>(uint(iw)%32) ^ eV - eV
	eY = iv
	eZ = eV | iw
	e0 = aE + 8
	goto R
fP:
	eX = 1
	goto fQ
fR:
	sJ = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	sK = *(*int32)(unsafe.Add(a, uint32(aU+16)))
	eY = sJ
	eZ = eX
	e0 = sK
	goto R
fL:
	m.StepsLeft = b - 1
	sM = Fn3265(m, e2, cH, e1, eL, eM, eN, eO, eP)
	a = m.M
	b = m.StepsLeft
	ix = 1
	sN = m.G1
	if sN == ix {
		iz = cH
		iA = e1
		iB = e2
		iC = ix
		goto Q
	}
	iy = sM
	goto fM
fN:
	m.G0 = aE + 16
	iD = iy
	goto P
bH:
	aV = bb + 1
	switch aV {
	case 0:
		goto fS
	case 1:
		v = f
		x = e
		K = bb
		L = w
		c = d
		H = aV
		t = g
		z = D
		A = bN
		goto b
	default:
	}
	s0 = base.B2i32(bb != 1)
	if bb != 1 {
		am = s0
		X = w
		an = aV
		ao = D
		av = bN
		goto d
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	iF = base.B2i32(4611686018427387903 < uint64(c8))
	if 4611686018427387903 < uint64(c8) {
		am = iF
		X = w
		an = aV
		ao = D
		av = c8
		goto d
	}
	jC = 1
	v = f
	x = e
	K = iF
	L = w
	c = d
	H = aV
	t = g
	z = D
	A = c8<<(uint(jC)%64) | jC
	goto b
fS:
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+120))
	iE = base.B2i32(4611686018427387904 < uint64(c7))
	if 4611686018427387904 < uint64(c7) {
		am = iE
		X = w
		an = aV
		ao = D
		av = c7
		goto d
	}
	jB = 1
	v = f
	x = e
	K = iE
	L = w
	c = d
	H = aV
	t = g
	z = D
	A = jB - c7<<(uint(jB)%64)
	goto b
bI:
	jD = av
	goto bJ
bK:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = A
	vF = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = vF
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
	cI = c + 32
	cJ = c + 40
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn8218(m, v, t, cJ, cI, x)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		i = v
		j = x
		k = cI
		l = cJ
		n = c
		o = H
		p = t
		q = z
		s = A
		r = 16
		goto a
	}
	goto bN
bO:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	jE = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = jE
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = jE
	cK = c + 24
	cL = c + 72
	ap = c + 16
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn8204(m, cL, cK, ap)
	a = m.M
	b = m.StepsLeft
	s7 = m.G1
	if s7 == 1 {
		i = v
		j = x
		k = cK
		l = cL
		n = c
		o = ap
		p = t
		q = z
		s = A
		r = 17
		goto a
	}
	goto bR
bS:
	jF = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = jF
	iG = *(*int32)(unsafe.Add(a, uint32(t+12)))
	cM = base.B2i32(iG == 1)
	I = iG
	aL = jF
	goto bT
bU:
	if cM != 0 {
		jd = cM
		je = I
		bj = aL
		goto cf
	}
	e3 = base.B2i32(I == 0)
	goto bV
bW:
	if e3 != 0 {
		aF = I
		goto r
	}
	if I&3 != 0 {
		aF = I
		goto r
	}
	tb = *(*int32)(unsafe.Add(a, uint32(I)))
	if tb&31 != 15 {
		aF = I
		goto r
	}
	tc = *(*int32)(unsafe.Add(a, uint32(I+16)))
	iH = base.B2i32(tc == 3)
	if iH == 0 {
		goto fT
	}
	td = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aF = td
r:
	iI = 0
	iJ = base.B2i32(aF&1 == iI)
	if iJ == iI {
		goto fU
	}
	cN = base.B2i32(aF == 0)
	J = aF
	goto bX
fT:
	jG = base.I64_extend_i32_u(I)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jG
	bf = iH
	bg = I
	bi = jG
	goto f
fU:
	jH = base.I64_extend_i32_s(aF)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jH
	bf = iJ
	bg = aF
	bi = jH
	goto f
bY:
	if cN != 0 {
		bH = cN
		bO = aL
		goto h
	}
	iK = J & 2
	if iK != 0 {
		bH = iK
		bO = aL
		goto h
	}
	iL = *(*int32)(unsafe.Add(a, uint32(J)))
	iM = base.B2i32(iL&31 != 10)
	if iL&31 != 10 {
		bH = iM
		bO = aL
		goto h
	}
	e4 = iM
	goto bZ
b0:
	e5 = 0
	tg = m.G1
	if tg == 2 {
		goto fV
	}
	cO = J
	bc = e5
	iN = e5
fW:
	to = m.G1
	if to == 2 {
		goto fX
	}
	iO = e5
fY:
	tv = m.G1
	if tv == 0 {
		goto fZ
	}
	bd = iN
f0:
	tx = m.G1
	iQ = 0
	if base.B2i32(tx == iQ)|base.B2i32(iO == iQ) != 0 {
		goto f1
	}
	aG = cO
f2:
	tA = m.G1
	if tA == 0 {
		goto f3
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	tO = m.G1
	if tO == 1 {
		i = v
		j = x
		k = e4
		l = J
		n = c
		o = ap
		p = t
		q = z
		s = aL
		r = 18
		goto a
	}
	cQ = iX
	goto b1
fV:
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj - 12
	tk = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(tk)))
	tl = *(*int32)(unsafe.Add(a, uint32(e6)))
	tm = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	tn = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	cO = tl
	bc = tn
	iN = tm
	goto fW
f4:
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = 0
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ + 4
	tK = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = cO
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(fc)+8)) = bd
	tL = m.G2
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = tN + 12
	iX = 0
	goto S
fX:
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr - 4
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	iO = tu
	goto fY
fZ:
	tw = m.G0
	iP = tw - 16
	m.G0 = iP
	bd = iP
	goto f0
f1:
	m.StepsLeft = b - 1
	ty = Fn6091(m, cO)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == 1 {
		goto f4
	}
	aG = ty
	goto f2
f3:
	if aG&1 != 0 {
		goto f5
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if iS&16384 == 0 {
		goto f6
	}
	e7 = aG + 12
	iT = int32(uint32(iS)>>15) & 511
f7:
	cP = e7
	e8 = iT<<2 + e7
f8:
	bE = e8
	e9 = cP - e8
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bE) <= uint32(cP) {
		goto ga
	}
	iU = 4
	iV = bE - iU
	tD = *(*int32)(unsafe.Add(a, uint32(iV)))
	if tD == 0 {
		bE = iV
		e9 = e9 + iU
		goto f9
	}
ga:
	if bE == cP {
		goto gb
	}
	tE = *(*int32)(unsafe.Add(a, uint32(bE-4)))
	iW = base.I32_clz(tE)
	if bc != 0 {
		goto gc
	}
gd:
	fb = 0 - (e9 + int32(uint32(iW)>>3))
T:
	m.G0 = bd + 16
	iX = fb
	goto S
f5:
	iR = aG >> 31
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = aG>>1 ^ iR - iR
	cP = bd + 12
	e8 = bd + 16
	goto f8
f6:
	tB = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	tC = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	e7 = tB
	iT = tC
	goto f7
gb:
	fa = 0
	if bc == fa {
		fb = fa
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	fb = fa
	goto T
gc:
	*(*int32)(unsafe.Add(a, uint32(bc))) = iW & 7
	goto gd
b2:
	tQ = base.B2i32(8 < uint32(cQ))
	if 8 < uint32(cQ) {
		bH = tQ
		bO = aL
		goto h
	}
	cR = c + 120
	c9 = 1
	goto b3
b4:
	bF = 0
	tS = m.G1
	if tS == 2 {
		goto ge
	}
	bG = J
	fd = cR
	fe = 1
	ff = 8
	fg = bF
	fh = 64
	iY = bF
	fi = bF
	fj = bF
gf:
	t6 = m.G1
	if t6 == 2 {
		goto gg
	}
	fk = bF
gh:
	ud = m.G1
	if ud == 0 {
		goto gi
	}
	aH = iY
gj:
	uf = m.G1
	iZ = 0
	if base.B2i32(uf == iZ)|base.B2i32(fk == iZ) != 0 {
		goto gk
	}
	fm = bG
gl:
	ui = m.G1
	if ui == 0 {
		goto gm
	}
	cS = fm
	ft = fi
	fu = fj
gn:
	ul = m.G1
	if base.B2i32(ul == 0)|base.B2i32(fk == 1) != 0 {
		goto gp
	}
	i4 = cS
gq:
	uo = m.G1
	if uo == 0 {
		goto gr
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	uy = m.G1
	if uy == 1 {
		i = v
		j = x
		k = cR
		l = J
		n = c
		o = ap
		p = t
		q = z
		s = c9
		r = 19
		goto a
	}
	be = i9
	goto b5
ge:
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV - 36
	tW = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(tW)))
	tX = *(*int32)(unsafe.Add(a, uint32(aq)))
	tY = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	tZ = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	t0 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	t1 = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	t2 = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	t3 = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	t4 = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	t5 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bG = tX
	fd = t5
	fe = tY
	ff = tZ
	fg = t0
	fh = t1
	iY = t2
	fi = t3
	fj = t4
	goto gf
V:
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = i8
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut + 4
	uu = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = i5
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fd
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = fe
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ff
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = fg
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = fh
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = i6
	*(*int32)(unsafe.Add(a, uint32(ar)+32)) = i7
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux + 36
	i9 = 0
	goto U
gg:
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 - 4
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	fk = uc
	goto gh
gi:
	ue = m.G0
	fl = ue - 16
	m.G0 = fl
	*(*int32)(unsafe.Add(a, uint32(fl)+12)) = bG
	aH = fl
	goto gj
gk:
	m.StepsLeft = b - 1
	ug = Fn6091(m, bG)
	a = m.M
	b = m.StepsLeft
	uh = m.G1
	if uh == 1 {
		i5 = bG
		i6 = fi
		i7 = fj
		i8 = 0
		goto V
	}
	fm = ug
	goto gl
gm:
	i0 = aH + 12
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = i0
	*(*int32)(unsafe.Add(a, uint32(i0))) = fm
	i1 = 1
	aW = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if aW&i1 != 0 {
		goto gs
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if fo&8192 != 0 {
		goto gt
	}
	fp = -1
gu:
	if fo&16384 == 0 {
		goto gv
	}
	fq = int32(uint32(fo)>>15) & 511
	fr = fp
	fs = aW + 12
W:
	cS = fs
	ft = fq
	fu = fr
	goto gn
gs:
	i2 = 1
	fn = aW >> 31
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aW>>(uint(i2)%32) ^ fn - fn
	fq = i1
	fr = fn | i2
	fs = aH + 8
	goto W
gt:
	fp = 1
	goto gu
gv:
	uj = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	uk = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	fq = uj
	fr = fp
	fs = uk
	goto W
gp:
	m.StepsLeft = b - 1
	um = Fn3265(m, fu, cS, ft, fd, fe, ff, fg, fh)
	a = m.M
	b = m.StepsLeft
	i3 = 1
	un = m.G1
	if un == i3 {
		i5 = cS
		i6 = ft
		i7 = fu
		i8 = i3
		goto V
	}
	i4 = um
	goto gq
gr:
	m.G0 = aH + 16
	i9 = i4
	goto U
b6:
	switch be + 1 {
	case 0:
		goto gw
	case 1:
		jc = be
		fI = c9
		goto X
	default:
	}
	uA = base.B2i32(be != 1)
	if be != 1 {
		fv = uA
		goto s
	}
	fH = *(*int64)(unsafe.Add(a, uint32(c)+120))
	jb = base.B2i32(4611686018427387903 < uint64(fH))
	if 4611686018427387903 < uint64(fH) {
		fv = jb
		goto s
	}
	jK = 1
	jL = fH<<(uint(jK)%64) | jK
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jL
	bf = jb
	bg = J
	bi = jL
	goto f
X:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fI
	bf = jc
	bg = J
	bi = fI
	goto f
s:
	jc = fv
	fI = base.I64_extend_i32_u(J)
	goto X
gw:
	fG = *(*int64)(unsafe.Add(a, uint32(c)+120))
	ja = base.B2i32(4611686018427387904 < uint64(fG))
	if 4611686018427387904 < uint64(fG) {
		fv = ja
		goto s
	}
	jI = 1
	jJ = jI - fG<<(uint(jI)%64)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jJ
	bf = ja
	bg = J
	bi = jJ
	goto f
b7:
	jM = base.I64_extend_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jM
	jN = jM
	goto b8
b9:
	vG = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = vG
	jO = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = jO
	cT = c + 8
	cU = c + 120
	fJ = jO
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn8205(m, cU, cT, c)
	a = m.M
	b = m.StepsLeft
	uE = m.G1
	if uE == 1 {
		i = v
		j = x
		k = cT
		l = cU
		n = c
		o = ap
		p = t
		q = z
		s = fJ
		r = 20
		goto a
	}
	goto cc
cd:
	jP = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = jP
	jQ = jP
	goto ce
cg:
	*(*int64)(unsafe.Add(a, uint32(t))) = bj
	jf = base.I32_wrap_i64(bj)
	cV = jf & 1
	aI = jf
	goto ch
ci:
	if cV != 0 {
		bI = cV
		goto l
	}
	uI = base.B2i32(aI == 0)
	if aI == 0 {
		bI = uI
		goto l
	}
	fw = aI & 2
	if fw != 0 {
		bI = fw
		goto l
	}
	fx = fw
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn4460(m, x, aI)
	a = m.M
	b = m.StepsLeft
	uK = m.G1
	if uK == 1 {
		i = v
		j = x
		k = fx
		l = aI
		n = c
		o = ap
		p = t
		q = z
		s = bj
		r = 21
		goto a
	}
	goto cl
cm:
	uM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = uM
	uN = *(*int32)(unsafe.Add(a, _consts[99]))
	bJ = uN
	goto cn
co:
	jg = uO
	goto cp
cq:
	uP = m.G1
	if base.B2i32(uP == 0)|base.B2i32(h == 22) != 0 {
		goto gx
	}
	fy = bJ
gy:
	uS = m.G1
	if uS == 0 {
		goto gz
	}
gA:
	cW = fy
	goto cr
gx:
	m.StepsLeft = b - 1
	uQ = Fn7932(m, 16937195, 4)
	a = m.M
	b = m.StepsLeft
	uR = m.G1
	if uR == 1 {
		i = v
		j = bJ
		k = bI
		l = aI
		n = c
		o = ap
		p = t
		q = z
		s = bj
		r = 22
		goto a
	}
	fy = uQ
	goto gy
gz:
	*(*int32)(unsafe.Add(a, _consts[99])) = fy
	goto gA
cs:
	fz = 1
	fA = c + 120
	cX = t + 28
	goto ct
cu:
	uV = m.G1
	if uV == 2 {
		goto gB
	}
	cZ = v
	fB = cW
	fC = 1
	fD = fA
gC:
	u4 = m.G1
	u5 = m.G1
	if u5 == 2 {
		goto gD
	}
	jh = 0
gE:
	if base.B2i32(u4 == 0)|base.B2i32(jh == 0) != 0 {
		goto gF
	}
	jj = cZ
gG:
	ve = m.G1
	if ve == 0 {
		goto gH
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	vo = m.G1
	if vo == 1 {
		i = v
		j = cW
		k = fz
		l = fA
		n = c
		o = ap
		p = cX
		q = z
		s = bj
		r = 23
		goto a
	}
	fE = jk
	goto cv
gB:
	uW = m.G2
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = uY - 16
	uZ = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(uZ)))
	u0 = *(*int32)(unsafe.Add(a, uint32(cY)))
	u1 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	u2 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	u3 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	cZ = u0
	fB = u1
	fC = u2
	fD = u3
	goto gC
gI:
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = ji
	vh = m.G2
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = vj + 4
	vk = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = fB
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = fC
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = fD
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn + 16
	jk = 0
	goto Y
gD:
	u6 = m.G2
	u7 = m.G2
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(u6))) = u8 - 4
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	jh = vb
	goto gE
gF:
	ji = 0
	m.StepsLeft = b - 1
	vc = Fn8630(m, cZ, fB, fC, fD, 10, ji)
	a = m.M
	b = m.StepsLeft
	vd = m.G1
	if vd == 1 {
		goto gI
	}
	jj = vc
	goto gG
gH:
	jk = jj
	goto Y
cw:
	vq = int32(*(*uint16)(unsafe.Add(a, uint32(cX))))
	if fE&-3 != 0 {
		goto gJ
	}
	jl = 0
gK:
	if fE != 10 {
		goto gL
	}
	jm = 0
gM:
	vr = vq&63999 | jm
	*(*uint16)(unsafe.Add(a, uint32(cX))) = uint16(vr)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 108
	goto cx
gJ:
	jl = 512
	goto gK
gL:
	jm = jl
	goto gM
cz:
	m.G0 = jo + 128
	m.StepsLeft = b
	return jn
}
func Fn8623(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, eB, eC, eD, eE, eF, G, eG, eH, eI, eJ, eK, eL, eM, eN, g int32
	var f, t, cC, cD, cE, cF, cG, eO, eP, eQ, eR, eS, eT, eU, h, eV int32
	var eW, cH, cI, cJ, cK, cL, aB, eX, eY, cM, bo, aC, S, v, bp, A int32
	var eZ, bq, cN, ae, aD, e0, e1, cO, e2, e3, e4, br, aE, e5, e6, e7 int32
	var aF, e8, d, w, cP, e9, fa, fb, cQ, cR, cS, cT, cU, fc, cV, fd int32
	var fe, c, ff, aG, af, ag, ah, fg, fh, cW, fi, cX, fj, fk, aH, fl int32
	var fm, fn, cY, x, s, e, r, fo, bs, fp, fq, B, fr, bt, fs, ai int32
	var aI, T, ft, bu, bv, fu, fv, bw, fw, cZ, bx, fx, fy, aJ, fz, c0 int32
	var fA, fB, c1, by, bz, bA, aK, fC, bB, fD, bC, aj, H, fE, c2, fF int32
	var fG, fH, fI, fJ, bD, fK, fL, fM, bE, bF, bG, fN, fO, fP, fQ, fR int32
	var fS, fT, c3, fU, aL, fV, c4, fW, fX, c5, fY, fZ, f0, f1, f2, f3 int32
	var f4, bH, f5, f6, f7, c6, f8, y, f9, U, ga, gb, gc, gd, ge, gf int32
	var gg, bI, gh, aM, c7, bJ, aN, gi, bK, gj, gk, c8, C, ak, al, am int32
	var gl, gm, gn, c9, bL, gp, gq, gr, bM, aO, bN, bO, bP, gs, da, gt int32
	var gu, aP, aQ, aR, gv, gw, gx, gy, gz, gA, aS, gB, gC, gD, gE, K int32
	var db, V, bQ, gF, gG, gH, gI, gJ, gK, gL, bR, gM, gN, bS, dc, gO int32
	var gP, L, an, dd, gQ, aT, gR, de, gS, gT, bT, gU, df, bU, bV, gV int32
	var gW, bW, dg, gX, gY, dh, gZ, g0, di, dj, dk, g1, g2, g3, g4, g5 int32
	var g6, aU, g7, g8, g9, ha, hb, E, F, bX, dl, dm, I, hc, aV, dn int32
	var do, hd, he, bY, aW, hf, dp, hg, dq, ao, bZ, b0, hh, aX, hi, hj int32
	var hk, hl, hm, b1, hn, ho, hp, ap, dr, ds, hq, hr, hs, ht, hu, hv int32
	var hw, b2, hx, hy, hz, aY, b3, hA, aZ, hB, hC, hD, W, X, aq, dt int32
	var hE, hF, hG, du, ar, dv, hH, a0, hI, dw, hJ, hK, b4, hL, dx, b5 int32
	var hM, hN, dy, hO, dz, as, hP, hQ, dA, b6, hR, hS, dB, a1, hT, dC int32
	var dD, dE, hU, hV, hW, hX, hY, hZ, b7, h0, h1, h2, dF, h3, N, h4 int32
	var dG, h5, h6, Y, dH, h7, dI, h8, dJ, at, a2, h9, dK, dL, ia, b8 int32
	var ib, ic, id, ie, ig, b9, ih, ii, ij, au, dM, dN, ik, il, im, in int32
	var io, ip, iq, dO, ir, dP, is, a3, a4, it, dQ, ca, iu, iv, O, iw int32
	var cb, dR, ix, dS, dT, iy, iz, iA, iB, iC, iD, cc, iE, iF, iG, dU int32
	var iH, dV, a5, P, iI, iJ, iK, iL, z, iM, Z, iN, iO, iP, iQ, iR int32
	var aa, iS, iT, iU, iV, iW, iX, u, dW, dX, a6, cd, a7, iY, iZ, i0 int32
	var i1, i2, i3, i4, ce, i5, cf, i6, dY, dZ, a8, cg, i7, ch, ci, cj int32
	var d0, i8, av, a9, ba, bb, bc, i9, d1, ja, jb, ck, jc, cl, cm, cn int32
	var co, cp, jd, je, d2, jf, d3, bd, jg, d4, d5, d6, d7, d8, d9, jh int32
	var ji, jj, jk, jl, jm, ab, jn, jo, jp, ea, jq, cq, jr, js, jt, ju int32
	var jv, jw, jx, jy, be, jz, jA, jB, jC, jD, jE, jF, jG, eb, jH, jI int32
	var jJ, jK, jL, jM, jN, ec, jO, jP, jQ, jR, jS, ed, jT, cr, jU, ee int32
	var cs, jV, jW, jX, bf, aw, ac, ef, ct, cu, jY, bg, jZ, eg, j0, j1 int32
	var j2, eh, ei, ax, ej, ek, el, em, j3, en, j4, j5, eo, ep, cv, cw int32
	var eq, er, es, j6, ad, ay, Q, et, bh, bi, j7, bj, j8, eu, j9, ka int32
	var kb, ev, ew, kc, bk, ex, bl, cx, cy, kd, ke, kf, az, aA, R, bm int32
	var cz, cA, kg, kh, ey, ez, ki, kj, kk, eA, kl, bn, cB, km, kn, ko int32
	var i, j, k, l, n, o, p, q, kp, kq, kr, ks, kt, ku, J, kv int32
	var kw, kx int32
	var ky, kz int64
	D = 0
	eB = m.G1
	if eB == 2 {
		goto y
	}
	g = l0
	f = l1
	t = l2
	cC = D
	cD = D
	cE = D
	cF = D
	cG = D
z:
	eO = m.G1
	if eO == 2 {
		goto A
	}
	h = D
B:
	eV = m.G1
	if eV == 0 {
		goto C
	}
	aC = cC
	S = cD
	v = cE
	bp = cF
	A = cG
D:
	eZ = m.G1
	if eZ == 0 {
		goto E
	}
	ae = aC
	aD = bp
F:
	e0 = m.G1
	if e0 == 0 {
		goto G
	}
H:
	e1 = m.G1
	cO = 0
	if base.B2i32(e1 == cO)|base.B2i32(h == cO) != 0 {
		goto I
	}
J:
	e3 = m.G1
	if e3 == 0 {
		goto K
	}
L:
	e4 = m.G1
	if e4 == 0 {
		goto M
	}
N:
	br = ae
	aE = aD
h:
	e5 = m.G1
	if e5 == 0 {
		goto O
	}
	aF = br
P:
	e8 = m.G1
	if e8 == 0 {
		goto Q
	}
	aG = aF
	af = S
	ag = v
	ah = aE
R:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(h == 1) != 0 {
		goto S
	}
	cX = aG
T:
	fj = m.G1
	if fj == 0 {
		goto U
	}
	aH = cX
V:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(h == 2) != 0 {
		goto W
	}
	cY = aH
X:
	x = cY
	s = af
	e = ag
	r = ah
d:
	fo = m.G1
	if fo != 0 {
		goto Y
	}
	bs = base.B2i32(t == 0)
Z:
	fp = m.G1
	if fp == 0 {
		goto aa
	}
	B = bs
ab:
	fr = m.G1
	if fr == 0 {
		goto ac
	}
	ai = t
	aI = B
	T = s
ad:
	ft = m.G1
	if ft == 0 {
		goto ae
	}
	bv = aI
af:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(h == 3) != 0 {
		goto ag
	}
ah:
	bw = bv
i:
	fw = m.G1
	if fw == 0 {
		goto ai
	}
	bz = bw
	bA = T
	aK = r
aj:
	fC = m.G1
	if fC == 0 {
		goto ak
	}
	bC = ai
	aj = bz
	H = bA
al:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(h == 4) != 0 {
		goto am
	}
	y = bC
an:
	f9 = m.G1
	if f9 != 0 {
		goto ao
	}
	U = base.B2i32(H == 0)
ap:
	ga = m.G1
	if ga == 0 {
		goto aq
	}
ar:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(h == 5) != 0 {
		goto as
	}
at:
	gd = m.G1
	if gd == 0 {
		goto e
	}
au:
	ge = m.G1
	if ge == 0 {
		goto av
	}
e:
	gf = m.G1
	if gf == 0 {
		goto aw
	}
	bJ = aj
	aN = H
ax:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(h == 6) != 0 {
		goto ay
	}
	c8 = y
az:
	C = c8
	ak = bJ
	al = aN
	am = U
j:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(h == 7) != 0 {
		goto aA
	}
aB:
	gn = m.G1
	if gn == 0 {
		goto aC
	}
	bL = f
aD:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(h == 8) != 0 {
		goto aE
	}
aF:
	gr = m.G1
	if gr == 0 {
		goto b
	}
	bM = bL
	aO = C
	bN = ak
	bO = al
	bP = am
aG:
	gs = m.G1
	if gs == 0 {
		goto aH
	}
	aP = g
	aQ = bM
	aR = aO
aI:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(h == 9) != 0 {
		goto aJ
	}
aK:
	hb = m.G1
	if hb == 0 {
		goto b
	}
	E = aP
	F = aQ
	bX = aR
	dl = bN
	dm = bO
	I = bP
aL:
	hc = m.G1
	if hc == 0 {
		goto aM
	}
	ao = bX
	bZ = dl
	b0 = dm
aN:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(h == 10) != 0 {
		goto aO
	}
	N = b0
aP:
	h4 = m.G1
	if h4 == 0 {
		goto aQ
	}
	at = ao
	a2 = bZ
aR:
	h9 = m.G1
	if h9|a2 == 0 {
		goto aS
	}
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(h == 11) != 0 {
		goto aT
	}
	dV = N
aU:
	a5 = a2
	P = dV
aV:
	iI = m.G1
	if iI == 0 {
		goto aW
	}
aX:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(h == 12) != 0 {
		goto aY
	}
	z = at
aZ:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(h == 13) != 0 {
		goto a0
	}
	cq = a5
a1:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(h == 14) != 0 {
		goto a2
	}
	cr = cq
a3:
	jU = m.G1
	if jU == 0 {
		goto a4
	}
	cs = F
a5:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(h == 15) != 0 {
		goto a6
	}
a7:
	jX = m.G1
	if jX == 0 {
		goto b
	}
	bf = E
	aw = cs
	ac = z
	ef = cr
	ct = P
	cu = I
a8:
	jY = m.G1
	if jY == 0 {
		goto a9
	}
	bg = ef
ba:
	jZ = m.G1
	if bg != 0 {
		goto bb
	}
	eg = 1
bc:
	if eg != 0 {
		goto bd
	}
be:
	j2 = m.G1
	if j2 == 0 {
		goto bf
	}
	ei = bf
	ax = aw
	ej = ac
	ek = bg
	el = ct
	em = cu
bg:
	j3 = m.G1
	if j3 == 0 {
		goto bh
	}
	ep = ei
	cv = ax
	cw = ej
	eq = ek
	er = el
	es = em
bi:
	j6 = m.G1
	if j6 == 0 {
		goto bj
	}
	ad = ep
	ay = cv
	Q = cw
	et = eq
	bh = er
	bi = es
bk:
	j7 = m.G1
	if j7 == 0 {
		goto bl
	}
	bj = et
bm:
	j8 = m.G1
	if bj != 0 {
		goto bn
	}
	eu = 1
bo:
	if eu != 0 {
		goto bp
	}
bq:
	kb = m.G1
	if kb == 0 {
		goto br
	}
	bl = ay
	cx = Q
	cy = bj
bs:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(h == 18) != 0 {
		goto bt
	}
bu:
	kf = m.G1
	if kf == 0 {
		goto b
	}
	az = ad
	aA = bl
	R = cx
	bm = cy
	cz = bh
	cA = bi
bv:
	kg = m.G1
	kh = m.G1
	if kh != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = R
	ey = R & 3
bx:
	if ey != 0 {
		goto by
	}
	ez = 1
bz:
	if ez != 0 {
		goto bA
	}
bB:
	kk = m.G1
	if kk == 0 {
		goto bC
	}
	cB = aA
bD:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(h == 20) != 0 {
		goto bE
	}
b:
	ko = m.G1
	if ko == 0 {
		goto bF
	}
bG:
	m.StepsLeft = b
	return
y:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 32
	eF = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(G)))
	eH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(G)+20))
	eL = *(*int32)(unsafe.Add(a, uint32(G)+24))
	eM = *(*int32)(unsafe.Add(a, uint32(G)+28))
	eN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	g = eG
	f = eN
	t = eH
	cC = eI
	cD = eJ
	cE = eK
	cF = eL
	cG = eM
	goto z
c:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = q
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 4
	ku = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = A
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 32
	m.StepsLeft = b
	return
A:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	h = eU
	goto B
C:
	eW = m.G0
	cH = eW - 16
	m.G0 = cH
	cI = g + 8
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	cL = f + 4
	aB = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aB + 1
	if cK&2097152 != 0 {
		bo = aB
		goto k
	}
	eX = base.B2i32(aB == 0)
	if aB == 0 {
		bo = eX
		goto k
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cM = eY | 64
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cM)
	bo = cM
k:
	*(*int32)(unsafe.Add(a, uint32(cI))) = f
	aC = base.B2i32(cJ == 0)
	S = cJ
	v = cK
	bp = bo
	A = cH
	goto D
E:
	if aC != 0 {
		br = aC
		aE = bp
		goto h
	}
	bq = S + 4
	cN = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = cN - 1
	ae = cN
	aD = bq
	goto F
G:
	switch ae {
	case 0:
	case 1:
		goto L
	default:
		br = ae
		aE = aD
		goto h
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn4010(m, 16908592, 1026, 16872721, 16951327)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		i = g
		j = f
		k = t
		l = ae
		n = S
		o = v
		p = aD
		q = 0
		goto c
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn4608(m, S)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	e6 = *(*int32)(unsafe.Add(a, _consts[27]))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6+200))))
	aF = e7 & 1
	goto P
Q:
	if aF != 0 {
		x = aF
		s = S
		e = v
		r = aE
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(g+12)))
	w = *(*int32)(unsafe.Add(a, uint32(g+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(w+32)))
	e9 = base.B2i32(d != cP)
	if d != cP {
		x = w
		s = d
		e = v
		r = e9
		goto d
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if fa&16 == 0 {
		goto bH
	}
bI:
	if d <= 2800 {
		goto bJ
	}
	if d <= 3152 {
		goto bK
	}
	if d <= 3808 {
		goto bL
	}
	if d == 3809 {
		goto bM
	}
	fd = base.B2i32(d != 4065)
	if d != 4065 {
		x = w
		s = d
		e = v
		r = fd
		goto d
	}
	c = 32
a:
	ff = *(*int32)(unsafe.Add(a, _consts[100]))
	aG = w
	af = d
	ag = c
	ah = ff
	goto R
bH:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	cQ = (fb&15 - 1) & -9
	if cQ != 0 {
		x = w
		s = d
		e = v
		r = cQ
		goto d
	}
	goto bI
bM:
	c = 33
	goto a
bN:
	c = 31
	goto a
bO:
	c = 15
	goto a
bP:
	c = 30
	goto a
bQ:
	c = 29
	goto a
bR:
	c = 35
	goto a
bS:
	c = 28
	goto a
bT:
	c = 27
	goto a
bU:
	c = 26
	goto a
bV:
	c = 25
	goto a
bW:
	c = 24
	goto a
bX:
	c = 23
	goto a
bY:
	c = 22
	goto a
bZ:
	fe = base.B2i32(d != 3153)
	if d != 3153 {
		x = w
		s = d
		e = v
		r = fe
		goto d
	}
	c = 16
	goto a
b0:
	c = 14
	goto a
b1:
	c = 12
	goto a
b2:
	c = 11
	goto a
b3:
	c = 10
	goto a
b4:
	c = 9
	goto a
b5:
	c = 18
	goto a
b6:
	c = 17
	goto a
b7:
	c = 8
	goto a
b8:
	c = 7
	goto a
b9:
	c = 6
	goto a
ca:
	c = 5
	goto a
cb:
	c = 4
	goto a
cc:
	c = 3
	goto a
cd:
	c = 2
	goto a
ce:
	c = 1
	goto a
bJ:
	cR = 0
	cS = d - 37
	switch cS {
	case 0:
		goto cb
	case 1:
		goto bQ
	default:
		x = w
		s = d
		e = cR
		r = cS
		goto d
	case 5:
		goto cd
	case 6:
		c = cR
		goto a
	case 8:
		goto ce
	case 10:
		goto cc
	case 23:
		goto b8
	case 25:
		goto b6
	case 87:
		goto bP
	case 96:
		goto bW
	case 98:
		goto bN
	case 99:
		goto b4
	case 101:
		goto b7
	case 102:
		goto b5
	case 103:
		goto ca
	case 104:
		goto b9
	case 106:
		goto bY
	case 108:
		goto b3
	case 109:
		goto b2
	case 114:
		goto bO
	case 118:
		goto b0
	}
bK:
	if d <= 3088 {
		goto cf
	}
	if d == 3089 {
		goto b1
	}
	fc = base.B2i32(d != 3121)
	if d != 3121 {
		x = w
		s = d
		e = v
		r = fc
		goto d
	}
	c = 13
	goto a
cf:
	cT = d - 2801
	switch cT {
	case 0:
		goto bV
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		x = w
		s = d
		e = v
		r = cT
		goto d
	case 16:
		goto bU
	default:
	}
	cU = d - 2833
	switch cU {
	case 0:
		goto bT
	default:
		x = w
		s = d
		e = v
		r = cU
		goto d
	case 16:
		goto bX
	}
bL:
	cV = d - 3569
	switch cV {
	case 0:
		goto bS
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		x = w
		s = d
		e = v
		r = cV
		goto d
	case 16:
		goto bR
	default:
		goto bZ
	}
S:
	m.StepsLeft = b - 1
	fh = Fn7460(m, ah, aG, ag)
	a = m.M
	b = m.StepsLeft
	cW = 1
	fi = m.G1
	if fi == cW {
		i = g
		j = f
		k = t
		l = aG
		n = af
		o = ag
		p = ah
		q = cW
		goto c
	}
	cX = fh
	goto T
U:
	fk = *(*int32)(unsafe.Add(a, _consts[101]))
	aH = fk
	goto V
W:
	m.StepsLeft = b - 1
	fm = Fn7460(m, aH, af, 6)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		i = g
		j = f
		k = t
		l = aH
		n = af
		o = ag
		p = ah
		q = 2
		goto c
	}
	cY = fm
	goto X
Y:
	bs = x
	goto Z
aa:
	if bs != 0 {
		goto b
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	B = fq & 15
	goto ab
ac:
	switch B {
	case 0:
	case 1:
		bM = f
		aO = t
		bN = B
		bO = s
		bP = r
		goto aG
	case 2, 3:
		E = g
		F = f
		bX = t
		dl = B
		dm = s
		I = r
		goto aL
	case 4:
		bf = g
		aw = f
		ac = t
		ef = B
		ct = s
		cu = r
		goto a8
	default:
		goto b
	case 6:
		az = g
		aA = f
		R = t
		bm = B
		cz = s
		cA = r
		goto bv
	case 8:
		ei = g
		ax = f
		ej = t
		ek = B
		el = s
		em = r
		goto bg
	case 9:
		ep = g
		cv = f
		cw = t
		eq = B
		er = s
		es = r
		goto bi
	case 11:
		ad = g
		ay = f
		Q = t
		et = B
		bh = s
		bi = r
		goto bk
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bt
	fs = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ai = fs
	aI = base.B2i32(bt == 0)
	T = bt
	goto ad
ae:
	if aI != 0 {
		bw = aI
		goto i
	}
	bu = T & 3
	if bu != 0 {
		bw = bu
		goto i
	}
	bv = bu
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4460(m, g, T)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		i = g
		j = f
		k = ai
		l = bv
		n = T
		o = e
		p = r
		q = 3
		goto c
	}
	goto ah
ai:
	cZ = T + 4
	bx = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bx
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bx+85))))
	if fx&8 != 0 {
		goto cg
	}
ch:
	aJ = *(*int32)(unsafe.Add(a, uint32(bx+80)))
	fz = base.B2i32(aJ == 0)
	if aJ == 0 {
		by = fz
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	fA = base.B2i32(c0 == 0)
	if c0 == 0 {
		by = fA
		goto l
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c1 = fB | 16
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(c1)
	by = c1
l:
	bz = by
	bA = aJ
	aK = cZ
	goto aj
cg:
	fy = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = fy | 1048576
	goto ch
ak:
	if ai != 0 {
		C = ai
		ak = bz
		al = bA
		am = aK
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bB
	fD = *(*int32)(unsafe.Add(a, _consts[102]))
	bC = bB
	aj = bB
	H = fD
	goto al
am:
	c2 = 2
	fF = m.G1
	if fF == c2 {
		goto ci
	}
	bE = 1
	bF = c2
	bG = 20
cj:
	fN = m.G1
	if fN == 2 {
		goto ck
	}
	c3 = 0
cl:
	fU = m.G1
	if fU == 0 {
		goto cm
	}
	aL = bE
cn:
	fV = m.G1
	c4 = 0
	if base.B2i32(fV == c4)|base.B2i32(c3 == c4) != 0 {
		goto co
	}
	c5 = aL
cp:
	fY = m.G1
	if fY == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f8 = m.G1
	if f8 == 1 {
		i = g
		j = f
		k = bC
		l = aj
		n = H
		o = e
		p = aK
		q = 4
		goto c
	}
	y = c6
	goto an
ci:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 12
	fJ = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(bD)))
	fL = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	bE = fK
	bF = fL
	bG = fM
	goto cj
cr:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = 0
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aL
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bG
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 12
	c6 = 0
	goto m
ck:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	c3 = fT
	goto cl
cm:
	aL = bE<<12 | 0 | 26
	goto cn
co:
	m.StepsLeft = b - 1
	fW = Fn4456(m, bF, aL, bG)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		goto cr
	}
	c5 = fW
	goto cp
cq:
	c6 = c5
	goto m
ao:
	U = aK
	goto ap
aq:
	if U != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(y+8))) = H
	if H&3 != 0 {
		goto e
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4460(m, y, H)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		i = g
		j = f
		k = y
		l = aj
		n = H
		o = e
		p = U
		q = 5
		goto c
	}
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(y+8))) = 0
	goto e
aw:
	gg = 2
	*(*uint8)(unsafe.Add(a, uint32(y+16))) = uint8(gg)
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(y+12))) = bI
	gh = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	aM = *(*int32)(unsafe.Add(a, uint32(gh+156)))
	c7 = base.B2i32(aM == bI)
	if aM == bI {
		C = y
		ak = c7
		al = aM
		am = U
		goto j
	}
	bJ = c7
	aN = aM
	goto ax
ay:
	bK = 0
	m.StepsLeft = b - 1
	gj = Fn8583(m, aN, 2, bK, y, bK, bK)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		i = g
		j = f
		k = y
		l = bJ
		n = aN
		o = e
		p = U
		q = 6
		goto c
	}
	c8 = gj
	goto az
aA:
	m.StepsLeft = b - 1
	Fn8586(m, C)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		i = g
		j = f
		k = C
		l = ak
		n = al
		o = e
		p = am
		q = 7
		goto c
	}
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = C
	if C == 0 {
		goto b
	}
	c9 = C & 3
	if c9 != 0 {
		goto b
	}
	bL = c9
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4460(m, g, C)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		i = g
		j = bL
		k = C
		l = ak
		n = al
		o = e
		p = am
		q = 8
		goto c
	}
	goto aF
aH:
	da = 8
	gt = *(*int32)(unsafe.Add(a, uint32(aO)))
	gu = *(*int32)(unsafe.Add(a, uint32(aO+da)))
	aP = bM + da
	aQ = gt
	aR = gu
	goto aI
aJ:
	gw = m.G1
	if gw == 2 {
		goto cs
	}
	K = aR
	db = D
	V = aP
	bQ = aQ
ct:
	gF = m.G1
	if gF == 2 {
		goto cu
	}
	bR = D
cv:
	gM = m.G1
	if gM == 0 {
		goto cw
	}
	L = db
	an = bQ
	dd = D
cx:
	gQ = m.G1
	if gQ == 0 {
		goto cy
	}
	aT = V
cz:
	gR = m.G1
	de = 0
	if base.B2i32(gR == de)|base.B2i32(bR == de) != 0 {
		goto cA
	}
cB:
	gT = m.G1
	if gT == 0 {
		goto cC
	}
	bT = aT
cD:
	gU = m.G1
	if gU != 0 {
		goto cE
	}
	if 18 <= uint32(an) {
		bW = K
		dg = bT
		goto cF
	}
	df = 18089452
cG:
	bU = bT
	bV = df
cH:
	gV = m.G1
	if gV == 0 {
		goto cI
	}
	bW = bV
	dg = bU
cF:
	gX = m.G1
	if gX == 0 {
		goto cJ
	}
cK:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(bR == 1) != 0 {
		goto cL
	}
cM:
	g0 = m.G1
	if g0 == 0 {
		goto cN
	}
n:
	ha = m.G1
	if ha == 1 {
		i = aP
		j = aQ
		k = aR
		l = bN
		n = bO
		o = e
		p = bP
		q = 9
		goto c
	}
	goto aK
cs:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 16
	gA = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(aS)))
	gC = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	K = gD
	db = gE
	V = gB
	bQ = gC
	goto ct
o:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = dk
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = dj
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = L
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 16
	goto n
cu:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	bR = gL
	goto cv
cw:
	gN = m.G0
	bS = gN - 32
	m.G0 = bS
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	*(*int32)(unsafe.Add(a, uint32(V+8))) = K
	dc = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(bS)+28)) = dc
	gO = *(*int32)(unsafe.Add(a, uint32(dc+28)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO+260))))
	L = bS
	an = K + 2
	dd = gP
	goto cx
cy:
	if dd != 0 {
		bT = V
		goto cD
	}
	if uint32(an) < 18 {
		bU = V
		bV = 18089380
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = K
	aT = L + 16
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn4006(m, 16906191, aT)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		di = K
		dj = aT
		dk = 0
		goto o
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	df = K
	goto cG
cI:
	gW = *(*int32)(unsafe.Add(a, uint32(bV+an<<2)))
	*(*int32)(unsafe.Add(a, uint32(bU+4))) = gW
	m.G0 = L + 32
	goto n
cJ:
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn4006(m, 16906191, L)
	a = m.M
	b = m.StepsLeft
	dh = 1
	gZ = m.G1
	if gZ == dh {
		di = bW
		dj = dg
		dk = dh
		goto o
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	aV = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aV
	dn = 8
	*(*int32)(unsafe.Add(a, uint32(F+dn))) = bX
	do = *(*int32)(unsafe.Add(a, uint32(aV+dn)))
	hd = *(*int32)(unsafe.Add(a, uint32(aV)))
	he = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	bY = hd + he<<2
	if uint32(bY) <= uint32(do) {
		goto b
	}
	aW = do
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	hg = base.B2i32(dp&128 == 0)
	if dp&128 == 0 {
		goto cP
	}
	dq = aW + 28
	if uint32(dq) < uint32(bY) {
		aW = dq
		goto cO
	}
	goto b
cP:
	ao = aW
	bZ = hg
	b0 = bY
	goto aN
aO:
	aX = 0
	hi = m.G1
	if hi == 2 {
		goto cQ
	}
	ap = ao
	dr = aX
	ds = aX
cR:
	hq = m.G1
	if hq == 2 {
		goto cS
	}
	b2 = aX
cT:
	hx = m.G1
	if hx == 0 {
		goto cU
	}
	aY = dr
	b3 = ds
cV:
	hA = m.G1
	if hA == 0 {
		goto cW
	}
	W = ap
	X = aY
	aq = b3
	dt = aX
cX:
	hE = m.G1
	if hE == 0 {
		goto cY
	}
	ar = X
	dv = dt
cZ:
	hH = m.G1
	if hH == 0 {
		goto c0
	}
	a0 = W
c1:
	hI = m.G1
	dw = 0
	if base.B2i32(hI == dw)|base.B2i32(b2 == dw) != 0 {
		goto c2
	}
	b4 = ar
c3:
	hL = m.G1
	if hL == 0 {
		as = b4
		goto p
	}
	dx = a0
	b5 = b4
c4:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(b2 == 1) != 0 {
		goto c5
	}
	dz = b5
c6:
	as = dz
p:
	hP = m.G1
	if hP == 0 {
		goto c7
	}
	dA = as
c8:
	b6 = dA
c9:
	hR = m.G1
	if hR == 0 {
		goto da
	}
	dB = b6
db:
	a1 = dB
f:
	hT = m.G1
	if hT == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h3 = m.G1
	if h3 == 1 {
		i = E
		j = F
		k = ao
		l = bZ
		n = b0
		o = e
		p = I
		q = 10
		goto c
	}
	N = dF
	goto aP
cQ:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 12
	hm = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(b1)))
	ho = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	ap = hn
	dr = ho
	ds = hp
	goto cR
r:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = dE
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = dC
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = aq
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 12
	dF = 0
	goto q
cS:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	b2 = hw
	goto cT
cU:
	hy = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	aY = 0
	b3 = hz & 128
	goto cV
cW:
	if b3 != 0 {
		a1 = aY
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	hB = base.B2i32(aZ == 0)
	if aZ == 0 {
		a1 = aY
		goto f
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	hD = *(*int32)(unsafe.Add(a, uint32(ap)))
	W = hD
	X = hC
	aq = aZ
	dt = hB
	goto cX
cY:
	if W != 0 {
		du = *(*int32)(unsafe.Add(a, uint32(X)))
		ar = du
		dv = base.B2i32(du == W)
		goto cZ
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(X+84))))
	if hF&31 == 0 {
		b6 = X
		goto c9
	}
	hG = *(*int32)(unsafe.Add(a, uint32(X+36)))
	as = hG
	goto p
c0:
	if dv != 0 {
		dx = W
		b5 = ar
		goto c4
	}
	a0 = (W - ar) >> 2
	goto c1
c2:
	m.StepsLeft = b - 1
	hJ = Fn5668(m, aq, a0)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		dC = a0
		dD = ar
		dE = 0
		goto r
	}
	b4 = hJ
	goto c3
c5:
	m.StepsLeft = b - 1
	hN = Fn5667(m, aq, 0)
	a = m.M
	b = m.StepsLeft
	dy = 1
	hO = m.G1
	if hO == dy {
		dC = dx
		dD = b5
		dE = dy
		goto r
	}
	dz = hN
	goto c6
c7:
	if as != 0 {
		a1 = as
		goto f
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	dA = hQ
	goto c8
da:
	hS = *(*int32)(unsafe.Add(a, uint32(b6+36)))
	dB = hS
	goto db
dc:
	dF = a1
	goto q
aQ:
	if N == 0 {
		goto b
	}
	dG = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(h6+28)))
	dH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Y == dG {
		goto s
	}
	if Y&3 != 0 {
		goto s
	}
	if dH&31 == 5 {
		dJ = Y
		goto dd
	}
s:
	if dH&8192 != 0 {
		goto de
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	dI = h7
df:
	h8 = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = h8
dd:
	at = dJ
	a2 = base.B2i32(N+1073741824 < dG)
	goto aR
de:
	dI = Y + 12
	goto df
aS:
	dK = 1
	dL = N << (uint(dK) % 32)
	a5 = dL
	P = dL | dK
	goto aV
aT:
	b8 = 0
	ib = m.G1
	if ib == 2 {
		goto dg
	}
	au = N
	dM = b8
	dN = b8
dh:
	ik = m.G1
	if ik == 2 {
		goto di
	}
	dO = b8
dj:
	ir = m.G1
	if ir == 0 {
		goto dk
	}
	a3 = dM
	a4 = dN
dl:
	it = m.G1
	dQ = 0
	if base.B2i32(it == dQ)|base.B2i32(dO == dQ) != 0 {
		goto dm
	}
	O = a3
dn:
	iw = m.G1
	if iw == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iH = m.G1
	if iH == 1 {
		i = E
		j = F
		k = at
		l = a2
		n = N
		o = e
		p = I
		q = 11
		goto c
	}
	dV = dU
	goto aU
dg:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 12
	ig = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(b9)))
	ii = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	au = ih
	dM = ii
	dN = ij
	goto dh
dp:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = 0
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = au
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = a4
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 12
	dU = 0
	goto t
di:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	dO = iq
	goto dj
dk:
	dP = au >> 31
	is = *(*int32)(unsafe.Add(a, _consts[61]))
	a3 = is
	a4 = dP ^ au - dP
	goto dl
dm:
	ca = 1
	m.StepsLeft = b - 1
	iu = Fn3245(m, a3, ca, ca)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == ca {
		goto dp
	}
	O = iu
	goto dn
do:
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	if cb&16384 != 0 {
		goto dq
	}
	ix = *(*int32)(unsafe.Add(a, uint32(O+16)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = a4
	dS = cb
	dT = 1
dr:
	*(*int32)(unsafe.Add(a, uint32(O+12))) = dT
	if au < 0 {
		goto ds
	}
dt:
	dU = O
	goto t
dq:
	dR = cb&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(O))) = dR
	dS = dR
	dT = a4
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(O))) = dS & -8193
	goto dt
aW:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	goto aX
aY:
	m.StepsLeft = b - 1
	iK = Fn3058(m, 2, A)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		i = E
		j = F
		k = at
		l = a5
		n = P
		o = e
		p = I
		q = 12
		goto c
	}
	z = iK
	goto aZ
a0:
	Z = 0
	iN = m.G1
	if iN == 2 {
		goto du
	}
	u = z
	dW = Z
	dX = Z
	a6 = Z
	cd = Z
	a7 = Z
dv:
	iY = m.G1
	if iY == 2 {
		goto dw
	}
	ce = Z
dx:
	i5 = m.G1
	if i5 != 0 {
		goto dy
	}
	cf = base.B2i32(u == 0)
dz:
	i6 = m.G1
	if i6 == 0 {
		goto dA
	}
	a8 = cf
	cg = dX
dB:
	i7 = m.G1
	if i7 == 0 {
		goto dC
	}
	av = a8
	a9 = cg
	ba = a6
	bb = cd
	bc = a7
dD:
	i9 = m.G1
	d1 = 0
	if base.B2i32(i9 == d1)|base.B2i32(ce == d1) != 0 {
		goto dE
	}
	ck = a9
dF:
	jc = m.G1
	if jc == 0 {
		goto dG
	}
dH:
	cl = av
	cm = ck
	cn = ba
	co = bb
	cp = bc
u:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(ce == 1) != 0 {
		goto dI
	}
	d3 = u
dJ:
	bd = d3
g:
	jg = m.G1
	if jg == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jq = m.G1
	if jq == 1 {
		i = E
		j = F
		k = z
		l = a5
		n = P
		o = e
		p = I
		q = 13
		goto c
	}
	cq = ea
	goto a1
du:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 24
	iR = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(aa)))
	iT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	u = iS
	dW = iT
	dX = iX
	a6 = iU
	cd = iV
	a7 = iW
	goto dv
w:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = d9
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = u
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = d6
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = d7
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = d8
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 24
	ea = 0
	goto v
dw:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	ce = i4
	goto dx
dy:
	cf = dW
	goto dz
dA:
	if cf != 0 {
		bd = u
		goto g
	}
	if u&3 != 0 {
		bd = u
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	dZ = dY & 2048
	if dZ != 0 {
		bd = u
		goto g
	}
	a8 = dY & 16789504
	cg = dZ
	goto dB
dC:
	if a8 != 0 {
		cl = a8
		cm = cg
		cn = a6
		co = cd
		cp = a7
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(u+12)))
	ci = u + 16
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj <= ch {
		cl = ch
		cm = cj
		cn = a6
		co = ci
		cp = a7
		goto u
	}
	d0 = u + 20
	i8 = *(*int32)(unsafe.Add(a, uint32(d0)))
	av = ch
	a9 = cj
	ba = i8
	bb = ci
	bc = d0
	goto dD
dE:
	m.StepsLeft = b - 1
	ja = Fn4606(m, ba, av, 4, a9)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		d4 = av
		d5 = a9
		d6 = ba
		d7 = bb
		d8 = bc
		d9 = 0
		goto w
	}
	ck = ja
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(bb))) = av
	*(*int32)(unsafe.Add(a, uint32(bc))) = ck
	goto dH
dI:
	m.StepsLeft = b - 1
	je = Fn6070(m, u)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	jf = m.G1
	if jf == d2 {
		d4 = cl
		d5 = cm
		d6 = cn
		d7 = co
		d8 = cp
		d9 = d2
		goto w
	}
	d3 = je
	goto dJ
dK:
	ea = bd
	goto v
a2:
	js = m.G1
	if js == 2 {
		goto dL
	}
	be = z
dM:
	jz = m.G1
	jA = m.G1
	if jA == 2 {
		goto dN
	}
	eb = 0
dO:
	if base.B2i32(jz == 0)|base.B2i32(eb == 0) != 0 {
		goto dP
	}
dQ:
	jI = m.G1
	if jI == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jT = m.G1
	if jT == 1 {
		i = E
		j = F
		k = z
		l = cq
		n = P
		o = e
		p = I
		q = 14
		goto c
	}
	cr = ed
	goto a3
dL:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	be = jy
	goto dM
dS:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = 0
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	ec = 4
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + ec
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = be
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + ec
	ed = 0
	goto x
dN:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	eb = jG
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn6623(m, be)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		goto dS
	}
	goto dQ
dR:
	ed = be
	goto x
a4:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = z
	if z == 0 {
		goto b
	}
	ee = z & 3
	if ee != 0 {
		goto b
	}
	cs = ee
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn4460(m, E, z)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		i = E
		j = cs
		k = z
		l = cr
		n = P
		o = e
		p = I
		q = 15
		goto c
	}
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = ac
	bg = ac & 3
	goto ba
bb:
	eg = jZ
	goto bc
bd:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(h == 16) != 0 {
		goto dT
	}
dU:
	goto be
dT:
	m.StepsLeft = b - 1
	Fn4460(m, bf, ac)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		i = bf
		j = aw
		k = ac
		l = bg
		n = ct
		o = e
		p = cu
		q = 16
		goto c
	}
	goto dU
bf:
	eh = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = eh
	ky = *(*int64)(unsafe.Add(a, uint32(eh+40)))
	*(*int64)(unsafe.Add(a, uint32(aw+16))) = ky
	goto b
bh:
	*(*int32)(unsafe.Add(a, uint32(ax+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(ax+8))) = 4690
	en = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = en
	j4 = *(*int32)(unsafe.Add(a, uint32(en+28)))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(j4+260))))
	if j5 != 0 {
		goto dV
	}
	eo = 4692
dW:
	*(*int32)(unsafe.Add(a, uint32(ax+12))) = eo
	goto b
dV:
	eo = 4691
	goto dW
bj:
	kz = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cv+8))) = kz
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = Q
	bj = Q & 3
	goto bm
bn:
	eu = j8
	goto bo
bp:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(h == 17) != 0 {
		goto dX
	}
dY:
	goto bq
dX:
	m.StepsLeft = b - 1
	Fn4460(m, ad, Q)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		i = ad
		j = ay
		k = Q
		l = bj
		n = bh
		o = e
		p = bi
		q = 17
		goto c
	}
	goto dY
br:
	ev = 36
	ew = ay + ev
	kc = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(kc+ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bk
	if bk == 0 {
		goto b
	}
	ex = bk & 3
	if ex != 0 {
		goto b
	}
	bl = bk
	cx = ex
	cy = ew
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn4460(m, ad, bl)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		i = ad
		j = bl
		k = cx
		l = cy
		n = bh
		o = e
		p = bi
		q = 18
		goto c
	}
	goto bu
bw:
	ey = bm
	goto bx
by:
	ez = kg
	goto bz
bA:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(h == 19) != 0 {
		goto dZ
	}
d0:
	goto bB
dZ:
	m.StepsLeft = b - 1
	Fn4460(m, az, R)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		i = az
		j = aA
		k = R
		l = bm
		n = cz
		o = e
		p = cA
		q = 19
		goto c
	}
	goto d0
bC:
	eA = 36
	kl = *(*int32)(unsafe.Add(a, uint32(R+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(kl+eA)))
	*(*int32)(unsafe.Add(a, uint32(aA+eA))) = bn
	if bn == 0 {
		goto b
	}
	if bn&3 != 0 {
		goto b
	}
	cB = bn
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn4460(m, az, cB)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		i = az
		j = cB
		k = R
		l = bm
		n = cz
		o = e
		p = cA
		q = 20
		goto c
	}
	goto b
bF:
	m.G0 = A + 16
	goto bG
}
func Fn9506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, fH, fI, fJ, fK, fL, f, fM, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var gb, c, at, bD, au, aH, av, du, cP, cQ, dv, af, a7, a8, a9, ag int32
	var ah, dw, ai, aj, ak, al, am, an, ao, ap, aq, gc, gd, ge, gf, gg int32
	var gh, gi, i, gj, gk, dx, gl, bE, X, aI, gm, dy, dz, bF, bG, aw int32
	var gn, dA, gp, dB, gq, bH, bI, bJ, bK, bL, gr, dC, gs, gt, cR, gu int32
	var dD, dE, gv, dF, dG, dH, cS, cT, dI, dJ, bM, bN, gw, dK, dL, bO int32
	var bP, dM, cU, dN, dO, dP, bQ, aJ, ba, bR, bS, bb, gx, dQ, cV, gy int32
	var gz, cW, gA, bT, dR, gB, cX, gC, cY, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, cZ, aK, aL, c0, aM, aN, aO, aP, aQ, p, gD, bU, gE, d1 int32
	var d2, bV, bW, aR, gF, d3, gG, gH, gI, gJ, d4, aS, gK, d5, c1, gL int32
	var gM, gN, d, j, e, k, q, g, l, n, o, r, R, S, T, U int32
	var V, d6, aA, aB, aa, ac, Y, Z, gO, gP, ax, gQ, d7, gR, d8, aT int32
	var aU, bc, gS, gT, gU, gV, gW, d9, ea, eb, gX, ec, gY, ed, aV, aW int32
	var bd, gZ, g0, g1, g2, g3, ee, ef, eg, g4, eh, g5, ei, aX, aY, be int32
	var g6, g7, g8, g9, ha, ej, ek, el, hb, em, hc, en, bX, bY, c2, hd int32
	var eo, he, bZ, b0, b1, hf, hg, hh, ep, eq, c3, hi, er, hj, b2, b3 int32
	var hk, hl, hm, aZ, a0, a1, hn, ho, hp, ab, hq, hr, es, hs, ar, c4 int32
	var ay, ht, hu, hv, b4, hw, hx, hy, hz, hA, hB, b5, hC, hD, hE, hF int32
	var b6, c5, c6, c7, hG, hH, hI, hJ, hK, hL, hM, hN, et, eu, hO, hP int32
	var ev, hQ, hR, hS, hT, hU, hV, hW, b7, hX, hY, hZ, ew, h0, c8, h1 int32
	var bf, h2, b8, h3, h4, b9, ca, h5, ex, h6, h7, h8, ey, c9, ez, h9 int32
	var ia, eA, eB, cb, eC, ib, ic, cc, a2, aC, aD, ad, ae, id, eD, ie int32
	var ig, eE, da, ih, ii, ij, ik, il, im, cd, in, io, ip, iq, ce, db int32
	var dc, dd, ir, is, it, iu, iv, iw, ix, iy, eF, eG, iz, iA, eH, iB int32
	var iC, iD, iE, iF, iG, iH, cf, iI, iJ, iK, eI, iL, de, iM, cg, iN int32
	var ch, iO, ci, iP, iQ, iR, iS, iT, a3, iU, iV, iW, iX, iY, iZ, df int32
	var eJ, cj, dg, dh, di, i0, i1, i2, i3, i4, i5, i6, eK, i7, eL, aE int32
	var eM, i8, i9, dj, eN, eO, ck, ja, eP, jb, jc, eQ, aF, jd, je, jf int32
	var jg, jh, ji, jj, jk, a4, jl, jm, jn, eR, jo, as, jp, cl, jq, eS int32
	var bg, cm, jr, dk, eT, dl, js, eU, jt, ju, jv, jw, jx, jy, jz, eV int32
	var jA, jB, jC, jD, jE, jF, jG, eW, jH, jI, a5, dm, jJ, eX, jK, jL int32
	var jM, jN, jO, jP, jQ, jR, eY, jS, jT, jU, jV, jW, jX, jY, dn, jZ int32
	var do, j0, eZ, e0, e1, e2, dp, j1, dq, e3, cn, az, aG, j2, e4, co int32
	var j3, j4, e5, bh, j5, e6, e7, cp, j6, j7, j8, cq, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, j9, cr, ka, kb, kc, dr, kd, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, ke int32
	var e8, kf, kg, kh, ki, kj, kk, kl, e9, km, kn, ko, kp, kq, kr, ks int32
	var fa, kt, ku, ds, kv, fb, fc, kw, kx, ky, kz, kA, kB, kC, kD, fd int32
	var kE, kF, kG, kH, kI, kJ, kK, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, kL, fB int32
	var kM, kN, kO, kP, kQ, kR, kS, fC, kT, kU, kV, kW, kX, kY, kZ, fD int32
	var k0, k1, a6, dt, k2, fE, k3, k4, k5, k6, k7, k8, k9, la, fF, lb int32
	var lc, ld, le, lf, lg, lh, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, li, lj int32
	var lk, ll, lm, ln, h, lo, lp, lq int32
	var lr, fG, ls, lt, lu, lv, lw int64
	_, _, _ = jK, kw, k3
	W = 0
	fH = m.G1
	if fH == 2 {
		goto k
	}
	c = l0
	at = l1
	bD = l2
	au = l3
	aH = l4
	av = 1
	du = W
	cP = W
	cQ = W
	dv = W
	af = W
	a7 = W
	a8 = W
	a9 = W
	ag = W
	ah = W
	dw = W
	ai = W
	aj = W
	ak = W
	al = W
	am = W
	an = W
	ao = W
	ap = W
	aq = W
l:
	gc = m.G1
	if gc == 2 {
		goto m
	}
	i = W
n:
	gj = m.G1
	if gj == 0 {
		goto o
	}
	bE = du
	X = dv
	aI = dw
p:
	gm = m.G1
	if gm == 0 {
		goto q
	}
	bF = bE
	bG = cP
	aw = cQ
r:
	gn = m.G1
	if gn == 0 {
		goto s
	}
	bH = bF
	bI = bG
	bJ = a7
	bK = a8
	bL = a9
t:
	gr = m.G1
	dC = 0
	if base.B2i32(gr == dC)|base.B2i32(i == dC) != 0 {
		goto u
	}
	cR = bI
v:
	gu = m.G1
	if gu == 0 {
		goto w
	}
	dF = bH
	dG = aw
	dH = bJ
x:
	cS = dF
	cT = cR
	dI = dG
	dJ = dH
	bM = bK
	bN = bL
y:
	gw = m.G1
	if gw == 0 {
		goto z
	}
	bQ = au
	aJ = aH
	ba = cS
	bR = cT
	bS = dI
	bb = dJ
A:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	cW = aI
C:
	gA = m.G1
	if gA == 0 {
		goto D
	}
	dV = at
	dW = bQ
	dX = aJ
	dY = av
	dZ = ba
E:
	d0 = dV
	cZ = dW
	aK = dX
	aL = dY
	c0 = dZ
	aM = bR
	aN = bS
	aO = bb
	aP = bM
	aQ = bN
	p = cW
F:
	gD = m.G1
	if gD == 0 {
		goto G
	}
	bU = d0
H:
	gE = m.G1
	if gE == 0 {
		goto I
	}
	bV = bU
	bW = cZ
	aR = c0
J:
	gF = m.G1
	if bV != 0 {
		goto K
	}
	d3 = 1
L:
	if d3 != 0 {
		goto M
	}
	aS = bW
N:
	gK = m.G1
	if gK == 0 {
		goto O
	}
	c1 = bV
P:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(i == 3) != 0 {
		goto Q
	}
R:
	gN = m.G1
	if gN == 0 {
		goto S
	}
	d = c1
	j = aK
	e = aM
	k = aN
	q = aO
	g = aP
	l = aQ
	n = ag
	o = ah
	r = ai
	R = aj
	S = ak
	T = al
	U = am
	V = ao
T:
	d6 = aS
	aA = aL
	aB = aR
	aa = af
	ac = an
	Y = ap
	Z = aq
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = m.G1
	if gO == 0 {
		goto V
	}
	ax = d6
W:
	gQ = m.G1
	if gQ == 0 {
		goto X
	}
	aT = ax
	aU = aA
	bc = aB
Y:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(i == 4) != 0 {
		goto Z
	}
aa:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(i == 5) != 0 {
		goto ab
	}
ac:
	gW = m.G1
	if gW == 0 {
		aZ = aT
		a0 = aU
		a1 = bc
		goto b
	}
	d9 = aT
	ea = aU
	eb = bc
ad:
	gX = m.G1
	if gX == 0 {
		goto ae
	}
	aV = d9
	aW = ea
	bd = eb
af:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
ah:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 7) != 0 {
		goto ai
	}
aj:
	g3 = m.G1
	if g3 == 0 {
		aZ = aV
		a0 = aW
		a1 = bd
		goto b
	}
	ee = aV
	ef = aW
	eg = bd
ak:
	g4 = m.G1
	if g4 == 0 {
		goto al
	}
	aX = ee
	aY = ef
	be = eg
am:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(i == 8) != 0 {
		goto an
	}
ao:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(i == 9) != 0 {
		goto ap
	}
aq:
	ha = m.G1
	if ha == 0 {
		aZ = aX
		a0 = aY
		a1 = be
		goto b
	}
	ej = aX
	ek = aY
	el = be
ar:
	hb = m.G1
	if hb == 0 {
		goto as
	}
	bX = ej
	bY = ek
	c2 = el
at:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(i == 10) != 0 {
		goto au
	}
av:
	bZ = bX
	b0 = bY
	b1 = c2
aw:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(i == 11) != 0 {
		goto ax
	}
ay:
	hh = m.G1
	if hh == 0 {
		aZ = bZ
		a0 = b0
		a1 = b1
		goto b
	}
	ep = bZ
	eq = b0
	c3 = b1
az:
	hi = m.G1
	if hi == 0 {
		goto aA
	}
	b2 = ep
	b3 = eq
aB:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(i == 12) != 0 {
		goto aC
	}
aD:
	hm = m.G1
	if hm == 0 {
		goto aE
	}
aF:
	aZ = b2
	a0 = b3
	a1 = c3
b:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(i == 13) != 0 {
		goto aG
	}
	ab = ac
aH:
	hq = m.G1
	if hq == 0 {
		goto aI
	}
	ar = aZ
	c4 = a0
	ay = a1
aJ:
	ht = m.G1
	if ht == 0 {
		goto aK
	}
	b4 = c4
aL:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(i == 14) != 0 {
		goto aM
	}
	c8 = b4
aN:
	h1 = m.G1
	if h1 == 0 {
		goto aO
	}
aP:
	bf = c8
aQ:
	h2 = m.G1
	if h2 != 0 {
		goto aR
	}
	b8 = base.B2i32(bf == 0)
aS:
	h3 = m.G1
	if h3 == 0 {
		goto aT
	}
	b9 = ar
	ca = b8
aU:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(i == 15) != 0 {
		goto aV
	}
aW:
	h7 = m.G1
	if h7 == 0 {
		goto aX
	}
	ey = b9
aY:
	c9 = ey
	ez = ca
aZ:
	h9 = m.G1
	if h9 == 0 {
		goto a0
	}
	cc = c9
	a2 = bf
	aC = ay
	aD = ez
	ad = Y
	ae = Z
a1:
	id = m.G1
	if id == 0 {
		goto a2
	}
	da = cc
a3:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(i == 16) != 0 {
		goto a4
	}
	de = da
a5:
	iM = m.G1
	if iM == 0 {
		goto a6
	}
a7:
	cg = de
a8:
	iN = m.G1
	if iN == 0 {
		goto a9
	}
	ch = a2
ba:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(i == 17) != 0 {
		goto bb
	}
	as = cg
bc:
	jp = m.G1
	if jp != 0 {
		goto bd
	}
	cl = base.B2i32(ab == 0)
be:
	jq = m.G1
	if jq == 0 {
		goto bf
	}
	bg = cl
	cm = aC
bg:
	jr = m.G1
	if jr == 0 {
		goto bh
	}
	dl = bg
bi:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(i == 18) != 0 {
		goto bj
	}
bk:
	jY = m.G1
	if jY == 0 {
		goto bl
	}
	dn = dl
d:
	jZ = m.G1
	if jZ == 0 {
		goto bm
	}
	e0 = dn
	e1 = cm
bn:
	e2 = e0
	dp = e1
bo:
	j1 = m.G1
	if j1 == 0 {
		goto bp
	}
	cn = e2
	az = dp
	aG = aD
bq:
	j2 = m.G1
	if j2 == 0 {
		goto br
	}
	co = cn
bs:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(i == 19) != 0 {
		goto bt
	}
bu:
	e5 = as
	bh = co
bv:
	j5 = m.G1
	if j5 == 0 {
		goto bw
	}
	cp = e5
bx:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(i == 20) != 0 {
		goto by
	}
bz:
	j8 = m.G1
	if j8 == 0 {
		d6 = cp
		aA = bh
		aB = az
		aa = aG
		ac = ab
		Y = ad
		Z = ae
		goto U
	}
	cq = d
	bi = cp
	bj = j
	bk = bh
	bl = az
	bm = e
	bn = k
	bo = aG
	bp = q
	bq = g
	br = l
	bs = n
	bt = o
	bu = r
	bv = R
	bw = S
	bx = T
	by = U
	bz = ab
	bA = V
	bB = ad
	bC = ae
c:
	j9 = m.G1
	if j9 != 0 {
		goto bA
	}
	cr = X + 16
bB:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(i == 21) != 0 {
		goto bC
	}
	dr = bi
bD:
	kd = m.G1
	if kd == 0 {
		goto bE
	}
	cs = cr
	ct = dr
	cu = bj
	cv = bk
	cw = bl
	cx = bm
	cy = bn
	cz = bo
	cA = bp
	cB = bq
	cC = br
	cD = bs
	cE = bt
	cF = p
	cG = bu
	cH = bv
	cI = bw
	cJ = bx
	cK = by
	cL = bz
	cM = bA
	cN = bB
	cO = bC
e:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(i == 22) != 0 {
		goto bF
	}
bG:
	kK = m.G1
	if kK == 0 {
		goto bH
	}
	fe = cs
	ff = ct
	fg = cu
	fh = cv
	fi = cw
	fj = cx
	fk = cy
	fl = cz
	fm = cA
	fn = cB
	fo = cC
	fp = cD
	fq = cE
	fr = cF
	fs = cG
	ft = cH
	fu = cI
	fv = cJ
	fw = cK
	fx = cL
	fy = cM
	fz = cN
	fA = cO
bI:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(i == 23) != 0 {
		goto bJ
	}
bK:
	lh = m.G1
	if lh == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 104
	fL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(f)))
	fN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fS = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fT = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fU = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fV = *(*int32)(unsafe.Add(a, uint32(f)+40))
	fW = *(*int32)(unsafe.Add(a, uint32(f)+44))
	fX = *(*int32)(unsafe.Add(a, uint32(f)+48))
	fY = *(*int32)(unsafe.Add(a, uint32(f)+52))
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+56))
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+80))
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+84))
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+92))
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	ga = *(*int32)(unsafe.Add(a, uint32(f)+100))
	gb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = fM
	at = gb
	bD = fN
	au = fO
	aH = fQ
	av = fP
	du = fR
	cP = fS
	cQ = fT
	dv = fU
	af = fV
	a7 = fW
	a8 = fX
	a9 = fY
	ag = fZ
	ah = f0
	dw = f2
	ai = f1
	aj = f3
	ak = f4
	al = f5
	am = f6
	an = f8
	ao = f7
	ap = f9
	aq = ga
	goto l
a:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = Q
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 4
	ln = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+100)) = P
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 104
	m.StepsLeft = b
	return 0
m:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	i = gi
	goto n
o:
	gk = m.G0
	dx = gk - 32
	m.G0 = dx
	gl = *(*int32)(unsafe.Add(a, uint32(c+196)))
	bE = base.B2i32(gl == 19)
	X = dx
	aI = 0
	goto p
q:
	if bE != 0 {
		d0 = at
		cZ = au
		aK = aH
		aL = av
		c0 = bE
		aM = cP
		aN = cQ
		aO = a7
		aP = a8
		aQ = a9
		p = aI
		goto F
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c+320)))
	dz = *(*int32)(unsafe.Add(a, uint32(c+324)))
	bF = dy
	bG = base.B2i32(dy == dz-1)
	aw = dz
	goto r
s:
	if bG == 0 {
		goto bM
	}
	if 268435456 <= uint32(aw) {
		cs = at
		ct = au
		cu = aH
		cv = av
		cw = bF
		cx = bG
		cy = aw
		cz = af
		cA = a7
		cB = a8
		cC = a9
		cD = ag
		cE = ah
		cF = aI
		cG = ai
		cH = aj
		cI = ak
		cJ = al
		cK = am
		cL = an
		cM = ao
		cN = ap
		cO = aq
		goto e
	}
	dB = c + 316
	gq = *(*int32)(unsafe.Add(a, uint32(dB)))
	bH = dB
	bI = c + 16
	bJ = gq
	bK = aw << 4
	bL = aw << 3
	goto t
bM:
	dA = c + 316
	gp = *(*int32)(unsafe.Add(a, uint32(dA)))
	cS = bF
	cT = gp
	dI = dA
	dJ = a7
	bM = a8
	bN = a9
	goto y
u:
	m.StepsLeft = b - 1
	gs = Fn9372(m, bI, bJ, bK, bL)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		s = at
		t = au
		u = aH
		v = av
		w = bH
		x = bI
		y = aw
		z = af
		A = bJ
		B = bK
		C = bL
		D = ag
		E = ah
		F = aI
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		L = an
		N = ao
		O = ap
		P = aq
		Q = 0
		goto a
	}
	cR = gs
	goto v
w:
	dD = c + 324
	dE = aw << 1
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	*(*int32)(unsafe.Add(a, uint32(bH))) = cR
	gv = *(*int32)(unsafe.Add(a, uint32(c+320)))
	dF = gv
	dG = dE
	dH = dD
	goto x
z:
	dK = c + 320
	dL = cS + 1
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	bO = c + 328
	lr = *(*int64)(unsafe.Add(a, uint32(bO)))
	bP = cT + dL<<3
	dM = 0
	*(*uint16)(unsafe.Add(a, uint32(bP)+6)) = uint16(dM)
	*(*uint8)(unsafe.Add(a, uint32(bP)+5)) = uint8(dM)
	if au != 0 {
		goto bN
	}
	cU = 4
bO:
	*(*int32)(unsafe.Add(a, uint32(bP))) = cU
	fG = int64(1) << (uint(base.I64_extend_i32_u(cU)) % 64)
	dN = base.B2i32(lr&fG == 0)
	*(*uint8)(unsafe.Add(a, uint32(bP)+4)) = uint8(dN)
	ls = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(bO))) = ls | fG
	if au != 0 {
		goto bP
	}
	dO = 48
bQ:
	if au != 0 {
		goto bR
	}
	dP = 18
bS:
	bQ = dP
	aJ = (aH + 1) & 65535
	ba = dO
	bR = dN
	bS = bO
	bb = dK
	goto A
bN:
	cU = 20
	goto bO
bP:
	dO = 14
	goto bQ
bR:
	dP = 17
	goto bS
B:
	dQ = 0
	cV = 1
	m.StepsLeft = b - 1
	gy = Fn9496(m, c, ba, dQ, at, dQ, av, cV, bQ, aJ)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == cV {
		s = at
		t = bQ
		u = aJ
		v = av
		w = ba
		x = bR
		y = bS
		z = af
		A = bb
		B = bM
		C = bN
		D = ag
		E = ah
		F = aI
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		L = an
		N = ao
		O = ap
		P = aq
		Q = cV
		goto a
	}
	cW = gy
	goto C
D:
	bT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bT == 0 {
		fe = at
		ff = bT
		fg = aJ
		fh = av
		fi = ba
		fj = bR
		fk = bS
		fl = af
		fm = bb
		fn = bM
		fo = bN
		fp = ag
		fq = ah
		fr = cW
		fs = ai
		ft = aj
		fu = ak
		fv = al
		fw = am
		fx = an
		fy = ao
		fz = ap
		fA = aq
		goto bI
	}
	dR = bT << 3
	gB = *(*int32)(unsafe.Add(a, uint32(c+316)))
	cX = dR + gB
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(cX+4))))
	if gC == 1 {
		goto bT
	}
	dS = aJ
bU:
	dT = c + 320
	dU = bT - 1
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	dV = dT
	dW = dU
	dX = dS
	dY = dR
	dZ = cX
	goto E
bT:
	cY = c + 328
	lt = *(*int64)(unsafe.Add(a, uint32(cY)))
	lu = int64(*(*uint32)(unsafe.Add(a, uint32(cX))))
	*(*int64)(unsafe.Add(a, uint32(cY))) = lt & base.I64_rotl(int64(-2), lu)
	dS = cY
	goto bU
G:
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = 0
	bU = base.B2i32(bD == 0)
	goto H
I:
	if bU != 0 {
		cq = bU
		bi = cZ
		bj = aK
		bk = aL
		bl = c0
		bm = aM
		bn = aN
		bo = af
		bp = aO
		bq = aP
		br = aQ
		bs = ag
		bt = ah
		bu = ai
		bv = aj
		bw = ak
		bx = al
		by = am
		bz = an
		bA = ao
		bB = ap
		bC = aq
		goto c
	}
	d1 = c + 196
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bV = base.B2i32(d2 != 15)
	bW = d2
	aR = d1
	goto J
K:
	d3 = gF
	goto L
M:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(i == 2) != 0 {
		goto bV
	}
bW:
	gI = m.G1
	if gI != 0 {
		goto bX
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	d4 = gJ
bY:
	aS = d4
	goto N
bV:
	m.StepsLeft = b - 1
	Fn9364(m, c)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		s = bV
		t = bW
		u = aK
		v = aL
		w = aR
		x = aM
		y = aN
		z = af
		A = aO
		B = aP
		C = aQ
		D = ag
		E = ah
		F = p
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		L = an
		N = ao
		O = ap
		P = aq
		Q = 2
		goto a
	}
	goto bW
bX:
	d4 = bW
	goto bY
O:
	d5 = base.B2i32(aS != 19)
	if aS != 19 {
		cq = d5
		bi = aS
		bj = aK
		bk = aL
		bl = aR
		bm = aM
		bn = aN
		bo = af
		bp = aO
		bq = aP
		br = aQ
		bs = ag
		bt = ah
		bu = ai
		bv = aj
		bw = ak
		bx = al
		by = am
		bz = an
		bA = ao
		bB = ap
		bC = aq
		goto c
	}
	c1 = d5
	goto P
Q:
	m.StepsLeft = b - 1
	Fn9364(m, c)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		s = c1
		t = aS
		u = aK
		v = aL
		w = aR
		x = aM
		y = aN
		z = af
		A = aO
		B = aP
		C = aQ
		D = ag
		E = ah
		F = p
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		L = an
		N = ao
		O = ap
		P = aq
		Q = 3
		goto a
	}
	goto R
S:
	d = c + 4
	j = c + 32
	e = c + 172
	k = c + 36
	q = c + 188
	g = c + 276
	l = c + 200
	n = c + 204
	o = c + 40
	r = c + 192
	R = c + 364
	S = c + 184
	T = c + 196
	U = c + 28
	V = c + 156
	goto T
V:
	gP = *(*int32)(unsafe.Add(a, uint32(T)))
	ax = gP - 41
	goto W
X:
	switch ax {
	case 0:
		ej = ax
		ek = aA
		el = aB
		goto ar
	default:
		ep = ax
		eq = aA
		c3 = aB
		goto az
	case 4:
	case 22:
		ee = ax
		ef = aA
		eg = aB
		goto ak
	case 28:
		bZ = ax
		b0 = aA
		b1 = aB
		goto aw
	case 30:
		d9 = ax
		ea = aA
		eb = aB
		goto ad
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	gR = *(*int32)(unsafe.Add(a, uint32(e)))
	d8 = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = d8 - d7
	aU = d7 - gR
	bc = d8
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn9220(m, d, g, aU, aT, 11)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		s = d
		t = aT
		u = j
		v = aU
		w = bc
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 4
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn9364(m, c)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		s = d
		t = aT
		u = j
		v = aU
		w = bc
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 5
		goto a
	}
	goto ac
ae:
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	gY = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = ed - ec
	aW = ec - gY
	bd = ed
	goto af
ag:
	m.StepsLeft = b - 1
	Fn9220(m, d, g, aW, aV, 13)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		s = d
		t = aV
		u = j
		v = aW
		w = bd
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 6
		goto a
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn9364(m, c)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		s = d
		t = aV
		u = j
		v = aW
		w = bd
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 7
		goto a
	}
	goto aj
al:
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	g5 = *(*int32)(unsafe.Add(a, uint32(e)))
	ei = *(*int32)(unsafe.Add(a, uint32(n)))
	aX = ei - eh
	aY = eh - g5
	be = ei
	goto am
an:
	m.StepsLeft = b - 1
	Fn9220(m, d, g, aY, aX, 12)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		s = d
		t = aX
		u = j
		v = aY
		w = be
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 8
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn9364(m, c)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		s = d
		t = aX
		u = j
		v = aY
		w = be
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 9
		goto a
	}
	goto aq
as:
	em = *(*int32)(unsafe.Add(a, uint32(l)))
	hc = *(*int32)(unsafe.Add(a, uint32(e)))
	en = *(*int32)(unsafe.Add(a, uint32(n)))
	bX = en - em
	bY = em - hc
	c2 = en
	goto at
au:
	eo = 10
	m.StepsLeft = b - 1
	Fn9220(m, d, g, bY, bX, eo)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		s = d
		t = bX
		u = j
		v = bY
		w = c2
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = eo
		goto a
	}
	goto av
ax:
	m.StepsLeft = b - 1
	Fn9364(m, c)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		s = d
		t = bZ
		u = j
		v = b0
		w = b1
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 11
		goto a
	}
	goto ay
aA:
	er = *(*int32)(unsafe.Add(a, uint32(r)))
	hj = *(*int32)(unsafe.Add(a, uint32(e)))
	b2 = er
	b3 = er - hj
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn9220(m, d, g, b3, 0, 35)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		s = d
		t = b2
		u = j
		v = b3
		w = c3
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 12
		goto a
	}
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	goto aF
aG:
	m.StepsLeft = b - 1
	ho = Fn9515(m, c, S)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		s = d
		t = aZ
		u = j
		v = a0
		w = a1
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ac
		N = V
		O = Y
		P = Z
		Q = 13
		goto a
	}
	ab = ho
	goto aH
aI:
	hr = *(*int32)(unsafe.Add(a, uint32(r)))
	es = *(*int32)(unsafe.Add(a, uint32(q)))
	hs = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = es
	c4 = base.B2i32(es != hs)
	ay = hr
	goto aJ
aK:
	if c4 != 0 {
		goto bZ
	}
	hu = *(*int32)(unsafe.Add(a, uint32(k)))
	if ay == hu {
		hv = *(*int32)(unsafe.Add(a, uint32(o)))
		bf = hv
		goto aQ
	}
bZ:
	b4 = ay - ar
	goto aL
aM:
	hx = m.G1
	if hx == 2 {
		goto b0
	}
	b6 = d
	c5 = R
	c6 = ar
	c7 = b4
b1:
	hG = m.G1
	hH = m.G1
	if hH == 2 {
		goto b2
	}
	et = 0
b3:
	if base.B2i32(hG == 0)|base.B2i32(et == 0) != 0 {
		goto b4
	}
	ev = b6
b5:
	hQ = m.G1
	if hQ == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h0 = m.G1
	if h0 == 1 {
		s = d
		t = ar
		u = j
		v = b4
		w = ay
		x = e
		y = k
		z = aa
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ab
		N = V
		O = Y
		P = Z
		Q = 14
		goto a
	}
	c8 = ew
	goto aN
b0:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 16
	hB = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(b5)))
	hD = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = hC
	c5 = hD
	c6 = hE
	c7 = hF
	goto b1
b7:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = eu
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = c7
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 16
	ew = 0
	goto f
b2:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	et = hN
	goto b3
b4:
	eu = 0
	m.StepsLeft = b - 1
	hO = Fn9214(m, b6, c5, c6, c7, eu)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		goto b7
	}
	ev = hO
	goto b5
b6:
	ew = ev
	goto f
aO:
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	goto aP
aR:
	b8 = aa
	goto aS
aT:
	if b8 != 0 {
		c9 = ar
		ez = b8
		goto aZ
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(e)))
	b9 = ay - ar
	ca = ar - h4
	goto aU
aV:
	ex = 1
	m.StepsLeft = b - 1
	Fn9357(m, c, bf, ca, b9, ex)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == ex {
		s = d
		t = b9
		u = j
		v = bf
		w = ay
		x = e
		y = k
		z = ca
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ab
		N = V
		O = Y
		P = Z
		Q = 15
		goto a
	}
	goto aW
aX:
	h8 = *(*int32)(unsafe.Add(a, uint32(j)))
	ey = h8
	goto aY
a0:
	ia = *(*int32)(unsafe.Add(a, uint32(U)))
	eA = ia + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(r)))
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	eC = eB - cb
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = eC
	ib = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = cb - ib
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	cc = base.B2i32(c9 != cb)
	a2 = eB
	aC = cb
	aD = eA
	ad = eC
	ae = ic
	goto a1
a2:
	if cc != 0 {
		eE = cc
		goto g
	}
	eD = *(*int32)(unsafe.Add(a, uint32(k)))
	ie = base.B2i32(a2 != eD)
	if a2 != eD {
		eE = ie
		goto g
	}
	ig = *(*int32)(unsafe.Add(a, uint32(o)))
	cg = ig
	goto a8
g:
	da = eE
	goto a3
a4:
	ii = m.G1
	if ii == 2 {
		goto b8
	}
	ce = d
	db = R
	dc = aC
	dd = ad
b9:
	ir = m.G1
	is = m.G1
	if is == 2 {
		goto ca
	}
	eF = 0
cb:
	if base.B2i32(ir == 0)|base.B2i32(eF == 0) != 0 {
		goto cc
	}
	eH = ce
cd:
	iB = m.G1
	if iB == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	iL = m.G1
	if iL == 1 {
		s = d
		t = da
		u = j
		v = a2
		w = aC
		x = e
		y = k
		z = aD
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ab
		N = V
		O = ad
		P = ae
		Q = 16
		goto a
	}
	de = eI
	goto a5
b8:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 16
	im = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(cd)))
	io = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ce = in
	db = io
	dc = ip
	dd = iq
	goto b9
cf:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = eG
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = dd
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 16
	eI = 0
	goto h
ca:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	eF = iy
	goto cb
cc:
	eG = 0
	m.StepsLeft = b - 1
	iz = Fn9214(m, ce, db, dc, dd, eG)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		goto cf
	}
	eH = iz
	goto cd
ce:
	eI = eH
	goto h
a6:
	*(*int32)(unsafe.Add(a, uint32(o))) = de
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	goto a7
a9:
	lv = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = lv
	ch = X + 8
	goto ba
bb:
	ci = 0
	iP = m.G1
	if iP == 2 {
		goto cg
	}
	df = cg
	eJ = ci
	cj = ae
	dg = aD
	dh = ch
	di = ci
ch:
	i0 = m.G1
	if i0 == 2 {
		goto ci
	}
	eK = ci
cj:
	i7 = m.G1
	if i7 == 0 {
		goto ck
	}
	aE = eJ
	eM = ci
cl:
	i8 = m.G1
	if i8 == 0 {
		goto cm
	}
cn:
	ja = m.G1
	eP = 0
	if base.B2i32(ja == eP)|base.B2i32(eK == eP) != 0 {
		goto co
	}
	eQ = aE
cp:
	aF = eQ
cq:
	jd = m.G1
	if jd == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	jo = m.G1
	if jo == 1 {
		s = d
		t = cg
		u = j
		v = ch
		w = aC
		x = e
		y = k
		z = aD
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ab
		N = V
		O = ad
		P = ae
		Q = 17
		goto a
	}
	as = eR
	goto bc
cg:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 24
	iT = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(a3)))
	iV = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	iY = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	df = iZ
	eJ = iX
	cj = iU
	dg = iY
	dh = iW
	di = iV
	goto ch
cs:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = 0
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cj
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = df
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = aE
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 24
	eR = 0
	goto i
ci:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	eK = i6
	goto cj
ck:
	eL = *(*int32)(unsafe.Add(a, uint32(cj)))
	aE = eL
	eM = base.B2i32(eL == 0)
	goto cl
cm:
	if eM != 0 {
		goto j
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	dj = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	eN = i9 - dj
	eO = aE + dj
	ck = (-12 - eO) & 3
	if uint32(eN) < uint32(ck) {
		goto j
	}
	if !(uint32(eN-ck) < 20) {
		*(*int32)(unsafe.Add(a, uint32(aE+8))) = ck + dj + 20
		aF = ck + (eO + 12)
		goto cq
	}
j:
	goto cn
co:
	m.StepsLeft = b - 1
	jb = Fn9175(m, cj, 20, 4)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto cs
	}
	eQ = jb
	goto cp
cr:
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = df
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = dg
	*(*uint16)(unsafe.Add(a, uint32(aF)+2)) = uint16(di)
	je = 13
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(je)
	lw = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = lw
	eR = aF
	goto i
bd:
	cl = ch
	goto be
bf:
	if cl != 0 {
		e2 = cl
		dp = aC
		goto bo
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	bg = eS - 92
	cm = eS
	goto bg
bh:
	switch bg {
	case 0, 21, 22, 35, 36, 39:
		dn = bg
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 37, 38:
		eT = bg
		goto ct
	default:
	}
	dk = cm - 13
	switch dk {
	case 0, 2:
		dn = dk
		goto d
	default:
		eT = dk
	}
ct:
	dl = eT
	goto bi
bj:
	eU = 0
	jt = m.G1
	if jt == 2 {
		goto cu
	}
	eV = eU
cv:
	jA = m.G1
	if jA == 2 {
		goto cw
	}
	eW = eU
cx:
	jH = m.G1
	if jH == 0 {
		goto cy
	}
	dm = eV
cz:
	jJ = m.G1
	eX = 0
	if base.B2i32(jJ == eX)|base.B2i32(eW == eX) != 0 {
		goto cA
	}
cB:
	jM = m.G1
	if jM == 0 {
		goto cC
	}
cD:
	jX = m.G1
	if jX == 1 {
		s = d
		t = as
		u = j
		v = dl
		w = cm
		x = e
		y = k
		z = aD
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ab
		N = V
		O = ad
		P = ae
		Q = 18
		goto a
	}
	goto bk
cu:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	eV = jz
	goto cv
cE:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = 0
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	eY = 4
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + eY
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = dm
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + eY
	goto cD
cw:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	eW = jG
	goto cx
cy:
	jI = m.G0
	a5 = jI - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = 2256
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = 16826722
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = 16908479
	*(*int32)(unsafe.Add(a, uint32(a5))) = 16930572
	dm = a5
	goto cz
cA:
	m.StepsLeft = b - 1
	jK = Fn9802(m, 18692752, 17010676, dm)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		goto cE
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	do = as + 2
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(do))))
	eZ = j0 | 4
	*(*uint16)(unsafe.Add(a, uint32(do))) = uint16(eZ)
	e0 = eZ
	e1 = do
	goto bn
bp:
	dq = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if dq == -1 {
		cs = d
		ct = as
		cu = j
		cv = dq
		cw = dp
		cx = e
		cy = k
		cz = aD
		cA = q
		cB = g
		cC = l
		cD = n
		cE = o
		cF = p
		cG = r
		cH = R
		cI = S
		cJ = T
		cK = U
		cL = ab
		cM = V
		cN = ad
		cO = ae
		goto e
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	cn = dq
	az = e3
	aG = base.B2i32(e3&31 == 0)
	goto bq
br:
	if aG != 0 {
		co = X + 16
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = as
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = az + 4
	e4 = cn + 1
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = e4
	e5 = e4
	bh = cn
	goto bv
bt:
	m.StepsLeft = b - 1
	Fn9249(m, V, co, as)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		s = d
		t = as
		u = j
		v = co
		w = az
		x = e
		y = k
		z = aG
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ab
		N = V
		O = ad
		P = ae
		Q = 19
		goto a
	}
	goto bu
bw:
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	e7 = base.B2i32(e6 != 3)
	if e6 != 3 {
		cq = d
		bi = e7
		bj = j
		bk = bh
		bl = az
		bm = e
		bn = k
		bo = aG
		bp = q
		bq = g
		br = l
		bs = n
		bt = o
		bu = r
		bv = R
		bw = S
		bx = T
		by = U
		bz = ab
		bA = V
		bB = ad
		bC = ae
		goto c
	}
	cp = e7
	goto bx
by:
	m.StepsLeft = b - 1
	Fn9364(m, c)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		s = d
		t = cp
		u = j
		v = bh
		w = az
		x = e
		y = k
		z = aG
		A = q
		B = g
		C = l
		D = n
		E = o
		F = p
		G = r
		H = R
		I = S
		J = T
		K = U
		L = ab
		N = V
		O = ad
		P = ae
		Q = 20
		goto a
	}
	goto bz
bA:
	cr = cq
	goto bB
bC:
	m.StepsLeft = b - 1
	kb = Fn9507(m, c, p, bD, cr)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		s = cr
		t = bi
		u = bj
		v = bk
		w = bl
		x = bm
		y = bn
		z = bo
		A = bp
		B = bq
		C = br
		D = bs
		E = bt
		F = p
		G = bu
		H = bv
		I = bw
		J = bx
		K = by
		L = bz
		N = bA
		O = bB
		P = bC
		Q = 21
		goto a
	}
	dr = kb
	goto bD
bE:
	m.G0 = X + 32
	m.StepsLeft = b
	return dr
bF:
	e8 = 0
	kf = m.G1
	if kf == 2 {
		goto cF
	}
	e9 = e8
cG:
	km = m.G1
	if km == 2 {
		goto cH
	}
	fa = e8
cI:
	kt = m.G1
	if kt == 0 {
		goto cJ
	}
	ds = e9
cK:
	kv = m.G1
	fb = 0
	if base.B2i32(kv == fb)|base.B2i32(fa == fb) != 0 {
		goto cL
	}
cM:
	ky = m.G1
	if ky == 0 {
		goto cN
	}
cO:
	kJ = m.G1
	if kJ == 1 {
		s = cs
		t = ct
		u = cu
		v = cv
		w = cw
		x = cx
		y = cy
		z = cz
		A = cA
		B = cB
		C = cC
		D = cD
		E = cE
		F = cF
		G = cG
		H = cH
		I = cI
		J = cJ
		K = cK
		L = cL
		N = cM
		O = cN
		P = cO
		Q = 22
		goto a
	}
	goto bG
cF:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 4
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	e9 = kl
	goto cG
cP:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = 0
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	fd = 4
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + fd
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = ds
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + fd
	goto cO
cH:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	fa = ks
	goto cI
cJ:
	ku = *(*int32)(unsafe.Add(a, _consts[84]))
	ds = ku
	goto cK
cL:
	fc = 1
	m.StepsLeft = b - 1
	kw = Fn9807(m, 17001842, 33, fc, ds)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == fc {
		goto cP
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	fB = 0
	kM = m.G1
	if kM == 2 {
		goto cQ
	}
	fC = fB
cR:
	kT = m.G1
	if kT == 2 {
		goto cS
	}
	fD = fB
cT:
	k0 = m.G1
	if k0 == 0 {
		goto cU
	}
	dt = fC
cV:
	k2 = m.G1
	fE = 0
	if base.B2i32(k2 == fE)|base.B2i32(fD == fE) != 0 {
		goto cW
	}
cX:
	k5 = m.G1
	if k5 == 0 {
		goto cY
	}
cZ:
	lg = m.G1
	if lg == 1 {
		s = fe
		t = ff
		u = fg
		v = fh
		w = fi
		x = fj
		y = fk
		z = fl
		A = fm
		B = fn
		C = fo
		D = fp
		E = fq
		F = fr
		G = fs
		H = ft
		I = fu
		J = fv
		K = fw
		L = fx
		N = fy
		O = fz
		P = fA
		Q = 23
		goto a
	}
	goto bK
cQ:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	fC = kS
	goto cR
c0:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = 0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	fF = 4
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + fF
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = dt
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + fF
	goto cZ
cS:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	fD = kZ
	goto cT
cU:
	k1 = m.G0
	a6 = k1 - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = 8071
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = 16832832
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 16908479
	*(*int32)(unsafe.Add(a, uint32(a6))) = 16950635
	dt = a6
	goto cV
cW:
	m.StepsLeft = b - 1
	k3 = Fn9802(m, 18692752, 17010676, dt)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		goto c0
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	base.Wasm_trap_unreachable()
	for {
	}
}
