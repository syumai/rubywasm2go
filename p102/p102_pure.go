package p102

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p92"
	"math"
	"unsafe"
)

func Fn337(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aW, aX, aY, aZ, a0, r, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var q, ay, X, az, I, aA, s, z, w, ba, bb, bc, bd, be, bf, bg int32
	var d, bh, aB, aC, bi, L, A, E, bj, aD, bk, aE, bl, bm, aj, bn int32
	var Y, bo, aF, bp, aG, bq, x, br, bs, N, bt, aH, bu, bv, bw, ak int32
	var bx, Z, by, aI, bz, bA, B, bB, bC, O, bD, aJ, bE, aK, bF, bG int32
	var al, bH, P, bI, aL, bJ, bK, C, bL, aa, Q, bM, bN, bO, bP, bQ int32
	var bR, ab, e, F, bS, am, bT, bU, bV, bW, bX, R, bY, bZ, b0, b1 int32
	var b2, an, ao, ac, aM, aN, b3, b4, b5, b6, b7, b8, b9, aO, ca, cb int32
	var ap, aP, cc, cd, ce, aq, ar, cf, aQ, cg, ch, aR, ci, cj, ck, cl int32
	var cm, cn, co, S, cp, cq, cr, aS, cs, c, ct, as, cu, cv, at, cw int32
	var cx, cy, G, T, t, D, J, cz, cA, cB, cC, aT, U, K, cD, cE int32
	var aU, aV, au, V, W, cF, ad, av, aw, cG, cH, cI, ax, cJ, cK, ae int32
	var cL, cM, cN, af, ag, ah, ai, cO, cP, cQ, f, g, h, i, j, k int32
	var l, n, o, cR, cS, cT, cU, cV, cW, u, cX, cY, cZ int32
	var c0, y, c1, H, p float64
	v = 0
	aW = m.G1
	if aW == 2 {
		goto f
	}
	q = l0
	ay = v
	X = v
	az = v
	I = v
	aA = v
	s = v
	z = v
	w = v
	y = float64(0)
g:
	ba = m.G1
	if ba == 2 {
		goto h
	}
	d = v
i:
	bh = m.G1
	if bh == 0 {
		goto j
	}
	L = ay
	A = az
	E = aA
k:
	bj = m.G1
	if L != 0 {
		goto l
	}
	aD = 1
m:
	if aD != 0 {
		goto n
	}
	Y = L
o:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	x = X
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	N = Y
s:
	bt = m.G1
	if N != 0 {
		goto t
	}
	aH = 1
u:
	if aH != 0 {
		goto v
	}
	Z = N
w:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	B = I
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	O = Z
A:
	bD = m.G1
	if O != 0 {
		goto B
	}
	aJ = 1
C:
	if aJ != 0 {
		goto D
	}
	P = O
E:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 5) != 0 {
		goto F
	}
	C = z
G:
	bL = m.G1
	if bL == 0 {
		goto H
	}
	aa = q
	Q = A
I:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 6) != 0 {
		goto J
	}
K:
	bO = m.G1
	if bO == 0 {
		goto L
	}
	ab = aa
	e = P
	F = w
	H = y
M:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 7) != 0 {
		goto N
	}
	c = ab
O:
	ct = m.G1
	if ct == 0 {
		goto P
	}
	T = e
	t = x
	D = Q
	J = s
Q:
	cz = m.G1
	if cz == 0 {
		goto R
	}
S:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 8) != 0 {
		goto T
	}
c:
	cC = m.G1
	if cC == 0 {
		goto U
	}
	U = T
	K = B
V:
	cD = m.G1
	if cD == 0 {
		goto W
	}
	au = U
	V = t
	W = K
X:
	cF = m.G1
	if cF == 0 {
		goto Y
	}
	aw = au
Z:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(d == 9) != 0 {
		goto aa
	}
ab:
	cI = m.G1
	if cI == 0 {
		goto ac
	}
	ax = aw
ad:
	cJ = m.G1
	if cJ|V&1 == 0 {
		goto ae
	}
	ae = D
af:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(d == 10) != 0 {
		goto ag
	}
ah:
	cN = m.G1
	if cN == 0 {
		goto ai
	}
	af = ax
	ag = V
	ah = ae
	ai = W
d:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(d == 11) != 0 {
		goto aj
	}
ak:
	cQ = m.G1
	if cQ == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 44
	a0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	c0 = *(*float64)(unsafe.Add(a, uint32(r)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	q = a1
	ay = a9
	X = a2
	az = a3
	I = a4
	aA = a5
	s = a6
	z = a7
	w = a8
	y = c0
	goto g
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = o
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = l
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = n
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 44
	m.StepsLeft = b
	return 0
h:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	d = bg
	goto i
j:
	aB = m.G0
	aC = aB - 16
	m.G0 = aC
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	L = bi
	A = aB
	E = aC
	goto k
l:
	aD = bj
	goto m
n:
	bk = m.G1
	aE = 0
	if base.B2i32(bk == aE)|base.B2i32(d == aE) != 0 {
		goto am
	}
	aj = L
an:
	bn = m.G1
	if bn == 0 {
		goto ao
	}
ap:
	Y = aj
	goto o
am:
	m.StepsLeft = b - 1
	bl = Fn7908(m, 16831751, 4)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		f = q
		g = L
		h = X
		i = A
		j = I
		k = s
		l = z
		n = w
		p = y
		o = 0
		goto a
	}
	aj = bl
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[0])) = aj
	goto ap
p:
	aF = 0
	m.StepsLeft = b - 1
	bp = Fn8594(m, q, Y, aF, aF)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bq = m.G1
	if bq == aG {
		f = q
		g = Y
		h = X
		i = A
		j = I
		k = s
		l = z
		n = w
		p = y
		o = aG
		goto a
	}
	x = bp
	goto q
r:
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	N = bs
	goto s
t:
	aH = bt
	goto u
v:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(d == 2) != 0 {
		goto aq
	}
	ak = N
ar:
	bx = m.G1
	if bx == 0 {
		goto as
	}
at:
	Z = ak
	goto w
aq:
	m.StepsLeft = b - 1
	bv = Fn7908(m, 16837712, 3)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		f = q
		g = N
		h = x
		i = A
		j = I
		k = s
		l = z
		n = w
		p = y
		o = 2
		goto a
	}
	ak = bv
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[1])) = ak
	goto at
x:
	aI = 0
	m.StepsLeft = b - 1
	bz = Fn8594(m, q, Z, aI, aI)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		f = q
		g = Z
		h = x
		i = A
		j = I
		k = s
		l = z
		n = w
		p = y
		o = 3
		goto a
	}
	B = bz
	goto y
z:
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	O = bC
	goto A
B:
	aJ = bD
	goto C
D:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 4) != 0 {
		goto au
	}
	al = O
av:
	bH = m.G1
	if bH == 0 {
		goto aw
	}
ax:
	P = al
	goto E
au:
	aK = 4
	m.StepsLeft = b - 1
	bF = Fn7908(m, 16781470, aK)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = q
		g = O
		h = x
		i = A
		j = B
		k = s
		l = z
		n = w
		p = y
		o = aK
		goto a
	}
	al = bF
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[2])) = al
	goto ax
F:
	aL = 0
	m.StepsLeft = b - 1
	bJ = Fn8594(m, q, P, aL, aL)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		f = q
		g = P
		h = x
		i = A
		j = B
		k = s
		l = z
		n = w
		p = y
		o = 5
		goto a
	}
	C = bJ
	goto G
H:
	aa = E + 8
	Q = E + 12
	goto I
J:
	m.StepsLeft = b - 1
	Fn344(m, x, float64(-1), Q, aa)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		f = aa
		g = P
		h = x
		i = Q
		j = B
		k = s
		l = C
		n = w
		p = y
		o = 6
		goto a
	}
	goto K
L:
	c1 = *(*float64)(unsafe.Add(a, _consts[3]))
	bP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bR = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = bR
	e = bQ
	F = bP
	H = c1
	goto M
N:
	am = 0
	bT = m.G1
	if bT == 2 {
		goto ay
	}
	an = ab
	ao = 36
	ac = 17199156
	aM = am
	aN = am
az:
	b3 = m.G1
	if b3 == 2 {
		goto aA
	}
	aO = am
aB:
	ca = m.G1
	if ca == 0 {
		goto aC
	}
	aq = aM
	ar = aN
aD:
	cf = m.G1
	aQ = 0
	if base.B2i32(cf == aQ)|base.B2i32(aO == aQ) != 0 {
		goto aE
	}
	aR = ac
aF:
	ci = m.G1
	if ci == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cs = m.G1
	if cs == 1 {
		f = ab
		g = e
		h = x
		i = Q
		j = B
		k = s
		l = C
		n = F
		p = H
		o = 7
		goto a
	}
	c = aS
	goto O
ay:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	an = bY
	ao = bZ
	ac = b0
	aM = b2
	aN = b1
	goto az
aH:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(S))) = an
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aq
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 20
	aS = 0
	goto e
aA:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aO = b9
	goto aB
aC:
	cb = m.G0
	ap = cb - 16
	m.G0 = ap
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aP
	cc = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+12)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+328)))
	aq = ce
	ar = ap
	goto aD
aE:
	m.StepsLeft = b - 1
	cg = Fn4443(m, aq, an, ao, ac)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto aH
	}
	aR = cg
	goto aF
aG:
	m.G0 = ar + 16
	aS = aR
	goto e
P:
	as = c + 20
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cu&1 == 0 {
		goto aI
	}
	at = as
aJ:
	if e == 0 {
		G = e
		goto b
	}
	if e&3 != 0 {
		G = e
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if cw&31 != 15 {
		G = e
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if cx != 3 {
		G = e
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e+12)))
	G = cy
b:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = G
	T = G
	t = at
	D = as
	J = base.B2i32(G == 0)
	goto Q
aI:
	cv = *(*int32)(unsafe.Add(a, uint32(as)))
	at = cv
	goto aJ
R:
	if J != 0 {
		goto c
	}
	if T&3 != 0 {
		goto c
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn4436(m, c, T)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		f = c
		g = T
		h = t
		i = D
		j = B
		k = J
		l = C
		n = F
		p = H
		o = 8
		goto a
	}
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(t))) = 4
	*(*float32)(unsafe.Add(a, uint32(t)+12)) = base.F32_demote_f64(H)
	aT = C << 16 & -131072
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aT | B<<21&-4194304
	U = aT
	K = base.B2i32(c == 0)
	goto V
W:
	if K != 0 {
		af = U
		ag = t
		ah = D
		ai = K
		goto d
	}
	if c&3 != 0 {
		af = U
		ag = t
		ah = D
		ai = K
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE&31 != 12 {
		af = U
		ag = t
		ah = D
		ai = K
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = aU & -2
	au = aV
	V = aU
	W = aV
	goto X
Y:
	ad = au
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 17199156 {
		ax = ad
		goto ad
	}
	av = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if av != 0 {
		ad = av
		goto aK
	}
	aw = av
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3988(m, W, 17199156)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		f = c
		g = aw
		h = V
		i = D
		j = W
		k = J
		l = C
		n = F
		p = H
		o = 9
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	ae = cK
	goto af
ag:
	m.StepsLeft = b - 1
	Fn349(m, ae, float64(2.299161e+06))
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		f = c
		g = ax
		h = V
		i = ae
		j = W
		k = J
		l = C
		n = F
		p = H
		o = 10
		goto a
	}
	goto ah
ai:
	m.G0 = E + 16
	m.StepsLeft = b
	return c
aj:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16870980)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = c
		g = af
		h = ag
		i = ah
		j = ai
		k = J
		l = C
		n = F
		p = H
		o = 11
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cW, cX, cY, cZ, c0, v, c1, c2, c3, c4, c5, c6, c7, c8, ah int32
	var O, d, b1, b2, a8, a9, A, c9, da, db, dc, dd, de, df, g, dg int32
	var dh, ba, c, ai, di, b3, b4, b5, dj, dk, bb, dl, dm, aj, bc, dn int32
	var b6, ak, B, bd, e, do, be, dp, dq, bf, dr, b7, ds, b8, dt, al int32
	var bg, i, du, P, dv, dw, dx, dy, dz, Q, dA, dB, dC, dD, dE, E int32
	var b9, bh, ca, F, dF, dG, dH, dI, dJ, dK, dL, R, dM, dN, cb, cc int32
	var am, C, dO, cd, dP, dQ, h, dR, G, dS, dT, ce, cf, bi, S, T int32
	var dU, an, bj, bk, dV, cg, dW, dX, ch, dY, dZ, bl, d0, ci, d1, bm int32
	var cj, ck, d2, d3, d4, ao, ap, aq, d5, d6, d7, ar, as, at, au, av int32
	var d8, d9, ea, eb, ec, ed, U, ee, ef, eg, cl, eh, s, ei, V, ej int32
	var ek, cm, cn, bn, aw, t, el, ax, bo, bp, em, en, eo, co, ep, cp int32
	var cq, eq, H, er, f, ay, es, et, eu, az, ev, ew, cr, bq, cs, ex int32
	var ey, ez, aA, aB, eA, ct, eB, eC, eD, eE, eF, br, eG, eH, eI, aC int32
	var aD, cu, eJ, eK, eL, eM, eN, eO, eP, cv, eQ, eR, cw, W, eS, cx int32
	var eT, eU, bs, eV, eW, eX, eY, cy, eZ, e0, cz, bt, e1, e2, e3, e4 int32
	var e5, e6, bu, e7, e8, e9, cA, fa, aE, fb, aF, fc, fd, cB, bv, cC int32
	var fe, ff, fg, aG, X, fh, bw, fi, fj, fk, fl, fm, Y, fn, fo, fp int32
	var fq, fr, u, Z, w, cD, I, fs, ft, fu, fv, fw, fx, fy, aa, fz int32
	var ab, fA, fB, bx, by, fC, cE, fD, fE, J, fF, cF, fG, x, ac, fH int32
	var fI, fJ, cG, fK, fL, cH, fM, bz, fN, fO, aH, fP, fQ, fR, cI, cJ int32
	var fS, ad, aI, aJ, fT, fU, fV, aK, aL, aM, aN, fW, fX, fY, fZ, f0 int32
	var f1, ae, f2, f3, f4, aO, f5, bA, f6, aP, bB, f7, bC, f8, f9, ga int32
	var gb, gc, bD, gd, ge, gf, aQ, cK, cL, gg, gh, gi, gj, gk, gl, gm int32
	var aR, gn, gp, bE, y, aS, gq, cM, gr, gs, K, gt, gu, aT, gv, gw int32
	var aU, aV, gx, cN, gy, gz, af, L, gA, gB, aW, gC, gD, gE, bF, bG int32
	var gF, bH, bI, bJ, bK, gG, gH, gI, gJ, gK, gL, bL, gM, gN, gO, cO int32
	var gP, cP, cQ, ag, N, gQ, aX, gR, cR, aY, cS, cT, gS, gT, bM, cU int32
	var aZ, a0, a1, gU, gV, gW, bN, gX, bO, bP, bQ, bR, bS, gY, gZ, g0 int32
	var cV, bT, a2, a3, a4, a5, g1, a6, g2, g3, g4, bU, g5, a7, bV, bW int32
	var bX, bY, bZ, b0, g6, g7, g8, j, k, l, n, o, p, q, r, g9 int32
	var ha, hb, hc, hd, he, z, hf, hg, hh int32
	var hi int64
	_ = fI
	D = 0
	cW = m.G1
	if cW == 2 {
		goto o
	}
	ah = l0
	O = l1
	d = l2
	b1 = D
	b2 = D
	a8 = D
	a9 = D
	A = D
p:
	c9 = m.G1
	if c9 == 2 {
		goto q
	}
	g = D
r:
	dg = m.G1
	if dg == 0 {
		goto s
	}
	c = b1
	ai = b2
t:
	di = m.G1
	b3 = 0
	if base.B2i32(di == b3)|base.B2i32(g == b3) != 0 {
		goto u
	}
v:
	dk = m.G1
	if dk == 0 {
		goto w
	}
	ak = ah
	B = ai
	bd = a8
	e = a9
x:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
z:
	dq = m.G1
	if dq == 0 {
		goto A
	}
	al = ak
	bg = O
	i = bd
B:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	s = al
D:
	ei = m.G1
	if ei != 0 {
		goto E
	}
	V = s & 3
F:
	ej = m.G1
	if ej == 0 {
		goto G
	}
	bn = V
	aw = B
	t = A
H:
	el = m.G1
	if el == 0 {
		goto I
	}
	bp = bn
J:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
L:
	eo = m.G1
	if eo == 0 {
		goto M
	}
	co = bp
N:
	ep = m.G1
	if ep == 0 {
		goto O
	}
	f = co
	ay = aw
P:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
R:
	eu = m.G1
	if eu != 0 {
		goto S
	}
	az = base.B2i32(d == 0)
T:
	ev = m.G1
	if ev == 0 {
		goto U
	}
	aA = az
	aB = ay
V:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
	aE = aA
X:
	fb = m.G1
	if fb != 0 {
		goto Y
	}
	aF = base.B2i32(aE != 2)
Z:
	fc = m.G1
	if fc == 0 {
		goto aa
	}
	aG = aE
	X = aF
ab:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
	bA = aG
ad:
	f6 = m.G1
	if f6 == 0 {
		cQ = bA
		ag = X
		N = 3
		goto ae
	}
	aP = bA
	bB = X
af:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	cP = i
ah:
	cQ = aP
	ag = bB
	N = cP
ae:
	gQ = m.G1
	if gQ == 0 {
		goto ai
	}
	aZ = cQ
	a0 = d
	a1 = e
aj:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(g == 8) != 0 {
		goto ak
	}
	bN = aZ
al:
	gX = m.G1
	if gX == 0 {
		bT = bN
		a2 = a0
		a3 = ag
		a4 = N
		a5 = a1
		goto h
	}
	bO = bN
	bP = a0
	bQ = ag
	bR = N
	bS = a1
am:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
	cV = bO
ao:
	bT = cV
	a2 = bP
	a3 = bQ
	a4 = bR
	a5 = bS
h:
	g1 = m.G1
	if g1 == 0 {
		goto ap
	}
	a6 = bT
aq:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(g == 10) != 0 {
		goto ar
	}
	bU = a6
as:
	g5 = m.G1
	if g5 == 0 {
		goto at
	}
	a7 = bU
	bV = f
	bW = a2
	bX = a3
	bY = a4
	bZ = a5
	b0 = t
i:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(g == 11) != 0 {
		goto au
	}
av:
	g8 = m.G1
	if g8 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 32
	c0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ah = c1
	O = c8
	d = c2
	b1 = c3
	b2 = c4
	a8 = c5
	a9 = c6
	A = c7
	goto p
a:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = r
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = q
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 32
	m.StepsLeft = b
	return 0
q:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	g = df
	goto r
s:
	dh = m.G0
	ba = dh - 48
	m.G0 = ba
	c = ba
	ai = ba + 40
	goto t
u:
	b4 = 0
	b5 = 1
	m.StepsLeft = b - 1
	Fn514(m, ai, ah, b4, b5)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == b5 {
		j = ah
		k = O
		l = d
		n = ai
		o = a8
		p = a9
		q = A
		r = b4
		goto a
	}
	goto v
w:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bb
	dl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dl
	if d == 0 {
		goto ax
	}
	aj = d
ay:
	bc = 32
	dn = base.B2i32(uint32(bc) < uint32(aj))
	if uint32(bc) < uint32(aj) {
		goto az
	}
	b6 = bc
aA:
	ak = b6
	B = c + 40
	bd = dn
	e = bb
	goto x
ax:
	dm = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	aj = dm * 9
	goto ay
az:
	b6 = aj
	goto aA
y:
	be = 1
	m.StepsLeft = b - 1
	Fn514(m, B, O, ak, be)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == be {
		j = ak
		k = O
		l = d
		n = B
		o = bd
		p = e
		q = A
		r = be
		goto a
	}
	goto z
A:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bf
	dr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dr
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	b8 = 9
	dt = base.I32_div_u_s((b7+ds)*b8+8, b8)
	al = dt
	bg = b7
	i = bf
	goto B
C:
	P = 0
	dv = m.G1
	if dv == 2 {
		goto aB
	}
	E = al
	b9 = P
	bh = P
	ca = P
	F = P
aC:
	dF = m.G1
	if dF == 2 {
		goto aD
	}
	R = P
aE:
	dM = m.G1
	if dM == 0 {
		goto aF
	}
	am = b9
	C = ca
aG:
	dO = m.G1
	cd = 0
	if base.B2i32(dO == cd)|base.B2i32(R == cd) != 0 {
		goto aH
	}
	h = bh
aI:
	dR = m.G1
	if dR != 0 {
		goto aJ
	}
	G = base.B2i32(h == 0)
aK:
	dS = m.G1
	if dS == 0 {
		goto aL
	}
	bi = G
	S = C
	T = F
aM:
	dU = m.G1
	if dU == 0 {
		goto aN
	}
	bk = bi
aO:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(R == 1) != 0 {
		goto aP
	}
aQ:
	dX = m.G1
	if dX == 0 {
		goto aR
	}
	ch = bk
aS:
	dY = m.G1
	dZ = m.G1
	if dZ != 0 {
		goto aT
	}
	bl = h + 20
	if T&1 != 0 {
		goto aU
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	ci = d0
aV:
	*(*int32)(unsafe.Add(a, uint32(ci))) = E
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	bm = bl
	cj = d1 & 8
aW:
	if cj != 0 {
		goto aX
	}
	ck = 1
aY:
	if ck != 0 {
		goto aZ
	}
a0:
	d4 = m.G1
	if d4 == 0 {
		goto a1
	}
	ao = bm
	ap = S
	aq = T
e:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(R == 3) != 0 {
		goto a2
	}
a3:
	d7 = m.G1
	if d7 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eh = m.G1
	if eh == 1 {
		j = al
		k = bg
		l = d
		n = B
		o = i
		p = e
		q = A
		r = 2
		goto a
	}
	s = cl
	goto D
aB:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 20
	dz = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	dB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	E = dA
	b9 = dB
	bh = dE
	ca = dC
	F = dD
	goto aC
b:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = av
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(U))) = E
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = au
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 20
	cl = 0
	goto j
aD:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	R = dL
	goto aE
aF:
	dN = *(*int32)(unsafe.Add(a, _consts[6]))
	cb = 1
	if uint32(E) <= uint32(cb) {
		goto a5
	}
	cc = E
a6:
	am = dN
	C = cc<<2 + 16
	goto aG
a5:
	cc = cb
	goto a6
aH:
	m.StepsLeft = b - 1
	dP = Fn4442(m, am, C, 17210864)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		ar = am
		as = bh
		at = C
		au = F
		av = 0
		goto b
	}
	h = dP
	goto aI
aJ:
	G = am
	goto aK
aL:
	if G != 0 {
		ao = G
		ap = C
		aq = F
		goto e
	}
	if h&3 != 0 {
		ao = G
		ap = C
		aq = F
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(h)))
	if dT&31 != 12 {
		ao = G
		ap = C
		aq = F
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cf = ce & -2
	bi = cf
	S = cf
	T = ce
	goto aM
aN:
	an = bi
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 17210864 {
		ch = an
		goto aS
	}
	bj = *(*int32)(unsafe.Add(a, uint32(an)+52))
	if bj != 0 {
		an = bj
		goto a7
	}
	bk = bj
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3988(m, S, 17210864)
	a = m.M
	b = m.StepsLeft
	cg = 1
	dW = m.G1
	if dW == cg {
		ar = bk
		as = h
		at = S
		au = T
		av = cg
		goto b
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bm = ch
	cj = E
	goto aW
aU:
	ci = bl
	goto aV
aX:
	ck = dY
	goto aY
aZ:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(R == 2) != 0 {
		goto a8
	}
a9:
	goto a0
a8:
	m.StepsLeft = b - 1
	Fn8400(m, h)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		ar = bm
		as = h
		at = S
		au = T
		av = 2
		goto b
	}
	goto a9
a1:
	cl = h
	goto j
a2:
	m.StepsLeft = b - 1
	Fn3989(m, h, 16851687)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		ar = ao
		as = h
		at = ap
		au = aq
		av = 3
		goto b
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	V = bg
	goto F
G:
	if V != 0 {
		a7 = s
		bV = V
		bW = d
		bX = B
		bY = i
		bZ = e
		b0 = A
		goto i
	}
	ek = *(*int32)(unsafe.Add(a, uint32(s)))
	if ek&31 != 12 {
		a7 = s
		bV = V
		bW = d
		bX = B
		bY = i
		bZ = e
		b0 = A
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cn = cm & -2
	bn = cn
	aw = cn
	t = cm
	goto H
I:
	ax = bn
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 17210864 {
		co = ax
		goto N
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	if bo != 0 {
		ax = bo
		goto ba
	}
	bp = bo
	goto J
K:
	m.StepsLeft = b - 1
	Fn3988(m, aw, 17210864)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		j = s
		k = bp
		l = d
		n = aw
		o = i
		p = e
		q = t
		r = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cp = s + 20
	cq = t & 1
	if cq == 0 {
		goto bb
	}
	H = cp
bc:
	er = 1
	*(*uint16)(unsafe.Add(a, uint32(H)+12)) = uint16(er)
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	f = H
	ay = cq
	goto P
bb:
	eq = *(*int32)(unsafe.Add(a, uint32(cp)))
	H = eq
	goto bc
Q:
	m.StepsLeft = b - 1
	Fn532(m, f, e, i)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		j = s
		k = f
		l = d
		n = ay
		o = i
		p = e
		q = t
		r = 4
		goto a
	}
	goto R
S:
	az = s
	goto T
U:
	if az != 0 {
		bO = az
		bP = d
		bQ = ay
		bR = i
		bS = e
		goto am
	}
	ew = m.G0
	cr = 16
	bq = ew - cr
	m.G0 = bq
	cs = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = cs
	ex = *(*int32)(unsafe.Add(a, uint32(cs+28)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+8)))
	m.G0 = bq + cr
	ez = *(*int32)(unsafe.Add(a, _consts[7]))
	aA = ey
	aB = ez
	goto V
W:
	ct = 0
	eB = m.G1
	if eB == 2 {
		goto bd
	}
	aC = aA
	aD = aB
	cu = ct
be:
	eJ = m.G1
	if eJ == 2 {
		goto bf
	}
	cv = ct
bg:
	eQ = m.G1
	if eQ == 0 {
		goto bh
	}
	W = cu
bi:
	eS = m.G1
	cx = 0
	if base.B2i32(eS == cx)|base.B2i32(cv == cx) != 0 {
		goto bj
	}
	bs = aC
bk:
	eV = m.G1
	if eV == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fa = m.G1
	if fa == 1 {
		j = aA
		k = f
		l = d
		n = aB
		o = i
		p = e
		q = t
		r = 5
		goto a
	}
	aE = cA
	goto X
bd:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 12
	eF = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(br)))
	eH = *(*int32)(unsafe.Add(a, uint32(br)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(br)+8))
	aC = eG
	aD = eH
	cu = eI
	goto be
bm:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aC
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = W
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 12
	cA = 0
	goto k
bf:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	cv = eP
	goto bg
bh:
	eR = m.G0
	cw = eR - 16
	m.G0 = cw
	W = cw
	goto bi
bj:
	m.StepsLeft = b - 1
	eT = Fn3990(m, aC, 18082768)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bm
	}
	bs = eT
	goto bk
bl:
	if aD == 3249 {
		goto bn
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bs+24)))
	cy = *(*int32)(unsafe.Add(a, uint32(eY+48)))
	if cy == 0 {
		bt = 2
		goto l
	}
	m.StepsLeft = b - 1
	eZ = Fn7943(m, cy, aD, W+12)
	a = m.M
	b = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if eZ != 0 {
		goto bo
	}
	cz = 2
bp:
	bt = cz
l:
	m.G0 = W + 16
	cA = bt
	goto k
bn:
	eW = *(*int32)(unsafe.Add(a, uint32(bs+24)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW+52)))
	bt = eX
	goto l
bo:
	cz = e0
	goto bp
Y:
	aF = aB
	goto Z
aa:
	if aF != 0 {
		aP = aE
		bB = aF
		goto af
	}
	fd = m.G0
	cB = 16
	bv = fd - cB
	m.G0 = bv
	cC = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = cC
	fe = *(*int32)(unsafe.Add(a, uint32(cC+28)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe+8)))
	m.G0 = bv + cB
	fg = *(*int32)(unsafe.Add(a, _consts[7]))
	aG = ff
	X = fg
	goto ab
ac:
	bw = 0
	fi = m.G1
	if fi == 2 {
		goto bq
	}
	u = aG
	Z = X
	w = 7
	cD = bw
	I = bw
br:
	fs = m.G1
	if fs == 2 {
		goto bs
	}
	aa = bw
bt:
	fz = m.G1
	if fz != 0 {
		goto bu
	}
	ab = base.B2i32(u == 0)
bv:
	fA = m.G1
	if fA == 0 {
		goto bw
	}
	by = ab
bx:
	fC = m.G1
	cE = 0
	if base.B2i32(fC == cE)|base.B2i32(aa == cE) != 0 {
		goto by
	}
	J = by
bz:
	fF = m.G1
	if fF == 0 {
		goto bA
	}
	x = u
	ac = I
bB:
	fH = m.G1
	if fH|ac == 0 {
		goto bC
	}
	fJ = m.G1
	if x != 0 {
		goto bD
	}
	cG = 1
bE:
	if cG != 0 {
		goto bF
	}
	aH = x
bG:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(aa == 2) != 0 {
		goto bH
	}
	cI = aH
bI:
	cJ = cI
bJ:
	fS = m.G1
	if fS == 0 {
		goto bK
	}
	ad = cJ
	aI = J
	aJ = ac
f:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(aa == 3) != 0 {
		goto bL
	}
bM:
	fV = m.G1
	if fV == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f5 = m.G1
	if f5 == 1 {
		j = aG
		k = f
		l = d
		n = X
		o = i
		p = e
		q = t
		r = 6
		goto a
	}
	bA = aO
	goto ad
bq:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 20
	fm = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(Y)))
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	u = fn
	Z = fr
	w = fo
	cD = fp
	I = fq
	goto br
d:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = aN
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aM
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 20
	aO = 0
	goto c
bs:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	aa = fy
	goto bt
bu:
	ab = cD
	goto bv
bw:
	if ab != 0 {
		ad = u
		aI = ab
		aJ = I
		goto f
	}
	if u&3 != 0 {
		ad = u
		aI = ab
		aJ = I
		goto f
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	bx = fB & 8
	if bx != 0 {
		ad = u
		aI = bx
		aJ = I
		goto f
	}
	by = bx
	goto bx
by:
	m.StepsLeft = b - 1
	fD = Fn3990(m, u, 18082768)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		aK = u
		aL = by
		aM = I
		aN = 0
		goto d
	}
	J = fD
	goto bz
bA:
	cF = *(*int32)(unsafe.Add(a, uint32(J+24)))
	if Z != 3249 {
		fG = *(*int32)(unsafe.Add(a, uint32(cF+48)))
		x = fG
		ac = base.B2i32(w != 2)
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cF+52))) = w
	aO = w
	goto c
bC:
	if x == 0 {
		cJ = x
		goto bJ
	}
	m.StepsLeft = b - 1
	fI = Fn7946(m, x, Z)
	a = m.M
	b = m.StepsLeft
	aO = w
	goto c
bD:
	cG = fJ
	goto bE
bF:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(aa == 1) != 0 {
		goto bO
	}
	bz = x
bP:
	fN = m.G1
	if fN == 0 {
		goto bQ
	}
bR:
	aH = bz
	goto bG
bO:
	m.StepsLeft = b - 1
	fL = Fn7938(m, 0)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fM = m.G1
	if fM == cH {
		aK = x
		aL = J
		aM = ac
		aN = cH
		goto d
	}
	bz = fL
	goto bP
bQ:
	fO = *(*int32)(unsafe.Add(a, uint32(J+24)))
	*(*int32)(unsafe.Add(a, uint32(fO+48))) = bz
	goto bR
bH:
	m.StepsLeft = b - 1
	fQ = Fn7944(m, aH, Z, w)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		aK = aH
		aL = J
		aM = ac
		aN = 2
		goto d
	}
	cI = fQ
	goto bI
bK:
	aO = w
	goto c
bL:
	m.StepsLeft = b - 1
	Fn4071(m, ad)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		aK = ad
		aL = aI
		aM = aJ
		aN = 3
		goto d
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bC = 0
	f8 = m.G1
	if f8 == 2 {
		goto bS
	}
	aQ = aP
	cK = bC
	cL = bC
bT:
	gg = m.G1
	if gg == 2 {
		goto bU
	}
	aR = bC
bV:
	gn = m.G1
	if gn == 0 {
		goto bW
	}
	y = cK
	aS = cL
bX:
	gq = m.G1
	cM = 0
	if base.B2i32(gq == cM)|base.B2i32(aR == cM) != 0 {
		goto bY
	}
	K = aQ
bZ:
	gt = m.G1
	if gt == 0 {
		goto b0
	}
	aT = aS
b1:
	gv = m.G1
	if gv == 0 {
		goto b2
	}
	aU = K
	aV = y
b3:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(aR == 1) != 0 {
		goto b4
	}
b5:
	gz = m.G1
	if gz == 0 {
		goto b6
	}
	af = aU
	L = aV
b7:
	gA = m.G1
	if gA == 0 {
		goto b8
	}
	aW = af
b9:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(aR == 2) != 0 {
		goto ca
	}
cb:
	gE = m.G1
	if gE == 0 {
		goto cc
	}
	bF = aW
	bG = L
m:
	gF = m.G1
	if gF == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gP = m.G1
	if gP == 1 {
		j = aP
		k = f
		l = d
		n = bB
		o = i
		p = e
		q = t
		r = 7
		goto a
	}
	cP = cO
	goto ah
bS:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 12
	gc = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(bD)))
	ge = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	aQ = gd
	cK = gf
	cL = ge
	goto bT
g:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = bK
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bH
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bJ
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 12
	cO = 0
	goto n
bU:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	aR = gm
	goto bV
bW:
	gp = m.G0
	bE = gp - 32
	m.G0 = bE
	y = bE
	aS = bE + 28
	goto bX
bY:
	m.StepsLeft = b - 1
	gr = Fn5895(m, aQ, aS)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		bH = aQ
		bI = y
		bJ = aS
		bK = 0
		goto g
	}
	K = gr
	goto bZ
b0:
	gu = *(*int32)(unsafe.Add(a, uint32(y)+28))
	aT = base.B2i32(gu == 0)
	goto b1
b2:
	if aT != 0 {
		af = K
		L = y
		goto b7
	}
	if 4294934527 < uint32(K) {
		bF = K
		bG = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = K
	gw = *(*int32)(unsafe.Add(a, _consts[8]))
	aU = gw
	aV = y + 16
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn3962(m, aU, 16975469, aV)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gy = m.G1
	if gy == cN {
		bH = aU
		bI = aV
		bJ = aT
		bK = cN
		goto g
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	if uint32(af) < 65536 {
		bF = af
		bG = L
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af
	gB = *(*int32)(unsafe.Add(a, _consts[8]))
	aW = gB
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn3962(m, aW, 16975522, L)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		bH = aW
		bI = L
		bJ = aT
		bK = 2
		goto g
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	m.G0 = bG + 32
	cO = bF & 65535
	goto n
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aX == 0 {
		bT = aX
		a2 = d
		a3 = ag
		a4 = N
		a5 = e
		goto h
	}
	gR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cR = gR*-9 + d
	if 10 <= uint32(aX) {
		goto ce
	}
	bM = cR
	cU = e
cf:
	aZ = bM + 8
	a0 = bM
	a1 = cU
	goto aj
ce:
	aY = aX
	cS = cR
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = cS - 1
	gS = base.B2i32(99 < uint32(aY))
	gT = base.I32_div_u_s(aY, int32(10))
	if 99 < uint32(aY) {
		aY = gT
		cS = cT
		goto cg
	}
	bM = cT
	cU = gS
	goto cf
ak:
	m.StepsLeft = b - 1
	gV = Fn522(m, f, N, aZ)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		j = aZ
		k = f
		l = a0
		n = ag
		o = N
		p = a1
		q = t
		r = 8
		goto a
	}
	bN = gV
	goto al
an:
	m.StepsLeft = b - 1
	gZ = Fn540(m, f, 0)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		j = bO
		k = f
		l = bP
		n = bQ
		o = bR
		p = bS
		q = t
		r = 9
		goto a
	}
	cV = gZ
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	hi = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hi
	a6 = c + 8
	goto aq
ar:
	m.StepsLeft = b - 1
	g3 = Fn511(m, a6)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		j = a6
		k = f
		l = a2
		n = a3
		o = a4
		p = a5
		q = t
		r = 10
		goto a
	}
	bU = g3
	goto as
at:
	m.G0 = c + 48
	m.StepsLeft = b
	return bU
au:
	m.StepsLeft = b - 1
	Fn3989(m, a7, 16851687)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		j = a7
		k = bV
		l = bW
		n = bX
		o = bY
		p = bZ
		q = b0
		r = 11
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn689(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, bp, bq, br, bs, bt, w, bu, bv, bw, bx, by, bz, bA, A, aG int32
	var aH, aI, aJ, aK, d, bB, bC, bD, bE, bF, bG, bH, e, bI, bJ, Y int32
	var bK, bL, bM, bN, n, Z, b, x, y, o, bO, aL, bP, bQ, bR, aq int32
	var bS, aM, aa, bT, aN, bU, bV, aO, bW, aP, aQ, ar, as, p, bX, aR int32
	var ab, I, bY, B, bZ, aS, b0, b1, J, b2, at, aT, aU, aV, b3, au int32
	var aW, av, ac, ad, K, L, b4, b5, b6, aw, b7, ax, ae, aX, N, ay int32
	var b8, C, af, aY, aZ, a0, a1, D, E, O, P, Q, b9, az, ca, a2 int32
	var a3, a4, F, R, r, s, t, cb, ag, cc, ah, cd, ce, a5, cf, ai int32
	var cg, ch, ci, a6, aj, G, cj, a7, ak, al, ck, q, cl, a8, cm, cn int32
	var u, co, S, am, a9, T, cp, aA, aB, aC, an, ao, cq, cr, cs, ba int32
	var H, U, V, W, ct, bb, ap, aD, aE, cu, cv, bc, X, bd, be, cw int32
	var cx, cy, bf, bg, cz, cA, bh, bi, bj, bk, bl, bm, bn, bo, cB, cC int32
	var aF, cD, cE, cF, f, g, h, i, j, k, l, cG, cH, cI, cJ, cK int32
	var cL, z, cM, cN, cO int32
	v = 0
	bp = m.G1
	if bp == 2 {
		goto e
	}
	A = l0
	aG = v
	aH = v
	aI = v
	aJ = v
	aK = v
	d = v
f:
	bB = m.G1
	if bB == 2 {
		goto g
	}
	e = v
h:
	bI = m.G1
	if bI == 0 {
		goto i
	}
	n = A
	Z = aG
	b = aH
	x = aI
	y = aJ
	o = aK
j:
	bO = m.G1
	aL = 0
	if base.B2i32(bO == aL)|base.B2i32(e == aL) != 0 {
		goto k
	}
l:
	bQ = m.G1
	if bQ == 0 {
		goto m
	}
	aq = Z
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
	aa = aq
p:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	ar = aa
	as = x
	p = y
t:
	bX = m.G1
	if bX == 0 {
		goto u
	}
	ab = ar
	I = as
v:
	bY = m.G1
	if bY == 0 {
		goto w
	}
	B = o
x:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	J = I
z:
	b2 = m.G1
	if b2 == 0 {
		goto A
	}
	aU = J
	aV = B
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	ac = ab
	ad = aU
	K = aV
	L = d
D:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	aw = p
F:
	b7 = m.G1
	if b7 == 0 {
		D = ac
		E = ad
		O = aw
		P = K
		Q = L
		goto b
	}
	ax = ac
	ae = ad
	aX = aw
	N = K
	ay = L
G:
	b8 = m.G1
	if b8 == 0 {
		goto H
	}
	aZ = ax
	a0 = ae
	a1 = aX
I:
	D = aZ
	E = a0
	O = a1
	P = N
	Q = ay
b:
	b9 = m.G1
	if b9 == 0 {
		goto J
	}
	a3 = D
	a4 = O
K:
	F = a3
	R = E
	r = a4
	s = P
	t = Q
d:
	cb = m.G1
	if cb != 0 {
		goto L
	}
	ag = base.B2i32(n&-3 == 0)
M:
	cc = m.G1
	if cc == 0 {
		goto N
	}
	ah = ag
O:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	a5 = ah
R:
	cf = m.G1
	if cf != 0 {
		goto S
	}
	ai = b + 8
T:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	ci = m.G1
	if ci == 0 {
		goto W
	}
	aj = ai
	G = R
X:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
	ak = aj
	al = F
Z:
	ck = m.G1
	if ck == 0 {
		goto aa
	}
	q = al
ab:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
	u = G
ad:
	co = m.G1
	if co == 0 {
		goto ae
	}
	a9 = q
	T = u
af:
	cp = m.G1
	if cp == 0 {
		goto ag
	}
	aC = ak
	an = a9
	ao = r
ah:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 7) != 0 {
		goto ai
	}
	ba = an
aj:
	H = aC
	U = ba
	V = T
	W = ao
c:
	ct = m.G1
	if ct == 0 {
		goto ak
	}
al:
	bb = H
	ap = U
	aD = V
	aE = W
am:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto an
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = bc
	bd = base.B2i32(bc == 0)
ao:
	if bd != 0 {
		goto ap
	}
	be = 1
aq:
	if be != 0 {
		goto ar
	}
	bg = X
as:
	cz = m.G1
	if cz == 0 {
		goto at
	}
	bj = bg
	bk = ap
	bl = aD
	bm = aE
	bn = s
	bo = t
au:
	cB = m.G1
	if cB == 0 {
		goto av
	}
	aF = bj
aw:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 9) != 0 {
		goto ax
	}
ay:
	cF = m.G1
	if cF == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 28
	bt = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	bv = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+20))
	by = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	A = bu
	aG = bA
	aH = bv
	aI = bw
	aJ = bz
	aK = bx
	d = by
	goto f
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = l
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = k
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 28
	m.StepsLeft = c
	return 0
g:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	e = bH
	goto h
i:
	bJ = m.G0
	Y = bJ - 4160
	m.G0 = Y
	base.MemoryFill(m, Y+12, int32(0), int32(4148))
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = bN
	Z = Y + 8
	b = Y
	x = bL
	y = bK
	o = bM
	goto j
k:
	m.StepsLeft = c - 1
	Fn692(m, Z, y, x, o, n)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		f = n
		g = Z
		h = x
		i = y
		j = o
		k = d
		l = 0
		goto a
	}
	goto l
m:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aq = base.B2i32(bR == 0)
	goto n
o:
	if aq == 0 {
		goto aA
	}
aB:
	aa = b + 8
	goto p
aA:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM != 0 {
		F = aM
		R = x
		r = y
		s = o
		t = d
		goto d
	}
	goto aB
q:
	m.StepsLeft = c - 1
	Fn4567(m, 504, aa)
	a = m.M
	c = m.StepsLeft
	aN = 1
	bU = m.G1
	if bU == aN {
		f = n
		g = aa
		h = x
		i = y
		j = o
		k = d
		l = aN
		goto a
	}
	goto r
s:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	bW = base.B2i32(aO&1 == 0)
	if aO&1 == 0 {
		F = bW
		R = x
		r = y
		s = o
		t = d
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aQ = aP + 3
	ar = base.B2i32(4096 <= uint32(aQ))
	as = aQ
	p = aP
	goto t
u:
	if ar != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
		ab = base.B2i32(aR == 0)
		I = aR
		goto v
	}
	D = p
	E = as
	O = p
	P = o
	Q = d
	goto b
w:
	if ab != 0 {
		aU = I
		aV = o
		goto B
	}
	B = b - -64
	goto x
y:
	aS = 1
	m.StepsLeft = c - 1
	b0 = Fn9797(m, B, aS, p, I)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == aS {
		f = n
		g = ab
		h = I
		i = p
		j = B
		k = d
		l = 2
		goto a
	}
	J = b0
	goto z
A:
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aT = base.B2i32(uint32(J) < uint32(at))
	if uint32(J) < uint32(at) {
		ax = at
		ae = J
		aX = aT
		N = B
		ay = d
		goto G
	}
	D = 0
	E = 3
	O = aT
	P = B
	Q = d
	goto b
C:
	au = 0
	aW = 3
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if av == au {
		D = au
		E = aW
		O = p
		P = av
		Q = d
		goto b
	}
	ac = au
	ad = aW
	K = av
	L = b - -64
	goto D
E:
	m.StepsLeft = c - 1
	b5 = Fn7534(m, K, L, p)
	a = m.M
	c = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		f = n
		g = ac
		h = ad
		i = p
		j = K
		k = L
		l = 3
		goto a
	}
	aw = b5
	goto F
H:
	C = ax - ae
	if C != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	af = C + 3
	aY = base.B2i32(4096 <= uint32(af))
	if 4096 <= uint32(af) {
		bj = n
		bk = C
		bl = af
		bm = aY
		bn = N
		bo = ay
		goto au
	}
	aZ = C
	a0 = af
	a1 = aY
	goto I
aC:
	base.MemoryCopy(m, N, ae+N, C)
	goto aD
J:
	az = b + 8 + D
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint8)(unsafe.Add(a, uint32(az)+58)) = uint8(ca)
	a2 = int32(*(*uint16)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(az)+56)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	a3 = az
	a4 = a2
	goto K
L:
	ag = n
	goto M
N:
	if ag != 0 {
		a5 = ag
		goto R
	}
	ah = b + 8
	goto O
P:
	m.StepsLeft = c - 1
	Fn7367(m, ah)
	a = m.M
	c = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		f = ah
		g = F
		h = R
		i = r
		j = s
		k = t
		l = 4
		goto a
	}
	goto Q
S:
	ai = a5
	goto T
U:
	m.StepsLeft = c - 1
	Fn4526(m, 506, ai)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		f = ai
		g = F
		h = R
		i = r
		j = s
		k = t
		l = 5
		goto a
	}
	goto V
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = base.B2i32(a6 == 0)
	G = a6
	goto X
Y:
	if aj != 0 {
		bb = aj
		ap = F
		aD = G
		aE = r
		goto am
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = a7
	al = base.B2i32(a7 == 0)
	goto Z
aa:
	if al != 0 {
		a9 = al
		T = G
		goto af
	}
	q = b - -64
	goto ab
ac:
	a8 = 1
	m.StepsLeft = c - 1
	cm = Fn9797(m, q, a8, G, ak)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == a8 {
		f = ak
		g = q
		h = G
		i = r
		j = s
		k = t
		l = 6
		goto a
	}
	u = cm
	goto ad
ae:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(S) <= uint32(u) {
		H = 0
		U = q
		V = u
		W = S
		goto c
	}
	am = S - u
	if am == 0 {
		H = am
		U = q
		V = u
		W = S
		goto c
	}
	base.MemoryCopy(m, q, q+u, am)
	H = am
	U = q
	V = u
	W = S
	goto c
ag:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aB == aA {
		H = aA
		U = aB
		V = T
		W = r
		goto c
	}
	aC = aA
	an = aB
	ao = b - -64
	goto ah
ai:
	m.StepsLeft = c - 1
	cr = Fn7534(m, an, ao, T)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		f = aC
		g = an
		h = T
		i = ao
		j = s
		k = t
		l = 7
		goto a
	}
	ba = cr
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto al
an:
	X = bb
	bd = ap
	goto ao
ap:
	be = cu
	goto aq
ar:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 8) != 0 {
		goto aE
	}
	bf = X
aF:
	bg = bf
	goto as
aE:
	m.StepsLeft = c - 1
	cx = Fn9788(m, X)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		f = X
		g = ap
		h = aD
		i = aE
		j = s
		k = t
		l = 8
		goto a
	}
	bf = cx
	goto aF
at:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + 4160
	if bh != 0 {
		goto aG
	}
	bi = cA
aH:
	m.StepsLeft = c
	return bi
aG:
	bi = bh
	goto aH
av:
	cC = *(*int32)(unsafe.Add(a, _consts[11]))
	aF = cC
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn3962(m, aF, 16829612, 0)
	a = m.M
	c = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		f = aF
		g = bk
		h = bl
		i = bm
		j = bn
		k = bo
		l = 9
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1043(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cN, cO, cP, cQ, cR, G, cS, cT, cU, cV, cW, cX, d, e, bA int32
	var aP, aQ, aR, cY, cZ, c0, c1, c2, c3, c4, f, c5, c6, aS, c, c7 int32
	var bB, bC, c8, c9, da, db, dc, bD, dd, de, g, bE, df, dg, dh, di int32
	var dj, dk, dl, H, dm, W, dn, aT, X, do, bF, aU, dp, bG, dq, dr int32
	var ds, bH, dt, x, du, dv, dw, bI, dx, Y, dy, dz, dA, aV, dB, dC int32
	var at, dD, dE, dF, aW, aX, dG, dH, aY, dI, dJ, dK, Z, aa, ab, dL int32
	var dM, dN, dO, dP, dQ, bJ, dR, dS, dT, bK, dU, t, dV, bL, v, au int32
	var dW, aZ, dX, bM, i, dY, bN, dZ, d0, d1, u, d2, bO, d3, d4, d5 int32
	var d6, d7, a0, d8, d9, ea, r, ac, ad, eb, ec, ed, ee, ef, eg, eh int32
	var I, ei, a1, ej, ek, bP, bQ, bR, a2, el, bS, em, en, eo, bT, ep int32
	var J, eq, er, av, es, et, bU, bV, eu, K, ev, ew, ex, bW, ey, ez int32
	var aw, eA, eB, eC, ax, eD, eE, a3, eF, eG, eH, ae, af, eI, eJ, eK int32
	var eL, eM, eN, a4, eO, eP, eQ, eR, eS, eT, a5, eU, eV, bX, bY, eW int32
	var ay, eX, bZ, eY, eZ, L, b0, e0, N, e1, e2, e3, e4, b1, a6, e5 int32
	var az, e6, a7, e7, e8, e9, fa, fb, aA, fc, fd, fe, ff, aB, a8, b2 int32
	var b3, fg, fh, fi, fj, fk, fl, fm, b4, fn, fo, fp, a9, ba, fq, b5 int32
	var fr, fs, b6, ft, fu, fv, fw, fx, fy, fz, aC, fA, fB, fC, b7, fD int32
	var aD, fE, aE, ag, fF, aF, fG, bb, fH, fI, fJ, fK, fL, b8, fM, fN int32
	var aG, b9, fO, fP, fQ, fR, fS, fT, fU, ca, fV, cb, y, cc, fW, fX int32
	var fY, cd, fZ, f0, bc, f1, ce, f2, f3, f4, f5, f6, f7, f8, cf, f9 int32
	var ga, gb, cg, gc, ch, bd, aH, gd, ci, ge, gf, gg, gh, gi, cj, gj int32
	var gk, h, ck, gl, gm, gn, gp, gq, gr, gs, O, gt, ah, gu, be, ai int32
	var gv, cl, bf, gw, cm, gx, gy, gz, cn, gA, z, gB, gC, gD, co, gE int32
	var aj, gF, gG, gH, bg, gI, gJ, aI, gK, gL, gM, bh, bi, gN, gO, bj int32
	var gP, gQ, gR, ak, al, am, gS, gT, gU, gV, gW, gX, cp, gY, gZ, g0 int32
	var cq, g1, j, g2, A, bk, cr, cs, P, Q, an, g3, g4, g5, g6, g7 int32
	var ct, g8, g9, ha, hb, hc, bl, hd, he, hf, s, ao, ap, hg, hh, hi int32
	var hj, hk, hl, hm, R, hn, bm, ho, hp, cu, cv, cw, bn, hq, cx, hr int32
	var hs, ht, cy, hu, S, hv, hw, aJ, hx, hy, cz, cA, hz, T, hA, hB int32
	var hC, cB, hD, hE, aK, hF, hG, hH, aL, hI, hJ, bo, hK, hL, hM, aq int32
	var ar, hN, hO, hP, hQ, hR, hS, bp, hT, hU, hV, hW, hX, as, w, bq int32
	var hY, cC, cD, cE, hZ, br, bs, bt, bu, aM, aN, h0, h1, h2, cF, h3 int32
	var cG, B, C, D, E, F, h4, cH, bv, bw, bx, by, h5, h6, aO, h7 int32
	var h8, h9, cI, cJ, cK, cL, cM, ia, ib, bz, ic, id, ie, k, l, n int32
	var o, p, q, ig, ih, ii, ij, ik, il, U, im, in, io int32
	var ip, iq int64
	V = 0
	cN = m.G1
	if cN == 2 {
		goto z
	}
	d = l0
	e = l1
	bA = V
	aP = V
	aQ = V
	aR = V
A:
	cY = m.G1
	if cY == 2 {
		goto B
	}
	f = V
C:
	c5 = m.G1
	if c5 == 0 {
		goto D
	}
	c = bA
E:
	c7 = m.G1
	bB = 0
	if base.B2i32(c7 == bB)|base.B2i32(f == bB) != 0 {
		goto F
	}
	t = aP
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	v = aQ
	au = aR
I:
	dW = m.G1
	if dW == 0 {
		goto J
	}
	i = au
K:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
M:
	d0 = m.G1
	if d0 == 0 {
		goto N
	}
	u = v
O:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
Q:
	eS = m.G1
	if eS == 0 {
		goto R
	}
	a5 = t
S:
	eU = m.G1
	if eU == 0 {
		goto T
	}
	ay = a5
U:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	L = e
W:
	b0 = 1
	e0 = m.G1
	if e0 != 0 {
		goto X
	}
	N = base.B2i32(L&b0 == 0)
Y:
	e1 = m.G1
	if N|e1 == 0 {
		a6 = L >> (uint(b0) % 32)
		goto Z
	}
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	b1 = L
ab:
	a6 = b1
Z:
	e5 = m.G1
	if e5 == 0 {
		goto ac
	}
	az = a6
ad:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 5) != 0 {
		goto ae
	}
	aD = az
af:
	fE = m.G1
	if fE == 0 {
		goto ag
	}
	aE = aD
	ag = N
g:
	fF = m.G1
	if fF != 0 {
		goto ah
	}
	aF = c + 44
ai:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
	ch = aF
ak:
	bd = ch
	aH = ag
al:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
	j = u
an:
	g2 = m.G1
	if g2 == 0 {
		goto ao
	}
	P = bd
	Q = aH
	an = i
ap:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
ar:
	g5 = m.G1
	if g5 == 0 {
		goto as
	}
at:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	hX = m.G1
	if hX == 0 {
		goto aw
	}
	bt = d
	bu = P
	aM = Q
	aN = an
ax:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
az:
	h2 = m.G1
	if h2 == 0 {
		goto aA
	}
	cG = bt
aB:
	B = cG
	C = bu
	D = aM
	E = j
	F = aN
b:
	h4 = m.G1
	if h4 == 0 {
		goto aC
	}
	cH = B
	bv = C
	bw = D
	bx = E
	by = F
aD:
	h5 = m.G1
	if h5 == 0 {
		goto aE
	}
	aO = cH
aF:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(f == 11) != 0 {
		goto aG
	}
aH:
	h9 = m.G1
	if h9 == 0 {
		goto aI
	}
	cI = aO
	cJ = bv
	cK = bw
	cL = bx
	cM = by
aJ:
	ia = m.G1
	if ia == 0 {
		goto aK
	}
	bz = cI
aL:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(f == 12) != 0 {
		goto aM
	}
aN:
	ie = m.G1
	if ie == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 24
	cR = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(G)))
	cT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(G)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = cS
	e = cX
	bA = cT
	aP = cU
	aQ = cV
	aR = cW
	goto A
a:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = q
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(U))) = k
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = p
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 24
	m.StepsLeft = b
	return 0
B:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f = c4
	goto C
D:
	c6 = m.G0
	aS = c6 + -64
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+44)) = e
	c = aS
	goto E
F:
	bC = 0
	c8 = m.G1
	if c8 == 2 {
		goto aP
	}
	g = d
	bE = bC
aQ:
	df = m.G1
	if df == 2 {
		goto aR
	}
	H = bC
aS:
	dm = m.G1
	if dm != 0 {
		goto aT
	}
	W = base.B2i32(g == 0)
aU:
	dn = m.G1
	if dn == 0 {
		goto aV
	}
	X = W
aW:
	do = m.G1
	if X != 0 {
		goto aX
	}
	bF = 1
aY:
	aU = 0
	dp = m.G1
	if base.B2i32(dp == aU)|base.B2i32(H == aU) != 0 {
		goto aZ
	}
	bG = aU
a0:
	if bG != 0 {
		goto a1
	}
a2:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(H == 1) != 0 {
		goto a3
	}
	x = X
a4:
	du = m.G1
	if du == 0 {
		goto a5
	}
	Y = x
h:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(H == 2) != 0 {
		goto a6
	}
a7:
	dA = m.G1
	if dA == 0 {
		goto a8
	}
	aV = Y
a9:
	dB = m.G1
	if dB == 0 {
		goto ba
	}
	at = g
bb:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(H == 3) != 0 {
		goto bc
	}
bd:
	dF = m.G1
	if dF == 0 {
		goto be
	}
	aW = at
	aX = aV
n:
	dG = m.G1
	if dG == 0 {
		goto bf
	}
	aY = aW
bg:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(H == 4) != 0 {
		goto bh
	}
bi:
	dK = m.G1
	if dK == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dU = m.G1
	if dU == 1 {
		k = d
		l = e
		n = aP
		o = aQ
		p = aR
		q = 0
		goto a
	}
	t = bK
	goto G
aP:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 8
	dc = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(bD)))
	de = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	g = dd
	bE = de
	goto aQ
c:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = ab
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Z
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aa
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 8
	bK = 0
	goto o
aR:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	H = dl
	goto aS
aT:
	W = bE
	goto aU
aV:
	if W != 0 {
		Y = W
		goto h
	}
	if g&3 != 0 {
		Y = W
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT&2048 != 0 {
		Y = aT
		goto h
	}
	X = base.B2i32(aT&16415 != 16389)
	goto aW
aX:
	bF = do
	goto aY
aZ:
	bG = bF
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn7533(m, g)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		Z = g
		aa = X
		ab = 0
		goto c
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	ds = Fn3990(m, g, 17315356)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dt = m.G1
	if dt == bH {
		Z = g
		aa = X
		ab = bH
		goto c
	}
	x = ds
	goto a4
a5:
	if x == 0 {
		aV = x
		goto a9
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if dv&1 == 0 {
		aW = g
		aX = x
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+16)))
	dx = base.B2i32(bI&1 == 0)
	if bI&1 == 0 {
		aW = dx
		aX = x
		goto n
	}
	bK = x
	goto o
a6:
	m.StepsLeft = b - 1
	Fn4072(m, g)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		Z = g
		aa = Y
		ab = 2
		goto c
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	dC = *(*int32)(unsafe.Add(a, _consts[11]))
	at = dC
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3962(m, at, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		Z = at
		aa = aV
		ab = 3
		goto c
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	dH = *(*int32)(unsafe.Add(a, _consts[11]))
	aY = dH
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn3962(m, aY, 16861819, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		Z = aY
		aa = aX
		ab = 4
		goto c
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	v = bL
	au = base.B2i32(bL == 2)
	goto I
J:
	if au != 0 {
		B = d
		C = e
		D = t
		E = v
		F = au
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aZ&2048 != 0 {
		cH = d
		bv = e
		bw = t
		bx = v
		by = aZ
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = v
	dX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dX
	bM = int32(uint32(aZ)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bM)
	i = bM
	goto K
L:
	m.StepsLeft = b - 1
	Fn7533(m, v)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dZ = m.G1
	if dZ == bN {
		k = d
		l = e
		n = t
		o = v
		p = i
		q = bN
		goto a
	}
	goto M
N:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d1
	ip = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ip
	u = c + 32
	goto O
P:
	bO = 0
	d3 = m.G1
	if d3 == 2 {
		goto bk
	}
	r = d
	ac = t
	ad = u
bl:
	eb = m.G1
	if eb == 2 {
		goto bm
	}
	I = bO
bn:
	ei = m.G1
	if ei != 0 {
		goto bo
	}
	a1 = base.B2i32(r == 0)
bp:
	ej = m.G1
	ek = m.G1
	if ek != 0 {
		goto bq
	}
	if a1 != 0 {
		K = r
		goto i
	}
	if r&3 != 0 {
		K = r
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if bP&2048 != 0 {
		K = r
		goto i
	}
	bQ = base.B2i32(bP&16415 != 16389)
br:
	if bQ != 0 {
		goto bs
	}
	bR = 1
bt:
	a2 = 0
	el = m.G1
	if base.B2i32(el == a2)|base.B2i32(I == a2) != 0 {
		goto bu
	}
	bS = a2
bv:
	if bS != 0 {
		goto bw
	}
bx:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(I == 1) != 0 {
		goto by
	}
	J = r
bz:
	eq = m.G1
	if eq == 0 {
		goto bA
	}
	K = J
i:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(I == 2) != 0 {
		goto bB
	}
bC:
	ex = m.G1
	if ex == 0 {
		goto bD
	}
	bW = K
bE:
	ey = m.G1
	if ey == 0 {
		goto bF
	}
	aw = bW
bG:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(I == 3) != 0 {
		goto bH
	}
bI:
	eC = m.G1
	if eC == 0 {
		goto bJ
	}
	ax = aw
j:
	eD = m.G1
	if eD == 0 {
		goto bK
	}
	a3 = ax
bL:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(I == 4) != 0 {
		goto bM
	}
bN:
	eH = m.G1
	if eH == 0 {
		goto bO
	}
p:
	eR = m.G1
	if eR == 1 {
		k = d
		l = e
		n = t
		o = u
		p = i
		q = 2
		goto a
	}
	goto Q
bk:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	d9 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	r = d8
	ac = d9
	ad = ea
	goto bl
d:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = af
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ae
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = ad
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	goto p
bm:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	I = eh
	goto bn
bo:
	a1 = bO
	goto bp
bq:
	bQ = a1
	goto br
bs:
	bR = ej
	goto bt
bu:
	bS = bR
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn7533(m, r)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		ae = r
		af = 0
		goto d
	}
	goto bx
by:
	m.StepsLeft = b - 1
	eo = Fn3990(m, r, 17315356)
	a = m.M
	b = m.StepsLeft
	bT = 1
	ep = m.G1
	if ep == bT {
		ae = r
		af = bT
		goto d
	}
	J = eo
	goto bz
bA:
	if J == 0 {
		bW = J
		goto bE
	}
	er = base.B2i32(J != ac)
	if J != ac {
		ax = er
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if av == 2 {
		goto q
	}
	es = *(*int32)(unsafe.Add(a, uint32(ac)))
	if es != av {
		ax = av
		goto j
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if et != 1 {
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eu = base.B2i32(bU != bV)
	if bU != bV {
		ax = eu
		goto j
	}
q:
	goto p
bB:
	m.StepsLeft = b - 1
	Fn4072(m, K)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		ae = K
		af = 2
		goto d
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	ez = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = ez
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn3962(m, aw, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		ae = aw
		af = 3
		goto d
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	eE = *(*int32)(unsafe.Add(a, _consts[11]))
	a3 = eE
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn3962(m, a3, 16901027, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		ae = a3
		af = 4
		goto d
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	if eT == 2 {
		B = d
		C = e
		D = t
		E = u
		F = i
		goto b
	}
	if e == 2 {
		B = d
		C = e
		D = t
		E = u
		F = i
		goto b
	}
	a5 = e & 1
	goto S
T:
	if a5 == 0 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 511
	ay = c + 16
	goto U
bP:
	eV = base.B2i32(e == 0)
	if e == 0 {
		aE = e
		ag = eV
		goto g
	}
	bX = e & 2
	if bX != 0 {
		aE = e
		ag = bX
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	eW = base.B2i32(bY&31 != 10)
	if bY&31 != 10 {
		aE = e
		ag = eW
		goto g
	}
	goto bQ
V:
	bZ = 1
	m.StepsLeft = b - 1
	eY = Fn8594(m, e, 38, bZ, ay)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == bZ {
		k = d
		l = e
		n = ay
		o = u
		p = i
		q = 3
		goto a
	}
	L = eY
	goto W
X:
	N = ay
	goto Y
aa:
	m.StepsLeft = b - 1
	e3 = Fn5870(m, L)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		k = d
		l = L
		n = N
		o = u
		p = i
		q = 4
		goto a
	}
	b1 = e3
	goto ab
ac:
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(a6)
	az = c + 48
	goto ad
ae:
	a7 = 0
	e7 = m.G1
	if e7 == 2 {
		goto bR
	}
	aB = az
	a8 = 1
	b2 = a7
	b3 = a7
bS:
	fg = m.G1
	if fg == 2 {
		goto bT
	}
	b4 = a7
bU:
	fn = m.G1
	if fn == 0 {
		goto bV
	}
	a9 = b2
	ba = b3
bW:
	fq = m.G1
	b5 = 0
	if base.B2i32(fq == b5)|base.B2i32(b4 == b5) != 0 {
		goto bX
	}
	b6 = aB
bY:
	ft = m.G1
	if ft == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fD = m.G1
	if fD == 1 {
		k = d
		l = az
		n = N
		o = u
		p = i
		q = 5
		goto a
	}
	aD = b7
	goto af
bR:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 16
	fb = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(aA)))
	fd = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = fc
	a8 = fd
	b2 = ff
	b3 = fe
	goto bS
b0:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = a9
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	b7 = 0
	goto r
bT:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	b4 = fm
	goto bU
bV:
	fo = *(*int32)(unsafe.Add(a, _consts[12]))
	fp = *(*int32)(unsafe.Add(a, _consts[13]))
	a9 = fp
	ba = fo
	goto bW
bX:
	m.StepsLeft = b - 1
	fr = Fn7496(m, a9, aB, a8, ba)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto b0
	}
	b6 = fr
	goto bY
bZ:
	b7 = b6
	goto r
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aD
	bd = aD
	aH = N
	goto al
ah:
	aF = aE
	goto ai
aj:
	bb = 0
	fH = m.G1
	if fH == 2 {
		goto b1
	}
	aG = aF
	b9 = bb
b2:
	fO = m.G1
	if fO == 2 {
		goto b3
	}
	ca = bb
b4:
	fV = m.G1
	if fV == 0 {
		goto b5
	}
	y = b9
	cc = bb
b6:
	fW = m.G1
	if fW == 0 {
		goto b7
	}
b8:
	fY = m.G1
	cd = 0
	if base.B2i32(fY == cd)|base.B2i32(ca == cd) != 0 {
		goto b9
	}
	bc = y
ca:
	f1 = m.G1
	if f1 == 0 {
		goto cb
	}
cc:
	ce = bc
cd:
	f2 = m.G1
	if f2 == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gc = m.G1
	if gc == 1 {
		k = d
		l = aF
		n = ag
		o = u
		p = i
		q = 6
		goto a
	}
	ch = cg
	goto ak
b1:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 8
	fL = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(b8)))
	fN = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aG = fM
	b9 = fN
	goto b2
cf:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aG
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = y
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 8
	cg = 0
	goto s
b3:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ca = fU
	goto b4
b5:
	cb = *(*int32)(unsafe.Add(a, uint32(aG)))
	y = cb
	cc = base.B2i32(cb == 0)
	goto b6
b7:
	if cc != 0 {
		goto t
	}
	if y&3 != 0 {
		goto t
	}
	fX = *(*int32)(unsafe.Add(a, uint32(y)))
	if fX&31 == 5 {
		ce = y
		goto cd
	}
t:
	goto b8
b9:
	m.StepsLeft = b - 1
	fZ = Fn6063(m, y, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto cf
	}
	bc = fZ
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bc
	goto cc
ce:
	cg = ce
	goto s
am:
	ci = 0
	ge = m.G1
	if ge == 2 {
		goto cg
	}
	h = d
	ck = ci
ch:
	gl = m.G1
	if gl == 2 {
		goto ci
	}
	O = ci
cj:
	gt = m.G1
	if gt != 0 {
		goto ck
	}
	ah = base.B2i32(h == 0)
cl:
	gu = m.G1
	if gu == 0 {
		goto cm
	}
	ai = ah
cn:
	gv = m.G1
	if ai != 0 {
		goto co
	}
	cl = 1
cp:
	bf = 0
	gw = m.G1
	if base.B2i32(gw == bf)|base.B2i32(O == bf) != 0 {
		goto cq
	}
	cm = bf
cr:
	if cm != 0 {
		goto cs
	}
ct:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(O == 1) != 0 {
		goto cu
	}
	z = ai
cv:
	gB = m.G1
	if gB == 0 {
		goto cw
	}
	aj = z
k:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(O == 2) != 0 {
		goto cx
	}
cy:
	gH = m.G1
	if gH == 0 {
		goto cz
	}
	bg = aj
cA:
	gI = m.G1
	if gI == 0 {
		goto cB
	}
	aI = h
cC:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(O == 3) != 0 {
		goto cD
	}
cE:
	gM = m.G1
	if gM == 0 {
		goto cF
	}
	bh = aI
	bi = bg
u:
	gN = m.G1
	if gN == 0 {
		goto cG
	}
	bj = bh
cH:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(O == 4) != 0 {
		goto cI
	}
cJ:
	gR = m.G1
	if gR == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	g1 = m.G1
	if g1 == 1 {
		k = d
		l = bd
		n = aH
		o = u
		p = i
		q = 7
		goto a
	}
	j = cq
	goto an
cg:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 8
	gi = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(cj)))
	gk = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	h = gj
	ck = gk
	goto ch
e:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = am
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ak
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = al
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 8
	cq = 0
	goto v
ci:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	O = gs
	goto cj
ck:
	ah = ck
	goto cl
cm:
	if ah != 0 {
		aj = ah
		goto k
	}
	if h&3 != 0 {
		aj = ah
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if be&2048 != 0 {
		aj = be
		goto k
	}
	ai = base.B2i32(be&16415 != 16389)
	goto cn
co:
	cl = gv
	goto cp
cq:
	cm = cl
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn7533(m, h)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		ak = h
		al = ai
		am = 0
		goto e
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	gz = Fn3990(m, h, 17315356)
	a = m.M
	b = m.StepsLeft
	cn = 1
	gA = m.G1
	if gA == cn {
		ak = h
		al = ai
		am = cn
		goto e
	}
	z = gz
	goto cv
cw:
	if z == 0 {
		bg = z
		goto cA
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if gC&1 == 0 {
		bh = h
		bi = z
		goto u
	}
	gD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(gD)+16)))
	gE = base.B2i32(co&1 == 0)
	if co&1 == 0 {
		bh = gE
		bi = z
		goto u
	}
	cq = z
	goto v
cx:
	m.StepsLeft = b - 1
	Fn4072(m, h)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		ak = h
		al = aj
		am = 2
		goto e
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	gJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aI = gJ
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn3962(m, aI, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		ak = aI
		al = bg
		am = 3
		goto e
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	gO = *(*int32)(unsafe.Add(a, _consts[11]))
	bj = gO
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn3962(m, bj, 16861819, 0)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		ak = bj
		al = bi
		am = 4
		goto e
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A == 2 {
		B = d
		C = A
		D = aH
		E = j
		F = i
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if bk&2048 != 0 {
		cI = d
		cJ = A
		cK = bk
		cL = j
		cM = i
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	cr = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cr
	cs = int32(uint32(bk)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(cs)
	P = A
	Q = cs
	an = cr
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn7533(m, P)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		k = d
		l = P
		n = Q
		o = j
		p = an
		q = 8
		goto a
	}
	goto ar
as:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g6
	iq = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = iq
	goto at
au:
	ct = 0
	g8 = m.G1
	if g8 == 2 {
		goto cL
	}
	s = d
	ao = j
	ap = c
cM:
	hg = m.G1
	if hg == 2 {
		goto cN
	}
	R = ct
cO:
	hn = m.G1
	if hn != 0 {
		goto cP
	}
	bm = base.B2i32(s == 0)
cQ:
	ho = m.G1
	hp = m.G1
	if hp != 0 {
		goto cR
	}
	if bm != 0 {
		T = s
		goto l
	}
	if s&3 != 0 {
		T = s
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if cu&2048 != 0 {
		T = s
		goto l
	}
	cv = base.B2i32(cu&16415 != 16389)
cS:
	if cv != 0 {
		goto cT
	}
	cw = 1
cU:
	bn = 0
	hq = m.G1
	if base.B2i32(hq == bn)|base.B2i32(R == bn) != 0 {
		goto cV
	}
	cx = bn
cW:
	if cx != 0 {
		goto cX
	}
cY:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(R == 1) != 0 {
		goto cZ
	}
	S = s
c0:
	hv = m.G1
	if hv == 0 {
		goto c1
	}
	T = S
l:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(R == 2) != 0 {
		goto c2
	}
c3:
	hC = m.G1
	if hC == 0 {
		goto c4
	}
	cB = T
c5:
	hD = m.G1
	if hD == 0 {
		goto c6
	}
	aK = cB
c7:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(R == 3) != 0 {
		goto c8
	}
c9:
	hH = m.G1
	if hH == 0 {
		goto da
	}
	aL = aK
m:
	hI = m.G1
	if hI == 0 {
		goto db
	}
	bo = aL
dc:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(R == 4) != 0 {
		goto dd
	}
de:
	hM = m.G1
	if hM == 0 {
		goto df
	}
w:
	hW = m.G1
	if hW == 1 {
		k = d
		l = P
		n = Q
		o = j
		p = an
		q = 9
		goto a
	}
	goto av
cL:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 12
	hc = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(bl)))
	he = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	s = hd
	ao = he
	ap = hf
	goto cM
f:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = ar
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aq
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = ap
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 12
	goto w
cN:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	R = hm
	goto cO
cP:
	bm = ct
	goto cQ
cR:
	cv = bm
	goto cS
cT:
	cw = ho
	goto cU
cV:
	cx = cw
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn7533(m, s)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		aq = s
		ar = 0
		goto f
	}
	goto cY
cZ:
	m.StepsLeft = b - 1
	ht = Fn3990(m, s, 17315356)
	a = m.M
	b = m.StepsLeft
	cy = 1
	hu = m.G1
	if hu == cy {
		aq = s
		ar = cy
		goto f
	}
	S = ht
	goto c0
c1:
	if S == 0 {
		cB = S
		goto c5
	}
	hw = base.B2i32(S != ao)
	if S != ao {
		aL = hw
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aJ == 2 {
		goto x
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if hx != aJ {
		aL = aJ
		goto m
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if hy != 1 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	hz = base.B2i32(cz != cA)
	if cz != cA {
		aL = hz
		goto m
	}
x:
	goto w
c2:
	m.StepsLeft = b - 1
	Fn4072(m, T)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		aq = T
		ar = 2
		goto f
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	hE = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = hE
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn3962(m, aK, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		aq = aK
		ar = 3
		goto f
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	hJ = *(*int32)(unsafe.Add(a, _consts[11]))
	bo = hJ
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn3962(m, bo, 16901027, 0)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		aq = bo
		ar = 4
		goto f
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if as == 2 {
		B = as
		C = P
		D = Q
		E = j
		F = an
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = w
	bq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bq <= 0 {
		B = as
		C = w
		D = Q
		E = j
		F = bq
		goto b
	}
	hY = base.B2i32(as == w)
	if as == w {
		br = hY
		bs = 0
		goto y
	}
	cC = w + 16
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	cE = base.B2i32(cD&32 == 0)
	if cD&32 == 0 {
		br = cE
		bs = cC
		goto y
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cC)))
	br = cE
	bs = hZ
y:
	bt = br
	bu = w
	aM = bs
	aN = bq
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1071(m, j, aM, aN)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		k = bt
		l = bu
		n = aM
		o = j
		p = aN
		q = 10
		goto a
	}
	goto az
aA:
	cF = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cF
	h3 = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = h3
	goto aB
aC:
	m.G0 = c - -64
	m.StepsLeft = b
	return 2
aE:
	h6 = *(*int32)(unsafe.Add(a, _consts[11]))
	aO = h6
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3962(m, aO, 16859800, 0)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		k = aO
		l = bv
		n = bw
		o = bx
		p = by
		q = 11
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	ib = *(*int32)(unsafe.Add(a, _consts[11]))
	bz = ib
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3962(m, bz, 16859800, 0)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		k = bz
		l = cJ
		n = cK
		o = cL
		p = cM
		q = 12
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var T, aG, aH, aI, aJ, aK, f, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, c, z, h, k, A, B, U, V, ai, aj, aV, aW, aX, aY, aZ int32
	var a0, a1, l, a2, w, W, a3, a4, i, ak, al, am, an, a5, ao, ap int32
	var aq, C, ar, X, Y, a6, j, x, D, E, F, G, Z, a7, as, at int32
	var a8, a9, b, ba, au, aa, ab, ac, bb, bc, bd, H, I, n, be, bf int32
	var av, bg, ad, bh, bi, bj, bk, J, K, L, bl, aw, bm, bn, ae, bo int32
	var bp, bq, br, N, y, O, bs, bt, bu, af, bv, ax, bw, bx, P, Q int32
	var R, by, ay, bz, bA, o, bB, az, bC, S, ag, bD, bE, bF, aA, ah int32
	var bG, bH, bI, aB, bJ, aC, aD, bK, bL, aE, bM, aF, e, bN, p, q int32
	var r, s, t, u, v, bO, bP, bQ, bR, bS, bT, g, bU, bV, bW int32
	T = 0
	aG = m.G1
	if aG == 2 {
		goto d
	}
	c = l0
	z = l1
	h = l2
	k = l3
	A = l4
	B = l5
	U = l6
	V = 8
	ai = T
	aj = T
e:
	aV = m.G1
	if aV == 2 {
		goto f
	}
	l = T
g:
	a2 = m.G1
	if a2 == 0 {
		goto h
	}
	w = ai
	W = aj
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	j = z
	x = h
	D = B
	E = U
	F = V
	G = w
	Z = W
k:
	a7 = m.G1
	as = 0
	if base.B2i32(a7 == as)|base.B2i32(l == as) != 0 {
		goto l
	}
	b = D
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	H = x
	I = F
	n = G
o:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	ad = I
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	J = H
	K = E
	L = ad
s:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 2) != 0 {
		goto t
	}
	ae = L
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	N = J
	y = K
	O = ae
w:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(l == 3) != 0 {
		goto x
	}
	af = n
y:
	bv = m.G1
	if bv == 0 {
		goto z
	}
	P = N
	Q = O
	R = af
A:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 4) != 0 {
		goto B
	}
	o = R
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	S = P
	ag = Q
E:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	ah = j
G:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(l == 5) != 0 {
		goto H
	}
	aB = c
I:
	bJ = m.G1
	if bJ == 0 {
		goto J
	}
	aC = aB
	aD = ah
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	aF = o
M:
	e = aF
a:
	bN = m.G1
	if bN == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 40
	aK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aL
	z = aU
	h = aN
	k = aO
	A = aP
	B = aQ
	U = aR
	V = aM
	ai = aS
	aj = aT
	goto e
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = v
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = Z
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 40
	m.StepsLeft = d
	return 0
f:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	l = a1
	goto g
h:
	w = -6
	W = base.B2i32(B == 0)
	goto i
j:
	if W != 0 {
		e = w
		goto a
	}
	if U != 56 {
		e = w
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a4 != 49 {
		e = w
		goto a
	}
	i = -2
	if c == 0 {
		e = i
		goto a
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if al == ak {
		goto O
	}
	an = al
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if a5 == 0 {
		goto Q
	}
R:
	if h < 0 {
		goto S
	}
	if uint32(h) < 16 {
		goto T
	}
	ap = 2
	aq = h - 16
U:
	C = aq
	ar = ap
	X = 1
V:
	if 4 < uint32(A) {
		e = i
		goto a
	}
	if z == -1 {
		goto W
	}
	Y = z
X:
	if 9 < uint32(Y) {
		e = i
		goto a
	}
	if V != 8 {
		e = i
		goto a
	}
	if uint32(k-10) < 4294967287 {
		e = i
		goto a
	}
	if uint32(C-16) < 4294967288 {
		e = i
		goto a
	}
	if X&base.B2i32(C == 8) != 0 {
		e = i
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	j = Y
	x = C
	D = an
	E = X
	F = a6
	G = -4
	Z = ar
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	am = 814
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am
	an = am
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 815
	goto R
S:
	if uint32(h) < 4294967281 {
		e = i
		goto a
	}
	ao = 0
	ap = ao
	aq = ao - h
	goto U
T:
	C = h
	ar = 1
	X = 0
	goto V
W:
	Y = 6
	goto X
l:
	at = 1
	m.StepsLeft = d - 1
	a8 = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, F, at, 5828)
	a = m.M
	d = m.StepsLeft
	a9 = m.G1
	if a9 == at {
		p = j
		q = x
		r = D
		s = E
		t = F
		u = G
		v = 0
		goto b
	}
	b = a8
	goto m
n:
	if b == 0 {
		e = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k + 7
	au = int32(128) << (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	if x == 8 {
		goto Y
	}
	aa = x
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au - ab
	ac = ab << (uint(aa) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	bb = base.I32_div_u_s((k+9)&255, int32(3))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac - ab
	bc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = bd
	I = bc
	n = ac
	goto o
Y:
	aa = 9
	goto Z
p:
	m.StepsLeft = d - 1
	bf = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, I, n, 2)
	a = m.M
	d = m.StepsLeft
	av = 1
	bg = m.G1
	if bg == av {
		p = j
		q = H
		r = b
		s = E
		t = I
		u = n
		v = av
		goto b
	}
	ad = bf
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	bi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	J = bk
	K = bi
	L = bj
	goto s
t:
	aw = 2
	m.StepsLeft = d - 1
	bm = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, L, J, aw)
	a = m.M
	d = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		p = j
		q = J
		r = b
		s = K
		t = L
		u = n
		v = aw
		goto b
	}
	ae = bm
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	bp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = br
	y = bp
	O = bq
	goto w
x:
	m.StepsLeft = d - 1
	bt = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, O, N, 2)
	a = m.M
	d = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		p = j
		q = N
		r = b
		s = y
		t = O
		u = n
		v = 3
		goto b
	}
	af = bt
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	ax = int32(64) << (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ax
	bw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = bx
	Q = bw
	R = ax
	goto A
B:
	ay = 4
	m.StepsLeft = d - 1
	bz = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, Q, R, ay)
	a = m.M
	d = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		p = j
		q = P
		r = b
		s = y
		t = Q
		u = R
		v = ay
		goto b
	}
	o = bz
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	az = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az << 2
	bC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = az
	ag = base.B2i32(bC == 0)
	goto E
F:
	if ag != 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bE == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bF == 0 {
		goto c
	}
	if o != 0 {
		aC = c
		aD = j
		goto K
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 666
	aA = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA
	ah = aA
	goto G
H:
	m.StepsLeft = d - 1
	bH = Fn1225(m, c)
	a = m.M
	d = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		p = ah
		q = S
		r = b
		s = y
		t = ag
		u = o
		v = 5
		goto b
	}
	aB = bH
	goto I
J:
	m.StepsLeft = d
	return -4
L:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	bL = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = S + o
	aE = 3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = S*aE - aE
	m.StepsLeft = d - 1
	bM = Fn1226(m, aC)
	a = m.M
	d = m.StepsLeft
	aF = bM
	goto M
N:
	m.StepsLeft = d
	return e
}
func Fn1227(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var v, e1, bb, e2, ap, aq, e3, bc, bd, e4, e5, V, e6, e7, J, be int32
	var e8, bf, j, bg, bh, bi, W, bj, bk, bl, bm, bn, bo, w, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var e9, bH, bI, bJ, bK, X, bL, bM, bN, bO, bP, bQ, x, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, Y, b8 int32
	var l, Z, b9, c, fa, g, fb, fc, fd, ca, B, C, cb, fe, ar, as int32
	var cc, cd, ce, at, cf, cg, ch, ci, cj, au, i, ff, ck, fg, cl, fh int32
	var cm, fi, cn, fj, co, fk, cp, fl, cq, fm, cr, fn, cs, fo, ct, fp int32
	var cu, fq, cv, fr, cw, fs, cx, ft, cy, fu, av, cz, cA, cB, aa, ab int32
	var cC, aw, D, cD, cE, cF, cG, h, cH, cI, cJ, fv, cK, fw, cL, fx int32
	var cM, fy, cN, fz, cO, fA, cP, fB, cQ, fC, cR, fD, cS, fE, cT, fF int32
	var cU, fG, cV, fH, cW, fI, cX, fJ, cY, cZ, fK, ac, ax, c0, c1, ad int32
	var ay, K, az, aA, c2, c3, c4, aB, c5, c6, c7, aC, c8, c9, fL, aD int32
	var da, db, dc, dd, aE, aF, de, E, df, dg, fM, dh, fN, di, fO, dj int32
	var fP, aG, dk, dl, dm, L, aH, dn, fQ, do, dp, aI, dq, dr, ds, aJ int32
	var dt, du, fR, aK, dv, dw, dx, dy, aL, aM, dz, F, dA, dB, fS, dC int32
	var fT, dD, fU, dE, fV, aN, dF, dG, dH, aO, aP, dI, fW, fX, dJ, dK int32
	var dL, aQ, fY, p, ae, fZ, f0, aR, dM, dN, dO, f1, aS, f2, aT, dP int32
	var dQ, f3, f4, aU, dR, dS, dT, f5, f6, dU, G, y, H, aV, dV, dW int32
	var z, dX, dY, dZ, d0, d1, f7, af, N, k, f8, O, f9, P, ga, Q int32
	var R, gb, d2, gc, ag, gd, ge, gf, gg, d3, gh, ah, gi, gj, gk, gl int32
	var d4, gm, ai, gn, gp, gq, gr, d5, gs, aj, gt, gu, gv, gw, d6, d7 int32
	var d8, d9, A, ea, eb, ec, ed, gx, gy, gz, gA, gB, ee, d, e, f int32
	var gC, ef, gD, eg, gE, eh, gF, ei, gG, ej, gH, ek, gI, el, gJ, em int32
	var gK, en, gL, eo, gM, ep, gN, eq, gO, er, gP, es, gQ, et, gR, eu int32
	var gS, ev, gT, ew, gU, ex, gV, aW, aX, ak, aY, n, ey, gW, r, q int32
	var gX, o, ez, gY, gZ, eA, g0, g1, eB, g2, g3, eC, g4, g5, eD, g6 int32
	var g7, eE, g8, g9, eF, eG, ha, hb, eH, eI, aZ, al, s, t, hc, hd int32
	var a0, he, eJ, hf, a1, hg, hh, a2, hi, hj, a3, hk, hl, a4, hm, hn int32
	var a5, ho, hp, u, eK, hq, hr, hs, eL, S, a6, eM, ht, eN, eO, eP int32
	var hu, eQ, eR, eS, eT, a7, T, hv, hw, am, hx, hy, a8, eU, hz, a9 int32
	var hA, hB, ba, I, hC, hD, U, eV, eW, an, hE, eX, eY, eZ, ao, hF int32
	var hG, e0 int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bb = e1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aq = e2 - (bb + ap)
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(v-262+e3) <= uint32(ap) {
		goto p
	}
	Y = aq
	b8 = ap
q:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if Z == 0 {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(Z) < uint32(Y) {
		goto r
	}
	c = Y
s:
	if Y != 0 {
		goto t
	}
	eL = b9
u:
	S = c + eL
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = S
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if uint32(a6+S) < 3 {
		goto e
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	eN = ht - a6
	eO = eM + eN
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eP
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(eO+1))))
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eS = int32(int64(hu)^int64(eP<<(uint(eQ)%32))) & eR
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eS
	eT = eS
	a7 = a6
	T = eN
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7 == 0 {
		goto e
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	am = 1
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(T+(eM+2)))))
	a8 = int32(int64(hy)^int64(eT<<(uint(eQ)%32))) & eR
	eU = hx + a8<<(uint(am)%32)
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(eU))))
	*(*uint16)(unsafe.Add(a, uint32(hv+hw&T<<(uint(am)%32)))) = uint16(hz)
	a9 = a7 - am
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a8
	*(*uint16)(unsafe.Add(a, uint32(eU))) = uint16(T)
	if 2 < uint32(a9+S) {
		eT = a8
		a7 = a9
		T = T + am
		goto v
	}
e:
	if 261 < uint32(S) {
		goto d
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	if hB != 0 {
		bb = S
		goto o
	}
d:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if uint32(ba) <= uint32(I) {
		goto f
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	U = hC + hD
	if uint32(I) < uint32(U) {
		goto w
	}
	eX = U + 258
	if uint32(eX) <= uint32(I) {
		goto f
	}
	eY = eX - I
	eZ = ba - I
	if uint32(eY) < uint32(eZ) {
		goto x
	}
	ao = eZ
y:
	if ao != 0 {
		goto z
	}
A:
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	e0 = hG + ao
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = e0
f:
	m.StepsLeft = b
	return
p:
	bc = v - aq
	if bc != 0 {
		goto C
	}
D:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e4 - v
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	V = e5 - v
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = V
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = e6 - v
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if uint32(V) < uint32(e7) {
		goto E
	}
F:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	be = 1
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bf = e8 + J<<(uint(be)%32)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bg = J & 3
	if bg != 0 {
		goto G
	}
	bn = bf
	bo = J
H:
	if 3 <= uint32(J-be) {
		goto I
	}
J:
	bG = 1
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bH = e9 + j<<(uint(bG)%32)
	bI = j & 3
	if bI == 0 {
		goto K
	}
	bJ = bI
	bK = bH
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = bK - 2
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	bM = bL - j
	if uint32(bM) <= uint32(bL) {
		goto M
	}
	bN = 0
N:
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bN)
	bO = bJ - 1
	if bO != 0 {
		bJ = bO
		bK = X
		goto L
	}
	bP = X
	bQ = j & -4
O:
	if 3 <= uint32(j-bG) {
		goto P
	}
Q:
	Y = aq + v
	b8 = V
	goto q
C:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, bd, bd+v, bc)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = V
	goto F
G:
	bh = bg
	bi = bf
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = bi - 2
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	bk = bj - j
	if uint32(bk) <= uint32(bj) {
		goto S
	}
	bl = 0
T:
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bl)
	bm = bh - 1
	if bm != 0 {
		bh = bm
		bi = W
		goto R
	}
	bn = W
	bo = J & -4
	goto H
S:
	bl = bk
	goto T
I:
	w = bn - 8
	bp = bo
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	br = bq - j
	if uint32(br) <= uint32(bq) {
		goto V
	}
	bs = 0
W:
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bs)
	bt = w + 6
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	bv = bu - j
	if uint32(bv) <= uint32(bu) {
		goto X
	}
	bw = 0
Y:
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(bw)
	bx = w + 4
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	bz = by - j
	if uint32(bz) <= uint32(by) {
		goto Z
	}
	bA = 0
aa:
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(bA)
	bB = w + 2
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	bD = bC - j
	if uint32(bD) <= uint32(bC) {
		goto ab
	}
	bE = 0
ac:
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(bE)
	bF = bp - 4
	if bF != 0 {
		w = w - 8
		bp = bF
		goto U
	}
	goto J
V:
	bs = br
	goto W
X:
	bw = bv
	goto Y
Z:
	bA = bz
	goto aa
ab:
	bE = bD
	goto ac
K:
	bP = bH
	bQ = j
	goto O
M:
	bN = bM
	goto N
P:
	x = bP - 8
	bR = bQ
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	bT = bS - j
	if uint32(bT) <= uint32(bS) {
		goto ae
	}
	bU = 0
af:
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bU)
	bV = x + 6
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	bX = bW - j
	if uint32(bX) <= uint32(bW) {
		goto ag
	}
	bY = 0
ah:
	*(*uint16)(unsafe.Add(a, uint32(bV))) = uint16(bY)
	bZ = x + 4
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	b1 = b0 - j
	if uint32(b1) <= uint32(b0) {
		goto ai
	}
	b2 = 0
aj:
	*(*uint16)(unsafe.Add(a, uint32(bZ))) = uint16(b2)
	b3 = x + 2
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	b5 = b4 - j
	if uint32(b5) <= uint32(b4) {
		goto ak
	}
	b6 = 0
al:
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(b6)
	b7 = bR - 4
	if b7 != 0 {
		x = x - 8
		bR = b7
		goto ad
	}
	goto Q
ae:
	bU = bT
	goto af
ag:
	bY = bX
	goto ah
ai:
	b2 = b1
	goto aj
ak:
	b6 = b5
	goto al
r:
	c = Z
	goto s
t:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = fa + b8 + b9
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Z - c
	if c != 0 {
		goto am
	}
an:
	fc = *(*int32)(unsafe.Add(a, uint32(l)+28))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+24))
	switch fd - 1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
g:
	hq = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = hq + c
	hr = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = hr + c
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	eL = hs
	goto u
am:
	fb = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, g, fb, c)
	goto an
ap:
	fY = *(*int32)(unsafe.Add(a, uint32(l)+48))
	p = 0
	if g == p {
		goto aq
	}
	ae = fY ^ -1
	if 23 <= uint32(c) {
		goto ar
	}
	aW = ae
	aX = g
	ak = c
as:
	if 8 <= uint32(ak) {
		goto at
	}
	al = aW
	s = aX
	t = ak
au:
	if t == 0 {
		u = al
		goto a
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	hd = *(*int32)(unsafe.Add(a, uint32((hc^al)&255<<2)+uint32(_consts[20])))
	a0 = hd ^ int32(uint32(al)>>8)
	if t == 1 {
		u = a0
		goto a
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	eJ = 2
	hf = *(*int32)(unsafe.Add(a, uint32((he^a0)&255<<(uint(eJ)%32))+uint32(_consts[20])))
	a1 = hf ^ int32(uint32(a0)>>8)
	if t == eJ {
		u = a1
		goto a
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	hh = *(*int32)(unsafe.Add(a, uint32((hg^a1)&255<<2)+uint32(_consts[20])))
	a2 = hh ^ int32(uint32(a1)>>8)
	if t == 3 {
		u = a2
		goto a
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	hj = *(*int32)(unsafe.Add(a, uint32((hi^a2)&255<<2)+uint32(_consts[20])))
	a3 = hj ^ int32(uint32(a2)>>8)
	if t == 4 {
		u = a3
		goto a
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	hl = *(*int32)(unsafe.Add(a, uint32((hk^a3)&255<<2)+uint32(_consts[20])))
	a4 = hl ^ int32(uint32(a3)>>8)
	if t == 5 {
		u = a4
		goto a
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	hn = *(*int32)(unsafe.Add(a, uint32((hm^a4)&255<<2)+uint32(_consts[20])))
	a5 = hn ^ int32(uint32(a4)>>8)
	if t == 6 {
		u = a5
		goto a
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	hp = *(*int32)(unsafe.Add(a, uint32((ho^a5)&255<<2)+uint32(_consts[20])))
	u = hp ^ int32(uint32(a5)>>8)
a:
	eK = u ^ -1
av:
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = eK
	goto g
ao:
	ca = *(*int32)(unsafe.Add(a, uint32(l)+48))
	B = ca & 65535
	C = int32(uint32(ca) >> 16)
	cb = 1
	if c == cb {
		goto aw
	}
	if g != 0 {
		goto ax
	}
	dL = cb
ay:
	aQ = dL
h:
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = aQ
	goto g
aw:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ar = B + fe
	if 65520 < uint32(ar) {
		goto az
	}
	as = ar
aA:
	cc = as + C
	cd = cc << 16
	if 65520 < uint32(cc) {
		goto aB
	}
	ce = cd
aC:
	aQ = ce | as
	goto h
az:
	as = ar - 65521
	goto aA
aB:
	ce = cd + 983040
	goto aC
ax:
	if 16 <= uint32(c) {
		goto aD
	}
	if c == 0 {
		L = B
		aH = C
		goto i
	}
	c3 = c & 3
	if c3 == 0 {
		goto aE
	}
	c4 = c
	aB = g
	c5 = B
	c6 = C
	c7 = c3
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 1
	c8 = aB + aC
	c9 = c4 - aC
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aD = c5 + fL
	da = aD + c6
	db = c7 - aC
	if db != 0 {
		c4 = c9
		aB = c8
		c5 = aD
		c6 = da
		c7 = db
		goto aF
	}
	dc = c9
	dd = c8
	aE = aD
	aF = da
aG:
	if uint32(c) < 4 {
		L = aE
		aH = aF
		goto i
	}
	de = dc
	E = dd
	df = aE
	dg = aF
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	dh = df + fM
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	di = dh + fN
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	dj = di + fO
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	aG = dj + fP
	dk = aG + (dj + (di + (dg + dh)))
	dl = 4
	dm = de - dl
	if dm != 0 {
		de = dm
		E = E + dl
		df = aG
		dg = dk
		goto aH
	}
	L = aG
	aH = dk
i:
	dn = 65521
	fQ = base.I32_rem_u_s(aH, dn)
	if 65520 < uint32(L) {
		goto aI
	}
	do = L
aJ:
	aQ = fQ<<16 | do
	goto h
j:
	dL = dK<<16 | dJ
	goto ay
c:
	dI = 65521
	fW = base.I32_rem_u_s(aP, dI)
	fX = base.I32_rem_u_s(aO, dI)
	dJ = fX
	dK = fW
	goto j
k:
	if uint32(K) < 4 {
		aO = aL
		aP = aM
		goto c
	}
	dz = dx
	F = dy
	dA = aL
	dB = aM
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	dC = dA + fS
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(F+1))))
	dD = dC + fT
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(F+2))))
	dE = dD + fU
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(F+3))))
	aN = dE + fV
	dF = aN + (dE + (dD + (dB + dC)))
	dG = 4
	dH = dz - dG
	if dH != 0 {
		dz = dH
		F = F + dG
		dA = aN
		dB = dF
		goto aK
	}
	aO = aN
	aP = dF
	goto c
aL:
	dp = K
	aI = ay
	dq = az
	dr = aA
	ds = c2
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 1
	dt = aI + aJ
	du = dp - aJ
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aK = dq + fR
	dv = aK + dr
	dw = ds - aJ
	if dw != 0 {
		dp = du
		aI = dt
		dq = aK
		dr = dv
		ds = dw
		goto aM
	}
	dx = du
	dy = dt
	aL = aK
	aM = dv
	goto k
aD:
	if 5552 <= uint32(c) {
		goto aN
	}
	cD = g
	cE = c
	cF = B
	cG = C
aO:
	h = cD
	cH = cE
	cI = cF
	cJ = cG
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cK = cI + fv
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	cL = cK + fw
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	cM = cL + fx
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	cN = cM + fy
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	cO = cN + fz
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	cP = cO + fA
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	cQ = cP + fB
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	cR = cQ + fC
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	cS = cR + fD
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	cT = cS + fE
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(h+10))))
	cU = cT + fF
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(h+11))))
	cV = cU + fG
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(h+12))))
	cW = cV + fH
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(h+13))))
	cX = cW + fI
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+14))))
	cY = cX + fJ
	cZ = 15
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(h+cZ))))
	ac = cY + fK
	ax = cK + cJ + cL + cM + cN + cO + cP + cQ + cR + cS + cT + cU + cV + cW + cX + cY + ac
	c0 = 16
	c1 = h + c0
	ad = cH - c0
	if uint32(cZ) < uint32(ad) {
		h = c1
		cH = ad
		cI = ac
		cJ = ax
		goto aP
	}
	if ad == 0 {
		aO = ac
		aP = ax
		goto c
	}
	ay = c1
	K = ad
	az = ac
	aA = ax
aQ:
	c2 = K & 3
	if c2 != 0 {
		goto aL
	}
	dx = K
	dy = ay
	aL = az
	aM = aA
	goto k
aN:
	at = g
	cf = c
	cg = B
	ch = C
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = cg
	cj = ch
	au = 0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = at + au
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ck = ci + ff
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	cl = ck + fg
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	cm = cl + fh
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	cn = cm + fi
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	co = cn + fj
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	cp = co + fk
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	cq = cp + fl
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	cr = cq + fm
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	cs = cr + fn
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	ct = cs + fo
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(i+10))))
	cu = ct + fp
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(i+11))))
	cv = cu + fq
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(i+12))))
	cw = cv + fr
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(i+13))))
	cx = cw + fs
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(i+14))))
	cy = cx + ft
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(i+15))))
	av = cy + fu
	cz = ck + cj + cl + cm + cn + co + cp + cq + cr + cs + ct + cu + cv + cw + cx + cy + av
	cA = au + 16
	if cA != 5552 {
		ci = av
		cj = cz
		au = cA
		goto aS
	}
	cB = 65521
	aa = base.I32_rem_u_s(cz, cB)
	ab = base.I32_rem_u_s(av, cB)
	cC = 5552
	aw = at + cC
	D = cf - cC
	if 5551 < uint32(D) {
		at = aw
		cf = D
		cg = ab
		ch = aa
		goto aR
	}
	if D == 0 {
		dJ = ab
		dK = aa
		goto j
	}
	if uint32(D) < 16 {
		ay = aw
		K = D
		az = ab
		aA = aa
		goto aQ
	}
	cD = aw
	cE = D
	cF = ab
	cG = aa
	goto aO
aE:
	dc = c
	dd = g
	aE = B
	aF = C
	goto aG
aI:
	do = L - dn
	goto aJ
aq:
	eK = 0
	goto av
ar:
	if g&3 == 0 {
		G = ae
		y = g
		H = c
		goto b
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f0 = *(*int32)(unsafe.Add(a, uint32((fZ^ae)&255<<2)+uint32(_consts[20])))
	aR = f0 ^ int32(uint32(ae)>>8)
	dM = 1
	dN = g + dM
	dO = c - dM
	if dO == 0 {
		goto l
	}
	if dN&3 == 0 {
		goto l
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aS = 2
	f2 = *(*int32)(unsafe.Add(a, uint32((f1^aR)&255<<(uint(aS)%32))+uint32(_consts[20])))
	aT = f2 ^ int32(uint32(aR)>>8)
	dP = g + aS
	dQ = c - aS
	if dQ == 0 {
		goto m
	}
	if dP&3 == 0 {
		goto m
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	f4 = *(*int32)(unsafe.Add(a, uint32((f3^aT)&255<<2)+uint32(_consts[20])))
	aU = f4 ^ int32(uint32(aT)>>8)
	dR = 3
	dS = g + dR
	dT = c - dR
	if dT == 0 {
		goto n
	}
	if dS&3 == 0 {
		goto n
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	f6 = *(*int32)(unsafe.Add(a, uint32((f5^aU)&255<<2)+uint32(_consts[20])))
	dU = 4
	G = f6 ^ int32(uint32(aU)>>8)
	y = g + dU
	H = c - dU
b:
	aV = base.I32_div_u_s(H, int32(20))
	dV = aV - 1
	if dV == 0 {
		goto aT
	}
	dW = G
	z = y
	dX = p
	dY = p
	dZ = p
	d0 = p
	d1 = dV
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(z)))
	af = f7 ^ dW
	N = 22
	k = 1020
	f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(N)%32))&k)+uint32(_consts[21])))
	O = 14
	f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(O)%32))&k)+uint32(_consts[22])))
	P = 6
	ga = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(P)%32))&k)+uint32(_consts[23])))
	Q = 255
	R = 2
	gb = *(*int32)(unsafe.Add(a, uint32(af&Q<<(uint(R)%32))+uint32(_consts[24])))
	d2 = f8 ^ (f9 ^ (ga ^ gb))
	gc = *(*int32)(unsafe.Add(a, uint32(z+16)))
	ag = gc ^ d0
	gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(N)%32))&k)+uint32(_consts[21])))
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(O)%32))&k)+uint32(_consts[22])))
	gf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(P)%32))&k)+uint32(_consts[23])))
	gg = *(*int32)(unsafe.Add(a, uint32(ag&Q<<(uint(R)%32))+uint32(_consts[24])))
	d3 = gd ^ (ge ^ (gf ^ gg))
	gh = *(*int32)(unsafe.Add(a, uint32(z+12)))
	ah = gh ^ dZ
	gi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(N)%32))&k)+uint32(_consts[21])))
	gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(O)%32))&k)+uint32(_consts[22])))
	gk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(P)%32))&k)+uint32(_consts[23])))
	gl = *(*int32)(unsafe.Add(a, uint32(ah&Q<<(uint(R)%32))+uint32(_consts[24])))
	d4 = gi ^ (gj ^ (gk ^ gl))
	gm = *(*int32)(unsafe.Add(a, uint32(z+8)))
	ai = gm ^ dX
	gn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(N)%32))&k)+uint32(_consts[21])))
	gp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(O)%32))&k)+uint32(_consts[22])))
	gq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(P)%32))&k)+uint32(_consts[23])))
	gr = *(*int32)(unsafe.Add(a, uint32(ai&Q<<(uint(R)%32))+uint32(_consts[24])))
	d5 = gn ^ (gp ^ (gq ^ gr))
	gs = *(*int32)(unsafe.Add(a, uint32(z+4)))
	aj = gs ^ dY
	gt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(N)%32))&k)+uint32(_consts[21])))
	gu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(O)%32))&k)+uint32(_consts[22])))
	gv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(P)%32))&k)+uint32(_consts[23])))
	gw = *(*int32)(unsafe.Add(a, uint32(aj&Q<<(uint(R)%32))+uint32(_consts[24])))
	d6 = gt ^ (gu ^ (gv ^ gw))
	d7 = d1 - 1
	if d7 != 0 {
		dW = d2
		z = z + 20
		dX = d5
		dY = d6
		dZ = d4
		d0 = d3
		d1 = d7
		goto aU
	}
	d8 = 20
	d9 = d2
	A = y + aV*d8 - d8
	ea = d5
	eb = d6
	ec = d4
	ed = d3
aV:
	gx = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(A)))
	ee = gB ^ d9
	d = 8
	e = 255
	f = 2
	gC = *(*int32)(unsafe.Add(a, uint32(ee&e<<(uint(f)%32))+uint32(_consts[20])))
	ef = int32(uint32(ee)>>(uint(d)%32)) ^ gC
	gD = *(*int32)(unsafe.Add(a, uint32(ef&e<<(uint(f)%32))+uint32(_consts[20])))
	eg = int32(uint32(ef)>>(uint(d)%32)) ^ gD
	gE = *(*int32)(unsafe.Add(a, uint32(eg&e<<(uint(f)%32))+uint32(_consts[20])))
	eh = int32(uint32(eg)>>(uint(d)%32)) ^ gE
	gF = *(*int32)(unsafe.Add(a, uint32(eh&e<<(uint(f)%32))+uint32(_consts[20])))
	ei = gA ^ (gF ^ eb) ^ int32(uint32(eh)>>(uint(d)%32))
	gG = *(*int32)(unsafe.Add(a, uint32(ei&e<<(uint(f)%32))+uint32(_consts[20])))
	ej = int32(uint32(ei)>>(uint(d)%32)) ^ gG
	gH = *(*int32)(unsafe.Add(a, uint32(ej&e<<(uint(f)%32))+uint32(_consts[20])))
	ek = int32(uint32(ej)>>(uint(d)%32)) ^ gH
	gI = *(*int32)(unsafe.Add(a, uint32(ek&e<<(uint(f)%32))+uint32(_consts[20])))
	el = int32(uint32(ek)>>(uint(d)%32)) ^ gI
	gJ = *(*int32)(unsafe.Add(a, uint32(el&e<<(uint(f)%32))+uint32(_consts[20])))
	em = gz ^ (gJ ^ ea) ^ int32(uint32(el)>>(uint(d)%32))
	gK = *(*int32)(unsafe.Add(a, uint32(em&e<<(uint(f)%32))+uint32(_consts[20])))
	en = int32(uint32(em)>>(uint(d)%32)) ^ gK
	gL = *(*int32)(unsafe.Add(a, uint32(en&e<<(uint(f)%32))+uint32(_consts[20])))
	eo = int32(uint32(en)>>(uint(d)%32)) ^ gL
	gM = *(*int32)(unsafe.Add(a, uint32(eo&e<<(uint(f)%32))+uint32(_consts[20])))
	ep = int32(uint32(eo)>>(uint(d)%32)) ^ gM
	gN = *(*int32)(unsafe.Add(a, uint32(ep&e<<(uint(f)%32))+uint32(_consts[20])))
	eq = gy ^ (gN ^ ec) ^ int32(uint32(ep)>>(uint(d)%32))
	gO = *(*int32)(unsafe.Add(a, uint32(eq&e<<(uint(f)%32))+uint32(_consts[20])))
	er = int32(uint32(eq)>>(uint(d)%32)) ^ gO
	gP = *(*int32)(unsafe.Add(a, uint32(er&e<<(uint(f)%32))+uint32(_consts[20])))
	es = int32(uint32(er)>>(uint(d)%32)) ^ gP
	gQ = *(*int32)(unsafe.Add(a, uint32(es&e<<(uint(f)%32))+uint32(_consts[20])))
	et = int32(uint32(es)>>(uint(d)%32)) ^ gQ
	gR = *(*int32)(unsafe.Add(a, uint32(et&e<<(uint(f)%32))+uint32(_consts[20])))
	eu = gx ^ (gR ^ ed) ^ int32(uint32(et)>>(uint(d)%32))
	gS = *(*int32)(unsafe.Add(a, uint32(eu&e<<(uint(f)%32))+uint32(_consts[20])))
	ev = int32(uint32(eu)>>(uint(d)%32)) ^ gS
	gT = *(*int32)(unsafe.Add(a, uint32(ev&e<<(uint(f)%32))+uint32(_consts[20])))
	ew = int32(uint32(ev)>>(uint(d)%32)) ^ gT
	gU = *(*int32)(unsafe.Add(a, uint32(ew&e<<(uint(f)%32))+uint32(_consts[20])))
	ex = int32(uint32(ew)>>(uint(d)%32)) ^ gU
	gV = *(*int32)(unsafe.Add(a, uint32(ex&e<<(uint(f)%32))+uint32(_consts[20])))
	aW = int32(uint32(ex)>>(uint(d)%32)) ^ gV
	aX = A + 20
	ak = H + aV*-20
	goto as
l:
	G = aR
	y = dN
	H = dO
	goto b
m:
	G = aT
	y = dP
	H = dQ
	goto b
n:
	G = aU
	y = dS
	H = dT
	goto b
aT:
	d9 = G
	A = y
	ea = p
	eb = p
	ec = p
	ed = p
	goto aV
at:
	aY = aW
	n = aX
	ey = ak
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	r = 255
	q = 2
	gX = *(*int32)(unsafe.Add(a, uint32((gW^aY)&r<<(uint(q)%32))+uint32(_consts[20])))
	o = 8
	ez = gX ^ int32(uint32(aY)>>(uint(o)%32))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	gZ = *(*int32)(unsafe.Add(a, uint32((gY^ez)&r<<(uint(q)%32))+uint32(_consts[20])))
	eA = int32(uint32(ez)>>(uint(o)%32)) ^ gZ
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(n+q))))
	g1 = *(*int32)(unsafe.Add(a, uint32((g0^eA)&r<<(uint(q)%32))+uint32(_consts[20])))
	eB = int32(uint32(eA)>>(uint(o)%32)) ^ g1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	g3 = *(*int32)(unsafe.Add(a, uint32((g2^eB)&r<<(uint(q)%32))+uint32(_consts[20])))
	eC = int32(uint32(eB)>>(uint(o)%32)) ^ g3
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+4))))
	g5 = *(*int32)(unsafe.Add(a, uint32((g4^eC)&r<<(uint(q)%32))+uint32(_consts[20])))
	eD = int32(uint32(eC)>>(uint(o)%32)) ^ g5
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+5))))
	g7 = *(*int32)(unsafe.Add(a, uint32((g6^eD)&r<<(uint(q)%32))+uint32(_consts[20])))
	eE = int32(uint32(eD)>>(uint(o)%32)) ^ g7
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+6))))
	g9 = *(*int32)(unsafe.Add(a, uint32((g8^eE)&r<<(uint(q)%32))+uint32(_consts[20])))
	eF = int32(uint32(eE)>>(uint(o)%32)) ^ g9
	eG = 7
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(n+eG))))
	hb = *(*int32)(unsafe.Add(a, uint32((ha^eF)&r<<(uint(q)%32))+uint32(_consts[20])))
	eH = int32(uint32(eF)>>(uint(o)%32)) ^ hb
	eI = n + o
	aZ = ey - o
	if uint32(eG) < uint32(aZ) {
		aY = eH
		n = eI
		ey = aZ
		goto aW
	}
	al = eH
	s = eI
	t = aZ
	goto au
w:
	eV = 258
	eW = ba - U
	if uint32(eV) <= uint32(eW) {
		goto aX
	}
	an = eW
aY:
	if an != 0 {
		goto aZ
	}
a0:
	e0 = U + an
	goto B
aX:
	an = eV
	goto aY
aZ:
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, hE+U, int32(0), an)
	goto a0
x:
	ao = eY
	goto y
z:
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, hF+I, int32(0), ao)
	goto A
}
func Fn1322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bM, bN, bO, bP, bQ, t, bR, bS, bT, bU, bV, bW, bX, bY, f int32
	var g, r, A, B, aX, aY, C, bZ, b0, b1, b2, b3, b4, b5, e, b6 int32
	var b7, aZ, w, s, b8, b9, a0, a1, ax, D, E, ca, F, a2, ay, az int32
	var aA, cb, a3, cc, cd, a4, aB, ce, a5, cf, aC, cg, ch, a6, aD, a7 int32
	var ci, cj, c, S, G, h, ck, a8, cl, aE, cm, cn, co, cp, cq, a9 int32
	var cr, cs, x, ba, ct, cu, cv, cw, cx, cy, cz, aF, cA, bb, T, bc int32
	var cB, U, cC, bd, cD, cE, aG, cF, H, be, cG, cH, aH, cI, cJ, bf int32
	var cK, bg, cL, bh, bi, bj, cM, cN, cO, cP, cQ, cR, bk, cS, cT, cU int32
	var aI, bl, cV, V, cW, bm, y, d, cX, bn, cY, q, W, z, cZ, c0 int32
	var c1, X, c2, c3, bo, aJ, c4, c5, c6, Y, c7, Z, aa, c8, c9, da int32
	var bp, bq, ab, db, dc, ac, dd, ad, de, df, dg, dh, di, dj, br, dk int32
	var dl, ae, aK, dm, dn, do, dp, dq, dr, ds, dt, bs, bt, du, dv, bu int32
	var dw, dx, dy, dz, dA, dB, dC, bv, dD, dE, dF, bw, dG, I, dH, dI int32
	var dJ, dK, dL, dM, af, ag, ah, dN, dO, dP, aL, dQ, bx, by, bz, ai int32
	var aj, ak, dR, dS, J, dT, aM, dU, dV, dW, dX, dY, al, dZ, d0, d1 int32
	var d2, aN, am, bA, bB, d3, d4, d5, d6, d7, d8, d9, bC, ea, eb, aO int32
	var bD, aP, aQ, ec, bE, bF, ed, ee, bG, ef, eg, eh, ei, ej, ek, el int32
	var an, em, en, eo, bH, ep, aR, eq, ao, er, bI, aS, es, et, eu, bJ int32
	var bK, ev, K, L, N, O, P, Q, ew, ex, ey, bL, ap, aq, aT, aU int32
	var aV, ez, eA, ar, eB, eC, eD, R, as, at, au, av, aw, eE, aW, eF int32
	var eG, i, j, k, l, n, o, p, eH, eI, eJ, eK, eL, eM, u, eN int32
	var eO, eP int32
	v = 0
	bM = m.G1
	if bM == 2 {
		goto i
	}
	f = l0
	g = l1
	r = l2
	A = v
	B = v
	aX = v
	aY = v
	C = v
j:
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	e = v
l:
	b6 = m.G1
	if b6 == 0 {
		goto m
	}
	w = aX
	s = aY
n:
	b8 = m.G1
	if b8 == 0 {
		goto o
	}
	ax = A
	D = B
	E = w
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
	az = ax
	aA = C
r:
	cb = m.G1
	a3 = 0
	if base.B2i32(cb == a3)|base.B2i32(e == a3) != 0 {
		goto s
	}
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	a4 = az
	aB = aA
v:
	ce = m.G1
	if ce == 0 {
		goto w
	}
	c = a4
	S = D
	G = E
	h = aB
x:
	ck = m.G1
	if h != 0 {
		goto y
	}
	a8 = 1
z:
	if a8 == 0 {
		y = f
		d = S
		goto e
	}
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	V = S
B:
	cW = m.G1
	if cW == 0 {
		goto C
	}
	y = f
	d = V
e:
	cX = m.G1
	if cX == 0 {
		goto D
	}
	q = y
	W = g
	z = G
E:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	X = W
G:
	c2 = m.G1
	if c2 == 0 {
		goto H
	}
	aJ = X
I:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	c6 = m.G1
	if c6 == 0 {
		goto L
	}
	Y = aJ
M:
	c7 = m.G1
	if c7 == 0 {
		goto N
	}
	Z = Y
	aa = z
O:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	bp = Z
Q:
	bq = bp
	ab = aa
R:
	db = m.G1
	if db == 0 {
		goto S
	}
	ac = bq
T:
	dd = m.G1
	if dd == 0 {
		goto U
	}
	ad = ac
V:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	I = d
X:
	dH = m.G1
	if dH == 0 {
		goto Y
	}
	af = ad
	ag = ab
	ah = h
Z:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
	aL = af
ab:
	dQ = m.G1
	if dQ == 0 {
		goto ac
	}
	by = aL
ad:
	bz = by
	ai = I
	aj = ag
	ak = ah
ae:
	dR = m.G1
	if dR == 0 {
		goto af
	}
	J = bz
ag:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 7) != 0 {
		goto ah
	}
	aR = q
ai:
	eq = m.G1
	if eq != 0 {
		goto aj
	}
	ao = base.B2i32(aR == 0)
ak:
	er = m.G1
	if er == 0 {
		goto al
	}
	aS = ao
am:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	bJ = aS
ao:
	bK = bJ
ap:
	ev = m.G1
	if ev == 0 {
		goto aq
	}
	K = bK
	L = J
	N = c
	O = ai
	P = aj
	Q = ak
b:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 9) != 0 {
		goto ar
	}
as:
	ey = m.G1
	if ey == 0 {
		goto at
	}
	bL = K
	ap = L
	aq = N
	aT = O
	aU = P
	aV = Q
au:
	ez = m.G1
	if ez == 0 {
		goto av
	}
	ar = bL
aw:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
ay:
	eD = m.G1
	if eD == 0 {
		goto az
	}
	R = ar
	as = ap
	at = aq
	au = aT
	av = aU
	aw = aV
c:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 11) != 0 {
		goto aA
	}
aB:
	eG = m.G1
	if eG == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 32
	bQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	bS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = bR
	g = bY
	r = bS
	A = bT
	B = bV
	aX = bU
	aY = bW
	C = bX
	goto j
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = p
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = o
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 32
	m.StepsLeft = b
	return 0
k:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	e = b5
	goto l
m:
	b7 = m.G0
	aZ = b7 - 16
	m.G0 = aZ
	w = base.B2i32(r == 0)
	s = aZ
	goto n
o:
	if w != 0 {
		K = f
		L = g
		N = A
		O = B
		P = w
		Q = C
		goto b
	}
	if r&3 != 0 {
		K = f
		L = g
		N = A
		O = B
		P = w
		Q = C
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b9&31 != 12 {
		K = f
		L = g
		N = A
		O = B
		P = w
		Q = C
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a1 = a0 & -2
	ax = a1
	D = a0
	E = a1
	goto p
q:
	F = ax
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = base.B2i32(F == 17922672)
	if F == 17922672 {
		a4 = F
		aB = a2
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if ay != 0 {
		F = ay
		goto aD
	}
	az = ay
	aA = a2
	goto r
s:
	m.StepsLeft = b - 1
	Fn3988(m, E, 17922672)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		i = f
		j = g
		k = az
		l = D
		n = E
		o = aA
		p = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a5 = r + 20
	if D&1 == 0 {
		goto aE
	}
	aC = a5
aF:
	if f <= 0 {
		R = f
		as = g
		at = aC
		au = D
		av = E
		aw = aB
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f<<2+g-4)))
	ch = m.G0
	a6 = 16
	aD = ch - a6
	m.G0 = aD
	a7 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = a7
	ci = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	m.StepsLeft = b - 1
	cj = Fn8556(m, ci)
	a = m.M
	b = m.StepsLeft
	m.G0 = aD + a6
	c = aC
	S = 2
	G = cg
	h = base.B2i32(cj == 0)
	goto x
aE:
	cf = *(*int32)(unsafe.Add(a, uint32(a5)))
	aC = cf
	goto aF
y:
	a8 = ck
	goto z
A:
	aE = 0
	cm = m.G1
	if cm == 2 {
		goto aG
	}
	x = G
	ba = aE
aH:
	ct = m.G1
	if ct == 2 {
		goto aI
	}
	aF = aE
aJ:
	cA = m.G1
	if cA == 0 {
		goto aK
	}
	T = ba
	bc = aE
aL:
	cB = m.G1
	if cB == 0 {
		goto aM
	}
	U = T
aN:
	cC = m.G1
	bd = 0
	if base.B2i32(cC == bd)|base.B2i32(aF == bd) != 0 {
		goto aO
	}
	aG = x
aP:
	cF = m.G1
	if cF == 0 {
		goto aQ
	}
	H = aG
	be = U
aR:
	cG = m.G1
	if cG == 0 {
		goto aS
	}
	aH = be
aT:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(aF == 1) != 0 {
		goto aU
	}
	bg = H
aV:
	cL = m.G1
	if cL == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bl = 1
	cV = m.G1
	if cV == bl {
		i = f
		j = g
		k = c
		l = S
		n = G
		o = h
		p = bl
		goto a
	}
	V = aI
	goto B
aG:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(a9)))
	cs = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	x = cr
	ba = cs
	goto aH
f:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bj
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	aI = 0
	goto d
aI:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aF = cz
	goto aJ
aK:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	T = bb
	bc = bb & 32768
	goto aL
aM:
	if bc != 0 {
		H = x
		be = T
		goto aR
	}
	U = int32(uint32(T)>>16) & 15
	goto aN
aO:
	m.StepsLeft = b - 1
	cD = Fn4714(m, x, U)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		bh = x
		bi = U
		bj = 0
		goto f
	}
	aG = cD
	goto aP
aQ:
	aI = aG
	goto d
aS:
	cH = *(*int32)(unsafe.Add(a, uint32(H+28)))
	aH = cH
	goto aT
aU:
	m.StepsLeft = b - 1
	cJ = Fn4714(m, H, aH)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cK = m.G1
	if cK == bf {
		bh = H
		bi = aH
		bj = bf
		goto f
	}
	bg = cJ
	goto aV
aW:
	aI = bg
	goto d
C:
	bm = f - 1
	if bm != 0 {
		y = bm
		d = V
		goto e
	}
	R = 0
	as = g
	at = c
	au = V
	av = G
	aw = h
	goto c
D:
	bn = base.B2i32(y != 1)
	if y != 1 {
		R = y
		as = g
		at = c
		au = d
		av = bn
		aw = h
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	q = cY
	W = c + 20
	z = bn
	goto E
F:
	m.StepsLeft = b - 1
	c0 = Fn1236(m, W, -15)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		i = q
		j = W
		k = c
		l = d
		n = z
		o = h
		p = 2
		goto a
	}
	X = c0
	goto G
H:
	if X != 0 {
		bL = q
		ap = X
		aq = c
		aT = d
		aU = z
		aV = h
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = c3 | 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	aJ = bo
	goto I
J:
	m.StepsLeft = b - 1
	Fn1370(m, c)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = q
		j = aJ
		k = c
		l = d
		n = z
		o = h
		p = 3
		goto a
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d
	Y = base.B2i32(d == 2)
	goto M
N:
	if Y != 0 {
		bq = Y
		ab = z
		goto R
	}
	Z = c + 136
	aa = c + 132
	goto O
P:
	m.StepsLeft = b - 1
	c9 = Fn5033(m, d, aa, Z, 0)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		i = q
		j = Z
		k = c
		l = d
		n = aa
		o = h
		p = 4
		goto a
	}
	bp = c9
	goto Q
S:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ac = base.B2i32(dc == 0)
	goto T
U:
	if ac != 0 {
		bz = ac
		ai = d
		aj = ab
		ak = h
		goto ae
	}
	ad = s + 12
	goto V
W:
	df = m.G1
	if df == 2 {
		goto aX
	}
	ae = d
	aK = ad
aY:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto aZ
	}
	bs = 0
a0:
	if base.B2i32(dm == 0)|base.B2i32(bs == 0) != 0 {
		goto a1
	}
	bu = ae
a2:
	dw = m.G1
	if dw == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dG = m.G1
	if dG == 1 {
		i = q
		j = ad
		k = c
		l = d
		n = ab
		o = h
		p = 5
		goto a
	}
	I = bw
	goto X
aX:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 8
	dj = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(br)))
	dl = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ae = dk
	aK = dl
	goto aY
a4:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bt
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aK
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	bw = 0
	goto g
aZ:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bs = dt
	goto a0
a1:
	bt = 0
	m.StepsLeft = b - 1
	du = Fn8327(m, ae, aK, bt)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto a4
	}
	bu = du
	goto a2
a3:
	bw = bu
	goto g
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = I
	dI = *(*int32)(unsafe.Add(a, uint32(c)+136))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	af = dM
	ag = dL
	ah = dJ
	goto Z
aa:
	m.StepsLeft = b - 1
	dO = Fn8329(m, ah, ag, I, af)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		i = q
		j = af
		k = c
		l = I
		n = ag
		o = ah
		p = 6
		goto a
	}
	aL = dO
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aL
	bx = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bx
	by = bx
	goto ad
af:
	dS = *(*int32)(unsafe.Add(a, _consts[25]))
	J = dS
	goto ag
ah:
	aM = 0
	dU = m.G1
	if dU == 2 {
		goto a5
	}
	aN = q
	am = J
	bA = aM
	bB = aM
a6:
	d3 = m.G1
	if d3 == 2 {
		goto a7
	}
	bC = aM
a8:
	ea = m.G1
	if ea == 0 {
		goto a9
	}
	aP = bA
	aQ = bB
ba:
	ec = m.G1
	bE = 0
	if base.B2i32(ec == bE)|base.B2i32(bC == bE) != 0 {
		goto bb
	}
	bG = am
bc:
	ef = m.G1
	if ef == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ep = m.G1
	if ep == 1 {
		i = q
		j = J
		k = c
		l = ai
		n = aj
		o = ak
		p = 7
		goto a
	}
	aR = bH
	goto ai
a5:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 16
	dY = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(al)))
	d0 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aN = dZ
	am = d0
	bA = d2
	bB = d1
	goto a6
be:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bF
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aN
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aP
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	bH = 0
	goto h
a7:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bC = d9
	goto a8
a9:
	eb = m.G0
	aO = eb - 16
	m.G0 = aO
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bD
	aP = bD
	aQ = aO
	goto ba
bb:
	bF = 0
	m.StepsLeft = b - 1
	ed = Fn8604(m, aP, aN, am, bF)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto be
	}
	bG = ed
	goto bc
bd:
	m.G0 = aQ + 16
	bH = bG
	goto h
aj:
	ao = aR
	goto ak
al:
	if ao != 0 {
		bK = ao
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	bI = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	aS = bI
	goto am
an:
	m.StepsLeft = b - 1
	et = Fn4115(m, 919, r, 0, 2, s)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		i = aS
		j = J
		k = c
		l = ai
		n = aj
		o = ak
		p = 8
		goto a
	}
	bJ = et
	goto ao
aq:
	m.G0 = s + 16
	m.StepsLeft = b
	return r
ar:
	m.StepsLeft = b - 1
	Fn3989(m, r, 16878750)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		i = K
		j = L
		k = N
		l = O
		n = P
		o = Q
		p = 9
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	eA = *(*int32)(unsafe.Add(a, uint32(aq)+44))
	ar = eA
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1343(m, ap, ar)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		i = ar
		j = ap
		k = aq
		l = aT
		n = aU
		o = aV
		p = 10
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aW = 1
	m.StepsLeft = b - 1
	Fn8570(m, R, aW, aW)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == aW {
		i = R
		j = as
		k = at
		l = au
		n = av
		o = aw
		p = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if W == 17923252 {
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
	Fn3988(m, B, 17923252)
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
	cb = Fn5870(m, n)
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
	cz = Fn6063(m, t, 5, 16860276, 3377)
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
	cE = Fn7583(m, ab, G)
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
	bf = *(*int32)(unsafe.Add(a, _consts[26]))
	cH = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cH != 0 {
		aF = bf
		goto aX
	}
	ad = bf
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn3962(m, ad, 16867534, 0)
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
	Fn3962(m, aF, 16831703, 0)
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
	dm = Fn6063(m, u, 5, 16860276, 3377)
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
	dr = Fn7583(m, ak, L)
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
	bo = *(*int32)(unsafe.Add(a, _consts[26]))
	du = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if du != 0 {
		aK = bo
		goto bp
	}
	am = bo
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn3962(m, am, 16867534, 0)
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
	Fn3962(m, aK, 16831703, 0)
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
	aN = v
	aO = d
	aP = p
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
		bt = bs
		goto i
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
	aN = dV
	aO = dT
	aP = dU
	goto bu
bz:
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
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aN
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
	d4 = Fn1895(m, ar, aO, aP, aN)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto bz
	}
	bs = d4
	goto by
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
	el = Fn1728(m, au)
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
	ep = Fn1682(m, 16819443, s)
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
		goto bA
	}
	aQ = O
bB:
	eB = m.G1
	eC = m.G1
	if eC == 2 {
		goto bC
	}
	bu = 0
bD:
	if base.B2i32(eB == 0)|base.B2i32(bu == 0) != 0 {
		goto bE
	}
bF:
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
bA:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aQ = eA
	goto bB
bG:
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
bC:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bu = eI
	goto bD
bE:
	bv = 1
	m.StepsLeft = b - 1
	eJ = Fn1882(m, aQ, bv)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bv {
		goto bG
	}
	goto bF
af:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1550(m, 0, q, N)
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
		goto bH
	}
bI:
	m.G0 = s + 16
	m.StepsLeft = b
	return c
bH:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e1 | 1
	goto bI
al:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16873262)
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
		goto bJ
	}
	aw = 16838931
bK:
	fd = m.G1
	if fd == 2 {
		goto bL
	}
	aW = 0
bM:
	fk = m.G1
	bz = 0
	if base.B2i32(fk == bz)|base.B2i32(aW == bz) != 0 {
		goto bN
	}
	ax = aw
bO:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(aW == 1) != 0 {
		goto bP
	}
	bB = ax
bQ:
	fq = m.G1
	if fq == 0 {
		goto bR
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
bJ:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aw = fc
	goto bK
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
bL:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	aW = fj
	goto bM
bN:
	m.StepsLeft = b - 1
	fl = Fn7516(m, aw)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bC = aw
		bD = 0
		goto l
	}
	ax = fl
	goto bO
bP:
	m.StepsLeft = b - 1
	fo = Fn8404(m, ax)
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
	goto bQ
bR:
	bF = bB
	goto k
ar:
	m.StepsLeft = b - 1
	Fn3962(m, aX, 16846158, 0)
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
func Fn1655(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aJ, aK, aL, aM, aN, k, aO, aP, aQ, aR, aS, c, s, X, Y int32
	var Z, aT, aU, aV, aW, aX, aY, aZ, f, a0, a1, aa, l, ab, ac, ad int32
	var a2, a3, ae, t, u, v, d, a4, af, Q, a5, ag, a6, a7, ah, w int32
	var x, a8, ai, a9, aj, ba, bb, ak, y, n, bc, al, bd, am, be, bf int32
	var bg, z, bh, bi, bj, an, A, o, bk, ao, bl, bm, bn, bo, B, bp int32
	var bq, br, ap, e, C, bs, D, bt, bu, bv, aq, bw, ar, as, at, E int32
	var bx, by, bz, R, bA, bB, F, bC, bD, G, bE, bF, bG, S, bH, bI int32
	var bJ, bK, bL, au, av, aw, bM, bN, H, bO, bP, T, bQ, ax, ay, I int32
	var j, bR, bS, bT, az, bU, aA, aB, aC, J, bV, bW, bX, U, p, bY int32
	var bZ, K, b0, b1, L, b2, b3, b4, V, b5, b6, aD, b7, b8, aE, aF int32
	var aG, aH, W, b9, ca, N, cb, cc, O, P, cd, aI, g, h, i, ce int32
	var cf, cg, ch, ci, cj, q, ck, cl, cm int32
	_, _, _, _ = bI, bK, b6, b7
	r = 0
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	c = l0
	s = l1
	X = r
	Y = r
	Z = r
g:
	aT = m.G1
	if aT == 2 {
		goto h
	}
	f = r
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	aa = Z
k:
	l = s
	ab = X
	ac = Y
	ad = aa
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	t = l
	u = ab
	v = ac
	d = ad
n:
	a4 = m.G1
	if v != 0 {
		goto o
	}
	af = 1
p:
	Q = 0
	a5 = m.G1
	if base.B2i32(a5 == Q)|base.B2i32(f == Q) != 0 {
		goto q
	}
	ag = Q
r:
	if ag != 0 {
		goto s
	}
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	w = u
	x = v
v:
	a8 = m.G1
	if x != 0 {
		goto w
	}
	ai = 1
x:
	if ai != 0 {
		goto y
	}
z:
	bb = m.G1
	if bb == 0 {
		goto A
	}
	y = w
	n = x
B:
	bc = m.G1
	if n != 0 {
		goto C
	}
	al = 1
D:
	if al != 0 {
		goto E
	}
F:
	bf = m.G1
	if bf == 0 {
		goto G
	}
	z = y
H:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
	A = z
	o = n
L:
	bk = m.G1
	if o != 0 {
		goto M
	}
	ao = 1
N:
	if ao != 0 {
		goto O
	}
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
	B = A
R:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	br = m.G1
	if br == 0 {
		goto U
	}
	e = B
	C = o
V:
	bs = m.G1
	if bs == 0 {
		goto W
	}
	D = C
X:
	bt = m.G1
	if bt == 0 {
		goto Y
	}
	E = D
Z:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
ab:
	bz = m.G1
	if bz == 0 {
		I = e
		j = E
		goto b
	}
	R = E
d:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	F = R
ad:
	bC = m.G1
	if bC == 0 {
		goto ae
	}
	G = F
af:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
	S = G
ah:
	bH = m.G1
	if bH == 0 {
		goto ai
	}
	av = S
aj:
	aw = av
ak:
	bM = m.G1
	if bM == 0 {
		goto al
	}
	H = aw
am:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
ao:
	T = H
ap:
	bQ = m.G1
	if bQ == 0 {
		goto aq
	}
	ay = e
ar:
	I = ay
	j = T
b:
	bR = m.G1
	if bR == 0 {
		goto as
	}
	J = I
at:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	bX = m.G1
	if bX == 0 {
		O = J
		P = j
		goto c
	}
	U = J
	p = j
e:
	bY = m.G1
	if bY == 0 {
		goto aw
	}
	K = U
ax:
	b0 = m.G1
	if b0 == 0 {
		goto ay
	}
	L = K
az:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 10) != 0 {
		goto aA
	}
	V = L
aB:
	b5 = m.G1
	if b5 == 0 {
		goto aC
	}
	aF = V
	aG = p
aD:
	aH = aF
	W = aG
aE:
	b9 = m.G1
	if b9 == 0 {
		goto aF
	}
	N = aH
aG:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 11) != 0 {
		goto aH
	}
aI:
	O = N
	P = W
c:
	cd = m.G1
	if t != 0 {
		goto aJ
	}
	aI = 1
aK:
	if aI == 0 {
		l = t
		ab = O
		ac = P
		ad = d
		goto l
	}
aL:
	m.StepsLeft = b
	return
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aO
	s = aS
	X = aP
	Y = aQ
	Z = aR
	goto g
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = i
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	m.StepsLeft = b
	return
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
	a1 = base.B2i32(s == 0)
	if s == 0 {
		goto aL
	}
	aa = a1
	goto k
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+16))
	t = a3
	u = ae
	v = base.B2i32(ae == 0)
	d = l
	goto n
o:
	af = a4
	goto p
q:
	ag = af
	goto r
s:
	m.StepsLeft = b - 1
	Fn1657(m, c, u)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		g = u
		h = v
		i = 0
		goto a
	}
	goto t
u:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = ah
	x = base.B2i32(ah == 0)
	goto v
w:
	ai = a8
	goto x
y:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 1) != 0 {
		goto aM
	}
aN:
	goto z
aM:
	m.StepsLeft = b - 1
	Fn1857(m, c, w)
	a = m.M
	b = m.StepsLeft
	aj = 1
	ba = m.G1
	if ba == aj {
		g = w
		h = x
		i = aj
		goto a
	}
	goto aN
A:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = ak
	n = base.B2i32(ak == 0)
	goto B
C:
	al = bc
	goto D
E:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 2) != 0 {
		goto aO
	}
aP:
	goto F
aO:
	am = 1
	m.StepsLeft = b - 1
	Fn2113(m, c, y, am)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == am {
		g = y
		h = n
		i = 2
		goto a
	}
	goto aP
G:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	z = bg
	goto H
I:
	m.StepsLeft = b - 1
	Fn1658(m, c, z)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = z
		h = n
		i = 3
		goto a
	}
	goto J
K:
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	A = an
	o = base.B2i32(an == 0)
	goto L
M:
	ao = bk
	goto N
O:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 4) != 0 {
		goto aQ
	}
aR:
	goto P
aQ:
	m.StepsLeft = b - 1
	Fn2216(m, c, A)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		g = A
		h = o
		i = 4
		goto a
	}
	goto aR
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = bo
	goto R
S:
	m.StepsLeft = b - 1
	Fn2112(m, c, B)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		g = B
		h = o
		i = 5
		goto a
	}
	goto T
U:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+32))
	e = ap
	C = base.B2i32(ap == 0)
	goto V
W:
	if C != 0 {
		T = C
		goto ap
	}
	D = base.B2i32(c == 0)
	goto X
Y:
	if D != 0 {
		R = D
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bu) <= uint32(e) {
		goto aS
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bv) <= uint32(e) {
		goto aT
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(bw)) {
		ar = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = ar
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		I = e
		j = ar
		goto b
	}
aS:
	as = *(*int32)(unsafe.Add(a, uint32(c)+552))
	at = base.B2i32(as == 0)
	if as == 0 {
		R = at
		goto d
	}
	E = at
	goto Z
aT:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	I = e
	j = aq
	goto b
aa:
	m.StepsLeft = b - 1
	Fn1656(m, c, e)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		g = e
		h = E
		i = 6
		goto a
	}
	goto ab
ac:
	bB = *(*int32)(unsafe.Add(a, _consts[27]))
	F = base.B2i32(bB == 0)
	goto ad
ae:
	if F != 0 {
		aw = F
		goto ak
	}
	bD = *(*int32)(unsafe.Add(a, _consts[28]))
	G = bD
	goto af
ag:
	m.StepsLeft = b - 1
	bF = m.T0[G].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		g = e
		h = G
		i = 7
		goto a
	}
	S = bF
	goto ah
ai:
	bI = 18705640
	bJ = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bJ - S
	bK = 18705676
	bL = *(*int32)(unsafe.Add(a, _consts[30]))
	au = bL - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = au
	av = au
	goto aj
al:
	bN = *(*int32)(unsafe.Add(a, _consts[31]))
	H = bN
	goto am
an:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		g = e
		h = H
		i = 8
		goto a
	}
	goto ao
aq:
	ax = base.B2i32(c == 0)
	if c == 0 {
		U = ax
		p = T
		goto e
	}
	ay = ax
	goto ar
as:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bS) <= uint32(d) {
		goto aU
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bT) <= uint32(d) {
		goto aV
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(bU)) {
		aA = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aA
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		O = aA
		P = j
		goto c
	}
aU:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+552))
	aC = base.B2i32(aB == 0)
	if aB == 0 {
		U = aC
		p = j
		goto e
	}
	J = aC
	goto at
aV:
	az = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	O = az
	P = j
	goto c
au:
	m.StepsLeft = b - 1
	Fn1656(m, c, d)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		g = J
		h = j
		i = 9
		goto a
	}
	goto av
aw:
	bZ = *(*int32)(unsafe.Add(a, _consts[27]))
	K = base.B2i32(bZ == 0)
	goto ax
ay:
	if K != 0 {
		aH = K
		W = p
		goto aE
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[28]))
	L = b1
	goto az
aA:
	m.StepsLeft = b - 1
	b3 = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = L
		h = p
		i = 10
		goto a
	}
	V = b3
	goto aB
aC:
	b6 = 18705640
	aD = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = aD - V
	b7 = 18705676
	b8 = *(*int32)(unsafe.Add(a, _consts[30]))
	aE = b8 - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aE
	aF = aE
	aG = aD
	goto aD
aF:
	ca = *(*int32)(unsafe.Add(a, _consts[31]))
	N = ca
	goto aG
aH:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		g = N
		h = W
		i = 11
		goto a
	}
	goto aI
aJ:
	aI = cd
	goto aK
}
func Fn1755(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aQ, aR, aS, aT, aU, j, aV, aW, aX, aY, aZ, a0, a1, b, Q int32
	var ad, R, S, ae, T, a2, a3, a4, a5, a6, a7, a8, k, a9, af, ba int32
	var D, U, bb, ag, ah, ai, l, aj, ak, n, g, bc, al, am, bd, E int32
	var V, e, be, an, d, F, bf, bg, bh, ao, bi, ap, bj, z, bk, aq int32
	var bl, ar, bm, bn, bo, bp, G, bq, br, H, bs, bt, as, bu, W, bv int32
	var bw, bx, by, bz, at, au, av, bA, bB, I, bC, bD, X, bE, aw, Y int32
	var bF, ax, Z, ay, az, aA, A, q, h, bG, aB, J, aC, aD, aE, aF int32
	var aG, bH, bI, aH, aI, aJ, K, B, aK, L, bJ, o, r, bK, aa, f int32
	var C, bL, bM, bN, bO, bP, bQ, N, bR, aL, bS, bT, bU, bV, bW, O int32
	var bX, bY, P, bZ, b0, b1, ab, b2, b3, b4, b5, b6, aM, aN, aO, aP int32
	var b7, b8, ac, b9, ca, cb, s, t, u, v, w, x, y, cc, cd, ce int32
	var cf, cg, ch, p, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq int64
	_, _, _, _ = bw, by, b3, b5
	i = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	b = l0
	Q = i
	ad = i
	R = i
	S = i
	ae = i
	T = i
f:
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	k = i
h:
	a9 = m.G1
	if a9 == 0 {
		goto i
	}
	D = ad
	U = ae
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	ag = D
	ah = T
l:
	ai = Q
	l = ag
	aj = R
	ak = S
	n = U
	g = ah
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bc = m.G1
	if bc == 0 {
		goto n
	}
	E = ai
	V = aj
	e = ak
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	d = E
	F = V
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	z = F
s:
	bk = m.G1
	if z != 0 {
		goto t
	}
	aq = 1
u:
	if aq != 0 {
		goto v
	}
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	G = z
y:
	bq = m.G1
	if bq == 0 {
		goto z
	}
	H = G
A:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
	W = H
C:
	bv = m.G1
	if bv == 0 {
		goto D
	}
	au = W
E:
	av = au
F:
	bA = m.G1
	if bA == 0 {
		goto G
	}
	I = av
H:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(k == 2) != 0 {
		goto I
	}
J:
	X = I
K:
	bE = m.G1
	if bE == 0 {
		goto L
	}
	aw = d
	Y = X
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
	az = aw
	aA = g
O:
	A = az
	q = Y
	h = aA
b:
	bG = m.G1
	if bG == 0 {
		goto P
	}
	aE = A
	aF = l
	aG = n
Q:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	aH = aF
S:
	aI = aE
	aJ = aH
	K = q
	B = e
	aK = aG
	L = h
T:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	aa = aI
	f = aJ
	C = aK
V:
	bL = m.G1
	if bL == 0 {
		goto W
	}
	N = aa
X:
	bR = m.G1
	if N != 0 {
		goto Y
	}
	aL = 1
Z:
	if aL != 0 {
		goto aa
	}
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	O = N
ad:
	bX = m.G1
	if bX == 0 {
		goto ae
	}
	P = O
af:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 4) != 0 {
		goto ag
	}
	ab = B
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	aN = P
aj:
	aO = aN
	aP = ab
ak:
	b7 = m.G1
	if b7 == 0 {
		goto al
	}
	ac = aO
am:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(k == 5) != 0 {
		goto an
	}
c:
	cb = m.G1
	if cb == 0 {
		goto ao
	}
d:
	m.StepsLeft = c
	return
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b = aV
	Q = aW
	ad = aX
	R = a1
	S = aZ
	ae = aY
	T = a0
	goto f
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = y
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = x
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 28
	m.StepsLeft = c
	return
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	k = a8
	goto h
i:
	af = 2
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = base.B2i32(af < ba)
	U = af
	goto j
k:
	if D != 0 {
		ag = 36
		ah = 2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	aI = Q
	aJ = D
	K = R
	B = S
	aK = U
	L = T
	goto T
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = l + al
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	E = bd
	V = al
	e = am - 4
	goto o
p:
	if E != 0 {
		aw = E
		Y = V
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	d = an
	F = base.B2i32(an == 0)
	goto q
r:
	if F != 0 {
		X = F
		goto K
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bg) <= uint32(d) {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bh) <= uint32(d) {
		goto aq
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(bi)) {
		ap = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		A = d
		q = ap
		h = g
		goto b
	}
ap:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+552))
	z = base.B2i32(bj == 0)
	goto s
aq:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = d
	q = ao
	h = g
	goto b
t:
	aq = bk
	goto u
v:
	bl = m.G1
	ar = 0
	if base.B2i32(bl == ar)|base.B2i32(k == ar) != 0 {
		goto ar
	}
as:
	bn = m.G1
	if bn == 0 {
		goto at
	}
	goto w
ar:
	m.StepsLeft = c - 1
	Fn1656(m, b, d)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		s = d
		t = l
		u = z
		v = e
		w = n
		x = g
		y = 0
		goto a
	}
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = d
	q = z
	h = g
	goto b
x:
	bp = *(*int32)(unsafe.Add(a, _consts[27]))
	G = base.B2i32(bp == 0)
	goto y
z:
	if G != 0 {
		av = G
		goto F
	}
	br = *(*int32)(unsafe.Add(a, _consts[28]))
	H = br
	goto A
B:
	m.StepsLeft = c - 1
	bt = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	as = 1
	bu = m.G1
	if bu == as {
		s = d
		t = l
		u = H
		v = e
		w = n
		x = g
		y = as
		goto a
	}
	W = bt
	goto C
D:
	bw = 18705640
	bx = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bx - W
	by = 18705676
	bz = *(*int32)(unsafe.Add(a, _consts[30]))
	at = bz - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = at
	au = at
	goto E
G:
	bB = *(*int32)(unsafe.Add(a, _consts[31]))
	I = bB
	goto H
I:
	m.StepsLeft = c - 1
	m.T0[I].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		s = d
		t = l
		u = I
		v = e
		w = n
		x = g
		y = 2
		goto a
	}
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = d
	q = X
	h = g
	goto b
N:
	ax = base.B2i32(n <= g)
	if ax == 0 {
		goto au
	}
	ay = ax
av:
	az = ay
	aA = g + 1
	goto O
au:
	Z = Y + g<<4
	cl = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = cm
	ay = Z
	goto av
P:
	aB = l + 16
	J = n + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = base.B2i32(J < aC)
	if J < aC {
		ai = aD
		l = aB
		aj = q
		ak = e
		n = J
		g = h
		goto m
	}
	aE = aD
	aF = aB
	aG = J
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	bI = base.B2i32(2 < h)
	if 2 < h {
		goto d
	}
	aH = bI
	goto S
U:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = b + 484
	if o == r {
		goto d
	}
	cn = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(r))) = cq
	bK = *(*int32)(unsafe.Add(a, uint32(b)+380))
	aa = base.B2i32(uint32(bK) <= uint32(o))
	f = o
	C = r
	goto V
W:
	if aa != 0 {
		goto aw
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bM) <= uint32(f) {
		goto ax
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(f) < uint32(bO)) {
		bP = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = bP
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
		goto c
	}
aw:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+552))
	N = base.B2i32(bQ == 0)
	goto X
ax:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f
	goto c
Y:
	aL = bR
	goto Z
aa:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(k == 3) != 0 {
		goto ay
	}
az:
	bU = m.G1
	if bU == 0 {
		goto c
	}
	goto ab
ay:
	m.StepsLeft = c - 1
	Fn1656(m, b, f)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		s = N
		t = f
		u = K
		v = B
		w = C
		x = L
		y = 3
		goto a
	}
	goto az
ac:
	bW = *(*int32)(unsafe.Add(a, _consts[27]))
	O = base.B2i32(bW == 0)
	goto ad
ae:
	if O != 0 {
		aO = O
		aP = B
		goto ak
	}
	bY = *(*int32)(unsafe.Add(a, _consts[28]))
	P = bY
	goto af
ag:
	m.StepsLeft = c - 1
	b0 = m.T0[P].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		s = P
		t = f
		u = K
		v = B
		w = C
		x = L
		y = 4
		goto a
	}
	ab = b0
	goto ah
ai:
	b3 = 18705640
	b4 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = b4 - ab
	b5 = 18705676
	b6 = *(*int32)(unsafe.Add(a, _consts[30]))
	aM = b6 - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aM
	aN = aM
	goto aj
al:
	b8 = *(*int32)(unsafe.Add(a, _consts[31]))
	ac = b8
	goto am
an:
	m.StepsLeft = c - 1
	m.T0[ac].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		s = ac
		t = f
		u = K
		v = aP
		w = C
		x = L
		y = 5
		goto a
	}
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	goto d
}
func Fn1821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, r, s, f, aI int32
	var aJ, bu, bv, bw, bx, by, bz, bA, e, bB, aK, bC, w, p, bD, bE int32
	var aL, bF, bG, al, bH, J, bI, aM, aN, K, S, bJ, bK, aO, bL, L int32
	var bM, bN, aP, bO, x, T, bP, aQ, bQ, bR, bS, bT, bU, bV, bW, c int32
	var U, N, am, bX, V, bY, bZ, y, D, b0, b1, b2, W, b3, b4, aR int32
	var b5, q, an, b6, aS, aT, ao, b7, b8, aU, b9, aV, aW, ca, cb, cc int32
	var cd, ce, ap, O, aX, aq, cf, cg, P, E, ch, ci, cj, X, ck, aY int32
	var cl, ar, F, z, cm, cn, co, t, cp, as, cq, Q, cr, cs, ct, cu int32
	var Y, cv, at, cw, cx, cy, cz, cA, aZ, cB, cC, d, Z, cD, cE, cF int32
	var cG, cH, cI, cJ, a0, cK, cL, aa, a1, cM, cN, a2, ab, cO, a3, cP int32
	var au, av, aw, cQ, a4, cR, cS, a5, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var a6, c1, c2, c3, ax, c4, ay, c5, ac, ad, R, a7, a8, c6, c7, az int32
	var a9, ba, ae, af, aA, c8, c9, da, aB, db, aC, aD, aE, bb, bc, dc int32
	var aF, dd, de, df, bd, G, dg, g, h, i, j, k, l, dh, di, dj int32
	var dk, dl, dm, A, dn, do, dp int32
	var dq, H, dr, ag, aG, be, bf, ah, ai, ds, B, bg, dt, aj, bh, n int64
	var du, I, dv, bi, C, u, aH, bj, o float64
	ak = 0
	bk = m.G1
	if bk == 2 {
		goto f
	}
	r = l0
	s = l1
	f = l2
	aI = ak
	aJ = ak
	H = 0
	I = float64(0)
g:
	bu = m.G1
	if bu == 2 {
		goto h
	}
	e = ak
i:
	bB = m.G1
	if bB == 0 {
		goto j
	}
	w = aI
	p = aJ
k:
	bD = m.G1
	if bD == 0 {
		goto l
	}
	ag = H
m:
	bE = m.G1
	aL = 0
	if base.B2i32(bE == aL)|base.B2i32(e == aL) != 0 {
		goto n
	}
	al = r
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	J = al
	aG = ag
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	K = s
	S = w
	ah = aG
	C = I
s:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	L = f
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	x = J
	T = K
w:
	bP = m.G1
	if T != 0 {
		goto x
	}
	aQ = 1
y:
	if aQ != 0 {
		goto z
	}
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
d:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	c = x
	U = T
	N = L
	am = S
	ai = ah
	u = C
D:
	bX = m.G1
	if bX != 0 {
		goto E
	}
	V = base.B2i32(am&1024 == 0)
F:
	bY = m.G1
	if bY == 0 {
		goto G
	}
	y = U
	D = V
H:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	W = N
J:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	q = W
	an = p
L:
	b6 = m.G1
	if b6|an == 0 {
		goto M
	}
	ao = an
N:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	aU = ao
Q:
	b9 = m.G1
	if b9 == 0 {
		goto R
	}
	ap = y
	O = q
	aX = D
	aq = aU
S:
	cf = m.G1
	if cf == 0 {
		goto T
	}
	P = ap
	E = aX
	B = ai
U:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	X = O
W:
	ck = m.G1
	if ck == 0 {
		goto X
	}
	ar = P
	F = X
	z = aq
Y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	t = ar
aa:
	cp = m.G1
	if cp == 0 {
		goto ab
	}
	Q = E
ac:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	ct = m.G1
	if ct == 0 {
		goto af
	}
	Y = c
ag:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
	ay = Y
ai:
	c5 = m.G1
	if c5 == 0 {
		goto aj
	}
	ac = ay
	ad = t
	R = F
	a7 = Q
	a8 = z
	bg = B
	aH = u
ak:
	c6 = m.G1
	if c6 == 0 {
		goto al
	}
	ae = R
	af = a7
	aA = a8
	aj = bg
am:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 9) != 0 {
		goto an
	}
	aB = ac
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	aC = aB
	aD = ad
	aE = ae
	bb = af
	bc = aA
	bh = aj
	bj = aH
aq:
	dc = m.G1
	if dc != 0 {
		goto ar
	}
	aF = aD - 1
as:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
	bd = aE
au:
	G = bd
b:
	dg = m.G1
	if dg == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 36
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dq = *(*int64)(unsafe.Add(a, uint32(v)+20))
	du = *(*float64)(unsafe.Add(a, uint32(v)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	r = bp
	s = bt
	f = bq
	aI = br
	aJ = bs
	H = dq
	I = du
	goto g
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = l
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(A)+20)) = n
	*(*float64)(unsafe.Add(a, uint32(A)+28)) = o
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 36
	m.StepsLeft = b
	return 0
h:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	e = bA
	goto i
j:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aK&63)+uint32(_consts[32]))))
	w = aK
	p = bC - 1
	goto k
l:
	switch p {
	case 0:
	case 1:
		J = r
		aG = H
		goto q
	case 2:
		ac = r
		ad = s
		R = f
		a7 = w
		a8 = p
		bg = H
		aH = I
		goto ak
	case 3:
		c = r
		U = s
		N = f
		am = w
		ai = H
		u = I
		goto D
	default:
		aC = r
		aD = s
		aE = f
		bb = w
		bc = p
		bh = H
		bj = I
		goto aq
	}
	dr = *(*int64)(unsafe.Add(a, uint32(f)))
	ag = dr
	goto m
n:
	m.StepsLeft = b - 1
	bF = Fn1820(m, r, s, ag)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		g = r
		h = s
		i = f
		j = w
		k = p
		n = ag
		o = I
		l = 0
		goto a
	}
	al = bF
	goto o
p:
	m.StepsLeft = b
	return al
r:
	aM = 0
	aN = base.B2i32(w&8 == aM)
	if aN == aM {
		goto aw
	}
	be = *(*int64)(unsafe.Add(a, uint32(f)))
	bf = be
	bi = base.F64_convert_i64_s(be)
ax:
	K = s - 1
	S = aN
	ah = bf
	C = bi
	goto s
aw:
	dv = *(*float64)(unsafe.Add(a, uint32(f)))
	bf = aG
	bi = dv
	goto ax
t:
	m.StepsLeft = b - 1
	bK = Fn1818(m, J, K)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bL = m.G1
	if bL == aO {
		g = J
		h = K
		i = f
		j = S
		k = p
		n = ah
		o = C
		l = aO
		goto a
	}
	L = bK
	goto u
v:
	if L != 0 {
		G = L
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)+100))
	aP = bN + K*40
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+17)))
	x = aP
	T = base.B2i32(bO&144 == 0)
	goto w
x:
	aQ = bP
	goto y
z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 2) != 0 {
		goto ay
	}
az:
	bS = m.G1
	if bS == 0 {
		goto d
	}
	goto A
ay:
	m.StepsLeft = b - 1
	Fn1723(m, x)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = x
		h = T
		i = L
		j = S
		k = p
		n = ah
		o = C
		l = 2
		goto a
	}
	goto az
B:
	bU = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(bU)
	goto d
C:
	if base.F64_ne(C, C) != 0 {
		G = 0
		goto b
	}
	bW = 8
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(bW)
	*(*float64)(unsafe.Add(a, uint32(x))) = C
	m.StepsLeft = b
	return 0
E:
	V = am
	goto F
G:
	if V != 0 {
		ap = U
		O = N
		aX = V
		aq = p
		goto S
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	y = U - 1
	D = bZ
	goto H
I:
	m.StepsLeft = b - 1
	b1 = Fn1818(m, c, y)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = c
		h = y
		i = N
		j = D
		k = p
		n = ai
		o = u
		l = 3
		goto a
	}
	W = b1
	goto J
K:
	if W != 0 {
		G = W
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aR = b4 + y*40
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+17)))
	q = aR
	an = b5 & 144
	goto L
M:
	aS = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aT = base.B2i32(aS == 0)
	if aS == 0 {
		aU = aT
		goto Q
	}
	ao = aT
	goto N
O:
	m.StepsLeft = b - 1
	Fn1782(m, q)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = c
		h = y
		i = q
		j = D
		k = ao
		n = ai
		o = u
		l = 4
		goto a
	}
	goto P
R:
	aV = 0
	if aV < D {
		goto aA
	}
	aW = aV
aB:
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+18)) = uint8(ca)
	cb = 1040
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+80)))
	*(*uint8)(unsafe.Add(a, uint32(cc+y*40)+18)) = uint8(ce)
	m.StepsLeft = b
	return 0
aA:
	aW = D
	goto aB
T:
	ds = int64(*(*int32)(unsafe.Add(a, uint32(O)+12)))
	cg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = ap - 1
	E = cg
	B = ds
	goto U
V:
	m.StepsLeft = b - 1
	ci = Fn1818(m, c, P)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		g = c
		h = P
		i = O
		j = E
		k = aq
		n = B
		o = u
		l = 5
		goto a
	}
	X = ci
	goto W
X:
	if X != 0 {
		G = X
		goto b
	}
	if E != 0 {
		aY = P * 40
		cl = *(*int32)(unsafe.Add(a, uint32(c)+100))
		ar = aY
		F = 0
		z = aY + cl
		goto Y
	}
	m.StepsLeft = b
	return 0
Z:
	m.StepsLeft = b - 1
	cn = Fn1722(m, z, E, B, 0, -1)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		g = c
		h = ar
		i = F
		j = E
		k = z
		n = B
		o = u
		l = 6
		goto a
	}
	t = cn
	goto aa
ab:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(as)+80)))
	*(*uint8)(unsafe.Add(a, uint32(z)+18)) = uint8(cq)
	if t == 0 {
		G = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = t
	Q = as
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1725(m, Q, t)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		g = c
		h = t
		i = F
		j = Q
		k = z
		n = B
		o = u
		l = 7
		goto a
	}
	goto ae
af:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = cu
	goto ag
ah:
	at = 0
	cw = m.G1
	if cw == 2 {
		goto aC
	}
	d = Y
	Z = t
aD:
	cD = m.G1
	if cD == 2 {
		goto aE
	}
	a0 = at
aF:
	cK = m.G1
	if cK == 0 {
		goto aG
	}
	aa = at
	a1 = at
aH:
	cM = m.G1
	if cM == 0 {
		goto aI
	}
	aw = Z
aJ:
	cQ = m.G1
	a4 = 0
	if base.B2i32(cQ == a4)|base.B2i32(a0 == a4) != 0 {
		goto aK
	}
aL:
	cS = m.G1
	if cS == 0 {
		goto aM
	}
	a5 = aw
aN:
	cT = m.G1
	if cT == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c4 = m.G1
	if c4 == 1 {
		g = Y
		h = t
		i = F
		j = Q
		k = z
		n = B
		o = u
		l = 8
		goto a
	}
	ay = ax
	goto ai
aC:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	d = cB
	Z = cC
	goto aD
aP:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = d
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aw
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	ax = 0
	goto c
aE:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	a0 = cJ
	goto aF
aG:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	aa = cL
	a1 = base.B2i32(Z == 3082)
	goto aH
aI:
	if a1|aa&255 == 0 {
		a5 = Z
		goto aN
	}
	cN = base.B2i32(aa&255 == 0)
	if aa&255 == 0 {
		av = cN
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if a2 != 0 {
		av = a2
		goto e
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = ab
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(ab)
	cO = *(*int32)(unsafe.Add(a, uint32(d)+328))
	a3 = cO - 1
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = a3
	if a3 == ab {
		goto aQ
	}
	au = ab
aR:
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(au)
	av = au
e:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 7
	aw = av
	goto aJ
aQ:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+334)))
	au = cP
	goto aR
aK:
	m.StepsLeft = b - 1
	Fn1725(m, d, 7)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aP
	}
	goto aL
aM:
	ax = 7
	goto c
aO:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ax = a5 & cU
	goto c
aj:
	m.StepsLeft = b
	return ay
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dt = int64(*(*int32)(unsafe.Add(a, uint32(R)+12)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(R)+18)))
	a9 = az | 128
	if uint32(az) < 2 {
		goto aS
	}
	ba = a9
aT:
	ae = ba
	af = c7
	aA = a9
	aj = dt
	goto am
aS:
	ba = az
	goto aT
an:
	m.StepsLeft = b - 1
	c9 = Fn1819(m, ac, ad, af, aj, -1, ae)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = ac
		h = ad
		i = ae
		j = af
		k = aA
		n = aj
		o = aH
		l = 9
		goto a
	}
	aB = c9
	goto ao
ap:
	m.StepsLeft = b
	return aB
ar:
	aF = aD
	goto as
at:
	m.StepsLeft = b - 1
	de = Fn1818(m, aC, aF)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		g = aC
		h = aF
		i = aE
		j = bb
		k = bc
		n = bh
		o = bj
		l = 10
		goto a
	}
	bd = de
	goto au
av:
	m.StepsLeft = b
	return G
}
func Fn1967(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, a6, a7, a8, a9, ba, f, bb, bc, bd, be, bf, bg, bh, b, af int32
	var u, ag, aq, ar, as, bi, bj, bk, bl, bm, bn, bo, i, bp, bq, at int32
	var y, d, z, br, au, bs, bt, av, bu, bv, A, B, C, bw, aw, bx int32
	var by, D, bz, ax, bA, ay, az, aA, aB, aC, bB, aD, bC, bD, E, F int32
	var j, bE, bF, aE, bG, G, bH, aF, aG, aH, bI, bJ, H, I, J, bK int32
	var bL, bM, K, bN, aI, aJ, aK, bO, bP, L, N, O, bQ, bR, bS, P int32
	var bT, ah, aL, aM, ai, aj, ak, bU, bV, bW, Q, bX, bY, bZ, v, b0 int32
	var b1, R, S, b2, b3, b4, T, b5, aN, aO, U, w, V, W, al, am int32
	var b6, b7, b8, aP, b9, aQ, aR, ca, e, cb, k, l, n, o, p, cc int32
	var cd, ce, cf, cg, ch, g, ci, cj, ck int32
	var aS, cl, cm, cn, X, aT, aU, aV, aW, co, aX, an, cp, Y, aY, aZ int64
	var h, s, Z, a0, ao, ap, a1, a2, aa, ab, ac, a3, t, ad, ae, cq int64
	var a4, a5, q, r int64
	x = 0
	aS = 0
	a6 = m.G1
	if a6 == 2 {
		goto c
	}
	b = l0
	af = l1
	X = l2
	u = l3
	ag = l4
	aq = x
	ar = x
	as = x
	aT = aS
	aU = aS
d:
	bi = m.G1
	if bi == 2 {
		goto e
	}
	i = x
f:
	bp = m.G1
	if bp == 0 {
		goto g
	}
	y = aq
	d = ar
	z = as
	h = aT
	s = aU
h:
	br = m.G1
	if z != 0 {
		goto i
	}
	au = 1
j:
	if au == 0 {
		e = y
		goto a
	}
	bs = m.G1
	if bs == 0 {
		goto k
	}
	A = af
	ao = X
	B = y
	C = z
l:
	bw = m.G1
	aw = 0
	if base.B2i32(bw == aw)|base.B2i32(i == aw) != 0 {
		goto m
	}
	D = B
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	ay = A
	a1 = ao
	az = D
p:
	aA = ay
	a2 = a1
	aB = az
	aC = C
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	E = aA
	aa = a2
	F = aB
	j = aC
s:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	G = F
u:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	H = E
	ab = aa
	I = u
	J = G
w:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	K = J
y:
	bN = m.G1
	if bN == 0 {
		goto z
	}
	L = H
	ac = ab
	N = I
	O = K
A:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	P = O
C:
	bT = m.G1
	if bT == 0 {
		goto D
	}
	ai = L
	aj = N
	ak = P
	t = s
E:
	bU = m.G1
	if bU == 0 {
		goto F
	}
	Q = ai
	ad = ac
G:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	v = ak
I:
	b0 = m.G1
	if b0 == 0 {
		goto J
	}
	R = Q
	ae = ad
	S = aj
K:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
	T = v
M:
	b5 = m.G1
	if b5 == 0 {
		goto N
	}
	W = R
	al = S
	am = T
O:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 6) != 0 {
		goto P
	}
	aP = am
Q:
	b9 = m.G1
	if b9 == 0 {
		goto R
	}
	a4 = t
S:
	aQ = W
	aR = aP
	a5 = a4
T:
	ca = m.G1
	if ca == 0 {
		goto U
	}
V:
	e = aR
a:
	cb = m.G1
	if cb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 52
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	cl = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	be = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cm = *(*int64)(unsafe.Add(a, uint32(f)+32))
	cn = *(*int64)(unsafe.Add(a, uint32(f)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bb
	af = bh
	X = cl
	u = bc
	ag = bd
	aq = be
	ar = bf
	as = bg
	aT = cm
	aU = cn
	goto d
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = p
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = o
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 52
	m.StepsLeft = c
	return 0
e:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	i = bo
	goto f
g:
	bq = m.G0
	at = bq - 16
	m.G0 = at
	aV = 0
	aW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if aW == aV {
		goto X
	}
	aX = 1
	an = int64(*(*uint32)(unsafe.Add(a, uint32(b)+156)))
	cp = base.I64_div_s(aW-aX, an)
	Y = (cp + aX) * an
	aY = an
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	aZ = Y + aY
	y = 101
	d = at
	z = base.B2i32(X < aZ)
	h = Y
	s = aZ
	goto h
X:
	co = int64(*(*uint32)(unsafe.Add(a, uint32(b)+156)))
	Y = aV
	aY = co
	goto Y
i:
	au = br
	goto j
k:
	if af == 0 {
		goto Z
	}
	a0 = X
aa:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	A = d + 4
	ao = a0
	B = av
	C = bv
	goto l
Z:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bt = base.B2i32(h == Z)
	if h == Z {
		aA = bt
		a2 = Z
		aB = y
		aC = z
		goto q
	}
	a0 = Z
	goto aa
m:
	m.StepsLeft = c - 1
	bx = m.T0[C].(func(*base.Module, int32, int32, int32, int64) int32)(m, B, A, 8, h)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		k = A
		q = ao
		l = u
		n = B
		o = C
		r = s
		p = 0
		goto b
	}
	D = bx
	goto n
o:
	if D != 0 {
		e = D
		goto a
	}
	ax = 101
	ap = *(*int64)(unsafe.Add(a, uint32(d)+4))
	bA = base.B2i32(ap != -2926318169871755815)
	if ap != -2926318169871755815 {
		e = ax
		goto a
	}
	ay = bA
	a1 = ap
	az = ax
	goto p
r:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bC = *(*int32)(unsafe.Add(a, uint32(aD)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	E = d + 12
	aa = h + 8
	F = aD
	j = bD
	goto s
t:
	m.StepsLeft = c - 1
	bF = m.T0[j].(func(*base.Module, int32, int32, int32, int64) int32)(m, F, E, 4, aa)
	a = m.M
	c = m.StepsLeft
	aE = 1
	bG = m.G1
	if bG == aE {
		k = E
		q = aa
		l = u
		n = F
		o = j
		r = s
		p = aE
		goto b
	}
	G = bF
	goto u
v:
	if G != 0 {
		e = G
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = 16711935
	*(*int32)(unsafe.Add(a, uint32(u))) = base.I32_rotr(aF&aG, int32(8)) | base.I32_rotr(aF, int32(24))&aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	H = d + 12
	ab = h + 12
	I = bJ
	J = aH
	goto w
x:
	m.StepsLeft = c - 1
	bL = m.T0[I].(func(*base.Module, int32, int32, int32, int64) int32)(m, J, H, 4, ab)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		k = H
		q = ab
		l = I
		n = J
		o = j
		r = s
		p = 2
		goto b
	}
	K = bL
	goto y
z:
	if K != 0 {
		e = K
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = 16711935
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = base.I32_rotr(aI&aJ, int32(8)) | base.I32_rotr(aI, int32(24))&aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bO = *(*int32)(unsafe.Add(a, uint32(aK)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	L = d + 12
	ac = h + 16
	N = bP
	O = aK
	goto A
B:
	m.StepsLeft = c - 1
	bR = m.T0[N].(func(*base.Module, int32, int32, int32, int64) int32)(m, O, L, 4, ac)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		k = L
		q = ac
		l = N
		n = O
		o = j
		r = s
		p = 3
		goto b
	}
	P = bR
	goto C
D:
	if P != 0 {
		e = P
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = 16711935
	aM = base.I32_rotr(ah, int32(24)) & aL
	*(*int32)(unsafe.Add(a, uint32(ag))) = base.I32_rotr(ah&aL, int32(8)) | aM
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ai = base.B2i32(a3 == 0)
	aj = aM
	ak = ah
	t = a3
	goto E
F:
	if ai != 0 {
		bW = *(*int32)(unsafe.Add(a, uint32(b)+68))
		Q = bW
		ad = h + 20
		goto G
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aQ = bV
	aR = 0
	a5 = t
	goto T
H:
	m.StepsLeft = c - 1
	bY = Fn1970(m, Q, ad, d)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		k = Q
		q = ad
		l = aj
		n = ak
		o = j
		r = t
		p = 4
		goto b
	}
	v = bY
	goto I
J:
	if v != 0 {
		e = v
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = b1
	ae = h + 24
	S = d + 12
	goto K
L:
	m.StepsLeft = c - 1
	b3 = Fn1970(m, R, ae, S)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		k = R
		q = ae
		l = S
		n = v
		o = j
		r = t
		p = 5
		goto b
	}
	T = b3
	goto M
N:
	if T != 0 {
		e = T
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aN == 0 {
		goto ab
	}
	U = aN
ac:
	w = 101
	if uint32(U-65537) < 4294902271 {
		e = w
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(V-65537) < 4294901791 {
		e = w
		goto a
	}
	if (U+131071)&U != 0 {
		e = w
		goto a
	}
	if (V+131071)&V != 0 {
		e = w
		goto a
	}
	W = V
	al = d + 12
	am = w
	goto O
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO
	U = aO
	goto ac
P:
	m.StepsLeft = c - 1
	b7 = Fn1908(m, b, al, -1)
	a = m.M
	c = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		k = W
		q = ae
		l = al
		n = am
		o = j
		r = t
		p = 6
		goto b
	}
	aP = b7
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	cq = *(*int64)(unsafe.Add(a, uint32(b)+80))
	a4 = cq
	goto S
U:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5 + base.I64_extend_i32_u(aQ)
	goto V
W:
	m.G0 = d + 16
	m.StepsLeft = c
	return e
}
func Fn2280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, aB, aC, aD, aE, aF, o, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var c, d, u, v, w, x, e, ak, G, aP, aQ, aR, aS, aT, aU, aV int32
	var g, aW, y, aX, al, z, q, aY, am, aZ, an, a0, a1, Y, a2, ao int32
	var a3, a4, H, a5, a6, I, a7, a8, ap, a9, t, ba, bb, bc, A, bd int32
	var be, bf, r, bg, bh, J, bi, bj, bk, Z, bl, bm, bn, aa, bo, bp int32
	var bq, B, br, aq, ab, bs, bt, K, bu, bv, bw, ar, L, ac, bx, f int32
	var ad, by, as, at, ae, bz, bA, au, av, af, ag, N, O, bB, bC, bD int32
	var P, bE, bF, bG, bH, ah, bI, C, Q, R, S, T, bJ, bK, s, U int32
	var D, E, F, bL, V, bM, bN, W, bO, bP, aw, bQ, ai, bR, bS, aj int32
	var bT, bU, bV, h, i, j, k, l, n, bW, bX, bY, bZ, b0, b1, p int32
	var b2, b3, b4 int32
	var ax, ay, az, aA int64
	_, _ = bm, bp
	X = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	c = l0
	d = l1
	u = l2
	v = l3
	w = l4
	x = l5
	e = l6
	ak = X
	G = X
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	g = X
j:
	aW = m.G1
	if aW != 0 {
		goto k
	}
	y = base.B2i32(u != 86)
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	z = y
	q = G
n:
	aY = m.G1
	if q != 0 {
		goto o
	}
	am = 1
p:
	if am != 0 {
		goto q
	}
	ao = z
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	H = ao
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	I = H
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	t = I
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	A = q
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	r = t
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
	J = A
D:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	Z = J
F:
	bl = m.G1
	if bl == 0 {
		goto G
	}
	aq = r
	ab = Z
H:
	bs = m.G1
	if bs == 0 {
		goto I
	}
	K = aq
J:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	ar = K
L:
	L = ar
	ac = ab
M:
	bx = m.G1
	if bx|L == 0 {
		s = c
		U = d
		D = e
		E = L
		F = ac
		goto b
	}
	f = L
	ad = ac
d:
	by = m.G1
	if by == 0 {
		goto N
	}
	ag = d
	N = e
	O = ad
O:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
	P = ag
Q:
	bE = m.G1
	if bE == 0 {
		goto R
	}
S:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 6) != 0 {
		goto T
	}
	ah = c
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	C = ah
	Q = P
	R = N
	S = f
	T = O
e:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 7) != 0 {
		goto W
	}
X:
	s = C
	U = Q
	D = R
	E = S
	F = T
b:
	bL = m.G1
	if bL != 0 {
		goto Y
	}
	V = base.B2i32(x == 0)
Z:
	bM = m.G1
	if bM == 0 {
		goto aa
	}
	W = V
ab:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 8) != 0 {
		goto ac
	}
ad:
	aw = W
ae:
	bQ = m.G1
	if bQ != 0 {
		goto af
	}
	ai = base.B2i32(v == 0)
ag:
	bR = m.G1
	if bR == 0 {
		goto ah
	}
	aj = s
ai:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 9) != 0 {
		goto aj
	}
f:
	bV = m.G1
	if bV == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 36
	aF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aG
	d = aO
	u = aH
	v = aI
	w = aJ
	x = aK
	e = aL
	ak = aM
	G = aN
	goto h
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = n
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = l
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 36
	m.StepsLeft = b
	return 0
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	g = aV
	goto j
k:
	y = ak
	goto l
m:
	if base.B2i32(y == 0)&base.B2i32(w == 89) != 0 {
		C = c
		Q = d
		R = e
		S = y
		T = G
		goto e
	}
	if u != 87 {
		goto al
	}
	switch w - 86 {
	case 0, 3:
		C = c
		Q = d
		R = e
		S = y
		T = G
		goto e
	default:
	}
al:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	z = al
	q = base.B2i32(al == 0)
	goto n
o:
	am = aY
	goto p
q:
	aZ = m.G1
	an = 0
	if base.B2i32(aZ == an)|base.B2i32(g == an) != 0 {
		goto am
	}
	Y = z
an:
	a2 = m.G1
	if a2 == 0 {
		L = Y
		ac = q
		goto M
	}
	ao = Y
	goto r
am:
	m.StepsLeft = b - 1
	a0 = Fn1677(m, z, 100)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		h = c
		i = d
		j = e
		k = z
		l = q
		n = 0
		goto a
	}
	Y = a0
	goto an
s:
	a4 = *(*int32)(unsafe.Add(a, _consts[27]))
	H = base.B2i32(a4 == 0)
	goto t
u:
	if H != 0 {
		aq = H
		ab = q
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[33]))
	I = a6
	goto v
w:
	m.StepsLeft = b - 1
	a8 = m.T0[I].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	ap = 1
	a9 = m.G1
	if a9 == ap {
		h = c
		i = d
		j = e
		k = I
		l = q
		n = ap
		goto a
	}
	t = a8
	goto x
y:
	bb = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(bb) <= 99 {
		goto ao
	}
ap:
	ax = *(*int64)(unsafe.Add(a, _consts[35]))
	if ax <= 0 {
		goto c
	}
	ay = base.I64_extend_i32_s(t)
	az = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if ax-ay <= az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 0
c:
	bc = *(*int32)(unsafe.Add(a, _consts[37]))
	A = bc
	goto z
ao:
	*(*int32)(unsafe.Add(a, _consts[34])) = 100
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[36])) = 1
	aA = *(*int64)(unsafe.Add(a, _consts[38]))
	if aA == 0 {
		goto c
	}
	if az < aA-ay {
		goto c
	}
	s = c
	U = d
	D = e
	E = t
	F = q
	goto b
A:
	m.StepsLeft = b - 1
	be = m.T0[A].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		h = c
		i = d
		j = e
		k = t
		l = A
		n = 2
		goto a
	}
	r = be
	goto B
C:
	if r == 0 {
		s = c
		U = d
		D = e
		E = r
		F = A
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, _consts[28]))
	J = bh
	goto D
E:
	m.StepsLeft = b - 1
	bj = m.T0[J].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		h = c
		i = d
		j = e
		k = r
		l = J
		n = 3
		goto a
	}
	Z = bj
	goto F
G:
	bm = 18705640
	bn = *(*int32)(unsafe.Add(a, _consts[29]))
	aa = bn + Z
	*(*int32)(unsafe.Add(a, _consts[29])) = aa
	bo = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(bo) < uint32(aa) {
		goto ar
	}
as:
	bp = 18705676
	bq = *(*int32)(unsafe.Add(a, _consts[30]))
	B = bq + 1
	*(*int32)(unsafe.Add(a, _consts[30])) = B
	br = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(B) <= uint32(br) {
		f = r
		ad = B
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = B
	f = r
	ad = B
	goto d
ar:
	*(*int32)(unsafe.Add(a, _consts[39])) = aa
	goto as
I:
	bt = *(*int32)(unsafe.Add(a, _consts[37]))
	K = bt
	goto J
K:
	m.StepsLeft = b - 1
	bv = m.T0[K].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		h = c
		i = d
		j = e
		k = K
		l = ab
		n = 4
		goto a
	}
	ar = bv
	goto L
N:
	as = 0
	at = base.B2i32(d == as)
	base.MemoryFill(m, f, as, int32(100))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(u)
	if d != 0 {
		goto at
	}
	ae = 90
au:
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ae)
	if e == 0 {
		goto av
	}
	av = ae
	af = e
aw:
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(af)
	ag = av
	N = af
	O = at
	goto O
at:
	ae = d
	goto au
av:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+120)))
	au = bA << 30 >> 31
	av = au
	af = au & 67
	goto aw
P:
	m.StepsLeft = b - 1
	bC = Fn2450(m, c, x)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = c
		i = ag
		j = N
		k = f
		l = O
		n = 5
		goto a
	}
	P = bC
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = P
	goto S
T:
	m.StepsLeft = b - 1
	bG = Fn2450(m, c, v)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		h = c
		i = P
		j = N
		k = f
		l = O
		n = 6
		goto a
	}
	ah = bG
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ah
	m.StepsLeft = b
	return f
W:
	m.StepsLeft = b - 1
	Fn1718(m, C, 16842166, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		h = C
		i = Q
		j = R
		k = S
		l = T
		n = 7
		goto a
	}
	goto X
Y:
	V = U
	goto Z
aa:
	if V != 0 {
		aw = V
		goto ae
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	W = bN
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1657(m, W, x)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		h = s
		i = W
		j = D
		k = E
		l = F
		n = 8
		goto a
	}
	goto ad
af:
	ai = aw
	goto ag
ah:
	if ai != 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = bS
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1657(m, aj, v)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = aj
		i = ai
		j = D
		k = E
		l = F
		n = 9
		goto a
	}
	goto f
ak:
	m.StepsLeft = b
	return 0
}
func Fn2509(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bw, bx, by, bz, bA, c, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, T, au, U, aM, V, aN, W, aO, aP, X int32
	var Y, Z, aa, ab, ac, bQ, bR, bS, bT, bU, bV, bW, v, bX, aQ, aR int32
	var aS, av, aT, g, l, bY, bZ, b0, b1, ad, f, n, b2, b3, ae, b4 int32
	var aU, b5, b6, o, b7, aV, aw, b8, b9, aW, ca, i, cb, cc, aX, aY int32
	var aZ, a0, a1, af, ag, h, cd, ce, ax, cf, a2, j, p, a3, A, a4 int32
	var a5, a6, w, ah, x, a7, cg, a8, ch, B, q, r, s, ci, a9, cj int32
	var ck, cl, cm, ba, ay, cn, co, bb, az, cp, cq, cr, bc, cs, bd, aA int32
	var k, ct, aB, aC, cu, be, bf, bg, C, t, y, bh, bi, cv, bj, D int32
	var ai, cw, u, cx, cy, cz, aj, cA, bk, bl, aD, cB, bm, bn, aE, aF int32
	var cC, E, z, cD, ak, aG, bo, al, cE, aH, cF, aI, am, cG, aJ, bp int32
	var an, F, aK, bq, br, bs, bt, ao, ap, aq, ar, as, cH, aL, bu, cI int32
	var cJ, cK, cL, cM, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var cN, cO, cP, cQ, cR, cS, d, cT, cU, cV int32
	var at, bv int64
	e = 0
	bw = m.G1
	if bw == 2 {
		goto h
	}
	T = l0
	au = l1
	U = e
	aM = e
	V = e
	aN = e
	W = e
	aO = e
	aP = e
	X = e
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
i:
	bQ = m.G1
	if bQ == 2 {
		goto j
	}
	v = e
k:
	bX = m.G1
	if bX == 0 {
		goto l
	}
	av = au
	aT = aM
	g = aN
	l = aP
m:
	bY = m.G1
	if bY == 0 {
		goto n
	}
	ad = av
	f = aT
	n = aO
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	ae = ad
q:
	b4 = m.G1
	aU = 0
	if base.B2i32(b4 == aU)|base.B2i32(v == aU) != 0 {
		goto r
	}
	o = ae
s:
	b7 = m.G1
	if b7 == 0 {
		goto t
	}
	aw = U
u:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	i = o
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	a0 = aw
	a1 = n
y:
	af = i
	ag = a0
	h = a1
c:
	cd = m.G1
	if cd == 0 {
		goto z
	}
	ax = af
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	a2 = ax
	j = X
	p = Z
	a3 = aa
	A = ac
C:
	a4 = a2
	a5 = ag
	a6 = V
	w = W
	ah = Y
	x = a3
	a7 = ab
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg == 0 {
		goto E
	}
	B = a4
	q = a5
	r = a6
	s = a7
F:
	ci = m.G1
	if s != 0 {
		goto G
	}
	a9 = 1
H:
	if a9 != 0 {
		goto I
	}
	ay = B
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	az = ay
L:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(v == 3) != 0 {
		goto M
	}
	bc = az
N:
	cs = m.G1
	if cs == 0 {
		goto O
	}
	aA = bc
	k = ah
P:
	ct = m.G1
	if ct == 0 {
		goto Q
	}
	bf = aA
	bg = q
	C = s
R:
	t = bf
	y = bg
	bh = r
	bi = w
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto T
	}
	D = bh
	ai = bi
U:
	cw = m.G1
	if cw == 0 {
		goto V
	}
	u = ai
W:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(v == 4) != 0 {
		goto X
	}
	aj = D
Y:
	cA = m.G1
	if cA == 0 {
		goto Z
	}
	bl = aj
	aD = u
aa:
	cB = m.G1
	if cB == 0 {
		goto ab
	}
	bn = bl
ac:
	aE = bn
	aF = aD
ad:
	cC = m.G1
	if cC == 0 {
		goto ae
	}
	E = aE
	z = aF
d:
	cD = m.G1
	if cD == 0 {
		goto af
	}
	bq = y
	br = E
	bs = z
	bt = k
ag:
	ao = bq
	ap = br
	aq = bs
	ar = bt
	as = C
e:
	cH = m.G1
	if cH == 0 {
		goto ah
	}
g:
	cJ = m.G1
	if cJ == 0 {
		goto ai
	}
a:
	cM = m.G1
	if cM == 0 {
		goto aj
	}
ak:
	m.StepsLeft = b
	return
h:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 60
	bA = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = bB
	au = bP
	U = bC
	aM = bD
	V = bE
	aN = bF
	W = bG
	aO = bH
	aP = bI
	X = bJ
	Y = bK
	Z = bL
	aa = bM
	ab = bN
	ac = bO
	goto i
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = S
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = R
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 60
	m.StepsLeft = b
	return
j:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	v = bW
	goto k
l:
	aQ = m.G0
	aR = aQ + -64
	m.G0 = aR
	aS = *(*int32)(unsafe.Add(a, uint32(au)+56))
	av = base.B2i32(aS == 0)
	aT = aQ
	g = aR
	l = aS
	goto m
n:
	if av != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+4)))
	ad = b1 & 64
	f = bZ
	n = 0
	goto o
p:
	if ad != 0 {
		af = ad
		ag = U
		h = n
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = b3
	goto q
r:
	m.StepsLeft = b - 1
	b5 = Fn2479(m, ae, l)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		G = ae
		H = U
		I = V
		J = W
		K = n
		L = X
		N = Y
		O = Z
		P = aa
		Q = ab
		R = ac
		S = 0
		goto b
	}
	o = b5
	goto s
t:
	aV = base.B2i32(o == 0)
	if o == 0 {
		af = o
		ag = aV
		h = n
		goto c
	}
	aw = aV
	goto u
v:
	m.StepsLeft = b - 1
	b9 = Fn2326(m, f, 1205, o)
	a = m.M
	b = m.StepsLeft
	aW = 1
	ca = m.G1
	if ca == aW {
		G = o
		H = aw
		I = V
		J = W
		K = n
		L = X
		N = Y
		O = Z
		P = aa
		Q = ab
		R = ac
		S = aW
		goto b
	}
	i = b9
	goto w
x:
	cc = base.B2i32(i == 0)
	if i == 0 {
		af = i
		ag = cc
		h = n
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if aX == 0 {
		goto al
	}
	aZ = aX
am:
	a0 = aZ
	a1 = i
	goto y
al:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+296))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(f)+296)) = i
	aZ = aY
	goto am
z:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = base.B2i32(ce <= 0)
	goto A
B:
	if ax != 0 {
		goto g
	}
	a2 = g + 36
	j = g + 4
	p = g + 44
	a3 = 0
	A = l + 12
	goto C
E:
	a8 = A + x*24
	ch = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(j))) = at
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	B = f
	q = ch
	r = a8
	s = base.B2i32(h == 0)
	goto F
G:
	a9 = ci
	goto H
I:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(v == 2) != 0 {
		goto an
	}
ao:
	cl = m.G1
	if cl != 0 {
		goto ap
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = cm
aq:
	ay = ba
	goto J
an:
	m.StepsLeft = b - 1
	Fn2327(m, B, q, g)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		G = B
		H = q
		I = r
		J = w
		K = h
		L = j
		N = ah
		O = p
		P = x
		Q = s
		R = A
		S = 2
		goto b
	}
	goto ao
ap:
	ba = B
	goto aq
K:
	co = *(*int32)(unsafe.Add(a, uint32(ay)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(co)+83)))
	if bb != 0 {
		goto a
	}
	az = bb
	goto L
M:
	m.StepsLeft = b - 1
	cq = Fn2153(m, T, q)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		G = az
		H = q
		I = r
		J = w
		K = h
		L = j
		N = ah
		O = p
		P = x
		Q = s
		R = A
		S = 3
		goto b
	}
	bc = cq
	goto N
O:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aA = base.B2i32(bd == 0)
	k = bd
	goto P
Q:
	if aA != 0 {
		ao = q
		ap = r
		aq = w
		ar = k
		as = s
		goto e
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aB
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(p))) = bv
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 1180
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = f
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	cu = base.B2i32(aC <= aB)
	if aC <= aB {
		ao = cu
		ap = r
		aq = w
		ar = k
		as = s
		goto e
	}
	be = k + 8
	bf = aC
	bg = be
	C = be
	goto R
T:
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	D = bj
	ai = base.B2i32(bj == 0)
	goto U
V:
	if ai != 0 {
		bl = D
		aD = ai
		goto aa
	}
	u = g + 36
	goto W
X:
	m.StepsLeft = b - 1
	cy = Fn1837(m, u, D)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		G = t
		H = y
		I = D
		J = u
		K = h
		L = j
		N = k
		O = p
		P = x
		Q = C
		R = A
		S = 4
		goto b
	}
	aj = cy
	goto Y
Z:
	if aj != 0 {
		E = aj
		z = u
		goto d
	}
	bk = base.B2i32(1 < t)
	if 1 < t {
		aE = bk
		aF = u
		goto ad
	}
	E = bk
	z = u
	goto d
ab:
	bm = base.B2i32(t < 2)
	if t < 2 {
		E = bm
		z = aD
		goto d
	}
	bn = bm
	goto ac
ae:
	t = t - 1
	y = y + 16
	bh = aE
	bi = aF
	goto S
af:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if ak <= 0 {
		ao = y
		ap = E
		aq = z
		ar = ak
		as = C
		goto e
	}
	aG = 0
	bo = z
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = C + aG<<4
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(al)+9)))
	if cE&3 != 0 {
		an = al
		F = bo
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+300))
	cF = base.B2i32(aH == 0)
	if aH == 0 {
		an = al
		F = cF
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = aH
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	aJ = base.B2i32(cG != aI)
	if aJ == 0 {
		goto at
	}
	bp = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if bp != 0 {
		am = bp
		goto as
	}
	an = aI
	F = aJ
f:
	aK = aG + 1
	if ak != aK {
		aG = aK
		bo = F
		goto ar
	}
	bq = an
	br = aK
	bs = F
	bt = ak
	goto ag
at:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = aI
	F = aJ
	goto f
ah:
	aL = x + 1
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	cI = base.B2i32(aL < bu)
	if aL < bu {
		a4 = cI
		a5 = ao
		a6 = ap
		w = aq
		ah = ar
		x = aL
		a7 = as
		goto D
	}
	goto g
ai:
	if h == 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+296))
	if h != cK {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+296)) = cL
	goto a
aj:
	m.G0 = g - -64
	goto ak
}
func Fn2547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, aB, aC, aD, aE, aF, f, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, g, w, F, V, W, al, am, an, ao, X, aQ, aR, aS, aT, aU int32
	var aV, aW, j, aX, aY, I, aZ, ap, a0, J, h, G, x, a1, aq, ar int32
	var a2, a3, k, a4, a5, l, a6, a7, as, a8, b, a9, u, ba, bb, bc int32
	var at, bd, K, be, bf, bg, d, bh, au, L, bi, N, bj, bk, bl, Y int32
	var bm, O, Z, bn, bo, bp, y, P, aa, bq, br, bs, bt, bu, z, ab int32
	var bv, bw, bx, e, by, bz, Q, bA, bB, bC, ac, av, aw, ad, ae, R int32
	var af, ag, bD, bE, bF, A, S, T, H, U, bG, bH, bI, ah, bJ, bK int32
	var ai, bL, ax, ay, aj, az, aA, bM, bN, ak, bO, bP, bQ, n, o, p int32
	var q, r, s, t, bR, bS, bT, bU, bV, bW, i, bX, bY, bZ int32
	var B, C, D, E int64
	v = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	g = l0
	w = l1
	F = l2
	V = l3
	W = l4
	al = v
	am = v
	an = v
	ao = v
	X = v
f:
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	j = v
h:
	aX = m.G1
	if aX == 0 {
		goto i
	}
	J = al
	h = am
	G = an
	x = ao
j:
	a1 = m.G1
	aq = 0
	if base.B2i32(a1 == aq)|base.B2i32(j == aq) != 0 {
		goto k
	}
	k = X
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	l = J
n:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	b = F
p:
	a9 = m.G1
	if a9 != 0 {
		goto q
	}
	u = base.B2i32(k == 0)
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	K = w
t:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	d = l
v:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	O = g
	Z = K
x:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
z:
	bp = m.G1
	if bp == 0 {
		goto b
	}
	y = O
	P = Z
	aa = d
c:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	z = P
	ab = aa
B:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(j == 4) != 0 {
		goto C
	}
	e = ab
D:
	by = m.G1
	if by == 0 {
		goto E
	}
	av = b
	aw = u
F:
	ad = y
	ae = z
	R = av
	af = e
	ag = aw
G:
	bD = m.G1
	if bD == 0 {
		goto H
	}
I:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(j == 5) != 0 {
		goto J
	}
K:
	A = ad
	S = ae
	T = R
	H = af
	U = ag
d:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 6) != 0 {
		goto L
	}
	ah = T
M:
	bJ = m.G1
	if bJ == 0 {
		goto N
	}
	ax = A
	ay = S
	aj = ah
	az = H
	aA = U
O:
	bM = m.G1
	if bM == 0 {
		goto P
	}
	ak = ax
Q:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(j == 7) != 0 {
		goto R
	}
b:
	bQ = m.G1
	if bQ == 0 {
		goto S
	}
T:
	m.StepsLeft = c
	return
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 40
	aF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aG
	w = aP
	F = aH
	V = aI
	W = aJ
	al = aK
	am = aL
	an = aM
	ao = aN
	X = aO
	goto f
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = t
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = s
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 40
	m.StepsLeft = c
	return
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	j = aW
	goto h
i:
	aY = m.G0
	I = aY - 16
	m.G0 = I
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	J = I + 12
	h = ap
	G = a0
	x = I
	goto j
k:
	ar = 0
	m.StepsLeft = c - 1
	a2 = Fn2383(m, F, J, h, ar)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		n = g
		o = w
		p = F
		q = J
		r = G
		s = X
		t = ar
		goto a
	}
	k = a2
	goto l
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = a5
	goto n
o:
	m.StepsLeft = c - 1
	a7 = Fn1677(m, G, 52)
	a = m.M
	c = m.StepsLeft
	as = 1
	a8 = m.G1
	if a8 == as {
		n = g
		o = w
		p = F
		q = l
		r = G
		s = k
		t = as
		goto a
	}
	b = a7
	goto p
q:
	u = G
	goto r
s:
	if u != 0 {
		y = g
		P = w
		aa = l
		goto c
	}
	if l < 0 {
		y = g
		P = w
		aa = l
		goto c
	}
	if b == 0 {
		goto b
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	bb = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(bb)
	bc = 156
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bc)
	if l != 0 {
		goto U
	}
	at = 545261568
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	K = bd
	goto t
U:
	at = 276826112
	goto V
u:
	m.StepsLeft = c - 1
	bf = Fn1677(m, K, 52)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		n = g
		o = K
		p = b
		q = l
		r = u
		s = k
		t = 2
		goto a
	}
	d = bf
	goto v
w:
	au = 0
	L = base.B2i32(d == au)
	if L != au {
		bm = *(*int32)(unsafe.Add(a, uint32(h)))
		O = bm
		Z = L
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bi & 4194824
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N + 1
	bj = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(bj)
	bk = 47
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(bl)+140))
	if Y <= N {
		ad = g
		ae = L
		R = Y
		af = d
		ag = N
		goto G
	}
	A = g
	S = L
	T = Y
	H = d
	U = N
	goto d
y:
	m.StepsLeft = c - 1
	Fn1657(m, O, b)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		n = O
		o = Z
		p = b
		q = d
		r = u
		s = k
		t = 3
		goto a
	}
	goto z
A:
	br = base.B2i32(b == 0)
	if b == 0 {
		goto b
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	bs = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(bs)
	bt = 176
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	z = bu
	ab = br
	goto B
C:
	m.StepsLeft = c - 1
	bw = Fn1677(m, z, 52)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		n = y
		o = z
		p = b
		q = ab
		r = u
		s = k
		t = 4
		goto a
	}
	e = bw
	goto D
E:
	if e == 0 {
		ax = y
		ay = z
		aj = b
		az = e
		aA = u
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bz & 4194824
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q + 1
	bA = 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+34)) = uint16(bA)
	bB = 47
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(bC)+140))
	if Q < ac {
		A = y
		S = z
		T = ac
		H = e
		U = Q
		goto d
	}
	av = ac
	aw = Q
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	goto I
J:
	m.StepsLeft = c - 1
	Fn1718(m, h, 16968314, x)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		n = ad
		o = ae
		p = R
		q = af
		r = ag
		s = k
		t = 5
		goto a
	}
	goto K
L:
	m.StepsLeft = c - 1
	bH = Fn2516(m, A, H, 3)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		n = A
		o = S
		p = T
		q = H
		r = U
		s = k
		t = 6
		goto a
	}
	ah = bH
	goto M
N:
	bK = *(*int32)(unsafe.Add(a, uint32(A)+24))
	ai = bK + ah*48
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = V
	*(*uint8)(unsafe.Add(a, uint32(ai)+15)) = uint8(W)
	bL = 64
	*(*uint16)(unsafe.Add(a, uint32(ai)+12)) = uint16(bL)
	goto b
P:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = bN
	goto Q
R:
	m.StepsLeft = c - 1
	Fn1657(m, ak, aj)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		n = ak
		o = ay
		p = aj
		q = az
		r = aA
		s = k
		t = 7
		goto a
	}
	goto b
S:
	m.G0 = x + 16
	goto T
}
func Fn2572(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, ax, ay, az, aA, aB, q, aC, aD, aE, aF, aG, u, e, aa, ab int32
	var K, aH, aI, aJ, aK, aL, aM, aN, g, aO, L, v, w, aP, x, ac int32
	var ad, y, p, r, z, aQ, aR, A, aS, aT, B, aU, ae, aV, aW, N int32
	var aX, aY, af, aZ, a0, ag, ah, ai, aj, O, a1, a2, C, a3, ak, a4 int32
	var a5, a6, al, am, P, a7, a8, b, D, Q, R, a9, S, an, T, d int32
	var h, ba, E, bb, bc, bd, be, bf, bg, bh, bi, ao, ap, U, bj, bk int32
	var bl, bm, V, bn, bo, F, bp, bq, G, br, bs, bt, W, bu, bv, bw int32
	var bx, by, aq, ar, as, bz, bA, H, bB, bC, bD, bE, at, X, bF, f int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, o, bQ, bR, I, bS, bT int32
	var J, bU, bV, bW, Y, bX, bY, bZ, b0, b1, au, av, aw, b2, b3, Z int32
	var b4, b5, b6, i, j, k, l, n, b7, b8, b9, ca, cb, cc, s, cd int32
	var ce, cf int32
	_, _, _, _, _, _ = aY, aZ, bv, bx, bY, b0
	t = 0
	ax = m.G1
	if ax == 2 {
		goto h
	}
	u = l0
	e = l1
	aa = t
	ab = t
	K = t
i:
	aH = m.G1
	if aH == 2 {
		goto j
	}
	g = t
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	v = aa
	w = ab
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	y = u
	p = v
	r = w
	z = K
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	A = y
q:
	aS = m.G1
	if aS == 0 {
		goto r
	}
	B = A
s:
	aU = m.G1
	ae = 0
	if base.B2i32(aU == ae)|base.B2i32(g == ae) != 0 {
		goto t
	}
	N = B
u:
	aX = m.G1
	if aX == 0 {
		goto v
	}
	ah = N
	ai = r
w:
	aj = ah
	O = ai
x:
	a1 = m.G1
	if a1 == 0 {
		goto y
	}
	C = aj
z:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
B:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	al = O
D:
	am = C
	P = al
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
	b = am
	D = p
	Q = P
	R = z
e:
	a9 = m.G1
	if a9 == 0 {
		goto G
	}
	T = D
	d = Q
	h = R
H:
	ba = m.G1
	if ba == 0 {
		goto I
	}
	E = T
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	U = E
L:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
N:
	bl = m.G1
	if bl == 0 {
		goto O
	}
	V = U
f:
	bn = m.G1
	if bn == 0 {
		goto P
	}
	F = V
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	G = F
S:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	W = G
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
	ar = W
W:
	as = ar
X:
	bz = m.G1
	if bz == 0 {
		goto Y
	}
	H = as
Z:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 4) != 0 {
		goto aa
	}
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
	at = H
ad:
	X = at
ae:
	bF = m.G1
	if bF|b == 0 {
		o = X
		goto g
	}
	f = X
d:
	bG = m.G1
	if bG == 0 {
		goto af
	}
ag:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 5) != 0 {
		goto ah
	}
ai:
	bP = m.G1
	if bP == 0 {
		goto b
	}
	o = f
g:
	bQ = m.G1
	if bQ == 0 {
		goto aj
	}
	I = b
ak:
	bS = m.G1
	if bS == 0 {
		goto al
	}
	J = I
am:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 6) != 0 {
		goto an
	}
	Y = J
ao:
	bX = m.G1
	if bX == 0 {
		goto ap
	}
	av = Y
aq:
	aw = av
ar:
	b2 = m.G1
	if b2 == 0 {
		goto as
	}
	Z = aw
at:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 7) != 0 {
		goto au
	}
b:
	b6 = m.G1
	if b6 == 0 {
		goto av
	}
c:
	m.StepsLeft = c
	return
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	u = aC
	e = aG
	aa = aD
	ab = aE
	K = aF
	goto i
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = n
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = l
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	m.StepsLeft = c
	return
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	g = aN
	goto k
l:
	L = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if L&17408 == 0 {
		goto c
	}
	v = L
	w = base.B2i32(L&1024 == 0)
	goto m
n:
	if w != 0 {
		b = u
		D = v
		Q = w
		R = K
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	ac = base.B2i32(x&1 == 0)
	if x&1 == 0 {
		b = u
		D = v
		Q = x
		R = ac
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+32))
	y = base.B2i32(ad == 0)
	p = ad
	r = x
	z = ac
	goto o
p:
	if y != 0 {
		am = y
		P = r
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, _consts[27]))
	A = base.B2i32(aR == 0)
	goto q
r:
	if A != 0 {
		aj = A
		O = r
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, _consts[28]))
	B = aT
	goto s
t:
	m.StepsLeft = c - 1
	aV = m.T0[B].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		i = B
		j = p
		k = r
		l = z
		n = 0
		goto a
	}
	N = aV
	goto u
v:
	aY = 18705640
	af = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = af - N
	aZ = 18705676
	a0 = *(*int32)(unsafe.Add(a, _consts[30]))
	ag = a0 - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = ag
	ah = ag
	ai = af
	goto w
y:
	a2 = *(*int32)(unsafe.Add(a, _consts[31]))
	C = a2
	goto z
A:
	m.StepsLeft = c - 1
	m.T0[C].(func(*base.Module, int32))(m, p)
	a = m.M
	c = m.StepsLeft
	ak = 1
	a4 = m.G1
	if a4 == ak {
		i = C
		j = p
		k = O
		l = z
		n = ak
		goto a
	}
	goto B
C:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	al = a6
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	a8 = P & 254
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(a8)
	m.StepsLeft = c
	return
G:
	if D&16384 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if S == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(S)+16))
	T = S
	d = an
	h = base.B2i32(an == 0)
	goto H
I:
	if h != 0 {
		X = T
		goto ae
	}
	E = base.B2i32(b == 0)
	goto J
K:
	if E != 0 {
		V = E
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bc) <= uint32(d) {
		goto aw
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bd) <= uint32(d) {
		goto ax
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(bg)) {
		bh = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = bh
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		bi = *(*int32)(unsafe.Add(a, uint32(e)+32))
		f = bi
		goto d
	}
aw:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+552))
	ap = base.B2i32(ao == 0)
	if ao == 0 {
		V = ap
		goto f
	}
	U = ap
	goto L
ax:
	be = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	bf = *(*int32)(unsafe.Add(a, uint32(e)+32))
	f = bf
	goto d
M:
	m.StepsLeft = c - 1
	Fn1656(m, b, d)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		i = b
		j = U
		k = d
		l = h
		n = 2
		goto a
	}
	goto N
O:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+32))
	f = bm
	goto d
P:
	bo = *(*int32)(unsafe.Add(a, _consts[27]))
	F = base.B2i32(bo == 0)
	goto Q
R:
	if F != 0 {
		as = F
		goto X
	}
	bq = *(*int32)(unsafe.Add(a, _consts[28]))
	G = bq
	goto S
T:
	m.StepsLeft = c - 1
	bs = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		i = b
		j = G
		k = d
		l = h
		n = 3
		goto a
	}
	W = bs
	goto U
V:
	bv = 18705640
	bw = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bw - W
	bx = 18705676
	by = *(*int32)(unsafe.Add(a, _consts[30]))
	aq = by - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aq
	ar = aq
	goto W
Y:
	bA = *(*int32)(unsafe.Add(a, _consts[31]))
	H = bA
	goto Z
aa:
	m.StepsLeft = c - 1
	m.T0[H].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		i = b
		j = H
		k = d
		l = h
		n = 4
		goto a
	}
	goto ab
ac:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+32))
	at = bE
	goto ad
af:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bH) <= uint32(f) {
		goto ay
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bI) <= uint32(f) {
		goto az
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(f) < uint32(bK)) {
		bL = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = bL
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
		goto b
	}
ay:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if bM == 0 {
		o = f
		goto g
	}
	goto ag
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f
	goto b
ah:
	m.StepsLeft = c - 1
	Fn1656(m, b, f)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		i = b
		j = f
		k = d
		l = h
		n = 5
		goto a
	}
	goto ai
aj:
	if o == 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, _consts[27]))
	I = base.B2i32(bR == 0)
	goto ak
al:
	if I != 0 {
		aw = I
		goto ar
	}
	bT = *(*int32)(unsafe.Add(a, _consts[28]))
	J = bT
	goto am
an:
	m.StepsLeft = c - 1
	bV = m.T0[J].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		i = J
		j = o
		k = d
		l = h
		n = 6
		goto a
	}
	Y = bV
	goto ao
ap:
	bY = 18705640
	bZ = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bZ - Y
	b0 = 18705676
	b1 = *(*int32)(unsafe.Add(a, _consts[30]))
	au = b1 - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = au
	av = au
	goto aq
as:
	b3 = *(*int32)(unsafe.Add(a, _consts[31]))
	Z = b3
	goto at
au:
	m.StepsLeft = c - 1
	m.T0[Z].(func(*base.Module, int32))(m, o)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		i = Z
		j = o
		k = d
		l = h
		n = 7
		goto a
	}
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	goto c
}
func Fn2850(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var v, aM, aN, aO, aP, aQ, p, aR, aS, aT, aU, aV, aW, R, q, aa int32
	var ab, ac, C, aX, aY, aZ, a0, a1, a2, a3, i, a4, a5, ad, S, ae int32
	var a6, a7, e, w, b, f, a8, af, a9, ag, ba, bb, D, bc, ah, T int32
	var bd, ai, aj, ak, al, be, am, bf, E, c, bg, bh, an, bi, ao, bj int32
	var bk, bl, x, bm, bn, bo, bp, bq, U, br, ap, aq, ar, F, bs, as int32
	var bt, V, at, au, av, bu, bv, aw, G, y, bw, bx, by, H, bz, bA int32
	var ax, I, z, bB, bC, bD, J, bE, bF, ay, K, L, bG, bH, bI, A int32
	var bJ, az, aA, bK, aB, N, O, bL, bM, bN, aC, g, r, s, bO, bP int32
	var W, bQ, bR, bS, aD, X, bT, bU, bV, aE, Y, bW, j, k, l, n int32
	var bX, bY, bZ, b0, b1, b2, t, b3, b4, b5 int32
	var b6, aF, b7, h, aG, P, aH, Q, aI, B, aJ, Z, u, aK, aL, o int64
	v = 0
	aM = m.G1
	if aM == 2 {
		goto d
	}
	R = l0
	q = l1
	aa = v
	ab = v
	ac = v
	C = v
	aF = 0
e:
	aX = m.G1
	if aX == 2 {
		goto f
	}
	i = v
g:
	a4 = m.G1
	if a4 == 0 {
		goto h
	}
	e = R
	w = aa
	b = ab
	f = ac
	h = aF
i:
	a8 = m.G1
	if w != 0 {
		goto j
	}
	af = 1
k:
	if af != 0 {
		goto l
	}
	ak = w
	al = C
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	E = ak
	c = al
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	x = E
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
w:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	U = x
y:
	br = m.G1
	if br != 0 {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ap != 0 {
		goto A
	}
	aq = U
B:
	ar = aq
C:
	F = ar
D:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	at = f
F:
	au = F
	av = at
G:
	bu = m.G1
	if bu == 0 {
		goto H
	}
	G = au
	y = av
	P = h
I:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	H = G
K:
	bz = m.G1
	if bz == 0 {
		goto L
	}
	I = H
	z = y
	Q = P
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
	J = I
O:
	bE = m.G1
	if bE == 0 {
		goto P
	}
	K = J
	L = z
	B = Q
Q:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
	A = K
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
	N = A
	O = L
	Z = B
U:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(i == 6) != 0 {
		goto V
	}
	aC = N
W:
	g = aC
	r = O
	s = c
	u = Z
b:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	W = r
Y:
	bQ = m.G1
	if bQ == 0 {
		goto Z
	}
	X = W
	aL = u
aa:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 7) != 0 {
		goto ab
	}
	aE = g
ac:
	Y = aE
c:
	bW = m.G1
	if bW == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 32
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b6 = *(*int64)(unsafe.Add(a, uint32(p)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = aR
	q = aW
	aa = aS
	ab = aT
	ac = aU
	C = aV
	aF = b6
	goto e
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = n
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = l
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 32
	m.StepsLeft = d
	return 0
f:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	i = a3
	goto g
h:
	a5 = m.G0
	ad = a5 - 160
	m.G0 = ad
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(S)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	b7 = *(*int64)(unsafe.Add(a, uint32(a6)+40))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	e = ae
	w = base.B2i32(a7 == 0)
	b = ad
	f = S
	h = b7
	goto i
j:
	af = a8
	goto k
l:
	a9 = m.G1
	ag = 0
	if base.B2i32(a9 == ag)|base.B2i32(i == ag) != 0 {
		goto ae
	}
	D = w
af:
	bc = m.G1
	if bc == 0 {
		goto ag
	}
	aj = C
ah:
	ak = D
	al = aj
	goto m
ae:
	m.StepsLeft = d - 1
	ba = Fn2835(m, f)
	a = m.M
	d = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		j = w
		k = f
		l = C
		o = h
		n = 0
		goto a
	}
	D = ba
	goto af
ag:
	ah = 0
	T = base.B2i32(D == ah)
	if T != ah {
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
		aj = T
		goto ah
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(ai)+40)) = h
	g = D
	r = ai
	s = T
	u = h
	goto b
n:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(am)+52))
	E = base.B2i32(bf == 0)
	c = am
	goto o
p:
	if E != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(an)+40)) = h
	au = an
	av = f
	goto G
r:
	m.StepsLeft = d - 1
	Fn2823(m, c)
	a = m.M
	d = m.StepsLeft
	ao = 1
	bj = m.G1
	if bj == ao {
		j = E
		k = f
		l = c
		o = h
		n = ao
		goto a
	}
	goto s
t:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	x = bl
	goto u
v:
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	F = bn
	goto D
x:
	m.StepsLeft = d - 1
	bp = Fn1858(m, x)
	a = m.M
	d = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		j = x
		k = f
		l = c
		o = h
		n = 2
		goto a
	}
	U = bp
	goto y
z:
	ar = U
	goto C
A:
	aq = ap
	goto B
E:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = as
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(V)+40)) = h
	if F != 0 {
		g = F
		r = V
		s = c
		u = h
		goto b
	}
	at = V
	goto F
H:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aw = 16909259
	*(*int32)(unsafe.Add(a, uint32(b+144))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	G = b + 128
	y = bv
	P = aG
	goto I
J:
	m.StepsLeft = d - 1
	bx = Fn2793(m, y, 0, 16941502, G)
	a = m.M
	d = m.StepsLeft
	by = m.G1
	if by == 1 {
		j = G
		k = y
		l = c
		o = P
		n = 3
		goto a
	}
	H = bx
	goto K
L:
	if H != 0 {
		g = H
		r = y
		s = c
		u = P
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ax = 16782803
	*(*int32)(unsafe.Add(a, uint32(b+112))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	I = b + 96
	z = bA
	Q = aH
	goto M
N:
	m.StepsLeft = d - 1
	bC = Fn2793(m, z, 0, 16941502, I)
	a = m.M
	d = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = I
		k = z
		l = c
		o = Q
		n = 4
		goto a
	}
	J = bC
	goto O
P:
	if J != 0 {
		g = J
		r = z
		s = c
		u = Q
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ay = 16861912
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	K = b - -64
	L = bF
	B = aI
	goto Q
R:
	m.StepsLeft = d - 1
	bH = Fn2793(m, L, 0, 16941502, K)
	a = m.M
	d = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = K
		k = L
		l = c
		o = B
		n = 5
		goto a
	}
	A = bH
	goto S
T:
	az = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aA = base.B2i32(az == 0)
	if az == 0 {
		g = A
		r = aA
		s = c
		u = B
		goto b
	}
	if A != 0 {
		g = A
		r = aA
		s = c
		u = B
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aB = 16863480
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	N = b + 32
	O = bK
	Z = aJ
	goto U
V:
	m.StepsLeft = d - 1
	bM = Fn2793(m, O, 0, 16941502, N)
	a = m.M
	d = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		j = N
		k = O
		l = c
		o = Z
		n = 6
		goto a
	}
	aC = bM
	goto W
X:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	W = base.B2i32(bP == 0)
	goto Y
Z:
	if W == 0 {
		goto ai
	}
aj:
	if g != 0 {
		Y = g
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aD = 16789969
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	X = bS
	aL = aK
	goto aa
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if bR == 0 {
		Y = g
		goto c
	}
	goto aj
ab:
	m.StepsLeft = d - 1
	bU = Fn2793(m, X, 0, 16941502, b)
	a = m.M
	d = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		j = g
		k = X
		l = s
		o = aL
		n = 7
		goto a
	}
	aE = bU
	goto ac
ad:
	m.G0 = b + 160
	m.StepsLeft = d
	return Y
}
func Fn2880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bO, bP, bQ, bR, bS, g, bT, bU, bV, bW, bX, bY, bZ, b0, V int32
	var C, h, a1, a2, av, aw, a3, b1, b2, b3, b4, b5, b6, b7, l, b8 int32
	var ax, b9, a4, ca, af, ag, ah, cb, a5, a6, ay, az, a7, cc, ai, aA int32
	var a8, a9, ba, bb, bc, bd, aj, j, be, bf, cd, bg, ce, c, D, k int32
	var cf, aB, cg, W, ch, ci, bh, bi, cj, bj, ck, X, ak, cl, bk, cm int32
	var bl, cn, co, cp, cq, n, al, cr, aC, cs, ct, bm, bn, am, cu, cv int32
	var cw, bo, bp, Y, E, cx, aD, cy, aE, aF, cz, cA, cB, bq, an, br int32
	var aG, cC, cD, cE, bs, bt, F, G, H, cF, aH, bu, cG, bv, ao, aI int32
	var aJ, aK, bw, cH, I, Z, bx, J, K, cI, cJ, o, d, cK, cL, cM int32
	var by, bz, cN, cO, cP, cQ, cR, p, L, cS, bA, cT, cU, cV, cW, N int32
	var cX, cY, bB, aa, ab, cZ, aL, c0, aM, aN, c1, c2, c3, bC, ap, bD int32
	var c4, c5, bE, aO, ac, aP, aQ, aR, ad, c6, c7, bF, c8, c9, da, bG int32
	var bH, db, q, r, s, t, u, v, w, dc, dd, de, df, dg, dh, i int32
	var di, dj, dk int32
	var bI, dl, dm, dn, e, aq, aS, bJ, ar, as, at, au, bK, x, aT, bL int64
	var f, O, y, bM, P, aU, aV, Q, aW, ae, R, S, T, bN, U, aX int64
	var aY, aZ, a0, z, A int64
	B = 0
	bI = 0
	bO = m.G1
	if bO == 2 {
		goto i
	}
	V = l0
	C = l1
	h = l2
	e = l3
	a1 = B
	a2 = B
	av = B
	aw = B
	a3 = B
	aq = bI
	aS = bI
j:
	b1 = m.G1
	if b1 == 2 {
		goto k
	}
	l = B
l:
	b8 = m.G1
	if b8 == 0 {
		goto m
	}
	af = a1
	ag = a2
	ah = a3
n:
	cb = m.G1
	if cb == 0 {
		goto o
	}
	a8 = af
	a9 = ag
	ba = av
	bb = aw
	bc = ah
	bK = aq
	x = aS
p:
	bd = a8
	aj = a9
	j = ba
	be = bb
	bf = bc
	aT = bK
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = m.G1
	if cd == 0 {
		goto r
	}
	c = bd
	D = be
	k = bf
s:
	cf = m.G1
	if cf == 0 {
		goto t
	}
	aB = aj
	f = aT
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	X = aB
	ak = D
w:
	cl = m.G1
	if X != 0 {
		goto x
	}
	bk = 1
y:
	if bk != 0 {
		goto z
	}
A:
	cp = m.G1
	if cp == 0 {
		goto B
	}
	n = X
C:
	al = ak
	O = f
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
E:
	ct = m.G1
	if ct == 0 {
		goto F
	}
	bp = al
	bM = O
G:
	Y = n
	E = bp
	P = bM
b:
	cx = m.G1
	if cx == 0 {
		goto H
	}
	aE = Y
	aF = E
	aU = P
I:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 2) != 0 {
		goto J
	}
	bq = c
K:
	an = bq
	br = aE
	aG = aF
	aV = aU
L:
	cC = m.G1
	if cC == 0 {
		goto M
	}
	bt = br
N:
	F = an
	G = bt
	H = aG
	Q = aV
c:
	cF = m.G1
	if cF == 0 {
		goto O
	}
	bu = j
P:
	cG = m.G1
	if cG != 0 {
		goto Q
	}
	bv = 0
R:
	ao = bv
	aI = G
	aJ = bu
	aK = H
	aW = Q
S:
	bw = 0
	cH = m.G1
	if cH == bw {
		aO = h
		ac = ao
		aP = aJ
		aQ = aK
		aR = k
		aZ = aW
		a0 = x
		ad = base.B2i32(ao|aI != bw)
		goto f
	}
	I = ao
	Z = aI
	bx = aJ
	J = aK
	K = k
	ae = aW
	R = x
T:
	cI = m.G1
	if cI == 0 {
		goto U
	}
	o = h
	d = bx
V:
	cK = m.G1
	cL = m.G1
	if cL != 0 {
		goto W
	}
	if o != 0 {
		aM = I
		aN = Z
		aX = ae
		goto X
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+52))
	by = cM
Y:
	if by != 0 {
		goto Z
	}
	bz = 1
aa:
	if bz != 0 {
		goto ab
	}
ac:
	cQ = m.G1
	if cQ == 0 {
		goto ad
	}
	p = I
ae:
	L = Z
	S = ae
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(l == 4) != 0 {
		goto af
	}
ag:
	cU = m.G1
	if cU == 0 {
		goto ah
	}
	bB = L
	bN = S
ai:
	aa = p
	ab = bB
	U = bN
d:
	cZ = m.G1
	if cZ == 0 {
		goto aj
	}
	aM = aa
	aN = ab
	aX = U
X:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(l == 5) != 0 {
		goto ak
	}
	bC = aM
al:
	ap = bC
	bD = aN
	aY = aX
am:
	c4 = m.G1
	if c4 != 0 {
		goto an
	}
	if ap != 0 {
		aO = o
		ac = ap
		aP = d
		aQ = J
		aR = K
		aZ = aY
		a0 = R
		ad = 1
		goto f
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bE = base.B2i32(c5 != 0)
ao:
	aO = o
	ac = ap
	aP = d
	aQ = J
	aR = K
	aZ = aY
	a0 = R
	ad = bE
f:
	c6 = m.G1
	if c6 == 0 {
		goto ap
	}
aq:
	c7 = m.G1
	if ad != 0 {
		goto ar
	}
	bF = 1
as:
	if bF != 0 {
		goto at
	}
	bH = ac
au:
	db = m.G1
	if db == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 56
	bS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dl = *(*int64)(unsafe.Add(a, uint32(g)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dm = *(*int64)(unsafe.Add(a, uint32(g)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+44))
	dn = *(*int64)(unsafe.Add(a, uint32(g)+48))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = bT
	C = b0
	h = bU
	e = dl
	a1 = bV
	a2 = bW
	av = bX
	aw = bY
	a3 = bZ
	aq = dm
	aS = dn
	goto j
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = w
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = A
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 56
	m.StepsLeft = b
	return 0
k:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	l = b7
	goto l
m:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ax
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(a4)+40))
	af = a4
	ag = base.B2i32(ca == ax)
	ah = ax
	goto n
o:
	if ag != 0 {
		I = af
		Z = ag
		bx = av
		J = aw
		K = ah
		ae = aq
		R = aS
		goto T
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	a6 = af + 20
	ay = a6
	az = ah
	bJ = aq
	ar = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+16)))
	if cc != 0 {
		ai = az
		at = bJ
		au = ar
		goto h
	}
	as = *(*int64)(unsafe.Add(a, uint32(a7)))
	if az != 0 {
		goto ax
	}
ay:
	ai = 1
	at = as
	au = as
h:
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if aA != 0 {
		ay = aA
		az = ai
		bJ = at
		ar = au
		goto aw
	}
	a8 = aA
	a9 = 1
	ba = a6
	bb = a5
	bc = ai
	bK = at
	x = au
	goto p
ax:
	if a5 == base.B2i32(as < ar) {
		ai = 1
		at = as
		au = ar
		goto h
	}
	goto ay
r:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	c = bg
	D = base.B2i32(ce == 0)
	k = aj
	goto s
t:
	if D == 0 {
		F = c
		G = aj
		H = D
		Q = aT
		goto c
	}
	bL = *(*int64)(unsafe.Add(a, uint32(c)))
	aB = base.B2i32(x == bL)
	f = bL
	goto u
v:
	if aB == 0 {
		goto az
	}
	cj = base.B2i32(h == 0)
	if h == 0 {
		aE = cj
		aF = D
		aU = f
		goto I
	}
	bj = D
aA:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+52))
	X = ck
	ak = bj
	goto w
az:
	W = 0
	ch = base.B2i32(h == W)
	if h == W {
		F = c
		G = W
		H = ch
		Q = f
		goto c
	}
	ci = base.B2i32(e == f)
	if e == f {
		F = c
		G = W
		H = ci
		Q = f
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	bi = base.B2i32(bh == base.B2i32(e < f))
	if bh == base.B2i32(e < f) {
		bj = bi
		goto aA
	}
	F = c
	G = W
	H = bi
	Q = f
	goto c
x:
	bk = cl
	goto y
z:
	cm = m.G1
	bl = 0
	if base.B2i32(cm == bl)|base.B2i32(l == bl) != 0 {
		goto aB
	}
aC:
	co = m.G1
	if co == 0 {
		Y = X
		E = ak
		P = f
		goto b
	}
	goto A
aB:
	m.StepsLeft = b - 1
	Fn2886(m, c, e)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		q = h
		r = c
		s = X
		t = j
		u = ak
		v = k
		z = f
		A = x
		w = 0
		goto a
	}
	goto aC
B:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = cq
	goto C
D:
	aC = 1
	m.StepsLeft = b - 1
	Fn2887(m, n, c, aC, e)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == aC {
		q = h
		r = c
		s = n
		t = j
		u = al
		v = k
		z = O
		A = x
		w = aC
		goto a
	}
	goto E
F:
	bm = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if bm != 0 {
		Y = n
		E = bm
		P = O
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bn != 0 {
		Y = n
		E = bn
		P = O
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+4)))
	y = *(*int64)(unsafe.Add(a, uint32(cv*104+c)+168))
	if base.B2i32(am == 0)&base.B2i32(e <= y) != 0 {
		Y = n
		E = am
		P = y
		goto b
	}
	cw = base.B2i32(am == 0)
	if am == 0 {
		al = cw
		O = y
		goto e
	}
	bo = base.B2i32(e < y)
	if e < y {
		al = bo
		O = y
		goto e
	}
	bp = bo
	bM = y
	goto G
H:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(aD)+44))
	*(*int32)(unsafe.Add(a, uint32(aD)+44)) = 0
	an = cy
	br = aD
	aG = E
	aV = P
	goto L
J:
	m.StepsLeft = b - 1
	cA = Fn2888(m, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		q = h
		r = c
		s = aE
		t = j
		u = aF
		v = k
		z = aU
		A = x
		w = 2
		goto a
	}
	bq = cA
	goto K
M:
	if an != 0 {
		goto aD
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+16)))
	if cE != 0 {
		goto aE
	}
	bs = 0
aF:
	bt = bs
	goto N
aD:
	ao = an
	aI = k
	aJ = j
	aK = aG
	aW = aV
	goto S
aE:
	bs = k
	goto aF
O:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aH != 0 {
		bd = F
		aj = G
		j = aH
		be = H
		bf = k
		aT = Q
		goto q
	}
	bu = aH
	goto P
Q:
	bv = F
	goto R
U:
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+36))
	o = base.B2i32(h == 0)
	d = cJ
	goto V
W:
	by = o
	goto Y
Z:
	bz = cK
	goto aa
ab:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(l == 3) != 0 {
		goto aG
	}
aH:
	cP = m.G1
	if cP == 0 {
		aa = I
		ab = Z
		U = ae
		goto d
	}
	goto ac
aG:
	m.StepsLeft = b - 1
	Fn2886(m, d, e)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		q = o
		r = I
		s = Z
		t = d
		u = J
		v = K
		z = ae
		A = R
		w = 3
		goto a
	}
	goto aH
ad:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	p = cR
	goto ae
af:
	bA = 1
	m.StepsLeft = b - 1
	Fn2887(m, p, d, bA, e)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == bA {
		q = o
		r = p
		s = L
		t = d
		u = J
		v = K
		z = S
		A = R
		w = 4
		goto a
	}
	goto ag
ah:
	cV = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if cV != 0 {
		aa = p
		ab = L
		U = S
		goto d
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cW != 0 {
		aa = p
		ab = L
		U = S
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(cX)+4)))
	T = *(*int64)(unsafe.Add(a, uint32(d+cY*104)+168))
	if base.B2i32(N == 0)&base.B2i32(e <= T) != 0 {
		aa = p
		ab = N
		U = T
		goto d
	}
	if N == 0 {
		L = N
		S = T
		goto g
	}
	if e < T {
		L = N
		S = T
		goto g
	}
	bB = N
	bN = T
	goto ai
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c0 = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	*(*int32)(unsafe.Add(a, uint32(aL)+44)) = 0
	ap = c0
	bD = aL
	aY = U
	goto am
ak:
	m.StepsLeft = b - 1
	c2 = Fn2888(m, d)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		q = o
		r = aM
		s = aN
		t = d
		u = J
		v = K
		z = aX
		A = R
		w = 5
		goto a
	}
	bC = c2
	goto al
an:
	bE = bD
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ad
	goto aq
ar:
	bF = c7
	goto as
at:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(l == 6) != 0 {
		goto aI
	}
	bG = ac
aJ:
	bH = bG
	goto au
aI:
	m.StepsLeft = b - 1
	c9 = Fn2889(m, V, C)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		q = aO
		r = ac
		s = ad
		t = aP
		u = aQ
		v = aR
		z = aZ
		A = a0
		w = 6
		goto a
	}
	bG = c9
	goto aJ
av:
	m.StepsLeft = b
	return bH
}
func Fn2885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, bO, bP, bQ, bR, bS, i, bT, bU, bV, bW, bX, bY, bZ, b0, k int32
	var U, d, l, aP, aQ, aR, aS, b1, b2, b3, b4, b5, b6, b7, p, b8 int32
	var b9, V, ca, aT, aU, aV, aW, e, g, aw, q, cb, cc, W, n, cd int32
	var ce, cf, H, cg, aX, ch, aY, ci, cj, X, ck, cl, Y, cm, aZ, I int32
	var cn, co, a0, cp, c, cq, v, cr, cs, ct, Z, cu, aa, cv, ab, cw int32
	var ax, w, a1, a2, a3, a4, ay, a5, a6, a7, az, a8, a9, cx, J, ba int32
	var cy, bb, cz, aA, K, r, cA, cB, aB, L, s, cC, cD, N, cE, bc int32
	var cF, cG, cH, ac, cI, cJ, aC, cK, bd, aD, cL, cM, cN, f, cO, ad int32
	var aE, ae, cP, af, be, cQ, ag, cR, ah, cS, bf, ai, cT, aF, x, bg int32
	var bh, bi, bj, aG, bk, bl, bm, aH, bn, bo, cU, O, bp, bq, cV, t int32
	var P, u, aj, Q, cW, br, cX, cY, cZ, ak, c0, bs, al, c1, c2, c3 int32
	var c4, am, c5, bt, bu, aI, c6, an, bv, c7, bw, bx, by, h, bz, ao int32
	var c8, c9, da, db, ap, dc, aq, dd, bA, ar, de, aJ, y, bB, bC, bD int32
	var bE, aK, bF, bG, bH, aL, bI, bJ, df, R, bK, bL, dg, bM, o, dh int32
	var bN, di, z, A, B, C, D, E, dj, dk, dl, dm, dn, do, j, dp int32
	var dq, dr int32
	var ds, F, as, S, at, au, T, aM, aN, aO, G int64
	av = 0
	bO = m.G1
	if bO == 2 {
		goto n
	}
	k = l0
	U = l1
	d = l2
	l = l3
	aP = l4
	aQ = l5
	aR = av
	aS = av
	F = 0
o:
	b1 = m.G1
	if b1 == 2 {
		goto p
	}
	p = av
q:
	b8 = m.G1
	if b8 == 0 {
		goto r
	}
	V = aR
s:
	ca = m.G1
	if ca == 0 {
		goto t
	}
	e = aP
	g = aQ
	aw = V
	q = aS
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	W = U
	n = aw
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	H = W
y:
	cg = m.G1
	if H != 0 {
		goto z
	}
	aX = 1
A:
	if aX == 0 {
		Y = H
		goto i
	}
	ch = m.G1
	aY = 0
	if base.B2i32(ch == aY)|base.B2i32(p == aY) != 0 {
		goto B
	}
	X = H
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	Y = X
i:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	I = l
	as = F
F:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 1) != 0 {
		goto G
	}
	c = n
H:
	cq = m.G1
	if cq == 0 {
		goto I
	}
	aA = Y
	K = I
	r = c
	S = as
j:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	aB = aA
	L = K
	s = r
	at = S
k:
	cC = m.G1
	if cC == 0 {
		goto K
	}
	N = aB
L:
	cE = m.G1
	if N != 0 {
		goto M
	}
	bc = 1
N:
	if bc == 0 {
		aC = N
		goto l
	}
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(p == 2) != 0 {
		goto O
	}
	ac = N
P:
	cI = m.G1
	if cI == 0 {
		goto Q
	}
	aC = ac
l:
	cK = m.G1
	if cK == 0 {
		goto R
	}
	aD = aC
	au = at
S:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
	f = aD
U:
	cO = m.G1
	if cO == 0 {
		goto V
	}
W:
	ad = f
	aE = L
	ae = s
	aM = au
X:
	cP = m.G1
	if cP == 0 {
		goto Y
	}
	t = ad
	P = aE
	u = e
	aj = ae
	Q = q
Z:
	cW = m.G1
	if P != 0 {
		goto aa
	}
	br = 1
ab:
	if br == 0 {
		al = P
		goto m
	}
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(p == 4) != 0 {
		goto ac
	}
	ak = P
ad:
	c0 = m.G1
	if c0 == 0 {
		goto ae
	}
	al = ak
m:
	c1 = m.G1
	if c1 != 0 {
		goto af
	}
	aO = base.I64_extend_i32_s(u) + 1
ag:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(p == 5) != 0 {
		goto ah
	}
	am = al
ai:
	c5 = m.G1
	if am != 0 {
		goto aj
	}
	bt = 1
ak:
	if bt == 0 {
		an = am
		bv = Q
		goto al
	}
	bu = am
	aI = Q
am:
	c6 = m.G1
	if c6 == 0 {
		goto an
	}
	an = bu
	bv = aI
al:
	c7 = m.G1
	if c7 != 0 {
		goto ao
	}
	if u != 0 {
		goto ap
	}
aq:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(an+u))) = uint8(bw)
	bx = 1
	by = bw
ar:
	h = an
	bz = bx
	ao = by
as:
	c8 = m.G1
	if c8 == 0 {
		goto at
	}
au:
	bL = ao
av:
	dg = m.G1
	if dg != 0 {
		goto aw
	}
	bM = 0
ax:
	o = bM
a:
	dh = m.G1
	if dh == 0 {
		goto ay
	}
az:
	bN = o
aA:
	di = m.G1
	if di == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 40
	bS = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ds = *(*int64)(unsafe.Add(a, uint32(i)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = bT
	U = b0
	d = bU
	l = bV
	aP = bW
	aQ = bX
	aR = bY
	aS = bZ
	F = ds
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
	j = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = D
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 40
	m.StepsLeft = b
	return 0
p:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	p = b7
	goto q
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	V = b9
	goto s
t:
	if V != 0 {
		bN = V
		goto aA
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = 32768
	if aV <= l {
		goto aC
	}
	aW = l
aD:
	e = aU
	g = aW
	aw = aT
	q = base.B2i32(aU == aT)
	goto u
aC:
	aW = aV
	goto aD
v:
	if q != 0 {
		aB = U
		L = l
		s = aw
		at = F
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	W = base.B2i32(U&1 == 0)
	n = cc
	goto w
x:
	if W != 0 {
		aA = W
		K = l
		r = n
		S = F
		goto j
	}
	ce = base.B2i32(n <= 0)
	if n <= 0 {
		aA = ce
		K = l
		r = n
		S = F
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, _consts[41]))
	H = cf
	goto y
z:
	aX = cg
	goto A
B:
	m.StepsLeft = b - 1
	ci = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		z = H
		A = l
		B = e
		C = n
		D = q
		G = F
		E = 0
		goto b
	}
	X = ci
	goto C
D:
	cl = base.B2i32(X == 0)
	if X == 0 {
		Y = cl
		goto i
	}
	o = 7
	goto a
E:
	aZ = g + 37
	I = aZ
	as = base.I64_extend_i32_u(aZ)
	goto F
G:
	m.StepsLeft = b - 1
	co = Fn1662(m, as)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cp = m.G1
	if cp == a0 {
		z = Y
		A = I
		B = e
		C = n
		D = q
		G = as
		E = a0
		goto b
	}
	c = co
	goto H
I:
	if c == 0 {
		goto aE
	}
	if I != 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	v = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	if g != 0 {
		goto aH
	}
aI:
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+60))
	if cs != 0 {
		goto aJ
	}
aK:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = e + cy*24 + 16
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cz
	*(*int32)(unsafe.Add(a, uint32(bb))) = c
	bL = c
	goto av
aE:
	o = 7
	goto a
aF:
	base.MemoryFill(m, c, int32(0), I)
	goto aG
aH:
	base.MemoryCopy(m, v, d, g)
	goto aI
aJ:
	if v&3 == 0 {
		w = v
		goto c
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ct == 0 {
		goto aL
	}
	Z = c + 37
	if Z&3 == 0 {
		w = Z
		goto c
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cu == 0 {
		J = Z
		goto d
	}
	aa = c + 38
	if aa&3 == 0 {
		w = aa
		goto c
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cv == 0 {
		J = aa
		goto d
	}
	ab = c + 39
	if ab&3 == 0 {
		w = ab
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cw == 0 {
		J = ab
		goto d
	}
	ax = c + 40
	if ax&3 != 0 {
		J = ax
		goto d
	}
	w = ax
c:
	a1 = w - 5
	a2 = w - 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 4
	a4 = a1 + a3
	ay = a2 + a3
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	a6 = -2139062144
	if (16843008-a5|a5)&a6 == a6 {
		a1 = a4
		a2 = ay
		goto aM
	}
	a7 = a4
	az = ay
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 1
	a9 = a7 + a8
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cx != 0 {
		a7 = a9
		az = az + a8
		goto aN
	}
	J = a9
d:
	ba = J - v
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ba
	goto aK
aL:
	ba = 0
	goto aO
J:
	cB = base.B2i32(r&7 == 0)
	if r&7 == 0 {
		aB = cB
		L = K
		s = r
		at = S
		goto k
	}
	ad = e
	aE = K
	ae = r
	aM = S
	goto X
K:
	cD = *(*int32)(unsafe.Add(a, _consts[41]))
	N = cD
	goto L
M:
	bc = cE
	goto N
O:
	m.StepsLeft = b - 1
	cG = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		z = N
		A = L
		B = e
		C = s
		D = q
		G = at
		E = 2
		goto b
	}
	ac = cG
	goto P
Q:
	cJ = base.B2i32(ac == 0)
	if ac == 0 {
		aC = cJ
		goto l
	}
	o = 7
	goto a
R:
	bd = s*24 + 236
	aD = bd
	au = base.I64_extend_i32_u(bd)
	goto S
T:
	m.StepsLeft = b - 1
	cM = Fn1665(m, e, au)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		z = aD
		A = L
		B = e
		C = s
		D = q
		G = au
		E = 3
		goto b
	}
	f = cM
	goto U
V:
	if f == 0 {
		goto aP
	}
	if e == 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	goto W
aP:
	o = 7
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	T = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(f))) = T
	goto aR
Y:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ae + 1
	af = ae*24 + ad
	be = af + 20
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(be))) = aN
	*(*int64)(unsafe.Add(a, uint32(af+28))) = aN
	*(*int64)(unsafe.Add(a, uint32(af+36))) = aN
	if aE < 0 {
		goto aS
	}
	bq = g
aT:
	cV = *(*int32)(unsafe.Add(a, _consts[41]))
	t = be
	P = cV
	u = bq
	aj = af
	Q = 0
	goto Z
aS:
	if d&3 == 0 {
		x = d
		goto e
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cQ == 0 {
		goto aU
	}
	ag = d + 1
	if ag&3 == 0 {
		x = ag
		goto e
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cR == 0 {
		O = ag
		goto f
	}
	ah = d + 2
	if ah&3 == 0 {
		x = ah
		goto e
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cS == 0 {
		O = ah
		goto f
	}
	bf = 3
	ai = d + bf
	if ai&bf == 0 {
		x = ai
		goto e
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cT == 0 {
		O = ai
		goto f
	}
	aF = d + 4
	if aF&3 != 0 {
		O = aF
		goto f
	}
	x = aF
e:
	bg = x - 5
	bh = x - 4
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 4
	bj = bg + bi
	aG = bh + bi
	bk = *(*int32)(unsafe.Add(a, uint32(aG)))
	bl = -2139062144
	if (16843008-bk|bk)&bl == bl {
		bg = bj
		bh = aG
		goto aV
	}
	bm = bj
	aH = aG
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = 1
	bo = bm + bn
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cU != 0 {
		bm = bo
		aH = aH + bn
		goto aW
	}
	O = bo
f:
	bp = O - d
aX:
	bq = bp
	goto aT
aU:
	bp = 0
	goto aX
aa:
	br = cW
	goto ab
ac:
	m.StepsLeft = b - 1
	cY = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		z = t
		A = P
		B = u
		C = aj
		D = Q
		G = aM
		E = 4
		goto b
	}
	ak = cY
	goto ad
ae:
	bs = base.B2i32(ak == 0)
	if ak == 0 {
		al = bs
		goto m
	}
	bu = bs
	aI = 0
	goto am
af:
	aO = aM
	goto ag
ah:
	m.StepsLeft = b - 1
	c3 = Fn1662(m, aO)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		z = t
		A = al
		B = u
		C = aj
		D = Q
		G = aO
		E = 5
		goto b
	}
	am = c3
	goto ai
aj:
	bt = c5
	goto ak
an:
	h = 0
	bz = aI
	ao = 7
	goto as
ao:
	bx = bv
	by = aj
	goto ar
ap:
	base.MemoryCopy(m, an, d, u)
	goto aq
at:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	if bz == 0 {
		o = ao
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+60))
	if da == 0 {
		o = ao
		goto a
	}
	if h&3 == 0 {
		y = h
		goto g
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if db == 0 {
		goto aY
	}
	ap = h + 1
	if ap&3 == 0 {
		y = ap
		goto g
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if dc == 0 {
		R = ap
		goto h
	}
	aq = h + 2
	if aq&3 == 0 {
		y = aq
		goto g
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if dd == 0 {
		R = aq
		goto h
	}
	bA = 3
	ar = h + bA
	if ar&bA == 0 {
		y = ar
		goto g
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if de == 0 {
		R = ar
		goto h
	}
	aJ = h + 4
	if aJ&3 != 0 {
		R = aJ
		goto h
	}
	y = aJ
g:
	bB = y - 5
	bC = y - 4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 4
	bE = bB + bD
	aK = bC + bD
	bF = *(*int32)(unsafe.Add(a, uint32(aK)))
	bG = -2139062144
	if (16843008-bF|bF)&bG == bG {
		bB = bE
		bC = aK
		goto aZ
	}
	bH = bE
	aL = aK
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 1
	bJ = bH + bI
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if df != 0 {
		bH = bJ
		aL = aL + bI
		goto a0
	}
	R = bJ
h:
	bK = R - h
a1:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bK
	goto au
aY:
	bK = 0
	goto a1
aw:
	bM = bL
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	goto az
aB:
	m.StepsLeft = b
	return bN
}
func Fn2894(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, a9, ba, bb, bc, bd, f, be, bf, bg, bh, bi, bj, bk, bl, j int32
	var b, al, am, an, C, ao, H, bm, bn, bo, bp, bq, br, bs, n, bt int32
	var bu, ap, bv, aq, q, I, o, k, bw, bx, J, by, bz, K, bA, ar int32
	var bB, bC, W, bD, bE, as, bF, bG, at, au, av, aw, X, bH, bI, L int32
	var bJ, ax, bK, ay, az, bL, aA, aB, aC, D, r, E, s, bM, bN, aD int32
	var bO, Y, bP, bQ, bR, d, bS, Z, bT, N, bU, aE, bV, aF, bW, aG int32
	var aa, aH, aI, aJ, ab, F, t, O, bX, bY, bZ, b0, P, b1, b2, Q int32
	var b3, b4, b5, ac, b6, b7, b8, b9, ca, aK, aL, aM, aN, cb, cc, ad int32
	var cd, ce, aO, cf, aP, cg, ae, af, ch, R, ci, e, aQ, ag, aR, aS int32
	var aT, g, ah, aU, aV, aW, ai, aX, G, aY, S, aZ, aj, a0, a1, ak int32
	var T, a2, a3, a4, a5, a6, a7, cj, a8, h, ck, U, cl, cm, u, v int32
	var w, x, y, z, A, cn, co, cp, cq, cr, cs, i, ct, cu, cv int32
	var cw, V, cx, p, B int64
	_, _, _, _ = bE, bF, b7, b9
	l = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	j = l0
	b = l1
	al = l
	am = l
	an = l
	C = l
	ao = l
	H = l
	V = 0
f:
	bm = m.G1
	if bm == 2 {
		goto g
	}
	n = l
h:
	bt = m.G1
	if bt == 0 {
		goto i
	}
	q = al
	I = am
	o = an
	k = ao
j:
	bw = m.G1
	if bw == 0 {
		goto k
	}
	J = I
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	K = J
n:
	bA = m.G1
	ar = 0
	if base.B2i32(bA == ar)|base.B2i32(n == ar) != 0 {
		goto o
	}
	W = K
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	au = W
	av = C
r:
	aw = au
	X = av
s:
	bH = m.G1
	if bH == 0 {
		goto t
	}
	L = aw
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
w:
	ay = L
	az = X
x:
	bL = m.G1
	if bL == 0 {
		goto y
	}
	D = q
	r = ay
	E = az
	s = H
z:
	bM = m.G1
	if bM == 0 {
		goto A
	}
	Y = D
	p = V
B:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
	d = Y
D:
	bS = m.G1
	if bS != 0 {
		goto E
	}
	Z = base.B2i32(d == 0)
F:
	bT = m.G1
	if bT == 0 {
		goto G
	}
	ab = j
	F = r
	t = Z
	O = E
H:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(n == 3) != 0 {
		goto I
	}
J:
	bZ = m.G1
	if bZ == 0 {
		goto K
	}
	P = ab
L:
	b1 = m.G1
	if b1 == 0 {
		goto M
	}
	Q = P
N:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(n == 4) != 0 {
		goto O
	}
	ac = t
P:
	b6 = m.G1
	if b6 == 0 {
		goto Q
	}
	aL = Q
R:
	aM = aL
	aN = ac
S:
	cb = m.G1
	if cb == 0 {
		goto T
	}
	ad = aM
U:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(n == 5) != 0 {
		goto V
	}
W:
	aO = F
X:
	cf = m.G1
	if cf == 0 {
		goto Y
	}
	aP = aO
Z:
	cg = m.G1
	if cg == 0 {
		goto aa
	}
ab:
	ae = d
	af = aP
ac:
	ch = m.G1
	if ch == 0 {
		goto ad
	}
ae:
	cl = m.G1
	if cl == 0 {
		goto af
	}
c:
	cm = m.G1
	if cm == 0 {
		goto ag
	}
ah:
	m.StepsLeft = c
	return
e:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 40
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cw = *(*int64)(unsafe.Add(a, uint32(f)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = be
	b = bl
	al = bf
	am = bg
	an = bh
	C = bi
	ao = bj
	H = bk
	V = cw
	goto f
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = A
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = z
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 40
	m.StepsLeft = c
	return
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	n = bs
	goto h
i:
	bu = m.G0
	ap = bu - 32
	m.G0 = ap
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = aq
	I = base.B2i32(aq == 0)
	o = bv
	k = ap
	goto j
k:
	if I != 0 {
		ay = I
		az = C
		goto x
	}
	bx = *(*int32)(unsafe.Add(a, _consts[27]))
	J = base.B2i32(bx == 0)
	goto l
m:
	if J != 0 {
		aw = J
		X = C
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, _consts[28]))
	K = bz
	goto n
o:
	m.StepsLeft = c - 1
	bB = m.T0[K].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		u = j
		v = q
		w = K
		x = o
		y = C
		z = H
		B = V
		A = 0
		goto b
	}
	W = bB
	goto p
q:
	bE = 18705640
	as = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = as - W
	bF = 18705676
	bG = *(*int32)(unsafe.Add(a, _consts[30]))
	at = bG - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = at
	au = at
	av = as
	goto r
t:
	bI = *(*int32)(unsafe.Add(a, _consts[31]))
	L = bI
	goto u
v:
	m.StepsLeft = c - 1
	m.T0[L].(func(*base.Module, int32))(m, q)
	a = m.M
	c = m.StepsLeft
	ax = 1
	bK = m.G1
	if bK == ax {
		u = j
		v = q
		w = L
		x = o
		y = X
		z = H
		B = V
		A = ax
		goto b
	}
	goto w
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = aC
	r = aA
	E = aB
	s = base.B2i32(aC == 0)
	goto z
A:
	if s == 0 {
		goto ai
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bO = base.B2i32(aD <= r)
	if aD <= r {
		goto ae
	}
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	Y = bO
	p = base.I64_extend_i32_s(E) + cx<<37
	goto B
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	bN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ae = D
	af = bN
	goto ac
C:
	m.StepsLeft = c - 1
	bQ = Fn2903(m, j, p)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		u = j
		v = Y
		w = r
		x = o
		y = E
		z = s
		B = p
		A = 2
		goto b
	}
	d = bQ
	goto D
E:
	Z = o
	goto F
G:
	if Z != 0 {
		aO = r
		goto X
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N <= 3 {
		goto aj
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	aF = bV << 8
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+3)))
	aG = aF | bW
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG
	aa = aG
	aH = aF
ak:
	if base.B2i32(4 <= aa)&base.B2i32(aa <= N) != 0 {
		aP = N
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 267
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(k))) = p
	ab = aJ
	F = N
	t = aI
	O = aH
	goto H
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = bU
	aH = E
	goto ak
I:
	m.StepsLeft = c - 1
	Fn2841(m, t, 16980209, k)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		u = ab
		v = d
		w = F
		x = t
		y = O
		z = s
		B = p
		A = 3
		goto b
	}
	goto J
K:
	b0 = *(*int32)(unsafe.Add(a, _consts[27]))
	P = base.B2i32(b0 == 0)
	goto L
M:
	if P != 0 {
		aM = P
		aN = t
		goto S
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[28]))
	Q = b2
	goto N
O:
	m.StepsLeft = c - 1
	b4 = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		u = Q
		v = d
		w = F
		x = t
		y = O
		z = s
		B = p
		A = 4
		goto b
	}
	ac = b4
	goto P
Q:
	b7 = 18705640
	b8 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = b8 - ac
	b9 = 18705676
	ca = *(*int32)(unsafe.Add(a, _consts[30]))
	aK = ca - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aK
	aL = aK
	goto R
T:
	cc = *(*int32)(unsafe.Add(a, _consts[31]))
	ad = cc
	goto U
V:
	m.StepsLeft = c - 1
	m.T0[ad].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		u = ad
		v = d
		w = F
		x = aN
		y = O
		z = s
		B = p
		A = 5
		goto b
	}
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto c
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	goto ab
ad:
	R = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	if af <= R {
		goto al
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	e = R + ci
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ag = aQ & 255
	if 0 <= aQ {
		goto am
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aS = aR & 255
	if 0 <= aR {
		goto an
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= aT {
		goto ao
	}
	g = k + 24
	ah = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= ah {
		goto ap
	}
	aU = 255
	aV = ah & aU
	aW = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	ai = aW & aU
	if 0 <= aW {
		goto aq
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	G = (aX&127 | aV<<14) & 2080895
	if 0 <= aX {
		goto ar
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	S = (ai<<14 | aY&127) & 2080895
	if 0 <= aY {
		goto as
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aj = aZ | G<<14
	a0 = base.I32_extend8_s(aZ)
	if 0 <= a0 {
		goto at
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	ak = a1&255 | S<<14
	T = S | G<<7
	if 0 <= a1 {
		goto au
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	a3 = a2&255 | aj<<14
	if 0 <= a2 {
		goto av
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	a6 = a5&255 | ak<<14
	a7 = a3 & 2080895
	if 0 <= a5 {
		goto aw
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	a8 = 15
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(a6<<8&532709120|(cj|a7<<(uint(a8)%32))) | base.I64_extend_i32_u(int32(uint32(a0)>>3)&a8|T<<4)<<32
	h = 9
a:
	ck = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck & 2147483647
	U = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + R
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 1
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	U = 1
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS | ag<<7&16256
	U = 2
	goto d
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT | (aS<<7&16256 | ag<<14&2080768)
	U = 3
	goto d
ap:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ah) & 255
	h = 1
	goto a
aq:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aV<<7&16256 | ai)
	h = 2
	goto a
ar:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(G | ai<<7&16256)
	h = 3
	goto a
as:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(S | G<<7)
	h = 4
	goto a
at:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aj|S<<7) | base.I64_extend_i32_u(int32(uint32(G)>>18))<<32
	h = 5
	goto a
au:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ak|aj<<7&266354560) | base.I64_extend_i32_u(int32(uint32(T)>>18))<<32
	h = 6
	goto a
av:
	a4 = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(a3&-266354561|ak<<(uint(a4)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(T)>>11))<<32
	h = a4
	goto a
aw:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(a6&-266354561|a7<<7) | base.I64_extend_i32_u(int32(uint32(T)>>4))<<32
	h = 8
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto c
ag:
	m.G0 = k + 32
	goto ah
}
func Fn3018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, cV, cW, cX, cY, cZ, h, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c, v, bA, aM, w, bB, aN, bC, bD, c9, da, db, dc, dd, de, df int32
	var i, dg, dh, aO, bE, di, bF, aP, ap, C, aQ, dj, bG, dk, dl, bH int32
	var bI, bJ, aq, aR, bK, bL, aS, bM, aT, dm, bN, bO, bP, bQ, ar, aU int32
	var D, E, k, d, dn, as, at, do, ae, dp, dq, dr, ds, dt, F, du int32
	var dv, dw, dx, dy, dz, e, G, bR, bS, bT, aV, dA, dB, dC, dD, dE int32
	var dF, dG, aW, dH, aX, bU, bV, H, aY, au, dI, dJ, dK, bW, aZ, a0 int32
	var a1, dL, bX, bY, dM, dN, bZ, dO, dP, b0, I, J, a2, dQ, dR, dS int32
	var a3, av, dT, b1, dU, dV, a4, dW, dX, b2, a5, dY, b3, b4, b5, b6 int32
	var dZ, d0, d1, d2, d3, d4, K, d5, d6, d7, af, b7, d8, a6, d9, a7 int32
	var a8, ea, b8, aw, eb, ag, ec, ed, ee, ef, eg, L, eh, ei, ej, ek int32
	var el, em, f, N, b9, ca, cb, a9, en, eo, ep, eq, er, es, et, ba int32
	var eu, bb, cc, cd, O, bc, ax, ev, ew, ex, ce, bd, be, bf, ey, cf int32
	var cg, ez, eA, ch, eB, eC, ci, P, Q, bg, eD, eE, eF, bh, ay, eG int32
	var cj, eH, eI, bi, eJ, eK, ck, bj, eL, cl, cm, cn, co, eM, eN, eO int32
	var eP, eQ, eR, R, eS, eT, eU, ah, eV, cp, cq, x, eW, cr, cs, S int32
	var bk, y, eX, ai, eY, eZ, e0, e1, e2, T, e3, e4, e5, e6, e7, e8 int32
	var g, U, ct, cu, cv, bl, e9, fa, fb, fc, fd, fe, ff, bm, fg, bn int32
	var cw, cx, V, bo, az, fh, fi, fj, cy, bp, bq, br, fk, cz, cA, fl int32
	var fm, cB, fn, fo, cC, W, X, bs, fp, fq, fr, bt, aA, fs, cD, ft int32
	var fu, bu, fv, fw, cE, bv, fx, cF, cG, cH, cI, fy, fz, fA, fB, fC int32
	var fD, Y, fE, fF, fG, aj, fH, z, fI, fJ, ak, fK, cJ, fL, fM, fN int32
	var aB, fO, fP, aC, fQ, fR, fS, fT, Z, fU, fV, aD, bw, cK, cL, aa int32
	var A, aE, aF, aG, fW, fX, fY, fZ, ab, al, am, f0, f1, f2, aH, f3 int32
	var bx, f4, an, f5, cM, f6, f7, f8, aI, f9, by, ga, gb, gc, gd, cN int32
	var ge, cO, gf, aJ, gg, gh, gi, cP, u, gj, l, n, o, p, q, r int32
	var s, gk, gl, gm, gn, gp, gq, j, gr, gs, gt int32
	var gu, aK, gv, cQ, cR, gw, cS, cT, gx, bz, cU, B, gy, aL, ao, ac int64
	var t int64
	ad = 0
	cV = m.G1
	if cV == 2 {
		goto r
	}
	c = l0
	v = l1
	bA = l2
	aM = l3
	w = l4
	bB = ad
	aN = ad
	bC = ad
	bD = ad
	aK = 0
s:
	c9 = m.G1
	if c9 == 2 {
		goto t
	}
	i = ad
u:
	dg = m.G1
	if dg == 0 {
		goto v
	}
	aP = bA
	ap = bB
	C = bC
	aQ = bD
w:
	dj = m.G1
	bG = 0
	if base.B2i32(dj == bG)|base.B2i32(i == bG) != 0 {
		goto x
	}
y:
	dl = m.G1
	if dl == 0 {
		goto z
	}
	ar = v
	aU = aP
	D = aM
	E = w
	k = ap
	d = aN
	B = aK
A:
	dn = m.G1
	if dn == 0 {
		goto B
	}
	as = ar
	at = aU
C:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	a6 = at
E:
	d9 = m.G1
	if d9 == 0 {
		aa = as
		A = a6
		aE = D
		aF = E
		aG = k
		ac = B
		goto f
	}
	a7 = as
	a8 = a6
F:
	ea = m.G1
	if ea == 0 {
		goto G
	}
	aw = a7
H:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	cp = a8
J:
	cq = aw
	x = cp
K:
	eW = m.G1
	if eW == 0 {
		goto L
	}
	S = cq
	bk = D
	y = E
M:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	z = k
O:
	fI = m.G1
	if fI == 0 {
		goto P
	}
	ak = bk
	aL = B
Q:
	fK = m.G1
	if ak != 0 {
		goto R
	}
	cJ = 1
S:
	if cJ == 0 {
		aC = ak
		goto g
	}
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	aB = ak
U:
	fO = m.G1
	if fO == 0 {
		goto V
	}
	aC = aB
g:
	fQ = m.G1
	if fQ != 0 {
		goto W
	}
	ao = aL + 1
X:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(i == 5) != 0 {
		goto Y
	}
	Z = aC
Z:
	fU = m.G1
	if fU == 0 {
		goto aa
	}
	cK = y
	cL = z
ab:
	aa = S
	A = x
	aE = Z
	aF = cK
	aG = cL
	ac = ao
f:
	fW = m.G1
	if fW == 0 {
		goto ac
	}
	ab = aE
	al = aF
	am = aG
ad:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(i == 6) != 0 {
		goto ae
	}
	aH = aa
af:
	f3 = m.G1
	if f3 == 0 {
		goto ag
	}
	an = aH
ah:
	f5 = m.G1
	if an != 0 {
		goto ai
	}
	cM = 1
aj:
	if cM != 0 {
		goto ak
	}
	cN = an
al:
	ge = m.G1
	if ge == 0 {
		goto am
	}
	aJ = cN
h:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(i == 8) != 0 {
		goto an
	}
	cP = aJ
ao:
	u = cP
b:
	gj = m.G1
	if gj == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 44
	cZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gu = *(*int64)(unsafe.Add(a, uint32(h)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = c0
	v = c8
	bA = c1
	aM = c2
	w = c3
	bB = c4
	aN = c5
	bC = c6
	bD = c7
	aK = gu
	goto s
a:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = s
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aQ
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 44
	m.StepsLeft = b
	return 0
t:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	i = df
	goto u
v:
	dh = m.G0
	aO = dh - 16
	m.G0 = aO
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	di = *(*int32)(unsafe.Add(a, uint32(bE)+28))
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bF
	aP = bE
	ap = bF
	C = aO
	aQ = di
	goto w
x:
	m.StepsLeft = b - 1
	Fn3017(m, c)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		l = v
		n = aP
		o = aM
		p = w
		q = ap
		r = aN
		t = aK
		s = 0
		goto a
	}
	goto y
z:
	bH = 0
	if v&256 != 0 {
		goto aq
	}
	aq = bH
	aR = bH
	cR = aK
ar:
	if v&512 != 0 {
		goto as
	}
	aS = aq
	bM = ap
	cT = cR
at:
	if v&1024 != 0 {
		goto au
	}
	bO = aS
	bP = w
	bQ = 0
	cU = cT
av:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v & 255
	ar = base.B2i32(aR == 0)
	aU = bO
	D = aR
	E = bP
	k = bM
	d = bQ
	B = cU
	goto A
aq:
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	gv = int64(*(*uint16)(unsafe.Add(a, uint32(bI)+16)))
	cQ = int64(1) << (uint(gv) % 64) & 1125899907104772
	if cQ == 0 {
		goto aw
	}
	bJ = bI
ax:
	aq = 1
	aR = bJ
	cR = cQ
	goto ar
aw:
	bJ = 0
	goto ax
as:
	bK = *(*int32)(unsafe.Add(a, uint32(aq<<2+w)))
	gw = int64(*(*uint16)(unsafe.Add(a, uint32(bK)+16)))
	cS = int64(1) << (uint(gw) % 64) & 1125899907104772
	if cS == 0 {
		goto ay
	}
	bL = bK
az:
	aS = aq + 1
	bM = bL
	cT = cS
	goto at
ay:
	bL = 0
	goto az
au:
	aT = *(*int32)(unsafe.Add(a, uint32(w+aS<<2)))
	gx = int64(*(*uint16)(unsafe.Add(a, uint32(aT)+16)))
	bz = int64(1) << (uint(gx) % 64) & 1125899907104772
	dm = base.B2i32(bz == 0)
	if bz == 0 {
		goto aA
	}
	bN = aT
aB:
	bO = aT
	bP = dm
	bQ = bN
	cU = bz
	goto av
aA:
	bN = 0
	goto aB
B:
	if ar != 0 {
		a7 = ar
		a8 = aU
		goto F
	}
	as = 128
	at = C + 12
	goto C
D:
	ae = 0
	dp = m.G1
	if dp == 2 {
		goto aC
	}
	e = D
	G = at
	bR = ae
	bS = ae
	bT = ae
	aV = ae
aD:
	dA = m.G1
	if dA == 2 {
		goto aE
	}
	aW = ae
aF:
	dH = m.G1
	if dH == 0 {
		goto aG
	}
	H = bR
	aY = bS
	au = bT
aH:
	dI = m.G1
	if dI == 0 {
		goto aI
	}
	a0 = aY
	a1 = aV
aJ:
	dL = m.G1
	bX = 0
	if base.B2i32(dL == bX)|base.B2i32(aW == bX) != 0 {
		goto aK
	}
	bZ = a0
aL:
	dO = m.G1
	if dO == 0 {
		goto aM
	}
	b0 = H
aN:
	I = b0
	J = bZ
	a2 = a1
i:
	dQ = m.G1
	if dQ == 0 {
		goto aO
	}
	a3 = I
	av = a2
aP:
	dT = m.G1
	if dT == 0 {
		goto aQ
	}
aR:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aW == 1) != 0 {
		goto aS
	}
	b2 = au
aT:
	a5 = b2
j:
	dY = m.G1
	if dY == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b7 = 1
	d8 = m.G1
	if d8 == b7 {
		l = as
		n = at
		o = D
		p = E
		q = k
		r = d
		t = B
		s = b7
		goto a
	}
	a6 = af
	goto E
aC:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 24
	dt = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(F)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e = du
	G = dz
	bR = dv
	bS = dw
	bT = dx
	aV = dy
	goto aD
k:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = b6
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = b5
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 24
	af = 0
	goto c
aE:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aW = dG
	goto aF
aG:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(aX))%64)&1125899907104772 != 0 {
		bV = 514
		H = aX
		aY = base.B2i32(aX&bV != bV)
		au = 0
		goto aH
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	af = bU
	goto c
aI:
	if aY != 0 {
		goto aV
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if dJ == 1 {
		dK = *(*int32)(unsafe.Add(a, uint32(e)+8))
		I = H
		J = dK
		a2 = aV
		goto i
	}
aV:
	bW = 0
	aZ = H & 1
	if aZ != 0 {
		I = H
		J = bW
		a2 = aZ
		goto i
	}
	a0 = bW
	a1 = aZ
	goto aJ
aK:
	bY = 1
	m.StepsLeft = b - 1
	dM = Fn1670(m, e, bY)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bY {
		b3 = H
		b4 = a0
		b5 = a1
		b6 = 0
		goto k
	}
	bZ = dM
	goto aL
aM:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	b0 = dP
	goto aN
aO:
	if I&2 == 0 {
		goto aW
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if dR == 1 {
		dS = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(G))) = dS
		af = J
		goto c
	}
aW:
	a3 = base.B2i32(I&16 == 0)
	av = I
	goto aP
aQ:
	if a3 == 0 {
		goto aX
	}
	if av&1 != 0 {
		a5 = au
		goto j
	}
	goto aR
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if av&1024 == 0 {
		a5 = b1
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b1 + dU
	af = J
	goto c
aS:
	a4 = 1
	m.StepsLeft = b - 1
	dW = Fn1787(m, e, a4)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == a4 {
		b3 = a3
		b4 = J
		b5 = av
		b6 = a4
		goto k
	}
	b2 = dW
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	af = J
	goto c
G:
	b8 = 0
	if k == b8 {
		cq = a7
		x = b8
		goto K
	}
	aw = C + 12
	goto H
I:
	ag = 0
	ec = m.G1
	if ec == 2 {
		goto aY
	}
	f = k
	N = aw
	b9 = ag
	ca = ag
	cb = ag
	a9 = ag
aZ:
	en = m.G1
	if en == 2 {
		goto a0
	}
	ba = ag
a1:
	eu = m.G1
	if eu == 0 {
		goto a2
	}
	O = b9
	bc = ca
	ax = cb
a3:
	ev = m.G1
	if ev == 0 {
		goto a4
	}
	be = bc
	bf = a9
a5:
	ey = m.G1
	cf = 0
	if base.B2i32(ey == cf)|base.B2i32(ba == cf) != 0 {
		goto a6
	}
	ch = be
a7:
	eB = m.G1
	if eB == 0 {
		goto a8
	}
	ci = O
a9:
	P = ci
	Q = ch
	bg = bf
l:
	eD = m.G1
	if eD == 0 {
		goto ba
	}
	bh = P
	ay = bg
bb:
	eG = m.G1
	if eG == 0 {
		goto bc
	}
bd:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(ba == 1) != 0 {
		goto be
	}
	ck = ax
bf:
	bj = ck
m:
	eL = m.G1
	if eL == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eV = m.G1
	if eV == 1 {
		l = aw
		n = a8
		o = D
		p = E
		q = k
		r = d
		t = B
		s = 2
		goto a
	}
	cp = ah
	goto J
aY:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 24
	eg = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(L)))
	ei = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(L)+16))
	el = *(*int32)(unsafe.Add(a, uint32(L)+20))
	em = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f = eh
	N = em
	b9 = ei
	ca = ej
	cb = ek
	a9 = el
	goto aZ
n:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = co
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(R))) = f
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cn
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 24
	ah = 0
	goto d
a0:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	ba = et
	goto a1
a2:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(bb))%64)&1125899907104772 != 0 {
		cd = 514
		O = bb
		bc = base.B2i32(bb&cd != cd)
		ax = 0
		goto a3
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = cc
	ah = cc
	goto d
a4:
	if bc != 0 {
		goto bh
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if ew == 1 {
		ex = *(*int32)(unsafe.Add(a, uint32(f)+8))
		P = O
		Q = ex
		bg = a9
		goto l
	}
bh:
	ce = 0
	bd = O & 1
	if bd != 0 {
		P = O
		Q = ce
		bg = bd
		goto l
	}
	be = ce
	bf = bd
	goto a5
a6:
	cg = 1
	m.StepsLeft = b - 1
	ez = Fn1670(m, f, cg)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == cg {
		cl = O
		cm = be
		cn = bf
		co = 0
		goto n
	}
	ch = ez
	goto a7
a8:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	ci = eC
	goto a9
ba:
	if P&2 == 0 {
		goto bi
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if eE == 1 {
		eF = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(N))) = eF
		ah = Q
		goto d
	}
bi:
	bh = base.B2i32(P&16 == 0)
	ay = P
	goto bb
bc:
	if bh == 0 {
		goto bj
	}
	if ay&1 != 0 {
		bj = ax
		goto m
	}
	goto bd
bj:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ay&1024 == 0 {
		bj = cj
		goto m
	}
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(N))) = cj + eH
	ah = Q
	goto d
be:
	bi = 1
	m.StepsLeft = b - 1
	eJ = Fn1787(m, f, bi)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bi {
		cl = bh
		cm = Q
		cn = ay
		co = bi
		goto n
	}
	ck = eJ
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	ah = Q
	goto d
L:
	cr = 8
	cs = base.B2i32(d == 0)
	if d == 0 {
		aa = cr
		A = x
		aE = cs
		aF = E
		aG = k
		ac = B
		goto f
	}
	S = cr
	bk = cs
	y = c + 24
	goto M
N:
	ai = 0
	eY = m.G1
	if eY == 2 {
		goto bk
	}
	g = d
	U = y
	ct = ai
	cu = ai
	cv = ai
	bl = ai
bl:
	e9 = m.G1
	if e9 == 2 {
		goto bm
	}
	bm = ai
bn:
	fg = m.G1
	if fg == 0 {
		goto bo
	}
	V = ct
	bo = cu
	az = cv
bp:
	fh = m.G1
	if fh == 0 {
		goto bq
	}
	bq = bo
	br = bl
br:
	fk = m.G1
	cz = 0
	if base.B2i32(fk == cz)|base.B2i32(bm == cz) != 0 {
		goto bs
	}
	cB = bq
bt:
	fn = m.G1
	if fn == 0 {
		goto bu
	}
	cC = V
bv:
	W = cC
	X = cB
	bs = br
o:
	fp = m.G1
	if fp == 0 {
		goto bw
	}
	bt = W
	aA = bs
bx:
	fs = m.G1
	if fs == 0 {
		goto by
	}
bz:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(bm == 1) != 0 {
		goto bA
	}
	cE = az
bB:
	bv = cE
p:
	fx = m.G1
	if fx == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fH = m.G1
	if fH == 1 {
		l = S
		n = x
		o = bk
		p = y
		q = k
		r = d
		t = B
		s = 3
		goto a
	}
	z = aj
	goto O
bk:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 24
	e2 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(T)))
	e4 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g = e3
	U = e8
	ct = e4
	cu = e5
	cv = e6
	bl = e7
	goto bl
q:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = cI
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = g
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = cH
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 24
	aj = 0
	goto e
bm:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bm = ff
	goto bn
bo:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(bn))%64)&1125899907104772 != 0 {
		cx = 514
		V = bn
		bo = base.B2i32(bn&cx != cx)
		az = 0
		goto bp
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = cw
	aj = cw
	goto e
bq:
	if bo != 0 {
		goto bD
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if fi == 1 {
		fj = *(*int32)(unsafe.Add(a, uint32(g)+8))
		W = V
		X = fj
		bs = bl
		goto o
	}
bD:
	cy = 0
	bp = V & 1
	if bp != 0 {
		W = V
		X = cy
		bs = bp
		goto o
	}
	bq = cy
	br = bp
	goto br
bs:
	cA = 1
	m.StepsLeft = b - 1
	fl = Fn1670(m, g, cA)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == cA {
		cF = V
		cG = bq
		cH = br
		cI = 0
		goto q
	}
	cB = fl
	goto bt
bu:
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	cC = fo
	goto bv
bw:
	if W&2 == 0 {
		goto bE
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if fq == 1 {
		fr = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(U))) = fr
		aj = X
		goto e
	}
bE:
	bt = base.B2i32(W&16 == 0)
	aA = W
	goto bx
by:
	if bt == 0 {
		goto bF
	}
	if aA&1 != 0 {
		bv = az
		goto p
	}
	goto bz
bF:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aA&1024 == 0 {
		bv = cD
		goto p
	}
	ft = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cD + ft
	aj = X
	goto e
bA:
	bu = 1
	m.StepsLeft = b - 1
	fv = Fn1787(m, g, bu)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == bu {
		cF = bt
		cG = X
		cH = aA
		cI = bu
		goto q
	}
	cE = fv
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	aj = X
	goto e
P:
	gy = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	fJ = *(*int32)(unsafe.Add(a, _consts[41]))
	ak = fJ
	aL = gy
	goto Q
R:
	cJ = fK
	goto S
T:
	m.StepsLeft = b - 1
	fM = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		l = S
		n = x
		o = ak
		p = y
		q = z
		r = d
		t = aL
		s = 4
		goto a
	}
	aB = fM
	goto U
V:
	fP = base.B2i32(aB == 0)
	if aB == 0 {
		aC = fP
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	u = 7
	goto b
W:
	ao = aL
	goto X
Y:
	m.StepsLeft = b - 1
	fS = Fn1662(m, ao)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		l = S
		n = x
		o = aC
		p = y
		q = z
		r = d
		t = ao
		s = 5
		goto a
	}
	Z = fS
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	if Z == 0 {
		goto bG
	}
	fV = *(*int32)(unsafe.Add(a, uint32(y)))
	aD = fV + 1
	if aD == 0 {
		aa = S
		A = x
		aE = Z
		aF = aD
		aG = z
		ac = ao
		goto f
	}
	if z != 0 {
		goto bH
	}
	bw = 17012021
bI:
	base.MemoryCopy(m, Z, bw, aD)
	cK = aD
	cL = bw
	goto ab
bG:
	u = 7
	goto b
bH:
	bw = z
	goto bI
ac:
	fX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	ab = fZ
	al = fX
	am = c + 16
	goto ad
ae:
	m.StepsLeft = b - 1
	f1 = Fn2909(m, ab, A, al, aa, 0, am)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		l = aa
		n = A
		o = ab
		p = al
		q = am
		r = d
		t = ac
		s = 6
		goto a
	}
	aH = f1
	goto af
ag:
	if aH != 0 {
		u = aH
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx
	f4 = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = f4 + 1
	an = base.B2i32(aQ != 2)
	goto ah
ai:
	cM = f5
	goto aj
ak:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(i == 7) != 0 {
		goto bJ
	}
	aI = an
bK:
	f9 = m.G1
	if f9 == 0 {
		goto bL
	}
	cN = aI
	goto al
bJ:
	m.StepsLeft = b - 1
	f7 = Fn3020(m, c)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		l = an
		n = A
		o = ab
		p = al
		q = am
		r = d
		t = ac
		s = 7
		goto a
	}
	aI = f7
	goto bK
bL:
	if aI != 0 {
		u = aI
		goto b
	}
	by = 0
	ga = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ga != 0 {
		u = by
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+68))
	if gd == 1 {
		u = by
		goto b
	}
	aJ = by
	goto h
am:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gf = base.B2i32(cO == 0)
	if cO == 0 {
		aJ = gf
		goto h
	}
	u = 0
	goto b
an:
	m.StepsLeft = b - 1
	gh = Fn3021(m, c)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		l = aJ
		n = A
		o = ab
		p = al
		q = am
		r = d
		t = ac
		s = 8
		goto a
	}
	cP = gh
	goto ao
ap:
	m.G0 = C + 16
	m.StepsLeft = b
	return u
}
func Fn3159(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, dS, dT, dU, dV, dW, f, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d, aA, b6, br, bs, C, y, t, b7, u, d7, d8, d9, ea, eb int32
	var ec, ed, e, ee, b8, b9, bt, aB, ef, ca, eg, eh, c, ei, cb, ej int32
	var cc, cd, ek, bu, ce, bv, aC, H, el, em, ab, ac, en, cf, eo, aD int32
	var ep, eq, er, es, et, I, eu, ev, ew, ex, ey, ez, J, aE, aF, cg int32
	var ch, ci, eA, eB, eC, eD, eE, eF, eG, bw, eH, eI, aG, cj, ck, eJ int32
	var eK, eL, aH, ad, bx, eM, cl, cm, eN, eO, z, eP, eQ, cn, K, by int32
	var aI, bz, eR, co, cp, cq, cr, eS, cs, ct, cu, cv, cw, eT, cx, eU int32
	var eV, cy, cz, cA, cB, cC, eW, eX, eY, eZ, e0, e1, L, e2, e3, e4 int32
	var cD, cE, e5, bA, e6, aJ, e7, cF, ae, e8, bB, e9, fa, fb, fc, fd int32
	var N, fe, ff, fg, fh, fi, fj, bC, aK, aL, aM, cG, cH, fk, fl, fm int32
	var fn, fo, fp, fq, bD, fr, fs, bE, cI, ft, fu, fv, aN, aO, bF, fw int32
	var cJ, cK, fx, fy, A, fz, fA, cL, aP, aQ, bG, fB, cM, cN, cO, fC int32
	var cP, cQ, cR, cS, fD, cT, fE, fF, cU, cV, cW, cX, fG, fH, fI, fJ int32
	var fK, fL, O, fM, fN, fO, cY, fP, af, fQ, cZ, c0, aR, aS, fR, fS int32
	var fT, bH, fU, D, aT, aU, aV, fV, fW, fX, fY, fZ, aW, bI, c1, bJ int32
	var f0, bK, bL, f1, bM, f2, f3, f4, f5, f6, bN, f7, f8, f9, bO, c2 int32
	var bP, ga, gb, gc, gd, ge, gf, gg, bQ, gh, gi, aX, gj, c3, gk, gl int32
	var ag, gm, c4, gn, gp, c5, bR, gq, gr, c6, gs, gt, c7, c8, c9, gu int32
	var gv, gw, gx, gy, gz, bS, gA, gB, gC, da, gD, P, gE, db, E, ah int32
	var ai, B, dc, aY, F, dd, gF, de, bT, Q, gG, df, gH, gI, dg, dh int32
	var di, dj, G, dk, dl, dm, aj, dn, v, do, R, dp, gJ, dq, bU, S int32
	var gK, dr, gL, gM, ds, dt, du, bV, bW, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, aZ, gV, gW, gX, gY, gZ, g0, g1, g2, dv, g3, g4, dw, g5, g6 int32
	var g7, g8, g9, ha, dx, hb, hc, hd, he, hf, dy, hg, bX, hh, ak, a0 int32
	var al, hi, hj, a1, hk, a2, hl, hm, hn, ho, hp, am, hq, hr, hs, ht int32
	var hu, w, T, an, dz, ao, hv, hw, hx, hy, hz, hA, hB, ap, hC, U int32
	var hD, hE, dA, dB, bY, V, W, hF, a3, bZ, b0, hG, dC, hH, hI, dD int32
	var hJ, dE, hK, dF, a4, hL, hM, dG, hN, aq, hO, hP, hQ, hR, a5, a6 int32
	var a7, hS, hT, hU, a8, a9, ba, bb, hV, hW, hX, hY, hZ, h0, ar, h1 int32
	var h2, h3, dH, h4, b1, h5, bc, as, bd, at, be, bf, h6, h7, bg, h8 int32
	var bh, h9, ia, ib, ic, id, au, ie, ig, ih, ii, ij, x, X, av, dI int32
	var aw, ik, il, im, in, io, ip, iq, ax, ir, Y, is, it, dJ, dK, b2 int32
	var Z, aa, iu, bi, b3, b4, iv, dL, iw, ix, dM, iy, dN, iz, dO, bj int32
	var iA, iB, dP, iC, ay, iD, iE, iF, iG, bk, bl, bm, iH, iI, iJ, bn int32
	var bo, bp, bq, iK, iL, iM, iN, iO, iP, az, iQ, iR, iS, dQ, iT, dR int32
	var iU, b5, iV, g, h, i, j, k, l, n, o, p, q, iW, iX, iY int32
	var iZ, i0, i1, r, i2, i3, i4 int32
	_ = gr
	s = 0
	dS = m.G1
	if dS == 2 {
		goto w
	}
	d = l0
	aA = l1
	b6 = s
	br = s
	bs = s
	C = s
	y = s
	t = s
	b7 = s
	u = s
x:
	d7 = m.G1
	if d7 == 2 {
		goto y
	}
	e = s
z:
	ee = m.G1
	if ee == 0 {
		goto A
	}
	bt = b6
	aB = b7
B:
	ef = m.G1
	ca = 0
	if base.B2i32(ef == ca)|base.B2i32(e == ca) != 0 {
		goto C
	}
	c = bs
D:
	ei = m.G1
	if ei == 0 {
		goto E
	}
	bv = aA
	aC = bt
	H = br
F:
	el = m.G1
	if el == 0 {
		goto G
	}
	ab = bv
	ac = aC
H:
	en = m.G1
	if ac != 0 {
		goto I
	}
	cf = 1
J:
	if cf != 0 {
		goto K
	}
	aJ = ab
L:
	e7 = m.G1
	if e7 == 0 {
		goto M
	}
	ae = ac
N:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 2) != 0 {
		goto O
	}
	af = aJ
P:
	fQ = m.G1
	if fQ == 0 {
		goto Q
	}
	aR = H
	aS = C
R:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	bH = ae
T:
	fU = m.G1
	if fU == 0 {
		goto U
	}
V:
	D = af
	aT = bH
	aU = aR
	aV = aS
W:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
aa:
	fZ = m.G1
	if fZ == 0 {
		b5 = D
		goto j
	}
	aW = D
	bI = aT
	c1 = aU
	bJ = aV
ab:
	f0 = m.G1
	if f0 == 0 {
		goto ac
	}
	bK = c1
	bL = y
ad:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
	P = aW
af:
	gE = m.G1
	if gE == 0 {
		goto ag
	}
	db = P
	E = bJ
	ah = u
ah:
	ai = d
	B = db
	dc = bI
	aY = bK
	F = bL
	dd = t
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = m.G1
	if gF == 0 {
		goto aj
	}
	bT = dc
	Q = dd
ak:
	gG = m.G1
	if gG == 0 {
		goto al
	}
	G = ai
	dk = B
	dl = bT
	dm = aY
	aj = F
	dn = Q
am:
	v = dk
	do = dl
	R = dm
	dp = dn
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = m.G1
	if gJ == 0 {
		goto ao
	}
	bU = do
	S = dp
ap:
	gK = m.G1
	if gK == 0 {
		goto aq
	}
	bV = bU
	bW = S
ar:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(e == 7) != 0 {
		goto as
	}
	bX = v
at:
	hh = m.G1
	if hh == 0 {
		b5 = bX
		goto j
	}
	ak = bX
	a0 = bV
	al = bW
k:
	hi = m.G1
	if hi == 0 {
		goto au
	}
	a1 = a0
av:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
	b1 = a1
ax:
	h5 = m.G1
	if h5 == 0 {
		goto ay
	}
	bc = G
	as = ak
	bd = b1
	at = R
	be = aj
	bf = al
l:
	h6 = m.G1
	if h6 == 0 {
		goto az
	}
	bg = bd
aA:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 9) != 0 {
		goto aB
	}
	dR = bg
aC:
	iU = m.G1
	if iU == 0 {
		goto aD
	}
	b5 = as
j:
	iV = m.G1
	if iV == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 40
	dW = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	dY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = dX
	aA = d6
	b6 = dY
	br = dZ
	bs = d0
	C = d1
	y = d2
	t = d3
	b7 = d4
	u = d5
	goto x
a:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = q
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = p
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 40
	m.StepsLeft = b
	return 0
y:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	e = ed
	goto z
A:
	b8 = m.G0
	b9 = b8 - 16
	m.G0 = b9
	bt = b8
	aB = b9
	goto B
C:
	m.StepsLeft = b - 1
	eg = Fn6063(m, aA, 7, 16781379, 3361)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		g = d
		h = aA
		i = bt
		j = br
		k = bs
		l = C
		n = y
		o = t
		p = u
		q = 0
		goto a
	}
	c = eg
	goto D
E:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if cb&8192 != 0 {
		goto aF
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cc = ej
aG:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if cd&8192 != 0 {
		goto aH
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bu = ek
aI:
	ce = cc + bu
	bv = ce
	aC = base.B2i32(16 < ce)
	H = bu
	goto F
aF:
	cc = int32(uint32(cb)>>15) & 127
	goto aG
aH:
	bu = int32(uint32(cd)>>15) & 127
	goto aI
G:
	if aC != 0 {
		aW = bv
		bI = aC
		c1 = H
		bJ = C
		goto ab
	}
	em = *(*int32)(unsafe.Add(a, _consts[42]))
	ab = em
	ac = 0
	goto H
I:
	cf = en
	goto J
K:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 1) != 0 {
		goto aJ
	}
	bA = ab
aK:
	e6 = m.G1
	if e6 == 0 {
		D = bA
		aT = ac
		aU = H
		aV = C
		goto W
	}
	aJ = bA
	goto L
aJ:
	aD = 0
	ep = m.G1
	if ep == 2 {
		goto aL
	}
	J = ab
	aE = 8199
	aF = 24
	cg = aD
	ch = aD
	ci = aD
aM:
	eA = m.G1
	if eA == 2 {
		goto aN
	}
	bw = aD
aO:
	eH = m.G1
	if eH == 0 {
		goto aP
	}
	aH = cg
	ad = ch
	bx = ci
aQ:
	eM = m.G1
	cl = 0
	if base.B2i32(eM == cl)|base.B2i32(bw == cl) != 0 {
		goto aR
	}
	z = aF
aS:
	eP = m.G1
	eQ = m.G1
	if eQ != 0 {
		goto aT
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if z&3 != 0 {
		by = J
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if K&31 != 26 {
		by = K
		goto f
	}
	if K&127002 == 53274 {
		by = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K & -131078
	cp = K
	cq = cn
	cr = ad
aU:
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	cs = cp
	ct = cq
	cu = cr
	cv = base.B2i32(eS&64 == 0)
aV:
	if cv != 0 {
		goto aW
	}
	cw = 1
aX:
	if cw != 0 {
		goto aY
	}
aZ:
	eV = m.G1
	if eV == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cE = 1
	e5 = m.G1
	if e5 == cE {
		g = d
		h = ab
		i = ac
		j = H
		k = c
		l = C
		n = y
		o = t
		p = u
		q = cE
		goto a
	}
	bA = cD
	goto aK
aL:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 24
	et = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(I)))
	ev = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = eu
	aE = ez
	aF = ev
	cg = ew
	ch = ex
	ci = ey
	goto aM
n:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cC
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bx
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 24
	cD = 0
	goto m
aN:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bw = eG
	goto aO
aP:
	eI = m.G0
	aG = eI - 16
	m.G0 = aG
	cj = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cj
	ck = 12
	eJ = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+ck)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+328)))
	aH = aG
	ad = eL
	bx = aG + ck
	goto aQ
aR:
	cm = 1
	m.StepsLeft = b - 1
	eN = Fn4429(m, ad, J, aE, cm, aF, bx)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == cm {
		cy = J
		cz = aE
		cA = aF
		cB = ad
		cC = 0
		goto n
	}
	z = eN
	goto aS
aT:
	cs = J
	ct = aE
	cu = ad
	cv = J
	goto aV
f:
	aI = int32(uint32(cn-12) >> 2)
	bz = 127
	eR = base.B2i32(uint32(aI) < uint32(bz))
	if uint32(aI) < uint32(bz) {
		goto a1
	}
	co = bz
a2:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = co<<19 | 1610612736
	cp = by
	cq = aI
	cr = eR
	goto aU
a1:
	co = aI
	goto a2
aW:
	cw = eP
	goto aX
aY:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(bw == 1) != 0 {
		goto a3
	}
a4:
	goto aZ
a3:
	m.StepsLeft = b - 1
	Fn4430(m, z)
	a = m.M
	b = m.StepsLeft
	cx = 1
	eU = m.G1
	if eU == cx {
		cy = cs
		cz = ct
		cA = z
		cB = cu
		cC = cx
		goto n
	}
	goto a4
a0:
	m.G0 = aH + 16
	cD = z
	goto m
M:
	cF = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cF
	ae = cF
	goto N
O:
	bB = 0
	e9 = m.G1
	if e9 == 2 {
		goto a5
	}
	bC = ae
	aK = aJ
	aL = 7
	aM = 24
	cG = bB
	cH = bB
a6:
	fk = m.G1
	if fk == 2 {
		goto a7
	}
	bD = bB
a8:
	fr = m.G1
	if fr == 0 {
		goto a9
	}
	aN = bC
	aO = cG
	bF = cH
ba:
	fw = m.G1
	cJ = 0
	if base.B2i32(fw == cJ)|base.B2i32(bD == cJ) != 0 {
		goto bb
	}
	A = aN
bc:
	fz = m.G1
	fA = m.G1
	if fA != 0 {
		goto bd
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if A&3 != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if aP&31 != 26 {
		goto g
	}
	if aP&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP & -131078
	cN = aP
	cO = cL
be:
	fC = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	cP = cN
	cQ = cO
	cR = base.B2i32(fC&64 == 0)
bf:
	if cR != 0 {
		goto bg
	}
	cS = 1
bh:
	if cS != 0 {
		goto bi
	}
bj:
	fF = m.G1
	if fF == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fP = m.G1
	if fP == 1 {
		g = d
		h = aJ
		i = ae
		j = H
		k = c
		l = C
		n = y
		o = t
		p = u
		q = 2
		goto a
	}
	af = cY
	goto P
a5:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 24
	fd = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(N)))
	ff = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(N)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bC = fe
	aK = fj
	aL = ff
	aM = fg
	cG = fh
	cH = fi
	goto a6
p:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = cX
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cU
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bF
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 24
	cY = 0
	goto o
a7:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bD = fq
	goto a8
a9:
	fs = m.G0
	bE = fs - 16
	m.G0 = bE
	cI = 12
	ft = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft+cI)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+328)))
	aN = fv
	aO = bE
	bF = bE + cI
	goto ba
bb:
	cK = 1
	m.StepsLeft = b - 1
	fx = Fn4429(m, aN, aK, aL, cK, aM, bF)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == cK {
		cU = aN
		cV = aL
		cW = aM
		cX = 0
		goto p
	}
	A = fx
	goto bc
bd:
	cP = aL
	cQ = aM
	cR = aK
	goto bf
g:
	aQ = int32(uint32(cL-12) >> 2)
	bG = 127
	fB = base.B2i32(uint32(aQ) < uint32(bG))
	if uint32(aQ) < uint32(bG) {
		goto bl
	}
	cM = bG
bm:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = cM<<19 | 1610612736
	cN = fB
	cO = aQ
	goto be
bl:
	cM = aQ
	goto bm
bg:
	cS = fz
	goto bh
bi:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(bD == 1) != 0 {
		goto bn
	}
bo:
	goto bj
bn:
	m.StepsLeft = b - 1
	Fn4430(m, A)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fE = m.G1
	if fE == cT {
		cU = A
		cV = cP
		cW = cQ
		cX = cT
		goto p
	}
	goto bo
bk:
	m.G0 = aO + 16
	cY = A
	goto o
Q:
	cZ = af + 20
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = af + 12
	*(*int64)(unsafe.Add(a, uint32(c0))) = 0
	aR = cZ
	aS = c0
	goto R
S:
	m.StepsLeft = b - 1
	fS = Fn4506(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		g = d
		h = af
		i = ae
		j = aR
		k = c
		l = aS
		n = y
		o = t
		p = u
		q = 3
		goto a
	}
	bH = fS
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = bH
	goto V
X:
	m.StepsLeft = b - 1
	Fn3190(m, D, d)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		g = d
		h = D
		i = aT
		j = aU
		k = c
		l = aV
		n = y
		o = t
		p = u
		q = 4
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3190(m, D, c)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		g = d
		h = D
		i = aT
		j = aU
		k = c
		l = aV
		n = y
		o = t
		p = u
		q = 5
		goto a
	}
	goto aa
ac:
	bK = 0
	bL = d + 12
	goto ad
ae:
	bM = 0
	f2 = m.G1
	if f2 == 2 {
		goto bp
	}
	bO = aW
	c2 = bM
	bP = bM
bq:
	ga = m.G1
	if ga == 2 {
		goto br
	}
	bQ = bM
bs:
	gh = m.G1
	if gh == 0 {
		goto bt
	}
	aX = c2
bu:
	gj = m.G1
	c3 = 0
	if base.B2i32(gj == c3)|base.B2i32(bQ == c3) != 0 {
		goto bv
	}
	ag = aX
bw:
	gm = m.G1
	if gm == 0 {
		goto bx
	}
	bR = bP
by:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bQ == 1) != 0 {
		goto bz
	}
bA:
	gt = m.G1
	if gt == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gD = m.G1
	if gD == 1 {
		g = d
		h = aW
		i = bI
		j = bK
		k = c
		l = bJ
		n = bL
		o = t
		p = u
		q = 6
		goto a
	}
	P = da
	goto af
bp:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 12
	f6 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = f7
	c2 = f9
	bP = f8
	goto bq
r:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = c9
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bO
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = c8
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 12
	da = 0
	goto q
br:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	bQ = gg
	goto bs
bt:
	gi = *(*int32)(unsafe.Add(a, _consts[44]))
	aX = gi
	goto bu
bv:
	m.StepsLeft = b - 1
	gk = Fn4442(m, aX, 24, 18074620)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		c7 = aX
		c8 = bP
		c9 = 0
		goto r
	}
	ag = gk
	goto bw
bx:
	c4 = ag + 20
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if gn&1 != 0 {
		goto bC
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = gp
bD:
	bR = c5
	goto by
bC:
	c5 = c4
	goto bD
bz:
	m.StepsLeft = b - 1
	gr = Fn7461(m, bR, 18074692, bO)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	gs = m.G1
	if gs == c6 {
		c7 = ag
		c8 = bR
		c9 = c6
		goto r
	}
	goto bA
bB:
	da = ag
	goto q
ag:
	if P == 0 {
		goto s
	}
	if P&3 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(P+4))) = 0
s:
	db = 0
	E = P
	ah = d + 20
	goto ah
aj:
	de = *(*int32)(unsafe.Add(a, uint32(ai)))
	bT = de & 8192
	Q = de
	goto ak
al:
	if bT == 0 {
		goto bE
	}
	dg = base.B2i32(uint32(B) < uint32(int32(uint32(Q)>>15)&127))
	if uint32(B) < uint32(int32(uint32(Q)>>15)&127) {
		bc = ai
		as = B
		bd = F
		at = aY
		be = F
		bf = dg
		goto l
	}
	dh = F
	di = dg
bF:
	dj = 0
	G = c + 12
	dk = dj
	dl = dh
	dm = dj
	aj = c + 20
	dn = di
	goto am
bE:
	df = *(*int32)(unsafe.Add(a, uint32(F)))
	gH = base.B2i32(df <= B)
	if df <= B {
		dh = gH
		di = Q
		goto bF
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ah)))
	bc = ai
	as = B
	bd = gI
	at = aY
	be = F
	bf = Q
	goto l
ao:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = dq & 8192
	S = dq
	goto ap
aq:
	if bU == 0 {
		goto bG
	}
	ds = base.B2i32(uint32(v) < uint32(int32(uint32(S)>>15)&127))
	if uint32(v) < uint32(int32(uint32(S)>>15)&127) {
		ak = v
		a0 = G
		al = ds
		goto k
	}
	dt = G
	du = ds
bH:
	bV = dt
	bW = du
	goto ar
bG:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	gL = base.B2i32(dr <= v)
	if dr <= v {
		dt = gL
		du = S
		goto bH
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = v
	a0 = gM
	al = S
	goto k
as:
	gO = m.G1
	if gO == 2 {
		goto bI
	}
	aZ = E
bJ:
	gV = m.G1
	gW = m.G1
	if gW == 2 {
		goto bK
	}
	dv = 0
bL:
	if base.B2i32(gV == 0)|base.B2i32(dv == 0) != 0 {
		goto bM
	}
	dw = aZ
bN:
	g5 = m.G1
	if g5 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hg = m.G1
	if hg == 1 {
		g = G
		h = v
		i = bV
		j = R
		k = c
		l = E
		n = aj
		o = bW
		p = ah
		q = 7
		goto a
	}
	bX = dy
	goto at
bI:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	aZ = gU
	goto bJ
bP:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + dx
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = aZ
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + dx
	dy = 0
	goto t
bK:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	dv = g2
	goto bL
bM:
	m.StepsLeft = b - 1
	g3 = Fn7272(m, aZ)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto bP
	}
	dw = g3
	goto bN
bO:
	dy = dw
	goto t
au:
	hj = *(*int32)(unsafe.Add(a, uint32(a0+R)))
	a1 = hj
	goto av
aw:
	a2 = 0
	hl = m.G1
	if hl == 2 {
		goto bQ
	}
	w = E
	T = a1
	an = a2
	dz = a2
	ao = a2
bR:
	hv = m.G1
	if hv == 2 {
		goto bS
	}
	ap = a2
bT:
	hC = m.G1
	if hC != 0 {
		goto bU
	}
	U = base.B2i32(w == 0)
bV:
	hD = m.G1
	if hD == 0 {
		goto bW
	}
	bY = an
	V = U
	W = ao
bX:
	hF = m.G1
	if hF == 0 {
		goto bY
	}
	b0 = bY
bZ:
	hG = m.G1
	dC = 0
	if base.B2i32(hG == dC)|base.B2i32(ap == dC) != 0 {
		goto b0
	}
b1:
	hI = m.G1
	if hI == 0 {
		goto b2
	}
	dD = b0
b3:
	hJ = m.G1
	if hJ == 0 {
		goto b4
	}
	a4 = dD
b5:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(ap == 1) != 0 {
		goto b6
	}
	aq = a4
b7:
	hO = m.G1
	if hO == 0 {
		goto b8
	}
b9:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(ap == 2) != 0 {
		goto ca
	}
b:
	hR = m.G1
	if hR == 0 {
		goto cb
	}
	a5 = aq
	a6 = V
	a7 = W
h:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(ap == 3) != 0 {
		goto cc
	}
cd:
	hU = m.G1
	if hU == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h4 = m.G1
	if h4 == 1 {
		g = G
		h = ak
		i = a1
		j = R
		k = c
		l = E
		n = aj
		o = al
		p = ah
		q = 8
		goto a
	}
	b1 = dH
	goto ax
bQ:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 20
	hp = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(am)))
	hr = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(am)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	w = hq
	T = hu
	an = hr
	dz = hs
	ao = ht
	goto bR
c:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = bb
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = w
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = ba
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 20
	dH = 0
	goto u
bS:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	ap = hB
	goto bT
bU:
	U = dz
	goto bV
bW:
	if U != 0 {
		a5 = an
		a6 = U
		a7 = ao
		goto h
	}
	if w&3 != 0 {
		a5 = an
		a6 = U
		a7 = ao
		goto h
	}
	hE = *(*int32)(unsafe.Add(a, uint32(w)))
	if hE&31 != 12 {
		a5 = an
		a6 = U
		a7 = ao
		goto h
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w+16)))
	dB = dA & -2
	bY = dB
	V = dB
	W = dA
	goto bX
bY:
	a3 = bY
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == 18074620 {
		dD = a3
		goto b3
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(a3+52)))
	if bZ != 0 {
		a3 = bZ
		goto cf
	}
	b0 = bZ
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn3988(m, V, 18074620)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		a8 = b0
		a9 = V
		ba = W
		bb = 0
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	dE = w + 20
	if W&1 != 0 {
		goto cg
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = hK
ch:
	a4 = dF
	goto b5
cg:
	dF = dE
	goto ch
b6:
	m.StepsLeft = b - 1
	hM = Fn7469(m, a4, T)
	a = m.M
	b = m.StepsLeft
	dG = 1
	hN = m.G1
	if hN == dG {
		a8 = a4
		a9 = V
		ba = W
		bb = dG
		goto c
	}
	aq = hM
	goto b7
b8:
	if aq != 0 {
		goto b
	}
	if T == 0 {
		goto b
	}
	if T&3 != 0 {
		goto b
	}
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn4436(m, w, T)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		a8 = aq
		a9 = V
		ba = W
		bb = 2
		goto c
	}
	goto b
cb:
	dH = base.B2i32(aq == 0)
	goto u
cc:
	m.StepsLeft = b - 1
	Fn3989(m, w, 16796333)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		a8 = a5
		a9 = a6
		ba = a7
		bb = 3
		goto c
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	v = ak + 1
	do = b1
	R = R + 4
	dp = al
	goto an
az:
	h7 = *(*int32)(unsafe.Add(a, uint32(bd+at)))
	bg = h7
	goto aA
aB:
	bh = 0
	h9 = m.G1
	if h9 == 2 {
		goto ci
	}
	x = E
	X = bg
	av = bh
	dI = bh
	aw = bh
cj:
	ik = m.G1
	if ik == 2 {
		goto ck
	}
	ax = bh
cl:
	ir = m.G1
	if ir != 0 {
		goto cm
	}
	Y = base.B2i32(x == 0)
cn:
	is = m.G1
	if is == 0 {
		goto co
	}
	b2 = av
	Z = Y
	aa = aw
cp:
	iu = m.G1
	if iu == 0 {
		goto cq
	}
	b4 = b2
cr:
	iv = m.G1
	dL = 0
	if base.B2i32(iv == dL)|base.B2i32(ax == dL) != 0 {
		goto cs
	}
ct:
	ix = m.G1
	if ix == 0 {
		goto cu
	}
	dM = b4
cv:
	iy = m.G1
	if iy == 0 {
		goto cw
	}
	bj = dM
cx:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(ax == 1) != 0 {
		goto cy
	}
	ay = bj
cz:
	iD = m.G1
	if iD == 0 {
		goto cA
	}
cB:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(ax == 2) != 0 {
		goto cC
	}
d:
	iG = m.G1
	if iG == 0 {
		goto cD
	}
	bk = ay
	bl = Z
	bm = aa
i:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(ax == 3) != 0 {
		goto cE
	}
cF:
	iJ = m.G1
	if iJ == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iT = m.G1
	if iT == 1 {
		g = bc
		h = as
		i = bg
		j = at
		k = c
		l = E
		n = be
		o = bf
		p = ah
		q = 9
		goto a
	}
	dR = dQ
	goto aC
ci:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 20
	id = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(au)))
	ig = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(au)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(au)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(au)+4))
	x = ie
	X = ij
	av = ig
	dI = ih
	aw = ii
	goto cj
e:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = bq
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(az))) = x
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = bp
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 20
	dQ = 0
	goto v
ck:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ax = iq
	goto cl
cm:
	Y = dI
	goto cn
co:
	if Y != 0 {
		bk = av
		bl = Y
		bm = aw
		goto i
	}
	if x&3 != 0 {
		bk = av
		bl = Y
		bm = aw
		goto i
	}
	it = *(*int32)(unsafe.Add(a, uint32(x)))
	if it&31 != 12 {
		bk = av
		bl = Y
		bm = aw
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(x+16)))
	dK = dJ & -2
	b2 = dK
	Z = dK
	aa = dJ
	goto cp
cq:
	bi = b2
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == 18074620 {
		dM = bi
		goto cv
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(bi+52)))
	if b3 != 0 {
		bi = b3
		goto cH
	}
	b4 = b3
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn3988(m, Z, 18074620)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		bn = b4
		bo = Z
		bp = aa
		bq = 0
		goto e
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	dN = x + 20
	if aa&1 != 0 {
		goto cI
	}
	iz = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = iz
cJ:
	bj = dO
	goto cx
cI:
	dO = dN
	goto cJ
cy:
	m.StepsLeft = b - 1
	iB = Fn7469(m, bj, X)
	a = m.M
	b = m.StepsLeft
	dP = 1
	iC = m.G1
	if iC == dP {
		bn = bj
		bo = Z
		bp = aa
		bq = dP
		goto e
	}
	ay = iB
	goto cz
cA:
	if ay != 0 {
		goto d
	}
	if X == 0 {
		goto d
	}
	if X&3 != 0 {
		goto d
	}
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn4436(m, x, X)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		bn = ay
		bo = Z
		bp = aa
		bq = 2
		goto e
	}
	goto d
cD:
	dQ = base.B2i32(ay == 0)
	goto v
cE:
	m.StepsLeft = b - 1
	Fn3989(m, x, 16796333)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		bn = bk
		bo = bl
		bp = bm
		bq = 3
		goto e
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ai = bc
	B = as + 1
	dc = dR
	aY = at + 4
	F = be
	dd = bf
	goto ai
aE:
	m.G0 = aB + 16
	m.StepsLeft = b
	return b5
}
func Fn3283(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bg, bh, bi, bj, bk, E, bl, bm, bn, p, r, aE, bo, bp, bq int32
	var br, bs, bt, bu, e, bv, F, bw, aF, aG, bx, s, x, by, aH, bz int32
	var aI, bA, bB, ab, bC, G, bD, bE, aJ, bF, ac, bG, g, c, aK, bH int32
	var y, bI, bJ, f, bK, bL, bM, bN, H, bO, bP, bQ, ad, bR, I, bS int32
	var bT, bU, bV, z, aL, bW, A, bX, bY, bZ, b0, b1, B, b2, b3, b4 int32
	var b5, b6, C, t, aM, aN, ae, b7, b8, b9, ca, cb, cc, cd, J, ce int32
	var cf, aO, cg, ch, af, h, ci, K, cj, aP, ck, cl, L, cm, cn, N int32
	var co, cp, aQ, cq, ag, cr, cs, ct, ah, ai, aj, cu, aR, cv, cw, cx int32
	var ak, al, am, an, ao, cy, cz, cA, cB, cC, cD, D, cE, cF, cG, cH int32
	var cI, aS, aT, aU, cJ, aV, ap, cK, O, cL, cM, cN, cO, cP, P, cQ int32
	var cR, cS, aW, aX, aY, cT, cU, cV, cW, cX, cY, cZ, aq, c0, c1, ar int32
	var aZ, c2, Q, R, as, c3, a0, c4, c5, i, c6, at, c7, c8, c9, a1 int32
	var da, db, a2, a3, a4, dc, dd, de, df, dg, dh, S, di, dj, dk, a5 int32
	var dl, au, dm, u, T, dn, a6, do, dp, dq, dr, ds, U, dt, du, dv int32
	var dw, av, aw, ax, a7, dx, dy, dz, dA, dB, dC, dD, ay, dE, dF, v int32
	var V, W, q, dG, a8, dH, dI, dJ, dK, az, dL, aA, dM, dN, a9, dO int32
	var ba, bb, dP, dQ, dR, dS, dT, dU, X, dV, dW, dX, bc, dY, bd, dZ int32
	var j, k, l, n, d0, d1, d2, d3, d4, d5, Y, d6, d7, d8 int32
	var d9, d, ea, w, be, bf, aB, eb, Z, ec, aC, aa, o float64
	_ = cv
	aD = 0
	bg = m.G1
	if bg == 2 {
		goto k
	}
	p = l0
	r = l1
	aE = aD
	d = float64(0)
l:
	bo = m.G1
	if bo == 2 {
		goto m
	}
	e = aD
n:
	bv = m.G1
	if bv != 0 {
		goto o
	}
	F = base.B2i32(r&1 == 0)
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	s = r
	x = F
r:
	by = m.G1
	if x != 0 {
		goto s
	}
	aH = 1
t:
	if aH != 0 {
		goto u
	}
	G = p
v:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	ac = G
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	g = ac
	c = s
	aK = x
z:
	bH = m.G1
	if bH != 0 {
		goto A
	}
	y = base.B2i32(c == 0)
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	f = y
D:
	bK = m.G1
	if bK == 0 {
		goto E
	}
F:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	H = g
H:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	ad = H
J:
	bR = m.G1
	if bR == 0 {
		goto K
	}
	I = ad
L:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	w = d
N:
	bU = m.G1
	bV = m.G1
	if bV != 0 {
		goto O
	}
	z = base.F64_ne(base.F64_abs(w), math.Float64frombits(uint64(0x7ff0000000000000)))
P:
	if z != 0 {
		goto Q
	}
	aL = 1
R:
	if aL != 0 {
		goto S
	}
	aU = z
	aB = w
T:
	cJ = m.G1
	if cJ == 0 {
		goto U
	}
	ap = aU
	Z = aB
V:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
	au = ap
X:
	dm = m.G1
	if dm == 0 {
		goto Y
	}
	u = au
	T = f
	aa = Z
c:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 7) != 0 {
		goto Z
	}
	bd = u
aa:
	dZ = m.G1
	if dZ == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	bm = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d9 = *(*float64)(unsafe.Add(a, uint32(E)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = bl
	r = bn
	aE = bm
	d = d9
	goto l
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = n
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(Y)+12)) = o
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 20
	m.StepsLeft = b
	return 0
m:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	e = bu
	goto n
o:
	F = aE
	goto p
q:
	if F != 0 {
		g = p
		c = r
		aK = F
		goto z
	}
	aF = r >> 1
	aG = r >> 31
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	s = aF ^ aG - aG
	x = int32(uint32(bx&32)>>5) ^ base.B2i32(aF <= 0)
	goto r
s:
	aH = by
	goto t
u:
	bz = m.G1
	aI = 0
	if base.B2i32(bz == aI)|base.B2i32(e == aI) != 0 {
		goto ac
	}
	ab = p
ad:
	bC = m.G1
	if bC == 0 {
		goto ae
	}
	G = ab
	goto v
ac:
	m.StepsLeft = b - 1
	bA = Fn3280(m, p, s)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		j = p
		k = s
		l = x
		o = d
		n = 0
		goto a
	}
	ab = bA
	goto ad
ae:
	m.StepsLeft = b
	return ab
w:
	m.StepsLeft = b - 1
	bE = Fn3279(m, G, s)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bF = m.G1
	if bF == aJ {
		j = G
		k = s
		l = x
		o = d
		n = aJ
		goto a
	}
	ac = bE
	goto x
y:
	m.StepsLeft = b
	return ac
A:
	y = aK
	goto B
C:
	if y != 0 {
		u = g
		T = y
		aa = d
		goto c
	}
	if c&2 != 0 {
		u = g
		T = y
		aa = d
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	f = bJ&31 - 4
	goto D
E:
	switch f {
	case 0:
		I = g
		goto L
	default:
		u = g
		T = f
		aa = d
		goto c
	case 6:
	}
	goto F
G:
	m.StepsLeft = b - 1
	bM = Fn3281(m, g, c, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		j = g
		k = c
		l = f
		o = d
		n = 2
		goto a
	}
	H = bM
	goto H
I:
	m.StepsLeft = b - 1
	bP = Fn3236(m, H)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		j = H
		k = c
		l = f
		o = d
		n = 3
		goto a
	}
	ad = bP
	goto J
K:
	m.StepsLeft = b
	return ad
M:
	m.StepsLeft = b - 1
	ea = Fn3270(m, I)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		j = I
		k = c
		l = f
		o = d
		n = 4
		goto a
	}
	w = ea
	goto N
O:
	z = I
	goto P
Q:
	aL = bU
	goto R
S:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 5) != 0 {
		goto af
	}
ag:
	cI = m.G1
	if cI != 0 {
		goto ah
	}
	aS = base.F64_lt(w, float64(0))
	if aS != 0 {
		goto ai
	}
	be = math.Float64frombits(uint64(0x7ff0000000000000))
aj:
	aT = aS
	bf = be
ak:
	aU = aT
	aB = bf
	goto T
af:
	A = 0
	bX = m.G1
	if bX == 2 {
		goto al
	}
	C = 16882962
	t = A
	aM = A
	aN = A
	ae = A
am:
	b7 = m.G1
	if b7 == 2 {
		goto an
	}
	J = A
ao:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
	af = aM
	h = aN
aq:
	ci = m.G1
	if ci == 0 {
		goto ar
	}
	K = af
as:
	cj = m.G1
	aP = 0
	if base.B2i32(cj == aP)|base.B2i32(J == aP) != 0 {
		goto at
	}
	L = K
au:
	cm = m.G1
	if cm == 0 {
		goto av
	}
	N = ae
aw:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(J == 1) != 0 {
		goto ax
	}
	ag = t
ay:
	cr = m.G1
	if cr == 0 {
		goto az
	}
	ah = C
	ai = ag
	aj = L
aA:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(J == 2) != 0 {
		goto aB
	}
e:
	cx = m.G1
	if cx == 0 {
		goto aC
	}
f:
	cH = m.G1
	if cH == 1 {
		j = z
		k = c
		l = f
		o = w
		n = 5
		goto a
	}
	goto ag
al:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 20
	b1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(B)))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = b2
	t = b6
	aM = b3
	aN = b4
	ae = b5
	goto am
d:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ao
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = an
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	goto f
an:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	J = cd
	goto ao
ap:
	cf = m.G0
	aO = cf - 16
	m.G0 = aO
	m.StepsLeft = b - 1
	cg = Fn8697(m)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	af = base.B2i32(ch&-3 == 0)
	h = aO
	goto aq
ar:
	if af != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	K = h + 8
	goto as
at:
	m.StepsLeft = b - 1
	ck = Fn8798(m, K)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		ak = C
		al = t
		am = K
		an = ae
		ao = 0
		goto d
	}
	L = ck
	goto au
av:
	cn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = cn
	goto aw
ax:
	m.StepsLeft = b - 1
	cp = Fn3969(m, 0, L, N, C, t)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cq = m.G1
	if cq == aQ {
		ak = C
		al = t
		am = L
		an = N
		ao = aQ
		goto d
	}
	ag = cp
	goto ay
az:
	cs = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ag
	ct = *(*int32)(unsafe.Add(a, _consts[46]))
	ah = cs
	ai = ct
	aj = h + 12
	goto aA
aB:
	aR = 1
	m.StepsLeft = b - 1
	cv = Fn8681(m, ah, ai, aR, aj)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == aR {
		ak = ah
		al = ai
		am = aj
		an = N
		ao = 2
		goto d
	}
	goto e
aC:
	m.G0 = h + 16
	goto f
ah:
	aT = z
	bf = w
	goto ak
ai:
	be = math.Float64frombits(uint64(0xfff0000000000000))
	goto aj
U:
	aV = c + 12
	eb = *(*float64)(unsafe.Add(a, uint32(aV)))
	ap = aV
	Z = base.F64_sub(aB, eb)
	goto V
W:
	O = 0
	cL = m.G1
	if cL == 2 {
		goto aD
	}
	aC = Z
	aW = O
	aX = O
	aY = O
aE:
	cT = m.G1
	if cT == 2 {
		goto aF
	}
	aq = O
aG:
	c0 = m.G1
	if c0 == 0 {
		goto aH
	}
	Q = aW
	R = aX
	as = aY
aI:
	c3 = m.G1
	a0 = 0
	if base.B2i32(c3 == a0)|base.B2i32(aq == a0) != 0 {
		goto aJ
	}
	i = Q
aK:
	c6 = m.G1
	if c6 == 0 {
		goto aL
	}
	at = R
aM:
	c7 = m.G1
	if c7 == 0 {
		goto aN
	}
aO:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(aq == 1) != 0 {
		goto aP
	}
b:
	db = m.G1
	if db == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dl = m.G1
	if dl == 1 {
		j = ap
		k = c
		l = f
		o = Z
		n = 6
		goto a
	}
	au = a5
	goto X
aD:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cP)))
	ec = *(*float64)(unsafe.Add(a, uint32(P)))
	cQ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(P)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aC = ec
	aW = cS
	aX = cQ
	aY = cR
	goto aE
h:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = a4
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*float64)(unsafe.Add(a, uint32(S))) = aC
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = as
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	a5 = 0
	goto g
aF:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aq = cZ
	goto aG
aH:
	c1 = m.G0
	ar = c1 - 16
	m.G0 = ar
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aZ
	c2 = *(*int32)(unsafe.Add(a, _consts[47]))
	Q = aZ
	R = c2
	as = ar
	goto aI
aJ:
	m.StepsLeft = b - 1
	c4 = Fn4431(m, Q, R, 4, 20)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		a2 = Q
		a3 = R
		a4 = 0
		goto h
	}
	i = c4
	goto aK
aL:
	*(*float64)(unsafe.Add(a, uint32(i+12))) = aC
	at = base.B2i32(i == 0)
	goto aM
aN:
	if at != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if c8&8 != 0 {
		goto b
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn8400(m, i)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	da = m.G1
	if da == a1 {
		a2 = i
		a3 = at
		a4 = a1
		goto h
	}
	goto b
aQ:
	m.G0 = as + 16
	a5 = i
	goto g
Y:
	m.StepsLeft = b
	return au
Z:
	a6 = 0
	do = m.G1
	if do == 2 {
		goto aR
	}
	av = u
	aw = c
	ax = 45
	a7 = a6
aS:
	dx = m.G1
	if dx == 2 {
		goto aT
	}
	ay = a6
aU:
	dE = m.G1
	if dE == 0 {
		goto aV
	}
	V = av
	W = aw
	q = a7
aW:
	dG = m.G1
	a8 = 0
	if base.B2i32(dG == a8)|base.B2i32(ay == a8) != 0 {
		goto aX
	}
aY:
	dI = m.G1
	if dI == 0 {
		goto aZ
	}
	az = V
a0:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ay == 1) != 0 {
		goto a1
	}
	a9 = W
a2:
	dO = m.G1
	if dO == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dY = m.G1
	if dY == 1 {
		j = u
		k = c
		l = T
		o = aa
		n = 7
		goto a
	}
	bd = bc
	goto aa
aR:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(U)))
	du = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	av = dt
	aw = du
	ax = dv
	a7 = dw
	goto aS
j:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bb
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ba
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = q
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	bc = 0
	goto i
aT:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	ay = dD
	goto aU
aV:
	dF = m.G0
	v = dF - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = av
	V = v + 12
	W = v + 8
	q = v
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5852(m, V, W)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		ba = V
		bb = 0
		goto j
	}
	goto aY
aZ:
	dJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = dK
	goto a0
a1:
	aA = 1
	m.StepsLeft = b - 1
	dM = Fn8594(m, az, ax, aA, q)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == aA {
		ba = az
		bb = aA
		goto j
	}
	a9 = dM
	goto a2
a3:
	m.G0 = q + 16
	bc = a9
	goto i
ab:
	m.StepsLeft = b
	return bd
}
func Fn3546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cG, cH, cI, cJ, cK, v, cL, cM, cN, cO, cP, cQ, cR, cS, B int32
	var o, K, f, bh, bi, bj, bk, cT, cU, cV, cW, cX, cY, cZ, e, c0 int32
	var c1, bl, bm, bn, bo, aq, n, L, C, c2, bp, ar, c3, c4, c5, c6 int32
	var c7, as, c8, c9, da, S, at, bq, db, dc, dd, de, df, dg, dh, br int32
	var di, dj, D, dk, bs, dl, dm, au, dn, do, dp, dq, dr, ds, dt, av int32
	var du, dv, dw, bt, dx, w, dy, dz, aw, dA, dB, g, dC, bu, dD, T int32
	var x, dE, dF, dG, U, dH, bv, p, V, dI, bw, dJ, dK, bx, W, ax int32
	var by, bz, dL, N, bA, ay, dM, az, dN, dO, dP, dQ, dR, aA, dS, dT int32
	var dU, y, bB, bC, dV, dW, dX, dY, dZ, d0, d1, aB, d2, bD, d3, bE int32
	var d4, X, E, d5, bF, d6, d7, t, d8, d9, ea, bG, aC, eb, bH, ec int32
	var ed, bI, bJ, bK, bL, ee, ef, eg, eh, ei, ej, aD, ek, el, em, aE int32
	var en, d, eo, ep, Y, eq, Z, er, es, et, eu, ev, O, ew, ex, ey int32
	var ez, eA, aF, aG, P, bM, bN, eB, eC, eD, eE, eF, eG, eH, aH, eI int32
	var eJ, aI, bO, eK, aJ, bP, aa, eL, eM, ab, eN, bQ, bR, eO, eP, aK int32
	var eQ, eR, eS, eT, aL, eU, eV, bS, eW, bT, eX, bU, bV, bW, eY, eZ int32
	var e0, e1, e2, e3, Q, e4, e5, e6, bX, e7, c, e8, e9, fa, ac, q int32
	var fb, aM, fc, fd, fe, ff, fg, aN, fh, fi, fj, ad, bY, bZ, fk, fl int32
	var fm, fn, fo, fp, fq, aO, fr, fs, r, aP, ft, fu, ae, F, aQ, fv int32
	var b0, fw, fx, aR, fy, af, aS, fz, fA, b1, fB, b2, fC, b3, b4, b5 int32
	var fD, fE, fF, fG, fH, fI, aT, fJ, fK, fL, b6, fM, ag, fN, fO, fP int32
	var fQ, fR, fS, aU, fT, fU, fV, ah, aV, ai, fW, fX, fY, fZ, f0, f1 int32
	var f2, aW, f3, b7, f4, f5, f6, b8, f7, f8, b9, f9, ga, gb, gc, gd int32
	var ge, aX, gf, gg, gh, ca, gi, cb, gj, z, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, aY, gx, gy, gz, gA, gB, gC, gD, gE, cc int32
	var gF, gG, gH, gI, gJ, gK, gL, cd, gM, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, G, gV, gW, gX, gY, gZ, H, g0, g1, g2, g3, g4, g5, u, ce int32
	var cf, aj, aZ, ak, g6, g7, g8, g9, ha, hb, hc, a0, hd, a1, he, cg int32
	var ch, al, a2, hf, a3, a4, a5, ci, hg, R, am, an, ao, ap, hh, cj int32
	var hi, hj, a6, hk, a7, a8, a9, ba, bb, hl, hm, ck, hn, ho, cl, cm int32
	var cn, co, cp, cq, hp, hq, hr, hs, ht, hu, I, hv, hw, hx, hy, hz int32
	var hA, hB, hC, hD, hE, hF, hG, bc, hH, hI, hJ, hK, hL, hM, hN, hO int32
	var cr, hP, hQ, hR, hS, hT, hU, hV, cs, hW, hX, hY, hZ, h0, h1, h2 int32
	var bd, be, bf, bg, h3, h4, h5, ct, s, h6, h7, cu, h8, h9, cv, cw int32
	var cx, cy, ia, ib, ic, h, i, j, k, l, id, ie, ig, ih, ii, ij int32
	var A, ik, il, im int32
	var cz, cA, cB, cC, cD, cE, cF int64
	_, _ = f6, hm
	J = 0
	cG = m.G1
	if cG == 2 {
		goto v
	}
	B = l0
	o = l1
	K = l2
	f = l3
	bh = J
	bi = J
	bj = J
	bk = J
w:
	cT = m.G1
	if cT == 2 {
		goto x
	}
	e = J
y:
	c0 = m.G1
	if c0 == 0 {
		goto z
	}
	aq = bh
	n = bi
	L = bj
	C = bk
A:
	c2 = m.G1
	bp = 0
	if base.B2i32(c2 == bp)|base.B2i32(e == bp) != 0 {
		goto B
	}
	w = aq
C:
	dy = m.G1
	if dy == 0 {
		goto D
	}
E:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
	g = K
G:
	dC = m.G1
	if dC == 0 {
		goto H
	}
	T = B
	x = L
I:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	U = T
K:
	dH = m.G1
	if dH == 0 {
		goto L
	}
	p = U
	V = w
M:
	dI = m.G1
	if dI == 0 {
		goto N
	}
	ay = V
O:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
	d = ay
Q:
	eo = m.G1
	if eo == 0 {
		goto R
	}
	Y = p
S:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 4) != 0 {
		goto T
	}
	c = Y
U:
	e8 = m.G1
	if e8 == 0 {
		goto V
	}
	ac = g
	q = x
W:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
	ag = ac
Y:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	cb = ag
aa:
	gj = m.G1
	if gj != 0 {
		goto ab
	}
	z = base.B2i32(c == 0)
ac:
	gk = m.G1
	if gk == 0 {
		goto ad
	}
ae:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
b:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
ah:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 9) != 0 {
		goto ai
	}
aj:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 10) != 0 {
		goto ak
	}
al:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(e == 11) != 0 {
		goto am
	}
an:
	h2 = m.G1
	if h2 == 0 {
		goto ao
	}
ap:
	bd = c
	be = z
	bf = d
	bg = q
f:
	h3 = m.G1
	if h3 == 0 {
		goto aq
	}
	cv = bd
	cw = be
	cx = bf
	cy = bg
ar:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(e == 12) != 0 {
		goto as
	}
at:
	ic = m.G1
	if ic == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 32
	cK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	cM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	B = cL
	o = cS
	K = cM
	f = cN
	bh = cO
	bi = cP
	bj = cQ
	bk = cR
	goto w
a:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = l
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = C
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 32
	m.StepsLeft = b
	return 0
x:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	e = cZ
	goto y
z:
	c1 = m.G0
	bl = c1 + -64
	m.G0 = bl
	bm = 4
	bn = o << (uint(bm) % 32)
	bo = bn + B
	aq = bn
	n = bl
	L = bo + bm
	C = bo
	goto A
B:
	ar = 0
	c3 = m.G1
	if c3 == 2 {
		goto av
	}
	S = K
	at = ar
	bq = ar
aw:
	db = m.G1
	if db == 2 {
		goto ax
	}
	br = ar
ay:
	di = m.G1
	if di == 0 {
		goto az
	}
	D = bq
aA:
	dk = m.G1
	bs = 0
	if base.B2i32(dk == bs)|base.B2i32(br == bs) != 0 {
		goto aB
	}
	au = at
aC:
	dn = m.G1
	if dn == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dx = m.G1
	if dx == 1 {
		h = B
		i = K
		j = aq
		k = L
		l = 0
		goto a
	}
	w = bt
	goto C
av:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	c9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	da = *(*int32)(unsafe.Add(a, uint32(as)+8))
	S = c8
	at = da
	bq = c9
	goto aw
aE:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(av))) = S
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = at
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	bt = 0
	goto g
ax:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	br = dh
	goto ay
az:
	m.StepsLeft = b - 1
	dj = Fn9825(m, S)
	a = m.M
	b = m.StepsLeft
	D = dj + 1
	goto aA
aB:
	m.StepsLeft = b - 1
	dl = Fn4561(m, D)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aE
	}
	au = dl
	goto aC
aD:
	if D == 0 {
		goto h
	}
	if D == 0 {
		goto h
	}
	base.MemoryCopy(m, au, S, D)
h:
	bt = au
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(L))) = w
	goto E
F:
	aw = 1
	m.StepsLeft = b - 1
	dA = Fn4444(m, aw, 76)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == aw {
		h = B
		i = K
		j = w
		k = L
		l = aw
		goto a
	}
	g = dA
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	bu = C + 8
	*(*int32)(unsafe.Add(a, uint32(bu))) = g
	dD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[48])))
	T = dD
	x = bu
	goto I
J:
	m.StepsLeft = b - 1
	dF = Fn7436(m, T, w, o)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		h = T
		i = g
		j = w
		k = x
		l = 2
		goto a
	}
	U = dF
	goto K
L:
	if U != 0 {
		cv = U
		cw = g
		cx = w
		cy = x
		goto ar
	}
	bv = *(*int32)(unsafe.Add(a, _consts[49]))
	p = bv
	V = base.B2i32(bv == 0)
	goto M
N:
	if V != 0 {
		bd = p
		be = g
		bf = V
		bg = x
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if bw&8192 != 0 {
		goto aF
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(p+20)))
	dK = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bx = dJ
	W = dK
aG:
	ax = 2
	if W == 0 {
		N = ax
		goto d
	}
	if o < 0 {
		goto aH
	}
	if W <= o {
		N = ax
		goto d
	}
	bz = o
aI:
	dL = *(*int32)(unsafe.Add(a, uint32(bx+bz<<2)))
	N = dL
d:
	bA = base.B2i32(N != 2)
	if N != 2 {
		bd = p
		be = g
		bf = bA
		bg = x
		goto f
	}
	ay = bA
	goto O
aF:
	bx = p + 12
	W = int32(uint32(bw)>>15) & 127
	goto aG
aH:
	by = W + o
	if 0 <= by {
		bz = by
		goto aI
	}
	N = ax
	goto d
P:
	az = 0
	dN = m.G1
	if dN == 2 {
		goto aJ
	}
	y = p
	bB = az
	bC = az
aK:
	dV = m.G1
	if dV == 2 {
		goto aL
	}
	aB = az
aM:
	d2 = m.G1
	if d2 == 0 {
		goto aN
	}
	X = bB
	E = bC
aO:
	d5 = m.G1
	bF = 0
	if base.B2i32(d5 == bF)|base.B2i32(aB == bF) != 0 {
		goto aP
	}
	t = X
aQ:
	d8 = m.G1
	if d8 == 0 {
		goto aR
	}
	aC = y
aS:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aB == 1) != 0 {
		goto aT
	}
aU:
	ed = m.G1
	if ed == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	en = m.G1
	if en == 1 {
		h = p
		i = g
		j = ay
		k = x
		l = 3
		goto a
	}
	d = aE
	goto Q
aJ:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aA)))
	dT = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	y = dS
	bB = dU
	bC = dT
	goto aK
i:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bL
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = E
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	aE = 0
	goto e
aL:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aB = d1
	goto aM
aN:
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if bD&8192 != 0 {
		goto aW
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	bE = d3
aX:
	d4 = *(*int32)(unsafe.Add(a, _consts[42]))
	X = d4
	E = bE
	goto aO
aW:
	bE = int32(uint32(bD)>>15) & 127
	goto aX
aP:
	m.StepsLeft = b - 1
	d6 = Fn3032(m, X, E)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		bJ = y
		bK = X
		bL = 0
		goto i
	}
	t = d6
	goto aQ
aR:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if d9&32 != 0 {
		goto aY
	}
	ea = *(*int32)(unsafe.Add(a, uint32(y+20)))
	bG = ea
aZ:
	aC = bG
	goto aS
aY:
	bG = y + 12
	goto aZ
aT:
	m.StepsLeft = b - 1
	Fn3036(m, t, 0, E, aC, t)
	a = m.M
	b = m.StepsLeft
	bH = 1
	ec = m.G1
	if ec == bH {
		bJ = aC
		bK = t
		bL = bH
		goto i
	}
	goto aU
aV:
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if bI&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t+12))) = E
		aE = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bI&-4161537 | E<<15
	aE = t
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
	ep = *(*int32)(unsafe.Add(a, _consts[50]))
	Y = ep
	goto S
T:
	Z = 0
	er = m.G1
	if er == 2 {
		goto a0
	}
	aF = Y
	aG = g
	P = 17959312
	bM = Z
	bN = Z
a1:
	eB = m.G1
	if eB == 2 {
		goto a2
	}
	aH = Z
a3:
	eI = m.G1
	if eI == 0 {
		goto a4
	}
	aJ = bM
	bP = Z
	aa = bN
a5:
	eL = m.G1
	if eL == 0 {
		goto a6
	}
	ab = aF
a7:
	eN = m.G1
	bQ = 0
	if base.B2i32(eN == bQ)|base.B2i32(aH == bQ) != 0 {
		goto a8
	}
a9:
	eP = m.G1
	if eP == 0 {
		goto ba
	}
	aK = ab
bb:
	eQ = m.G1
	if eQ == 0 {
		goto bc
	}
	aL = aa
bd:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aH == 1) != 0 {
		goto be
	}
	bT = P
bf:
	eX = m.G1
	if eX == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e7 = m.G1
	if e7 == 1 {
		h = Y
		i = g
		j = d
		k = x
		l = 4
		goto a
	}
	c = bX
	goto U
a0:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 20
	ev = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(O)))
	ex = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aF = ew
	aG = ex
	P = ey
	bM = eA
	bN = ez
	goto a1
k:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bW
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aJ
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 20
	bX = 0
	goto j
a2:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aH = eH
	goto a3
a4:
	eJ = m.G0
	aI = eJ - 16
	m.G0 = aI
	bO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bO
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(P+60))))
	aJ = aI
	bP = base.B2i32(eK&2 == 0)
	aa = bO
	goto a5
a6:
	if bP != 0 {
		aK = aF
		goto bb
	}
	eM = *(*int32)(unsafe.Add(a, _consts[51]))
	ab = eM
	goto a7
a8:
	bR = 0
	m.StepsLeft = b - 1
	Fn3962(m, ab, 16909307, bR)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bU = ab
		bV = aa
		bW = bR
		goto k
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	eR = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR+12)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS+328)))
	aL = eT
	goto bd
be:
	m.StepsLeft = b - 1
	eV = Fn4440(m, aL, aK, 0, aG, P, 24)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eW = m.G1
	if eW == bS {
		bU = aK
		bV = aL
		bW = bS
		goto k
	}
	bT = eV
	goto bf
bg:
	m.G0 = aJ + 16
	bX = bT
	goto j
V:
	e9 = *(*int32)(unsafe.Add(a, _consts[52]))
	fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = fa
	q = e9
	goto W
X:
	aM = 0
	fc = m.G1
	if fc == 2 {
		goto bh
	}
	ad = ac
	bY = aM
	bZ = aM
bi:
	fk = m.G1
	if fk == 2 {
		goto bj
	}
	aO = aM
bk:
	fr = m.G1
	if fr == 0 {
		goto bl
	}
	ae = ad
	F = bY
	aQ = bZ
bm:
	fv = m.G1
	b0 = 0
	if base.B2i32(fv == b0)|base.B2i32(aO == b0) != 0 {
		goto bn
	}
	aR = ae
bo:
	fy = m.G1
	if fy == 0 {
		goto bp
	}
	af = aR
	aS = aQ
bq:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(aO == 1) != 0 {
		goto br
	}
	b2 = af
bs:
	fC = m.G1
	if fC == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fM = m.G1
	if fM == 1 {
		h = c
		i = ac
		j = d
		k = q
		l = 5
		goto a
	}
	ag = b6
	goto Y
bh:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 12
	fg = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(aN)))
	fi = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ad = fh
	bY = fj
	bZ = fi
	goto bi
m:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = b5
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = b3
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = b4
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 12
	b6 = 0
	goto l
bj:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	aO = fq
	goto bk
bl:
	fs = m.G0
	r = fs - 32
	m.G0 = r
	m.StepsLeft = b - 1
	aP = Fn9825(m, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aP
	ft = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ft
	fu = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+30)) = uint16(fu)
	ae = r + 4
	F = r
	aQ = aP
	goto bm
bn:
	m.StepsLeft = b - 1
	fw = Fn7498(m, ae)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		b3 = ae
		b4 = aQ
		b5 = 0
		goto m
	}
	aR = fw
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = aR
	af = F + 4
	aS = F + 30
	goto bq
br:
	m.StepsLeft = b - 1
	fA = Fn7482(m, 18732848, af, aS)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	fB = m.G1
	if fB == b1 {
		b3 = af
		b4 = aS
		b5 = b1
		goto m
	}
	b2 = fA
	goto bs
bt:
	m.G0 = F + 32
	b6 = b2
	goto l
Z:
	fO = m.G1
	if fO == 2 {
		goto bu
	}
	ah = c
	aV = q
	ai = ag
bv:
	fW = m.G1
	if fW == 2 {
		goto bw
	}
	aW = 0
bx:
	f3 = m.G1
	b7 = 0
	if base.B2i32(f3 == b7)|base.B2i32(aW == b7) != 0 {
		goto by
	}
bz:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(aW == 1) != 0 {
		goto bA
	}
bB:
	f8 = m.G1
	if f8 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gi = m.G1
	if gi == 1 {
		h = c
		i = ag
		j = d
		k = q
		l = 6
		goto a
	}
	cb = ca
	goto aa
bu:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 12
	fS = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(aU)))
	fU = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ah = fT
	aV = fU
	ai = fV
	goto bv
o:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = b9
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ah
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ai
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 12
	ca = 0
	goto n
bw:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	aW = f2
	goto bx
by:
	m.StepsLeft = b - 1
	Fn8467(m, ah)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		b9 = 0
		goto o
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	f6 = Fn8470(m, ah, aV, ai)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	f7 = m.G1
	if f7 == b8 {
		b9 = b8
		goto o
	}
	goto bB
bC:
	ca = ai
	goto n
ab:
	z = cb
	goto ac
ad:
	if z != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gl&8 != 0 {
		goto b
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn8400(m, c)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		h = c
		i = z
		j = d
		k = q
		l = 7
		goto a
	}
	goto b
ag:
	gq = m.G1
	if gq == 2 {
		goto bD
	}
	aY = c
bE:
	gx = m.G1
	gy = m.G1
	if gy == 2 {
		goto bF
	}
	cc = 0
bG:
	if base.B2i32(gx == 0)|base.B2i32(cc == 0) != 0 {
		goto bH
	}
bI:
	gG = m.G1
	if gG == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gR = m.G1
	if gR == 1 {
		h = c
		i = z
		j = d
		k = q
		l = 8
		goto a
	}
	goto ah
bD:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	aY = gw
	goto bE
bJ:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	cd = 4
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + cd
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = aY
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + cd
	goto p
bF:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cc = gE
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn6599(m, aY)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto bJ
	}
	goto bI
ai:
	m.StepsLeft = b - 1
	Fn3044(m, d, o, c)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		h = c
		i = z
		j = d
		k = q
		l = 9
		goto a
	}
	goto aj
ak:
	G = 0
	gV = m.G1
	if gV == 2 {
		goto bK
	}
	u = d
	ce = G
	cf = G
	aj = G
	aZ = G
	ak = G
bL:
	g6 = m.G1
	if g6 == 2 {
		goto bM
	}
	a0 = G
bN:
	hd = m.G1
	if hd != 0 {
		goto bO
	}
	a1 = base.B2i32(u == 0)
bP:
	he = m.G1
	if he == 0 {
		goto bQ
	}
	al = a1
	a2 = cf
bR:
	hf = m.G1
	if hf == 0 {
		goto bS
	}
	R = al
	am = a2
	an = aj
	ao = aZ
	ap = ak
bT:
	hh = m.G1
	cj = 0
	if base.B2i32(hh == cj)|base.B2i32(a0 == cj) != 0 {
		goto bU
	}
	a6 = am
bV:
	hk = m.G1
	if hk == 0 {
		goto bW
	}
bX:
	a7 = R
	a8 = a6
	a9 = an
	ba = ao
	bb = ap
q:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(a0 == 1) != 0 {
		goto bY
	}
c:
	ho = m.G1
	if ho == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hy = m.G1
	if hy == 1 {
		h = c
		i = z
		j = d
		k = q
		l = 10
		goto a
	}
	goto al
bK:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 24
	gZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(H)))
	g1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	u = g0
	ce = g1
	cf = g5
	aj = g2
	aZ = g3
	ak = g4
	goto bL
s:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = cq
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(I))) = u
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cp
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 24
	goto r
bM:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	a0 = hc
	goto bN
bO:
	a1 = ce
	goto bP
bQ:
	if a1 != 0 {
		goto c
	}
	if u&3 != 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	ch = cg & 2048
	if ch != 0 {
		goto c
	}
	al = cg & 16789504
	a2 = ch
	goto bR
bS:
	if al != 0 {
		a7 = al
		a8 = a2
		a9 = aj
		ba = aZ
		bb = ak
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	a4 = u + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 <= a3 {
		a7 = a3
		a8 = a5
		a9 = aj
		ba = a4
		bb = ak
		goto q
	}
	ci = u + 20
	hg = *(*int32)(unsafe.Add(a, uint32(ci)))
	R = a3
	am = a5
	an = hg
	ao = a4
	ap = ci
	goto bT
bU:
	m.StepsLeft = b - 1
	hi = Fn4582(m, an, R, 4, am)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		cl = R
		cm = am
		cn = an
		co = ao
		cp = ap
		cq = 0
		goto s
	}
	a6 = hi
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(ao))) = R
	*(*int32)(unsafe.Add(a, uint32(ap))) = a6
	goto bX
bY:
	m.StepsLeft = b - 1
	hm = Fn6046(m, u)
	a = m.M
	b = m.StepsLeft
	ck = 1
	hn = m.G1
	if hn == ck {
		cl = a7
		cm = a8
		cn = a9
		co = ba
		cp = bb
		cq = ck
		goto s
	}
	goto c
am:
	hA = m.G1
	if hA == 2 {
		goto bZ
	}
	bc = d
b0:
	hH = m.G1
	hI = m.G1
	if hI == 2 {
		goto b1
	}
	cr = 0
b2:
	if base.B2i32(hH == 0)|base.B2i32(cr == 0) != 0 {
		goto b3
	}
b4:
	hQ = m.G1
	if hQ == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h1 = m.G1
	if h1 == 1 {
		h = c
		i = z
		j = d
		k = q
		l = 11
		goto a
	}
	goto an
bZ:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	bc = hG
	goto b0
b5:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = 0
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	cs = 4
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + cs
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = bc
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + cs
	goto t
b1:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	cr = hO
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn6599(m, bc)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		goto b5
	}
	goto b4
ao:
	*(*int32)(unsafe.Add(a, _consts[49])) = d
	goto ap
aq:
	if f == 0 {
		goto u
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if h4 != 0 {
		goto u
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	cz = *(*int64)(unsafe.Add(a, uint32(f)+8))
	cA = *(*int64)(unsafe.Add(a, uint32(f)+16))
	cB = *(*int64)(unsafe.Add(a, uint32(f)+24))
	cC = *(*int64)(unsafe.Add(a, uint32(f)+32))
	cD = *(*int64)(unsafe.Add(a, uint32(f)+40))
	cE = *(*int64)(unsafe.Add(a, uint32(f)+48))
	cF = *(*int64)(unsafe.Add(a, uint32(f)+56))
	ct = 8
	s = *(*int32)(unsafe.Add(a, uint32(C+ct)))
	h6 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(s+56))) = cF
	*(*int64)(unsafe.Add(a, uint32(s+48))) = cE
	*(*int64)(unsafe.Add(a, uint32(s+40))) = cD
	*(*int64)(unsafe.Add(a, uint32(s+32))) = cC
	*(*int64)(unsafe.Add(a, uint32(s+24))) = cB
	*(*int64)(unsafe.Add(a, uint32(s+16))) = cA
	cu = s + ct
	*(*int64)(unsafe.Add(a, uint32(cu))) = cz
	*(*int64)(unsafe.Add(a, uint32(n))) = cz
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cA
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cB
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cC
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cD
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = cE
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = cF
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = h5
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	*(*int32)(unsafe.Add(a, uint32(s - -64))) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h9
u:
	m.G0 = n - -64
	m.StepsLeft = b
	return o
as:
	m.StepsLeft = b - 1
	Fn3982(m, 16889587, 0)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		h = cv
		i = cw
		j = cx
		k = cy
		l = 12
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3547(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cf, cg, ch, ci, cj, d, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, c, C, bg, an, ao, D, ap, aq, E, bh, ar, cv, cw, cx int32
	var cy, cz, cA, cB, o, cC, bi, bj, bk, k, cD, cE, i, cF, F, bl int32
	var cG, cH, bm, G, as, bn, bo, cI, j, cJ, p, H, q, bp, r, at int32
	var au, av, aw, ax, I, ay, az, aA, J, cK, aB, aC, bq, br, bs, bt int32
	var aD, aE, aF, cL, bu, cM, cN, bv, bw, bx, by, bz, cO, bA, bB, s int32
	var aG, K, t, L, u, v, cP, bC, cQ, aH, aI, N, cR, bD, cS, cT int32
	var bE, bF, aJ, w, O, P, aK, bG, Q, aL, x, cU, bH, cV, aM, aN int32
	var y, aO, z, bI, l, A, aP, bJ, aQ, bK, bL, bM, g, bN, bO, bP int32
	var bQ, bR, cW, R, cX, S, cY, bS, T, cZ, aR, n, bT, bU, bV, bW int32
	var aS, bX, bY, bZ, aT, b0, b1, c0, B, b2, aU, aV, aW, U, V, aX int32
	var h, W, X, aY, aZ, c1, a0, b3, Y, b4, b5, a1, b6, Z, c2, b7 int32
	var c3, a2, a3, a4, b8, a5, a6, c4, aa, a7, a8, c5, c6, a9, ab, ba int32
	var c7, bb, bc, b9, ca, c8, bd, be, cb, cc, c9, bf, cd, ce, da, db int32
	var dc, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, dd, de, df, dg int32
	var dh, di, e, dj, dk, dl int32
	f = 0
	cf = m.G1
	if cf == 2 {
		goto l
	}
	c = l0
	C = l1
	bg = f
	an = f
	ao = f
	D = f
	ap = f
	aq = f
	E = f
	bh = f
	ar = f
m:
	cv = m.G1
	if cv == 2 {
		goto n
	}
	o = f
o:
	cC = m.G1
	if cC == 0 {
		goto p
	}
	bk = bg
	k = bh
q:
	cD = m.G1
	if cD == 0 {
		goto r
	}
	aD = C
	aE = bk
	aF = ar
s:
	cL = m.G1
	bu = 0
	if base.B2i32(cL == bu)|base.B2i32(o == bu) != 0 {
		goto t
	}
u:
	cN = m.G1
	if cN == 0 {
		goto v
	}
	bv = aD
	bw = aE
	bx = ap
	by = aq
	bz = aF
w:
	cO = m.G1
	if cO != 0 {
		goto x
	}
	bA = c
	bB = 1
y:
	s = bA
	aG = an
	K = D
	t = bx
	L = by
	u = bz
	v = bB
f:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	aH = aG
	aI = ao
	N = E
A:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
C:
	cT = m.G1
	if cT == 0 {
		goto D
	}
	bE = v
	bF = K
E:
	aJ = bE
	w = s
	O = aH
	P = aI
	aK = bF
	bG = t
	Q = L
	aL = N
	x = u
F:
	cU = m.G1
	if cU == 0 {
		goto G
	}
	U = c
	V = aJ
	aX = w
	h = O
	W = aK
	X = bG
	aY = Q
	aZ = aL
H:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	aa = U
	a7 = V
	a8 = aX
J:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(o == 2) != 0 {
		goto K
	}
L:
	a9 = aa
	ab = a7
	ba = a8
g:
	c7 = m.G1
	if c7 == 0 {
		goto M
	}
	bf = a9
	cd = ab
	ce = ba
N:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(o == 3) != 0 {
		goto O
	}
a:
	dc = m.G1
	if dc == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
l:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 44
	cj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c = ck
	C = cl
	bg = cm
	an = cn
	ao = cu
	D = co
	ap = cp
	aq = cq
	E = cr
	bh = cs
	ar = ct
	goto m
b:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = am
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ag
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 44
	m.StepsLeft = b
	return
n:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	o = cB
	goto o
p:
	bi = m.G0
	bj = bi - 16
	m.G0 = bj
	bk = bi
	k = bj
	goto q
r:
	if C == 0 {
		goto R
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C+68)))
	i = cE & 16777215
	cF = base.B2i32(255 < uint32(i))
	if 255 < uint32(i) {
		bs = cF
		bt = ar
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[49]))
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if bl&8192 != 0 {
		goto S
	}
	cG = *(*int32)(unsafe.Add(a, uint32(F+20)))
	cH = *(*int32)(unsafe.Add(a, uint32(F+12)))
	bm = cG
	G = cH
T:
	as = 2
	if G == 0 {
		j = as
		goto e
	}
	if i < 0 {
		goto U
	}
	if G <= i {
		j = as
		goto e
	}
	bo = i
V:
	cI = *(*int32)(unsafe.Add(a, uint32(bm+bo<<2)))
	j = cI
e:
	cJ = base.B2i32(j == 2)
	if j == 2 {
		bs = cJ
		bt = j
		goto h
	}
	p = j
W:
	H = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 4294967285 < uint32(H-58) {
		goto a
	}
	q = H - 65
	bp = base.B2i32(25 < uint32(q))
	if bp == 0 {
		goto X
	}
	J = 0
	cK = base.B2i32(H == J)
	if H == J {
		bv = cK
		bw = bp
		bx = q
		by = J
		bz = p
		goto w
	}
	aB = 0
	aC = c
	bq = J
Y:
	br = base.B2i32(aB != 0)
	aJ = aB
	w = aC
	O = aC - c
	P = 1
	aK = base.B2i32(uint32(q) < 26) & br
	bG = br
	Q = bq
	aL = E
	x = p
	goto F
h:
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	aD = i
	aE = bs
	aF = bt
	goto s
R:
	p = 2
	goto W
S:
	bm = F + 12
	G = int32(uint32(bl)>>15) & 127
	goto T
U:
	bn = G + i
	if 0 <= bn {
		bo = bn
		goto V
	}
	j = as
	goto e
X:
	r = 1
	at = c + r
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if au == 0 {
		s = at
		aG = au
		K = D
		t = q
		L = r
		u = p
		v = r
		goto f
	}
	av = 0
	aw = at
	ax = au
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = base.I32_extend8_s(ax)
	if ax&255 == 95 {
		goto i
	}
	if uint32(I&-33-65) < 26 {
		goto i
	}
	if 9 < uint32(I-48) {
		aB = av
		aC = aw
		bq = r
		goto Y
	}
i:
	if 4294967270 <= uint32(I-123) {
		goto aa
	}
	ay = av
ab:
	az = aw + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if aA != 0 {
		av = ay
		aw = az
		ax = aA
		goto Z
	}
	s = az
	aG = aA
	K = I
	t = q
	L = r
	u = p
	v = base.B2i32(ay == 0)
	goto f
aa:
	ay = 1
	goto ab
t:
	m.StepsLeft = b - 1
	Fn3982(m, 16795082, k)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		ac = c
		ad = aD
		ae = aE
		af = an
		ag = ao
		ah = D
		ai = ap
		aj = aq
		ak = E
		al = aF
		am = 0
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bA = bw
	bB = bv
	goto y
z:
	bC = s - c
	if 63 < bC {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[50]))
	aH = bC
	aI = 0
	N = cQ
	goto A
B:
	m.StepsLeft = b - 1
	Fn8527(m, N, c, u)
	a = m.M
	b = m.StepsLeft
	bD = 1
	cS = m.G1
	if cS == bD {
		ac = c
		ad = v
		ae = s
		af = aH
		ag = aI
		ah = K
		ai = t
		aj = L
		ak = N
		al = u
		am = bD
		goto b
	}
	goto C
D:
	if v != 0 {
		goto a
	}
	bE = 1
	bF = base.B2i32(uint32(t) < 26)
	goto E
G:
	if 63 < uint32(O) {
		goto a
	}
	if aK != 0 {
		goto ac
	}
	bH = w + 1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aM = aJ
	aN = cV
	y = bH
	aO = Q
	z = bH - c
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = base.I32_extend8_s(aN)
	if 4294967270 <= uint32(bI-91) {
		goto ad
	}
	l = aO
ae:
	if 4294967270 <= uint32(bI-123) {
		goto af
	}
	A = aM
ag:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aP == 0 {
		bL = z
		goto ah
	}
	bJ = 1
	aQ = z + bJ
	bK = y + bJ
	if A == 0 {
		aM = A
		aN = aP
		y = bK
		aO = l
		z = aQ
		goto j
	}
	if l == 0 {
		aM = A
		aN = aP
		y = bK
		aO = l
		z = aQ
		goto j
	}
	bL = aQ
ah:
	bM = 0
	g = y
	bN = z
	bO = base.B2i32(A == bM)
	bP = l
	bQ = bL
	bR = base.B2i32(l == bM)
ai:
	if g&3 == 0 {
		n = g
		goto c
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cW == 0 {
		goto aj
	}
	R = g + 1
	if R&3 == 0 {
		n = R
		goto c
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cX == 0 {
		B = R
		goto d
	}
	S = g + 2
	if S&3 == 0 {
		n = S
		goto c
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cY == 0 {
		B = S
		goto d
	}
	bS = 3
	T = g + bS
	if T&bS == 0 {
		n = T
		goto c
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cZ == 0 {
		B = T
		goto d
	}
	aR = g + 4
	if aR&3 != 0 {
		B = aR
		goto d
	}
	n = aR
c:
	bT = n - 5
	bU = n - 4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = 4
	bW = bT + bV
	aS = bU + bV
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	bY = -2139062144
	if (16843008-bX|bX)&bY == bY {
		bT = bW
		bU = aS
		goto ak
	}
	bZ = bW
	aT = aS
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = 1
	b1 = bZ + b0
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if c0 != 0 {
		bZ = b1
		aT = aT + b0
		goto al
	}
	B = b1
d:
	b2 = B - g
am:
	aU = b2 + bN
	if 63 < uint32(aU) {
		goto a
	}
	aV = k - (aU+16)&-16
	m.G0 = aV
	aW = aU + 1
	if aW != 0 {
		goto an
	}
ao:
	U = base.B2i32(P == 0)
	V = aW
	aX = g
	h = aV
	W = bR
	X = bO
	aY = bP
	aZ = bQ
	goto H
ac:
	g = w
	bN = O
	bO = 0
	bP = Q
	bQ = aL
	bR = 0
	goto ai
ad:
	l = 1
	goto ae
af:
	A = 1
	goto ag
aj:
	b2 = 0
	goto am
an:
	base.MemoryCopy(m, aV, c, aW)
	goto ao
I:
	if U != 0 {
		a9 = U
		ab = V
		ba = aX
		goto g
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 4294967270 <= uint32(a0-123) {
		goto ap
	}
	Y = a0
aq:
	b4 = 0
	b5 = base.B2i32(Y&255 == b4)
	if b5 == b4 {
		goto ar
	}
	b8 = b5
	a5 = V
	a6 = Y
as:
	if W != 0 {
		a9 = b8
		ab = a5
		ba = a6
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[50]))
	aa = c4
	a7 = a5
	a8 = a6
	goto J
ap:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(b3)
	Y = b3
	goto aq
ar:
	a1 = h
	b6 = Y
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = base.I32_extend8_s(b6)
	c2 = base.B2i32(4294967269 < uint32(Z&-33-91))
	if 4294967269 < uint32(Z&-33-91) {
		a2 = c2
		goto k
	}
	b7 = base.B2i32(4294967285 < uint32(Z-58))
	if 4294967285 < uint32(Z-58) {
		a2 = b7
		goto k
	}
	c3 = 95
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(c3)
	a2 = b7
k:
	a3 = a1 + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if a4 != 0 {
		a1 = a3
		b6 = a4
		goto at
	}
	b8 = a2
	a5 = a3
	a6 = a4
	goto as
K:
	m.StepsLeft = b - 1
	Fn8527(m, aa, h, x)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		ac = aa
		ad = a7
		ae = a8
		af = h
		ag = P
		ah = W
		ai = X
		aj = aY
		ak = aZ
		al = x
		am = 2
		goto b
	}
	goto L
M:
	if X != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bb != 0 {
		goto au
	}
	cb = ab
	cc = bb
av:
	c9 = *(*int32)(unsafe.Add(a, _consts[50]))
	bf = c9
	cd = cb
	ce = cc
	goto N
au:
	bc = h
	b9 = bb
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = base.I32_extend8_s(b9)
	if 4294967270 <= uint32(ca-123) {
		goto ax
	}
ay:
	bd = bc + 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if be != 0 {
		bc = bd
		b9 = be
		goto aw
	}
	cb = bd
	cc = be
	goto av
ax:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(c8)
	goto ay
O:
	m.StepsLeft = b - 1
	Fn8527(m, bf, h, x)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		ac = bf
		ad = cd
		ae = ce
		af = h
		ag = P
		ah = W
		ai = X
		aj = aY
		ak = aZ
		al = x
		am = 3
		goto b
	}
	goto a
P:
	m.G0 = k + 16
	goto Q
}
func Fn3589(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bB, bC, bD, bE, bF, t, bG, bH, bI, bJ, bK, bL, c, d, n int32
	var aL, aM, aN, bM, bN, bO, bP, bQ, bR, bS, e, bT, bU, aO, af, q int32
	var o, bV, G, bW, aP, aQ, bX, H, bY, aR, bZ, f, b0, ag, b1, b2 int32
	var ah, b3, b4, ai, I, aj, b5, aS, b6, b7, aT, r, p, b8, J, b9 int32
	var ca, aU, cb, z, cc, cd, aV, u, ak, ce, cf, K, cg, L, ch, A int32
	var ci, cj, ck, cl, cm, N, cn, co, cp, cq, O, aW, aX, aY, cr, cs int32
	var ct, cu, cv, cw, cx, aZ, cy, cz, al, a0, a1, a2, a3, a4, cA, P int32
	var cB, a5, Q, a6, R, cC, a7, cD, a8, a9, ba, bb, bc, cE, am, an int32
	var cF, bd, cG, cH, cI, cJ, cK, cL, cM, cN, S, cO, cP, cQ, cR, s int32
	var cS, B, cT, cU, ao, cV, cW, cX, cY, cZ, ap, c0, c1, c2, T, aq int32
	var be, c3, c4, c5, c6, c7, c8, c9, bf, da, db, v, dc, bg, dd, de int32
	var ar, df, dg, dh, di, dj, dk, dl, as, dm, dn, do, bh, dp, w, dq int32
	var dr, U, x, ds, dt, du, at, dv, V, dw, au, dx, bi, av, aw, bj int32
	var dy, C, dz, dA, W, dB, dC, D, dD, dE, dF, ax, dG, bk, X, E int32
	var dH, dI, Y, dJ, dK, dL, bl, ay, az, aA, dM, dN, Z, bm, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, aB, dW, dX, dY, dZ, d0, d1, d2, d3, bn int32
	var aC, d4, d5, d6, d7, d8, bo, d9, ea, bp, bq, eb, ec, ed, ee, ef int32
	var eg, eh, br, ei, ej, aa, ek, aD, bs, el, em, aE, aF, ab, en, bt int32
	var eo, ep, aG, eq, bu, er, es, bv, ac, et, eu, ev, ew, ex, ey, ez int32
	var bw, eA, eB, eC, aH, eD, aI, eE, eF, bx, eG, eH, eI, eJ, eK, by int32
	var eL, eM, eN, eO, eP, bz, eQ, ad, eR, eS, aJ, eT, eU, eV, eW, eX int32
	var eY, ae, eZ, e0, aK, e1, bA, e2, g, h, i, j, k, l, e3, e4 int32
	var e5, e6, e7, e8, y, e9, fa, fb int32
	_ = eU
	F = 0
	bB = m.G1
	if bB == 2 {
		goto o
	}
	c = l0
	d = l1
	n = l2
	aL = F
	aM = F
	aN = F
p:
	bM = m.G1
	if bM == 2 {
		goto q
	}
	e = F
r:
	bT = m.G1
	if bT == 0 {
		goto s
	}
	af = aL
	q = aM
	o = aN
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	G = af
v:
	bW = m.G1
	if bW == 0 {
		goto w
	}
	I = G
	aj = q
x:
	b5 = m.G1
	aS = 0
	if base.B2i32(b5 == aS)|base.B2i32(e == aS) != 0 {
		goto y
	}
	aT = I
z:
	r = aT
	p = aj
b:
	b8 = m.G1
	if b8 != 0 {
		goto A
	}
	J = 0
B:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	z = p
D:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	aV = J
F:
	u = aV
	ak = z
g:
	ce = m.G1
	if ce == 0 {
		goto G
	}
	K = ak
H:
	cg = m.G1
	if cg == 0 {
		goto I
	}
	L = K
J:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
L:
	s = L
M:
	cS = m.G1
	if cS != 0 {
		goto N
	}
	B = base.B2i32(d != 2)
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
Q:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
	w = B
S:
	dq = m.G1
	if dq == 0 {
		goto T
	}
	U = n
	x = u
U:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	at = U
W:
	dv = m.G1
	if dv == 0 {
		goto X
	}
	D = at
Y:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
	ax = w
aa:
	dG = m.G1
	if dG == 0 {
		ay = ax
		az = D
		aA = x
		goto ab
	}
	bk = ax
	X = D
	E = x
ac:
	dH = m.G1
	if dH == 0 {
		goto ad
	}
	Y = bk
ae:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 6) != 0 {
		goto af
	}
	bl = Y
ag:
	ay = bl
	az = X
	aA = E
ab:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto ah
	}
	Z = base.B2i32(c != 18723892)
ai:
	if Z != 0 {
		goto aj
	}
	bm = 1
ak:
	if bm != 0 {
		goto al
	}
am:
	eX = m.G1
	if eX == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
o:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 24
	bF = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bG
	d = bL
	n = bH
	aL = bI
	aM = bJ
	aN = bK
	goto p
a:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = l
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = o
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 24
	m.StepsLeft = b
	return
q:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	e = bS
	goto r
s:
	bU = m.G0
	aO = bU - 16
	m.G0 = aO
	af = 0
	q = base.B2i32(d == 2)
	o = aO
	goto t
u:
	if q != 0 {
		u = af
		ak = q
		goto g
	}
	G = base.B2i32(d == 0)
	goto v
w:
	if G != 0 {
		r = G
		p = q
		goto b
	}
	aP = d & 3
	if aP != 0 {
		r = aP
		p = q
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = base.B2i32(aQ&31 != 12)
	if aQ&31 != 12 {
		r = bX
		p = q
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bY = base.B2i32(H&-2 != 17959312)
	if H&-2 != 17959312 {
		r = bY
		p = H
		goto b
	}
	aR = d + 20
	if H&1 == 0 {
		goto ap
	}
	f = aR
aq:
	if f != 0 {
		goto ar
	}
	ag = 0
as:
	b1 = *(*int32)(unsafe.Add(a, _consts[57]))
	if ag < b1 {
		goto at
	}
	ah = 0
au:
	b3 = base.B2i32(ah != f)
	if ah != f {
		r = f
		p = b3
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f+68)))
	ai = *(*int32)(unsafe.Add(a, uint32(b4&16777215<<4)+uint32(_consts[58])))
	if ai != 0 {
		r = f
		p = ai
		goto b
	}
	I = f
	aj = ai
	goto x
ap:
	bZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = bZ
	goto aq
ar:
	b0 = *(*int32)(unsafe.Add(a, uint32(f+68)))
	ag = b0 & 16777215
	goto as
at:
	b2 = *(*int32)(unsafe.Add(a, uint32(ag<<4)+uint32(_consts[59])))
	ah = b2
	goto au
y:
	m.StepsLeft = b - 1
	b6 = Fn3536(m, I)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		g = c
		h = d
		i = n
		j = I
		k = aj
		l = 0
		goto a
	}
	aT = b6
	goto z
A:
	J = r
	goto B
C:
	m.StepsLeft = b - 1
	ca = Fn3541(m, d)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cb = m.G1
	if cb == aU {
		g = c
		h = d
		i = n
		j = J
		k = p
		l = aU
		goto a
	}
	z = ca
	goto D
E:
	if z == 0 {
		u = J
		ak = z
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(z+68)))
	aV = cd & 16777215
	goto F
G:
	cf = *(*int32)(unsafe.Add(a, _consts[54]))
	K = cf
	goto H
I:
	if K != 0 {
		s = K
		goto M
	}
	L = o + 12
	goto J
K:
	A = 0
	ci = m.G1
	if ci == 2 {
		goto av
	}
	O = L
	aW = A
	aX = A
	aY = A
aw:
	cr = m.G1
	if cr == 2 {
		goto ax
	}
	aZ = A
ay:
	cy = m.G1
	if cy == 0 {
		goto az
	}
	a5 = A
	Q = aW
	a6 = aX
	R = aY
aA:
	cC = m.G1
	if cC == 0 {
		goto aB
	}
	an = a6
aC:
	cF = m.G1
	bd = 0
	if base.B2i32(cF == bd)|base.B2i32(aZ == bd) != 0 {
		goto aD
	}
h:
	cH = m.G1
	if cH == 0 {
		goto aE
	}
i:
	cR = m.G1
	if cR == 1 {
		g = c
		h = d
		i = n
		j = u
		k = L
		l = 2
		goto a
	}
	goto L
av:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 16
	cm = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	co = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cn
	aW = cq
	aX = co
	aY = cp
	goto aw
aF:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(S))) = O
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	goto i
ax:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aZ = cx
	goto ay
az:
	cz = m.G0
	al = cz - 16
	m.G0 = al
	a0 = *(*int32)(unsafe.Add(a, _consts[60]))
	a1 = *(*int32)(unsafe.Add(a, _consts[54]))
	if a1 != 0 {
		P = a1
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = a2
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	if a4 == a3 {
		P = a3
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	P = cA
j:
	cB = *(*int32)(unsafe.Add(a, uint32(a0+44)))
	a5 = base.B2i32(P != cB)
	Q = al
	a6 = P
	R = a0
	goto aA
aB:
	if a5 == 0 {
		goto aG
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[54]))
	if a9 != 0 {
		am = a9
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ba
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	if bc == bb {
		am = bb
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	am = cE
k:
	an = am
	goto aC
aG:
	a7 = R + 48
	cD = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = cD + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	*(*int32)(unsafe.Add(a, uint32(O))) = a8
	goto h
aD:
	m.StepsLeft = b - 1
	Fn9054(m, an, R, O)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aF
	}
	goto h
aE:
	m.G0 = Q + 16
	goto i
N:
	B = d
	goto O
P:
	if B != 0 {
		bk = B
		X = n
		E = u
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967295
	goto Q
R:
	ao = 0
	cV = m.G1
	if cV == 2 {
		goto aH
	}
	T = n
	aq = ao
	be = ao
aI:
	c3 = m.G1
	if c3 == 2 {
		goto aJ
	}
	bf = ao
aK:
	da = m.G1
	if da == 0 {
		goto aL
	}
	v = be
aM:
	dc = m.G1
	bg = 0
	if base.B2i32(dc == bg)|base.B2i32(bf == bg) != 0 {
		goto aN
	}
	ar = aq
aO:
	df = m.G1
	if df == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dp = m.G1
	if dp == 1 {
		g = c
		h = B
		i = n
		j = u
		k = s
		l = 3
		goto a
	}
	w = bh
	goto S
aH:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	T = c0
	aq = c2
	be = c1
	goto aI
aQ:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(as))) = T
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aq
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	bh = 0
	goto l
aJ:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bf = c9
	goto aK
aL:
	m.StepsLeft = b - 1
	db = Fn9825(m, T)
	a = m.M
	b = m.StepsLeft
	v = db + 1
	goto aM
aN:
	m.StepsLeft = b - 1
	dd = Fn4561(m, v)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aQ
	}
	ar = dd
	goto aO
aP:
	if v == 0 {
		goto m
	}
	if v == 0 {
		goto m
	}
	base.MemoryCopy(m, ar, T, v)
m:
	bh = ar
	goto l
T:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	dr = *(*int32)(unsafe.Add(a, _consts[55]))
	U = dr
	x = o + 8
	goto U
V:
	m.StepsLeft = b - 1
	dt = Fn7444(m, U, x, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = c
		h = w
		i = U
		j = x
		k = s
		l = 4
		goto a
	}
	at = dt
	goto W
X:
	if at != 0 {
		goto aR
	}
aS:
	dC = *(*int32)(unsafe.Add(a, _consts[55]))
	D = dC
	goto Y
aR:
	V = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dw = m.G0
	au = dw - 16
	m.G0 = au
	if V == 0 {
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, _consts[60]))
	if dx != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn9834(m, V)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = au + 16
	goto aS
aT:
	bi = *(*int32)(unsafe.Add(a, _consts[54]))
	if bi == 0 {
		goto aU
	}
	C = bi
aV:
	if C == 0 {
		W = C
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, _consts[61]))
	if dz != 0 {
		W = C
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(C+328)))
	m.StepsLeft = b - 1
	Fn4507(m, dA, V)
	a = m.M
	b = m.StepsLeft
	goto d
c:
	m.StepsLeft = b - 1
	dB = Fn4417(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, dB, V)
	a = m.M
	b = m.StepsLeft
	goto d
aU:
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = av
	aw = 0
	if av == aw {
		W = aw
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if bj == 0 {
		W = aw
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	C = dy
	goto aV
Z:
	m.StepsLeft = b - 1
	dE = Fn7436(m, D, w, 2147483647)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		g = c
		h = w
		i = D
		j = x
		k = s
		l = 5
		goto a
	}
	ax = dE
	goto aa
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	dI = *(*int32)(unsafe.Add(a, _consts[55]))
	Y = dI
	goto ae
af:
	m.StepsLeft = b - 1
	dK = Fn7441(m, Y, X, E)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		g = c
		h = Y
		i = X
		j = E
		k = s
		l = 6
		goto a
	}
	bl = dK
	goto ag
ah:
	Z = c
	goto ai
aj:
	bm = dM
	goto ak
al:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(e == 7) != 0 {
		goto aW
	}
	ad = ay
aX:
	eR = m.G1
	if eR == 0 {
		goto aY
	}
	aJ = Z
aZ:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 8) != 0 {
		goto a0
	}
a1:
	eW = m.G1
	if eW == 0 {
		goto a2
	}
a3:
	goto am
aW:
	dP = m.G1
	if dP == 2 {
		goto a4
	}
	aB = 0
a5:
	dW = m.G1
	dX = m.G1
	if dX == 2 {
		goto a6
	}
	bn = 0
a7:
	if base.B2i32(dW == 0)|base.B2i32(bn == 0) != 0 {
		goto a8
	}
	aI = aB
a9:
	eE = m.G1
	if eE == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eQ = m.G1
	if eQ == 1 {
		g = Z
		h = ay
		i = az
		j = aA
		k = s
		l = 7
		goto a
	}
	ad = bz
	goto aX
a4:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	aB = dV
	goto a5
bb:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	by = 4
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + by
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = aB
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + by
	bz = 0
	goto n
a6:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bn = d3
	goto a7
a8:
	aC = 0
	d4 = m.G1
	if d4 == 2 {
		goto bc
	}
	bp = aC
	bq = aC
bd:
	eb = m.G1
	if eb == 2 {
		goto be
	}
	br = aC
bf:
	ei = m.G1
	if ei == 0 {
		goto bg
	}
	aa = bq
bh:
	ek = m.G1
	if ek == 0 {
		goto bi
	}
	aF = bp
	ab = aa
bj:
	en = m.G1
	bt = 0
	if base.B2i32(en == bt)|base.B2i32(br == bt) != 0 {
		goto bk
	}
	aG = aF
bl:
	eq = m.G1
	if eq == 0 {
		goto bm
	}
	bv = ab
bn:
	ac = bv
e:
	et = m.G1
	if et == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eD = m.G1
	if eD == 1 {
		goto bb
	}
	aI = aH
	goto a9
bc:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 8
	d8 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	ea = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bp = ea
	bq = d9
	goto bd
bp:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ab
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aF
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 8
	aH = 0
	goto f
be:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	br = eh
	goto bf
bg:
	ej = *(*int32)(unsafe.Add(a, _consts[56]))
	aa = ej
	goto bh
bi:
	if aa != 0 {
		ac = aa
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, _consts[62]))
	if !(0 <= aD) {
		aF = aD
		ab = 0
		goto bj
	}
	bs = aD & 16777215
	el = *(*int32)(unsafe.Add(a, _consts[57]))
	if bs < el {
		goto bq
	}
	aE = 0
br:
	*(*int32)(unsafe.Add(a, _consts[56])) = aE
	aH = aE
	goto f
bq:
	em = *(*int32)(unsafe.Add(a, uint32(bs<<4)+uint32(_consts[59])))
	aE = em
	goto br
bk:
	m.StepsLeft = b - 1
	eo = Fn3583(m)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto bp
	}
	aG = eo
	goto bl
bm:
	if aG < 0 {
		ac = ab
		goto e
	}
	bu = aG & 16777215
	er = *(*int32)(unsafe.Add(a, _consts[57]))
	if er <= bu {
		ac = 0
		goto e
	}
	es = *(*int32)(unsafe.Add(a, uint32(bu<<4)+uint32(_consts[59])))
	bv = es
	goto bn
bo:
	aH = ac
	goto f
ba:
	if aI == 0 {
		goto bs
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aI+68)))
	bx = eF & 16777215
bt:
	bz = bx
	goto n
bs:
	bx = 0
	goto bt
aY:
	eS = *(*int32)(unsafe.Add(a, _consts[55]))
	aJ = eS
	goto aZ
a0:
	m.StepsLeft = b - 1
	eU = Fn7441(m, aJ, 16847617, ad)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		g = aJ
		h = ad
		i = az
		j = aA
		k = s
		l = 8
		goto a
	}
	goto a1
a2:
	*(*int32)(unsafe.Add(a, _consts[63])) = ad
	goto a3
an:
	eY = *(*int32)(unsafe.Add(a, _consts[54]))
	if eY == 0 {
		goto bu
	}
bv:
	m.G0 = o + 16
	goto ao
bu:
	ae = *(*int32)(unsafe.Add(a, _consts[60]))
	eZ = *(*int32)(unsafe.Add(a, uint32(ae+184)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ae+44)))
	if eZ == e0 {
	}
	aK = ae + 48
	e1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	bA = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = bA
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bA
	e2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if e2 == 0 {
		goto bw
	}
bx:
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(ae+44))) = 0
	goto bx
}
func Fn4134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, be, bf, bg, bh, bi, ax, bj, bk, P, Q, bl, bm, bn, bo, bp int32
	var bq, br, bs, ay, bt, bu, bv, bw, bx, r, by, bz, bA, bB, s, g int32
	var az, aA, bC, bD, bE, bF, bG, bH, bI, k, bJ, bK, t, h, R, bL int32
	var aB, bM, bN, S, bO, aC, bP, bQ, T, l, U, bR, bS, aD, aE, u int32
	var V, bT, bU, aF, bV, bW, W, v, bX, aG, n, aH, w, bY, aI, o int32
	var bZ, aJ, x, y, b0, b1, aK, b2, z, b3, b4, A, b5, b6, b7, b8 int32
	var b9, ca, e, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, aL, aM int32
	var X, aN, aO, aP, aQ, Y, aR, aS, Z, cm, cn, co, cp, cq, cr, cs int32
	var B, ct, cu, aa, ab, aT, aU, ac, cv, ad, ae, cw, cx, af, cy, aV int32
	var C, D, cz, ag, cA, aW, p, E, aX, cB, cC, aY, cD, c, ah, q int32
	var i, ai, aj, ak, al, cE, aZ, F, cF, cG, cH, cI, cJ, am, cK, cL int32
	var cM, j, a0, a1, cN, cO, cP, cQ, cR, cS, cT, a2, cU, cV, cW, a3 int32
	var cX, an, ao, a4, cY, cZ, ap, c0, a5, a6, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, aq, da, db, dc, dd, de, df, a7, dg, G, H, dh, di int32
	var dj, dk, I, J, dl, a8, dm, a9, ba, dn, do, dp, ar, as, at, au int32
	var av, dq, dr, ds, dt, du, dv, f, dw, dx, dy, dz, dA, bb, bc, dB int32
	var dC, aw, dD, dE, dF, K, L, N, dG, dH, dI, dJ, dK, dL, O, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, bd, dX, dY, dZ int32
	_ = c1
	d = 0
	be = m.G1
	if be == 2 {
		goto j
	}
	P = l0
	Q = l1
k:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto l
	}
	ay = 0
m:
	if base.B2i32(bl == 0)|base.B2i32(ay == 0) != 0 {
		goto n
	}
o:
	dQ = m.G1
	if dQ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(ax)))
	bk = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	P = bj
	Q = bk
	goto k
q:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = P
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = Q
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	m.StepsLeft = b
	return 0
l:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ay = bs
	goto m
n:
	bt = m.G1
	if bt == 2 {
		goto r
	}
	s = P
	g = Q
	az = d
	aA = d
s:
	bC = m.G1
	if bC == 2 {
		goto t
	}
	k = d
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	h = az
	R = aA
w:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)|base.B2i32(k == aB) != 0 {
		goto x
	}
	S = s
y:
	bO = m.G1
	if bO|S == 0 {
		goto z
	}
	x = S
	y = g
A:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
	z = x
C:
	b3 = m.G1
	if b3 == 0 {
		goto D
	}
	A = y
E:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
G:
	dA = m.G1
	if dA == 0 {
		goto H
	}
	bb = z
	bc = A
I:
	dB = m.G1
	if dB == 0 {
		goto J
	}
	aw = bb
K:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
M:
	dF = m.G1
	if dF == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = by
	g = bB
	az = bz
	aA = bA
	goto s
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = N
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(O))) = K
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = R
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	dP = m.G1
	if dP == 1 {
		goto q
	}
	goto o
t:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	k = bI
	goto u
v:
	bK = m.G0
	t = bK - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 10
	h = t
	R = t + 12
	goto w
x:
	m.StepsLeft = b - 1
	bM = Fn4106(m, s, g, R)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		K = s
		L = g
		N = 0
		goto a
	}
	S = bM
	goto y
z:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bP = base.B2i32(aC != 10)
	if aC != 10 {
		bb = bP
		bc = g
		goto I
	}
	bQ = m.G0
	T = bQ - 16
	m.G0 = T
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l
	U = 2
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	bS = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aD = bR + bS<<(uint(U)%32)
	aE = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if uint32(aE) < uint32(aD) {
		goto O
	}
P:
	n = 0
c:
	if n != 0 {
		goto Q
	}
	aH = l + 76
R:
	w = *(*int32)(unsafe.Add(a, uint32(aH)))
	if w == 0 {
		o = U
		goto f
	}
	if w&3 != 0 {
		o = U
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if bY&31 != 1 {
		goto S
	}
	aI = w
T:
	o = aI
f:
	m.G0 = T + 16
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	bZ = base.B2i32(o != 2)
	if o != 2 {
		goto U
	}
	aJ = g
V:
	x = bZ
	y = aJ
	goto A
O:
	u = aE
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(u+16)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bT&128 != 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(u+8)))
	aF = 4
	bV = *(*int32)(unsafe.Add(a, uint32(bU+aF)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+84))))
	switch bW&31 - aF {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
d:
	aG = u + 28
	if uint32(aG) < uint32(aD) {
		u = aG
		goto W
	}
	goto P
Y:
	W = V - 12
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	if v == 0 {
		goto g
	}
	if v&3 != 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if bX&31 == 26 {
		goto d
	}
	n = W
	goto c
X:
	n = V - 12
	goto c
g:
	if v&1 == 0 {
		n = W
		goto c
	}
	goto d
Q:
	aH = n
	goto R
S:
	aI = 2
	goto T
U:
	aJ = h + 8
	goto V
B:
	m.StepsLeft = b - 1
	b1 = Fn4107(m, x, y)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b2 = m.G1
	if b2 == aK {
		K = x
		L = y
		N = aK
		goto a
	}
	z = b1
	goto C
D:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	A = b4
	goto E
F:
	b6 = m.G1
	if b6 == 2 {
		goto Z
	}
	aL = d
	aM = d
	X = z
	aN = d
	aO = d
	aP = d
	aQ = d
	Y = d
	aR = d
	aS = d
	Z = A
aa:
	cm = m.G1
	if cm == 2 {
		goto ab
	}
	B = d
ac:
	ct = m.G1
	if ct == 0 {
		goto ad
	}
	c = aL
	ah = aM
	q = aN
	i = aO
	ai = aP
	aj = aQ
	ak = aR
	al = aS
ae:
	cE = m.G1
	aZ = 0
	if base.B2i32(cE == aZ)|base.B2i32(B == aZ) != 0 {
		goto af
	}
ag:
	de = m.G1
	if de == 0 {
		goto ah
	}
	G = aj
	H = Y
ai:
	dh = m.G1
	if dh == 0 {
		goto aj
	}
	I = c
	J = q
ak:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(B == 1) != 0 {
		goto al
	}
am:
	a9 = I
	ba = J
an:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(B == 2) != 0 {
		goto ao
	}
ap:
	dp = m.G1
	if dp == 0 {
		goto aq
	}
ar:
	dz = m.G1
	if dz == 1 {
		K = z
		L = A
		N = 2
		goto a
	}
	goto G
Z:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 44
	ca = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aL = cd
	aM = cl
	X = cb
	aN = ce
	aO = cf
	aP = cg
	aQ = ch
	Y = ci
	aR = cj
	aS = ck
	Z = cc
	goto aa
e:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = av
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ah
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 44
	goto ar
ab:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	B = cs
	goto ac
ad:
	cu = m.G0
	aa = cu - 48
	m.G0 = aa
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ab
	aT = ab + 8
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	ac = *(*int32)(unsafe.Add(a, uint32(aU+16)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cv&2 == 0 {
		goto as
	}
	aV = ac
at:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(aV-8)))
	if D == C {
		p = C
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	switch int32(uint32(cz)>>12)&31 - 2 {
	case 0:
		goto au
	default:
		p = C
	case 4:
		goto av
	}
b:
	E = p
aw:
	aX = 12
	cB = *(*int32)(unsafe.Add(a, uint32(E+aX)))
	cC = *(*int32)(unsafe.Add(a, uint32(aU+aX)))
	aY = E + 16
	cD = *(*int32)(unsafe.Add(a, uint32(aY)))
	c = aa
	ah = cD
	q = E
	i = ab
	ai = cC
	aj = aY
	ak = aT
	al = cB
	goto ae
as:
	ad = ac
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad-8)))
	if ae != 0 {
		goto ay
	}
az:
	cx = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	af = cx & -4
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cy&2 == 0 {
		ad = af
		goto ax
	}
	aV = af
	goto at
ay:
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cw&126976 == 24576 {
		p = ae
		goto b
	}
	goto az
au:
	ag = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ag == 0 {
		p = C
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cA&126976 == 24576 {
		goto aA
	}
	aW = 0
aB:
	p = aW
	goto b
av:
	E = D
	goto aw
aA:
	aW = ag
	goto aB
af:
	F = 0
	cF = m.G1
	if cF == 2 {
		goto aC
	}
	j = i
	a0 = F
	a1 = F
aD:
	cN = m.G1
	if cN == 2 {
		goto aE
	}
	a2 = F
aF:
	cU = m.G1
	if cU == 0 {
		goto aG
	}
	an = a0
	ao = a1
	a4 = F
aH:
	cY = m.G1
	if cY == 0 {
		goto aI
	}
	ap = j
aJ:
	c0 = m.G1
	a5 = 0
	if base.B2i32(c0 == a5)|base.B2i32(a2 == a5) != 0 {
		goto aK
	}
h:
	c3 = m.G1
	if c3 == 0 {
		goto aL
	}
i:
	dd = m.G1
	if dd == 1 {
		ar = c
		as = q
		at = aj
		au = Y
		av = 0
		goto e
	}
	goto ag
aC:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 12
	cJ = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	cL = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(am)+8))
	j = cK
	a0 = cM
	a1 = cL
	goto aD
aM:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = a6
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = an
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	goto i
aE:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a2 = cT
	goto aF
aG:
	cV = *(*int32)(unsafe.Add(a, uint32(j+16)))
	cW = *(*int32)(unsafe.Add(a, uint32(j+20)))
	a3 = j + 8
	cX = *(*int32)(unsafe.Add(a, uint32(a3)))
	an = cX
	ao = a3
	a4 = base.B2i32(cV&(cW^-1) == 0)
	goto aH
aI:
	if a4 != 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(j+28)))
	ap = cZ
	goto aJ
aK:
	a6 = 0
	m.StepsLeft = b - 1
	c1 = Fn7982(m, ap, a6)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aM
	}
	goto h
aL:
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 28
	goto i
ah:
	df = *(*int32)(unsafe.Add(a, uint32(i+28)))
	a7 = *(*int32)(unsafe.Add(a, uint32(df+12)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(a7+20))))
	G = a7
	H = base.B2i32(dg&64 == 0)
	goto ai
aj:
	if H != 0 {
		a9 = c
		ba = q
		goto an
	}
	di = *(*int32)(unsafe.Add(a, uint32(q+8)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	dk = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dk
	I = c + 4
	J = G + 16
	goto ak
al:
	m.StepsLeft = b - 1
	Fn9069(m, I, J, 0)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dm = m.G1
	if dm == a8 {
		ar = I
		as = J
		at = G
		au = H
		av = a8
		goto e
	}
	goto am
ao:
	m.StepsLeft = b - 1
	Fn4104(m, i, 6, X, Z)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		ar = a9
		as = ba
		at = G
		au = H
		av = 2
		goto e
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dC = *(*int32)(unsafe.Add(a, _consts[26]))
	aw = dC
	goto K
L:
	m.StepsLeft = b - 1
	Fn3962(m, aw, 16800444, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		K = aw
		L = bc
		N = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4157(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bV, bW, bX, bY, bZ, D, b0, b1, b2, b3, b4, d, c, aP, r int32
	var s, b5, b6, b7, b8, b9, ca, cb, e, cc, z, cd, ce, cf, E, cg int32
	var aQ, ch, aR, t, ci, cj, ck, cl, cm, u, cn, co, cp, cq, cr, cs int32
	var ct, v, aS, aT, aU, aV, aW, aX, cu, cv, cw, cx, cy, cz, cA, aY int32
	var cB, cC, aZ, cD, a0, U, am, an, ao, ap, aq, cE, a1, cF, cG, F int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, w, cQ, cR, cS, a2, cT, g int32
	var cU, a3, G, V, cV, x, cW, ar, cX, cY, cZ, c0, c1, a4, c2, c3 int32
	var A, a5, c4, c5, c6, c7, c8, c9, da, as, db, a6, W, a7, dc, X int32
	var dd, a8, de, df, at, dg, H, a9, dh, di, au, dj, dk, ba, dl, bb int32
	var dm, bc, bd, be, dn, do, dp, dq, dr, ds, bf, dt, du, dv, av, bg int32
	var dw, o, dx, dy, dz, B, h, dA, dB, dC, I, f, p, J, dD, dE int32
	var aw, ax, dF, dG, K, dH, dI, dJ, dK, dL, dM, dN, dO, Y, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, bh, dX, dY, dZ, d0, d1, d2, d3, bi, d4 int32
	var d5, d6, d7, d8, bj, d9, bk, ea, Z, eb, ec, ed, ee, ef, C, bl int32
	var bm, aa, y, ay, bn, ab, az, aA, aB, eg, eh, L, N, O, P, ei int32
	var ej, ek, el, em, en, aC, eo, ep, eq, bo, bp, bq, er, es, et, eu int32
	var ev, ew, ex, br, ey, ez, bs, eA, eB, aD, aE, Q, eC, aF, eD, bt int32
	var R, eE, eF, eG, eH, eI, ac, eJ, eK, eL, eM, ad, bu, bv, bw, eN int32
	var eO, eP, eQ, eR, eS, eT, bx, eU, eV, aG, by, bz, bA, bB, bC, eW int32
	var ae, eX, bD, af, bE, ag, eY, bF, eZ, bG, bH, bI, bJ, bK, e0, aH int32
	var aI, e1, bL, e2, e3, e4, e5, e6, e7, e8, e9, ah, fa, fb, fc, fd int32
	var fe, bM, bN, ff, fg, aJ, aK, bO, fh, aL, bP, bQ, fi, bR, fj, fk int32
	var aM, bS, bT, fl, ai, fm, fn, aN, fo, bU, fp, fq, fr, fs, ft, fu int32
	var fv, aO, fw, fx, fy, fz, fA, S, aj, ak, al, fB, fC, fD, i, j int32
	var k, l, n, fE, fF, fG, fH, fI, fJ, T, fK, fL, fM int32
	q = 0
	bV = m.G1
	if bV == 2 {
		goto q
	}
	d = l0
	c = l1
	aP = q
	r = q
	s = q
r:
	b5 = m.G1
	if b5 == 2 {
		goto s
	}
	e = q
t:
	cc = m.G1
	if cc != 0 {
		goto u
	}
	z = base.B2i32(c == 0)
v:
	cd = m.G1
	if cd == 0 {
		goto w
	}
	E = z
x:
	cg = m.G1
	if E != 0 {
		goto y
	}
	aQ = 1
z:
	if aQ != 0 {
		goto A
	}
	ab = c
	az = E
	aA = r
	aB = s
B:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 7) != 0 {
		goto C
	}
D:
	L = ab
	N = az
	O = aA
	P = aB
b:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 8) != 0 {
		goto E
	}
F:
	fA = m.G1
	if fA == 0 {
		goto G
	}
	S = L
	aj = N
	ak = O
	al = P
c:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(e == 9) != 0 {
		goto H
	}
I:
	fD = m.G1
	if fD == 0 {
		goto J
	}
	m.StepsLeft = b
	return
q:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 20
	bZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = b0
	c = b4
	aP = b1
	r = b2
	s = b3
	goto r
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = n
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = d
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = l
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 20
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
	e = cb
	goto t
u:
	z = aP
	goto v
w:
	if z != 0 {
		S = c
		aj = z
		ak = r
		al = s
		goto c
	}
	if c&3 != 0 {
		S = c
		aj = z
		ak = r
		al = s
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if ce&31 != 3 {
		S = c
		aj = z
		ak = r
		al = s
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	E = base.B2i32(cf&1 == 0)
	goto x
y:
	aQ = cg
	goto z
A:
	ch = m.G1
	aR = 0
	if base.B2i32(ch == aR)|base.B2i32(e == aR) != 0 {
		goto K
	}
	g = E
L:
	cU = m.G1
	if cU == 0 {
		goto M
	}
	G = r
	V = s
N:
	cV = m.G1
	if cV == 0 {
		goto O
	}
	x = V
P:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	o = G
R:
	dx = m.G1
	if dx == 0 {
		goto S
	}
T:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 2) != 0 {
		goto U
	}
V:
	B = o
	h = x
d:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 3) != 0 {
		goto W
	}
X:
	dC = m.G1
	if dC == 0 {
		goto Y
	}
	f = c
	p = g
	J = B
Z:
	dD = m.G1
	if dD == 0 {
		goto aa
	}
	ax = J
ab:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 4) != 0 {
		goto ac
	}
ad:
	K = ax
e:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
	bk = K
af:
	ea = m.G1
	if ea == 0 {
		goto ag
	}
	Z = bk
ah:
	eb = m.G1
	if eb == 0 {
		goto ai
	}
aj:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 6) != 0 {
		goto ak
	}
f:
	ee = m.G1
	if ee == 0 {
		goto al
	}
	ab = f
	az = p
	aA = Z
	aB = h
	goto B
K:
	t = 0
	ci = m.G1
	if ci == 2 {
		goto am
	}
	v = d
	aS = t
	aT = t
	aU = t
	aV = t
	aW = t
	aX = t
an:
	cu = m.G1
	if cu == 2 {
		goto ao
	}
	aY = t
ap:
	cB = m.G1
	if cB == 0 {
		goto aq
	}
	U = aS
	am = aT
	an = aU
	ao = aV
	ap = aW
	aq = aX
ar:
	cE = m.G1
	a1 = 0
	if base.B2i32(cE == a1)|base.B2i32(aY == a1) != 0 {
		goto as
	}
	F = U
at:
	cH = m.G1
	if cH == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = m.G1
	if cT == 1 {
		i = c
		j = E
		k = r
		l = s
		n = 0
		goto a
	}
	g = a2
	goto L
am:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 28
	cm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+24))
	v = cn
	aS = co
	aT = ct
	aU = cp
	aV = cq
	aW = cr
	aX = cs
	goto an
av:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = am
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 28
	a2 = 0
	goto h
ao:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aY = cA
	goto ap
aq:
	cC = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	cD = *(*int32)(unsafe.Add(a, uint32(v+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	U = a0 & 2097152
	am = a0 & 524288
	an = cC
	ao = aZ & 7
	ap = int32(uint32(aZ)>>3) & 1
	aq = cD
	goto ar
as:
	m.StepsLeft = b - 1
	cF = Fn8559(m, an, ao, ap, aq, am, U)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto av
	}
	F = cF
	goto at
au:
	cI = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cI != 2 {
		goto aw
	}
ax:
	a2 = F
	goto h
aw:
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 2
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ & -1048577
	goto ax
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	G = a3
	V = base.B2i32(a3 == 2)
	goto N
O:
	if V != 0 {
		B = G
		h = V
		goto d
	}
	x = g + 4
	goto P
Q:
	ar = 0
	cX = m.G1
	if cX == 2 {
		goto ay
	}
	A = G
	a5 = ar
az:
	c4 = m.G1
	if c4 == 2 {
		goto aA
	}
	as = ar
aB:
	db = m.G1
	if db == 0 {
		goto aC
	}
	W = a5
	a7 = ar
aD:
	dc = m.G1
	if dc == 0 {
		goto aE
	}
	X = W
aF:
	dd = m.G1
	a8 = 0
	if base.B2i32(dd == a8)|base.B2i32(as == a8) != 0 {
		goto aG
	}
	at = A
aH:
	dg = m.G1
	if dg == 0 {
		goto aI
	}
	H = at
	a9 = X
aJ:
	dh = m.G1
	if dh == 0 {
		goto aK
	}
	au = a9
aL:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(as == 1) != 0 {
		goto aM
	}
	bb = H
aN:
	dm = m.G1
	if dm == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = 1
	dw = m.G1
	if dw == bg {
		i = c
		j = g
		k = G
		l = x
		n = bg
		goto a
	}
	o = av
	goto R
ay:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	c3 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	A = c2
	a5 = c3
	goto az
i:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = be
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bc
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 8
	av = 0
	goto g
aA:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	as = da
	goto aB
aC:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	W = a6
	a7 = a6 & 32768
	goto aD
aE:
	if a7 != 0 {
		H = A
		a9 = W
		goto aJ
	}
	X = int32(uint32(W)>>16) & 15
	goto aF
aG:
	m.StepsLeft = b - 1
	de = Fn4714(m, A, X)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		bc = A
		bd = X
		be = 0
		goto i
	}
	at = de
	goto aH
aI:
	av = at
	goto g
aK:
	di = *(*int32)(unsafe.Add(a, uint32(H+28)))
	au = di
	goto aL
aM:
	m.StepsLeft = b - 1
	dk = Fn4714(m, H, au)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dl = m.G1
	if dl == ba {
		bc = H
		bd = au
		be = ba
		goto i
	}
	bb = dk
	goto aN
aO:
	av = bb
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	if o == 0 {
		B = o
		h = x
		goto d
	}
	if o&3 != 0 {
		B = o
		h = x
		goto d
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn4436(m, g, o)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		i = c
		j = g
		k = o
		l = x
		n = 2
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn4123(m, g, c)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		i = c
		j = g
		k = B
		l = h
		n = 3
		goto a
	}
	goto X
Y:
	I = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if I == 2 {
		L = I
		N = g
		O = B
		P = h
		goto b
	}
	f = I
	p = I & 3
	J = base.B2i32(I == 0)
	goto Z
aa:
	if J != 0 {
		K = J
		goto e
	}
	if p != 0 {
		K = J
		goto e
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aw = dE & 8
	if aw != 0 {
		K = aw
		goto e
	}
	ax = aw
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn8400(m, f)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		i = f
		j = p
		k = ax
		l = h
		n = 4
		goto a
	}
	goto ad
ae:
	dI = m.G1
	if dI == 2 {
		goto aP
	}
	Y = f
aQ:
	dP = m.G1
	dQ = m.G1
	if dQ == 2 {
		goto aR
	}
	bh = 0
aS:
	if base.B2i32(dP == 0)|base.B2i32(bh == 0) != 0 {
		goto aT
	}
aU:
	dY = m.G1
	if dY == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d9 = m.G1
	if d9 == 1 {
		i = f
		j = p
		k = K
		l = h
		n = 5
		goto a
	}
	bk = bj
	goto af
aP:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	Y = dO
	goto aQ
aW:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bi = 4
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + bi
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = Y
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + bi
	bj = 0
	goto j
aR:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bh = dW
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn6599(m, Y)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto aW
	}
	goto aU
aV:
	bj = Y
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = f
	Z = base.B2i32(f == 0)
	goto ah
ai:
	if Z != 0 {
		goto f
	}
	if p != 0 {
		goto f
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4436(m, d, f)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		i = f
		j = p
		k = Z
		l = h
		n = 6
		goto a
	}
	goto f
al:
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ef
	bl = p
	bm = h
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = C | 1048576
	if aa == C {
		L = C
		N = bl
		O = aa
		P = bm
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = base.B2i32(y == C)
	if y == C {
		goto aY
	}
	bn = y
aZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if ay == 0 {
		C = y
		bl = y
		bm = ay
		goto aX
	}
	L = y
	N = y
	O = aa
	P = ay
	goto b
aY:
	bn = aa
	goto aZ
C:
	m.StepsLeft = b - 1
	Fn4123(m, d, ab)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		i = ab
		j = az
		k = aA
		l = aB
		n = 7
		goto a
	}
	goto D
E:
	ej = m.G1
	if ej == 2 {
		goto a0
	}
	bo = 0
	bp = q
	bq = q
a1:
	er = m.G1
	if er == 2 {
		goto a2
	}
	br = q
a3:
	ey = m.G1
	if ey == 0 {
		goto a4
	}
	aD = bo
	aE = bp
	Q = bq
a5:
	eC = m.G1
	if eC == 0 {
		goto a6
	}
	aF = aE
a7:
	eD = m.G1
	bt = 0
	if base.B2i32(eD == bt)|base.B2i32(br == bt) != 0 {
		goto a8
	}
k:
	fe = m.G1
	if fe == 0 {
		goto a9
	}
l:
	fz = m.G1
	if fz == 1 {
		i = L
		j = N
		k = O
		l = P
		n = 8
		goto a
	}
	goto F
a0:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 12
	en = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(aC)))
	ep = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	bo = eo
	bp = ep
	bq = eq
	goto a1
ba:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = 0
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aD
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = Q
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 12
	goto l
a2:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	br = ex
	goto a3
a4:
	ez = m.G0
	bs = ez - 16
	m.G0 = bs
	eA = *(*int32)(unsafe.Add(a, _consts[54]))
	eB = *(*int32)(unsafe.Add(a, _consts[60]))
	aD = eB
	aE = eA
	Q = bs
	goto a5
a6:
	if aE != 0 {
		goto k
	}
	aF = Q + 12
	goto a7
a8:
	R = 0
	eE = m.G1
	if eE == 2 {
		goto bb
	}
	ad = aF
	bu = R
	bv = R
	bw = R
bc:
	eN = m.G1
	if eN == 2 {
		goto bd
	}
	bx = R
be:
	eU = m.G1
	if eU == 0 {
		goto bf
	}
	bD = R
	af = bu
	bE = bv
	ag = bw
bg:
	eY = m.G1
	if eY == 0 {
		goto bh
	}
	aI = bE
bi:
	e1 = m.G1
	bL = 0
	if base.B2i32(e1 == bL)|base.B2i32(bx == bL) != 0 {
		goto bj
	}
m:
	e3 = m.G1
	if e3 == 0 {
		goto bk
	}
n:
	fd = m.G1
	if fd == 1 {
		goto ba
	}
	goto k
bb:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 16
	eI = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	eK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = eJ
	bu = eM
	bv = eK
	bw = eL
	goto bc
bl:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	goto n
bd:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	bx = eT
	goto be
bf:
	eV = m.G0
	aG = eV - 16
	m.G0 = aG
	by = *(*int32)(unsafe.Add(a, _consts[60]))
	bz = *(*int32)(unsafe.Add(a, _consts[54]))
	if bz != 0 {
		ae = bz
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bA
	bB = 0
	bC = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	if bC == bB {
		ae = bB
		goto o
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	ae = eW
o:
	eX = *(*int32)(unsafe.Add(a, uint32(by+44)))
	bD = base.B2i32(ae != eX)
	af = aG
	bE = ae
	ag = by
	goto bg
bh:
	if bD == 0 {
		goto bm
	}
	bH = *(*int32)(unsafe.Add(a, _consts[54]))
	if bH != 0 {
		aH = bH
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bI
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(bI+28)))
	if bK == bJ {
		aH = bJ
		goto p
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	aH = e0
p:
	aI = aH
	goto bi
bm:
	bF = ag + 48
	eZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	*(*int32)(unsafe.Add(a, uint32(ad))) = bG
	goto m
bj:
	m.StepsLeft = b - 1
	Fn9054(m, aI, ag, ad)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto bl
	}
	goto m
bk:
	m.G0 = af + 16
	goto n
a9:
	bM = *(*int32)(unsafe.Add(a, uint32(aD+716)))
	bN = bM + 20
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bM+16))))
	if ff&1 == 0 {
		goto bn
	}
	aJ = bN
bo:
	aK = aJ + 4
	bO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bO != 0 {
		goto bp
	}
bq:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = bT
	fl = *(*int32)(unsafe.Add(a, _consts[54]))
	if fl == bT {
		goto br
	}
bs:
	m.G0 = Q + 16
	goto l
bn:
	fg = *(*int32)(unsafe.Add(a, uint32(bN)))
	aJ = fg
	goto bo
bp:
	fh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = fh
	bP = 0
	bQ = bO
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aL)))
	bR = fi + 4
	fj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if fj != 10 {
		goto bu
	}
	aM = bQ
bv:
	bS = bP + 1
	if uint32(bS) < uint32(aM) {
		aL = aL + 4
		bP = bS
		bQ = aM
		goto bt
	}
	goto bq
bu:
	*(*int32)(unsafe.Add(a, uint32(bR))) = 10
	fk = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = fk
	goto bv
br:
	ai = *(*int32)(unsafe.Add(a, _consts[60]))
	fm = *(*int32)(unsafe.Add(a, uint32(ai+184)))
	fn = *(*int32)(unsafe.Add(a, uint32(ai+44)))
	if fm == fn {
	}
	aN = ai + 48
	fo = *(*int32)(unsafe.Add(a, uint32(aN)))
	bU = fo - 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bU
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = bU
	fp = *(*int32)(unsafe.Add(a, uint32(aN)))
	if fp == 0 {
		goto bw
	}
bx:
	goto bs
bw:
	*(*int32)(unsafe.Add(a, uint32(ai+44))) = 0
	goto bx
G:
	m.StepsLeft = b
	return
H:
	m.StepsLeft = b - 1
	Fn3965(m, S, 3)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		i = S
		j = aj
		k = ak
		l = al
		n = 9
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4178(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cy, cz, cA, cB, cC, A, cD, cE, cF, cG, cH, cI, cJ, c, bp int32
	var Y, u, bq, v, w, cK, cL, cM, cN, cO, cP, cQ, f, cR, cS, br int32
	var Z, d, cT, bs, aA, aB, I, aa, cU, bt, aC, cV, bu, cW, cX, ab int32
	var cY, cZ, c0, c1, c2, ac, c3, c4, c5, c6, x, F, J, bv, c7, c8 int32
	var c9, da, db, dc, dd, aD, de, G, df, dg, bw, bx, by, ad, ae, dh int32
	var aE, bz, di, bA, dj, dk, dl, bB, dm, bC, af, ag, dn, do, aF, dp int32
	var bD, dq, dr, bE, bF, bG, bH, ds, dt, du, dv, dw, dx, ah, dy, dz int32
	var dA, bI, bJ, dB, q, dC, bK, dD, dE, bL, aG, bM, dF, bN, aH, aI int32
	var aJ, g, h, aK, s, dG, dH, aL, ai, dI, dJ, dK, bO, dL, aM, bP int32
	var aN, bQ, aj, aO, ak, aP, dM, dN, dO, H, K, L, N, O, P, dP int32
	var dQ, dR, aQ, aR, aS, aT, aU, aV, dS, bR, dT, dU, dV, dW, dX, dY int32
	var dZ, bS, d0, d1, d2, d3, d4, d5, d6, bT, d7, d8, aW, d9, bU, bV int32
	var ea, eb, ec, ed, ee, ef, eg, bW, eh, ei, ej, ek, el, em, en, aX int32
	var al, Q, am, aY, aZ, eo, an, ep, a0, R, eq, a1, bX, er, es, a2 int32
	var bY, et, eu, a3, bZ, ev, ew, b0, ao, ex, a4, a5, ap, a6, ey, ez int32
	var eA, t, e, y, S, T, U, eB, b1, b2, eC, a7, b3, eD, b4, eE int32
	var eF, b5, eG, eH, eI, b6, a8, b7, eJ, b8, b9, V, eK, ca, aq, r int32
	var B, C, eL, ar, eM, a9, ba, eN, eO, W, eP, eQ, as, eR, cb, cc int32
	var eS, bb, eT, eU, eV, eW, eX, bc, eY, eZ, e0, X, cd, ce, e1, e2 int32
	var e3, e4, e5, e6, e7, cf, e8, cg, e9, at, au, fa, ch, bd, fb, fc int32
	var D, fd, be, ci, fe, cj, ck, ff, fg, fh, fi, fj, fk, bf, fl, fm int32
	var fn, cl, fo, cm, cn, bg, fp, bh, bi, bj, fq, fr, av, fs, ft, fu int32
	var bk, co, aw, fv, fw, ax, ay, fx, fy, fz, cp, cq, cr, fA, fB, bl int32
	var fC, fD, fE, fF, fG, fH, cs, fI, fJ, az, bm, fK, fL, fM, fN, fO int32
	var fP, fQ, bn, fR, ct, fS, fT, bo, fU, cu, fV, fW, cv, cw, fX, fY int32
	var fZ, f0, f1, f2, cx, f3, f4, f5, f6, f7, i, j, k, l, n, o int32
	var p, f8, f9, ga, gb, gc, gd, E, ge, gf, gg int32
	z = 0
	cy = m.G1
	if cy == 2 {
		goto l
	}
	c = l0
	bp = z
	Y = z
	u = z
	bq = z
	v = z
	w = z
m:
	cK = m.G1
	if cK == 2 {
		goto n
	}
	f = z
o:
	cR = m.G1
	if cR == 0 {
		goto p
	}
	Z = bp
	d = bq
q:
	cT = m.G1
	if cT == 0 {
		goto r
	}
	I = Z
	aa = Y
s:
	cU = m.G1
	if I != 0 {
		goto t
	}
	bt = 1
u:
	aC = 0
	cV = m.G1
	if base.B2i32(cV == aC)|base.B2i32(f == aC) != 0 {
		goto v
	}
	bu = aC
w:
	if bu != 0 {
		goto x
	}
y:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	q = aa
A:
	dC = m.G1
	if dC == 0 {
		goto B
	}
	g = I
	h = u
	aK = v
	s = w
C:
	dG = m.G1
	if dG == 0 {
		goto D
	}
	ai = aK
E:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
G:
	dK = m.G1
	if dK == 0 {
		t = c
		e = g
		y = q
		S = h
		T = ai
		U = s
		goto b
	}
	bO = ai
H:
	dL = m.G1
	if dL == 0 {
		goto I
	}
	aj = c
	aO = q
	ak = h
	aP = bO
J:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	dO = m.G1
	if dO == 0 {
		goto M
	}
	H = aj
	K = g
	L = aO
	N = ak
	O = aP
	P = s
c:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
O:
	dR = m.G1
	if dR == 0 {
		goto P
	}
	aQ = H
	aR = K
	aS = L
	aT = N
	aU = O
	aV = P
Q:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	en = m.G1
	if en == 0 {
		goto T
	}
	aX = aQ
	al = aR
	Q = aS
	am = aT
	aY = aU
	aZ = aV
U:
	eo = m.G1
	if eo == 0 {
		goto V
	}
	ap = aX
	a6 = Q
W:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	eA = m.G1
	if eA == 0 {
		goto Z
	}
	t = ap
	e = al
	y = a6
	S = am
	T = aY
	U = aZ
b:
	eB = m.G1
	if eB == 0 {
		goto aa
	}
	aq = y
	r = S
	B = T
	C = U
ab:
	eL = m.G1
	if eL == 0 {
		goto ac
	}
	ar = aq
ad:
	eM = m.G1
	if eM == 0 {
		goto ae
	}
	ba = ar
af:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
ah:
	W = ba
e:
	eP = m.G1
	if eP == 0 {
		goto ai
	}
	as = t
aj:
	eR = m.G1
	if eR|as == 0 {
		goto ak
	}
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
	cm = e
am:
	cn = as
	bg = cm
an:
	fp = m.G1
	if fp == 0 {
		goto ao
	}
	bh = cn
	bi = bg
	bj = W
ap:
	fq = m.G1
	if fq == 0 {
		goto aq
	}
	av = bh
ar:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(f == 9) != 0 {
		goto as
	}
at:
	fu = m.G1
	if fu == 0 {
		goto au
	}
	bk = av
	co = bi
	aw = bj
av:
	fv = m.G1
	if fv == 0 {
		goto aw
	}
	ax = bk
	ay = co
ax:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
az:
	fz = m.G1
	if fz == 0 {
		goto aA
	}
	cp = ax
	cq = ay
	cr = aw
aB:
	fA = m.G1
	if fA == 0 {
		goto aC
	}
	bl = cp
aD:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(f == 11) != 0 {
		goto aE
	}
aF:
	f7 = m.G1
	if f7 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 28
	cC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	cE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c = cD
	bp = cI
	Y = cJ
	u = cE
	bq = cF
	v = cG
	w = cH
	goto m
a:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = p
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 28
	m.StepsLeft = b
	return 0
n:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	f = cQ
	goto o
p:
	cS = m.G0
	br = cS + -64
	m.G0 = br
	Z = base.B2i32(c == 0)
	d = br
	goto q
r:
	if Z != 0 {
		H = c
		K = Z
		L = Y
		N = u
		O = v
		P = w
		goto c
	}
	bs = c & 3
	if bs != 0 {
		H = c
		K = bs
		L = Y
		N = u
		O = v
		P = w
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = aA & 2048
	if aB != 0 {
		H = c
		K = aA
		L = aB
		N = u
		O = v
		P = w
		goto c
	}
	I = base.B2i32(aA&16415 != 16389)
	aa = aB
	goto s
t:
	bt = cU
	goto u
v:
	bu = bt
	goto w
x:
	m.StepsLeft = b - 1
	Fn7533(m, c)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		i = c
		j = I
		k = aa
		l = u
		n = v
		o = w
		p = 0
		goto a
	}
	goto y
z:
	ab = 0
	cY = m.G1
	if cY == 2 {
		goto aH
	}
	x = c
	F = 17961296
	J = ab
	bv = ab
aI:
	c7 = m.G1
	if c7 == 2 {
		goto aJ
	}
	aD = ab
aK:
	de = m.G1
	if de != 0 {
		goto aL
	}
	G = base.B2i32(x == 0)
aM:
	df = m.G1
	if df == 0 {
		goto aN
	}
	by = ab
	ad = J
	ae = G
aO:
	dh = m.G1
	if dh == 0 {
		goto aP
	}
aQ:
	di = m.G1
	bA = 0
	if base.B2i32(di == bA)|base.B2i32(aD == bA) != 0 {
		goto aR
	}
aS:
	dk = m.G1
	if dk == 0 {
		goto aT
	}
aU:
	dl = m.G1
	if dl == 0 {
		goto aV
	}
	af = ad
	ag = ae
d:
	dn = m.G1
	if dn == 0 {
		goto aW
	}
	aF = F
aX:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(aD == 1) != 0 {
		goto aY
	}
aZ:
	dr = m.G1
	if dr == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = 1
	dB = m.G1
	if dB == bJ {
		i = c
		j = I
		k = aa
		l = u
		n = v
		o = w
		p = bJ
		goto a
	}
	q = bI
	goto A
aH:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 16
	c2 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = c3
	F = c4
	J = c6
	bv = c5
	goto aI
g:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bH
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bF
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	bI = 0
	goto f
aJ:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aD = dd
	goto aK
aL:
	G = bv
	goto aM
aN:
	if G != 0 {
		af = J
		ag = G
		goto d
	}
	if x&3 != 0 {
		af = J
		ag = G
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(x)))
	if dg&31 != 12 {
		af = J
		ag = G
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bx = bw & -2
	by = bx
	ad = bw
	ae = bx
	goto aO
aP:
	aE = by
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == aE {
		goto aU
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aE+52)))
	if bz != 0 {
		aE = bz
		goto a1
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3988(m, ae, F)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		bE = F
		bF = ad
		bG = ae
		bH = 0
		goto g
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bB = x + 20
	if ad&1 != 0 {
		goto a2
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dm
a3:
	bI = bC
	goto f
a2:
	bC = bB
	goto a3
aW:
	do = *(*int32)(unsafe.Add(a, uint32(F)))
	aF = do
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn3989(m, x, aF)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dq = m.G1
	if dq == bD {
		bE = aF
		bF = af
		bG = ag
		bH = bD
		goto g
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	dD = base.B2i32(bK == 0)
	if bK == 0 {
		aQ = c
		aR = dD
		aS = q
		aT = u
		aU = v
		aV = w
		goto Q
	}
	dE = m.G0
	bL = 16
	aG = dE - bL
	m.G0 = aG
	bM = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bM
	dF = *(*int32)(unsafe.Add(a, uint32(bM+28)))
	bN = *(*int32)(unsafe.Add(a, uint32(dF+8)))
	m.G0 = aG + bL
	aH = q + 8
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI != 0 {
		goto a4
	}
	aJ = bN
a5:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ
	g = aI
	h = bN
	aK = aH
	s = aJ
	goto C
a4:
	aJ = aI
	goto a5
D:
	if g != 0 {
		bO = aK
		goto H
	}
	dH = base.B2i32(h == 0)
	if h == 0 {
		t = c
		e = g
		y = q
		S = h
		T = dH
		U = s
		goto b
	}
	aL = h & 3
	if aL != 0 {
		t = c
		e = g
		y = q
		S = h
		T = aL
		U = s
		goto b
	}
	ai = aL
	goto E
F:
	m.StepsLeft = b - 1
	Fn4436(m, c, h)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		i = c
		j = g
		k = q
		l = h
		n = ai
		o = s
		p = 2
		goto a
	}
	goto G
I:
	aM = base.B2i32(g == h)
	if g == h {
		t = c
		e = g
		y = q
		S = h
		T = aM
		U = s
		goto b
	}
	bP = q + 16
	aN = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[11]))
	if aN != 0 {
		aX = c
		al = g
		Q = aN
		am = bQ
		aY = aM
		aZ = s
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	aj = d + 32
	aO = aN
	ak = bQ
	aP = aM
	goto J
K:
	m.StepsLeft = b - 1
	Fn3962(m, ak, 16993223, aj)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = aj
		j = g
		k = aO
		l = ak
		n = aP
		o = s
		p = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn4072(m, H)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		i = H
		j = K
		k = L
		l = N
		n = O
		o = P
		p = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bR = 0
	dT = m.G1
	if dT == 2 {
		goto a6
	}
	bS = bR
a7:
	d0 = m.G1
	if d0 == 2 {
		goto a8
	}
	bT = bR
a9:
	d7 = m.G1
	if d7 == 0 {
		goto ba
	}
	aW = bS
bb:
	d9 = m.G1
	bU = 0
	if base.B2i32(d9 == bU)|base.B2i32(bT == bU) != 0 {
		goto bc
	}
bd:
	eb = m.G1
	if eb == 0 {
		goto be
	}
bf:
	em = m.G1
	if em == 1 {
		i = aQ
		j = aR
		k = aS
		l = aT
		n = aU
		o = aV
		p = 5
		goto a
	}
	goto S
a6:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bS = dZ
	goto a7
bg:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bV
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bW = 4
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + bW
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = aW
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bW
	goto bf
a8:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bT = d6
	goto a9
ba:
	d8 = *(*int32)(unsafe.Add(a, _consts[11]))
	aW = d8
	goto bb
bc:
	bV = 0
	m.StepsLeft = b - 1
	Fn3962(m, aW, 16778568, bV)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto bg
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	an = 0
	ep = m.G0
	a0 = ep - 16
	if 174 < uint32(Q) {
		goto bh
	}
	R = Q
bi:
	if R == 0 {
		a4 = an
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(eq) <= uint32(R) {
		a4 = an
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	bX = a1 + 20
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a1+16))))
	if er&1 == 0 {
		goto bj
	}
	a2 = bX
bk:
	bY = int32(uint32(R) >> 9)
	et = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(et) <= uint32(bY) {
		ao = an
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(eu+bY<<2)))
	if a3 == 0 {
		ao = an
		goto i
	}
	bZ = a3 + 20
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(a3+16))))
	if ev&1 != 0 {
		goto bl
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = ew
bm:
	ao = b0 + R&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = a0 + 12
	if ao == 0 {
		goto bn
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	a4 = ex
h:
	a5 = a4
bo:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aX
	ap = d + 48
	a6 = a5
	goto W
bh:
	R = int32(uint32(Q) >> 4)
	goto bi
bj:
	es = *(*int32)(unsafe.Add(a, uint32(bX)))
	a2 = es
	goto bk
bl:
	b0 = bZ
	goto bm
bn:
	a5 = 0
	goto bo
X:
	m.StepsLeft = b - 1
	Fn3962(m, am, 16993371, ap)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = ap
		j = al
		k = a6
		l = am
		n = aY
		o = aZ
		p = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b1 = 16
	b2 = y + b1
	eC = m.G0
	a7 = eC - b1
	m.G0 = a7
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = b3
	eD = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	m.StepsLeft = b - 1
	b4 = Fn8574(m, eD)
	a = m.M
	b = m.StepsLeft
	if b4 != 0 {
		goto bp
	}
	b5 = 0
bq:
	m.G0 = a7 + 16
	*(*int32)(unsafe.Add(a, uint32(b2))) = b5
	eG = *(*int32)(unsafe.Add(a, uint32(y)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.G0
	b6 = 16
	a8 = eI - b6
	m.G0 = a8
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = b7
	eJ = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	b8 = *(*int32)(unsafe.Add(a, uint32(eJ+8)))
	m.G0 = a8 + b6
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b9 = y + 8
	V = *(*int32)(unsafe.Add(a, uint32(b9)))
	eK = base.B2i32(b8 == V)
	if b8 == V {
		goto br
	}
	ca = V
bs:
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	aq = V
	r = eH
	B = base.B2i32(V == 0)
	C = eK
	goto ab
bp:
	eE = *(*int32)(unsafe.Add(a, uint32(b4+8)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+32)))
	b5 = eF
	goto bq
br:
	ca = e
	goto bs
ac:
	if B != 0 {
		bh = t
		bi = e
		bj = aq
		goto ap
	}
	if C == 0 {
		bk = t
		co = e
		aw = aq
		goto av
	}
	ar = base.B2i32(e == 0)
	goto ad
ae:
	if ar != 0 {
		W = ar
		goto e
	}
	a9 = e & 3
	if a9 != 0 {
		W = a9
		goto e
	}
	ba = a9
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4436(m, t, e)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		i = t
		j = e
		k = ba
		l = r
		n = B
		o = C
		p = 7
		goto a
	}
	goto ah
ai:
	eQ = base.B2i32(r == -1)
	if r == -1 {
		cp = eQ
		cq = e
		cr = W
		goto aB
	}
	as = base.B2i32(r+1073741824 < 0)
	goto aj
ak:
	cb = 1
	cc = r << (uint(cb) % 32)
	cn = cc
	bg = cc | cb
	goto an
al:
	bb = 0
	eT = m.G1
	if eT == 2 {
		goto bt
	}
	X = r
	cd = bb
	ce = bb
bu:
	e1 = m.G1
	if e1 == 2 {
		goto bv
	}
	cf = bb
bw:
	e8 = m.G1
	if e8 == 0 {
		goto bx
	}
	at = cd
	au = ce
by:
	fa = m.G1
	ch = 0
	if base.B2i32(fa == ch)|base.B2i32(cf == ch) != 0 {
		goto bz
	}
	D = at
bA:
	fd = m.G1
	if fd == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fo = m.G1
	if fo == 1 {
		i = as
		j = e
		k = W
		l = r
		n = B
		o = C
		p = 8
		goto a
	}
	cm = cl
	goto am
bt:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 12
	eX = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(bc)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	X = eY
	cd = eZ
	ce = e0
	goto bu
bC:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = X
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = au
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 12
	cl = 0
	goto j
bv:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	cf = e7
	goto bw
bx:
	cg = X >> 31
	e9 = *(*int32)(unsafe.Add(a, _consts[66]))
	at = e9
	au = cg ^ X - cg
	goto by
bz:
	bd = 1
	m.StepsLeft = b - 1
	fb = Fn3221(m, at, bd, bd)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == bd {
		goto bC
	}
	D = fb
	goto bA
bB:
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if be&16384 != 0 {
		goto bD
	}
	fe = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = au
	cj = be
	ck = 1
bE:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = ck
	if X < 0 {
		goto bF
	}
bG:
	cl = D
	goto j
bD:
	ci = be&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(D))) = ci
	cj = ci
	ck = au
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(D))) = cj & -8193
	goto bG
ao:
	m.G0 = d - -64
	m.StepsLeft = b
	return bg
aq:
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	fr = *(*int32)(unsafe.Add(a, _consts[11]))
	av = fr
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3962(m, av, 16871731, d)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		i = av
		j = bi
		k = bj
		l = r
		n = B
		o = C
		p = 9
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw
	fw = *(*int32)(unsafe.Add(a, _consts[11]))
	ax = fw
	ay = d + 16
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3962(m, ax, 16993255, ay)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		i = ax
		j = ay
		k = aw
		l = r
		n = B
		o = C
		p = 10
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	fB = *(*int32)(unsafe.Add(a, _consts[67]))
	bl = fB
	goto aD
aE:
	fD = m.G1
	if fD == 2 {
		goto bH
	}
	az = bl
	bm = 16894916
bI:
	fK = m.G1
	if fK == 2 {
		goto bJ
	}
	bn = 0
bK:
	fR = m.G1
	ct = 0
	if base.B2i32(fR == ct)|base.B2i32(bn == ct) != 0 {
		goto bL
	}
	bo = az
bM:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(bn == 1) != 0 {
		goto bN
	}
bO:
	fW = m.G1
	if fW == 0 {
		goto bP
	}
bQ:
	f6 = m.G1
	if f6 == 1 {
		i = bl
		j = cq
		k = cr
		l = r
		n = B
		o = C
		p = 11
		goto a
	}
	goto aF
bH:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 8
	fH = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(cs)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	az = fI
	bm = fJ
	goto bI
k:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = cw
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cv
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = bm
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 8
	goto bQ
bJ:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	bn = fQ
	goto bK
bL:
	m.StepsLeft = b - 1
	fS = Fn4061(m, az, bm)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		cv = az
		cw = 0
		goto k
	}
	bo = fS
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn4091(m, bo)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fV = m.G1
	if fV == cu {
		cv = bo
		cw = cu
		goto k
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cT, cU, cV, cW, cX, d, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, I, ab, ac, bw, bx, aQ, ad, aR, aS, ae, af, c9, da, db int32
	var dc, dd, de, df, n, dg, dh, by, J, c, di, bz, K, dj, dk, dl int32
	var dm, dn, do, dp, o, dq, dr, ds, dt, du, dv, dw, dx, bA, dy, dz int32
	var bB, aT, dA, aU, bC, aV, aW, dB, bD, dC, bE, L, dD, dE, dF, dG int32
	var dH, bF, dI, dJ, dK, dL, dM, aX, dN, e, dO, aY, dP, bG, dQ, ag int32
	var aZ, ah, dR, a0, dS, dT, dU, dV, dW, N, dX, dY, dZ, d0, O, ai int32
	var a1, bH, d1, d2, d3, d4, d5, d6, d7, bI, d8, d9, s, p, ea, bJ int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, P, em, en, eo, bK int32
	var bL, ep, bM, eq, Q, er, bN, bO, bP, bQ, aj, ak, al, bR, bS, bT int32
	var q, t, R, h, S, f, bU, r, bV, es, bW, l, am, et, bX, an int32
	var u, eu, ev, bY, bZ, b0, b1, ew, a2, ex, b2, ey, ao, a3, ap, ez int32
	var b3, eA, eB, eC, eD, eE, aq, eF, eG, eH, eI, a4, a5, T, b4, eJ int32
	var eK, eL, eM, eN, eO, eP, b5, eQ, eR, a6, a7, eS, b6, eT, eU, b7 int32
	var eV, eW, eX, eY, eZ, e0, e1, ar, e2, e3, e4, b8, e5, b9, e6, U int32
	var as, ca, e7, at, e8, cb, cc, au, V, av, e9, cd, ce, fa, cf, cg int32
	var ch, ci, fb, a8, fc, fd, aw, ax, ay, a9, fe, cj, ff, fg, fh, fi int32
	var fj, az, fk, fl, fm, fn, ba, bb, W, ck, fo, fp, fq, fr, fs, ft int32
	var fu, cl, fv, fw, bc, bd, fx, cm, fy, fz, cn, fA, fB, fC, fD, fE int32
	var fF, fG, aA, fH, fI, fJ, co, fK, cp, fL, cq, cr, cs, ct, fM, cu int32
	var v, w, cv, i, cw, aB, fN, fO, cx, cy, cz, cA, fP, be, fQ, X int32
	var aC, fR, cB, aD, bf, fS, fT, fU, aE, aF, fV, cC, fW, fX, fY, fZ int32
	var f0, aG, f1, f2, f3, f4, bg, bh, Y, cD, f5, f6, f7, f8, f9, ga int32
	var gb, cE, gc, gd, bi, bj, ge, cF, gf, gg, cG, gh, gi, gj, gk, gl int32
	var gm, gn, aH, gp, gq, gr, cH, gs, cI, cJ, cK, gt, aI, Z, aJ, gu int32
	var gv, gw, aK, aL, aM, gx, cL, gy, gz, gA, gB, gC, aN, gD, gE, gF int32
	var gG, bk, bl, aa, cM, gH, gI, gJ, gK, gL, gM, gN, cN, gO, gP, bm int32
	var bn, gQ, cO, gR, gS, cP, gT, gU, gV, gW, gX, gY, gZ, aO, g0, g1 int32
	var g2, cQ, g3, cR, g4, bo, bp, bq, aP, br, bs, bt, bu, g5, j, g6 int32
	var x, y, z, A, B, C, D, E, F, G, H, g7, g8, g9, ha, hb int32
	var hc, g, hd, he, hf int32
	var hg, bv, hh, cS int64
	k = 0
	cT = m.G1
	if cT == 2 {
		goto p
	}
	I = l0
	ab = l1
	ac = l2
	bw = k
	bx = k
	aQ = k
	ad = k
	aR = k
	aS = k
	ae = k
	af = k
q:
	c9 = m.G1
	if c9 == 2 {
		goto r
	}
	n = k
s:
	dg = m.G1
	if dg == 0 {
		goto t
	}
	J = bw
	c = bx
u:
	di = m.G1
	bz = 0
	if base.B2i32(di == bz)|base.B2i32(n == bz) != 0 {
		goto v
	}
	e = aS
w:
	dO = m.G1
	if dO != 0 {
		goto x
	}
	aY = base.B2i32(e == 0)
y:
	dP = m.G1
	if dP == 0 {
		goto z
	}
	ag = J
	aZ = aY
	ah = aR
A:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
	bM = aZ
C:
	eq = m.G1
	if eq == 0 {
		goto D
	}
	bR = ag
	bS = ad
	bT = ah
	q = ae
E:
	t = I
	R = ab
	h = ac
	S = bR
	f = bM
	bU = bS
	r = bT
	bV = af
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = m.G1
	if es == 0 {
		goto G
	}
	l = bU
	am = bV
H:
	et = m.G1
	if et == 0 {
		goto I
	}
	an = S
	u = am
J:
	eu = m.G1
	if eu == 0 {
		goto K
	}
	ao = t
	a3 = R
	ap = an
L:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(n == 2) != 0 {
		goto M
	}
	b9 = ao
N:
	e6 = m.G1
	if e6 == 0 {
		j = ap
		goto a
	}
	U = b9
	as = a3
	ca = ap
O:
	e7 = m.G1
	if e7 != 0 {
		goto P
	}
	at = base.B2i32(r == 0)
Q:
	e8 = m.G1
	if e8 == 0 {
		goto R
	}
	au = at
	V = l
	av = r
S:
	e9 = m.G1
	if e9 == 0 {
		goto T
	}
	aw = U
	ax = as
	ay = au
	a9 = V
U:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(n == 3) != 0 {
		goto V
	}
	cp = aw
W:
	fL = m.G1
	if fL == 0 {
		j = ay
		goto a
	}
	cq = cp
	cr = ax
	cs = ay
	ct = a9
X:
	fM = m.G1
	if fM != 0 {
		goto Y
	}
	cu = f * q
Z:
	v = cq
	w = cr
	cv = cs
	i = cu
	cw = ct
	aB = av
aa:
	fN = m.G1
	if fN == 0 {
		goto ab
	}
	X = cv
	aC = cw
ac:
	fR = m.G1
	if fR == 0 {
		goto ad
	}
	aD = h
	bf = aC
ae:
	fS = m.G1
	if fS == 0 {
		goto af
	}
	aE = v
	aF = aD
ag:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(n == 4) != 0 {
		goto ah
	}
	cI = aE
ai:
	cJ = cI
	cK = aF
aj:
	gt = m.G1
	if gt == 0 {
		goto ak
	}
	aI = cJ
	Z = cK
	aJ = bf
f:
	gu = m.G1
	if gu == 0 {
		goto al
	}
	aK = aI
	aL = w
	aM = X
am:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(n == 5) != 0 {
		goto an
	}
	cR = aK
ao:
	g4 = m.G1
	if g4 == 0 {
		j = aM
		goto a
	}
	bo = cR
	bp = aL
	bq = Z
	aP = aM
	br = i
	bs = aJ
	bt = aB
	bu = u
g:
	g5 = m.G1
	if g5 == 0 {
		goto ap
	}
	j = aP
a:
	g6 = m.G1
	if g6 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 44
	cX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = cY
	ab = c8
	ac = cZ
	bw = c0
	bx = c1
	aQ = c2
	ad = c3
	aR = c4
	aS = c5
	ae = c6
	af = c7
	goto q
b:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = H
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = G
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 44
	m.StepsLeft = b
	return 0
r:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	n = df
	goto s
t:
	dh = m.G0
	by = dh - 80
	m.G0 = by
	J = 0
	c = by
	goto u
v:
	K = 0
	dj = m.G1
	if dj == 2 {
		goto ar
	}
	o = I
as:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto at
	}
	bA = K
au:
	if base.B2i32(dq == 0)|base.B2i32(bA == 0) != 0 {
		goto av
	}
aw:
	dz = m.G1
	if dz == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dN = m.G1
	if dN == 1 {
		x = I
		y = ab
		z = ac
		A = J
		B = aQ
		C = ad
		D = aR
		E = aS
		F = ae
		G = af
		H = 0
		goto b
	}
	e = aX
	goto w
ar:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	o = dp
	goto as
ay:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bF = 4
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + bF
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = o
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bF
	aX = 0
	goto d
at:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bA = dx
	goto au
av:
	m.StepsLeft = b - 1
	Fn9698(m)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto ay
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	bB = Fn9819(m, o, 61)
	a = m.M
	b = m.StepsLeft
	if o == bB {
		goto az
	}
	aT = bB - o
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aT+o))))
	if dA != 0 {
		L = K
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, _consts[68]))
	if aU == 0 {
		L = K
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bC == 0 {
		L = K
		goto c
	}
	aV = bC
	aW = aU + 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dB = Fn9827(m, o, aV, aT)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		goto aB
	}
aC:
	bE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bE != 0 {
		aV = bE
		aW = aW + 4
		goto aA
	}
	L = K
c:
	aX = L
	goto d
az:
	aX = 0
	goto d
aD:
	L = bD + 1
	goto c
aB:
	bD = aV + aT
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if dC == 61 {
		goto aD
	}
	goto aC
x:
	aY = aQ
	goto y
z:
	if aY != 0 {
		j = J
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dQ = base.B2i32(bG == 0)
	if bG == 0 {
		j = J
		goto a
	}
	ag = c + 76
	aZ = dQ
	ah = 0
	goto A
B:
	a0 = 0
	dS = m.G1
	if dS == 2 {
		goto aE
	}
	O = e
	ai = ag
	a1 = a0
	bH = a0
	bv = 0
aF:
	d1 = m.G1
	if d1 == 2 {
		goto aG
	}
	bI = a0
aH:
	d8 = m.G1
	if d8 == 0 {
		goto aI
	}
	p = bH
aJ:
	ea = m.G1
	bJ = 0
	if base.B2i32(ea == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aK
	}
	cS = bv
aL:
	ec = m.G1
	if ec == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bL = 1
	ep = m.G1
	if ep == bL {
		x = I
		y = ab
		z = ac
		A = ag
		B = aZ
		C = ad
		D = ah
		E = e
		F = ae
		G = af
		H = bL
		goto b
	}
	bM = bK
	goto C
aE:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 24
	dW = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	dY = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hg = *(*int64)(unsafe.Add(a, uint32(N)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = dX
	ai = d0
	a1 = dY
	bH = dZ
	bv = hg
	goto aF
aN:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = bv
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	bK = 0
	goto h
aG:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bI = d7
	goto aH
aI:
	d9 = m.G0
	s = d9 - 112
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = -1
	m.StepsLeft = b - 1
	Fn9723(m, s)
	a = m.M
	b = m.StepsLeft
	p = s
	goto aJ
aK:
	m.StepsLeft = b - 1
	hh = Fn9811(m, p, a1, 2147483648)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto aN
	}
	cS = hh
	goto aL
aM:
	if ai != 0 {
		goto aO
	}
aP:
	m.G0 = p + 112
	bK = base.I32_wrap_i64(cS)
	goto h
aO:
	ed = *(*int32)(unsafe.Add(a, uint32(p)+96))
	ee = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(p)+40))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ed + (ee - ef + O)
	goto aP
D:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bN = er - 71
	switch bN {
	case 0, 32:
		goto aQ
	default:
		aj = Q
		ak = ah
		al = 0
	case 4, 36:
		goto aR
	case 6, 38:
		goto aS
	}
e:
	bR = aj
	bS = bN
	bT = ak
	q = al
	goto E
aQ:
	bQ = 1
	aj = Q + bQ
	ak = bQ
	al = 1073741824
	goto e
aS:
	bP = 1
	aj = Q + bP
	ak = bP
	al = 1048576
	goto e
aR:
	bO = 1
	aj = Q + bO
	ak = bO
	al = 1024
	goto e
G:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	l = bW
	am = base.B2i32(uint32(bW-9) < 5)
	goto H
I:
	if am != 0 {
		bo = t
		bp = R
		bq = h
		aP = S
		br = f
		bs = l
		bt = r
		bu = am
		goto g
	}
	bX = base.B2i32(l == 32)
	if l == 32 {
		bo = t
		bp = R
		bq = h
		aP = S
		br = f
		bs = l
		bt = r
		bu = bX
		goto g
	}
	an = base.B2i32(l == 0)
	u = bX
	goto J
K:
	if an != 0 {
		U = t
		as = R
		ca = an
		goto O
	}
	ev = m.G0
	bY = *(*int32)(unsafe.Add(a, _consts[54]))
	if bY != 0 {
		a2 = bY
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ev-16)+12)) = bZ
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	if b1 == b0 {
		a2 = b0
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	a2 = ew
i:
	ex = *(*int32)(unsafe.Add(a, uint32(a2+312)))
	b2 = ex & -3
	if b2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(c))) = t
		ey = *(*int32)(unsafe.Add(a, _consts[69]))
		ao = ey
		a3 = b2
		ap = 0
		goto L
	}
	j = 0
	goto a
M:
	b3 = 0
	eA = m.G1
	if eA == 2 {
		goto aT
	}
	a4 = ao
	a5 = 16998772
	T = c
	b4 = b3
aU:
	eJ = m.G1
	if eJ == 2 {
		goto aV
	}
	b5 = b3
aW:
	eQ = m.G1
	if eQ == 0 {
		goto aX
	}
	a7 = b4
aY:
	eS = m.G1
	b6 = 0
	if base.B2i32(eS == b6)|base.B2i32(b5 == b6) != 0 {
		goto aZ
	}
	b7 = T
a0:
	eV = m.G1
	if eV == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e5 = m.G1
	if e5 == 1 {
		x = ao
		y = a3
		z = h
		A = ap
		B = f
		C = l
		D = r
		E = e
		F = q
		G = u
		H = 2
		goto b
	}
	b9 = b8
	goto N
aT:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 16
	eE = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(aq)))
	eG = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	a4 = eF
	a5 = eG
	T = eH
	b4 = eI
	goto aU
a2:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a4
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a7
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 16
	b8 = 0
	goto j
aV:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	b5 = eP
	goto aW
aX:
	eR = m.G0
	a6 = eR - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = T
	a7 = a6
	goto aY
aZ:
	m.StepsLeft = b - 1
	eT = Fn9645(m, a4, a5, T)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto a2
	}
	b7 = eT
	goto a0
a1:
	m.G0 = a7 + 16
	b8 = b7
	goto j
P:
	at = ca
	goto Q
R:
	if at != 0 {
		v = U
		w = as
		cv = at
		i = f
		cw = l
		aB = r
		goto aa
	}
	cb = 0
	cc = int32(base.Ui32(int32(2147483647)) >> (uint(base.I32_ctz(q)) % 32))
	au = cb
	V = cc
	av = base.B2i32(f < cb-cc)
	goto S
T:
	if av == 0 {
		goto a3
	}
	ce = V
a4:
	fa = m.G0
	cf = *(*int32)(unsafe.Add(a, _consts[54]))
	if cf != 0 {
		a8 = cf
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(fa-16)+12)) = cg
	ch = 0
	ci = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	if ci == ch {
		a8 = ch
		goto k
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ci+12)))
	a8 = fb
k:
	fc = *(*int32)(unsafe.Add(a, uint32(a8+312)))
	if fc&-3 == 0 {
		j = au
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	fd = *(*int32)(unsafe.Add(a, _consts[69]))
	aw = fd
	ax = c + 16
	ay = 0
	a9 = ce
	goto U
a3:
	cd = base.B2i32(f <= V)
	if f <= V {
		cq = U
		cr = as
		cs = au
		ct = cd
		goto X
	}
	ce = cd
	goto a4
V:
	cj = 0
	ff = m.G1
	if ff == 2 {
		goto a5
	}
	ba = aw
	bb = 16997706
	W = ax
	ck = cj
a6:
	fo = m.G1
	if fo == 2 {
		goto a7
	}
	cl = cj
a8:
	fv = m.G1
	if fv == 0 {
		goto a9
	}
	bd = ck
ba:
	fx = m.G1
	cm = 0
	if base.B2i32(fx == cm)|base.B2i32(cl == cm) != 0 {
		goto bb
	}
	cn = W
bc:
	fA = m.G1
	if fA == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fK = m.G1
	if fK == 1 {
		x = aw
		y = ax
		z = h
		A = ay
		B = f
		C = a9
		D = av
		E = e
		F = q
		G = u
		H = 3
		goto b
	}
	cp = co
	goto W
a5:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 16
	fj = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(az)))
	fl = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ba = fk
	bb = fl
	W = fm
	ck = fn
	goto a6
be:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bd
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 16
	co = 0
	goto l
a7:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	cl = fu
	goto a8
a9:
	fw = m.G0
	bc = fw - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = W
	bd = bc
	goto ba
bb:
	m.StepsLeft = b - 1
	fy = Fn9645(m, ba, bb, W)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		goto be
	}
	cn = fy
	goto bc
bd:
	m.G0 = bd + 16
	co = cn
	goto l
Y:
	cu = f
	goto Z
ab:
	fO = m.G0
	cx = *(*int32)(unsafe.Add(a, _consts[54]))
	if cx != 0 {
		be = cx
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(fO-16)+12)) = cy
	cz = 0
	cA = *(*int32)(unsafe.Add(a, uint32(cy+28)))
	if cA == cz {
		be = cz
		goto m
	}
	fP = *(*int32)(unsafe.Add(a, uint32(cA+12)))
	be = fP
m:
	fQ = *(*int32)(unsafe.Add(a, uint32(be+312)))
	X = fQ & -3
	aC = base.B2i32(i <= 0)
	goto ac
ad:
	if aC != 0 {
		aI = v
		Z = h
		aJ = aC
		goto f
	}
	cB = base.B2i32(uint32(i) <= uint32(h))
	if uint32(i) <= uint32(h) {
		aI = v
		Z = h
		aJ = cB
		goto f
	}
	aD = base.B2i32(X == 0)
	bf = cB
	goto ae
af:
	if aD != 0 {
		cJ = v
		cK = aD
		goto aj
	}
	fT = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fT
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	fU = *(*int32)(unsafe.Add(a, _consts[69]))
	aE = fU
	aF = c + 32
	goto ag
ah:
	cC = 0
	fW = m.G1
	if fW == 2 {
		goto bf
	}
	bg = aE
	bh = 17008704
	Y = aF
	cD = cC
bg:
	f5 = m.G1
	if f5 == 2 {
		goto bh
	}
	cE = cC
bi:
	gc = m.G1
	if gc == 0 {
		goto bj
	}
	bj = cD
bk:
	ge = m.G1
	cF = 0
	if base.B2i32(ge == cF)|base.B2i32(cE == cF) != 0 {
		goto bl
	}
	cG = Y
bm:
	gh = m.G1
	if gh == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gs = m.G1
	if gs == 1 {
		x = aE
		y = w
		z = aF
		A = X
		B = i
		C = bf
		D = aB
		E = e
		F = q
		G = u
		H = 4
		goto b
	}
	cI = cH
	goto ai
bf:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 16
	f0 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	bg = f1
	bh = f2
	Y = f3
	cD = f4
	goto bg
bo:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bg
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bj
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 16
	cH = 0
	goto n
bh:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	cE = gb
	goto bi
bj:
	gd = m.G0
	bi = gd - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = Y
	bj = bi
	goto bk
bl:
	m.StepsLeft = b - 1
	gf = Fn9645(m, bg, bh, Y)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bo
	}
	cG = gf
	goto bm
bn:
	m.G0 = bj + 16
	cH = cG
	goto n
ak:
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	j = 1
	goto a
al:
	if X != 0 {
		gv = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = gv
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = aI
		gw = *(*int32)(unsafe.Add(a, _consts[69]))
		aK = gw
		aL = c + 48
		aM = 0
		goto am
	}
	j = 0
	goto a
an:
	cL = 0
	gy = m.G1
	if gy == 2 {
		goto bp
	}
	bk = aK
	bl = 17007102
	aa = aL
	cM = cL
bq:
	gH = m.G1
	if gH == 2 {
		goto br
	}
	cN = cL
bs:
	gO = m.G1
	if gO == 0 {
		goto bt
	}
	bn = cM
bu:
	gQ = m.G1
	cO = 0
	if base.B2i32(gQ == cO)|base.B2i32(cN == cO) != 0 {
		goto bv
	}
	cP = aa
bw:
	gT = m.G1
	if gT == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g3 = m.G1
	if g3 == 1 {
		x = aK
		y = aL
		z = Z
		A = aM
		B = i
		C = aJ
		D = aB
		E = e
		F = q
		G = u
		H = 5
		goto b
	}
	cR = cQ
	goto ao
bp:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 16
	gC = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(aN)))
	gE = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	bk = gD
	bl = gE
	aa = gF
	cM = gG
	goto bq
by:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bk
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bn
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 16
	cQ = 0
	goto o
br:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cN = gN
	goto bs
bt:
	gP = m.G0
	bm = gP - 16
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = aa
	bn = bm
	goto bu
bv:
	m.StepsLeft = b - 1
	gR = Fn9645(m, bk, bl, aa)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto by
	}
	cP = gR
	goto bw
bx:
	m.G0 = bn + 16
	cQ = cP
	goto o
ap:
	t = bo
	R = bp
	h = bq
	S = aP + 1
	f = br
	bU = bs
	r = bt
	bV = bu
	goto F
aq:
	m.G0 = c + 80
	m.StepsLeft = b
	return j
}
func Fn4646(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bA, bB, bC, bD, bE, v, bF, bG, bH, bI, c, az, aA, w, bJ int32
	var bK, bL, bM, bN, bO, bP, e, bQ, bR, aB, bS, r, d, bT, aC, bU int32
	var aD, bV, bW, bX, N, bY, aE, O, P, bZ, aF, b0, b1, aG, l, s int32
	var b2, b3, b4, aH, b5, b6, b7, b8, b9, x, ca, cb, cc, cd, y, Q int32
	var R, S, ce, cf, cg, ch, ci, cj, ck, cl, aI, aJ, cm, cn, aK, co int32
	var cp, cq, cr, cs, ct, cu, z, cv, cw, cx, aL, cy, A, cz, aM, T int32
	var cA, aN, U, cB, f, aO, aP, V, cC, W, aQ, X, aR, cD, B, cE int32
	var Y, cF, cG, Z, cH, C, aS, o, cI, cJ, cK, cL, cM, aT, aU, aV int32
	var cN, D, k, cO, aW, cP, cQ, cR, cS, cT, cU, cV, aX, cW, cX, cY int32
	var cZ, c0, c1, c2, aY, c3, aZ, aa, c4, a0, a1, c5, c6, c7, c8, c9 int32
	var da, a2, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var ab, dp, a3, dq, dr, a4, ds, a5, dt, du, dv, dw, dx, dy, dz, dA int32
	var E, dB, dC, dD, dE, dF, dG, F, dH, dI, dJ, dK, G, ac, ad, ae int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, a6, a7, dT, dU, a8, dV, dW, dX int32
	var dY, dZ, d0, d1, H, d2, d3, d4, a9, d5, ba, d6, d7, n, d8, d9 int32
	var ea, eb, ec, ed, I, ee, ef, eg, eh, af, ag, ah, ai, ei, ej, ek int32
	var el, em, en, eo, ep, bb, bc, eq, er, es, et, eu, ev, ew, ex, ey int32
	var J, ez, eA, eB, eC, eD, eE, K, eF, eG, eH, eI, eJ, aj, eK, eL int32
	var eM, bd, ak, be, eN, eO, eP, eQ, eR, eS, eT, bf, eU, eV, bg, bh int32
	var al, p, bi, eW, am, eX, bj, eY, eZ, e0, e1, e2, e3, e4, e5, an int32
	var e6, e7, e8, e9, fa, fb, fc, fd, bk, fe, ff, fg, fh, fi, ao, fj int32
	var fk, fl, ap, bl, aq, fm, fn, fo, fp, fq, fr, fs, bm, ft, bn, ar int32
	var fu, bo, fv, fw, fx, fy, fz, fA, fB, as, fC, fD, fE, fF, fG, at int32
	var fH, bp, bq, br, bs, bt, fI, q, bu, fJ, fK, bv, fL, bw, fM, fN int32
	var bx, fO, fP, by, bz, fQ, fR, au, fS, fT, fU, g, h, i, j, fV int32
	var fW, fX, fY, fZ, f0, L, f1, f2, f3 int32
	var av, aw, ax, ay, t int64
	_ = eq
	u = 0
	bA = m.G1
	if bA == 2 {
		goto q
	}
	c = l0
	az = u
	aA = u
	w = u
r:
	bJ = m.G1
	if bJ == 2 {
		goto s
	}
	e = u
t:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	r = az
	d = aA
v:
	bT = m.G1
	if r != 0 {
		goto w
	}
	aC = 1
x:
	if aC != 0 {
		goto y
	}
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
	O = r
	P = w
B:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
D:
	b1 = m.G1
	if b1 == 0 {
		goto E
	}
	l = O
	s = P
F:
	b2 = m.G1
	if b2 == 0 {
		goto G
	}
H:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	A = l
J:
	cz = m.G1
	if A != 0 {
		goto K
	}
	aM = 1
L:
	if aM == 0 {
		by = A
		bz = s
		goto M
	}
	T = A
e:
	cA = m.G1
	if cA == 0 {
		goto N
	}
	D = T
	k = s
O:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
Q:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
S:
	dz = m.G1
	if dz == 0 {
		goto T
	}
	E = D
U:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	ba = E
W:
	d6 = m.G1
	if d6 == 0 {
		goto X
	}
	n = ba
Y:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
aa:
	eD = m.G1
	if eD == 0 {
		goto ab
	}
ac:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
ag:
	fc = m.G1
	if fc == 0 {
		goto ah
	}
ai:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 9) != 0 {
		goto aj
	}
ak:
	fG = m.G1
	if fG == 0 {
		goto al
	}
	bq = n
	br = k
am:
	bs = bq
	bt = br
an:
	fI = m.G1
	if fI == 0 {
		goto ao
	}
	by = bs
	bz = bt
M:
	fQ = m.G1
	if fQ == 0 {
		goto ap
	}
	au = c
aq:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 10) != 0 {
		goto ar
	}
as:
	fU = m.G1
	if fU == 0 {
		goto at
	}
	m.StepsLeft = b
	return
q:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bF
	az = bI
	aA = bG
	w = bH
	goto r
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = j
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = i
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 16
	m.StepsLeft = b
	return
s:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	e = bP
	goto t
u:
	bR = m.G0
	aB = bR - 32
	m.G0 = aB
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	r = base.B2i32(bS != 1)
	d = aB
	goto v
w:
	aC = bT
	goto x
y:
	bU = m.G1
	aD = 0
	if base.B2i32(bU == aD)|base.B2i32(e == aD) != 0 {
		goto au
	}
av:
	bW = m.G1
	if bW == 0 {
		bs = r
		bt = w
		goto an
	}
	goto z
au:
	m.StepsLeft = b - 1
	Fn4655(m, c)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = c
		h = r
		i = w
		j = 0
		goto a
	}
	goto av
A:
	N = c + 16
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	aE = bY | 1024
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(aE)
	O = N
	P = aE
	goto B
C:
	m.StepsLeft = b - 1
	Fn4655(m, c)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b0 = m.G1
	if b0 == aF {
		g = c
		h = O
		i = P
		j = aF
		goto a
	}
	goto D
E:
	aG = *(*int32)(unsafe.Add(a, uint32(c+556)))
	l = aG
	s = base.B2i32(aG == 0)
	goto F
G:
	if s != 0 {
		T = l
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if b3 == 0 {
		T = l
		goto e
	}
	goto H
I:
	aH = 0
	b5 = m.G1
	if b5 == 2 {
		goto aw
	}
	y = l
	Q = 2524
	R = 2525
	S = aH
ax:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto ay
	}
	aI = aH
az:
	if base.B2i32(ce == 0)|base.B2i32(aI == 0) != 0 {
		goto aA
	}
	aK = y
aB:
	co = m.G1
	if co == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cy = m.G1
	if cy == 1 {
		g = c
		h = l
		i = s
		j = 2
		goto a
	}
	A = aL
	goto J
aw:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = ca
	Q = cb
	R = cc
	S = cd
	goto ax
aD:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = S
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aL = 0
	goto f
ay:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aI = cl
	goto az
aA:
	aJ = 1
	m.StepsLeft = b - 1
	cm = Fn7448(m, y, Q, R, S, aJ)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == aJ {
		goto aD
	}
	aK = cm
	goto aB
aC:
	aL = aK
	goto f
K:
	aM = cz
	goto L
N:
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	U = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	if U != 0 {
		goto aE
	}
	f = 0
aF:
	if f == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4499(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, f+552)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, f+716)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(f+228)))
	if aO != 0 {
		goto aG
	}
aH:
	aP = *(*int32)(unsafe.Add(a, uint32(f+232)))
	if aP != 0 {
		goto aI
	}
aJ:
	V = 0
	cC = m.G0
	W = cC - 16
	m.G0 = W
	aQ = *(*int32)(unsafe.Add(a, _consts[54]))
	if aQ == V {
		goto aK
	}
	B = aQ
aL:
	if B != 0 {
		goto aM
	}
aN:
	Y = B
h:
	m.StepsLeft = b - 1
	cF = Fn4417(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = cF
aO:
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	C = f + 260
	aS = 65
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	if o == 0 {
		goto b
	}
	if o&3 != 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	if cI&31 != 30 {
		goto b
	}
	if cH&1 == 0 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(o&-65536)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+36)))
	if cK == Z {
		goto i
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if cL&128 == 0 {
		aT = o
		goto aQ
	}
i:
	cM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aT = cM
aQ:
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
b:
	aU = aS - 1
	if aU != 0 {
		C = C + 4
		aS = aU
		goto aP
	}
	m.G0 = W + 16
	aV = f + 560
	cN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cN == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4499(m, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, f+564)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, f+568)
	a = m.M
	b = m.StepsLeft
g:
	D = f
	k = U
	goto O
aE:
	cB = *(*int32)(unsafe.Add(a, uint32(U+16)))
	f = cB
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3325(m, aO)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn3325(m, aP)
	a = m.M
	b = m.StepsLeft
	goto aJ
aR:
	cG = *(*int32)(unsafe.Add(a, uint32(B+328)))
	Z = cG
	goto aO
aK:
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	if X == 0 {
		Y = V
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if aR == 0 {
		Y = V
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	B = cD
	goto aL
aM:
	cE = *(*int32)(unsafe.Add(a, _consts[61]))
	if cE == 0 {
		goto aR
	}
	goto aN
P:
	aW = 0
	cP = m.G1
	if cP == 2 {
		goto aS
	}
	aX = aW
aT:
	cW = m.G1
	if cW == 2 {
		goto aU
	}
	aY = aW
aV:
	c3 = m.G1
	if c3 == 0 {
		goto aW
	}
	aa = aX
aX:
	c4 = m.G1
	a0 = 0
	if base.B2i32(c4 == a0)|base.B2i32(aY == a0) != 0 {
		goto aY
	}
c:
	dg = m.G1
	if dg == 1 {
		g = c
		h = D
		i = k
		j = 3
		goto a
	}
	goto Q
aS:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aX = cV
	goto aT
aZ:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = a1
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + a2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aa
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + a2
	goto c
aU:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aY = c2
	goto aV
aW:
	aZ = *(*int32)(unsafe.Add(a, _consts[73]))
	if aZ == 0 {
		goto c
	}
	aa = aZ
	goto aX
aY:
	a1 = 0
	m.StepsLeft = b - 1
	Fn7948(m, aa, 4633, a1)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aZ
	}
	goto c
R:
	di = m.G1
	if di == 2 {
		goto a0
	}
	ab = 0
a1:
	dp = m.G1
	a3 = 0
	if base.B2i32(dp == a3)|base.B2i32(ab == a3) != 0 {
		goto a2
	}
a3:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(ab == 1) != 0 {
		goto a4
	}
j:
	dy = m.G1
	if dy == 1 {
		g = c
		h = D
		i = k
		j = 4
		goto a
	}
	goto S
k:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = a5
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	goto j
a0:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ab = do
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4489(m, 18697976)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		a5 = 0
		goto k
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4489(m, 18697980)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	ds = m.G1
	if ds == a4 {
		a5 = a4
		goto k
	}
	goto j
T:
	dA = *(*int32)(unsafe.Add(a, _consts[60]))
	av = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2526
	*(*int32)(unsafe.Add(a, uint32(d))) = 2527
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = av
	E = dA + 628
	goto U
V:
	dC = m.G1
	if dC == 2 {
		goto a5
	}
	G = E
	ac = 2528
	ad = 2529
	ae = d
a6:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto a7
	}
	a6 = 0
a8:
	if base.B2i32(dL == 0)|base.B2i32(a6 == 0) != 0 {
		goto a9
	}
	a8 = G
ba:
	dV = m.G1
	if dV == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d5 = m.G1
	if d5 == 1 {
		g = c
		h = E
		i = k
		j = 5
		goto a
	}
	ba = a9
	goto W
a5:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(F)))
	dI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = dH
	ac = dI
	ad = dJ
	ae = dK
	goto a6
bc:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ae
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	a9 = 0
	goto l
a7:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	a6 = dS
	goto a8
a9:
	a7 = 1
	m.StepsLeft = b - 1
	dT = Fn7448(m, G, ac, ad, ae, a7)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == a7 {
		goto bc
	}
	a8 = dT
	goto ba
bb:
	a9 = a8
	goto l
X:
	d7 = *(*int32)(unsafe.Add(a, _consts[60]))
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2526
	*(*int32)(unsafe.Add(a, uint32(d))) = 2527
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	n = d7 + 668
	goto Y
Z:
	d9 = m.G1
	if d9 == 2 {
		goto bd
	}
	af = n
	ag = 2528
	ah = 2529
	ai = d
be:
	ei = m.G1
	ej = m.G1
	if ej == 2 {
		goto bf
	}
	bb = 0
bg:
	if base.B2i32(ei == 0)|base.B2i32(bb == 0) != 0 {
		goto bh
	}
bi:
	es = m.G1
	if es == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eC = m.G1
	if eC == 1 {
		g = c
		h = n
		i = k
		j = 6
		goto a
	}
	goto aa
bd:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(I)))
	ef = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(I)+12))
	af = ee
	ag = ef
	ah = eg
	ai = eh
	goto be
bj:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ai
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 16
	goto m
bf:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bb = ep
	goto bg
bh:
	bc = 1
	m.StepsLeft = b - 1
	eq = Fn7448(m, af, ag, ah, ai, bc)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == bc {
		goto bj
	}
	goto bi
ab:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2526
	*(*int32)(unsafe.Add(a, uint32(d))) = 2527
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ax
	goto ac
ad:
	K = 0
	eF = m.G1
	if eF == 2 {
		goto bk
	}
	bd = K
	ak = 2530
	be = K
bl:
	eN = m.G1
	if eN == 2 {
		goto bm
	}
	bf = K
bn:
	eU = m.G1
	if eU == 0 {
		goto bo
	}
	al = bd
	p = be
	bi = K
bp:
	eW = m.G1
	if eW == 0 {
		goto bq
	}
	am = ak
br:
	eX = m.G1
	bj = 0
	if base.B2i32(eX == bj)|base.B2i32(bf == bj) != 0 {
		goto bs
	}
n:
	eZ = m.G1
	if eZ == 0 {
		goto bt
	}
o:
	e9 = m.G1
	if e9 == 1 {
		g = c
		h = n
		i = k
		j = 7
		goto a
	}
	goto ae
bk:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(aj)))
	eL = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bd = eM
	ak = eK
	be = eL
	goto bl
bu:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = al
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	goto o
bm:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	bf = eT
	goto bn
bo:
	eV = m.G0
	bg = eV - 16
	m.G0 = bg
	bh = *(*int32)(unsafe.Add(a, _consts[74]))
	al = bh
	p = bg
	bi = base.B2i32(bh == 0)
	goto bp
bq:
	if bi != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ak
	am = p + 8
	goto br
bs:
	m.StepsLeft = b - 1
	Fn7484(m, al, 4357, am)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		goto bu
	}
	goto n
bt:
	m.G0 = p + 16
	goto o
af:
	m.StepsLeft = b - 1
	Fn4661(m)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		g = c
		h = n
		i = k
		j = 8
		goto a
	}
	goto ag
ah:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2526
	*(*int32)(unsafe.Add(a, uint32(d))) = 2527
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ay
	goto ai
aj:
	bk = 0
	fe = m.G1
	if fe == 2 {
		goto bv
	}
	ap = d
	bl = bk
	aq = 2531
bw:
	fm = m.G1
	if fm == 2 {
		goto bx
	}
	bm = bk
by:
	ft = m.G1
	if ft == 0 {
		goto bz
	}
	ar = bl
bA:
	fu = m.G1
	bo = 0
	if base.B2i32(fu == bo)|base.B2i32(bm == bo) != 0 {
		goto bB
	}
d:
	fF = m.G1
	if fF == 1 {
		g = c
		h = n
		i = k
		j = 9
		goto a
	}
	goto ak
bv:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(ao)))
	fk = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = fk
	bl = fl
	aq = fj
	goto bw
bC:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = 0
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 12
	goto d
bx:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	bm = fs
	goto by
bz:
	bn = *(*int32)(unsafe.Add(a, _consts[75]))
	if bn == 0 {
		goto d
	}
	ar = bn
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn7484(m, ar, aq, ap)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bC
	}
	goto d
al:
	at = c + 16
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	bp = fH & 64511
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(bp)
	bq = at
	br = bp
	goto am
ao:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c+92))) = t
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c+76))) = q
	*(*int64)(unsafe.Add(a, uint32(c+180))) = t
	*(*int32)(unsafe.Add(a, uint32(c+164))) = q
	*(*int64)(unsafe.Add(a, uint32(c+268))) = t
	*(*int32)(unsafe.Add(a, uint32(c+252))) = q
	*(*int64)(unsafe.Add(a, uint32(c+356))) = t
	*(*int32)(unsafe.Add(a, uint32(c+340))) = q
	*(*int64)(unsafe.Add(a, uint32(c+444))) = t
	*(*int32)(unsafe.Add(a, uint32(c+428))) = q
	bu = c + 632
	fJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = fJ + 1
	fK = *(*int32)(unsafe.Add(a, uint32(c+560)))
	if fK == q {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+572)))
	if bv == 0 {
		goto p
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c+1312)))
	bw = bv + 100
	fM = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = fL - fM
p:
	fN = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if fN == 0 {
		goto bD
	}
bE:
	m.G0 = d + 32
	m.StepsLeft = b
	return
bD:
	bx = c + 16
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	fP = fO & 65279
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(fP)
	goto bE
ap:
	fR = *(*int32)(unsafe.Add(a, _consts[71]))
	au = fR
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3962(m, au, 16841499, 0)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		g = au
		h = by
		i = bz
		j = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5129(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bP, bQ, bR, bS, bT, z, bU, bV, bW, bX, c, a0, a1, n, bY int32
	var bZ, b0, b1, b2, b3, b4, d, b5, a2, A, B, b6, a3, j, C, b7 int32
	var b8, a4, ai, aj, D, E, b9, a5, ak, ca, a6, cb, cc, o, cd, F int32
	var ce, s, G, H, cf, al, cg, ch, l, ci, a7, a8, am, t, k, cj int32
	var ck, a9, an, ao, I, J, cl, ba, cm, cn, co, p, cp, K, bb, L int32
	var N, ap, cq, bc, cr, cs, q, ct, bd, be, bf, bg, bh, bi, aq, bj int32
	var bk, cu, bl, ar, as, at, cv, cw, O, cx, cy, cz, P, u, Q, R int32
	var cA, cB, cC, bm, au, av, aw, cD, cE, S, cF, cG, cH, ax, T, U int32
	var V, cI, ay, cJ, cK, cL, cM, cN, bn, cO, cP, bo, bp, cQ, cR, cS int32
	var cT, cU, cV, cW, bq, cX, cY, az, br, aA, aB, cZ, bs, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, bt, c8, c9, da, db, dc, dd, W, de, df, dg int32
	var bu, bv, X, aC, dh, di, dj, Y, Z, dk, dl, dm, dn, do, dp, aD int32
	var dq, dr, ds, aa, aE, aF, dt, du, dv, dw, dx, dy, dz, aG, dA, bw int32
	var dB, dC, aH, dD, bx, dE, dF, by, bz, dG, dH, dI, dJ, dK, dL, aI int32
	var dM, dN, dO, dP, dQ, r, v, w, x, dR, dS, dT, bA, aJ, aK, aL int32
	var dU, dV, ab, dW, dX, dY, aM, ac, ad, ae, dZ, aN, d0, d1, d2, d3 int32
	var d4, bB, d5, d6, bC, bD, d7, d8, d9, ea, eb, ec, ed, bE, ee, ef int32
	var aO, bF, aP, aQ, eg, bG, eh, ei, ej, ek, el, em, en, eo, bH, ep int32
	var eq, er, es, et, eu, af, ev, ew, ex, aR, bI, bJ, bK, ey, ez, eA int32
	var aS, aT, eB, eC, eD, eE, eF, eG, aU, eH, eI, eJ, ag, aV, aW, eK int32
	var eL, eM, eN, eO, eP, eQ, aX, eR, bL, eS, eT, aY, eU, bM, eV, eW int32
	var bN, bO, eX, eY, eZ, e0, e1, e2, aZ, e3, e4, e5, e6, e7, e, f int32
	var g, h, i, e8, e9, fa, fb, fc, fd, ah, fe, ff, fg int32
	y = 0
	bP = m.G1
	if bP == 2 {
		goto i
	}
	c = l0
	a0 = y
	a1 = y
	n = y
j:
	bY = m.G1
	if bY == 2 {
		goto k
	}
	d = y
l:
	b5 = m.G1
	if b5 == 0 {
		goto m
	}
	A = a0
	B = a1
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	j = A
	C = B
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	D = C
	E = n
r:
	b9 = m.G1
	if D != 0 {
		goto s
	}
	a5 = 1
t:
	ak = 0
	ca = m.G1
	if base.B2i32(ca == ak)|base.B2i32(d == ak) != 0 {
		goto u
	}
	a6 = ak
v:
	if a6 != 0 {
		goto w
	}
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	s = j
	G = D
	H = E
z:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
	l = H
B:
	ci = m.G1
	if ci == 0 {
		goto C
	}
	a8 = G
D:
	am = s
	t = a8
	k = l
c:
	cj = m.G1
	if cj == 0 {
		goto E
	}
	I = am
	J = t
F:
	cl = m.G1
	if I != 0 {
		goto G
	}
	ba = 1
H:
	if ba != 0 {
		goto I
	}
J:
	co = m.G1
	if co == 0 {
		goto K
	}
	L = c
	N = I
	ap = J
L:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
	q = N
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
	bf = L
	bg = q
	bh = ap
P:
	bi = bf
	aq = bg
	bj = bh
	bk = k
Q:
	cu = m.G1
	if cu == 0 {
		goto R
	}
	bl = bi
	ar = aq
	as = bj
	at = bk
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	O = bl
U:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
W:
	cz = m.G1
	if cz == 0 {
		goto X
	}
	P = O
	u = ar
	Q = as
	R = at
d:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
Z:
	cC = m.G1
	if cC == 0 {
		goto aa
	}
	bm = P
	au = u
	av = Q
	aw = R
ab:
	cD = m.G1
	if cD == 0 {
		goto ac
	}
	S = bm
ad:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
af:
	cH = m.G1
	if cH == 0 {
		goto ag
	}
	ax = S
	T = au
	U = av
	V = aw
ah:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
aj:
	dc = m.G1
	if dc == 0 {
		goto ak
	}
	W = ax
al:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
an:
	dg = m.G1
	if dg == 0 {
		goto ao
	}
	bu = W
	bv = T
	X = U
	aC = V
ap:
	dh = m.G1
	if dh == 0 {
		goto aq
	}
	Y = bu
	Z = bv
ar:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 9) != 0 {
		goto as
	}
at:
	dQ = m.G1
	if dQ == 0 {
		goto au
	}
	r = Y
	v = Z
	w = X
	x = aC
b:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 10) != 0 {
		goto av
	}
aw:
	dT = m.G1
	if dT == 0 {
		goto ax
	}
	bA = r
	aJ = v
	aK = w
	aL = x
ay:
	dU = m.G1
	if dU == 0 {
		goto az
	}
	ab = bA
aA:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 11) != 0 {
		goto aB
	}
aC:
	dY = m.G1
	if dY == 0 {
		goto aD
	}
	aM = ab
	ac = aJ
	ad = aK
	ae = aL
aE:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 12) != 0 {
		goto aF
	}
aG:
	et = m.G1
	if et == 0 {
		goto aH
	}
	af = aM
aI:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(d == 13) != 0 {
		goto aJ
	}
aK:
	ex = m.G1
	if ex == 0 {
		goto aL
	}
	aR = af
	bI = ac
	bJ = ad
	bK = ae
aM:
	ey = m.G1
	if ey == 0 {
		goto aN
	}
	aS = aR
	aT = bI
aO:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 14) != 0 {
		goto aP
	}
aQ:
	e7 = m.G1
	if e7 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 16
	bT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	bV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = bU
	a0 = bX
	a1 = bV
	n = bW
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
	ah = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = e
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = h
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 16
	m.StepsLeft = b
	return 0
k:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	d = b4
	goto l
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	A = a2
	B = base.B2i32(a2 == 0)
	goto n
o:
	if B != 0 {
		bl = c
		ar = A
		as = B
		at = n
		goto S
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A - -64)))
	j = a3
	C = base.B2i32(a3 == 0)
	goto p
q:
	if C != 0 {
		am = j
		t = C
		k = n
		goto c
	}
	b8 = base.B2i32(c == j)
	if c == j {
		am = j
		t = b8
		k = n
		goto c
	}
	a4 = j & 3
	if a4 != 0 {
		P = c
		u = j
		Q = a4
		R = n
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = ai & 2048
	if aj != 0 {
		P = c
		u = j
		Q = ai
		R = aj
		goto d
	}
	D = base.B2i32(ai&16415 != 16389)
	E = aj
	goto r
s:
	a5 = b9
	goto t
u:
	a6 = a5
	goto v
w:
	m.StepsLeft = b - 1
	Fn7533(m, j)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		e = c
		f = j
		g = D
		h = E
		i = 0
		goto a
	}
	goto x
y:
	o = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cd = base.B2i32(o == 0)
	if o == 0 {
		bm = c
		au = cd
		av = o
		aw = E
		goto ab
	}
	F = *(*int32)(unsafe.Add(a, uint32(o+8)))
	ce = base.B2i32(F < 0)
	if F < 0 {
		ax = c
		T = ce
		U = o
		V = F
		goto ah
	}
	s = 0
	G = o
	H = F
	goto z
A:
	al = 1
	m.StepsLeft = b - 1
	cg = Fn9655(m, H, al, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == al {
		e = c
		f = s
		g = G
		h = H
		i = al
		goto a
	}
	l = cg
	goto B
C:
	if l == -1 {
		bu = c
		bv = s
		X = G
		aC = l
		goto ap
	}
	a7 = base.B2i32(l&1 == 0)
	if l&1 == 0 {
		bi = c
		aq = s
		bj = a7
		bk = l
		goto Q
	}
	a8 = a7
	goto D
E:
	ck = base.B2i32(c == 0)
	if c == 0 {
		r = c
		v = ck
		w = t
		x = k
		goto b
	}
	a9 = c & 3
	if a9 != 0 {
		r = c
		v = a9
		w = t
		x = k
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = an & 2048
	if ao != 0 {
		r = c
		v = an
		w = ao
		x = k
		goto b
	}
	I = base.B2i32(an&16415 != 16389)
	J = ao
	goto F
G:
	ba = cl
	goto H
I:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 2) != 0 {
		goto aS
	}
aT:
	goto J
aS:
	m.StepsLeft = b - 1
	Fn7533(m, c)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		e = c
		f = I
		g = J
		h = k
		i = 2
		goto a
	}
	goto aT
K:
	p = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cp = base.B2i32(p == 0)
	if p == 0 {
		bA = p
		aJ = cp
		aK = J
		aL = k
		goto ay
	}
	K = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bb = base.B2i32(K < 0)
	if K < 0 {
		aM = p
		ac = K
		ad = bb
		ae = k
		goto aE
	}
	L = p
	N = K
	ap = bb
	goto L
M:
	bc = 1
	m.StepsLeft = b - 1
	cr = Fn9655(m, N, bc, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == bc {
		e = L
		f = N
		g = ap
		h = k
		i = 3
		goto a
	}
	q = cr
	goto N
O:
	bd = base.B2i32(q == -1)
	if q == -1 {
		aR = L
		bI = q
		bJ = bd
		bK = k
		goto aM
	}
	be = 0 - q&1
	bf = be
	bg = be & 6
	bh = bd
	goto P
R:
	m.StepsLeft = b
	return aq
T:
	cw = *(*int32)(unsafe.Add(a, _consts[11]))
	O = cw
	goto U
V:
	m.StepsLeft = b - 1
	Fn3962(m, O, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		e = O
		f = ar
		g = as
		h = at
		i = 4
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn4072(m, u)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		e = P
		f = u
		g = Q
		h = R
		i = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cE = *(*int32)(unsafe.Add(a, _consts[11]))
	S = cE
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3962(m, S, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		e = S
		f = au
		g = av
		h = aw
		i = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	ay = 0
	cJ = m.G1
	if cJ == 2 {
		goto aU
	}
	bo = ay
	bp = ay
aV:
	cQ = m.G1
	if cQ == 2 {
		goto aW
	}
	bq = ay
aX:
	cX = m.G1
	if cX == 0 {
		goto aY
	}
	aA = bo
	aB = bp
aZ:
	cZ = m.G1
	bs = 0
	if base.B2i32(cZ == bs)|base.B2i32(bq == bs) != 0 {
		goto a0
	}
a1:
	c1 = m.G1
	if c1 == 0 {
		goto a2
	}
e:
	db = m.G1
	if db == 1 {
		e = ax
		f = T
		g = U
		h = V
		i = 7
		goto a
	}
	goto aj
aU:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(bn)))
	cP = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = cP
	bp = cO
	goto aV
a3:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aB
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aA
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	goto e
aW:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bq = cW
	goto aX
aY:
	cY = m.G0
	az = cY - 16
	m.G0 = az
	br = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = br
	aA = br
	aB = az
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn8056(m, aA)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto a3
	}
	goto a1
a2:
	m.G0 = aB + 16
	goto e
ak:
	dd = *(*int32)(unsafe.Add(a, _consts[11]))
	W = dd
	goto al
am:
	m.StepsLeft = b - 1
	Fn3962(m, W, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		e = W
		f = T
		g = U
		h = V
		i = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	di = *(*int32)(unsafe.Add(a, uint32(X+24)))
	dj = *(*int32)(unsafe.Add(a, _consts[67]))
	Y = dj
	Z = di
	goto ar
as:
	dl = m.G1
	if dl == 2 {
		goto a4
	}
	aa = 16834473
	aE = Y
	aF = Z
a5:
	dt = m.G1
	if dt == 2 {
		goto a6
	}
	aG = 0
a7:
	dA = m.G1
	bw = 0
	if base.B2i32(dA == bw)|base.B2i32(aG == bw) != 0 {
		goto a8
	}
	aH = aa
a9:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(aG == 1) != 0 {
		goto ba
	}
bb:
	dF = m.G1
	if dF == 0 {
		goto bc
	}
bd:
	dP = m.G1
	if dP == 1 {
		e = Y
		f = Z
		g = X
		h = aC
		i = 9
		goto a
	}
	goto at
a4:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aD)))
	dr = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aa = dq
	aE = dr
	aF = ds
	goto a5
f:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bz
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = by
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto bd
a6:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aG = dz
	goto a7
a8:
	m.StepsLeft = b - 1
	dB = Fn4068(m, aa, aE, aF)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		by = aa
		bz = 0
		goto f
	}
	aH = dB
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn4091(m, aH)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dE = m.G1
	if dE == bx {
		by = aH
		bz = bx
		goto f
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	Fn4072(m, r)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		e = r
		f = v
		g = w
		h = x
		i = 10
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dV = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = dV
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3962(m, ab, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		e = ab
		f = aJ
		g = aK
		h = aL
		i = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	aN = 0
	d0 = m.G1
	if d0 == 2 {
		goto be
	}
	bC = aN
	bD = aN
bf:
	d7 = m.G1
	if d7 == 2 {
		goto bg
	}
	bE = aN
bh:
	ee = m.G1
	if ee == 0 {
		goto bi
	}
	aP = bC
	aQ = bD
bj:
	eg = m.G1
	bG = 0
	if base.B2i32(eg == bG)|base.B2i32(bE == bG) != 0 {
		goto bk
	}
bl:
	ei = m.G1
	if ei == 0 {
		goto bm
	}
g:
	es = m.G1
	if es == 1 {
		e = aM
		f = ac
		g = ad
		h = ae
		i = 12
		goto a
	}
	goto aG
be:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bB)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = d6
	bD = d5
	goto bf
bn:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aP
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	goto g
bg:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bE = ed
	goto bh
bi:
	ef = m.G0
	aO = ef - 16
	m.G0 = aO
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bF
	aP = bF
	aQ = aO
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn8056(m, aP)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto bn
	}
	goto bl
bm:
	m.G0 = aQ + 16
	goto g
aH:
	eu = *(*int32)(unsafe.Add(a, _consts[11]))
	af = eu
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3962(m, af, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		e = af
		f = ac
		g = ad
		h = ae
		i = 13
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	ez = *(*int32)(unsafe.Add(a, _consts[67]))
	eA = *(*int32)(unsafe.Add(a, uint32(aR+24)))
	aS = eA
	aT = ez
	goto aO
aP:
	eC = m.G1
	if eC == 2 {
		goto bo
	}
	ag = 16834473
	aV = aT
	aW = aS
bp:
	eK = m.G1
	if eK == 2 {
		goto bq
	}
	aX = 0
br:
	eR = m.G1
	bL = 0
	if base.B2i32(eR == bL)|base.B2i32(aX == bL) != 0 {
		goto bs
	}
	aY = ag
bt:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aX == 1) != 0 {
		goto bu
	}
bv:
	eW = m.G1
	if eW == 0 {
		goto bw
	}
bx:
	e6 = m.G1
	if e6 == 1 {
		e = aS
		f = aT
		g = bJ
		h = bK
		i = 14
		goto a
	}
	goto aQ
bo:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 12
	eG = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(aU)))
	eI = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ag = eH
	aV = eI
	aW = eJ
	goto bp
h:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bO
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bN
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aW
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 12
	goto bx
bq:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	aX = eQ
	goto br
bs:
	m.StepsLeft = b - 1
	eS = Fn4068(m, ag, aV, aW)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		bN = ag
		bO = 0
		goto h
	}
	aY = eS
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn4091(m, aY)
	a = m.M
	b = m.StepsLeft
	bM = 1
	eV = m.G1
	if eV == bM {
		bN = aY
		bO = bM
		goto h
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, b2, b3, b4, b5, b6, E, b7, b8, b9, ca, v, w, d, a6, cb int32
	var cc, cd, ce, cf, cg, ch, e, ci, S, cj, ck, o, a7, cl, a8, p int32
	var cm, cn, co, a9, ba, bb, au, T, cp, bc, cq, cr, bd, y, c, cs int32
	var U, ct, be, cu, bf, cv, bg, cw, cx, bh, V, bi, W, F, cy, bj int32
	var cz, cA, cB, n, cC, bk, cD, G, bl, bm, X, r, z, cE, bn, bo int32
	var av, cF, H, cG, cH, cI, cJ, cK, I, cL, cM, cN, cO, cP, J, A int32
	var bp, bq, aw, cQ, cR, cS, cT, cU, cV, cW, Y, cX, cY, br, cZ, c0 int32
	var ax, s, c1, Z, c2, bs, c3, c4, aa, c5, c6, ab, c7, c8, bt, c9 int32
	var ay, da, db, dc, az, aA, aB, dd, bu, de, df, dg, aC, aD, aE, aF int32
	var aG, dh, di, dj, dk, dl, dm, K, dn, do, dp, dq, aH, dr, ds, B int32
	var dt, du, dv, bv, bw, bx, aI, dw, by, dx, dy, dz, dA, dB, aJ, dC int32
	var bz, dD, dE, dF, dG, dH, dI, dJ, bA, dK, bB, dL, ac, dM, bC, bD int32
	var dN, dO, q, dP, bE, bF, bG, dQ, bH, dR, dS, dT, dU, dV, dW, dX int32
	var aK, dY, dZ, d0, aL, d1, aM, d2, L, ad, ae, af, d3, bI, d4, d5 int32
	var N, O, C, P, d6, d7, d8, bJ, aN, aO, aP, d9, ea, ag, eb, ec int32
	var ed, aQ, ah, ai, aj, ee, aR, ef, eg, eh, ei, ej, bK, ek, el, bL int32
	var bM, em, en, eo, ep, eq, er, es, bN, et, eu, aS, bO, aT, aU, ev int32
	var bP, ew, ex, ey, ez, eA, eB, eC, eD, bQ, eE, eF, eG, eH, eI, eJ int32
	var ak, eK, eL, eM, aV, al, am, an, eN, eO, ao, eP, eQ, eR, bR, bS int32
	var aW, bT, eS, eT, eU, aX, aY, eV, eW, eX, eY, eZ, e0, aZ, e1, e2 int32
	var e3, ap, a0, a1, e4, e5, e6, e7, e8, e9, fa, a2, fb, bU, fc, fd int32
	var a3, fe, bV, ff, fg, bW, bX, fh, fi, fj, fk, fl, fm, a4, fn, fo int32
	var fp, fq, fr, f, g, h, i, j, fs, ft, fu, fv, fw, fx, Q, fy int32
	var fz, fA int32
	var fB, D, fC, bY, k, fD, t, fE, fF, x, bZ, b0, u, aq, R, a5 int64
	var ar, as, b1, l int64
	_ = de
	at = 0
	b2 = m.G1
	if b2 == 2 {
		goto m
	}
	v = l0
	w = l1
	d = l2
	a6 = at
	D = 0
n:
	cb = m.G1
	if cb == 2 {
		goto o
	}
	e = at
p:
	ci = m.G1
	if ci != 0 {
		goto q
	}
	S = base.B2i32(v <= 0)
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	o = S
	a7 = at
t:
	cl = m.G1
	if cl == 0 {
		goto u
	}
	au = v
	T = w
v:
	cp = m.G1
	bc = 0
	if base.B2i32(cp == bc)|base.B2i32(e == bc) != 0 {
		goto w
	}
	bd = au
x:
	y = T
	c = bd
b:
	cs = m.G1
	if cs != 0 {
		goto y
	}
	U = base.B2i32(o&1 == 0)
z:
	ct = m.G1
	if U|ct == 0 {
		goto A
	}
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	bY = D
C:
	bg = U
	k = bY
D:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	W = bg
	F = o
F:
	cy = m.G1
	if W != 0 {
		goto G
	}
	bj = 1
H:
	if bj != 0 {
		goto I
	}
J:
	cB = m.G1
	if cB == 0 {
		goto K
	}
	X = W
	r = d
	z = F
L:
	cE = m.G1
	if cE == 0 {
		goto M
	}
	av = X
N:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
P:
	aH = av
f:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	B = aH
R:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	t = k
T:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	aI = c
V:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	aM = aI
X:
	d2 = m.G1
	if d2 == 0 {
		goto Y
	}
	L = aM
	ad = B
	ae = r
	af = z
	aq = t
g:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
aa:
	d5 = m.G1
	if d5 == 0 {
		goto ab
	}
	N = L
	O = ad
	C = ae
	P = af
	R = aq
c:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
ad:
	d8 = m.G1
	if d8 == 0 {
		goto ae
	}
	bJ = N
	aN = O
	aO = C
	aP = P
	a5 = R
af:
	d9 = m.G1
	if d9 == 0 {
		goto ag
	}
	ag = bJ
ah:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	ed = m.G1
	if ed == 0 {
		goto ak
	}
	aQ = ag
	ah = aN
	ai = aO
	aj = aP
	ar = a5
al:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 9) != 0 {
		goto am
	}
an:
	eI = m.G1
	if eI == 0 {
		goto ao
	}
	ak = aQ
ap:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(e == 10) != 0 {
		goto aq
	}
ar:
	eM = m.G1
	if eM == 0 {
		goto as
	}
	aV = ak
	al = ah
	am = ai
	an = aj
	as = ar
h:
	eN = m.G1
	if eN == 0 {
		goto at
	}
	ao = aV
au:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 11) != 0 {
		goto av
	}
aw:
	eR = m.G1
	if eR == 0 {
		goto ax
	}
	bR = ao
	bS = al
	aW = am
	bT = an
	b1 = as
ay:
	eS = m.G1
	if eS == 0 {
		goto az
	}
	aX = bR
	aY = bS
aA:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 12) != 0 {
		goto aB
	}
aC:
	fr = m.G1
	if fr == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fB = *(*int64)(unsafe.Add(a, uint32(E)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(E)+4))
	v = b7
	w = ca
	d = b8
	a6 = b9
	D = fB
	goto n
a:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = j
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = l
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 24
	m.StepsLeft = b
	return 0
o:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	e = ch
	goto p
q:
	S = a6
	goto r
s:
	if S != 0 {
		L = v
		ad = w
		ae = d
		af = S
		aq = D
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	o = ck
	a7 = base.B2i32(v != 1)
	goto t
u:
	a8 = 0
	if a7 == a8 {
		y = w
		c = a8
		goto b
	}
	if v != 2 {
		L = v
		ad = w
		ae = d
		af = o
		aq = D
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(w+4)))
	cm = *(*int32)(unsafe.Add(a, _consts[76]))
	if p == cm {
		y = p
		c = 0
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, _consts[77]))
	if cn == p {
		y = p
		c = 1
		goto b
	}
	co = *(*int32)(unsafe.Add(a, _consts[78]))
	if co == p {
		y = p
		c = 2
		goto b
	}
	a9 = 1
	ba = 0
	bb = base.B2i32(p&a9 == ba)
	if bb == ba {
		y = p
		c = p >> (uint(a9) % 32)
		goto b
	}
	au = bb
	T = p
	goto v
w:
	m.StepsLeft = b - 1
	cq = Fn5870(m, T)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		f = au
		g = T
		h = d
		i = o
		l = D
		j = 0
		goto a
	}
	bd = cq
	goto x
y:
	U = y
	goto z
A:
	be = o >> 1
	bg = be
	k = base.I64_extend_i32_s(be)
	goto D
B:
	m.StepsLeft = b - 1
	fC = Fn5897(m, o)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cv = m.G1
	if cv == bf {
		f = c
		g = U
		h = d
		i = o
		l = D
		j = bf
		goto a
	}
	bY = fC
	goto C
E:
	cx = base.B2i32(d == 0)
	if d == 0 {
		N = c
		O = cx
		C = d
		P = o
		R = k
		goto c
	}
	bh = d & 3
	if bh != 0 {
		N = c
		O = bh
		C = d
		P = o
		R = k
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = V & 2048
	if bi != 0 {
		N = c
		O = bi
		C = d
		P = V
		R = k
		goto c
	}
	W = base.B2i32(V&16415 != 16389)
	F = V
	goto F
G:
	bj = cy
	goto H
I:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 2) != 0 {
		goto aE
	}
aF:
	goto J
aE:
	m.StepsLeft = b - 1
	Fn7533(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		f = c
		g = W
		h = d
		i = F
		l = k
		j = 2
		goto a
	}
	goto aF
K:
	n = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cC = base.B2i32(n == 0)
	if n == 0 {
		bJ = c
		aN = cC
		aO = n
		aP = F
		a5 = k
		goto af
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n+8)))
	cD = base.B2i32(bk < 0)
	if bk < 0 {
		aQ = c
		ah = cD
		ai = n
		aj = F
		ar = k
		goto al
	}
	G = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if G&1 != 0 {
		goto aG
	}
aH:
	X = base.B2i32(G&2 == 0)
	r = n
	z = G
	goto L
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(n+56)))
	if bl != 0 {
		aV = c
		al = bl
		am = n
		an = G
		as = k
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n+96)))
	if bm != 0 {
		aV = c
		al = bm
		am = n
		an = G
		as = k
		goto h
	}
	goto aH
M:
	if X != 0 {
		aH = X
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r+40)))
	bo = base.B2i32(bn == 0)
	if bn == 0 {
		aH = bo
		goto f
	}
	av = bo
	goto N
O:
	H = 0
	cG = m.G1
	if cG == 2 {
		goto aI
	}
	J = 16922139
	A = H
	bp = H
	bq = H
	aw = H
aJ:
	cQ = m.G1
	if cQ == 2 {
		goto aK
	}
	Y = H
aL:
	cX = m.G1
	if cX == 0 {
		goto aM
	}
	ax = bp
	s = bq
aN:
	c1 = m.G1
	if c1 == 0 {
		goto aO
	}
	Z = ax
aP:
	c2 = m.G1
	bs = 0
	if base.B2i32(c2 == bs)|base.B2i32(Y == bs) != 0 {
		goto aQ
	}
	aa = Z
aR:
	c5 = m.G1
	if c5 == 0 {
		goto aS
	}
	ab = aw
aT:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(Y == 1) != 0 {
		goto aU
	}
	ay = A
aV:
	da = m.G1
	if da == 0 {
		goto aW
	}
	az = J
	aA = ay
	aB = aa
aX:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(Y == 2) != 0 {
		goto aY
	}
i:
	dg = m.G1
	if dg == 0 {
		goto aZ
	}
j:
	dq = m.G1
	if dq == 1 {
		f = c
		g = av
		h = r
		i = z
		l = k
		j = 3
		goto a
	}
	goto P
aI:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	cM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = cL
	A = cP
	bp = cM
	bq = cN
	aw = cO
	goto aJ
d:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aG
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aC
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aF
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
	goto j
aK:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	Y = cW
	goto aL
aM:
	cY = m.G0
	br = cY - 16
	m.G0 = br
	m.StepsLeft = b - 1
	cZ = Fn8697(m)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ax = base.B2i32(c0 == 2)
	s = br
	goto aN
aO:
	if ax != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	Z = s + 8
	goto aP
aQ:
	m.StepsLeft = b - 1
	c3 = Fn8798(m, Z)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aC = J
		aD = A
		aE = Z
		aF = aw
		aG = 0
		goto d
	}
	aa = c3
	goto aR
aS:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ab = c6
	goto aT
aU:
	m.StepsLeft = b - 1
	c8 = Fn3969(m, 0, aa, ab, J, A)
	a = m.M
	b = m.StepsLeft
	bt = 1
	c9 = m.G1
	if c9 == bt {
		aC = J
		aD = A
		aE = aa
		aF = ab
		aG = bt
		goto d
	}
	ay = c8
	goto aV
aW:
	db = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ay
	dc = *(*int32)(unsafe.Add(a, _consts[46]))
	az = db
	aA = dc
	aB = s + 12
	goto aX
aY:
	bu = 1
	m.StepsLeft = b - 1
	de = Fn8681(m, az, aA, bu, aB)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == bu {
		aC = az
		aD = aA
		aE = aB
		aF = ab
		aG = 2
		goto d
	}
	goto i
aZ:
	m.G0 = s + 16
	goto j
Q:
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(r+8)))
	B = ds
	goto R
S:
	m.StepsLeft = b - 1
	fD = Fn9669(m, B, k, c)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		f = c
		g = B
		h = r
		i = z
		l = k
		j = 4
		goto a
	}
	t = fD
	goto T
U:
	if t < 0 {
		goto a0
	}
a1:
	bw = base.B2i32(2147483647 < uint64(t+1073741824))
	if bw == 0 {
		goto a2
	}
	aI = bw
	goto V
a0:
	bv = *(*int32)(unsafe.Add(a, _consts[67]))
	if bv != 0 {
		bR = bv
		bS = B
		aW = r
		bT = z
		b1 = t
		goto ay
	}
	goto a1
a2:
	bx = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(t)<<(uint(bx)%32) | bx
W:
	by = 0
	dx = m.G1
	if dx == 2 {
		goto a3
	}
	x = t
	bz = by
	bZ = 0
a4:
	dD = m.G1
	if dD == 2 {
		goto a5
	}
	bA = by
a6:
	dK = m.G1
	if dK == 0 {
		goto a7
	}
	ac = bz
	u = bZ
a8:
	dM = m.G1
	bC = 0
	if base.B2i32(dM == bC)|base.B2i32(bA == bC) != 0 {
		goto a9
	}
	q = ac
ba:
	dP = m.G1
	if dP == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d1 = m.G1
	if d1 == 1 {
		f = aI
		g = B
		h = r
		i = z
		l = t
		j = 5
		goto a
	}
	aM = aL
	goto X
a3:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 20
	dB = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	fE = *(*int64)(unsafe.Add(a, uint32(aJ)))
	fF = *(*int64)(unsafe.Add(a, uint32(aJ)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	x = fE
	bz = dC
	bZ = fF
	goto a4
bc:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = x
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(aK)+12)) = u
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	aL = 0
	goto e
a5:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bA = dJ
	goto a6
a7:
	if !(uint64(x+1073741824) <= 2147483647) {
		b0 = x >> 63
		dL = *(*int32)(unsafe.Add(a, _consts[66]))
		ac = dL
		u = b0 ^ x - b0
		goto a8
	}
	bB = 1
	aL = base.I32_wrap_i64(x)<<(uint(bB)%32) | bB
	goto e
a9:
	bD = 1
	m.StepsLeft = b - 1
	dN = Fn3221(m, ac, 2, bD)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == bD {
		goto bc
	}
	q = dN
	goto ba
bb:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if bE&16384 != 0 {
		goto bd
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int64)(unsafe.Add(a, uint32(dQ))) = u
	if 4294967296 <= uint64(u) {
		goto be
	}
	bH = base.B2i32(base.I32_wrap_i64(u) != 0)
bf:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bH
bg:
	if x < 0 {
		goto bh
	}
bi:
	aL = q
	goto e
bd:
	*(*int64)(unsafe.Add(a, uint32(q+12))) = u
	if base.I32_wrap_i64(u) != 0 {
		goto bj
	}
	bF = 0
bk:
	if 4294967296 <= uint64(u) {
		goto bl
	}
	bG = bF
bm:
	*(*int32)(unsafe.Add(a, uint32(q))) = bE&-16744449 | bG
	goto bg
bj:
	bF = 32768
	goto bk
bl:
	bG = 65536
	goto bm
be:
	bH = 2
	goto bf
bh:
	dR = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = dR & -8193
	goto bi
Y:
	m.StepsLeft = b
	return aM
Z:
	bI = 1
	m.StepsLeft = b - 1
	Fn8570(m, L, bI, 2)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bI {
		f = L
		g = ad
		h = ae
		i = af
		l = aq
		j = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn4072(m, C)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		f = N
		g = O
		h = C
		i = P
		l = R
		j = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ea = *(*int32)(unsafe.Add(a, _consts[11]))
	ag = ea
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3962(m, ag, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		f = ag
		g = aN
		h = aO
		i = aP
		l = a5
		j = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aR = 0
	ef = m.G1
	if ef == 2 {
		goto bn
	}
	bL = aR
	bM = aR
bo:
	em = m.G1
	if em == 2 {
		goto bp
	}
	bN = aR
bq:
	et = m.G1
	if et == 0 {
		goto br
	}
	aT = bL
	aU = bM
bs:
	ev = m.G1
	bP = 0
	if base.B2i32(ev == bP)|base.B2i32(bN == bP) != 0 {
		goto bt
	}
bu:
	ex = m.G1
	if ex == 0 {
		goto bv
	}
k:
	eH = m.G1
	if eH == 1 {
		f = aQ
		g = ah
		h = ai
		i = aj
		l = ar
		j = 9
		goto a
	}
	goto an
bn:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 8
	ej = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(bK)))
	el = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	bL = el
	bM = ek
	goto bo
bw:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aU
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aT
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 8
	goto k
bp:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bN = es
	goto bq
br:
	eu = m.G0
	aS = eu - 16
	m.G0 = aS
	bO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bO
	aT = bO
	aU = aS
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn8056(m, aT)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto bw
	}
	goto bu
bv:
	m.G0 = aU + 16
	goto k
ao:
	eJ = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = eJ
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3962(m, ak, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		f = ak
		g = ah
		h = ai
		i = aj
		l = ar
		j = 10
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	eO = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = eO
	goto au
av:
	m.StepsLeft = b - 1
	Fn3962(m, ao, 16922139, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		f = ao
		g = al
		h = am
		i = an
		l = as
		j = 11
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	eT = *(*int32)(unsafe.Add(a, uint32(aW+24)))
	eU = *(*int32)(unsafe.Add(a, _consts[67]))
	aX = eU
	aY = eT
	goto aA
aB:
	eW = m.G1
	if eW == 2 {
		goto bx
	}
	ap = 16852370
	a0 = aX
	a1 = aY
by:
	e4 = m.G1
	if e4 == 2 {
		goto bz
	}
	a2 = 0
bA:
	fb = m.G1
	bU = 0
	if base.B2i32(fb == bU)|base.B2i32(a2 == bU) != 0 {
		goto bB
	}
	a3 = ap
bC:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(a2 == 1) != 0 {
		goto bD
	}
bE:
	fg = m.G1
	if fg == 0 {
		goto bF
	}
bG:
	fq = m.G1
	if fq == 1 {
		f = aX
		g = aY
		h = aW
		i = bT
		l = b1
		j = 12
		goto a
	}
	goto aC
bx:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 12
	e0 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ap = e1
	a0 = e2
	a1 = e3
	goto by
l:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = bX
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bW
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a1
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 12
	goto bG
bz:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	a2 = fa
	goto bA
bB:
	m.StepsLeft = b - 1
	fc = Fn4068(m, ap, a0, a1)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		bW = ap
		bX = 0
		goto l
	}
	a3 = fc
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn4091(m, a3)
	a = m.M
	b = m.StepsLeft
	bV = 1
	ff = m.G1
	if ff == bV {
		bW = a3
		bX = bV
		goto l
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cd, ce, cf, cg, ch, v, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var C, u, K, bt, bu, av, aw, g, h, cr, cs, ct, cu, cv, cw, cx int32
	var e, cy, cz, bv, X, c, cA, Y, w, x, cB, bw, cC, cD, d, cE int32
	var Z, cF, bx, cG, ax, y, cH, cI, cJ, cK, cL, cM, cN, cO, D, cP int32
	var cQ, cR, cS, cT, cU, cV, by, cW, bz, cX, ay, cY, bA, bB, cZ, c0 int32
	var c1, c2, c3, c4, c5, bC, c6, c7, c8, c9, da, az, bD, db, aa, dc int32
	var ab, dd, de, df, dg, dh, di, dj, dk, dl, ac, dm, dn, do, dp, dq int32
	var dr, ds, dt, bE, bF, du, dv, bG, dw, dx, dy, dz, dA, dB, bH, dC int32
	var dD, dE, dF, dG, bI, dH, bJ, A, dI, dJ, bK, bL, bM, i, dK, dL int32
	var dM, f, t, ad, L, dN, dO, dP, E, dQ, N, dR, O, F, G, H int32
	var dS, dT, dU, aA, dV, ae, dW, aB, bN, bO, bP, af, P, ag, ah, dX int32
	var Q, dY, dZ, d0, d1, d2, R, d3, d4, d5, d6, d7, ai, bQ, bR, bS int32
	var bT, d8, d9, ea, eb, ec, ed, ee, aj, ef, eg, bU, bV, bW, aC, eh int32
	var ei, S, T, U, ak, ej, bX, al, ek, bY, el, em, V, en, bZ, I int32
	var b0, eo, b1, am, ep, eq, b2, er, J, es, aD, et, b3, eu, ev, aE int32
	var ew, ex, b4, ey, aF, aG, aH, aI, ez, eA, eB, eC, eD, eE, W, eF int32
	var eG, eH, b5, eI, an, eJ, b6, eK, eL, b7, aJ, aK, ao, aL, eM, ap int32
	var aM, aN, aO, aP, aQ, aR, aS, eN, eO, eP, b8, aT, aU, aV, aW, aX int32
	var aY, aZ, eQ, eR, aq, eS, eT, eU, b9, a0, a1, a2, a3, a4, a5, a6 int32
	var eV, eW, ar, eX, eY, eZ, ca, cb, a7, a8, a9, ba, bb, bc, e0, e1 int32
	var as, at, e2, e3, e4, cc, bd, be, bf, bg, bh, bi, bj, e5, e6, au int32
	var e7, e8, e9, bk, bl, bm, bn, bo, bp, bq, br, fa, fb, bs, fc, fd int32
	var fe, j, k, l, n, o, p, q, r, s, ff, fg, fh, fi, fj, fk int32
	var z, fl, fm, fn int32
	B = 0
	cd = m.G1
	if cd == 2 {
		goto i
	}
	C = l0
	u = l1
	K = l2
	bt = B
	bu = B
	av = B
	aw = B
	g = B
	h = B
j:
	cr = m.G1
	if cr == 2 {
		goto k
	}
	e = B
l:
	cy = m.G1
	if cy == 0 {
		goto m
	}
	X = bt
	c = bu
n:
	cA = m.G1
	if cA == 0 {
		goto o
	}
	Y = X
	w = av
	x = aw
p:
	cB = m.G1
	bw = 0
	if base.B2i32(cB == bw)|base.B2i32(e == bw) != 0 {
		goto q
	}
	d = K
r:
	cE = m.G1
	if cE != 0 {
		goto s
	}
	Z = base.B2i32(C != 3)
t:
	cF = m.G1
	if cF == 0 {
		goto u
	}
	ax = Z
	y = Y
v:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	aa = ax
x:
	dc = m.G1
	if dc == 0 {
		goto y
	}
	ab = aa
z:
	dd = m.G1
	if dd|ab != 0 {
		goto A
	}
	A = y >> 1
B:
	dI = m.G1
	if dI == 0 {
		goto C
	}
	bL = ab
D:
	bM = bL
	i = A
E:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	f = bM
	t = u
	ad = w
	L = x
G:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	E = ad
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	O = E
	F = L
	G = g
	H = h
K:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	aA = d
M:
	dV = m.G1
	if dV != 0 {
		goto N
	}
	ae = base.B2i32(aA == 0)
O:
	dW = m.G1
	if dW == 0 {
		goto P
	}
	af = f
	P = ae
	ag = O
	ah = G
Q:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
	an = af
S:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
	b7 = ag
U:
	aJ = an
	aK = P
	ao = b7
	aL = ah
e:
	eM = m.G1
	if eM == 0 {
		goto V
	}
	ap = aJ
	aM = t
	aN = aK
	aO = i
	aP = ao
	aQ = F
	aR = aL
	aS = H
W:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
Y:
	eP = m.G1
	if eP == 0 {
		goto Z
	}
	b8 = ap
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
aa:
	eQ = m.G1
	if eQ == 0 {
		goto ab
	}
	aq = b8
ac:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 8) != 0 {
		goto ad
	}
ae:
	eU = m.G1
	if eU == 0 {
		goto af
	}
	b9 = aq
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
ag:
	eV = m.G1
	if eV == 0 {
		goto ah
	}
	ar = b9
ai:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(e == 9) != 0 {
		goto aj
	}
ak:
	eZ = m.G1
	if eZ == 0 {
		goto al
	}
	ca = ar
	cb = a0
	a7 = a1
	a8 = a2
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
am:
	e0 = m.G1
	if e0 == 0 {
		goto an
	}
	as = ca
	at = cb
ao:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(e == 10) != 0 {
		goto ap
	}
aq:
	e4 = m.G1
	if e4 == 0 {
		goto ar
	}
	cc = as
	bd = at
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = bb
	bj = bc
as:
	e5 = m.G1
	if e5 == 0 {
		goto at
	}
	au = cc
au:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(e == 11) != 0 {
		goto av
	}
aw:
	e9 = m.G1
	if e9 == 0 {
		goto ax
	}
	bk = au
	bl = bd
	bm = be
	bn = bf
	bo = bg
	bp = bh
	bq = bi
	br = bj
f:
	fa = m.G1
	if fa == 0 {
		goto ay
	}
	bs = bk
az:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(e == 12) != 0 {
		goto aA
	}
aB:
	fe = m.G1
	if fe == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 36
	ch = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+24))
	co = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(v)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	C = ci
	u = cq
	K = cj
	bt = ck
	bu = cl
	av = cm
	aw = cn
	g = co
	h = cp
	goto j
a:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = s
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = r
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 36
	m.StepsLeft = b
	return 0
k:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	e = cx
	goto l
m:
	cz = m.G0
	bv = cz - 48
	m.G0 = bv
	X = base.B2i32(4 <= uint32(C))
	c = bv
	goto n
o:
	if X != 0 {
		ap = C
		aM = u
		aN = K
		aO = X
		aP = av
		aQ = aw
		aR = g
		aS = h
		goto W
	}
	Y = 16
	w = c + 36
	x = c + 32
	goto p
q:
	m.StepsLeft = b - 1
	cC = Fn5364(m, K, C, u, w, x)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		j = C
		k = u
		l = K
		n = Y
		o = w
		p = x
		q = g
		r = h
		s = 0
		goto a
	}
	d = cC
	goto r
s:
	Z = C
	goto t
u:
	if Z != 0 {
		bM = Z
		i = Y
		goto E
	}
	bx = u + 8
	cG = *(*int32)(unsafe.Add(a, uint32(bx)))
	ax = bx
	y = cG
	goto v
w:
	cI = m.G1
	if cI == 2 {
		goto aD
	}
	D = y
aE:
	cP = m.G1
	if cP == 2 {
		goto aF
	}
	by = 0
aG:
	cW = m.G1
	if cW == 0 {
		goto aH
	}
	ay = D
aI:
	cY = m.G1
	bA = 0
	if base.B2i32(cY == bA)|base.B2i32(by == bA) != 0 {
		goto aJ
	}
aK:
	c0 = m.G1
	if c0 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bD = 1
	db = m.G1
	if db == bD {
		j = ax
		k = u
		l = d
		n = y
		o = w
		p = x
		q = g
		r = h
		s = bD
		goto a
	}
	aa = az
	goto x
aD:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	D = cO
	goto aE
aM:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bB
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bC = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + bC
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ay
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + bC
	az = 0
	goto b
aF:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	by = cV
	goto aG
aH:
	if D&1 != 0 {
		goto aN
	}
	if D == 0 {
		goto c
	}
	if D&2 != 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if bz&31 != 10 {
		goto c
	}
	az = base.B2i32(bz&8192 == 0)
	goto b
aN:
	az = int32(uint32(D) >> 31)
	goto b
c:
	cX = *(*int32)(unsafe.Add(a, _consts[51]))
	ay = cX
	goto aI
aJ:
	bB = 0
	m.StepsLeft = b - 1
	Fn3962(m, ay, 16829442, bB)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aM
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if aa != 0 {
		b8 = aa
		aT = u
		aU = d
		aV = y
		aW = w
		aX = x
		aY = g
		aZ = h
		goto aa
	}
	ab = base.B2i32(y&1 == 0)
	goto z
A:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 2) != 0 {
		goto aO
	}
	bJ = y
aP:
	A = bJ
	goto B
aO:
	df = m.G1
	if df == 2 {
		goto aQ
	}
	ac = y
aR:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto aS
	}
	bE = 0
aT:
	if base.B2i32(dm == 0)|base.B2i32(bE == 0) != 0 {
		goto aU
	}
	bG = ac
aV:
	dw = m.G1
	if dw == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dH = m.G1
	if dH == 1 {
		j = ab
		k = u
		l = d
		n = y
		o = w
		p = x
		q = g
		r = h
		s = 2
		goto a
	}
	bJ = bI
	goto aP
aQ:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ac = dl
	goto aR
aX:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bF
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + bH
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = ac
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + bH
	bI = 0
	goto g
aS:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bE = dt
	goto aT
aU:
	bF = 0
	m.StepsLeft = b - 1
	du = Fn5895(m, ac, bF)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aX
	}
	bG = du
	goto aV
aW:
	bI = bG
	goto g
C:
	dJ = base.B2i32(A == 0)
	if A == 0 {
		b9 = dJ
		a0 = u
		a1 = d
		a2 = A
		a3 = w
		a4 = x
		a5 = g
		a6 = h
		goto ag
	}
	bK = base.B2i32(1025 <= uint32(A))
	if 1025 <= uint32(A) {
		ca = bK
		cb = u
		a7 = d
		a8 = A
		a9 = w
		ba = x
		bb = g
		bc = h
		goto am
	}
	bL = bK
	goto D
F:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = dM
	t = dL
	ad = c + 44
	L = c + 40
	goto G
H:
	m.StepsLeft = b - 1
	dO = Fn5293(m, d, ad, L)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = f
		k = t
		l = d
		n = i
		o = ad
		p = L
		q = g
		r = h
		s = 3
		goto a
	}
	E = dO
	goto I
J:
	if E == 0 {
		cc = f
		bd = t
		be = d
		bf = i
		bg = E
		bh = L
		bi = g
		bj = h
		goto as
	}
	N = f + t
	if uint32(N) < uint32(t) {
		bk = f
		bl = t
		bm = d
		bn = i
		bo = E
		bp = N
		bq = g
		br = h
		goto f
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(dR) < uint32(N) {
		bk = f
		bl = t
		bm = d
		bn = i
		bo = E
		bp = N
		bq = g
		br = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	O = 2
	F = N
	G = c + 44
	H = c + 40
	goto K
L:
	m.StepsLeft = b - 1
	dT = Fn5293(m, d, G, H)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		j = f
		k = t
		l = d
		n = i
		o = O
		p = F
		q = G
		r = H
		s = 4
		goto a
	}
	aA = dT
	goto M
N:
	ae = aA
	goto O
P:
	if ae != 0 {
		aJ = f
		aK = ae
		ao = O
		aL = G
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aB == 0 {
		aJ = f
		aK = aB
		ao = O
		aL = G
		goto e
	}
	bN = base.I32_div_u_s(f, i)
	bO = base.B2i32(i*bN != f)
	bP = (bN + bO) * (i*3 + 13)
	af = bP + (f - base.B2i32(f != 0))
	P = aB
	ag = bP
	ah = bO
	goto Q
R:
	Q = 0
	dY = m.G1
	if dY == 2 {
		goto aY
	}
	ai = af
	bQ = Q
	bR = Q
	bS = Q
	bT = Q
aZ:
	d8 = m.G1
	if d8 == 2 {
		goto a0
	}
	aj = Q
a1:
	ef = m.G1
	if ef == 0 {
		goto a2
	}
	S = bQ
	T = bR
	U = bS
	ak = bT
a3:
	ej = m.G1
	if ej == 0 {
		goto a4
	}
	al = ai
a5:
	ek = m.G1
	bY = 0
	if base.B2i32(ek == bY)|base.B2i32(aj == bY) != 0 {
		goto a6
	}
	V = S
a7:
	en = m.G1
	if en == 0 {
		goto a8
	}
	I = al
	b0 = V
a9:
	eo = m.G1
	if eo == 0 {
		goto ba
	}
	am = b0
bb:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aj == 1) != 0 {
		goto bc
	}
	J = am
bd:
	es = m.G1
	if es == 0 {
		goto be
	}
	aD = T
bf:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aj == 2) != 0 {
		goto bg
	}
	aE = I
bh:
	ew = m.G1
	if ew == 0 {
		goto bi
	}
bj:
	b4 = J
bk:
	ey = m.G1
	if ey == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eI = m.G1
	if eI == 1 {
		j = af
		k = t
		l = P
		n = i
		o = ag
		p = F
		q = ah
		r = H
		s = 5
		goto a
	}
	an = b5
	goto S
aY:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 20
	d2 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(R)))
	d4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ai = d3
	bQ = d7
	bR = d4
	bS = d5
	bT = d6
	goto aZ
d:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = aI
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aF
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = ak
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 20
	b5 = 0
	goto h
a0:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	aj = ee
	goto a1
a2:
	eg = m.G0
	bU = eg - 16
	m.G0 = bU
	bV = ai + 17
	bW = 24
	if uint32(bW) < uint32(bV) {
		goto bm
	}
	aC = bW
bn:
	m.StepsLeft = b - 1
	eh = Fn4548(m, aC)
	a = m.M
	b = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, _consts[13]))
	S = base.B2i32(eh == 0)
	T = aC
	U = bU
	ak = ei
	goto a3
bm:
	aC = bV
	goto bn
a4:
	if S != 0 {
		I = ai
		b0 = S
		goto a9
	}
	bX = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bX
	al = bX
	goto a5
a6:
	m.StepsLeft = b - 1
	el = Fn4431(m, al, ak, 5, T)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		aF = al
		aG = S
		aH = T
		aI = 0
		goto d
	}
	V = el
	goto a7
a8:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(V+16))) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(V+12))) = bZ
	b4 = V
	goto bk
ba:
	b1 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = b1
	am = b1
	goto bb
bc:
	m.StepsLeft = b - 1
	eq = Fn4431(m, am, ak, 8197, 24)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	er = m.G1
	if er == b2 {
		aF = I
		aG = am
		aH = T
		aI = b2
		goto d
	}
	J = eq
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(J+20))) = I
	*(*int64)(unsafe.Add(a, uint32(J+12))) = 0
	aD = J + 16
	goto bf
bg:
	b3 = 1
	m.StepsLeft = b - 1
	eu = Fn4586(m, I, b3)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == b3 {
		aF = I
		aG = J
		aH = aD
		aI = 2
		goto d
	}
	aE = eu
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(ex)
	goto bj
bl:
	m.G0 = U + 16
	b5 = b4
	goto h
T:
	b6 = 1
	m.StepsLeft = b - 1
	eK = Fn5297(m, an, i, P, F, t, b6)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == b6 {
		j = an
		k = t
		l = P
		n = i
		o = ag
		p = F
		q = ah
		r = H
		s = 6
		goto a
	}
	b7 = eK
	goto U
V:
	m.G0 = c + 48
	m.StepsLeft = b
	return ao
X:
	m.StepsLeft = b - 1
	Fn8570(m, ap, 0, 3)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		j = ap
		k = aM
		l = aN
		n = aO
		o = aP
		p = aQ
		q = aR
		r = aS
		s = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	eR = *(*int32)(unsafe.Add(a, _consts[26]))
	aq = eR
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3962(m, aq, 16984107, 0)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		j = aq
		k = aT
		l = aU
		n = aV
		o = aW
		p = aX
		q = aY
		r = aZ
		s = 8
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	eW = *(*int32)(unsafe.Add(a, _consts[26]))
	ar = eW
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3962(m, ar, 16982615, c)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		j = ar
		k = a0
		l = a1
		n = a2
		o = a3
		p = a4
		q = a5
		r = a6
		s = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1024
	e1 = *(*int32)(unsafe.Add(a, _consts[26]))
	as = e1
	at = c + 16
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3962(m, as, 16982588, at)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		j = as
		k = at
		l = a7
		n = a8
		o = a9
		p = ba
		q = bb
		r = bc
		s = 10
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	e6 = *(*int32)(unsafe.Add(a, _consts[79]))
	au = e6
	goto au
av:
	m.StepsLeft = b - 1
	Fn3962(m, au, 16984764, 0)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		j = au
		k = bd
		l = be
		n = bf
		o = bg
		p = bh
		q = bi
		r = bj
		s = 11
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	fb = *(*int32)(unsafe.Add(a, _consts[26]))
	bs = fb
	goto az
aA:
	m.StepsLeft = b - 1
	Fn3962(m, bs, 16983847, 0)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		j = bs
		k = bl
		l = bm
		n = bn
		o = bo
		p = bp
		q = bq
		r = br
		s = 12
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5397(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bw, bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG, bH, d, ax int32
	var ay, az, r, s, t, bI, bJ, bK, bL, bM, bN, bO, l, bP, aA, aB int32
	var U, u, n, bQ, aC, bR, v, bS, aD, bT, aE, bU, aF, aG, w, x int32
	var bV, aH, bW, bX, c, bY, j, aI, V, bZ, b0, W, y, b1, X, aJ int32
	var Y, aK, aL, aM, aN, o, g, aO, z, p, b2, b3, b4, b5, Z, A int32
	var aa, b6, aP, b7, B, C, b8, D, b9, ca, cb, cc, cd, E, ce, cf int32
	var cg, ch, aQ, aR, F, aS, ci, cj, ck, cl, cm, cn, co, ab, cp, cq int32
	var ac, cr, G, k, ad, cs, aT, ct, cu, ae, cv, cw, cx, cy, aU, cz int32
	var cA, aV, aW, cB, cC, cD, cE, cF, cG, H, cH, cI, cJ, aX, aY, cK int32
	var I, cL, cM, aZ, a0, cN, af, ag, ah, cO, ai, cP, cQ, cR, cS, cT int32
	var aj, cU, cV, cW, ak, al, a1, cX, cY, cZ, c0, c1, c2, c3, a2, c4 int32
	var a3, c5, c6, q, am, c7, a4, c8, a5, c9, da, h, db, dc, a6, J int32
	var a7, a8, a9, dd, de, df, dg, dh, di, dj, an, dk, dl, dm, ao, dn int32
	var ap, do, aq, K, ar, ba, dp, bb, bc, bd, be, as, bf, bg, bh, bi int32
	var bj, dq, at, bk, bl, bm, bn, bo, dr, bp, ds, dt, du, dv, dw, bq int32
	var dx, dy, au, br, dz, dA, dB, dC, dD, dE, dF, bs, dG, dH, L, dI int32
	var av, aw, dJ, bt, dK, dL, dM, dN, dO, dP, dQ, dR, bu, dS, dT, dU int32
	var dV, dW, N, O, P, Q, R, S, T, dX, dY, dZ, d0, d1, d2, i int32
	var d3, d4, d5 int32
	var bv int64
	e = 0
	bw = m.G1
	if bw == 2 {
		goto f
	}
	d = l0
	ax = e
	ay = e
	az = e
	r = e
	s = e
	t = e
g:
	bI = m.G1
	if bI == 2 {
		goto h
	}
	l = e
i:
	bP = m.G1
	if bP == 0 {
		goto j
	}
	U = ax
	u = ay
	n = az
k:
	bQ = m.G1
	if bQ == 0 {
		goto l
	}
	w = U
	x = u
m:
	bV = m.G1
	aH = 0
	if base.B2i32(bV == aH)|base.B2i32(l == aH) != 0 {
		goto n
	}
	c = r
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	aK = w
	aL = x
	aM = n
	aN = s
	o = t
q:
	g = aK
	aO = aL
	z = aM
	p = aN
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	A = aO
	aa = z
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	B = A
	C = aa
v:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	I = p
x:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	af = B
	ag = C
	ah = I
z:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	ap = af
B:
	do = m.G1
	if do == 0 {
		goto C
	}
	bb = g
	bc = ap
	bd = ag
	be = o
D:
	as = bb
	bf = bc
	bg = bd
	bh = c
	bi = ah
	bj = be
E:
	dq = m.G1
	if dq == 0 {
		goto F
	}
	at = as
	bk = bf
	bl = bg
	bm = bh
	bn = bi
	bo = bj
G:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
I:
	dW = m.G1
	if dW == 0 {
		goto J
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
	f = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = bB
	ax = bC
	ay = bH
	az = bD
	r = bE
	s = bG
	t = bF
	goto g
a:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = T
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = R
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 28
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
	l = bO
	goto i
j:
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+80)))
	U = aA
	u = base.B2i32(aB == 0)
	n = aB
	goto k
l:
	if u == 0 {
		goto K
	}
	v = U
L:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(v+86))))
	if bS&128 == 0 {
		goto M
	}
	bT = *(*int32)(unsafe.Add(a, uint32(v+80)))
	aE = bT + 24
	bU = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = aE
	aG = bU
N:
	w = aG
	x = aF
	goto m
K:
	aC = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if aC != 0 {
		as = aC
		bf = u
		bg = n
		bh = r
		bi = s
		bj = t
		goto E
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	v = bR
	goto L
M:
	aD = *(*int32)(unsafe.Add(a, uint32(v+88)))
	aF = aD
	aG = aD & 8191
	goto N
n:
	m.StepsLeft = b - 1
	bW = Fn4506(m, w, 4)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		N = w
		O = x
		P = n
		Q = r
		R = s
		S = t
		T = 0
		goto a
	}
	c = bW
	goto o
p:
	j = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(j+86))))
	if V&128 == 0 {
		goto O
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j+80)))
	W = *(*int32)(unsafe.Add(a, uint32(b0+24)))
	if 1073741824 <= uint32(W) {
		at = W
		bk = x
		bl = j
		bm = c
		bn = V
		bo = aI
		goto G
	}
	y = W
P:
	b1 = base.B2i32(y == 0)
	if y == 0 {
		Y = b1
		goto c
	}
	X = y << 2
	aJ = base.B2i32(X == 0)
	if X == 0 {
		Y = aJ
		goto c
	}
	base.MemoryCopy(m, c, aI, X)
	Y = aJ
c:
	aK = 0
	aL = Y
	aM = j
	aN = V
	o = d + 4
	goto q
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(j+88)))
	y = bZ & 8191
	goto P
s:
	if p&128 == 0 {
		goto Q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(z+80)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+24)))
	Z = b5
R:
	A = base.B2i32(uint32(Z) <= uint32(g))
	aa = Z
	goto t
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(z+88)))
	Z = b3 & 8191
	goto R
u:
	if A != 0 {
		af = A
		ag = aa
		ah = p
		goto z
	}
	aP = c + g<<2
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	B = b7
	C = aP
	goto v
w:
	D = 0
	b9 = m.G1
	if b9 == 2 {
		goto S
	}
	aQ = D
	aR = D
	F = B
	aS = D
T:
	ci = m.G1
	if ci == 2 {
		goto U
	}
	ab = D
V:
	cp = m.G1
	if cp == 0 {
		goto W
	}
	G = aQ
	k = aR
	ad = aS
X:
	cs = m.G1
	aT = 0
	if base.B2i32(cs == aT)|base.B2i32(ab == aT) != 0 {
		goto Y
	}
	ae = G
Z:
	cv = m.G1
	if cv == 0 {
		goto aa
	}
ab:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(ab == 1) != 0 {
		goto ac
	}
ad:
	cA = m.G1
	if cA == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aY = 1
	cK = m.G1
	if cK == aY {
		N = g
		O = B
		P = C
		Q = c
		R = p
		S = o
		T = aY
		goto a
	}
	I = aX
	goto x
S:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 16
	cd = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(E)))
	cf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aQ = ch
	aR = cf
	F = ce
	aS = cg
	goto T
e:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aW
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ad
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	aX = 0
	goto d
U:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ab = co
	goto V
W:
	cq = m.G0
	ac = cq - 16
	m.G0 = ac
	cr = *(*int32)(unsafe.Add(a, _consts[80]))
	G = cr
	k = ac
	ad = ac + 12
	goto X
Y:
	m.StepsLeft = b - 1
	ct = Fn7433(m, G, F, ad)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		aV = G
		aW = 0
		goto e
	}
	ae = ct
	goto Z
aa:
	if ae == 0 {
		*(*int32)(unsafe.Add(a, uint32(k))) = F
		goto ab
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	m.G0 = k + 16
	aX = cx
	goto d
ac:
	m.StepsLeft = b - 1
	Fn3982(m, 16834951, k)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cz = m.G1
	if cz == aU {
		aV = ae
		aW = aU
		goto e
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(C))) = I
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[81]))))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = aZ + 86
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	g = g + cM
	aO = a0
	z = aZ
	p = cN
	goto r
A:
	ai = 0
	cP = m.G1
	if cP == 2 {
		goto af
	}
	ak = d
	al = ai
	a1 = ai
ag:
	cX = m.G1
	if cX == 2 {
		goto ah
	}
	a2 = ai
ai:
	c4 = m.G1
	if c4 == 0 {
		goto aj
	}
	q = ak
	am = a1
ak:
	c7 = m.G1
	if q != 0 {
		goto al
	}
	a4 = 1
am:
	if a4 != 0 {
		goto an
	}
	a9 = q
ao:
	dd = m.G1
	if dd == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dn = m.G1
	if dn == 1 {
		N = g
		O = af
		P = ag
		Q = c
		R = ah
		S = o
		T = 2
		goto a
	}
	ap = ao
	goto B
af:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 12
	cT = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(aj)))
	cV = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = cU
	al = cV
	a1 = cW
	goto ag
aq:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(an))) = q
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
	ao = 0
	goto b
ah:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a2 = c3
	goto ai
aj:
	a3 = ak + 4
	c5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+80)))
	q = c6
	am = a3
	goto ak
al:
	a4 = c7
	goto am
an:
	c8 = m.G1
	a5 = 0
	if base.B2i32(c8 == a5)|base.B2i32(a2 == a5) != 0 {
		goto ar
	}
	h = al
as:
	db = m.G1
	if db == 0 {
		goto at
	}
	a8 = q
au:
	a9 = a8
	goto ao
ar:
	m.StepsLeft = b - 1
	c9 = Fn4561(m, 24)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aq
	}
	h = c9
	goto as
at:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(h))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bv
	dc = *(*int32)(unsafe.Add(a, uint32(am)))
	a6 = dc + 80
	J = *(*int32)(unsafe.Add(a, uint32(a6)))
	if J != 0 {
		goto av
	}
	a7 = h
aw:
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	if J == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn4584(m, h)
	a = m.M
	b = m.StepsLeft
	a8 = J
	goto au
av:
	a7 = J
	goto aw
ax:
	ao = h
	goto b
ap:
	ao = a9
	goto b
C:
	aq = ap + 16
	K = *(*int32)(unsafe.Add(a, uint32(aq)))
	if K != 0 {
		goto ay
	}
	ar = c
az:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if K == 0 {
		goto aA
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(ba+86))))
	if dp&128 != 0 {
	}
	m.StepsLeft = b - 1
	Fn4584(m, c)
	a = m.M
	b = m.StepsLeft
	bb = K
	bc = aq
	bd = ba
	be = ar
	goto D
ay:
	ar = K
	goto az
aA:
	m.StepsLeft = b
	return c
F:
	m.StepsLeft = b
	return as
H:
	bp = 0
	ds = m.G1
	if ds == 2 {
		goto aB
	}
	au = 4
	br = bp
aC:
	dz = m.G1
	if dz == 2 {
		goto aD
	}
	bs = bp
aE:
	dG = m.G1
	if dG == 0 {
		goto aF
	}
	av = au
	aw = br
aG:
	dJ = m.G1
	bt = 0
	if base.B2i32(dJ == bt)|base.B2i32(bs == bt) != 0 {
		goto aH
	}
aI:
	dL = m.G1
	if dL == 0 {
		goto aJ
	}
aK:
	dV = m.G1
	if dV == 1 {
		N = at
		O = bk
		P = bl
		Q = bm
		R = bn
		S = bo
		T = 3
		goto a
	}
	goto I
aB:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 8
	dw = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(bq)))
	dy = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	au = dx
	br = dy
	goto aC
aL:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = av
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aw
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	goto aK
aD:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bs = dF
	goto aE
aF:
	dH = m.G0
	L = dH - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L))) = au
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = at
	dI = *(*int32)(unsafe.Add(a, _consts[26]))
	av = dI
	aw = L
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3962(m, av, 16957968, aw)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto aL
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cj, ck, cl, cm, cn, o, co, cp, cq, cr, cs, ct, cu, cv, P int32
	var p, d, ak, aY, al, B, aZ, cw, cx, cy, cz, cA, cB, cC, e, cD int32
	var a0, a1, am, Q, cE, a2, a3, cF, cG, cH, cI, cJ, a4, cK, cL, R int32
	var a5, cM, an, cN, cO, cP, cQ, cR, cS, cT, cU, a6, cV, cW, ao, cX int32
	var a7, cY, cZ, ap, c0, c1, c2, c3, c4, c5, a8, c6, c7, c8, a9, c9 int32
	var q, da, db, S, dc, ba, bb, bc, dd, T, aq, de, bd, df, dg, dh int32
	var di, dj, U, dk, dl, dm, dn, ar, V, W, be, do, dp, dq, dr, ds int32
	var dt, du, as, dv, dw, bf, C, dx, bg, dy, dz, at, dA, au, dB, av int32
	var dC, dD, bh, dE, bi, bj, dF, dG, dH, dI, dJ, dK, X, dL, dM, dN int32
	var bk, bl, dO, aw, dP, c, bm, dQ, Y, dR, bn, dS, dT, dU, dV, dW int32
	var dX, dY, D, dZ, d0, d1, d2, d3, d4, d5, bo, d6, d7, d8, bp, bq int32
	var ax, d9, br, ay, ea, eb, bs, ec, ed, ee, ef, eg, eh, bt, ei, ej int32
	var ek, el, em, bu, en, w, eo, bv, ep, eq, bw, bx, er, Z, aa, t int32
	var es, et, eu, ev, ew, ex, az, ey, ez, eA, aA, aB, aC, eB, eC, eD int32
	var eE, eF, eG, eH, eI, by, eJ, eK, u, eL, eM, eN, eO, eP, eQ, eR int32
	var aD, eS, eT, eU, bz, eV, aE, eW, bA, bB, f, eX, ab, eY, ac, eZ int32
	var bC, ad, e0, aF, x, bD, bE, bF, bG, aG, bH, bI, bJ, aH, bK, bL int32
	var e1, E, bM, r, aI, aJ, e2, bN, e3, e4, e5, e6, e7, bO, e8, e9 int32
	var ae, bP, fa, aK, fb, fc, fd, fe, ff, fg, fh, fi, bQ, fj, fk, aL int32
	var fl, bR, fm, fn, aM, fo, fp, fq, fr, fs, ft, bS, fu, fv, fw, bT int32
	var fx, af, fy, ag, fz, bU, fA, fB, fC, fD, fE, fF, fG, F, fH, fI int32
	var fJ, fK, fL, fM, fN, bV, fO, fP, fQ, bW, bX, aN, fR, bY, aO, fS int32
	var fT, bZ, fU, fV, fW, fX, fY, fZ, b0, f0, f1, f2, f3, f4, b1, f5 int32
	var y, f6, b2, f7, f8, f9, b3, ga, gb, gc, gd, G, ge, b4, z, A int32
	var gf, b5, b6, aP, b7, b8, ah, b9, gg, ca, gh, gi, gj, ai, H, I int32
	var J, K, gk, cb, gl, gm, gn, gp, gq, L, gr, gs, gt, gu, gv, aQ int32
	var aR, aS, aT, aU, gw, gx, gy, gz, gA, gB, gC, aV, gD, cc, gE, gF int32
	var aj, gG, cd, gH, gI, ce, cf, gJ, gK, gL, gM, gN, gO, N, gP, gQ int32
	var gR, cg, gS, O, gT, gU, gV, gW, aW, gX, gY, gZ, ch, ci, g0, g int32
	var h, i, j, k, l, n, g1, g2, g3, g4, g5, g6, s, g7, g8, g9 int32
	var aX int64
	_ = gc
	v = 0
	cj = m.G1
	if cj == 2 {
		goto p
	}
	P = l0
	p = l1
	d = l2
	ak = l3
	aY = v
	al = v
	B = v
	aZ = v
q:
	cw = m.G1
	if cw == 2 {
		goto r
	}
	e = v
s:
	cD = m.G1
	if cD == 0 {
		goto t
	}
	am = aY
	Q = aZ
u:
	cE = m.G1
	a2 = 0
	if base.B2i32(cE == a2)|base.B2i32(e == a2) != 0 {
		goto v
	}
	q = am
w:
	da = m.G1
	if da == 0 {
		goto x
	}
	S = al
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	T = P
	aq = S
A:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	aw = T
C:
	dP = m.G1
	if dP == 0 {
		ci = aw
		goto D
	}
	c = aw
	bm = aq
E:
	dQ = m.G1
	if dQ == 0 {
		goto F
	}
	Y = bm
G:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	w = p
I:
	eo = m.G1
	if eo == 0 {
		goto J
	}
	Z = w
	aa = Y
	t = B
K:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
	aE = Z
M:
	eW = m.G1
	if eW == 0 {
		goto N
	}
	r = aE
	aI = q
	aJ = aa
O:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	af = aI
Q:
	fy = m.G1
	if fy == 0 {
		goto R
	}
	ag = aJ
S:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
	y = af
U:
	f6 = m.G1
	if f6 == 0 {
		goto V
	}
	ai = r
	H = d
	I = y
	J = ag
	K = t
W:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
	O = ai
Y:
	gT = m.G1
	if gT == 0 {
		goto Z
	}
aa:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	aW = O
ac:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(e == 8) != 0 {
		goto ad
	}
	ch = c
ae:
	ci = ch
D:
	g0 = m.G1
	if g0 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 32
	cn = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(o)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = co
	p = cv
	d = cp
	ak = cq
	aY = cr
	al = cs
	B = ct
	aZ = cu
	goto q
a:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = n
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = Q
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 32
	m.StepsLeft = b
	return 0
r:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	e = cC
	goto s
t:
	a0 = m.G0
	a1 = a0 - 16
	m.G0 = a1
	am = a0
	Q = a1
	goto u
v:
	a3 = 0
	cF = m.G1
	if cF == 2 {
		goto ag
	}
	R = p
	a5 = a3
ah:
	cM = m.G1
	if cM != 0 {
		goto ai
	}
	an = 0
aj:
	cN = m.G1
	cO = m.G1
	if cO == 2 {
		goto ak
	}
	a6 = a3
al:
	if base.B2i32(cN == 0)|base.B2i32(a6 == 0) != 0 {
		goto am
	}
	ao = R
an:
	cX = m.G1
	if cX == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c9 = m.G1
	if c9 == 1 {
		g = P
		h = p
		i = d
		j = am
		k = al
		l = B
		n = 0
		goto a
	}
	q = a9
	goto w
ap:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = R
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = an
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	a9 = 0
	goto e
ag:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(a4)))
	cL = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	R = cK
	a5 = cL
	goto ah
ai:
	an = a5
	goto aj
ak:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a6 = cU
	goto al
am:
	m.StepsLeft = b - 1
	cV = Fn3537(m, R)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto ap
	}
	ao = cV
	goto an
ao:
	if ao < 0 {
		ap = an
		goto f
	}
	a7 = ao & 16777215
	cY = *(*int32)(unsafe.Add(a, _consts[57]))
	if cY <= a7 {
		ap = 0
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a7<<4)+uint32(_consts[59])))
	ap = cZ
f:
	a9 = ap
	goto e
x:
	db = *(*int32)(unsafe.Add(a, uint32(q+12)))
	S = base.B2i32(db != 1)
	goto y
z:
	if S == 0 {
		goto aq
	}
	bc = S
ar:
	dd = *(*int32)(unsafe.Add(a, _consts[26]))
	T = dd
	aq = bc
	goto A
aq:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q+71))))
	bb = base.B2i32(ba&1 == 0)
	if ba&1 == 0 {
		c = P
		bm = bb
		goto E
	}
	bc = bb
	goto ar
B:
	bd = 0
	df = m.G1
	if df == 2 {
		goto as
	}
	ar = T
	V = 16861640
	W = 23
	be = bd
at:
	do = m.G1
	if do == 2 {
		goto au
	}
	as = bd
av:
	dv = m.G1
	if dv == 0 {
		goto aw
	}
	C = be
ax:
	dx = m.G1
	bg = 0
	if base.B2i32(dx == bg)|base.B2i32(as == bg) != 0 {
		goto ay
	}
	at = V
az:
	dA = m.G1
	if dA == 0 {
		goto aA
	}
	au = at
aB:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(as == 1) != 0 {
		goto aC
	}
	bh = W
aD:
	dE = m.G1
	if dE == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bl = 1
	dO = m.G1
	if dO == bl {
		g = T
		h = p
		i = d
		j = q
		k = aq
		l = B
		n = bl
		goto a
	}
	aw = bk
	goto C
as:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 16
	dj = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(U)))
	dl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ar = dk
	V = dn
	W = dl
	be = dm
	goto at
h:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bj
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ar
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = C
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 16
	bk = 0
	goto g
au:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	as = du
	goto av
aw:
	dw = m.G0
	bf = dw - 16
	m.G0 = bf
	C = bf
	goto ax
ay:
	m.StepsLeft = b - 1
	dy = Fn7512(m, V, W)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		bi = V
		bj = 0
		goto h
	}
	at = dy
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = at
	au = C + 12
	goto aB
aC:
	av = 1
	m.StepsLeft = b - 1
	dC = Fn6056(m, av, au, ar)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == av {
		bi = au
		bj = av
		goto h
	}
	bh = dC
	goto aD
aE:
	m.G0 = C + 16
	bk = bh
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = p
	Y = c + 20
	goto G
H:
	bn = 0
	dS = m.G1
	if dS == 2 {
		goto aF
	}
	D = p
aG:
	dZ = m.G1
	if dZ == 2 {
		goto aH
	}
	bo = bn
aI:
	d6 = m.G1
	d7 = m.G1
	if d7 != 0 {
		goto aJ
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	bp = d8 & 8
aK:
	if bp != 0 {
		goto aL
	}
	bq = 1
aM:
	ax = 0
	d9 = m.G1
	if base.B2i32(d9 == ax)|base.B2i32(bo == ax) != 0 {
		goto aN
	}
	br = ax
aO:
	if br != 0 {
		goto aP
	}
	bs = D
aQ:
	ec = m.G1
	if ec == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	en = m.G1
	if en == 1 {
		g = c
		h = p
		i = d
		j = q
		k = Y
		l = B
		n = 2
		goto a
	}
	w = bu
	goto I
aF:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	D = dY
	goto aG
aS:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = ay
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + bt
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = D
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + bt
	bu = 0
	goto i
aH:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bo = d5
	goto aI
aJ:
	bp = bn
	goto aK
aL:
	bq = d6
	goto aM
aN:
	br = bq
	goto aO
aP:
	ay = 0
	m.StepsLeft = b - 1
	ea = Fn7501(m, ay, D, ay)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto aS
	}
	bs = ea
	goto aQ
aR:
	bu = bs
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(Y))) = w
	bv = w + 16
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if ep&32 != 0 {
		goto aT
	}
	bw = bv
aU:
	bx = 12
	er = *(*int32)(unsafe.Add(a, uint32(w+bx)))
	Z = er
	aa = bw
	t = c + bx
	goto K
aT:
	eq = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = eq
	goto aU
L:
	et = m.G1
	if et == 2 {
		goto aV
	}
	aA = Z
	aB = v
	aC = aa
aW:
	eB = m.G1
	eC = m.G1
	if eC == 2 {
		goto aX
	}
	by = 0
aY:
	if base.B2i32(eB == 0)|base.B2i32(by == 0) != 0 {
		goto aZ
	}
	u = aB
a0:
	eL = m.G1
	if eL == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eV = m.G1
	if eV == 1 {
		g = c
		h = Z
		i = d
		j = q
		k = aa
		l = t
		n = 3
		goto a
	}
	aE = bz
	goto M
aV:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 12
	ex = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(az)))
	ez = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = ez
	aB = eA
	aC = ey
	goto aW
a2:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 12
	bz = 0
	goto j
aX:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	by = eI
	goto aY
aZ:
	m.StepsLeft = b - 1
	eJ = Fn4561(m, 32)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto a2
	}
	u = eJ
	goto a0
a1:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aX
	bz = u
	goto j
N:
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	bA = c + 8
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	f = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if f&3 == 0 {
		x = f
		goto b
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eX == 0 {
		goto a3
	}
	ab = f + 1
	if ab&3 == 0 {
		x = ab
		goto b
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if eY == 0 {
		E = ab
		goto c
	}
	ac = f + 2
	if ac&3 == 0 {
		x = ac
		goto b
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if eZ == 0 {
		E = ac
		goto c
	}
	bC = 3
	ad = f + bC
	if ad&bC == 0 {
		x = ad
		goto b
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if e0 == 0 {
		E = ad
		goto c
	}
	aF = f + 4
	if aF&3 != 0 {
		E = aF
		goto c
	}
	x = aF
b:
	bD = x - 5
	bE = x - 4
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = 4
	bG = bD + bF
	aG = bE + bF
	bH = *(*int32)(unsafe.Add(a, uint32(aG)))
	bI = -2139062144
	if (16843008-bH|bH)&bI == bI {
		bD = bG
		bE = aG
		goto a4
	}
	bJ = bG
	aH = aG
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 1
	bL = bJ + bK
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if e1 != 0 {
		bJ = bL
		aH = aH + bK
		goto a5
	}
	E = bL
c:
	bM = E - f
a6:
	m.StepsLeft = b - 1
	Fn9555(m, bB+20, f, bM)
	a = m.M
	b = m.StepsLeft
	r = bA
	aI = f
	aJ = bB
	goto O
a3:
	bM = 0
	goto a6
P:
	bN = 0
	e3 = m.G1
	if e3 == 2 {
		goto a7
	}
	ae = d
	bP = bN
a8:
	fa = m.G1
	if fa != 0 {
		goto a9
	}
	aK = 0
ba:
	fb = m.G1
	fc = m.G1
	if fc == 2 {
		goto bb
	}
	bQ = bN
bc:
	if base.B2i32(fb == 0)|base.B2i32(bQ == 0) != 0 {
		goto bd
	}
	aL = ae
be:
	fl = m.G1
	if fl == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fx = m.G1
	if fx == 1 {
		g = c
		h = r
		i = d
		j = aI
		k = aJ
		l = t
		n = 4
		goto a
	}
	af = bT
	goto Q
bg:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ae
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aK
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 8
	bT = 0
	goto k
a7:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 8
	e7 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bO)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ae = e8
	bP = e9
	goto a8
a9:
	aK = bP
	goto ba
bb:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bQ = fi
	goto bc
bd:
	m.StepsLeft = b - 1
	fj = Fn3537(m, ae)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bg
	}
	aL = fj
	goto be
bf:
	if aL < 0 {
		aM = aK
		goto l
	}
	bR = aL & 16777215
	fm = *(*int32)(unsafe.Add(a, _consts[57]))
	if fm <= bR {
		aM = 0
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bR<<4)+uint32(_consts[59])))
	aM = fn
l:
	bT = aM
	goto k
R:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d
	*(*int32)(unsafe.Add(a, uint32(c+108))) = af
	ag = c + 28
	goto S
T:
	bU = 0
	fA = m.G1
	if fA == 2 {
		goto bh
	}
	F = d
bi:
	fH = m.G1
	if fH == 2 {
		goto bj
	}
	bV = bU
bk:
	fO = m.G1
	fP = m.G1
	if fP != 0 {
		goto bl
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	bW = fQ & 8
bm:
	if bW != 0 {
		goto bn
	}
	bX = 1
bo:
	aN = 0
	fR = m.G1
	if base.B2i32(fR == aN)|base.B2i32(bV == aN) != 0 {
		goto bp
	}
	bY = aN
bq:
	if bY != 0 {
		goto br
	}
	bZ = F
bs:
	fU = m.G1
	if fU == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f5 = m.G1
	if f5 == 1 {
		g = c
		h = r
		i = d
		j = af
		k = ag
		l = t
		n = 5
		goto a
	}
	y = b1
	goto U
bh:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	F = fG
	goto bi
bu:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = aO
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	b0 = 4
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + b0
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = F
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + b0
	b1 = 0
	goto m
bj:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	bV = fN
	goto bk
bl:
	bW = bU
	goto bm
bn:
	bX = fO
	goto bo
bp:
	bY = bX
	goto bq
br:
	aO = 0
	m.StepsLeft = b - 1
	fS = Fn7501(m, aO, F, aO)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bu
	}
	bZ = fS
	goto bs
bt:
	b1 = bZ
	goto m
V:
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	b2 = y + 16
	f7 = *(*int32)(unsafe.Add(a, uint32(r)))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if f8&32 != 0 {
		goto bv
	}
	b3 = b2
bw:
	ga = *(*int32)(unsafe.Add(a, uint32(y+12)))
	m.StepsLeft = b - 1
	Fn9555(m, f7+8, b3, ga)
	a = m.M
	b = m.StepsLeft
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	gc = Fn9276(m, 16948201, 3, gb+40)
	a = m.M
	b = m.StepsLeft
	gd = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = G
	ge = *(*int32)(unsafe.Add(a, uint32(G+108)))
	if uint32(ge) < 4 {
		ah = -1
		goto d
	}
	b4 = G + 104
	m.StepsLeft = b - 1
	Fn8060(m, b4)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(b4)))
	A = *(*int32)(unsafe.Add(a, uint32(G+100)))
	gf = base.B2i32(uint32(A) <= uint32(z))
	if gf == 0 {
		goto bx
	}
	b5 = (z-A)>>2 + 1
by:
	b6 = *(*int32)(unsafe.Add(a, uint32(G+108)))
	aP = int32(uint32(b6) >> 2)
	if aP != 0 {
		goto bz
	}
bA:
	if uint32(A) <= uint32(z) {
		goto bB
	}
	b8 = (A - z) >> 2
bC:
	ah = (aP + 1073739776 - b8) << 2
d:
	*(*int32)(unsafe.Add(a, uint32(gd+28))) = ah
	b9 = 4
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	gh = *(*int32)(unsafe.Add(a, uint32(ca)))
	gi = *(*int32)(unsafe.Add(a, uint32(ca+b9)))
	gj = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = gj
	H = c + b9
	I = gg
	J = gh
	K = gi
	goto W
bv:
	f9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = f9
	goto bw
bx:
	b5 = (A - z) >> 2
	goto by
bz:
	b7 = 0
	if uint32(b6) < 8196 {
		ah = b7
		goto d
	}
	if uint32(aP-2048) < uint32(b5) {
		ah = b7
		goto d
	}
	goto bA
bB:
	b8 = (z-A)>>2 + 1
	goto bC
X:
	cb = 0
	gl = m.G1
	if gl == 2 {
		goto bD
	}
	aQ = I
	aR = J
	aS = K
	aT = ai
	aU = cb
bE:
	gw = m.G1
	if gw == 2 {
		goto bF
	}
	aV = cb
bG:
	gD = m.G1
	cc = 0
	if base.B2i32(gD == cc)|base.B2i32(aV == cc) != 0 {
		goto bH
	}
	aj = aU
bI:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(aV == 1) != 0 {
		goto bJ
	}
bK:
	gI = m.G1
	if gI == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gS = m.G1
	if gS == 1 {
		g = c
		h = ai
		i = H
		j = I
		k = J
		l = K
		n = 6
		goto a
	}
	O = cg
	goto Y
bD:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 20
	gq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(L)))
	gs = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aQ = gr
	aR = gs
	aS = gt
	aT = gu
	aU = gv
	goto bE
o:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = cf
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = ce
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 20
	cg = 0
	goto n
bF:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	aV = gC
	goto bG
bH:
	m.StepsLeft = b - 1
	gE = Fn4561(m, 576)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		ce = aU
		cf = 0
		goto o
	}
	aj = gE
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn9331(m, aQ, aj, aR, aS, aT)
	a = m.M
	b = m.StepsLeft
	cd = 1
	gH = m.G1
	if gH == cd {
		ce = aj
		cf = cd
		goto o
	}
	goto bK
bL:
	cg = aj
	goto n
Z:
	*(*int32)(unsafe.Add(a, uint32(H))) = O
	goto aa
ab:
	m.StepsLeft = b - 1
	gV = Fn9338(m, O)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		g = c
		h = O
		i = H
		j = I
		k = J
		l = K
		n = 7
		goto a
	}
	aW = gV
	goto ac
ad:
	m.StepsLeft = b - 1
	gY = Fn5460(m, c, aW, ak)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		g = c
		h = aW
		i = H
		j = I
		k = J
		l = K
		n = 8
		goto a
	}
	ch = gY
	goto ae
af:
	m.G0 = Q + 16
	m.StepsLeft = b
	return ci
}
func Fn5470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aS, aT, aU, aV, aW, j, aX, aY, aZ, a0, a1, a2, w, g, P int32
	var Q, x, y, a3, a4, a5, a6, a7, a8, a9, R, ba, z, S, T, A int32
	var U, p, bb, q, bc, V, bd, k, r, c, d, be, B, W, bf, C int32
	var D, bg, X, bh, s, Y, Z, aa, bi, t, ab, ac, bj, ad, bk, ae int32
	var E, af, bl, ag, bm, ah, bn, bo, bp, ai, aj, F, ak, bq, al, br int32
	var bs, bt, bu, bv, am, bw, bx, e, f, an, ao, ap, u, G, by, aq int32
	var ar, bz, bA, bB, bC, bD, as, bE, bF, H, at, bG, bH, bI, bJ, bK int32
	var bL, bM, au, bN, bO, v, bP, I, J, bQ, av, bR, bS, bT, bU, bV int32
	var bW, bX, bY, aw, bZ, b0, b1, b2, b3, ax, ay, az, aA, b4, aB, aC int32
	var aD, aE, aF, b5, h, b6, aG, aH, b7, K, L, b8, b9, N, aI, ca int32
	var aJ, aK, aL, O, cb, aM, cc, aN, aO, aP, o, aQ, aR, l, cd, ce int32
	var cf, cg, ch, ci, cj, n, ck, cl, cm int32
	i = 0
	aS = m.G1
	if aS == 2 {
		goto e
	}
	w = l0
	g = l2
	P = i
	Q = i
	x = i
	y = i
f:
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	R = i
h:
	ba = m.G1
	if ba == 0 {
		goto i
	}
	A = P
	U = Q
	p = i
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	u = A
	G = U
l:
	by = m.G1
	aq = 0
	if base.B2i32(by == aq)|base.B2i32(R == aq) != 0 {
		goto m
	}
n:
	b3 = m.G1
	if b3 == 0 {
		goto o
	}
	ax = u
	ay = G
	az = x
	aA = y
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	aC = ay
	aD = aA
r:
	aE = aC
	aF = aD
s:
	b5 = m.G1
	if b5 == 0 {
		goto t
	}
	aR = aF
u:
	l = aR
b:
	cd = m.G1
	if cd == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 24
	aW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = aX
	g = a2
	P = aY
	Q = aZ
	x = a0
	y = a1
	goto f
w:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = y
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
	m.StepsLeft = b
	return 0
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	R = a9
	goto h
i:
	if g != 0 {
		z = l1 + 4
		S = *(*int32)(unsafe.Add(a, uint32(z)))
		T = S + 1
		*(*int32)(unsafe.Add(a, uint32(z))) = T
		A = T
		U = S
		p = z
		goto j
	}
	m.StepsLeft = b
	return 0
k:
	if A == 0 {
		goto x
	}
y:
	k = 0
	r = g
	c = g
	d = k
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	switch be - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		l = k
		goto b
	default:
		e = c
		f = d
	}
a:
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		r = e
		c = an
		d = f
		goto z
	}
	ao = e
	ap = f
C:
	if ap != 0 {
		l = k
		goto b
	}
	aE = ao
	aF = k
	goto s
D:
	u = q
	G = bc
	goto l
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = base.B2i32(1073741824 <= uint32(q))
	if 1073741824 <= uint32(q) {
		goto D
	}
	V = q << 2
	if V != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = 1
	goto y
E:
	bd = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	base.MemoryFill(m, bd, int32(0), V)
	goto F
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	if F&8 != 0 {
		l = k
		goto b
	}
	ak = 12
	bq = *(*int32)(unsafe.Add(a, uint32(c+ak)))
	al = bq << 2
	br = *(*int32)(unsafe.Add(a, uint32(l1+ak)))
	bs = *(*int32)(unsafe.Add(a, uint32(al+br)))
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if bs == bt {
		goto G
	}
	am = 0
H:
	bw = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bw <= am {
		goto I
	}
	if d != 0 {
		goto J
	}
	bx = base.B2i32(F&32 == 0)
	if F&32 == 0 {
		ax = r
		ay = bx
		az = c
		aA = k
		goto p
	}
	e = r
	f = c
	goto a
B:
	B = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if B == 10 {
		goto K
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[81]))))
	if W == 0 {
		goto L
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[82]))))
	C = bf + 17967968
	D = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bg == 79 {
		goto N
	}
	X = D + 4
	if X != W<<2 {
		C = C + 1
		D = X
		goto M
	}
	e = c
	f = d
	goto a
K:
	ao = c
	ap = d
	goto C
L:
	e = c
	f = d
	goto a
N:
	bh = *(*int32)(unsafe.Add(a, uint32(c+24)))
	s = *(*int32)(unsafe.Add(a, uint32(D+bh)))
	if s == 0 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = 12
	aa = s + Z
	bi = *(*int32)(unsafe.Add(a, uint32(aa)))
	t = bi << 2
	ab = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	ac = t + ab
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if Y == bj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	ae = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(t+ae))) = 0
	E = ae
	af = 1
Q:
	*(*int32)(unsafe.Add(a, uint32(t+E))) = af
	if s != d {
		goto R
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s+28)))
	ag = 0
	bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	ah = bm << 2
	bn = *(*int32)(unsafe.Add(a, uint32(ab+ah)))
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if bn == bo {
		goto S
	}
	ai = ag
T:
	if ai < bl {
		goto U
	}
	aj = ag
V:
	e = c
	f = aj
	goto a
O:
	e = c
	f = d
	goto a
P:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(t+ad)))
	E = ad
	af = bk + 1
	goto Q
R:
	e = c
	f = d
	goto a
S:
	bp = *(*int32)(unsafe.Add(a, uint32(ah+E)))
	ai = bp
	goto T
U:
	aj = d
	goto V
G:
	bu = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(al+bu)))
	am = bv
	goto H
I:
	e = r
	f = d
	goto a
J:
	m.StepsLeft = b
	return 0
m:
	ar = 0
	bz = m.G1
	if bz == 2 {
		goto W
	}
	H = 4
	at = ar
X:
	bG = m.G1
	if bG == 2 {
		goto Y
	}
	au = ar
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	I = H
	J = at
ab:
	bQ = m.G1
	av = 0
	if base.B2i32(bQ == av)|base.B2i32(au == av) != 0 {
		goto ac
	}
ad:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
af:
	b2 = m.G1
	if b2 == 1 {
		goto w
	}
	goto n
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(as)))
	bF = *(*int32)(unsafe.Add(a, uint32(as)+4))
	H = bE
	at = bF
	goto X
ag:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = J
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	goto af
Y:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	au = bM
	goto Z
aa:
	bO = m.G0
	v = bO - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	bP = *(*int32)(unsafe.Add(a, _consts[26]))
	I = bP
	J = v
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3962(m, I, 16957968, J)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ag
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aB = 0
	if g == az {
		l = aB
		goto b
	}
	aC = ax
	aD = aB
	goto r
t:
	h = g
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b6 != 2 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[81]))))
	if aH == 0 {
		goto d
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[82]))))
	K = b7 + 17967968
	L = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	switch b8 - 67 {
	case 0:
		goto aj
	default:
	case 12:
		goto ak
	}
c:
	aN = L + 4
	if aH<<2 != aN {
		K = K + 1
		L = aN
		goto ai
	}
d:
	aO = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aP = 4
	o = *(*int32)(unsafe.Add(a, uint32(h+aP)))
	*(*int32)(unsafe.Add(a, uint32(aO+aP))) = o
	if o != 0 {
		goto al
	}
am:
	aQ = 1
	if h == aE {
		l = aQ
		goto b
	}
	if o != 0 {
		h = o
		goto ah
	}
	aR = aQ
	goto u
aj:
	cb = *(*int32)(unsafe.Add(a, uint32(w+8)))
	aM = cb + 96
	cc = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = cc - 1
	goto c
ak:
	b9 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	N = *(*int32)(unsafe.Add(a, uint32(L+b9)))
	aI = N + 28
	ca = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = ca - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(N+8)))
	aL = 4
	O = *(*int32)(unsafe.Add(a, uint32(N+aL)))
	*(*int32)(unsafe.Add(a, uint32(aK+aL))) = O
	if O == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O+8))) = aK
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = aO
	goto am
v:
	m.StepsLeft = b
	return l
}
func Fn5489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a2, a3, a4, a5, a6, f, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, e, i, l, H, I, J, ar, as, z, K, bh, bi, bj, bk, bl int32
	var bm, bn, j, bo, bp, at, bq, A, c, br, au, bs, av, L, bt, bu int32
	var bv, bw, bx, ab, by, bz, bA, B, aw, ax, bB, bC, bD, bE, bF, bG int32
	var bH, ac, bI, bJ, ay, az, aA, ad, C, bK, bL, aB, bM, bN, bO, N int32
	var bP, bQ, aC, bR, aD, bS, aE, aF, bT, bU, bV, bW, bX, bY, ae, bZ int32
	var b0, b1, aG, b2, O, b3, aH, b4, b5, P, af, Q, b6, ag, b7, b8 int32
	var D, b9, aI, aJ, d, E, F, aK, ca, cb, cc, cd, ah, ai, R, k int32
	var ce, cf, cg, g, ch, ci, aL, aM, aN, cj, ck, aO, cl, S, y, cm int32
	var cn, co, cp, aj, cq, cr, aP, cs, ct, T, U, V, cu, aQ, cv, cw int32
	var n, cx, aR, aS, ak, cy, aT, cz, cA, W, X, al, cB, aU, cC, cD int32
	var o, cE, Y, aV, Z, cF, cG, aa, am, an, cH, aW, cI, cJ, G, cK int32
	var aX, aY, aZ, ao, a0, ap, cL, aq, cM, p, q, r, s, t, u, v int32
	var w, cN, cO, cP, cQ, cR, cS, h, cT, cU, cV int32
	var a1 int64
	x = 0
	a2 = m.G1
	if a2 == 2 {
		goto e
	}
	e = l0
	i = l1
	l = l2
	H = l3
	I = l4
	J = x
	ar = x
	as = x
	z = x
	K = x
f:
	bh = m.G1
	if bh == 2 {
		goto g
	}
	j = x
h:
	bo = m.G1
	if bo == 0 {
		goto i
	}
	A = ar
	c = as
j:
	br = m.G1
	if A != 0 {
		goto k
	}
	au = 1
l:
	if au != 0 {
		goto m
	}
	d = l
	E = H
	F = I
	aK = J
n:
	ca = m.G1
	if ca == 0 {
		goto o
	}
	ai = aK
	R = A
	k = K
p:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 2) != 0 {
		goto q
	}
	g = ai
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	S = R
	y = z
t:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 3) != 0 {
		goto u
	}
v:
	co = m.G1
	if co == 0 {
		goto w
	}
	aj = E
x:
	cq = m.G1
	if cq == 0 {
		goto y
	}
	T = aj
	U = F
	V = S
z:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(j == 4) != 0 {
		goto A
	}
	n = g
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	W = T
	X = U
	al = V
D:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 5) != 0 {
		goto E
	}
	o = n
F:
	cE = m.G1
	if cE == 0 {
		goto G
	}
	aa = d
	am = W
	an = X
H:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 6) != 0 {
		goto I
	}
	G = e
J:
	cK = m.G1
	if cK == 0 {
		goto K
	}
	a0 = aa
L:
	ap = a0
M:
	cL = m.G1
	if cL == 0 {
		goto N
	}
b:
	cM = m.G1
	if cM == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
e:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 40
	a6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+28))
	be = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = a7
	i = bg
	l = a8
	H = a9
	I = ba
	J = bb
	ar = bc
	as = bd
	z = be
	K = bf
	goto f
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = w
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = v
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 40
	m.StepsLeft = b
	return
g:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	j = bn
	goto h
i:
	bp = m.G0
	at = bp - 16
	m.G0 = at
	bq = *(*int32)(unsafe.Add(a, uint32(l+24)))
	A = bq
	c = at
	goto j
k:
	au = br
	goto l
m:
	bs = m.G1
	av = 0
	if base.B2i32(bs == av)|base.B2i32(j == av) != 0 {
		goto Q
	}
	O = J
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	P = l
	af = H
	Q = I
T:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(j == 1) != 0 {
		goto U
	}
	D = P
V:
	b9 = m.G1
	if b9 == 0 {
		goto W
	}
	d = D
	E = af
	F = Q
	aK = O
	goto n
Q:
	L = 0
	bt = m.G1
	if bt == 2 {
		goto X
	}
	B = 1
	aw = L
	ax = L
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	ac = L
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	aA = L
	ad = aw
	C = ax
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
ae:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)|base.B2i32(ac == aB) != 0 {
		goto af
	}
ag:
	bN = m.G1
	if bN == 0 {
		goto ah
	}
ai:
	bO = m.G1
	if bO == 0 {
		goto aj
	}
	N = B
ak:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(ac == 1) != 0 {
		goto al
	}
	aD = N
am:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b2 = m.G1
	if b2 == 1 {
		p = l
		q = H
		r = I
		s = J
		t = A
		u = z
		v = K
		w = 0
		goto a
	}
	O = aG
	goto R
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 12
	bx = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	bz = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	B = by
	aw = bA
	ax = bz
	goto Y
d:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aF
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	aG = 0
	goto c
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ac = bH
	goto aa
ab:
	bJ = m.G0
	ay = bJ - 16
	m.G0 = ay
	az = B - 1
	aA = base.B2i32(uint32(az) < 14)
	ad = az
	C = ay
	goto ac
ad:
	if aA != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3982(m, 16904952, C)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aE = B
		aF = 0
		goto d
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	N = ad*18 + 17968944
	goto ak
al:
	m.StepsLeft = b - 1
	bQ = Fn7507(m, N)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bR = m.G1
	if bR == aC {
		aE = N
		aF = aC
		goto d
	}
	aD = bQ
	goto am
an:
	m.G0 = C + 16
	aG = aD
	goto c
S:
	aH = l + 20
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	P = b5 >> 15
	af = aH
	Q = b4
	goto T
U:
	ag = 1
	m.StepsLeft = b - 1
	b7 = Fn5386(m, e, P, Q, 7, ag, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == ag {
		p = P
		q = af
		r = Q
		s = O
		t = A
		u = z
		v = K
		w = ag
		goto a
	}
	D = b7
	goto V
W:
	aI = i + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aI))) = D
	*(*int32)(unsafe.Add(a, uint32(aJ+4))) = D
	goto b
o:
	cb = *(*int32)(unsafe.Add(a, uint32(i+12)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cc&16 != 0 {
		goto ao
	}
	ah = 0
ap:
	ai = ah
	R = ah + 44
	k = cb
	goto p
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ah = cd
	goto ap
q:
	m.StepsLeft = b - 1
	cf = Fn5387(m, R, 36)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		p = d
		q = E
		r = F
		s = ai
		t = R
		u = z
		v = k
		w = 2
		goto a
	}
	g = cf
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	ci = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aL = ci + 68
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM + 1
	aN = g + 32
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	ck = cj & 192
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(ck)
	aO = 24
	a1 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g+aO))) = a1
	*(*int64)(unsafe.Add(a, uint32(g+16))) = a1
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(d+aO)))
	S = cl
	y = c + 4
	goto t
u:
	m.StepsLeft = b - 1
	Fn5504(m, e, i, S, y, E, F)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		p = d
		q = E
		r = F
		s = g
		t = S
		u = y
		v = k
		w = 3
		goto a
	}
	goto v
w:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = cp
	goto x
y:
	if aj != 0 {
		aP = d + 20
		cs = *(*int32)(unsafe.Add(a, uint32(aP)))
		ct = *(*int32)(unsafe.Add(a, uint32(d)))
		T = ct >> 15
		U = aP
		V = cs
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ap = cr
	goto M
A:
	aQ = 0
	m.StepsLeft = b - 1
	cv = Fn5383(m, e, T, V, 14, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		p = d
		q = T
		r = U
		s = g
		t = V
		u = y
		v = k
		w = 4
		goto a
	}
	n = cv
	goto B
C:
	aR = 4
	aS = n + aR
	ak = k + aR
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cy
	*(*int32)(unsafe.Add(a, uint32(ak))) = n
	*(*int32)(unsafe.Add(a, uint32(n+8))) = k
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT != 0 {
		goto aq
	}
ar:
	cz = *(*int32)(unsafe.Add(a, uint32(U)))
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	W = cA >> 15
	X = cz
	al = ak
	goto D
aq:
	*(*int32)(unsafe.Add(a, uint32(aT+8))) = n
	goto ar
E:
	aU = 0
	m.StepsLeft = b - 1
	cC = Fn5383(m, e, W, X, 57, aU, aU)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		p = d
		q = W
		r = X
		s = n
		t = al
		u = y
		v = k
		w = 5
		goto a
	}
	o = cC
	goto F
G:
	Y = i + 12
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(Y))) = o
	*(*int32)(unsafe.Add(a, uint32(aV+4))) = o
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z != 0 {
		goto as
	}
at:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	cG = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aa = cG
	am = cF >> 15
	an = Y
	goto H
as:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = Z
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = o
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	goto at
I:
	aW = 0
	m.StepsLeft = b - 1
	cI = Fn5383(m, e, am, aa, 9, aW, aW)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		p = aa
		q = am
		r = an
		s = o
		t = al
		u = y
		v = k
		w = 6
		goto a
	}
	G = cI
	goto J
K:
	aX = 8
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(G+aX))) = aY
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(aY+aZ))) = G
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ao+aX))) = G
	*(*int32)(unsafe.Add(a, uint32(G+aZ))) = ao
	a0 = ao
	goto L
N:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = ap
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = aq
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aq
	goto b
O:
	m.G0 = c + 16
	goto P
}
func Fn5663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bG, bH, bI, bJ, bK, ab, bL, bM, bN, y, ac, aM, bO, bP, bQ int32
	var bR, bS, bT, bU, L, bV, aN, aO, N, bW, bX, bY, aP, ad, G, bZ int32
	var aQ, b0, b1, O, b2, b3, b4, b5, b6, b7, i, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, aR, aS, c, z, aT, A, w, B, ae, ch, ci, cj int32
	var ck, cl, cm, cn, g, co, cp, aU, aV, cq, H, x, C, cr, cs, ct int32
	var af, aW, ag, cu, ah, aX, ai, aj, cv, aY, P, cw, cx, cy, cz, cA int32
	var I, cB, cC, cD, cE, cF, ak, al, Q, aZ, a0, cG, cH, cI, cJ, cK int32
	var cL, cM, a1, cN, cO, am, a2, cP, cQ, cR, an, ao, cS, a3, cT, cU int32
	var a4, cV, cW, cX, cY, cZ, c0, c1, J, c2, c3, c4, a5, c5, j, c6 int32
	var a6, c7, a7, c8, K, a8, a9, d, ap, h, k, c9, R, da, db, dc int32
	var dd, de, aq, df, dg, dh, S, ar, ba, di, dj, dk, dl, dm, dn, do int32
	var bb, dp, dq, as, dr, bc, bd, ds, dt, be, du, dv, dw, dx, dy, dz int32
	var dA, at, dB, dC, dD, bf, bg, dE, e, dF, v, dG, dH, dI, dJ, au int32
	var dK, dL, dM, dN, dO, bh, dP, dQ, av, aw, dR, dS, dT, dU, dV, dW int32
	var dX, ax, dY, bi, dZ, d0, ay, d1, d2, bj, d3, D, d4, bk, bl, d5 int32
	var d6, d7, d8, d9, ea, bm, eb, ec, ed, bn, ee, E, ef, eg, eh, ei int32
	var ej, az, ek, el, em, en, eo, bo, ep, eq, aA, aB, er, es, et, eu int32
	var ev, ew, ex, aC, ey, bp, ez, eA, aD, eB, eC, bq, eD, F, eE, br int32
	var bs, eF, eG, eH, eI, eJ, eK, bt, eL, eM, eN, bu, eO, T, eP, eQ int32
	var eR, eS, aE, eT, U, V, W, X, Y, Z, eU, eV, aa, eW, eX, eY int32
	var bv, bw, bx, by, bz, bA, bB, eZ, e0, aF, e1, e2, e3, l, n, o int32
	var p, q, r, s, t, e4, e5, e6, e7, e8, e9, u, fa, fb, fc, bC int32
	var bD, fd, aG, fe, aH, bE, ff, bF, fg, fh, aI, aJ, aK, fi, fj, fk int32
	var fl, fm, fn, aL, fo, fp, fq int32
	_ = eg
	f = 0
	bG = m.G1
	if bG == 2 {
		goto l
	}
	y = l0
	ac = l2
	aM = f
m:
	bO = m.G1
	if bO == 2 {
		goto n
	}
	L = f
o:
	bV = m.G1
	if bV == 0 {
		goto p
	}
	aO = f
	N = aM
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
	ad = y
	G = N
s:
	bZ = m.G1
	aQ = 0
	if base.B2i32(bZ == aQ)|base.B2i32(L == aQ) != 0 {
		goto t
	}
	O = ad
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(L == 1) != 0 {
		goto v
	}
	aG = O
w:
	fe = m.G1
	if fe == 0 {
		goto x
	}
	aH = aG
	bE = G
y:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(L == 2) != 0 {
		goto z
	}
A:
	fh = m.G1
	if fh == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ab)))
	bM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	y = bL
	ac = bM
	aM = bN
	goto m
b:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aK
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aJ
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 12
	m.StepsLeft = b
	return 0
n:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	L = bU
	goto o
p:
	aN = 2
	aO = base.B2i32(uint32(aN) <= uint32(y))
	N = aN
	goto q
r:
	if aO != 0 {
		aH = y
		bE = N
		goto y
	}
	bX = base.B2i32(y == 0)
	if y == 0 {
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = bY
D:
	ad = bX
	G = aP
	goto s
C:
	aP = N
	goto D
t:
	m.StepsLeft = b - 1
	b0 = Fn5632(m, ac)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aI = ad
		aJ = G
		aK = 0
		goto b
	}
	O = b0
	goto u
v:
	b3 = m.G1
	if b3 == 2 {
		goto E
	}
	aR = 0
	aS = f
	c = O
	z = f
	aT = f
	A = f
	w = f
	B = f
	ae = G
F:
	ch = m.G1
	if ch == 2 {
		goto G
	}
	g = f
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	H = aR
	x = aS
	C = aT
J:
	cr = m.G1
	if cr == 0 {
		goto K
	}
	ai = H
	aj = x
L:
	cv = m.G1
	aY = 0
	if base.B2i32(cv == aY)|base.B2i32(g == aY) != 0 {
		goto M
	}
	j = ai
N:
	c6 = m.G1
	if c6 == 0 {
		goto O
	}
	d = aj
	ap = z
	h = A
	k = B
P:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 1) != 0 {
		goto Q
	}
	e = ap
R:
	dF = m.G1
	if dF == 0 {
		goto S
	}
	v = w
T:
	dG = m.G1
	if dG == 0 {
		goto U
	}
V:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 2) != 0 {
		goto W
	}
c:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 3) != 0 {
		goto X
	}
	E = j
Y:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
aa:
	ei = m.G1
	if ei == 0 {
		goto ab
	}
ac:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	T = E
ae:
	eP = m.G1
	if eP == 0 {
		goto af
	}
ag:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(g == 6) != 0 {
		goto ah
	}
	aE = d
ai:
	eT = m.G1
	if eT == 0 {
		goto aj
	}
	U = T
	V = aE
	W = e
	X = h
	Y = v
	Z = k
d:
	eU = m.G1
	if eU == 0 {
		goto ak
	}
	aa = c
al:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
an:
	eY = m.G1
	if eY == 0 {
		goto ao
	}
	bv = U
	bw = V
	bx = aa
	by = W
	bz = X
	bA = Y
	bB = Z
ap:
	eZ = m.G1
	if eZ == 0 {
		goto aq
	}
	aF = bx
ar:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 8) != 0 {
		goto as
	}
at:
	e3 = m.G1
	if e3 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bD = 1
	fd = m.G1
	if fd == bD {
		aI = O
		aJ = G
		aK = bD
		goto b
	}
	aG = bC
	goto w
E:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 36
	b7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = cg
	aS = b9
	c = b8
	z = cb
	aT = ca
	A = cc
	w = cd
	B = ce
	ae = cf
	goto F
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = t
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 36
	bC = 0
	goto e
G:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	g = cn
	goto H
I:
	cp = m.G0
	aU = cp - 16
	m.G0 = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aV+86))))
	H = base.B2i32(cq&32 == 0)
	x = aV
	C = aU
	goto J
K:
	if H == 0 {
		goto av
	}
aw:
	af = *(*int32)(unsafe.Add(a, uint32(x+80)))
	aW = 0
	ag = base.B2i32(af == aW)
	if ag == aW {
		goto ax
	}
	aX = af
ay:
	ai = ag
	aj = aX
	goto L
av:
	cs = *(*int32)(unsafe.Add(a, uint32(x+104)))
	if cs != 0 {
		U = H
		V = x
		W = z
		X = A
		Y = w
		Z = B
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x+108)))
	if ct != c {
		U = H
		V = x
		W = z
		X = A
		Y = w
		Z = B
		goto d
	}
	goto aw
ax:
	cu = *(*int32)(unsafe.Add(a, uint32(af+8)))
	ah = cu & -3
	if ah != 0 {
		bv = ag
		bw = ah
		bx = c
		by = z
		bz = A
		bA = w
		bB = B
		goto ap
	}
	aX = ah
	goto ay
M:
	P = 0
	cw = m.G1
	if cw == 2 {
		goto az
	}
	ak = P
	al = 16
	Q = 17963072
	aZ = P
	a0 = P
aA:
	cG = m.G1
	if cG == 2 {
		goto aB
	}
	a1 = P
aC:
	cN = m.G1
	if cN == 0 {
		goto aD
	}
	an = aZ
	ao = a0
aE:
	cS = m.G1
	a3 = 0
	if base.B2i32(cS == a3)|base.B2i32(a1 == a3) != 0 {
		goto aF
	}
	a4 = Q
aG:
	cV = m.G1
	if cV == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c5 = m.G1
	if c5 == 1 {
		l = ai
		n = aj
		o = c
		p = z
		q = A
		r = w
		s = B
		t = 0
		goto a
	}
	j = a5
	goto N
az:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 20
	cA = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ak = cB
	al = cC
	Q = cD
	aZ = cF
	a0 = cE
	goto aA
aI:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ak
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = an
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
	a5 = 0
	goto f
aB:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	a1 = cM
	goto aC
aD:
	cO = m.G0
	am = cO - 16
	m.G0 = am
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a2
	cP = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+328)))
	an = cR
	ao = am
	goto aE
aF:
	m.StepsLeft = b - 1
	cT = Fn4443(m, an, ak, al, Q)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aI
	}
	a4 = cT
	goto aG
aH:
	m.G0 = ao + 16
	a5 = a4
	goto f
O:
	a6 = j + 20
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	a7 = c7 & 1
	if a7 == 0 {
		goto aJ
	}
	K = a6
aK:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	a9 = K + 8
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	d = K
	ap = a7
	h = K + 4
	k = a9
	goto P
aJ:
	c8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	K = c8
	goto aK
Q:
	R = 0
	da = m.G1
	if da == 2 {
		goto aL
	}
	S = R
	ar = R
	ba = R
aM:
	di = m.G1
	if di == 2 {
		goto aN
	}
	bb = R
aO:
	dp = m.G1
	if dp == 0 {
		goto aP
	}
	as = ba
aQ:
	dr = m.G1
	bc = 0
	if base.B2i32(dr == bc)|base.B2i32(bb == bc) != 0 {
		goto aR
	}
	be = S
aS:
	du = m.G1
	if du == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = 1
	dE = m.G1
	if dE == bg {
		l = j
		n = d
		o = c
		p = ap
		q = h
		r = w
		s = k
		t = bg
		goto a
	}
	e = bf
	goto R
aL:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aq)))
	dg = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	S = df
	ar = dg
	ba = dh
	goto aM
aU:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bd
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(at))) = S
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	bf = 0
	goto g
aN:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bb = do
	goto aO
aP:
	dq = *(*int32)(unsafe.Add(a, _consts[13]))
	as = dq
	goto aQ
aR:
	bd = 0
	m.StepsLeft = b - 1
	ds = Fn7521(m, as, S, ar, bd)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aU
	}
	be = ds
	goto aS
aT:
	bf = be
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	v = base.B2i32(e == 0)
	goto T
U:
	if v != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn4436(m, j, e)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		l = j
		n = d
		o = c
		p = e
		q = h
		r = v
		s = k
		t = 2
		goto a
	}
	goto c
X:
	au = 0
	dK = m.G1
	if dK == 2 {
		goto aV
	}
	av = au
	aw = au
aW:
	dR = m.G1
	if dR == 2 {
		goto aX
	}
	ax = au
aY:
	dY = m.G1
	bi = 0
	if base.B2i32(dY == bi)|base.B2i32(ax == bi) != 0 {
		goto aZ
	}
	ay = aw
a0:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(ax == 1) != 0 {
		goto a1
	}
	D = av
a2:
	d4 = m.G1
	if d4 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ee = m.G1
	if ee == 1 {
		l = j
		n = d
		o = c
		p = e
		q = h
		r = v
		s = k
		t = 3
		goto a
	}
	E = bn
	goto Y
aV:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bh)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	av = dP
	aw = dQ
	goto aW
i:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bl
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = av
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bk
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	bn = 0
	goto h
aX:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	ax = dX
	goto aY
aZ:
	m.StepsLeft = b - 1
	dZ = Fn4561(m, 48)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bk = aw
		bl = 0
		goto i
	}
	ay = dZ
	goto a0
a1:
	m.StepsLeft = b - 1
	d2 = Fn4561(m, 24)
	a = m.M
	b = m.StepsLeft
	bj = 1
	d3 = m.G1
	if d3 == bj {
		bk = ay
		bl = bj
		goto i
	}
	D = d2
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ay
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 18076176
	*(*int64)(unsafe.Add(a, uint32(D))) = 770
	bn = D
	goto h
Z:
	m.StepsLeft = b - 1
	eg = Fn7436(m, E, 2, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		l = E
		n = d
		o = c
		p = e
		q = h
		r = v
		s = k
		t = 4
		goto a
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	goto ac
ad:
	az = 0
	ek = m.G1
	if ek == 2 {
		goto a4
	}
	aA = az
	aB = az
a5:
	er = m.G1
	if er == 2 {
		goto a6
	}
	aC = az
a7:
	ey = m.G1
	bp = 0
	if base.B2i32(ey == bp)|base.B2i32(aC == bp) != 0 {
		goto a8
	}
	aD = aB
a9:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(aC == 1) != 0 {
		goto ba
	}
	F = aA
bb:
	eE = m.G1
	if eE == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eO = m.G1
	if eO == 1 {
		l = E
		n = d
		o = c
		p = e
		q = h
		r = v
		s = k
		t = 5
		goto a
	}
	T = bu
	goto ae
a4:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 8
	eo = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bo)))
	eq = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	aA = ep
	aB = eq
	goto a5
k:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bs
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aA
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = br
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	bu = 0
	goto j
a6:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aC = ex
	goto a7
a8:
	m.StepsLeft = b - 1
	ez = Fn4561(m, 48)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		br = aB
		bs = 0
		goto k
	}
	aD = ez
	goto a9
ba:
	m.StepsLeft = b - 1
	eC = Fn4561(m, 24)
	a = m.M
	b = m.StepsLeft
	bq = 1
	eD = m.G1
	if eD == bq {
		br = aD
		bs = bq
		goto k
	}
	F = eC
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aD
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 18076176
	*(*int64)(unsafe.Add(a, uint32(F))) = 770
	bu = F
	goto j
af:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	goto ag
ah:
	m.StepsLeft = b - 1
	eR = Fn5401(m, d, c, ae)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		l = T
		n = d
		o = c
		p = e
		q = h
		r = v
		s = k
		t = 6
		goto a
	}
	aE = eR
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	m.G0 = C + 16
	bC = aE
	goto e
ak:
	eV = *(*int32)(unsafe.Add(a, _consts[71]))
	aa = eV
	goto al
am:
	m.StepsLeft = b - 1
	Fn3962(m, aa, 16831911, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		l = U
		n = V
		o = aa
		p = W
		q = X
		r = Y
		s = Z
		t = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	e0 = *(*int32)(unsafe.Add(a, _consts[71]))
	aF = e0
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3962(m, aF, 16884156, 0)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		l = bv
		n = bw
		o = aF
		p = by
		q = bz
		r = bA
		s = bB
		t = 8
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b
	return aG
z:
	bF = 1
	m.StepsLeft = b - 1
	Fn8570(m, aH, 0, bF)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == bF {
		aI = aH
		aJ = bE
		aK = 2
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, hQ, hR, hS, hT, hU, e, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, aK, aL, q, dk, bI, bJ, dl, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, ic, id, ie, ig, ih, ii, ij int32
	var u, ik, dm, bU, d, bV, il, dn, bW, im, in, io, ip, iq, bX, ir int32
	var is, it, aM, do, dp, iu, iv, iw, ix, iy, iz, iA, dq, iB, dr, aN int32
	var z, iC, ds, bY, bZ, b0, iD, dt, iE, iF, aO, iG, iH, du, dv, dw int32
	var iI, dx, iJ, dy, iK, iL, iM, iN, iO, iP, b1, iQ, iR, iS, dz, iT int32
	var c, iU, iV, dA, ak, aP, dB, dC, b2, iW, aQ, dD, dE, b3, aR, b4 int32
	var b5, b6, aS, dF, aT, aU, al, dG, aV, dH, dI, dJ, dK, o, r, p int32
	var s, t, k, g, l, dL, h, i, am, an, ao, iX, aW, iY, dM, iZ int32
	var i0, A, Y, dN, v, dO, aX, dP, dQ, b7, b8, dR, aY, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, b9, i1, d7, i2 int32
	var d8, i3, d9, ap, ca, ea, cb, aZ, a0, a1, eb, ec, ed, ee, ef, cc int32
	var cd, ce, cf, a2, eg, eh, ei, cg, ej, ek, el, em, en, eo, ep, eq int32
	var er, es, et, eu, ev, ew, ch, Z, a3, B, ci, ex, i4, aq, i5, ey int32
	var i6, ez, i7, eA, cj, eB, aa, ar, a4, eC, i8, eD, i9, eE, ja, eF int32
	var ck, eG, eH, eI, eJ, eK, jb, a5, n, as, C, jc, jd, eL, je, eM int32
	var jf, jg, ab, eN, w, eO, a6, eP, eQ, cl, cm, eR, a7, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, cn, jh, e7, ji int32
	var e8, jj, e9, at, co, fa, cp, a8, a9, ba, fb, fc, fd, fe, ff, cq int32
	var cr, cs, ct, bb, fg, fh, fi, cu, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, fw, cv, ac, bc, D, cw, fx, jk, au, jl, fy int32
	var jm, fz, jn, fA, cx, fB, ad, av, bd, fC, jo, fD, jp, fE, jq, fF int32
	var cy, fG, fH, fI, fJ, fK, jr, fL, be, aw, ax, js, jt, ju, cz, jv int32
	var cA, ay, az, aA, jw, jx, ae, fM, x, fN, bf, fO, fP, cB, cC, fQ int32
	var bg, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var cD, jy, f6, jz, f7, jA, f8, aB, cE, f9, cF, bh, bi, bj, ga, gb int32
	var gc, gd, ge, cG, cH, cI, cJ, bk, gf, gg, gh, cK, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, cL, af, bl, E, cM, gx int32
	var jB, aC, jC, gy, jD, gz, jE, gA, cN, gB, ag, aD, bm, gC, jF, gD int32
	var jG, gE, jH, gF, cO, gG, gH, gI, gJ, gK, gL, jI, bn, aE, aF, aG int32
	var jJ, jK, jL, gM, jM, bo, jN, F, ah, gN, y, gO, bp, gP, gQ, cP int32
	var cQ, gR, bq, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, g6, cR, jO, g7, jP, g8, jQ, g9, aH, cS, ha, cT, br, bs, bt int32
	var hb, hc, hd, he, hf, cU, cV, cW, cX, bu, hg, hh, hi, cY, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, cZ, ai, bv, G int32
	var c0, hx, jR, aI, jS, hy, jT, hz, jU, hA, c1, hB, aj, aJ, bw, hC int32
	var jV, hD, jW, hE, jX, hF, c2, hG, hH, hI, hJ, hK, jY, hL, bx, by int32
	var bz, jZ, j0, j1, hM, hN, hO, hP, j2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, j3, j4, j5, db, dc, dd, de, df, dg, dh, di, j6, j7, j8, bA int32
	var bB, bC, bD, bE, bF, bG, bH, j9, dj, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, ka, kb, kc, kd, ke, kf, f int32
	var kg, kh, ki int32
	_, _, _, _ = i4, jk, jB, jR
	j = 0
	hQ = m.G1
	if hQ == 2 {
		goto P
	}
	aK = l0
	aL = l1
	q = l2
	dk = j
	bI = j
	bJ = j
	dl = j
	bK = j
	bL = j
	bM = j
	bN = j
	bO = j
	bP = j
	bQ = j
	bR = j
	bS = j
	bT = j
Q:
	ic = m.G1
	if ic == 2 {
		goto R
	}
	u = j
S:
	ik = m.G1
	if ik == 0 {
		goto T
	}
	d = dk
	bV = dl
U:
	il = m.G1
	dn = 0
	if base.B2i32(il == dn)|base.B2i32(u == dn) != 0 {
		goto V
	}
	c = bK
W:
	iU = m.G1
	if iU == 0 {
		goto X
	}
	dI = aL
	dJ = bJ
	dK = bV
	o = bL
	r = bN
	p = bP
	s = bQ
	t = bR
	k = bT
Y:
	g = aK
	l = dI
	dL = bI
	h = dJ
	i = dK
	am = bM
	an = bO
	ao = bS
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = m.G1
	if iX != 0 {
		goto aa
	}
	aW = base.B2i32(uint32(l) < uint32(c))
ab:
	iY = m.G1
	if iY == 0 {
		goto ac
	}
	a5 = aW
	n = am
	as = an
	C = ao
ad:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(u == 1) != 0 {
		goto ae
	}
	eM = a5
af:
	jf = m.G1
	if jf == 0 {
		goto ag
	}
	be = eM
	aw = n
	ax = as
ah:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(u == 2) != 0 {
		goto ai
	}
	cz = be
aj:
	jv = m.G1
	if jv == 0 {
		bA = g
		bB = l
		bC = cz
		bD = h
		bE = i
		bF = aw
		bG = ax
		bH = C
		goto b
	}
	cA = cz
	ay = aw
	az = ax
	aA = C
ak:
	jw = m.G1
	if jw == 0 {
		goto al
	}
	bn = l
	aE = cA
	aF = h
	aG = i
am:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(u == 3) != 0 {
		goto an
	}
	gM = bn
ao:
	jM = m.G1
	if jM != 0 {
		goto ap
	}
	bo = base.B2i32(o == 0)
aq:
	jN = m.G1
	if jN == 0 {
		goto ar
	}
	bx = g
	by = bo
	bz = aF
as:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(u == 4) != 0 {
		goto at
	}
	hM = bx
au:
	hN = hM
	hO = by
	hP = bz
av:
	j2 = m.G1
	if j2 == 0 {
		goto aw
	}
	c3 = hN
	c4 = hO
	c5 = aE
	c6 = hP
	c7 = aG
	c8 = ay
	c9 = az
	da = aA
ax:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(u == 5) != 0 {
		goto ay
	}
az:
	j5 = m.G1
	if j5 == 0 {
		goto aA
	}
	db = c3
	dc = c4
	dd = c5
	de = c6
	df = c7
	dg = c8
	dh = c9
	di = da
aB:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(u == 6) != 0 {
		goto aC
	}
aD:
	j8 = m.G1
	if j8 == 0 {
		goto aE
	}
	bA = db
	bB = dc
	bC = dd
	bD = de
	bE = df
	bF = dg
	bG = dh
	bH = di
b:
	j9 = m.G1
	if j9 == 0 {
		goto aF
	}
	m.StepsLeft = b
	return
P:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 68
	hU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	hW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	h2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ia = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ib = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = hV
	aL = ib
	q = hW
	dk = hX
	bI = hY
	bJ = hZ
	dl = h0
	bK = h1
	bL = h2
	bM = h3
	bN = h4
	bO = h5
	bP = h6
	bQ = h7
	bR = h8
	bS = h9
	bT = ia
	goto Q
a:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = X
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = W
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 68
	m.StepsLeft = b
	return
R:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	u = ij
	goto S
T:
	dm = m.G0
	bU = dm - 16
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU))) = aL
	d = bU
	bV = dm
	goto U
V:
	bW = 0
	im = m.G1
	if im == 2 {
		goto aG
	}
	aM = d
	do = bW
	dp = bW
aH:
	iu = m.G1
	if iu == 2 {
		goto aI
	}
	dq = bW
aJ:
	iB = m.G1
	if iB == 0 {
		goto aK
	}
	aN = do
	z = dp
aL:
	iC = m.G1
	if iC == 0 {
		goto aM
	}
	b0 = aN
aN:
	iD = m.G1
	dt = 0
	if base.B2i32(iD == dt)|base.B2i32(dq == dt) != 0 {
		goto aO
	}
	aO = z
aP:
	iG = m.G1
	if iG == 0 {
		goto aQ
	}
	du = b0
aR:
	dv = du
	dw = aO
aS:
	iI = m.G1
	if iI == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	iT = m.G1
	if iT == 1 {
		H = aK
		I = aL
		J = bI
		K = bJ
		L = bV
		N = bK
		O = bL
		P = bM
		Q = bN
		R = bO
		S = bP
		T = bQ
		U = bR
		V = bS
		W = bT
		X = 0
		goto a
	}
	c = dz
	goto W
aG:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 12
	iq = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(bX)))
	is = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	it = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	aM = ir
	do = it
	dp = is
	goto aH
aU:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = 0
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aM
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = b0
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 12
	dz = 0
	goto h
aI:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dq = iA
	goto aJ
aK:
	dr = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = base.B2i32(dr == 0)
	z = dr
	goto aL
aM:
	if aN != 0 {
		bZ = aN
		goto i
	}
	ds = z & 3
	if ds != 0 {
		bZ = ds
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if bY&31 == 5 {
		dv = bY
		dw = z
		goto aS
	}
	bZ = bY
i:
	b0 = bZ
	goto aN
aO:
	m.StepsLeft = b - 1
	iE = Fn6063(m, z, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		goto aU
	}
	aO = iE
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO
	iH = *(*int32)(unsafe.Add(a, uint32(aO)))
	du = iH
	goto aR
aT:
	dx = dw + 16
	if dv&8192 != 0 {
		goto aV
	}
	dy = dx
aW:
	dz = dy
	goto h
aV:
	iJ = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = iJ
	goto aW
X:
	iV = *(*int32)(unsafe.Add(a, uint32(d)))
	dA = *(*int32)(unsafe.Add(a, uint32(iV+12)))
	ak = dA + c
	if uint32(c) < uint32(ak) {
		goto aX
	}
	b2 = ak
aY:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	aQ = b2
	dD = iW
aZ:
	dE = 0
	if dD&255 == 46 {
		goto a0
	}
	al = dE
	dG = dE
a1:
	if al != 0 {
		goto a2
	}
	aV = ak
a3:
	dH = 1
	dI = aV - dH
	dJ = ak - aV
	dK = al - aV
	o = al
	r = dG
	p = q & dH
	s = d + 13
	t = aK + 48
	k = dA
	goto Y
aX:
	aP = ak
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if dB&254 == 46 {
		aQ = aP
		dD = dB
		goto aZ
	}
	dC = aP - 1
	if uint32(c) < uint32(dC) {
		aP = dC
		goto a4
	}
	b2 = c
	goto aY
a0:
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if aR == 0 {
		aT = b3
		aU = aR
		goto c
	}
	if b3 != aR {
		aT = b3
		aU = aR
		goto c
	}
	b4 = aQ + 1
	b5 = 16908939
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if aS == 0 {
		aT = b6
		aU = aS
		goto c
	}
	dF = 1
	if b6 == aS {
		b4 = b4 + dF
		b5 = b5 + dF
		goto a5
	}
	aT = b6
	aU = aS
c:
	al = aQ
	dG = base.B2i32(aU-aT == 0)
	goto a1
a2:
	aV = al
	goto a3
aa:
	aW = dL
	goto ab
ac:
	if aW != 0 {
		cA = aW
		ay = am
		az = an
		aA = ao
		goto ak
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	iZ = base.B2i32(dM != 47)
	if dM != 47 {
		bA = g
		bB = l
		bC = iZ
		bD = h
		bE = i
		bF = am
		bG = an
		bH = ao
		goto b
	}
	i0 = base.B2i32(p == 0)
	if p == 0 {
		c3 = g
		c4 = l
		c5 = i0
		c6 = h
		c7 = i
		c8 = am
		c9 = an
		da = ao
		goto ax
	}
	A = l + 1
	Y = -22609762
	dN = 0
	if uint32(h) < 4 {
		goto a6
	}
	v = A & 3
	switch v - 1 {
	case 0:
		goto a7
	case 1:
		d7 = dN
		goto j
	case 2:
		d8 = dN
		goto k
	default:
	}
	dO = 4
	aX = h - dO
	if aX&dO != 0 {
		goto a8
	}
	dP = *(*int32)(unsafe.Add(a, uint32(A)))
	dQ = int32(uint32(dP*-862048943)>>15) | dP*1520566272 ^ Y
	b7 = l + 5
	b8 = int32(uint32(dQ*461845907)>>21) | dQ*967612416
	dR = aX
a9:
	if uint32(aX) < 4 {
		aa = b7
		ar = b8
		a4 = aX
		goto d
	}
	aY = b7
	dS = b8
	dT = dR
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	dV = -862048943
	dW = 15
	dX = 1520566272
	dY = *(*int32)(unsafe.Add(a, uint32(aY)))
	dZ = int32(uint32(dY*dV)>>(uint(dW)%32)) | dY*dX ^ dS
	d0 = 461845907
	d1 = 21
	d2 = 967612416
	d3 = int32(uint32(dU*dV)>>(uint(dW)%32)) | dU*dX ^ (int32(uint32(dZ*d0)>>(uint(d1)%32)) | dZ*d2)
	d4 = int32(uint32(d3*d0)>>(uint(d1)%32)) | d3*d2
	d5 = 8
	d6 = aY + d5
	b9 = dT - d5
	if 3 < uint32(b9) {
		aY = d6
		dS = d4
		dT = b9
		goto ba
	}
	aa = d6
	ar = d4
	a4 = b9
d:
	eC = 0
	switch a4 - 1 {
	case 0:
		eE = eC
		goto l
	case 1:
		eD = eC
		goto m
	case 2:
		goto bb
	default:
		eG = ar
	}
bc:
	eH = h ^ eG
	eI = 16
	eJ = (int32(uint32(eH)>>(uint(eI)%32)) ^ eH) * -2048144789
	eK = (int32(uint32(eJ)>>13) ^ eJ) * -1028477387
	jb = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	a5 = int32(uint32(eK)>>(uint(eI)%32)) ^ eK
	n = A
	as = jb
	C = d + 4
	goto ad
n:
	eG = (eF ^ ck - base.I32_rotl(ck, int32(7))) * 461845907
	goto bc
a6:
	aa = A
	ar = Y
	a4 = h
	goto d
k:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	d9 = 3
	ap = v << (uint(d9) % 32)
	ca = (d8 | i3) << (uint(ap) % 32)
	ea = 4
	cb = ea - v
	aZ = cb << (uint(d9) % 32)
	a0 = A + cb
	a1 = h - cb
	if uint32(a1) < uint32(ea) {
		Z = a0
		a3 = Y
		B = a1
		ci = ca
		goto o
	}
	eb = h + v
	if eb&4 == 0 {
		goto bd
	}
	cc = a0
	cd = Y
	ce = a1
	cf = ca
be:
	if eb&-4 == 8 {
		Z = cc
		a3 = cd
		B = ce
		ci = cf
		goto o
	}
	a2 = cc
	eg = cd
	eh = ce
	ei = cf
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	ej = *(*int32)(unsafe.Add(a, uint32(a2)))
	ek = int32(int64(cg<<(uint(aZ)%32)) | int64(int32(uint32(ej)>>(uint(ap)%32))))
	el = -862048943
	em = 15
	en = 1520566272
	eo = int32(int64(int32(uint32(ei)>>(uint(ap)%32))) | int64(ej<<(uint(aZ)%32)))
	ep = int32(uint32(eo*el)>>(uint(em)%32)) | eo*en ^ eg
	eq = 461845907
	er = 21
	es = 967612416
	et = int32(uint32(ek*el)>>(uint(em)%32)) | ek*en ^ (int32(uint32(ep*eq)>>(uint(er)%32)) | ep*es)
	eu = int32(uint32(et*eq)>>(uint(er)%32)) | et*es
	ev = 8
	ew = a2 + ev
	ch = eh - ev
	if 3 < uint32(ch) {
		a2 = ew
		eg = eu
		eh = ch
		ei = cg
		goto bf
	}
	Z = ew
	a3 = eu
	B = ch
	ci = cg
o:
	ex = 0
	i4 = base.B2i32(uint32(B) < uint32(v))
	if uint32(B) < uint32(v) {
		goto bg
	}
	aq = v
bh:
	switch aq - 1 {
	case 0:
		ez = ex
		goto p
	case 1:
		ey = ex
		goto q
	case 2:
		goto bi
	default:
		eA = aq
	}
bj:
	cj = int32(int64(eA<<(uint(aZ)%32)) | int64(int32(uint32(ci)>>(uint(ap)%32))))
	if uint32(B) < uint32(v) {
		eF = a3
		ck = cj
		goto n
	}
	eB = cj*1520566272 | int32(uint32(cj*-862048943)>>15) ^ a3
	aa = Z + aq
	ar = int32(uint32(eB*461845907)>>21) | eB*967612416
	a4 = B - aq
	goto d
j:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	d8 = i2<<8 | d7
	goto k
a7:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	d7 = i1 << 16
	goto j
a8:
	b7 = A
	b8 = Y
	dR = h
	goto a9
bd:
	ec = *(*int32)(unsafe.Add(a, uint32(a0)))
	ed = int32(int64(int32(uint32(ca)>>(uint(ap)%32))) | int64(ec<<(uint(aZ)%32)))
	ee = int32(uint32(ed*-862048943)>>15) | ed*1520566272 ^ Y
	ef = 4
	cc = a0 + ef
	cd = int32(uint32(ee*461845907)>>21) | ee*967612416
	ce = a1 - ef
	cf = ec
	goto be
bg:
	aq = B
	goto bh
p:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	eA = ez | i7
	goto bj
q:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+1))))
	ez = i6<<8 | ey
	goto p
bi:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+2))))
	ey = i5 << 16
	goto q
l:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	eF = ar
	ck = eE | ja
	goto n
m:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	eE = i9<<8 | eD
	goto l
bb:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+2))))
	eD = i8 << 16
	goto m
ae:
	m.StepsLeft = b - 1
	jd = Fn7446(m, as, a5, 3210, C)
	a = m.M
	b = m.StepsLeft
	eL = 1
	je = m.G1
	if je == eL {
		H = g
		I = l
		J = a5
		K = h
		L = i
		N = c
		O = o
		P = n
		Q = r
		R = as
		S = p
		T = s
		U = t
		V = C
		W = k
		X = eL
		goto a
	}
	eM = jd
	goto af
ag:
	jg = base.B2i32(o == 0)
	if o == 0 {
		bA = g
		bB = l
		bC = jg
		bD = h
		bE = i
		bF = n
		bG = as
		bH = C
		goto b
	}
	ab = -22609762
	eN = 0
	if uint32(i) < 4 {
		goto bk
	}
	w = n & 3
	switch w - 1 {
	case 0:
		goto bl
	case 1:
		e7 = eN
		goto r
	case 2:
		e8 = eN
		goto s
	default:
	}
	eO = 4
	a6 = i - eO
	if a6&eO != 0 {
		goto bm
	}
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	eQ = int32(uint32(eP*-862048943)>>15) | eP*1520566272 ^ ab
	cl = n + 4
	cm = int32(uint32(eQ*461845907)>>21) | eQ*967612416
	eR = a6
bn:
	if uint32(a6) < 4 {
		ad = cl
		av = cm
		bd = a6
		goto e
	}
	a7 = cl
	eS = cm
	eT = eR
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	eV = -862048943
	eW = 15
	eX = 1520566272
	eY = *(*int32)(unsafe.Add(a, uint32(a7)))
	eZ = int32(uint32(eY*eV)>>(uint(eW)%32)) | eY*eX ^ eS
	e0 = 461845907
	e1 = 21
	e2 = 967612416
	e3 = int32(uint32(eU*eV)>>(uint(eW)%32)) | eU*eX ^ (int32(uint32(eZ*e0)>>(uint(e1)%32)) | eZ*e2)
	e4 = int32(uint32(e3*e0)>>(uint(e1)%32)) | e3*e2
	e5 = 8
	e6 = a7 + e5
	cn = eT - e5
	if 3 < uint32(cn) {
		a7 = e6
		eS = e4
		eT = cn
		goto bo
	}
	ad = e6
	av = e4
	bd = cn
e:
	fC = 0
	switch bd - 1 {
	case 0:
		fE = fC
		goto t
	case 1:
		fD = fC
		goto u
	case 2:
		goto bp
	default:
		fG = av
	}
bq:
	fH = i ^ fG
	fI = 16
	fJ = (int32(uint32(fH)>>(uint(fI)%32)) ^ fH) * -2048144789
	fK = (int32(uint32(fJ)>>13) ^ fJ) * -1028477387
	jr = *(*int32)(unsafe.Add(a, uint32(t)))
	fL = 0
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(fL)
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(fL)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	be = int32(uint32(fK)>>(uint(fI)%32)) ^ fK
	aw = d + 4
	ax = jr
	goto ah
v:
	fG = (fF ^ cy - base.I32_rotl(cy, int32(7))) * 461845907
	goto bq
bk:
	ad = n
	av = ab
	bd = i
	goto e
s:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	e9 = 3
	at = w << (uint(e9) % 32)
	co = (e8 | jj) << (uint(at) % 32)
	fa = 4
	cp = fa - w
	a8 = cp << (uint(e9) % 32)
	a9 = n + cp
	ba = i - cp
	if uint32(ba) < uint32(fa) {
		ac = a9
		bc = ab
		D = ba
		cw = co
		goto w
	}
	fb = i + w
	if fb&4 == 0 {
		goto br
	}
	cq = a9
	cr = ab
	cs = ba
	ct = co
bs:
	if fb&-4 == 8 {
		ac = cq
		bc = cr
		D = cs
		cw = ct
		goto w
	}
	bb = cq
	fg = cr
	fh = cs
	fi = ct
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	fj = *(*int32)(unsafe.Add(a, uint32(bb)))
	fk = int32(int64(cu<<(uint(a8)%32)) | int64(int32(uint32(fj)>>(uint(at)%32))))
	fl = -862048943
	fm = 15
	fn = 1520566272
	fo = int32(int64(int32(uint32(fi)>>(uint(at)%32))) | int64(fj<<(uint(a8)%32)))
	fp = int32(uint32(fo*fl)>>(uint(fm)%32)) | fo*fn ^ fg
	fq = 461845907
	fr = 21
	fs = 967612416
	ft = int32(uint32(fk*fl)>>(uint(fm)%32)) | fk*fn ^ (int32(uint32(fp*fq)>>(uint(fr)%32)) | fp*fs)
	fu = int32(uint32(ft*fq)>>(uint(fr)%32)) | ft*fs
	fv = 8
	fw = bb + fv
	cv = fh - fv
	if 3 < uint32(cv) {
		bb = fw
		fg = fu
		fh = cv
		fi = cu
		goto bt
	}
	ac = fw
	bc = fu
	D = cv
	cw = cu
w:
	fx = 0
	jk = base.B2i32(uint32(D) < uint32(w))
	if uint32(D) < uint32(w) {
		goto bu
	}
	au = w
bv:
	switch au - 1 {
	case 0:
		fz = fx
		goto x
	case 1:
		fy = fx
		goto y
	case 2:
		goto bw
	default:
		fA = au
	}
bx:
	cx = int32(int64(fA<<(uint(a8)%32)) | int64(int32(uint32(cw)>>(uint(at)%32))))
	if uint32(D) < uint32(w) {
		fF = bc
		cy = cx
		goto v
	}
	fB = cx*1520566272 | int32(uint32(cx*-862048943)>>15) ^ bc
	ad = ac + au
	av = int32(uint32(fB*461845907)>>21) | fB*967612416
	bd = D - au
	goto e
r:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	e8 = ji<<8 | e7
	goto s
bl:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	e7 = jh << 16
	goto r
bm:
	cl = n
	cm = ab
	eR = i
	goto bn
br:
	fc = *(*int32)(unsafe.Add(a, uint32(a9)))
	fd = int32(int64(int32(uint32(co)>>(uint(at)%32))) | int64(fc<<(uint(a8)%32)))
	fe = int32(uint32(fd*-862048943)>>15) | fd*1520566272 ^ ab
	ff = 4
	cq = a9 + ff
	cr = int32(uint32(fe*461845907)>>21) | fe*967612416
	cs = ba - ff
	ct = fc
	goto bs
bu:
	au = D
	goto bv
x:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	fA = fz | jn
	goto bx
y:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(ac+1))))
	fz = jm<<8 | fy
	goto x
bw:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(ac+2))))
	fy = jl << 16
	goto y
t:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	fF = av
	cy = fE | jq
	goto v
u:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(ad+1))))
	fE = jp<<8 | fD
	goto t
bp:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(ad+2))))
	fD = jo << 16
	goto u
ai:
	m.StepsLeft = b - 1
	jt = Fn7446(m, ax, be, 3210, aw)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		H = g
		I = l
		J = be
		K = h
		L = i
		N = c
		O = o
		P = aw
		Q = r
		R = ax
		S = p
		T = s
		U = t
		V = C
		W = k
		X = 2
		goto a
	}
	cz = jt
	goto aj
al:
	jx = base.B2i32(p == 0)
	if p == 0 {
		db = g
		dc = jx
		dd = cA
		de = h
		df = i
		dg = ay
		dh = az
		di = aA
		goto aB
	}
	ae = -22609762
	fM = 0
	if uint32(k) < 4 {
		goto by
	}
	x = c & 3
	switch x - 1 {
	case 0:
		goto bz
	case 1:
		f6 = fM
		goto z
	case 2:
		f7 = fM
		goto A
	default:
	}
	fN = 4
	bf = k - fN
	if bf&fN != 0 {
		goto bA
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	fP = int32(uint32(fO*-862048943)>>15) | fO*1520566272 ^ ae
	cB = c + 4
	cC = int32(uint32(fP*461845907)>>21) | fP*967612416
	fQ = bf
bB:
	if uint32(bf) < 4 {
		ag = cB
		aD = cC
		bm = bf
		goto f
	}
	bg = cB
	fR = cC
	fS = fQ
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	fU = -862048943
	fV = 15
	fW = 1520566272
	fX = *(*int32)(unsafe.Add(a, uint32(bg)))
	fY = int32(uint32(fX*fU)>>(uint(fV)%32)) | fX*fW ^ fR
	fZ = 461845907
	f0 = 21
	f1 = 967612416
	f2 = int32(uint32(fT*fU)>>(uint(fV)%32)) | fT*fW ^ (int32(uint32(fY*fZ)>>(uint(f0)%32)) | fY*f1)
	f3 = int32(uint32(f2*fZ)>>(uint(f0)%32)) | f2*f1
	f4 = 8
	f5 = bg + f4
	cD = fS - f4
	if 3 < uint32(cD) {
		bg = f5
		fR = f3
		fS = cD
		goto bC
	}
	ag = f5
	aD = f3
	bm = cD
f:
	gC = 0
	switch bm - 1 {
	case 0:
		gE = gC
		goto B
	case 1:
		gD = gC
		goto C
	case 2:
		goto bD
	default:
		gG = aD
	}
bE:
	gH = k ^ gG
	gI = 16
	gJ = (int32(uint32(gH)>>(uint(gI)%32)) ^ gH) * -2048144789
	gK = (int32(uint32(gJ)>>13) ^ gJ) * -1028477387
	gL = g + 48
	jI = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	bn = int32(uint32(gK)>>(uint(gI)%32)) ^ gK
	aE = d + 4
	aF = jI
	aG = gL
	goto am
D:
	gG = (gF ^ cO - base.I32_rotl(cO, int32(7))) * 461845907
	goto bE
by:
	ag = c
	aD = ae
	bm = k
	goto f
A:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f8 = 3
	aB = x << (uint(f8) % 32)
	cE = (f7 | jA) << (uint(aB) % 32)
	f9 = 4
	cF = f9 - x
	bh = cF << (uint(f8) % 32)
	bi = c + cF
	bj = k - cF
	if uint32(bj) < uint32(f9) {
		af = bi
		bl = ae
		E = bj
		cM = cE
		goto E
	}
	ga = k + x
	if ga&4 == 0 {
		goto bF
	}
	cG = bi
	cH = ae
	cI = bj
	cJ = cE
bG:
	if ga&-4 == 8 {
		af = cG
		bl = cH
		E = cI
		cM = cJ
		goto E
	}
	bk = cG
	gf = cH
	gg = cI
	gh = cJ
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	gi = *(*int32)(unsafe.Add(a, uint32(bk)))
	gj = int32(int64(cK<<(uint(bh)%32)) | int64(int32(uint32(gi)>>(uint(aB)%32))))
	gk = -862048943
	gl = 15
	gm = 1520566272
	gn = int32(int64(int32(uint32(gh)>>(uint(aB)%32))) | int64(gi<<(uint(bh)%32)))
	gp = int32(uint32(gn*gk)>>(uint(gl)%32)) | gn*gm ^ gf
	gq = 461845907
	gr = 21
	gs = 967612416
	gt = int32(uint32(gj*gk)>>(uint(gl)%32)) | gj*gm ^ (int32(uint32(gp*gq)>>(uint(gr)%32)) | gp*gs)
	gu = int32(uint32(gt*gq)>>(uint(gr)%32)) | gt*gs
	gv = 8
	gw = bk + gv
	cL = gg - gv
	if 3 < uint32(cL) {
		bk = gw
		gf = gu
		gg = cL
		gh = cK
		goto bH
	}
	af = gw
	bl = gu
	E = cL
	cM = cK
E:
	gx = 0
	jB = base.B2i32(uint32(E) < uint32(x))
	if uint32(E) < uint32(x) {
		goto bI
	}
	aC = x
bJ:
	switch aC - 1 {
	case 0:
		gz = gx
		goto F
	case 1:
		gy = gx
		goto G
	case 2:
		goto bK
	default:
		gA = aC
	}
bL:
	cN = int32(int64(gA<<(uint(bh)%32)) | int64(int32(uint32(cM)>>(uint(aB)%32))))
	if uint32(E) < uint32(x) {
		gF = bl
		cO = cN
		goto D
	}
	gB = cN*1520566272 | int32(uint32(cN*-862048943)>>15) ^ bl
	ag = af + aC
	aD = int32(uint32(gB*461845907)>>21) | gB*967612416
	bm = E - aC
	goto f
z:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	f7 = jz<<8 | f6
	goto A
bz:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	f6 = jy << 16
	goto z
bA:
	cB = c
	cC = ae
	fQ = k
	goto bB
bF:
	gb = *(*int32)(unsafe.Add(a, uint32(bi)))
	gc = int32(int64(int32(uint32(cE)>>(uint(aB)%32))) | int64(gb<<(uint(bh)%32)))
	gd = int32(uint32(gc*-862048943)>>15) | gc*1520566272 ^ ae
	ge = 4
	cG = bi + ge
	cH = int32(uint32(gd*461845907)>>21) | gd*967612416
	cI = bj - ge
	cJ = gb
	goto bG
bI:
	aC = E
	goto bJ
F:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	gA = gz | jE
	goto bL
G:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	gz = jD<<8 | gy
	goto F
bK:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(af+2))))
	gy = jC << 16
	goto G
B:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	gF = aD
	cO = gE | jH
	goto D
C:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(ag+1))))
	gE = jG<<8 | gD
	goto B
bD:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(ag+2))))
	gD = jF << 16
	goto C
an:
	m.StepsLeft = b - 1
	jK = Fn7446(m, aF, bn, 3210, aE)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		H = g
		I = bn
		J = aE
		K = aF
		L = aG
		N = c
		O = o
		P = ay
		Q = r
		R = az
		S = p
		T = s
		U = t
		V = aA
		W = k
		X = 3
		goto a
	}
	gM = jK
	goto ao
ap:
	bo = gM
	goto aq
ar:
	if bo != 0 {
		hN = g
		hO = bo
		hP = aF
		goto av
	}
	F = o - c
	ah = -22609762
	gN = 0
	if uint32(F) < 4 {
		goto bM
	}
	y = c & 3
	switch y - 1 {
	case 0:
		goto bN
	case 1:
		g7 = gN
		goto H
	case 2:
		g8 = gN
		goto I
	default:
	}
	gO = 4
	bp = F - gO
	if bp&gO != 0 {
		goto bO
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)))
	gQ = int32(uint32(gP*-862048943)>>15) | gP*1520566272 ^ ah
	cP = c + 4
	cQ = int32(uint32(gQ*461845907)>>21) | gQ*967612416
	gR = bp
bP:
	if uint32(bp) < 4 {
		aj = cP
		aJ = cQ
		bw = bp
		goto g
	}
	bq = cP
	gS = cQ
	gT = gR
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	gV = -862048943
	gW = 15
	gX = 1520566272
	gY = *(*int32)(unsafe.Add(a, uint32(bq)))
	gZ = int32(uint32(gY*gV)>>(uint(gW)%32)) | gY*gX ^ gS
	g0 = 461845907
	g1 = 21
	g2 = 967612416
	g3 = int32(uint32(gU*gV)>>(uint(gW)%32)) | gU*gX ^ (int32(uint32(gZ*g0)>>(uint(g1)%32)) | gZ*g2)
	g4 = int32(uint32(g3*g0)>>(uint(g1)%32)) | g3*g2
	g5 = 8
	g6 = bq + g5
	cR = gT - g5
	if 3 < uint32(cR) {
		bq = g6
		gS = g4
		gT = cR
		goto bQ
	}
	aj = g6
	aJ = g4
	bw = cR
g:
	hC = 0
	switch bw - 1 {
	case 0:
		hE = hC
		goto J
	case 1:
		hD = hC
		goto K
	case 2:
		goto bR
	default:
		hG = aJ
	}
bS:
	hH = F ^ hG
	hI = 16
	hJ = (int32(uint32(hH)>>(uint(hI)%32)) ^ hH) * -2048144789
	hK = (int32(uint32(hJ)>>13) ^ hJ) * -1028477387
	jY = *(*int32)(unsafe.Add(a, uint32(aG)))
	hL = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(hL)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(hL)
	bx = d + 4
	by = int32(uint32(hK)>>(uint(hI)%32)) ^ hK
	bz = jY
	goto as
L:
	hG = (hF ^ c2 - base.I32_rotl(c2, int32(7))) * 461845907
	goto bS
bM:
	aj = c
	aJ = ah
	bw = F
	goto g
I:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g9 = 3
	aH = y << (uint(g9) % 32)
	cS = (g8 | jQ) << (uint(aH) % 32)
	ha = 4
	cT = ha - y
	br = cT << (uint(g9) % 32)
	bs = c + cT
	bt = F - cT
	if uint32(bt) < uint32(ha) {
		ai = bs
		bv = ah
		G = bt
		c0 = cS
		goto M
	}
	hb = F + y
	if hb&4 == 0 {
		goto bT
	}
	cU = bs
	cV = ah
	cW = bt
	cX = cS
bU:
	if hb&-4 == 8 {
		ai = cU
		bv = cV
		G = cW
		c0 = cX
		goto M
	}
	bu = cU
	hg = cV
	hh = cW
	hi = cX
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	hj = *(*int32)(unsafe.Add(a, uint32(bu)))
	hk = int32(int64(cY<<(uint(br)%32)) | int64(int32(uint32(hj)>>(uint(aH)%32))))
	hl = -862048943
	hm = 15
	hn = 1520566272
	ho = int32(int64(int32(uint32(hi)>>(uint(aH)%32))) | int64(hj<<(uint(br)%32)))
	hp = int32(uint32(ho*hl)>>(uint(hm)%32)) | ho*hn ^ hg
	hq = 461845907
	hr = 21
	hs = 967612416
	ht = int32(uint32(hk*hl)>>(uint(hm)%32)) | hk*hn ^ (int32(uint32(hp*hq)>>(uint(hr)%32)) | hp*hs)
	hu = int32(uint32(ht*hq)>>(uint(hr)%32)) | ht*hs
	hv = 8
	hw = bu + hv
	cZ = hh - hv
	if 3 < uint32(cZ) {
		bu = hw
		hg = hu
		hh = cZ
		hi = cY
		goto bV
	}
	ai = hw
	bv = hu
	G = cZ
	c0 = cY
M:
	hx = 0
	jR = base.B2i32(uint32(G) < uint32(y))
	if uint32(G) < uint32(y) {
		goto bW
	}
	aI = y
bX:
	switch aI - 1 {
	case 0:
		hz = hx
		goto N
	case 1:
		hy = hx
		goto O
	case 2:
		goto bY
	default:
		hA = aI
	}
bZ:
	c1 = int32(int64(hA<<(uint(br)%32)) | int64(int32(uint32(c0)>>(uint(aH)%32))))
	if uint32(G) < uint32(y) {
		hF = bv
		c2 = c1
		goto L
	}
	hB = c1*1520566272 | int32(uint32(c1*-862048943)>>15) ^ bv
	aj = ai + aI
	aJ = int32(uint32(hB*461845907)>>21) | hB*967612416
	bw = G - aI
	goto g
H:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	g8 = jP<<8 | g7
	goto I
bN:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	g7 = jO << 16
	goto H
bO:
	cP = c
	cQ = ah
	gR = F
	goto bP
bT:
	hc = *(*int32)(unsafe.Add(a, uint32(bs)))
	hd = int32(int64(int32(uint32(cS)>>(uint(aH)%32))) | int64(hc<<(uint(br)%32)))
	he = int32(uint32(hd*-862048943)>>15) | hd*1520566272 ^ ah
	hf = 4
	cU = bs + hf
	cV = int32(uint32(he*461845907)>>21) | he*967612416
	cW = bt - hf
	cX = hc
	goto bU
bW:
	aI = G
	goto bX
N:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	hA = hz | jU
	goto bZ
O:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(ai+1))))
	hz = jT<<8 | hy
	goto N
bY:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(ai+2))))
	hy = jS << 16
	goto O
J:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	hF = aJ
	c2 = hE | jX
	goto L
K:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	hE = jW<<8 | hD
	goto J
bR:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(aj+2))))
	hD = jV << 16
	goto K
at:
	m.StepsLeft = b - 1
	j0 = Fn7446(m, bz, by, 3210, bx)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		H = bx
		I = by
		J = aE
		K = bz
		L = aG
		N = c
		O = o
		P = ay
		Q = r
		R = az
		S = p
		T = s
		U = t
		V = aA
		W = k
		X = 4
		goto a
	}
	hM = j0
	goto au
aw:
	m.G0 = d + 16
	m.StepsLeft = b
	return
ay:
	m.StepsLeft = b - 1
	Fn3965(m, q, 21)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		H = c3
		I = c4
		J = c5
		K = c6
		L = c7
		N = c
		O = o
		P = c8
		Q = r
		R = c9
		S = p
		T = s
		U = t
		V = da
		W = k
		X = 5
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn3965(m, q, 21)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		H = db
		I = dc
		J = dd
		K = de
		L = df
		N = c
		O = o
		P = dg
		Q = r
		R = dh
		S = p
		T = s
		U = t
		V = di
		W = k
		X = 6
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	dj = 1
	g = bA
	l = bB - dj
	dL = bC
	h = bD + dj
	i = bE + dj
	am = bF
	an = bG
	ao = bH
	goto Z
}
func Fn6583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, cn, co, cp, cq, cr, l, cs, ct, cu, cv, cw, cx, cy, n, d int32
	var f, o, aO, aP, aa, cz, cA, cB, cC, cD, cE, cF, g, cG, cH, aQ int32
	var as, c, cI, cJ, cK, aR, aS, aT, aU, aV, aW, aX, at, au, cL, aY int32
	var aZ, cM, cN, cO, cP, cQ, av, cR, a0, cS, cT, cU, cV, cW, cX, cY int32
	var a1, cZ, a2, c0, ab, c1, a3, a4, c2, c3, h, c4, a5, a6, a7, c5 int32
	var a8, c6, c7, c8, c9, da, db, dc, aw, dd, de, df, ax, dg, ay, dh int32
	var R, az, di, dj, a9, ac, ad, dk, ba, dl, dm, dn, do, dp, aA, dq int32
	var bb, dr, ds, dt, du, dv, dw, dx, bc, dy, bd, dz, ae, dA, be, bf int32
	var dB, dC, i, dD, bg, bh, bi, dE, bj, dF, dG, dH, dI, dJ, dK, dL int32
	var aB, dM, dN, dO, aC, bk, dP, bl, af, ag, dQ, p, dR, bm, dS, dT int32
	var D, dU, dV, bn, ah, dW, bo, dX, dY, E, dZ, J, d0, d1, ai, d2 int32
	var bp, bq, d3, br, d4, d5, d6, d7, d8, aD, d9, bs, ea, eb, ec, ed int32
	var ee, ef, eg, bt, eh, bu, ei, aj, ej, bv, bw, ek, el, j, em, bx int32
	var by, bz, en, bA, eo, ep, eq, er, es, et, eu, aE, ev, ew, ex, aF int32
	var ey, bB, bC, ak, ez, al, eA, bD, eB, eC, bE, K, S, am, eD, bF int32
	var eE, bG, eF, bH, eG, eH, eI, eJ, eK, aG, eL, bI, eM, eN, eO, eP int32
	var eQ, eR, eS, bJ, eT, bK, eU, an, eV, bL, bM, eW, eX, k, eY, bN int32
	var bO, bP, eZ, bQ, e0, e1, e2, e3, e4, e5, e6, aH, e7, e8, e9, aI int32
	var fa, bR, aJ, fb, fc, bS, fd, fe, bT, aK, ff, q, r, s, t, u int32
	var v, fg, fh, fi, fj, fk, fl, w, fm, fn, fo int32
	var fp, bU, L, T, bV, bW, N, aL, bX, aM, bY, fq, fr, fs, bZ, e int64
	var b0, b1, ft, b2, O, U, b3, P, b4, b5, ao, b6, b7, b8, b9, ca int64
	var cb, cc, ap, cd, fu, fv, fw, fx, aq, ar, fy, fz, F, ce, cf, x int64
	var y, V, fA, fB, G, cg, ch, z, W, X, Q, fC, fD, H, ci, cj int64
	var A, aN, ck, Y, fE, fF, I, cl, cm, B, C int64
	Z = 0
	cn = m.G1
	if cn == 2 {
		goto k
	}
	n = l0
	d = l1
	f = l2
	o = l3
	aO = Z
	aP = Z
	aa = Z
	bU = 0
l:
	cz = m.G1
	if cz == 2 {
		goto m
	}
	g = Z
n:
	cG = m.G1
	if cG == 0 {
		goto o
	}
	as = aO
	c = aP
	e = bU
p:
	cI = m.G1
	if cI == 0 {
		goto q
	}
	at = n
	au = as
	ar = e
r:
	cL = m.G1
	aY = 0
	if base.B2i32(cL == aY)|base.B2i32(g == aY) != 0 {
		goto s
	}
	ay = at
t:
	dh = m.G1
	if dh == 0 {
		aK = ay
		goto g
	}
	R = ay
	az = au
	y = ar
h:
	di = m.G1
	if di == 0 {
		goto u
	}
	ac = R
	ad = az
	V = y
i:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	bl = ad
w:
	af = ac
	W = V
	ag = bl
x:
	dQ = m.G1
	if dQ == 0 {
		goto y
	}
	p = aa
z:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	D = ag
B:
	dU = m.G1
	if dU == 0 {
		goto C
	}
	ah = af
D:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	E = ah
F:
	dZ = m.G1
	if dZ != 0 {
		goto G
	}
	J = base.B2i32(f == 0)
H:
	d0 = m.G1
	if d0 == 0 {
		goto I
	}
	ai = d
	Q = W
J:
	d2 = m.G1
	if d2|ai == 0 {
		goto K
	}
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	bB = J
M:
	bC = ai
	ak = bB
N:
	ez = m.G1
	if ez == 0 {
		goto O
	}
	al = bC
P:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	bE = E
R:
	K = bE
	S = al
	am = ak
	aN = Q
j:
	eD = m.G1
	if eD != 0 {
		goto S
	}
	ck = *(*int64)(unsafe.Add(a, uint32(o)))
	Y = ck
	bF = base.B2i32(2147483647 < uint64(ck+1073741824))
T:
	eE = m.G1
	if bF|eE == 0 {
		goto U
	}
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	bR = am
W:
	aJ = bR
X:
	fb = m.G1
	if fb == 0 {
		goto Y
	}
Z:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
	bT = K
ab:
	aK = bT
g:
	ff = m.G1
	if ff == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 36
	cr = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fp = *(*int64)(unsafe.Add(a, uint32(l)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+32))
	cy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = cs
	d = cy
	f = ct
	o = cu
	aO = cw
	aP = cv
	aa = cx
	bU = fp
	goto l
a:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = v
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = u
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 36
	m.StepsLeft = b
	return 0
m:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	g = cF
	goto n
o:
	cH = m.G0
	aQ = cH - 80
	m.G0 = aQ
	if f == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	if L == 1 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(o)))
	if T == 1 {
		goto b
	}
	if L < T {
		goto ad
	}
	bV = T
ae:
	if T < L {
		goto af
	}
	bW = T
ag:
	aL = bV
	aM = bW
	N = aL
	bX = aM
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = base.I64_rem_s(bX, N)
	if bY != 0 {
		aL = bY
		aM = N
		N = aL
		bX = aM
		goto ah
	}
	if N == 1 {
		goto b
	}
	fq = base.I64_div_s(L, N)
	*(*int64)(unsafe.Add(a, uint32(d))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(o)))
	fs = base.I64_div_s(fr, N)
	*(*int64)(unsafe.Add(a, uint32(o))) = fs
b:
	bZ = *(*int64)(unsafe.Add(a, uint32(n)))
	as = base.B2i32(bZ <= 0)
	c = aQ
	e = bZ
	goto p
ad:
	bV = L
	goto ae
af:
	bW = L
	goto ag
q:
	if as == 0 {
		goto ai
	}
	cK = base.B2i32(e < -9223372036)
	if e < -9223372036 {
		ac = n
		ad = cK
		V = e
		goto i
	}
	ft = int64(*(*int32)(unsafe.Add(a, uint32(n+8))))
	b2 = ft
aj:
	O = e*1000000000 + b2
	aR = 0
	aS = base.B2i32(f == aR)
	if aS == aR {
		goto ak
	}
	aV = aS
	ap = O
al:
	if ap < 0 {
		goto am
	}
	fw = *(*int64)(unsafe.Add(a, uint32(o)))
	fx = base.I64_div_s(ap, fw)
	aq = fx
an:
	aW = base.B2i32(2147483647 < uint64(aq+1073741824))
	if aW == 0 {
		goto ao
	}
	at = aW
	au = aV
	ar = aq
	goto r
ai:
	b0 = int64(*(*int32)(unsafe.Add(a, uint32(n+8))))
	b1 = base.I64_div_s(b0^9223372036854775807, int64(1000000000))
	cJ = base.B2i32(e <= b1)
	if e <= b1 {
		b2 = b0
		goto aj
	}
	R = n
	az = cJ
	y = e
	goto h
ak:
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	b3 = 63
	aT = c - -64
	P = 32
	b4 = int64(uint64(O) >> (uint(P) % 64))
	b5 = int64(uint64(U) >> (uint(P) % 64))
	ao = 4294967295
	b6 = O & ao
	b7 = U & ao
	b8 = b6 * b7
	b9 = int64(uint64(b8)>>(uint(P)%64)) + b6*b5
	ca = b7*b4 + b9&ao
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = U*(O>>(uint(b3)%64)) + U>>(uint(b3)%64)*O + b4*b5 + int64(uint64(b9)>>(uint(P)%64)) + int64(uint64(ca)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(aT))) = b8&ao | ca<<(uint(P)%64)
	cb = *(*int64)(unsafe.Add(a, uint32(c)+72))
	cc = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aU = base.B2i32(cb != cc>>63)
	if cb != cc>>63 {
		R = n
		az = aU
		y = e
		goto h
	}
	aV = aU
	ap = O * U
	goto al
am:
	cd = -1
	fu = *(*int64)(unsafe.Add(a, uint32(o)))
	fv = base.I64_div_s(ap^cd, fu)
	aq = fv ^ cd
	goto an
ao:
	aX = 1
	aK = base.I32_wrap_i64(aq)<<(uint(aX)%32) | aX
	goto g
s:
	aZ = 0
	cM = m.G1
	if cM == 2 {
		goto ap
	}
	F = ar
	a0 = aZ
	ce = 0
aq:
	cS = m.G1
	if cS == 2 {
		goto ar
	}
	a1 = aZ
as:
	cZ = m.G1
	if cZ == 0 {
		goto at
	}
	ab = a0
	x = ce
au:
	c1 = m.G1
	a3 = 0
	if base.B2i32(c1 == a3)|base.B2i32(a1 == a3) != 0 {
		goto av
	}
	h = ab
aw:
	c4 = m.G1
	if c4 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dg = m.G1
	if dg == 1 {
		q = at
		r = d
		s = f
		t = au
		u = aa
		C = ar
		v = 0
		goto a
	}
	ay = ax
	goto t
ap:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cQ)))
	fy = *(*int64)(unsafe.Add(a, uint32(av)))
	fz = *(*int64)(unsafe.Add(a, uint32(av)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(av)+8))
	F = fy
	a0 = cR
	ce = fz
	goto aq
ay:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = F
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(aw)+12)) = x
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 20
	ax = 0
	goto c
ar:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	a1 = cY
	goto as
at:
	if !(uint64(F+1073741824) <= 2147483647) {
		cf = F >> 63
		c0 = *(*int32)(unsafe.Add(a, _consts[66]))
		ab = c0
		x = cf ^ F - cf
		goto au
	}
	a2 = 1
	ax = base.I32_wrap_i64(F)<<(uint(a2)%32) | a2
	goto c
av:
	a4 = 1
	m.StepsLeft = b - 1
	c2 = Fn3221(m, ab, 2, a4)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == a4 {
		goto ay
	}
	h = c2
	goto aw
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a5&16384 != 0 {
		goto az
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(c5))) = x
	if 4294967296 <= uint64(x) {
		goto aA
	}
	a8 = base.B2i32(base.I32_wrap_i64(x) != 0)
aB:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = a8
aC:
	if F < 0 {
		goto aD
	}
aE:
	ax = h
	goto c
az:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = x
	if base.I32_wrap_i64(x) != 0 {
		goto aF
	}
	a6 = 0
aG:
	if 4294967296 <= uint64(x) {
		goto aH
	}
	a7 = a6
aI:
	*(*int32)(unsafe.Add(a, uint32(h))) = a5&-16744449 | a7
	goto aC
aF:
	a6 = 32768
	goto aG
aH:
	a7 = 65536
	goto aI
aA:
	a8 = 2
	goto aB
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c6 & -8193
	goto aE
u:
	dj = base.B2i32(2147483647 < uint64(y+1073741824))
	if 2147483647 < uint64(y+1073741824) {
		ac = R
		ad = dj
		V = y
		goto i
	}
	a9 = 1
	af = R
	W = y
	ag = base.I32_wrap_i64(y)<<(uint(a9)%32) | a9
	goto x
v:
	ba = 0
	dl = m.G1
	if dl == 2 {
		goto aJ
	}
	G = V
	bb = ba
	cg = 0
aK:
	dr = m.G1
	if dr == 2 {
		goto aL
	}
	bc = ba
aM:
	dy = m.G1
	if dy == 0 {
		goto aN
	}
	ae = bb
	z = cg
aO:
	dA = m.G1
	be = 0
	if base.B2i32(dA == be)|base.B2i32(bc == be) != 0 {
		goto aP
	}
	i = ae
aQ:
	dD = m.G1
	if dD == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bk = 1
	dP = m.G1
	if dP == bk {
		q = ac
		r = d
		s = f
		t = ad
		u = aa
		C = V
		v = bk
		goto a
	}
	bl = aC
	goto w
aJ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 20
	dp = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dp)))
	fA = *(*int64)(unsafe.Add(a, uint32(aA)))
	fB = *(*int64)(unsafe.Add(a, uint32(aA)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	G = fA
	bb = dq
	cg = fB
	goto aK
aS:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = G
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(aB)+12)) = z
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	aC = 0
	goto d
aL:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bc = dx
	goto aM
aN:
	if !(uint64(G+1073741824) <= 2147483647) {
		ch = G >> 63
		dz = *(*int32)(unsafe.Add(a, _consts[66]))
		ae = dz
		z = ch ^ G - ch
		goto aO
	}
	bd = 1
	aC = base.I32_wrap_i64(G)<<(uint(bd)%32) | bd
	goto d
aP:
	bf = 1
	m.StepsLeft = b - 1
	dB = Fn3221(m, ae, 2, bf)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bf {
		goto aS
	}
	i = dB
	goto aQ
aR:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if bg&16384 != 0 {
		goto aT
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(dE))) = z
	if 4294967296 <= uint64(z) {
		goto aU
	}
	bj = base.B2i32(base.I32_wrap_i64(z) != 0)
aV:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bj
aW:
	if G < 0 {
		goto aX
	}
aY:
	aC = i
	goto d
aT:
	*(*int64)(unsafe.Add(a, uint32(i+12))) = z
	if base.I32_wrap_i64(z) != 0 {
		goto aZ
	}
	bh = 0
a0:
	if 4294967296 <= uint64(z) {
		goto a1
	}
	bi = bh
a2:
	*(*int32)(unsafe.Add(a, uint32(i))) = bg&-16744449 | bi
	goto aW
aZ:
	bh = 32768
	goto a0
a1:
	bi = 65536
	goto a2
aU:
	bj = 2
	goto aV
aX:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dF & -8193
	goto aY
y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2000000001
	p = c + 48
	goto z
A:
	bm = 1
	m.StepsLeft = b - 1
	dS = Fn8594(m, ag, 42, bm, p)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bm {
		q = af
		r = d
		s = f
		t = ag
		u = p
		C = W
		v = 2
		goto a
	}
	D = dS
	goto B
C:
	dV = *(*int32)(unsafe.Add(a, uint32(af+8)))
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dV<<(uint(bn)%32) | bn
	ah = c + 32
	goto D
E:
	bo = 1
	m.StepsLeft = b - 1
	dX = Fn8594(m, D, 43, bo, ah)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bo {
		q = ah
		r = d
		s = f
		t = D
		u = p
		C = W
		v = 3
		goto a
	}
	E = dX
	goto F
G:
	J = f
	goto H
I:
	if J != 0 {
		K = E
		S = d
		am = J
		aN = W
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(d)))
	d1 = base.B2i32(X == 1)
	if X == 1 {
		K = E
		S = d1
		am = J
		aN = X
		goto j
	}
	ai = base.B2i32(2147483647 < uint64(X+1073741824))
	Q = X
	goto J
K:
	bp = 1
	bq = base.I32_wrap_i64(Q) << (uint(bp) % 32)
	bC = bq
	ak = bq | bp
	goto N
L:
	br = 0
	d4 = m.G1
	if d4 == 2 {
		goto a3
	}
	H = Q
	bs = br
	ci = 0
a4:
	ea = m.G1
	if ea == 2 {
		goto a5
	}
	bt = br
a6:
	eh = m.G1
	if eh == 0 {
		goto a7
	}
	aj = bs
	A = ci
a8:
	ej = m.G1
	bv = 0
	if base.B2i32(ej == bv)|base.B2i32(bt == bv) != 0 {
		goto a9
	}
	j = aj
ba:
	em = m.G1
	if em == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ey = m.G1
	if ey == 1 {
		q = E
		r = ai
		s = J
		t = D
		u = p
		C = Q
		v = 4
		goto a
	}
	bB = aF
	goto M
a3:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(d8)))
	fC = *(*int64)(unsafe.Add(a, uint32(aD)))
	fD = *(*int64)(unsafe.Add(a, uint32(aD)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	H = fC
	bs = d9
	ci = fD
	goto a4
bc:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = H
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(aE)+12)) = A
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	aF = 0
	goto e
a5:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bt = eg
	goto a6
a7:
	if !(uint64(H+1073741824) <= 2147483647) {
		cj = H >> 63
		ei = *(*int32)(unsafe.Add(a, _consts[66]))
		aj = ei
		A = cj ^ H - cj
		goto a8
	}
	bu = 1
	aF = base.I32_wrap_i64(H)<<(uint(bu)%32) | bu
	goto e
a9:
	bw = 1
	m.StepsLeft = b - 1
	ek = Fn3221(m, aj, 2, bw)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == bw {
		goto bc
	}
	j = ek
	goto ba
bb:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if bx&16384 != 0 {
		goto bd
	}
	en = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(en))) = A
	if 4294967296 <= uint64(A) {
		goto be
	}
	bA = base.B2i32(base.I32_wrap_i64(A) != 0)
bf:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bA
bg:
	if H < 0 {
		goto bh
	}
bi:
	aF = j
	goto e
bd:
	*(*int64)(unsafe.Add(a, uint32(j+12))) = A
	if base.I32_wrap_i64(A) != 0 {
		goto bj
	}
	by = 0
bk:
	if 4294967296 <= uint64(A) {
		goto bl
	}
	bz = by
bm:
	*(*int32)(unsafe.Add(a, uint32(j))) = bx&-16744449 | bz
	goto bg
bj:
	by = 32768
	goto bk
bl:
	bz = 65536
	goto bm
be:
	bA = 2
	goto bf
bh:
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = eo & -8193
	goto bi
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	al = c + 16
	goto P
Q:
	bD = 1
	m.StepsLeft = b - 1
	eB = Fn8594(m, E, 42, bD, al)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bD {
		q = E
		r = al
		s = ak
		t = D
		u = p
		C = Q
		v = 5
		goto a
	}
	bE = eB
	goto R
S:
	Y = aN
	bF = S
	goto T
U:
	bG = 1
	aJ = base.I32_wrap_i64(Y)<<(uint(bG)%32) | bG
	goto X
V:
	bH = 0
	eG = m.G1
	if eG == 2 {
		goto bn
	}
	I = Y
	bI = bH
	cl = 0
bo:
	eM = m.G1
	if eM == 2 {
		goto bp
	}
	bJ = bH
bq:
	eT = m.G1
	if eT == 0 {
		goto br
	}
	an = bI
	B = cl
bs:
	eV = m.G1
	bL = 0
	if base.B2i32(eV == bL)|base.B2i32(bJ == bL) != 0 {
		goto bt
	}
	k = an
bu:
	eY = m.G1
	if eY == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fa = m.G1
	if fa == 1 {
		q = K
		r = S
		s = am
		t = D
		u = p
		C = Y
		v = 6
		goto a
	}
	bR = aI
	goto W
bn:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 20
	eK = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eK)))
	fE = *(*int64)(unsafe.Add(a, uint32(aG)))
	fF = *(*int64)(unsafe.Add(a, uint32(aG)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	I = fE
	bI = eL
	cl = fF
	goto bo
bw:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = I
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(aH)+12)) = B
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 20
	aI = 0
	goto f
bp:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bJ = eS
	goto bq
br:
	if !(uint64(I+1073741824) <= 2147483647) {
		cm = I >> 63
		eU = *(*int32)(unsafe.Add(a, _consts[66]))
		an = eU
		B = cm ^ I - cm
		goto bs
	}
	bK = 1
	aI = base.I32_wrap_i64(I)<<(uint(bK)%32) | bK
	goto f
bt:
	bM = 1
	m.StepsLeft = b - 1
	eW = Fn3221(m, an, 2, bM)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == bM {
		goto bw
	}
	k = eW
	goto bu
bv:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if bN&16384 != 0 {
		goto bx
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int64)(unsafe.Add(a, uint32(eZ))) = B
	if 4294967296 <= uint64(B) {
		goto by
	}
	bQ = base.B2i32(base.I32_wrap_i64(B) != 0)
bz:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bQ
bA:
	if I < 0 {
		goto bB
	}
bC:
	aI = k
	goto f
bx:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = B
	if base.I32_wrap_i64(B) != 0 {
		goto bD
	}
	bO = 0
bE:
	if 4294967296 <= uint64(B) {
		goto bF
	}
	bP = bO
bG:
	*(*int32)(unsafe.Add(a, uint32(k))) = bN&-16744449 | bP
	goto bA
bD:
	bO = 32768
	goto bE
bF:
	bP = 65536
	goto bG
by:
	bQ = 2
	goto bz
bB:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e0 & -8193
	goto bC
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	goto Z
aa:
	bS = 1
	m.StepsLeft = b - 1
	fd = Fn8594(m, K, 47, bS, c)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == bS {
		q = K
		r = S
		s = aJ
		t = D
		u = p
		C = Y
		v = 7
		goto a
	}
	bT = fd
	goto ab
ac:
	m.G0 = c + 80
	m.StepsLeft = b
	return aK
}
func Fn6675(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cK, cL, cM, cN, cO, i, cP, cQ, cR, cS, cT, cU, cV, t, bc int32
	var bd, be, az, bf, w, cW, cX, cY, cZ, c0, c1, c2, g, c3, c4, aA int32
	var c5, bg, bh, bi, O, c6, P, aB, c7, e, Q, c, x, d, c8, c9 int32
	var R, da, db, y, dc, bj, dd, de, aC, df, bk, bl, dg, bm, bn, S int32
	var T, U, dh, di, V, dj, dk, bo, dl, aD, dm, bp, bq, dn, br, do int32
	var bs, aE, W, bt, dp, bu, u, dq, dr, ds, f, dt, bv, du, bw, aF int32
	var bx, dv, dw, by, dx, aG, aH, bz, X, aI, Y, dy, bA, dz, Z, aa int32
	var dA, ab, dB, dC, dD, dE, dF, z, dG, dH, dI, dJ, dK, ac, ad, bB int32
	var bC, bD, dL, dM, dN, dO, dP, dQ, dR, A, dS, bE, dT, bF, bG, dU int32
	var dV, aJ, bH, dW, ae, v, aK, aL, dX, bI, dY, dZ, aM, d0, d1, af int32
	var bJ, aN, d2, d3, bK, d4, B, d5, d6, d7, d8, bL, d9, ea, ag, eb int32
	var ec, ed, ah, ee, bM, bN, ef, bO, bP, eg, ai, aj, eh, ei, ej, ek int32
	var el, em, C, en, eo, ep, bQ, eq, aO, er, bR, bS, es, ak, bT, bU int32
	var et, al, eu, bV, ev, ew, ex, ey, ez, D, eA, eB, am, bW, eC, eD int32
	var eE, eF, eG, eH, eI, aP, eJ, eK, j, bX, eL, aQ, E, eM, bY, eN int32
	var eO, eP, eQ, bZ, eR, eS, b0, eT, eU, eV, eW, eX, eY, F, eZ, e0 int32
	var e1, e2, e3, b1, b2, b3, e4, b4, b5, e5, b6, an, G, aR, b7, b8 int32
	var e6, H, ao, ap, aS, aT, e7, aU, aV, aq, ar, e8, e9, fa, aW, aX int32
	var fb, b9, ca, cb, aY, cc, fc, cd, fd, aZ, fe, ff, ce, fg, fh, fi int32
	var fj, fk, I, fl, fm, as, cf, fn, fo, fp, fq, fr, fs, ft, a0, fu int32
	var fv, k, cg, fw, a1, J, fx, ch, fy, fz, fA, fB, ci, fC, fD, cj int32
	var fE, fF, fG, fH, fI, fJ, K, fK, fL, fM, fN, fO, fP, fQ, fR, l int32
	var n, o, p, q, r, fS, fT, fU, fV, fW, fX, s, fY, fZ, f0 int32
	var ck, cl, a2, f1, f2, f3, cm, a3, cn, f4, at, f5, f6, f7, L, au int64
	var f8, av, a4, co, cp, a5, cq, f9, cr, ga, cs, a6, ct, cu, cv, cw int64
	var cx, cy, a7, gb, gc, gd, cz, a8, cA, ge, aw, gf, gg, gh, N, ax int64
	var gi, ay, a9, cB, cC, ba, cD, gj, cE, gk, cF, bb, cG, cH, cI, cJ int64
	_, _ = eQ, fB
	h = 0
	cK = m.G1
	if cK == 2 {
		goto l
	}
	t = l0
	bc = h
	bd = h
	be = h
	az = h
	bf = h
	w = h
m:
	cW = m.G1
	if cW == 2 {
		goto n
	}
	g = h
o:
	c3 = m.G1
	if c3 == 0 {
		goto p
	}
	e = bc
	Q = bd
	c = be
	x = az
	d = bf
q:
	c8 = m.G1
	if c8 == 0 {
		goto r
	}
	R = Q
s:
	da = m.G1
	if da == 0 {
		goto t
	}
	y = R
u:
	dc = m.G1
	bj = 0
	if base.B2i32(dc == bj)|base.B2i32(g == bj) != 0 {
		goto v
	}
	aC = x
w:
	df = m.G1
	if df == 0 {
		aE = y
		W = aC
		bt = w
		goto x
	}
	bk = y
	bl = aC
y:
	dg = m.G1
	if dg == 0 {
		goto z
	}
	S = bk
	T = bl
	U = w
A:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	V = S
C:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	aD = T
E:
	dm = m.G1
	if dm == 0 {
		goto F
	}
G:
	bp = V
	bq = aD
H:
	dn = m.G1
	if dn == 0 {
		goto I
	}
	bs = bp
J:
	aE = bs
	W = bq
	bt = U
x:
	dp = m.G1
	if dp == 0 {
		goto K
	}
	u = bt
L:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
	f = e
N:
	dt = m.G1
	if dt == 0 {
		goto O
	}
	X = f
	aI = aE
	Y = W
P:
	dy = m.G1
	if dy == 0 {
		goto Q
	}
	Z = X
	aa = aI
R:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	aO = aa
T:
	er = m.G1
	if er == 0 {
		goto U
	}
	ak = Z
	bT = aO
V:
	bU = bT
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = m.G1
	if et == 0 {
		goto X
	}
	al = bU
Y:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
aa:
	e3 = m.G1
	if e3 == 0 {
		goto ab
	}
	b3 = al
ac:
	e4 = m.G1
	if e4 == 0 {
		goto b
	}
	b4 = ak
	b5 = b3
ad:
	e5 = m.G1
	if e5 == 0 {
		goto ae
	}
	H = b4
	ao = b5
	ap = Y
	aS = d
	aT = u
af:
	e7 = m.G1
	if e7 == 0 {
		goto ag
	}
	aq = aS
	ar = aT
ah:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
aj:
	fa = m.G1
	if fa == 0 {
		goto ak
	}
al:
	aW = aq
	aX = ar
d:
	fb = m.G1
	if fb == 0 {
		goto am
	}
	b9 = H
	ca = ao
	cb = ap
	aY = aW
	cc = aX
an:
	fc = m.G1
	if fc == 0 {
		goto ao
	}
	aZ = b9
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = m.G1
	if fe == 0 {
		goto ap
	}
aq:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(g == 6) != 0 {
		goto ar
	}
as:
	fO = m.G1
	if fO == 0 {
		goto at
	}
b:
	fQ = m.G1
	if fQ == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 28
	cO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+20))
	t = cP
	bc = cQ
	bd = cR
	be = cS
	az = cV
	bf = cT
	w = cU
	goto m
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = r
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = q
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 28
	m.StepsLeft = b
	return 0
n:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	g = c2
	goto o
p:
	c4 = m.G0
	aA = c4 - 48
	m.G0 = aA
	c5 = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, _consts[54]))
	if bg != 0 {
		P = bg
		aB = az
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aA)+32)) = bh
	bi = 0
	O = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	if O == bi {
		P = bi
		aB = O
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	P = c6
	aB = O
f:
	c7 = *(*int32)(unsafe.Add(a, uint32(P+84)))
	e = P
	Q = base.B2i32(c7 == 0)
	c = aA
	x = aB
	d = c5
	goto q
r:
	if Q != 0 {
		b9 = e
		ca = Q
		cb = x
		aY = d
		cc = w
		goto an
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+96))))
	R = base.B2i32(c9 != 1)
	goto s
t:
	if R != 0 {
		bk = R
		bl = x
		goto y
	}
	db = *(*int32)(unsafe.Add(a, _consts[84]))
	y = db
	goto u
v:
	m.StepsLeft = b - 1
	dd = Fn6598(m, y, e)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		l = e
		n = y
		o = x
		p = d
		q = w
		r = 0
		goto a
	}
	aC = dd
	goto w
z:
	bm = e + 92
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	S = bn & -3
	T = bn
	U = bm
	goto A
B:
	if S != 0 {
		bp = S
		bq = T
		goto H
	}
	di = *(*int32)(unsafe.Add(a, _consts[84]))
	V = di
	goto C
D:
	m.StepsLeft = b - 1
	dk = Fn6598(m, V, e)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dl = m.G1
	if dl == bo {
		l = e
		n = V
		o = T
		p = d
		q = U
		r = bo
		goto a
	}
	aD = dk
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(U))) = aD
	goto G
I:
	br = e + 96
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(do)
	bs = br
	goto J
K:
	bu = t + 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = W
	u = bu
	goto L
M:
	m.StepsLeft = b - 1
	dr = Fn4561(m, 24)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		l = e
		n = aE
		o = W
		p = d
		q = u
		r = 2
		goto a
	}
	f = dr
	goto N
O:
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 6
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(du)
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	bw = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(d+40))) = f
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	bx = aF + 20
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aF+16))))
	if dv&bv != 0 {
		goto av
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dw
aw:
	dx = *(*int32)(unsafe.Add(a, uint32(by+4)))
	*(*int32)(unsafe.Add(a, uint32(d+36))) = dx
	aG = d + 60
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 0 {
		goto ax
	}
	bz = 2
ay:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bz
	X = aH
	aI = aG
	Y = aF
	goto P
av:
	by = bx
	goto aw
ax:
	bz = aH
	goto ay
Q:
	if X != 0 {
		b4 = X
		b5 = aI
		goto ad
	}
	bA = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bA
	dz = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Z = bA
	aa = dz
	goto R
S:
	ab = 0
	dB = m.G1
	if dB == 2 {
		goto az
	}
	ac = Z
	ad = aa
	bB = ab
	bC = ab
	bD = ab
aA:
	dL = m.G1
	if dL == 2 {
		goto aB
	}
	A = ab
aC:
	dS = m.G1
	if dS == 0 {
		goto aD
	}
	ae = ad
	v = bB
	aK = bC
	aL = bD
aE:
	dX = m.G1
	bI = 0
	if base.B2i32(dX == bI)|base.B2i32(A == bI) != 0 {
		goto aF
	}
	aM = ae
aG:
	d0 = m.G1
	d1 = m.G1
	if d1 != 0 {
		goto aH
	}
	af = base.B2i32(aM == 0)
aI:
	if af != 0 {
		goto aJ
	}
	bJ = 1
aK:
	if bJ != 0 {
		goto aL
	}
	bN = af
aM:
	ef = m.G1
	if ef != 0 {
		goto aN
	}
	bO = 10
aO:
	bP = bO
aP:
	eg = m.G1
	if eg == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eq = m.G1
	if eq == 1 {
		l = Z
		n = aa
		o = Y
		p = d
		q = u
		r = 3
		goto a
	}
	aO = bQ
	goto T
az:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 20
	dF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	dH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ac = dG
	ad = dK
	bB = dH
	bC = dI
	bD = dJ
	goto aA
c:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = aj
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aL
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 20
	bQ = 0
	goto g
aB:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	A = dR
	goto aC
aD:
	bE = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if bE != 0 {
		goto aR
	}
	bF = 0
aS:
	bG = ad + 20
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if dU&1 == 0 {
		goto aT
	}
	aJ = bG
aU:
	bH = aJ + 4
	dW = *(*int32)(unsafe.Add(a, uint32(bH)))
	ae = dW
	v = bF
	aK = aJ
	aL = bH
	goto aE
aR:
	dT = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	bF = dT
	goto aS
aT:
	dV = *(*int32)(unsafe.Add(a, uint32(bG)))
	aJ = dV
	goto aU
aF:
	m.StepsLeft = b - 1
	dY = Fn6730(m, v, ae)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		ai = ae
		aj = 0
		goto c
	}
	aM = dY
	goto aG
aH:
	af = aM
	goto aI
aJ:
	bJ = d0
	goto aK
aL:
	aN = af
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(A == 1) != 0 {
		goto aW
	}
	B = aN
aX:
	d5 = m.G1
	if base.B2i32(d5 == 0)&base.B2i32(B != 10) != 0 {
		bP = B
		goto aP
	}
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(A == 2) != 0 {
		goto aY
	}
	bL = B
aZ:
	d9 = m.G1
	if d9 == 0 {
		goto a0
	}
	ag = bL
a1:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(A == 3) != 0 {
		goto a2
	}
	ah = ag
a3:
	ee = m.G1
	if ah != 0 {
		goto a4
	}
	bM = 1
a5:
	if bM == 0 {
		aN = ah
		goto aV
	}
	bN = ah
	goto aM
aW:
	m.StepsLeft = b - 1
	d3 = Fn6604(m, v, aK)
	a = m.M
	b = m.StepsLeft
	bK = 1
	d4 = m.G1
	if d4 == bK {
		ai = aN
		aj = bK
		goto c
	}
	B = d3
	goto aX
aY:
	m.StepsLeft = b - 1
	d7 = Fn6605(m, ac, v, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		ai = B
		aj = 2
		goto c
	}
	bL = d7
	goto aZ
a0:
	ea = *(*int32)(unsafe.Add(a, uint32(aL)))
	ag = ea
	goto a1
a2:
	m.StepsLeft = b - 1
	ec = Fn6730(m, v, ag)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		ai = ag
		aj = 3
		goto c
	}
	ah = ec
	goto a3
a4:
	bM = ee
	goto a5
aN:
	bO = bN
	goto aO
aQ:
	bQ = bP
	goto g
U:
	if aO != 10 {
		goto b
	}
	bR = d + 60
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	es = base.B2i32(bS != 2)
	if bS != 2 {
		goto b
	}
	ak = bR
	bT = es
	goto V
X:
	ck = 100
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ck
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cl
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cl
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ck
	al = c + 16
	goto Y
Z:
	bV = 0
	a2 = 0
	ev = m.G1
	if ev == 2 {
		goto a6
	}
	am = al
	bW = bV
	cm = a2
	a3 = a2
	cn = a2
a7:
	eC = m.G1
	if eC == 2 {
		goto a8
	}
	aP = bV
a9:
	eJ = m.G1
	if eJ == 0 {
		goto ba
	}
	aQ = am
	E = bW
	L = cm
	au = cn
bb:
	eM = m.G1
	bY = 0
	if base.B2i32(eM == bY)|base.B2i32(aP == bY) != 0 {
		goto bc
	}
	av = a3
bd:
	eO = m.G1
	if eO == 0 {
		goto be
	}
	a6 = L
	ct = au
bf:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(aP == 1) != 0 {
		goto bg
	}
bh:
	eS = m.G1
	if eS == 0 {
		goto bi
	}
h:
	e2 = m.G1
	if e2 == 1 {
		l = ak
		n = al
		o = Y
		p = d
		q = u
		r = 4
		goto a
	}
	goto aa
a6:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 32
	ez = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(D)))
	eB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f1 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	f2 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	f3 = *(*int64)(unsafe.Add(a, uint32(D)+24))
	am = eA
	bW = eB
	cm = f1
	a3 = f3
	cn = f2
	goto a7
i:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = b0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cw
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cv
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 32
	goto h
a8:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aP = eI
	goto a9
ba:
	eK = m.G0
	j = eK - 48
	m.G0 = j
	bX = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = bX
	f4 = *(*int64)(unsafe.Add(a, uint32(am)))
	at = 0
	m.StepsLeft = b - 1
	Fn9846(m, j+16, f4, at, 1000000000, at)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	m.StepsLeft = b - 1
	Fn9846(m, j, f5, at, 1000, at)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int64)(unsafe.Add(a, uint32(j)))
	f7 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(bX+28)))
	aQ = eL
	E = j
	L = f7
	au = f6
	goto bb
bc:
	m.StepsLeft = b - 1
	f8 = Fn8022(m)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		cu = L
		cv = a3
		cw = au
		b0 = 0
		goto i
	}
	av = f8
	goto bd
be:
	a4 = L + au
	if uint64(a4) < uint64(L) {
		goto bj
	}
	co = a4
bk:
	cp = av + co
	a5 = -1
	if uint64(cp) < uint64(av) {
		goto bl
	}
	cq = cp
bm:
	f9 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if f9 != 0 {
		goto bn
	}
	cr = cq
bo:
	ga = *(*int64)(unsafe.Add(a, uint32(E)+24))
	if ga != 0 {
		goto bp
	}
	cs = cr
bq:
	a6 = cs
	ct = a4
	goto bf
bj:
	co = -1
	goto bk
bl:
	cq = a5
	goto bm
bn:
	cr = a5
	goto bo
bp:
	cs = a5
	goto bq
bg:
	m.StepsLeft = b - 1
	eQ = Fn8055(m, aQ, a6, 2)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	eR = m.G1
	if eR == bZ {
		cu = a6
		cv = av
		cw = ct
		b0 = bZ
		goto i
	}
	goto bh
bi:
	m.G0 = E + 48
	goto h
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	b2 = base.B2i32(b1 == 2)
	if b1 == 2 {
		bU = b2
		goto W
	}
	b3 = b2
	goto ac
ae:
	b6 = d + 40
	an = *(*int32)(unsafe.Add(a, uint32(b6)))
	G = an + 12
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	b7 = an + 16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aR+4))) = b8
	*(*int32)(unsafe.Add(a, uint32(b8))) = aR
	*(*int32)(unsafe.Add(a, uint32(b7))) = G
	*(*int32)(unsafe.Add(a, uint32(G))) = G
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(an+21))))
	H = an
	ao = base.B2i32(e6 != 1)
	ap = b6
	aS = G
	aT = aR
	goto af
ag:
	if ao != 0 {
		aW = aS
		aX = aT
		goto d
	}
	aU = H + 8
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		aW = aU
		aX = aV
		goto d
	}
	aq = aU
	ar = aV
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn6597(m, ar)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		l = H
		n = ao
		o = ap
		p = aq
		q = ar
		r = 5
		goto a
	}
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	goto al
am:
	m.StepsLeft = b - 1
	Fn4584(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	goto b
ao:
	cd = aY + 60
	fd = *(*int32)(unsafe.Add(a, uint32(cd)))
	if fd != 0 {
		goto b
	}
	aZ = cd
	goto e
ap:
	cx = 100
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cx
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cy
	*(*int64)(unsafe.Add(a, uint32(c))) = cy
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cx
	goto aq
ar:
	ce = 0
	a7 = 0
	fg = m.G1
	if fg == 2 {
		goto br
	}
	as = c
	cf = ce
	cz = a7
	a8 = a7
	cA = a7
bs:
	fn = m.G1
	if fn == 2 {
		goto bt
	}
	a0 = ce
bu:
	fu = m.G1
	if fu == 0 {
		goto bv
	}
	a1 = as
	J = cf
	N = cz
	ax = cA
bw:
	fx = m.G1
	ch = 0
	if base.B2i32(fx == ch)|base.B2i32(a0 == ch) != 0 {
		goto bx
	}
	ay = a8
by:
	fz = m.G1
	if fz == 0 {
		goto bz
	}
	bb = N
	cG = ax
bA:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(a0 == 1) != 0 {
		goto bB
	}
bC:
	fD = m.G1
	if fD == 0 {
		goto bD
	}
j:
	fN = m.G1
	if fN == 1 {
		l = aZ
		n = ca
		o = cb
		p = aY
		q = cc
		r = 6
		goto a
	}
	goto as
br:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 32
	fk = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(I)))
	fm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gb = *(*int64)(unsafe.Add(a, uint32(I)+8))
	gc = *(*int64)(unsafe.Add(a, uint32(I)+16))
	gd = *(*int64)(unsafe.Add(a, uint32(I)+24))
	as = fl
	cf = fm
	cz = gb
	a8 = gd
	cA = gc
	goto bs
k:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = cj
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cH
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = cJ
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = cI
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 32
	goto j
bt:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	a0 = ft
	goto bu
bv:
	fv = m.G0
	k = fv - 48
	m.G0 = k
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = cg
	ge = *(*int64)(unsafe.Add(a, uint32(as)))
	aw = 0
	m.StepsLeft = b - 1
	Fn9846(m, k+16, ge, aw, 1000000000, aw)
	a = m.M
	b = m.StepsLeft
	gf = *(*int64)(unsafe.Add(a, uint32(as)+8))
	m.StepsLeft = b - 1
	Fn9846(m, k, gf, aw, 1000, aw)
	a = m.M
	b = m.StepsLeft
	gg = *(*int64)(unsafe.Add(a, uint32(k)))
	gh = *(*int64)(unsafe.Add(a, uint32(k)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	a1 = fw
	J = k
	N = gh
	ax = gg
	goto bw
bx:
	m.StepsLeft = b - 1
	gi = Fn8022(m)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		cH = N
		cI = a8
		cJ = ax
		cj = 0
		goto k
	}
	ay = gi
	goto by
bz:
	a9 = N + ax
	if uint64(a9) < uint64(N) {
		goto bE
	}
	cB = a9
bF:
	cC = ay + cB
	ba = -1
	if uint64(cC) < uint64(ay) {
		goto bG
	}
	cD = cC
bH:
	gj = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if gj != 0 {
		goto bI
	}
	cE = cD
bJ:
	gk = *(*int64)(unsafe.Add(a, uint32(J)+24))
	if gk != 0 {
		goto bK
	}
	cF = cE
bL:
	bb = cF
	cG = a9
	goto bA
bE:
	cB = -1
	goto bF
bG:
	cD = ba
	goto bH
bI:
	cE = ba
	goto bJ
bK:
	cF = ba
	goto bL
bB:
	m.StepsLeft = b - 1
	fB = Fn8055(m, a1, bb, 2)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fC = m.G1
	if fC == ci {
		cH = bb
		cI = ay
		cJ = cG
		cj = ci
		goto k
	}
	goto bC
bD:
	m.G0 = J + 48
	goto j
at:
	fP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fP == 0 {
		goto e
	}
	goto b
au:
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(t+8))) = uint8(fR)
	m.G0 = c + 48
	m.StepsLeft = b
	return 2
}
func Fn6719(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cG, cH, cI, cJ, cK, t, cL, cM, cN, cO, cP, cQ, cR, c, ao int32
	var ba, ap, aq, v, h, cS, i, cT, cU, cV, cW, cX, cY, cZ, f, c0 int32
	var bb, ar, c1, c2, c3, c4, c5, L, c6, c7, c8, c9, as, at, N, bc int32
	var da, db, dc, dd, de, df, dg, bd, dh, di, z, au, av, dj, be, aw int32
	var dk, dl, bf, dm, dn, do, dp, dq, dr, ds, O, dt, du, dv, bg, dw int32
	var bh, dx, bi, bj, A, B, j, dy, bk, dz, ax, dA, dB, dC, dD, dE int32
	var P, dF, dG, dH, dI, ay, az, Q, bl, dJ, dK, dL, dM, dN, dO, dP int32
	var bm, dQ, dR, C, aA, aB, dS, bn, aC, dT, dU, bo, dV, dW, dX, dY int32
	var dZ, d0, d1, R, d2, d3, d4, bp, bq, d5, br, d6, S, d7, d8, bs int32
	var bt, bu, d9, aD, bv, bw, ea, T, aE, eb, bx, ec, ed, ee, ef, eg int32
	var eh, ei, w, ej, ek, el, em, en, eo, ep, by, eq, er, bz, U, es int32
	var bA, et, eu, bB, bC, aF, ev, bD, ew, ex, ey, ez, eA, eB, bE, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, bF, eL, bG, bH, eM, aG, eN, eO int32
	var bI, V, D, E, eP, aH, aI, eQ, eR, eS, bJ, bK, aJ, eT, bL, W int32
	var d, eU, bM, aK, X, eV, bN, g, bO, bP, bQ, bR, eW, aL, bS, aM int32
	var aN, eX, x, F, Y, aO, aP, eY, aQ, Z, bT, aR, aa, ab, eZ, e0 int32
	var e1, ac, ad, ae, e2, bU, bV, bW, bX, bY, bZ, b0, e3, b1, b2, G int32
	var af, ag, e4, e5, b3, b4, H, I, b5, b6, e6, aS, e7, e8, e9, fa int32
	var fb, ah, fc, fd, fe, ff, aT, aU, ai, b7, fg, fh, fi, fj, fk, fl int32
	var fm, b8, fn, fo, J, aV, aW, fp, b9, aX, fq, fr, ca, fs, ft, fu int32
	var fv, fw, fx, fy, aj, fz, fA, fB, cb, fC, cc, fD, ak, fE, fF, cd int32
	var ce, fG, cf, fH, fI, cg, ch, fJ, fK, aY, al, fL, fM, e, fN, aZ int32
	var fO, fP, fQ, fR, fS, fT, fU, ci, fV, fW, fX, fY, fZ, f0, f1, a0 int32
	var f2, cj, am, ck, f3, a1, cl, a2, f4, cm, y, cn, f5, a3, co, f6 int32
	var f7, K, cp, cq, cr, f8, cs, a4, f9, ct, cu, ga, gb, a5, gc, cv int32
	var gd, ge, cw, cx, gf, gg, gh, gi, gj, cy, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, a6, gu, gv, gw, gx, a7, gy, a8, cz, an, cA, gz, cB int32
	var cC, gA, gB, gC, cD, gD, a9, cE, gE, gF, k, l, n, o, p, q int32
	var r, gG, gH, gI, gJ, gK, gL, u, gM, gN, gO int32
	var cF int64
	s = 0
	cG = m.G1
	if cG == 2 {
		goto m
	}
	c = l0
	ao = s
	ba = s
	ap = s
	aq = s
	v = s
	h = s
n:
	cS = m.G1
	if cS != 0 {
		goto o
	}
	i = c + 36
p:
	cT = m.G1
	if cT == 2 {
		goto q
	}
	f = s
r:
	c0 = m.G1
	bb = 0
	if base.B2i32(c0 == bb)|base.B2i32(f == bb) != 0 {
		goto s
	}
	bh = ao
t:
	dx = m.G1
	if dx == 0 {
		goto u
	}
	A = bh
	B = ap
	j = aq
v:
	dy = m.G1
	if B != 0 {
		goto w
	}
	bk = 1
x:
	if bk != 0 {
		goto y
	}
	bt = A
	bu = B
z:
	d9 = m.G1
	if d9 == 0 {
		goto A
	}
	T = bt
	aE = bu
B:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	eI = m.G1
	if eI == 0 {
		goto E
	}
	V = T
	D = i
	E = aE
F:
	eP = m.G1
	if eP == 0 {
		goto G
	}
	aI = V
H:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
J:
	eS = m.G1
	if eS == 0 {
		goto K
	}
	bK = aI
L:
	aJ = bK
b:
	eT = m.G1
	if eT == 0 {
		goto M
	}
	W = aJ
	d = v
N:
	eU = m.G1
	if eU == 0 {
		goto O
	}
	aK = W
	X = D
P:
	eV = m.G1
	if X != 0 {
		goto Q
	}
	bN = 1
R:
	if bN != 0 {
		goto S
	}
	bW = aK
	bX = X
	bY = E
	bZ = j
	b0 = h
T:
	e3 = m.G1
	if e3 == 0 {
		goto U
	}
V:
	b1 = bW
	b2 = bX
	G = bY
	af = bZ
	ag = b0
W:
	e4 = m.G1
	e5 = m.G1
	if e5 != 0 {
		goto X
	}
	b3 = c + 84
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	H = b4
	I = b3
	b5 = base.B2i32(b4 == 0)
Y:
	if b5 != 0 {
		goto Z
	}
	b6 = 1
aa:
	if b6 != 0 {
		goto ab
	}
	ce = H
ac:
	fG = m.G1
	if fG == 0 {
		goto ad
	}
	aY = ce
	al = I
ae:
	fL = m.G1
	if fL == 0 {
		goto af
	}
	e = aY
ag:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	gr = m.G1
	if gr == 0 {
		goto aj
	}
	a6 = e
ak:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
am:
	gw = m.G1
	if gw == 0 {
		goto c
	}
an:
	gx = m.G1
	if gx == 0 {
		goto ao
	}
c:
	gC = m.G1
	if gC == 0 {
		goto ap
	}
aq:
	m.StepsLeft = b
	return
m:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 28
	cK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cL
	ao = cR
	ba = cM
	ap = cN
	aq = cO
	v = cP
	h = cQ
	goto n
a:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = r
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 28
	m.StepsLeft = b
	return
o:
	i = ba
	goto p
q:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	f = cZ
	goto r
s:
	ar = 0
	c1 = m.G1
	if c1 == 2 {
		goto ar
	}
	as = i
	at = 3727
	N = ar
	bc = ar
as:
	da = m.G1
	if da == 2 {
		goto at
	}
	bd = ar
au:
	dh = m.G1
	if dh == 0 {
		goto av
	}
	au = at
	av = bc
aw:
	dj = m.G1
	be = 0
	if base.B2i32(dj == be)|base.B2i32(bd == be) != 0 {
		goto ax
	}
	bf = N
ay:
	dm = m.G1
	if dm == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dw = m.G1
	if dw == 1 {
		k = ao
		l = i
		n = ap
		o = aq
		p = v
		q = h
		r = 0
		goto a
	}
	bh = bg
	goto t
ar:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 16
	c5 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(L)))
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	as = c6
	at = c7
	N = c8
	bc = c9
	goto as
aA:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aw
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(O))) = as
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = av
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 16
	bg = 0
	goto d
at:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bd = dg
	goto au
av:
	di = m.G0
	z = di - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = at
	au = z + 8
	av = z
	goto aw
ax:
	aw = 0
	m.StepsLeft = b - 1
	dk = Fn7448(m, as, 4135, aw, au, aw)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aA
	}
	bf = dk
	goto ay
az:
	m.G0 = av + 16
	bg = bf
	goto d
u:
	bi = c + 288
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	A = bi
	B = base.B2i32(bj == 0)
	j = bj
	goto v
w:
	bk = dy
	goto x
y:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 1) != 0 {
		goto aB
	}
	br = B
aC:
	d6 = m.G1
	if d6 == 0 {
		goto aD
	}
	bs = A
aE:
	bt = bs
	bu = br
	goto z
aB:
	ax = 0
	dA = m.G1
	if dA == 2 {
		goto aF
	}
	ay = j
	az = 3726
	Q = ax
	bl = ax
aG:
	dJ = m.G1
	if dJ == 2 {
		goto aH
	}
	bm = ax
aI:
	dQ = m.G1
	if dQ == 0 {
		goto aJ
	}
	aA = az
	aB = bl
aK:
	dS = m.G1
	bn = 0
	if base.B2i32(dS == bn)|base.B2i32(bm == bn) != 0 {
		goto aL
	}
	bo = Q
aM:
	dV = m.G1
	if dV == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bq = 1
	d5 = m.G1
	if d5 == bq {
		k = A
		l = i
		n = B
		o = j
		p = v
		q = h
		r = bq
		goto a
	}
	br = bp
	goto aC
aF:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 16
	dE = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(P)))
	dG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ay = dF
	az = dG
	Q = dH
	bl = dI
	goto aG
aO:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aC
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ay
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aB
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	bp = 0
	goto e
aH:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bm = dP
	goto aI
aJ:
	dR = m.G0
	C = dR - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = az
	aA = C + 8
	aB = C
	goto aK
aL:
	aC = 0
	m.StepsLeft = b - 1
	dT = Fn7448(m, ay, 4135, aC, aA, aC)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto aO
	}
	bo = dT
	goto aM
aN:
	m.G0 = aB + 16
	bp = bo
	goto e
aD:
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	d7 = *(*int32)(unsafe.Add(a, uint32(S+20)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if !(5 <= uint32(d8)) {
	}
	m.StepsLeft = b - 1
	Fn4584(m, d7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, S)
	a = m.M
	b = m.StepsLeft
	bs = S
	goto aE
A:
	aD = *(*int32)(unsafe.Add(a, uint32(c+292)))
	bv = 0
	bw = base.B2i32(aD == bv)
	if bw == bv {
		goto aP
	}
aQ:
	T = c + 16
	aE = bw
	goto B
aP:
	ea = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	m.StepsLeft = b - 1
	Fn4510(m, ea)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4510(m, aD)
	a = m.M
	b = m.StepsLeft
	goto aQ
C:
	bx = 0
	ec = m.G1
	if ec == 2 {
		goto aR
	}
	w = T
aS:
	ej = m.G1
	if ej == 2 {
		goto aT
	}
	by = bx
aU:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto aV
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if bz != 0 {
		goto aW
	}
aX:
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(w+16))) = uint8(et)
	eu = *(*int32)(unsafe.Add(a, uint32(w+8)))
	bB = eu
aY:
	if bB != 0 {
		goto aZ
	}
	bC = 1
a0:
	aF = 0
	ev = m.G1
	if base.B2i32(ev == aF)|base.B2i32(by == aF) != 0 {
		goto a1
	}
	bD = aF
a2:
	if bD != 0 {
		goto a3
	}
f:
	eH = m.G1
	if eH == 1 {
		k = T
		l = i
		n = aE
		o = j
		p = v
		q = h
		r = 2
		goto a
	}
	goto D
aR:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	w = ei
	goto aS
a4:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + bE
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = w
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + bE
	goto f
aT:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	by = ep
	goto aU
aV:
	bB = bx
	goto aY
aW:
	U = bz
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = es | 2
	bA = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if bA != 0 {
		U = bA
		goto a5
	}
	goto aX
aZ:
	bC = eq
	goto a0
a1:
	bD = bC
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn9064(m, w)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto a4
	}
	goto f
E:
	eJ = *(*int32)(unsafe.Add(a, uint32(i+20)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if !(5 <= uint32(eK)) {
	}
	m.StepsLeft = b - 1
	Fn4584(m, eJ)
	a = m.M
	b = m.StepsLeft
	bF = c + 324
	eL = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = 0
	bH = base.B2i32(eL == bG)
	if bH == bG {
		goto a6
	}
a7:
	bI = *(*int32)(unsafe.Add(a, uint32(c+328)))
	V = base.B2i32(bI == 0)
	D = bI
	E = bH
	goto F
a6:
	eM = m.G0
	aG = eM - 16
	m.G0 = aG
	eN = *(*int32)(unsafe.Add(a, _consts[54]))
	if eN == 0 {
		goto a8
	}
a9:
	m.G0 = aG + 16
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	goto a7
a8:
	eO = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = eO
	goto a9
G:
	if V != 0 {
		aJ = V
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+321))))
	if aH != 0 {
		aJ = aH
		goto b
	}
	aI = aH
	goto H
I:
	m.StepsLeft = b - 1
	Fn4530(m, D)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		k = aI
		l = D
		n = E
		o = j
		p = v
		q = h
		r = 3
		goto a
	}
	goto J
K:
	bJ = c + 328
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = bJ
	goto L
M:
	bL = *(*int32)(unsafe.Add(a, uint32(c+68)))
	W = base.B2i32(bL == 0)
	d = bL
	goto N
O:
	if W != 0 {
		b1 = W
		b2 = D
		G = E
		af = j
		ag = h
		goto W
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = bM
	X = base.B2i32(d == bM)
	goto P
Q:
	bN = eV
	goto R
S:
	g = aK
	bO = X
	bP = E
	bQ = j
	bR = h
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = m.G1
	if eW == 0 {
		goto bb
	}
	x = g
	F = bO
	Y = bP
	aO = bQ
	aP = bR
bc:
	eY = m.G1
	if eY == 0 {
		goto bd
	}
	aR = Y
	aa = aO
	ab = aP
be:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(f == 4) != 0 {
		goto bf
	}
bg:
	e1 = m.G1
	if e1 == 0 {
		goto bh
	}
bi:
	ac = aR
	ad = aa
	ae = ab
g:
	e2 = m.G1
	if e2 == 0 {
		goto bj
	}
	bV = F
bk:
	bW = x
	bX = bV
	bY = ac
	bZ = ad
	b0 = ae
	goto T
bb:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	bS = 4
	aM = g + bS
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL+bS))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM))) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = g
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	x = aL
	F = g
	Y = base.B2i32(eX != 1)
	aO = aM
	aP = aN
	goto bc
bd:
	if Y != 0 {
		ac = Y
		ad = aO
		ae = aP
		goto g
	}
	aQ = F - 4
	Z = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bT = base.B2i32(Z == 0)
	if Z == 0 {
		ac = bT
		ad = aQ
		ae = Z
		goto g
	}
	aR = bT
	aa = aQ
	ab = Z
	goto be
bf:
	m.StepsLeft = b - 1
	Fn6597(m, ab)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		k = x
		l = F
		n = aR
		o = aa
		p = d
		q = ab
		r = 4
		goto a
	}
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn4584(m, F-12)
	a = m.M
	b = m.StepsLeft
	bU = base.B2i32(x != d)
	if x != d {
		g = x
		bO = bU
		bP = ac
		bQ = ad
		bR = ae
		goto ba
	}
	bV = bU
	goto bk
U:
	m.StepsLeft = b - 1
	Fn4584(m, d)
	a = m.M
	b = m.StepsLeft
	goto V
X:
	H = b1
	I = b2
	b5 = G
	goto Y
Z:
	b6 = e4
	goto aa
ab:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 5) != 0 {
		goto bl
	}
	cc = H
bm:
	fD = m.G1
	if fD == 0 {
		goto bn
	}
	cd = cc
bo:
	ce = cd
	goto ac
bl:
	aS = 0
	e7 = m.G1
	if e7 == 2 {
		goto bp
	}
	aT = H
	aU = 3728
	ai = aS
	b7 = aS
bq:
	fg = m.G1
	if fg == 2 {
		goto br
	}
	b8 = aS
bs:
	fn = m.G1
	if fn == 0 {
		goto bt
	}
	aV = aU
	aW = b7
bu:
	fp = m.G1
	b9 = 0
	if base.B2i32(fp == b9)|base.B2i32(b8 == b9) != 0 {
		goto bv
	}
	ca = ai
bw:
	fs = m.G1
	if fs == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fC = m.G1
	if fC == 1 {
		k = H
		l = I
		n = G
		o = af
		p = d
		q = ag
		r = 5
		goto a
	}
	cc = cb
	goto bm
bp:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 16
	fb = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(ah)))
	fd = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aT = fc
	aU = fd
	ai = fe
	b7 = ff
	goto bq
by:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = aX
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aW
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 16
	cb = 0
	goto h
br:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	b8 = fm
	goto bs
bt:
	fo = m.G0
	J = fo - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aU
	aV = J + 8
	aW = J
	goto bu
bv:
	aX = 0
	m.StepsLeft = b - 1
	fq = Fn7448(m, aT, 4135, aX, aV, aX)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto by
	}
	ca = fq
	goto bw
bx:
	m.G0 = aW + 16
	cb = ca
	goto h
bn:
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	fE = *(*int32)(unsafe.Add(a, uint32(ak+20)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if !(5 <= uint32(fF)) {
	}
	m.StepsLeft = b - 1
	Fn4584(m, fE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	cd = ak
	goto bo
ad:
	cf = c + 276
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if fH == 1 {
		goto bz
	}
bA:
	fJ = *(*int32)(unsafe.Add(a, _consts[60]))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(c+321))))
	aY = fK
	al = fJ
	goto ae
bz:
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(fI)
	cg = *(*int32)(unsafe.Add(a, uint32(c+272)))
	ch = *(*int32)(unsafe.Add(a, uint32(c+268)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	*(*int32)(unsafe.Add(a, uint32(ch+4))) = cg
	goto bA
af:
	if aY != 0 {
		goto an
	}
	fM = *(*int32)(unsafe.Add(a, uint32(al+32)))
	e = fM
	goto ag
ah:
	aZ = 0
	fO = m.G1
	if fO == 2 {
		goto bB
	}
	ci = aZ
bC:
	fV = m.G1
	if fV == 2 {
		goto bD
	}
	a0 = aZ
bE:
	f2 = m.G1
	if f2 == 0 {
		goto bF
	}
	am = ci
	ck = aZ
bG:
	f3 = m.G1
	if f3 == 0 {
		goto bH
	}
	a4 = am
bI:
	f9 = m.G1
	ct = 0
	if base.B2i32(f9 == ct)|base.B2i32(a0 == ct) != 0 {
		goto bJ
	}
bK:
	gb = m.G1
	if gb == 0 {
		goto bL
	}
	a5 = a4
bM:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(a0 == 1) != 0 {
		goto bN
	}
bO:
	ge = m.G1
	if ge == 0 {
		goto bP
	}
i:
	gq = m.G1
	if gq == 1 {
		k = e
		l = al
		n = G
		o = af
		p = d
		q = ag
		r = 6
		goto a
	}
	goto ai
bB:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ci = fU
	goto bC
j:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = cx
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + cy
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = cw
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + cy
	goto i
bD:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	a0 = f1
	goto bE
bF:
	cj = *(*int32)(unsafe.Add(a, uint32(c+132)))
	am = cj
	ck = base.B2i32(cj == 0)
	goto bG
bH:
	if ck == 0 {
		goto bQ
	}
bR:
	goto i
bS:
	a4 = y
	goto bI
bQ:
	a1 = *(*int32)(unsafe.Add(a, uint32(e+136)))
	cl = *(*int32)(unsafe.Add(a, uint32(e+132)))
	a2 = cl + am
	if uint32(a2) <= uint32(a1) {
		goto bT
	}
	if a1 != 0 {
		goto bU
	}
	cm = 64
bV:
	y = cm
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) < uint32(a2) {
		y = y << 1
		goto bW
	}
	cn = e + 128
	f5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.StepsLeft = b - 1
	a3 = Fn9836(m, f5, y<<2)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(e+136))) = y
	*(*int32)(unsafe.Add(a, uint32(cn))) = a3
	co = 132
	f6 = *(*int32)(unsafe.Add(a, uint32(c+co)))
	f7 = *(*int32)(unsafe.Add(a, uint32(e+co)))
	K = f6
	cp = a3
	cq = f7
bX:
	if 1073741824 <= uint32(K) {
		a5 = K
		goto bM
	}
	if K == 0 {
		goto k
	}
	cr = K << 2
	if cr == 0 {
		goto k
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c+128)))
	base.MemoryCopy(m, cq<<2+cp, f8, cr)
k:
	cs = 132
	*(*int32)(unsafe.Add(a, uint32(e+cs))) = a2
	*(*int32)(unsafe.Add(a, uint32(c+cs))) = 0
	goto bR
bT:
	f4 = *(*int32)(unsafe.Add(a, uint32(e+128)))
	K = am
	cp = f4
	cq = cl
	goto bX
bU:
	cm = a1
	goto bV
bJ:
	cu = 0
	m.StepsLeft = b - 1
	Fn3982(m, 16778861, cu)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		cw = a4
		cx = cu
		goto j
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.StepsLeft = b - 1
	Fn4515(m, 4, a5)
	a = m.M
	b = m.StepsLeft
	cv = 1
	gd = m.G1
	if gd == cv {
		cw = a5
		cx = cv
		goto j
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	gs = *(*int32)(unsafe.Add(a, _consts[60]))
	gt = *(*int32)(unsafe.Add(a, uint32(gs+32)))
	a6 = gt
	goto ak
al:
	m.StepsLeft = b - 1
	Fn6593(m, a6, c)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		k = a6
		l = al
		n = G
		o = af
		p = d
		q = ag
		r = 7
		goto a
	}
	goto am
ao:
	a7 = *(*int32)(unsafe.Add(a, _consts[60]))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(c+152))))
	if gy == 1 {
		goto bY
	}
bZ:
	goto c
bY:
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+600)))
	if a8 == 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a7+596)))
	an = cz
	cA = a8
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = *(*int32)(unsafe.Add(a, uint32(an)))
	if c != gz {
		goto b1
	}
	cC = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(a7+600))) = cC
	gA = *(*int32)(unsafe.Add(a, uint32(cz+cC<<2)))
	*(*int32)(unsafe.Add(a, uint32(an))) = gA
l:
	gB = 0
	*(*uint8)(unsafe.Add(a, uint32(c+152))) = uint8(gB)
	goto bZ
b1:
	cB = cA - 1
	if cB != 0 {
		an = an + 4
		cA = cB
		goto b0
	}
	goto l
ap:
	cD = c + 128
	gD = *(*int32)(unsafe.Add(a, uint32(cD)))
	m.StepsLeft = b - 1
	Fn9834(m, gD)
	a = m.M
	b = m.StepsLeft
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(c+136))) = a9
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(cD))) = cF
	cE = c + 140
	gE = *(*int32)(unsafe.Add(a, uint32(cE)))
	m.StepsLeft = b - 1
	Fn9834(m, gE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+148))) = a9
	*(*int64)(unsafe.Add(a, uint32(cE))) = cF
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(c+321))))
	if gF == a9 {
		goto b2
	}
b3:
	goto aq
b2:
	m.StepsLeft = b - 1
	Fn4584(m, c)
	a = m.M
	b = m.StepsLeft
	goto b3
}
func Fn6898(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, b1, b2, b3, b4, b5, u, b6, b7, b8, b9, ca, e, s, aq, aQ int32
	var o, cb, cc, cd, ce, cf, cg, ch, f, ci, cj, G, ck, aR, cl, cm int32
	var cn, co, cp, aS, cq, cr, H, ar, cs, ct, cu, cv, cw, cx, cy, cz int32
	var aT, cA, cB, aU, cC, cD, cE, cF, cG, cH, cI, aV, cJ, cK, cL, aW int32
	var cM, d, cN, cO, I, cP, cQ, cR, cS, cT, cU, aX, cV, cW, J, as int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, aY, c5, c6, aZ, c7, c8, c9, da int32
	var db, dc, dd, a0, de, df, dg, a1, a2, dh, c, di, K, dj, dk, a3 int32
	var a4, dl, dm, L, dn, do, dp, N, dq, dr, a5, a6, a7, at, ds, O int32
	var dt, du, a8, a9, au, q, dv, dw, P, dx, dy, dz, Q, dA, dB, av int32
	var ba, aw, dC, ax, bb, v, dD, dE, bc, bd, R, dF, ay, az, be, dG int32
	var aA, bf, bg, dH, bh, bi, bj, aB, aC, bk, dI, bl, w, t, S, T int32
	var dJ, dK, U, dL, dM, dN, bm, aD, V, W, dO, dP, X, dQ, dR, dS int32
	var aE, Y, Z, dT, dU, aa, dV, dW, dX, bn, aF, ab, ac, dY, dZ, ad int32
	var d0, d1, d2, ae, af, ag, d3, bo, d4, d5, d6, d7, d8, d9, ea, bp int32
	var eb, ec, ed, ee, ef, eg, eh, bq, ei, ej, aG, ek, br, bs, el, em int32
	var en, eo, ep, eq, er, bt, es, et, eu, ev, ew, ex, ey, x, y, z int32
	var ez, bu, eA, eB, eC, eD, eE, bv, eF, eG, A, bw, eH, eI, eJ, eK int32
	var eL, eM, eN, aH, eO, ah, eP, bx, by, bz, bA, bB, aI, ai, eQ, bC int32
	var eR, eS, aJ, eT, aj, bD, eU, eV, bE, eW, bF, eX, bG, bH, bI, eY int32
	var eZ, e0, e1, e2, e3, bJ, e4, e5, e6, ak, e7, aK, e8, bK, e9, fa int32
	var fb, fc, fd, bL, fe, ff, B, bM, fg, fh, fi, fj, fk, fl, fm, aL int32
	var fn, al, fo, bN, bO, bP, bQ, bR, aM, am, fp, bS, fq, fr, aN, fs int32
	var an, bT, ft, fu, bU, fv, bV, fw, bW, bX, bY, fx, fy, fz, fA, fB int32
	var fC, bZ, fD, fE, fF, ao, fG, b0, g, p, aO, r, C, fH, D, fI int32
	var fJ, fK, fL, ap, fM, fN, fO, fP, aP, fQ, fR, fS, fT, fU, h, i int32
	var j, k, l, n, fV, fW, fX, fY, fZ, f0, E, f1, f2, f3 int32
	F = 0
	b1 = m.G1
	if b1 == 2 {
		goto w
	}
	e = l0
	s = l1
	aq = F
	aQ = F
	o = F
x:
	cb = m.G1
	if cb == 2 {
		goto y
	}
	f = F
z:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	G = aQ
B:
	ck = m.G1
	aR = 0
	if base.B2i32(ck == aR)|base.B2i32(f == aR) != 0 {
		goto C
	}
	d = G
D:
	cN = m.G1
	if cN == 0 {
		goto E
	}
	I = aq
F:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
	c = s
H:
	di = m.G1
	if di != 0 {
		goto I
	}
	K = d & 1
J:
	dj = m.G1
	if dj == 0 {
		goto K
	}
	L = K
L:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	N = L
N:
	dq = m.G1
	if dq == 0 {
		goto O
	}
	a7 = N
P:
	at = a7
i:
	ds = m.G1
	if ds != 0 {
		goto Q
	}
	O = c & 1
R:
	dt = m.G1
	if dt == 0 {
		goto S
	}
	au = O
	q = o
T:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	P = au
V:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 3) != 0 {
		goto W
	}
	Q = P
X:
	dA = m.G1
	if dA == 0 {
		goto Y
	}
	ba = Q
Z:
	aw = ba
aa:
	dC = m.G1
	if dC == 0 {
		goto ab
	}
	bb = aw
	v = q
ac:
	dD = m.G1
	if dD == 0 {
		goto ad
	}
	bd = bb
	R = v
ae:
	dF = m.G1
	if dF == 0 {
		goto af
	}
	S = bd
	T = R
j:
	dJ = m.G1
	if dJ == 0 {
		goto ag
	}
	U = e
ah:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 4) != 0 {
		goto ai
	}
	bm = U
aj:
	aD = bm
	V = S
	W = T
k:
	dO = m.G1
	if dO == 0 {
		goto ak
	}
	X = aD
al:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 5) != 0 {
		goto am
	}
an:
	dS = m.G1
	if dS == 0 {
		goto ao
	}
	aE = X
	Y = V
	Z = W
l:
	dT = m.G1
	if dT == 0 {
		goto ap
	}
	aa = aE
aq:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 6) != 0 {
		goto ar
	}
	bn = aa
as:
	aF = bn
	ab = Y
	ac = Z
m:
	dY = m.G1
	if dY == 0 {
		goto at
	}
	ad = aF
au:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 7) != 0 {
		goto av
	}
aw:
	d2 = m.G1
	if d2 == 0 {
		goto ax
	}
	ae = ad
	af = ab
	ag = ac
n:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 8) != 0 {
		goto ay
	}
az:
	ey = m.G1
	if ey == 0 {
		goto aA
	}
	x = ae
	y = af
	z = ag
o:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 9) != 0 {
		goto aB
	}
	aK = d
aC:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(f == 10) != 0 {
		goto aD
	}
	b0 = c
aE:
	g = x
	p = b0
	aO = y
	r = aK
	C = z
p:
	fH = m.G1
	if fH == 0 {
		goto aF
	}
	D = aO
aG:
	fI = m.G1
	if fI == 0 {
		goto aH
	}
aI:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 11) != 0 {
		goto aJ
	}
f:
	fL = m.G1
	if fL == 0 {
		goto aK
	}
	ap = r
aL:
	fM = m.G1
	if fM == 0 {
		goto aM
	}
aN:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 12) != 0 {
		goto aO
	}
g:
	fP = m.G1
	if fP != 0 {
		goto aP
	}
	aP = base.B2i32(g == 0)
aQ:
	fQ = m.G1
	if fQ == 0 {
		goto aR
	}
aS:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 13) != 0 {
		goto aT
	}
c:
	fU = m.G1
	if fU == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = b6
	s = ca
	aq = b7
	aQ = b8
	o = b9
	goto x
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = n
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	m.StepsLeft = b
	return 0
y:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	f = ch
	goto z
A:
	cj = *(*int32)(unsafe.Add(a, _consts[85]))
	G = cj
	goto B
C:
	cl = m.G1
	if cl == 2 {
		goto aV
	}
	H = s
	ar = G
aW:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto aX
	}
	aT = 0
aY:
	if base.B2i32(cs == 0)|base.B2i32(aT == 0) != 0 {
		goto aZ
	}
	aU = H
a0:
	cC = m.G1
	if cC == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cM = m.G1
	if cM == 1 {
		h = e
		i = s
		j = aq
		k = G
		l = o
		n = 0
		goto a
	}
	d = aW
	goto D
aV:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aS)))
	cr = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	H = cq
	ar = cr
	goto aW
a2:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = H
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ar
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	aW = 0
	goto q
aX:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aT = cz
	goto aY
aZ:
	m.StepsLeft = b - 1
	cA = Fn8454(m, H, ar, 2)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto a2
	}
	aU = cA
	goto a0
a1:
	aW = aU
	goto q
E:
	cO = *(*int32)(unsafe.Add(a, _consts[86]))
	I = cO
	goto F
G:
	cQ = m.G1
	if cQ == 2 {
		goto a3
	}
	J = s
	as = I
a4:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto a5
	}
	aY = 0
a6:
	if base.B2i32(cX == 0)|base.B2i32(aY == 0) != 0 {
		goto a7
	}
	aZ = J
a8:
	c7 = m.G1
	if c7 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a2 = 1
	dh = m.G1
	if dh == a2 {
		h = e
		i = s
		j = I
		k = d
		l = o
		n = a2
		goto a
	}
	c = a1
	goto H
a3:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aX)))
	cW = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	J = cV
	as = cW
	goto a4
ba:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = J
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = as
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	a1 = 0
	goto r
a5:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aY = c4
	goto a6
a7:
	m.StepsLeft = b - 1
	c5 = Fn8454(m, J, as, 2)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto ba
	}
	aZ = c5
	goto a8
a9:
	a1 = aZ
	goto r
I:
	K = I
	goto J
K:
	if K != 0 {
		at = K
		goto i
	}
	dk = base.B2i32(d == 0)
	if d == 0 {
		S = dk
		T = o
		goto j
	}
	a3 = d & 2
	if a3 != 0 {
		S = a3
		T = o
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	dl = base.B2i32(a4&31 == 10)
	if a4&31 == 10 {
		at = dl
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, _consts[87]))
	L = dm
	goto L
M:
	m.StepsLeft = b - 1
	do = Fn6044(m, d, L)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		h = e
		i = c
		j = L
		k = d
		l = o
		n = 2
		goto a
	}
	N = do
	goto N
O:
	dr = base.B2i32(N == 0)
	if N == 0 {
		aD = e
		V = dr
		W = o
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = base.B2i32(a5&31 != 10)
	if a5&31 != 10 {
		aD = e
		V = a6
		W = o
		goto k
	}
	a7 = a6
	goto P
Q:
	O = at
	goto R
S:
	if O != 0 {
		bb = O
		v = o
		goto ac
	}
	du = base.B2i32(c == 0)
	if c == 0 {
		aE = e
		Y = du
		Z = o
		goto l
	}
	a8 = c & 2
	if a8 != 0 {
		aE = e
		Y = a8
		Z = o
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	au = a9
	q = base.B2i32(a9&31 == 10)
	goto T
U:
	if q != 0 {
		aw = au
		goto aa
	}
	dw = *(*int32)(unsafe.Add(a, _consts[87]))
	P = dw
	goto V
W:
	m.StepsLeft = b - 1
	dy = Fn6044(m, c, P)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = e
		i = c
		j = P
		k = d
		l = q
		n = 3
		goto a
	}
	Q = dy
	goto X
Y:
	dB = base.B2i32(Q == 0)
	if Q == 0 {
		aF = e
		ab = dB
		ac = q
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&31 != 10 {
		aF = e
		ab = av
		ac = q
		goto m
	}
	ba = av
	goto Z
ab:
	ax = aw & 8192
	if ax != 0 {
		bd = ax
		R = q
		goto ae
	}
	x = e
	y = ax
	z = q
	goto o
ad:
	dE = base.B2i32(c < 0)
	if c < 0 {
		x = e
		y = dE
		z = v
		goto o
	}
	bc = base.B2i32(c != 1)
	if c != 1 {
		g = e
		p = c
		aO = bc
		r = d
		C = v
		goto p
	}
	ae = e
	af = bc
	ag = v
	goto n
af:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&16384 == 0 {
		goto bb
	}
	aA = 1
	bf = ay & 16744448
	if bf == 0 {
		w = aA
		goto b
	}
	bg = c + 12
	dH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dH == 0 {
		goto bc
	}
	t = 0
h:
	if t != 0 {
		ae = e
		af = t
		ag = R
		goto n
	}
	g = e
	p = c
	aO = t
	r = d
	C = R
	goto p
b:
	t = w
	goto h
s:
	w = 1
	goto b
t:
	aC = aB<<2 + bj - 4
	bk = aB
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dI != 0 {
		goto be
	}
	bl = bk - 1
	if bl != 0 {
		aC = aC - 4
		bk = bl
		goto bd
	}
	goto s
bc:
	if bf == 32768 {
		w = aA
		goto b
	}
	bi = int32(uint32(ay)>>15) & 511
	if bi == 0 {
		w = aA
		goto b
	}
	bj = bg
	aB = bi
	goto t
bf:
	bh = 1
	if az != bh {
		bj = be
		aB = az
		goto t
	}
	w = bh
	goto b
bb:
	az = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if az == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dG = *(*int32)(unsafe.Add(a, uint32(be)))
	if dG == 0 {
		goto bf
	}
	t = 0
	goto h
be:
	t = 0
	goto h
ag:
	dK = *(*int32)(unsafe.Add(a, _consts[87]))
	U = dK
	goto ah
ai:
	m.StepsLeft = b - 1
	dM = Fn6044(m, d, U)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		h = U
		i = c
		j = S
		k = d
		l = T
		n = 4
		goto a
	}
	bm = dM
	goto aj
ak:
	dP = *(*int32)(unsafe.Add(a, _consts[51]))
	X = dP
	goto al
am:
	m.StepsLeft = b - 1
	Fn3962(m, X, 16829066, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		h = X
		i = c
		j = V
		k = d
		l = W
		n = 5
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dU = *(*int32)(unsafe.Add(a, _consts[87]))
	aa = dU
	goto aq
ar:
	m.StepsLeft = b - 1
	dW = Fn6044(m, c, aa)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		h = aa
		i = c
		j = Y
		k = d
		l = Z
		n = 6
		goto a
	}
	bn = dW
	goto as
at:
	dZ = *(*int32)(unsafe.Add(a, _consts[51]))
	ad = dZ
	goto au
av:
	m.StepsLeft = b - 1
	Fn3962(m, ad, 16829066, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		h = ad
		i = c
		j = ab
		k = d
		l = ac
		n = 7
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bo = 0
	d4 = m.G1
	if d4 == 2 {
		goto bg
	}
	bp = bo
bh:
	eb = m.G1
	if eb == 2 {
		goto bi
	}
	bq = bo
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	aG = bp
bl:
	ek = m.G1
	br = 0
	if base.B2i32(ek == br)|base.B2i32(bq == br) != 0 {
		goto bm
	}
bn:
	em = m.G1
	if em == 0 {
		goto bo
	}
bp:
	ex = m.G1
	if ex == 1 {
		h = ae
		i = c
		j = af
		k = d
		l = ag
		n = 8
		goto a
	}
	goto az
bg:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bp = ea
	goto bh
bq:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bs
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + bt
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = aG
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + bt
	goto bp
bi:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bq = eh
	goto bj
bk:
	ej = *(*int32)(unsafe.Add(a, _consts[88]))
	aG = ej
	goto bl
bm:
	bs = 0
	m.StepsLeft = b - 1
	Fn3962(m, aG, 16949946, bs)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bq
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bu = 0
	eA = m.G1
	if eA == 2 {
		goto br
	}
	A = d
	bw = bu
bs:
	eH = m.G1
	if eH == 2 {
		goto bt
	}
	aH = bu
bu:
	eO = m.G1
	if eO != 0 {
		goto bv
	}
	ah = base.B2i32(A&1 == 0)
bw:
	eP = m.G1
	if eP == 0 {
		goto bx
	}
	aI = A
	ai = ah
by:
	eQ = m.G1
	bC = 0
	if base.B2i32(eQ == bC)|base.B2i32(aH == bC) != 0 {
		goto bz
	}
	aJ = aI
bA:
	eT = m.G1
	if eT == 0 {
		goto bB
	}
	aj = aJ
	bD = ai
bC:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aH == 1) != 0 {
		goto bD
	}
	bF = aj
bE:
	eX = m.G1
	if eX == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e7 = m.G1
	if e7 == 1 {
		h = x
		i = c
		j = y
		k = d
		l = z
		n = 9
		goto a
	}
	aK = ak
	goto aC
br:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 8
	eE = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bv)))
	eG = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	A = eF
	bw = eG
	goto bs
u:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bI
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bG
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bH
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 8
	ak = 0
	goto d
bt:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	aH = eN
	goto bu
bv:
	ah = bw
	goto bw
bx:
	if ah != 0 {
		aj = A
		bD = ah
		goto bC
	}
	bx = 0
	by = A >> 1
	bz = bx - by
	bA = base.B2i32(by == -1073741824)
	if bA != bx {
		aI = bA
		ai = bz
		goto by
	}
	bB = 1
	ak = bz<<(uint(bB)%32) | bB
	goto d
bz:
	m.StepsLeft = b - 1
	eR = Fn3238(m, ai)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		bG = aI
		bH = ai
		bI = 0
		goto u
	}
	aJ = eR
	goto bA
bB:
	ak = aJ
	goto d
bD:
	m.StepsLeft = b - 1
	eV = Fn3277(m, aj)
	a = m.M
	b = m.StepsLeft
	bE = 1
	eW = m.G1
	if eW == bE {
		bG = aj
		bH = bD
		bI = bE
		goto u
	}
	bF = eV
	goto bE
bF:
	ak = bF
	goto d
aD:
	bK = 0
	e9 = m.G1
	if e9 == 2 {
		goto bG
	}
	B = c
	bM = bK
bH:
	fg = m.G1
	if fg == 2 {
		goto bI
	}
	aL = bK
bJ:
	fn = m.G1
	if fn != 0 {
		goto bK
	}
	al = base.B2i32(B&1 == 0)
bL:
	fo = m.G1
	if fo == 0 {
		goto bM
	}
	aM = B
	am = al
bN:
	fp = m.G1
	bS = 0
	if base.B2i32(fp == bS)|base.B2i32(aL == bS) != 0 {
		goto bO
	}
	aN = aM
bP:
	fs = m.G1
	if fs == 0 {
		goto bQ
	}
	an = aN
	bT = am
bR:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aL == 1) != 0 {
		goto bS
	}
	bV = an
bT:
	fw = m.G1
	if fw == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fG = m.G1
	if fG == 1 {
		h = x
		i = c
		j = y
		k = aK
		l = z
		n = 10
		goto a
	}
	b0 = ao
	goto aE
bG:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 8
	fd = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(bL)))
	ff = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	B = fe
	bM = ff
	goto bH
v:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bY
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bW
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 8
	ao = 0
	goto e
bI:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aL = fm
	goto bJ
bK:
	al = bM
	goto bL
bM:
	if al != 0 {
		an = B
		bT = al
		goto bR
	}
	bN = 0
	bO = B >> 1
	bP = bN - bO
	bQ = base.B2i32(bO == -1073741824)
	if bQ != bN {
		aM = bQ
		am = bP
		goto bN
	}
	bR = 1
	ao = bP<<(uint(bR)%32) | bR
	goto e
bO:
	m.StepsLeft = b - 1
	fq = Fn3238(m, am)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		bW = aM
		bX = am
		bY = 0
		goto v
	}
	aN = fq
	goto bP
bQ:
	ao = aN
	goto e
bS:
	m.StepsLeft = b - 1
	fu = Fn3277(m, an)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fv = m.G1
	if fv == bU {
		bW = an
		bX = bT
		bY = bU
		goto v
	}
	bV = fu
	goto bT
bU:
	ao = bV
	goto e
aF:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = r
	D = base.B2i32(r == 0)
	goto aG
aH:
	if D != 0 {
		goto f
	}
	if r&3 != 0 {
		goto f
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4436(m, g, r)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		h = g
		i = p
		j = D
		k = r
		l = C
		n = 11
		goto a
	}
	goto f
aK:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = p
	ap = base.B2i32(p == 0)
	goto aL
aM:
	if ap != 0 {
		goto g
	}
	if p&3 != 0 {
		goto g
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4436(m, g, p)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = g
		i = p
		j = D
		k = ap
		l = C
		n = 12
		goto a
	}
	goto g
aP:
	aP = p
	goto aQ
aR:
	if aP != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if fR&8 != 0 {
		goto c
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn8400(m, g)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		h = g
		i = aP
		j = D
		k = ap
		l = C
		n = 13
		goto a
	}
	goto c
aU:
	m.StepsLeft = b
	return g
}
func Fn6948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b9, ca, cb, cc, cd, u, ce, cf, cg, ch, ci, cj, G, v, d int32
	var ah, aW, aX, ck, cl, cm, cn, co, cp, cq, h, cr, aY, c, H, cs int32
	var aZ, ct, a0, a1, I, cu, cv, cw, cx, cy, J, cz, cA, cB, cC, ai int32
	var a2, a3, a4, cD, cE, cF, cG, cH, cI, cJ, a5, cK, cL, aj, A, cM int32
	var j, cN, cO, cP, cQ, cR, cS, a6, cT, cU, ak, cV, a7, cW, al, cX int32
	var K, am, an, ao, cY, a8, a9, cZ, c0, c1, c2, c3, c4, c5, c6, L int32
	var c7, c8, c9, da, db, dc, N, dd, de, ba, df, O, bb, B, dg, ap int32
	var dh, di, bc, P, dj, aq, bd, dk, dl, ar, be, dm, dn, as, bf, do int32
	var dp, bg, Q, dq, at, au, av, aw, dr, ds, dt, du, dv, dw, dx, dy int32
	var R, dz, dA, dB, dC, dD, dE, dF, dG, bh, dH, dI, bi, dJ, dK, dL int32
	var dM, dN, dO, bj, dP, dQ, dR, dS, dT, bk, bl, dU, bm, e, ax, dV int32
	var bn, ay, i, dW, C, dX, bo, dY, dZ, d0, d1, d2, d3, d4, d5, S int32
	var d6, d7, d8, d9, ea, eb, ec, az, ed, bp, bq, ee, ef, w, eg, br int32
	var bs, eh, ei, bt, ej, bu, ek, bv, bw, el, em, en, eo, ep, bx, eq int32
	var er, es, et, eu, aA, ev, x, ew, ex, by, ey, ez, eA, bz, aB, eB int32
	var T, bA, aC, U, eC, bB, V, eD, eE, eF, eG, eH, W, eI, eJ, eK int32
	var eL, aD, bC, bD, bE, eM, eN, eO, eP, eQ, eR, eS, bF, eT, eU, aE int32
	var D, eV, k, eW, eX, eY, eZ, e0, e1, bG, e2, e3, aF, e4, bH, e5 int32
	var aG, e6, X, aH, aI, aJ, e7, bI, bJ, e8, e9, fa, fb, fc, fd, fe int32
	var ff, Y, fg, fh, fi, fj, fk, Z, E, fl, fm, fn, fo, fp, fq, l int32
	var fr, fs, ft, fu, fv, fw, fx, g, bK, bL, bM, bN, aa, bO, fy, fz int32
	var fA, fB, fC, fD, fE, ab, fF, fG, bP, bQ, bR, bS, fH, bT, fI, bU int32
	var bV, ac, y, aK, F, aL, fJ, bW, aM, fK, bX, fL, fM, ad, fN, bY int32
	var bZ, fO, fP, aN, n, ae, fQ, fR, b0, fS, aO, fT, aP, fU, af, fV int32
	var fW, fX, b1, ag, fY, b2, aQ, b3, aR, aS, aT, aU, fZ, f0, f1, f2 int32
	var f3, f4, o, f5, f6, f7, b4, f8, b5, aV, b6, f9, b7, ga, gb, b8 int32
	var gc, p, q, r, s, t, gd, ge, gf, gg, gh, gi, z, gj, gk, gl int32
	f = 0
	b9 = m.G1
	if b9 == 2 {
		goto t
	}
	G = l0
	v = l1
	d = l2
	ah = l3
	aW = f
	aX = f
u:
	ck = m.G1
	if ck == 2 {
		goto v
	}
	h = f
w:
	cr = m.G1
	if cr == 0 {
		goto x
	}
	c = aW
	H = aX
y:
	cs = m.G1
	if H != 0 {
		goto z
	}
	aZ = 1
A:
	if aZ != 0 {
		goto B
	}
C:
	dc = m.G1
	if dc != 0 {
		goto D
	}
	N = base.B2i32(c&255 == 14)
E:
	dd = m.G1
	if dd == 0 {
		goto F
	}
	aw = N
G:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	bm = c
I:
	e = bm
	ax = aw
g:
	dV = m.G1
	if dV == 0 {
		goto J
	}
	ay = v
	i = ax
K:
	dW = m.G1
	if dW == 0 {
		goto L
	}
	C = ay
M:
	dX = m.G1
	if C != 0 {
		goto N
	}
	bo = 1
O:
	if bo == 0 {
		Z = C
		E = d
		goto h
	}
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(h == 2) != 0 {
		goto P
	}
	x = C
Q:
	ew = m.G1
	ex = m.G1
	if ex != 0 {
		goto R
	}
	by = base.B2i32(x&1 == 0)
S:
	if ew|by != 0 {
		goto T
	}
	aB = x >> 1
U:
	eB = m.G1
	if eB == 0 {
		goto V
	}
	aC = aB
	U = d
W:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(h == 4) != 0 {
		goto X
	}
Y:
	fk = m.G1
	if fk == 0 {
		goto Z
	}
	Z = aC
	E = U
h:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(h == 5) != 0 {
		goto aa
	}
	b5 = Z
ab:
	aV = b5
	b6 = E
ac:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(h == 6) != 0 {
		goto ad
	}
	b8 = G
ae:
	gc = m.G1
	if gc == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 24
	cd = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	cf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = ce
	v = cj
	d = cf
	ah = cg
	aW = ch
	aX = ci
	goto u
a:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = t
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(z))) = G
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = s
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 24
	m.StepsLeft = b
	return 0
v:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	h = cq
	goto w
x:
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	c = aY
	H = base.B2i32(aY != 2)
	goto y
z:
	aZ = cs
	goto A
B:
	ct = m.G1
	a0 = 0
	if base.B2i32(ct == a0)|base.B2i32(h == a0) != 0 {
		goto ag
	}
ah:
	db = m.G1
	if db == 0 {
		goto ai
	}
	goto C
ag:
	a1 = 2
	I = 0
	cu = m.G1
	if cu == a1 {
		goto aj
	}
	ai = a1
	a2 = I
	a3 = I
	a4 = I
ak:
	cD = m.G1
	if cD == 2 {
		goto al
	}
	a5 = I
am:
	cK = m.G1
	if cK == 0 {
		goto an
	}
	am = a2
	an = a3
	ao = a4
ao:
	cY = m.G1
	a8 = 0
	if base.B2i32(cY == a8)|base.B2i32(a5 == a8) != 0 {
		goto ap
	}
aq:
	c0 = m.G1
	if c0 == 0 {
		goto ar
	}
i:
	da = m.G1
	if da == 1 {
		p = v
		q = d
		r = c
		s = H
		t = 0
		goto a
	}
	goto ah
aj:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	cA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ai = cz
	a2 = cA
	a3 = cC
	a4 = cB
	goto ak
as:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = an
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	goto i
al:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	a5 = cJ
	goto am
an:
	cL = m.G0
	aj = cL - 16
	m.G0 = aj
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = A
	cM = *(*int32)(unsafe.Add(a, uint32(A+8)))
	j = cM
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	if cN != 0 {
		goto au
	}
av:
	cP = *(*int32)(unsafe.Add(a, uint32(j+16)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ&2147418113 == 1717960705 {
		goto aw
	}
	a6 = j + 28
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	cU = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if uint32(a6) < uint32(cT+cU<<2) {
		j = a6
		goto at
	}
	K = 0
b:
	am = K
	an = A
	ao = aj
	goto ao
ax:
	ak = *(*int32)(unsafe.Add(a, uint32(j+16)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if cV&2 != 0 {
		K = ak
		goto b
	}
	a7 = ak
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(a7-4)))
	al = cW & -4
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cX&2 == 0 {
		a7 = al
		goto ay
	}
	K = al
	goto b
au:
	cO = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if cO != 0 {
		goto ax
	}
	goto av
aw:
	cR = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	K = cS
	goto b
ap:
	a9 = 1
	m.StepsLeft = b - 1
	Fn8622(m, an, am, a9, ai)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == a9 {
		goto as
	}
	goto aq
ar:
	m.G0 = ao + 16
	goto i
ai:
	m.StepsLeft = b
	return -1
D:
	N = H
	goto E
F:
	if N != 0 {
		bb = N
		goto j
	}
	de = base.B2i32(c == 0)
	if c == 0 {
		av = de
		goto k
	}
	ba = c & 3
	if ba != 0 {
		av = ba
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	O = df&31 - 5
	switch O {
	case 0:
		e = c
		ax = O
		goto g
	default:
		av = O
	case 15:
		bb = O
		goto j
	}
k:
	aw = av
	goto G
j:
	B = 0
	dg = m.G0
	ap = dg - 16
	if c == B {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if dh&31 != 20 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(c+16)))
	au = di
l:
	e = au
	ax = bb
	goto g
c:
	if 44799 < uint32(c) {
		goto az
	}
	bc = 8
aA:
	P = int32(uint32(c) >> (uint(bc) % 32))
	if P == 0 {
		at = B
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(dj) <= uint32(P) {
		at = B
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aq
	bd = aq + 20
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if dk&1 == 0 {
		goto aB
	}
	ar = bd
aC:
	be = int32(uint32(P) >> 9)
	dm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(dm) <= uint32(be) {
		Q = B
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = *(*int32)(unsafe.Add(a, uint32(dn+be<<2)))
	if as == 0 {
		Q = B
		goto n
	}
	bf = as + 20
	do = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if do&1 != 0 {
		goto aD
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = dp
aE:
	Q = bg + P&511<<3 + 8
n:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ap + 12
	if Q == 0 {
		goto aF
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	at = dq
m:
	au = at
	goto l
az:
	bc = 12
	goto aA
aB:
	dl = *(*int32)(unsafe.Add(a, uint32(bd)))
	ar = dl
	goto aC
aD:
	bg = bf
	goto aE
aF:
	au = 0
	goto l
H:
	ds = m.G1
	if ds == 2 {
		goto aG
	}
	R = c
aH:
	dz = m.G1
	dA = m.G1
	if dA == 2 {
		goto aI
	}
	bh = 0
aJ:
	if base.B2i32(dz == 0)|base.B2i32(bh == 0) != 0 {
		goto aK
	}
	bi = R
aL:
	dJ = m.G1
	if dJ == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bl = 1
	dU = m.G1
	if dU == bl {
		p = v
		q = d
		r = c
		s = aw
		t = bl
		goto a
	}
	bm = bk
	goto I
aG:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	R = dy
	goto aH
aN:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + bj
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = R
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bj
	bk = 0
	goto o
aI:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bh = dG
	goto aJ
aK:
	m.StepsLeft = b - 1
	dH = Fn6063(m, R, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aN
	}
	bi = dH
	goto aL
aM:
	bk = bi
	goto o
J:
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	bn = 0
	ay = bn
	i = base.B2i32(d == bn)
	goto K
L:
	if i != 0 {
		aV = ay
		b6 = d
		goto ac
	}
	C = base.B2i32(0 <= d)
	goto M
N:
	bo = dX
	goto O
P:
	dZ = m.G1
	if dZ == 2 {
		goto aO
	}
	S = e
aP:
	d6 = m.G1
	if d6 == 2 {
		goto aQ
	}
	az = 0
aR:
	ed = m.G1
	bp = 0
	if base.B2i32(ed == bp)|base.B2i32(az == bp) != 0 {
		goto aS
	}
	w = S
aT:
	eg = m.G1
	br = 0
	if base.B2i32(eg == br)&base.B2i32(br <= w+1073741824) != 0 {
		goto aU
	}
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(az == 1) != 0 {
		goto aV
	}
	bu = w
aW:
	ek = m.G1
	if ek == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ev = m.G1
	if ev == 1 {
		p = C
		q = d
		r = e
		s = i
		t = 2
		goto a
	}
	x = aA
	goto Q
aO:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	S = d5
	goto aP
p:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bw
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + bx
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = bv
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + bx
	aA = 0
	goto d
aQ:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	az = ec
	goto aR
aS:
	bq = 0
	m.StepsLeft = b - 1
	ee = Fn7570(m, S, bq)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bv = S
		bw = bq
		goto p
	}
	w = ee
	goto aT
aU:
	bs = 1
	aA = w<<(uint(bs)%32) | bs
	goto d
aV:
	m.StepsLeft = b - 1
	ei = Fn3238(m, w)
	a = m.M
	b = m.StepsLeft
	bt = 1
	ej = m.G1
	if ej == bt {
		bv = w
		bw = bt
		goto p
	}
	bu = ei
	goto aW
aX:
	aA = bu
	goto d
R:
	by = i
	goto S
T:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(h == 3) != 0 {
		goto aY
	}
	bz = x
aZ:
	aB = bz
	goto U
aY:
	m.StepsLeft = b - 1
	ez = Fn5870(m, x)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		p = x
		q = d
		r = e
		s = i
		t = 3
		goto a
	}
	bz = ez
	goto aZ
V:
	T = aB + d
	bA = base.B2i32(0 <= T)
	if 0 <= T {
		Z = bA
		E = T
		goto h
	}
	aC = bA
	U = T
	goto W
X:
	bB = 2
	V = 0
	eD = m.G1
	if eD == bB {
		goto a0
	}
	aD = bB
	bC = V
	bD = V
	bE = V
a1:
	eM = m.G1
	if eM == 2 {
		goto a2
	}
	bF = V
a3:
	eT = m.G1
	if eT == 0 {
		goto a4
	}
	aH = bC
	aI = bD
	aJ = bE
a5:
	e7 = m.G1
	bI = 0
	if base.B2i32(e7 == bI)|base.B2i32(bF == bI) != 0 {
		goto a6
	}
a7:
	e9 = m.G1
	if e9 == 0 {
		goto a8
	}
q:
	fj = m.G1
	if fj == 1 {
		p = aC
		q = U
		r = e
		s = i
		t = 4
		goto a
	}
	goto Y
a0:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 16
	eH = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(W)))
	eJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aD = eI
	bC = eJ
	bD = eL
	bE = eK
	goto a1
a9:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aI
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 16
	goto q
a2:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bF = eS
	goto a3
a4:
	eU = m.G0
	aE = eU - 16
	m.G0 = aE
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = D
	eV = *(*int32)(unsafe.Add(a, uint32(D+8)))
	k = eV
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(k)))
	if eW != 0 {
		goto bb
	}
bc:
	eY = *(*int32)(unsafe.Add(a, uint32(k+16)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if eZ&2147418113 == 1717960705 {
		goto bd
	}
	bG = k + 28
	e2 = *(*int32)(unsafe.Add(a, uint32(D)))
	e3 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if uint32(bG) < uint32(e2+e3<<2) {
		k = bG
		goto ba
	}
	X = 0
e:
	aH = X
	aI = D
	aJ = aE
	goto a5
be:
	aF = *(*int32)(unsafe.Add(a, uint32(k+16)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if e4&2 != 0 {
		X = aF
		goto e
	}
	bH = aF
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bH-4)))
	aG = e5 & -4
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if e6&2 == 0 {
		bH = aG
		goto bf
	}
	X = aG
	goto e
bb:
	eX = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if eX != 0 {
		goto be
	}
	goto bc
bd:
	e0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+4)))
	X = e1
	goto e
a6:
	bJ = 1
	m.StepsLeft = b - 1
	Fn8622(m, aI, aH, bJ, aD)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == bJ {
		goto a9
	}
	goto a7
a8:
	m.G0 = aJ + 16
	goto q
Z:
	m.StepsLeft = b
	return U
aa:
	fm = m.G1
	if fm == 2 {
		goto bg
	}
	g = e
	bK = f
	bL = f
	bM = f
	bN = f
	aa = E
	bO = f
bh:
	fy = m.G1
	if fy == 2 {
		goto bi
	}
	ab = f
bj:
	fF = m.G1
	if fF == 0 {
		goto bk
	}
	ac = bK
	y = bL
	aK = bM
	F = bN
	aL = bO
bl:
	fJ = m.G1
	if ac != 0 {
		goto bm
	}
	bW = 1
bn:
	aM = 0
	fK = m.G1
	if base.B2i32(fK == aM)|base.B2i32(ab == aM) != 0 {
		goto bo
	}
	bX = aM
bp:
	if bX != 0 {
		goto bq
	}
	ad = aK
br:
	fN = m.G1
	if fN == 0 {
		goto bs
	}
	n = ac
	ae = ad
bt:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(ab == 1) != 0 {
		goto bu
	}
	aO = g
bv:
	fT = m.G1
	if fT == 0 {
		goto bw
	}
	aP = aO
bx:
	fU = m.G1
	if fU == 0 {
		goto by
	}
	af = aP
bz:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(ab == 2) != 0 {
		goto bA
	}
	b1 = af
bB:
	ag = b1
bC:
	fY = m.G1
	if fY == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	f8 = m.G1
	if f8 == 1 {
		p = Z
		q = E
		r = e
		s = i
		t = 5
		goto a
	}
	b5 = b4
	goto ab
bg:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 28
	fq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(l)))
	fs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(l)+20))
	fv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	fw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	g = fr
	bK = fs
	bL = ft
	bM = fx
	bN = fu
	aa = fw
	bO = fv
	goto bh
f:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = aU
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aL
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 28
	b4 = 0
	goto r
bi:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	ab = fE
	goto bj
bk:
	fG = m.G0
	bP = 16
	bQ = fG - bP
	m.G0 = bQ
	bR = g + bP
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if bS&8192 != 0 {
		goto bE
	}
	bT = bR
bF:
	fI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bU = 127
	bV = int32(uint32(bS)>>22) & bU
	ac = base.B2i32(bV != bU)
	y = bT
	aK = bV
	F = bQ
	aL = fI
	goto bl
bE:
	fH = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = fH
	goto bF
bm:
	bW = fJ
	goto bn
bo:
	bX = bW
	goto bp
bq:
	m.StepsLeft = b - 1
	fL = Fn3537(m, g)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		aR = g
		aS = ac
		aT = aK
		aU = 0
		goto f
	}
	ad = fL
	goto br
bs:
	bY = 0
	if ad < bY {
		aN = bY
		goto s
	}
	bZ = ad & 16777215
	fO = *(*int32)(unsafe.Add(a, _consts[57]))
	if fO <= bZ {
		aN = 0
		goto s
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bZ<<4)+uint32(_consts[59])))
	aN = fP
s:
	n = y + aL
	ae = aN
	goto bt
bu:
	m.StepsLeft = b - 1
	fR = Fn7571(m, g)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	fS = m.G1
	if fS == b0 {
		aR = g
		aS = n
		aT = ae
		aU = b0
		goto f
	}
	aO = fR
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aa
	aP = base.B2i32(aO == 0)
	goto bx
by:
	if aP == 0 {
		ag = y + aa
		goto bC
	}
	af = F + 12
	goto bz
bA:
	m.StepsLeft = b - 1
	fW = Fn7588(m, y, n, af, ae)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		aR = af
		aS = n
		aT = ae
		aU = 2
		goto f
	}
	b1 = fW
	goto bB
bD:
	m.G0 = F + 16
	if uint32(n) < uint32(ag) {
		goto bG
	}
	b2 = ag
bH:
	if ag != 0 {
		goto bI
	}
	aQ = 0
bJ:
	if aQ != 0 {
		goto bK
	}
	b3 = n
bL:
	b4 = b3 - y
	goto r
bG:
	b2 = n
	goto bH
bI:
	aQ = b2
	goto bJ
bK:
	b3 = aQ
	goto bL
ad:
	b7 = 1
	m.StepsLeft = b - 1
	ga = Fn6925(m, G, e, aV, 0, b7, ah)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == b7 {
		p = aV
		q = b6
		r = e
		s = i
		t = 6
		goto a
	}
	b8 = ga
	goto ae
af:
	m.StepsLeft = b
	return b8
}
func Fn7106(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, V, l, v, aR, n, W, j, X, Y, w, Z, aa, ab, x, ac int32
	var ad, ae, y, aS, af, g, e, ag, d, ah, f, z, ai, A, aj, ak int32
	var B, C, D, al, am, an, aT, ao, ap, aq, aU, E, ar, F, as, G int32
	var aV, at, H, aW, au, av, aw, ax, s, aX, t, c, o, p, aY, ay int32
	var aZ, a0, k, I, q, J, K, L, az, N, a1, u, O, r, a2, P int32
	var h, a3, aA, a4, Q, aB, aC, aD, a5, aE, a6, aF, a7, aG, a8, a9 int32
	var aH, aI, aJ, R, S, ba, aK, aL, aM, T, aN, aO, bb, U int32
	var aP, aQ, bc, bd int64
	_ = a1
	i = l1
	V = 0
	l = i >> 16
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = 4
	j = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	X = j - 1
	aP = base.I64_extend_i32_s(l) * -7046029254386353131
	Y = base.I32_wrap_i64(int64(uint64(aP)>>32) ^ aP)
	w = X & Y
	Z = n + w<<(uint(W)%32)
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa < 0 {
		ae = w
		goto c
	}
	if aa == l {
		t = Z
		goto d
	}
	ab = w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = (ab + 1) & X
	ac = n + x<<4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad < 0 {
		ae = x
		goto c
	}
	if ad != l {
		ab = x
		goto i
	}
	t = ac
d:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = t
	c = t
j:
	o = i & 65535
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if p == -1 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = 0
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if I < q {
		goto l
	}
	r = I
m:
	if r < q {
		goto n
	}
o:
	if q == p {
		goto p
	}
	aK = q
	aL = k
q:
	aM = 1
	T = aL + r<<(uint(aM)%32)
	aN = (aK - r) << (uint(aM) % 32)
	if aN != 0 {
		goto r
	}
s:
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(i)
	aO = c + 4
	bb = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bb + 1
a:
	U = 0
e:
	m.StepsLeft = b
	return U
g:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if aR == l {
		c = v
		goto j
	}
	goto h
c:
	y = l0 + 8
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(j) < uint32(aS<<1+2) {
		goto t
	}
	av = ae
	aw = n
u:
	ax = 4
	s = aw + av<<(uint(ax)%32)
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	*(*int32)(unsafe.Add(a, uint32(s+12))) = 0
	*(*int64)(unsafe.Add(a, uint32(s+ax))) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
	t = s
	goto d
t:
	af = -5
	g = j << 1
	if 268435455 < uint32(g) {
		U = af
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn9833(m, j<<5)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		U = af
		goto e
	}
	if g == 0 {
		goto f
	}
	ag = g & 6
	if 8 <= uint32(g) {
		goto v
	}
	ai = V
w:
	A = e + ai<<4
	aj = ag
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = -1
	ak = aj - 1
	if ak != 0 {
		A = A + 16
		aj = ak
		goto x
	}
f:
	if j == 0 {
		goto y
	}
	B = g - 1
	C = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = n + C<<4
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 0 <= al {
		goto A
	}
B:
	ar = C + 1
	if ar != j {
		C = ar
		goto z
	}
	F = B
C:
	m.StepsLeft = b - 1
	Fn9834(m, n)
	a = m.M
	b = m.StepsLeft
	as = 4
	*(*int32)(unsafe.Add(a, uint32(l0+as))) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	G = F & Y
	aV = *(*int32)(unsafe.Add(a, uint32(e+G<<(uint(as)%32))))
	if 0 <= aV {
		goto D
	}
	au = G
E:
	av = au
	aw = e
	goto u
v:
	d = e
	ah = V
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d+112))) = f
	*(*int32)(unsafe.Add(a, uint32(d+96))) = f
	*(*int32)(unsafe.Add(a, uint32(d+80))) = f
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = f
	*(*int32)(unsafe.Add(a, uint32(d+48))) = f
	*(*int32)(unsafe.Add(a, uint32(d+32))) = f
	*(*int32)(unsafe.Add(a, uint32(d+16))) = f
	z = ah + 8
	if g&268435448 != z {
		d = d + 128
		ah = z
		goto F
	}
	if ag == 0 {
		goto f
	}
	ai = z
	goto w
y:
	F = -1
	goto C
A:
	aQ = base.I64_extend_i32_u(al) * -7046029254386353131
	am = B & base.I32_wrap_i64(int64(uint64(aQ)>>32)^aQ)
	an = e + am<<4
	aT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 0 <= aT {
		goto G
	}
	E = an
H:
	bc = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(E))) = bd
	goto B
G:
	ao = am
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = (ao + 1) & B
	aq = e + ap<<4
	aU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 0 <= aU {
		ao = ap
		goto I
	}
	E = aq
	goto H
D:
	at = G
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = (at + 1) & F
	aW = *(*int32)(unsafe.Add(a, uint32(e+H<<4)))
	if 0 <= aW {
		at = H
		goto J
	}
	au = H
	goto E
k:
	aY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ay = aY + int32(uint32(o)>>3)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	a0 = int32(int64(aZ) | int64(int32(1)<<(uint(i&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(a0)
	goto a
l:
	J = I
	K = q
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = base.I32_div_s(J+K, int32(2))
	az = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(k+L<<(uint(az)%32)))))
	a1 = base.B2i32(uint32(N) < uint32(o))
	if uint32(N) < uint32(o) {
		goto L
	}
	u = J
M:
	if uint32(N) < uint32(o) {
		goto N
	}
	O = L
O:
	if u < O {
		J = u
		K = O
		goto K
	}
	r = u
	goto m
L:
	u = L + az
	goto M
N:
	O = K
	goto O
n:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(k+r<<1))))
	if a2 == i&65535 {
		goto a
	}
	goto o
p:
	if p == 512 {
		goto P
	}
	aH = 512
	aI = p << 1
	if aH <= aI {
		goto Q
	}
	aJ = aI
R:
	if p != 0 {
		goto S
	}
	R = 4
T:
	m.StepsLeft = b - 1
	S = Fn9836(m, k, R<<1)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = R
	*(*int32)(unsafe.Add(a, uint32(c+12))) = S
	ba = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aK = ba
	aL = S
	goto q
P:
	P = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(8192)))
	m.StepsLeft = b - 1
	h = Fn9833(m, P)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if a3&3 == 0 {
		goto b
	}
	if P == 0 {
		goto b
	}
	base.MemoryFill(m, h, int32(0), P)
b:
	if h == 0 {
		goto V
	}
	aA = c + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 0 < a4 {
		goto W
	}
X:
	aG = h + int32(uint32(o)>>3)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	a9 = int32(int64(a8) | int64(int32(1)<<(uint(i&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(a9)
	m.StepsLeft = b - 1
	Fn9834(m, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	goto a
V:
	m.StepsLeft = b
	return -5
W:
	Q = k
	aB = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	aD = h + int32(uint32(aC)>>3)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aE = 1
	a6 = int32(int64(a5) | int64(aE<<(uint(aC&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(a6)
	aF = aB + aE
	a7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aF < a7 {
		Q = Q + 2
		aB = aF
		goto Y
	}
	goto X
Q:
	aJ = aH
	goto R
S:
	R = aJ
	goto T
U:
	m.StepsLeft = b
	return -5
r:
	base.MemoryCopy(m, T+2, T, aN)
	goto s
}
func Fn7388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, db, dc, dd, de, df, j, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, C, k, o, ad, bL, bM, I, bN, J, K, dq, dr, ds, dt, du int32
	var dv, dw, p, dx, dy, bO, bP, c, aU, g, dz, dA, bQ, dB, L, dC int32
	var aV, dD, dE, bR, ae, dF, aW, bS, dG, dH, aX, bT, dI, dJ, aY, bU int32
	var dK, dL, bV, af, dM, aZ, a0, bW, dN, a1, a2, dO, bX, bY, dP, dQ int32
	var dR, dS, dT, dU, dV, q, dW, dX, dY, dZ, d0, d1, d2, bZ, d3, b0 int32
	var d4, d5, d6, b1, d7, d8, b2, b3, d9, ea, eb, ec, ed, ee, b4, ef int32
	var eg, eh, ei, ej, b5, ek, N, el, b6, b7, a3, b8, em, e, ag, en int32
	var a4, eo, ep, eq, er, es, a5, et, eu, ev, ah, b9, a6, ew, ex, ey int32
	var ez, eA, eB, eC, ai, eD, eE, ca, O, eF, cb, eG, eH, P, eI, aj int32
	var eJ, ak, eK, eL, eM, al, eN, cc, eO, eP, am, eQ, eR, eS, a7, eT int32
	var eU, eV, a8, a9, ba, eW, eX, eY, eZ, e0, e1, bb, e2, e3, e4, cd int32
	var e5, e6, ce, an, e7, e8, f, cf, d, e9, cg, Q, ch, ci, R, fa int32
	var cj, S, ck, cl, T, fb, bc, U, cm, cn, V, fc, co, cp, h, i int32
	var r, fd, ao, bd, fe, cq, cr, cs, ct, be, bf, ap, F, G, aq, cu int32
	var ff, cv, cw, bg, bh, fg, fh, H, ar, as, cx, fi, cy, fj, cz, cA int32
	var D, W, fk, at, fl, X, bi, bj, cB, fm, fn, cC, bk, cD, cE, fo int32
	var au, fp, av, aw, ax, bl, cF, l, Y, ay, fq, Z, fr, cG, cH, cI int32
	var cJ, az, bm, aA, bn, fs, ft, fu, fv, fw, fx, bo, fy, fz, fA, aB int32
	var bp, aC, fB, fC, fD, fE, fF, fG, fH, bq, fI, cK, fJ, fK, aD, fL int32
	var cL, fM, fN, cM, cN, fO, fP, fQ, fR, fS, fT, br, fU, fV, fW, cO int32
	var fX, cP, cQ, cR, bs, aE, aF, fY, fZ, aG, aH, f0, f1, f2, cS, bt int32
	var aI, aa, aJ, aK, aL, aM, f3, f4, ab, f5, aN, f6, f7, f8, f9, ga int32
	var aO, gb, gc, gd, ge, E, cT, cU, cV, gf, gg, gh, gi, gj, gk, gl int32
	var cW, gm, gn, bu, cX, ac, gp, gq, bv, aP, bw, bx, gr, cY, gs, gt int32
	var aQ, gu, cZ, gv, gw, by, gx, gy, gz, gA, gB, gC, aR, gD, gE, gF int32
	var c0, gG, bz, gH, aS, gI, gJ, gK, c1, bA, bB, bC, bD, bE, bF, bG int32
	var gL, gM, aT, gN, gO, gP, c2, c3, c4, bH, bI, c5, c6, bJ, gQ, gR int32
	var bK, gS, gT, gU, c7, c8, gV, c9, da, s, t, u, v, w, x, y int32
	var z, A, gW, gX, gY, gZ, g0, g1, n, g2, g3, g4 int32
	_ = fr
	B = 0
	db = m.G1
	if db == 2 {
		goto y
	}
	C = l0
	k = l1
	o = l2
	ad = l3
	bL = B
	bM = B
	I = B
	bN = B
	J = B
	K = B
z:
	dq = m.G1
	if dq == 2 {
		goto A
	}
	p = B
B:
	dx = m.G1
	if dx == 0 {
		goto C
	}
	c = bL
	aU = bM
	g = bN
D:
	dz = m.G1
	if dz == 0 {
		goto E
	}
	a2 = aU
F:
	dO = m.G1
	bX = 0
	if base.B2i32(dO == bX)|base.B2i32(p == bX) != 0 {
		goto G
	}
	N = a2
H:
	el = m.G1
	if el == 0 {
		goto I
	}
	b7 = K
J:
	a3 = N
	b8 = b7
K:
	em = m.G1
	if em == 0 {
		goto L
	}
M:
	e = a3
	ag = b8
N:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(p == 1) != 0 {
		goto O
	}
P:
	e6 = m.G1
	if e6 == 0 {
		goto Q
	}
	ax = C
	bl = k
	cF = c
	l = I
	Y = J
	ay = ag
R:
	fq = m.G1
	if fq == 0 {
		goto S
	}
	az = ax
	bm = bl
	aA = o
	bn = cF
T:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(p == 2) != 0 {
		goto U
	}
	cP = e
V:
	cQ = az
	cR = bm
	bs = aA
	aE = bn
	aF = cP
W:
	fY = m.G1
	if fY == 0 {
		goto X
	}
	aG = cQ
	aH = cR
Y:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(p == 3) != 0 {
		goto Z
	}
aa:
	f2 = m.G1
	if f2 == 0 {
		goto ab
	}
	cS = aG
	bt = aH
	aI = bs
	aa = aE
	aJ = aF
	aK = l
	aL = Y
	aM = ay
ac:
	f3 = m.G1
	if f3 == 0 {
		goto ad
	}
	ab = cS
ae:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(p == 4) != 0 {
		goto af
	}
	bz = bt
ag:
	gH = m.G1
	if gH == 0 {
		goto ah
	}
	aS = bz
ai:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(p == 5) != 0 {
		goto aj
	}
ak:
	gK = m.G1
	if gK == 0 {
		goto al
	}
	c1 = ab
	bA = aS
	bB = aI
	bC = aa
	bD = aJ
	bE = aK
	bF = aL
	bG = aM
am:
	gL = m.G1
	if gL == 0 {
		goto an
	}
	aT = c1
ao:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(p == 6) != 0 {
		goto ap
	}
aq:
	gP = m.G1
	if gP == 0 {
		goto ar
	}
	c2 = aT
	c3 = bA
	c4 = bB
	bH = bC
	bI = bD
	c5 = bE
	c6 = bF
	bJ = bG
as:
	gQ = m.G1
	if gQ == 0 {
		goto at
	}
	bK = c2
au:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(p == 7) != 0 {
		goto av
	}
aw:
	gU = m.G1
	if gU == 0 {
		goto ax
	}
	c7 = bH
	c8 = bJ
ay:
	gV = m.G1
	if gV == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 40
	df = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	dh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	di = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(j)+32))
	do = *(*int32)(unsafe.Add(a, uint32(j)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	C = dg
	k = dp
	o = dh
	ad = di
	bL = dj
	bM = dk
	I = dl
	bN = dm
	J = dn
	K = do
	goto z
a:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = A
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = z
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 40
	m.StepsLeft = b
	return 0
A:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	p = dw
	goto B
C:
	dy = m.G0
	bO = dy - 48
	m.G0 = bO
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	c = bP
	aU = base.B2i32(bP&255 == 14)
	g = bO
	goto D
E:
	if aU == 0 {
		goto aA
	}
aB:
	L = 0
	dC = m.G0
	aV = dC - 16
	if c == L {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if dD&31 != 20 {
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a0 = dE
i:
	a3 = a0
	b8 = K
	goto K
f:
	a2 = a1
	goto F
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	dN = base.B2i32(bW&31 != 5)
	if bW&31 != 5 {
		a1 = dN
		goto f
	}
	e = c
	ag = K
	goto N
aA:
	dA = base.B2i32(c == 0)
	if c == 0 {
		a1 = dA
		goto f
	}
	bQ = c & 3
	if bQ != 0 {
		a1 = bQ
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if dB&31 != 20 {
		goto aC
	}
	goto aB
e:
	if 44799 < uint32(c) {
		goto aD
	}
	bR = 8
aE:
	ae = int32(uint32(c) >> (uint(bR) % 32))
	if ae == 0 {
		aZ = L
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(dF) <= uint32(ae) {
		aZ = L
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aW
	bS = aW + 20
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aW+16))))
	if dG&1 == 0 {
		goto aF
	}
	aX = bS
aG:
	bT = int32(uint32(ae) >> 9)
	dI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(dI) <= uint32(bT) {
		af = L
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(dJ+bT<<2)))
	if aY == 0 {
		af = L
		goto k
	}
	bU = aY + 20
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aY+16))))
	if dK&1 != 0 {
		goto aH
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = dL
aI:
	af = bV + ae&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aV + 12
	if af == 0 {
		goto aJ
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af+4)))
	aZ = dM
j:
	a0 = aZ
	goto i
aD:
	bR = 12
	goto aE
aF:
	dH = *(*int32)(unsafe.Add(a, uint32(bS)))
	aX = dH
	goto aG
aH:
	bV = bU
	goto aI
aJ:
	a0 = 0
	goto i
G:
	bY = 0
	dP = m.G1
	if dP == 2 {
		goto aK
	}
	q = c
aL:
	dW = m.G1
	if dW == 2 {
		goto aM
	}
	bZ = bY
aN:
	d3 = m.G1
	if d3 != 0 {
		goto aO
	}
	b0 = base.B2i32(q == 0)
aP:
	d4 = m.G1
	if d4 == 0 {
		goto aQ
	}
aR:
	d6 = m.G1
	b1 = 0
	if base.B2i32(d6 == b1)|base.B2i32(bZ == b1) != 0 {
		goto aS
	}
	b2 = q
aT:
	b3 = b2
aU:
	d9 = m.G1
	if d9 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ek = m.G1
	if ek == 1 {
		s = C
		t = k
		u = o
		v = c
		w = a2
		x = I
		y = J
		z = K
		A = 0
		goto a
	}
	N = b5
	goto H
aK:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	q = dV
	goto aL
aW:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + b4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = q
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + b4
	b5 = 0
	goto l
aM:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bZ = d2
	goto aN
aO:
	b0 = bY
	goto aP
aQ:
	if b0 != 0 {
		goto m
	}
	if q&3 != 0 {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if d5&31 == 5 {
		b3 = q
		goto aU
	}
m:
	goto aR
aS:
	m.StepsLeft = b - 1
	d7 = Fn6065(m, q, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto aW
	}
	b2 = d7
	goto aT
aV:
	b5 = b3
	goto l
I:
	b6 = base.B2i32(N == 2)
	if N == 2 {
		cS = C
		bt = k
		aI = o
		aa = c
		aJ = N
		aK = I
		aL = J
		aM = b6
		goto ac
	}
	b7 = b6
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	goto M
O:
	a4 = 0
	eo = m.G1
	if eo == 2 {
		goto aX
	}
	ah = e
	b9 = a4
	a6 = a4
aY:
	ew = m.G1
	if ew == 2 {
		goto aZ
	}
	ai = a4
a0:
	eD = m.G1
	if eD == 0 {
		goto a1
	}
	O = b9
a2:
	eF = m.G1
	cb = 0
	if base.B2i32(eF == cb)|base.B2i32(ai == cb) != 0 {
		goto a3
	}
	P = ah
a4:
	eI = m.G1
	if eI != 0 {
		goto a5
	}
	aj = base.B2i32(P == -1)
a6:
	eJ = m.G1
	if eJ == 0 {
		goto a7
	}
	al = P
a8:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(ai == 1) != 0 {
		goto a9
	}
ba:
	eP = m.G1
	if eP == 0 {
		goto bb
	}
	am = al
n:
	eQ = m.G1
	if eQ == 0 {
		goto bc
	}
	a7 = am
bd:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(ai == 2) != 0 {
		goto be
	}
bf:
	eV = m.G1
	if eV == 0 {
		goto bg
	}
o:
	cd = 1
	e5 = m.G1
	if e5 == cd {
		s = C
		t = k
		u = o
		v = c
		w = e
		x = I
		y = J
		z = ag
		A = cd
		goto a
	}
	goto P
aX:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 12
	es = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(a5)))
	eu = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ah = et
	b9 = ev
	a6 = eu
	goto aY
g:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = ba
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a9
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	goto o
aZ:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	ai = eC
	goto a0
a1:
	eE = m.G0
	ca = eE - 16
	m.G0 = ca
	O = ca
	goto a2
a3:
	m.StepsLeft = b - 1
	eG = Fn3537(m, ah)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		a8 = ah
		a9 = a6
		ba = 0
		goto g
	}
	P = eG
	goto a4
a5:
	aj = a6
	goto a6
a7:
	if aj != 0 {
		eM = *(*int32)(unsafe.Add(a, _consts[51]))
		al = eM
		goto a8
	}
	if 3 <= uint32(P) {
		goto bh
	}
bi:
	m.G0 = O + 16
	goto o
bh:
	m.StepsLeft = b - 1
	ak = Fn3544(m, P)
	a = m.M
	b = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if eK != 1 {
		am = ak
		goto n
	}
	m.StepsLeft = b - 1
	eL = Fn3534(m, ak)
	a = m.M
	b = m.StepsLeft
	if eL != 0 {
		am = ak
		goto n
	}
	goto bi
a9:
	m.StepsLeft = b - 1
	Fn3962(m, al, 16798034, 0)
	a = m.M
	b = m.StepsLeft
	cc = 1
	eO = m.G1
	if eO == cc {
		a8 = al
		a9 = aj
		ba = cc
		goto g
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	eR = *(*int32)(unsafe.Add(a, uint32(am+4)))
	*(*int32)(unsafe.Add(a, uint32(O))) = eR
	eS = *(*int32)(unsafe.Add(a, _consts[89]))
	a7 = eS
	goto bd
be:
	m.StepsLeft = b - 1
	Fn3962(m, a7, 16816717, O)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		a8 = a7
		a9 = aj
		ba = 2
		goto g
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ce = e + 16
	an = 0
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if e7&32 != 0 {
		goto bj
	}
	f = ce
bk:
	cf = 0
	d = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if f&3 == cf {
		goto p
	}
	if d == 0 {
		goto p
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e9 == 0 {
		goto bl
	}
	cg = 1
	Q = d - cg
	ch = 0
	ci = base.B2i32(Q != ch)
	R = f + cg
	if R&3 == ch {
		h = R
		i = Q
		r = ci
		goto b
	}
	if Q == 0 {
		h = R
		i = Q
		r = ci
		goto b
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if fa == 0 {
		F = R
		G = Q
		goto c
	}
	cj = 2
	S = d - cj
	ck = 0
	cl = base.B2i32(S != ck)
	T = f + cj
	if T&3 == ck {
		h = T
		i = S
		r = cl
		goto b
	}
	if S == 0 {
		h = T
		i = S
		r = cl
		goto b
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if fb == 0 {
		F = T
		G = S
		goto c
	}
	bc = 3
	U = d - bc
	cm = 0
	cn = base.B2i32(U != cm)
	V = f + bc
	if V&bc == cm {
		h = V
		i = U
		r = cn
		goto b
	}
	if U == 0 {
		h = V
		i = U
		r = cn
		goto b
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if fc == 0 {
		F = V
		G = U
		goto c
	}
	co = 4
	cp = d - co
	h = f + co
	i = cp
	r = base.B2i32(cp != 0)
b:
	if r == 0 {
		goto q
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fd == 0 {
		bf = h
		ap = i
		goto r
	}
	if uint32(i) < 4 {
		bf = h
		ap = i
		goto r
	}
	ao = h
	bd = i
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ao)))
	cq = fe ^ 0
	cr = -2139062144
	if (16843008-cq|cq)&cr != cr {
		F = ao
		G = bd
		goto c
	}
	cs = 4
	ct = ao + cs
	be = bd - cs
	if 3 < uint32(be) {
		ao = ct
		bd = be
		goto bm
	}
	bf = ct
	ap = be
r:
	if ap == 0 {
		goto q
	}
	F = bf
	G = ap
c:
	aq = F
	cu = G
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if 0 == ff {
		goto bo
	}
	cv = 1
	cw = cu - cv
	if cw != 0 {
		aq = aq + cv
		cu = cw
		goto bn
	}
q:
	bg = 0
bp:
	if bg != 0 {
		c1 = bg
		bA = k
		bB = o
		bC = c
		bD = e
		bE = an
		bF = d
		bG = ag
		goto am
	}
	bh = 1
	if d <= 0 {
		H = an
		ar = bh
		goto s
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fg != 45 {
		H = an
		ar = bh
		goto s
	}
	fh = base.B2i32(k == 0)
	if k == 0 {
		c2 = fh
		c3 = k
		c4 = o
		bH = c
		bI = e
		c5 = an
		c6 = d
		bJ = bh
		goto as
	}
	H = 1
	ar = 0
s:
	as = H + 3
	if as <= d {
		goto bq
	}
	cA = k
	D = H
br:
	if d <= D {
		av = cA
		aw = as
		goto h
	}
	if ad != 0 {
		goto bs
	}
bt:
	W = d - D
	fk = base.B2i32(7 < W)
	if 7 < W {
		av = fk
		aw = as
		goto h
	}
	at = (o^1)*12 + 18075440
	fl = base.B2i32(18075848 <= uint32(at))
	if 18075848 <= uint32(at) {
		av = fl
		aw = at
		goto h
	}
	X = at
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W != 0 {
		goto bv
	}
bw:
	cE = 0
bx:
	if cE == 0 {
		goto by
	}
bz:
	au = X + 12
	fp = base.B2i32(uint32(au) < 18075848)
	if uint32(au) < 18075848 {
		X = au
		goto bu
	}
	av = fp
	aw = au
h:
	ax = base.B2i32(D != 3)
	bl = av
	cF = aw
	l = D
	Y = d
	ay = ar
	goto R
bj:
	e8 = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = e8
	goto bk
p:
	h = f
	i = d
	r = base.B2i32(d != cf)
	goto b
bl:
	F = f
	G = d
	goto c
bo:
	bg = aq
	goto bp
bq:
	cx = f + H
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(cx))))
	cy = fi ^ 18771
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cx+2))))
	if (cy|(fj^71))&65535 != 0 {
		goto bA
	}
	cz = as
bB:
	cA = cy
	D = cz
	goto br
bA:
	cz = H
	goto bB
bs:
	*(*int32)(unsafe.Add(a, uint32(ad))) = D
	goto bt
bv:
	bi = X
	bj = f + D
	cB = W
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	cC = fm - fn
	if cC != 0 {
		cE = cC
		goto bx
	}
	bk = 1
	cD = cB - bk
	if cD != 0 {
		bi = bi + bk
		bj = bj + bk
		cB = cD
		goto bC
	}
	goto bw
by:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(W+X))))
	if fo == 0 {
		c7 = X
		c8 = ar
		goto ay
	}
	goto bz
S:
	if ax == 0 {
		goto bD
	}
	Z = 3
	fr = base.B2i32(Z < l)
	if Z < l {
		goto bE
	}
	cG = Z
bF:
	if Z < l {
		goto bG
	}
	cH = l
bH:
	cI = 0 - l
	if Z < l {
		goto bI
	}
	cJ = cI
bJ:
	az = Y + cJ
	bm = cI
	aA = cH
	bn = cG
	goto T
bD:
	cQ = ax
	cR = bl
	bs = o
	aE = 0
	aF = e
	goto W
bE:
	cG = 0
	goto bF
bG:
	cH = 1
	goto bH
bI:
	cJ = -1
	goto bJ
U:
	ft = m.G1
	if ft == 2 {
		goto bK
	}
	aB = e
	bp = aA
	aC = az
bL:
	fB = m.G1
	if fB == 2 {
		goto bM
	}
	bq = 0
bN:
	fI = m.G1
	cK = 0
	if base.B2i32(fI == cK)|base.B2i32(bq == cK) != 0 {
		goto bO
	}
	aD = aC
bP:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(bq == 1) != 0 {
		goto bQ
	}
bR:
	fN = m.G1
	if fN == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fX = m.G1
	if fX == 1 {
		s = az
		t = bm
		u = aA
		v = bn
		w = e
		x = l
		y = Y
		z = ay
		A = 2
		goto a
	}
	cP = cO
	goto V
bK:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 12
	fx = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bo)))
	fz = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	aB = fy
	bp = fz
	aC = fA
	goto bL
u:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = cN
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(br))) = aB
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = cM
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	cO = 0
	goto t
bM:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	bq = fH
	goto bN
bO:
	m.StepsLeft = b - 1
	fJ = Fn7591(m, aB, bp, aC)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		cM = aC
		cN = 0
		goto u
	}
	aD = fJ
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn7577(m, aD, aB)
	a = m.M
	b = m.StepsLeft
	cL = 1
	fM = m.G1
	if fM == cL {
		cM = aD
		cN = cL
		goto u
	}
	goto bR
bS:
	cO = aD
	goto t
X:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 18075848
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aF
	fZ = *(*int32)(unsafe.Add(a, _consts[26]))
	aG = g + 16
	aH = fZ
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3962(m, aH, 16978616, aG)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		s = aG
		t = aH
		u = bs
		v = aE
		w = aF
		x = l
		y = Y
		z = ay
		A = 3
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	f4 = *(*int32)(unsafe.Add(a, _consts[26]))
	ab = f4
	goto ae
af:
	aN = 0
	f6 = m.G1
	if f6 == 2 {
		goto bT
	}
	E = aa
	cT = aN
	cU = aN
	cV = aN
bU:
	gf = m.G1
	if gf == 2 {
		goto bV
	}
	cW = aN
bW:
	gm = m.G1
	if gm == 0 {
		goto bX
	}
	bv = E
	aP = cT
	bw = cU
	bx = cV
bY:
	gr = m.G1
	cY = 0
	if base.B2i32(gr == cY)|base.B2i32(cW == cY) != 0 {
		goto bZ
	}
	aQ = aP
b0:
	gu = m.G1
	if gu == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gG = m.G1
	if gG == 1 {
		s = ab
		t = bt
		u = aI
		v = aa
		w = aJ
		x = aK
		y = aL
		z = aM
		A = 4
		goto a
	}
	bz = c0
	goto ag
bT:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 16
	ga = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(aO)))
	gc = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	E = gb
	cT = gc
	cU = ge
	cV = gd
	goto bU
b2:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bv
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bw
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 16
	c0 = 0
	goto v
bV:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	cW = gl
	goto bW
bX:
	gn = m.G0
	bu = gn - 16
	m.G0 = bu
	if E == 0 {
		goto w
	}
	if E&3 != 0 {
		goto w
	}
	ac = E + 4
d:
	gp = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	gq = Fn6025(m, gp)
	a = m.M
	b = m.StepsLeft
	bv = 0
	aP = gq
	bw = bu + 15
	bx = bu
	goto bY
w:
	switch E {
	case 0:
		ac = 18731348
		goto d
	default:
	case 2:
		goto b3
	case 6:
		goto b4
	}
	if E&1 != 0 {
		goto b5
	}
	cX = 18732892
b6:
	ac = cX
	goto d
b4:
	ac = 18731344
	goto d
b3:
	ac = 18731340
	goto d
b5:
	cX = 18731276
	goto b6
bZ:
	m.StepsLeft = b - 1
	gs = Fn8399(m, aP, bw, 4621)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		goto b2
	}
	aQ = gs
	goto b0
b1:
	if aQ == 2 {
		by = bv
		goto x
	}
	cZ = aQ + 16
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+1)))
	if gv&32 == 0 {
		by = cZ
		goto x
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	by = gw
x:
	m.G0 = bx + 16
	c0 = by
	goto v
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bz
	aS = g + 32
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3962(m, ab, 16814112, aS)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		s = ab
		t = aS
		u = aI
		v = aa
		w = aJ
		x = aK
		y = aL
		z = aM
		A = 5
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	gM = *(*int32)(unsafe.Add(a, _consts[26]))
	aT = gM
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3962(m, aT, 16867637, 0)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		s = aT
		t = bA
		u = bB
		v = bC
		w = bD
		x = bE
		y = bF
		z = bG
		A = 6
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	gR = *(*int32)(unsafe.Add(a, _consts[26]))
	bK = gR
	goto au
av:
	m.StepsLeft = b - 1
	Fn3962(m, bK, 16996104, g)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		s = bK
		t = c3
		u = c4
		v = bH
		w = bI
		x = c5
		y = c6
		z = bJ
		A = 7
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	c9 = *(*int32)(unsafe.Add(a, uint32(c7+8)))
	m.G0 = g + 48
	if c8 != 0 {
		goto b7
	}
	da = 0 - c9
b8:
	m.StepsLeft = b
	return da
b7:
	da = c9
	goto b8
}
func Fn8007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bb, bc, bd, be, bf, s, bg, bh, bi, bj, bk, bl, bm, aD, d int32
	var q, w, x, y, g, bn, bo, bp, bq, br, bs, bt, f, bu, L, bv int32
	var aE, aF, bw, aG, aH, Z, N, O, bx, z, aI, aa, ab, ac, by, aJ int32
	var bz, bA, aK, A, bB, aL, bC, r, bD, aM, aN, aO, aP, P, c, B int32
	var bE, ad, ae, af, Q, bF, bG, aQ, bH, ag, bI, ah, R, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, S, bR, bS, bT, bU, bV, bW, bX, bY, aR, bZ int32
	var b0, aS, b1, b2, b3, b4, b5, b6, aT, b7, b8, b9, ca, cb, aU, cc int32
	var e, cd, aV, ce, T, C, ai, aj, ak, D, h, u, cf, cg, ch, E int32
	var ci, cj, ck, U, V, al, aW, am, an, ao, cl, cm, cn, F, G, H int32
	var I, J, K, co, cp, cq, aX, ap, aq, ar, as, at, cr, cs, W, ct int32
	var cu, cv, aY, au, av, aw, ax, ay, cw, cx, X, cy, cz, cA, aZ, a0 int32
	var a1, az, a2, a3, cB, a4, cC, cD, cE, cF, cG, a5, cH, cI, aA, a6 int32
	var cJ, cK, cL, cM, cN, cO, cP, a7, cQ, cR, Y, cS, aB, aC, cT, a8 int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, a9, c2, c3, c4, c5, c6, i, j int32
	var k, l, n, o, p, c7, c8, c9, da, db, dc, t, dd, de, df int32
	var ba, dg int64
	v = 0
	bb = m.G1
	if bb == 2 {
		goto e
	}
	aD = l0
	d = l1
	q = l2
	w = v
	x = v
	y = v
	g = v
f:
	bn = m.G1
	if bn == 2 {
		goto g
	}
	f = v
h:
	bu = m.G1
	if bu != 0 {
		goto i
	}
	L = base.B2i32(d == 0)
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	Z = L
	N = w
	O = x
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	ab = Z
	ac = y
n:
	by = m.G1
	aJ = 0
	if base.B2i32(by == aJ)|base.B2i32(f == aJ) != 0 {
		goto o
	}
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	aK = ab
	A = ac
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	P = aK
	c = N
	B = O
t:
	bE = m.G1
	if bE == 0 {
		goto u
	}
	af = P
	Q = q
v:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	ag = af
x:
	bI = m.G1
	if bI == 0 {
		goto y
	}
	ah = ag
	R = Q
z:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	e = A
B:
	cd = m.G1
	if cd == 0 {
		goto C
	}
	ak = ah
	D = R
	h = B
	u = g
D:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	E = ak
F:
	ci = m.G1
	if ci == 0 {
		goto G
	}
	am = E
	an = D
	ao = e
H:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	F = am
	G = an
	H = c
	I = h
	J = ao
	K = u
b:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	cq = m.G1
	if cq == 0 {
		goto N
	}
	aX = F
	ap = G
	aq = H
	ar = I
	as = J
	at = K
O:
	cr = m.G1
	if cr == 0 {
		goto P
	}
	W = aX
Q:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	aY = W
	au = ap
	av = aq
	aw = ar
	ax = as
	ay = at
U:
	cw = m.G1
	if cw == 0 {
		goto V
	}
	X = aY
W:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
Y:
	cA = m.G1
	if cA == 0 {
		goto Z
	}
	aZ = X
	a0 = au
	a1 = av
	az = aw
	a2 = ax
	a3 = ay
aa:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
ac:
	c6 = m.G1
	if c6 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 28
	bf = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aD = bg
	d = bm
	q = bh
	w = bi
	x = bj
	y = bk
	g = bl
	goto f
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = p
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 28
	m.StepsLeft = b
	return 0
g:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	f = bt
	goto h
i:
	L = aD
	goto j
k:
	if L != 0 {
		F = L
		G = q
		H = w
		I = x
		J = y
		K = g
		goto b
	}
	aE = d & 3
	if aE != 0 {
		F = aE
		G = q
		H = w
		I = x
		J = y
		K = g
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = base.B2i32(aF&31 != 12)
	if aF&31 != 12 {
		F = bw
		G = q
		H = w
		I = x
		J = y
		K = g
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	Z = aH
	N = aH
	O = aG
	goto l
m:
	z = Z
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = base.B2i32(z == 18078656)
	if z == 18078656 {
		aK = z
		A = aI
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if aa != 0 {
		z = aa
		goto ae
	}
	ab = aa
	ac = aI
	goto n
o:
	m.StepsLeft = b - 1
	Fn3988(m, N, 18078656)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		i = ab
		j = q
		k = N
		l = O
		n = ac
		o = g
		p = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aL = d + 20
	if O&1 == 0 {
		goto af
	}
	r = aL
ag:
	bD = *(*int32)(unsafe.Add(a, _consts[60]))
	ba = *(*int64)(unsafe.Add(a, uint32(bD+192)))
	aM = r + 8
	dg = *(*int64)(unsafe.Add(a, uint32(aM)))
	aN = base.B2i32(ba == dg)
	if aN == 0 {
		goto ah
	}
	aP = aN
ai:
	P = base.B2i32(q != 2)
	c = r
	B = aP
	goto t
af:
	bC = *(*int32)(unsafe.Add(a, uint32(aL)))
	r = bC
	goto ag
ah:
	aO = r + 4
	*(*int32)(unsafe.Add(a, uint32(aO))) = r
	*(*int64)(unsafe.Add(a, uint32(aM))) = ba
	*(*int32)(unsafe.Add(a, uint32(r+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = r
	aP = aO
	goto ai
u:
	if P != 0 {
		ah = P
		R = q
		goto z
	}
	ad = c + 28
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae != 0 {
		aX = ae
		ap = ad
		aq = c
		ar = B
		as = A
		at = g
		goto O
	}
	af = ae
	Q = ad
	goto v
w:
	m.StepsLeft = b - 1
	bG = Fn4506(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bH = m.G1
	if bH == aQ {
		i = af
		j = Q
		k = c
		l = B
		n = A
		o = g
		p = aQ
		goto a
	}
	ag = bG
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 8
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag
	m.StepsLeft = b
	return d
A:
	bK = m.G1
	if bK == 2 {
		goto aj
	}
	S = R
ak:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto al
	}
	aR = 0
am:
	if base.B2i32(bR == 0)|base.B2i32(aR == 0) != 0 {
		goto an
	}
	aS = S
ao:
	b1 = m.G1
	if b1 == 0 {
		aU = aS
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		i = ah
		j = R
		k = c
		l = B
		n = A
		o = g
		p = 2
		goto a
	}
	e = aU
	goto B
aj:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	S = bQ
	goto ak
ap:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + aT
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = S
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + aT
	aU = 0
	goto c
al:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aR = bY
	goto am
an:
	m.StepsLeft = b - 1
	bZ = Fn6063(m, S, 7, 16781379, 3457)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ap
	}
	aS = bZ
	goto ao
C:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV&8192 != 0 {
		goto aq
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e+12)))
	T = ce
ar:
	C = 8
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C < T {
		C = C << 1
		goto as
	}
	ai = c + 28
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 0 {
		aY = aj
		au = C
		av = c
		aw = T
		ax = e
		ay = ai
		goto U
	}
	ak = aj
	D = C
	h = T
	u = ai
	goto D
aq:
	T = int32(uint32(aV)>>15) & 127
	goto ar
E:
	m.StepsLeft = b - 1
	cg = Fn4506(m, D, 4)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		i = ak
		j = D
		k = c
		l = h
		n = e
		o = u
		p = 3
		goto a
	}
	E = cg
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = D
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cj&32 != 0 {
		goto at
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e+20)))
	U = ck
au:
	if 1073741824 <= uint32(h) {
		aZ = E
		a0 = U
		a1 = c
		az = h
		a2 = e
		a3 = u
		goto aa
	}
	if h == 0 {
		al = e
		goto d
	}
	V = h << 2
	if V == 0 {
		al = V
		goto d
	}
	base.MemoryCopy(m, E, U, V)
	al = V
d:
	aW = c + 20
	*(*int32)(unsafe.Add(a, uint32(aW))) = h
	am = aW
	an = U
	ao = al
	goto H
at:
	U = e + 12
	goto au
I:
	m.StepsLeft = b - 1
	Fn4513(m, d)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		i = am
		j = an
		k = c
		l = h
		n = ao
		o = u
		p = 4
		goto a
	}
	goto J
K:
	m.StepsLeft = b
	return d
L:
	m.StepsLeft = b - 1
	Fn3989(m, d, 16867270)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		i = F
		j = G
		k = H
		l = I
		n = J
		o = K
		p = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cs = *(*int32)(unsafe.Add(a, _consts[71]))
	W = cs
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3962(m, W, 16889519, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		i = W
		j = ap
		k = aq
		l = ar
		n = as
		o = at
		p = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cx = *(*int32)(unsafe.Add(a, _consts[71]))
	X = cx
	goto W
X:
	m.StepsLeft = b - 1
	Fn3962(m, X, 16889519, 0)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		i = X
		j = au
		k = av
		l = aw
		n = ax
		o = ay
		p = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	a4 = 0
	cC = m.G1
	if cC == 2 {
		goto av
	}
	aA = 4
	a6 = a4
aw:
	cJ = m.G1
	if cJ == 2 {
		goto ax
	}
	a7 = a4
ay:
	cQ = m.G1
	if cQ == 0 {
		goto az
	}
	aB = aA
	aC = a6
aA:
	cT = m.G1
	a8 = 0
	if base.B2i32(cT == a8)|base.B2i32(a7 == a8) != 0 {
		goto aB
	}
aC:
	cV = m.G1
	if cV == 0 {
		goto aD
	}
aE:
	c5 = m.G1
	if c5 == 1 {
		i = aZ
		j = a0
		k = a1
		l = az
		n = a2
		o = a3
		p = 8
		goto a
	}
	goto ac
av:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 8
	cG = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(a5)))
	cI = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	aA = cH
	a6 = cI
	goto aw
aF:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = aB
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = aC
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	goto aE
ax:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	a7 = cP
	goto ay
az:
	cR = m.G0
	Y = cR - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = az
	cS = *(*int32)(unsafe.Add(a, _consts[26]))
	aB = cS
	aC = Y
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3962(m, aB, 16957968, aC)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aF
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8053(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, b8, b9, ca, cb, cc, c, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, k, i, a2, at, au, av, aw, a3, a4, a5, a6, S, cp int32
	var cq, cr, cs, ct, cu, cv, j, cw, a7, a8, a9, ax, ba, cx, T, ay int32
	var az, aA, aB, cy, y, U, bb, bc, bd, aC, cz, be, aD, cA, aE, bf int32
	var cB, cC, aF, cD, bg, bh, bi, D, aG, z, A, f, cE, bj, bk, cF int32
	var cG, B, cH, bl, bm, cI, cJ, cK, V, W, cL, X, cM, cN, cO, cP int32
	var cQ, Y, cR, cS, cT, cU, Z, bn, bo, aH, cV, cW, cX, cY, cZ, c0 int32
	var c1, aI, c2, c3, bp, c4, aa, E, c5, bq, aJ, c6, c7, ab, c8, aK int32
	var c9, da, ac, db, aL, dc, dd, br, bs, de, bt, bu, bv, df, dg, dh int32
	var di, dj, dk, ad, dl, dm, dn, bw, bx, do, by, F, G, H, I, J int32
	var dp, l, n, o, aM, ae, af, ag, dq, dr, ah, ds, bz, bA, aN, dt int32
	var bB, K, L, N, O, du, dv, dw, bC, dx, dy, bD, dz, dA, aO, dB int32
	var bE, aP, aQ, aR, aS, dC, bF, dD, dE, bG, bH, bI, bJ, bK, dF, bL int32
	var bM, bN, aT, dG, bO, g, aU, ai, h, dH, dI, dJ, bP, bQ, dK, dL int32
	var aV, dM, bR, bS, bT, aW, C, dN, bU, dO, dP, P, dQ, dR, dS, bV int32
	var dT, dU, aj, ak, dV, al, dW, dX, dY, dZ, d0, am, d1, d2, d3, d4 int32
	var an, bW, bX, aX, d5, d6, d7, d8, d9, ea, eb, aY, ec, ed, bY, ee int32
	var ao, Q, ef, bZ, aZ, eg, eh, ap, ei, a0, ej, ek, aq, el, a1, em int32
	var en, b0, b1, eo, b2, b3, b4, ep, eq, er, es, et, eu, ar, ev, ew int32
	var ex, b5, ey, b6, as, p, R, ez, eA, eB, b7, eC, eD, q, r, s int32
	var t, u, v, w, x, eE, eF, eG, eH, eI, eJ, d, eK, eL, eM int32
	e = 0
	b8 = m.G1
	if b8 == 2 {
		goto j
	}
	k = l0
	i = l1
	a2 = e
	at = e
	au = e
	av = e
	aw = e
	a3 = e
	a4 = e
	a5 = e
	a6 = e
	S = e
k:
	cp = m.G1
	if cp == 2 {
		goto l
	}
	j = e
m:
	cw = m.G1
	if cw == 0 {
		goto n
	}
	T = a2
	ay = a3
	az = a4
	aA = a5
	aB = a6
o:
	cy = m.G1
	if cy == 0 {
		goto p
	}
	D = T
	aG = at
	z = au
	A = av
	f = aw
q:
	cE = m.G1
	bj = 0
	if base.B2i32(cE == bj)|base.B2i32(j == bj) != 0 {
		goto r
	}
	B = aG
s:
	cH = m.G1
	if cH == 0 {
		goto t
	}
	W = D
u:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	by = W
w:
	F = by
	G = B
	H = z
	I = A
	J = f
b:
	dp = m.G1
	if dp == 0 {
		goto x
	}
	l = H
	n = J
	o = S
y:
	aM = i
	ae = F
	af = G
	ag = I
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = m.G1
	if dq == 0 {
		goto z
	}
	ah = aM
A:
	ds = m.G1
	if ds == 0 {
		goto B
	}
	K = ah
	L = ae
	N = af
	O = ag
C:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
E:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	bD = L
G:
	dz = m.G1
	if dz == 0 {
		goto H
	}
	aP = K
	aQ = bD
	aR = N
	aS = O
I:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
	bG = aP
K:
	bH = bG
	bI = aQ
	bJ = aR
	bK = aS
L:
	dF = m.G1
	if dF == 0 {
		goto M
	}
	g = bH
	aU = bI
	ai = bJ
	h = bK
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	aW = aU
	C = ai
P:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(j == 5) != 0 {
		goto Q
	}
	P = aW
R:
	dQ = m.G1
	if dQ == 0 {
		goto S
	}
	ak = g
T:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
	b6 = ak
V:
	as = b6
	p = P
	R = C
c:
	ez = m.G1
	if ez == 0 {
		goto W
	}
d:
	eB = m.G1
	if eB == 0 {
		goto X
	}
Y:
	m.StepsLeft = b
	return
j:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 48
	cc = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = cd
	i = co
	a2 = ce
	at = cf
	au = cg
	av = ch
	aw = ci
	a3 = cj
	a4 = ck
	a5 = cl
	a6 = cm
	S = cn
	goto k
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = x
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = w
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 48
	m.StepsLeft = b
	return
l:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	j = cv
	goto m
n:
	a7 = 1
	a8 = i & a7
	a9 = a8 + a7
	ax = k + 160
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cx = a9 | ba&252
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(cx)
	T = base.B2i32(7 < uint32(i))
	ay = ax
	az = ba
	aA = a8
	aB = a9
	goto o
p:
	if T != 0 {
		F = T
		G = at
		H = au
		I = av
		J = aw
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+24)))
	U = *(*int32)(unsafe.Add(a, uint32(y+28)))
	bb = *(*int32)(unsafe.Add(a, uint32(U+180)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = 0
	aC = base.B2i32(bc&8192 == bd)
	if aC == bd {
		goto Z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	be = cz
aa:
	if be == 0 {
		goto ab
	}
	bf = U + 160
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	cC = cB & 127
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(cC)
	aF = y + 16
	cD = *(*int32)(unsafe.Add(a, uint32(aF)))
	bg = cD | 2
	*(*int32)(unsafe.Add(a, uint32(aF))) = bg
	bh = aF
	bi = bg
ac:
	D = y
	aG = bh
	z = bi
	A = aC
	f = U
	goto q
Z:
	be = int32(uint32(bc)>>15) & 127
	goto aa
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(y+16)))
	cA = *(*int32)(unsafe.Add(a, uint32(y+20)))
	aE = aD & (cA ^ -1)
	if aE != 0 {
		bh = aE
		bi = aD
		goto ac
	}
	F = y
	G = aE
	H = aD
	I = aC
	J = U
	goto b
r:
	bk = 1
	m.StepsLeft = b - 1
	cF = Fn7982(m, f, bk)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == bk {
		q = i
		r = D
		s = aG
		t = z
		u = A
		v = f
		w = S
		x = 0
		goto a
	}
	B = cF
	goto s
t:
	if B == 0 {
		goto ad
	}
ae:
	cJ = *(*int32)(unsafe.Add(a, uint32(f+248)))
	if cJ != 0 {
		goto af
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f+244)))
	V = cK
ag:
	if V == 2 {
		F = V
		G = B
		H = z
		I = A
		J = f
		goto b
	}
	W = V
	goto u
ad:
	bl = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bm = *(*int32)(unsafe.Add(a, uint32(D+20)))
	cI = base.B2i32(bl&(bm^-1)&10 == 0)
	if bl&(bm^-1)&10 == 0 {
		F = cI
		G = B
		H = z
		I = A
		J = f
		goto b
	}
	goto ae
af:
	V = 2
	goto ag
v:
	X = 0
	cM = m.G1
	if cM == 2 {
		goto ah
	}
	Z = W
	bn = X
	bo = X
	aH = X
ai:
	cV = m.G1
	if cV == 2 {
		goto aj
	}
	aI = X
ak:
	c2 = m.G1
	if c2 == 0 {
		goto al
	}
	aa = bn
	E = bo
am:
	c5 = m.G1
	bq = 0
	if base.B2i32(c5 == bq)|base.B2i32(aI == bq) != 0 {
		goto an
	}
	ab = aa
ao:
	c8 = m.G1
	if c8 != 0 {
		goto ap
	}
	aK = base.B2i32(ab != 10)
aq:
	c9 = m.G1
	if c9 == 0 {
		goto ar
	}
	ac = ab
as:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(aI == 1) != 0 {
		goto at
	}
	br = ac
au:
	bs = br
av:
	de = m.G1
	if de == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bx = 1
	do = m.G1
	if do == bx {
		q = i
		r = W
		s = B
		t = z
		u = A
		v = f
		w = S
		x = bx
		goto a
	}
	by = bw
	goto w
ah:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	cS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = cR
	bn = cU
	bo = cS
	aH = cT
	goto ai
g:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bv
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bu
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	bw = 0
	goto f
aj:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aI = c1
	goto ak
al:
	c3 = m.G0
	bp = c3 - 16
	m.G0 = bp
	c4 = *(*int32)(unsafe.Add(a, _consts[90]))
	aa = c4
	E = bp
	goto am
an:
	aJ = 0
	m.StepsLeft = b - 1
	c6 = Fn8731(m, Z, aa, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bt = aa
		bu = aH
		bv = aJ
		goto g
	}
	ab = c6
	goto ao
ap:
	aK = aH
	goto aq
ar:
	if aK != 0 {
		bs = ab
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	da = *(*int32)(unsafe.Add(a, _consts[91]))
	ac = da
	goto as
at:
	aL = 1
	m.StepsLeft = b - 1
	dc = Fn8594(m, Z, ac, aL, E)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == aL {
		bt = ac
		bu = aK
		bv = aL
		goto g
	}
	br = dc
	goto au
aw:
	m.G0 = E + 16
	bw = bs
	goto f
x:
	l = i & 4
	n = i & 2
	o = k + 24
	goto y
z:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if aB != dr&3 {
		goto d
	}
	ah = base.B2i32(aA == 0)
	goto A
B:
	if ah != 0 {
		aP = ah
		aQ = ae
		aR = af
		aS = ag
		goto I
	}
	bz = k + 12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	aN = bA + 176
	dt = *(*int32)(unsafe.Add(a, uint32(aN)))
	bB = dt + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bB
	K = bz
	L = bA
	N = aN
	O = bB
	goto C
D:
	m.StepsLeft = b - 1
	Fn7991(m, L)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		q = K
		r = L
		s = N
		t = l
		u = O
		v = n
		w = o
		x = 2
		goto a
	}
	goto E
F:
	bC = 0
	m.StepsLeft = b - 1
	dx = Fn9664(m, bC, bC)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		q = K
		r = L
		s = N
		t = l
		u = O
		v = n
		w = o
		x = 3
		goto a
	}
	bD = dx
	goto G
H:
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	aO = dA + 176
	dB = *(*int32)(unsafe.Add(a, uint32(aO)))
	bE = dB - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bE
	bH = aO
	bI = bE
	bJ = N
	bK = O
	goto L
J:
	bF = 0
	m.StepsLeft = b - 1
	dD = Fn9664(m, bF, bF)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		q = aP
		r = aQ
		s = aR
		t = l
		u = aS
		v = n
		w = o
		x = 4
		goto a
	}
	bG = dD
	goto K
M:
	if l != 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+180)))
	aT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if aT&8192 != 0 {
		goto ax
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	bO = dG
ay:
	g = bL
	aU = bO
	ai = aT
	h = bM
	goto N
ax:
	bO = int32(uint32(aT)>>15) & 127
	goto ay
O:
	if aU == 0 {
		goto az
	}
	bQ = h + 160
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	dL = dK & 127
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(dL)
	aV = g + 16
	dM = *(*int32)(unsafe.Add(a, uint32(aV)))
	bR = dM | 2
	*(*int32)(unsafe.Add(a, uint32(aV))) = bR
	bS = aV
	bT = bR
aA:
	aW = bS
	C = bT
	goto P
az:
	dI = *(*int32)(unsafe.Add(a, uint32(g+16)))
	dJ = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bP = dI & (dJ ^ -1)
	if bP != 0 {
		bS = bP
		bT = ai
		goto aA
	}
	as = g
	p = 0
	R = ai
	goto c
Q:
	bU = 1
	m.StepsLeft = b - 1
	dO = Fn7982(m, h, bU)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bU {
		q = g
		r = aW
		s = C
		t = l
		u = h
		v = n
		w = o
		x = 5
		goto a
	}
	P = dO
	goto R
S:
	if P != 0 {
		goto aB
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g+16)))
	dS = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bV = dR & (dS ^ -1) & 10
	if bV == 0 {
		as = bV
		p = 0
		R = C
		goto c
	}
aB:
	dT = *(*int32)(unsafe.Add(a, uint32(h+248)))
	if dT != 0 {
		goto aC
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h+244)))
	aj = dU
aD:
	if aj == 2 {
		as = aj
		p = P
		R = C
		goto c
	}
	ak = aj
	goto T
aC:
	aj = 2
	goto aD
U:
	al = 0
	dW = m.G1
	if dW == 2 {
		goto aE
	}
	an = ak
	bW = al
	bX = al
	aX = al
aF:
	d5 = m.G1
	if d5 == 2 {
		goto aG
	}
	aY = al
aH:
	ec = m.G1
	if ec == 0 {
		goto aI
	}
	ao = bW
	Q = bX
aJ:
	ef = m.G1
	bZ = 0
	if base.B2i32(ef == bZ)|base.B2i32(aY == bZ) != 0 {
		goto aK
	}
	ap = ao
aL:
	ei = m.G1
	if ei != 0 {
		goto aM
	}
	a0 = base.B2i32(ap != 10)
aN:
	ej = m.G1
	if ej == 0 {
		goto aO
	}
	aq = ap
aP:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(aY == 1) != 0 {
		goto aQ
	}
	b0 = aq
aR:
	b1 = b0
aS:
	eo = m.G1
	if eo == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ey = m.G1
	if ey == 1 {
		q = ak
		r = P
		s = C
		t = l
		u = h
		v = n
		w = o
		x = 6
		goto a
	}
	b6 = b5
	goto V
aE:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(am)))
	d2 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = d1
	bW = d4
	bX = d2
	aX = d3
	goto aF
i:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = b4
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b3
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 16
	b5 = 0
	goto h
aG:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aY = eb
	goto aH
aI:
	ed = m.G0
	bY = ed - 16
	m.G0 = bY
	ee = *(*int32)(unsafe.Add(a, _consts[90]))
	ao = ee
	Q = bY
	goto aJ
aK:
	aZ = 0
	m.StepsLeft = b - 1
	eg = Fn8731(m, an, ao, aZ, aZ)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		b2 = ao
		b3 = aX
		b4 = aZ
		goto i
	}
	ap = eg
	goto aL
aM:
	a0 = aX
	goto aN
aO:
	if a0 != 0 {
		b1 = ap
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	ek = *(*int32)(unsafe.Add(a, _consts[91]))
	aq = ek
	goto aP
aQ:
	a1 = 1
	m.StepsLeft = b - 1
	em = Fn8594(m, an, aq, a1, Q)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == a1 {
		b2 = aq
		b3 = a0
		b4 = a1
		goto i
	}
	b0 = em
	goto aR
aT:
	m.G0 = Q + 16
	b5 = b1
	goto h
W:
	if n != 0 {
		aM = as
		ae = p
		af = R
		ag = h
		goto e
	}
	eA = base.B2i32(p == 0)
	if p == 0 {
		aM = eA
		ae = p
		af = R
		ag = h
		goto e
	}
	goto d
X:
	b7 = k + 160
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	eD = eC&252 | az&3
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(eD)
	goto Y
}
func Fn8354(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cu, cv, cw, cx, cy, z, cz, cA, cB, cC, cD, cE, p, F, a7 int32
	var G, H, e, cF, cG, cH, cI, cJ, cK, cL, f, cM, A, cN, cO, a8 int32
	var a9, B, ay, C, cP, I, ba, az, aA, aB, cQ, bb, cR, cS, bc, q int32
	var cT, bd, cU, J, be, d, aC, cV, bf, cW, cX, cY, cZ, c0, bg, c1 int32
	var c2, Z, bh, c3, c4, c5, c6, c7, c8, c9, bi, da, db, aD, dc, bj int32
	var dd, de, bk, df, dg, dh, di, dj, dk, dl, bl, dm, dn, do, bm, bn int32
	var dp, c, dq, bo, dr, s, t, ds, dt, du, dv, dw, dx, dy, dz, bp int32
	var bq, br, bs, aE, dA, aF, dB, dC, dD, dE, dF, aG, dG, dH, dI, K int32
	var bt, bu, dJ, dK, dL, dM, dN, dO, dP, bv, dQ, bw, dR, aa, ab, dS int32
	var bx, aH, dT, dU, u, dV, aI, by, dW, bz, bA, dX, dY, dZ, d0, d1 int32
	var d2, aJ, d3, d4, d5, bB, d6, bC, r, o, d7, d8, d9, bD, ea, eb int32
	var bE, L, N, ec, bF, ed, ac, ee, ef, eg, eh, ei, ad, ej, ek, el int32
	var em, ae, aK, aL, aM, en, eo, ep, eq, er, es, et, aN, eu, ev, af int32
	var ew, bG, bH, ex, ey, O, ez, eA, eB, eC, aO, aP, aQ, eD, eE, bI int32
	var eF, bJ, eG, bK, bL, bM, bN, bO, eH, eI, eJ, eK, eL, eM, ag, eN int32
	var eO, eP, bP, eQ, ah, eR, bQ, eS, bR, eT, bS, P, Q, eU, bT, eV int32
	var ai, eW, eX, eY, eZ, e0, aj, e1, e2, e3, e4, ak, aR, aS, aT, e5 int32
	var e6, e7, e8, e9, fa, fb, aU, fc, fd, al, fe, bU, bV, ff, fg, R int32
	var fh, fi, fj, fk, aV, aW, aX, fl, fm, bW, fn, bX, fo, bY, bZ, b0 int32
	var b1, b2, fp, fq, fr, fs, ft, fu, am, fv, fw, fx, b3, fy, an, fz int32
	var fA, b4, fB, b5, b6, S, v, ao, fC, b7, fD, w, x, fE, aY, fF int32
	var fG, fH, fI, fJ, ap, fK, fL, fM, fN, aq, aZ, b8, b9, fO, fP, fQ int32
	var fR, fS, fT, fU, ca, fV, fW, fX, a0, a1, fY, cb, fZ, f0, cc, f1 int32
	var f2, f3, f4, f5, f6, f7, ar, f8, f9, ga, cd, gb, as, gc, gd, ge int32
	var gf, gg, gh, at, T, gi, a2, gj, gk, gl, gm, gn, au, gp, gq, gr int32
	var gs, av, a3, ce, cf, gt, gu, gv, gw, gx, gy, gz, cg, gA, gB, gC int32
	var a4, a5, gD, ch, gE, gF, ci, gG, gH, gI, gJ, gK, gL, gM, aw, gN int32
	var gO, gP, cj, gQ, ax, gR, gS, ck, cl, cm, cn, gT, D, U, V, W int32
	var X, Y, gU, gV, gW, co, cp, cq, cr, cs, ct, gX, gY, a6, gZ, g0 int32
	var g1, g, h, i, j, k, l, n, g2, g3, g4, g5, g6, g7, E, g8 int32
	var g9, ha int32
	y = 0
	cu = m.G1
	if cu == 2 {
		goto l
	}
	p = l0
	F = y
	a7 = y
	G = y
	H = y
	e = y
m:
	cF = m.G1
	if cF == 2 {
		goto n
	}
	f = y
o:
	cM = m.G1
	if cM != 0 {
		goto p
	}
	A = base.B2i32(p == 0)
q:
	cN = m.G1
	if cN == 0 {
		goto r
	}
	B = F
	ay = A
	C = G
s:
	cP = m.G1
	if cP == 0 {
		goto t
	}
	aA = ay
	aB = H
u:
	cQ = m.G1
	bb = 0
	if base.B2i32(cQ == bb)|base.B2i32(f == bb) != 0 {
		goto v
	}
w:
	cS = m.G1
	if cS == 0 {
		goto x
	}
	bc = aA
	q = aB
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	d = p
	aC = bc
A:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	c = aC
C:
	dq = m.G1
	if dq == 0 {
		goto D
	}
	s = B
	t = C
E:
	ds = m.G1
	if ds == 0 {
		goto F
	}
	aE = s
G:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	bC = t
I:
	r = aE
	o = bC
b:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	eb = m.G1
	if eb == 0 {
		goto N
	}
	L = r
	N = o
O:
	ec = m.G1
	if L != 0 {
		goto P
	}
	bF = 1
Q:
	if bF != 0 {
		goto R
	}
	bR = L
S:
	eT = m.G1
	if eT == 0 {
		goto T
	}
	P = bR
	Q = N
U:
	eU = m.G1
	if P != 0 {
		goto V
	}
	bT = 1
W:
	if bT != 0 {
		goto X
	}
	b4 = P
Y:
	fB = m.G1
	if fB == 0 {
		goto Z
	}
	S = b4
	v = Q
	ao = q
aa:
	fC = m.G1
	if fC == 0 {
		goto ab
	}
	w = ao
	x = e
ac:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 9) != 0 {
		goto ad
	}
	as = S
ae:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(f == 10) != 0 {
		goto af
	}
ag:
	ge = m.G1
	if ge == 0 {
		goto ah
	}
	at = d
	T = as
ai:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 11) != 0 {
		goto aj
	}
	ax = at
ak:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(f == 12) != 0 {
		goto al
	}
am:
	ck = ax
	cl = T
	cm = w
	cn = x
an:
	gT = m.G1
	if gT == 0 {
		goto ao
	}
	D = ck
	U = cl
	V = c
	W = v
	X = cm
	Y = cn
c:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 13) != 0 {
		goto ap
	}
aq:
	gW = m.G1
	if gW == 0 {
		goto ar
	}
	co = D
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
as:
	gX = m.G1
	if gX == 0 {
		goto at
	}
	a6 = co
au:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(f == 14) != 0 {
		goto av
	}
aw:
	g1 = m.G1
	if g1 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 24
	cy = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	cA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	p = cz
	F = cE
	a7 = cB
	G = cA
	H = cC
	e = cD
	goto m
a:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = n
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 24
	m.StepsLeft = b
	return 0
n:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	f = cL
	goto o
p:
	A = a7
	goto q
r:
	if A != 0 {
		D = p
		U = F
		V = A
		W = G
		X = H
		Y = e
		goto c
	}
	if p&3 != 0 {
		D = p
		U = F
		V = A
		W = G
		X = H
		Y = e
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if cO&31 != 12 {
		D = p
		U = F
		V = A
		W = G
		X = H
		Y = e
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	a9 = a8 & -2
	B = a9
	ay = a9
	C = a8
	goto s
t:
	I = ay
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = base.B2i32(I == 18081392)
	if I == 18081392 {
		bc = I
		q = ba
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if az != 0 {
		I = az
		goto ay
	}
	aA = az
	aB = ba
	goto u
v:
	m.StepsLeft = b - 1
	Fn3988(m, B, 18081392)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = p
		h = B
		i = aA
		j = C
		k = aB
		l = e
		n = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bd = p + 20
	if C&1 == 0 {
		goto az
	}
	J = bd
aA:
	be = base.B2i32(J == 0)
	if J == 0 {
		co = J
		cp = B
		cq = be
		cr = C
		cs = q
		ct = e
		goto as
	}
	d = J
	aC = be
	goto A
az:
	cU = *(*int32)(unsafe.Add(a, uint32(bd)))
	J = cU
	goto aA
B:
	bf = 0
	cW = m.G1
	if cW == 2 {
		goto aB
	}
	Z = 5
	bh = bf
aC:
	c3 = m.G1
	if c3 == 2 {
		goto aD
	}
	bi = bf
aE:
	da = m.G1
	if da == 0 {
		goto aF
	}
	aD = bh
aG:
	dc = m.G1
	bj = 0
	if base.B2i32(dc == bj)|base.B2i32(bi == bj) != 0 {
		goto aH
	}
	bk = Z
aI:
	df = m.G1
	if df == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bn = 1
	dp = m.G1
	if dp == bn {
		g = d
		h = B
		i = aC
		j = C
		k = q
		l = e
		n = bn
		goto a
	}
	c = bm
	goto C
aB:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Z = c1
	bh = c2
	goto aC
aK:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = Z
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aD
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	bm = 0
	goto d
aD:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bi = c9
	goto aE
aF:
	db = *(*int32)(unsafe.Add(a, _consts[42]))
	aD = db
	goto aG
aH:
	m.StepsLeft = b - 1
	dd = Fn3032(m, aD, Z)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aK
	}
	bk = dd
	goto aI
aJ:
	bm = bk
	goto d
D:
	bo = d + 72
	dr = *(*int32)(unsafe.Add(a, uint32(bo)))
	s = bo
	t = dr
	goto E
F:
	switch t {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
		goto aP
	case 5:
		goto aQ
	case 6:
		goto aR
	default:
	}
	bp = 0
	bq = base.B2i32(t+1073741824 < bp)
	if bq == bp {
		goto aS
	}
	aE = bq
	goto G
aQ:
	dz = *(*int32)(unsafe.Add(a, _consts[92]))
	r = s
	o = dz
	goto b
aP:
	dy = *(*int32)(unsafe.Add(a, _consts[93]))
	r = s
	o = dy
	goto b
aO:
	dx = *(*int32)(unsafe.Add(a, _consts[94]))
	r = s
	o = dx
	goto b
aN:
	dw = *(*int32)(unsafe.Add(a, _consts[95]))
	r = s
	o = dw
	goto b
aM:
	dv = *(*int32)(unsafe.Add(a, _consts[96]))
	r = s
	o = dv
	goto b
aR:
	du = *(*int32)(unsafe.Add(a, _consts[97]))
	r = s
	o = du
	goto b
aL:
	dt = *(*int32)(unsafe.Add(a, _consts[98]))
	r = s
	o = dt
	goto b
aS:
	br = 1
	bs = t << (uint(br) % 32)
	r = bs
	o = bs | br
	goto b
H:
	aF = 0
	dB = m.G1
	if dB == 2 {
		goto aT
	}
	K = t
	bt = aF
	bu = aF
aU:
	dJ = m.G1
	if dJ == 2 {
		goto aV
	}
	bv = aF
aW:
	dQ = m.G1
	if dQ == 0 {
		goto aX
	}
	aa = bt
	ab = bu
aY:
	dS = m.G1
	bx = 0
	if base.B2i32(dS == bx)|base.B2i32(bv == bx) != 0 {
		goto aZ
	}
	u = aa
a0:
	dV = m.G1
	if dV == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d6 = m.G1
	if d6 == 1 {
		g = d
		h = aE
		i = c
		j = t
		k = q
		l = e
		n = 2
		goto a
	}
	bC = bB
	goto I
aT:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 12
	dF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(aG)))
	dH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	K = dG
	bt = dH
	bu = dI
	goto aU
a2:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = K
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = ab
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	bB = 0
	goto e
aV:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bv = dP
	goto aW
aX:
	bw = K >> 31
	dR = *(*int32)(unsafe.Add(a, _consts[66]))
	aa = dR
	ab = bw ^ K - bw
	goto aY
aZ:
	aH = 1
	m.StepsLeft = b - 1
	dT = Fn3221(m, aa, aH, aH)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == aH {
		goto a2
	}
	u = dT
	goto a0
a1:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI&16384 != 0 {
		goto a3
	}
	dW = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = ab
	bz = aI
	bA = 1
a4:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = bA
	if K < 0 {
		goto a5
	}
a6:
	bB = u
	goto e
a3:
	by = aI&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	bz = by
	bA = ab
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(u))) = bz & -8193
	goto a6
J:
	m.StepsLeft = b - 1
	Fn3044(m, c, 0, o)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		g = d
		h = r
		i = c
		j = o
		k = q
		l = e
		n = 3
		goto a
	}
	goto K
L:
	bD = 4
	m.StepsLeft = b - 1
	Fn3044(m, c, bD, 2)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		g = d
		h = r
		i = c
		j = o
		k = q
		l = e
		n = bD
		goto a
	}
	goto M
N:
	bE = *(*int32)(unsafe.Add(a, uint32(d+80)))
	L = base.B2i32(bE == 0)
	N = bE
	goto O
P:
	bF = ec
	goto Q
R:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 5) != 0 {
		goto a7
	}
	ah = L
a8:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 6) != 0 {
		goto a9
	}
ba:
	bR = ah
	goto S
a7:
	ac = 0
	ee = m.G1
	if ee == 2 {
		goto bb
	}
	ae = N
	aK = ac
	aL = ac
	aM = ac
bc:
	en = m.G1
	if en == 2 {
		goto bd
	}
	aN = ac
be:
	eu = m.G1
	if eu == 0 {
		goto bf
	}
	af = ae
bg:
	ew = m.G1
	bG = 0
	if base.B2i32(ew == bG)|base.B2i32(aN == bG) != 0 {
		goto bh
	}
bi:
	ey = m.G1
	if ey == 0 {
		goto bj
	}
	O = af
bk:
	ez = m.G1
	if ez == 0 {
		goto bl
	}
	aO = aK
	aP = aL
	aQ = aM
bm:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(aN == 1) != 0 {
		goto bn
	}
	bJ = O
bo:
	eG = m.G1
	if eG == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eQ = m.G1
	if eQ == 1 {
		g = d
		h = L
		i = c
		j = N
		k = q
		l = e
		n = 5
		goto a
	}
	ah = bP
	goto a8
bb:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	em = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ej
	aK = em
	aL = ek
	aM = el
	goto bc
g:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bO
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bK
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bL
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bP = 0
	goto f
bd:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aN = et
	goto be
bf:
	if ae != 0 {
		O = ae
		goto bk
	}
	ev = *(*int32)(unsafe.Add(a, _consts[26]))
	af = ev
	goto bg
bh:
	bH = 0
	m.StepsLeft = b - 1
	Fn3962(m, af, 16845058, bH)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bK = af
		bL = aK
		bM = aL
		bN = aM
		bO = bH
		goto g
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	eA = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	eB = Fn9825(m, O)
	a = m.M
	b = m.StepsLeft
	eC = *(*int32)(unsafe.Add(a, _consts[12]))
	aO = eB
	aP = eC
	aQ = eA
	goto bm
bn:
	m.StepsLeft = b - 1
	eE = Fn7496(m, aQ, O, aO, aP)
	a = m.M
	b = m.StepsLeft
	bI = 1
	eF = m.G1
	if eF == bI {
		bK = O
		bL = aO
		bM = aP
		bN = aQ
		bO = bI
		goto g
	}
	bJ = eE
	goto bo
bp:
	bP = bJ
	goto f
a9:
	bQ = 1
	m.StepsLeft = b - 1
	Fn3044(m, c, bQ, ah)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == bQ {
		g = d
		h = ah
		i = c
		j = N
		k = q
		l = e
		n = 6
		goto a
	}
	goto ba
T:
	bS = *(*int32)(unsafe.Add(a, uint32(d+84)))
	P = base.B2i32(bS == 0)
	Q = bS
	goto U
V:
	bT = eU
	goto W
X:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 7) != 0 {
		goto bq
	}
	an = P
br:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 8) != 0 {
		goto bs
	}
bt:
	b4 = an
	goto Y
bq:
	ai = 0
	eW = m.G1
	if eW == 2 {
		goto bu
	}
	ak = Q
	aR = ai
	aS = ai
	aT = ai
bv:
	e5 = m.G1
	if e5 == 2 {
		goto bw
	}
	aU = ai
bx:
	fc = m.G1
	if fc == 0 {
		goto by
	}
	al = ak
bz:
	fe = m.G1
	bU = 0
	if base.B2i32(fe == bU)|base.B2i32(aU == bU) != 0 {
		goto bA
	}
bB:
	fg = m.G1
	if fg == 0 {
		goto bC
	}
	R = al
bD:
	fh = m.G1
	if fh == 0 {
		goto bE
	}
	aV = aR
	aW = aS
	aX = aT
bF:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(aU == 1) != 0 {
		goto bG
	}
	bX = R
bH:
	fo = m.G1
	if fo == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fy = m.G1
	if fy == 1 {
		g = d
		h = P
		i = c
		j = Q
		k = q
		l = e
		n = 7
		goto a
	}
	an = b3
	goto br
bu:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 16
	e0 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = e1
	aR = e4
	aS = e2
	aT = e3
	goto bv
i:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = b2
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bY
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bZ
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 16
	b3 = 0
	goto h
bw:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	aU = fb
	goto bx
by:
	if ak != 0 {
		R = ak
		goto bD
	}
	fd = *(*int32)(unsafe.Add(a, _consts[26]))
	al = fd
	goto bz
bA:
	bV = 0
	m.StepsLeft = b - 1
	Fn3962(m, al, 16845058, bV)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		bY = al
		bZ = aR
		b0 = aS
		b1 = aT
		b2 = bV
		goto i
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	fi = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	fj = Fn9825(m, R)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, _consts[12]))
	aV = fj
	aW = fk
	aX = fi
	goto bF
bG:
	m.StepsLeft = b - 1
	fm = Fn7496(m, aX, R, aV, aW)
	a = m.M
	b = m.StepsLeft
	bW = 1
	fn = m.G1
	if fn == bW {
		bY = R
		bZ = aV
		b0 = aW
		b1 = aX
		b2 = bW
		goto i
	}
	bX = fm
	goto bH
bI:
	b3 = bX
	goto h
bs:
	m.StepsLeft = b - 1
	Fn3044(m, c, 2, an)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		g = d
		h = an
		i = c
		j = Q
		k = q
		l = e
		n = 8
		goto a
	}
	goto bt
Z:
	b5 = d + 88
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	S = b6
	v = b5
	ao = base.B2i32(b6 == 0)
	goto aa
ab:
	if ao != 0 {
		ck = d
		cl = S
		cm = ao
		cn = e
		goto an
	}
	b7 = d + 92
	fD = *(*int32)(unsafe.Add(a, uint32(b7)))
	w = b7
	x = fD
	goto ac
ad:
	aY = 0
	fF = m.G1
	if fF == 2 {
		goto bJ
	}
	aq = S
	aZ = x
	b8 = aY
	b9 = aY
bK:
	fO = m.G1
	if fO == 2 {
		goto bL
	}
	ca = aY
bM:
	fV = m.G1
	if fV == 0 {
		goto bN
	}
	a0 = b8
	a1 = b9
bO:
	fY = m.G1
	cb = 0
	if base.B2i32(fY == cb)|base.B2i32(ca == cb) != 0 {
		goto bP
	}
	cc = aq
bQ:
	f1 = m.G1
	if f1 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gb = m.G1
	if gb == 1 {
		g = d
		h = S
		i = c
		j = v
		k = w
		l = x
		n = 9
		goto a
	}
	as = cd
	goto ae
bJ:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 16
	fJ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(ap)))
	fL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = fK
	aZ = fL
	b8 = fN
	b9 = fM
	goto bK
bS:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 16
	cd = 0
	goto j
bL:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ca = fU
	goto bM
bN:
	fW = *(*int32)(unsafe.Add(a, _consts[12]))
	fX = *(*int32)(unsafe.Add(a, _consts[13]))
	a0 = fX
	a1 = fW
	goto bO
bP:
	m.StepsLeft = b - 1
	fZ = Fn7496(m, a0, aq, aZ, a1)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bS
	}
	cc = fZ
	goto bQ
bR:
	cd = cc
	goto j
af:
	m.StepsLeft = b - 1
	Fn3044(m, c, 3, as)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		g = d
		h = as
		i = c
		j = v
		k = w
		l = x
		n = 10
		goto a
	}
	goto ag
ah:
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	gg = *(*int32)(unsafe.Add(a, uint32(w)))
	gh = *(*int32)(unsafe.Add(a, uint32(d+96)))
	at = gh
	T = gf + gg
	goto ai
aj:
	a2 = 0
	gj = m.G1
	if gj == 2 {
		goto bT
	}
	av = T
	a3 = at
	ce = a2
	cf = a2
bU:
	gt = m.G1
	if gt == 2 {
		goto bV
	}
	cg = a2
bW:
	gA = m.G1
	if gA == 0 {
		goto bX
	}
	a4 = ce
	a5 = cf
bY:
	gD = m.G1
	ch = 0
	if base.B2i32(gD == ch)|base.B2i32(cg == ch) != 0 {
		goto bZ
	}
	ci = av
b0:
	gG = m.G1
	if gG == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gQ = m.G1
	if gQ == 1 {
		g = at
		h = T
		i = c
		j = v
		k = w
		l = x
		n = 11
		goto a
	}
	ax = cj
	goto ak
bT:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 16
	gn = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(au)))
	gq = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = gp
	a3 = gq
	ce = gs
	cf = gr
	goto bU
b2:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a4
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 16
	cj = 0
	goto k
bV:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	cg = gz
	goto bW
bX:
	gB = *(*int32)(unsafe.Add(a, _consts[12]))
	gC = *(*int32)(unsafe.Add(a, _consts[13]))
	a4 = gC
	a5 = gB
	goto bY
bZ:
	m.StepsLeft = b - 1
	gE = Fn7496(m, a4, av, a3, a5)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto b2
	}
	ci = gE
	goto b0
b1:
	cj = ci
	goto k
al:
	m.StepsLeft = b - 1
	Fn3044(m, c, 4, ax)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		g = ax
		h = T
		i = c
		j = v
		k = w
		l = x
		n = 12
		goto a
	}
	goto am
ao:
	m.StepsLeft = b
	return c
ap:
	m.StepsLeft = b - 1
	Fn3989(m, D, 16783886)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		g = D
		h = U
		i = V
		j = W
		k = X
		l = Y
		n = 13
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	gY = *(*int32)(unsafe.Add(a, _consts[51]))
	a6 = gY
	goto au
av:
	m.StepsLeft = b - 1
	Fn3962(m, a6, 16826011, 0)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		g = a6
		h = cp
		i = cq
		j = cr
		k = cs
		l = ct
		n = 14
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8433(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, da, db, dc, dd, de, r, df, dg, dh, di, dj, dk, dl, s, E int32
	var bS, bT, a4, bU, p, dm, dn, do, dp, dq, dr, ds, e, dt, du, bV int32
	var c, ab, ac, dv, dw, a5, dx, a6, F, bW, ad, a7, d, G, x, dy int32
	var bX, dz, dA, q, dB, bY, a8, dC, H, dD, dE, dF, dG, dH, I, dI int32
	var dJ, dK, dL, dM, ae, bZ, a9, b0, ba, dN, dO, dP, dQ, dR, dS, dT int32
	var bb, dU, dV, b1, dW, af, t, dX, ag, dY, b2, dZ, b3, d0, d1, d2 int32
	var d3, b4, b5, ah, bc, bd, d4, d5, d6, ai, d7, b6, d8, b7, d9, ea int32
	var eb, b8, b9, ca, cb, ec, ed, ee, ef, eg, eh, J, ei, ej, ek, cc int32
	var cd, el, u, em, en, K, be, aj, eo, ce, cf, cg, L, N, O, ch int32
	var ak, ep, eq, P, er, ci, Q, cj, ck, cl, cm, cn, al, co, cp, cq int32
	var cr, cs, ct, am, bf, bg, bh, es, cu, et, eu, bi, ev, bj, bk, bl int32
	var an, ew, bm, cv, ex, R, ao, ap, aq, ar, as, ey, cw, ez, eA, cx int32
	var bn, at, au, av, aw, eB, eC, y, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var ax, eL, eM, eN, eO, eP, eQ, eR, eS, cy, eT, eU, cz, eV, eW, eX int32
	var eY, eZ, e0, cA, e1, e2, e3, e4, e5, cB, e6, ay, e7, e8, cC, e9 int32
	var fa, fb, fc, fd, az, fe, ff, fg, fh, aA, aB, aC, cD, fi, fj, fk int32
	var fl, fm, fn, fo, aD, fp, fq, bo, S, fr, cE, fs, ft, bp, fu, fv int32
	var aE, aF, fw, fx, cF, fy, bq, fz, fA, fB, br, bs, bt, fC, fD, fE int32
	var fF, fG, fH, aG, fI, fJ, fK, fL, fM, z, bu, aH, aI, aJ, aK, fN int32
	var fO, fP, fQ, fR, fS, fT, fU, aL, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var cG, f3, f4, cH, f5, f6, f7, f8, f9, ga, cI, gb, gc, gd, ge, gf int32
	var cJ, gg, bv, gh, aM, gi, cK, gj, gk, gl, gm, gn, aN, gp, gq, gr int32
	var gs, aO, aP, aQ, cL, gt, gu, gv, gw, gx, gy, gz, aR, gA, gB, bw int32
	var T, gC, cM, gD, gE, bx, gF, gG, gH, aS, aT, gI, gJ, cN, gK, by int32
	var gL, gM, gN, bz, bA, bB, gO, gP, gQ, gR, gS, gT, aU, gU, gV, gW int32
	var gX, gY, aV, bC, f, bD, aW, bE, bF, gZ, A, g0, g1, g2, g3, g4 int32
	var U, g5, g6, g7, g8, g9, cO, cP, cQ, bG, aX, ha, hb, hc, hd, he int32
	var hf, hg, aY, hh, hi, cR, hj, hk, V, aZ, a0, hl, cS, hm, cT, hn int32
	var ho, bH, hp, a1, hq, cU, a2, hr, hs, cV, ht, W, hu, cW, cX, bI int32
	var bJ, hv, hw, hx, cY, hy, cZ, hz, bK, bL, bM, bN, hA, hB, hC, hD int32
	var hE, hF, X, hG, hH, hI, c0, hJ, B, hK, hL, bO, c1, Y, c2, c3 int32
	var hM, hN, hO, Z, a3, hP, hQ, hR, c4, hS, hT, c5, hU, bP, bQ, aa int32
	var c6, c7, hV, hW, bR, c8, c9, hX, C, D, hY, g, h, i, j, k int32
	var l, n, o, hZ, h0, h1, h2, h3, h4, v, h5, h6, h7 int32
	w = 0
	da = m.G1
	if da == 2 {
		goto n
	}
	s = l0
	E = l1
	bS = w
	bT = w
	a4 = w
	bU = w
	p = w
o:
	dm = m.G1
	if dm == 2 {
		goto p
	}
	e = w
q:
	dt = m.G1
	if dt == 0 {
		goto r
	}
	c = bS
	ab = bT
	ac = bU
s:
	dv = m.G1
	if dv == 0 {
		goto t
	}
	ad = s
	a7 = E
	d = ab
	G = a4
	x = ac
u:
	dy = m.G1
	bX = 0
	if base.B2i32(dy == bX)|base.B2i32(e == bX) != 0 {
		goto v
	}
	q = ad
w:
	dB = m.G1
	if dB == 0 {
		goto x
	}
	a8 = a7
y:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	u = G
A:
	em = m.G1
	if em == 0 {
		goto B
	}
	ce = q
	cf = a8
	cg = x
	L = p
C:
	N = ce
	O = cf
	ch = u
	ak = cg
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = m.G1
	if ep == 0 {
		goto E
	}
	P = ch
F:
	er = m.G1
	if er == 0 {
		goto G
	}
	am = N
	bf = O
	bg = P
	bh = ak
H:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	bi = bh
J:
	ev = m.G1
	if ev == 0 {
		C = c
		D = bi
		goto b
	}
	bj = am
	bk = bf
	bl = bg
	an = bi
K:
	ew = m.G1
	if ew == 0 {
		goto L
	}
	cv = bk
M:
	ex = m.G1
	if ex == 0 {
		C = c
		D = an
		goto b
	}
	R = bj
	ao = cv
	ap = d
	aq = bl
	ar = an
	as = L
f:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
O:
	eA = m.G1
	if eA == 0 {
		goto P
	}
	cx = R
	bn = ao
	at = ap
	au = aq
	av = ar
	aw = as
Q:
	eB = m.G1
	if eB == 0 {
		goto R
	}
	y = cx
S:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 4) != 0 {
		goto T
	}
	ay = bn
U:
	e7 = m.G1
	if e7 == 0 {
		goto V
	}
W:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
Y:
	fM = m.G1
	if fM == 0 {
		goto Z
	}
	z = y
	bu = ay
	aH = at
	aI = au
	aJ = av
	aK = aw
aa:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
	bv = bu
ac:
	gh = m.G1
	if gh == 0 {
		goto ad
	}
	aM = bv
ae:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
ag:
	gY = m.G1
	if gY == 0 {
		goto ah
	}
	aV = z
	bC = aM
	f = c
	bD = aH
	aW = aI
	bE = aJ
	bF = aK
ai:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
	B = bE
ak:
	hK = m.G1
	hL = m.G1
	if hL != 0 {
		goto al
	}
	bO = base.B2i32(aV == 0)
am:
	if bO != 0 {
		goto an
	}
	c1 = 1
ao:
	if c1 != 0 {
		goto ap
	}
aq:
	hT = m.G1
	if hT == 0 {
		goto ar
	}
as:
	C = f
	D = B
b:
	hY = m.G1
	if hY == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 28
	de = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	dg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	di = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = df
	E = dl
	bS = dg
	bT = dh
	a4 = di
	bU = dj
	p = dk
	goto o
a:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = o
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 28
	m.StepsLeft = b
	return 0
p:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	e = ds
	goto q
r:
	du = m.G0
	bV = du + -64
	m.G0 = bV
	c = bV
	ab = base.B2i32(s <= 0)
	ac = 1
	goto s
t:
	if ab != 0 {
		R = s
		ao = E
		ap = ab
		aq = a4
		ar = ac
		as = p
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dw
	a5 = base.B2i32(s == 1)
	if a5 == 0 {
		goto au
	}
	a6 = 2
	F = ac
av:
	bW = base.B2i32(F == 0)
	if F == 0 {
		R = s
		ao = bW
		ap = a6
		aq = a5
		ar = F
		as = p
		goto f
	}
	ad = c + 44
	a7 = bW
	d = a6
	G = a5
	x = F
	goto u
au:
	dx = *(*int32)(unsafe.Add(a, uint32(E+4)))
	a6 = dx
	F = base.B2i32(s == 2)
	goto av
v:
	m.StepsLeft = b - 1
	dz = Fn7926(m, ad)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		g = ad
		h = a7
		i = c
		j = d
		k = G
		l = x
		n = p
		o = 0
		goto a
	}
	q = dz
	goto w
x:
	bY = base.B2i32(q == 0)
	if q == 0 {
		cx = q
		bn = bY
		at = d
		au = G
		av = x
		aw = p
		goto Q
	}
	a8 = bY
	goto y
z:
	H = 0
	dD = m.G1
	if dD == 2 {
		goto aw
	}
	ae = q
	bZ = H
	a9 = H
	b0 = H
	ba = H
ax:
	dN = m.G1
	if dN == 2 {
		goto ay
	}
	bb = H
az:
	dU = m.G1
	if dU == 0 {
		goto aA
	}
	af = bZ
	t = b0
aB:
	dX = m.G1
	if dX == 0 {
		goto aC
	}
	ag = af
aD:
	dY = m.G1
	b2 = 0
	if base.B2i32(dY == b2)|base.B2i32(bb == b2) != 0 {
		goto aE
	}
aF:
	b3 = ag
aG:
	d0 = m.G1
	if d0 == 0 {
		goto aH
	}
	ah = b3
	bc = a9
	bd = ba
aI:
	d4 = m.G1
	if d4 == 0 {
		goto aJ
	}
	b6 = bd
aK:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(bb == 1) != 0 {
		goto aL
	}
aM:
	ea = m.G1
	if ea == 0 {
		goto aN
	}
g:
	eb = m.G1
	if eb == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cd = 1
	el = m.G1
	if el == cd {
		g = q
		h = a8
		i = c
		j = d
		k = G
		l = x
		n = p
		o = cd
		goto a
	}
	u = cc
	goto A
aw:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 20
	dH = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(I)))
	dJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ae = dI
	bZ = dJ
	a9 = dM
	b0 = dK
	ba = dL
	goto ax
i:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = cb
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = b9
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 20
	cc = 0
	goto h
ay:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bb = dT
	goto az
aA:
	dV = m.G0
	b1 = dV - 16
	m.G0 = b1
	dW = *(*int32)(unsafe.Add(a, _consts[54]))
	af = dW
	t = b1
	goto aB
aC:
	if af != 0 {
		b3 = af
		goto aG
	}
	ag = t + 8
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn9053(m, ag)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		b8 = ag
		b9 = a9
		ca = ba
		cb = 0
		goto i
	}
	goto aF
aH:
	d1 = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	d2 = Fn7943(m, d1, ae, t+12)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, _consts[54]))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if d2 != 0 {
		goto aP
	}
	b5 = 0
aQ:
	ah = b5
	bc = b4
	bd = d3
	goto aI
aP:
	b5 = b4
	goto aQ
aJ:
	if bd != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	d5 = Fn6607(m)
	a = m.M
	b = m.StepsLeft
	if d5 != 0 {
		ai = 0
		goto j
	}
	if ah == 0 {
		ai = 1
		goto j
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bc+8))))
	ai = d6 ^ 1
j:
	d7 = *(*int32)(unsafe.Add(a, _consts[54]))
	if d7 == 0 {
		goto aR
	}
aS:
	if ai&1 == 0 {
		goto g
	}
	b6 = ai
	goto aK
aR:
	m.StepsLeft = b - 1
	Fn9056(m, t+8)
	a = m.M
	b = m.StepsLeft
	goto aS
aL:
	m.StepsLeft = b - 1
	Fn8413(m, ae)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	d9 = m.G1
	if d9 == b7 {
		b8 = ah
		b9 = bc
		ca = b6
		cb = b7
		goto i
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.G0 = t + 16
	cc = ah
	goto h
B:
	en = base.B2i32(u == 0)
	if u == 0 {
		z = q
		bu = en
		aH = d
		aI = u
		aJ = x
		aK = p
		goto aa
	}
	K = 2
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	aj = *(*int32)(unsafe.Add(a, uint32(be+28)))
	eo = base.B2i32(d == K)
	if d == K {
		aV = aj
		bC = eo
		f = c
		bD = d
		aW = u
		bE = K
		bF = be
		goto ai
	}
	if aj == 0 {
		C = c
		D = K
		goto b
	}
	ce = aj
	cf = aj
	cg = K
	L = be
	goto C
E:
	eq = *(*int32)(unsafe.Add(a, uint32(O+8)))
	P = base.B2i32(d != eq)
	goto F
G:
	if P != 0 {
		bj = N
		bk = O
		bl = P
		an = ak
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	ci = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if ci == 0 {
		goto aT
	}
	cr = ci
	cs = P
	ct = ak
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	am = c + 32
	bf = cr
	bg = cs
	bh = ct
	goto H
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = N
	Q = N
	cj = c + 60
	ck = c + 48
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cl == 0 {
		goto aW
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cm
	m.StepsLeft = b - 1
	Fn4584(m, Q)
	a = m.M
	b = m.StepsLeft
	cn = cm
	al = ck
aX:
	co = al + 12
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if cp != 0 {
		Q = cp
		cj = co
		ck = al
		goto aV
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(L+28))) = cq
	cr = cq
	cs = cn
	ct = al
	goto aU
aW:
	cn = cl
	al = Q
	goto aX
I:
	cu = 1
	m.StepsLeft = b - 1
	et = Fn3034(m, cu, am)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == cu {
		g = am
		h = bf
		i = c
		j = d
		k = bg
		l = bh
		n = L
		o = 2
		goto a
	}
	bi = et
	goto J
L:
	bm = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	if bm != 0 {
		N = bj
		O = bm
		ch = bl
		ak = an
		goto D
	}
	cv = bm
	goto M
N:
	cw = 1
	m.StepsLeft = b - 1
	Fn8570(m, R, cw, 2)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == cw {
		g = R
		h = ao
		i = c
		j = ap
		k = aq
		l = ar
		n = as
		o = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = eC
	goto S
T:
	eE = m.G1
	if eE == 2 {
		goto aY
	}
	ax = y
aZ:
	eL = m.G1
	eM = m.G1
	if eM == 2 {
		goto a0
	}
	cy = 0
a1:
	if base.B2i32(eL == 0)|base.B2i32(cy == 0) != 0 {
		goto a2
	}
	cz = ax
a3:
	eV = m.G1
	if eV == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e6 = m.G1
	if e6 == 1 {
		g = y
		h = bn
		i = c
		j = at
		k = au
		l = av
		n = aw
		o = 4
		goto a
	}
	ay = cB
	goto U
aY:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ax = eK
	goto aZ
a5:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cA = 4
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + cA
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = ax
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + cA
	cB = 0
	goto k
a0:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	cy = eS
	goto a1
a2:
	m.StepsLeft = b - 1
	eT = Fn7642(m, ax)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto a5
	}
	cz = eT
	goto a3
a4:
	cB = cz
	goto k
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	goto W
X:
	cC = 0
	e9 = m.G1
	if e9 == 2 {
		goto a6
	}
	aA = y
	aB = 16994200
	aC = c
	cD = cC
a7:
	fi = m.G1
	if fi == 2 {
		goto a8
	}
	aD = cC
a9:
	fp = m.G1
	if fp == 0 {
		goto ba
	}
	S = cD
bb:
	fr = m.G1
	cE = 0
	if base.B2i32(fr == cE)|base.B2i32(aD == cE) != 0 {
		goto bc
	}
	bp = aB
bd:
	fu = m.G1
	if fu == 0 {
		goto be
	}
	aE = aA
	aF = bp
bf:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(aD == 1) != 0 {
		goto bg
	}
	bq = aE
bh:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(aD == 2) != 0 {
		goto bi
	}
bj:
	fB = m.G1
	if fB == 0 {
		goto bk
	}
bl:
	fL = m.G1
	if fL == 1 {
		g = y
		h = ay
		i = c
		j = at
		k = au
		l = av
		n = aw
		o = 5
		goto a
	}
	goto Y
a6:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 16
	fd = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(az)))
	ff = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(az)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = fe
	aB = fh
	aC = ff
	cD = fg
	goto a7
c:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = bt
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = br
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = S
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	goto bl
a8:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	aD = fo
	goto a9
ba:
	fq = m.G0
	bo = fq - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = aC
	S = bo
	goto bb
bc:
	m.StepsLeft = b - 1
	fs = Fn7417(m, aB, aC)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		br = aA
		bs = aB
		bt = 0
		goto c
	}
	bp = fs
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aA
	fv = *(*int32)(unsafe.Add(a, _consts[99]))
	aE = S + 8
	aF = fv
	goto bf
bg:
	m.StepsLeft = b - 1
	fx = Fn6056(m, 2, aE, aF)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fy = m.G1
	if fy == cF {
		br = aE
		bs = aF
		bt = cF
		goto c
	}
	bq = fx
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn4091(m, bq)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		br = bq
		bs = aF
		bt = 2
		goto c
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	fO = m.G1
	if fO == 2 {
		goto bm
	}
	aL = z
bn:
	fV = m.G1
	fW = m.G1
	if fW == 2 {
		goto bo
	}
	cG = 0
bp:
	if base.B2i32(fV == 0)|base.B2i32(cG == 0) != 0 {
		goto bq
	}
	cH = aL
br:
	f5 = m.G1
	if f5 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gg = m.G1
	if gg == 1 {
		g = z
		h = bu
		i = c
		j = aH
		k = aI
		l = aJ
		n = aK
		o = 6
		goto a
	}
	bv = cJ
	goto ac
bm:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	aL = fU
	goto bn
bt:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = 0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cI = 4
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + cI
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = aL
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + cI
	cJ = 0
	goto l
bo:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	cG = f2
	goto bp
bq:
	m.StepsLeft = b - 1
	f3 = Fn7643(m, aL)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bt
	}
	cH = f3
	goto br
bs:
	cJ = cH
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bv
	aM = c + 16
	goto ae
af:
	cK = 0
	gj = m.G1
	if gj == 2 {
		goto bu
	}
	aO = z
	aP = 16994200
	aQ = aM
	cL = cK
bv:
	gt = m.G1
	if gt == 2 {
		goto bw
	}
	aR = cK
bx:
	gA = m.G1
	if gA == 0 {
		goto by
	}
	T = cL
bz:
	gC = m.G1
	cM = 0
	if base.B2i32(gC == cM)|base.B2i32(aR == cM) != 0 {
		goto bA
	}
	bx = aP
bB:
	gF = m.G1
	if gF == 0 {
		goto bC
	}
	aS = aO
	aT = bx
bD:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(aR == 1) != 0 {
		goto bE
	}
	by = aS
bF:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(aR == 2) != 0 {
		goto bG
	}
bH:
	gN = m.G1
	if gN == 0 {
		goto bI
	}
bJ:
	gX = m.G1
	if gX == 1 {
		g = z
		h = aM
		i = c
		j = aH
		k = aI
		l = aJ
		n = aK
		o = 7
		goto a
	}
	goto ag
bu:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 16
	gn = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(aN)))
	gq = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = gp
	aP = gs
	aQ = gq
	cL = gr
	goto bv
d:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = bB
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bz
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = T
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 16
	goto bJ
bw:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	aR = gz
	goto bx
by:
	gB = m.G0
	bw = gB - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aQ
	T = bw
	goto bz
bA:
	m.StepsLeft = b - 1
	gD = Fn7417(m, aP, aQ)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		bz = aO
		bA = aP
		bB = 0
		goto d
	}
	bx = gD
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bx
	m.StepsLeft = b - 1
	gG = Fn3979(m, aO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = gG
	gH = *(*int32)(unsafe.Add(a, _consts[99]))
	aS = T + 8
	aT = gH
	goto bD
bE:
	m.StepsLeft = b - 1
	gJ = Fn6056(m, 2, aS, aT)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gK = m.G1
	if gK == cN {
		bz = aS
		bA = aT
		bB = cN
		goto d
	}
	by = gJ
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn4091(m, by)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		bz = by
		bA = aT
		bB = 2
		goto d
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	A = 0
	g0 = m.G1
	if g0 == 2 {
		goto bK
	}
	cO = A
	cP = A
	cQ = A
	bG = A
	aX = A
bL:
	ha = m.G1
	if ha == 2 {
		goto bM
	}
	aY = A
bN:
	hh = m.G1
	if hh == 0 {
		goto bO
	}
	V = cO
	aZ = cP
	a0 = cQ
bP:
	hl = m.G1
	if aZ != 0 {
		goto bQ
	}
	cS = 1
bR:
	if cS != 0 {
		goto bS
	}
	a1 = V
bT:
	hq = m.G1
	if hq == 0 {
		goto bU
	}
	a2 = aZ
bV:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(aY == 1) != 0 {
		goto bW
	}
	W = a1
bX:
	hu = m.G1
	if hu == 0 {
		goto bY
	}
	bI = a2
	bJ = aX
bZ:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(aY == 2) != 0 {
		goto b0
	}
	cY = bG
b1:
	hy = m.G1
	if hy == 0 {
		goto b2
	}
b3:
	cZ = W
b4:
	hz = m.G1
	if hz == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hJ = m.G1
	if hJ == 1 {
		g = aV
		h = bC
		i = f
		j = bD
		k = aW
		l = bE
		n = bF
		o = 8
		goto a
	}
	B = c0
	goto ak
bK:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 20
	g4 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(U)))
	g6 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	cO = g5
	cP = g6
	cQ = g7
	bG = g9
	aX = g8
	goto bL
e:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = bN
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bG
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 20
	c0 = 0
	goto m
bM:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	aY = hg
	goto bN
bO:
	hi = m.G0
	cR = hi - 16
	m.G0 = cR
	hj = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	hk = Fn4548(m, 24)
	a = m.M
	b = m.StepsLeft
	V = hj
	aZ = base.B2i32(hk == 0)
	a0 = cR
	goto bP
bQ:
	cS = hl
	goto bR
bS:
	hm = m.G1
	cT = 0
	if base.B2i32(hm == cT)|base.B2i32(aY == cT) != 0 {
		goto b6
	}
	bH = V
b7:
	hp = m.G1
	if hp == 0 {
		cZ = bH
		goto b4
	}
	a1 = bH
	goto bT
b6:
	m.StepsLeft = b - 1
	hn = Fn4432(m, V, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		bK = V
		bL = aZ
		bM = aX
		bN = 0
		goto e
	}
	bH = hn
	goto b7
bU:
	cU = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = cU
	a2 = cU
	goto bV
bW:
	m.StepsLeft = b - 1
	hs = Fn4431(m, a2, a1, 7, 24)
	a = m.M
	b = m.StepsLeft
	cV = 1
	ht = m.G1
	if ht == cV {
		bK = a1
		bL = a2
		bM = aX
		bN = cV
		goto e
	}
	W = hs
	goto bX
bY:
	cW = W + 20
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = W + 12
	*(*int64)(unsafe.Add(a, uint32(cX))) = 0
	bI = cW
	bJ = cX
	goto bZ
b0:
	m.StepsLeft = b - 1
	hw = Fn4506(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		bK = W
		bL = bI
		bM = bJ
		bN = 2
		goto e
	}
	cY = hw
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	*(*int32)(unsafe.Add(a, uint32(bI))) = cY
	goto b3
b5:
	m.G0 = a0 + 16
	c0 = cZ
	goto m
al:
	bO = bC
	goto am
an:
	c1 = hK
	goto ao
ap:
	Y = aV
	c2 = bO
	c3 = bD
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = m.G1
	if hM == 0 {
		goto b9
	}
	Z = c2
	a3 = c3
ca:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(e == 9) != 0 {
		goto cb
	}
	c4 = a3
cc:
	hS = m.G1
	if hS == 0 {
		goto cd
	}
ce:
	goto aq
b9:
	hN = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	hO = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	Z = hO
	a3 = hN
	goto ca
cb:
	m.StepsLeft = b - 1
	hQ = Fn3046(m, B, a3)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		g = Y
		h = Z
		i = f
		j = a3
		k = aW
		l = B
		n = bF
		o = 9
		goto a
	}
	c4 = hQ
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	if Z != 0 {
		Y = Z
		c2 = Z
		c3 = c4
		goto b8
	}
	goto ce
ar:
	c5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	hU = *(*int32)(unsafe.Add(a, uint32(c5+4)))
	if hU != 0 {
		C = f
		D = B
		goto b
	}
	bP = c5 + 28
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bQ
	if bQ == 0 {
		goto cf
	}
	aa = bQ
	c6 = f + 60
	c7 = f + 48
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if hV == 0 {
		goto ch
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = hW
	m.StepsLeft = b - 1
	Fn4584(m, aa)
	a = m.M
	b = m.StepsLeft
	bR = c7
ci:
	c8 = bR + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if c9 != 0 {
		aa = c9
		c6 = c8
		c7 = bR
		goto cg
	}
	hX = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(bP))) = hX
	goto as
cf:
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	C = f
	D = B
	goto b
ch:
	bR = aa
	goto ci
at:
	m.G0 = C - -64
	m.StepsLeft = b
	return D
}
func Fn8906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, cx, cy, cz, cA, cB, q, cC, cD, cE, cF, cG, cH, cI, cJ, av int32
	var V, aw, ax, H, r, bo, x, cK, cL, cM, cN, cO, cP, cQ, d, cR int32
	var cS, I, W, v, cT, bp, X, cU, cV, cW, cX, cY, J, cZ, c0, c1 int32
	var c2, c3, ay, Y, bq, az, br, c4, c5, c6, c7, c8, c9, da, aA, db int32
	var bs, aB, aC, aD, dc, bt, dd, de, C, df, bu, dg, dh, bv, aE, di int32
	var bw, dj, dk, bx, by, bz, dl, dm, dn, do, dp, dq, K, dr, ds, dt int32
	var bA, du, s, dv, Z, dw, L, dx, bB, dy, aF, dz, dA, aG, dB, aH int32
	var dC, dD, bC, dE, dF, dG, dH, dI, aa, dJ, dK, dL, dM, aI, aJ, N int32
	var bD, dN, dO, dP, dQ, dR, dS, dT, bE, dU, dV, aK, aL, dW, bF, dX int32
	var dY, bG, dZ, d0, d1, d2, d3, d4, d5, ab, d6, d7, d8, bH, d9, bI int32
	var ac, ea, bJ, eb, ec, bK, ed, ee, ad, ef, bL, eg, eh, ei, ej, ek int32
	var aM, el, em, en, aN, aO, bM, eo, ep, eq, er, es, et, eu, aP, ev int32
	var ew, O, ex, ae, af, ey, bN, ez, eA, bO, eB, ag, eC, aQ, eD, eE int32
	var bP, eF, bQ, bR, eG, eH, eI, eJ, eK, eL, aR, eM, eN, eO, bS, eP int32
	var o, eQ, aS, bT, eR, bU, eS, ah, D, e, E, eT, ai, eU, eV, eW int32
	var bV, bW, P, aT, aU, bX, F, y, aV, aW, eX, eY, eZ, e0, e1, e2 int32
	var bY, e3, e4, aj, aX, e5, e6, e7, e8, e9, fa, fb, fc, bZ, fd, fe int32
	var b0, ff, fg, fh, fi, fj, fk, fl, b1, fm, fn, fo, b2, fp, c, fq int32
	var fr, ak, fs, ft, fu, b3, fv, b4, al, fw, fx, fy, aY, fz, b5, fA int32
	var fB, b6, z, G, aZ, fC, b7, fD, fE, b8, fF, a0, am, fG, a1, Q int32
	var fH, a2, b9, fI, fJ, a3, ca, fK, fL, a4, cb, fM, fN, cc, an, fO int32
	var a5, cd, ao, fP, a6, fQ, fR, fS, fT, fU, a7, fV, fW, fX, a8, w int32
	var ce, fY, fZ, f0, f1, f2, f3, f4, a9, f5, f6, ba, cf, ap, f7, f8 int32
	var f9, cg, ga, gb, bb, gc, aq, gd, ge, ch, gf, ci, gg, cj, ck, gh int32
	var gi, gj, gk, gl, gm, bc, gn, gp, gq, cl, gr, bd, gs, cm, gt, gu int32
	var be, gv, cn, bf, co, cp, gw, bg, gx, gy, cq, gz, gA, cr, R, S int32
	var T, U, gB, gC, gD, gE, gF, gG, ar, gH, gI, gJ, gK, as, bh, bi int32
	var bj, gL, gM, gN, gO, gP, gQ, gR, bk, gS, cs, gT, gU, bl, gV, ct int32
	var gW, gX, cu, cv, gY, gZ, g0, g1, g2, g3, at, g4, g5, g6, g7, g8 int32
	var f, g, h, i, j, k, g9, ha, hb, hc, hd, he, t, hf, hg, hh int32
	var cw, hi, hj, A, B, bm, bn, p, u, l, n int64
	au = 0
	cw = 0
	cx = m.G1
	if cx == 2 {
		goto p
	}
	av = l0
	V = l1
	aw = l2
	ax = l3
	H = l4
	r = l5
	bo = au
	x = au
	A = cw
	B = cw
q:
	cK = m.G1
	if cK == 2 {
		goto r
	}
	d = au
s:
	cR = m.G1
	if cR == 0 {
		goto t
	}
	W = ax
	v = bo
u:
	cT = m.G1
	bp = 0
	if base.B2i32(cT == bp)|base.B2i32(d == bp) != 0 {
		goto v
	}
	s = W
w:
	dv = m.G1
	if dv != 0 {
		goto x
	}
	Z = base.B2i32(H == r)
y:
	dw = m.G1
	if dw == 0 {
		goto z
	}
	L = Z
A:
	dx = m.G1
	if L != 0 {
		goto B
	}
	bB = 1
C:
	if bB != 0 {
		goto D
	}
	aH = L
E:
	dC = m.G1
	if dC == 0 {
		goto F
	}
G:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	bI = aH
I:
	ac = bI
c:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
	bK = ac
K:
	ed = m.G1
	if ed == 0 {
		goto L
	}
	ad = bK
M:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(d == 4) != 0 {
		goto N
	}
	o = r
O:
	eQ = m.G1
	if eQ == 0 {
		goto P
	}
	ah = s
	D = ad
	e = v
	E = x
	p = A
	u = B
Q:
	eT = m.G1
	if eT == 0 {
		goto R
	}
	F = ah
	y = D
	aV = e
	aW = E
S:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	c = aV
U:
	fq = m.G1
	if fq == 0 {
		goto V
	}
	ak = aW
W:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 6) != 0 {
		goto X
	}
	b3 = ak
Y:
	fv = m.G1
	if fv == 0 {
		goto Z
	}
	al = b3
aa:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(d == 7) != 0 {
		goto ab
	}
	aY = al
ac:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 8) != 0 {
		goto ad
	}
	b6 = aY
ae:
	z = F
	G = y
	aZ = b6
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(d == 9) != 0 {
		goto ag
	}
	b8 = aZ
ah:
	fF = m.G1
	if fF == 0 {
		goto ai
	}
	ao = b8
aj:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(d == 10) != 0 {
		goto ak
	}
	bd = ao
al:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(d == 11) != 0 {
		goto am
	}
	be = bd
an:
	gv = m.G1
	if gv == 0 {
		goto ao
	}
	co = z
	cp = G
ap:
	gw = m.G1
	if gw == 0 {
		goto aq
	}
	cr = co
ar:
	R = cr
	S = cp
	T = c
	U = be
b:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(d == 12) != 0 {
		goto as
	}
at:
	g8 = m.G1
	if g8 == 0 {
		goto au
	}
	m.StepsLeft = b
	return
p:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 48
	cB = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	cD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(q)+28))
	hi = *(*int64)(unsafe.Add(a, uint32(q)+32))
	hj = *(*int64)(unsafe.Add(a, uint32(q)+40))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	av = cC
	V = cJ
	aw = cD
	ax = cE
	H = cF
	r = cG
	bo = cH
	x = cI
	A = hi
	B = hj
	goto q
a:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = k
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = n
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 48
	m.StepsLeft = b
	return
r:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	d = cQ
	goto s
t:
	cS = m.G0
	I = cS - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = H
	W = I + 16
	v = I
	goto u
v:
	X = 0
	cU = m.G1
	if cU == 2 {
		goto av
	}
	ay = 16905295
	Y = W
	bq = X
	az = X
	br = X
aw:
	c4 = m.G1
	if c4 == 2 {
		goto ax
	}
	aA = X
ay:
	db = m.G1
	if db == 0 {
		goto az
	}
	aC = bq
	aD = br
aA:
	dc = m.G1
	bt = 0
	if base.B2i32(dc == bt)|base.B2i32(aA == bt) != 0 {
		goto aB
	}
	C = aC
aC:
	df = m.G1
	if df == 0 {
		goto aD
	}
	aE = az
aE:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(aA == 1) != 0 {
		goto aF
	}
aG:
	dk = m.G1
	if dk == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	du = m.G1
	if du == 1 {
		f = W
		g = H
		h = r
		i = v
		j = x
		l = A
		n = B
		k = 0
		goto a
	}
	s = bA
	goto w
av:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 20
	cY = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(J)))
	c0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ay = cZ
	Y = c3
	bq = c0
	az = c1
	br = c2
	goto aw
e:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bz
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ay
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aD
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
	bA = 0
	goto d
ax:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aA = da
	goto ay
az:
	bs = m.G0
	aB = bs - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = Y
	aC = bs
	aD = aB
	goto aA
aB:
	m.StepsLeft = b - 1
	dd = Fn7527(m, 120)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		bx = aC
		by = az
		bz = 0
		goto e
	}
	C = dd
	goto aC
aD:
	bu = C + 16
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if dg&32 != 0 {
		goto aI
	}
	bv = bu
aJ:
	aE = bv
	goto aE
aI:
	dh = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = dh
	goto aJ
aF:
	m.StepsLeft = b - 1
	Fn7414(m, C, aE, ay, Y)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dj = m.G1
	if dj == bw {
		bx = C
		by = aE
		bz = bw
		goto e
	}
	goto aG
aH:
	m.G0 = aD + 16
	bA = C
	goto d
x:
	Z = H
	goto y
z:
	if Z != 0 {
		ac = Z
		goto c
	}
	L = base.B2i32(r != -1)
	goto A
B:
	bB = dx
	goto C
D:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 1) != 0 {
		goto aK
	}
	aG = L
aL:
	dB = m.G1
	if dB == 0 {
		ac = aG
		goto c
	}
	aH = aG
	goto E
aK:
	aF = 1
	m.StepsLeft = b - 1
	dz = Fn7534(m, s, 16957012, aF)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == aF {
		f = s
		g = L
		h = r
		i = v
		j = x
		l = A
		n = B
		k = aF
		goto a
	}
	aG = dz
	goto aL
F:
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	goto G
H:
	bC = 0
	dE = m.G1
	if dE == 2 {
		goto aM
	}
	aI = s
	aJ = 16904091
	N = v
	bD = bC
aN:
	dN = m.G1
	if dN == 2 {
		goto aO
	}
	bE = bC
aP:
	dU = m.G1
	if dU == 0 {
		goto aQ
	}
	aL = bD
aR:
	dW = m.G1
	bF = 0
	if base.B2i32(dW == bF)|base.B2i32(bE == bF) != 0 {
		goto aS
	}
	bG = N
aT:
	dZ = m.G1
	if dZ == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d9 = m.G1
	if d9 == 1 {
		f = s
		g = aH
		h = r
		i = v
		j = x
		l = A
		n = B
		k = 2
		goto a
	}
	bI = bH
	goto I
aM:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	dK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aI = dJ
	aJ = dK
	N = dL
	bD = dM
	goto aN
aV:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aL
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	bH = 0
	goto f
aO:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bE = dT
	goto aP
aQ:
	dV = m.G0
	aK = dV - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = N
	aL = aK
	goto aR
aS:
	m.StepsLeft = b - 1
	dX = Fn7409(m, aI, aJ, N)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aV
	}
	bG = dX
	goto aT
aU:
	m.G0 = aL + 16
	bH = bG
	goto f
J:
	bJ = 1
	m.StepsLeft = b - 1
	eb = Fn7534(m, s, 16975013, bJ)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == bJ {
		f = s
		g = ac
		h = r
		i = v
		j = x
		l = A
		n = B
		k = 3
		goto a
	}
	bK = eb
	goto K
L:
	ee = *(*int32)(unsafe.Add(a, _consts[26]))
	ad = ee
	goto M
N:
	bL = 0
	eg = m.G1
	if eg == 2 {
		goto aW
	}
	aN = ad
	aO = s
	bM = bL
aX:
	eo = m.G1
	if eo == 2 {
		goto aY
	}
	aP = bL
aZ:
	ev = m.G1
	if ev == 0 {
		goto a0
	}
	ae = aO
	af = bM
a1:
	ey = m.G1
	bN = 0
	if base.B2i32(ey == bN)|base.B2i32(aP == bN) != 0 {
		goto a2
	}
	bO = ae
a3:
	eB = m.G1
	if eB != 0 {
		goto a4
	}
	ag = af + 8
a5:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(aP == 1) != 0 {
		goto a6
	}
	bP = ag
a7:
	eF = m.G1
	if eF == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eP = m.G1
	if eP == 1 {
		f = s
		g = ad
		h = r
		i = v
		j = x
		l = A
		n = B
		k = 4
		goto a
	}
	o = bS
	goto O
aW:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aM)))
	em = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	en = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = el
	aO = en
	bM = em
	goto aX
h:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bR
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = af
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	bS = 0
	goto g
aY:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aP = eu
	goto aZ
a0:
	ew = m.G0
	O = ew - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aO
	ex = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ex
	ae = O + 8
	af = O
	goto a1
a2:
	m.StepsLeft = b - 1
	ez = Fn7575(m, ae)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		bQ = ae
		bR = 0
		goto h
	}
	bO = ez
	goto a3
a4:
	ag = bO
	goto a5
a6:
	aQ = 1
	m.StepsLeft = b - 1
	eD = Fn6056(m, aQ, ag, aN)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == aQ {
		bQ = ag
		bR = aQ
		goto h
	}
	bP = eD
	goto a7
a8:
	m.G0 = af + 16
	bS = bP
	goto g
P:
	aS = *(*int32)(unsafe.Add(a, uint32(V+4)))
	bm = *(*int64)(unsafe.Add(a, uint32(aS+16)))
	bT = base.I32_wrap_i64(bm)
	bn = bm & 1
	eR = base.B2i32(bn == 0)
	if bn == 0 {
		goto a9
	}
	bU = aS + 17
ba:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	ah = aS
	D = base.B2i32(eS&16 == 0)
	e = bT
	E = eR
	p = bm
	u = bn
	goto Q
a9:
	bU = bT
	goto ba
R:
	if D != 0 {
		R = ah
		S = D
		T = e
		U = E
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	if u == 0 {
		goto bb
	}
	bW = 2
	P = int32(uint32(e)>>1) & 127
	aT = E
	aU = int32(uint32(e)>>22)&1020 + ai + base.I32_wrap_i64(int64(uint64(p)>>56))<<(uint(bW)%32) + base.I32_wrap_i64(int64(uint64(p)>>32))&255<<(uint(bW)%32) + int32(uint32(e)>>8)&4
bc:
	bX = base.B2i32(P <= 0)
	if P <= 0 {
		R = aU
		S = P
		T = bX
		U = aT
		goto b
	}
	F = aU
	y = P
	aV = bX
	aW = aT
	goto S
bb:
	if e == -24 {
		R = ai
		S = D
		T = e
		U = E
		goto b
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if eU&48 == 0 {
		R = ai
		S = D
		T = e
		U = E
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e+28)))
	eW = *(*int32)(unsafe.Add(a, uint32(e+32)))
	bV = *(*int32)(unsafe.Add(a, uint32(e+24)))
	P = eV
	aT = bV
	aU = (eW-bV)<<2 + ai
	goto bc
T:
	eY = m.G1
	if eY == 2 {
		goto bd
	}
	aj = o
	aX = 3601
be:
	e5 = m.G1
	e6 = m.G1
	if e6 == 2 {
		goto bf
	}
	bZ = 0
bg:
	if base.B2i32(e5 == 0)|base.B2i32(bZ == 0) != 0 {
		goto bh
	}
	b0 = aj
bi:
	ff = m.G1
	if ff == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fp = m.G1
	if fp == 1 {
		f = F
		g = y
		h = o
		i = aV
		j = aW
		l = p
		n = u
		k = 5
		goto a
	}
	c = b2
	goto U
bd:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	e4 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aj = e3
	aX = e4
	goto be
bk:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aj
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = aX
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 8
	b2 = 0
	goto i
bf:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bZ = fc
	goto bg
bh:
	m.StepsLeft = b - 1
	fd = Fn8454(m, aj, aX, 2)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bk
	}
	b0 = fd
	goto bi
bj:
	b2 = b0
	goto i
V:
	fr = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ak = fr - 1
	goto W
X:
	m.StepsLeft = b - 1
	ft = Fn7497(m, c, ak)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		f = F
		g = y
		h = o
		i = c
		j = ak
		l = p
		n = u
		k = 6
		goto a
	}
	b3 = ft
	goto Y
Z:
	if y == 1 {
		goto bl
	}
	b4 = 19
bm:
	al = b4
	goto aa
bl:
	b4 = 18
	goto bm
ab:
	m.StepsLeft = b - 1
	fx = Fn7534(m, c, 18082880, al)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		f = F
		g = y
		h = o
		i = c
		j = al
		l = p
		n = u
		k = 7
		goto a
	}
	aY = fx
	goto ac
ad:
	b5 = 1
	m.StepsLeft = b - 1
	fA = Fn7534(m, c, 16944122, b5)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == b5 {
		f = F
		g = y
		h = o
		i = c
		j = aY
		l = p
		n = u
		k = 8
		goto a
	}
	b6 = fA
	goto ae
ag:
	b7 = 1
	m.StepsLeft = b - 1
	fD = Fn7534(m, c, 16992375, b7)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == b7 {
		f = z
		g = G
		h = o
		i = c
		j = aZ
		l = p
		n = u
		k = 9
		goto a
	}
	b8 = fD
	goto ah
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	am = 0
	fG = m.G0
	a1 = fG - 16
	if 174 < uint32(a0) {
		goto bn
	}
	Q = a0
bo:
	if Q == 0 {
		a5 = am
		goto j
	}
	fH = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(fH) <= uint32(Q) {
		a5 = am
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = a2
	b9 = a2 + 20
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(a2+16))))
	if fI&1 == 0 {
		goto bp
	}
	a3 = b9
bq:
	ca = int32(uint32(Q) >> 9)
	fK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(fK) <= uint32(ca) {
		an = am
		goto k
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(fL+ca<<2)))
	if a4 == 0 {
		an = am
		goto k
	}
	cb = a4 + 20
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(a4+16))))
	if fM&1 != 0 {
		goto br
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = fN
bs:
	an = cc + Q&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a1 + 12
	if an == 0 {
		goto bt
	}
	fO = *(*int32)(unsafe.Add(a, uint32(an+4)))
	a5 = fO
j:
	cd = a5
bu:
	ao = cd
	goto aj
bn:
	Q = int32(uint32(a0) >> 4)
	goto bo
bp:
	fJ = *(*int32)(unsafe.Add(a, uint32(b9)))
	a3 = fJ
	goto bq
br:
	cc = cb
	goto bs
bt:
	cd = 0
	goto bu
ak:
	a6 = 0
	fQ = m.G1
	if fQ == 2 {
		goto bv
	}
	a8 = c
	w = ao
	ce = a6
bw:
	fY = m.G1
	if fY == 2 {
		goto bx
	}
	a9 = a6
by:
	f5 = m.G1
	if f5 == 0 {
		goto bz
	}
	cf = a6
	ap = ce
bA:
	f7 = m.G1
	if f7 == 0 {
		goto bB
	}
bC:
	f9 = m.G1
	cg = 0
	if base.B2i32(f9 == cg)|base.B2i32(a9 == cg) != 0 {
		goto bD
	}
	bb = w
bE:
	gc = m.G1
	if gc == 0 {
		goto bF
	}
bG:
	aq = bb
bH:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(a9 == 1) != 0 {
		goto bI
	}
	ci = aq
bJ:
	gg = m.G1
	if gg == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gr = m.G1
	if gr == 1 {
		f = z
		g = G
		h = o
		i = c
		j = ao
		l = p
		n = u
		k = 10
		goto a
	}
	bd = cl
	goto al
bv:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 12
	fU = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(a7)))
	fW = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	a8 = fV
	w = fW
	ce = fX
	goto bw
m:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = ck
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = a8
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = ap
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 12
	cl = 0
	goto l
bx:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	a9 = f4
	goto by
bz:
	f6 = m.G0
	ba = f6 - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = w
	cf = base.B2i32(w == 0)
	ap = ba
	goto bA
bB:
	if cf != 0 {
		goto n
	}
	if w&3 != 0 {
		goto n
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if f8&31 == 5 {
		aq = w
		goto bH
	}
n:
	goto bC
bD:
	m.StepsLeft = b - 1
	ga = Fn6063(m, w, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		cj = w
		ck = 0
		goto m
	}
	bb = ga
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bb
	goto bG
bI:
	m.StepsLeft = b - 1
	ge = Fn7602(m, a8, aq)
	a = m.M
	b = m.StepsLeft
	ch = 1
	gf = m.G1
	if gf == ch {
		cj = aq
		ck = ch
		goto m
	}
	ci = ge
	goto bJ
bK:
	m.G0 = ap + 16
	cl = ci
	goto l
am:
	cm = 1
	m.StepsLeft = b - 1
	gt = Fn7534(m, c, 16956976, cm)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == cm {
		f = z
		g = G
		h = o
		i = c
		j = bd
		l = p
		n = u
		k = 11
		goto a
	}
	be = gt
	goto an
ao:
	cn = z + 4
	bf = G - 1
	if bf != 0 {
		z = cn
		G = bf
		aZ = be
		goto af
	}
	co = cn
	cp = bf
	goto ap
aq:
	bg = c + 16
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gx&32 != 0 {
		goto bL
	}
	cq = bg
bM:
	gz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gA = 41
	*(*uint8)(unsafe.Add(a, uint32(cq+gz-1))) = uint8(gA)
	cr = bg
	goto ar
bL:
	gy = *(*int32)(unsafe.Add(a, uint32(bg)))
	cq = gy
	goto bM
as:
	gC = m.G1
	if gC == 2 {
		goto bN
	}
	as = av
	bh = V
	bi = aw
	bj = o
bO:
	gL = m.G1
	if gL == 2 {
		goto bP
	}
	bk = 0
bQ:
	gS = m.G1
	cs = 0
	if base.B2i32(gS == cs)|base.B2i32(bk == cs) != 0 {
		goto bR
	}
	bl = as
bS:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(bk == 1) != 0 {
		goto bT
	}
bU:
	gX = m.G1
	if gX == 0 {
		goto bV
	}
bW:
	g7 = m.G1
	if g7 == 1 {
		f = R
		g = S
		h = o
		i = T
		j = U
		l = p
		n = u
		k = 12
		goto a
	}
	goto at
bN:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 16
	gG = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(ar)))
	gI = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = gH
	bh = gI
	bi = gJ
	bj = gK
	goto bO
o:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cv
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cu
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bj
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 16
	goto bW
bP:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bk = gR
	goto bQ
bR:
	m.StepsLeft = b - 1
	gT = Fn8915(m, as, bh, bi, bj)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		cu = as
		cv = 0
		goto o
	}
	bl = gT
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4091(m, bl)
	a = m.M
	b = m.StepsLeft
	ct = 1
	gW = m.G1
	if gW == ct {
		cu = bl
		cv = ct
		goto o
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9031(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bL, bM, bN, bO, bP, aO, bQ, bR, D, ak, bS, bT, bU, bV, bW int32
	var bX, bY, al, bZ, aP, b0, b1, b2, b3, b4, u, b5, b6, b7, b8, b9 int32
	var ca, d, E, q, aQ, F, G, cb, cc, cd, ce, cf, cg, ch, f, ci int32
	var v, cj, ck, aR, aS, am, ab, h, cl, H, aT, an, ao, ap, cm, aU int32
	var cn, co, aV, w, cp, aW, cq, cr, aq, cs, aX, e, r, s, ct, ar int32
	var cu, cv, cw, cx, cy, I, cz, cA, cB, cC, cD, as, at, ac, aY, aZ int32
	var cE, cF, cG, cH, cI, cJ, cK, a0, cL, cM, au, a1, cN, cO, cP, av int32
	var aw, cQ, a2, cR, cS, a3, cT, cU, cV, cW, cX, cY, cZ, J, c0, c1 int32
	var c2, a4, a5, c3, c, c4, c5, a6, a7, ax, ad, K, c6, L, a8, ay int32
	var az, aA, c7, c8, c9, a9, aB, da, ba, db, N, O, x, dc, dd, bb int32
	var bc, aC, ae, aD, y, aE, aF, de, bd, be, t, P, bf, bg, df, bh int32
	var Q, af, dg, aG, aH, dh, di, aI, dj, bi, z, ag, dk, dl, dm, dn int32
	var bj, ah, bk, bl, bm, bn, bo, bp, bq, br, bs, do, A, R, S, T int32
	var U, V, dp, dq, dr, W, X, B, Y, Z, aa, ds, dt, du, bt, aJ int32
	var bu, bv, bw, bx, dv, by, dw, dx, dy, dz, dA, bz, dB, dC, aK, bA int32
	var dD, dE, dF, dG, dH, dI, dJ, bB, dK, dL, ai, dM, aL, aM, dN, bC int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, bD, dW, dX, dY, dZ, d0, i, j int32
	var k, l, n, o, p, d1, d2, d3, d4, d5, d6, C, d7, d8, d9, bE int32
	var ea, aN, aj, eb, ec, bF, ed, ee, bG, bH, bI, ef, eg, eh, ei, ej int32
	var ek, bJ, el, em, en int32
	var bK int64
	_ = ec
	g = 0
	bL = m.G1
	if bL == 2 {
		goto j
	}
	D = l0
	ak = g
k:
	bS = m.G1
	if bS == 2 {
		goto l
	}
	al = g
m:
	bZ = m.G1
	aP = 0
	if base.B2i32(bZ == aP)|base.B2i32(al == aP) != 0 {
		goto n
	}
	aN = D
	aj = ak
o:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(al == 1) != 0 {
		goto p
	}
q:
	ee = m.G1
	if ee == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	bR = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	D = bQ
	ak = bR
	goto k
e:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bI
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bG
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bH
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 8
	m.StepsLeft = b
	return 0
l:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	al = bY
	goto m
n:
	b0 = m.G1
	if b0 == 2 {
		goto s
	}
	d = D
	E = g
	q = g
	aQ = g
	F = g
	G = g
t:
	cb = m.G1
	if cb == 2 {
		goto u
	}
	f = g
v:
	ci = m.G1
	if ci != 0 {
		goto w
	}
	v = base.B2i32(d == 0)
x:
	cj = m.G1
	if cj == 0 {
		goto y
	}
	am = E
	ab = v
	h = F
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	ao = am
	ap = G
B:
	cm = m.G1
	aU = 0
	if base.B2i32(cm == aU)|base.B2i32(f == aU) != 0 {
		goto C
	}
D:
	co = m.G1
	if co == 0 {
		goto E
	}
	aV = ao
	w = ap
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	e = d
	r = aV
	s = ab
H:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
	c = q
J:
	c4 = m.G1
	if c4 == 0 {
		goto K
	}
	ax = r
	ad = s
	K = h
L:
	c6 = m.G1
	if c6 == 0 {
		goto M
	}
	az = ax
	aA = w
N:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 2) != 0 {
		goto O
	}
P:
	c9 = m.G1
	if c9 == 0 {
		goto Q
	}
	a9 = az
	aB = aA
R:
	da = m.G1
	if da == 0 {
		goto S
	}
	ae = e
	aD = a9
	y = ad
	aE = K
	aF = aB
T:
	de = m.G1
	if de == 0 {
		goto U
	}
	bd = ae
	be = aD
V:
	t = bd
	P = be
	bf = aE
	bg = aF
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = m.G1
	if df == 0 {
		goto X
	}
	Q = bf
	af = bg
Y:
	dg = m.G1
	if dg == 0 {
		goto Z
	}
	aH = af
aa:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
ac:
	aI = aH
f:
	dj = m.G1
	if dj == 0 {
		goto ad
	}
	z = Q
	ag = aI
ae:
	dk = m.G1
	if dk == 0 {
		goto af
	}
ag:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 4) != 0 {
		goto ah
	}
b:
	dn = m.G1
	if dn == 0 {
		goto ai
	}
	bm = t
	bn = P
	bo = ag
aj:
	bp = bm
	bq = bn
	br = z
	bs = bo
ak:
	do = m.G1
	if do == 0 {
		bE = c
		goto g
	}
	A = bp
	R = bq
	S = c
	T = y
	U = br
	V = bs
c:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 5) != 0 {
		goto al
	}
am:
	dr = m.G1
	if dr == 0 {
		goto an
	}
	W = A
	X = R
	B = S
	Y = T
	Z = U
	aa = V
d:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 6) != 0 {
		goto ao
	}
ap:
	du = m.G1
	if du == 0 {
		goto aq
	}
	bt = W
	aJ = X
	bu = B
	bv = Y
	bw = Z
	bx = aa
ar:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 7) != 0 {
		goto as
	}
at:
	d0 = m.G1
	if d0 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ea = m.G1
	if ea == 1 {
		bG = D
		bH = ak
		bI = 0
		goto e
	}
	aN = D
	aj = bE
	goto o
s:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+20))
	d = b5
	E = b6
	q = ca
	aQ = b7
	F = b8
	G = b9
	goto t
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = p
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 24
	bE = 0
	goto g
u:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	f = ch
	goto v
w:
	v = aQ
	goto x
y:
	if v != 0 {
		A = d
		R = E
		S = q
		T = v
		U = F
		V = G
		goto c
	}
	if d&3 != 0 {
		A = d
		R = E
		S = q
		T = v
		U = F
		V = G
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if ck&31 != 12 {
		A = d
		R = E
		S = q
		T = v
		U = F
		V = G
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aS = aR & -2
	am = aS
	ab = aS
	h = aR
	goto z
A:
	H = am
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = base.B2i32(H == 18084472)
	if H == 18084472 {
		aV = H
		w = aT
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if an != 0 {
		H = an
		goto av
	}
	ao = an
	ap = aT
	goto B
C:
	m.StepsLeft = b - 1
	Fn3988(m, ab, 18084472)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		i = d
		j = ao
		k = q
		l = ab
		n = h
		o = ap
		p = 0
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aW = d + 20
	cq = *(*int32)(unsafe.Add(a, _consts[100]))
	if h&1 == 0 {
		goto aw
	}
	aq = aW
ax:
	cs = *(*int32)(unsafe.Add(a, uint32(aq)))
	aX = 12
	e = aq
	r = cq
	s = cs*aX + aX
	goto H
aw:
	cr = *(*int32)(unsafe.Add(a, uint32(aW)))
	aq = cr
	goto ax
I:
	ar = 0
	cu = m.G1
	if cu == 2 {
		goto ay
	}
	as = r
	at = s
	ac = 18084472
	aY = ar
	aZ = ar
az:
	cE = m.G1
	if cE == 2 {
		goto aA
	}
	a0 = ar
aB:
	cL = m.G1
	if cL == 0 {
		goto aC
	}
	av = aY
	aw = aZ
aD:
	cQ = m.G1
	a2 = 0
	if base.B2i32(cQ == a2)|base.B2i32(a0 == a2) != 0 {
		goto aE
	}
	a3 = ac
aF:
	cT = m.G1
	if cT == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a5 = 1
	c3 = m.G1
	if c3 == a5 {
		i = e
		j = r
		k = q
		l = s
		n = h
		o = w
		p = a5
		goto a
	}
	c = a4
	goto J
ay:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 20
	cy = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(I)))
	cA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+16))
	as = cz
	at = cA
	ac = cB
	aY = cD
	aZ = cC
	goto az
aH:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = as
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = av
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	a4 = 0
	goto h
aA:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a0 = cK
	goto aB
aC:
	cM = m.G0
	au = cM - 16
	m.G0 = au
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a1
	cN = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+328)))
	av = cP
	aw = au
	goto aD
aE:
	m.StepsLeft = b - 1
	cR = Fn4443(m, av, as, at, ac)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aH
	}
	a3 = cR
	goto aF
aG:
	m.G0 = aw + 16
	a4 = a3
	goto h
K:
	if c == 0 {
		W = e
		X = r
		B = c
		Y = s
		Z = h
		aa = w
		goto d
	}
	if c&3 != 0 {
		W = e
		X = r
		B = c
		Y = s
		Z = h
		aa = w
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c5&31 != 12 {
		W = e
		X = r
		B = c
		Y = s
		Z = h
		aa = w
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a7 = a6 & -2
	ax = a7
	ad = a7
	K = a6
	goto L
M:
	L = ax
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = base.B2i32(L == 18084472)
	if L == 18084472 {
		a9 = L
		aB = a8
		goto R
	}
	ay = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if ay != 0 {
		L = ay
		goto aI
	}
	az = ay
	aA = a8
	goto N
O:
	m.StepsLeft = b - 1
	Fn3988(m, ad, 18084472)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = e
		j = az
		k = c
		l = ad
		n = K
		o = aA
		p = 2
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ba = c + 20
	if K&1 == 0 {
		goto aJ
	}
	N = ba
aK:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	bK = base.I64_extend_i32_u(O) * 12
	if base.I32_wrap_i64(int64(uint64(bK)>>32)) != 0 {
		bt = e
		aJ = O
		bu = c
		bv = N
		bw = K
		bx = aB
		goto ar
	}
	x = base.I32_wrap_i64(bK)
	dc = base.B2i32(x == 0)
	if x == 0 {
		aC = dc
		goto i
	}
	dd = base.B2i32(x == 0)
	if x == 0 {
		aC = dd
		goto i
	}
	bb = 12
	bc = N + bb
	base.MemoryCopy(m, bc, e+bb, x)
	aC = bc
i:
	ae = base.B2i32(O == 0)
	aD = O
	y = N
	aE = x
	aF = aC
	goto T
aJ:
	db = *(*int32)(unsafe.Add(a, uint32(ba)))
	N = db
	goto aK
U:
	if ae != 0 {
		bp = ae
		bq = aD
		br = aE
		bs = aF
		goto ak
	}
	bd = y + 16
	be = 0
	goto V
X:
	bh = *(*int32)(unsafe.Add(a, uint32(t-4)))
	Q = bh
	af = base.B2i32(bh == 0)
	goto Y
Z:
	if af != 0 {
		aI = af
		goto f
	}
	aG = Q & 3
	if aG != 0 {
		aI = aG
		goto f
	}
	aH = aG
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4436(m, c, Q)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		i = t
		j = P
		k = c
		l = y
		n = Q
		o = aH
		p = 3
		goto a
	}
	goto ac
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	z = bi
	ag = base.B2i32(bi == 0)
	goto ae
af:
	if ag != 0 {
		goto b
	}
	if z&3 != 0 {
		goto b
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4436(m, c, z)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = t
		j = P
		k = c
		l = y
		n = z
		o = ag
		p = 4
		goto a
	}
	goto b
ai:
	bj = t + 12
	ah = P + 1
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	bl = base.B2i32(ah < bk)
	if ah < bk {
		t = bj
		P = ah
		bf = z
		bg = bl
		goto W
	}
	bm = bj
	bn = ah
	bo = bl
	goto aj
al:
	m.StepsLeft = b - 1
	Fn3989(m, A, 16890000)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = A
		j = R
		k = S
		l = T
		n = U
		o = V
		p = 5
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn3989(m, B, 16890000)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		i = W
		j = X
		k = B
		l = Y
		n = Z
		o = aa
		p = 6
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	by = 0
	dw = m.G1
	if dw == 2 {
		goto aL
	}
	aK = 12
	bA = by
aM:
	dD = m.G1
	if dD == 2 {
		goto aN
	}
	bB = by
aO:
	dK = m.G1
	if dK == 0 {
		goto aP
	}
	aL = aK
	aM = bA
aQ:
	dN = m.G1
	bC = 0
	if base.B2i32(dN == bC)|base.B2i32(bB == bC) != 0 {
		goto aR
	}
aS:
	dP = m.G1
	if dP == 0 {
		goto aT
	}
aU:
	dZ = m.G1
	if dZ == 1 {
		i = bt
		j = aJ
		k = bu
		l = bv
		n = bw
		o = bx
		p = 7
		goto a
	}
	goto at
aL:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bz)))
	dC = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	aK = dB
	bA = dC
	goto aM
aV:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aL
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = aM
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	goto aU
aN:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bB = dJ
	goto aO
aP:
	dL = m.G0
	ai = dL - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aJ
	dM = *(*int32)(unsafe.Add(a, _consts[26]))
	aL = dM
	aM = ai
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3962(m, aL, 16957968, aM)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aV
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	ec = Fn6030(m, aN, aj, 0)
	a = m.M
	b = m.StepsLeft
	bF = 1
	ed = m.G1
	if ed == bF {
		bG = aN
		bH = aj
		bI = bF
		goto e
	}
	goto q
r:
	m.StepsLeft = b
	return aj
}
func Fn9396(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bM, bN, bO, bP, bQ, e, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, g, h, D, aT, aU, ac, ad, ae, af, ag, b1, b2, b3, b4, b5 int32
	var b6, b7, r, b8, b9, aV, ca, E, d, cb, aW, cc, aX, ah, aY, s int32
	var ai, aj, ak, al, cd, aZ, t, a0, a1, l, a2, u, v, w, F, a3 int32
	var i, am, G, ce, a4, cf, an, a5, H, x, a6, ao, a7, cg, a8, ap int32
	var a9, y, I, z, A, B, ch, ba, ci, cj, aq, ar, as, C, at, ck int32
	var J, cl, bb, cm, bc, au, K, av, aw, ax, cn, co, cp, cq, cr, cs int32
	var ct, n, cu, cv, cw, cx, cy, cz, L, bd, ay, az, aA, aB, cA, cB int32
	var cC, cD, cE, cF, cG, be, cH, bf, j, bg, cI, cJ, aC, bh, bi, N int32
	var cK, bj, cL, cM, bk, k, cN, cO, cP, cQ, cR, cS, cT, cU, o, cV int32
	var cW, cX, bl, bm, cY, aD, cZ, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var c0, bn, c1, c2, c3, c4, c5, c6, c7, bo, c8, c9, da, db, dc, dd int32
	var de, bp, df, dg, p, aN, dh, bq, di, dj, dk, dl, dm, dn, do, dp int32
	var br, dq, dr, ds, dt, du, dv, dw, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, dx, bB, dy, dz, dA, dB, dC, dD, dE, bC, dF, dG, dH, dI, dJ int32
	var dK, dL, bD, dM, dN, q, aO, dO, bE, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, bF, dX, dY, dZ, d0, d1, d2, d3, O, P, Q, R, S, T, U int32
	var V, W, X, d4, d5, d6, d7, d8, d9, f, ea, eb, ec int32
	var ed, Y, bG, aP, ee, bH, aQ, ef, bI, bJ, bK, Z, aa, aR, eg, eh int64
	var aS, bL, ab int64
	_, _ = di, dP
	c = 0
	bM = m.G1
	if bM == 2 {
		goto d
	}
	g = l0
	h = l1
	D = c
	aT = c
	aU = c
	ac = c
	ad = c
	ae = c
	af = c
	ag = c
	Y = 0
e:
	b1 = m.G1
	if b1 == 2 {
		goto f
	}
	r = c
g:
	b8 = m.G1
	if b8 == 0 {
		goto h
	}
	E = aT
	d = aU
i:
	cb = m.G1
	if cb == 0 {
		goto j
	}
	aZ = h
	t = D
	a0 = E
	a1 = ac
	l = ad
	a2 = ae
	u = af
	v = ag
	bG = Y
k:
	w = g
	F = aZ
	a3 = c
	i = a0
	am = a1
	G = a2
	aP = bG
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = m.G1
	if ce == 0 {
		goto m
	}
	a4 = a3
	aQ = aP
n:
	cf = m.G1
	if cf == 0 {
		goto o
	}
	y = w
	I = F
	z = i
	A = am
	B = G
	Z = aQ
p:
	ch = m.G1
	ba = 0
	if base.B2i32(ch == ba)|base.B2i32(r == ba) != 0 {
		goto q
	}
r:
	cj = m.G1
	if cj == 0 {
		au = y
		K = I
		av = z
		aw = A
		ax = B
		aR = Z
		goto s
	}
	aq = y
	ar = I
	as = z
	C = A
	at = B
	aa = Z
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	bb = ar
v:
	cm = m.G1
	if cm != 0 {
		goto w
	}
	bc = base.I32_wrap_i64(aa)
x:
	au = aq
	K = bc
	av = as
	aw = C
	ax = at
	aR = aa
s:
	cn = m.G1
	if cn == 0 {
		goto y
	}
z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(r == 1) != 0 {
		goto A
	}
	aD = K
B:
	cZ = m.G1
	if cZ == 0 {
		goto C
	}
	aE = au
	aF = aD
	aG = t
	aH = av
	aI = aw
	aJ = l
	aK = ax
	aL = u
	aM = v
	aS = aR
D:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
F:
	dw = m.G1
	if dw == 0 {
		goto G
	}
	bs = aE
	bt = aF
	bu = aG
	bv = aH
	bw = aI
	bx = aJ
	by = aK
	bz = aL
	bA = aM
	bL = aS
H:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(r == 3) != 0 {
		goto I
	}
J:
	d3 = m.G1
	if d3 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 48
	bQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ed = *(*int64)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	g = bR
	h = bS
	D = b0
	aT = bT
	aU = bU
	ac = bV
	ad = bW
	ae = bX
	af = bY
	ag = bZ
	Y = ed
	goto e
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = X
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Q
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 48
	m.StepsLeft = b
	return 0
f:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	r = b7
	goto g
h:
	b9 = m.G0
	aV = b9 - 32
	m.G0 = aV
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	E = base.B2i32(ca != 128)
	d = aV
	goto i
j:
	if E != 0 {
		aE = g
		aF = h
		aG = D
		aH = E
		aI = ac
		aJ = ad
		aK = ae
		aL = af
		aM = ag
		aS = Y
		goto D
	}
	aW = g + 28
	cc = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = 1
	ah = cc + aX
	*(*int32)(unsafe.Add(a, uint32(aW))) = ah
	aY = *(*int32)(unsafe.Add(a, uint32(h+8)))
	s = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ai = aY - s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g+172)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s - aj
	ak = s + aX
	al = aY - ak
	if al <= 0 {
		bs = g
		bt = h
		bu = D
		bv = s
		bw = ai
		bx = al
		by = aj
		bz = ah
		bA = ak
		bL = Y
		goto H
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = 1
	t = cd
	a0 = s
	a1 = ai
	l = al
	a2 = aj
	u = ah
	v = ak
	bG = 0
	goto k
m:
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(F+i))))
	bH = ee + aP*10 - 48
	a4 = base.B2i32(uint64(bH) < 1073741824)
	aQ = bH
	goto n
o:
	if a4 != 0 {
		aq = w
		ar = F
		as = i
		C = am
		at = G
		aa = aQ
		goto t
	}
	an = 0
	a5 = l + 1
	H = i
	x = a5
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) < 8 {
		goto M
	}
	a6 = 8
	ef = *(*int64)(unsafe.Add(a, uint32(H)))
	bI = ef ^ base.I64_extend_i32_u(an)*72340172838076673
	bJ = -9187201950435737472
	if (72340172838076672-bI|bI)&bJ == bJ {
		H = H + a6
		x = x - a6
		goto L
	}
N:
	ao = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = ao + H
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cg == an {
		ap = a7
		goto P
	}
	a8 = ao + 1
	if x != a8 {
		ao = a8
		goto O
	}
Q:
	ap = 0
P:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	if ap != 0 {
		goto R
	}
	a9 = a5
S:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a9
	bK = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bK
	y = w + 264
	I = an
	z = w + 4
	A = v - G
	B = d + 8
	Z = bK
	goto p
M:
	if x == 0 {
		goto Q
	}
	goto N
R:
	a9 = ap - i
	goto S
q:
	m.StepsLeft = b - 1
	Fn9199(m, z, y, A, l, 321, B)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		O = y
		P = I
		Q = t
		R = z
		S = A
		T = l
		U = B
		V = u
		W = v
		ab = Z
		X = 0
		goto a
	}
	goto r
u:
	J = ar + 1
	cl = base.B2i32(C != J)
	if C != J {
		w = aq
		F = J
		a3 = cl
		i = as
		am = C
		G = at
		aP = aa
		goto l
	}
	bb = J
	goto v
w:
	bc = bb
	goto x
y:
	eg = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = eg
	goto z
A:
	cp = m.G1
	if cp == 2 {
		goto T
	}
	L = t
	bd = c
	ay = u
	az = d
	aA = K
	aB = c
U:
	cA = m.G1
	if cA == 2 {
		goto V
	}
	be = c
W:
	cH = m.G1
	if cH == 0 {
		goto X
	}
	j = bd
	bg = c
Y:
	cI = m.G1
	if cI == 0 {
		goto Z
	}
aa:
	cK = m.G1
	bj = 0
	if base.B2i32(cK == bj)|base.B2i32(be == bj) != 0 {
		goto ab
	}
	bk = j
ac:
	k = bk
ad:
	cN = m.G1
	if cN == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bm = 1
	cY = m.G1
	if cY == bm {
		O = au
		P = K
		Q = t
		R = av
		S = aw
		T = l
		U = ax
		V = u
		W = v
		ab = aR
		X = bm
		goto a
	}
	aD = bl
	goto B
T:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 24
	ct = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	cv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = cu
	bd = cy
	ay = cz
	az = cw
	aA = cx
	aB = cv
	goto U
af:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = j
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	bl = 0
	goto b
V:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	be = cG
	goto W
X:
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	j = bf
	bg = base.B2i32(bf == 0)
	goto Y
Z:
	if bg != 0 {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bh = cJ - aC
	bi = j + aC
	N = (-12 - bi) & 3
	if uint32(bh) < uint32(N) {
		goto c
	}
	if !(uint32(bh-N) < 20) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = N + aC + 20
		k = N + (bi + 12)
		goto ad
	}
c:
	goto aa
ab:
	m.StepsLeft = b - 1
	cL = Fn9150(m, L, 20, 4)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto af
	}
	bk = cL
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ay
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(aB)
	cO = 112
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(cO)
	eh = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = eh
	bl = k
	goto b
C:
	m.G0 = d + 32
	m.StepsLeft = b
	return aD
E:
	bn = 0
	c1 = m.G1
	if c1 == 2 {
		goto ag
	}
	bo = bn
ah:
	c8 = m.G1
	if c8 == 2 {
		goto ai
	}
	bp = bn
aj:
	df = m.G1
	if df == 0 {
		goto ak
	}
	aN = bo
al:
	dh = m.G1
	bq = 0
	if base.B2i32(dh == bq)|base.B2i32(bp == bq) != 0 {
		goto am
	}
an:
	dk = m.G1
	if dk == 0 {
		goto ao
	}
ap:
	dv = m.G1
	if dv == 1 {
		O = aE
		P = aF
		Q = aG
		R = aH
		S = aI
		T = aJ
		U = aK
		V = aL
		W = aM
		ab = aS
		X = 2
		goto a
	}
	goto F
ag:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bo = c7
	goto ah
aq:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	br = 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + br
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aN
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + br
	goto ap
ai:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bp = de
	goto aj
ak:
	dg = m.G0
	p = dg - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 5891
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16870418
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16908044
	*(*int32)(unsafe.Add(a, uint32(p))) = 16933557
	aN = p
	goto al
am:
	m.StepsLeft = b - 1
	di = Fn9792(m, 18700336, 17010044, aN)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bB = 0
	dy = m.G1
	if dy == 2 {
		goto ar
	}
	bC = bB
as:
	dF = m.G1
	if dF == 2 {
		goto at
	}
	bD = bB
au:
	dM = m.G1
	if dM == 0 {
		goto av
	}
	aO = bC
aw:
	dO = m.G1
	bE = 0
	if base.B2i32(dO == bE)|base.B2i32(bD == bE) != 0 {
		goto ax
	}
ay:
	dR = m.G1
	if dR == 0 {
		goto az
	}
aA:
	d2 = m.G1
	if d2 == 1 {
		O = bs
		P = bt
		Q = bu
		R = bv
		S = bw
		T = bx
		U = by
		V = bz
		W = bA
		ab = bL
		X = 3
		goto a
	}
	goto J
ar:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bC = dE
	goto as
aB:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bF = 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + bF
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aO
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + bF
	goto aA
at:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bD = dL
	goto au
av:
	dN = m.G0
	q = dN - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 5859
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16830144
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16908044
	*(*int32)(unsafe.Add(a, uint32(q))) = 16950163
	aO = q
	goto aw
ax:
	m.StepsLeft = b - 1
	dP = Fn9792(m, 18700336, 17010044, aO)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9475(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, bK, bL, bM, bN, bO, e, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, c, x, aP, aQ, y, z, A, B, C, D, bZ, b0, b1, b2, b3 int32
	var b4, b5, k, b6, b7, aR, b8, b, l, b9, ca, aS, aj, cb, cc, ak int32
	var cd, al, ce, aT, cf, cg, aU, aV, ch, aW, aX, ci, aY, aZ, a0, cj int32
	var a1, ck, a2, a3, cl, N, O, P, H, Q, I, J, K, cm, a4, am int32
	var cn, co, cp, cq, cr, i, cs, ct, cu, cv, cw, cx, cy, cz, cA, R int32
	var an, ao, ap, aq, ar, as, at, a5, cB, cC, cD, cE, cF, cG, cH, a6 int32
	var cI, a7, n, a8, cJ, cK, au, a9, ba, S, cL, bb, cM, cN, bc, f int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, j, cW, cX, cY, bd, cZ, E, c0 int32
	var c1, c2, T, F, U, c3, be, c4, c5, c6, c7, c8, av, c9, da, db int32
	var V, L, W, dc, dd, de, df, dg, dh, di, bf, dj, dk, bg, dl, bh int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, aw, dv, dw, dx, dy, dz, bi int32
	var dA, bj, bk, bl, dB, ax, ay, bm, bn, bo, bp, bq, az, br, dC, dD int32
	var aA, aB, aC, aD, aE, aF, aG, aH, dE, X, dF, dG, dH, aI, dI, bs int32
	var bt, bu, bv, bw, aJ, aK, aL, dJ, bx, by, dK, dL, Y, Z, aa, ab int32
	var ac, dM, dN, dO, dP, dQ, ad, dR, ae, dS, dT, dU, dV, dW, aM, dX int32
	var dY, dZ, af, bz, bA, d0, d1, d2, d3, d4, d5, d6, bB, d7, d8, G int32
	var bC, d9, bD, ea, ag, aN, ah, eb, bE, bF, ec, ed, bG, ee, ef, eg int32
	var eh, ei, ej, ek, aO, el, em, en, bH, eo, bI, ai, ep, o, p, q int32
	var r, s, t, u, v, w, eq, er, es, et, eu, ev, g, ew, ex, ey int32
	var bJ, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	_ = cj
	h = 0
	bK = m.G1
	if bK == 2 {
		goto h
	}
	c = l0
	x = l1
	aP = h
	aQ = h
	y = h
	z = h
	A = h
	B = h
	C = h
	D = h
i:
	bZ = m.G1
	if bZ == 2 {
		goto j
	}
	k = h
k:
	b6 = m.G1
	if b6 == 0 {
		goto l
	}
	b = aP
	l = aQ
m:
	b9 = m.G1
	if b9 == 0 {
		goto n
	}
o:
	ca = m.G1
	aS = 0
	if base.B2i32(ca == aS)|base.B2i32(k == aS) != 0 {
		goto p
	}
	ak = x
q:
	cd = m.G1
	if cd == 0 {
		ai = ak
		goto b
	}
	al = ak
r:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	N = al
	O = l
	P = y
	H = z
	Q = A
	I = B
	J = C
	K = D
v:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	E = N
x:
	c0 = m.G1
	if c0 == 0 {
		goto y
	}
	T = O
	F = P
	U = Q
z:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	aA = E
	aB = T
	aC = F
	aD = H
	aE = U
	aF = I
	aG = J
	aH = K
D:
	dE = m.G1
	if dE != 0 {
		goto E
	}
	X = (aA + 1) & 65535
F:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(k == 4) != 0 {
		goto G
	}
	aI = X
H:
	dI = m.G1
	if dI == 0 {
		ai = aI
		goto b
	}
	bs = aI
	bt = aB
	bu = aC
	bv = aD
	bw = aE
	aJ = aF
	aK = aG
	aL = aH
I:
	dJ = m.G1
	if dJ == 0 {
		goto J
	}
	Y = bs
	Z = bt
	aa = bu
	ab = bv
	ac = bw
K:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(k == 5) != 0 {
		goto L
	}
M:
	dO = m.G1
	if dO == 0 {
		goto N
	}
	ad = Y
O:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(k == 6) != 0 {
		goto P
	}
	bI = ad
Q:
	ai = bI
b:
	ep = m.G1
	if ep == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 40
	bO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bP
	x = bY
	aP = bQ
	aQ = bR
	y = bS
	z = bT
	A = bU
	B = bV
	C = bW
	D = bX
	goto i
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = w
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 40
	m.StepsLeft = d
	return 0
j:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	k = b5
	goto k
l:
	b7 = m.G0
	aR = b7 - 80
	m.G0 = aR
	b8 = *(*int32)(unsafe.Add(a, uint32(c+196)))
	b = aR
	l = b8 - 6
	goto m
n:
	switch l {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 39, 63, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 87, 88, 89, 90, 91, 92, 94, 95, 96, 97, 98, 99, 100, 102, 104, 106, 107, 108, 109, 118:
		al = x
		goto r
	default:
		bs = x
		bt = l
		bu = y
		bv = z
		bw = A
		aJ = B
		aK = C
		aL = D
		goto I
	case 12, 14, 19, 21, 22, 23, 29, 30, 32, 49, 50, 52, 58, 59, 60, 113, 114, 115, 116, 119, 126, 136, 141, 143, 145, 151, 152, 156, 157, 158, 159, 160:
	case 150:
		aA = x
		aB = l
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		goto D
	}
	goto o
p:
	aj = 0
	m.StepsLeft = d - 1
	cb = Fn9484(m, c, aj, aj)
	a = m.M
	d = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		o = x
		p = l
		q = y
		r = z
		s = A
		t = B
		u = C
		v = D
		w = aj
		goto a
	}
	ak = cb
	goto q
s:
	m.StepsLeft = d - 1
	Fn9339(m, c)
	a = m.M
	d = m.StepsLeft
	aT = 1
	cf = m.G1
	if cf == aT {
		o = al
		p = l
		q = y
		r = z
		s = A
		t = B
		u = C
		v = D
		w = aT
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 18100168
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	aV = c + 28
	ch = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = ch + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	aX = c + 192
	ci = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = c + 188
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = ci - aZ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	cj = base.B2i32(c == -184)
	if c == -184 {
		goto S
	}
	a1 = a0
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	ck = *(*int32)(unsafe.Add(a, uint32(c+172)))
	a2 = aZ - ck
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	if c == -184 {
		goto U
	}
	a3 = a2
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eD
	N = aW
	O = aX
	P = cl
	H = b + 32
	Q = aY
	I = b + 24
	J = b + 16
	K = b + 8
	goto v
S:
	a1 = aU
	goto T
U:
	a3 = 0
	goto V
w:
	a4 = 2
	am = 0
	cn = m.G1
	if cn == a4 {
		goto W
	}
	R = P
	an = N
	ao = a4
	ap = H
	aq = I
	ar = J
	as = K
	at = b
	a5 = am
X:
	cB = m.G1
	if cB == 2 {
		goto Y
	}
	a6 = am
Z:
	cI = m.G1
	if cI == 0 {
		goto aa
	}
	n = a5
	a8 = am
ab:
	cJ = m.G1
	if cJ == 0 {
		goto ac
	}
ad:
	cL = m.G1
	bb = 0
	if base.B2i32(cL == bb)|base.B2i32(a6 == bb) != 0 {
		goto ae
	}
	bc = n
af:
	f = bc
ag:
	cO = m.G1
	if cO == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cZ = m.G1
	if cZ == 1 {
		o = N
		p = O
		q = P
		r = H
		s = Q
		t = I
		u = J
		v = K
		w = 2
		goto a
	}
	E = bd
	goto x
W:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 36
	cr = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	R = cs
	an = cA
	ao = ct
	ap = cu
	aq = cv
	ar = cw
	as = cx
	at = cy
	a5 = cz
	goto X
ai:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = n
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 36
	bd = 0
	goto c
Y:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	a6 = cH
	goto Z
aa:
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	n = a7
	a8 = base.B2i32(a7 == 0)
	goto ab
ac:
	if a8 != 0 {
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(n+4)))
	au = *(*int32)(unsafe.Add(a, uint32(n+8)))
	a9 = cK - au
	ba = n + au
	S = (-12 - ba) & 3
	if uint32(a9) < uint32(S) {
		goto d
	}
	if !(uint32(a9-S) < 48) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = S + au + 48
		f = S + (ba + 12)
		goto ag
	}
d:
	goto ad
ae:
	m.StepsLeft = d - 1
	cM = Fn9150(m, R, 48, 4)
	a = m.M
	d = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto ai
	}
	bc = cM
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = an
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(ao)
	cP = 144
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cP)
	eE = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eI
	bd = f
	goto c
y:
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	c2 = *(*int32)(unsafe.Add(a, uint32(O)))
	T = c2
	F = E + 40
	U = c1
	goto z
A:
	be = 0
	c4 = m.G1
	if c4 == 2 {
		goto aj
	}
	V = F
	L = U
	W = T
ak:
	dc = m.G1
	if dc == 2 {
		goto al
	}
	bf = be
am:
	dj = m.G1
	dk = m.G1
	if dk != 0 {
		goto an
	}
	bg = base.B2i32(uint32(L) <= uint32(W))
ao:
	if base.B2i32(dj == 0)&bg == 0 {
		goto ap
	}
aq:
	do = m.G1
	if do == 0 {
		goto ar
	}
e:
	dy = m.G1
	if dy == 1 {
		o = E
		p = T
		q = F
		r = H
		s = U
		t = I
		u = J
		v = K
		w = 3
		goto a
	}
	goto B
aj:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 12
	c8 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	da = *(*int32)(unsafe.Add(a, uint32(av)+4))
	db = *(*int32)(unsafe.Add(a, uint32(av)+8))
	V = c9
	L = da
	W = db
	goto ak
as:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = V
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = W
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	goto e
al:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	bf = di
	goto am
an:
	bg = be
	goto ao
ap:
	dl = m.G1
	bh = 0
	if base.B2i32(dl == bh)|base.B2i32(bf == bh) != 0 {
		goto at
	}
au:
	dn = m.G1
	if dn == 0 {
		goto av
	}
	goto aq
at:
	m.StepsLeft = d - 1
	Fn9721(m, 16892609, 16907773, 10, 16794209)
	a = m.M
	d = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto as
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(V))) = L
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = W - L
	goto e
C:
	bi = *(*int32)(unsafe.Add(a, uint32(c+456)))
	if bi != 0 {
		goto aw
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if bl == bk {
		goto ax
	}
	dB = *(*int32)(unsafe.Add(a, uint32(F)))
	ax = dB
	ay = bl - 1
ay:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	bn = 0
	if bm < bn {
		goto az
	}
	bo = 1
	if ay != 0 {
		ax = ax + bo
		ay = ay - bo
		goto ay
	}
az:
	bp = base.B2i32(bn <= bm)
aA:
	if bp != 0 {
		goto aB
	}
	bq = bk
aC:
	az = bq
f:
	br = E + 2
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	dD = az | dC
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(dD)
	ai = E
	goto b
aw:
	if bi == 18091984 {
		az = 4
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c+336)))
	if dA == 18091996 {
		goto aD
	}
	bj = 0
aE:
	az = bj
	goto f
aD:
	bj = 8
	goto aE
ax:
	bp = 1
	goto aA
aB:
	bq = 16
	goto aC
E:
	X = aA
	goto F
G:
	m.StepsLeft = d - 1
	dG = Fn9418(m, c, 0, X)
	a = m.M
	d = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		o = X
		p = aB
		q = aC
		r = aD
		s = aE
		t = aF
		u = aG
		v = aH
		w = 4
		goto a
	}
	aI = dG
	goto H
J:
	bx = *(*int32)(unsafe.Add(a, uint32(c+200)))
	by = c + 172
	dK = *(*int32)(unsafe.Add(a, uint32(by)))
	dL = *(*int32)(unsafe.Add(a, uint32(c+204)))
	Y = dL - bx
	Z = by
	aa = c + 4
	ab = bx - dK
	ac = c + 276
	goto K
L:
	m.StepsLeft = d - 1
	Fn9195(m, aa, ac, ab, Y, 283)
	a = m.M
	d = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		o = Y
		p = Z
		q = aa
		r = ab
		s = ac
		t = aJ
		u = aK
		v = aL
		w = 5
		goto a
	}
	goto M
N:
	dP = *(*int32)(unsafe.Add(a, uint32(c+192)))
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	ad = dP - dQ
	goto O
P:
	ae = 0
	dS = m.G1
	if dS == 2 {
		goto aF
	}
	af = c
	bz = ae
	bA = ae
aG:
	d0 = m.G1
	if d0 == 2 {
		goto aH
	}
	bB = ae
aI:
	d7 = m.G1
	if d7 == 0 {
		goto aJ
	}
	ag = af
	aN = bz
	ah = bA
aK:
	eb = m.G1
	bE = 0
	if base.B2i32(eb == bE)|base.B2i32(bB == bE) != 0 {
		goto aL
	}
	bG = ag
aM:
	ee = m.G1
	if ee == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eo = m.G1
	if eo == 1 {
		o = ad
		p = Z
		q = aa
		r = ab
		s = ac
		t = aJ
		u = aK
		v = aL
		w = 6
		goto a
	}
	bI = bH
	goto Q
aF:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(aM)))
	dY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	af = dX
	bz = dZ
	bA = dY
	goto aG
aO:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bF
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ag
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	bH = 0
	goto g
aH:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bB = d6
	goto aI
aJ:
	d8 = m.G0
	G = d8 - 16
	m.G0 = G
	bC = af + 28
	d9 = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ad
	ea = *(*int32)(unsafe.Add(a, uint32(af)))
	eJ = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = eJ
	ag = ea
	aN = bD
	ah = G
	goto aK
aL:
	bF = 0
	m.StepsLeft = d - 1
	ec = Fn9238(m, ag, aN, ah, bF)
	a = m.M
	d = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto aO
	}
	bG = ec
	goto aM
aN:
	m.G0 = ah + 16
	bH = bG
	goto g
R:
	m.G0 = b + 80
	m.StepsLeft = d
	return ai
}
func Fn9600(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c3, c4, c5, c6, c7, E, c8, c9, da, db, dc, dd, de, p, q int32
	var g, bE, aT, bF, aU, df, dg, dh, di, dj, dk, dl, i, dm, dn, bG int32
	var af, F, do, dp, dq, bH, aV, bI, dr, ds, ag, X, r, dt, bJ, du int32
	var bK, aW, dv, dw, dx, dy, dz, bL, dA, dB, O, bM, dC, dD, dE, dF int32
	var dG, dH, dI, aX, dJ, bN, ah, bO, dK, ai, dL, bP, dM, dN, aY, dO int32
	var Y, bQ, dP, dQ, aZ, dR, dS, bR, dT, bS, dU, bT, bU, bV, dV, dW int32
	var dX, dY, dZ, d0, bW, d1, d2, d3, a0, d4, aj, d5, bX, P, h, d6 int32
	var bY, bZ, f, ak, a1, d7, b0, b1, d8, a2, b2, a3, d9, b3, Z, al int32
	var ea, b4, a4, eb, b5, a5, a6, a7, am, ec, b6, ed, ee, e, j, c int32
	var b7, ef, eg, G, eh, b8, ei, ej, b9, ek, ca, el, a8, a9, d, em int32
	var ba, en, eo, ep, eq, er, bb, es, et, eu, an, cb, cc, ev, ew, ex int32
	var ey, ez, eA, eB, cd, eC, ce, ao, H, eD, cf, bc, bd, be, eE, cg int32
	var eF, eG, ap, eH, eI, ch, ci, cj, eJ, ck, eK, cl, eL, eM, eN, eO int32
	var eP, eQ, bf, eR, eS, eT, cm, eU, I, eV, eW, bg, eX, Q, eY, R int32
	var eZ, cn, e0, co, bh, e1, aq, S, e2, e3, e4, cp, bi, bj, e5, cq int32
	var bk, e6, e7, ar, as, at, au, e8, bl, e9, fa, fb, fc, fd, av, fe int32
	var ff, fg, fh, bm, aa, cr, cs, fi, fj, fk, fl, fm, fn, fo, bn, fp int32
	var fq, ct, fr, ab, bo, fs, cu, ft, fu, bp, fv, aw, fw, bq, fx, fy int32
	var cv, fz, cw, cx, fA, fB, fC, fD, fE, fF, ax, fG, fH, fI, cy, fJ int32
	var ay, fK, fL, fM, fN, fO, fP, fQ, fR, br, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, cz, f0, f1, f2, f3, f4, f5, f6, cA, f7, f8, f9, ga, gb int32
	var gc, gd, J, bs, K, bt, az, L, ge, cB, T, gf, cC, bu, gg, aA int32
	var U, gh, cD, cE, cF, aB, aC, aD, aE, aF, aG, gi, cG, cH, cI, s int32
	var k, t, u, v, l, gj, w, bv, n, ac, aH, aI, gk, aJ, gl, cJ int32
	var gm, gn, gp, gq, gr, cK, gs, gt, aK, cL, gu, bw, gv, gw, gx, gy int32
	var gz, gA, gB, gC, cM, gD, gE, bx, gF, cN, gG, gH, by, gI, gJ, gK int32
	var gL, gM, gN, cO, gO, gP, gQ, cP, gR, bz, gS, o, gT, aL, gU, aM int32
	var gV, cQ, aN, gW, bA, V, cR, cS, cT, cU, bB, cV, cW, cX, bC, cY int32
	var cZ, gX, ad, c0, c1, gY, gZ, c2, g0, ae, aO, aP, aQ, aR, aS, g1 int32
	var bD, g2, g3, x, y, z, A, B, C, D, g4, g5, g6, g7, g8, g9 int32
	var N, ha, hb, hc int32
	W = 0
	c3 = m.G1
	if c3 == 2 {
		goto u
	}
	p = l0
	q = l1
	g = l2
	bE = W
	aT = W
	bF = W
	aU = W
v:
	df = m.G1
	if df == 2 {
		goto w
	}
	i = W
x:
	dm = m.G1
	if dm == 0 {
		goto y
	}
	af = bE
	F = bF
z:
	do = m.G1
	if do == 0 {
		goto A
	}
	ag = af
	X = aT
	r = aU
B:
	dt = m.G1
	if X != 0 {
		goto C
	}
	bJ = 1
D:
	if bJ == 0 {
		P = p
		h = ag
		goto j
	}
	du = m.G1
	bK = 0
	if base.B2i32(du == bK)|base.B2i32(i == bK) != 0 {
		goto E
	}
	aj = ag
F:
	d5 = m.G1
	if d5 == 0 {
		goto G
	}
	P = p
	h = aj
j:
	d6 = m.G1
	if d6 == 0 {
		goto H
	}
	f = P
	ak = q
	a1 = X
I:
	d7 = m.G1
	if d7 == 0 {
		goto J
	}
	a6 = f
	a7 = ak
	am = g
K:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(i == 1) != 0 {
		goto L
	}
M:
	ee = m.G1
	if ee == 0 {
		goto N
	}
	e = a6
	j = a7
	c = am
	b7 = a1
O:
	ef = m.G1
	if ef == 0 {
		goto P
	}
	G = b7
Q:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(i == 2) != 0 {
		goto R
	}
	b9 = h
S:
	ek = m.G1
	if ek == 0 {
		goto T
	}
	a9 = b9
	d = r
U:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(i == 3) != 0 {
		goto V
	}
	I = a9
W:
	eV = m.G1
	if eV == 0 {
		goto X
	}
	ar = e
	as = j
	at = I
	au = G
Y:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(i == 4) != 0 {
		goto Z
	}
	ay = ar
aa:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(i == 5) != 0 {
		goto ab
	}
ac:
	gd = m.G1
	if gd == 0 {
		goto ad
	}
	J = ay
	bs = as
	K = c
	bt = at
	az = au
	L = d
k:
	ge = m.G1
	if ge == 0 {
		goto ae
	}
	cD = bs
	cE = bt
	cF = az
af:
	aB = J
	aC = cD
	aD = K
	aE = cE
	aF = cF
	aG = L
f:
	gi = m.G1
	if gi == 0 {
		goto ag
	}
	cH = aC
	cI = aE
ah:
	s = aB
	k = cH
	t = aD
	u = cI
	v = aF
	l = aG
b:
	gj = m.G1
	if gj == 0 {
		goto ai
	}
aj:
	w = s
	bv = k
	n = t
	ac = u
	aH = v
	aI = l
l:
	gk = m.G1
	if gk == 0 {
		goto ak
	}
	aJ = bv
al:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(i == 6) != 0 {
		goto am
	}
	bz = ac
an:
	gS = m.G1
	if gS == 0 {
		goto ao
	}
	ae = w
	aO = aJ
	aP = n
	aQ = bz
	aR = aH
	aS = aI
g:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 7) != 0 {
		goto ap
	}
aq:
	g3 = m.G1
	if g3 == 0 {
		goto ar
	}
	m.StepsLeft = b
	return
u:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 28
	c7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(E)))
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	da = *(*int32)(unsafe.Add(a, uint32(E)+12))
	db = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+24))
	de = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = c8
	q = de
	g = c9
	bE = da
	aT = db
	bF = dc
	aU = dd
	goto v
a:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = D
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(N))) = x
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = C
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 28
	m.StepsLeft = b
	return
w:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	i = dl
	goto x
y:
	dn = m.G0
	bG = dn - 16
	m.G0 = bG
	af = base.B2i32(p <= 0)
	F = bG
	goto z
A:
	if af != 0 {
		ae = p
		aO = q
		aP = g
		aQ = af
		aR = aT
		aS = aU
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(p<<2+q-4)))
	dq = m.G0
	bH = 16
	aV = dq - bH
	m.G0 = aV
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bI
	dr = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	m.StepsLeft = b - 1
	ds = Fn8556(m, dr)
	a = m.M
	b = m.StepsLeft
	m.G0 = aV + bH
	ag = 2
	X = base.B2i32(ds == 0)
	r = dp
	goto B
C:
	bJ = dt
	goto D
E:
	aW = 0
	dv = m.G1
	if dv == 2 {
		goto as
	}
	O = r
	bM = aW
at:
	dC = m.G1
	if dC == 2 {
		goto au
	}
	aX = aW
av:
	dJ = m.G1
	if dJ == 0 {
		goto aw
	}
	ah = bM
	bO = aW
ax:
	dK = m.G1
	if dK == 0 {
		goto ay
	}
	ai = ah
az:
	dL = m.G1
	bP = 0
	if base.B2i32(dL == bP)|base.B2i32(aX == bP) != 0 {
		goto aA
	}
	aY = O
aB:
	dO = m.G1
	if dO == 0 {
		goto aC
	}
	Y = aY
	bQ = ai
aD:
	dP = m.G1
	if dP == 0 {
		goto aE
	}
	aZ = bQ
aF:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(aX == 1) != 0 {
		goto aG
	}
	bS = Y
aH:
	dU = m.G1
	if dU == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d4 = m.G1
	if d4 == 1 {
		x = p
		y = q
		z = g
		A = ag
		B = X
		C = r
		D = 0
		goto a
	}
	aj = a0
	goto F
as:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 8
	dz = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bL)))
	dB = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	O = dA
	bM = dB
	goto at
m:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bV
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bT
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bU
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	a0 = 0
	goto h
au:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aX = dI
	goto av
aw:
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	ah = bN
	bO = bN & 32768
	goto ax
ay:
	if bO != 0 {
		Y = O
		bQ = ah
		goto aD
	}
	ai = int32(uint32(ah)>>16) & 15
	goto az
aA:
	m.StepsLeft = b - 1
	dM = Fn4714(m, O, ai)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bT = O
		bU = ai
		bV = 0
		goto m
	}
	aY = dM
	goto aB
aC:
	a0 = aY
	goto h
aE:
	dQ = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	aZ = dQ
	goto aF
aG:
	m.StepsLeft = b - 1
	dS = Fn4714(m, Y, aZ)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dT = m.G1
	if dT == bR {
		bT = Y
		bU = aZ
		bV = bR
		goto m
	}
	bS = dS
	goto aH
aI:
	a0 = bS
	goto h
G:
	bX = p - 1
	if bX != 0 {
		P = bX
		h = aj
		goto j
	}
	ae = 0
	aO = q
	aP = g
	aQ = aj
	aR = X
	aS = r
	goto g
H:
	bY = base.B2i32(P != 1)
	if P != 1 {
		ae = P
		aO = q
		aP = g
		aQ = h
		aR = bY
		aS = r
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	f = bZ
	ak = base.B2i32(bZ == 0)
	a1 = bY
	goto I
J:
	if ak != 0 {
		a3 = ak
		goto i
	}
	b0 = f & 3
	if b0 != 0 {
		a3 = b0
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	d8 = base.B2i32(b1&31 != 5)
	if b1&31 != 5 {
		a3 = d8
		goto i
	}
	a2 = g + 24
	*(*int32)(unsafe.Add(a, uint32(a2))) = 10
	b2 = base.B2i32(h != 2)
	if h != 2 {
		e = f
		j = a2
		c = g
		b7 = b2
		goto O
	}
	J = f
	bs = a2
	K = g
	bt = h
	az = b2
	L = g + 20
	goto k
i:
	d9 = *(*int32)(unsafe.Add(a, _consts[51]))
	if f == 0 {
		goto n
	}
	if f&3 != 0 {
		goto n
	}
	Z = f + 4
c:
	al = *(*int32)(unsafe.Add(a, uint32(Z)))
	if al == 0 {
		goto aJ
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if ea&8220 != 0 {
		goto aK
	}
	b5 = al
aL:
	a5 = b5
aM:
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	a6 = a5
	a7 = a3
	am = d9
	goto K
n:
	switch f {
	case 0:
		Z = 18731348
		goto c
	default:
	case 2:
		goto aN
	case 6:
		goto aO
	}
	if f&1 != 0 {
		goto aP
	}
	b3 = 18732892
aQ:
	Z = b3
	goto c
aO:
	Z = 18731344
	goto c
aN:
	Z = 18731340
	goto c
aP:
	b3 = 18731276
	goto aQ
aJ:
	a5 = 0
	goto aM
aK:
	b4 = al
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b4+20)))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if eb&8220 != 0 {
		b4 = a4
		goto aR
	}
	b5 = a4
	goto aL
L:
	m.StepsLeft = b - 1
	Fn3962(m, am, 16964551, F)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	ed = m.G1
	if ed == b6 {
		x = a6
		y = a7
		z = am
		A = h
		B = a1
		C = r
		D = b6
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eg = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = eg
	G = F + 12
	goto Q
R:
	b8 = 1
	m.StepsLeft = b - 1
	ei = Fn3446(m, h, G, b8, j)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == b8 {
		x = e
		y = j
		z = c
		A = h
		B = G
		C = r
		D = 2
		goto a
	}
	b9 = ei
	goto S
T:
	ca = c + 20
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = el - 2
	switch a8 {
	case 0, 8:
		J = e
		bs = j
		K = c
		bt = a8
		az = G
		L = ca
		goto k
	default:
	}
	a9 = a8
	d = ca
	goto U
V:
	ba = 0
	en = m.G1
	if en == 2 {
		goto aS
	}
	an = j
	cb = ba
	cc = ba
aT:
	ev = m.G1
	if ev == 2 {
		goto aU
	}
	cd = ba
aV:
	eC = m.G1
	if eC == 0 {
		goto aW
	}
	ao = cb
	H = cc
aX:
	eD = m.G1
	if eD == 0 {
		goto aY
	}
	be = ao
aZ:
	eE = m.G1
	cg = 0
	if base.B2i32(eE == cg)|base.B2i32(cd == cg) != 0 {
		goto a0
	}
	ap = H
a1:
	eH = m.G1
	if eH == 0 {
		goto a2
	}
	ch = be
a3:
	ci = ch
	cj = ap
a4:
	eJ = m.G1
	if eJ == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eU = m.G1
	if eU == 1 {
		x = e
		y = j
		z = c
		A = a9
		B = G
		C = d
		D = 3
		goto a
	}
	I = cm
	goto W
aS:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 12
	er = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(bb)))
	et = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	an = es
	cb = eu
	cc = et
	goto aT
a6:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = an
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = be
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 12
	cm = 0
	goto o
aU:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	cd = eB
	goto aV
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = base.B2i32(ce == 0)
	H = ce
	goto aX
aY:
	if ao != 0 {
		bd = ao
		goto p
	}
	cf = H & 3
	if cf != 0 {
		bd = cf
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if bc&31 == 5 {
		ci = bc
		cj = H
		goto a4
	}
	bd = bc
p:
	be = bd
	goto aZ
a0:
	m.StepsLeft = b - 1
	eF = Fn6063(m, H, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto a6
	}
	ap = eF
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(an))) = ap
	eI = *(*int32)(unsafe.Add(a, uint32(ap)))
	ch = eI
	goto a3
a5:
	ck = cj + 16
	if ci&8192 != 0 {
		goto a7
	}
	cl = ck
a8:
	cm = cl
	goto o
a7:
	eK = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = eK
	goto a8
X:
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	bg = *(*int32)(unsafe.Add(a, uint32(eW+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	eX = base.B2i32(bg != 7)
	if bg != 7 {
		w = e
		bv = eX
		n = c
		ac = I
		aH = G
		aI = d
		goto l
	}
	Q = 3
	eY = *(*int32)(unsafe.Add(a, uint32(I)))
	R = I + Q
	eZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if eY^1918985582|(eZ^1953719666) == 0 {
		goto a9
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(I)))
	e4 = *(*int32)(unsafe.Add(a, uint32(R)))
	cp = e3 ^ 1920103779 | (e4 ^ 1953391986)
	if cp != 0 {
		w = e
		bv = cp
		n = c
		ac = I
		aH = R
		aI = d
		goto l
	}
	bi = 18082228
	bj = 3
	e5 = m.G0
	cq = 16
	bk = e5 - cq
	m.G0 = bk
	m.StepsLeft = b - 1
	e6 = Fn9276(m, bi, bj, bk+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bk + cq
	if e6 != 0 {
		s = e
		k = bj
		t = c
		u = bi
		v = R
		l = d
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[102]))
	ar = e7
	as = bj
	at = bi
	au = R
	goto Y
a9:
	cn = 18082228
	e0 = m.G0
	co = 16
	bh = e0 - co
	m.G0 = bh
	m.StepsLeft = b - 1
	e1 = Fn9276(m, cn, 3, bh+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bh + co
	if e1 != 0 {
		s = e
		k = Q
		t = c
		u = cn
		v = R
		l = d
		goto b
	}
	aq = 16946878
	S = int32(*(*int8)(unsafe.Add(a, _consts[103])))
	if S < 51 {
		s = e
		k = Q
		t = c
		u = aq
		v = S
		l = d
		goto b
	}
	if S != 51 {
		aB = e
		aC = Q
		aD = c
		aE = aq
		aF = S
		aG = d
		goto f
	}
	e2 = int32(*(*int8)(unsafe.Add(a, _consts[104])))
	if 51 <= e2 {
		aB = e
		aC = Q
		aD = c
		aE = aq
		aF = S
		aG = d
		goto f
	}
	s = e
	k = Q
	t = c
	u = aq
	v = S
	l = d
	goto b
Z:
	bl = 0
	e9 = m.G1
	if e9 == 2 {
		goto ba
	}
	bm = ar
	aa = 18082228
	cr = bl
	cs = bl
bb:
	fi = m.G1
	if fi == 2 {
		goto bc
	}
	bn = bl
bd:
	fp = m.G1
	if fp == 0 {
		goto be
	}
	ab = cr
	bo = cs
bf:
	fs = m.G1
	cu = 0
	if base.B2i32(fs == cu)|base.B2i32(bn == cu) != 0 {
		goto bg
	}
	bp = aa
bh:
	fv = m.G1
	if fv == 0 {
		goto bi
	}
	aw = bp
bj:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(bn == 1) != 0 {
		goto bk
	}
	cv = aw
bl:
	fz = m.G1
	if fz == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fJ = m.G1
	if fJ == 1 {
		x = ar
		y = as
		z = c
		A = at
		B = au
		C = d
		D = 4
		goto a
	}
	ay = cy
	goto aa
ba:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 16
	fd = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(av)))
	ff = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(av)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bm = fe
	aa = fh
	cr = ff
	cs = fg
	goto bb
r:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = cx
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bm
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bo
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	cy = 0
	goto q
bc:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	bn = fo
	goto bd
be:
	fq = m.G0
	ct = fq - 16
	m.G0 = ct
	m.StepsLeft = b - 1
	fr = Fn9825(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = ct
	bo = fr
	goto bf
bg:
	m.StepsLeft = b - 1
	ft = Fn7512(m, aa, bo)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		cw = aa
		cx = 0
		goto r
	}
	bp = ft
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bp
	aw = ab + 12
	goto bj
bk:
	bq = 1
	m.StepsLeft = b - 1
	fx = Fn6056(m, bq, aw, bm)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == bq {
		cw = aw
		cx = bq
		goto r
	}
	cv = fx
	goto bl
bm:
	m.G0 = ab + 16
	cy = cv
	goto q
ab:
	fL = m.G1
	if fL == 2 {
		goto bn
	}
	br = ay
bo:
	fS = m.G1
	fT = m.G1
	if fT == 2 {
		goto bp
	}
	cz = 0
bq:
	if base.B2i32(fS == 0)|base.B2i32(cz == 0) != 0 {
		goto br
	}
bs:
	f1 = m.G1
	if f1 == 0 {
		goto bt
	}
bu:
	gc = m.G1
	if gc == 1 {
		x = ay
		y = as
		z = c
		A = at
		B = au
		C = d
		D = 5
		goto a
	}
	goto ac
bn:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	br = fR
	goto bo
bv:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cA = 4
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + cA
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = br
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + cA
	goto bu
bp:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cz = fZ
	goto bq
br:
	m.StepsLeft = b - 1
	Fn4103(m, br, 6, 10)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bv
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cB = 18082228
	T = 3
	gf = m.G0
	cC = 16
	bu = gf - cC
	m.G0 = bu
	m.StepsLeft = b - 1
	gg = Fn9276(m, cB, T, bu+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bu + cC
	if gg != 0 {
		s = J
		k = T
		t = K
		u = cB
		v = az
		l = L
		goto b
	}
	aA = 16946878
	U = int32(*(*int8)(unsafe.Add(a, _consts[103])))
	if U < 51 {
		s = J
		k = T
		t = K
		u = aA
		v = U
		l = L
		goto b
	}
	if U != 51 {
		aB = J
		aC = T
		aD = K
		aE = aA
		aF = U
		aG = L
		goto f
	}
	gh = int32(*(*int8)(unsafe.Add(a, _consts[104])))
	if gh < 51 {
		s = J
		k = T
		t = K
		u = aA
		v = U
		l = L
		goto b
	}
	cD = T
	cE = aA
	cF = U
	goto af
ag:
	cG = 0
	cH = cG
	cI = cG
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(n+16))) = ac
	aJ = n + 8
	goto al
am:
	cJ = 0
	gm = m.G1
	if gm == 2 {
		goto bw
	}
	aK = w
	cL = cJ
bx:
	gu = m.G1
	if gu != 0 {
		goto by
	}
	bw = 0
bz:
	gv = m.G1
	gw = m.G1
	if gw == 2 {
		goto bA
	}
	cM = cJ
bB:
	if base.B2i32(gv == 0)|base.B2i32(cM == 0) != 0 {
		goto bC
	}
	bx = aK
bD:
	gF = m.G1
	if gF == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gR = m.G1
	if gR == 1 {
		x = w
		y = aJ
		z = n
		A = ac
		B = aH
		C = aI
		D = 6
		goto a
	}
	bz = cP
	goto an
bF:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aK
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bw
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 8
	cP = 0
	goto s
bw:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 8
	gr = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(cK)))
	gt = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	aK = gs
	cL = gt
	goto bx
by:
	bw = cL
	goto bz
bA:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cM = gC
	goto bB
bC:
	m.StepsLeft = b - 1
	gD = Fn3537(m, aK)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto bF
	}
	bx = gD
	goto bD
bE:
	if bx < 0 {
		by = bw
		goto t
	}
	cN = bx & 16777215
	gG = *(*int32)(unsafe.Add(a, _consts[57]))
	if gG <= cN {
		by = 0
		goto t
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cN<<4)+uint32(_consts[59])))
	by = gH
t:
	cP = by
	goto s
ao:
	o = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = o
	if o&3 == 0 {
		V = o
		goto d
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if gT == 0 {
		goto bG
	}
	aL = o + 1
	if aL&3 == 0 {
		V = aL
		goto d
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if gU == 0 {
		ad = aL
		goto e
	}
	aM = o + 2
	if aM&3 == 0 {
		V = aM
		goto d
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if gV == 0 {
		ad = aM
		goto e
	}
	cQ = 3
	aN = o + cQ
	if aN&cQ == 0 {
		V = aN
		goto d
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if gW == 0 {
		ad = aN
		goto e
	}
	bA = o + 4
	if bA&3 != 0 {
		ad = bA
		goto e
	}
	V = bA
d:
	cR = V - 5
	cS = V - 4
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = 4
	cU = cR + cT
	bB = cS + cT
	cV = *(*int32)(unsafe.Add(a, uint32(bB)))
	cW = -2139062144
	if (16843008-cV|cV)&cW == cW {
		cR = cU
		cS = bB
		goto bH
	}
	cX = cU
	bC = bB
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = 1
	cZ = cX + cY
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if gX != 0 {
		cX = cZ
		bC = bC + cY
		goto bI
	}
	ad = cZ
e:
	c0 = ad - o
bJ:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = c0
	c1 = w + 16
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if gY&32 != 0 {
		goto bK
	}
	c2 = c1
bL:
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	g0 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(n+4))) = g0
	m.G0 = F + 16
	m.StepsLeft = b
	return
bG:
	c0 = 0
	goto bJ
bK:
	gZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = gZ
	goto bL
ap:
	bD = 1
	m.StepsLeft = b - 1
	Fn8570(m, ae, bD, bD)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == bD {
		x = ae
		y = aO
		z = aP
		A = aQ
		B = aR
		C = aS
		D = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
