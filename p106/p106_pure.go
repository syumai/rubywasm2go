package p106

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p96"
	"math"
	"unsafe"
)

func Fn346(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a4, a5, a6, a7, a8, v, a9, ba, bb, bc, bd, be, f, aG, C int32
	var D, j, E, bf, bg, bh, bi, bj, bk, bl, i, bm, w, bn, bo, aH int32
	var aI, V, an, W, bp, F, aJ, ao, ap, aq, bq, aK, br, bs, ar, as int32
	var bt, aL, bu, at, bv, bw, X, Y, d, bx, au, by, bz, bA, bB, bC int32
	var G, bD, bE, bF, bG, bH, av, aw, Z, aM, aN, bI, bJ, bK, bL, bM int32
	var bN, bO, aO, bP, bQ, ax, aP, bR, bS, bT, ay, az, bU, aQ, bV, bW int32
	var aR, bX, bY, bZ, b0, b1, b2, b3, H, b4, b5, b6, aS, aT, b7, c int32
	var b8, aU, e, aa, k, x, b9, ca, l, cb, aV, aW, aA, ab, ac, cc int32
	var ad, aB, aC, cd, ce, cf, aX, cg, ch, ae, aY, y, I, ci, cj, g int32
	var ck, aZ, a0, aD, af, ag, cl, ah, aE, aF, cm, cn, co, a1, cp, cq int32
	var h, cr, z, J, K, L, N, O, cs, ct, cu, P, Q, A, R, S int32
	var T, cv, cw, cx, ai, aj, U, ak, al, am, cy, cz, cA, n, o, p int32
	var q, r, s, t, cB, cC, cD, cE, cF, cG, B, cH, cI, cJ int32
	var cK, cL, cM, a2, cN, cO, cP, a3 int64
	u = 0
	a4 = m.G1
	if a4 == 2 {
		goto f
	}
	f = l0
	aG = u
	C = u
	D = u
	j = u
	E = u
g:
	bf = m.G1
	if bf == 2 {
		goto h
	}
	i = u
i:
	bm = m.G1
	if bm != 0 {
		goto j
	}
	w = base.B2i32(f == 0)
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	V = w
	an = C
	W = D
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ap = an
	aq = E
o:
	bq = m.G1
	aK = 0
	if base.B2i32(bq == aK)|base.B2i32(i == aK) != 0 {
		goto p
	}
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	ar = ap
	as = aq
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	X = f
	Y = V
	d = W
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	c = ar
w:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
	e = X
	aa = Y
	k = j
	x = as
y:
	b9 = m.G1
	if b9 == 0 {
		goto z
	}
	aA = aa
	ab = k
	ac = x
A:
	cc = m.G1
	if cc == 0 {
		goto B
	}
	aC = aA
C:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
E:
	cf = m.G1
	if cf == 0 {
		goto F
	}
	aX = aC
G:
	cg = m.G1
	if cg == 0 {
		goto H
	}
	aY = aX
	y = ab
	I = ac
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	aD = aY
	af = y
	ag = I
K:
	cl = m.G1
	if cl == 0 {
		goto L
	}
	aF = aD
M:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
O:
	co = m.G1
	if co == 0 {
		goto P
	}
	a1 = aF
Q:
	cp = m.G1
	if cp == 0 {
		goto R
	}
	z = e
	J = a1
	K = c
	L = d
	N = af
	O = ag
b:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 4) != 0 {
		goto S
	}
T:
	cu = m.G1
	if cu == 0 {
		goto U
	}
	P = z
	Q = J
	A = K
	R = L
	S = N
	T = O
c:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
W:
	cx = m.G1
	if cx == 0 {
		goto X
	}
	ai = P
	aj = Q
	U = A
	ak = R
	al = S
	am = T
d:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
Z:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+20))
	be = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = a9
	aG = be
	C = ba
	D = bb
	j = bc
	E = bd
	goto g
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = t
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = s
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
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
	i = bl
	goto i
j:
	w = aG
	goto k
l:
	if w != 0 {
		z = f
		J = w
		K = C
		L = D
		N = j
		O = E
		goto b
	}
	if f&3 != 0 {
		z = f
		J = w
		K = C
		L = D
		N = j
		O = E
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo&31 != 12 {
		z = f
		J = w
		K = C
		L = D
		N = j
		O = E
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = aH & -2
	V = aH
	an = aI
	W = aI
	goto m
n:
	F = an
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = base.B2i32(F == 17201076)
	if F == 17201076 {
		ar = F
		as = aJ
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if ao != 0 {
		F = ao
		goto ab
	}
	ap = ao
	aq = aJ
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, W, 17201076)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		n = f
		o = V
		p = ap
		q = W
		r = j
		s = aq
		t = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aL = f + 20
	if V&1 == 0 {
		goto ac
	}
	at = aL
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(at)))
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	X = bw
	Y = bv
	d = at
	goto u
ac:
	bu = *(*int32)(unsafe.Add(a, uint32(aL)))
	at = bu
	goto ad
v:
	au = 0
	by = m.G1
	if by == 2 {
		goto ae
	}
	av = X
	aw = 36
	Z = 17201076
	aM = au
	aN = au
af:
	bI = m.G1
	if bI == 2 {
		goto ag
	}
	aO = au
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
	ay = aM
	az = aN
aj:
	bU = m.G1
	aQ = 0
	if base.B2i32(bU == aQ)|base.B2i32(aO == aQ) != 0 {
		goto ak
	}
	aR = Z
al:
	bX = m.G1
	if bX == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = 1
	b7 = m.G1
	if b7 == aT {
		n = X
		o = Y
		p = ar
		q = d
		r = j
		s = as
		t = aT
		goto a
	}
	c = aS
	goto w
ae:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(G)+16))
	av = bD
	aw = bE
	Z = bF
	aM = bH
	aN = bG
	goto af
an:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ay
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 20
	aS = 0
	goto e
ag:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aO = bO
	goto ah
ai:
	bQ = m.G0
	ax = bQ - 16
	m.G0 = ax
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = aP
	bR = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+328)))
	ay = bT
	az = ax
	goto aj
ak:
	m.StepsLeft = b - 1
	bV = Fn4474(m, ay, av, aw, Z)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto an
	}
	aR = bV
	goto al
am:
	m.G0 = az + 16
	aS = aR
	goto e
x:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = c + 20
	aa = Y & 128
	k = aU & 1
	x = aU
	goto y
z:
	if aa != 0 {
		aY = aa
		y = k
		I = x
		goto I
	}
	if k == 0 {
		goto ao
	}
	l = e
ap:
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(l))) = 1
	if c == 0 {
		P = e
		Q = l
		A = c
		R = d
		S = k
		T = x
		goto c
	}
	if c&3 != 0 {
		P = e
		Q = l
		A = c
		R = d
		S = k
		T = x
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb&31 != 12 {
		P = e
		Q = l
		A = c
		R = d
		S = k
		T = x
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = aV & -2
	aA = aW
	ab = aV
	ac = aW
	goto A
ao:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	l = ca
	goto ap
B:
	ad = aA
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 17201076 {
		aX = ad
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if aB != 0 {
		ad = aB
		goto aq
	}
	aC = aB
	goto C
D:
	m.StepsLeft = b - 1
	Fn4019(m, ac, 17201076)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = e
		o = aC
		p = c
		q = d
		r = ab
		s = ac
		t = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if ab&1 == 0 {
		goto ar
	}
	ae = e
as:
	cK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = cM
	m.StepsLeft = b
	return c
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = ch
	goto as
J:
	if y == 0 {
		goto at
	}
	g = e
au:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 5335732447000657921
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a2
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(g))) = 131
	if c == 0 {
		ai = e
		aj = g
		U = c
		ak = d
		al = y
		am = I
		goto d
	}
	if c&3 != 0 {
		ai = e
		aj = g
		U = c
		ak = d
		al = y
		am = I
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if ck&31 != 12 {
		ai = e
		aj = g
		U = c
		ak = d
		al = y
		am = I
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = aZ & -2
	aD = a0
	af = aZ
	ag = a0
	goto K
at:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	g = cj
	goto au
L:
	ah = aD
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 17201076 {
		a1 = ah
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	if aE != 0 {
		ah = aE
		goto av
	}
	aF = aE
	goto M
N:
	m.StepsLeft = b - 1
	Fn4019(m, ag, 17201076)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		n = e
		o = aF
		p = c
		q = d
		r = af
		s = ag
		t = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if af&1 == 0 {
		goto aw
	}
	h = e
ax:
	cN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cP
	a3 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h))) = a3
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(h))) = base.I32_wrap_i64(a3) | 10
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cr & 66977792
	m.StepsLeft = b
	return c
aw:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	h = cq
	goto ax
S:
	m.StepsLeft = b - 1
	Fn4020(m, z, 16871513)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		n = z
		o = J
		p = K
		q = L
		r = N
		s = O
		t = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn4020(m, A, 16871513)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		n = P
		o = Q
		p = A
		q = R
		r = S
		s = T
		t = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn4020(m, U, 16871513)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		n = ai
		o = aj
		p = U
		q = ak
		r = al
		s = am
		t = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn423(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, eM, eN, eO, eP, eQ, z, eR, eS, eT, eU, eV, eW, eX, eY, s int32
	var ax, cS, bW, cT, aN, ay, Q, eZ, e0, e1, e2, e3, e4, e5, g, e6 int32
	var cU, cV, bX, az, e7, cW, bY, e8, e9, fa, fb, fc, aO, fd, fe, ff int32
	var fg, u, c, cX, cY, fh, fi, fj, fk, fl, fm, fn, bZ, fo, cZ, R int32
	var D, fp, fq, b0, b1, S, fr, c0, c1, b2, c2, fs, b3, ft, b4, b5 int32
	var fu, fv, aP, aQ, b6, aR, fw, c3, fx, fy, c4, T, U, E, V, fz int32
	var c5, c6, c7, c8, fA, fB, b7, fC, c9, fD, fE, da, db, dc, dd, de int32
	var fF, fG, fH, fI, fJ, fK, aS, fL, fM, fN, df, fO, v, fP, F, fQ int32
	var dg, b8, fR, fS, fT, fU, fV, aT, fW, fX, fY, fZ, w, d, dh, di int32
	var f0, f1, f2, f3, f4, f5, f6, b9, f7, dj, W, G, f8, f9, ca, cb int32
	var X, ga, dk, dl, cc, dm, gb, cd, gc, ce, cf, gd, ge, aU, aV, cg int32
	var aW, gf, dn, gg, gh, do, Y, Z, H, aa, gi, dp, dq, dr, ds, gj int32
	var gk, ch, gl, dt, gm, gn, du, dv, dw, dx, dy, gp, gq, gr, gs, gt int32
	var gu, aX, gv, gw, gx, dz, dA, gy, h, gz, ci, gA, gB, gC, gD, gE int32
	var aY, gF, gG, gH, gI, x, e, dB, dC, gJ, gK, gL, gM, gN, gO, gP int32
	var cj, gQ, dD, ab, I, gR, gS, ck, cl, ac, gT, dE, dF, cm, dG, gU int32
	var cn, gV, co, cp, gW, gX, aZ, a0, cq, a1, gY, dH, gZ, g0, dI, ad int32
	var ae, J, af, g1, dJ, dK, dL, dM, g2, g3, cr, g4, dN, g5, g6, dO int32
	var dP, dQ, dR, dS, g7, g8, g9, ha, hb, hc, a2, hd, he, hf, dT, hg int32
	var q, hh, cs, hi, hj, hk, hl, hm, a3, hn, ho, hp, hq, y, f, dU int32
	var dV, hr, hs, ht, hu, hv, hw, hx, ct, hy, dW, ag, K, hz, hA, cu int32
	var cv, ah, hB, dX, dY, cw, dZ, hC, cx, hD, cy, cz, hE, hF, a4, a5 int32
	var cA, a6, hG, d0, hH, hI, d1, ai, aj, L, ak, hJ, d2, d3, d4, d5 int32
	var hK, hL, cB, hM, d6, hN, hO, d7, d8, d9, ea, eb, hP, hQ, hR, hS int32
	var hT, hU, a7, hV, hW, hX, ec, hY, r, hZ, h0, h1, ed, h2, al, h3 int32
	var am, aA, h4, ee, h5, ef, h6, h7, cC, h8, cD, h9, ia, A, ib, aB int32
	var ic, id, ie, ig, ih, an, ii, ij, ik, il, im, in, cE, ao, a8, eg int32
	var a9, ba, io, ip, iq, ir, is, it, iu, aC, iv, iw, bb, bc, N, ix int32
	var eh, iy, iz, ei, iA, iB, bd, iC, ej, iD, iE, cF, ek, iF, iG, el int32
	var em, iH, be, bf, bg, iI, iJ, iK, aD, iL, cG, iM, iN, bh, iO, iP int32
	var iQ, bi, iR, en, bj, bk, bl, bm, bn, iS, iT, iU, iV, iW, iX, ap int32
	var iY, iZ, i0, eo, i1, t, i2, i3, ep, i4, i5, bo, i6, i7, i8, eq int32
	var i9, ja, aE, jb, er, jc, jd, je, cH, jf, cI, jg, jh, aF, ji, aG int32
	var jj, jk, jl, jm, jn, aq, jo, jp, jq, jr, js, jt, cJ, ar, bp, es int32
	var bq, br, ju, jv, jw, jx, jy, jz, jA, aH, jB, jC, bs, bt, O, jD int32
	var et, jE, jF, eu, jG, jH, bu, jI, ev, jJ, jK, cK, ew, jL, jM, ex int32
	var ey, jN, bv, bw, bx, jO, jP, jQ, aI, jR, cL, jS, jT, by, jU, jV int32
	var jW, bz, jX, ez, bA, bB, bC, bD, bE, jY, jZ, j0, j1, j2, j3, as int32
	var j4, j5, j6, eA, j7, at, j8, j9, ka, eB, kb, kc, aJ, kd, eC, ke int32
	var kf, kg, cM, kh, cN, ki, kj, bF, kk, aK, kl, km, kn, ko, kp, au int32
	var kq, kr, ks, kt, ku, kv, cO, av, bG, eD, bH, bI, kw, kx, ky, kz int32
	var kA, kB, kC, aL, kD, kE, bJ, bK, P, kF, eE, kG, kH, eF, kI, kJ int32
	var bL, kK, eG, kL, kM, cP, eH, kN, kO, eI, eJ, kP, bM, bN, bO, kQ int32
	var kR, kS, aM, kT, cQ, kU, kV, bP, kW, kX, kY, bQ, kZ, eK, bR, bS int32
	var bT, bU, bV, k0, k1, k2, k3, k4, k5, aw, k6, k7, k8, eL, k9, cR int32
	var la, lb, lc, ld, i, j, k, l, n, o, p, le, lf, lg, lh, li int32
	var lj, B, lk, ll, lm int32
	_ = lb
	C = 0
	eM = m.G1
	if eM == 2 {
		goto x
	}
	s = l0
	ax = l1
	cS = C
	bW = C
	cT = C
	aN = C
	ay = C
	Q = C
y:
	eZ = m.G1
	if eZ == 2 {
		goto z
	}
	g = C
A:
	e6 = m.G1
	if e6 == 0 {
		goto B
	}
	bX = cS
	az = cT
C:
	e7 = m.G1
	cW = 0
	if base.B2i32(e7 == cW)|base.B2i32(g == cW) != 0 {
		goto D
	}
	v = bW
E:
	fP = m.G1
	if fP != 0 {
		goto F
	}
	F = v + 16
G:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	h = aN
I:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	q = ay
K:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	r = Q
M:
	hZ = m.G1
	if hZ == 0 {
		goto N
	}
	am = s
	aA = F
O:
	h4 = m.G1
	if aA != 0 {
		goto P
	}
	ee = 1
Q:
	if ee != 0 {
		goto R
	}
	cD = aA
S:
	h9 = m.G1
	if h9 == 0 {
		goto T
	}
	A = cD
U:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	t = v
W:
	i2 = m.G1
	if i2 == 0 {
		goto X
	}
Y:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	bo = am
aa:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
	eq = bo
ac:
	i9 = m.G1
	if i9 == 0 {
		goto ad
	}
	aE = eq
ae:
	jb = m.G1
	if aE != 0 {
		goto af
	}
	er = 1
ag:
	if er != 0 {
		goto ah
	}
	cI = aE
ai:
	jg = m.G1
	if jg == 0 {
		goto aj
	}
	aF = cI
ak:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
	at = A
am:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(g == 10) != 0 {
		goto an
	}
	eB = aF
ao:
	kb = m.G1
	if kb == 0 {
		goto ap
	}
	aJ = eB
aq:
	kd = m.G1
	if aJ != 0 {
		goto ar
	}
	eC = 1
as:
	if eC != 0 {
		goto at
	}
	cN = aJ
au:
	ki = m.G1
	if ki == 0 {
		goto av
	}
	bF = cN
aw:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(g == 12) != 0 {
		goto ax
	}
	cR = at
ay:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(g == 13) != 0 {
		goto az
	}
aA:
	ld = m.G1
	if ld == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 32
	eQ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(z)))
	eS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(z)+24))
	eX = *(*int32)(unsafe.Add(a, uint32(z)+28))
	eY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	s = eR
	ax = eY
	cS = eS
	bW = eT
	cT = eU
	aN = eV
	ay = eW
	Q = eX
	goto y
a:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = p
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = o
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 32
	m.StepsLeft = b
	return 0
z:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	g = e5
	goto A
B:
	cU = m.G0
	cV = cU - 16
	m.G0 = cV
	bX = cU
	az = cV
	goto C
D:
	bY = 0
	e8 = m.G1
	if e8 == 2 {
		goto aC
	}
	u = 1
	c = s
	cX = bY
	cY = bY
aD:
	fh = m.G1
	if fh == 2 {
		goto aE
	}
	bZ = bY
aF:
	fo = m.G1
	if fo == 0 {
		goto aG
	}
	R = cX
	D = cY
aH:
	fp = m.G1
	if fp == 0 {
		goto aI
	}
	aP = u
	aQ = c
	b6 = R
	aR = D
aJ:
	fw = m.G1
	c3 = 0
	if base.B2i32(fw == c3)|base.B2i32(bZ == c3) != 0 {
		goto aK
	}
	c4 = b6
aL:
	T = aP
	U = aQ
	E = c4
	V = aR
b:
	fz = m.G1
	if fz == 0 {
		goto aM
	}
	c5 = T
	c6 = U
	c7 = E
	c8 = V
aN:
	fA = m.G1
	if fA == 0 {
		goto aO
	}
	b7 = c5
aP:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(bZ == 1) != 0 {
		goto aQ
	}
aR:
	fE = m.G1
	if fE == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fO = m.G1
	if fO == 1 {
		i = s
		j = bX
		k = bW
		l = aN
		n = ay
		o = Q
		p = 0
		goto a
	}
	v = df
	goto E
aC:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 16
	fc = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(aO)))
	fe = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	u = fd
	c = fg
	cX = fe
	cY = ff
	goto aD
k:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = de
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = da
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dd
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 16
	df = 0
	goto j
aE:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bZ = fn
	goto aF
aG:
	cZ = 2
	R = cZ
	D = base.B2i32(c == cZ)
	goto aH
aI:
	if D != 0 {
		T = u
		U = c
		E = R
		V = D
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if fq == 0 {
		c5 = u
		c6 = c
		c7 = R
		c8 = D
		goto aN
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if b0 <= u {
		T = u
		U = c
		E = R
		V = D
		goto b
	}
	if u < 0 {
		goto aT
	}
	S = u
aU:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fr&32 == 0 {
		goto aV
	}
	c2 = 2
	fs = *(*int32)(unsafe.Add(a, uint32(c+44)))
	b3 = *(*int32)(unsafe.Add(a, uint32(fs+S<<(uint(c2)%32))))
	if b3 == -1 {
		T = S
		U = c
		E = c2
		V = b3
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c+48)))
	b4 = b3
	b5 = ft
aW:
	fu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fv = *(*int32)(unsafe.Add(a, uint32(b5+S<<2)))
	aP = fv - b4
	aQ = fu
	b6 = b5
	aR = b4
	goto aJ
aT:
	b1 = u + b0
	if b1 <= 0 {
		T = b1
		U = c
		E = R
		V = D
		goto b
	}
	S = b1
	goto aU
aV:
	c0 = 2
	c1 = c + 36
	b2 = *(*int32)(unsafe.Add(a, uint32(c1+S<<(uint(c0)%32))))
	if b2 == -1 {
		T = S
		U = c
		E = c0
		V = b2
		goto b
	}
	b4 = b2
	b5 = c1 + b0<<2
	goto aW
aK:
	m.StepsLeft = b - 1
	fx = Fn7621(m, aQ, aR, aP)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		da = aP
		db = aQ
		dc = b6
		dd = aR
		de = 0
		goto k
	}
	c4 = fx
	goto aL
aM:
	df = E
	goto j
aO:
	fB = *(*int32)(unsafe.Add(a, _consts[2]))
	b7 = fB
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn3993(m, b7, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	fD = m.G1
	if fD == c9 {
		da = b7
		db = c6
		dc = c7
		dd = c8
		de = c9
		goto k
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	F = bX
	goto G
H:
	dg = 2
	b8 = 0
	fR = m.G1
	if fR == dg {
		goto aX
	}
	w = dg
	d = s
	dh = b8
	di = b8
aY:
	f0 = m.G1
	if f0 == 2 {
		goto aZ
	}
	b9 = b8
a0:
	f7 = m.G1
	if f7 == 0 {
		goto a1
	}
	W = dh
	G = di
a2:
	f8 = m.G1
	if f8 == 0 {
		goto a3
	}
	aU = w
	aV = d
	cg = W
	aW = G
a4:
	gf = m.G1
	dn = 0
	if base.B2i32(gf == dn)|base.B2i32(b9 == dn) != 0 {
		goto a5
	}
	do = cg
a6:
	Y = aU
	Z = aV
	H = do
	aa = aW
c:
	gi = m.G1
	if gi == 0 {
		goto a7
	}
	dp = Y
	dq = Z
	dr = H
	ds = aa
a8:
	gj = m.G1
	if gj == 0 {
		goto a9
	}
	ch = dp
ba:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(b9 == 1) != 0 {
		goto bb
	}
bc:
	gn = m.G1
	if gn == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dA = 1
	gy = m.G1
	if gy == dA {
		i = s
		j = F
		k = v
		l = aN
		n = ay
		o = Q
		p = dA
		goto a
	}
	h = dz
	goto I
aX:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 16
	fV = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(aT)))
	fX = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	w = fW
	d = fZ
	dh = fX
	di = fY
	goto aY
m:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = dy
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = du
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = dx
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	dz = 0
	goto l
aZ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	b9 = f6
	goto a0
a1:
	dj = 2
	W = dj
	G = base.B2i32(d == dj)
	goto a2
a3:
	if G != 0 {
		Y = w
		Z = d
		H = W
		aa = G
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if f9 == 0 {
		dp = w
		dq = d
		dr = W
		ds = G
		goto a8
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if ca <= w {
		Y = w
		Z = d
		H = W
		aa = G
		goto c
	}
	if w < 0 {
		goto be
	}
	X = w
bf:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ga&32 == 0 {
		goto bg
	}
	dm = 2
	gb = *(*int32)(unsafe.Add(a, uint32(d+44)))
	cd = *(*int32)(unsafe.Add(a, uint32(gb+X<<(uint(dm)%32))))
	if cd == -1 {
		Y = X
		Z = d
		H = dm
		aa = cd
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(d+48)))
	ce = cd
	cf = gc
bh:
	gd = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ge = *(*int32)(unsafe.Add(a, uint32(cf+X<<2)))
	aU = ge - ce
	aV = gd
	cg = cf
	aW = ce
	goto a4
be:
	cb = w + ca
	if cb <= 0 {
		Y = cb
		Z = d
		H = W
		aa = G
		goto c
	}
	X = cb
	goto bf
bg:
	dk = 2
	dl = d + 36
	cc = *(*int32)(unsafe.Add(a, uint32(dl+X<<(uint(dk)%32))))
	if cc == -1 {
		Y = X
		Z = d
		H = dk
		aa = cc
		goto c
	}
	ce = cc
	cf = dl + ca<<2
	goto bh
a5:
	m.StepsLeft = b - 1
	gg = Fn7621(m, aV, aW, aU)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		du = aU
		dv = aV
		dw = cg
		dx = aW
		dy = 0
		goto m
	}
	do = gg
	goto a6
a7:
	dz = H
	goto l
a9:
	gk = *(*int32)(unsafe.Add(a, _consts[2]))
	ch = gk
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn3993(m, ch, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	dt = 1
	gm = m.G1
	if gm == dt {
		du = ch
		dv = dq
		dw = dr
		dx = ds
		dy = dt
		goto m
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ci = 0
	gA = m.G1
	if gA == 2 {
		goto bi
	}
	x = 3
	e = s
	dB = ci
	dC = ci
bj:
	gJ = m.G1
	if gJ == 2 {
		goto bk
	}
	cj = ci
bl:
	gQ = m.G1
	if gQ == 0 {
		goto bm
	}
	ab = dB
	I = dC
bn:
	gR = m.G1
	if gR == 0 {
		goto bo
	}
	aZ = x
	a0 = e
	cq = ab
	a1 = I
bp:
	gY = m.G1
	dH = 0
	if base.B2i32(gY == dH)|base.B2i32(cj == dH) != 0 {
		goto bq
	}
	dI = cq
br:
	ad = aZ
	ae = a0
	J = dI
	af = a1
d:
	g1 = m.G1
	if g1 == 0 {
		goto bs
	}
	dJ = ad
	dK = ae
	dL = J
	dM = af
bt:
	g2 = m.G1
	if g2 == 0 {
		goto bu
	}
	cr = dJ
bv:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(cj == 1) != 0 {
		goto bw
	}
bx:
	g6 = m.G1
	if g6 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hg = m.G1
	if hg == 1 {
		i = s
		j = F
		k = v
		l = h
		n = ay
		o = Q
		p = 2
		goto a
	}
	q = dT
	goto K
bi:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 16
	gE = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(aY)))
	gG = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	x = gF
	e = gI
	dB = gG
	dC = gH
	goto bj
o:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = dS
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = dO
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = dR
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 16
	dT = 0
	goto n
bk:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cj = gP
	goto bl
bm:
	dD = 2
	ab = dD
	I = base.B2i32(e == dD)
	goto bn
bo:
	if I != 0 {
		ad = x
		ae = e
		J = ab
		af = I
		goto d
	}
	gS = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if gS == 0 {
		dJ = x
		dK = e
		dL = ab
		dM = I
		goto bt
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if ck <= x {
		ad = x
		ae = e
		J = ab
		af = I
		goto d
	}
	if x < 0 {
		goto bz
	}
	ac = x
bA:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gT&32 == 0 {
		goto bB
	}
	dG = 2
	gU = *(*int32)(unsafe.Add(a, uint32(e+44)))
	cn = *(*int32)(unsafe.Add(a, uint32(gU+ac<<(uint(dG)%32))))
	if cn == -1 {
		ad = ac
		ae = e
		J = dG
		af = cn
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(e+48)))
	co = cn
	cp = gV
bC:
	gW = *(*int32)(unsafe.Add(a, uint32(e+12)))
	gX = *(*int32)(unsafe.Add(a, uint32(cp+ac<<2)))
	aZ = gX - co
	a0 = gW
	cq = cp
	a1 = co
	goto bp
bz:
	cl = x + ck
	if cl <= 0 {
		ad = cl
		ae = e
		J = ab
		af = I
		goto d
	}
	ac = cl
	goto bA
bB:
	dE = 2
	dF = e + 36
	cm = *(*int32)(unsafe.Add(a, uint32(dF+ac<<(uint(dE)%32))))
	if cm == -1 {
		ad = ac
		ae = e
		J = dE
		af = cm
		goto d
	}
	co = cm
	cp = dF + ck<<2
	goto bC
bq:
	m.StepsLeft = b - 1
	gZ = Fn7621(m, a0, a1, aZ)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		dO = aZ
		dP = a0
		dQ = cq
		dR = a1
		dS = 0
		goto o
	}
	dI = gZ
	goto br
bs:
	dT = J
	goto n
bu:
	g3 = *(*int32)(unsafe.Add(a, _consts[2]))
	cr = g3
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn3993(m, cr, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	dN = 1
	g5 = m.G1
	if g5 == dN {
		dO = cr
		dP = dK
		dQ = dL
		dR = dM
		dS = dN
		goto o
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cs = 0
	hi = m.G1
	if hi == 2 {
		goto bD
	}
	y = 4
	f = s
	dU = cs
	dV = cs
bE:
	hr = m.G1
	if hr == 2 {
		goto bF
	}
	ct = cs
bG:
	hy = m.G1
	if hy == 0 {
		goto bH
	}
	ag = dU
	K = dV
bI:
	hz = m.G1
	if hz == 0 {
		goto bJ
	}
	a4 = y
	a5 = f
	cA = ag
	a6 = K
bK:
	hG = m.G1
	d0 = 0
	if base.B2i32(hG == d0)|base.B2i32(ct == d0) != 0 {
		goto bL
	}
	d1 = cA
bM:
	ai = a4
	aj = a5
	L = d1
	ak = a6
e:
	hJ = m.G1
	if hJ == 0 {
		goto bN
	}
	d2 = ai
	d3 = aj
	d4 = L
	d5 = ak
bO:
	hK = m.G1
	if hK == 0 {
		goto bP
	}
	cB = d2
bQ:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(ct == 1) != 0 {
		goto bR
	}
bS:
	hO = m.G1
	if hO == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hY = m.G1
	if hY == 1 {
		i = s
		j = F
		k = v
		l = h
		n = q
		o = Q
		p = 3
		goto a
	}
	r = ec
	goto M
bD:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 16
	hm = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(a3)))
	ho = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	y = hn
	f = hq
	dU = ho
	dV = hp
	goto bE
q:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = eb
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d7
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ea
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 16
	ec = 0
	goto p
bF:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	ct = hx
	goto bG
bH:
	dW = 2
	ag = dW
	K = base.B2i32(f == dW)
	goto bI
bJ:
	if K != 0 {
		ai = y
		aj = f
		L = ag
		ak = K
		goto e
	}
	hA = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if hA == 0 {
		d2 = y
		d3 = f
		d4 = ag
		d5 = K
		goto bO
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if cu <= y {
		ai = y
		aj = f
		L = ag
		ak = K
		goto e
	}
	if y < 0 {
		goto bU
	}
	ah = y
bV:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if hB&32 == 0 {
		goto bW
	}
	dZ = 2
	hC = *(*int32)(unsafe.Add(a, uint32(f+44)))
	cx = *(*int32)(unsafe.Add(a, uint32(hC+ah<<(uint(dZ)%32))))
	if cx == -1 {
		ai = ah
		aj = f
		L = dZ
		ak = cx
		goto e
	}
	hD = *(*int32)(unsafe.Add(a, uint32(f+48)))
	cy = cx
	cz = hD
bX:
	hE = *(*int32)(unsafe.Add(a, uint32(f+12)))
	hF = *(*int32)(unsafe.Add(a, uint32(cz+ah<<2)))
	a4 = hF - cy
	a5 = hE
	cA = cz
	a6 = cy
	goto bK
bU:
	cv = y + cu
	if cv <= 0 {
		ai = cv
		aj = f
		L = ag
		ak = K
		goto e
	}
	ah = cv
	goto bV
bW:
	dX = 2
	dY = f + 36
	cw = *(*int32)(unsafe.Add(a, uint32(dY+ah<<(uint(dX)%32))))
	if cw == -1 {
		ai = ah
		aj = f
		L = dX
		ak = cw
		goto e
	}
	cy = cw
	cz = dY + cu<<2
	goto bX
bL:
	m.StepsLeft = b - 1
	hH = Fn7621(m, a5, a6, a4)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		d7 = a4
		d8 = a5
		d9 = cA
		ea = a6
		eb = 0
		goto q
	}
	d1 = hH
	goto bM
bN:
	ec = L
	goto p
bP:
	hL = *(*int32)(unsafe.Add(a, _consts[2]))
	cB = hL
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn3993(m, cB, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	d6 = 1
	hN = m.G1
	if hN == d6 {
		d7 = cB
		d8 = d3
		d9 = d4
		ea = d5
		eb = d6
		goto q
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if h0&32 != 0 {
		goto bY
	}
	ed = F
bZ:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	switch h2 - 72 {
	case 0, 32:
		goto b0
	default:
	case 5, 37:
		al = 3735
		goto f
	case 10, 42:
		goto b1
	case 11, 43:
		goto b2
	case 12, 44:
		goto b3
	}
	al = 1
f:
	h3 = *(*int32)(unsafe.Add(a, _consts[3]))
	am = al
	aA = h3
	goto O
b1:
	al = 4037
	goto f
b0:
	al = 3977
	goto f
b2:
	al = 3851
	goto f
b3:
	al = 3823
	goto f
bY:
	h1 = *(*int32)(unsafe.Add(a, uint32(F)))
	ed = h1
	goto bZ
P:
	ee = h4
	goto Q
R:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(g == 4) != 0 {
		goto b4
	}
	cC = aA
b5:
	h8 = m.G1
	if h8 == 0 {
		goto b6
	}
b7:
	cD = cC
	goto S
b4:
	ef = 4
	m.StepsLeft = b - 1
	h6 = Fn7939(m, 16832027, ef)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		i = am
		j = aA
		k = v
		l = h
		n = q
		o = r
		p = ef
		goto a
	}
	cC = h6
	goto b5
b6:
	*(*int32)(unsafe.Add(a, _consts[3])) = cC
	goto b7
T:
	m.StepsLeft = b - 1
	ia = Fn7945(m, cD)
	a = m.M
	b = m.StepsLeft
	A = ia
	goto U
V:
	aB = 0
	ic = m.G1
	if ic == 2 {
		goto b8
	}
	cE = h
	ao = 10
	a8 = aB
	eg = aB
	a9 = aB
	ba = aB
b9:
	io = m.G1
	if io == 2 {
		goto ca
	}
	aC = aB
cb:
	iv = m.G1
	if iv == 0 {
		goto cc
	}
	bc = cE
	N = eg
cd:
	ix = m.G1
	eh = 0
	if base.B2i32(ix == eh)|base.B2i32(aC == eh) != 0 {
		goto ce
	}
	ei = bc
cf:
	iA = m.G1
	if iA == 0 {
		goto cg
	}
	bd = ei
ch:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(aC == 1) != 0 {
		goto ci
	}
cj:
	iE = m.G1
	if iE == 0 {
		goto ck
	}
	be = bd
	bf = a9
	bg = ba
cl:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(aC == 2) != 0 {
		goto cm
	}
	aD = be
cn:
	iL = m.G1
	if iL != 0 {
		goto co
	}
	cG = base.B2i32(a8 == 0)
cp:
	iM = m.G1
	if iM == 0 {
		goto cq
	}
	bh = aD
cr:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(aC == 3) != 0 {
		goto cs
	}
ct:
	iQ = m.G1
	if iQ == 0 {
		goto cu
	}
	bi = bh
r:
	iR = m.G1
	if iR == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i1 = m.G1
	if i1 == 1 {
		i = am
		j = A
		k = v
		l = h
		n = q
		o = r
		p = 5
		goto a
	}
	t = eo
	goto W
b8:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 24
	ih = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(an)))
	ij = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(an)+12))
	il = *(*int32)(unsafe.Add(a, uint32(an)+16))
	im = *(*int32)(unsafe.Add(a, uint32(an)+20))
	in = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cE = ii
	ao = in
	a8 = ij
	eg = ik
	a9 = il
	ba = im
	goto b9
g:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = bn
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bj
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = bm
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 24
	eo = 0
	goto s
ca:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	aC = iu
	goto cb
cc:
	iw = m.G0
	bb = iw - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cE
	bc = bb + 12
	N = bb
	goto cd
ce:
	m.StepsLeft = b - 1
	iy = Fn7606(m, bc)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		bj = bc
		bk = ao
		bl = a9
		bm = ba
		bn = 0
		goto g
	}
	ei = iy
	goto cf
cg:
	iB = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bd = iB
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn7610(m, bd)
	a = m.M
	b = m.StepsLeft
	ej = 1
	iD = m.G1
	if iD == ej {
		bj = bd
		bk = ao
		bl = a9
		bm = ba
		bn = ej
		goto g
	}
	goto cj
ck:
	cF = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ek = cF + 16
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+1)))
	if iF&32 != 0 {
		goto cw
	}
	el = ek
cx:
	if a8 != 0 {
		goto cy
	}
	em = N + 8
cz:
	iH = *(*int32)(unsafe.Add(a, uint32(cF+12)))
	be = iH
	bf = el
	bg = em
	goto cl
cw:
	iG = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = iG
	goto cx
cy:
	em = 0
	goto cz
cm:
	m.StepsLeft = b - 1
	iJ = Fn3281(m, bf, be, bg, 0, ao, 7)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		bj = be
		bk = ao
		bl = bf
		bm = bg
		bn = 2
		goto g
	}
	aD = iJ
	goto cn
co:
	cG = ao
	goto cp
cq:
	if cG != 0 {
		bi = aD
		goto r
	}
	if aD != 2 {
		bi = aD
		goto r
	}
	iN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bh = iN
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn3286(m, bh)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		bj = bh
		bk = cG
		bl = bf
		bm = bg
		bn = 3
		goto g
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.G0 = N + 16
	if bi == 2 {
		goto cA
	}
	en = bi
cB:
	eo = en
	goto s
cA:
	en = 1
	goto cB
X:
	*(*int32)(unsafe.Add(a, uint32(az))) = am
	goto Y
Z:
	ep = 1
	m.StepsLeft = b - 1
	i4 = Fn8625(m, t, 43, ep, az)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == ep {
		i = am
		j = A
		k = t
		l = h
		n = q
		o = r
		p = 6
		goto a
	}
	bo = i4
	goto aa
ab:
	m.StepsLeft = b - 1
	i7 = Fn4775(m, ax, A, bo)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		i = bo
		j = A
		k = t
		l = h
		n = q
		o = r
		p = 7
		goto a
	}
	eq = i7
	goto ac
ad:
	ja = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = ja
	goto ae
af:
	er = jb
	goto ag
ah:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(g == 8) != 0 {
		goto cC
	}
	cH = aE
cD:
	jf = m.G1
	if jf == 0 {
		goto cE
	}
cF:
	cI = cH
	goto ai
cC:
	m.StepsLeft = b - 1
	jd = Fn7939(m, 16838059, 3)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		i = aE
		j = A
		k = t
		l = h
		n = q
		o = r
		p = 8
		goto a
	}
	cH = jd
	goto cD
cE:
	*(*int32)(unsafe.Add(a, _consts[4])) = cH
	goto cF
aj:
	m.StepsLeft = b - 1
	jh = Fn7945(m, cI)
	a = m.M
	b = m.StepsLeft
	aF = jh
	goto ak
al:
	aG = 0
	jj = m.G1
	if jj == 2 {
		goto cG
	}
	cJ = q
	ar = 10
	bp = aG
	es = aG
	bq = aG
	br = aG
cH:
	ju = m.G1
	if ju == 2 {
		goto cI
	}
	aH = aG
cJ:
	jB = m.G1
	if jB == 0 {
		goto cK
	}
	bt = cJ
	O = es
cL:
	jD = m.G1
	et = 0
	if base.B2i32(jD == et)|base.B2i32(aH == et) != 0 {
		goto cM
	}
	eu = bt
cN:
	jG = m.G1
	if jG == 0 {
		goto cO
	}
	bu = eu
cP:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(aH == 1) != 0 {
		goto cQ
	}
cR:
	jK = m.G1
	if jK == 0 {
		goto cS
	}
	bv = bu
	bw = bq
	bx = br
cT:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(aH == 2) != 0 {
		goto cU
	}
	aI = bv
cV:
	jR = m.G1
	if jR != 0 {
		goto cW
	}
	cL = base.B2i32(bp == 0)
cX:
	jS = m.G1
	if jS == 0 {
		goto cY
	}
	by = aI
cZ:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(aH == 3) != 0 {
		goto c0
	}
c1:
	jW = m.G1
	if jW == 0 {
		goto c2
	}
	bz = by
t:
	jX = m.G1
	if jX == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j7 = m.G1
	if j7 == 1 {
		i = aF
		j = A
		k = t
		l = h
		n = q
		o = r
		p = 9
		goto a
	}
	at = eA
	goto am
cG:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 24
	jn = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = *(*int32)(unsafe.Add(a, uint32(aq)))
	jp = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	jr = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	js = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	jt = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cJ = jo
	ar = jt
	bp = jp
	es = jq
	bq = jr
	br = js
	goto cH
h:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = bE
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bA
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = bD
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 24
	eA = 0
	goto u
cI:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	aH = jA
	goto cJ
cK:
	jC = m.G0
	bs = jC - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = cJ
	bt = bs + 12
	O = bs
	goto cL
cM:
	m.StepsLeft = b - 1
	jE = Fn7606(m, bt)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		bA = bt
		bB = ar
		bC = bq
		bD = br
		bE = 0
		goto h
	}
	eu = jE
	goto cN
cO:
	jH = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bu = jH
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn7610(m, bu)
	a = m.M
	b = m.StepsLeft
	ev = 1
	jJ = m.G1
	if jJ == ev {
		bA = bu
		bB = ar
		bC = bq
		bD = br
		bE = ev
		goto h
	}
	goto cR
cS:
	cK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ew = cK + 16
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+1)))
	if jL&32 != 0 {
		goto c4
	}
	ex = ew
c5:
	if bp != 0 {
		goto c6
	}
	ey = O + 8
c7:
	jN = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	bv = jN
	bw = ex
	bx = ey
	goto cT
c4:
	jM = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = jM
	goto c5
c6:
	ey = 0
	goto c7
cU:
	m.StepsLeft = b - 1
	jP = Fn3281(m, bw, bv, bx, 0, ar, 7)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		bA = bv
		bB = ar
		bC = bw
		bD = bx
		bE = 2
		goto h
	}
	aI = jP
	goto cV
cW:
	cL = ar
	goto cX
cY:
	if cL != 0 {
		bz = aI
		goto t
	}
	if aI != 2 {
		bz = aI
		goto t
	}
	jT = *(*int32)(unsafe.Add(a, uint32(O)+12))
	by = jT
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn3286(m, by)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		bA = by
		bB = cL
		bC = bw
		bD = bx
		bE = 3
		goto h
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	m.G0 = O + 16
	if bz == 2 {
		goto c8
	}
	ez = bz
c9:
	eA = ez
	goto u
c8:
	ez = 1
	goto c9
an:
	m.StepsLeft = b - 1
	j9 = Fn4775(m, ax, aF, at)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		i = aF
		j = at
		k = t
		l = h
		n = q
		o = r
		p = 10
		goto a
	}
	eB = j9
	goto ao
ap:
	kc = *(*int32)(unsafe.Add(a, _consts[5]))
	aJ = kc
	goto aq
ar:
	eC = kd
	goto as
at:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(g == 11) != 0 {
		goto da
	}
	cM = aJ
db:
	kh = m.G1
	if kh == 0 {
		goto dc
	}
dd:
	cN = cM
	goto au
da:
	m.StepsLeft = b - 1
	kf = Fn7939(m, 16781491, 4)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		i = aJ
		j = at
		k = t
		l = h
		n = q
		o = r
		p = 11
		goto a
	}
	cM = kf
	goto db
dc:
	*(*int32)(unsafe.Add(a, _consts[5])) = cM
	goto dd
av:
	m.StepsLeft = b - 1
	kj = Fn7945(m, cN)
	a = m.M
	b = m.StepsLeft
	bF = kj
	goto aw
ax:
	aK = 0
	kl = m.G1
	if kl == 2 {
		goto de
	}
	cO = r
	av = 10
	bG = aK
	eD = aK
	bH = aK
	bI = aK
df:
	kw = m.G1
	if kw == 2 {
		goto dg
	}
	aL = aK
dh:
	kD = m.G1
	if kD == 0 {
		goto di
	}
	bK = cO
	P = eD
dj:
	kF = m.G1
	eE = 0
	if base.B2i32(kF == eE)|base.B2i32(aL == eE) != 0 {
		goto dk
	}
	eF = bK
dl:
	kI = m.G1
	if kI == 0 {
		goto dm
	}
	bL = eF
dn:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(aL == 1) != 0 {
		goto do
	}
dp:
	kM = m.G1
	if kM == 0 {
		goto dq
	}
	bM = bL
	bN = bH
	bO = bI
dr:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(aL == 2) != 0 {
		goto ds
	}
	aM = bM
dt:
	kT = m.G1
	if kT != 0 {
		goto du
	}
	cQ = base.B2i32(bG == 0)
dv:
	kU = m.G1
	if kU == 0 {
		goto dw
	}
	bP = aM
dx:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(aL == 3) != 0 {
		goto dy
	}
dz:
	kY = m.G1
	if kY == 0 {
		goto dA
	}
	bQ = bP
v:
	kZ = m.G1
	if kZ == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	k9 = m.G1
	if k9 == 1 {
		i = bF
		j = at
		k = t
		l = h
		n = q
		o = r
		p = 12
		goto a
	}
	cR = eL
	goto ay
de:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 24
	kp = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = *(*int32)(unsafe.Add(a, uint32(au)))
	kr = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ks = *(*int32)(unsafe.Add(a, uint32(au)+12))
	kt = *(*int32)(unsafe.Add(a, uint32(au)+16))
	ku = *(*int32)(unsafe.Add(a, uint32(au)+20))
	kv = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cO = kq
	av = kv
	bG = kr
	eD = ks
	bH = kt
	bI = ku
	goto df
i:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = bV
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 4
	k5 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bR
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = bU
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 24
	eL = 0
	goto w
dg:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	aL = kC
	goto dh
di:
	kE = m.G0
	bJ = kE - 16
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = cO
	bK = bJ + 12
	P = bJ
	goto dj
dk:
	m.StepsLeft = b - 1
	kG = Fn7606(m, bK)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		bR = bK
		bS = av
		bT = bH
		bU = bI
		bV = 0
		goto i
	}
	eF = kG
	goto dl
dm:
	kJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bL = kJ
	goto dn
do:
	m.StepsLeft = b - 1
	Fn7610(m, bL)
	a = m.M
	b = m.StepsLeft
	eG = 1
	kL = m.G1
	if kL == eG {
		bR = bL
		bS = av
		bT = bH
		bU = bI
		bV = eG
		goto i
	}
	goto dp
dq:
	cP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eH = cP + 16
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+1)))
	if kN&32 != 0 {
		goto dC
	}
	eI = eH
dD:
	if bG != 0 {
		goto dE
	}
	eJ = P + 8
dF:
	kP = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	bM = kP
	bN = eI
	bO = eJ
	goto dr
dC:
	kO = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = kO
	goto dD
dE:
	eJ = 0
	goto dF
ds:
	m.StepsLeft = b - 1
	kR = Fn3281(m, bN, bM, bO, 0, av, 7)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		bR = bM
		bS = av
		bT = bN
		bU = bO
		bV = 2
		goto i
	}
	aM = kR
	goto dt
du:
	cQ = av
	goto dv
dw:
	if cQ != 0 {
		bQ = aM
		goto v
	}
	if aM != 2 {
		bQ = aM
		goto v
	}
	kV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bP = kV
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn3286(m, bP)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		bR = bP
		bS = cQ
		bT = bN
		bU = bO
		bV = 3
		goto i
	}
	goto dz
dA:
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	m.G0 = P + 16
	if bQ == 2 {
		goto dG
	}
	eK = bQ
dH:
	eL = eK
	goto w
dG:
	eK = 1
	goto dH
az:
	m.StepsLeft = b - 1
	lb = Fn4775(m, ax, bF, cR)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		i = bF
		j = cR
		k = t
		l = h
		n = q
		o = r
		p = 13
		goto a
	}
	goto aA
aB:
	m.G0 = az + 16
	m.StepsLeft = b
	return 1
}
func Fn568(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cG, cH, cI, cJ, cK, x, cL, cM, cN, cO, cP, cQ, n, a7, aq int32
	var a8, o, f, cR, cS, cT, cU, cV, cW, cX, e, cY, a9, ba, ar, r int32
	var cZ, bb, P, c0, c1, c2, c3, c4, Q, c5, c6, c7, c8, t, bc, bd int32
	var be, c9, da, db, dc, dd, de, df, bf, dg, dh, as, bg, C, di, dj int32
	var at, R, au, av, dk, bh, dl, dm, S, dn, bi, do, dp, aw, dq, dr int32
	var ds, dt, du, dv, T, dw, dx, dy, bj, dz, d, dA, dB, U, dC, V int32
	var dD, bk, W, dE, ax, y, bl, bm, bn, bo, ay, bp, bq, br, az, bs int32
	var bt, dF, D, bu, X, dG, E, dH, dI, dJ, dK, dL, F, dM, dN, dO int32
	var dP, dQ, Y, bv, bw, bx, by, dR, dS, dT, dU, dV, dW, dX, Z, dY int32
	var dZ, bz, bA, bB, aA, d0, d1, G, H, I, aa, d2, bC, ab, d3, bD int32
	var d4, d5, J, d6, bE, z, bF, d7, bG, ac, d8, d9, bH, ea, A, eb int32
	var aB, ec, bI, ed, ee, aC, ef, eg, bJ, eh, aD, aE, aF, aG, ei, ej int32
	var ek, el, em, en, K, eo, ep, eq, bK, bL, er, c, es, bM, et, eu int32
	var ev, bN, ew, ex, ey, ez, eA, aH, eB, eC, eD, aI, L, aJ, eE, eF int32
	var eG, eH, eI, eJ, eK, aK, eL, eM, ad, eN, bO, bP, eO, eP, ae, eQ int32
	var eR, aL, eS, eT, bQ, eU, bR, eV, bS, bT, bU, eW, eX, eY, eZ, e0 int32
	var e1, aM, e2, e3, e4, bV, e5, aN, e6, e7, e8, aO, e9, bW, fa, fb int32
	var fc, fd, fe, ff, fg, p, fh, fi, fj, fk, fl, fm, fn, bX, fo, bY int32
	var fp, fq, bZ, b0, fr, b1, fs, ft, b2, af, fu, fv, fw, fx, fy, fz int32
	var b3, fA, fB, fC, fD, fE, b4, fF, ag, fG, fH, N, fI, b5, fJ, fK int32
	var aP, fL, ah, fM, aQ, fN, fO, fP, fQ, fR, b6, fS, fT, ai, b7, fU int32
	var fV, fW, fX, fY, fZ, f0, b8, f1, b9, u, ca, f2, f3, f4, cb, f5 int32
	var f6, aR, f7, cc, f8, f9, ga, gb, gc, gd, ge, cd, gf, gg, gh, ce int32
	var gi, cf, gj, aS, cg, gk, gl, ch, ci, q, aj, v, gm, O, gn, ak int32
	var gp, gq, gr, gs, gt, al, gu, gv, gw, gx, am, aT, cj, ck, gy, gz int32
	var gA, gB, gC, gD, gE, cl, gF, gG, gH, aU, aV, gI, cm, gJ, gK, cn int32
	var gL, gM, gN, gO, gP, gQ, gR, an, gS, gT, gU, co, gV, w, gW, cp int32
	var gX, gY, aW, cq, cr, aX, aY, ao, cs, ct, cu, cv, gZ, aZ, g0, cw int32
	var g1, cx, g2, a0, cy, a1, cz, a2, g3, g4, a3, cA, g5, a4, ap, g6 int32
	var g7, g8, a5, g9, cB, ha, hb, cC, hc, cD, cE, cF, hd, he, a6, hf int32
	var hg, hh, g, h, i, j, k, l, hi, hj, hk, hl, hm, hn, B, ho int32
	var hp, hq int32
	_ = et
	s = 0
	cG = m.G1
	if cG == 2 {
		goto r
	}
	n = l0
	a7 = s
	aq = s
	a8 = s
	o = s
	f = s
s:
	cR = m.G1
	if cR == 2 {
		goto t
	}
	e = s
u:
	cY = m.G1
	if cY == 0 {
		goto v
	}
	ar = a7
	r = a8
w:
	cZ = m.G1
	bb = 0
	if base.B2i32(cZ == bb)|base.B2i32(e == bb) != 0 {
		goto x
	}
	d = ar
y:
	dA = m.G1
	if dA == 0 {
		goto z
	}
	X = aq
A:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	c = X
C:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
E:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	aN = d
G:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	aO = aN
I:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	ag = n
K:
	fG = m.G1
	if fG == 0 {
		goto L
	}
	N = aO
M:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
	aP = ag
O:
	fL = m.G1
	if fL == 0 {
		goto P
	}
	ah = aP
Q:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 7) != 0 {
		goto R
	}
	cf = ah
S:
	gj = m.G1
	if gj == 0 {
		goto T
	}
	q = cf
	aj = N
	v = o
U:
	gm = m.G1
	if gm == 0 {
		goto V
	}
	O = aj
W:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 8) != 0 {
		goto X
	}
	w = f
Y:
	gW = m.G1
	if gW == 0 {
		goto Z
	}
	a4 = q
	ap = O
aa:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(e == 9) != 0 {
		goto ab
	}
	a5 = a4
ac:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(e == 10) != 0 {
		goto ad
	}
	cC = a5
ae:
	hc = m.G1
	if hc == 0 {
		goto af
	}
	cD = cC
	cE = ap
	cF = w
ag:
	hd = m.G1
	if hd == 0 {
		goto ah
	}
	a6 = cD
ai:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 11) != 0 {
		goto aj
	}
ak:
	hh = m.G1
	if hh == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	cM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	n = cL
	a7 = cQ
	aq = cM
	a8 = cN
	o = cO
	f = cP
	goto s
a:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = l
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 24
	m.StepsLeft = b
	return 0
t:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	e = cX
	goto u
v:
	a9 = m.G0
	ba = a9 - 16
	m.G0 = ba
	ar = a9
	r = ba
	goto w
x:
	P = 0
	c0 = m.G1
	if c0 == 2 {
		goto am
	}
	t = n
	bc = P
	bd = P
	be = P
an:
	c9 = m.G1
	if c9 == 2 {
		goto ao
	}
	bf = P
ap:
	dg = m.G1
	if dg == 0 {
		goto aq
	}
	at = t
	R = bc
	au = bd
	av = be
ar:
	dk = m.G1
	bh = 0
	if base.B2i32(dk == bh)|base.B2i32(bf == bh) != 0 {
		goto as
	}
	S = R
at:
	dn = m.G1
	if dn == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dz = m.G1
	if dz == 1 {
		g = n
		h = ar
		i = aq
		j = o
		k = f
		l = 0
		goto a
	}
	d = bj
	goto y
am:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 16
	c4 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	t = c5
	bc = c6
	bd = c8
	be = c7
	goto an
av:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(T))) = at
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = au
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	bj = 0
	goto g
ao:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bf = df
	goto ap
aq:
	dh = m.G0
	as = dh - 16
	m.G0 = as
	if t == 0 {
		goto h
	}
	if t&3 != 0 {
		goto h
	}
	C = t + 4
b:
	di = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	dj = Fn6056(m, di)
	a = m.M
	b = m.StepsLeft
	at = 0
	R = dj
	au = as + 15
	av = as
	goto ar
h:
	switch t {
	case 0:
		C = 18725124
		goto b
	default:
	case 2:
		goto aw
	case 6:
		goto ax
	}
	if t&1 != 0 {
		goto ay
	}
	bg = 18726620
az:
	C = bg
	goto b
ax:
	C = 18725120
	goto b
aw:
	C = 18725116
	goto b
ay:
	bg = 18725052
	goto az
as:
	m.StepsLeft = b - 1
	dl = Fn8430(m, R, au, 4644)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto av
	}
	S = dl
	goto at
au:
	if S == 2 {
		aw = at
		goto i
	}
	bi = S + 16
	do = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if do&32 == 0 {
		aw = bi
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bi)))
	aw = dp
i:
	m.G0 = av + 16
	bj = aw
	goto g
z:
	if d&3 == 0 {
		y = d
		goto c
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dB == 0 {
		goto aA
	}
	U = d + 1
	if U&3 == 0 {
		y = U
		goto c
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dC == 0 {
		D = U
		goto d
	}
	V = d + 2
	if V&3 == 0 {
		y = V
		goto c
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dD == 0 {
		D = V
		goto d
	}
	bk = 3
	W = d + bk
	if W&bk == 0 {
		y = W
		goto c
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dE == 0 {
		D = W
		goto d
	}
	ax = d + 4
	if ax&3 != 0 {
		D = ax
		goto d
	}
	y = ax
c:
	bl = y - 5
	bm = y - 4
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = 4
	bo = bl + bn
	ay = bm + bn
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	bq = -2139062144
	if (16843008-bp|bp)&bq == bq {
		bl = bo
		bm = ay
		goto aB
	}
	br = bo
	az = ay
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 1
	bt = br + bs
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if dF != 0 {
		br = bt
		az = az + bs
		goto aC
	}
	D = bt
d:
	bu = D - d
aD:
	X = bu + 69
	goto A
aA:
	bu = 0
	goto aD
B:
	E = 0
	dH = m.G1
	if dH == 2 {
		goto aE
	}
	Y = X
	bv = E
	bw = E
	bx = E
	by = E
aF:
	dR = m.G1
	if dR == 2 {
		goto aG
	}
	Z = E
aH:
	dY = m.G1
	if dY == 0 {
		goto aI
	}
	G = bv
	H = bw
	I = bx
	aa = by
aJ:
	d2 = m.G1
	if d2 == 0 {
		goto aK
	}
	ab = Y
aL:
	d3 = m.G1
	bD = 0
	if base.B2i32(d3 == bD)|base.B2i32(Z == bD) != 0 {
		goto aM
	}
	J = G
aN:
	d6 = m.G1
	if d6 == 0 {
		goto aO
	}
	z = ab
	bF = J
aP:
	d7 = m.G1
	if d7 == 0 {
		goto aQ
	}
	ac = bF
aR:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(Z == 1) != 0 {
		goto aS
	}
	A = ac
aT:
	eb = m.G1
	if eb == 0 {
		goto aU
	}
	aB = H
aV:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(Z == 2) != 0 {
		goto aW
	}
	aC = z
aX:
	ef = m.G1
	if ef == 0 {
		goto aY
	}
aZ:
	bJ = A
a0:
	eh = m.G1
	if eh == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = 1
	er = m.G1
	if er == bL {
		g = n
		h = d
		i = X
		j = o
		k = f
		l = bL
		goto a
	}
	c = bK
	goto C
aE:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 20
	dL = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(F)))
	dN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Y = dM
	bv = dQ
	bw = dN
	bx = dO
	by = dP
	goto aF
e:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aG
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aa
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 20
	bK = 0
	goto j
aG:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	Z = dX
	goto aH
aI:
	dZ = m.G0
	bz = dZ - 16
	m.G0 = bz
	bA = Y + 17
	bB = 24
	if uint32(bB) < uint32(bA) {
		goto a2
	}
	aA = bB
a3:
	m.StepsLeft = b - 1
	d0 = Fn4579(m, aA)
	a = m.M
	b = m.StepsLeft
	d1 = *(*int32)(unsafe.Add(a, _consts[6]))
	G = base.B2i32(d0 == 0)
	H = aA
	I = bz
	aa = d1
	goto aJ
a2:
	aA = bA
	goto a3
aK:
	if G != 0 {
		z = Y
		bF = G
		goto aP
	}
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bC
	ab = bC
	goto aL
aM:
	m.StepsLeft = b - 1
	d4 = Fn4462(m, ab, aa, 5, H)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aD = ab
		aE = G
		aF = H
		aG = 0
		goto e
	}
	J = d4
	goto aN
aO:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(J+16))) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(J+12))) = bE
	bJ = J
	goto a0
aQ:
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bG
	ac = bG
	goto aR
aS:
	m.StepsLeft = b - 1
	d9 = Fn4462(m, ac, aa, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bH = 1
	ea = m.G1
	if ea == bH {
		aD = z
		aE = ac
		aF = H
		aG = bH
		goto e
	}
	A = d9
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(A+20))) = z
	*(*int64)(unsafe.Add(a, uint32(A+12))) = 0
	aB = A + 16
	goto aV
aW:
	bI = 1
	m.StepsLeft = b - 1
	ed = Fn4617(m, z, bI)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == bI {
		aD = z
		aE = A
		aF = aB
		aG = 2
		goto e
	}
	aC = ed
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(eg)
	goto aZ
a1:
	m.G0 = I + 16
	bK = bJ
	goto j
D:
	bM = 2
	m.StepsLeft = b - 1
	et = Fn7565(m, c, 16942866, bM)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		g = n
		h = d
		i = c
		j = o
		k = f
		l = bM
		goto a
	}
	goto E
F:
	bN = 0
	ew = m.G1
	if ew == 2 {
		goto a4
	}
	aI = c
	L = d
	aJ = bN
a5:
	eE = m.G1
	if eE == 2 {
		goto a6
	}
	aK = bN
a7:
	eL = m.G1
	if eL == 0 {
		goto a8
	}
	ad = aI
a9:
	eN = m.G1
	bO = 0
	if base.B2i32(eN == bO)|base.B2i32(aK == bO) != 0 {
		goto ba
	}
bb:
	eP = m.G1
	if eP == 0 {
		goto bc
	}
	ae = ad
bd:
	eQ = m.G1
	if eQ == 0 {
		goto be
	}
	aL = aJ
bf:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(aK == 1) != 0 {
		goto bg
	}
	bR = ae
bh:
	eV = m.G1
	if eV == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e5 = m.G1
	if e5 == 1 {
		g = n
		h = d
		i = c
		j = o
		k = f
		l = 3
		goto a
	}
	aN = bV
	goto G
a4:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(aH)))
	eC = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = eB
	L = eC
	aJ = eD
	goto a5
l:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = bU
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bS
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bT
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	bV = 0
	goto k
a6:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aK = eK
	goto a7
a8:
	if L != 0 {
		ae = aI
		goto bd
	}
	eM = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = eM
	goto a9
ba:
	bP = 0
	m.StepsLeft = b - 1
	Fn3993(m, ad, 16845420, bP)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bS = ad
		bT = aJ
		bU = bP
		goto l
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	eR = Fn9840(m, L)
	a = m.M
	b = m.StepsLeft
	aL = eR
	goto bf
bg:
	m.StepsLeft = b - 1
	eT = Fn7565(m, ae, L, aL)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	eU = m.G1
	if eU == bQ {
		bS = ae
		bT = aL
		bU = bQ
		goto l
	}
	bR = eT
	goto bh
bi:
	bV = bR
	goto k
H:
	m.StepsLeft = b - 1
	e7 = Fn7565(m, c, 16993965, 2)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		g = n
		h = aN
		i = c
		j = o
		k = f
		l = 4
		goto a
	}
	aO = e7
	goto I
J:
	bW = 0
	fa = m.G1
	if fa == 2 {
		goto bj
	}
	p = n
bk:
	fh = m.G1
	if fh == 2 {
		goto bl
	}
	bX = bW
bm:
	fo = m.G1
	if fo != 0 {
		goto bn
	}
	bY = base.B2i32(p == 0)
bo:
	fp = m.G1
	if fp == 0 {
		goto bp
	}
bq:
	fr = m.G1
	b1 = 0
	if base.B2i32(fr == b1)|base.B2i32(bX == b1) != 0 {
		goto br
	}
	b2 = p
bs:
	af = b2
f:
	fu = m.G1
	if fu == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fF = m.G1
	if fF == 1 {
		g = n
		h = aO
		i = c
		j = o
		k = f
		l = 5
		goto a
	}
	ag = b4
	goto K
bj:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	p = fg
	goto bk
bu:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + b3
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = p
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + b3
	b4 = 0
	goto m
bl:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bX = fn
	goto bm
bn:
	bY = bW
	goto bo
bp:
	if bY != 0 {
		af = p
		goto f
	}
	if p&3 != 0 {
		af = p
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(p)))
	bZ = fq & 31
	if int32(1)<<(uint(bZ)%32)&1098768 != 0 {
		goto bv
	}
	b0 = 0
bw:
	if b0 != 0 {
		af = p
		goto f
	}
	goto bq
bv:
	b0 = base.B2i32(uint32(bZ) <= 20)
	goto bw
br:
	m.StepsLeft = b - 1
	fs = Fn6064(m, p, 2)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		goto bu
	}
	b2 = fs
	goto bs
bt:
	b4 = af
	goto m
L:
	fH = *(*int32)(unsafe.Add(a, _consts[8]))
	N = fH
	goto M
N:
	b5 = 0
	m.StepsLeft = b - 1
	fJ = Fn8625(m, ag, N, b5, b5)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		g = ag
		h = N
		i = c
		j = o
		k = f
		l = 6
		goto a
	}
	aP = fJ
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aP
	ah = r + 12
	goto Q
R:
	aQ = 0
	fN = m.G1
	if fN == 2 {
		goto bx
	}
	ai = ah
	b7 = aQ
by:
	fU = m.G1
	if fU == 2 {
		goto bz
	}
	b8 = aQ
bA:
	f1 = m.G1
	if f1 == 0 {
		goto bB
	}
	u = b7
	ca = aQ
bC:
	f2 = m.G1
	if f2 == 0 {
		goto bD
	}
bE:
	f4 = m.G1
	cb = 0
	if base.B2i32(f4 == cb)|base.B2i32(b8 == cb) != 0 {
		goto bF
	}
	aR = u
bG:
	f7 = m.G1
	if f7 == 0 {
		goto bH
	}
bI:
	cc = aR
bJ:
	f8 = m.G1
	if f8 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gi = m.G1
	if gi == 1 {
		g = ah
		h = N
		i = c
		j = o
		k = f
		l = 7
		goto a
	}
	cf = ce
	goto S
bx:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(b6)))
	fT = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	ai = fS
	b7 = fT
	goto by
bL:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ai
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = u
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 8
	ce = 0
	goto n
bz:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	b8 = f0
	goto bA
bB:
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = b9
	ca = base.B2i32(b9 == 0)
	goto bC
bD:
	if ca != 0 {
		goto o
	}
	if u&3 != 0 {
		goto o
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if f3&31 == 5 {
		cc = u
		goto bJ
	}
o:
	goto bE
bF:
	m.StepsLeft = b - 1
	f5 = Fn6094(m, u, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bL
	}
	aR = f5
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR
	goto bI
bK:
	ce = cc
	goto n
T:
	aS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cg = aS + 16
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+1)))
	if gk&32 != 0 {
		goto bM
	}
	ch = cg
bN:
	ci = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	q = ci
	aj = base.B2i32(1073741824 <= uint32(ci))
	v = ch
	goto U
bM:
	gl = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = gl
	goto bN
V:
	if aj != 0 {
		cD = q
		cE = aj
		cF = f
		goto ag
	}
	O = q << 1
	goto W
X:
	ak = 0
	gp = m.G1
	if gp == 2 {
		goto bO
	}
	am = ak
	aT = O
	cj = ak
	ck = ak
bP:
	gy = m.G1
	if gy == 2 {
		goto bQ
	}
	cl = ak
bR:
	gF = m.G1
	if gF == 0 {
		goto bS
	}
	aU = cj
	aV = ck
bT:
	gI = m.G1
	cm = 0
	if base.B2i32(gI == cm)|base.B2i32(cl == cm) != 0 {
		goto bU
	}
	cn = am
bV:
	gL = m.G1
	if gL == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gV = m.G1
	if gV == 1 {
		g = q
		h = O
		i = c
		j = v
		k = f
		l = 8
		goto a
	}
	w = co
	goto Y
bO:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 16
	gt = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(al)))
	gv = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = gu
	aT = gv
	cj = gx
	ck = gw
	goto bP
bX:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aU
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 16
	co = 0
	goto p
bQ:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cl = gE
	goto bR
bS:
	gG = *(*int32)(unsafe.Add(a, _consts[9]))
	gH = *(*int32)(unsafe.Add(a, _consts[6]))
	aU = gH
	aV = gG
	goto bT
bU:
	m.StepsLeft = b - 1
	gJ = Fn7527(m, aU, am, aT, aV)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto bX
	}
	cn = gJ
	goto bV
bW:
	co = cn
	goto p
Z:
	cp = w + 16
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if gX&32 != 0 {
		goto bY
	}
	aW = cp
bZ:
	if q == 0 {
		a3 = O
		goto q
	}
	cq = 0
	if q != 1 {
		goto b0
	}
	a1 = cq
b1:
	cz = aW + a1<<1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+v))))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2&15)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(cz)+1)) = uint8(g3)
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a2)>>4))+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(g4)
	a3 = a2
q:
	cA = r + 12
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cA
	g5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	a4 = g5
	ap = a3
	goto aa
bY:
	gY = *(*int32)(unsafe.Add(a, uint32(cp)))
	aW = gY
	goto bZ
b0:
	cr = 1
	aX = cq
	aY = s
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = aW + aY
	cs = 1
	ct = aX + v
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	cv = 15
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cu&cv)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(ao+cs))) = uint8(gZ)
	aZ = 4
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu)>>(uint(aZ)%32)))+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(g0)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ct+cs))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(cw&cv)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(ao+3))) = uint8(g1)
	cx = 2
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cw)>>(uint(aZ)%32)))+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(ao+cx))) = uint8(g2)
	a0 = aX + cx
	cy = aY + aZ
	if q<<(uint(cr)%32)&2147483644 != cy {
		aX = a0
		aY = cy
		goto b2
	}
	if q&cr == 0 {
		a3 = a0
		goto q
	}
	a1 = a0
	goto b1
ab:
	m.StepsLeft = b - 1
	g7 = Fn7633(m, c, w)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		g = a4
		h = ap
		i = c
		j = v
		k = w
		l = 9
		goto a
	}
	a5 = g7
	goto ac
ad:
	cB = 1
	m.StepsLeft = b - 1
	ha = Fn7565(m, c, 16942009, cB)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == cB {
		g = a5
		h = ap
		i = c
		j = v
		k = w
		l = 10
		goto a
	}
	cC = ha
	goto ae
af:
	m.G0 = r + 16
	m.StepsLeft = b
	return c
ah:
	he = *(*int32)(unsafe.Add(a, _consts[11]))
	a6 = he
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3993(m, a6, 16858851, 0)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		g = a6
		h = cE
		i = c
		j = v
		k = cF
		l = 11
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1289(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a5, a6, a7, a8, a9, P, ba, bb, bc, ar, Q, n, bd, be, bf int32
	var bg, bh, bi, bj, h, bk, bl, y, c, z, bm, as, R, bn, bo, bp int32
	var bq, br, at, bs, bt, A, au, bu, bv, bw, bx, by, bz, bA, av, bB int32
	var aw, g, ax, bC, bD, bE, ay, bF, bG, S, bH, az, bI, bJ, bK, bL int32
	var bM, bN, bO, aA, bP, bQ, bR, aB, bS, T, bT, bU, U, bV, bW, bX int32
	var bY, bZ, aC, b0, b1, aD, V, b2, b3, b4, b5, b6, b7, b8, aE, b9 int32
	var ca, W, cb, aF, cc, cd, B, ce, aG, cf, cg, X, Y, ch, ci, cj int32
	var ck, cl, cm, aH, cn, co, cp, aI, aJ, cq, Z, cr, C, cs, ct, cu int32
	var cv, cw, cx, o, cy, cz, cA, cB, cC, d, D, aK, aa, aL, cD, cE int32
	var cF, cG, cH, cI, cJ, E, cK, i, p, cL, cM, aM, aN, aO, aP, cN int32
	var cO, F, q, cP, aQ, aR, cQ, cR, f, cS, aS, G, cT, cU, aT, cV int32
	var H, cW, cX, cY, I, ab, cZ, c0, c1, aU, r, c2, ac, ad, ae, af int32
	var ag, c3, c4, c5, c6, c7, c8, s, c9, da, db, J, dc, t, dd, K int32
	var de, df, L, dg, dh, di, e, dj, dk, dl, aV, N, ah, dm, ai, dn int32
	var do, dp, dq, dr, j, ds, dt, du, dv, dw, dx, aj, ak, al, O, aW int32
	var aX, dy, dz, dA, dB, dC, dD, dE, aY, dF, dG, am, aZ, an, ao, dH int32
	var a0, dI, dJ, a1, dK, dL, dM, dN, dO, dP, dQ, k, dR, dS, dT, a2 int32
	var dU, a3, dV, u, v, w, x, dW, dX, dY, dZ, d0, d1, ap, d2, d3 int32
	var d4 int32
	var a4, aq int64
	l = 0
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	ar = l0
	Q = l1
	n = l
j:
	bd = m.G1
	if bd == 2 {
		goto k
	}
	h = l
l:
	bk = m.G1
	if bk == 0 {
		goto m
	}
	c = ar
	z = Q
n:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(h == as) != 0 {
		goto o
	}
	T = z
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
r:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	Z = T
t:
	cr = m.G1
	if cr == 0 {
		goto u
	}
	C = Z
v:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	t = C
x:
	dd = m.G1
	if dd != 0 {
		goto y
	}
	K = base.B2i32(t == 0)
z:
	de = m.G1
	if de == 0 {
		goto A
	}
	L = c
B:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	di = m.G1
	if di == 0 {
		goto E
	}
	e = L
F:
	dj = m.G1
	if dj == 0 {
		goto G
	}
	N = t
	ah = K
H:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
	a3 = N
J:
	dV = m.G1
	if dV == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	bb = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ar = ba
	Q = bc
	n = bb
	goto j
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = x
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = w
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 12
	m.StepsLeft = b
	return 0
k:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	h = bj
	goto l
m:
	bl = m.G0
	y = bl - 96
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+92)) = Q
	c = y
	z = y + 92
	goto n
o:
	R = 0
	bn = m.G1
	if bn == 2 {
		goto L
	}
	A = z
	au = R
M:
	bu = m.G1
	if bu == 2 {
		goto N
	}
	av = R
O:
	bB = m.G1
	if bB == 0 {
		goto P
	}
	g = au
	ax = R
Q:
	bC = m.G1
	if bC == 0 {
		goto R
	}
S:
	bE = m.G1
	ay = 0
	if base.B2i32(bE == ay)|base.B2i32(av == ay) != 0 {
		goto T
	}
	S = g
U:
	bH = m.G1
	if bH == 0 {
		goto V
	}
W:
	az = S
X:
	bI = m.G1
	if bI == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bS = m.G1
	if bS == 1 {
		u = c
		v = z
		w = n
		x = 0
		goto a
	}
	T = aB
	goto p
L:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 8
	br = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(at)))
	bt = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = bs
	au = bt
	goto M
Z:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = A
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = g
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	aB = 0
	goto e
N:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	av = bA
	goto O
P:
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	g = aw
	ax = base.B2i32(aw == 0)
	goto Q
R:
	if ax != 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if bD&31 == 5 {
		az = g
		goto X
	}
f:
	goto S
T:
	m.StepsLeft = b - 1
	bF = Fn6094(m, g, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto Z
	}
	S = bF
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	goto W
Y:
	aB = az
	goto e
q:
	a4 = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = a4
	goto r
s:
	U = 0
	bV = m.G1
	if bV == 2 {
		goto aa
	}
	aD = U
	V = U
ab:
	b2 = m.G1
	if b2 == 2 {
		goto ac
	}
	aE = U
ad:
	b9 = m.G1
	if b9 == 0 {
		goto ae
	}
	W = aD
af:
	cb = m.G1
	aF = 0
	if base.B2i32(cb == aF)|base.B2i32(aE == aF) != 0 {
		goto ag
	}
	B = V
ah:
	ce = m.G1
	if ce == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aJ = 1
	cq = m.G1
	if cq == aJ {
		u = c
		v = T
		w = n
		x = aJ
		goto a
	}
	Z = aI
	goto t
aa:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = b0
	V = b1
	goto ab
aj:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = W
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = V
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	aI = 0
	goto g
ac:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aE = b8
	goto ad
ae:
	ca = *(*int32)(unsafe.Add(a, _consts[12]))
	W = ca
	goto af
ag:
	m.StepsLeft = b - 1
	cc = Fn4473(m, W, 24, 18084512)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto aj
	}
	B = cc
	goto ah
ai:
	aG = B + 20
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if cf&1 == 0 {
		goto ak
	}
	X = aG
al:
	Y = X + 16
	*(*int32)(unsafe.Add(a, uint32(X+20))) = Y
	*(*int32)(unsafe.Add(a, uint32(Y))) = Y
	aI = B
	goto g
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(aG)))
	X = cg
	goto al
u:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 919
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 920
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 17924580
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aq
	C = c + 32
	goto v
w:
	ct = m.G1
	if ct == 2 {
		goto am
	}
	d = C
	D = 16949932
	aK = l
	aa = 56
	aL = l
an:
	cD = m.G1
	if cD == 2 {
		goto ao
	}
	E = l
ap:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	i = aK
	p = aL
ar:
	cL = m.G1
	if cL == 0 {
		goto as
	}
	F = D
	q = aa
at:
	cP = m.G1
	aQ = 0
	if base.B2i32(cP == aQ)|base.B2i32(E == aQ) != 0 {
		goto au
	}
	f = F
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	G = i
ax:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(E == 1) != 0 {
		goto ay
	}
	H = q
az:
	cW = m.G1
	if cW == 0 {
		goto aA
	}
	I = G
	ab = p
aB:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(E == 2) != 0 {
		goto aC
	}
aD:
	c1 = m.G1
	if c1 == 0 {
		goto aE
	}
	aU = I
aF:
	r = aU
b:
	c2 = m.G1
	if c2 == 0 {
		J = r
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dc = m.G1
	if dc == 1 {
		u = c
		v = C
		w = n
		x = 2
		goto a
	}
	t = J
	goto x
am:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 20
	cx = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	cz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = cy
	D = cB
	aK = cz
	aa = cC
	aL = cA
	goto an
d:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = ag
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = af
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 20
	J = 0
	goto c
ao:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	E = cJ
	goto ap
aq:
	i = -6
	p = base.B2i32(D == 0)
	goto ar
as:
	if p != 0 {
		r = i
		goto b
	}
	if aa != 56 {
		r = i
		goto b
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cM != 49 {
		r = i
		goto b
	}
	if d == 0 {
		J = -2
		goto c
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aN == aM {
		goto aG
	}
	aP = aN
aH:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cN == 0 {
		goto aI
	}
aJ:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+40))
	F = aP
	q = cO
	goto at
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	aO = 823
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aO
	aP = aO
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 824
	goto aJ
au:
	aR = 1
	m.StepsLeft = b - 1
	cQ = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, q, aR, 7120)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == aR {
		ac = F
		ad = i
		ae = q
		af = p
		ag = 0
		goto d
	}
	f = cQ
	goto av
aw:
	if f == 0 {
		J = -4
		goto c
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aS
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16180
	G = aS
	goto ax
ay:
	m.StepsLeft = b - 1
	cU = Fn1242(m, d, 15)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cV = m.G1
	if cV == aT {
		ac = f
		ad = G
		ae = q
		af = p
		ag = aT
		goto d
	}
	H = cU
	goto az
aA:
	if H == 0 {
		r = G
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	I = cY
	ab = cX
	goto aB
aC:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32))(m, I, f)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		ac = f
		ad = I
		ae = H
		af = ab
		ag = 2
		goto d
	}
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	aU = H
	goto aF
y:
	K = n
	goto z
A:
	if K != 0 {
		e = c
		goto F
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+56))
	L = df
	goto B
C:
	m.StepsLeft = b - 1
	Fn1350(m, t, L)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		u = L
		v = t
		w = K
		x = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	dk = *(*int32)(unsafe.Add(a, uint32(e)+92))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dl | 1
	aV = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aV
	N = e + 4
	ah = aV
	goto H
I:
	ai = 0
	dn = m.G1
	if dn == 2 {
		goto aK
	}
	aj = 924
	ak = N
	al = 922
	O = ah
	aW = ai
	aX = ai
aL:
	dy = m.G1
	if dy == 2 {
		goto aM
	}
	aY = ai
aN:
	dF = m.G1
	if dF == 0 {
		goto aO
	}
	an = aW
	ao = aX
aP:
	dH = m.G1
	a0 = 0
	if base.B2i32(dH == a0)|base.B2i32(aY == a0) != 0 {
		goto aQ
	}
	a1 = O
aR:
	dK = m.G1
	if dK == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dU = m.G1
	if dU == 1 {
		u = e
		v = N
		w = ah
		x = 4
		goto a
	}
	a3 = a2
	goto J
aK:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 24
	dr = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(j)))
	dt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	du = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aj = ds
	ak = dt
	al = du
	O = dv
	aW = dx
	aX = dw
	goto aL
aT:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = an
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 24
	a2 = 0
	goto h
aM:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aY = dE
	goto aN
aO:
	dG = m.G0
	am = dG - 16
	m.G0 = am
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aZ
	an = aZ
	ao = am
	goto aP
aQ:
	m.StepsLeft = b - 1
	dI = Fn4149(m, an, aj, ak, al, O)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto aT
	}
	a1 = dI
	goto aR
aS:
	m.G0 = ao + 16
	a2 = a1
	goto h
K:
	m.G0 = e + 96
	m.StepsLeft = b
	return a3
}
func Fn1380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bu, bv, bw, bx, by, u, bz, bA, bB, bC, bD, bE, c, v, e int32
	var aH, aI, aJ, bF, bG, bH, bI, bJ, bK, bL, h, bM, aa, bN, bO, ab int32
	var w, x, d, bP, bQ, bR, aK, ac, aL, bS, bT, bU, ad, aM, bV, aN int32
	var bW, bX, aO, E, ae, s, bY, aP, bZ, b0, af, b1, aQ, b2, b3, aR int32
	var b4, b5, ag, b6, F, ah, b7, b8, b9, ca, f, J, ai, cb, cc, aj int32
	var cd, ce, aS, cf, t, y, aT, aU, cg, ak, ch, ci, cj, ck, cl, K int32
	var cm, cn, co, cp, L, al, aV, aW, cq, cr, cs, ct, cu, cv, cw, aX int32
	var cx, cy, cz, am, an, cA, aY, cB, cC, aZ, cD, cE, cF, cG, cH, cI int32
	var cJ, N, cK, cL, cM, a0, cN, ao, cO, j, cP, cQ, cR, cS, cT, cU int32
	var a1, cV, cW, O, a2, z, ap, cX, cY, i, A, cZ, c0, a3, c1, c2 int32
	var P, c3, Q, c4, R, S, aq, ar, c5, c6, c7, T, a4, c8, c9, a5 int32
	var da, a6, a7, a8, U, B, k, G, V, db, a9, dc, dd, ba, bb, bc int32
	var as, W, de, X, df, dg, dh, di, dj, at, dk, dl, dm, g, bd, be int32
	var dn, do, dp, dq, dr, ds, dt, bf, du, bg, Y, au, bh, dv, bi, bj int32
	var av, Z, dw, bk, aw, dx, bl, dy, dz, ax, dA, dB, dC, dD, bm, bn int32
	var C, ay, dE, bo, dF, az, bp, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var aA, dP, dQ, dR, H, dS, aB, dT, bq, br, bs, aC, aD, aE, aF, aG int32
	var dU, dV, dW, bt, dX, l, n, o, p, q, r, dY, dZ, d0, d1, d2 int32
	var d3, D, d4, d5, d6 int32
	_ = cQ
	I = 0
	bu = m.G1
	if bu == 2 {
		goto h
	}
	c = l0
	v = l1
	e = l2
	aH = I
	aI = I
	aJ = I
i:
	bF = m.G1
	if bF == 2 {
		goto j
	}
	h = I
k:
	bM = m.G1
	if bM == 0 {
		goto l
	}
	w = aH
	x = aI
	d = aJ
m:
	bP = m.G1
	if bP == 0 {
		goto n
	}
	E = v
	ae = w
	s = x
o:
	bY = m.G1
	aP = 0
	if base.B2i32(bY == aP)|base.B2i32(h == aP) != 0 {
		goto p
	}
	af = ae
q:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	F = E
	ah = af
u:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
w:
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	f = F
	J = ah
	ai = s
y:
	cb = m.G1
	cc = m.G1
	if cc != 0 {
		goto z
	}
	aj = J + 16
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if cd&32 != 0 {
		goto A
	}
	aS = aj
B:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = aS + cf
	y = aj
	aT = base.B2i32(e != 2)
C:
	if aT != 0 {
		goto D
	}
	aU = 1
E:
	if aU != 0 {
		goto F
	}
	j = e
G:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
I:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 5) != 0 {
		goto J
	}
K:
	cU = m.G1
	if cU == 0 {
		goto L
	}
	a2 = y
M:
	z = j
	ap = a2
e:
	cX = m.G1
	if cX == 0 {
		goto N
	}
	R = f
	S = t
	aq = ap
	ar = d
O:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 6) != 0 {
		goto P
	}
Q:
	c7 = m.G1
	if c7 == 0 {
		goto R
	}
	a7 = R
	a8 = S
S:
	U = a7
	B = z
	k = a8
	G = aq
	V = ar
d:
	db = m.G1
	if db == 0 {
		goto T
	}
	as = U
	W = V
U:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 7) != 0 {
		goto V
	}
	aB = as
W:
	dT = m.G1
	if dT == 0 {
		goto X
	}
	aC = aB
	aD = B
	aE = k
	aF = G
	aG = W
f:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 8) != 0 {
		goto Y
	}
	bt = c
Z:
	dX = m.G1
	if dX == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 24
	by = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bz
	v = bE
	e = bA
	aH = bB
	aI = bC
	aJ = bD
	goto i
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = r
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = q
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 24
	m.StepsLeft = b
	return 0
j:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	h = bL
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aa != 2 {
		goto ab
	}
	ab = 0
ac:
	w = aa
	x = base.B2i32(v < ab)
	d = ab
	goto m
ab:
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = bN - bO
	goto ac
n:
	if x != 0 {
		f = v
		J = w
		ai = x
		goto y
	}
	if e == 2 {
		aC = v
		aD = e
		aE = w
		aF = x
		aG = d
		goto f
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bQ&20 == 0 {
		goto ad
	}
	ad = w
ae:
	aM = ad + 16
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	bW = base.B2i32(aN&32 == 0)
	if aN&32 == 0 {
		goto af
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = bX
ag:
	E = aO
	ae = bW
	s = bV
	goto o
ad:
	bR = m.G0
	aK = 16
	ac = bR - aK
	m.G0 = ac
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aL
	bS = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	bT = Fn8588(m, bS)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aK
	if bT != 0 {
		aC = v
		aD = e
		aE = w
		aF = x
		aG = d
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = bU
	goto ae
af:
	aO = aM
	goto ag
p:
	m.StepsLeft = b - 1
	bZ = Fn7528(m, e, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		l = E
		n = e
		o = ae
		p = s
		q = d
		r = 0
		goto a
	}
	af = bZ
	goto q
r:
	m.StepsLeft = b - 1
	Fn7564(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	b2 = m.G1
	if b2 == aQ {
		l = E
		n = e
		o = af
		p = s
		q = d
		r = aQ
		goto a
	}
	goto s
t:
	aR = e + 16
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if b4&32 != 0 {
		goto ah
	}
	ag = aR
ai:
	if d != 0 {
		goto aj
	}
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = b6
	ah = ag
	goto u
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	ag = b5
	goto ai
aj:
	base.MemoryCopy(m, ag, E+s, d)
	goto ak
v:
	m.StepsLeft = b - 1
	Fn7561(m, F, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		l = F
		n = e
		o = ah
		p = s
		q = d
		r = 2
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = F
	B = e
	k = ca
	G = s
	V = d
	goto d
z:
	t = J
	y = ai
	aT = ai
	goto C
A:
	ce = *(*int32)(unsafe.Add(a, uint32(aj)))
	aS = ce
	goto B
D:
	aU = cb
	goto E
F:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 3) != 0 {
		goto al
	}
	ao = e
am:
	cO = m.G1
	if cO == 0 {
		z = ao
		ap = y
		goto e
	}
	j = ao
	goto G
al:
	ak = 0
	ch = m.G1
	if ch == 2 {
		goto an
	}
	L = t
	al = f
	aV = ak
	aW = ak
ao:
	cq = m.G1
	if cq == 2 {
		goto ap
	}
	aX = ak
aq:
	cx = m.G1
	if cx == 0 {
		goto ar
	}
	am = aV
	an = aW
as:
	cA = m.G1
	aY = 0
	if base.B2i32(cA == aY)|base.B2i32(aX == aY) != 0 {
		goto at
	}
	aZ = L
au:
	cD = m.G1
	if cD == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cN = m.G1
	if cN == 1 {
		l = f
		n = e
		o = t
		p = y
		q = d
		r = 3
		goto a
	}
	ao = a0
	goto am
an:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 16
	cl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(K)))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	co = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = cm
	al = cn
	aV = cp
	aW = co
	goto ao
aw:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = am
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	a0 = 0
	goto g
ap:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aX = cw
	goto aq
ar:
	cy = *(*int32)(unsafe.Add(a, _consts[13]))
	cz = *(*int32)(unsafe.Add(a, _consts[6]))
	am = cz
	an = cy
	goto as
at:
	m.StepsLeft = b - 1
	cB = Fn7527(m, am, L, al, an)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aw
	}
	aZ = cB
	goto au
av:
	a0 = aZ
	goto g
H:
	m.StepsLeft = b - 1
	cQ = Fn7528(m, j, f)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		l = f
		n = j
		o = t
		p = y
		q = d
		r = 4
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn7564(m, j)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		l = f
		n = j
		o = t
		p = y
		q = d
		r = 5
		goto a
	}
	goto K
L:
	a1 = j + 16
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cV&32 != 0 {
		goto ax
	}
	O = a1
ay:
	if f == 0 {
		z = j
		ap = O
		goto e
	}
	base.MemoryCopy(m, O, t, f)
	a2 = O
	goto M
ax:
	cW = *(*int32)(unsafe.Add(a, uint32(a1)))
	O = cW
	goto ay
N:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = cY + f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = base.B2i32(i < d-f)
	if i < d-f {
		U = cZ
		B = z
		k = A
		G = i
		V = d
		goto d
	}
	c0 = base.B2i32(i == 0)
	if i == 0 {
		U = c0
		B = z
		k = A
		G = i
		V = d
		goto d
	}
	a3 = A + 16
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if c1&32 != 0 {
		goto az
	}
	P = a3
aA:
	if A != 2 {
		goto aB
	}
	Q = 0
aC:
	if Q != 0 {
		goto aD
	}
aE:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = Q
	S = c4
	aq = i
	ar = P
	goto O
az:
	c2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	P = c2
	goto aA
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Q = c3 - i
	goto aC
aD:
	base.MemoryCopy(m, P, i+P, Q)
	goto aE
P:
	m.StepsLeft = b - 1
	Fn7561(m, S, R)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		l = R
		n = z
		o = S
		p = aq
		q = ar
		r = 6
		goto a
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = T + 16
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if c8&32 != 0 {
		goto aF
	}
	a5 = a4
aG:
	da = *(*int32)(unsafe.Add(a, uint32(T)+12))
	a6 = a5 + da
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a6
	a7 = a6
	a8 = T
	goto S
aF:
	c9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = c9
	goto aG
T:
	a9 = k + 16
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if dc&32 != 0 {
		goto aH
	}
	ba = a9
aI:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bc = ba + bb
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bc
	as = bc
	W = bb
	goto U
aH:
	dd = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = dd
	goto aI
V:
	X = 0
	df = m.G1
	if df == 2 {
		goto aJ
	}
	g = k
	bd = X
	be = X
aK:
	dn = m.G1
	if dn == 2 {
		goto aL
	}
	bf = X
aM:
	du = m.G1
	if du == 0 {
		goto aN
	}
	Y = bd
	au = be
	bh = X
aO:
	dv = m.G1
	if dv == 0 {
		goto aP
	}
	av = Y
	Z = au
aQ:
	dw = m.G1
	if Z != 0 {
		goto aR
	}
	bk = 1
aS:
	aw = 0
	dx = m.G1
	if base.B2i32(dx == aw)|base.B2i32(bf == aw) != 0 {
		goto aT
	}
	bl = aw
aU:
	if bl != 0 {
		goto aV
	}
	ax = av
aW:
	dA = m.G1
	if dA == 0 {
		goto aX
	}
	bm = ax
	bn = Z
aY:
	C = bm
	ay = bn
aZ:
	dE = m.G1
	if dE == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dS = m.G1
	if dS == 1 {
		l = as
		n = B
		o = k
		p = G
		q = W
		r = 7
		goto a
	}
	aB = H
	goto W
aJ:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 12
	dj = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(at)))
	dl = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(at)+8))
	g = dk
	bd = dl
	be = dm
	goto aK
a1:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = g
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = Z
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	H = 0
	goto b
aL:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bf = dt
	goto aM
aN:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = bg
	au = -17
	bh = base.B2i32(uint32(bg&532676608) < 12582912)
	goto aO
aP:
	if bh != 0 {
		C = Y
		ay = au
		goto aZ
	}
	bi = 127
	bj = int32(uint32(Y)>>22) & bi
	av = bj
	Z = base.B2i32(bj != bi)
	goto aQ
aR:
	bk = dw
	goto aS
aT:
	bl = bk
	goto aU
aV:
	m.StepsLeft = b - 1
	dy = Fn3568(m, g)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto a1
	}
	ax = dy
	goto aW
aX:
	m.StepsLeft = b - 1
	dB = Fn3575(m, ax)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, uint32(dB+12)))
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	bm = dD
	bn = -16 - dC
	goto aY
a0:
	if C&8192 == 0 {
		goto a2
	}
	if C&1073745920 != 0 {
		goto a3
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g+20)))
	H = dI
	goto b
a2:
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	if C&31 != 26 {
		goto c
	}
	if C&118810 == 53274 {
		goto c
	}
	if C&131072 != 0 {
		goto a4
	}
	bo = 1610612736
a5:
	az = bo
a6:
	bp = 66584576
	if az&bp != bp {
		goto a7
	}
	m.StepsLeft = b - 1
	dG = Fn4458(m, g)
	a = m.M
	b = m.StepsLeft
	H = dG + ay
	goto b
c:
	dF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	az = dF
	goto a6
a4:
	bo = 1879048193
	goto a5
a7:
	H = ay + (int32(uint32(az)>>17)&508 + 12)
	goto b
a3:
	dH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	H = dH
	goto b
X:
	bq = aB - W
	br = 16384
	if bq < br {
		goto a8
	}
	bs = br
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bs
	m.StepsLeft = b
	return B
a8:
	bs = bq
	goto a9
Y:
	m.StepsLeft = b - 1
	dV = Fn1353(m, c)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		l = aC
		n = aD
		o = aE
		p = aF
		q = aG
		r = 8
		goto a
	}
	bt = dV
	goto Z
aa:
	m.StepsLeft = b
	return bt
}
func Fn1430(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, fg, fh, fi, fj, fk, p, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var C, c6, c7, bS, U, u, c8, c9, q, fu, fv, fw, fx, fy, fz, fA int32
	var c, fB, fC, da, db, dc, r, aH, V, aI, fD, dd, de, aJ, W, X int32
	var fE, df, fF, dg, D, fG, fH, fI, fJ, fK, Y, fL, fM, fN, fO, fP int32
	var aK, dh, di, dj, dk, fQ, fR, fS, fT, fU, fV, fW, aL, fX, fY, dl int32
	var dm, dn, bT, fZ, f0, Z, aa, ab, aM, f1, do, aN, f2, dp, f3, f4 int32
	var ac, f5, dq, E, dr, f6, ds, aO, f7, f8, dt, f9, F, ga, bU, gb int32
	var du, gc, gd, bV, ge, gf, dv, gg, bW, bX, bY, bZ, gh, gi, gj, gk int32
	var gl, gm, ad, gn, gp, gq, dw, gr, b0, gs, ae, gt, dx, v, G, H int32
	var gu, dy, aP, aQ, gv, b1, gw, gx, gy, gz, gA, af, gB, gC, gD, gE int32
	var gF, w, aR, b2, dz, b3, gG, gH, gI, gJ, gK, gL, gM, aS, gN, gO int32
	var aT, aU, aV, gP, dA, gQ, gR, aW, gS, dB, gT, gU, gV, b4, aX, b5 int32
	var aY, gW, gX, dC, gY, aZ, gZ, g0, dD, g1, b6, b7, b8, b9, g2, g3 int32
	var g4, g5, g6, g7, ag, g8, g9, ha, dE, dF, hb, ca, hc, a0, cb, hd int32
	var cc, he, hf, hg, hh, hi, a1, hj, hk, hl, hm, a2, cd, dG, dH, hn int32
	var ho, hp, hq, hr, hs, ht, dI, hu, hv, hw, ce, cf, hx, dJ, hy, hz int32
	var dK, hA, hB, hC, hD, hE, hF, hG, a3, hH, hI, hJ, dL, hK, dM, ah int32
	var a4, a5, a6, a7, hL, hM, dN, hN, hO, cg, hP, n, ch, ci, cj, ck int32
	var hQ, I, hR, hS, hT, hU, hV, ai, hW, hX, hY, hZ, h0, dO, dP, dQ int32
	var cl, a8, h1, h2, h3, h4, h5, h6, h7, a9, h8, h9, dR, ia, ib, aj int32
	var ba, bb, ic, dS, id, dT, ie, ig, cm, ih, bc, ii, dU, bd, ij, ik int32
	var dV, il, ak, im, dW, dX, cn, co, in, io, ip, dY, iq, dZ, ir, cp int32
	var cq, cr, cs, is, it, iu, iv, iw, ix, al, iy, iz, iA, d0, iB, l int32
	var iC, d1, d2, d3, be, x, am, an, iD, d4, iE, J, iF, iG, iH, iI int32
	var iJ, ao, iK, iL, iM, iN, iO, bf, d5, d6, d7, d8, iP, iQ, iR, iS int32
	var iT, iU, iV, bg, iW, iX, d9, ea, eb, ct, iY, iZ, ap, aq, ar, bh int32
	var i0, ec, bi, i1, ed, i2, i3, as, i4, ee, K, ef, i5, eg, bj, i6 int32
	var i7, eh, i8, L, i9, cu, ja, ei, jb, jc, cv, jd, je, ej, jf, cw int32
	var cx, cy, cz, jg, jh, ji, jj, jk, jl, at, jm, jn, jo, ek, jp, cA int32
	var jq, au, jr, el, y, N, O, js, em, bk, bl, jt, cB, ju, jv, jw int32
	var jx, jy, av, jz, jA, jB, jC, jD, z, bm, cC, en, cD, jE, jF, jG int32
	var jH, jI, jJ, jK, bn, jL, jM, bo, bp, bq, jN, eo, jO, jP, br, jQ int32
	var ep, jR, jS, jT, cE, bs, cF, bt, jU, jV, eq, jW, bu, jX, jY, er int32
	var jZ, cG, cH, cI, cJ, j0, j1, j2, j3, j4, j5, aw, j6, j7, j8, es int32
	var j9, cK, ka, bv, cL, kb, cM, kc, kd, ke, kf, kg, bw, kh, ki, kj int32
	var kk, bx, cN, et, eu, kl, km, kn, ko, kp, kq, kr, ev, ks, kt, ku int32
	var cO, cP, kv, ew, kw, kx, ex, ky, kz, kA, kB, kC, kD, kE, by, kF int32
	var kG, kH, ey, kI, ez, ax, bz, bA, bB, A, kJ, kK, kL, eA, kM, kN int32
	var eB, cQ, eC, eD, eE, bC, kO, cR, eF, eG, s, bD, B, ay, kP, eH int32
	var kQ, P, kR, kS, kT, kU, kV, az, kW, kX, kY, kZ, k0, bE, eI, eJ int32
	var eK, eL, k1, k2, k3, k4, k5, k6, k7, bF, k8, k9, eM, eN, eO, cS int32
	var la, lb, aA, aB, aC, bG, lc, eP, bH, ld, eQ, le, lf, aD, lg, eR int32
	var Q, eS, lh, eT, bI, li, lj, eU, lk, R, ll, cT, lm, eV, ln, lo int32
	var cU, lp, lq, eW, lr, cV, cW, cX, cY, ls, lt, lu, lv, lw, lx, aE int32
	var ly, lz, lA, eX, lB, cZ, lC, bJ, lD, eY, S, T, lE, eZ, lF, e0 int32
	var lG, lH, lI, lJ, lK, e1, lL, lM, aF, e2, lN, lO, lP, lQ, lR, lS int32
	var lT, e3, lU, lV, c0, lW, e4, lX, lY, e5, lZ, l1, l2, l3, l4, l5 int32
	var l6, e6, l7, l8, l9, e7, ma, c1, mb, aG, mc, bK, md, c2, me, mf int32
	var mg, mh, mi, bL, mj, mk, ml, mm, bM, c3, e8, e9, mn, mo, mp, mq int32
	var mr, ms, mt, fa, mu, mv, mw, c4, c5, mx, fb, my, mz, fc, mA, mB int32
	var mC, mD, mE, mF, mG, bN, mH, mI, mJ, fd, mK, fe, bO, bP, bQ, bR int32
	var mL, mM, mN, mO, mP, ff, mQ, d, e, f, g, h, i, j, k, mR int32
	var mS, mT, mU, mV, mW, t, mX, mY, mZ int32
	_ = mM
	o = 0
	fg = m.G1
	if fg == 2 {
		goto u
	}
	C = l0
	c6 = o
	c7 = o
	bS = o
	U = o
	u = o
	c8 = o
	c9 = o
	q = o
v:
	fu = m.G1
	if fu == 2 {
		goto w
	}
	c = o
x:
	fB = m.G1
	if fB == 0 {
		goto y
	}
	r = c6
	aH = c7
	V = c8
	aI = c9
z:
	fD = m.G1
	if fD == 0 {
		goto A
	}
	aJ = C
	W = aH
	X = bS
B:
	fE = m.G1
	if X != 0 {
		goto C
	}
	df = 1
D:
	if df != 0 {
		goto E
	}
	ae = aJ
F:
	gt = m.G1
	if gt == 0 {
		goto G
	}
	v = W
	G = X
	H = U
H:
	gu = m.G1
	if gu == 0 {
		goto I
	}
	aP = ae
	aQ = r
J:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(c == 1) != 0 {
		goto K
	}
	ca = aP
L:
	hc = m.G1
	if hc == 0 {
		ah = ca
		a4 = aQ
		a5 = v
		a6 = G
		a7 = H
		goto h
	}
	a0 = ca
	cb = aQ
M:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(c == 2) != 0 {
		goto N
	}
	dM = a0
O:
	ah = dM
	a4 = cb
	a5 = v
	a6 = G
	a7 = H
h:
	hL = m.G1
	if hL == 0 {
		goto P
	}
Q:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(c == 3) != 0 {
		goto R
	}
	cg = a7
S:
	hP = m.G1
	if hP == 0 {
		ff = cg
		goto T
	}
	n = ah
	ch = a4
	ci = a5
	cj = a6
	ck = cg
U:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(c == 4) != 0 {
		goto V
	}
	l = ck
W:
	iC = m.G1
	if iC == 0 {
		goto X
	}
	be = ch
	x = ci
	am = cj
	an = u
Y:
	iD = m.G1
	if an != 0 {
		goto Z
	}
	d4 = 1
aa:
	if d4 != 0 {
		goto ab
	}
	au = be
ac:
	jr = m.G1
	if jr == 0 {
		goto ad
	}
	y = am
	N = an
	O = q
ae:
	js = m.G1
	if js == 0 {
		goto af
	}
	bk = au
	bl = x
ag:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(c == 6) != 0 {
		goto ah
	}
	cK = bk
ai:
	ka = m.G1
	if ka == 0 {
		ax = cK
		bz = bl
		bA = y
		bB = N
		A = O
		goto i
	}
	bv = cK
	cL = bl
aj:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(c == 7) != 0 {
		goto ak
	}
	ez = bv
al:
	ax = ez
	bz = cL
	bA = y
	bB = N
	A = O
i:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(c == 8) != 0 {
		goto am
	}
	eA = ax
an:
	kM = m.G1
	if kM == 0 {
		goto ao
	}
	eB = n
ap:
	cQ = eB
	eC = eA
	eD = bz
	eE = bA
	bC = bB
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = m.G1
	if kO == 0 {
		goto ar
	}
	s = cQ
	bD = eC
	B = eD
	ay = eE
as:
	kP = m.G1
	if ay != 0 {
		goto at
	}
	eH = 1
au:
	if eH != 0 {
		goto av
	}
	bJ = bD
aw:
	lD = m.G1
	if lD == 0 {
		goto ax
	}
	S = ay
	T = bC
ay:
	lE = m.G1
	if T != 0 {
		goto az
	}
	eZ = 1
aA:
	if eZ != 0 {
		goto aB
	}
	aG = bJ
aC:
	mc = m.G1
	if mc != 0 {
		goto aD
	}
	bK = B - aG
aE:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(c == 11) != 0 {
		goto aF
	}
	fe = aG
aG:
	bO = fe
	bP = bK
	bQ = S
	bR = T
j:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(c == 12) != 0 {
		goto aH
	}
aI:
	mO = m.G1
	if mO == 0 {
		goto aJ
	}
aK:
	ff = l
T:
	mQ = m.G1
	if mQ == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 36
	fk = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(p)))
	fm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(p)+28))
	fs = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ft = *(*int32)(unsafe.Add(a, uint32(p)+4))
	C = fl
	c6 = ft
	c7 = fm
	bS = fn
	U = fo
	u = fp
	c8 = fq
	c9 = fr
	q = fs
	goto v
a:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = k
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = j
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 36
	m.StepsLeft = b
	return 0
w:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	c = fA
	goto x
y:
	fC = m.G0
	da = fC - 16
	m.G0 = da
	db = *(*int32)(unsafe.Add(a, uint32(C)+32))
	dc = C + 8
	r = db
	aH = base.B2i32(db != dc)
	V = da
	aI = dc
	goto z
A:
	if aH != 0 {
		n = C
		ch = r
		ci = aH
		cj = bS
		ck = U
		goto U
	}
	dd = *(*int32)(unsafe.Add(a, uint32(C)))
	de = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = dd
	W = de
	X = base.B2i32(dd != de)
	goto B
C:
	df = fE
	goto D
E:
	fF = m.G1
	dg = 0
	if base.B2i32(fF == dg)|base.B2i32(c == dg) != 0 {
		goto aM
	}
	b0 = aJ
aN:
	gs = m.G1
	if gs == 0 {
		ah = b0
		a4 = r
		a5 = W
		a6 = X
		a7 = U
		goto h
	}
	ae = b0
	goto F
aM:
	D = 0
	fG = m.G1
	if fG == 2 {
		goto aO
	}
	aK = D
	dh = D
	di = D
	dj = D
	dk = D
aP:
	fQ = m.G1
	if fQ == 2 {
		goto aQ
	}
	aL = D
aR:
	fX = m.G1
	if fX == 0 {
		goto aS
	}
	Z = dh
	aa = di
	ab = dj
	aM = dk
aT:
	f1 = m.G1
	if f1 == 0 {
		goto aU
	}
	aN = aK
aV:
	f2 = m.G1
	dp = 0
	if base.B2i32(f2 == dp)|base.B2i32(aL == dp) != 0 {
		goto aW
	}
	ac = Z
aX:
	f5 = m.G1
	if f5 == 0 {
		goto aY
	}
	E = aN
	dr = ac
aZ:
	f6 = m.G1
	if f6 == 0 {
		goto a0
	}
	aO = dr
a1:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(aL == 1) != 0 {
		goto a2
	}
	F = aO
a3:
	ga = m.G1
	if ga == 0 {
		goto a4
	}
	bU = aa
a5:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(aL == 2) != 0 {
		goto a6
	}
	bV = E
a7:
	ge = m.G1
	if ge == 0 {
		goto a8
	}
a9:
	dv = F
ba:
	gg = m.G1
	if gg == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gr = m.G1
	if gr == 1 {
		d = aJ
		e = r
		f = W
		g = X
		h = U
		i = u
		j = q
		k = 0
		goto a
	}
	b0 = dw
	goto aN
aO:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 20
	fK = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(Y)))
	fM = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aK = fL
	dh = fP
	di = fM
	dj = fN
	dk = fO
	goto aP
b:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bZ
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bW
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aM
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 20
	dw = 0
	goto k
aQ:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	aL = fW
	goto aR
aS:
	fY = m.G0
	dl = fY - 16
	m.G0 = dl
	dm = aK + 17
	dn = 24
	if uint32(dn) < uint32(dm) {
		goto bc
	}
	bT = dn
bd:
	m.StepsLeft = b - 1
	fZ = Fn4579(m, bT)
	a = m.M
	b = m.StepsLeft
	f0 = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = base.B2i32(fZ == 0)
	aa = bT
	ab = dl
	aM = f0
	goto aT
bc:
	bT = dm
	goto bd
aU:
	if Z != 0 {
		E = aK
		dr = Z
		goto aZ
	}
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = do
	aN = do
	goto aV
aW:
	m.StepsLeft = b - 1
	f3 = Fn4462(m, aN, aM, 5, aa)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		bW = aN
		bX = Z
		bY = aa
		bZ = 0
		goto b
	}
	ac = f3
	goto aX
aY:
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+16))) = uint8(dq)
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = dq
	dv = ac
	goto ba
a0:
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ds
	aO = ds
	goto a1
a2:
	m.StepsLeft = b - 1
	f8 = Fn4462(m, aO, aM, 8197, 24)
	a = m.M
	b = m.StepsLeft
	dt = 1
	f9 = m.G1
	if f9 == dt {
		bW = E
		bX = aO
		bY = aa
		bZ = dt
		goto b
	}
	F = f8
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(F+20))) = E
	*(*int64)(unsafe.Add(a, uint32(F+12))) = 0
	bU = F + 16
	goto a5
a6:
	du = 1
	m.StepsLeft = b - 1
	gc = Fn4617(m, E, du)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == du {
		bW = E
		bX = F
		bY = bU
		bZ = 2
		goto b
	}
	bV = gc
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	gf = 0
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(gf)
	goto a9
bb:
	m.G0 = ab + 16
	dw = dv
	goto k
G:
	dx = *(*int32)(unsafe.Add(a, uint32(r)+16))
	v = W - ae
	G = base.B2i32(dx == 0)
	H = dx
	goto H
I:
	if G != 0 {
		a0 = ae
		cb = r
		goto M
	}
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	aP = ae - dy
	aQ = dy
	goto J
K:
	b1 = 0
	gw = m.G1
	if gw == 2 {
		goto be
	}
	w = H
	aR = aP
	b2 = v
	dz = b1
	b3 = b1
bf:
	gG = m.G1
	if gG == 2 {
		goto bg
	}
	aS = b1
bh:
	gN = m.G1
	if gN == 0 {
		goto bi
	}
	aU = b2
	aV = dz
bj:
	gP = m.G1
	dA = 0
	if base.B2i32(gP == dA)|base.B2i32(aS == dA) != 0 {
		goto bk
	}
	aW = aR
bl:
	gS = m.G1
	if gS == 0 {
		goto bm
	}
	aX = aW
	b5 = aU
	aY = b3
bn:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(aS == 1) != 0 {
		goto bo
	}
	aZ = b5
bp:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(aS == 2) != 0 {
		goto bq
	}
br:
	dD = aZ
bs:
	g1 = m.G1
	if g1 == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dF = 1
	hb = m.G1
	if hb == dF {
		d = aP
		e = aQ
		f = v
		g = G
		h = H
		i = u
		j = q
		k = dF
		goto a
	}
	ca = dE
	goto L
be:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 20
	gA = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(af)))
	gC = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(af)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(af)+4))
	w = gB
	aR = gF
	b2 = gC
	dz = gD
	b3 = gE
	goto bf
c:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = b9
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = w
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = b8
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 20
	dE = 0
	goto l
bg:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	aS = gM
	goto bh
bi:
	gO = m.G0
	aT = gO - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = b2
	aU = aT + 12
	aV = aT
	goto bj
bk:
	m.StepsLeft = b - 1
	gQ = Fn7623(m, w, aR, aU)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		b6 = aR
		b7 = aU
		b8 = b3
		b9 = 0
		goto c
	}
	aW = gQ
	goto bl
bm:
	if aW == 0 {
		goto bu
	}
	dB = w + 16
	gT = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if gU&32 != 0 {
		goto bv
	}
	b4 = dB
bw:
	aX = aW - b4
	b5 = b4
	aY = gT
	goto bn
bu:
	dD = 2
	goto bs
bv:
	gV = *(*int32)(unsafe.Add(a, uint32(dB)))
	b4 = gV
	goto bw
bo:
	m.StepsLeft = b - 1
	gX = Fn7622(m, w, aX, aY)
	a = m.M
	b = m.StepsLeft
	dC = 1
	gY = m.G1
	if gY == dC {
		b6 = aX
		b7 = b5
		b8 = aY
		b9 = dC
		goto c
	}
	aZ = gX
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn7608(m, aZ, w)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		b6 = aX
		b7 = aZ
		b8 = aY
		b9 = 2
		goto c
	}
	goto br
bt:
	m.G0 = aV + 16
	dE = dD
	goto l
N:
	cc = 0
	he = m.G1
	if he == 2 {
		goto bx
	}
	a2 = a0
	cd = v
	dG = cc
	dH = cc
by:
	hn = m.G1
	if hn == 2 {
		goto bz
	}
	dI = cc
bA:
	hu = m.G1
	if hu == 0 {
		goto bB
	}
	ce = dG
	cf = dH
bC:
	hx = m.G1
	dJ = 0
	if base.B2i32(hx == dJ)|base.B2i32(dI == dJ) != 0 {
		goto bD
	}
	dK = a2
bE:
	hA = m.G1
	if hA == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hK = m.G1
	if hK == 1 {
		d = a0
		e = cb
		f = v
		g = G
		h = H
		i = u
		j = q
		k = 2
		goto a
	}
	dM = dL
	goto O
bx:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 16
	hi = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(a1)))
	hk = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = hj
	cd = hk
	dG = hm
	dH = hl
	goto by
bG:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = 0
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ce
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 16
	dL = 0
	goto m
bz:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	dI = ht
	goto bA
bB:
	hv = *(*int32)(unsafe.Add(a, _consts[13]))
	hw = *(*int32)(unsafe.Add(a, _consts[6]))
	ce = hw
	cf = hv
	goto bC
bD:
	m.StepsLeft = b - 1
	hy = Fn7527(m, ce, a2, cd, cf)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		goto bG
	}
	dK = hy
	goto bE
bF:
	dL = dK
	goto m
P:
	*(*int32)(unsafe.Add(a, uint32(V))) = ah
	goto Q
R:
	dN = 1
	m.StepsLeft = b - 1
	hN = Fn3065(m, dN, V)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == dN {
		d = ah
		e = a4
		f = a5
		g = a6
		h = a7
		i = u
		j = q
		k = 3
		goto a
	}
	cg = hN
	goto S
V:
	I = 0
	hR = m.G1
	if hR == 2 {
		goto bH
	}
	dO = I
	dP = I
	dQ = I
	cl = I
	a8 = I
bI:
	h1 = m.G1
	if h1 == 2 {
		goto bJ
	}
	a9 = I
bK:
	h8 = m.G1
	if h8 == 0 {
		goto bL
	}
	aj = dO
	ba = dP
	bb = dQ
bM:
	ic = m.G1
	if ba != 0 {
		goto bN
	}
	dS = 1
bO:
	if dS != 0 {
		goto bP
	}
	bc = aj
bQ:
	ii = m.G1
	if ii == 0 {
		goto bR
	}
	bd = ba
bS:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(a9 == 1) != 0 {
		goto bT
	}
	ak = bc
bU:
	im = m.G1
	if im == 0 {
		goto bV
	}
	cn = bd
	co = a8
bW:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(a9 == 2) != 0 {
		goto bX
	}
	dY = cl
bY:
	iq = m.G1
	if iq == 0 {
		goto bZ
	}
b0:
	dZ = ak
b1:
	ir = m.G1
	if ir == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iB = m.G1
	if iB == 1 {
		d = n
		e = ch
		f = ci
		g = cj
		h = ck
		i = u
		j = q
		k = 4
		goto a
	}
	l = d0
	goto W
bH:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 20
	hV = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = *(*int32)(unsafe.Add(a, uint32(ai)))
	hX = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	dO = hW
	dP = hX
	dQ = hY
	cl = h0
	a8 = hZ
	goto bI
d:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = cs
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cp
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = cl
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 20
	d0 = 0
	goto n
bJ:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	a9 = h7
	goto bK
bL:
	h9 = m.G0
	dR = h9 - 16
	m.G0 = dR
	ia = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	ib = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	aj = ia
	ba = base.B2i32(ib == 0)
	bb = dR
	goto bM
bN:
	dS = ic
	goto bO
bP:
	id = m.G1
	dT = 0
	if base.B2i32(id == dT)|base.B2i32(a9 == dT) != 0 {
		goto b3
	}
	cm = aj
b4:
	ih = m.G1
	if ih == 0 {
		dZ = cm
		goto b1
	}
	bc = cm
	goto bQ
b3:
	m.StepsLeft = b - 1
	ie = Fn4463(m, aj, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		cp = aj
		cq = ba
		cr = a8
		cs = 0
		goto d
	}
	cm = ie
	goto b4
bR:
	dU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = dU
	bd = dU
	goto bS
bT:
	m.StepsLeft = b - 1
	ik = Fn4462(m, bd, bc, 7, 24)
	a = m.M
	b = m.StepsLeft
	dV = 1
	il = m.G1
	if il == dV {
		cp = bc
		cq = bd
		cr = a8
		cs = dV
		goto d
	}
	ak = ik
	goto bU
bV:
	dW = ak + 20
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = ak + 12
	*(*int64)(unsafe.Add(a, uint32(dX))) = 0
	cn = dW
	co = dX
	goto bW
bX:
	m.StepsLeft = b - 1
	io = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		cp = ak
		cq = cn
		cr = co
		cs = 2
		goto d
	}
	dY = io
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	*(*int32)(unsafe.Add(a, uint32(cn))) = dY
	goto b0
b2:
	m.G0 = bb + 16
	d0 = dZ
	goto n
X:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	be = d1
	x = d2
	am = d3
	an = base.B2i32(d1 != d3)
	goto Y
Z:
	d4 = iD
	goto aa
ab:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(c == 5) != 0 {
		goto b5
	}
	cA = be
b6:
	jq = m.G1
	if jq == 0 {
		ax = cA
		bz = x
		bA = am
		bB = an
		A = q
		goto i
	}
	au = cA
	goto ac
b5:
	J = 0
	iF = m.G1
	if iF == 2 {
		goto b7
	}
	bf = J
	d5 = J
	d6 = J
	d7 = J
	d8 = J
b8:
	iP = m.G1
	if iP == 2 {
		goto b9
	}
	bg = J
ca:
	iW = m.G1
	if iW == 0 {
		goto cb
	}
	ap = d5
	aq = d6
	ar = d7
	bh = d8
cc:
	i0 = m.G1
	if i0 == 0 {
		goto cd
	}
	bi = bf
ce:
	i1 = m.G1
	ed = 0
	if base.B2i32(i1 == ed)|base.B2i32(bg == ed) != 0 {
		goto cf
	}
	as = ap
cg:
	i4 = m.G1
	if i4 == 0 {
		goto ch
	}
	K = bi
	ef = as
ci:
	i5 = m.G1
	if i5 == 0 {
		goto cj
	}
	bj = ef
ck:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(bg == 1) != 0 {
		goto cl
	}
	L = bj
cm:
	i9 = m.G1
	if i9 == 0 {
		goto cn
	}
	cu = aq
co:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(bg == 2) != 0 {
		goto cp
	}
	cv = K
cq:
	jd = m.G1
	if jd == 0 {
		goto cr
	}
cs:
	ej = L
ct:
	jf = m.G1
	if jf == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jp = m.G1
	if jp == 1 {
		d = n
		e = be
		f = x
		g = am
		h = l
		i = an
		j = q
		k = 5
		goto a
	}
	cA = ek
	goto b6
b7:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 20
	iJ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(ao)))
	iL = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bf = iK
	d5 = iO
	d6 = iL
	d7 = iM
	d8 = iN
	goto b8
e:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = cz
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cw
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bh
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 20
	ek = 0
	goto o
b9:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	bg = iV
	goto ca
cb:
	iX = m.G0
	d9 = iX - 16
	m.G0 = d9
	ea = bf + 17
	eb = 24
	if uint32(eb) < uint32(ea) {
		goto cv
	}
	ct = eb
cw:
	m.StepsLeft = b - 1
	iY = Fn4579(m, ct)
	a = m.M
	b = m.StepsLeft
	iZ = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = base.B2i32(iY == 0)
	aq = ct
	ar = d9
	bh = iZ
	goto cc
cv:
	ct = ea
	goto cw
cd:
	if ap != 0 {
		K = bf
		ef = ap
		goto ci
	}
	ec = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ec
	bi = ec
	goto ce
cf:
	m.StepsLeft = b - 1
	i2 = Fn4462(m, bi, bh, 5, aq)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		cw = bi
		cx = ap
		cy = aq
		cz = 0
		goto e
	}
	as = i2
	goto cg
ch:
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(as+16))) = uint8(ee)
	*(*int32)(unsafe.Add(a, uint32(as+12))) = ee
	ej = as
	goto ct
cj:
	eg = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = eg
	bj = eg
	goto ck
cl:
	m.StepsLeft = b - 1
	i7 = Fn4462(m, bj, bh, 8197, 24)
	a = m.M
	b = m.StepsLeft
	eh = 1
	i8 = m.G1
	if i8 == eh {
		cw = K
		cx = bj
		cy = aq
		cz = eh
		goto e
	}
	L = i7
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(L+20))) = K
	*(*int64)(unsafe.Add(a, uint32(L+12))) = 0
	cu = L + 16
	goto co
cp:
	ei = 1
	m.StepsLeft = b - 1
	jb = Fn4617(m, K, ei)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == ei {
		cw = K
		cx = L
		cy = cu
		cz = 2
		goto e
	}
	cv = jb
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	je = 0
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(je)
	goto cs
cu:
	m.G0 = ar + 16
	ek = ej
	goto o
ad:
	el = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = am - au
	N = el
	O = base.B2i32(el == 0)
	goto ae
af:
	if O != 0 {
		bv = au
		cL = x
		goto aj
	}
	em = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = au - em
	bl = em
	goto ag
ah:
	cB = 0
	ju = m.G1
	if ju == 2 {
		goto cx
	}
	z = N
	bm = bk
	cC = y
	en = cB
	cD = cB
cy:
	jE = m.G1
	if jE == 2 {
		goto cz
	}
	bn = cB
cA:
	jL = m.G1
	if jL == 0 {
		goto cB
	}
	bp = cC
	bq = en
cC:
	jN = m.G1
	eo = 0
	if base.B2i32(jN == eo)|base.B2i32(bn == eo) != 0 {
		goto cD
	}
	br = bm
cE:
	jQ = m.G1
	if jQ == 0 {
		goto cF
	}
	bs = br
	cF = bp
	bt = cD
cG:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(bn == 1) != 0 {
		goto cH
	}
	bu = cF
cI:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(bn == 2) != 0 {
		goto cJ
	}
cK:
	er = bu
cL:
	jZ = m.G1
	if jZ == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	j9 = m.G1
	if j9 == 1 {
		d = n
		e = bk
		f = bl
		g = y
		h = l
		i = N
		j = O
		k = 6
		goto a
	}
	cK = es
	goto ai
cx:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 20
	jy = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = *(*int32)(unsafe.Add(a, uint32(av)))
	jA = *(*int32)(unsafe.Add(a, uint32(av)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(av)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(av)+16))
	jD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	z = jz
	bm = jD
	cC = jA
	en = jB
	cD = jC
	goto cy
f:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = cJ
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = z
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = cI
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 20
	es = 0
	goto p
cz:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	bn = jK
	goto cA
cB:
	jM = m.G0
	bo = jM - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = cC
	bp = bo + 12
	bq = bo
	goto cC
cD:
	m.StepsLeft = b - 1
	jO = Fn7623(m, z, bm, bp)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		cG = bm
		cH = bp
		cI = cD
		cJ = 0
		goto f
	}
	br = jO
	goto cE
cF:
	if br == 0 {
		goto cN
	}
	ep = z + 16
	jR = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if jS&32 != 0 {
		goto cO
	}
	cE = ep
cP:
	bs = br - cE
	cF = cE
	bt = jR
	goto cG
cN:
	er = 2
	goto cL
cO:
	jT = *(*int32)(unsafe.Add(a, uint32(ep)))
	cE = jT
	goto cP
cH:
	m.StepsLeft = b - 1
	jV = Fn7622(m, z, bs, bt)
	a = m.M
	b = m.StepsLeft
	eq = 1
	jW = m.G1
	if jW == eq {
		cG = bs
		cH = cF
		cI = bt
		cJ = eq
		goto f
	}
	bu = jV
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn7608(m, bu, z)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		cG = bs
		cH = bu
		cI = bt
		cJ = 2
		goto f
	}
	goto cK
cM:
	m.G0 = bq + 16
	es = er
	goto p
ak:
	cM = 0
	kc = m.G1
	if kc == 2 {
		goto cQ
	}
	bx = bv
	cN = y
	et = cM
	eu = cM
cR:
	kl = m.G1
	if kl == 2 {
		goto cS
	}
	ev = cM
cT:
	ks = m.G1
	if ks == 0 {
		goto cU
	}
	cO = et
	cP = eu
cV:
	kv = m.G1
	ew = 0
	if base.B2i32(kv == ew)|base.B2i32(ev == ew) != 0 {
		goto cW
	}
	ex = bx
cX:
	ky = m.G1
	if ky == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kI = m.G1
	if kI == 1 {
		d = n
		e = bv
		f = cL
		g = y
		h = l
		i = N
		j = O
		k = 7
		goto a
	}
	ez = ey
	goto al
cQ:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 16
	kg = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(bw)))
	ki = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	bx = kh
	cN = ki
	et = kk
	eu = kj
	goto cR
cZ:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = 0
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bx
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cO
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 16
	ey = 0
	goto q
cS:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ev = kr
	goto cT
cU:
	kt = *(*int32)(unsafe.Add(a, _consts[13]))
	ku = *(*int32)(unsafe.Add(a, _consts[6]))
	cO = ku
	cP = kt
	goto cV
cW:
	m.StepsLeft = b - 1
	kw = Fn7527(m, cO, bx, cN, cP)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		goto cZ
	}
	ex = kw
	goto cX
cY:
	ey = ex
	goto q
am:
	m.StepsLeft = b - 1
	kK = Fn3077(m, l, ax)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		d = n
		e = ax
		f = bz
		g = bA
		h = l
		i = bB
		j = A
		k = 8
		goto a
	}
	eA = kK
	goto an
ao:
	kN = *(*int32)(unsafe.Add(a, uint32(n)+32))
	eB = kN
	goto ap
ar:
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(cR)))
	s = cR
	bD = eG
	B = eF
	ay = base.B2i32(eF != eG)
	goto as
at:
	eH = kP
	goto au
av:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(c == 9) != 0 {
		goto c0
	}
	cZ = bD
c1:
	lC = m.G1
	if lC == 0 {
		bO = cZ
		bP = B
		bQ = ay
		bR = bC
		goto j
	}
	bJ = cZ
	goto aw
c0:
	P = 0
	kR = m.G1
	if kR == 2 {
		goto c2
	}
	bE = P
	eI = P
	eJ = P
	eK = P
	eL = P
c3:
	k1 = m.G1
	if k1 == 2 {
		goto c4
	}
	bF = P
c5:
	k8 = m.G1
	if k8 == 0 {
		goto c6
	}
	aA = eI
	aB = eJ
	aC = eK
	bG = eL
c7:
	lc = m.G1
	if lc == 0 {
		goto c8
	}
	bH = bE
c9:
	ld = m.G1
	eQ = 0
	if base.B2i32(ld == eQ)|base.B2i32(bF == eQ) != 0 {
		goto da
	}
	aD = aA
db:
	lg = m.G1
	if lg == 0 {
		goto dc
	}
	Q = bH
	eS = aD
dd:
	lh = m.G1
	if lh == 0 {
		goto de
	}
	bI = eS
df:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(bF == 1) != 0 {
		goto dg
	}
	R = bI
dh:
	ll = m.G1
	if ll == 0 {
		goto di
	}
	cT = aB
dj:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(bF == 2) != 0 {
		goto dk
	}
	cU = Q
dl:
	lp = m.G1
	if lp == 0 {
		goto dm
	}
dn:
	eW = R
do:
	lr = m.G1
	if lr == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lB = m.G1
	if lB == 1 {
		d = s
		e = bD
		f = B
		g = ay
		h = l
		i = bC
		j = A
		k = 9
		goto a
	}
	cZ = eX
	goto c1
c2:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 20
	kV = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(kV)))
	kW = *(*int32)(unsafe.Add(a, uint32(az)))
	kX = *(*int32)(unsafe.Add(a, uint32(az)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(az)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(az)+16))
	k0 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bE = kW
	eI = k0
	eJ = kX
	eK = kY
	eL = kZ
	goto c3
g:
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = cY
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 4
	lx = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cV
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = bG
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 20
	eX = 0
	goto r
c4:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	bF = k7
	goto c5
c6:
	k9 = m.G0
	eM = k9 - 16
	m.G0 = eM
	eN = bE + 17
	eO = 24
	if uint32(eO) < uint32(eN) {
		goto dq
	}
	cS = eO
dr:
	m.StepsLeft = b - 1
	la = Fn4579(m, cS)
	a = m.M
	b = m.StepsLeft
	lb = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = base.B2i32(la == 0)
	aB = cS
	aC = eM
	bG = lb
	goto c7
dq:
	cS = eN
	goto dr
c8:
	if aA != 0 {
		Q = bE
		eS = aA
		goto dd
	}
	eP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = eP
	bH = eP
	goto c9
da:
	m.StepsLeft = b - 1
	le = Fn4462(m, bH, bG, 5, aB)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		cV = bH
		cW = aA
		cX = aB
		cY = 0
		goto g
	}
	aD = le
	goto db
dc:
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+16))) = uint8(eR)
	*(*int32)(unsafe.Add(a, uint32(aD+12))) = eR
	eW = aD
	goto do
de:
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = eT
	bI = eT
	goto df
dg:
	m.StepsLeft = b - 1
	lj = Fn4462(m, bI, bG, 8197, 24)
	a = m.M
	b = m.StepsLeft
	eU = 1
	lk = m.G1
	if lk == eU {
		cV = Q
		cW = bI
		cX = aB
		cY = eU
		goto g
	}
	R = lj
	goto dh
di:
	*(*int32)(unsafe.Add(a, uint32(R+20))) = Q
	*(*int64)(unsafe.Add(a, uint32(R+12))) = 0
	cT = R + 16
	goto dj
dk:
	eV = 1
	m.StepsLeft = b - 1
	ln = Fn4617(m, Q, eV)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == eV {
		cV = Q
		cW = R
		cX = cT
		cY = 2
		goto g
	}
	cU = ln
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	lq = 0
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(lq)
	goto dn
dp:
	m.G0 = aC + 16
	eX = eW
	goto r
ax:
	eY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	S = eY
	T = base.B2i32(eY == 0)
	goto ay
az:
	eZ = lE
	goto aA
aB:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(c == 10) != 0 {
		goto ds
	}
	c1 = bJ
dt:
	mb = m.G1
	if mb == 0 {
		bO = c1
		bP = B
		bQ = S
		bR = T
		goto j
	}
	aG = c1
	goto aC
ds:
	e0 = 0
	lG = m.G1
	if lG == 2 {
		goto du
	}
	aF = S
	e2 = e0
dv:
	lN = m.G1
	if lN == 2 {
		goto dw
	}
	e3 = e0
dx:
	lU = m.G1
	if lU == 0 {
		goto dy
	}
	c0 = e2
dz:
	lW = m.G1
	e4 = 0
	if base.B2i32(lW == e4)|base.B2i32(e3 == e4) != 0 {
		goto dA
	}
	e5 = aF
dB:
	lZ = m.G1
	if lZ == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ma = m.G1
	if ma == 1 {
		d = s
		e = bJ
		f = B
		g = S
		h = l
		i = T
		j = A
		k = 10
		goto a
	}
	c1 = e7
	goto dt
du:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 8
	lK = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(lK)))
	lL = *(*int32)(unsafe.Add(a, uint32(e1)))
	lM = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	aF = lL
	e2 = lM
	goto dv
dD:
	l1 = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 4
	l6 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = aF
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = c0
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 8
	e7 = 0
	goto s
dw:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 4
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	e3 = lT
	goto dx
dy:
	m.StepsLeft = b - 1
	lV = Fn6057(m, aF)
	a = m.M
	b = m.StepsLeft
	c0 = lV
	goto dz
dA:
	m.StepsLeft = b - 1
	lX = Fn7557(m, c0, aF)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		goto dD
	}
	e5 = lX
	goto dB
dC:
	e7 = e5
	goto s
aD:
	bK = B
	goto aE
aF:
	c2 = 0
	me = m.G1
	if me == 2 {
		goto dE
	}
	bM = aG
	c3 = bK
	e8 = c2
	e9 = c2
dF:
	mn = m.G1
	if mn == 2 {
		goto dG
	}
	fa = c2
dH:
	mu = m.G1
	if mu == 0 {
		goto dI
	}
	c4 = e8
	c5 = e9
dJ:
	mx = m.G1
	fb = 0
	if base.B2i32(mx == fb)|base.B2i32(fa == fb) != 0 {
		goto dK
	}
	fc = bM
dL:
	mA = m.G1
	if mA == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	mK = m.G1
	if mK == 1 {
		d = s
		e = aG
		f = bK
		g = S
		h = l
		i = T
		j = A
		k = 11
		goto a
	}
	fe = fd
	goto aG
dE:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 16
	mi = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(mi)))
	mj = *(*int32)(unsafe.Add(a, uint32(bL)))
	mk = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	mm = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	bM = mj
	c3 = mk
	e8 = mm
	e9 = ml
	goto dF
dN:
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = 0
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 4
	mG = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = c4
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 16
	fd = 0
	goto t
dG:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 4
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	fa = mt
	goto dH
dI:
	mv = *(*int32)(unsafe.Add(a, _consts[13]))
	mw = *(*int32)(unsafe.Add(a, _consts[6]))
	c4 = mw
	c5 = mv
	goto dJ
dK:
	m.StepsLeft = b - 1
	my = Fn7527(m, c4, bM, c3, c5)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		goto dN
	}
	fc = my
	goto dL
dM:
	fd = fc
	goto t
aH:
	m.StepsLeft = b - 1
	mM = Fn3077(m, l, bO)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		d = s
		e = bO
		f = bP
		g = bQ
		h = l
		i = bR
		j = A
		k = 12
		goto a
	}
	goto aI
aJ:
	mP = base.B2i32(s != aI)
	if s != aI {
		cQ = s
		eC = mP
		eD = bP
		eE = bQ
		bC = bR
		goto aq
	}
	goto aK
aL:
	m.G0 = V + 16
	m.StepsLeft = b
	return ff
}
func Fn1631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aD, aE, aF, aG, aH, r, aI, aJ, aK, aL, aM, l, p, Y, Z int32
	var aa, aN, aO, aP, aQ, aR, aS, aT, d, aU, aV, ab, x, e, y, aW int32
	var aX, I, J, ac, ad, s, z, K, c, aY, aZ, ae, a0, a1, af, A int32
	var a2, ag, q, t, a3, a4, a5, a6, a7, a8, ah, a9, ba, B, ai, bb int32
	var bc, bd, be, bf, bg, bh, aj, bi, bj, ak, n, al, bk, L, bl, am int32
	var N, bm, an, bn, ao, bo, bp, bq, br, bs, bt, bu, ap, bv, bw, bx int32
	var aq, ar, by, O, bz, as, bA, bB, bC, bD, bE, bF, bG, at, bH, bI int32
	var bJ, bK, bL, bM, bN, au, bO, bP, C, bQ, av, bR, bS, P, bT, bU int32
	var bV, bW, bX, bY, aw, bZ, b0, b1, b2, b3, ax, b4, f, b5, b6, u int32
	var b7, ay, b8, b9, ca, Q, cb, R, cc, cd, ce, az, D, E, cf, cg int32
	var ch, S, ci, cj, v, ck, aA, cl, cm, cn, T, co, U, cp, cq, cr int32
	var aB, F, G, cs, ct, cu, cv, H, V, W, X, cw, aC, cx, cy, g int32
	var h, i, j, k, cz, cA, cB, cC, cD, cE, w, cF, cG, cH int32
	_ = ct
	o = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	l = l0
	p = l1
	Y = l2
	Z = o
	aa = o
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	d = o
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	x = Y
	e = Z
	y = aa
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	s = l
	z = p
	K = x
	c = y
l:
	aY = m.G1
	if aY|z == 0 {
		A = s >> 1
		goto m
	}
	aZ = m.G1
	ae = 0
	if base.B2i32(aZ == ae)|base.B2i32(d == ae) != 0 {
		goto n
	}
	af = s
o:
	A = af
m:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	q = z
	t = K
q:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
	O = A
s:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
	f = O
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	u = t
w:
	b7 = m.G1
	if u != 0 {
		goto x
	}
	ay = 1
y:
	if ay != 0 {
		goto z
	}
	R = u
A:
	cc = m.G1
	if cc == 0 {
		goto B
	}
	D = q
	E = R
C:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 4) != 0 {
		goto D
	}
	S = D
E:
	ci = m.G1
	if ci == 0 {
		goto F
	}
	v = E
G:
	ck = m.G1
	if v != 0 {
		goto H
	}
	aA = 1
I:
	if aA != 0 {
		goto J
	}
	U = v
K:
	cp = m.G1
	if cp == 0 {
		goto L
	}
	F = S
	G = U
M:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(d == 6) != 0 {
		goto N
	}
O:
	cv = m.G1
	if cv == 0 {
		goto P
	}
	H = f
	V = F
	W = G
	X = c
b:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 7) != 0 {
		goto Q
	}
R:
	cy = m.G1
	if cy == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l = aI
	p = aM
	Y = aJ
	Z = aK
	aa = aL
	goto f
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = k
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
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
	d = aT
	goto h
i:
	aV = m.G0
	ab = aV - 16
	m.G0 = ab
	x = 1
	e = ab
	y = base.B2i32(l <= 0)
	goto j
k:
	if y != 0 {
		H = l
		V = p
		W = x
		X = y
		goto b
	}
	if l != 1 {
		goto T
	}
	I = 0
	J = x
U:
	ac = base.B2i32(J == 0)
	if J == 0 {
		H = l
		V = p
		W = ac
		X = I
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	s = ad
	z = base.B2i32(ad&1 == 0)
	K = ac
	c = I
	goto l
T:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	I = base.B2i32(aX&-3 != 0)
	J = base.B2i32(l == 2)
	goto U
n:
	m.StepsLeft = b - 1
	a0 = Fn5901(m, s)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		g = s
		h = z
		i = K
		j = c
		k = 0
		goto a
	}
	af = a0
	goto o
p:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	q = e + 12
	t = e + 8
	goto q
r:
	a4 = m.G1
	if a4 == 2 {
		goto V
	}
	B = A
	ai = o
W:
	bb = m.G1
	if bb == 2 {
		goto X
	}
	aj = o
Y:
	bi = m.G1
	if bi == 0 {
		goto Z
	}
	n = ai
	al = o
aa:
	bk = m.G1
	if bk == 0 {
		goto ab
	}
	N = B
ac:
	bm = m.G1
	an = 0
	if base.B2i32(bm == an)|base.B2i32(aj == an) != 0 {
		goto ad
	}
ae:
	ao = N
af:
	bo = m.G1
	if bo == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = 1
	by = m.G1
	if by == ar {
		g = A
		h = q
		i = t
		j = c
		k = ar
		goto a
	}
	O = aq
	goto s
V:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ba = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	B = a9
	ai = ba
	goto W
ah:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = N
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = n
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
	aq = 0
	goto c
X:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	aj = bh
	goto Y
Z:
	bj = m.G0
	ak = bj - 16
	m.G0 = ak
	n = ak
	al = base.B2i32(9 < uint32(B))
	goto aa
ab:
	if al != 0 {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16947300
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25656
		*(*int32)(unsafe.Add(a, uint32(n))) = 16871545
		N = 21
		goto ac
	}
	L = B << 2
	bl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	am = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	if c != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	ao = 0
	goto af
ai:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15]))) = am
	goto aj
ad:
	m.StepsLeft = b - 1
	Fn1658(m, 21, 16913046, n)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto ah
	}
	goto ae
ag:
	m.G0 = n + 16
	aq = ao
	goto c
t:
	as = 0
	bA = m.G1
	if bA == 2 {
		goto ak
	}
	at = as
al:
	bH = m.G1
	if bH == 2 {
		goto am
	}
	au = as
an:
	bO = m.G1
	if bO == 0 {
		goto ao
	}
	C = at
ap:
	bQ = m.G1
	av = 0
	if base.B2i32(bQ == av)|base.B2i32(au == av) != 0 {
		goto aq
	}
	P = C
ar:
	bT = m.G1
	if bT == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b4 = m.G1
	if b4 == 1 {
		g = O
		h = q
		i = t
		j = c
		k = 2
		goto a
	}
	f = ax
	goto u
ak:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	at = bG
	goto al
at:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + aw
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = C
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + aw
	ax = 0
	goto d
am:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	au = bN
	goto an
ao:
	bP = *(*int32)(unsafe.Add(a, _consts[17]))
	C = bP
	goto ap
aq:
	m.StepsLeft = b - 1
	bR = Fn4463(m, C, 8, 40)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto at
	}
	P = bR
	goto ar
as:
	*(*int64)(unsafe.Add(a, uint32(P+12))) = 2
	ax = P
	goto d
v:
	b6 = *(*int32)(unsafe.Add(a, _consts[18]))
	u = b6
	goto w
x:
	ay = b7
	goto y
z:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(d == 3) != 0 {
		goto au
	}
	Q = u
av:
	cb = m.G1
	if cb == 0 {
		goto aw
	}
ax:
	R = Q
	goto A
au:
	m.StepsLeft = b - 1
	b9 = Fn7939(m, 16790046, 7)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		g = f
		h = q
		i = u
		j = c
		k = 3
		goto a
	}
	Q = b9
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[18])) = Q
	goto ax
B:
	m.StepsLeft = b - 1
	cd = Fn7945(m, R)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = 1
	D = cd
	E = ce<<(uint(az)%32) | az
	goto C
D:
	m.StepsLeft = b - 1
	cg = Fn4775(m, f, D, E)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		g = f
		h = D
		i = E
		j = c
		k = 4
		goto a
	}
	S = cg
	goto E
F:
	cj = *(*int32)(unsafe.Add(a, _consts[19]))
	v = cj
	goto G
H:
	aA = ck
	goto I
J:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(d == 5) != 0 {
		goto ay
	}
	T = v
az:
	co = m.G1
	if co == 0 {
		goto aA
	}
aB:
	U = T
	goto K
ay:
	m.StepsLeft = b - 1
	cm = Fn7939(m, 16828202, 9)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		g = f
		h = S
		i = v
		j = c
		k = 5
		goto a
	}
	T = cm
	goto az
aA:
	*(*int32)(unsafe.Add(a, _consts[19])) = T
	goto aB
L:
	m.StepsLeft = b - 1
	cq = Fn7945(m, U)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = 1
	F = cq
	G = cr<<(uint(aB)%32) | aB
	goto M
N:
	m.StepsLeft = b - 1
	ct = Fn4775(m, f, F, G)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		g = f
		h = F
		i = G
		j = c
		k = 6
		goto a
	}
	goto O
P:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
Q:
	aC = 1
	m.StepsLeft = b - 1
	Fn8601(m, H, aC, 2)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == aC {
		g = H
		h = V
		i = W
		j = X
		k = 7
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1637(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a7, a8, a9, ba, bb, z, bc, bd, be, bf, c, r, al, s, bg int32
	var bh, bi, bj, bk, bl, bm, e, bn, p, bo, bp, am, an, T, i, t int32
	var bq, A, U, V, br, ao, bs, bt, ap, bu, aq, bv, q, bw, bx, W int32
	var B, C, by, bz, bA, bB, bC, bD, f, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, g, ar, as, at, au, av, aw, ax, bM, bN, bO, bP, bQ, bR, bS int32
	var ay, bT, az, X, aA, bU, Y, aB, aC, aD, aE, D, u, v, aF, aG int32
	var E, bV, bW, Z, aH, aI, aJ, aa, F, G, H, ab, bX, aK, aL, ac int32
	var bY, aM, bZ, b0, b1, aN, aO, I, b2, aP, ad, b3, aQ, b4, aR, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, h, cd, ce, cf, aS, cg, ch, w, x int32
	var y, ci, cj, ck, J, K, L, cl, cm, cn, co, cp, cq, cr, cs, N int32
	var ct, cu, cv, cw, cx, cy, cz, ae, cA, aT, cB, cC, O, cD, cE, aU int32
	var cF, aV, cG, aW, aX, cH, cI, cJ, cK, cL, aY, cM, cN, cO, cP, cQ int32
	var aZ, cR, P, cS, cT, cU, af, ag, ah, ai, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, Q, c3, c4, c5, c6, c7, c8, c9, aj, da, a0, db, dc, R int32
	var dd, de, a1, df, a2, dg, a3, a4, dh, di, dj, dk, dl, a5, dm, dn int32
	var do, dp, dq, a6, dr, ak, ds, dt, du, j, k, l, n, o, dv, dw int32
	var dx, dy, dz, dA, S, dB, dC, dD int32
	var dE int64
	d = 0
	a7 = m.G1
	if a7 == 2 {
		goto i
	}
	c = l0
	r = d
	al = d
	s = d
j:
	bg = m.G1
	if bg == 2 {
		goto k
	}
	e = d
l:
	bn = m.G1
	if bn != 0 {
		goto m
	}
	p = base.B2i32(c == 0)
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	T = r
	i = p
	t = s
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	V = T
r:
	br = m.G1
	ao = 0
	if base.B2i32(br == ao)|base.B2i32(e == ao) != 0 {
		goto s
	}
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	ap = V
v:
	bu = m.G1
	if bu == 0 {
		goto w
	}
	B = ap
	C = t
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	w = B
	x = i
	y = C
b:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	J = w
	K = x
	L = y
E:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	P = c
G:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	cU = m.G1
	if cU == 0 {
		goto J
	}
	af = P
	ag = J
	ah = K
	ai = L
K:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	ak = af
M:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
O:
	du = m.G1
	if du == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	be = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c = bc
	r = be
	al = bd
	s = bf
	goto j
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = o
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = n
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
	m.StepsLeft = b
	return 0
k:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	e = bm
	goto l
m:
	p = al
	goto n
o:
	if p != 0 {
		w = r
		x = p
		y = s
		goto b
	}
	if c&3 != 0 {
		w = r
		x = p
		y = s
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp&31 != 12 {
		w = r
		x = p
		y = s
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = am & -2
	T = an
	i = an
	t = am
	goto p
q:
	A = T
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17925240 {
		ap = A
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if U != 0 {
		A = U
		goto Q
	}
	V = U
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, i, 17925240)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		j = c
		k = V
		l = i
		n = t
		o = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aq = c + 20
	if t&1 == 0 {
		goto R
	}
	q = aq
S:
	bw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+52)))
	if bx&2 != 0 {
		J = q
		K = i
		L = t
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if W == 0 {
		af = c
		ag = q
		ah = i
		ai = W
		goto K
	}
	B = q
	C = W
	goto x
R:
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = bv
	goto S
y:
	bz = m.G1
	if bz == 2 {
		goto T
	}
	g = C
	ar = d
	as = d
	at = d
	au = d
	av = d
	aw = d
	ax = d
U:
	bM = m.G1
	if bM == 2 {
		goto V
	}
	ay = d
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
	X = as
	aA = ax
Y:
	bU = m.G1
	if bU == 0 {
		goto Z
	}
	aB = X
	aC = at
	aD = au
aa:
	aE = ar
	D = aB
	u = aC
	v = aD
	aF = av
	aG = aw
	E = aA
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	F = aE
	G = v
	H = aF
	ab = aG
ad:
	bX = m.G1
	if bX|ab == 0 {
		goto ae
	}
	ac = ab
af:
	bY = m.G1
	aM = 0
	if base.B2i32(bY == aM)|base.B2i32(ay == aM) != 0 {
		goto ag
	}
ah:
	b0 = m.G1
	if b0 == 0 {
		goto ai
	}
	aN = E
aj:
	aO = ac
	I = aN
ak:
	b2 = m.G1
	if b2 == 0 {
		goto al
	}
am:
	aQ = G
an:
	b4 = m.G1
	if b4 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 32
	bD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g = bE
	ar = bL
	as = bF
	at = bG
	au = bH
	av = bI
	aw = bJ
	ax = bK
	goto U
c:
	aS = 1
	cg = m.G1
	if cg == aS {
		j = c
		k = B
		l = i
		n = C
		o = aS
		goto a
	}
	goto z
ap:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = F
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 32
	goto c
V:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ay = bS
	goto W
X:
	az = int32(*(*int16)(unsafe.Add(a, uint32(g)+16)))
	X = base.B2i32(0 < az)
	aA = az
	goto Y
Z:
	if X != 0 {
		Y = 0
		aB = Y
		aC = Y
		aD = Y
		goto aa
	}
	aQ = 0
	goto an
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(g)+100))
	Z = bW + D
	aH = Z + 16
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if aI&4 == 0 {
		aa = v
		goto d
	}
	dE = *(*int64)(unsafe.Add(a, uint32(Z)))
	if 1 < uint64(dE) {
		aa = v
		goto d
	}
	if 30 < uint32(u) {
		goto aq
	}
	aJ = int32(1) << (uint(u) % 32)
ar:
	aa = v | aJ
d:
	F = aH
	G = aa
	H = Z
	ab = aI & 36864
	goto ad
aq:
	aJ = -2147483648
	goto ar
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(H+24)))
	aL = base.B2i32(aK == 0)
	if aK == 0 {
		aO = aL
		I = E
		goto ak
	}
	ac = aL
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1789(m, H)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ap
	}
	goto ah
ai:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	aN = b1
	goto aj
al:
	aP = 1
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(aP)
	ad = u + aP
	b3 = base.B2i32(ad < base.I32_extend16_s(I))
	if ad < base.I32_extend16_s(I) {
		aE = F
		D = D + 40
		u = ad
		v = G
		aF = b3
		aG = aO
		E = I
		goto ab
	}
	goto am
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(g)+220))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+224))
	if b5&(aQ^aR)^aR != 0 {
		goto as
	}
at:
	goto c
as:
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+152)) = uint8(b6)
	goto at
A:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	m.StepsLeft = b
	return c
B:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16793025)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		j = c
		k = w
		l = x
		n = y
		o = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cm = m.G1
	if cm == 2 {
		goto au
	}
	N = 16839278
av:
	ct = m.G1
	if ct == 2 {
		goto aw
	}
	ae = 0
ax:
	cA = m.G1
	aT = 0
	if base.B2i32(cA == aT)|base.B2i32(ae == aT) != 0 {
		goto ay
	}
	O = N
az:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(ae == 1) != 0 {
		goto aA
	}
	aV = O
aB:
	cG = m.G1
	if cG == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cR = m.G1
	if cR == 1 {
		j = c
		k = J
		l = K
		n = L
		o = 3
		goto a
	}
	P = aZ
	goto G
au:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	N = cs
	goto av
f:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aX
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aY
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aW
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + aY
	aZ = 0
	goto e
aw:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	ae = cz
	goto ax
ay:
	m.StepsLeft = b - 1
	cB = Fn7547(m, N)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		aW = N
		aX = 0
		goto f
	}
	O = cB
	goto az
aA:
	m.StepsLeft = b - 1
	cE = Fn8435(m, O)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cF = m.G1
	if cF == aU {
		aW = O
		aX = aU
		goto f
	}
	aV = cE
	goto aB
aC:
	aZ = aV
	goto e
H:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16873724, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		j = P
		k = J
		l = K
		n = L
		o = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cW = m.G1
	if cW == 2 {
		goto aD
	}
	Q = 16839278
aE:
	c3 = m.G1
	if c3 == 2 {
		goto aF
	}
	aj = 0
aG:
	da = m.G1
	a0 = 0
	if base.B2i32(da == a0)|base.B2i32(aj == a0) != 0 {
		goto aH
	}
	R = Q
aI:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(aj == 1) != 0 {
		goto aJ
	}
	a2 = R
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dr = m.G1
	if dr == 1 {
		j = af
		k = ag
		l = ah
		n = ai
		o = 5
		goto a
	}
	ak = a6
	goto M
aD:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	Q = c2
	goto aE
h:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = a4
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + a5
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = a3
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + a5
	a6 = 0
	goto g
aF:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aj = c9
	goto aG
aH:
	m.StepsLeft = b - 1
	db = Fn7547(m, Q)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		a3 = Q
		a4 = 0
		goto h
	}
	R = db
	goto aI
aJ:
	m.StepsLeft = b - 1
	de = Fn8435(m, R)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	df = m.G1
	if df == a1 {
		a3 = R
		a4 = a1
		goto h
	}
	a2 = de
	goto aK
aL:
	a6 = a2
	goto g
N:
	m.StepsLeft = b - 1
	Fn3993(m, ak, 16792079, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = ak
		k = ag
		l = ah
		n = ai
		o = 6
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aW, aX, aY, aZ, a0, u, a1, a2, a3, a4, a5, a6, y, am, an int32
	var ao, ap, aq, a7, a8, a9, ba, bb, bc, bd, f, be, ar, Z, G, bf int32
	var as, bg, aa, bh, at, au, e, g, h, c, av, ab, bi, H, bj, I int32
	var aw, ac, ad, i, bk, ax, bl, ae, bm, ay, bn, bo, J, bp, az, bq int32
	var aA, br, bs, bt, bu, aB, bv, bw, aC, aD, aE, k, bx, aF, by, af int32
	var bz, aG, aH, aI, z, aJ, d, bA, aK, K, l, bB, bC, L, bD, bE int32
	var N, bF, bG, bH, ag, bI, bJ, bK, bL, bM, aL, aM, aN, ah, bN, bO int32
	var O, bP, bQ, P, Q, bR, bS, bT, bU, bV, ai, aO, bW, A, v, B int32
	var j, aj, ak, bX, aP, w, R, bY, bZ, S, b0, b1, T, b2, b3, b4 int32
	var al, b5, b6, b7, b8, b9, aQ, aR, aS, ca, cb, U, cc, cd, aT, ce int32
	var cf, V, W, X, C, D, Y, cg, ch, ci, aU, cj, aV, E, ck, n int32
	var o, p, q, r, s, t, cl, cm, cn, co, cp, cq, x, cr, cs, ct int32
	_, _, _, _ = bJ, bL, b6, b8
	F = 0
	aW = m.G1
	if aW == 2 {
		goto e
	}
	y = l0
	am = l1
	an = l2
	ao = F
	ap = F
	aq = F
f:
	a7 = m.G1
	if a7 == 2 {
		goto g
	}
	f = F
h:
	be = m.G1
	if be == 0 {
		goto i
	}
	Z = ao
	G = ap
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	at = Z
	au = aq
l:
	e = y
	g = am
	h = an
	c = at
	av = G
	ab = au
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi != 0 {
		goto n
	}
	H = base.B2i32(h == 0)
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	ad = H
	i = ab
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	ae = ad
s:
	bm = m.G1
	ay = 0
	if base.B2i32(bm == ay)|base.B2i32(f == ay) != 0 {
		goto t
	}
	J = ae
u:
	bp = m.G1
	if J != 0 {
		goto v
	}
	az = 1
w:
	if az != 0 {
		goto x
	}
y:
	bv = m.G1
	if bv == 0 {
		goto z
	}
	aD = g
A:
	aE = aD
	k = J
B:
	bx = m.G1
	if bx == 0 {
		goto C
	}
	aG = e
	aH = c
D:
	aI = aG
	z = aE
	aJ = h
	d = aH
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto F
	}
	K = aI
	l = aJ
G:
	bB = m.G1
	if bB == 0 {
		goto H
	}
	L = K
I:
	bD = m.G1
	if bD == 0 {
		goto J
	}
	N = L
K:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	ag = z
M:
	bI = m.G1
	if bI == 0 {
		goto N
	}
	aM = N
O:
	aN = aM
	ah = ag
P:
	bN = m.G1
	if bN == 0 {
		goto Q
	}
	O = aN
R:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 3) != 0 {
		goto S
	}
T:
	P = O
	Q = ah
U:
	bR = m.G1
	if bR == 0 {
		goto V
	}
W:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
Y:
	bV = m.G1
	if bV == 0 {
		goto Z
	}
	aO = d
aa:
	bW = m.G1
	if bW == 0 {
		E = k
		goto b
	}
	A = P
	v = Q
	B = l
	j = aO
	aj = k
	ak = i
c:
	bX = m.G1
	if bX == 0 {
		goto ab
	}
	w = aj
	R = ak
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	S = R
ae:
	b0 = m.G1
	if b0 == 0 {
		goto af
	}
	T = S
ag:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
	al = T
ai:
	b5 = m.G1
	if b5 == 0 {
		goto aj
	}
	aR = al
ak:
	aS = aR
al:
	ca = m.G1
	if ca == 0 {
		goto am
	}
	U = aS
an:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 6) != 0 {
		goto ao
	}
ap:
	aT = U
aq:
	ce = m.G1
	if ce == 0 {
		goto ar
	}
as:
	V = A
	W = v
	X = B
	C = j
	D = w
	Y = aT
d:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 7) != 0 {
		goto at
	}
au:
	ci = m.G1
	if ci == 0 {
		goto av
	}
aw:
	cj = m.G1
	if cj != 0 {
		goto ax
	}
	aV = 0
ay:
	E = aV
b:
	ck = m.G1
	if ck == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	y = a1
	am = a6
	an = a2
	ao = a3
	ap = a4
	aq = a5
	goto f
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = t
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 24
	m.StepsLeft = b
	return 0
g:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	f = bd
	goto h
i:
	ar = 0
	Z = base.B2i32(y == ar)
	G = ar
	goto j
k:
	if Z != 0 {
		E = G
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bg
	aa = *(*int32)(unsafe.Add(a, uint32(as)+8))
	bh = base.B2i32(aa == 0)
	if aa == 0 {
		E = G
		goto b
	}
	at = aa
	au = bh
	goto l
n:
	H = av
	goto o
p:
	if H != 0 {
		A = e
		v = g
		B = h
		j = c
		aj = H
		ak = ab
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aw = I & 1
	if aw != 0 {
		A = e
		v = g
		B = h
		j = c
		aj = I
		ak = aw
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ac {
	case 0, 2:
	default:
		V = e
		W = g
		X = h
		C = c
		D = I
		Y = ac
		goto d
	}
	ad = base.B2i32(I&64 == 0)
	i = ac
	goto q
r:
	if ad == 0 {
		goto aA
	}
	ax = base.B2i32(i != 2)
	if ax == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
aC:
	ae = ax
	goto s
aA:
	aE = g
	k = 2835
	goto B
aB:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bl)
	goto aC
t:
	m.StepsLeft = b - 1
	bn = Fn2010(m, c)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		n = e
		o = g
		p = h
		q = c
		r = ae
		s = i
		t = 0
		goto a
	}
	J = bn
	goto u
v:
	az = bp
	goto w
x:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 1) != 0 {
		goto aD
	}
aE:
	bs = m.G1
	if bs == 0 {
		goto aF
	}
	goto y
aD:
	m.StepsLeft = b - 1
	Fn2011(m, c)
	a = m.M
	b = m.StepsLeft
	aA = 1
	br = m.G1
	if br == aA {
		n = e
		o = g
		p = h
		q = c
		r = J
		s = i
		t = aA
		goto a
	}
	goto aE
aF:
	bt = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aB = bu & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aB)
	V = e
	W = g
	X = h
	C = c
	D = aB
	Y = i
	goto d
z:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aC = bw & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aC)
	aD = aC
	goto A
C:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = by
	af = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	bz = base.B2i32(af == 0)
	if af == 0 {
		E = k
		goto b
	}
	aG = bz
	aH = af
	goto D
F:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = base.B2i32(aK == 0)
	l = aK
	goto G
H:
	if K != 0 {
		P = K
		Q = z
		goto U
	}
	bC = *(*int32)(unsafe.Add(a, _consts[20]))
	L = base.B2i32(bC == 0)
	goto I
J:
	if L != 0 {
		aN = L
		ah = z
		goto P
	}
	bE = *(*int32)(unsafe.Add(a, _consts[21]))
	N = bE
	goto K
L:
	m.StepsLeft = b - 1
	bG = m.T0[N].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		n = N
		o = z
		p = l
		q = d
		r = k
		s = i
		t = 2
		goto a
	}
	ag = bG
	goto M
N:
	bJ = 18699368
	bK = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bK - ag
	bL = 18699404
	bM = *(*int32)(unsafe.Add(a, _consts[22]))
	aL = bM - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aL
	aM = aL
	goto O
Q:
	bO = *(*int32)(unsafe.Add(a, _consts[23]))
	O = bO
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		n = O
		o = ah
		p = l
		q = d
		r = k
		s = i
		t = 3
		goto a
	}
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	bS = 4
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	goto W
X:
	m.StepsLeft = b - 1
	Fn2011(m, d)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		n = P
		o = Q
		p = l
		q = d
		r = k
		s = i
		t = 4
		goto a
	}
	goto Y
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ai != 0 {
		aI = P
		z = Q
		aJ = l
		d = ai
		goto E
	}
	aO = ai
	goto aa
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = aP
	R = base.B2i32(aP == 0)
	goto ac
ad:
	if R != 0 {
		aT = R
		goto aq
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[20]))
	S = base.B2i32(bZ == 0)
	goto ae
af:
	if S != 0 {
		aS = S
		goto al
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[21]))
	T = b1
	goto ag
ah:
	m.StepsLeft = b - 1
	b3 = m.T0[T].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		n = A
		o = v
		p = B
		q = j
		r = w
		s = T
		t = 5
		goto a
	}
	al = b3
	goto ai
aj:
	b6 = 18699368
	b7 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = b7 - al
	b8 = 18699404
	b9 = *(*int32)(unsafe.Add(a, _consts[22]))
	aQ = b9 - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aQ
	aR = aQ
	goto ak
am:
	cb = *(*int32)(unsafe.Add(a, _consts[23]))
	U = cb
	goto an
ao:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		n = A
		o = v
		p = B
		q = j
		r = w
		s = U
		t = 6
		goto a
	}
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	cf = 4
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	goto as
at:
	m.StepsLeft = b - 1
	Fn2011(m, C)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		n = V
		o = W
		p = X
		q = C
		r = D
		s = Y
		t = 7
		goto a
	}
	goto au
av:
	aU = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if aU != 0 {
		e = V
		g = W
		h = X
		c = aU
		av = D
		ab = Y
		goto m
	}
	goto aw
ax:
	aV = D
	goto ay
az:
	m.StepsLeft = b
	return E
}
func Fn1850(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bs, bt, bu, bv, bw, n, bx, by, bz, bA, bB, bC, bD, c, ai int32
	var aG, aH, aI, aJ, r, bE, bF, bG, bH, bI, bJ, bK, d, bL, bM, aK int32
	var aL, aM, bN, H, e, s, f, bO, u, bP, aN, aO, bQ, bR, bS, bT int32
	var bU, aP, bV, t, bW, bX, bY, bZ, b0, b1, b2, aQ, b3, b4, b5, aR int32
	var aS, aj, b6, aT, b7, b8, b9, ca, cb, cc, cd, ce, cf, aU, cg, ch int32
	var ci, cj, ck, I, cl, cm, aV, cn, co, v, cp, cq, cr, aW, cs, ak int32
	var ct, aX, cu, cv, J, cw, cx, cy, aY, K, cz, L, cA, aZ, cB, a0 int32
	var cC, al, N, O, w, cD, am, P, a1, a2, an, a3, cE, ao, Q, R int32
	var cF, a4, cG, cH, cI, cJ, cK, S, cL, cM, cN, cO, ap, aq, x, a5 int32
	var cP, cQ, cR, cS, cT, cU, cV, a6, cW, cX, ar, as, cY, a7, cZ, c0 int32
	var a8, c1, c2, c3, c4, c5, c6, c7, T, c8, c9, da, a9, db, U, dc int32
	var dd, V, de, df, dg, ba, dh, y, W, at, di, dj, dk, dl, bb, X int32
	var dm, dn, do, dp, bc, Y, bd, z, A, dq, be, B, dr, ds, dt, Z int32
	var du, dv, p, dw, aa, ab, dx, bf, dy, dz, dA, dB, dC, ac, dD, dE int32
	var dF, dG, au, av, C, bg, dH, dI, dJ, dK, dL, dM, dN, bh, dO, dP int32
	var aw, ax, dQ, bi, dR, dS, bj, dT, dU, dV, dW, dX, dY, dZ, ad, d0 int32
	var d1, d2, bk, d3, ay, d4, ae, az, d5, d6, d7, aA, d8, af, d9, bl int32
	var ea, eb, ec, ed, ee, ag, ef, eg, eh, ei, aB, aC, D, bm, ej, ek int32
	var el, em, en, eo, ep, bn, eq, er, aD, aE, es, bo, et, eu, bp, ev int32
	var ew, ex, ey, ez, eA, eB, ah, eC, eD, eE, bq, eF, br, E, F, eG int32
	var g, h, i, j, k, l, eH, eI, eJ, eK, eL, eM, o, eN, eO, eP int32
	var eQ, G, eR, aF int64
	q = 0
	bs = m.G1
	if bs == 2 {
		goto g
	}
	c = l0
	G = l1
	ai = l2
	aG = q
	aH = q
	aI = q
	aJ = q
	r = q
h:
	bE = m.G1
	if bE == 2 {
		goto i
	}
	d = q
j:
	bL = m.G1
	if bL == 0 {
		goto k
	}
	H = aG
	e = aH
	s = aI
	f = aJ
l:
	bO = m.G1
	if bO == 0 {
		goto m
	}
	u = H
n:
	bP = m.G1
	aN = 0
	if base.B2i32(bP == aN)|base.B2i32(d == aN) != 0 {
		goto o
	}
p:
	ck = m.G1
	if ck == 0 {
		aV = u
		goto q
	}
	I = u
r:
	cl = m.G1
	if cl == 0 {
		goto s
	}
t:
	aV = I
q:
	cn = m.G1
	if cn == 0 {
		goto u
	}
	v = aV
v:
	cp = m.G1
	if cp == 0 {
		goto w
	}
x:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	ak = v
z:
	ct = m.G1
	if ct == 0 {
		K = ak
		goto A
	}
	aX = ak
B:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	J = aX
D:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 2) != 0 {
		goto E
	}
	aY = J
F:
	K = aY
A:
	cz = m.G1
	if cz != 0 {
		goto G
	}
	L = base.B2i32(K != 100)
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	al = K
	N = e
	O = L
	w = r
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	ao = al
	Q = N
	R = O
L:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
	U = Q
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	V = ao
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	ba = V
R:
	dh = m.G1
	if dh == 0 {
		goto S
	}
	y = ba
	W = U
	at = R
T:
	di = m.G1
	if di == 0 {
		goto U
	}
	Y = y
	bd = W
	z = at
	A = w
V:
	dq = m.G1
	if dq == 0 {
		goto W
	}
	B = bd
X:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	Z = Y
Z:
	du = m.G1
	if du == 0 {
		goto aa
	}
	p = c
ab:
	dw = m.G1
	if dw == 0 {
		goto ac
	}
	aa = Z
	ab = B
ad:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	ay = ab
af:
	d4 = m.G1
	if d4 == 0 {
		E = aa
		F = ay
		goto b
	}
	ae = aa
	az = ay
ag:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
	aA = az
ai:
	d8 = m.G1
	if d8 == 0 {
		goto aj
	}
	af = aA
ak:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 8) != 0 {
		goto al
	}
	br = af
am:
	E = ae
	F = br
b:
	eG = m.G1
	if eG == 0 {
		goto an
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
	n = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	by = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+32))
	eQ = *(*int64)(unsafe.Add(a, uint32(n)+4))
	c = bx
	G = eQ
	ai = by
	aG = bz
	aH = bA
	aI = bB
	aJ = bC
	r = bD
	goto h
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = l
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = k
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 36
	m.StepsLeft = b
	return 0
i:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	d = bK
	goto j
k:
	bM = m.G0
	aK = bM - 48
	m.G0 = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+57)))
	H = aM
	e = aL
	s = base.B2i32(bN&144 == 0)
	f = aK
	goto l
m:
	if s != 0 {
		I = H
		goto r
	}
	u = H + 40
	goto n
o:
	aO = 0
	bQ = m.G1
	if bQ == 2 {
		goto ao
	}
	t = u
	aF = G
ap:
	bW = m.G1
	if bW == 2 {
		goto aq
	}
	aQ = aO
ar:
	b3 = m.G1
	b4 = m.G1
	if b4 != 0 {
		goto as
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	aR = base.B2i32(b5&144 == 0)
at:
	if aR != 0 {
		goto au
	}
	aS = 1
av:
	aj = 0
	b6 = m.G1
	if base.B2i32(b6 == aj)|base.B2i32(aQ == aj) != 0 {
		goto aw
	}
	aT = aj
ax:
	if aT != 0 {
		goto ay
	}
az:
	b8 = m.G1
	if b8 == 0 {
		goto aA
	}
c:
	cj = m.G1
	if cj == 1 {
		g = c
		h = u
		i = e
		j = s
		k = r
		l = 0
		goto a
	}
	goto p
ao:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(aP)))
	eR = *(*int64)(unsafe.Add(a, uint32(aP)+4))
	t = bV
	aF = eR
	goto ap
aB:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = t
	*(*int64)(unsafe.Add(a, uint32(aU)+4)) = aF
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	goto c
aq:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aQ = b2
	goto ar
as:
	aR = aO
	goto at
au:
	aS = b3
	goto av
aw:
	aT = aS
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1730(m, t)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto aB
	}
	goto az
aA:
	b9 = 4
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(b9)
	*(*int64)(unsafe.Add(a, uint32(t))) = aF
	goto c
s:
	cm = 4
	*(*uint16)(unsafe.Add(a, uint32(I)+56)) = uint16(cm)
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = G
	goto t
u:
	co = *(*int32)(unsafe.Add(a, uint32(e)+32))
	v = base.B2i32(co < 5)
	goto v
w:
	if v != 0 {
		aX = v
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 4
	goto x
y:
	m.StepsLeft = b - 1
	cr = Fn1731(m, e)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cs = m.G1
	if cs == aW {
		g = c
		h = v
		i = e
		j = s
		k = r
		l = aW
		goto a
	}
	ak = cr
	goto z
C:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = cv
	goto D
E:
	m.StepsLeft = b - 1
	cx = Fn1714(m, J)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		g = c
		h = J
		i = e
		j = s
		k = r
		l = 2
		goto a
	}
	aY = cx
	goto F
G:
	L = s
	goto H
I:
	if L != 0 {
		Y = K
		bd = e
		z = L
		A = r
		goto V
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+96))
	a0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+54)))
	al = 16849294
	N = a0
	O = aZ
	w = base.B2i32(uint32(cC) <= uint32(aZ))
	goto J
K:
	if w == 0 {
		goto aC
	}
	an = al
	a3 = O
aD:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	ao = an
	Q = cE
	R = a3
	goto L
aC:
	am = N + O<<2 + 84
	P = *(*int32)(unsafe.Add(a, uint32(am)))
	if 11 < uint32(P) {
		y = P
		W = N
		at = am
		goto T
	}
	if P == 7 {
		goto aE
	}
	a1 = 16829678
aF:
	if P != 0 {
		goto aG
	}
	a2 = 16849294
aH:
	an = a2
	a3 = am
	goto aD
aE:
	a1 = 16852276
	goto aF
aG:
	a2 = a1
	goto aH
M:
	a4 = 0
	cG = m.G1
	if cG == 2 {
		goto aI
	}
	ap = Q
	aq = 16814398
	x = f
	a5 = a4
aJ:
	cP = m.G1
	if cP == 2 {
		goto aK
	}
	a6 = a4
aL:
	cW = m.G1
	if cW == 0 {
		goto aM
	}
	as = a5
aN:
	cY = m.G1
	a7 = 0
	if base.B2i32(cY == a7)|base.B2i32(a6 == a7) != 0 {
		goto aO
	}
	a8 = x
aP:
	c1 = m.G1
	if c1 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	db = m.G1
	if db == 1 {
		g = c
		h = ao
		i = Q
		j = R
		k = w
		l = 3
		goto a
	}
	U = a9
	goto N
aI:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	cM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ap = cL
	aq = cM
	x = cN
	a5 = cO
	goto aJ
aR:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ap
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = as
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	a9 = 0
	goto d
aK:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a6 = cV
	goto aL
aM:
	cX = m.G0
	ar = cX - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = x
	as = ar
	goto aN
aO:
	m.StepsLeft = b - 1
	cZ = Fn1740(m, ap, aq, x)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aR
	}
	a8 = cZ
	goto aP
aQ:
	m.G0 = as + 16
	a9 = a8
	goto d
O:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = dd
	goto P
Q:
	m.StepsLeft = b - 1
	df = Fn1720(m, V)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		g = c
		h = V
		i = U
		j = R
		k = w
		l = 4
		goto a
	}
	ba = df
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	E = 1
	F = U
	goto b
U:
	dj = int32(*(*int16)(unsafe.Add(a, uint32(W)+52)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj<<2+at)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dk
	if 128 <= uint32(y) {
		goto aS
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[24]))))
	bb = dl
aT:
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	X = *(*int32)(unsafe.Add(a, uint32(W)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	dm = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(dm)+11)) = uint8(dn)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	dp = do | 16
	*(*uint8)(unsafe.Add(a, uint32(X)+1)) = uint8(dp)
	bc = 0
	E = bc
	F = bc
	goto b
aS:
	bb = int32(uint32(y-12) >> 1)
	goto aT
W:
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if be != 0 {
		B = be
		goto X
	}
	E = Y
	F = 0
	goto b
Y:
	m.StepsLeft = b - 1
	ds = Fn1720(m, B)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = c
		h = Y
		i = B
		j = z
		k = A
		l = 5
		goto a
	}
	Z = ds
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = dv
	goto ab
ac:
	if Z != 0 {
		ae = Z
		az = B
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = G
	aa = 1
	ab = f + 16
	goto ad
ae:
	bf = 0
	dy = m.G1
	if dy == 2 {
		goto aU
	}
	au = p
	av = 16893578
	C = ab
	bg = bf
aV:
	dH = m.G1
	if dH == 2 {
		goto aW
	}
	bh = bf
aX:
	dO = m.G1
	if dO == 0 {
		goto aY
	}
	ax = bg
aZ:
	dQ = m.G1
	bi = 0
	if base.B2i32(dQ == bi)|base.B2i32(bh == bi) != 0 {
		goto a0
	}
	bj = C
a1:
	dT = m.G1
	if dT == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d3 = m.G1
	if d3 == 1 {
		g = p
		h = aa
		i = ab
		j = z
		k = A
		l = 6
		goto a
	}
	ay = bk
	goto af
aU:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(ac)))
	dE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	au = dD
	av = dE
	C = dF
	bg = dG
	goto aV
a3:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = au
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ax
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	bk = 0
	goto e
aW:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bh = dN
	goto aX
aY:
	dP = m.G0
	aw = dP - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = C
	ax = aw
	goto aZ
a0:
	m.StepsLeft = b - 1
	dR = Fn1740(m, au, av, C)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto a3
	}
	bj = dR
	goto a1
a2:
	m.G0 = ax + 16
	bk = bj
	goto e
ah:
	m.StepsLeft = b - 1
	d6 = Fn1735(m, p)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		g = p
		h = ae
		i = az
		j = z
		k = A
		l = 7
		goto a
	}
	aA = d6
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aA
	af = f + 32
	goto ak
al:
	bl = 0
	ea = m.G1
	if ea == 2 {
		goto a4
	}
	aB = p
	aC = 16819710
	D = af
	bm = bl
a5:
	ej = m.G1
	if ej == 2 {
		goto a6
	}
	bn = bl
a7:
	eq = m.G1
	if eq == 0 {
		goto a8
	}
	aE = bm
a9:
	es = m.G1
	bo = 0
	if base.B2i32(es == bo)|base.B2i32(bn == bo) != 0 {
		goto ba
	}
	bp = D
bb:
	ev = m.G1
	if ev == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eF = m.G1
	if eF == 1 {
		g = p
		h = ae
		i = af
		j = z
		k = A
		l = 8
		goto a
	}
	br = bq
	goto am
a4:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 16
	ee = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ag)))
	eg = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aB = ef
	aC = eg
	D = eh
	bm = ei
	goto a5
bd:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aE
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	bq = 0
	goto f
a6:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bn = ep
	goto a7
a8:
	er = m.G0
	aD = er - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = D
	aE = aD
	goto a9
ba:
	m.StepsLeft = b - 1
	et = Fn1740(m, aB, aC, D)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto bd
	}
	bp = et
	goto bb
bc:
	m.G0 = aE + 16
	bq = bp
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(ai))) = F
	m.G0 = f + 48
	m.StepsLeft = b
	return E
}
func Fn1914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aG, aH, aI, aJ, aK, g, aL, aM, aN, aO, aP, aQ, aR, h, l int32
	var n, e, ac, ad, ae, aS, aT, aU, aV, aW, aX, aY, u, aZ, a0, af int32
	var A, ag, j, B, ah, C, D, E, ai, a1, a2, aj, v, F, ak, a3 int32
	var a4, al, am, an, ao, G, H, a5, ap, a6, o, p, c, d, a7, a8 int32
	var aq, ar, a9, ba, k, as, bb, bc, at, au, I, bd, be, q, bf, bg int32
	var av, w, J, K, r, bh, aw, bi, bj, ax, bk, bl, ay, L, N, az int32
	var bm, aA, bn, bo, bp, O, P, Q, aB, bq, x, R, br, aC, bs, bt int32
	var y, aD, S, s, bu, bv, bw, T, z, bx, by, U, bz, bA, bB, aE int32
	var aF, bC, f, bD, V, W, X, Y, Z, aa, ab, bE, bF, bG, bH, bI int32
	var bJ, i, bK, bL, bM int32
	t = 0
	aG = m.G1
	if aG == 2 {
		goto g
	}
	h = l0
	l = l1
	n = l2
	e = l3
	ac = t
	ad = t
	ae = t
h:
	aS = m.G1
	if aS == 2 {
		goto i
	}
	u = t
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	o = l
	p = ac
	c = ad
	d = ae
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	w = h
	J = o
	K = n
	r = p
n:
	bh = m.G1
	aw = 0
	if base.B2i32(bh == aw)|base.B2i32(u == aw) != 0 {
		goto o
	}
	ax = w
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	ay = ax
	L = J
	N = K
	az = r
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	x = ay
	R = az
t:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(u == 1) != 0 {
		goto u
	}
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	y = x
	aD = L
	S = N
	s = R
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	T = c
	z = d
z:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	U = aD
B:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(u == 2) != 0 {
		goto C
	}
	aE = s
D:
	aF = aE
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
G:
	f = aF
a:
	bD = m.G1
	if bD == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 28
	aK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aL
	l = aR
	n = aM
	e = aN
	ac = aO
	ad = aP
	ae = aQ
	goto h
b:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ab
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aa
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 28
	m.StepsLeft = b
	return 0
i:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	u = aY
	goto j
k:
	if l == 0 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if af <= 0 {
		f = 1
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = af - 1
	j = ag
	B = A + ag<<4
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if ah == 0 {
		goto c
	}
	C = ah
	D = l
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if E == ai {
		goto L
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[25]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[25]))))
	if a1 != a2 {
		goto c
	}
M:
	aj = 1
	C = C + aj
	D = D + aj
	goto K
d:
	G = *(*int32)(unsafe.Add(a, uint32(ao+an<<4)+4))
	if G == 0 {
		goto N
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a5
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	o = n - 7
	p = a6
	c = H
	d = ap
	goto l
e:
	an = 0
	ao = am
	goto d
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	am = a0
	goto e
O:
	f = al
	goto a
c:
	if j != 0 {
		goto f
	}
	v = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[26]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l+v))))
	if F == ak {
		goto Q
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[25]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[25]))))
	if a3 != a4 {
		goto f
	}
R:
	v = v + 1
	goto P
L:
	if E != 0 {
		goto M
	}
	if 0 <= j {
		an = j
		ao = A
		goto d
	}
	m.StepsLeft = b
	return 1
f:
	al = 1
	if 0 < j {
		j = j - al
		B = B - 16
		goto J
	}
	goto O
Q:
	if F == 0 {
		am = A
		goto e
	}
	goto R
N:
	m.StepsLeft = b
	return 1
m:
	switch o {
	case 0:
		goto S
	default:
		y = h
		aD = o
		S = n
		s = p
		goto x
	case 20:
		goto T
	case 21:
		goto U
	case 28:
		goto V
	case 31:
	case 35:
		ay = h
		L = o
		N = n
		az = p
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	at = bb - bc
	if as < at {
		goto W
	}
	au = as
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	I = 0
	if 255 < uint32(k) {
		f = I
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(k)
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = bd - be
	if k == q {
		f = I
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if bf&2 != 0 {
		f = I
		goto a
	}
	bg = base.B2i32(q < k)
	if q < k {
		goto Y
	}
	av = q
Z:
	w = c + 36
	J = q
	K = bg
	r = av
	goto n
V:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	m.StepsLeft = b
	return 0
U:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+232))
	if aq != 0 {
		goto aa
	}
	ar = d + 68
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	m.StepsLeft = b
	return 0
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	m.StepsLeft = b
	return 0
S:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	m.StepsLeft = b
	return 0
aa:
	ar = aq + 8
	goto ab
W:
	au = at
	goto X
Y:
	av = k
	goto Z
o:
	m.StepsLeft = b - 1
	bi = Fn1915(m, d, w, r)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		V = w
		W = J
		X = K
		Y = r
		Z = c
		aa = d
		ab = 0
		goto b
	}
	ax = bi
	goto p
q:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bl - r&65535
	m.StepsLeft = b
	return 0
s:
	aA = 0
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bn != 0 {
		f = aA
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if bo != 0 {
		f = aA
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bp + 1
	O = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if O != 0 {
		goto ac
	}
	aB = O
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+228))
	x = bq
	R = aB
	goto t
ac:
	P = O
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = 1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if Q != 0 {
		P = Q
		goto ae
	}
	aB = Q
	goto ad
u:
	m.StepsLeft = b - 1
	Fn1916(m, x, 0)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bs = m.G1
	if bs == aC {
		V = x
		W = L
		X = N
		Y = R
		Z = c
		aa = d
		ab = aC
		goto b
	}
	goto v
w:
	m.StepsLeft = b
	return 0
y:
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+480))
	T = bw
	z = bv
	goto z
A:
	if z == 0 {
		aF = 12
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)+40))
	U = by
	goto B
C:
	m.StepsLeft = b - 1
	bA = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, s, S, e)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		V = y
		W = U
		X = S
		Y = s
		Z = T
		aa = z
		ab = 2
		goto b
	}
	aE = bA
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(y)+480)) = T
	goto G
H:
	m.StepsLeft = b
	return f
}
func Fn2050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aC, aD, aE, aF, aG, g, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var j, o, w, x, S, T, U, V, W, aQ, aR, aS, aT, aU, aV, aW int32
	var l, aX, X, aY, Y, Z, aa, ab, ac, y, C, e, N, D, ad, aZ int32
	var ae, a0, af, a1, a2, ag, ah, ai, aj, ak, E, a3, al, O, F, a4 int32
	var a5, G, a6, am, a7, b, d, h, a8, a9, ba, bb, bc, bd, be, bf int32
	var an, bg, bh, bi, bj, bk, H, bl, bm, I, bn, bo, bp, P, bq, br int32
	var bs, bt, bu, ao, ap, aq, bv, bw, J, bx, by, p, q, n, bz, ar int32
	var z, A, bA, as, bB, bC, bD, Q, bE, R, bF, bG, bH, at, B, bI int32
	var au, bJ, av, f, aw, bK, ax, bL, K, r, s, t, u, bM, bN, bO int32
	var bP, bQ, bR, i, bS, bT, bU int32
	var bV, ay, az, aA, v, L, aB int64
	_, _ = br, bt
	k = 0
	aC = m.G1
	if aC == 2 {
		goto d
	}
	j = l0
	o = l1
	w = l2
	x = l3
	S = k
	T = k
	U = k
	V = k
	W = k
	ay = 0
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	l = k
g:
	aX = m.G1
	if aX != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if 0 < o {
		goto i
	}
	Y = X
j:
	Z = w<<3 + 96
	az = base.I64_extend_i32_u(Z)
	if x != 0 {
		goto k
	}
	aA = az + 200
l:
	aa = o << 2
	ab = *(*int32)(unsafe.Add(a, uint32(j)+96))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab)))
	y = aa
	C = ab
	e = Y
	N = Z
	D = ac
	v = aA
	ad = base.B2i32(ac == 0)
m:
	aZ = m.G1
	ae = 0
	if ad&base.B2i32(aZ == ae) == ae {
		goto n
	}
	ak = y
	E = C
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	O = ak
	F = D
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	G = O
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	b = G
	d = E
	h = F
u:
	a8 = m.G1
	if a8 == 0 {
		goto v
	}
w:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
y:
	bh = m.G1
	if bh == 0 {
		p = b
		q = d
		n = h
		goto b
	}
c:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	H = d
A:
	bl = m.G1
	if bl == 0 {
		goto B
	}
	I = H
C:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
	P = I
E:
	bq = m.G1
	if bq == 0 {
		goto F
	}
	ap = P
G:
	aq = ap
H:
	bv = m.G1
	if bv == 0 {
		goto I
	}
	J = aq
J:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
L:
	p = b
	q = J
	n = h
b:
	bz = m.G1
	if bz == 0 {
		goto M
	}
	z = p
	A = q
N:
	bA = m.G1
	if A != 0 {
		goto O
	}
	as = 1
P:
	if as != 0 {
		goto Q
	}
	R = z
R:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(l == 5) != 0 {
		goto S
	}
	at = R
T:
	B = at
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	av = A
W:
	f = B
	aw = av
X:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 44
	aG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bV = *(*int64)(unsafe.Add(a, uint32(g)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+40))
	j = aH
	o = aI
	w = aJ
	x = aK
	S = aL
	T = aM
	U = aN
	V = aP
	W = aO
	ay = bV
	goto e
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = u
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = N
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 44
	m.StepsLeft = c
	return 0
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	l = aW
	goto g
h:
	y = S
	C = T
	e = U
	N = V
	D = W
	v = ay
	ad = k
	goto m
i:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Y = X + (aY-o)*40
	goto j
k:
	aA = az
	goto l
n:
	a0 = m.G1
	af = 0
	if base.B2i32(a0 == af)|base.B2i32(l == af) != 0 {
		goto Z
	}
aa:
	a2 = m.G1
	if a2 == 0 {
		goto ab
	}
	ai = y
	aj = C
ac:
	ak = ai
	E = aj
	goto o
Z:
	m.StepsLeft = c - 1
	Fn2023(m, j, D)
	a = m.M
	c = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		r = y
		s = C
		t = D
		u = 0
		goto a
	}
	goto aa
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+96))
	ah = ag + y
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = ah
	aj = ag
	goto ac
p:
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	O = al
	F = base.B2i32(base.I64_extend_i32_s(al) < v)
	goto q
r:
	if F != 0 {
		G = base.B2i32(O <= 0)
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	f = a5
	aw = E
	goto X
t:
	if G != 0 {
		p = G
		q = E
		n = F
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b = a7
	d = am
	h = base.B2i32(am == 0)
	goto u
v:
	if h != 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(a9) <= uint32(b) {
		goto ad
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(ba) <= uint32(b) {
		goto ae
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(bc)) {
		bd = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = bd
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		p = b
		q = d
		n = h
		goto b
	}
ad:
	be = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if be == 0 {
		goto c
	}
	goto w
ae:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	p = b
	q = d
	n = h
	goto b
x:
	m.StepsLeft = c - 1
	Fn1663(m, d, b)
	a = m.M
	c = m.StepsLeft
	an = 1
	bg = m.G1
	if bg == an {
		r = b
		s = d
		t = h
		u = an
		goto a
	}
	goto y
z:
	bj = base.B2i32(b == 0)
	if b == 0 {
		p = b
		q = bj
		n = h
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, _consts[20]))
	H = base.B2i32(bk == 0)
	goto A
B:
	if H != 0 {
		aq = H
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, _consts[21]))
	I = bm
	goto C
D:
	m.StepsLeft = c - 1
	bo = m.T0[I].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		r = b
		s = I
		t = h
		u = 2
		goto a
	}
	P = bo
	goto E
F:
	br = 18699368
	bs = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bs - P
	bt = 18699404
	bu = *(*int32)(unsafe.Add(a, _consts[22]))
	ao = bu - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = ao
	ap = ao
	goto G
I:
	bw = *(*int32)(unsafe.Add(a, _consts[23]))
	J = bw
	goto J
K:
	m.StepsLeft = c - 1
	m.T0[J].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		r = b
		s = J
		t = h
		u = 3
		goto a
	}
	goto L
M:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+20))
	z = ar
	A = base.B2i32(ar == 0)
	goto N
O:
	as = bA
	goto P
Q:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 4) != 0 {
		goto af
	}
	Q = z
ag:
	bE = m.G1
	if bE == 0 {
		B = Q
		goto U
	}
	R = Q
	goto R
af:
	m.StepsLeft = c - 1
	bC = Fn1684(m, z, v)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		r = z
		s = A
		t = n
		u = 4
		goto a
	}
	Q = bC
	goto ag
S:
	m.StepsLeft = c - 1
	bG = Fn1669(m, v)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		r = R
		s = A
		t = n
		u = 5
		goto a
	}
	at = bG
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	if B != 0 {
		*(*uint32)(unsafe.Add(a, uint32(e)+24)) = uint32(v)
		bJ = *(*int32)(unsafe.Add(a, uint32(j)+96))
		av = bJ
		goto W
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = au
	m.StepsLeft = c
	return au
Y:
	ax = 2
	*(*int32)(unsafe.Add(a, uint32(aw+o<<(uint(ax)%32)))) = f
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = L
	*(*uint16)(unsafe.Add(a, uint32(f)+52)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = f + w<<(uint(ax)%32) + 84
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	if x == 0 {
		goto ah
	}
ai:
	m.StepsLeft = c
	return f
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = N + bL
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(K))) = aB
	goto ai
}
func Fn2198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aU, aV, aW, aX, aY, e, aZ, a0, a1, a2, a3, a4, a5, a6, b int32
	var s, v, q, h, Z, A, w, a7, a8, a9, ba, bb, bc, bd, N, be int32
	var O, bf, B, bg, C, r, t, x, D, bh, bi, aa, bj, ab, bk, y int32
	var f, E, bl, bm, F, ac, P, ad, Q, ae, af, ag, ah, ai, aj, R int32
	var S, ak, al, k, l, n, T, am, an, ao, bn, ap, aq, bo, u, G int32
	var U, ar, bp, as, at, bq, o, H, br, au, bs, av, bt, bu, V, bv int32
	var d, bw, aw, bx, by, ax, ay, bz, az, I, W, bA, bB, aA, bC, aB int32
	var J, X, bD, bE, z, K, bF, bG, bH, bI, aC, aD, Y, aE, bJ, aF int32
	var aG, aH, bK, bL, bM, bN, aI, aJ, aK, bO, bP, bQ, bR, bS, bT, g int32
	var bU, bV, bW int32
	var aL, bX, bY, aM, aN, aO, aP, p, aQ, L, aR, aS, i, aT int64
	j = 0
	aL = 0
	aU = m.G1
	if aU == 2 {
		goto h
	}
	b = l0
	s = l1
	v = l2
	q = l3
	h = l4
	Z = j
	A = j
	w = j
	aM = aL
	aN = aL
i:
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	N = j
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	O = Z
	aP = aM
	p = aN
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	T = O
	am = A
	an = w
	ao = j
o:
	bn = m.G1
	if bn == 0 {
		goto p
	}
	u = T
	G = am
	U = an
	ar = ao
	L = aP
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	o = G
	H = U
	i = L
s:
	br = m.G1
	if u != 0 {
		goto t
	}
	au = 1
u:
	if au != 0 {
		goto v
	}
	d = u
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	W = H
y:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(N == 1) != 0 {
		goto z
	}
	aB = d
A:
	J = aB
	X = W
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	z = J
	K = X
c:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	aC = z
	aD = K
E:
	Y = aC
	aE = aD
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
f:
	bM = m.G1
	if bM == 0 {
		goto H
	}
a:
	m.StepsLeft = c
	return
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 48
	aY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int64)(unsafe.Add(a, uint32(e)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bY = *(*int64)(unsafe.Add(a, uint32(e)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aZ
	s = a6
	v = a0
	q = a1
	h = a2
	Z = a3
	A = a4
	w = a5
	aM = bX
	aN = bY
	goto i
g:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aK
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aJ
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = p
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 48
	m.StepsLeft = c
	return
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	N = bd
	goto k
l:
	aO = base.I64_extend_i32_u(h)
	O = base.B2i32(q == 0)
	aP = aO
	p = aO - base.I64_extend_i32_u(v)
	goto m
n:
	if O != 0 {
		k = A
		l = w
		n = j
		goto b
	}
	if uint64(p) < 18446744073709551608 {
		k = A
		l = w
		n = j
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bg = base.B2i32(uint32(B&15) < 3)
	if uint32(B&15) < 3 {
		k = bg
		l = w
		n = j
		goto b
	}
	C = base.I32_wrap_i64(p)
	r = 0 - C
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	x = int32(uint32(B)>>4) - 12
	switch x {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		k = r
		l = t
		n = x
		goto b
	default:
	}
	D = 1
	bh = base.B2i32(D<<(uint(r)%32)&278 == 0)
	if D<<(uint(r)%32)&278 == 0 {
		k = bh
		l = t
		n = D
		goto b
	}
	y = D
	f = 1 - C
d:
	E = s + t
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))))
	bm = bl | B&15
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bm)
	F = h - y
	if F != 0 {
		goto L
	}
M:
	if f&3 != 1 {
		goto N
	}
	ai = f
	aj = F
O:
	if uint32(f-2) < 3 {
		goto a
	}
	R = ai
	S = aj
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ak = 16711935
	*(*int32)(unsafe.Add(a, uint32(R+(E-4)))) = base.I32_rotr(S, int32(24))&ak | base.I32_rotr(S&ak, int32(8))
	al = R - 4
	if al != 1 {
		R = al
		S = 0
		goto P
	}
	goto a
b:
	T = base.B2i32(v == h)
	am = k
	an = l
	ao = n
	goto o
K:
	bk = base.B2i32(p != -4)
	if p != -4 {
		k = bk
		l = t
		n = x
		goto b
	}
	y = 5
	f = 9
	goto d
J:
	bj = base.B2i32(r&11 != 2)
	if r&11 != 2 {
		k = bj
		l = t
		n = x
		goto b
	}
	ab = 3
	y = ab
	f = ab - C
	goto d
I:
	bi = base.B2i32(int32(1)<<(uint(r)%32)&138 == 0)
	if int32(1)<<(uint(r)%32)&138 == 0 {
		k = bi
		l = t
		n = x
		goto b
	}
	aa = 2
	y = aa
	f = aa - C
	goto d
L:
	base.MemoryCopy(m, f+E, q+y, F)
	goto M
N:
	ac = 1
	P = f
	ad = (f - ac) & 3
	Q = F
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(P+(E-ac)))) = uint8(Q)
	ae = int32(uint32(Q) >> 8)
	af = 1
	ag = P - af
	ah = ad - af
	if ah != 0 {
		P = ag
		ad = ah
		Q = ae
		goto Q
	}
	ai = ag
	aj = ae
	goto O
p:
	if T != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = p + base.I64_extend_i32_u(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	u = bo
	G = aq
	U = ap
	ar = base.B2i32(aQ <= base.I64_extend_i32_u(aq))
	L = aQ
	goto q
r:
	if ar != 0 {
		Y = u
		aE = U
		goto F
	}
	as = G << 1
	if G != 0 {
		goto R
	}
	at = 100
S:
	aR = base.I64_extend_i32_u(at)
	if uint64(aR) < uint64(L) {
		goto T
	}
	aS = aR
U:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = bq
	H = as
	i = aS
	goto s
R:
	at = as
	goto S
T:
	aS = L + 100
	goto U
t:
	au = br
	goto u
v:
	bs = m.G1
	av = 0
	if base.B2i32(bs == av)|base.B2i32(N == av) != 0 {
		goto V
	}
	V = u
W:
	bv = m.G1
	if bv == 0 {
		J = V
		X = H
		goto B
	}
	d = V
	goto w
V:
	m.StepsLeft = c - 1
	bt = Fn1684(m, o, i)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		aI = u
		aJ = H
		aK = 0
		goto g
	}
	V = bt
	goto W
x:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+380))
	bx = base.B2i32(uint32(aw) <= uint32(d))
	if uint32(aw) <= uint32(d) {
		I = bx
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+372))
	if uint32(by) <= uint32(d) {
		goto X
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)+376))
	bz = base.B2i32(uint32(d) < uint32(ay))
	if uint32(d) < uint32(ay) {
		I = bz
		goto e
	}
	aT = int64(*(*uint16)(unsafe.Add(a, uint32(o)+334)))
	az = base.B2i32(uint64(i) <= uint64(aT))
	if uint64(i) <= uint64(aT) {
		z = d
		K = az
		goto c
	}
	I = az
e:
	W = I
	goto y
X:
	ax = base.B2i32(129 <= uint64(i))
	if 129 <= uint64(i) {
		I = ax
		goto e
	}
	z = d
	K = ax
	goto c
z:
	m.StepsLeft = c - 1
	bB = Fn1685(m, o, d, i)
	a = m.M
	c = m.StepsLeft
	aA = 1
	bC = m.G1
	if bC == aA {
		aI = d
		aJ = W
		aK = aA
		goto g
	}
	aB = bB
	goto A
C:
	if J != 0 {
		z = J
		K = X
		goto c
	}
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(bE)
	goto a
D:
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = bI
	aD = bH
	goto E
G:
	aF = s + v
	aG = aE - aF
	if aG != 0 {
		goto Y
	}
Z:
	aH = base.I32_wrap_i64(p)
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH + bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL + aH
	goto f
Y:
	base.MemoryCopy(m, s+Y+h, aF+Y, aG)
	goto Z
H:
	if q == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, s+bN, q, h)
	goto a
}
func Fn2223(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aF, aG, aH, aI, aJ, k, aK, aL, aM, aN, aO, c, U, V, W int32
	var X, aP, aQ, aR, aS, aT, aU, aV, f, l, Y, Z, aa, aW, aX, ab int32
	var q, r, s, e, aY, ac, N, aZ, ad, a0, a1, ae, t, u, a2, af int32
	var a3, ag, a4, a5, ah, v, w, a6, ai, a7, a8, a9, aj, x, y, ba int32
	var ak, bb, bc, bd, al, d, z, be, A, bf, bg, bh, am, bi, an, ao int32
	var ap, B, bj, bk, bl, O, bm, bn, C, bo, bp, D, bq, br, bs, P int32
	var bt, bu, bv, bw, bx, aq, ar, as, by, bz, E, bA, bB, Q, bC, at int32
	var au, F, j, bD, bE, bF, av, bG, aw, ax, ay, G, bH, bI, bJ, R int32
	var n, bK, bL, H, bM, bN, I, bO, bP, bQ, S, bR, bS, az, bT, bU int32
	var aA, aB, aC, aD, T, bV, bW, J, bX, bY, K, L, bZ, aE, g, h int32
	var i, b0, b1, b2, b3, b4, b5, o, b6, b7, b8 int32
	_, _, _, _ = bu, bw, bS, bT
	p = 0
	aF = m.G1
	if aF == 2 {
		goto f
	}
	c = l0
	U = l1
	V = p
	W = p
	X = p
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	f = p
i:
	l = U
	Y = V
	Z = W
	aa = X
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = m.G1
	if aW == 0 {
		goto k
	}
	q = l
	r = Y
	s = Z
	e = aa
l:
	aY = m.G1
	if s != 0 {
		goto m
	}
	ac = 1
n:
	N = 0
	aZ = m.G1
	if base.B2i32(aZ == N)|base.B2i32(f == N) != 0 {
		goto o
	}
	ad = N
p:
	if ad != 0 {
		goto q
	}
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	t = r
	u = s
t:
	a2 = m.G1
	if u != 0 {
		goto u
	}
	af = 1
v:
	if af != 0 {
		goto w
	}
x:
	a5 = m.G1
	if a5 == 0 {
		goto y
	}
	v = t
	w = u
z:
	a6 = m.G1
	if w != 0 {
		goto A
	}
	ai = 1
B:
	if ai != 0 {
		goto C
	}
D:
	a9 = m.G1
	if a9 == 0 {
		goto E
	}
	x = v
	y = w
F:
	ba = m.G1
	if y != 0 {
		goto G
	}
	ak = 1
H:
	if ak != 0 {
		goto I
	}
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	d = x
	z = y
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	A = z
N:
	bf = m.G1
	if bf == 0 {
		goto O
	}
	B = A
P:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	bl = m.G1
	if bl == 0 {
		F = d
		j = B
		goto b
	}
	O = B
d:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	C = O
T:
	bo = m.G1
	if bo == 0 {
		goto U
	}
	D = C
V:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	P = D
X:
	bt = m.G1
	if bt == 0 {
		goto Y
	}
	ar = P
Z:
	as = ar
aa:
	by = m.G1
	if by == 0 {
		goto ab
	}
	E = as
ac:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
ae:
	Q = E
af:
	bC = m.G1
	if bC == 0 {
		goto ag
	}
	au = d
ah:
	F = au
	j = Q
b:
	bD = m.G1
	if bD == 0 {
		goto ai
	}
	G = F
aj:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	bJ = m.G1
	if bJ == 0 {
		K = G
		L = j
		goto c
	}
	R = G
	n = j
e:
	bK = m.G1
	if bK == 0 {
		goto am
	}
	H = R
an:
	bM = m.G1
	if bM == 0 {
		goto ao
	}
	I = H
ap:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
	S = I
ar:
	bR = m.G1
	if bR == 0 {
		goto as
	}
	aB = S
	aC = n
at:
	aD = aB
	T = aC
au:
	bV = m.G1
	if bV == 0 {
		goto av
	}
	J = aD
aw:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 9) != 0 {
		goto ax
	}
ay:
	K = J
	L = T
c:
	bZ = m.G1
	if q != 0 {
		goto az
	}
	aE = 1
aA:
	if aE == 0 {
		l = q
		Y = K
		Z = L
		aa = e
		goto j
	}
	m.StepsLeft = b
	return
f:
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
	U = aO
	V = aL
	W = aM
	X = aN
	goto g
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = i
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = e
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	m.StepsLeft = b
	return
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	f = aV
	goto i
k:
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	q = aX
	r = ab
	s = base.B2i32(ab == 0)
	e = l
	goto l
m:
	ac = aY
	goto n
o:
	ad = ac
	goto p
q:
	m.StepsLeft = b - 1
	Fn1864(m, c, r)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		g = r
		h = s
		i = 0
		goto a
	}
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = ae
	u = base.B2i32(ae == 0)
	goto t
u:
	af = a2
	goto v
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 1) != 0 {
		goto aB
	}
aC:
	goto x
aB:
	m.StepsLeft = b - 1
	Fn1664(m, c, t)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a4 = m.G1
	if a4 == ag {
		g = t
		h = u
		i = ag
		goto a
	}
	goto aC
y:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = ah
	w = base.B2i32(ah == 0)
	goto z
A:
	ai = a6
	goto B
C:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(f == 2) != 0 {
		goto aD
	}
aE:
	goto D
aD:
	m.StepsLeft = b - 1
	Fn1864(m, c, v)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		g = v
		h = w
		i = 2
		goto a
	}
	goto aE
E:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = aj
	y = base.B2i32(aj == 0)
	goto F
G:
	ak = ba
	goto H
I:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 3) != 0 {
		goto aF
	}
aG:
	goto J
aF:
	m.StepsLeft = b - 1
	Fn1664(m, c, x)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		g = x
		h = y
		i = 3
		goto a
	}
	goto aG
K:
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = al
	z = base.B2i32(al == 0)
	goto L
M:
	if z != 0 {
		Q = z
		goto af
	}
	A = base.B2i32(c == 0)
	goto N
O:
	if A != 0 {
		O = A
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bg) <= uint32(d) {
		goto aH
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bh) <= uint32(d) {
		goto aI
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(bi)) {
		an = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = an
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		F = d
		j = an
		goto b
	}
aH:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+552))
	ap = base.B2i32(ao == 0)
	if ao == 0 {
		O = ap
		goto d
	}
	B = ap
	goto P
aI:
	am = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	F = d
	j = am
	goto b
Q:
	m.StepsLeft = b - 1
	Fn1663(m, c, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		g = d
		h = B
		i = 4
		goto a
	}
	goto R
S:
	bn = *(*int32)(unsafe.Add(a, _consts[20]))
	C = base.B2i32(bn == 0)
	goto T
U:
	if C != 0 {
		as = C
		goto aa
	}
	bp = *(*int32)(unsafe.Add(a, _consts[21]))
	D = bp
	goto V
W:
	m.StepsLeft = b - 1
	br = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		g = d
		h = D
		i = 5
		goto a
	}
	P = br
	goto X
Y:
	bu = 18699368
	bv = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bv - P
	bw = 18699404
	bx = *(*int32)(unsafe.Add(a, _consts[22]))
	aq = bx - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aq
	ar = aq
	goto Z
ab:
	bz = *(*int32)(unsafe.Add(a, _consts[23]))
	E = bz
	goto ac
ad:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = d
		h = E
		i = 6
		goto a
	}
	goto ae
ag:
	at = base.B2i32(c == 0)
	if c == 0 {
		R = at
		n = Q
		goto e
	}
	au = at
	goto ah
ai:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bE) <= uint32(e) {
		goto aJ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bF) <= uint32(e) {
		goto aK
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(bG)) {
		aw = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = aw
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		K = aw
		L = j
		goto c
	}
aJ:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+552))
	ay = base.B2i32(ax == 0)
	if ax == 0 {
		R = ay
		n = j
		goto e
	}
	G = ay
	goto aj
aK:
	av = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	K = av
	L = j
	goto c
ak:
	m.StepsLeft = b - 1
	Fn1663(m, c, e)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = G
		h = j
		i = 7
		goto a
	}
	goto al
am:
	bL = *(*int32)(unsafe.Add(a, _consts[20]))
	H = base.B2i32(bL == 0)
	goto an
ao:
	if H != 0 {
		aD = H
		T = n
		goto au
	}
	bN = *(*int32)(unsafe.Add(a, _consts[21]))
	I = bN
	goto ap
aq:
	m.StepsLeft = b - 1
	bP = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		g = I
		h = n
		i = 8
		goto a
	}
	S = bP
	goto ar
as:
	bS = 18699368
	az = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = az - S
	bT = 18699404
	bU = *(*int32)(unsafe.Add(a, _consts[22]))
	aA = bU - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aA
	aB = aA
	aC = az
	goto at
av:
	bW = *(*int32)(unsafe.Add(a, _consts[23]))
	J = bW
	goto aw
ax:
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = J
		h = T
		i = 9
		goto a
	}
	goto ay
az:
	aE = bZ
	goto aA
}
func Fn2260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, an, ao, ap, aq, ar, n, as, at, au, av, aw, ax, ay, az, f int32
	var d, x, t, y, z, U, r, aA, aB, aC, aD, aE, aF, aG, g, aH int32
	var aI, A, V, aJ, W, aK, aL, N, aM, X, aN, aO, B, aP, aQ, C int32
	var aR, aS, Y, aT, u, aU, aV, aW, v, aX, aY, aZ, o, a0, a1, D int32
	var a2, a3, a4, O, a5, a6, a7, P, a8, a9, ba, Q, bb, R, Z, S int32
	var bc, bd, E, be, bf, bg, aa, ab, F, ac, bh, ad, e, T, s, bi int32
	var bj, p, ae, bk, bl, bm, bn, G, af, bo, bp, bq, br, H, ag, bs int32
	var bt, bu, bv, I, ah, bw, bx, by, bz, J, ai, bA, bB, bC, K, c int32
	var bD, h, i, j, k, l, bE, bF, bG, bH, bI, bJ, q, bK, bL, bM int32
	var aj, ak, al, am, w int64
	_, _ = a6, a9
	L = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	f = l0
	d = l1
	x = l2
	t = l3
	y = l4
	z = l5
	U = L
	r = L
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	g = L
h:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto i
	}
	A = base.B2i32(f == 0)
j:
	if A != 0 {
		goto k
	}
	V = 1
l:
	if V != 0 {
		goto m
	}
	X = A
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	B = X
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	C = B
r:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	u = C
t:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	v = r
v:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	o = u
x:
	a0 = m.G1
	if a0 == 0 {
		goto y
	}
	D = f
z:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
	O = D
B:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	R = O
	Z = o
	S = v
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	E = Z
F:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
	aa = E
H:
	ab = R
	F = aa
	ac = S
I:
	bh = m.G1
	if F != 0 {
		goto J
	}
	ad = 1
K:
	if ad == 0 {
		K = d
		c = F
		goto b
	}
	e = ab
	T = F
	s = ac
d:
	bi = m.G1
	bj = m.G1
	if bj != 0 {
		goto L
	}
	p = base.B2i32(d == 0)
M:
	if p != 0 {
		goto N
	}
	ae = 1
O:
	if ae != 0 {
		goto P
	}
Q:
	bm = m.G1
	bn = m.G1
	if bn != 0 {
		goto R
	}
	G = base.B2i32(x == 0)
S:
	if G != 0 {
		goto T
	}
	af = 1
U:
	if af != 0 {
		goto V
	}
W:
	bq = m.G1
	br = m.G1
	if br != 0 {
		goto X
	}
	H = base.B2i32(t == 0)
Y:
	if H != 0 {
		goto Z
	}
	ag = 1
aa:
	if ag != 0 {
		goto ab
	}
ac:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto ad
	}
	I = base.B2i32(y == 0)
ae:
	if I != 0 {
		goto af
	}
	ah = 1
ag:
	if ah != 0 {
		goto ah
	}
ai:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto aj
	}
	J = base.B2i32(z == 0)
ak:
	if J != 0 {
		goto al
	}
	ai = 1
am:
	if ai != 0 {
		goto an
	}
ao:
	bC = m.G1
	if bC == 0 {
		goto ap
	}
	K = J
	c = p
b:
	bD = m.G1
	if bD == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 32
	ar = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(n)+8))
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+28))
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = as
	d = az
	x = at
	t = au
	y = av
	z = aw
	U = ax
	r = ay
	goto f
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = l
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = k
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 32
	m.StepsLeft = b
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	g = aG
	goto h
i:
	A = U
	goto j
k:
	V = aH
	goto l
m:
	aJ = m.G1
	W = 0
	if base.B2i32(aJ == W)|base.B2i32(g == W) != 0 {
		goto ar
	}
	N = A
as:
	aM = m.G1
	if aM == 0 {
		ab = f
		F = N
		ac = r
		goto I
	}
	X = N
	goto n
ar:
	m.StepsLeft = b - 1
	aK = Fn1684(m, f, 48)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		h = f
		i = d
		j = A
		k = r
		l = 0
		goto a
	}
	N = aK
	goto as
o:
	aO = *(*int32)(unsafe.Add(a, _consts[20]))
	B = base.B2i32(aO == 0)
	goto p
q:
	if B != 0 {
		R = f
		Z = B
		S = r
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[28]))
	C = aQ
	goto r
s:
	m.StepsLeft = b - 1
	aS = m.T0[C].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aT = m.G1
	if aT == Y {
		h = f
		i = d
		j = C
		k = r
		l = Y
		goto a
	}
	u = aS
	goto t
u:
	aV = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(aV) <= 47 {
		goto at
	}
au:
	aj = *(*int64)(unsafe.Add(a, _consts[30]))
	if aj <= 0 {
		goto c
	}
	ak = base.I64_extend_i32_s(u)
	al = int64(*(*uint32)(unsafe.Add(a, _consts[16])))
	if aj-ak <= al {
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
c:
	aW = *(*int32)(unsafe.Add(a, _consts[32]))
	v = aW
	goto v
at:
	*(*int32)(unsafe.Add(a, _consts[29])) = 48
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[31])) = 1
	am = *(*int64)(unsafe.Add(a, _consts[33]))
	if am == 0 {
		goto c
	}
	if al < am-ak {
		goto c
	}
	e = f
	T = u
	s = r
	goto d
w:
	m.StepsLeft = b - 1
	aY = m.T0[v].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		h = f
		i = d
		j = u
		k = v
		l = 2
		goto a
	}
	o = aY
	goto x
y:
	if o == 0 {
		e = f
		T = o
		s = v
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[21]))
	D = a1
	goto z
A:
	m.StepsLeft = b - 1
	a3 = m.T0[D].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		h = D
		i = d
		j = o
		k = v
		l = 3
		goto a
	}
	O = a3
	goto B
C:
	a6 = 18699368
	a7 = *(*int32)(unsafe.Add(a, _consts[16]))
	P = a7 + O
	*(*int32)(unsafe.Add(a, _consts[16])) = P
	a8 = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(a8) < uint32(P) {
		goto aw
	}
ax:
	a9 = 18699404
	ba = *(*int32)(unsafe.Add(a, _consts[22]))
	Q = ba + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = Q
	bb = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(Q) <= uint32(bb) {
		K = d
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = Q
	K = d
	c = o
	goto b
aw:
	*(*int32)(unsafe.Add(a, _consts[15])) = P
	goto ax
E:
	bd = *(*int32)(unsafe.Add(a, _consts[32]))
	E = bd
	goto F
G:
	m.StepsLeft = b - 1
	bf = m.T0[E].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		h = R
		i = d
		j = E
		k = S
		l = 4
		goto a
	}
	aa = bf
	goto H
J:
	ad = bh
	goto K
L:
	p = T
	goto M
N:
	ae = bi
	goto O
P:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 5) != 0 {
		goto ay
	}
az:
	goto Q
ay:
	m.StepsLeft = b - 1
	Fn1864(m, e, d)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		h = e
		i = d
		j = p
		k = s
		l = 5
		goto a
	}
	goto az
R:
	G = d
	goto S
T:
	af = bm
	goto U
V:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(g == 6) != 0 {
		goto aA
	}
aB:
	goto W
aA:
	m.StepsLeft = b - 1
	Fn1664(m, e, x)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		h = e
		i = G
		j = p
		k = s
		l = 6
		goto a
	}
	goto aB
X:
	H = G
	goto Y
Z:
	ag = bq
	goto aa
ab:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 7) != 0 {
		goto aC
	}
aD:
	goto ac
aC:
	m.StepsLeft = b - 1
	Fn1864(m, e, t)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		h = e
		i = H
		j = p
		k = s
		l = 7
		goto a
	}
	goto aD
ad:
	I = H
	goto ae
af:
	ah = bu
	goto ag
ah:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 8) != 0 {
		goto aE
	}
aF:
	goto ai
aE:
	m.StepsLeft = b - 1
	Fn1664(m, e, y)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		h = e
		i = I
		j = p
		k = s
		l = 8
		goto a
	}
	goto aF
aj:
	J = I
	goto ak
al:
	ai = by
	goto am
an:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 9) != 0 {
		goto aG
	}
aH:
	goto ao
aG:
	m.StepsLeft = b - 1
	Fn2223(m, e, z)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		h = e
		i = J
		j = p
		k = s
		l = 9
		goto a
	}
	goto aH
ap:
	m.StepsLeft = b
	return 0
aq:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(t != 0))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	m.StepsLeft = b
	return c
}
func Fn2285(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aK, aL, aM, aN, aO, f, aP, aQ, aR, aS, aT, aU, aV, aW, k int32
	var l, x, ai, R, aj, S, ak, aX, aY, aZ, a0, a1, a2, a3, g, a4 int32
	var a5, al, am, T, h, y, a6, E, a7, U, z, a8, A, B, an, ao int32
	var a9, ap, aq, ba, V, ar, as, at, au, W, X, Y, Z, bb, av, bc int32
	var bd, w, aw, F, G, be, bf, bg, ax, ay, H, I, J, C, bh, K int32
	var bi, az, bj, bk, e, i, aa, c, n, bl, bm, L, bn, bo, bp, ab int32
	var bq, aA, D, N, br, aB, bs, bt, bu, ac, bv, aC, bw, aD, ad, d int32
	var bx, O, by, bz, bA, bB, bC, bD, aE, aF, ae, bE, bF, bG, af, bH int32
	var bI, P, bJ, bK, Q, bL, bM, bN, ag, bO, bP, bQ, bR, bS, aG, aH int32
	var aI, aJ, bT, bU, ah, bV, bW, bX, bY, o, p, q, r, s, t, u int32
	var bZ, b0, b1, b2, b3, b4, j, b5, b6, b7 int32
	_, _ = bP, bR
	v = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	k = l0
	l = l1
	x = l2
	ai = v
	R = v
	aj = v
	S = v
	ak = v
h:
	aX = m.G1
	if aX == 2 {
		goto i
	}
	g = v
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	T = ai
	h = aj
	y = ak
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	E = T
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	W = x
	X = E
	Y = R
	Z = S
p:
	bb = m.G1
	av = 0
	if base.B2i32(bb == av)|base.B2i32(g == av) != 0 {
		goto q
	}
r:
	bd = m.G1
	if bd == 0 {
		goto c
	}
	w = W
	aw = X
	F = Y
	G = Z
s:
	be = m.G1
	if be != 0 {
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bf == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bg == 0 {
		goto d
	}
	H = w
	I = F
	J = G
	C = 16871973
e:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	K = l
v:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	bk = m.G1
	if bk == 0 {
		goto c
	}
	e = K
	i = H
	aa = C
	c = I
	n = J
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	L = k
A:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	ab = L
C:
	bq = m.G1
	if bq == 0 {
		goto D
	}
	D = ab
	N = aa
E:
	br = m.G1
	if D != 0 {
		goto F
	}
	aB = 1
G:
	if aB != 0 {
		goto H
	}
	aC = D
I:
	bw = m.G1
	if bw == 0 {
		goto J
	}
	ad = aC
	d = N
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	O = ad
M:
	by = m.G1
	if by == 0 {
		goto N
	}
	ae = O
O:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
Q:
	bG = m.G1
	if bG == 0 {
		goto b
	}
	af = ae
f:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	P = af
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
	Q = P
U:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	ag = n
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	aH = Q
Y:
	aI = aH
	aJ = ag
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	ah = aI
ab:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
b:
	bX = m.G1
	if bX == 0 {
		goto ad
	}
c:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 32
	aO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = aP
	l = aW
	x = aQ
	ai = aR
	R = aS
	aj = aT
	S = aU
	ak = aV
	goto h
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = u
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = y
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 32
	m.StepsLeft = b
	return
i:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	g = a3
	goto j
k:
	a5 = m.G0
	al = a5 - 32
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = base.B2i32(am == 0)
	h = al
	y = am
	goto l
m:
	if T != 0 {
		goto c
	}
	E = base.B2i32(x == 0)
	goto n
o:
	if E == 0 {
		goto ag
	}
	ar = x
	as = E
	at = R
	au = S
ah:
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	W = ar
	X = as
	Y = at
	Z = au
	goto p
ag:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	z = x
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+a8))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A+y))))
	if B == an {
		goto ak
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[25]))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[25]))))
	ba = base.B2i32(ap != aq)
	if ap != aq {
		goto al
	}
am:
	A = A + 1
	goto aj
an:
	ar = V
	as = A
	at = U
	au = ba
	goto ah
al:
	V = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if V != 0 {
		z = V
		goto ai
	}
	goto an
ak:
	if B != 0 {
		goto am
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a9 = base.B2i32(ao == 0)
	if ao == 0 {
		w = z
		aw = a9
		F = U
		G = B
		goto s
	}
	H = z
	I = U
	J = B
	C = 16872048
	goto e
q:
	m.StepsLeft = b - 1
	Fn1725(m, k, 16815252, h)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		o = k
		p = l
		q = W
		r = X
		s = Y
		t = Z
		u = 0
		goto a
	}
	goto r
t:
	ay = aw
ao:
	H = w
	I = F
	J = G
	C = ay
	goto e
d:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(w)+19)))
	if ax != 0 {
		e = l
		i = w
		aa = ax
		c = F
		n = G
		goto y
	}
	ay = 16842525
	goto ao
u:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	K = h + 16
	goto v
w:
	m.StepsLeft = b - 1
	Fn1725(m, k, 16815271, K)
	a = m.M
	b = m.StepsLeft
	az = 1
	bj = m.G1
	if bj == az {
		o = k
		p = K
		q = H
		r = C
		s = I
		t = J
		u = az
		goto a
	}
	goto x
z:
	bm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = bm
	goto A
B:
	m.StepsLeft = b - 1
	bo = Fn2330(m, c, L, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		o = L
		p = e
		q = i
		r = aa
		s = c
		t = n
		u = 2
		goto a
	}
	ab = bo
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = base.B2i32(aA == 0)
	N = aA
	goto E
F:
	aB = br
	goto G
H:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 3) != 0 {
		goto ap
	}
	ac = D
aq:
	bv = m.G1
	if bv == 0 {
		goto ar
	}
as:
	aC = ac
	goto I
ap:
	m.StepsLeft = b - 1
	bt = Fn2330(m, c, N, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		o = D
		p = e
		q = i
		r = N
		s = c
		t = n
		u = 3
		goto a
	}
	ac = bt
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	goto as
J:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = base.B2i32(aD == 0)
	d = aD
	goto K
L:
	if ad != 0 {
		goto b
	}
	O = base.B2i32(c == 0)
	goto M
N:
	if O != 0 {
		af = O
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bz) <= uint32(d) {
		goto at
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bA) <= uint32(d) {
		goto au
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(bC)) {
		bD = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = bD
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		goto b
	}
at:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+552))
	aF = base.B2i32(aE == 0)
	if aE == 0 {
		af = aF
		goto f
	}
	ae = aF
	goto O
au:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	goto b
P:
	m.StepsLeft = b - 1
	Fn1663(m, c, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		o = ae
		p = e
		q = i
		r = d
		s = c
		t = n
		u = 4
		goto a
	}
	goto Q
R:
	bI = *(*int32)(unsafe.Add(a, _consts[20]))
	P = base.B2i32(bI == 0)
	goto S
T:
	if P != 0 {
		aI = P
		aJ = n
		goto Z
	}
	bK = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = bK
	goto U
V:
	m.StepsLeft = b - 1
	bM = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		o = Q
		p = e
		q = i
		r = d
		s = c
		t = n
		u = 5
		goto a
	}
	ag = bM
	goto W
X:
	bP = 18699368
	bQ = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bQ - ag
	bR = 18699404
	bS = *(*int32)(unsafe.Add(a, _consts[22]))
	aG = bS - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aG
	aH = aG
	goto Y
aa:
	bU = *(*int32)(unsafe.Add(a, _consts[23]))
	ah = bU
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = ah
		p = e
		q = i
		r = d
		s = c
		t = aJ
		u = 6
		goto a
	}
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto c
ae:
	m.G0 = h + 32
	goto af
}
func Fn2333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, an, ao, ap, aq, ar, s, as, at, au, av, aw, c, A, t, W int32
	var X, ax, ay, az, aA, aB, aC, aD, e, aE, Y, u, h, aF, Z, aG int32
	var aa, aH, aI, B, aJ, aK, d, aL, aM, aN, aO, ab, aP, J, C, q int32
	var aQ, ac, aR, aS, ad, K, v, aT, L, N, O, aU, ae, w, i, aV int32
	var af, aW, aX, aY, P, aZ, ag, a0, a1, D, a2, a3, E, a4, a5, a6 int32
	var r, a7, a8, a9, x, ba, bb, bc, j, bd, be, F, bf, bg, bh, Q int32
	var bi, bj, bk, R, bl, bm, bn, y, bo, ah, S, bp, bq, G, br, bs int32
	var bt, ai, H, T, bu, p, U, bv, bw, f, g, bx, by, V, bz, bA int32
	var bB, k, l, n, o, bC, bD, bE, bF, bG, bH, z, bI, bJ, bK int32
	var aj, ak, al, am int64
	_, _ = bj, bm
	I = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	c = l0
	A = l1
	t = l2
	W = I
	X = I
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	e = I
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	u = W
	h = X
k:
	aF = m.G1
	if h != 0 {
		goto l
	}
	Z = 1
m:
	if Z == 0 {
		N = u
		O = h
		goto d
	}
	aG = m.G1
	aa = 0
	if base.B2i32(aG == aa)|base.B2i32(e == aa) != 0 {
		goto n
	}
	B = u
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	C = B
	q = h
q:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	N = C
	O = q
d:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	w = N
	i = O
v:
	aV = m.G1
	if i != 0 {
		goto w
	}
	af = 1
x:
	if af != 0 {
		goto y
	}
	ag = w
z:
	a0 = m.G1
	if a0 == 0 {
		goto A
	}
	D = ag
B:
	a2 = m.G1
	if a2 == 0 {
		goto C
	}
	E = D
D:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	r = E
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	x = i
H:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	j = r
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	F = x
L:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	Q = F
N:
	bi = m.G1
	if bi == 0 {
		goto O
	}
	ah = j
	S = Q
P:
	bp = m.G1
	if bp == 0 {
		goto Q
	}
	G = ah
R:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	ai = G
T:
	H = ai
	T = S
U:
	bu = m.G1
	if bu|H == 0 {
		f = H
		g = T
		goto a
	}
	p = H
	U = T
e:
	bv = m.G1
	if bv == 0 {
		goto V
	}
	f = p
	g = U
a:
	bx = m.G1
	if bx == 0 {
		goto W
	}
	V = c
X:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 7) != 0 {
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
f:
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
	A = aw
	t = at
	W = au
	X = av
	goto g
b:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = o
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	m.StepsLeft = b
	return 0
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	e = aD
	goto i
j:
	Y = *(*int32)(unsafe.Add(a, _consts[35]))
	u = Y
	h = base.B2i32(Y == 0)
	goto k
l:
	Z = aF
	goto m
n:
	m.StepsLeft = b - 1
	aH = m.T0[u].(func(*base.Module, int32) int32)(m, 300)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		k = c
		l = u
		n = h
		o = 0
		goto b
	}
	B = aH
	goto o
p:
	aK = base.B2i32(B == 0)
	if B == 0 {
		N = aK
		O = h
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if aL != 0 {
		f = d
		g = h
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if aM != 0 {
		f = d
		g = h
		goto a
	}
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < aO {
		goto ab
	}
ac:
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(ab)
	aP = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = aP + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if J == ab {
		f = d
		g = J
		goto a
	}
	C = d
	q = J
	goto q
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto ac
r:
	m.StepsLeft = b - 1
	Fn1725(m, q, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		k = c
		l = C
		n = q
		o = ac
		goto b
	}
	goto s
t:
	ad = *(*int32)(unsafe.Add(a, uint32(C)+288))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 7
	K = *(*int32)(unsafe.Add(a, uint32(ad)+164))
	if K == 0 {
		f = K
		g = q
		goto a
	}
	v = K
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 7
	aT = *(*int32)(unsafe.Add(a, uint32(v)+40))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = aT + 1
	L = *(*int32)(unsafe.Add(a, uint32(v)+164))
	if L != 0 {
		v = L
		goto ad
	}
	f = L
	g = q
	goto a
u:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ae
	i = base.B2i32(ae == 0)
	goto v
w:
	af = aV
	goto x
y:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto ae
	}
	P = w
af:
	aZ = m.G1
	if aZ == 0 {
		H = P
		T = i
		goto U
	}
	ag = P
	goto z
ae:
	m.StepsLeft = b - 1
	aX = Fn1684(m, w, 12)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		k = c
		l = w
		n = i
		o = 2
		goto b
	}
	P = aX
	goto af
A:
	a1 = *(*int32)(unsafe.Add(a, _consts[20]))
	D = base.B2i32(a1 == 0)
	goto B
C:
	if D != 0 {
		ah = D
		S = i
		goto P
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[28]))
	E = a3
	goto D
E:
	m.StepsLeft = b - 1
	a5 = m.T0[E].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		k = c
		l = E
		n = i
		o = 3
		goto b
	}
	r = a5
	goto F
G:
	a8 = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(a8) <= 11 {
		goto ag
	}
ah:
	aj = *(*int64)(unsafe.Add(a, _consts[30]))
	if aj <= 0 {
		goto c
	}
	ak = base.I64_extend_i32_s(r)
	al = int64(*(*uint32)(unsafe.Add(a, _consts[16])))
	if aj-ak <= al {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
c:
	a9 = *(*int32)(unsafe.Add(a, _consts[32]))
	x = a9
	goto H
ag:
	*(*int32)(unsafe.Add(a, _consts[29])) = 12
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[31])) = 1
	am = *(*int64)(unsafe.Add(a, _consts[33]))
	if am == 0 {
		goto c
	}
	if am-ak <= al {
		f = r
		g = i
		goto a
	}
	goto c
I:
	m.StepsLeft = b - 1
	bb = m.T0[x].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		k = c
		l = r
		n = x
		o = 4
		goto b
	}
	j = bb
	goto J
K:
	if j == 0 {
		f = j
		g = x
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[21]))
	F = be
	goto L
M:
	m.StepsLeft = b - 1
	bg = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		k = c
		l = j
		n = F
		o = 5
		goto b
	}
	Q = bg
	goto N
O:
	bj = 18699368
	bk = *(*int32)(unsafe.Add(a, _consts[16]))
	R = bk + Q
	*(*int32)(unsafe.Add(a, _consts[16])) = R
	bl = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(bl) < uint32(R) {
		goto aj
	}
ak:
	bm = 18699404
	bn = *(*int32)(unsafe.Add(a, _consts[22]))
	y = bn + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = y
	bo = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(y) <= uint32(bo) {
		p = j
		U = y
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = y
	p = j
	U = y
	goto e
aj:
	*(*int32)(unsafe.Add(a, _consts[15])) = R
	goto ak
Q:
	bq = *(*int32)(unsafe.Add(a, _consts[32]))
	G = bq
	goto R
S:
	m.StepsLeft = b - 1
	bs = m.T0[G].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		k = c
		l = G
		n = S
		o = 6
		goto b
	}
	ai = bs
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = t
	bw = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = p
	m.StepsLeft = b
	return t
W:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	V = by
	goto X
Y:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, V, t)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		k = V
		l = f
		n = g
		o = 7
		goto b
	}
	goto Z
aa:
	m.StepsLeft = b
	return 0
}
func Fn2502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ax, ay, az, aA, aB, i, aC, aD, aE, aF, aG, aH, aI, aJ, o int32
	var L, N, c, f, ad, ae, af, aK, aL, aM, aN, aO, aP, aQ, p, aR int32
	var aS, ag, aT, d, O, aU, aV, aW, ah, s, t, q, P, aX, ai, aY int32
	var aj, Q, aZ, a0, g, a1, a2, C, a3, a4, R, a5, ak, a6, a7, u int32
	var a8, S, T, al, am, a9, ba, an, U, D, ao, bb, E, bc, bd, be int32
	var ap, l, n, F, bf, bg, G, bh, bi, H, bj, bk, bl, aq, e, V int32
	var bm, bn, bo, bp, h, bq, v, br, W, X, ar, as, Y, at, bs, j int32
	var bt, r, bu, Z, aa, bv, bw, au, bx, I, J, by, K, ab, av, aw int32
	var bz, bA, bB, bC, w, x, y, z, A, bD, bE, bF, bG, bH, bI, k int32
	var bJ, bK, bL int32
	var ac, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3 int64
	_ = bA
	B = 0
	ax = m.G1
	if ax == 2 {
		goto k
	}
	o = l0
	L = l1
	N = l2
	c = l3
	f = l4
	ad = B
	ae = B
	af = B
l:
	aK = m.G1
	if aK == 2 {
		goto m
	}
	p = B
n:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	d = ad
	O = ae
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	s = L
	t = N
	q = O
	P = af
r:
	aX = m.G1
	if s != 0 {
		goto s
	}
	ai = 1
t:
	if ai != 0 {
		goto u
	}
	T = o
	al = s
	am = t
v:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	U = T
	D = al
	ao = am
x:
	bb = m.G1
	if bb != 0 {
		goto y
	}
	E = d - -64
z:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
	ap = E
B:
	l = U
	n = D
	F = ap
d:
	bf = m.G1
	if bf == 0 {
		goto C
	}
	G = F
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	H = G
F:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(p == 3) != 0 {
		goto G
	}
	aq = n
H:
	e = aq
	V = H
I:
	bm = m.G1
	if bm == 0 {
		goto J
	}
	av = V
	aw = f
K:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(p == 4) != 0 {
		goto L
	}
a:
	bC = m.G1
	if bC == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
k:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 32
	aB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = aC
	L = aJ
	N = aD
	c = aE
	f = aF
	ad = aG
	ae = aH
	af = aI
	goto l
b:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = A
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = P
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 32
	m.StepsLeft = b
	return
m:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	p = aQ
	goto n
o:
	aS = m.G0
	ag = aS - 96
	m.G0 = ag
	aT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d = ag
	O = aT
	goto p
q:
	if O != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = *(*int32)(unsafe.Add(a, uint32(N<<4+L+8)))
	s = base.B2i32(ah == 0)
	t = ah
	q = aW
	P = aV
	goto r
s:
	ai = aX
	goto t
u:
	aY = m.G1
	aj = 0
	if base.B2i32(aY == aj)|base.B2i32(p == aj) != 0 {
		goto O
	}
	g = s
P:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	C = t
R:
	a3 = m.G1
	if a3 == 0 {
		goto S
	}
	R = o
T:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(p == 1) != 0 {
		goto U
	}
V:
	a7 = m.G1
	if a7 == 0 {
		goto a
	}
	u = R
W:
	a8 = m.G1
	if a8 == 0 {
		goto X
	}
	T = u
	al = g
	am = C
	goto v
O:
	Q = 0
	m.StepsLeft = b - 1
	aZ = Fn2311(m, q, t, Q, Q)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		w = o
		x = s
		y = t
		z = f
		A = Q
		goto b
	}
	g = aZ
	goto P
Q:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+83)))
	C = base.B2i32(a2 == 0)
	goto R
S:
	if C != 0 {
		u = o
		goto W
	}
	a4 = base.B2i32(g == 0)
	if g == 0 {
		goto a
	}
	R = a4
	goto T
U:
	m.StepsLeft = b - 1
	Fn1664(m, q, g)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a6 = m.G1
	if a6 == ak {
		w = R
		x = g
		y = C
		z = f
		A = ak
		goto b
	}
	goto V
X:
	S = base.B2i32(f <= 0)
	if f <= 0 {
		l = u
		n = g
		F = S
		goto d
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1238
	if g != 0 {
		U = u
		D = g
		ao = S
		goto x
	}
	l = u
	n = 0
	F = S
	goto d
w:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q)+83)))
	if ba != 0 {
		goto a
	}
	an = 0
	l = T
	n = an
	F = base.B2i32(f <= an)
	goto d
y:
	E = ao
	goto z
A:
	m.StepsLeft = b - 1
	bd = Fn1844(m, E, D)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		w = U
		x = D
		y = E
		z = f
		A = 2
		goto b
	}
	ap = bd
	goto B
C:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = base.B2i32(bg != 114)
	goto D
E:
	if G != 0 {
		e = n
		V = G
		goto I
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = bi
	goto F
G:
	m.StepsLeft = b - 1
	bk = Fn2504(m, l, n, H)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		w = l
		x = n
		y = H
		z = f
		A = 3
		goto b
	}
	aq = bk
	goto H
J:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bn
	bM = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bR
	bo = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bo
	bS = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bX
	bp = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bp
	bY = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = b3
	if 0 <= P {
		I = V
		J = f
		goto c
	}
	h = c
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bq | -2147483648
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch v - 114 {
	case 0, 59:
		goto Z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 56, 57:
		I = h
		J = v
		goto c
	case 25:
		goto aa
	case 44, 55, 58:
		W = h
		goto g
	default:
	}
	if v != 36 {
		I = h
		J = v
		goto c
	}
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	h = bx
	goto Y
c:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if by&1 == 0 {
		ab = I
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if K == 0 {
		ab = K
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(K)+72)) = c
	ab = K
h:
	av = ab
	aw = J
	goto K
g:
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	ar = 1
	if X == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if as <= 0 {
		goto i
	}
	Y = X + 8
	at = as
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	j = bs
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bt | -2147483648
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(r) <= 138 {
		goto ad
	}
	switch r - 158 {
	case 0:
		Z = j
		aa = ar
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto e
	case 15:
		goto f
	default:
	}
	if r != 139 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Z = bu
	aa = ar
j:
	bv = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	m.StepsLeft = b - 1
	Fn2497(m, bv, aa)
	a = m.M
	b = m.StepsLeft
ae:
	au = at - 1
	if au != 0 {
		Y = Y + 16
		at = au
		goto ab
	}
i:
	I = W
	J = v
	goto c
aa:
	br = *(*int32)(unsafe.Add(a, uint32(h)+20))
	W = br
	goto g
f:
	bw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	j = bw
	goto ac
e:
	switch r - 169 {
	case 0, 3:
		Z = j
		aa = 1
		goto j
	default:
		goto ae
	}
ad:
	if r == 36 {
		goto f
	}
	if r != 114 {
		goto e
	}
	goto f
L:
	m.StepsLeft = b - 1
	bA = Fn2333(m, l, 1211, e)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		w = l
		x = e
		y = av
		z = aw
		A = 4
		goto b
	}
	goto a
M:
	m.G0 = d + 96
	goto N
}
func Fn2588(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aG, aH, aI, aJ, aK, g, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, s, e, c, T, U, V, z, W, X, Y, aV, aW, aX, aY, aZ int32
	var a0, a1, t, a2, a3, Z, a4, aa, a5, ab, A, d, h, k, p, q int32
	var a6, B, r, a7, a8, a9, ba, bb, ac, C, bc, ad, l, D, bd, be int32
	var ae, bf, af, bg, bh, E, bi, ag, bj, ah, bk, bl, ai, aj, bm, ak int32
	var u, F, bn, bo, al, bp, am, v, bq, w, br, an, n, bs, G, ao int32
	var bt, H, bu, bv, bw, bx, by, ap, aq, ar, I, bz, o, bA, as, at int32
	var J, bB, au, K, L, N, bC, bD, bE, av, aw, ax, bF, ay, az, aA int32
	var bG, bH, bI, O, P, Q, bJ, bK, bL, bM, bN, bO, i, bP, bQ, bR int32
	var bS, aB, R, x, aC, f, aD, y, aE, aF, S int64
	j = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	s = l0
	e = l1
	c = l2
	T = j
	U = j
	V = j
	z = j
	W = j
	X = j
	Y = j
	aB = 0
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	t = j
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	A = T
	d = U
	h = V
	k = W
	p = X
	q = Y
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	l = A
	D = z
	x = aB
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	f = x
q:
	be = m.G1
	if d != 0 {
		goto r
	}
	ae = 1
s:
	if ae != 0 {
		goto t
	}
	ag = l
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	F = ag
w:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
	am = F
y:
	v = am
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	w = v
	y = f
b:
	br = m.G1
	if br != 0 {
		goto B
	}
	an = d
C:
	n = an
	aE = y
D:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	H = d
F:
	bu = m.G1
	if bu == 0 {
		goto G
	}
H:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(t == 2) != 0 {
		goto I
	}
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	ap = n
	aq = h
L:
	ar = ap
	I = aq
M:
	bz = m.G1
	if bz == 0 {
		goto N
	}
	ay = D
O:
	az = I
	aA = ay
P:
	bG = m.G1
	if bG == 0 {
		goto Q
	}
a:
	bI = m.G1
	if bI == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 48
	aK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bS = *(*int64)(unsafe.Add(a, uint32(g)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = aL
	e = aU
	c = aM
	T = aN
	U = aO
	V = aP
	z = aQ
	W = aR
	X = aS
	Y = aT
	aB = bS
	goto i
c:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = Q
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = q
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 48
	m.StepsLeft = b
	return
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	t = a1
	goto k
l:
	a3 = m.G0
	Z = a3 - 16
	m.G0 = Z
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+136))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+28))
	A = base.B2i32(ab <= 0)
	d = a4
	h = ab
	k = aa
	p = a5
	q = Z
	goto m
n:
	if A == 0 {
		goto T
	}
	ad = z
U:
	R = base.I64_extend_i32_s(h)
	l = base.B2i32(R&(R-1) != 0)
	D = ad
	x = R
	goto o
T:
	B = 0
	r = d + 12
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if a7 == c {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r-4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a8 != a9 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if ba != bb {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac == 179 {
		goto d
	}
	az = B
	aA = ac
	goto P
W:
	ad = bc
	goto U
d:
	C = B + 1
	bc = base.B2i32(h != C)
	if h != C {
		B = C
		r = r + 20
		goto V
	}
	goto W
p:
	if l != 0 {
		w = l
		y = x
		goto b
	}
	if h != 0 {
		goto X
	}
	aC = 20
Y:
	f = aC
	goto q
X:
	aC = x * 40
	goto Y
r:
	ae = be
	goto s
t:
	bf = m.G1
	af = 0
	if base.B2i32(bf == af)|base.B2i32(t == af) != 0 {
		goto Z
	}
	E = l
aa:
	bi = m.G1
	if bi == 0 {
		v = E
		goto z
	}
	ag = E
	goto u
Z:
	m.StepsLeft = b - 1
	bg = Fn1684(m, k, f)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		O = l
		P = d
		S = f
		Q = 0
		goto c
	}
	E = bg
	goto aa
v:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+380))
	bk = base.B2i32(uint32(ah) <= uint32(d))
	if uint32(ah) <= uint32(d) {
		u = bk
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)+372))
	if uint32(bl) <= uint32(d) {
		goto ab
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+376))
	bm = base.B2i32(uint32(d) < uint32(aj))
	if uint32(d) < uint32(aj) {
		u = bm
		goto e
	}
	aD = int64(*(*uint16)(unsafe.Add(a, uint32(k)+334)))
	ak = base.B2i32(uint64(f) <= uint64(aD))
	if uint64(f) <= uint64(aD) {
		w = ak
		y = f
		goto b
	}
	u = ak
e:
	F = u
	goto w
ab:
	ai = base.B2i32(uint64(f) < 129)
	if uint64(f) < 129 {
		w = ai
		y = f
		goto b
	}
	u = ai
	goto e
x:
	m.StepsLeft = b - 1
	bo = Fn1685(m, k, d, f)
	a = m.M
	b = m.StepsLeft
	al = 1
	bp = m.G1
	if bp == al {
		O = F
		P = d
		S = f
		Q = al
		goto c
	}
	am = bo
	goto y
A:
	if v != 0 {
		n = v
		aE = f
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	goto a
B:
	an = w
	goto C
E:
	G = h*20 + n
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ao
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(G))) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	bt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bt + 1
	if h < ao {
		goto a
	}
	H = base.B2i32(h <= p)
	goto F
G:
	if H != 0 {
		ar = n
		I = h
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	goto H
I:
	m.StepsLeft = b - 1
	Fn1725(m, s, 16806991, q)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		O = n
		P = H
		S = aE
		Q = 2
		goto c
	}
	goto J
K:
	by = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ap = by
	aq = p
	goto L
N:
	o = ar + I*20
	bA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -1
	at = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if J == 0 {
		goto f
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bB == 179 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if au <= 0 {
		goto f
	}
	K = 0
	L = J + 8
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bC != 168 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if as != bD {
		goto g
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(N)+32)))
	if at&65535 == bE {
		ax = K
		goto ad
	}
g:
	av = K + 1
	if av != au {
		K = av
		L = L + 16
		goto ac
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aw + 1
	ax = aw
ad:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ax
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ay = bF
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	if aA&255 == 168 {
		goto ae
	}
af:
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(az)
	goto a
ae:
	bH = 170
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bH)
	goto af
R:
	m.G0 = q + 16
	goto S
}
func Fn2609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, aV, aW, ad, ae, aX, af, aY, j, aZ, ag, a0, k, l, L, a1 int64
	var ah, a2, n, a3, ai, a4, f, aj, D int64
	var E, a5, a6, a7, a8, a9, g, ba, bb, bc, bd, be, bf, u, ak, e int32
	var al, am, an, bg, bh, bi, bj, bk, bl, bm, v, bn, bo, ao, o, N int32
	var bp, bq, ap, w, br, bs, bt, bu, aq, p, O, bv, bw, ar, x, bx int32
	var by, bz, bA, as, y, q, r, P, bB, at, bC, au, bD, bE, Q, bF int32
	var R, bG, bH, av, bI, aw, c, bJ, ax, bK, ay, bL, bM, bN, bO, bP int32
	var az, bQ, bR, t, S, bS, bT, bU, bV, bW, bX, bY, T, bZ, b0, aA int32
	var b1, z, aB, aC, b2, aD, b3, b4, b5, b6, b7, U, b8, aE, b9, d int32
	var V, ca, cb, cc, cd, aF, ce, aG, W, cf, aH, cg, ch, aI, aJ, A int32
	var ci, aK, aL, aM, aN, cj, ck, cl, cm, cn, co, aO, cp, cq, cr, cs int32
	var ct, cu, s, X, cv, cw, aP, B, cx, cy, cz, cA, aQ, h, F, cB int32
	var cC, aR, C, cD, cE, cF, cG, cH, aS, aT, aU, cI, cJ, G, H, I int32
	var J, K, cK, cL, cM, cN, cO, cP, i, cQ, cR, cS int32
	var Y, Z, aa, ab float64
	_, _, _, _ = bu, bA, cA, cG
	ac = 0
	E = 0
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	u = l0
	ak = l1
	e = l2
	ad = ac
	ae = ac
	al = E
	am = E
	an = E
j:
	bg = m.G1
	if bg == 2 {
		goto k
	}
	v = E
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	y = ak
	l = ad
	L = ae
	q = al
	r = am
	P = an
n:
	bB = m.G1
	if y != 0 {
		goto o
	}
	at = 1
p:
	if at != 0 {
		goto q
	}
	R = y
r:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(v == 1) != 0 {
		goto s
	}
	aw = R
t:
	c = aw
u:
	bJ = m.G1
	if c != 0 {
		goto v
	}
	ax = 1
w:
	if ax != 0 {
		goto x
	}
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
	aS = e
	aj = l
	aT = q
	aU = r
A:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(v == 3) != 0 {
		goto B
	}
g:
	m.StepsLeft = b
	return
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 40
	a9 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(g)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aW = *(*int64)(unsafe.Add(a, uint32(g)+28))
	be = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = ba
	ak = bf
	e = bb
	ad = aV
	ae = aW
	al = bc
	am = bd
	an = be
	goto j
f:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = K
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = P
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 40
	m.StepsLeft = b
	return
k:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	v = bm
	goto l
m:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(o)+16)))
	if N&36 != 0 {
		goto C
	}
	if N&8 != 0 {
		goto D
	}
	af = 0
	if N&18 == 0 {
		j = af
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bp == 0 {
		j = af
		goto a
	}
	bq = m.G0
	ap = 16
	w = bq - ap
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	m.StepsLeft = b - 1
	bu = Fn1838(m, br, w+8, bs, bt)
	a = m.M
	b = m.StepsLeft
	aY = *(*int64)(unsafe.Add(a, uint32(w)+8))
	m.G0 = w + ap
	j = aY
a:
	aq = base.I32_wrap_i64(j)
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	if O&36 != 0 {
		goto E
	}
	if O&8 != 0 {
		goto F
	}
	ag = 0
	if O&18 == 0 {
		k = ag
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bv == 0 {
		k = ag
		goto b
	}
	bw = m.G0
	ar = 16
	x = bw - ar
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	by = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(p)+18)))
	m.StepsLeft = b - 1
	bA = Fn1838(m, bx, x+8, by, bz)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	m.G0 = x + ar
	k = a0
b:
	as = aq<<3 + 48
	y = base.B2i32(ao == 0)
	l = base.I64_extend_i32_u(as)
	L = k
	q = as
	r = ao
	P = aq
	goto n
C:
	aX = *(*int64)(unsafe.Add(a, uint32(o)))
	j = aX
	goto a
D:
	Y = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(Y, float64(-9.223372036854775e+18)) != 0 {
		goto G
	}
	if base.F64_gt(Y, float64(9.223372036854775e+18)) != 0 {
		goto H
	}
	j = base.I64_trunc_sat_f64_s(Y)
	goto a
G:
	j = int64(-9223372036854775807 - 1)
	goto a
H:
	j = 9223372036854775807
	goto a
E:
	aZ = *(*int64)(unsafe.Add(a, uint32(p)))
	k = aZ
	goto b
F:
	Z = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(Z, float64(-9.223372036854775e+18)) != 0 {
		goto I
	}
	if base.F64_gt(Z, float64(9.223372036854775e+18)) != 0 {
		goto J
	}
	k = base.I64_trunc_sat_f64_s(Z)
	goto b
I:
	k = int64(-9223372036854775807 - 1)
	goto b
J:
	k = 9223372036854775807
	goto b
o:
	at = bB
	goto p
q:
	bC = m.G1
	au = 0
	if base.B2i32(bC == au)|base.B2i32(v == au) != 0 {
		goto K
	}
	Q = y
L:
	bF = m.G1
	if bF == 0 {
		c = Q
		goto u
	}
	R = Q
	goto r
K:
	m.StepsLeft = b - 1
	bD = Fn1684(m, r, l)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		G = y
		H = e
		D = l
		I = q
		J = r
		K = 0
		goto f
	}
	Q = bD
	goto L
s:
	m.StepsLeft = b - 1
	bH = Fn1669(m, l)
	a = m.M
	b = m.StepsLeft
	av = 1
	bI = m.G1
	if bI == av {
		G = R
		H = e
		D = l
		I = q
		J = r
		K = av
		goto f
	}
	aw = bH
	goto t
v:
	ax = bJ
	goto w
x:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(v == 2) != 0 {
		goto M
	}
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
	goto y
M:
	ay = 0
	bL = m.G1
	if bL == 2 {
		goto P
	}
	t = u
	S = ay
Q:
	bS = m.G1
	if bS == 2 {
		goto R
	}
	T = ay
S:
	bZ = m.G1
	b0 = m.G1
	if b0 != 0 {
		goto T
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+17)))
	z = aA
	aB = base.B2i32(b1&144 == 0)
U:
	if aB != 0 {
		goto V
	}
	aC = 1
W:
	if aC != 0 {
		goto X
	}
Y:
	b6 = m.G1
	if b6 == 0 {
		goto Z
	}
aa:
	U = z
ab:
	b8 = m.G1
	if b8 == 0 {
		goto ac
	}
	d = t
	V = U
ad:
	ca = m.G1
	if ca == 0 {
		goto ae
	}
	W = V
af:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(T == 1) != 0 {
		goto ag
	}
ah:
	ch = m.G1
	if ch == 0 {
		goto ai
	}
c:
	cs = m.G1
	if cs == 1 {
		G = c
		H = e
		D = l
		I = q
		J = r
		K = 2
		goto f
	}
	goto N
P:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	bR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	t = bQ
	S = bR
	goto Q
h:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aN
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	goto c
R:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	T = bY
	goto S
T:
	z = S
	aB = S
	goto U
V:
	aC = bZ
	goto W
X:
	b2 = m.G1
	aD = 0
	if base.B2i32(b2 == aD)|base.B2i32(T == aD) != 0 {
		goto aj
	}
ak:
	b4 = m.G1
	if b4 == 0 {
		goto al
	}
	goto Y
aj:
	m.StepsLeft = b - 1
	Fn1730(m, z)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		aL = t
		aM = z
		aN = 0
		goto h
	}
	goto ak
al:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	U = b5
	goto ab
Z:
	b7 = 1
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(b7)
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 7
	aE = *(*int32)(unsafe.Add(a, uint32(U)+20))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+83)))
	d = aE
	V = b9
	goto ad
ae:
	if V != 0 {
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if cb != 0 {
		goto c
	}
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < cd {
		goto am
	}
an:
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(aF)
	ce = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = ce + 1
	aG = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if aG == aF {
		goto c
	}
	W = aG
	goto af
am:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto an
ag:
	m.StepsLeft = b - 1
	Fn1725(m, W, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cg = m.G1
	if cg == aH {
		aL = d
		aM = W
		aN = aH
		goto h
	}
	goto ah
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = 7
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+164))
	if aJ == 0 {
		goto c
	}
	A = aJ
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 7
	ci = *(*int32)(unsafe.Add(a, uint32(A)+40))
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = ci + 1
	aK = *(*int32)(unsafe.Add(a, uint32(A)+164))
	if aK != 0 {
		A = aK
		goto ao
	}
	goto c
O:
	m.StepsLeft = b
	return
z:
	if q != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	if X&36 != 0 {
		goto ar
	}
	if X&8 != 0 {
		goto as
	}
	ah = 0
	if X&18 == 0 {
		n = ah
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if cv == 0 {
		n = ah
		goto d
	}
	cw = m.G0
	aP = 16
	B = cw - aP
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(s)+18)))
	m.StepsLeft = b - 1
	cA = Fn1838(m, cx, B+8, cy, cz)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	m.G0 = B + aP
	n = a2
d:
	aQ = base.I32_wrap_i64(L)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if F&36 != 0 {
		goto at
	}
	if F&8 != 0 {
		goto au
	}
	ai = 0
	if F&18 == 0 {
		f = ai
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cB == 0 {
		f = ai
		goto e
	}
	cC = m.G0
	aR = 16
	C = cC - aR
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = b - 1
	cG = Fn1838(m, cD, C+8, cE, cF)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	m.G0 = C + aR
	f = a4
e:
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(f)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 48
	aS = h
	aj = f
	aT = F
	aU = aQ
	goto A
ap:
	base.MemoryFill(m, c, int32(0), q)
	goto aq
ar:
	a1 = *(*int64)(unsafe.Add(a, uint32(s)))
	n = a1
	goto d
as:
	aa = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(aa, float64(-9.223372036854775e+18)) != 0 {
		goto av
	}
	if base.F64_gt(aa, float64(9.223372036854775e+18)) != 0 {
		goto aw
	}
	n = base.I64_trunc_sat_f64_s(aa)
	goto d
av:
	n = int64(-9223372036854775807 - 1)
	goto d
aw:
	n = 9223372036854775807
	goto d
at:
	a3 = *(*int64)(unsafe.Add(a, uint32(h)))
	f = a3
	goto e
au:
	ab = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(ab, float64(-9.223372036854775e+18)) != 0 {
		goto ax
	}
	if base.F64_gt(ab, float64(9.223372036854775e+18)) != 0 {
		goto ay
	}
	f = base.I64_trunc_sat_f64_s(ab)
	goto e
ax:
	f = int64(-9223372036854775807 - 1)
	goto e
ay:
	f = 9223372036854775807
	goto e
B:
	m.StepsLeft = b - 1
	Fn1800(m, u, c, 48, 0, 1249)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		G = c
		H = aS
		D = aj
		I = aT
		J = aU
		K = 3
		goto f
	}
	goto g
	goto g
}
func Fn2818(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cS, cT, cU, cV, cW, h, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, J, aF, bh, E, o, bi, p, bj, K, bk, c7, c8, c9, da, db int32
	var dc, dd, q, de, df, bl, bm, dg, V, k, L, W, dh, bn, di, dj int32
	var u, dk, aG, dl, dm, X, dn, bo, do, dp, dq, Y, dr, bp, ds, dt int32
	var r, du, bq, g, Z, dv, N, dw, br, bs, dx, O, dy, dz, dA, dB int32
	var dC, P, dD, dE, dF, dG, dH, c, bt, bu, aH, aa, dI, dJ, dK, dL int32
	var dM, dN, dO, aI, dP, bv, s, ab, dQ, dR, F, ac, dS, aJ, dT, bw int32
	var bx, by, ad, ae, dU, bz, bA, dV, dW, aK, dX, bB, dY, dZ, d0, d1 int32
	var bC, d2, bD, bE, af, ag, aL, aM, d3, d4, d5, ah, bF, bG, aN, d6 int32
	var bH, d7, d8, d9, aO, ea, eb, bI, bJ, ec, bK, bL, bM, bN, bO, ed int32
	var ee, ef, eg, eh, ei, Q, ej, ek, el, G, em, aP, en, ai, aQ, eo int32
	var bP, aj, ep, eq, er, bQ, aR, ak, es, R, et, eu, ev, ew, ex, S int32
	var ey, ez, eA, eB, eC, d, bR, bS, aS, al, eD, eE, eF, eG, eH, eI int32
	var eJ, aT, eK, bT, t, am, eL, eM, H, an, eN, aU, eO, bU, bV, bW int32
	var ao, ap, eP, bX, bY, eQ, eR, aV, eS, bZ, eT, eU, eV, eW, b0, eX int32
	var b1, b2, aq, ar, aW, aX, eY, eZ, e0, as, b3, b4, aY, e1, b5, e2 int32
	var e3, e4, aZ, e5, e6, b6, b7, e7, b8, b9, ca, cb, cc, e8, e9, fa int32
	var fb, fc, fd, T, fe, ff, fg, I, fh, a0, fi, fj, fk, at, au, fl int32
	var a1, fm, a2, fn, a3, fo, fp, fq, fr, fs, cd, ft, fu, f, av, fv int32
	var fw, fx, fy, fz, fA, fB, ce, fC, fD, aw, cf, fE, fF, cg, ax, fG int32
	var ch, fH, a4, a5, a6, fI, ci, fJ, fK, cj, fL, fM, fN, fO, fP, fQ int32
	var fR, fS, ck, fT, fU, fV, a7, fW, cl, cm, fX, ay, fY, cn, fZ, co int32
	var cp, e, a8, cq, cr, cs, a9, ct, cu, cv, l, ba, cw, cx, cy, bb int32
	var cz, U, cA, az, cB, bc, cC, cD, bd, aA, cE, cF, cG, cH, cI, cJ int32
	var f0, cK, n, f1, aB, aC, cL, cM, be, aD, cN, cO, cP, bf, bg, f2 int32
	var f3, cQ, cR, f4, v, w, x, y, z, A, B, f5, f6, f7, f8, f9 int32
	var ga, i, gb, gc, gd int32
	var ge, aE, gf, C, D int64
	j = 0
	cS = m.G1
	if cS == 2 {
		goto n
	}
	J = l0
	aF = j
	bh = j
	E = j
	o = j
	bi = j
	p = j
	bj = j
	K = j
	bk = j
	aE = 0
o:
	c7 = m.G1
	if c7 == 2 {
		goto p
	}
	q = j
q:
	de = m.G1
	if de == 0 {
		goto r
	}
	V = bh
	k = bi
	L = bj
	W = bk
s:
	dh = m.G1
	bn = 0
	if base.B2i32(dh == bn)|base.B2i32(q == bn) != 0 {
		goto t
	}
	u = aF
u:
	dk = m.G1
	if dk != 0 {
		goto v
	}
	aG = u - 100
w:
	dl = m.G1
	if dl == 0 {
		goto x
	}
	X = aG
y:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(q == 1) != 0 {
		goto z
	}
	C = aE
A:
	dp = m.G1
	if dp == 0 {
		goto B
	}
	Y = X
C:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(q == 2) != 0 {
		goto D
	}
	r = K
E:
	du = m.G1
	if du == 0 {
		goto F
	}
	g = u
	Z = Y
G:
	dv = m.G1
	if dv|Z == 0 {
		goto H
	}
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(q == 3) != 0 {
		goto I
	}
	aP = Z
J:
	en = m.G1
	if en == 0 {
		ay = aP
		goto K
	}
	ai = aP
	aQ = E
g:
	eo = m.G1
	if eo == 0 {
		goto L
	}
	aj = aQ
M:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(q == 4) != 0 {
		goto N
	}
O:
	er = m.G1
	if er != 0 {
		goto P
	}
	bQ = 17930200
Q:
	aR = ai
	ak = bQ
R:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(q == 5) != 0 {
		goto S
	}
	a0 = aR
T:
	fi = m.G1
	if fi == 0 {
		goto U
	}
	at = ak
	au = p
V:
	fl = m.G1
	if fl|au == 0 {
		goto W
	}
	a2 = o
X:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(q == 6) != 0 {
		goto Y
	}
	cl = a2
Z:
	cm = cl
aa:
	fX = m.G1
	if fX == 0 {
		goto ab
	}
ac:
	ay = a0
K:
	fY = m.G1
	if fY == 0 {
		goto ad
	}
	cO = g
	cP = W
ae:
	bf = cO
	bg = cP
h:
	f2 = m.G1
	if f2 == 0 {
		goto af
	}
	cQ = bf
ag:
	cR = cQ
ah:
	f4 = m.G1
	if f4 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 48
	cW = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ge = *(*int64)(unsafe.Add(a, uint32(h)+40))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = cX
	aF = cY
	bh = c6
	E = cZ
	o = c0
	bi = c1
	p = c2
	bj = c3
	K = c5
	bk = c4
	aE = ge
	goto o
b:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = B
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = A
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = D
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 48
	m.StepsLeft = b
	return 0
p:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	q = dd
	goto q
r:
	df = m.G0
	bl = df - 16
	m.G0 = bl
	bm = *(*int32)(unsafe.Add(a, uint32(J)+56))
	dg = *(*int32)(unsafe.Add(a, uint32(bm)))
	V = dg
	k = bm
	L = bl
	W = 3
	goto s
t:
	m.StepsLeft = b - 1
	di = Fn1714(m, V)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		v = aF
		w = V
		x = E
		y = o
		z = p
		A = K
		D = aE
		B = 0
		goto b
	}
	u = di
	goto u
v:
	aG = V
	goto w
x:
	switch aG {
	case 0:
	case 1:
		bf = u
		bg = W
		goto h
	default:
		cR = u
		goto ah
	}
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	X = dm
	goto y
z:
	m.StepsLeft = b - 1
	gf = Fn1715(m, X, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	do = m.G1
	if do == bo {
		v = u
		w = X
		x = E
		y = o
		z = p
		A = K
		D = aE
		B = bo
		goto b
	}
	C = gf
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = C
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = dq
	goto C
D:
	bp = 1
	m.StepsLeft = b - 1
	ds = Fn1823(m, Y, bp)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bp {
		v = u
		w = Y
		x = E
		y = o
		z = p
		A = K
		D = C
		B = 2
		goto b
	}
	r = ds
	goto E
F:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	g = bq
	Z = base.B2i32(bq == 0)
	goto G
H:
	N = *(*int32)(unsafe.Add(a, uint32(g)+120))
	dw = base.B2i32(N == 0)
	if N == 0 {
		ai = dw
		aQ = N
		goto g
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(g)+144)))
	bs = base.B2i32(uint32(br) < 2)
	if uint32(br) < 2 {
		ai = bs
		aQ = N
		goto g
	}
	aR = bs
	ak = N + 40
	goto R
I:
	O = 0
	dy = m.G1
	if dy == 2 {
		goto aj
	}
	c = 17930200
	bt = O
	bu = O
	aH = O
	aa = O
ak:
	dI = m.G1
	if dI == 2 {
		goto al
	}
	aI = O
am:
	dP = m.G1
	if dP == 0 {
		goto an
	}
	s = bt
	ab = bu
ao:
	dQ = m.G1
	if dQ == 0 {
		goto ap
	}
	F = ab
	ac = aH
aq:
	dS = m.G1
	if dS == 0 {
		goto ar
	}
	ad = ac
	ae = aa
as:
	dU = m.G1
	bz = 0
	if base.B2i32(dU == bz)|base.B2i32(aI == bz) != 0 {
		goto at
	}
	aK = s
au:
	dX = m.G1
	if dX == 0 {
		goto av
	}
	bD = aK
	bE = F
aw:
	af = bD
	ag = bE
	aL = ad
	aM = ae
i:
	d3 = m.G1
	if d3 == 0 {
		goto ax
	}
	ah = af
	bF = ag
	bG = aL
	aN = aM
ay:
	d6 = m.G1
	if d6 == 0 {
		goto az
	}
aA:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aI == 1) != 0 {
		goto aB
	}
	bI = aN
aC:
	bJ = bI
aD:
	ec = m.G1
	if ec == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	em = m.G1
	if em == 1 {
		v = g
		w = Z
		x = E
		y = o
		z = p
		A = r
		D = C
		B = 3
		goto b
	}
	aP = G
	goto J
aj:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 20
	dC = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(P)))
	dE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c = dD
	bt = dH
	bu = dE
	aH = dF
	aa = dG
	goto ak
j:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bO
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bN
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 20
	G = 0
	goto c
al:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aI = dO
	goto am
an:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	s = bv
	ab = base.B2i32(bv&18 == 0)
	goto ao
ap:
	if ab != 0 {
		ah = s
		bF = ab
		bG = aH
		aN = aa
		goto ay
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = dR
	ac = base.B2i32(s&1024 == 0)
	goto aq
ar:
	if ac != 0 {
		af = s
		ag = F
		aL = ac
		aM = aa
		goto i
	}
	aJ = 0
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = dT + F
	if bw <= aJ {
		goto aF
	}
	by = bw
aG:
	ad = by
	ae = aJ
	goto as
aF:
	bx = 1
	if s&16 == 0 {
		af = s
		ag = F
		aL = bx
		aM = aJ
		goto i
	}
	by = bx
	goto aG
at:
	bA = 1
	m.StepsLeft = b - 1
	dV = Fn1726(m, c, ad, bA)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == bA {
		bK = s
		bL = F
		bM = ad
		bN = ae
		bO = 0
		goto j
	}
	aK = dV
	goto au
av:
	if aK != 0 {
		bJ = ae
		goto aD
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB != 0 {
		goto aH
	}
aI:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = d0 + d1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bC
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bD = d2 & -1537
	bE = bC
	goto aw
aH:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, dY+dZ, int32(0), bB)
	goto aI
ax:
	d4 = af | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(d4)
	if ag != 0 {
		d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		G = d5
		goto c
	}
	G = 0
	goto c
az:
	bH = 514
	if ah&bH != bH {
		goto aJ
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if d7 == 1 {
		d8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		G = d8
		goto c
	}
aJ:
	if ah&1 == 0 {
		goto aA
	}
	G = 0
	goto c
aB:
	aO = 1
	m.StepsLeft = b - 1
	ea = Fn1677(m, c, aO)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == aO {
		bK = ah
		bL = bF
		bM = bG
		bN = aN
		bO = aO
		goto j
	}
	bI = ea
	goto aC
aE:
	G = bJ
	goto c
L:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(bP)+64)) = 25
	aj = bP
	goto M
N:
	m.StepsLeft = b - 1
	Fn1732(m, aj, 25)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		v = g
		w = ai
		x = aj
		y = o
		z = p
		A = r
		D = C
		B = 4
		goto b
	}
	goto O
P:
	bQ = aj
	goto Q
S:
	R = 0
	et = m.G1
	if et == 2 {
		goto aK
	}
	d = ak
	bR = R
	bS = R
	aS = R
	al = R
aL:
	eD = m.G1
	if eD == 2 {
		goto aM
	}
	aT = R
aN:
	eK = m.G1
	if eK == 0 {
		goto aO
	}
	t = bR
	am = bS
aP:
	eL = m.G1
	if eL == 0 {
		goto aQ
	}
	H = am
	an = aS
aR:
	eN = m.G1
	if eN == 0 {
		goto aS
	}
	ao = an
	ap = al
aT:
	eP = m.G1
	bX = 0
	if base.B2i32(eP == bX)|base.B2i32(aT == bX) != 0 {
		goto aU
	}
	aV = t
aV:
	eS = m.G1
	if eS == 0 {
		goto aW
	}
	b1 = aV
	b2 = H
aX:
	aq = b1
	ar = b2
	aW = ao
	aX = ap
k:
	eY = m.G1
	if eY == 0 {
		goto aY
	}
	as = aq
	b3 = ar
	b4 = aW
	aY = aX
aZ:
	e1 = m.G1
	if e1 == 0 {
		goto a0
	}
a1:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(aT == 1) != 0 {
		goto a2
	}
	b6 = aY
a3:
	b7 = b6
a4:
	e7 = m.G1
	if e7 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fh = m.G1
	if fh == 1 {
		v = g
		w = aR
		x = ak
		y = o
		z = p
		A = r
		D = C
		B = 5
		goto b
	}
	a0 = I
	goto T
aK:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 20
	ex = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(S)))
	ez = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(S)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d = ey
	bR = eC
	bS = ez
	aS = eA
	al = eB
	goto aL
l:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = cc
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(T))) = d
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = cb
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	I = 0
	goto d
aM:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	aT = eJ
	goto aN
aO:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	t = bT
	am = base.B2i32(bT&18 == 0)
	goto aP
aQ:
	if am != 0 {
		as = t
		b3 = am
		b4 = aS
		aY = al
		goto aZ
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = eM
	an = base.B2i32(t&1024 == 0)
	goto aR
aS:
	if an != 0 {
		aq = t
		ar = H
		aW = an
		aX = al
		goto k
	}
	aU = 0
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = eO + H
	if bU <= aU {
		goto a6
	}
	bW = bU
a7:
	ao = bW
	ap = aU
	goto aT
a6:
	bV = 1
	if t&16 == 0 {
		aq = t
		ar = H
		aW = bV
		aX = aU
		goto k
	}
	bW = bV
	goto a7
aU:
	bY = 1
	m.StepsLeft = b - 1
	eQ = Fn1726(m, d, ao, bY)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == bY {
		b8 = t
		b9 = H
		ca = ao
		cb = ap
		cc = 0
		goto l
	}
	aV = eQ
	goto aV
aW:
	if aV != 0 {
		b7 = ap
		goto a4
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bZ != 0 {
		goto a8
	}
a9:
	eV = *(*int32)(unsafe.Add(a, uint32(d)))
	eW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b0 = eV + eW
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b0
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	b1 = eX & -1537
	b2 = b0
	goto aX
a8:
	eT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, eT+eU, int32(0), bZ)
	goto a9
aY:
	eZ = aq | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(eZ)
	if ar != 0 {
		e0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
		I = e0
		goto d
	}
	I = 0
	goto d
a0:
	b5 = 514
	if as&b5 != b5 {
		goto ba
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if e2 == 1 {
		e3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
		I = e3
		goto d
	}
ba:
	if as&1 == 0 {
		goto a1
	}
	I = 0
	goto d
a2:
	aZ = 1
	m.StepsLeft = b - 1
	e5 = Fn1677(m, d, aZ)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == aZ {
		b8 = as
		b9 = b3
		ca = b4
		cb = aY
		cc = aZ
		goto l
	}
	b6 = e5
	goto a3
a5:
	I = b7
	goto d
U:
	fj = *(*int32)(unsafe.Add(a, uint32(g)+36))
	fk = *(*int32)(unsafe.Add(a, uint32(g)))
	at = fk
	au = fj
	goto V
W:
	a1 = 0
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(at)+83)))
	if fm == a1 {
		cm = a1
		goto aa
	}
	a2 = a1
	goto X
Y:
	a3 = 0
	fo = m.G1
	if fo == 2 {
		goto bb
	}
	f = at
	av = au
bc:
	fv = m.G1
	if fv == 2 {
		goto bd
	}
	ce = a3
be:
	fC = m.G1
	if fC == 0 {
		goto bf
	}
	aw = a3
	cf = a3
bg:
	fE = m.G1
	if fE == 0 {
		goto bh
	}
	a6 = av
bi:
	fI = m.G1
	ci = 0
	if base.B2i32(fI == ci)|base.B2i32(ce == ci) != 0 {
		goto bj
	}
bk:
	fK = m.G1
	if fK == 0 {
		goto bl
	}
	cj = a6
bm:
	fL = m.G1
	if fL == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fW = m.G1
	if fW == 1 {
		v = g
		w = a0
		x = at
		y = a2
		z = au
		A = r
		D = C
		B = 6
		goto b
	}
	cl = a7
	goto Z
bb:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 8
	fs = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(cd)))
	fu = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	f = ft
	av = fu
	goto bc
bo:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = f
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = a6
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 8
	a7 = 0
	goto e
bd:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	ce = fB
	goto be
bf:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	aw = fD
	cf = base.B2i32(av == 3082)
	goto bg
bh:
	if cf|aw&255 == 0 {
		cj = av
		goto bm
	}
	fF = base.B2i32(aw&255 == 0)
	if aw&255 == 0 {
		a5 = fF
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if cg != 0 {
		a5 = cg
		goto m
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = ax
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(ax)
	fG = *(*int32)(unsafe.Add(a, uint32(f)+328))
	ch = fG - 1
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = ch
	if ch == ax {
		goto bp
	}
	a4 = ax
bq:
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(a4)
	a5 = a4
m:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 7
	a6 = a5
	goto bi
bp:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	a4 = fH
	goto bq
bj:
	m.StepsLeft = b - 1
	Fn1732(m, f, 7)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bo
	}
	goto bk
bl:
	a7 = 7
	goto e
bn:
	fM = *(*int32)(unsafe.Add(a, uint32(f)+72))
	a7 = cj & fM
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cm
	goto ac
ad:
	cn = 78
	fZ = base.B2i32(r <= 0)
	if r <= 0 {
		bf = fZ
		bg = cn
		goto h
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if 2 <= cp {
		goto br
	}
	aD = ay
	cN = co
bs:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(k+cN<<2)+24)) = ay + r - aD
	cO = aD
	cP = cn
	goto ae
br:
	e = ay
	a8 = k + 24
	cq = 0
	cr = co
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	a9 = cs & 255
	if 0 <= cs {
		goto bu
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	cu = ct & 255
	if 0 <= ct {
		goto bv
	}
	cv = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= cv {
		goto bw
	}
	l = L + 8
	ba = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= ba {
		goto bx
	}
	cw = 255
	cx = ba & cw
	cy = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	bb = cy & cw
	if 0 <= cy {
		goto by
	}
	cz = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	U = (cz&127 | cx<<14) & 2080895
	if 0 <= cz {
		goto bz
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	az = (bb<<14 | cA&127) & 2080895
	if 0 <= cA {
		goto bA
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bc = cB | U<<14
	cC = base.I32_extend8_s(cB)
	if 0 <= cC {
		goto bB
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	bd = cD&255 | az<<14
	aA = az | U<<7
	if 0 <= cD {
		goto bC
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	cF = cE&255 | bc<<14
	if 0 <= cE {
		goto bD
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	cI = cH&255 | bd<<14
	cJ = cF & 2080895
	if 0 <= cH {
		goto bE
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	cK = 15
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(cI<<8&532709120|(f0|cJ<<(uint(cK)%32))) | base.I64_extend_i32_u(int32(uint32(cC)>>3)&cK|aA<<4)<<32
	n = 9
a:
	f1 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aB = n
	aC = f1 & 2147483647
f:
	cL = aC + cq
	*(*int32)(unsafe.Add(a, uint32(a8))) = cL
	cM = aB + e
	be = cr + 1
	if be < cp-1 {
		e = cM
		a8 = a8 + 4
		cq = cL
		cr = be
		goto bt
	}
	aD = cM
	cN = be
	goto bs
bu:
	aB = 1
	aC = a9
	goto f
bv:
	aB = 2
	aC = cu | a9<<7&16256
	goto f
bw:
	aB = 3
	aC = cv | (a9<<14&2080768 | cu<<7&16256)
	goto f
bx:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(ba) & 255
	n = 1
	goto a
by:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(cx<<7&16256 | bb)
	n = 2
	goto a
bz:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(U | bb<<7&16256)
	n = 3
	goto a
bA:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(az | U<<7)
	n = 4
	goto a
bB:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bc|az<<7) | base.I64_extend_i32_u(int32(uint32(U)>>18))<<32
	n = 5
	goto a
bC:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bd|bc<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aA)>>18))<<32
	n = 6
	goto a
bD:
	cG = 7
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(cF&-266354561|bd<<(uint(cG)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aA)>>11))<<32
	n = cG
	goto a
bE:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(cI&-266354561|cJ<<7) | base.I64_extend_i32_u(int32(uint32(aA)>>4))<<32
	n = 8
	goto a
af:
	f3 = *(*int32)(unsafe.Add(a, uint32(J)+60))
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = bg | f3
	cQ = 0
	goto ag
ai:
	m.G0 = L + 16
	m.StepsLeft = b
	return cR
}
func Fn2833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a9, ba, bb, bc, bd, f, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var i, v, w, ad, ae, af, ag, ah, ai, bn, bo, bp, bq, br, bs, bt int32
	var J, bu, aj, x, ak, al, K, am, c, L, y, bv, an, ao, ap, aq int32
	var ar, as, p, at, au, d, l, bw, n, r, bx, z, N, g, A, B int32
	var by, av, aw, C, bz, O, P, ax, Q, R, ay, bA, az, aA, D, E int32
	var s, S, F, aB, aC, e, aD, T, aE, G, aF, aG, U, aH, aI, aJ int32
	var t, V, bB, aK, aL, H, u, q, bC, aM, bD, bE, bF, W, bG, aN int32
	var aO, X, I, bH, aP, bI, Y, bJ, bK, bL, Z, aQ, aR, aS, bM, aT int32
	var aU, j, k, bN, aV, aW, aX, bO, bP, bQ, bR, bS, bT, h, bU, bV int32
	var bW int32
	var aY, aZ, a0, a1, bX, bY, bZ, b0, aa, b1, b2, b3, b4, ab, a2, a3 int64
	var a4, a5, b5, a6, b6, a7, ac, a8, b7 int64
	_, _, _ = bx, by, bz
	o = 0
	a9 = m.G1
	if a9 == 2 {
		goto f
	}
	i = l0
	v = l1
	w = l2
	ad = l3
	ae = o
	af = o
	ag = o
	ah = o
	ai = o
g:
	bn = m.G1
	if bn == 2 {
		goto h
	}
	J = o
i:
	bu = m.G1
	if bu == 0 {
		goto j
	}
	K = w
	am = ae
	c = ag
	L = ah
	y = ai
k:
	bv = m.G1
	if bv == 0 {
		goto l
	}
	ap = K
	aq = L
	ar = y
m:
	as = ap
	p = ad
	at = am
	au = af
	d = aq
	l = ar
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto o
	}
	H = as
	u = at
	q = au
p:
	bC = m.G1
	aM = 0
	if base.B2i32(bC == aM)|base.B2i32(J == aM) != 0 {
		goto q
	}
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
	W = H
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	X = W
	I = u
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(J == 1) != 0 {
		goto w
	}
x:
	Y = I
b:
	bJ = m.G1
	if bJ == 0 {
		goto y
	}
	aT = d
	aU = l
z:
	j = aT
	k = aU
a:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 36
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = be
	v = bm
	w = bf
	ad = bg
	ae = bh
	af = bi
	ag = bj
	ah = bk
	ai = bl
	goto g
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aX
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 36
	m.StepsLeft = b
	return 0
h:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	J = bt
	goto i
j:
	aj = m.G0
	x = aj - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ak
	al = 0
	K = base.B2i32(w <= al)
	am = aj
	c = x
	L = ak
	y = al
	goto k
l:
	if K != 0 {
		j = L
		k = y
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if ao != 0 {
		j = an
		k = y
		goto a
	}
	ap = ao
	aq = an
	ar = 0
	goto m
o:
	n = 0
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bx = base.B2i32(r <= n)
	if r <= n {
		Q = n
		R = n
		goto d
	}
	z = d + 36
	N = n
	g = n
	A = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(z-4)))
	if B != 0 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(z)))
	bz = base.B2i32(g < C)
	if g < C {
		goto D
	}
	O = g
E:
	if g < C {
		goto F
	}
	P = N
G:
	ax = A + 1
	if r != ax {
		z = z + 12
		N = P
		g = O
		A = ax
		goto B
	}
	Q = P
	R = O
d:
	if R < p {
		goto H
	}
	aL = Q
I:
	H = c + 8
	u = c + 12
	q = aL
	goto p
C:
	by = base.B2i32(g < B)
	if g < B {
		goto J
	}
	av = g
K:
	if g < B {
		goto L
	}
	aw = N
M:
	Q = aw
	R = av
	goto d
J:
	av = p
	goto K
L:
	aw = A
	goto M
D:
	O = C
	goto E
F:
	P = A
	goto G
H:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = *(*int32)(unsafe.Add(a, uint32(ay)+40))
	if bA == 0 {
		j = d
		k = l
		goto a
	}
	if r <= n {
		j = d
		k = l
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+156))
	if az <= 0 {
		j = d
		k = l
		goto a
	}
	aA = 0
	D = -1
	E = aA
	s = aA
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = d + 32 + E*12
	F = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if F <= 0 {
		t = D
		V = s
		goto e
	}
	aB = F & 3
	aC = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(F) < 4 {
		goto O
	}
	aZ = 0
	e = aC
	aD = 0
	a0 = aZ
	a1 = aZ
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int64)(unsafe.Add(a, uint32(e+208)))
	bY = *(*int64)(unsafe.Add(a, uint32(e+152)))
	bZ = *(*int64)(unsafe.Add(a, uint32(e+96)))
	b0 = *(*int64)(unsafe.Add(a, uint32(e+40)))
	aa = bX + (bY + (bZ + (b0 + a1)))
	b1 = *(*int64)(unsafe.Add(a, uint32(e+216)))
	b2 = *(*int64)(unsafe.Add(a, uint32(e+160)))
	b3 = *(*int64)(unsafe.Add(a, uint32(e+104)))
	b4 = *(*int64)(unsafe.Add(a, uint32(e+48)))
	ab = b1 + (b2 + (b3 + (b4 + a0)))
	T = aD + 4
	if T != F&2147483644 {
		e = e + 224
		aD = T
		a0 = ab
		a1 = aa
		goto P
	}
	if aB == 0 {
		ac = ab
		a8 = aa
		goto Q
	}
	aE = T
	a2 = ab
	a3 = aa
R:
	G = aC + aE*56 + 40
	aF = aB
	a4 = a2
	a5 = a3
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(G)))
	a6 = b5 + a5
	b6 = *(*int64)(unsafe.Add(a, uint32(G+8)))
	a7 = b6 + a4
	aG = aF - 1
	if aG != 0 {
		G = G + 56
		aF = aG
		a4 = a7
		a5 = a6
		goto S
	}
	ac = a7
	a8 = a6
Q:
	if ac <= 0 {
		t = D
		V = s
		goto e
	}
	b7 = base.I64_div_s(a8*100, ac)
	U = base.I32_wrap_i64(b7)
	aH = base.B2i32(az <= U) & base.B2i32(s < U)
	if aH != 0 {
		goto T
	}
	aI = D
U:
	if aH != 0 {
		goto V
	}
	aJ = s
W:
	t = aI
	V = aJ
e:
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if bB == 0 {
		goto X
	}
Y:
	if t < 0 {
		j = d
		k = l
		goto a
	}
	aL = t
	goto I
O:
	aY = 0
	aE = 0
	a2 = aY
	a3 = aY
	goto R
T:
	aI = E
	goto U
V:
	aJ = U
	goto W
X:
	aK = E + 1
	if r != aK {
		D = t
		E = aK
		s = V
		goto N
	}
	goto Y
q:
	m.StepsLeft = b - 1
	Fn2835(m, i, H, q, u)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		aV = H
		aW = u
		aX = 0
		goto c
	}
	goto r
s:
	bF = *(*int32)(unsafe.Add(a, uint32(i)+44))
	W = bF
	goto t
u:
	if W != 0 {
		Y = u
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+q*12)+32))
	if aO != 0 {
		Y = aO
		goto b
	}
	X = aN
	I = q + 1
	goto v
w:
	m.StepsLeft = b - 1
	Fn2942(m, i, I, X)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bI = m.G1
	if bI == aP {
		aV = X
		aW = I
		aX = aP
		goto c
	}
	goto x
y:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bK <= 0 {
		goto Z
	}
	Z = 1
	if p == Z {
		goto aa
	}
	aQ = p
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+44))
	bM = base.B2i32(aS == 0)
	if aS == 0 {
		as = bM
		p = aQ
		at = Y
		au = q
		d = aR
		l = Z
		goto n
	}
	aT = aR
	aU = Z
	goto z
Z:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = bL
	k = 1
	goto a
aa:
	aQ = 2
	goto ab
A:
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	m.G0 = c + 16
	m.StepsLeft = b
	return k
}
func Fn2876(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aD, aE, aF, aG, aH, q, aI, aJ, aK, aL, c, N, W, O, aM int32
	var aN, aO, aP, aQ, aR, aS, d, aT, u, aU, X, Y, r, aV, aW, v int32
	var aX, Z, aY, aZ, aa, ab, ac, ad, ae, af, a0, ag, l, n, w, a1 int32
	var a2, x, a3, a4, y, a5, a6, ah, a7, P, a8, a9, ba, bb, bc, ai int32
	var aj, ak, bd, be, z, bf, bg, k, bh, al, am, A, o, bi, bj, B int32
	var bk, bl, C, bm, bn, bo, Q, bp, bq, br, bs, bt, an, ao, ap, bu int32
	var bv, D, bw, bx, aq, by, ar, E, p, bz, bA, F, bB, bC, G, bD int32
	var bE, bF, R, bG, bH, bI, bJ, bK, as, at, au, bL, bM, H, bN, bO int32
	var S, bP, bQ, I, bR, bS, J, bT, bU, bV, T, bW, bX, bY, bZ, b0 int32
	var av, aw, ax, b1, b2, U, b3, b4, e, f, g, h, b5, b6, b7, b8 int32
	var b9, ca, s, cb, cc, cd int32
	var ce, ay, az, V, aA, K, L, aB, aC, i, j int64
	_, _, _, _, _, _, _, _ = a9, bb, bq, bs, bH, bJ, bX, bZ
	t = 0
	aD = m.G1
	if aD == 2 {
		goto c
	}
	c = l0
	N = t
	W = t
	O = t
	ay = 0
d:
	aM = m.G1
	if aM == 2 {
		goto e
	}
	d = t
f:
	aT = m.G1
	if aT == 0 {
		goto g
	}
	u = W
	V = ay
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	X = u
	aA = V
j:
	Y = N
	r = X
	K = aA
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto l
	}
	v = Y
m:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(d == Z) != 0 {
		goto n
	}
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	ac = v
	ad = r
	aC = K
q:
	ae = ac
	af = ad
	i = aC
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
	l = ae
	n = af
	w = O
t:
	a1 = m.G1
	if a1 == 0 {
		goto u
	}
	x = w
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	y = x
x:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	P = y
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	aj = P
B:
	ak = aj
C:
	bd = m.G1
	if bd == 0 {
		goto D
	}
	z = ak
E:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
G:
	k = z
H:
	bh = m.G1
	if bh == 0 {
		goto I
	}
	A = l
	o = n
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	B = A
L:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	C = B
N:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
	Q = C
P:
	bp = m.G1
	if bp == 0 {
		goto Q
	}
	ao = Q
R:
	ap = ao
S:
	bu = m.G1
	if bu == 0 {
		goto T
	}
	D = ap
U:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
W:
	aq = D
X:
	by = m.G1
	if by == 0 {
		goto Y
	}
	E = aq
	p = o
Z:
	bz = m.G1
	if bz == 0 {
		goto aa
	}
	F = E
ab:
	bB = m.G1
	if bB == 0 {
		goto ac
	}
	G = F
ad:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 5) != 0 {
		goto ae
	}
	R = G
af:
	bG = m.G1
	if bG == 0 {
		goto ag
	}
	at = R
ah:
	au = at
ai:
	bL = m.G1
	if bL == 0 {
		goto aj
	}
	H = au
ak:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(d == 6) != 0 {
		goto al
	}
am:
	S = H
an:
	bP = m.G1
	if bP == 0 {
		goto ao
	}
	I = p
ap:
	bR = m.G1
	if bR == 0 {
		goto aq
	}
	J = I
ar:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(d == 7) != 0 {
		goto as
	}
	T = J
at:
	bW = m.G1
	if bW == 0 {
		goto au
	}
	aw = T
av:
	ax = aw
aw:
	b1 = m.G1
	if b1 == 0 {
		goto ax
	}
	U = ax
ay:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(d == 8) != 0 {
		goto az
	}
b:
	m.StepsLeft = b
	return
c:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ce = *(*int64)(unsafe.Add(a, uint32(q)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aI
	N = aL
	W = aJ
	O = aK
	ay = ce
	goto d
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = h
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = j
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 24
	m.StepsLeft = b
	return
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	d = aS
	goto f
g:
	if c == 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	u = base.B2i32(az <= 0)
	V = az
	goto h
i:
	if u != 0 {
		ae = N
		af = u
		i = V
		goto r
	}
	X = c + 56
	aA = 0
	goto j
l:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	v = aW
	goto m
n:
	m.StepsLeft = b - 1
	Fn2877(m, v)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		e = v
		f = r
		g = O
		j = K
		h = 0
		goto a
	}
	goto o
p:
	aa = r + 4
	L = K + 1
	aB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ab = base.B2i32(L < aB)
	if L < aB {
		Y = ab
		r = aa
		K = L
		goto k
	}
	ac = ab
	ad = aa
	aC = L
	goto q
s:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = ag
	n = c + 20
	w = base.B2i32(ag == 0)
	goto t
u:
	if w != 0 {
		k = w
		goto H
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[20]))
	x = base.B2i32(a2 == 0)
	goto v
w:
	if x != 0 {
		ak = x
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[21]))
	y = a4
	goto x
y:
	m.StepsLeft = b - 1
	a6 = m.T0[y].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	ah = 1
	a7 = m.G1
	if a7 == ah {
		e = l
		f = n
		g = y
		j = i
		h = ah
		goto a
	}
	P = a6
	goto z
A:
	a9 = 18699368
	ba = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = ba - P
	bb = 18699404
	bc = *(*int32)(unsafe.Add(a, _consts[22]))
	ai = bc - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = ai
	aj = ai
	goto B
D:
	be = *(*int32)(unsafe.Add(a, _consts[23]))
	z = be
	goto E
F:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		e = l
		f = n
		g = z
		j = i
		h = 2
		goto a
	}
	goto G
I:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+48))
	A = base.B2i32(am == al)
	o = am
	goto J
K:
	if A != 0 {
		aq = A
		goto X
	}
	bj = *(*int32)(unsafe.Add(a, _consts[20]))
	B = base.B2i32(bj == 0)
	goto L
M:
	if B != 0 {
		ap = B
		goto S
	}
	bl = *(*int32)(unsafe.Add(a, _consts[21]))
	C = bl
	goto N
O:
	m.StepsLeft = b - 1
	bn = m.T0[C].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		e = C
		f = o
		g = k
		j = i
		h = 3
		goto a
	}
	Q = bn
	goto P
Q:
	bq = 18699368
	br = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = br - Q
	bs = 18699404
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	an = bt - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = an
	ao = an
	goto R
T:
	bv = *(*int32)(unsafe.Add(a, _consts[23]))
	D = bv
	goto U
V:
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		e = D
		f = o
		g = k
		j = i
		h = 4
		goto a
	}
	goto W
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = base.B2i32(ar == 0)
	p = ar
	goto Z
aa:
	if E != 0 {
		S = E
		goto an
	}
	bA = *(*int32)(unsafe.Add(a, _consts[20]))
	F = base.B2i32(bA == 0)
	goto ab
ac:
	if F != 0 {
		au = F
		goto ai
	}
	bC = *(*int32)(unsafe.Add(a, _consts[21]))
	G = bC
	goto ad
ae:
	m.StepsLeft = b - 1
	bE = m.T0[G].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		e = G
		f = p
		g = k
		j = i
		h = 5
		goto a
	}
	R = bE
	goto af
ag:
	bH = 18699368
	bI = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bI - R
	bJ = 18699404
	bK = *(*int32)(unsafe.Add(a, _consts[22]))
	as = bK - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = as
	at = as
	goto ah
aj:
	bM = *(*int32)(unsafe.Add(a, _consts[23]))
	H = bM
	goto ak
al:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		e = H
		f = p
		g = k
		j = i
		h = 6
		goto a
	}
	goto am
ao:
	bQ = *(*int32)(unsafe.Add(a, _consts[20]))
	I = base.B2i32(bQ == 0)
	goto ap
aq:
	if I != 0 {
		ax = I
		goto aw
	}
	bS = *(*int32)(unsafe.Add(a, _consts[21]))
	J = bS
	goto ar
as:
	m.StepsLeft = b - 1
	bU = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		e = S
		f = J
		g = k
		j = i
		h = 7
		goto a
	}
	T = bU
	goto at
au:
	bX = 18699368
	bY = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bY - T
	bZ = 18699404
	b0 = *(*int32)(unsafe.Add(a, _consts[22]))
	av = b0 - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = av
	aw = av
	goto av
ax:
	b2 = *(*int32)(unsafe.Add(a, _consts[23]))
	U = b2
	goto ay
az:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		e = S
		f = U
		g = k
		j = i
		h = 8
		goto a
	}
	goto b
	goto b
}
func Fn2929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cC, cD, cE, cF, cG, c, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, k, e, h, av, aw int32
	var a9, p, q, r, s, t, u, v, w, x, y, z, A, ba, B, c1 int32
	var c2, c3, c4, c5, c6, c7, R, c8, c9, bb, da, S, ax, db, T, dc int32
	var bc, dd, de, U, df, ay, bd, g, i, be, bf, bg, bh, bi, G, bj int32
	var V, az, l, W, n, C, D, E, aA, aB, dg, bk, dh, X, aC, di int32
	var aD, dj, aE, j, dk, bl, dl, bm, bn, aF, aG, aH, Y, H, o, aI int32
	var F, I, dm, dn, do, J, K, dp, bo, dq, dr, ds, aJ, bp, bq, Z int32
	var dt, br, bs, bt, aK, aa, ab, ac, du, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, dv, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var dw, aL, ad, ae, aM, af, ag, ah, ai, aj, ak, al, am, an, ao, dx int32
	var dy, ap, aq, dz, b6, dA, dB, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, dC, dD, cl, aN, cm, cn, dE, dF, dG, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, dH, dI, dJ int32
	var dK, dL, dM, d, dN, dO, dP int32
	var co, dQ, dR, a3, a4, cp, cq, L, N, O, P, cr, cs, a5, a6, ar int64
	var as, ct, cu, dS, cv, cw, cx, cy, cz, at, Q, au, dT, cA, cB, a7 int64
	var a8 int64
	f = 0
	co = 0
	cC = m.G1
	if cC == 2 {
		goto e
	}
	k = l0
	e = l1
	h = l2
	av = l3
	aw = l4
	a9 = f
	p = f
	q = f
	r = f
	s = f
	t = f
	u = f
	v = f
	w = f
	x = f
	y = f
	z = f
	A = f
	ba = f
	B = f
	a3 = co
	a4 = co
f:
	c1 = m.G1
	if c1 == 2 {
		goto g
	}
	R = f
h:
	c8 = m.G1
	if c8 == 0 {
		goto i
	}
	S = a9
	ax = ba
j:
	db = m.G1
	if db == 0 {
		goto k
	}
	T = S
	L = a3
	N = a4
l:
	dc = m.G1
	if dc == 0 {
		goto m
	}
	U = T
n:
	df = m.G1
	if df == 0 {
		goto o
	}
	g = q
	i = s
	be = t
	bf = v
	bg = w
	bh = x
	bi = y
	G = A
p:
	bj = U
	V = p
	az = r
	l = be
	W = u
	n = bf
	C = bg
	D = bh
	E = bi
	aA = z
	aB = B
	O = L
	P = N
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = m.G1
	if dg == 0 {
		goto r
	}
	Y = bj
	H = V
	o = az
	aI = W
	F = aA
	I = aB
	ar = O
	as = P
s:
	dm = m.G1
	if dm == 0 {
		goto t
	}
	J = Y
	K = aI
u:
	dp = m.G1
	bo = 0
	if base.B2i32(dp == bo)|base.B2i32(R == bo) != 0 {
		goto v
	}
w:
	dr = m.G1
	if dr == 0 {
		goto x
	}
	br = J
	bs = H
	bt = o
y:
	aK = br
	aa = bs
	ab = bt
	ac = K
b:
	du = m.G1
	if du == 0 {
		goto z
	}
	bB = aK
	bC = l
	bD = n
	bE = C
	bF = D
	bG = E
A:
	bH = bB
	bI = aa
	bJ = ab
	bK = bC
	bL = ac
	bM = bD
	bN = bE
	bO = bF
	bP = bG
	bQ = F
	bR = I
	ct = ar
	cu = as
B:
	dv = m.G1
	if dv == 0 {
		goto C
	}
	cv = cu
D:
	bS = bH
	bT = bI
	bU = g
	bV = bJ
	bW = i
	bX = bK
	bY = bL
	bZ = bM
	b0 = bN
	b1 = bO
	b2 = bP
	b3 = bQ
	b4 = G
	b5 = bR
	cw = ct
	cx = cv
E:
	dw = m.G1
	if dw == 0 {
		goto F
	}
	cz = cw
G:
	aL = bS
	ad = bT
	ae = bU
	aM = bV
	af = bW
	ag = bX
	ah = bY
	ai = bZ
	aj = b0
	ak = b1
	al = b2
	am = b3
	an = b4
	ao = b5
	at = cz
	Q = cx
c:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	ap = aL
	aq = aM
	au = at
I:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(R == 1) != 0 {
		goto J
	}
K:
	dB = m.G1
	if dB == 0 {
		goto L
	}
M:
	b7 = ap
	b8 = ad
	b9 = ae
	ca = aq
	cb = af
	cc = ag
	cd = ah
	ce = ai
	cf = aj
	cg = ak
	ch = al
	ci = am
	cj = an
	ck = ao
	cA = au
	cB = Q
N:
	dC = m.G1
	dD = m.G1
	if dD != 0 {
		goto O
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aN = cl
	cm = base.B2i32(cl == 0)
P:
	if cm != 0 {
		goto Q
	}
	cn = 1
R:
	if cn != 0 {
		goto S
	}
T:
	dG = m.G1
	if dG == 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
e:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 96
	cG = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dQ = *(*int64)(unsafe.Add(a, uint32(c)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dR = *(*int64)(unsafe.Add(a, uint32(c)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = cH
	e = c0
	h = cI
	av = cJ
	aw = cK
	a9 = cL
	p = cM
	q = cN
	r = cO
	s = cP
	t = cQ
	u = cR
	v = cS
	w = cT
	x = cU
	y = cV
	z = cW
	A = cX
	ba = cY
	B = cZ
	a3 = dQ
	a4 = dR
	goto f
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = a2
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aU
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = a1
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 96
	m.StepsLeft = b
	return
g:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	R = c7
	goto h
i:
	c9 = m.G0
	bb = c9 - 16
	m.G0 = bb
	da = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = base.B2i32(da <= 0)
	ax = bb
	goto j
k:
	if S != 0 {
		b7 = S
		b8 = p
		b9 = q
		ca = r
		cb = s
		cc = t
		cd = u
		ce = v
		cf = w
		cg = x
		ch = y
		ci = z
		cj = A
		ck = B
		cA = a3
		cB = a4
		goto N
	}
	cp = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(h)))
	T = base.B2i32(cp < cq)
	L = cp
	N = cq
	goto l
m:
	if T != 0 {
		aL = T
		ad = p
		ae = q
		aM = r
		af = s
		ag = t
		ah = u
		ai = v
		aj = w
		ak = x
		al = y
		am = z
		an = A
		ao = B
		at = L
		Q = N
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dd = base.B2i32(bc <= 0)
	if bc <= 0 {
		aL = dd
		ad = p
		ae = q
		aM = r
		af = s
		ag = t
		ah = u
		ai = v
		aj = w
		ak = x
		al = y
		am = z
		an = A
		ao = B
		at = L
		Q = N
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(k)+44))
	U = de
	goto n
o:
	if U != 0 {
		bS = U
		bT = p
		bU = q
		bV = r
		bW = s
		bX = t
		bY = u
		bZ = v
		b0 = w
		b1 = x
		b2 = y
		b3 = z
		b4 = A
		b5 = B
		cw = L
		cx = N
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = 0
	g = ay
	i = e + 28
	be = ay
	bf = 1
	bg = 4
	bh = bd
	bi = bd
	G = ay * 12
	goto p
r:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dh = base.B2i32(bk == 0)
	if bk == 0 {
		bH = dh
		bI = V
		bJ = az
		bK = l
		bL = W
		bM = n
		bN = C
		bO = D
		bP = E
		bQ = aA
		bR = aB
		ct = O
		cu = P
		goto B
	}
	X = g * E
	aC = g + X
	di = base.B2i32(g <= 0)
	if g <= 0 {
		aF = X
		aG = V
		aH = W
		a5 = O
		a6 = P
		goto d
	}
	if n < l {
		goto W
	}
	aD = n
X:
	dj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aE = X
	j = D + dj
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if dk == 0 {
		goto Z
	}
	bm = j + 12
	bn = aE + 1
	if bn < aC {
		aE = bn
		j = bm
		goto Y
	}
	aF = aD
	aG = bm
	aH = aD
	a5 = O
	a6 = P
d:
	Y = base.B2i32(aF != aC)
	H = aG
	o = X
	aI = aH
	F = aC
	I = di
	ar = a5
	as = a6
	goto s
W:
	aD = l
	goto X
Z:
	bl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dl
	cr = *(*int64)(unsafe.Add(a, uint32(i)))
	cs = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cs
	*(*int64)(unsafe.Add(a, uint32(j))) = cr
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	aF = aE
	aG = j
	aH = bl
	a5 = cr
	a6 = cs
	goto d
t:
	if Y != 0 {
		aK = Y
		aa = H
		ab = o
		ac = aI
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	do = *(*int32)(unsafe.Add(a, uint32(e)+20))
	J = do + o*12
	K = dn
	goto u
v:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32, int32, int32))(m, k, i, g, J)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		aO = J
		aP = H
		aQ = g
		aR = o
		aS = i
		aT = l
		aU = K
		aV = n
		aW = C
		aX = D
		aY = E
		aZ = F
		a0 = G
		a1 = I
		a7 = ar
		a8 = as
		a2 = 0
		goto a
	}
	goto w
x:
	if I != 0 {
		aK = J
		aa = H
		ab = o
		ac = K
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = C + ds
	bp = o
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	bq = aJ + 12
	Z = bp + 1
	dt = base.B2i32(Z < F)
	if Z < F {
		aJ = bq
		bp = Z
		goto aa
	}
	br = dt
	bs = bq
	bt = Z
	goto y
z:
	bu = C + G
	bv = D + G
	bw = g + n
	bx = g + l
	by = E + 1
	bz = *(*int32)(unsafe.Add(a, uint32(k)+44))
	bA = base.B2i32(bz == 0)
	if bz == 0 {
		bj = bA
		V = aa
		az = ab
		l = bx
		W = ac
		n = bw
		C = bu
		D = bv
		E = by
		aA = F
		aB = I
		O = ar
		P = as
		goto q
	}
	bB = bA
	bC = bx
	bD = bw
	bE = bu
	bF = bv
	bG = by
	goto A
C:
	dS = *(*int64)(unsafe.Add(a, uint32(h)))
	cv = dS
	goto D
F:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cy
	cz = cy
	goto G
H:
	dy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = e + 28
	aq = dy
	au = Q - at
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int64, int32, int32))(m, k, au, h, ap)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	dA = m.G1
	if dA == b6 {
		aO = ap
		aP = ad
		aQ = ae
		aR = aq
		aS = af
		aT = ag
		aU = ah
		aV = ai
		aW = aj
		aX = ak
		aY = al
		aZ = am
		a0 = an
		a1 = ao
		a7 = au
		a8 = Q
		a2 = b6
		goto a
	}
	goto K
L:
	dT = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dT
	goto M
O:
	aN = b8
	cm = e
	goto P
Q:
	cn = dC
	goto R
S:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(R == 2) != 0 {
		goto ab
	}
ac:
	goto T
ab:
	m.StepsLeft = b - 1
	Fn2957(m, k, aN, h, av, aw)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		aO = b7
		aP = aN
		aQ = b9
		aR = ca
		aS = cb
		aT = cc
		aU = cd
		aV = ce
		aW = cf
		aX = cg
		aY = ch
		aZ = ci
		a0 = cj
		a1 = ck
		a7 = cA
		a8 = cB
		a2 = 2
		goto a
	}
	goto ac
U:
	m.G0 = ax + 16
	goto V
}
func Fn2951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aO, aP, aQ, aR, aS, r, aT, aU, aV, aW, aX, aY, aZ, f, s int32
	var i, C, ag, ah, ai, a0, a1, a2, a3, a4, a5, a6, g, a7, a8, aj int32
	var a9, V, A, ba, bb, c, D, bc, ak, W, bd, al, be, bf, h, bg int32
	var bh, E, bi, bj, bk, F, bl, am, bm, an, bn, G, bo, X, ao, bp int32
	var bq, ap, aq, br, bs, H, bt, bu, I, bv, bw, bx, Y, by, bz, bA int32
	var bB, bC, ar, as, at, bD, bE, J, bF, bG, bH, au, av, v, aw, bI int32
	var bJ, t, bK, ax, bL, bM, ay, bN, bO, K, bP, bQ, bR, az, bS, bT int32
	var L, bU, bV, bW, aA, bX, N, bY, w, O, d, bZ, aB, b0, b1, b2 int32
	var B, b3, b4, b5, P, b6, Z, b7, b8, b9, ca, aa, cb, cc, cd, ce int32
	var cf, aC, cg, ch, e, Q, ci, cj, ck, cl, cm, cn, co, aD, cp, cq int32
	var R, aE, cr, cs, aF, S, ct, aG, cu, ab, ac, ad, cv, aH, cw, cx int32
	var aI, cy, cz, cA, cB, cC, cD, cE, cF, aJ, cG, cH, cI, ae, cJ, aK int32
	var T, cK, cL, j, k, l, n, o, p, cM, cN, cO, cP, cQ, cR, u int32
	var cS, cT, cU int32
	var cV, af, aL, y, aM, U, x, cW, aN, q int64
	_, _ = bz, bB
	z = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	f = l0
	s = l1
	i = l2
	C = z
	ag = z
	ah = z
	ai = z
	af = 0
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	g = z
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	V = ag
	A = ai
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	c = V
	D = ah
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	W = D
	y = af
o:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(g == al) != 0 {
		goto p
	}
	h = W
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	E = C
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	F = E
u:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	G = F
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	ao = G
y:
	bp = m.G1
	if bp == 0 {
		goto z
	}
	ap = ao
A:
	aq = ap
B:
	br = m.G1
	if br == 0 {
		goto C
	}
	H = aq
D:
	bt = m.G1
	if bt == 0 {
		goto E
	}
	I = H
F:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	Y = I
H:
	by = m.G1
	if by == 0 {
		goto I
	}
	as = Y
J:
	at = as
K:
	bD = m.G1
	if bD == 0 {
		goto L
	}
	J = at
M:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	bH = m.G1
	if bH == 0 {
		goto P
	}
	av = h
Q:
	v = J
	aw = av
	aM = y
R:
	bI = m.G1
	if bI == 0 {
		goto S
	}
	t = aw
	U = aM
T:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
	ay = s
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
	K = ay
	x = U
X:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
	az = K
Z:
	bS = m.G1
	if bS == 0 {
		goto aa
	}
	L = az
ab:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
	aA = L
ad:
	bX = m.G1
	if bX == 0 {
		goto ae
	}
	w = aA
	O = i
	d = c
af:
	bZ = m.G1
	if O != 0 {
		goto ag
	}
	aB = 1
ah:
	if aB != 0 {
		goto ai
	}
aj:
	b2 = m.G1
	if b2 != 0 {
		goto ak
	}
	B = 0
al:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 8) != 0 {
		goto am
	}
	P = t
an:
	b6 = m.G1
	if b6 == 0 {
		goto ao
	}
ap:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 9) != 0 {
		goto aq
	}
	aK = B
ar:
	T = aK
c:
	cK = m.G1
	if cK == 0 {
		goto as
	}
b:
	cL = m.G1
	if cL == 0 {
		goto at
	}
au:
	m.StepsLeft = b
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 36
	aS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cV = *(*int64)(unsafe.Add(a, uint32(r)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = aT
	s = aZ
	i = aU
	C = aV
	ag = aW
	ah = aX
	ai = aY
	af = cV
	goto g
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = p
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = A
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 36
	m.StepsLeft = b
	return
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	g = a6
	goto i
j:
	a8 = m.G0
	aj = a8 - 16
	m.G0 = aj
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	V = a9
	A = aj
	goto k
l:
	if V != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+96))
	c = f + 96
	D = bb
	goto m
n:
	if D != 0 {
		v = C
		aw = D
		aM = af
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = aL
	W = ak
	y = aL
	goto o
p:
	m.StepsLeft = b - 1
	be = Fn1689(m, 16971711, A)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = s
		k = i
		l = C
		n = c
		o = W
		q = y
		p = 0
		goto a
	}
	h = be
	goto q
r:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+44))
	E = bh
	goto s
t:
	if E != 0 {
		ao = E
		goto y
	}
	if h != 0 {
		bj = *(*int32)(unsafe.Add(a, uint32(f)))
		bk = *(*int32)(unsafe.Add(a, uint32(bj)))
		F = bk
		goto u
	}
	T = 7
	goto c
v:
	am = 0
	m.StepsLeft = b - 1
	bm = Fn1713(m, F, h, -1, 165, am, c, am)
	a = m.M
	b = m.StepsLeft
	an = 1
	bn = m.G1
	if bn == an {
		j = s
		k = i
		l = F
		n = c
		o = h
		q = y
		p = an
		goto a
	}
	G = bm
	goto w
x:
	if G == 1 {
		goto av
	}
	X = G
aw:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = X
	aq = X
	goto B
av:
	X = 11
	goto aw
z:
	bq = base.B2i32(h == 0)
	if h == 0 {
		goto b
	}
	ap = bq
	goto A
C:
	bs = *(*int32)(unsafe.Add(a, _consts[20]))
	H = base.B2i32(bs == 0)
	goto D
E:
	if H != 0 {
		at = H
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, _consts[21]))
	I = bu
	goto F
G:
	m.StepsLeft = b - 1
	bw = m.T0[I].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		j = s
		k = i
		l = I
		n = c
		o = h
		q = y
		p = 2
		goto a
	}
	Y = bw
	goto H
I:
	bz = 18699368
	bA = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bA - Y
	bB = 18699404
	bC = *(*int32)(unsafe.Add(a, _consts[22]))
	ar = bC - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = ar
	as = ar
	goto J
L:
	bE = *(*int32)(unsafe.Add(a, _consts[23]))
	J = bE
	goto M
N:
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		j = s
		k = i
		l = J
		n = c
		o = h
		q = y
		p = 3
		goto a
	}
	goto O
P:
	au = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if au != 0 {
		goto b
	}
	av = au
	goto Q
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	t = bJ
	U = base.I64_extend_i32_s(s)
	goto T
U:
	ax = 1
	m.StepsLeft = b - 1
	bL = Fn1827(m, t, ax, U)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == ax {
		j = s
		k = i
		l = v
		n = c
		o = t
		q = U
		p = 4
		goto a
	}
	ay = bL
	goto V
W:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	K = bO
	x = base.I64_extend_i32_s(i)
	goto X
Y:
	m.StepsLeft = b - 1
	bQ = Fn1827(m, K, 2, x)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = K
		k = i
		l = v
		n = c
		o = t
		q = x
		p = 5
		goto a
	}
	az = bQ
	goto Z
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	L = bT
	goto ab
ac:
	m.StepsLeft = b - 1
	bV = Fn1714(m, L)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		j = L
		k = i
		l = v
		n = c
		o = t
		q = x
		p = 6
		goto a
	}
	aA = bV
	goto ad
ae:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N != 0 {
		cW = *(*int64)(unsafe.Add(a, uint32(N)+136))
		bY = *(*int32)(unsafe.Add(a, uint32(N)))
		w = bY
		O = base.B2i32(cW <= 0)
		d = N
		goto af
	}
	T = 0
	goto c
ag:
	aB = bZ
	goto ah
ai:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 7) != 0 {
		goto ax
	}
ay:
	goto aj
ax:
	m.StepsLeft = b - 1
	Fn1722(m, w, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		j = w
		k = O
		l = v
		n = d
		o = t
		q = x
		p = 7
		goto a
	}
	goto ay
ak:
	B = O
	goto al
am:
	m.StepsLeft = b - 1
	b4 = Fn1723(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		j = w
		k = B
		l = v
		n = d
		o = t
		q = x
		p = 8
		goto a
	}
	P = b4
	goto an
ao:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Z
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+151)) = uint8(b7)
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aN
	b8 = 65282
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(b8)
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Z
	if P == Z {
		goto az
	}
aA:
	goto ap
az:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+83)))
	if b9 == 0 {
		T = B
		goto c
	}
	goto aA
aq:
	aa = 0
	cb = m.G1
	if cb == 2 {
		goto aB
	}
	e = w
	Q = P
aC:
	ci = m.G1
	if ci == 2 {
		goto aD
	}
	aD = aa
aE:
	cp = m.G1
	if cp == 0 {
		goto aF
	}
	R = aa
	aE = aa
aG:
	cr = m.G1
	if cr == 0 {
		goto aH
	}
	ad = Q
aI:
	cv = m.G1
	aH = 0
	if base.B2i32(cv == aH)|base.B2i32(aD == aH) != 0 {
		goto aJ
	}
aK:
	cx = m.G1
	if cx == 0 {
		goto aL
	}
	aI = ad
aM:
	cy = m.G1
	if cy == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cJ = m.G1
	if cJ == 1 {
		j = w
		k = B
		l = v
		n = d
		o = P
		q = x
		p = 9
		goto a
	}
	aK = ae
	goto ar
aB:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aC)))
	ch = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	e = cg
	Q = ch
	goto aC
aO:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ad
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	ae = 0
	goto d
aD:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aD = co
	goto aE
aF:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	R = cq
	aE = base.B2i32(Q == 3082)
	goto aG
aH:
	if aE|R&255 == 0 {
		aI = Q
		goto aM
	}
	cs = base.B2i32(R&255 == 0)
	if R&255 == 0 {
		ac = cs
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if aF != 0 {
		ac = aF
		goto e
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = S
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(S)
	ct = *(*int32)(unsafe.Add(a, uint32(e)+328))
	aG = ct - 1
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = aG
	if aG == S {
		goto aP
	}
	ab = S
aQ:
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(ab)
	ac = ab
e:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 7
	ad = ac
	goto aI
aP:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	ab = cu
	goto aQ
aJ:
	m.StepsLeft = b - 1
	Fn1732(m, e, 7)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aO
	}
	goto aK
aL:
	ae = 7
	goto d
aN:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+72))
	ae = aI & cz
	goto d
as:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = T
	goto b
at:
	m.G0 = A + 16
	goto au
}
func Fn2955(m *base.Module, l0 int32, l1 int64, l2 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aK, aL, aM, aN, aO, o, aP, aQ, aR, aS, aT, aU, f, ae, y int32
	var af, t, ag, aV, aW, aX, aY, aZ, a0, a1, g, a2, a3, ah, a4, R int32
	var u, a5, a6, z, c, a7, ai, S, a8, aj, a9, ba, h, bb, bc, A int32
	var bd, be, bf, B, bg, ak, bh, al, bi, v, bj, bk, T, am, bl, bm int32
	var an, ao, C, bn, bo, D, bp, bq, E, br, bs, bt, U, bu, bv, ap int32
	var bw, bx, aq, ar, as, at, V, by, bz, F, bA, bB, bC, bD, bE, au int32
	var G, w, q, bF, av, bG, bH, aw, bI, bJ, H, bK, bL, bM, ax, bN int32
	var bO, I, bP, bQ, bR, ay, bS, J, bT, K, r, d, bU, az, bV, bW int32
	var bX, x, bY, bZ, b0, L, b1, W, b2, b3, b4, b5, X, b6, b7, b8 int32
	var b9, ca, aA, cb, cc, e, N, cd, ce, cf, cg, ch, ci, cj, aB, ck int32
	var cl, O, aC, cm, cn, aD, P, co, aE, cp, Y, Z, aa, cq, aF, cr int32
	var cs, aG, ct, cu, cv, cw, cx, cy, cz, cA, aH, cB, cC, cD, ab, cE int32
	var aI, Q, cF, cG, i, j, k, l, n, cH, cI, cJ, cK, cL, cM, p int32
	var cN, cO, cP int32
	var cQ, cR, ac, ad, cS, cT, aJ int64
	_, _ = bv, bw
	s = 0
	aK = m.G1
	if aK == 2 {
		goto f
	}
	f = l0
	ac = l1
	ad = l2
	ae = s
	y = s
	af = s
	t = s
	ag = s
g:
	aV = m.G1
	if aV == 2 {
		goto h
	}
	g = s
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	R = af
	u = ag
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	z = ae
	c = R
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	S = z
o:
	a8 = m.G1
	aj = 0
	if base.B2i32(a8 == aj)|base.B2i32(g == aj) != 0 {
		goto p
	}
	h = S
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	A = y
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	B = A
u:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	v = B
w:
	bj = m.G1
	if bj == 0 {
		goto x
	}
	am = v
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	an = am
A:
	ao = an
	C = t
B:
	bn = m.G1
	if bn == 0 {
		goto C
	}
	D = ao
D:
	bp = m.G1
	if bp == 0 {
		goto E
	}
	E = D
F:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	U = E
H:
	bu = m.G1
	if bu == 0 {
		goto I
	}
	ar = U
	as = C
J:
	at = ar
	V = as
K:
	by = m.G1
	if by == 0 {
		goto L
	}
	F = at
M:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	bC = m.G1
	if bC == 0 {
		goto P
	}
	au = h
Q:
	G = au
	w = F
	q = V
R:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	aw = G
T:
	bI = m.G1
	if bI == 0 {
		goto U
	}
	H = aw
V:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
	ax = H
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
	I = ax
Z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	ay = I
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	K = ay
	r = w
	d = c
ad:
	bU = m.G1
	if K != 0 {
		goto ae
	}
	az = 1
af:
	if az != 0 {
		goto ag
	}
ah:
	bX = m.G1
	if bX != 0 {
		goto ai
	}
	x = 0
aj:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 8) != 0 {
		goto ak
	}
	L = q
al:
	b1 = m.G1
	if b1 == 0 {
		goto am
	}
an:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 9) != 0 {
		goto ao
	}
	aI = x
ap:
	Q = aI
c:
	cF = m.G1
	if cF == 0 {
		goto aq
	}
b:
	cG = m.G1
	if cG == 0 {
		goto ar
	}
as:
	m.StepsLeft = b
	return
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 40
	aO = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	cQ = *(*int64)(unsafe.Add(a, uint32(o)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+36))
	cR = *(*int64)(unsafe.Add(a, uint32(o)+4))
	f = aP
	ac = cR
	ad = cQ
	ae = aQ
	y = aR
	af = aS
	t = aT
	ag = aU
	goto g
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = n
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = u
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 40
	m.StepsLeft = b
	return
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	g = a1
	goto i
j:
	a3 = m.G0
	ah = a3 - 16
	m.G0 = ah
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	R = a4
	u = ah
	goto k
l:
	if R != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	z = a6
	c = f - -64
	goto m
n:
	if z != 0 {
		G = z
		w = y
		q = t
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	cS = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = cS
	S = ai
	goto o
p:
	m.StepsLeft = b - 1
	a9 = Fn1689(m, 16940761, u)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		i = S
		j = y
		k = c
		l = t
		n = 0
		goto a
	}
	h = a9
	goto q
r:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+44))
	A = bc
	goto s
t:
	if A != 0 {
		am = A
		goto y
	}
	if h != 0 {
		be = *(*int32)(unsafe.Add(a, uint32(f)))
		bf = *(*int32)(unsafe.Add(a, uint32(be)))
		B = bf
		goto u
	}
	Q = 7
	goto c
v:
	ak = 0
	m.StepsLeft = b - 1
	bh = Fn1713(m, B, h, -1, 165, ak, c, ak)
	a = m.M
	b = m.StepsLeft
	al = 1
	bi = m.G1
	if bi == al {
		i = h
		j = B
		k = c
		l = t
		n = al
		goto a
	}
	v = bh
	goto w
x:
	bk = base.B2i32(v == 1)
	if v == 1 {
		goto at
	}
	T = v
au:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = T
	ao = T
	C = bk
	goto B
at:
	T = 11
	goto au
z:
	bm = base.B2i32(h == 0)
	if h == 0 {
		goto b
	}
	an = bm
	goto A
C:
	bo = *(*int32)(unsafe.Add(a, _consts[20]))
	D = base.B2i32(bo == 0)
	goto D
E:
	if D != 0 {
		at = D
		V = C
		goto K
	}
	bq = *(*int32)(unsafe.Add(a, _consts[21]))
	E = bq
	goto F
G:
	m.StepsLeft = b - 1
	bs = m.T0[E].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		i = h
		j = E
		k = c
		l = C
		n = 2
		goto a
	}
	U = bs
	goto H
I:
	bv = 18699368
	ap = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = ap - U
	bw = 18699404
	bx = *(*int32)(unsafe.Add(a, _consts[22]))
	aq = bx - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aq
	ar = aq
	as = ap
	goto J
L:
	bz = *(*int32)(unsafe.Add(a, _consts[23]))
	F = bz
	goto M
N:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		i = h
		j = F
		k = c
		l = V
		n = 3
		goto a
	}
	goto O
P:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if bD != 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	au = bE
	goto Q
S:
	av = 1
	m.StepsLeft = b - 1
	bG = Fn1827(m, G, av, ac)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == av {
		i = G
		j = w
		k = c
		l = q
		n = 4
		goto a
	}
	aw = bG
	goto T
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	H = bJ
	goto V
W:
	m.StepsLeft = b - 1
	bL = Fn1827(m, H, 2, ad)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		i = H
		j = w
		k = c
		l = q
		n = 5
		goto a
	}
	ax = bL
	goto X
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = bO
	goto Z
aa:
	m.StepsLeft = b - 1
	bQ = Fn1714(m, I)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		i = I
		j = w
		k = c
		l = q
		n = 6
		goto a
	}
	ay = bQ
	goto ab
ac:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 0 {
		bT = *(*int32)(unsafe.Add(a, uint32(J)))
		cT = *(*int64)(unsafe.Add(a, uint32(J)+136))
		K = base.B2i32(cT <= 0)
		r = bT
		d = J
		goto ad
	}
	Q = 0
	goto c
ae:
	az = bU
	goto af
ag:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 7) != 0 {
		goto av
	}
aw:
	goto ah
av:
	m.StepsLeft = b - 1
	Fn1722(m, r, d)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		i = K
		j = r
		k = d
		l = q
		n = 7
		goto a
	}
	goto aw
ai:
	x = K
	goto aj
ak:
	m.StepsLeft = b - 1
	bZ = Fn1723(m, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		i = x
		j = r
		k = d
		l = q
		n = 8
		goto a
	}
	L = bZ
	goto al
am:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = W
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+151)) = uint8(b2)
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aJ
	b3 = 65282
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(b3)
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = W
	if L == W {
		goto ax
	}
ay:
	goto an
ax:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if b4 == 0 {
		Q = x
		goto c
	}
	goto ay
ao:
	X = 0
	b6 = m.G1
	if b6 == 2 {
		goto az
	}
	e = r
	N = L
aA:
	cd = m.G1
	if cd == 2 {
		goto aB
	}
	aB = X
aC:
	ck = m.G1
	if ck == 0 {
		goto aD
	}
	O = X
	aC = X
aE:
	cm = m.G1
	if cm == 0 {
		goto aF
	}
	aa = N
aG:
	cq = m.G1
	aF = 0
	if base.B2i32(cq == aF)|base.B2i32(aB == aF) != 0 {
		goto aH
	}
aI:
	cs = m.G1
	if cs == 0 {
		goto aJ
	}
	aG = aa
aK:
	ct = m.G1
	if ct == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cE = m.G1
	if cE == 1 {
		i = x
		j = r
		k = d
		l = L
		n = 9
		goto a
	}
	aI = ab
	goto ap
az:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aA)))
	cc = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	e = cb
	N = cc
	goto aA
aM:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = e
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aa
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	ab = 0
	goto d
aB:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aB = cj
	goto aC
aD:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	O = cl
	aC = base.B2i32(N == 3082)
	goto aE
aF:
	if aC|O&255 == 0 {
		aG = N
		goto aK
	}
	cn = base.B2i32(O&255 == 0)
	if O&255 == 0 {
		Z = cn
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if aD != 0 {
		Z = aD
		goto e
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = P
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(P)
	co = *(*int32)(unsafe.Add(a, uint32(e)+328))
	aE = co - 1
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = aE
	if aE == P {
		goto aN
	}
	Y = P
aO:
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(Y)
	Z = Y
e:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 7
	aa = Z
	goto aG
aN:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	Y = cp
	goto aO
aH:
	m.StepsLeft = b - 1
	Fn1732(m, e, 7)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto aM
	}
	goto aI
aJ:
	ab = 7
	goto d
aL:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+72))
	ab = aG & cu
	goto d
aq:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Q
	goto b
ar:
	m.G0 = u + 16
	goto as
}
func Fn3325(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, cZ, c0, c1, c2, c3, A, c4, c5, c6, c7, c8, c, K, bH, bI int32
	var L, c9, da, db, dc, dd, de, df, g, dg, bJ, bK, aM, Z, dh, bL int32
	var di, dj, N, dk, B, bM, dl, al, am, aa, dm, an, dn, do, s, dp int32
	var aN, bN, dq, bO, aO, bP, bQ, bR, bS, aP, aQ, dr, ds, dt, q, bT int32
	var t, du, ab, dv, dw, u, dx, dy, dz, dA, dB, dC, bU, bV, O, bW int32
	var aR, dD, aS, dE, dF, dG, ao, dH, dI, ap, dJ, dK, dL, C, P, dM int32
	var bX, dN, dO, dP, dQ, dR, aq, dS, dT, dU, dV, aT, aU, aV, bY, dW int32
	var dX, dY, dZ, d0, d1, d2, aW, d3, d4, Q, ar, as, D, d5, bZ, d6 int32
	var d7, d8, d9, aX, ea, aY, eb, ec, b0, ed, b1, b2, ee, ef, eg, eh int32
	var ei, ej, at, ek, el, em, b3, en, au, eo, b4, ep, eq, er, es, et int32
	var aZ, eu, ev, d, b5, ew, ex, ey, ez, eA, eB, eC, R, eD, a0, eE int32
	var eF, b6, b7, a1, eG, b8, eH, eI, b9, eJ, eK, S, eL, eM, ca, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, cb, eW, eX, cc, eY, ac, ad, eZ int32
	var e0, e1, e2, e3, e4, a2, e5, e6, e7, e8, e9, T, E, v, w, fa int32
	var av, fb, fc, fd, fe, ff, aw, fg, fh, fi, cd, ce, cf, fj, fk, fl int32
	var fm, fn, fo, fp, a3, fq, fr, a4, cg, fs, ax, ay, a5, ft, ch, fu int32
	var fv, x, fw, a6, fx, fy, fz, ci, fA, fB, cj, ck, cl, fC, fD, fE int32
	var fF, fG, fH, az, fI, fJ, fK, cm, fL, ae, fM, aA, fN, fO, fP, fQ int32
	var fR, aB, fS, fT, fU, cn, co, cp, fV, fW, fX, fY, fZ, f0, f1, a7 int32
	var f2, f3, a8, cq, f4, aC, aD, a9, f5, cr, f6, f7, y, f8, ba, f9 int32
	var ga, gb, cs, gc, gd, ct, cu, cv, ge, gf, gg, gh, gi, gj, aE, gk int32
	var gl, gm, cw, gn, aF, gp, cx, gq, gr, gs, gt, gu, aG, gv, gw, gx int32
	var bb, bc, cy, gy, gz, gA, gB, gC, gD, gE, bd, gF, gG, be, cz, cA int32
	var gH, aH, aI, bf, gI, cB, gJ, gK, z, gL, bg, gM, gN, gO, cC, gP int32
	var gQ, cD, cE, cF, gR, gS, gT, gU, gV, gW, aJ, gX, gY, gZ, cG, g0 int32
	var bh, g1, cH, g2, g3, g4, g5, g6, bi, g7, g8, e, cI, g9, ha, hb int32
	var hc, hd, he, hf, U, hg, bj, hh, hi, cJ, cK, bk, hj, cL, hk, hl int32
	var cM, hm, hn, V, ho, hp, cN, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var cO, hz, hA, cP, hB, af, ag, hC, hD, hE, hF, hG, hH, bl, hI, hJ int32
	var hK, hL, hM, i, j, k, l, n, hN, hO, hP, hQ, hR, hS, F, hT int32
	var hU, hV int32
	var cQ, hW, hX, aK, bm, hY, f, bn, aL, hZ, bo, G, h0, bp, cR, h float64
	var cS, h1, cT, bq, ah, h2, br, W, h3, H, h4, h5, bs, bt, h6, bu float64
	var bv, cU, h7, ai, X, bw, r, h8, bx, h9, by, ia, cV, bz, bA, bB float64
	var bC, ib, I, ic, id, bD, bE, ie, bF, bG, cW, ig, aj, Y, cX, J float64
	var o, p float64
	var cY int64
	ak = 0
	cQ = float64(0)
	cZ = m.G1
	if cZ == 2 {
		goto v
	}
	c = l0
	K = l1
	bH = ak
	bI = ak
	L = ak
	aK = cQ
	bm = cQ
w:
	c9 = m.G1
	if c9 == 2 {
		goto x
	}
	g = ak
y:
	dg = m.G1
	if dg == 0 {
		goto z
	}
	aM = bH
	Z = bI
A:
	dh = m.G1
	bL = 0
	if base.B2i32(dh == bL)|base.B2i32(g == bL) != 0 {
		goto B
	}
	f = bm
C:
	dj = m.G1
	if dj != 0 {
		goto D
	}
	N = base.B2i32(K&1 == 0)
E:
	dk = m.G1
	if dk == 0 {
		goto F
	}
	al = K
	am = N
	aa = L
	aL = aK
G:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	s = am
I:
	dp = m.G1
	if dp == 0 {
		goto J
	}
	aP = al
	aQ = aa
K:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	bo = aL
M:
	dt = m.G1
	if dt == 0 {
		J = bo
		goto b
	}
	q = aP
	bT = s
	t = aQ
	G = bo
N:
	du = m.G1
	if du != 0 {
		goto O
	}
	ab = base.B2i32(q == 0)
P:
	dv = m.G1
	if dv == 0 {
		goto Q
	}
	u = ab
R:
	dx = m.G1
	if dx == 0 {
		goto S
	}
T:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(g == 3) != 0 {
		goto U
	}
	bp = G
V:
	dA = m.G1
	if dA == 0 {
		J = bp
		goto b
	}
	cR = bp
W:
	dB = m.G1
	if dB == 0 {
		goto X
	}
	aS = q
	ah = cR
Y:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
	ao = aS
aa:
	dH = m.G1
	if dH == 0 {
		goto ab
	}
	ap = u
ac:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	br = ah
ae:
	dL = m.G1
	if dL == 0 {
		J = br
		goto b
	}
	C = ao
	P = ap
	W = br
k:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
	au = c
ag:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(g == 7) != 0 {
		goto ah
	}
	bw = W
ai:
	e9 = m.G1
	if e9 == 0 {
		J = bw
		goto b
	}
	T = au
	E = C
	v = P
	w = t
	r = bw
g:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
	ae = T
ak:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
	aF = E
am:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(g == 10) != 0 {
		goto an
	}
	bh = ae
ao:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(g == 11) != 0 {
		goto ap
	}
	cX = r
aq:
	J = cX
b:
	hM = m.G1
	if hM == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 36
	c3 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	c5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hW = *(*float64)(unsafe.Add(a, uint32(A)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	hX = *(*float64)(unsafe.Add(a, uint32(A)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = c4
	K = c8
	bH = c5
	bI = c6
	L = c7
	aK = hW
	bm = hX
	goto w
a:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = n
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(F)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = Z
	*(*float64)(unsafe.Add(a, uint32(F)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = l
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 36
	m.StepsLeft = b
	return float64(0)
x:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	g = df
	goto y
z:
	bJ = m.G0
	bK = bJ - 16
	m.G0 = bK
	aM = bJ
	Z = bK
	goto A
B:
	m.StepsLeft = b - 1
	hY = Fn3301(m, c)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		i = c
		j = K
		k = aM
		l = L
		o = aK
		p = bm
		n = 0
		goto a
	}
	f = hY
	goto C
D:
	N = aM
	goto E
F:
	if N != 0 {
		q = K
		bT = N
		t = L
		G = aK
		goto N
	}
	B = K >> 1
	bn = base.F64_convert_i32_s(B)
	if B == 0 {
		T = c
		E = B
		v = N
		w = L
		r = bn
		goto g
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		T = c
		E = B
		v = N
		w = L
		r = bn
		goto g
	}
	bM = B >> 31
	dl = *(*int32)(unsafe.Add(a, _consts[36]))
	al = B
	am = dl
	aa = bM ^ B - bM
	aL = bn
	goto G
H:
	an = 1
	m.StepsLeft = b - 1
	dn = Fn3252(m, am, an, an)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == an {
		i = c
		j = al
		k = am
		l = aa
		o = aL
		p = f
		n = an
		goto a
	}
	s = dn
	goto I
J:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if aN&16384 != 0 {
		goto as
	}
	dq = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aa
	bO = aN
	aO = 1
at:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = aO
	bP = 0
	bQ = base.B2i32(bP <= al)
	if bQ == bP {
		goto au
	}
	bS = bQ
av:
	aP = bS
	aQ = aO
	goto K
as:
	bN = aN&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	bO = bN
	aO = aa
	goto at
au:
	bR = bO & -8193
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	bS = bR
	goto av
L:
	m.StepsLeft = b - 1
	hZ = Fn3326(m, c, s)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		i = c
		j = aP
		k = s
		l = aQ
		o = aL
		p = f
		n = 2
		goto a
	}
	bo = hZ
	goto M
O:
	ab = bT
	goto P
Q:
	if ab != 0 {
		C = q
		P = ab
		W = G
		goto k
	}
	if q&2 != 0 {
		C = q
		P = ab
		W = G
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(q)))
	u = dw&31 - 4
	goto R
S:
	switch u {
	case 0:
		cR = G
		goto W
	default:
		C = q
		P = u
		W = G
		goto k
	case 6:
	}
	goto T
U:
	m.StepsLeft = b - 1
	h0 = Fn3326(m, c, q)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		i = c
		j = q
		k = u
		l = t
		o = G
		p = f
		n = 3
		goto a
	}
	bp = h0
	goto V
X:
	h = *(*float64)(unsafe.Add(a, uint32(q+12)))
	if base.F64_ne(h, h) != 0 {
		J = h
		goto b
	}
	if base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aw
	}
	bU = base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000)))
	if bU != 0 {
		T = c
		E = bU
		v = u
		w = t
		r = h
		goto g
	}
	bV = base.F64_eq(h, float64(0))
	if bV != 0 {
		T = c
		E = bV
		v = u
		w = t
		r = h
		goto g
	}
	O = Z + 12
	cY = base.I64_reinterpret_f64(h)
	bW = 2047
	aR = base.I32_wrap_i64(int64(uint64(cY)>>52)) & bW
	if aR != bW {
		goto ax
	}
	cT = h
ay:
	bq = cT
l:
	aS = O
	ah = base.F64_mul(bq, base.F64_reinterpret_i64(base.I64_extend_i32_u(int32(1076))<<52))
	goto Y
aw:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dC&32 != 0 {
		goto az
	}
	cS = float64(-1)
aA:
	J = base.F64_div(cS, h)
	goto b
az:
	cS = float64(1)
	goto aA
ax:
	if aR != 0 {
		*(*int32)(unsafe.Add(a, uint32(O))) = aR - 1022
		cT = base.F64_reinterpret_i64(cY&-9218868437227405313 | 4602678819172646912)
		goto ay
	}
	if base.F64_eq(h, float64(0)) == 0 {
		m.StepsLeft = b - 1
		h1 = Fn9780(m, base.F64_mul(h, float64(1.8446744073709552e+19)), O)
		a = m.M
		b = m.StepsLeft
		dD = *(*int32)(unsafe.Add(a, uint32(O)))
		*(*int32)(unsafe.Add(a, uint32(O))) = dD + -64
		bq = h1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	bq = h
	goto l
Z:
	m.StepsLeft = b - 1
	dF = Fn3299(m, ah)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		i = c
		j = aS
		k = u
		l = t
		o = ah
		p = f
		n = 4
		goto a
	}
	ao = dF
	goto aa
ab:
	dI = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ap = dI - 53
	goto ac
ad:
	m.StepsLeft = b - 1
	h2 = Fn3327(m, c, ao, ap)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = c
		j = ao
		k = ap
		l = t
		o = ah
		p = f
		n = 5
		goto a
	}
	br = h2
	goto ae
af:
	bX = 0
	dN = m.G1
	if dN == 2 {
		goto aB
	}
	aT = c
	aU = C
	aV = 3729
	bY = bX
aC:
	dW = m.G1
	if dW == 2 {
		goto aD
	}
	aW = bX
aE:
	d3 = m.G1
	if d3 == 0 {
		goto aF
	}
	ar = aT
	as = aU
	D = bY
aG:
	d5 = m.G1
	bZ = 0
	if base.B2i32(d5 == bZ)|base.B2i32(aW == bZ) != 0 {
		goto aH
	}
aI:
	d7 = m.G1
	if d7 == 0 {
		goto aJ
	}
	aX = ar
aK:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aW == 1) != 0 {
		goto aL
	}
	b0 = as
aM:
	ed = m.G1
	if ed == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	en = m.G1
	if en == 1 {
		i = c
		j = C
		k = P
		l = t
		o = W
		p = f
		n = 6
		goto a
	}
	au = b3
	goto ag
aB:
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
	aT = dS
	aU = dT
	aV = dU
	bY = dV
	goto aC
n:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = b2
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(at))) = b1
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = D
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 16
	b3 = 0
	goto m
aD:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	aW = d2
	goto aE
aF:
	d4 = m.G0
	Q = d4 - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aT
	ar = Q + 12
	as = Q + 8
	D = Q
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5883(m, ar, as)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		b1 = ar
		b2 = 0
		goto n
	}
	goto aI
aJ:
	d8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aX = d9
	goto aK
aL:
	aY = 1
	m.StepsLeft = b - 1
	eb = Fn8625(m, aX, aV, aY, D)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == aY {
		b1 = aX
		b2 = aY
		goto n
	}
	b0 = eb
	goto aM
aN:
	m.G0 = D + 16
	b3 = b0
	goto m
ah:
	b4 = 0
	ep = m.G1
	if ep == 2 {
		goto aO
	}
	d = au
	b5 = b4
	H = float64(0)
aP:
	ew = m.G1
	if ew == 2 {
		goto aQ
	}
	R = b4
aR:
	eD = m.G1
	if eD != 0 {
		goto aS
	}
	a0 = base.B2i32(d == 0)
aT:
	eE = m.G1
	if eE == 0 {
		goto aU
	}
	a1 = a0
aV:
	eG = m.G1
	b8 = 0
	if base.B2i32(eG == b8)|base.B2i32(R == b8) != 0 {
		goto aW
	}
aX:
	eI = m.G1
	if eI == 0 {
		goto aY
	}
	b9 = a1
aZ:
	eJ = m.G1
	if eJ == 0 {
		goto a0
	}
	S = b9
a1:
	eL = m.G1
	if eL == 0 {
		goto a2
	}
a3:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(R == 1) != 0 {
		goto a4
	}
	bs = H
a5:
	eO = m.G1
	if eO == 0 {
		goto a6
	}
	bt = bs
a7:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(R == 2) != 0 {
		goto a8
	}
	bu = bt
a9:
	eR = m.G1
	if eR == 0 {
		goto ba
	}
	bv = bu
bb:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(R == 3) != 0 {
		goto bc
	}
bd:
	eU = m.G1
	if eU == 0 {
		goto be
	}
	cU = bv
bf:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(R == 4) != 0 {
		goto bg
	}
	cc = d
bh:
	eY = m.G1
	if eY == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e8 = m.G1
	if e8 == 1 {
		i = au
		j = C
		k = P
		l = t
		o = W
		p = f
		n = 7
		goto a
	}
	bw = X
	goto ai
aO:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 16
	et = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ev = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	h3 = *(*float64)(unsafe.Add(a, uint32(aZ)+8))
	d = eu
	b5 = ev
	H = h3
	goto aP
e:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = ad
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = d
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ac
	*(*float64)(unsafe.Add(a, uint32(a2)+8)) = ai
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 16
	X = float64(0)
	goto c
aQ:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	R = eC
	goto aR
aS:
	a0 = b5
	goto aT
aU:
	if a0 == 0 {
		goto bj
	}
bk:
	b6 = 0
	b7 = base.B2i32(d&1 == b6)
	if b7 == b6 {
		goto bl
	}
	a1 = b7
	goto aV
bj:
	eF = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		b9 = eF
		goto aZ
	}
	goto bk
bl:
	X = base.F64_convert_i32_s(d >> 1)
	goto c
aW:
	m.StepsLeft = b - 1
	Fn4036(m, d, 16798879)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		ac = a1
		ai = H
		ad = 0
		goto e
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	S = eK&31 - 4
	goto a1
a2:
	switch S {
	case 0:
		goto bm
	case 1:
		bv = H
		goto bb
	default:
		cU = H
		goto bf
	case 6:
	case 11:
		bt = H
		goto a7
	}
	goto a3
bm:
	h4 = *(*float64)(unsafe.Add(a, uint32(d+12)))
	X = h4
	goto c
a4:
	m.StepsLeft = b - 1
	h5 = Fn3300(m, d)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eN = m.G1
	if eN == ca {
		ac = S
		ai = H
		ad = ca
		goto e
	}
	bs = h5
	goto a5
a6:
	X = bs
	goto c
a8:
	m.StepsLeft = b - 1
	h6 = Fn6115(m, d)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		ac = S
		ai = bt
		ad = 2
		goto e
	}
	bu = h6
	goto a9
ba:
	X = bu
	goto c
bc:
	m.StepsLeft = b - 1
	Fn4036(m, d, 16798879)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		ac = S
		ai = bv
		ad = 3
		goto e
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cb = 4
	m.StepsLeft = b - 1
	eW = Fn6094(m, d, cb, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		ac = S
		ai = cU
		ad = cb
		goto e
	}
	cc = eW
	goto bh
bi:
	h7 = *(*float64)(unsafe.Add(a, uint32(cc+12)))
	X = h7
	goto c
aj:
	av = 0
	fb = m.G1
	if fb == 2 {
		goto bn
	}
	bx = f
	cd = av
	ce = av
	cf = av
bo:
	fj = m.G1
	if fj == 2 {
		goto bp
	}
	a3 = av
bq:
	fq = m.G1
	if fq == 0 {
		goto br
	}
	ax = cd
	ay = ce
	a5 = cf
bs:
	ft = m.G1
	ch = 0
	if base.B2i32(ft == ch)|base.B2i32(a3 == ch) != 0 {
		goto bt
	}
	x = ax
bu:
	fw = m.G1
	if fw == 0 {
		goto bv
	}
	a6 = ay
bw:
	fx = m.G1
	if fx == 0 {
		goto bx
	}
by:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(a3 == 1) != 0 {
		goto bz
	}
h:
	fB = m.G1
	if fB == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fL = m.G1
	if fL == 1 {
		i = T
		j = E
		k = v
		l = w
		o = r
		p = f
		n = 8
		goto a
	}
	ae = cm
	goto ak
bn:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 20
	ff = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ff)))
	h8 = *(*float64)(unsafe.Add(a, uint32(aw)))
	fg = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bx = h8
	cd = fi
	ce = fg
	cf = fh
	goto bo
p:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = cl
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*float64)(unsafe.Add(a, uint32(az))) = bx
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = a5
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 20
	cm = 0
	goto o
bp:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	a3 = fp
	goto bq
br:
	fr = m.G0
	a4 = fr - 16
	m.G0 = a4
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cg
	fs = *(*int32)(unsafe.Add(a, _consts[37]))
	ax = cg
	ay = fs
	a5 = a4
	goto bs
bt:
	m.StepsLeft = b - 1
	fu = Fn4462(m, ax, ay, 4, 20)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		cj = ax
		ck = ay
		cl = 0
		goto p
	}
	x = fu
	goto bu
bv:
	*(*float64)(unsafe.Add(a, uint32(x+12))) = bx
	a6 = base.B2i32(x == 0)
	goto bw
bx:
	if a6 != 0 {
		goto h
	}
	if x&3 != 0 {
		goto h
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if fy&8 != 0 {
		goto h
	}
	goto by
bz:
	m.StepsLeft = b - 1
	Fn8431(m, x)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fA = m.G1
	if fA == ci {
		cj = x
		ck = a6
		cl = ci
		goto p
	}
	goto h
bA:
	m.G0 = a5 + 16
	cm = x
	goto o
al:
	aA = 0
	fN = m.G1
	if fN == 2 {
		goto bB
	}
	by = r
	cn = aA
	co = aA
	cp = aA
bC:
	fV = m.G1
	if fV == 2 {
		goto bD
	}
	a7 = aA
bE:
	f2 = m.G1
	if f2 == 0 {
		goto bF
	}
	aC = cn
	aD = co
	a9 = cp
bG:
	f5 = m.G1
	cr = 0
	if base.B2i32(f5 == cr)|base.B2i32(a7 == cr) != 0 {
		goto bH
	}
	y = aC
bI:
	f8 = m.G1
	if f8 == 0 {
		goto bJ
	}
	ba = aD
bK:
	f9 = m.G1
	if f9 == 0 {
		goto bL
	}
bM:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(a7 == 1) != 0 {
		goto bN
	}
i:
	gd = m.G1
	if gd == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gn = m.G1
	if gn == 1 {
		i = ae
		j = E
		k = v
		l = w
		o = r
		p = f
		n = 9
		goto a
	}
	aF = cw
	goto am
bB:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 20
	fR = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fR)))
	h9 = *(*float64)(unsafe.Add(a, uint32(aB)))
	fS = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	by = h9
	cn = fU
	co = fS
	cp = fT
	goto bC
r:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = cv
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*float64)(unsafe.Add(a, uint32(aE))) = by
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = a9
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 20
	cw = 0
	goto q
bD:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	a7 = f1
	goto bE
bF:
	f3 = m.G0
	a8 = f3 - 16
	m.G0 = a8
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cq
	f4 = *(*int32)(unsafe.Add(a, _consts[37]))
	aC = cq
	aD = f4
	a9 = a8
	goto bG
bH:
	m.StepsLeft = b - 1
	f6 = Fn4462(m, aC, aD, 4, 20)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		ct = aC
		cu = aD
		cv = 0
		goto r
	}
	y = f6
	goto bI
bJ:
	*(*float64)(unsafe.Add(a, uint32(y+12))) = by
	ba = base.B2i32(y == 0)
	goto bK
bL:
	if ba != 0 {
		goto i
	}
	if y&3 != 0 {
		goto i
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if ga&8 != 0 {
		goto i
	}
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn8431(m, y)
	a = m.M
	b = m.StepsLeft
	cs = 1
	gc = m.G1
	if gc == cs {
		ct = y
		cu = ba
		cv = cs
		goto r
	}
	goto i
bO:
	m.G0 = a9 + 16
	cw = y
	goto q
an:
	cx = 0
	gq = m.G1
	if gq == 2 {
		goto bP
	}
	bb = ae
	bc = aF
	cy = cx
	cV = float64(0)
bQ:
	gy = m.G1
	if gy == 2 {
		goto bR
	}
	bd = cx
bS:
	gF = m.G1
	if gF == 0 {
		goto bT
	}
	aH = bb
	aI = bc
	bf = cy
	bC = cV
bU:
	gI = m.G1
	cB = 0
	if base.B2i32(gI == cB)|base.B2i32(bd == cB) != 0 {
		goto bV
	}
	z = aI
bW:
	gL = m.G1
	if gL == 0 {
		goto bX
	}
	bg = aH
bY:
	gM = m.G1
	if gM == 0 {
		goto bZ
	}
b0:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(bd == 1) != 0 {
		goto b1
	}
j:
	gQ = m.G1
	if gQ == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	g0 = m.G1
	if g0 == 1 {
		i = ae
		j = aF
		k = v
		l = w
		o = r
		p = f
		n = 10
		goto a
	}
	bh = cG
	goto ao
bP:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 20
	gu = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(aG)))
	ia = *(*float64)(unsafe.Add(a, uint32(aG)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bb = gv
	bc = gx
	cy = gw
	cV = ia
	goto bQ
t:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = cF
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cD
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cE
	*(*float64)(unsafe.Add(a, uint32(aJ)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = bf
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 20
	cG = 0
	goto s
bR:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	bd = gE
	goto bS
bT:
	gG = m.G0
	be = gG - 16
	m.G0 = be
	cz = 12
	bz = *(*float64)(unsafe.Add(a, uint32(bb+cz)))
	bA = *(*float64)(unsafe.Add(a, uint32(bc+cz)))
	if base.F64_ne(bA, float64(0)) != 0 {
		goto b3
	}
	if base.F64_eq(bz, float64(0)) != 0 {
		bB = math.Float64frombits(uint64(0x7ff8000000000000))
		goto u
	}
	bB = base.F64_mul(base.F64_mul(bz, base.F64_copysign(float64(1), bA)), math.Float64frombits(uint64(0x7ff0000000000000)))
u:
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cA
	gH = *(*int32)(unsafe.Add(a, _consts[37]))
	aH = cA
	aI = gH
	bf = be
	bC = bB
	goto bU
b3:
	bB = base.F64_div(bz, bA)
	goto u
bV:
	m.StepsLeft = b - 1
	gJ = Fn4462(m, aH, aI, 4, 20)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		cD = aH
		cE = aI
		cF = 0
		goto t
	}
	z = gJ
	goto bW
bX:
	*(*float64)(unsafe.Add(a, uint32(z+12))) = bC
	bg = base.B2i32(z == 0)
	goto bY
bZ:
	if bg != 0 {
		goto j
	}
	if z&3 != 0 {
		goto j
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if gN&8 != 0 {
		goto j
	}
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn8431(m, z)
	a = m.M
	b = m.StepsLeft
	cC = 1
	gP = m.G1
	if gP == cC {
		cD = bg
		cE = z
		cF = cC
		goto t
	}
	goto j
b2:
	m.G0 = bf + 16
	cG = z
	goto s
ap:
	cH = 0
	g2 = m.G1
	if g2 == 2 {
		goto b4
	}
	e = bh
	cI = cH
	I = float64(0)
b5:
	g9 = m.G1
	if g9 == 2 {
		goto b6
	}
	U = cH
b7:
	hg = m.G1
	if hg != 0 {
		goto b8
	}
	bj = base.B2i32(e == 0)
b9:
	hh = m.G1
	if hh == 0 {
		goto ca
	}
	bk = bj
cb:
	hj = m.G1
	cL = 0
	if base.B2i32(hj == cL)|base.B2i32(U == cL) != 0 {
		goto cc
	}
cd:
	hl = m.G1
	if hl == 0 {
		goto ce
	}
	cM = bk
cf:
	hm = m.G1
	if hm == 0 {
		goto cg
	}
	V = cM
ch:
	ho = m.G1
	if ho == 0 {
		goto ci
	}
cj:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(U == 1) != 0 {
		goto ck
	}
	bD = I
cl:
	hr = m.G1
	if hr == 0 {
		goto cm
	}
	bE = bD
cn:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(U == 2) != 0 {
		goto co
	}
	bF = bE
cp:
	hu = m.G1
	if hu == 0 {
		goto cq
	}
	bG = bF
cr:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(U == 3) != 0 {
		goto cs
	}
ct:
	hx = m.G1
	if hx == 0 {
		goto cu
	}
	cW = bG
cv:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(U == 4) != 0 {
		goto cw
	}
	cP = e
cx:
	hB = m.G1
	if hB == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hL = m.G1
	if hL == 1 {
		i = bh
		j = aF
		k = v
		l = w
		o = r
		p = f
		n = 11
		goto a
	}
	cX = Y
	goto aq
b4:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 16
	g6 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	g8 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ib = *(*float64)(unsafe.Add(a, uint32(bi)+8))
	e = g7
	cI = g8
	I = ib
	goto b5
f:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = ag
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = e
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = af
	*(*float64)(unsafe.Add(a, uint32(bl)+8)) = aj
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 16
	Y = float64(0)
	goto d
b6:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	U = hf
	goto b7
b8:
	bj = cI
	goto b9
ca:
	if bj == 0 {
		goto cz
	}
cA:
	cJ = 0
	cK = base.B2i32(e&1 == cJ)
	if cK == cJ {
		goto cB
	}
	bk = cK
	goto cb
cz:
	hi = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		cM = hi
		goto cf
	}
	goto cA
cB:
	Y = base.F64_convert_i32_s(e >> 1)
	goto d
cc:
	m.StepsLeft = b - 1
	Fn4036(m, e, 16798879)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		af = bk
		aj = I
		ag = 0
		goto f
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	hn = *(*int32)(unsafe.Add(a, uint32(e)))
	V = hn&31 - 4
	goto ch
ci:
	switch V {
	case 0:
		goto cC
	case 1:
		bG = I
		goto cr
	default:
		cW = I
		goto cv
	case 6:
	case 11:
		bE = I
		goto cn
	}
	goto cj
cC:
	ic = *(*float64)(unsafe.Add(a, uint32(e+12)))
	Y = ic
	goto d
ck:
	m.StepsLeft = b - 1
	id = Fn3300(m, e)
	a = m.M
	b = m.StepsLeft
	cN = 1
	hq = m.G1
	if hq == cN {
		af = V
		aj = I
		ag = cN
		goto f
	}
	bD = id
	goto cl
cm:
	Y = bD
	goto d
co:
	m.StepsLeft = b - 1
	ie = Fn6115(m, e)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		af = V
		aj = bE
		ag = 2
		goto f
	}
	bF = ie
	goto cp
cq:
	Y = bF
	goto d
cs:
	m.StepsLeft = b - 1
	Fn4036(m, e, 16798879)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		af = V
		aj = bG
		ag = 3
		goto f
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	cO = 4
	m.StepsLeft = b - 1
	hz = Fn6094(m, e, cO, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		af = V
		aj = cW
		ag = cO
		goto f
	}
	cP = hz
	goto cx
cy:
	ig = *(*float64)(unsafe.Add(a, uint32(cP+12)))
	Y = ig
	goto d
ar:
	m.G0 = Z + 16
	m.StepsLeft = b
	return J
}
func Fn3443(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ct, cu, cv, cw, cx, j, cy, cz, cA, cB, cC, cD, cE, cF, e int32
	var be, aF, U, V, bf, aG, aH, cG, cH, cI, cJ, cK, cL, cM, k, cN int32
	var bg, bh, aI, n, cO, bi, z, cP, cQ, cR, cS, cT, G, cU, cV, cW int32
	var cX, cY, bj, bk, bl, aJ, W, cZ, c0, c1, c2, c3, c4, c5, X, c6 int32
	var c7, bm, c8, c9, H, Y, Z, da, bn, db, bo, dc, dd, aK, de, aa int32
	var df, bp, ab, dg, dh, bq, di, I, dj, br, bs, aL, aM, dk, dl, dm int32
	var bt, dn, bu, do, aN, aO, aP, aQ, dp, dq, dr, ds, dt, du, J, dv int32
	var dw, dx, bv, dy, f, dz, bw, o, ac, p, dA, dB, ad, bx, aR, aS int32
	var dC, by, dD, dE, dF, dG, dH, bz, dI, dJ, ae, bA, dK, dL, dM, dN int32
	var dO, dP, dQ, aT, dR, dS, K, dT, bB, dU, bC, dV, dW, aU, dX, aV int32
	var dY, dZ, bD, d0, bE, d1, bF, bG, d2, d3, d4, d5, d6, d7, bH, d8 int32
	var d9, ea, bI, bJ, eb, bK, L, N, d, ec, aW, ed, ee, bL, c, bM int32
	var aX, af, O, ef, eg, aY, eh, aZ, bN, bO, a0, A, ei, a1, ej, ek int32
	var el, em, en, bP, eo, ep, bQ, bR, eq, er, es, et, eu, ev, ew, bS int32
	var ex, ey, bT, ez, ag, ah, eA, eB, bU, ai, eC, bV, eD, eE, bW, a2 int32
	var eF, eG, eH, eI, eJ, eK, eL, bX, eM, eN, eO, bY, eP, g, eQ, eR int32
	var eS, eT, bZ, B, aj, eU, ak, eV, eW, al, P, Q, eX, eY, eZ, am int32
	var e0, b0, e1, b1, b2, C, an, ao, ap, e2, b3, b4, b5, b6, aq, D int32
	var q, ar, e3, e4, as, e5, b7, e6, e7, b8, at, a3, e8, e9, fa, b9 int32
	var ca, a4, fb, fc, a5, fd, a6, cb, cc, a7, E, fe, a8, ff, fg, fh int32
	var fi, fj, cd, fk, fl, ce, cf, fm, fn, fo, fp, fq, fr, fs, cg, ft int32
	var fu, ch, fv, au, av, fw, fx, ci, aw, fy, cj, fz, fA, ck, a9, fB int32
	var fC, fD, fE, fF, fG, fH, cl, fI, fJ, fK, cm, fL, h, fM, fN, fO int32
	var fP, cn, F, ax, fQ, ay, fR, fS, az, R, S, fT, fU, fV, aA, fW int32
	var co, fX, cp, cq, T, aB, aC, aD, cr, fY, cs, ba, bb, bc, bd, fZ int32
	var aE, f0, f1, r, s, t, u, v, w, x, y, f2, f3, f4, f5, f6 int32
	var f7, l, f8, f9, ga int32
	i = 0
	ct = m.G1
	if ct == 2 {
		goto r
	}
	e = l0
	be = i
	aF = i
	U = i
	V = i
	bf = i
	aG = i
	aH = i
s:
	cG = m.G1
	if cG == 2 {
		goto t
	}
	k = i
u:
	cN = m.G1
	if cN == 0 {
		goto v
	}
	aI = be
	n = bf
w:
	cO = m.G1
	bi = 0
	if base.B2i32(cO == bi)|base.B2i32(k == bi) != 0 {
		goto x
	}
	f = aH
y:
	dz = m.G1
	if dz == 0 {
		goto z
	}
	o = aI
	ac = aF
	p = aG
A:
	dA = m.G1
	if dA == 0 {
		goto B
	}
	aR = o
	aS = ac
C:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	bK = p
E:
	L = aR
	N = aS
	d = bK
b:
	ec = m.G1
	if ec != 0 {
		goto F
	}
	aW = base.B2i32(e == 0)
G:
	ed = m.G1
	if ed == 0 {
		goto H
	}
	bL = aW
I:
	c = e
	bM = bL
	aX = N
	af = U
	O = V
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef == 0 {
		goto K
	}
	aY = bM
L:
	eh = m.G1
	if eh == 0 {
		goto M
	}
	a0 = aY
	A = aX
N:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(k == 2) != 0 {
		goto O
	}
	g = af
P:
	eQ = m.G1
	if eQ == 0 {
		goto Q
	}
	B = a0
	aj = O
R:
	eU = m.G1
	if eU == 0 {
		goto S
	}
	al = A
	P = g
	Q = aj
T:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(k == 3) != 0 {
		goto U
	}
	am = al
V:
	e0 = m.G1
	if e0 == 0 {
		goto W
	}
	b1 = B
	b2 = am
X:
	C = b1
	an = b2
	ao = P
	ap = Q
d:
	e2 = m.G1
	if e2 != 0 {
		goto Y
	}
	b3 = c + 16
	if C != 0 {
		goto Z
	}
	b4 = b3
aa:
	b5 = b3
	b6 = b4
ab:
	aq = b5
	D = ao
	q = ap
	ar = b6
g:
	e3 = m.G1
	if e3 == 0 {
		goto ac
	}
	as = ar
ad:
	e5 = m.G1
	if e5 == 0 {
		goto ae
	}
	at = as
	a3 = aq
af:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(k == 4) != 0 {
		goto ag
	}
	b9 = at
ah:
	ca = b9
	a4 = a3
ai:
	fb = m.G1
	if fb == 0 {
		goto aj
	}
	a5 = ca
ak:
	fd = m.G1
	if fd == 0 {
		goto al
	}
	a7 = a5
	E = a4
am:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(k == 5) != 0 {
		goto an
	}
	h = D
ao:
	fM = m.G1
	if fM == 0 {
		goto ap
	}
	F = a7
	ax = q
aq:
	fQ = m.G1
	if fQ == 0 {
		goto ar
	}
	az = E
	R = h
	S = ax
as:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(k == 6) != 0 {
		goto at
	}
	aA = az
au:
	fW = m.G1
	if fW == 0 {
		goto av
	}
	cp = F
	cq = aA
aw:
	T = cp
	aB = cq
	aC = R
	aD = S
e:
	if T != 0 {
		goto ax
	}
	cr = c + 16
ay:
	fY = m.G1
	if fY != 0 {
		goto az
	}
	cs = cr
aA:
	ba = aB
	bb = aC
	bc = aD
	bd = cs
h:
	fZ = m.G1
	if fZ == 0 {
		goto aB
	}
c:
	f1 = m.G1
	if f1 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 32
	cx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	cz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = cy
	be = cE
	aF = cz
	U = cF
	V = cA
	bf = cB
	aG = cC
	aH = cD
	goto s
a:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = y
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = x
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 32
	m.StepsLeft = b
	return 0
t:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	k = cM
	goto u
v:
	bg = m.G0
	bh = bg - 16
	m.G0 = bh
	aI = bg
	n = bh
	goto w
x:
	z = 0
	cP = m.G1
	if cP == 2 {
		goto aD
	}
	bj = z
	bk = z
	bl = z
	aJ = z
	W = z
aE:
	cZ = m.G1
	if cZ == 2 {
		goto aF
	}
	X = z
aG:
	c6 = m.G1
	if c6 == 0 {
		goto aH
	}
	H = bj
	Y = bk
	Z = bl
aI:
	da = m.G1
	if Y != 0 {
		goto aJ
	}
	bn = 1
aK:
	if bn != 0 {
		goto aL
	}
	aa = H
aM:
	df = m.G1
	if df == 0 {
		goto aN
	}
	ab = Y
aO:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(X == 1) != 0 {
		goto aP
	}
	I = aa
aQ:
	dj = m.G1
	if dj == 0 {
		goto aR
	}
	aL = ab
	aM = W
aS:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(X == 2) != 0 {
		goto aT
	}
	bt = aJ
aU:
	dn = m.G1
	if dn == 0 {
		goto aV
	}
aW:
	bu = I
aX:
	do = m.G1
	if do == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dy = m.G1
	if dy == 1 {
		r = e
		s = aI
		t = aF
		u = U
		v = V
		w = aG
		x = aH
		y = 0
		goto a
	}
	f = bv
	goto y
aD:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 20
	cT = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(G)))
	cV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bj = cU
	bk = cV
	bl = cW
	aJ = cY
	W = cX
	goto aE
f:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aQ
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aN
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aJ
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	bv = 0
	goto i
aF:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	X = c5
	goto aG
aH:
	c7 = m.G0
	bm = c7 - 16
	m.G0 = bm
	c8 = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	c9 = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	H = c8
	Y = base.B2i32(c9 == 0)
	Z = bm
	goto aI
aJ:
	bn = da
	goto aK
aL:
	db = m.G1
	bo = 0
	if base.B2i32(db == bo)|base.B2i32(X == bo) != 0 {
		goto aZ
	}
	aK = H
a0:
	de = m.G1
	if de == 0 {
		bu = aK
		goto aX
	}
	aa = aK
	goto aM
aZ:
	m.StepsLeft = b - 1
	dc = Fn4463(m, H, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aN = H
		aO = Y
		aP = W
		aQ = 0
		goto f
	}
	aK = dc
	goto a0
aN:
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bp
	ab = bp
	goto aO
aP:
	m.StepsLeft = b - 1
	dh = Fn4462(m, ab, aa, 7, 24)
	a = m.M
	b = m.StepsLeft
	bq = 1
	di = m.G1
	if di == bq {
		aN = aa
		aO = ab
		aP = W
		aQ = bq
		goto f
	}
	I = dh
	goto aQ
aR:
	br = I + 20
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = I + 12
	*(*int64)(unsafe.Add(a, uint32(bs))) = 0
	aL = br
	aM = bs
	goto aS
aT:
	m.StepsLeft = b - 1
	dl = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		aN = I
		aO = aL
		aP = aM
		aQ = 2
		goto f
	}
	bt = dl
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = bt
	goto aW
aY:
	m.G0 = Z + 16
	bv = bu
	goto i
z:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	o = bw
	ac = base.B2i32(bw&31 != 3)
	p = 2
	goto A
B:
	if ac != 0 {
		L = o
		N = ac
		d = p
		goto b
	}
	dB = base.B2i32(e == 0)
	if e == 0 {
		L = o
		N = dB
		d = p
		goto b
	}
	ad = e & 3
	if ad != 0 {
		L = o
		N = ad
		d = p
		goto b
	}
	bx = base.B2i32(o&8192 == 0)
	if o&8192 == 0 {
		L = bx
		N = ad
		d = p
		goto b
	}
	aR = bx
	aS = ad
	goto C
D:
	by = 0
	dD = m.G1
	if dD == 2 {
		goto a1
	}
	ae = e
	bA = by
a2:
	dK = m.G1
	if dK == 2 {
		goto a3
	}
	aT = by
a4:
	dR = m.G1
	if dR == 0 {
		goto a5
	}
	K = bA
a6:
	dT = m.G1
	if K != 0 {
		goto a7
	}
	bB = 1
a8:
	if bB != 0 {
		goto a9
	}
	aV = K
ba:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aT == 1) != 0 {
		goto bb
	}
	bE = ae
bc:
	d1 = m.G1
	if d1 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bJ = 1
	eb = m.G1
	if eb == bJ {
		r = e
		s = aR
		t = aS
		u = U
		v = V
		w = p
		x = f
		y = bJ
		goto a
	}
	bK = bI
	goto E
a1:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 8
	dH = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bz)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ae = dI
	bA = dJ
	goto a2
k:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bG
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ae
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 8
	bI = 0
	goto j
a3:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aT = dQ
	goto a4
a5:
	dS = *(*int32)(unsafe.Add(a, _consts[38]))
	K = dS
	goto a6
a7:
	bB = dT
	goto a8
a9:
	dU = m.G1
	bC = 0
	if base.B2i32(dU == bC)|base.B2i32(aT == bC) != 0 {
		goto be
	}
	aU = K
bf:
	dX = m.G1
	if dX == 0 {
		goto bg
	}
bh:
	aV = aU
	goto ba
be:
	m.StepsLeft = b - 1
	dV = Fn7939(m, 16912535, 17)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bF = K
		bG = 0
		goto k
	}
	aU = dV
	goto bf
bg:
	*(*int32)(unsafe.Add(a, _consts[38])) = aU
	goto bh
bb:
	m.StepsLeft = b - 1
	dZ = Fn8487(m, ae, aV)
	a = m.M
	b = m.StepsLeft
	bD = 1
	d0 = m.G1
	if d0 == bD {
		bF = aV
		bG = bD
		goto k
	}
	bE = dZ
	goto bc
bd:
	bI = bE
	goto j
F:
	aW = L
	goto G
H:
	if aW != 0 {
		goto c
	}
	ee = base.B2i32(e == d)
	if e == d {
		goto c
	}
	bL = ee
	goto I
K:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aY = base.B2i32(eg&1 == 0)
	goto L
M:
	if aY == 0 {
		goto bi
	}
	bO = aX
bj:
	aq = bO
	D = af
	q = O
	ar = c + 16
	goto g
bk:
	a0 = bN
	A = aZ
	goto N
bi:
	aZ = c + 96
	bN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if bN != 0 {
		goto bk
	}
	bO = aZ
	goto bj
O:
	a1 = 0
	ej = m.G1
	if ej == 2 {
		goto bl
	}
	bQ = a1
	bR = a1
bm:
	eq = m.G1
	if eq == 2 {
		goto bn
	}
	bS = a1
bo:
	ex = m.G1
	if ex == 0 {
		goto bp
	}
	ag = bQ
	ah = bR
bq:
	eA = m.G1
	if eA == 0 {
		goto br
	}
	ai = ag
bs:
	eC = m.G1
	bV = 0
	if base.B2i32(eC == bV)|base.B2i32(bS == bV) != 0 {
		goto bt
	}
	bW = ai
bu:
	a2 = bW
l:
	eF = m.G1
	if eF == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eP = m.G1
	if eP == 1 {
		r = c
		s = a0
		t = A
		u = af
		v = O
		w = d
		x = f
		y = 2
		goto a
	}
	g = bY
	goto P
bl:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 8
	en = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(bP)))
	ep = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	bQ = eo
	bR = ep
	goto bm
bw:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ai
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = ah
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	bY = 0
	goto m
bn:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bS = ew
	goto bo
bp:
	ey = m.G0
	bT = ey - 16
	m.G0 = bT
	ez = *(*int32)(unsafe.Add(a, _consts[39]))
	ag = ez
	ah = bT
	goto bq
br:
	if ag == 0 {
		goto bx
	}
	eB = *(*int32)(unsafe.Add(a, _consts[40]))
	if eB == 0 {
		a2 = ag
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bU
	ai = bU
	goto bs
bx:
	a2 = 18709248
	goto l
bt:
	m.StepsLeft = b - 1
	eD = Fn8865(m, ai)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto bw
	}
	bW = eD
	goto bu
bv:
	m.G0 = ah + 16
	bY = a2
	goto m
Q:
	if g == 0 {
		goto n
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if eR != 0 {
		goto n
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if eS == 0 {
		aq = A
		D = g
		q = O
		ar = c + 16
		goto g
	}
n:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bZ = 0
	B = bZ
	aj = base.B2i32(eT&1 == bZ)
	goto R
S:
	if aj != 0 {
		C = B
		an = A
		ao = g
		ap = aj
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	eV = base.B2i32(ak == 0)
	if ak == 0 {
		C = B
		an = ak
		ao = g
		ap = eV
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	al = ak
	P = eW
	Q = n + 8
	goto T
U:
	m.StepsLeft = b - 1
	eY = Fn7464(m, al, P, Q)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		r = c
		s = B
		t = al
		u = P
		v = Q
		w = d
		x = f
		y = 3
		goto a
	}
	am = eY
	goto V
W:
	b0 = base.B2i32(am == 0)
	if am == 0 {
		C = B
		an = b0
		ao = P
		ap = Q
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b1 = e1
	b2 = b0
	goto X
Y:
	b5 = an
	b6 = C
	goto ab
Z:
	b4 = C
	goto aa
ac:
	e4 = *(*int32)(unsafe.Add(a, uint32(ar+44)))
	as = base.B2i32(e4 != c)
	goto ad
ae:
	if as != 0 {
		ca = as
		a4 = aq
		goto ai
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	e6 = base.B2i32(b7&31 != 28)
	if b7&31 != 28 {
		goto by
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b8 = e7
bz:
	at = b8
	a3 = e6
	goto af
by:
	b8 = c
	goto bz
ag:
	m.StepsLeft = b - 1
	e9 = Fn3077(m, f, at)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		r = c
		s = at
		t = a3
		u = D
		v = q
		w = d
		x = f
		y = 4
		goto a
	}
	b9 = e9
	goto ah
aj:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a5 = base.B2i32(fc&1 == 0)
	goto ak
al:
	if a5 == 0 {
		goto bA
	}
	cc = a4
bB:
	ba = cc
	bb = D
	bc = q
	bd = c + 16
	goto h
bC:
	a7 = cb
	E = a6
	goto am
bA:
	a6 = c + 96
	cb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if cb != 0 {
		goto bC
	}
	cc = a6
	goto bB
an:
	a8 = 0
	ff = m.G1
	if ff == 2 {
		goto bD
	}
	ce = a8
	cf = a8
bE:
	fm = m.G1
	if fm == 2 {
		goto bF
	}
	cg = a8
bG:
	ft = m.G1
	if ft == 0 {
		goto bH
	}
	au = ce
	av = cf
bI:
	fw = m.G1
	if fw == 0 {
		goto bJ
	}
	aw = au
bK:
	fy = m.G1
	cj = 0
	if base.B2i32(fy == cj)|base.B2i32(cg == cj) != 0 {
		goto bL
	}
	ck = aw
bM:
	a9 = ck
o:
	fB = m.G1
	if fB == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fL = m.G1
	if fL == 1 {
		r = c
		s = a7
		t = E
		u = D
		v = q
		w = d
		x = f
		y = 5
		goto a
	}
	h = cm
	goto ao
bD:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 8
	fj = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(cd)))
	fl = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = fk
	cf = fl
	goto bE
bO:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aw
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = av
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 8
	cm = 0
	goto p
bF:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	cg = fs
	goto bG
bH:
	fu = m.G0
	ch = fu - 16
	m.G0 = ch
	fv = *(*int32)(unsafe.Add(a, _consts[39]))
	au = fv
	av = ch
	goto bI
bJ:
	if au == 0 {
		goto bP
	}
	fx = *(*int32)(unsafe.Add(a, _consts[40]))
	if fx == 0 {
		a9 = au
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ci
	aw = ci
	goto bK
bP:
	a9 = 18709248
	goto o
bL:
	m.StepsLeft = b - 1
	fz = Fn8865(m, aw)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bO
	}
	ck = fz
	goto bM
bN:
	m.G0 = av + 16
	cm = a9
	goto p
ap:
	if h == 0 {
		goto q
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if fN != 0 {
		goto q
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if fO == 0 {
		ba = E
		bb = h
		bc = q
		bd = c + 16
		goto h
	}
q:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cn = 0
	F = cn
	ax = base.B2i32(fP&1 == cn)
	goto aq
ar:
	if ax != 0 {
		T = F
		aB = E
		aC = h
		aD = ax
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	fR = base.B2i32(ay == 0)
	if ay == 0 {
		T = F
		aB = ay
		aC = h
		aD = fR
		goto e
	}
	fS = *(*int32)(unsafe.Add(a, uint32(h)))
	az = ay
	R = fS
	S = n + 12
	goto as
at:
	m.StepsLeft = b - 1
	fU = Fn7464(m, az, R, S)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		r = c
		s = F
		t = az
		u = R
		v = S
		w = d
		x = f
		y = 6
		goto a
	}
	aA = fU
	goto au
av:
	co = base.B2i32(aA == 0)
	if aA == 0 {
		T = F
		aB = co
		aC = R
		aD = S
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cp = fX
	cq = co
	goto aw
ax:
	cr = T
	goto ay
az:
	cs = c
	goto aA
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	if aE == 0 {
		goto c
	}
	f0 = base.B2i32(aE != d)
	if aE != d {
		c = aE
		bM = f0
		aX = ba
		af = bb
		O = bc
		goto J
	}
	goto c
aC:
	m.G0 = n + 16
	m.StepsLeft = b
	return f
}
func Fn3798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, aG, aH, aI, aJ, aK, h, aL, aM, aN, aO, aP, aQ, aR, aS, d int32
	var N, f, e, ak, al, v, i, aT, aU, aV, aW, aX, aY, aZ, g, a0 int32
	var a1, am, t, y, a2, an, a3, H, O, P, Q, R, a4, ao, a5, z int32
	var A, B, a6, a7, ap, a8, u, a9, S, ba, T, U, bb, aq, ar, V int32
	var w, C, bc, as, bd, be, b, bf, bg, bh, at, W, bi, j, X, bj int32
	var au, av, D, E, F, G, bk, bl, I, bm, bn, bo, aw, Y, Z, aa int32
	var ab, bp, bq, J, br, bs, bt, ax, ac, ad, ae, af, bu, bv, K, bw int32
	var bx, by, ay, ag, ah, ai, aj, bz, bA, L, bB, bC, bD, az, aA, aB int32
	var aC, aD, aE, bE, bF, bG, k, l, n, o, p, q, r, bH, bI, bJ int32
	var bK, bL, bM, s, bN, bO, bP int32
	var aF int64
	x = 0
	aG = m.G1
	if aG == 2 {
		goto d
	}
	d = l0
	N = l1
	f = l2
	e = l3
	ak = x
	al = x
	v = x
	i = x
e:
	aT = m.G1
	if aT == 2 {
		goto f
	}
	g = x
g:
	a0 = m.G1
	if a0 == 0 {
		goto h
	}
	t = ak
	y = al
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	Q = t
	R = v
k:
	a4 = m.G1
	ao = 0
	if base.B2i32(a4 == ao)|base.B2i32(g == ao) != 0 {
		goto l
	}
m:
	z = e
	A = Q
	B = R
c:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	u = i
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	V = z
	w = A
	C = B
q:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	b = V
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	D = b
	E = w
	F = C
	G = u
b:
	bk = m.G1
	if bk == 0 {
		goto u
	}
	I = d
v:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
x:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	aw = I
	Y = D
	Z = E
	aa = F
	ab = G
z:
	bp = m.G1
	if bp == 0 {
		goto A
	}
	J = aw
B:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
D:
	bt = m.G1
	if bt == 0 {
		goto E
	}
	ax = J
	ac = Y
	ad = Z
	ae = aa
	af = ab
F:
	bu = m.G1
	if bu == 0 {
		goto G
	}
	K = ax
H:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 5) != 0 {
		goto I
	}
J:
	by = m.G1
	if by == 0 {
		goto K
	}
	ay = K
	ag = ac
	ah = ad
	ai = ae
	aj = af
L:
	bz = m.G1
	if bz == 0 {
		goto M
	}
	L = ay
N:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 6) != 0 {
		goto O
	}
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	az = L
	aA = f
	aB = ag
	aC = ah
	aD = ai
	aE = aj
R:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 7) != 0 {
		goto S
	}
T:
	bG = m.G1
	if bG == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	d = aL
	N = aS
	f = aM
	e = aN
	ak = aO
	al = aP
	v = aQ
	i = aR
	goto e
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = r
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = q
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 32
	m.StepsLeft = c
	return 0
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	g = aZ
	goto g
h:
	a1 = m.G0
	am = a1 - 16
	m.G0 = am
	t = e - 2
	y = am
	goto i
j:
	switch t {
	case 0:
		z = e
		A = t
		B = v
		goto c
	default:
	case 4, 8:
		goto V
	}
	if e == 0 {
		D = e
		E = t
		F = v
		G = i
		goto b
	}
	if e&3 != 0 {
		D = e
		E = t
		F = v
		G = i
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	O = base.B2i32(H&31 != 8)
	if H&31 != 8 {
		D = e
		E = H
		F = O
		G = i
		goto b
	}
	P = H & 2048
	if P != 0 {
		aw = d
		Y = e
		Z = P
		aa = O
		ab = i
		goto z
	}
	Q = P
	R = O
	goto k
V:
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = an
	a3 = *(*int32)(unsafe.Add(a, uint32(an+60)))
	z = a3
	A = t
	B = v
	goto c
l:
	m.StepsLeft = c - 1
	Fn4734(m, e, 2054, 10)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		k = d
		l = f
		n = e
		o = Q
		p = R
		q = i
		r = 0
		goto a
	}
	goto m
n:
	m.StepsLeft = c - 1
	a7 = Fn6067(m, z)
	a = m.M
	c = m.StepsLeft
	ap = 1
	a8 = m.G1
	if a8 == ap {
		k = d
		l = f
		n = z
		o = A
		p = B
		q = i
		r = ap
		goto a
	}
	u = a7
	goto o
p:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = S
	ba = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if ba != 0 {
		ax = d
		ac = S
		ad = A
		ae = B
		af = u
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(S+28)))
	U = T + 24
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	aq = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	ar = base.B2i32(aq == 0)
	if aq == 0 {
		ay = d
		ag = ar
		ah = T
		ai = U
		aj = u
		goto L
	}
	V = ar
	w = T
	C = U
	goto q
r:
	as = 1
	m.StepsLeft = c - 1
	bd = Fn4475(m, as, 114992)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == as {
		k = d
		l = f
		n = V
		o = w
		p = C
		q = u
		r = 2
		goto a
	}
	b = bd
	goto s
t:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))))
	bh = bg&231 | f<<3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = uint8(bh)
	at = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	W = b + 48
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	base.MemoryCopy(m, W, bi, int32(24712))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	m.StepsLeft = c - 1
	j = Fn9850(m, at, 12)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		az = d
		aA = j
		aB = b
		aC = w
		aD = C
		aE = u
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 0
	X = *(*int32)(unsafe.Add(a, _consts[42]))
	if X != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, _consts[42])) = j
	*(*int32)(unsafe.Add(a, uint32(j+8))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = j
	bj = *(*int32)(unsafe.Add(a, uint32(w+12)))
	au = bj + 280
	aF = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int64)(unsafe.Add(a, uint32(au))) = aF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(W))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+56))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = b
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 18717760
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	m.G0 = y + 16
	m.StepsLeft = c
	return d
W:
	*(*int32)(unsafe.Add(a, uint32(X+4))) = j
	goto X
u:
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	I = bl
	goto v
w:
	m.StepsLeft = c - 1
	Fn3993(m, I, 16857555, 0)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		k = I
		l = f
		n = D
		o = E
		p = F
		q = G
		r = 3
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bq = *(*int32)(unsafe.Add(a, _consts[48]))
	J = bq
	goto B
C:
	m.StepsLeft = c - 1
	Fn3993(m, J, 16845250, 0)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		k = J
		l = f
		n = Y
		o = Z
		p = aa
		q = ab
		r = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bv = *(*int32)(unsafe.Add(a, _consts[11]))
	K = bv
	goto H
I:
	m.StepsLeft = c - 1
	Fn3993(m, K, 16890136, 0)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		k = K
		l = f
		n = ac
		o = ad
		p = ae
		q = af
		r = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bA = *(*int32)(unsafe.Add(a, _consts[49]))
	L = bA
	goto N
O:
	m.StepsLeft = c - 1
	Fn3993(m, L, 16903641, 0)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = L
		l = f
		n = ag
		o = ah
		p = ai
		q = aj
		r = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = c - 1
	Fn4452(m)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		k = az
		l = aA
		n = aB
		o = aC
		p = aD
		q = aE
		r = 7
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bt, bu, bv, bw, bx, h, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, c, e, f, S, al, am, A, an, T, aP, w, bJ, bK, bL int32
	var bM, bN, bO, bP, i, bQ, B, bR, U, V, D, bS, aQ, bT, aR, bU int32
	var bV, bW, aS, W, bX, aT, aU, ao, E, k, bY, X, ap, aq, bZ, aV int32
	var b0, b1, aW, b2, aX, b3, F, d, Y, b4, ar, as, b5, b6, at, b7 int32
	var x, b8, au, b9, ca, cb, cc, cd, av, ce, cf, cg, g, aY, aZ, ch int32
	var ci, cj, ck, cl, cm, cn, G, co, cp, a0, aw, H, cq, cr, a1, a2 int32
	var a3, Z, cs, a4, ct, cu, ax, cv, C, a5, cw, a6, cx, y, I, cy int32
	var cz, a7, cA, aa, cB, ay, ab, cC, cD, cE, a8, az, a9, cF, aA, ba int32
	var cG, cH, aB, cI, cJ, cK, ac, ad, ae, cL, cM, cN, cO, cP, cQ, aC int32
	var cR, cS, cT, bb, cU, aD, cV, J, cW, v, cX, aE, cY, cZ, c0, c1 int32
	var c2, af, c3, c4, c5, c6, z, ag, bc, aF, c7, c8, c9, da, db, dc int32
	var dd, aG, de, df, ah, dg, bd, dh, di, u, dj, aH, dk, dl, be, dm int32
	var dn, bf, do, bg, bh, bi, dp, dq, dr, ds, dt, du, ai, dv, dw, dx int32
	var aI, dy, l, dz, dA, dB, dC, bj, bk, dD, bl, bm, aj, K, dE, bn int32
	var ak, dF, dG, dH, dI, L, N, O, P, Q, dJ, dK, dL, aJ, aK, aL int32
	var aM, aN, dM, dN, dO, bo, bp, bq, br, bs, dP, dQ, aO, dR, dS, dT int32
	var n, o, p, q, r, s, t, dU, dV, dW, dX, dY, dZ, j, d0, d1 int32
	var d2 int32
	R = 0
	bt = m.G1
	if bt == 2 {
		goto l
	}
	c = l0
	e = l1
	f = l2
	S = l3
	al = l4
	am = l5
	A = l6
	an = l7
	T = R
	aP = R
	w = R
m:
	bJ = m.G1
	if bJ == 2 {
		goto n
	}
	i = R
o:
	bQ = m.G1
	if bQ != 0 {
		goto p
	}
	B = base.B2i32(c == 0)
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	V = T
	D = B
s:
	bS = m.G1
	if D != 0 {
		goto t
	}
	aQ = 1
u:
	if aQ != 0 {
		goto v
	}
	W = V
w:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	ao = W
	E = D
	k = w
y:
	bY = m.G1
	if bY == 0 {
		goto z
	}
	aq = ao
A:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
C:
	b1 = m.G1
	if b1 == 0 {
		goto D
	}
	aW = aq
E:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	d = aW
	Y = E
G:
	b4 = m.G1
	if b4 == 0 {
		goto H
	}
	as = Y
I:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
K:
	at = as
i:
	b7 = m.G1
	if b7 != 0 {
		goto L
	}
	x = d + 4
M:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	aD = e
O:
	cV = m.G1
	if cV == 0 {
		goto P
	}
	J = aD
Q:
	cW = m.G1
	if cW == 0 {
		goto R
	}
	v = f
S:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	l = J
U:
	dz = m.G1
	if dz == 0 {
		goto V
	}
W:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
Y:
	dC = m.G1
	if dC == 0 {
		aj = l
		K = v
		goto c
	}
	bj = l
	bk = v
Z:
	dD = m.G1
	if dD == 0 {
		goto aa
	}
	bm = bj
ab:
	aj = bm
	K = bk
c:
	dE = m.G1
	if dE == 0 {
		goto ac
	}
	ak = aj
ad:
	dF = m.G1
	if dF == 0 {
		goto ae
	}
af:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
d:
	dI = m.G1
	if dI == 0 {
		goto ah
	}
	L = ak
	N = K
	O = d
	P = x
	Q = k
e:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(i == 7) != 0 {
		goto ai
	}
aj:
	dL = m.G1
	if dL == 0 {
		goto ak
	}
	aJ = L
	aK = N
	aL = O
	aM = P
	aN = Q
al:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(i == 8) != 0 {
		goto am
	}
an:
	dO = m.G1
	if dO == 0 {
		goto ao
	}
	bo = aJ
	bp = aK
	bq = aL
	br = aM
	bs = aN
ap:
	dP = m.G1
	if dP == 0 {
		goto aq
	}
	aO = c
ar:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 9) != 0 {
		goto as
	}
at:
	dT = m.G1
	if dT == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 44
	bx = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = by
	e = bI
	f = bz
	S = bA
	al = bB
	am = bC
	A = bD
	an = bE
	T = bF
	aP = bG
	w = bH
	goto m
a:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = t
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = s
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 44
	m.StepsLeft = b
	return 0
n:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	i = bP
	goto o
p:
	B = aP
	goto q
r:
	if B != 0 {
		L = e
		N = f
		O = T
		P = B
		Q = w
		goto e
	}
	if c&3 != 0 {
		L = e
		N = f
		O = T
		P = B
		Q = w
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&2048 != 0 {
		L = e
		N = f
		O = U
		P = B
		Q = w
		goto e
	}
	V = U
	D = base.B2i32(U&16415 != 16389)
	goto s
t:
	aQ = bS
	goto u
v:
	bT = m.G1
	aR = 0
	if base.B2i32(bT == aR)|base.B2i32(i == aR) != 0 {
		goto av
	}
aw:
	bV = m.G1
	if bV != 0 {
		goto ax
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = bW
ay:
	W = aS
	goto w
av:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		n = c
		o = e
		p = f
		q = V
		r = D
		s = w
		t = 0
		goto a
	}
	goto aw
ax:
	aS = V
	goto ay
x:
	if W&31 != 12 {
		aJ = e
		aK = f
		aL = W
		aM = D
		aN = w
		goto al
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aU = aT & -2
	ao = aU
	E = aU
	k = aT
	goto y
z:
	X = ao
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 17966032 {
		aW = X
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ap != 0 {
		X = ap
		goto az
	}
	aq = ap
	goto A
B:
	m.StepsLeft = b - 1
	Fn4019(m, E, 17966032)
	a = m.M
	b = m.StepsLeft
	aV = 1
	b0 = m.G1
	if b0 == aV {
		n = c
		o = e
		p = f
		q = aq
		r = E
		s = k
		t = aV
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aX = c + 20
	if k&1 == 0 {
		goto aA
	}
	F = aX
aB:
	if F == 0 {
		bo = e
		bp = f
		bq = F
		br = E
		bs = k
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	d = F
	Y = base.B2i32(e == 0)
	goto G
aA:
	b3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	F = b3
	goto aB
H:
	if Y != 0 {
		at = Y
		goto i
	}
	ar = e & 3
	if ar != 0 {
		at = ar
		goto i
	}
	as = ar
	goto I
J:
	m.StepsLeft = b - 1
	Fn4467(m, c, e)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		n = c
		o = e
		p = f
		q = d
		r = as
		s = k
		t = 2
		goto a
	}
	goto K
L:
	x = at
	goto M
N:
	au = 0
	b9 = m.G1
	if b9 == 2 {
		goto aC
	}
	g = f
	aY = au
	aZ = au
aD:
	ch = m.G1
	if ch == 2 {
		goto aE
	}
	G = au
aF:
	co = m.G1
	if co == 0 {
		goto aG
	}
	aw = aY
	H = aZ
aH:
	cq = m.G1
	if cq|aw == 0 {
		goto aI
	}
	Z = aw
aJ:
	cs = m.G1
	a4 = 0
	if base.B2i32(cs == a4)|base.B2i32(G == a4) != 0 {
		goto aK
	}
	ax = g
aL:
	cv = m.G1
	if cv == 0 {
		az = ax
		a9 = Z
		goto aM
	}
	C = ax
	a5 = Z
aN:
	cw = m.G1
	if cw == 0 {
		goto aO
	}
	y = C
	I = a5
f:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(G == 1) != 0 {
		goto aP
	}
	aa = I
aQ:
	cB = m.G1
	if base.B2i32(cB == 0)&base.B2i32(aa == 2) != 0 {
		aA = y
		ba = aa
		goto aR
	}
	ay = y
	ab = aa
aS:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(G == 2) != 0 {
		goto aT
	}
	a8 = ay
aU:
	az = a8
	a9 = ab
aM:
	cF = m.G1
	if cF == 0 {
		goto aV
	}
	aA = az
	ba = a9
aR:
	cG = m.G1
	if cG == 0 {
		goto aW
	}
	aB = aA
aX:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(G == 3) != 0 {
		goto aY
	}
aZ:
	cK = m.G1
	if cK == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cU = m.G1
	if cU == 1 {
		n = c
		o = e
		p = f
		q = d
		r = x
		s = k
		t = 3
		goto a
	}
	aD = bb
	goto O
aC:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 12
	cd = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(av)))
	cf = *(*int32)(unsafe.Add(a, uint32(av)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(av)+4))
	g = ce
	aY = cg
	aZ = cf
	goto aD
b:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ae
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ac
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = H
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	bb = 0
	goto j
aE:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	G = cn
	goto aF
aG:
	cp = m.G0
	a0 = cp - 16
	m.G0 = a0
	aw = base.B2i32(g&255 == 14)
	H = a0
	goto aH
aI:
	cr = base.B2i32(g == 0)
	if g == 0 {
		y = g
		I = cr
		goto f
	}
	a1 = g & 3
	if a1 != 0 {
		y = g
		I = a1
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = base.B2i32(a2&31 != 20)
	if a2&31 != 20 {
		C = g
		a5 = a3
		goto aN
	}
	Z = a3
	goto aJ
aK:
	m.StepsLeft = b - 1
	ct = Fn7932(m, g)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		ac = g
		ad = Z
		ae = 0
		goto b
	}
	ax = ct
	goto aL
aO:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	cx = base.B2i32(a6&31 != 5)
	if a6&31 != 5 {
		y = C
		I = cx
		goto f
	}
	ay = C
	ab = C
	goto aS
aP:
	m.StepsLeft = b - 1
	cz = Fn6096(m, y, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cA = m.G1
	if cA == a7 {
		ac = y
		ad = I
		ae = a7
		goto b
	}
	aa = cz
	goto aQ
aT:
	m.StepsLeft = b - 1
	cD = Fn7941(m, ab)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		ac = ay
		ad = ab
		ae = 2
		goto b
	}
	a8 = cD
	goto aU
aV:
	m.G0 = H + 16
	bb = az
	goto j
aW:
	*(*int32)(unsafe.Add(a, uint32(H))) = aA
	cH = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = cH
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn3993(m, aB, 16860708, H)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		ac = aB
		ad = ba
		ae = 3
		goto b
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	J = base.B2i32(S == 0)
	goto Q
R:
	if J != 0 {
		bj = J
		bk = f
		goto Z
	}
	v = d + 8
	goto S
T:
	aE = 0
	cY = m.G1
	if cY == 2 {
		goto a1
	}
	z = S
	ag = al
	bc = aE
	aF = aE
a2:
	c7 = m.G1
	if c7 == 2 {
		goto a3
	}
	aG = aE
a4:
	de = m.G1
	if de == 0 {
		goto a5
	}
	ah = bc
a6:
	dg = m.G1
	bd = 0
	if base.B2i32(dg == bd)|base.B2i32(aG == bd) != 0 {
		goto a7
	}
	u = ah
a8:
	dj = m.G1
	if dj != 0 {
		goto a9
	}
	aH = base.B2i32(z <= 0)
ba:
	dk = m.G1
	if dk == 0 {
		goto bb
	}
bc:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(aG == 1) != 0 {
		goto bd
	}
be:
	dn = m.G1
	if dn == 0 {
		goto bf
	}
g:
	do = m.G1
	if do == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dy = m.G1
	if dy == 1 {
		n = c
		o = J
		p = v
		q = d
		r = x
		s = k
		t = 4
		goto a
	}
	l = aI
	goto U
a1:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 16
	c2 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	c4 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	z = c3
	ag = c6
	bc = c4
	aF = c5
	goto a2
k:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bi
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = z
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bh
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 16
	aI = 0
	goto h
a3:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aG = dd
	goto a4
a5:
	df = *(*int32)(unsafe.Add(a, _consts[14]))
	ah = df
	goto a6
a7:
	m.StepsLeft = b - 1
	dh = Fn3063(m, ah, z)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		bg = ah
		bh = aF
		bi = 0
		goto k
	}
	u = dh
	goto a8
a9:
	aH = aF
	goto ba
bb:
	if aH != 0 {
		goto g
	}
	if ag == 0 {
		goto g
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn3067(m, u, 0, z, ag, u)
	a = m.M
	b = m.StepsLeft
	be = 1
	dm = m.G1
	if dm == be {
		bg = u
		bh = aH
		bi = be
		goto k
	}
	goto be
bf:
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if bf&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(u+12))) = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bf&-4161537 | z<<15
	aI = u
	goto h
bg:
	aI = u
	goto h
V:
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	if l == 0 {
		aj = l
		K = v
		goto c
	}
	if l&3 != 0 {
		aj = l
		K = v
		goto c
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn4467(m, c, l)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		n = c
		o = l
		p = v
		q = d
		r = x
		s = k
		t = 5
		goto a
	}
	goto Y
aa:
	bl = d + 8
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = bl
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = A
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(d+28))) = bn
	*(*int64)(unsafe.Add(a, uint32(d+20))) = 42949672970
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 8589934592
	ak = base.B2i32(A == bn)
	goto ad
ae:
	if ak != 0 {
		goto d
	}
	if A&3 != 0 {
		goto d
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4467(m, c, A)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		n = c
		o = ak
		p = K
		q = d
		r = x
		s = k
		t = 6
		goto a
	}
	goto d
ah:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = an
	*(*int32)(unsafe.Add(a, uint32(d+40))) = am
	*(*int32)(unsafe.Add(a, uint32(d+36))) = 0
	m.StepsLeft = b
	return c
ai:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		n = c
		o = L
		p = N
		q = O
		r = P
		s = Q
		t = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16823649)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		n = c
		o = aJ
		p = aK
		q = aL
		r = aM
		s = aN
		t = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	dQ = *(*int32)(unsafe.Add(a, _consts[7]))
	aO = dQ
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3993(m, aO, 16823637, 0)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		n = aO
		o = bo
		p = bp
		q = bq
		r = br
		s = bs
		t = 9
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, cR, cS, cT, cU, cV, B, cW, cX, cY, cZ, c0, o, p, d, bz int32
	var aE, c1, c2, c3, c4, c5, c6, c7, c, c8, V, c9, bA, da, db, bB int32
	var aF, bC, dc, dd, bD, C, W, de, bE, df, bF, aG, dg, dh, di, dj int32
	var dk, bG, dl, dm, t, bH, dn, do, dp, dq, dr, ds, dt, aH, du, bI int32
	var X, bJ, dv, Y, dw, bK, dx, dy, aI, dz, D, bL, dA, dB, aJ, dC int32
	var dD, bM, dE, bN, dF, bO, bP, bQ, dG, dH, dI, dJ, dK, dL, bR, dM int32
	var dN, dO, aK, dP, aL, dQ, Z, bS, bT, bU, E, aa, ab, dR, aM, dS int32
	var dT, dU, dV, dW, ac, dX, dY, dZ, d0, q, ad, bV, aN, d1, d2, d3 int32
	var d4, d5, d6, d7, aO, d8, d9, ae, ea, bW, eb, ec, n, ed, aP, ee int32
	var ef, bX, eg, eh, bY, ei, bZ, b0, b1, ej, ek, el, em, en, eo, af int32
	var ep, eq, er, aQ, b2, es, aR, et, F, b3, aS, b4, eu, b5, b6, b7 int32
	var b8, aT, aU, aV, aW, ev, u, ew, ex, ey, ez, eA, G, eB, eC, eD int32
	var eE, eF, b9, ca, cb, aX, ag, eG, eH, eI, eJ, eK, eL, eM, ah, eN int32
	var eO, cc, eP, eQ, H, ai, aj, eR, cd, eS, ce, eT, eU, aY, eV, ak int32
	var eW, cf, al, eX, eY, cg, eZ, I, e0, ch, ci, aZ, a0, e1, e2, e3 int32
	var cj, e4, ck, e5, a1, a2, a3, a4, e6, e7, e8, e9, fa, fb, J, fc int32
	var fd, fe, cl, ff, cm, cn, j, v, l, fg, co, fh, a5, fi, cp, am int32
	var an, K, fj, cq, fk, fl, fm, fn, cr, ao, fo, fp, cs, ct, a6, r int32
	var w, fq, ap, a7, a8, fr, fs, ft, cu, fu, cv, fv, aq, ar, fw, x int32
	var fx, fy, fz, fA, fB, y, fC, fD, fE, fF, fG, fH, k, cw, cx, as int32
	var a9, at, fI, fJ, fK, fL, fM, fN, fO, ba, fP, bb, fQ, cy, cz, au int32
	var bc, fR, bd, be, bf, cA, fS, L, av, aw, ax, ay, fT, cB, fU, fV int32
	var bg, fW, bh, bi, bj, bk, bl, fX, fY, cC, fZ, cD, az, f0, cE, cF int32
	var cG, cH, cI, cJ, f1, f2, f3, f4, f5, f6, z, f7, f8, f9, cK, ga int32
	var s, gb, aA, gc, bm, bn, gd, ge, bo, gf, aB, bp, bq, br, gg, gh int32
	var gi, bs, N, O, A, gj, gk, gl, aC, gm, gn, gp, aD, gq, gr, gs int32
	var gt, gu, gv, gw, gx, bt, gy, gz, gA, gB, gC, gD, gE, gF, cL, gG int32
	var gH, gI, gJ, gK, gL, gM, cM, gN, gO, gP, gQ, gR, gS, gT, P, Q int32
	var R, S, gU, gV, gW, bu, bv, bw, bx, gX, gY, gZ, cN, cO, cP, cQ int32
	var g0, g1, by, g2, g3, g4, e, f, g, h, i, g5, g6, g7, g8, g9 int32
	var ha, T, hb, hc, hd int32
	U = 0
	cR = m.G1
	if cR == 2 {
		goto o
	}
	o = l0
	p = l1
	d = l2
	bz = U
	aE = U
p:
	c1 = m.G1
	if c1 == 2 {
		goto q
	}
	c = U
r:
	c8 = m.G1
	if c8 != 0 {
		goto s
	}
	V = base.B2i32(o <= 0)
t:
	c9 = m.G1
	if c9 == 0 {
		goto u
	}
	bD = U
	C = V
	W = aE
v:
	de = m.G1
	bE = 0
	if bD&base.B2i32(de == bE) == bE {
		goto w
	}
	E = o
	aa = C
	ab = W
x:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 1) != 0 {
		goto y
	}
	aR = p
z:
	et = m.G1
	if et == 0 {
		cn = E
		j = aR
		v = aa
		l = ab
		goto A
	}
	F = E
	b3 = aR
	aS = aa
	b4 = ab
B:
	eu = m.G1
	if eu == 0 {
		goto C
	}
	b7 = b3
	b8 = b4
D:
	aT = F
	aU = b7
	aV = aS
	aW = b8
E:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(c == 2) != 0 {
		goto F
	}
	cm = aU
G:
	cn = aT
	j = cm
	v = aV
	l = aW
A:
	fg = m.G1
	if fg == 0 {
		goto H
	}
	an = cn
	K = v
I:
	fj = m.G1
	if K != 0 {
		goto J
	}
	cq = 1
K:
	if cq != 0 {
		goto L
	}
	ao = an
M:
	fo = m.G1
	if fo == 0 {
		goto N
	}
	a6 = ao
	r = K
	w = l
O:
	fq = m.G1
	if fq == 0 {
		goto P
	}
	a8 = a6
Q:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(c == 4) != 0 {
		goto R
	}
S:
	ft = m.G1
	if ft == 0 {
		goto T
	}
	cu = a8
U:
	fu = m.G1
	if fu == 0 {
		goto V
	}
	ar = cu
W:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(c == 5) != 0 {
		goto X
	}
	s = w
Y:
	gb = m.G1
	if gb == 0 {
		goto Z
	}
	aA = ar
aa:
	gc = m.G1
	if gc == 0 {
		goto ab
	}
	bn = aA
ac:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(c == 6) != 0 {
		goto ad
	}
ae:
	bo = bn
h:
	gf = m.G1
	if gf == 0 {
		goto af
	}
	aB = bo
	bp = j
	bq = r
	br = s
ag:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(c == 7) != 0 {
		goto ah
	}
ai:
	gi = m.G1
	if gi == 0 {
		goto aj
	}
	bs = aB
	N = bp
	O = bq
	A = br
ak:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(c == 8) != 0 {
		goto al
	}
	aC = bs
am:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(c == 9) != 0 {
		goto an
	}
	aD = aC
ao:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(c == 10) != 0 {
		goto ap
	}
aq:
	gT = m.G1
	if gT == 0 {
		goto ar
	}
	P = aD
	Q = N
	R = O
	S = A
b:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(c == 11) != 0 {
		goto as
	}
at:
	gW = m.G1
	if gW == 0 {
		goto au
	}
	bu = P
	bv = Q
	bw = R
	bx = S
av:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(c == 12) != 0 {
		goto aw
	}
ax:
	gZ = m.G1
	if gZ == 0 {
		goto ay
	}
	cN = bu
	cO = bv
	cP = bw
	cQ = bx
az:
	g0 = m.G1
	if g0 == 0 {
		goto aA
	}
	by = cN
aB:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(c == 13) != 0 {
		goto aC
	}
aD:
	g4 = m.G1
	if g4 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	cX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	o = cW
	p = cX
	d = cY
	bz = c0
	aE = cZ
	goto p
a:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = i
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(T))) = e
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = g
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 20
	m.StepsLeft = b
	return 0
q:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c = c7
	goto r
s:
	V = bz
	goto t
u:
	if V != 0 {
		F = o
		b3 = p
		aS = V
		b4 = aE
		goto B
	}
	bA = 2
	da = *(*int32)(unsafe.Add(a, uint32(o<<(uint(bA)%32)+p-4)))
	db = m.G0
	bB = 16
	aF = db - bB
	m.G0 = aF
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bC
	dc = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	dd = Fn8587(m, dc)
	a = m.M
	b = m.StepsLeft
	m.G0 = aF + bB
	bD = base.B2i32(dd == 0)
	C = da
	W = bA
	goto v
w:
	df = m.G1
	bF = 0
	if base.B2i32(df == bF)|base.B2i32(c == bF) != 0 {
		goto aF
	}
	aL = W
aG:
	dQ = m.G1
	if dQ == 0 {
		goto aH
	}
	bT = o
	bU = C
aI:
	E = bT
	aa = bU
	ab = aL
	goto x
aF:
	aG = 0
	dg = m.G1
	if dg == 2 {
		goto aJ
	}
	t = C
	bH = aG
aK:
	dn = m.G1
	if dn == 2 {
		goto aL
	}
	aH = aG
aM:
	du = m.G1
	if du == 0 {
		goto aN
	}
	X = bH
	bJ = aG
aO:
	dv = m.G1
	if dv == 0 {
		goto aP
	}
	Y = X
aQ:
	dw = m.G1
	bK = 0
	if base.B2i32(dw == bK)|base.B2i32(aH == bK) != 0 {
		goto aR
	}
	aI = t
aS:
	dz = m.G1
	if dz == 0 {
		goto aT
	}
	D = aI
	bL = Y
aU:
	dA = m.G1
	if dA == 0 {
		goto aV
	}
	aJ = bL
aW:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aH == 1) != 0 {
		goto aX
	}
	bN = D
aY:
	dF = m.G1
	if dF == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dP = m.G1
	if dP == 1 {
		e = o
		f = p
		g = C
		h = W
		i = 0
		goto a
	}
	aL = aK
	goto aG
aJ:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(bG)))
	dm = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	t = dl
	bH = dm
	goto aK
i:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bQ
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bO
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bP
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	aK = 0
	goto c
aL:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aH = dt
	goto aM
aN:
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	X = bI
	bJ = bI & 32768
	goto aO
aP:
	if bJ != 0 {
		D = t
		bL = X
		goto aU
	}
	Y = int32(uint32(X)>>16) & 15
	goto aQ
aR:
	m.StepsLeft = b - 1
	dx = Fn4745(m, t, Y)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bO = t
		bP = Y
		bQ = 0
		goto i
	}
	aI = dx
	goto aS
aT:
	aK = aI
	goto c
aV:
	dB = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aJ = dB
	goto aW
aX:
	m.StepsLeft = b - 1
	dD = Fn4745(m, D, aJ)
	a = m.M
	b = m.StepsLeft
	bM = 1
	dE = m.G1
	if dE == bM {
		bO = D
		bP = aJ
		bQ = bM
		goto i
	}
	bN = dD
	goto aY
aZ:
	aK = bN
	goto c
aH:
	Z = o - 1
	bS = base.B2i32(Z == 0)
	if Z == 0 {
		aT = Z
		aU = p
		aV = bS
		aW = aL
		goto E
	}
	bT = Z
	bU = bS
	goto aI
y:
	aM = 0
	dS = m.G1
	if dS == 2 {
		goto a0
	}
	q = E
	ad = p
	bV = aM
	aN = aM
a1:
	d1 = m.G1
	if d1 == 2 {
		goto a2
	}
	aO = aM
a3:
	d8 = m.G1
	if d8 == 0 {
		goto a4
	}
	ae = bV
a5:
	ea = m.G1
	bW = 0
	if base.B2i32(ea == bW)|base.B2i32(aO == bW) != 0 {
		goto a6
	}
	n = ae
a7:
	ed = m.G1
	if ed != 0 {
		goto a8
	}
	aP = base.B2i32(q <= 0)
a9:
	ee = m.G1
	if ee == 0 {
		goto ba
	}
bb:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(aO == 1) != 0 {
		goto bc
	}
bd:
	eh = m.G1
	if eh == 0 {
		goto be
	}
d:
	ei = m.G1
	if ei == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b2 = 1
	es = m.G1
	if es == b2 {
		e = E
		f = p
		g = aa
		h = ab
		i = b2
		goto a
	}
	aR = aQ
	goto z
a0:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 16
	dW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	dY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	q = dX
	ad = d0
	bV = dY
	aN = dZ
	goto a1
j:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = b1
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(af))) = q
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 16
	aQ = 0
	goto e
a2:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	aO = d7
	goto a3
a4:
	d9 = *(*int32)(unsafe.Add(a, _consts[14]))
	ae = d9
	goto a5
a6:
	m.StepsLeft = b - 1
	eb = Fn3063(m, ae, q)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bZ = ae
		b0 = aN
		b1 = 0
		goto j
	}
	n = eb
	goto a7
a8:
	aP = aN
	goto a9
ba:
	if aP != 0 {
		goto d
	}
	if ad == 0 {
		goto d
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3067(m, n, 0, q, ad, n)
	a = m.M
	b = m.StepsLeft
	bX = 1
	eg = m.G1
	if eg == bX {
		bZ = n
		b0 = aP
		b1 = bX
		goto j
	}
	goto bd
be:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if bY&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(n+12))) = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bY&-4161537 | q<<15
	aQ = n
	goto e
bf:
	aQ = n
	goto e
C:
	b5 = 2
	b6 = base.B2i32(F < 0)
	if F < 0 {
		aB = F
		bp = b6
		bq = aS
		br = b5
		goto ag
	}
	b7 = b6
	b8 = b5
	goto D
F:
	u = 0
	ew = m.G1
	if ew == 2 {
		goto bg
	}
	b9 = u
	ca = u
	cb = u
	aX = u
	ag = u
bh:
	eG = m.G1
	if eG == 2 {
		goto bi
	}
	ah = u
bj:
	eN = m.G1
	if eN == 0 {
		goto bk
	}
	H = b9
	ai = ca
	aj = cb
bl:
	eR = m.G1
	if ai != 0 {
		goto bm
	}
	cd = 1
bn:
	if cd != 0 {
		goto bo
	}
	ak = H
bp:
	eW = m.G1
	if eW == 0 {
		goto bq
	}
	al = ai
br:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(ah == 1) != 0 {
		goto bs
	}
	I = ak
bt:
	e0 = m.G1
	if e0 == 0 {
		goto bu
	}
	aZ = al
	a0 = ag
bv:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(ah == 2) != 0 {
		goto bw
	}
	cj = aX
bx:
	e4 = m.G1
	if e4 == 0 {
		goto by
	}
bz:
	ck = I
bA:
	e5 = m.G1
	if e5 == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ff = m.G1
	if ff == 1 {
		e = aT
		f = aU
		g = aV
		h = aW
		i = 2
		goto a
	}
	cm = cl
	goto G
bg:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 20
	eA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	eC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(G)+16))
	b9 = eB
	ca = eC
	cb = eD
	aX = eF
	ag = eE
	goto bh
f:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = a4
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aX
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 20
	cl = 0
	goto k
bi:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	ah = eM
	goto bj
bk:
	eO = m.G0
	cc = eO - 16
	m.G0 = cc
	eP = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	eQ = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	H = eP
	ai = base.B2i32(eQ == 0)
	aj = cc
	goto bl
bm:
	cd = eR
	goto bn
bo:
	eS = m.G1
	ce = 0
	if base.B2i32(eS == ce)|base.B2i32(ah == ce) != 0 {
		goto bC
	}
	aY = H
bD:
	eV = m.G1
	if eV == 0 {
		ck = aY
		goto bA
	}
	ak = aY
	goto bp
bC:
	m.StepsLeft = b - 1
	eT = Fn4463(m, H, 8199, 24)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		a1 = H
		a2 = ai
		a3 = ag
		a4 = 0
		goto f
	}
	aY = eT
	goto bD
bq:
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cf
	al = cf
	goto br
bs:
	m.StepsLeft = b - 1
	eY = Fn4462(m, al, ak, 7, 24)
	a = m.M
	b = m.StepsLeft
	cg = 1
	eZ = m.G1
	if eZ == cg {
		a1 = ak
		a2 = al
		a3 = ag
		a4 = cg
		goto f
	}
	I = eY
	goto bt
bu:
	ch = I + 20
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = I + 12
	*(*int64)(unsafe.Add(a, uint32(ci))) = 0
	aZ = ch
	a0 = ci
	goto bv
bw:
	m.StepsLeft = b - 1
	e2 = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		a1 = I
		a2 = aZ
		a3 = a0
		a4 = 2
		goto f
	}
	cj = e2
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cj
	goto bz
bB:
	m.G0 = aj + 16
	cl = ck
	goto k
H:
	if l != 2 {
		goto bE
	}
bF:
	fi = base.B2i32(d == 0)
	if d == 0 {
		P = fi
		Q = j
		R = v
		S = l
		goto b
	}
	cp = d & 3
	if cp != 0 {
		P = cp
		Q = j
		R = v
		S = l
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am&2048 != 0 {
		P = am
		Q = j
		R = v
		S = l
		goto b
	}
	an = am
	K = base.B2i32(am&16415 != 16389)
	goto I
bE:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if co&32768 == 0 {
		goto bG
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l+28)))
	a5 = fh
bH:
	if a5 != 0 {
		bs = a5
		N = j
		O = v
		A = l
		goto ak
	}
	goto bF
bG:
	a5 = int32(uint32(co)>>16) & 15
	goto bH
J:
	cq = fj
	goto K
L:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(c == 3) != 0 {
		goto bI
	}
bJ:
	fm = m.G1
	if fm != 0 {
		goto bK
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	cr = fn
bL:
	ao = cr
	goto M
bI:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		e = an
		f = j
		g = K
		h = l
		i = 3
		goto a
	}
	goto bJ
bK:
	cr = an
	goto bL
N:
	fp = base.B2i32(ao&31 != 12)
	if ao&31 != 12 {
		bu = fp
		bv = j
		bw = K
		bx = l
		goto av
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ct = cs & -2
	a6 = ct
	r = ct
	w = cs
	goto O
P:
	ap = a6
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 17966836 {
		cu = ap
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if a7 != 0 {
		ap = a7
		goto bM
	}
	a8 = a7
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4019(m, r, 17966836)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		e = a8
		f = j
		g = r
		h = w
		i = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cv = d + 20
	if w&1 == 0 {
		goto bN
	}
	aq = cv
bO:
	if aq == 0 {
		cN = aq
		cO = j
		cP = r
		cQ = w
		goto az
	}
	ar = aq
	goto W
bN:
	fv = *(*int32)(unsafe.Add(a, uint32(cv)))
	aq = fv
	goto bO
X:
	x = 0
	fx = m.G1
	if fx == 2 {
		goto bP
	}
	k = j
	cw = x
	cx = x
	as = x
	a9 = x
	at = x
bQ:
	fI = m.G1
	if fI == 2 {
		goto bR
	}
	ba = x
bS:
	fP = m.G1
	if fP != 0 {
		goto bT
	}
	bb = base.B2i32(k == 0)
bU:
	fQ = m.G1
	if fQ == 0 {
		goto bV
	}
	au = bb
	bc = cx
bW:
	fR = m.G1
	if fR == 0 {
		goto bX
	}
	L = au
	av = bc
	aw = as
	ax = a9
	ay = at
bY:
	fT = m.G1
	cB = 0
	if base.B2i32(fT == cB)|base.B2i32(ba == cB) != 0 {
		goto bZ
	}
	bg = av
b0:
	fW = m.G1
	if fW == 0 {
		goto b1
	}
b2:
	bh = L
	bi = bg
	bj = aw
	bk = ax
	bl = ay
l:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(ba == 1) != 0 {
		goto b3
	}
	cD = k
b4:
	az = cD
g:
	f0 = m.G1
	if f0 == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ga = m.G1
	if ga == 1 {
		e = ar
		f = j
		g = r
		h = w
		i = 5
		goto a
	}
	s = cK
	goto Y
bP:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 24
	fB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(y)))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	k = fC
	cw = fD
	cx = fH
	as = fE
	a9 = fF
	at = fG
	goto bQ
n:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = cJ
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cH
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = cI
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 24
	cK = 0
	goto m
bR:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	ba = fO
	goto bS
bT:
	bb = cw
	goto bU
bV:
	if bb != 0 {
		az = k
		goto g
	}
	if k&3 != 0 {
		az = k
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	cz = cy & 2048
	if cz != 0 {
		az = k
		goto g
	}
	au = cy & 16789504
	bc = cz
	goto bW
bX:
	if au != 0 {
		bh = au
		bi = bc
		bj = as
		bk = a9
		bl = at
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k+12)))
	be = k + 16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf <= bd {
		bh = bd
		bi = bf
		bj = as
		bk = be
		bl = at
		goto l
	}
	cA = k + 20
	fS = *(*int32)(unsafe.Add(a, uint32(cA)))
	L = bd
	av = bf
	aw = fS
	ax = be
	ay = cA
	goto bY
bZ:
	m.StepsLeft = b - 1
	fU = Fn4613(m, aw, L, 4, av)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		cE = L
		cF = av
		cG = aw
		cH = ax
		cI = ay
		cJ = 0
		goto n
	}
	bg = fU
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(ax))) = L
	*(*int32)(unsafe.Add(a, uint32(ay))) = bg
	goto b2
b3:
	m.StepsLeft = b - 1
	fY = Fn6077(m, k)
	a = m.M
	b = m.StepsLeft
	cC = 1
	fZ = m.G1
	if fZ == cC {
		cE = bh
		cF = bi
		cG = bj
		cH = bk
		cI = bl
		cJ = cC
		goto n
	}
	cD = fY
	goto b4
b5:
	cK = az
	goto m
Z:
	*(*int32)(unsafe.Add(a, uint32(ar))) = s
	aA = base.B2i32(s == 0)
	goto aa
ab:
	if aA != 0 {
		bo = aA
		goto h
	}
	bm = s & 3
	if bm != 0 {
		bo = bm
		goto h
	}
	bn = bm
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4467(m, d, s)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		e = bn
		f = j
		g = r
		h = s
		i = 6
		goto a
	}
	goto ae
af:
	m.StepsLeft = b
	return d
ah:
	m.StepsLeft = b - 1
	Fn8601(m, aB, 0, -1)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		e = aB
		f = bp
		g = bq
		h = br
		i = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	gk = Fn4785(m, A)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		e = bs
		f = N
		g = O
		h = A
		i = 8
		goto a
	}
	aC = gk
	goto am
an:
	m.StepsLeft = b - 1
	gn = Fn3476(m, 16837158, aC)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		e = aC
		f = N
		g = O
		h = A
		i = 9
		goto a
	}
	aD = gn
	goto ao
ap:
	gr = m.G1
	if gr == 2 {
		goto b6
	}
	bt = aD
b7:
	gy = m.G1
	gz = m.G1
	if gz == 2 {
		goto b8
	}
	cL = 0
b9:
	if base.B2i32(gy == 0)|base.B2i32(cL == 0) != 0 {
		goto ca
	}
cb:
	gH = m.G1
	if gH == 0 {
		goto cc
	}
cd:
	gS = m.G1
	if gS == 1 {
		e = aD
		f = N
		g = O
		h = A
		i = 10
		goto a
	}
	goto aq
b6:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bt = gx
	goto b7
ce:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	cM = 4
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + cM
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = bt
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + cM
	goto cd
b8:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	cL = gF
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn4134(m, bt, 6, 10)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto ce
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		e = P
		f = Q
		g = R
		h = S
		i = 11
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16797160)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		e = bu
		f = bv
		g = bw
		h = bx
		i = 12
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	g1 = *(*int32)(unsafe.Add(a, _consts[7]))
	by = g1
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3993(m, by, 16797148, 0)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		e = by
		f = cO
		g = cP
		h = cQ
		i = 13
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, b4, b5, b6, b7, b8, r, b9, ca, cb, cc, cd, ce, cf, v, w int32
	var s, ar, x, y, as, cg, ch, ci, cj, ck, cl, cm, z, cn, a3, A int32
	var co, cp, cq, cr, cs, a4, ct, cu, a5, a6, cv, cw, cx, cy, cz, cA int32
	var cB, a7, cC, cD, at, Y, cE, cF, a8, a9, ba, Z, au, bb, bc, cG int32
	var av, bd, cH, be, aw, ax, cI, bf, bg, cJ, cK, aa, cL, cM, cN, cO int32
	var cP, cQ, cR, bh, cS, cT, cU, bi, cV, B, cW, I, cX, cY, bj, ab int32
	var ay, cZ, bk, bl, bm, bn, h, bo, i, C, c0, bp, bq, c1, c, J int32
	var j, D, c2, br, d, bs, k, c3, f, bt, bu, bv, bw, E, F, t int32
	var G, bx, c4, ac, az, aA, aB, aC, c5, c6, by, c7, bz, K, l, n int32
	var g, o, e, c8, aD, aE, bA, ad, c9, bB, aF, da, db, dc, bC, ae int32
	var af, ag, L, ah, ai, aj, dd, de, df, dg, dh, di, bD, dj, dk, aG int32
	var N, dl, dm, dn, do, dp, dq, dr, ak, ds, bE, dt, bF, aH, du, dv int32
	var dw, dx, dy, bG, dz, dA, al, bH, dB, dC, dD, dE, dF, dG, dH, bI int32
	var dI, dJ, aI, dK, bJ, dL, dM, bK, dN, dO, dP, dQ, dR, dS, dT, bL int32
	var dU, dV, dW, bM, dX, aJ, dY, p, dZ, d0, am, d1, bN, d2, d3, d4 int32
	var d5, d6, bO, d7, d8, an, bP, d9, ea, eb, ec, ed, ee, ef, bQ, eg int32
	var eh, aK, ei, bR, ej, ek, bS, el, em, en, eo, ep, eq, er, bT, es int32
	var et, eu, bU, bV, ev, ao, ew, bW, ex, ey, ez, eA, eB, aL, eC, eD int32
	var eE, O, aM, bX, eF, eG, eH, eI, eJ, eK, eL, aN, eM, eN, H, aO int32
	var aP, eO, bY, eP, eQ, aQ, eR, aR, eS, eT, aS, eU, bZ, eV, eW, eX int32
	var b0, b1, eY, eZ, e0, e1, e2, e3, aT, e4, e5, e6, e7, e8, e9, fa int32
	var aU, aV, aW, fb, fc, fd, fe, ff, fg, b2, fh, fi, fj, aX, fk, aY int32
	var fl, P, ap, aq, aZ, a0, a1, a2, fm, fn, fo, b3, fp, Q, R, S int32
	var T, U, V, W, X, fq, fr, fs, ft, fu, fv, u, fw, fx, fy int32
	q = 0
	b4 = m.G1
	if b4 == 2 {
		goto q
	}
	v = l0
	w = l1
	s = l2
	ar = q
	x = q
	y = q
	as = q
r:
	cg = m.G1
	if cg == 2 {
		goto s
	}
	z = q
t:
	cn = m.G1
	a3 = 0
	if base.B2i32(cn == a3)|base.B2i32(z == a3) != 0 {
		goto u
	}
	B = as
v:
	cW = m.G1
	if cW != 0 {
		goto w
	}
	I = base.B2i32(0 < v)
x:
	cX = m.G1
	if cX == 0 {
		goto y
	}
	ab = v
	ay = I
z:
	cZ = m.G1
	if cZ == 0 {
		goto A
	}
	bk = y
B:
	bl = ab
	bm = w
	bn = s
	h = ay
	bo = x
	i = bk
	C = B
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto D
	}
	c = bl
	J = bm
	j = bn
	D = bo
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	ac = c
	az = J
	aA = j
	aB = D
	aC = i
G:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(z == 1) != 0 {
		goto H
	}
	bz = h
I:
	K = ac
	l = az
	n = aA
	g = bz
	o = aB
	e = aC
c:
	c8 = m.G1
	if c8 == 0 {
		goto J
	}
	bA = K
	ad = C
K:
	c9 = m.G1
	if c9 == 0 {
		goto L
	}
	aF = bA
M:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(z == 2) != 0 {
		goto N
	}
	bC = g
O:
	ae = aF
	af = l
	ag = n
	L = bC
	ah = o
	ai = e
	aj = ad
h:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(z == 3) != 0 {
		goto P
	}
	aY = ae
Q:
	fl = m.G1
	if fl == 0 {
		goto R
	}
	P = aY
	ap = af
	aq = ag
	aZ = L
	a0 = ah
	a1 = ai
	a2 = aj
i:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(z == 4) != 0 {
		goto S
	}
	b3 = P
T:
	fp = m.G1
	if fp == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 28
	b8 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	v = b9
	w = cf
	s = ca
	ar = cb
	x = cc
	y = cd
	as = ce
	goto r
b:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = X
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = W
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 28
	m.StepsLeft = b
	return 0
s:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	z = cm
	goto t
u:
	A = 0
	co = m.G1
	if co == 2 {
		goto V
	}
	a5 = A
	a6 = A
W:
	cv = m.G1
	if cv == 2 {
		goto X
	}
	a7 = A
Y:
	cC = m.G1
	if cC == 0 {
		goto Z
	}
	ba = A
	Z = a5
	au = a6
	bb = A
	bc = A
aa:
	cG = m.G1
	if cG == 0 {
		goto ab
	}
	ax = Z
ac:
	cI = m.G1
	bf = 0
	if base.B2i32(cI == bf)|base.B2i32(a7 == bf) != 0 {
		goto ad
	}
ae:
	cK = m.G1
	if cK == 0 {
		goto af
	}
	aa = ax
e:
	cL = m.G1
	if cL == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cV = m.G1
	if cV == 1 {
		Q = v
		R = w
		S = s
		T = ar
		U = x
		V = y
		W = as
		X = 0
		goto b
	}
	B = bi
	goto v
V:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(a4)))
	cu = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	a5 = cu
	a6 = ct
	goto W
ah:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bg
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = au
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ax
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	bi = 0
	goto j
X:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	a7 = cB
	goto Y
Z:
	cD = m.G0
	at = cD - 16
	m.G0 = at
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = Y
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	cF = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	a8 = cE + cF<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	ba = a9
	Z = 0
	au = at
	bb = a8
	bc = base.B2i32(uint32(a8) <= uint32(a9))
	goto aa
ab:
	if bc != 0 {
		aa = Z
		goto e
	}
	av = ba
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(av+16)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cH&128 == 0 {
		goto aj
	}
	be = av + 28
	if uint32(be) < uint32(bb) {
		av = be
		goto ai
	}
	aa = Z
	goto e
aj:
	m.StepsLeft = b - 1
	aw = Fn8607(m, bd)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		aa = aw
		goto e
	}
	ax = aw
	goto ac
ad:
	bg = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16882559, bg)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto ah
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.G0 = au + 16
	bi = aa
	goto j
w:
	I = ar
	goto x
y:
	if I != 0 {
		P = v
		ap = w
		aq = s
		aZ = I
		a0 = x
		a1 = y
		a2 = B
		goto i
	}
	cY = *(*int32)(unsafe.Add(a, _consts[50]))
	if cY != s {
		P = v
		ap = w
		aq = s
		aZ = I
		a0 = x
		a1 = y
		a2 = B
		goto i
	}
	bj = 0
	ab = base.B2i32(B == bj)
	ay = bj
	goto z
A:
	if ab != 0 {
		ae = ab
		af = w
		ag = s
		L = ay
		ah = x
		ai = y
		aj = B
		goto h
	}
	bk = 0
	goto B
D:
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	bq = C + 8
	c1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	c = c1
	J = bp
	j = bq
	D = base.B2i32(bp&2097152 == 0)
	goto E
F:
	if D == 0 {
		goto ak
	}
	bt = J & 524288
	if bt != 0 {
		K = c
		l = bt
		n = j
		g = h
		o = D
		e = i
		goto c
	}
	bu = base.B2i32(c != 2)
	if c != 2 {
		E = c
		F = bu
		t = j
		G = D
		goto a
	}
	K = c
	l = bu
	n = j
	g = h
	o = D
	e = i
	goto c
a:
	if i != 0 {
		goto al
	}
	bx = E
am:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	ac = c4
	az = F
	aA = t
	aB = G
	aC = bx
	goto G
k:
	switch f {
	case 0:
		E = k
		F = f
		t = 18725124
		G = d
		goto a
	default:
	case 2:
		goto an
	case 6:
		goto ao
	}
	bv = f & 1
	if bv != 0 {
		goto ap
	}
	bw = 18726620
aq:
	E = k
	F = bv
	t = bw
	G = d
	goto a
ak:
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	d = c + 4
d:
	bs = J & 524288
	if bs != 0 {
		K = bs
		l = J
		n = j
		g = h
		o = d
		e = i
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	c3 = base.B2i32(k == 2)
	if k == 2 {
		K = k
		l = c3
		n = j
		g = h
		o = d
		e = i
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	E = k
	F = f
	t = f + 4
	G = d
	goto a
l:
	switch c {
	case 0:
		d = 18725124
		goto d
	default:
	case 2:
		goto ar
	case 6:
		goto as
	}
	if c&1 != 0 {
		goto at
	}
	br = 18726620
au:
	d = br
	goto d
as:
	d = 18725120
	goto d
ar:
	d = 18725116
	goto d
at:
	br = 18725052
	goto au
ao:
	E = k
	F = f
	t = 18725120
	G = d
	goto a
an:
	E = k
	F = f
	t = 18725116
	G = d
	goto a
ap:
	bw = 18725052
	goto aq
al:
	bx = i
	goto am
H:
	m.StepsLeft = b - 1
	c6 = Fn8549(m, ac, h)
	a = m.M
	b = m.StepsLeft
	by = 1
	c7 = m.G1
	if c7 == by {
		Q = ac
		R = az
		S = aA
		T = h
		U = aB
		V = aC
		W = C
		X = by
		goto b
	}
	bz = c6
	goto I
J:
	aD = C + 12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != 0 {
		bl = aD
		bm = l
		bn = n
		h = g
		bo = o
		i = e
		C = aE
		goto C
	}
	bA = aD
	ad = aE
	goto K
L:
	bB = base.B2i32(e == 0)
	if e == 0 {
		ae = bB
		af = l
		ag = n
		L = g
		ah = o
		ai = e
		aj = ad
		goto h
	}
	aF = bB
	goto M
N:
	m.StepsLeft = b - 1
	db = Fn8551(m, e, g)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		Q = aF
		R = l
		S = n
		T = g
		U = o
		V = e
		W = ad
		X = 2
		goto b
	}
	bC = db
	goto O
P:
	de = m.G1
	if de == 2 {
		goto av
	}
	aG = q
	N = L
aw:
	dl = m.G1
	if dl == 2 {
		goto ax
	}
	ak = q
ay:
	ds = m.G1
	if N != 0 {
		goto az
	}
	bE = 1
aA:
	if bE != 0 {
		goto aB
	}
	p = N
aC:
	dZ = m.G1
	if dZ == 0 {
		goto aD
	}
	am = aG
aE:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(ak == 1) != 0 {
		goto aF
	}
	ao = am
aG:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(ak == 2) != 0 {
		goto aH
	}
aI:
	e8 = m.G1
	if e8 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fk = m.G1
	if fk == 1 {
		Q = ae
		R = af
		S = ag
		T = L
		U = ah
		V = ai
		W = aj
		X = 3
		goto b
	}
	aY = aX
	goto Q
av:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bD)))
	dk = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	aG = dk
	N = dj
	goto aw
g:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = aW
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aV
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = aU
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 8
	aX = 0
	goto f
ax:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ak = dr
	goto ay
az:
	bE = ds
	goto aA
aB:
	dt = m.G1
	bF = 0
	if base.B2i32(dt == bF)|base.B2i32(ak == bF) != 0 {
		goto aK
	}
	aJ = N
aL:
	dY = m.G1
	if dY == 0 {
		aX = aJ
		goto f
	}
	p = aJ
	goto aC
aK:
	aH = 0
	du = m.G1
	if du == 2 {
		goto aM
	}
	al = aH
	bH = aH
aN:
	dB = m.G1
	if dB == 2 {
		goto aO
	}
	bI = aH
aP:
	dI = m.G1
	if dI == 0 {
		goto aQ
	}
	aI = bH
aR:
	dK = m.G1
	bJ = 0
	if base.B2i32(dK == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aS
	}
	bK = al
aT:
	dN = m.G1
	if dN == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dX = m.G1
	if dX == 1 {
		aU = aG
		aV = N
		aW = 0
		goto g
	}
	aJ = bM
	goto aL
aM:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bG)))
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	al = dz
	bH = dA
	goto aN
aV:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = al
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aI
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 8
	bM = 0
	goto m
aO:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bI = dH
	goto aP
aQ:
	dJ = *(*int32)(unsafe.Add(a, _consts[14]))
	aI = dJ
	goto aR
aS:
	m.StepsLeft = b - 1
	dL = Fn3063(m, aI, al)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aV
	}
	bK = dL
	goto aT
aU:
	bM = bK
	goto m
aD:
	d0 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	am = d0
	goto aE
aF:
	bN = 0
	d2 = m.G1
	if d2 == 2 {
		goto aW
	}
	an = am
	bP = bN
aX:
	d9 = m.G1
	if d9 == 2 {
		goto aY
	}
	bQ = bN
aZ:
	eg = m.G1
	if eg == 0 {
		goto a0
	}
	aK = bP
a1:
	ei = m.G1
	bR = 0
	if base.B2i32(ei == bR)|base.B2i32(bQ == bR) != 0 {
		goto a2
	}
	bS = an
a3:
	el = m.G1
	if el == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bV = 1
	ev = m.G1
	if ev == bV {
		aU = am
		aV = p
		aW = bV
		goto g
	}
	ao = bU
	goto aG
aW:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 8
	d6 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bO)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	an = d7
	bP = d8
	goto aX
a5:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = 0
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = an
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = aK
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 8
	bU = 0
	goto n
aY:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bQ = ef
	goto aZ
a0:
	eh = *(*int32)(unsafe.Add(a, _consts[14]))
	aK = eh
	goto a1
a2:
	m.StepsLeft = b - 1
	ej = Fn3063(m, aK, an)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto a5
	}
	bS = ej
	goto a3
a4:
	bU = bS
	goto n
aH:
	bW = 0
	ex = m.G1
	if ex == 2 {
		goto a6
	}
	O = p
	aM = 4680
	bX = bW
a7:
	eF = m.G1
	if eF == 2 {
		goto a8
	}
	aN = bW
a9:
	eM = m.G1
	if eM == 0 {
		goto ba
	}
	aO = aM
	aP = bX
bb:
	eO = m.G1
	bY = 0
	if base.B2i32(eO == bY)|base.B2i32(aN == bY) != 0 {
		goto bc
	}
	aQ = O
bd:
	eR = m.G1
	if eR != 0 {
		goto be
	}
	aR = base.B2i32(aQ == 0)
bf:
	eS = m.G1
	if eS == 0 {
		goto bg
	}
	aS = aR
bh:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aN == 1) != 0 {
		goto bi
	}
bj:
	eW = m.G1
	if eW == 0 {
		goto bk
	}
bl:
	eX = m.G1
	if eX == 0 {
		goto bm
	}
o:
	e7 = m.G1
	if e7 == 1 {
		aU = ao
		aV = p
		aW = 2
		goto g
	}
	goto aI
a6:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	eD = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	O = eC
	aM = eD
	bX = eE
	goto a7
p:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = b1
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = b0
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aP
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	goto o
a8:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aN = eL
	goto a9
ba:
	eN = m.G0
	H = eN - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = O
	aO = H + 4
	aP = H
	goto bb
bc:
	m.StepsLeft = b - 1
	eP = Fn7482(m, O, 2616, aO)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		b0 = O
		b1 = 0
		goto p
	}
	aQ = eP
	goto bd
be:
	aR = aQ
	goto bf
bg:
	if aR != 0 {
		goto bl
	}
	eT = *(*int32)(unsafe.Add(a, _consts[11]))
	aS = eT
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn3993(m, aS, 16841846, 0)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	eV = m.G1
	if eV == bZ {
		b0 = aS
		b1 = bZ
		goto p
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.G0 = aP + 16
	goto o
aJ:
	e9 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if !(5 <= uint32(fa)) {
	}
	m.StepsLeft = b - 1
	Fn4615(m, e9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, p)
	a = m.M
	b = m.StepsLeft
	aX = ao
	goto f
R:
	m.StepsLeft = b
	return aY
S:
	m.StepsLeft = b - 1
	fn = Fn8553(m, P, ap, aq)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		Q = P
		R = ap
		S = aq
		T = aZ
		U = a0
		V = a1
		W = a2
		X = 4
		goto b
	}
	b3 = fn
	goto T
U:
	m.StepsLeft = b
	return b3
}
func Fn4254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bR, bS, bT, bU, bV, z, bW, bX, bY, bZ, b0, aU, aV, P, n, v int32
	var b1, b2, b3, b4, b5, b6, b7, e, b8, b9, am, c, Q, ca, aW, cb int32
	var cc, R, cd, ce, A, cf, aX, cg, ch, aY, ci, an, cj, B, ck, cl int32
	var ao, w, S, cm, cn, C, co, ap, cp, cq, cr, cs, ct, aq, cu, cv int32
	var cw, T, U, D, cx, cy, cz, cA, cB, cC, cD, o, cE, aZ, ar, cF int32
	var cG, V, cH, cI, a0, cJ, d, cK, cL, E, cM, a1, cN, cO, cP, a2 int32
	var x, cQ, cR, as, cS, a3, a4, W, cT, cU, cV, X, cW, F, at, cX int32
	var cY, cZ, G, c0, c1, au, c2, c3, c4, av, c5, a5, a6, a7, c6, c7 int32
	var c8, a8, Y, c9, p, q, r, s, da, db, dc, dd, de, df, aw, dg int32
	var dh, di, a9, dj, Z, dk, dl, dm, dn, l, aa, do, ax, dp, dq, dr int32
	var ds, dt, ab, du, dv, dw, dx, y, ac, ba, bb, dy, dz, dA, dB, dC int32
	var dD, dE, ay, dF, dG, bc, H, t, dH, dI, bd, dJ, dK, be, ad, dL int32
	var bf, dM, dN, az, aA, dO, bg, dP, dQ, bh, bi, bj, bk, dR, dS, dT int32
	var dU, dV, dW, ae, dX, dY, dZ, bl, d0, aB, d1, d2, u, af, d3, d4 int32
	var I, d5, bm, d6, bn, d7, d8, d9, ea, eb, bo, ec, ed, J, bp, ee int32
	var ef, eg, eh, ei, ej, ek, bq, el, em, aC, en, br, eo, ep, bs, eq int32
	var er, es, et, eu, ev, ew, bt, ex, ey, ez, bu, eA, aD, eB, f, eC int32
	var eD, eE, bv, eF, eG, eH, aE, bw, K, eI, bx, eJ, eK, eL, eM, eN int32
	var by, eO, eP, ag, bz, eQ, aF, eR, eS, eT, eU, eV, eW, eX, eY, bA int32
	var eZ, e0, aG, e1, bB, e2, e3, aH, e4, e5, e6, e7, e8, e9, bC, fa int32
	var fb, fc, bD, fd, ah, fe, bE, L, ff, fg, fh, aI, fi, bF, N, bG int32
	var fj, bH, bI, fk, fl, bJ, aJ, ai, fm, fn, fo, bK, bL, aK, bM, fp int32
	var aL, fq, aM, fr, aj, aN, fs, ft, fu, fv, fw, fx, aO, fy, fz, fA int32
	var ak, aP, aQ, fB, fC, fD, fE, fF, fG, fH, aR, fI, bN, fJ, fK, aS int32
	var fL, bO, fM, fN, bP, bQ, fO, fP, fQ, fR, fS, fT, aT, fU, fV, fW int32
	var fX, fY, al, fZ, g, h, i, j, k, f0, f1, f2, f3, f4, f5, O int32
	var f6, f7, f8 int32
	bR = m.G1
	if bR == 2 {
		goto o
	}
	aU = l0
	aV = l1
	P = l2
	n = l3
	v = l4
p:
	b1 = m.G1
	if b1 == 2 {
		goto q
	}
	e = 0
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	c = aU
	Q = aV
t:
	ca = m.G1
	aW = 0
	if base.B2i32(ca == aW)|base.B2i32(e == aW) != 0 {
		goto u
	}
	R = Q
v:
	cd = m.G1
	if cd == 0 {
		goto w
	}
	A = P
x:
	cf = m.G1
	if A != 0 {
		goto y
	}
	aX = 1
z:
	if aX != 0 {
		goto A
	}
	B = A
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	w = R
	S = B
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	C = S
F:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	Z = w
H:
	dk = m.G1
	if dk == 0 {
		goto I
	}
J:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	dn = m.G1
	if dn == 0 {
		goto M
	}
	l = Z
	aa = C
e:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	aB = n
O:
	d1 = m.G1
	if d1 == 0 {
		goto P
	}
	u = aa
	af = aB
Q:
	d3 = m.G1
	if d3 == 0 {
		goto R
	}
	I = af
S:
	d5 = m.G1
	if I != 0 {
		goto T
	}
	bm = 1
U:
	if bm != 0 {
		goto V
	}
	f = u
W:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	eE = m.G1
	if eE == 0 {
		goto Z
	}
	K = I
aa:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	ah = f
ac:
	fe = m.G1
	if fe == 0 {
		goto ad
	}
	L = l
ae:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
	aI = ah
ag:
	fi = m.G1
	if fi == 0 {
		bL = L
		aK = aI
		bM = K
		goto ah
	}
	bF = L
	N = aI
	bG = K
ai:
	fj = m.G1
	if fj == 0 {
		goto aj
	}
	aJ = bF
	ai = bG
ak:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
	bK = N
am:
	bL = aJ
	aK = bK
	bM = ai
ah:
	fp = m.G1
	if fp == 0 {
		goto an
	}
	aL = bL
ao:
	fq = m.G1
	if fq == 0 {
		goto ap
	}
	aj = c
	aN = aK
aq:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(e == 10) != 0 {
		goto ar
	}
as:
	fY = m.G1
	if fY == 0 {
		goto at
	}
	al = aj
c:
	fZ = m.G1
	if fZ == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	bX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aU = bW
	aV = bX
	P = bY
	n = bZ
	v = b0
	goto p
a:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = k
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(O))) = g
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = v
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 20
	m.StepsLeft = b
	return 0
q:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	e = b7
	goto r
s:
	b9 = m.G0
	am = b9 - 32
	m.G0 = am
	c = am
	Q = am + 24
	goto t
u:
	m.StepsLeft = b - 1
	cb = Fn4251(m, P, Q)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		g = c
		h = Q
		i = P
		j = n
		k = 0
		goto a
	}
	R = cb
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	ce = *(*int32)(unsafe.Add(a, _consts[51]))
	A = ce
	goto x
y:
	aX = cf
	goto z
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 1) != 0 {
		goto av
	}
	an = A
aw:
	cj = m.G1
	if cj == 0 {
		goto ax
	}
ay:
	B = an
	goto B
av:
	m.StepsLeft = b - 1
	ch = Fn7939(m, 16800619, 7)
	a = m.M
	b = m.StepsLeft
	aY = 1
	ci = m.G1
	if ci == aY {
		g = c
		h = R
		i = A
		j = n
		k = aY
		goto a
	}
	an = ch
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[51])) = an
	goto ay
C:
	if B&1 != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	cl = Fn7945(m, B)
	a = m.M
	b = m.StepsLeft
	ao = cl
aA:
	w = base.B2i32(v == ao)
	S = ao
	goto D
az:
	ao = B<<8 | 14
	goto aA
E:
	if w != 0 {
		l = w
		aa = S
		goto e
	}
	switch v {
	case 0, 6:
		l = w
		aa = S
		goto e
	default:
	}
	cn = *(*int32)(unsafe.Add(a, _consts[7]))
	C = cn
	goto F
G:
	ap = 0
	cp = m.G1
	if cp == 2 {
		goto aB
	}
	T = v
	U = ap
	D = ap
aC:
	cx = m.G1
	if cx == 2 {
		goto aD
	}
	o = ap
aE:
	cE = m.G1
	aZ = 0
	if base.B2i32(cE == aZ)|base.B2i32(o == aZ) != 0 {
		goto aF
	}
	V = T
aG:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(o == 1) != 0 {
		goto aH
	}
	d = V
aI:
	cK = m.G1
	if cK == 0 {
		goto aJ
	}
	E = U
aK:
	cM = m.G1
	if E != 0 {
		goto aL
	}
	a1 = 1
aM:
	if a1 != 0 {
		goto aN
	}
	x = E
aO:
	cQ = m.G1
	if cQ == 0 {
		goto aP
	}
	as = D
aQ:
	cS = m.G1
	if cS|as == 0 {
		goto aR
	}
	W = as
aS:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(o == 3) != 0 {
		goto aT
	}
	X = x
aU:
	cW = m.G1
	if cW == 0 {
		goto aV
	}
	F = X
	at = W
aW:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(o == 4) != 0 {
		goto aX
	}
	G = at
aY:
	c0 = m.G1
	if c0 == 0 {
		goto aZ
	}
	au = F
a0:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(o == 5) != 0 {
		goto a1
	}
	av = au
a2:
	c5 = m.G1
	if av != 0 {
		goto a3
	}
	a5 = 1
a4:
	if a5 == 0 {
		Y = d
		goto d
	}
	a6 = av
	a7 = G
a5:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(o == 6) != 0 {
		goto a6
	}
	a8 = d
a7:
	Y = a8
d:
	c9 = m.G1
	if c9 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dj = m.G1
	if dj == 1 {
		g = c
		h = w
		i = C
		j = n
		k = 2
		goto a
	}
	Z = a9
	goto H
aB:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(aq)))
	cv = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	T = cu
	U = cw
	D = cv
	goto aC
b:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = s
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = p
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = r
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	a9 = 0
	goto f
aD:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	o = cD
	goto aE
aF:
	ar = 0
	m.StepsLeft = b - 1
	cF = Fn8712(m, T, 2865, ar, ar)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = T
		q = U
		r = D
		s = ar
		goto b
	}
	V = cF
	goto aG
aH:
	m.StepsLeft = b - 1
	cI = Fn7586(m, V)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cJ = m.G1
	if cJ == a0 {
		p = V
		q = U
		r = D
		s = a0
		goto b
	}
	d = cI
	goto aI
aJ:
	m.StepsLeft = b - 1
	cL = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	E = cL
	goto aK
aL:
	a1 = cM
	goto aM
aN:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(o == 2) != 0 {
		goto a9
	}
	a2 = E
ba:
	x = a2
	goto aO
a9:
	m.StepsLeft = b - 1
	cO = Fn3617(m)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		p = d
		q = E
		r = D
		s = 2
		goto b
	}
	a2 = cO
	goto ba
aP:
	cR = *(*int32)(unsafe.Add(a, uint32(x+12)))
	as = base.B2i32(cR != 1)
	goto aQ
aR:
	m.StepsLeft = b - 1
	a3 = Fn3565(m, x)
	a = m.M
	b = m.StepsLeft
	a4 = base.B2i32(a3 == 0)
	if a3 == 0 {
		F = x
		at = a4
		goto aW
	}
	W = a4
	goto aS
aT:
	m.StepsLeft = b - 1
	cU = Fn7542(m, d)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		p = d
		q = x
		r = W
		s = 3
		goto b
	}
	X = cU
	goto aU
aV:
	if X == 0 {
		a6 = X
		a7 = W
		goto a5
	}
	Y = d
	goto d
aX:
	m.StepsLeft = b - 1
	cY = Fn3570(m, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		p = d
		q = F
		r = at
		s = 4
		goto b
	}
	G = cY
	goto aY
aZ:
	c1 = base.B2i32(F == G)
	if F == G {
		Y = d
		goto d
	}
	au = c1
	goto a0
a1:
	m.StepsLeft = b - 1
	c3 = Fn7542(m, d)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		p = d
		q = au
		r = G
		s = 5
		goto b
	}
	av = c3
	goto a2
a3:
	a5 = c5
	goto a4
a6:
	m.StepsLeft = b - 1
	c7 = Fn7659(m, d)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		p = d
		q = a6
		r = a7
		s = 6
		goto b
	}
	a8 = c7
	goto a7
a8:
	a9 = Y
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, C, 16996316, c)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = c
		h = Z
		i = C
		j = n
		k = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ax = 0
	dp = m.G1
	if dp == 2 {
		goto bb
	}
	y = n
	ac = 16800619
	ba = ax
	bb = ax
bc:
	dy = m.G1
	if dy == 2 {
		goto bd
	}
	ay = ax
be:
	dF = m.G1
	if dF == 0 {
		goto bf
	}
	H = ba
	t = bb
bg:
	dH = m.G1
	if dH == 0 {
		goto bh
	}
	dI = m.G1
	bd = 0
	if base.B2i32(dI == bd)|base.B2i32(ay == bd) != 0 {
		goto bi
	}
bj:
	dK = m.G1
	if dK != 0 {
		goto bk
	}
	be = base.B2i32(y != 2)
bl:
	ad = be
g:
	dL = m.G1
	if dL == 0 {
		goto bm
	}
	bf = ad
bn:
	dM = m.G1
	if dM == 0 {
		goto bo
	}
	az = y
	aA = ac
bp:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ay == 1) != 0 {
		goto bq
	}
br:
	dQ = m.G1
	if dQ == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d0 = m.G1
	if d0 == 1 {
		g = c
		h = l
		i = aa
		j = n
		k = 4
		goto a
	}
	aB = bl
	goto O
bb:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(ab)))
	dv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = du
	ac = dv
	ba = dx
	bb = dw
	goto bc
i:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bk
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bh
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bj
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	bl = 0
	goto h
bd:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	ay = dE
	goto be
bf:
	dG = m.G0
	bc = dG - 32
	m.G0 = bc
	H = 1
	t = bc
	goto bg
bh:
	switch y {
	case 0:
		goto bt
	default:
	case 6:
		ad = H
		goto g
	}
	bf = H
	goto bn
bt:
	ad = 0
	goto g
bi:
	m.StepsLeft = b - 1
	Fn4006(m, 17977440, t)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bh = y
		bi = ac
		bj = H
		bk = 0
		goto i
	}
	goto bj
bk:
	be = H
	goto bl
bm:
	m.G0 = t + 32
	bl = ad
	goto h
bo:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = y
	dN = *(*int32)(unsafe.Add(a, _consts[7]))
	az = dN
	aA = t + 16
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn3993(m, az, 17977440, aA)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dP = m.G1
	if dP == bg {
		bh = az
		bi = aA
		bj = bf
		bk = bg
		goto i
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = d2
	af = base.B2i32(aB&-3 == 0)
	goto Q
R:
	if af != 0 {
		bF = l
		N = u
		bG = af
		goto ai
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = base.B2i32(d4 != u)
	goto S
T:
	bm = d5
	goto U
V:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(e == 5) != 0 {
		goto bu
	}
	aD = u
bv:
	eB = m.G1
	if eB == 0 {
		goto bw
	}
bx:
	f = aD
	goto W
bu:
	bn = 0
	d7 = m.G1
	if d7 == 2 {
		goto by
	}
	J = u
	bp = bn
bz:
	ee = m.G1
	if ee == 2 {
		goto bA
	}
	bq = bn
bB:
	el = m.G1
	if el == 0 {
		goto bC
	}
	aC = bp
bD:
	en = m.G1
	br = 0
	if base.B2i32(en == br)|base.B2i32(bq == br) != 0 {
		goto bE
	}
	bs = J
bF:
	eq = m.G1
	if eq == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eA = m.G1
	if eA == 1 {
		g = c
		h = l
		i = u
		j = I
		k = 5
		goto a
	}
	aD = bu
	goto bv
by:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 8
	eb = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(bo)))
	ed = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	J = ec
	bp = ed
	goto bz
bH:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = J
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aC
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 8
	bu = 0
	goto j
bA:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bq = ek
	goto bB
bC:
	m.StepsLeft = b - 1
	em = Fn6057(m, J)
	a = m.M
	b = m.StepsLeft
	aC = em
	goto bD
bE:
	m.StepsLeft = b - 1
	eo = Fn7557(m, aC, J)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto bH
	}
	bs = eo
	goto bF
bG:
	bu = bs
	goto j
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	goto bx
X:
	m.StepsLeft = b - 1
	Fn7564(m, f)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		g = c
		h = l
		i = f
		j = I
		k = 6
		goto a
	}
	goto Y
Z:
	if f == 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 0
k:
	bv = f + 16
	eF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eG&32 != 0 {
		goto bI
	}
	aE = bv
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	bw = aE + eF
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bw
	K = bw
	goto aa
bI:
	eH = *(*int32)(unsafe.Add(a, uint32(bv)))
	aE = eH
	goto bJ
ab:
	bx = 0
	eJ = m.G1
	if eJ == 2 {
		goto bK
	}
	ag = f
	bz = bx
bL:
	eQ = m.G1
	if eQ != 0 {
		goto bM
	}
	aF = 0
bN:
	eR = m.G1
	eS = m.G1
	if eS == 2 {
		goto bO
	}
	bA = bx
bP:
	if base.B2i32(eR == 0)|base.B2i32(bA == 0) != 0 {
		goto bQ
	}
	aG = ag
bR:
	e1 = m.G1
	if e1 == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fd = m.G1
	if fd == 1 {
		g = c
		h = l
		i = f
		j = K
		k = 7
		goto a
	}
	ah = bD
	goto ac
bT:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ag
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aF
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 8
	bD = 0
	goto l
bK:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 8
	eN = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(by)))
	eP = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ag = eO
	bz = eP
	goto bL
bM:
	aF = bz
	goto bN
bO:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	bA = eY
	goto bP
bQ:
	m.StepsLeft = b - 1
	eZ = Fn3568(m, ag)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bT
	}
	aG = eZ
	goto bR
bS:
	if aG < 0 {
		aH = aF
		goto m
	}
	bB = aG & 16777215
	e2 = *(*int32)(unsafe.Add(a, _consts[52]))
	if e2 <= bB {
		aH = 0
		goto m
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bB<<4)+uint32(_consts[53])))
	aH = e3
m:
	bD = aH
	goto l
ad:
	bE = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(bE)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(bE)
	L = c + 8
	goto ae
af:
	m.StepsLeft = b - 1
	fg = Fn8092(m, 2376, L, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		g = c
		h = L
		i = ah
		j = K
		k = 8
		goto a
	}
	aI = fg
	goto ag
aj:
	bH = N + 16
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	fk = base.B2i32(bI&32 == 0)
	if bI&32 == 0 {
		goto bU
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = fl
bV:
	aJ = fk
	ai = bJ
	goto ak
bU:
	bJ = bH
	goto bV
al:
	m.StepsLeft = b - 1
	fn = Fn8092(m, 2377, ai, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		g = c
		h = aJ
		i = N
		j = ai
		k = 9
		goto a
	}
	bK = fn
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	aL = base.B2i32(0 <= aK)
	goto ao
ap:
	if aL != 0 {
		al = c
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, _consts[54]))
	if v == 6 {
		goto bW
	}
bX:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aj = fr
	aN = aM
	goto aq
bW:
	if aM == 20 {
		al = c
		goto c
	}
	if aM == 55 {
		al = c
		goto c
	}
	goto bX
ar:
	ft = m.G1
	if ft == 2 {
		goto bY
	}
	ak = 16825713
	aP = aN
	aQ = aj
bZ:
	fB = m.G1
	if fB == 2 {
		goto b0
	}
	aR = 0
b1:
	fI = m.G1
	bN = 0
	if base.B2i32(fI == bN)|base.B2i32(aR == bN) != 0 {
		goto b2
	}
	aS = ak
b3:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(aR == 1) != 0 {
		goto b4
	}
b5:
	fN = m.G1
	if fN == 0 {
		goto b6
	}
b7:
	fX = m.G1
	if fX == 1 {
		g = aj
		h = aL
		i = aN
		j = bM
		k = 10
		goto a
	}
	goto as
bY:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 12
	fx = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(aO)))
	fz = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ak = fy
	aP = fz
	aQ = fA
	goto bZ
n:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = bQ
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = bP
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aQ
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	goto b7
b0:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	aR = fH
	goto b1
b2:
	m.StepsLeft = b - 1
	fJ = Fn4099(m, ak, aP, aQ)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		bP = ak
		bQ = 0
		goto n
	}
	aS = fJ
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn4122(m, aS)
	a = m.M
	b = m.StepsLeft
	bO = 1
	fM = m.G1
	if fM == bO {
		bP = aS
		bQ = bO
		goto n
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.G0 = al + 32
	m.StepsLeft = b
	return 1
}
func Fn5381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cp, cq, cr, cs, ct, t, cu, cv, cw, cx, cy, cz, r, s, n int32
	var bh, bi, R, cA, cB, cC, cD, cE, cF, cG, f, cH, cI, bj, c, z int32
	var cJ, bk, cK, bl, cL, cM, e, cN, cO, S, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, T, cX, cY, cZ, c0, c1, c2, c3, c4, bm, c5, c6, bn, c7 int32
	var c8, c9, da, db, dc, bo, dd, de, df, dg, dh, bp, bq, di, d, dj int32
	var br, dk, dl, bs, bt, bu, A, B, dm, bv, dn, U, do, dp, dq, dr int32
	var ds, V, dt, du, dv, dw, ay, bw, bx, by, dx, dy, dz, dA, dB, dC int32
	var dD, az, dE, dF, aA, aB, dG, bz, aC, bA, bB, bC, dH, bD, C, aD int32
	var D, W, aE, X, dI, dJ, bE, dK, dL, dM, bF, bG, aF, Y, aG, dN int32
	var Z, aH, aI, dO, bH, dP, dQ, bI, dR, bJ, aJ, dS, aK, bK, dT, bL int32
	var aa, dU, bM, bN, bO, bP, dV, dW, dX, dY, dZ, d0, ab, d1, d2, d3 int32
	var E, d4, ac, d5, ad, F, d6, d7, d8, ae, d9, ea, af, ag, eb, ec int32
	var ed, bQ, ee, ef, eg, G, H, ah, eh, ei, ej, aL, ek, aM, aN, q int32
	var el, em, en, p, eo, bR, ep, eq, aO, aP, er, es, et, bS, eu, u int32
	var ev, ai, ew, ex, ey, ez, eA, aj, eB, eC, eD, eE, o, I, bT, J int32
	var eF, eG, eH, eI, eJ, eK, eL, K, eM, v, eN, eO, bU, bV, aQ, ak int32
	var L, eP, al, aR, aS, eQ, bW, eR, eS, bX, eT, bY, bZ, eU, b0, am int32
	var aT, eV, eW, b1, eX, an, eY, aU, aV, N, O, P, eZ, e0, e1, b2 int32
	var b3, b4, e2, e3, aW, e4, e5, e6, ao, ap, aq, ar, as, e7, e8, e9 int32
	var fa, fb, fc, at, fd, fe, ff, b5, fg, au, fh, aX, fi, fj, fk, fl int32
	var fm, w, fn, fo, fp, fq, fr, fs, aY, aZ, a0, av, b6, b7, ft, fu int32
	var fv, fw, fx, fy, fz, b8, fA, fB, a1, b9, a2, a3, fC, ca, fD, fE int32
	var cb, fF, fG, fH, fI, fJ, fK, fL, x, fM, fN, fO, cc, fP, a4, fQ int32
	var fR, fS, fT, fU, fV, cd, fW, fX, a5, a6, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, ce, f6, f7, f8, f9, ga, gb, gc, cf, gd, ge, gf, gg, cg int32
	var ch, a7, gh, aw, a8, a9, ba, bb, gi, ci, gj, gk, cj, bc, bd, be int32
	var bf, gl, gm, ax, gn, gp, gq, ck, cl, cm, cn, co, gr, gs, bg, gt int32
	var gu, gv, g, h, i, j, k, l, gw, gx, gy, gz, gA, gB, y, gC int32
	var gD, gE int32
	Q = 0
	cp = m.G1
	if cp == 2 {
		goto k
	}
	r = l0
	s = l1
	n = l2
	bh = Q
	bi = Q
	R = Q
l:
	cA = m.G1
	if cA == 2 {
		goto m
	}
	f = Q
n:
	cH = m.G1
	if cH == 0 {
		goto o
	}
	c = bh
	z = bi
p:
	cJ = m.G1
	if z != 0 {
		goto q
	}
	bk = 1
r:
	if bk != 0 {
		goto s
	}
	aw = r
	a8 = s
	a9 = n
	ba = z
	bb = R
t:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 11) != 0 {
		goto u
	}
v:
	gk = m.G1
	if gk == 0 {
		goto w
	}
	cj = aw
	bc = a8
	bd = a9
	be = ba
	bf = bb
x:
	gl = m.G1
	if gl == 0 {
		goto y
	}
	ax = cj
z:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 12) != 0 {
		goto A
	}
B:
	gq = m.G1
	if gq == 0 {
		goto C
	}
	ck = ax
	cl = bc
	cm = bd
	cn = be
	co = bf
D:
	gr = m.G1
	if gr == 0 {
		goto E
	}
	bg = ck
F:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(f == 13) != 0 {
		goto G
	}
H:
	gv = m.G1
	if gv == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 24
	ct = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	r = cu
	s = cz
	n = cv
	bh = cw
	bi = cx
	R = cy
	goto l
a:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = l
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = k
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 24
	m.StepsLeft = b
	return 0
m:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	f = cG
	goto n
o:
	cI = m.G0
	bj = cI - 48
	m.G0 = bj
	c = bj
	z = base.B2i32(uint32(r-5) <= 4294967291)
	goto p
q:
	bk = cJ
	goto r
s:
	cK = m.G1
	bl = 0
	if base.B2i32(cK == bl)|base.B2i32(f == bl) != 0 {
		goto J
	}
	e = R
K:
	cN = m.G1
	if cN == 0 {
		goto L
	}
	S = z
M:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 1) != 0 {
		goto N
	}
	d = S
O:
	dj = m.G1
	if dj == 0 {
		goto P
	}
	A = r
	B = s
Q:
	dm = m.G1
	if A != 0 {
		goto R
	}
	bv = 1
S:
	if bv != 0 {
		goto T
	}
	aM = A
	aN = B
	q = n
U:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
	p = aM
W:
	eo = m.G1
	if eo == 0 {
		goto X
	}
	aP = aN
Y:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
	bS = aP
aa:
	eu = m.G1
	if eu == 0 {
		goto ab
	}
	u = bS
ac:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 8) != 0 {
		goto ad
	}
	au = q
ae:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 9) != 0 {
		goto af
	}
	a4 = au
ag:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(f == 10) != 0 {
		goto ah
	}
ai:
	cg = p
	ch = u
	a7 = a4
aj:
	gh = m.G1
	if gh == 0 {
		goto ak
	}
	aw = cg
	a8 = ch
	a9 = a7
	ba = d
	bb = e
	goto t
J:
	m.StepsLeft = b - 1
	cL = Fn5333(m, n)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		g = r
		h = s
		i = n
		j = z
		k = R
		l = 0
		goto a
	}
	e = cL
	goto K
L:
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	S = cO
	goto M
N:
	cQ = m.G1
	if cQ == 2 {
		goto al
	}
	T = S
am:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto an
	}
	bm = 0
ao:
	if base.B2i32(cX == 0)|base.B2i32(bm == 0) != 0 {
		goto ap
	}
	bn = T
aq:
	c7 = m.G1
	if c7 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bq = 1
	di = m.G1
	if di == bq {
		g = r
		h = s
		i = n
		j = S
		k = e
		l = bq
		goto a
	}
	d = bp
	goto O
al:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	T = cW
	goto am
as:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + bo
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = T
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + bo
	bp = 0
	goto f
an:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bm = c4
	goto ao
ap:
	m.StepsLeft = b - 1
	c5 = Fn6094(m, T, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto as
	}
	bn = c5
	goto aq
ar:
	bp = bn
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	br = d + 16
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dk&32 != 0 {
		goto at
	}
	bs = br
au:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	bt = s + 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r - 1
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bu
	A = base.B2i32(1048575 < uint32(bu))
	B = bt
	goto Q
at:
	dl = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = dl
	goto au
R:
	bv = dm
	goto S
T:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 2) != 0 {
		goto av
	}
	ac = A
aw:
	d5 = m.G1
	if d5 == 0 {
		goto ax
	}
	ad = ac
	F = B
ay:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 3) != 0 {
		goto az
	}
	ae = ad
aA:
	d9 = m.G1
	if d9 == 0 {
		goto aB
	}
	af = ae
	ag = F
aC:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 4) != 0 {
		goto aD
	}
	bQ = af
aE:
	ee = m.G1
	if ee == 0 {
		goto aF
	}
	G = bQ
	H = ag
	ah = n
aG:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 5) != 0 {
		goto aH
	}
	aL = ah
aI:
	ek = m.G1
	if ek == 0 {
		cg = G
		ch = H
		a7 = aL
		goto aj
	}
	aM = G
	aN = H
	q = aL
	goto U
av:
	U = 0
	do = m.G1
	if do == 2 {
		goto aJ
	}
	ay = e
	bw = U
	bx = U
	by = U
aK:
	dx = m.G1
	if dx == 2 {
		goto aL
	}
	az = U
aM:
	dE = m.G1
	if dE == 0 {
		goto aN
	}
	aA = bw
	aB = by
aO:
	dG = m.G1
	if aB != 0 {
		goto aP
	}
	bz = 1
aQ:
	if bz == 0 {
		aa = aA
		goto d
	}
	aC = ay
	bA = aA
	bB = bx
	bC = aB
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = m.G1
	if dH == 0 {
		goto aS
	}
	D = aC
	W = bA
	aE = bB
	X = bC
aT:
	dI = m.G1
	if dI == 0 {
		goto aU
	}
aV:
	dJ = m.G1
	bE = 0
	if base.B2i32(dJ == bE)|base.B2i32(az == bE) != 0 {
		goto aW
	}
aX:
	dL = m.G1
	if dL == 0 {
		goto aY
	}
aZ:
	dM = m.G1
	if dM == 0 {
		goto a0
	}
	aF = W
	Y = aE
	aG = X
a1:
	dN = m.G1
	if dN == 0 {
		goto a2
	}
	aI = aF
a3:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(az == 1) != 0 {
		goto a4
	}
a5:
	dQ = m.G1
	if dQ == 0 {
		goto a6
	}
	bI = aI
a7:
	dR = m.G1
	if dR == 0 {
		goto a8
	}
	bL = bI
a9:
	aa = bL
d:
	dU = m.G1
	if dU == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d4 = m.G1
	if d4 == 1 {
		g = A
		h = B
		i = n
		j = d
		k = e
		l = 2
		goto a
	}
	ac = E
	goto aw
aJ:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(V)))
	du = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ay = dt
	bw = du
	bx = dw
	by = dv
	goto aK
g:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bP
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = D
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bN
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	E = 0
	goto b
aL:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	az = dD
	goto aM
aN:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ay+8))))
	aA = 1
	aB = dF & 128
	goto aO
aP:
	bz = dG
	goto aQ
aS:
	bD = 0
	C = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	if C == 2 {
		aa = bD
		goto d
	}
	if C == 0 {
		goto bb
	}
	if C&3 != 0 {
		goto bc
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD&2048 != 0 {
		goto bd
	}
	D = C
	W = bD
	aE = aD
	X = aD&31 - 5
	goto aT
bb:
	E = 1
	goto b
bc:
	E = 1
	goto b
bd:
	E = 1
	goto b
aU:
	switch X {
	case 0:
		aa = W
		goto d
	default:
	case 7:
		goto aZ
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4020(m, D, 16829911)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bM = W
		bN = aE
		bO = X
		bP = 0
		goto g
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	bF = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bG = bF & -2
	aF = bG
	Y = bF
	aG = bG
	goto a1
a2:
	Z = aF
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 17969552 {
		bI = Z
		goto a7
	}
	aH = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if aH != 0 {
		Z = aH
		goto be
	}
	aI = aH
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4019(m, aG, 17969552)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dP = m.G1
	if dP == bH {
		bM = aI
		bN = Y
		bO = aG
		bP = bH
		goto g
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	bJ = D + 20
	aJ = 1
	if Y&aJ == 0 {
		goto bf
	}
	aK = bJ
bg:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aK+8))))
	dT = base.B2i32(bK&128 == 0)
	if bK&128 == 0 {
		aC = aK
		bA = aJ
		bB = Y
		bC = dT
		goto aR
	}
	bL = aJ
	goto a9
bf:
	dS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aK = dS
	goto bg
ba:
	E = aa
	goto b
ax:
	if ac != 0 {
		cj = ac
		bc = B
		bd = n
		be = d
		bf = e
		goto x
	}
	ad = c + 36
	F = c + 32
	goto ay
az:
	m.StepsLeft = b - 1
	d7 = Fn5324(m, e, ad, F)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		g = ad
		h = F
		i = n
		j = d
		k = e
		l = 3
		goto a
	}
	ae = d7
	goto aA
aB:
	ea = base.B2i32(ae == 0)
	if ae == 0 {
		ck = ea
		cl = F
		cm = n
		cn = d
		co = e
		goto D
	}
	af = c + 36
	ag = c + 32
	goto aC
aD:
	m.StepsLeft = b - 1
	ec = Fn5324(m, e, af, ag)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		g = af
		h = ag
		i = n
		j = d
		k = e
		l = 4
		goto a
	}
	bQ = ec
	goto aE
aF:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = eg
	H = ef
	ah = c + 8
	goto aG
aH:
	m.StepsLeft = b - 1
	ei = Fn5405(m, G, H, ah)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		g = G
		h = H
		i = ah
		j = d
		k = e
		l = 5
		goto a
	}
	aL = ei
	goto aI
V:
	m.StepsLeft = b - 1
	em = Fn7576(m, d)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		g = aM
		h = aN
		i = q
		j = d
		k = e
		l = 6
		goto a
	}
	p = em
	goto W
X:
	bR = p + 16
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if ep&32 != 0 {
		goto bh
	}
	aO = bR
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	aP = aO
	goto Y
bh:
	eq = *(*int32)(unsafe.Add(a, uint32(bR)))
	aO = eq
	goto bi
Z:
	m.StepsLeft = b - 1
	es = Fn5333(m, q)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		g = p
		h = aP
		i = q
		j = d
		k = e
		l = 7
		goto a
	}
	bS = es
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3105
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 8
	u = c + 36
	goto ac
ad:
	ai = 0
	ew = m.G1
	if ew == 2 {
		goto bj
	}
	o = q
	I = ai
	bT = ai
	J = ai
bk:
	eF = m.G1
	if eF == 2 {
		goto bl
	}
	K = ai
bm:
	eM = m.G1
	if eM != 0 {
		goto bn
	}
	v = base.B2i32(o == 0)
bo:
	eN = m.G1
	if eN == 0 {
		goto bp
	}
	aQ = I
	ak = v
	L = J
bq:
	eP = m.G1
	if eP == 0 {
		goto br
	}
	aS = aQ
bs:
	eQ = m.G1
	bW = 0
	if base.B2i32(eQ == bW)|base.B2i32(K == bW) != 0 {
		goto bt
	}
bu:
	eS = m.G1
	if eS == 0 {
		goto bv
	}
	bX = aS
bw:
	eT = m.G1
	if eT == 0 {
		goto bx
	}
	am = bX
	aT = ak
by:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(K == 1) != 0 {
		goto bz
	}
	an = aT
bA:
	eY = m.G1
	if eY == 0 {
		goto bB
	}
	N = am
	O = an
	P = L
e:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(K == 2) != 0 {
		goto bC
	}
bD:
	e1 = m.G1
	if e1 == 0 {
		goto bE
	}
	b2 = N
	b3 = O
	b4 = P
bF:
	e2 = m.G1
	if e2 == 0 {
		goto bG
	}
	aW = o
bH:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(K == 3) != 0 {
		goto bI
	}
bJ:
	e6 = m.G1
	if e6 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fg = m.G1
	if fg == 1 {
		g = p
		h = u
		i = q
		j = d
		k = e
		l = 8
		goto a
	}
	au = b5
	goto ae
bj:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 16
	eA = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(aj)))
	eC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	o = eB
	I = eC
	bT = eE
	J = eD
	goto bk
c:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = as
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ao
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 16
	b5 = 0
	goto h
bl:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	K = eL
	goto bm
bn:
	v = bT
	goto bo
bp:
	if v != 0 {
		N = I
		O = v
		P = J
		goto e
	}
	if o&3 != 0 {
		N = I
		O = v
		P = J
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(o)))
	if eO&31 != 12 {
		N = I
		O = v
		P = J
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o+16)))
	bV = bU & -2
	aQ = bV
	ak = bV
	L = bU
	goto bq
br:
	al = aQ
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 17969552 {
		bX = al
		goto bw
	}
	aR = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if aR != 0 {
		al = aR
		goto bL
	}
	aS = aR
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn4019(m, ak, 17969552)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		ao = o
		ap = aS
		aq = ak
		ar = L
		as = 0
		goto c
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	bY = o + 20
	bZ = L & 1
	if bZ != 0 {
		goto bM
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = eU
bN:
	am = b0
	aT = bZ
	goto by
bM:
	b0 = bY
	goto bN
bz:
	m.StepsLeft = b - 1
	eW = Fn5321(m, am)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	eX = m.G1
	if eX == b1 {
		ao = o
		ap = am
		aq = aT
		ar = L
		as = b1
		goto c
	}
	an = eW
	goto bA
bB:
	aU = an + 16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == -1 {
		b2 = aU
		b3 = an
		b4 = aV
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV + 1
	b5 = o
	goto h
bC:
	m.StepsLeft = b - 1
	Fn4020(m, o, 16829911)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		ao = o
		ap = N
		aq = O
		ar = P
		as = 2
		goto c
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	e3 = *(*int32)(unsafe.Add(a, _consts[55]))
	aW = e3
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn3993(m, aW, 16985338, 0)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		ao = aW
		ap = b2
		aq = b3
		ar = b4
		as = 3
		goto c
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aX = 0
	fi = m.G1
	if fi == 2 {
		goto bO
	}
	aY = 3106
	aZ = u
	a0 = 3035
	av = au
	b6 = aX
	b7 = aX
bP:
	ft = m.G1
	if ft == 2 {
		goto bQ
	}
	b8 = aX
bR:
	fA = m.G1
	if fA == 0 {
		goto bS
	}
	a2 = b6
	a3 = b7
bT:
	fC = m.G1
	ca = 0
	if base.B2i32(fC == ca)|base.B2i32(b8 == ca) != 0 {
		goto bU
	}
	cb = av
bV:
	fF = m.G1
	if fF == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fP = m.G1
	if fP == 1 {
		g = p
		h = u
		i = au
		j = d
		k = e
		l = 9
		goto a
	}
	a4 = cc
	goto ag
bO:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 24
	fm = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(w)))
	fo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(w)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aY = fn
	aZ = fo
	a0 = fp
	av = fq
	b6 = fs
	b7 = fr
	goto bP
bX:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = 0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = a2
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 24
	cc = 0
	goto i
bQ:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	b8 = fz
	goto bR
bS:
	fB = m.G0
	a1 = fB - 16
	m.G0 = a1
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = b9
	a2 = b9
	a3 = a1
	goto bT
bU:
	m.StepsLeft = b - 1
	fD = Fn4149(m, a2, aY, aZ, a0, av)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bX
	}
	cb = fD
	goto bV
bW:
	m.G0 = a3 + 16
	cc = cb
	goto i
ah:
	fR = m.G1
	if fR == 2 {
		goto bY
	}
	a5 = d
	a6 = p
bZ:
	fY = m.G1
	fZ = m.G1
	if fZ == 2 {
		goto b0
	}
	ce = 0
b1:
	if base.B2i32(fY == 0)|base.B2i32(ce == 0) != 0 {
		goto b2
	}
j:
	gg = m.G1
	if gg == 1 {
		g = p
		h = u
		i = a4
		j = d
		k = e
		l = 10
		goto a
	}
	goto ai
bY:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 8
	fV = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(cd)))
	fX = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	a5 = fW
	a6 = fX
	goto bZ
b3:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = 0
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = a5
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = a6
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 8
	goto j
b0:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	ce = f5
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn7578(m, a5, a6)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto b3
	}
	goto j
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 28
	m.G0 = c + 48
	m.StepsLeft = b
	return a7
u:
	ci = 1
	m.StepsLeft = b - 1
	Fn8601(m, aw, ci, 4)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == ci {
		g = aw
		h = a8
		i = a9
		j = ba
		k = bb
		l = 11
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	gm = *(*int32)(unsafe.Add(a, _consts[56]))
	ax = gm
	goto z
A:
	m.StepsLeft = b - 1
	Fn3993(m, ax, 16986228, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		g = ax
		h = bc
		i = bd
		j = be
		k = bf
		l = 12
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	gs = *(*int32)(unsafe.Add(a, _consts[57]))
	bg = gs
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, bg, 16986524, 0)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		g = bg
		h = cl
		i = cm
		j = cn
		k = co
		l = 13
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, a8, a9, ba, bb, bc, g, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var b, aj, F, ak, al, am, an, ao, ap, bm, bn, bo, bp, bq, br, bs int32
	var i, bt, bu, aq, ar, U, as, bv, at, V, bw, W, au, av, bx, aw int32
	var ax, ay, k, az, w, X, G, x, d, l, aA, by, H, bz, aB, bA int32
	var bB, aC, bC, bD, aD, aE, bE, aF, aG, aH, u, e, aI, bF, I, bG int32
	var aJ, bH, J, Y, bI, Z, bJ, bK, aK, bL, aL, aM, aN, y, j, aa int32
	var bM, aO, bN, bO, K, z, A, L, bP, bQ, bR, ab, bS, N, ac, aP int32
	var aQ, bT, bU, bV, aR, aS, aT, B, O, C, D, ad, bW, bX, E, bY int32
	var aU, bZ, b0, b1, b2, P, b3, b4, aV, aW, ae, af, ag, b5, b6, Q int32
	var R, b7, b8, aX, b9, ca, cb, cc, cd, aY, ce, cf, S, aZ, cg, ch int32
	var ci, cj, ck, cl, cm, a0, cn, co, T, cp, a1, ah, cq, cr, v, cs int32
	var a2, ct, a3, cu, cv, cw, cx, cy, cz, a4, cA, cB, cC, a5, cD, a6 int32
	var a7, ai, cE, cF, cG, cH, n, o, p, q, r, s, t, cI, cJ, cK int32
	var cL, cM, cN, h, cO, cP, cQ int32
	_, _ = bZ, cF
	f = 0
	a8 = m.G1
	if a8 == 2 {
		goto e
	}
	b = l0
	aj = l1
	F = l2
	ak = f
	al = f
	am = f
	an = f
	ao = f
	ap = f
f:
	bm = m.G1
	if bm == 2 {
		goto g
	}
	i = f
h:
	bt = m.G1
	if bt == 0 {
		goto i
	}
	k = aj
	az = f
	w = ak
	X = al
	G = am
	x = an
	d = ao
	l = ap
	aA = f
j:
	by = m.G1
	if by == 0 {
		goto k
	}
	H = X
l:
	bz = m.G1
	aB = 0
	if base.B2i32(bz == aB)|base.B2i32(i == aB) != 0 {
		goto m
	}
	aC = w
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	aF = aC
	aG = H
	aH = x
p:
	u = aF
	e = aG
	aI = aH
q:
	bF = m.G1
	if bF != 0 {
		goto r
	}
	I = base.B2i32(l == 0)
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	J = k
	Y = I
u:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	aK = J
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	K = b
	z = aK
	A = u
	L = Y
y:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	ab = K
A:
	bS = m.G1
	if bS == 0 {
		aV = ab
		aW = z
		ae = A
		af = L
		ag = l
		goto B
	}
	N = ab
	ac = z
	aP = A
	aQ = L
C:
	bT = m.G1
	if bT != 0 {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	bV = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if bV != 0 {
		goto E
	}
	aR = -128
F:
	aS = int32(uint32(bU)>>5) & 64
	aT = aR | ac
G:
	B = N
	O = ac
	C = aP
	D = aS
	ad = aT
H:
	bW = m.G1
	if bW == 0 {
		goto I
	}
	E = ad
J:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
L:
	b1 = m.G1
	if b1 == 0 {
		goto M
	}
	P = O
N:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 4) != 0 {
		goto O
	}
P:
	aV = B
	aW = P
	ae = C
	af = E
	ag = D
B:
	b5 = m.G1
	if b5 == 0 {
		goto Q
	}
	Q = aV
	R = aW
R:
	b7 = m.G1
	if b7|R != 0 {
		goto S
	}
	a7 = 1
	ai = e<<(uint(a7)%32) | a7
T:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	cH = m.G1
	if cH == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b = bd
	aj = be
	F = bf
	ak = bh
	al = bg
	am = bl
	an = bi
	ao = bj
	ap = bk
	goto f
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = t
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = G
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 36
	m.StepsLeft = c
	return 0
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	i = bs
	goto h
i:
	bu = m.G0
	aq = bu - 16
	m.G0 = aq
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	U = 0
	as = base.B2i32(b == U) | base.B2i32(b&3 != U)
	if as == U {
		goto X
	}
	at = 1
	V = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(V) <= 5)&(int32(base.Ui32(int32(43))>>(uint(V)%32))&at) == 0 {
		W = b&at | 20
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[58])))
	W = bw
c:
	au = 12
	av = ar + au
	bx = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(bx)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+au)))
	ay = ax & 3
	k = W
	az = base.B2i32(ay == 0)
	w = aw
	X = ax
	G = ar
	x = av
	d = aq
	l = as
	aA = ay
	goto j
X:
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	W = bv & 31
	goto c
k:
	if az != 0 {
		u = w
		e = X
		aI = x
		goto q
	}
	H = 4 - aA
	goto l
m:
	m.StepsLeft = c - 1
	bA = Fn7565(m, w, 17970007, H)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		n = b
		o = k
		p = w
		q = H
		r = x
		s = l
		t = 0
		goto a
	}
	aC = bA
	goto n
o:
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	aD = *(*int32)(unsafe.Add(a, uint32(bD)))
	aE = aD + 12
	bE = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = aD
	aG = bE
	aH = aE
	goto p
r:
	I = aI
	goto s
t:
	if I != 0 {
		N = b
		ac = k
		aP = u
		aQ = I
		goto C
	}
	aJ = base.B2i32(b&255 != 14)
	if aJ != 0 {
		bH = k | 224
		*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(bH)
		J = d + 9
		Y = aJ
		goto u
	}
	B = b
	O = k
	C = u
	D = 64
	ad = k
	goto H
v:
	Z = 1
	m.StepsLeft = c - 1
	bJ = Fn7565(m, u, J, Z)
	a = m.M
	c = m.StepsLeft
	bK = m.G1
	if bK == Z {
		n = b
		o = J
		p = u
		q = e
		r = Y
		s = l
		t = Z
		goto a
	}
	aK = bJ
	goto w
x:
	if uint32(b) < 128 {
		y = b
		j = 0
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(b)
	aL = int32(uint32(b) >> 8)
	if uint32(b) < 16384 {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aL)
	aM = int32(uint32(b) >> 16)
	if uint32(b) < 2097152 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aM)
	aN = int32(uint32(b) >> 24)
	if uint32(b) < 268435456 {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(aN)
	y = 0
	j = 4
b:
	aa = 1
	bM = (y<<(uint(aa)%32) | aa) << (uint(j) % 32)
	*(*uint8)(unsafe.Add(a, uint32(d-j+14))) = uint8(bM)
	aO = j ^ -1
	bN = *(*int32)(unsafe.Add(a, uint32(G+12)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	K = bO
	z = aO + d + 15
	A = j + aa
	L = aO
	goto y
Y:
	y = aL
	j = 1
	goto b
Z:
	y = aM
	j = 2
	goto b
aa:
	y = aN
	j = 3
	goto b
z:
	m.StepsLeft = c - 1
	bQ = Fn7565(m, K, z, A)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		n = K
		o = z
		p = A
		q = e
		r = L
		s = l
		t = 2
		goto a
	}
	ab = bQ
	goto A
D:
	aS = l
	aT = aQ
	goto G
E:
	aR = 0
	goto F
I:
	bX = ad | D
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(bX)
	E = d + 15
	goto J
K:
	aU = 1
	m.StepsLeft = c - 1
	bZ = Fn7565(m, C, E, aU)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == aU {
		n = B
		o = O
		p = C
		q = e
		r = E
		s = D
		t = 3
		goto a
	}
	goto L
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[59])))
	P = b2
	goto N
O:
	m.StepsLeft = c - 1
	m.T0[P].(func(*base.Module, int32, int32))(m, G, B)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		n = B
		o = P
		p = C
		q = e
		r = E
		s = D
		t = 4
		goto a
	}
	goto P
Q:
	b6 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	Q = b6
	R = base.B2i32(1073741823 < uint32(e))
	goto R
S:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 5) != 0 {
		goto ab
	}
	a6 = e
ac:
	ai = a6
	goto T
ab:
	aX = 0
	b9 = m.G1
	if b9 == 2 {
		goto ad
	}
	S = e
	aZ = aX
ae:
	cg = m.G1
	if cg == 2 {
		goto af
	}
	a0 = aX
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	T = aZ
ai:
	cp = m.G1
	a1 = 0
	if base.B2i32(cp == a1)|base.B2i32(a0 == a1) != 0 {
		goto aj
	}
	v = T
ak:
	cs = m.G1
	if cs == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cD = m.G1
	if cD == 1 {
		n = Q
		o = R
		p = ae
		q = e
		r = af
		s = ag
		t = 5
		goto a
	}
	a6 = a5
	goto ac
ad:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	cf = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	S = ce
	aZ = cf
	goto ae
am:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = S
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = T
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	a5 = 0
	goto d
af:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	a0 = cm
	goto ag
ah:
	co = *(*int32)(unsafe.Add(a, _consts[36]))
	T = co
	goto ai
aj:
	ah = 1
	m.StepsLeft = c - 1
	cq = Fn3252(m, T, ah, ah)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == ah {
		goto am
	}
	v = cq
	goto ak
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a2&16384 != 0 {
		goto an
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = S
	a3 = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = a3
	a5 = v
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(v))) = a2&-16744449 | 32768
	a3 = S
	goto ao
U:
	m.StepsLeft = c - 1
	cF = Fn3077(m, Q, ai)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		n = Q
		o = R
		p = ae
		q = ai
		r = af
		s = ag
		t = 6
		goto a
	}
	goto V
W:
	m.G0 = d + 16
	m.StepsLeft = c
	return 0
}
func Fn5460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aD, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, g, u, h, G, c, O, d, ac, ad, ae, af, ag, aU int32
	var aV, aW, aX, aY, aZ, a0, i, a1, a2, ah, a3, a4, a5, ai, a6, P int32
	var a7, aj, ak, v, z, k, w, y, Q, a8, al, a9, am, an, ba, bb int32
	var bc, bd, H, be, R, bf, bg, A, bh, ao, ap, aq, ar, as, at, bi int32
	var bj, j, l, bk, bl, I, bm, bn, bo, B, bp, au, bq, br, S, bs int32
	var bt, J, bu, av, bv, aw, bw, bx, C, by, T, U, K, V, D, bz int32
	var ax, bA, bB, E, bC, W, ay, X, Y, Z, bD, az, bE, bF, F, bG int32
	var aa, ab, aA, L, bH, aB, bI, bJ, N, bK, aC, n, o, p, q, r int32
	var s, t, bL, bM, bN, bO, bP, bQ, f, bR, bS, bT int32
	x = 0
	aD = m.G1
	if aD == 2 {
		goto b
	}
	g = l0
	u = l1
	h = l2
	G = l3
	c = l4
	O = l5
	d = l6
	ac = x
	ad = x
	ae = x
	af = x
	ag = x
c:
	aU = m.G1
	if aU == 2 {
		goto d
	}
	i = x
e:
	a1 = m.G1
	if a1 == 0 {
		goto f
	}
	v = G
	z = ac
	k = ad
	w = ae
	y = af
	Q = ag
g:
	a8 = m.G1
	if y != 0 {
		goto h
	}
	al = 1
i:
	if al != 0 {
		goto j
	}
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	H = z
m:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
	A = H
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	ar = y
q:
	as = A
	at = ar
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	j = as
	l = at
t:
	bk = m.G1
	if bk == 0 {
		goto u
	}
	I = u
v:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	B = I
x:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 3) != 0 {
		goto y
	}
z:
	br = m.G1
	if br == 0 {
		J = B
		goto A
	}
	S = B
B:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 4) != 0 {
		goto C
	}
D:
	J = S
A:
	bu = m.G1
	if O != 0 {
		goto E
	}
	av = 1
F:
	if av != 0 {
		goto G
	}
	X = J
	Y = h
	Z = d
H:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 7) != 0 {
		goto I
	}
	F = Z
J:
	bG = m.G1
	if bG == 0 {
		goto K
	}
	aA = X
	L = c
L:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(i == 8) != 0 {
		goto M
	}
	N = g
N:
	bK = m.G1
	if bK == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
b:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 48
	aH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = aI
	u = aT
	h = aJ
	G = aK
	c = aL
	O = aM
	d = aN
	ac = aO
	ad = aP
	ae = aQ
	af = aR
	ag = aS
	goto c
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = t
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Q
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 48
	m.StepsLeft = b
	return
d:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	i = a0
	goto e
f:
	a2 = m.G0
	ah = a2 - 48
	m.G0 = ah
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+84)))
	ai = *(*int32)(unsafe.Add(a, uint32(u+16)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai+20)))
	P = *(*int32)(unsafe.Add(a, uint32(a5+a6<<2-4)))
	if P&1 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	a7 = Fn7945(m, P)
	a = m.M
	b = m.StepsLeft
	aj = a7
R:
	ak = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	v = a4
	z = ak
	k = ah
	w = a3
	y = base.B2i32(ak == 0)
	Q = aj
	goto g
Q:
	aj = P<<8 | 14
	goto R
h:
	al = a8
	goto i
j:
	a9 = m.G1
	am = 0
	if base.B2i32(a9 == am)|base.B2i32(i == am) != 0 {
		goto S
	}
T:
	bb = m.G1
	if bb == 0 {
		as = z
		at = y
		goto r
	}
	goto k
S:
	an = 0
	m.StepsLeft = b - 1
	Fn5444(m, g, z, c, an, d)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		n = u
		o = h
		p = c
		q = d
		r = z
		s = y
		t = an
		goto a
	}
	goto T
l:
	bd = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bd
	H = k + 32
	goto m
n:
	R = 1
	m.StepsLeft = b - 1
	bf = Fn5417(m, g, v, w, 7, R, H)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == R {
		n = u
		o = h
		p = c
		q = d
		r = H
		s = y
		t = R
		goto a
	}
	A = bf
	goto o
p:
	ao = c + 12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = ap
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	aq = ap + 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = A
	ar = aq
	goto q
s:
	bj = *(*int32)(unsafe.Add(a, uint32(u+28)))
	j = bj
	l = base.B2i32(h == 0)
	goto t
u:
	if l != 0 {
		S = u
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u+16)))
	I = bl
	goto v
w:
	m.StepsLeft = b - 1
	bn = Fn5603(m, I, d)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		n = I
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 2
		goto a
	}
	B = bn
	goto x
y:
	au = 1
	m.StepsLeft = b - 1
	Fn5604(m, g, j, h, B, c, d, au)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == au {
		n = B
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 3
		goto a
	}
	goto z
C:
	m.StepsLeft = b - 1
	Fn5444(m, g, j, c, 0, d)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		n = S
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 4
		goto a
	}
	goto D
E:
	av = bu
	goto F
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
	C = J
V:
	by = m.G1
	if by == 0 {
		goto W
	}
	K = C
	V = h
	D = d
X:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
	E = K
Z:
	bC = m.G1
	if bC == 0 {
		goto aa
	}
	ay = V
ab:
	X = E
	Y = ay
	Z = D
	goto H
U:
	aw = 0
	m.StepsLeft = b - 1
	bw = Fn5414(m, g, v, w, 57, aw, aw)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		n = J
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 5
		goto a
	}
	C = bw
	goto V
W:
	T = c + 12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = U
	*(*int32)(unsafe.Add(a, uint32(T))) = C
	*(*int32)(unsafe.Add(a, uint32(U+4))) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 3
	K = k + 16
	V = U
	D = T
	goto X
Y:
	ax = 1
	m.StepsLeft = b - 1
	bA = Fn5417(m, g, v, w, 59, ax, K)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == ax {
		n = K
		o = V
		p = c
		q = D
		r = j
		s = l
		t = 6
		goto a
	}
	E = bA
	goto Z
aa:
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = W
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	*(*int32)(unsafe.Add(a, uint32(W+4))) = E
	ay = W
	goto ab
I:
	az = 0
	m.StepsLeft = b - 1
	bE = Fn5414(m, g, v, w, 57, az, az)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		n = X
		o = Y
		p = c
		q = Z
		r = j
		s = l
		t = 7
		goto a
	}
	F = bE
	goto J
K:
	aa = c + 12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(aa))) = F
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = F
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	aA = ab
	L = aa
	goto L
M:
	aB = 1
	m.StepsLeft = b - 1
	bI = Fn5417(m, g, v, w, 38, aB, k)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == aB {
		n = aA
		o = Y
		p = L
		q = F
		r = j
		s = l
		t = 8
		goto a
	}
	N = bI
	goto N
O:
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = aC
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = N
	m.G0 = k + 48
	goto P
}
func Fn5516(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a9, ba, bb, bc, bd, d, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, B, C, v, aA, K, aB, D, w, h, i, bo, bp, bq, br, bs int32
	var bt, bu, e, bv, bw, aC, bx, E, c, by, aD, bz, aE, ac, bA, bB int32
	var bC, bD, bE, ad, bF, bG, bH, ae, aF, aG, bI, bJ, bK, bL, bM, bN int32
	var bO, af, bP, L, bQ, bR, bS, N, O, ag, bT, aH, bU, bV, F, bW int32
	var bX, bY, aI, aJ, bZ, b0, aK, b1, b2, aL, aM, b3, b4, b5, b6, b7 int32
	var b8, ah, b9, ca, cb, ai, cc, f, cd, ce, cf, P, Q, cg, aj, ch int32
	var ci, z, cj, aN, aO, ak, aP, al, R, S, ck, cl, cm, cn, co, cp int32
	var cq, cr, T, cs, ct, cu, cv, cw, cx, cy, cz, aQ, cA, cB, cC, cD int32
	var cE, cF, cG, aR, cH, cI, cJ, cK, cL, aS, cM, aT, cN, aU, am, cO int32
	var cP, cQ, x, j, aV, an, G, cR, U, cS, cT, cU, ao, cV, aW, V int32
	var H, cW, cX, cY, A, cZ, c0, c1, y, c2, c3, ap, c4, aX, c5, W int32
	var X, Y, I, c6, aY, c7, c8, J, c9, aq, ar, Z, as, at, da, au int32
	var av, db, dc, aw, dd, de, aZ, a0, a1, a2, a3, a4, ax, df, dg, dh int32
	var a5, aa, ay, az, di, a6, dj, dk, ab, dl, a7, a8, dm, k, l, n int32
	var o, p, q, r, s, t, dn, do, dp, dq, dr, ds, g, dt, du, dv int32
	_ = b0
	u = 0
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	B = l0
	C = l1
	v = l2
	aA = u
	K = u
	aB = u
	D = u
	w = u
	h = u
	i = u
h:
	bo = m.G1
	if bo == 2 {
		goto i
	}
	e = u
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	E = aA
	c = aB
l:
	by = m.G1
	if E != 0 {
		goto m
	}
	aD = 1
n:
	if aD != 0 {
		goto o
	}
	x = C
	j = v
	aV = E
	an = K
	G = D
p:
	cR = m.G1
	if cR == 0 {
		goto q
	}
	U = aV
r:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 4) != 0 {
		goto s
	}
	ao = U
t:
	cV = m.G1
	if cV == 0 {
		goto u
	}
	V = ao
	H = an
v:
	cW = m.G1
	if cW == 0 {
		goto w
	}
	A = w
x:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 5) != 0 {
		goto y
	}
	y = V
z:
	c2 = m.G1
	if c2 == 0 {
		goto A
	}
	W = H
	X = G
	Y = h
	I = i
B:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 6) != 0 {
		goto C
	}
	J = W
D:
	c9 = m.G1
	if c9 == 0 {
		goto E
	}
	Z = J
	as = X
	at = Y
F:
	da = m.G1
	if da == 0 {
		goto G
	}
	av = Z
H:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 7) != 0 {
		goto I
	}
J:
	aw = av
d:
	dd = m.G1
	if dd != 0 {
		goto K
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aZ = de + 1
L:
	a0 = aw
	a1 = as
	a2 = A
	a3 = at
	a4 = I
	ax = aZ
M:
	df = m.G1
	if df == 0 {
		goto N
	}
	aa = j
	ay = ax
	az = a0
O:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(e == 8) != 0 {
		goto P
	}
	ab = aa
Q:
	dl = m.G1
	if dl == 0 {
		goto R
	}
b:
	dm = m.G1
	if dm == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 40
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
	bm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = be
	C = bn
	v = bf
	aA = bg
	K = bh
	aB = bi
	D = bj
	w = bk
	h = bl
	i = bm
	goto h
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = t
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = s
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 40
	m.StepsLeft = b
	return
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	e = bu
	goto j
k:
	bw = m.G0
	aC = bw + -64
	m.G0 = aC
	bx = *(*int32)(unsafe.Add(a, uint32(v+32)))
	E = bx
	c = aC
	goto l
m:
	aD = by
	goto n
o:
	bz = m.G1
	aE = 0
	if base.B2i32(bz == aE)|base.B2i32(e == aE) != 0 {
		goto U
	}
	f = E
V:
	cd = m.G1
	if cd == 0 {
		goto W
	}
	P = v
	Q = K
X:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 1) != 0 {
		goto Y
	}
	z = P
Z:
	cj = m.G1
	if cj == 0 {
		goto aa
	}
	al = C
	R = Q
	S = D
ab:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 2) != 0 {
		goto ac
	}
	aT = al
ad:
	cN = m.G1
	if cN == 0 {
		goto ae
	}
	am = aT
af:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 3) != 0 {
		goto ag
	}
ah:
	cQ = m.G1
	if cQ == 0 {
		goto b
	}
	x = am
	j = z
	aV = f
	an = R
	G = S
	goto p
U:
	ac = 0
	bA = m.G1
	if bA == 2 {
		goto ai
	}
	ae = v
	aF = ac
	aG = ac
aj:
	bI = m.G1
	if bI == 2 {
		goto ak
	}
	af = ac
al:
	bP = m.G1
	if bP == 0 {
		goto am
	}
	N = ae
	O = aF
	ag = aG
an:
	bT = m.G1
	aH = 0
	if base.B2i32(bT == aH)|base.B2i32(af == aH) != 0 {
		goto ao
	}
	F = N
ap:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto aq
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	aI = bY & 48
ar:
	if aI != 0 {
		goto as
	}
	aJ = 1
at:
	if aJ != 0 {
		goto au
	}
av:
	b2 = m.G1
	if b2 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		k = C
		l = v
		n = E
		o = K
		p = D
		q = w
		r = h
		s = i
		t = 0
		goto a
	}
	f = ai
	goto V
ai:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ad)))
	bG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = bF
	aF = bH
	aG = bG
	goto aj
e:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aM
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aL
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	ai = 0
	goto c
ak:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	af = bO
	goto al
am:
	L = *(*int32)(unsafe.Add(a, uint32(ae+24)))
	if L != 0 {
		bQ = *(*int32)(unsafe.Add(a, uint32(L+12)))
		bR = *(*int32)(unsafe.Add(a, uint32(L+8)))
		bS = *(*int32)(unsafe.Add(a, uint32(L+4)))
		N = bS
		O = bQ
		ag = bR
		goto an
	}
	ai = 2
	goto c
ao:
	m.StepsLeft = b - 1
	bU = Fn7682(m, O, ag, N)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		aL = N
		aM = 0
		goto e
	}
	F = bU
	goto ap
aq:
	aI = O
	goto ar
as:
	aJ = bW
	goto at
au:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(af == 1) != 0 {
		goto ax
	}
ay:
	goto av
ax:
	m.StepsLeft = b - 1
	b0 = Fn7541(m, F)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b1 = m.G1
	if b1 == aK {
		aL = F
		aM = aK
		goto e
	}
	goto ay
aw:
	ai = F
	goto c
W:
	ce = *(*int32)(unsafe.Add(a, uint32(v+20)))
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	P = cf >> 15
	Q = ce
	goto X
Y:
	aj = 1
	m.StepsLeft = b - 1
	ch = Fn5417(m, B, P, Q, 13, aj, c)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == aj {
		k = C
		l = P
		n = f
		o = Q
		p = D
		q = w
		r = h
		s = i
		t = aj
		goto a
	}
	z = ch
	goto Z
aa:
	aN = z + 8
	aO = C + 12
	ak = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ak
	*(*int32)(unsafe.Add(a, uint32(aO))) = z
	aP = ak + 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = z
	al = aP
	R = ak
	S = aN
	goto ab
ac:
	cl = m.G1
	if cl == 2 {
		goto az
	}
	T = f
aA:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto aB
	}
	aQ = 0
aC:
	if base.B2i32(cs == 0)|base.B2i32(aQ == 0) != 0 {
		goto aD
	}
aE:
	cB = m.G1
	if cB == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cM = m.G1
	if cM == 1 {
		k = al
		l = z
		n = f
		o = R
		p = S
		q = w
		r = h
		s = i
		t = 2
		goto a
	}
	aT = aS
	goto ad
az:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	T = cr
	goto aA
aG:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aR
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = T
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aR
	aS = 0
	goto f
aB:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aQ = cz
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn6630(m, T)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aG
	}
	goto aE
aF:
	aS = T
	goto f
ae:
	if f == 0 {
		goto b
	}
	aU = f & 3
	if aU != 0 {
		goto b
	}
	am = aU
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4467(m, B, f)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		k = am
		l = z
		n = f
		o = R
		p = S
		q = w
		r = h
		s = i
		t = 3
		goto a
	}
	goto ah
q:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	U = c + 40
	goto r
s:
	m.StepsLeft = b - 1
	cT = Fn5541(m, U, j)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		k = x
		l = j
		n = U
		o = an
		p = G
		q = w
		r = h
		s = i
		t = 4
		goto a
	}
	ao = cT
	goto t
u:
	if ao == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	V = aW
	H = base.B2i32(aW != 2)
	goto v
w:
	if H != 0 {
		cY = *(*int32)(unsafe.Add(a, uint32(c)+40))
		A = cY
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a0 = H
	a1 = G
	a2 = w
	a3 = h
	a4 = i
	ax = cX
	goto M
y:
	m.StepsLeft = b - 1
	c0 = Fn7526(m, V)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		k = x
		l = j
		n = V
		o = H
		p = G
		q = A
		r = h
		s = i
		t = 5
		goto a
	}
	y = c0
	goto z
A:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ap != 0 {
		goto aH
	}
	aX = -1
aI:
	c5 = *(*int32)(unsafe.Add(a, uint32(ap+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	W = c5
	X = aX
	Y = c3
	I = c + 32
	goto B
aH:
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aX = c4 >> 15
	goto aI
C:
	aY = 1
	m.StepsLeft = b - 1
	c7 = Fn5417(m, A, X, W, 7, aY, I)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == aY {
		k = x
		l = j
		n = y
		o = W
		p = X
		q = A
		r = Y
		s = I
		t = 6
		goto a
	}
	J = c7
	goto D
E:
	aq = Y + 12
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = ar
	*(*int32)(unsafe.Add(a, uint32(aq))) = J
	*(*int32)(unsafe.Add(a, uint32(ar+4))) = J
	Z = base.B2i32(y == 0)
	as = ar
	at = aq
	goto F
G:
	if Z != 0 {
		aw = Z
		goto d
	}
	au = y & 3
	if au != 0 {
		aw = au
		goto d
	}
	av = au
	goto H
I:
	m.StepsLeft = b - 1
	Fn4467(m, A, y)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		k = x
		l = j
		n = y
		o = av
		p = as
		q = A
		r = at
		s = I
		t = 7
		goto a
	}
	goto J
K:
	aZ = y
	goto L
N:
	dg = *(*int32)(unsafe.Add(a, uint32(j+20)))
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax<<(uint(a5)%32) | a5
	aa = dh >> 15
	ay = c + 16
	az = dg
	goto O
P:
	a6 = 1
	m.StepsLeft = b - 1
	dj = Fn5417(m, B, aa, az, 41, a6, ay)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == a6 {
		k = x
		l = aa
		n = ay
		o = az
		p = a1
		q = a2
		r = a3
		s = a4
		t = 8
		goto a
	}
	ab = dj
	goto Q
R:
	a7 = x + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = a8
	*(*int32)(unsafe.Add(a, uint32(a7))) = ab
	*(*int32)(unsafe.Add(a, uint32(a8+4))) = ab
	goto b
S:
	m.G0 = c - -64
	goto T
}
func Fn5524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cb, cc, cd, ce, cf, d, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var h, I, J, an, aR, aS, aT, aU, aV, cp, cq, cr, cs, ct, cu, cv int32
	var e, cw, cx, aW, aX, aY, x, ao, S, r, ap, cy, T, aZ, cz, cA int32
	var a0, cB, cC, K, U, V, cD, a1, a2, cE, a3, a4, cF, cG, cH, cI int32
	var cJ, a5, cK, cL, W, a6, cM, cN, cO, cP, cQ, cR, cS, a7, cT, cU int32
	var X, cV, a8, aq, cW, cX, y, cY, a9, cZ, ba, c0, c1, c2, c3, c4 int32
	var c5, bb, c6, c7, c8, bc, c9, bd, be, z, da, bf, L, Y, bg, db int32
	var dc, bh, dd, de, df, dg, dh, bi, di, dj, Z, bj, dk, dl, dm, dn int32
	var do, dp, dq, bk, dr, ds, aa, dt, bl, ar, du, dv, A, dw, bm, dx int32
	var bn, dy, dz, dA, dB, dC, dD, bo, dE, dF, dG, bp, bq, dH, br, B int32
	var dI, bs, bt, C, N, i, dJ, dK, as, dL, dM, dN, dO, dP, at, dQ int32
	var dR, dS, O, bu, bv, dT, dU, dV, dW, dX, dY, dZ, bw, d0, bx, d1 int32
	var ab, ac, d2, by, au, d3, d4, u, d5, av, bz, d6, bA, bB, d7, d8 int32
	var d9, ea, eb, ec, aw, ed, ee, ef, bC, eg, bD, bE, s, eh, ei, ej int32
	var ek, f, el, D, em, en, eo, ep, eq, E, er, es, et, eu, ev, ew int32
	var c, bF, bG, ad, ax, ae, ex, ey, ez, eA, eB, eC, eD, ay, eE, az int32
	var eF, bH, bI, af, aA, eG, aB, aC, aD, bJ, eH, P, ag, ah, ai, aj int32
	var eI, bK, eJ, eK, aE, eL, aF, aG, aH, aI, aJ, eM, eN, bL, eO, bM int32
	var ak, eP, bN, bO, bP, bQ, bR, bS, eQ, eR, eS, eT, eU, eV, F, eW int32
	var eX, eY, bT, eZ, bU, e0, e1, e2, aK, e3, e4, bV, aL, e5, bW, bX int32
	var e6, aM, e7, aN, G, v, e8, e9, fa, Q, fb, fc, bY, bZ, fd, fe int32
	var ff, R, fg, b0, fh, fi, fj, fk, fl, fm, fn, b1, fo, fp, fq, fr int32
	var fs, ft, fu, b2, fv, fw, al, fx, b3, fy, fz, aO, fA, fB, fC, fD int32
	var fE, fF, b4, fG, fH, fI, fJ, fK, b5, fL, t, fM, fN, fO, fP, b6 int32
	var fQ, am, b7, fR, fS, fT, b8, fU, b9, H, fV, j, k, l, n, o int32
	var p, q, fW, fX, fY, fZ, f0, f1, g, f2, f3, f4 int32
	var f5, ca, aP, aQ int64
	w = 0
	cb = m.G1
	if cb == 2 {
		goto l
	}
	h = l0
	I = l1
	J = l2
	an = l3
	aR = w
	aS = w
	aT = w
	aU = w
	aV = w
	ca = 0
m:
	cp = m.G1
	if cp == 2 {
		goto n
	}
	e = w
o:
	cw = m.G1
	if cw == 0 {
		goto p
	}
	x = aR
	ao = aS
	S = aT
	r = aU
	ap = aV
q:
	cy = m.G1
	if cy == 0 {
		goto r
	}
	K = x
	U = ao
	V = ap
	aQ = ca
s:
	cD = m.G1
	if cD|U == 0 {
		goto t
	}
	cE = m.G1
	a3 = 0
	if base.B2i32(cE == a3)|base.B2i32(e == a3) != 0 {
		goto u
	}
	bd = K
v:
	be = U
	z = bd
w:
	da = m.G1
	if da == 0 {
		goto x
	}
	L = be
	Y = S
y:
	bg = 1
	db = m.G1
	if db|Y == 0 {
		B = L<<(uint(bg)%32) | bg
		goto z
	}
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	br = L
B:
	B = br
z:
	dI = m.G1
	if dI == 0 {
		goto C
	}
	C = I
	N = Y
	i = V
D:
	dJ = m.G1
	if dJ|i != 0 {
		goto E
	}
	bE = 1
	s = N<<(uint(bE)%32) | bE
F:
	eh = m.G1
	if eh == 0 {
		goto G
	}
H:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	f = z
J:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	bU = C
L:
	e0 = m.G1
	if e0 == 0 {
		goto M
	}
	aN = h
	G = bU
	v = B
N:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
	Q = aN
P:
	fb = m.G1
	fc = m.G1
	if fc != 0 {
		goto Q
	}
	bY = base.B2i32(Q != 2)
R:
	if bY != 0 {
		goto S
	}
	bZ = 1
T:
	if bZ != 0 {
		goto U
	}
	am = Q
	b7 = f
V:
	fR = m.G1
	if fR == 0 {
		goto W
	}
	b9 = b7
X:
	H = b9
b:
	fV = m.G1
	if fV == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 44
	cf = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	f5 = *(*int64)(unsafe.Add(a, uint32(d)+36))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = cg
	I = co
	J = ch
	an = ci
	aR = ck
	aS = cj
	aT = cl
	aU = cm
	aV = cn
	ca = f5
	goto m
a:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = q
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = aQ
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 44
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
	e = cv
	goto o
p:
	cx = m.G0
	aW = cx - 16
	m.G0 = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+80)))
	x = 10
	ao = aY
	S = aX
	r = aW
	ap = base.B2i32(aY == 0)
	goto q
r:
	if ap != 0 {
		H = x
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if T == 0 {
		H = x
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	cz = base.B2i32(aZ&32 == 0)
	if aZ&32 == 0 {
		goto Z
	}
	a0 = T + 12
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if cB == 0 {
		H = x
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	if cC <= 0 {
		H = x
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(S+96)))
	K = base.I32_wrap_i64(int64(uint64(aP) >> 32))
	U = base.B2i32(4611686018427387903 < uint64(aP))
	V = cz
	aQ = aP
	goto s
Z:
	cA = *(*int32)(unsafe.Add(a, uint32(T+20)))
	a0 = cA
	goto aa
t:
	a1 = 1
	a2 = K << (uint(a1) % 32)
	be = a2
	z = a2 | a1
	goto w
u:
	a4 = 0
	cF = m.G1
	if cF == 2 {
		goto ab
	}
	W = K
	a6 = a4
ac:
	cM = m.G1
	if cM == 2 {
		goto ad
	}
	a7 = a4
ae:
	cT = m.G1
	if cT == 0 {
		goto af
	}
	X = a6
ag:
	cV = m.G1
	a8 = 0
	if base.B2i32(cV == a8)|base.B2i32(a7 == a8) != 0 {
		goto ah
	}
	y = X
ai:
	cY = m.G1
	if cY == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c9 = m.G1
	if c9 == 1 {
		j = h
		k = I
		l = K
		n = U
		o = S
		p = V
		q = 0
		goto a
	}
	bd = bc
	goto v
ab:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(a5)))
	cL = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	W = cK
	a6 = cL
	goto ac
ak:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = W
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = X
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	bc = 0
	goto d
ad:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	a7 = cS
	goto ae
af:
	cU = *(*int32)(unsafe.Add(a, _consts[36]))
	X = cU
	goto ag
ah:
	aq = 1
	m.StepsLeft = b - 1
	cW = Fn3252(m, X, aq, aq)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == aq {
		goto ak
	}
	y = cW
	goto ai
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a9&16384 != 0 {
		goto al
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = W
	ba = 1
am:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = ba
	bc = y
	goto d
al:
	*(*int32)(unsafe.Add(a, uint32(y))) = a9&-16744449 | 32768
	ba = W
	goto am
x:
	bf = base.I32_wrap_i64(aQ)
	L = bf
	Y = base.B2i32(1073741823 < uint32(bf))
	goto y
A:
	bh = 0
	dd = m.G1
	if dd == 2 {
		goto an
	}
	Z = L
	bj = bh
ao:
	dk = m.G1
	if dk == 2 {
		goto ap
	}
	bk = bh
aq:
	dr = m.G1
	if dr == 0 {
		goto ar
	}
	aa = bj
as:
	dt = m.G1
	bl = 0
	if base.B2i32(dt == bl)|base.B2i32(bk == bl) != 0 {
		goto at
	}
	A = aa
au:
	dw = m.G1
	if dw == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bq = 1
	dH = m.G1
	if dH == bq {
		j = h
		k = I
		l = z
		n = L
		o = Y
		p = V
		q = bq
		goto a
	}
	br = bp
	goto B
an:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 8
	dh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(bi)))
	dj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	Z = di
	bj = dj
	goto ao
aw:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = Z
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = aa
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 8
	bp = 0
	goto e
ap:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bk = dq
	goto aq
ar:
	ds = *(*int32)(unsafe.Add(a, _consts[36]))
	aa = ds
	goto as
at:
	ar = 1
	m.StepsLeft = b - 1
	du = Fn3252(m, aa, ar, ar)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == ar {
		goto aw
	}
	A = du
	goto au
av:
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if bm&16384 != 0 {
		goto ax
	}
	dx = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = Z
	bn = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = bn
	bp = A
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(A))) = bm&-16744449 | 32768
	bn = Z
	goto ay
C:
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	bt = 1
	C = I<<(uint(bt)%32) | bt
	N = bs
	i = base.B2i32(bs+1073741824 < 0)
	goto D
E:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 2) != 0 {
		goto az
	}
	bD = N
aA:
	s = bD
	goto F
az:
	as = 0
	dL = m.G1
	if dL == 2 {
		goto aB
	}
	O = N
	bu = as
	bv = as
aC:
	dT = m.G1
	if dT == 2 {
		goto aD
	}
	bw = as
aE:
	d0 = m.G1
	if d0 == 0 {
		goto aF
	}
	ab = bu
	ac = bv
aG:
	d2 = m.G1
	by = 0
	if base.B2i32(d2 == by)|base.B2i32(bw == by) != 0 {
		goto aH
	}
	u = ab
aI:
	d5 = m.G1
	if d5 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eg = m.G1
	if eg == 1 {
		j = h
		k = C
		l = z
		n = B
		o = N
		p = i
		q = 2
		goto a
	}
	bD = bC
	goto aA
aB:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(at)))
	dR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(at)+8))
	O = dQ
	bu = dR
	bv = dS
	goto aC
aK:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = O
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = ac
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 12
	bC = 0
	goto f
aD:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bw = dZ
	goto aE
aF:
	bx = O >> 31
	d1 = *(*int32)(unsafe.Add(a, _consts[36]))
	ab = d1
	ac = bx ^ O - bx
	goto aG
aH:
	au = 1
	m.StepsLeft = b - 1
	d3 = Fn3252(m, ab, au, au)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == au {
		goto aK
	}
	u = d3
	goto aI
aJ:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if av&16384 != 0 {
		goto aL
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = ac
	bA = av
	bB = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = bB
	if O < 0 {
		goto aN
	}
aO:
	bC = u
	goto f
aL:
	bz = av&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(u))) = bz
	bA = bz
	bB = ac
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(u))) = bA & -8193
	goto aO
G:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(r))) = z
	goto H
I:
	m.StepsLeft = b - 1
	ej = Fn3065(m, 4, r)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		j = h
		k = C
		l = z
		n = B
		o = s
		p = i
		q = 3
		goto a
	}
	f = ej
	goto J
K:
	D = 0
	em = m.G1
	if em == 2 {
		goto aP
	}
	c = f
	bF = D
	bG = D
	ad = D
	ax = D
	ae = D
aQ:
	ex = m.G1
	if ex == 2 {
		goto aR
	}
	ay = D
aS:
	eE = m.G1
	if eE != 0 {
		goto aT
	}
	az = base.B2i32(c == 0)
aU:
	eF = m.G1
	if eF == 0 {
		goto aV
	}
	af = az
	aA = bG
aW:
	eG = m.G1
	if eG == 0 {
		goto aX
	}
	P = af
	ag = aA
	ah = ad
	ai = ax
	aj = ae
aY:
	eI = m.G1
	bK = 0
	if base.B2i32(eI == bK)|base.B2i32(ay == bK) != 0 {
		goto aZ
	}
	aE = ag
a0:
	eL = m.G1
	if eL == 0 {
		goto a1
	}
a2:
	aF = P
	aG = aE
	aH = ah
	aI = ai
	aJ = aj
g:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(ay == 1) != 0 {
		goto a3
	}
	bM = c
a4:
	ak = bM
c:
	eP = m.G1
	if eP == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eZ = m.G1
	if eZ == 1 {
		j = h
		k = C
		l = f
		n = B
		o = s
		p = i
		q = 4
		goto a
	}
	bU = bT
	goto L
aP:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 24
	eq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(E)))
	es = *(*int32)(unsafe.Add(a, uint32(E)+4))
	et = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c = er
	bF = es
	bG = ew
	ad = et
	ax = eu
	ae = ev
	goto aQ
i:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bS
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bR
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 24
	bT = 0
	goto h
aR:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ay = eD
	goto aS
aT:
	az = bF
	goto aU
aV:
	if az != 0 {
		ak = c
		goto c
	}
	if c&3 != 0 {
		ak = c
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = bH & 2048
	if bI != 0 {
		ak = c
		goto c
	}
	af = bH & 16789504
	aA = bI
	goto aW
aX:
	if af != 0 {
		aF = af
		aG = aA
		aH = ad
		aI = ax
		aJ = ae
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aC = c + 16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD <= aB {
		aF = aB
		aG = aD
		aH = ad
		aI = aC
		aJ = ae
		goto g
	}
	bJ = c + 20
	eH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	P = aB
	ag = aD
	ah = eH
	ai = aC
	aj = bJ
	goto aY
aZ:
	m.StepsLeft = b - 1
	eJ = Fn4613(m, ah, P, 4, ag)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		bN = P
		bO = ag
		bP = ah
		bQ = ai
		bR = aj
		bS = 0
		goto i
	}
	aE = eJ
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(ai))) = P
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE
	goto a2
a3:
	m.StepsLeft = b - 1
	eN = Fn6077(m, c)
	a = m.M
	b = m.StepsLeft
	bL = 1
	eO = m.G1
	if eO == bL {
		bN = aF
		bO = aG
		bP = aH
		bQ = aI
		bR = aJ
		bS = bL
		goto i
	}
	bM = eN
	goto a4
a5:
	bT = ak
	goto h
M:
	e1 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+80)))
	aK = *(*int32)(unsafe.Add(a, uint32(e2+8)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+1)))
	if e3&32 != 0 {
		goto a6
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aK+20)))
	bV = e4
a7:
	aL = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	bW = 0
	bX = base.B2i32(e5&32 == bW)
	if bX == bW {
		goto a8
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aL+20)))
	aM = e6
a9:
	e7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = aM
	G = bX
	v = e7
	goto N
a6:
	bV = aK + 12
	goto a7
a8:
	aM = aL + 12
	goto a9
O:
	m.StepsLeft = b - 1
	e9 = Fn4760(m, v, f)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		j = aN
		k = G
		l = f
		n = v
		o = s
		p = i
		q = 5
		goto a
	}
	Q = e9
	goto P
Q:
	bY = G
	goto R
S:
	bZ = fb
	goto T
U:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 6) != 0 {
		goto ba
	}
	R = Q
bb:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 7) != 0 {
		goto bc
	}
	t = f
bd:
	fM = m.G1
	if fM == 0 {
		goto be
	}
bf:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 8) != 0 {
		goto bg
	}
	b6 = R
bh:
	fQ = m.G1
	if fQ == 0 {
		H = t
		goto b
	}
	am = b6
	b7 = t
	goto V
ba:
	m.StepsLeft = b - 1
	fe = Fn5546(m, J, an, v, f)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		j = Q
		k = G
		l = f
		n = v
		o = s
		p = i
		q = 6
		goto a
	}
	R = fe
	goto bb
bc:
	b0 = 0
	fh = m.G1
	if fh == 2 {
		goto bi
	}
	b1 = b0
bj:
	fo = m.G1
	if fo == 2 {
		goto bk
	}
	b2 = b0
bl:
	fv = m.G1
	if fv == 0 {
		goto bm
	}
	al = b1
bn:
	fx = m.G1
	b3 = 0
	if base.B2i32(fx == b3)|base.B2i32(b2 == b3) != 0 {
		goto bo
	}
	aO = al
bp:
	fA = m.G1
	if fA == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fL = m.G1
	if fL == 1 {
		j = R
		k = G
		l = f
		n = v
		o = s
		p = i
		q = 7
		goto a
	}
	t = b5
	goto bd
bi:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	b1 = fn
	goto bj
br:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + b4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = al
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + b4
	b5 = 0
	goto j
bk:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	b2 = fu
	goto bl
bm:
	fw = *(*int32)(unsafe.Add(a, _consts[17]))
	al = fw
	goto bn
bo:
	m.StepsLeft = b - 1
	fy = Fn4463(m, al, 8, 40)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		goto br
	}
	aO = fy
	goto bp
bq:
	*(*int64)(unsafe.Add(a, uint32(aO+12))) = 2
	b5 = aO
	goto j
be:
	if t == 0 {
		goto k
	}
	if t&3 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 0
k:
	goto bf
bg:
	m.StepsLeft = b - 1
	fO = Fn3077(m, R, t)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		j = R
		k = G
		l = t
		n = v
		o = s
		p = i
		q = 8
		goto a
	}
	b6 = fO
	goto bh
W:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if fS&32 != 0 {
		goto bs
	}
	fT = *(*int32)(unsafe.Add(a, uint32(am+20)))
	b8 = fT
bt:
	fU = *(*int32)(unsafe.Add(a, uint32(b8+20)))
	b9 = fU
	goto X
bs:
	b8 = am + 12
	goto bt
Y:
	m.G0 = r + 16
	m.StepsLeft = b
	return H
}
func Fn5560(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, bm, bn, bo, bp, bq, K, br, bs, bt, d, f, ao, bu, bv, bw int32
	var bx, by, bz, bA, L, bB, k, bC, N, bD, bE, ap, v, bF, O, aq int32
	var bG, bH, P, ar, bI, bJ, Q, as, bK, bL, at, w, bM, R, x, bN int32
	var c, i, bO, au, bP, bQ, av, aw, bR, bS, ax, bT, ay, bU, az, bV int32
	var bW, S, aA, aB, bX, aC, bY, bZ, aD, b0, b1, T, b2, U, V, W int32
	var aE, b3, b4, b5, b6, y, z, X, b7, aF, Y, b8, b9, ca, cb, cc int32
	var Z, cd, ce, cf, aa, aG, ab, cg, ch, ci, cj, ck, cl, cm, l, cn int32
	var co, n, A, ac, cp, aH, aI, cq, cr, o, cs, p, ct, ad, ae, cu int32
	var aJ, cv, cw, j, cx, cy, cz, cA, cB, q, cC, cD, cE, aK, cF, B int32
	var C, D, cG, cH, cI, cJ, cK, cL, af, cM, cN, cO, aL, cP, E, cQ int32
	var cR, aM, cS, aN, cT, F, r, aO, cU, aP, cV, cW, ag, cX, cY, ah int32
	var cZ, aQ, c0, c1, G, s, aR, c2, aS, c3, c4, H, aT, c5, aU, c6 int32
	var c7, I, t, aV, c8, aW, c9, da, ai, aX, db, aY, dc, dd, g, e int32
	var h, de, aZ, df, a0, dg, dh, a1, aj, ak, a2, di, dj, a3, al, a4 int32
	var a5, a6, dk, a7, dl, dm, a8, u, dn, a9, J, do, ba, bb, dp, dq int32
	var dr, ds, dt, du, am, dv, dw, dx int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	an = 0
	bm = m.G1
	if bm == 2 {
		goto m
	}
	d = l0
	f = l1
	ao = an
n:
	bu = m.G1
	if bu == 2 {
		goto o
	}
	L = an
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	c = f
	i = ao
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	y = d
	z = c
	X = i
t:
	b7 = m.G1
	aF = 0
	if base.B2i32(b7 == aF)|base.B2i32(L == aF) != 0 {
		goto u
	}
	E = z
v:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(L == 1) != 0 {
		goto w
	}
	aN = y
x:
	cT = m.G1
	if cT == 0 {
		goto y
	}
	F = aN
	r = E
	aO = X
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	G = F
	s = r
	aR = aO
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	I = G
	t = s
	aV = aR
D:
	c8 = m.G1
	if c8 == 0 {
		goto E
	}
	g = I
	e = t
	h = aV
a:
	de = m.G1
	if de == 0 {
		goto F
	}
	a8 = h
G:
	u = a8
b:
	dn = m.G1
	if dn != 0 {
		goto H
	}
	a9 = 1
I:
	J = a9
d:
	do = m.G1
	if do == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 12
	bq = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	bs = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d = br
	f = bt
	ao = bs
	goto n
f:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bb
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(am))) = y
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = X
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	m.StepsLeft = b
	return 0
o:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	L = bA
	goto p
q:
	k = 0
	bC = m.G0
	N = bC - 16
	if f == k {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if bD&31 != 20 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f+16)))
	x = bE
g:
	bN = *(*int32)(unsafe.Add(a, uint32(x+12)))
	c = x
	i = bN - 4
	goto r
e:
	if 44799 < uint32(f) {
		goto K
	}
	ap = 8
L:
	v = int32(uint32(f) >> (uint(ap) % 32))
	if v == 0 {
		R = k
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(bF) <= uint32(v) {
		R = k
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = O
	aq = O + 20
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if bG&1 == 0 {
		goto M
	}
	P = aq
N:
	ar = int32(uint32(v) >> 9)
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(bI) <= uint32(ar) {
		w = k
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(bJ+ar<<2)))
	if Q == 0 {
		w = k
		goto i
	}
	as = Q + 20
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(Q+16))))
	if bK&1 != 0 {
		goto O
	}
	bL = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bL
P:
	w = at + v&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = N + 12
	if w == 0 {
		goto Q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w+4)))
	R = bM
h:
	x = R
	goto g
K:
	ap = 12
	goto L
M:
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	P = bH
	goto N
O:
	at = as
	goto P
Q:
	x = 0
	goto g
s:
	switch i {
	case 0:
		goto R
	default:
		g = d
		e = c
		h = i
		goto a
	case 3:
		F = d
		r = c
		aO = i
		goto z
	case 5:
	case 8:
		goto S
	case 11:
		I = d
		t = c
		aV = i
		goto D
	case 14:
		G = d
		s = c
		aR = i
		goto B
	}
	aD = c + 16
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b0&32 != 0 {
		goto T
	}
	T = aD
U:
	be = *(*int64)(unsafe.Add(a, uint32(T)))
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(T+8))))
	b2 = base.B2i32(be^7165064701932827509|(bf^107) != 0)
	if be^7165064701932827509|(bf^107) != 0 {
		g = d
		e = c
		h = b2
		goto a
	}
	U = 1
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bg = *(*int64)(unsafe.Add(a, uint32(V+16)))
	if bg&1 == 0 {
		goto V
	}
	W = V + 17
W:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if aE&4096 != 0 {
		J = U
		goto d
	}
	b3 = aE | 4096
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(b3)
	b4 = *(*int32)(unsafe.Add(a, _consts[63]))
	b5 = *(*int32)(unsafe.Add(a, _consts[64]))
	if int32(uint32(b5)>>4)&1 == 0 {
		J = U
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V+32)))
	y = b4 + 692
	z = b6
	X = U
	goto t
S:
	az = c + 16
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bV&32 != 0 {
		goto X
	}
	S = az
Y:
	bc = *(*int64)(unsafe.Add(a, uint32(S)))
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(S+8))))
	aA = base.B2i32(bc^7088495863393971817|(bd^1801678700) != 0)
	if bc^7088495863393971817|(bd^1801678700) != 0 {
		g = d
		e = c
		h = aA
		goto a
	}
	aB = 4
	bX = *(*int32)(unsafe.Add(a, uint32(d+aB)))
	aC = bX + 85
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bZ = bY | aB
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bZ)
	u = aA
	goto b
R:
	au = c + 16
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bP&32 != 0 {
		goto Z
	}
	av = au
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	bR = base.B2i32(aw != 1717658988)
	if aw != 1717658988 {
		g = d
		e = c
		h = bR
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ax = bS + 85
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ay = 1
	bU = bT | ay
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bU)
	m.StepsLeft = b
	return ay
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bQ
	goto aa
X:
	bW = *(*int32)(unsafe.Add(a, uint32(az)))
	S = bW
	goto Y
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	T = b1
	goto U
V:
	W = base.I32_wrap_i64(bg)
	goto W
u:
	Y = 0
	b8 = m.G1
	if b8 == 2 {
		goto ab
	}
	aa = z
	aG = Y
	ab = Y
ac:
	cg = m.G1
	if cg == 2 {
		goto ad
	}
	l = Y
ae:
	cn = m.G1
	if cn == 0 {
		goto af
	}
	A = aa
	ac = aG
ag:
	cp = m.G1
	aH = 0
	if base.B2i32(cp == aH)|base.B2i32(l == aH) != 0 {
		goto ah
	}
	o = A
ai:
	cs = m.G1
	if cs != 0 {
		goto aj
	}
	p = base.B2i32(o&1 == 0)
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
	ae = o
am:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 1) != 0 {
		goto an
	}
ao:
	cw = m.G1
	if cw == 0 {
		goto ap
	}
	j = ae
aq:
	cx = m.G1
	if cx == 0 {
		goto ar
	}
as:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 2) != 0 {
		goto at
	}
au:
	cB = m.G1
	if cB == 0 {
		goto av
	}
	q = j
j:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(l == 3) != 0 {
		goto aw
	}
	aK = q
ax:
	cF = m.G1
	if cF == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cP = m.G1
	if cP == 1 {
		ba = z
		bb = 0
		goto f
	}
	E = aL
	goto v
ab:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(Z)))
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = cd
	aG = cf
	ab = ce
	goto ac
c:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = D
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(af))) = B
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = C
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	aL = 0
	goto k
ad:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	l = cm
	goto ae
af:
	co = m.G0
	n = co - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	A = n + 8 | 1
	ac = n
	goto ag
ah:
	aI = 0
	m.StepsLeft = b - 1
	cq = Fn7513(m, 18691688, A, aI)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		B = A
		C = ab
		D = aI
		goto c
	}
	o = cq
	goto ai
aj:
	p = ab
	goto ak
al:
	if p != 0 {
		j = o
		goto aq
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o&-2)))
	if ad&255 == 14 {
		q = ad
		goto j
	}
	ae = ad
	goto am
an:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cv = m.G1
	if cv == aJ {
		B = ae
		C = p
		D = aJ
		goto c
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if j == 0 {
		goto l
	}
	if j&2 != 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if cy&31 == 20 {
		q = j
		goto j
	}
l:
	goto as
at:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		B = j
		C = p
		D = 2
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	cD = Fn7932(m, q)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		B = q
		C = p
		D = 3
		goto c
	}
	aK = cD
	goto ax
ay:
	m.G0 = ac + 16
	aL = aK
	goto k
w:
	m.StepsLeft = b - 1
	cR = Fn7500(m, y, E)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cS = m.G1
	if cS == aM {
		ba = E
		bb = aM
		goto f
	}
	aN = cR
	goto x
y:
	m.StepsLeft = b
	return 1
A:
	aP = r + 16
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if cV&32 != 0 {
		goto az
	}
	ag = aP
aA:
	cX = *(*int32)(unsafe.Add(a, uint32(ag+3)))
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = cX ^ 1701011826 | (cY ^ 1920229219)
	if ah != 0 {
		g = F
		e = r
		h = ah
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aQ = cZ + 85
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	c1 = c0 | 8
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(c1)
	u = ah
	goto b
az:
	cW = *(*int32)(unsafe.Add(a, uint32(aP)))
	ag = cW
	goto aA
C:
	aS = s + 16
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if c3&32 != 0 {
		goto aB
	}
	H = aS
aC:
	bh = *(*int64)(unsafe.Add(a, uint32(H)))
	bi = *(*int64)(unsafe.Add(a, uint32(H+8)))
	bj = int64(*(*uint16)(unsafe.Add(a, uint32(H+16))))
	aT = base.B2i32(bh^6878251652255869303|(bi^8103508940177043049)|(bj^29556) != 0)
	if bh^6878251652255869303|(bi^8103508940177043049)|(bj^29556) != 0 {
		g = G
		e = s
		h = aT
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	aU = c5 + 85
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	c7 = c6 | 16
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(c7)
	u = aT
	goto b
aB:
	c4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	H = c4
	goto aC
E:
	aW = t + 16
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if c9&32 != 0 {
		goto aD
	}
	ai = aW
aE:
	bk = *(*int64)(unsafe.Add(a, uint32(ai)))
	bl = *(*int64)(unsafe.Add(a, uint32(ai+7)))
	aX = base.B2i32(bk^8457604405161386339|(bl^8678263169046901621) != 0)
	if bk^8457604405161386339|(bl^8678263169046901621) != 0 {
		g = I
		e = t
		h = aX
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aY = db + 85
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	dd = dc | 32
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(dd)
	u = aX
	goto b
aD:
	da = *(*int32)(unsafe.Add(a, uint32(aW)))
	ai = da
	goto aE
F:
	aZ = 0
	df = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if df == 13 {
		goto aF
	}
	a6 = 0
aG:
	if a6 == 0 {
		J = aZ
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a7 = dk + 85
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	dm = dl | 64
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(dm)
	a8 = aZ
	goto G
aF:
	a0 = e + 16
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dg&32 != 0 {
		goto aH
	}
	a1 = a0
aI:
	aj = a1
	ak = 16876361
	a2 = 13
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a3 = di - dj
	if a3 != 0 {
		a5 = a3
		goto aK
	}
	al = 1
	a4 = a2 - al
	if a4 != 0 {
		aj = aj + al
		ak = ak + al
		a2 = a4
		goto aJ
	}
	a5 = 0
aK:
	a6 = base.B2i32(a5 == 0)
	goto aG
aH:
	dh = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = dh
	goto aI
H:
	a9 = u
	goto I
J:
	m.StepsLeft = b
	return J
}
func Fn5626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aH, aI, aJ, aK, aL, g, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var k, F, r, l, p, i, ab, ac, ad, aV, aW, aX, aY, aZ, a0, a1 int32
	var G, a2, a3, d, H, ae, e, s, n, j, af, a4, t, I, a5, ag int32
	var u, J, v, K, ah, L, a6, ai, N, w, O, a7, aj, ak, a8, P int32
	var a9, al, x, Q, y, z, ba, A, R, am, bb, bc, B, C, S, an int32
	var bd, be, ao, D, T, f, bf, ap, bg, bh, c, bi, bj, aq, ar, as int32
	var bk, bl, at, au, av, U, V, bm, aw, bn, bo, o, W, bp, E, X int32
	var bq, ax, br, ay, Y, bs, Z, bt, bu, bv, bw, az, bx, aa, aA, aB int32
	var by, bz, aC, aD, aE, aF, bA, bB, bC, bD, bE, bF, h, bG, bH, bI int32
	var aG int64
	_ = ba
	q = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	k = l0
	F = l1
	r = l2
	l = l3
	p = l4
	i = l5
	ab = q
	ac = q
	ad = q
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	G = q
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	D = ab
	T = ac
	f = ad
l:
	bf = m.G1
	ap = 0
	if base.B2i32(bf == ap)|base.B2i32(G == ap) != 0 {
		goto m
	}
	c = T
n:
	bi = m.G1
	if bi == 0 {
		goto o
	}
	U = l
	V = D
p:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(G == 1) != 0 {
		goto q
	}
r:
	bo = m.G1
	if bo == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 36
	aL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = aM
	F = aU
	r = aN
	l = aO
	p = aP
	i = aQ
	ab = aR
	ac = aS
	ad = aT
	goto h
d:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aF
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = f
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 36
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
	G = a1
	goto j
k:
	a3 = m.G0
	d = a3 - 16
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	ae = 8
	e = *(*int32)(unsafe.Add(a, uint32(r+ae)))
	s = *(*int32)(unsafe.Add(a, uint32(i+60)))
	n = *(*int32)(unsafe.Add(a, uint32(s+ae)))
	j = *(*int32)(unsafe.Add(a, uint32(i+112)))
	af = n + j<<2
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(a4) <= uint32(e) {
		goto u
	}
	ai = j - 8
	if uint32(j) < uint32(ai) {
		goto v
	}
	N = ai
w:
	w = j
	O = af - 4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = base.B2i32(uint32(w) <= uint32(N))
	if uint32(w) <= uint32(N) {
		P = a7
		goto b
	}
	aj = w - 1
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	a8 = base.B2i32(uint32(e) < uint32(ak))
	if uint32(e) < uint32(ak) {
		w = aj
		O = O - 4
		goto x
	}
	B = aj
	C = a8
c:
	*(*int32)(unsafe.Add(a, uint32(i+112))) = B
	S = C
e:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	if bd&16 != 0 {
		goto y
	}
	ao = an
z:
	D = ao + 44
	T = S
	f = d
	goto l
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	al = *(*int32)(unsafe.Add(a, uint32(s+8)))
	x = 0
	Q = a9 - 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(uint32(Q-x)>>1) + x
	z = *(*int32)(unsafe.Add(a, uint32(al+y<<2)))
	if e == z {
		goto B
	}
	ba = base.B2i32(uint32(z) < uint32(e))
	if uint32(z) < uint32(e) {
		goto C
	}
	A = x
D:
	if uint32(z) < uint32(e) {
		goto E
	}
	R = y - 1
F:
	if uint32(A) <= uint32(R) {
		x = A
		Q = R
		goto A
	}
	am = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am + H
	bb = *(*int32)(unsafe.Add(a, uint32(al+am<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e - bb
G:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	B = bc - H
	C = P
	goto c
u:
	t = j + 1
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(I) <= uint32(t) {
		S = n
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t<<2+n)))
	if uint32(e) < uint32(a5) {
		S = n
		goto e
	}
	ag = j + 9
	if uint32(ag) < uint32(I) {
		goto H
	}
	u = I
I:
	if uint32(u) <= uint32(t) {
		P = n
		goto b
	}
	J = n + j<<2 + 4
	v = t
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(e) < uint32(K) {
		goto K
	}
	ah = base.B2i32(e != K)
	if ah == 0 {
		goto L
	}
	L = v + 1
	a6 = base.B2i32(u != L)
	if u != L {
		J = J + 4
		v = L
		goto J
	}
	P = a6
	goto b
H:
	u = ag
	goto I
K:
	B = v - 1
	C = K
	goto c
L:
	B = v
	C = ah
	goto c
v:
	N = 0
	goto w
B:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = H + y
	goto G
C:
	A = y + 1
	goto D
E:
	R = Q
	goto F
y:
	be = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ao = be
	goto z
m:
	m.StepsLeft = b - 1
	bg = Fn5418(m, D, 36)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		aC = l
		aD = D
		aE = T
		aF = 0
		goto d
	}
	c = bg
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	bj = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aq = bj + 68
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + 1
	aG = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = aG
	*(*int64)(unsafe.Add(a, uint32(c+16))) = aG
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ar
	as = c + 32
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bl = bk & 192
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bl)
	if l != 0 {
		goto M
	}
	at = c
N:
	if p != 0 {
		goto O
	}
	au = c
P:
	if l != 0 {
		goto Q
	}
	av = p
R:
	U = av
	V = at
	goto p
M:
	at = l
	goto N
O:
	au = p
	goto P
Q:
	av = au
	goto R
q:
	m.StepsLeft = b - 1
	Fn5601(m, k, f, r, V, U, i)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bn = m.G1
	if bn == aw {
		aC = U
		aD = V
		aE = c
		aF = aw
		goto d
	}
	goto r
s:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o == 0 {
		goto a
	}
	W = o
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	E = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if bp&-2 == 2 {
		goto T
	}
	if E != 0 {
		W = E
		goto S
	}
a:
	bw = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bw != 0 {
		goto U
	}
	aa = o
V:
	if aa == 0 {
		goto f
	}
	aA = F + 12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = aa
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(aA))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(bz+8))) = aB
f:
	m.G0 = f + 16
	goto t
T:
	if E != 0 {
		goto W
	}
X:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if br&-2 != 2 {
		goto Y
	}
	Z = o
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if bt != 23 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if c == bv {
		goto f
	}
	goto a
W:
	X = E
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	if bq&-2 == 2 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if ax != 0 {
		X = ax
		goto aa
	}
	goto X
Y:
	ay = o
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bs&-2 != 2 {
		ay = Y
		goto ab
	}
	Z = Y
	goto Z
U:
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(az+4))) = c
	*(*int32)(unsafe.Add(a, uint32(c+8))) = az
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	bx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = bx
	goto V
}
func Fn5913(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, bz, bA, bB, bC, bD, w, bE, bF, bG, bH, x, y, aK, aL, bI int32
	var bJ, bK, bL, bM, bN, bO, g, bP, bQ, aM, c, L, bR, N, bS, aN int32
	var aO, aP, aQ, ao, ap, bT, aR, aS, bU, bV, bW, bX, bY, aq, bZ, aT int32
	var b0, b1, b2, b3, b4, b5, b6, aU, b7, aV, b8, O, b9, aW, aX, ca int32
	var cb, q, cc, aY, aZ, a0, cd, a1, ce, cf, cg, ch, ci, cj, ck, ar int32
	var cl, cm, cn, as, co, at, cp, h, d, cq, P, cr, a2, cs, z, ct int32
	var a3, au, cu, cv, a4, cw, av, cx, Q, a5, cy, a6, cz, R, S, cA int32
	var aw, cB, cC, cD, cE, cF, A, cG, cH, cI, cJ, cK, cL, ax, T, U int32
	var V, a7, a8, cM, cN, cO, cP, cQ, cR, cS, ay, cT, cU, az, a9, cV int32
	var cW, cX, W, X, aA, cY, ba, bb, cZ, c0, s, c1, c2, bc, Y, Z int32
	var aB, c3, bd, be, bf, c4, bg, bh, bi, bj, c5, bk, c6, c7, bl, bm int32
	var bn, bo, c8, c9, da, db, dc, dd, B, de, df, dg, bp, dh, f, di int32
	var bq, dj, br, bs, aC, aD, dk, dl, dm, aa, ab, aE, dn, do, dp, aF int32
	var dq, F, G, C, dr, ac, ad, ds, dt, du, dv, dw, ae, af, dx, bt int32
	var dy, dz, aG, dA, i, H, bu, dB, I, dC, dD, dE, dF, dG, aH, dH int32
	var J, dI, ag, ah, dJ, dK, dL, dM, dN, ai, dO, bv, dP, dQ, bw, e int32
	var dR, j, k, l, n, dS, dT, dU, dV, dW, dX, D, dY, dZ, d0 int32
	var d1, aj, aI, ak, d2, d3, v, bx, by, t, u, al, o int64
	var d4, r, d5, K, aJ, E, am, p float64
	an = 0
	bz = m.G1
	if bz == 2 {
		goto i
	}
	x = l0
	y = l1
	aK = an
	aL = an
	aj = 0
	r = float64(0)
j:
	bI = m.G1
	if bI == 2 {
		goto k
	}
	g = an
l:
	bP = m.G1
	if bP == 0 {
		goto m
	}
	c = aK
	L = aL
n:
	bR = m.G1
	if bR == 0 {
		goto o
	}
	N = L
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	ao = x
	ap = y
	ak = aj
r:
	bT = m.G1
	aR = 0
	if base.B2i32(bT == aR)|base.B2i32(g == aR) != 0 {
		goto s
	}
	at = ao
t:
	cp = m.G1
	if cp == 0 {
		e = at
		goto a
	}
	h = at
	d = ap
	u = ak
u:
	cq = m.G1
	if cq != 0 {
		goto v
	}
	P = base.B2i32(d == 0)
w:
	cr = m.G1
	if cr == 0 {
		goto x
	}
	z = P
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	au = z
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	av = h
C:
	cx = m.G1
	if cx == 0 {
		e = av
		goto a
	}
	Q = av
	a5 = au
D:
	cy = m.G1
	if cy == 0 {
		goto E
	}
	R = d
	S = a5
	K = r
F:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	f = R
H:
	di = m.G1
	if di == 0 {
		goto I
	}
	aC = Q
	aD = S
J:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
L:
	dm = m.G1
	if dm == 0 {
		goto M
	}
	aa = aC
	ab = f
	aE = aD
	aJ = K
N:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
	aF = aa
P:
	dq = m.G1
	if dq == 0 {
		e = aF
		goto a
	}
	F = aF
	G = ab
	C = aE
	E = aJ
c:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	ac = F
	ad = G
R:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	du = m.G1
	if du == 0 {
		goto U
	}
	ae = ac
	af = ad
V:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(g == 6) != 0 {
		goto W
	}
	aG = ae
X:
	dA = m.G1
	if dA == 0 {
		e = aG
		goto a
	}
	i = aG
	H = af
	bu = C
	al = u
	am = E
Y:
	dB = m.G1
	if dB != 0 {
		goto Z
	}
	I = base.B2i32(i == 0)
aa:
	dC = m.G1
	if dC == 0 {
		goto ab
	}
ac:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 7) != 0 {
		goto ad
	}
	aH = i
ae:
	dH = m.G1
	if dH == 0 {
		e = aH
		goto a
	}
	J = aH
d:
	dI = m.G1
	if dI == 0 {
		goto af
	}
	ag = J
	ah = H
ag:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
ai:
	dL = m.G1
	if dL == 0 {
		goto aj
	}
	ai = ag
ak:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
	bw = ai
am:
	e = bw
a:
	dR = m.G1
	if dR == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 32
	bD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	bF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d1 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	d4 = *(*float64)(unsafe.Add(a, uint32(w)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = bE
	y = bH
	aK = bF
	aL = bG
	aj = d1
	r = d4
	goto j
b:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = n
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = o
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = p
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 32
	m.StepsLeft = b
	return 0
k:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	g = bO
	goto l
m:
	bQ = m.G0
	aM = bQ - 32
	m.G0 = aM
	c = aM
	L = base.B2i32(x&1 == 0)
	goto n
o:
	if L != 0 {
		i = x
		H = y
		bu = L
		al = aj
		am = r
		goto Y
	}
	N = base.B2i32(y&1 == 0)
	goto p
q:
	if N != 0 {
		h = x
		d = y
		u = aj
		goto u
	}
	aN = 1
	aO = y >> (uint(aN) % 32)
	aI = base.I64_extend_i32_s(aO) * base.I64_extend_i32_s(x>>(uint(aN)%32))
	aP = base.B2i32(2147483647 < uint64(aI+1073741824))
	if aP != 0 {
		ao = aP
		ap = aO
		ak = aI
		goto r
	}
	aQ = 1
	e = base.I32_wrap_i64(aI)<<(uint(aQ)%32) | aQ
	goto a
s:
	aS = 0
	bU = m.G1
	if bU == 2 {
		goto ao
	}
	v = ak
	aT = aS
	bx = 0
ap:
	b0 = m.G1
	if b0 == 2 {
		goto aq
	}
	aU = aS
ar:
	b7 = m.G1
	if b7 == 0 {
		goto as
	}
	O = aT
	t = bx
at:
	b9 = m.G1
	aW = 0
	if base.B2i32(b9 == aW)|base.B2i32(aU == aW) != 0 {
		goto au
	}
	q = O
av:
	cc = m.G1
	if cc == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	co = m.G1
	if co == 1 {
		j = ao
		k = ap
		l = N
		o = ak
		p = r
		n = 0
		goto b
	}
	at = as
	goto t
ao:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 20
	bY = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bY)))
	d2 = *(*int64)(unsafe.Add(a, uint32(aq)))
	d3 = *(*int64)(unsafe.Add(a, uint32(aq)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	v = d2
	aT = bZ
	bx = d3
	goto ap
ax:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = v
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(ar)+12)) = t
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	as = 0
	goto e
aq:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aU = b6
	goto ar
as:
	if !(uint64(v+1073741824) <= 2147483647) {
		by = v >> 63
		b8 = *(*int32)(unsafe.Add(a, _consts[36]))
		O = b8
		t = by ^ v - by
		goto at
	}
	aV = 1
	as = base.I32_wrap_i64(v)<<(uint(aV)%32) | aV
	goto e
au:
	aX = 1
	m.StepsLeft = b - 1
	ca = Fn3252(m, O, 2, aX)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aX {
		goto ax
	}
	q = ca
	goto av
aw:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if aY&16384 != 0 {
		goto ay
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int64)(unsafe.Add(a, uint32(cd))) = t
	if 4294967296 <= uint64(t) {
		goto az
	}
	a1 = base.B2i32(base.I32_wrap_i64(t) != 0)
aA:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = a1
aB:
	if v < 0 {
		goto aC
	}
aD:
	as = q
	goto e
ay:
	*(*int64)(unsafe.Add(a, uint32(q+12))) = t
	if base.I32_wrap_i64(t) != 0 {
		goto aE
	}
	aZ = 0
aF:
	if 4294967296 <= uint64(t) {
		goto aG
	}
	a0 = aZ
aH:
	*(*int32)(unsafe.Add(a, uint32(q))) = aY&-16744449 | a0
	goto aB
aE:
	aZ = 32768
	goto aF
aG:
	a0 = 65536
	goto aH
az:
	a1 = 2
	goto aA
aC:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ce & -8193
	goto aD
v:
	P = N
	goto w
x:
	if P != 0 {
		F = h
		G = d
		C = P
		E = r
		goto c
	}
	a2 = d & 2
	if a2 != 0 {
		F = h
		G = d
		C = a2
		E = r
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	z = cs&31 - 4
	goto y
z:
	switch z {
	case 0:
		Q = h
		a5 = z
		goto D
	default:
		F = h
		G = d
		C = z
		E = r
		goto c
	case 6:
	case 10:
		aa = h
		ab = d
		aE = z
		aJ = r
		goto N
	}
	a3 = h - 1
	switch a3 {
	case 0:
		e = h
		goto a
	default:
	case 2:
		goto aI
	}
	au = a3
	goto A
aI:
	e = d
	goto a
B:
	m.StepsLeft = b - 1
	cv = Fn3315(m, d, h)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cw = m.G1
	if cw == a4 {
		j = h
		k = d
		l = au
		o = u
		p = r
		n = a4
		goto b
	}
	av = cv
	goto C
E:
	d5 = *(*float64)(unsafe.Add(a, uint32(d+12)))
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a6
	cz = *(*int32)(unsafe.Add(a, _consts[37]))
	R = a6
	S = cz
	K = d5
	goto F
G:
	aw = 0
	cB = m.G1
	if cB == 2 {
		goto aJ
	}
	ax = R
	T = S
	U = 4
	V = 20
	a7 = aw
	a8 = aw
aK:
	cM = m.G1
	if cM == 2 {
		goto aL
	}
	ay = aw
aM:
	cT = m.G1
	if cT == 0 {
		goto aN
	}
	W = ax
	X = a7
	aA = a8
aO:
	cY = m.G1
	ba = 0
	if base.B2i32(cY == ba)|base.B2i32(ay == ba) != 0 {
		goto aP
	}
	s = W
aQ:
	c1 = m.G1
	c2 = m.G1
	if c2 != 0 {
		goto aR
	}
	bc = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if s&3 != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if Y&31 != 26 {
		goto f
	}
	if Y&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Y & -131078
	be = Y
	bf = bc
aS:
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	bg = be
	bh = bf
	bi = base.B2i32(c4&64 == 0)
aT:
	if bi != 0 {
		goto aU
	}
	bj = 1
aV:
	if bj != 0 {
		goto aW
	}
aX:
	c7 = m.G1
	if c7 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dh = m.G1
	if dh == 1 {
		j = Q
		k = R
		l = S
		o = u
		p = K
		n = 2
		goto b
	}
	f = bp
	goto H
aJ:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 24
	cF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(A)))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ax = cG
	T = cL
	U = cH
	V = cI
	a7 = cJ
	a8 = cK
	goto aK
h:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bo
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aA
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	bp = 0
	goto g
aL:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ay = cS
	goto aM
aN:
	cU = m.G0
	az = cU - 16
	m.G0 = az
	a9 = 12
	cV = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+a9)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+328)))
	W = cX
	X = az
	aA = az + a9
	goto aO
aP:
	bb = 1
	m.StepsLeft = b - 1
	cZ = Fn4460(m, W, T, U, bb, V, aA)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == bb {
		bl = W
		bm = U
		bn = V
		bo = 0
		goto h
	}
	s = cZ
	goto aQ
aR:
	bg = U
	bh = V
	bi = T
	goto aT
f:
	Z = int32(uint32(bc-12) >> 2)
	aB = 127
	c3 = base.B2i32(uint32(Z) < uint32(aB))
	if uint32(Z) < uint32(aB) {
		goto aZ
	}
	bd = aB
a0:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = bd<<19 | 1610612736
	be = c3
	bf = Z
	goto aS
aZ:
	bd = Z
	goto a0
aU:
	bj = c1
	goto aV
aW:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(ay == 1) != 0 {
		goto a1
	}
a2:
	goto aX
a1:
	m.StepsLeft = b - 1
	Fn4461(m, s)
	a = m.M
	b = m.StepsLeft
	bk = 1
	c6 = m.G1
	if c6 == bk {
		bl = s
		bm = bg
		bn = bh
		bo = bk
		goto h
	}
	goto a2
aY:
	m.G0 = X + 16
	bp = s
	goto g
I:
	bq = f + 12
	*(*float64)(unsafe.Add(a, uint32(bq))) = base.F64_mul(K, base.F64_convert_i32_s(Q>>1))
	if f == 0 {
		goto a3
	}
	if f&3 != 0 {
		goto a4
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	br = 0
	bs = base.B2i32(dj&8 == br)
	if bs == br {
		goto a5
	}
	aC = bs
	aD = bq
	goto J
a3:
	e = f
	goto a
a4:
	e = f
	goto a
a5:
	e = f
	goto a
K:
	m.StepsLeft = b - 1
	Fn8431(m, f)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		j = aC
		k = f
		l = aD
		o = u
		p = K
		n = 3
		goto b
	}
	goto L
M:
	e = f
	goto a
O:
	m.StepsLeft = b - 1
	do = Fn3502(m, ab, aa)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		j = aa
		k = ab
		l = aE
		o = u
		p = aJ
		n = 4
		goto b
	}
	aF = do
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	ac = c + 28
	ad = c + 24
	goto R
S:
	m.StepsLeft = b - 1
	Fn5883(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = ac
		k = ad
		l = C
		o = u
		p = E
		n = 5
		goto b
	}
	goto T
U:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ae = dw
	af = c + 16
	goto V
W:
	bt = 1
	m.StepsLeft = b - 1
	dy = Fn8625(m, ae, 42, bt, af)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == bt {
		j = ae
		k = af
		l = C
		o = u
		p = E
		n = 6
		goto b
	}
	aG = dy
	goto X
Z:
	I = bu
	goto aa
ab:
	if I != 0 {
		J = i
		goto d
	}
	if i&2 != 0 {
		J = i
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(i)))
	if dD&31 != 10 {
		J = i
		goto d
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	dF = Fn3315(m, i, H)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		j = i
		k = H
		l = I
		o = al
		p = am
		n = 7
		goto b
	}
	aH = dF
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	ag = c + 28
	ah = c + 24
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5883(m, ag, ah)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		j = ag
		k = ah
		l = I
		o = al
		p = am
		n = 8
		goto b
	}
	goto ai
aj:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ai = dN
	goto ak
al:
	bv = 1
	m.StepsLeft = b - 1
	dP = Fn8625(m, ai, 42, bv, c)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == bv {
		j = ai
		k = ah
		l = I
		o = al
		p = am
		n = 9
		goto b
	}
	bw = dP
	goto am
an:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
}
func Fn6009(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, c3, c4, t, q, c5, c6, am, c7, u, a5, a6, a7, a8, a9, ba float64
	var r, bb, d, an, e, bc, bd, be, z, F, G, H, I, J, bf, K float64
	var bg, bh, bi, L, ao, bj, bk, bl, bm, f, s, c8, ap, bn, bo, bp float64
	var bq, j, k float64
	var aq, c9, da, db, dc, dd, A, de, df, dg, v, h, br, dh, di, dj int32
	var dk, dl, dm, dn, i, do, dp, bs, ar, c, dq, bt, bu, dr, ds, bv int32
	var N, B, dt, bw, du, dv, dw, dx, C, dy, as, dz, dA, at, dB, au int32
	var O, dC, dD, dE, dF, dG, dH, bx, dI, P, dJ, dK, dL, dM, dN, dO int32
	var dP, av, dQ, by, dR, dS, dT, bz, bA, dU, bB, dV, dW, dX, bC, dY int32
	var dZ, d0, d1, d2, d3, bD, d4, d5, d6, d7, aw, bE, d8, ax, bF, Q int32
	var ay, d9, bG, bH, az, bI, bJ, bK, bL, aA, R, bM, bN, bO, aB, S int32
	var bP, bQ, aC, bR, bS, T, aD, bT, bU, aE, bV, bW, aF, bX, bY, bZ int32
	var aG, ea, U, eb, ec, b0, b1, b2, aH, ed, b3, ee, ef, eg, eh, ei int32
	var b4, ej, aI, ek, el, em, en, eo, ep, eq, aJ, er, b5, es, et, V int32
	var eu, ev, b6, ew, b7, ex, b8, b9, ey, ez, eA, eB, eC, eD, ca, eE int32
	var eF, eG, cb, eH, cc, cd, aK, eI, ce, eJ, W, X, eK, aL, eL, eM int32
	var eN, eO, eP, w, eQ, eR, eS, eT, eU, eV, aM, Y, Z, aa, cf, cg int32
	var eW, eX, eY, eZ, e0, e1, e2, aN, e3, e4, aO, ch, e5, e6, e7, ab int32
	var ac, aP, e8, ci, cj, e9, fa, l, fb, fc, ck, ad, ae, aQ, fd, cl int32
	var cm, cn, fe, co, cp, cq, cr, ff, cs, fg, fh, ct, cu, cv, cw, fi int32
	var fj, fk, fl, fm, fn, x, fo, fp, fq, cx, fr, g, fs, af, ft, cy int32
	var fu, aR, aS, fv, fw, ag, fx, fy, ah, fz, cz, fA, fB, fC, fD, fE int32
	var cA, fF, fG, ai, cB, fH, fI, fJ, fK, fL, fM, fN, cC, fO, fP, aj int32
	var ak, fQ, cD, fR, fS, cE, fT, fU, fV, fW, fX, fY, fZ, cF, f0, f1 int32
	var f2, cG, f3, cH, cI, aT, f4, cJ, cK, f5, cL, f6, f7, f8, f9, ga int32
	var gb, gc, cM, gd, ge, gf, gg, gh, gi, gj, cN, gk, gl, aU, gm, cO int32
	var cP, gn, gp, gq, gr, gs, gt, gu, cQ, gv, gw, gx, gy, gz, gA, gB int32
	var n, o, p, gC, gD, gE, gF, gG, gH, D, gI, gJ, gK int32
	var E, aV, y, cR, cS, cT, cU, aW, cV, cW, cX, aX, aY, aZ, cY, cZ int64
	var a0, a1, al, a2, c0, a3, c1, c2 int64
	a4 = float64(0)
	aq = 0
	c9 = m.G1
	if c9 == 2 {
		goto s
	}
	v = l0
	h = l1
	t = a4
	q = a4
	br = aq
t:
	dh = m.G1
	if dh == 2 {
		goto u
	}
	i = aq
v:
	do = m.G1
	if do == 0 {
		goto w
	}
	ar = aq
	c = br
x:
	dq = m.G1
	if dq == 0 {
		goto y
	}
	bu = ar
z:
	dr = m.G1
	if dr == 0 {
		goto A
	}
	N = v
	B = h
B:
	dt = m.G1
	bw = 0
	if base.B2i32(dt == bw)|base.B2i32(i == bw) != 0 {
		goto C
	}
D:
	dv = m.G1
	if dv == 0 {
		goto E
	}
	C = N
F:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
	at = B
H:
	dB = m.G1
	if dB == 0 {
		cI = C
		aT = at
		bn = t
		bo = q
		goto I
	}
	au = C
	O = at
J:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	ba = t
L:
	aw = au
	bE = O
	r = ba
M:
	d8 = m.G1
	if d8 == 0 {
		goto N
	}
	bF = bE
	bb = q
O:
	Q = aw
	ay = bF
	d = r
	an = bb
P:
	d9 = m.G1
	if d9 == 0 {
		goto Q
	}
	bX = Q
	bY = ay
	bl = d
	bm = an
R:
	bZ = bX
	aG = bY
	f = bl
	s = bm
S:
	ea = m.G1
	if ea != 0 {
		goto T
	}
	U = base.B2i32(base.F64_lt(f, float64(1.073741824e+09)) == 0)
U:
	eb = m.G1
	if eb == 0 {
		goto V
	}
	aH = U
W:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(i == 3) != 0 {
		goto X
	}
	cc = aG
Y:
	cd = aH
	aK = cc
Z:
	eI = m.G1
	if eI == 0 {
		goto aa
	}
	W = cd
	X = aK
ab:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(i == 4) != 0 {
		goto ac
	}
	g = X
ad:
	fs = m.G1
	if fs == 0 {
		goto ae
	}
	af = W
af:
	ft = m.G1
	if ft == 0 {
		goto ag
	}
	aS = af
ah:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(i == 5) != 0 {
		goto ai
	}
aj:
	ag = aS
c:
	fx = m.G1
	if fx == 0 {
		goto ak
	}
	ah = ag
al:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(i == 6) != 0 {
		goto am
	}
	cH = g
an:
	cI = ah
	aT = cH
	bn = f
	bo = s
I:
	f4 = m.G1
	if f4 == 0 {
		goto ao
	}
	cJ = cI
	cK = aT
	bp = bn
	bq = bo
ap:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(i == 7) != 0 {
		goto aq
	}
ar:
	gB = m.G1
	if gB == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 28
	dd = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(A)))
	c3 = *(*float64)(unsafe.Add(a, uint32(A)+8))
	df = *(*int32)(unsafe.Add(a, uint32(A)+16))
	c4 = *(*float64)(unsafe.Add(a, uint32(A)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	v = de
	h = dg
	t = c3
	q = c4
	br = df
	goto t
a:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = p
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = o
	*(*float64)(unsafe.Add(a, uint32(D)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = c
	*(*float64)(unsafe.Add(a, uint32(D)+20)) = k
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 28
	m.StepsLeft = b
	return 0
u:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	i = dn
	goto v
w:
	dp = m.G0
	bs = dp - 16
	m.G0 = bs
	ar = base.B2i32(h&1 == 0)
	c = bs
	goto x
y:
	if ar != 0 {
		bu = base.B2i32(h == 0)
		goto z
	}
	bt = h >> 1
	Q = v
	ay = bt
	d = base.F64_convert_i32_s(bt)
	an = q
	goto P
A:
	if bu != 0 {
		goto e
	}
	if h&2 != 0 {
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(h)))
	switch ds&31 - 4 {
	case 0:
		goto at
	default:
	case 6:
		au = v
		O = h
		goto J
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	N = c + 12
	B = c + 8
	goto B
at:
	bv = h + 12
	c5 = *(*float64)(unsafe.Add(a, uint32(bv)))
	aw = v
	bE = bv
	r = c5
	goto M
C:
	m.StepsLeft = b - 1
	Fn5883(m, N, B)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		n = N
		o = B
		j = t
		k = q
		p = 0
		goto a
	}
	goto D
E:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = dx
	goto F
G:
	as = 1
	m.StepsLeft = b - 1
	dz = Fn8625(m, C, 3713, as, c)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == as {
		n = C
		o = B
		j = t
		k = q
		p = as
		goto a
	}
	at = dz
	goto H
K:
	dD = m.G1
	if dD == 2 {
		goto au
	}
	P = O
	am = float64(0)
av:
	dJ = m.G1
	if dJ == 2 {
		goto aw
	}
	av = 0
ax:
	dQ = m.G1
	by = 0
	if base.B2i32(dQ == by)|base.B2i32(av == by) != 0 {
		goto ay
	}
	u = am
az:
	dS = m.G1
	dT = m.G1
	if dT != 0 {
		goto aA
	}
	bz = base.F64_ne(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000)))
aB:
	if bz != 0 {
		goto aC
	}
	bA = 1
aD:
	if bA != 0 {
		goto aE
	}
	a7 = u
aF:
	dX = m.G1
	if dX == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d7 = m.G1
	if d7 == 1 {
		n = au
		o = O
		j = t
		k = q
		p = 2
		goto a
	}
	ba = a9
	goto L
au:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 12
	dH = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bx)))
	c6 = *(*float64)(unsafe.Add(a, uint32(bx)+4))
	P = dI
	am = c6
	goto av
g:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bC
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = P
	*(*float64)(unsafe.Add(a, uint32(bD)+4)) = a8
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 12
	a9 = float64(0)
	goto f
aw:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	av = dP
	goto ax
ay:
	m.StepsLeft = b - 1
	c7 = Fn3301(m, P)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		a8 = am
		bC = 0
		goto g
	}
	u = c7
	goto az
aA:
	bz = P
	goto aB
aC:
	bA = dS
	goto aD
aE:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(av == 1) != 0 {
		goto aH
	}
aI:
	dW = m.G1
	if dW != 0 {
		goto aJ
	}
	if base.F64_lt(u, float64(0)) != 0 {
		goto aK
	}
	a5 = math.Float64frombits(uint64(0x7ff0000000000000))
aL:
	a6 = a5
aM:
	a7 = a6
	goto aF
aH:
	m.StepsLeft = b - 1
	Fn4006(m, 16883574, 0)
	a = m.M
	b = m.StepsLeft
	bB = 1
	dV = m.G1
	if dV == bB {
		a8 = u
		bC = bB
		goto g
	}
	goto aI
aJ:
	a6 = u
	goto aM
aK:
	a5 = math.Float64frombits(uint64(0xfff0000000000000))
	goto aL
aG:
	a9 = a7
	goto f
N:
	ax = base.F64_ne(r, r)
	if ax != 0 {
		bZ = aw
		aG = ax
		f = r
		s = r
		goto S
	}
	bF = ax
	bb = r
	goto O
Q:
	if base.F64_eq(d, float64(0)) != 0 {
		cJ = Q
		cK = ay
		bp = d
		bq = an
		goto ap
	}
	e = *(*float64)(unsafe.Add(a, uint32(Q+12)))
	if base.F64_ne(e, float64(0)) != 0 {
		goto aN
	}
	aD = 1
	F = e
aO:
	bT = base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000)))
	if bT != 0 {
		aE = bT
		G = F
		goto h
	}
	bU = base.B2i32(aD == 0)
	if aD == 0 {
		bW = bU
		L = F
		ao = e
		goto aP
	}
	aE = bU
	G = F
h:
	H = base.F64_div(base.F64_sub(e, G), d)
	c2 = base.I64_reinterpret_f64(H)
	bV = base.I32_wrap_i64(int64(uint64(c2)>>52)) & 2047
	if uint32(bV) <= 1074 {
		goto aQ
	}
	bh = H
aR:
	bi = bh
aS:
	bW = aE
	L = G
	ao = bi
aP:
	aF = base.F64_lt(base.F64_mul(d, L), float64(0))
	if aF != 0 {
		goto aT
	}
	bj = L
aU:
	if aF != 0 {
		goto aV
	}
	bk = ao
aW:
	bX = bW
	bY = aF
	bl = bk
	bm = bj
	goto R
aN:
	bc = base.F64_abs(e)
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aX
	}
aY:
	E = base.I64_reinterpret_f64(d)
	aV = E << 1
	if aV == 0 {
		goto i
	}
	if base.F64_ne(d, d) != 0 {
		goto i
	}
	y = base.I64_reinterpret_f64(e)
	bH = 2047
	az = base.I32_wrap_i64(int64(uint64(y)>>52)) & bH
	if az != bH {
		goto aZ
	}
i:
	bd = base.F64_mul(e, d)
	z = base.F64_div(bd, bd)
b:
	aD = base.F64_ne(bc, math.Float64frombits(uint64(0x7ff0000000000000)))
	F = z
	goto aO
aX:
	bG = base.F64_ne(bc, math.Float64frombits(uint64(0x7ff0000000000000)))
	if bG != 0 {
		aE = bG
		G = e
		goto h
	}
	goto aY
aZ:
	cR = y << 1
	if uint64(cR) <= uint64(aV) {
		goto a0
	}
	bI = base.I32_wrap_i64(int64(uint64(E)>>52)) & 2047
	if az == 0 {
		goto a1
	}
	R = az
	aW = y&4503599627370495 | 4503599627370496
a2:
	if bI == 0 {
		goto a3
	}
	S = bI
	aX = E&4503599627370495 | 4503599627370496
a4:
	if S < R {
		goto a5
	}
	a0 = aW
	aC = R
a6:
	a1 = a0 - aX
	if a1 < 0 {
		al = a0
		goto j
	}
	if a1 != 0 {
		al = a1
		goto j
	}
	z = base.F64_mul(e, float64(0))
	goto b
a0:
	if aV == cR {
		goto a7
	}
	be = e
a8:
	z = be
	goto b
a7:
	be = base.F64_mul(e, float64(0))
	goto a8
a1:
	bJ = 0
	cS = y << 12
	if 0 <= cS {
		goto a9
	}
	aA = bJ
ba:
	R = aA
	aW = y << (uint(base.I64_extend_i32_u(1-aA)) % 64)
	goto a2
a9:
	cT = cS
	bK = bJ
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = bK - 1
	cU = cT << 1
	if 0 <= cU {
		cT = cU
		bK = bL
		goto bb
	}
	aA = bL
	goto ba
a3:
	bM = 0
	cV = E << 12
	if 0 <= cV {
		goto bc
	}
	aB = bM
bd:
	S = aB
	aX = E << (uint(base.I64_extend_i32_u(1-aB)) % 64)
	goto a4
bc:
	cW = cV
	bN = bM
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = bN - 1
	cX = cW << 1
	if 0 <= cX {
		cW = cX
		bN = bO
		goto be
	}
	aB = bO
	goto bd
a5:
	aY = aW
	bP = R
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY - aX
	if aZ < 0 {
		cY = aY
		goto k
	}
	if aZ != 0 {
		cY = aZ
		goto k
	}
	z = base.F64_mul(e, float64(0))
	goto b
bg:
	a0 = cZ
	aC = S
	goto a6
k:
	cZ = cY << 1
	bQ = bP - 1
	if S < bQ {
		aY = cZ
		bP = bQ
		goto bf
	}
	goto bg
j:
	if uint64(al) <= 4503599627370495 {
		goto bh
	}
	a3 = al
	T = aC
bi:
	if 0 < T {
		goto bj
	}
	c1 = int64(uint64(a3) >> (uint(base.I64_extend_i32_u(1-T)) % 64))
bk:
	z = base.F64_reinterpret_i64(c1 | y&int64(-9223372036854775807-1))
	goto b
bh:
	a2 = al
	bR = aC
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = bR - 1
	c0 = a2 << 1
	if uint64(a2) < 2251799813685248 {
		a2 = c0
		bR = bS
		goto bl
	}
	a3 = c0
	T = bS
	goto bi
bj:
	c1 = a3 - 4503599627370496 | base.I64_extend_i32_u(T)<<52
	goto bk
aQ:
	if uint32(bV) <= 1021 {
		goto bm
	}
	I = base.F64_abs(H)
	J = base.F64_sub(base.F64_add(base.F64_add(I, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), I)
	if base.F64_gt(J, float64(0.5)) != 0 {
		goto bn
	}
	bf = base.F64_add(I, J)
	if base.F64_le(J, float64(-0.5)) == 0 {
		K = bf
		goto l
	}
	K = base.F64_add(bf, float64(1))
l:
	if c2 < 0 {
		goto bo
	}
	bg = K
bp:
	bh = bg
	goto aR
bm:
	bi = base.F64_mul(H, float64(0))
	goto aS
bn:
	K = base.F64_add(base.F64_add(I, J), float64(-1))
	goto l
bo:
	bg = base.F64_neg(K)
	goto bp
aT:
	bj = base.F64_add(d, L)
	goto aU
aV:
	bk = base.F64_add(ao, float64(-1))
	goto aW
T:
	U = bZ
	goto U
V:
	if U != 0 {
		b2 = U
		goto m
	}
	ec = base.B2i32(base.F64_ge(f, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(f, float64(-1.073741824e+09)) == 0 {
		b2 = ec
		goto m
	}
	b0 = 1
	b1 = base.I32_trunc_sat_f64_s(f) << (uint(b0) % 32)
	cd = b1
	aK = b1 | b0
	goto Z
m:
	aH = b2
	goto W
X:
	b3 = 0
	ee = m.G1
	if ee == 2 {
		goto bq
	}
	ap = f
	aI = b3
br:
	ek = m.G1
	if ek == 2 {
		goto bs
	}
	aJ = b3
bt:
	er = m.G1
	b5 = 0
	if base.B2i32(er == b5)|base.B2i32(aJ == b5) != 0 {
		goto bu
	}
	V = aI
bv:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(aJ == 1) != 0 {
		goto bw
	}
	b7 = V
bx:
	ex = m.G1
	if ex == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eH = m.G1
	if eH == 1 {
		n = aH
		o = aG
		j = f
		k = s
		p = 3
		goto a
	}
	cc = cb
	goto Y
bq:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 12
	ei = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(ei)))
	c8 = *(*float64)(unsafe.Add(a, uint32(b4)))
	ej = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	ap = c8
	aI = ej
	goto br
o:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = b9
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*float64)(unsafe.Add(a, uint32(ca))) = ap
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b8
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 12
	cb = 0
	goto n
bs:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aJ = eq
	goto bt
bu:
	m.StepsLeft = b - 1
	es = Fn3299(m, ap)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		b8 = aI
		b9 = 0
		goto o
	}
	V = es
	goto bv
bw:
	m.StepsLeft = b - 1
	ev = Fn3267(m, V)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	ew = m.G1
	if ew == b6 {
		b8 = V
		b9 = b6
		goto o
	}
	b7 = ev
	goto bx
by:
	cb = b7
	goto n
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ce
	eJ = *(*int32)(unsafe.Add(a, _consts[37]))
	W = ce
	X = eJ
	goto ab
ac:
	aL = 0
	eL = m.G1
	if eL == 2 {
		goto bz
	}
	aM = W
	Y = X
	Z = 4
	aa = 20
	cf = aL
	cg = aL
bA:
	eW = m.G1
	if eW == 2 {
		goto bB
	}
	aN = aL
bC:
	e3 = m.G1
	if e3 == 0 {
		goto bD
	}
	ab = aM
	ac = cf
	aP = cg
bE:
	e8 = m.G1
	ci = 0
	if base.B2i32(e8 == ci)|base.B2i32(aN == ci) != 0 {
		goto bF
	}
	l = ab
bG:
	fb = m.G1
	fc = m.G1
	if fc != 0 {
		goto bH
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if l&3 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if ad&31 != 26 {
		goto d
	}
	if ad&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad & -131078
	cm = ad
	cn = ck
bI:
	fe = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	co = cm
	cp = cn
	cq = base.B2i32(fe&64 == 0)
bJ:
	if cq != 0 {
		goto bK
	}
	cr = 1
bL:
	if cr != 0 {
		goto bM
	}
bN:
	fh = m.G1
	if fh == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fr = m.G1
	if fr == 1 {
		n = W
		o = X
		j = f
		k = s
		p = 4
		goto a
	}
	g = cx
	goto ad
bz:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 24
	eP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(w)))
	eR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(w)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aM = eQ
	Y = eV
	Z = eR
	aa = eS
	cf = eT
	cg = eU
	goto bA
q:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = cw
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ct
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aP
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	cx = 0
	goto p
bB:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	aN = e2
	goto bC
bD:
	e4 = m.G0
	aO = e4 - 16
	m.G0 = aO
	ch = 12
	e5 = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5+ch)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+328)))
	ab = e7
	ac = aO
	aP = aO + ch
	goto bE
bF:
	cj = 1
	m.StepsLeft = b - 1
	e9 = Fn4460(m, ab, Y, Z, cj, aa, aP)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == cj {
		ct = ab
		cu = Z
		cv = aa
		cw = 0
		goto q
	}
	l = e9
	goto bG
bH:
	co = Z
	cp = aa
	cq = Y
	goto bJ
d:
	ae = int32(uint32(ck-12) >> 2)
	aQ = 127
	fd = base.B2i32(uint32(ae) < uint32(aQ))
	if uint32(ae) < uint32(aQ) {
		goto bP
	}
	cl = aQ
bQ:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = cl<<19 | 1610612736
	cm = fd
	cn = ae
	goto bI
bP:
	cl = ae
	goto bQ
bK:
	cr = fb
	goto bL
bM:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(aN == 1) != 0 {
		goto bR
	}
bS:
	goto bN
bR:
	m.StepsLeft = b - 1
	Fn4461(m, l)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fg = m.G1
	if fg == cs {
		ct = l
		cu = co
		cv = cp
		cw = cs
		goto q
	}
	goto bS
bO:
	m.G0 = ac + 16
	cx = l
	goto p
ae:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = s
	af = base.B2i32(g == 0)
	goto af
ag:
	if af != 0 {
		ag = af
		goto c
	}
	cy = g & 3
	if cy != 0 {
		ag = cy
		goto c
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aR = fu & 8
	if aR != 0 {
		ag = aR
		goto c
	}
	aS = aR
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn8431(m, g)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		n = aS
		o = g
		j = f
		k = s
		p = 5
		goto a
	}
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	fy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = fy
	goto al
am:
	cz = 0
	fA = m.G1
	if fA == 2 {
		goto bT
	}
	ai = g
	cB = cz
bU:
	fH = m.G1
	if fH == 2 {
		goto bV
	}
	cC = cz
bW:
	fO = m.G1
	if fO == 0 {
		goto bX
	}
	ak = cB
bY:
	fQ = m.G1
	cD = 0
	if base.B2i32(fQ == cD)|base.B2i32(cC == cD) != 0 {
		goto bZ
	}
	cE = ai
b0:
	fT = m.G1
	if fT == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	f3 = m.G1
	if f3 == 1 {
		n = ah
		o = g
		j = f
		k = s
		p = 6
		goto a
	}
	cH = cG
	goto an
bT:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 8
	fE = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(cA)))
	fG = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	ai = fF
	cB = fG
	goto bU
b2:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = 0
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ai
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = ak
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 8
	cG = 0
	goto r
bV:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	cC = fN
	goto bW
bX:
	fP = m.G0
	aj = fP - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj))) = ah
	ak = aj
	goto bY
bZ:
	m.StepsLeft = b - 1
	fR = Fn3065(m, 2, ak)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto b2
	}
	cE = fR
	goto b0
b1:
	m.G0 = ak + 16
	cG = cE
	goto r
ao:
	m.G0 = c + 16
	m.StepsLeft = b
	return aT
aq:
	cL = 0
	f6 = m.G1
	if f6 == 2 {
		goto b3
	}
	cM = cL
b4:
	gd = m.G1
	if gd == 2 {
		goto b5
	}
	cN = cL
b6:
	gk = m.G1
	if gk == 0 {
		goto b7
	}
	aU = cM
b8:
	gm = m.G1
	cO = 0
	if base.B2i32(gm == cO)|base.B2i32(cN == cO) != 0 {
		goto b9
	}
ca:
	gp = m.G1
	if gp == 0 {
		goto cb
	}
cc:
	gA = m.G1
	if gA == 1 {
		n = cJ
		o = cK
		j = bp
		k = bq
		p = 7
		goto a
	}
	goto ar
b3:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	cM = gc
	goto b4
cd:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = cP
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + cQ
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = aU
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + cQ
	goto cc
b5:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	cN = gj
	goto b6
b7:
	gl = *(*int32)(unsafe.Add(a, _consts[66]))
	aU = gl
	goto b8
b9:
	cP = 0
	m.StepsLeft = b - 1
	Fn3993(m, aU, 16951680, cP)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		goto cd
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, b2, b3, b4, b5, b6, C, b7, b8, b9, ca, g, i, aj, a0, cb int32
	var cc, cd, ce, cf, cg, ch, h, ci, cj, a1, ck, D, u, cl, a2, a3 int32
	var cm, cn, co, E, cp, a4, cq, cr, cs, ct, cu, ak, cv, cw, cx, d int32
	var a5, a6, cy, cz, cA, cB, cC, cD, cE, F, cF, cG, a7, v, al, cH int32
	var G, a8, a9, cI, cJ, ba, w, H, cK, bb, am, cL, bc, an, ao, I int32
	var cM, bd, cN, cO, be, ap, cP, cQ, J, cR, bf, cS, cT, bg, bh, cU int32
	var cV, aq, cW, cX, cY, ar, as, at, cZ, c0, c1, c2, c3, c4, au, c5 int32
	var c6, c7, c8, e, c9, K, da, db, dc, dd, de, L, df, dg, dh, di int32
	var j, bi, bj, bk, dj, dk, dl, dm, dn, do, dp, x, dq, bl, dr, ds int32
	var N, q, y, dt, bm, bn, du, dv, f, dw, dx, bo, dy, O, dz, dA int32
	var dB, dC, dD, av, dE, dF, bp, dG, bq, P, aw, dH, dI, dJ, Q, R int32
	var S, T, U, dK, dL, dM, dN, dO, dP, V, dQ, dR, dS, br, bs, dT int32
	var c, dU, dV, dW, dX, dY, dZ, bt, d0, d1, W, ax, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, bu, bv, ea, eb, bw, ec, ed, ee, ef, eg, eh, ei int32
	var bx, ej, ek, el, by, em, bz, en, bA, eo, bB, ep, eq, X, er, bC int32
	var es, et, eu, ev, ew, ay, ex, ey, ez, r, bD, az, eA, eB, eC, eD int32
	var eE, eF, eG, Y, eH, eI, z, eJ, bE, eK, bF, eL, eM, aA, eN, s int32
	var eO, Z, eP, eQ, bG, eR, p, eS, aB, eT, eU, eV, eW, aC, aD, aE int32
	var aF, eX, eY, eZ, e0, e1, e2, aG, e3, e4, e5, aH, e6, aI, e7, aJ int32
	var e8, e9, fa, fb, fc, aa, fd, fe, ff, fg, A, aK, bH, bI, fh, fi int32
	var fj, fk, fl, fm, fn, aL, fo, fp, aM, fq, fr, B, ab, ac, fs, bJ int32
	var ft, bK, fu, fv, aN, fw, aO, fx, bL, ad, aP, fy, fz, bM, fA, bN int32
	var fB, bO, bP, bQ, bR, fC, fD, fE, fF, fG, fH, ae, fI, fJ, fK, bS int32
	var fL, bT, fM, fN, bU, aQ, bV, fO, fP, af, fQ, ag, fR, fS, fT, fU int32
	var fV, fW, aR, fX, fY, fZ, aS, aT, aU, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, bW, aV, f8, f9, ga, gb, gc, gd, ge, gf, gg, aW, gh, gi, gj int32
	var gk, bX, gl, bY, aX, aY, gm, gn, ah, gp, gq, gr, aZ, bZ, b0, gs int32
	var b1, gt, gu, k, l, n, o, gv, gw, gx, gy, gz, gA, ai, gB, gC int32
	var gD int32
	_ = f8
	t = 0
	b2 = m.G1
	if b2 == 2 {
		goto q
	}
	g = l0
	i = l1
	aj = l2
	a0 = t
r:
	cb = m.G1
	if cb == 2 {
		goto s
	}
	h = t
t:
	ci = m.G1
	if ci == 0 {
		goto u
	}
	D = aj
	u = a0
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	a3 = D
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	E = a3
z:
	cp = m.G1
	a4 = 0
	if base.B2i32(cp == a4)|base.B2i32(h == a4) != 0 {
		goto A
	}
B:
	e = E
C:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 1) != 0 {
		goto D
	}
	c = g
E:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	bz = i
G:
	en = m.G1
	if en == 0 {
		goto H
	}
	X = bz
I:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	aI = X
K:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(h == 4) != 0 {
		goto L
	}
	bT = aI
M:
	fM = m.G1
	if fM == 0 {
		goto N
	}
	af = bT
O:
	fQ = m.G1
	if fQ == 0 {
		goto P
	}
	ag = af
Q:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
S:
	bX = ag
T:
	gl = m.G1
	if gl == 0 {
		goto U
	}
	bY = c
	aX = bX
	aY = e
V:
	gm = m.G1
	if gm == 0 {
		goto W
	}
	ah = bY
X:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	gr = m.G1
	if gr == 0 {
		goto aa
	}
	aZ = ah
	bZ = aX
	b0 = aY
ab:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(h == 7) != 0 {
		goto ac
	}
ad:
	gu = m.G1
	if gu == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 16
	b6 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g = b7
	i = ca
	aj = b8
	a0 = b9
	goto r
a:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = o
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = k
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = u
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 16
	m.StepsLeft = b
	return 0
s:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	h = ch
	goto t
u:
	cj = m.G0
	a1 = cj - 16
	m.G0 = a1
	ck = *(*int32)(unsafe.Add(a, _consts[67]))
	D = base.B2i32(ck != aj)
	u = a1
	goto v
w:
	if D != 0 {
		bY = g
		aX = i
		aY = D
		goto V
	}
	a2 = base.B2i32(2 <= uint32(g))
	if 2 <= uint32(g) {
		aZ = g
		bZ = i
		b0 = a2
		goto ab
	}
	a3 = a2
	goto x
y:
	if g != 0 {
		co = *(*int32)(unsafe.Add(a, uint32(i)))
		E = co
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, _consts[60]))
	e = cn
	goto C
A:
	cq = m.G1
	if cq == 2 {
		goto af
	}
	d = E
	a5 = t
	a6 = t
ag:
	cy = m.G1
	if cy == 2 {
		goto ah
	}
	F = t
ai:
	cF = m.G1
	if cF == 0 {
		goto aj
	}
	v = a5
	al = a6
ak:
	cH = m.G1
	if cH == 0 {
		goto al
	}
	ao = d
	I = al
am:
	cM = m.G1
	bd = 0
	if base.B2i32(cM == bd)|base.B2i32(F == bd) != 0 {
		goto an
	}
ao:
	cO = m.G1
	if cO == 0 {
		goto ap
	}
	be = ao
	ap = I
aq:
	cP = m.G1
	if cP == 0 {
		goto ar
	}
	J = be
as:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(F == 1) != 0 {
		goto at
	}
au:
	cT = m.G1
	if cT == 0 {
		goto av
	}
	bg = J
	bh = ap
aw:
	cU = m.G1
	if cU == 0 {
		goto ax
	}
	aq = bg
ay:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(F == 2) != 0 {
		goto az
	}
aA:
	cY = m.G1
	if cY == 0 {
		goto aB
	}
j:
	c8 = m.G1
	if c8 == 1 {
		k = g
		l = i
		n = E
		o = 0
		goto a
	}
	goto B
af:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(ak)))
	cw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	d = cv
	a5 = cx
	a6 = cw
	goto ag
e:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = at
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = v
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	goto j
ah:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	F = cE
	goto ai
aj:
	cG = m.G0
	a7 = cG - 16
	m.G0 = a7
	v = a7
	al = base.B2i32(d == 0)
	goto ak
al:
	if al != 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G&31 != 2 {
		goto f
	}
	a8 = 8194
	if G&a8 == a8 {
		be = d
		ap = G
		goto aq
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[67]))
	cI = base.B2i32(a9 == d)
	if a9 == d {
		bg = cI
		bh = G
		goto aw
	}
	m.G0 = v + 16
	goto j
f:
	cJ = *(*int32)(unsafe.Add(a, _consts[2]))
	if d == 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	w = d + 4
b:
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if H == 0 {
		goto aC
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if cK&8220 != 0 {
		goto aD
	}
	bc = H
aE:
	an = bc
aF:
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	ao = an
	I = cJ
	goto am
k:
	switch d {
	case 0:
		w = 18725124
		goto b
	default:
	case 2:
		goto aG
	case 6:
		goto aH
	}
	if d&1 != 0 {
		goto aI
	}
	ba = 18726620
aJ:
	w = ba
	goto b
aH:
	w = 18725120
	goto b
aG:
	w = 18725116
	goto b
aI:
	ba = 18725052
	goto aJ
aC:
	an = 0
	goto aF
aD:
	bb = H
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(bb+20)))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if cL&8220 != 0 {
		bb = am
		goto aK
	}
	bc = am
	goto aE
an:
	m.StepsLeft = b - 1
	Fn3993(m, I, 16976652, v)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		ar = ao
		as = I
		at = 0
		goto e
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	cQ = *(*int32)(unsafe.Add(a, _consts[2]))
	J = cQ
	goto as
at:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16803687, 0)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cS = m.G1
	if cS == bf {
		ar = J
		as = ap
		at = bf
		goto e
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cV = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = cV
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3993(m, aq, 16804030, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		ar = aq
		as = bh
		at = 2
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	K = 0
	da = m.G1
	if da == 2 {
		goto aL
	}
	j = e
	bi = K
	bj = K
	bk = K
aM:
	dj = m.G1
	if dj == 2 {
		goto aN
	}
	x = K
aO:
	dq = m.G1
	if dq == 0 {
		goto aP
	}
	N = bi
	q = bj
	y = bk
aQ:
	dt = m.G1
	bm = 0
	if base.B2i32(dt == bm)|base.B2i32(x == bm) != 0 {
		goto aR
	}
	f = N
aS:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(x == 1) != 0 {
		goto aT
	}
	O = y
aU:
	dz = m.G1
	if dz == 0 {
		goto aV
	}
aW:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(x == 2) != 0 {
		goto aX
	}
aY:
	dC = m.G1
	if dC == 0 {
		goto aZ
	}
	av = q
a0:
	dE = m.G1
	if dE == 0 {
		goto a1
	}
	aw = j
a2:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(x == 3) != 0 {
		goto a3
	}
c:
	dJ = m.G1
	if dJ == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bs = 1
	dT = m.G1
	if dT == bs {
		k = g
		l = i
		n = e
		o = bs
		goto a
	}
	c = br
	goto E
aL:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 16
	de = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(L)))
	dg = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(L)+12))
	di = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j = df
	bi = di
	bj = dg
	bk = dh
	goto aM
d:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = U
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(V))) = Q
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = T
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 16
	br = 0
	goto l
aN:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	x = dp
	goto aO
aP:
	bl = j + 94
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	ds = *(*int32)(unsafe.Add(a, _consts[67]))
	N = ds
	q = bl
	y = int32(uint32(dr&32) >> 5)
	goto aQ
aR:
	bn = 0
	m.StepsLeft = b - 1
	du = Fn3405(m, 2, N, bn, y)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		Q = j
		R = N
		S = q
		T = y
		U = bn
		goto d
	}
	f = du
	goto aS
aT:
	m.StepsLeft = b - 1
	dx = Fn7969(m, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dy = m.G1
	if dy == bo {
		Q = j
		R = f
		S = q
		T = y
		U = bo
		goto d
	}
	O = dx
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+32))) = O
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3404(m, f)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		Q = j
		R = f
		S = q
		T = O
		U = 2
		goto d
	}
	goto aY
aZ:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	av = base.B2i32(dD&32 == 0)
	goto a0
a1:
	if av != 0 {
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	if dF&65536 != 0 {
		goto a5
	}
	bp = 96
a6:
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if dG&65536 != 0 {
		goto a7
	}
	bq = 96
a8:
	P = *(*int32)(unsafe.Add(a, uint32(bq+j)))
	*(*int32)(unsafe.Add(a, uint32(f+bp))) = P
	if P == 0 {
		goto c
	}
	if P&3 != 0 {
		goto c
	}
	aw = P
	goto a2
a5:
	bp = 104
	goto a6
a7:
	bq = 104
	goto a8
a3:
	m.StepsLeft = b - 1
	Fn4467(m, f, aw)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		Q = aw
		R = f
		S = av
		T = O
		U = 3
		goto d
	}
	goto c
a4:
	br = f
	goto l
F:
	dV = m.G1
	if dV == 2 {
		goto a9
	}
	W = c
	ax = e
ba:
	d2 = m.G1
	d3 = m.G1
	if d3 == 2 {
		goto bb
	}
	bu = 0
bc:
	if base.B2i32(d2 == 0)|base.B2i32(bu == 0) != 0 {
		goto bd
	}
	bw = W
be:
	ec = m.G1
	if ec == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	em = m.G1
	if em == 1 {
		k = c
		l = i
		n = e
		o = 2
		goto a
	}
	bz = by
	goto G
a9:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 8
	dZ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	W = d0
	ax = d1
	goto ba
bg:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bv
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = W
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = ax
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 8
	by = 0
	goto m
bb:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bu = d9
	goto bc
bd:
	bv = 0
	m.StepsLeft = b - 1
	ea = Fn3403(m, W, ax, bv)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto bg
	}
	bw = ea
	goto be
bf:
	by = bw
	goto m
H:
	bA = 90
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(e+bA))))
	*(*uint8)(unsafe.Add(a, uint32(c+bA))) = uint8(eo)
	bB = 68
	ep = *(*int32)(unsafe.Add(a, uint32(e+bB)))
	*(*int32)(unsafe.Add(a, uint32(c+bB))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	X = eq
	goto I
J:
	bC = 0
	es = m.G1
	if es == 2 {
		goto bh
	}
	r = c
	bD = X
	az = bC
bi:
	eA = m.G1
	if eA == 2 {
		goto bj
	}
	Y = bC
bk:
	eH = m.G1
	if eH == 0 {
		goto bl
	}
	z = bD
bm:
	eJ = m.G1
	if z != 0 {
		goto bn
	}
	bE = 1
bo:
	if bE != 0 {
		goto bp
	}
	s = r
bq:
	eO = m.G1
	if eO != 0 {
		goto br
	}
	Z = s + 4
bs:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(Y == 1) != 0 {
		goto bt
	}
	p = z
bu:
	eS = m.G1
	if eS == 0 {
		goto bv
	}
	aB = Z
bw:
	eT = m.G1
	if eT == 0 {
		goto bx
	}
by:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(Y == 2) != 0 {
		goto bz
	}
g:
	eW = m.G1
	if eW == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e6 = m.G1
	if e6 == 1 {
		k = c
		l = X
		n = e
		o = 3
		goto a
	}
	aI = aH
	goto K
bh:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 12
	ew = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(ay)))
	ey = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	r = ex
	bD = ez
	az = ey
	goto bi
i:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = aF
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aE
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 12
	aH = 0
	goto h
bj:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	Y = eG
	goto bk
bl:
	eI = *(*int32)(unsafe.Add(a, uint32(r)))
	z = base.B2i32(eI&31 != 2)
	goto bm
bn:
	bE = eJ
	goto bo
bp:
	eK = m.G1
	bF = 0
	if base.B2i32(eK == bF)|base.B2i32(Y == bF) != 0 {
		goto bB
	}
	aA = r
bC:
	eN = m.G1
	if eN == 0 {
		goto bD
	}
	s = aA
	goto bq
bB:
	m.StepsLeft = b - 1
	eL = Fn3418(m, r)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		aC = r
		aD = z
		aE = az
		aF = 0
		goto i
	}
	aA = eL
	goto bC
bD:
	aH = aA
	goto h
br:
	Z = az
	goto bs
bt:
	m.StepsLeft = b - 1
	eQ = Fn3420(m, s)
	a = m.M
	b = m.StepsLeft
	bG = 1
	eR = m.G1
	if eR == bG {
		aC = s
		aD = z
		aE = Z
		aF = bG
		goto i
	}
	p = eQ
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(Z))) = p
	aB = base.B2i32(p == 0)
	goto bw
bx:
	if aB != 0 {
		goto g
	}
	if p&3 != 0 {
		goto g
	}
	goto by
bz:
	m.StepsLeft = b - 1
	Fn4467(m, s, p)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		aC = s
		aD = p
		aE = aB
		aF = 2
		goto i
	}
	goto g
bA:
	aH = p
	goto h
L:
	aJ = 0
	e8 = m.G1
	if e8 == 2 {
		goto bE
	}
	A = e
	aK = c
	bH = aJ
	bI = aJ
bF:
	fh = m.G1
	if fh == 2 {
		goto bG
	}
	aL = aJ
bH:
	fo = m.G1
	if fo == 0 {
		goto bI
	}
	B = aK
	ab = bH
	ac = bI
bJ:
	fs = m.G1
	if B != 0 {
		goto bK
	}
	bJ = 1
bL:
	if bJ != 0 {
		goto bM
	}
	aO = B
bN:
	fx = m.G1
	if fx == 0 {
		goto bO
	}
	ad = A
	aP = ab
bP:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(aL == 1) != 0 {
		goto bQ
	}
	bN = ad
bR:
	fB = m.G1
	if fB == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fL = m.G1
	if fL == 1 {
		k = c
		l = aI
		n = e
		o = 4
		goto a
	}
	bT = bS
	goto M
bE:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 16
	fc = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(aa)))
	fe = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	A = fd
	aK = fg
	bH = fe
	bI = ff
	goto bF
o:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = bR
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bO
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ac
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	bS = 0
	goto n
bG:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aL = fn
	goto bH
bI:
	fp = m.G0
	aM = fp - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aK
	fq = *(*int32)(unsafe.Add(a, _consts[60]))
	fr = *(*int32)(unsafe.Add(a, _consts[68]))
	B = fr
	ab = fq
	ac = aM
	goto bJ
bK:
	bJ = fs
	goto bL
bM:
	ft = m.G1
	bK = 0
	if base.B2i32(ft == bK)|base.B2i32(aL == bK) != 0 {
		goto bT
	}
	aN = B
bU:
	fw = m.G1
	if fw == 0 {
		goto bV
	}
bW:
	aO = aN
	goto bN
bT:
	m.StepsLeft = b - 1
	fu = Fn7939(m, 16897373, 9)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		bO = A
		bP = B
		bQ = ab
		bR = 0
		goto o
	}
	aN = fu
	goto bU
bV:
	*(*int32)(unsafe.Add(a, _consts[68])) = aN
	goto bW
bO:
	if A != 0 {
		goto bX
	}
	bL = ab
bY:
	ad = bL
	aP = ac + 12
	goto bP
bX:
	bL = A
	goto bY
bQ:
	m.StepsLeft = b - 1
	fz = Fn8686(m, ad, aO, aP)
	a = m.M
	b = m.StepsLeft
	bM = 1
	fA = m.G1
	if fA == bM {
		bO = ad
		bP = aO
		bQ = aP
		bR = bM
		goto o
	}
	bN = fz
	goto bR
bS:
	m.G0 = ac + 16
	bS = bN
	goto n
N:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	fN = m.G0
	bU = 16
	aQ = fN - bU
	m.G0 = aQ
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bV
	fO = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	m.StepsLeft = b - 1
	fP = Fn8588(m, fO)
	a = m.M
	b = m.StepsLeft
	m.G0 = aQ + bU
	af = base.B2i32(base.B2i32(fP != 0) == 0)
	goto O
P:
	if af != 0 {
		bX = af
		goto T
	}
	ag = u + 12
	goto Q
R:
	fS = m.G1
	if fS == 2 {
		goto bZ
	}
	aS = ag
	aT = c
	aU = 1
b0:
	f0 = m.G1
	f1 = m.G1
	if f1 == 2 {
		goto b1
	}
	bW = 0
b2:
	if base.B2i32(f0 == 0)|base.B2i32(bW == 0) != 0 {
		goto b3
	}
b4:
	ga = m.G1
	if ga == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gk = m.G1
	if gk == 1 {
		k = c
		l = ag
		n = e
		o = 5
		goto a
	}
	goto S
bZ:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 12
	fW = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(aR)))
	fY = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aS = fY
	aT = fZ
	aU = fX
	goto b0
b5:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = aV
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aT
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 12
	goto p
b1:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	bW = f7
	goto b2
b3:
	aV = 0
	m.StepsLeft = b - 1
	f8 = Fn8797(m, aT, aV, aU, aS, aV)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		goto b5
	}
	goto b4
U:
	m.G0 = u + 16
	m.StepsLeft = b
	return c
W:
	gn = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = gn
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3993(m, ah, 16803726, 0)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		k = ah
		l = aX
		n = aY
		o = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	b1 = 1
	m.StepsLeft = b - 1
	Fn8601(m, aZ, 0, b1)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == b1 {
		k = aZ
		l = bZ
		n = b0
		o = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6868(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, c7, c8, c9, da, db, K, dc, dd, de, df, d, c, bm, L, dg int32
	var dh, di, dj, dk, dl, dm, n, dn, as, do, bn, N, bo, O, P, at int32
	var r, au, bp, bq, br, Q, bs, av, aw, bt, bu, bv, R, bw, o, g int32
	var bx, by, S, ax, ay, az, aA, s, bz, bA, dp, aB, bB, aC, dq, bC int32
	var bD, dr, ds, dt, du, dv, bE, dw, dx, t, bF, dy, dz, dA, dB, dC int32
	var dD, dE, aD, dF, T, dG, bG, bH, bI, bJ, bK, aE, U, dH, bL, dI int32
	var dJ, aF, dK, V, bM, dL, dM, bN, dN, bO, dO, bP, bQ, bR, dP, dQ int32
	var dR, dS, dT, dU, bS, dV, dW, dX, W, dY, bT, e, aG, dZ, aH, d0 int32
	var bU, d1, aI, bV, aJ, d2, bW, d3, d4, d5, d6, d7, bX, d8, d9, u int32
	var bY, ea, eb, ec, ed, ee, ef, eg, aK, eh, X, ei, bZ, b0, b1, b2 int32
	var b3, aL, Y, ej, b4, ek, el, aM, em, Z, b5, en, eo, b6, ep, b7 int32
	var eq, b8, b9, ca, er, es, et, eu, ev, ew, cb, ex, ey, ez, aa, cc int32
	var eA, cd, f, aN, eB, aO, aP, ce, eC, aQ, cf, cg, eD, ch, ci, cj int32
	var aR, aS, ck, eE, cl, v, ab, eF, aT, aU, cm, eG, aV, cn, co, eH int32
	var cp, cq, cr, aW, aX, cs, eI, ct, w, x, eJ, cu, cv, ac, i, cw int32
	var ad, eK, ae, p, eL, eM, cx, cy, cz, af, y, eN, aY, z, aZ, cA int32
	var cB, cC, ag, cD, a0, a1, cE, cF, cG, ah, cH, q, h, cI, ai, a2 int32
	var a3, a4, A, cJ, cK, cL, a5, a6, a7, aj, eO, a8, eP, eQ, eR, eS int32
	var eT, a9, eU, eV, eW, B, cM, cN, eX, eY, eZ, e0, e1, e2, e3, cO int32
	var e4, cP, e5, ak, al, e6, cQ, ba, e7, e8, j, e9, bb, cR, fa, cS int32
	var cT, fb, fc, fd, fe, ff, fg, bc, fh, fi, fj, cU, fk, bd, fl, am int32
	var C, k, D, fm, fn, fo, be, fp, cV, bf, cW, bg, fq, bh, fr, fs int32
	var ft, fu, fv, bi, fw, fx, fy, E, cX, cY, fz, fA, fB, fC, fD, fE int32
	var fF, cZ, fG, c0, fH, an, ao, fI, c1, bj, fJ, fK, l, fL, bk, c2 int32
	var fM, c3, c4, fN, fO, fP, fQ, fR, fS, bl, fT, fU, fV, c5, fW, c6 int32
	var ap, fX, F, G, H, I, J, fY, fZ, f0, f1, f2, f3, aq, f4, f5 int32
	var f6 int32
	ar = 0
	c7 = m.G1
	if c7 == 2 {
		goto y
	}
	d = l0
	c = l1
	bm = ar
	L = ar
z:
	dg = m.G1
	if dg == 2 {
		goto A
	}
	n = ar
B:
	dn = m.G1
	if dn != 0 {
		goto C
	}
	as = base.B2i32(d&1 == 0)
D:
	do = m.G1
	if do == 0 {
		goto E
	}
	aC = as
F:
	dq = m.G1
	bC = 0
	if base.B2i32(dq == bC)|base.B2i32(n == bC) != 0 {
		goto G
	}
	bT = d
H:
	e = bT
	aG = aC
i:
	dZ = m.G1
	if dZ != 0 {
		goto I
	}
	aH = base.B2i32(c&1 == 0)
J:
	d0 = m.G1
	if d0 == 0 {
		goto K
	}
	aJ = aH
L:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(n == 1) != 0 {
		goto M
	}
	cd = c
N:
	f = cd
	aN = aJ
j:
	eB = m.G1
	if eB == 0 {
		goto O
	}
	cv = aN
P:
	ac = e
	i = f
	cw = cv
	ad = L
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = m.G1
	if eK == 0 {
		goto R
	}
	ae = ac
	p = cw
S:
	eL = m.G1
	if eL == 0 {
		goto T
	}
	a5 = ae
	a6 = i
	a7 = p
	aj = ad
U:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(n == 2) != 0 {
		goto V
	}
	bd = a5
W:
	fl = m.G1
	if fl == 0 {
		goto X
	}
	am = bd
	C = a6
	k = a7
	D = aj
k:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(n == 3) != 0 {
		goto Y
	}
	be = am
Z:
	fp = m.G1
	if fp == 0 {
		goto aa
	}
	cV = be
	bf = C
	cW = k
	bg = D
ab:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(n == 4) != 0 {
		goto ac
	}
	c6 = bf
ad:
	ap = c6
f:
	fX = m.G1
	if fX == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(K)))
	dd = *(*int32)(unsafe.Add(a, uint32(K)+8))
	de = *(*int32)(unsafe.Add(a, uint32(K)+12))
	df = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d = dc
	c = df
	bm = dd
	L = de
	goto z
a:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = J
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = I
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 16
	m.StepsLeft = b
	return 0
A:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	n = dm
	goto B
C:
	as = bm
	goto D
E:
	if as == 0 {
		goto af
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aB = dp & 32
	if aB != 0 {
		e = d
		aG = aB
		goto i
	}
	bB = aB
ag:
	aC = bB
	goto F
af:
	if c&1 != 0 {
		goto ah
	}
	bA = base.B2i32(d < 0)
	if d < 0 {
		bB = bA
		goto ag
	}
	e = d
	aG = bA
	goto i
ah:
	bn = 1
	N = c >> (uint(bn) % 32)
	bo = c >> 31
	O = N ^ bo - bo
	P = d >> (uint(bn) % 32)
	if P == 0 {
		ay = d
		az = P
		aA = N
		s = O
		goto l
	}
	at = P >> 31
	r = P ^ at - at
	if N == 0 {
		goto ai
	}
	au = 0
	if (r|O)&1 == au {
		goto aj
	}
	bt = r
	bu = au
	bv = O
ak:
	R = bt
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 1
	if R&bw == 0 {
		R = int32(uint32(R) >> (uint(bw) % 32))
		goto al
	}
	o = R
	g = bv
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 1
	if g&bx == 0 {
		g = int32(uint32(g) >> (uint(bx) % 32))
		goto m
	}
	by = g - o
	if uint32(o) < uint32(g) {
		goto am
	}
	S = g
an:
	if uint32(g) < uint32(o) {
		goto ao
	}
	ax = by
ap:
	if ax != 0 {
		o = S
		g = ax
		goto m
	}
	ay = by
	az = g
	aA = S
	s = S << (uint(bu) % 32)
l:
	if s+1073741824 < 0 {
		cV = ay
		bf = az
		cW = aA
		bg = s
		goto ab
	}
	bz = 1
	m.StepsLeft = b
	return s<<(uint(bz)%32) | bz
ai:
	ay = at
	az = r
	aA = N
	s = r
	goto l
aj:
	bp = r
	bq = au
	br = O
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	bs = bq + Q
	av = int32(uint32(bp) >> (uint(Q) % 32))
	aw = int32(uint32(br) >> (uint(Q) % 32))
	if (av|aw)&Q == 0 {
		bp = av
		bq = bs
		br = aw
		goto aq
	}
	bt = av
	bu = bs
	bv = aw
	goto ak
am:
	S = o
	goto an
ao:
	ax = o - g
	goto ap
G:
	bD = 0
	dr = m.G1
	if dr == 2 {
		goto ar
	}
	t = d
	bF = bD
as:
	dy = m.G1
	if dy == 2 {
		goto at
	}
	aD = bD
au:
	dF = m.G1
	if dF != 0 {
		goto av
	}
	T = base.B2i32(t&1 == 0)
aw:
	dG = m.G1
	if dG == 0 {
		goto ax
	}
	aE = t
	U = T
ay:
	dH = m.G1
	bL = 0
	if base.B2i32(dH == bL)|base.B2i32(aD == bL) != 0 {
		goto az
	}
	aF = aE
aA:
	dK = m.G1
	if dK == 0 {
		goto aB
	}
	V = aF
	bM = U
aC:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(aD == 1) != 0 {
		goto aD
	}
	bO = V
aE:
	dO = m.G1
	if dO == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dY = m.G1
	if dY == 1 {
		F = d
		G = c
		H = aC
		I = L
		J = 0
		goto a
	}
	bT = W
	goto H
ar:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 8
	dv = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(bE)))
	dx = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	t = dw
	bF = dx
	goto as
n:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bR
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bP
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bQ
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 8
	W = 0
	goto d
at:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aD = dE
	goto au
av:
	T = bF
	goto aw
ax:
	if T != 0 {
		V = t
		bM = T
		goto aC
	}
	bG = 0
	bH = t >> 1
	bI = bG - bH
	bJ = base.B2i32(bH == -1073741824)
	if bJ != bG {
		aE = bJ
		U = bI
		goto ay
	}
	bK = 1
	W = bI<<(uint(bK)%32) | bK
	goto d
az:
	m.StepsLeft = b - 1
	dI = Fn3269(m, U)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bP = aE
		bQ = U
		bR = 0
		goto n
	}
	aF = dI
	goto aA
aB:
	W = aF
	goto d
aD:
	m.StepsLeft = b - 1
	dM = Fn3308(m, V)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dN = m.G1
	if dN == bN {
		bP = V
		bQ = bM
		bR = bN
		goto n
	}
	bO = dM
	goto aE
aF:
	W = bO
	goto d
I:
	aH = aG
	goto J
K:
	if aH == 0 {
		goto aG
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aI = d1 & 32
	if aI != 0 {
		f = c
		aN = aI
		goto j
	}
	bV = aI
aH:
	aJ = bV
	goto L
aG:
	bU = base.B2i32(c < 0)
	if c < 0 {
		bV = bU
		goto aH
	}
	f = c
	aN = bU
	goto j
M:
	bW = 0
	d3 = m.G1
	if d3 == 2 {
		goto aI
	}
	u = c
	bY = bW
aJ:
	ea = m.G1
	if ea == 2 {
		goto aK
	}
	aK = bW
aL:
	eh = m.G1
	if eh != 0 {
		goto aM
	}
	X = base.B2i32(u&1 == 0)
aN:
	ei = m.G1
	if ei == 0 {
		goto aO
	}
	aL = u
	Y = X
aP:
	ej = m.G1
	b4 = 0
	if base.B2i32(ej == b4)|base.B2i32(aK == b4) != 0 {
		goto aQ
	}
	aM = aL
aR:
	em = m.G1
	if em == 0 {
		goto aS
	}
	Z = aM
	b5 = Y
aT:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(aK == 1) != 0 {
		goto aU
	}
	b7 = Z
aV:
	eq = m.G1
	if eq == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cc = 1
	eA = m.G1
	if eA == cc {
		F = e
		G = c
		H = aJ
		I = L
		J = cc
		goto a
	}
	cd = aa
	goto N
aI:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bX)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	u = d8
	bY = d9
	goto aJ
o:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = ca
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = b8
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = b9
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 8
	aa = 0
	goto e
aK:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aK = eg
	goto aL
aM:
	X = bY
	goto aN
aO:
	if X != 0 {
		Z = u
		b5 = X
		goto aT
	}
	bZ = 0
	b0 = u >> 1
	b1 = bZ - b0
	b2 = base.B2i32(b0 == -1073741824)
	if b2 != bZ {
		aL = b2
		Y = b1
		goto aP
	}
	b3 = 1
	aa = b1<<(uint(b3)%32) | b3
	goto e
aQ:
	m.StepsLeft = b - 1
	ek = Fn3269(m, Y)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		b8 = aL
		b9 = Y
		ca = 0
		goto o
	}
	aM = ek
	goto aR
aS:
	aa = aM
	goto e
aU:
	m.StepsLeft = b - 1
	eo = Fn3308(m, Z)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	ep = m.G1
	if ep == b6 {
		b8 = Z
		b9 = b5
		ca = b6
		goto o
	}
	b7 = eo
	goto aV
aW:
	aa = b7
	goto e
O:
	if e&1 != 0 {
		goto aX
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if aO&16384 == 0 {
		goto aY
	}
	aQ = 1
	cf = aO & 16744448
	if cf == 0 {
		v = aQ
		goto b
	}
	cg = e + 12
	eD = *(*int32)(unsafe.Add(a, uint32(cg)))
	if eD == 0 {
		goto aZ
	}
	ab = 0
g:
	if ab != 0 {
		ap = f
		goto f
	}
a0:
	if f&1 != 0 {
		goto a1
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if aT&16384 == 0 {
		goto a2
	}
	aV = 1
	cn = aT & 16744448
	if cn == 0 {
		w = aV
		goto c
	}
	co = f + 12
	eH = *(*int32)(unsafe.Add(a, uint32(co)))
	if eH == 0 {
		goto a3
	}
	x = 0
h:
	eJ = base.B2i32(x == 0)
	if x == 0 {
		cu = eJ
		goto p
	}
	m.StepsLeft = b
	return e
aX:
	if e != 1 {
		goto a0
	}
	ap = f
	goto f
b:
	ab = v
	goto g
q:
	v = 1
	goto b
r:
	aS = aR<<2 + cj - 4
	ck = aR
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if eE != 0 {
		goto a5
	}
	cl = ck - 1
	if cl != 0 {
		aS = aS - 4
		ck = cl
		goto a4
	}
	goto q
aZ:
	if cf == 32768 {
		v = aQ
		goto b
	}
	ci = int32(uint32(aO)>>15) & 511
	if ci == 0 {
		v = aQ
		goto b
	}
	cj = cg
	aR = ci
	goto r
a6:
	ch = 1
	if aP != ch {
		cj = ce
		aR = aP
		goto r
	}
	v = ch
	goto b
aY:
	aP = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aP == 0 {
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e+16)))
	eC = *(*int32)(unsafe.Add(a, uint32(ce)))
	if eC == 0 {
		goto a6
	}
	ab = 0
	goto g
a5:
	ab = 0
	goto g
p:
	cv = cu
	goto P
a1:
	eF = base.B2i32(f != 1)
	if f != 1 {
		cu = eF
		goto p
	}
	m.StepsLeft = b
	return e
c:
	x = w
	goto h
s:
	w = 1
	goto c
t:
	aX = aW<<2 + cr - 4
	cs = aW
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eI != 0 {
		goto a8
	}
	ct = cs - 1
	if ct != 0 {
		aX = aX - 4
		cs = ct
		goto a7
	}
	goto s
a3:
	if cn == 32768 {
		w = aV
		goto c
	}
	cq = int32(uint32(aT)>>15) & 511
	if cq == 0 {
		w = aV
		goto c
	}
	cr = co
	aW = cq
	goto t
a9:
	cp = 1
	if aU != cp {
		cr = cm
		aW = aU
		goto t
	}
	w = cp
	goto c
a2:
	aU = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aU == 0 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f+16)))
	eG = *(*int32)(unsafe.Add(a, uint32(cm)))
	if eG == 0 {
		goto a9
	}
	x = 0
	goto h
a8:
	x = 0
	goto h
R:
	ae = base.B2i32(ac&1 == 0)
	p = ac
	goto S
T:
	if ae != 0 {
		am = ae
		C = i
		k = p
		D = ad
		goto k
	}
	if p == 1 {
		ap = i
		goto f
	}
	eM = base.B2i32(i&1 == 0)
	if i&1 == 0 {
		am = eM
		C = i
		k = p
		D = ad
		goto k
	}
	cx = 1
	cy = i >> (uint(cx) % 32)
	cz = i >> 31
	af = cy ^ cz - cz
	y = p >> (uint(cx) % 32)
	eN = base.B2i32(y == 0)
	if y == 0 {
		a3 = y
		a4 = eN
		A = af
		goto u
	}
	aY = y >> 31
	z = aY ^ y - aY
	if cy == 0 {
		goto ba
	}
	aZ = 0
	if (z|af)&1 == aZ {
		goto bb
	}
	cE = z
	cF = aZ
	cG = af
bc:
	ah = cE
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = 1
	if ah&cH == 0 {
		ah = int32(uint32(ah) >> (uint(cH) % 32))
		goto bd
	}
	q = ah
	h = cG
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = 1
	if h&cI == 0 {
		h = int32(uint32(h) >> (uint(cI) % 32))
		goto v
	}
	if uint32(q) < uint32(h) {
		goto be
	}
	ai = h
bf:
	if uint32(h) < uint32(q) {
		goto bg
	}
	a2 = h - q
bh:
	if a2 != 0 {
		q = ai
		h = a2
		goto v
	}
	a3 = h
	a4 = ai
	A = ai << (uint(cF) % 32)
u:
	cJ = 0
	cK = base.B2i32(A+1073741824 < cJ)
	if cK == cJ {
		goto bi
	}
	a5 = cK
	a6 = a3
	a7 = a4
	aj = A
	goto U
ba:
	a3 = z
	a4 = aY
	A = z
	goto u
bb:
	cA = z
	cB = aZ
	cC = af
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 1
	cD = cB + ag
	a0 = int32(uint32(cA) >> (uint(ag) % 32))
	a1 = int32(uint32(cC) >> (uint(ag) % 32))
	if (a0|a1)&ag == 0 {
		cA = a0
		cB = cD
		cC = a1
		goto bj
	}
	cE = a0
	cF = cD
	cG = a1
	goto bc
be:
	ai = q
	goto bf
bg:
	a2 = q - h
	goto bh
bi:
	cL = 1
	m.StepsLeft = b
	return A<<(uint(cL)%32) | cL
V:
	a8 = 0
	eP = m.G1
	if eP == 2 {
		goto bk
	}
	B = aj
	cM = a8
	cN = a8
bl:
	eX = m.G1
	if eX == 2 {
		goto bm
	}
	cO = a8
bn:
	e4 = m.G1
	if e4 == 0 {
		goto bo
	}
	ak = cM
	al = cN
bp:
	e6 = m.G1
	cQ = 0
	if base.B2i32(e6 == cQ)|base.B2i32(cO == cQ) != 0 {
		goto bq
	}
	j = ak
br:
	e9 = m.G1
	if e9 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fk = m.G1
	if fk == 1 {
		F = a5
		G = a6
		H = a7
		I = aj
		J = 2
		goto a
	}
	bd = cU
	goto W
bk:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 12
	eT = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(a9)))
	eV = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	B = eU
	cM = eV
	cN = eW
	goto bl
bt:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = B
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = al
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 12
	cU = 0
	goto w
bm:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	cO = e3
	goto bn
bo:
	cP = B >> 31
	e5 = *(*int32)(unsafe.Add(a, _consts[36]))
	ak = e5
	al = cP ^ B - cP
	goto bp
bq:
	ba = 1
	m.StepsLeft = b - 1
	e7 = Fn3252(m, ak, ba, ba)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == ba {
		goto bt
	}
	j = e7
	goto br
bs:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if bb&16384 != 0 {
		goto bu
	}
	fa = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = al
	cS = bb
	cT = 1
bv:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = cT
	if B < 0 {
		goto bw
	}
bx:
	cU = j
	goto w
bu:
	cR = bb&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	cS = cR
	cT = al
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(j))) = cS & -8193
	goto bx
X:
	m.StepsLeft = b
	return bd
Y:
	m.StepsLeft = b - 1
	fn = Fn5916(m, C, k)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		F = am
		G = C
		H = k
		I = D
		J = 3
		goto a
	}
	be = fn
	goto Z
aa:
	ac = be
	i = k
	cw = k
	ad = D
	goto Q
ac:
	bh = 0
	fr = m.G1
	if fr == 2 {
		goto by
	}
	E = bg
	cX = bh
	cY = bh
bz:
	fz = m.G1
	if fz == 2 {
		goto bA
	}
	cZ = bh
bB:
	fG = m.G1
	if fG == 0 {
		goto bC
	}
	an = cX
	ao = cY
bD:
	fI = m.G1
	c1 = 0
	if base.B2i32(fI == c1)|base.B2i32(cZ == c1) != 0 {
		goto bE
	}
	l = an
bF:
	fL = m.G1
	if fL == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fW = m.G1
	if fW == 1 {
		F = cV
		G = bf
		H = cW
		I = bg
		J = 4
		goto a
	}
	c6 = c5
	goto ad
by:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 12
	fv = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(bi)))
	fx = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	E = fw
	cX = fx
	cY = fy
	goto bz
bH:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = E
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = ao
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 12
	c5 = 0
	goto x
bA:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cZ = fF
	goto bB
bC:
	c0 = E >> 31
	fH = *(*int32)(unsafe.Add(a, _consts[36]))
	an = fH
	ao = c0 ^ E - c0
	goto bD
bE:
	bj = 1
	m.StepsLeft = b - 1
	fJ = Fn3252(m, an, bj, bj)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == bj {
		goto bH
	}
	l = fJ
	goto bF
bG:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if bk&16384 != 0 {
		goto bI
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = ao
	c3 = bk
	c4 = 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = c4
	if E < 0 {
		goto bK
	}
bL:
	c5 = l
	goto x
bI:
	c2 = bk&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	c3 = c2
	c4 = ao
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(l))) = c3 & -8193
	goto bL
ae:
	m.StepsLeft = b
	return ap
}
func Fn6879(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, cU, cV, cW, cX, cY, N, cZ, c0, c1, c2, c3, f, c, bK, e int32
	var y, c4, c5, c6, c7, c8, c9, da, h, db, aZ, dc, dd, bL, bM, de int32
	var df, dg, dh, ap, aq, di, bN, dj, dk, a0, dl, z, bO, A, dm, dn int32
	var B, do, dp, a1, dq, dr, ds, dt, du, O, dv, dw, dx, j, bP, bQ int32
	var dy, dz, dA, dB, dC, dD, dE, C, dF, bR, a2, k, dG, dH, bS, bT int32
	var dI, i, dJ, D, P, dK, bU, dL, dM, dN, Q, dO, bV, dP, dQ, dR int32
	var dS, dT, a3, dU, R, S, dV, dW, dX, dY, dZ, bW, d0, T, U, V int32
	var d1, d2, d3, d4, d5, d6, W, d7, d8, d9, a4, bX, ea, ar, eb, bY int32
	var ec, ed, ee, ef, eg, as, eh, ei, ej, a5, a6, bZ, ek, el, em, en int32
	var eo, ep, eq, a7, er, es, a8, b0, b1, et, at, au, a9, eu, b2, ev int32
	var ew, l, ex, ba, ey, ez, eA, b3, eB, eC, b4, b5, b6, eD, eE, eF int32
	var eG, eH, eI, av, eJ, eK, eL, b7, eM, bb, eN, d, eO, b8, b9, bc int32
	var g, eP, n, bd, eQ, eR, be, eS, ca, bf, bg, eT, X, cb, eU, aw int32
	var cc, bh, bi, bj, Y, eV, ax, eW, eX, eY, eZ, e0, Z, e1, e2, e3 int32
	var e4, e5, E, ay, cd, ce, cf, e6, e7, e8, e9, fa, fb, fc, bk, fd int32
	var fe, u, cg, aa, az, aA, ff, ch, fg, fh, ab, fi, bl, fj, bm, aB int32
	var fk, fl, ci, aC, cj, fm, bn, fn, fo, bo, fp, ck, cl, cm, fq, cn int32
	var co, cp, fr, fs, ft, fu, fv, fw, ac, fx, fy, fz, cq, fA, ad, fB int32
	var cr, aD, fC, cs, fD, ct, cu, cv, cw, v, fE, cx, bp, aE, fF, cy int32
	var cz, F, G, fG, cA, fH, cB, fI, fJ, fK, aF, aG, aH, aI, fL, fM int32
	var fN, bq, fO, H, I, ae, af, ag, fP, cC, fQ, fR, fS, fT, fU, aJ int32
	var fV, fW, fX, fY, br, bs, bt, cD, fZ, f0, f1, f2, f3, f4, f5, bu int32
	var f6, f7, J, aK, aL, w, f8, cE, f9, ga, gb, gc, bv, gd, bw, ge int32
	var gf, cF, gg, cG, cH, gh, gi, gj, gk, gl, gm, aM, gn, gp, gq, cI int32
	var gr, bx, gs, aN, aO, aP, aQ, aR, gt, cJ, gu, gv, gw, gx, gy, gz int32
	var gA, cK, gB, gC, gD, gE, gF, gG, gH, cL, gI, gJ, by, gK, cM, cN int32
	var gL, gM, gN, gO, gP, gQ, gR, cO, gS, gT, gU, gV, gW, gX, gY, bz int32
	var bA, bB, bC, aS, cP, gZ, cQ, ah, x, K, ai, aj, g0, g1, g2, g3 int32
	var aT, bD, bE, g4, g5, g6, cR, g7, o, p, q, r, s, t, g8, g9 int32
	var ha, hb, hc, hd, ak, he, hf, hg int32
	var cS, hh, hi, al, L, hj, aU, hk, aV, aW, aX, aY, hl, bF, am, an float64
	var hm, cT, bG, bH, bI, bJ float64
	ao = 0
	cU = m.G1
	if cU == 2 {
		goto w
	}
	f = l0
	c = l1
	bK = ao
	e = ao
	y = ao
x:
	c4 = m.G1
	if c4 == 2 {
		goto y
	}
	h = ao
z:
	db = m.G1
	if db != 0 {
		goto A
	}
	aZ = c & 1
B:
	dc = m.G1
	if dc == 0 {
		goto C
	}
	ap = aZ
	aq = y
D:
	di = m.G1
	bN = 0
	if base.B2i32(di == bN)|base.B2i32(h == bN) != 0 {
		goto E
	}
	a0 = f
F:
	dl = m.G1
	if dl == 0 {
		goto G
	}
	z = a0
	bO = ap
	A = aq
H:
	dm = m.G1
	if dm == 0 {
		goto I
	}
	B = bO
J:
	do = m.G1
	if do == 0 {
		goto K
	}
L:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 1) != 0 {
		goto M
	}
	ar = z
N:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 2) != 0 {
		goto O
	}
	bb = ar
P:
	eN = m.G1
	if eN == 0 {
		goto Q
	}
	d = bb
R:
	eO = m.G1
	if eO == 0 {
		goto S
	}
	bc = B
	g = A
T:
	eP = m.G1
	if eP == 0 {
		goto U
	}
	n = bc
	bd = e
V:
	eQ = m.G1
	if eQ == 0 {
		goto W
	}
	bj = n
	Y = bd
X:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(h == 3) != 0 {
		goto Y
	}
	ad = bj
Z:
	fB = m.G1
	if fB == 0 {
		goto aa
	}
	cr = ad
	aD = Y
ab:
	fC = m.G1
	if fC == 0 {
		goto ac
	}
	cv = cr
ad:
	cw = cv
	v = aD
ae:
	fE = m.G1
	if fE == 0 {
		goto af
	}
	bp = cw
	aE = v
j:
	fF = m.G1
	if fF == 0 {
		goto ag
	}
	cz = bp
ah:
	F = cz
	G = aE
b:
	fG = m.G1
	if fG == 0 {
		goto ai
	}
	aF = c
	aG = F
	aH = G
	aI = g
aj:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(h == 4) != 0 {
		goto ak
	}
	bq = d
al:
	fO = m.G1
	if fO == 0 {
		goto am
	}
	H = bq
	I = aF
	ae = aG
	af = aH
	ag = aI
h:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(h == 5) != 0 {
		goto an
	}
	bx = H
ao:
	gs = m.G1
	if gs == 0 {
		goto ap
	}
	aN = bx
	aO = I
	aP = ae
	aQ = af
	aR = ag
k:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(h == 6) != 0 {
		goto aq
	}
ar:
	gY = m.G1
	if gY == 0 {
		goto as
	}
	bz = aN
	bA = aO
	bB = aP
	bC = aQ
	aS = aR
l:
	if aS != 0 {
		goto at
	}
	cP = 18726620
au:
	gZ = m.G1
	if gZ != 0 {
		goto av
	}
	cQ = cP
aw:
	ah = bz
	x = bA
	K = cQ
	ai = bC
	aj = aS
e:
	g0 = m.G1
	if g0 == 0 {
		goto ax
	}
	aT = ah
	bD = x
	bE = K
ay:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(h == 7) != 0 {
		goto az
	}
	cR = aT
aA:
	g7 = m.G1
	if g7 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 20
	cY = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)))
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	f = cZ
	c = c3
	bK = c0
	e = c1
	y = c2
	goto x
a:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = t
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = o
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = s
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 20
	m.StepsLeft = b
	return 0
y:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	h = da
	goto z
A:
	aZ = bK
	goto B
C:
	if aZ == 0 {
		goto aC
	}
aD:
	df = base.B2i32(c == 1)
	if c == 1 {
		aN = f
		aO = c
		aP = df
		aQ = e
		aR = y
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dh = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ap = dh
	aq = dg
	goto D
aC:
	dd = base.B2i32(c == 0)
	if c == 0 {
		H = f
		I = c
		ae = dd
		af = e
		ag = y
		goto h
	}
	bL = c & 2
	if bL != 0 {
		H = f
		I = c
		ae = bL
		af = e
		ag = y
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	de = base.B2i32(bM&31 != 10)
	if bM&31 != 10 {
		z = f
		bO = de
		A = y
		goto H
	}
	goto aD
E:
	m.StepsLeft = b - 1
	dj = Fn6876(m, f, ap, aq, c, 3, 47)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		o = f
		p = c
		q = ap
		r = e
		s = aq
		t = 0
		goto a
	}
	a0 = dj
	goto F
G:
	m.StepsLeft = b
	return a0
I:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	B = dn&31 - 4
	goto J
K:
	switch B {
	case 0:
	default:
		H = z
		I = c
		ae = B
		af = e
		ag = A
		goto h
	case 11:
		d = z
		goto R
	}
	goto L
M:
	a1 = 0
	cS = float64(0)
	dq = m.G1
	if dq == 2 {
		goto aE
	}
	j = z
	bP = a1
	bQ = a1
	al = cS
	L = cS
aF:
	dy = m.G1
	if dy == 2 {
		goto aG
	}
	C = a1
aH:
	dF = m.G1
	if dF == 0 {
		goto aI
	}
	a2 = bP
	k = bQ
aJ:
	dG = m.G1
	if dG == 0 {
		goto aK
	}
	P = a2
aL:
	dK = m.G1
	bU = 0
	if base.B2i32(dK == bU)|base.B2i32(C == bU) != 0 {
		goto aM
	}
	aU = al
aN:
	dM = m.G1
	if dM == 0 {
		goto aO
	}
	Q = j
aP:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(C == 1) != 0 {
		goto aQ
	}
	aV = L
aR:
	dQ = m.G1
	if dQ != 0 {
		goto aS
	}
	aW = base.F64_div(aU, aV)
aT:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(C == 2) != 0 {
		goto aU
	}
	a3 = Q
aV:
	dU = m.G1
	if dU == 0 {
		goto aW
	}
	R = a3
	S = P
	aX = aW
	aY = aV
m:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(C == 3) != 0 {
		goto aX
	}
	bF = aX
aY:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(C == 4) != 0 {
		goto aZ
	}
	bW = R
a0:
	d0 = m.G1
	if d0 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bX = 1
	ea = m.G1
	if ea == bX {
		o = z
		p = c
		q = B
		r = e
		s = A
		t = bX
		goto a
	}
	ar = a4
	goto N
aE:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 28
	du = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(O)))
	dw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(O)+16))
	hh = *(*float64)(unsafe.Add(a, uint32(O)+20))
	hi = *(*float64)(unsafe.Add(a, uint32(O)+8))
	j = dv
	bP = dw
	bQ = dx
	al = hi
	L = hh
	goto aF
c:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = V
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(W))) = T
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*float64)(unsafe.Add(a, uint32(W)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(W)+20)) = an
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 28
	a4 = 0
	goto i
aG:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	C = dE
	goto aH
aI:
	bR = *(*int32)(unsafe.Add(a, uint32(j+12)))
	a2 = bR & 1
	k = bR
	goto aJ
aK:
	if a2 == 0 {
		goto a2
	}
a3:
	i = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if i&1 != 0 {
		R = j
		S = i
		aX = al
		aY = L
		goto m
	}
	if i == 0 {
		D = i
		goto d
	}
	if i&2 != 0 {
		D = i
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if dJ&31 == 10 {
		R = j
		S = i
		aX = al
		aY = L
		goto m
	}
	D = i
d:
	P = D
	goto aL
a2:
	dH = base.B2i32(k == 0)
	if k == 0 {
		D = dH
		goto d
	}
	bS = k & 2
	if bS != 0 {
		D = bS
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	dI = base.B2i32(bT&31 != 10)
	if bT&31 != 10 {
		D = dI
		goto d
	}
	goto a3
aM:
	m.StepsLeft = b - 1
	hj = Fn6118(m, k)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		T = j
		U = P
		am = al
		an = L
		V = 0
		goto c
	}
	aU = hj
	goto aN
aO:
	dN = *(*int32)(unsafe.Add(a, uint32(j+16)))
	Q = dN
	goto aP
aQ:
	m.StepsLeft = b - 1
	hk = Fn6118(m, Q)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dP = m.G1
	if dP == bV {
		T = Q
		U = P
		am = aU
		an = L
		V = bV
		goto c
	}
	aV = hk
	goto aR
aS:
	aW = aU
	goto aT
aU:
	m.StepsLeft = b - 1
	dS = Fn5888(m, aW)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		T = Q
		U = P
		am = aW
		an = aV
		V = 2
		goto c
	}
	a3 = dS
	goto aV
aW:
	a4 = a3
	goto i
aX:
	m.StepsLeft = b - 1
	hl = Fn5942(m, k, S)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		T = R
		U = S
		am = aX
		an = aY
		V = 3
		goto c
	}
	bF = hl
	goto aY
aZ:
	m.StepsLeft = b - 1
	dY = Fn5888(m, bF)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		T = R
		U = S
		am = bF
		an = aY
		V = 4
		goto c
	}
	bW = dY
	goto a0
a1:
	a4 = bW
	goto i
O:
	bY = 0
	ec = m.G1
	if ec == 2 {
		goto a4
	}
	a5 = ar
	a6 = c
	bZ = bY
	cT = float64(0)
a5:
	ek = m.G1
	if ek == 2 {
		goto a6
	}
	a7 = bY
a7:
	er = m.G1
	if er == 0 {
		goto a8
	}
	at = a5
	au = a6
	a9 = bZ
	bJ = cT
a9:
	eu = m.G1
	b2 = 0
	if base.B2i32(eu == b2)|base.B2i32(a7 == b2) != 0 {
		goto ba
	}
	l = au
bb:
	ex = m.G1
	if ex == 0 {
		goto bc
	}
	ba = at
bd:
	ey = m.G1
	if ey == 0 {
		goto be
	}
bf:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(a7 == 1) != 0 {
		goto bg
	}
f:
	eC = m.G1
	if eC == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eM = m.G1
	if eM == 1 {
		o = ar
		p = c
		q = B
		r = e
		s = A
		t = 2
		goto a
	}
	bb = b7
	goto P
a4:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 20
	eg = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	hm = *(*float64)(unsafe.Add(a, uint32(as)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(as)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(as)+4))
	a5 = eh
	a6 = ej
	bZ = ei
	cT = hm
	goto a5
o:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = b6
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(av))) = b4
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = b5
	*(*float64)(unsafe.Add(a, uint32(av)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = a9
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	b7 = 0
	goto n
a6:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	a7 = eq
	goto a7
a8:
	es = m.G0
	a8 = es - 16
	m.G0 = a8
	b0 = 12
	bG = *(*float64)(unsafe.Add(a, uint32(a5+b0)))
	bH = *(*float64)(unsafe.Add(a, uint32(a6+b0)))
	if base.F64_ne(bH, float64(0)) != 0 {
		goto bi
	}
	if base.F64_eq(bG, float64(0)) != 0 {
		bI = math.Float64frombits(uint64(0x7ff8000000000000))
		goto p
	}
	bI = base.F64_mul(base.F64_mul(bG, base.F64_copysign(float64(1), bH)), math.Float64frombits(uint64(0x7ff0000000000000)))
p:
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = b1
	et = *(*int32)(unsafe.Add(a, _consts[37]))
	at = b1
	au = et
	a9 = a8
	bJ = bI
	goto a9
bi:
	bI = base.F64_div(bG, bH)
	goto p
ba:
	m.StepsLeft = b - 1
	ev = Fn4462(m, at, au, 4, 20)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		b4 = at
		b5 = au
		b6 = 0
		goto o
	}
	l = ev
	goto bb
bc:
	*(*float64)(unsafe.Add(a, uint32(l+12))) = bJ
	ba = base.B2i32(l == 0)
	goto bd
be:
	if ba != 0 {
		goto f
	}
	if l&3 != 0 {
		goto f
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ez&8 != 0 {
		goto f
	}
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn8431(m, l)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	eB = m.G1
	if eB == b3 {
		b4 = ba
		b5 = l
		b6 = b3
		goto o
	}
	goto f
bh:
	m.G0 = a9 + 16
	b7 = l
	goto n
Q:
	m.StepsLeft = b
	return bb
S:
	b8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b9 = base.B2i32(b8 == 1)
	if b8 == 1 {
		aN = d
		aO = c
		aP = b9
		aQ = e
		aR = A
		goto k
	}
	bc = b9
	g = d & 1
	goto T
U:
	if g != 0 {
		bp = bc
		aE = e
		goto j
	}
	n = d & 2
	bd = base.B2i32(d == 0)
	goto V
W:
	if bd != 0 {
		goto q
	}
	if n != 0 {
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	be = eR&31 - 10
	switch be {
	case 0:
		bp = n
		aE = be
		goto j
	default:
	case 5:
		cr = n
		aD = be
		goto ab
	}
q:
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	ca = eS & 32
	if ca != 0 {
		bh = n
		bi = ca
		goto r
	}
	bf = 0
	bg = base.B2i32(d == bf)
	eT = base.B2i32(bg == base.B2i32(n == bf))
	if bg == base.B2i32(n == bf) {
		F = eT
		G = bg
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cb = *(*int32)(unsafe.Add(a, _consts[6]))
	eU = base.B2i32(X == cb)
	if X == cb {
		bh = X
		bi = eU
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, _consts[70]))
	cc = base.B2i32(aw == X)
	if aw == X {
		F = cc
		G = aw
		goto b
	}
	bh = cc
	bi = aw
r:
	bj = bh
	Y = bi
	goto X
Y:
	ax = 0
	eW = m.G1
	if eW == 2 {
		goto bj
	}
	E = d
	ay = 3
	cd = ax
	ce = ax
	cf = ax
bk:
	e6 = m.G1
	if e6 == 2 {
		goto bl
	}
	bk = ax
bm:
	fd = m.G1
	if fd == 0 {
		goto bn
	}
	aa = cd
	az = ce
	aA = cf
bo:
	ff = m.G1
	ch = 0
	if base.B2i32(ff == ch)|base.B2i32(bk == ch) != 0 {
		goto bp
	}
	ab = az
bq:
	fi = m.G1
	if fi != 0 {
		goto br
	}
	bl = base.B2i32(ab == 0)
bs:
	fj = m.G1
	if fj == 0 {
		goto bt
	}
	cj = ab
bu:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(bk == 1) != 0 {
		goto bv
	}
	bo = E
bw:
	fp = m.G1
	if fp != 0 {
		goto bx
	}
	if bo&-3 != 0 {
		goto by
	}
	ck = 0
bz:
	cl = ck
bA:
	cm = cl
bB:
	fq = m.G1
	if fq == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fA = m.G1
	if fA == 1 {
		o = d
		p = c
		q = bj
		r = Y
		s = g
		t = 3
		goto a
	}
	ad = cq
	goto Z
bj:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 20
	e0 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	E = e1
	ay = e5
	cd = e2
	ce = e3
	cf = e4
	goto bk
t:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = cp
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = co
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 20
	cq = 0
	goto s
bl:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bk = fc
	goto bm
bn:
	fe = m.G0
	u = fe - 32
	m.G0 = u
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = cg
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 303130
	aa = u
	az = cg
	aA = u + 8
	goto bo
bp:
	m.StepsLeft = b - 1
	fg = Fn8624(m, az, E, 140, aA)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		cn = az
		co = aA
		cp = 0
		goto t
	}
	ab = fg
	goto bq
br:
	bl = aA
	goto bs
bt:
	if bl != 0 {
		aC = ab
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bm == 0 {
		aC = bm
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if fk&15 != 1 {
		aC = aB
		goto g
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	if fl != 3406 {
		aC = aB
		goto g
	}
	if E == ay {
		goto bD
	}
	ci = 0
bE:
	cm = ci
	goto bB
g:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay
	cj = aC
	goto bu
bD:
	ci = 6
	goto bE
bv:
	bn = 1
	m.StepsLeft = b - 1
	fn = Fn8625(m, E, 140, bn, aa)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == bn {
		cn = cj
		co = bl
		cp = bn
		goto t
	}
	bo = fn
	goto bw
bx:
	cl = bo
	goto bA
by:
	ck = 6
	goto bz
bC:
	m.G0 = aa + 32
	cq = cm
	goto s
aa:
	if ad != 0 {
		cw = ad
		v = Y
		goto ae
	}
	F = ad
	G = Y
	goto b
ac:
	cs = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fD = base.B2i32(cs != 3)
	if cs != 3 {
		F = fD
		G = aD
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cu = base.B2i32(ct != 3)
	if ct != 3 {
		F = cu
		G = aD
		goto b
	}
	cv = cu
	goto ad
af:
	if d == 0 {
		goto bF
	}
	if d&2 == 0 {
		ah = d
		x = c
		K = d + 4
		ai = v
		aj = g
		goto e
	}
bF:
	cx = 18725124
	switch d {
	case 0:
		ah = d
		x = c
		K = cx
		ai = v
		aj = g
		goto e
	default:
		bz = d
		bA = c
		bB = cx
		bC = v
		aS = g
		goto l
	case 2:
		goto bG
	case 6:
	}
	ah = d
	x = c
	K = 18725120
	ai = v
	aj = g
	goto e
bG:
	ah = d
	x = c
	K = 18725116
	ai = v
	aj = g
	goto e
ag:
	cy = base.B2i32(d == 3)
	if d == 3 {
		bz = d
		bA = c
		bB = cy
		bC = aE
		aS = g
		goto l
	}
	cz = cy
	goto ah
ai:
	cA = 12
	fH = *(*int32)(unsafe.Add(a, uint32(d+cA)))
	cB = 16
	fI = *(*int32)(unsafe.Add(a, uint32(d+cB)))
	fJ = *(*int32)(unsafe.Add(a, uint32(c+cA)))
	fK = *(*int32)(unsafe.Add(a, uint32(c+cB)))
	aF = fK
	aG = fH
	aH = fJ
	aI = fI
	goto aj
ak:
	m.StepsLeft = b - 1
	fM = Fn6876(m, d, aG, aI, aH, aF, 47)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		o = d
		p = aF
		q = aG
		r = aH
		s = aI
		t = 4
		goto a
	}
	bq = fM
	goto al
am:
	m.StepsLeft = b
	return bq
an:
	cC = 0
	fQ = m.G1
	if fQ == 2 {
		goto bH
	}
	br = H
	bs = I
	bt = 47
	cD = cC
bI:
	fZ = m.G1
	if fZ == 2 {
		goto bJ
	}
	bu = cC
bK:
	f6 = m.G1
	if f6 == 0 {
		goto bL
	}
	aK = br
	aL = bs
	w = cD
bM:
	f8 = m.G1
	cE = 0
	if base.B2i32(f8 == cE)|base.B2i32(bu == cE) != 0 {
		goto bN
	}
bO:
	ga = m.G1
	if ga == 0 {
		goto bP
	}
	bv = aK
bQ:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(bu == 1) != 0 {
		goto bR
	}
	cF = aL
bS:
	gg = m.G1
	if gg == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gr = m.G1
	if gr == 1 {
		o = H
		p = I
		q = ae
		r = af
		s = ag
		t = 5
		goto a
	}
	bx = cI
	goto ao
bH:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 16
	fU = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fW = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	br = fV
	bs = fW
	bt = fX
	cD = fY
	goto bI
v:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = cH
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = cG
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = w
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	cI = 0
	goto u
bJ:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	bu = f5
	goto bK
bL:
	f7 = m.G0
	J = f7 - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = br
	aK = J + 12
	aL = J + 8
	w = J
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn5883(m, aK, aL)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		cG = aK
		cH = 0
		goto v
	}
	goto bO
bP:
	gb = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bv = gc
	goto bQ
bR:
	bw = 1
	m.StepsLeft = b - 1
	ge = Fn8625(m, bv, bt, bw, w)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == bw {
		cG = bv
		cH = bw
		goto v
	}
	cF = ge
	goto bS
bT:
	m.G0 = w + 16
	cI = cF
	goto u
ap:
	m.StepsLeft = b
	return bx
aq:
	cJ = 0
	gu = m.G1
	if gu == 2 {
		goto bU
	}
	cK = cJ
bV:
	gB = m.G1
	if gB == 2 {
		goto bW
	}
	cL = cJ
bX:
	gI = m.G1
	if gI == 0 {
		goto bY
	}
	by = cK
bZ:
	gK = m.G1
	cM = 0
	if base.B2i32(gK == cM)|base.B2i32(cL == cM) != 0 {
		goto b0
	}
b1:
	gM = m.G1
	if gM == 0 {
		goto b2
	}
b3:
	gX = m.G1
	if gX == 1 {
		o = aN
		p = aO
		q = aP
		r = aQ
		s = aR
		t = 6
		goto a
	}
	goto ar
bU:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	cK = gA
	goto bV
b4:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = cN
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	cO = 4
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + cO
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = by
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + cO
	goto b3
bW:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	cL = gH
	goto bX
bY:
	gJ = *(*int32)(unsafe.Add(a, _consts[66]))
	by = gJ
	goto bZ
b0:
	cN = 0
	m.StepsLeft = b - 1
	Fn3993(m, by, 16951680, cN)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		goto b4
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cP = 18725052
	goto au
av:
	cQ = bB
	goto aw
ax:
	g1 = *(*int32)(unsafe.Add(a, uint32(K)))
	g2 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	g3 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	aT = g1
	bD = g3
	bE = g2
	goto ay
az:
	m.StepsLeft = b - 1
	g5 = Fn6872(m, aT, bE, bD)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		o = aT
		p = bD
		q = bE
		r = ai
		s = aj
		t = 7
		goto a
	}
	cR = g5
	goto aA
aB:
	m.StepsLeft = b
	return cR
}
func Fn6973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, be, bf, bg, bh, bi, A, bj, bk, bl, bm, B, V, W, au, bn int32
	var bo, bp, bq, br, bs, bt, av, bu, bv, X, bw, aw, bx, by, bz, bA int32
	var bB, f, bC, bD, bE, bF, bG, bH, bI, bJ, g, d, ax, ay, az, x int32
	var C, D, bK, bL, bM, bN, bO, bP, bQ, j, bR, bS, Y, bT, aA, E int32
	var n, F, bU, aB, Z, bV, bW, bX, bY, bZ, o, b0, b1, b2, b3, b4 int32
	var b5, aa, G, H, I, aC, aD, b6, b7, b8, b9, ca, cb, cc, ab, cd int32
	var ce, ac, aE, cf, cg, ch, J, K, ad, ci, aF, aG, cj, ck, h, cl int32
	var cm, aH, L, N, ae, cn, aI, aJ, aK, co, aL, aM, aN, aO, cp, aP int32
	var cq, cr, aQ, aR, aS, aT, cs, ct, cu, cv, cw, cx, p, cy, cz, cA int32
	var aU, cB, c, cC, aV, aW, k, cD, aX, cE, aY, cF, q, cG, aZ, cH int32
	var a0, cI, cJ, cK, cL, cM, O, cN, cO, cP, cQ, P, af, ag, a1, cR int32
	var cS, cT, cU, cV, cW, cX, a2, cY, cZ, ah, c0, a3, c1, c2, a4, c3 int32
	var c4, c5, c6, c7, c8, c9, Q, da, db, dc, a5, dd, R, de, df, dg int32
	var l, dh, S, di, ai, aj, dj, dk, ak, dl, al, am, dm, dn, do, dp int32
	var dq, dr, y, ds, dt, du, dv, dw, T, an, ao, ap, aq, dx, dy, dz int32
	var dA, dB, dC, dD, ar, dE, a6, dF, dG, as, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, at, dP, dQ, dR, dS, dT, dU, dV, dW, a7, dX, dY, dZ, d0 int32
	var d1, d2, d3, a8, d4, d5, d6, d7, d8, a9, d9, ea, ba, bb, eb, ec int32
	var ed, ee, ef, eg, z, eh, ei, ej, ek, el, r, s, t, u, v, w int32
	var em, en, eo, ep, eq, er, i, es, et, eu, bc, ev, bd, ew, ex, ey int32
	var ez, eA, eB, eC, U, eD, eE, eF int32
	e = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	B = l0
	V = l1
	W = l2
	au = e
j:
	bn = m.G1
	if bn == 2 {
		goto k
	}
	av = e
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	X = au
n:
	bw = m.G1
	aw = 0
	if base.B2i32(bw == aw)|base.B2i32(av == aw) != 0 {
		goto o
	}
	bd = B
p:
	ew = m.G1
	if ew == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	bk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bj
	V = bk
	W = bl
	au = bm
	goto j
r:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(U))) = B
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = X
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	m.StepsLeft = b
	return 0
k:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	av = bt
	goto l
m:
	bv = *(*int32)(unsafe.Add(a, _consts[13]))
	X = bv
	goto n
o:
	bx = m.G1
	if bx == 2 {
		goto s
	}
	g = B
	d = X
	ax = e
	ay = e
	az = e
	x = V
	C = e
	D = W
t:
	bK = m.G1
	if bK == 2 {
		goto u
	}
	j = e
v:
	bR = m.G1
	if bR == 0 {
		goto w
	}
	E = ax
	n = ay
	F = az
x:
	bU = m.G1
	aB = 0
	if base.B2i32(bU == aB)|base.B2i32(j == aB) != 0 {
		goto y
	}
	c = E
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	k = F
B:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	q = C
D:
	cG = m.G1
	if q != 0 {
		goto E
	}
	aZ = 1
F:
	if aZ != 0 {
		goto G
	}
	al = g
	am = d
H:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(j == 5) != 0 {
		goto I
	}
J:
	el = m.G1
	if el == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ev = m.G1
	if ev == 1 {
		goto r
	}
	bd = bc
	goto p
s:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 32
	bB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = bC
	d = bJ
	ax = bF
	ay = bE
	az = bG
	x = bI
	C = bH
	D = bD
	goto t
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = w
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = v
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 32
	bc = 0
	goto c
u:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	j = bQ
	goto v
w:
	bS = m.G0
	Y = bS - 96
	m.G0 = Y
	bT = *(*int32)(unsafe.Add(a, _consts[71]))
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA
	E = bT
	n = Y
	F = aA
	goto x
y:
	Z = 0
	bV = m.G1
	if bV == 2 {
		goto L
	}
	aa = F
	G = E
	H = 6
	I = 424
	aC = Z
	aD = Z
M:
	b6 = m.G1
	if b6 == 2 {
		goto N
	}
	ab = Z
O:
	cd = m.G1
	if cd == 0 {
		goto P
	}
	J = aa
	K = aC
	ad = aD
Q:
	ci = m.G1
	aF = 0
	if base.B2i32(ci == aF)|base.B2i32(ab == aF) != 0 {
		goto R
	}
	h = J
S:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto T
	}
	aH = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if h&3 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L&31 != 26 {
		goto b
	}
	if L&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L & -131078
	aJ = L
	aK = aH
U:
	co = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	aL = aJ
	aM = aK
	aN = base.B2i32(co&64 == 0)
V:
	if aN != 0 {
		goto W
	}
	aO = 1
X:
	if aO != 0 {
		goto Y
	}
Z:
	cr = m.G1
	if cr == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cB = m.G1
	if cB == 1 {
		r = g
		s = d
		t = E
		u = F
		v = C
		w = 0
		goto a
	}
	c = aU
	goto z
L:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 24
	bZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aa = b0
	G = b5
	H = b1
	I = b2
	aC = b3
	aD = b4
	goto M
e:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aT
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ad
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 24
	aU = 0
	goto d
N:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ab = cc
	goto O
P:
	ce = m.G0
	ac = ce - 16
	m.G0 = ac
	aE = 12
	cf = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+aE)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+328)))
	J = ch
	K = ac
	ad = ac + aE
	goto Q
R:
	aG = 1
	m.StepsLeft = b - 1
	cj = Fn4460(m, J, G, H, aG, I, ad)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == aG {
		aQ = J
		aR = H
		aS = I
		aT = 0
		goto e
	}
	h = cj
	goto S
T:
	aL = H
	aM = I
	aN = G
	goto V
b:
	N = int32(uint32(aH-12) >> 2)
	ae = 127
	cn = base.B2i32(uint32(N) < uint32(ae))
	if uint32(N) < uint32(ae) {
		goto ab
	}
	aI = ae
ac:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aI<<19 | 1610612736
	aJ = cn
	aK = N
	goto U
ab:
	aI = N
	goto ac
W:
	aO = cl
	goto X
Y:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ab == 1) != 0 {
		goto ad
	}
ae:
	goto Z
ad:
	m.StepsLeft = b - 1
	Fn4461(m, h)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cq = m.G1
	if cq == aP {
		aQ = h
		aR = aL
		aS = aM
		aT = aP
		goto e
	}
	goto ae
aa:
	m.G0 = K + 16
	aU = h
	goto d
A:
	aV = c + 12
	aW = 0
	base.MemoryFill(m, aV, aW, int32(408))
	base.MemoryFill(m, n, aW, int32(90))
	k = aV
	goto B
C:
	aX = 0
	m.StepsLeft = b - 1
	cE = Fn6972(m, c, g, x, d, D, n, aX, aX)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cF = m.G1
	if cF == aY {
		r = g
		s = d
		t = c
		u = k
		v = C
		w = aY
		goto a
	}
	q = cE
	goto D
E:
	aZ = cG
	goto F
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 2) != 0 {
		goto af
	}
	R = g
ag:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(j == 3) != 0 {
		goto ah
	}
	l = d
ai:
	dh = m.G1
	if dh == 0 {
		goto aj
	}
	S = R
ak:
	di = m.G1
	if di == 0 {
		goto al
	}
	aj = S
am:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(j == 4) != 0 {
		goto an
	}
ao:
	ak = aj
f:
	dl = m.G1
	if dl == 0 {
		goto ap
	}
	al = ak
	am = l
	goto H
af:
	a0 = 0
	cI = m.G1
	if cI == 2 {
		goto aq
	}
	P = g
	af = x
	ag = d
	a1 = a0
ar:
	cR = m.G1
	if cR == 2 {
		goto as
	}
	a2 = a0
at:
	cY = m.G1
	if cY == 0 {
		goto au
	}
	ah = a1
av:
	c0 = m.G1
	a3 = 0
	if base.B2i32(c0 == a3)|base.B2i32(a2 == a3) != 0 {
		goto aw
	}
	a4 = P
ax:
	c3 = m.G1
	if c3 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dd = m.G1
	if dd == 1 {
		r = g
		s = d
		t = c
		u = k
		v = q
		w = 2
		goto a
	}
	R = a5
	goto ag
aq:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	cO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = cN
	af = cO
	ag = cP
	a1 = cQ
	goto ar
az:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ah
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	a5 = 0
	goto g
as:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	a2 = cX
	goto at
au:
	cZ = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = cZ
	goto av
aw:
	m.StepsLeft = b - 1
	c1 = Fn7527(m, ah, P, af, ag)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto az
	}
	a4 = c1
	goto ax
ay:
	a5 = a4
	goto g
ah:
	m.StepsLeft = b - 1
	df = Fn7526(m, R)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		r = R
		s = d
		t = c
		u = k
		v = q
		w = 3
		goto a
	}
	l = df
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	S = base.B2i32(l == 0)
	goto ak
al:
	if S != 0 {
		ak = S
		goto f
	}
	ai = l & 3
	if ai != 0 {
		ak = ai
		goto f
	}
	aj = ai
	goto am
an:
	m.StepsLeft = b - 1
	Fn4467(m, c, l)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		r = aj
		s = l
		t = c
		u = k
		v = q
		w = 4
		goto a
	}
	goto ao
ap:
	m.G0 = n + 96
	bc = c
	goto c
I:
	dn = m.G1
	if dn == 2 {
		goto aA
	}
	T = al
	an = n
	ao = x
	ap = am
	aq = D
aB:
	dx = m.G1
	if dx == 2 {
		goto aC
	}
	ar = e
aD:
	dE = m.G1
	a6 = 0
	if base.B2i32(dE == a6)|base.B2i32(ar == a6) != 0 {
		goto aE
	}
	as = T
aF:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(ar == 1) != 0 {
		goto aG
	}
aH:
	ea = m.G1
	if ea == 0 {
		goto aI
	}
aJ:
	ek = m.G1
	if ek == 1 {
		r = al
		s = am
		t = c
		u = k
		v = q
		w = 5
		goto a
	}
	goto J
aA:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 20
	dr = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(y)))
	dt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	du = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(y)+16))
	T = ds
	an = dw
	ao = dt
	ap = du
	aq = dv
	goto aB
h:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bb
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = an
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 20
	goto aJ
aC:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	ar = dD
	goto aD
aE:
	m.StepsLeft = b - 1
	dF = Fn6966(m, T, ao, ap, aq, an)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		ba = T
		bb = 0
		goto h
	}
	as = dF
	goto aF
aG:
	dI = m.G1
	if dI == 2 {
		goto aK
	}
	at = as
aL:
	dP = m.G1
	dQ = m.G1
	if dQ == 2 {
		goto aM
	}
	a7 = 0
aN:
	if base.B2i32(dP == 0)|base.B2i32(a7 == 0) != 0 {
		goto aO
	}
aP:
	dY = m.G1
	if dY == 0 {
		goto aQ
	}
aR:
	a9 = 1
	d9 = m.G1
	if d9 == a9 {
		ba = as
		bb = a9
		goto h
	}
	goto aH
aK:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	at = dO
	goto aL
aS:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + a8
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = at
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + a8
	goto aR
aM:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	a7 = dW
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4134(m, at, 6, 10)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto aS
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b
	return bd
}
func Fn7052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cn, co, cp, cq, cr, c, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, X, aQ, z, aR, aS, g int32
	var bE, aT, Y, bF, Z, aa, ab, ac, ad, ae, af, ag, ah, cL, cM, cN int32
	var cO, cP, cQ, cR, n, cS, cT, cU, cV, A, B, f, ao, cW, bG, bH int32
	var cX, cY, cZ, c0, c1, ap, c2, c3, c4, c5, aq, aU, aV, bI, c6, c7 int32
	var c8, c9, da, db, dc, bJ, dd, de, aW, df, bK, dg, dh, bL, di, dj int32
	var dk, dl, dm, dn, do, ar, dp, dq, dr, bM, ds, ai, dt, du, as, dv int32
	var bN, dw, aX, dx, dy, dz, dA, dB, aY, dC, dD, dE, aZ, bO, a0, dF int32
	var dG, dH, dI, dJ, dK, dL, at, dM, dN, aj, au, a1, dO, bP, bQ, dP int32
	var dQ, ak, dR, av, dS, a2, a3, dT, bR, dU, dV, o, dW, dX, dY, dZ int32
	var d0, a4, d1, a5, a6, a7, d2, d3, d4, d5, d6, d7, a8, d8, d9, ea int32
	var bS, bT, eb, bU, p, ec, aw, ed, bV, bW, h, bX, q, r, s, t int32
	var u, v, a9, bY, bZ, b0, b1, w, b2, ee, b3, b4, b5, C, b6, ax int32
	var x, ay, y, ef, az, eg, b7, eh, D, i, ei, aA, ej, E, ek, aB int32
	var el, em, ba, en, bb, bc, eo, ep, aC, aD, al, am, eq, er, es, et int32
	var eu, ev, bd, ew, ex, ey, aE, be, aF, ez, eA, eB, eC, eD, eE, eF int32
	var bf, eG, b8, eH, eI, aG, eJ, b9, eK, eL, ca, cb, eM, eN, eO, eP int32
	var eQ, eR, bg, eS, eT, eU, cc, eV, aH, eW, cd, F, j, k, l, eX int32
	var ce, aI, cf, bh, bi, bj, eY, cg, bk, bl, bm, bn, bo, eZ, e0, aJ int32
	var e1, e2, e3, an, aK, aL, bp, aM, aN, e4, e5, e6, e7, aO, aP, ch int32
	var ci, cj, ck, cl, cm, e8, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, e9, fa, fb, fc, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, fd, fe, ff, fg, fh, fi, d, fj int32
	var fk, fl int32
	_, _ = e5, fa
	e = 0
	cn = m.G1
	if cn == 2 {
		goto l
	}
	X = l0
	aQ = l1
	z = l2
	aR = l3
	aS = l4
	g = l5
	bE = e
	aT = e
	Y = e
	bF = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	ah = e
m:
	cL = m.G1
	if cL == 2 {
		goto n
	}
	n = e
o:
	cS = m.G1
	if cS == 0 {
		goto p
	}
	A = aQ
	B = aS
	f = bE
	ao = bF
q:
	cW = m.G1
	bG = 0
	if base.B2i32(cW == bG)|base.B2i32(n == bG) != 0 {
		goto r
	}
	ai = aT
s:
	dt = m.G1
	if dt == 0 {
		goto t
	}
	as = X
u:
	dv = m.G1
	if as != 0 {
		goto v
	}
	bN = 1
w:
	if bN != 0 {
		goto x
	}
	p = ai
y:
	ec = m.G1
	if ec != 0 {
		goto z
	}
	aw = base.B2i32(z <= 0)
A:
	ed = m.G1
	if ed == 0 {
		goto B
	}
	bW = aw
	h = Z
	bX = aa
	q = ac
	r = ad
	s = ae
	t = af
	u = ag
	v = ah
C:
	a9 = bW
	bY = A
	bZ = B
	b0 = g
	b1 = Y
	w = bX
	b2 = ab
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = m.G1
	if ee == 0 {
		goto E
	}
	b4 = bY
	b5 = b0
F:
	C = a9
	b6 = b4
	ax = bZ
	x = b5
	ay = b1
	y = b2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef != 0 {
		goto H
	}
	az = base.B2i32(f == 2)
I:
	eg = m.G1
	if eg == 0 {
		goto J
	}
	aC = az
	aD = ax
	al = ay
	am = y
K:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(n == 2) != 0 {
		goto L
	}
	aH = aC
M:
	eW = m.G1
	if aH&-3 != 0 {
		goto N
	}
	cd = 1
O:
	if cd == 0 {
		an = C
		aK = aH
		aL = aD
		bp = x
		aM = al
		aN = am
		goto P
	}
	F = aH
	j = aD
	k = al
	l = am
b:
	eX = m.G1
	if eX == 0 {
		goto Q
	}
	bh = C
	bi = F
	bj = x
R:
	eY = m.G1
	if eY == 0 {
		goto S
	}
	cg = bh
	bk = bi
	bl = j
	bm = bj
	bn = k
	bo = l
T:
	eZ = m.G1
	if eZ == 0 {
		goto U
	}
	aJ = cg
V:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(n == 3) != 0 {
		goto W
	}
X:
	e3 = m.G1
	if e3 == 0 {
		goto Y
	}
	an = aJ
	aK = bk
	aL = bl
	bp = bm
	aM = bn
	aN = bo
P:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(n == 4) != 0 {
		goto Z
	}
aa:
	e7 = m.G1
	if e7 == 0 {
		goto ab
	}
	cj = an
	ck = aK
	cl = bp
	cm = w
ac:
	e8 = m.G1
	if e8 == 0 {
		goto c
	}
	bq = cj
	br = ck
	bs = aL
	bt = cl
	bu = aM
	bv = h
	bw = cm
	bx = aN
	by = q
	bz = r
	bA = s
	bB = t
	bC = u
	bD = v
e:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(n == 5) != 0 {
		goto ad
	}
c:
	fc = m.G1
	if fc == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 76
	cr = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = cs
	aQ = cK
	z = ct
	aR = cu
	aS = cv
	g = cw
	bE = cx
	aT = cz
	Y = cy
	bF = cA
	Z = cB
	aa = cC
	ab = cD
	ac = cE
	ad = cF
	ae = cG
	af = cH
	ag = cI
	ah = cJ
	goto m
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = W
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = V
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 76
	m.StepsLeft = b
	return 0
n:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	n = cR
	goto o
p:
	cT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	cV = *(*int32)(unsafe.Add(a, uint32(aS+60)))
	A = aQ - X
	B = cV
	f = cT
	ao = cU
	goto q
r:
	bH = 0
	cX = m.G1
	if cX == 2 {
		goto af
	}
	aq = X
	aU = A
	aV = B
	bI = bH
ag:
	c6 = m.G1
	if c6 == 2 {
		goto ah
	}
	bJ = bH
ai:
	dd = m.G1
	if dd == 0 {
		goto aj
	}
	aW = bI
ak:
	df = m.G1
	bK = 0
	if base.B2i32(df == bK)|base.B2i32(bJ == bK) != 0 {
		goto al
	}
	bL = aq
am:
	di = m.G1
	if di == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ds = m.G1
	if ds == 1 {
		G = X
		H = A
		I = B
		J = g
		K = aT
		L = Y
		N = Z
		O = aa
		P = ab
		Q = ac
		R = ad
		S = ae
		T = af
		U = ag
		V = ah
		W = 0
		goto a
	}
	ai = bM
	goto s
af:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 16
	c1 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = c2
	aU = c3
	aV = c4
	bI = c5
	goto ag
ao:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aW
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	bM = 0
	goto f
ah:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bJ = dc
	goto ai
aj:
	de = *(*int32)(unsafe.Add(a, _consts[6]))
	aW = de
	goto ak
al:
	m.StepsLeft = b - 1
	dg = Fn7527(m, aW, aq, aU, aV)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto ao
	}
	bL = dg
	goto am
an:
	bM = bL
	goto f
t:
	du = *(*int32)(unsafe.Add(a, uint32(g+8)))
	as = base.B2i32(du == 0)
	goto u
v:
	bN = dv
	goto w
x:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(n == 1) != 0 {
		goto ap
	}
	bU = ai
aq:
	p = bU
	goto y
ap:
	aX = 0
	dx = m.G1
	if dx == 2 {
		goto ar
	}
	aZ = ai
	bO = aX
	a0 = aX
as:
	dF = m.G1
	if dF == 2 {
		goto at
	}
	at = aX
au:
	dM = m.G1
	if dM == 0 {
		goto av
	}
	au = aZ
	a1 = bO
aw:
	dO = m.G1
	bP = 0
	if base.B2i32(dO == bP)|base.B2i32(at == bP) != 0 {
		goto ax
	}
	ak = au
ay:
	dR = m.G1
	if dR != 0 {
		goto az
	}
	av = base.B2i32(ak&1 == 0)
aA:
	dS = m.G1
	if dS == 0 {
		goto aB
	}
	a3 = ak
aC:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(at == 1) != 0 {
		goto aD
	}
aE:
	dV = m.G1
	if dV == 0 {
		goto aF
	}
	o = a3
aG:
	dW = m.G1
	if dW == 0 {
		goto aH
	}
aI:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(at == 2) != 0 {
		goto aJ
	}
aK:
	d0 = m.G1
	if d0 == 0 {
		goto aL
	}
	a4 = o
g:
	d1 = m.G1
	if d1 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bT = 1
	eb = m.G1
	if eb == bT {
		G = as
		H = A
		I = B
		J = g
		K = ai
		L = Y
		N = Z
		O = aa
		P = ab
		Q = ac
		R = ad
		S = ae
		T = af
		U = ag
		V = ah
		W = bT
		goto a
	}
	bU = bS
	goto aq
ar:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aY)))
	dD = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = dC
	bO = dE
	a0 = dD
	goto as
d:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = a7
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a5
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a6
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	bS = 0
	goto h
at:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	at = dL
	goto au
av:
	dN = m.G0
	aj = dN - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 0
	au = aj + 8 | 1
	a1 = aj
	goto aw
ax:
	bQ = 1
	m.StepsLeft = b - 1
	dP = Fn7513(m, 18691688, au, bQ)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == bQ {
		a5 = au
		a6 = a0
		a7 = 0
		goto d
	}
	ak = dP
	goto ay
az:
	av = a0
	goto aA
aB:
	if av != 0 {
		o = ak
		goto aG
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ak&-2)))
	if a2&255 == 14 {
		a4 = a2
		goto g
	}
	a3 = a2
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dU = m.G1
	if dU == bR {
		a5 = a3
		a6 = av
		a7 = bR
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if o == 0 {
		goto i
	}
	if o&2 != 0 {
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, uint32(o)))
	if dX&31 == 20 {
		a4 = o
		goto g
	}
i:
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		a5 = o
		a6 = av
		a7 = 2
		goto d
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.G0 = a1 + 16
	bS = a4
	goto h
z:
	aw = as
	goto A
B:
	if aw != 0 {
		bq = aw
		br = A
		bs = B
		bt = g
		bu = Y
		bv = Z
		bw = aa
		bx = ab
		by = ac
		bz = ad
		bA = ae
		bB = af
		bC = ag
		bD = ah
		goto e
	}
	bV = 1
	bW = 0
	h = f + 36
	bX = bV
	q = z - bV
	r = f + 16
	s = f + 28
	t = f + 12
	u = f + 44
	v = f + 48
	goto C
E:
	b3 = a9 << 2
	b4 = b3
	b5 = aR + b3
	goto F
H:
	az = b6
	goto I
J:
	if az != 0 {
		F = az
		j = ax
		k = ay
		l = y
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	eh = base.B2i32(b7 == 0)
	if b7 == 0 {
		cg = C
		bk = eh
		bl = ax
		bm = x
		bn = ay
		bo = y
		goto T
	}
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	ei = base.B2i32(i <= D)
	if i <= D {
		F = D
		j = i
		k = ei
		l = y
		goto b
	}
	if D < 0 {
		goto aN
	}
	E = D
aO:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ek&32 == 0 {
		goto aP
	}
	em = *(*int32)(unsafe.Add(a, uint32(u)))
	ba = *(*int32)(unsafe.Add(a, uint32(em+E<<2)))
	if ba == -1 {
		F = E
		j = i
		k = ba
		l = y
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(v)))
	bb = ba
	bc = en
aQ:
	eo = *(*int32)(unsafe.Add(a, uint32(t)))
	ep = *(*int32)(unsafe.Add(a, uint32(bc+E<<2)))
	aC = ep - bb
	aD = bc
	al = bb
	am = eo
	goto K
aN:
	aA = D + i
	ej = base.B2i32(aA <= 0)
	if aA <= 0 {
		F = aA
		j = i
		k = ej
		l = y
		goto b
	}
	E = aA
	goto aO
aP:
	aB = *(*int32)(unsafe.Add(a, uint32(h+E<<2)))
	el = base.B2i32(aB == -1)
	if aB == -1 {
		F = E
		j = i
		k = aB
		l = el
		goto b
	}
	bb = aB
	bc = h + i<<2
	goto aQ
L:
	er = m.G1
	if er == 2 {
		goto aR
	}
	aE = am
	be = al
	aF = aC
aS:
	ez = m.G1
	if ez == 2 {
		goto aT
	}
	bf = 0
aU:
	eG = m.G1
	b8 = 0
	if base.B2i32(eG == b8)|base.B2i32(bf == b8) != 0 {
		goto aV
	}
	aG = aF
aW:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(bf == 1) != 0 {
		goto aX
	}
aY:
	eL = m.G1
	if eL == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eV = m.G1
	if eV == 1 {
		G = C
		H = aC
		I = aD
		J = x
		K = p
		L = al
		N = h
		O = w
		P = am
		Q = q
		R = r
		S = s
		T = t
		U = u
		V = v
		W = 2
		goto a
	}
	aH = cc
	goto M
aR:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 12
	ev = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bd)))
	ex = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	aE = ew
	be = ex
	aF = ey
	goto aS
k:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = cb
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aE
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = ca
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 12
	cc = 0
	goto j
aT:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bf = eF
	goto aU
aV:
	m.StepsLeft = b - 1
	eH = Fn7622(m, aE, be, aF)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		ca = aF
		cb = 0
		goto k
	}
	aG = eH
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn7608(m, aG, aE)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	eK = m.G1
	if eK == b9 {
		ca = aG
		cb = b9
		goto k
	}
	goto aY
aZ:
	cc = aG
	goto j
N:
	cd = eW
	goto O
Q:
	ce = x + 4
	aI = C + 1
	cf = base.B2i32(z != aI)
	if z != aI {
		C = aI
		b6 = cf
		ax = j
		x = ce
		ay = k
		y = l
		goto G
	}
	bh = aI
	bi = cf
	bj = ce
	goto R
S:
	if w == 0 {
		goto c
	}
	bq = bh
	br = bi
	bs = j
	bt = bj
	bu = k
	bv = h
	bw = w
	bx = l
	by = q
	bz = r
	bA = s
	bB = t
	bC = u
	bD = v
	goto e
U:
	e0 = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = e0
	goto V
W:
	m.StepsLeft = b - 1
	Fn3993(m, aJ, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		G = aJ
		H = bk
		I = bl
		J = bm
		K = p
		L = bn
		N = h
		O = w
		P = bo
		Q = q
		R = r
		S = s
		T = t
		U = u
		V = v
		W = 3
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	e5 = Fn4775(m, ao, p, aK)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		G = an
		H = aK
		I = aL
		J = bp
		K = p
		L = aM
		N = h
		O = w
		P = aN
		Q = q
		R = r
		S = s
		T = t
		U = u
		V = v
		W = 4
		goto a
	}
	goto aa
ab:
	aO = base.B2i32(an == q)
	aP = 0
	ch = an + 1
	ci = base.B2i32(aO == aP)
	if aO == aP {
		a9 = ch
		bY = ci
		bZ = aL
		b0 = aO
		b1 = aM
		w = aP
		b2 = aN
		goto D
	}
	cj = ch
	ck = ci
	cl = aO
	cm = aP
	goto ac
ad:
	m.StepsLeft = b - 1
	fa = Fn4775(m, ao, p, 2)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		G = bq
		H = br
		I = bs
		J = bt
		K = p
		L = bu
		N = bv
		O = bw
		P = bx
		Q = by
		R = bz
		S = bA
		T = bB
		U = bC
		V = bD
		W = 5
		goto a
	}
	goto c
ae:
	m.StepsLeft = b
	return 0
}
func Fn7200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bX, bY, bZ, b0, b1, f, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, q, g, t, h, i, k, J, e, aU, aV, aW, cd, ce, cf int32
	var cg, ch, ci, cj, u, ck, cl, aX, aY, aZ, cm, cn, o, ab, co, cp int32
	var ac, ad, a0, cq, a1, a2, a3, ae, af, cr, ag, a4, K, d, c, w int32
	var x, cs, L, ct, a5, a6, cu, cv, cw, cx, cy, ah, cz, cA, cB, ai int32
	var y, a7, cC, cD, cE, cF, cG, cH, cI, a8, cJ, cK, aj, ak, cL, a9 int32
	var cM, cN, ba, cO, cP, cQ, cR, cS, cT, cU, al, cV, cW, cX, bb, cY int32
	var bc, cZ, N, c0, bd, be, bf, bg, c1, O, P, am, an, c2, bh, c3 int32
	var c4, c5, c6, c7, ao, c8, c9, da, ap, z, bi, db, dc, dd, de, df int32
	var dg, dh, bj, di, dj, aq, ar, dk, bk, dl, dm, bl, dn, do, dp, dq int32
	var dr, ds, dt, as, du, dv, dw, bm, bn, dx, bo, bp, Q, R, dy, S int32
	var dz, bq, dA, dB, dC, dD, dE, at, dF, dG, dH, au, A, br, dI, dJ int32
	var dK, dL, dM, dN, dO, bs, dP, dQ, av, aw, dR, bt, dS, dT, bu, dU int32
	var dV, dW, dX, dY, dZ, d0, ax, d1, d2, d3, bv, d4, ay, d5, v, l int32
	var n, r, d6, bw, T, bx, by, bz, U, az, d7, bA, d8, d9, ea, eb int32
	var ec, aA, ed, ee, ef, aB, V, bB, eg, eh, ei, ej, ek, el, em, bC int32
	var en, eo, aC, aD, ep, bD, eq, er, es, et, eu, ev, ew, ex, ey, aE int32
	var ez, eA, eB, eC, eD, bE, bF, bG, bH, aF, eE, bI, eF, bJ, aG, aH int32
	var bK, eG, s, eH, eI, p, aI, eJ, eK, aJ, aK, bL, eL, bM, bN, bO int32
	var aL, aM, eM, aN, bP, W, bQ, aO, X, eN, bR, eO, eP, eQ, eR, eS int32
	var aP, eT, eU, eV, aQ, Y, bS, eW, eX, eY, eZ, e0, e1, e2, bT, e3 int32
	var e4, aR, aS, e5, bU, e6, e7, e8, e9, fa, fb, fc, fd, fe, aT, ff int32
	var fg, fh, fi, fj, bV, fk, fl, B, C, D, E, F, G, H, fm, fn int32
	var fo, fp, fq, fr, j, fs, ft, fu int32
	var Z, bW, aa int64
	_, _, _, _ = cm, eq, eH, e6
	I = 0
	bX = m.G1
	if bX == 2 {
		goto k
	}
	q = l0
	g = l1
	t = l2
	h = l3
	i = l4
	k = l5
	J = l6
	e = l7
	aU = I
	aV = I
	aW = I
l:
	cd = m.G1
	if cd == 2 {
		goto m
	}
	u = I
n:
	ck = m.G1
	if ck == 0 {
		goto o
	}
	d = J
	c = aU
	w = aV
	x = aW
p:
	cs = m.G1
	if cs == 0 {
		goto q
	}
	L = q
r:
	ct = m.G1
	a5 = 0
	if base.B2i32(ct == a5)|base.B2i32(u == a5) != 0 {
		goto s
	}
	bc = L
t:
	cZ = m.G1
	if cZ != 0 {
		goto u
	}
	N = base.B2i32(h == 0)
v:
	c0 = m.G1
	if c0 == 0 {
		goto w
	}
	P = N
	am = g
	an = k
x:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(u == 1) != 0 {
		goto y
	}
	bo = P
z:
	bp = bo
	Q = am
	R = an
A:
	dy = m.G1
	if dy == 0 {
		goto B
	}
	S = bp
C:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(u == 2) != 0 {
		goto D
	}
	ay = S
E:
	d5 = m.G1
	if d5 == 0 {
		bE = ay
		bF = Q
		bG = h
		bH = R
		aF = d
		goto F
	}
	v = ay
	l = Q
	n = R
	r = d
b:
	d6 = m.G1
	if d6 == 0 {
		goto G
	}
	U = v
	az = h
H:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(u == 3) != 0 {
		goto I
	}
J:
	eD = m.G1
	if eD|n == 0 {
		goto c
	}
	bE = U
	bF = l
	bG = az
	bH = n
	aF = r
F:
	eE = m.G1
	if eE == 0 {
		goto K
	}
	bJ = bH
	aG = e
L:
	aH = bJ
	bK = aF
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if eG == 0 {
		goto N
	}
	aO = aH
	X = bK
O:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(u == 4) != 0 {
		goto P
	}
Q:
	fj = m.G1
	if fj == 0 {
		goto R
	}
c:
	fl = m.G1
	if fl == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
k:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 44
	b1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+40))
	q = b2
	g = b3
	t = b4
	h = b5
	i = b6
	k = b7
	J = b8
	e = b9
	aU = ca
	aV = cc
	aW = cb
	goto l
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = H
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = w
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 44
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
	u = cj
	goto n
o:
	cl = m.G0
	aX = cl - 112
	m.G0 = aX
	if J != 0 {
		goto U
	}
	aY = 18080389
V:
	if J != 0 {
		goto W
	}
	aZ = 18080389
X:
	cm = 17013873
	cn = m.G0
	o = cn - 32
	m.G0 = o
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if ab != 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	cp = Fn9834(m, i, base.I32_extend8_s(ab))
	a = m.M
	b = m.StepsLeft
	K = cp
d:
	m.G0 = o + 32
	d = K - i
	c = aX
	w = aZ
	x = aY
	goto p
U:
	aY = 18080384
	goto V
W:
	aZ = 18080379
	goto X
aa:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(o))) = Z
	ac = 17013874
	ad = ab
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = o + int32(uint32(ad)>>3)&28
	cq = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = int32(int64(cq) | int64(a1<<(uint(ad)%32)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a2 != 0 {
		ac = ac + a1
		ad = a2
		goto ab
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a3 == 0 {
		K = i
		goto d
	}
	ae = i
	af = a3
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(o+int32(uint32(af)>>3)&28)))
	if int32(uint32(cr)>>(uint(af)%32))&1 != 0 {
		K = ae
		goto d
	}
	ag = ae + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a4 != 0 {
		ae = ag
		af = a4
		goto ac
	}
	K = ag
	goto d
Y:
	co = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if co != 0 {
		goto aa
	}
	goto Z
q:
	if k != 0 {
		goto ad
	}
	if d != 0 {
		bW = int64(*(*uint8)(unsafe.Add(a, uint32(i+d-1))))
		v = q
		l = g
		n = k
		r = d - base.B2i32(uint64(bW) < 64)&base.B2i32(int64(1)<<(uint(bW)%64)&864761497199312897 != 0)
		goto b
	}
ad:
	if k == 0 {
		v = q
		l = g
		n = k
		r = d
		goto b
	}
	if uint32(g+1) <= uint32(e) {
		v = q
		l = g
		n = k
		r = d
		goto b
	}
	if g+h+2 < l8 {
		v = q
		l = g
		n = k
		r = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = w
	L = c + 96
	goto r
s:
	a6 = 0
	cu = m.G1
	if cu == 2 {
		goto ae
	}
	ai = 16999883
	y = L
	a7 = a6
af:
	cC = m.G1
	if cC == 2 {
		goto ag
	}
	a8 = a6
ah:
	cJ = m.G1
	if cJ == 0 {
		goto ai
	}
	ak = a7
aj:
	cL = m.G1
	a9 = 0
	if base.B2i32(cL == a9)|base.B2i32(a8 == a9) != 0 {
		goto ak
	}
	ba = y
al:
	cO = m.G1
	if cO == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cY = m.G1
	if cY == 1 {
		B = L
		C = g
		D = h
		E = k
		F = d
		G = e
		H = 0
		goto a
	}
	bc = bb
	goto t
ae:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 12
	cy = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = cz
	y = cA
	a7 = cB
	goto af
an:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
	bb = 0
	goto f
ag:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	a8 = cI
	goto ah
ai:
	cK = m.G0
	aj = cK - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = y
	ak = aj
	goto aj
ak:
	m.StepsLeft = b - 1
	cM = Fn9677(m, 18694288, ai, y)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto an
	}
	ba = cM
	goto al
am:
	m.G0 = ak + 16
	bb = ba
	goto f
u:
	N = bc
	goto v
w:
	if N != 0 {
		bp = N
		Q = g
		R = k
		goto A
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	be = base.B2i32(bd == 44)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+t))))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = w
	if bd == 44 {
		goto ao
	}
	bg = 1
ap:
	c1 = base.B2i32(bf == 32)
	if bf == 32 {
		goto aq
	}
	O = be
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = O + t
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = h - O
	P = c + 80
	am = c1
	an = O
	goto x
ao:
	bg = 2
	goto ap
aq:
	O = bg
	goto ar
y:
	bh = 0
	c3 = m.G1
	if c3 == 2 {
		goto as
	}
	ap = 16999883
	z = P
	bi = bh
at:
	db = m.G1
	if db == 2 {
		goto au
	}
	bj = bh
av:
	di = m.G1
	if di == 0 {
		goto aw
	}
	ar = bi
ax:
	dk = m.G1
	bk = 0
	if base.B2i32(dk == bk)|base.B2i32(bj == bk) != 0 {
		goto ay
	}
	bl = z
az:
	dn = m.G1
	if dn == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = 1
	dx = m.G1
	if dx == bn {
		B = P
		C = am
		D = h
		E = an
		F = d
		G = e
		H = bn
		goto a
	}
	bo = bm
	goto z
as:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = c8
	z = c9
	bi = da
	goto at
aB:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	bm = 0
	goto g
au:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bj = dh
	goto av
aw:
	dj = m.G0
	aq = dj - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = z
	ar = aq
	goto ax
ay:
	m.StepsLeft = b - 1
	dl = Fn9677(m, 18694288, ap, z)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aB
	}
	bl = dl
	goto az
aA:
	m.G0 = ar + 16
	bm = bl
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 16994229
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e + 2
	S = c - -64
	goto C
D:
	bq = 0
	dA = m.G1
	if dA == 2 {
		goto aC
	}
	au = 16999825
	A = S
	br = bq
aD:
	dI = m.G1
	if dI == 2 {
		goto aE
	}
	bs = bq
aF:
	dP = m.G1
	if dP == 0 {
		goto aG
	}
	aw = br
aH:
	dR = m.G1
	bt = 0
	if base.B2i32(dR == bt)|base.B2i32(bs == bt) != 0 {
		goto aI
	}
	bu = A
aJ:
	dU = m.G1
	if dU == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d4 = m.G1
	if d4 == 1 {
		B = S
		C = Q
		D = h
		E = R
		F = d
		G = e
		H = 2
		goto a
	}
	ay = bv
	goto E
aC:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(at)))
	dG = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = dF
	A = dG
	br = dH
	goto aD
aL:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = au
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 12
	bv = 0
	goto h
aE:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bs = dO
	goto aF
aG:
	dQ = m.G0
	av = dQ - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = A
	aw = av
	goto aH
aI:
	m.StepsLeft = b - 1
	dS = Fn9677(m, 18694288, au, A)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aL
	}
	bu = dS
	goto aJ
aK:
	m.G0 = aw + 16
	bv = bu
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = i
	*(*int32)(unsafe.Add(a, uint32(c+52))) = r
	*(*int32)(unsafe.Add(a, uint32(c+40))) = x
	*(*int32)(unsafe.Add(a, uint32(c+36))) = t
	if n != 0 {
		goto aM
	}
	bw = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	T = base.B2i32(n == 0) | base.B2i32(uint32(l+h) < uint32(e))
	if T != 0 {
		goto aO
	}
	bx = 16994228
aP:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = bx
	if T != 0 {
		goto aQ
	}
	by = e + 3
aR:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = by
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if T != 0 {
		goto aS
	}
	bz = 0
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bz
	U = c + 16
	az = T
	goto H
aM:
	bw = h
	goto aN
aO:
	bx = 18080389
	goto aP
aQ:
	by = 0
	goto aR
aS:
	bz = e - l
	goto aT
I:
	bA = 0
	d8 = m.G1
	if d8 == 2 {
		goto aU
	}
	aB = 16999809
	V = U
	bB = bA
aV:
	eg = m.G1
	if eg == 2 {
		goto aW
	}
	bC = bA
aX:
	en = m.G1
	if en == 0 {
		goto aY
	}
	aD = bB
aZ:
	ep = m.G1
	bD = 0
	if base.B2i32(ep == bD)|base.B2i32(bC == bD) != 0 {
		goto a0
	}
a1:
	es = m.G1
	if es == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eC = m.G1
	if eC == 1 {
		B = U
		C = l
		D = az
		E = n
		F = r
		G = e
		H = 3
		goto a
	}
	goto J
aU:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(aA)))
	ee = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = ed
	V = ee
	bB = ef
	goto aV
a3:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	goto i
aW:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bC = em
	goto aX
aY:
	eo = m.G0
	aC = eo - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = V
	aD = aC
	goto aZ
a0:
	m.StepsLeft = b - 1
	eq = Fn9677(m, 18694288, aB, V)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto a3
	}
	goto a1
a2:
	m.G0 = aD + 16
	goto i
K:
	bI = i + aF
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if eF == 0 {
		goto c
	}
	bJ = bI
	aG = e + 2
	goto L
N:
	s = aH + 1
	eH = 17013873
	eI = m.G0
	p = eI - 32
	m.G0 = p
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if aI != 0 {
		goto a4
	}
a5:
	m.StepsLeft = b - 1
	eK = Fn9834(m, s, base.I32_extend8_s(aI))
	a = m.M
	b = m.StepsLeft
	W = eK
e:
	m.G0 = p + 32
	bQ = W - s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16994229
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	aO = s
	X = bQ
	goto O
a6:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(p))) = aa
	aJ = 17013874
	aK = aI
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = p + int32(uint32(aK)>>3)&28
	eL = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = int32(int64(eL) | int64(bM<<(uint(aK)%32)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bN != 0 {
		aJ = aJ + bM
		aK = bN
		goto a7
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bO == 0 {
		W = s
		goto e
	}
	aL = s
	aM = bO
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(p+int32(uint32(aM)>>3)&28)))
	if int32(uint32(eM)>>(uint(aM)%32))&1 != 0 {
		W = aL
		goto e
	}
	aN = aL + 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bP != 0 {
		aL = aN
		aM = bP
		goto a8
	}
	W = aN
	goto e
a4:
	eJ = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if eJ != 0 {
		goto a6
	}
	goto a5
P:
	bR = 0
	eO = m.G1
	if eO == 2 {
		goto a9
	}
	aQ = 16999825
	Y = c
	bS = bR
ba:
	eW = m.G1
	if eW == 2 {
		goto bb
	}
	bT = bR
bc:
	e3 = m.G1
	if e3 == 0 {
		goto bd
	}
	aS = bS
be:
	e5 = m.G1
	bU = 0
	if base.B2i32(e5 == bU)|base.B2i32(bT == bU) != 0 {
		goto bf
	}
bg:
	e8 = m.G1
	if e8 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fi = m.G1
	if fi == 1 {
		B = bE
		C = bF
		D = bG
		E = aO
		F = X
		G = aG
		H = 4
		goto a
	}
	goto Q
a9:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aP)))
	eU = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = eT
	Y = eU
	bS = eV
	goto ba
bi:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aS
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 12
	goto j
bb:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bT = e2
	goto bc
bd:
	e4 = m.G0
	aR = e4 - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = Y
	aS = aR
	goto be
bf:
	m.StepsLeft = b - 1
	e6 = Fn9677(m, 18694288, aQ, Y)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto bi
	}
	goto bg
bh:
	m.G0 = aS + 16
	goto j
R:
	bV = aO + X
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if fk != 0 {
		aH = bV
		bK = X
		goto M
	}
	goto c
S:
	m.G0 = c + 112
	goto T
}
func Fn7644(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bd, be, bf, bg, bh, l, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var n, h, aI, af, ag, ah, H, aJ, ai, br, bs, bt, bu, bv, bw, bx int32
	var t, by, aK, aL, aj, o, bz, aM, ak, bA, bB, bC, bD, bE, L, bF int32
	var bG, bH, bI, I, N, al, O, bJ, bK, bL, bM, bN, bO, bP, P, bQ int32
	var aN, bR, bS, Q, bT, bU, aO, bV, am, bW, bX, bY, aP, bZ, an, ao int32
	var ap, b0, b1, b2, b3, b4, b5, R, b6, b7, b8, aQ, b9, e, ca, aR int32
	var aS, aT, cb, cc, aq, cd, ce, cf, ar, cg, f, g, c, d, ch, ci int32
	var aU, cj, as, ck, cl, J, aV, cm, cn, co, S, cp, cq, at, au, T int32
	var U, av, aw, aW, aX, V, W, ax, cr, cs, aY, aZ, ay, i, j, X int32
	var ct, Y, cu, cv, cw, u, cx, Z, cy, cz, cA, p, cB, aa, cC, cD int32
	var az, aA, a0, cE, cF, a1, a2, ab, cG, cH, cI, ac, cJ, cK, cL, cM int32
	var k, cN, F, cO, aB, aC, aD, a3, cP, cQ, a4, aE, a5, aF, a6, cR int32
	var a7, aG, ad, aH, cS, K, ae, cT, a8, a9, q, v, cU, ba, bb, bc int32
	var G, cV, w, x, y, z, A, B, C, D, E, cW, cX, cY, cZ, c0 int32
	var c1, r, c2, c3, c4 int32
	_ = cO
	s = 0
	bd = m.G1
	if bd == 2 {
		goto j
	}
	n = l0
	h = l1
	aI = s
	af = s
	ag = s
	ah = s
	H = s
	aJ = s
	ai = s
k:
	br = m.G1
	if br == 2 {
		goto l
	}
	t = s
m:
	by = m.G1
	if by == 0 {
		goto n
	}
	aj = aI
	o = aJ
o:
	bz = m.G1
	aM = 0
	if base.B2i32(bz == aM)|base.B2i32(t == aM) != 0 {
		goto p
	}
	e = ag
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	f = aj
	g = af
	c = ah
	d = ai
s:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(t == 1) != 0 {
		goto t
	}
	as = n
u:
	ck = m.G1
	cl = m.G1
	if cl != 0 {
		goto v
	}
	J = base.B2i32(as == 0)
w:
	if J != 0 {
		goto x
	}
	aV = 1
y:
	if aV == 0 {
		ax = J
		goto e
	}
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(t == 2) != 0 {
		goto z
	}
	S = J
A:
	cp = m.G1
	if cp == 0 {
		goto B
	}
	ax = S
e:
	cr = m.G1
	if cr == 0 {
		goto C
	}
	aY = ax
D:
	aZ = aY
	ay = h
	i = f
	j = g
	X = H
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = m.G1
	if ct != 0 {
		goto F
	}
	Y = o + 12
G:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(t == 3) != 0 {
		goto H
	}
	u = Y
I:
	cx = m.G1
	if cx != 0 {
		goto J
	}
	Z = o + 8
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(t == 4) != 0 {
		goto L
	}
	p = Z
M:
	cB = m.G1
	if cB != 0 {
		goto N
	}
	aa = base.B2i32(u < 0)
O:
	cC = m.G1
	if cC == 0 {
		goto P
	}
	ab = aa
Q:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(t == 5) != 0 {
		goto R
	}
	ac = u
S:
	cJ = m.G1
	if cJ == 0 {
		goto T
	}
U:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(t == 6) != 0 {
		goto V
	}
	k = ac
W:
	cN = m.G1
	if cN == 0 {
		goto X
	}
	aG = k
	ad = p
	aH = ab
f:
	cS = m.G1
	if cS == 0 {
		goto Y
	}
	a8 = i
	a9 = j
Z:
	q = a8
	v = a9
a:
	cU = m.G1
	if cU != 0 {
		goto aa
	}
	if q == c {
		goto ab
	}
	ba = -1
ac:
	if v != d {
		goto ad
	}
	bb = ba
ae:
	bc = bb
af:
	G = bc
c:
	cV = m.G1
	if cV == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 36
	bh = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = bi
	h = bq
	aI = bj
	af = bk
	ag = bl
	ah = bm
	H = bn
	aJ = bo
	ai = bp
	goto k
b:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = E
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = D
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 36
	m.StepsLeft = b
	return 0
l:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	t = bx
	goto m
n:
	aK = m.G0
	aL = aK - 16
	m.G0 = aL
	aj = aK
	o = aL
	goto o
p:
	ak = 0
	bA = m.G1
	if bA == 2 {
		goto ah
	}
	I = n
	N = h
	al = ak
	O = ak
ai:
	bJ = m.G1
	if bJ == 2 {
		goto aj
	}
	P = ak
ak:
	bQ = m.G1
	aN = 0
	if base.B2i32(bQ == aN)|base.B2i32(P == aN) != 0 {
		goto al
	}
	Q = al
am:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(P == 1) != 0 {
		goto an
	}
	am = O
ao:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(P == 2) != 0 {
		goto ap
	}
	aP = I
aq:
	bZ = m.G1
	if bZ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b9 = m.G1
	if b9 == 1 {
		w = n
		x = h
		y = aj
		z = af
		A = ag
		B = ah
		C = H
		D = ai
		E = 0
		goto b
	}
	e = aQ
	goto q
ah:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	I = bF
	N = bI
	al = bG
	O = bH
	goto ai
d:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ap
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(R))) = I
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ao
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	aQ = 0
	goto g
aj:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	P = bP
	goto ak
al:
	m.StepsLeft = b - 1
	bR = Fn3568(m, I)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		an = al
		ao = O
		ap = 0
		goto d
	}
	Q = bR
	goto am
an:
	m.StepsLeft = b - 1
	bU = Fn3568(m, N)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bV = m.G1
	if bV == aO {
		an = Q
		ao = O
		ap = aO
		goto d
	}
	am = bU
	goto ao
ap:
	m.StepsLeft = b - 1
	bX = Fn3601(m, I, N, Q, am)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		an = Q
		ao = am
		ap = 2
		goto d
	}
	aP = bX
	goto aq
ar:
	aQ = aP
	goto g
r:
	if e == 0 {
		G = 2
		goto c
	}
	aR = 16
	aS = n + aR
	aT = h + aR
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if cb&32 != 0 {
		goto as
	}
	aq = aS
at:
	cd = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ce&32 != 0 {
		goto au
	}
	ar = aT
av:
	cg = *(*int32)(unsafe.Add(a, uint32(h+12)))
	f = ar
	g = aq
	c = cg + ar
	d = cd + aq
	goto s
as:
	cc = *(*int32)(unsafe.Add(a, uint32(aS)))
	aq = cc
	goto at
au:
	cf = *(*int32)(unsafe.Add(a, uint32(aT)))
	ar = cf
	goto av
t:
	m.StepsLeft = b - 1
	ci = Fn7602(m, n)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cj = m.G1
	if cj == aU {
		w = n
		x = h
		y = f
		z = g
		A = e
		B = c
		C = H
		D = d
		E = aU
		goto b
	}
	as = ci
	goto u
v:
	J = as
	goto w
x:
	aV = ck
	goto y
z:
	m.StepsLeft = b - 1
	cn = Fn7602(m, h)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		w = J
		x = h
		y = f
		z = g
		A = e
		B = c
		C = H
		D = d
		E = 2
		goto b
	}
	S = cn
	goto A
B:
	cq = base.B2i32(S == 0)
	if S == 0 {
		ax = cq
		goto e
	}
	if uint32(d) <= uint32(g) {
		q = f
		v = g
		goto a
	}
	if uint32(c) <= uint32(f) {
		q = f
		v = g
		goto a
	}
	at = f
	au = g
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if T == U {
		goto h
	}
	if uint32((T-91)&255) < 230 {
		goto ax
	}
	av = T | 32
ay:
	if uint32((U-91)&255) < 230 {
		goto az
	}
	aw = U | 32
aA:
	if av == aw {
		goto h
	}
	if uint32(av) < uint32(aw) {
		goto aB
	}
	aW = 3
aC:
	G = aW
	goto c
aD:
	q = V
	v = W
	goto a
h:
	aX = 1
	V = at + aX
	W = au + aX
	if uint32(d) <= uint32(W) {
		q = V
		v = W
		goto a
	}
	if uint32(V) < uint32(c) {
		at = V
		au = W
		goto aw
	}
	goto aD
ax:
	av = T
	goto ay
az:
	aw = U
	goto aA
aB:
	aW = -1
	goto aC
C:
	if uint32(d) <= uint32(g) {
		q = f
		v = g
		goto a
	}
	cs = base.B2i32(uint32(c) <= uint32(f))
	if uint32(c) <= uint32(f) {
		q = f
		v = g
		goto a
	}
	aY = cs
	goto D
F:
	Y = aZ
	goto G
H:
	m.StepsLeft = b - 1
	cv = Fn3610(m, j, d, Y, e)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		w = Y
		x = ay
		y = i
		z = j
		A = e
		B = c
		C = X
		D = d
		E = 3
		goto b
	}
	u = cv
	goto I
J:
	Z = ay
	goto K
L:
	m.StepsLeft = b - 1
	cz = Fn3610(m, i, c, Z, e)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		w = u
		x = Z
		y = i
		z = j
		A = e
		B = c
		C = X
		D = d
		E = 4
		goto b
	}
	p = cz
	goto M
N:
	aa = X
	goto O
P:
	if aa != 0 {
		a2 = aa
		goto i
	}
	cD = base.B2i32(p < 0)
	if p < 0 {
		a2 = cD
		goto i
	}
	if uint32(u-91) < 4294967270 {
		goto aE
	}
	az = u | 32
aF:
	if uint32(p-91) < 4294967270 {
		goto aG
	}
	aA = p | 32
aH:
	a0 = base.B2i32(az != aA)
	if a0 == 0 {
		goto aI
	}
	if uint32(az) < uint32(aA) {
		goto aJ
	}
	a1 = 3
aK:
	G = a1
	goto c
i:
	ab = a2
	goto Q
aE:
	az = u
	goto aF
aG:
	aA = p
	goto aH
aI:
	cE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aG = cE
	ad = cF
	aH = a0
	goto f
aJ:
	a1 = -1
	goto aK
R:
	m.StepsLeft = b - 1
	cH = Fn3608(m, j, d, e)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		w = u
		x = p
		y = i
		z = j
		A = e
		B = c
		C = ab
		D = d
		E = 5
		goto b
	}
	ac = cH
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	goto U
V:
	m.StepsLeft = b - 1
	cL = Fn3608(m, i, c, e)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		w = ac
		x = p
		y = i
		z = j
		A = e
		B = c
		C = ab
		D = d
		E = 6
		goto b
	}
	k = cL
	goto W
X:
	F = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cO = base.B2i32(F < k)
	if F < k {
		goto aL
	}
	aB = k
aM:
	if aB != 0 {
		goto aN
	}
aO:
	aF = 0
aP:
	if aF != 0 {
		goto aQ
	}
	cR = base.B2i32(k == F)
	if k == F {
		aG = k
		ad = k
		aH = cR
		goto f
	}
	if F < k {
		goto aR
	}
	a7 = 3
aS:
	G = a7
	goto c
aL:
	aB = F
	goto aM
aN:
	aC = j
	aD = i
	a3 = aB
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	a4 = cP - cQ
	if a4 != 0 {
		aF = a4
		goto aP
	}
	aE = 1
	a5 = a3 - aE
	if a5 != 0 {
		aC = aC + aE
		aD = aD + aE
		a3 = a5
		goto aT
	}
	goto aO
aQ:
	if 0 <= aF {
		goto aU
	}
	a6 = -1
aV:
	G = a6
	goto c
aU:
	a6 = 3
	goto aV
aR:
	a7 = -1
	goto aS
Y:
	K = aG + i
	ae = ad + j
	if uint32(d) <= uint32(ae) {
		q = K
		v = ae
		goto a
	}
	cT = base.B2i32(uint32(K) < uint32(c))
	if uint32(K) < uint32(c) {
		aZ = cT
		ay = ad
		i = K
		j = ae
		X = aH
		goto E
	}
	a8 = K
	a9 = ae
	goto Z
aa:
	bc = q
	goto af
ab:
	ba = 1
	goto ac
ad:
	bb = 3
	goto ae
ag:
	m.G0 = o + 16
	m.StepsLeft = b
	return G
}
func Fn7834(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bf, bg, bh, bi, bj, h, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, v, z, R, av, aw, ab, ac, H, ax, I, J, S, bw int32
	var bx, by, bz, bA, bB, bC, f, bD, bE, ay, az, T, ad, F, bF, aA int32
	var K, U, bG, aB, ae, bH, aC, aD, V, bI, aE, aF, bJ, bK, af, bL int32
	var bM, aG, ag, c, bN, aH, bO, aI, aJ, bP, ah, e, d, bQ, aK, bR int32
	var bS, bT, bU, bV, aL, bW, bX, W, aM, bY, ai, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, aN, b7, b8, aj, b9, aO, ca, cb, ak, cc, cd, ce, cf int32
	var cg, ch, aP, ci, cj, ck, aQ, aR, cl, g, cm, aS, aT, al, X, cn int32
	var aU, A, aV, w, am, L, co, N, cp, cq, cr, cs, ct, cu, an, cv int32
	var cw, cx, Y, ao, ap, cy, cz, cA, cB, cC, cD, cE, cF, aW, cG, cH int32
	var aX, cI, cJ, cK, cL, cM, cN, cO, aq, cP, cQ, cR, aY, cS, x, cT int32
	var cU, cV, C, cW, cX, cY, cZ, G, aZ, c0, c1, c2, ar, c3, Z, c4 int32
	var c5, c6, a0, a1, c7, aa, a2, a3, a4, c8, a5, a6, a7, a8, a9, c9 int32
	var ba, D, bb, y, as, O, da, P, db, dc, dd, B, de, df, dg, E int32
	var dh, di, dj, dk, Q, bc, dl, dm, dn, bd, do, at, dp, dq, dr, ds int32
	var au, dt, du, be, i, j, k, l, n, o, p, q, r, s, dv, dw int32
	var dx, dy, dz, dA, t, dB, dC, dD int32
	_ = dq
	u = 0
	bf = m.G1
	if bf == 2 {
		goto i
	}
	v = l0
	z = l1
	R = u
	av = u
	aw = u
	ab = u
	ac = u
	H = u
	ax = u
	I = u
	J = u
	S = u
j:
	bw = m.G1
	if bw == 2 {
		goto k
	}
	f = u
l:
	bD = m.G1
	if bD == 0 {
		goto m
	}
	T = av
	ad = aw
	F = ax
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	V = ad
p:
	bI = m.G1
	aE = 0
	if base.B2i32(bI == aE)|base.B2i32(f == aE) != 0 {
		goto q
	}
	af = V
r:
	bL = m.G1
	if bL == 0 {
		goto s
	}
	aG = T
t:
	ag = aG
	c = af
u:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	ah = ag
	e = ab
	d = ac
w:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	g = S
y:
	cm = m.G1
	if cm == 0 {
		goto z
	}
	al = R
	X = ah
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	aU = X
	A = I
C:
	aV = al
	w = aU
	am = H
	L = J
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co != 0 {
		goto E
	}
	N = w + e
F:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	x = am
H:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	C = N
J:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
L:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto M
	}
	G = base.B2i32(z == 0)
N:
	if G != 0 {
		goto O
	}
	aZ = 1
P:
	if aZ != 0 {
		goto Q
	}
	Z = C
R:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
	a0 = Z
T:
	a1 = a0
U:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	a3 = a1
	a4 = w
W:
	c8 = m.G1
	if c8 == 0 {
		goto b
	}
	a5 = a3
	a6 = a4
	a7 = x
	a8 = A
	a9 = G
X:
	c9 = m.G1
	if c9 == 0 {
		goto Y
	}
	ba = a6
	D = a8
Z:
	bb = a5
	y = ba
	as = a7
	O = a9
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if da != 0 {
		goto ab
	}
	P = y + e
ac:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
	B = as
ae:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
	E = P
ag:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 9) != 0 {
		goto ah
	}
ai:
	dj = m.G1
	dk = m.G1
	if dk != 0 {
		goto aj
	}
	Q = base.B2i32(z == 0)
ak:
	if Q != 0 {
		goto al
	}
	bc = 1
am:
	if bc != 0 {
		goto an
	}
	at = E
ao:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 11) != 0 {
		goto ap
	}
d:
	ds = m.G1
	if ds == 0 {
		goto aq
	}
b:
	du = m.G1
	if du == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 48
	bj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+28))
	br = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+44))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = bk
	z = bv
	R = bm
	av = bl
	aw = bn
	ab = bo
	ac = bp
	H = br
	ax = bq
	I = bs
	J = bt
	S = bu
	goto j
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = s
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = r
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 48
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
	f = bC
	goto l
m:
	bE = m.G0
	ay = bE - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	T = az
	ad = base.B2i32(az&18432 != 2048)
	F = ay
	goto n
o:
	if ad == 0 {
		goto as
	}
	if v == 0 {
		goto e
	}
	if v&3 != 0 {
		goto e
	}
	K = v + 4
c:
	U = *(*int32)(unsafe.Add(a, uint32(K)))
	if U == 0 {
		goto at
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if bG&8220 != 0 {
		goto au
	}
	aC = U
av:
	aD = aC
aw:
	V = aD
	goto p
as:
	ag = T
	c = v
	goto u
e:
	switch v {
	case 0:
		K = 18725124
		goto c
	default:
	case 2:
		goto ax
	case 6:
		goto ay
	}
	if v&1 != 0 {
		goto az
	}
	aA = 18726620
aA:
	K = aA
	goto c
ay:
	K = 18725120
	goto c
ax:
	K = 18725116
	goto c
az:
	aA = 18725052
	goto aA
at:
	aD = 0
	goto aw
au:
	aB = U
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if bH&8220 != 0 {
		aB = ae
		goto aB
	}
	aC = ae
	goto av
q:
	aF = 1
	m.StepsLeft = b - 1
	bJ = Fn7532(m, V, v, aF)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == aF {
		i = R
		j = T
		k = V
		l = ab
		n = ac
		o = H
		p = I
		q = J
		r = S
		s = 0
		goto a
	}
	af = bJ
	goto r
s:
	bM = *(*int32)(unsafe.Add(a, uint32(af)))
	aG = bM
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	aH = c + 16
	if ag&8192 != 0 {
		goto aC
	}
	aI = aH
aD:
	aJ = c + 12
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ah = aJ
	e = aI
	d = bP
	goto w
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bO
	goto aD
x:
	aK = 0
	bR = m.G1
	if bR == 2 {
		goto aE
	}
	W = c
	aM = aK
aF:
	bY = m.G1
	if bY != 0 {
		goto aG
	}
	ai = 0
aH:
	bZ = m.G1
	b0 = m.G1
	if b0 == 2 {
		goto aI
	}
	aN = aK
aJ:
	if base.B2i32(bZ == 0)|base.B2i32(aN == 0) != 0 {
		goto aK
	}
	aj = W
aL:
	b9 = m.G1
	if b9 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = 1
	cl = m.G1
	if cl == aR {
		i = R
		j = ah
		k = c
		l = e
		n = d
		o = H
		p = I
		q = J
		r = S
		s = aR
		goto a
	}
	g = aQ
	goto y
aN:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = W
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ai
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 8
	aQ = 0
	goto f
aE:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	bX = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	W = bW
	aM = bX
	goto aF
aG:
	ai = aM
	goto aH
aI:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aN = b6
	goto aJ
aK:
	m.StepsLeft = b - 1
	b7 = Fn3568(m, W)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto aN
	}
	aj = b7
	goto aL
aM:
	if aj < 0 {
		ak = ai
		goto g
	}
	aO = aj & 16777215
	ca = *(*int32)(unsafe.Add(a, _consts[52]))
	if ca <= aO {
		ak = 0
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aO<<4)+uint32(_consts[53])))
	ak = cb
g:
	aQ = ak
	goto f
z:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = int32(uint32(aS) >> 1)
	al = aT
	X = base.B2i32((aT^aS)&1048576 == 0)
	goto A
B:
	if X != 0 {
		a5 = al
		a6 = X
		a7 = H
		a8 = I
		a9 = J
		goto X
	}
	if d <= 0 {
		goto b
	}
	aU = 0
	A = e + d
	goto C
E:
	N = aV
	goto F
G:
	cq = m.G1
	if cq == 2 {
		goto aO
	}
	Y = N
	ao = A
	ap = g
aP:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto aQ
	}
	aW = 0
aR:
	if base.B2i32(cy == 0)|base.B2i32(aW == 0) != 0 {
		goto aS
	}
	aX = Y
aT:
	cI = m.G1
	if cI == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cS = m.G1
	if cS == 1 {
		i = N
		j = w
		k = c
		l = e
		n = d
		o = am
		p = A
		q = L
		r = g
		s = 2
		goto a
	}
	x = aY
	goto H
aO:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(an)))
	cw = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(an)+8))
	Y = cv
	ao = cw
	ap = cx
	goto aP
aV:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = Y
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
	aY = 0
	goto h
aQ:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aW = cF
	goto aR
aS:
	m.StepsLeft = b - 1
	cG = Fn7102(m, Y, ao, ap)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aV
	}
	aX = cG
	goto aT
aU:
	aY = aX
	goto h
I:
	m.StepsLeft = b - 1
	cU = Fn7622(m, c, w, x)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = N
		j = w
		k = c
		l = e
		n = d
		o = x
		p = A
		q = L
		r = g
		s = 3
		goto a
	}
	C = cU
	goto J
K:
	m.StepsLeft = b - 1
	Fn7608(m, C, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		i = C
		j = w
		k = c
		l = e
		n = d
		o = x
		p = A
		q = L
		r = g
		s = 4
		goto a
	}
	goto L
M:
	G = L
	goto N
O:
	aZ = cY
	goto P
Q:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 5) != 0 {
		goto aW
	}
	ar = C
aX:
	c3 = m.G1
	if c3 == 0 {
		a1 = ar
		goto U
	}
	Z = ar
	goto R
aW:
	m.StepsLeft = b - 1
	c1 = Fn3077(m, z, C)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = C
		j = w
		k = c
		l = e
		n = d
		o = x
		p = A
		q = G
		r = g
		s = 5
		goto a
	}
	ar = c1
	goto aX
S:
	m.StepsLeft = b - 1
	c5 = Fn8777(m, Z)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		i = Z
		j = w
		k = c
		l = e
		n = d
		o = x
		p = A
		q = G
		r = g
		s = 6
		goto a
	}
	a0 = c5
	goto T
V:
	aa = w + x
	a2 = base.B2i32(aa < d)
	if aa < d {
		aV = a2
		w = aa
		am = x
		L = G
		goto D
	}
	a3 = a2
	a4 = aa
	goto W
Y:
	if d <= 0 {
		goto b
	}
	ba = 0
	D = e + d
	goto Z
ab:
	P = bb
	goto ac
ad:
	m.StepsLeft = b - 1
	dc = Fn3608(m, P, D, g)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		i = P
		j = y
		k = c
		l = e
		n = d
		o = as
		p = D
		q = O
		r = g
		s = 7
		goto a
	}
	B = dc
	goto ae
af:
	m.StepsLeft = b - 1
	df = Fn7622(m, c, y, B)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = P
		j = y
		k = c
		l = e
		n = d
		o = B
		p = D
		q = O
		r = g
		s = 8
		goto a
	}
	E = df
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn7608(m, E, c)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		i = E
		j = y
		k = c
		l = e
		n = d
		o = B
		p = D
		q = O
		r = g
		s = 9
		goto a
	}
	goto ai
aj:
	Q = O
	goto ak
al:
	bc = dj
	goto am
an:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 10) != 0 {
		goto aY
	}
	bd = E
aZ:
	do = m.G1
	if do == 0 {
		goto d
	}
	at = bd
	goto ao
aY:
	m.StepsLeft = b - 1
	dm = Fn3077(m, z, E)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		i = E
		j = y
		k = c
		l = e
		n = d
		o = B
		p = D
		q = Q
		r = g
		s = 10
		goto a
	}
	bd = dm
	goto aZ
ap:
	m.StepsLeft = b - 1
	dq = Fn8777(m, at)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		i = at
		j = y
		k = c
		l = e
		n = d
		o = B
		p = D
		q = Q
		r = g
		s = 11
		goto a
	}
	goto d
aq:
	au = y + B
	dt = base.B2i32(au < d)
	if au < d {
		bb = dt
		y = au
		as = B
		O = Q
		goto aa
	}
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = F + 12
	m.G0 = F + 16
	if z != 0 {
		goto a0
	}
	be = v
a1:
	m.StepsLeft = b
	return be
a0:
	be = z
	goto a1
}
func Fn8211(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ar, cj, ck, cl, cm, cn, t, co, cp, cq, cr, cs, R, as, e, f int32
	var aX, ct, cu, cv, cw, cx, cy, cz, l, cA, cB, aY, ac, S, cC, cD int32
	var cE, cF, cG, cH, cI, aZ, a0, at, cJ, a1, a2, cK, cL, cM, cN, cO int32
	var au, cP, a3, cQ, cR, cS, cT, cU, cV, cW, a4, cX, a5, cY, ad, cZ int32
	var a6, a7, c0, c1, h, c2, a8, a9, ba, c3, bb, c4, c5, c6, c7, c8 int32
	var c9, da, av, db, dc, dd, aw, de, ax, df, bc, dg, bd, u, dh, ae int32
	var di, be, bf, ay, dj, bg, dk, dl, dm, dn, do, az, dp, bh, dq, dr int32
	var ds, dt, du, dv, dw, bi, dx, bj, dy, af, dz, bk, bl, dA, dB, i int32
	var dC, bm, bn, bo, dD, bp, dE, dF, dG, dH, dI, dJ, dK, aA, dL, dM int32
	var dN, aB, bq, dO, aC, dP, br, dQ, bs, K, dR, L, dS, bt, aD, bu int32
	var bv, aE, ag, dT, bw, dU, dV, dW, dX, dY, aF, dZ, bx, d0, d1, d2 int32
	var d3, d4, d5, d6, by, d7, bz, d8, ah, d9, bA, bB, ea, eb, j, ec int32
	var bC, bD, bE, ed, bF, ee, ef, eg, eh, ei, ej, ek, aG, el, em, en int32
	var aH, eo, aI, ep, g, v, eq, N, er, es, et, eu, ev, aJ, ew, O int32
	var ex, ey, bG, ez, eA, bH, P, T, U, eB, eC, eD, w, x, y, eE int32
	var bI, aK, eF, bJ, eG, eH, eI, eJ, eK, aL, eL, bK, eM, eN, eO, eP int32
	var eQ, eR, eS, bL, eT, bM, eU, ai, eV, bN, bO, eW, eX, k, eY, bP int32
	var bQ, bR, eZ, bS, e0, e1, e2, e3, e4, e5, e6, aM, e7, e8, e9, aN int32
	var fa, bT, fb, fc, z, A, B, C, fd, fe, ff, fg, fh, fi, D, fj int32
	var fk, fl int32
	var bU, fm, fn, bV, bW, bX, bY, aO, d, b, bZ, b0, b1, b2, b3, b4 int64
	var aj, ak, V, fo, fp, E, b5, b6, n, b7, aP, fq, b8, Q, aQ, b9 int64
	var aR, al, aS, W, am, fr, fs, F, ca, cb, o, aT, cc, an, ao, ap int64
	var aU, X, aq, ft, fu, G, cd, ce, p, Y, Z, aa, ab, q, r, cf int64
	var aV, cg, aW, fv, fw, H, ch, ci, s, I, J int64
	ar = 0
	bU = 0
	cj = m.G1
	if cj == 2 {
		goto m
	}
	R = l0
	as = l1
	e = l2
	f = ar
	aX = ar
	bV = bU
	bW = bU
n:
	ct = m.G1
	if ct == 2 {
		goto o
	}
	l = ar
p:
	cA = m.G1
	if cA == 0 {
		goto q
	}
	ac = as
	S = aX
	aO = bV
	d = bW
r:
	cC = m.G1
	if cC == 0 {
		goto s
	}
	at = ac
	ak = aO
	V = d
t:
	cJ = m.G1
	a1 = 0
	if base.B2i32(cJ == a1)|base.B2i32(l == a1) != 0 {
		goto u
	}
	ax = at
v:
	df = m.G1
	if df == 0 {
		u = ax
		Q = ak
		aQ = V
		goto k
	}
	bc = ax
	b7 = ak
	aP = V
w:
	dg = m.G1
	if dg == 0 {
		goto x
	}
	bd = bc
	b8 = b7
y:
	u = bd
	Q = b8
	aQ = aP
k:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	ae = e
	aR = aQ
A:
	di = m.G1
	if di == 0 {
		goto B
	}
	ay = ae
	W = Q
	am = aR
C:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	aC = ay
E:
	dP = m.G1
	if dP == 0 {
		K = aC
		an = W
		ao = am
		goto l
	}
	br = aC
	aT = W
	cc = am
F:
	dQ = m.G1
	if dQ != 0 {
		goto G
	}
	bs = base.I32_wrap_i64(aT)
H:
	K = bs
	an = aT
	ao = cc
l:
	dR = m.G1
	if dR != 0 {
		goto I
	}
	L = base.B2i32(u&K&1 == 0)
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	aE = u
	ag = K
	X = an
	aq = ao
L:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(l == 2) != 0 {
		goto M
	}
	aI = aE
N:
	ep = m.G1
	if ep == 0 {
		P = aI
		T = ag
		U = L
		aa = X
		ab = aq
		goto d
	}
	g = aI
	v = ag
	Y = X
	Z = aq
O:
	eq = m.G1
	if eq != 0 {
		goto P
	}
	N = base.B2i32(g == 0)
Q:
	er = m.G1
	if er == 0 {
		goto R
	}
S:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(l == 3) != 0 {
		goto T
	}
	aJ = g
U:
	ew = m.G1
	if ew == 0 {
		P = aJ
		T = v
		U = N
		aa = Y
		ab = Z
		goto d
	}
	O = aJ
e:
	ex = m.G1
	if ex == 0 {
		goto V
	}
W:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(l == 4) != 0 {
		goto X
	}
	bH = O
Y:
	P = bH
	T = v
	U = N
	aa = Y
	ab = Z
d:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(l == 5) != 0 {
		goto Z
	}
aa:
	eD = m.G1
	if eD == 0 {
		goto f
	}
	w = P
	x = T
	y = U
	q = aa
	r = ab
b:
	eE = m.G1
	if eE == 0 {
		goto ab
	}
	aK = w
	aW = q
ac:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(l == 6) != 0 {
		goto ad
	}
	bT = aK
ae:
	fb = m.G1
	if fb == 0 {
		goto af
	}
f:
	fc = m.G1
	if fc == 0 {
		goto ag
	}
ah:
	m.StepsLeft = c
	return
m:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 36
	cn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fm = *(*int64)(unsafe.Add(a, uint32(t)+12))
	fn = *(*int64)(unsafe.Add(a, uint32(t)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	R = co
	as = cs
	e = cp
	f = cq
	aX = cr
	bV = fm
	bW = fn
	goto n
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = C
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(D))) = R
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(D)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = S
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 36
	m.StepsLeft = c
	return
o:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	l = cz
	goto p
q:
	cB = m.G0
	aY = cB - 16
	m.G0 = aY
	bX = *(*int64)(unsafe.Add(a, uint32(as)))
	bY = bX & 1
	ac = base.B2i32(bY == 0)
	S = aY
	aO = bY
	d = bX
	goto r
s:
	if ac != 0 {
		bc = ac
		b7 = aO
		aP = d
		goto w
	}
	b = *(*int64)(unsafe.Add(a, uint32(e)))
	if b&1 == 0 {
		goto c
	}
	cD = base.B2i32(uint64(d) < 2)
	if uint64(d) < 2 {
		w = cD
		x = e
		y = f
		q = b
		r = d
		goto b
	}
	if 18446744073709551614 <= uint64(d) {
		goto ai
	}
	if 2 <= d {
		goto aj
	}
	b1 = 0 - d>>1
	if 2 <= b {
		goto ak
	}
	b3 = base.I64_div_u_s(int64(4611686018427387903), b1)
	cH = base.B2i32(b>>1 < 0-b3)
	if !(b>>1 < 0-b3) {
		w = cH
		x = e
		y = f
		q = b
		r = d
		goto b
	}
c:
	aj = d >> 1
	aZ = base.B2i32(2147483647 < uint64(aj+1073741824))
	if aZ == 0 {
		goto al
	}
	at = aZ
	ak = b
	V = aj
	goto t
ai:
	cE = base.B2i32(-9223372036854775806 <= b)
	if -9223372036854775806 <= b {
		w = cE
		x = e
		y = f
		q = b
		r = d
		goto b
	}
	goto c
am:
	b4 = base.I64_div_u_s(int64(4611686018427387904), bZ)
	cI = base.B2i32(0-b4 <= b>>1)
	if 0-b4 <= b>>1 {
		w = cI
		x = e
		y = f
		q = b
		r = d
		goto b
	}
	goto c
aj:
	bZ = int64(uint64(d) >> 1)
	if b < 2 {
		goto am
	}
	b0 = base.I64_div_u_s(int64(4611686018427387903), bZ)
	cF = base.B2i32(uint64(int64(uint64(b)>>1)) <= uint64(b0))
	if uint64(int64(uint64(b)>>1)) <= uint64(b0) {
		w = cF
		x = e
		y = f
		q = b
		r = d
		goto b
	}
	goto c
ak:
	b2 = base.I64_div_u_s(int64(4611686018427387904), b1)
	cG = base.B2i32(uint64(int64(uint64(b)>>1)) <= uint64(b2))
	if uint64(int64(uint64(b)>>1)) <= uint64(b2) {
		w = cG
		x = e
		y = f
		q = b
		r = d
		goto b
	}
	goto c
al:
	a0 = 1
	u = base.I32_wrap_i64(aj)<<(uint(a0)%32) | a0
	Q = b
	aQ = aj
	goto k
u:
	a2 = 0
	cK = m.G1
	if cK == 2 {
		goto an
	}
	E = V
	a3 = a2
	b5 = 0
ao:
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	a4 = a2
aq:
	cX = m.G1
	if cX == 0 {
		goto ar
	}
	ad = a3
	n = b5
as:
	cZ = m.G1
	a6 = 0
	if base.B2i32(cZ == a6)|base.B2i32(a4 == a6) != 0 {
		goto at
	}
	h = ad
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	de = m.G1
	if de == 1 {
		z = at
		A = e
		B = f
		I = ak
		J = V
		C = 0
		goto a
	}
	ax = aw
	goto v
an:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 20
	cO = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cO)))
	fo = *(*int64)(unsafe.Add(a, uint32(au)))
	fp = *(*int64)(unsafe.Add(a, uint32(au)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(au)+8))
	E = fo
	a3 = cP
	b5 = fp
	goto ao
aw:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(av))) = E
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = n
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	aw = 0
	goto g
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a4 = cW
	goto aq
ar:
	if !(uint64(E+1073741824) <= 2147483647) {
		b6 = E >> 63
		cY = *(*int32)(unsafe.Add(a, _consts[36]))
		ad = cY
		n = b6 ^ E - b6
		goto as
	}
	a5 = 1
	aw = base.I32_wrap_i64(E)<<(uint(a5)%32) | a5
	goto g
at:
	a7 = 1
	m.StepsLeft = c - 1
	c0 = Fn3252(m, ad, 2, a7)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == a7 {
		goto aw
	}
	h = c0
	goto au
av:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a8&16384 != 0 {
		goto ax
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(c3))) = n
	if 4294967296 <= uint64(n) {
		goto ay
	}
	bb = base.B2i32(base.I32_wrap_i64(n) != 0)
az:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bb
aA:
	if E < 0 {
		goto aB
	}
aC:
	aw = h
	goto g
ax:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = n
	if base.I32_wrap_i64(n) != 0 {
		goto aD
	}
	a9 = 0
aE:
	if 4294967296 <= uint64(n) {
		goto aF
	}
	ba = a9
aG:
	*(*int32)(unsafe.Add(a, uint32(h))) = a8&-16744449 | ba
	goto aA
aD:
	a9 = 32768
	goto aE
aF:
	ba = 65536
	goto aG
ay:
	bb = 2
	goto az
aB:
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c4 & -8193
	goto aC
x:
	fq = *(*int64)(unsafe.Add(a, uint32(e)))
	bd = base.I32_wrap_i64(aP)
	b8 = fq
	goto y
z:
	b9 = Q & 1
	ae = base.B2i32(b9 == 0)
	aR = b9
	goto A
B:
	if ae != 0 {
		br = ae
		aT = Q
		cc = aR
		goto F
	}
	al = Q >> 1
	aS = al + 1073741824
	be = base.B2i32(2147483647 < uint64(aS))
	if be != 0 {
		ay = be
		W = al
		am = aS
		goto C
	}
	bf = 1
	K = base.I32_wrap_i64(al)<<(uint(bf)%32) | bf
	an = al
	ao = aS
	goto l
D:
	bg = 0
	dk = m.G1
	if dk == 2 {
		goto aH
	}
	F = W
	bh = bg
	ca = 0
aI:
	dq = m.G1
	if dq == 2 {
		goto aJ
	}
	bi = bg
aK:
	dx = m.G1
	if dx == 0 {
		goto aL
	}
	af = bh
	o = ca
aM:
	dz = m.G1
	bk = 0
	if base.B2i32(dz == bk)|base.B2i32(bi == bk) != 0 {
		goto aN
	}
	i = af
aO:
	dC = m.G1
	if dC == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bq = 1
	dO = m.G1
	if dO == bq {
		z = u
		A = ay
		B = f
		I = W
		J = am
		C = bq
		goto a
	}
	aC = aB
	goto E
aH:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 20
	do = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(do)))
	fr = *(*int64)(unsafe.Add(a, uint32(az)))
	fs = *(*int64)(unsafe.Add(a, uint32(az)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(az)+8))
	F = fr
	bh = dp
	ca = fs
	goto aI
aQ:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = F
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(aA)+12)) = o
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	aB = 0
	goto h
aJ:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bi = dw
	goto aK
aL:
	if !(uint64(F+1073741824) <= 2147483647) {
		cb = F >> 63
		dy = *(*int32)(unsafe.Add(a, _consts[36]))
		af = dy
		o = cb ^ F - cb
		goto aM
	}
	bj = 1
	aB = base.I32_wrap_i64(F)<<(uint(bj)%32) | bj
	goto h
aN:
	bl = 1
	m.StepsLeft = c - 1
	dA = Fn3252(m, af, 2, bl)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == bl {
		goto aQ
	}
	i = dA
	goto aO
aP:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if bm&16384 != 0 {
		goto aR
	}
	dD = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(dD))) = o
	if 4294967296 <= uint64(o) {
		goto aS
	}
	bp = base.B2i32(base.I32_wrap_i64(o) != 0)
aT:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bp
aU:
	if F < 0 {
		goto aV
	}
aW:
	aB = i
	goto h
aR:
	*(*int64)(unsafe.Add(a, uint32(i+12))) = o
	if base.I32_wrap_i64(o) != 0 {
		goto aX
	}
	bn = 0
aY:
	if 4294967296 <= uint64(o) {
		goto aZ
	}
	bo = bn
a0:
	*(*int32)(unsafe.Add(a, uint32(i))) = bm&-16744449 | bo
	goto aU
aX:
	bn = 32768
	goto aY
aZ:
	bo = 65536
	goto a0
aS:
	bp = 2
	goto aT
aV:
	dE = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dE & -8193
	goto aW
G:
	bs = br
	goto H
I:
	L = f
	goto J
K:
	if L != 0 {
		g = u
		v = K
		Y = an
		Z = ao
		goto O
	}
	bt = 1
	aD = K >> (uint(bt) % 32)
	ap = base.I64_extend_i32_s(aD) * base.I64_extend_i32_s(u>>(uint(bt)%32))
	aU = ap + 1073741824
	bu = base.B2i32(2147483647 < uint64(aU))
	if bu != 0 {
		aE = bu
		ag = aD
		X = ap
		aq = aU
		goto L
	}
	bv = 1
	P = base.I32_wrap_i64(ap)<<(uint(bv)%32) | bv
	T = aD
	U = L
	aa = ap
	ab = aU
	goto d
M:
	bw = 0
	dU = m.G1
	if dU == 2 {
		goto a1
	}
	G = X
	bx = bw
	cd = 0
a2:
	d0 = m.G1
	if d0 == 2 {
		goto a3
	}
	by = bw
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	ah = bx
	p = cd
a6:
	d9 = m.G1
	bA = 0
	if base.B2i32(d9 == bA)|base.B2i32(by == bA) != 0 {
		goto a7
	}
	j = ah
a8:
	ec = m.G1
	if ec == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eo = m.G1
	if eo == 1 {
		z = aE
		A = ag
		B = L
		I = X
		J = aq
		C = 2
		goto a
	}
	aI = aH
	goto N
a1:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dY)))
	ft = *(*int64)(unsafe.Add(a, uint32(aF)))
	fu = *(*int64)(unsafe.Add(a, uint32(aF)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	G = ft
	bx = dZ
	cd = fu
	goto a2
ba:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = G
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(aG)+12)) = p
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 20
	aH = 0
	goto i
a3:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	by = d6
	goto a4
a5:
	if !(uint64(G+1073741824) <= 2147483647) {
		ce = G >> 63
		d8 = *(*int32)(unsafe.Add(a, _consts[36]))
		ah = d8
		p = ce ^ G - ce
		goto a6
	}
	bz = 1
	aH = base.I32_wrap_i64(G)<<(uint(bz)%32) | bz
	goto i
a7:
	bB = 1
	m.StepsLeft = c - 1
	ea = Fn3252(m, ah, 2, bB)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == bB {
		goto ba
	}
	j = ea
	goto a8
a9:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if bC&16384 != 0 {
		goto bb
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(ed))) = p
	if 4294967296 <= uint64(p) {
		goto bc
	}
	bF = base.B2i32(base.I32_wrap_i64(p) != 0)
bd:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bF
be:
	if G < 0 {
		goto bf
	}
bg:
	aH = j
	goto i
bb:
	*(*int64)(unsafe.Add(a, uint32(j+12))) = p
	if base.I32_wrap_i64(p) != 0 {
		goto bh
	}
	bD = 0
bi:
	if 4294967296 <= uint64(p) {
		goto bj
	}
	bE = bD
bk:
	*(*int32)(unsafe.Add(a, uint32(j))) = bC&-16744449 | bE
	goto be
bh:
	bD = 32768
	goto bi
bj:
	bE = 65536
	goto bk
bc:
	bF = 2
	goto bd
bf:
	ee = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ee & -8193
	goto bg
P:
	N = L
	goto Q
R:
	if N != 0 {
		O = g
		goto e
	}
	if g&3 != 0 {
		O = g
		goto e
	}
	es = *(*int32)(unsafe.Add(a, uint32(g)))
	if es&31 != 10 {
		O = g
		goto e
	}
	goto S
T:
	m.StepsLeft = c - 1
	eu = Fn3315(m, g, v)
	a = m.M
	c = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		z = g
		A = v
		B = N
		I = Y
		J = Z
		C = 3
		goto a
	}
	aJ = eu
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(S))) = v
	goto W
X:
	bG = 1
	m.StepsLeft = c - 1
	ez = Fn8625(m, O, 42, bG, S)
	a = m.M
	c = m.StepsLeft
	eA = m.G1
	if eA == bG {
		z = O
		A = v
		B = N
		I = Y
		J = Z
		C = 4
		goto a
	}
	bH = ez
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn8221(m, R, P)
	a = m.M
	c = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		z = P
		A = T
		B = U
		I = aa
		J = ab
		C = 5
		goto a
	}
	goto aa
ab:
	cf = 1
	aV = q >> (uint(cf) % 64) * (r >> (uint(cf) % 64))
	bI = base.B2i32(aV - -4611686018427387904 < 0)
	if bI != 0 {
		aK = bI
		aW = aV
		goto ac
	}
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(R))) = aV<<(uint(cg)%64) | cg
	goto f
ad:
	bJ = 0
	eG = m.G1
	if eG == 2 {
		goto bl
	}
	H = aW
	bK = bJ
	ch = 0
bm:
	eM = m.G1
	if eM == 2 {
		goto bn
	}
	bL = bJ
bo:
	eT = m.G1
	if eT == 0 {
		goto bp
	}
	ai = bK
	s = ch
bq:
	eV = m.G1
	bN = 0
	if base.B2i32(eV == bN)|base.B2i32(bL == bN) != 0 {
		goto br
	}
	k = ai
bs:
	eY = m.G1
	if eY == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fa = m.G1
	if fa == 1 {
		z = aK
		A = x
		B = y
		I = aW
		J = r
		C = 6
		goto a
	}
	bT = aN
	goto ae
bl:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 20
	eK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eK)))
	fv = *(*int64)(unsafe.Add(a, uint32(aL)))
	fw = *(*int64)(unsafe.Add(a, uint32(aL)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	H = fv
	bK = eL
	ch = fw
	goto bm
bu:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = H
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(aM)+12)) = s
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 20
	aN = 0
	goto j
bn:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bL = eS
	goto bo
bp:
	if !(uint64(H+1073741824) <= 2147483647) {
		ci = H >> 63
		eU = *(*int32)(unsafe.Add(a, _consts[36]))
		ai = eU
		s = ci ^ H - ci
		goto bq
	}
	bM = 1
	aN = base.I32_wrap_i64(H)<<(uint(bM)%32) | bM
	goto j
br:
	bO = 1
	m.StepsLeft = c - 1
	eW = Fn3252(m, ai, 2, bO)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == bO {
		goto bu
	}
	k = eW
	goto bs
bt:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if bP&16384 != 0 {
		goto bv
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int64)(unsafe.Add(a, uint32(eZ))) = s
	if 4294967296 <= uint64(s) {
		goto bw
	}
	bS = base.B2i32(base.I32_wrap_i64(s) != 0)
bx:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bS
by:
	if H < 0 {
		goto bz
	}
bA:
	aN = k
	goto j
bv:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = s
	if base.I32_wrap_i64(s) != 0 {
		goto bB
	}
	bQ = 0
bC:
	if 4294967296 <= uint64(s) {
		goto bD
	}
	bR = bQ
bE:
	*(*int32)(unsafe.Add(a, uint32(k))) = bP&-16744449 | bR
	goto by
bB:
	bQ = 32768
	goto bC
bD:
	bR = 65536
	goto bE
bw:
	bS = 2
	goto bx
bz:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e0 & -8193
	goto bA
af:
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(bT)
	goto f
ag:
	m.G0 = S + 16
	goto ah
}
func Fn8716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bB, bC, bD, bE, bF, e, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, P, aq, j, aI, aJ, aK, aL, aM, aN, aO, bQ, bR, bS, bT, bU int32
	var bV, bW, t, bX, aP, aQ, aR, J, bY, ar, d, as, aS, Q, aT, p int32
	var bZ, aU, b0, b1, aV, at, q, b2, aW, b3, K, R, b4, aX, au, b5 int32
	var b6, b7, b8, b9, S, ca, cb, cc, cd, av, T, aY, aZ, ce, cf, cg int32
	var ch, ci, cj, ck, a0, cl, cm, aw, ax, U, cn, a1, co, cp, a2, cq int32
	var cr, a3, cs, ct, cu, cv, cw, cx, V, cy, cz, cA, a4, cB, c, cC int32
	var cD, a5, u, W, cE, a6, a7, a8, cF, r, cG, a9, ba, bb, X, ay int32
	var cH, cI, bc, cJ, bd, s, f, g, cK, cL, Y, cM, cN, cO, k, cP int32
	var cQ, Z, be, cR, bf, w, x, v, cS, cT, L, bg, bh, cU, aa, l int32
	var cV, az, aA, bi, bj, aB, y, cW, aC, cX, cY, cZ, c0, c1, bk, c2 int32
	var c3, bl, bm, c4, c5, c6, c7, c8, c9, da, bn, db, dc, bo, dd, ab int32
	var ac, de, df, bp, ad, dg, bq, dh, di, br, aD, dj, dk, dl, dm, dn int32
	var do, dp, bs, dq, dr, ds, bt, dt, n, du, dv, bu, dw, bv, z, ae int32
	var dx, af, dy, dz, ag, N, O, dA, dB, dC, ah, dD, dE, bw, ai, aj int32
	var A, ak, bx, dF, by, aE, al, aF, am, an, dG, bz, dH, ao, B, aG int32
	var dI, dJ, dK, ap, dL, aH, bA, dM, h, dN, C, D, E, F, G, H int32
	var I, dO, dP, dQ, dR, dS, dT, i, dU, dV, dW int32
	o = 0
	bB = m.G1
	if bB == 2 {
		goto k
	}
	P = l0
	aq = l1
	j = l2
	aI = o
	aJ = o
	aK = o
	aL = o
	aM = o
	aN = o
	aO = o
l:
	bQ = m.G1
	if bQ == 2 {
		goto m
	}
	t = o
n:
	bX = m.G1
	if bX == 0 {
		goto o
	}
	aR = aJ
	J = aN
p:
	bY = m.G1
	if bY == 0 {
		goto q
	}
	ar = aO
r:
	d = aq
	as = aI
	aS = aR
	Q = aK
	aT = aL
	p = aM
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	at = aS
	q = aT
u:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	K = as
	R = at
w:
	b4 = m.G1
	aX = 0
	if base.B2i32(b4 == aX)|base.B2i32(t == aX) != 0 {
		goto x
	}
	c = R
y:
	cC = m.G1
	if cC == 0 {
		goto z
	}
	u = K
	W = Q
A:
	cE = m.G1
	if cE == 0 {
		goto B
	}
	X = u
	ay = W
C:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(t == 1) != 0 {
		goto D
	}
	bd = c
E:
	s = X
	f = bd
	g = ay
b:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	Y = s
G:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(t == 2) != 0 {
		goto H
	}
	k = f
I:
	cP = m.G1
	if cP == 0 {
		goto J
	}
	w = Y
	x = k
	v = g
d:
	cS = m.G1
	if cS == 0 {
		goto K
	}
	aa = w
	l = x
L:
	cV = m.G1
	if cV == 0 {
		goto M
	}
	aB = aa
	y = v
N:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(t == 3) != 0 {
		goto O
	}
	n = aB
P:
	du = m.G1
	if du == 0 {
		goto Q
	}
	z = q
	ae = p
R:
	dx = m.G1
	if dx == 0 {
		goto S
	}
	ag = n
	N = y
	O = ae
T:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(t == 4) != 0 {
		goto U
	}
	ah = ag
V:
	dD = m.G1
	if dD == 0 {
		goto W
	}
	bw = z
X:
	ai = ah
	aj = N
	A = bw
	ak = O
e:
	if A != 0 {
		goto Y
	}
	bx = l + 16
Z:
	dF = m.G1
	if dF != 0 {
		goto aa
	}
	by = bx
ab:
	aE = ai
	al = aj
	aF = A
	am = ak
	an = by
f:
	dG = m.G1
	if dG == 0 {
		goto ac
	}
	ao = d
	B = an
	aG = aF
ad:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(t == 5) != 0 {
		goto ae
	}
	ap = ao
af:
	dL = m.G1
	if dL == 0 {
		goto ag
	}
ah:
	h = B
a:
	dN = m.G1
	if dN == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 40
	bF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = bG
	aq = bP
	j = bH
	aI = bI
	aJ = bJ
	aK = bK
	aL = bL
	aM = bM
	aN = bN
	aO = bO
	goto l
c:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = I
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ar
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 40
	m.StepsLeft = b
	return 0
m:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	t = bW
	goto n
o:
	aP = m.G0
	aQ = aP - 16
	m.G0 = aQ
	aR = aP
	J = aQ
	goto p
q:
	if aq != 0 {
		ar = base.B2i32(P == 2)
		goto r
	}
	h = 0
	goto a
t:
	aU = d + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	aV = base.B2i32(b1&15 == 11)
	if aV != 0 {
		at = aV
		q = aU
		goto u
	}
	h = d
	goto a
v:
	if ar != 0 {
		w = as
		x = at
		v = Q
		goto d
	}
	aW = d + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	K = aW
	R = b3
	goto w
x:
	au = 0
	b5 = m.G1
	if b5 == 2 {
		goto aj
	}
	av = P
	T = R
	aY = au
	aZ = au
ak:
	ce = m.G1
	if ce == 2 {
		goto al
	}
	a0 = au
am:
	cl = m.G1
	if cl == 0 {
		goto an
	}
	ax = aY
	U = aZ
ao:
	cn = m.G1
	a1 = 0
	if base.B2i32(cn == a1)|base.B2i32(a0 == a1) != 0 {
		goto ap
	}
	a2 = T
aq:
	cq = m.G1
	if cq == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cB = m.G1
	if cB == 1 {
		C = d
		D = K
		E = R
		F = Q
		G = q
		H = p
		I = 0
		goto c
	}
	c = a4
	goto y
aj:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	cb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(S)+12))
	av = ca
	T = cb
	aY = cd
	aZ = cc
	goto ak
as:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(V))) = av
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ax
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	a4 = 0
	goto g
al:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	a0 = ck
	goto am
an:
	cm = m.G0
	aw = cm - 16
	m.G0 = aw
	ax = aw + 12
	U = aw
	goto ao
ap:
	m.StepsLeft = b - 1
	co = Fn4759(m, av, T, ax)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto as
	}
	a2 = co
	goto aq
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.G0 = U + 16
	if a2 != 0 {
		goto at
	}
	a3 = 2
au:
	a4 = a3
	goto g
at:
	a3 = cr
	goto au
z:
	cD = base.B2i32(c == 2)
	if c == 2 {
		w = K
		x = c
		v = cD
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	u = a5
	W = base.B2i32(a5 == 0)
	goto A
B:
	if W != 0 {
		s = u
		f = c
		g = W
		goto b
	}
	a6 = u & 3
	if a6 != 0 {
		s = u
		f = c
		g = a6
		goto b
	}
	a7 = base.B2i32(j == 0)
	if j == 0 {
		s = u
		f = c
		g = a7
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	cF = base.B2i32(a8&31 != 3)
	if a8&31 != 3 {
		s = cF
		f = c
		g = a7
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	cG = base.B2i32(r == 0)
	if r == 0 {
		s = r
		f = c
		g = cG
		goto b
	}
	a9 = r & 3
	if a9 != 0 {
		s = r
		f = c
		g = a9
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = base.B2i32(ba&31 != 28)
	if ba&31 != 28 {
		s = r
		f = c
		g = bb
		goto b
	}
	X = r
	ay = bb
	goto C
D:
	m.StepsLeft = b - 1
	cI = Fn8631(m, c, X)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cJ = m.G1
	if cJ == bc {
		C = d
		D = X
		E = c
		F = ay
		G = q
		H = p
		I = bc
		goto c
	}
	bd = cI
	goto E
F:
	cL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Y = cL
	goto G
H:
	m.StepsLeft = b - 1
	cN = Fn8669(m, f, Y, j, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		C = d
		D = Y
		E = f
		F = g
		G = q
		H = p
		I = 2
		goto c
	}
	k = cN
	goto I
J:
	cQ = base.B2i32(k == 0)
	if k == 0 {
		w = cQ
		x = k
		v = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	be = base.B2i32(Z == 0)
	if Z == 0 {
		w = Z
		x = k
		v = be
		goto d
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bf = cR&15 - 7
	switch bf {
	case 0, 4:
		w = bf
		x = k
		v = be
		goto d
	default:
		h = k
		goto a
	}
K:
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(cT+8)))
	if L == 0 {
		bh = *(*int32)(unsafe.Add(a, uint32(d+16)))
		cU = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+2)))
		aa = base.B2i32(cU&1 == 0)
		l = bh
		goto L
	}
	if j == 0 {
		h = L
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if bg == 0 {
		h = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	h = L
	goto a
M:
	if aa == 0 {
		goto av
	}
	bi = aa
	bj = v
aw:
	aE = bi
	al = bj
	aF = q
	am = p
	an = l + 16
	goto f
ax:
	aB = aA
	y = az
	goto N
av:
	az = l + 96
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA != 0 {
		goto ax
	}
	bi = aA
	bj = az
	goto aw
O:
	aC = 0
	cX = m.G1
	if cX == 2 {
		goto ay
	}
	bl = aC
	bm = aC
az:
	c4 = m.G1
	if c4 == 2 {
		goto aA
	}
	bn = aC
aB:
	db = m.G1
	if db == 0 {
		goto aC
	}
	ab = bl
	ac = bm
aD:
	de = m.G1
	if de == 0 {
		goto aE
	}
	ad = ab
aF:
	dg = m.G1
	bq = 0
	if base.B2i32(dg == bq)|base.B2i32(bn == bq) != 0 {
		goto aG
	}
	br = ad
aH:
	aD = br
h:
	dj = m.G1
	if dj == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dt = m.G1
	if dt == 1 {
		C = d
		D = aB
		E = l
		F = y
		G = q
		H = p
		I = 3
		goto c
	}
	n = bt
	goto P
ay:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bl = c2
	bm = c3
	goto az
aJ:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = ac
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	bt = 0
	goto i
aA:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bn = da
	goto aB
aC:
	dc = m.G0
	bo = dc - 16
	m.G0 = bo
	dd = *(*int32)(unsafe.Add(a, _consts[39]))
	ab = dd
	ac = bo
	goto aD
aE:
	if ab == 0 {
		goto aK
	}
	df = *(*int32)(unsafe.Add(a, _consts[40]))
	if df == 0 {
		aD = ab
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bp
	ad = bp
	goto aF
aK:
	aD = 18709248
	goto h
aG:
	m.StepsLeft = b - 1
	dh = Fn8865(m, ad)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aJ
	}
	br = dh
	goto aH
aI:
	m.G0 = ac + 16
	bt = aD
	goto i
Q:
	if n == 0 {
		goto j
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(n+72))))
	if dv != 0 {
		goto j
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(n+73))))
	if bu == 0 {
		aE = n
		al = y
		aF = bu
		am = p
		an = l + 16
		goto f
	}
j:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	bv = 0
	z = bv
	ae = base.B2i32(dw&1 == bv)
	goto R
S:
	if ae != 0 {
		ai = n
		aj = y
		A = z
		ak = ae
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	dy = base.B2i32(af == 0)
	if af == 0 {
		ai = n
		aj = af
		A = z
		ak = dy
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = dz
	N = af
	O = J + 12
	goto T
U:
	m.StepsLeft = b - 1
	dB = Fn7464(m, N, ag, O)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		C = d
		D = ag
		E = l
		F = N
		G = z
		H = O
		I = 4
		goto c
	}
	ah = dB
	goto V
W:
	if ah == 0 {
		ai = ah
		aj = N
		A = z
		ak = O
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bw = dE
	goto X
Y:
	bx = A
	goto Z
aa:
	by = l
	goto ab
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if bz != 0 {
		dH = *(*int32)(unsafe.Add(a, uint32(d+12)))
		ao = dH
		B = 0
		aG = bz
		goto ad
	}
	h = 0
	goto a
ae:
	m.StepsLeft = b - 1
	dJ = Fn8669(m, aG, ao, j, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		C = ao
		D = aE
		E = B
		F = al
		G = aG
		H = am
		I = 5
		goto c
	}
	ap = dJ
	goto af
ag:
	if ap == 0 {
		h = B
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if aH == 0 {
		h = B
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dM = base.B2i32(bA&15 != 7)
	if bA&15 != 7 {
		d = ap
		as = dM
		aS = B
		Q = al
		aT = aH
		p = am
		goto s
	}
	goto ah
ai:
	m.G0 = J + 16
	m.StepsLeft = b
	return h
}
func Fn8906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aM, aN, aO, aP, aQ, d, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, i, g, c, U, V, W, X, Y, Z, aa, a1, a2, a3, a4, a5 int32
	var a6, a7, q, a8, a9, A, ba, ab, ac, ad, ae, bb, B, bc, af, bd int32
	var be, bf, C, bg, r, s, t, u, v, n, o, j, bh, ag, bi, bj int32
	var p, bk, bl, w, bm, ah, D, ai, bn, x, bo, y, aj, ak, bp, al int32
	var am, E, an, ao, F, G, h, ap, H, k, bq, br, bs, bt, I, aq int32
	var ar, l, as, at, J, au, K, av, L, aw, N, ax, ay, bu, az, bv int32
	var bw, aA, aB, aC, bx, aD, by, bz, bA, bB, bC, bD, bE, aE, bF, bG int32
	var bH, bI, bJ, bK, bL, aF, bM, bN, aG, aH, O, bO, aI, aJ, bP, bQ int32
	var bR, bS, bT, bU, bV, aK, bW, bX, bY, bZ, b0, b1, b2, P, Q, R int32
	var S, T, b3, b4, b5, b6, b7, b8, e, b9, ca, cb int32
	var aL, z int64
	f = 0
	aM = m.G1
	if aM == 2 {
		goto c
	}
	i = l0
	g = l1
	c = l2
	U = f
	V = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
d:
	a1 = m.G1
	if a1 == 2 {
		goto e
	}
	q = f
f:
	a8 = m.G1
	if a8 == 0 {
		goto g
	}
	s = U
	t = V
	u = W
	v = X
	n = Y
	o = Z
	j = aa
h:
	bh = m.G1
	ag = 0
	if base.B2i32(bh == ag)|base.B2i32(q == ag) != 0 {
		goto i
	}
	p = v
j:
	bk = m.G1
	if bk != 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(bl)))
	if w&1 != 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w+12)))
	ah = bm
m:
	D = w
	ai = ah & 128
n:
	bn = m.G1
	if ai|bn == 0 {
		goto o
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	aA = g
	aB = D
	aC = n
s:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(q == 2) != 0 {
		goto t
	}
u:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	i = aR
	g = a0
	c = aS
	U = aT
	V = aU
	W = aV
	X = aX
	Y = aW
	Z = aY
	aa = aZ
	goto d
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = T
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = j
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 40
	m.StepsLeft = b
	return 0
e:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	q = a7
	goto f
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	A = 8
	ba = *(*int32)(unsafe.Add(a, uint32(a9+A)))
	ab = *(*int32)(unsafe.Add(a, uint32(ba+A)))
	ac = 16
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac)))
	aL = *(*int64)(unsafe.Add(a, uint32(ad+ac)))
	ae = base.I32_wrap_i64(aL)
	if ae&1 == 0 {
		goto w
	}
	B = base.I32_wrap_i64(int64(uint64(aL)>>40)) & 255
x:
	bc = *(*int32)(unsafe.Add(a, uint32(ab+A)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(bf)))
	if C&1 != 0 {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C+16)))
	r = bg
z:
	s = r
	t = B
	u = af
	v = bd - be<<2
	n = bc
	o = r + af
	j = B + r
	goto h
w:
	bb = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	B = bb
	goto x
y:
	r = int32(uint32(C)>>1) & 7
	goto z
i:
	m.StepsLeft = b - 1
	bi = Fn8918(m, i, c, n, v, j, o)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		P = g
		Q = s
		R = v
		S = n
		T = 0
		goto a
	}
	p = bi
	goto j
k:
	D = s
	ai = s
	goto n
l:
	ah = int32(uint32(w) >> 4)
	goto m
o:
	x = 4
	bo = *(*int32)(unsafe.Add(a, uint32(c+x)))
	y = 8
	aj = *(*int32)(unsafe.Add(a, uint32(bo+y)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+y)))
	bp = *(*int32)(unsafe.Add(a, uint32(ak+y)))
	al = 16
	am = *(*int32)(unsafe.Add(a, uint32(ak+al)))
	E = g + x
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+al)))
	F = 2
	G = an - ao<<(uint(F)%32)
	*(*int32)(unsafe.Add(a, uint32(E))) = G - x
	h = *(*int32)(unsafe.Add(a, uint32(i+y)))
	ap = 28
	H = h - ap
	k = G + o<<(uint(F)%32)
	bq = *(*int32)(unsafe.Add(a, uint32(am+x)))
	if uint32(H) <= uint32(k+bq<<(uint(F)%32)+ap) {
		aA = E
		aB = h
		aC = k
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	bs = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = u - t
	if I <= 0 {
		goto b
	}
	aq = I & 7
	if uint32(t-u) <= 4294967288 {
		goto A
	}
	au = 0
B:
	K = 2
	av = aq
	L = an + (au<<(uint(K)%32) + j<<(uint(K)%32) - ao<<(uint(K)%32))
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 2
	aw = av - 1
	if aw != 0 {
		av = aw
		L = L + 4
		goto C
	}
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	N = 8
	ax = k + N
	*(*int32)(unsafe.Add(a, uint32(ax))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(k+4))) = bs
	*(*int64)(unsafe.Add(a, uint32(h-N))) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = br + p<<2
	ay = 12
	*(*int32)(unsafe.Add(a, uint32(h-ay))) = ax
	*(*int32)(unsafe.Add(a, uint32(h-20))) = bp
	*(*int32)(unsafe.Add(a, uint32(h-24))) = k + ay
	*(*int32)(unsafe.Add(a, uint32(h-16))) = bt
	*(*int32)(unsafe.Add(a, uint32(i+N))) = H
	m.StepsLeft = b
	return 10
A:
	ar = 0
	l = G + j<<2
	as = ar
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l))) = z
	*(*int64)(unsafe.Add(a, uint32(l+24))) = z
	*(*int64)(unsafe.Add(a, uint32(l+16))) = z
	at = 8
	*(*int64)(unsafe.Add(a, uint32(l+at))) = z
	J = as - at
	if ar-I&2147483640 != J {
		l = l + 32
		as = J
		goto D
	}
	if aq == 0 {
		goto b
	}
	au = 0 - J
	goto B
p:
	m.StepsLeft = b - 1
	Fn8919(m, i, g, c, p, j, o)
	a = m.M
	b = m.StepsLeft
	az = 1
	bv = m.G1
	if bv == az {
		P = g
		Q = D
		R = p
		S = n
		T = az
		goto a
	}
	goto q
r:
	m.StepsLeft = b
	return 10
t:
	aD = 0
	by = m.G1
	if by == 2 {
		goto E
	}
	aE = aD
F:
	bF = m.G1
	if bF == 2 {
		goto G
	}
	aF = aD
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	O = aE
J:
	bO = m.G1
	aI = 0
	if base.B2i32(bO == aI)|base.B2i32(aF == aI) != 0 {
		goto K
	}
L:
	bQ = m.G1
	if bQ == 0 {
		goto M
	}
N:
	b1 = m.G1
	if b1 == 1 {
		P = aA
		Q = aB
		R = p
		S = aC
		T = 2
		goto a
	}
	goto u
E:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aE = bE
	goto F
O:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + aK
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = O
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + aK
	goto N
G:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aF = bL
	goto H
I:
	bN = m.G0
	aG = bN - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aH
	O = aH
	goto J
K:
	aJ = 1
	m.StepsLeft = b - 1
	Fn8597(m, O, aJ)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == aJ {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9105(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bw, bx, by, bz, bA, u, bB, bC, bD, bE, bF, bG, bH, c, C int32
	var aF, D, aG, E, g, bI, bJ, bK, bL, bM, bN, bO, e, bP, bQ, aH int32
	var x, F, bR, bS, aI, aJ, y, aj, G, bT, H, aK, ak, al, am, bU int32
	var aL, bV, bW, aM, I, bX, aN, bY, J, bZ, b0, d, U, b1, aO, V int32
	var W, b2, b3, b4, aP, X, h, r, b5, Y, b6, b7, b8, b9, ca, Z int32
	var cb, cc, cd, ce, s, z, K, aQ, cf, cg, ch, ci, cj, ck, cl, an int32
	var cm, A, cn, co, aR, aS, aT, aa, ab, cp, ao, aU, cq, aV, cr, cs int32
	var ct, aW, cu, aX, ac, ad, cv, cw, ap, cx, aY, cy, cz, aZ, a0, a1 int32
	var a2, cA, cB, cC, cD, cE, cF, ae, cG, cH, cI, a3, a4, cJ, v, cK int32
	var a5, aq, a6, ar, cL, cM, cN, f, cO, cP, cQ, cR, a7, a8, L, N int32
	var cS, af, a9, as, ba, at, O, cT, cU, cV, q, cW, bb, ag, cX, cY int32
	var bc, bd, be, bf, bg, cZ, bh, bi, bj, bk, bl, bm, bn, c0, B, P int32
	var Q, R, S, T, c1, c2, c3, bo, au, av, aw, ax, ay, c4, c5, ah int32
	var c6, c7, c8, bp, az, aA, aB, aC, aD, c9, da, ai, db, dc, dd, bq int32
	var br, bs, bt, bu, bv, de, df, aE, dg, dh, di, i, j, k, l, n int32
	var o, p, dj, dk, dl, dm, dn, do, w, dp, dq, dr int32
	t = 0
	bw = m.G1
	if bw == 2 {
		goto f
	}
	c = l0
	C = t
	aF = t
	D = t
	aG = t
	E = t
	g = t
g:
	bI = m.G1
	if bI == 2 {
		goto h
	}
	e = t
i:
	bP = m.G1
	if bP == 0 {
		goto j
	}
	x = aF
	F = aG
k:
	bR = m.G1
	if bR == 0 {
		goto l
	}
	y = C
	aj = x
	G = D
m:
	bT = m.G1
	if bT == 0 {
		goto n
	}
	al = aj
	am = E
o:
	bU = m.G1
	aL = 0
	if base.B2i32(bU == aL)|base.B2i32(e == aL) != 0 {
		goto p
	}
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
	aM = al
	I = am
s:
	bX = m.G1
	if bX == 0 {
		goto t
	}
	d = aM
	U = G
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	V = y
	W = U
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	X = V
	h = W
	r = I
y:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	v = g
A:
	cK = m.G1
	if cK == 0 {
		goto B
	}
	ar = X
C:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	f = ar
E:
	cO = m.G1
	if cO == 0 {
		goto F
	}
G:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
I:
	cR = m.G1
	if cR == 0 {
		bc = c
		bd = f
		be = h
		bf = r
		bg = v
		goto J
	}
	a7 = f
	a8 = h
	L = r
	N = v
K:
	cS = m.G1
	if cS == 0 {
		goto L
	}
	at = a7
	O = a8
M:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	q = at
O:
	cW = m.G1
	if cW == 0 {
		goto P
	}
	ag = c
Q:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	bc = ag
	bd = q
	be = O
	bf = L
	bg = N
J:
	cZ = m.G1
	if cZ == 0 {
		goto T
	}
	bi = bc
U:
	bj = bi
	bk = bd
	bl = be
	bm = bf
	bn = bg
V:
	c0 = m.G1
	if c0 == 0 {
		goto W
	}
	B = bj
	P = bk
	Q = d
	R = bl
	S = bm
	T = bn
b:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	c3 = m.G1
	if c3 == 0 {
		goto Z
	}
	bo = B
	au = P
	av = Q
	aw = R
	ax = S
	ay = T
aa:
	c4 = m.G1
	if c4 == 0 {
		goto ab
	}
	ah = bo
ac:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	c8 = m.G1
	if c8 == 0 {
		goto af
	}
	bp = ah
	az = au
	aA = av
	aB = aw
	aC = ax
	aD = ay
ag:
	c9 = m.G1
	if c9 == 0 {
		goto ah
	}
	ai = bp
ai:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
ak:
	dd = m.G1
	if dd == 0 {
		goto al
	}
	bq = ai
	br = az
	bs = aA
	bt = aB
	bu = aC
	bv = aD
am:
	de = m.G1
	if de == 0 {
		goto an
	}
	aE = bq
ao:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 9) != 0 {
		goto ap
	}
aq:
	di = m.G1
	if di == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 28
	bA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bB
	C = bH
	aF = bC
	D = bD
	aG = bE
	E = bF
	g = bG
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = p
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = o
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 28
	m.StepsLeft = b
	return 0
h:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	e = bO
	goto i
j:
	bQ = m.G0
	aH = bQ - 16
	m.G0 = aH
	x = base.B2i32(c == 0)
	F = aH
	goto k
l:
	if x != 0 {
		B = c
		P = C
		Q = x
		R = D
		S = E
		T = g
		goto b
	}
	if c&3 != 0 {
		B = c
		P = C
		Q = x
		R = D
		S = E
		T = g
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS&31 != 12 {
		B = c
		P = C
		Q = x
		R = D
		S = E
		T = g
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aJ = aI & -2
	y = aI
	aj = aJ
	G = aJ
	goto m
n:
	H = aj
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = base.B2i32(H == 18091472)
	if H == 18091472 {
		aM = H
		I = aK
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ak != 0 {
		H = ak
		goto as
	}
	al = ak
	am = aK
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, G, 18091472)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		i = c
		j = y
		k = al
		l = G
		n = am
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
	aN = c + 20
	if y&1 == 0 {
		goto at
	}
	J = aN
au:
	bZ = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if bZ != 0 {
		bo = c
		au = y
		av = J
		aw = G
		ax = I
		ay = g
		goto aa
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	d = J
	U = b0
	goto u
at:
	bY = *(*int32)(unsafe.Add(a, uint32(aN)))
	J = bY
	goto au
v:
	if U != 0 {
		bj = c
		bk = y
		bl = U
		bm = I
		bn = g
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = aO
	W = base.B2i32(aO == 0)
	goto w
x:
	if W != 0 {
		a7 = V
		a8 = W
		L = I
		N = g
		goto K
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aP
	X = b3
	h = b4
	r = aP
	goto y
z:
	Y = 0
	b6 = m.G1
	if b6 == 2 {
		goto av
	}
	s = X
	z = 18089328
	K = Y
	aQ = Y
aw:
	cf = m.G1
	if cf == 2 {
		goto ax
	}
	an = Y
ay:
	cm = m.G1
	if cm != 0 {
		goto az
	}
	A = base.B2i32(s == 0)
aA:
	cn = m.G1
	if cn == 0 {
		goto aB
	}
	aT = Y
	aa = K
	ab = A
aC:
	cp = m.G1
	if cp == 0 {
		goto aD
	}
aE:
	cq = m.G1
	aV = 0
	if base.B2i32(cq == aV)|base.B2i32(an == aV) != 0 {
		goto aF
	}
aG:
	cs = m.G1
	if cs == 0 {
		goto aH
	}
aI:
	ct = m.G1
	if ct == 0 {
		goto aJ
	}
	ac = aa
	ad = ab
c:
	cv = m.G1
	if cv == 0 {
		goto aK
	}
	ap = z
aL:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(an == 1) != 0 {
		goto aM
	}
aN:
	cz = m.G1
	if cz == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a4 = 1
	cJ = m.G1
	if cJ == a4 {
		i = c
		j = X
		k = d
		l = h
		n = r
		o = g
		p = a4
		goto a
	}
	v = a3
	goto A
av:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	cc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	s = cb
	z = cc
	K = ce
	aQ = cd
	goto aw
e:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = a2
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = a0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	a3 = 0
	goto d
ax:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	an = cl
	goto ay
az:
	A = aQ
	goto aA
aB:
	if A != 0 {
		ac = K
		ad = A
		goto c
	}
	if s&3 != 0 {
		ac = K
		ad = A
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if co&31 != 12 {
		ac = K
		ad = A
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s+16)))
	aS = aR & -2
	aT = aS
	aa = aR
	ab = aS
	goto aC
aD:
	ao = aT
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == ao {
		goto aI
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ao+52)))
	if aU != 0 {
		ao = aU
		goto aP
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4019(m, ab, z)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aZ = z
		a0 = aa
		a1 = ab
		a2 = 0
		goto e
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aW = s + 20
	if aa&1 != 0 {
		goto aQ
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cu
aR:
	a3 = aX
	goto d
aQ:
	aX = aW
	goto aR
aK:
	cw = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = cw
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4020(m, s, ap)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cy = m.G1
	if cy == aY {
		aZ = ap
		a0 = ac
		a1 = ad
		a2 = aY
		goto e
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a5 = base.B2i32(uint32(h) < 2097152)
	if a5 == 0 {
		goto aS
	}
	a6 = a5
aT:
	ar = a6
	goto C
aS:
	aq = h & 2097151
	if aq != 0 {
		bp = c
		az = aq
		aA = d
		aB = h
		aC = r
		aD = v
		goto ag
	}
	a6 = aq
	goto aT
D:
	m.StepsLeft = b - 1
	cM = Fn4592(m, 28)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		i = c
		j = ar
		k = d
		l = h
		n = r
		o = v
		p = 2
		goto a
	}
	f = cM
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4932
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	goto G
H:
	m.StepsLeft = b - 1
	Fn9099(m, r, f)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		i = c
		j = f
		k = d
		l = h
		n = r
		o = v
		p = 3
		goto a
	}
	goto I
L:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = base.B2i32(uint32(af) < 2097152)
	if a9 == 0 {
		goto aU
	}
	ba = a9
aV:
	at = ba
	O = af
	goto M
aU:
	as = af & 2097151
	if as != 0 {
		bq = c
		br = as
		bs = d
		bt = af
		bu = L
		bv = N
		goto am
	}
	ba = as
	goto aV
N:
	m.StepsLeft = b - 1
	cU = Fn4592(m, 28)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = c
		j = at
		k = d
		l = O
		n = L
		o = N
		p = 4
		goto a
	}
	q = cU
	goto O
P:
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4932
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(q))) = 5
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bb
	ag = bb
	goto Q
R:
	m.StepsLeft = b - 1
	Fn9099(m, ag, q)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		i = ag
		j = q
		k = d
		l = O
		n = L
		o = N
		p = 5
		goto a
	}
	goto S
T:
	bh = d + 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = 1
	bi = bh
	goto U
W:
	m.G0 = F + 16
	m.StepsLeft = b
	return 10
X:
	m.StepsLeft = b - 1
	Fn4020(m, B, 16789107)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = B
		j = P
		k = Q
		l = R
		n = S
		o = T
		p = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	c5 = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = c5
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3993(m, ah, 16789165, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		i = ah
		j = au
		k = av
		l = aw
		n = ax
		o = ay
		p = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	da = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = da
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3993(m, ai, 16953213, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		i = ai
		j = az
		k = aA
		l = aB
		n = aC
		o = aD
		p = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	df = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = df
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3993(m, aE, 16953213, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		i = aE
		j = br
		k = bs
		l = bt
		n = bu
		o = bv
		p = 9
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aX, aY, aZ, a0, a1, h, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, e, i, w, B, I, f, am, an, ac, ad, bc, bd, be, bf, bg int32
	var bh, bi, g, bj, ao, O, P, bk, bl, ap, aq, bm, bn, ar, bo, bp int32
	var bq, Q, j, R, C, d, br, as, ae, bs, at, bt, bu, bv, A, D int32
	var bw, au, bx, by, bz, bA, bB, S, bC, av, bD, aw, bE, bF, ax, ay int32
	var T, k, U, bG, V, bH, az, x, E, J, aA, aB, bI, aC, aD, bJ int32
	var W, F, K, bK, bL, bM, bN, bO, bP, af, bQ, bR, bS, ag, ah, ai int32
	var bT, bU, bV, bW, bX, bY, bZ, aE, b0, b1, X, b2, aF, b3, b4, aG int32
	var b5, b6, b7, b8, b9, ca, cb, aj, cc, cd, ce, aH, cf, L, cg, ak int32
	var aI, N, y, z, c, l, ch, ci, Y, aJ, cj, ck, cl, Z, cm, cn int32
	var co, cp, aa, aK, cq, cr, cs, ct, cu, ab, cv, cw, cx, cy, cz, cA int32
	var aL, aM, aN, aO, aP, aQ, aR, cB, aS, cC, cD, cE, cF, cG, cH, cI int32
	var aT, cJ, cK, cL, cM, cN, cO, cP, aU, cQ, cR, G, al, cS, aV, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, aW, c1, c2, c3, c4, c5, c6, c7, n int32
	var o, p, q, r, s, t, u, c8, c9, da, db, dc, dd, v, de, df int32
	var dg int32
	_ = cT
	H = 0
	aX = m.G1
	if aX == 2 {
		goto e
	}
	e = l0
	i = l1
	w = l2
	B = l3
	I = l4
	f = l5
	am = H
	an = H
	ac = H
	ad = H
f:
	bc = m.G1
	if bc == 2 {
		goto g
	}
	g = H
h:
	bj = m.G1
	if bj == 0 {
		goto i
	}
	O = am
	P = an
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	Q = B
	j = O
	R = P
	C = ac
	d = ad
l:
	br = m.G1
	if Q != 0 {
		goto m
	}
	as = 1
n:
	ae = 0
	bs = m.G1
	if base.B2i32(bs == ae)|base.B2i32(g == ae) != 0 {
		goto o
	}
	at = ae
p:
	if at != 0 {
		goto q
	}
r:
	bu = m.G1
	if bu == 0 {
		goto s
	}
	A = Q
	D = R
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	bA = m.G1
	if bA == 0 {
		goto y
	}
	S = w
z:
	bC = m.G1
	if S != 0 {
		goto A
	}
	av = 1
B:
	if av != 0 {
		goto C
	}
D:
	bF = m.G1
	if bF == 0 {
		goto E
	}
	T = S
	k = D
	U = C
F:
	bG = m.G1
	if bG == 0 {
		goto G
	}
	az = T
	x = A
	E = f
H:
	J = az
	aA = j
	aB = U
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto J
	}
	W = J
	F = aA
	K = aB
K:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	L = W
M:
	cg = m.G1
	if cg == 0 {
		goto N
	}
	aI = L
O:
	N = aI
	y = x
	z = E
	c = F
	l = K
b:
	ch = m.G1
	ci = m.G1
	if ci != 0 {
		goto P
	}
	Y = base.B2i32(uint32(I) < 30)
Q:
	if Y != 0 {
		goto R
	}
	aJ = 1
S:
	if aJ != 0 {
		goto T
	}
U:
	cl = m.G1
	if cl != 0 {
		goto V
	}
	Z = c - k
W:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
Y:
	co = m.G1
	cp = m.G1
	if cp != 0 {
		goto Z
	}
	aa = base.B2i32(l == 0)
aa:
	if aa != 0 {
		goto ab
	}
	aK = 1
ac:
	if aK != 0 {
		goto ad
	}
ae:
	ct = m.G1
	if ct == 0 {
		goto af
	}
	ab = aa
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
ai:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
c:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
	aL = ab
	aM = y
	aN = z
	aO = c
	aP = k
	aQ = l
	aR = d
al:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 9) != 0 {
		goto am
	}
an:
	c7 = m.G1
	if c7 == 0 {
		goto ao
	}
	m.StepsLeft = b
	return
e:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 40
	a1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = a2
	i = bb
	w = a3
	B = a4
	I = a5
	f = a6
	am = a7
	an = a8
	ac = a9
	ad = ba
	goto f
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = u
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = t
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 40
	m.StepsLeft = b
	return
g:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	g = bi
	goto h
i:
	ao = *(*int32)(unsafe.Add(a, uint32(e+380)))
	O = ao
	P = base.B2i32(uint32(ao) <= uint32(B))
	goto j
k:
	if P != 0 {
		aL = w
		aM = B
		aN = f
		aO = O
		aP = P
		aQ = ac
		aR = ad
		goto al
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e+388)))
	ap = bl + B<<2
	aq = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if uint32(O-1) <= uint32(B) {
		goto ap
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	ar = aq + bn
aq:
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	bp = *(*int32)(unsafe.Add(a, uint32(e+452)))
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = base.B2i32(uint32(bq) < 2)
	j = ar
	R = aq
	C = bo
	d = bp + B
	goto l
ap:
	bm = *(*int32)(unsafe.Add(a, uint32(e+176)))
	ar = bm
	goto aq
m:
	as = br
	goto n
o:
	at = as
	goto p
q:
	m.StepsLeft = b - 1
	Fn9192(m, i, 16848635, 4)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		n = w
		o = Q
		p = f
		q = j
		r = R
		s = C
		t = d
		u = 0
		goto a
	}
	goto r
s:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	A = R + C
	D = bv
	goto t
u:
	m.StepsLeft = b - 1
	Fn9197(m, i, d, D)
	a = m.M
	b = m.StepsLeft
	au = 1
	bx = m.G1
	if bx == au {
		n = w
		o = A
		p = f
		q = j
		r = D
		s = C
		t = d
		u = au
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn9192(m, i, 16987055, 3)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		n = w
		o = A
		p = f
		q = j
		r = D
		s = C
		t = d
		u = 2
		goto a
	}
	goto x
y:
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(uint32(bB) < 2)
	goto z
A:
	av = bC
	goto B
C:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 3) != 0 {
		goto ar
	}
as:
	goto D
ar:
	aw = 3
	m.StepsLeft = b - 1
	Fn9192(m, i, 16848627, aw)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		n = S
		o = A
		p = f
		q = j
		r = D
		s = C
		t = d
		u = aw
		goto a
	}
	goto as
E:
	ax = 0
	if 29 < uint32(I) {
		goto at
	}
	ay = ax
au:
	T = base.B2i32(f == 0)
	k = A + ay
	U = ax
	goto F
at:
	ay = I
	goto au
G:
	if T != 0 {
		N = T
		y = A
		z = f
		c = j
		l = U
		goto b
	}
	V = A + f
	bH = base.B2i32(j-V < 30)
	if j-V < 30 {
		N = bH
		y = V
		z = f
		c = j
		l = U
		goto b
	}
	az = k
	x = V + 30
	E = e + 176
	goto H
J:
	aC = 1
	aD = base.B2i32(uint32(J) < uint32(x))
	if aD != 0 {
		bJ = *(*int32)(unsafe.Add(a, uint32(E)))
		W = bJ - J
		F = J
		K = aC
		goto K
	}
	N = aD
	y = x
	z = E
	c = x
	l = aC
	goto b
L:
	bL = m.G1
	if bL == 2 {
		goto av
	}
	ag = e
	ah = F
	ai = W
aw:
	bT = m.G1
	if bT == 2 {
		goto ax
	}
	aE = 0
ay:
	b0 = m.G1
	if b0 == 0 {
		goto az
	}
	X = ag
aA:
	b2 = m.G1
	aF = 0
	if base.B2i32(b2 == aF)|base.B2i32(aE == aF) != 0 {
		goto aB
	}
	aG = X
aC:
	b5 = m.G1
	if b5 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cf = m.G1
	if cf == 1 {
		n = W
		o = x
		p = E
		q = F
		r = k
		s = K
		t = d
		u = 4
		goto a
	}
	L = aH
	goto M
av:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(af)))
	bR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = bQ
	ah = bR
	ai = bS
	goto aw
aE:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = X
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aH = 0
	goto d
ax:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aE = bZ
	goto ay
az:
	b1 = *(*int32)(unsafe.Add(a, uint32(ag+336)))
	X = b1
	goto aA
aB:
	m.StepsLeft = b - 1
	b3 = Fn9237(m, X, ah, ai)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto aE
	}
	aG = b3
	goto aC
aD:
	aH = aG
	goto d
N:
	if L == 0 {
		goto aF
	}
	ak = L + F
	if uint32(ak) <= uint32(x) {
		J = ak
		aA = F
		aB = K
		goto I
	}
	aI = ak
	goto O
aF:
	N = L
	y = x
	z = E
	c = x
	l = K
	goto b
P:
	Y = N
	goto Q
R:
	aJ = ch
	goto S
T:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 5) != 0 {
		goto aG
	}
aH:
	goto U
aG:
	m.StepsLeft = b - 1
	Fn9192(m, i, 16994001, 4)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		n = Y
		o = y
		p = z
		q = c
		r = k
		s = l
		t = d
		u = 5
		goto a
	}
	goto aH
V:
	Z = Y
	goto W
X:
	m.StepsLeft = b - 1
	Fn9192(m, i, k, Z)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		n = Z
		o = y
		p = z
		q = c
		r = k
		s = l
		t = d
		u = 6
		goto a
	}
	goto Y
Z:
	aa = Z
	goto aa
ab:
	aK = co
	goto ac
ad:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 7) != 0 {
		goto aI
	}
aJ:
	cs = m.G1
	if cs == 0 {
		goto aK
	}
	goto ae
aI:
	m.StepsLeft = b - 1
	Fn9192(m, i, 17009852, 5)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		n = aa
		o = y
		p = z
		q = c
		r = k
		s = l
		t = d
		u = 7
		goto a
	}
	goto aJ
aK:
	m.StepsLeft = b
	return
af:
	cu = *(*int32)(unsafe.Add(a, uint32(e+176)))
	ab = base.B2i32(c != cu)
	goto ag
ah:
	if ab != 0 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if uint32(c) <= uint32(cw) {
		goto c
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	if cx == 10 {
		goto c
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn9198(m, i, 10)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		n = ab
		o = y
		p = z
		q = c
		r = k
		s = l
		t = d
		u = 8
		goto a
	}
	goto c
ak:
	m.StepsLeft = b
	return
am:
	aS = 0
	cC = m.G1
	if cC == 2 {
		goto aL
	}
	aT = aS
aM:
	cJ = m.G1
	if cJ == 2 {
		goto aN
	}
	aU = aS
aO:
	cQ = m.G1
	if cQ == 0 {
		goto aP
	}
	al = aT
aQ:
	cS = m.G1
	aV = 0
	if base.B2i32(cS == aV)|base.B2i32(aU == aV) != 0 {
		goto aR
	}
aS:
	cV = m.G1
	if cV == 0 {
		goto aT
	}
aU:
	c6 = m.G1
	if c6 == 1 {
		n = aL
		o = aM
		p = aN
		q = aO
		r = aP
		s = aQ
		t = aR
		u = 9
		goto a
	}
	goto an
aL:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aT = cI
	goto aM
aV:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + aW
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = al
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + aW
	goto aU
aN:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aU = cP
	goto aO
aP:
	cR = m.G0
	G = cR - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 226
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 16876420
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 16908568
	*(*int32)(unsafe.Add(a, uint32(G))) = 16864347
	al = G
	goto aQ
aR:
	m.StepsLeft = b - 1
	cT = Fn9809(m, 18694048, 17011899, al)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aV
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var u, bp, bq, br, bs, bt, e, bu, bv, bw, bx, by, bz, bA, bB, k int32
	var g, v, w, aO, ah, aP, x, bC, bD, bE, bF, bG, bH, bI, N, bJ int32
	var aQ, p, y, bK, ai, aR, bL, aS, aj, ak, bM, h, z, O, P, bN int32
	var bO, Q, q, al, A, aT, aU, aV, aW, aX, aY, aZ, a0, R, S, T int32
	var U, V, bP, a1, a2, bQ, bR, am, bS, a3, i, an, r, B, ao, bT int32
	var bU, W, X, C, bV, a4, a5, a6, a7, a8, D, E, F, G, H, I int32
	var bW, a9, ba, bb, s, J, ap, aq, bc, Y, bX, bd, bY, Z, b, c int32
	var bZ, b0, b1, K, aa, be, l, b2, ar, as, at, au, av, aw, b3, b4 int32
	var bf, b5, ax, b6, ab, j, bg, bh, b7, b8, n, ac, b9, t, ay, ca int32
	var bi, ad, cb, bj, az, bk, cc, cd, ce, bl, ae, cf, o, cg, ch, bm int32
	var aA, aB, aC, aD, aE, aF, aG, aH, ci, cj, ck, cl, cm, cn, f, co int32
	var cp, cq int32
	var bn, cr, cs, aI, aJ, bo, ct, af, ag, L, aK, aL, aM, aN int64
	u = 0
	bn = 0
	bp = m.G1
	if bp == 2 {
		goto h
	}
	k = l0
	g = l1
	v = l2
	w = l3
	aO = u
	ah = u
	aP = u
	x = u
	aI = bn
	aJ = bn
i:
	bC = m.G1
	if bC == 2 {
		goto j
	}
	N = u
k:
	bJ = m.G1
	if bJ == 0 {
		goto l
	}
	p = aO
	y = aP
m:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	h = v
	z = p
	O = ah
	P = y
	ag = aI
	L = aJ
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	R = h
	S = w
	T = z
	U = O
	V = P
q:
	bP = m.G1
	a1 = 0
	if base.B2i32(bP == a1)|base.B2i32(N == a1) != 0 {
		goto r
	}
	am = k
s:
	bS = m.G1
	if bS == 0 {
		D = am
		E = R
		F = S
		G = T
		H = U
		I = V
		goto b
	}
	a3 = am
	i = R
	an = S
	r = T
	B = U
	ao = V
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	a5 = a3
	a6 = i
	a7 = an
	a8 = ao
v:
	D = a5
	E = a6
	F = a7
	G = r
	H = B
	I = a8
b:
	bW = m.G1
	if bW == 0 {
		goto w
	}
	s = D
	J = E
	ap = F
	aq = G
	bc = H
	Y = I
	aK = ag
	aL = L
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	Z = ap
	b = aq
	c = bc
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	au = Z
	av = Y
	aw = x
B:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(N == 1) != 0 {
		goto C
	}
	ax = s
D:
	b6 = m.G1
	if b6 == 0 {
		o = ax
		goto a
	}
	ab = ax
	j = au
	bg = av
	bh = aw
E:
	b7 = m.G1
	if b7 == 0 {
		goto F
	}
	n = bg
	ac = bh
G:
	b9 = m.G1
	if b9 == 0 {
		goto H
	}
	bk = ac
I:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(N == 2) != 0 {
		goto J
	}
	bl = ab
K:
	ae = bl
L:
	cf = m.G1
	if cf == 0 {
		goto M
	}
N:
	o = ae
a:
	cg = m.G1
	if cg == 0 {
		goto O
	}
P:
	m.StepsLeft = d
	return
h:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 48
	bt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	by = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cr = *(*int64)(unsafe.Add(a, uint32(e)+32))
	cs = *(*int64)(unsafe.Add(a, uint32(e)+40))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = bu
	g = bB
	v = bv
	w = bw
	aO = bx
	ah = by
	aP = bz
	x = bA
	aI = cr
	aJ = cs
	goto i
c:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aH
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aG
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aN
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 48
	m.StepsLeft = d
	return
j:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	N = bI
	goto k
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	p = aQ
	y = base.B2i32(2 < uint32(aQ))
	goto m
n:
	if y != 0 {
		s = k
		J = v
		ap = w
		aq = p
		bc = ah
		Y = y
		aK = aI
		aL = aJ
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bo = 0
	if p == 0 {
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	bL = base.B2i32(p != 2)
	if p != 2 {
		aj = aR
		ak = bL
		af = bo
		goto f
	}
	aS = ai + 4
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(aS))))
	aj = aR
	ak = aS
	af = ct << 32
f:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	h = bM
	z = w << 2
	O = ai
	P = ak
	ag = af
	L = base.I64_extend_i32_u(aj) | af
	goto o
Q:
	aj = 0
	ak = y
	af = bo
	goto f
p:
	if z != 0 {
		a3 = k
		i = h
		an = w
		r = z
		B = O
		ao = P
		goto t
	}
	bO = base.B2i32(h == 0)
	if h == 0 {
		aW = h
		aX = bO
		aY = z
		aZ = O
		a0 = P
		goto g
	}
	Q = h + 8
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	al = -12 - (q + h)
	A = al & 3
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aU = base.B2i32(uint32(aT-q) < uint32(A))
	if uint32(aT-q) < uint32(A) {
		aW = aU
		aX = Q
		aY = q
		aZ = A
		a0 = al
		goto g
	}
	aV = q + A
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV
	D = aV
	E = aU
	F = Q
	G = q
	H = A
	I = al
	goto b
g:
	R = aW
	S = aX
	T = aY
	U = aZ
	V = a0
	goto q
r:
	a2 = 0
	m.StepsLeft = d - 1
	bQ = Fn9182(m, k, a2, 4)
	a = m.M
	d = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aA = k
		aB = R
		aC = S
		aD = T
		aE = U
		aF = V
		aG = x
		aM = ag
		aN = L
		aH = a2
		goto c
	}
	am = bQ
	goto s
u:
	bU = base.B2i32(i == 0)
	if i == 0 {
		D = bU
		E = i
		F = an
		G = r
		H = B
		I = ao
		goto b
	}
	W = r + B
	X = i + 8
	C = *(*int32)(unsafe.Add(a, uint32(X)))
	bV = base.B2i32(W != C+i+12)
	if W != C+i+12 {
		D = X
		E = bV
		F = C
		G = r
		H = B
		I = W
		goto b
	}
	a4 = C - r
	*(*int32)(unsafe.Add(a, uint32(X))) = a4
	a5 = X
	a6 = a4
	a7 = C
	a8 = W
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a9
	if ag == 0 {
		goto R
	}
	ba = 2
S:
	if L == 0 {
		goto T
	}
	bb = ba
U:
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	m.StepsLeft = d
	return
R:
	ba = 1
	goto S
T:
	bb = a9
	goto U
y:
	bd = 2
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = ap << (uint(bd) % 32)
	b = bY
	c = aq << (uint(bd) % 32)
	goto z
A:
	if Z != 0 {
		ab = s
		j = Z
		bg = Y
		bh = x
		goto E
	}
	b0 = base.B2i32(b == 0)
	if b == 0 {
		ar = b0
		as = Y
		at = x
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	K = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aa = b1 - K
	be = b + K
	l = (-12 - be) & 3
	if uint32(aa) < uint32(l) {
		ar = l
		as = K
		at = aa
		goto d
	}
	b2 = base.B2i32(uint32(aa-l) < uint32(c))
	if uint32(aa-l) < uint32(c) {
		ar = l
		as = K
		at = b2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c + K + l
	o = l + (be + 12)
	goto a
d:
	au = ar
	av = as
	aw = at
	goto B
C:
	m.StepsLeft = d - 1
	b4 = Fn9182(m, s, c, 4)
	a = m.M
	d = m.StepsLeft
	bf = 1
	b5 = m.G1
	if b5 == bf {
		aA = s
		aB = J
		aC = au
		aD = b
		aE = c
		aF = av
		aG = aw
		aM = aK
		aN = aL
		aH = bf
		goto c
	}
	ax = b4
	goto D
F:
	b8 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	n = b8
	ac = base.B2i32(b == 0)
	goto G
H:
	if ac == 0 {
		goto V
	}
	if uint32(j) < uint32(c) {
		az = ac
		goto e
	}
	o = n
	goto a
e:
	bk = az
	goto I
W:
	ad = (0 - ay) & 3
	cb = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bj = cb - t
	if uint32(bj) < uint32(ad) {
		az = t
		goto e
	}
	if uint32(bj-ad) < uint32(c) {
		az = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = ad + (c + t)
	ae = ad + ay
	goto L
V:
	t = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ay = t + b + 12
	if ay != j+n {
		goto X
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bi = t - j
	if !(uint32(ca-bi) < uint32(c)) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = bi + c
		o = n
		goto a
	}
X:
	if uint32(j) < uint32(c) {
		goto W
	}
	o = n
	goto a
J:
	m.StepsLeft = d - 1
	cd = Fn9182(m, ab, c, 4)
	a = m.M
	d = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aA = ab
		aB = J
		aC = j
		aD = b
		aE = c
		aF = n
		aG = bk
		aM = aK
		aN = aL
		aH = 2
		goto c
	}
	bl = cd
	goto K
M:
	if j == 0 {
		o = ae
		goto a
	}
	base.MemoryCopy(m, ae, n, j)
	goto N
O:
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	goto P
}
func Fn9404(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, bo, bp, bq, br, bs, f, bt, bu, bv, bw, bx, by, bz, b, W int32
	var ax, X, Y, ay, Z, bA, bB, bC, bD, bE, bF, bG, g, bH, az, aA int32
	var G, aa, d, bI, aB, bJ, aC, x, y, z, A, H, bK, aD, bL, bM int32
	var aE, aF, ab, ac, ad, bN, ae, aG, bO, aH, bP, aI, I, J, K, L int32
	var af, bQ, aJ, bR, ag, B, C, D, n, bS, bT, N, bU, ah, bV, bW int32
	var bX, E, e, h, ai, bY, bZ, b0, b1, O, aj, b2, aK, ak, b3, b4 int32
	var aL, aM, b5, aN, aO, aP, aQ, aR, b6, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, P, Q, b7, b8, b9, a1, al, R, am, ca, a2, cb, an, cc int32
	var ao, a3, cd, a4, ce, S, T, ap, cf, F, cg, ch, ci, cj, ck, o int32
	var cl, cm, cn, co, cp, cq, U, aq, ar, as, a5, at, cr, cs, ct, cu int32
	var cv, cw, cx, a6, cy, a7, i, a8, cz, cA, au, a9, ba, V, cB, bb int32
	var cC, cD, bc, j, cE, cF, cG, cH, cI, cJ, cK, cL, p, cM, cN, cO int32
	var bd, cP, av, cQ, be, bf, bg, bh, bi, cR, bj, cS, cT, cU, cV, cW int32
	var cX, cY, bk, cZ, c0, c1, c2, c3, c4, c5, bl, c6, c7, q, aw, c8 int32
	var bm, c9, da, db, dc, dd, de, df, dg, bn, dh, di, dj, dk, dl, dm int32
	var dn, r, s, t, u, v, w, do, dp, dq, dr, ds, dt, k, du, dv int32
	var dw int32
	var dx, dy int64
	_ = c9
	l = 0
	bo = m.G1
	if bo == 2 {
		goto g
	}
	b = l0
	W = l1
	ax = l
	X = l
	Y = l
	ay = l
	Z = l
h:
	bA = m.G1
	if bA == 2 {
		goto i
	}
	g = l
j:
	bH = m.G1
	if bH == 0 {
		goto k
	}
	G = W
	aa = ax
	d = ay
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	x = G
	y = aa
	z = X
	A = Y
	H = Z
n:
	bK = m.G1
	aD = 0
	if base.B2i32(bK == aD)|base.B2i32(g == aD) != 0 {
		goto o
	}
p:
	bM = m.G1
	if bM == 0 {
		ag = x
		B = y
		C = z
		D = A
		n = H
		goto b
	}
	aE = x
	aF = y
	ab = z
	ac = A
	ad = H
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	I = aE
	J = aF
	K = ab
	L = ac
	af = ad
s:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	ag = I
	B = J
	C = K
	D = L
	n = af
b:
	bS = m.G1
	if bS == 0 {
		goto v
	}
	N = ag
w:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	E = N
	e = B
	h = C
y:
	ai = D
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
B:
	b0 = m.G1
	if b0 == 0 {
		goto C
	}
	aj = ai
D:
	b2 = m.G1
	if b2 == 0 {
		goto E
	}
	ak = E
F:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
H:
	aL = ak
	aM = aj
I:
	b5 = m.G1
	if b5 == 0 {
		goto J
	}
	aO = aL
	aP = e
	aQ = h
	aR = aM
K:
	b6 = m.G1
	if b6 != 0 {
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+192)))
	aT = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aU = aS
	aV = aT
	aW = aS - aT
	aX = 0
M:
	aY = aU
	aZ = aV
	a0 = aQ
	P = aW
	Q = aX
N:
	b7 = m.G1
	if b7 == 0 {
		goto O
	}
	S = aY
	T = aZ
	ap = a0
P:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	av = S
R:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
	be = av
	bf = T
	bg = ap
	bh = Q
	bi = P
T:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
V:
	dn = m.G1
	if dn == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 28
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	by = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bt
	W = bz
	ax = bu
	X = bv
	Y = bw
	ay = bx
	Z = by
	goto h
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = w
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = v
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 28
	m.StepsLeft = c
	return 0
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	g = bG
	goto j
k:
	az = m.G0
	aA = az - 16
	m.G0 = aA
	G = base.B2i32(uint32(W) < 10000)
	aa = az
	d = aA
	goto l
m:
	if G != 0 {
		aE = G
		aF = aa
		ab = X
		ac = Y
		ad = Z
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+200)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aC = *(*int32)(unsafe.Add(a, uint32(b+204)))
	x = aC - aB
	y = b + 4
	z = b + 276
	A = aB - bJ
	H = aC
	goto n
o:
	m.StepsLeft = c - 1
	Fn9227(m, y, z, A, x, 193)
	a = m.M
	c = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		r = x
		s = y
		t = z
		u = A
		v = H
		w = 0
		goto a
	}
	goto p
r:
	ae = b + 490
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aG != 0 {
		ag = ae
		B = aG
		C = ab
		D = ac
		n = ad
		goto b
	}
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bO)
	aH = *(*int32)(unsafe.Add(a, uint32(b+200)))
	bP = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+204)))
	I = aI - aH
	J = b + 4
	K = b + 276
	L = aH - bP
	af = aI
	goto s
t:
	m.StepsLeft = c - 1
	Fn9227(m, J, K, L, I, 265)
	a = m.M
	c = m.StepsLeft
	aJ = 1
	bR = m.G1
	if bR == aJ {
		r = I
		s = J
		t = K
		u = L
		v = af
		w = aJ
		goto a
	}
	goto u
v:
	bT = *(*int32)(unsafe.Add(a, uint32(b+196)))
	N = base.B2i32(bT != 68)
	goto w
x:
	if N != 0 {
		aO = N
		aP = B
		aQ = C
		aR = D
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+112)))
	bV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bV != 3 {
		be = ah
		bf = B
		bg = C
		bh = D
		bi = n
		goto T
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+204)))
	bX = *(*int32)(unsafe.Add(a, uint32(b+200)))
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = 39
	E = b + 196
	e = bX
	h = bW
	goto y
A:
	m.StepsLeft = c - 1
	Fn9371(m, b)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		r = E
		s = e
		t = h
		u = ai
		v = n
		w = 2
		goto a
	}
	goto B
C:
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	O = b1 - 1
	switch O {
	case 0:
		aL = E
		aM = O
		goto I
	default:
		ai = O
		goto z
	case 4:
		aj = O
		goto D
	}
E:
	aK = b + 44
	*(*int32)(unsafe.Add(a, uint32(aK))) = 2
	ak = aK
	goto F
G:
	m.StepsLeft = c - 1
	Fn9371(m, b)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		r = ak
		s = e
		t = h
		u = aj
		v = n
		w = 3
		goto a
	}
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = h
	*(*int32)(unsafe.Add(a, uint32(b+188))) = e
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 68
	aN = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aY = aN
	aZ = e
	a0 = h
	P = e - aN
	Q = h - e
	goto N
L:
	aU = aO
	aV = aP
	aW = n
	aX = aR
	goto M
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(b+316)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b+320)))
	a1 = b8 + b9<<3
	al = *(*int32)(unsafe.Add(a, uint32(a1)))
	if al == 0 {
		ao = al
		goto c
	}
	R = a1 + 5
	am = al
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ca != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+196)))
	if 31 < uint32(a2) {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[74])))
	if int32(uint32(cb)>>(uint(a2)%32))&1 != 0 {
		goto Y
	}
d:
	an = *(*int32)(unsafe.Add(a, uint32(R-13)))
	if an != 0 {
		R = R - 8
		am = an
		goto X
	}
	ao = an
c:
	a3 = b + 28
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cd + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	dx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = dx
	S = a4
	T = ce
	ap = ao
	goto P
Y:
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(b+483))) = uint8(cc)
	ao = am
	goto c
Q:
	F = 0
	cg = m.G1
	if cg == 2 {
		goto Z
	}
	U = T
	aq = S
	ar = d
	as = F
	a5 = F
	at = F
aa:
	cr = m.G1
	if cr == 2 {
		goto ab
	}
	a6 = F
ac:
	cy = m.G1
	if cy == 0 {
		goto ad
	}
	i = a5
	a8 = F
ae:
	cz = m.G1
	if cz == 0 {
		goto af
	}
ag:
	cB = m.G1
	bb = 0
	if base.B2i32(cB == bb)|base.B2i32(a6 == bb) != 0 {
		goto ah
	}
	bc = i
ai:
	j = bc
aj:
	cE = m.G1
	if cE == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		r = S
		s = T
		t = ap
		u = Q
		v = P
		w = 4
		goto a
	}
	av = bd
	goto R
Z:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 24
	ck = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	co = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	U = cl
	aq = cq
	ar = cn
	as = co
	a5 = cp
	at = cm
	goto aa
al:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = i
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 24
	bd = 0
	goto e
ab:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	a6 = cx
	goto ac
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	i = a7
	a8 = base.B2i32(a7 == 0)
	goto ae
af:
	if a8 != 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i+4)))
	au = *(*int32)(unsafe.Add(a, uint32(i+8)))
	a9 = cA - au
	ba = i + au
	V = (-12 - ba) & 3
	if uint32(a9) < uint32(V) {
		goto f
	}
	if !(uint32(a9-V) < 20) {
		*(*int32)(unsafe.Add(a, uint32(i+8))) = V + au + 20
		j = V + (ba + 12)
		goto aj
	}
f:
	goto ag
ah:
	m.StepsLeft = c - 1
	cC = Fn9182(m, U, 20, 4)
	a = m.M
	c = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto al
	}
	bc = cC
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(at)
	cF = 51
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cF)
	dy = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dy
	bd = j
	goto e
S:
	m.G0 = d + 16
	m.StepsLeft = c
	return av
U:
	bj = 0
	cS = m.G1
	if cS == 2 {
		goto am
	}
	bk = bj
an:
	cZ = m.G1
	if cZ == 2 {
		goto ao
	}
	bl = bj
ap:
	c6 = m.G1
	if c6 == 0 {
		goto aq
	}
	aw = bk
ar:
	c8 = m.G1
	bm = 0
	if base.B2i32(c8 == bm)|base.B2i32(bl == bm) != 0 {
		goto as
	}
at:
	db = m.G1
	if db == 0 {
		goto au
	}
av:
	dm = m.G1
	if dm == 1 {
		r = be
		s = bf
		t = bg
		u = bh
		v = bi
		w = 5
		goto a
	}
	goto V
am:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	bk = cY
	goto an
aw:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + bn
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aw
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + bn
	goto av
ao:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bl = c5
	goto ap
aq:
	c7 = m.G0
	q = c7 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 13262
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16779205
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(q))) = 16937200
	aw = q
	goto ar
as:
	m.StepsLeft = c - 1
	c9 = Fn9809(m, 18694048, 17011899, aw)
	a = m.M
	c = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, ba, bb, bc, bd, be, e, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, b, A, R, B, l, ax, ay, az, aA, ad, n, C, br int32
	var bs, bt, bu, bv, bw, bx, t, by, bz, aB, bA, aC, ae, S, d, bB int32
	var aD, aE, aF, T, u, p, v, bC, aG, U, bD, aH, bE, bF, aI, bG int32
	var aJ, aK, af, w, bH, aL, ag, bI, bJ, aM, bK, D, bL, V, bM, q int32
	var E, bN, aN, aO, aP, bO, aQ, aR, aS, aT, aU, F, G, f, x, y int32
	var bP, bQ, ah, o, bR, bS, aV, ai, aj, ak, bT, aW, bU, bV, al, bW int32
	var bX, bY, bZ, aX, aY, b0, aZ, b1, W, H, X, Y, Z, b2, r, b3 int32
	var b4, b5, b6, b7, i, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var aa, am, an, ao, ap, aq, a0, ar, as, at, au, cj, ck, cl, cm, cn int32
	var co, cp, a1, cq, a2, s, a3, cr, cs, av, a4, a5, ab, ct, a6, cu int32
	var cv, a7, g, cw, cx, cy, cz, cA, cB, cC, cD, j, cE, cF, cG, a8 int32
	var cH, z, cI, aw, cJ, cK, cL, cM, cN, a9, cO, I, J, K, L, N int32
	var O, P, Q, cP, cQ, cR, cS, cT, cU, h, cV, cW, cX int32
	var cY, cZ, c0, ac, c1, c2, c3, c4 int64
	k = 0
	ba = m.G1
	if ba == 2 {
		goto h
	}
	b = l0
	A = l1
	R = l2
	B = l3
	l = l4
	ax = k
	ay = k
	az = k
	aA = k
	ad = k
	n = k
	C = k
i:
	br = m.G1
	if br == 2 {
		goto j
	}
	t = k
k:
	by = m.G1
	if by == 0 {
		goto l
	}
	ae = ax
	S = ay
	d = aA
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	T = ae
	u = S
	p = az
	v = ad
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	U = T
q:
	bD = m.G1
	aH = 0
	if base.B2i32(bD == aH)|base.B2i32(t == aH) != 0 {
		goto r
	}
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	aJ = U
	aK = v
u:
	af = aJ
	w = aK
c:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	ag = af
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
	D = p
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	aR = ag
	aS = u
	aT = w
	aU = n
A:
	F = aR
	G = aS
	f = D
	x = aT
	y = aU
b:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	ah = F
	o = G
C:
	bR = m.G1
	if bR == 0 {
		goto D
	}
	ak = ah
E:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(t == 2) != 0 {
		goto F
	}
G:
	bV = m.G1
	if bV == 0 {
		a9 = f
		goto H
	}
	al = ak
d:
	bW = m.G1
	if bW == 0 {
		goto I
	}
	W = al
	H = o
	X = x
	Y = y
	Z = C
J:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(t == 3) != 0 {
		goto K
	}
	z = f
L:
	cI = m.G1
	if cI != 0 {
		goto M
	}
	aw = (l + 1) & 65535
N:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(t == 4) != 0 {
		goto O
	}
P:
	cL = m.G1
	if cL == 0 {
		goto Q
	}
R:
	a9 = z
H:
	cO = m.G1
	if cO == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 48
	be = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = bf
	A = bq
	R = bg
	B = bh
	l = bi
	ax = bj
	ay = bk
	az = bl
	aA = bm
	ad = bn
	n = bo
	C = bp
	goto i
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = Q
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = P
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 48
	m.StepsLeft = c
	return 0
j:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	t = bx
	goto k
l:
	bz = m.G0
	aB = bz - 48
	m.G0 = aB
	bA = *(*int32)(unsafe.Add(a, uint32(b+196)))
	aC = bA - 7
	ae = base.B2i32(5 < uint32(aC))
	S = aC
	d = aB
	goto m
n:
	if ae == 0 {
		goto T
	}
U:
	aE = b + 96
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	T = base.B2i32(aF == 0)
	u = aE
	p = b + 88
	v = aF
	goto o
T:
	aD = int32(base.Ui32(int32(45))>>(uint(S)%32)) & 1
	if aD != 0 {
		F = aD
		G = S
		f = 0
		x = ad
		y = n
		goto b
	}
	goto U
p:
	if T != 0 {
		af = T
		w = v
		goto c
	}
	aG = v & 63
	if aG != 0 {
		af = aG
		w = v
		goto c
	}
	U = b + 16
	goto q
r:
	m.StepsLeft = c - 1
	Fn9365(m, U, p)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		I = l
		J = U
		K = u
		L = p
		N = v
		O = n
		P = C
		Q = 0
		goto a
	}
	goto s
t:
	aI = b + 96
	bG = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = aI
	aK = bG
	goto u
v:
	aL = w + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	cY = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = cY << 1
	ag = aL
	goto w
x:
	m.StepsLeft = c - 1
	bJ = Fn9372(m, b, A, l)
	a = m.M
	c = m.StepsLeft
	aM = 1
	bK = m.G1
	if bK == aM {
		I = l
		J = ag
		K = u
		L = p
		N = w
		O = n
		P = C
		Q = aM
		goto a
	}
	D = bJ
	goto y
z:
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	bM = base.B2i32(V == 0)
	if V == 0 {
		F = bM
		G = V
		f = D
		x = w
		y = n
		goto b
	}
	q = V - 1
	*(*int32)(unsafe.Add(a, uint32(b+96))) = q
	E = b + 88
	cZ = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = int64(uint64(cZ) >> 1)
	bN = base.B2i32(q == 0)
	if q == 0 {
		F = bN
		G = q
		f = D
		x = E
		y = n
		goto b
	}
	aN = q & 63
	if aN != 0 {
		F = aN
		G = q
		f = D
		x = E
		y = n
		goto b
	}
	aO = b + 88
	aP = int32(uint32(q) >> 3)
	bO = *(*int32)(unsafe.Add(a, uint32(b+104)))
	aQ = aP + bO - 8
	c0 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = c0
	aR = aO
	aS = aP
	aT = E
	aU = aQ
	goto A
B:
	bQ = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ah = A - 8
	o = bQ
	goto C
D:
	switch ah {
	case 0, 15:
		goto V
	default:
	}
	ai = o - 10
	switch ai {
	case 0, 2:
		al = ai
		goto d
	default:
		aj = ai
	}
e:
	ak = aj
	goto E
V:
	bS = base.B2i32(12 < uint32(o))
	if 12 < uint32(o) {
		aj = bS
		goto e
	}
	aV = base.B2i32(int32(1)<<(uint(o)%32)&5248 == 0)
	if int32(1)<<(uint(o)%32)&5248 == 0 {
		aj = aV
		goto e
	}
	al = aV
	goto d
F:
	aW = 0
	m.StepsLeft = c - 1
	Fn9498(m, b, R, B, aW, aW)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		I = l
		J = ak
		K = o
		L = f
		N = x
		O = y
		P = C
		Q = 2
		goto a
	}
	goto G
I:
	bX = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if f != 0 {
		goto W
	}
	aX = 0
X:
	aY = b + 28
	b0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ac
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(d))) = ac
	c1 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c1
	W = aZ
	H = bX
	X = b1
	Y = d + 16
	Z = d + 8
	goto J
W:
	bY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aX = bY + bZ
	goto X
K:
	r = 0
	b3 = m.G1
	if b3 == 2 {
		goto Y
	}
	aa = X
	am = W
	an = Y
	ao = Z
	ap = f
	aq = d
	a0 = r
	ar = r
	as = r
	at = r
	au = r
Z:
	cj = m.G1
	if cj == 2 {
		goto aa
	}
	a1 = r
ab:
	cq = m.G1
	if cq == 0 {
		goto ac
	}
	s = a0
	a3 = r
ad:
	cr = m.G1
	if cr == 0 {
		goto ae
	}
af:
	ct = m.G1
	a6 = 0
	if base.B2i32(ct == a6)|base.B2i32(a1 == a6) != 0 {
		goto ag
	}
	a7 = s
ah:
	g = a7
ai:
	cw = m.G1
	if cw == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cH = m.G1
	if cH == 1 {
		I = l
		J = W
		K = H
		L = f
		N = X
		O = Y
		P = Z
		Q = 3
		goto a
	}
	z = a8
	goto L
Y:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 44
	b7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = b8
	am = ci
	an = ca
	ao = cb
	ap = cc
	aq = cg
	a0 = ch
	ar = cf
	as = ce
	at = cd
	au = b9
	goto Z
ak:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = s
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 44
	a8 = 0
	goto f
aa:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	a1 = cp
	goto ab
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	s = a2
	a3 = base.B2i32(a2 == 0)
	goto ad
ae:
	if a3 != 0 {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(s+4)))
	av = *(*int32)(unsafe.Add(a, uint32(s+8)))
	a4 = cs - av
	a5 = s + av
	ab = (-12 - a5) & 3
	if uint32(a4) < uint32(ab) {
		goto g
	}
	if !(uint32(a4-ab) < 48) {
		*(*int32)(unsafe.Add(a, uint32(s+8))) = ab + av + 48
		g = ab + (a5 + 12)
		goto ai
	}
g:
	goto af
ag:
	m.StepsLeft = c - 1
	cu = Fn9182(m, aa, 48, 4)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto ak
	}
	a7 = cu
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = am
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(au)
	cx = 11
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cx)
	c2 = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = c4
	a8 = g
	goto f
M:
	aw = l
	goto N
O:
	m.StepsLeft = c - 1
	Fn9499(m, b, R, B, z, A, aw)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		I = aw
		J = W
		K = H
		L = z
		N = X
		O = Y
		P = Z
		Q = 4
		goto a
	}
	goto P
Q:
	cM = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = H - cM
	cN = *(*int32)(unsafe.Add(a, uint32(b+204)))
	*(*int32)(unsafe.Add(a, uint32(z+12))) = cN - H
	goto R
S:
	m.G0 = d + 48
	m.StepsLeft = c
	return a9
}
func Fn9552(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cg, ch, ci, cj, ck, c, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, o, A, aH, be, aI, aJ, aK, aL, aM, bf int32
	var aN, aO, aP, bg, aQ, cA, cB, cC, cD, cE, cF, cG, r, cH, cI, bh int32
	var bi, cJ, ab, B, aR, cK, bj, i, bk, f, bl, j, bm, bn, s, S int32
	var t, u, g, l, k, cL, cM, aS, T, cN, cO, v, cP, cQ, cR, bo int32
	var cS, bp, bq, br, w, ac, U, cT, ad, cU, bs, bt, cV, cW, cX, V int32
	var n, ae, af, p, ag, cY, bu, bv, cZ, c0, c1, c2, c3, aT, c4, c5 int32
	var c6, ah, W, ai, c7, c8, c9, da, db, dc, dd, bw, de, df, bx, dg int32
	var by, dh, di, dj, dk, dl, dm, dn, do, dp, aU, dq, dr, ds, dt, du int32
	var bz, bA, aj, bB, dv, bC, dw, h, ak, q, aV, dx, X, bD, bE, dy int32
	var aW, aX, bF, bG, bH, al, bI, bJ, Y, Z, aa, dz, bK, bL, am, dA int32
	var bM, dB, dC, bN, dD, x, y, z, dE, dF, dG, aY, aZ, a0, a1, a2 int32
	var a3, a4, dH, bO, dI, dJ, dK, dL, dM, dN, dO, bP, dP, dQ, dR, dS int32
	var dT, dU, dV, bQ, dW, dX, C, a5, dY, bR, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, bS, d7, d8, d9, ea, eb, ec, ed, an, a6, a7, a8, a9, ba int32
	var bb, ee, ef, bc, ao, ap, aq, ar, as, at, eg, bT, au, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, eh, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, ei, cb, ej, ek, el int32
	var em, en, eo, ep, cc, eq, er, es, et, eu, ev, ew, cd, ex, ey, D int32
	var bd, ez, ce, eA, eB, eC, eD, eE, eF, eG, eH, cf, eI, eJ, eK, eL int32
	var eM, eN, eO, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var eP, eQ, eR, eS, eT, eU, d, eV, eW, eX int32
	_, _ = dZ, eA
	e = 0
	cg = m.G1
	if cg == 2 {
		goto f
	}
	o = l0
	A = l1
	aH = e
	be = e
	aI = e
	aJ = e
	aK = e
	aL = e
	aM = e
	bf = e
	aN = e
	aO = e
	aP = e
	bg = e
	aQ = e
g:
	cA = m.G1
	if cA == 2 {
		goto h
	}
	r = e
i:
	cH = m.G1
	if cH == 0 {
		goto j
	}
	ab = be
	B = bf
	aR = bg
k:
	cK = m.G1
	if cK == 0 {
		goto l
	}
	i = aH
	bk = aM
	f = aO
	bl = aP
	j = aQ
m:
	bm = A
	bn = ab
	s = aI
	S = aJ
	t = aK
	u = aL
	g = bk
	l = aN
	k = bl
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto o
	}
	w = bm
	ac = bn
	U = S
p:
	cT = m.G1
	if cT == 0 {
		goto q
	}
	ad = ac
r:
	cU = m.G1
	if cU == 0 {
		goto s
	}
	V = w
	n = ad
	ae = s
	af = U
	p = t
	ag = u
t:
	cY = m.G1
	bu = 0
	if base.B2i32(cY == bu)|base.B2i32(r == bu) != 0 {
		goto u
	}
v:
	du = m.G1
	if du == 0 {
		goto w
	}
	h = V
	ak = ae
	q = af
	aV = ag
x:
	dx = m.G1
	if dx == 0 {
		goto y
	}
	Y = ak
	Z = aV
	aa = l
z:
	dz = m.G1
	if dz == 0 {
		goto A
	}
	am = Y
B:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(r == 1) != 0 {
		goto C
	}
D:
	dC = m.G1
	if dC == 0 {
		bc = h
		ao = n
		ap = am
		aq = q
		ar = p
		as = Z
		at = aa
		goto d
	}
	bN = am
E:
	dD = m.G1
	if dD == 0 {
		goto F
	}
G:
	x = bN
	y = Z
	z = aa
b:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(r == 2) != 0 {
		goto H
	}
I:
	dG = m.G1
	if dG == 0 {
		bc = h
		ao = n
		ap = x
		aq = q
		ar = p
		as = y
		at = z
		goto d
	}
	aY = h
	aZ = n
	a0 = x
	a1 = q
	a2 = p
	a3 = y
	a4 = z
J:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(r == 3) != 0 {
		goto K
	}
L:
	ed = m.G1
	if ed == 0 {
		goto M
	}
	an = aY
	a6 = aZ
	a7 = a0
	a8 = a1
	a9 = a2
	ba = a3
	bb = a4
N:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(r == 4) != 0 {
		goto O
	}
P:
	bc = an
	ao = a6
	ap = a7
	aq = a8
	ar = a9
	as = ba
	at = bb
d:
	eg = m.G1
	if eg == 0 {
		goto Q
	}
	bW = bc
	bX = g
	bY = k
R:
	bZ = bW
	b0 = i
	b1 = ao
	b2 = ap
	b3 = aq
	b4 = ar
	b5 = as
	b6 = bX
	b7 = at
	b8 = f
	b9 = bY
	ca = j
S:
	eh = m.G1
	if eh == 0 {
		goto T
	}
	av = bZ
	aw = b0
	ax = b1
	ay = b2
	az = b3
	aA = b4
	aB = b5
	aC = b6
	aD = b7
	aE = b8
	aF = b9
	aG = ca
c:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(r == 5) != 0 {
		goto U
	}
V:
	eO = m.G1
	if eO == 0 {
		goto W
	}
	m.StepsLeft = b
	return
f:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 60
	ck = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	o = cl
	A = cm
	aH = cz
	be = cn
	aI = co
	aJ = cp
	aK = cq
	aL = cs
	aM = cr
	bf = ct
	aN = cu
	aO = cv
	aP = cw
	bg = cx
	aQ = cy
	goto g
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = R
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = F
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 60
	m.StepsLeft = b
	return
h:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	r = cG
	goto i
j:
	cI = m.G0
	bh = cI - 16
	m.G0 = bh
	bi = A + 24
	cJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	ab = base.B2i32(cJ == 0)
	B = bh
	aR = bi
	goto k
l:
	if ab != 0 {
		bZ = A
		b0 = aH
		b1 = ab
		b2 = aI
		b3 = aJ
		b4 = aK
		b5 = aL
		b6 = aM
		b7 = aN
		b8 = aO
		b9 = aP
		ca = aQ
		goto S
	}
	bj = 0
	i = A + 2
	bk = bj
	f = o + 4
	bl = bj
	j = A + 28
	goto m
o:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = *(*int32)(unsafe.Add(a, uint32(g+cM)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if T == 48 {
		goto X
	}
	bp = aS
	bq = T
Y:
	br = bq & 65535
	w = bp
	ac = br
	U = base.B2i32(br == 86)
	goto p
X:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cN&64 == 0 {
		goto Z
	}
aa:
	v = *(*int32)(unsafe.Add(a, uint32(aS+24)))
	if v == 0 {
		av = v
		aw = i
		ax = T
		ay = s
		az = S
		aA = t
		aB = u
		aC = g
		aD = l
		aE = f
		aF = k
		aG = j
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if cP != 1 {
		av = v
		aw = i
		ax = T
		ay = s
		az = S
		aA = t
		aB = u
		aC = g
		aD = l
		aE = f
		aF = k
		aG = j
		goto c
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	if cQ&8 != 0 {
		av = v
		aw = i
		ax = T
		ay = s
		az = S
		aA = t
		aB = u
		aC = g
		aD = l
		aE = f
		aF = k
		aG = j
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(v+20)))
	bo = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	bp = bo
	bq = cS
	goto Y
Z:
	cO = 1
	*(*uint8)(unsafe.Add(a, uint32(o+28))) = uint8(cO)
	goto aa
q:
	if U != 0 {
		an = w
		a6 = ac
		a7 = s
		a8 = U
		a9 = t
		ba = u
		bb = l
		goto N
	}
	ad = base.B2i32(ac != 142)
	goto r
s:
	if ad != 0 {
		aY = w
		aZ = ad
		a0 = s
		a1 = U
		a2 = t
		a3 = u
		a4 = l
		goto J
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w+40)))
	bt = *(*int32)(unsafe.Add(a, uint32(w+44)))
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+336)))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(w+2))))
	V = cX
	n = bs
	ae = B + 8
	af = cW
	p = bt
	ag = bs + bt
	goto t
u:
	bv = 0
	cZ = m.G1
	if cZ == 2 {
		goto ab
	}
	ah = ae
	W = n
	ai = ag
ac:
	c7 = m.G1
	if c7 == 2 {
		goto ad
	}
	bw = bv
ae:
	de = m.G1
	df = m.G1
	if df != 0 {
		goto af
	}
	bx = base.B2i32(uint32(W) <= uint32(ai))
ag:
	if base.B2i32(de == 0)&bx == 0 {
		goto ah
	}
ai:
	dj = m.G1
	if dj == 0 {
		goto aj
	}
e:
	dt = m.G1
	if dt == 1 {
		E = V
		F = i
		G = n
		H = ae
		I = af
		J = p
		K = ag
		L = g
		N = l
		O = f
		P = k
		Q = j
		R = 0
		goto a
	}
	goto v
ab:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 12
	c3 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ah = c4
	W = c5
	ai = c6
	goto ac
ak:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ah
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ai
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	goto e
ad:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bw = dd
	goto ae
af:
	bx = bv
	goto ag
ah:
	dg = m.G1
	by = 0
	if base.B2i32(dg == by)|base.B2i32(bw == by) != 0 {
		goto al
	}
am:
	di = m.G1
	if di == 0 {
		goto an
	}
	goto ai
al:
	m.StepsLeft = b - 1
	Fn9753(m, 16893236, 16908552, 10, 16794253)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto ak
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(ah))) = W
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ai - W
	goto e
w:
	bz = V & 8
	if bz != 0 {
		goto ao
	}
	bA = af
ap:
	if V&4 != 0 {
		goto aq
	}
	aj = bA
ar:
	bB = o + 16
	dv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if dv == 0 {
		goto as
	}
at:
	bC = o + 20
	dw = *(*int32)(unsafe.Add(a, uint32(bC)))
	h = aj
	ak = base.B2i32(dw == aj)
	q = bC
	aV = bz
	goto x
ao:
	bA = 18098568
	goto ap
aq:
	aj = 18098544
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(bB))) = aj
	goto at
y:
	if ak != 0 {
		x = ak
		y = aV
		z = l
		goto b
	}
	X = o + 24
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	if bD != 0 {
		x = bD
		y = X
		z = l
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if bE == 0 {
		goto au
	}
	dy = *(*int32)(unsafe.Add(a, uint32(B+8)))
	aW = dy
	aX = bE - 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	bG = 0
	if bF < bG {
		goto aw
	}
	bH = 1
	if aX != 0 {
		aW = aW + bH
		aX = aX - bH
		goto av
	}
aw:
	al = base.B2i32(bG <= bF)
ax:
	bI = base.B2i32(h == 0)
	if h == 0 {
		x = al
		y = X
		z = bI
		goto b
	}
	if al != 0 {
		x = al
		y = X
		z = bI
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = bJ
	Z = X
	aa = base.B2i32(bJ == 0)
	goto z
au:
	al = 1
	goto ax
A:
	if aa == 0 {
		goto ay
	}
	bL = Y
az:
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	am = bL
	goto B
ay:
	bK = base.B2i32(h != Y)
	if h != Y {
		bN = bK
		goto E
	}
	bL = bK
	goto az
C:
	m.StepsLeft = b - 1
	Fn9192(m, f, n, p)
	a = m.M
	b = m.StepsLeft
	bM = 1
	dB = m.G1
	if dB == bM {
		E = h
		F = i
		G = n
		H = am
		I = q
		J = p
		K = Z
		L = g
		N = aa
		O = f
		P = k
		Q = j
		R = bM
		goto a
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(Z))) = h
	goto G
H:
	m.StepsLeft = b - 1
	Fn9192(m, f, n, p)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		E = h
		F = i
		G = n
		H = x
		I = q
		J = p
		K = y
		L = g
		N = z
		O = f
		P = k
		Q = j
		R = 2
		goto a
	}
	goto I
K:
	bO = 0
	dI = m.G1
	if dI == 2 {
		goto aA
	}
	bP = bO
aB:
	dP = m.G1
	if dP == 2 {
		goto aC
	}
	bQ = bO
aD:
	dW = m.G1
	if dW == 0 {
		goto aE
	}
	a5 = bP
aF:
	dY = m.G1
	bR = 0
	if base.B2i32(dY == bR)|base.B2i32(bQ == bR) != 0 {
		goto aG
	}
aH:
	d1 = m.G1
	if d1 == 0 {
		goto aI
	}
aJ:
	ec = m.G1
	if ec == 1 {
		E = aY
		F = i
		G = aZ
		H = a0
		I = a1
		J = a2
		K = a3
		L = g
		N = a4
		O = f
		P = k
		Q = j
		R = 3
		goto a
	}
	goto L
aA:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bP = dO
	goto aB
aK:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bS = 4
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + bS
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = a5
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + bS
	goto aJ
aC:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bQ = dV
	goto aD
aE:
	dX = m.G0
	C = dX - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 3659
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 16800288
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 16908774
	*(*int32)(unsafe.Add(a, uint32(C))) = 16982602
	a5 = C
	goto aF
aG:
	m.StepsLeft = b - 1
	dZ = Fn9809(m, 18694048, 17011899, a5)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn9552(m, o, an)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		E = an
		F = i
		G = a6
		H = a7
		I = a8
		J = a9
		K = ba
		L = g
		N = bb
		O = f
		P = k
		Q = j
		R = 4
		goto a
	}
	goto P
Q:
	bT = g + 4
	au = k + 1
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	bV = base.B2i32(uint32(au) < uint32(bU))
	if uint32(au) < uint32(bU) {
		bm = bV
		bn = ao
		s = ap
		S = aq
		t = ar
		u = as
		g = bT
		l = at
		k = au
		goto n
	}
	bW = bV
	bX = bT
	bY = au
	goto R
T:
	m.G0 = B + 16
	m.StepsLeft = b
	return
U:
	cb = 0
	ej = m.G1
	if ej == 2 {
		goto aL
	}
	cc = cb
aM:
	eq = m.G1
	if eq == 2 {
		goto aN
	}
	cd = cb
aO:
	ex = m.G1
	if ex == 0 {
		goto aP
	}
	bd = cc
aQ:
	ez = m.G1
	ce = 0
	if base.B2i32(ez == ce)|base.B2i32(cd == ce) != 0 {
		goto aR
	}
aS:
	eC = m.G1
	if eC == 0 {
		goto aT
	}
aU:
	eN = m.G1
	if eN == 1 {
		E = av
		F = aw
		G = ax
		H = ay
		I = az
		J = aA
		K = aB
		L = aC
		N = aD
		O = aE
		P = aF
		Q = aG
		R = 5
		goto a
	}
	goto V
aL:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	cc = ep
	goto aM
aV:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = 0
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + cf
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bd
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + cf
	goto aU
aN:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	cd = ew
	goto aO
aP:
	ey = m.G0
	D = ey - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 3645
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 16800288
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 16908774
	*(*int32)(unsafe.Add(a, uint32(D))) = 16961698
	bd = D
	goto aQ
aR:
	m.StepsLeft = b - 1
	eA = Fn9809(m, 18694048, 17011899, bd)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto aV
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9685(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ci, cj, ck, cl, cm, f, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, c, be, bf, bg, bh, bi, bj, bk, bl, bm, cx, cy, cz, cA, cB int32
	var cC, cD, aA, cE, bn, bo, bp, J, aB, aC, aD, aE, al, aF, S, T int32
	var cF, bq, br, bs, U, am, aG, K, cG, an, cH, ao, l, d, e, bt int32
	var V, ap, aH, r, cI, W, cJ, X, n, bu, cK, Y, bv, bw, Z, cL int32
	var aa, bx, by, ab, cM, bz, ac, bA, bB, ad, cN, bC, h, i, s, cO int32
	var aq, aI, cP, bD, bE, bF, bG, aJ, aK, ar, L, N, as, bH, cQ, bI int32
	var bJ, bK, bL, bM, at, bN, aL, w, cR, aM, bO, aN, bP, cS, ae, aO int32
	var aP, aQ, aR, cT, au, af, av, O, ag, ah, ai, cU, bQ, cV, cW, x int32
	var cX, cY, aS, aT, bR, aU, aV, aW, aX, cZ, aY, aZ, j, o, p, t int32
	var y, c0, a0, c1, z, aw, c2, c3, c4, bS, c5, P, c6, a1, c7, c8 int32
	var a2, c9, da, bT, db, bU, dc, bV, bW, dd, bX, bY, bZ, a3, a4, ax int32
	var de, df, b0, b1, A, B, u, C, D, E, F, dg, a5, ay, a6, a7 int32
	var a8, a9, ba, dh, b2, b3, b4, b5, b6, b7, b8, b9, di, dj, dk, dl int32
	var dm, dn, g, do, dp, dq int32
	var ca, dr, ds, cb, cc, Q, q, aj, ak, cd, ce, dt, R, bb, v, G int64
	var du, cf, az, H, I, bc, bd, cg, ch int64
	k = 0
	ca = 0
	ci = m.G1
	if ci == 2 {
		goto n
	}
	c = l0
	be = k
	bf = k
	bg = k
	bh = k
	bi = k
	bj = k
	bk = k
	bl = k
	bm = k
	cb = ca
	cc = ca
o:
	cx = m.G1
	if cx == 2 {
		goto p
	}
	aA = k
q:
	cE = m.G1
	if cE == 0 {
		goto r
	}
	bp = be
	J = bk
	aB = bl
s:
	aC = bp
	aD = bf
	aE = bg
	al = bh
	aF = bi
	S = bj
	T = bm
	Q = cb
	q = cc
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF == 0 {
		goto t
	}
	U = aC
	am = aD
	aG = aE
	K = aF
u:
	cG = m.G1
	if cG == 0 {
		goto v
	}
	au = U
	af = am
	av = aG
	O = al
	ag = K
	ah = S
	ai = T
	R = Q
w:
	cU = m.G1
	bQ = 0
	if base.B2i32(cU == bQ)|base.B2i32(aA == bQ) != 0 {
		goto x
	}
	x = au
y:
	cX = m.G1
	if cX == 0 {
		goto z
	}
	aS = x
	aT = af
	bR = av
	aU = O
	aV = ag
	aW = ah
	aX = ai
	bb = R
A:
	cZ = m.G1
	if cZ == 0 {
		goto B
	}
	aY = aS
	aZ = aT
	j = bR
	o = aU
	p = aV
	t = aW
	y = aX
	v = bb
	G = q
f:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	z = aY
	aw = aZ
D:
	c2 = m.G1
	if c2 == 0 {
		goto E
	}
	P = aw
F:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(aA == 1) != 0 {
		goto G
	}
	a2 = z
H:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	bY = a2
	bZ = p
	cf = v
J:
	a3 = bY
	a4 = P
	ax = bZ
	az = cf
g:
	de = m.G1
	if de == 0 {
		goto K
	}
	b1 = a3
L:
	A = b1
	B = a4
	u = j
	C = o
	D = ax
	E = t
	F = y
	H = az
	I = G
b:
	dg = m.G1
	if dg == 0 {
		goto M
	}
	a5 = A
	ay = B
	a6 = u
	a7 = C
	a8 = D
	a9 = E
	ba = F
	bc = H
	bd = I
h:
	dh = m.G1
	if dh == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 56
	cm = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	co = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dr = *(*int64)(unsafe.Add(a, uint32(f)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cu = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ds = *(*int64)(unsafe.Add(a, uint32(f)+48))
	cw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = cn
	be = cw
	bf = co
	bg = cp
	bh = cq
	bi = cr
	bj = cs
	bk = ct
	bl = cu
	bm = cv
	cb = dr
	cc = ds
	goto o
i:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = b9
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b6
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b7
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = cg
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = b8
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ch
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 56
	m.StepsLeft = b
	return 0
p:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aA = cD
	goto q
r:
	bn = m.G0
	bo = bn - 144
	m.G0 = bo
	bp = bn
	J = bo
	aB = c + 28
	goto s
t:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bs = bq - br
	U = br
	am = bq
	aG = base.B2i32(23 < uint32(bs))
	K = bs
	goto u
v:
	if aG == 0 {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = ao + U
	d = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e = d + 24
	bt = 0
	V = base.B2i32(d == bt)
	if V == bt {
		goto P
	}
	bL = K
	bM = V
	cd = Q
	ce = q
Q:
	a5 = U
	ay = U + e
	a6 = ao
	a7 = d
	a8 = bL
	a9 = e
	ba = bM
	bc = cd
	bd = ce
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	dt = *(*int64)(unsafe.Add(a, uint32(c)+8))
	au = ae
	af = 0
	av = aO
	O = cT
	ag = aP
	ah = aQ
	ai = aR
	R = dt
	goto w
R:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = an
	aO = cS
	aP = K
	aQ = S
	aR = T
	goto d
O:
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cH = base.B2i32(uint32(an) <= uint32(am))
	if uint32(an) <= uint32(am) {
		goto R
	}
	A = an
	B = cH
	u = 0
	C = al
	D = K
	E = S
	F = T
	H = Q
	I = q
	goto b
S:
	at = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bN = d + 10
	aL = base.B2i32(uint32(bN) <= uint32(at))
	if aL == 0 {
		goto T
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bP != 0 {
		aY = at
		aZ = aL
		j = bP
		o = d
		p = X
		t = e
		y = n
		v = aj
		G = ak
		goto f
	}
	A = at
	B = aL
	u = 0
	C = d
	D = X
	E = e
	F = n
	H = aj
	I = ak
	goto b
P:
	ap = base.B2i32(uint32(e) <= uint32(K))
	if ap == 0 {
		goto U
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	aj = *(*int64)(unsafe.Add(a, uint32(l)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l)))
	n = l + 24
	bu = 0
	if n&3 == bu {
		goto j
	}
	if d == 0 {
		goto j
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cK == 0 {
		goto V
	}
	Y = d - 1
	bv = 0
	bw = base.B2i32(Y != bv)
	Z = l + 25
	if Z&3 == bv {
		h = Z
		i = Y
		s = bw
		goto a
	}
	if Y == 0 {
		h = Z
		i = Y
		s = bw
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cL == 0 {
		L = Z
		N = Y
		goto c
	}
	aa = d - 2
	bx = 0
	by = base.B2i32(aa != bx)
	ab = l + 26
	if ab&3 == bx {
		h = ab
		i = aa
		s = by
		goto a
	}
	if aa == 0 {
		h = ab
		i = aa
		s = by
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cM == 0 {
		L = ab
		N = aa
		goto c
	}
	bz = 3
	ac = d - bz
	bA = 0
	bB = base.B2i32(ac != bA)
	ad = l + 27
	if ad&bz == bA {
		h = ad
		i = ac
		s = bB
		goto a
	}
	if ac == 0 {
		h = ad
		i = ac
		s = bB
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cN == 0 {
		L = ad
		N = ac
		goto c
	}
	bC = d - 4
	h = l + 28
	i = bC
	s = base.B2i32(bC != 0)
a:
	if s == 0 {
		goto k
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cO == 0 {
		aK = h
		ar = i
		goto l
	}
	if uint32(i) < 4 {
		aK = h
		ar = i
		goto l
	}
	aq = h
	aI = i
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aq)))
	bD = cP ^ 0
	bE = -2139062144
	if (16843008-bD|bD)&bE != bE {
		L = aq
		N = aI
		goto c
	}
	bF = 4
	bG = aq + bF
	aJ = aI - bF
	if 3 < uint32(aJ) {
		aq = bG
		aI = aJ
		goto W
	}
	aK = bG
	ar = aJ
l:
	if ar == 0 {
		goto k
	}
	L = aK
	N = ar
c:
	as = L
	bH = N
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if 0 == cQ {
		goto Y
	}
	bI = 1
	bJ = bH - bI
	if bJ != 0 {
		as = as + bI
		bH = bJ
		goto X
	}
k:
	bK = 0
Z:
	if bK == 0 {
		goto S
	}
	bL = X
	bM = n
	cd = aj
	ce = ak
	goto Q
U:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(e) <= uint32(aH) {
		goto aa
	}
	r = aH
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = base.B2i32(uint32(r) < uint32(e))
	if uint32(r) < uint32(e) {
		r = r << 1
		goto ab
	}
	m.StepsLeft = b - 1
	W = Fn9851(m, ao, r)
	a = m.M
	b = m.StepsLeft
	cJ = base.B2i32(W == 0)
	if W == 0 {
		aS = r
		aT = cJ
		bR = W
		aU = cI
		aV = ap
		aW = e
		aX = V
		bb = Q
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	ae = r
	aO = W
	aP = ap
	aQ = e
	aR = V
	goto d
aa:
	ae = aH
	aO = ao
	aP = ap
	aQ = e
	aR = V
	goto d
j:
	h = n
	i = d
	s = base.B2i32(d != bu)
	goto a
V:
	L = n
	N = d
	goto c
Y:
	bK = as
	goto Z
T:
	w = at
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) < uint32(bN) {
		w = w << 1
		goto ac
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	aM = Fn9851(m, cR, w)
	a = m.M
	b = m.StepsLeft
	bO = 0
	aN = base.B2i32(aM == bO)
	if aN != bO {
		*(*int32)(unsafe.Add(a, _consts[54])) = 48
		A = aN
		B = w
		u = 0
		C = d
		D = X
		E = e
		F = n
		H = aj
		I = ak
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aM
	aY = aN
	aZ = w
	j = aM
	o = d
	p = X
	t = e
	y = n
	v = aj
	G = ak
	goto f
x:
	m.StepsLeft = b - 1
	cV = Fn9714(m, O, av, au, R, aB)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		b2 = au
		b3 = af
		b4 = av
		b5 = O
		b6 = ag
		b7 = ah
		b8 = ai
		cg = R
		ch = q
		b9 = 0
		goto i
	}
	x = cV
	goto y
z:
	cY = base.B2i32(x == 0)
	if x == 0 {
		a5 = x
		ay = af
		a6 = cY
		a7 = O
		a8 = ag
		a9 = ah
		ba = ai
		bc = R
		bd = q
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = x
	A = x
	B = af
	u = 0
	C = O
	D = ag
	E = ah
	F = ai
	H = R
	I = q
	goto b
B:
	*(*int32)(unsafe.Add(a, _consts[54])) = 48
	A = aS
	B = aT
	u = 0
	C = aU
	D = aV
	E = aW
	F = aX
	H = bb
	I = q
	goto b
C:
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(p)
	a0 = j + 9
	if o != 0 {
		goto ad
	}
ae:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+o))) = uint8(c1)
	z = a0
	aw = base.B2i32(v != 0)
	goto D
ad:
	base.MemoryCopy(m, a0, y, o)
	goto ae
E:
	if aw != 0 {
		a3 = z
		a4 = aw
		ax = p
		az = v
		goto g
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if c3 != 46 {
		goto m
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	if c4 != 46 {
		goto m
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+11)))
	if bS == 0 {
		a3 = z
		a4 = bS
		ax = p
		az = 0
		goto g
	}
m:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	P = c5
	goto F
G:
	a1 = 1
	m.StepsLeft = b - 1
	c7 = Fn9727(m, P, z, J, a1)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == a1 {
		b2 = z
		b3 = P
		b4 = j
		b5 = o
		b6 = p
		b7 = t
		b8 = y
		cg = v
		ch = G
		b9 = a1
		goto i
	}
	a2 = c7
	goto H
I:
	if a2 != 0 {
		goto af
	}
	du = *(*int64)(unsafe.Add(a, uint32(J)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(J)+24))
	bV = dc & 61440
	bW = base.I32_rotl(bV-4096, int32(20))
	if uint32(bW) <= 11 {
		goto ag
	}
	bX = 0
ah:
	bY = bV
	bZ = bX
	cf = du
	goto J
af:
	da = *(*int32)(unsafe.Add(a, _consts[54]))
	bT = base.B2i32(da == 44)
	if bT != 0 {
		db = *(*int32)(unsafe.Add(a, uint32(c)+20))
		bU = t + db
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = bU
		aC = bU
		aD = P
		aE = j
		al = o
		aF = p
		S = t
		T = y
		Q = v
		q = G
		goto e
	}
	A = bT
	B = P
	u = 0
	C = o
	D = p
	E = t
	F = y
	H = v
	I = G
	goto b
ag:
	dd = *(*int32)(unsafe.Add(a, uint32(bW<<2)+uint32(_consts[75])))
	bX = dd
	goto ah
K:
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(j))) = az
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	df = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b0 = t + df
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b0
	b1 = b0
	goto L
M:
	m.G0 = J + 144
	m.StepsLeft = b
	return u
N:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	aC = a5
	aD = ay
	aE = a6
	al = a7
	aF = a8
	S = a9
	T = ba
	Q = bc
	q = bd
	goto e
}
func Fn9756(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, au, av, aw, ax, ay, n, az, aA, aB, b, K, L, aC, aD, aE int32
	var aF, aG, aH, aI, N, aJ, O, P, o, p, Q, aK, R, aL, S, aM int32
	var aN, aO, aP, aQ, g, aR, aS, aT, aU, aV, f, s, T, U, t, aW int32
	var aX, aY, aZ, a0, a1, a2, u, a3, a4, V, h, i, a5, W, a6, a7 int32
	var a8, a9, ba, X, bb, bc, c, Y, bd, be, bf, bg, bh, bi, bj, Z int32
	var bk, aa, bl, bm, v, bn, bo, w, bp, ab, x, bq, br, bs, y, bt int32
	var bu, ac, bv, bw, bx, by, bz, bA, ad, bB, bC, bD, z, bE, A, bF int32
	var bG, B, C, bH, D, bI, bJ, ae, bK, bL, af, E, bM, ag, ah, ai int32
	var bN, bO, bP, bQ, bR, bS, j, bT, bU, bV, aj, bW, q, bX, bY, bZ int32
	var ak, al, F, G, b0, H, b1, k, I, J, am, b2, b3, b4, b5, b6 int32
	var b7, r, b8, b9, ca int32
	var an, cb, ao, cc, ap, l, aq, ar, as, at int64
	_ = bq
	d = 0
	an = 0
	au = m.G1
	if au == 2 {
		goto g
	}
	b = l0
	K = d
	L = d
	ao = an
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	N = d
j:
	aJ = m.G1
	if aJ != 0 {
		goto k
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+88))
	o = P
	p = O
	l = cc + base.I64_extend_i32_s(O-P)
	aq = ap
	Q = base.B2i32(ap == 0)
l:
	aK = m.G1
	R = 0
	if base.B2i32(Q|aK == R)&base.B2i32(aq <= l) == R {
		goto m
	}
	F = o
	G = p
n:
	b0 = m.G1
	if b0 == 0 {
		goto o
	}
	H = F
p:
	b1 = m.G1
	if b1 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cb = *(*int64)(unsafe.Add(a, uint32(n)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b = az
	K = aB
	L = aA
	ao = cb
	goto h
r:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = l
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	m.StepsLeft = e
	return 0
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	N = aI
	goto j
k:
	o = K
	p = L
	l = ao
	aq = an
	Q = 0
	goto l
m:
	aL = m.G1
	S = 0
	if base.B2i32(aL == S)|base.B2i32(N == S) != 0 {
		goto s
	}
	q = o
t:
	bX = m.G1
	if bX != 0 {
		goto u
	}
	if 0 <= q {
		H = q
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = bY
	al = bZ
v:
	F = al
	G = ak
	goto n
s:
	aM = m.G1
	if aM == 2 {
		goto w
	}
	f = b
	s = d
	T = d
	U = d
	t = d
x:
	aW = m.G1
	if aW == 2 {
		goto y
	}
	u = d
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	h = T
	i = U
B:
	a5 = m.G1
	W = 0
	if base.B2i32(a5 == W)|base.B2i32(u == W) != 0 {
		goto C
	}
	A = s
D:
	bF = m.G1
	if bF == 0 {
		goto E
	}
	B = A
	C = t
F:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(u == 1) != 0 {
		goto G
	}
	ae = f
H:
	bK = m.G1
	if bK == 0 {
		goto I
	}
	af = h
J:
	E = af
b:
	bM = m.G1
	if bM == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		goto r
	}
	q = aj
	goto t
w:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f = aR
	s = aV
	T = aS
	U = aT
	t = aU
	goto x
d:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ai
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ah
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	aj = 0
	goto c
y:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	u = a2
	goto z
A:
	a4 = m.G0
	V = a4 - 16
	m.G0 = V
	h = -1
	i = V
	goto B
C:
	a6 = m.G1
	if a6 == 2 {
		goto L
	}
	c = f
	Y = d
M:
	bd = m.G1
	if bd == 2 {
		goto N
	}
	Z = d
O:
	bk = m.G1
	if bk == 0 {
		goto P
	}
	v = Y
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
	w = v
S:
	bp = m.G1
	ab = 0
	if base.B2i32(bp == ab)|base.B2i32(Z == ab) != 0 {
		goto T
	}
e:
	bs = m.G1
	if bs == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bE = m.G1
	if bE == 1 {
		ag = s
		ah = t
		ai = 0
		goto d
	}
	A = z
	goto D
L:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	bc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c = bb
	Y = bc
	goto M
V:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = x
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = c
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = w
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	z = 0
	goto a
N:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	Z = bj
	goto O
P:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aa | (aa - 1)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = base.B2i32(bl == bm)
	goto Q
R:
	if v != 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	w = bo
	goto S
T:
	x = 0
	m.StepsLeft = e - 1
	bq = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, c, x, x)
	a = m.M
	e = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto V
	}
	goto e
U:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&4 == 0 {
		bt = *(*int32)(unsafe.Add(a, uint32(c)+40))
		bu = *(*int32)(unsafe.Add(a, uint32(c)+44))
		ac = bt + bu
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
		z = y << 27 >> 31
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y | 32
	z = -1
	goto a
E:
	if A != 0 {
		E = h
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	B = i + 15
	C = bG
	goto F
G:
	D = 1
	m.StepsLeft = e - 1
	bI = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, f, B, D)
	a = m.M
	e = m.StepsLeft
	bJ = m.G1
	if bJ == D {
		ag = B
		ah = C
		ai = D
		goto d
	}
	ae = bI
	goto H
I:
	if ae != 1 {
		E = h
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	af = bL
	goto J
K:
	m.G0 = i + 16
	aj = E
	goto c
u:
	ak = p
	al = q
	goto v
o:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l + base.I64_extend_i32_s(F-G)
	m.StepsLeft = e
	return -1
q:
	ar = l + 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if as == 0 {
		J = I
		goto f
	}
	at = as - ar
	if base.I64_extend_i32_s(I-k) <= at {
		J = I
		goto f
	}
	J = base.I32_wrap_i64(at) + k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar + base.I64_extend_i32_s(am-k)
	if uint32(k) <= uint32(am) {
		goto W
	}
X:
	m.StepsLeft = e
	return H
W:
	*(*uint8)(unsafe.Add(a, uint32(k-1))) = uint8(H)
	goto X
}
func Fn9836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, r, s, t, i, u, v, w, j, x, k, y, l, z, A, c int32
	var d, e, B, C, D, n, E, F, o, f, G, p, g, h, q, H int32
	var I, J, K int32
	if (l1^l0)&3 != 0 {
		goto d
	}
	if l1&3 == 0 {
		c = l1
		d = l0
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	if r == 0 {
		goto a
	}
	s = 1
	t = l0 + s
	i = l1 + s
	if i&3 == 0 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	if u == 0 {
		goto a
	}
	v = 2
	w = l0 + v
	j = l1 + v
	if j&3 == 0 {
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	if x == 0 {
		goto a
	}
	k = 3
	y = l0 + k
	l = l1 + k
	if l&k == 0 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	if z == 0 {
		goto a
	}
	A = 4
	c = l1 + A
	d = l0 + A
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = -2139062144
	if (16843008-e|e)&B != B {
		p = c
		g = e
		h = d
		goto c
	}
	C = c
	D = e
	n = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	E = 4
	F = n + E
	o = C + E
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	G = -2139062144
	if (16843008-f|f)&G == G {
		C = o
		D = f
		n = F
		goto h
	}
	p = o
	g = f
	h = F
c:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(g)
	if g&255 == 0 {
		goto a
	}
	q = p + 1
	H = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	if K != 0 {
		q = q + I
		H = J
		goto i
	}
a:
	m.StepsLeft = b
	return l0
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = l1
	g = L
	h = l0
	goto c
e:
	c = i
	d = t
	goto b
f:
	c = j
	d = w
	goto b
g:
	c = l
	d = y
	goto b
}
